package p35

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p25"
	"math"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, EU, EV, EW, EX, EY, as, EZ, E0, E1, E2, E3, E4, E5, E6, E7 int32
	var E8, E9, Fa, Fb, b0, ey, fR, tC, fS, tD, fT, ez, B, eA, eB, eC int32
	var eD, Fc, Fd, Fe, Ff, Fg, Fh, Fi, d, Fj, Fk, tE, i7, c, Fl, tF int32
	var tG, Fm, tH, tI, nj, i8, i9, Fn, fU, tJ, nk, nl, nm, Fo, tK, Fp int32
	var Fq, tL, tM, Fr, tN, tO, Fs, tP, tQ, tR, tS, ab, aJ, fV, ja, I int32
	var bl, bm, a0, a1, a2, ax, Ft, nn, Fu, Fv, tT, no, tU, tV, tW, dp int32
	var dq, Fw, Fx, jb, Fy, tX, Fz, jc, FA, FB, FC, FD, FE, jd, FF, FG int32
	var FH, aK, tY, tZ, FI, FJ, FK, FL, FM, FN, FO, t0, FP, FQ, t1, t2 int32
	var je, t3, cv, FR, FS, FT, np, t4, t5, fW, t6, t7, nq, t8, t9, FU int32
	var ua, ub, nr, FV, uc, FW, FX, ud, FY, FZ, F0, F1, F2, F3, F4, F5 int32
	var F6, F7, F8, F9, jf, Ga, Gb, Gc, ue, Gd, Ge, uf, Gf, eE, jg, eF int32
	var Gg, jh, Gh, ug, uh, ui, ns, uj, ji, fX, jj, Gi, uk, Gj, Gk, nt int32
	var Gl, jk, ul, jl, um, Gm, un, nu, uo, nv, jm, nw, Gn, up, Go, Gp int32
	var uq, eG, eH, bn, nx, Gq, ur, c3, b1, Gr, us, Gs, ut, uu, uv, Gt int32
	var uw, ny, nz, eI, dr, bo, Gu, Gv, Gw, nA, ux, Gx, b9, uy, Gy, uz int32
	var uA, uB, uC, Gz, GA, nB, nC, GB, uD, uE, uF, uG, GC, GD, nD, uH int32
	var uI, uJ, uK, uL, uM, GE, uN, nE, nF, nG, nH, nI, GF, GG, nJ, nK int32
	var nL, nM, nN, GH, GI, fY, nO, jn, fZ, jo, GJ, uO, nP, uP, GK, nQ int32
	var jp, bp, ds, eJ, GL, GM, GN, nR, uQ, GO, ca, uR, GP, uS, uT, uU int32
	var uV, GQ, GR, nS, nT, GS, uW, uX, uY, uZ, GT, GU, nU, u0, u1, u2 int32
	var u3, u4, GV, GW, u5, nV, nW, nX, nY, nZ, GX, GY, n0, n1, dt, du int32
	var dv, dw, GZ, u6, u7, jq, eK, jr, G3, f0, js, G4, u8, G5, G6, n2 int32
	var G7, u9, f1, eL, G8, G9, jt, n3, Ha, va, Hb, Hc, vb, f2, dx, aL int32
	var cw, c4, c5, c6, c7, Hd, He, vc, f3, ju, Hf, vd, n4, Hg, ve, n5 int32
	var n6, Hh, jv, n7, f4, Hi, n8, Hj, Hk, Hl, Hm, Hn, f5, Ho, Hp, Hq int32
	var Hr, Hs, n9, oa, jw, vf, vg, Ht, Hu, Hv, Hw, Hx, Hy, Hz, vh, HA int32
	var HB, ob, vi, HC, HD, HE, oc, od, HF, vj, HG, HH, vk, HI, HJ, HK int32
	var HL, HM, HN, HO, f6, HP, HQ, HR, vl, HS, dy, HT, vm, HU, HV, oe int32
	var HW, HX, HY, dz, jx, jy, f7, dA, HZ, of, og, H0, H1, oh, H2, ac int32
	var bq, eM, vn, J, vo, cb, bf, bg, bh, aM, H3, vp, oi, jz, H4, vq int32
	var vr, jA, jB, H5, vs, H6, H7, jC, H8, vt, vu, vv, vw, H9, Ia, f8 int32
	var jD, Ib, vx, Ic, Id, Ie, oj, If, jE, Ig, vy, Ih, Ii, vz, c8, ok int32
	var c9, Ij, Ik, f9, Il, vA, Im, In, Io, ol, Ip, jF, Iq, jG, Ir, vB int32
	var Is, It, dB, Iu, cx, Iv, vC, Iw, Ix, om, Iy, ga, Iz, IA, gb, IB int32
	var vD, IC, ID, IE, on, IF, jH, IG, oo, IH, vE, II, IJ, vF, gc, b2 int32
	var vG, IK, vH, da, aC, IL, vI, IM, vJ, vK, vL, IN, vM, op, oq, eN int32
	var dC, br, IO, IP, IQ, or, vN, IR, cc, vO, IS, vP, vQ, vR, vS, IT int32
	var IU, os, ot, IV, vT, vU, vV, vW, IW, IX, ou, vX, vY, vZ, v0, v1 int32
	var v2, IY, v3, ov, ow, ox, oy, oz, IZ, I0, oA, oB, oC, oD, oE, I1 int32
	var I2, gd, oF, jI, ge, jJ, I3, v4, oG, v5, I4, oH, jK, bs, dD, eO int32
	var I5, I6, I7, oI, v6, I8, cd, v7, I9, v8, v9, wa, wb, Ja, Jb, oJ int32
	var oK, Jc, wc, wd, we, wf, Jd, Je, oL, wg, wh, wi, wj, wk, Jf, Jg int32
	var wl, oM, oN, oO, oP, oQ, Jh, Ji, oR, oS, dE, dF, dG, dH, Jj, wm int32
	var wn, jL, eP, jM, Jk, gf, jN, Jl, wo, Jm, Jn, oT, Jo, wp, gg, eQ int32
	var Jp, Jq, jO, oU, Jr, wq, Js, Jt, wr, gh, eR, ap, bt, bu, bv, bw int32
	var bx, Ju, oV, Jv, Jw, ws, wt, wu, wv, gi, ww, oW, wx, wy, Jx, jP int32
	var eS, Jy, wz, Jz, JA, jQ, JB, wA, wB, oX, JC, wC, wD, jR, dI, JD int32
	var JE, jS, JF, wE, JG, jT, JH, JI, JJ, JK, JL, jU, JM, JN, JO, aN int32
	var wF, wG, JP, JQ, JR, JS, JT, JU, JV, wH, JW, JX, wI, wJ, jV, wK int32
	var cy, JY, JZ, J0, oY, wL, wM, gj, wN, wO, oZ, wP, wQ, J1, wR, wS int32
	var o0, J2, wT, J3, J4, wU, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke int32
	var Kf, Kg, jW, Kh, Ki, Kj, Kk, Kl, Km, gk, jX, Kn, wV, Ko, Kp, o1 int32
	var Kq, ad, o2, dJ, jY, aa, dK, db, ah, bi, ai, aj, Kr, jZ, o3, wW int32
	var j0, Ks, Kt, j1, Ku, Kv, Kw, gl, Kx, wX, Ky, wY, Kz, o4, KA, j2 int32
	var o5, wZ, o6, gm, KB, gn, o7, w0, o8, KC, j3, KD, KE, KF, KG, KH int32
	var j4, KI, KJ, KK, w1, w2, w3, KL, KM, KN, KO, KP, KQ, KR, o9, KS int32
	var KT, pa, w4, KU, j5, j6, pb, KV, w5, KW, KX, dc, KY, pc, KZ, K0 int32
	var K1, w6, K2, K3, w7, w8, w9, K4, K5, K6, K7, K8, K9, j7, La, Lb int32
	var Lc, xa, Ld, gp, Le, Lf, gq, Lg, xb, Lh, Li, Lj, pd, Lk, j8, Ll int32
	var Lm, xc, Ln, Lo, xd, aD, xe, Lp, j9, pe, xf, xg, xh, gr, eT, gs int32
	var Lq, Lr, gt, Ls, xi, Lt, Lu, Lv, pf, Lw, ka, Lx, pg, Ly, xj, Lz int32
	var LA, xk, aO, by, xl, LB, ph, LC, LD, pi, xm, dL, pj, xn, xo, xp int32
	var LE, kb, gu, eU, LF, xq, LG, LH, kc, LI, xr, xs, pk, pl, LJ, xt int32
	var xu, kd, ke, ce, LK, LL, xv, xw, LM, xx, pm, kf, bz, LN, xy, LO int32
	var LP, a5, LQ, pn, LR, LS, xz, kg, LT, xA, LU, LV, kh, LW, xB, xC int32
	var xD, LX, gv, ki, LY, xE, LZ, L0, po, L2, xF, gw, kj, L6, L9, kk int32
	var gx, Ma, xG, Mb, Mc, kl, Md, xH, xI, xJ, km, pp, kn, Me, gy, ko int32
	var Mf, xK, Mg, Mh, pq, Mi, bA, cz, bB, pr, bC, b3, bD, bE, bF, bG int32
	var bH, Mj, Mk, kp, Ml, Mm, Mn, kq, Mo, Mp, Mq, gz, Mr, xL, Ms, Mt int32
	var Mu, ps, Mv, kr, Mw, xM, Mx, My, bj, Mz, MA, ks, MB, MC, MD, kt int32
	var ME, gA, MF, MG, xN, xO, xP, pt, pu, pv, MH, MI, MJ, cA, aP, cB int32
	var pw, cC, cD, cE, cF, cG, cH, cI, MK, xQ, ML, xR, MM, px, xS, xT int32
	var xU, py, ku, MN, kv, xV, xW, kw, cJ, kx, pz, xX, xY, xZ, x0, MO int32
	var MP, MQ, MR, pA, x1, MS, ky, kz, kA, kB, kC, kD, kE, MT, pB, MU int32
	var MV, pC, MW, eV, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, MX int32
	var MY, MZ, x2, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, M0, M1 int32
	var kF, M2, M3, M4, C, a6, bI, eW, z, a7, ay, cK, U, V, P, R int32
	var M5, M6, kG, M7, M8, M9, kH, Na, x3, Nb, x4, Nc, Nd, kI, Ne, x5 int32
	var Nf, Ng, az, Nh, kJ, Ni, Nj, gM, Nk, x6, Nl, Nm, Nn, pO, No, kK int32
	var Np, x7, Nq, Nr, x8, dM, x9, Ns, Nt, gN, Nu, ya, Nv, Nw, Nx, pP int32
	var Ny, kL, Nz, kM, NA, yb, NB, NC, a3, ND, gO, NE, yc, NF, NG, dN int32
	var NH, NI, gP, NJ, yd, NK, NL, NM, pQ, NN, kN, NO, kO, NP, ye, NQ int32
	var NR, eX, NS, kP, NT, yf, NU, NV, kQ, NW, gQ, NX, yg, NY, NZ, dO int32
	var N0, N1, gR, N2, yh, N3, N4, N5, pR, N6, kR, N7, kS, cf, N8, yi int32
	var N9, Oa, kT, Ob, kU, Oc, yj, Od, Oe, kV, Of, kW, dd, Og, yk, Oh int32
	var Oi, de, Oj, dP, Ok, Ol, gS, Om, yl, On, Oo, Op, pS, Oq, kX, Or int32
	var ym, Os, Ot, kY, Ou, Ov, gT, Ow, yn, Ox, Oy, Oz, pT, OA, kZ, OB int32
	var yo, pU, pV, OC, yp, OD, OE, yq, aQ, aE, a8, bJ, yr, OF, pW, OG int32
	var OH, pX, ys, dQ, pY, yt, yu, yv, OI, k0, gU, eY, OJ, yw, OK, OL int32
	var k1, OM, yx, yy, pZ, p0, ON, yz, yA, k2, k3, cg, OO, OP, yB, yC int32
	var OQ, yD, k4, p1, bK, OR, yE, OS, OT, a9, OU, p2, OV, OW, yF, k5 int32
	var OX, yG, OY, OZ, k6, O0, yH, yI, yJ, O1, gV, k7, O2, yK, O3, O4 int32
	var p3, O5, gW, yL, k8, O6, O7, k9, gX, O8, yM, O9, Pa, la, Pb, yN int32
	var yO, lb, yP, p4, lc, Pc, gY, ld, Pd, yQ, Pe, Pf, p5, Pg, le, lf int32
	var gZ, g0, g1, Ph, yR, yS, Pi, yT, yU, S, eZ, df, e0, dg, Pj, cL int32
	var p6, p7, Pk, yV, yW, Pl, yX, p8, yY, Pm, e1, yZ, y0, p9, Pn, qa int32
	var y1, Po, y2, qb, y3, Pp, g2, y4, y5, y6, qc, g3, e2, g4, e3, y7 int32
	var y8, y9, e4, e5, e6, dR, e7, e8, lg, e9, ak, ch, fa, dh, g5, Pq int32
	var za, Pr, zb, qd, zc, Ps, qe, qf, bL, dS, fb, Pt, Pu, Pv, qg, zd int32
	var Pw, ci, ze, Px, zf, zg, zh, zi, Py, Pz, qh, qi, PA, zj, zk, zl int32
	var zm, PB, PC, qj, zn, zo, zp, zq, zr, zs, PD, zt, qk, ql, qm, qn int32
	var qo, PE, PF, qp, zu, qq, qr, qs, PG, PH, qt, g6, g7, lh, li, PI int32
	var zv, qu, zw, PJ, qv, lj, bM, dT, fc, PK, PL, PM, qw, zx, PN, cj int32
	var zy, PO, zz, zA, zB, zC, PP, PQ, qx, qy, PR, zD, zE, zF, zG, PS int32
	var PT, qz, zH, zI, zJ, zK, zL, PU, PV, zM, qA, qB, qC, qD, qE, PW int32
	var PX, qF, dU, dV, dW, dX, dY, PY, PZ, zN, lk, ll, P0, g8, lm, P1 int32
	var zO, P2, P3, qG, P4, zP, g9, fd, P5, P6, ln, qH, P7, zQ, P8, P9 int32
	var zR, ha, aq, at, hb, ba, cM, aF, aG, Qa, qI, Qb, Qc, qJ, zS, dZ int32
	var qK, zT, zU, zV, Qd, lo, hc, fe, Qe, zW, Qf, Qg, lp, Qh, zX, zY int32
	var qL, qM, Qi, zZ, z0, lq, hd, d0, Qj, Qk, ff, Ql, z1, Qm, lr, Qn int32
	var Qo, Qp, Qq, Qr, ls, Qs, Qt, Qu, aR, z2, z3, Qv, Qw, Qx, Qy, Qz int32
	var QA, QB, z4, QC, QD, z5, z6, lt, z7, cN, QE, QF, QG, qN, z8, z9 int32
	var he, Aa, Ab, qO, Ac, Ad, QH, Ae, Af, qP, QI, Ag, QJ, QK, Ah, QL int32
	var QM, QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, lu, QX, QY, QZ, Q0 int32
	var Q1, Q2, lv, hf, Q3, Ai, Q4, Q5, qQ, Q6, hg, lw, hh, hi, Q7, Q8 int32
	var lx, Q9, Aj, Ra, ly, Rb, Rc, Rd, Re, Rf, lz, Rg, Rh, Ri, aS, Ak int32
	var Al, Rj, Rk, Rl, Rm, Rn, Ro, Rp, Am, Rq, Rr, An, Ao, lA, Ap, cO int32
	var Rs, Rt, Ru, qR, Aq, Ar, hj, As, At, qS, Au, Av, Rv, Aw, Ax, qT int32
	var Rw, Ay, Rx, Ry, Az, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ int32
	var RK, lB, RL, RM, RN, RO, RP, RQ, AA, qU, am, qV, ck, RR, qW, RS int32
	var RT, qX, AB, d1, qY, AC, AD, AE, RU, lC, hk, RV, AF, RW, RX, lD int32
	var RY, AG, AH, qZ, RZ, AI, AJ, q0, di, R0, R1, hl, R2, AK, R3, R4 int32
	var R5, q1, AL, AM, R6, AN, hm, lE, R7, AO, q2, R8, AP, AQ, AR, lF int32
	var hn, ho, R9, AS, Sa, Sb, Sc, Sd, AT, lG, Se, Sf, q3, Sg, Sh, Si int32
	var Sj, Sk, hp, Sl, Sm, Sn, So, Sp, q4, q5, lH, AU, AV, Sq, Sr, Ss int32
	var St, Su, Sv, Sw, AW, Sx, Sy, q6, AX, Sz, SA, SB, q7, q8, SC, AY int32
	var SD, SE, AZ, SF, SG, SH, SI, SJ, SK, SL, hq, SM, SN, SO, A0, SP int32
	var d2, SQ, A1, SR, SS, q9, ST, SU, SV, d3, lI, lJ, hr, d4, SW, ra int32
	var rb, SX, SY, rc, SZ, bN, b4, d5, b5, aH, d6, S0, A2, hs, lK, S1 int32
	var A3, rd, S2, A4, A5, A6, A7, lL, ht, lM, fg, S3, A8, S4, S5, S6 int32
	var A9, lN, Ba, re, rf, rg, S7, S8, S9, Ta, Bb, lO, lP, hu, Tb, lQ int32
	var Tc, fh, Td, Te, rh, Tf, hv, hw, lR, lS, d7, hx, hy, hz, hA, hB int32
	var hC, hD, Tg, Bc, Bd, Th, Be, Bf, W, bb, fi, T, A, dj, fj, fk int32
	var cP, cl, cm, cQ, Ti, cR, Bg, Bh, Tj, Bi, ri, Bj, Tk, hE, Bk, Bl int32
	var rj, rk, Bm, Tl, Bn, rl, Bo, Tm, hF, Bp, Bq, rm, rn, hG, fl, hH int32
	var hI, hJ, fm, d8, fn, fo, fp, hK, an, fq, aA, hL, fr, hM, Tn, Br int32
	var To, Bs, ro, Bt, Tp, rp, lT, bO, d9, fs, Tq, Tr, Ts, rq, Bu, Tt int32
	var cn, Bv, Tu, Bw, Bx, By, Bz, Tv, Tw, rr, rs, Tx, BA, BB, BC, BD int32
	var Ty, Tz, rt, BE, BF, BG, BH, BI, TA, TB, BJ, ru, rv, rw, rx, ry int32
	var TC, TD, rz, lU, lV, lW, lX, lY, TE, BK, rA, hN, lZ, hO, l2, l3 int32
	var TF, BL, rB, BM, TG, rC, l4, bP, ea, ft, TH, TI, TJ, rD, BN, TK int32
	var co, BO, TL, BP, BQ, BR, BS, TM, TN, rE, rF, TO, BT, BU, BV, BW int32
	var TP, TQ, rG, BX, BY, BZ, B0, B1, TR, TS, B2, rH, rI, rJ, rK, rL int32
	var TT, TU, rM, fu, fv, fw, fx, fy, TV, TW, l5, TX, l6, TY, B3, TZ int32
	var T0, B4, hP, B5, T1, T2, l7, T3, B6, T4, T5, B7, aB, rN, rO, b6 int32
	var eb, bc, bd, T6, rP, T7, T8, rQ, B8, ec, rR, B9, Ca, Cb, T9, l8 int32
	var hQ, fz, Ua, Cc, Ub, Uc, l9, Ud, Cd, Ce, rS, rT, Ue, Cf, Cg, ma int32
	var hR, ed, Uf, Ug, fA, Uh, Ch, Ui, mb, Uj, Uk, Ul, Um, Un, mc, Uo int32
	var Up, Uq, aT, Ci, Cj, Ur, Us, Ut, Uu, Uv, Uw, Ux, Ck, Uy, Uz, Cl int32
	var Cm, md, Cn, cS, UA, UB, UC, rU, Co, Cp, hS, Cq, Cr, rV, Cs, Ct int32
	var UD, Cu, Cv, rW, UE, Cw, UF, UG, Cx, UH, UI, UJ, UK, UL, UM, UN int32
	var UO, UP, UQ, UR, US, me, UT, UU, UV, UW, UX, UY, hT, mf, UZ, Cy int32
	var U0, U1, rX, U2, mg, hU, hV, hW, U3, U4, mh, U5, Cz, U6, mi, U7 int32
	var U8, U9, Va, Vb, mj, Vc, Vd, Ve, aU, CA, CB, Vf, Vg, Vh, Vi, Vj int32
	var Vk, Vl, CC, Vm, Vn, CD, CE, mk, CF, cT, Vo, Vp, Vq, rY, CG, CH int32
	var hX, CI, CJ, rZ, CK, CL, Vr, CM, CN, r0, Vs, CO, Vt, Vu, CP, Vv int32
	var Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, VF, VG, ml, VH, VI, VJ, VK int32
	var VL, VM, CQ, r1, mm, b7, cU, VN, r2, VO, VP, CR, CS, CT, CU, hY int32
	var CV, r3, CW, CX, VQ, mn, fB, VR, CY, VS, VT, mo, VU, CZ, C0, r4 int32
	var VV, C1, C2, r5, hZ, VW, VX, h0, VY, C3, VZ, V0, V1, r6, C4, C5 int32
	var V2, C6, h1, mp, V3, C7, r7, V4, C8, C9, Da, h2, mq, h3, h4, V5 int32
	var Db, V6, V7, V8, V9, Dc, r8, Wa, mr, Wb, Wc, Wd, We, Wf, Wg, cp int32
	var Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, r9, ms, bQ, sa, sb, sc, sd int32
	var se, sf, Wq, Wr, Ws, Wt, Wu, Wv, Ww, sg, Wx, Dd, sh, Wy, Wz, WA int32
	var WB, WC, h5, WD, WE, WF, WG, WH, si, sj, mt, De, Df, WI, WJ, WK int32
	var WL, WM, WN, WO, Dg, WP, WQ, sk, Dh, WR, WS, WT, sl, sm, WU, Di int32
	var WV, WW, Dj, WX, WY, WZ, W0, W1, W2, W3, h6, W4, W5, W6, Dk, W7 int32
	var fC, W8, Dl, W9, Xa, sn, Xb, Xc, Xd, ee, ef, mu, so, Xe, Xf, Dm int32
	var Xg, Xh, Dn, Do, Dp, Dq, Dr, Xi, Xj, Xk, Xl, Xm, Xn, cq, Xo, Xp int32
	var Xq, Ds, Xr, sp, Xs, bR, eg, eh, b8, Xt, Dt, h7, mv, Xu, Du, sq int32
	var Xv, Dv, Dw, Dx, Dy, mw, mx, h8, fD, fE, Xw, Dz, Xx, Xy, Xz, DA int32
	var my, DB, sr, ss, st, XA, XB, XC, XD, DC, h9, mz, mA, XE, mB, XF int32
	var fF, XG, XH, su, XI, ia, mC, ib, ic, dk, id, ie, ig, ih, ii, ij int32
	var ik, il, im, XJ, XK, mD, XL, DD, XM, mE, XN, XO, XP, XQ, XR, mF int32
	var XS, XT, XU, aV, DE, DF, XV, XW, XX, XY, XZ, X0, X1, DG, X2, X3 int32
	var DH, DI, mG, DJ, cV, X4, X5, X6, sv, DK, DL, in, DM, DN, sw, DO int32
	var DP, X7, DQ, DR, sx, X8, DS, X9, Ya, DT, Yb, Yc, Yd, Ye, Yf, Yg int32
	var Yh, Yi, Yj, Yk, Yl, Ym, mH, Yn, Yo, Yp, Yq, Yr, Ys, DU, ei, DV int32
	var mI, bk, ej, fG, mJ, fH, sy, mK, mL, mM, mN, mO, Yt, Yu, DW, io int32
	var mP, Yv, DX, sz, Yw, DY, DZ, ip, iq, Yx, Yy, ir, Yz, sA, YA, YB int32
	var YC, YD, YE, is, YF, YG, YH, YI, YJ, sB, sC, mQ, D0, D1, YK, YL int32
	var YM, YN, YO, YP, YQ, D2, YR, YS, sD, D3, YT, YU, YV, sE, sF, YW int32
	var D4, YX, YY, D5, YZ, Y0, Y1, Y2, Y3, Y4, Y5, it, Y6, Y7, Y8, D6 int32
	var Y9, ek, Za, D7, Zb, Zc, sG, Zd, Ze, Zf, el, mR, mS, iu, em, Zg int32
	var sH, sI, Zh, Zi, sJ, Zj, sK, D8, D9, sL, dl, Ea, Zk, Zl, Zm, Zn int32
	var sM, Eb, Zo, mT, sN, sO, sP, sQ, sR, sS, Zp, sT, Zq, Zr, Ec, dm int32
	var dn, Zs, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var Zt, Zu, Zv, Zw, Zx, Zy, au, Zz, ZA, ZB int32
	var iv, ZC, ZD, ZE, ZF, ZG, fI, fJ, fK, fL, fM, aW, O, K, L, N float64
	var ZH, sU, ZI, Ed, ZJ, iw, sV, sW, ix, ZK, iy, sX, en, do, be, ZL float64
	var iz, sY, sZ, iA, ZM, iB, s0, eo, bS, ZN, s1, ZO, Ee, Ef, ep, Eg float64
	var iC, mU, X, eq, Eh, mV, Ei, Ej, Ek, s2, s3, ao, Y, El, mW, ZP float64
	var fN, iD, ZQ, s4, s5, Em, s6, fO, En, mX, mY, mZ, m0, Eo, m1, Ep float64
	var Eq, Er, Es, aI, iE, s7, a4, bT, bU, bV, bW, bX, cr, cs, cW, cX float64
	var cY, er, m2, m3, Et, m4, Eu, Ev, m5, m6, m7, Ew, s8, s9, ta, tb float64
	var m8, iF, iG, iH, iI, iJ, tc, td, te, tf, tg, Q, E, F, G, H float64
	var ZR, iK, th, ti, iL, ZS, iM, tj, es, aX, ZT, tk, ZU, Ex, ZV, tl float64
	var ZW, Ey, m9, iN, iO, iP, iQ, iR, ct, cu, bY, ae, af, et, ar, ZX float64
	var iS, tm, na, iT, ZY, iU, tn, to, Ez, EA, iV, nb, tp, fP, tq, aY float64
	var aZ, ZZ, tr, Z0, EB, Z1, ts, Z2, EC, nc, Z3, tt, cZ, nd, iW, iX float64
	var iY, iZ, i0, Z4, tu, Z5, ED, ne, nf, ng, nh, ni, tv, t, u, v float64
	var w, x float64
	var Z6, fQ, av, Z7, i1, ag, al, bZ, c0, EE, EF, tw, i2, tx, D, Z8 float32
	var i3, c1, EG, ty, i4, Z, EH, tz, c2, EI, tA, i5, tB, Z9, i6, EJ float32
	var aaa, y float32
	var eu, EK, EL, ev, EM, EN, ew, EO, EP, ex, EQ, ER, ES, ET int64
	aw = 0
	iv = float64(0)
	EU = m.G1
	if EU == 2 {
		goto aW
	}
	b0 = l0
	ey = l1
	fR = aw
	tC = aw
	fS = aw
	tD = aw
	fT = aw
	ez = aw
	B = aw
	eA = aw
	eB = aw
	eC = aw
	eD = aw
	fI = iv
	fJ = iv
	fK = iv
	fL = iv
	fM = iv
	fQ = float32(0)
aX:
	Fc = m.G1
	if Fc == 2 {
		goto aY
	}
	d = aw
aZ:
	Fj = m.G1
	if Fj == 0 {
		goto a0
	}
	i7 = tC
	c = tD
a1:
	Fl = m.G1
	if Fl == 0 {
		goto a2
	}
	nj = i7
	i8 = fS
	i9 = fT
a3:
	Fn = m.G1
	if Fn == 0 {
		goto a4
	}
	nl = fR
	nm = nj
a5:
	Fo = m.G1
	tK = 0
	if base.B2i32(Fo == tK)|base.B2i32(d == tK) != 0 {
		goto a6
	}
a7:
	Fq = m.G1
	if Fq == 0 {
		goto a8
	}
	tL = nl
	tM = nm
a9:
	Fr = m.G1
	if Fr == 0 {
		goto ba
	}
	tQ = tM
	tR = i8
	tS = i9
bb:
	ab = b0
	aJ = ey
	fV = tL
	ja = tQ
	I = tR
	bl = tS
	bm = ez
	a0 = eA
	a1 = eB
	a2 = eC
	ax = eD
	aW = fI
	O = fJ
	K = fK
	L = fL
	N = fM
	av = fQ
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ft = m.G1
	if Ft != 0 {
		goto bc
	}
	nn = base.B2i32(aJ == 0)
bd:
	Fu = m.G1
	if Fu == 0 {
		goto be
	}
	dp = fV
	dq = nn
bf:
	Fw = m.G1
	if Fw == 0 {
		goto bg
	}
	jb = dq
bh:
	Fy = m.G1
	if jb != 0 {
		goto bi
	}
	tX = 1
bj:
	if tX != 0 {
		goto bk
	}
bl:
	Ge = m.G1
	if Ge == 0 {
		goto bm
	}
	eE = aJ
	jg = dp
	eF = jb
bn:
	Gg = m.G1
	if Gg == 0 {
		goto bo
	}
	jh = jg
bp:
	Gh = m.G1
	if Gh == 0 {
		goto bq
	}
	ji = eE
	fX = jh
	jj = bl
br:
	Gi = m.G1
	if base.B2i32(Gi == 0)|base.B2i32(d == 2) != 0 {
		goto bs
	}
	nt = eF
bt:
	Gl = m.G1
	if Gl == 0 {
		eG = ji
		eH = fX
		bn = nt
		nx = jj
		goto P
	}
	jk = ji
	ul = fX
	jl = nt
	um = jj
bu:
	Gm = m.G1
	if Gm == 0 {
		goto bv
	}
	nv = jk
	jm = ul
	nw = um
bw:
	Gn = m.G1
	if base.B2i32(Gn == 0)|base.B2i32(d == 3) != 0 {
		goto bx
	}
	uq = jl
by:
	eG = nv
	eH = jm
	bn = uq
	nx = nw
P:
	Gq = m.G1
	if Gq == 0 {
		goto bz
	}
	c3 = nx
	b1 = bm
bA:
	Gr = m.G1
	if eG != 0 {
		goto bB
	}
	us = 1
bC:
	if us != 0 {
		goto bD
	}
	fY = eG
	nO = eH
	jn = a0
	fZ = a1
	jo = a2
	ix = aW
bE:
	GJ = m.G1
	if GJ == 0 {
		goto bF
	}
	nQ = nO
	jp = c3
	bp = jn
	ds = jo
	eJ = ax
bG:
	GL = m.G1
	if base.B2i32(GL == 0)|base.B2i32(d == 6) != 0 {
		goto bH
	}
	iy = ix
bI:
	GN = m.G1
	if GN == 0 {
		goto bJ
	}
	nV = nQ
	nW = jp
	nX = bp
	nY = ds
	nZ = eJ
	sX = iy
bK:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(d == 7) != 0 {
		goto bL
	}
bM:
	n0 = nV
	n1 = nW
	dt = nX
	du = fZ
	dv = nY
	dw = nZ
	en = sX
Q:
	GZ = m.G1
	if GZ == 0 {
		goto bN
	}
	jq = fY
	eK = n0
	jr = n1
bO:
	G3 = m.G1
	if G3 == 0 {
		goto bP
	}
	f0 = jq
	js = jr
bQ:
	G4 = m.G1
	if base.B2i32(G4 == 0)|base.B2i32(d == 8) != 0 {
		goto bR
	}
	n2 = bn
bS:
	G7 = m.G1
	if G7 == 0 {
		f2 = f0
		dx = eK
		aL = n2
		cw = js
		c4 = dt
		c5 = du
		c6 = dv
		c7 = dw
		do = en
		goto j
	}
	u9 = f0
	f1 = n2
	eL = js
bT:
	G8 = m.G1
	if G8 == 0 {
		goto bU
	}
	jt = u9
	n3 = eL
bV:
	Ha = m.G1
	if base.B2i32(Ha == 0)|base.B2i32(d == 9) != 0 {
		goto bW
	}
	vb = f1
bX:
	f2 = jt
	dx = eK
	aL = vb
	cw = n3
	c4 = dt
	c5 = du
	c6 = dv
	c7 = dw
	do = en
j:
	Hd = m.G1
	if Hd == 0 {
		goto bY
	}
	jv = ab
	n7 = f2
	f4 = b1
	i1 = av
bZ:
	Hi = m.G1
	if base.B2i32(Hi == 0)|base.B2i32(d == 10) != 0 {
		goto b0
	}
	dy = n7
b1:
	HT = m.G1
	if HT == 0 {
		goto b2
	}
	jx = jv
	jy = dx
	f7 = aL
	dA = I
b3:
	HZ = m.G1
	if HZ == 0 {
		goto b4
	}
	og = jy
b5:
	H0 = m.G1
	if base.B2i32(H0 == 0)|base.B2i32(d == 11) != 0 {
		goto b6
	}
b7:
	oh = og
R:
	H2 = m.G1
	if H2 == 0 {
		goto b8
	}
	ac = jx
	bq = dy
	eM = oh
	vn = f7
	J = dA
	vo = cw
	cb = f4
	bf = c4
	bg = c5
	bh = c6
	aM = c7
	be = do
	ag = i1
b9:
	H3 = m.G1
	if H3 == 0 {
		goto ca
	}
	oi = vn
	jz = vo
cb:
	H4 = m.G1
	if H4 == 0 {
		goto cc
	}
	jA = oi
	jB = jz
cd:
	H5 = m.G1
	if base.B2i32(H5 == 0)|base.B2i32(d == 12) != 0 {
		goto ce
	}
	jC = jA
cf:
	H8 = m.G1
	if H8 == 0 {
		goto cg
	}
	vu = jC
ch:
	vv = vu
	vw = jB
ci:
	H9 = m.G1
	if H9 == 0 {
		goto cj
	}
	f8 = vv
	jD = vw
ck:
	Ib = m.G1
	if f8 != 0 {
		goto cl
	}
	vx = 1
cm:
	if vx != 0 {
		goto cn
	}
	jE = f8
co:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(d == 14) != 0 {
		goto cp
	}
	vz = bq
cq:
	c8 = vz
	ok = jE
	c9 = jD
S:
	Ij = m.G1
	if Ij == 0 {
		goto cr
	}
	f9 = ok
cs:
	Il = m.G1
	if f9 != 0 {
		goto ct
	}
	vA = 1
cu:
	if vA != 0 {
		goto cv
	}
	jF = f9
cw:
	Iq = m.G1
	if Iq == 0 {
		goto cx
	}
	jG = eM
cy:
	Ir = m.G1
	if base.B2i32(Ir == 0)|base.B2i32(d == 16) != 0 {
		goto cz
	}
	dB = jF
cA:
	Iu = m.G1
	if Iu == 0 {
		goto cB
	}
	cx = jG
cC:
	Iv = m.G1
	if base.B2i32(Iv == 0)|base.B2i32(d == 17) != 0 {
		goto cD
	}
	om = c8
cE:
	Iy = m.G1
	if Iy != 0 {
		goto cF
	}
	ga = om >> 1
cG:
	Iz = m.G1
	if Iz == 0 {
		goto cH
	}
	gb = c9
cI:
	IB = m.G1
	if gb != 0 {
		goto cJ
	}
	vD = 1
cK:
	if vD != 0 {
		goto cL
	}
	jH = gb
cM:
	IG = m.G1
	if IG != 0 {
		goto cN
	}
	oo = 0 - ga
cO:
	IH = m.G1
	if base.B2i32(IH == 0)|base.B2i32(d == 19) != 0 {
		goto cP
	}
	vF = dB
cQ:
	gc = oo
	b2 = vF
	vG = jH
cR:
	IK = m.G1
	if IK == 0 {
		goto cS
	}
	da = vG
	aC = cb
cT:
	IL = m.G1
	if gc != 0 {
		goto cU
	}
	vI = 1
cV:
	if vI != 0 {
		goto cW
	}
	gd = gc
	oF = cx
	jI = bf
	ge = bg
	jJ = bh
	iA = be
cX:
	I3 = m.G1
	if I3 == 0 {
		goto cY
	}
	oH = oF
	jK = da
	bs = jI
	dD = jJ
	eO = aM
cZ:
	I5 = m.G1
	if base.B2i32(I5 == 0)|base.B2i32(d == 22) != 0 {
		goto c0
	}
	iB = iA
c1:
	I7 = m.G1
	if I7 == 0 {
		goto c2
	}
	oM = oH
	oN = jK
	oO = bs
	oP = dD
	oQ = eO
	s0 = iB
c3:
	Jh = m.G1
	if base.B2i32(Jh == 0)|base.B2i32(d == 23) != 0 {
		goto c4
	}
c5:
	oR = oM
	oS = oN
	dE = oO
	dF = ge
	dG = oP
	dH = oQ
	eo = s0
T:
	Jj = m.G1
	if Jj == 0 {
		goto c6
	}
	jL = gd
	eP = oR
	jM = oS
c7:
	Jk = m.G1
	if Jk == 0 {
		goto c8
	}
	gf = jL
	jN = jM
c9:
	Jl = m.G1
	if base.B2i32(Jl == 0)|base.B2i32(d == 24) != 0 {
		goto da
	}
	oT = b2
db:
	Jo = m.G1
	if Jo == 0 {
		gh = gf
		eR = eP
		ap = oT
		bt = jN
		bu = dE
		bv = dF
		bw = dG
		bx = dH
		bS = eo
		goto k
	}
	wp = gf
	gg = oT
	eQ = jN
dc:
	Jp = m.G1
	if Jp == 0 {
		goto dd
	}
	jO = wp
	oU = eQ
de:
	Jr = m.G1
	if base.B2i32(Jr == 0)|base.B2i32(d == 25) != 0 {
		goto df
	}
	wr = gg
dg:
	gh = jO
	eR = eP
	ap = wr
	bt = oU
	bu = dE
	bv = dF
	bw = dG
	bx = dH
	bS = eo
k:
	Ju = m.G1
	if Ju != 0 {
		goto dh
	}
	oV = base.B2i32(ap == 0)
di:
	Jv = m.G1
	if Jv == 0 {
		goto dj
	}
	jP = oV
	eS = eR
dk:
	Jy = m.G1
	if base.B2i32(Jy == 0)|base.B2i32(d == 26) != 0 {
		goto dl
	}
	jQ = jP
dm:
	JB = m.G1
	if JB == 0 {
		goto dn
	}
	wB = jQ
	oX = eS
do:
	JC = m.G1
	if JC == 0 {
		goto dp
	}
	wD = wB
dq:
	jR = wD
	dI = oX
y:
	JD = m.G1
	if JD == 0 {
		goto dr
	}
	jS = jR
ds:
	JF = m.G1
	if jS != 0 {
		goto dt
	}
	wE = 1
du:
	if wE != 0 {
		goto dv
	}
dw:
	Kl = m.G1
	if Kl == 0 {
		goto dx
	}
	gk = jS
	jX = ap
dy:
	Kn = m.G1
	if base.B2i32(Kn == 0)|base.B2i32(d == 28) != 0 {
		goto dz
	}
	o1 = jX
dA:
	Kq = m.G1
	if Kq == 0 {
		ei = ac
		DV = gk
		mI = dI
		bk = o1
		ej = J
		fG = c
		mJ = d
		fH = bt
		sy = aC
		mK = B
		mL = bu
		mM = bv
		mN = bw
		mO = bx
		ne = bS
		nf = O
		ng = K
		nh = L
		ni = N
		tB = ag
		goto dB
	}
	ad = ac
	o2 = gk
	dJ = dI
	jY = o1
	aa = J
	dK = bt
	db = aC
	ah = bu
	bi = bv
	ai = bw
	aj = bx
	Ef = bS
	al = ag
dC:
	Kr = m.G1
	if Kr == 0 {
		goto dD
	}
	j0 = o2
	mU = Ef
	X = O
dE:
	Ks = m.G1
	if Ks == 0 {
		goto dF
	}
	j1 = j0
dG:
	Ku = m.G1
	if base.B2i32(Ku == 0)|base.B2i32(d == 29) != 0 {
		goto dH
	}
	gl = j1
dI:
	Kx = m.G1
	if gl != 0 {
		goto dJ
	}
	wX = 1
dK:
	if wX == 0 {
		o4 = gl
		goto U
	}
	Ky = m.G1
	if base.B2i32(Ky == 0)|base.B2i32(d == 30) != 0 {
		goto dL
	}
dM:
	o4 = gl
U:
	KA = m.G1
	if KA == 0 {
		goto dN
	}
	o6 = o4
	gm = jY
	s2 = mU
	s3 = K
	ao = L
	Y = N
dO:
	KB = m.G1
	if KB == 0 {
		goto dP
	}
	o8 = o6
	fN = s2
	iD = s3
dQ:
	KC = m.G1
	if base.B2i32(KC == 0)|base.B2i32(d == 31) != 0 {
		goto dR
	}
	gp = gm
dS:
	Le = m.G1
	if Le == 0 {
		goto dT
	}
	gq = o8
dU:
	Lg = m.G1
	if gq != 0 {
		goto dV
	}
	xb = 1
dW:
	if xb != 0 {
		goto dX
	}
	j8 = gq
dY:
	Ll = m.G1
	if Ll != 0 {
		goto dZ
	}
	s5 = base.F64_mul(iD, float64(2.13447717e+08))
d0:
	Lm = m.G1
	if base.B2i32(Lm == 0)|base.B2i32(d == 33) != 0 {
		goto d1
	}
	xd = j8
d2:
	aD = xd
	xe = gp
	Em = fN
	s6 = s5
d3:
	Lp = m.G1
	if Lp == 0 {
		goto d4
	}
	gr = dJ
	eT = xe
	gs = dK
	aI = Em
	iE = s6
d5:
	Lq = m.G1
	if Lq == 0 {
		goto d6
	}
	gt = db
d7:
	Ls = m.G1
	if gt != 0 {
		goto d8
	}
	xi = 1
d9:
	if xi != 0 {
		goto ea
	}
	ka = gt
eb:
	Lx = m.G1
	if Lx == 0 {
		goto ec
	}
	pg = gs
	s7 = iE
ed:
	Ly = m.G1
	if base.B2i32(Ly == 0)|base.B2i32(d == 35) != 0 {
		goto ee
	}
	xk = eT
ef:
	aO = xk
	by = pg
	xl = ka
	a4 = s7
eg:
	LB = m.G1
	if LB != 0 {
		goto eh
	}
	ph = base.B2i32(aO == 0)
ei:
	LC = m.G1
	if LC == 0 {
		goto ej
	}
	kb = ph
	gu = xl
	eU = bi
ek:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(d == 36) != 0 {
		goto el
	}
	kc = kb
em:
	LI = m.G1
	if LI == 0 {
		goto en
	}
	xs = kc
	pk = gu
	pl = eU
eo:
	LJ = m.G1
	if LJ == 0 {
		goto ep
	}
	xu = xs
eq:
	kd = xu
	ke = pk
	ce = pl
z:
	LK = m.G1
	if LK == 0 {
		goto er
	}
	pm = kd
	kf = aO
	bz = ke
es:
	LN = m.G1
	if base.B2i32(LN == 0)|base.B2i32(d == 37) != 0 {
		goto et
	}
	a5 = kf
eu:
	LQ = m.G1
	if LQ != 0 {
		goto ev
	}
	pn = base.B2i32(a5&1 == 0)
ew:
	LR = m.G1
	if LR == 0 {
		goto ex
	}
	kg = pn
ey:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(d == 38) != 0 {
		goto ez
	}
	kh = kg
eA:
	LW = m.G1
	if LW == 0 {
		goto eB
	}
	xC = kh
eC:
	xD = xC
eD:
	LX = m.G1
	if LX == 0 {
		goto eE
	}
	gv = xD
	ki = by
eF:
	LY = m.G1
	if base.B2i32(LY == 0)|base.B2i32(d == 39) != 0 {
		goto eG
	}
	po = a5
eH:
	L2 = m.G1
	if L2 == 0 {
		W = ad
		bb = aD
		fi = gv
		T = po
		A = aa
		dj = ki
		fj = bz
		fk = B
		cP = ah
		cl = ce
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	xF = gv
	gw = po
	kj = ki
eI:
	L6 = m.G1
	if L6 == 0 {
		goto eJ
	}
	kk = xF
	gx = ce
eK:
	Ma = m.G1
	if base.B2i32(Ma == 0)|base.B2i32(d == 40) != 0 {
		goto eL
	}
	kl = kk
eM:
	Md = m.G1
	if Md == 0 {
		goto eN
	}
	xI = kl
eO:
	xJ = xI
	km = gw
	pp = kj
	kn = gx
eP:
	Me = m.G1
	if Me == 0 {
		goto eQ
	}
	gy = xJ
	ko = pp
eR:
	Mf = m.G1
	if base.B2i32(Mf == 0)|base.B2i32(d == 41) != 0 {
		goto eS
	}
	pq = km
eT:
	Mi = m.G1
	if Mi == 0 {
		W = ad
		bb = aD
		fi = gy
		T = pq
		A = aa
		dj = ko
		fj = bz
		fk = B
		cP = ah
		cl = kn
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	bA = ad
	cz = aD
	bB = gy
	pr = pq
	bC = aa
	b3 = ko
	bD = bz
	bE = ah
	bF = kn
	bG = ai
	bH = aj
	bT = aI
	bU = X
	bV = a4
	bW = ao
	bX = Y
	bZ = al
V:
	Mj = m.G1
	if Mj == 0 {
		goto eU
	}
	kp = pr
eV:
	Ml = m.G1
	if base.B2i32(Ml == 0)|base.B2i32(d == 42) != 0 {
		goto eW
	}
	kq = kp
eX:
	Mo = m.G1
	if Mo == 0 {
		goto eY
	}
	gz = kq
eZ:
	Mr = m.G1
	if gz != 0 {
		goto e0
	}
	xL = 1
e1:
	if xL != 0 {
		goto e2
	}
	kr = gz
e3:
	Mw = m.G1
	if base.B2i32(Mw == 0)|base.B2i32(d == 44) != 0 {
		goto e4
	}
	bj = cz
e5:
	Mz = m.G1
	if Mz == 0 {
		goto e6
	}
	ks = kr
e7:
	MB = m.G1
	if base.B2i32(MB == 0)|base.B2i32(d == 45) != 0 {
		goto e8
	}
	kt = ks
e9:
	ME = m.G1
	if ME == 0 {
		goto fa
	}
	pu = kt
	pv = b3
fb:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(d == 46) != 0 {
		goto fc
	}
fd:
	MJ = m.G1
	if MJ == 0 {
		goto fe
	}
	cA = bA
	aP = bj
	cB = bB
	pw = pu
	cC = bC
	cD = pv
	cE = bD
	cF = bE
	cG = bF
	cH = bG
	cI = bH
	cr = bT
	cs = bU
	cW = bV
	cX = bW
	cY = bX
	c0 = bZ
W:
	MK = m.G1
	if MK == 0 {
		goto ff
	}
	kv = cA
	xV = aP
	xW = cB
	kw = pw
	cJ = cC
	kx = cD
	pz = cE
	xX = cF
	xY = cG
	xZ = cH
	x0 = cI
	Ew = cr
	s8 = cs
	s9 = cW
	ta = cX
	tb = cY
	EE = c0
fg:
	MO = m.G1
	if MO == 0 {
		goto fh
	}
	ky = xV
	kz = xW
	kA = B
	kB = xX
	kC = xY
	kD = xZ
	kE = x0
	m8 = Ew
	tw = EE
fi:
	MT = m.G1
	if base.B2i32(MT == 0)|base.B2i32(d == 47) != 0 {
		goto fj
	}
	pC = ky
fk:
	MW = m.G1
	if MW == 0 {
		dm = pC
		dn = c
		goto b
	}
	eV = kv
	gB = pC
	gC = kz
	gD = kw
	gE = cJ
	gF = kx
	gG = pz
	gH = kA
	gI = kB
	gJ = kC
	gK = kD
	gL = kE
	iF = m8
	iG = s8
	iH = s9
	iI = ta
	iJ = tb
	i2 = tw
A:
	MX = m.G1
	if base.B2i32(MX == 0)|base.B2i32(d == 48) != 0 {
		goto fl
	}
fm:
	MZ = m.G1
	if MZ == 0 {
		goto fn
	}
	x2 = eV
	pD = gB
	pE = gC
	pF = gD
	pG = gE
	pH = gF
	pI = gG
	pJ = gH
	pK = gI
	pL = gJ
	pM = gK
	pN = gL
	tc = iF
	td = iG
	te = iH
	tf = iI
	tg = iJ
	tx = i2
fo:
	M0 = m.G1
	if M0 == 0 {
		goto fp
	}
	kF = x2
fq:
	M2 = m.G1
	if base.B2i32(M2 == 0)|base.B2i32(d == 49) != 0 {
		goto fr
	}
fs:
	M4 = m.G1
	if M4 == 0 {
		goto ft
	}
	C = kF
	a6 = pD
	bI = pE
	eW = pF
	z = pG
	a7 = pH
	ay = pI
	cK = pJ
	U = pK
	V = pL
	P = pM
	R = pN
	Q = tc
	E = td
	F = te
	G = tf
	H = tg
	D = tx
f:
	M5 = m.G1
	if M5 == 0 {
		goto fu
	}
	kG = eW
fv:
	M7 = m.G1
	if base.B2i32(M7 == 0)|base.B2i32(d == 50) != 0 {
		goto fw
	}
	kH = kG
fx:
	Na = m.G1
	if kH != 0 {
		goto fy
	}
	x3 = 1
fz:
	if x3 != 0 {
		goto fA
	}
fB:
	Nd = m.G1
	if Nd == 0 {
		goto fC
	}
	kI = kH
fD:
	Ne = m.G1
	if base.B2i32(Ne == 0)|base.B2i32(d == 52) != 0 {
		goto fE
	}
	az = cK
fF:
	Nh = m.G1
	if Nh != 0 {
		goto fG
	}
	kJ = base.B2i32(az == 0)
fH:
	Ni = m.G1
	if Ni == 0 {
		goto fI
	}
	gM = kJ
fJ:
	Nk = m.G1
	if gM != 0 {
		goto fK
	}
	x6 = 1
fL:
	if x6 != 0 {
		goto fM
	}
	kK = gM
fN:
	Np = m.G1
	if base.B2i32(Np == 0)|base.B2i32(d == 54) != 0 {
		goto fO
	}
	x8 = a6
fP:
	dM = x8
	x9 = kK
fQ:
	Ns = m.G1
	if Ns == 0 {
		goto fR
	}
	gN = x9
fS:
	Nu = m.G1
	if gN != 0 {
		goto fT
	}
	ya = 1
fU:
	if ya != 0 {
		goto fV
	}
	kL = gN
fW:
	Nz = m.G1
	if Nz == 0 {
		goto fX
	}
	kM = bI
fY:
	NA = m.G1
	if base.B2i32(NA == 0)|base.B2i32(d == 56) != 0 {
		goto fZ
	}
	a3 = kL
f0:
	ND = m.G1
	if ND == 0 {
		goto f1
	}
	gO = kM
f2:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(d == 57) != 0 {
		goto f3
	}
	dN = dM
f4:
	NH = m.G1
	if NH == 0 {
		goto f5
	}
	gP = a7
f6:
	NJ = m.G1
	if gP != 0 {
		goto f7
	}
	yd = 1
f8:
	if yd != 0 {
		goto f9
	}
	kN = gP
ga:
	NO = m.G1
	if NO == 0 {
		goto gb
	}
	kO = gO
gc:
	NP = m.G1
	if base.B2i32(NP == 0)|base.B2i32(d == 59) != 0 {
		goto gd
	}
	eX = kN
ge:
	NS = m.G1
	if NS == 0 {
		goto gf
	}
	kP = kO
gg:
	NT = m.G1
	if base.B2i32(NT == 0)|base.B2i32(d == 60) != 0 {
		goto gh
	}
	kQ = dN
gi:
	NW = m.G1
	if NW == 0 {
		goto gj
	}
	gQ = kP
gk:
	NX = m.G1
	if base.B2i32(NX == 0)|base.B2i32(d == 61) != 0 {
		goto gl
	}
	dO = kQ
gm:
	N0 = m.G1
	if N0 == 0 {
		goto gn
	}
	gR = ay
gp:
	N2 = m.G1
	if gR != 0 {
		goto gq
	}
	yh = 1
gr:
	if yh != 0 {
		goto gs
	}
	kR = gR
gt:
	N7 = m.G1
	if N7 == 0 {
		goto gu
	}
	kS = gQ
	cf = eX
gv:
	N8 = m.G1
	if base.B2i32(N8 == 0)|base.B2i32(d == 63) != 0 {
		goto gw
	}
	kT = kR
gx:
	Ob = m.G1
	if Ob == 0 {
		goto gy
	}
	kU = kS
gz:
	Oc = m.G1
	if base.B2i32(Oc == 0)|base.B2i32(d == 64) != 0 {
		goto gA
	}
	kV = dO
gB:
	Of = m.G1
	if Of == 0 {
		goto gC
	}
	kW = kU
	dd = kT
gD:
	Og = m.G1
	if base.B2i32(Og == 0)|base.B2i32(d == 65) != 0 {
		goto gE
	}
	de = kV
gF:
	Oj = m.G1
	if Oj != 0 {
		goto gG
	}
	dP = base.B2i32(az == 0)
gH:
	Ok = m.G1
	if Ok == 0 {
		goto gI
	}
	gS = az
gJ:
	Om = m.G1
	if gS != 0 {
		goto gK
	}
	yl = 1
gL:
	if yl != 0 {
		goto gM
	}
	kX = gS
gN:
	Or = m.G1
	if base.B2i32(Or == 0)|base.B2i32(d == 67) != 0 {
		goto gO
	}
	kY = a3
gP:
	Ou = m.G1
	if Ou == 0 {
		goto gQ
	}
	gT = kX
gR:
	Ow = m.G1
	if gT != 0 {
		goto gS
	}
	yn = 1
gT:
	if yn != 0 {
		goto gU
	}
	kZ = gT
gV:
	OB = m.G1
	if OB == 0 {
		goto gW
	}
	pU = cf
	pV = dd
gX:
	OC = m.G1
	if base.B2i32(OC == 0)|base.B2i32(d == 69) != 0 {
		goto gY
	}
	yq = de
gZ:
	aQ = yq
	aE = kY
	a8 = pU
	bJ = pV
	yr = kZ
g0:
	OF = m.G1
	if OF != 0 {
		goto g1
	}
	pW = base.B2i32(aQ == 0)
g2:
	OG = m.G1
	if OG == 0 {
		goto g3
	}
	k0 = pW
	gU = yr
	eY = V
g4:
	OJ = m.G1
	if base.B2i32(OJ == 0)|base.B2i32(d == 70) != 0 {
		goto g5
	}
	k1 = k0
g6:
	OM = m.G1
	if OM == 0 {
		goto g7
	}
	yy = k1
	pZ = gU
	p0 = eY
g8:
	ON = m.G1
	if ON == 0 {
		goto g9
	}
	yA = yy
ha:
	k2 = yA
	k3 = pZ
	cg = p0
B:
	OO = m.G1
	if OO == 0 {
		goto hb
	}
	k4 = aQ
	p1 = k2
	bK = k3
hc:
	OR = m.G1
	if base.B2i32(OR == 0)|base.B2i32(d == 71) != 0 {
		goto hd
	}
	a9 = k4
he:
	OU = m.G1
	if OU != 0 {
		goto hf
	}
	p2 = base.B2i32(a9&1 == 0)
hg:
	OV = m.G1
	if OV == 0 {
		goto hh
	}
	k5 = p2
hi:
	OX = m.G1
	if base.B2i32(OX == 0)|base.B2i32(d == 72) != 0 {
		goto hj
	}
	k6 = k5
hk:
	O0 = m.G1
	if O0 == 0 {
		goto hl
	}
	yI = k6
hm:
	yJ = yI
hn:
	O1 = m.G1
	if O1 == 0 {
		goto ho
	}
	gV = yJ
	k7 = bJ
hp:
	O2 = m.G1
	if base.B2i32(O2 == 0)|base.B2i32(d == 73) != 0 {
		goto hq
	}
	p3 = a9
hr:
	O5 = m.G1
	if O5 == 0 {
		S = p3
		eZ = gV
		df = k7
		e0 = bK
		dg = cg
		goto g
	}
	gW = p3
	yL = gV
	k8 = k7
hs:
	O6 = m.G1
	if O6 == 0 {
		goto ht
	}
	k9 = yL
	gX = cg
hu:
	O8 = m.G1
	if base.B2i32(O8 == 0)|base.B2i32(d == 74) != 0 {
		goto hv
	}
	la = k9
hw:
	Pb = m.G1
	if Pb == 0 {
		goto hx
	}
	yO = la
hy:
	lb = gW
	yP = yO
	p4 = k8
	lc = gX
hz:
	Pc = m.G1
	if Pc == 0 {
		goto hA
	}
	gY = yP
	ld = p4
hB:
	Pd = m.G1
	if base.B2i32(Pd == 0)|base.B2i32(d == 75) != 0 {
		goto hC
	}
	p5 = lb
hD:
	Pg = m.G1
	if Pg == 0 {
		S = p5
		eZ = gY
		df = ld
		e0 = bK
		dg = lc
		goto g
	}
	le = p5
	lf = gY
	gZ = ld
	g0 = bK
	g1 = lc
C:
	Ph = m.G1
	if Ph == 0 {
		goto hE
	}
	yT = le
	yU = lf
hF:
	S = yT
	eZ = yU
	df = gZ
	e0 = g0
	dg = g1
g:
	Pj = m.G1
	if Pj == 0 {
		goto hG
	}
	lg = eZ
	e9 = a8
	ak = df
	ch = e0
	fa = U
	dh = dg
	g5 = P
hH:
	Pq = m.G1
	if e9 != 0 {
		goto hI
	}
	za = 1
hJ:
	if za != 0 {
		goto hK
	}
	qt = lg
	g6 = e9
	g7 = fa
	lh = g5
	li = R
	iL = Q
hL:
	PI = m.G1
	if PI == 0 {
		goto hM
	}
	qv = qt
	lj = ch
	bM = g7
	dT = lh
	fc = li
hN:
	PK = m.G1
	if base.B2i32(PK == 0)|base.B2i32(d == 78) != 0 {
		goto hO
	}
	iM = iL
hP:
	PM = m.G1
	if PM == 0 {
		goto hQ
	}
	qA = qv
	qB = lj
	qC = bM
	qD = dT
	qE = fc
	tj = iM
hR:
	PW = m.G1
	if base.B2i32(PW == 0)|base.B2i32(d == 79) != 0 {
		goto hS
	}
hT:
	qF = qA
	dU = qB
	dV = qC
	dW = dh
	dX = qD
	dY = qE
	es = tj
X:
	PY = m.G1
	if PY == 0 {
		goto hU
	}
	lk = qF
	ll = g6
hV:
	P0 = m.G1
	if P0 == 0 {
		goto hW
	}
	g8 = lk
	lm = ll
hX:
	P1 = m.G1
	if base.B2i32(P1 == 0)|base.B2i32(d == 80) != 0 {
		goto hY
	}
	qG = aE
hZ:
	P4 = m.G1
	if P4 == 0 {
		ha = g8
		aq = qG
		at = lm
		hb = dU
		ba = dV
		cM = dW
		aF = dX
		aG = dY
		aX = es
		goto l
	}
	zP = g8
	g9 = qG
	fd = lm
h0:
	P5 = m.G1
	if P5 == 0 {
		goto h1
	}
	ln = zP
	qH = fd
h2:
	P7 = m.G1
	if base.B2i32(P7 == 0)|base.B2i32(d == 81) != 0 {
		goto h3
	}
	zR = g9
h4:
	ha = ln
	aq = zR
	at = qH
	hb = dU
	ba = dV
	cM = dW
	aF = dX
	aG = dY
	aX = es
l:
	Qa = m.G1
	if Qa != 0 {
		goto h5
	}
	qI = base.B2i32(aq == 0)
h6:
	Qb = m.G1
	if Qb == 0 {
		goto h7
	}
	lo = qI
	hc = hb
	fe = cM
h8:
	Qe = m.G1
	if base.B2i32(Qe == 0)|base.B2i32(d == 82) != 0 {
		goto h9
	}
	lp = lo
ia:
	Qh = m.G1
	if Qh == 0 {
		goto ib
	}
	zY = lp
	qL = hc
	qM = fe
ic:
	Qi = m.G1
	if Qi == 0 {
		goto id
	}
	z0 = zY
ie:
	lq = z0
	hd = qL
	d0 = qM
D:
	Qj = m.G1
	if Qj == 0 {
		goto ig
	}
	ff = lq
ih:
	Ql = m.G1
	if ff != 0 {
		goto ii
	}
	z1 = 1
ij:
	if z1 != 0 {
		goto ik
	}
il:
	Q1 = m.G1
	if Q1 == 0 {
		goto im
	}
	lv = aq
	hf = hd
in:
	Q3 = m.G1
	if base.B2i32(Q3 == 0)|base.B2i32(d == 84) != 0 {
		goto io
	}
	qQ = lv
ip:
	Q6 = m.G1
	if Q6 == 0 {
		qU = ff
		am = qQ
		qV = hf
		ck = d0
		goto iq
	}
	hg = ff
	lw = qQ
	hh = hf
	hi = d0
E:
	Q7 = m.G1
	if Q7 == 0 {
		goto ir
	}
	lx = lw
is:
	Q9 = m.G1
	if lx != 0 {
		goto it
	}
	Aj = 1
iu:
	if Aj != 0 {
		goto iv
	}
iw:
	RP = m.G1
	if RP == 0 {
		goto ix
	}
	AA = lx
iy:
	qU = hg
	am = AA
	qV = hh
	ck = hi
iq:
	RR = m.G1
	if RR == 0 {
		goto iz
	}
	qW = qU
iA:
	RS = m.G1
	if RS == 0 {
		goto iB
	}
	lC = qW
	hk = qV
iC:
	RV = m.G1
	if base.B2i32(RV == 0)|base.B2i32(d == 86) != 0 {
		goto iD
	}
	lD = lC
iE:
	RY = m.G1
	if RY == 0 {
		goto iF
	}
	AH = lD
	qZ = hk
iG:
	RZ = m.G1
	if RZ == 0 {
		goto iH
	}
	AJ = AH
iI:
	q0 = AJ
	di = qZ
Y:
	R0 = m.G1
	if R0 == 0 {
		goto iJ
	}
	hl = q0
iK:
	R2 = m.G1
	if hl != 0 {
		goto iL
	}
	AK = 1
iM:
	if AK != 0 {
		goto iN
	}
	AM = hl
iO:
	R6 = m.G1
	if R6 == 0 {
		goto iP
	}
	lF = C
	hn = S
	ho = AM
iQ:
	R9 = m.G1
	if ho != 0 {
		goto iR
	}
	AS = 1
iS:
	if AS != 0 {
		goto iT
	}
	lG = lF
iU:
	Se = m.G1
	if Se == 0 {
		goto iV
	}
	i3 = D
iW:
	Sf = m.G1
	if base.B2i32(Sf == 0)|base.B2i32(d == 89) != 0 {
		goto iX
	}
	d2 = hn
iY:
	SQ = m.G1
	if SQ == 0 {
		goto iZ
	}
	lI = lG
	lJ = ho
	hr = am
	d4 = z
i0:
	SW = m.G1
	if SW == 0 {
		goto i1
	}
	rb = lJ
i2:
	SX = m.G1
	if base.B2i32(SX == 0)|base.B2i32(d == 90) != 0 {
		goto i3
	}
i4:
	rc = rb
Z:
	SZ = m.G1
	if SZ == 0 {
		goto i5
	}
	bN = lI
	b4 = d2
	d5 = rc
	b5 = hr
	aH = d4
	d6 = di
	c1 = i3
c:
	S0 = m.G1
	if S0 == 0 {
		goto i6
	}
	lL = bN
	ht = d5
	lM = d6
	fg = ba
i7:
	S3 = m.G1
	if ht != 0 {
		goto i8
	}
	A8 = 1
i9:
	if A8 == 0 {
		lO = lL
		lP = ht
		hu = lM
		goto aa
	}
	S4 = m.G1
	if base.B2i32(S4 == 0)|base.B2i32(d == 91) != 0 {
		goto ja
	}
jb:
	S6 = m.G1
	if S6 == 0 {
		goto jc
	}
	re = lL
	rf = ht
	rg = lM
jd:
	S7 = m.G1
	if base.B2i32(S7 == 0)|base.B2i32(d == 92) != 0 {
		goto je
	}
jf:
	S9 = m.G1
	if S9 == 0 {
		goto jg
	}
	Bb = re
jh:
	lO = Bb
	lP = rf
	hu = rg
aa:
	Tb = m.G1
	if Tb == 0 {
		goto ji
	}
	lQ = lO
	m9 = aX
	ty = c1
jj:
	Tc = m.G1
	if base.B2i32(Tc == 0)|base.B2i32(d == 93) != 0 {
		goto jk
	}
	rh = b4
jl:
	Tf = m.G1
	if Tf == 0 {
		dm = rh
		dn = c
		goto b
	}
	hv = lQ
	hw = rh
	lR = lP
	lS = b5
	d7 = aH
	hx = at
	hy = ak
	hz = hu
	hA = fg
	hB = ck
	hC = aF
	hD = aG
	iN = m9
	iO = E
	iP = F
	iQ = G
	iR = H
	i4 = ty
F:
	Tg = m.G1
	if Tg == 0 {
		goto jm
	}
	Be = lR
	Bf = lS
jn:
	W = hv
	bb = hw
	fi = Be
	T = Bf
	A = d7
	dj = hx
	fj = hy
	fk = hz
	cP = hA
	cl = hB
	cm = hC
	cQ = hD
	ct = iN
	cu = iO
	bY = iP
	ae = iQ
	af = iR
	Z = i4
e:
	Ti = m.G1
	if Ti == 0 {
		goto jo
	}
	hK = fi
	an = dj
	fq = fj
	aA = fk
	hL = cP
	fr = cl
	hM = cm
	ar = bY
jp:
	Tn = m.G1
	if hK != 0 {
		goto jq
	}
	Br = 1
jr:
	if Br != 0 {
		goto js
	}
	rA = hK
	hN = fq
	lZ = hL
	hO = fr
	l2 = hM
	l3 = cQ
	iT = ct
jt:
	TF = m.G1
	if TF == 0 {
		goto ju
	}
	rC = rA
	l4 = hN
	bP = lZ
	ea = l2
	ft = l3
jv:
	TH = m.G1
	if base.B2i32(TH == 0)|base.B2i32(d == 96) != 0 {
		goto jw
	}
	iU = iT
jx:
	TJ = m.G1
	if TJ == 0 {
		goto jy
	}
	rH = rC
	rI = l4
	rJ = bP
	rK = ea
	rL = ft
	tn = iU
jz:
	TT = m.G1
	if base.B2i32(TT == 0)|base.B2i32(d == 97) != 0 {
		goto jA
	}
jB:
	rM = rH
	fu = rI
	fv = rJ
	fw = hO
	fx = rK
	fy = rL
	to = tn
ab:
	TV = m.G1
	if TV == 0 {
		goto jC
	}
	l5 = rM
	iV = to
	nb = cu
jD:
	TX = m.G1
	if TX == 0 {
		goto jE
	}
	l6 = l5
	tp = nb
jF:
	TY = m.G1
	if base.B2i32(TY == 0)|base.B2i32(d == 98) != 0 {
		goto jG
	}
	B4 = bb
jH:
	hP = B4
	B5 = l6
	fP = tp
jI:
	T1 = m.G1
	if T1 == 0 {
		goto jJ
	}
	l7 = B5
	tq = fP
jK:
	T3 = m.G1
	if base.B2i32(T3 == 0)|base.B2i32(d == 99) != 0 {
		goto jL
	}
	B7 = hP
jM:
	aB = B7
	rN = l7
	rO = fu
	b6 = fv
	eb = fw
	bc = fx
	bd = fy
	aY = iV
	aZ = tq
ac:
	T6 = m.G1
	if T6 != 0 {
		goto jN
	}
	rP = base.B2i32(aB == 0)
jO:
	T7 = m.G1
	if T7 == 0 {
		goto jP
	}
	l8 = rP
	hQ = rO
	fz = eb
jQ:
	Ua = m.G1
	if base.B2i32(Ua == 0)|base.B2i32(d == 100) != 0 {
		goto jR
	}
	l9 = l8
jS:
	Ud = m.G1
	if Ud == 0 {
		goto jT
	}
	Ce = l9
	rS = hQ
	rT = fz
jU:
	Ue = m.G1
	if Ue == 0 {
		goto jV
	}
	Cg = Ce
jW:
	ma = Cg
	hR = rS
	ed = rT
G:
	Uf = m.G1
	if Uf == 0 {
		goto jX
	}
	fA = ma
jY:
	Uh = m.G1
	if fA != 0 {
		goto jZ
	}
	Ch = 1
j0:
	if Ch != 0 {
		goto j1
	}
j2:
	UX = m.G1
	if UX == 0 {
		goto j3
	}
	hT = aB
	mf = hR
j4:
	UZ = m.G1
	if base.B2i32(UZ == 0)|base.B2i32(d == 102) != 0 {
		goto j5
	}
	rX = mf
j6:
	U2 = m.G1
	if U2 == 0 {
		r1 = hT
		mm = fA
		b7 = rX
		cU = ed
		goto j7
	}
	mg = hT
	hU = fA
	hV = rX
	hW = ed
H:
	U3 = m.G1
	if U3 == 0 {
		goto j8
	}
	mh = mg
j9:
	U5 = m.G1
	if mh != 0 {
		goto ka
	}
	Cz = 1
kb:
	if Cz != 0 {
		goto kc
	}
kd:
	VL = m.G1
	if VL == 0 {
		goto ke
	}
	CQ = hV
kf:
	r1 = mh
	mm = hU
	b7 = CQ
	cU = hW
j7:
	VN = m.G1
	if VN == 0 {
		goto kg
	}
	r2 = r1
kh:
	VO = m.G1
	if VO == 0 {
		goto ki
	}
	mn = r2
	fB = mm
kj:
	VR = m.G1
	if base.B2i32(VR == 0)|base.B2i32(d == 104) != 0 {
		goto kk
	}
	mo = mn
kl:
	VU = m.G1
	if VU == 0 {
		goto km
	}
	C0 = mo
	r4 = fB
kn:
	VV = m.G1
	if VV == 0 {
		goto ko
	}
	C2 = C0
kp:
	r5 = C2
	hZ = r4
ad:
	VW = m.G1
	if VW == 0 {
		goto kq
	}
	h0 = r5
kr:
	VY = m.G1
	if h0 != 0 {
		goto ks
	}
	C3 = 1
kt:
	if C3 != 0 {
		goto ku
	}
	C5 = h0
kv:
	V2 = m.G1
	if V2 == 0 {
		goto kw
	}
	h2 = W
	mq = C5
	h3 = hZ
	h4 = T
kx:
	V5 = m.G1
	if h3 != 0 {
		goto ky
	}
	Db = 1
kz:
	if Db != 0 {
		goto kA
	}
	r8 = mq
kB:
	Wa = m.G1
	if Wa == 0 {
		goto kC
	}
	mr = r8
	nc = aY
	tz = Z
kD:
	Wb = m.G1
	if base.B2i32(Wb == 0)|base.B2i32(d == 107) != 0 {
		goto kE
	}
	sp = mr
kF:
	Xs = m.G1
	if Xs == 0 {
		dm = sp
		dn = c
		goto b
	}
	bR = h2
	eg = sp
	eh = h3
	b8 = h4
	cZ = nc
	c2 = tz
d:
	Xt = m.G1
	if Xt == 0 {
		goto kG
	}
	mw = bR
	mx = eg
	h8 = eh
	fD = aA
	fE = b6
kH:
	Xw = m.G1
	if h8 != 0 {
		goto kI
	}
	Dz = 1
kJ:
	if Dz == 0 {
		h9 = mw
		mz = mx
		mA = h8
		goto ae
	}
	Xx = m.G1
	if base.B2i32(Xx == 0)|base.B2i32(d == 108) != 0 {
		goto kK
	}
kL:
	Xz = m.G1
	if Xz == 0 {
		goto kM
	}
	sr = mw
	ss = mx
	st = h8
kN:
	XA = m.G1
	if base.B2i32(XA == 0)|base.B2i32(d == 109) != 0 {
		goto kO
	}
kP:
	XC = m.G1
	if XC == 0 {
		goto kQ
	}
	DC = ss
kR:
	h9 = sr
	mz = DC
	mA = st
ae:
	XE = m.G1
	if XE == 0 {
		goto kS
	}
	mB = mz
	nd = cZ
	tA = c2
kT:
	XF = m.G1
	if base.B2i32(XF == 0)|base.B2i32(d == 110) != 0 {
		goto kU
	}
	su = mB
kV:
	XI = m.G1
	if XI == 0 {
		dm = su
		dn = c
		goto b
	}
	ia = h9
	mC = su
	ib = mA
	ic = b8
	dk = A
	id = c
	ie = d
	ig = an
	ih = b7
	ii = fD
	ij = fE
	ik = cU
	il = bc
	im = bd
	iW = nd
	iX = aZ
	iY = ar
	iZ = ae
	i0 = af
	i5 = tA
I:
	XJ = m.G1
	if XJ == 0 {
		goto kW
	}
	mD = mC
kX:
	XL = m.G1
	if mD != 0 {
		goto kY
	}
	DD = 1
kZ:
	if DD != 0 {
		goto k0
	}
k1:
	Yr = m.G1
	if Yr == 0 {
		goto k2
	}
	DU = ic
k3:
	ei = ia
	DV = mD
	mI = ib
	bk = DU
	ej = dk
	fG = id
	mJ = ie
	fH = ig
	sy = ih
	mK = ii
	mL = ij
	mM = ik
	mN = il
	mO = im
	ne = iW
	nf = iX
	ng = iY
	nh = iZ
	ni = i0
	tB = i5
dB:
	Yt = m.G1
	if Yt == 0 {
		goto k4
	}
	ip = ei
	iq = DV
k5:
	Yx = m.G1
	if Yx == 0 {
		goto k6
	}
	ir = sy
	i6 = tB
k7:
	Yz = m.G1
	if base.B2i32(Yz == 0)|base.B2i32(mJ == 112) != 0 {
		goto k8
	}
	ek = iq
k9:
	Za = m.G1
	if Za == 0 {
		goto la
	}
	mR = ip
	mS = mI
	iu = bk
	em = ej
lb:
	Zg = m.G1
	if Zg == 0 {
		goto lc
	}
	sI = mS
ld:
	Zh = m.G1
	if base.B2i32(Zh == 0)|base.B2i32(mJ == 113) != 0 {
		goto le
	}
lf:
	sJ = sI
af:
	Zj = m.G1
	if Zj == 0 {
		goto lg
	}
	sK = mR
	D8 = ek
	D9 = sJ
	sL = iu
	dl = em
	Ea = ir
	EJ = i6
lh:
	Zk = m.G1
	if Zk == 0 {
		goto li
	}
	mT = D8
	sN = D9
	sO = mK
	sP = mL
	sQ = mM
	sR = mN
	sS = mO
	tv = ne
lj:
	Zp = m.G1
	if base.B2i32(Zp == 0)|base.B2i32(mJ == 114) != 0 {
		goto lk
	}
	Ec = mT
ll:
	dm = Ec
	dn = fG
b:
	Zs = m.G1
	if Zs == 0 {
		goto lm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	EV = m.G2
	EW = m.G2
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = EX - 96
	EY = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(EY)))
	EZ = *(*int32)(unsafe.Add(a, uint32(as)))
	E0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	E1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(as)+20))
	E4 = *(*int32)(unsafe.Add(a, uint32(as)+24))
	E5 = *(*int32)(unsafe.Add(a, uint32(as)+28))
	E6 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	E7 = *(*int32)(unsafe.Add(a, uint32(as)+36))
	E8 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	ZC = *(*float64)(unsafe.Add(a, uint32(as)+44))
	E9 = *(*int32)(unsafe.Add(a, uint32(as)+52))
	Fa = *(*int32)(unsafe.Add(a, uint32(as)+56))
	ZD = *(*float64)(unsafe.Add(a, uint32(as)+60))
	ZE = *(*float64)(unsafe.Add(a, uint32(as)+68))
	Z6 = *(*float32)(unsafe.Add(a, uint32(as)+76))
	ZF = *(*float64)(unsafe.Add(a, uint32(as)+80))
	ZG = *(*float64)(unsafe.Add(a, uint32(as)+88))
	Fb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	b0 = EZ
	ey = Fb
	fR = E0
	tC = E1
	fS = E2
	tD = E3
	fT = E4
	ez = E5
	B = E6
	eA = E7
	eB = E8
	eC = E9
	eD = Fa
	fI = ZC
	fJ = ZD
	fK = ZE
	fL = ZF
	fM = ZG
	fQ = Z6
	goto aX
a:
	Zt = m.G2
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)))
	*(*int32)(unsafe.Add(a, uint32(Zu))) = s
	Zv = m.G2
	Zw = m.G2
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)))
	*(*int32)(unsafe.Add(a, uint32(Zv))) = Zx + 4
	Zy = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(Zy)))
	*(*int32)(unsafe.Add(a, uint32(au))) = e
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(au)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(au)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(au)+40)) = p
	*(*float64)(unsafe.Add(a, uint32(au)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(au)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(au)+56)) = r
	*(*float64)(unsafe.Add(a, uint32(au)+60)) = u
	*(*float64)(unsafe.Add(a, uint32(au)+68)) = v
	*(*float32)(unsafe.Add(a, uint32(au)+76)) = y
	*(*float64)(unsafe.Add(a, uint32(au)+80)) = w
	*(*float64)(unsafe.Add(a, uint32(au)+88)) = x
	Zz = m.G2
	ZA = m.G2
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)))
	*(*int32)(unsafe.Add(a, uint32(Zz))) = ZB + 96
	m.StepsLeft = b
	return 0
aY:
	Fd = m.G2
	Fe = m.G2
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	*(*int32)(unsafe.Add(a, uint32(Fd))) = Ff - 4
	Fg = m.G2
	Fh = *(*int32)(unsafe.Add(a, uint32(Fg)))
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)))
	d = Fi
	goto aZ
a0:
	Fk = m.G0
	tE = Fk - 704
	m.G0 = tE
	i7 = base.B2i32(b0 == 0)
	c = tE
	goto a1
a2:
	if i7 != 0 {
		eV = b0
		gB = ey
		gC = fR
		gD = i7
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tF = b0 & 3
	if tF != 0 {
		eV = b0
		gB = ey
		gC = fR
		gD = tF
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b0)))
	Fm = base.B2i32(tG&31 != 12)
	if tG&31 != 12 {
		eV = b0
		gB = ey
		gC = fR
		gD = Fm
		gE = fS
		gF = fT
		gG = ez
		gH = B
		gI = eA
		gJ = eB
		gK = eC
		gL = eD
		iF = fI
		iG = fJ
		iH = fK
		iI = fL
		iJ = fM
		i2 = fQ
		goto A
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	tI = tH & -2
	nj = tI
	i8 = tI
	i9 = tH
	goto a3
a4:
	fU = nj
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tJ = base.B2i32(fU == 17197188)
	if fU == 17197188 {
		tL = tJ
		tM = fU
		goto a9
	}
	nk = *(*int32)(unsafe.Add(a, uint32(fU)+52))
	if nk != 0 {
		fU = nk
		goto ln
	}
	nl = tJ
	nm = nk
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3913(m, i8, 17197188)
	a = m.M
	b = m.StepsLeft
	Fp = m.G1
	if Fp == 1 {
		e = b0
		f = ey
		g = nl
		h = nm
		i = i8
		j = c
		k = i9
		l = ez
		n = B
		o = eA
		p = eB
		q = eC
		r = eD
		t = fI
		u = fJ
		v = fK
		w = fL
		x = fM
		y = fQ
		s = 0
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	tN = b0 + 20
	tO = i9 & 1
	if tO == 0 {
		goto lo
	}
	tP = tN
lp:
	tQ = tO
	tR = tP
	tS = 0
	goto bb
lo:
	Fs = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = Fs
	goto lp
bc:
	nn = ja
	goto bd
be:
	if nn != 0 {
		goto ag
	}
	if aJ&3 != 0 {
		goto ag
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	tV = fV
	tW = Fv & 31
lq:
	dp = tV
	dq = tW - 4
	goto bf
ag:
	tT = base.I32_rotl(aJ, int32(31))
	no = base.B2i32(5 < uint32(tT))
	if no == 0 {
		goto lr
	}
ls:
	tV = no
	tW = aJ&1 | 20
	goto lq
lr:
	tU = int32(1) << (uint(tT) % 32) & 43
	if tU != 0 {
		bA = ab
		cz = aJ
		bB = no
		pr = tU
		bC = I
		b3 = bl
		bD = bm
		bE = a0
		bF = a1
		bG = a2
		bH = ax
		bT = aW
		bU = O
		bV = K
		bW = L
		bX = N
		bZ = av
		goto V
	}
	goto ls
bg:
	switch dq {
	case 0:
		ad = ab
		o2 = aJ
		dJ = dp
		jY = dq
		aa = I
		dK = bl
		db = bm
		ah = a0
		bi = a1
		ai = a2
		aj = ax
		Ef = aW
		al = av
		goto dC
	default:
		bA = ab
		cz = aJ
		bB = dp
		pr = dq
		bC = I
		b3 = bl
		bD = bm
		bE = a0
		bF = a1
		bG = a2
		bH = ax
		bT = aW
		bU = O
		bV = K
		bW = L
		bX = N
		bZ = av
		goto V
	case 6:
		ac = ab
		bq = aJ
		eM = dp
		vn = dq
		J = I
		vo = bl
		cb = bm
		bf = a0
		bg = a1
		bh = a2
		aM = ax
		be = aW
		ag = av
		goto b9
	case 11:
		cA = ab
		aP = aJ
		cB = dp
		pw = dq
		cC = I
		cD = bl
		cE = bm
		cF = a0
		cG = a1
		cH = a2
		cI = ax
		cr = aW
		cs = O
		cW = K
		cX = L
		cY = N
		c0 = av
		goto W
	case 17:
	}
	Fx = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	jb = base.B2i32(Fx&128 == 0)
	goto bh
bi:
	tX = Fy
	goto bj
bk:
	Fz = m.G1
	if base.B2i32(Fz == 0)|base.B2i32(d == 1) != 0 {
		goto lt
	}
lu:
	goto bl
lt:
	jc = 0
	FA = m.G1
	if FA == 2 {
		goto lv
	}
	aK = I
	tY = jc
	tZ = jc
	sU = float64(0)
lw:
	FI = m.G1
	if FI == 2 {
		goto lx
	}
	t0 = jc
ly:
	FP = m.G1
	if FP == 0 {
		goto lz
	}
	je = tY
	t3 = jc
	cv = tZ
lA:
	FR = m.G1
	if FR == 0 {
		goto lB
	}
	nr = je
lC:
	FV = m.G1
	uc = 0
	if base.B2i32(FV == uc)|base.B2i32(t0 == uc) != 0 {
		goto lD
	}
	Ed = sU
lE:
	FX = m.G1
	if FX == 0 {
		goto lF
	}
ah:
	F3 = m.G1
	if F3 == 0 {
		goto lG
	}
ai:
	ue = 1
	Gd = m.G1
	if Gd == ue {
		e = ab
		f = aJ
		g = dp
		h = jb
		i = I
		j = c
		k = bl
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = ue
		goto a
	}
	goto lu
lv:
	FB = m.G2
	FC = m.G2
	FD = *(*int32)(unsafe.Add(a, uint32(FC)))
	*(*int32)(unsafe.Add(a, uint32(FB))) = FD - 20
	FE = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(FE)))
	FF = *(*int32)(unsafe.Add(a, uint32(jd)))
	FG = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(jd)+8))
	ZH = *(*float64)(unsafe.Add(a, uint32(jd)+12))
	aK = FF
	tY = FG
	tZ = FH
	sU = ZH
	goto lw
lH:
	F4 = m.G2
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	*(*int32)(unsafe.Add(a, uint32(F5))) = 0
	F6 = m.G2
	F7 = m.G2
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = F8 + 4
	F9 = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = aK
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = nr
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = cv
	*(*float64)(unsafe.Add(a, uint32(jf)+12)) = sU
	Ga = m.G2
	Gb = m.G2
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = Gc + 20
	goto ai
lx:
	FJ = m.G2
	FK = m.G2
	FL = *(*int32)(unsafe.Add(a, uint32(FK)))
	*(*int32)(unsafe.Add(a, uint32(FJ))) = FL - 4
	FM = m.G2
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = *(*int32)(unsafe.Add(a, uint32(FN)))
	t0 = FO
	goto ly
lz:
	FQ = m.G0
	t1 = FQ - 16
	m.G0 = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	je = t2
	t3 = t2 & 4
	cv = t1
	goto lA
lB:
	if t3 != 0 {
		goto ah
	}
	if je&2 != 0 {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = je | 2
	np = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	t4 = 63
	t5 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	fW = np&t4 - t5 + int32(uint32(np)>>12)&31*3600 + int32(uint32(np)>>6)&t4*60
	t6 = 86400
	if 86399 < uint32(fW) {
		goto lJ
	}
	t7 = fW
lK:
	if fW < 0 {
		goto lL
	}
	nq = t7
lM:
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = nq
	t8 = nq
	t9 = t5
lN:
	FU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ua = t8 + t9
	if ua < 0 {
		goto lO
	}
	ub = base.B2i32(86399 < uint32(ua))
lP:
	nr = FU + ub
	goto lC
lI:
	FS = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	FT = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	t8 = FT
	t9 = FS
	goto lN
lJ:
	t7 = fW - t6
	goto lK
lL:
	nq = fW + t6
	goto lM
lO:
	ub = -1
	goto lP
lD:
	m.StepsLeft = b - 1
	ZI = Fn360(m, aK)
	a = m.M
	b = m.StepsLeft
	FW = m.G1
	if FW == 1 {
		goto lH
	}
	Ed = ZI
	goto lE
lF:
	ud = 4
	m.StepsLeft = b - 1
	Fn361(m, nr, Ed, cv+12, cv+8, cv+ud)
	a = m.M
	b = m.StepsLeft
	FY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = FY
	FZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = FZ | ud
	F0 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	F1 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	F2 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = F0&131071 | F1<<22 | F2<<17
	goto ah
lG:
	m.G0 = cv + 16
	goto ai
bm:
	uf = aJ >> 1
	Gf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eE = uf
	jg = base.B2i32(uint32(uf) < 213447717)
	eF = Gf
	goto bn
bo:
	if jg != 0 {
		eG = eE
		eH = jg
		bn = eF
		nx = bl
		goto P
	}
	jh = base.B2i32(0 <= eE)
	goto bp
bq:
	if jh != 0 {
		jk = eE
		ul = jh
		jl = eF
		um = bl
		goto bu
	}
	ug = -1
	uh = eE ^ ug
	ui = 213447717
	ns = base.I32_div_u_s(uh, ui)
	uj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = (ns^ug)<<(uint(uj)%32) | uj
	ji = ns*ui - uh + 213447716
	fX = c + 352
	jj = ns
	goto br
bs:
	uk = 1
	m.StepsLeft = b - 1
	Gj = Fn8516(m, eF, 43, uk, fX)
	a = m.M
	b = m.StepsLeft
	Gk = m.G1
	if Gk == uk {
		e = ab
		f = ji
		g = fX
		h = eF
		i = I
		j = c
		k = jj
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 2
		goto a
	}
	nt = Gj
	goto bt
bv:
	un = 213447717
	nu = base.I32_div_u_s(jk, un)
	uo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = nu<<(uint(uo)%32) | uo
	nv = jk - nu*un
	jm = c + 368
	nw = nu
	goto bw
bx:
	up = 1
	m.StepsLeft = b - 1
	Go = Fn8516(m, jl, 43, up, jm)
	a = m.M
	b = m.StepsLeft
	Gp = m.G1
	if Gp == up {
		e = ab
		f = nv
		g = jm
		h = jl
		i = I
		j = c
		k = nw
		l = bm
		n = B
		o = a0
		p = a1
		q = a2
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 3
		goto a
	}
	uq = Go
	goto by
bz:
	ur = *(*int32)(unsafe.Add(a, uint32(I)))
	c3 = ur & 128
	b1 = ur
	goto bA
bB:
	us = Gr
	goto bC
bD:
	Gs = m.G1
	if Gs == 0 {
		goto lQ
	}
	ny = eG
	nz = eH
	eI = a0
	dr = a1
	bo = a2
lR:
	Gu = m.G1
	if base.B2i32(Gu == 0)|base.B2i32(d == 4) != 0 {
		goto lS
	}
	iw = aW
lT:
	Gw = m.G1
	if Gw == 0 {
		goto lU
	}
	nE = ny
	nF = nz
	nG = eI
	nH = dr
	nI = bo
	sV = iw
lV:
	GF = m.G1
	if base.B2i32(GF == 0)|base.B2i32(d == 5) != 0 {
		goto lW
	}
lX:
	nJ = nE
	nK = nF
	nL = nG
	nM = nH
	nN = nI
	sW = sV
lY:
	GH = m.G1
	if GH == 0 {
		goto lZ
	}
	fY = nJ
	nO = nK
	jn = nL
	fZ = nM
	jo = nN
	ix = sW
	goto bE
lQ:
	if c3 != 0 {
		nE = eG
		nF = eH
		nG = a0
		nH = a1
		nI = a2
		sV = aW
		goto lV
	}
	ut = b1 & 1
	if ut != 0 {
		nJ = ut
		nK = eH
		nL = a0
		nM = a1
		nN = a2
		sW = aW
		goto lY
	}
	uu = *(*int32)(unsafe.Add(a, uint32(I)+20))
	uv = int32(uint32(uu) >> 22)
	Gt = *(*int32)(unsafe.Add(a, uint32(I)+16))
	uw = int32(uint32(uu) >> 17)
	ny = uw
	nz = uv
	eI = Gt
	dr = uw & 31
	bo = uv & 15
	goto lR
lS:
	m.StepsLeft = b - 1
	ZJ = Fn360(m, I)
	a = m.M
	b = m.StepsLeft
	Gv = m.G1
	if Gv == 1 {
		e = ab
		f = ny
		g = nz
		h = bn
		i = I
		j = c
		k = c3
		l = b1
		n = B
		o = eI
		p = dr
		q = bo
		r = ax
		t = aW
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 4
		goto a
	}
	iw = ZJ
	goto lT
lU:
	nA = c + 700
	ux = c + 696
	Gx = base.B2i32(bo < 3)
	b9 = eI - Gx
	if base.F64_eq(iw, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto l0
	}
	if bo < 3 {
		goto l1
	}
	nC = bo
l2:
	GB = base.I32_div_s(nC*979-2919, int32(32))
	uD = b9 * 1461
	uE = 2
	if b9 < 0 {
		goto l3
	}
	uF = int32(uint32(uD) >> (uint(uE) % 32))
l4:
	if b9 < 0 {
		goto l5
	}
	GD = base.I32_div_u_s(b9, int32(100))
	nD = GD
l6:
	uH = dr + GB + uF - nD + nD>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(uH), iw) != 0 {
		goto l7
	}
	uK = uH
	uL = 1
l8:
	*(*int32)(unsafe.Add(a, uint32(ux))) = uL
	*(*int32)(unsafe.Add(a, uint32(nA))) = uK
l9:
	uM = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = uM
	GE = *(*int32)(unsafe.Add(a, uint32(I)))
	uN = GE | 1
	*(*int32)(unsafe.Add(a, uint32(I))) = uN
	f2 = uN
	dx = nA
	aL = bn
	cw = uM
	c4 = eI
	c5 = dr
	c6 = bo
	c7 = ax
	do = iw
	goto j
l0:
	if bo < 3 {
		goto ma
	}
	uy = bo
mb:
	Gy = base.I32_div_s(uy*979-2919, int32(32))
	uz = b9 * 1461
	uA = 2
	if b9 < 0 {
		goto mc
	}
	uB = int32(uint32(uz) >> (uint(uA) % 32))
md:
	if b9 < 0 {
		goto me
	}
	GA = base.I32_div_u_s(b9, int32(100))
	nB = GA
mf:
	*(*int32)(unsafe.Add(a, uint32(nA))) = dr + Gy + uB - nB + nB>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(ux))) = 1
	goto l9
ma:
	uy = bo + 12
	goto mb
mc:
	uB = uz >> (uint(uA) % 32)
	goto md
me:
	uC = -1
	Gz = base.I32_div_u_s(b9^uC, int32(100))
	nB = Gz ^ uC
	goto mf
l1:
	nC = bo + 12
	goto l2
l3:
	uF = uD >> (uint(uE) % 32)
	goto l4
l5:
	uG = -1
	GC = base.I32_div_u_s(b9^uG, int32(100))
	nD = GC ^ uG
	goto l6
l7:
	uI = 0
	if bo < 3 {
		goto mg
	}
	uJ = uI
mh:
	uK = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eI+uJ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(nC+1), float64(30.6001)))), base.F64_convert_i32_s(dr)), float64(-1524)))
	uL = uI
	goto l8
mg:
	uJ = -1
	goto mh
lW:
	m.StepsLeft = b - 1
	Fn365(m, I)
	a = m.M
	b = m.StepsLeft
	GG = m.G1
	if GG == 1 {
		e = ab
		f = nE
		g = nF
		h = bn
		i = I
		j = c
		k = c3
		l = b1
		n = B
		o = nG
		p = nH
		q = nI
		r = ax
		t = sV
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 5
		goto a
	}
	goto lX
lZ:
	GI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f2 = nJ
	dx = nK
	aL = bn
	cw = GI
	c4 = nL
	c5 = nM
	c6 = nN
	c7 = ax
	do = sW
	goto j
bF:
	if c3 != 0 {
		nV = nO
		nW = c3
		nX = jn
		nY = jo
		nZ = ax
		sX = ix
		goto bK
	}
	uO = b1 & 1
	if uO != 0 {
		n0 = uO
		n1 = c3
		dt = jn
		du = fZ
		dv = jo
		dw = ax
		en = ix
		goto Q
	}
	nP = *(*int32)(unsafe.Add(a, uint32(I)+20))
	uP = int32(uint32(nP) >> 17)
	GK = *(*int32)(unsafe.Add(a, uint32(I)+16))
	nQ = uP
	jp = nP
	bp = int32(uint32(nP)>>22) & 15
	ds = uP & 31
	eJ = GK
	goto bG
bH:
	m.StepsLeft = b - 1
	ZK = Fn360(m, I)
	a = m.M
	b = m.StepsLeft
	GM = m.G1
	if GM == 1 {
		e = ab
		f = fY
		g = nQ
		h = bn
		i = I
		j = c
		k = jp
		l = b1
		n = B
		o = bp
		p = fZ
		q = ds
		r = eJ
		t = ix
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 6
		goto a
	}
	iy = ZK
	goto bI
bJ:
	nR = c + 700
	uQ = c + 696
	GO = base.B2i32(bp < 3)
	ca = eJ - GO
	if base.F64_eq(iy, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto mi
	}
	if bp < 3 {
		goto mj
	}
	nT = bp
mk:
	GS = base.I32_div_s(nT*979-2919, int32(32))
	uW = ca * 1461
	uX = 2
	if ca < 0 {
		goto ml
	}
	uY = int32(uint32(uW) >> (uint(uX) % 32))
mm:
	if ca < 0 {
		goto mn
	}
	GU = base.I32_div_u_s(ca, int32(100))
	nU = GU
mo:
	u0 = ds + GS + uY - nU + nU>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(u0), iy) != 0 {
		goto mp
	}
	u3 = u0
	u4 = 1
mq:
	*(*int32)(unsafe.Add(a, uint32(uQ))) = u4
	*(*int32)(unsafe.Add(a, uint32(nR))) = u3
mr:
	GV = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(I)))
	u5 = GW | 1
	*(*int32)(unsafe.Add(a, uint32(I))) = u5
	n0 = u5
	n1 = jp
	dt = bp
	du = nR
	dv = ds
	dw = eJ
	en = iy
	goto Q
mi:
	if bp < 3 {
		goto ms
	}
	uR = bp
mt:
	GP = base.I32_div_s(uR*979-2919, int32(32))
	uS = ca * 1461
	uT = 2
	if ca < 0 {
		goto mu
	}
	uU = int32(uint32(uS) >> (uint(uT) % 32))
mv:
	if ca < 0 {
		goto mw
	}
	GR = base.I32_div_u_s(ca, int32(100))
	nS = GR
mx:
	*(*int32)(unsafe.Add(a, uint32(nR))) = ds + GP + uU - nS + nS>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(uQ))) = 1
	goto mr
ms:
	uR = bp + 12
	goto mt
mu:
	uU = uS >> (uint(uT) % 32)
	goto mv
mw:
	uV = -1
	GQ = base.I32_div_u_s(ca^uV, int32(100))
	nS = GQ ^ uV
	goto mx
mj:
	nT = bp + 12
	goto mk
ml:
	uY = uW >> (uint(uX) % 32)
	goto mm
mn:
	uZ = -1
	GT = base.I32_div_u_s(ca^uZ, int32(100))
	nU = GT ^ uZ
	goto mo
mp:
	u1 = 0
	if bp < 3 {
		goto my
	}
	u2 = u1
mz:
	u3 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eJ+u2+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(nT+1), float64(30.6001)))), base.F64_convert_i32_s(ds)), float64(-1524)))
	u4 = u1
	goto mq
my:
	u2 = -1
	goto mz
bL:
	m.StepsLeft = b - 1
	Fn365(m, I)
	a = m.M
	b = m.StepsLeft
	GY = m.G1
	if GY == 1 {
		e = ab
		f = fY
		g = nV
		h = bn
		i = I
		j = c
		k = nW
		l = b1
		n = B
		o = nX
		p = fZ
		q = nY
		r = nZ
		t = sX
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 7
		goto a
	}
	goto bM
bN:
	u6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	u7 = u6 + fY
	jq = base.B2i32(0 <= u7)
	eK = u6
	jr = u7
	goto bO
bP:
	if jq != 0 {
		u9 = jq
		f1 = bn
		eL = jr
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 3
	f0 = c + 320
	js = jr + 213447717
	goto bQ
bR:
	u8 = 1
	m.StepsLeft = b - 1
	G5 = Fn8516(m, bn, 45, u8, f0)
	a = m.M
	b = m.StepsLeft
	G6 = m.G1
	if G6 == u8 {
		e = ab
		f = f0
		g = eK
		h = bn
		i = I
		j = c
		k = js
		l = b1
		n = B
		o = dt
		p = du
		q = dv
		r = dw
		t = en
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 8
		goto a
	}
	n2 = G5
	goto bS
bU:
	G9 = base.B2i32(uint32(eL) < 213447717)
	if uint32(eL) < 213447717 {
		f2 = G9
		dx = eK
		aL = f1
		cw = eL
		c4 = dt
		c5 = du
		c6 = dv
		c7 = dw
		do = en
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 3
	jt = c + 336
	n3 = eL - 213447717
	goto bV
bW:
	va = 1
	m.StepsLeft = b - 1
	Hb = Fn8516(m, f1, 43, va, jt)
	a = m.M
	b = m.StepsLeft
	Hc = m.G1
	if Hc == va {
		e = ab
		f = jt
		g = eK
		h = f1
		i = I
		j = c
		k = n3
		l = b1
		n = B
		o = dt
		p = du
		q = dv
		r = dw
		t = en
		u = O
		v = K
		w = L
		x = N
		y = av
		s = 9
		goto a
	}
	vb = Hb
	goto bX
bY:
	He = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab == 0 {
		goto aj
	}
	if ab&3 != 0 {
		goto aj
	}
	f3 = ab + 4
m:
	ju = *(*int32)(unsafe.Add(a, uint32(f3)))
	if ju == 0 {
		goto mA
	}
	Hf = int32(*(*uint16)(unsafe.Add(a, uint32(ju))))
	if Hf&8220 != 0 {
		goto mB
	}
	ve = ju
mC:
	n5 = ve
mD:
	n6 = He & 128
	if n6 != 0 {
		kv = n5
		xV = n6
		xW = dx
		kw = aL
		cJ = I
		kx = cw
		pz = b1
		xX = c4
		xY = c5
		xZ = c6
		x0 = c7
		Ew = do
		s8 = O
		s9 = K
		ta = L
		tb = N
		EE = av
		goto fg
	}
	Z7 = *(*float32)(unsafe.Add(a, uint32(I)+12))
	Hh = *(*int32)(unsafe.Add(a, uint32(I)))
	jv = n5
	n7 = n6
	f4 = Hh
	i1 = Z7
	goto bZ
aj:
	switch ab {
	case 0:
		f3 = 18728596
		goto m
	default:
	case 2:
		goto mE
	case 6:
		goto mF
	}
	if ab&1 != 0 {
		goto mG
	}
	vc = 18730076
mH:
	f3 = vc
	goto m
mF:
	f3 = 18728592
	goto m
mE:
	f3 = 18728588
	goto m
mG:
	vc = 18728524
	goto mH
mA:
	n5 = 0
	goto mD
mB:
	vd = ju
mI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(vd+20)))
	Hg = int32(*(*uint16)(unsafe.Add(a, uint32(n4))))
	if Hg&8220 != 0 {
		vd = n4
		goto mI
	}
	ve = n4
	goto mC
b0:
	n8 = 0
	Hj = m.G1
	if Hj == 2 {
		goto mJ
	}
	n9 = jv
	oa = 36
	jw = 17197188
	vf = n8
	vg = n8
mK:
	Ht = m.G1
	if Ht == 2 {
		goto mL
	}
	vh = n8
mM:
	HA = m.G1
	if HA == 0 {
		goto mN
	}
	oc = vf
	od = vg
mO:
	HF = m.G1
	vj = 0
	if base.B2i32(HF == vj)|base.B2i32(vh == vj) != 0 {
		goto mP
	}
	vk = jw
mQ:
	HI = m.G1
	if HI == 0 {
		goto mR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	HS = m.G1
	if HS == 1 {
		e = jv
		f = n7
		g = dx
		h = aL
		i = I
		j = c
		k = cw
		l = f4
		n = B
		o = c4
		p = c5
		q = c6
		r = c7
		t = do
		u = O
		v = K
		w = L
		x = N
		y = i1
		s = 10
		goto a
	}
	dy = vl
	goto b1
mJ:
	Hk = m.G2
	Hl = m.G2
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	*(*int32)(unsafe.Add(a, uint32(Hk))) = Hm - 20
	Hn = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(Hn)))
	Ho = *(*int32)(unsafe.Add(a, uint32(f5)))
	Hp = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	Hq = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	Hr = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	Hs = *(*int32)(unsafe.Add(a, uint32(f5)+16))
	n9 = Ho
	oa = Hp
	jw = Hq
	vf = Hs
	vg = Hr
	goto mK
mS:
	HJ = m.G2
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	*(*int32)(unsafe.Add(a, uint32(HK))) = 0
	HL = m.G2
	HM = m.G2
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	*(*int32)(unsafe.Add(a, uint32(HL))) = HN + 4
	HO = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(HO)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = n9
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = oa
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = jw
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = od
	*(*int32)(unsafe.Add(a, uint32(f6)+16)) = oc
	HP = m.G2
	HQ = m.G2
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	*(*int32)(unsafe.Add(a, uint32(HP))) = HR + 20
	vl = 0
	goto ak
mL:
	Hu = m.G2
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = Hw - 4
	Hx = m.G2
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)))
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)))
	vh = Hz
	goto mM
mN:
	HB = m.G0
	ob = HB - 16
	m.G0 = ob
	vi = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ob)+12)) = vi
	HC = *(*int32)(unsafe.Add(a, uint32(vi+28)))
	HD = *(*int32)(unsafe.Add(a, uint32(HC+12)))
	HE = *(*int32)(unsafe.Add(a, uint32(HD+328)))
	oc = HE
	od = ob
	goto mO
mP:
	m.StepsLeft = b - 1
	HG = Fn4368(m, oc, n9, oa, jw)
	a = m.M
	b = m.StepsLeft
	HH = m.G1
	if HH == 1 {
		goto mS
	}
	vk = HG
	goto mQ
mR:
	m.G0 = od + 16
	vl = vk
	goto ak
b2:
	vm = dy + 20
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+16)))
	if HU&1 == 0 {
		goto mT
	}
	oe = vm
mU:
	if aL == 0 {
		dz = aL
		goto n
	}
	if aL&3 != 0 {
		dz = aL
		goto n
	}
	HW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if HW&31 != 15 {
		dz = aL
		goto n
	}
	HX = *(*int32)(unsafe.Add(a, uint32(aL+16)))
	if HX != 3 {
		dz = aL
		goto n
	}
	HY = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	dz = HY
n:
	*(*int32)(unsafe.Add(a, uint32(oe)+8)) = dz
	jx = f4&-134 | 1
	jy = base.B2i32(dz == 0)
	f7 = dz
	dA = oe
	goto b3
mT:
	HV = *(*int32)(unsafe.Add(a, uint32(vm)))
	oe = HV
	goto mU
b4:
	if jy != 0 {
		oh = jy
		goto R
	}
	of = f7 & 3
	if of != 0 {
		oh = of
		goto R
	}
	og = of
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn4361(m, dy, f7)
	a = m.M
	b = m.StepsLeft
	H1 = m.G1
	if H1 == 1 {
		e = jx
		f = dy
		g = og
		h = f7
		i = dA
		j = c
		k = cw
		l = f4
		n = B
		o = c4
		p = c5
		q = c6
		r = c7
		t = do
		u = O
		v = K
		w = L
		x = N
		y = i1
		s = 11
		goto a
	}
	goto b7
b8:
	*(*int64)(unsafe.Add(a, uint32(dA)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(dA)+12)) = i1
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(dA))) = jx
	dm = dy
	dn = c
	goto b
ca:
	vp = 1
	oi = base.B2i32(bq&vp == 0)
	jz = vp
	goto cb
cc:
	if oi != 0 {
		vr = 1
		*(*int32)(unsafe.Add(a, uint32(c)+480)) = vr
		jA = c + 480
		jB = vr
		goto cd
	}
	vq = base.B2i32(bq < 0)
	if bq < 0 {
		vv = vq
		vw = jz
		goto ci
	}
	c8 = bq
	ok = vq
	c9 = jz
	goto S
ce:
	vs = 1
	m.StepsLeft = b - 1
	H6 = Fn8516(m, bq, 60, vs, jA)
	a = m.M
	b = m.StepsLeft
	H7 = m.G1
	if H7 == vs {
		e = ac
		f = bq
		g = eM
		h = jA
		i = J
		j = c
		k = jB
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 12
		goto a
	}
	jC = H6
	goto cf
cg:
	vt = base.B2i32(jC == 0)
	if jC == 0 {
		c8 = bq
		ok = vt
		c9 = jB
		goto S
	}
	vu = vt
	goto ch
cj:
	Ia = *(*int32)(unsafe.Add(a, _consts[1]))
	f8 = Ia
	jD = 0
	goto ck
cl:
	vx = Ib
	goto cm
cn:
	Ic = m.G1
	if base.B2i32(Ic == 0)|base.B2i32(d == 13) != 0 {
		goto mV
	}
	oj = f8
mW:
	If = m.G1
	if If == 0 {
		goto mX
	}
mY:
	jE = oj
	goto co
mV:
	m.StepsLeft = b - 1
	Id = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	Ie = m.G1
	if Ie == 1 {
		e = ac
		f = bq
		g = eM
		h = f8
		i = J
		j = c
		k = jD
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 13
		goto a
	}
	oj = Id
	goto mW
mX:
	*(*int32)(unsafe.Add(a, _consts[1])) = oj
	goto mY
cp:
	vy = 0
	m.StepsLeft = b - 1
	Ih = Fn8516(m, bq, jE, vy, vy)
	a = m.M
	b = m.StepsLeft
	Ii = m.G1
	if Ii == 1 {
		e = ac
		f = bq
		g = eM
		h = jE
		i = J
		j = c
		k = jD
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 14
		goto a
	}
	vz = Ih
	goto cq
cr:
	Ik = *(*int32)(unsafe.Add(a, _consts[2]))
	f9 = Ik
	goto cs
ct:
	vA = Il
	goto cu
cv:
	Im = m.G1
	if base.B2i32(Im == 0)|base.B2i32(d == 15) != 0 {
		goto mZ
	}
	ol = f9
m0:
	Ip = m.G1
	if Ip == 0 {
		goto m1
	}
m2:
	jF = ol
	goto cw
mZ:
	m.StepsLeft = b - 1
	In = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	Io = m.G1
	if Io == 1 {
		e = ac
		f = c8
		g = eM
		h = f9
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 15
		goto a
	}
	ol = In
	goto m0
m1:
	*(*int32)(unsafe.Add(a, _consts[2])) = ol
	goto m2
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 426895435
	jG = c + 464
	goto cy
cz:
	vB = 1
	m.StepsLeft = b - 1
	Is = Fn8516(m, c8, jF, vB, jG)
	a = m.M
	b = m.StepsLeft
	It = m.G1
	if It == vB {
		e = ac
		f = c8
		g = jG
		h = jF
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 16
		goto a
	}
	dB = Is
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 426895435
	cx = c + 448
	goto cC
cD:
	vC = 1
	m.StepsLeft = b - 1
	Iw = Fn8516(m, c8, 37, vC, cx)
	a = m.M
	b = m.StepsLeft
	Ix = m.G1
	if Ix == vC {
		e = ac
		f = c8
		g = cx
		h = dB
		i = J
		j = c
		k = c9
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 17
		goto a
	}
	om = Iw
	goto cE
cF:
	ga = om
	goto cG
cH:
	if c9 != 0 {
		gc = ga
		b2 = dB
		vG = c9
		goto cR
	}
	IA = *(*int32)(unsafe.Add(a, _consts[3]))
	gb = IA
	goto cI
cJ:
	vD = IB
	goto cK
cL:
	IC = m.G1
	if base.B2i32(IC == 0)|base.B2i32(d == 18) != 0 {
		goto m3
	}
	on = gb
m4:
	IF = m.G1
	if IF == 0 {
		goto m5
	}
m6:
	jH = on
	goto cM
m3:
	m.StepsLeft = b - 1
	ID = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	IE = m.G1
	if IE == 1 {
		e = ac
		f = ga
		g = cx
		h = dB
		i = J
		j = c
		k = gb
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 18
		goto a
	}
	on = ID
	goto m4
m5:
	*(*int32)(unsafe.Add(a, _consts[3])) = on
	goto m6
cN:
	oo = ga
	goto cO
cP:
	vE = 0
	m.StepsLeft = b - 1
	II = Fn8516(m, dB, jH, vE, vE)
	a = m.M
	b = m.StepsLeft
	IJ = m.G1
	if IJ == 1 {
		e = ac
		f = oo
		g = cx
		h = dB
		i = J
		j = c
		k = jH
		l = cb
		n = B
		o = bf
		p = bg
		q = bh
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 19
		goto a
	}
	vF = II
	goto cQ
cS:
	vH = *(*int32)(unsafe.Add(a, uint32(J)))
	da = vH & 128
	aC = vH
	goto cT
cU:
	vI = IL
	goto cV
cW:
	IM = m.G1
	if IM == 0 {
		goto m7
	}
	op = gc
	oq = cx
	eN = bf
	dC = bg
	br = bh
m8:
	IO = m.G1
	if base.B2i32(IO == 0)|base.B2i32(d == 20) != 0 {
		goto m9
	}
	iz = be
na:
	IQ = m.G1
	if IQ == 0 {
		goto nb
	}
	ov = op
	ow = oq
	ox = eN
	oy = dC
	oz = br
	sY = iz
nc:
	IZ = m.G1
	if base.B2i32(IZ == 0)|base.B2i32(d == 21) != 0 {
		goto nd
	}
ne:
	oA = ov
	oB = ow
	oC = ox
	oD = oy
	oE = oz
	sZ = sY
nf:
	I1 = m.G1
	if I1 == 0 {
		goto ng
	}
	gd = oA
	oF = oB
	jI = oC
	ge = oD
	jJ = oE
	iA = sZ
	goto cX
m7:
	if da != 0 {
		ov = gc
		ow = cx
		ox = bf
		oy = bg
		oz = bh
		sY = be
		goto nc
	}
	vJ = aC & 1
	if vJ != 0 {
		oA = vJ
		oB = cx
		oC = bf
		oD = bg
		oE = bh
		sZ = be
		goto nf
	}
	vK = *(*int32)(unsafe.Add(a, uint32(J)+20))
	vL = int32(uint32(vK) >> 22)
	IN = *(*int32)(unsafe.Add(a, uint32(J)+16))
	vM = int32(uint32(vK) >> 17)
	op = vM
	oq = vL
	eN = IN
	dC = vM & 31
	br = vL & 15
	goto m8
m9:
	m.StepsLeft = b - 1
	ZL = Fn360(m, J)
	a = m.M
	b = m.StepsLeft
	IP = m.G1
	if IP == 1 {
		e = ac
		f = op
		g = oq
		h = b2
		i = J
		j = c
		k = da
		l = aC
		n = B
		o = eN
		p = dC
		q = br
		r = aM
		t = be
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 20
		goto a
	}
	iz = ZL
	goto na
nb:
	or = c + 700
	vN = c + 696
	IR = base.B2i32(br < 3)
	cc = eN - IR
	if base.F64_eq(iz, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto nh
	}
	if br < 3 {
		goto ni
	}
	ot = br
nj:
	IV = base.I32_div_s(ot*979-2919, int32(32))
	vT = cc * 1461
	vU = 2
	if cc < 0 {
		goto nk
	}
	vV = int32(uint32(vT) >> (uint(vU) % 32))
nl:
	if cc < 0 {
		goto nm
	}
	IX = base.I32_div_u_s(cc, int32(100))
	ou = IX
nn:
	vX = dC + IV + vV - ou + ou>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(vX), iz) != 0 {
		goto no
	}
	v0 = vX
	v1 = 1
np:
	*(*int32)(unsafe.Add(a, uint32(vN))) = v1
	*(*int32)(unsafe.Add(a, uint32(or))) = v0
nq:
	v2 = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = v2
	IY = *(*int32)(unsafe.Add(a, uint32(J)))
	v3 = IY | 1
	*(*int32)(unsafe.Add(a, uint32(J))) = v3
	gh = v3
	eR = or
	ap = b2
	bt = v2
	bu = eN
	bv = dC
	bw = br
	bx = aM
	bS = iz
	goto k
nh:
	if br < 3 {
		goto nr
	}
	vO = br
ns:
	IS = base.I32_div_s(vO*979-2919, int32(32))
	vP = cc * 1461
	vQ = 2
	if cc < 0 {
		goto nt
	}
	vR = int32(uint32(vP) >> (uint(vQ) % 32))
nu:
	if cc < 0 {
		goto nv
	}
	IU = base.I32_div_u_s(cc, int32(100))
	os = IU
nw:
	*(*int32)(unsafe.Add(a, uint32(or))) = dC + IS + vR - os + os>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(vN))) = 1
	goto nq
nr:
	vO = br + 12
	goto ns
nt:
	vR = vP >> (uint(vQ) % 32)
	goto nu
nv:
	vS = -1
	IT = base.I32_div_u_s(cc^vS, int32(100))
	os = IT ^ vS
	goto nw
ni:
	ot = br + 12
	goto nj
nk:
	vV = vT >> (uint(vU) % 32)
	goto nl
nm:
	vW = -1
	IW = base.I32_div_u_s(cc^vW, int32(100))
	ou = IW ^ vW
	goto nn
no:
	vY = 0
	if br < 3 {
		goto nx
	}
	vZ = vY
ny:
	v0 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eN+vZ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(ot+1), float64(30.6001)))), base.F64_convert_i32_s(dC)), float64(-1524)))
	v1 = vY
	goto np
nx:
	vZ = -1
	goto ny
nd:
	m.StepsLeft = b - 1
	Fn365(m, J)
	a = m.M
	b = m.StepsLeft
	I0 = m.G1
	if I0 == 1 {
		e = ac
		f = ov
		g = ow
		h = b2
		i = J
		j = c
		k = da
		l = aC
		n = B
		o = ox
		p = oy
		q = oz
		r = aM
		t = sY
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 21
		goto a
	}
	goto ne
ng:
	I2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gh = oA
	eR = oB
	ap = b2
	bt = I2
	bu = oC
	bv = oD
	bw = oE
	bx = aM
	bS = sZ
	goto k
cY:
	if da != 0 {
		oM = oF
		oN = da
		oO = jI
		oP = jJ
		oQ = aM
		s0 = iA
		goto c3
	}
	v4 = aC & 1
	if v4 != 0 {
		oR = v4
		oS = da
		dE = jI
		dF = ge
		dG = jJ
		dH = aM
		eo = iA
		goto T
	}
	oG = *(*int32)(unsafe.Add(a, uint32(J)+20))
	v5 = int32(uint32(oG) >> 17)
	I4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	oH = v5
	jK = oG
	bs = int32(uint32(oG)>>22) & 15
	dD = v5 & 31
	eO = I4
	goto cZ
c0:
	m.StepsLeft = b - 1
	ZM = Fn360(m, J)
	a = m.M
	b = m.StepsLeft
	I6 = m.G1
	if I6 == 1 {
		e = ac
		f = gd
		g = oH
		h = b2
		i = J
		j = c
		k = jK
		l = aC
		n = B
		o = bs
		p = ge
		q = dD
		r = eO
		t = iA
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 22
		goto a
	}
	iB = ZM
	goto c1
c2:
	oI = c + 700
	v6 = c + 696
	I8 = base.B2i32(bs < 3)
	cd = eO - I8
	if base.F64_eq(iB, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto nz
	}
	if bs < 3 {
		goto nA
	}
	oK = bs
nB:
	Jc = base.I32_div_s(oK*979-2919, int32(32))
	wc = cd * 1461
	wd = 2
	if cd < 0 {
		goto nC
	}
	we = int32(uint32(wc) >> (uint(wd) % 32))
nD:
	if cd < 0 {
		goto nE
	}
	Je = base.I32_div_u_s(cd, int32(100))
	oL = Je
nF:
	wg = dD + Jc + we - oL + oL>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(wg), iB) != 0 {
		goto nG
	}
	wj = wg
	wk = 1
nH:
	*(*int32)(unsafe.Add(a, uint32(v6))) = wk
	*(*int32)(unsafe.Add(a, uint32(oI))) = wj
nI:
	Jf = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = Jf
	Jg = *(*int32)(unsafe.Add(a, uint32(J)))
	wl = Jg | 1
	*(*int32)(unsafe.Add(a, uint32(J))) = wl
	oR = wl
	oS = jK
	dE = bs
	dF = oI
	dG = dD
	dH = eO
	eo = iB
	goto T
nz:
	if bs < 3 {
		goto nJ
	}
	v7 = bs
nK:
	I9 = base.I32_div_s(v7*979-2919, int32(32))
	v8 = cd * 1461
	v9 = 2
	if cd < 0 {
		goto nL
	}
	wa = int32(uint32(v8) >> (uint(v9) % 32))
nM:
	if cd < 0 {
		goto nN
	}
	Jb = base.I32_div_u_s(cd, int32(100))
	oJ = Jb
nO:
	*(*int32)(unsafe.Add(a, uint32(oI))) = dD + I9 + wa - oJ + oJ>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(v6))) = 1
	goto nI
nJ:
	v7 = bs + 12
	goto nK
nL:
	wa = v8 >> (uint(v9) % 32)
	goto nM
nN:
	wb = -1
	Ja = base.I32_div_u_s(cd^wb, int32(100))
	oJ = Ja ^ wb
	goto nO
nA:
	oK = bs + 12
	goto nB
nC:
	we = wc >> (uint(wd) % 32)
	goto nD
nE:
	wf = -1
	Jd = base.I32_div_u_s(cd^wf, int32(100))
	oL = Jd ^ wf
	goto nF
nG:
	wh = 0
	if bs < 3 {
		goto nP
	}
	wi = wh
nQ:
	wj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(eO+wi+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(oK+1), float64(30.6001)))), base.F64_convert_i32_s(dD)), float64(-1524)))
	wk = wh
	goto nH
nP:
	wi = -1
	goto nQ
c4:
	m.StepsLeft = b - 1
	Fn365(m, J)
	a = m.M
	b = m.StepsLeft
	Ji = m.G1
	if Ji == 1 {
		e = ac
		f = gd
		g = oM
		h = b2
		i = J
		j = c
		k = oN
		l = aC
		n = B
		o = oO
		p = ge
		q = oP
		r = oQ
		t = s0
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 23
		goto a
	}
	goto c5
c6:
	wm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	wn = wm + gd
	jL = base.B2i32(0 <= wn)
	eP = wm
	jM = wn
	goto c7
c8:
	if jL != 0 {
		wp = jL
		gg = b2
		eQ = jM
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 3
	gf = c + 416
	jN = jM + 213447717
	goto c9
da:
	wo = 1
	m.StepsLeft = b - 1
	Jm = Fn8516(m, b2, 45, wo, gf)
	a = m.M
	b = m.StepsLeft
	Jn = m.G1
	if Jn == wo {
		e = ac
		f = gf
		g = eP
		h = b2
		i = J
		j = c
		k = jN
		l = aC
		n = B
		o = dE
		p = dF
		q = dG
		r = dH
		t = eo
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 24
		goto a
	}
	oT = Jm
	goto db
dd:
	Jq = base.B2i32(uint32(eQ) < 213447717)
	if uint32(eQ) < 213447717 {
		gh = Jq
		eR = eP
		ap = gg
		bt = eQ
		bu = dE
		bv = dF
		bw = dG
		bx = dH
		bS = eo
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 3
	jO = c + 432
	oU = eQ - 213447717
	goto de
df:
	wq = 1
	m.StepsLeft = b - 1
	Js = Fn8516(m, gg, 43, wq, jO)
	a = m.M
	b = m.StepsLeft
	Jt = m.G1
	if Jt == wq {
		e = ac
		f = jO
		g = eP
		h = gg
		i = J
		j = c
		k = oU
		l = aC
		n = B
		o = dE
		p = dF
		q = dG
		r = dH
		t = eo
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 25
		goto a
	}
	wr = Js
	goto dg
dh:
	oV = gh
	goto di
dj:
	if oV != 0 {
		goto al
	}
	if ap&3 != 0 {
		goto al
	}
	Jw = *(*int32)(unsafe.Add(a, uint32(ap)))
	gi = eR
	ww = Jw & 31
nR:
	oW = ww - 10
	switch oW {
	case 0:
		jR = oW
		dI = gi
		goto y
	default:
	case 5:
		goto nS
	case 11:
		wB = oW
		oX = gi
		goto do
	}
nT:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 1
	Jx = *(*int32)(unsafe.Add(a, _consts[4]))
	jP = c + 400
	eS = Jx
	goto dk
nS:
	wx = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	wy = base.B2i32(wx == 1)
	if wx == 1 {
		ia = ac
		mC = wy
		ib = gi
		ic = ap
		dk = J
		id = c
		ie = d
		ig = bt
		ih = aC
		ii = B
		ij = bu
		ik = bv
		il = bw
		im = bx
		iW = bS
		iX = O
		iY = K
		iZ = L
		i0 = N
		i5 = ag
		goto I
	}
	jR = wy
	dI = gi
	goto y
al:
	ws = base.I32_rotl(ap, int32(31))
	wt = base.B2i32(5 < uint32(ws))
	wu = 1
	if wu<<(uint(ws)%32)&43 != 0 {
		goto nU
	}
	wv = wu
nV:
	if wv == 0 {
		goto nT
	}
	gi = wt
	ww = ap&1 | 20
	goto nR
nU:
	wv = wt
	goto nV
dl:
	wz = 1
	m.StepsLeft = b - 1
	Jz = Fn8516(m, ap, eS, wz, jP)
	a = m.M
	b = m.StepsLeft
	JA = m.G1
	if JA == wz {
		e = ac
		f = jP
		g = eS
		h = ap
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 26
		goto a
	}
	jQ = Jz
	goto dm
dn:
	wA = base.B2i32(jQ == 0)
	if jQ == 0 {
		jR = wA
		dI = eS
		goto y
	}
	ia = ac
	mC = wA
	ib = eS
	ic = ap
	dk = J
	id = c
	ie = d
	ig = bt
	ih = aC
	ii = B
	ij = bu
	ik = bv
	il = bw
	im = bx
	iW = bS
	iX = O
	iY = K
	iZ = L
	i0 = N
	i5 = ag
	goto I
dp:
	wC = base.B2i32(uint32(ap) < 2)
	if uint32(ap) < 2 {
		ia = ac
		mC = wC
		ib = oX
		ic = ap
		dk = J
		id = c
		ie = d
		ig = bt
		ih = aC
		ii = B
		ij = bu
		ik = bv
		il = bw
		im = bx
		iW = bS
		iX = O
		iY = K
		iZ = L
		i0 = N
		i5 = ag
		goto I
	}
	wD = wC
	goto dq
dr:
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	jS = base.B2i32(JE&128 == 0)
	goto ds
dt:
	wE = JF
	goto du
dv:
	JG = m.G1
	if base.B2i32(JG == 0)|base.B2i32(d == 27) != 0 {
		goto nW
	}
nX:
	goto dw
nW:
	jT = 0
	JH = m.G1
	if JH == 2 {
		goto nY
	}
	aN = J
	wF = jT
	wG = jT
	s1 = float64(0)
nZ:
	JP = m.G1
	if JP == 2 {
		goto n0
	}
	wH = jT
n1:
	JW = m.G1
	if JW == 0 {
		goto n2
	}
	jV = wF
	wK = jT
	cy = wG
n3:
	JY = m.G1
	if JY == 0 {
		goto n4
	}
	o0 = jV
n5:
	J2 = m.G1
	wT = 0
	if base.B2i32(J2 == wT)|base.B2i32(wH == wT) != 0 {
		goto n6
	}
	Ee = s1
n7:
	J4 = m.G1
	if J4 == 0 {
		goto n8
	}
am:
	Ka = m.G1
	if Ka == 0 {
		goto n9
	}
an:
	Kk = m.G1
	if Kk == 1 {
		e = ac
		f = jS
		g = dI
		h = ap
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 27
		goto a
	}
	goto nX
nY:
	JI = m.G2
	JJ = m.G2
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = JK - 20
	JL = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(JL)))
	JM = *(*int32)(unsafe.Add(a, uint32(jU)))
	JN = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	JO = *(*int32)(unsafe.Add(a, uint32(jU)+8))
	ZN = *(*float64)(unsafe.Add(a, uint32(jU)+12))
	aN = JM
	wF = JN
	wG = JO
	s1 = ZN
	goto nZ
oa:
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Kc))) = 0
	Kd = m.G2
	Ke = m.G2
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	*(*int32)(unsafe.Add(a, uint32(Kd))) = Kf + 4
	Kg = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(Kg)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = aN
	*(*int32)(unsafe.Add(a, uint32(jW)+4)) = o0
	*(*int32)(unsafe.Add(a, uint32(jW)+8)) = cy
	*(*float64)(unsafe.Add(a, uint32(jW)+12)) = s1
	Kh = m.G2
	Ki = m.G2
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	*(*int32)(unsafe.Add(a, uint32(Kh))) = Kj + 20
	goto an
n0:
	JQ = m.G2
	JR = m.G2
	JS = *(*int32)(unsafe.Add(a, uint32(JR)))
	*(*int32)(unsafe.Add(a, uint32(JQ))) = JS - 4
	JT = m.G2
	JU = *(*int32)(unsafe.Add(a, uint32(JT)))
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	wH = JV
	goto n1
n2:
	JX = m.G0
	wI = JX - 16
	m.G0 = wI
	wJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	jV = wJ
	wK = wJ & 4
	cy = wI
	goto n3
n4:
	if wK != 0 {
		goto am
	}
	if jV&2 != 0 {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = jV | 2
	oY = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	wL = 63
	wM = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	gj = oY&wL - wM + int32(uint32(oY)>>12)&31*3600 + int32(uint32(oY)>>6)&wL*60
	wN = 86400
	if 86399 < uint32(gj) {
		goto oc
	}
	wO = gj
od:
	if gj < 0 {
		goto oe
	}
	oZ = wO
of:
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = oZ
	wP = oZ
	wQ = wM
og:
	J1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	wR = wP + wQ
	if wR < 0 {
		goto oh
	}
	wS = base.B2i32(86399 < uint32(wR))
oi:
	o0 = J1 + wS
	goto n5
ob:
	JZ = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	J0 = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	wP = J0
	wQ = JZ
	goto og
oc:
	wO = gj - wN
	goto od
oe:
	oZ = gj + wN
	goto of
oh:
	wS = -1
	goto oi
n6:
	m.StepsLeft = b - 1
	ZO = Fn360(m, aN)
	a = m.M
	b = m.StepsLeft
	J3 = m.G1
	if J3 == 1 {
		goto oa
	}
	Ee = ZO
	goto n7
n8:
	wU = 4
	m.StepsLeft = b - 1
	Fn361(m, o0, Ee, cy+12, cy+8, cy+wU)
	a = m.M
	b = m.StepsLeft
	J5 = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J6 | wU
	J7 = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	J8 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	J9 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = J7&131071 | J8<<22 | J9<<17
	goto am
n9:
	m.G0 = cy + 16
	goto an
dx:
	Km = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ap
	gk = Km
	jX = c + 384
	goto dy
dz:
	wV = 1
	m.StepsLeft = b - 1
	Ko = Fn8516(m, gk, 43, wV, jX)
	a = m.M
	b = m.StepsLeft
	Kp = m.G1
	if Kp == wV {
		e = ac
		f = gk
		g = dI
		h = jX
		i = J
		j = c
		k = bt
		l = aC
		n = B
		o = bu
		p = bv
		q = bw
		r = bx
		t = bS
		u = O
		v = K
		w = L
		x = N
		y = ag
		s = 28
		goto a
	}
	o1 = Ko
	goto dA
dD:
	ep = *(*float64)(unsafe.Add(a, uint32(o2+12)))
	jZ = c + 688
	eu = base.I64_reinterpret_f64(ep)
	o3 = base.I32_wrap_i64(int64(uint64(eu)>>52)) & 2047
	wW = o3 - 1023
	if 1075 <= uint32(o3) {
		goto oj
	}
	if uint32(o3) <= 1022 {
		goto ok
	}
	EK = base.I64_extend_i32_u(wW)
	if eu<<(uint(EK)%64)&4503599627370495 == 0 {
		goto ol
	}
	EL = int64(-4503599627370496) >> (uint(EK) % 64) & eu
	*(*int64)(unsafe.Add(a, uint32(jZ))) = EL
	Eg = base.F64_sub(ep, base.F64_reinterpret_i64(EL))
om:
	iC = Eg
J:
	j0 = base.F64_eq(iC, float64(0))
	mU = iC
	X = ep
	goto dE
oj:
	*(*float64)(unsafe.Add(a, uint32(jZ))) = ep
	if base.B2i32(wW == 1024)&base.B2i32(eu&4503599627370495 != 0) != 0 {
		Eg = ep
		goto om
	}
	iC = base.F64_reinterpret_i64(eu & int64(-9223372036854775807-1))
	goto J
ok:
	*(*int64)(unsafe.Add(a, uint32(jZ))) = eu & int64(-9223372036854775807-1)
	iC = ep
	goto J
ol:
	*(*float64)(unsafe.Add(a, uint32(jZ))) = ep
	iC = base.F64_reinterpret_i64(eu & int64(-9223372036854775807-1))
	goto J
dF:
	if j0 != 0 {
		o4 = j0
		goto U
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[5]))
	j1 = Kt
	goto dG
dH:
	m.StepsLeft = b - 1
	Kv = Fn5966(m, ad, j1)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == 1 {
		e = ad
		f = j1
		g = dJ
		h = jY
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = mU
		u = X
		v = K
		w = L
		x = N
		y = al
		s = 29
		goto a
	}
	gl = Kv
	goto dI
dJ:
	wX = Kx
	goto dK
dL:
	wY = 1
	m.StepsLeft = b - 1
	Fn3898(m, wY, 16781495, 0)
	a = m.M
	b = m.StepsLeft
	Kz = m.G1
	if Kz == wY {
		e = ad
		f = gl
		g = dJ
		h = jY
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = mU
		u = X
		v = K
		w = L
		x = N
		y = al
		s = 30
		goto a
	}
	goto dM
dN:
	if base.F64_gt(X, float64(0)) != 0 {
		goto on
	}
	eq = base.F64_neg(X)
oo:
	j2 = c + 680
	ev = base.I64_reinterpret_f64(eq)
	o5 = base.I32_wrap_i64(int64(uint64(ev)>>52)) & 2047
	wZ = o5 - 1023
	if 1075 <= uint32(o5) {
		goto op
	}
	if uint32(o5) <= 1022 {
		goto oq
	}
	EM = base.I64_extend_i32_u(wZ)
	if ev<<(uint(EM)%64)&4503599627370495 == 0 {
		goto or
	}
	EN = int64(-4503599627370496) >> (uint(EM) % 64) & ev
	*(*int64)(unsafe.Add(a, uint32(j2))) = EN
	Eh = base.F64_sub(eq, base.F64_reinterpret_i64(EN))
os:
	mV = Eh
K:
	Ei = *(*float64)(unsafe.Add(a, uint32(c)+680))
	Ej = base.F64_div(Ei, float64(2.13447717e+08))
	Ek = base.F64_floor(Ej)
	o6 = 1
	gm = base.F64_eq(Ek, float64(0))
	s2 = Ek
	s3 = Ei
	ao = mV
	Y = Ej
	goto dO
on:
	eq = X
	goto oo
op:
	*(*float64)(unsafe.Add(a, uint32(j2))) = eq
	if base.B2i32(wZ == 1024)&base.B2i32(ev&4503599627370495 != 0) != 0 {
		Eh = eq
		goto os
	}
	mV = base.F64_reinterpret_i64(ev & int64(-9223372036854775807-1))
	goto K
oq:
	*(*int64)(unsafe.Add(a, uint32(j2))) = ev & int64(-9223372036854775807-1)
	mV = eq
	goto K
or:
	*(*float64)(unsafe.Add(a, uint32(j2))) = eq
	mV = base.F64_reinterpret_i64(ev & int64(-9223372036854775807-1))
	goto K
dP:
	if gm != 0 {
		aD = o6
		xe = gm
		Em = s2
		s6 = s3
		goto d3
	}
	gn = c + 672
	ew = base.I64_reinterpret_f64(Y)
	o7 = base.I32_wrap_i64(int64(uint64(ew)>>52)) & 2047
	w0 = o7 - 1023
	if 1075 <= uint32(o7) {
		goto ot
	}
	if uint32(o7) <= 1022 {
		goto ou
	}
	EO = base.I64_extend_i32_u(w0)
	if ew<<(uint(EO)%64)&4503599627370495 == 0 {
		goto ov
	}
	EP = int64(-4503599627370496) >> (uint(EO) % 64) & ew
	*(*int64)(unsafe.Add(a, uint32(gn))) = EP
	El = base.F64_sub(Y, base.F64_reinterpret_i64(EP))
ow:
	mW = El
L:
	ZP = *(*float64)(unsafe.Add(a, uint32(c)+672))
	o8 = gn
	fN = ZP
	iD = mW
	goto dQ
ot:
	*(*float64)(unsafe.Add(a, uint32(gn))) = Y
	if base.B2i32(w0 == 1024)&base.B2i32(ew&4503599627370495 != 0) != 0 {
		El = Y
		goto ow
	}
	mW = base.F64_reinterpret_i64(ew & int64(-9223372036854775807-1))
	goto L
ou:
	*(*int64)(unsafe.Add(a, uint32(gn))) = ew & int64(-9223372036854775807-1)
	mW = Y
	goto L
ov:
	*(*float64)(unsafe.Add(a, uint32(gn))) = Y
	mW = base.F64_reinterpret_i64(ew & int64(-9223372036854775807-1))
	goto L
dR:
	j3 = 0
	KD = m.G1
	if KD == 2 {
		goto ox
	}
	s4 = fN
	w1 = j3
	w2 = j3
	w3 = j3
oy:
	KL = m.G1
	if KL == 2 {
		goto oz
	}
	o9 = j3
oA:
	KS = m.G1
	if KS == 0 {
		goto oB
	}
	j5 = w1
	j6 = w2
	pb = w3
oC:
	KV = m.G1
	w5 = 0
	if base.B2i32(KV == w5)|base.B2i32(o9 == w5) != 0 {
		goto oD
	}
	dc = j5
oE:
	KY = m.G1
	if KY == 0 {
		goto oF
	}
	pc = j6
oG:
	KZ = m.G1
	if KZ == 0 {
		goto oH
	}
oI:
	K1 = m.G1
	if base.B2i32(K1 == 0)|base.B2i32(o9 == 1) != 0 {
		goto oJ
	}
o:
	K3 = m.G1
	if K3 == 0 {
		goto oK
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Ld = m.G1
	if Ld == 1 {
		e = ad
		f = o8
		g = dJ
		h = gm
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = iD
		w = ao
		x = Y
		y = al
		s = 31
		goto a
	}
	gp = xa
	goto dS
ox:
	KE = m.G2
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = KG - 20
	KH = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(KH)))
	ZQ = *(*float64)(unsafe.Add(a, uint32(j4)))
	KI = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	KJ = *(*int32)(unsafe.Add(a, uint32(j4)+16))
	KK = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	s4 = ZQ
	w1 = KK
	w2 = KI
	w3 = KJ
	goto oy
ap:
	K4 = m.G2
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)))
	*(*int32)(unsafe.Add(a, uint32(K5))) = w9
	K6 = m.G2
	K7 = m.G2
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)))
	*(*int32)(unsafe.Add(a, uint32(K6))) = K8 + 4
	K9 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*float64)(unsafe.Add(a, uint32(j7))) = s4
	*(*int32)(unsafe.Add(a, uint32(j7)+8)) = w7
	*(*int32)(unsafe.Add(a, uint32(j7)+12)) = w8
	*(*int32)(unsafe.Add(a, uint32(j7)+16)) = pb
	La = m.G2
	Lb = m.G2
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)))
	*(*int32)(unsafe.Add(a, uint32(La))) = Lc + 20
	xa = 0
	goto ao
oz:
	KM = m.G2
	KN = m.G2
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	*(*int32)(unsafe.Add(a, uint32(KM))) = KO - 4
	KP = m.G2
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)))
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)))
	o9 = KR
	goto oA
oB:
	KT = m.G0
	pa = KT - 16
	m.G0 = pa
	w4 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(pa)+12)) = w4
	KU = *(*int32)(unsafe.Add(a, _consts[6]))
	j5 = w4
	j6 = KU
	pb = pa
	goto oC
oD:
	m.StepsLeft = b - 1
	KW = Fn4356(m, j5, j6, 4, 20)
	a = m.M
	b = m.StepsLeft
	KX = m.G1
	if KX == 1 {
		w7 = j5
		w8 = j6
		w9 = 0
		goto ap
	}
	dc = KW
	goto oE
oF:
	*(*float64)(unsafe.Add(a, uint32(dc+12))) = s4
	pc = base.B2i32(dc == 0)
	goto oG
oH:
	if pc != 0 {
		goto o
	}
	if dc&3 != 0 {
		goto o
	}
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	if K0&8 != 0 {
		goto o
	}
	goto oI
oJ:
	m.StepsLeft = b - 1
	Fn8322(m, dc)
	a = m.M
	b = m.StepsLeft
	w6 = 1
	K2 = m.G1
	if K2 == w6 {
		w7 = dc
		w8 = pc
		w9 = w6
		goto ap
	}
	goto o
oK:
	m.G0 = pb + 16
	xa = dc
	goto ao
dT:
	Lf = *(*int32)(unsafe.Add(a, _consts[7]))
	gq = Lf
	goto dU
dV:
	xb = Lg
	goto dW
dX:
	Lh = m.G1
	if base.B2i32(Lh == 0)|base.B2i32(d == 32) != 0 {
		goto oL
	}
	pd = gq
oM:
	Lk = m.G1
	if Lk == 0 {
		goto oN
	}
oO:
	j8 = pd
	goto dY
oL:
	m.StepsLeft = b - 1
	Li = Fn7829(m, 16824934, 5)
	a = m.M
	b = m.StepsLeft
	Lj = m.G1
	if Lj == 1 {
		e = ad
		f = gq
		g = dJ
		h = gp
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = iD
		w = ao
		x = Y
		y = al
		s = 32
		goto a
	}
	pd = Li
	goto oM
oN:
	*(*int32)(unsafe.Add(a, _consts[7])) = pd
	goto oO
dZ:
	s5 = iD
	goto d0
d1:
	xc = 0
	m.StepsLeft = b - 1
	Ln = Fn8516(m, gp, j8, xc, xc)
	a = m.M
	b = m.StepsLeft
	Lo = m.G1
	if Lo == 1 {
		e = ad
		f = j8
		g = dJ
		h = gp
		i = aa
		j = c
		k = dK
		l = db
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = fN
		u = X
		v = s5
		w = ao
		x = Y
		y = al
		s = 33
		goto a
	}
	xd = Ln
	goto d2
d4:
	fO = base.F64_mul(ao, float64(86400))
	j9 = c + 664
	ex = base.I64_reinterpret_f64(fO)
	pe = base.I32_wrap_i64(int64(uint64(ex)>>52)) & 2047
	xf = pe - 1023
	if 1075 <= uint32(pe) {
		goto oP
	}
	if uint32(pe) <= 1022 {
		goto oQ
	}
	EQ = base.I64_extend_i32_u(xf)
	if ex<<(uint(EQ)%64)&4503599627370495 == 0 {
		goto oR
	}
	ER = int64(-4503599627370496) >> (uint(EQ) % 64) & ex
	*(*int64)(unsafe.Add(a, uint32(j9))) = ER
	En = base.F64_sub(fO, base.F64_reinterpret_i64(ER))
oS:
	mX = En
M:
	mY = base.F64_mul(mX, float64(1e+09))
	ES = base.I64_reinterpret_f64(mY)
	xg = base.I32_wrap_i64(int64(uint64(ES)>>52)) & 2047
	if uint32(xg) <= 1074 {
		goto oT
	}
	Eq = mY
oU:
	Er = Eq
oV:
	xh = 1
	Es = *(*float64)(unsafe.Add(a, uint32(c)+664))
	gr = base.F64_gt(X, float64(0))
	eT = base.I32_trunc_sat_f64_s(Er)<<(uint(xh)%32) | xh
	gs = base.I32_trunc_sat_f64_s(Es)
	aI = Es
	iE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(s6))
	goto d5
oP:
	*(*float64)(unsafe.Add(a, uint32(j9))) = fO
	if base.B2i32(xf == 1024)&base.B2i32(ex&4503599627370495 != 0) != 0 {
		En = fO
		goto oS
	}
	mX = base.F64_reinterpret_i64(ex & int64(-9223372036854775807-1))
	goto M
oQ:
	*(*int64)(unsafe.Add(a, uint32(j9))) = ex & int64(-9223372036854775807-1)
	mX = fO
	goto M
oR:
	*(*float64)(unsafe.Add(a, uint32(j9))) = fO
	mX = base.F64_reinterpret_i64(ex & int64(-9223372036854775807-1))
	goto M
oT:
	if uint32(xg) <= 1021 {
		goto oW
	}
	mZ = base.F64_abs(mY)
	m0 = base.F64_sub(base.F64_add(base.F64_add(mZ, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), mZ)
	if base.F64_gt(m0, float64(0.5)) != 0 {
		goto oX
	}
	Eo = base.F64_add(mZ, m0)
	if base.F64_le(m0, float64(-0.5)) == 0 {
		m1 = Eo
		goto aq
	}
	m1 = base.F64_add(Eo, float64(1))
aq:
	if ES < 0 {
		goto oY
	}
	Ep = m1
oZ:
	Eq = Ep
	goto oU
oW:
	Er = base.F64_mul(mY, float64(0))
	goto oV
oX:
	m1 = base.F64_add(base.F64_add(mZ, m0), float64(-1))
	goto aq
oY:
	Ep = base.F64_neg(m1)
	goto oZ
d6:
	if gr != 0 {
		aO = eT
		by = gs
		xl = db
		a4 = iE
		goto eg
	}
	Lr = *(*int32)(unsafe.Add(a, _consts[8]))
	gt = Lr
	goto d7
d8:
	xi = Ls
	goto d9
ea:
	Lt = m.G1
	if base.B2i32(Lt == 0)|base.B2i32(d == 34) != 0 {
		goto o0
	}
	pf = gt
o1:
	Lw = m.G1
	if Lw == 0 {
		goto o2
	}
o3:
	ka = pf
	goto eb
o0:
	m.StepsLeft = b - 1
	Lu = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	Lv = m.G1
	if Lv == 1 {
		e = ad
		f = aD
		g = gr
		h = eT
		i = aa
		j = c
		k = gs
		l = gt
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = aI
		u = X
		v = iE
		w = ao
		x = Y
		y = al
		s = 34
		goto a
	}
	pf = Lu
	goto o1
o2:
	*(*int32)(unsafe.Add(a, _consts[8])) = pf
	goto o3
ec:
	pg = 0 - gs
	s7 = base.F64_neg(iE)
	goto ed
ee:
	xj = 0
	m.StepsLeft = b - 1
	Lz = Fn8516(m, eT, ka, xj, xj)
	a = m.M
	b = m.StepsLeft
	LA = m.G1
	if LA == 1 {
		e = ad
		f = aD
		g = gr
		h = eT
		i = aa
		j = c
		k = pg
		l = ka
		n = B
		o = ah
		p = bi
		q = ai
		r = aj
		t = aI
		u = X
		v = s7
		w = ao
		x = Y
		y = al
		s = 35
		goto a
	}
	xk = Lz
	goto ef
eh:
	ph = gr
	goto ei
ej:
	if ph != 0 {
		goto ar
	}
	if aO&3 != 0 {
		goto ar
	}
	LD = *(*int32)(unsafe.Add(a, uint32(aO)))
	dL = LD & 31
o4:
	pj = dL - 10
	switch pj {
	case 0:
		kd = pj
		ke = dL
		ce = bi
		goto z
	default:
		xp = dL
	case 5:
		goto o5
	case 11:
		xs = pj
		pk = dL
		pl = bi
		goto eo
	}
o6:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 1
	LE = *(*int32)(unsafe.Add(a, _consts[4]))
	kb = c + 656
	gu = xp
	eU = LE
	goto ek
o5:
	xn = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	xo = base.B2i32(xn == 1)
	if xn == 1 {
		hv = ad
		hw = aD
		lR = xo
		lS = aO
		d7 = aa
		hx = by
		hy = dL
		hz = B
		hA = ah
		hB = bi
		hC = ai
		hD = aj
		iN = aI
		iO = X
		iP = a4
		iQ = ao
		iR = Y
		i4 = al
		goto F
	}
	kd = xo
	ke = dL
	ce = bi
	goto z
ar:
	pi = base.I32_rotl(aO, int32(31))
	if int32(1)<<(uint(pi)%32)&43 != 0 {
		goto o7
	}
	xm = 0
o8:
	if xm != 0 {
		xp = pi
		goto o6
	}
	dL = aO&1 | 20
	goto o4
o7:
	xm = base.B2i32(uint32(pi) <= 5)
	goto o8
el:
	xq = 1
	m.StepsLeft = b - 1
	LG = Fn8516(m, aO, eU, xq, kb)
	a = m.M
	b = m.StepsLeft
	LH = m.G1
	if LH == xq {
		e = ad
		f = aD
		g = kb
		h = aO
		i = aa
		j = c
		k = by
		l = gu
		n = B
		o = ah
		p = eU
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 36
		goto a
	}
	kc = LG
	goto em
en:
	xr = base.B2i32(kc == 0)
	if kc == 0 {
		kd = xr
		ke = gu
		ce = eU
		goto z
	}
	hv = ad
	hw = aD
	lR = xr
	lS = aO
	d7 = aa
	hx = by
	hy = gu
	hz = B
	hA = ah
	hB = eU
	hC = ai
	hD = aj
	iN = aI
	iO = X
	iP = a4
	iQ = ao
	iR = Y
	i4 = al
	goto F
ep:
	xt = base.B2i32(uint32(aO) < 2)
	if uint32(aO) < 2 {
		hv = ad
		hw = aD
		lR = xt
		lS = aO
		d7 = aa
		hx = by
		hy = pk
		hz = B
		hA = ah
		hB = pl
		hC = ai
		hD = aj
		iN = aI
		iO = X
		iP = a4
		iQ = ao
		iR = Y
		i4 = al
		goto F
	}
	xu = xt
	goto eq
er:
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	xv = 0
	xw = base.B2i32(LL&128 == xv)
	if xw == xv {
		goto o9
	}
	xx = 1
pa:
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = aO
	pm = xw
	kf = c + 640
	bz = xx
	goto es
o9:
	LM = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	xx = LM
	goto pa
et:
	xy = 1
	m.StepsLeft = b - 1
	LO = Fn8516(m, bz, 43, xy, kf)
	a = m.M
	b = m.StepsLeft
	LP = m.G1
	if LP == xy {
		e = ad
		f = aD
		g = pm
		h = kf
		i = aa
		j = c
		k = by
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 37
		goto a
	}
	a5 = LO
	goto eu
ev:
	pn = pm
	goto ew
ex:
	if pn != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+624)) = 1
		kg = c + 624
		goto ey
	}
	LS = base.B2i32(a5 < 0)
	if a5 < 0 {
		xD = LS
		goto eD
	}
	xz = base.B2i32(2000000000 <= uint32(a5))
	if 2000000000 <= uint32(a5) {
		xJ = xz
		km = a5
		pp = by
		kn = ce
		goto eP
	}
	W = ad
	bb = aD
	fi = xz
	T = a5
	A = aa
	dj = by
	fj = bz
	fk = B
	cP = ah
	cl = ce
	cm = ai
	cQ = aj
	ct = aI
	cu = X
	bY = a4
	ae = ao
	af = Y
	Z = al
	goto e
ez:
	xA = 1
	m.StepsLeft = b - 1
	LU = Fn8516(m, a5, 60, xA, kg)
	a = m.M
	b = m.StepsLeft
	LV = m.G1
	if LV == xA {
		e = ad
		f = aD
		g = kg
		h = a5
		i = aa
		j = c
		k = by
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 38
		goto a
	}
	kh = LU
	goto eA
eB:
	xB = base.B2i32(kh == 0)
	if kh == 0 {
		xF = xB
		gw = a5
		kj = by
		goto eI
	}
	xC = xB
	goto eC
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 2000000001
	gv = c + 608
	ki = by - 1
	goto eF
eG:
	xE = 1
	m.StepsLeft = b - 1
	LZ = Fn8516(m, a5, 43, xE, gv)
	a = m.M
	b = m.StepsLeft
	L0 = m.G1
	if L0 == xE {
		e = ad
		f = aD
		g = gv
		h = a5
		i = aa
		j = c
		k = ki
		l = bz
		n = B
		o = ah
		p = ce
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 39
		goto a
	}
	po = LZ
	goto eH
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = 2000000001
	L9 = *(*int32)(unsafe.Add(a, _consts[9]))
	kk = c + 592
	gx = L9
	goto eK
eL:
	xG = 1
	m.StepsLeft = b - 1
	Mb = Fn8516(m, gw, gx, xG, kk)
	a = m.M
	b = m.StepsLeft
	Mc = m.G1
	if Mc == xG {
		e = ad
		f = aD
		g = kk
		h = gw
		i = aa
		j = c
		k = kj
		l = bz
		n = B
		o = ah
		p = gx
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 40
		goto a
	}
	kl = Mb
	goto eM
eN:
	xH = base.B2i32(kl == 0)
	if kl == 0 {
		W = ad
		bb = aD
		fi = xH
		T = gw
		A = aa
		dj = kj
		fj = bz
		fk = B
		cP = ah
		cl = gx
		cm = ai
		cQ = aj
		ct = aI
		cu = X
		bY = a4
		ae = ao
		af = Y
		Z = al
		goto e
	}
	xI = xH
	goto eO
eQ:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 2000000001
	gy = c + 576
	ko = pp + 1
	goto eR
eS:
	xK = 1
	m.StepsLeft = b - 1
	Mg = Fn8516(m, km, 45, xK, gy)
	a = m.M
	b = m.StepsLeft
	Mh = m.G1
	if Mh == xK {
		e = ad
		f = aD
		g = gy
		h = km
		i = aa
		j = c
		k = ko
		l = bz
		n = B
		o = ah
		p = kn
		q = ai
		r = aj
		t = aI
		u = X
		v = a4
		w = ao
		x = Y
		y = al
		s = 41
		goto a
	}
	pq = Mg
	goto eT
eU:
	Mk = *(*int32)(unsafe.Add(a, _consts[10]))
	kp = Mk
	goto eV
eW:
	m.StepsLeft = b - 1
	Mm = Fn5966(m, cz, kp)
	a = m.M
	b = m.StepsLeft
	Mn = m.G1
	if Mn == 1 {
		e = bA
		f = cz
		g = bB
		h = kp
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 42
		goto a
	}
	kq = Mm
	goto eX
eY:
	Mp = base.B2i32(kq == 0)
	if kq == 0 {
		x2 = bA
		pD = cz
		pE = bB
		pF = Mp
		pG = bC
		pH = b3
		pI = bD
		pJ = B
		pK = bE
		pL = bF
		pM = bG
		pN = bH
		tc = bT
		td = bU
		te = bV
		tf = bW
		tg = bX
		tx = bZ
		goto fo
	}
	Mq = *(*int32)(unsafe.Add(a, _consts[11]))
	gz = Mq
	goto eZ
e0:
	xL = Mr
	goto e1
e2:
	Ms = m.G1
	if base.B2i32(Ms == 0)|base.B2i32(d == 43) != 0 {
		goto pb
	}
	ps = gz
pc:
	Mv = m.G1
	if Mv == 0 {
		goto pd
	}
pe:
	kr = ps
	goto e3
pb:
	m.StepsLeft = b - 1
	Mt = Fn7829(m, 16831423, 4)
	a = m.M
	b = m.StepsLeft
	Mu = m.G1
	if Mu == 1 {
		e = bA
		f = cz
		g = bB
		h = gz
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 43
		goto a
	}
	ps = Mt
	goto pc
pd:
	*(*int32)(unsafe.Add(a, _consts[11])) = ps
	goto pe
e4:
	xM = 0
	m.StepsLeft = b - 1
	Mx = Fn8516(m, cz, kr, xM, xM)
	a = m.M
	b = m.StepsLeft
	My = m.G1
	if My == 1 {
		e = bA
		f = cz
		g = bB
		h = kr
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 44
		goto a
	}
	bj = Mx
	goto e5
e6:
	MA = *(*int32)(unsafe.Add(a, _consts[12]))
	ks = MA
	goto e7
e8:
	m.StepsLeft = b - 1
	MC = Fn5966(m, bj, ks)
	a = m.M
	b = m.StepsLeft
	MD = m.G1
	if MD == 1 {
		e = bA
		f = bj
		g = bB
		h = ks
		i = bC
		j = c
		k = b3
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 45
		goto a
	}
	kt = MC
	goto e9
fa:
	if kt != 0 {
		cA = bA
		aP = bj
		cB = bB
		pw = kt
		cC = bC
		cD = b3
		cE = bD
		cF = bE
		cG = bF
		cH = bG
		cI = bH
		cr = bT
		cs = bU
		cW = bV
		cX = bW
		cY = bX
		c0 = bZ
		goto W
	}
	gA = 1
	MF = base.B2i32(b3&gA == 0)
	if b3&gA == 0 {
		ab = bA
		aJ = bj
		fV = bB
		ja = MF
		I = bC
		bl = gA
		bm = bD
		a0 = bE
		a1 = bF
		a2 = bG
		ax = bH
		aW = bT
		O = bU
		K = bV
		L = bW
		N = bX
		av = bZ
		goto x
	}
	MG = base.B2i32(bj == 0)
	if bj == 0 {
		pt = MG
		goto as
	}
	xN = bj & 3
	if xN != 0 {
		pt = xN
		goto as
	}
	xO = *(*int32)(unsafe.Add(a, uint32(bj)))
	xP = base.B2i32(xO&31 == 15)
	if xO&31 == 15 {
		ab = bA
		aJ = bj
		fV = bB
		ja = xP
		I = bC
		bl = gA
		bm = bD
		a0 = bE
		a1 = bF
		a2 = bG
		ax = bH
		aW = bT
		O = bU
		K = bV
		L = bW
		N = bX
		av = bZ
		goto x
	}
	pt = xP
as:
	pu = pt
	pv = gA
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn3890(m, bj, 15)
	a = m.M
	b = m.StepsLeft
	MI = m.G1
	if MI == 1 {
		e = bA
		f = bj
		g = bB
		h = pu
		i = bC
		j = c
		k = pv
		l = bD
		n = B
		o = bE
		p = bF
		q = bG
		r = bH
		t = bT
		u = bU
		v = bV
		w = bW
		x = bX
		y = bZ
		s = 46
		goto a
	}
	goto fd
fe:
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	xQ = aP & 1
	if xQ != 0 {
		ku = xQ
		m6 = cr
		m7 = cs
		goto N
	}
	ML = base.B2i32(aP == 0)
	if aP == 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = ML
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	xR = aP & 2
	if xR != 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = xR
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	MM = *(*int32)(unsafe.Add(a, uint32(aP)))
	px = MM&31 - 4
	switch px {
	case 0:
		goto pf
	default:
		C = cA
		a6 = aP
		bI = cB
		eW = px
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = cr
		E = cs
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	case 6:
		ku = px
		m6 = cr
		m7 = cs
	case 11:
		goto pg
	}
N:
	MN = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	ab = cA
	aJ = MN
	fV = cB
	ja = ku
	I = cC
	bl = cD
	bm = cE
	a0 = cF
	a1 = cG
	a2 = cH
	ax = cI
	aW = m6
	O = m7
	K = cW
	L = cX
	N = cY
	av = c0
	goto x
pf:
	er = *(*float64)(unsafe.Add(a, uint32(aP+12)))
	ET = base.I64_reinterpret_f64(er)
	xU = base.I32_wrap_i64(int64(uint64(ET)>>52)) & 2047
	if uint32(xU) <= 1074 {
		goto ph
	}
	Ev = er
pi:
	m5 = Ev
pj:
	py = base.F64_ne(m5, er)
	if py != 0 {
		C = cA
		a6 = aP
		bI = cB
		eW = py
		z = cC
		a7 = cD
		ay = cE
		cK = B
		U = cF
		V = cG
		P = cH
		R = cI
		Q = m5
		E = er
		F = cW
		G = cX
		H = cY
		D = c0
		goto f
	}
	ku = py
	m6 = m5
	m7 = er
	goto N
pg:
	xS = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	xT = base.B2i32(xS == 3)
	if xS == 3 {
		ku = xT
		m6 = cr
		m7 = cs
		goto N
	}
	C = cA
	a6 = aP
	bI = cB
	eW = xT
	z = cC
	a7 = cD
	ay = cE
	cK = B
	U = cF
	V = cG
	P = cH
	R = cI
	Q = cr
	E = cs
	F = cW
	G = cX
	H = cY
	D = c0
	goto f
ph:
	if uint32(xU) <= 1021 {
		goto pk
	}
	m2 = base.F64_abs(er)
	m3 = base.F64_sub(base.F64_add(base.F64_add(m2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), m2)
	if base.F64_gt(m3, float64(0.5)) != 0 {
		goto pl
	}
	Et = base.F64_add(m2, m3)
	if base.F64_le(m3, float64(-0.5)) == 0 {
		m4 = Et
		goto at
	}
	m4 = base.F64_add(Et, float64(1))
at:
	if ET < 0 {
		goto pm
	}
	Eu = m4
pn:
	Ev = Eu
	goto pi
pk:
	m5 = base.F64_mul(er, float64(0))
	goto pj
pl:
	m4 = base.F64_add(base.F64_add(m2, m3), float64(-1))
	goto at
pm:
	Eu = base.F64_neg(m4)
	goto pn
fh:
	MP = *(*int32)(unsafe.Add(a, uint32(cJ)+24))
	MQ = *(*int32)(unsafe.Add(a, uint32(cJ)+32))
	MR = *(*int32)(unsafe.Add(a, uint32(cJ)+28))
	EF = *(*float32)(unsafe.Add(a, uint32(cJ)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	x1 = 63
	MS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ky = MS&-6 | 1
	kz = pA & x1
	kA = MP
	kB = MR
	kC = int32(uint32(pA)>>6) & x1
	kD = int32(uint32(pA)>>12) & 31
	kE = MQ
	m8 = base.F64_promote_f32(EF)
	tw = EF
	goto fi
fj:
	pB = 0
	m.StepsLeft = b - 1
	MU = Fn368(m, kv, kw, kx, kA, kE, kB, m8, pB, pB, pB, kD, kC, kz, ky)
	a = m.M
	b = m.StepsLeft
	MV = m.G1
	if MV == 1 {
		e = kv
		f = ky
		g = kz
		h = kw
		i = cJ
		j = c
		k = kx
		l = pz
		n = kA
		o = kB
		p = kC
		q = kD
		r = kE
		t = m8
		u = s8
		v = s9
		w = ta
		x = tb
		y = tw
		s = 47
		goto a
	}
	pC = MU
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn3914(m, eV, 16870111)
	a = m.M
	b = m.StepsLeft
	MY = m.G1
	if MY == 1 {
		e = eV
		f = gB
		g = gC
		h = gD
		i = gE
		j = c
		k = gF
		l = gG
		n = gH
		o = gI
		p = gJ
		q = gK
		r = gL
		t = iF
		u = iG
		v = iH
		w = iI
		x = iJ
		y = i2
		s = 48
		goto a
	}
	goto fm
fn:
	base.Wasm_trap_unreachable()
	for {
	}
fp:
	M1 = *(*int32)(unsafe.Add(a, _consts[13]))
	kF = M1
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn3887(m, kF, 16906263, 0)
	a = m.M
	b = m.StepsLeft
	M3 = m.G1
	if M3 == 1 {
		e = kF
		f = pD
		g = pE
		h = pF
		i = pG
		j = c
		k = pH
		l = pI
		n = pJ
		o = pK
		p = pL
		q = pM
		r = pN
		t = tc
		u = td
		v = te
		w = tf
		x = tg
		y = tx
		s = 49
		goto a
	}
	goto fs
ft:
	base.Wasm_trap_unreachable()
	for {
	}
fu:
	M6 = *(*int32)(unsafe.Add(a, _consts[5]))
	kG = M6
	goto fv
fw:
	m.StepsLeft = b - 1
	M8 = Fn5966(m, C, kG)
	a = m.M
	b = m.StepsLeft
	M9 = m.G1
	if M9 == 1 {
		e = C
		f = a6
		g = bI
		h = kG
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 50
		goto a
	}
	kH = M8
	goto fx
fy:
	x3 = Na
	goto fz
fA:
	Nb = m.G1
	if base.B2i32(Nb == 0)|base.B2i32(d == 51) != 0 {
		goto po
	}
pp:
	goto fB
po:
	x4 = 1
	m.StepsLeft = b - 1
	Fn3898(m, x4, 16781495, 0)
	a = m.M
	b = m.StepsLeft
	Nc = m.G1
	if Nc == x4 {
		e = C
		f = a6
		g = bI
		h = kH
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 51
		goto a
	}
	goto pp
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	kI = c + 304
	goto fD
fE:
	x5 = 1
	m.StepsLeft = b - 1
	Nf = Fn8516(m, a6, 60, x5, kI)
	a = m.M
	b = m.StepsLeft
	Ng = m.G1
	if Ng == x5 {
		e = C
		f = a6
		g = bI
		h = kI
		i = z
		j = c
		k = a7
		l = ay
		n = cK
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 52
		goto a
	}
	az = Nf
	goto fF
fG:
	kJ = kI
	goto fH
fI:
	if kJ != 0 {
		dM = a6
		x9 = kJ
		goto fQ
	}
	Nj = *(*int32)(unsafe.Add(a, _consts[14]))
	gM = Nj
	goto fJ
fK:
	x6 = Nk
	goto fL
fM:
	Nl = m.G1
	if base.B2i32(Nl == 0)|base.B2i32(d == 53) != 0 {
		goto pq
	}
	pO = gM
pr:
	No = m.G1
	if No == 0 {
		goto ps
	}
pt:
	kK = pO
	goto fN
pq:
	m.StepsLeft = b - 1
	Nm = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	Nn = m.G1
	if Nn == 1 {
		e = C
		f = a6
		g = bI
		h = gM
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 53
		goto a
	}
	pO = Nm
	goto pr
ps:
	*(*int32)(unsafe.Add(a, _consts[14])) = pO
	goto pt
fO:
	x7 = 0
	m.StepsLeft = b - 1
	Nq = Fn8516(m, a6, kK, x7, x7)
	a = m.M
	b = m.StepsLeft
	Nr = m.G1
	if Nr == 1 {
		e = C
		f = a6
		g = bI
		h = kK
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 54
		goto a
	}
	x8 = Nq
	goto fP
fR:
	Nt = *(*int32)(unsafe.Add(a, _consts[15]))
	gN = Nt
	goto fS
fT:
	ya = Nu
	goto fU
fV:
	Nv = m.G1
	if base.B2i32(Nv == 0)|base.B2i32(d == 55) != 0 {
		goto pu
	}
	pP = gN
pv:
	Ny = m.G1
	if Ny == 0 {
		goto pw
	}
px:
	kL = pP
	goto fW
pu:
	m.StepsLeft = b - 1
	Nw = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	Nx = m.G1
	if Nx == 1 {
		e = C
		f = dM
		g = bI
		h = gN
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 55
		goto a
	}
	pP = Nw
	goto pv
pw:
	*(*int32)(unsafe.Add(a, _consts[15])) = pP
	goto px
fX:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 426895435
	kM = c + 288
	goto fY
fZ:
	yb = 1
	m.StepsLeft = b - 1
	NB = Fn8516(m, dM, kL, yb, kM)
	a = m.M
	b = m.StepsLeft
	NC = m.G1
	if NC == yb {
		e = C
		f = dM
		g = kM
		h = kL
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 56
		goto a
	}
	a3 = NB
	goto f0
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 426895435
	gO = c + 272
	goto f2
f3:
	yc = 1
	m.StepsLeft = b - 1
	NF = Fn8516(m, dM, 37, yc, gO)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == yc {
		e = C
		f = dM
		g = gO
		h = a3
		i = z
		j = c
		k = a7
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 57
		goto a
	}
	dN = NF
	goto f4
f5:
	NI = *(*int32)(unsafe.Add(a, _consts[16]))
	gP = NI
	goto f6
f7:
	yd = NJ
	goto f8
f9:
	NK = m.G1
	if base.B2i32(NK == 0)|base.B2i32(d == 58) != 0 {
		goto py
	}
	pQ = gP
pz:
	NN = m.G1
	if NN == 0 {
		goto pA
	}
pB:
	kN = pQ
	goto ga
py:
	m.StepsLeft = b - 1
	NL = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	NM = m.G1
	if NM == 1 {
		e = C
		f = dN
		g = gO
		h = a3
		i = z
		j = c
		k = gP
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 58
		goto a
	}
	pQ = NL
	goto pz
pA:
	*(*int32)(unsafe.Add(a, _consts[16])) = pQ
	goto pB
gb:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 3
	kO = c + 256
	goto gc
gd:
	ye = 1
	m.StepsLeft = b - 1
	NQ = Fn8516(m, dN, kN, ye, kO)
	a = m.M
	b = m.StepsLeft
	NR = m.G1
	if NR == ye {
		e = C
		f = dN
		g = kO
		h = a3
		i = z
		j = c
		k = kN
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 59
		goto a
	}
	eX = NQ
	goto ge
gf:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 3
	kP = c + 240
	goto gg
gh:
	yf = 1
	m.StepsLeft = b - 1
	NU = Fn8516(m, dN, 37, yf, kP)
	a = m.M
	b = m.StepsLeft
	NV = m.G1
	if NV == yf {
		e = C
		f = dN
		g = kP
		h = a3
		i = z
		j = c
		k = eX
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 60
		goto a
	}
	kQ = NU
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 172801
	gQ = c + 224
	goto gk
gl:
	yg = 1
	m.StepsLeft = b - 1
	NY = Fn8516(m, kQ, 42, yg, gQ)
	a = m.M
	b = m.StepsLeft
	NZ = m.G1
	if NZ == yg {
		e = C
		f = kQ
		g = gQ
		h = a3
		i = z
		j = c
		k = eX
		l = ay
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 61
		goto a
	}
	dO = NY
	goto gm
gn:
	N1 = *(*int32)(unsafe.Add(a, _consts[17]))
	gR = N1
	goto gp
gq:
	yh = N2
	goto gr
gs:
	N3 = m.G1
	if base.B2i32(N3 == 0)|base.B2i32(d == 62) != 0 {
		goto pC
	}
	pR = gR
pD:
	N6 = m.G1
	if N6 == 0 {
		goto pE
	}
pF:
	kR = pR
	goto gt
pC:
	m.StepsLeft = b - 1
	N4 = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	N5 = m.G1
	if N5 == 1 {
		e = C
		f = dO
		g = gQ
		h = a3
		i = z
		j = c
		k = eX
		l = gR
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 62
		goto a
	}
	pR = N4
	goto pD
pE:
	*(*int32)(unsafe.Add(a, _consts[17])) = pR
	goto pF
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 3
	kS = c + 208
	cf = eX >> 1
	goto gv
gw:
	yi = 1
	m.StepsLeft = b - 1
	N9 = Fn8516(m, dO, kR, yi, kS)
	a = m.M
	b = m.StepsLeft
	Oa = m.G1
	if Oa == yi {
		e = C
		f = dO
		g = kS
		h = a3
		i = z
		j = c
		k = cf
		l = kR
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 63
		goto a
	}
	kT = N9
	goto gx
gy:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	kU = c + 192
	goto gz
gA:
	yj = 1
	m.StepsLeft = b - 1
	Od = Fn8516(m, dO, 37, yj, kU)
	a = m.M
	b = m.StepsLeft
	Oe = m.G1
	if Oe == yj {
		e = C
		f = dO
		g = kU
		h = a3
		i = z
		j = c
		k = cf
		l = kT
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 64
		goto a
	}
	kV = Od
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 2000000001
	kW = c + 176
	dd = kT >> 1
	goto gD
gE:
	yk = 1
	m.StepsLeft = b - 1
	Oh = Fn8516(m, kV, 42, yk, kW)
	a = m.M
	b = m.StepsLeft
	Oi = m.G1
	if Oi == yk {
		e = C
		f = kV
		g = kW
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = az
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 65
		goto a
	}
	de = Oh
	goto gF
gG:
	dP = kW
	goto gH
gI:
	if dP != 0 {
		aQ = de
		aE = a3
		a8 = cf
		bJ = dd
		yr = az
		goto g0
	}
	Ol = *(*int32)(unsafe.Add(a, _consts[18]))
	gS = Ol
	goto gJ
gK:
	yl = Om
	goto gL
gM:
	On = m.G1
	if base.B2i32(On == 0)|base.B2i32(d == 66) != 0 {
		goto pG
	}
	pS = gS
pH:
	Oq = m.G1
	if Oq == 0 {
		goto pI
	}
pJ:
	kX = pS
	goto gN
pG:
	m.StepsLeft = b - 1
	Oo = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	Op = m.G1
	if Op == 1 {
		e = C
		f = de
		g = dP
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = gS
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 66
		goto a
	}
	pS = Oo
	goto pH
pI:
	*(*int32)(unsafe.Add(a, _consts[18])) = pS
	goto pJ
gO:
	ym = 0
	m.StepsLeft = b - 1
	Os = Fn8516(m, a3, kX, ym, ym)
	a = m.M
	b = m.StepsLeft
	Ot = m.G1
	if Ot == 1 {
		e = C
		f = de
		g = dP
		h = a3
		i = z
		j = c
		k = cf
		l = dd
		n = kX
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 67
		goto a
	}
	kY = Os
	goto gP
gQ:
	Ov = *(*int32)(unsafe.Add(a, _consts[19]))
	gT = Ov
	goto gR
gS:
	yn = Ow
	goto gT
gU:
	Ox = m.G1
	if base.B2i32(Ox == 0)|base.B2i32(d == 68) != 0 {
		goto pK
	}
	pT = gT
pL:
	OA = m.G1
	if OA == 0 {
		goto pM
	}
pN:
	kZ = pT
	goto gV
pK:
	m.StepsLeft = b - 1
	Oy = Fn7829(m, 16935230, 2)
	a = m.M
	b = m.StepsLeft
	Oz = m.G1
	if Oz == 1 {
		e = C
		f = de
		g = dP
		h = kY
		i = z
		j = c
		k = cf
		l = dd
		n = gT
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 68
		goto a
	}
	pT = Oy
	goto pL
pM:
	*(*int32)(unsafe.Add(a, _consts[19])) = pT
	goto pN
gW:
	yo = 0
	pU = yo - cf
	pV = yo - dd
	goto gX
gY:
	yp = 0
	m.StepsLeft = b - 1
	OD = Fn8516(m, de, kZ, yp, yp)
	a = m.M
	b = m.StepsLeft
	OE = m.G1
	if OE == 1 {
		e = C
		f = de
		g = dP
		h = kY
		i = z
		j = c
		k = pU
		l = pV
		n = kZ
		o = U
		p = V
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 69
		goto a
	}
	yq = OD
	goto gZ
g1:
	pW = dP
	goto g2
g3:
	if pW != 0 {
		goto au
	}
	if aQ&3 != 0 {
		goto au
	}
	OH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dQ = OH & 31
pO:
	pY = dQ - 10
	switch pY {
	case 0:
		k2 = pY
		k3 = dQ
		cg = V
		goto B
	default:
		yv = dQ
	case 5:
		goto pP
	case 11:
		yy = pY
		pZ = dQ
		p0 = V
		goto g8
	}
pQ:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 1
	OI = *(*int32)(unsafe.Add(a, _consts[4]))
	k0 = c + 160
	gU = yv
	eY = OI
	goto g4
pP:
	yt = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	yu = base.B2i32(yt == 1)
	if yt == 1 {
		le = aQ
		lf = yu
		gZ = bJ
		g0 = dQ
		g1 = V
		goto C
	}
	k2 = yu
	k3 = dQ
	cg = V
	goto B
au:
	pX = base.I32_rotl(aQ, int32(31))
	if int32(1)<<(uint(pX)%32)&43 != 0 {
		goto pR
	}
	ys = 0
pS:
	if ys != 0 {
		yv = pX
		goto pQ
	}
	dQ = aQ&1 | 20
	goto pO
pR:
	ys = base.B2i32(uint32(pX) <= 5)
	goto pS
g5:
	yw = 1
	m.StepsLeft = b - 1
	OK = Fn8516(m, aQ, eY, yw, k0)
	a = m.M
	b = m.StepsLeft
	OL = m.G1
	if OL == yw {
		e = C
		f = aQ
		g = k0
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = gU
		o = U
		p = eY
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 70
		goto a
	}
	k1 = OK
	goto g6
g7:
	yx = base.B2i32(k1 == 0)
	if k1 == 0 {
		k2 = yx
		k3 = gU
		cg = eY
		goto B
	}
	le = aQ
	lf = yx
	gZ = bJ
	g0 = gU
	g1 = eY
	goto C
g9:
	yz = base.B2i32(uint32(aQ) < 2)
	if uint32(aQ) < 2 {
		le = aQ
		lf = yz
		gZ = bJ
		g0 = pZ
		g1 = p0
		goto C
	}
	yA = yz
	goto ha
hb:
	OP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	yB = 0
	yC = base.B2i32(OP&128 == yB)
	if yC == yB {
		goto pT
	}
	yD = 1
pU:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aQ
	k4 = c + 144
	p1 = yC
	bK = yD
	goto hc
pT:
	OQ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	yD = OQ
	goto pU
hd:
	yE = 1
	m.StepsLeft = b - 1
	OS = Fn8516(m, bK, 43, yE, k4)
	a = m.M
	b = m.StepsLeft
	OT = m.G1
	if OT == yE {
		e = C
		f = k4
		g = p1
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 71
		goto a
	}
	a9 = OS
	goto he
hf:
	p2 = p1
	goto hg
hh:
	if p2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = 1
		k5 = c + 128
		goto hi
	}
	OW = base.B2i32(a9 < 0)
	if a9 < 0 {
		yJ = OW
		goto hn
	}
	yF = base.B2i32(2000000000 <= uint32(a9))
	if 2000000000 <= uint32(a9) {
		lb = a9
		yP = yF
		p4 = bJ
		lc = cg
		goto hz
	}
	S = a9
	eZ = yF
	df = bJ
	e0 = bK
	dg = cg
	goto g
hj:
	yG = 1
	m.StepsLeft = b - 1
	OY = Fn8516(m, a9, 60, yG, k5)
	a = m.M
	b = m.StepsLeft
	OZ = m.G1
	if OZ == yG {
		e = C
		f = a9
		g = k5
		h = aE
		i = z
		j = c
		k = a8
		l = bJ
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 72
		goto a
	}
	k6 = OY
	goto hk
hl:
	yH = base.B2i32(k6 == 0)
	if k6 == 0 {
		gW = a9
		yL = yH
		k8 = bJ
		goto hs
	}
	yI = yH
	goto hm
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2000000001
	gV = c + 112
	k7 = bJ - 1
	goto hp
hq:
	yK = 1
	m.StepsLeft = b - 1
	O3 = Fn8516(m, a9, 43, yK, gV)
	a = m.M
	b = m.StepsLeft
	O4 = m.G1
	if O4 == yK {
		e = C
		f = a9
		g = gV
		h = aE
		i = z
		j = c
		k = a8
		l = k7
		n = bK
		o = U
		p = cg
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 73
		goto a
	}
	p3 = O3
	goto hr
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2000000001
	O7 = *(*int32)(unsafe.Add(a, _consts[9]))
	k9 = c + 96
	gX = O7
	goto hu
hv:
	yM = 1
	m.StepsLeft = b - 1
	O9 = Fn8516(m, gW, gX, yM, k9)
	a = m.M
	b = m.StepsLeft
	Pa = m.G1
	if Pa == yM {
		e = C
		f = gW
		g = k9
		h = aE
		i = z
		j = c
		k = a8
		l = k8
		n = bK
		o = U
		p = gX
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 74
		goto a
	}
	la = O9
	goto hw
hx:
	yN = base.B2i32(la == 0)
	if la == 0 {
		S = gW
		eZ = yN
		df = k8
		e0 = bK
		dg = gX
		goto g
	}
	yO = yN
	goto hy
hA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2000000001
	gY = c + 80
	ld = p4 + 1
	goto hB
hC:
	yQ = 1
	m.StepsLeft = b - 1
	Pe = Fn8516(m, lb, 45, yQ, gY)
	a = m.M
	b = m.StepsLeft
	Pf = m.G1
	if Pf == yQ {
		e = C
		f = lb
		g = gY
		h = aE
		i = z
		j = c
		k = a8
		l = ld
		n = bK
		o = U
		p = lc
		q = P
		r = R
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 75
		goto a
	}
	p5 = Pe
	goto hD
hE:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	yS = base.B2i32(yR&128 == 0)
	if yR&128 == 0 {
		S = 1
		eZ = yS
		df = gZ
		e0 = g0
		dg = g1
		goto g
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(z)+32))
	yT = Pi
	yU = yS
	goto hF
hG:
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	p6 = cL & 128
	if df == 0 {
		goto pV
	}
	y1 = 0
	if p6 == y1 {
		g3 = cL
		e2 = y1
		g4 = P
		goto av
	}
	if cL&2 != 0 {
		goto pW
	}
	y2 = cL | 2
	*(*int32)(unsafe.Add(a, uint32(z))) = y2
	qb = *(*int32)(unsafe.Add(a, uint32(z)+20))
	y3 = 63
	Pp = *(*int32)(unsafe.Add(a, uint32(z)+28))
	g2 = qb&y3 - Pp + int32(uint32(qb)>>12)&31*3600 + int32(uint32(qb)>>6)&y3*60
	y4 = 86400
	y5 = g2 + y4
	if 86399 < uint32(g2) {
		goto pX
	}
	y6 = g2
pY:
	if g2 < 0 {
		goto pZ
	}
	qc = y6
p0:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = qc
	g3 = y2
	e2 = qc
	g4 = y5
av:
	e3 = df + e2
	y7 = 0
	y8 = base.B2i32(y7 <= e3)
	if y8 == y7 {
		goto p1
	}
	y9 = base.B2i32(uint32(e3) < 86400)
	if uint32(e3) < 86400 {
		e4 = y9
		e5 = a8
		e6 = e3
		dR = g3
		e7 = e2
		e8 = g4
		goto h
	}
	e4 = y9
	e5 = a8 + 1
	e6 = e3 - 86400
	dR = g3
	e7 = e2
	e8 = g4
h:
	lg = e4
	e9 = e5
	ak = e6
	ch = dR
	fa = dR & 128
	dh = e7
	g5 = e8
	goto hH
pV:
	p7 = 0
	Pk = base.B2i32(p6 == p7)
	if p6 == p7 {
		e4 = Pk
		e5 = a8
		e6 = p7
		dR = cL
		e7 = dg
		e8 = P
		goto h
	}
	yV = 0
	yW = base.B2i32(cL&2 == yV)
	if yW == yV {
		goto p2
	}
	yX = cL | 2
	*(*int32)(unsafe.Add(a, uint32(z))) = yX
	p8 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	yY = 63
	Pm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e1 = p8&yY - Pm + int32(uint32(p8)>>12)&31*3600 + int32(uint32(p8)>>6)&yY*60
	yZ = 86400
	y0 = e1 + yZ
	if 86399 < uint32(e1) {
		goto p3
	}
	p9 = e1
p4:
	Pn = base.B2i32(e1 < 0)
	if e1 < 0 {
		goto p5
	}
	qa = p9
p6:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = qa
	e4 = Pn
	e5 = a8
	e6 = qa
	dR = yX
	e7 = p9
	e8 = y0
	goto h
p2:
	Pl = *(*int32)(unsafe.Add(a, uint32(z)+24))
	e4 = yW
	e5 = a8
	e6 = Pl
	dR = cL
	e7 = dg
	e8 = P
	goto h
p3:
	p9 = e1 - yZ
	goto p4
p5:
	qa = y0
	goto p6
pW:
	Po = *(*int32)(unsafe.Add(a, uint32(z)+24))
	g3 = cL
	e2 = Po
	g4 = P
	goto av
pX:
	y6 = g2 - y4
	goto pY
pZ:
	qc = y5
	goto p0
p1:
	e4 = y8
	e5 = a8 - 1
	e6 = e3 + 86400
	dR = g3
	e7 = e2
	e8 = g4
	goto h
hI:
	za = Pq
	goto hJ
hK:
	Pr = m.G1
	if Pr == 0 {
		goto p7
	}
	qe = lg
	qf = e9
	bL = fa
	dS = g5
	fb = R
p8:
	Pt = m.G1
	if base.B2i32(Pt == 0)|base.B2i32(d == 76) != 0 {
		goto p9
	}
	iK = Q
qa:
	Pv = m.G1
	if Pv == 0 {
		goto qb
	}
	qk = qe
	ql = qf
	qm = bL
	qn = dS
	qo = fb
	th = iK
qc:
	PE = m.G1
	if base.B2i32(PE == 0)|base.B2i32(d == 77) != 0 {
		goto qd
	}
qe:
	qp = qk
	zu = ql
	qq = qm
	qr = qn
	qs = qo
	ti = th
qf:
	PG = m.G1
	if PG == 0 {
		goto qg
	}
	qt = qp
	g6 = zu
	g7 = qq
	lh = qr
	li = qs
	iL = ti
	goto hL
p7:
	if fa != 0 {
		qk = lg
		ql = e9
		qm = fa
		qn = g5
		qo = R
		th = Q
		goto qc
	}
	zb = ch & 1
	if zb != 0 {
		qp = zb
		zu = e9
		qq = fa
		qr = g5
		qs = R
		ti = Q
		goto qf
	}
	qd = *(*int32)(unsafe.Add(a, uint32(z)+20))
	zc = int32(uint32(qd) >> 17)
	Ps = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qe = zc
	qf = qd
	bL = int32(uint32(qd)>>22) & 15
	dS = zc & 31
	fb = Ps
	goto p8
p9:
	m.StepsLeft = b - 1
	ZR = Fn360(m, z)
	a = m.M
	b = m.StepsLeft
	Pu = m.G1
	if Pu == 1 {
		e = C
		f = S
		g = qe
		h = aE
		i = z
		j = c
		k = qf
		l = ak
		n = ch
		o = bL
		p = dh
		q = dS
		r = fb
		t = Q
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 76
		goto a
	}
	iK = ZR
	goto qa
qb:
	qg = c + 700
	zd = c + 696
	Pw = base.B2i32(bL < 3)
	ci = fb - Pw
	if base.F64_eq(iK, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto qh
	}
	if bL < 3 {
		goto qi
	}
	qi = bL
qj:
	PA = base.I32_div_s(qi*979-2919, int32(32))
	zj = ci * 1461
	zk = 2
	if ci < 0 {
		goto qk
	}
	zl = int32(uint32(zj) >> (uint(zk) % 32))
ql:
	if ci < 0 {
		goto qm
	}
	PC = base.I32_div_u_s(ci, int32(100))
	qj = PC
qn:
	zn = dS + PA + zl - qj + qj>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(zn), iK) != 0 {
		goto qo
	}
	zq = zn
	zr = 1
qp:
	*(*int32)(unsafe.Add(a, uint32(zd))) = zr
	*(*int32)(unsafe.Add(a, uint32(qg))) = zq
qq:
	zs = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = zs
	PD = *(*int32)(unsafe.Add(a, uint32(z)))
	zt = PD | 1
	*(*int32)(unsafe.Add(a, uint32(z))) = zt
	ha = zt
	aq = aE
	at = zs
	hb = ch
	ba = bL
	cM = qg
	aF = dS
	aG = fb
	aX = iK
	goto l
qh:
	if bL < 3 {
		goto qr
	}
	ze = bL
qs:
	Px = base.I32_div_s(ze*979-2919, int32(32))
	zf = ci * 1461
	zg = 2
	if ci < 0 {
		goto qt
	}
	zh = int32(uint32(zf) >> (uint(zg) % 32))
qu:
	if ci < 0 {
		goto qv
	}
	Pz = base.I32_div_u_s(ci, int32(100))
	qh = Pz
qw:
	*(*int32)(unsafe.Add(a, uint32(qg))) = dS + Px + zh - qh + qh>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(zd))) = 1
	goto qq
qr:
	ze = bL + 12
	goto qs
qt:
	zh = zf >> (uint(zg) % 32)
	goto qu
qv:
	zi = -1
	Py = base.I32_div_u_s(ci^zi, int32(100))
	qh = Py ^ zi
	goto qw
qi:
	qi = bL + 12
	goto qj
qk:
	zl = zj >> (uint(zk) % 32)
	goto ql
qm:
	zm = -1
	PB = base.I32_div_u_s(ci^zm, int32(100))
	qj = PB ^ zm
	goto qn
qo:
	zo = 0
	if bL < 3 {
		goto qx
	}
	zp = zo
qy:
	zq = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fb+zp+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(qi+1), float64(30.6001)))), base.F64_convert_i32_s(dS)), float64(-1524)))
	zr = zo
	goto qp
qx:
	zp = -1
	goto qy
qd:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	PF = m.G1
	if PF == 1 {
		e = C
		f = S
		g = qk
		h = aE
		i = z
		j = c
		k = ql
		l = ak
		n = ch
		o = qm
		p = dh
		q = qn
		r = qo
		t = th
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 77
		goto a
	}
	goto qe
qg:
	PH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ha = qp
	aq = aE
	at = PH
	hb = ch
	ba = qq
	cM = dh
	aF = qr
	aG = qs
	aX = ti
	goto l
hM:
	if g7 != 0 {
		qA = qt
		qB = ch
		qC = g7
		qD = lh
		qE = li
		tj = iL
		goto hR
	}
	zv = ch & 1
	if zv != 0 {
		qF = zv
		dU = ch
		dV = g7
		dW = dh
		dX = lh
		dY = li
		es = iL
		goto X
	}
	qu = *(*int32)(unsafe.Add(a, uint32(z)+20))
	zw = int32(uint32(qu) >> 17)
	PJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qv = zw
	lj = qu
	bM = int32(uint32(qu)>>22) & 15
	dT = zw & 31
	fc = PJ
	goto hN
hO:
	m.StepsLeft = b - 1
	ZS = Fn360(m, z)
	a = m.M
	b = m.StepsLeft
	PL = m.G1
	if PL == 1 {
		e = C
		f = S
		g = qv
		h = aE
		i = z
		j = c
		k = g6
		l = ak
		n = lj
		o = bM
		p = dh
		q = dT
		r = fc
		t = iL
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 78
		goto a
	}
	iM = ZS
	goto hP
hQ:
	qw = c + 700
	zx = c + 696
	PN = base.B2i32(bM < 3)
	cj = fc - PN
	if base.F64_eq(iM, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto qz
	}
	if bM < 3 {
		goto qA
	}
	qy = bM
qB:
	PR = base.I32_div_s(qy*979-2919, int32(32))
	zD = cj * 1461
	zE = 2
	if cj < 0 {
		goto qC
	}
	zF = int32(uint32(zD) >> (uint(zE) % 32))
qD:
	if cj < 0 {
		goto qE
	}
	PT = base.I32_div_u_s(cj, int32(100))
	qz = PT
qF:
	zH = dT + PR + zF - qz + qz>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(zH), iM) != 0 {
		goto qG
	}
	zK = zH
	zL = 1
qH:
	*(*int32)(unsafe.Add(a, uint32(zx))) = zL
	*(*int32)(unsafe.Add(a, uint32(qw))) = zK
qI:
	PU = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = PU
	PV = *(*int32)(unsafe.Add(a, uint32(z)))
	zM = PV | 1
	*(*int32)(unsafe.Add(a, uint32(z))) = zM
	qF = zM
	dU = lj
	dV = bM
	dW = qw
	dX = dT
	dY = fc
	es = iM
	goto X
qz:
	if bM < 3 {
		goto qJ
	}
	zy = bM
qK:
	PO = base.I32_div_s(zy*979-2919, int32(32))
	zz = cj * 1461
	zA = 2
	if cj < 0 {
		goto qL
	}
	zB = int32(uint32(zz) >> (uint(zA) % 32))
qM:
	if cj < 0 {
		goto qN
	}
	PQ = base.I32_div_u_s(cj, int32(100))
	qx = PQ
qO:
	*(*int32)(unsafe.Add(a, uint32(qw))) = dT + PO + zB - qx + qx>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(zx))) = 1
	goto qI
qJ:
	zy = bM + 12
	goto qK
qL:
	zB = zz >> (uint(zA) % 32)
	goto qM
qN:
	zC = -1
	PP = base.I32_div_u_s(cj^zC, int32(100))
	qx = PP ^ zC
	goto qO
qA:
	qy = bM + 12
	goto qB
qC:
	zF = zD >> (uint(zE) % 32)
	goto qD
qE:
	zG = -1
	PS = base.I32_div_u_s(cj^zG, int32(100))
	qz = PS ^ zG
	goto qF
qG:
	zI = 0
	if bM < 3 {
		goto qP
	}
	zJ = zI
qQ:
	zK = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fc+zJ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(qy+1), float64(30.6001)))), base.F64_convert_i32_s(dT)), float64(-1524)))
	zL = zI
	goto qH
qP:
	zJ = -1
	goto qQ
hS:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	PX = m.G1
	if PX == 1 {
		e = C
		f = S
		g = qA
		h = aE
		i = z
		j = c
		k = g6
		l = ak
		n = qB
		o = qC
		p = dh
		q = qD
		r = qE
		t = tj
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 79
		goto a
	}
	goto hT
hU:
	PZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zN = g6 + PZ
	lk = base.B2i32(0 <= zN)
	ll = zN
	goto hV
hW:
	if lk != 0 {
		zP = lk
		g9 = aE
		fd = ll
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 3
	g8 = c + 48
	lm = ll + 213447717
	goto hX
hY:
	zO = 1
	m.StepsLeft = b - 1
	P2 = Fn8516(m, aE, 45, zO, g8)
	a = m.M
	b = m.StepsLeft
	P3 = m.G1
	if P3 == zO {
		e = C
		f = S
		g = g8
		h = aE
		i = z
		j = c
		k = lm
		l = ak
		n = dU
		o = dV
		p = dW
		q = dX
		r = dY
		t = es
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 80
		goto a
	}
	qG = P2
	goto hZ
h1:
	P6 = base.B2i32(uint32(fd) < 213447717)
	if uint32(fd) < 213447717 {
		ha = P6
		aq = g9
		at = fd
		hb = dU
		ba = dV
		cM = dW
		aF = dX
		aG = dY
		aX = es
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 3
	ln = c - -64
	qH = fd - 213447717
	goto h2
h3:
	zQ = 1
	m.StepsLeft = b - 1
	P8 = Fn8516(m, g9, 43, zQ, ln)
	a = m.M
	b = m.StepsLeft
	P9 = m.G1
	if P9 == zQ {
		e = C
		f = S
		g = ln
		h = g9
		i = z
		j = c
		k = qH
		l = ak
		n = dU
		o = dV
		p = dW
		q = dX
		r = dY
		t = es
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 81
		goto a
	}
	zR = P8
	goto h4
h5:
	qI = ha
	goto h6
h7:
	if qI != 0 {
		goto aw
	}
	if aq&3 != 0 {
		goto aw
	}
	Qc = *(*int32)(unsafe.Add(a, uint32(aq)))
	dZ = Qc & 31
qR:
	qK = dZ - 10
	switch qK {
	case 0:
		lq = qK
		hd = dZ
		d0 = cM
		goto D
	default:
		zV = dZ
	case 5:
		goto qS
	case 11:
		zY = qK
		qL = dZ
		qM = cM
		goto ic
	}
qT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	Qd = *(*int32)(unsafe.Add(a, _consts[4]))
	lo = c + 32
	hc = zV
	fe = Qd
	goto h8
qS:
	zT = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	zU = base.B2i32(zT == 1)
	if zT == 1 {
		hg = zU
		lw = aq
		hh = dZ
		hi = cM
		goto E
	}
	lq = zU
	hd = dZ
	d0 = cM
	goto D
aw:
	qJ = base.I32_rotl(aq, int32(31))
	if int32(1)<<(uint(qJ)%32)&43 != 0 {
		goto qU
	}
	zS = 0
qV:
	if zS != 0 {
		zV = qJ
		goto qT
	}
	dZ = aq&1 | 20
	goto qR
qU:
	zS = base.B2i32(uint32(qJ) <= 5)
	goto qV
h9:
	zW = 1
	m.StepsLeft = b - 1
	Qf = Fn8516(m, aq, fe, zW, lo)
	a = m.M
	b = m.StepsLeft
	Qg = m.G1
	if Qg == zW {
		e = C
		f = S
		g = lo
		h = aq
		i = z
		j = c
		k = at
		l = ak
		n = hc
		o = ba
		p = fe
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 82
		goto a
	}
	lp = Qf
	goto ia
ib:
	zX = base.B2i32(lp == 0)
	if lp == 0 {
		lq = zX
		hd = hc
		d0 = fe
		goto D
	}
	hg = zX
	lw = aq
	hh = hc
	hi = fe
	goto E
id:
	zZ = base.B2i32(uint32(aq) < 2)
	if uint32(aq) < 2 {
		hg = zZ
		lw = aq
		hh = qL
		hi = qM
		goto E
	}
	z0 = zZ
	goto ie
ig:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ff = base.B2i32(Qk&128 == 0)
	goto ih
ii:
	z1 = Ql
	goto ij
ik:
	Qm = m.G1
	if base.B2i32(Qm == 0)|base.B2i32(d == 83) != 0 {
		goto qW
	}
qX:
	goto il
qW:
	lr = 0
	Qn = m.G1
	if Qn == 2 {
		goto qY
	}
	aR = z
	z2 = lr
	z3 = lr
	tk = float64(0)
qZ:
	Qv = m.G1
	if Qv == 2 {
		goto q0
	}
	z4 = lr
q1:
	QC = m.G1
	if QC == 0 {
		goto q2
	}
	lt = z2
	z7 = lr
	cN = z3
q3:
	QE = m.G1
	if QE == 0 {
		goto q4
	}
	qP = lt
q5:
	QI = m.G1
	Ag = 0
	if base.B2i32(QI == Ag)|base.B2i32(z4 == Ag) != 0 {
		goto q6
	}
	Ex = tk
q7:
	QK = m.G1
	if QK == 0 {
		goto q8
	}
ax:
	QQ = m.G1
	if QQ == 0 {
		goto q9
	}
ay:
	Q0 = m.G1
	if Q0 == 1 {
		e = C
		f = S
		g = ff
		h = aq
		i = z
		j = c
		k = at
		l = ak
		n = hd
		o = ba
		p = d0
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 83
		goto a
	}
	goto qX
qY:
	Qo = m.G2
	Qp = m.G2
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)))
	*(*int32)(unsafe.Add(a, uint32(Qo))) = Qq - 20
	Qr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(Qr)))
	Qs = *(*int32)(unsafe.Add(a, uint32(ls)))
	Qt = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	Qu = *(*int32)(unsafe.Add(a, uint32(ls)+8))
	ZT = *(*float64)(unsafe.Add(a, uint32(ls)+12))
	aR = Qs
	z2 = Qt
	z3 = Qu
	tk = ZT
	goto qZ
ra:
	QR = m.G2
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	*(*int32)(unsafe.Add(a, uint32(QS))) = 0
	QT = m.G2
	QU = m.G2
	QV = *(*int32)(unsafe.Add(a, uint32(QU)))
	*(*int32)(unsafe.Add(a, uint32(QT))) = QV + 4
	QW = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(QW)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = aR
	*(*int32)(unsafe.Add(a, uint32(lu)+4)) = qP
	*(*int32)(unsafe.Add(a, uint32(lu)+8)) = cN
	*(*float64)(unsafe.Add(a, uint32(lu)+12)) = tk
	QX = m.G2
	QY = m.G2
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)))
	*(*int32)(unsafe.Add(a, uint32(QX))) = QZ + 20
	goto ay
q0:
	Qw = m.G2
	Qx = m.G2
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)))
	*(*int32)(unsafe.Add(a, uint32(Qw))) = Qy - 4
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	QB = *(*int32)(unsafe.Add(a, uint32(QA)))
	z4 = QB
	goto q1
q2:
	QD = m.G0
	z5 = QD - 16
	m.G0 = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	lt = z6
	z7 = z6 & 4
	cN = z5
	goto q3
q4:
	if z7 != 0 {
		goto ax
	}
	if lt&2 != 0 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = lt | 2
	qN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	z8 = 63
	z9 = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	he = qN&z8 - z9 + int32(uint32(qN)>>12)&31*3600 + int32(uint32(qN)>>6)&z8*60
	Aa = 86400
	if 86399 < uint32(he) {
		goto rc
	}
	Ab = he
rd:
	if he < 0 {
		goto re
	}
	qO = Ab
rf:
	*(*int32)(unsafe.Add(a, uint32(aR)+24)) = qO
	Ac = qO
	Ad = z9
rg:
	QH = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Ae = Ac + Ad
	if Ae < 0 {
		goto rh
	}
	Af = base.B2i32(86399 < uint32(Ae))
ri:
	qP = QH + Af
	goto q5
rb:
	QF = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	QG = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	Ac = QG
	Ad = QF
	goto rg
rc:
	Ab = he - Aa
	goto rd
re:
	qO = he + Aa
	goto rf
rh:
	Af = -1
	goto ri
q6:
	m.StepsLeft = b - 1
	ZU = Fn360(m, aR)
	a = m.M
	b = m.StepsLeft
	QJ = m.G1
	if QJ == 1 {
		goto ra
	}
	Ex = ZU
	goto q7
q8:
	Ah = 4
	m.StepsLeft = b - 1
	Fn361(m, qP, Ex, cN+12, cN+8, cN+Ah)
	a = m.M
	b = m.StepsLeft
	QL = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = QL
	QM = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = QM | Ah
	QN = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	QO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	QP = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = QN&131071 | QO<<22 | QP<<17
	goto ax
q9:
	m.G0 = cN + 16
	goto ay
im:
	Q2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	lv = c + 16
	hf = Q2
	goto in
io:
	Ai = 1
	m.StepsLeft = b - 1
	Q4 = Fn8516(m, hf, 43, Ai, lv)
	a = m.M
	b = m.StepsLeft
	Q5 = m.G1
	if Q5 == Ai {
		e = C
		f = S
		g = ff
		h = lv
		i = z
		j = c
		k = at
		l = ak
		n = hf
		o = ba
		p = d0
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 84
		goto a
	}
	qQ = Q4
	goto ip
ir:
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	lx = base.B2i32(Q8&128 == 0)
	goto is
it:
	Aj = Q9
	goto iu
iv:
	Ra = m.G1
	if base.B2i32(Ra == 0)|base.B2i32(d == 85) != 0 {
		goto rj
	}
rk:
	goto iw
rj:
	ly = 0
	Rb = m.G1
	if Rb == 2 {
		goto rl
	}
	aS = z
	Ak = ly
	Al = ly
	tl = float64(0)
rm:
	Rj = m.G1
	if Rj == 2 {
		goto rn
	}
	Am = ly
ro:
	Rq = m.G1
	if Rq == 0 {
		goto rp
	}
	lA = Ak
	Ap = ly
	cO = Al
rq:
	Rs = m.G1
	if Rs == 0 {
		goto rr
	}
	qT = lA
rs:
	Rw = m.G1
	Ay = 0
	if base.B2i32(Rw == Ay)|base.B2i32(Am == Ay) != 0 {
		goto rt
	}
	Ey = tl
ru:
	Ry = m.G1
	if Ry == 0 {
		goto rv
	}
az:
	RE = m.G1
	if RE == 0 {
		goto rw
	}
aA:
	RO = m.G1
	if RO == 1 {
		e = C
		f = S
		g = hg
		h = lx
		i = z
		j = c
		k = at
		l = ak
		n = hh
		o = ba
		p = hi
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 85
		goto a
	}
	goto rk
rl:
	Rc = m.G2
	Rd = m.G2
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	*(*int32)(unsafe.Add(a, uint32(Rc))) = Re - 20
	Rf = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(Rf)))
	Rg = *(*int32)(unsafe.Add(a, uint32(lz)))
	Rh = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	Ri = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	ZV = *(*float64)(unsafe.Add(a, uint32(lz)+12))
	aS = Rg
	Ak = Rh
	Al = Ri
	tl = ZV
	goto rm
rx:
	RF = m.G2
	RG = *(*int32)(unsafe.Add(a, uint32(RF)))
	*(*int32)(unsafe.Add(a, uint32(RG))) = 0
	RH = m.G2
	RI = m.G2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	*(*int32)(unsafe.Add(a, uint32(RH))) = RJ + 4
	RK = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(RK)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = aS
	*(*int32)(unsafe.Add(a, uint32(lB)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(lB)+8)) = cO
	*(*float64)(unsafe.Add(a, uint32(lB)+12)) = tl
	RL = m.G2
	RM = m.G2
	RN = *(*int32)(unsafe.Add(a, uint32(RM)))
	*(*int32)(unsafe.Add(a, uint32(RL))) = RN + 20
	goto aA
rn:
	Rk = m.G2
	Rl = m.G2
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	*(*int32)(unsafe.Add(a, uint32(Rk))) = Rm - 4
	Rn = m.G2
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)))
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	Am = Rp
	goto ro
rp:
	Rr = m.G0
	An = Rr - 16
	m.G0 = An
	Ao = *(*int32)(unsafe.Add(a, uint32(aS)))
	lA = Ao
	Ap = Ao & 4
	cO = An
	goto rq
rr:
	if Ap != 0 {
		goto az
	}
	if lA&2 != 0 {
		goto ry
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = lA | 2
	qR = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	Aq = 63
	Ar = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	hj = qR&Aq - Ar + int32(uint32(qR)>>12)&31*3600 + int32(uint32(qR)>>6)&Aq*60
	As = 86400
	if 86399 < uint32(hj) {
		goto rz
	}
	At = hj
rA:
	if hj < 0 {
		goto rB
	}
	qS = At
rC:
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = qS
	Au = qS
	Av = Ar
rD:
	Rv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Aw = Au + Av
	if Aw < 0 {
		goto rE
	}
	Ax = base.B2i32(86399 < uint32(Aw))
rF:
	qT = Rv + Ax
	goto rs
ry:
	Rt = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	Ru = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	Au = Ru
	Av = Rt
	goto rD
rz:
	At = hj - As
	goto rA
rB:
	qS = hj + As
	goto rC
rE:
	Ax = -1
	goto rF
rt:
	m.StepsLeft = b - 1
	ZW = Fn360(m, aS)
	a = m.M
	b = m.StepsLeft
	Rx = m.G1
	if Rx == 1 {
		goto rx
	}
	Ey = ZW
	goto ru
rv:
	Az = 4
	m.StepsLeft = b - 1
	Fn361(m, qT, Ey, cO+12, cO+8, cO+Az)
	a = m.M
	b = m.StepsLeft
	Rz = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = Rz
	RA = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = RA | Az
	RB = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	RC = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	RD = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = RB&131071 | RC<<22 | RD<<17
	goto az
rw:
	m.G0 = cO + 16
	goto aA
ix:
	RQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	AA = RQ
	goto iy
iz:
	if ak != 0 {
		bN = C
		b4 = S
		d5 = qU
		b5 = am
		aH = z
		d6 = qV
		c1 = D
		goto c
	}
	qW = base.B2i32(S == 0)
	goto iA
iB:
	if qW != 0 {
		goto aB
	}
	if S&3 != 0 {
		goto aB
	}
	RT = *(*int32)(unsafe.Add(a, uint32(S)))
	d1 = RT & 31
rG:
	qY = d1 - 10
	switch qY {
	case 0:
		bN = C
		b4 = S
		d5 = qY
		b5 = am
		aH = z
		d6 = d1
		c1 = D
		goto c
	default:
		AE = d1
	case 5:
		goto rH
	case 11:
		AH = qY
		qZ = d1
		goto iG
	}
rI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	RU = *(*int32)(unsafe.Add(a, _consts[4]))
	lC = RU
	hk = AE
	goto iC
rH:
	AC = *(*int32)(unsafe.Add(a, uint32(S+12)))
	AD = base.B2i32(AC == 1)
	if AC == 1 {
		q0 = AD
		di = d1
		goto Y
	}
	bN = C
	b4 = S
	d5 = AD
	b5 = am
	aH = z
	d6 = d1
	c1 = D
	goto c
aB:
	qX = base.I32_rotl(S, int32(31))
	if int32(1)<<(uint(qX)%32)&43 != 0 {
		goto rJ
	}
	AB = 0
rK:
	if AB != 0 {
		AE = qX
		goto rI
	}
	d1 = S&1 | 20
	goto rG
rJ:
	AB = base.B2i32(uint32(qX) <= 5)
	goto rK
iD:
	AF = 1
	m.StepsLeft = b - 1
	RW = Fn8516(m, S, lC, AF, c)
	a = m.M
	b = m.StepsLeft
	RX = m.G1
	if RX == AF {
		e = C
		f = S
		g = lC
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = hk
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 86
		goto a
	}
	lD = RW
	goto iE
iF:
	AG = base.B2i32(lD == 0)
	if lD == 0 {
		bN = C
		b4 = S
		d5 = AG
		b5 = am
		aH = z
		d6 = hk
		c1 = D
		goto c
	}
	q0 = AG
	di = hk
	goto Y
iH:
	AI = base.B2i32(2 <= uint32(S))
	if 2 <= uint32(S) {
		bN = C
		b4 = S
		d5 = AI
		b5 = am
		aH = z
		d6 = qZ
		c1 = D
		goto c
	}
	AJ = AI
	goto iI
iJ:
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	hl = base.B2i32(R1&128 == 0)
	goto iK
iL:
	AK = R2
	goto iM
iN:
	R3 = m.G1
	if base.B2i32(R3 == 0)|base.B2i32(d == 87) != 0 {
		goto rL
	}
rM:
	R5 = m.G1
	if R5 == 0 {
		goto rN
	}
	AL = hl
rO:
	AM = AL
	goto iO
rL:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	R4 = m.G1
	if R4 == 1 {
		e = C
		f = S
		g = hl
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 87
		goto a
	}
	goto rM
rN:
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if q1 != 0 {
		bN = C
		b4 = S
		d5 = q1
		b5 = am
		aH = z
		d6 = di
		c1 = D
		goto c
	}
	AL = q1
	goto rO
iP:
	if C == 0 {
		goto aC
	}
	if C&3 != 0 {
		goto aC
	}
	hm = C + 4
p:
	lE = *(*int32)(unsafe.Add(a, uint32(hm)))
	if lE == 0 {
		goto rP
	}
	R7 = int32(*(*uint16)(unsafe.Add(a, uint32(lE))))
	if R7&8220 != 0 {
		goto rQ
	}
	AP = lE
rR:
	AQ = AP
rS:
	AR = *(*int32)(unsafe.Add(a, uint32(z)))
	lF = AR
	hn = AQ
	ho = base.B2i32(AR&128 == 0)
	goto iQ
aC:
	switch C {
	case 0:
		hm = 18728596
		goto p
	default:
	case 2:
		goto rT
	case 6:
		goto rU
	}
	if C&1 != 0 {
		goto rV
	}
	AN = 18730076
rW:
	hm = AN
	goto p
rU:
	hm = 18728592
	goto p
rT:
	hm = 18728588
	goto p
rV:
	AN = 18728524
	goto rW
rP:
	AQ = 0
	goto rS
rQ:
	AO = lE
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(AO+20)))
	R8 = int32(*(*uint16)(unsafe.Add(a, uint32(q2))))
	if R8&8220 != 0 {
		AO = q2
		goto rX
	}
	AP = q2
	goto rR
iR:
	AS = R9
	goto iS
iT:
	Sa = m.G1
	if base.B2i32(Sa == 0)|base.B2i32(d == 88) != 0 {
		goto rY
	}
rZ:
	Sc = m.G1
	if Sc != 0 {
		goto r0
	}
	Sd = *(*int32)(unsafe.Add(a, uint32(z)))
	AT = Sd
r1:
	lG = AT
	goto iU
rY:
	m.StepsLeft = b - 1
	Fn365(m, z)
	a = m.M
	b = m.StepsLeft
	Sb = m.G1
	if Sb == 1 {
		e = lF
		f = hn
		g = ho
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = D
		s = 88
		goto a
	}
	goto rZ
r0:
	AT = lF
	goto r1
iV:
	Z8 = *(*float32)(unsafe.Add(a, uint32(z)+12))
	i3 = Z8
	goto iW
iX:
	q3 = 0
	Sg = m.G1
	if Sg == 2 {
		goto r2
	}
	q4 = hn
	q5 = 36
	lH = 17197188
	AU = q3
	AV = q3
r3:
	Sq = m.G1
	if Sq == 2 {
		goto r4
	}
	AW = q3
r5:
	Sx = m.G1
	if Sx == 0 {
		goto r6
	}
	q7 = AU
	q8 = AV
r7:
	SC = m.G1
	AY = 0
	if base.B2i32(SC == AY)|base.B2i32(AW == AY) != 0 {
		goto r8
	}
	AZ = lH
r9:
	SF = m.G1
	if SF == 0 {
		goto sa
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	SP = m.G1
	if SP == 1 {
		e = lG
		f = hn
		g = ho
		h = am
		i = z
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = i3
		s = 89
		goto a
	}
	d2 = A0
	goto iY
r2:
	Sh = m.G2
	Si = m.G2
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)))
	*(*int32)(unsafe.Add(a, uint32(Sh))) = Sj - 20
	Sk = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(Sk)))
	Sl = *(*int32)(unsafe.Add(a, uint32(hp)))
	Sm = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	Sn = *(*int32)(unsafe.Add(a, uint32(hp)+8))
	So = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	Sp = *(*int32)(unsafe.Add(a, uint32(hp)+16))
	q4 = Sl
	q5 = Sm
	lH = Sn
	AU = Sp
	AV = So
	goto r3
sb:
	SG = m.G2
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	*(*int32)(unsafe.Add(a, uint32(SH))) = 0
	SI = m.G2
	SJ = m.G2
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	*(*int32)(unsafe.Add(a, uint32(SI))) = SK + 4
	SL = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(SL)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = q4
	*(*int32)(unsafe.Add(a, uint32(hq)+4)) = q5
	*(*int32)(unsafe.Add(a, uint32(hq)+8)) = lH
	*(*int32)(unsafe.Add(a, uint32(hq)+12)) = q8
	*(*int32)(unsafe.Add(a, uint32(hq)+16)) = q7
	SM = m.G2
	SN = m.G2
	SO = *(*int32)(unsafe.Add(a, uint32(SN)))
	*(*int32)(unsafe.Add(a, uint32(SM))) = SO + 20
	A0 = 0
	goto aD
r4:
	Sr = m.G2
	Ss = m.G2
	St = *(*int32)(unsafe.Add(a, uint32(Ss)))
	*(*int32)(unsafe.Add(a, uint32(Sr))) = St - 4
	Su = m.G2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	Sw = *(*int32)(unsafe.Add(a, uint32(Sv)))
	AW = Sw
	goto r5
r6:
	Sy = m.G0
	q6 = Sy - 16
	m.G0 = q6
	AX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q6)+12)) = AX
	Sz = *(*int32)(unsafe.Add(a, uint32(AX+28)))
	SA = *(*int32)(unsafe.Add(a, uint32(Sz+12)))
	SB = *(*int32)(unsafe.Add(a, uint32(SA+328)))
	q7 = SB
	q8 = q6
	goto r7
r8:
	m.StepsLeft = b - 1
	SD = Fn4368(m, q7, q4, q5, lH)
	a = m.M
	b = m.StepsLeft
	SE = m.G1
	if SE == 1 {
		goto sb
	}
	AZ = SD
	goto r9
sa:
	m.G0 = q8 + 16
	A0 = AZ
	goto aD
iZ:
	A1 = d2 + 20
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+16)))
	if SR&1 == 0 {
		goto sc
	}
	q9 = A1
sd:
	if am == 0 {
		d3 = am
		goto q
	}
	if am&3 != 0 {
		d3 = am
		goto q
	}
	ST = *(*int32)(unsafe.Add(a, uint32(am)))
	if ST&31 != 15 {
		d3 = am
		goto q
	}
	SU = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if SU != 3 {
		d3 = am
		goto q
	}
	SV = *(*int32)(unsafe.Add(a, uint32(am+12)))
	d3 = SV
q:
	*(*int32)(unsafe.Add(a, uint32(q9)+8)) = d3
	lI = lG&-142 | 1
	lJ = base.B2i32(d3 == 0)
	hr = d3
	d4 = q9
	goto i0
sc:
	SS = *(*int32)(unsafe.Add(a, uint32(A1)))
	q9 = SS
	goto sd
i1:
	if lJ != 0 {
		rc = lJ
		goto Z
	}
	ra = hr & 3
	if ra != 0 {
		rc = ra
		goto Z
	}
	rb = ra
	goto i2
i3:
	m.StepsLeft = b - 1
	Fn4361(m, d2, hr)
	a = m.M
	b = m.StepsLeft
	SY = m.G1
	if SY == 1 {
		e = lI
		f = d2
		g = rb
		h = hr
		i = d4
		j = c
		k = at
		l = ak
		n = di
		o = ba
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = i3
		s = 90
		goto a
	}
	goto i4
i5:
	*(*int64)(unsafe.Add(a, uint32(d4)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(d4)+12)) = i3
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(d4))) = lI
	dm = d2
	dn = c
	goto b
i6:
	if bN == 0 {
		goto aE
	}
	if bN&3 != 0 {
		goto aE
	}
	hs = bN + 4
r:
	lK = *(*int32)(unsafe.Add(a, uint32(hs)))
	if lK == 0 {
		goto se
	}
	S1 = int32(*(*uint16)(unsafe.Add(a, uint32(lK))))
	if S1&8220 != 0 {
		goto sf
	}
	A4 = lK
sg:
	A5 = A4
sh:
	A6 = 0
	A7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	lL = A7
	ht = base.B2i32(A7&128 == A6)
	lM = A6
	fg = A5
	goto i7
aE:
	switch bN {
	case 0:
		hs = 18728596
		goto r
	default:
	case 2:
		goto si
	case 6:
		goto sj
	}
	if bN&1 != 0 {
		goto sk
	}
	A2 = 18730076
sl:
	hs = A2
	goto r
sj:
	hs = 18728592
	goto r
si:
	hs = 18728588
	goto r
sk:
	A2 = 18728524
	goto sl
se:
	A5 = 0
	goto sh
sf:
	A3 = lK
sm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rd = *(*int32)(unsafe.Add(a, uint32(A3+20)))
	S2 = int32(*(*uint16)(unsafe.Add(a, uint32(rd))))
	if S2&8220 != 0 {
		A3 = rd
		goto sm
	}
	A4 = rd
	goto sg
i8:
	A8 = S3
	goto i9
ja:
	m.StepsLeft = b - 1
	Fn365(m, aH)
	a = m.M
	b = m.StepsLeft
	S5 = m.G1
	if S5 == 1 {
		e = lL
		f = b4
		g = ht
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = lM
		o = fg
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = c1
		s = 91
		goto a
	}
	goto jb
jc:
	A9 = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	lN = *(*int32)(unsafe.Add(a, uint32(aH)))
	Ba = base.B2i32(lN&128 == 0)
	if lN&128 == 0 {
		lO = lN
		lP = Ba
		hu = A9
		goto aa
	}
	re = lN
	rf = Ba
	rg = A9
	goto jd
je:
	m.StepsLeft = b - 1
	Fn365(m, aH)
	a = m.M
	b = m.StepsLeft
	S8 = m.G1
	if S8 == 1 {
		e = re
		f = b4
		g = rf
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = rg
		o = fg
		p = ck
		q = aF
		r = aG
		t = aX
		u = E
		v = F
		w = G
		x = H
		y = c1
		s = 92
		goto a
	}
	goto jf
jg:
	Ta = *(*int32)(unsafe.Add(a, uint32(aH)))
	Bb = Ta
	goto jh
ji:
	EG = *(*float32)(unsafe.Add(a, uint32(aH)+12))
	lQ = lO&-16 | 3
	m9 = base.F64_promote_f32(EG)
	ty = EG
	goto jj
jk:
	fh = 0
	m.StepsLeft = b - 1
	Td = Fn368(m, fg, b5, at, ak, b4, hu, m9, fh, fh, fh, fh, fh, fh, lQ)
	a = m.M
	b = m.StepsLeft
	Te = m.G1
	if Te == 1 {
		e = lQ
		f = b4
		g = lP
		h = b5
		i = aH
		j = c
		k = at
		l = ak
		n = hu
		o = fg
		p = ck
		q = aF
		r = aG
		t = m9
		u = E
		v = F
		w = G
		x = H
		y = ty
		s = 93
		goto a
	}
	rh = Td
	goto jl
jm:
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	Bd = base.B2i32(Bc&128 == 0)
	if Bc&128 == 0 {
		W = hv
		bb = hw
		fi = Bd
		T = 1
		A = d7
		dj = hx
		fj = hy
		fk = hz
		cP = hA
		cl = hB
		cm = hC
		cQ = hD
		ct = iN
		cu = iO
		bY = iP
		ae = iQ
		af = iR
		Z = i4
		goto e
	}
	Th = *(*int32)(unsafe.Add(a, uint32(d7)+32))
	Be = Bd
	Bf = Th
	goto jn
jo:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	Bg = cR & 128
	if dj == 0 {
		goto sn
	}
	Bm = 0
	if Bg == Bm {
		hG = cR
		fl = Bm
		hH = cl
		hI = cm
		goto aF
	}
	if cR&2 != 0 {
		goto so
	}
	Bn = cR | 2
	*(*int32)(unsafe.Add(a, uint32(A))) = Bn
	rl = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bo = 63
	Tm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hF = rl&Bo - Tm + int32(uint32(rl)>>12)&31*3600 + int32(uint32(rl)>>6)&Bo*60
	Bp = 86400
	Bq = hF + Bp
	if 86399 < uint32(hF) {
		goto sp
	}
	rm = hF
sq:
	if hF < 0 {
		goto sr
	}
	rn = rm
ss:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = rn
	hG = Bn
	fl = rn
	hH = rm
	hI = Bq
aF:
	hJ = dj + fl
	if hJ < 0 {
		goto st
	}
	if uint32(hJ) < 86400 {
		fm = hJ
		d8 = hG
		fn = fl
		fo = hH
		fp = hI
		et = bY
		goto i
	}
	fm = hJ - 86400
	d8 = hG
	fn = fl
	fo = hH
	fp = hI
	et = base.F64_add(bY, float64(1))
i:
	hK = base.F64_ne(et, float64(0))
	an = fm
	fq = d8
	aA = d8 & 128
	hL = fn
	fr = fo
	hM = fp
	ar = et
	goto jp
sn:
	Bh = 0
	if Bg == Bh {
		fm = Bh
		d8 = cR
		fn = cP
		fo = cl
		fp = cm
		et = bY
		goto i
	}
	if cR&2 != 0 {
		goto su
	}
	Bi = cR | 2
	*(*int32)(unsafe.Add(a, uint32(A))) = Bi
	ri = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bj = 63
	Tk = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hE = ri&Bj - Tk + int32(uint32(ri)>>12)&31*3600 + int32(uint32(ri)>>6)&Bj*60
	Bk = 86400
	Bl = hE + Bk
	if 86399 < uint32(hE) {
		goto sv
	}
	rj = hE
sw:
	if hE < 0 {
		goto sx
	}
	rk = rj
sy:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = rk
	fm = rk
	d8 = Bi
	fn = cP
	fo = rj
	fp = Bl
	et = bY
	goto i
su:
	Tj = *(*int32)(unsafe.Add(a, uint32(A)+24))
	fm = Tj
	d8 = cR
	fn = cP
	fo = cl
	fp = cm
	et = bY
	goto i
sv:
	rj = hE - Bk
	goto sw
sx:
	rk = Bl
	goto sy
so:
	Tl = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hG = cR
	fl = Tl
	hH = cl
	hI = cm
	goto aF
sp:
	rm = hF - Bp
	goto sq
sr:
	rn = Bq
	goto ss
st:
	fm = hJ + 86400
	d8 = hG
	fn = fl
	fo = hH
	fp = hI
	et = base.F64_add(bY, float64(-1))
	goto i
jq:
	Br = Tn
	goto jr
js:
	To = m.G1
	if To == 0 {
		goto sz
	}
	rp = hK
	lT = fq
	bO = hL
	d9 = hM
	fs = cQ
sA:
	Tq = m.G1
	if base.B2i32(Tq == 0)|base.B2i32(d == 94) != 0 {
		goto sB
	}
	iS = ct
sC:
	Ts = m.G1
	if Ts == 0 {
		goto sD
	}
	ru = rp
	rv = lT
	rw = bO
	rx = d9
	ry = fs
	tm = iS
sE:
	TC = m.G1
	if base.B2i32(TC == 0)|base.B2i32(d == 95) != 0 {
		goto sF
	}
sG:
	rz = ru
	lU = rv
	lV = rw
	lW = fr
	lX = rx
	lY = ry
	na = tm
aG:
	TE = m.G1
	if TE == 0 {
		goto sH
	}
	rA = rz
	hN = lU
	lZ = lV
	hO = lW
	l2 = lX
	l3 = lY
	iT = na
	goto jt
sz:
	if aA != 0 {
		ru = hK
		rv = fq
		rw = hL
		rx = hM
		ry = cQ
		tm = ct
		goto sE
	}
	Bs = fq & 1
	if Bs != 0 {
		rz = Bs
		lU = fq
		lV = hL
		lW = fr
		lX = hM
		lY = cQ
		na = ct
		goto aG
	}
	ro = *(*int32)(unsafe.Add(a, uint32(A)+20))
	Bt = int32(uint32(ro) >> 17)
	Tp = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rp = Bt
	lT = ro
	bO = int32(uint32(ro)>>22) & 15
	d9 = Bt & 31
	fs = Tp
	goto sA
sB:
	m.StepsLeft = b - 1
	ZX = Fn360(m, A)
	a = m.M
	b = m.StepsLeft
	Tr = m.G1
	if Tr == 1 {
		e = W
		f = bb
		g = rp
		h = T
		i = A
		j = c
		k = an
		l = lT
		n = aA
		o = bO
		p = fr
		q = d9
		r = fs
		t = ct
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 94
		goto a
	}
	iS = ZX
	goto sC
sD:
	rq = c + 700
	Bu = c + 696
	Tt = base.B2i32(bO < 3)
	cn = fs - Tt
	if base.F64_eq(iS, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto sI
	}
	if bO < 3 {
		goto sJ
	}
	rs = bO
sK:
	Tx = base.I32_div_s(rs*979-2919, int32(32))
	BA = cn * 1461
	BB = 2
	if cn < 0 {
		goto sL
	}
	BC = int32(uint32(BA) >> (uint(BB) % 32))
sM:
	if cn < 0 {
		goto sN
	}
	Tz = base.I32_div_u_s(cn, int32(100))
	rt = Tz
sO:
	BE = d9 + Tx + BC - rt + rt>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(BE), iS) != 0 {
		goto sP
	}
	BH = BE
	BI = 1
sQ:
	*(*int32)(unsafe.Add(a, uint32(Bu))) = BI
	*(*int32)(unsafe.Add(a, uint32(rq))) = BH
sR:
	TA = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = TA
	TB = *(*int32)(unsafe.Add(a, uint32(A)))
	BJ = TB | 1
	*(*int32)(unsafe.Add(a, uint32(A))) = BJ
	rz = BJ
	lU = lT
	lV = bO
	lW = rq
	lX = d9
	lY = fs
	na = iS
	goto aG
sI:
	if bO < 3 {
		goto sS
	}
	Bv = bO
sT:
	Tu = base.I32_div_s(Bv*979-2919, int32(32))
	Bw = cn * 1461
	Bx = 2
	if cn < 0 {
		goto sU
	}
	By = int32(uint32(Bw) >> (uint(Bx) % 32))
sV:
	if cn < 0 {
		goto sW
	}
	Tw = base.I32_div_u_s(cn, int32(100))
	rr = Tw
sX:
	*(*int32)(unsafe.Add(a, uint32(rq))) = d9 + Tu + By - rr + rr>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(Bu))) = 1
	goto sR
sS:
	Bv = bO + 12
	goto sT
sU:
	By = Bw >> (uint(Bx) % 32)
	goto sV
sW:
	Bz = -1
	Tv = base.I32_div_u_s(cn^Bz, int32(100))
	rr = Tv ^ Bz
	goto sX
sJ:
	rs = bO + 12
	goto sK
sL:
	BC = BA >> (uint(BB) % 32)
	goto sM
sN:
	BD = -1
	Ty = base.I32_div_u_s(cn^BD, int32(100))
	rt = Ty ^ BD
	goto sO
sP:
	BF = 0
	if bO < 3 {
		goto sY
	}
	BG = BF
sZ:
	BH = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(fs+BG+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(rs+1), float64(30.6001)))), base.F64_convert_i32_s(d9)), float64(-1524)))
	BI = BF
	goto sQ
sY:
	BG = -1
	goto sZ
sF:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	TD = m.G1
	if TD == 1 {
		e = W
		f = bb
		g = ru
		h = T
		i = A
		j = c
		k = an
		l = rv
		n = aA
		o = rw
		p = fr
		q = rx
		r = ry
		t = tm
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 95
		goto a
	}
	goto sG
sH:
	BK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aB = bb
	rN = BK
	rO = lU
	b6 = lV
	eb = lW
	bc = lX
	bd = lY
	aY = na
	aZ = base.F64_convert_i32_s(BK)
	goto ac
ju:
	if aA != 0 {
		rH = rA
		rI = hN
		rJ = lZ
		rK = l2
		rL = l3
		tn = iT
		goto jz
	}
	BL = hN & 1
	if BL != 0 {
		rM = BL
		fu = hN
		fv = lZ
		fw = hO
		fx = l2
		fy = l3
		to = iT
		goto ab
	}
	rB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	BM = int32(uint32(rB) >> 17)
	TG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rC = BM
	l4 = rB
	bP = int32(uint32(rB)>>22) & 15
	ea = BM & 31
	ft = TG
	goto jv
jw:
	m.StepsLeft = b - 1
	ZY = Fn360(m, A)
	a = m.M
	b = m.StepsLeft
	TI = m.G1
	if TI == 1 {
		e = W
		f = bb
		g = rC
		h = T
		i = A
		j = c
		k = an
		l = l4
		n = aA
		o = bP
		p = hO
		q = ea
		r = ft
		t = iT
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 96
		goto a
	}
	iU = ZY
	goto jx
jy:
	rD = c + 700
	BN = c + 696
	TK = base.B2i32(bP < 3)
	co = ft - TK
	if base.F64_eq(iU, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto s0
	}
	if bP < 3 {
		goto s1
	}
	rF = bP
s2:
	TO = base.I32_div_s(rF*979-2919, int32(32))
	BT = co * 1461
	BU = 2
	if co < 0 {
		goto s3
	}
	BV = int32(uint32(BT) >> (uint(BU) % 32))
s4:
	if co < 0 {
		goto s5
	}
	TQ = base.I32_div_u_s(co, int32(100))
	rG = TQ
s6:
	BX = ea + TO + BV - rG + rG>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(BX), iU) != 0 {
		goto s7
	}
	B0 = BX
	B1 = 1
s8:
	*(*int32)(unsafe.Add(a, uint32(BN))) = B1
	*(*int32)(unsafe.Add(a, uint32(rD))) = B0
s9:
	TR = *(*int32)(unsafe.Add(a, uint32(c)+700))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = TR
	TS = *(*int32)(unsafe.Add(a, uint32(A)))
	B2 = TS | 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B2
	rM = B2
	fu = l4
	fv = bP
	fw = rD
	fx = ea
	fy = ft
	to = iU
	goto ab
s0:
	if bP < 3 {
		goto ta
	}
	BO = bP
tb:
	TL = base.I32_div_s(BO*979-2919, int32(32))
	BP = co * 1461
	BQ = 2
	if co < 0 {
		goto tc
	}
	BR = int32(uint32(BP) >> (uint(BQ) % 32))
td:
	if co < 0 {
		goto te
	}
	TN = base.I32_div_u_s(co, int32(100))
	rE = TN
tf:
	*(*int32)(unsafe.Add(a, uint32(rD))) = ea + TL + BR - rE + rE>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(BN))) = 1
	goto s9
ta:
	BO = bP + 12
	goto tb
tc:
	BR = BP >> (uint(BQ) % 32)
	goto td
te:
	BS = -1
	TM = base.I32_div_u_s(co^BS, int32(100))
	rE = TM ^ BS
	goto tf
s1:
	rF = bP + 12
	goto s2
s3:
	BV = BT >> (uint(BU) % 32)
	goto s4
s5:
	BW = -1
	TP = base.I32_div_u_s(co^BW, int32(100))
	rG = TP ^ BW
	goto s6
s7:
	BY = 0
	if bP < 3 {
		goto tg
	}
	BZ = BY
th:
	B0 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(ft+BZ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(rF+1), float64(30.6001)))), base.F64_convert_i32_s(ea)), float64(-1524)))
	B1 = BY
	goto s8
tg:
	BZ = -1
	goto th
jA:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	TU = m.G1
	if TU == 1 {
		e = W
		f = bb
		g = rH
		h = T
		i = A
		j = c
		k = an
		l = rI
		n = aA
		o = rJ
		p = hO
		q = rK
		r = rL
		t = tn
		u = cu
		v = ar
		w = ae
		x = af
		y = Z
		s = 97
		goto a
	}
	goto jB
jC:
	TW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Ez = base.F64_convert_i32_s(TW)
	EA = base.F64_add(ar, Ez)
	l5 = base.B2i32(base.F64_lt(EA, float64(0)) == 0)
	iV = Ez
	nb = EA
	goto jD
jE:
	if l5 != 0 {
		hP = bb
		B5 = l5
		fP = nb
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 3
	l6 = c + 560
	tp = base.F64_add(nb, float64(2.13447717e+08))
	goto jF
jG:
	B3 = 1
	m.StepsLeft = b - 1
	TZ = Fn8516(m, bb, 45, B3, l6)
	a = m.M
	b = m.StepsLeft
	T0 = m.G1
	if T0 == B3 {
		e = W
		f = bb
		g = l6
		h = T
		i = A
		j = c
		k = an
		l = fu
		n = aA
		o = fv
		p = fw
		q = fx
		r = fy
		t = iV
		u = tp
		v = ar
		w = ae
		x = af
		y = Z
		s = 98
		goto a
	}
	B4 = TZ
	goto jH
jJ:
	T2 = base.B2i32(base.F64_ge(fP, float64(2.13447717e+08)) == 0)
	if base.F64_ge(fP, float64(2.13447717e+08)) == 0 {
		aB = hP
		rN = T2
		rO = fu
		b6 = fv
		eb = fw
		bc = fx
		bd = fy
		aY = iV
		aZ = fP
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 3
	l7 = c + 544
	tq = base.F64_add(fP, float64(-2.13447717e+08))
	goto jK
jL:
	B6 = 1
	m.StepsLeft = b - 1
	T4 = Fn8516(m, hP, 43, B6, l7)
	a = m.M
	b = m.StepsLeft
	T5 = m.G1
	if T5 == B6 {
		e = W
		f = hP
		g = l7
		h = T
		i = A
		j = c
		k = an
		l = fu
		n = aA
		o = fv
		p = fw
		q = fx
		r = fy
		t = iV
		u = tq
		v = ar
		w = ae
		x = af
		y = Z
		s = 99
		goto a
	}
	B7 = T4
	goto jM
jN:
	rP = rN
	goto jO
jP:
	if rP != 0 {
		goto aH
	}
	if aB&3 != 0 {
		goto aH
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	ec = T8 & 31
ti:
	rR = ec - 10
	switch rR {
	case 0:
		ma = rR
		hR = ec
		ed = eb
		goto G
	default:
		Cb = ec
	case 5:
		goto tj
	case 11:
		Ce = rR
		rS = ec
		rT = eb
		goto jU
	}
tk:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 1
	T9 = *(*int32)(unsafe.Add(a, _consts[4]))
	l8 = c + 528
	hQ = Cb
	fz = T9
	goto jQ
tj:
	B9 = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	Ca = base.B2i32(B9 == 1)
	if B9 == 1 {
		mg = aB
		hU = Ca
		hV = ec
		hW = eb
		goto H
	}
	ma = Ca
	hR = ec
	ed = eb
	goto G
aH:
	rQ = base.I32_rotl(aB, int32(31))
	if int32(1)<<(uint(rQ)%32)&43 != 0 {
		goto tl
	}
	B8 = 0
tm:
	if B8 != 0 {
		Cb = rQ
		goto tk
	}
	ec = aB&1 | 20
	goto ti
tl:
	B8 = base.B2i32(uint32(rQ) <= 5)
	goto tm
jR:
	Cc = 1
	m.StepsLeft = b - 1
	Ub = Fn8516(m, aB, fz, Cc, l8)
	a = m.M
	b = m.StepsLeft
	Uc = m.G1
	if Uc == Cc {
		e = W
		f = aB
		g = l8
		h = T
		i = A
		j = c
		k = an
		l = hQ
		n = aA
		o = b6
		p = fz
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 100
		goto a
	}
	l9 = Ub
	goto jS
jT:
	Cd = base.B2i32(l9 == 0)
	if l9 == 0 {
		ma = Cd
		hR = hQ
		ed = fz
		goto G
	}
	mg = aB
	hU = Cd
	hV = hQ
	hW = fz
	goto H
jV:
	Cf = base.B2i32(uint32(aB) < 2)
	if uint32(aB) < 2 {
		mg = aB
		hU = Cf
		hV = rS
		hW = rT
		goto H
	}
	Cg = Cf
	goto jW
jX:
	Ug = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	fA = base.B2i32(Ug&128 == 0)
	goto jY
jZ:
	Ch = Uh
	goto j0
j1:
	Ui = m.G1
	if base.B2i32(Ui == 0)|base.B2i32(d == 101) != 0 {
		goto tn
	}
to:
	goto j2
tn:
	mb = 0
	Uj = m.G1
	if Uj == 2 {
		goto tp
	}
	aT = A
	Ci = mb
	Cj = mb
	tr = float64(0)
tq:
	Ur = m.G1
	if Ur == 2 {
		goto tr
	}
	Ck = mb
ts:
	Uy = m.G1
	if Uy == 0 {
		goto tt
	}
	md = Ci
	Cn = mb
	cS = Cj
tu:
	UA = m.G1
	if UA == 0 {
		goto tv
	}
	rW = md
tw:
	UE = m.G1
	Cw = 0
	if base.B2i32(UE == Cw)|base.B2i32(Ck == Cw) != 0 {
		goto tx
	}
	EB = tr
ty:
	UG = m.G1
	if UG == 0 {
		goto tz
	}
aI:
	UM = m.G1
	if UM == 0 {
		goto tA
	}
aJ:
	UW = m.G1
	if UW == 1 {
		e = W
		f = aB
		g = fA
		h = T
		i = A
		j = c
		k = an
		l = hR
		n = aA
		o = b6
		p = ed
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 101
		goto a
	}
	goto to
tp:
	Uk = m.G2
	Ul = m.G2
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)))
	*(*int32)(unsafe.Add(a, uint32(Uk))) = Um - 20
	Un = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(Un)))
	Uo = *(*int32)(unsafe.Add(a, uint32(mc)))
	Up = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	Uq = *(*int32)(unsafe.Add(a, uint32(mc)+8))
	ZZ = *(*float64)(unsafe.Add(a, uint32(mc)+12))
	aT = Uo
	Ci = Up
	Cj = Uq
	tr = ZZ
	goto tq
tB:
	UN = m.G2
	UO = *(*int32)(unsafe.Add(a, uint32(UN)))
	*(*int32)(unsafe.Add(a, uint32(UO))) = 0
	UP = m.G2
	UQ = m.G2
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)))
	*(*int32)(unsafe.Add(a, uint32(UP))) = UR + 4
	US = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(US)))
	*(*int32)(unsafe.Add(a, uint32(me))) = aT
	*(*int32)(unsafe.Add(a, uint32(me)+4)) = rW
	*(*int32)(unsafe.Add(a, uint32(me)+8)) = cS
	*(*float64)(unsafe.Add(a, uint32(me)+12)) = tr
	UT = m.G2
	UU = m.G2
	UV = *(*int32)(unsafe.Add(a, uint32(UU)))
	*(*int32)(unsafe.Add(a, uint32(UT))) = UV + 20
	goto aJ
tr:
	Us = m.G2
	Ut = m.G2
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Us))) = Uu - 4
	Uv = m.G2
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)))
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	Ck = Ux
	goto ts
tt:
	Uz = m.G0
	Cl = Uz - 16
	m.G0 = Cl
	Cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	md = Cm
	Cn = Cm & 4
	cS = Cl
	goto tu
tv:
	if Cn != 0 {
		goto aI
	}
	if md&2 != 0 {
		goto tC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = md | 2
	rU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Co = 63
	Cp = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	hS = rU&Co - Cp + int32(uint32(rU)>>12)&31*3600 + int32(uint32(rU)>>6)&Co*60
	Cq = 86400
	if 86399 < uint32(hS) {
		goto tD
	}
	Cr = hS
tE:
	if hS < 0 {
		goto tF
	}
	rV = Cr
tG:
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = rV
	Cs = rV
	Ct = Cp
tH:
	UD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	Cu = Cs + Ct
	if Cu < 0 {
		goto tI
	}
	Cv = base.B2i32(86399 < uint32(Cu))
tJ:
	rW = UD + Cv
	goto tw
tC:
	UB = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	UC = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	Cs = UC
	Ct = UB
	goto tH
tD:
	Cr = hS - Cq
	goto tE
tF:
	rV = hS + Cq
	goto tG
tI:
	Cv = -1
	goto tJ
tx:
	m.StepsLeft = b - 1
	Z0 = Fn360(m, aT)
	a = m.M
	b = m.StepsLeft
	UF = m.G1
	if UF == 1 {
		goto tB
	}
	EB = Z0
	goto ty
tz:
	Cx = 4
	m.StepsLeft = b - 1
	Fn361(m, rW, EB, cS+12, cS+8, cS+Cx)
	a = m.M
	b = m.StepsLeft
	UH = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = UH
	UI = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = UI | Cx
	UJ = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	UK = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	UL = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = UJ&131071 | UK<<22 | UL<<17
	goto aI
tA:
	m.G0 = cS + 16
	goto aJ
j3:
	UY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = aB
	hT = c + 512
	mf = UY
	goto j4
j5:
	Cy = 1
	m.StepsLeft = b - 1
	U0 = Fn8516(m, mf, 43, Cy, hT)
	a = m.M
	b = m.StepsLeft
	U1 = m.G1
	if U1 == Cy {
		e = W
		f = hT
		g = fA
		h = T
		i = A
		j = c
		k = an
		l = mf
		n = aA
		o = b6
		p = ed
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 102
		goto a
	}
	rX = U0
	goto j6
j8:
	U4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	mh = base.B2i32(U4&128 == 0)
	goto j9
ka:
	Cz = U5
	goto kb
kc:
	U6 = m.G1
	if base.B2i32(U6 == 0)|base.B2i32(d == 103) != 0 {
		goto tK
	}
tL:
	goto kd
tK:
	mi = 0
	U7 = m.G1
	if U7 == 2 {
		goto tM
	}
	aU = A
	CA = mi
	CB = mi
	ts = float64(0)
tN:
	Vf = m.G1
	if Vf == 2 {
		goto tO
	}
	CC = mi
tP:
	Vm = m.G1
	if Vm == 0 {
		goto tQ
	}
	mk = CA
	CF = mi
	cT = CB
tR:
	Vo = m.G1
	if Vo == 0 {
		goto tS
	}
	r0 = mk
tT:
	Vs = m.G1
	CO = 0
	if base.B2i32(Vs == CO)|base.B2i32(CC == CO) != 0 {
		goto tU
	}
	EC = ts
tV:
	Vu = m.G1
	if Vu == 0 {
		goto tW
	}
aK:
	VA = m.G1
	if VA == 0 {
		goto tX
	}
aL:
	VK = m.G1
	if VK == 1 {
		e = W
		f = mh
		g = hU
		h = T
		i = A
		j = c
		k = an
		l = hV
		n = aA
		o = b6
		p = hW
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 103
		goto a
	}
	goto tL
tM:
	U8 = m.G2
	U9 = m.G2
	Va = *(*int32)(unsafe.Add(a, uint32(U9)))
	*(*int32)(unsafe.Add(a, uint32(U8))) = Va - 20
	Vb = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(Vb)))
	Vc = *(*int32)(unsafe.Add(a, uint32(mj)))
	Vd = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	Ve = *(*int32)(unsafe.Add(a, uint32(mj)+8))
	Z1 = *(*float64)(unsafe.Add(a, uint32(mj)+12))
	aU = Vc
	CA = Vd
	CB = Ve
	ts = Z1
	goto tN
tY:
	VB = m.G2
	VC = *(*int32)(unsafe.Add(a, uint32(VB)))
	*(*int32)(unsafe.Add(a, uint32(VC))) = 0
	VD = m.G2
	VE = m.G2
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	*(*int32)(unsafe.Add(a, uint32(VD))) = VF + 4
	VG = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(VG)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = aU
	*(*int32)(unsafe.Add(a, uint32(ml)+4)) = r0
	*(*int32)(unsafe.Add(a, uint32(ml)+8)) = cT
	*(*float64)(unsafe.Add(a, uint32(ml)+12)) = ts
	VH = m.G2
	VI = m.G2
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	*(*int32)(unsafe.Add(a, uint32(VH))) = VJ + 20
	goto aL
tO:
	Vg = m.G2
	Vh = m.G2
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
	*(*int32)(unsafe.Add(a, uint32(Vg))) = Vi - 4
	Vj = m.G2
	Vk = *(*int32)(unsafe.Add(a, uint32(Vj)))
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)))
	CC = Vl
	goto tP
tQ:
	Vn = m.G0
	CD = Vn - 16
	m.G0 = CD
	CE = *(*int32)(unsafe.Add(a, uint32(aU)))
	mk = CE
	CF = CE & 4
	cT = CD
	goto tR
tS:
	if CF != 0 {
		goto aK
	}
	if mk&2 != 0 {
		goto tZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = mk | 2
	rY = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	CG = 63
	CH = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	hX = rY&CG - CH + int32(uint32(rY)>>12)&31*3600 + int32(uint32(rY)>>6)&CG*60
	CI = 86400
	if 86399 < uint32(hX) {
		goto t0
	}
	CJ = hX
t1:
	if hX < 0 {
		goto t2
	}
	rZ = CJ
t3:
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = rZ
	CK = rZ
	CL = CH
t4:
	Vr = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	CM = CK + CL
	if CM < 0 {
		goto t5
	}
	CN = base.B2i32(86399 < uint32(CM))
t6:
	r0 = Vr + CN
	goto tT
tZ:
	Vp = *(*int32)(unsafe.Add(a, uint32(aU)+28))
	Vq = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	CK = Vq
	CL = Vp
	goto t4
t0:
	CJ = hX - CI
	goto t1
t2:
	rZ = hX + CI
	goto t3
t5:
	CN = -1
	goto t6
tU:
	m.StepsLeft = b - 1
	Z2 = Fn360(m, aU)
	a = m.M
	b = m.StepsLeft
	Vt = m.G1
	if Vt == 1 {
		goto tY
	}
	EC = Z2
	goto tV
tW:
	CP = 4
	m.StepsLeft = b - 1
	Fn361(m, r0, EC, cT+12, cT+8, cT+CP)
	a = m.M
	b = m.StepsLeft
	Vv = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = Vv
	Vw = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Vw | CP
	Vx = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	Vy = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	Vz = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = Vx&131071 | Vy<<22 | Vz<<17
	goto aK
tX:
	m.G0 = cT + 16
	goto aL
ke:
	VM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	CQ = VM
	goto kf
kg:
	if an != 0 {
		bR = W
		eg = r1
		eh = mm
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	r2 = base.B2i32(T == 0)
	goto kh
ki:
	if r2 != 0 {
		goto aM
	}
	if T&3 != 0 {
		goto aM
	}
	VP = *(*int32)(unsafe.Add(a, uint32(T)))
	hY = mm
	CV = VP & 31
t7:
	r3 = CV - 10
	switch r3 {
	case 0:
		bR = W
		eg = r3
		eh = hY
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	default:
	case 5:
		goto t8
	case 11:
		C0 = r3
		r4 = hY
		goto kn
	}
t9:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 1
	VQ = *(*int32)(unsafe.Add(a, _consts[4]))
	mn = c + 496
	fB = VQ
	goto kj
t8:
	CW = *(*int32)(unsafe.Add(a, uint32(T+12)))
	CX = base.B2i32(CW == 1)
	if CW == 1 {
		r5 = CX
		hZ = hY
		goto ad
	}
	bR = W
	eg = CX
	eh = hY
	b8 = T
	cZ = aY
	c2 = Z
	goto d
aM:
	CR = base.I32_rotl(T, int32(31))
	CS = base.B2i32(5 < uint32(CR))
	CT = 1
	if CT<<(uint(CR)%32)&43 != 0 {
		goto ua
	}
	CU = CT
ub:
	if CU == 0 {
		goto t9
	}
	hY = CS
	CV = T&1 | 20
	goto t7
ua:
	CU = CS
	goto ub
kk:
	CY = 1
	m.StepsLeft = b - 1
	VS = Fn8516(m, T, fB, CY, mn)
	a = m.M
	b = m.StepsLeft
	VT = m.G1
	if VT == CY {
		e = W
		f = mn
		g = fB
		h = T
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 104
		goto a
	}
	mo = VS
	goto kl
km:
	CZ = base.B2i32(mo == 0)
	if mo == 0 {
		bR = W
		eg = CZ
		eh = fB
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	r5 = CZ
	hZ = fB
	goto ad
ko:
	C1 = base.B2i32(2 <= uint32(T))
	if 2 <= uint32(T) {
		bR = W
		eg = C1
		eh = r4
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	C2 = C1
	goto kp
kq:
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	h0 = base.B2i32(VX&128 == 0)
	goto kr
ks:
	C3 = VY
	goto kt
ku:
	VZ = m.G1
	if base.B2i32(VZ == 0)|base.B2i32(d == 105) != 0 {
		goto uc
	}
ud:
	V1 = m.G1
	if V1 == 0 {
		goto ue
	}
	C4 = h0
uf:
	C5 = C4
	goto kv
uc:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	V0 = m.G1
	if V0 == 1 {
		e = W
		f = h0
		g = hZ
		h = T
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 105
		goto a
	}
	goto ud
ue:
	r6 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if r6 != 0 {
		bR = W
		eg = r6
		eh = hZ
		b8 = T
		cZ = aY
		c2 = Z
		goto d
	}
	C4 = r6
	goto uf
kw:
	if W == 0 {
		goto aN
	}
	if W&3 != 0 {
		goto aN
	}
	h1 = W + 4
s:
	mp = *(*int32)(unsafe.Add(a, uint32(h1)))
	if mp == 0 {
		goto ug
	}
	V3 = int32(*(*uint16)(unsafe.Add(a, uint32(mp))))
	if V3&8220 != 0 {
		goto uh
	}
	C8 = mp
ui:
	C9 = C8
uj:
	Da = *(*int32)(unsafe.Add(a, uint32(A)))
	h2 = base.I32_trunc_sat_f64_s(aZ)
	mq = Da
	h3 = base.B2i32(Da&128 == 0)
	h4 = C9
	goto kx
aN:
	switch W {
	case 0:
		h1 = 18728596
		goto s
	default:
	case 2:
		goto uk
	case 6:
		goto ul
	}
	if W&1 != 0 {
		goto um
	}
	C6 = 18730076
un:
	h1 = C6
	goto s
ul:
	h1 = 18728592
	goto s
uk:
	h1 = 18728588
	goto s
um:
	C6 = 18728524
	goto un
ug:
	C9 = 0
	goto uj
uh:
	C7 = mp
uo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(C7+20)))
	V4 = int32(*(*uint16)(unsafe.Add(a, uint32(r7))))
	if V4&8220 != 0 {
		C7 = r7
		goto uo
	}
	C8 = r7
	goto ui
ky:
	Db = V5
	goto kz
kA:
	V6 = m.G1
	if base.B2i32(V6 == 0)|base.B2i32(d == 106) != 0 {
		goto up
	}
uq:
	V8 = m.G1
	if V8 != 0 {
		goto ur
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(A)))
	Dc = V9
us:
	r8 = Dc
	goto kB
up:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	V7 = m.G1
	if V7 == 1 {
		e = h2
		f = mq
		g = h3
		h = h4
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = aY
		u = aZ
		v = ar
		w = ae
		x = af
		y = Z
		s = 106
		goto a
	}
	goto uq
ur:
	Dc = mq
	goto us
kC:
	EH = *(*float32)(unsafe.Add(a, uint32(A)+12))
	mr = r8&-142 | 1
	nc = base.F64_promote_f32(EH)
	tz = EH
	goto kD
kE:
	Wc = m.G1
	if Wc == 2 {
		goto ut
	}
	r9 = mr
	ms = h4
	bQ = b7
	sa = aw
	sb = aw
	sc = h2
	sd = aw
	se = aw
	sf = aw
	tt = nc
uu:
	Wq = m.G1
	if Wq == 2 {
		goto uv
	}
	sg = aw
uw:
	Wx = m.G1
	Dd = 0
	if base.B2i32(Wx == Dd)|base.B2i32(sg == Dd) != 0 {
		goto ux
	}
	fC = sa
uy:
	W8 = m.G1
	if W8 == 0 {
		goto uz
	}
	ef = ms
	mu = bQ
	so = sb
uA:
	Xe = m.G1
	if Xe == 0 {
		goto uB
	}
uC:
	Xf = m.G1
	if base.B2i32(Xf == 0)|base.B2i32(sg == 1) != 0 {
		goto uD
	}
O:
	Xh = m.G1
	if Xh == 0 {
		goto uE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Xr = m.G1
	if Xr == 1 {
		e = h2
		f = mr
		g = h3
		h = h4
		i = A
		j = c
		k = an
		l = b7
		n = aA
		o = b6
		p = cU
		q = bc
		r = bd
		t = nc
		u = aZ
		v = ar
		w = ae
		x = af
		y = tz
		s = 107
		goto a
	}
	sp = Ds
	goto kF
ut:
	Wd = m.G2
	We = m.G2
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	*(*int32)(unsafe.Add(a, uint32(Wd))) = Wf - 44
	Wg = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(Wg)))
	Wh = *(*int32)(unsafe.Add(a, uint32(cp)))
	Wi = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	Z3 = *(*float64)(unsafe.Add(a, uint32(cp)+12))
	Wj = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	Wk = *(*int32)(unsafe.Add(a, uint32(cp)+24))
	Wl = *(*int32)(unsafe.Add(a, uint32(cp)+28))
	Wm = *(*int32)(unsafe.Add(a, uint32(cp)+36))
	Wn = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	Wo = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	Wp = *(*int32)(unsafe.Add(a, uint32(cp)+32))
	r9 = Wp
	ms = Wh
	bQ = Wo
	sa = Wm
	sb = Wn
	sc = Wi
	sd = Wl
	se = Wk
	sf = Wj
	tt = Z3
	goto uu
aP:
	Xi = m.G2
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)))
	*(*int32)(unsafe.Add(a, uint32(Xj))) = Dr
	Xk = m.G2
	Xl = m.G2
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)))
	*(*int32)(unsafe.Add(a, uint32(Xk))) = Xm + 4
	Xn = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Xn)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = Dn
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = Do
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = sc
	*(*float64)(unsafe.Add(a, uint32(cq)+12)) = tt
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = sf
	*(*int32)(unsafe.Add(a, uint32(cq)+24)) = se
	*(*int32)(unsafe.Add(a, uint32(cq)+28)) = sd
	*(*int32)(unsafe.Add(a, uint32(cq)+32)) = r9
	*(*int32)(unsafe.Add(a, uint32(cq)+36)) = Dp
	*(*int32)(unsafe.Add(a, uint32(cq)+40)) = Dq
	Xo = m.G2
	Xp = m.G2
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)))
	*(*int32)(unsafe.Add(a, uint32(Xo))) = Xq + 44
	Ds = 0
	goto aO
uv:
	Wr = m.G2
	Ws = m.G2
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	*(*int32)(unsafe.Add(a, uint32(Wr))) = Wt - 4
	Wu = m.G2
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)))
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	sg = Ww
	goto uw
ux:
	sh = 0
	Wy = m.G1
	if Wy == 2 {
		goto uF
	}
	si = ms
	sj = 36
	mt = 17197188
	De = sh
	Df = sh
uG:
	WI = m.G1
	if WI == 2 {
		goto uH
	}
	Dg = sh
uI:
	WP = m.G1
	if WP == 0 {
		goto uJ
	}
	sl = De
	sm = Df
uK:
	WU = m.G1
	Di = 0
	if base.B2i32(WU == Di)|base.B2i32(Dg == Di) != 0 {
		goto uL
	}
	Dj = mt
uM:
	WX = m.G1
	if WX == 0 {
		goto uN
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	W7 = m.G1
	if W7 == 1 {
		Dn = ms
		Do = bQ
		Dp = sa
		Dq = sb
		Dr = 0
		goto aP
	}
	fC = Dk
	goto uy
uF:
	Wz = m.G2
	WA = m.G2
	WB = *(*int32)(unsafe.Add(a, uint32(WA)))
	*(*int32)(unsafe.Add(a, uint32(Wz))) = WB - 20
	WC = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(WC)))
	WD = *(*int32)(unsafe.Add(a, uint32(h5)))
	WE = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	WF = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	WG = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	WH = *(*int32)(unsafe.Add(a, uint32(h5)+16))
	si = WD
	sj = WE
	mt = WF
	De = WH
	Df = WG
	goto uG
uO:
	WY = m.G2
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)))
	*(*int32)(unsafe.Add(a, uint32(WZ))) = 0
	W0 = m.G2
	W1 = m.G2
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)))
	*(*int32)(unsafe.Add(a, uint32(W0))) = W2 + 4
	W3 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(W3)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = si
	*(*int32)(unsafe.Add(a, uint32(h6)+4)) = sj
	*(*int32)(unsafe.Add(a, uint32(h6)+8)) = mt
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = sm
	*(*int32)(unsafe.Add(a, uint32(h6)+16)) = sl
	W4 = m.G2
	W5 = m.G2
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)))
	*(*int32)(unsafe.Add(a, uint32(W4))) = W6 + 20
	Dk = 0
	goto aQ
uH:
	WJ = m.G2
	WK = m.G2
	WL = *(*int32)(unsafe.Add(a, uint32(WK)))
	*(*int32)(unsafe.Add(a, uint32(WJ))) = WL - 4
	WM = m.G2
	WN = *(*int32)(unsafe.Add(a, uint32(WM)))
	WO = *(*int32)(unsafe.Add(a, uint32(WN)))
	Dg = WO
	goto uI
uJ:
	WQ = m.G0
	sk = WQ - 16
	m.G0 = sk
	Dh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(sk)+12)) = Dh
	WR = *(*int32)(unsafe.Add(a, uint32(Dh+28)))
	WS = *(*int32)(unsafe.Add(a, uint32(WR+12)))
	WT = *(*int32)(unsafe.Add(a, uint32(WS+328)))
	sl = WT
	sm = sk
	goto uK
uL:
	m.StepsLeft = b - 1
	WV = Fn4368(m, sl, si, sj, mt)
	a = m.M
	b = m.StepsLeft
	WW = m.G1
	if WW == 1 {
		goto uO
	}
	Dj = WV
	goto uM
uN:
	m.G0 = sm + 16
	Dk = Dj
	goto aQ
uz:
	Dl = fC + 20
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+16)))
	if W9&1 == 0 {
		goto uP
	}
	sn = Dl
uQ:
	if bQ == 0 {
		ee = bQ
		goto t
	}
	if bQ&3 != 0 {
		ee = bQ
		goto t
	}
	Xb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if Xb&31 != 15 {
		ee = bQ
		goto t
	}
	Xc = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	if Xc != 3 {
		ee = bQ
		goto t
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	ee = Xd
t:
	*(*int32)(unsafe.Add(a, uint32(sn)+8)) = ee
	ef = sn
	mu = ee
	so = base.B2i32(ee == 0)
	goto uA
uP:
	Xa = *(*int32)(unsafe.Add(a, uint32(Dl)))
	sn = Xa
	goto uQ
uB:
	if so != 0 {
		goto O
	}
	if mu&3 != 0 {
		goto O
	}
	goto uC
uD:
	m.StepsLeft = b - 1
	Fn4361(m, fC, mu)
	a = m.M
	b = m.StepsLeft
	Dm = 1
	Xg = m.G1
	if Xg == Dm {
		Dn = ef
		Do = mu
		Dp = fC
		Dq = so
		Dr = Dm
		goto aP
	}
	goto O
uE:
	*(*int32)(unsafe.Add(a, uint32(ef)+16)) = sf
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = sc
	*(*float32)(unsafe.Add(a, uint32(ef)+12)) = base.F32_demote_f64(tt)
	*(*int32)(unsafe.Add(a, uint32(ef))) = r9 & -129
	*(*int32)(unsafe.Add(a, uint32(ef)+20)) = sd<<17 | se<<22
	Ds = fC
	goto aO
kG:
	if bR == 0 {
		goto aR
	}
	if bR&3 != 0 {
		goto aR
	}
	h7 = bR + 4
u:
	mv = *(*int32)(unsafe.Add(a, uint32(h7)))
	if mv == 0 {
		goto uR
	}
	Xu = int32(*(*uint16)(unsafe.Add(a, uint32(mv))))
	if Xu&8220 != 0 {
		goto uS
	}
	Dv = mv
uT:
	Dw = Dv
uU:
	Dx = *(*int32)(unsafe.Add(a, uint32(A)))
	Dy = 0
	mw = Dy
	mx = Dx
	h8 = base.B2i32(Dx&128 == Dy)
	fD = Dw
	fE = base.I32_trunc_sat_f64_s(aZ)
	goto kH
aR:
	switch bR {
	case 0:
		h7 = 18728596
		goto u
	default:
	case 2:
		goto uV
	case 6:
		goto uW
	}
	if bR&1 != 0 {
		goto uX
	}
	Dt = 18730076
uY:
	h7 = Dt
	goto u
uW:
	h7 = 18728592
	goto u
uV:
	h7 = 18728588
	goto u
uX:
	Dt = 18728524
	goto uY
uR:
	Dw = 0
	goto uU
uS:
	Du = mv
uZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sq = *(*int32)(unsafe.Add(a, uint32(Du+20)))
	Xv = int32(*(*uint16)(unsafe.Add(a, uint32(sq))))
	if Xv&8220 != 0 {
		Du = sq
		goto uZ
	}
	Dv = sq
	goto uT
kI:
	Dz = Xw
	goto kJ
kK:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	Xy = m.G1
	if Xy == 1 {
		e = mw
		f = mx
		g = h8
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = cZ
		u = aZ
		v = ar
		w = ae
		x = af
		y = c2
		s = 108
		goto a
	}
	goto kL
kM:
	DA = *(*int32)(unsafe.Add(a, uint32(A)+28))
	my = *(*int32)(unsafe.Add(a, uint32(A)))
	DB = base.B2i32(my&128 == 0)
	if my&128 == 0 {
		h9 = DA
		mz = my
		mA = DB
		goto ae
	}
	sr = DA
	ss = my
	st = DB
	goto kN
kO:
	m.StepsLeft = b - 1
	Fn365(m, A)
	a = m.M
	b = m.StepsLeft
	XB = m.G1
	if XB == 1 {
		e = sr
		f = ss
		g = st
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = cZ
		u = aZ
		v = ar
		w = ae
		x = af
		y = c2
		s = 109
		goto a
	}
	goto kP
kQ:
	XD = *(*int32)(unsafe.Add(a, uint32(A)))
	DC = XD
	goto kR
kS:
	EI = *(*float32)(unsafe.Add(a, uint32(A)+12))
	mB = mz&-16 | 3
	nd = base.F64_promote_f32(EI)
	tA = EI
	goto kT
kU:
	fF = 0
	m.StepsLeft = b - 1
	XG = Fn368(m, fD, b7, fE, an, b8, h9, nd, fF, fF, fF, fF, fF, fF, mB)
	a = m.M
	b = m.StepsLeft
	XH = m.G1
	if XH == 1 {
		e = h9
		f = mB
		g = mA
		h = b8
		i = A
		j = c
		k = an
		l = b7
		n = fD
		o = fE
		p = cU
		q = bc
		r = bd
		t = nd
		u = aZ
		v = ar
		w = ae
		x = af
		y = tA
		s = 110
		goto a
	}
	su = XG
	goto kV
kW:
	XK = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	mD = base.B2i32(XK&128 == 0)
	goto kX
kY:
	DD = XL
	goto kZ
k0:
	XM = m.G1
	if base.B2i32(XM == 0)|base.B2i32(ie == 111) != 0 {
		goto u0
	}
u1:
	goto k1
u0:
	mE = 0
	XN = m.G1
	if XN == 2 {
		goto u2
	}
	aV = dk
	DE = mE
	DF = mE
	tu = float64(0)
u3:
	XV = m.G1
	if XV == 2 {
		goto u4
	}
	DG = mE
u5:
	X2 = m.G1
	if X2 == 0 {
		goto u6
	}
	mG = DE
	DJ = mE
	cV = DF
u7:
	X4 = m.G1
	if X4 == 0 {
		goto u8
	}
	sx = mG
u9:
	X8 = m.G1
	DS = 0
	if base.B2i32(X8 == DS)|base.B2i32(DG == DS) != 0 {
		goto va
	}
	ED = tu
vb:
	Ya = m.G1
	if Ya == 0 {
		goto vc
	}
aS:
	Yg = m.G1
	if Yg == 0 {
		goto vd
	}
aT:
	Yq = m.G1
	if Yq == 1 {
		e = ia
		f = mD
		g = ib
		h = ic
		i = dk
		j = id
		k = ig
		l = ih
		n = ii
		o = ij
		p = ik
		q = il
		r = im
		t = iW
		u = iX
		v = iY
		w = iZ
		x = i0
		y = i5
		s = 111
		goto a
	}
	goto u1
u2:
	XO = m.G2
	XP = m.G2
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)))
	*(*int32)(unsafe.Add(a, uint32(XO))) = XQ - 20
	XR = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(XR)))
	XS = *(*int32)(unsafe.Add(a, uint32(mF)))
	XT = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	XU = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	Z4 = *(*float64)(unsafe.Add(a, uint32(mF)+12))
	aV = XS
	DE = XT
	DF = XU
	tu = Z4
	goto u3
ve:
	Yh = m.G2
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)))
	*(*int32)(unsafe.Add(a, uint32(Yi))) = 0
	Yj = m.G2
	Yk = m.G2
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)))
	*(*int32)(unsafe.Add(a, uint32(Yj))) = Yl + 4
	Ym = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(Ym)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = aV
	*(*int32)(unsafe.Add(a, uint32(mH)+4)) = sx
	*(*int32)(unsafe.Add(a, uint32(mH)+8)) = cV
	*(*float64)(unsafe.Add(a, uint32(mH)+12)) = tu
	Yn = m.G2
	Yo = m.G2
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)))
	*(*int32)(unsafe.Add(a, uint32(Yn))) = Yp + 20
	goto aT
u4:
	XW = m.G2
	XX = m.G2
	XY = *(*int32)(unsafe.Add(a, uint32(XX)))
	*(*int32)(unsafe.Add(a, uint32(XW))) = XY - 4
	XZ = m.G2
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)))
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)))
	DG = X1
	goto u5
u6:
	X3 = m.G0
	DH = X3 - 16
	m.G0 = DH
	DI = *(*int32)(unsafe.Add(a, uint32(aV)))
	mG = DI
	DJ = DI & 4
	cV = DH
	goto u7
u8:
	if DJ != 0 {
		goto aS
	}
	if mG&2 != 0 {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = mG | 2
	sv = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	DK = 63
	DL = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	in = sv&DK - DL + int32(uint32(sv)>>12)&31*3600 + int32(uint32(sv)>>6)&DK*60
	DM = 86400
	if 86399 < uint32(in) {
		goto vg
	}
	DN = in
vh:
	if in < 0 {
		goto vi
	}
	sw = DN
vj:
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = sw
	DO = sw
	DP = DL
vk:
	X7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	DQ = DO + DP
	if DQ < 0 {
		goto vl
	}
	DR = base.B2i32(86399 < uint32(DQ))
vm:
	sx = X7 + DR
	goto u9
vf:
	X5 = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	X6 = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	DO = X6
	DP = X5
	goto vk
vg:
	DN = in - DM
	goto vh
vi:
	sw = in + DM
	goto vj
vl:
	DR = -1
	goto vm
va:
	m.StepsLeft = b - 1
	Z5 = Fn360(m, aV)
	a = m.M
	b = m.StepsLeft
	X9 = m.G1
	if X9 == 1 {
		goto ve
	}
	ED = Z5
	goto vb
vc:
	DT = 4
	m.StepsLeft = b - 1
	Fn361(m, sx, ED, cV+12, cV+8, cV+DT)
	a = m.M
	b = m.StepsLeft
	Yb = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = Yb
	Yc = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Yc | DT
	Yd = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	Ye = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	Yf = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = Yd&131071 | Ye<<22 | Yf<<17
	goto aS
vd:
	m.G0 = cV + 16
	goto aT
k2:
	Ys = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	DU = Ys
	goto k3
k4:
	Yu = *(*int32)(unsafe.Add(a, uint32(ej)))
	if ei == 0 {
		goto aU
	}
	if ei&3 != 0 {
		goto aU
	}
	io = ei + 4
v:
	mP = *(*int32)(unsafe.Add(a, uint32(io)))
	if mP == 0 {
		goto vn
	}
	Yv = int32(*(*uint16)(unsafe.Add(a, uint32(mP))))
	if Yv&8220 != 0 {
		goto vo
	}
	DY = mP
vp:
	DZ = DY
vq:
	ip = DZ
	iq = Yu & 128
	goto k5
aU:
	switch ei {
	case 0:
		io = 18728596
		goto v
	default:
	case 2:
		goto vr
	case 6:
		goto vs
	}
	if ei&1 != 0 {
		goto vt
	}
	DW = 18730076
vu:
	io = DW
	goto v
vs:
	io = 18728592
	goto v
vr:
	io = 18728588
	goto v
vt:
	DW = 18728524
	goto vu
vn:
	DZ = 0
	goto vq
vo:
	DX = mP
vv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(DX+20)))
	Yw = int32(*(*uint16)(unsafe.Add(a, uint32(sz))))
	if Yw&8220 != 0 {
		DX = sz
		goto vv
	}
	DY = sz
	goto vp
k6:
	if iq != 0 {
		sK = ip
		D8 = iq
		D9 = mI
		sL = bk
		dl = ej
		Ea = sy
		EJ = tB
		goto lh
	}
	Z9 = *(*float32)(unsafe.Add(a, uint32(ej)+12))
	Yy = *(*int32)(unsafe.Add(a, uint32(ej)))
	ir = Yy
	i6 = Z9
	goto k7
k8:
	sA = 0
	YA = m.G1
	if YA == 2 {
		goto vw
	}
	sB = ip
	sC = 36
	mQ = 17197188
	D0 = sA
	D1 = sA
vx:
	YK = m.G1
	if YK == 2 {
		goto vy
	}
	D2 = sA
vz:
	YR = m.G1
	if YR == 0 {
		goto vA
	}
	sE = D0
	sF = D1
vB:
	YW = m.G1
	D4 = 0
	if base.B2i32(YW == D4)|base.B2i32(D2 == D4) != 0 {
		goto vC
	}
	D5 = mQ
vD:
	YZ = m.G1
	if YZ == 0 {
		goto vE
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Y9 = m.G1
	if Y9 == 1 {
		e = ip
		f = iq
		g = mI
		h = bk
		i = ej
		j = fG
		k = fH
		l = ir
		n = mK
		o = mL
		p = mM
		q = mN
		r = mO
		t = ne
		u = nf
		v = ng
		w = nh
		x = ni
		y = i6
		s = 112
		goto a
	}
	ek = D6
	goto k9
vw:
	YB = m.G2
	YC = m.G2
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	*(*int32)(unsafe.Add(a, uint32(YB))) = YD - 20
	YE = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(YE)))
	YF = *(*int32)(unsafe.Add(a, uint32(is)))
	YG = *(*int32)(unsafe.Add(a, uint32(is)+4))
	YH = *(*int32)(unsafe.Add(a, uint32(is)+8))
	YI = *(*int32)(unsafe.Add(a, uint32(is)+12))
	YJ = *(*int32)(unsafe.Add(a, uint32(is)+16))
	sB = YF
	sC = YG
	mQ = YH
	D0 = YJ
	D1 = YI
	goto vx
vF:
	Y0 = m.G2
	Y1 = *(*int32)(unsafe.Add(a, uint32(Y0)))
	*(*int32)(unsafe.Add(a, uint32(Y1))) = 0
	Y2 = m.G2
	Y3 = m.G2
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)))
	*(*int32)(unsafe.Add(a, uint32(Y2))) = Y4 + 4
	Y5 = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(Y5)))
	*(*int32)(unsafe.Add(a, uint32(it))) = sB
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = sC
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = mQ
	*(*int32)(unsafe.Add(a, uint32(it)+12)) = sF
	*(*int32)(unsafe.Add(a, uint32(it)+16)) = sE
	Y6 = m.G2
	Y7 = m.G2
	Y8 = *(*int32)(unsafe.Add(a, uint32(Y7)))
	*(*int32)(unsafe.Add(a, uint32(Y6))) = Y8 + 20
	D6 = 0
	goto aV
vy:
	YL = m.G2
	YM = m.G2
	YN = *(*int32)(unsafe.Add(a, uint32(YM)))
	*(*int32)(unsafe.Add(a, uint32(YL))) = YN - 4
	YO = m.G2
	YP = *(*int32)(unsafe.Add(a, uint32(YO)))
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)))
	D2 = YQ
	goto vz
vA:
	YS = m.G0
	sD = YS - 16
	m.G0 = sD
	D3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(sD)+12)) = D3
	YT = *(*int32)(unsafe.Add(a, uint32(D3+28)))
	YU = *(*int32)(unsafe.Add(a, uint32(YT+12)))
	YV = *(*int32)(unsafe.Add(a, uint32(YU+328)))
	sE = YV
	sF = sD
	goto vB
vC:
	m.StepsLeft = b - 1
	YX = Fn4368(m, sE, sB, sC, mQ)
	a = m.M
	b = m.StepsLeft
	YY = m.G1
	if YY == 1 {
		goto vF
	}
	D5 = YX
	goto vD
vE:
	m.G0 = sF + 16
	D6 = D5
	goto aV
la:
	D7 = ek + 20
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+16)))
	if Zb&1 == 0 {
		goto vG
	}
	sG = D7
vH:
	if bk == 0 {
		el = bk
		goto w
	}
	if bk&3 != 0 {
		el = bk
		goto w
	}
	Zd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if Zd&31 != 15 {
		el = bk
		goto w
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(bk+16)))
	if Ze != 3 {
		el = bk
		goto w
	}
	Zf = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	el = Zf
w:
	*(*int32)(unsafe.Add(a, uint32(sG)+8)) = el
	mR = ir&-134 | 1
	mS = base.B2i32(el == 0)
	iu = el
	em = sG
	goto lb
vG:
	Zc = *(*int32)(unsafe.Add(a, uint32(D7)))
	sG = Zc
	goto vH
lc:
	if mS != 0 {
		sJ = mS
		goto af
	}
	sH = iu & 3
	if sH != 0 {
		sJ = sH
		goto af
	}
	sI = sH
	goto ld
le:
	m.StepsLeft = b - 1
	Fn4361(m, ek, iu)
	a = m.M
	b = m.StepsLeft
	Zi = m.G1
	if Zi == 1 {
		e = mR
		f = ek
		g = sI
		h = iu
		i = em
		j = fG
		k = fH
		l = ir
		n = mK
		o = mL
		p = mM
		q = mN
		r = mO
		t = ne
		u = nf
		v = ng
		w = nh
		x = ni
		y = i6
		s = 113
		goto a
	}
	goto lf
lg:
	*(*int64)(unsafe.Add(a, uint32(em)+16)) = 0
	*(*float32)(unsafe.Add(a, uint32(em)+12)) = i6
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = fH
	*(*int32)(unsafe.Add(a, uint32(em))) = mR
	dm = ek
	dn = fG
	goto b
li:
	Zl = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	Zm = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	Zn = *(*int32)(unsafe.Add(a, uint32(dl)+28))
	aaa = *(*float32)(unsafe.Add(a, uint32(dl)+12))
	sM = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	Eb = 63
	Zo = *(*int32)(unsafe.Add(a, uint32(dl)))
	mT = Zo&-6 | 1
	sN = sM & Eb
	sO = Zl
	sP = Zn
	sQ = int32(uint32(sM)>>6) & Eb
	sR = int32(uint32(sM)>>12) & 31
	sS = Zm
	tv = base.F64_promote_f32(aaa)
	goto lj
lk:
	sT = 0
	m.StepsLeft = b - 1
	Zq = Fn368(m, sK, sL, fH, sO, sS, sP, tv, sT, sT, sT, sR, sQ, sN, mT)
	a = m.M
	b = m.StepsLeft
	Zr = m.G1
	if Zr == 1 {
		e = sK
		f = mT
		g = sN
		h = sL
		i = dl
		j = fG
		k = fH
		l = Ea
		n = sO
		o = sP
		p = sQ
		q = sR
		r = sS
		t = tv
		u = nf
		v = ng
		w = nh
		x = ni
		y = EJ
		s = 114
		goto a
	}
	Ec = Zq
	goto ll
lm:
	m.G0 = dn + 704
	m.StepsLeft = b
	return dm
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a8, f, b, a9, ba, bb, K, L, bc, l, N, bd, be, u, O int32
	var P, Q, R, v, w, p, q, i, bf, g, d, bg, bh, bi, S, T int32
	var bj, n, U, bk, bl, x, V, W, X, Y, y, bm, Z, bn, bo, bp int32
	var bq, z, br, bs, bt, bu, j, aa, bv, ab, A, ac, ad, B, ae, af int32
	var ag, ah, ai, aj, ak, C, bw, bx, al, am, an, by, ao, bz, bA, bB int32
	var o, bC, e, ap, bD, aq, ar, as, at, bE, bF, D, E, bG, au, av int32
	var aw, ax, bH, bI, F, ay, az, aA, aB, aC, r, aD, aE, G, aF, aG int32
	var aH, aI, aJ, aK, aL, H, bJ, bK, aM, aN, aO, bL, aP, bM, bN, bO int32
	var k int32
	var s, aQ, aR, aS, aT, aU, aV, I, aW, aX, t, aY, aZ, a0, a1, a2 float64
	var a3, J, a4, a5 float64
	var a6, a7 int64
	h = 0
	a8 = m.G0
	f = a8 - 16
	m.G0 = f
	if l1 < h {
		goto e
	}
	b = l1
f:
	if uint32(b-13) < 4294967284 {
		k = h
		goto a
	}
	if l2 < 0 {
		goto g
	}
	o = l2
h:
	bC = base.B2i32(b < 3)
	e = l0 - bC
	if base.F64_eq(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	if b < 3 {
		goto j
	}
	E = b
k:
	bG = base.I32_div_s(E*979-2919, int32(32))
	au = e * 1461
	av = 2
	if e < 0 {
		goto l
	}
	aw = int32(uint32(au) >> (uint(av) % 32))
m:
	if e < 0 {
		goto n
	}
	bI = base.I32_div_u_s(e, int32(100))
	F = bI
o:
	ay = o + bG + aw - F + F>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(ay), l3) != 0 {
		goto p
	}
	aB = ay
	aC = 1
q:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aC
	*(*int32)(unsafe.Add(a, uint32(l6))) = aB
r:
	r = *(*int32)(unsafe.Add(a, uint32(l6)))
	aD = f + 4
	t = base.F64_convert_i32_s(r)
	if uint32(r-538000001) < 3392967295 {
		goto c
	}
	if base.B2i32(base.F64_le(l3, t) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto c
	}
	aE = r << 2
	G = aE - 6884477
	if G < 0 {
		goto s
	}
	aI = 146097
	aJ = base.I32_div_u_s(G, aI)
	aK = G - aJ*aI
	aL = aJ
t:
	a7 = base.I64_extend_i32_u(aK|3) * 2939745
	H = base.I32_wrap_i64(a7)
	bJ = base.B2i32(3598247879 < uint32(H))
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_wrap_i64(int64(uint64(a7)>>32)) + aL*100 + bJ
	bK = base.I32_div_u_s(H, int32(11758980))
	aM = bK*2141 + 197913
	aN = int32(uint32(aM) >> 16)
	if 3598247879 < uint32(H) {
		goto u
	}
	aO = aN
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aO
	bL = base.I32_div_u_s(aM&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bL + 1
w:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bM != l0 {
		k = h
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bN != b {
		k = h
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = base.B2i32(bO == o)
a:
	m.G0 = f + 16
	m.StepsLeft = c
	return k
e:
	b = l1 + 13
	goto f
x:
	k = h
	goto a
g:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto y
	}
	a9 = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto z
	}
A:
	if l0 < 0 {
		goto B
	}
	bb = base.I32_rem_u_s(l0, int32(400))
	K = bb
C:
	L = base.B2i32(K == 0)
D:
	bc = *(*int32)(unsafe.Add(a, uint32(L*52+b<<2)+uint32(_consts[20])))
	l = l0 - base.B2i32(uint32(b) < 3)
	if l < 0 {
		goto E
	}
	be = base.I32_div_u_s(l, int32(100))
	u = be
F:
	if uint32(b) < 3 {
		goto G
	}
	O = b
H:
	P = l * 1461
	Q = 2
	if l < 0 {
		goto I
	}
	R = int32(uint32(P) >> (uint(Q) % 32))
J:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc + (int32(uint32(O*979+62617)>>5)&2047 + R) - u + u>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	ab = l2 + bv
	A = ab + 1
	ac = f + 4
	s = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto d
	}
	if base.B2i32(base.F64_le(l3, s) == 0)&base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto d
	}
	ad = A << 2
	B = ad - 6884477
	if B < 0 {
		goto L
	}
	ah = 146097
	ai = base.I32_div_u_s(B, ah)
	aj = B - ai*ah
	ak = ai
M:
	a6 = base.I64_extend_i32_u(aj|3) * 2939745
	C = base.I32_wrap_i64(a6)
	bw = base.B2i32(3598247879 < uint32(C))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_wrap_i64(int64(uint64(a6)>>32)) + ak*100 + bw
	bx = base.I32_div_u_s(C, int32(11758980))
	al = bx*2141 + 197913
	am = int32(uint32(al) >> 16)
	if 3598247879 < uint32(C) {
		goto N
	}
	an = am
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = an
	by = base.I32_div_u_s(al&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(l5))) = by + 1
P:
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bz != l0 {
		k = h
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bA != b {
		k = h
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l5)))
	o = bB
	goto h
y:
	v = 0
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = v ^ 31
	p = f + 12
	q = f + 8
	i = 0
	bf = m.G0
	g = bf - 16
	m.G0 = g
	if b < i {
		goto R
	}
	d = b
S:
	if uint32(d-13) < 4294967284 {
		j = i
		goto b
	}
	if w < 0 {
		goto T
	}
	z = w
U:
	m.StepsLeft = c - 1
	Fn367(m, l0, d, z, l3, l6, l7)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn361(m, br, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bs != l0 {
		j = i
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bt != d {
		j = i
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	j = base.B2i32(bu == z)
b:
	m.G0 = g + 16
	if j != 0 {
		goto K
	}
	aa = v + 1
	if aa != 30 {
		v = aa
		goto Q
	}
	goto x
z:
	if a9 != 0 {
		L = 1
		goto D
	}
	goto A
B:
	ba = base.I32_rem_u_s(l0^-1, int32(400))
	K = 399 - ba
	goto C
E:
	N = -1
	bd = base.I32_div_u_s(l^N, int32(100))
	u = bd ^ N
	goto F
G:
	O = b + 12
	goto H
I:
	R = P >> (uint(Q) % 32)
	goto J
R:
	d = b + 13
	goto S
V:
	j = i
	goto b
T:
	if base.F64_ne(l3, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto W
	}
	bg = base.I32_rem_s(l0, int32(100))
	if l0&3 == 0 {
		goto X
	}
Y:
	if l0 < 0 {
		goto Z
	}
	bi = base.I32_rem_u_s(l0, int32(400))
	S = bi
aa:
	T = base.B2i32(S == 0)
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(T*52+d<<2)+uint32(_consts[20])))
	n = l0 - base.B2i32(uint32(d) < 3)
	if n < 0 {
		goto ac
	}
	bl = base.I32_div_u_s(n, int32(100))
	x = bl
ad:
	if uint32(d) < 3 {
		goto ae
	}
	V = d
af:
	W = n * 1461
	X = 2
	if n < 0 {
		goto ag
	}
	Y = int32(uint32(W) >> (uint(X) % 32))
ah:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj + (int32(uint32(V*979+62617)>>5)&2047 + Y) - x + x>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.StepsLeft = c - 1
	Fn361(m, w+bn+1, l3, g+4, p, q)
	a = m.M
	c = m.StepsLeft
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bo != l0 {
		j = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp != d {
		j = i
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	z = bq
	goto U
W:
	y = 0
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	bm = Fn382(m, l0, d, y^31, l3, g+12, g+8, l6, l7)
	a = m.M
	c = m.StepsLeft
	if bm != 0 {
		goto ai
	}
	Z = y + 1
	if Z != 30 {
		y = Z
		goto aj
	}
	goto V
X:
	if bg != 0 {
		T = 1
		goto ab
	}
	goto Y
Z:
	bh = base.I32_rem_u_s(l0^-1, int32(400))
	S = 399 - bh
	goto aa
ac:
	U = -1
	bk = base.I32_div_u_s(n^U, int32(100))
	x = bk ^ U
	goto ad
ae:
	V = d + 12
	goto af
ag:
	Y = W >> (uint(X) % 32)
	goto ah
d:
	if base.F64_gt(l3, s) != 0 {
		goto ak
	}
	aQ = base.F64_floor(base.F64_div(base.F64_add(s, float64(-1.86721625e+06)), float64(36524.25)))
	aR = base.F64_sub(base.F64_add(aQ, base.F64_convert_i32_s(ab+2)), base.F64_floor(base.F64_mul(aQ, float64(0.25))))
al:
	aS = base.F64_add(aR, float64(1524))
	aT = float64(365.25)
	aU = base.F64_floor(base.F64_div(base.F64_add(aS, float64(-122.1)), aT))
	aV = base.F64_sub(aS, base.F64_floor(base.F64_mul(aU, aT)))
	I = base.F64_floor(base.F64_div(aV, float64(30.6001)))
	ao = base.F64_le(I, float64(13))
	if ao != 0 {
		goto am
	}
	aW = float64(-4715)
an:
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.I32_trunc_sat_f64_s(base.F64_add(aU, aW))
	if ao != 0 {
		goto ao
	}
	aX = float64(-13)
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(I, aX))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_floor(base.F64_mul(I, float64(30.6001)))))
	goto P
L:
	ae = 6884476 - ad
	af = 146097
	ag = base.I32_div_u_s(ae, af)
	aj = ag*af - ae + 146096
	ak = ag ^ -1
	goto M
N:
	an = am - 12
	goto O
ak:
	aR = s
	goto al
am:
	aW = float64(-4716)
	goto an
ao:
	aX = float64(-1)
	goto ap
i:
	if b < 3 {
		goto aq
	}
	ap = b
ar:
	bD = base.I32_div_s(ap*979-2919, int32(32))
	aq = e * 1461
	ar = 2
	if e < 0 {
		goto as
	}
	as = int32(uint32(aq) >> (uint(ar) % 32))
at:
	if e < 0 {
		goto au
	}
	bF = base.I32_div_u_s(e, int32(100))
	D = bF
av:
	*(*int32)(unsafe.Add(a, uint32(l6))) = o + bD + as - D + D>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto r
aq:
	ap = b + 12
	goto ar
as:
	as = aq >> (uint(ar) % 32)
	goto at
au:
	at = -1
	bE = base.I32_div_u_s(e^at, int32(100))
	D = bE ^ at
	goto av
j:
	E = b + 12
	goto k
l:
	aw = au >> (uint(av) % 32)
	goto m
n:
	ax = -1
	bH = base.I32_div_u_s(e^ax, int32(100))
	F = bH ^ ax
	goto o
p:
	az = 0
	if b < 3 {
		goto aw
	}
	aA = az
ax:
	aB = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l0+aA+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(E+1), float64(30.6001)))), base.F64_convert_i32_s(o)), float64(-1524)))
	aC = az
	goto q
aw:
	aA = -1
	goto ax
c:
	if base.F64_gt(l3, t) != 0 {
		goto ay
	}
	aY = base.F64_floor(base.F64_div(base.F64_add(t, float64(-1.86721625e+06)), float64(36524.25)))
	aZ = base.F64_sub(base.F64_add(aY, base.F64_convert_i32_s(r+1)), base.F64_floor(base.F64_mul(aY, float64(0.25))))
az:
	a0 = base.F64_add(aZ, float64(1524))
	a1 = float64(365.25)
	a2 = base.F64_floor(base.F64_div(base.F64_add(a0, float64(-122.1)), a1))
	a3 = base.F64_sub(a0, base.F64_floor(base.F64_mul(a2, a1)))
	J = base.F64_floor(base.F64_div(a3, float64(30.6001)))
	aP = base.F64_le(J, float64(13))
	if aP != 0 {
		goto aA
	}
	a4 = float64(-4715)
aB:
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.I32_trunc_sat_f64_s(base.F64_add(a2, a4))
	if aP != 0 {
		goto aC
	}
	a5 = float64(-13)
aD:
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.I32_trunc_sat_f64_s(base.F64_add(J, a5))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.I32_trunc_sat_f64_s(base.F64_sub(a3, base.F64_floor(base.F64_mul(J, float64(30.6001)))))
	goto w
s:
	aF = 6884476 - aE
	aG = 146097
	aH = base.I32_div_u_s(aF, aG)
	aK = aH*aG - aF + 146096
	aL = aH ^ -1
	goto t
u:
	aO = aN - 12
	goto v
ay:
	aZ = t
	goto az
aA:
	a4 = float64(-4716)
	goto aB
aC:
	a5 = float64(-1)
	goto aD
}
func Fn666(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, JC, JD, JE, JF, JG, at, JH, JI, JJ, JK, JL, JM, JN, JO, JP int32
	var JQ, JR, JS, JT, JU, JV, bw, uf, ug, bL, bx, ar, uh, ap, ui, uj int32
	var uk, ae, af, ul, um, JW, JX, JY, JZ, J0, J1, J2, ag, J3, J4, gk int32
	var J5, J6, J7, un, J8, kZ, uo, up, J9, Ka, k0, k1, ah, Q, ai, aj int32
	var ac, F, ak, al, Kb, uq, Kc, Kd, Ke, ur, Kf, us, Kg, Kh, gl, Ki int32
	var k2, Kj, Kk, Kl, Km, Kn, gm, Ko, Kp, Kq, Kr, k3, gn, ut, uu, Ks int32
	var Kt, Ku, Kv, Kw, Kx, Ky, uv, Kz, KA, k4, uw, k5, k6, KB, ux, uy int32
	var KC, KD, uz, KE, KF, KG, KH, KI, KJ, KK, gp, KL, KM, KN, uA, KO int32
	var k7, KP, gq, KQ, KR, el, KS, uB, KT, KU, KV, k8, KW, gr, KX, uC int32
	var KY, KZ, em, K0, gs, K1, K2, K3, K4, uD, aI, K5, gt, gu, K6, uE int32
	var en, k9, K7, K8, K9, gv, La, uF, la, Lb, Lc, Ld, gw, Le, Lf, uG int32
	var uH, uI, b9, bM, ca, Lg, Lh, uJ, Li, Lj, Lk, Ll, Lm, Ln, Lo, lb int32
	var Lp, Lq, uK, Lr, Ls, uL, Lt, Lu, Lv, uM, Lw, Lx, uN, Ly, Lz, LA int32
	var LB, LC, LD, LE, LF, LG, LH, LI, LJ, LK, LL, gx, LM, LN, uO, uP int32
	var LO, LP, uQ, uR, LQ, LR, LS, LT, LU, LV, LW, uS, LX, LY, LZ, L0 int32
	var L2, L6, L9, uT, Ma, Mb, c7, lc, Mc, uU, Md, Me, Mf, Mg, Mh, Mi int32
	var Mj, Mk, uV, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, uW, Mt, Mu, Mv, Mw int32
	var Mx, My, Mz, uX, MA, MB, MC, MD, ME, MF, MG, uY, MH, MI, c8, ld int32
	var MJ, uZ, MK, ML, MM, MN, MO, MP, MQ, MR, u0, MS, MT, MU, MV, MW int32
	var u1, MX, MY, MZ, u2, M0, M1, M2, M3, M4, M5, M6, u3, M7, M8, M9 int32
	var Na, Nb, Nc, Nd, u4, Ne, Nf, c9, le, Ng, u5, Nh, Ni, Nj, Nk, Nl int32
	var Nm, Nn, No, u6, Np, Nq, Nr, Ns, Nt, Nu, Nv, lf, Nw, Nx, Ny, Nz int32
	var NA, NB, NC, u7, da, gy, ND, gz, NE, lg, NF, NG, NH, NI, NJ, u8 int32
	var NK, NL, gA, u9, NM, NN, NO, NP, NQ, NR, NS, va, NT, vb, cb, vc int32
	var NU, NV, NW, vd, NX, NY, lh, NZ, ve, N0, N1, N2, N3, N4, N5, N6 int32
	var vf, N7, N8, N9, vg, Oa, vh, Ob, Oc, bd, Od, Oe, Of, db, Og, Oh int32
	var Oi, bN, Oj, eo, Ok, Ol, Om, cc, On, cd, Oo, gB, vi, Op, gC, li int32
	var Oq, vj, Or, Os, Ot, Ou, Ov, lj, Ow, Ox, Oy, dc, lk, ll, Oz, OA int32
	var OB, OC, OD, OE, OF, lm, OG, OH, OI, vk, vl, ln, vm, vn, lo, OJ int32
	var vo, OK, OL, lp, OM, ON, lq, OO, OP, vp, OQ, vq, OR, vr, vs, OS int32
	var OT, OU, OV, OW, OX, lr, OY, OZ, O0, vt, O1, ls, O2, ce, cf, dd int32
	var cg, O3, O4, vu, O5, O6, O7, O8, O9, vv, Pa, Pb, ch, vw, Pc, Pd int32
	var Pe, Pf, Pg, Ph, Pi, vx, Pj, Pk, lt, Pl, Pm, lu, Pn, vy, vz, Po int32
	var Pp, vA, vB, Pq, Pr, Ps, Pt, Pu, Pv, Pw, vC, Px, Py, Pz, vD, PA int32
	var gD, PB, PC, vE, PD, PE, PF, PG, PH, PI, PJ, lv, PK, PL, vF, PM int32
	var PN, vG, PO, PP, PQ, vH, PR, PS, vI, PT, PU, PV, PW, PX, PY, PZ int32
	var lw, vJ, P0, vK, vL, P1, vM, P2, gE, ci, lx, P3, P4, P5, P6, P7 int32
	var P8, P9, Qa, gF, Qb, Qc, vN, vO, Qd, Qe, vP, vQ, Qf, Qg, Qh, Qi int32
	var Qj, Qk, Ql, vR, Qm, Qn, Qo, Qp, Qq, Qr, Qs, vS, Qt, Qu, de, ly int32
	var Qv, vT, Qw, Qx, Qy, Qz, QA, QB, QC, QD, vU, QE, QF, QG, QH, QI int32
	var QJ, QK, QL, vV, QM, QN, QO, QP, QQ, QR, QS, vW, QT, QU, QV, QW int32
	var QX, QY, QZ, vX, Q0, Q1, df, lz, Q2, vY, Q3, Q4, Q5, Q6, Q7, Q8 int32
	var Q9, Ra, vZ, Rb, Rc, Rd, Re, Rf, v0, Rg, Rh, Ri, v1, Rj, Rk, Rl int32
	var Rm, Rn, Ro, Rp, v2, Rq, Rr, Rs, Rt, Ru, Rv, Rw, v3, Rx, Ry, dg int32
	var lA, Rz, v4, RA, RB, RC, RD, RE, RF, RG, RH, v5, RI, RJ, RK, RL int32
	var RM, RN, RO, lB, RP, RQ, RR, RS, RT, RU, v6, v7, v8, v9, wa, wb int32
	var wc, ep, dh, eq, er, es, et, gG, eu, ev, ew, ex, cj, gH, gI, gJ int32
	var gK, ey, ez, gL, gM, gN, gO, eA, eB, gP, RV, wd, gQ, RW, be, RX int32
	var RY, RZ, R0, R1, ck, R2, R3, R4, R5, R6, R7, R8, we, c, d, gR int32
	var wf, S, G, R9, Sa, Sb, Sc, Sd, Se, Sf, H, Sg, Sh, wg, eC, E int32
	var Si, lC, Sj, Sk, Sl, X, T, Sm, Sn, eD, So, wh, Sp, wi, Sq, Sr int32
	var gS, Ss, St, wj, wk, Su, lD, bp, Sv, Sw, lE, wl, Sx, wm, Sy, Sz int32
	var lF, SA, lG, SB, lH, SC, SD, lI, SE, lJ, lK, SF, SG, SH, lL, SI int32
	var wn, gT, SJ, SK, eE, SL, wo, SM, SN, SO, gU, SP, SQ, wp, wq, SR int32
	var eF, eG, SS, wr, ST, lM, SU, SV, gV, ws, lN, lO, lP, lQ, SW, wt int32
	var SX, SY, lR, SZ, wu, lS, lT, S0, S1, eH, S2, wv, S3, S4, S5, gW int32
	var S6, lU, S7, cl, lV, S8, ww, lW, S9, wx, lX, lY, Ta, lZ, l1, wy int32
	var wz, l2, Tb, wA, wB, Tc, Td, l3, l4, l5, Te, wC, Tf, Tg, l6, Th int32
	var l7, l8, l9, Ti, ma, Tj, Tk, mb, Tl, mc, md, me, Tm, wD, Tn, To int32
	var mf, Tp, mg, mh, mi, Tq, wE, Tr, Ts, mj, Tt, mk, ml, mm, Tu, Tv int32
	var Tw, mn, Tx, wF, mo, gX, Ty, Tz, eI, TA, wG, TB, TC, TD, gY, TE int32
	var mp, TF, mq, TG, di, gZ, TH, wH, mr, TI, wI, ms, bO, mt, TJ, TK int32
	var TL, mu, TM, wJ, wK, mv, g0, TN, wL, wM, TO, mw, g1, TP, g2, g3 int32
	var eJ, wN, TQ, mx, wO, my, wP, mz, TR, TS, eK, TT, TU, wQ, TV, TW int32
	var g4, wR, TX, mA, wS, wT, wU, mB, mC, mD, TY, wV, TZ, T0, mE, T1 int32
	var wW, mF, wX, wY, T2, wZ, g5, mG, mH, T3, g6, w0, mI, cm, w1, mJ int32
	var mK, T4, T5, w2, w3, T6, T7, mL, mM, mN, mO, T8, w4, T9, Ua, mP int32
	var Ub, mQ, mR, mS, mT, Uc, Ud, Ue, mU, Uf, w5, mV, g7, cn, Ug, Uh int32
	var eL, Ui, w6, Uj, Uk, Ul, g8, Um, mW, Un, mX, Uo, dj, g9, Up, w7 int32
	var mY, Uq, w8, mZ, bP, m0, Ur, Us, Ut, m1, Uu, w9, xa, m2, ha, Uv int32
	var xb, xc, Uw, m3, hb, Ux, hc, hd, eM, xd, Uy, m4, xe, m5, xf, m6 int32
	var Uz, UA, eN, UB, UC, xg, UD, UE, he, xh, UF, m7, xi, xj, xk, m8 int32
	var m9, na, UG, nb, UH, UI, nc, UJ, xl, nd, xm, xn, UK, xo, hf, ne int32
	var nf, UL, hg, xp, ng, hh, xq, xr, xs, UM, UN, xt, nh, xu, xv, ni int32
	var nj, nk, nl, UO, xw, UP, UQ, nm, UR, nn, no, np, nq, US, UT, UU int32
	var nr, UV, xx, hi, ns, nt, UW, UX, eO, UY, xy, UZ, U0, U1, hj, U2 int32
	var U3, xz, xA, U4, nu, nv, xB, nw, eP, nx, eQ, U5, xC, xD, U6, ny int32
	var hk, U7, hl, hm, nz, xE, U8, nA, xF, nB, xG, nC, U9, Va, eR, Vb int32
	var Vc, xH, Vd, Ve, hn, xI, Vf, nD, xJ, xK, nE, nF, Vg, xL, Vh, Vi int32
	var nG, Vj, xM, nH, xN, Vk, eS, xO, xP, Vl, xQ, ho, Vm, xR, hp, xS int32
	var nI, xT, hq, nJ, eT, Vn, Vo, eU, Vp, xU, Vq, Vr, Vs, hr, Vt, Vu int32
	var xV, xW, Vv, nK, hs, Vw, Vx, ht, hu, eV, Vy, nL, Vz, xX, nM, bQ int32
	var VA, VB, VC, nN, VD, nO, VE, xY, VF, nP, hv, VG, hw, hx, nQ, xZ int32
	var VH, nR, x0, nS, x1, nT, VI, VJ, eW, VK, VL, x2, VM, VN, nU, VO int32
	var nV, x3, nW, VP, x4, VQ, VR, nX, VS, x5, nY, VT, eX, nZ, n0, VU int32
	var VV, n1, n2, x6, x7, x8, dk, n3, n4, VW, VX, eY, VY, x9, VZ, V0 int32
	var V1, hy, V2, V3, ya, yb, V4, eZ, V5, V6, n5, n6, n7, n8, V7, yc int32
	var V8, V9, n9, Wa, oa, ob, oc, od, Wb, Wc, Wd, oe, We, of, og, oh int32
	var oi, Wf, Wg, Wh, Wi, Wj, Wk, dl, Wl, Wm, Wn, Wo, Wp, Wq, yd, Z int32
	var ad, hz, ye, oj, Wr, Ws, Wt, Wu, Wv, Ww, Wx, hA, Wy, Wz, yf, WA int32
	var e0, bf, WB, yg, WC, yh, WD, WE, hB, WF, ok, WG, hC, e1, WH, ol int32
	var yi, yj, WI, e2, om, on, WJ, oo, WK, yk, op, bR, WL, WM, yl, WN int32
	var oq, WO, or, WP, ym, WQ, os, ot, WR, hD, hE, ou, yn, WS, ov, yo int32
	var ow, yp, ox, WT, WU, e3, WV, WW, yq, WX, WY, oy, WZ, hF, oz, W0 int32
	var yr, W1, W2, oA, W3, ys, oB, W4, hG, oC, W5, W6, yt, oD, yu, yv int32
	var yw, bq, W7, oE, oF, oG, oH, W8, W9, Xa, Xb, Xc, Xd, dm, Xe, Xf int32
	var Xg, yx, Xh, oI, Xi, yy, hH, oJ, oK, Xj, Xk, e4, Xl, yz, Xm, Xn int32
	var Xo, oL, Xp, yA, Xq, hI, oM, Xr, hJ, yB, oN, yC, yD, yE, bS, bT int32
	var bU, bV, bW, bX, Xs, oO, oP, oQ, oR, oS, oT, Xt, yF, Xu, Xv, Xw int32
	var Xx, Xy, Xz, XA, yG, XB, XC, XD, XE, XF, XG, XH, yH, XI, XJ, dn int32
	var oU, XK, yI, XL, XM, XN, XO, XP, XQ, XR, XS, yJ, XT, XU, XV, XW int32
	var XX, XY, XZ, yK, yL, yM, oV, yN, yO, X0, yP, X1, X2, X3, X4, X5 int32
	var X6, X7, yQ, X8, X9, Ya, Yb, Yc, Yd, Ye, yR, Yf, Yg, do, oW, Yh int32
	var yS, Yi, Yj, Yk, Yl, Ym, Yn, Yo, Yp, yT, Yq, Yr, Ys, Yt, Yu, Yv int32
	var Yw, br, Yx, yU, D, Yy, I, J, K, L, N, O, P, Yz, YA, YB int32
	var YC, YD, YE, co, YF, YG, YH, yV, YI, hK, oX, e, hL, z, e5, dp int32
	var au, f, V, y, x, A, av, aw, ax, ay, R, U, az, aA, aB, aC int32
	var B, C, aD, YJ, YK, yW, e6, hM, yX, YL, YM, yY, YN, YO, YP, YQ int32
	var YR, yZ, YS, YT, hN, y0, YU, YV, YW, YX, YY, YZ, Y0, y1, Y1, Y2 int32
	var hO, Y3, y2, oY, Y4, Y5, dq, Y6, y3, Y7, y4, Y8, Y9, Za, Zb, Zc int32
	var Zd, y5, Ze, Zf, Zg, y6, Zh, y7, dr, Zi, y8, e7, hP, y9, Zj, Zk int32
	var za, Zl, Zm, Zn, Zo, Zp, zb, Zq, Zr, hQ, zc, Zs, Zt, Zu, Zv, Zw int32
	var Zx, Zy, zd, Zz, ZA, hR, ZB, ze, oZ, ZC, ZD, ds, ZE, zf, ZF, zg int32
	var ZG, ZH, ZI, ZJ, ZK, ZL, zh, ZM, ZN, ZO, zi, ZP, zj, e8, ZQ, zk int32
	var e9, hS, zl, ZR, ZS, zm, ZT, ZU, ZV, ZW, ZX, zn, ZY, ZZ, hT, zo int32
	var Z0, Z1, Z2, Z3, Z4, Z5, Z6, zp, Z7, Z8, hU, Z9, zq, o0, aaa, aab int32
	var dt, aac, zr, aad, zs, aae, aaf, aag, aah, aai, aaj, zt, aak, aal, aam, zu int32
	var aan, zv, aq, aao, zw, fa, am, zx, aap, aaq, zy, aar, aas, aat, aau, aav int32
	var zz, aaw, aax, hV, zA, aay, aaz, aaA, aaB, aaC, aaD, aaE, zB, aaF, aaG, hW int32
	var aaH, zC, o1, aaI, aaJ, du, aaK, zD, aaL, zE, aaM, aaN, aaO, aaP, aaQ, aaR int32
	var zF, aaS, aaT, aaU, zG, aaV, zH, Y, aaW, hX, fb, aaX, aaY, aaZ, zI, aa0 int32
	var zJ, aa1, as, aJ, aa2, zK, fc, hY, zL, aa3, aa4, o2, aa5, aa6, aa7, aa8 int32
	var aa9, o3, aba, abb, abc, fd, zM, zN, abd, abe, abf, abg, abh, abi, abj, zO int32
	var abk, zP, abl, hZ, h0, abm, zQ, o4, abn, abo, cp, abp, o5, zR, abq, zS int32
	var zT, abr, abs, abt, abu, abv, abw, o6, abx, aby, abz, zU, abA, zV, o7, abB int32
	var h1, fe, abC, abD, abE, o8, abF, o9, h2, abG, dv, abH, abI, abJ, abK, abL int32
	var ff, abM, abN, abO, abP, abQ, zW, zX, zY, pa, h3, abR, abS, abT, abU, abV int32
	var abW, abX, h4, abY, abZ, zZ, ab0, ab1, fg, h5, h6, ab2, z0, ab3, z1, ab4 int32
	var ab5, pb, ab6, h7, ab7, z2, h8, ab8, ab9, z3, aca, fh, acb, z4, z5, pc int32
	var pd, acc, acd, ace, z6, acf, z7, acg, pe, pf, pg, ph, ach, aci, acj, ack int32
	var acl, acm, fi, acn, aco, acp, z8, acq, ao, acr, z9, dw, h9, acs, Aa, fj int32
	var ia, act, Ab, acu, pi, acv, acw, acx, acy, acz, pj, acA, acB, acC, fk, Ac int32
	var Ad, acD, acE, acF, acG, acH, acI, acJ, Ae, acK, Af, acL, ib, ic, acM, Ag int32
	var pk, acN, acO, cq, acP, pl, Ah, acQ, Ai, Aj, acR, acS, acT, acU, acV, acW int32
	var pm, acX, acY, acZ, Ak, ac0, Al, ac1, ac2, Am, pn, dx, ac3, An, fl, dy int32
	var Ao, ac4, ac5, po, ac6, ac7, ac8, ac9, ada, pp, adb, adc, add, fm, Ap, Aq int32
	var ade, adf, adg, adh, adi, adj, adk, Ar, adl, As, adm, id, ie, adn, At, pq int32
	var ado, adp, cr, adq, pr, Au, adr, Av, Aw, ads, adt, adu, adv, adw, adx, ps int32
	var ady, adz, adA, Ax, adB, Ay, pt, adC, fn, adD, adE, adF, pu, adG, pv, pw int32
	var px, py, adH, dz, adI, adJ, adK, adL, adM, fo, adN, adO, adP, adQ, adR, Az int32
	var AA, AB, pz, ig, adS, adT, adU, adV, adW, adX, adY, ih, adZ, ad0, AC, ad1 int32
	var ad2, fp, ii, ij, ad3, AD, ad4, AE, ad5, ad6, pA, ad7, ik, ad8, AF, il int32
	var ad9, aea, AG, aeb, fq, aec, AH, AI, pB, pC, aed, aee, aef, AJ, aeg, AK int32
	var aeh, pD, pE, pF, pG, aei, aej, aek, ael, aem, aen, fr, aeo, aep, aeq, AL int32
	var aer, AM, AN, AO, im, aX, aes, AP, dA, in, aet, io, AQ, AR, aZ, aY int32
	var AS, AT, AU, AV, aeu, AW, AX, cs, ip, dB, dC, aev, aew, iq, aex, aey int32
	var aez, aeA, aeB, ir, aeC, aeD, aeE, aeF, is, pH, pI, pJ, aeG, aeH, aeI, aeJ int32
	var aeK, aeL, aeM, pK, aeN, aeO, it, aeP, AY, AZ, aeQ, aeR, fs, aeS, aeT, aeU int32
	var aeV, pL, pM, pN, aeW, aeX, A0, aeY, A1, aeZ, A2, A3, A4, A5, A6, ae0 int32
	var ae1, ae2, ae3, ae4, ae5, iu, ae6, ae7, ae8, A7, ae9, ct, afa, afb, afc, A8 int32
	var afd, A9, pO, afe, Ba, aff, afg, afh, afi, afj, pP, afk, afl, afm, dD, pQ int32
	var pR, afn, afo, afp, afq, afr, afs, aft, pS, afu, afv, afw, Bb, Bc, pT, Bd int32
	var Be, pU, afx, Bf, afy, afz, pV, afA, afB, pW, afC, afD, Bg, afE, Bh, afF int32
	var Bi, Bj, afG, afH, afI, afJ, afK, afL, pX, afM, afN, afO, Bk, afP, Bl, bs int32
	var pY, afQ, Bm, dE, by, afR, afS, iv, afT, afU, afV, afW, afX, iw, afY, afZ int32
	var af0, af1, ix, pZ, p0, p1, af2, af3, af4, af5, af6, af7, af8, p2, af9, aga int32
	var iy, agb, Bn, Bo, agc, agd, ft, age, agf, agg, agh, p3, p4, p5, agi, agj int32
	var Bp, agk, Bq, agl, Br, Bs, Bt, Bu, Bv, agm, agn, ago, agp, agq, agr, iz int32
	var ags, agt, agu, Bw, agv, cu, agw, agx, agy, Bx, agz, By, p6, agA, Bz, agB int32
	var agC, agD, agE, agF, p7, agG, agH, agI, dF, p8, p9, agJ, agK, agL, agM, agN int32
	var agO, agP, qa, agQ, agR, agS, BA, BB, qb, BC, BD, qc, agT, BE, agU, agV int32
	var qd, agW, agX, qe, agY, agZ, BF, ag0, BG, ag1, BH, BI, ag2, ag3, ag4, ag5 int32
	var ag6, ag7, qf, ag8, ag9, aha, BJ, ahb, BK, fu, dG, ahc, ahd, ahe, ahf, iA int32
	var ahg, ahh, ahi, BL, ahj, iB, BM, BN, BO, qg, qh, qi, fv, fw, fx, ahk int32
	var ahl, BP, iC, iD, fy, ahm, ahn, aho, qj, ahp, BQ, BR, BS, iE, iF, iG int32
	var iH, iI, ahq, ahr, BT, iJ, iK, fz, ahs, aht, ahu, qk, ahv, cv, BU, fA int32
	var cw, cx, cy, cz, cA, ahw, ahx, fB, ahy, ahz, iL, ahA, ahB, ahC, ahD, ahE int32
	var iM, ahF, ahG, ahH, ahI, iN, ql, qm, qn, ahJ, ahK, ahL, ahM, ahN, ahO, ahP int32
	var qo, ahQ, ahR, iO, ahS, BV, BW, ahT, ahU, fC, ahV, ahW, ahX, ahY, qp, qq int32
	var qr, ahZ, ah0, BX, ah1, BY, ah2, BZ, B0, B1, B2, B3, ah3, ah4, ah5, ah6 int32
	var ah7, ah8, iP, ah9, aia, aib, B4, aic, cB, aid, aie, aif, B5, aig, B6, qs int32
	var aih, B7, aii, aij, aik, ail, aim, qt, ain, aio, aip, dH, qu, qv, aiq, air int32
	var ais, ait, aiu, aiv, aiw, qw, aix, aiy, aiz, B8, B9, qx, Ca, Cb, qy, aiA int32
	var Cc, aiB, aiC, qz, aiD, aiE, qA, aiF, aiG, Cd, aiH, Ce, aiI, Cf, Cg, aiJ int32
	var aiK, aiL, aiM, aiN, aiO, qB, aiP, aiQ, aiR, Ch, aiS, Ci, iQ, qC, aiT, iR int32
	var fD, aiU, aiV, aiW, qD, aiX, aK, Cj, Ck, qE, fE, fF, bg, bh, aiY, aiZ int32
	var ai0, fG, dI, ai1, qF, ai2, ai3, ai4, ai5, ai6, iS, ai7, ai8, ai9, aja, iT int32
	var qG, Cl, Cm, ajb, ajc, ajd, aje, ajf, ajg, ajh, Cn, aji, ajj, ajk, qH, qI int32
	var ajl, Co, ajm, ajn, Cp, ajo, ajp, ajq, ajr, ajs, ajt, aju, iU, ajv, ajw, ajx int32
	var Cq, ajy, cC, ajz, ajA, ajB, Cr, ajC, ajD, iV, Cs, ajE, Ct, ajF, ajG, ajH int32
	var ajI, ajJ, qJ, ajK, ajL, ajM, dJ, qK, qL, ajN, ajO, ajP, ajQ, ajR, ajS, ajT int32
	var qM, ajU, ajV, ajW, Cu, Cv, qN, Cw, Cx, qO, ajX, Cy, ajY, ajZ, qP, aj0 int32
	var aj1, qQ, aj2, aj3, Cz, aj4, CA, aj5, CB, CC, aj6, aj7, aj8, aj9, aka, akb int32
	var qR, akc, akd, ake, CD, akf, CE, a0, akg, CF, CG, cD, iW, dK, dL, akh int32
	var CH, aki, iX, akj, akk, akl, akm, akn, iY, ako, akp, akq, akr, iZ, qS, qT int32
	var qU, aks, akt, aku, akv, akw, akx, aky, qV, akz, akA, i0, akB, CI, CJ, akC int32
	var akD, fH, akE, akF, akG, akH, qW, qX, qY, akI, akJ, CK, akK, CL, akL, CM int32
	var CN, CO, CP, CQ, akM, akN, akO, akP, akQ, akR, i1, akS, akT, akU, CR, akV int32
	var cE, akW, akX, akY, CS, akZ, CT, qZ, ak0, CU, ak1, ak2, ak3, ak4, ak5, q0 int32
	var ak6, ak7, ak8, dM, q1, q2, ak9, ala, alb, alc, ald, ale, alf, q3, alg, alh int32
	var ali, CV, CW, q4, CX, CY, q5, alj, CZ, alk, all, q6, alm, aln, q7, alo int32
	var alp, C0, alq, C1, alr, C2, C3, als, alt, alu, alv, alw, alx, q8, aly, alz int32
	var alA, C4, alB, C5, bY, q9, alC, C6, dN, dO, alD, C7, alE, i2, alF, alG int32
	var alH, alI, alJ, i3, alK, alL, alM, alN, i4, ra, rb, rc, alO, alP, alQ, alR int32
	var alS, alT, alU, rd, alV, alW, i5, alX, C8, C9, alY, alZ, fI, al0, al1, al2 int32
	var al3, re, rf, rg, al4, al5, Da, al6, Db, al7, Dc, Dd, De, Df, Dg, al8 int32
	var al9, ama, amb, amc, amd, i6, ame, amf, amg, Dh, amh, cF, ami, amj, amk, Di int32
	var aml, Dj, rh, amm, Dk, amn, amo, amp, amq, amr, ri, ams, amt, amu, dP, rj int32
	var rk, amv, amw, amx, amy, amz, amA, amB, rl, amC, amD, amE, Dl, Dm, rm, Dn int32
	var Do, rn, amF, Dp, amG, amH, ro, amI, amJ, rp, amK, amL, Dq, amM, Dr, amN int32
	var Ds, Dt, amO, amP, amQ, amR, amS, amT, rq, amU, amV, amW, Du, amX, Dv, fJ int32
	var rr, amY, amZ, Dw, Dx, Dy, am0, Dz, dQ, fK, dR, dS, am1, am2, rs, am3 int32
	var am4, am5, am6, am7, rt, am8, am9, ana, fL, DA, DB, anb, anc, and, ane, anf int32
	var ang, anh, DC, ani, DD, anj, i7, i8, ank, DE, ru, anl, anm, cG, ann, rv int32
	var DF, ano, DG, DH, anp, anq, anr, ans, ant, anu, rw, anv, anw, anx, DI, anz int32
	var DJ, DK, fM, anA, i9, fN, anB, anC, anD, rx, anE, bi, DL, DM, DN, DO int32
	var bZ, bj, bk, anF, DP, DQ, cH, ja, dT, dU, anG, DR, anH, jb, anI, anJ int32
	var anK, anL, anM, jc, anN, anO, anP, anQ, jd, ry, rz, rA, anR, anS, anT, anU int32
	var anV, anW, anX, rB, anY, anZ, je, an0, DS, DT, an1, an2, fO, an3, an4, an5 int32
	var an6, rC, rD, rE, an7, an8, DU, an9, DV, aoa, DW, DX, DY, DZ, D0, aob int32
	var aoc, aod, aoe, aof, aog, jf, aoh, aoi, aoj, D1, aok, cI, aol, aom, aon, D2 int32
	var aoo, D3, rF, aop, D4, aoq, aor, aos, aot, aou, rG, aov, aow, aox, dV, rH int32
	var rI, aoy, aoz, aoA, aoB, aoC, aoD, aoE, rJ, aoF, aoG, aoH, D5, D6, rK, D7 int32
	var D8, rL, aoI, D9, aoJ, aoK, rM, aoL, aoM, rN, aoN, aoO, Ea, aoP, Eb, aoQ int32
	var Ec, Ed, aoR, aoS, aoT, aoU, aoV, aoW, rO, aoX, aoY, aoZ, Ee, ao0, Ef, b0 int32
	var rP, ao1, Eg, dW, dX, ao2, Eh, ao3, jg, ao4, ao5, ao6, ao7, ao8, jh, ao9 int32
	var apa, apb, apc, ji, rQ, rR, rS, apd, ape, apf, apg, aph, api, apj, rT, apk int32
	var apl, jj, apm, Ei, Ej, apn, apo, fP, app, apq, apr, aps, rU, rV, rW, apt int32
	var apu, Ek, apv, El, apw, Em, En, Eo, Ep, Eq, apx, apy, apz, apA, apB, apC int32
	var jk, apD, apE, apF, Er, apG, cJ, apH, apI, apJ, Es, apK, Et, rX, apL, Eu int32
	var apM, apN, apO, apP, apQ, rY, apR, apS, apT, dY, rZ, r0, apU, apV, apW, apX int32
	var apY, apZ, ap0, r1, ap1, ap2, ap3, Ev, Ew, r2, Ex, Ey, r3, ap4, Ez, ap5 int32
	var ap6, r4, ap7, ap8, r5, ap9, aqa, EA, aqb, EB, aqc, EC, ED, aqd, aqe, aqf int32
	var aqg, aqh, aqi, r6, aqj, aqk, aql, EE, aqm, EF, fQ, r7, aqn, EG, EH, aqo int32
	var EI, dZ, fR, d0, aqp, aqq, r8, aqr, aqs, aqt, aqu, aqv, r9, aqw, aqx, aqy int32
	var fS, EJ, EK, aqz, aqA, aqB, aqC, aqD, aqE, aqF, EL, aqG, EM, aqH, jl, jm int32
	var aqI, EN, sa, aqJ, aqK, cK, aqL, sb, EO, aqM, EP, EQ, aqN, aqO, aqP, aqQ int32
	var aqR, aqS, sc, aqT, aqU, aqV, ER, aqW, ES, ET, fT, aqX, jn, fU, aqY, aqZ int32
	var aq0, sd, aq1, jo, EU, jp, jq, jr, js, jt, ju, aq2, jv, aq3, aq4, aq5 int32
	var se, aq6, bl, EV, EW, EX, EY, b1, bm, bn, aq7, EZ, E0, cL, jw, d1 int32
	var d2, aq8, E1, aq9, jx, ara, arb, arc, ard, are, jy, arf, arg, arh, ari, jz int32
	var sf, sg, sh, arj, ark, arl, arm, arn, aro, arp, si, arq, arr, jA, ars, E2 int32
	var E3, art, aru, fV, arv, arw, arx, ary, sj, sk, sl, arz, arA, E4, arB, E5 int32
	var arC, E6, E7, E8, E9, Fa, arD, arE, arF, arG, arH, arI, jB, arJ, arK, arL int32
	var Fb, arM, cM, arN, arO, arP, Fc, arQ, Fd, sm, arR, Fe, arS, arT, arU, arV int32
	var arW, sn, arX, arY, arZ, d3, so, sp, ar0, ar1, ar2, ar3, ar4, ar5, ar6, sq int32
	var ar7, ar8, ar9, Ff, Fg, sr, Fh, Fi, ss, asa, Fj, asb, asc, st, asd, ase int32
	var su, asf, asg, Fk, ash, Fl, asi, Fm, Fn, asj, ask, asl, asm, asn, aso, sv int32
	var asp, asq, asr, Fo, ass, Fp, b2, sw, ast, Fq, d4, d5, asu, Fr, asv, jC int32
	var asw, asx, asy, asz, asA, jD, asB, asC, asD, asE, jE, sx, sy, sz, asF, asG int32
	var asH, asI, asJ, asK, asL, sA, asM, asN, jF, asO, Fs, Ft, asP, asQ, fW, asR int32
	var asS, asT, asU, sB, sC, sD, asV, asW, Fu, asX, Fv, asY, Fw, Fx, Fy, Fz int32
	var FA, asZ, as0, as1, as2, as3, as4, jG, as5, as6, as7, FB, as8, cN, as9, ata int32
	var atb, FC, atc, FD, sE, atd, FE, ate, atf, atg, ath, ati, sF, atj, atk, atl int32
	var d6, sG, sH, atm, atn, ato, atp, atq, atr, ats, sI, att, atu, atv, FF, FG int32
	var sJ, FH, FI, sK, atw, FJ, atx, aty, sL, atz, atA, sM, atB, atC, FK, atD int32
	var FL, atE, FM, FN, atF, atG, atH, atI, atJ, atK, sN, atL, atM, atN, FO, atO int32
	var FP, fX, sO, atP, FQ, FR, atQ, FS, d7, fY, d8, atR, atS, sP, atT, atU int32
	var atV, atW, atX, sQ, atY, atZ, at0, fZ, FT, FU, at1, at2, at3, at4, at5, at6 int32
	var at7, FV, at8, FW, at9, jH, jI, aua, FX, sR, aub, auc, cO, aud, sS, FY int32
	var aue, FZ, F0, auf, aug, auh, aui, auj, auk, sT, aul, aum, aun, F1, auo, F2 int32
	var F3, f0, aup, jJ, f1, auq, aur, aus, sU, aut, jK, F4, f2, jL, jM, jN int32
	var jO, sV, jP, jQ, f3, jR, jS, sW, sX, sY, sZ, jT, jU, s0, s1, s2 int32
	var s3, jV, jW, s4, auu, jX, auv, auw, aux, s5, auy, F5, jY, f4, jZ, j0 int32
	var j1, j2, s6, j3, j4, f5, j5, j6, s7, s8, s9, ta, j7, j8, tb, tc int32
	var td, te, j9, ka, tf, auz, kb, auA, auB, auC, tg, auD, F6, th, kc, ti int32
	var tj, tk, tl, F7, tm, tn, kd, to, tp, F8, F9, Ga, Gb, tq, tr, Gc int32
	var Gd, Ge, Gf, ts, tt, Gg, auE, ke, auF, auG, auH, Gh, Gi, Gj, Gk, Gl int32
	var Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB int32
	var GC, GD, GE, GF, GG, GH, auI, GI, aE, bo, an, aL, aM, aN, aO, a1 int32
	var aP, aQ, aR, aS, aT, a2, a3, a4, a5, aU, aV, a6, a7, a8, a9, aF int32
	var aW, ba, auJ, aa, auK, auL, auM, auN, auO, auP, auQ, auR, GJ, auS, GK, auT int32
	var GL, tu, auU, kf, GM, GN, GO, auV, auW, tv, GP, GQ, GR, GS, GT, GU int32
	var GV, kg, auX, GW, auY, auZ, au0, au1, au2, au3, au4, au5, au6, kh, GX, au7 int32
	var d9, cP, ki, cQ, cR, cS, cT, tw, cU, cV, cW, cX, bt, tx, ty, tz int32
	var tA, cY, cZ, tB, tC, tD, tE, c0, b3, tF, au8, au9, ava, avb, avc, avd int32
	var bb, ave, avf, avg, avh, avi, avj, avk, avl, avm, avn, avo, avp, aG, tG, GY int32
	var GZ, G3, G4, G5, c1, b4, b5, kj, b6, avq, avr, avs, avt, avu, avv, avw int32
	var bu, avx, avy, G6, avz, tH, bv, avA, avB, avC, avD, avE, avF, f6, kk, f7 int32
	var ea, avG, G7, avH, G8, avI, avJ, tI, avK, f8, avL, b7, avM, avN, avO, avP int32
	var avQ, avR, G9, avS, avT, kl, tJ, avU, avV, avW, avX, avY, avZ, av0, av1, Ha int32
	var tK, Hb, av2, av3, Hc, av4, av5, av6, av7, av8, av9, awa, Hd, awb, awc, awd int32
	var He, Hf, awe, bz, awf, awg, f9, awh, Hg, awi, awj, awk, tL, awl, b8, awm int32
	var c2, km, awn, Hh, Hi, awo, Hj, awp, awq, awr, aws, awt, Hk, awu, awv, kn int32
	var Hl, aww, awx, awy, awz, awA, awB, awC, Hm, awD, awE, ko, awF, Hn, tM, awG int32
	var awH, eb, awI, Ho, awJ, Hp, awK, awL, awM, awN, awO, awP, Hq, awQ, awR, awS int32
	var Hr, awT, Hs, Ht, c3, awU, kp, awV, Hu, Hv, awW, Hw, awX, awY, awZ, aw0 int32
	var aw1, Hx, aw2, aw3, kq, Hy, aw4, aw5, aw6, aw7, aw8, aw9, axa, Hz, axb, axc int32
	var kr, axd, HA, tN, axe, axf, ec, axg, HB, axh, HC, axi, axj, axk, axl, axm int32
	var axn, HD, axo, axp, axq, HE, axr, HF, HG, ed, axs, HH, ks, ga, axt, HI int32
	var HJ, axu, HK, axv, axw, axx, axy, axz, HL, axA, axB, kt, HM, axC, axD, axE int32
	var axF, axG, axH, axI, HN, axJ, axK, ku, axL, HO, tO, axM, axN, ee, axO, HP int32
	var axP, HQ, axQ, axR, axS, axT, axU, axV, HR, axW, axX, axY, HS, axZ, HT, HU int32
	var gb, ax0, HV, HW, kv, gc, ef, gd, ax1, HX, ax2, kw, ax3, ax4, ax5, ax6 int32
	var ax7, kx, ax8, ax9, aya, ayb, tP, HY, HZ, tQ, ayc, ayd, aye, ayf, ayg, ayh int32
	var ayi, tR, ayj, H0, ayk, tS, ky, ayl, aym, kz, ayn, H1, H2, ayo, ayp, ge int32
	var ayq, ayr, ays, tT, tU, ayt, ayu, H3, ayv, H4, ayw, H5, H6, H7, H8, ayx int32
	var ayy, ayz, ayA, ayB, ayC, kA, ayD, ayE, ayF, H9, ayG, Ia, kB, ayH, ayI, Ib int32
	var kC, Ic, Id, ayJ, kD, ayK, ayL, ayM, ayN, ayO, kE, ayP, ayQ, ayR, ayS, tV int32
	var Ie, If, tW, ayT, ayU, ayV, ayW, ayX, ayY, ayZ, tX, ay0, Ig, ay1, tY, kF int32
	var ay2, ay3, kG, ay4, Ih, Ii, ay5, ay6, gf, ay7, ay8, ay9, tZ, t0, aza, azb int32
	var Ij, azc, Ik, azd, Il, Im, In, Io, aze, azf, azg, azh, azi, azj, kH, azk int32
	var azl, azm, Ip, azn, Iq, t1, azo, Ir, t2, azp, azq, azr, Is, It, azs, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, azt, azu, azv, azw, azx, azy int32
	var bc, azz, azA, azB, Iu, azC, eg, azD, azE, azF, azG, azH, t3, azI, azJ, azK int32
	var azL, azM, azN, azO, azP, t4, azQ, azR, azS, azT, azU, azV, azW, azX, Iv, azY int32
	var azZ, az0, az1, az2, az3, az4, Iw, az5, az6, az7, az8, az9, aAa, aAb, Ix, kI int32
	var eh, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, aAc, ab int32
	var aAd, aAe, aAf, aAg, aAh, aAi, aAj, aAk, Iy, aAl, Iz, aAm, IA, t5, aAn, kW int32
	var IB, IC, ID, aAo, aAp, t6, IE, IF, IG, IH, II, IJ, IK, kX, aAq, IL int32
	var aAr, aAs, aAt, aAu, aAv, aAw, aAx, aAy, aAz, aAA, kY, aAB, t7, aAC, aAD, aAE int32
	var aAF, aAG, IM, aAH, aAI, gg, IN, aAJ, aAK, aAL, aAM, aAN, aAO, aAP, t8, aAQ int32
	var aAR, IO, gh, IP, aAS, aAT, IQ, aAU, aAV, aAW, aAX, t9, aAY, IR, aAZ, aA0 int32
	var IS, IT, aA1, aA2, aA3, aA4, aA5, aA6, IU, aA7, aA8, aA9, aBa, aBb, IV, ua int32
	var IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, I8, I9, aBc, ub int32
	var aBd, aBe, aBf, aBg, aBh, Ja, aBi, aBj, gi, Jb, aBk, aBl, aBm, aBn, aBo, aBp int32
	var aBq, uc, aBr, aBs, Jc, gj, Jd, aBt, aBu, Je, aBv, aBw, aBx, aBy, ud, aBz int32
	var Jf, aBA, aBB, Jg, Jh, aBC, aBD, aBE, aBF, aBG, aBH, Ji, aBI, aBJ, aBK, aBL int32
	var aBM, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, aBN, aBO, aBP, aBQ, aBR, aBS, aH, aBT, aBU, aBV int32
	var c4, aBW, ei, aBX, aBY, aBZ, Jj, Jk, Jl, aB0, ue, aB1, aB2, aB3, Jm, Jn int64
	var ej, aB4, aB5, aB6, Jo, Jp, aB7, Jq, Jr, aB8, Js, Jt, aB9, Ju, Jv, ek int64
	var aCa, aCb, aCc, Jw, Jx, aCd, Jy, Jz, aCe, JA, JB, c5, c6 int64
	_, _, _, _, _, _, _, _ = Md, MK, Nh, Qw, Q3, RA, XL, Yi
	W = 0
	JC = m.G1
	if JC == 2 {
		goto bi
	}
	bw = l0
	uf = W
	ug = W
	bL = W
	bx = W
	ar = W
	uh = W
	ap = W
	ui = W
	uj = W
	uk = W
	ae = W
	af = W
	ul = W
	um = W
bj:
	JW = m.G1
	if JW == 2 {
		goto bk
	}
	ag = W
bl:
	J3 = m.G1
	if J3 == 0 {
		goto bm
	}
	ah = uf
	Q = ug
	ai = uh
	aj = ui
	ac = uj
	F = uk
	ak = ul
	al = um
bn:
	Kb = m.G1
	uq = 0
	if base.B2i32(Kb == uq)|base.B2i32(ag == uq) != 0 {
		goto bo
	}
bp:
	Kd = m.G1
	if base.B2i32(Kd == 0)|base.B2i32(ag == 1) != 0 {
		goto bq
	}
	us = bw
br:
	Kg = m.G1
	if Kg == 0 {
		goto bs
	}
	gl = us
bt:
	Ki = m.G1
	if base.B2i32(Ki == 0)|base.B2i32(ag == 2) != 0 {
		goto bu
	}
	k7 = gl
bv:
	KP = m.G1
	if KP != 0 {
		goto bw
	}
	gq = base.B2i32(k7 == 0)
bx:
	KQ = m.G1
	if KQ == 0 {
		goto by
	}
	el = gq
bz:
	KS = m.G1
	if el != 0 {
		goto bA
	}
	uB = 1
bB:
	if uB != 0 {
		goto bC
	}
	gr = el
bD:
	KX = m.G1
	if base.B2i32(KX == 0)|base.B2i32(ag == 4) != 0 {
		goto bE
	}
	em = gr
bF:
	K0 = m.G1
	if K0 != 0 {
		goto bG
	}
	gs = base.B2i32(em != 2)
bH:
	K1 = m.G1
	if gs|K1 != 0 {
		goto bI
	}
	aI = 0
bJ:
	K5 = m.G1
	if K5 == 0 {
		goto bK
	}
	gt = gs
	gu = bx
bL:
	K6 = m.G1
	if K6 == 0 {
		goto bM
	}
	en = gt
	k9 = gu
bN:
	K7 = m.G1
	if base.B2i32(K7 == 0)|base.B2i32(ag == 6) != 0 {
		goto bO
	}
	gv = k9
bP:
	La = m.G1
	if La == 0 {
		goto bQ
	}
	la = gv
bR:
	Lb = m.G1
	if base.B2i32(Lb == 0)|base.B2i32(ag == 7) != 0 {
		goto bS
	}
	gw = en
bT:
	Le = m.G1
	if Le == 0 {
		goto bU
	}
	uH = aI
	uI = gw
bV:
	b9 = uH
	bM = uI
	ca = la
o:
	Lg = m.G1
	if Lg == 0 {
		goto bW
	}
bX:
	Lh = m.G1
	if base.B2i32(Lh == 0)|base.B2i32(ag == 8) != 0 {
		goto bY
	}
bZ:
	LE = m.G1
	if base.B2i32(LE == 0)|base.B2i32(ag == 9) != 0 {
		goto b0
	}
b1:
	NC = m.G1
	if NC == 0 {
		v6 = b9
		v7 = ah
		v8 = bM
		v9 = ca
		wa = ar
		wb = ap
		goto b2
	}
	u7 = b9
	da = bM
	gy = ca
b3:
	ND = m.G1
	if ND != 0 {
		goto b4
	}
	gz = Q + 156
b5:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(ag == 10) != 0 {
		goto b6
	}
	vh = gz
b7:
	Ob = m.G1
	if Ob == 0 {
		goto b8
	}
	bd = vh
b9:
	Od = m.G1
	if base.B2i32(Od == 0)|base.B2i32(ag == 11) != 0 {
		goto ca
	}
	db = gy
cb:
	Og = m.G1
	if base.B2i32(Og == 0)|base.B2i32(ag == 12) != 0 {
		goto cc
	}
	bN = ar
cd:
	Oj = m.G1
	if Oj != 0 {
		goto ce
	}
	eo = 1
cf:
	Ok = m.G1
	if base.B2i32(Ok == 0)|base.B2i32(ag == 13) != 0 {
		goto cg
	}
	cc = da
ch:
	On = m.G1
	if On != 0 {
		goto ci
	}
	cd = base.B2i32(cc == ac)
cj:
	Oo = m.G1
	if Oo == 0 {
		goto ck
	}
	gC = cc
	li = db
cl:
	Oq = m.G1
	if base.B2i32(Oq == 0)|base.B2i32(ag == 14) != 0 {
		goto cm
	}
	ls = bd
cn:
	O2 = m.G1
	if O2 == 0 {
		goto co
	}
cp:
	ce = ls
	cf = eo
	dd = gC
	cg = li
p:
	O3 = m.G1
	if O3 == 0 {
		goto cq
	}
cr:
	O4 = m.G1
	if base.B2i32(O4 == 0)|base.B2i32(ag == 15) != 0 {
		goto cs
	}
	gD = ce
ct:
	PB = m.G1
	if PB == 0 {
		goto cu
	}
cv:
	PC = m.G1
	if base.B2i32(PC == 0)|base.B2i32(ag == 16) != 0 {
		goto cw
	}
cx:
	PZ = m.G1
	if PZ == 0 {
		goto cy
	}
	gE = gD
	ci = cf
	lx = dd
cz:
	P3 = m.G1
	if base.B2i32(P3 == 0)|base.B2i32(ag == 17) != 0 {
		goto cA
	}
cB:
	v6 = gE
	v7 = ci
	v8 = lx
	v9 = cg
	wa = bN
	wb = cd
b2:
	wc = v6
	ep = v7
	dh = Q
	eq = v8
	er = ag
	es = v9
	et = wa
	gG = W
	eu = ai
	ev = wb
	ew = aj
	ex = ac
	cj = F
	gH = W
	gI = W
	gJ = W
	gK = W
	ey = ae
	ez = af
	gL = W
	gM = W
	gN = W
	gO = W
	eA = ak
	eB = al
	gP = W
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RV = m.G1
	if RV == 0 {
		goto cD
	}
	gQ = wc
cE:
	RW = m.G1
	if base.B2i32(RW == 0)|base.B2i32(er == 18) != 0 {
		goto cF
	}
	hK = gQ
	oX = ep
	e = dh
	hL = eq
	z = er
	e5 = es
	dp = et
	au = gG
	f = eu
	V = ev
	y = ew
	x = ex
	A = cj
	av = gH
	aw = gI
	ax = gJ
	ay = gK
	R = ey
	U = ez
	az = gL
	aA = gM
	aB = gN
	aC = gO
	B = eA
	C = eB
	aD = gP
cG:
	YJ = m.G1
	if YJ == 0 {
		goto cH
	}
	e6 = hK
	hM = oX
cI:
	yX = 1
	YL = m.G1
	if YL|hM == 0 {
		dr = e6<<(uint(yX)%32) | yX
		goto cJ
	}
	YM = m.G1
	if base.B2i32(YM == 0)|base.B2i32(z == 19) != 0 {
		goto cK
	}
	y7 = e6
cL:
	dr = y7
cJ:
	Zi = m.G1
	if Zi == 0 {
		goto cM
	}
	e7 = hM
	hP = hL
cN:
	y9 = 1
	Zj = m.G1
	if Zj|hP == 0 {
		e8 = e7<<(uint(y9)%32) | y9
		goto cO
	}
	Zk = m.G1
	if base.B2i32(Zk == 0)|base.B2i32(z == 20) != 0 {
		goto cP
	}
	zj = e7
cQ:
	e8 = zj
cO:
	ZQ = m.G1
	if ZQ == 0 {
		goto cR
	}
	e9 = hP
	hS = e5
cS:
	zl = 1
	ZR = m.G1
	if ZR|hS == 0 {
		aq = e9<<(uint(zl)%32) | zl
		goto cT
	}
	ZS = m.G1
	if base.B2i32(ZS == 0)|base.B2i32(z == 21) != 0 {
		goto cU
	}
	zv = e9
cV:
	aq = zv
cT:
	aao = m.G1
	if aao == 0 {
		goto cW
	}
	fa = hS
	am = dp
cX:
	zx = 1
	aap = m.G1
	if aap|am == 0 {
		Y = fa<<(uint(zx)%32) | zx
		goto cY
	}
	aaq = m.G1
	if base.B2i32(aaq == 0)|base.B2i32(z == 22) != 0 {
		goto cZ
	}
	zH = fa
c0:
	Y = zH
cY:
	aaW = m.G1
	if aaW == 0 {
		goto c1
	}
	hX = dr
	fb = e8
c2:
	aaX = m.G1
	if base.B2i32(aaX == 0)|base.B2i32(z == 23) != 0 {
		goto c3
	}
	zI = hX
c4:
	aa0 = m.G1
	if aa0 == 0 {
		goto c5
	}
	as = zI
	aJ = fb
c6:
	aa2 = m.G1
	if aa2 == 0 {
		goto c7
	}
	fc = aJ
	hY = aq
c8:
	zL = 1
	aa3 = m.G1
	if aa3|hY == 0 {
		o7 = fc<<(uint(zL)%32) | zL
		goto c9
	}
	aa4 = m.G1
	if base.B2i32(aa4 == 0)|base.B2i32(z == 24) != 0 {
		goto da
	}
	zV = fc
db:
	o7 = zV
c9:
	abB = m.G1
	if abB == 0 {
		goto dc
	}
	h1 = o7
	fe = hY
dd:
	abC = m.G1
	if base.B2i32(abC == 0)|base.B2i32(z == 25) != 0 {
		goto de
	}
	o8 = h1
df:
	abF = m.G1
	if abF == 0 {
		aE = as
		bo = o8
		an = e
		aL = fe
		aM = z
		aN = Y
		aO = am
		a1 = au
		aP = f
		aQ = V
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = R
		aV = U
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	o9 = o8
	h2 = fe
dg:
	abG = m.G1
	if base.B2i32(abG == 0)|base.B2i32(z == 26) != 0 {
		goto dh
	}
	ao = am
di:
	acr = m.G1
	if acr == 0 {
		goto dj
	}
	dw = as
	h9 = o9
dk:
	acs = m.G1
	if acs == 0 {
		goto dl
	}
	fj = h9
	ia = h2
dm:
	act = m.G1
	if act|ia == 0 {
		goto dn
	}
	acu = m.G1
	if base.B2i32(acu == 0)|base.B2i32(z == 27) != 0 {
		goto do
	}
	Al = fj
dp:
	ac1 = m.G1
	if ac1 == 0 {
		goto dq
	}
	Am = dw
dr:
	pn = Am
	dx = Al
ds:
	ac3 = m.G1
	if ac3 == 0 {
		goto dt
	}
	fl = pn
	dy = ia
du:
	Ao = 1
	ac4 = m.G1
	if ac4|dy == 0 {
		pt = fl<<(uint(Ao)%32) | Ao
		goto dv
	}
	ac5 = m.G1
	if base.B2i32(ac5 == 0)|base.B2i32(z == 28) != 0 {
		goto dw
	}
	Ay = fl
dx:
	pt = Ay
dv:
	adC = m.G1
	if adC == 0 {
		goto dy
	}
	fn = pt
dz:
	adD = m.G1
	if base.B2i32(adD == 0)|base.B2i32(z == 29) != 0 {
		goto dA
	}
	pu = V
dB:
	adG = m.G1
	if adG == 0 {
		AN = fn
		AO = dx
		im = dy
		aX = pu
		goto dC
	}
	pv = fn
	pw = dx
	px = dy
	py = pu
dD:
	adH = m.G1
	if base.B2i32(adH == 0)|base.B2i32(z == 30) != 0 {
		goto dE
	}
	AM = py
dF:
	AN = pv
	AO = pw
	im = px
	aX = AM
dC:
	aes = m.G1
	if aes == 0 {
		goto dG
	}
	dA = AN
	in = AO
dH:
	aet = m.G1
	if aet == 0 {
		goto dI
	}
	AR = in
	aZ = U
dJ:
	aY = dA
	AS = AR
	AT = im
	AU = Y
	AV = R
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aeu = m.G1
	if aeu == 0 {
		goto dL
	}
	cs = AS
	ip = AT
	dB = AU
	dC = AV
dM:
	aev = m.G1
	if dC&base.B2i32(aev == 0) != 0 {
		bs = ip
		pY = dB
		goto v
	}
	aew = m.G1
	if base.B2i32(aew == 0)|base.B2i32(z == 31) != 0 {
		goto dN
	}
	ct = ip
dO:
	afa = m.G1
	if base.B2i32(afa == 0)|base.B2i32(z == 32) != 0 {
		goto dP
	}
	A8 = dB
dQ:
	afd = m.G1
	if afd == 0 {
		goto dR
	}
	pO = A8
dS:
	afe = m.G1
	if base.B2i32(afe == 0)|base.B2i32(z == 33) != 0 {
		goto dT
	}
	Bl = ct
dU:
	bs = Bl
	pY = pO
v:
	afQ = m.G1
	if afQ == 0 {
		goto dV
	}
	dE = pY
	by = dC
dW:
	afR = m.G1
	if by&base.B2i32(afR == 0) != 0 {
		fu = cs
		dG = dE
		goto w
	}
	afS = m.G1
	if base.B2i32(afS == 0)|base.B2i32(z == 34) != 0 {
		goto dX
	}
	cu = cs
dY:
	agw = m.G1
	if base.B2i32(agw == 0)|base.B2i32(z == 35) != 0 {
		goto dZ
	}
	Bx = dE
d0:
	agz = m.G1
	if agz == 0 {
		goto d1
	}
	p6 = Bx
d2:
	agA = m.G1
	if base.B2i32(agA == 0)|base.B2i32(z == 36) != 0 {
		goto d3
	}
	BK = cu
d4:
	fu = BK
	dG = p6
w:
	ahc = m.G1
	if ahc == 0 {
		goto d5
	}
d6:
	ahd = m.G1
	if base.B2i32(ahd == 0)|base.B2i32(z == 37) != 0 {
		goto d7
	}
	iA = fu
d8:
	ahg = m.G1
	if base.B2i32(ahg == 0)|base.B2i32(z == 38) != 0 {
		goto d9
	}
	BL = iA
ea:
	ahj = m.G1
	if ahj == 0 {
		goto eb
	}
	BN = aY
	BO = BL
ec:
	qg = BN
	qh = BO
	qi = bs
	fv = dG
	fw = by
	fx = aZ
x:
	ahk = m.G1
	if ahk == 0 {
		goto ed
	}
	iC = qg
	iD = qh
	fy = qi
ee:
	ahm = m.G1
	if base.B2i32(ahm == 0)|base.B2i32(z == 39) != 0 {
		goto ef
	}
	qj = iD
eg:
	ahp = m.G1
	if ahp == 0 {
		aE = iC
		bo = qj
		an = e
		aL = fy
		aM = z
		aN = fv
		aO = ao
		a1 = au
		aP = f
		aQ = aX
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = fw
		aV = fx
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	BQ = iC
	BR = qj
	BS = fy
	iE = fv
	iF = ao
	iG = aX
	iH = fw
	iI = fx
eh:
	ahq = m.G1
	if ahq == 0 {
		goto ei
	}
	iJ = BQ
	iK = BR
	fz = BS
ej:
	ahs = m.G1
	if base.B2i32(ahs == 0)|base.B2i32(z == 40) != 0 {
		goto ek
	}
	qk = iK
el:
	ahv = m.G1
	if ahv == 0 {
		aE = iJ
		bo = qk
		an = e
		aL = fz
		aM = z
		aN = iE
		aO = iF
		a1 = au
		aP = f
		aQ = iG
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = iH
		aV = iI
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	cv = iJ
	BU = qk
	fA = fz
	cw = iE
	cx = iF
	cy = iG
	cz = iH
	cA = iI
em:
	ahw = m.G1
	if ahw == 0 {
		goto en
	}
	fB = BU
eo:
	ahy = m.G1
	if ahy|fB == 0 {
		goto ep
	}
	ahz = m.G1
	if base.B2i32(ahz == 0)|base.B2i32(z == 41) != 0 {
		goto eq
	}
	cB = fB
er:
	aid = m.G1
	if base.B2i32(aid == 0)|base.B2i32(z == 42) != 0 {
		goto es
	}
	B5 = fA
et:
	aig = m.G1
	if aig == 0 {
		goto eu
	}
	qs = B5
ev:
	aih = m.G1
	if base.B2i32(aih == 0)|base.B2i32(z == 43) != 0 {
		goto ew
	}
	Ci = cB
ex:
	iQ = Ci
	qC = qs
y:
	aiT = m.G1
	if aiT == 0 {
		goto ey
	}
	iR = iQ
	fD = qC
ez:
	aiU = m.G1
	if base.B2i32(aiU == 0)|base.B2i32(z == 44) != 0 {
		goto eA
	}
	qD = iR
eB:
	aiX = m.G1
	if aiX == 0 {
		aE = cv
		bo = qD
		an = e
		aL = fD
		aM = z
		aN = cw
		aO = cx
		a1 = au
		aP = f
		aQ = cy
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = cz
		aV = cA
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	aK = cv
	Cj = qD
	Ck = fD
	qE = cw
	fE = cx
	fF = cy
	bg = cz
	bh = cA
eC:
	aiY = m.G1
	if aiY == 0 {
		goto eD
	}
	fG = Cj
	dI = Ck
eE:
	ai1 = m.G1
	if base.B2i32(ai1 == 0)|base.B2i32(z == 45) != 0 {
		goto eF
	}
	cC = qE
eG:
	ajz = m.G1
	if base.B2i32(ajz == 0)|base.B2i32(z == 46) != 0 {
		goto eH
	}
	Cr = fG
eI:
	ajC = m.G1
	ajD = m.G1
	if ajD != 0 {
		goto eJ
	}
	iV = base.B2i32(f == 0)
eK:
	if iV != 0 {
		goto eL
	}
	Cs = 1
eM:
	if Cs != 0 {
		goto eN
	}
	a0 = cC
eO:
	akg = m.G1
	if akg == 0 {
		goto eP
	}
	cD = iV
	iW = dI
	dK = fE
	dL = fF
eQ:
	akh = m.G1
	if dL != 0 {
		goto eR
	}
	CH = 1
eS:
	if CH == 0 {
		bY = iW
		q9 = dK
		goto z
	}
	aki = m.G1
	if base.B2i32(aki == 0)|base.B2i32(z == 48) != 0 {
		goto eT
	}
	cE = iW
eU:
	akW = m.G1
	if base.B2i32(akW == 0)|base.B2i32(z == 49) != 0 {
		goto eV
	}
	CS = dK
eW:
	akZ = m.G1
	if akZ == 0 {
		goto eX
	}
	qZ = CS
eY:
	ak0 = m.G1
	if base.B2i32(ak0 == 0)|base.B2i32(z == 50) != 0 {
		goto eZ
	}
	C5 = cE
e0:
	bY = C5
	q9 = qZ
z:
	alC = m.G1
	if alC == 0 {
		goto e1
	}
	dN = q9
	dO = dL
e2:
	alD = m.G1
	if dO != 0 {
		goto e3
	}
	C7 = 1
e4:
	if C7 == 0 {
		fJ = cD
		rr = dN
		goto A
	}
	alE = m.G1
	if base.B2i32(alE == 0)|base.B2i32(z == 51) != 0 {
		goto e5
	}
	cF = cD
e6:
	ami = m.G1
	if base.B2i32(ami == 0)|base.B2i32(z == 52) != 0 {
		goto e7
	}
	Di = dN
e8:
	aml = m.G1
	if aml == 0 {
		goto e9
	}
	rh = Di
fa:
	amm = m.G1
	if base.B2i32(amm == 0)|base.B2i32(z == 53) != 0 {
		goto fb
	}
	Dv = cF
fc:
	fJ = Dv
	rr = rh
A:
	amY = m.G1
	if amY == 0 {
		goto fd
	}
	dQ = rr
	fK = dO
	dR = bg
	dS = bh
fe:
	am1 = m.G1
	if am1|dR != 0 {
		goto ff
	}
	DK = 1
	fM = fK<<(uint(DK)%32) | DK
fg:
	anA = m.G1
	if anA == 0 {
		goto fh
	}
	i9 = fJ
	fN = bY
fi:
	anB = m.G1
	if base.B2i32(anB == 0)|base.B2i32(z == 55) != 0 {
		goto fj
	}
	rx = i9
fk:
	anE = m.G1
	if anE == 0 {
		aE = aK
		bo = rx
		an = e
		aL = fN
		aM = z
		aN = a0
		aO = dQ
		a1 = au
		aP = f
		aQ = fM
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = dR
		aV = dS
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	bi = aK
	DL = rx
	DM = fN
	DN = a0
	DO = dQ
	bZ = fM
	bj = dR
	bk = dS
fl:
	anF = m.G1
	if anF == 0 {
		goto fm
	}
	cH = DL
	ja = DM
	dT = DN
	dU = DO
fn:
	anG = m.G1
	if dU != 0 {
		goto fo
	}
	DR = 1
fp:
	if DR == 0 {
		b0 = ja
		rP = dT
		goto B
	}
	anH = m.G1
	if base.B2i32(anH == 0)|base.B2i32(z == 56) != 0 {
		goto fq
	}
	cI = ja
fr:
	aol = m.G1
	if base.B2i32(aol == 0)|base.B2i32(z == 57) != 0 {
		goto fs
	}
	D2 = dT
ft:
	aoo = m.G1
	if aoo == 0 {
		goto fu
	}
	rF = D2
fv:
	aop = m.G1
	if base.B2i32(aop == 0)|base.B2i32(z == 58) != 0 {
		goto fw
	}
	Ef = cI
fx:
	b0 = Ef
	rP = rF
B:
	ao1 = m.G1
	if ao1 == 0 {
		goto fy
	}
	dW = rP
	dX = dU
fz:
	ao2 = m.G1
	if dX != 0 {
		goto fA
	}
	Eh = 1
fB:
	if Eh == 0 {
		fQ = cH
		r7 = dW
		goto C
	}
	ao3 = m.G1
	if base.B2i32(ao3 == 0)|base.B2i32(z == 59) != 0 {
		goto fC
	}
	cJ = cH
fD:
	apH = m.G1
	if base.B2i32(apH == 0)|base.B2i32(z == 60) != 0 {
		goto fE
	}
	Es = dW
fF:
	apK = m.G1
	if apK == 0 {
		goto fG
	}
	rX = Es
fH:
	apL = m.G1
	if base.B2i32(apL == 0)|base.B2i32(z == 61) != 0 {
		goto fI
	}
	EF = cJ
fJ:
	fQ = EF
	r7 = rX
C:
	aqn = m.G1
	if aqn == 0 {
		goto fK
	}
	dZ = r7
	fR = dX
	d0 = bZ
fL:
	aqp = m.G1
	if aqp|d0 != 0 {
		goto fM
	}
	ET = 1
	fT = fR<<(uint(ET)%32) | ET
fN:
	aqX = m.G1
	if aqX == 0 {
		goto fO
	}
	jn = fQ
	fU = b0
fP:
	aqY = m.G1
	if base.B2i32(aqY == 0)|base.B2i32(z == 63) != 0 {
		goto fQ
	}
	sd = jn
fR:
	aq1 = m.G1
	if aq1 == 0 {
		aE = bi
		bo = sd
		an = e
		aL = fU
		aM = z
		aN = dZ
		aO = fT
		a1 = au
		aP = f
		aQ = d0
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = bj
		aV = bk
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	jo = bi
	EU = sd
	jp = fU
	jq = dZ
	jr = fT
	js = d0
	jt = bj
	ju = bk
fS:
	aq2 = m.G1
	if aq2 != 0 {
		goto fT
	}
	jv = e + 96
fU:
	aq3 = m.G1
	if base.B2i32(aq3 == 0)|base.B2i32(z == 64) != 0 {
		goto fV
	}
	se = jv
fW:
	aq6 = m.G1
	if aq6 == 0 {
		aE = jo
		bo = se
		an = e
		aL = jp
		aM = z
		aN = jq
		aO = jr
		a1 = au
		aP = f
		aQ = js
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = jt
		aV = ju
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	bl = jo
	EV = se
	EW = jp
	EX = jq
	EY = jr
	b1 = js
	bm = jt
	bn = ju
fX:
	aq7 = m.G1
	if aq7 == 0 {
		goto fY
	}
	cL = EV
	jw = EW
	d1 = EX
	d2 = EY
fZ:
	aq8 = m.G1
	if d2 != 0 {
		goto f0
	}
	E1 = 1
f1:
	if E1 == 0 {
		b2 = jw
		sw = d1
		goto D
	}
	aq9 = m.G1
	if base.B2i32(aq9 == 0)|base.B2i32(z == 65) != 0 {
		goto f2
	}
	cM = jw
f3:
	arN = m.G1
	if base.B2i32(arN == 0)|base.B2i32(z == 66) != 0 {
		goto f4
	}
	Fc = d1
f5:
	arQ = m.G1
	if arQ == 0 {
		goto f6
	}
	sm = Fc
f7:
	arR = m.G1
	if base.B2i32(arR == 0)|base.B2i32(z == 67) != 0 {
		goto f8
	}
	Fp = cM
f9:
	b2 = Fp
	sw = sm
D:
	ast = m.G1
	if ast == 0 {
		goto ga
	}
	d4 = sw
	d5 = d2
gb:
	asu = m.G1
	if d5 != 0 {
		goto gc
	}
	Fr = 1
gd:
	if Fr == 0 {
		fX = cL
		sO = d4
		goto E
	}
	asv = m.G1
	if base.B2i32(asv == 0)|base.B2i32(z == 68) != 0 {
		goto ge
	}
	cN = cL
gf:
	as9 = m.G1
	if base.B2i32(as9 == 0)|base.B2i32(z == 69) != 0 {
		goto gg
	}
	FC = d4
gh:
	atc = m.G1
	if atc == 0 {
		goto gi
	}
	sE = FC
gj:
	atd = m.G1
	if base.B2i32(atd == 0)|base.B2i32(z == 70) != 0 {
		goto gk
	}
	FP = cN
gl:
	fX = FP
	sO = sE
E:
	atP = m.G1
	if atP == 0 {
		goto gm
	}
	d7 = sO
	fY = d5
	d8 = b1
gn:
	atR = m.G1
	if atR|d8 != 0 {
		goto gp
	}
	F3 = 1
	f0 = fY<<(uint(F3)%32) | F3
gq:
	aup = m.G1
	if aup == 0 {
		goto gr
	}
	jJ = fX
	f1 = b2
gs:
	auq = m.G1
	if base.B2i32(auq == 0)|base.B2i32(z == 72) != 0 {
		goto gt
	}
	sU = jJ
gu:
	aut = m.G1
	if aut == 0 {
		aE = bl
		bo = sU
		an = e
		aL = f1
		aM = z
		aN = d7
		aO = f0
		a1 = au
		aP = f
		aQ = d8
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = bm
		aV = bn
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	jK = bl
	F4 = sU
	f2 = e
	jL = f1
	jM = z
	jN = d7
	jO = f0
	sV = au
	jP = f
	jQ = d8
	f3 = y
	jR = x
	jS = A
	sW = av
	sX = aw
	sY = ax
	sZ = ay
	jT = bm
	jU = bn
	s0 = az
	s1 = aA
	s2 = aB
	s3 = aC
	jV = B
	jW = C
	s4 = aD
gv:
	auu = m.G1
	if auu != 0 {
		goto gw
	}
	jX = f2 + 96
gx:
	auv = m.G1
	if base.B2i32(auv == 0)|base.B2i32(jM == 73) != 0 {
		goto gy
	}
	s5 = jX
gz:
	auy = m.G1
	if auy == 0 {
		aE = jK
		bo = s5
		an = f2
		aL = jL
		aM = jM
		aN = jN
		aO = jO
		a1 = sV
		aP = jP
		aQ = jQ
		aR = f3
		aS = jR
		aT = jS
		a2 = sW
		a3 = sX
		a4 = sY
		a5 = sZ
		aU = jT
		aV = jU
		a6 = s0
		a7 = s1
		a8 = s2
		a9 = s3
		aF = jV
		aW = jW
		ba = s4
		goto d
	}
	F5 = jK
	jY = s5
	f4 = f2
	jZ = jL
	j0 = jM
	j1 = jN
	j2 = jO
	s6 = sV
	j3 = jP
	j4 = jQ
	f5 = f3
	j5 = jR
	j6 = jS
	s7 = sW
	s8 = sX
	s9 = sY
	ta = sZ
	j7 = jT
	j8 = jU
	tb = s0
	tc = s1
	td = s2
	te = s3
	j9 = jV
	ka = jW
	tf = s4
gA:
	auz = m.G1
	if auz != 0 {
		goto gB
	}
	kb = f4 + 96
gC:
	auA = m.G1
	if base.B2i32(auA == 0)|base.B2i32(j0 == 74) != 0 {
		goto gD
	}
	tg = kb
gE:
	auD = m.G1
	if auD == 0 {
		Gi = tg
		Gj = jY
		Gk = f4
		Gl = jZ
		Gm = j0
		Gn = j1
		Go = j2
		Gp = s6
		Gq = j3
		Gr = j4
		Gs = f5
		Gt = j5
		Gu = j6
		Gv = s7
		Gw = s8
		Gx = s9
		Gy = ta
		Gz = j7
		GA = j8
		GB = tb
		GC = tc
		GD = td
		GE = te
		GF = j9
		GG = ka
		GH = tf
		goto gF
	}
	F6 = tg
	th = jY
	kc = f4
	ti = jZ
	tj = j0
	tk = j1
	tl = j2
	F7 = s6
	tm = j3
	tn = j4
	kd = f5
	to = j5
	tp = j6
	F8 = s7
	F9 = s8
	Ga = s9
	Gb = ta
	tq = j7
	tr = j8
	Gc = tb
	Gd = tc
	Ge = td
	Gf = te
	ts = j9
	tt = ka
	Gg = tf
gG:
	auE = m.G1
	if auE != 0 {
		goto gH
	}
	ke = kc + 96
gI:
	auF = m.G1
	if base.B2i32(auF == 0)|base.B2i32(tj == 75) != 0 {
		goto gJ
	}
	Gh = ke
gK:
	Gi = Gh
	Gj = th
	Gk = kc
	Gl = ti
	Gm = tj
	Gn = tk
	Go = tl
	Gp = F7
	Gq = tm
	Gr = tn
	Gs = kd
	Gt = to
	Gu = tp
	Gv = F8
	Gw = F9
	Gx = Ga
	Gy = Gb
	Gz = tq
	GA = tr
	GB = Gc
	GC = Gd
	GD = Ge
	GE = Gf
	GF = ts
	GG = tt
	GH = Gg
gF:
	auI = m.G1
	if auI != 0 {
		goto gL
	}
	GI = 0
gM:
	aE = GI
	bo = Gj
	an = Gk
	aL = Gl
	aM = Gm
	aN = Gn
	aO = Go
	a1 = Gp
	aP = Gq
	aQ = Gr
	aR = Gs
	aS = Gt
	aT = Gu
	a2 = Gv
	a3 = Gw
	a4 = Gx
	a5 = Gy
	aU = Gz
	aV = GA
	a6 = GB
	a7 = GC
	a8 = GD
	a9 = GE
	aF = GF
	aW = GG
	ba = GH
d:
	auJ = m.G1
	if auJ != 0 {
		goto gN
	}
	aa = an + 100
gO:
	auK = m.G1
	if base.B2i32(auK == 0)|base.B2i32(aM == 76) != 0 {
		goto gP
	}
gQ:
	au6 = m.G1
	if au6 == 0 {
		goto gR
	}
	GX = aa
gS:
	au7 = m.G1
	if au7 == 0 {
		goto gT
	}
	d9 = aE
	cP = GX
	ki = an
	cQ = aL
	cR = aM
	cS = aN
	cT = aO
	tw = a1
	cU = aP
	cV = aQ
	cW = aR
	cX = aS
	bt = aT
	tx = a2
	ty = a3
	tz = a4
	tA = a5
	cY = aU
	cZ = aV
	tB = a6
	tC = a7
	tD = a8
	tE = a9
	c0 = aF
	b3 = aW
	tF = ba
F:
	au8 = m.G1
	if base.B2i32(au8 == 0)|base.B2i32(cR == 77) != 0 {
		goto gU
	}
	eg = ki
gV:
	azD = m.G1
	if base.B2i32(azD == 0)|base.B2i32(cR == 78) != 0 {
		goto gW
	}
gX:
	azF = m.G1
	if base.B2i32(azF == 0)|base.B2i32(cR == 79) != 0 {
		goto gY
	}
	t3 = d9
gZ:
	azI = m.G1
	if base.B2i32(azI == 0)|base.B2i32(cR == 80) != 0 {
		goto g0
	}
g1:
	aAb = m.G1
	if aAb == 0 {
		goto g2
	}
	Ix = t3
	kI = cP
	eh = eg
	kJ = cQ
	kK = cR
	kL = cS
	kM = cT
	kN = cU
	kO = cV
	kP = cW
	kQ = cX
	kR = bt
	kS = cY
	kT = cZ
	kU = c0
	kV = b3
g3:
	aAc = m.G1
	if aAc != 0 {
		goto g4
	}
	ab = eh + 100
g5:
	aAd = m.G1
	if base.B2i32(aAd == 0)|base.B2i32(kK == 81) != 0 {
		goto g6
	}
g7:
	aAz = m.G1
	if aAz == 0 {
		goto g8
	}
	kY = ab
g9:
	aAB = m.G1
	if base.B2i32(aAB == 0)|base.B2i32(kK == 82) != 0 {
		goto ha
	}
hb:
	aBb = m.G1
	if aBb == 0 {
		goto hc
	}
	IV = kY
	ua = kI
	IW = eh
	IX = kJ
	IY = kK
	IZ = kL
	I0 = kM
	I1 = kN
	I2 = kO
	I3 = kP
	I4 = kQ
	I5 = kR
	I6 = kS
	I7 = kT
	I8 = kU
	I9 = kV
hd:
	aBc = m.G1
	if base.B2i32(aBc == 0)|base.B2i32(IY == 83) != 0 {
		goto he
	}
hf:
	aBM = m.G1
	if aBM == 0 {
		goto hg
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	JD = m.G2
	JE = m.G2
	JF = *(*int32)(unsafe.Add(a, uint32(JE)))
	*(*int32)(unsafe.Add(a, uint32(JD))) = JF - 60
	JG = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(JG)))
	JH = *(*int32)(unsafe.Add(a, uint32(at)))
	JI = *(*int32)(unsafe.Add(a, uint32(at)+8))
	JJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	JK = *(*int32)(unsafe.Add(a, uint32(at)+16))
	JL = *(*int32)(unsafe.Add(a, uint32(at)+20))
	JM = *(*int32)(unsafe.Add(a, uint32(at)+24))
	JN = *(*int32)(unsafe.Add(a, uint32(at)+28))
	JO = *(*int32)(unsafe.Add(a, uint32(at)+32))
	JP = *(*int32)(unsafe.Add(a, uint32(at)+36))
	JQ = *(*int32)(unsafe.Add(a, uint32(at)+40))
	JR = *(*int32)(unsafe.Add(a, uint32(at)+44))
	JS = *(*int32)(unsafe.Add(a, uint32(at)+48))
	JT = *(*int32)(unsafe.Add(a, uint32(at)+52))
	JU = *(*int32)(unsafe.Add(a, uint32(at)+56))
	JV = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bw = JH
	uf = JV
	ug = JI
	bL = JJ
	bx = JK
	ar = JL
	uh = JM
	ap = JN
	ui = JO
	uj = JP
	uk = JQ
	ae = JR
	af = JS
	ul = JT
	um = JU
	goto bj
a:
	aBN = m.G2
	aBO = *(*int32)(unsafe.Add(a, uint32(aBN)))
	*(*int32)(unsafe.Add(a, uint32(aBO))) = w
	aBP = m.G2
	aBQ = m.G2
	aBR = *(*int32)(unsafe.Add(a, uint32(aBQ)))
	*(*int32)(unsafe.Add(a, uint32(aBP))) = aBR + 4
	aBS = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aBS)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = g
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(aH)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(aH)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(aH)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(aH)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(aH)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(aH)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = v
	aBT = m.G2
	aBU = m.G2
	aBV = *(*int32)(unsafe.Add(a, uint32(aBU)))
	*(*int32)(unsafe.Add(a, uint32(aBT))) = aBV + 60
	m.StepsLeft = b
	return 0
bk:
	JX = m.G2
	JY = m.G2
	JZ = *(*int32)(unsafe.Add(a, uint32(JY)))
	*(*int32)(unsafe.Add(a, uint32(JX))) = JZ - 4
	J0 = m.G2
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
	ag = J2
	goto bl
bm:
	J4 = m.G0
	gk = J4 - 160
	m.G0 = gk
	J5 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	J6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	J7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	un = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(gk)+156)) = un
	J8 = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	*(*int32)(unsafe.Add(a, uint32(gk)+96)) = 0
	kZ = *(*int32)(unsafe.Add(a, _consts[21]))
	if kZ != 0 {
		k1 = kZ
		goto G
	}
	uo = *(*int32)(unsafe.Add(a, _consts[22]))
	if uo < 0 {
		k1 = kZ
		goto G
	}
	up = uo & 16777215
	J9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if up < J9 {
		goto hh
	}
	k0 = 0
hi:
	*(*int32)(unsafe.Add(a, _consts[21])) = k0
	k1 = k0
G:
	ah = un
	Q = gk
	ai = k1
	aj = J5
	ac = 1
	F = J7
	ak = J6
	al = J8
	goto bn
hh:
	Ka = *(*int32)(unsafe.Add(a, uint32(up<<4)+uint32(_consts[24])))
	k0 = Ka
	goto hi
bo:
	m.StepsLeft = b - 1
	Fn208(m, F)
	a = m.M
	b = m.StepsLeft
	Kc = m.G1
	if Kc == 1 {
		g = bw
		h = ah
		i = Q
		j = bL
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 0
		goto a
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Ke = Fn207(m, F)
	a = m.M
	b = m.StepsLeft
	ur = 1
	Kf = m.G1
	if Kf == ur {
		g = bw
		h = ah
		i = Q
		j = bL
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = ur
		goto a
	}
	us = Ke
	goto br
bs:
	Kh = *(*int32)(unsafe.Add(a, _consts[25]))
	gl = Kh
	goto bt
bu:
	k2 = 0
	Kj = m.G1
	if Kj == 2 {
		goto hj
	}
	k3 = ah
	gn = gl
	ut = k2
	uu = k2
hk:
	Ks = m.G1
	if Ks == 2 {
		goto hl
	}
	uv = k2
hm:
	Kz = m.G1
	if Kz == 0 {
		goto hn
	}
	k5 = ut
	k6 = uu
ho:
	KB = m.G1
	ux = 0
	if base.B2i32(KB == ux)|base.B2i32(uv == ux) != 0 {
		goto hp
	}
	uz = gn
hq:
	KE = m.G1
	if KE == 0 {
		goto hr
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	KO = m.G1
	if KO == 1 {
		g = gl
		h = ah
		i = Q
		j = bL
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 2
		goto a
	}
	k7 = uA
	goto bv
hj:
	Kk = m.G2
	Kl = m.G2
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)))
	*(*int32)(unsafe.Add(a, uint32(Kk))) = Km - 16
	Kn = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(Kn)))
	Ko = *(*int32)(unsafe.Add(a, uint32(gm)))
	Kp = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	Kq = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	Kr = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	k3 = Ko
	gn = Kp
	ut = Kr
	uu = Kq
	goto hk
hs:
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	*(*int32)(unsafe.Add(a, uint32(KG))) = uy
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ + 4
	KK = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(KK)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = k3
	*(*int32)(unsafe.Add(a, uint32(gp)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = k6
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = k5
	KL = m.G2
	KM = m.G2
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	*(*int32)(unsafe.Add(a, uint32(KL))) = KN + 16
	uA = 0
	goto H
hl:
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv - 4
	Kw = m.G2
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)))
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)))
	uv = Ky
	goto hm
hn:
	KA = m.G0
	k4 = KA - 16
	m.G0 = k4
	uw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k4)+12)) = uw
	k5 = uw
	k6 = k4
	goto ho
hp:
	uy = 0
	m.StepsLeft = b - 1
	KC = Fn8526(m, k5, k3, gn, uy)
	a = m.M
	b = m.StepsLeft
	KD = m.G1
	if KD == 1 {
		goto hs
	}
	uz = KC
	goto hq
hr:
	m.G0 = k6 + 16
	uA = uz
	goto H
bw:
	gq = k7
	goto bx
by:
	if gq != 0 {
		u7 = gq
		da = bL
		gy = bx
		goto b3
	}
	KR = *(*int32)(unsafe.Add(a, _consts[26]))
	el = KR
	goto bz
bA:
	uB = KS
	goto bB
bC:
	KT = m.G1
	if base.B2i32(KT == 0)|base.B2i32(ag == 3) != 0 {
		goto ht
	}
	k8 = el
hu:
	KW = m.G1
	if KW == 0 {
		goto hv
	}
hw:
	gr = k8
	goto bD
ht:
	m.StepsLeft = b - 1
	KU = Fn7829(m, 16860361, 17)
	a = m.M
	b = m.StepsLeft
	KV = m.G1
	if KV == 1 {
		g = el
		h = ah
		i = Q
		j = bL
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 3
		goto a
	}
	k8 = KU
	goto hu
hv:
	*(*int32)(unsafe.Add(a, _consts[26])) = k8
	goto hw
bE:
	uC = 0
	m.StepsLeft = b - 1
	KY = Fn8516(m, ah, gr, uC, uC)
	a = m.M
	b = m.StepsLeft
	KZ = m.G1
	if KZ == 1 {
		g = gr
		h = ah
		i = Q
		j = bL
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 4
		goto a
	}
	em = KY
	goto bF
bG:
	gs = bL
	goto bH
bI:
	K2 = m.G1
	if base.B2i32(K2 == 0)|base.B2i32(ag == 5) != 0 {
		goto hx
	}
	uD = em
hy:
	aI = uD
	goto bJ
hx:
	m.StepsLeft = b - 1
	K3 = Fn3460(m, em)
	a = m.M
	b = m.StepsLeft
	K4 = m.G1
	if K4 == 1 {
		g = em
		h = ah
		i = Q
		j = gs
		k = bx
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 5
		goto a
	}
	uD = K3
	goto hy
bK:
	gt = 1
	gu = base.B2i32(aI == 2)
	goto bL
bM:
	if gu != 0 {
		b9 = aI
		bM = gt
		ca = gu
		goto o
	}
	uE = base.B2i32(aI == ac)
	if aI == ac {
		b9 = aI
		bM = gt
		ca = uE
		goto o
	}
	en = 2
	k9 = uE
	goto bN
bO:
	m.StepsLeft = b - 1
	K8 = Fn3463(m, 16927999)
	a = m.M
	b = m.StepsLeft
	K9 = m.G1
	if K9 == 1 {
		g = aI
		h = ah
		i = Q
		j = en
		k = k9
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 6
		goto a
	}
	gv = K8
	goto bP
bQ:
	uF = base.B2i32(aI == gv)
	if aI == gv {
		b9 = aI
		bM = en
		ca = uF
		goto o
	}
	la = uF
	goto bR
bS:
	m.StepsLeft = b - 1
	Lc = Fn3463(m, 16932495)
	a = m.M
	b = m.StepsLeft
	Ld = m.G1
	if Ld == 1 {
		g = aI
		h = ah
		i = Q
		j = en
		k = la
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 7
		goto a
	}
	gw = Lc
	goto bT
bU:
	Lf = base.B2i32(aI == gw)
	if aI == gw {
		goto hz
	}
	uG = 0
hA:
	uH = Lf
	uI = uG
	goto bV
hz:
	uG = 3
	goto hA
bW:
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = ah
	goto bX
bY:
	uJ = 0
	Li = m.G1
	if Li == 2 {
		goto hB
	}
	lb = uJ
hC:
	Lp = m.G1
	Lq = m.G1
	if Lq != 0 {
		goto hD
	}
	uK = base.B2i32(F == 0)
hE:
	if Lp|uK == 0 {
		goto hF
	}
	Ls = m.G1
	uL = 0
	if base.B2i32(Ls == uL)|base.B2i32(lb == uL) != 0 {
		goto hG
	}
hH:
	Lu = m.G1
	if Lu == 0 {
		goto hI
	}
hJ:
	Lv = m.G1
	if base.B2i32(Lv == 0)|base.B2i32(lb == 1) != 0 {
		goto hK
	}
hL:
	Lx = m.G1
	if Lx == 0 {
		goto hM
	}
I:
	LD = m.G1
	if LD == 1 {
		g = b9
		h = ah
		i = Q
		j = bM
		k = ca
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 8
		goto a
	}
	goto bZ
J:
	Ly = m.G2
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)))
	*(*int32)(unsafe.Add(a, uint32(Lz))) = uN
	LA = m.G2
	LB = m.G2
	LC = *(*int32)(unsafe.Add(a, uint32(LB)))
	*(*int32)(unsafe.Add(a, uint32(LA))) = LC + 4
	goto I
hB:
	Lj = m.G2
	Lk = m.G2
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)))
	*(*int32)(unsafe.Add(a, uint32(Lj))) = Ll - 4
	Lm = m.G2
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)))
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	lb = Lo
	goto hC
hD:
	uK = uJ
	goto hE
hF:
	Lr = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if Lr != 0 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(F)+104)) = bM
	goto I
hG:
	m.StepsLeft = b - 1
	Fn9640(m, 16827742, 16906919, 344, 16860204)
	a = m.M
	b = m.StepsLeft
	Lt = m.G1
	if Lt == 1 {
		uN = 0
		goto J
	}
	goto hH
hI:
	base.Wasm_trap_unreachable()
	for {
	}
hK:
	m.StepsLeft = b - 1
	Fn9640(m, 16860607, 16906919, 345, 16860204)
	a = m.M
	b = m.StepsLeft
	uM = 1
	Lw = m.G1
	if Lw == uM {
		uN = uM
		goto J
	}
	goto hL
hM:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	LF = m.G1
	if LF == 2 {
		goto hN
	}
	gx = W
hO:
	LM = m.G1
	LN = m.G1
	if LN != 0 {
		goto hP
	}
	uO = F
hQ:
	uP = 0
	if LM|base.B2i32(uO == uP) == uP {
		goto hR
	}
	LP = m.G1
	uQ = 0
	if base.B2i32(LP == uQ)|base.B2i32(gx == uQ) != 0 {
		goto hS
	}
hT:
	Mr = m.G1
	if Mr == 0 {
		goto hU
	}
hV:
	Ms = m.G1
	if base.B2i32(Ms == 0)|base.B2i32(gx == 1) != 0 {
		goto hW
	}
hX:
	MY = m.G1
	if MY == 0 {
		goto hY
	}
	MZ = m.G1
	if base.B2i32(MZ == 0)|base.B2i32(gx == 2) != 0 {
		goto hZ
	}
h0:
	Nv = m.G1
	if Nv == 0 {
		goto h1
	}
K:
	NB = m.G1
	if NB == 1 {
		g = b9
		h = ah
		i = Q
		j = bM
		k = ca
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 9
		goto a
	}
	goto b1
q:
	Nw = m.G2
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	*(*int32)(unsafe.Add(a, uint32(Nx))) = lf
	Ny = m.G2
	Nz = m.G2
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	*(*int32)(unsafe.Add(a, uint32(Ny))) = NA + 4
	goto K
hN:
	LG = m.G2
	LH = m.G2
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	*(*int32)(unsafe.Add(a, uint32(LG))) = LI - 4
	LJ = m.G2
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)))
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	gx = LL
	goto hO
hP:
	uO = 1
	goto hQ
hR:
	LO = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if LO != 0 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = 476
	goto K
hS:
	uR = 0
	LQ = m.G1
	if LQ == 2 {
		goto h2
	}
	uS = uR
h3:
	LX = m.G1
	if LX == 2 {
		goto h4
	}
	uT = uR
h5:
	Ma = m.G1
	if Ma == 0 {
		goto h6
	}
	lc = uS
h7:
	Mc = m.G1
	uU = 0
	if base.B2i32(Mc == uU)|base.B2i32(uT == uU) != 0 {
		goto h8
	}
h9:
	Mf = m.G1
	if Mf == 0 {
		goto ia
	}
ib:
	Mq = m.G1
	if Mq == 1 {
		lf = 0
		goto q
	}
	goto hT
h2:
	LR = m.G2
	LS = m.G2
	LT = *(*int32)(unsafe.Add(a, uint32(LS)))
	*(*int32)(unsafe.Add(a, uint32(LR))) = LT - 4
	LU = m.G2
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	LW = *(*int32)(unsafe.Add(a, uint32(LV)))
	uS = LW
	goto h3
ic:
	Mg = m.G2
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	*(*int32)(unsafe.Add(a, uint32(Mh))) = 0
	Mi = m.G2
	Mj = m.G2
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)))
	uV = 4
	*(*int32)(unsafe.Add(a, uint32(Mi))) = Mk + uV
	Ml = m.G2
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)))
	*(*int32)(unsafe.Add(a, uint32(Mm))) = lc
	Mn = m.G2
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	*(*int32)(unsafe.Add(a, uint32(Mn))) = Mp + uV
	goto ib
h4:
	LY = m.G2
	LZ = m.G2
	L0 = *(*int32)(unsafe.Add(a, uint32(LZ)))
	*(*int32)(unsafe.Add(a, uint32(LY))) = L0 - 4
	L2 = m.G2
	L6 = *(*int32)(unsafe.Add(a, uint32(L2)))
	L9 = *(*int32)(unsafe.Add(a, uint32(L6)))
	uT = L9
	goto h5
h6:
	Mb = m.G0
	c7 = Mb - 16
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = 329
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = 16785687
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(c7))) = 16827742
	lc = c7
	goto h7
h8:
	m.StepsLeft = b - 1
	Md = Fn9710(m, 18698112, 17008085, lc)
	a = m.M
	b = m.StepsLeft
	Me = m.G1
	if Me == 1 {
		goto ic
	}
	goto h9
ia:
	base.Wasm_trap_unreachable()
	for {
	}
hU:
	base.Wasm_trap_unreachable()
	for {
	}
hW:
	uW = 0
	Mt = m.G1
	if Mt == 2 {
		goto id
	}
	uX = uW
ie:
	MA = m.G1
	if MA == 2 {
		goto ig
	}
	uY = uW
ih:
	MH = m.G1
	if MH == 0 {
		goto ii
	}
	ld = uX
ij:
	MJ = m.G1
	uZ = 0
	if base.B2i32(MJ == uZ)|base.B2i32(uY == uZ) != 0 {
		goto ik
	}
il:
	MM = m.G1
	if MM == 0 {
		goto im
	}
in:
	u1 = 1
	MX = m.G1
	if MX == u1 {
		lf = u1
		goto q
	}
	goto hX
id:
	Mu = m.G2
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = Mw - 4
	Mx = m.G2
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	Mz = *(*int32)(unsafe.Add(a, uint32(My)))
	uX = Mz
	goto ie
io:
	MN = m.G2
	MO = *(*int32)(unsafe.Add(a, uint32(MN)))
	*(*int32)(unsafe.Add(a, uint32(MO))) = 0
	MP = m.G2
	MQ = m.G2
	MR = *(*int32)(unsafe.Add(a, uint32(MQ)))
	u0 = 4
	*(*int32)(unsafe.Add(a, uint32(MP))) = MR + u0
	MS = m.G2
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = ld
	MU = m.G2
	MV = m.G2
	MW = *(*int32)(unsafe.Add(a, uint32(MV)))
	*(*int32)(unsafe.Add(a, uint32(MU))) = MW + u0
	goto in
ig:
	MB = m.G2
	MC = m.G2
	MD = *(*int32)(unsafe.Add(a, uint32(MC)))
	*(*int32)(unsafe.Add(a, uint32(MB))) = MD - 4
	ME = m.G2
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	MG = *(*int32)(unsafe.Add(a, uint32(MF)))
	uY = MG
	goto ih
ii:
	MI = m.G0
	c8 = MI - 16
	m.G0 = c8
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = 330
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = 16785687
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(c8))) = 16828134
	ld = c8
	goto ij
ik:
	m.StepsLeft = b - 1
	MK = Fn9710(m, 18698112, 17008085, ld)
	a = m.M
	b = m.StepsLeft
	ML = m.G1
	if ML == 1 {
		goto io
	}
	goto il
im:
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	base.Wasm_trap_unreachable()
	for {
	}
hZ:
	u2 = 0
	M0 = m.G1
	if M0 == 2 {
		goto ip
	}
	u3 = u2
iq:
	M7 = m.G1
	if M7 == 2 {
		goto ir
	}
	u4 = u2
is:
	Ne = m.G1
	if Ne == 0 {
		goto it
	}
	le = u3
iu:
	Ng = m.G1
	u5 = 0
	if base.B2i32(Ng == u5)|base.B2i32(u4 == u5) != 0 {
		goto iv
	}
iw:
	Nj = m.G1
	if Nj == 0 {
		goto ix
	}
iy:
	Nu = m.G1
	if Nu == 1 {
		lf = 2
		goto q
	}
	goto h0
ip:
	M1 = m.G2
	M2 = m.G2
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)))
	*(*int32)(unsafe.Add(a, uint32(M1))) = M3 - 4
	M4 = m.G2
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)))
	M6 = *(*int32)(unsafe.Add(a, uint32(M5)))
	u3 = M6
	goto iq
iz:
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nl))) = 0
	Nm = m.G2
	Nn = m.G2
	No = *(*int32)(unsafe.Add(a, uint32(Nn)))
	u6 = 4
	*(*int32)(unsafe.Add(a, uint32(Nm))) = No + u6
	Np = m.G2
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	*(*int32)(unsafe.Add(a, uint32(Nq))) = le
	Nr = m.G2
	Ns = m.G2
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	*(*int32)(unsafe.Add(a, uint32(Nr))) = Nt + u6
	goto iy
ir:
	M8 = m.G2
	M9 = m.G2
	Na = *(*int32)(unsafe.Add(a, uint32(M9)))
	*(*int32)(unsafe.Add(a, uint32(M8))) = Na - 4
	Nb = m.G2
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)))
	u4 = Nd
	goto is
it:
	Nf = m.G0
	c9 = Nf - 16
	m.G0 = c9
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = 331
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 16785687
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(c9))) = 16828160
	le = c9
	goto iu
iv:
	m.StepsLeft = b - 1
	Nh = Fn9710(m, 18698112, 17008085, le)
	a = m.M
	b = m.StepsLeft
	Ni = m.G1
	if Ni == 1 {
		goto iz
	}
	goto iw
ix:
	base.Wasm_trap_unreachable()
	for {
	}
h1:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gz = u7
	goto b5
b6:
	lg = 0
	NF = m.G1
	if NF == 2 {
		goto iA
	}
	gA = gz
	u9 = lg
iB:
	NM = m.G1
	if NM == 2 {
		goto iC
	}
	va = lg
iD:
	NT = m.G1
	if NT == 0 {
		goto iE
	}
	cb = u9
	vc = lg
iF:
	NU = m.G1
	if NU == 0 {
		goto iG
	}
iH:
	NW = m.G1
	vd = 0
	if base.B2i32(NW == vd)|base.B2i32(va == vd) != 0 {
		goto iI
	}
	lh = cb
iJ:
	NZ = m.G1
	if NZ == 0 {
		goto iK
	}
iL:
	ve = lh
iM:
	N0 = m.G1
	if N0 == 0 {
		goto iN
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Oa = m.G1
	if Oa == 1 {
		g = gz
		h = ah
		i = Q
		j = da
		k = gy
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 10
		goto a
	}
	vh = vg
	goto b7
iA:
	NG = m.G2
	NH = m.G2
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	*(*int32)(unsafe.Add(a, uint32(NG))) = NI - 8
	NJ = m.G2
	u8 = *(*int32)(unsafe.Add(a, uint32(NJ)))
	NK = *(*int32)(unsafe.Add(a, uint32(u8)))
	NL = *(*int32)(unsafe.Add(a, uint32(u8)+4))
	gA = NK
	u9 = NL
	goto iB
iO:
	N1 = m.G2
	N2 = *(*int32)(unsafe.Add(a, uint32(N1)))
	*(*int32)(unsafe.Add(a, uint32(N2))) = 0
	N3 = m.G2
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	*(*int32)(unsafe.Add(a, uint32(N3))) = N5 + 4
	N6 = m.G2
	vf = *(*int32)(unsafe.Add(a, uint32(N6)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = gA
	*(*int32)(unsafe.Add(a, uint32(vf)+4)) = cb
	N7 = m.G2
	N8 = m.G2
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)))
	*(*int32)(unsafe.Add(a, uint32(N7))) = N9 + 8
	vg = 0
	goto L
iC:
	NN = m.G2
	NO = m.G2
	NP = *(*int32)(unsafe.Add(a, uint32(NO)))
	*(*int32)(unsafe.Add(a, uint32(NN))) = NP - 4
	NQ = m.G2
	NR = *(*int32)(unsafe.Add(a, uint32(NQ)))
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	va = NS
	goto iD
iE:
	vb = *(*int32)(unsafe.Add(a, uint32(gA)))
	cb = vb
	vc = base.B2i32(vb == 0)
	goto iF
iG:
	if vc != 0 {
		goto M
	}
	if cb&3 != 0 {
		goto M
	}
	NV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if NV&31 == 5 {
		ve = cb
		goto iM
	}
M:
	goto iH
iI:
	m.StepsLeft = b - 1
	NX = Fn5985(m, cb, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	NY = m.G1
	if NY == 1 {
		goto iO
	}
	lh = NX
	goto iJ
iK:
	*(*int32)(unsafe.Add(a, uint32(gA))) = lh
	goto iL
iN:
	vg = ve
	goto L
b8:
	Oc = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	bd = Oc
	goto b9
ca:
	m.StepsLeft = b - 1
	Oe = Fn3463(m, 16927999)
	a = m.M
	b = m.StepsLeft
	Of = m.G1
	if Of == 1 {
		g = bd
		h = ah
		i = Q
		j = da
		k = gy
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 11
		goto a
	}
	db = Oe
	goto cb
cc:
	m.StepsLeft = b - 1
	Oh = Fn3463(m, 16932495)
	a = m.M
	b = m.StepsLeft
	Oi = m.G1
	if Oi == 1 {
		g = bd
		h = ah
		i = Q
		j = da
		k = db
		l = ar
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 12
		goto a
	}
	bN = Oh
	goto cd
ce:
	eo = ah
	goto cf
cg:
	m.StepsLeft = b - 1
	Ol = Fn3462(m, bd)
	a = m.M
	b = m.StepsLeft
	Om = m.G1
	if Om == 1 {
		g = bd
		h = eo
		i = Q
		j = da
		k = db
		l = bN
		n = ai
		o = ap
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 13
		goto a
	}
	cc = Ol
	goto ch
ci:
	cd = ap
	goto cj
ck:
	if cd != 0 {
		ce = bd
		cf = eo
		dd = cc
		cg = db
		goto p
	}
	gB = base.B2i32(cc != db)
	if gB == 0 {
		goto iP
	}
	vi = base.B2i32(cc != bN)
	if vi == 0 {
		goto iQ
	}
	Op = *(*int32)(unsafe.Add(a, _consts[27]))
	gC = Op
	li = gB
	goto cl
iP:
	ce = bd
	cf = 2
	dd = cc
	cg = gB
	goto p
iQ:
	ce = bd
	cf = 3
	dd = vi
	cg = gB
	goto p
cm:
	vj = 0
	Or = m.G1
	if Or == 2 {
		goto iR
	}
	dc = bd
	lk = gC
	ll = vj
iS:
	Oz = m.G1
	if Oz == 2 {
		goto iT
	}
	lm = vj
iU:
	OG = m.G1
	OH = m.G1
	if OH != 0 {
		goto iV
	}
	OI = *(*int32)(unsafe.Add(a, uint32(dc)))
	vk = 127
	vl = int32(uint32(OI)>>22) & vk
	ln = vl
	vm = base.B2i32(vl != vk)
iW:
	if vm != 0 {
		goto iX
	}
	vn = 1
iY:
	lo = 0
	OJ = m.G1
	if base.B2i32(OJ == lo)|base.B2i32(lm == lo) != 0 {
		goto iZ
	}
	vo = lo
i0:
	if vo != 0 {
		goto i1
	}
	lp = ln
i2:
	OM = m.G1
	if OM == 0 {
		goto i3
	}
	lq = lp
i4:
	OO = m.G1
	if base.B2i32(OO == 0)|base.B2i32(lm == 1) != 0 {
		goto i5
	}
	vq = dc
i6:
	OR = m.G1
	if OR == 0 {
		goto i7
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	O1 = m.G1
	if O1 == 1 {
		g = bd
		h = eo
		i = Q
		j = gC
		k = li
		l = bN
		n = ai
		o = cd
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 14
		goto a
	}
	ls = vt
	goto cn
iR:
	Os = m.G2
	Ot = m.G2
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)))
	*(*int32)(unsafe.Add(a, uint32(Os))) = Ou - 12
	Ov = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(Ov)))
	Ow = *(*int32)(unsafe.Add(a, uint32(lj)))
	Ox = *(*int32)(unsafe.Add(a, uint32(lj)+8))
	Oy = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	dc = Ow
	lk = Oy
	ll = Ox
	goto iS
O:
	OS = m.G2
	OT = *(*int32)(unsafe.Add(a, uint32(OS)))
	*(*int32)(unsafe.Add(a, uint32(OT))) = vs
	OU = m.G2
	OV = m.G2
	OW = *(*int32)(unsafe.Add(a, uint32(OV)))
	*(*int32)(unsafe.Add(a, uint32(OU))) = OW + 4
	OX = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(OX)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = dc
	*(*int32)(unsafe.Add(a, uint32(lr)+4)) = lk
	*(*int32)(unsafe.Add(a, uint32(lr)+8)) = vr
	OY = m.G2
	OZ = m.G2
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)))
	*(*int32)(unsafe.Add(a, uint32(OY))) = O0 + 12
	vt = 0
	goto N
iT:
	OA = m.G2
	OB = m.G2
	OC = *(*int32)(unsafe.Add(a, uint32(OB)))
	*(*int32)(unsafe.Add(a, uint32(OA))) = OC - 4
	OD = m.G2
	OE = *(*int32)(unsafe.Add(a, uint32(OD)))
	OF = *(*int32)(unsafe.Add(a, uint32(OE)))
	lm = OF
	goto iU
iV:
	ln = ll
	vm = ll
	goto iW
iX:
	vn = OG
	goto iY
iZ:
	vo = vn
	goto i0
i1:
	m.StepsLeft = b - 1
	OK = Fn3462(m, dc)
	a = m.M
	b = m.StepsLeft
	OL = m.G1
	if OL == 1 {
		vr = ln
		vs = 0
		goto O
	}
	lp = OK
	goto i2
i3:
	m.StepsLeft = b - 1
	ON = Fn3469(m, lp)
	a = m.M
	b = m.StepsLeft
	lq = ON
	goto i4
i5:
	m.StepsLeft = b - 1
	OP = Fn7446(m, dc, lq, lk, 0, 2)
	a = m.M
	b = m.StepsLeft
	vp = 1
	OQ = m.G1
	if OQ == vp {
		vr = lq
		vs = vp
		goto O
	}
	vq = OP
	goto i6
i7:
	vt = vq
	goto N
co:
	*(*int32)(unsafe.Add(a, uint32(Q)+100)) = ls
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = Q + 100
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = ce
	goto cr
cs:
	vu = 0
	O5 = m.G1
	if O5 == 2 {
		goto i8
	}
	ch = ce
	vw = vu
i9:
	Pc = m.G1
	if Pc == 2 {
		goto ja
	}
	vx = vu
jb:
	Pj = m.G1
	if Pj == 0 {
		goto jc
	}
	lt = vw
jd:
	Pl = m.G1
	if Pl == 0 {
		goto je
	}
	lu = lt
jf:
	Pn = m.G1
	vy = 0
	if base.B2i32(Pn == vy)|base.B2i32(vx == vy) != 0 {
		goto jg
	}
	vA = ch
jh:
	vB = vA
ji:
	Pq = m.G1
	if Pq == 0 {
		goto jj
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	PA = m.G1
	if PA == 1 {
		g = ce
		h = cf
		i = Q
		j = dd
		k = cg
		l = bN
		n = ai
		o = cd
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 15
		goto a
	}
	gD = vD
	goto ct
i8:
	O6 = m.G2
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	*(*int32)(unsafe.Add(a, uint32(O6))) = O8 - 8
	O9 = m.G2
	vv = *(*int32)(unsafe.Add(a, uint32(O9)))
	Pa = *(*int32)(unsafe.Add(a, uint32(vv)))
	Pb = *(*int32)(unsafe.Add(a, uint32(vv)+4))
	ch = Pa
	vw = Pb
	goto i9
jk:
	Pr = m.G2
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)))
	*(*int32)(unsafe.Add(a, uint32(Ps))) = 0
	Pt = m.G2
	Pu = m.G2
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)))
	*(*int32)(unsafe.Add(a, uint32(Pt))) = Pv + 4
	Pw = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(Pw)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = ch
	*(*int32)(unsafe.Add(a, uint32(vC)+4)) = lu
	Px = m.G2
	Py = m.G2
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)))
	*(*int32)(unsafe.Add(a, uint32(Px))) = Pz + 8
	vD = 0
	goto P
ja:
	Pd = m.G2
	Pe = m.G2
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
	*(*int32)(unsafe.Add(a, uint32(Pd))) = Pf - 4
	Pg = m.G2
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)))
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)))
	vx = Pi
	goto jb
jc:
	Pk = *(*int32)(unsafe.Add(a, uint32(ch)))
	lt = base.B2i32(Pk&18432 == 2048)
	goto jd
je:
	if lt != 0 {
		vB = ch
		goto ji
	}
	m.StepsLeft = b - 1
	Pm = Fn5948(m, ch)
	a = m.M
	b = m.StepsLeft
	lu = Pm
	goto jf
jg:
	vz = 1
	m.StepsLeft = b - 1
	Po = Fn7422(m, lu, ch, vz)
	a = m.M
	b = m.StepsLeft
	Pp = m.G1
	if Pp == vz {
		goto jk
	}
	vA = Po
	goto jh
jj:
	vD = vB
	goto P
cu:
	*(*int32)(unsafe.Add(a, uint32(Q)+156)) = gD
	goto cv
cw:
	vE = 0
	PD = m.G1
	if PD == 2 {
		goto jl
	}
	lv = vE
jm:
	PK = m.G1
	PL = m.G1
	if PL != 0 {
		goto jn
	}
	vF = base.B2i32(F == 0)
jo:
	if PK|vF == 0 {
		goto jp
	}
	PN = m.G1
	vG = 0
	if base.B2i32(PN == vG)|base.B2i32(lv == vG) != 0 {
		goto jq
	}
jr:
	PP = m.G1
	if PP == 0 {
		goto js
	}
jt:
	PQ = m.G1
	if base.B2i32(PQ == 0)|base.B2i32(lv == 1) != 0 {
		goto ju
	}
jv:
	PS = m.G1
	if PS == 0 {
		goto jw
	}
Q:
	PY = m.G1
	if PY == 1 {
		g = gD
		h = cf
		i = Q
		j = dd
		k = cg
		l = bN
		n = ai
		o = cd
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 16
		goto a
	}
	goto cx
R:
	PT = m.G2
	PU = *(*int32)(unsafe.Add(a, uint32(PT)))
	*(*int32)(unsafe.Add(a, uint32(PU))) = vI
	PV = m.G2
	PW = m.G2
	PX = *(*int32)(unsafe.Add(a, uint32(PW)))
	*(*int32)(unsafe.Add(a, uint32(PV))) = PX + 4
	goto Q
jl:
	PE = m.G2
	PF = m.G2
	PG = *(*int32)(unsafe.Add(a, uint32(PF)))
	*(*int32)(unsafe.Add(a, uint32(PE))) = PG - 4
	PH = m.G2
	PI = *(*int32)(unsafe.Add(a, uint32(PH)))
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	lv = PJ
	goto jm
jn:
	vF = vE
	goto jo
jp:
	PM = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if PM != 0 {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(F)+104)) = cf
	goto Q
jq:
	m.StepsLeft = b - 1
	Fn9640(m, 16827742, 16906919, 344, 16860204)
	a = m.M
	b = m.StepsLeft
	PO = m.G1
	if PO == 1 {
		vI = 0
		goto R
	}
	goto jr
js:
	base.Wasm_trap_unreachable()
	for {
	}
ju:
	m.StepsLeft = b - 1
	Fn9640(m, 16860607, 16906919, 345, 16860204)
	a = m.M
	b = m.StepsLeft
	vH = 1
	PR = m.G1
	if PR == vH {
		vI = vH
		goto R
	}
	goto jv
jw:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	lw = *(*int32)(unsafe.Add(a, uint32(Q)+156))
	vJ = lw + 16
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(lw)+1)))
	vK = 0
	vL = base.B2i32(P0&32 == vK)
	if vL == vK {
		goto jx
	}
	vM = vJ
jy:
	P2 = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	gE = P2
	ci = vM
	lx = vL
	goto cz
jx:
	P1 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vM = P1
	goto jy
cA:
	P4 = m.G1
	if P4 == 2 {
		goto jz
	}
	gF = 0
jA:
	Qb = m.G1
	Qc = m.G1
	if Qc != 0 {
		goto jB
	}
	vN = F
jC:
	vO = 0
	if Qb|base.B2i32(vN == vO) == vO {
		goto jD
	}
	Qe = m.G1
	vP = 0
	if base.B2i32(Qe == vP)|base.B2i32(gF == vP) != 0 {
		goto jE
	}
jF:
	QK = m.G1
	if QK == 0 {
		goto jG
	}
jH:
	QL = m.G1
	if base.B2i32(QL == 0)|base.B2i32(gF == 1) != 0 {
		goto jI
	}
jJ:
	Rh = m.G1
	if Rh == 0 {
		goto jK
	}
jL:
	Ri = m.G1
	if base.B2i32(Ri == 0)|base.B2i32(gF == 2) != 0 {
		goto jM
	}
jN:
	RO = m.G1
	if RO == 0 {
		goto jO
	}
S:
	RU = m.G1
	if RU == 1 {
		g = gE
		h = ci
		i = Q
		j = lx
		k = cg
		l = bN
		n = ai
		o = cd
		p = aj
		q = ac
		r = F
		s = ae
		t = af
		u = ak
		v = al
		w = 17
		goto a
	}
	goto cB
r:
	RP = m.G2
	RQ = *(*int32)(unsafe.Add(a, uint32(RP)))
	*(*int32)(unsafe.Add(a, uint32(RQ))) = lB
	RR = m.G2
	RS = m.G2
	RT = *(*int32)(unsafe.Add(a, uint32(RS)))
	*(*int32)(unsafe.Add(a, uint32(RR))) = RT + 4
	goto S
jz:
	P5 = m.G2
	P6 = m.G2
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)))
	*(*int32)(unsafe.Add(a, uint32(P5))) = P7 - 4
	P8 = m.G2
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)))
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)))
	gF = Qa
	goto jA
jB:
	vN = 1
	goto jC
jD:
	Qd = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if Qd != 0 {
		goto jH
	}
	if ci == 0 {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = ci
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = ci
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = 140
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = gE + ci
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = F
	goto S
jE:
	vQ = 0
	Qf = m.G1
	if Qf == 2 {
		goto jP
	}
	vR = vQ
jQ:
	Qm = m.G1
	if Qm == 2 {
		goto jR
	}
	vS = vQ
jS:
	Qt = m.G1
	if Qt == 0 {
		goto jT
	}
	ly = vR
jU:
	Qv = m.G1
	vT = 0
	if base.B2i32(Qv == vT)|base.B2i32(vS == vT) != 0 {
		goto jV
	}
jW:
	Qy = m.G1
	if Qy == 0 {
		goto jX
	}
jY:
	QJ = m.G1
	if QJ == 1 {
		lB = 0
		goto r
	}
	goto jF
jP:
	Qg = m.G2
	Qh = m.G2
	Qi = *(*int32)(unsafe.Add(a, uint32(Qh)))
	*(*int32)(unsafe.Add(a, uint32(Qg))) = Qi - 4
	Qj = m.G2
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj)))
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)))
	vR = Ql
	goto jQ
jZ:
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	*(*int32)(unsafe.Add(a, uint32(QA))) = 0
	QB = m.G2
	QC = m.G2
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	vU = 4
	*(*int32)(unsafe.Add(a, uint32(QB))) = QD + vU
	QE = m.G2
	QF = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(QF))) = ly
	QG = m.G2
	QH = m.G2
	QI = *(*int32)(unsafe.Add(a, uint32(QH)))
	*(*int32)(unsafe.Add(a, uint32(QG))) = QI + vU
	goto jY
jR:
	Qn = m.G2
	Qo = m.G2
	Qp = *(*int32)(unsafe.Add(a, uint32(Qo)))
	*(*int32)(unsafe.Add(a, uint32(Qn))) = Qp - 4
	Qq = m.G2
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)))
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)))
	vS = Qs
	goto jS
jT:
	Qu = m.G0
	de = Qu - 16
	m.G0 = de
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = 292
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = 16858324
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(de))) = 16827742
	ly = de
	goto jU
jV:
	m.StepsLeft = b - 1
	Qw = Fn9710(m, 18698112, 17008085, ly)
	a = m.M
	b = m.StepsLeft
	Qx = m.G1
	if Qx == 1 {
		goto jZ
	}
	goto jW
jX:
	base.Wasm_trap_unreachable()
	for {
	}
jG:
	base.Wasm_trap_unreachable()
	for {
	}
jI:
	vV = 0
	QM = m.G1
	if QM == 2 {
		goto j0
	}
	vW = vV
j1:
	QT = m.G1
	if QT == 2 {
		goto j2
	}
	vX = vV
j3:
	Q0 = m.G1
	if Q0 == 0 {
		goto j4
	}
	lz = vW
j5:
	Q2 = m.G1
	vY = 0
	if base.B2i32(Q2 == vY)|base.B2i32(vX == vY) != 0 {
		goto j6
	}
j7:
	Q5 = m.G1
	if Q5 == 0 {
		goto j8
	}
j9:
	v0 = 1
	Rg = m.G1
	if Rg == v0 {
		lB = v0
		goto r
	}
	goto jJ
j0:
	QN = m.G2
	QO = m.G2
	QP = *(*int32)(unsafe.Add(a, uint32(QO)))
	*(*int32)(unsafe.Add(a, uint32(QN))) = QP - 4
	QQ = m.G2
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)))
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	vW = QS
	goto j1
ka:
	Q6 = m.G2
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	*(*int32)(unsafe.Add(a, uint32(Q7))) = 0
	Q8 = m.G2
	Q9 = m.G2
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)))
	vZ = 4
	*(*int32)(unsafe.Add(a, uint32(Q8))) = Ra + vZ
	Rb = m.G2
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)))
	*(*int32)(unsafe.Add(a, uint32(Rc))) = lz
	Rd = m.G2
	Re = m.G2
	Rf = *(*int32)(unsafe.Add(a, uint32(Re)))
	*(*int32)(unsafe.Add(a, uint32(Rd))) = Rf + vZ
	goto j9
j2:
	QU = m.G2
	QV = m.G2
	QW = *(*int32)(unsafe.Add(a, uint32(QV)))
	*(*int32)(unsafe.Add(a, uint32(QU))) = QW - 4
	QX = m.G2
	QY = *(*int32)(unsafe.Add(a, uint32(QX)))
	QZ = *(*int32)(unsafe.Add(a, uint32(QY)))
	vX = QZ
	goto j3
j4:
	Q1 = m.G0
	df = Q1 - 16
	m.G0 = df
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = 293
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = 16858324
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(df))) = 16828134
	lz = df
	goto j5
j6:
	m.StepsLeft = b - 1
	Q3 = Fn9710(m, 18698112, 17008085, lz)
	a = m.M
	b = m.StepsLeft
	Q4 = m.G1
	if Q4 == 1 {
		goto ka
	}
	goto j7
j8:
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	base.Wasm_trap_unreachable()
	for {
	}
jM:
	v1 = 0
	Rj = m.G1
	if Rj == 2 {
		goto kb
	}
	v2 = v1
kc:
	Rq = m.G1
	if Rq == 2 {
		goto kd
	}
	v3 = v1
ke:
	Rx = m.G1
	if Rx == 0 {
		goto kf
	}
	lA = v2
kg:
	Rz = m.G1
	v4 = 0
	if base.B2i32(Rz == v4)|base.B2i32(v3 == v4) != 0 {
		goto kh
	}
ki:
	RC = m.G1
	if RC == 0 {
		goto kj
	}
kk:
	RN = m.G1
	if RN == 1 {
		lB = 2
		goto r
	}
	goto jN
kb:
	Rk = m.G2
	Rl = m.G2
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	*(*int32)(unsafe.Add(a, uint32(Rk))) = Rm - 4
	Rn = m.G2
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)))
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	v2 = Rp
	goto kc
kl:
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	*(*int32)(unsafe.Add(a, uint32(RE))) = 0
	RF = m.G2
	RG = m.G2
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	v5 = 4
	*(*int32)(unsafe.Add(a, uint32(RF))) = RH + v5
	RI = m.G2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	*(*int32)(unsafe.Add(a, uint32(RJ))) = lA
	RK = m.G2
	RL = m.G2
	RM = *(*int32)(unsafe.Add(a, uint32(RL)))
	*(*int32)(unsafe.Add(a, uint32(RK))) = RM + v5
	goto kk
kd:
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt - 4
	Ru = m.G2
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)))
	v3 = Rw
	goto ke
kf:
	Ry = m.G0
	dg = Ry - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = 294
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = 16858324
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = 16906919
	*(*int32)(unsafe.Add(a, uint32(dg))) = 16785886
	lA = dg
	goto kg
kh:
	m.StepsLeft = b - 1
	RA = Fn9710(m, 18698112, 17008085, lA)
	a = m.M
	b = m.StepsLeft
	RB = m.G1
	if RB == 1 {
		goto kl
	}
	goto ki
kj:
	base.Wasm_trap_unreachable()
	for {
	}
jO:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	wd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if wd != 0 {
		d9 = wd
		cP = ep
		ki = dh
		cQ = eq
		cR = er
		cS = es
		cT = et
		tw = gG
		cU = eu
		cV = ev
		cW = ew
		cX = ex
		bt = cj
		tx = gH
		ty = gI
		tz = gJ
		tA = gK
		cY = ey
		cZ = ez
		tB = gL
		tC = gM
		tD = gN
		tE = gO
		c0 = eA
		b3 = eB
		tF = gP
		goto F
	}
	gQ = dh + 100
	goto cE
cF:
	be = 0
	RX = m.G1
	if RX == 2 {
		goto km
	}
	we = be
	c = cj
	d = gQ
	gR = be
	wf = be
	S = be
	G = be
kn:
	R9 = m.G1
	if R9 == 2 {
		goto ko
	}
	H = be
kp:
	Sg = m.G1
	if Sg == 0 {
		goto kq
	}
	eC = we
	E = wf
kr:
	Si = m.G1
	if Si == 0 {
		goto ks
	}
	X = eC
	T = gR
kt:
	Sm = m.G1
	if Sm == 0 {
		goto ku
	}
	eD = X
kv:
	So = m.G1
	if eD != 0 {
		goto kw
	}
	wh = 1
kx:
	if wh != 0 {
		goto ky
	}
	wk = eD
kz:
	Su = m.G1
	if Su == 0 {
		goto kA
	}
	lG = wk
kB:
	SB = m.G1
	if base.B2i32(SB == 0)|base.B2i32(H == 1) != 0 {
		goto kC
	}
	lI = T
kD:
	SE = m.G1
	if SE == 0 {
		D = lI
		goto b
	}
	lJ = lG
	lK = lI
kE:
	SF = m.G1
	if base.B2i32(SF == 0)|base.B2i32(H == 2) != 0 {
		goto kF
	}
	lL = lK
kG:
	SI = m.G1
	if SI == 0 {
		D = lL
		goto b
	}
	wn = lJ
	gT = lL
kH:
	SJ = m.G1
	if SJ == 0 {
		goto kI
	}
	eE = wn
kJ:
	SL = m.G1
	if eE != 0 {
		goto kK
	}
	wo = 1
kL:
	if wo != 0 {
		goto kM
	}
	wq = eE
kN:
	SR = m.G1
	if SR == 0 {
		goto kO
	}
	lO = wq
	lP = gT
	lQ = S
kP:
	SW = m.G1
	if base.B2i32(SW == 0)|base.B2i32(H == 4) != 0 {
		goto kQ
	}
	lR = lP
kR:
	SZ = m.G1
	if SZ == 0 {
		D = lR
		goto b
	}
	wu = lO
	lS = lR
	lT = lQ
kS:
	S0 = m.G1
	if S0 == 0 {
		goto kT
	}
	eH = wu
kU:
	S2 = m.G1
	if eH != 0 {
		goto kV
	}
	wv = 1
kW:
	if wv == 0 {
		lU = eH
		goto T
	}
	S3 = m.G1
	if base.B2i32(S3 == 0)|base.B2i32(H == 5) != 0 {
		goto kX
	}
	gW = eH
kY:
	S6 = m.G1
	if S6 == 0 {
		goto kZ
	}
	lU = gW
T:
	S7 = m.G1
	if S7 == 0 {
		goto k0
	}
	l3 = lU
	l4 = lS
	l5 = lT
k1:
	Te = m.G1
	if base.B2i32(Te == 0)|base.B2i32(H == 6) != 0 {
		goto k2
	}
	l6 = l4
k3:
	Th = m.G1
	if Th == 0 {
		D = l6
		goto b
	}
	l7 = l3
	l8 = l6
	l9 = l5
k4:
	Ti = m.G1
	if base.B2i32(Ti == 0)|base.B2i32(H == 7) != 0 {
		goto k5
	}
	mb = l8
k6:
	Tl = m.G1
	if Tl == 0 {
		D = mb
		goto b
	}
	mc = l7
	md = mb
	me = l9
k7:
	Tm = m.G1
	if base.B2i32(Tm == 0)|base.B2i32(H == 8) != 0 {
		goto k8
	}
	mf = md
k9:
	Tp = m.G1
	if Tp == 0 {
		D = mf
		goto b
	}
	mg = mc
	mh = mf
	mi = me
la:
	Tq = m.G1
	if base.B2i32(Tq == 0)|base.B2i32(H == 9) != 0 {
		goto lb
	}
	mj = mh
lc:
	Tt = m.G1
	if Tt == 0 {
		D = mj
		goto b
	}
	mk = mg
	ml = mj
	mm = mi
ld:
	Tu = m.G1
	if base.B2i32(Tu == 0)|base.B2i32(H == 10) != 0 {
		goto le
	}
	mn = ml
lf:
	Tx = m.G1
	if Tx == 0 {
		D = mn
		goto b
	}
	wF = mk
	mo = mn
	gX = mm
lg:
	Ty = m.G1
	if Ty == 0 {
		goto lh
	}
	eI = wF
li:
	TA = m.G1
	if eI != 0 {
		goto lj
	}
	wG = 1
lk:
	if wG == 0 {
		mp = eI
		goto U
	}
	TB = m.G1
	if base.B2i32(TB == 0)|base.B2i32(H == 11) != 0 {
		goto ll
	}
	gY = eI
lm:
	TE = m.G1
	if TE == 0 {
		goto ln
	}
	mp = gY
U:
	TF = m.G1
	if TF == 0 {
		goto lo
	}
	di = mp
	gZ = mo
lp:
	TH = m.G1
	if TH == 0 {
		goto lq
	}
	ms = di
	bO = gZ
	mt = gX
lr:
	TJ = m.G1
	if base.B2i32(TJ == 0)|base.B2i32(H == 12) != 0 {
		goto ls
	}
	mu = ms
lt:
	TM = m.G1
	if TM == 0 {
		goto lu
	}
	mv = mu
	g0 = mt
lv:
	TN = m.G1
	if TN == 0 {
		goto lw
	}
	mw = mv
	g1 = g0
lx:
	TP = m.G1
	if TP == 0 {
		goto ly
	}
	mB = mw
	mC = g1
	mD = G
lz:
	TY = m.G1
	if base.B2i32(TY == 0)|base.B2i32(H == 13) != 0 {
		goto lA
	}
	mE = bO
lB:
	T1 = m.G1
	if T1 == 0 {
		D = mE
		goto b
	}
	wW = mB
	mF = mE
	wX = mC
	wY = mD
lC:
	T2 = m.G1
	if T2 == 0 {
		goto lD
	}
	wZ = wW
	g5 = mF
	mG = wX
	mH = wY
lE:
	T3 = m.G1
	if T3 == 0 {
		goto lF
	}
	cm = wZ
	w1 = g5
	mJ = mG
	mK = mH
lG:
	T4 = m.G1
	if T4 == 0 {
		goto lH
	}
	mL = cm
	mM = w1
	mN = mJ
	mO = mK
lI:
	T8 = m.G1
	if base.B2i32(T8 == 0)|base.B2i32(H == 14) != 0 {
		goto lJ
	}
	mP = mM
lK:
	Ub = m.G1
	if Ub == 0 {
		D = mP
		goto b
	}
	mQ = mL
	mR = mP
	mS = mN
	mT = mO
lL:
	Uc = m.G1
	if base.B2i32(Uc == 0)|base.B2i32(H == 15) != 0 {
		goto lM
	}
	mU = mR
lN:
	Uf = m.G1
	if Uf == 0 {
		D = mU
		goto b
	}
	w5 = mQ
	mV = mU
	g7 = mS
	cn = mT
lO:
	Ug = m.G1
	if Ug == 0 {
		goto lP
	}
	eL = w5
lQ:
	Ui = m.G1
	if eL != 0 {
		goto lR
	}
	w6 = 1
lS:
	if w6 == 0 {
		mW = eL
		goto V
	}
	Uj = m.G1
	if base.B2i32(Uj == 0)|base.B2i32(H == 16) != 0 {
		goto lT
	}
	g8 = eL
lU:
	Um = m.G1
	if Um == 0 {
		goto lV
	}
	mW = g8
V:
	Un = m.G1
	if Un == 0 {
		goto lW
	}
	dj = mW
	g9 = mV
lX:
	Up = m.G1
	if Up == 0 {
		goto lY
	}
	mZ = dj
	bP = g9
	m0 = g7
lZ:
	Ur = m.G1
	if base.B2i32(Ur == 0)|base.B2i32(H == 17) != 0 {
		goto l0
	}
	m1 = mZ
l1:
	Uu = m.G1
	if Uu == 0 {
		goto l2
	}
	m2 = m1
	ha = m0
l3:
	Uv = m.G1
	if Uv == 0 {
		goto l4
	}
	m3 = m2
	hb = ha
l5:
	Ux = m.G1
	if Ux == 0 {
		goto l6
	}
	m8 = m3
	m9 = hb
	na = cn
l7:
	UG = m.G1
	if base.B2i32(UG == 0)|base.B2i32(H == 18) != 0 {
		goto l8
	}
	nc = bP
l9:
	UJ = m.G1
	if UJ == 0 {
		D = nc
		goto b
	}
	xl = m8
	nd = nc
	xm = m9
	xn = na
ma:
	UK = m.G1
	if UK == 0 {
		goto mb
	}
	xo = xl
	hf = nd
	ne = xm
	nf = xn
mc:
	UL = m.G1
	if UL == 0 {
		goto md
	}
	hh = xo
	xq = hf
	xr = ne
	xs = nf
me:
	UM = m.G1
	if UM == 0 {
		goto mf
	}
	ni = hh
	nj = xq
	nk = xr
	nl = xs
mg:
	UO = m.G1
	if base.B2i32(UO == 0)|base.B2i32(H == 19) != 0 {
		goto mh
	}
	nm = nj
mi:
	UR = m.G1
	if UR == 0 {
		D = nm
		goto b
	}
	nn = ni
	no = nm
	np = nk
	nq = nl
mj:
	US = m.G1
	if base.B2i32(US == 0)|base.B2i32(H == 20) != 0 {
		goto mk
	}
	nr = no
ml:
	UV = m.G1
	if UV == 0 {
		D = nr
		goto b
	}
	xx = nn
	hi = nr
	ns = np
	nt = nq
mm:
	UW = m.G1
	if UW == 0 {
		goto mn
	}
	eO = xx
mo:
	UY = m.G1
	if eO != 0 {
		goto mp
	}
	xy = 1
mq:
	if xy != 0 {
		goto mr
	}
	xA = eO
ms:
	U4 = m.G1
	if U4 == 0 {
		goto mt
	}
	nw = xA
	eP = hi
	nx = ns
	eQ = nt
mu:
	U5 = m.G1
	if U5 == 0 {
		goto mv
	}
	ny = nw
	hk = nx
mw:
	U7 = m.G1
	if U7 == 0 {
		goto mx
	}
	nE = ny
	nF = hk
my:
	Vg = m.G1
	if base.B2i32(Vg == 0)|base.B2i32(H == 22) != 0 {
		goto mz
	}
	nG = eP
mA:
	Vj = m.G1
	if Vj == 0 {
		D = nG
		goto b
	}
	xM = nE
	nH = nG
	xN = nF
mB:
	Vk = m.G1
	if Vk == 0 {
		goto mC
	}
	eS = xM
	xO = nH
	xP = xN
mD:
	Vl = m.G1
	if Vl == 0 {
		goto mE
	}
	xT = eS
	hq = xO
	nJ = xP
	eT = eQ
mF:
	Vn = m.G1
	if Vn == 0 {
		goto mG
	}
	eU = xT
mH:
	Vp = m.G1
	if eU != 0 {
		goto mI
	}
	xU = 1
mJ:
	if xU != 0 {
		goto mK
	}
	xW = eU
mL:
	Vv = m.G1
	if Vv == 0 {
		goto mM
	}
	ht = xW
	hu = hq
	eV = nJ
mN:
	Vy = m.G1
	if Vy == 0 {
		goto mO
	}
	nM = ht
	bQ = hu
mP:
	VA = m.G1
	if base.B2i32(VA == 0)|base.B2i32(H == 24) != 0 {
		goto mQ
	}
	nN = nM
mR:
	VD = m.G1
	if VD == 0 {
		goto mS
	}
	nP = nN
	hv = eV
mT:
	VG = m.G1
	if VG == 0 {
		goto mU
	}
	nW = nP
mV:
	VP = m.G1
	if base.B2i32(VP == 0)|base.B2i32(H == 25) != 0 {
		goto mW
	}
	nX = bQ
mX:
	VS = m.G1
	if VS == 0 {
		D = nX
		goto b
	}
	x5 = nW
	nY = nX
mY:
	VT = m.G1
	if VT == 0 {
		goto mZ
	}
	eX = x5
	nZ = nY
	n0 = hv
W:
	VU = m.G1
	if VU == 0 {
		goto m0
	}
	x8 = eX
	dk = nZ
	n3 = n0
	n4 = eT
m1:
	VW = m.G1
	if VW == 0 {
		goto m2
	}
	eY = x8
m3:
	VY = m.G1
	if eY != 0 {
		goto m4
	}
	x9 = 1
m5:
	if x9 != 0 {
		goto m6
	}
	yb = eY
m7:
	V4 = m.G1
	if V4 == 0 {
		goto m8
	}
	n5 = yb
	n6 = dk
	n7 = n3
	n8 = n4
m9:
	V7 = m.G1
	if base.B2i32(V7 == 0)|base.B2i32(H == 27) != 0 {
		goto na
	}
	n9 = n6
nb:
	Wa = m.G1
	if Wa == 0 {
		D = n9
		goto b
	}
	oa = n5
	ob = n9
	oc = n7
	od = n8
nc:
	Wb = m.G1
	if base.B2i32(Wb == 0)|base.B2i32(H == 28) != 0 {
		goto nd
	}
	oe = ob
ne:
	We = m.G1
	if We == 0 {
		D = oe
		goto b
	}
	of = oa
	og = oe
	oh = oc
	oi = od
nf:
	Wf = m.G1
	if base.B2i32(Wf == 0)|base.B2i32(H == 29) != 0 {
		goto ng
	}
	oI = og
nh:
	Xi = m.G1
	if Xi == 0 {
		D = oI
		goto b
	}
	yy = of
	hH = oI
	oJ = oh
	oK = oi
ni:
	Xj = m.G1
	if Xj == 0 {
		goto nj
	}
	e4 = yy
nk:
	Xl = m.G1
	if e4 != 0 {
		goto nl
	}
	yz = 1
nm:
	if yz != 0 {
		goto nn
	}
	yA = e4
no:
	Xq = m.G1
	if Xq == 0 {
		goto np
	}
	yC = yA
	yD = c
	yE = hH
nq:
	bS = yC
	bT = yD
	bU = d
	bV = yE
	bW = oJ
	bX = oK
h:
	Xs = m.G1
	if Xs == 0 {
		goto nr
	}
	oO = bS
	oP = bT
	oQ = bU
	oR = bV
	oS = bW
	oT = bX
ns:
	Xt = m.G1
	if base.B2i32(Xt == 0)|base.B2i32(H == 31) != 0 {
		goto nt
	}
nu:
	XZ = m.G1
	if XZ == 0 {
		goto nv
	}
	yK = oO
	yL = oP
	yM = oQ
	oV = oR
	yN = oS
	yO = oT
nw:
	X0 = m.G1
	if base.B2i32(X0 == 0)|base.B2i32(H == 32) != 0 {
		goto nx
	}
ny:
	Yw = m.G1
	if Yw == 0 {
		goto nz
	}
	br = oV
e:
	Yx = m.G1
	if Yx != 0 {
		goto nA
	}
	yU = 0
nB:
	D = yU
b:
	Yy = m.G1
	if Yy == 0 {
		goto nC
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	YI = m.G1
	if YI == 1 {
		g = gQ
		h = ep
		i = dh
		j = eq
		k = es
		l = et
		n = eu
		o = ev
		p = ew
		q = ex
		r = cj
		s = ey
		t = ez
		u = eA
		v = eB
		w = 18
		goto a
	}
	hK = yV
	oX = ep
	e = dh
	hL = eq
	z = er
	e5 = es
	dp = et
	au = gG
	f = eu
	V = ev
	y = ew
	x = ex
	A = cj
	av = gH
	aw = gI
	ax = gJ
	ay = gK
	R = ey
	U = ez
	az = gL
	aA = gM
	aB = gN
	aC = gO
	B = eA
	C = eB
	aD = gP
	goto cG
km:
	RY = m.G2
	RZ = m.G2
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)))
	*(*int32)(unsafe.Add(a, uint32(RY))) = R0 - 28
	R1 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(R1)))
	R2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	R3 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	R4 = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	R5 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	R6 = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	R7 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	R8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	we = R3
	c = R2
	d = R7
	gR = R8
	wf = R4
	S = R5
	G = R6
	goto kn
c:
	Yz = m.G2
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)))
	*(*int32)(unsafe.Add(a, uint32(YA))) = P
	YB = m.G2
	YC = m.G2
	YD = *(*int32)(unsafe.Add(a, uint32(YC)))
	*(*int32)(unsafe.Add(a, uint32(YB))) = YD + 4
	YE = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(YE)))
	*(*int32)(unsafe.Add(a, uint32(co))) = J
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(co)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = O
	YF = m.G2
	YG = m.G2
	YH = *(*int32)(unsafe.Add(a, uint32(YG)))
	*(*int32)(unsafe.Add(a, uint32(YF))) = YH + 28
	yV = 0
	goto X
ko:
	Sa = m.G2
	Sb = m.G2
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb)))
	*(*int32)(unsafe.Add(a, uint32(Sa))) = Sc - 4
	Sd = m.G2
	Se = *(*int32)(unsafe.Add(a, uint32(Sd)))
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	H = Sf
	goto kp
kq:
	Sh = m.G0
	wg = Sh - 48
	m.G0 = wg
	eC = base.B2i32(c == 0)
	E = wg
	goto kr
ks:
	if eC != 0 {
		oO = eC
		oP = c
		oQ = d
		oR = gR
		oS = S
		oT = G
		goto ns
	}
	if d == 0 {
		yK = eC
		yL = c
		yM = d
		oV = gR
		yN = S
		yO = G
		goto nw
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(d))) = c4
	lC = 1
	Sj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if Sj != 0 {
		D = lC
		goto b
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(c)))
	if Sk != 0 {
		D = lC
		goto b
	}
	Sl = *(*int32)(unsafe.Add(a, uint32(c)+204))
	X = Sl
	T = lC
	goto kt
ku:
	switch X {
	case 0:
	case 1:
		lG = X
		goto kB
	case 2:
		lJ = X
		lK = T
		goto kE
	case 3:
		wn = X
		gT = T
		goto kH
	case 4:
		wu = X
		lS = T
		lT = S
		goto kS
	case 5:
		l3 = X
		l4 = T
		l5 = S
		goto k1
	case 6:
		l7 = X
		l8 = T
		l9 = S
		goto k4
	case 7:
		mc = X
		md = T
		me = S
		goto k7
	case 8:
		mg = X
		mh = T
		mi = S
		goto la
	case 9:
		mk = X
		ml = T
		mm = S
		goto ld
	case 10:
		wF = X
		mo = T
		gX = S
		goto lg
	case 11:
		mL = X
		mM = T
		mN = S
		mO = G
		goto lI
	case 12:
		mQ = X
		mR = T
		mS = S
		mT = G
		goto lL
	case 13:
		w5 = X
		mV = T
		g7 = S
		cn = G
		goto lO
	case 14:
		ni = X
		nj = T
		nk = S
		nl = G
		goto mg
	case 15:
		nn = X
		no = T
		np = S
		nq = G
		goto mj
	case 16:
		xx = X
		hi = T
		ns = S
		nt = G
		goto mm
	case 17:
		xT = X
		hq = T
		nJ = S
		eT = G
		goto mF
	case 18:
		x8 = X
		dk = T
		n3 = S
		n4 = G
		goto m1
	case 19:
		n5 = X
		n6 = T
		n7 = S
		n8 = G
		goto m9
	case 20:
		oa = X
		ob = T
		oc = S
		od = G
		goto nc
	case 21:
		of = X
		og = T
		oh = S
		oi = G
		goto nf
	case 22:
		yy = X
		hH = T
		oJ = S
		oK = G
		goto ni
	case 23:
		D = T
		goto b
	default:
		br = T
		goto e
	}
	Sn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eD = Sn
	goto kv
kw:
	wh = So
	goto kx
ky:
	Sp = m.G1
	wi = 0
	if base.B2i32(Sp == wi)|base.B2i32(H == wi) != 0 {
		goto nD
	}
	gS = eD
nE:
	Ss = m.G1
	if Ss == 0 {
		goto nF
	}
	wj = gS
nG:
	wk = wj
	goto kz
nD:
	m.StepsLeft = b - 1
	Sq = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	Sr = m.G1
	if Sr == 1 {
		I = eD
		J = c
		K = d
		L = T
		N = S
		O = G
		P = 0
		goto c
	}
	gS = Sq
	goto nE
nF:
	St = base.B2i32(gS == 0)
	if gS == 0 {
		br = T
		goto e
	}
	wj = St
	goto nG
kA:
	lD = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if bp == lD {
		D = lD
		goto b
	}
	Sv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if Sv == 1 {
		lE = 1
		*(*int32)(unsafe.Add(a, uint32(c)+204)) = lE
		*(*int32)(unsafe.Add(a, uint32(d))) = lE
		wl = 0
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = wl
		ei = 0
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = ei
		*(*int64)(unsafe.Add(a, uint32(d)+36)) = ei
		*(*int64)(unsafe.Add(a, uint32(d)+28)) = ei
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = ei
		*(*int64)(unsafe.Add(a, uint32(d)+12)) = ei
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = ei
		Sx = *(*int32)(unsafe.Add(a, uint32(bp)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = Sx
		aBX = *(*int64)(unsafe.Add(a, uint32(bp)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aBX
		aBY = *(*int64)(unsafe.Add(a, uint32(bp)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = aBY
		wm = *(*int32)(unsafe.Add(a, uint32(bp)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = wm
		Sy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = Sy
		*(*int32)(unsafe.Add(a, uint32(c)+156)) = wl
		Sz = *(*int32)(unsafe.Add(a, uint32(c)+152))
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = Sz + lE
		lF = *(*int32)(unsafe.Add(a, uint32(c)+144))
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = lF + 40
		SA = *(*int32)(unsafe.Add(a, uint32(lF)))
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = base.B2i32(SA == 2)
		bS = bp
		bT = c
		bU = lF
		bV = wm
		bW = S
		bX = G
		goto h
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(bp)+24))
	aBW = *(*int64)(unsafe.Add(a, uint32(bp)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16937975
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aBW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Sw
	D = lD
	goto b
kC:
	lH = 1
	m.StepsLeft = b - 1
	SC = Fn631(m, c, d, lH)
	a = m.M
	b = m.StepsLeft
	SD = m.G1
	if SD == lH {
		I = lG
		J = c
		K = d
		L = T
		N = S
		O = G
		P = lH
		goto c
	}
	lI = SC
	goto kD
kF:
	m.StepsLeft = b - 1
	SG = Fn631(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	SH = m.G1
	if SH == 1 {
		I = lJ
		J = c
		K = d
		L = lK
		N = S
		O = G
		P = 2
		goto c
	}
	lL = SG
	goto kG
kI:
	SK = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eE = SK
	goto kJ
kK:
	wo = SL
	goto kL
kM:
	SM = m.G1
	if base.B2i32(SM == 0)|base.B2i32(H == 3) != 0 {
		goto nH
	}
	gU = eE
nI:
	SP = m.G1
	if SP == 0 {
		goto nJ
	}
	wp = gU
nK:
	wq = wp
	goto kN
nH:
	m.StepsLeft = b - 1
	SN = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	SO = m.G1
	if SO == 1 {
		I = eE
		J = c
		K = d
		L = gT
		N = S
		O = G
		P = 3
		goto c
	}
	gU = SN
	goto nI
nJ:
	SQ = base.B2i32(gU == 0)
	if gU == 0 {
		br = gT
		goto e
	}
	wp = SQ
	goto nK
kO:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if eG == eF {
		D = eF
		goto b
	}
	SS = *(*int32)(unsafe.Add(a, uint32(eG)))
	wr = base.B2i32(4 < uint32(SS-2))
	if wr != 0 {
		lO = eG
		lP = eF
		lQ = wr
		goto kP
	}
	ST = *(*int32)(unsafe.Add(a, uint32(c)+200))
	lM = ST - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = lM
	SU = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = SU
	SV = *(*int32)(unsafe.Add(a, uint32(eG)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = SV
	aBZ = *(*int64)(unsafe.Add(a, uint32(eG)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aBZ
	m.StepsLeft = b - 1
	gV = Fn9751(m, 1)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		ws = 0
		*(*uint8)(unsafe.Add(a, uint32(gV))) = uint8(ws)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Jj = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Jj
		lN = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = lN
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Jj
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = lN
		Jk = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jk
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jk
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = gV
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = ws
		bS = gV
		bT = lN
		bU = d
		bV = eF
		bW = lM
		bX = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = eF
	goto b
kQ:
	wt = 1
	m.StepsLeft = b - 1
	SX = Fn632(m, c, d, wt, 0)
	a = m.M
	b = m.StepsLeft
	SY = m.G1
	if SY == wt {
		I = lO
		J = c
		K = d
		L = lP
		N = lQ
		O = G
		P = 4
		goto c
	}
	lR = SX
	goto kR
kT:
	S1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eH = S1
	goto kU
kV:
	wv = S2
	goto kW
kX:
	m.StepsLeft = b - 1
	S4 = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	S5 = m.G1
	if S5 == 1 {
		I = eH
		J = c
		K = d
		L = lS
		N = lT
		O = G
		P = 5
		goto c
	}
	gW = S4
	goto kY
kZ:
	if gW != 0 {
		lU = gW
		goto T
	}
	D = 0
	goto b
k0:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cl == 0 {
		goto nL
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cl)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = lV
	Jl = *(*int64)(unsafe.Add(a, uint32(cl)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = Jl
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = Jl
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = lV
	S8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if S8 == 6 {
		goto nM
	}
	wx = lV
	lX = 1
nN:
	lY = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Ta = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if lY != Ta {
		goto nO
	}
	wA = wx
	wB = lY
nP:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ue
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ue
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ue
	aB1 = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aB1
	Tc = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Tc
	aB2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aB2
	Td = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Td
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lX
	bS = wA
	bT = c
	bU = d
	bV = wB
	bW = lX
	bX = G
	goto h
nL:
	D = 0
	goto b
nM:
	aB0 = *(*int64)(unsafe.Add(a, uint32(cl)+28))
	ww = *(*int32)(unsafe.Add(a, uint32(cl)+36))
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = lW
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cl + 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = lW
	S9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = S9 + 1
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = ww
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = aB0
	wx = ww
	lX = lW
	goto nN
nO:
	lZ = lY
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l1 = lZ - 8
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = l1
	wy = *(*int32)(unsafe.Add(a, uint32(lZ-4)))
	wz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if wz != 0 {
		goto nR
	}
nS:
	if wy != 0 {
		goto nT
	}
nU:
	l2 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	Tb = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if l2 != Tb {
		lZ = l2
		goto nQ
	}
	wA = l1
	wB = l2
	goto nP
nR:
	m.StepsLeft = b - 1
	Fn9752(m, wz)
	a = m.M
	b = m.StepsLeft
	goto nS
nT:
	m.StepsLeft = b - 1
	Fn9752(m, wy)
	a = m.M
	b = m.StepsLeft
	goto nU
k2:
	wC = 1
	m.StepsLeft = b - 1
	Tf = Fn632(m, c, d, wC, 0)
	a = m.M
	b = m.StepsLeft
	Tg = m.G1
	if Tg == wC {
		I = l3
		J = c
		K = d
		L = l4
		N = l5
		O = G
		P = 6
		goto c
	}
	l6 = Tf
	goto k3
k5:
	ma = 1
	m.StepsLeft = b - 1
	Tj = Fn632(m, c, d, ma, ma)
	a = m.M
	b = m.StepsLeft
	Tk = m.G1
	if Tk == ma {
		I = l7
		J = c
		K = d
		L = l8
		N = l9
		O = G
		P = 7
		goto c
	}
	mb = Tj
	goto k6
k8:
	wD = 0
	m.StepsLeft = b - 1
	Tn = Fn632(m, c, d, wD, wD)
	a = m.M
	b = m.StepsLeft
	To = m.G1
	if To == 1 {
		I = mc
		J = c
		K = d
		L = md
		N = me
		O = G
		P = 8
		goto c
	}
	mf = Tn
	goto k9
lb:
	wE = 1
	m.StepsLeft = b - 1
	Tr = Fn633(m, c, d, wE)
	a = m.M
	b = m.StepsLeft
	Ts = m.G1
	if Ts == wE {
		I = mg
		J = c
		K = d
		L = mh
		N = mi
		O = G
		P = 9
		goto c
	}
	mj = Tr
	goto lc
le:
	m.StepsLeft = b - 1
	Tv = Fn633(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	Tw = m.G1
	if Tw == 1 {
		I = mk
		J = c
		K = d
		L = ml
		N = mm
		O = G
		P = 10
		goto c
	}
	mn = Tv
	goto lf
lh:
	Tz = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eI = Tz
	goto li
lj:
	wG = TA
	goto lk
ll:
	m.StepsLeft = b - 1
	TC = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	TD = m.G1
	if TD == 1 {
		I = eI
		J = c
		K = d
		L = mo
		N = gX
		O = G
		P = 11
		goto c
	}
	gY = TC
	goto lm
ln:
	if gY != 0 {
		mp = gY
		goto U
	}
	D = 0
	goto b
lo:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if mq != 0 {
		TG = *(*int32)(unsafe.Add(a, uint32(mq)))
		di = mq
		gZ = base.B2i32(TG != 14)
		goto lp
	}
	D = 0
	goto b
lq:
	if gZ != 0 {
		cm = di
		w1 = gZ
		mJ = gX
		mK = G
		goto lG
	}
	aB3 = *(*int64)(unsafe.Add(a, uint32(di)+28))
	wH = *(*int32)(unsafe.Add(a, uint32(di)+36))
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = mr
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = di + 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = mr
	TI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	wI = TI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = wI
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = wH
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aB3
	ms = wI
	bO = mr
	mt = wH
	goto lr
ls:
	m.StepsLeft = b - 1
	TK = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	TL = m.G1
	if TL == 1 {
		I = ms
		J = c
		K = d
		L = bO
		N = mt
		O = G
		P = 12
		goto c
	}
	mu = TK
	goto lt
lu:
	if mu == 0 {
		D = bO
		goto b
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if wJ == 0 {
		D = bO
		goto b
	}
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	mv = wK
	g0 = base.B2i32(17 < uint32(wK))
	goto lv
lw:
	if g0 == 0 {
		goto nV
	}
nW:
	wM = *(*int32)(unsafe.Add(a, uint32(c)+200))
	TO = *(*int32)(unsafe.Add(a, uint32(c)+196))
	mw = wM
	g1 = base.B2i32(wM != TO)
	goto lx
nV:
	wL = int32(1) << (uint(mv) % 32) & 213504
	if wL != 0 {
		wZ = wL
		g5 = bO
		mG = g0
		mH = G
		goto lE
	}
	goto nW
ly:
	if g1 == 0 {
		goto nX
	}
	mA = mw
	wS = g1
	wT = G
nY:
	*(*int32)(unsafe.Add(a, uint32(mA))) = 10
	wU = mA + 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = wU
	mB = wU
	mC = wS
	mD = wT
	goto lz
nX:
	g2 = c + 192
	g3 = c + 200
	eJ = c + 196
	wN = 0
	TQ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	mx = *(*int32)(unsafe.Add(a, uint32(g2)))
	wO = TQ - mx
	if 1073741822 < wO {
		g4 = wN
		goto Y
	}
	my = 1
	wP = wO << (uint(my) % 32)
	if uint32(wP) <= uint32(my) {
		goto nZ
	}
	mz = wP
n0:
	if mx != 0 {
		goto n1
	}
	m.StepsLeft = b - 1
	TS = Fn9751(m, mz)
	a = m.M
	b = m.StepsLeft
	eK = TS
n2:
	if eK == 0 {
		g4 = wN
		goto Y
	}
	TT = *(*int32)(unsafe.Add(a, uint32(g3)))
	TU = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = eK + (TT - TU)
	wQ = 1
	TV = *(*int32)(unsafe.Add(a, uint32(eJ)))
	TW = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK + (TV-TW)<<(uint(wQ)%32)
	*(*int32)(unsafe.Add(a, uint32(g2))) = eK
	g4 = wQ
Y:
	wR = base.B2i32(g4 == 0)
	if g4 == 0 {
		wW = g3
		mF = bO
		wX = wR
		wY = eJ
		goto lC
	}
	TX = *(*int32)(unsafe.Add(a, uint32(g3)))
	mA = TX
	wS = wR
	wT = eJ
	goto nY
nZ:
	mz = my
	goto n0
n1:
	m.StepsLeft = b - 1
	TR = Fn9754(m, mx, mz)
	a = m.M
	b = m.StepsLeft
	eK = TR
	goto n2
lA:
	wV = 1
	m.StepsLeft = b - 1
	TZ = Fn632(m, c, d, wV, 0)
	a = m.M
	b = m.StepsLeft
	T0 = m.G1
	if T0 == wV {
		I = mB
		J = c
		K = d
		L = bO
		N = mC
		O = mD
		P = 13
		goto c
	}
	mE = TZ
	goto lB
lD:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = mF
	goto b
lF:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 10
	m.StepsLeft = b - 1
	g6 = Fn9751(m, 1)
	a = m.M
	b = m.StepsLeft
	if g6 != 0 {
		w0 = 0
		*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(w0)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Jm = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Jm
		mI = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = mI
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Jm
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = mI
		Jn = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jn
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jn
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = g6
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = w0
		bS = g6
		bT = mI
		bU = d
		bV = g5
		bW = mG
		bX = mH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = g5
	goto b
lH:
	T5 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	w2 = T5 - 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = w2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = w3
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ej
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ej
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ej
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ej
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ej
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ej
	aB4 = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aB4
	T6 = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = T6
	aB5 = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aB5
	T7 = *(*int32)(unsafe.Add(a, uint32(cm)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = T7
	bS = cm
	bT = c
	bU = d
	bV = w3
	bW = mJ
	bX = mK
	goto h
lJ:
	w4 = 1
	m.StepsLeft = b - 1
	T9 = Fn634(m, c, d, w4)
	a = m.M
	b = m.StepsLeft
	Ua = m.G1
	if Ua == w4 {
		I = mL
		J = c
		K = d
		L = mM
		N = mN
		O = mO
		P = 14
		goto c
	}
	mP = T9
	goto lK
lM:
	m.StepsLeft = b - 1
	Ud = Fn634(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	Ue = m.G1
	if Ue == 1 {
		I = mQ
		J = c
		K = d
		L = mR
		N = mS
		O = mT
		P = 15
		goto c
	}
	mU = Ud
	goto lN
lP:
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eL = Uh
	goto lQ
lR:
	w6 = Ui
	goto lS
lT:
	m.StepsLeft = b - 1
	Uk = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	Ul = m.G1
	if Ul == 1 {
		I = eL
		J = c
		K = d
		L = mV
		N = g7
		O = cn
		P = 16
		goto c
	}
	g8 = Uk
	goto lU
lV:
	if g8 != 0 {
		mW = g8
		goto V
	}
	D = 0
	goto b
lW:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if mX != 0 {
		Uo = *(*int32)(unsafe.Add(a, uint32(mX)))
		dj = mX
		g9 = base.B2i32(Uo != 17)
		goto lX
	}
	D = 0
	goto b
lY:
	if g9 != 0 {
		hh = dj
		xq = g9
		xr = g7
		xs = cn
		goto me
	}
	aB6 = *(*int64)(unsafe.Add(a, uint32(dj)+28))
	w7 = *(*int32)(unsafe.Add(a, uint32(dj)+36))
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = mY
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dj + 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = mY
	Uq = *(*int32)(unsafe.Add(a, uint32(c)+152))
	w8 = Uq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = w8
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = w7
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aB6
	mZ = w8
	bP = mY
	m0 = w7
	goto lZ
l0:
	m.StepsLeft = b - 1
	Us = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	Ut = m.G1
	if Ut == 1 {
		I = mZ
		J = c
		K = d
		L = bP
		N = m0
		O = cn
		P = 17
		goto c
	}
	m1 = Us
	goto l1
l2:
	if m1 == 0 {
		D = bP
		goto b
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if w9 == 0 {
		D = bP
		goto b
	}
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	m2 = xa
	ha = base.B2i32(17 < uint32(xa))
	goto l3
l4:
	if ha == 0 {
		goto n3
	}
n4:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+200))
	Uw = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m3 = xc
	hb = base.B2i32(xc != Uw)
	goto l5
n3:
	xb = int32(1) << (uint(m2) % 32) & 197120
	if xb != 0 {
		xo = xb
		hf = bP
		ne = ha
		nf = cn
		goto mc
	}
	goto n4
l6:
	if hb == 0 {
		goto n5
	}
	m7 = m3
	xi = hb
	xj = cn
n6:
	*(*int32)(unsafe.Add(a, uint32(m7))) = 12
	xk = m7 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = xk
	m8 = xk
	m9 = xi
	na = xj
	goto l7
n5:
	hc = c + 192
	hd = c + 200
	eM = c + 196
	xd = 0
	Uy = *(*int32)(unsafe.Add(a, uint32(eM)))
	m4 = *(*int32)(unsafe.Add(a, uint32(hc)))
	xe = Uy - m4
	if 1073741822 < xe {
		he = xd
		goto Z
	}
	m5 = 1
	xf = xe << (uint(m5) % 32)
	if uint32(xf) <= uint32(m5) {
		goto n7
	}
	m6 = xf
n8:
	if m4 != 0 {
		goto n9
	}
	m.StepsLeft = b - 1
	UA = Fn9751(m, m6)
	a = m.M
	b = m.StepsLeft
	eN = UA
oa:
	if eN == 0 {
		he = xd
		goto Z
	}
	UB = *(*int32)(unsafe.Add(a, uint32(hd)))
	UC = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = eN + (UB - UC)
	xg = 1
	UD = *(*int32)(unsafe.Add(a, uint32(eM)))
	UE = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN + (UD-UE)<<(uint(xg)%32)
	*(*int32)(unsafe.Add(a, uint32(hc))) = eN
	he = xg
Z:
	xh = base.B2i32(he == 0)
	if he == 0 {
		xl = hd
		nd = bP
		xm = xh
		xn = eM
		goto ma
	}
	UF = *(*int32)(unsafe.Add(a, uint32(hd)))
	m7 = UF
	xi = xh
	xj = eM
	goto n6
n7:
	m6 = m5
	goto n8
n9:
	m.StepsLeft = b - 1
	Uz = Fn9754(m, m4, m6)
	a = m.M
	b = m.StepsLeft
	eN = Uz
	goto oa
l8:
	nb = 1
	m.StepsLeft = b - 1
	UH = Fn632(m, c, d, nb, nb)
	a = m.M
	b = m.StepsLeft
	UI = m.G1
	if UI == nb {
		I = m8
		J = c
		K = d
		L = bP
		N = m9
		O = na
		P = 18
		goto c
	}
	nc = UH
	goto l9
mb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = nd
	goto b
md:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 12
	m.StepsLeft = b - 1
	hg = Fn9751(m, 1)
	a = m.M
	b = m.StepsLeft
	if hg != 0 {
		xp = 0
		*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(xp)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Jo = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Jo
		ng = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = ng
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Jo
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = ng
		Jp = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jp
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jp
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = hg
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = xp
		bS = hg
		bT = ng
		bU = d
		bV = hf
		bW = ne
		bX = nf
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = hf
	goto b
mf:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 12
	UN = *(*int32)(unsafe.Add(a, uint32(hh)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = UN
	aB7 = *(*int64)(unsafe.Add(a, uint32(hh)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aB7
	xt = 1
	m.StepsLeft = b - 1
	nh = Fn9751(m, xt)
	a = m.M
	b = m.StepsLeft
	if nh != 0 {
		xu = 0
		*(*uint8)(unsafe.Add(a, uint32(nh))) = uint8(xu)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Jq = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Jq
		xv = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = xv
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Jq
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = xv
		Jr = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jr
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jr
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = nh
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = xu
		D = xt
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = 0
	goto b
mh:
	xw = 1
	m.StepsLeft = b - 1
	UP = Fn635(m, c, d, xw)
	a = m.M
	b = m.StepsLeft
	UQ = m.G1
	if UQ == xw {
		I = ni
		J = c
		K = d
		L = nj
		N = nk
		O = nl
		P = 19
		goto c
	}
	nm = UP
	goto mi
mk:
	m.StepsLeft = b - 1
	UT = Fn635(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	UU = m.G1
	if UU == 1 {
		I = nn
		J = c
		K = d
		L = no
		N = np
		O = nq
		P = 20
		goto c
	}
	nr = UT
	goto ml
mn:
	UX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eO = UX
	goto mo
mp:
	xy = UY
	goto mq
mr:
	UZ = m.G1
	if base.B2i32(UZ == 0)|base.B2i32(H == 21) != 0 {
		goto ob
	}
	hj = eO
oc:
	U2 = m.G1
	if U2 == 0 {
		goto od
	}
	xz = hj
oe:
	xA = xz
	goto ms
ob:
	m.StepsLeft = b - 1
	U0 = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	U1 = m.G1
	if U1 == 1 {
		I = eO
		J = c
		K = d
		L = hi
		N = ns
		O = nt
		P = 21
		goto c
	}
	hj = U0
	goto oc
od:
	U3 = base.B2i32(hj == 0)
	if hj == 0 {
		br = hi
		goto e
	}
	xz = U3
	goto oe
mt:
	nu = 0
	nv = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if nv == nu {
		D = nu
		goto b
	}
	xB = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = nv
	eP = nu
	nx = xB
	eQ = base.B2i32(17 < uint32(xB))
	goto mu
mv:
	if eQ == 0 {
		goto of
	}
og:
	xD = *(*int32)(unsafe.Add(a, uint32(c)+200))
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ny = xD
	hk = base.B2i32(xD != U6)
	goto mw
of:
	xC = int32(1) << (uint(nx) % 32) & 165888
	if xC != 0 {
		eS = nw
		xO = eP
		xP = xC
		goto mD
	}
	goto og
mx:
	if hk == 0 {
		goto oh
	}
	nD = ny
	xJ = hk
oi:
	*(*int32)(unsafe.Add(a, uint32(nD))) = 17
	xK = nD + 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = xK
	nE = xK
	nF = xJ
	goto my
oh:
	hl = c + 192
	hm = c + 200
	nz = c + 196
	xE = 0
	U8 = *(*int32)(unsafe.Add(a, uint32(nz)))
	nA = *(*int32)(unsafe.Add(a, uint32(hl)))
	xF = U8 - nA
	if 1073741822 < xF {
		hn = xE
		goto aa
	}
	nB = 1
	xG = xF << (uint(nB) % 32)
	if uint32(xG) <= uint32(nB) {
		goto oj
	}
	nC = xG
ok:
	if nA != 0 {
		goto ol
	}
	m.StepsLeft = b - 1
	Va = Fn9751(m, nC)
	a = m.M
	b = m.StepsLeft
	eR = Va
om:
	if eR == 0 {
		hn = xE
		goto aa
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(hm)))
	Vc = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = eR + (Vb - Vc)
	xH = 1
	Vd = *(*int32)(unsafe.Add(a, uint32(nz)))
	Ve = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = eR + (Vd-Ve)<<(uint(xH)%32)
	*(*int32)(unsafe.Add(a, uint32(hl))) = eR
	hn = xH
aa:
	xI = base.B2i32(hn == 0)
	if hn == 0 {
		xM = hm
		nH = eP
		xN = xI
		goto mB
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(hm)))
	nD = Vf
	xJ = xI
	goto oi
oj:
	nC = nB
	goto ok
ol:
	m.StepsLeft = b - 1
	U9 = Fn9754(m, nA, nC)
	a = m.M
	b = m.StepsLeft
	eR = U9
	goto om
mz:
	xL = 0
	m.StepsLeft = b - 1
	Vh = Fn632(m, c, d, xL, xL)
	a = m.M
	b = m.StepsLeft
	Vi = m.G1
	if Vi == 1 {
		I = nE
		J = c
		K = d
		L = eP
		N = nF
		O = eQ
		P = 22
		goto c
	}
	nG = Vh
	goto mA
mC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = nH
	goto b
mE:
	aB8 = *(*int64)(unsafe.Add(a, uint32(eS)+28))
	xQ = *(*int32)(unsafe.Add(a, uint32(eS)+36))
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ho
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = eS + 40
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ho
	Vm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	xR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Vm + xR
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = xQ
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aB8
	m.StepsLeft = b - 1
	hp = Fn9751(m, xR)
	a = m.M
	b = m.StepsLeft
	if hp != 0 {
		xS = 0
		*(*uint8)(unsafe.Add(a, uint32(hp))) = uint8(xS)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Js = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Js
		nI = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = nI
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Js
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = nI
		Jt = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jt
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jt
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = hp
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = xS
		bS = hp
		bT = nI
		bU = d
		bV = ho
		bW = xQ
		bX = eQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = ho
	goto b
mG:
	Vo = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eU = Vo
	goto mH
mI:
	xU = Vp
	goto mJ
mK:
	Vq = m.G1
	if base.B2i32(Vq == 0)|base.B2i32(H == 23) != 0 {
		goto on
	}
	hr = eU
oo:
	Vt = m.G1
	if Vt == 0 {
		goto op
	}
	xV = hr
oq:
	xW = xV
	goto mL
on:
	m.StepsLeft = b - 1
	Vr = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	Vs = m.G1
	if Vs == 1 {
		I = eU
		J = c
		K = d
		L = hq
		N = nJ
		O = eT
		P = 23
		goto c
	}
	hr = Vr
	goto oo
op:
	Vu = base.B2i32(hr == 0)
	if hr == 0 {
		br = hq
		goto e
	}
	xV = Vu
	goto oq
mM:
	nK = 0
	hs = *(*int32)(unsafe.Add(a, uint32(c)+144))
	Vw = base.B2i32(hs == nK)
	if hs == nK {
		D = nK
		goto b
	}
	Vx = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = hs
	hu = base.B2i32(Vx != 17)
	eV = Vw
	goto mN
mO:
	if hu != 0 {
		eX = ht
		nZ = hu
		n0 = eV
		goto W
	}
	nL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = nL
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = nL
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ht + 40
	Vz = *(*int32)(unsafe.Add(a, uint32(c)+152))
	xX = Vz + 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = xX
	nM = xX
	bQ = nL
	goto mP
mQ:
	m.StepsLeft = b - 1
	VB = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	VC = m.G1
	if VC == 1 {
		I = nM
		J = c
		K = d
		L = bQ
		N = eV
		O = eT
		P = 24
		goto c
	}
	nN = VB
	goto mR
mS:
	if nN == 0 {
		D = bQ
		goto b
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if nO == 0 {
		D = bQ
		goto b
	}
	VE = *(*int32)(unsafe.Add(a, uint32(nO)))
	switch VE - 11 {
	case 0, 4:
		eX = nO
		nZ = bQ
		n0 = eV
		goto W
	default:
	}
	xY = *(*int32)(unsafe.Add(a, uint32(c)+200))
	VF = *(*int32)(unsafe.Add(a, uint32(c)+196))
	nP = xY
	hv = base.B2i32(xY != VF)
	goto mT
mU:
	if hv == 0 {
		goto or
	}
	nV = nP
os:
	*(*int32)(unsafe.Add(a, uint32(nV))) = 18
	x3 = nV + 4
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = x3
	nW = x3
	goto mV
or:
	hw = c + 192
	hx = c + 200
	nQ = c + 196
	xZ = 0
	VH = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(hw)))
	x0 = VH - nR
	if 1073741822 < x0 {
		nU = xZ
		goto ab
	}
	nS = 1
	x1 = x0 << (uint(nS) % 32)
	if uint32(x1) <= uint32(nS) {
		goto ot
	}
	nT = x1
ou:
	if nR != 0 {
		goto ov
	}
	m.StepsLeft = b - 1
	VJ = Fn9751(m, nT)
	a = m.M
	b = m.StepsLeft
	eW = VJ
ow:
	if eW == 0 {
		nU = xZ
		goto ab
	}
	VK = *(*int32)(unsafe.Add(a, uint32(hx)))
	VL = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = eW + (VK - VL)
	x2 = 1
	VM = *(*int32)(unsafe.Add(a, uint32(nQ)))
	VN = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = eW + (VM-VN)<<(uint(x2)%32)
	*(*int32)(unsafe.Add(a, uint32(hw))) = eW
	nU = x2
ab:
	if nU == 0 {
		x5 = hx
		nY = bQ
		goto mY
	}
	VO = *(*int32)(unsafe.Add(a, uint32(hx)))
	nV = VO
	goto os
ot:
	nT = nS
	goto ou
ov:
	m.StepsLeft = b - 1
	VI = Fn9754(m, nR, nT)
	a = m.M
	b = m.StepsLeft
	eW = VI
	goto ow
mW:
	x4 = 0
	m.StepsLeft = b - 1
	VQ = Fn632(m, c, d, x4, x4)
	a = m.M
	b = m.StepsLeft
	VR = m.G1
	if VR == 1 {
		I = nW
		J = c
		K = d
		L = bQ
		N = hv
		O = eT
		P = 25
		goto c
	}
	nX = VQ
	goto mX
mZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = nY
	goto b
m0:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 18
	VV = *(*int32)(unsafe.Add(a, uint32(eX)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = VV
	aB9 = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aB9
	n1 = 1
	m.StepsLeft = b - 1
	n2 = Fn9751(m, n1)
	a = m.M
	b = m.StepsLeft
	if n2 != 0 {
		x6 = 0
		*(*uint8)(unsafe.Add(a, uint32(n2))) = uint8(x6)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		Ju = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Ju
		x7 = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = x7
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = Ju
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = x7
		Jv = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = Jv
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = Jv
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = n2
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = x6
		D = n1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	br = n1
	goto e
m2:
	VX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	eY = VX
	goto m3
m4:
	x9 = VY
	goto m5
m6:
	VZ = m.G1
	if base.B2i32(VZ == 0)|base.B2i32(H == 26) != 0 {
		goto ox
	}
	hy = eY
oy:
	V2 = m.G1
	if V2 == 0 {
		goto oz
	}
	ya = hy
oA:
	yb = ya
	goto m7
ox:
	m.StepsLeft = b - 1
	V0 = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	V1 = m.G1
	if V1 == 1 {
		I = eY
		J = c
		K = d
		L = dk
		N = n3
		O = n4
		P = 26
		goto c
	}
	hy = V0
	goto oy
oz:
	V3 = base.B2i32(hy == 0)
	if hy == 0 {
		br = dk
		goto e
	}
	ya = V3
	goto oA
m8:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if eZ == 0 {
		br = dk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ek
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = ek
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ek
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ek
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ek
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ek
	aCa = *(*int64)(unsafe.Add(a, uint32(eZ)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aCa
	V5 = *(*int32)(unsafe.Add(a, uint32(eZ)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = V5
	aCb = *(*int64)(unsafe.Add(a, uint32(eZ)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aCb
	V6 = *(*int32)(unsafe.Add(a, uint32(eZ)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = V6
	D = dk
	goto b
na:
	yc = 1
	m.StepsLeft = b - 1
	V8 = Fn636(m, c, d, yc)
	a = m.M
	b = m.StepsLeft
	V9 = m.G1
	if V9 == yc {
		I = n5
		J = c
		K = d
		L = n6
		N = n7
		O = n8
		P = 27
		goto c
	}
	n9 = V8
	goto nb
nd:
	m.StepsLeft = b - 1
	Wc = Fn636(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	Wd = m.G1
	if Wd == 1 {
		I = oa
		J = c
		K = d
		L = ob
		N = oc
		O = od
		P = 28
		goto c
	}
	oe = Wc
	goto ne
ng:
	Wg = m.G1
	if Wg == 2 {
		goto oB
	}
	yd = be
	Z = c
	ad = d
	hz = be
	ye = be
	oj = be
oC:
	Wr = m.G1
	if Wr == 2 {
		goto oD
	}
	hA = be
oE:
	Wy = m.G1
	if Wy == 0 {
		goto oF
	}
	e0 = yd
	bf = ye
oG:
	WB = m.G1
	if e0 != 0 {
		goto oH
	}
	yg = 1
oI:
	if yg == 0 {
		ok = e0
		goto ac
	}
	WC = m.G1
	yh = 0
	if base.B2i32(WC == yh)|base.B2i32(hA == yh) != 0 {
		goto oJ
	}
	hB = e0
oK:
	WF = m.G1
	if WF == 0 {
		goto oL
	}
	ok = hB
ac:
	WG = m.G1
	if WG == 0 {
		goto oM
	}
	e2 = ok
	om = hz
	on = oj
oN:
	WJ = m.G1
	if WJ == 0 {
		goto oO
	}
	op = om
	bR = on
oP:
	WL = m.G1
	if base.B2i32(WL == 0)|base.B2i32(hA == 1) != 0 {
		goto oQ
	}
	oq = op
oR:
	WO = m.G1
	if WO == 0 {
		goto oS
	}
	os = e2
	ot = oq
oT:
	WR = m.G1
	if WR == 0 {
		goto oU
	}
	oz = os
oV:
	W0 = m.G1
	if base.B2i32(W0 == 0)|base.B2i32(hA == 2) != 0 {
		goto oW
	}
	oA = bR
oX:
	W3 = m.G1
	if W3 == 0 {
		bq = oA
		goto f
	}
	ys = oz
	oB = oA
oY:
	W4 = m.G1
	if W4 == 0 {
		goto oZ
	}
	hG = ys
	oC = oB
ad:
	W5 = m.G1
	if W5 == 0 {
		goto o0
	}
	yw = oC
o1:
	bq = yw
f:
	W7 = m.G1
	if W7 == 0 {
		goto o2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Xh = m.G1
	if Xh == 1 {
		I = of
		J = c
		K = d
		L = og
		N = oh
		O = oi
		P = 29
		goto c
	}
	oI = yx
	goto nh
oB:
	Wh = m.G2
	Wi = m.G2
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)))
	*(*int32)(unsafe.Add(a, uint32(Wh))) = Wj - 24
	Wk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(Wk)))
	Wl = *(*int32)(unsafe.Add(a, uint32(dl)))
	Wm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	Wn = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	Wo = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	Wp = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	Wq = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	yd = Wq
	Z = Wl
	ad = Wp
	hz = Wm
	ye = Wn
	oj = Wo
	goto oC
s:
	W8 = m.G2
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)))
	*(*int32)(unsafe.Add(a, uint32(W9))) = oH
	Xa = m.G2
	Xb = m.G2
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)))
	*(*int32)(unsafe.Add(a, uint32(Xa))) = Xc + 4
	Xd = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(Xd)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Z
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = oF
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = oE
	*(*int32)(unsafe.Add(a, uint32(dm)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = oG
	Xe = m.G2
	Xf = m.G2
	Xg = *(*int32)(unsafe.Add(a, uint32(Xf)))
	*(*int32)(unsafe.Add(a, uint32(Xe))) = Xg + 24
	yx = 0
	goto ae
oD:
	Ws = m.G2
	Wt = m.G2
	Wu = *(*int32)(unsafe.Add(a, uint32(Wt)))
	*(*int32)(unsafe.Add(a, uint32(Ws))) = Wu - 4
	Wv = m.G2
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)))
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)))
	hA = Wx
	goto oE
oF:
	Wz = m.G0
	yf = Wz - 16
	m.G0 = yf
	WA = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	e0 = WA
	bf = yf
	goto oG
oH:
	yg = WB
	goto oI
oJ:
	m.StepsLeft = b - 1
	WD = Fn893(m, Z)
	a = m.M
	b = m.StepsLeft
	WE = m.G1
	if WE == 1 {
		oE = e0
		oF = hz
		oG = oj
		oH = 0
		goto s
	}
	hB = WD
	goto oK
oL:
	if hB != 0 {
		ok = hB
		goto ac
	}
	bq = 0
	goto f
oM:
	hC = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	if e1 == hC {
		bq = hC
		goto f
	}
	if hz == 0 {
		WI = *(*int32)(unsafe.Add(a, uint32(e1)))
		e2 = e1
		om = base.B2i32(WI != 17)
		on = hC
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+204)) = 20
	WH = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = WH
	aCc = *(*int64)(unsafe.Add(a, uint32(e1)+16))
	*(*int64)(unsafe.Add(a, uint32(bf))) = aCc
	m.StepsLeft = b - 1
	ol = Fn9751(m, 1)
	a = m.M
	b = m.StepsLeft
	if ol != 0 {
		yi = 0
		*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(yi)
		*(*int64)(unsafe.Add(a, uint32(ad))) = 6
		Jw = *(*int64)(unsafe.Add(a, uint32(bf)))
		*(*int64)(unsafe.Add(a, uint32(ad)+32)) = Jw
		yj = *(*int32)(unsafe.Add(a, uint32(bf)+8))
		*(*int32)(unsafe.Add(a, uint32(ad)+40)) = yj
		*(*int64)(unsafe.Add(a, uint32(ad)+44)) = Jw
		*(*int32)(unsafe.Add(a, uint32(ad)+52)) = yj
		Jx = 4294967296
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = Jx
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = Jx
		*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ol
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = yi
		bq = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	bq = hC
	goto f
oO:
	if om != 0 {
		hG = e2
		oC = on
		goto ad
	}
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = oo
	*(*int32)(unsafe.Add(a, uint32(Z)+128)) = oo
	*(*int32)(unsafe.Add(a, uint32(Z)+144)) = e2 + 40
	WK = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	yk = WK + 1
	*(*int32)(unsafe.Add(a, uint32(Z)+152)) = yk
	op = yk
	bR = oo
	goto oP
oQ:
	m.StepsLeft = b - 1
	WM = Fn893(m, Z)
	a = m.M
	b = m.StepsLeft
	yl = 1
	WN = m.G1
	if WN == yl {
		oE = e2
		oF = op
		oG = bR
		oH = yl
		goto s
	}
	oq = WM
	goto oR
oS:
	if oq == 0 {
		bq = bR
		goto f
	}
	or = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	if or == 0 {
		bq = bR
		goto f
	}
	WP = *(*int32)(unsafe.Add(a, uint32(or)))
	switch WP - 13 {
	case 0, 2:
		hG = or
		oC = bR
		goto ad
	default:
	}
	ym = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	WQ = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	os = ym
	ot = base.B2i32(ym != WQ)
	goto oT
oU:
	if ot == 0 {
		goto o3
	}
	hF = os
o4:
	*(*int32)(unsafe.Add(a, uint32(hF))) = 20
	*(*int32)(unsafe.Add(a, uint32(Z)+200)) = hF + 4
	oz = hF
	goto oV
o3:
	hD = Z + 192
	hE = Z + 200
	ou = Z + 196
	yn = 0
	WS = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(hD)))
	yo = WS - ov
	if 1073741822 < yo {
		oy = yn
		goto af
	}
	ow = 1
	yp = yo << (uint(ow) % 32)
	if uint32(yp) <= uint32(ow) {
		goto o5
	}
	ox = yp
o6:
	if ov != 0 {
		goto o7
	}
	m.StepsLeft = b - 1
	WU = Fn9751(m, ox)
	a = m.M
	b = m.StepsLeft
	e3 = WU
o8:
	if e3 == 0 {
		oy = yn
		goto af
	}
	WV = *(*int32)(unsafe.Add(a, uint32(hE)))
	WW = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = e3 + (WV - WW)
	yq = 1
	WX = *(*int32)(unsafe.Add(a, uint32(ou)))
	WY = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = e3 + (WX-WY)<<(uint(yq)%32)
	*(*int32)(unsafe.Add(a, uint32(hD))) = e3
	oy = yq
af:
	if oy == 0 {
		ys = hE
		oB = bR
		goto oY
	}
	WZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = WZ
	goto o4
o5:
	ox = ow
	goto o6
o7:
	m.StepsLeft = b - 1
	WT = Fn9754(m, ov, ox)
	a = m.M
	b = m.StepsLeft
	e3 = WT
	goto o8
oW:
	yr = 0
	m.StepsLeft = b - 1
	W1 = Fn632(m, Z, ad, yr, yr)
	a = m.M
	b = m.StepsLeft
	W2 = m.G1
	if W2 == 1 {
		oE = oz
		oF = ot
		oG = bR
		oH = 2
		goto s
	}
	oA = W1
	goto oX
oZ:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	bq = oB
	goto f
o0:
	*(*int32)(unsafe.Add(a, uint32(Z)+204)) = 20
	W6 = *(*int32)(unsafe.Add(a, uint32(hG)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = W6
	aCd = *(*int64)(unsafe.Add(a, uint32(hG)+16))
	*(*int64)(unsafe.Add(a, uint32(bf))) = aCd
	yt = 1
	m.StepsLeft = b - 1
	oD = Fn9751(m, yt)
	a = m.M
	b = m.StepsLeft
	if oD != 0 {
		yu = 0
		*(*uint8)(unsafe.Add(a, uint32(oD))) = uint8(yu)
		*(*int64)(unsafe.Add(a, uint32(ad))) = 6
		Jy = *(*int64)(unsafe.Add(a, uint32(bf)))
		*(*int64)(unsafe.Add(a, uint32(ad)+32)) = Jy
		yv = *(*int32)(unsafe.Add(a, uint32(bf)+8))
		*(*int32)(unsafe.Add(a, uint32(ad)+40)) = yv
		*(*int64)(unsafe.Add(a, uint32(ad)+44)) = Jy
		*(*int32)(unsafe.Add(a, uint32(ad)+52)) = yv
		Jz = 4294967296
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = Jz
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = Jz
		*(*int32)(unsafe.Add(a, uint32(ad)+12)) = oD
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = yu
		yw = yt
		goto o1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	bq = 0
	goto f
o2:
	m.G0 = bf + 16
	yx = bq
	goto ae
nj:
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+156))
	e4 = Xk
	goto nk
nl:
	yz = Xl
	goto nm
nn:
	Xm = m.G1
	if base.B2i32(Xm == 0)|base.B2i32(H == 30) != 0 {
		goto o9
	}
	oL = e4
pa:
	Xp = m.G1
	if Xp|oL == 0 {
		br = hH
		goto e
	}
	yA = oL
	goto no
o9:
	m.StepsLeft = b - 1
	Xn = Fn893(m, c)
	a = m.M
	b = m.StepsLeft
	Xo = m.G1
	if Xo == 1 {
		I = e4
		J = c
		K = d
		L = hH
		N = oJ
		O = oK
		P = 30
		goto c
	}
	oL = Xn
	goto pa
np:
	hI = 0
	oM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if oM == hI {
		D = hI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 20
	Xr = *(*int32)(unsafe.Add(a, uint32(oM)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = Xr
	aCe = *(*int64)(unsafe.Add(a, uint32(oM)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = aCe
	m.StepsLeft = b - 1
	hJ = Fn9751(m, 1)
	a = m.M
	b = m.StepsLeft
	if hJ != 0 {
		yB = 0
		*(*uint8)(unsafe.Add(a, uint32(hJ))) = uint8(yB)
		*(*int64)(unsafe.Add(a, uint32(d))) = 6
		JA = *(*int64)(unsafe.Add(a, uint32(E)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = JA
		oN = *(*int32)(unsafe.Add(a, uint32(E)+40))
		*(*int32)(unsafe.Add(a, uint32(d)+40)) = oN
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = JA
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = oN
		JB = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = JB
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = JB
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = hJ
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = yB
		yC = hJ
		yD = oN
		yE = hI
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	D = hI
	goto b
nr:
	D = 1
	goto b
nt:
	yF = 0
	Xu = m.G1
	if Xu == 2 {
		goto pb
	}
	yG = yF
pc:
	XB = m.G1
	if XB == 2 {
		goto pd
	}
	yH = yF
pe:
	XI = m.G1
	if XI == 0 {
		goto pf
	}
	oU = yG
pg:
	XK = m.G1
	yI = 0
	if base.B2i32(XK == yI)|base.B2i32(yH == yI) != 0 {
		goto ph
	}
pi:
	XN = m.G1
	if XN == 0 {
		goto pj
	}
pk:
	XY = m.G1
	if XY == 1 {
		I = oO
		J = oP
		K = oQ
		L = oR
		N = oS
		O = oT
		P = 31
		goto c
	}
	goto nu
pb:
	Xv = m.G2
	Xw = m.G2
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)))
	*(*int32)(unsafe.Add(a, uint32(Xv))) = Xx - 4
	Xy = m.G2
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)))
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)))
	yG = XA
	goto pc
pl:
	XO = m.G2
	XP = *(*int32)(unsafe.Add(a, uint32(XO)))
	*(*int32)(unsafe.Add(a, uint32(XP))) = 0
	XQ = m.G2
	XR = m.G2
	XS = *(*int32)(unsafe.Add(a, uint32(XR)))
	yJ = 4
	*(*int32)(unsafe.Add(a, uint32(XQ))) = XS + yJ
	XT = m.G2
	XU = *(*int32)(unsafe.Add(a, uint32(XT)))
	*(*int32)(unsafe.Add(a, uint32(XU))) = oU
	XV = m.G2
	XW = m.G2
	XX = *(*int32)(unsafe.Add(a, uint32(XW)))
	*(*int32)(unsafe.Add(a, uint32(XV))) = XX + yJ
	goto pk
pd:
	XC = m.G2
	XD = m.G2
	XE = *(*int32)(unsafe.Add(a, uint32(XD)))
	*(*int32)(unsafe.Add(a, uint32(XC))) = XE - 4
	XF = m.G2
	XG = *(*int32)(unsafe.Add(a, uint32(XF)))
	XH = *(*int32)(unsafe.Add(a, uint32(XG)))
	yH = XH
	goto pe
pf:
	XJ = m.G0
	dn = XJ - 16
	m.G0 = dn
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = 172
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = 16870959
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = 16906745
	*(*int32)(unsafe.Add(a, uint32(dn))) = 16827742
	oU = dn
	goto pg
ph:
	m.StepsLeft = b - 1
	XL = Fn9710(m, 18698112, 17008085, oU)
	a = m.M
	b = m.StepsLeft
	XM = m.G1
	if XM == 1 {
		goto pl
	}
	goto pi
pj:
	base.Wasm_trap_unreachable()
	for {
	}
nv:
	base.Wasm_trap_unreachable()
	for {
	}
nx:
	yP = 0
	X1 = m.G1
	if X1 == 2 {
		goto pm
	}
	yQ = yP
pn:
	X8 = m.G1
	if X8 == 2 {
		goto po
	}
	yR = yP
pp:
	Yf = m.G1
	if Yf == 0 {
		goto pq
	}
	oW = yQ
pr:
	Yh = m.G1
	yS = 0
	if base.B2i32(Yh == yS)|base.B2i32(yR == yS) != 0 {
		goto ps
	}
pt:
	Yk = m.G1
	if Yk == 0 {
		goto pu
	}
pv:
	Yv = m.G1
	if Yv == 1 {
		I = yK
		J = yL
		K = yM
		L = oV
		N = yN
		O = yO
		P = 32
		goto c
	}
	goto ny
pm:
	X2 = m.G2
	X3 = m.G2
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	*(*int32)(unsafe.Add(a, uint32(X2))) = X4 - 4
	X5 = m.G2
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)))
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)))
	yQ = X7
	goto pn
pw:
	Yl = m.G2
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)))
	*(*int32)(unsafe.Add(a, uint32(Ym))) = 0
	Yn = m.G2
	Yo = m.G2
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)))
	yT = 4
	*(*int32)(unsafe.Add(a, uint32(Yn))) = Yp + yT
	Yq = m.G2
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)))
	*(*int32)(unsafe.Add(a, uint32(Yr))) = oW
	Ys = m.G2
	Yt = m.G2
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)))
	*(*int32)(unsafe.Add(a, uint32(Ys))) = Yu + yT
	goto pv
po:
	X9 = m.G2
	Ya = m.G2
	Yb = *(*int32)(unsafe.Add(a, uint32(Ya)))
	*(*int32)(unsafe.Add(a, uint32(X9))) = Yb - 4
	Yc = m.G2
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)))
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)))
	yR = Ye
	goto pp
pq:
	Yg = m.G0
	do = Yg - 16
	m.G0 = do
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = 173
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = 16870959
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = 16906745
	*(*int32)(unsafe.Add(a, uint32(do))) = 16789706
	oW = do
	goto pr
ps:
	m.StepsLeft = b - 1
	Yi = Fn9710(m, 18698112, 17008085, oW)
	a = m.M
	b = m.StepsLeft
	Yj = m.G1
	if Yj == 1 {
		goto pw
	}
	goto pt
pu:
	base.Wasm_trap_unreachable()
	for {
	}
nz:
	base.Wasm_trap_unreachable()
	for {
	}
nA:
	yU = br
	goto nB
nC:
	m.G0 = E + 48
	yV = D
	goto X
cH:
	YK = base.B2i32(hK == 0)
	if hK == 0 {
		d9 = YK
		cP = oX
		ki = e
		cQ = hL
		cR = z
		cS = e5
		cT = dp
		tw = au
		cU = f
		cV = V
		cW = y
		cX = x
		bt = A
		tx = av
		ty = aw
		tz = ax
		tA = ay
		cY = R
		cZ = U
		tB = az
		tC = aA
		tD = aB
		tE = aC
		c0 = B
		b3 = C
		tF = aD
		goto F
	}
	yW = *(*int32)(unsafe.Add(a, uint32(e)+136))
	e6 = yW
	hM = base.B2i32(1073741823 < uint32(yW))
	goto cI
cK:
	yY = 0
	YN = m.G1
	if YN == 2 {
		goto px
	}
	hN = e6
	y0 = yY
py:
	YU = m.G1
	if YU == 2 {
		goto pz
	}
	y1 = yY
pA:
	Y1 = m.G1
	if Y1 == 0 {
		goto pB
	}
	hO = y0
pC:
	Y3 = m.G1
	y2 = 0
	if base.B2i32(Y3 == y2)|base.B2i32(y1 == y2) != 0 {
		goto pD
	}
	dq = hO
pE:
	Y6 = m.G1
	if Y6 == 0 {
		goto pF
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Zh = m.G1
	if Zh == 1 {
		g = e6
		h = hM
		i = e
		j = hL
		k = e5
		l = dp
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 19
		goto a
	}
	y7 = y6
	goto cL
px:
	YO = m.G2
	YP = m.G2
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)))
	*(*int32)(unsafe.Add(a, uint32(YO))) = YQ - 8
	YR = m.G2
	yZ = *(*int32)(unsafe.Add(a, uint32(YR)))
	YS = *(*int32)(unsafe.Add(a, uint32(yZ)))
	YT = *(*int32)(unsafe.Add(a, uint32(yZ)+4))
	hN = YS
	y0 = YT
	goto py
pG:
	Y8 = m.G2
	Y9 = *(*int32)(unsafe.Add(a, uint32(Y8)))
	*(*int32)(unsafe.Add(a, uint32(Y9))) = 0
	Za = m.G2
	Zb = m.G2
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)))
	*(*int32)(unsafe.Add(a, uint32(Za))) = Zc + 4
	Zd = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(Zd)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = hN
	*(*int32)(unsafe.Add(a, uint32(y5)+4)) = hO
	Ze = m.G2
	Zf = m.G2
	Zg = *(*int32)(unsafe.Add(a, uint32(Zf)))
	*(*int32)(unsafe.Add(a, uint32(Ze))) = Zg + 8
	y6 = 0
	goto ag
pz:
	YV = m.G2
	YW = m.G2
	YX = *(*int32)(unsafe.Add(a, uint32(YW)))
	*(*int32)(unsafe.Add(a, uint32(YV))) = YX - 4
	YY = m.G2
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)))
	Y0 = *(*int32)(unsafe.Add(a, uint32(YZ)))
	y1 = Y0
	goto pA
pB:
	Y2 = *(*int32)(unsafe.Add(a, _consts[28]))
	hO = Y2
	goto pC
pD:
	oY = 1
	m.StepsLeft = b - 1
	Y4 = Fn3147(m, hO, oY, oY)
	a = m.M
	b = m.StepsLeft
	Y5 = m.G1
	if Y5 == oY {
		goto pG
	}
	dq = Y4
	goto pE
pF:
	y3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if y3&16384 != 0 {
		goto pH
	}
	Y7 = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	*(*int32)(unsafe.Add(a, uint32(Y7))) = hN
	y4 = 1
pI:
	*(*int32)(unsafe.Add(a, uint32(dq+12))) = y4
	y6 = dq
	goto ag
pH:
	*(*int32)(unsafe.Add(a, uint32(dq))) = y3&-16744449 | 32768
	y4 = hN
	goto pI
cM:
	y8 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	e7 = y8
	hP = base.B2i32(1073741823 < uint32(y8))
	goto cN
cP:
	za = 0
	Zl = m.G1
	if Zl == 2 {
		goto pJ
	}
	hQ = e7
	zc = za
pK:
	Zs = m.G1
	if Zs == 2 {
		goto pL
	}
	zd = za
pM:
	Zz = m.G1
	if Zz == 0 {
		goto pN
	}
	hR = zc
pO:
	ZB = m.G1
	ze = 0
	if base.B2i32(ZB == ze)|base.B2i32(zd == ze) != 0 {
		goto pP
	}
	ds = hR
pQ:
	ZE = m.G1
	if ZE == 0 {
		goto pR
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ZP = m.G1
	if ZP == 1 {
		g = dr
		h = e7
		i = e
		j = hP
		k = e5
		l = dp
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 20
		goto a
	}
	zj = zi
	goto cQ
pJ:
	Zm = m.G2
	Zn = m.G2
	Zo = *(*int32)(unsafe.Add(a, uint32(Zn)))
	*(*int32)(unsafe.Add(a, uint32(Zm))) = Zo - 8
	Zp = m.G2
	zb = *(*int32)(unsafe.Add(a, uint32(Zp)))
	Zq = *(*int32)(unsafe.Add(a, uint32(zb)))
	Zr = *(*int32)(unsafe.Add(a, uint32(zb)+4))
	hQ = Zq
	zc = Zr
	goto pK
pS:
	ZG = m.G2
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)))
	*(*int32)(unsafe.Add(a, uint32(ZH))) = 0
	ZI = m.G2
	ZJ = m.G2
	ZK = *(*int32)(unsafe.Add(a, uint32(ZJ)))
	*(*int32)(unsafe.Add(a, uint32(ZI))) = ZK + 4
	ZL = m.G2
	zh = *(*int32)(unsafe.Add(a, uint32(ZL)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = hQ
	*(*int32)(unsafe.Add(a, uint32(zh)+4)) = hR
	ZM = m.G2
	ZN = m.G2
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)))
	*(*int32)(unsafe.Add(a, uint32(ZM))) = ZO + 8
	zi = 0
	goto ah
pL:
	Zt = m.G2
	Zu = m.G2
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)))
	*(*int32)(unsafe.Add(a, uint32(Zt))) = Zv - 4
	Zw = m.G2
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)))
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)))
	zd = Zy
	goto pM
pN:
	ZA = *(*int32)(unsafe.Add(a, _consts[28]))
	hR = ZA
	goto pO
pP:
	oZ = 1
	m.StepsLeft = b - 1
	ZC = Fn3147(m, hR, oZ, oZ)
	a = m.M
	b = m.StepsLeft
	ZD = m.G1
	if ZD == oZ {
		goto pS
	}
	ds = ZC
	goto pQ
pR:
	zf = *(*int32)(unsafe.Add(a, uint32(ds)))
	if zf&16384 != 0 {
		goto pT
	}
	ZF = *(*int32)(unsafe.Add(a, uint32(ds+16)))
	*(*int32)(unsafe.Add(a, uint32(ZF))) = hQ
	zg = 1
pU:
	*(*int32)(unsafe.Add(a, uint32(ds+12))) = zg
	zi = ds
	goto ah
pT:
	*(*int32)(unsafe.Add(a, uint32(ds))) = zf&-16744449 | 32768
	zg = hQ
	goto pU
cR:
	zk = *(*int32)(unsafe.Add(a, uint32(e)+148))
	e9 = zk
	hS = base.B2i32(1073741823 < uint32(zk))
	goto cS
cU:
	zm = 0
	ZT = m.G1
	if ZT == 2 {
		goto pV
	}
	hT = e9
	zo = zm
pW:
	Z0 = m.G1
	if Z0 == 2 {
		goto pX
	}
	zp = zm
pY:
	Z7 = m.G1
	if Z7 == 0 {
		goto pZ
	}
	hU = zo
p0:
	Z9 = m.G1
	zq = 0
	if base.B2i32(Z9 == zq)|base.B2i32(zp == zq) != 0 {
		goto p1
	}
	dt = hU
p2:
	aac = m.G1
	if aac == 0 {
		goto p3
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aan = m.G1
	if aan == 1 {
		g = dr
		h = e8
		i = e
		j = e9
		k = hS
		l = dp
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 21
		goto a
	}
	zv = zu
	goto cV
pV:
	ZU = m.G2
	ZV = m.G2
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)))
	*(*int32)(unsafe.Add(a, uint32(ZU))) = ZW - 8
	ZX = m.G2
	zn = *(*int32)(unsafe.Add(a, uint32(ZX)))
	ZY = *(*int32)(unsafe.Add(a, uint32(zn)))
	ZZ = *(*int32)(unsafe.Add(a, uint32(zn)+4))
	hT = ZY
	zo = ZZ
	goto pW
p4:
	aae = m.G2
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)))
	*(*int32)(unsafe.Add(a, uint32(aaf))) = 0
	aag = m.G2
	aah = m.G2
	aai = *(*int32)(unsafe.Add(a, uint32(aah)))
	*(*int32)(unsafe.Add(a, uint32(aag))) = aai + 4
	aaj = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(aaj)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = hT
	*(*int32)(unsafe.Add(a, uint32(zt)+4)) = hU
	aak = m.G2
	aal = m.G2
	aam = *(*int32)(unsafe.Add(a, uint32(aal)))
	*(*int32)(unsafe.Add(a, uint32(aak))) = aam + 8
	zu = 0
	goto ai
pX:
	Z1 = m.G2
	Z2 = m.G2
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)))
	*(*int32)(unsafe.Add(a, uint32(Z1))) = Z3 - 4
	Z4 = m.G2
	Z5 = *(*int32)(unsafe.Add(a, uint32(Z4)))
	Z6 = *(*int32)(unsafe.Add(a, uint32(Z5)))
	zp = Z6
	goto pY
pZ:
	Z8 = *(*int32)(unsafe.Add(a, _consts[28]))
	hU = Z8
	goto p0
p1:
	o0 = 1
	m.StepsLeft = b - 1
	aaa = Fn3147(m, hU, o0, o0)
	a = m.M
	b = m.StepsLeft
	aab = m.G1
	if aab == o0 {
		goto p4
	}
	dt = aaa
	goto p2
p3:
	zr = *(*int32)(unsafe.Add(a, uint32(dt)))
	if zr&16384 != 0 {
		goto p5
	}
	aad = *(*int32)(unsafe.Add(a, uint32(dt+16)))
	*(*int32)(unsafe.Add(a, uint32(aad))) = hT
	zs = 1
p6:
	*(*int32)(unsafe.Add(a, uint32(dt+12))) = zs
	zu = dt
	goto ai
p5:
	*(*int32)(unsafe.Add(a, uint32(dt))) = zr&-16744449 | 32768
	zs = hT
	goto p6
cW:
	zw = *(*int32)(unsafe.Add(a, uint32(e)+152))
	fa = zw
	am = base.B2i32(1073741823 < uint32(zw))
	goto cX
cZ:
	zy = 0
	aar = m.G1
	if aar == 2 {
		goto p7
	}
	hV = fa
	zA = zy
p8:
	aay = m.G1
	if aay == 2 {
		goto p9
	}
	zB = zy
qa:
	aaF = m.G1
	if aaF == 0 {
		goto qb
	}
	hW = zA
qc:
	aaH = m.G1
	zC = 0
	if base.B2i32(aaH == zC)|base.B2i32(zB == zC) != 0 {
		goto qd
	}
	du = hW
qe:
	aaK = m.G1
	if aaK == 0 {
		goto qf
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aaV = m.G1
	if aaV == 1 {
		g = dr
		h = e8
		i = e
		j = aq
		k = fa
		l = am
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 22
		goto a
	}
	zH = zG
	goto c0
p7:
	aas = m.G2
	aat = m.G2
	aau = *(*int32)(unsafe.Add(a, uint32(aat)))
	*(*int32)(unsafe.Add(a, uint32(aas))) = aau - 8
	aav = m.G2
	zz = *(*int32)(unsafe.Add(a, uint32(aav)))
	aaw = *(*int32)(unsafe.Add(a, uint32(zz)))
	aax = *(*int32)(unsafe.Add(a, uint32(zz)+4))
	hV = aaw
	zA = aax
	goto p8
qg:
	aaM = m.G2
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)))
	*(*int32)(unsafe.Add(a, uint32(aaN))) = 0
	aaO = m.G2
	aaP = m.G2
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)))
	*(*int32)(unsafe.Add(a, uint32(aaO))) = aaQ + 4
	aaR = m.G2
	zF = *(*int32)(unsafe.Add(a, uint32(aaR)))
	*(*int32)(unsafe.Add(a, uint32(zF))) = hV
	*(*int32)(unsafe.Add(a, uint32(zF)+4)) = hW
	aaS = m.G2
	aaT = m.G2
	aaU = *(*int32)(unsafe.Add(a, uint32(aaT)))
	*(*int32)(unsafe.Add(a, uint32(aaS))) = aaU + 8
	zG = 0
	goto aj
p9:
	aaz = m.G2
	aaA = m.G2
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)))
	*(*int32)(unsafe.Add(a, uint32(aaz))) = aaB - 4
	aaC = m.G2
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)))
	aaE = *(*int32)(unsafe.Add(a, uint32(aaD)))
	zB = aaE
	goto qa
qb:
	aaG = *(*int32)(unsafe.Add(a, _consts[28]))
	hW = aaG
	goto qc
qd:
	o1 = 1
	m.StepsLeft = b - 1
	aaI = Fn3147(m, hW, o1, o1)
	a = m.M
	b = m.StepsLeft
	aaJ = m.G1
	if aaJ == o1 {
		goto qg
	}
	du = aaI
	goto qe
qf:
	zD = *(*int32)(unsafe.Add(a, uint32(du)))
	if zD&16384 != 0 {
		goto qh
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(du+16)))
	*(*int32)(unsafe.Add(a, uint32(aaL))) = hV
	zE = 1
qi:
	*(*int32)(unsafe.Add(a, uint32(du+12))) = zE
	zG = du
	goto aj
qh:
	*(*int32)(unsafe.Add(a, uint32(du))) = zD&-16744449 | 32768
	zE = hV
	goto qi
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = e8
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dr
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y
	hX = e - -64
	fb = e + 96
	goto c2
c3:
	m.StepsLeft = b - 1
	aaY = Fn4042(m, 477, hX, fb)
	a = m.M
	b = m.StepsLeft
	aaZ = m.G1
	if aaZ == 1 {
		g = hX
		h = fb
		i = e
		j = aq
		k = Y
		l = am
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 23
		goto a
	}
	zI = aaY
	goto c4
c5:
	zJ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if zJ != 0 {
		Ix = zJ
		kI = fb
		eh = e
		kJ = aq
		kK = z
		kL = Y
		kM = am
		kN = f
		kO = V
		kP = y
		kQ = x
		kR = A
		kS = R
		kT = U
		kU = B
		kV = C
		goto g3
	}
	aa1 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	as = 1
	aJ = aa1
	goto c6
c7:
	switch aJ {
	case 0:
		F5 = as
		jY = aJ
		f4 = e
		jZ = aq
		j0 = z
		j1 = Y
		j2 = am
		s6 = au
		j3 = f
		j4 = V
		f5 = y
		j5 = x
		j6 = A
		s7 = av
		s8 = aw
		s9 = ax
		ta = ay
		j7 = R
		j8 = U
		tb = az
		tc = aA
		td = aB
		te = aC
		j9 = B
		ka = C
		tf = aD
		goto gA
	case 1:
	case 2:
		F6 = as
		th = aJ
		kc = e
		ti = aq
		tj = z
		tk = Y
		tl = am
		F7 = au
		tm = f
		tn = V
		kd = y
		to = x
		tp = A
		F8 = av
		F9 = aw
		Ga = ax
		Gb = ay
		tq = R
		tr = U
		Gc = az
		Gd = aA
		Ge = aB
		Gf = aC
		ts = B
		tt = C
		Gg = aD
		goto gG
	case 3:
		o9 = aJ
		h2 = aq
		goto dg
	case 4:
		BQ = as
		BR = aJ
		BS = aq
		iE = Y
		iF = am
		iG = V
		iH = R
		iI = U
		goto eh
	case 5:
		cv = as
		BU = aJ
		fA = aq
		cw = Y
		cx = am
		cy = V
		cz = R
		cA = U
		goto em
	case 6:
		aK = as
		Cj = aJ
		Ck = aq
		qE = Y
		fE = am
		fF = V
		bg = R
		bh = U
		goto eC
	case 7:
		bi = as
		DL = aJ
		DM = aq
		DN = Y
		DO = am
		bZ = V
		bj = R
		bk = U
		goto fl
	case 8:
		jo = as
		EU = aJ
		jp = aq
		jq = Y
		jr = am
		js = V
		jt = R
		ju = U
		goto fS
	case 9:
		bl = as
		EV = aJ
		EW = aq
		EX = Y
		EY = am
		b1 = V
		bm = R
		bn = U
		goto fX
	case 10:
		jK = as
		F4 = aJ
		f2 = e
		jL = aq
		jM = z
		jN = Y
		jO = am
		sV = au
		jP = f
		jQ = V
		f3 = y
		jR = x
		jS = A
		sW = av
		sX = aw
		sY = ax
		sZ = ay
		jT = R
		jU = U
		s0 = az
		s1 = aA
		s2 = aB
		s3 = aC
		jV = B
		jW = C
		s4 = aD
		goto gv
	default:
		aE = as
		bo = aJ
		an = e
		aL = aq
		aM = z
		aN = Y
		aO = am
		a1 = au
		aP = f
		aQ = V
		aR = y
		aS = x
		aT = A
		a2 = av
		a3 = aw
		a4 = ax
		a5 = ay
		aU = R
		aV = U
		a6 = az
		a7 = aA
		a8 = aB
		a9 = aC
		aF = B
		aW = C
		ba = aD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	zK = *(*int32)(unsafe.Add(a, uint32(e)+104))
	fc = zK
	hY = base.B2i32(zK+1073741824 < 0)
	goto c8
da:
	o2 = 0
	aa5 = m.G1
	if aa5 == 2 {
		goto qj
	}
	fd = fc
	zM = o2
	zN = o2
qk:
	abd = m.G1
	if abd == 2 {
		goto ql
	}
	zO = o2
qm:
	abk = m.G1
	if abk == 0 {
		goto qn
	}
	hZ = zM
	h0 = zN
qo:
	abm = m.G1
	zQ = 0
	if base.B2i32(abm == zQ)|base.B2i32(zO == zQ) != 0 {
		goto qp
	}
	cp = hZ
qq:
	abp = m.G1
	if abp == 0 {
		goto qr
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	abA = m.G1
	if abA == 1 {
		g = as
		h = fc
		i = e
		j = hY
		k = Y
		l = am
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 24
		goto a
	}
	zV = zU
	goto db
qj:
	aa6 = m.G2
	aa7 = m.G2
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)))
	*(*int32)(unsafe.Add(a, uint32(aa6))) = aa8 - 12
	aa9 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(aa9)))
	aba = *(*int32)(unsafe.Add(a, uint32(o3)))
	abb = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	abc = *(*int32)(unsafe.Add(a, uint32(o3)+8))
	fd = aba
	zM = abb
	zN = abc
	goto qk
qs:
	abr = m.G2
	abs = *(*int32)(unsafe.Add(a, uint32(abr)))
	*(*int32)(unsafe.Add(a, uint32(abs))) = 0
	abt = m.G2
	abu = m.G2
	abv = *(*int32)(unsafe.Add(a, uint32(abu)))
	*(*int32)(unsafe.Add(a, uint32(abt))) = abv + 4
	abw = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(abw)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = fd
	*(*int32)(unsafe.Add(a, uint32(o6)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(o6)+8)) = h0
	abx = m.G2
	aby = m.G2
	abz = *(*int32)(unsafe.Add(a, uint32(aby)))
	*(*int32)(unsafe.Add(a, uint32(abx))) = abz + 12
	zU = 0
	goto ak
ql:
	abe = m.G2
	abf = m.G2
	abg = *(*int32)(unsafe.Add(a, uint32(abf)))
	*(*int32)(unsafe.Add(a, uint32(abe))) = abg - 4
	abh = m.G2
	abi = *(*int32)(unsafe.Add(a, uint32(abh)))
	abj = *(*int32)(unsafe.Add(a, uint32(abi)))
	zO = abj
	goto qm
qn:
	zP = fd >> 31
	abl = *(*int32)(unsafe.Add(a, _consts[28]))
	hZ = abl
	h0 = zP ^ fd - zP
	goto qo
qp:
	o4 = 1
	m.StepsLeft = b - 1
	abn = Fn3147(m, hZ, o4, o4)
	a = m.M
	b = m.StepsLeft
	abo = m.G1
	if abo == o4 {
		goto qs
	}
	cp = abn
	goto qq
qr:
	o5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if o5&16384 != 0 {
		goto qt
	}
	abq = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	*(*int32)(unsafe.Add(a, uint32(abq))) = h0
	zS = o5
	zT = 1
qu:
	*(*int32)(unsafe.Add(a, uint32(cp+12))) = zT
	if fd < 0 {
		goto qv
	}
qw:
	zU = cp
	goto ak
qt:
	zR = o5&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cp))) = zR
	zS = zR
	zT = h0
	goto qu
qv:
	*(*int32)(unsafe.Add(a, uint32(cp))) = zS & -8193
	goto qw
dc:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = o7
	h1 = e + 32
	fe = e + 96
	goto dd
de:
	m.StepsLeft = b - 1
	abD = Fn4042(m, 478, h1, fe)
	a = m.M
	b = m.StepsLeft
	abE = m.G1
	if abE == 1 {
		g = as
		h = h1
		i = e
		j = fe
		k = Y
		l = am
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 25
		goto a
	}
	o8 = abD
	goto df
dh:
	dv = 0
	abH = m.G1
	if abH == 2 {
		goto qx
	}
	zW = dv
	zX = dv
	zY = dv
	pa = dv
	h3 = dv
qy:
	abR = m.G1
	if abR == 2 {
		goto qz
	}
	h4 = dv
qA:
	abY = m.G1
	if abY == 0 {
		goto qB
	}
	fg = zW
	h5 = zX
	h6 = zY
qC:
	ab2 = m.G1
	if h5 != 0 {
		goto qD
	}
	z0 = 1
qE:
	if z0 != 0 {
		goto qF
	}
	h7 = fg
qG:
	ab7 = m.G1
	if ab7 == 0 {
		goto qH
	}
	h8 = h5
qI:
	ab8 = m.G1
	if base.B2i32(ab8 == 0)|base.B2i32(h4 == 1) != 0 {
		goto qJ
	}
	fh = h7
qK:
	acb = m.G1
	if acb == 0 {
		goto qL
	}
	pc = h8
	pd = h3
qM:
	acc = m.G1
	if base.B2i32(acc == 0)|base.B2i32(h4 == 2) != 0 {
		goto qN
	}
	z6 = pa
qO:
	acf = m.G1
	if acf == 0 {
		goto qP
	}
qQ:
	z7 = fh
qR:
	acg = m.G1
	if acg == 0 {
		goto qS
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	acq = m.G1
	if acq == 1 {
		g = as
		h = o9
		i = e
		j = h2
		k = Y
		l = am
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 26
		goto a
	}
	ao = z8
	goto di
qx:
	abI = m.G2
	abJ = m.G2
	abK = *(*int32)(unsafe.Add(a, uint32(abJ)))
	*(*int32)(unsafe.Add(a, uint32(abI))) = abK - 20
	abL = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(abL)))
	abM = *(*int32)(unsafe.Add(a, uint32(ff)))
	abN = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	abO = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	abP = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	abQ = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	zW = abM
	zX = abN
	zY = abO
	pa = abQ
	h3 = abP
	goto qy
t:
	ach = m.G2
	aci = *(*int32)(unsafe.Add(a, uint32(ach)))
	*(*int32)(unsafe.Add(a, uint32(aci))) = ph
	acj = m.G2
	ack = m.G2
	acl = *(*int32)(unsafe.Add(a, uint32(ack)))
	*(*int32)(unsafe.Add(a, uint32(acj))) = acl + 4
	acm = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(acm)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = pe
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = pf
	*(*int32)(unsafe.Add(a, uint32(fi)+8)) = h6
	*(*int32)(unsafe.Add(a, uint32(fi)+12)) = pg
	*(*int32)(unsafe.Add(a, uint32(fi)+16)) = pa
	acn = m.G2
	aco = m.G2
	acp = *(*int32)(unsafe.Add(a, uint32(aco)))
	*(*int32)(unsafe.Add(a, uint32(acn))) = acp + 20
	z8 = 0
	goto al
qz:
	abS = m.G2
	abT = m.G2
	abU = *(*int32)(unsafe.Add(a, uint32(abT)))
	*(*int32)(unsafe.Add(a, uint32(abS))) = abU - 4
	abV = m.G2
	abW = *(*int32)(unsafe.Add(a, uint32(abV)))
	abX = *(*int32)(unsafe.Add(a, uint32(abW)))
	h4 = abX
	goto qA
qB:
	abZ = m.G0
	zZ = abZ - 16
	m.G0 = zZ
	ab0 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	ab1 = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	fg = ab0
	h5 = base.B2i32(ab1 == 0)
	h6 = zZ
	goto qC
qD:
	z0 = ab2
	goto qE
qF:
	ab3 = m.G1
	z1 = 0
	if base.B2i32(ab3 == z1)|base.B2i32(h4 == z1) != 0 {
		goto qT
	}
	pb = fg
qU:
	ab6 = m.G1
	if ab6 == 0 {
		z7 = pb
		goto qR
	}
	h7 = pb
	goto qG
qT:
	m.StepsLeft = b - 1
	ab4 = Fn4357(m, fg, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ab5 = m.G1
	if ab5 == 1 {
		pe = fg
		pf = h5
		pg = h3
		ph = 0
		goto t
	}
	pb = ab4
	goto qU
qH:
	z2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = z2
	h8 = z2
	goto qI
qJ:
	m.StepsLeft = b - 1
	ab9 = Fn4356(m, h8, h7, 7, 24)
	a = m.M
	b = m.StepsLeft
	z3 = 1
	aca = m.G1
	if aca == z3 {
		pe = h7
		pf = h8
		pg = h3
		ph = z3
		goto t
	}
	fh = ab9
	goto qK
qL:
	z4 = fh + 20
	*(*int32)(unsafe.Add(a, uint32(z4))) = 0
	z5 = fh + 12
	*(*int64)(unsafe.Add(a, uint32(z5))) = 0
	pc = z4
	pd = z5
	goto qM
qN:
	m.StepsLeft = b - 1
	acd = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ace = m.G1
	if ace == 1 {
		pe = fh
		pf = pc
		pg = pd
		ph = 2
		goto t
	}
	z6 = acd
	goto qO
qP:
	*(*int32)(unsafe.Add(a, uint32(pd))) = 0
	*(*int32)(unsafe.Add(a, uint32(pc))) = z6
	goto qQ
qS:
	m.G0 = h6 + 16
	z8 = z7
	goto al
dj:
	z9 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dw = z9
	h9 = base.B2i32(z9 == 0)
	goto dk
dl:
	if h9 != 0 {
		pv = dw
		pw = h9
		px = h2
		py = V
		goto dD
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	fj = Aa
	ia = base.B2i32(Aa+1073741824 < 0)
	goto dm
dn:
	Ab = 1
	pn = dw
	dx = fj<<(uint(Ab)%32) | Ab
	goto ds
do:
	pi = 0
	acv = m.G1
	if acv == 2 {
		goto qV
	}
	fk = fj
	Ac = pi
	Ad = pi
qW:
	acD = m.G1
	if acD == 2 {
		goto qX
	}
	Ae = pi
qY:
	acK = m.G1
	if acK == 0 {
		goto qZ
	}
	ib = Ac
	ic = Ad
q0:
	acM = m.G1
	Ag = 0
	if base.B2i32(acM == Ag)|base.B2i32(Ae == Ag) != 0 {
		goto q1
	}
	cq = ib
q2:
	acP = m.G1
	if acP == 0 {
		goto q3
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ac0 = m.G1
	if ac0 == 1 {
		g = dw
		h = fj
		i = e
		j = ia
		k = Y
		l = ao
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 27
		goto a
	}
	Al = Ak
	goto dp
qV:
	acw = m.G2
	acx = m.G2
	acy = *(*int32)(unsafe.Add(a, uint32(acx)))
	*(*int32)(unsafe.Add(a, uint32(acw))) = acy - 12
	acz = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(acz)))
	acA = *(*int32)(unsafe.Add(a, uint32(pj)))
	acB = *(*int32)(unsafe.Add(a, uint32(pj)+4))
	acC = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	fk = acA
	Ac = acB
	Ad = acC
	goto qW
q4:
	acR = m.G2
	acS = *(*int32)(unsafe.Add(a, uint32(acR)))
	*(*int32)(unsafe.Add(a, uint32(acS))) = 0
	acT = m.G2
	acU = m.G2
	acV = *(*int32)(unsafe.Add(a, uint32(acU)))
	*(*int32)(unsafe.Add(a, uint32(acT))) = acV + 4
	acW = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(acW)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = fk
	*(*int32)(unsafe.Add(a, uint32(pm)+4)) = ib
	*(*int32)(unsafe.Add(a, uint32(pm)+8)) = ic
	acX = m.G2
	acY = m.G2
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)))
	*(*int32)(unsafe.Add(a, uint32(acX))) = acZ + 12
	Ak = 0
	goto am
qX:
	acE = m.G2
	acF = m.G2
	acG = *(*int32)(unsafe.Add(a, uint32(acF)))
	*(*int32)(unsafe.Add(a, uint32(acE))) = acG - 4
	acH = m.G2
	acI = *(*int32)(unsafe.Add(a, uint32(acH)))
	acJ = *(*int32)(unsafe.Add(a, uint32(acI)))
	Ae = acJ
	goto qY
qZ:
	Af = fk >> 31
	acL = *(*int32)(unsafe.Add(a, _consts[28]))
	ib = acL
	ic = Af ^ fk - Af
	goto q0
q1:
	pk = 1
	m.StepsLeft = b - 1
	acN = Fn3147(m, ib, pk, pk)
	a = m.M
	b = m.StepsLeft
	acO = m.G1
	if acO == pk {
		goto q4
	}
	cq = acN
	goto q2
q3:
	pl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if pl&16384 != 0 {
		goto q5
	}
	acQ = *(*int32)(unsafe.Add(a, uint32(cq+16)))
	*(*int32)(unsafe.Add(a, uint32(acQ))) = ic
	Ai = pl
	Aj = 1
q6:
	*(*int32)(unsafe.Add(a, uint32(cq+12))) = Aj
	if fk < 0 {
		goto q7
	}
q8:
	Ak = cq
	goto am
q5:
	Ah = pl&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cq))) = Ah
	Ai = Ah
	Aj = ic
	goto q6
q7:
	*(*int32)(unsafe.Add(a, uint32(cq))) = Ai & -8193
	goto q8
dq:
	ac2 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	Am = ac2
	goto dr
dt:
	An = *(*int32)(unsafe.Add(a, uint32(pn)+4))
	fl = An
	dy = base.B2i32(An+1073741824 < 0)
	goto du
dw:
	po = 0
	ac6 = m.G1
	if ac6 == 2 {
		goto q9
	}
	fm = fl
	Ap = po
	Aq = po
ra:
	ade = m.G1
	if ade == 2 {
		goto rb
	}
	Ar = po
rc:
	adl = m.G1
	if adl == 0 {
		goto rd
	}
	id = Ap
	ie = Aq
re:
	adn = m.G1
	At = 0
	if base.B2i32(adn == At)|base.B2i32(Ar == At) != 0 {
		goto rf
	}
	cr = id
rg:
	adq = m.G1
	if adq == 0 {
		goto rh
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	adB = m.G1
	if adB == 1 {
		g = fl
		h = dx
		i = e
		j = dy
		k = Y
		l = ao
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 28
		goto a
	}
	Ay = Ax
	goto dx
q9:
	ac7 = m.G2
	ac8 = m.G2
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)))
	*(*int32)(unsafe.Add(a, uint32(ac7))) = ac9 - 12
	ada = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(ada)))
	adb = *(*int32)(unsafe.Add(a, uint32(pp)))
	adc = *(*int32)(unsafe.Add(a, uint32(pp)+4))
	add = *(*int32)(unsafe.Add(a, uint32(pp)+8))
	fm = adb
	Ap = adc
	Aq = add
	goto ra
ri:
	ads = m.G2
	adt = *(*int32)(unsafe.Add(a, uint32(ads)))
	*(*int32)(unsafe.Add(a, uint32(adt))) = 0
	adu = m.G2
	adv = m.G2
	adw = *(*int32)(unsafe.Add(a, uint32(adv)))
	*(*int32)(unsafe.Add(a, uint32(adu))) = adw + 4
	adx = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(adx)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = fm
	*(*int32)(unsafe.Add(a, uint32(ps)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(ps)+8)) = ie
	ady = m.G2
	adz = m.G2
	adA = *(*int32)(unsafe.Add(a, uint32(adz)))
	*(*int32)(unsafe.Add(a, uint32(ady))) = adA + 12
	Ax = 0
	goto an
rb:
	adf = m.G2
	adg = m.G2
	adh = *(*int32)(unsafe.Add(a, uint32(adg)))
	*(*int32)(unsafe.Add(a, uint32(adf))) = adh - 4
	adi = m.G2
	adj = *(*int32)(unsafe.Add(a, uint32(adi)))
	adk = *(*int32)(unsafe.Add(a, uint32(adj)))
	Ar = adk
	goto rc
rd:
	As = fm >> 31
	adm = *(*int32)(unsafe.Add(a, _consts[28]))
	id = adm
	ie = As ^ fm - As
	goto re
rf:
	pq = 1
	m.StepsLeft = b - 1
	ado = Fn3147(m, id, pq, pq)
	a = m.M
	b = m.StepsLeft
	adp = m.G1
	if adp == pq {
		goto ri
	}
	cr = ado
	goto rg
rh:
	pr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if pr&16384 != 0 {
		goto rj
	}
	adr = *(*int32)(unsafe.Add(a, uint32(cr+16)))
	*(*int32)(unsafe.Add(a, uint32(adr))) = ie
	Av = pr
	Aw = 1
rk:
	*(*int32)(unsafe.Add(a, uint32(cr+12))) = Aw
	if fm < 0 {
		goto rl
	}
rm:
	Ax = cr
	goto an
rj:
	Au = pr&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cr))) = Au
	Av = Au
	Aw = ie
	goto rk
rl:
	*(*int32)(unsafe.Add(a, uint32(cr))) = Av & -8193
	goto rm
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = pt
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dx
	fn = e + 16
	goto dz
dA:
	m.StepsLeft = b - 1
	adE = Fn2960(m, 2, fn)
	a = m.M
	b = m.StepsLeft
	adF = m.G1
	if adF == 1 {
		g = fn
		h = dx
		i = e
		j = dy
		k = Y
		l = ao
		n = f
		o = V
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 29
		goto a
	}
	pu = adE
	goto dB
dE:
	dz = 0
	adI = m.G1
	if adI == 2 {
		goto rn
	}
	Az = dz
	AA = dz
	AB = dz
	pz = dz
	ig = dz
ro:
	adS = m.G1
	if adS == 2 {
		goto rp
	}
	ih = dz
rq:
	adZ = m.G1
	if adZ == 0 {
		goto rr
	}
	fp = Az
	ii = AA
	ij = AB
rs:
	ad3 = m.G1
	if ii != 0 {
		goto rt
	}
	AD = 1
ru:
	if AD != 0 {
		goto rv
	}
	ik = fp
rw:
	ad8 = m.G1
	if ad8 == 0 {
		goto rx
	}
	il = ii
ry:
	ad9 = m.G1
	if base.B2i32(ad9 == 0)|base.B2i32(ih == 1) != 0 {
		goto rz
	}
	fq = ik
rA:
	aec = m.G1
	if aec == 0 {
		goto rB
	}
	pB = il
	pC = ig
rC:
	aed = m.G1
	if base.B2i32(aed == 0)|base.B2i32(ih == 2) != 0 {
		goto rD
	}
	AJ = pz
rE:
	aeg = m.G1
	if aeg == 0 {
		goto rF
	}
rG:
	AK = fq
rH:
	aeh = m.G1
	if aeh == 0 {
		goto rI
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aer = m.G1
	if aer == 1 {
		g = pv
		h = pw
		i = e
		j = px
		k = Y
		l = ao
		n = f
		o = py
		p = y
		q = x
		r = A
		s = R
		t = U
		u = B
		v = C
		w = 30
		goto a
	}
	AM = AL
	goto dF
rn:
	adJ = m.G2
	adK = m.G2
	adL = *(*int32)(unsafe.Add(a, uint32(adK)))
	*(*int32)(unsafe.Add(a, uint32(adJ))) = adL - 20
	adM = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(adM)))
	adN = *(*int32)(unsafe.Add(a, uint32(fo)))
	adO = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	adP = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	adQ = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	adR = *(*int32)(unsafe.Add(a, uint32(fo)+16))
	Az = adN
	AA = adO
	AB = adP
	pz = adR
	ig = adQ
	goto ro
u:
	aei = m.G2
	aej = *(*int32)(unsafe.Add(a, uint32(aei)))
	*(*int32)(unsafe.Add(a, uint32(aej))) = pG
	aek = m.G2
	ael = m.G2
	aem = *(*int32)(unsafe.Add(a, uint32(ael)))
	*(*int32)(unsafe.Add(a, uint32(aek))) = aem + 4
	aen = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(aen)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = pD
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = pE
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = ij
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = pF
	*(*int32)(unsafe.Add(a, uint32(fr)+16)) = pz
	aeo = m.G2
	aep = m.G2
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)))
	*(*int32)(unsafe.Add(a, uint32(aeo))) = aeq + 20
	AL = 0
	goto ao
rp:
	adT = m.G2
	adU = m.G2
	adV = *(*int32)(unsafe.Add(a, uint32(adU)))
	*(*int32)(unsafe.Add(a, uint32(adT))) = adV - 4
	adW = m.G2
	adX = *(*int32)(unsafe.Add(a, uint32(adW)))
	adY = *(*int32)(unsafe.Add(a, uint32(adX)))
	ih = adY
	goto rq
rr:
	ad0 = m.G0
	AC = ad0 - 16
	m.G0 = AC
	ad1 = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	ad2 = Fn4472(m, 24)
	a = m.M
	b = m.StepsLeft
	fp = ad1
	ii = base.B2i32(ad2 == 0)
	ij = AC
	goto rs
rt:
	AD = ad3
	goto ru
rv:
	ad4 = m.G1
	AE = 0
	if base.B2i32(ad4 == AE)|base.B2i32(ih == AE) != 0 {
		goto rJ
	}
	pA = fp
rK:
	ad7 = m.G1
	if ad7 == 0 {
		AK = pA
		goto rH
	}
	ik = pA
	goto rw
rJ:
	m.StepsLeft = b - 1
	ad5 = Fn4357(m, fp, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ad6 = m.G1
	if ad6 == 1 {
		pD = fp
		pE = ii
		pF = ig
		pG = 0
		goto u
	}
	pA = ad5
	goto rK
rx:
	AF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ij)+12)) = AF
	il = AF
	goto ry
rz:
	m.StepsLeft = b - 1
	aea = Fn4356(m, il, ik, 7, 24)
	a = m.M
	b = m.StepsLeft
	AG = 1
	aeb = m.G1
	if aeb == AG {
		pD = ik
		pE = il
		pF = ig
		pG = AG
		goto u
	}
	fq = aea
	goto rA
rB:
	AH = fq + 20
	*(*int32)(unsafe.Add(a, uint32(AH))) = 0
	AI = fq + 12
	*(*int64)(unsafe.Add(a, uint32(AI))) = 0
	pB = AH
	pC = AI
	goto rC
rD:
	m.StepsLeft = b - 1
	aee = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	aef = m.G1
	if aef == 1 {
		pD = fq
		pE = pB
		pF = pC
		pG = 2
		goto u
	}
	AJ = aee
	goto rE
rF:
	*(*int32)(unsafe.Add(a, uint32(pC))) = 0
	*(*int32)(unsafe.Add(a, uint32(pB))) = AJ
	goto rG
rI:
	m.G0 = ij + 16
	AL = AK
	goto ao
dG:
	AP = *(*int32)(unsafe.Add(a, uint32(e)+108))
	dA = AP
	in = base.B2i32(AP == 0)
	goto dH
dI:
	if in != 0 {
		qg = dA
		qh = in
		qi = im
		fv = Y
		fw = R
		fx = U
		goto x
	}
	io = *(*int32)(unsafe.Add(a, uint32(e)+112))
	AQ = base.B2i32(io == dA)
	if io == dA {
		qg = dA
		qh = AQ
		qi = im
		fv = Y
		fw = R
		fx = io
		goto x
	}
	AR = AQ
	aZ = io
	goto dJ
dL:
	AW = 2
	AX = *(*int32)(unsafe.Add(a, uint32(aY)))
	cs = AW
	ip = AW
	dB = AX
	dC = base.B2i32(AX == 0)
	goto dM
dN:
	iq = 0
	aex = m.G1
	if aex == 2 {
		goto rL
	}
	is = dB
	pH = iq
	pI = iq
	pJ = iq
rM:
	aeG = m.G1
	if aeG == 2 {
		goto rN
	}
	pK = iq
rO:
	aeN = m.G1
	if aeN == 0 {
		goto rP
	}
	it = is
rQ:
	aeP = m.G1
	AY = 0
	if base.B2i32(aeP == AY)|base.B2i32(pK == AY) != 0 {
		goto rR
	}
rS:
	aeR = m.G1
	if aeR == 0 {
		goto rT
	}
	fs = it
rU:
	aeS = m.G1
	if aeS == 0 {
		goto rV
	}
	pL = pH
	pM = pI
	pN = pJ
rW:
	aeW = m.G1
	if base.B2i32(aeW == 0)|base.B2i32(pK == 1) != 0 {
		goto rX
	}
	A1 = fs
rY:
	aeZ = m.G1
	if aeZ == 0 {
		goto rZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ae9 = m.G1
	if ae9 == 1 {
		g = aY
		h = cs
		i = e
		j = ip
		k = dB
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = dC
		t = aZ
		u = B
		v = C
		w = 31
		goto a
	}
	ct = A7
	goto dO
rL:
	aey = m.G2
	aez = m.G2
	aeA = *(*int32)(unsafe.Add(a, uint32(aez)))
	*(*int32)(unsafe.Add(a, uint32(aey))) = aeA - 16
	aeB = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(aeB)))
	aeC = *(*int32)(unsafe.Add(a, uint32(ir)))
	aeD = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	aeE = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	aeF = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	is = aeC
	pH = aeF
	pI = aeD
	pJ = aeE
	goto rM
aq:
	ae0 = m.G2
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)))
	*(*int32)(unsafe.Add(a, uint32(ae1))) = A6
	ae2 = m.G2
	ae3 = m.G2
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)))
	*(*int32)(unsafe.Add(a, uint32(ae2))) = ae4 + 4
	ae5 = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(ae5)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = A2
	*(*int32)(unsafe.Add(a, uint32(iu)+4)) = A4
	*(*int32)(unsafe.Add(a, uint32(iu)+8)) = A5
	*(*int32)(unsafe.Add(a, uint32(iu)+12)) = A3
	ae6 = m.G2
	ae7 = m.G2
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)))
	*(*int32)(unsafe.Add(a, uint32(ae6))) = ae8 + 16
	A7 = 0
	goto ap
rN:
	aeH = m.G2
	aeI = m.G2
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)))
	*(*int32)(unsafe.Add(a, uint32(aeH))) = aeJ - 4
	aeK = m.G2
	aeL = *(*int32)(unsafe.Add(a, uint32(aeK)))
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)))
	pK = aeM
	goto rO
rP:
	if is != 0 {
		fs = is
		goto rU
	}
	aeO = *(*int32)(unsafe.Add(a, _consts[30]))
	it = aeO
	goto rQ
rR:
	AZ = 0
	m.StepsLeft = b - 1
	Fn3887(m, it, 16844581, AZ)
	a = m.M
	b = m.StepsLeft
	aeQ = m.G1
	if aeQ == 1 {
		A2 = it
		A3 = pH
		A4 = pI
		A5 = pJ
		A6 = AZ
		goto aq
	}
	goto rS
rT:
	base.Wasm_trap_unreachable()
	for {
	}
rV:
	aeT = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	aeU = Fn9743(m, fs)
	a = m.M
	b = m.StepsLeft
	aeV = *(*int32)(unsafe.Add(a, _consts[32]))
	pL = aeU
	pM = aeV
	pN = aeT
	goto rW
rX:
	m.StepsLeft = b - 1
	aeX = Fn7417(m, pN, fs, pL, pM)
	a = m.M
	b = m.StepsLeft
	A0 = 1
	aeY = m.G1
	if aeY == A0 {
		A2 = fs
		A3 = pL
		A4 = pM
		A5 = pN
		A6 = A0
		goto aq
	}
	A1 = aeX
	goto rY
rZ:
	A7 = A1
	goto ap
dP:
	m.StepsLeft = b - 1
	afb = Fn3491(m, ct, x)
	a = m.M
	b = m.StepsLeft
	afc = m.G1
	if afc == 1 {
		g = aY
		h = cs
		i = e
		j = ct
		k = dB
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = dC
		t = aZ
		u = B
		v = C
		w = 32
		goto a
	}
	A8 = afb
	goto dQ
dR:
	A9 = base.B2i32(f == 0)
	if f == 0 {
		bs = ct
		pY = A9
		goto v
	}
	pO = A9
	goto dS
dT:
	Ba = 0
	aff = m.G1
	if aff == 2 {
		goto r0
	}
	dD = ct
	pQ = f
	pR = Ba
r1:
	afn = m.G1
	if afn == 2 {
		goto r2
	}
	pS = Ba
r3:
	afu = m.G1
	afv = m.G1
	if afv != 0 {
		goto r4
	}
	afw = *(*int32)(unsafe.Add(a, uint32(dD)))
	Bb = 127
	Bc = int32(uint32(afw)>>22) & Bb
	pT = Bc
	Bd = base.B2i32(Bc != Bb)
r5:
	if Bd != 0 {
		goto r6
	}
	Be = 1
r7:
	pU = 0
	afx = m.G1
	if base.B2i32(afx == pU)|base.B2i32(pS == pU) != 0 {
		goto r8
	}
	Bf = pU
r9:
	if Bf != 0 {
		goto sa
	}
	pV = pT
sb:
	afA = m.G1
	if afA == 0 {
		goto sc
	}
	pW = pV
sd:
	afC = m.G1
	if base.B2i32(afC == 0)|base.B2i32(pS == 1) != 0 {
		goto se
	}
	Bh = dD
sf:
	afF = m.G1
	if afF == 0 {
		goto sg
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	afP = m.G1
	if afP == 1 {
		g = aY
		h = cs
		i = e
		j = ct
		k = pO
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = dC
		t = aZ
		u = B
		v = C
		w = 33
		goto a
	}
	Bl = Bk
	goto dU
r0:
	afg = m.G2
	afh = m.G2
	afi = *(*int32)(unsafe.Add(a, uint32(afh)))
	*(*int32)(unsafe.Add(a, uint32(afg))) = afi - 12
	afj = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(afj)))
	afk = *(*int32)(unsafe.Add(a, uint32(pP)))
	afl = *(*int32)(unsafe.Add(a, uint32(pP)+8))
	afm = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	dD = afk
	pQ = afm
	pR = afl
	goto r1
as:
	afG = m.G2
	afH = *(*int32)(unsafe.Add(a, uint32(afG)))
	*(*int32)(unsafe.Add(a, uint32(afH))) = Bj
	afI = m.G2
	afJ = m.G2
	afK = *(*int32)(unsafe.Add(a, uint32(afJ)))
	*(*int32)(unsafe.Add(a, uint32(afI))) = afK + 4
	afL = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(afL)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = dD
	*(*int32)(unsafe.Add(a, uint32(pX)+4)) = pQ
	*(*int32)(unsafe.Add(a, uint32(pX)+8)) = Bi
	afM = m.G2
	afN = m.G2
	afO = *(*int32)(unsafe.Add(a, uint32(afN)))
	*(*int32)(unsafe.Add(a, uint32(afM))) = afO + 12
	Bk = 0
	goto ar
r2:
	afo = m.G2
	afp = m.G2
	afq = *(*int32)(unsafe.Add(a, uint32(afp)))
	*(*int32)(unsafe.Add(a, uint32(afo))) = afq - 4
	afr = m.G2
	afs = *(*int32)(unsafe.Add(a, uint32(afr)))
	aft = *(*int32)(unsafe.Add(a, uint32(afs)))
	pS = aft
	goto r3
r4:
	pT = pR
	Bd = pR
	goto r5
r6:
	Be = afu
	goto r7
r8:
	Bf = Be
	goto r9
sa:
	m.StepsLeft = b - 1
	afy = Fn3462(m, dD)
	a = m.M
	b = m.StepsLeft
	afz = m.G1
	if afz == 1 {
		Bi = pT
		Bj = 0
		goto as
	}
	pV = afy
	goto sb
sc:
	m.StepsLeft = b - 1
	afB = Fn3469(m, pV)
	a = m.M
	b = m.StepsLeft
	pW = afB
	goto sd
se:
	m.StepsLeft = b - 1
	afD = Fn7446(m, dD, pW, pQ, 0, 2)
	a = m.M
	b = m.StepsLeft
	Bg = 1
	afE = m.G1
	if afE == Bg {
		Bi = pW
		Bj = Bg
		goto as
	}
	Bh = afD
	goto sf
sg:
	Bk = Bh
	goto ar
dV:
	Bm = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dE = Bm
	by = base.B2i32(Bm == 0)
	goto dW
dX:
	iv = 0
	afT = m.G1
	if afT == 2 {
		goto sh
	}
	ix = dE
	pZ = iv
	p0 = iv
	p1 = iv
si:
	af2 = m.G1
	if af2 == 2 {
		goto sj
	}
	p2 = iv
sk:
	af9 = m.G1
	if af9 == 0 {
		goto sl
	}
	iy = ix
sm:
	agb = m.G1
	Bn = 0
	if base.B2i32(agb == Bn)|base.B2i32(p2 == Bn) != 0 {
		goto sn
	}
so:
	agd = m.G1
	if agd == 0 {
		goto sp
	}
	ft = iy
sq:
	age = m.G1
	if age == 0 {
		goto sr
	}
	p3 = pZ
	p4 = p0
	p5 = p1
ss:
	agi = m.G1
	if base.B2i32(agi == 0)|base.B2i32(p2 == 1) != 0 {
		goto st
	}
	Bq = ft
su:
	agl = m.G1
	if agl == 0 {
		goto sv
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	agv = m.G1
	if agv == 1 {
		g = aY
		h = cs
		i = e
		j = bs
		k = dE
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = by
		t = aZ
		u = B
		v = C
		w = 34
		goto a
	}
	cu = Bw
	goto dY
sh:
	afU = m.G2
	afV = m.G2
	afW = *(*int32)(unsafe.Add(a, uint32(afV)))
	*(*int32)(unsafe.Add(a, uint32(afU))) = afW - 16
	afX = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(afX)))
	afY = *(*int32)(unsafe.Add(a, uint32(iw)))
	afZ = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	af0 = *(*int32)(unsafe.Add(a, uint32(iw)+8))
	af1 = *(*int32)(unsafe.Add(a, uint32(iw)+12))
	ix = afY
	pZ = af1
	p0 = afZ
	p1 = af0
	goto si
au:
	agm = m.G2
	agn = *(*int32)(unsafe.Add(a, uint32(agm)))
	*(*int32)(unsafe.Add(a, uint32(agn))) = Bv
	ago = m.G2
	agp = m.G2
	agq = *(*int32)(unsafe.Add(a, uint32(agp)))
	*(*int32)(unsafe.Add(a, uint32(ago))) = agq + 4
	agr = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(agr)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = Br
	*(*int32)(unsafe.Add(a, uint32(iz)+4)) = Bt
	*(*int32)(unsafe.Add(a, uint32(iz)+8)) = Bu
	*(*int32)(unsafe.Add(a, uint32(iz)+12)) = Bs
	ags = m.G2
	agt = m.G2
	agu = *(*int32)(unsafe.Add(a, uint32(agt)))
	*(*int32)(unsafe.Add(a, uint32(ags))) = agu + 16
	Bw = 0
	goto at
sj:
	af3 = m.G2
	af4 = m.G2
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)))
	*(*int32)(unsafe.Add(a, uint32(af3))) = af5 - 4
	af6 = m.G2
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)))
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)))
	p2 = af8
	goto sk
sl:
	if ix != 0 {
		ft = ix
		goto sq
	}
	aga = *(*int32)(unsafe.Add(a, _consts[30]))
	iy = aga
	goto sm
sn:
	Bo = 0
	m.StepsLeft = b - 1
	Fn3887(m, iy, 16844581, Bo)
	a = m.M
	b = m.StepsLeft
	agc = m.G1
	if agc == 1 {
		Br = iy
		Bs = pZ
		Bt = p0
		Bu = p1
		Bv = Bo
		goto au
	}
	goto so
sp:
	base.Wasm_trap_unreachable()
	for {
	}
sr:
	agf = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	agg = Fn9743(m, ft)
	a = m.M
	b = m.StepsLeft
	agh = *(*int32)(unsafe.Add(a, _consts[32]))
	p3 = agg
	p4 = agh
	p5 = agf
	goto ss
st:
	m.StepsLeft = b - 1
	agj = Fn7417(m, p5, ft, p3, p4)
	a = m.M
	b = m.StepsLeft
	Bp = 1
	agk = m.G1
	if agk == Bp {
		Br = ft
		Bs = p3
		Bt = p4
		Bu = p5
		Bv = Bp
		goto au
	}
	Bq = agj
	goto su
sv:
	Bw = Bq
	goto at
dZ:
	m.StepsLeft = b - 1
	agx = Fn3491(m, cu, x)
	a = m.M
	b = m.StepsLeft
	agy = m.G1
	if agy == 1 {
		g = aY
		h = cu
		i = e
		j = bs
		k = dE
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = by
		t = aZ
		u = B
		v = C
		w = 35
		goto a
	}
	Bx = agx
	goto d0
d1:
	By = base.B2i32(f == 0)
	if f == 0 {
		fu = cu
		dG = By
		goto w
	}
	p6 = By
	goto d2
d3:
	Bz = 0
	agB = m.G1
	if agB == 2 {
		goto sw
	}
	dF = cu
	p8 = f
	p9 = Bz
sx:
	agJ = m.G1
	if agJ == 2 {
		goto sy
	}
	qa = Bz
sz:
	agQ = m.G1
	agR = m.G1
	if agR != 0 {
		goto sA
	}
	agS = *(*int32)(unsafe.Add(a, uint32(dF)))
	BA = 127
	BB = int32(uint32(agS)>>22) & BA
	qb = BB
	BC = base.B2i32(BB != BA)
sB:
	if BC != 0 {
		goto sC
	}
	BD = 1
sD:
	qc = 0
	agT = m.G1
	if base.B2i32(agT == qc)|base.B2i32(qa == qc) != 0 {
		goto sE
	}
	BE = qc
sF:
	if BE != 0 {
		goto sG
	}
	qd = qb
sH:
	agW = m.G1
	if agW == 0 {
		goto sI
	}
	qe = qd
sJ:
	agY = m.G1
	if base.B2i32(agY == 0)|base.B2i32(qa == 1) != 0 {
		goto sK
	}
	BG = dF
sL:
	ag1 = m.G1
	if ag1 == 0 {
		goto sM
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ahb = m.G1
	if ahb == 1 {
		g = aY
		h = cu
		i = e
		j = bs
		k = p6
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = by
		t = aZ
		u = B
		v = C
		w = 36
		goto a
	}
	BK = BJ
	goto d4
sw:
	agC = m.G2
	agD = m.G2
	agE = *(*int32)(unsafe.Add(a, uint32(agD)))
	*(*int32)(unsafe.Add(a, uint32(agC))) = agE - 12
	agF = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(agF)))
	agG = *(*int32)(unsafe.Add(a, uint32(p7)))
	agH = *(*int32)(unsafe.Add(a, uint32(p7)+8))
	agI = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	dF = agG
	p8 = agI
	p9 = agH
	goto sx
aw:
	ag2 = m.G2
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)))
	*(*int32)(unsafe.Add(a, uint32(ag3))) = BI
	ag4 = m.G2
	ag5 = m.G2
	ag6 = *(*int32)(unsafe.Add(a, uint32(ag5)))
	*(*int32)(unsafe.Add(a, uint32(ag4))) = ag6 + 4
	ag7 = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(ag7)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = dF
	*(*int32)(unsafe.Add(a, uint32(qf)+4)) = p8
	*(*int32)(unsafe.Add(a, uint32(qf)+8)) = BH
	ag8 = m.G2
	ag9 = m.G2
	aha = *(*int32)(unsafe.Add(a, uint32(ag9)))
	*(*int32)(unsafe.Add(a, uint32(ag8))) = aha + 12
	BJ = 0
	goto av
sy:
	agK = m.G2
	agL = m.G2
	agM = *(*int32)(unsafe.Add(a, uint32(agL)))
	*(*int32)(unsafe.Add(a, uint32(agK))) = agM - 4
	agN = m.G2
	agO = *(*int32)(unsafe.Add(a, uint32(agN)))
	agP = *(*int32)(unsafe.Add(a, uint32(agO)))
	qa = agP
	goto sz
sA:
	qb = p9
	BC = p9
	goto sB
sC:
	BD = agQ
	goto sD
sE:
	BE = BD
	goto sF
sG:
	m.StepsLeft = b - 1
	agU = Fn3462(m, dF)
	a = m.M
	b = m.StepsLeft
	agV = m.G1
	if agV == 1 {
		BH = qb
		BI = 0
		goto aw
	}
	qd = agU
	goto sH
sI:
	m.StepsLeft = b - 1
	agX = Fn3469(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = agX
	goto sJ
sK:
	m.StepsLeft = b - 1
	agZ = Fn7446(m, dF, qe, p8, 0, 2)
	a = m.M
	b = m.StepsLeft
	BF = 1
	ag0 = m.G1
	if ag0 == BF {
		BH = qe
		BI = BF
		goto aw
	}
	BG = agZ
	goto sL
sM:
	BJ = BG
	goto av
d5:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	goto d6
d7:
	m.StepsLeft = b - 1
	ahe = Fn2960(m, 2, e)
	a = m.M
	b = m.StepsLeft
	ahf = m.G1
	if ahf == 1 {
		g = aY
		h = fu
		i = e
		j = bs
		k = dG
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = by
		t = aZ
		u = B
		v = C
		w = 37
		goto a
	}
	iA = ahe
	goto d8
d9:
	m.StepsLeft = b - 1
	ahh = Fn2972(m, ao, iA)
	a = m.M
	b = m.StepsLeft
	ahi = m.G1
	if ahi == 1 {
		g = aY
		h = iA
		i = e
		j = bs
		k = dG
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = by
		t = aZ
		u = B
		v = C
		w = 38
		goto a
	}
	BL = ahh
	goto ea
eb:
	iB = aY + 8
	BM = base.B2i32(aZ != iB)
	if aZ != iB {
		aY = iB
		AS = BM
		AT = bs
		AU = dG
		AV = by
		goto dK
	}
	BN = iB
	BO = BM
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	ahl = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if ahl == 1 {
		goto sN
	}
	BP = 0
sO:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = BP
	iC = 1
	iD = e + 32
	fy = e + 96
	goto ee
sN:
	BP = 6
	goto sO
ef:
	m.StepsLeft = b - 1
	ahn = Fn4042(m, 479, iD, fy)
	a = m.M
	b = m.StepsLeft
	aho = m.G1
	if aho == 1 {
		g = iC
		h = iD
		i = e
		j = fy
		k = fv
		l = ao
		n = f
		o = aX
		p = y
		q = x
		r = A
		s = fw
		t = fx
		u = B
		v = C
		w = 39
		goto a
	}
	qj = ahn
	goto eg
ei:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	ahr = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ahr == 1 {
		goto sP
	}
	BT = 0
sQ:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = BT
	iJ = 1
	iK = e + 32
	fz = e + 96
	goto ej
sP:
	BT = 6
	goto sQ
ek:
	m.StepsLeft = b - 1
	aht = Fn4042(m, 480, iK, fz)
	a = m.M
	b = m.StepsLeft
	ahu = m.G1
	if ahu == 1 {
		g = iJ
		h = iK
		i = e
		j = fz
		k = iE
		l = iF
		n = f
		o = iG
		p = y
		q = x
		r = A
		s = iH
		t = iI
		u = B
		v = C
		w = 40
		goto a
	}
	qk = aht
	goto el
en:
	ahx = *(*int32)(unsafe.Add(a, uint32(e)+104))
	fB = ahx
	goto eo
ep:
	iQ = 2
	qC = fA
	goto y
eq:
	iL = 0
	ahA = m.G1
	if ahA == 2 {
		goto sR
	}
	iN = fB
	ql = iL
	qm = iL
	qn = iL
sS:
	ahJ = m.G1
	if ahJ == 2 {
		goto sT
	}
	qo = iL
sU:
	ahQ = m.G1
	if ahQ == 0 {
		goto sV
	}
	iO = iN
sW:
	ahS = m.G1
	BV = 0
	if base.B2i32(ahS == BV)|base.B2i32(qo == BV) != 0 {
		goto sX
	}
sY:
	ahU = m.G1
	if ahU == 0 {
		goto sZ
	}
	fC = iO
s0:
	ahV = m.G1
	if ahV == 0 {
		goto s1
	}
	qp = ql
	qq = qm
	qr = qn
s2:
	ahZ = m.G1
	if base.B2i32(ahZ == 0)|base.B2i32(qo == 1) != 0 {
		goto s3
	}
	BY = fC
s4:
	ah2 = m.G1
	if ah2 == 0 {
		goto s5
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	aic = m.G1
	if aic == 1 {
		g = cv
		h = fB
		i = e
		j = fA
		k = cw
		l = cx
		n = f
		o = cy
		p = y
		q = x
		r = A
		s = cz
		t = cA
		u = B
		v = C
		w = 41
		goto a
	}
	cB = B4
	goto er
sR:
	ahB = m.G2
	ahC = m.G2
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)))
	*(*int32)(unsafe.Add(a, uint32(ahB))) = ahD - 16
	ahE = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(ahE)))
	ahF = *(*int32)(unsafe.Add(a, uint32(iM)))
	ahG = *(*int32)(unsafe.Add(a, uint32(iM)+4))
	ahH = *(*int32)(unsafe.Add(a, uint32(iM)+8))
	ahI = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	iN = ahF
	ql = ahI
	qm = ahG
	qn = ahH
	goto sS
ay:
	ah3 = m.G2
	ah4 = *(*int32)(unsafe.Add(a, uint32(ah3)))
	*(*int32)(unsafe.Add(a, uint32(ah4))) = B3
	ah5 = m.G2
	ah6 = m.G2
	ah7 = *(*int32)(unsafe.Add(a, uint32(ah6)))
	*(*int32)(unsafe.Add(a, uint32(ah5))) = ah7 + 4
	ah8 = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(ah8)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = BZ
	*(*int32)(unsafe.Add(a, uint32(iP)+4)) = B1
	*(*int32)(unsafe.Add(a, uint32(iP)+8)) = B2
	*(*int32)(unsafe.Add(a, uint32(iP)+12)) = B0
	ah9 = m.G2
	aia = m.G2
	aib = *(*int32)(unsafe.Add(a, uint32(aia)))
	*(*int32)(unsafe.Add(a, uint32(ah9))) = aib + 16
	B4 = 0
	goto ax
sT:
	ahK = m.G2
	ahL = m.G2
	ahM = *(*int32)(unsafe.Add(a, uint32(ahL)))
	*(*int32)(unsafe.Add(a, uint32(ahK))) = ahM - 4
	ahN = m.G2
	ahO = *(*int32)(unsafe.Add(a, uint32(ahN)))
	ahP = *(*int32)(unsafe.Add(a, uint32(ahO)))
	qo = ahP
	goto sU
sV:
	if iN != 0 {
		fC = iN
		goto s0
	}
	ahR = *(*int32)(unsafe.Add(a, _consts[30]))
	iO = ahR
	goto sW
sX:
	BW = 0
	m.StepsLeft = b - 1
	Fn3887(m, iO, 16844581, BW)
	a = m.M
	b = m.StepsLeft
	ahT = m.G1
	if ahT == 1 {
		BZ = iO
		B0 = ql
		B1 = qm
		B2 = qn
		B3 = BW
		goto ay
	}
	goto sY
sZ:
	base.Wasm_trap_unreachable()
	for {
	}
s1:
	ahW = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	ahX = Fn9743(m, fC)
	a = m.M
	b = m.StepsLeft
	ahY = *(*int32)(unsafe.Add(a, _consts[32]))
	qp = ahX
	qq = ahY
	qr = ahW
	goto s2
s3:
	m.StepsLeft = b - 1
	ah0 = Fn7417(m, qr, fC, qp, qq)
	a = m.M
	b = m.StepsLeft
	BX = 1
	ah1 = m.G1
	if ah1 == BX {
		BZ = fC
		B0 = qp
		B1 = qq
		B2 = qr
		B3 = BX
		goto ay
	}
	BY = ah0
	goto s4
s5:
	B4 = BY
	goto ax
es:
	m.StepsLeft = b - 1
	aie = Fn3491(m, cB, x)
	a = m.M
	b = m.StepsLeft
	aif = m.G1
	if aif == 1 {
		g = cv
		h = cB
		i = e
		j = fA
		k = cw
		l = cx
		n = f
		o = cy
		p = y
		q = x
		r = A
		s = cz
		t = cA
		u = B
		v = C
		w = 42
		goto a
	}
	B5 = aie
	goto et
eu:
	B6 = base.B2i32(f == 0)
	if f == 0 {
		iQ = cB
		qC = B6
		goto y
	}
	qs = B6
	goto ev
ew:
	B7 = 0
	aii = m.G1
	if aii == 2 {
		goto s6
	}
	dH = cB
	qu = f
	qv = B7
s7:
	aiq = m.G1
	if aiq == 2 {
		goto s8
	}
	qw = B7
s9:
	aix = m.G1
	aiy = m.G1
	if aiy != 0 {
		goto ta
	}
	aiz = *(*int32)(unsafe.Add(a, uint32(dH)))
	B8 = 127
	B9 = int32(uint32(aiz)>>22) & B8
	qx = B9
	Ca = base.B2i32(B9 != B8)
tb:
	if Ca != 0 {
		goto tc
	}
	Cb = 1
td:
	qy = 0
	aiA = m.G1
	if base.B2i32(aiA == qy)|base.B2i32(qw == qy) != 0 {
		goto te
	}
	Cc = qy
tf:
	if Cc != 0 {
		goto tg
	}
	qz = qx
th:
	aiD = m.G1
	if aiD == 0 {
		goto ti
	}
	qA = qz
tj:
	aiF = m.G1
	if base.B2i32(aiF == 0)|base.B2i32(qw == 1) != 0 {
		goto tk
	}
	Ce = dH
tl:
	aiI = m.G1
	if aiI == 0 {
		goto tm
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aiS = m.G1
	if aiS == 1 {
		g = cv
		h = cB
		i = e
		j = qs
		k = cw
		l = cx
		n = f
		o = cy
		p = y
		q = x
		r = A
		s = cz
		t = cA
		u = B
		v = C
		w = 43
		goto a
	}
	Ci = Ch
	goto ex
s6:
	aij = m.G2
	aik = m.G2
	ail = *(*int32)(unsafe.Add(a, uint32(aik)))
	*(*int32)(unsafe.Add(a, uint32(aij))) = ail - 12
	aim = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(aim)))
	ain = *(*int32)(unsafe.Add(a, uint32(qt)))
	aio = *(*int32)(unsafe.Add(a, uint32(qt)+8))
	aip = *(*int32)(unsafe.Add(a, uint32(qt)+4))
	dH = ain
	qu = aip
	qv = aio
	goto s7
aA:
	aiJ = m.G2
	aiK = *(*int32)(unsafe.Add(a, uint32(aiJ)))
	*(*int32)(unsafe.Add(a, uint32(aiK))) = Cg
	aiL = m.G2
	aiM = m.G2
	aiN = *(*int32)(unsafe.Add(a, uint32(aiM)))
	*(*int32)(unsafe.Add(a, uint32(aiL))) = aiN + 4
	aiO = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(aiO)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = dH
	*(*int32)(unsafe.Add(a, uint32(qB)+4)) = qu
	*(*int32)(unsafe.Add(a, uint32(qB)+8)) = Cf
	aiP = m.G2
	aiQ = m.G2
	aiR = *(*int32)(unsafe.Add(a, uint32(aiQ)))
	*(*int32)(unsafe.Add(a, uint32(aiP))) = aiR + 12
	Ch = 0
	goto az
s8:
	air = m.G2
	ais = m.G2
	ait = *(*int32)(unsafe.Add(a, uint32(ais)))
	*(*int32)(unsafe.Add(a, uint32(air))) = ait - 4
	aiu = m.G2
	aiv = *(*int32)(unsafe.Add(a, uint32(aiu)))
	aiw = *(*int32)(unsafe.Add(a, uint32(aiv)))
	qw = aiw
	goto s9
ta:
	qx = qv
	Ca = qv
	goto tb
tc:
	Cb = aix
	goto td
te:
	Cc = Cb
	goto tf
tg:
	m.StepsLeft = b - 1
	aiB = Fn3462(m, dH)
	a = m.M
	b = m.StepsLeft
	aiC = m.G1
	if aiC == 1 {
		Cf = qx
		Cg = 0
		goto aA
	}
	qz = aiB
	goto th
ti:
	m.StepsLeft = b - 1
	aiE = Fn3469(m, qz)
	a = m.M
	b = m.StepsLeft
	qA = aiE
	goto tj
tk:
	m.StepsLeft = b - 1
	aiG = Fn7446(m, dH, qA, qu, 0, 2)
	a = m.M
	b = m.StepsLeft
	Cd = 1
	aiH = m.G1
	if aiH == Cd {
		Cf = qA
		Cg = Cd
		goto aA
	}
	Ce = aiG
	goto tl
tm:
	Ch = Ce
	goto az
ey:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iQ
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	iR = e + 32
	fD = e + 96
	goto ez
eA:
	m.StepsLeft = b - 1
	aiV = Fn4042(m, 481, iR, fD)
	a = m.M
	b = m.StepsLeft
	aiW = m.G1
	if aiW == 1 {
		g = cv
		h = iR
		i = e
		j = fD
		k = cw
		l = cx
		n = f
		o = cy
		p = y
		q = x
		r = A
		s = cz
		t = cA
		u = B
		v = C
		w = 44
		goto a
	}
	qD = aiV
	goto eB
eD:
	aiZ = *(*int32)(unsafe.Add(a, uint32(e)+116))
	ai0 = *(*int32)(unsafe.Add(a, uint32(e)+112))
	fG = ai0
	dI = aiZ
	goto eE
eF:
	qF = 0
	ai2 = m.G1
	if ai2 == 2 {
		goto tn
	}
	iT = fG
	qG = dI
	Cl = qF
	Cm = qF
to:
	ajb = m.G1
	if ajb == 2 {
		goto tp
	}
	Cn = qF
tq:
	aji = m.G1
	if aji == 0 {
		goto tr
	}
	qH = Cl
	qI = Cm
ts:
	ajl = m.G1
	Co = 0
	if base.B2i32(ajl == Co)|base.B2i32(Cn == Co) != 0 {
		goto tt
	}
	Cp = iT
tu:
	ajo = m.G1
	if ajo == 0 {
		goto tv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ajy = m.G1
	if ajy == 1 {
		g = aK
		h = fG
		i = e
		j = dI
		k = qE
		l = fE
		n = f
		o = fF
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 45
		goto a
	}
	cC = Cq
	goto eG
tn:
	ai3 = m.G2
	ai4 = m.G2
	ai5 = *(*int32)(unsafe.Add(a, uint32(ai4)))
	*(*int32)(unsafe.Add(a, uint32(ai3))) = ai5 - 16
	ai6 = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(ai6)))
	ai7 = *(*int32)(unsafe.Add(a, uint32(iS)))
	ai8 = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	ai9 = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	aja = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	iT = ai7
	qG = ai8
	Cl = aja
	Cm = ai9
	goto to
tw:
	ajp = m.G2
	ajq = *(*int32)(unsafe.Add(a, uint32(ajp)))
	*(*int32)(unsafe.Add(a, uint32(ajq))) = 0
	ajr = m.G2
	ajs = m.G2
	ajt = *(*int32)(unsafe.Add(a, uint32(ajs)))
	*(*int32)(unsafe.Add(a, uint32(ajr))) = ajt + 4
	aju = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(aju)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iT
	*(*int32)(unsafe.Add(a, uint32(iU)+4)) = qG
	*(*int32)(unsafe.Add(a, uint32(iU)+8)) = qI
	*(*int32)(unsafe.Add(a, uint32(iU)+12)) = qH
	ajv = m.G2
	ajw = m.G2
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)))
	*(*int32)(unsafe.Add(a, uint32(ajv))) = ajx + 16
	Cq = 0
	goto aB
tp:
	ajc = m.G2
	ajd = m.G2
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)))
	*(*int32)(unsafe.Add(a, uint32(ajc))) = aje - 4
	ajf = m.G2
	ajg = *(*int32)(unsafe.Add(a, uint32(ajf)))
	ajh = *(*int32)(unsafe.Add(a, uint32(ajg)))
	Cn = ajh
	goto tq
tr:
	ajj = *(*int32)(unsafe.Add(a, _consts[32]))
	ajk = *(*int32)(unsafe.Add(a, _consts[31]))
	qH = ajk
	qI = ajj
	goto ts
tt:
	m.StepsLeft = b - 1
	ajm = Fn7417(m, qH, iT, qG, qI)
	a = m.M
	b = m.StepsLeft
	ajn = m.G1
	if ajn == 1 {
		goto tw
	}
	Cp = ajm
	goto tu
tv:
	Cq = Cp
	goto aB
eH:
	m.StepsLeft = b - 1
	ajA = Fn3491(m, cC, x)
	a = m.M
	b = m.StepsLeft
	ajB = m.G1
	if ajB == 1 {
		g = aK
		h = fG
		i = e
		j = dI
		k = cC
		l = fE
		n = f
		o = fF
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 46
		goto a
	}
	Cr = ajA
	goto eI
eJ:
	iV = Cr
	goto eK
eL:
	Cs = ajC
	goto eM
eN:
	ajE = m.G1
	if base.B2i32(ajE == 0)|base.B2i32(z == 47) != 0 {
		goto tx
	}
	CE = cC
ty:
	a0 = CE
	goto eO
tx:
	Ct = 0
	ajF = m.G1
	if ajF == 2 {
		goto tz
	}
	dJ = cC
	qK = f
	qL = Ct
tA:
	ajN = m.G1
	if ajN == 2 {
		goto tB
	}
	qM = Ct
tC:
	ajU = m.G1
	ajV = m.G1
	if ajV != 0 {
		goto tD
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Cu = 127
	Cv = int32(uint32(ajW)>>22) & Cu
	qN = Cv
	Cw = base.B2i32(Cv != Cu)
tE:
	if Cw != 0 {
		goto tF
	}
	Cx = 1
tG:
	qO = 0
	ajX = m.G1
	if base.B2i32(ajX == qO)|base.B2i32(qM == qO) != 0 {
		goto tH
	}
	Cy = qO
tI:
	if Cy != 0 {
		goto tJ
	}
	qP = qN
tK:
	aj0 = m.G1
	if aj0 == 0 {
		goto tL
	}
	qQ = qP
tM:
	aj2 = m.G1
	if base.B2i32(aj2 == 0)|base.B2i32(qM == 1) != 0 {
		goto tN
	}
	CA = dJ
tO:
	aj5 = m.G1
	if aj5 == 0 {
		goto tP
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	akf = m.G1
	if akf == 1 {
		g = aK
		h = iV
		i = e
		j = dI
		k = cC
		l = fE
		n = f
		o = fF
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 47
		goto a
	}
	CE = CD
	goto ty
tz:
	ajG = m.G2
	ajH = m.G2
	ajI = *(*int32)(unsafe.Add(a, uint32(ajH)))
	*(*int32)(unsafe.Add(a, uint32(ajG))) = ajI - 12
	ajJ = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(ajJ)))
	ajK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	ajL = *(*int32)(unsafe.Add(a, uint32(qJ)+8))
	ajM = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	dJ = ajK
	qK = ajM
	qL = ajL
	goto tA
aD:
	aj6 = m.G2
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)))
	*(*int32)(unsafe.Add(a, uint32(aj7))) = CC
	aj8 = m.G2
	aj9 = m.G2
	aka = *(*int32)(unsafe.Add(a, uint32(aj9)))
	*(*int32)(unsafe.Add(a, uint32(aj8))) = aka + 4
	akb = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(akb)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = dJ
	*(*int32)(unsafe.Add(a, uint32(qR)+4)) = qK
	*(*int32)(unsafe.Add(a, uint32(qR)+8)) = CB
	akc = m.G2
	akd = m.G2
	ake = *(*int32)(unsafe.Add(a, uint32(akd)))
	*(*int32)(unsafe.Add(a, uint32(akc))) = ake + 12
	CD = 0
	goto aC
tB:
	ajO = m.G2
	ajP = m.G2
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)))
	*(*int32)(unsafe.Add(a, uint32(ajO))) = ajQ - 4
	ajR = m.G2
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)))
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)))
	qM = ajT
	goto tC
tD:
	qN = qL
	Cw = qL
	goto tE
tF:
	Cx = ajU
	goto tG
tH:
	Cy = Cx
	goto tI
tJ:
	m.StepsLeft = b - 1
	ajY = Fn3462(m, dJ)
	a = m.M
	b = m.StepsLeft
	ajZ = m.G1
	if ajZ == 1 {
		CB = qN
		CC = 0
		goto aD
	}
	qP = ajY
	goto tK
tL:
	m.StepsLeft = b - 1
	aj1 = Fn3469(m, qP)
	a = m.M
	b = m.StepsLeft
	qQ = aj1
	goto tM
tN:
	m.StepsLeft = b - 1
	aj3 = Fn7446(m, dJ, qQ, qK, 0, 2)
	a = m.M
	b = m.StepsLeft
	Cz = 1
	aj4 = m.G1
	if aj4 == Cz {
		CB = qQ
		CC = Cz
		goto aD
	}
	CA = aj3
	goto tO
tP:
	CD = CA
	goto aC
eP:
	CF = 2
	CG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cD = CF
	iW = CF
	dK = CG
	dL = base.B2i32(CG == 0)
	goto eQ
eR:
	CH = akh
	goto eS
eT:
	iX = 0
	akj = m.G1
	if akj == 2 {
		goto tQ
	}
	iZ = dK
	qS = iX
	qT = iX
	qU = iX
tR:
	aks = m.G1
	if aks == 2 {
		goto tS
	}
	qV = iX
tT:
	akz = m.G1
	if akz == 0 {
		goto tU
	}
	i0 = iZ
tV:
	akB = m.G1
	CI = 0
	if base.B2i32(akB == CI)|base.B2i32(qV == CI) != 0 {
		goto tW
	}
tX:
	akD = m.G1
	if akD == 0 {
		goto tY
	}
	fH = i0
tZ:
	akE = m.G1
	if akE == 0 {
		goto t0
	}
	qW = qS
	qX = qT
	qY = qU
t1:
	akI = m.G1
	if base.B2i32(akI == 0)|base.B2i32(qV == 1) != 0 {
		goto t2
	}
	CL = fH
t3:
	akL = m.G1
	if akL == 0 {
		goto t4
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	akV = m.G1
	if akV == 1 {
		g = aK
		h = cD
		i = e
		j = iW
		k = a0
		l = dK
		n = f
		o = dL
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 48
		goto a
	}
	cE = CR
	goto eU
tQ:
	akk = m.G2
	akl = m.G2
	akm = *(*int32)(unsafe.Add(a, uint32(akl)))
	*(*int32)(unsafe.Add(a, uint32(akk))) = akm - 16
	akn = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(akn)))
	ako = *(*int32)(unsafe.Add(a, uint32(iY)))
	akp = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	akq = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	akr = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	iZ = ako
	qS = akr
	qT = akp
	qU = akq
	goto tR
aF:
	akM = m.G2
	akN = *(*int32)(unsafe.Add(a, uint32(akM)))
	*(*int32)(unsafe.Add(a, uint32(akN))) = CQ
	akO = m.G2
	akP = m.G2
	akQ = *(*int32)(unsafe.Add(a, uint32(akP)))
	*(*int32)(unsafe.Add(a, uint32(akO))) = akQ + 4
	akR = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(akR)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = CM
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = CO
	*(*int32)(unsafe.Add(a, uint32(i1)+8)) = CP
	*(*int32)(unsafe.Add(a, uint32(i1)+12)) = CN
	akS = m.G2
	akT = m.G2
	akU = *(*int32)(unsafe.Add(a, uint32(akT)))
	*(*int32)(unsafe.Add(a, uint32(akS))) = akU + 16
	CR = 0
	goto aE
tS:
	akt = m.G2
	aku = m.G2
	akv = *(*int32)(unsafe.Add(a, uint32(aku)))
	*(*int32)(unsafe.Add(a, uint32(akt))) = akv - 4
	akw = m.G2
	akx = *(*int32)(unsafe.Add(a, uint32(akw)))
	aky = *(*int32)(unsafe.Add(a, uint32(akx)))
	qV = aky
	goto tT
tU:
	if iZ != 0 {
		fH = iZ
		goto tZ
	}
	akA = *(*int32)(unsafe.Add(a, _consts[30]))
	i0 = akA
	goto tV
tW:
	CJ = 0
	m.StepsLeft = b - 1
	Fn3887(m, i0, 16844581, CJ)
	a = m.M
	b = m.StepsLeft
	akC = m.G1
	if akC == 1 {
		CM = i0
		CN = qS
		CO = qT
		CP = qU
		CQ = CJ
		goto aF
	}
	goto tX
tY:
	base.Wasm_trap_unreachable()
	for {
	}
t0:
	akF = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	akG = Fn9743(m, fH)
	a = m.M
	b = m.StepsLeft
	akH = *(*int32)(unsafe.Add(a, _consts[32]))
	qW = akG
	qX = akH
	qY = akF
	goto t1
t2:
	m.StepsLeft = b - 1
	akJ = Fn7417(m, qY, fH, qW, qX)
	a = m.M
	b = m.StepsLeft
	CK = 1
	akK = m.G1
	if akK == CK {
		CM = fH
		CN = qW
		CO = qX
		CP = qY
		CQ = CK
		goto aF
	}
	CL = akJ
	goto t3
t4:
	CR = CL
	goto aE
eV:
	m.StepsLeft = b - 1
	akX = Fn3491(m, cE, x)
	a = m.M
	b = m.StepsLeft
	akY = m.G1
	if akY == 1 {
		g = aK
		h = cD
		i = e
		j = cE
		k = a0
		l = dK
		n = f
		o = dL
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 49
		goto a
	}
	CS = akX
	goto eW
eX:
	CT = base.B2i32(f == 0)
	if f == 0 {
		bY = cE
		q9 = CT
		goto z
	}
	qZ = CT
	goto eY
eZ:
	CU = 0
	ak1 = m.G1
	if ak1 == 2 {
		goto t5
	}
	dM = cE
	q1 = f
	q2 = CU
t6:
	ak9 = m.G1
	if ak9 == 2 {
		goto t7
	}
	q3 = CU
t8:
	alg = m.G1
	alh = m.G1
	if alh != 0 {
		goto t9
	}
	ali = *(*int32)(unsafe.Add(a, uint32(dM)))
	CV = 127
	CW = int32(uint32(ali)>>22) & CV
	q4 = CW
	CX = base.B2i32(CW != CV)
ua:
	if CX != 0 {
		goto ub
	}
	CY = 1
uc:
	q5 = 0
	alj = m.G1
	if base.B2i32(alj == q5)|base.B2i32(q3 == q5) != 0 {
		goto ud
	}
	CZ = q5
ue:
	if CZ != 0 {
		goto uf
	}
	q6 = q4
ug:
	alm = m.G1
	if alm == 0 {
		goto uh
	}
	q7 = q6
ui:
	alo = m.G1
	if base.B2i32(alo == 0)|base.B2i32(q3 == 1) != 0 {
		goto uj
	}
	C1 = dM
uk:
	alr = m.G1
	if alr == 0 {
		goto ul
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	alB = m.G1
	if alB == 1 {
		g = aK
		h = cD
		i = e
		j = cE
		k = a0
		l = qZ
		n = f
		o = dL
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 50
		goto a
	}
	C5 = C4
	goto e0
t5:
	ak2 = m.G2
	ak3 = m.G2
	ak4 = *(*int32)(unsafe.Add(a, uint32(ak3)))
	*(*int32)(unsafe.Add(a, uint32(ak2))) = ak4 - 12
	ak5 = m.G2
	q0 = *(*int32)(unsafe.Add(a, uint32(ak5)))
	ak6 = *(*int32)(unsafe.Add(a, uint32(q0)))
	ak7 = *(*int32)(unsafe.Add(a, uint32(q0)+8))
	ak8 = *(*int32)(unsafe.Add(a, uint32(q0)+4))
	dM = ak6
	q1 = ak8
	q2 = ak7
	goto t6
aH:
	als = m.G2
	alt = *(*int32)(unsafe.Add(a, uint32(als)))
	*(*int32)(unsafe.Add(a, uint32(alt))) = C3
	alu = m.G2
	alv = m.G2
	alw = *(*int32)(unsafe.Add(a, uint32(alv)))
	*(*int32)(unsafe.Add(a, uint32(alu))) = alw + 4
	alx = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(alx)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = dM
	*(*int32)(unsafe.Add(a, uint32(q8)+4)) = q1
	*(*int32)(unsafe.Add(a, uint32(q8)+8)) = C2
	aly = m.G2
	alz = m.G2
	alA = *(*int32)(unsafe.Add(a, uint32(alz)))
	*(*int32)(unsafe.Add(a, uint32(aly))) = alA + 12
	C4 = 0
	goto aG
t7:
	ala = m.G2
	alb = m.G2
	alc = *(*int32)(unsafe.Add(a, uint32(alb)))
	*(*int32)(unsafe.Add(a, uint32(ala))) = alc - 4
	ald = m.G2
	ale = *(*int32)(unsafe.Add(a, uint32(ald)))
	alf = *(*int32)(unsafe.Add(a, uint32(ale)))
	q3 = alf
	goto t8
t9:
	q4 = q2
	CX = q2
	goto ua
ub:
	CY = alg
	goto uc
ud:
	CZ = CY
	goto ue
uf:
	m.StepsLeft = b - 1
	alk = Fn3462(m, dM)
	a = m.M
	b = m.StepsLeft
	all = m.G1
	if all == 1 {
		C2 = q4
		C3 = 0
		goto aH
	}
	q6 = alk
	goto ug
uh:
	m.StepsLeft = b - 1
	aln = Fn3469(m, q6)
	a = m.M
	b = m.StepsLeft
	q7 = aln
	goto ui
uj:
	m.StepsLeft = b - 1
	alp = Fn7446(m, dM, q7, q1, 0, 2)
	a = m.M
	b = m.StepsLeft
	C0 = 1
	alq = m.G1
	if alq == C0 {
		C2 = q7
		C3 = C0
		goto aH
	}
	C1 = alp
	goto uk
ul:
	C4 = C1
	goto aG
e1:
	C6 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	dN = C6
	dO = base.B2i32(C6 == 0)
	goto e2
e3:
	C7 = alD
	goto e4
e5:
	i2 = 0
	alF = m.G1
	if alF == 2 {
		goto um
	}
	i4 = dN
	ra = i2
	rb = i2
	rc = i2
un:
	alO = m.G1
	if alO == 2 {
		goto uo
	}
	rd = i2
up:
	alV = m.G1
	if alV == 0 {
		goto uq
	}
	i5 = i4
ur:
	alX = m.G1
	C8 = 0
	if base.B2i32(alX == C8)|base.B2i32(rd == C8) != 0 {
		goto us
	}
ut:
	alZ = m.G1
	if alZ == 0 {
		goto uu
	}
	fI = i5
uv:
	al0 = m.G1
	if al0 == 0 {
		goto uw
	}
	re = ra
	rf = rb
	rg = rc
ux:
	al4 = m.G1
	if base.B2i32(al4 == 0)|base.B2i32(rd == 1) != 0 {
		goto uy
	}
	Db = fI
uz:
	al7 = m.G1
	if al7 == 0 {
		goto uA
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	amh = m.G1
	if amh == 1 {
		g = aK
		h = cD
		i = e
		j = bY
		k = a0
		l = dN
		n = f
		o = dO
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 51
		goto a
	}
	cF = Dh
	goto e6
um:
	alG = m.G2
	alH = m.G2
	alI = *(*int32)(unsafe.Add(a, uint32(alH)))
	*(*int32)(unsafe.Add(a, uint32(alG))) = alI - 16
	alJ = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(alJ)))
	alK = *(*int32)(unsafe.Add(a, uint32(i3)))
	alL = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	alM = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	alN = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	i4 = alK
	ra = alN
	rb = alL
	rc = alM
	goto un
aJ:
	al8 = m.G2
	al9 = *(*int32)(unsafe.Add(a, uint32(al8)))
	*(*int32)(unsafe.Add(a, uint32(al9))) = Dg
	ama = m.G2
	amb = m.G2
	amc = *(*int32)(unsafe.Add(a, uint32(amb)))
	*(*int32)(unsafe.Add(a, uint32(ama))) = amc + 4
	amd = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(amd)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = Dc
	*(*int32)(unsafe.Add(a, uint32(i6)+4)) = De
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = Df
	*(*int32)(unsafe.Add(a, uint32(i6)+12)) = Dd
	ame = m.G2
	amf = m.G2
	amg = *(*int32)(unsafe.Add(a, uint32(amf)))
	*(*int32)(unsafe.Add(a, uint32(ame))) = amg + 16
	Dh = 0
	goto aI
uo:
	alP = m.G2
	alQ = m.G2
	alR = *(*int32)(unsafe.Add(a, uint32(alQ)))
	*(*int32)(unsafe.Add(a, uint32(alP))) = alR - 4
	alS = m.G2
	alT = *(*int32)(unsafe.Add(a, uint32(alS)))
	alU = *(*int32)(unsafe.Add(a, uint32(alT)))
	rd = alU
	goto up
uq:
	if i4 != 0 {
		fI = i4
		goto uv
	}
	alW = *(*int32)(unsafe.Add(a, _consts[30]))
	i5 = alW
	goto ur
us:
	C9 = 0
	m.StepsLeft = b - 1
	Fn3887(m, i5, 16844581, C9)
	a = m.M
	b = m.StepsLeft
	alY = m.G1
	if alY == 1 {
		Dc = i5
		Dd = ra
		De = rb
		Df = rc
		Dg = C9
		goto aJ
	}
	goto ut
uu:
	base.Wasm_trap_unreachable()
	for {
	}
uw:
	al1 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	al2 = Fn9743(m, fI)
	a = m.M
	b = m.StepsLeft
	al3 = *(*int32)(unsafe.Add(a, _consts[32]))
	re = al2
	rf = al3
	rg = al1
	goto ux
uy:
	m.StepsLeft = b - 1
	al5 = Fn7417(m, rg, fI, re, rf)
	a = m.M
	b = m.StepsLeft
	Da = 1
	al6 = m.G1
	if al6 == Da {
		Dc = fI
		Dd = re
		De = rf
		Df = rg
		Dg = Da
		goto aJ
	}
	Db = al5
	goto uz
uA:
	Dh = Db
	goto aI
e7:
	m.StepsLeft = b - 1
	amj = Fn3491(m, cF, x)
	a = m.M
	b = m.StepsLeft
	amk = m.G1
	if amk == 1 {
		g = aK
		h = cF
		i = e
		j = bY
		k = a0
		l = dN
		n = f
		o = dO
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 52
		goto a
	}
	Di = amj
	goto e8
e9:
	Dj = base.B2i32(f == 0)
	if f == 0 {
		fJ = cF
		rr = Dj
		goto A
	}
	rh = Dj
	goto fa
fb:
	Dk = 0
	amn = m.G1
	if amn == 2 {
		goto uB
	}
	dP = cF
	rj = f
	rk = Dk
uC:
	amv = m.G1
	if amv == 2 {
		goto uD
	}
	rl = Dk
uE:
	amC = m.G1
	amD = m.G1
	if amD != 0 {
		goto uF
	}
	amE = *(*int32)(unsafe.Add(a, uint32(dP)))
	Dl = 127
	Dm = int32(uint32(amE)>>22) & Dl
	rm = Dm
	Dn = base.B2i32(Dm != Dl)
uG:
	if Dn != 0 {
		goto uH
	}
	Do = 1
uI:
	rn = 0
	amF = m.G1
	if base.B2i32(amF == rn)|base.B2i32(rl == rn) != 0 {
		goto uJ
	}
	Dp = rn
uK:
	if Dp != 0 {
		goto uL
	}
	ro = rm
uM:
	amI = m.G1
	if amI == 0 {
		goto uN
	}
	rp = ro
uO:
	amK = m.G1
	if base.B2i32(amK == 0)|base.B2i32(rl == 1) != 0 {
		goto uP
	}
	Dr = dP
uQ:
	amN = m.G1
	if amN == 0 {
		goto uR
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	amX = m.G1
	if amX == 1 {
		g = aK
		h = cF
		i = e
		j = bY
		k = a0
		l = rh
		n = f
		o = dO
		p = y
		q = x
		r = A
		s = bg
		t = bh
		u = B
		v = C
		w = 53
		goto a
	}
	Dv = Du
	goto fc
uB:
	amo = m.G2
	amp = m.G2
	amq = *(*int32)(unsafe.Add(a, uint32(amp)))
	*(*int32)(unsafe.Add(a, uint32(amo))) = amq - 12
	amr = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(amr)))
	ams = *(*int32)(unsafe.Add(a, uint32(ri)))
	amt = *(*int32)(unsafe.Add(a, uint32(ri)+8))
	amu = *(*int32)(unsafe.Add(a, uint32(ri)+4))
	dP = ams
	rj = amu
	rk = amt
	goto uC
aL:
	amO = m.G2
	amP = *(*int32)(unsafe.Add(a, uint32(amO)))
	*(*int32)(unsafe.Add(a, uint32(amP))) = Dt
	amQ = m.G2
	amR = m.G2
	amS = *(*int32)(unsafe.Add(a, uint32(amR)))
	*(*int32)(unsafe.Add(a, uint32(amQ))) = amS + 4
	amT = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(amT)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = dP
	*(*int32)(unsafe.Add(a, uint32(rq)+4)) = rj
	*(*int32)(unsafe.Add(a, uint32(rq)+8)) = Ds
	amU = m.G2
	amV = m.G2
	amW = *(*int32)(unsafe.Add(a, uint32(amV)))
	*(*int32)(unsafe.Add(a, uint32(amU))) = amW + 12
	Du = 0
	goto aK
uD:
	amw = m.G2
	amx = m.G2
	amy = *(*int32)(unsafe.Add(a, uint32(amx)))
	*(*int32)(unsafe.Add(a, uint32(amw))) = amy - 4
	amz = m.G2
	amA = *(*int32)(unsafe.Add(a, uint32(amz)))
	amB = *(*int32)(unsafe.Add(a, uint32(amA)))
	rl = amB
	goto uE
uF:
	rm = rk
	Dn = rk
	goto uG
uH:
	Do = amC
	goto uI
uJ:
	Dp = Do
	goto uK
uL:
	m.StepsLeft = b - 1
	amG = Fn3462(m, dP)
	a = m.M
	b = m.StepsLeft
	amH = m.G1
	if amH == 1 {
		Ds = rm
		Dt = 0
		goto aL
	}
	ro = amG
	goto uM
uN:
	m.StepsLeft = b - 1
	amJ = Fn3469(m, ro)
	a = m.M
	b = m.StepsLeft
	rp = amJ
	goto uO
uP:
	m.StepsLeft = b - 1
	amL = Fn7446(m, dP, rp, rj, 0, 2)
	a = m.M
	b = m.StepsLeft
	Dq = 1
	amM = m.G1
	if amM == Dq {
		Ds = rp
		Dt = Dq
		goto aL
	}
	Dr = amL
	goto uQ
uR:
	Du = Dr
	goto aK
fd:
	amZ = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if amZ != 0 {
		goto uS
	}
	Dw = 0
uT:
	Dx = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Dy = 0
	am0 = *(*int32)(unsafe.Add(a, uint32(e)+124))
	if am0 != 0 {
		goto uU
	}
	Dz = Dy
uV:
	dQ = Dz
	fK = Dx
	dR = base.B2i32(Dx+1073741824 < Dy)
	dS = Dw
	goto fe
uS:
	Dw = 6
	goto uT
uU:
	Dz = 6
	goto uV
ff:
	am2 = m.G1
	if base.B2i32(am2 == 0)|base.B2i32(z == 54) != 0 {
		goto uW
	}
	DJ = fK
uX:
	fM = DJ
	goto fg
uW:
	rs = 0
	am3 = m.G1
	if am3 == 2 {
		goto uY
	}
	fL = fK
	DA = rs
	DB = rs
uZ:
	anb = m.G1
	if anb == 2 {
		goto u0
	}
	DC = rs
u1:
	ani = m.G1
	if ani == 0 {
		goto u2
	}
	i7 = DA
	i8 = DB
u3:
	ank = m.G1
	DE = 0
	if base.B2i32(ank == DE)|base.B2i32(DC == DE) != 0 {
		goto u4
	}
	cG = i7
u5:
	ann = m.G1
	if ann == 0 {
		goto u6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	anz = m.G1
	if anz == 1 {
		g = aK
		h = fJ
		i = e
		j = bY
		k = a0
		l = dQ
		n = f
		o = fK
		p = y
		q = x
		r = A
		s = dR
		t = dS
		u = B
		v = C
		w = 54
		goto a
	}
	DJ = DI
	goto uX
uY:
	am4 = m.G2
	am5 = m.G2
	am6 = *(*int32)(unsafe.Add(a, uint32(am5)))
	*(*int32)(unsafe.Add(a, uint32(am4))) = am6 - 12
	am7 = m.G2
	rt = *(*int32)(unsafe.Add(a, uint32(am7)))
	am8 = *(*int32)(unsafe.Add(a, uint32(rt)))
	am9 = *(*int32)(unsafe.Add(a, uint32(rt)+4))
	ana = *(*int32)(unsafe.Add(a, uint32(rt)+8))
	fL = am8
	DA = am9
	DB = ana
	goto uZ
u7:
	anp = m.G2
	anq = *(*int32)(unsafe.Add(a, uint32(anp)))
	*(*int32)(unsafe.Add(a, uint32(anq))) = 0
	anr = m.G2
	ans = m.G2
	ant = *(*int32)(unsafe.Add(a, uint32(ans)))
	*(*int32)(unsafe.Add(a, uint32(anr))) = ant + 4
	anu = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(anu)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = fL
	*(*int32)(unsafe.Add(a, uint32(rw)+4)) = i7
	*(*int32)(unsafe.Add(a, uint32(rw)+8)) = i8
	anv = m.G2
	anw = m.G2
	anx = *(*int32)(unsafe.Add(a, uint32(anw)))
	*(*int32)(unsafe.Add(a, uint32(anv))) = anx + 12
	DI = 0
	goto aM
u0:
	anc = m.G2
	and = m.G2
	ane = *(*int32)(unsafe.Add(a, uint32(and)))
	*(*int32)(unsafe.Add(a, uint32(anc))) = ane - 4
	anf = m.G2
	ang = *(*int32)(unsafe.Add(a, uint32(anf)))
	anh = *(*int32)(unsafe.Add(a, uint32(ang)))
	DC = anh
	goto u1
u2:
	DD = fL >> 31
	anj = *(*int32)(unsafe.Add(a, _consts[28]))
	i7 = anj
	i8 = DD ^ fL - DD
	goto u3
u4:
	ru = 1
	m.StepsLeft = b - 1
	anl = Fn3147(m, i7, ru, ru)
	a = m.M
	b = m.StepsLeft
	anm = m.G1
	if anm == ru {
		goto u7
	}
	cG = anl
	goto u5
u6:
	rv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if rv&16384 != 0 {
		goto u8
	}
	ano = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	*(*int32)(unsafe.Add(a, uint32(ano))) = i8
	DG = rv
	DH = 1
u9:
	*(*int32)(unsafe.Add(a, uint32(cG+12))) = DH
	if fL < 0 {
		goto va
	}
vb:
	DI = cG
	goto aM
u8:
	DF = rv&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cG))) = DF
	DG = DF
	DH = i8
	goto u9
va:
	*(*int32)(unsafe.Add(a, uint32(cG))) = DG & -8193
	goto vb
fh:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = fM
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dS
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = fJ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	i9 = e + 32
	fN = e + 96
	goto fi
fj:
	m.StepsLeft = b - 1
	anC = Fn4042(m, 482, i9, fN)
	a = m.M
	b = m.StepsLeft
	anD = m.G1
	if anD == 1 {
		g = aK
		h = i9
		i = e
		j = fN
		k = a0
		l = dQ
		n = f
		o = fM
		p = y
		q = x
		r = A
		s = dR
		t = dS
		u = B
		v = C
		w = 55
		goto a
	}
	rx = anC
	goto fk
fm:
	DP = 2
	DQ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cH = DP
	ja = DP
	dT = DQ
	dU = base.B2i32(DQ == 0)
	goto fn
fo:
	DR = anG
	goto fp
fq:
	jb = 0
	anI = m.G1
	if anI == 2 {
		goto vc
	}
	jd = dT
	ry = jb
	rz = jb
	rA = jb
vd:
	anR = m.G1
	if anR == 2 {
		goto ve
	}
	rB = jb
vf:
	anY = m.G1
	if anY == 0 {
		goto vg
	}
	je = jd
vh:
	an0 = m.G1
	DS = 0
	if base.B2i32(an0 == DS)|base.B2i32(rB == DS) != 0 {
		goto vi
	}
vj:
	an2 = m.G1
	if an2 == 0 {
		goto vk
	}
	fO = je
vl:
	an3 = m.G1
	if an3 == 0 {
		goto vm
	}
	rC = ry
	rD = rz
	rE = rA
vn:
	an7 = m.G1
	if base.B2i32(an7 == 0)|base.B2i32(rB == 1) != 0 {
		goto vo
	}
	DV = fO
vp:
	aoa = m.G1
	if aoa == 0 {
		goto vq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	aok = m.G1
	if aok == 1 {
		g = bi
		h = cH
		i = e
		j = ja
		k = dT
		l = dU
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 56
		goto a
	}
	cI = D1
	goto fr
vc:
	anJ = m.G2
	anK = m.G2
	anL = *(*int32)(unsafe.Add(a, uint32(anK)))
	*(*int32)(unsafe.Add(a, uint32(anJ))) = anL - 16
	anM = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(anM)))
	anN = *(*int32)(unsafe.Add(a, uint32(jc)))
	anO = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	anP = *(*int32)(unsafe.Add(a, uint32(jc)+8))
	anQ = *(*int32)(unsafe.Add(a, uint32(jc)+12))
	jd = anN
	ry = anQ
	rz = anO
	rA = anP
	goto vd
aO:
	aob = m.G2
	aoc = *(*int32)(unsafe.Add(a, uint32(aob)))
	*(*int32)(unsafe.Add(a, uint32(aoc))) = D0
	aod = m.G2
	aoe = m.G2
	aof = *(*int32)(unsafe.Add(a, uint32(aoe)))
	*(*int32)(unsafe.Add(a, uint32(aod))) = aof + 4
	aog = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(aog)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = DW
	*(*int32)(unsafe.Add(a, uint32(jf)+4)) = DY
	*(*int32)(unsafe.Add(a, uint32(jf)+8)) = DZ
	*(*int32)(unsafe.Add(a, uint32(jf)+12)) = DX
	aoh = m.G2
	aoi = m.G2
	aoj = *(*int32)(unsafe.Add(a, uint32(aoi)))
	*(*int32)(unsafe.Add(a, uint32(aoh))) = aoj + 16
	D1 = 0
	goto aN
ve:
	anS = m.G2
	anT = m.G2
	anU = *(*int32)(unsafe.Add(a, uint32(anT)))
	*(*int32)(unsafe.Add(a, uint32(anS))) = anU - 4
	anV = m.G2
	anW = *(*int32)(unsafe.Add(a, uint32(anV)))
	anX = *(*int32)(unsafe.Add(a, uint32(anW)))
	rB = anX
	goto vf
vg:
	if jd != 0 {
		fO = jd
		goto vl
	}
	anZ = *(*int32)(unsafe.Add(a, _consts[30]))
	je = anZ
	goto vh
vi:
	DT = 0
	m.StepsLeft = b - 1
	Fn3887(m, je, 16844581, DT)
	a = m.M
	b = m.StepsLeft
	an1 = m.G1
	if an1 == 1 {
		DW = je
		DX = ry
		DY = rz
		DZ = rA
		D0 = DT
		goto aO
	}
	goto vj
vk:
	base.Wasm_trap_unreachable()
	for {
	}
vm:
	an4 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	an5 = Fn9743(m, fO)
	a = m.M
	b = m.StepsLeft
	an6 = *(*int32)(unsafe.Add(a, _consts[32]))
	rC = an5
	rD = an6
	rE = an4
	goto vn
vo:
	m.StepsLeft = b - 1
	an8 = Fn7417(m, rE, fO, rC, rD)
	a = m.M
	b = m.StepsLeft
	DU = 1
	an9 = m.G1
	if an9 == DU {
		DW = fO
		DX = rC
		DY = rD
		DZ = rE
		D0 = DU
		goto aO
	}
	DV = an8
	goto vp
vq:
	D1 = DV
	goto aN
fs:
	m.StepsLeft = b - 1
	aom = Fn3491(m, cI, x)
	a = m.M
	b = m.StepsLeft
	aon = m.G1
	if aon == 1 {
		g = bi
		h = cH
		i = e
		j = cI
		k = dT
		l = dU
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 57
		goto a
	}
	D2 = aom
	goto ft
fu:
	D3 = base.B2i32(f == 0)
	if f == 0 {
		b0 = cI
		rP = D3
		goto B
	}
	rF = D3
	goto fv
fw:
	D4 = 0
	aoq = m.G1
	if aoq == 2 {
		goto vr
	}
	dV = cI
	rH = f
	rI = D4
vs:
	aoy = m.G1
	if aoy == 2 {
		goto vt
	}
	rJ = D4
vu:
	aoF = m.G1
	aoG = m.G1
	if aoG != 0 {
		goto vv
	}
	aoH = *(*int32)(unsafe.Add(a, uint32(dV)))
	D5 = 127
	D6 = int32(uint32(aoH)>>22) & D5
	rK = D6
	D7 = base.B2i32(D6 != D5)
vw:
	if D7 != 0 {
		goto vx
	}
	D8 = 1
vy:
	rL = 0
	aoI = m.G1
	if base.B2i32(aoI == rL)|base.B2i32(rJ == rL) != 0 {
		goto vz
	}
	D9 = rL
vA:
	if D9 != 0 {
		goto vB
	}
	rM = rK
vC:
	aoL = m.G1
	if aoL == 0 {
		goto vD
	}
	rN = rM
vE:
	aoN = m.G1
	if base.B2i32(aoN == 0)|base.B2i32(rJ == 1) != 0 {
		goto vF
	}
	Eb = dV
vG:
	aoQ = m.G1
	if aoQ == 0 {
		goto vH
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ao0 = m.G1
	if ao0 == 1 {
		g = bi
		h = cH
		i = e
		j = cI
		k = rF
		l = dU
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 58
		goto a
	}
	Ef = Ee
	goto fx
vr:
	aor = m.G2
	aos = m.G2
	aot = *(*int32)(unsafe.Add(a, uint32(aos)))
	*(*int32)(unsafe.Add(a, uint32(aor))) = aot - 12
	aou = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(aou)))
	aov = *(*int32)(unsafe.Add(a, uint32(rG)))
	aow = *(*int32)(unsafe.Add(a, uint32(rG)+8))
	aox = *(*int32)(unsafe.Add(a, uint32(rG)+4))
	dV = aov
	rH = aox
	rI = aow
	goto vs
aQ:
	aoR = m.G2
	aoS = *(*int32)(unsafe.Add(a, uint32(aoR)))
	*(*int32)(unsafe.Add(a, uint32(aoS))) = Ed
	aoT = m.G2
	aoU = m.G2
	aoV = *(*int32)(unsafe.Add(a, uint32(aoU)))
	*(*int32)(unsafe.Add(a, uint32(aoT))) = aoV + 4
	aoW = m.G2
	rO = *(*int32)(unsafe.Add(a, uint32(aoW)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = dV
	*(*int32)(unsafe.Add(a, uint32(rO)+4)) = rH
	*(*int32)(unsafe.Add(a, uint32(rO)+8)) = Ec
	aoX = m.G2
	aoY = m.G2
	aoZ = *(*int32)(unsafe.Add(a, uint32(aoY)))
	*(*int32)(unsafe.Add(a, uint32(aoX))) = aoZ + 12
	Ee = 0
	goto aP
vt:
	aoz = m.G2
	aoA = m.G2
	aoB = *(*int32)(unsafe.Add(a, uint32(aoA)))
	*(*int32)(unsafe.Add(a, uint32(aoz))) = aoB - 4
	aoC = m.G2
	aoD = *(*int32)(unsafe.Add(a, uint32(aoC)))
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)))
	rJ = aoE
	goto vu
vv:
	rK = rI
	D7 = rI
	goto vw
vx:
	D8 = aoF
	goto vy
vz:
	D9 = D8
	goto vA
vB:
	m.StepsLeft = b - 1
	aoJ = Fn3462(m, dV)
	a = m.M
	b = m.StepsLeft
	aoK = m.G1
	if aoK == 1 {
		Ec = rK
		Ed = 0
		goto aQ
	}
	rM = aoJ
	goto vC
vD:
	m.StepsLeft = b - 1
	aoM = Fn3469(m, rM)
	a = m.M
	b = m.StepsLeft
	rN = aoM
	goto vE
vF:
	m.StepsLeft = b - 1
	aoO = Fn7446(m, dV, rN, rH, 0, 2)
	a = m.M
	b = m.StepsLeft
	Ea = 1
	aoP = m.G1
	if aoP == Ea {
		Ec = rN
		Ed = Ea
		goto aQ
	}
	Eb = aoO
	goto vG
vH:
	Ee = Eb
	goto aP
fy:
	Eg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	dW = Eg
	dX = base.B2i32(Eg == 0)
	goto fz
fA:
	Eh = ao2
	goto fB
fC:
	jg = 0
	ao4 = m.G1
	if ao4 == 2 {
		goto vI
	}
	ji = dW
	rQ = jg
	rR = jg
	rS = jg
vJ:
	apd = m.G1
	if apd == 2 {
		goto vK
	}
	rT = jg
vL:
	apk = m.G1
	if apk == 0 {
		goto vM
	}
	jj = ji
vN:
	apm = m.G1
	Ei = 0
	if base.B2i32(apm == Ei)|base.B2i32(rT == Ei) != 0 {
		goto vO
	}
vP:
	apo = m.G1
	if apo == 0 {
		goto vQ
	}
	fP = jj
vR:
	app = m.G1
	if app == 0 {
		goto vS
	}
	rU = rQ
	rV = rR
	rW = rS
vT:
	apt = m.G1
	if base.B2i32(apt == 0)|base.B2i32(rT == 1) != 0 {
		goto vU
	}
	El = fP
vV:
	apw = m.G1
	if apw == 0 {
		goto vW
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	apG = m.G1
	if apG == 1 {
		g = bi
		h = cH
		i = e
		j = b0
		k = dW
		l = dX
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 59
		goto a
	}
	cJ = Er
	goto fD
vI:
	ao5 = m.G2
	ao6 = m.G2
	ao7 = *(*int32)(unsafe.Add(a, uint32(ao6)))
	*(*int32)(unsafe.Add(a, uint32(ao5))) = ao7 - 16
	ao8 = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(ao8)))
	ao9 = *(*int32)(unsafe.Add(a, uint32(jh)))
	apa = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	apb = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	apc = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	ji = ao9
	rQ = apc
	rR = apa
	rS = apb
	goto vJ
aS:
	apx = m.G2
	apy = *(*int32)(unsafe.Add(a, uint32(apx)))
	*(*int32)(unsafe.Add(a, uint32(apy))) = Eq
	apz = m.G2
	apA = m.G2
	apB = *(*int32)(unsafe.Add(a, uint32(apA)))
	*(*int32)(unsafe.Add(a, uint32(apz))) = apB + 4
	apC = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(apC)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = Em
	*(*int32)(unsafe.Add(a, uint32(jk)+4)) = Eo
	*(*int32)(unsafe.Add(a, uint32(jk)+8)) = Ep
	*(*int32)(unsafe.Add(a, uint32(jk)+12)) = En
	apD = m.G2
	apE = m.G2
	apF = *(*int32)(unsafe.Add(a, uint32(apE)))
	*(*int32)(unsafe.Add(a, uint32(apD))) = apF + 16
	Er = 0
	goto aR
vK:
	ape = m.G2
	apf = m.G2
	apg = *(*int32)(unsafe.Add(a, uint32(apf)))
	*(*int32)(unsafe.Add(a, uint32(ape))) = apg - 4
	aph = m.G2
	api = *(*int32)(unsafe.Add(a, uint32(aph)))
	apj = *(*int32)(unsafe.Add(a, uint32(api)))
	rT = apj
	goto vL
vM:
	if ji != 0 {
		fP = ji
		goto vR
	}
	apl = *(*int32)(unsafe.Add(a, _consts[30]))
	jj = apl
	goto vN
vO:
	Ej = 0
	m.StepsLeft = b - 1
	Fn3887(m, jj, 16844581, Ej)
	a = m.M
	b = m.StepsLeft
	apn = m.G1
	if apn == 1 {
		Em = jj
		En = rQ
		Eo = rR
		Ep = rS
		Eq = Ej
		goto aS
	}
	goto vP
vQ:
	base.Wasm_trap_unreachable()
	for {
	}
vS:
	apq = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	apr = Fn9743(m, fP)
	a = m.M
	b = m.StepsLeft
	aps = *(*int32)(unsafe.Add(a, _consts[32]))
	rU = apr
	rV = aps
	rW = apq
	goto vT
vU:
	m.StepsLeft = b - 1
	apu = Fn7417(m, rW, fP, rU, rV)
	a = m.M
	b = m.StepsLeft
	Ek = 1
	apv = m.G1
	if apv == Ek {
		Em = fP
		En = rU
		Eo = rV
		Ep = rW
		Eq = Ek
		goto aS
	}
	El = apu
	goto vV
vW:
	Er = El
	goto aR
fE:
	m.StepsLeft = b - 1
	apI = Fn3491(m, cJ, x)
	a = m.M
	b = m.StepsLeft
	apJ = m.G1
	if apJ == 1 {
		g = bi
		h = cJ
		i = e
		j = b0
		k = dW
		l = dX
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 60
		goto a
	}
	Es = apI
	goto fF
fG:
	Et = base.B2i32(f == 0)
	if f == 0 {
		fQ = cJ
		r7 = Et
		goto C
	}
	rX = Et
	goto fH
fI:
	Eu = 0
	apM = m.G1
	if apM == 2 {
		goto vX
	}
	dY = cJ
	rZ = f
	r0 = Eu
vY:
	apU = m.G1
	if apU == 2 {
		goto vZ
	}
	r1 = Eu
v0:
	ap1 = m.G1
	ap2 = m.G1
	if ap2 != 0 {
		goto v1
	}
	ap3 = *(*int32)(unsafe.Add(a, uint32(dY)))
	Ev = 127
	Ew = int32(uint32(ap3)>>22) & Ev
	r2 = Ew
	Ex = base.B2i32(Ew != Ev)
v2:
	if Ex != 0 {
		goto v3
	}
	Ey = 1
v4:
	r3 = 0
	ap4 = m.G1
	if base.B2i32(ap4 == r3)|base.B2i32(r1 == r3) != 0 {
		goto v5
	}
	Ez = r3
v6:
	if Ez != 0 {
		goto v7
	}
	r4 = r2
v8:
	ap7 = m.G1
	if ap7 == 0 {
		goto v9
	}
	r5 = r4
wa:
	ap9 = m.G1
	if base.B2i32(ap9 == 0)|base.B2i32(r1 == 1) != 0 {
		goto wb
	}
	EB = dY
wc:
	aqc = m.G1
	if aqc == 0 {
		goto wd
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	aqm = m.G1
	if aqm == 1 {
		g = bi
		h = cJ
		i = e
		j = b0
		k = rX
		l = dX
		n = f
		o = bZ
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 61
		goto a
	}
	EF = EE
	goto fJ
vX:
	apN = m.G2
	apO = m.G2
	apP = *(*int32)(unsafe.Add(a, uint32(apO)))
	*(*int32)(unsafe.Add(a, uint32(apN))) = apP - 12
	apQ = m.G2
	rY = *(*int32)(unsafe.Add(a, uint32(apQ)))
	apR = *(*int32)(unsafe.Add(a, uint32(rY)))
	apS = *(*int32)(unsafe.Add(a, uint32(rY)+8))
	apT = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	dY = apR
	rZ = apT
	r0 = apS
	goto vY
aU:
	aqd = m.G2
	aqe = *(*int32)(unsafe.Add(a, uint32(aqd)))
	*(*int32)(unsafe.Add(a, uint32(aqe))) = ED
	aqf = m.G2
	aqg = m.G2
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)))
	*(*int32)(unsafe.Add(a, uint32(aqf))) = aqh + 4
	aqi = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(aqi)))
	*(*int32)(unsafe.Add(a, uint32(r6))) = dY
	*(*int32)(unsafe.Add(a, uint32(r6)+4)) = rZ
	*(*int32)(unsafe.Add(a, uint32(r6)+8)) = EC
	aqj = m.G2
	aqk = m.G2
	aql = *(*int32)(unsafe.Add(a, uint32(aqk)))
	*(*int32)(unsafe.Add(a, uint32(aqj))) = aql + 12
	EE = 0
	goto aT
vZ:
	apV = m.G2
	apW = m.G2
	apX = *(*int32)(unsafe.Add(a, uint32(apW)))
	*(*int32)(unsafe.Add(a, uint32(apV))) = apX - 4
	apY = m.G2
	apZ = *(*int32)(unsafe.Add(a, uint32(apY)))
	ap0 = *(*int32)(unsafe.Add(a, uint32(apZ)))
	r1 = ap0
	goto v0
v1:
	r2 = r0
	Ex = r0
	goto v2
v3:
	Ey = ap1
	goto v4
v5:
	Ez = Ey
	goto v6
v7:
	m.StepsLeft = b - 1
	ap5 = Fn3462(m, dY)
	a = m.M
	b = m.StepsLeft
	ap6 = m.G1
	if ap6 == 1 {
		EC = r2
		ED = 0
		goto aU
	}
	r4 = ap5
	goto v8
v9:
	m.StepsLeft = b - 1
	ap8 = Fn3469(m, r4)
	a = m.M
	b = m.StepsLeft
	r5 = ap8
	goto wa
wb:
	m.StepsLeft = b - 1
	aqa = Fn7446(m, dY, r5, rZ, 0, 2)
	a = m.M
	b = m.StepsLeft
	EA = 1
	aqb = m.G1
	if aqb == EA {
		EC = r5
		ED = EA
		goto aU
	}
	EB = aqa
	goto wc
wd:
	EE = EB
	goto aT
fK:
	EG = *(*int32)(unsafe.Add(a, uint32(e)+116))
	EH = 0
	aqo = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aqo != 0 {
		goto we
	}
	EI = EH
wf:
	dZ = EI
	fR = EG
	d0 = base.B2i32(EG+1073741824 < EH)
	goto fL
we:
	EI = 6
	goto wf
fM:
	aqq = m.G1
	if base.B2i32(aqq == 0)|base.B2i32(z == 62) != 0 {
		goto wg
	}
	ES = fR
wh:
	fT = ES
	goto fN
wg:
	r8 = 0
	aqr = m.G1
	if aqr == 2 {
		goto wi
	}
	fS = fR
	EJ = r8
	EK = r8
wj:
	aqz = m.G1
	if aqz == 2 {
		goto wk
	}
	EL = r8
wl:
	aqG = m.G1
	if aqG == 0 {
		goto wm
	}
	jl = EJ
	jm = EK
wn:
	aqI = m.G1
	EN = 0
	if base.B2i32(aqI == EN)|base.B2i32(EL == EN) != 0 {
		goto wo
	}
	cK = jl
wp:
	aqL = m.G1
	if aqL == 0 {
		goto wq
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	aqW = m.G1
	if aqW == 1 {
		g = bi
		h = fQ
		i = e
		j = b0
		k = dZ
		l = fR
		n = f
		o = d0
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 62
		goto a
	}
	ES = ER
	goto wh
wi:
	aqs = m.G2
	aqt = m.G2
	aqu = *(*int32)(unsafe.Add(a, uint32(aqt)))
	*(*int32)(unsafe.Add(a, uint32(aqs))) = aqu - 12
	aqv = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(aqv)))
	aqw = *(*int32)(unsafe.Add(a, uint32(r9)))
	aqx = *(*int32)(unsafe.Add(a, uint32(r9)+4))
	aqy = *(*int32)(unsafe.Add(a, uint32(r9)+8))
	fS = aqw
	EJ = aqx
	EK = aqy
	goto wj
wr:
	aqN = m.G2
	aqO = *(*int32)(unsafe.Add(a, uint32(aqN)))
	*(*int32)(unsafe.Add(a, uint32(aqO))) = 0
	aqP = m.G2
	aqQ = m.G2
	aqR = *(*int32)(unsafe.Add(a, uint32(aqQ)))
	*(*int32)(unsafe.Add(a, uint32(aqP))) = aqR + 4
	aqS = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(aqS)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = fS
	*(*int32)(unsafe.Add(a, uint32(sc)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(sc)+8)) = jm
	aqT = m.G2
	aqU = m.G2
	aqV = *(*int32)(unsafe.Add(a, uint32(aqU)))
	*(*int32)(unsafe.Add(a, uint32(aqT))) = aqV + 12
	ER = 0
	goto aV
wk:
	aqA = m.G2
	aqB = m.G2
	aqC = *(*int32)(unsafe.Add(a, uint32(aqB)))
	*(*int32)(unsafe.Add(a, uint32(aqA))) = aqC - 4
	aqD = m.G2
	aqE = *(*int32)(unsafe.Add(a, uint32(aqD)))
	aqF = *(*int32)(unsafe.Add(a, uint32(aqE)))
	EL = aqF
	goto wl
wm:
	EM = fS >> 31
	aqH = *(*int32)(unsafe.Add(a, _consts[28]))
	jl = aqH
	jm = EM ^ fS - EM
	goto wn
wo:
	sa = 1
	m.StepsLeft = b - 1
	aqJ = Fn3147(m, jl, sa, sa)
	a = m.M
	b = m.StepsLeft
	aqK = m.G1
	if aqK == sa {
		goto wr
	}
	cK = aqJ
	goto wp
wq:
	sb = *(*int32)(unsafe.Add(a, uint32(cK)))
	if sb&16384 != 0 {
		goto ws
	}
	aqM = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	*(*int32)(unsafe.Add(a, uint32(aqM))) = jm
	EP = sb
	EQ = 1
wt:
	*(*int32)(unsafe.Add(a, uint32(cK+12))) = EQ
	if fS < 0 {
		goto wu
	}
wv:
	ER = cK
	goto aV
ws:
	EO = sb&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cK))) = EO
	EP = EO
	EQ = jm
	goto wt
wu:
	*(*int32)(unsafe.Add(a, uint32(cK))) = EP & -8193
	goto wv
fO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fT
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dZ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	jn = e + 32
	fU = e + 96
	goto fP
fQ:
	m.StepsLeft = b - 1
	aqZ = Fn4042(m, 483, jn, fU)
	a = m.M
	b = m.StepsLeft
	aq0 = m.G1
	if aq0 == 1 {
		g = bi
		h = jn
		i = e
		j = fU
		k = dZ
		l = fT
		n = f
		o = d0
		p = y
		q = x
		r = A
		s = bj
		t = bk
		u = B
		v = C
		w = 63
		goto a
	}
	sd = aqZ
	goto fR
fT:
	jv = EU
	goto fU
fV:
	m.StepsLeft = b - 1
	aq4 = Fn4042(m, 484, y, jv)
	a = m.M
	b = m.StepsLeft
	aq5 = m.G1
	if aq5 == 1 {
		g = jo
		h = jv
		i = e
		j = jp
		k = jq
		l = jr
		n = f
		o = js
		p = y
		q = x
		r = A
		s = jt
		t = ju
		u = B
		v = C
		w = 64
		goto a
	}
	se = aq4
	goto fW
fY:
	EZ = 2
	E0 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	cL = EZ
	jw = EZ
	d1 = E0
	d2 = base.B2i32(E0 == 0)
	goto fZ
f0:
	E1 = aq8
	goto f1
f2:
	jx = 0
	ara = m.G1
	if ara == 2 {
		goto ww
	}
	jz = d1
	sf = jx
	sg = jx
	sh = jx
wx:
	arj = m.G1
	if arj == 2 {
		goto wy
	}
	si = jx
wz:
	arq = m.G1
	if arq == 0 {
		goto wA
	}
	jA = jz
wB:
	ars = m.G1
	E2 = 0
	if base.B2i32(ars == E2)|base.B2i32(si == E2) != 0 {
		goto wC
	}
wD:
	aru = m.G1
	if aru == 0 {
		goto wE
	}
	fV = jA
wF:
	arv = m.G1
	if arv == 0 {
		goto wG
	}
	sj = sf
	sk = sg
	sl = sh
wH:
	arz = m.G1
	if base.B2i32(arz == 0)|base.B2i32(si == 1) != 0 {
		goto wI
	}
	E5 = fV
wJ:
	arC = m.G1
	if arC == 0 {
		goto wK
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	arM = m.G1
	if arM == 1 {
		g = bl
		h = cL
		i = e
		j = jw
		k = d1
		l = d2
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 65
		goto a
	}
	cM = Fb
	goto f3
ww:
	arb = m.G2
	arc = m.G2
	ard = *(*int32)(unsafe.Add(a, uint32(arc)))
	*(*int32)(unsafe.Add(a, uint32(arb))) = ard - 16
	are = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(are)))
	arf = *(*int32)(unsafe.Add(a, uint32(jy)))
	arg = *(*int32)(unsafe.Add(a, uint32(jy)+4))
	arh = *(*int32)(unsafe.Add(a, uint32(jy)+8))
	ari = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	jz = arf
	sf = ari
	sg = arg
	sh = arh
	goto wx
aX:
	arD = m.G2
	arE = *(*int32)(unsafe.Add(a, uint32(arD)))
	*(*int32)(unsafe.Add(a, uint32(arE))) = Fa
	arF = m.G2
	arG = m.G2
	arH = *(*int32)(unsafe.Add(a, uint32(arG)))
	*(*int32)(unsafe.Add(a, uint32(arF))) = arH + 4
	arI = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(arI)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = E6
	*(*int32)(unsafe.Add(a, uint32(jB)+4)) = E8
	*(*int32)(unsafe.Add(a, uint32(jB)+8)) = E9
	*(*int32)(unsafe.Add(a, uint32(jB)+12)) = E7
	arJ = m.G2
	arK = m.G2
	arL = *(*int32)(unsafe.Add(a, uint32(arK)))
	*(*int32)(unsafe.Add(a, uint32(arJ))) = arL + 16
	Fb = 0
	goto aW
wy:
	ark = m.G2
	arl = m.G2
	arm = *(*int32)(unsafe.Add(a, uint32(arl)))
	*(*int32)(unsafe.Add(a, uint32(ark))) = arm - 4
	arn = m.G2
	aro = *(*int32)(unsafe.Add(a, uint32(arn)))
	arp = *(*int32)(unsafe.Add(a, uint32(aro)))
	si = arp
	goto wz
wA:
	if jz != 0 {
		fV = jz
		goto wF
	}
	arr = *(*int32)(unsafe.Add(a, _consts[30]))
	jA = arr
	goto wB
wC:
	E3 = 0
	m.StepsLeft = b - 1
	Fn3887(m, jA, 16844581, E3)
	a = m.M
	b = m.StepsLeft
	art = m.G1
	if art == 1 {
		E6 = jA
		E7 = sf
		E8 = sg
		E9 = sh
		Fa = E3
		goto aX
	}
	goto wD
wE:
	base.Wasm_trap_unreachable()
	for {
	}
wG:
	arw = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	arx = Fn9743(m, fV)
	a = m.M
	b = m.StepsLeft
	ary = *(*int32)(unsafe.Add(a, _consts[32]))
	sj = arx
	sk = ary
	sl = arw
	goto wH
wI:
	m.StepsLeft = b - 1
	arA = Fn7417(m, sl, fV, sj, sk)
	a = m.M
	b = m.StepsLeft
	E4 = 1
	arB = m.G1
	if arB == E4 {
		E6 = fV
		E7 = sj
		E8 = sk
		E9 = sl
		Fa = E4
		goto aX
	}
	E5 = arA
	goto wJ
wK:
	Fb = E5
	goto aW
f4:
	m.StepsLeft = b - 1
	arO = Fn3491(m, cM, x)
	a = m.M
	b = m.StepsLeft
	arP = m.G1
	if arP == 1 {
		g = bl
		h = cL
		i = e
		j = cM
		k = d1
		l = d2
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 66
		goto a
	}
	Fc = arO
	goto f5
f6:
	Fd = base.B2i32(f == 0)
	if f == 0 {
		b2 = cM
		sw = Fd
		goto D
	}
	sm = Fd
	goto f7
f8:
	Fe = 0
	arS = m.G1
	if arS == 2 {
		goto wL
	}
	d3 = cM
	so = f
	sp = Fe
wM:
	ar0 = m.G1
	if ar0 == 2 {
		goto wN
	}
	sq = Fe
wO:
	ar7 = m.G1
	ar8 = m.G1
	if ar8 != 0 {
		goto wP
	}
	ar9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	Ff = 127
	Fg = int32(uint32(ar9)>>22) & Ff
	sr = Fg
	Fh = base.B2i32(Fg != Ff)
wQ:
	if Fh != 0 {
		goto wR
	}
	Fi = 1
wS:
	ss = 0
	asa = m.G1
	if base.B2i32(asa == ss)|base.B2i32(sq == ss) != 0 {
		goto wT
	}
	Fj = ss
wU:
	if Fj != 0 {
		goto wV
	}
	st = sr
wW:
	asd = m.G1
	if asd == 0 {
		goto wX
	}
	su = st
wY:
	asf = m.G1
	if base.B2i32(asf == 0)|base.B2i32(sq == 1) != 0 {
		goto wZ
	}
	Fl = d3
w0:
	asi = m.G1
	if asi == 0 {
		goto w1
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ass = m.G1
	if ass == 1 {
		g = bl
		h = cL
		i = e
		j = cM
		k = sm
		l = d2
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 67
		goto a
	}
	Fp = Fo
	goto f9
wL:
	arT = m.G2
	arU = m.G2
	arV = *(*int32)(unsafe.Add(a, uint32(arU)))
	*(*int32)(unsafe.Add(a, uint32(arT))) = arV - 12
	arW = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(arW)))
	arX = *(*int32)(unsafe.Add(a, uint32(sn)))
	arY = *(*int32)(unsafe.Add(a, uint32(sn)+8))
	arZ = *(*int32)(unsafe.Add(a, uint32(sn)+4))
	d3 = arX
	so = arZ
	sp = arY
	goto wM
aZ:
	asj = m.G2
	ask = *(*int32)(unsafe.Add(a, uint32(asj)))
	*(*int32)(unsafe.Add(a, uint32(ask))) = Fn
	asl = m.G2
	asm = m.G2
	asn = *(*int32)(unsafe.Add(a, uint32(asm)))
	*(*int32)(unsafe.Add(a, uint32(asl))) = asn + 4
	aso = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(aso)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = d3
	*(*int32)(unsafe.Add(a, uint32(sv)+4)) = so
	*(*int32)(unsafe.Add(a, uint32(sv)+8)) = Fm
	asp = m.G2
	asq = m.G2
	asr = *(*int32)(unsafe.Add(a, uint32(asq)))
	*(*int32)(unsafe.Add(a, uint32(asp))) = asr + 12
	Fo = 0
	goto aY
wN:
	ar1 = m.G2
	ar2 = m.G2
	ar3 = *(*int32)(unsafe.Add(a, uint32(ar2)))
	*(*int32)(unsafe.Add(a, uint32(ar1))) = ar3 - 4
	ar4 = m.G2
	ar5 = *(*int32)(unsafe.Add(a, uint32(ar4)))
	ar6 = *(*int32)(unsafe.Add(a, uint32(ar5)))
	sq = ar6
	goto wO
wP:
	sr = sp
	Fh = sp
	goto wQ
wR:
	Fi = ar7
	goto wS
wT:
	Fj = Fi
	goto wU
wV:
	m.StepsLeft = b - 1
	asb = Fn3462(m, d3)
	a = m.M
	b = m.StepsLeft
	asc = m.G1
	if asc == 1 {
		Fm = sr
		Fn = 0
		goto aZ
	}
	st = asb
	goto wW
wX:
	m.StepsLeft = b - 1
	ase = Fn3469(m, st)
	a = m.M
	b = m.StepsLeft
	su = ase
	goto wY
wZ:
	m.StepsLeft = b - 1
	asg = Fn7446(m, d3, su, so, 0, 2)
	a = m.M
	b = m.StepsLeft
	Fk = 1
	ash = m.G1
	if ash == Fk {
		Fm = su
		Fn = Fk
		goto aZ
	}
	Fl = asg
	goto w0
w1:
	Fo = Fl
	goto aY
ga:
	Fq = *(*int32)(unsafe.Add(a, uint32(e)+108))
	d4 = Fq
	d5 = base.B2i32(Fq == 0)
	goto gb
gc:
	Fr = asu
	goto gd
ge:
	jC = 0
	asw = m.G1
	if asw == 2 {
		goto w2
	}
	jE = d4
	sx = jC
	sy = jC
	sz = jC
w3:
	asF = m.G1
	if asF == 2 {
		goto w4
	}
	sA = jC
w5:
	asM = m.G1
	if asM == 0 {
		goto w6
	}
	jF = jE
w7:
	asO = m.G1
	Fs = 0
	if base.B2i32(asO == Fs)|base.B2i32(sA == Fs) != 0 {
		goto w8
	}
w9:
	asQ = m.G1
	if asQ == 0 {
		goto xa
	}
	fW = jF
xb:
	asR = m.G1
	if asR == 0 {
		goto xc
	}
	sB = sx
	sC = sy
	sD = sz
xd:
	asV = m.G1
	if base.B2i32(asV == 0)|base.B2i32(sA == 1) != 0 {
		goto xe
	}
	Fv = fW
xf:
	asY = m.G1
	if asY == 0 {
		goto xg
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	as8 = m.G1
	if as8 == 1 {
		g = bl
		h = cL
		i = e
		j = b2
		k = d4
		l = d5
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 68
		goto a
	}
	cN = FB
	goto gf
w2:
	asx = m.G2
	asy = m.G2
	asz = *(*int32)(unsafe.Add(a, uint32(asy)))
	*(*int32)(unsafe.Add(a, uint32(asx))) = asz - 16
	asA = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(asA)))
	asB = *(*int32)(unsafe.Add(a, uint32(jD)))
	asC = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	asD = *(*int32)(unsafe.Add(a, uint32(jD)+8))
	asE = *(*int32)(unsafe.Add(a, uint32(jD)+12))
	jE = asB
	sx = asE
	sy = asC
	sz = asD
	goto w3
a1:
	asZ = m.G2
	as0 = *(*int32)(unsafe.Add(a, uint32(asZ)))
	*(*int32)(unsafe.Add(a, uint32(as0))) = FA
	as1 = m.G2
	as2 = m.G2
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)))
	*(*int32)(unsafe.Add(a, uint32(as1))) = as3 + 4
	as4 = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(as4)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = Fw
	*(*int32)(unsafe.Add(a, uint32(jG)+4)) = Fy
	*(*int32)(unsafe.Add(a, uint32(jG)+8)) = Fz
	*(*int32)(unsafe.Add(a, uint32(jG)+12)) = Fx
	as5 = m.G2
	as6 = m.G2
	as7 = *(*int32)(unsafe.Add(a, uint32(as6)))
	*(*int32)(unsafe.Add(a, uint32(as5))) = as7 + 16
	FB = 0
	goto a0
w4:
	asG = m.G2
	asH = m.G2
	asI = *(*int32)(unsafe.Add(a, uint32(asH)))
	*(*int32)(unsafe.Add(a, uint32(asG))) = asI - 4
	asJ = m.G2
	asK = *(*int32)(unsafe.Add(a, uint32(asJ)))
	asL = *(*int32)(unsafe.Add(a, uint32(asK)))
	sA = asL
	goto w5
w6:
	if jE != 0 {
		fW = jE
		goto xb
	}
	asN = *(*int32)(unsafe.Add(a, _consts[30]))
	jF = asN
	goto w7
w8:
	Ft = 0
	m.StepsLeft = b - 1
	Fn3887(m, jF, 16844581, Ft)
	a = m.M
	b = m.StepsLeft
	asP = m.G1
	if asP == 1 {
		Fw = jF
		Fx = sx
		Fy = sy
		Fz = sz
		FA = Ft
		goto a1
	}
	goto w9
xa:
	base.Wasm_trap_unreachable()
	for {
	}
xc:
	asS = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	asT = Fn9743(m, fW)
	a = m.M
	b = m.StepsLeft
	asU = *(*int32)(unsafe.Add(a, _consts[32]))
	sB = asT
	sC = asU
	sD = asS
	goto xd
xe:
	m.StepsLeft = b - 1
	asW = Fn7417(m, sD, fW, sB, sC)
	a = m.M
	b = m.StepsLeft
	Fu = 1
	asX = m.G1
	if asX == Fu {
		Fw = fW
		Fx = sB
		Fy = sC
		Fz = sD
		FA = Fu
		goto a1
	}
	Fv = asW
	goto xf
xg:
	FB = Fv
	goto a0
gg:
	m.StepsLeft = b - 1
	ata = Fn3491(m, cN, x)
	a = m.M
	b = m.StepsLeft
	atb = m.G1
	if atb == 1 {
		g = bl
		h = cN
		i = e
		j = b2
		k = d4
		l = d5
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 69
		goto a
	}
	FC = ata
	goto gh
gi:
	FD = base.B2i32(f == 0)
	if f == 0 {
		fX = cN
		sO = FD
		goto E
	}
	sE = FD
	goto gj
gk:
	FE = 0
	ate = m.G1
	if ate == 2 {
		goto xh
	}
	d6 = cN
	sG = f
	sH = FE
xi:
	atm = m.G1
	if atm == 2 {
		goto xj
	}
	sI = FE
xk:
	att = m.G1
	atu = m.G1
	if atu != 0 {
		goto xl
	}
	atv = *(*int32)(unsafe.Add(a, uint32(d6)))
	FF = 127
	FG = int32(uint32(atv)>>22) & FF
	sJ = FG
	FH = base.B2i32(FG != FF)
xm:
	if FH != 0 {
		goto xn
	}
	FI = 1
xo:
	sK = 0
	atw = m.G1
	if base.B2i32(atw == sK)|base.B2i32(sI == sK) != 0 {
		goto xp
	}
	FJ = sK
xq:
	if FJ != 0 {
		goto xr
	}
	sL = sJ
xs:
	atz = m.G1
	if atz == 0 {
		goto xt
	}
	sM = sL
xu:
	atB = m.G1
	if base.B2i32(atB == 0)|base.B2i32(sI == 1) != 0 {
		goto xv
	}
	FL = d6
xw:
	atE = m.G1
	if atE == 0 {
		goto xx
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	atO = m.G1
	if atO == 1 {
		g = bl
		h = cN
		i = e
		j = b2
		k = sE
		l = d5
		n = f
		o = b1
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 70
		goto a
	}
	FP = FO
	goto gl
xh:
	atf = m.G2
	atg = m.G2
	ath = *(*int32)(unsafe.Add(a, uint32(atg)))
	*(*int32)(unsafe.Add(a, uint32(atf))) = ath - 12
	ati = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(ati)))
	atj = *(*int32)(unsafe.Add(a, uint32(sF)))
	atk = *(*int32)(unsafe.Add(a, uint32(sF)+8))
	atl = *(*int32)(unsafe.Add(a, uint32(sF)+4))
	d6 = atj
	sG = atl
	sH = atk
	goto xi
a3:
	atF = m.G2
	atG = *(*int32)(unsafe.Add(a, uint32(atF)))
	*(*int32)(unsafe.Add(a, uint32(atG))) = FN
	atH = m.G2
	atI = m.G2
	atJ = *(*int32)(unsafe.Add(a, uint32(atI)))
	*(*int32)(unsafe.Add(a, uint32(atH))) = atJ + 4
	atK = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(atK)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = d6
	*(*int32)(unsafe.Add(a, uint32(sN)+4)) = sG
	*(*int32)(unsafe.Add(a, uint32(sN)+8)) = FM
	atL = m.G2
	atM = m.G2
	atN = *(*int32)(unsafe.Add(a, uint32(atM)))
	*(*int32)(unsafe.Add(a, uint32(atL))) = atN + 12
	FO = 0
	goto a2
xj:
	atn = m.G2
	ato = m.G2
	atp = *(*int32)(unsafe.Add(a, uint32(ato)))
	*(*int32)(unsafe.Add(a, uint32(atn))) = atp - 4
	atq = m.G2
	atr = *(*int32)(unsafe.Add(a, uint32(atq)))
	ats = *(*int32)(unsafe.Add(a, uint32(atr)))
	sI = ats
	goto xk
xl:
	sJ = sH
	FH = sH
	goto xm
xn:
	FI = att
	goto xo
xp:
	FJ = FI
	goto xq
xr:
	m.StepsLeft = b - 1
	atx = Fn3462(m, d6)
	a = m.M
	b = m.StepsLeft
	aty = m.G1
	if aty == 1 {
		FM = sJ
		FN = 0
		goto a3
	}
	sL = atx
	goto xs
xt:
	m.StepsLeft = b - 1
	atA = Fn3469(m, sL)
	a = m.M
	b = m.StepsLeft
	sM = atA
	goto xu
xv:
	m.StepsLeft = b - 1
	atC = Fn7446(m, d6, sM, sG, 0, 2)
	a = m.M
	b = m.StepsLeft
	FK = 1
	atD = m.G1
	if atD == FK {
		FM = sM
		FN = FK
		goto a3
	}
	FL = atC
	goto xw
xx:
	FO = FL
	goto a2
gm:
	FQ = *(*int32)(unsafe.Add(a, uint32(e)+116))
	FR = 0
	atQ = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if atQ != 0 {
		goto xy
	}
	FS = FR
xz:
	d7 = FS
	fY = FQ
	d8 = base.B2i32(FQ+1073741824 < FR)
	goto gn
xy:
	FS = 6
	goto xz
gp:
	atS = m.G1
	if base.B2i32(atS == 0)|base.B2i32(z == 71) != 0 {
		goto xA
	}
	F2 = fY
xB:
	f0 = F2
	goto gq
xA:
	sP = 0
	atT = m.G1
	if atT == 2 {
		goto xC
	}
	fZ = fY
	FT = sP
	FU = sP
xD:
	at1 = m.G1
	if at1 == 2 {
		goto xE
	}
	FV = sP
xF:
	at8 = m.G1
	if at8 == 0 {
		goto xG
	}
	jH = FT
	jI = FU
xH:
	aua = m.G1
	FX = 0
	if base.B2i32(aua == FX)|base.B2i32(FV == FX) != 0 {
		goto xI
	}
	cO = jH
xJ:
	aud = m.G1
	if aud == 0 {
		goto xK
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	auo = m.G1
	if auo == 1 {
		g = bl
		h = fX
		i = e
		j = b2
		k = d7
		l = fY
		n = f
		o = d8
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 71
		goto a
	}
	F2 = F1
	goto xB
xC:
	atU = m.G2
	atV = m.G2
	atW = *(*int32)(unsafe.Add(a, uint32(atV)))
	*(*int32)(unsafe.Add(a, uint32(atU))) = atW - 12
	atX = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(atX)))
	atY = *(*int32)(unsafe.Add(a, uint32(sQ)))
	atZ = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	at0 = *(*int32)(unsafe.Add(a, uint32(sQ)+8))
	fZ = atY
	FT = atZ
	FU = at0
	goto xD
xL:
	auf = m.G2
	aug = *(*int32)(unsafe.Add(a, uint32(auf)))
	*(*int32)(unsafe.Add(a, uint32(aug))) = 0
	auh = m.G2
	aui = m.G2
	auj = *(*int32)(unsafe.Add(a, uint32(aui)))
	*(*int32)(unsafe.Add(a, uint32(auh))) = auj + 4
	auk = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(auk)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = fZ
	*(*int32)(unsafe.Add(a, uint32(sT)+4)) = jH
	*(*int32)(unsafe.Add(a, uint32(sT)+8)) = jI
	aul = m.G2
	aum = m.G2
	aun = *(*int32)(unsafe.Add(a, uint32(aum)))
	*(*int32)(unsafe.Add(a, uint32(aul))) = aun + 12
	F1 = 0
	goto a4
xE:
	at2 = m.G2
	at3 = m.G2
	at4 = *(*int32)(unsafe.Add(a, uint32(at3)))
	*(*int32)(unsafe.Add(a, uint32(at2))) = at4 - 4
	at5 = m.G2
	at6 = *(*int32)(unsafe.Add(a, uint32(at5)))
	at7 = *(*int32)(unsafe.Add(a, uint32(at6)))
	FV = at7
	goto xF
xG:
	FW = fZ >> 31
	at9 = *(*int32)(unsafe.Add(a, _consts[28]))
	jH = at9
	jI = FW ^ fZ - FW
	goto xH
xI:
	sR = 1
	m.StepsLeft = b - 1
	aub = Fn3147(m, jH, sR, sR)
	a = m.M
	b = m.StepsLeft
	auc = m.G1
	if auc == sR {
		goto xL
	}
	cO = aub
	goto xJ
xK:
	sS = *(*int32)(unsafe.Add(a, uint32(cO)))
	if sS&16384 != 0 {
		goto xM
	}
	aue = *(*int32)(unsafe.Add(a, uint32(cO+16)))
	*(*int32)(unsafe.Add(a, uint32(aue))) = jI
	FZ = sS
	F0 = 1
xN:
	*(*int32)(unsafe.Add(a, uint32(cO+12))) = F0
	if fZ < 0 {
		goto xO
	}
xP:
	F1 = cO
	goto a4
xM:
	FY = sS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(cO))) = FY
	FZ = FY
	F0 = jI
	goto xN
xO:
	*(*int32)(unsafe.Add(a, uint32(cO))) = FZ & -8193
	goto xP
gr:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d7
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fX
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	jJ = e + 32
	f1 = e + 96
	goto gs
gt:
	m.StepsLeft = b - 1
	aur = Fn4042(m, 485, jJ, f1)
	a = m.M
	b = m.StepsLeft
	aus = m.G1
	if aus == 1 {
		g = bl
		h = jJ
		i = e
		j = f1
		k = d7
		l = f0
		n = f
		o = d8
		p = y
		q = x
		r = A
		s = bm
		t = bn
		u = B
		v = C
		w = 72
		goto a
	}
	sU = aur
	goto gu
gw:
	jX = F4
	goto gx
gy:
	m.StepsLeft = b - 1
	auw = Fn4042(m, 486, f3, jX)
	a = m.M
	b = m.StepsLeft
	aux = m.G1
	if aux == 1 {
		g = jK
		h = jX
		i = f2
		j = jL
		k = jN
		l = jO
		n = jP
		o = jQ
		p = f3
		q = jR
		r = jS
		s = jT
		t = jU
		u = jV
		v = jW
		w = 73
		goto a
	}
	s5 = auw
	goto gz
gB:
	kb = F5
	goto gC
gD:
	m.StepsLeft = b - 1
	auB = Fn4042(m, 487, f5, kb)
	a = m.M
	b = m.StepsLeft
	auC = m.G1
	if auC == 1 {
		g = kb
		h = jY
		i = f4
		j = jZ
		k = j1
		l = j2
		n = j3
		o = j4
		p = f5
		q = j5
		r = j6
		s = j7
		t = j8
		u = j9
		v = ka
		w = 74
		goto a
	}
	tg = auB
	goto gE
gH:
	ke = F6
	goto gI
gJ:
	m.StepsLeft = b - 1
	auG = Fn4042(m, 488, kd, ke)
	a = m.M
	b = m.StepsLeft
	auH = m.G1
	if auH == 1 {
		g = ke
		h = th
		i = kc
		j = ti
		k = tk
		l = tl
		n = tm
		o = tn
		p = kd
		q = to
		r = tp
		s = tq
		t = tr
		u = ts
		v = tt
		w = 75
		goto a
	}
	Gh = auG
	goto gK
gL:
	GI = Gi
	goto gM
gN:
	aa = bo
	goto gO
gP:
	auL = m.G1
	if auL == 2 {
		goto xQ
	}
	GJ = 0
xR:
	auS = m.G1
	if aa != 0 {
		goto xS
	}
	GK = 1
xT:
	if GK == 0 {
		goto xU
	}
	auX = m.G1
	GW = 0
	if base.B2i32(auX == GW)|base.B2i32(GJ == GW) != 0 {
		goto xV
	}
xW:
	auZ = m.G1
	if auZ == 0 {
		goto xX
	}
a5:
	au5 = m.G1
	if au5 == 1 {
		g = aE
		h = aa
		i = an
		j = aL
		k = aN
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = aT
		s = aU
		t = aV
		u = aF
		v = aW
		w = 76
		goto a
	}
	goto gQ
xY:
	au0 = m.G2
	au1 = *(*int32)(unsafe.Add(a, uint32(au0)))
	*(*int32)(unsafe.Add(a, uint32(au1))) = 0
	au2 = m.G2
	au3 = m.G2
	au4 = *(*int32)(unsafe.Add(a, uint32(au3)))
	*(*int32)(unsafe.Add(a, uint32(au2))) = au4 + 4
	goto a5
xQ:
	auM = m.G2
	auN = m.G2
	auO = *(*int32)(unsafe.Add(a, uint32(auN)))
	*(*int32)(unsafe.Add(a, uint32(auM))) = auO - 4
	auP = m.G2
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)))
	auR = *(*int32)(unsafe.Add(a, uint32(auQ)))
	GJ = auR
	goto xR
xS:
	GK = auS
	goto xT
xU:
	auT = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch auT - 3 {
	case 0:
		goto xZ
	default:
	case 2:
		goto x0
	case 3:
		goto x1
	case 4:
		goto x2
	case 6:
		goto x3
	}
i:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+48)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = c5
	*(*int64)(unsafe.Add(a, uint32(aa))) = c5
	goto a5
k:
	m.StepsLeft = b - 1
	Fn9752(m, kg)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	GV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if GV == 0 {
		goto i
	}
	kg = GV
	goto k
x3:
	GU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if GU == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9752(m, GU)
	a = m.M
	b = m.StepsLeft
	goto l
x2:
	GT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if GT == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn9752(m, GT)
	a = m.M
	b = m.StepsLeft
	goto l
x1:
	GQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if GQ != 0 {
		goto x4
	}
x5:
	GR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if GR != 0 {
		goto x6
	}
x7:
	GS = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if GS != 0 {
		kg = GS
		goto k
	}
	goto i
x0:
	GP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if GP != 0 {
		kg = GP
		goto k
	}
	goto i
xZ:
	GL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if GL != 0 {
		goto x8
	}
x9:
	tu = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	auU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if tu != auU {
		goto ya
	}
	tv = tu
yb:
	if tv != 0 {
		kg = tv
		goto k
	}
	goto i
x8:
	m.StepsLeft = b - 1
	Fn9752(m, GL)
	a = m.M
	b = m.StepsLeft
	goto x9
ya:
	kf = tu
yc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GM = *(*int32)(unsafe.Add(a, uint32(kf)))
	if GM != 0 {
		goto yd
	}
ye:
	GN = *(*int32)(unsafe.Add(a, uint32(kf+4)))
	if GN != 0 {
		goto yf
	}
yg:
	GO = kf + 8
	auV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if GO != auV {
		kf = GO
		goto yc
	}
	auW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	tv = auW
	goto yb
yd:
	m.StepsLeft = b - 1
	Fn9752(m, GM)
	a = m.M
	b = m.StepsLeft
	goto ye
yf:
	m.StepsLeft = b - 1
	Fn9752(m, GN)
	a = m.M
	b = m.StepsLeft
	goto yg
x4:
	m.StepsLeft = b - 1
	Fn9752(m, GQ)
	a = m.M
	b = m.StepsLeft
	goto x5
x6:
	m.StepsLeft = b - 1
	Fn9752(m, GR)
	a = m.M
	b = m.StepsLeft
	goto x7
xV:
	m.StepsLeft = b - 1
	Fn9640(m, 16789706, 16906919, 989, 16867080)
	a = m.M
	b = m.StepsLeft
	auY = m.G1
	if auY == 1 {
		goto xY
	}
	goto xW
xX:
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	kh = *(*int32)(unsafe.Add(a, uint32(an)+96))
	if kh != 0 {
		IV = aE
		ua = kh
		IW = an
		IX = aL
		IY = aM
		IZ = aN
		I0 = aO
		I1 = aP
		I2 = aQ
		I3 = aR
		I4 = aS
		I5 = aT
		I6 = aU
		I7 = aV
		I8 = aF
		I9 = aW
		goto hd
	}
	if aE != 0 {
		wc = aE
		ep = kh
		dh = an
		eq = aL
		er = aM
		es = aN
		et = aO
		gG = a1
		eu = aP
		ev = aQ
		ew = aR
		ex = aS
		cj = aT
		gH = a2
		gI = a3
		gJ = a4
		gK = a5
		ey = aU
		ez = aV
		gL = a6
		gM = a7
		gN = a8
		gO = a9
		eA = aF
		eB = aW
		gP = ba
		goto cC
	}
	GX = kh
	goto gS
gT:
	*(*int32)(unsafe.Add(a, uint32(an)+32)) = an + 156
	m.G0 = an + 160
	m.StepsLeft = b
	return aF
gU:
	au9 = m.G1
	if au9 == 2 {
		goto yh
	}
	aG = bt
	tG = b3
	GY = 0
	GZ = tw
	G3 = tx
	G4 = tz
	G5 = tA
	c1 = tB
	b4 = tC
	b5 = tD
	kj = tE
	b6 = tF
yi:
	avq = m.G1
	if avq == 2 {
		goto yj
	}
	bu = ty
yk:
	avx = m.G1
	if avx == 0 {
		goto yl
	}
	tH = GZ
	bv = G3
ym:
	avA = m.G1
	if avA == 0 {
		goto yn
	}
	f6 = GY
	kk = tH
	f7 = G4
	ea = G5
yo:
	avG = m.G1
	if f6 != 0 {
		goto yp
	}
	G7 = 1
yq:
	if G7 != 0 {
		goto yr
	}
	f8 = f6
ys:
	avL = m.G1
	if avL != 0 {
		goto yt
	}
	b7 = kk + 1
yu:
	avM = m.G1
	if base.B2i32(avM == 0)|base.B2i32(bu == 1) != 0 {
		goto yv
	}
	bz = kj
yw:
	awf = m.G1
	if awf == 0 {
		goto yx
	}
	f9 = f7
yy:
	awh = m.G1
	if f9 != 0 {
		goto yz
	}
	Hg = 1
yA:
	if Hg != 0 {
		goto yB
	}
	b8 = f9
yC:
	awm = m.G1
	if awm == 0 {
		goto yD
	}
	c2 = f8
	km = ea
yE:
	awn = m.G1
	if awn|km == 0 {
		goto yF
	}
	awo = m.G1
	if base.B2i32(awo == 0)|base.B2i32(bu == 3) != 0 {
		goto yG
	}
	Hs = km
yH:
	Ht = b7
	c3 = Hs
yI:
	awU = m.G1
	if awU != 0 {
		goto yJ
	}
	kp = base.B2i32(1073741823 < uint32(c2))
yK:
	awV = m.G1
	if kp|awV == 0 {
		goto yL
	}
	awW = m.G1
	if base.B2i32(awW == 0)|base.B2i32(bu == 4) != 0 {
		goto yM
	}
	HF = c1
yN:
	HG = kp
	ed = HF
yO:
	axs = m.G1
	if axs == 0 {
		goto yP
	}
	ks = c2
	ga = HG
yQ:
	axt = m.G1
	if axt|ks == 0 {
		goto yR
	}
	axu = m.G1
	if base.B2i32(axu == 0)|base.B2i32(bu == 5) != 0 {
		goto yS
	}
	HT = b4
yT:
	HU = ga
	gb = HT
yU:
	ax0 = m.G1
	if ax0 == 0 {
		goto yV
	}
	kv = ks
	gc = HU
	ef = b5
	gd = b6
yW:
	ax1 = m.G1
	HX = 0
	if gd&base.B2i32(ax1 == HX) == HX {
		goto yX
	}
	kB = kv
yY:
	ayH = m.G1
	ayI = m.G1
	if ayI != 0 {
		goto yZ
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	kC = Ib
	Ic = base.B2i32(Ib == 0)
y0:
	if Ic != 0 {
		goto y1
	}
	Id = 1
y2:
	if Id != 0 {
		goto y3
	}
	t1 = gc
y4:
	azo = m.G1
	if azo == 0 {
		goto y5
	}
	t2 = kC
y6:
	azp = m.G1
	if base.B2i32(azp == 0)|base.B2i32(bu == 8) != 0 {
		goto y7
	}
	Is = t2
y8:
	It = Is
y9:
	azs = m.G1
	if azs == 0 {
		goto za
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	azC = m.G1
	if azC == 1 {
		g = d9
		h = cP
		i = ki
		j = cQ
		k = cS
		l = cT
		n = cU
		o = cV
		p = cW
		q = cX
		r = bt
		s = cY
		t = cZ
		u = c0
		v = b3
		w = 77
		goto a
	}
	eg = Iu
	goto gV
yh:
	ava = m.G2
	avb = m.G2
	avc = *(*int32)(unsafe.Add(a, uint32(avb)))
	*(*int32)(unsafe.Add(a, uint32(ava))) = avc - 48
	avd = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(avd)))
	ave = *(*int32)(unsafe.Add(a, uint32(bb)))
	avf = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	avg = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	avh = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	avi = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	avj = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	avk = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	avl = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	avm = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	avn = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	avo = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	avp = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aG = ave
	tG = avo
	GY = avp
	GZ = avf
	G3 = avg
	G4 = avi
	G5 = avh
	c1 = avj
	b4 = avk
	b5 = avl
	kj = avm
	b6 = avn
	goto yi
g:
	azt = m.G2
	azu = *(*int32)(unsafe.Add(a, uint32(azt)))
	*(*int32)(unsafe.Add(a, uint32(azu))) = bK
	azv = m.G2
	azw = m.G2
	azx = *(*int32)(unsafe.Add(a, uint32(azw)))
	*(*int32)(unsafe.Add(a, uint32(azv))) = azx + 4
	azy = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(azy)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bA
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = tG
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = bD
	*(*int32)(unsafe.Add(a, uint32(bc)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(bc)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(bc)+36)) = bH
	*(*int32)(unsafe.Add(a, uint32(bc)+40)) = bI
	*(*int32)(unsafe.Add(a, uint32(bc)+44)) = bJ
	azz = m.G2
	azA = m.G2
	azB = *(*int32)(unsafe.Add(a, uint32(azA)))
	*(*int32)(unsafe.Add(a, uint32(azz))) = azB + 48
	Iu = 0
	goto a6
yj:
	avr = m.G2
	avs = m.G2
	avt = *(*int32)(unsafe.Add(a, uint32(avs)))
	*(*int32)(unsafe.Add(a, uint32(avr))) = avt - 4
	avu = m.G2
	avv = *(*int32)(unsafe.Add(a, uint32(avu)))
	avw = *(*int32)(unsafe.Add(a, uint32(avv)))
	bu = avw
	goto yk
yl:
	avy = m.G0
	G6 = avy - 32
	m.G0 = G6
	avz = *(*int32)(unsafe.Add(a, uint32(aG)))
	tH = base.B2i32(avz != 1)
	bv = G6
	goto ym
yn:
	if tH != 0 {
		avC = *(*int32)(unsafe.Add(a, uint32(aG)+40))
		avD = *(*int32)(unsafe.Add(a, _consts[33]))
		avE = *(*int32)(unsafe.Add(a, uint32(aG)+36))
		avF = *(*int32)(unsafe.Add(a, _consts[34]))
		f6 = avF
		kk = avE
		f7 = avD
		ea = avC
		goto yo
	}
	avB = *(*int32)(unsafe.Add(a, _consts[35]))
	It = avB
	goto y9
yp:
	G7 = avG
	goto yq
yr:
	avH = m.G1
	G8 = 0
	if base.B2i32(avH == G8)|base.B2i32(bu == G8) != 0 {
		goto zb
	}
	tI = f6
zc:
	avK = m.G1
	if avK == 0 {
		goto zd
	}
ze:
	f8 = tI
	goto ys
zb:
	m.StepsLeft = b - 1
	avI = Fn7829(m, 16824068, 11)
	a = m.M
	b = m.StepsLeft
	avJ = m.G1
	if avJ == 1 {
		bA = aG
		bB = f6
		bC = kk
		bD = f7
		bE = ea
		bF = c1
		bG = b4
		bH = b5
		bI = kj
		bJ = b6
		bK = 0
		goto g
	}
	tI = avI
	goto zc
zd:
	*(*int32)(unsafe.Add(a, _consts[34])) = tI
	goto ze
yt:
	b7 = kk
	goto yu
yv:
	avN = m.G1
	if avN == 2 {
		goto zf
	}
	kl = f7
	tJ = f8
zg:
	avU = m.G1
	avV = m.G1
	if avV == 2 {
		goto zh
	}
	Ha = 0
zi:
	if base.B2i32(avU == 0)|base.B2i32(Ha == 0) != 0 {
		goto zj
	}
	Hc = kl
zk:
	av4 = m.G1
	if av4 == 0 {
		goto zl
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Hf = 1
	awe = m.G1
	if awe == Hf {
		bA = aG
		bB = f8
		bC = b7
		bD = f7
		bE = ea
		bF = c1
		bG = b4
		bH = b5
		bI = kj
		bJ = b6
		bK = Hf
		goto g
	}
	bz = He
	goto yw
zf:
	avO = m.G2
	avP = m.G2
	avQ = *(*int32)(unsafe.Add(a, uint32(avP)))
	*(*int32)(unsafe.Add(a, uint32(avO))) = avQ - 8
	avR = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(avR)))
	avS = *(*int32)(unsafe.Add(a, uint32(G9)))
	avT = *(*int32)(unsafe.Add(a, uint32(G9)+4))
	kl = avS
	tJ = avT
	goto zg
zm:
	av5 = m.G2
	av6 = *(*int32)(unsafe.Add(a, uint32(av5)))
	*(*int32)(unsafe.Add(a, uint32(av6))) = tK
	av7 = m.G2
	av8 = m.G2
	av9 = *(*int32)(unsafe.Add(a, uint32(av8)))
	*(*int32)(unsafe.Add(a, uint32(av7))) = av9 + 4
	awa = m.G2
	Hd = *(*int32)(unsafe.Add(a, uint32(awa)))
	*(*int32)(unsafe.Add(a, uint32(Hd))) = kl
	*(*int32)(unsafe.Add(a, uint32(Hd)+4)) = tJ
	awb = m.G2
	awc = m.G2
	awd = *(*int32)(unsafe.Add(a, uint32(awc)))
	*(*int32)(unsafe.Add(a, uint32(awb))) = awd + 8
	He = 0
	goto a7
zh:
	avW = m.G2
	avX = m.G2
	avY = *(*int32)(unsafe.Add(a, uint32(avX)))
	*(*int32)(unsafe.Add(a, uint32(avW))) = avY - 4
	avZ = m.G2
	av0 = *(*int32)(unsafe.Add(a, uint32(avZ)))
	av1 = *(*int32)(unsafe.Add(a, uint32(av0)))
	Ha = av1
	goto zi
zj:
	tK = 0
	Hb = 1
	m.StepsLeft = b - 1
	av2 = Fn8429(m, kl, tJ, tK, Hb, tK)
	a = m.M
	b = m.StepsLeft
	av3 = m.G1
	if av3 == Hb {
		goto zm
	}
	Hc = av2
	goto zk
zl:
	He = Hc
	goto a7
yx:
	awg = *(*int32)(unsafe.Add(a, _consts[36]))
	f9 = awg
	goto yy
yz:
	Hg = awh
	goto yA
yB:
	awi = m.G1
	if base.B2i32(awi == 0)|base.B2i32(bu == 2) != 0 {
		goto zn
	}
	tL = f9
zo:
	awl = m.G1
	if awl == 0 {
		goto zp
	}
zq:
	b8 = tL
	goto yC
zn:
	m.StepsLeft = b - 1
	awj = Fn7829(m, 16783725, 3)
	a = m.M
	b = m.StepsLeft
	awk = m.G1
	if awk == 1 {
		bA = aG
		bB = f8
		bC = b7
		bD = f9
		bE = ea
		bF = c1
		bG = b4
		bH = b5
		bI = bz
		bJ = b6
		bK = 2
		goto g
	}
	tL = awj
	goto zo
zp:
	*(*int32)(unsafe.Add(a, _consts[36])) = tL
	goto zq
yD:
	c2 = ea + 1
	km = base.B2i32(1073741823 < uint32(b7))
	goto yE
yF:
	Hh = 1
	Hi = b7 << (uint(Hh) % 32)
	Ht = Hi
	c3 = Hi | Hh
	goto yI
yG:
	Hj = 0
	awp = m.G1
	if awp == 2 {
		goto zr
	}
	kn = b7
	Hl = Hj
zs:
	aww = m.G1
	if aww == 2 {
		goto zt
	}
	Hm = Hj
zu:
	awD = m.G1
	if awD == 0 {
		goto zv
	}
	ko = Hl
zw:
	awF = m.G1
	Hn = 0
	if base.B2i32(awF == Hn)|base.B2i32(Hm == Hn) != 0 {
		goto zx
	}
	eb = ko
zy:
	awI = m.G1
	if awI == 0 {
		goto zz
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	awT = m.G1
	if awT == 1 {
		bA = aG
		bB = c2
		bC = b7
		bD = b8
		bE = km
		bF = c1
		bG = b4
		bH = b5
		bI = bz
		bJ = b6
		bK = 3
		goto g
	}
	Hs = Hr
	goto yH
zr:
	awq = m.G2
	awr = m.G2
	aws = *(*int32)(unsafe.Add(a, uint32(awr)))
	*(*int32)(unsafe.Add(a, uint32(awq))) = aws - 8
	awt = m.G2
	Hk = *(*int32)(unsafe.Add(a, uint32(awt)))
	awu = *(*int32)(unsafe.Add(a, uint32(Hk)))
	awv = *(*int32)(unsafe.Add(a, uint32(Hk)+4))
	kn = awu
	Hl = awv
	goto zs
zA:
	awK = m.G2
	awL = *(*int32)(unsafe.Add(a, uint32(awK)))
	*(*int32)(unsafe.Add(a, uint32(awL))) = 0
	awM = m.G2
	awN = m.G2
	awO = *(*int32)(unsafe.Add(a, uint32(awN)))
	*(*int32)(unsafe.Add(a, uint32(awM))) = awO + 4
	awP = m.G2
	Hq = *(*int32)(unsafe.Add(a, uint32(awP)))
	*(*int32)(unsafe.Add(a, uint32(Hq))) = kn
	*(*int32)(unsafe.Add(a, uint32(Hq)+4)) = ko
	awQ = m.G2
	awR = m.G2
	awS = *(*int32)(unsafe.Add(a, uint32(awR)))
	*(*int32)(unsafe.Add(a, uint32(awQ))) = awS + 8
	Hr = 0
	goto a8
zt:
	awx = m.G2
	awy = m.G2
	awz = *(*int32)(unsafe.Add(a, uint32(awy)))
	*(*int32)(unsafe.Add(a, uint32(awx))) = awz - 4
	awA = m.G2
	awB = *(*int32)(unsafe.Add(a, uint32(awA)))
	awC = *(*int32)(unsafe.Add(a, uint32(awB)))
	Hm = awC
	goto zu
zv:
	awE = *(*int32)(unsafe.Add(a, _consts[28]))
	ko = awE
	goto zw
zx:
	tM = 1
	m.StepsLeft = b - 1
	awG = Fn3147(m, ko, tM, tM)
	a = m.M
	b = m.StepsLeft
	awH = m.G1
	if awH == tM {
		goto zA
	}
	eb = awG
	goto zy
zz:
	Ho = *(*int32)(unsafe.Add(a, uint32(eb)))
	if Ho&16384 != 0 {
		goto zB
	}
	awJ = *(*int32)(unsafe.Add(a, uint32(eb+16)))
	*(*int32)(unsafe.Add(a, uint32(awJ))) = kn
	Hp = 1
zC:
	*(*int32)(unsafe.Add(a, uint32(eb+12))) = Hp
	Hr = eb
	goto a8
zB:
	*(*int32)(unsafe.Add(a, uint32(eb))) = Ho&-16744449 | 32768
	Hp = kn
	goto zC
yJ:
	kp = Ht
	goto yK
yL:
	Hu = 1
	Hv = c2 << (uint(Hu) % 32)
	HG = Hv
	ed = Hv | Hu
	goto yO
yM:
	Hw = 0
	awX = m.G1
	if awX == 2 {
		goto zD
	}
	kq = c2
	Hy = Hw
zE:
	aw4 = m.G1
	if aw4 == 2 {
		goto zF
	}
	Hz = Hw
zG:
	axb = m.G1
	if axb == 0 {
		goto zH
	}
	kr = Hy
zI:
	axd = m.G1
	HA = 0
	if base.B2i32(axd == HA)|base.B2i32(Hz == HA) != 0 {
		goto zJ
	}
	ec = kr
zK:
	axg = m.G1
	if axg == 0 {
		goto zL
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	axr = m.G1
	if axr == 1 {
		bA = aG
		bB = c2
		bC = kp
		bD = b8
		bE = c3
		bF = c1
		bG = b4
		bH = b5
		bI = bz
		bJ = b6
		bK = 4
		goto g
	}
	HF = HE
	goto yN
zD:
	awY = m.G2
	awZ = m.G2
	aw0 = *(*int32)(unsafe.Add(a, uint32(awZ)))
	*(*int32)(unsafe.Add(a, uint32(awY))) = aw0 - 8
	aw1 = m.G2
	Hx = *(*int32)(unsafe.Add(a, uint32(aw1)))
	aw2 = *(*int32)(unsafe.Add(a, uint32(Hx)))
	aw3 = *(*int32)(unsafe.Add(a, uint32(Hx)+4))
	kq = aw2
	Hy = aw3
	goto zE
zM:
	axi = m.G2
	axj = *(*int32)(unsafe.Add(a, uint32(axi)))
	*(*int32)(unsafe.Add(a, uint32(axj))) = 0
	axk = m.G2
	axl = m.G2
	axm = *(*int32)(unsafe.Add(a, uint32(axl)))
	*(*int32)(unsafe.Add(a, uint32(axk))) = axm + 4
	axn = m.G2
	HD = *(*int32)(unsafe.Add(a, uint32(axn)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = kq
	*(*int32)(unsafe.Add(a, uint32(HD)+4)) = kr
	axo = m.G2
	axp = m.G2
	axq = *(*int32)(unsafe.Add(a, uint32(axp)))
	*(*int32)(unsafe.Add(a, uint32(axo))) = axq + 8
	HE = 0
	goto a9
zF:
	aw5 = m.G2
	aw6 = m.G2
	aw7 = *(*int32)(unsafe.Add(a, uint32(aw6)))
	*(*int32)(unsafe.Add(a, uint32(aw5))) = aw7 - 4
	aw8 = m.G2
	aw9 = *(*int32)(unsafe.Add(a, uint32(aw8)))
	axa = *(*int32)(unsafe.Add(a, uint32(aw9)))
	Hz = axa
	goto zG
zH:
	axc = *(*int32)(unsafe.Add(a, _consts[28]))
	kr = axc
	goto zI
zJ:
	tN = 1
	m.StepsLeft = b - 1
	axe = Fn3147(m, kr, tN, tN)
	a = m.M
	b = m.StepsLeft
	axf = m.G1
	if axf == tN {
		goto zM
	}
	ec = axe
	goto zK
zL:
	HB = *(*int32)(unsafe.Add(a, uint32(ec)))
	if HB&16384 != 0 {
		goto zN
	}
	axh = *(*int32)(unsafe.Add(a, uint32(ec+16)))
	*(*int32)(unsafe.Add(a, uint32(axh))) = kq
	HC = 1
zO:
	*(*int32)(unsafe.Add(a, uint32(ec+12))) = HC
	HE = ec
	goto a9
zN:
	*(*int32)(unsafe.Add(a, uint32(ec))) = HB&-16744449 | 32768
	HC = kq
	goto zO
yP:
	HH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ks = base.B2i32(1073741823 < uint32(HH))
	ga = HH
	goto yQ
yR:
	HI = 1
	HJ = ga << (uint(HI) % 32)
	HU = HJ
	gb = HJ | HI
	goto yU
yS:
	HK = 0
	axv = m.G1
	if axv == 2 {
		goto zP
	}
	kt = ga
	HM = HK
zQ:
	axC = m.G1
	if axC == 2 {
		goto zR
	}
	HN = HK
zS:
	axJ = m.G1
	if axJ == 0 {
		goto zT
	}
	ku = HM
zU:
	axL = m.G1
	HO = 0
	if base.B2i32(axL == HO)|base.B2i32(HN == HO) != 0 {
		goto zV
	}
	ee = ku
zW:
	axO = m.G1
	if axO == 0 {
		goto zX
	}
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	axZ = m.G1
	if axZ == 1 {
		bA = aG
		bB = ks
		bC = ga
		bD = b8
		bE = c3
		bF = ed
		bG = b4
		bH = b5
		bI = bz
		bJ = b6
		bK = 5
		goto g
	}
	HT = HS
	goto yT
zP:
	axw = m.G2
	axx = m.G2
	axy = *(*int32)(unsafe.Add(a, uint32(axx)))
	*(*int32)(unsafe.Add(a, uint32(axw))) = axy - 8
	axz = m.G2
	HL = *(*int32)(unsafe.Add(a, uint32(axz)))
	axA = *(*int32)(unsafe.Add(a, uint32(HL)))
	axB = *(*int32)(unsafe.Add(a, uint32(HL)+4))
	kt = axA
	HM = axB
	goto zQ
zY:
	axQ = m.G2
	axR = *(*int32)(unsafe.Add(a, uint32(axQ)))
	*(*int32)(unsafe.Add(a, uint32(axR))) = 0
	axS = m.G2
	axT = m.G2
	axU = *(*int32)(unsafe.Add(a, uint32(axT)))
	*(*int32)(unsafe.Add(a, uint32(axS))) = axU + 4
	axV = m.G2
	HR = *(*int32)(unsafe.Add(a, uint32(axV)))
	*(*int32)(unsafe.Add(a, uint32(HR))) = kt
	*(*int32)(unsafe.Add(a, uint32(HR)+4)) = ku
	axW = m.G2
	axX = m.G2
	axY = *(*int32)(unsafe.Add(a, uint32(axX)))
	*(*int32)(unsafe.Add(a, uint32(axW))) = axY + 8
	HS = 0
	goto ba
zR:
	axD = m.G2
	axE = m.G2
	axF = *(*int32)(unsafe.Add(a, uint32(axE)))
	*(*int32)(unsafe.Add(a, uint32(axD))) = axF - 4
	axG = m.G2
	axH = *(*int32)(unsafe.Add(a, uint32(axG)))
	axI = *(*int32)(unsafe.Add(a, uint32(axH)))
	HN = axI
	goto zS
zT:
	axK = *(*int32)(unsafe.Add(a, _consts[28]))
	ku = axK
	goto zU
zV:
	tO = 1
	m.StepsLeft = b - 1
	axM = Fn3147(m, ku, tO, tO)
	a = m.M
	b = m.StepsLeft
	axN = m.G1
	if axN == tO {
		goto zY
	}
	ee = axM
	goto zW
zX:
	HP = *(*int32)(unsafe.Add(a, uint32(ee)))
	if HP&16384 != 0 {
		goto zZ
	}
	axP = *(*int32)(unsafe.Add(a, uint32(ee+16)))
	*(*int32)(unsafe.Add(a, uint32(axP))) = kt
	HQ = 1
z0:
	*(*int32)(unsafe.Add(a, uint32(ee+12))) = HQ
	HS = ee
	goto ba
zZ:
	*(*int32)(unsafe.Add(a, uint32(ee))) = HP&-16744449 | 32768
	HQ = kt
	goto z0
yV:
	HV = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	HW = 2
	kv = HW
	gc = HW
	ef = HV
	gd = base.B2i32(HV == 0)
	goto yW
yX:
	ax2 = m.G1
	if base.B2i32(ax2 == 0)|base.B2i32(bu == 6) != 0 {
		goto z1
	}
	Ia = kv
z2:
	kB = Ia
	goto yY
z1:
	kw = 0
	ax3 = m.G1
	if ax3 == 2 {
		goto z3
	}
	tP = ef
	HY = kw
	HZ = kw
	tQ = kw
z4:
	ayc = m.G1
	if ayc == 2 {
		goto z5
	}
	tR = kw
z6:
	ayj = m.G1
	if ayj == 0 {
		goto z7
	}
	tS = HY
	ky = HZ
z8:
	ayl = m.G1
	if ayl == 0 {
		goto z9
	}
	kz = tP
Aa:
	ayn = m.G1
	H1 = 0
	if base.B2i32(ayn == H1)|base.B2i32(tR == H1) != 0 {
		goto Ab
	}
Ac:
	ayp = m.G1
	if ayp == 0 {
		goto Ad
	}
	ge = kz
Ae:
	ayq = m.G1
	if ayq == 0 {
		goto Af
	}
	tT = ky
	tU = tQ
Ag:
	ayt = m.G1
	if base.B2i32(ayt == 0)|base.B2i32(tR == 1) != 0 {
		goto Ah
	}
	H4 = ge
Ai:
	ayw = m.G1
	if ayw == 0 {
		goto Aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ayG = m.G1
	if ayG == 1 {
		bA = aG
		bB = kv
		bC = gc
		bD = b8
		bE = c3
		bF = ed
		bG = gb
		bH = ef
		bI = bz
		bJ = gd
		bK = 6
		goto g
	}
	Ia = H9
	goto z2
z3:
	ax4 = m.G2
	ax5 = m.G2
	ax6 = *(*int32)(unsafe.Add(a, uint32(ax5)))
	*(*int32)(unsafe.Add(a, uint32(ax4))) = ax6 - 16
	ax7 = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(ax7)))
	ax8 = *(*int32)(unsafe.Add(a, uint32(kx)))
	ax9 = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	aya = *(*int32)(unsafe.Add(a, uint32(kx)+8))
	ayb = *(*int32)(unsafe.Add(a, uint32(kx)+12))
	tP = ax8
	HY = ayb
	HZ = ax9
	tQ = aya
	goto z4
bc:
	ayx = m.G2
	ayy = *(*int32)(unsafe.Add(a, uint32(ayx)))
	*(*int32)(unsafe.Add(a, uint32(ayy))) = H8
	ayz = m.G2
	ayA = m.G2
	ayB = *(*int32)(unsafe.Add(a, uint32(ayA)))
	*(*int32)(unsafe.Add(a, uint32(ayz))) = ayB + 4
	ayC = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(ayC)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = H5
	*(*int32)(unsafe.Add(a, uint32(kA)+4)) = H6
	*(*int32)(unsafe.Add(a, uint32(kA)+8)) = H7
	*(*int32)(unsafe.Add(a, uint32(kA)+12)) = tS
	ayD = m.G2
	ayE = m.G2
	ayF = *(*int32)(unsafe.Add(a, uint32(ayE)))
	*(*int32)(unsafe.Add(a, uint32(ayD))) = ayF + 16
	H9 = 0
	goto bb
z5:
	ayd = m.G2
	aye = m.G2
	ayf = *(*int32)(unsafe.Add(a, uint32(aye)))
	*(*int32)(unsafe.Add(a, uint32(ayd))) = ayf - 4
	ayg = m.G2
	ayh = *(*int32)(unsafe.Add(a, uint32(ayg)))
	ayi = *(*int32)(unsafe.Add(a, uint32(ayh)))
	tR = ayi
	goto z6
z7:
	H0 = *(*int32)(unsafe.Add(a, _consts[37]))
	ayk = *(*int32)(unsafe.Add(a, uint32(H0+12)))
	tS = H0
	ky = base.B2i32(ayk == 1)
	goto z8
z9:
	if ky != 0 {
		ge = tP
		goto Ae
	}
	aym = *(*int32)(unsafe.Add(a, _consts[30]))
	kz = aym
	goto Aa
Ab:
	H2 = 0
	m.StepsLeft = b - 1
	Fn3887(m, kz, 16844774, H2)
	a = m.M
	b = m.StepsLeft
	ayo = m.G1
	if ayo == 1 {
		H5 = kz
		H6 = ky
		H7 = tQ
		H8 = H2
		goto bc
	}
	goto Ac
Ad:
	base.Wasm_trap_unreachable()
	for {
	}
Af:
	ayr = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	ays = Fn9743(m, ge)
	a = m.M
	b = m.StepsLeft
	tT = ayr
	tU = ays
	goto Ag
Ah:
	m.StepsLeft = b - 1
	ayu = Fn7417(m, tT, ge, tU, tS)
	a = m.M
	b = m.StepsLeft
	H3 = 1
	ayv = m.G1
	if ayv == H3 {
		H5 = ge
		H6 = tT
		H7 = tU
		H8 = H3
		goto bc
	}
	H4 = ayu
	goto Ai
Aj:
	H9 = H4
	goto bb
yZ:
	kC = aG
	Ic = ef
	goto y0
y1:
	Id = ayH
	goto y2
y3:
	ayJ = m.G1
	if base.B2i32(ayJ == 0)|base.B2i32(bu == 7) != 0 {
		goto Ak
	}
	Iq = gc
Al:
	t1 = Iq
	goto y4
Ak:
	kD = 0
	ayK = m.G1
	if ayK == 2 {
		goto Am
	}
	tV = kC
	Ie = kD
	If = kD
	tW = kD
An:
	ayT = m.G1
	if ayT == 2 {
		goto Ao
	}
	tX = kD
Ap:
	ay0 = m.G1
	if ay0 == 0 {
		goto Aq
	}
	tY = Ie
	kF = If
Ar:
	ay2 = m.G1
	if ay2 == 0 {
		goto As
	}
	kG = tV
At:
	ay4 = m.G1
	Ih = 0
	if base.B2i32(ay4 == Ih)|base.B2i32(tX == Ih) != 0 {
		goto Au
	}
Av:
	ay6 = m.G1
	if ay6 == 0 {
		goto Aw
	}
	gf = kG
Ax:
	ay7 = m.G1
	if ay7 == 0 {
		goto Ay
	}
	tZ = kF
	t0 = tW
Az:
	aza = m.G1
	if base.B2i32(aza == 0)|base.B2i32(tX == 1) != 0 {
		goto AA
	}
	Ik = gf
AB:
	azd = m.G1
	if azd == 0 {
		goto AC
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	azn = m.G1
	if azn == 1 {
		bA = kC
		bB = kB
		bC = gc
		bD = b8
		bE = c3
		bF = ed
		bG = gb
		bH = ef
		bI = bz
		bJ = gd
		bK = 7
		goto g
	}
	Iq = Ip
	goto Al
Am:
	ayL = m.G2
	ayM = m.G2
	ayN = *(*int32)(unsafe.Add(a, uint32(ayM)))
	*(*int32)(unsafe.Add(a, uint32(ayL))) = ayN - 16
	ayO = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(ayO)))
	ayP = *(*int32)(unsafe.Add(a, uint32(kE)))
	ayQ = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	ayR = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	ayS = *(*int32)(unsafe.Add(a, uint32(kE)+12))
	tV = ayP
	Ie = ayS
	If = ayQ
	tW = ayR
	goto An
be:
	aze = m.G2
	azf = *(*int32)(unsafe.Add(a, uint32(aze)))
	*(*int32)(unsafe.Add(a, uint32(azf))) = Io
	azg = m.G2
	azh = m.G2
	azi = *(*int32)(unsafe.Add(a, uint32(azh)))
	*(*int32)(unsafe.Add(a, uint32(azg))) = azi + 4
	azj = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(azj)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = Il
	*(*int32)(unsafe.Add(a, uint32(kH)+4)) = Im
	*(*int32)(unsafe.Add(a, uint32(kH)+8)) = In
	*(*int32)(unsafe.Add(a, uint32(kH)+12)) = tY
	azk = m.G2
	azl = m.G2
	azm = *(*int32)(unsafe.Add(a, uint32(azl)))
	*(*int32)(unsafe.Add(a, uint32(azk))) = azm + 16
	Ip = 0
	goto bd
Ao:
	ayU = m.G2
	ayV = m.G2
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)))
	*(*int32)(unsafe.Add(a, uint32(ayU))) = ayW - 4
	ayX = m.G2
	ayY = *(*int32)(unsafe.Add(a, uint32(ayX)))
	ayZ = *(*int32)(unsafe.Add(a, uint32(ayY)))
	tX = ayZ
	goto Ap
Aq:
	Ig = *(*int32)(unsafe.Add(a, _consts[37]))
	ay1 = *(*int32)(unsafe.Add(a, uint32(Ig+12)))
	tY = Ig
	kF = base.B2i32(ay1 == 1)
	goto Ar
As:
	if kF != 0 {
		gf = tV
		goto Ax
	}
	ay3 = *(*int32)(unsafe.Add(a, _consts[30]))
	kG = ay3
	goto At
Au:
	Ii = 0
	m.StepsLeft = b - 1
	Fn3887(m, kG, 16844774, Ii)
	a = m.M
	b = m.StepsLeft
	ay5 = m.G1
	if ay5 == 1 {
		Il = kG
		Im = kF
		In = tW
		Io = Ii
		goto be
	}
	goto Av
Aw:
	base.Wasm_trap_unreachable()
	for {
	}
Ay:
	ay8 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	ay9 = Fn9743(m, gf)
	a = m.M
	b = m.StepsLeft
	tZ = ay8
	t0 = ay9
	goto Az
AA:
	m.StepsLeft = b - 1
	azb = Fn7417(m, tZ, gf, t0, tY)
	a = m.M
	b = m.StepsLeft
	Ij = 1
	azc = m.G1
	if azc == Ij {
		Il = gf
		Im = tZ
		In = t0
		Io = Ij
		goto be
	}
	Ik = azb
	goto AB
AC:
	Ip = Ik
	goto bd
y5:
	*(*int32)(unsafe.Add(a, uint32(bv+20))) = t1
	Ir = bv + 16
	*(*int32)(unsafe.Add(a, uint32(Ir))) = kB
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(bv))) = tG
	t2 = Ir
	goto y6
y7:
	m.StepsLeft = b - 1
	azq = Fn8516(m, bz, b8, 6, bv)
	a = m.M
	b = m.StepsLeft
	azr = m.G1
	if azr == 1 {
		bA = t2
		bB = kB
		bC = t1
		bD = b8
		bE = c3
		bF = ed
		bG = gb
		bH = ef
		bI = bz
		bJ = gd
		bK = 8
		goto g
	}
	Is = azq
	goto y8
za:
	m.G0 = bv + 32
	Iu = It
	goto a6
gW:
	m.StepsLeft = b - 1
	Fn208(m, bt)
	a = m.M
	b = m.StepsLeft
	azE = m.G1
	if azE == 1 {
		g = d9
		h = cP
		i = eg
		j = cQ
		k = cS
		l = cT
		n = cU
		o = cV
		p = cW
		q = cX
		r = bt
		s = cY
		t = cZ
		u = c0
		v = b3
		w = 78
		goto a
	}
	goto gX
gY:
	m.StepsLeft = b - 1
	azG = Fn207(m, bt)
	a = m.M
	b = m.StepsLeft
	azH = m.G1
	if azH == 1 {
		g = d9
		h = cP
		i = eg
		j = cQ
		k = cS
		l = cT
		n = cU
		o = cV
		p = cW
		q = cX
		r = bt
		s = cY
		t = cZ
		u = c0
		v = b3
		w = 79
		goto a
	}
	t3 = azG
	goto gZ
g0:
	azJ = m.G1
	if azJ == 2 {
		goto AD
	}
	t4 = eg
AE:
	azQ = m.G1
	azR = m.G1
	if azR == 2 {
		goto AF
	}
	Iv = 0
AG:
	if base.B2i32(azQ == 0)|base.B2i32(Iv == 0) != 0 {
		goto AH
	}
AI:
	azZ = m.G1
	if azZ == 0 {
		goto AJ
	}
AK:
	aAa = m.G1
	if aAa == 1 {
		g = t3
		h = cP
		i = eg
		j = cQ
		k = cS
		l = cT
		n = cU
		o = cV
		p = cW
		q = cX
		r = bt
		s = cY
		t = cZ
		u = c0
		v = b3
		w = 80
		goto a
	}
	goto g1
AD:
	azK = m.G2
	azL = m.G2
	azM = *(*int32)(unsafe.Add(a, uint32(azL)))
	*(*int32)(unsafe.Add(a, uint32(azK))) = azM - 4
	azN = m.G2
	azO = *(*int32)(unsafe.Add(a, uint32(azN)))
	azP = *(*int32)(unsafe.Add(a, uint32(azO)))
	t4 = azP
	goto AE
AL:
	az0 = m.G2
	az1 = *(*int32)(unsafe.Add(a, uint32(az0)))
	*(*int32)(unsafe.Add(a, uint32(az1))) = 0
	az2 = m.G2
	az3 = m.G2
	az4 = *(*int32)(unsafe.Add(a, uint32(az3)))
	Iw = 4
	*(*int32)(unsafe.Add(a, uint32(az2))) = az4 + Iw
	az5 = m.G2
	az6 = *(*int32)(unsafe.Add(a, uint32(az5)))
	*(*int32)(unsafe.Add(a, uint32(az6))) = t4
	az7 = m.G2
	az8 = m.G2
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)))
	*(*int32)(unsafe.Add(a, uint32(az7))) = az9 + Iw
	goto AK
AF:
	azS = m.G2
	azT = m.G2
	azU = *(*int32)(unsafe.Add(a, uint32(azT)))
	*(*int32)(unsafe.Add(a, uint32(azS))) = azU - 4
	azV = m.G2
	azW = *(*int32)(unsafe.Add(a, uint32(azV)))
	azX = *(*int32)(unsafe.Add(a, uint32(azW)))
	Iv = azX
	goto AG
AH:
	m.StepsLeft = b - 1
	Fn4028(m, t4, 6, 10)
	a = m.M
	b = m.StepsLeft
	azY = m.G1
	if azY == 1 {
		goto AL
	}
	goto AI
AJ:
	base.Wasm_trap_unreachable()
	for {
	}
g2:
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	ab = Ix
	goto g5
g6:
	aAe = m.G1
	if aAe == 2 {
		goto AM
	}
	Iy = 0
AN:
	aAl = m.G1
	if ab != 0 {
		goto AO
	}
	Iz = 1
AP:
	if Iz == 0 {
		goto AQ
	}
	aAq = m.G1
	IL = 0
	if base.B2i32(aAq == IL)|base.B2i32(Iy == IL) != 0 {
		goto AR
	}
AS:
	aAs = m.G1
	if aAs == 0 {
		goto AT
	}
bf:
	aAy = m.G1
	if aAy == 1 {
		g = ab
		h = kI
		i = eh
		j = kJ
		k = kL
		l = kM
		n = kN
		o = kO
		p = kP
		q = kQ
		r = kR
		s = kS
		t = kT
		u = kU
		v = kV
		w = 81
		goto a
	}
	goto g7
AU:
	aAt = m.G2
	aAu = *(*int32)(unsafe.Add(a, uint32(aAt)))
	*(*int32)(unsafe.Add(a, uint32(aAu))) = 0
	aAv = m.G2
	aAw = m.G2
	aAx = *(*int32)(unsafe.Add(a, uint32(aAw)))
	*(*int32)(unsafe.Add(a, uint32(aAv))) = aAx + 4
	goto bf
AM:
	aAf = m.G2
	aAg = m.G2
	aAh = *(*int32)(unsafe.Add(a, uint32(aAg)))
	*(*int32)(unsafe.Add(a, uint32(aAf))) = aAh - 4
	aAi = m.G2
	aAj = *(*int32)(unsafe.Add(a, uint32(aAi)))
	aAk = *(*int32)(unsafe.Add(a, uint32(aAj)))
	Iy = aAk
	goto AN
AO:
	Iz = aAl
	goto AP
AQ:
	aAm = *(*int32)(unsafe.Add(a, uint32(ab)))
	switch aAm - 3 {
	case 0:
		goto AV
	default:
	case 2:
		goto AW
	case 3:
		goto AX
	case 4:
		goto AY
	case 6:
		goto AZ
	}
j:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+48)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = c6
	*(*int64)(unsafe.Add(a, uint32(ab))) = c6
	goto bf
m:
	m.StepsLeft = b - 1
	Fn9752(m, kX)
	a = m.M
	b = m.StepsLeft
	goto j
n:
	IK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if IK == 0 {
		goto j
	}
	kX = IK
	goto m
AZ:
	IJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if IJ == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9752(m, IJ)
	a = m.M
	b = m.StepsLeft
	goto n
AY:
	II = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if II == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn9752(m, II)
	a = m.M
	b = m.StepsLeft
	goto n
AX:
	IF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if IF != 0 {
		goto A0
	}
A1:
	IG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if IG != 0 {
		goto A2
	}
A3:
	IH = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if IH != 0 {
		kX = IH
		goto m
	}
	goto j
AW:
	IE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if IE != 0 {
		kX = IE
		goto m
	}
	goto j
AV:
	IA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if IA != 0 {
		goto A4
	}
A5:
	t5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aAn = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if t5 != aAn {
		goto A6
	}
	t6 = t5
A7:
	if t6 != 0 {
		kX = t6
		goto m
	}
	goto j
A4:
	m.StepsLeft = b - 1
	Fn9752(m, IA)
	a = m.M
	b = m.StepsLeft
	goto A5
A6:
	kW = t5
A8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IB = *(*int32)(unsafe.Add(a, uint32(kW)))
	if IB != 0 {
		goto A9
	}
Ba:
	IC = *(*int32)(unsafe.Add(a, uint32(kW+4)))
	if IC != 0 {
		goto Bb
	}
Bc:
	ID = kW + 8
	aAo = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ID != aAo {
		kW = ID
		goto A8
	}
	aAp = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	t6 = aAp
	goto A7
A9:
	m.StepsLeft = b - 1
	Fn9752(m, IB)
	a = m.M
	b = m.StepsLeft
	goto Ba
Bb:
	m.StepsLeft = b - 1
	Fn9752(m, IC)
	a = m.M
	b = m.StepsLeft
	goto Bc
A0:
	m.StepsLeft = b - 1
	Fn9752(m, IF)
	a = m.M
	b = m.StepsLeft
	goto A1
A2:
	m.StepsLeft = b - 1
	Fn9752(m, IG)
	a = m.M
	b = m.StepsLeft
	goto A3
AR:
	m.StepsLeft = b - 1
	Fn9640(m, 16789706, 16906919, 989, 16867080)
	a = m.M
	b = m.StepsLeft
	aAr = m.G1
	if aAr == 1 {
		goto AU
	}
	goto AS
AT:
	base.Wasm_trap_unreachable()
	for {
	}
g8:
	aAA = *(*int32)(unsafe.Add(a, uint32(eh)+96))
	kY = aAA
	goto g9
ha:
	t7 = 0
	aAC = m.G1
	if aAC == 2 {
		goto Bd
	}
	gg = kY
	IN = t7
Be:
	aAJ = m.G1
	if aAJ == 2 {
		goto Bf
	}
	t8 = t7
Bg:
	aAQ = m.G1
	if aAQ == 0 {
		goto Bh
	}
	gh = IN
	IP = t7
Bi:
	aAS = m.G1
	if aAS == 0 {
		goto Bj
	}
Bk:
	aAT = m.G1
	IQ = 0
	if base.B2i32(aAT == IQ)|base.B2i32(t8 == IQ) != 0 {
		goto Bl
	}
Bm:
	aAV = m.G1
	if aAV == 0 {
		goto Bn
	}
Bo:
	aAW = m.G1
	if aAW == 0 {
		goto Bp
	}
	t9 = gh
Bq:
	aAY = m.G1
	if base.B2i32(aAY == 0)|base.B2i32(t8 == 1) != 0 {
		goto Br
	}
Bs:
	aA0 = m.G1
	if aA0 == 0 {
		goto Bt
	}
Bu:
	aBa = m.G1
	if aBa == 1 {
		g = kY
		h = kI
		i = eh
		j = kJ
		k = kL
		l = kM
		n = kN
		o = kO
		p = kP
		q = kQ
		r = kR
		s = kS
		t = kT
		u = kU
		v = kV
		w = 82
		goto a
	}
	goto hb
Bd:
	aAD = m.G2
	aAE = m.G2
	aAF = *(*int32)(unsafe.Add(a, uint32(aAE)))
	*(*int32)(unsafe.Add(a, uint32(aAD))) = aAF - 8
	aAG = m.G2
	IM = *(*int32)(unsafe.Add(a, uint32(aAG)))
	aAH = *(*int32)(unsafe.Add(a, uint32(IM)))
	aAI = *(*int32)(unsafe.Add(a, uint32(IM)+4))
	gg = aAH
	IN = aAI
	goto Be
bg:
	aA1 = m.G2
	aA2 = *(*int32)(unsafe.Add(a, uint32(aA1)))
	*(*int32)(unsafe.Add(a, uint32(aA2))) = IT
	aA3 = m.G2
	aA4 = m.G2
	aA5 = *(*int32)(unsafe.Add(a, uint32(aA4)))
	*(*int32)(unsafe.Add(a, uint32(aA3))) = aA5 + 4
	aA6 = m.G2
	IU = *(*int32)(unsafe.Add(a, uint32(aA6)))
	*(*int32)(unsafe.Add(a, uint32(IU))) = gg
	*(*int32)(unsafe.Add(a, uint32(IU)+4)) = IS
	aA7 = m.G2
	aA8 = m.G2
	aA9 = *(*int32)(unsafe.Add(a, uint32(aA8)))
	*(*int32)(unsafe.Add(a, uint32(aA7))) = aA9 + 8
	goto Bu
Bf:
	aAK = m.G2
	aAL = m.G2
	aAM = *(*int32)(unsafe.Add(a, uint32(aAL)))
	*(*int32)(unsafe.Add(a, uint32(aAK))) = aAM - 4
	aAN = m.G2
	aAO = *(*int32)(unsafe.Add(a, uint32(aAN)))
	aAP = *(*int32)(unsafe.Add(a, uint32(aAO)))
	t8 = aAP
	goto Bg
Bh:
	aAR = m.G0
	IO = aAR - 16
	m.G0 = IO
	gh = IO
	IP = base.B2i32(4294967287 < uint32(gg-9))
	goto Bi
Bj:
	if IP != 0 {
		goto Bo
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg
	goto Bk
Bl:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, gh)
	a = m.M
	b = m.StepsLeft
	aAU = m.G1
	if aAU == 1 {
		IS = gh
		IT = 0
		goto bg
	}
	goto Bm
Bn:
	base.Wasm_trap_unreachable()
	for {
	}
Bp:
	m.StepsLeft = b - 1
	aAX = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	t9 = aAX
	goto Bq
Br:
	m.StepsLeft = b - 1
	Fn4036(m, t9, gg)
	a = m.M
	b = m.StepsLeft
	IR = 1
	aAZ = m.G1
	if aAZ == IR {
		IS = t9
		IT = IR
		goto bg
	}
	goto Bs
Bt:
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	base.Wasm_trap_unreachable()
	for {
	}
he:
	ub = 0
	aBd = m.G1
	if aBd == 2 {
		goto Bv
	}
	gi = ua
	Jb = ub
Bw:
	aBk = m.G1
	if aBk == 2 {
		goto Bx
	}
	uc = ub
By:
	aBr = m.G1
	if aBr == 0 {
		goto Bz
	}
	gj = Jb
	Jd = ub
BA:
	aBt = m.G1
	if aBt == 0 {
		goto BB
	}
BC:
	aBu = m.G1
	Je = 0
	if base.B2i32(aBu == Je)|base.B2i32(uc == Je) != 0 {
		goto BD
	}
BE:
	aBw = m.G1
	if aBw == 0 {
		goto BF
	}
BG:
	aBx = m.G1
	if aBx == 0 {
		goto BH
	}
	ud = gj
BI:
	aBz = m.G1
	if base.B2i32(aBz == 0)|base.B2i32(uc == 1) != 0 {
		goto BJ
	}
BK:
	aBB = m.G1
	if aBB == 0 {
		goto BL
	}
BM:
	aBL = m.G1
	if aBL == 1 {
		g = IV
		h = ua
		i = IW
		j = IX
		k = IZ
		l = I0
		n = I1
		o = I2
		p = I3
		q = I4
		r = I5
		s = I6
		t = I7
		u = I8
		v = I9
		w = 83
		goto a
	}
	goto hf
Bv:
	aBe = m.G2
	aBf = m.G2
	aBg = *(*int32)(unsafe.Add(a, uint32(aBf)))
	*(*int32)(unsafe.Add(a, uint32(aBe))) = aBg - 8
	aBh = m.G2
	Ja = *(*int32)(unsafe.Add(a, uint32(aBh)))
	aBi = *(*int32)(unsafe.Add(a, uint32(Ja)))
	aBj = *(*int32)(unsafe.Add(a, uint32(Ja)+4))
	gi = aBi
	Jb = aBj
	goto Bw
bh:
	aBC = m.G2
	aBD = *(*int32)(unsafe.Add(a, uint32(aBC)))
	*(*int32)(unsafe.Add(a, uint32(aBD))) = Jh
	aBE = m.G2
	aBF = m.G2
	aBG = *(*int32)(unsafe.Add(a, uint32(aBF)))
	*(*int32)(unsafe.Add(a, uint32(aBE))) = aBG + 4
	aBH = m.G2
	Ji = *(*int32)(unsafe.Add(a, uint32(aBH)))
	*(*int32)(unsafe.Add(a, uint32(Ji))) = gi
	*(*int32)(unsafe.Add(a, uint32(Ji)+4)) = Jg
	aBI = m.G2
	aBJ = m.G2
	aBK = *(*int32)(unsafe.Add(a, uint32(aBJ)))
	*(*int32)(unsafe.Add(a, uint32(aBI))) = aBK + 8
	goto BM
Bx:
	aBl = m.G2
	aBm = m.G2
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)))
	*(*int32)(unsafe.Add(a, uint32(aBl))) = aBn - 4
	aBo = m.G2
	aBp = *(*int32)(unsafe.Add(a, uint32(aBo)))
	aBq = *(*int32)(unsafe.Add(a, uint32(aBp)))
	uc = aBq
	goto By
Bz:
	aBs = m.G0
	Jc = aBs - 16
	m.G0 = Jc
	gj = Jc
	Jd = base.B2i32(4294967287 < uint32(gi-9))
	goto BA
BB:
	if Jd != 0 {
		goto BG
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = gi
	goto BC
BD:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, gj)
	a = m.M
	b = m.StepsLeft
	aBv = m.G1
	if aBv == 1 {
		Jg = gj
		Jh = 0
		goto bh
	}
	goto BE
BF:
	base.Wasm_trap_unreachable()
	for {
	}
BH:
	m.StepsLeft = b - 1
	aBy = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	ud = aBy
	goto BI
BJ:
	m.StepsLeft = b - 1
	Fn4036(m, ud, gi)
	a = m.M
	b = m.StepsLeft
	Jf = 1
	aBA = m.G1
	if aBA == Jf {
		Jg = ud
		Jh = Jf
		goto bh
	}
	goto BK
BL:
	base.Wasm_trap_unreachable()
	for {
	}
hg:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, EO, EP, EQ, ER, ES, ak, ET, EU, EV, EW, EX, EY, EZ, E0, E1 int32
	var E2, E3, E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, ac, cV int32
	var cW, cG, bd, tw, at, jQ, au, fs, tx, ah, ty, eD, X, be, aj, bf int32
	var Y, Z, aa, bK, bL, Fg, Fh, Fi, Fj, Fk, Fl, Fm, k, Fn, Fo, ow int32
	var tz, Fp, jR, h, ay, Fq, jS, Fr, tA, Fs, Ft, b7, Fu, Fv, jT, Fw int32
	var jU, Fx, Fy, Fz, jV, ho, FA, tB, FB, tC, FC, hp, FD, ox, oy, oz int32
	var oA, FE, tD, oB, oC, FF, tE, tF, tG, eE, jW, FG, FH, jX, FI, FJ int32
	var jY, FK, FL, FM, oD, FN, FO, FP, FQ, FR, tH, tI, tJ, ft, FS, FT int32
	var jZ, FU, FV, FW, oE, FX, oF, fu, FY, FZ, F0, oG, F1, F2, F3, oH int32
	var F4, F5, F6, tK, tL, hq, ct, cu, cv, F7, eF, F8, tM, F9, Ga, Gb int32
	var hr, i, Gc, hs, Gd, Ge, Gf, j0, b8, Gg, tN, fv, eG, Gh, tO, Gi int32
	var Gj, Gk, Gl, Gm, Gn, j1, tP, j2, Go, tQ, tR, tS, oI, j3, Gp, Gq int32
	var oJ, oK, oL, tT, tU, Gr, Gs, Gt, Gu, Gv, Gw, cw, c, V, eH, ht int32
	var f, j, g, Gx, tV, Gy, Gz, GA, j4, GB, tW, j5, GC, GD, GE, GF int32
	var j6, GG, tX, tY, tZ, GH, t0, t1, t2, j7, GI, hu, t3, t4, t5, hv int32
	var j8, d, GJ, GK, j9, t6, GL, GM, GN, t7, GO, t8, oM, eI, bw, ka int32
	var aw, e, GP, t9, ua, ub, uc, kb, fw, eJ, GQ, GR, GS, GT, GU, kc int32
	var GV, GW, kd, GX, GY, GZ, oN, G3, G4, ud, G5, G6, ue, uf, ug, uh int32
	var ke, G7, G8, hw, G9, Ha, Hb, eK, hx, ui, Hc, uj, da, db, oO, uk int32
	var ul, um, oP, un, hy, uo, kf, up, oQ, uq, ur, oR, kg, us, ut, uu int32
	var uv, uw, ux, Hd, uy, dc, kh, cX, cx, He, Hf, Hg, ki, uz, oS, Hh int32
	var oT, uA, Hi, oU, dd, de, oV, uB, uC, uD, oW, uE, hz, uF, kj, uG int32
	var oX, uH, uI, oY, kk, uJ, uK, uL, uM, uN, uO, Hj, uP, df, oZ, o0 int32
	var hA, hB, Hk, fx, Hl, Hm, uQ, uR, Hn, kl, eL, eM, eN, Ho, Hp, Hq int32
	var Hr, Hs, km, Ht, Hu, kn, Hv, Hw, Hx, o1, Hy, Hz, uS, HA, HB, uT int32
	var uU, uV, uW, ko, HC, HD, hC, HE, HF, HG, o2, o3, uX, uY, HH, ck int32
	var uZ, o4, u0, u1, u2, u3, u4, u5, dg, o5, u6, u7, u8, o6, u9, hD int32
	var va, kp, vb, o7, vc, vd, o8, kq, ve, vf, vg, vh, vi, vj, HI, vk int32
	var dh, HJ, kr, hE, ks, vl, kt, o9, pa, pb, pc, pd, HK, vm, hF, pe int32
	var vn, d7, vo, eO, d8, di, eP, HL, vp, d9, ea, HM, vq, HN, ku, eQ int32
	var HO, HP, HQ, HR, HS, kv, HT, HU, kw, HV, HW, HX, pf, HY, HZ, vr int32
	var H0, H1, vs, vt, vu, vv, kx, H2, H3, hG, H4, H5, H6, pg, ph, H7 int32
	var ky, dj, dk, pi, vw, vx, vy, pj, vz, hH, vA, kz, vB, pk, vC, vD int32
	var pl, kA, vE, vF, vG, vH, vI, vJ, H8, vK, dl, kB, b9, vL, pm, vM int32
	var vN, vO, vP, vQ, vR, dm, pn, vS, vT, vU, po, vV, hI, vW, kC, vX int32
	var pp, vY, vZ, pq, kD, v0, v1, v2, v3, v4, v5, H9, v6, dn, Ia, hJ int32
	var kE, hK, pr, v7, v8, v9, wa, wb, wc, wd, we, hL, ps, wf, pt, hM int32
	var hN, eR, hO, hP, Ib, kF, Ic, kG, wg, wh, wi, wj, Id, fy, fz, hQ int32
	var hR, Ie, If, Ig, Ih, Ii, wk, wl, wm, kH, Ij, wn, wo, wp, wq, ae int32
	var ax, pu, hS, W, hT, hU, hV, pv, Ik, hW, Il, Im, kI, In, Io, Ip int32
	var Iq, wr, ws, wt, wu, bs, cY, eb, kJ, hX, wv, hY, ec, ed, cZ, ee int32
	var Ir, Is, ww, pw, It, Iu, Iv, al, Iw, Ix, wx, Iy, wy, Iz, IA, wz int32
	var px, hZ, ca, kK, IB, wA, wB, wC, IC, kL, fA, h0, ID, IE, IF, wD int32
	var py, eS, eT, wE, IG, wF, wG, wH, wI, wJ, kM, kN, ar, h1, IH, II int32
	var cy, pz, pA, pB, kO, kP, wK, do, pC, wL, wM, wN, pD, wO, h2, wP int32
	var kQ, wQ, pE, wR, wS, pF, kR, wT, wU, wV, wW, wX, IJ, wY, IK, eU int32
	var h3, h4, wZ, w0, w1, w2, w3, kS, eV, eW, eX, eY, IL, kT, IM, IN int32
	var w4, IO, IP, kU, IQ, IR, kV, IS, IT, IU, pG, IV, IW, w5, IX, IY int32
	var w6, w7, w8, w9, h5, IZ, I0, fB, I1, I2, I3, xa, xb, fC, cb, fD int32
	var bt, cH, fE, eZ, I4, kW, I5, pH, I6, I7, xc, I8, h6, h7, I9, Ja int32
	var Jb, xd, fF, Jc, xe, pI, kX, pJ, cl, Jd, cz, pK, pL, pM, xf, kY int32
	var dp, pN, xg, xh, xi, pO, xj, h8, xk, kZ, xl, pP, xm, xn, pQ, k0 int32
	var xo, xp, xq, xr, xs, xt, Je, xu, dq, Jf, h9, k1, k2, pR, fG, ef int32
	var cI, Jg, xv, Jh, ia, ib, Ji, Jj, Jk, e0, eg, Jl, Jm, Jn, ic, Jo int32
	var xw, Jp, Jq, Jr, k3, Js, xx, k4, Jt, xy, k5, Ju, Jv, Jw, k6, Jx int32
	var xz, pS, pT, pU, Jy, k7, pV, bg, Jz, id, fH, JA, JB, JC, ie, ig int32
	var pW, k8, JD, pX, pY, JE, JF, xA, xB, fI, pZ, k9, xC, JG, xD, xE int32
	var JH, JI, JJ, xF, la, xG, xH, p0, p1, xI, JK, p2, xJ, p3, eh, JL int32
	var JM, JN, JO, JP, JQ, JR, JS, xK, ih, p4, p5, xL, xM, xN, JT, xO int32
	var xP, xQ, xR, e1, p6, p7, fJ, c0, lb, JU, JV, fK, xS, xT, xU, xV int32
	var JW, JX, JY, JZ, xW, xX, xY, xZ, x0, x1, x2, x3, lc, fL, ii, ij int32
	var J0, J1, ld, J2, J3, le, J4, J5, J6, p8, J7, J8, J9, Ka, Kb, x4 int32
	var x5, x6, p9, Kc, Kd, lf, Ke, Kf, qa, qb, Kg, Kh, fM, e2, e3, e4 int32
	var e5, e6, e7, Ki, x7, x8, x9, ya, qc, qd, qe, qf, qg, qh, qi, qj int32
	var qk, Kj, Kk, lg, Kl, Km, Kn, ql, Ko, Kp, Kq, Kr, Ks, yb, yc, qm int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, Kt, Ku, lq, Kv, Kw, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, Kx, yd, ye, yf, iv, cJ, af int32
	var iw, ix, fN, iy, qn, ad, Ky, Kz, qo, KA, iz, yg, qp, yh, yi, cm int32
	var qq, qr, yj, iA, yk, dr, qs, yl, ym, yn, qt, yo, iB, yp, lr, yq int32
	var qu, yr, ys, qv, ls, yt, yu, yv, yw, yx, yy, KB, yz, ds, KC, lt int32
	var lu, lv, lw, KD, qw, yA, fO, fP, fQ, dt, fR, KE, qx, yB, KF, KG int32
	var qy, yC, KH, qz, yD, yE, yF, yG, yH, cc, qA, KI, KJ, KK, iC, iD int32
	var qB, lx, KL, qC, qD, KM, KN, yI, yJ, fS, qE, ly, yK, KO, yL, yM int32
	var KP, KQ, KR, yN, lz, yO, yP, qF, qG, yQ, KS, qH, yR, qI, ei, KT int32
	var KU, KV, KW, KX, KY, KZ, K0, yS, qJ, qK, qL, yT, yU, qM, yV, yW int32
	var c1, du, qN, yX, yY, yZ, qO, y0, iE, y1, lA, y2, qP, y3, y4, qQ int32
	var lB, y5, y6, y7, y8, y9, za, K1, zb, dv, zc, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, K2, zd, K3, f3, f4, K4, K5, K6, K7, K8, qR int32
	var qS, K9, lC, ze, La, Lb, Lc, qT, e8, ej, iF, zf, iG, iH, ag, zg int32
	var iI, iJ, iK, ao, Ld, zh, Le, lD, ai, Lf, zi, Lg, lE, Lh, qU, qV int32
	var lF, qW, bx, qX, qY, zj, iL, zk, dw, qZ, zl, zm, zn, q0, zo, iM int32
	var zp, lG, zq, q1, zr, zs, q2, lH, zt, zu, zv, zw, zx, zy, Li, zz int32
	var dx, Lj, lI, iN, e9, q3, zA, lJ, Lk, dy, iO, iP, f5, Ll, q4, lK int32
	var lL, lM, lN, lO, lP, lQ, zB, Lm, f6, f7, iQ, iR, iS, iT, iU, iV int32
	var iW, Ln, Lo, Lp, Lq, Lr, bu, cK, zC, az, q5, lR, bM, bl, bN, Ls int32
	var Lt, lS, Lu, zD, Lv, Lw, Lx, zE, zF, dz, dA, q6, zG, zH, zI, q7 int32
	var zJ, iX, zK, lT, zL, q8, zM, zN, q9, lU, zO, zP, zQ, zR, zS, zT int32
	var Ly, zU, dB, zV, dC, dD, ra, zW, zX, zY, rb, zZ, iY, z0, lV, z1 int32
	var rc, z2, z3, rd, lW, z4, z5, z6, z7, z8, z9, Lz, Aa, dE, Ab, dF int32
	var dG, re, Ac, Ad, Ae, rf, Af, iZ, Ag, lX, Ah, rg, Ai, Aj, rh, lY int32
	var Ak, Al, Am, An, Ao, Ap, LA, Aq, dH, ri, dI, dJ, rj, Ar, As, At int32
	var rk, Au, i0, Av, lZ, Aw, rl, Ax, Ay, rm, l5, Az, AA, AB, AC, AD int32
	var AE, LB, AF, dK, rn, i1, bh, dL, LC, LD, AG, LE, i2, l6, LF, LG int32
	var LH, AH, f8, LI, l7, LJ, LK, l8, LL, LM, AI, AJ, f9, fa, LN, LO int32
	var LP, LQ, LR, LS, ro, LT, LU, AK, l9, LV, LW, LX, LY, LZ, L0, L2 int32
	var rp, L6, L9, AL, rq, Ma, Mb, i3, Mc, AM, Md, AN, Me, Mf, ma, Mg int32
	var AO, rr, Mh, Mi, AP, Mj, mb, Mk, AQ, AR, Ml, mc, Mm, AS, md, Mn int32
	var AT, AU, Mo, Mp, Mq, Mr, Ms, Mt, rs, Mu, Mv, Mw, rt, Mx, cA, My int32
	var Mz, MA, MB, ga, MC, MD, ME, MF, MG, MH, cL, MI, MJ, MK, ML, MM int32
	var MN, MO, MP, MQ, MR, cB, me, c2, c3, AV, AW, ap, bO, i4, AX, MS int32
	var MT, MU, MV, MW, MX, MY, by, MZ, M0, AY, M1, ru, i5, M2, M3, bi int32
	var mf, M4, AZ, rv, M5, A0, M6, M7, cM, M8, M9, mg, Na, mh, Nb, Nc int32
	var Nd, mi, Ne, A1, Nf, A2, Ng, i6, Nh, Ni, rw, A3, Nj, A4, Nk, Nl int32
	var A5, A6, mj, Nm, Nn, mk, No, Np, ml, Nq, Nr, Ns, rx, Nt, Nu, A7 int32
	var Nv, Nw, A8, A9, Ba, Bb, ry, Nx, Ny, mm, Nz, NA, NB, Bc, Bd, Be int32
	var Bf, rz, NC, ND, bz, cN, NE, NF, NG, mn, NH, NI, ek, NJ, Bg, NK int32
	var NL, dM, NM, mo, NN, mp, NO, NP, NQ, NR, mq, NS, rA, NT, NU, NV int32
	var NW, NX, Bh, NY, NZ, cn, mr, N0, N1, N2, N3, N4, N5, N6, Bi, N7 int32
	var N8, ms, Bj, N9, Oa, Bk, mt, Ob, Bl, Oc, rB, rC, rD, Od, Bm, Oe int32
	var Of, Bn, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Bo, Oo, Op, Oq, rE, Or int32
	var Bp, rF, dN, dO, Os, Ot, dP, Ou, Ov, Ow, Bq, Ox, Oy, mu, Oz, OA int32
	var OB, Br, OC, OD, mv, OE, OF, OG, Bs, OH, Bt, mw, bA, OI, OJ, i7 int32
	var dQ, OK, Bu, OL, OM, ON, i8, OO, OP, OQ, gb, OR, rG, OS, OT, OU int32
	var OV, rH, OW, OX, OY, OZ, O0, Bv, O1, O2, co, mx, O3, O4, O5, O6 int32
	var O7, O8, O9, Bw, Pa, Pb, my, Bx, Pc, Pd, By, mz, Pe, Bz, Pf, rI int32
	var rJ, rK, Pg, BA, Ph, Pi, BB, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, BC int32
	var Pr, Ps, Pt, rL, Pu, BD, rM, mA, rN, Pv, Pw, rO, Px, Py, Pz, PA int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, PB, PC, PD, PE, PF, PG int32
	var cO, PH, PI, PJ, PK, PL, PM, mB, PN, PO, mC, PP, PQ, PR, rP, PS int32
	var PT, PU, PV, PW, BE, BF, BG, rQ, PX, PY, mD, PZ, P0, mE, mF, mG int32
	var P1, i9, BH, P2, P3, P4, rR, BI, BJ, BK, P5, mH, BL, P6, P7, P8 int32
	var rS, ja, BM, P9, Qa, Qb, rT, BN, BO, BP, BQ, fb, fc, Qc, BR, mI int32
	var BS, Qd, Qe, Qf, rU, rV, mJ, BT, Qg, Qh, Qi, rW, rX, rY, Qj, rZ int32
	var jb, BU, BV, BW, BX, BY, Qk, mK, gc, gd, Ql, Qm, Qn, Qo, mL, Qp int32
	var Qq, mM, Qr, Qs, Qt, r0, Qu, Qv, BZ, Qw, Qx, B0, B1, B2, B3, mN int32
	var Qy, Qz, jc, QA, QB, QC, aq, bm, mO, r1, r2, ge, mP, bZ, b0, cd int32
	var QD, r3, B4, B5, B6, B7, jd, B8, je, gf, B9, QE, Ca, r4, cC, QF int32
	var QG, QH, bj, QI, QJ, Cb, QK, Cc, QL, QM, Cd, r5, mQ, mR, cp, QN int32
	var QO, Ce, QP, gg, mS, QQ, QR, QS, QT, mT, QU, QV, mU, QW, QX, QY int32
	var r6, QZ, Q0, Cf, Q1, Q2, Cg, Ch, Ci, mV, Cj, Q3, Q4, jf, Q5, Q6 int32
	var Q7, mW, Ck, Q8, Q9, mX, Ra, Rb, mY, Rc, Rd, Re, r7, Rf, Rg, Cl int32
	var Rh, Ri, Cm, Cn, Co, mZ, Cp, Rj, Rk, m0, Rl, Rm, Rn, Cq, Cr, Cs int32
	var Ct, m1, m2, m3, dR, cP, Ro, Cu, Cv, Cw, Cx, r8, dS, dT, Rp, m4 int32
	var Rq, Rr, Rs, Rt, Ru, jg, Rv, Rw, Rx, Ry, gh, Cy, r9, Cz, Rz, RA int32
	var RB, RC, RD, RE, RF, jh, RG, CA, CB, sa, gi, RH, CC, RI, RJ, cD int32
	var RK, CD, RL, CE, RM, RN, CF, sb, CG, CH, m5, sc, RO, CI, RP, RQ int32
	var RR, CJ, m6, m7, RS, RT, m8, RU, RV, RW, sd, RX, RY, RZ, R0, R1 int32
	var CK, CL, CM, R2, R3, se, R4, R5, sf, R6, m9, na, nb, nc, R7, R8 int32
	var R9, Sa, Sb, Sc, ji, Sd, Se, Sf, CN, Sg, b1, Sh, nd, Si, el, CO int32
	var CP, Sj, jj, CQ, CR, ne, cq, sg, sh, CS, jk, CT, dU, si, CU, CV int32
	var CW, sj, CX, jl, CY, nf, CZ, sk, C0, C1, sl, ng, C2, C3, C4, C5 int32
	var C6, C7, Sk, C8, dV, Sl, nh, ni, nj, sm, Sm, sn, so, nk, em, dW int32
	var en, eo, ep, dX, Sn, So, C9, Sp, jm, jn, Sq, Sr, Ss, dY, Da, St int32
	var nl, Su, Db, Sv, Sw, nm, fd, Sx, Sy, Sz, SA, nn, SB, SC, no, SD int32
	var SE, np, SF, SG, nq, SH, SI, gj, gk, gl, gm, gn, gp, gq, gr, gs int32
	var SJ, SK, cr, cQ, dZ, bk, bv, c4, b2, bn, a3, a4, a5, a6, a7, a8 int32
	var a9, SL, SM, nr, SN, Dc, eq, c5, SO, Dd, SP, ns, fe, SQ, SR, SS int32
	var ST, SU, nt, SV, SW, nu, SX, SY, SZ, sp, S0, S1, De, S2, S3, Df int32
	var Dg, Dh, Di, nv, S4, S5, jo, S6, S7, S8, d0, gt, S9, nw, sq, Dj int32
	var Dk, Ta, d1, sr, nx, ss, Tb, Dl, st, su, sv, Tc, ny, jp, jq, ce int32
	var sw, sx, Dm, jr, Dn, d2, sy, Do, Dp, Dq, sz, Dr, js, Ds, nz, Dt int32
	var sA, Du, Dv, sB, nA, Dw, Dx, Dy, Dz, DA, DB, Td, DC, d3, Te, nB int32
	var gu, gv, jt, b3, ff, Tf, Tg, Th, ju, jv, sC, nC, Ti, sD, sE, Tj int32
	var Tk, DD, DE, gw, sF, nD, DF, Tl, DG, DH, Tm, Tn, To, DI, nE, DJ int32
	var DK, sG, sH, DL, Tp, sI, DM, sJ, er, Tq, Tr, Ts, Tt, Tu, Tv, Tw int32
	var Tx, DN, sK, DO, DP, sL, DQ, sM, sN, DR, DS, Ty, nF, nG, sO, sP int32
	var sQ, sR, sS, sT, Tz, TA, DT, gx, gy, gz, gA, gB, gC, es, TB, DU int32
	var TC, sU, nH, TD, TE, sV, sW, sX, sY, sZ, s0, s1, s2, TF, DV, nI int32
	var nJ, nK, nL, nM, nN, nO, jw, TG, TH, TI, DW, jx, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, TJ, TK, TL, nP, TM, TN, nQ, TO, TP, TQ, s3, TR int32
	var TS, DX, TT, TU, DY, DZ, D0, D1, nR, TV, TW, jy, TX, TY, TZ, nS int32
	var D2, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, et, gX, gY int32
	var T1, D3, T2, nT, fg, T3, T4, T5, T6, nU, T7, T8, nV, T9, Ua, Ub int32
	var s4, Uc, Ud, Ue, Uf, Ug, D4, D5, D6, Uh, Ui, jz, Uj, Uk, Ul, Um int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, Un, Uo, s5, Up, Uq, Ur, Us, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, Ut, Uu, Uv, Uw, Ux, Uy, am, Uz, UA, UB int32
	var gZ, UC, UD, UE, UF, UG, UH, UI, av, s6, cR, ab, R, S, T, D7 int64
	var cS, d4, D8, jA, g0, eu, D9, cf, s7, fh, jB, nW, nX, jC, nY, nZ int64
	var Ea, Eb, fi, fj, n0, U, jD, n1, fk, fl, b4, Ec, Ed, s8, s9, Ee int64
	var fm, n2, Ef, g1, jE, jF, Eg, c6, Eh, ta, tb, Ei, g2, ba, Ej, Ek int64
	var jG, jH, ev, d5, El, Em, bB, c7, jI, tc, n3, c8, td, En, n4, Eo int64
	var g3, fn, fo, te, tf, n5, n6, jJ, jK, jL, cs, bC, bD, cg, tg, Ep int64
	var Eq, UJ, g4, UK, Er, bE, Es, g5, fp, UL, n7, th, n8, n9, oa, ob int64
	var oc, od, oe, of, og, oh, oi, ch, ci, cj, aV, as, ew, UM, jM, UN int64
	var ti, Et, g6, oj, fq, tj, ok, ex, UO, Eu, b5, jN, Ev, Ew, tk, Ex int64
	var g7, ol, om, on, oo, bo, bp, bq, Ey, Ez, EA, EB, EC, br, b6, op int64
	var ED, tl, cE, cF, EE, EF, EG, EH, jO, jP, c9, EI, g8, cT, UP, oq int64
	var EJ, tm, EK, cU, ey, g9, ha, bF, bG, bH, bI, bJ, bb, bc, tn, ez int64
	var eA, eB, eC, EL, fr, EM, d6, to, EN, tp, hb, tq, tr, ts, tt, tu int64
	var tv, or, os, ot, ou, UQ, ov, hc, hd, he, hf, hg, hh, hi, hj, hk int64
	var hl, hm, hn, aW, aX, aY, aZ, a0, a1, a2, J, K, L, N, O, P int64
	var Q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FO, FQ, G4, G5, Hz, HA, HZ, H0, IW, IX, J8, Ka, Kp, Kr, Nu, Nv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Py, PT, PV, Qv, Qw, Q0, Q1, Rg, Rh, RY, R0, S1, S2, TS, TT, Ud
	_ = Uf
	an = 0
	gZ = 0
	EO = m.G1
	if EO == 2 {
		goto ay
	}
	ac = l0
	cV = l1
	cW = l2
	cG = l3
	av = l4
	bd = an
	tw = an
	at = an
	jQ = an
	au = an
	fs = an
	tx = an
	ah = an
	ty = an
	eD = an
	X = an
	be = an
	aj = an
	bf = an
	Y = an
	Z = an
	aa = an
	bK = an
	bL = an
	s6 = gZ
	cR = gZ
	ab = gZ
	R = gZ
	S = gZ
	T = gZ
az:
	Fg = m.G1
	if Fg == 2 {
		goto aA
	}
	k = an
aB:
	Fn = m.G1
	if Fn == 0 {
		goto aC
	}
	jR = tw
	h = tx
	ay = ty
aD:
	Fq = m.G1
	if Fq == 0 {
		goto aE
	}
	jS = jR
	cS = s6
aF:
	Fr = m.G1
	tA = 0
	if base.B2i32(Fr == tA)|base.B2i32(k == tA) != 0 {
		goto aG
	}
	b7 = jQ
aH:
	Fu = m.G1
	if Fu == 0 {
		goto aI
	}
	jT = jS
aJ:
	Fw = m.G1
	if Fw == 0 {
		goto aK
	}
	jU = jT
aL:
	Fx = m.G1
	if Fx == 0 {
		goto aM
	}
	jV = jU
	ho = fs
aN:
	FA = m.G1
	if base.B2i32(FA == 0)|base.B2i32(k == 1) != 0 {
		goto aO
	}
	hp = eD
aP:
	FD = m.G1
	if FD == 0 {
		goto aQ
	}
	oy = jV
	oz = ho
	oA = hp
aR:
	FE = m.G1
	if FE == 0 {
		goto aS
	}
	tD = oy
	oB = oz
	oC = oA
aT:
	FF = m.G1
	if FF == 0 {
		goto aU
	}
	tF = tD
aV:
	tG = tF
	eE = oB
	jW = oC
aW:
	FG = m.G1
	if FG == 0 {
		goto aX
	}
	jX = tG
aY:
	FI = m.G1
	if FI == 0 {
		goto aZ
	}
	jY = jX
a0:
	FK = m.G1
	if base.B2i32(FK == 0)|base.B2i32(k == 2) != 0 {
		goto a1
	}
	oD = jW
a2:
	FN = m.G1
	if FN == 0 {
		goto a3
	}
	tI = jY
a4:
	tJ = tI
	ft = oD
a5:
	FS = m.G1
	if FS == 0 {
		goto a6
	}
	jZ = tJ
a7:
	FU = m.G1
	if base.B2i32(FU == 0)|base.B2i32(k == 3) != 0 {
		goto a8
	}
a9:
	FW = m.G1
	if FW == 0 {
		goto ba
	}
	oF = jZ
	fu = b7
bb:
	FY = m.G1
	if base.B2i32(FY == 0)|base.B2i32(k == 4) != 0 {
		goto bc
	}
	oG = oF
bd:
	F1 = m.G1
	if base.B2i32(F1 == 0)|base.B2i32(k == 5) != 0 {
		goto be
	}
	oH = fu
bf:
	F4 = m.G1
	if F4 == 0 {
		goto bg
	}
	tL = oG
bh:
	hq = tL
	ct = oH
	cu = eE
	cv = ft
	d4 = cS
w:
	F7 = m.G1
	if F7 != 0 {
		goto bi
	}
	eF = h + 276
bj:
	F8 = m.G1
	if base.B2i32(F8 == 0)|base.B2i32(k == 6) != 0 {
		goto bk
	}
bl:
	Ga = m.G1
	if Ga == 0 {
		goto bm
	}
	hr = cV
	i = cW
bn:
	Gc = m.G1
	if Gc == 0 {
		goto bo
	}
	j0 = hr
	b8 = cG
	jA = cR
bp:
	Gg = m.G1
	if j0 != 0 {
		goto bq
	}
	tN = 1
br:
	if tN == 0 {
		oI = j0
		j3 = eF
		cf = d4
		goto Q
	}
	fv = j0
	eG = eF
	g0 = d4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gh = m.G1
	if base.B2i32(Gh == 0)|base.B2i32(k == 7) != 0 {
		goto bs
	}
bt:
	Gj = m.G1
	if Gj == 0 {
		goto bu
	}
	tR = fv
	tS = eG
	D9 = g0
bv:
	oI = tR
	j3 = tS
	cf = D9
Q:
	Gp = m.G1
	if Gp == 0 {
		goto bw
	}
	cw = oI
	c = b8
	V = j3
	eH = ct
	ht = cu
	f = cv
	j = bK
	g = bL
	fh = jA
bx:
	Gx = m.G1
	if ht != 0 {
		goto by
	}
	tV = 1
bz:
	if tV != 0 {
		goto bA
	}
	j5 = ht
bB:
	GC = m.G1
	if GC != 0 {
		goto bC
	}
	jB = base.I64_extend_i32_s(cw) + 16
bD:
	GD = m.G1
	if base.B2i32(GD == 0)|base.B2i32(k == 9) != 0 {
		goto bE
	}
	j6 = ay
bF:
	GG = m.G1
	if j6 != 0 {
		goto bG
	}
	tX = 1
bH:
	if tX == 0 {
		nX = jB
		t2 = j5
		j7 = j6
		goto bI
	}
	nW = jB
	tY = j5
	tZ = j6
bJ:
	GH = m.G1
	if GH == 0 {
		goto bK
	}
	nX = nW
	t2 = tY
	j7 = tZ
bI:
	GI = m.G1
	if GI == 0 {
		goto bL
	}
	t4 = bd
	t5 = t2
bM:
	jC = nX
	hv = t4
	j8 = t5
	d = j7
S:
	GJ = m.G1
	if GJ == 0 {
		goto bN
	}
	eI = hv
	bw = eH
	ka = j8
	aw = be
	e = bf
bO:
	GP = m.G1
	if GP == 0 {
		goto bP
	}
	kb = ac
	fw = cw
	fi = jC
	eJ = ka
	fj = fh
bQ:
	GQ = m.G1
	if base.B2i32(GQ == 0)|base.B2i32(k == 10) != 0 {
		goto bR
	}
bS:
	GS = m.G1
	if GS == 0 {
		goto bT
	}
	kc = kb
bU:
	GV = m.G1
	if GV == 0 {
		goto bV
	}
	kd = kc
bW:
	GX = m.G1
	if base.B2i32(GX == 0)|base.B2i32(k == 11) != 0 {
		goto bX
	}
	oN = kd
bY:
	G3 = m.G1
	if G3 == 0 {
		goto bZ
	}
	uf = oN
	ug = fw
b0:
	uh = uf
	ke = ug
b1:
	G7 = m.G1
	if G7 == 0 {
		goto b2
	}
	hw = uh
b3:
	G9 = m.G1
	if base.B2i32(G9 == 0)|base.B2i32(k == 12) != 0 {
		goto b4
	}
b5:
	Hb = m.G1
	if Hb == 0 {
		aA = hw
		aB = ke
		aC = c
		aW = fi
		aD = eI
		aE = V
		aF = at
		aG = bw
		aH = au
		aI = eJ
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fj
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	eK = hw
	hx = ke
	n0 = fi
	ui = eJ
	U = fj
b6:
	Hc = m.G1
	if Hc == 0 {
		goto b7
	}
	kh = eI
	cX = au
	cx = ui
b8:
	He = m.G1
	if He == 0 {
		goto b9
	}
	kl = eK
	eL = hx
	fk = n0
	eM = kh
	eN = at
	fl = cf
ca:
	Ho = m.G1
	if base.B2i32(Ho == 0)|base.B2i32(k == 13) != 0 {
		goto cb
	}
cc:
	Hq = m.G1
	if Hq == 0 {
		goto cd
	}
	km = kl
ce:
	Ht = m.G1
	if Ht == 0 {
		goto cf
	}
	kn = km
cg:
	Hv = m.G1
	if base.B2i32(Hv == 0)|base.B2i32(k == 14) != 0 {
		goto ch
	}
	o1 = kn
ci:
	Hy = m.G1
	if Hy == 0 {
		goto cj
	}
	uU = o1
	uV = eL
ck:
	uW = uU
	ko = uV
cl:
	HC = m.G1
	if HC == 0 {
		goto cm
	}
	hC = uW
cn:
	HE = m.G1
	if base.B2i32(HE == 0)|base.B2i32(k == 15) != 0 {
		goto co
	}
cp:
	HG = m.G1
	if HG == 0 {
		aA = hC
		aB = ko
		aC = c
		aW = fk
		aD = eM
		aE = V
		aF = eN
		aG = bw
		aH = cX
		aI = cx
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fl
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	o2 = hC
	o3 = ko
	b4 = fk
	uX = eM
	uY = eN
	Ec = fl
cq:
	HH = m.G1
	if HH == 0 {
		goto cr
	}
	kt = uX
	o9 = uY
	pa = cX
	pb = cx
	pc = ah
	pd = aj
	s8 = Ec
cs:
	HK = m.G1
	if kt != 0 {
		goto ct
	}
	vm = 1
cu:
	if vm != 0 {
		goto cv
	}
	hL = o2
	ps = o3
	wf = kt
	pt = o9
	hM = bw
	hN = pa
	eR = pb
	hO = pc
	hP = pd
	g1 = s8
cw:
	Ib = m.G1
	if Ib != 0 {
		goto cx
	}
	kF = base.B2i32(b4 != g1)
cy:
	Ic = m.G1
	if Ic == 0 {
		goto cz
	}
	fy = hL
	fz = ps
	hQ = kF
	hR = pt
cA:
	Ie = m.G1
	if base.B2i32(Ie == 0)|base.B2i32(k == 19) != 0 {
		goto cB
	}
cC:
	Ig = m.G1
	if base.B2i32(Ig == 0)|base.B2i32(k == 20) != 0 {
		goto cD
	}
cE:
	Ii = m.G1
	if Ii == 0 {
		aA = fy
		aB = fz
		aC = c
		aW = b4
		aD = hQ
		aE = V
		aF = hR
		aG = hM
		aH = hN
		aI = eR
		aJ = hO
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = hP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = g1
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	wk = fy
	wl = fz
	wm = hQ
	kH = hR
cF:
	Ij = m.G1
	if Ij == 0 {
		goto cG
	}
	wp = wm
	wq = eR
cH:
	ae = wk
	ax = wl
	jE = b4
	pu = wp
	hS = kH
	W = hM
	hT = hN
	hU = wq
	hV = hO
	pv = hP
	jF = g1
T:
	Ik = m.G1
	if Ik != 0 {
		goto cI
	}
	hW = base.B2i32(f <= hU)
cJ:
	Il = m.G1
	if Il == 0 {
		goto cK
	}
	kI = hU
cL:
	In = m.G1
	if In == 0 {
		goto cM
	}
	Eg = jE
	wt = hW
	wu = kI
	bs = X
	cY = pv
cN:
	c6 = Eg
	eb = wt
	kJ = hS
	hX = hT
	wv = wu
	hY = hV
	ec = aw
	ed = Y
	cZ = Z
	ee = aa
	Eh = jF
	ta = ab
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ir = m.G1
	if Ir == 0 {
		goto cP
	}
	pw = wv
	g2 = Eh
	ba = ta
cQ:
	It = m.G1
	if base.B2i32(It == 0)|base.B2i32(k == 21) != 0 {
		goto cR
	}
	al = pw
cS:
	Iw = m.G1
	if Iw == 0 {
		goto cT
	}
	hZ = kJ
	ca = hX
	kK = hY
cU:
	IB = m.G1
	if IB == 0 {
		goto cV
	}
	jG = c6
	kL = eb
	fA = hZ
	h0 = kK
	jH = g2
cW:
	ID = m.G1
	if base.B2i32(ID == 0)|base.B2i32(k == 22) != 0 {
		goto cX
	}
cY:
	IF = m.G1
	if IF == 0 {
		goto cZ
	}
	ev = jG
	eS = kL
	eT = fA
	wE = h0
	d5 = jH
c0:
	IG = m.G1
	if IG == 0 {
		goto c1
	}
	kM = wE
	kN = ec
	ar = ed
	h1 = ee
c2:
	IH = m.G1
	if IH == 0 {
		goto c3
	}
	kS = eT
	eV = kM
	eW = kN
	eX = cZ
	eY = h1
c4:
	IL = m.G1
	if IL == 0 {
		goto c5
	}
	kT = kS
c6:
	IM = m.G1
	if base.B2i32(IM == 0)|base.B2i32(k == 23) != 0 {
		goto c7
	}
c8:
	w4 = kT
c9:
	IO = m.G1
	if IO == 0 {
		goto da
	}
	kU = w4
db:
	IQ = m.G1
	if IQ == 0 {
		goto dc
	}
	kV = kU
dd:
	IS = m.G1
	if base.B2i32(IS == 0)|base.B2i32(k == 24) != 0 {
		goto de
	}
	pG = kV
df:
	IV = m.G1
	if IV == 0 {
		goto dg
	}
	w7 = pG
	w8 = ca
dh:
	w9 = w7
	h5 = w8
di:
	IZ = m.G1
	if IZ == 0 {
		goto dj
	}
	fB = w9
dk:
	I1 = m.G1
	if base.B2i32(I1 == 0)|base.B2i32(k == 25) != 0 {
		goto dl
	}
dm:
	I3 = m.G1
	if I3 == 0 {
		goto dn
	}
	fC = fB
	cb = h5
	fD = eV
	bt = eW
	cH = cY
	fE = eX
	eZ = eY
U:
	I4 = m.G1
	if I4 != 0 {
		goto do
	}
	kW = base.B2i32(bs == 1)
dp:
	I5 = m.G1
	if I5 == 0 {
		goto dq
	}
	bB = ev
	pH = kW
	c7 = d5
dr:
	I6 = m.G1
	if I6 == 0 {
		goto ds
	}
	h6 = pH
	h7 = fC
dt:
	I9 = m.G1
	if base.B2i32(I9 == 0)|base.B2i32(k == 26) != 0 {
		goto du
	}
dv:
	Jb = m.G1
	if Jb == 0 {
		fn = bB
		fM = h6
		e2 = h7
		e3 = cb
		e4 = fD
		e5 = bs
		e6 = fE
		e7 = eZ
		fo = c7
		goto u
	}
	xd = h6
	fF = h7
dw:
	Jc = m.G1
	if Jc == 0 {
		goto dx
	}
	pI = xd
	kX = fD
	pJ = bs
	cl = fE
dy:
	Jd = m.G1
	if Jd == 0 {
		goto dz
	}
	pR = pI
	fG = kX
	ef = pJ
	cI = eZ
dA:
	Jg = m.G1
	if Jg == 0 {
		goto dB
	}
	ia = pR
	ib = fF
dC:
	Ji = m.G1
	if base.B2i32(Ji == 0)|base.B2i32(k == 27) != 0 {
		goto dD
	}
dE:
	Jk = m.G1
	if Jk == 0 {
		fn = bB
		fM = ia
		e2 = ib
		e3 = cb
		e4 = fG
		e5 = ef
		e6 = cl
		e7 = cI
		fo = c7
		goto u
	}
	e0 = ia
	eg = ib
dF:
	Jl = m.G1
	if Jl == 0 {
		goto dG
	}
	ic = fG
dH:
	Jo = m.G1
	if ic != 0 {
		goto dI
	}
	xw = 1
dJ:
	if xw != 0 {
		goto dK
	}
	k4 = ic
dL:
	Jt = m.G1
	if Jt == 0 {
		goto dM
	}
	k5 = cb
	jI = c7
dN:
	Ju = m.G1
	if base.B2i32(Ju == 0)|base.B2i32(k == 29) != 0 {
		goto dO
	}
	k6 = ef
dP:
	Jx = m.G1
	if k6 != 0 {
		goto dQ
	}
	xz = 1
dR:
	if xz == 0 {
		k7 = k5
		pV = k4
		bg = k6
		n3 = jI
		goto dS
	}
	pS = k5
	pT = k4
	pU = k6
	tc = jI
dT:
	Jy = m.G1
	if Jy == 0 {
		goto dU
	}
	k7 = pS
	pV = pT
	bg = pU
	n3 = tc
dS:
	Jz = m.G1
	if Jz == 0 {
		goto dV
	}
	xO = e0
	xP = eg
	xQ = k7
	xR = cI
	Eo = n3
dW:
	e1 = xO
	p6 = xP
	p7 = xQ
	fJ = pV
	c0 = bg
	lb = xR
	g3 = Eo
V:
	JU = m.G1
	if JU == 0 {
		goto dX
	}
	lc = e1
	fL = p6
	ii = p7
	ij = lb
dY:
	J0 = m.G1
	if J0 == 0 {
		goto dZ
	}
	ld = lc
d0:
	J2 = m.G1
	if J2 == 0 {
		goto d1
	}
	le = ld
d2:
	J4 = m.G1
	if base.B2i32(J4 == 0)|base.B2i32(k == 30) != 0 {
		goto d3
	}
	p8 = ii
d4:
	J7 = m.G1
	if J7 == 0 {
		goto d5
	}
	x5 = le
d6:
	x6 = x5
	p9 = p8
d7:
	Kc = m.G1
	if Kc == 0 {
		goto d8
	}
	lf = x6
d9:
	Ke = m.G1
	if base.B2i32(Ke == 0)|base.B2i32(k == 31) != 0 {
		goto ea
	}
eb:
	qa = lf
	qb = p9
ec:
	Kg = m.G1
	if base.B2i32(Kg == 0)|base.B2i32(k == 32) != 0 {
		goto ed
	}
ee:
	fn = bB
	fM = qa
	e2 = fL
	e3 = qb
	e4 = fJ
	e5 = c0
	e6 = cl
	e7 = ij
	fo = g3
u:
	Ki = m.G1
	if Ki == 0 {
		goto ef
	}
	x9 = fM
eg:
	te = fn
	ya = x9
	qc = e2
	qd = e3
	qe = e4
	qf = e5
	qg = bt
	qh = cH
	qi = ar
	qj = e6
	qk = e7
	tf = fo
eh:
	Kj = m.G1
	if Kj == 0 {
		goto ei
	}
	lg = ya
ej:
	Kl = m.G1
	if base.B2i32(Kl == 0)|base.B2i32(k == 33) != 0 {
		goto ek
	}
	ql = qc
el:
	Ko = m.G1
	if Ko == 0 {
		goto em
	}
	yc = lg
en:
	n5 = te
	qm = yc
	lh = ql
	li = qd
	lj = qe
	lk = qf
	ll = qg
	lm = qh
	ln = qi
	lo = qj
	lp = qk
	n6 = tf
W:
	Kt = m.G1
	if Kt == 0 {
		goto eo
	}
	lq = qm
ep:
	Kv = m.G1
	if base.B2i32(Kv == 0)|base.B2i32(k == 34) != 0 {
		goto eq
	}
er:
	jJ = n5
	ik = lq
	il = lh
	im = li
	in = al
	io = lj
	ip = lk
	iq = ll
	ir = lm
	is = ln
	it = lo
	iu = lp
	jK = n6
	jL = ba
x:
	Kx = m.G1
	if Kx != 0 {
		goto es
	}
	yd = f
et:
	cs = jJ
	ye = ik
	yf = il
	iv = im
	cJ = yd
	af = io
	iw = ip
	ix = iq
	fN = ir
	iy = is
	qn = it
	ad = iu
	bC = jK
	bD = jL
eu:
	Ky = m.G1
	if Ky == 0 {
		goto ev
	}
	qo = ye
ew:
	KA = m.G1
	if KA == 0 {
		goto ex
	}
	fT = qo
	fU = V
	fV = yf
	fW = iv
	fX = cJ
	fY = iw
	fZ = ix
	f0 = fN
	f1 = iy
	f2 = qn
ey:
	K2 = m.G1
	if K2 == 0 {
		goto ez
	}
	f3 = ae
	f4 = ax
eA:
	K4 = m.G1
	if base.B2i32(K4 == 0)|base.B2i32(k == 35) != 0 {
		goto eB
	}
eC:
	K6 = m.G1
	if base.B2i32(K6 == 0)|base.B2i32(k == 36) != 0 {
		goto eD
	}
eE:
	K8 = m.G1
	if K8 == 0 {
		aA = f3
		aB = f4
		aC = c
		aW = cs
		aD = fT
		aE = fU
		aF = fV
		aG = W
		aH = fW
		aI = fX
		aJ = af
		aK = d
		aL = f
		aM = fY
		aN = fZ
		aO = f0
		aP = e
		aQ = f1
		aR = f2
		aS = ad
		aT = j
		aU = g
		aX = bC
		aY = U
		aZ = bD
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	qR = f3
	qS = f4
eF:
	K9 = m.G1
	if K9 == 0 {
		goto eG
	}
	e8 = qR
	ej = qS
	iF = fT
	zf = fU
	iG = fV
	iH = fW
	ag = fX
	zg = fY
	iI = fZ
	iJ = f0
	iK = f1
	ao = f2
eH:
	Ld = m.G1
	if Ld == 0 {
		goto eI
	}
	lD = zf
	ai = zg
eJ:
	Lf = m.G1
	if Lf == 0 {
		goto eK
	}
	lE = lD
eL:
	Lh = m.G1
	if Lh == 0 {
		goto eM
	}
	f6 = e8
	f7 = ej
	iQ = iF
	iR = lE
	iS = iG
	iT = iH
	iU = iI
	iV = iJ
	iW = iK
eN:
	Ln = m.G1
	if base.B2i32(Ln == 0)|base.B2i32(k == 37) != 0 {
		goto eO
	}
eP:
	Lp = m.G1
	if base.B2i32(Lp == 0)|base.B2i32(k == 38) != 0 {
		goto eQ
	}
eR:
	Lr = m.G1
	if Lr == 0 {
		aA = f6
		aB = f7
		aC = c
		aW = cs
		aD = iQ
		aE = iR
		aF = iS
		aG = W
		aH = iT
		aI = ag
		aJ = af
		aK = d
		aL = f
		aM = ai
		aN = iU
		aO = iV
		aP = e
		aQ = iW
		aR = ao
		aS = ad
		aT = j
		aU = g
		aX = bC
		aY = U
		aZ = bD
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	bu = f6
	cK = f7
	zC = iQ
	az = iR
	q5 = iS
	lR = iT
	bM = iU
	bl = iV
	bN = iW
eS:
	Ls = m.G1
	if Ls == 0 {
		goto eT
	}
	lS = zC
eU:
	Lu = m.G1
	if lS != 0 {
		goto eV
	}
	zD = 1
eW:
	if zD != 0 {
		goto eX
	}
eY:
	Lx = m.G1
	if Lx == 0 {
		goto eZ
	}
	bE = cs
	rn = lS
	i1 = q5
	bh = W
	dL = lR
e0:
	LC = m.G1
	if LC == 0 {
		goto e1
	}
	i2 = rn
	l6 = i1
	oe = bC
	of = bD
	og = R
	oh = S
	oi = T
e2:
	LF = m.G1
	if base.B2i32(LF == 0)|base.B2i32(k == 40) != 0 {
		goto e3
	}
e4:
	LH = m.G1
	if LH == 0 {
		goto e5
	}
	AH = i2
	f8 = l6
	ch = oe
	ci = of
	cj = og
	aV = oh
	as = oi
e6:
	LI = m.G1
	if LI != 0 {
		goto e7
	}
	l7 = base.B2i32(bl != 1)
e8:
	LJ = m.G1
	if LJ == 0 {
		goto e9
	}
	l8 = l7
fa:
	LL = m.G1
	if LL == 0 {
		goto fb
	}
	f9 = l8
	fa = dL
	ew = U
fc:
	LN = m.G1
	if base.B2i32(LN == 0)|base.B2i32(k == 41) != 0 {
		goto fd
	}
	cA = f8
fe:
	My = m.G1
	if My == 0 {
		goto ff
	}
	ga = fa
fg:
	MC = m.G1
	if base.B2i32(MC == 0)|base.B2i32(k == 42) != 0 {
		goto fh
	}
fi:
	PL = m.G1
	if PL == 0 {
		goto fj
	}
	mB = f9
fk:
	PN = m.G1
	if PN == 0 {
		goto fl
	}
	mC = mB
fm:
	PP = m.G1
	if base.B2i32(PP == 0)|base.B2i32(k == 43) != 0 {
		goto fn
	}
	rP = ga
fo:
	PS = m.G1
	if PS == 0 {
		goto fp
	}
	BF = mC
fq:
	BG = BF
	rQ = rP
fr:
	PX = m.G1
	if PX == 0 {
		goto fs
	}
	mD = BG
ft:
	PZ = m.G1
	if base.B2i32(PZ == 0)|base.B2i32(k == 44) != 0 {
		goto fu
	}
fv:
	mE = mD
	mF = cA
	mG = rQ
	jN = ew
A:
	P1 = m.G1
	if P1 == 0 {
		goto fw
	}
	BI = mE
	BJ = mF
	BK = mG
	Ev = jN
fx:
	P5 = m.G1
	if P5 != 0 {
		goto fy
	}
	mH = h + 280
	if uint64(as) <= 127 {
		goto fz
	}
	if uint64(as) <= 16383 {
		goto fA
	}
	m.StepsLeft = b - 1
	P8 = Fn1999(m, mH, as)
	a = m.M
	b = m.StepsLeft
	rS = P8
X:
	ja = h + 280
	if uint64(aV) <= 127 {
		goto fB
	}
	if uint64(aV) <= 16383 {
		goto fC
	}
	m.StepsLeft = b - 1
	Qb = Fn1999(m, ja, aV)
	a = m.M
	b = m.StepsLeft
	rT = Qb
Y:
	BN = ja
	BO = rS
	BP = rT
fD:
	BQ = BN
	fb = BO
	Ew = Ev
	fc = BP
fE:
	Qc = m.G1
	if Qc == 0 {
		goto fF
	}
	mK = bu
	gc = cK
	gd = BQ
	g7 = Ew
fG:
	Ql = m.G1
	if base.B2i32(Ql == 0)|base.B2i32(k == 45) != 0 {
		goto fH
	}
fI:
	Qn = m.G1
	if Qn == 0 {
		goto fJ
	}
	mL = mK
fK:
	Qp = m.G1
	if Qp == 0 {
		goto fL
	}
	mM = mL
fM:
	Qr = m.G1
	if base.B2i32(Qr == 0)|base.B2i32(k == 46) != 0 {
		goto fN
	}
	r0 = mM
fO:
	Qu = m.G1
	if Qu == 0 {
		goto fP
	}
	B1 = r0
	B2 = gc
fQ:
	B3 = B1
	mN = B2
fR:
	Qy = m.G1
	if Qy == 0 {
		goto fS
	}
	jc = B3
fT:
	QA = m.G1
	if base.B2i32(QA == 0)|base.B2i32(k == 47) != 0 {
		goto fU
	}
fV:
	QC = m.G1
	if QC == 0 {
		aA = jc
		aB = mN
		aC = c
		aW = bE
		aD = gd
		aE = az
		aF = fc
		aG = bh
		aH = fb
		aI = ag
		aJ = af
		aK = d
		aL = f
		aM = ai
		aN = bM
		aO = bl
		aP = e
		aQ = bN
		aR = ao
		aS = ad
		aT = j
		aU = g
		aX = ch
		aY = g7
		aZ = ci
		a0 = cj
		a1 = aV
		a2 = as
		goto b
	}
	aq = jc
	bm = mN
	ol = bE
	mO = gd
	r1 = az
	r2 = fc
	ge = bh
	mP = fb
	bZ = bM
	b0 = bl
	cd = bN
	om = ch
	on = g7
	oo = ci
	bo = cj
	bp = aV
	bq = as
Z:
	QD = m.G1
	if QD == 0 {
		goto fW
	}
	EA = ol
	B5 = r1
	B6 = r2
	B7 = ge
	EB = om
	EC = on
	br = oo
fX:
	b6 = EA
	jd = mO
	B8 = B5
	je = B6
	gf = B7
	B9 = mP
	op = EB
	ED = EC
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QE = m.G1
	if QE == 0 {
		goto fZ
	}
	r4 = B8
	cC = B9
	cE = op
	cF = ED
f0:
	QF = m.G1
	if base.B2i32(QF == 0)|base.B2i32(k == 48) != 0 {
		goto f1
	}
	bj = gf
f2:
	QI = m.G1
	if QI == 0 {
		goto f3
	}
	mQ = jd
	mR = r4
	cp = je
f4:
	QN = m.G1
	if QN == 0 {
		goto f5
	}
	gg = mQ
	mS = mR
f6:
	QQ = m.G1
	if base.B2i32(QQ == 0)|base.B2i32(k == 49) != 0 {
		goto f7
	}
f8:
	QS = m.G1
	if QS == 0 {
		goto f9
	}
	mT = mS
ga:
	QU = m.G1
	if QU == 0 {
		goto gb
	}
	mU = mT
gc:
	QW = m.G1
	if base.B2i32(QW == 0)|base.B2i32(k == 50) != 0 {
		goto gd
	}
	r6 = mU
ge:
	QZ = m.G1
	if QZ == 0 {
		goto gf
	}
	Ch = gg
	Ci = r6
gg:
	mV = Ch
	Cj = Ci
gh:
	Q3 = m.G1
	if Q3 == 0 {
		goto gi
	}
	jf = Cj
gj:
	Q5 = m.G1
	if base.B2i32(Q5 == 0)|base.B2i32(k == 51) != 0 {
		goto gk
	}
gl:
	Q7 = m.G1
	if Q7 == 0 {
		jO = b6
		m1 = mV
		m2 = jf
		m3 = cp
		dR = bj
		cP = cC
		jP = cE
		c9 = cF
		goto B
	}
	mW = mV
	Ck = jf
gm:
	Q8 = m.G1
	if Q8 == 0 {
		goto gn
	}
	mX = Ck
gp:
	Ra = m.G1
	if Ra == 0 {
		goto gq
	}
	mY = mX
gr:
	Rc = m.G1
	if base.B2i32(Rc == 0)|base.B2i32(k == 52) != 0 {
		goto gs
	}
	r7 = mY
gt:
	Rf = m.G1
	if Rf == 0 {
		goto gu
	}
	Cn = mW
	Co = r7
gv:
	mZ = Cn
	Cp = Co
gw:
	Rj = m.G1
	if Rj == 0 {
		goto gx
	}
	m0 = Cp
gy:
	Rl = m.G1
	if base.B2i32(Rl == 0)|base.B2i32(k == 53) != 0 {
		goto gz
	}
gA:
	Rn = m.G1
	if Rn == 0 {
		goto gB
	}
	EG = b6
	Cs = m0
	Ct = bj
	EH = cE
gC:
	jO = EG
	m1 = mZ
	m2 = Cs
	m3 = cp
	dR = Ct
	cP = cC
	jP = EH
	c9 = cF
B:
	Ro = m.G1
	if Ro == 0 {
		goto gD
	}
	g8 = jO
	r8 = m1
	dS = m2
	dT = m3
	cT = jP
gE:
	Rp = m.G1
	if base.B2i32(Rp == 0)|base.B2i32(k == 54) != 0 {
		goto gF
	}
	b1 = ao
gG:
	Sh = m.G1
	if Sh != 0 {
		goto gH
	}
	nd = base.B2i32(b1 == 0)
gI:
	Si = m.G1
	if Si == 0 {
		goto gJ
	}
	cU = g8
	sn = nd
	so = dR
	nk = cP
	em = af
	dW = ai
	en = bZ
	eo = b0
	ep = cd
	dX = ad
	ey = c9
gK:
	Sn = m.G1
	if Sn == 0 {
		goto gL
	}
	jm = sn
	jn = so
gM:
	Sq = m.G1
	if base.B2i32(Sq == 0)|base.B2i32(k == 55) != 0 {
		goto gN
	}
gO:
	Ss = m.G1
	if Ss == 0 {
		g9 = cU
		gj = jm
		gk = jn
		gl = nk
		gm = em
		gn = dW
		gp = en
		gq = eo
		gr = ep
		gs = dX
		ha = ey
		goto y
	}
	dY = jm
	Da = jn
gP:
	St = m.G1
	if St == 0 {
		goto gQ
	}
	nm = Da
	fd = nk
gR:
	Sx = m.G1
	if base.B2i32(Sx == 0)|base.B2i32(k == 56) != 0 {
		goto gS
	}
gT:
	Sz = m.G1
	if Sz == 0 {
		goto gU
	}
	nn = nm
gV:
	SB = m.G1
	if SB == 0 {
		goto gW
	}
	no = nn
gX:
	SD = m.G1
	if base.B2i32(SD == 0)|base.B2i32(k == 57) != 0 {
		goto gY
	}
gZ:
	np = no
g0:
	SF = m.G1
	if SF == 0 {
		goto g1
	}
	nq = dY
g2:
	SH = m.G1
	if base.B2i32(SH == 0)|base.B2i32(k == 58) != 0 {
		goto g3
	}
g4:
	g9 = cU
	gj = nq
	gk = np
	gl = fd
	gm = em
	gn = dW
	gp = en
	gq = eo
	gr = ep
	gs = dX
	ha = ey
y:
	SJ = m.G1
	if base.B2i32(SJ == 0)|base.B2i32(k == 59) != 0 {
		goto g5
	}
g6:
	cr = aq
	cQ = bm
	bF = g9
	dZ = gj
	bk = dS
	bv = dT
	c4 = gk
	b2 = gl
	bn = ag
	a3 = gm
	a4 = gn
	a5 = gp
	a6 = gq
	a7 = gr
	a8 = b1
	a9 = gs
	bG = cT
	bH = ha
	bI = br
	bJ = bo
	bb = bp
	bc = bq
d:
	SL = m.G1
	if SL == 0 {
		goto g7
	}
	nr = dZ
g8:
	SN = m.G1
	if SN == 0 {
		goto g9
	}
	eq = nr
	c5 = c4
ha:
	SO = m.G1
	if SO == 0 {
		goto hb
	}
	ns = cr
	fe = cQ
hc:
	SQ = m.G1
	if base.B2i32(SQ == 0)|base.B2i32(k == 60) != 0 {
		goto hd
	}
he:
	SS = m.G1
	if SS == 0 {
		goto hf
	}
	nt = ns
hg:
	SV = m.G1
	if SV == 0 {
		goto hh
	}
	nu = nt
hi:
	SX = m.G1
	if base.B2i32(SX == 0)|base.B2i32(k == 61) != 0 {
		goto hj
	}
	sp = nu
hk:
	S0 = m.G1
	if S0 == 0 {
		goto hl
	}
	Dg = sp
	Dh = fe
hm:
	Di = Dg
	nv = Dh
hn:
	S4 = m.G1
	if S4 == 0 {
		goto ho
	}
	jo = Di
hp:
	S6 = m.G1
	if base.B2i32(S6 == 0)|base.B2i32(k == 62) != 0 {
		goto hq
	}
hr:
	S8 = m.G1
	if S8 == 0 {
		aA = jo
		aB = nv
		aC = c
		aW = bF
		aD = eq
		aE = bk
		aF = bv
		aG = c5
		aH = b2
		aI = bn
		aJ = a3
		aK = d
		aL = f
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = j
		aU = g
		aX = bG
		aY = bH
		aZ = bI
		a0 = bJ
		a1 = bb
		a2 = bc
		goto b
	}
	d0 = jo
	gt = nv
hs:
	S9 = m.G1
	if S9 == 0 {
		goto ht
	}
	d1 = eq
	sr = b2
	nx = bn
	ss = f
hu:
	Tb = m.G1
	if Tb == 0 {
		goto hv
	}
	tn = bF
	st = c5
	su = sr
	sv = j
	ez = bG
	eA = bH
	eB = bI
	eC = bJ
hw:
	Tc = m.G1
	if Tc == 0 {
		goto hx
	}
	nF = gt
	tp = tn
	nG = bk
	sO = bv
	sP = st
	sQ = su
	sR = nx
	sS = ss
	sT = sv
hy:
	Tz = m.G1
	if base.B2i32(Tz == 0)|base.B2i32(k == 63) != 0 {
		goto hz
	}
hA:
	DT = nF
	hb = tp
	gx = nG
	gy = sO
	gz = sP
	gA = sQ
	gB = sR
	gC = sS
	es = sT
hB:
	TB = m.G1
	if TB == 0 {
		goto hC
	}
	nH = DT
hD:
	TD = m.G1
	if base.B2i32(TD == 0)|base.B2i32(k == 64) != 0 {
		goto hE
	}
hF:
	sV = nH
	tq = hb
	sW = gx
	sX = gy
	sY = gz
	sZ = gA
	s0 = gB
	s1 = gC
	s2 = es
	tr = ez
	ts = eA
	tt = eB
	tu = eC
aa:
	TF = m.G1
	if TF != 0 {
		goto hG
	}
	DV = d1
hH:
	nI = sV
	tv = tq
	nJ = sW
	nK = sX
	nL = sY
	nM = sZ
	nN = s0
	nO = s1
	jw = DV
	or = tr
	os = ts
	ot = tt
	ou = tu
ab:
	TG = m.G1
	if TG == 0 {
		goto hI
	}
	ov = tv
hJ:
	TH = m.G1
	if base.B2i32(TH == 0)|base.B2i32(k == 65) != 0 {
		goto hK
	}
hL:
	DW = d0
	jx = nI
	hc = ov
	gD = d1
	gE = nJ
	gF = nK
	gG = nL
	gH = nM
	gI = nN
	gJ = nO
	gK = jw
	hd = or
	he = os
	hf = ot
	hg = ou
hM:
	TJ = m.G1
	if TJ == 0 {
		goto hN
	}
	nP = DW
hO:
	TM = m.G1
	if TM == 0 {
		goto hP
	}
	nQ = nP
hQ:
	TO = m.G1
	if base.B2i32(TO == 0)|base.B2i32(k == 66) != 0 {
		goto hR
	}
	s3 = nQ
hS:
	TR = m.G1
	if TR == 0 {
		goto hT
	}
	DZ = s3
	D0 = jx
hU:
	D1 = DZ
	nR = D0
hV:
	TV = m.G1
	if TV == 0 {
		goto hW
	}
	jy = D1
hX:
	TX = m.G1
	if base.B2i32(TX == 0)|base.B2i32(k == 67) != 0 {
		goto hY
	}
hZ:
	TZ = m.G1
	if TZ == 0 {
		aA = jy
		aB = nR
		aC = c
		aW = hc
		aD = gD
		aE = gE
		aF = gF
		aG = gG
		aH = gH
		aI = gI
		aJ = a3
		aK = d
		aL = gJ
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = gK
		aU = g
		aX = hd
		aY = he
		aZ = hf
		a0 = hg
		a1 = bb
		a2 = bc
		goto b
	}
	nS = jy
	D2 = nR
	hh = hc
	gL = gD
	gM = gE
	gN = gF
	gO = gG
	gP = gH
	gQ = gI
	gR = a3
	gS = gJ
	gT = a4
	gU = a5
	gV = a6
	gW = a7
	et = a8
	gX = a9
	gY = gK
	hi = hd
	hj = he
	hk = hf
	hl = hg
	hm = bb
	hn = bc
h0:
	T1 = m.G1
	if T1 == 0 {
		goto h1
	}
	nT = nS
	fg = D2
h2:
	T3 = m.G1
	if base.B2i32(T3 == 0)|base.B2i32(k == 68) != 0 {
		goto h3
	}
h4:
	T5 = m.G1
	if T5 == 0 {
		goto h5
	}
	nU = nT
h6:
	T7 = m.G1
	if T7 == 0 {
		goto h7
	}
	nV = nU
h8:
	T9 = m.G1
	if base.B2i32(T9 == 0)|base.B2i32(k == 69) != 0 {
		goto h9
	}
	s4 = nV
ia:
	Uc = m.G1
	if Uc == 0 {
		goto ib
	}
	D5 = s4
ic:
	D6 = D5
id:
	Uh = m.G1
	if Uh == 0 {
		goto ie
	}
	jz = D6
ig:
	Uj = m.G1
	if base.B2i32(Uj == 0)|base.B2i32(k == 70) != 0 {
		goto ih
	}
ii:
	Ul = m.G1
	if base.B2i32(Ul == 0)|base.B2i32(k == 71) != 0 {
		goto ij
	}
ik:
	aA = jz
	aB = fg
	aC = c
	aW = hh
	aD = gL
	aE = gM
	aF = gN
	aG = gO
	aH = gP
	aI = gQ
	aJ = gR
	aK = d
	aL = gS
	aM = gT
	aN = gU
	aO = gV
	aP = e
	aQ = gW
	aR = et
	aS = gX
	aT = gY
	aU = g
	aX = hi
	aY = hj
	aZ = hk
	a0 = hl
	a1 = hm
	a2 = hn
b:
	Un = m.G1
	if Un == 0 {
		goto il
	}
	s5 = aA
im:
	Up = m.G1
	if base.B2i32(Up == 0)|base.B2i32(k == 72) != 0 {
		goto in
	}
io:
	Ur = m.G1
	if Ur == 0 {
		goto ip
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	EP = m.G2
	EQ = m.G2
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)))
	*(*int32)(unsafe.Add(a, uint32(EP))) = ER - 148
	ES = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ES)))
	ET = *(*int32)(unsafe.Add(a, uint32(ak)))
	EU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	EV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	UC = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	EW = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	EX = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	EY = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	EZ = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	E0 = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	E1 = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	E2 = *(*int32)(unsafe.Add(a, uint32(ak)+48))
	UD = *(*int64)(unsafe.Add(a, uint32(ak)+52))
	E3 = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	E4 = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	E5 = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	E6 = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	E7 = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	E8 = *(*int32)(unsafe.Add(a, uint32(ak)+80))
	E9 = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	Fa = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	Fb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	Fc = *(*int32)(unsafe.Add(a, uint32(ak)+96))
	UE = *(*int64)(unsafe.Add(a, uint32(ak)+100))
	UF = *(*int64)(unsafe.Add(a, uint32(ak)+108))
	Fd = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	Fe = *(*int32)(unsafe.Add(a, uint32(ak)+120))
	UG = *(*int64)(unsafe.Add(a, uint32(ak)+124))
	UH = *(*int64)(unsafe.Add(a, uint32(ak)+132))
	UI = *(*int64)(unsafe.Add(a, uint32(ak)+140))
	Ff = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ac = ET
	cV = Ff
	cW = EU
	cG = EV
	av = UC
	bd = EW
	tw = EX
	at = EY
	jQ = EZ
	au = E0
	fs = E1
	tx = E2
	ah = E3
	ty = E4
	eD = E5
	X = E6
	be = E7
	aj = E8
	bf = E9
	Y = Fa
	Z = Fb
	aa = Fc
	bK = Fd
	bL = Fe
	s6 = UD
	cR = UE
	ab = UF
	R = UG
	S = UH
	T = UI
	goto az
a:
	Ut = m.G2
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)))
	*(*int32)(unsafe.Add(a, uint32(Uu))) = I
	Uv = m.G2
	Uw = m.G2
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)))
	*(*int32)(unsafe.Add(a, uint32(Uv))) = Ux + 4
	Uy = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(Uy)))
	*(*int32)(unsafe.Add(a, uint32(am))) = l
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(am)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(am)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(am)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(am)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(am)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(am)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(am)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(am)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(am)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(am)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(am)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(am)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(am)+100)) = L
	*(*int64)(unsafe.Add(a, uint32(am)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(am)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(am)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(am)+124)) = O
	*(*int64)(unsafe.Add(a, uint32(am)+132)) = P
	*(*int64)(unsafe.Add(a, uint32(am)+140)) = Q
	Uz = m.G2
	UA = m.G2
	UB = *(*int32)(unsafe.Add(a, uint32(UA)))
	*(*int32)(unsafe.Add(a, uint32(Uz))) = UB + 148
	m.StepsLeft = b
	return 0
aA:
	Fh = m.G2
	Fi = m.G2
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)))
	*(*int32)(unsafe.Add(a, uint32(Fh))) = Fj - 4
	Fk = m.G2
	Fl = *(*int32)(unsafe.Add(a, uint32(Fk)))
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)))
	k = Fm
	goto aB
aC:
	Fo = m.G0
	ow = Fo - 336
	m.G0 = ow
	*(*int32)(unsafe.Add(a, uint32(ow)+276)) = 0
	tz = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fp = *(*int32)(unsafe.Add(a, uint32(tz)+116))
	jR = base.B2i32(Fp == 5)
	h = ow
	ay = tz
	goto aD
aE:
	if jR != 0 {
		hq = jR
		ct = jQ
		cu = fs
		cv = eD
		d4 = s6
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = 0
	D7 = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = 5
	*(*int64)(unsafe.Add(a, uint32(h)+256)) = D7
	jS = h + 256
	cS = D7
	goto aF
aG:
	m.StepsLeft = b - 1
	Fs = Fn1608(m, 16966873, jS)
	a = m.M
	b = m.StepsLeft
	Ft = m.G1
	if Ft == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jS
		s = at
		t = jQ
		u = au
		v = fs
		w = ah
		x = ay
		y = eD
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 0
		goto a
	}
	b7 = Fs
	goto aH
aI:
	Fv = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	jT = Fv
	goto aJ
aK:
	if jT != 0 {
		tD = jT
		oB = fs
		oC = eD
		goto aT
	}
	jU = base.B2i32(b7 == 0)
	goto aL
aM:
	if jU != 0 {
		oy = jU
		oz = fs
		oA = eD
		goto aR
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)))
	jV = h + 280
	ho = Fz
	goto aN
aO:
	tB = 0
	m.StepsLeft = b - 1
	FB = Fn1632(m, ho, b7, -1, 165, tB, jV, tB)
	a = m.M
	b = m.StepsLeft
	tC = 1
	FC = m.G1
	if FC == tC {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jV
		s = at
		t = b7
		u = au
		v = ho
		w = ah
		x = ay
		y = eD
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = tC
		goto a
	}
	hp = FB
	goto aP
aQ:
	if hp == 1 {
		goto iq
	}
	ox = hp
ir:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = ox
	tG = ox
	eE = ho
	jW = hp
	goto aW
iq:
	ox = 11
	goto ir
aS:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = 7
	hq = oy
	ct = b7
	cu = oz
	cv = oA
	d4 = cS
	goto w
aU:
	tE = base.B2i32(b7 == 0)
	if b7 == 0 {
		hq = tE
		ct = b7
		cu = oB
		cv = oC
		d4 = cS
		goto w
	}
	tF = tE
	goto aV
aX:
	FH = *(*int32)(unsafe.Add(a, _consts[38]))
	jX = base.B2i32(FH == 0)
	goto aY
aZ:
	if jX != 0 {
		tJ = jX
		ft = jW
		goto a5
	}
	FJ = *(*int32)(unsafe.Add(a, _consts[39]))
	jY = FJ
	goto a0
a1:
	m.StepsLeft = b - 1
	FL = m.T0[jY].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	b = m.StepsLeft
	FM = m.G1
	if FM == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jY
		s = at
		t = b7
		u = au
		v = eE
		w = ah
		x = ay
		y = jW
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 2
		goto a
	}
	oD = FL
	goto a2
a3:
	FO = 18703064
	FP = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = FP - oD
	FQ = 18703100
	FR = *(*int32)(unsafe.Add(a, _consts[41]))
	tH = FR - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = tH
	tI = tH
	goto a4
a6:
	FT = *(*int32)(unsafe.Add(a, _consts[42]))
	jZ = FT
	goto a7
a8:
	m.StepsLeft = b - 1
	m.T0[jZ].(func(*base.Module, int32))(m, b7)
	a = m.M
	b = m.StepsLeft
	FV = m.G1
	if FV == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = jZ
		s = at
		t = b7
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 3
		goto a
	}
	goto a9
ba:
	oE = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if oE != 0 {
		hq = oE
		ct = b7
		cu = eE
		cv = ft
		d4 = cS
		goto w
	}
	FX = *(*int32)(unsafe.Add(a, uint32(h)+280))
	oF = oE
	fu = FX
	goto bb
bc:
	m.StepsLeft = b - 1
	FZ = Fn1633(m, fu)
	a = m.M
	b = m.StepsLeft
	F0 = m.G1
	if F0 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = oF
		s = at
		t = fu
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 4
		goto a
	}
	oG = FZ
	goto bd
be:
	m.StepsLeft = b - 1
	F2 = Fn1639(m, fu)
	a = m.M
	b = m.StepsLeft
	F3 = m.G1
	if F3 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = oG
		s = at
		t = fu
		u = au
		v = eE
		w = ah
		x = ay
		y = ft
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = cS
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 5
		goto a
	}
	oH = F2
	goto bf
bg:
	F5 = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if F5 == 0 {
		goto is
	}
it:
	*(*int32)(unsafe.Add(a, uint32(ay)+116)) = 5
	F6 = *(*int32)(unsafe.Add(a, uint32(ay)+120))
	tK = F6 + 1
	*(*int32)(unsafe.Add(a, uint32(ay)+120)) = tK
	tL = tK
	goto bh
is:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = oH
	goto it
bi:
	eF = hq
	goto bj
bk:
	tM = 0
	m.StepsLeft = b - 1
	Fn2843(m, ac, cV, 64, tM, cW, cG, -1, tM, eF)
	a = m.M
	b = m.StepsLeft
	F9 = m.G1
	if F9 == 1 {
		l = ac
		n = cV
		o = cW
		p = cG
		J = av
		q = bd
		r = eF
		s = at
		t = ct
		u = au
		v = cu
		w = ah
		x = ay
		y = cv
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = d4
		L = cR
		N = ab
		O = R
		P = S
		Q = T
		I = 6
		goto a
	}
	goto bl
bm:
	Gb = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	hr = Gb
	i = ac + 44
	goto bn
bo:
	if hr != 0 {
		aA = ac
		aB = hr
		aC = cG
		aW = av
		aD = bd
		aE = eF
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = d4
		aY = cR
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(h)+276))
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+16)))
	if Gd != 0 {
		aA = ac
		aB = hr
		aC = hs
		aW = av
		aD = bd
		aE = eF
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = d4
		aY = cR
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	Gf = int32(*(*uint16)(unsafe.Add(a, uint32(Ge)+4)))
	D8 = *(*int64)(unsafe.Add(a, uint32(hs+Gf*104)+168))
	j0 = base.B2i32(av <= D8)
	b8 = hs
	jA = D8
	goto bp
bq:
	tN = Gg
	goto br
bs:
	tO = 1
	m.StepsLeft = b - 1
	Fn2813(m, ac, b8, tO, av)
	a = m.M
	b = m.StepsLeft
	Gi = m.G1
	if Gi == tO {
		l = ac
		n = fv
		o = i
		p = b8
		J = av
		q = bd
		r = eG
		s = at
		t = ct
		u = au
		v = cu
		w = ah
		x = ay
		y = cv
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = bK
		H = bL
		K = g0
		L = jA
		N = ab
		O = R
		P = S
		Q = T
		I = 7
		goto a
	}
	goto bt
bu:
	Gk = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if Gk != 0 {
		aA = ac
		aB = fv
		aC = b8
		aW = av
		aD = bd
		aE = eG
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = g0
		aY = jA
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	if Gl != 0 {
		aA = ac
		aB = fv
		aC = b8
		aW = av
		aD = bd
		aE = eG
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = g0
		aY = jA
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	Gn = int32(*(*uint16)(unsafe.Add(a, uint32(Gm)+4)))
	eu = *(*int64)(unsafe.Add(a, uint32(b8+Gn*104)+168))
	j1 = *(*int32)(unsafe.Add(a, uint32(b8)+56))
	if j1 == 0 {
		goto iu
	}
	j2 = eG
iv:
	Go = base.B2i32(j1 == 0)
	if j1 == 0 {
		fv = Go
		eG = j2
		g0 = eu
		goto R
	}
	tQ = base.B2i32(av < eu)
	if av < eu {
		fv = tQ
		eG = j2
		g0 = eu
		goto R
	}
	tR = tQ
	tS = j2
	D9 = eu
	goto bv
iu:
	tP = base.B2i32(av <= eu)
	if av <= eu {
		oI = j1
		j3 = tP
		cf = eu
		goto Q
	}
	j2 = tP
	goto iv
bw:
	Gq = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(Gq)+4)))
	s7 = *(*int64)(unsafe.Add(a, uint32(oJ*104+b8)+168))
	if s7 != av {
		aA = ac
		aB = oJ
		aC = b8
		aW = av
		aD = bd
		aE = j3
		aF = at
		aG = ct
		aH = au
		aI = cu
		aJ = ah
		aK = ay
		aL = cv
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = bK
		aU = bL
		aX = cf
		aY = s7
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	oK = b8 + oJ*104
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+92))
	tT = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	Gr = *(*int32)(unsafe.Add(a, uint32(oK)+80))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)))
	Gt = *(*int32)(unsafe.Add(a, uint32(ac)))
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+68))
	Gv = *(*int32)(unsafe.Add(a, _consts[43]))
	Gw = *(*int32)(unsafe.Add(a, uint32(oL)))
	cw = tT - tU
	c = Gw
	V = Gu
	eH = oK
	ht = Gv
	f = tU
	j = tT
	g = Gs
	fh = s7
	goto bx
by:
	tV = Gx
	goto bz
bA:
	Gy = m.G1
	if base.B2i32(Gy == 0)|base.B2i32(k == 8) != 0 {
		goto iw
	}
	j4 = ht
ix:
	GB = m.G1
	if j4 != 0 {
		goto iy
	}
	tW = 1
iz:
	if tW == 0 {
		nW = av
		tY = j4
		tZ = ay
		goto bJ
	}
	j5 = j4
	goto bB
iw:
	m.StepsLeft = b - 1
	Gz = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	GA = m.G1
	if GA == 1 {
		l = ac
		n = cw
		o = i
		p = c
		J = av
		q = bd
		r = V
		s = at
		t = eH
		u = au
		v = ht
		w = ah
		x = ay
		y = f
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fh
		N = ab
		O = R
		P = S
		Q = T
		I = 8
		goto a
	}
	j4 = Gz
	goto ix
iy:
	tW = GB
	goto iz
bC:
	jB = av
	goto bD
bE:
	m.StepsLeft = b - 1
	GE = Fn1588(m, jB)
	a = m.M
	b = m.StepsLeft
	GF = m.G1
	if GF == 1 {
		l = ac
		n = cw
		o = i
		p = c
		J = jB
		q = bd
		r = V
		s = at
		t = eH
		u = au
		v = j5
		w = ah
		x = ay
		y = f
		z = X
		A = be
		B = aj
		C = bf
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fh
		N = ab
		O = R
		P = S
		Q = T
		I = 9
		goto a
	}
	j6 = GE
	goto bF
bG:
	tX = GG
	goto bH
bK:
	t0 = 0
	t1 = base.B2i32(cw < -15)
	if cw < -15 {
		jC = nW
		hv = bd
		j8 = t1
		d = t0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	aA = ac
	aB = cw
	aC = c
	aW = nW
	aD = bd
	aE = V
	aF = at
	aG = eH
	aH = au
	aI = t1
	aJ = ah
	aK = t0
	aL = f
	aM = X
	aN = be
	aO = aj
	aP = bf
	aQ = Y
	aR = Z
	aS = aa
	aT = j
	aU = g
	aX = cf
	aY = fh
	aZ = ab
	a0 = R
	a1 = S
	a2 = T
	goto b
bL:
	hu = base.I32_wrap_i64(nX)
	t3 = base.B2i32(hu == 0)
	if hu == 0 {
		jC = nX
		hv = t3
		j8 = hu
		d = j7
		goto S
	}
	base.MemoryFill(m, j7, int32(0), hu)
	t4 = t3
	t5 = hu
	goto bM
bN:
	GK = *(*int32)(unsafe.Add(a, uint32(i)))
	if GK != 0 {
		aA = ac
		aB = cw
		aC = c
		aW = jC
		aD = hv
		aE = V
		aF = at
		aG = eH
		aH = au
		aI = j8
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = be
		aO = aj
		aP = bf
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fh
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	j9 = eH + 80
	if cw != 0 {
		goto iA
	}
iB:
	t6 = *(*int32)(unsafe.Add(a, uint32(j9)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(j9)+40))
	if t6 == GL {
		goto iC
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	t7 = GN << 8
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	t8 = t7
	oM = t7 | GO
iD:
	eI = t8
	bw = oM
	ka = base.B2i32(f <= oM)
	aw = t6
	e = j9
	goto bO
iA:
	base.MemoryCopy(m, d, c+f, cw)
	goto iB
iC:
	GM = *(*int32)(unsafe.Add(a, uint32(j9)+44))
	t8 = hv
	oM = GM
	goto iD
bP:
	if ka == 0 {
		goto iE
	}
	Ea = jC
	ua = ka
	Eb = fh
iF:
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = 267
	ub = *(*int32)(unsafe.Add(a, uint32(ac)))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = uc
	kb = ub
	fw = uc
	fi = Ea
	eJ = ua
	fj = Eb
	goto bQ
iE:
	nY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	nZ = base.I64_extend_i32_s(f)
	t9 = base.B2i32(nY <= nZ)
	if nY <= nZ {
		eK = ac
		hx = cw
		n0 = nY
		ui = t9
		U = nZ
		goto b6
	}
	Ea = nY
	ua = t9
	Eb = nZ
	goto iF
bR:
	m.StepsLeft = b - 1
	Fn2767(m, kb, 16978527, h)
	a = m.M
	b = m.StepsLeft
	GR = m.G1
	if GR == 1 {
		l = kb
		n = fw
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 10
		goto a
	}
	goto bS
bT:
	GT = base.B2i32(d == 0)
	if d == 0 {
		aA = GT
		aB = fw
		aC = c
		aW = fi
		aD = eI
		aE = V
		aF = at
		aG = bw
		aH = au
		aI = eJ
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = cf
		aY = fj
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	GU = *(*int32)(unsafe.Add(a, _consts[38]))
	kc = base.B2i32(GU == 0)
	goto bU
bV:
	if kc != 0 {
		uh = kc
		ke = fw
		goto b1
	}
	GW = *(*int32)(unsafe.Add(a, _consts[39]))
	kd = GW
	goto bW
bX:
	m.StepsLeft = b - 1
	GY = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	GZ = m.G1
	if GZ == 1 {
		l = kd
		n = fw
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 11
		goto a
	}
	oN = GY
	goto bY
bZ:
	G4 = 18703064
	ud = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = ud - oN
	G5 = 18703100
	G6 = *(*int32)(unsafe.Add(a, _consts[41]))
	ue = G6 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = ue
	uf = ue
	ug = ud
	goto b0
b2:
	G8 = *(*int32)(unsafe.Add(a, _consts[42]))
	hw = G8
	goto b3
b4:
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	Ha = m.G1
	if Ha == 1 {
		l = hw
		n = ke
		o = i
		p = c
		J = fi
		q = eI
		r = V
		s = at
		t = bw
		u = au
		v = eJ
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = cf
		L = fj
		N = ab
		O = R
		P = S
		Q = T
		I = 12
		goto a
	}
	goto b5
b7:
	uj = 1
	da = c + bw
	db = h + 328
	oO = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	if 0 <= oO {
		goto iG
	}
	uk = 255
	ul = oO & uk
	um = int32(*(*int8)(unsafe.Add(a, uint32(da)+1)))
	oP = um & uk
	if 0 <= um {
		goto iH
	}
	un = int32(*(*int8)(unsafe.Add(a, uint32(da)+2)))
	hy = (un&127 | ul<<14) & 2080895
	if 0 <= un {
		goto iI
	}
	uo = int32(*(*int8)(unsafe.Add(a, uint32(da)+3)))
	kf = (oP<<14 | uo&127) & 2080895
	if 0 <= uo {
		goto iJ
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(da)+4)))
	oQ = up | hy<<14
	uq = base.I32_extend8_s(up)
	if 0 <= uq {
		goto iK
	}
	ur = int32(*(*int8)(unsafe.Add(a, uint32(da)+5)))
	oR = ur&255 | kf<<14
	kg = kf | hy<<7
	if 0 <= ur {
		goto iL
	}
	us = int32(*(*int8)(unsafe.Add(a, uint32(da)+6)))
	ut = us&255 | oQ<<14
	if 0 <= us {
		goto iM
	}
	uv = int32(*(*int8)(unsafe.Add(a, uint32(da)+7)))
	uw = uv&255 | oR<<14
	ux = ut & 2080895
	if 0 <= uv {
		goto iN
	}
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(da)+8)))
	uy = 15
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(uw<<8&532709120|(Hd|ux<<(uint(uy)%32))) | base.I64_extend_i32_u(int32(uint32(uq)>>3)&uy|kg<<4)<<32
	dc = 9
e:
	kh = base.B2i32(V != uj)
	cX = uj
	cx = dc + bw
	goto b8
iG:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oO) & 255
	dc = 1
	goto e
iH:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(ul<<7&16256 | oP)
	dc = 2
	goto e
iI:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(hy | oP<<7&16256)
	dc = 3
	goto e
iJ:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(kf | hy<<7)
	dc = 4
	goto e
iK:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oQ|kf<<7) | base.I64_extend_i32_u(int32(uint32(hy)>>18))<<32
	dc = 5
	goto e
iL:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(oR|oQ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kg)>>18))<<32
	dc = 6
	goto e
iM:
	uu = 7
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(ut&-266354561|oR<<(uint(uu)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kg)>>11))<<32
	dc = uu
	goto e
iN:
	*(*int64)(unsafe.Add(a, uint32(db))) = base.I64_extend_i32_u(uw&-266354561|ux<<7) | base.I64_extend_i32_u(int32(uint32(kg)>>4))<<32
	dc = 8
	goto e
b9:
	if kh != 0 {
		o2 = eK
		o3 = hx
		b4 = n0
		uX = kh
		uY = at
		Ec = cf
		goto cq
	}
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	if Hf != 0 {
		goto iO
	}
	jD = 0
iP:
	n1 = n0 - jD
	ki = base.I32_wrap_i64(n1)
	uz = base.B2i32(f < ki)
	if uz == 0 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+44)) = 267
	uR = *(*int32)(unsafe.Add(a, uint32(eK)))
	Hn = *(*int32)(unsafe.Add(a, uint32(uR)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+240)) = Hn
	kl = uR
	eL = h + 240
	fk = n1
	eM = uz
	eN = ki
	fl = jD
	goto ca
iO:
	Hg = *(*int32)(unsafe.Add(a, uint32(e)+96))
	jD = base.I64_extend_i32_u(Hg + 1)
	goto iP
iQ:
	if cx < ki {
		goto iR
	}
	o0 = bw
	hA = cx
iS:
	hB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if hA < hB {
		goto iT
	}
	fx = hA
iU:
	Hl = base.B2i32(hB <= fx)
	if hB <= fx {
		ae = eK
		ax = hx
		jE = n1
		pu = Hl
		hS = hB
		W = o0
		hT = cX
		hU = fx
		hV = ah
		pv = aj
		jF = jD
		goto T
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(c+fx))))
	uQ = base.B2i32(Hm == 0)
	ae = eK
	ax = hx
	jE = n1
	pu = uQ
	hS = hB
	W = o0
	hT = cX
	hU = fx + uQ
	hV = ah
	pv = aj
	jF = jD
	goto T
iR:
	oS = cx
iV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(c+oS))))
	oT = 0
	uA = oS + base.B2i32(Hh == oT)
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(uA+c))))
	oU = base.B2i32(Hi == oT) + uA
	dd = oU + c
	de = h + 328
	oV = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	if oT <= oV {
		goto iW
	}
	uB = 255
	uC = oV & uB
	uD = int32(*(*int8)(unsafe.Add(a, uint32(dd)+1)))
	oW = uD & uB
	if 0 <= uD {
		goto iX
	}
	uE = int32(*(*int8)(unsafe.Add(a, uint32(dd)+2)))
	hz = (uE&127 | uC<<14) & 2080895
	if 0 <= uE {
		goto iY
	}
	uF = int32(*(*int8)(unsafe.Add(a, uint32(dd)+3)))
	kj = (oW<<14 | uF&127) & 2080895
	if 0 <= uF {
		goto iZ
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+4)))
	oX = uG | hz<<14
	uH = base.I32_extend8_s(uG)
	if 0 <= uH {
		goto i0
	}
	uI = int32(*(*int8)(unsafe.Add(a, uint32(dd)+5)))
	oY = uI&255 | kj<<14
	kk = kj | hz<<7
	if 0 <= uI {
		goto i1
	}
	uJ = int32(*(*int8)(unsafe.Add(a, uint32(dd)+6)))
	uK = uJ&255 | oX<<14
	if 0 <= uJ {
		goto i2
	}
	uM = int32(*(*int8)(unsafe.Add(a, uint32(dd)+7)))
	uN = uM&255 | oY<<14
	uO = uK & 2080895
	if 0 <= uM {
		goto i3
	}
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	uP = 15
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uN<<8&532709120|(Hj|uO<<(uint(uP)%32))) | base.I64_extend_i32_u(int32(uint32(uH)>>3)&uP|kk<<4)<<32
	df = 9
f:
	oZ = df + oU
	if oZ < ki {
		oS = oZ
		goto iV
	}
	o0 = oU
	hA = oZ
	goto iS
iW:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oV) & 255
	df = 1
	goto f
iX:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uC<<7&16256 | oW)
	df = 2
	goto f
iY:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(hz | oW<<7&16256)
	df = 3
	goto f
iZ:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(kj | hz<<7)
	df = 4
	goto f
i0:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oX|kj<<7) | base.I64_extend_i32_u(int32(uint32(hz)>>18))<<32
	df = 5
	goto f
i1:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(oY|oX<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kk)>>18))<<32
	df = 6
	goto f
i2:
	uL = 7
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uK&-266354561|oY<<(uint(uL)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kk)>>11))<<32
	df = uL
	goto f
i3:
	*(*int64)(unsafe.Add(a, uint32(de))) = base.I64_extend_i32_u(uN&-266354561|uO<<7) | base.I64_extend_i32_u(int32(uint32(kk)>>4))<<32
	df = 8
	goto f
iT:
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(c+hA))))
	fx = hA + base.B2i32(Hk == 0)
	goto iU
cb:
	m.StepsLeft = b - 1
	Fn2767(m, kl, 16978527, eL)
	a = m.M
	b = m.StepsLeft
	Hp = m.G1
	if Hp == 1 {
		l = kl
		n = eL
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 13
		goto a
	}
	goto cc
cd:
	Hr = base.B2i32(d == 0)
	if d == 0 {
		aA = Hr
		aB = eL
		aC = c
		aW = fk
		aD = eM
		aE = V
		aF = eN
		aG = bw
		aH = cX
		aI = cx
		aJ = ah
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = aj
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fl
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	Hs = *(*int32)(unsafe.Add(a, _consts[38]))
	km = base.B2i32(Hs == 0)
	goto ce
cf:
	if km != 0 {
		uW = km
		ko = eL
		goto cl
	}
	Hu = *(*int32)(unsafe.Add(a, _consts[39]))
	kn = Hu
	goto cg
ch:
	m.StepsLeft = b - 1
	Hw = m.T0[kn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Hx = m.G1
	if Hx == 1 {
		l = kn
		n = eL
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 14
		goto a
	}
	o1 = Hw
	goto ci
cj:
	Hz = 18703064
	uS = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = uS - o1
	HA = 18703100
	HB = *(*int32)(unsafe.Add(a, _consts[41]))
	uT = HB - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = uT
	uU = uT
	uV = uS
	goto ck
cm:
	HD = *(*int32)(unsafe.Add(a, _consts[42]))
	hC = HD
	goto cn
co:
	m.StepsLeft = b - 1
	m.T0[hC].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		l = hC
		n = ko
		o = i
		p = c
		J = fk
		q = eM
		r = V
		s = eN
		t = bw
		u = cX
		v = cx
		w = ah
		x = d
		y = f
		z = X
		A = aw
		B = aj
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fl
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 15
		goto a
	}
	goto cp
cr:
	ck = c + cx
	uZ = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	o4 = uZ & 255
	if 0 <= uZ {
		kr = o4
		hE = cX
		ks = ah
		goto C
	}
	u0 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+1)))
	u1 = u0 & 255
	if 0 <= u0 {
		goto i4
	}
	u2 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+2)))
	u3 = 0
	u4 = base.B2i32(u2 < u3)
	if u4 == u3 {
		goto i5
	}
	dg = h + 280
	o5 = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	if 0 <= o5 {
		goto i6
	}
	u6 = 255
	u7 = o5 & u6
	u8 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+1)))
	o6 = u8 & u6
	if 0 <= u8 {
		goto i7
	}
	u9 = int32(*(*int8)(unsafe.Add(a, uint32(ck)+2)))
	hD = (u9&127 | u7<<14) & 2080895
	if 0 <= u9 {
		goto i8
	}
	va = int32(*(*int8)(unsafe.Add(a, uint32(ck)+3)))
	kp = (o6<<14 | va&127) & 2080895
	if 0 <= va {
		goto i9
	}
	vb = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+4)))
	o7 = vb | hD<<14
	vc = base.I32_extend8_s(vb)
	if 0 <= vc {
		goto ja
	}
	vd = int32(*(*int8)(unsafe.Add(a, uint32(ck)+5)))
	o8 = vd&255 | kp<<14
	kq = kp | hD<<7
	if 0 <= vd {
		goto jb
	}
	ve = int32(*(*int8)(unsafe.Add(a, uint32(ck)+6)))
	vf = ve&255 | o7<<14
	if 0 <= ve {
		goto jc
	}
	vh = int32(*(*int8)(unsafe.Add(a, uint32(ck)+7)))
	vi = vh&255 | o8<<14
	vj = vf & 2080895
	if 0 <= vh {
		goto jd
	}
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+8)))
	vk = 15
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vi<<8&532709120|(HI|vj<<(uint(vk)%32))) | base.I64_extend_i32_u(int32(uint32(vc)>>3)&vk|kq<<4)<<32
	dh = 9
g:
	HJ = *(*int32)(unsafe.Add(a, uint32(h)+280))
	kr = HJ & 2147483647
	hE = dh
	ks = u4
C:
	vl = hE + cx
	Ed = base.I64_extend_i32_s(vl)
	kt = base.B2i32(b4 <= Ed)
	o9 = kr
	pa = hE
	pb = vl
	pc = ks
	pd = ck
	s8 = Ed
	goto cs
i4:
	kr = o4<<7&16256 | u1
	hE = 2
	ks = ah
	goto C
i5:
	u5 = u1 << 7 & 16256
	kr = u2 | (u5 | o4<<14&2080768)
	hE = 3
	ks = u5
	goto C
i6:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o5) & 255
	dh = 1
	goto g
i7:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(u7<<7&16256 | o6)
	dh = 2
	goto g
i8:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(hD | o6<<7&16256)
	dh = 3
	goto g
i9:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(kp | hD<<7)
	dh = 4
	goto g
ja:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o7|kp<<7) | base.I64_extend_i32_u(int32(uint32(hD)>>18))<<32
	dh = 5
	goto g
jb:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(o8|o7<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kq)>>18))<<32
	dh = 6
	goto g
jc:
	vg = 7
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vf&-266354561|o8<<(uint(vg)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kq)>>11))<<32
	dh = vg
	goto g
jd:
	*(*int64)(unsafe.Add(a, uint32(dg))) = base.I64_extend_i32_u(vi&-266354561|vj<<7) | base.I64_extend_i32_u(int32(uint32(kq)>>4))<<32
	dh = 8
	goto g
ct:
	vm = HK
	goto cu
cv:
	hF = o2
	pe = o3
	vn = kt
	d7 = o9
	vo = bw
	eO = pa
	d8 = pb
	di = pc
	eP = pd
	s9 = s8
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HL = m.G1
	if HL == 0 {
		goto jf
	}
	d9 = vn
	ea = vo
	fm = s9
jg:
	HM = m.G1
	if HM == 0 {
		goto jh
	}
	ku = hF
	eQ = pe
ji:
	HO = m.G1
	if base.B2i32(HO == 0)|base.B2i32(k == 16) != 0 {
		goto jj
	}
jk:
	HQ = m.G1
	if HQ == 0 {
		goto jl
	}
	kv = ku
jm:
	HT = m.G1
	if HT == 0 {
		goto jn
	}
	kw = kv
jo:
	HV = m.G1
	if base.B2i32(HV == 0)|base.B2i32(k == 17) != 0 {
		goto jp
	}
	pf = kw
jq:
	HY = m.G1
	if HY == 0 {
		goto jr
	}
	vt = pf
	vu = eQ
js:
	vv = vt
	kx = vu
jt:
	H2 = m.G1
	if H2 == 0 {
		goto ju
	}
	hG = vv
jv:
	H4 = m.G1
	if base.B2i32(H4 == 0)|base.B2i32(k == 18) != 0 {
		goto jw
	}
jx:
	H6 = m.G1
	if H6 == 0 {
		aA = hG
		aB = kx
		aC = c
		aW = b4
		aD = d9
		aE = V
		aF = d7
		aG = ea
		aH = eO
		aI = d8
		aJ = di
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = eP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fm
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	pg = hG
	ph = kx
jy:
	H7 = m.G1
	if H7 == 0 {
		goto jz
	}
	v8 = d9
	v9 = d7
	wa = ea
	wb = eO
	wc = d8
	wd = di
	we = eP
	Ef = fm
jA:
	hL = pg
	ps = ph
	wf = v8
	pt = v9
	hM = wa
	hN = wb
	eR = wc
	hO = wd
	hP = we
	g1 = Ef
	goto cw
jf:
	vp = int32(uint32(d7) >> 1)
	Ee = base.I64_extend_i32_u(vp)
	d9 = base.B2i32(Ee < b4-s9)
	ea = vp
	fm = Ee
	goto jg
jh:
	if d9 != 0 {
		pg = hF
		ph = pe
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(hF)+44)) = 267
	vq = *(*int32)(unsafe.Add(a, uint32(hF)))
	HN = *(*int32)(unsafe.Add(a, uint32(vq)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = HN
	ku = vq
	eQ = h + 224
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn2767(m, ku, 16978527, eQ)
	a = m.M
	b = m.StepsLeft
	HP = m.G1
	if HP == 1 {
		l = ku
		n = eQ
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 16
		goto a
	}
	goto jk
jl:
	HR = base.B2i32(d == 0)
	if d == 0 {
		aA = HR
		aB = eQ
		aC = c
		aW = b4
		aD = d9
		aE = V
		aF = d7
		aG = ea
		aH = eO
		aI = d8
		aJ = di
		aK = d
		aL = f
		aM = X
		aN = aw
		aO = eP
		aP = e
		aQ = Y
		aR = Z
		aS = aa
		aT = j
		aU = g
		aX = fm
		aY = U
		aZ = ab
		a0 = R
		a1 = S
		a2 = T
		goto b
	}
	HS = *(*int32)(unsafe.Add(a, _consts[38]))
	kv = base.B2i32(HS == 0)
	goto jm
jn:
	if kv != 0 {
		vv = kv
		kx = eQ
		goto jt
	}
	HU = *(*int32)(unsafe.Add(a, _consts[39]))
	kw = HU
	goto jo
jp:
	m.StepsLeft = b - 1
	HW = m.T0[kw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	HX = m.G1
	if HX == 1 {
		l = kw
		n = eQ
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 17
		goto a
	}
	pf = HW
	goto jq
jr:
	HZ = 18703064
	vr = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = vr - pf
	H0 = 18703100
	H1 = *(*int32)(unsafe.Add(a, _consts[41]))
	vs = H1 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = vs
	vt = vs
	vu = vr
	goto js
ju:
	H3 = *(*int32)(unsafe.Add(a, _consts[42]))
	hG = H3
	goto jv
jw:
	m.StepsLeft = b - 1
	m.T0[hG].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	H5 = m.G1
	if H5 == 1 {
		l = hG
		n = kx
		o = i
		p = c
		J = b4
		q = d9
		r = V
		s = d7
		t = ea
		u = eO
		v = d8
		w = di
		x = d
		y = f
		z = X
		A = aw
		B = eP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = fm
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 18
		goto a
	}
	goto jx
jz:
	ky = ea + d8
	dj = ky + c
	dk = h + 328
	pi = int32(*(*int8)(unsafe.Add(a, uint32(dj))))
	if 0 <= pi {
		goto jB
	}
	vw = 255
	vx = pi & vw
	vy = int32(*(*int8)(unsafe.Add(a, uint32(dj)+1)))
	pj = vy & vw
	if 0 <= vy {
		goto jC
	}
	vz = int32(*(*int8)(unsafe.Add(a, uint32(dj)+2)))
	hH = (vz&127 | vx<<14) & 2080895
	if 0 <= vz {
		goto jD
	}
	vA = int32(*(*int8)(unsafe.Add(a, uint32(dj)+3)))
	kz = (pj<<14 | vA&127) & 2080895
	if 0 <= vA {
		goto jE
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+4)))
	pk = vB | hH<<14
	vC = base.I32_extend8_s(vB)
	if 0 <= vC {
		goto jF
	}
	vD = int32(*(*int8)(unsafe.Add(a, uint32(dj)+5)))
	pl = vD&255 | kz<<14
	kA = kz | hH<<7
	if 0 <= vD {
		goto jG
	}
	vE = int32(*(*int8)(unsafe.Add(a, uint32(dj)+6)))
	vF = vE&255 | pk<<14
	if 0 <= vE {
		goto jH
	}
	vH = int32(*(*int8)(unsafe.Add(a, uint32(dj)+7)))
	vI = vH&255 | pl<<14
	vJ = vF & 2080895
	if 0 <= vH {
		goto jI
	}
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+8)))
	vK = 15
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vI<<8&532709120|(H8|vJ<<(uint(vK)%32))) | base.I64_extend_i32_u(int32(uint32(vC)>>3)&vK|kA<<4)<<32
	dl = 9
h:
	kB = dl + ky
	b9 = kB + c
	vL = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	pm = vL & 255
	if 0 <= vL {
		hJ = pm
		kE = 1
		hK = di
		goto D
	}
	vM = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	vN = vM & 255
	if 0 <= vM {
		goto jJ
	}
	vO = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	vP = 0
	vQ = base.B2i32(vO < vP)
	if vQ == vP {
		goto jK
	}
	dm = h + 280
	pn = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if 0 <= pn {
		goto jL
	}
	vS = 255
	vT = pn & vS
	vU = int32(*(*int8)(unsafe.Add(a, uint32(b9)+1)))
	po = vU & vS
	if 0 <= vU {
		goto jM
	}
	vV = int32(*(*int8)(unsafe.Add(a, uint32(b9)+2)))
	hI = (vV&127 | vT<<14) & 2080895
	if 0 <= vV {
		goto jN
	}
	vW = int32(*(*int8)(unsafe.Add(a, uint32(b9)+3)))
	kC = (po<<14 | vW&127) & 2080895
	if 0 <= vW {
		goto jO
	}
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+4)))
	pp = vX | hI<<14
	vY = base.I32_extend8_s(vX)
	if 0 <= vY {
		goto jP
	}
	vZ = int32(*(*int8)(unsafe.Add(a, uint32(b9)+5)))
	pq = vZ&255 | kC<<14
	kD = kC | hI<<7
	if 0 <= vZ {
		goto jQ
	}
	v0 = int32(*(*int8)(unsafe.Add(a, uint32(b9)+6)))
	v1 = v0&255 | pp<<14
	if 0 <= v0 {
		goto jR
	}
	v3 = int32(*(*int8)(unsafe.Add(a, uint32(b9)+7)))
	v4 = v3&255 | pq<<14
	v5 = v1 & 2080895
	if 0 <= v3 {
		goto jS
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+8)))
	v6 = 15
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v4<<8&532709120|(H9|v5<<(uint(v6)%32))) | base.I64_extend_i32_u(int32(uint32(vY)>>3)&v6|kD<<4)<<32
	dn = 9
i:
	Ia = *(*int32)(unsafe.Add(a, uint32(h)+280))
	hJ = Ia & 2147483647
	kE = dn
	hK = vQ
D:
	pr = kB + kE
	n2 = base.I64_extend_i32_s(pr)
	v7 = base.B2i32(n2 < b4)
	if n2 < b4 {
		hF = pg
		pe = ph
		vn = v7
		d7 = hJ
		vo = ky
		eO = kB
		d8 = pr
		di = hK
		eP = b9
		s9 = n2
		goto je
	}
	v8 = v7
	v9 = hJ
	wa = ky
	wb = kB
	wc = pr
	wd = hK
	we = b9
	Ef = n2
	goto jA
jB:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pi) & 255
	dl = 1
	goto h
jC:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vx<<7&16256 | pj)
	dl = 2
	goto h
jD:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(hH | pj<<7&16256)
	dl = 3
	goto h
jE:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(kz | hH<<7)
	dl = 4
	goto h
jF:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pk|kz<<7) | base.I64_extend_i32_u(int32(uint32(hH)>>18))<<32
	dl = 5
	goto h
jG:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(pl|pk<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kA)>>18))<<32
	dl = 6
	goto h
jH:
	vG = 7
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vF&-266354561|pl<<(uint(vG)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kA)>>11))<<32
	dl = vG
	goto h
jI:
	*(*int64)(unsafe.Add(a, uint32(dk))) = base.I64_extend_i32_u(vI&-266354561|vJ<<7) | base.I64_extend_i32_u(int32(uint32(kA)>>4))<<32
	dl = 8
	goto h
jJ:
	hJ = pm<<7&16256 | vN
	kE = 2
	hK = di
	goto D
jK:
	vR = vN << 7 & 16256
	hJ = vO | (vR | pm<<14&2080768)
	kE = 3
	hK = vR
	goto D
jL:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pn) & 255
	dn = 1
	goto i
jM:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(vT<<7&16256 | po)
	dn = 2
	goto i
jN:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(hI | po<<7&16256)
	dn = 3
	goto i
jO:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(kC | hI<<7)
	dn = 4
	goto i
jP:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pp|kC<<7) | base.I64_extend_i32_u(int32(uint32(hI)>>18))<<32
	dn = 5
	goto i
jQ:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(pq|pp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kD)>>18))<<32
	dn = 6
	goto i
jR:
	v2 = 7
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v1&-266354561|pq<<(uint(v2)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(kD)>>11))<<32
	dn = v2
	goto i
jS:
	*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_extend_i32_u(v4&-266354561|v5<<7) | base.I64_extend_i32_u(int32(uint32(kD)>>4))<<32
	dn = 8
	goto i
cx:
	kF = wf
	goto cy
cz:
	if kF == 0 {
		goto jT
	}
	wh = kF
	wi = pt
jU:
	*(*int32)(unsafe.Add(a, uint32(hL)+44)) = 267
	wj = *(*int32)(unsafe.Add(a, uint32(hL)))
	Id = *(*int32)(unsafe.Add(a, uint32(wj)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Id
	fy = wj
	fz = h + 16
	hQ = wh
	hR = wi
	goto cA
jT:
	kG = *(*int32)(unsafe.Add(a, uint32(e)+96))
	wg = base.B2i32(0 <= kG)
	if 0 <= kG {
		wk = hL
		wl = ps
		wm = wg
		kH = kG
		goto cF
	}
	wh = wg
	wi = kG
	goto jU
cB:
	m.StepsLeft = b - 1
	Fn2767(m, fy, 16978527, fz)
	a = m.M
	b = m.StepsLeft
	If = m.G1
	if If == 1 {
		l = fy
		n = fz
		o = i
		p = c
		J = b4
		q = hQ
		r = V
		s = hR
		t = hM
		u = hN
		v = eR
		w = hO
		x = d
		y = f
		z = X
		A = aw
		B = hP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = g1
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 19
		goto a
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1590(m, d)
	a = m.M
	b = m.StepsLeft
	Ih = m.G1
	if Ih == 1 {
		l = fy
		n = fz
		o = i
		p = c
		J = b4
		q = hQ
		r = V
		s = hR
		t = hM
		u = hN
		v = eR
		w = hO
		x = d
		y = f
		z = X
		A = aw
		B = hP
		C = e
		D = Y
		E = Z
		F = aa
		G = j
		H = g
		K = g1
		L = U
		N = ab
		O = R
		P = S
		Q = T
		I = 20
		goto a
	}
	goto cE
cG:
	wn = kH + eR
	if kH < f-eR {
		goto jV
	}
	wo = f
jW:
	wp = wn
	wq = wo
	goto cH
jV:
	wo = wn
	goto jW
cI:
	hW = pu
	goto cJ
cK:
	if hW != 0 {
		Im = *(*int32)(unsafe.Add(a, uint32(ae)+44))
		kI = base.B2i32(Im == 0)
		goto cL
	}
	cs = jE
	ye = hW
	yf = hS
	iv = hT
	cJ = hU
	af = hV
	iw = X
	ix = aw
	fN = 0
	iy = Y
	qn = Z
	ad = aa
	bC = jF
	bD = ab
	goto eu
cM:
	if kI != 0 {
		Io = *(*int32)(unsafe.Add(a, uint32(e)))
		Ip = *(*int32)(unsafe.Add(a, uint32(ae)))
		Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+68))
		wr = 1
		ws = aw + wr
		Eg = base.I64_extend_i32_s(ws)
		wt = Io
		wu = ws
		bs = Iq
		cY = wr
		goto cN
	}
	jJ = jE
	ik = hW
	il = hS
	im = hT
	in = kI
	io = hV
	ip = X
	iq = aw
	ir = 1
	is = Y
	it = Z
	iu = aa
	jK = jF
	jL = ab
	goto x
cP:
	tb = int64(*(*int32)(unsafe.Add(a, uint32(eb)+8)))
	Is = base.B2i32(tb < c6)
	if tb < c6 {
		jJ = c6
		ik = eb
		il = kJ
		im = hX
		in = Is
		io = hY
		ip = bs
		iq = ec
		ir = cY
		is = ed
		it = cZ
		iu = ee
		jK = tb
		jL = ta
		goto x
	}
	ww = *(*int32)(unsafe.Add(a, uint32(eb)))
	Ei = base.I64_extend_i32_u(ww)
	pw = ww
	g2 = Ei<<37 + c6
	ba = Ei
	goto cQ
cR:
	m.StepsLeft = b - 1
	Iu = Fn2829(m, ae, g2)
	a = m.M
	b = m.StepsLeft
	Iv = m.G1
	if Iv == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = c6
		q = eb
		r = V
		s = kJ
		t = W
		u = hX
		v = pw
		w = hY
		x = d
		y = f
		z = bs
		A = ec
		B = cY
		C = e
		D = ed
		E = cZ
		F = ee
		G = j
		H = g
		K = g2
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 21
		goto a
	}
	al = Iu
	goto cS
cT:
	Ix = base.B2i32(al == 0)
	if al == 0 {
		jJ = c6
		ik = eb
		il = Ix
		im = hX
		in = al
		io = hY
		ip = bs
		iq = ec
		ir = cY
		is = ed
		it = cZ
		iu = ee
		jK = g2
		jL = ba
		goto x
	}
	wx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if wx <= 3 {
		goto jX
	}
	wy = *(*int32)(unsafe.Add(a, uint32(al)))
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(wy)+2)))
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(wy)+3)))
	wz = Iz<<8 | IA
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = wz
	px = wz
jY:
	hZ = px
	ca = wx
	kK = base.B2i32(px < 4)
	goto cU
jX:
	Iy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	px = Iy
	goto jY
cV:
	if kK == 0 {
		goto jZ
	}
	wB = kK
j0:
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	wC = *(*int32)(unsafe.Add(a, uint32(ae)))
	IC = *(*int32)(unsafe.Add(a, uint32(wC)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = IC
	Ej = ba << 37
	Ek = Ej + c6
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = Ek
	jG = Ek
	kL = h + 176
	fA = wC
	h0 = wB
	jH = Ej
	goto cW
jZ:
	wA = base.B2i32(hZ <= ca)
	if hZ <= ca {
		ev = c6
		eS = eb
		eT = hZ
		wE = wA
		d5 = g2
		goto c0
	}
	wB = wA
	goto j0
cX:
	m.StepsLeft = b - 1
	Fn2767(m, fA, 16978558, kL)
	a = m.M
	b = m.StepsLeft
	IE = m.G1
	if IE == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = jG
		q = kL
		r = V
		s = fA
		t = W
		u = ca
		v = al
		w = h0
		x = d
		y = f
		z = bs
		A = ec
		B = cY
		C = e
		D = ed
		E = cZ
		F = ee
		G = j
		H = g
		K = jH
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 22
		goto a
	}
	goto cY
cZ:
	wD = 1
	py = *(*int32)(unsafe.Add(a, _consts[38]))
	if py != 0 {
		te = jG
		ya = py
		qc = fA
		qd = ca
		qe = h0
		qf = bs
		qg = ec
		qh = wD
		qi = ed
		qj = cZ
		qk = ee
		tf = jH
		goto eh
	}
	n5 = jG
	qm = py
	lh = fA
	li = ca
	lj = h0
	lk = bs
	ll = ec
	lm = wD
	ln = ed
	lo = cZ
	lp = ee
	n6 = jH
	goto W
c1:
	wF = *(*int32)(unsafe.Add(a, uint32(al)))
	wG = int32(*(*uint16)(unsafe.Add(a, uint32(wF))))
	wH = 8
	wI = wG << (uint(wH) % 32)
	wJ = wI | int32(uint32(wG)>>(uint(wH)%32))
	kM = base.B2i32(wJ&65535 == 0)
	kN = wJ
	ar = wF
	h1 = wI
	goto c2
c3:
	if kM == 0 {
		goto j1
	}
	II = base.B2i32(ca <= eT)
	if ca <= eT {
		w0 = II
		w1 = kN
		w2 = cZ
		w3 = h1
		goto ac
	}
	cy = eT + ar
	pz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	pA = pz & 255
	if 0 <= pz {
		eU = pA
		h3 = pz
		h4 = h1
		goto E
	}
	pB = int32(*(*int8)(unsafe.Add(a, uint32(cy)+1)))
	kO = pB & 255
	if 0 <= pB {
		goto j2
	}
	kP = int32(*(*int8)(unsafe.Add(a, uint32(cy)+2)))
	if 0 <= kP {
		goto j3
	}
	do = h + 280
	pC = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	if 0 <= pC {
		goto j4
	}
	wL = 255
	wM = pC & wL
	wN = int32(*(*int8)(unsafe.Add(a, uint32(cy)+1)))
	pD = wN & wL
	if 0 <= wN {
		goto j5
	}
	wO = int32(*(*int8)(unsafe.Add(a, uint32(cy)+2)))
	h2 = (wO&127 | wM<<14) & 2080895
	if 0 <= wO {
		goto j6
	}
	wP = int32(*(*int8)(unsafe.Add(a, uint32(cy)+3)))
	kQ = (pD<<14 | wP&127) & 2080895
	if 0 <= wP {
		goto j7
	}
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+4)))
	pE = wQ | h2<<14
	wR = base.I32_extend8_s(wQ)
	if 0 <= wR {
		goto j8
	}
	wS = int32(*(*int8)(unsafe.Add(a, uint32(cy)+5)))
	pF = wS&255 | kQ<<14
	kR = kQ | h2<<7
	if 0 <= wS {
		goto j9
	}
	wT = int32(*(*int8)(unsafe.Add(a, uint32(cy)+6)))
	wU = wT&255 | pE<<14
	if 0 <= wT {
		goto ka
	}
	wV = int32(*(*int8)(unsafe.Add(a, uint32(cy)+7)))
	wW = wV&255 | pF<<14
	wX = wU & 2080895
	if 0 <= wV {
		goto kb
	}
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	wY = 15
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wW<<8&532709120|(IJ|wX<<(uint(wY)%32))) | base.I64_extend_i32_u(int32(uint32(wR)>>3)&wY|kR<<4)<<32
j:
	IK = *(*int32)(unsafe.Add(a, uint32(h)+280))
	eU = IK & 2147483647
	h3 = kP
	h4 = kO
E:
	wZ = base.B2i32(eU == 0)
	if eU == 0 {
		w0 = wZ
		w1 = eU
		w2 = h3
		w3 = h4
		goto ac
	}
	fC = eT
	cb = ca
	fD = wZ
	bt = eU
	cH = 1
	fE = h3
	eZ = h4
	goto U
j1:
	fC = eT
	cb = ca
	fD = kM
	bt = kN & 65535
	cH = 0
	fE = cZ
	eZ = h1
	goto U
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+280)) = 67108864
	kS = base.B2i32(bs == 1)
	eV = w0
	eW = w1
	eX = w2
	eY = w3
	goto c4
j2:
	eU = kO | pA<<7&16256
	h3 = pB
	h4 = kO
	goto E
j3:
	wK = kO << 7 & 16256
	eU = kP | (wK | pA<<14&2080768)
	h3 = kP
	h4 = wK
	goto E
j4:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pC) & 255
	goto j
j5:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wM<<7&16256 | pD)
	goto j
j6:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(h2 | pD<<7&16256)
	goto j
j7:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(kQ | h2<<7)
	goto j
j8:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pE|kQ<<7) | base.I64_extend_i32_u(int32(uint32(h2)>>18))<<32
	goto j
j9:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(pF|pE<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kR)>>18))<<32
	goto j
ka:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wU&-266354561|pF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(kR)>>11))<<32
	goto j
kb:
	*(*int64)(unsafe.Add(a, uint32(do))) = base.I64_extend_i32_u(wW&-266354561|wX<<7) | base.I64_extend_i32_u(int32(uint32(kR)>>4))<<32
	goto j
c5:
	if kS != 0 {
		w4 = kS
		goto c9
	}
	kT = h + 280
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2791(m, ae, d5, kT, 4)
	a = m.M
	b = m.StepsLeft
	IN = m.G1
	if IN == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = kT
		t = W
		u = ca
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 23
		goto a
	}
	goto c8
da:
	IP = *(*int32)(unsafe.Add(a, _consts[38]))
	kU = base.B2i32(IP == 0)
	goto db
dc:
	if kU != 0 {
		w9 = kU
		h5 = ca
		goto di
	}
	IR = *(*int32)(unsafe.Add(a, _consts[39]))
	kV = IR
	goto dd
de:
	m.StepsLeft = b - 1
	IT = m.T0[kV].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	IU = m.G1
	if IU == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = kV
		t = W
		u = ca
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 24
		goto a
	}
	pG = IT
	goto df
dg:
	IW = 18703064
	w5 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = w5 - pG
	IX = 18703100
	IY = *(*int32)(unsafe.Add(a, _consts[41]))
	w6 = IY - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = w6
	w7 = w6
	w8 = w5
	goto dh
dj:
	I0 = *(*int32)(unsafe.Add(a, _consts[42]))
	fB = I0
	goto dk
dl:
	m.StepsLeft = b - 1
	m.T0[fB].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	I2 = m.G1
	if I2 == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = ev
		q = eS
		r = V
		s = fB
		t = W
		u = h5
		v = al
		w = eV
		x = d
		y = f
		z = bs
		A = eW
		B = cY
		C = e
		D = ar
		E = eX
		F = eY
		G = j
		H = g
		K = d5
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 25
		goto a
	}
	goto dm
dn:
	El = ev + 1
	xa = *(*int32)(unsafe.Add(a, uint32(i)))
	xb = base.B2i32(xa == 0)
	if xa == 0 {
		c6 = El
		eb = eS
		kJ = fB
		hX = h5
		wv = xb
		hY = eV
		ec = eW
		ed = ar
		cZ = eX
		ee = eY
		Eh = d5
		ta = ba
		goto cO
	}
	jJ = El
	ik = eS
	il = fB
	im = h5
	in = xb
	io = eV
	ip = bs
	iq = eW
	ir = cY
	is = ar
	it = eX
	iu = eY
	jK = d5
	jL = ba
	goto x
do:
	kW = eS
	goto dp
dq:
	if kW != 0 {
		fn = ev
		fM = kW
		e2 = fC
		e3 = cb
		e4 = fD
		e5 = bs
		e6 = fE
		e7 = eZ
		fo = d5
		goto u
	}
	Em = ba << 37
	bB = Em + ev
	pH = base.B2i32(uint32(fC) <= uint32(bt))
	c7 = Em
	goto dr
ds:
	if pH == 0 {
		goto kc
	}
kd:
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	xc = *(*int32)(unsafe.Add(a, uint32(ae)))
	I8 = *(*int32)(unsafe.Add(a, uint32(xc)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+200)) = I8
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = bB
	h6 = h + 192
	h7 = xc
	goto dt
kc:
	I7 = base.B2i32(3 < uint32(bt))
	if 3 < uint32(bt) {
		xd = I7
		fF = fC
		goto dw
	}
	goto kd
du:
	m.StepsLeft = b - 1
	Fn2767(m, h7, 16978558, h6)
	a = m.M
	b = m.StepsLeft
	Ja = m.G1
	if Ja == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = h6
		r = V
		s = h7
		t = W
		u = cb
		v = al
		w = fD
		x = d
		y = f
		z = bs
		A = bt
		B = cH
		C = e
		D = ar
		E = fE
		F = eZ
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 26
		goto a
	}
	goto dv
dx:
	xe = 0
	pI = xe
	kX = base.B2i32(uint32(cb) <= uint32(fF))
	pJ = xe
	cl = bt - 4
	goto dy
dz:
	if kX != 0 {
		e1 = pI
		p6 = fF
		p7 = cb
		fJ = kX
		c0 = pJ
		lb = eZ
		g3 = c7
		goto V
	}
	cz = fF + ar
	pK = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	pL = pK & 255
	if 0 <= pK {
		h9 = pL
		k1 = pK
		k2 = 1
		goto F
	}
	pM = int32(*(*int8)(unsafe.Add(a, uint32(cz)+1)))
	xf = pM & 255
	if 0 <= pM {
		goto ke
	}
	kY = int32(*(*int8)(unsafe.Add(a, uint32(cz)+2)))
	if 0 <= kY {
		goto kf
	}
	dp = h + 280
	pN = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	if 0 <= pN {
		goto kg
	}
	xg = 255
	xh = pN & xg
	xi = int32(*(*int8)(unsafe.Add(a, uint32(cz)+1)))
	pO = xi & xg
	if 0 <= xi {
		goto kh
	}
	xj = int32(*(*int8)(unsafe.Add(a, uint32(cz)+2)))
	h8 = (xj&127 | xh<<14) & 2080895
	if 0 <= xj {
		goto ki
	}
	xk = int32(*(*int8)(unsafe.Add(a, uint32(cz)+3)))
	kZ = (pO<<14 | xk&127) & 2080895
	if 0 <= xk {
		goto kj
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+4)))
	pP = xl | h8<<14
	xm = base.I32_extend8_s(xl)
	if 0 <= xm {
		goto kk
	}
	xn = int32(*(*int8)(unsafe.Add(a, uint32(cz)+5)))
	pQ = xn&255 | kZ<<14
	k0 = kZ | h8<<7
	if 0 <= xn {
		goto kl
	}
	xo = int32(*(*int8)(unsafe.Add(a, uint32(cz)+6)))
	xp = xo&255 | pP<<14
	if 0 <= xo {
		goto km
	}
	xr = int32(*(*int8)(unsafe.Add(a, uint32(cz)+7)))
	xs = xr&255 | pQ<<14
	xt = xp & 2080895
	if 0 <= xr {
		goto kn
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+8)))
	xu = 15
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xs<<8&532709120|(Je|xt<<(uint(xu)%32))) | base.I64_extend_i32_u(int32(uint32(xm)>>3)&xu|k0<<4)<<32
	dq = 9
k:
	Jf = *(*int32)(unsafe.Add(a, uint32(h)+280))
	h9 = Jf & 2147483647
	k1 = kY
	k2 = dq
F:
	pR = h9
	fG = base.B2i32(uint32(bt) <= uint32(h9))
	ef = k1
	cI = k2
	goto dA
ke:
	h9 = xf | pL<<7&16256
	k1 = pM
	k2 = 2
	goto F
kf:
	h9 = kY | (pL<<14&2080768 | xf<<7&16256)
	k1 = kY
	k2 = 3
	goto F
kg:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pN) & 255
	dq = 1
	goto k
kh:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xh<<7&16256 | pO)
	dq = 2
	goto k
ki:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(h8 | pO<<7&16256)
	dq = 3
	goto k
kj:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(kZ | h8<<7)
	dq = 4
	goto k
kk:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pP|kZ<<7) | base.I64_extend_i32_u(int32(uint32(h8)>>18))<<32
	dq = 5
	goto k
kl:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(pQ|pP<<7&266354560) | base.I64_extend_i32_u(int32(uint32(k0)>>18))<<32
	dq = 6
	goto k
km:
	xq = 7
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xp&-266354561|pQ<<(uint(xq)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(k0)>>11))<<32
	dq = xq
	goto k
kn:
	*(*int64)(unsafe.Add(a, uint32(dp))) = base.I64_extend_i32_u(xs&-266354561|xt<<7) | base.I64_extend_i32_u(int32(uint32(k0)>>4))<<32
	dq = 8
	goto k
dB:
	if fG != 0 {
		e0 = pR
		eg = fF
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	xv = *(*int32)(unsafe.Add(a, uint32(ae)))
	Jh = *(*int32)(unsafe.Add(a, uint32(xv)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+216)) = Jh
	*(*int64)(unsafe.Add(a, uint32(h)+208)) = bB
	ia = h + 208
	ib = xv
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn2767(m, ib, 16978558, ia)
	a = m.M
	b = m.StepsLeft
	Jj = m.G1
	if Jj == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = ia
		r = V
		s = ib
		t = W
		u = cb
		v = al
		w = fG
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 27
		goto a
	}
	goto dE
dG:
	Jm = *(*int32)(unsafe.Add(a, uint32(i)))
	if Jm != 0 {
		fn = bB
		fM = e0
		e2 = eg
		e3 = cb
		e4 = fG
		e5 = ef
		e6 = cl
		e7 = cI
		fo = c7
		goto u
	}
	Jn = *(*int32)(unsafe.Add(a, _consts[43]))
	ic = Jn
	goto dH
dI:
	xw = Jo
	goto dJ
dK:
	Jp = m.G1
	if base.B2i32(Jp == 0)|base.B2i32(k == 28) != 0 {
		goto ko
	}
	k3 = ic
kp:
	Js = m.G1
	if k3 != 0 {
		goto kq
	}
	xx = 1
kr:
	if xx == 0 {
		pS = cb
		pT = k3
		pU = ef
		tc = c7
		goto dT
	}
	k4 = k3
	goto dL
ko:
	m.StepsLeft = b - 1
	Jq = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	Jr = m.G1
	if Jr == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = e0
		r = V
		s = eg
		t = W
		u = cb
		v = al
		w = ic
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = c7
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 28
		goto a
	}
	k3 = Jq
	goto kp
kq:
	xx = Js
	goto kr
dM:
	xy = cb - eg + 2
	k5 = xy
	jI = base.I64_extend_i32_s(xy)
	goto dN
dO:
	m.StepsLeft = b - 1
	Jv = Fn1588(m, jI)
	a = m.M
	b = m.StepsLeft
	Jw = m.G1
	if Jw == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = e0
		r = V
		s = eg
		t = W
		u = k5
		v = al
		w = k4
		x = d
		y = f
		z = ef
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = cI
		G = j
		H = g
		K = jI
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 29
		goto a
	}
	k6 = Jv
	goto dP
dQ:
	xz = Jx
	goto dR
dU:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	fn = bB
	fM = e0
	e2 = eg
	e3 = pS
	e4 = pT
	e5 = pU
	e6 = cl
	e7 = cI
	fo = tc
	goto u
dV:
	if k7 != 0 {
		goto ks
	}
kt:
	id = eg + cI
	fH = e0 - cl
	if uint32(fH) <= 127 {
		goto ku
	}
	if uint32(fH) <= 16383 {
		goto kv
	}
	c8 = base.I64_extend_i32_s(fH)
	if uint64(c8) <= 72057594037927935 {
		goto kw
	}
	*(*uint8)(unsafe.Add(a, uint32(bg)+8)) = uint8(c8)
	p3 = base.I32_wrap_i64(c8)
	eh = 128
	JL = int32(uint32(p3)>>8) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+7)) = uint8(JL)
	JM = int32(uint32(p3)>>15) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+6)) = uint8(JM)
	JN = int32(uint32(p3)>>22) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+5)) = uint8(JN)
	JO = base.I32_wrap_i64(int64(uint64(c8)>>29)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+4)) = uint8(JO)
	JP = base.I32_wrap_i64(int64(uint64(c8)>>36)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+3)) = uint8(JP)
	JQ = base.I32_wrap_i64(int64(uint64(c8)>>43)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+2)) = uint8(JQ)
	JR = base.I32_wrap_i64(int64(uint64(c8)>>50)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg)+1)) = uint8(JR)
	JS = base.I32_wrap_i64(int64(uint64(c8)>>57)) | eh
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(JS)
	xK = 9
kx:
	n4 = c8
	ih = xK
ad:
	p4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if p4 <= id {
		e1 = ih
		p6 = id
		p7 = p4
		fJ = pV
		c0 = bg
		lb = cI
		g3 = n4
		goto V
	}
	p5 = p4 - id
	if p5 != 0 {
		goto ky
	}
	xM = cI
kz:
	xN = ih - id
	JT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	xO = xN + JT
	xP = xN
	xQ = p5
	xR = xM
	Eo = n4
	goto dW
ks:
	base.MemoryFill(m, bg, int32(0), k7)
	goto kt
ku:
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(fH)
	n4 = n3
	ih = 1
	goto ad
kv:
	JA = fH & 127
	*(*uint8)(unsafe.Add(a, uint32(bg)+1)) = uint8(JA)
	JB = int32(uint32(fH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(JB)
	n4 = n3
	ih = 2
	goto ad
kw:
	JC = m.G0
	ie = JC - 16
	td = c8
	ig = 1
	pW = ie + 3
	k8 = 0
kA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JD = base.I32_wrap_i64(td) | 128
	*(*uint8)(unsafe.Add(a, uint32(k8+(ie+6)))) = uint8(JD)
	pX = 1
	pY = k8 + pX
	En = int64(uint64(td) >> 7)
	if En != 0 {
		td = En
		ig = ig + pX
		pW = pW + pX
		k8 = pY
		goto kA
	}
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+6)))
	JF = JE & 127
	*(*uint8)(unsafe.Add(a, uint32(ie)+6)) = uint8(JF)
	xA = ig & 3
	xB = 0
	if 4 <= uint32(ig) {
		goto kB
	}
	xG = k8
	xH = xB
kC:
	p0 = bg + xH
	p1 = ie + 6 + xG
	xI = xA
kD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(p1))))
	*(*uint8)(unsafe.Add(a, uint32(p0))) = uint8(JK)
	p2 = 1
	xJ = xI - p2
	if xJ != 0 {
		p0 = p0 + p2
		p1 = p1 - p2
		xI = xJ
		goto kD
	}
kE:
	xK = pY
	goto kx
kB:
	fI = pW
	pZ = xB
kF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k9 = bg + pZ
	xC = 3
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xC))))
	*(*uint8)(unsafe.Add(a, uint32(k9))) = uint8(JG)
	xD = 1
	xE = 2
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xE))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xD))) = uint8(JH)
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(fI+xD))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xE))) = uint8(JI)
	JJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	*(*uint8)(unsafe.Add(a, uint32(k9+xC))) = uint8(JJ)
	xF = 4
	la = pZ + xF
	if ig&-4 != la {
		fI = fI - xF
		pZ = la
		goto kF
	}
	if xA == 0 {
		goto kE
	}
	xG = la ^ -1 + pY
	xH = la
	goto kC
ky:
	xL = ih + bg
	base.MemoryCopy(m, xL, id+ar, p5)
	xM = xL
	goto kz
dX:
	JV = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fK = JV - cl
	xS = fK - 4
	if xS != 0 {
		goto kG
	}
	xU = lb
kH:
	xV = 8
	JW = fK<<(uint(xV)%32) | int32(uint32(fK&65280)>>(uint(xV)%32))
	*(*uint16)(unsafe.Add(a, uint32(ar)+2)) = uint16(JW)
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if JX|JY != 0 {
		goto kI
	}
kJ:
	xW = 0
	xX = base.B2i32(e1 <= xW)
	if xX == xW {
		goto kK
	}
	x2 = fK
	x3 = xX
kL:
	lc = base.B2i32(c0 == 0)
	fL = x2
	ii = x3
	ij = xU
	goto dY
kG:
	xT = ar + 4
	base.MemoryCopy(m, xT, bt+ar, xS)
	xU = xT
	goto kH
kI:
	JZ = 1024
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(JZ)
	goto kJ
kK:
	xY = 0
	xZ = base.B2i32(e1 == xY)
	if xZ == xY {
		goto kM
	}
	x1 = xZ
kN:
	x2 = e1 + fK
	x3 = x1
	goto kL
kM:
	x0 = fK + ar
	base.MemoryCopy(m, x0, c0, e1)
	x1 = x0
	goto kN
dZ:
	if lc != 0 {
		qa = lc
		qb = ii
		goto ec
	}
	J1 = *(*int32)(unsafe.Add(a, _consts[38]))
	ld = base.B2i32(J1 == 0)
	goto d0
d1:
	if ld != 0 {
		x6 = ld
		p9 = ii
		goto d7
	}
	J3 = *(*int32)(unsafe.Add(a, _consts[39]))
	le = J3
	goto d2
d3:
	m.StepsLeft = b - 1
	J5 = m.T0[le].(func(*base.Module, int32) int32)(m, c0)
	a = m.M
	b = m.StepsLeft
	J6 = m.G1
	if J6 == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = le
		r = V
		s = fL
		t = W
		u = ii
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 30
		goto a
	}
	p8 = J5
	goto d4
d5:
	J8 = 18703064
	J9 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = J9 - p8
	Ka = 18703100
	Kb = *(*int32)(unsafe.Add(a, _consts[41]))
	x4 = Kb - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = x4
	x5 = x4
	goto d6
d8:
	Kd = *(*int32)(unsafe.Add(a, _consts[42]))
	lf = Kd
	goto d9
ea:
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, c0)
	a = m.M
	b = m.StepsLeft
	Kf = m.G1
	if Kf == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = lf
		r = V
		s = fL
		t = W
		u = p9
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 31
		goto a
	}
	goto eb
ed:
	m.StepsLeft = b - 1
	Fn2791(m, ae, bB, ar, fL)
	a = m.M
	b = m.StepsLeft
	Kh = m.G1
	if Kh == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = bB
		q = qa
		r = V
		s = fL
		t = W
		u = qb
		v = al
		w = fJ
		x = d
		y = f
		z = c0
		A = bt
		B = cH
		C = e
		D = ar
		E = cl
		F = ij
		G = j
		H = g
		K = g3
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 32
		goto a
	}
	goto ee
ef:
	x7 = *(*int32)(unsafe.Add(a, _consts[38]))
	x8 = base.B2i32(x7 == 0)
	if x7 == 0 {
		n5 = fn
		qm = x8
		lh = e2
		li = e3
		lj = e4
		lk = e5
		ll = bt
		lm = cH
		ln = ar
		lo = e6
		lp = e7
		n6 = fo
		goto W
	}
	x9 = x8
	goto eg
ei:
	Kk = *(*int32)(unsafe.Add(a, _consts[39]))
	lg = Kk
	goto ej
ek:
	m.StepsLeft = b - 1
	Km = m.T0[lg].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	Kn = m.G1
	if Kn == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = te
		q = lg
		r = V
		s = qc
		t = W
		u = qd
		v = al
		w = qe
		x = d
		y = f
		z = qf
		A = qg
		B = qh
		C = e
		D = qi
		E = qj
		F = qk
		G = j
		H = g
		K = tf
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 33
		goto a
	}
	ql = Km
	goto el
em:
	Kp = 18703064
	Kq = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = Kq - ql
	Kr = 18703100
	Ks = *(*int32)(unsafe.Add(a, _consts[41]))
	yb = Ks - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = yb
	yc = yb
	goto en
eo:
	Ku = *(*int32)(unsafe.Add(a, _consts[42]))
	lq = Ku
	goto ep
eq:
	m.StepsLeft = b - 1
	m.T0[lq].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	Kw = m.G1
	if Kw == 1 {
		l = ae
		n = ax
		o = i
		p = c
		J = n5
		q = lq
		r = V
		s = lh
		t = W
		u = li
		v = al
		w = lj
		x = d
		y = f
		z = lk
		A = ll
		B = lm
		C = e
		D = ln
		E = lo
		F = lp
		G = j
		H = g
		K = n6
		L = U
		N = ba
		O = R
		P = S
		Q = T
		I = 34
		goto a
	}
	goto er
es:
	yd = in
	goto et
ev:
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	qo = Kz
	goto ew
ex:
	if qo == 0 {
		goto kO
	}
	qz = iv
	yD = iw
	yE = ix
	yF = fN
	yG = iy
	yH = qn
kP:
	cc = c + W
	cg = *(*int64)(unsafe.Add(a, uint32(h)+328))
	if uint64(cg) <= 127 {
		goto kQ
	}
	if uint64(cg) <= 16383 {
		goto kR
	}
	if uint64(cg) <= 72057594037927935 {
		goto kS
	}
	*(*uint8)(unsafe.Add(a, uint32(cc)+8)) = uint8(cg)
	qI = base.I32_wrap_i64(cg)
	ei = 128
	KT = int32(uint32(qI)>>8) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+7)) = uint8(KT)
	KU = int32(uint32(qI)>>15) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+6)) = uint8(KU)
	KV = int32(uint32(qI)>>22) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+5)) = uint8(KV)
	KW = base.I32_wrap_i64(int64(uint64(cg)>>29)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+4)) = uint8(KW)
	KX = base.I32_wrap_i64(int64(uint64(cg)>>36)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+3)) = uint8(KX)
	KY = base.I32_wrap_i64(int64(uint64(cg)>>43)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+2)) = uint8(KY)
	KZ = base.I32_wrap_i64(int64(uint64(cg)>>50)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc)+1)) = uint8(KZ)
	K0 = base.I32_wrap_i64(int64(uint64(cg)>>57)) | ei
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(K0)
	yS = 9
kT:
	qJ = qz
	qK = yS
ae:
	qL = qK + W
	yT = qL + c
	yU = 1
	*(*uint8)(unsafe.Add(a, uint32(yT))) = uint8(base.B2i32(V != yU))
	cr = ae
	cQ = ax
	bF = cg
	dZ = yT
	bk = qL + yU
	bv = 0
	c4 = qL
	b2 = qJ
	bn = cJ
	a3 = af
	a4 = yD
	a5 = yE
	a6 = yF
	a7 = yG
	a8 = yH
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
af:
	yW = 0
	if cJ == f {
		goto kU
	}
	c1 = c + cJ
	du = h + 280
	qN = int32(*(*int8)(unsafe.Add(a, uint32(c1))))
	if 0 <= qN {
		goto kV
	}
	yX = 255
	yY = qN & yX
	yZ = int32(*(*int8)(unsafe.Add(a, uint32(c1)+1)))
	qO = yZ & yX
	if 0 <= yZ {
		goto kW
	}
	y0 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+2)))
	iE = (y0&127 | yY<<14) & 2080895
	if 0 <= y0 {
		goto kX
	}
	y1 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+3)))
	lA = (qO<<14 | y1&127) & 2080895
	if 0 <= y1 {
		goto kY
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+4)))
	qP = y2 | iE<<14
	y3 = base.I32_extend8_s(y2)
	if 0 <= y3 {
		goto kZ
	}
	y4 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+5)))
	qQ = y4&255 | lA<<14
	lB = lA | iE<<7
	if 0 <= y4 {
		goto k0
	}
	y5 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+6)))
	y6 = y5&255 | qP<<14
	if 0 <= y5 {
		goto k1
	}
	y8 = int32(*(*int8)(unsafe.Add(a, uint32(c1)+7)))
	y9 = y8&255 | qQ<<14
	za = y6 & 2080895
	if 0 <= y8 {
		goto k2
	}
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	zb = 15
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y9<<8&532709120|(K1|za<<(uint(zb)%32))) | base.I64_extend_i32_u(int32(uint32(y3)>>3)&zb|lB<<4)<<32
	dv = 9
l:
	zc = dv + cJ
	fT = c1
	fU = base.B2i32(zc <= f)
	fV = yW
	fW = fO
	fX = zc
	fY = fP
	fZ = fQ
	f0 = dt
	f1 = fR
	f2 = iz
	goto ey
ag:
	if dt != 0 {
		e8 = ae
		ej = ax
		iF = qM
		zf = V
		iG = qx
		iH = fO
		ag = cJ
		zg = fP
		iI = fQ
		iJ = dt
		iK = fR
		ao = iz
		goto eH
	}
	yV = qM
	goto af
kO:
	iz = base.B2i32(cJ == f)
	if cJ == f {
		fO = iv
		fP = iw
		fQ = ix
		dt = fN
		fR = iy
		goto ah
	}
	if ax <= 0 {
		fO = iv
		fP = iw
		fQ = ix
		dt = fN
		fR = iy
		goto ah
	}
	yg = 0
	qp = yg
	yh = yg
	yi = fN
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = qp + d
	qq = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	qr = qq & 255
	if 0 <= qq {
		lt = 1
		lu = qr
		lv = qq
		goto G
	}
	yj = int32(*(*int8)(unsafe.Add(a, uint32(cm)+1)))
	iA = yj & 255
	if 0 <= yj {
		goto k4
	}
	yk = int32(*(*int8)(unsafe.Add(a, uint32(cm)+2)))
	if 0 <= yk {
		goto k5
	}
	dr = h + 280
	qs = int32(*(*int8)(unsafe.Add(a, uint32(cm))))
	if 0 <= qs {
		goto k6
	}
	yl = 255
	ym = qs & yl
	yn = int32(*(*int8)(unsafe.Add(a, uint32(cm)+1)))
	qt = yn & yl
	if 0 <= yn {
		goto k7
	}
	yo = int32(*(*int8)(unsafe.Add(a, uint32(cm)+2)))
	iB = (yo&127 | ym<<14) & 2080895
	if 0 <= yo {
		goto k8
	}
	yp = int32(*(*int8)(unsafe.Add(a, uint32(cm)+3)))
	lr = (qt<<14 | yp&127) & 2080895
	if 0 <= yp {
		goto k9
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	qu = yq | iB<<14
	yr = base.I32_extend8_s(yq)
	if 0 <= yr {
		goto la
	}
	ys = int32(*(*int8)(unsafe.Add(a, uint32(cm)+5)))
	qv = ys&255 | lr<<14
	ls = lr | iB<<7
	if 0 <= ys {
		goto lb
	}
	yt = int32(*(*int8)(unsafe.Add(a, uint32(cm)+6)))
	yu = yt&255 | qu<<14
	if 0 <= yt {
		goto lc
	}
	yw = int32(*(*int8)(unsafe.Add(a, uint32(cm)+7)))
	yx = yw&255 | qv<<14
	yy = yu & 2080895
	if 0 <= yw {
		goto ld
	}
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	yz = 15
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yx<<8&532709120|(KB|yy<<(uint(yz)%32))) | base.I64_extend_i32_u(int32(uint32(yr)>>3)&yz|ls<<4)<<32
	ds = 9
m:
	KC = *(*int32)(unsafe.Add(a, uint32(h)+280))
	lt = ds
	lu = KC & 2147483647
	lv = iA
G:
	lw = lu + yh
	KD = base.B2i32(lw == cJ)
	if lw == cJ {
		goto le
	}
	qw = yi
lf:
	yA = lt + qp
	if yA < ax {
		qp = yA
		yh = lw
		yi = qw
		goto k3
	}
	fO = KD
	fP = cm
	fQ = lw
	dt = qw
	fR = lv
ah:
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	qx = KE << 8
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	KF = base.B2i32(W != qx|yB)
	if W != qx|yB {
		qM = KF
		goto ag
	}
	if iz == 0 {
		goto lg
	}
lh:
	qy = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(qy)
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+100)))
	KH = base.B2i32(yC == qy)
	if yC == qy {
		qM = KH
		goto ag
	}
	qz = fO
	yD = fP
	yE = fQ
	yF = dt
	yG = fR
	yH = iz
	goto kP
k4:
	lt = 2
	lu = iA | qr<<7&16256
	lv = iA
	goto G
k5:
	lt = 3
	lu = qr<<14&2080768 | iA<<7&16256 | yk
	lv = iA
	goto G
k6:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qs) & 255
	ds = 1
	goto m
k7:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(ym<<7&16256 | qt)
	ds = 2
	goto m
k8:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(iB | qt<<7&16256)
	ds = 3
	goto m
k9:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(lr | iB<<7)
	ds = 4
	goto m
la:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qu|lr<<7) | base.I64_extend_i32_u(int32(uint32(iB)>>18))<<32
	ds = 5
	goto m
lb:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(qv|qu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ls)>>18))<<32
	ds = 6
	goto m
lc:
	yv = 7
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yu&-266354561|qv<<(uint(yv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ls)>>11))<<32
	ds = yv
	goto m
ld:
	*(*int64)(unsafe.Add(a, uint32(dr))) = base.I64_extend_i32_u(yx&-266354561|yy<<7) | base.I64_extend_i32_u(int32(uint32(ls)>>4))<<32
	ds = 8
	goto m
le:
	qw = 1
	goto lf
lg:
	KG = base.B2i32(dt == 0)
	if dt == 0 {
		yV = KG
		goto af
	}
	goto lh
kQ:
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(cg)
	qJ = qz
	qK = 1
	goto ae
kR:
	qA = base.I32_wrap_i64(cg)
	KI = qA & 127
	*(*uint8)(unsafe.Add(a, uint32(cc)+1)) = uint8(KI)
	KJ = int32(uint32(qA)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(KJ)
	qJ = qA
	qK = 2
	goto ae
kS:
	KK = m.G0
	iC = KK - 16
	tg = cg
	iD = 1
	qB = iC + 3
	lx = 0
li:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = base.I32_wrap_i64(tg) | 128
	*(*uint8)(unsafe.Add(a, uint32(lx+(iC+6)))) = uint8(KL)
	qC = 1
	qD = lx + qC
	Ep = int64(uint64(tg) >> 7)
	if Ep != 0 {
		tg = Ep
		iD = iD + qC
		qB = qB + qC
		lx = qD
		goto li
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(iC)+6)))
	KN = KM & 127
	*(*uint8)(unsafe.Add(a, uint32(iC)+6)) = uint8(KN)
	yI = iD & 3
	yJ = 0
	if 4 <= uint32(iD) {
		goto lj
	}
	yO = lx
	yP = yJ
lk:
	qF = cc + yP
	qG = iC + 6 + yO
	yQ = yI
ll:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(qG))))
	*(*uint8)(unsafe.Add(a, uint32(qF))) = uint8(KS)
	qH = 1
	yR = yQ - qH
	if yR != 0 {
		qF = qF + qH
		qG = qG - qH
		yQ = yR
		goto ll
	}
lm:
	yS = qD
	goto kT
lj:
	fS = qB
	qE = yJ
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = cc + qE
	yK = 3
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yK))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(KO)
	yL = 1
	yM = 2
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yM))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yL))) = uint8(KP)
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(fS+yL))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yM))) = uint8(KQ)
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	*(*uint8)(unsafe.Add(a, uint32(ly+yK))) = uint8(KR)
	yN = 4
	lz = qE + yN
	if iD&-4 != lz {
		fS = fS - yN
		qE = lz
		goto ln
	}
	if yI == 0 {
		goto lm
	}
	yO = lz ^ -1 + qD
	yP = lz
	goto lk
kU:
	cr = ae
	cQ = ax
	bF = cs
	dZ = yV
	bk = W
	bv = yW
	c4 = W
	b2 = fO
	bn = f
	a3 = af
	a4 = fP
	a5 = fQ
	a6 = dt
	a7 = fR
	a8 = iz
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
kV:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qN) & 255
	dv = 1
	goto l
kW:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(yY<<7&16256 | qO)
	dv = 2
	goto l
kX:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(iE | qO<<7&16256)
	dv = 3
	goto l
kY:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(lA | iE<<7)
	dv = 4
	goto l
kZ:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qP|lA<<7) | base.I64_extend_i32_u(int32(uint32(iE)>>18))<<32
	dv = 5
	goto l
k0:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(qQ|qP<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lB)>>18))<<32
	dv = 6
	goto l
k1:
	y7 = 7
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y6&-266354561|qQ<<(uint(y7)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lB)>>11))<<32
	dv = y7
	goto l
k2:
	*(*int64)(unsafe.Add(a, uint32(du))) = base.I64_extend_i32_u(y9&-266354561|za<<7) | base.I64_extend_i32_u(int32(uint32(lB)>>4))<<32
	dv = 8
	goto l
ez:
	if fU != 0 {
		qR = ae
		qS = ax
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = 267
	zd = *(*int32)(unsafe.Add(a, uint32(ae)))
	K3 = *(*int32)(unsafe.Add(a, uint32(zd)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = K3
	f3 = zd
	f4 = h - -64
	goto eA
eB:
	m.StepsLeft = b - 1
	Fn2767(m, f3, 16978527, f4)
	a = m.M
	b = m.StepsLeft
	K5 = m.G1
	if K5 == 1 {
		l = f3
		n = f4
		o = i
		p = c
		J = cs
		q = fT
		r = fU
		s = fV
		t = W
		u = fW
		v = fX
		w = af
		x = d
		y = f
		z = fY
		A = fZ
		B = f0
		C = e
		D = f1
		E = f2
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 35
		goto a
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn1590(m, d)
	a = m.M
	b = m.StepsLeft
	K7 = m.G1
	if K7 == 1 {
		l = f3
		n = f4
		o = i
		p = c
		J = cs
		q = fT
		r = fU
		s = fV
		t = W
		u = fW
		v = fX
		w = af
		x = d
		y = f
		z = fY
		A = fZ
		B = f0
		C = e
		D = f1
		E = f2
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 36
		goto a
	}
	goto eE
eG:
	lC = c + W
	Eq = *(*int64)(unsafe.Add(a, uint32(h)+280))
	UJ = *(*int64)(unsafe.Add(a, uint32(h)+328))
	g4 = Eq + UJ
	if uint64(g4) <= 127 {
		goto lo
	}
	if uint64(g4) <= 16383 {
		goto lp
	}
	m.StepsLeft = b - 1
	Lc = Fn1999(m, lC, g4)
	a = m.M
	b = m.StepsLeft
	qT = Lc
ai:
	cr = qR
	cQ = qS
	bF = g4
	dZ = fT
	bk = qT + W
	bv = fV
	c4 = W
	b2 = fW
	bn = fX
	a3 = af
	a4 = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = ad
	bG = bC
	bH = Eq
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
lo:
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(g4)
	qT = 1
	goto ai
lp:
	ze = base.I32_wrap_i64(g4)
	La = ze & 127
	*(*uint8)(unsafe.Add(a, uint32(lC)+1)) = uint8(La)
	Lb = int32(uint32(ze)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(Lb)
	qT = 2
	goto ai
eI:
	zh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(e)+40))
	lD = base.B2i32(zh != Le)
	ai = zh
	goto eJ
eK:
	if lD != 0 {
		aq = e8
		bm = ej
		ol = cs
		mO = iF
		r1 = lD
		r2 = iG
		ge = W
		mP = iH
		bZ = iI
		b0 = iJ
		cd = iK
		om = bC
		on = U
		oo = bD
		bo = R
		bp = S
		bq = T
		goto Z
	}
	zi = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Lg = base.B2i32(W != zi)
	if W != zi {
		aq = e8
		bm = ej
		ol = cs
		mO = iF
		r1 = Lg
		r2 = iG
		ge = W
		mP = iH
		bZ = iI
		b0 = iJ
		cd = iK
		om = bC
		on = U
		oo = bD
		bo = R
		bp = S
		bq = T
		goto Z
	}
	lE = base.B2i32(ej <= 0)
	goto eL
eM:
	if lE != 0 {
		lK = iF
		lL = lE
		lM = iG
		lN = iH
		lO = iI
		lP = iJ
		lQ = iK
		goto H
	}
	qU = 0
	qV = qU
	lF = qU
	qW = qU
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = lF + d
	qX = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	qY = qX & 255
	if 0 <= qX {
		lI = qY
		iN = 1
		e9 = qX
		goto I
	}
	zj = int32(*(*int8)(unsafe.Add(a, uint32(bx)+1)))
	iL = zj & 255
	if 0 <= zj {
		goto lr
	}
	zk = int32(*(*int8)(unsafe.Add(a, uint32(bx)+2)))
	if 0 <= zk {
		goto ls
	}
	dw = h + 280
	qZ = int32(*(*int8)(unsafe.Add(a, uint32(bx))))
	if 0 <= qZ {
		goto lt
	}
	zl = 255
	zm = qZ & zl
	zn = int32(*(*int8)(unsafe.Add(a, uint32(bx)+1)))
	q0 = zn & zl
	if 0 <= zn {
		goto lu
	}
	zo = int32(*(*int8)(unsafe.Add(a, uint32(bx)+2)))
	iM = (zo&127 | zm<<14) & 2080895
	if 0 <= zo {
		goto lv
	}
	zp = int32(*(*int8)(unsafe.Add(a, uint32(bx)+3)))
	lG = (q0<<14 | zp&127) & 2080895
	if 0 <= zp {
		goto lw
	}
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	q1 = zq | iM<<14
	zr = base.I32_extend8_s(zq)
	if 0 <= zr {
		goto lx
	}
	zs = int32(*(*int8)(unsafe.Add(a, uint32(bx)+5)))
	q2 = zs&255 | lG<<14
	lH = lG | iM<<7
	if 0 <= zs {
		goto ly
	}
	zt = int32(*(*int8)(unsafe.Add(a, uint32(bx)+6)))
	zu = zt&255 | q1<<14
	if 0 <= zt {
		goto lz
	}
	zw = int32(*(*int8)(unsafe.Add(a, uint32(bx)+7)))
	zx = zw&255 | q2<<14
	zy = zu & 2080895
	if 0 <= zw {
		goto lA
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	zz = 15
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zx<<8&532709120|(Li|zy<<(uint(zz)%32))) | base.I64_extend_i32_u(int32(uint32(zr)>>3)&zz|lH<<4)<<32
	dx = 9
n:
	Lj = *(*int32)(unsafe.Add(a, uint32(h)+280))
	lI = Lj & 2147483647
	iN = dx
	e9 = iL
I:
	q3 = qV + lI
	if uint32(W) < uint32(q3) {
		goto lB
	}
	zA = qW + 1
	lJ = lF + iN
	Lk = base.B2i32(lJ < ej)
	if lJ < ej {
		qV = q3
		lF = lJ
		qW = zA
		goto lq
	}
	dy = q3
	iO = lJ
	iP = Lk
	f5 = zA
lC:
	Ll = base.B2i32(W <= dy)
	if W <= dy {
		lK = Ll
		lL = dy
		lM = iO
		lN = iP
		lO = e9
		lP = f5
		lQ = bx
		goto H
	}
	q4 = base.B2i32(dy < 4)
	if dy < 4 {
		lK = q4
		lL = dy
		lM = iO
		lN = iP
		lO = e9
		lP = f5
		lQ = bx
		goto H
	}
	if f5 != 0 {
		bu = e8
		cK = ej
		zC = q4
		az = dy
		q5 = iO
		lR = iP
		bM = e9
		bl = f5
		bN = bx
		goto eS
	}
	lK = q4
	lL = dy
	lM = iO
	lN = iP
	lO = e9
	lP = f5
	lQ = bx
H:
	*(*int32)(unsafe.Add(a, uint32(e8)+44)) = 267
	zB = *(*int32)(unsafe.Add(a, uint32(e8)))
	Lm = *(*int32)(unsafe.Add(a, uint32(zB)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = Lm
	f6 = zB
	f7 = h + 112
	iQ = lK
	iR = lL
	iS = lM
	iT = lN
	iU = lO
	iV = lP
	iW = lQ
	goto eN
lr:
	lI = iL | qY<<7&16256
	iN = 2
	e9 = iL
	goto I
ls:
	lI = zk | (qY<<14&2080768 | iL<<7&16256)
	iN = 3
	e9 = iL
	goto I
lt:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(qZ) & 255
	dx = 1
	goto n
lu:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zm<<7&16256 | q0)
	dx = 2
	goto n
lv:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(iM | q0<<7&16256)
	dx = 3
	goto n
lw:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(lG | iM<<7)
	dx = 4
	goto n
lx:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(q1|lG<<7) | base.I64_extend_i32_u(int32(uint32(iM)>>18))<<32
	dx = 5
	goto n
ly:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(q2|q1<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lH)>>18))<<32
	dx = 6
	goto n
lz:
	zv = 7
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zu&-266354561|q2<<(uint(zv)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lH)>>11))<<32
	dx = zv
	goto n
lA:
	*(*int64)(unsafe.Add(a, uint32(dw))) = base.I64_extend_i32_u(zx&-266354561|zy<<7) | base.I64_extend_i32_u(int32(uint32(lH)>>4))<<32
	dx = 8
	goto n
lB:
	dy = qV
	iO = lF
	iP = iN
	f5 = qW
	goto lC
eO:
	m.StepsLeft = b - 1
	Fn2767(m, f6, 16978527, f7)
	a = m.M
	b = m.StepsLeft
	Lo = m.G1
	if Lo == 1 {
		l = f6
		n = f7
		o = i
		p = c
		J = cs
		q = iQ
		r = iR
		s = iS
		t = W
		u = iT
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = iU
		B = iV
		C = e
		D = iW
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 37
		goto a
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn1590(m, d)
	a = m.M
	b = m.StepsLeft
	Lq = m.G1
	if Lq == 1 {
		l = f6
		n = f7
		o = i
		p = c
		J = cs
		q = iQ
		r = iR
		s = iS
		t = W
		u = iT
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = iU
		B = iV
		C = e
		D = iW
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 38
		goto a
	}
	goto eR
eT:
	Lt = *(*int32)(unsafe.Add(a, uint32(e)+68))
	lS = base.B2i32(Lt == 0)
	goto eU
eV:
	zD = Lu
	goto eW
eX:
	Lv = m.G1
	if base.B2i32(Lv == 0)|base.B2i32(k == 39) != 0 {
		goto lD
	}
lE:
	goto eY
lD:
	m.StepsLeft = b - 1
	Fn2870(m, bu, g, ai)
	a = m.M
	b = m.StepsLeft
	Lw = m.G1
	if Lw == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = cs
		q = lS
		r = az
		s = q5
		t = W
		u = lR
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = bC
		L = U
		N = bD
		O = R
		P = S
		Q = T
		I = 39
		goto a
	}
	goto lE
eZ:
	zE = 0
	zF = base.B2i32(ao == zE)
	if zF == zE {
		goto lF
	}
	dz = c + ag
	dA = h + 304
	q6 = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	if 0 <= q6 {
		goto lG
	}
	zG = 255
	zH = q6 & zG
	zI = int32(*(*int8)(unsafe.Add(a, uint32(dz)+1)))
	q7 = zI & zG
	if 0 <= zI {
		goto lH
	}
	zJ = int32(*(*int8)(unsafe.Add(a, uint32(dz)+2)))
	iX = (zJ&127 | zH<<14) & 2080895
	if 0 <= zJ {
		goto lI
	}
	zK = int32(*(*int8)(unsafe.Add(a, uint32(dz)+3)))
	lT = (q7<<14 | zK&127) & 2080895
	if 0 <= zK {
		goto lJ
	}
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+4)))
	q8 = zL | iX<<14
	zM = base.I32_extend8_s(zL)
	if 0 <= zM {
		goto lK
	}
	zN = int32(*(*int8)(unsafe.Add(a, uint32(dz)+5)))
	q9 = zN&255 | lT<<14
	lU = lT | iX<<7
	if 0 <= zN {
		goto lL
	}
	zO = int32(*(*int8)(unsafe.Add(a, uint32(dz)+6)))
	zP = zO&255 | q8<<14
	if 0 <= zO {
		goto lM
	}
	zR = int32(*(*int8)(unsafe.Add(a, uint32(dz)+7)))
	zS = zR&255 | q9<<14
	zT = zP & 2080895
	if 0 <= zR {
		goto lN
	}
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	zU = 15
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zS<<8&532709120|(Ly|zT<<(uint(zU)%32))) | base.I64_extend_i32_u(int32(uint32(zM)>>3)&zU|lU<<4)<<32
	dB = 9
o:
	zV = dB + ag
	dC = zV + c
	dD = h + 296
	ra = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	if 0 <= ra {
		goto lO
	}
	zW = 255
	zX = ra & zW
	zY = int32(*(*int8)(unsafe.Add(a, uint32(dC)+1)))
	rb = zY & zW
	if 0 <= zY {
		goto lP
	}
	zZ = int32(*(*int8)(unsafe.Add(a, uint32(dC)+2)))
	iY = (zZ&127 | zX<<14) & 2080895
	if 0 <= zZ {
		goto lQ
	}
	z0 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+3)))
	lV = (rb<<14 | z0&127) & 2080895
	if 0 <= z0 {
		goto lR
	}
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+4)))
	rc = z1 | iY<<14
	z2 = base.I32_extend8_s(z1)
	if 0 <= z2 {
		goto lS
	}
	z3 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+5)))
	rd = z3&255 | lV<<14
	lW = lV | iY<<7
	if 0 <= z3 {
		goto lT
	}
	z4 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+6)))
	z5 = z4&255 | rc<<14
	if 0 <= z4 {
		goto lU
	}
	z7 = int32(*(*int8)(unsafe.Add(a, uint32(dC)+7)))
	z8 = z7&255 | rd<<14
	z9 = z5 & 2080895
	if 0 <= z7 {
		goto lV
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+8)))
	Aa = 15
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z8<<8&532709120|(Lz|z9<<(uint(Aa)%32))) | base.I64_extend_i32_u(int32(uint32(z2)>>3)&Aa|lW<<4)<<32
	dE = 9
p:
	Ab = dE + zV
	if bl != 1 {
		goto lW
	}
	Er = 0
	ri = az
lX:
	dI = c + ri
	dJ = h + 312
	rj = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	if 0 <= rj {
		goto lY
	}
	Ar = 255
	As = rj & Ar
	At = int32(*(*int8)(unsafe.Add(a, uint32(dI)+1)))
	rk = At & Ar
	if 0 <= At {
		goto lZ
	}
	Au = int32(*(*int8)(unsafe.Add(a, uint32(dI)+2)))
	i0 = (Au&127 | As<<14) & 2080895
	if 0 <= Au {
		goto l0
	}
	Av = int32(*(*int8)(unsafe.Add(a, uint32(dI)+3)))
	lZ = (rk<<14 | Av&127) & 2080895
	if 0 <= Av {
		goto l1
	}
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+4)))
	rl = Aw | i0<<14
	Ax = base.I32_extend8_s(Aw)
	if 0 <= Ax {
		goto l2
	}
	Ay = int32(*(*int8)(unsafe.Add(a, uint32(dI)+5)))
	rm = Ay&255 | lZ<<14
	l5 = lZ | i0<<7
	if 0 <= Ay {
		goto l3
	}
	Az = int32(*(*int8)(unsafe.Add(a, uint32(dI)+6)))
	AA = Az&255 | rl<<14
	if 0 <= Az {
		goto l4
	}
	AC = int32(*(*int8)(unsafe.Add(a, uint32(dI)+7)))
	AD = AC&255 | rm<<14
	AE = AA & 2080895
	if 0 <= AC {
		goto l5
	}
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	AF = 15
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AD<<8&532709120|(LB|AE<<(uint(AF)%32))) | base.I64_extend_i32_u(int32(uint32(Ax)>>3)&AF|l5<<4)<<32
	dK = 9
q:
	bE = Er
	rn = base.B2i32(f < Ab)
	i1 = ri
	bh = Ab
	dL = dK
	goto e0
lF:
	cr = bu
	cQ = cK
	bF = cs
	dZ = zF
	bk = az
	bv = az
	c4 = W
	b2 = lR
	bn = f
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = bC
	bH = U
	bI = bD
	bJ = R
	bb = S
	bc = T
	goto d
lG:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q6) & 255
	dB = 1
	goto o
lH:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zH<<7&16256 | q7)
	dB = 2
	goto o
lI:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(iX | q7<<7&16256)
	dB = 3
	goto o
lJ:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(lT | iX<<7)
	dB = 4
	goto o
lK:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q8|lT<<7) | base.I64_extend_i32_u(int32(uint32(iX)>>18))<<32
	dB = 5
	goto o
lL:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(q9|q8<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lU)>>18))<<32
	dB = 6
	goto o
lM:
	zQ = 7
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zP&-266354561|q9<<(uint(zQ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lU)>>11))<<32
	dB = zQ
	goto o
lN:
	*(*int64)(unsafe.Add(a, uint32(dA))) = base.I64_extend_i32_u(zS&-266354561|zT<<7) | base.I64_extend_i32_u(int32(uint32(lU)>>4))<<32
	dB = 8
	goto o
lO:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(ra) & 255
	dE = 1
	goto p
lP:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(zX<<7&16256 | rb)
	dE = 2
	goto p
lQ:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(iY | rb<<7&16256)
	dE = 3
	goto p
lR:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(lV | iY<<7)
	dE = 4
	goto p
lS:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(rc|lV<<7) | base.I64_extend_i32_u(int32(uint32(iY)>>18))<<32
	dE = 5
	goto p
lT:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(rd|rc<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lW)>>18))<<32
	dE = 6
	goto p
lU:
	z6 = 7
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z5&-266354561|rd<<(uint(z6)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lW)>>11))<<32
	dE = z6
	goto p
lV:
	*(*int64)(unsafe.Add(a, uint32(dD))) = base.I64_extend_i32_u(z8&-266354561|z9<<7) | base.I64_extend_i32_u(int32(uint32(lW)>>4))<<32
	dE = 8
	goto p
lW:
	dF = c + az
	dG = h + 320
	re = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	if 0 <= re {
		goto l6
	}
	Ac = 255
	Ad = re & Ac
	Ae = int32(*(*int8)(unsafe.Add(a, uint32(dF)+1)))
	rf = Ae & Ac
	if 0 <= Ae {
		goto l7
	}
	Af = int32(*(*int8)(unsafe.Add(a, uint32(dF)+2)))
	iZ = (Af&127 | Ad<<14) & 2080895
	if 0 <= Af {
		goto l8
	}
	Ag = int32(*(*int8)(unsafe.Add(a, uint32(dF)+3)))
	lX = (rf<<14 | Ag&127) & 2080895
	if 0 <= Ag {
		goto l9
	}
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+4)))
	rg = Ah | iZ<<14
	Ai = base.I32_extend8_s(Ah)
	if 0 <= Ai {
		goto ma
	}
	Aj = int32(*(*int8)(unsafe.Add(a, uint32(dF)+5)))
	rh = Aj&255 | lX<<14
	lY = lX | iZ<<7
	if 0 <= Aj {
		goto mb
	}
	Ak = int32(*(*int8)(unsafe.Add(a, uint32(dF)+6)))
	Al = Ak&255 | rg<<14
	if 0 <= Ak {
		goto mc
	}
	An = int32(*(*int8)(unsafe.Add(a, uint32(dF)+7)))
	Ao = An&255 | rh<<14
	Ap = Al & 2080895
	if 0 <= An {
		goto md
	}
	LA = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+8)))
	Aq = 15
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ao<<8&532709120|(LA|Ap<<(uint(Aq)%32))) | base.I64_extend_i32_u(int32(uint32(Ai)>>3)&Aq|lY<<4)<<32
	dH = 9
r:
	UK = *(*int64)(unsafe.Add(a, uint32(h)+320))
	Er = UK
	ri = dH + az
	goto lX
l6:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(re) & 255
	dH = 1
	goto r
l7:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ad<<7&16256 | rf)
	dH = 2
	goto r
l8:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(iZ | rf<<7&16256)
	dH = 3
	goto r
l9:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(lX | iZ<<7)
	dH = 4
	goto r
ma:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(rg|lX<<7) | base.I64_extend_i32_u(int32(uint32(iZ)>>18))<<32
	dH = 5
	goto r
mb:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(rh|rg<<7&266354560) | base.I64_extend_i32_u(int32(uint32(lY)>>18))<<32
	dH = 6
	goto r
mc:
	Am = 7
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Al&-266354561|rh<<(uint(Am)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(lY)>>11))<<32
	dH = Am
	goto r
md:
	*(*int64)(unsafe.Add(a, uint32(dG))) = base.I64_extend_i32_u(Ao&-266354561|Ap<<7) | base.I64_extend_i32_u(int32(uint32(lY)>>4))<<32
	dH = 8
	goto r
lY:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rj) & 255
	dK = 1
	goto q
lZ:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(As<<7&16256 | rk)
	dK = 2
	goto q
l0:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(i0 | rk<<7&16256)
	dK = 3
	goto q
l1:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(lZ | i0<<7)
	dK = 4
	goto q
l2:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rl|lZ<<7) | base.I64_extend_i32_u(int32(uint32(i0)>>18))<<32
	dK = 5
	goto q
l3:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(rm|rl<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l5)>>18))<<32
	dK = 6
	goto q
l4:
	AB = 7
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AA&-266354561|rm<<(uint(AB)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(l5)>>11))<<32
	dK = AB
	goto q
l5:
	*(*int64)(unsafe.Add(a, uint32(dJ))) = base.I64_extend_i32_u(AD&-266354561|AE<<7) | base.I64_extend_i32_u(int32(uint32(l5)>>4))<<32
	dK = 8
	goto q
e1:
	if rn != 0 {
		n9 = bC
		oa = bD
		ob = R
		oc = S
		od = T
		goto J
	}
	Es = base.I64_extend_i32_u(f - bh)
	g5 = *(*int64)(unsafe.Add(a, uint32(h)+296))
	if uint64(Es) < uint64(g5) {
		n9 = Es
		oa = g5
		ob = R
		oc = S
		od = T
		goto J
	}
	fp = *(*int64)(unsafe.Add(a, uint32(h)+304))
	UL = int64(*(*int32)(unsafe.Add(a, uint32(e)+76)))
	if uint64(UL) < uint64(fp) {
		n9 = fp
		oa = g5
		ob = R
		oc = S
		od = T
		goto J
	}
	if uint64(bE) < uint64(fp) {
		goto me
	}
	n7 = fp
mf:
	th = fp - n7
	n8 = th + g5
	LD = base.B2i32(uint64(n8+base.I64_extend_i32_u(i1+dL)) <= uint64(U))
	if uint64(n8+base.I64_extend_i32_u(i1+dL)) <= uint64(U) {
		AH = LD
		f8 = i1
		ch = fp
		ci = g5
		cj = th
		aV = n7
		as = n8
		goto e6
	}
	n9 = fp
	oa = g5
	ob = th
	oc = n7
	od = n8
J:
	*(*int32)(unsafe.Add(a, uint32(bu)+44)) = 267
	AG = *(*int32)(unsafe.Add(a, uint32(bu)))
	LE = *(*int32)(unsafe.Add(a, uint32(AG)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = LE
	i2 = h + 80
	l6 = AG
	oe = n9
	of = oa
	og = ob
	oh = oc
	oi = od
	goto e2
me:
	n7 = bE
	goto mf
e3:
	m.StepsLeft = b - 1
	Fn2767(m, l6, 16978527, i2)
	a = m.M
	b = m.StepsLeft
	LG = m.G1
	if LG == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = i2
		r = az
		s = l6
		t = bh
		u = dL
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = oe
		L = U
		N = of
		O = og
		P = oh
		Q = oi
		I = 40
		goto a
	}
	goto e4
e5:
	cr = bu
	cQ = cK
	bF = bE
	dZ = i2
	bk = az
	bv = ag
	c4 = bh
	b2 = dL
	bn = bh
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = oe
	bH = U
	bI = of
	bJ = og
	bb = oh
	bc = oi
	goto d
e7:
	l7 = AH
	goto e8
e9:
	if l7 != 0 {
		BI = l7
		BJ = f8
		BK = dL
		Ev = U
		goto fx
	}
	LK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l8 = base.B2i32(LK == 1)
	goto fa
fb:
	if l8 != 0 {
		mE = l8
		mF = f8
		mG = dL
		jN = U
		goto A
	}
	LM = base.B2i32(ci == 0)
	if ci == 0 {
		mE = LM
		mF = f8
		mG = dL
		jN = U
		goto A
	}
	AI = base.I32_wrap_i64(ch)
	AJ = AI + 1
	f9 = AJ
	fa = AI
	ew = base.I64_extend_i32_s(AJ)
	goto fc
fd:
	LO = m.G1
	if LO == 2 {
		goto mg
	}
	AK = an
	l9 = i
	jM = ew
mh:
	LV = m.G1
	if LV == 2 {
		goto mi
	}
	rp = an
mj:
	L6 = m.G1
	if L6 == 0 {
		goto mk
	}
	AL = 0
	rq = AK
ml:
	Ma = m.G1
	if Ma == 0 {
		goto mm
	}
	i3 = rq
mn:
	Mc = m.G1
	if i3 != 0 {
		goto mo
	}
	AM = 1
mp:
	if AM != 0 {
		goto mq
	}
	rr = i3
mr:
	Mh = m.G1
	if base.B2i32(Mh == 0)|base.B2i32(rp == 1) != 0 {
		goto ms
	}
	mb = rr
mt:
	Mk = m.G1
	if mb != 0 {
		goto mu
	}
	AQ = 1
mv:
	if AQ == 0 {
		mc = mb
		goto mw
	}
	AR = mb
mx:
	Ml = m.G1
	if Ml == 0 {
		goto my
	}
	mc = AR
mw:
	Mm = m.G1
	if Mm == 0 {
		goto mz
	}
mA:
	md = mc
K:
	Mn = m.G1
	if Mn == 0 {
		rt = md
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Mx = m.G1
	if Mx == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = f9
		r = az
		s = f8
		t = bh
		u = fa
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 41
		goto a
	}
	cA = rt
	goto fe
mg:
	LP = m.G2
	LQ = m.G2
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	*(*int32)(unsafe.Add(a, uint32(LP))) = LR - 16
	LS = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(LS)))
	LT = *(*int32)(unsafe.Add(a, uint32(ro)))
	UM = *(*int64)(unsafe.Add(a, uint32(ro)+4))
	LU = *(*int32)(unsafe.Add(a, uint32(ro)+12))
	AK = LU
	l9 = LT
	jM = UM
	goto mh
aj:
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	*(*int32)(unsafe.Add(a, uint32(Mp))) = AU
	Mq = m.G2
	Mr = m.G2
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Ms + 4
	Mt = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = l9
	*(*int64)(unsafe.Add(a, uint32(rs)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(rs)+12)) = AT
	Mu = m.G2
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = Mw + 16
	rt = 0
	goto L
mi:
	LW = m.G2
	LX = m.G2
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	*(*int32)(unsafe.Add(a, uint32(LW))) = LY - 4
	LZ = m.G2
	L0 = *(*int32)(unsafe.Add(a, uint32(LZ)))
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	rp = L2
	goto mj
mk:
	L9 = *(*int32)(unsafe.Add(a, uint32(l9)))
	AL = L9
	rq = 0
	goto ml
mm:
	if AL != 0 {
		md = rq
		goto K
	}
	Mb = *(*int32)(unsafe.Add(a, _consts[43]))
	i3 = Mb
	goto mn
mo:
	AM = Mc
	goto mp
mq:
	Md = m.G1
	AN = 0
	if base.B2i32(Md == AN)|base.B2i32(rp == AN) != 0 {
		goto mB
	}
	ma = i3
mC:
	Mg = m.G1
	if ma != 0 {
		goto mD
	}
	AO = 1
mE:
	if AO == 0 {
		AR = ma
		goto mx
	}
	rr = ma
	goto mr
mB:
	m.StepsLeft = b - 1
	Me = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	Mf = m.G1
	if Mf == 1 {
		AT = i3
		AU = 0
		goto aj
	}
	ma = Me
	goto mC
mD:
	AO = Mg
	goto mE
ms:
	m.StepsLeft = b - 1
	Mi = Fn1588(m, jM)
	a = m.M
	b = m.StepsLeft
	AP = 1
	Mj = m.G1
	if Mj == AP {
		AT = rr
		AU = AP
		goto aj
	}
	mb = Mi
	goto mt
mu:
	AQ = Mk
	goto mv
my:
	if jM <= 0 {
		md = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 7
	rt = 0
	goto L
mz:
	AS = base.I32_wrap_i64(jM)
	if AS == 0 {
		md = mc
		goto K
	}
	base.MemoryFill(m, mc, int32(0), AS)
	goto mA
ff:
	if cA == 0 {
		mE = f9
		mF = cA
		mG = fa
		jN = ew
		goto A
	}
	if fa != 0 {
		goto mF
	}
mG:
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	*(*uint8)(unsafe.Add(a, uint32(cA+fa))) = uint8(MA)
	MB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = MB
	goto fg
mF:
	Mz = *(*int32)(unsafe.Add(a, uint32(e)+72))
	base.MemoryCopy(m, cA, Mz, fa)
	goto mG
fh:
	MD = m.G1
	if MD == 2 {
		goto mH
	}
	cB = g
	me = an
	c2 = cA
	c3 = f9
	AV = an
	AW = an
	ap = bu
	bO = ga
	i4 = an
	AX = an
	ti = 0
mI:
	MS = m.G1
	if MS == 2 {
		goto mJ
	}
	by = an
mK:
	MZ = m.G1
	if MZ == 0 {
		goto mL
	}
	ru = AV
	i5 = AX
mM:
	M2 = m.G1
	if M2 == 0 {
		goto mN
	}
	bi = ru
	mf = AW
mO:
	M4 = m.G1
	if M4 == 0 {
		goto mP
	}
	rv = mf
	g6 = ti
mQ:
	M5 = m.G1
	A0 = 0
	if base.B2i32(M5 == A0)|base.B2i32(by == A0) != 0 {
		goto mR
	}
	cM = rv
mS:
	M8 = m.G1
	if M8 == 0 {
		goto mT
	}
	mg = me
mU:
	Na = m.G1
	if Na == 0 {
		goto mV
	}
	mh = mg
mW:
	Nb = m.G1
	if Nb == 0 {
		goto mX
	}
	mi = mh
mY:
	Ne = m.G1
	if base.B2i32(Ne == 0)|base.B2i32(by == 1) != 0 {
		goto mZ
	}
	i6 = mi
m0:
	Nh = m.G1
	if Nh == 0 {
		goto m1
	}
	A3 = i6
m2:
	Nj = m.G1
	if Nj == 0 {
		goto m3
	}
	A4 = A3
m4:
	Nk = m.G1
	if Nk == 0 {
		goto m5
	}
	A5 = A4
m6:
	A6 = A5
	mj = i4
m7:
	Nm = m.G1
	if Nm == 0 {
		goto m8
	}
	mk = A6
m9:
	No = m.G1
	if No == 0 {
		goto na
	}
	ml = mk
nb:
	Nq = m.G1
	if base.B2i32(Nq == 0)|base.B2i32(by == 2) != 0 {
		goto nc
	}
	rx = ml
nd:
	Nt = m.G1
	if Nt == 0 {
		goto ne
	}
	A9 = rx
	Ba = mj
nf:
	Bb = A9
	ry = Ba
ng:
	Nx = m.G1
	if Nx == 0 {
		goto nh
	}
	mm = Bb
ni:
	Nz = m.G1
	if base.B2i32(Nz == 0)|base.B2i32(by == 3) != 0 {
		goto nj
	}
nk:
	NB = m.G1
	if NB == 0 {
		goto nl
	}
	Bd = cM
nm:
	Be = mm
	Bf = Bd
	rz = ry
	oj = g6
nn:
	NC = m.G1
	if NC == 0 {
		goto no
	}
	bz = Be
	cN = Bf
np:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(by == 4) != 0 {
		goto nq
	}
	mn = rz
nr:
	NH = m.G1
	if NH == 0 {
		goto ns
	}
	ek = mn
	fq = oj
nt:
	NJ = m.G1
	if base.B2i32(NJ == 0)|base.B2i32(by == 5) != 0 {
		goto nu
	}
	dM = c3
nv:
	NM = m.G1
	if NM == 0 {
		goto nw
	}
	mp = c2
nx:
	NO = m.G1
	if base.B2i32(NO == 0)|base.B2i32(by == 6) != 0 {
		goto ny
	}
nz:
	NQ = m.G1
	if NQ == 0 {
		goto nA
	}
	mq = mp
nB:
	NS = m.G1
	if base.B2i32(NS == 0)|base.B2i32(by == 7) != 0 {
		goto nC
	}
	Bp = mq
nD:
	rF = Bp
	dN = dM
	dO = ek
	tj = fq
ak:
	Os = m.G1
	if Os == 0 {
		goto nE
	}
	dP = rF
	ok = tj
nF:
	Ou = m.G1
	if base.B2i32(Ou == 0)|base.B2i32(by == 8) != 0 {
		goto nG
	}
	Bq = cB
nH:
	Ox = m.G1
	if Ox == 0 {
		goto nI
	}
	mu = Bq
	ex = ok
nJ:
	Oz = m.G1
	if base.B2i32(Oz == 0)|base.B2i32(by == 9) != 0 {
		goto nK
	}
	Br = mu
nL:
	OC = m.G1
	if OC == 0 {
		goto nM
	}
	mv = Br
nN:
	OE = m.G1
	if base.B2i32(OE == 0)|base.B2i32(by == 10) != 0 {
		goto nO
	}
	Bs = mv
nP:
	OH = m.G1
	if OH == 0 {
		goto nQ
	}
	mw = Bs
	bA = bi
nR:
	OI = m.G1
	if OI == 0 {
		goto nS
	}
	i7 = mw
	dQ = bO
nT:
	OK = m.G1
	if i7 != 0 {
		goto nU
	}
	Bu = 1
nV:
	if Bu != 0 {
		goto nW
	}
nX:
	ON = m.G1
	if ON != 0 {
		goto nY
	}
	i8 = 0
nZ:
	OO = m.G1
	if base.B2i32(OO == 0)|base.B2i32(by == 12) != 0 {
		goto n0
	}
	gb = i7
n1:
	OR = m.G1
	if OR == 0 {
		goto n2
	}
n3:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(by == 13) != 0 {
		goto n4
	}
	BD = i8
n5:
	rM = gb
	mA = BD
	rN = dQ
al:
	Pv = m.G1
	if Pv == 0 {
		goto n6
	}
	rO = ap
n7:
	Px = m.G1
	if base.B2i32(Px == 0)|base.B2i32(by == 14) != 0 {
		goto n8
	}
v:
	PA = m.G1
	if PA == 0 {
		goto n9
	}
am:
	PK = m.G1
	if PK == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = f9
		r = az
		s = cA
		t = bh
		u = ga
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 42
		goto a
	}
	goto fi
mH:
	ME = m.G2
	MF = m.G2
	MG = *(*int32)(unsafe.Add(a, uint32(MF)))
	*(*int32)(unsafe.Add(a, uint32(ME))) = MG - 48
	MH = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(MH)))
	MI = *(*int32)(unsafe.Add(a, uint32(cL)))
	MJ = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	MK = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	ML = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	MM = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	MN = *(*int32)(unsafe.Add(a, uint32(cL)+24))
	MO = *(*int32)(unsafe.Add(a, uint32(cL)+28))
	UN = *(*int64)(unsafe.Add(a, uint32(cL)+32))
	MP = *(*int32)(unsafe.Add(a, uint32(cL)+40))
	MQ = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	MR = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cB = MR
	me = MM
	c2 = MK
	c3 = ML
	AV = MN
	AW = MO
	ap = MI
	bO = MJ
	i4 = MP
	AX = MQ
	ti = UN
	goto mI
c:
	PB = m.G2
	PC = *(*int32)(unsafe.Add(a, uint32(PB)))
	*(*int32)(unsafe.Add(a, uint32(PC))) = bY
	PD = m.G2
	PE = m.G2
	PF = *(*int32)(unsafe.Add(a, uint32(PE)))
	*(*int32)(unsafe.Add(a, uint32(PD))) = PF + 4
	PG = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(PG)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bV
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(cO)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(cO)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(cO)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(cO)+28)) = bU
	*(*int64)(unsafe.Add(a, uint32(cO)+32)) = b5
	*(*int32)(unsafe.Add(a, uint32(cO)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(cO)+44)) = i5
	PH = m.G2
	PI = m.G2
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	*(*int32)(unsafe.Add(a, uint32(PH))) = PJ + 48
	goto am
mJ:
	MT = m.G2
	MU = m.G2
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	*(*int32)(unsafe.Add(a, uint32(MT))) = MV - 4
	MW = m.G2
	MX = *(*int32)(unsafe.Add(a, uint32(MW)))
	MY = *(*int32)(unsafe.Add(a, uint32(MX)))
	by = MY
	goto mK
mL:
	M0 = m.G0
	AY = M0 - 16
	m.G0 = AY
	M1 = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	ru = M1
	i5 = AY
	goto mM
mN:
	if ru != 0 {
		goto v
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	bi = ap + 92
	mf = M3
	goto mO
mP:
	if mf != 0 {
		Be = me
		Bf = mf
		rz = i4
		oj = ti
		goto nn
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	Et = *(*int64)(unsafe.Add(a, uint32(AZ)+8))
	*(*int64)(unsafe.Add(a, uint32(i5))) = Et
	rv = AZ
	g6 = Et
	goto mQ
mR:
	m.StepsLeft = b - 1
	M6 = Fn1608(m, 16968226, i5)
	a = m.M
	b = m.StepsLeft
	M7 = m.G1
	if M7 == 1 {
		bP = cB
		bQ = me
		bR = c2
		bS = c3
		bT = bi
		bU = rv
		bV = ap
		bW = bO
		bX = i4
		b5 = g6
		bY = 0
		goto c
	}
	cM = M6
	goto mS
mT:
	M9 = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	mg = M9
	goto mU
mV:
	if mg != 0 {
		A4 = mg
		goto m4
	}
	mh = base.B2i32(cM == 0)
	goto mW
mX:
	if mh != 0 {
		A3 = mh
		goto m2
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(ap)))
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)))
	mi = Nd
	goto mY
mZ:
	A1 = 0
	m.StepsLeft = b - 1
	Nf = Fn1632(m, mi, cM, -1, 165, A1, bi, A1)
	a = m.M
	b = m.StepsLeft
	A2 = 1
	Ng = m.G1
	if Ng == A2 {
		bP = cB
		bQ = mi
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = i4
		b5 = g6
		bY = A2
		goto c
	}
	i6 = Nf
	goto m0
m1:
	Ni = base.B2i32(i6 == 1)
	if i6 == 1 {
		goto oa
	}
	rw = i6
ob:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = rw
	A6 = rw
	mj = Ni
	goto m7
oa:
	rw = 11
	goto ob
m3:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = 7
	goto v
m5:
	Nl = base.B2i32(cM == 0)
	if cM == 0 {
		goto v
	}
	A5 = Nl
	goto m6
m8:
	Nn = *(*int32)(unsafe.Add(a, _consts[38]))
	mk = base.B2i32(Nn == 0)
	goto m9
na:
	if mk != 0 {
		Bb = mk
		ry = mj
		goto ng
	}
	Np = *(*int32)(unsafe.Add(a, _consts[39]))
	ml = Np
	goto nb
nc:
	m.StepsLeft = b - 1
	Nr = m.T0[ml].(func(*base.Module, int32) int32)(m, cM)
	a = m.M
	b = m.StepsLeft
	Ns = m.G1
	if Ns == 1 {
		bP = cB
		bQ = ml
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = mj
		b5 = g6
		bY = 2
		goto c
	}
	rx = Nr
	goto nd
ne:
	Nu = 18703064
	A7 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = A7 - rx
	Nv = 18703100
	Nw = *(*int32)(unsafe.Add(a, _consts[41]))
	A8 = Nw - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = A8
	A9 = A8
	Ba = A7
	goto nf
nh:
	Ny = *(*int32)(unsafe.Add(a, _consts[42]))
	mm = Ny
	goto ni
nj:
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, cM)
	a = m.M
	b = m.StepsLeft
	NA = m.G1
	if NA == 1 {
		bP = cB
		bQ = mm
		bR = c2
		bS = c3
		bT = bi
		bU = cM
		bV = ap
		bW = bO
		bX = ry
		b5 = g6
		bY = 3
		goto c
	}
	goto nk
nl:
	Bc = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	if Bc != 0 {
		goto v
	}
	Bd = Bc
	goto nm
no:
	ND = *(*int32)(unsafe.Add(a, uint32(bi)))
	bz = ND
	cN = 0
	goto np
nq:
	m.StepsLeft = b - 1
	NF = Fn1744(m, bz, 0)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == 1 {
		bP = cB
		bQ = bz
		bR = c2
		bS = c3
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = rz
		b5 = oj
		bY = 4
		goto c
	}
	mn = NF
	goto nr
ns:
	if mn != 0 {
		rF = c2
		dN = c3
		dO = mn
		tj = oj
		goto ak
	}
	NI = *(*int32)(unsafe.Add(a, uint32(bz)+100))
	ek = NI
	fq = base.I64_extend_i32_s(c3)
	goto nt
nu:
	Bg = 0
	m.StepsLeft = b - 1
	NK = Fn1648(m, ek, c2, fq, Bg, Bg)
	a = m.M
	b = m.StepsLeft
	NL = m.G1
	if NL == 1 {
		bP = cB
		bQ = bz
		bR = c2
		bS = c3
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 5
		goto c
	}
	dM = NK
	goto nv
nw:
	mo = *(*int32)(unsafe.Add(a, uint32(bz)))
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(mo)+80)))
	*(*uint8)(unsafe.Add(a, uint32(ek)+18)) = uint8(NN)
	if dM == 0 {
		rF = mo
		dN = dM
		dO = ek
		tj = fq
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(mo)+64)) = dM
	mp = mo
	goto nx
ny:
	m.StepsLeft = b - 1
	Fn1651(m, mp, dM)
	a = m.M
	b = m.StepsLeft
	NP = m.G1
	if NP == 1 {
		bP = cB
		bQ = bz
		bR = mp
		bS = dM
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 6
		goto c
	}
	goto nz
nA:
	NR = *(*int32)(unsafe.Add(a, uint32(bz)))
	mq = NR
	goto nB
nC:
	rA = 0
	NT = m.G1
	if NT == 2 {
		goto oc
	}
	cn = mq
	mr = dM
od:
	N0 = m.G1
	if N0 == 2 {
		goto oe
	}
	Bi = rA
of:
	N7 = m.G1
	if N7 == 0 {
		goto og
	}
	ms = rA
	Bj = rA
oh:
	N9 = m.G1
	if N9 == 0 {
		goto oi
	}
	rD = mr
oj:
	Od = m.G1
	Bm = 0
	if base.B2i32(Od == Bm)|base.B2i32(Bi == Bm) != 0 {
		goto ok
	}
ol:
	Of = m.G1
	if Of == 0 {
		goto om
	}
	Bn = rD
on:
	Og = m.G1
	if Og == 0 {
		goto oo
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Or = m.G1
	if Or == 1 {
		bP = cB
		bQ = bz
		bR = mq
		bS = dM
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = ek
		b5 = fq
		bY = 7
		goto c
	}
	Bp = rE
	goto nD
oc:
	NU = m.G2
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	*(*int32)(unsafe.Add(a, uint32(NU))) = NW - 8
	NX = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(NX)))
	NY = *(*int32)(unsafe.Add(a, uint32(Bh)))
	NZ = *(*int32)(unsafe.Add(a, uint32(Bh)+4))
	cn = NY
	mr = NZ
	goto od
op:
	Oi = m.G2
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)))
	*(*int32)(unsafe.Add(a, uint32(Oj))) = 0
	Ok = m.G2
	Ol = m.G2
	Om = *(*int32)(unsafe.Add(a, uint32(Ol)))
	*(*int32)(unsafe.Add(a, uint32(Ok))) = Om + 4
	On = m.G2
	Bo = *(*int32)(unsafe.Add(a, uint32(On)))
	*(*int32)(unsafe.Add(a, uint32(Bo))) = cn
	*(*int32)(unsafe.Add(a, uint32(Bo)+4)) = rD
	Oo = m.G2
	Op = m.G2
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Oq + 8
	rE = 0
	goto M
oe:
	N1 = m.G2
	N2 = m.G2
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	*(*int32)(unsafe.Add(a, uint32(N1))) = N3 - 4
	N4 = m.G2
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)))
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)))
	Bi = N6
	goto of
og:
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+83)))
	ms = N8
	Bj = base.B2i32(mr == 3082)
	goto oh
oi:
	if Bj|ms&255 == 0 {
		Bn = mr
		goto on
	}
	Oa = base.B2i32(ms&255 == 0)
	if ms&255 == 0 {
		rC = Oa
		goto an
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(cn)+220))
	if Bk != 0 {
		rC = Bk
		goto an
	}
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(cn)+320)) = mt
	*(*uint8)(unsafe.Add(a, uint32(cn)+83)) = uint8(mt)
	Ob = *(*int32)(unsafe.Add(a, uint32(cn)+328))
	Bl = Ob - 1
	*(*int32)(unsafe.Add(a, uint32(cn)+328)) = Bl
	if Bl == mt {
		goto oq
	}
	rB = mt
or:
	*(*uint16)(unsafe.Add(a, uint32(cn)+332)) = uint16(rB)
	rC = rB
an:
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = 7
	rD = rC
	goto oj
oq:
	Oc = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+334)))
	rB = Oc
	goto or
ok:
	m.StepsLeft = b - 1
	Fn1651(m, cn, 7)
	a = m.M
	b = m.StepsLeft
	Oe = m.G1
	if Oe == 1 {
		goto op
	}
	goto ol
om:
	rE = 7
	goto M
oo:
	Oh = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	rE = Bn & Oh
	goto M
nE:
	Ot = *(*int32)(unsafe.Add(a, uint32(bi)))
	dP = Ot
	ok = base.I64_extend_i32_s(cB)
	goto nF
nG:
	m.StepsLeft = b - 1
	Ov = Fn1746(m, dP, 2, ok)
	a = m.M
	b = m.StepsLeft
	Ow = m.G1
	if Ow == 1 {
		bP = cB
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ok
		bY = 8
		goto c
	}
	Bq = Ov
	goto nH
nI:
	Oy = *(*int32)(unsafe.Add(a, uint32(bi)))
	mu = Oy
	ex = base.I64_extend_i32_s(bO)
	goto nJ
nK:
	m.StepsLeft = b - 1
	OA = Fn1746(m, mu, 3, ex)
	a = m.M
	b = m.StepsLeft
	OB = m.G1
	if OB == 1 {
		bP = mu
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ex
		bY = 9
		goto c
	}
	Br = OA
	goto nL
nM:
	OD = *(*int32)(unsafe.Add(a, uint32(bi)))
	mv = OD
	goto nN
nO:
	m.StepsLeft = b - 1
	OF = Fn1633(m, mv)
	a = m.M
	b = m.StepsLeft
	OG = m.G1
	if OG == 1 {
		bP = mv
		bQ = bz
		bR = dP
		bS = dN
		bT = bi
		bU = cN
		bV = ap
		bW = bO
		bX = dO
		b5 = ex
		bY = 10
		goto c
	}
	Bs = OF
	goto nP
nQ:
	Bt = *(*int32)(unsafe.Add(a, uint32(bi)))
	mw = base.B2i32(Bt == 0)
	bA = Bt
	goto nR
nS:
	if mw != 0 {
		rM = mw
		mA = cN
		rN = bO
		goto al
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	UO = *(*int64)(unsafe.Add(a, uint32(bA)+136))
	i7 = base.B2i32(UO <= 0)
	dQ = OJ
	goto nT
nU:
	Bu = OK
	goto nV
nW:
	OL = m.G1
	if base.B2i32(OL == 0)|base.B2i32(by == 11) != 0 {
		goto os
	}
ot:
	goto nX
os:
	m.StepsLeft = b - 1
	Fn1641(m, dQ, bA)
	a = m.M
	b = m.StepsLeft
	OM = m.G1
	if OM == 1 {
		bP = i7
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = cN
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 11
		goto c
	}
	goto ot
nY:
	i8 = cN
	goto nZ
n0:
	m.StepsLeft = b - 1
	OP = Fn1642(m, bA)
	a = m.M
	b = m.StepsLeft
	OQ = m.G1
	if OQ == 1 {
		bP = i7
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = i8
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 12
		goto c
	}
	gb = OP
	goto n1
n2:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = rG
	OS = 1
	*(*uint8)(unsafe.Add(a, uint32(bA)+151)) = uint8(OS)
	Eu = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+40)) = Eu
	OT = 65282
	*(*uint16)(unsafe.Add(a, uint32(bA)+148)) = uint16(OT)
	*(*int64)(unsafe.Add(a, uint32(bA)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(bA)+64)) = Eu
	*(*int32)(unsafe.Add(a, uint32(bA)+48)) = rG
	if gb == rG {
		goto ou
	}
ov:
	goto n3
ou:
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+83)))
	if OU == 0 {
		rM = gb
		mA = i8
		rN = dQ
		goto al
	}
	goto ov
n4:
	rH = 0
	OW = m.G1
	if OW == 2 {
		goto ow
	}
	co = dQ
	mx = gb
ox:
	O3 = m.G1
	if O3 == 2 {
		goto oy
	}
	Bw = rH
oz:
	Pa = m.G1
	if Pa == 0 {
		goto oA
	}
	my = rH
	Bx = rH
oB:
	Pc = m.G1
	if Pc == 0 {
		goto oC
	}
	rK = mx
oD:
	Pg = m.G1
	BA = 0
	if base.B2i32(Pg == BA)|base.B2i32(Bw == BA) != 0 {
		goto oE
	}
oF:
	Pi = m.G1
	if Pi == 0 {
		goto oG
	}
	BB = rK
oH:
	Pj = m.G1
	if Pj == 0 {
		goto oI
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Pu = m.G1
	if Pu == 1 {
		bP = gb
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = i8
		bV = ap
		bW = dQ
		bX = dO
		b5 = ex
		bY = 13
		goto c
	}
	BD = rL
	goto n5
ow:
	OX = m.G2
	OY = m.G2
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
	*(*int32)(unsafe.Add(a, uint32(OX))) = OZ - 8
	O0 = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(O0)))
	O1 = *(*int32)(unsafe.Add(a, uint32(Bv)))
	O2 = *(*int32)(unsafe.Add(a, uint32(Bv)+4))
	co = O1
	mx = O2
	goto ox
oJ:
	Pl = m.G2
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)))
	*(*int32)(unsafe.Add(a, uint32(Pm))) = 0
	Pn = m.G2
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pp + 4
	Pq = m.G2
	BC = *(*int32)(unsafe.Add(a, uint32(Pq)))
	*(*int32)(unsafe.Add(a, uint32(BC))) = co
	*(*int32)(unsafe.Add(a, uint32(BC)+4)) = rK
	Pr = m.G2
	Ps = m.G2
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
	*(*int32)(unsafe.Add(a, uint32(Pr))) = Pt + 8
	rL = 0
	goto N
oy:
	O4 = m.G2
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O4))) = O6 - 4
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	Bw = O9
	goto oz
oA:
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(co)+83)))
	my = Pb
	Bx = base.B2i32(mx == 3082)
	goto oB
oC:
	if Bx|my&255 == 0 {
		BB = mx
		goto oH
	}
	Pd = base.B2i32(my&255 == 0)
	if my&255 == 0 {
		rJ = Pd
		goto ao
	}
	By = *(*int32)(unsafe.Add(a, uint32(co)+220))
	if By != 0 {
		rJ = By
		goto ao
	}
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(co)+320)) = mz
	*(*uint8)(unsafe.Add(a, uint32(co)+83)) = uint8(mz)
	Pe = *(*int32)(unsafe.Add(a, uint32(co)+328))
	Bz = Pe - 1
	*(*int32)(unsafe.Add(a, uint32(co)+328)) = Bz
	if Bz == mz {
		goto oK
	}
	rI = mz
oL:
	*(*uint16)(unsafe.Add(a, uint32(co)+332)) = uint16(rI)
	rJ = rI
ao:
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = 7
	rK = rJ
	goto oD
oK:
	Pf = int32(*(*uint16)(unsafe.Add(a, uint32(co)+334)))
	rI = Pf
	goto oL
oE:
	m.StepsLeft = b - 1
	Fn1651(m, co, 7)
	a = m.M
	b = m.StepsLeft
	Ph = m.G1
	if Ph == 1 {
		goto oJ
	}
	goto oF
oG:
	rL = 7
	goto N
oI:
	Pk = *(*int32)(unsafe.Add(a, uint32(co)+72))
	rL = BB & Pk
	goto N
n6:
	*(*int32)(unsafe.Add(a, uint32(ap)+44)) = mA
	Pw = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	rO = Pw
	goto n7
n8:
	m.StepsLeft = b - 1
	Py = Fn1744(m, rO, 0)
	a = m.M
	b = m.StepsLeft
	Pz = m.G1
	if Pz == 1 {
		bP = rM
		bQ = bz
		bR = dP
		bS = dN
		bT = bA
		bU = mA
		bV = rO
		bW = rN
		bX = dO
		b5 = ex
		bY = 14
		goto c
	}
	goto v
n9:
	m.G0 = i5 + 16
	goto am
fj:
	PM = *(*int32)(unsafe.Add(a, _consts[38]))
	mB = base.B2i32(PM == 0)
	goto fk
fl:
	if mB != 0 {
		BG = mB
		rQ = ga
		goto fr
	}
	PO = *(*int32)(unsafe.Add(a, _consts[39]))
	mC = PO
	goto fm
fn:
	m.StepsLeft = b - 1
	PQ = m.T0[mC].(func(*base.Module, int32) int32)(m, cA)
	a = m.M
	b = m.StepsLeft
	PR = m.G1
	if PR == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = mC
		r = az
		s = cA
		t = bh
		u = ga
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 43
		goto a
	}
	rP = PQ
	goto fo
fp:
	PT = 18703064
	PU = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = PU - rP
	PV = 18703100
	PW = *(*int32)(unsafe.Add(a, _consts[41]))
	BE = PW - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = BE
	BF = BE
	goto fq
fs:
	PY = *(*int32)(unsafe.Add(a, _consts[42]))
	mD = PY
	goto ft
fu:
	m.StepsLeft = b - 1
	m.T0[mD].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	P0 = m.G1
	if P0 == 1 {
		l = bu
		n = cK
		o = i
		p = c
		J = bE
		q = mD
		r = az
		s = cA
		t = bh
		u = rQ
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = ew
		N = ci
		O = cj
		P = aV
		Q = as
		I = 44
		goto a
	}
	goto fv
fw:
	i9 = h + 280
	if uint64(as) <= 127 {
		goto oM
	}
	if uint64(as) <= 16383 {
		goto oN
	}
	m.StepsLeft = b - 1
	P4 = Fn1999(m, i9, as)
	a = m.M
	b = m.StepsLeft
	rR = P4
ap:
	BQ = i9
	fb = rR
	Ew = jN
	fc = 0
	goto fE
oM:
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(as)
	rR = 1
	goto ap
oN:
	BH = base.I32_wrap_i64(as)
	P2 = BH & 127
	*(*uint8)(unsafe.Add(a, uint32(i9)+1)) = uint8(P2)
	P3 = int32(uint32(BH)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(P3)
	rR = 2
	goto ap
fy:
	BN = BI
	BO = BK
	BP = BJ
	goto fD
fz:
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(as)
	rS = 1
	goto X
fA:
	BL = base.I32_wrap_i64(as)
	P6 = BL & 127
	*(*uint8)(unsafe.Add(a, uint32(mH)+1)) = uint8(P6)
	P7 = int32(uint32(BL)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(P7)
	rS = 2
	goto X
fB:
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(aV)
	rT = 1
	goto Y
fC:
	BM = base.I32_wrap_i64(aV)
	P9 = BM & 127
	*(*uint8)(unsafe.Add(a, uint32(ja)+1)) = uint8(P9)
	Qa = int32(uint32(BM)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(ja))) = uint8(Qa)
	rT = 2
	goto Y
fF:
	tk = base.I64_extend_i32_s(bh)
	if uint64(cj) <= uint64(ch) {
		goto oO
	}
	Ex = 0
oP:
	BR = base.B2i32(tk < base.I64_extend_i32_s(fc+fb)+(base.I64_extend_i32_u(az)+Ex))
	if BR == 0 {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+44)) = 267
	BY = *(*int32)(unsafe.Add(a, uint32(bu)))
	Qk = *(*int32)(unsafe.Add(a, uint32(BY)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = Qk
	mK = BY
	gc = h + 96
	gd = BR
	g7 = tk
	goto fG
oO:
	Ex = cj
	goto oP
oQ:
	if bl != 1 {
		goto oR
	}
	rV = az
oS:
	mJ = c + rV
	if uint64(as) <= 127 {
		goto oT
	}
	if uint64(as) <= 16383 {
		goto oU
	}
	m.StepsLeft = b - 1
	Qi = Fn1999(m, mJ, as)
	a = m.M
	b = m.StepsLeft
	rW = Qi
aq:
	rX = rW + rV
	if uint64(bE) < uint64(ch) {
		goto oV
	}
	rZ = rX
oW:
	jb = base.I32_wrap_i64(ci)
	BU = 0
	BV = base.B2i32(jb == BU)
	if BV == BU {
		goto oX
	}
	BX = BV
oY:
	cr = bu
	cQ = cK
	bF = bE
	dZ = BX
	bk = rZ + jb
	bv = ag
	c4 = bh
	b2 = jb
	bn = bh + jb
	a3 = af
	a4 = ai
	a5 = bM
	a6 = bl
	a7 = bN
	a8 = ao
	a9 = ad
	bG = ch
	bH = tk
	bI = ci
	bJ = cj
	bb = aV
	bc = as
	goto d
oR:
	mI = c + az
	if uint64(aV) <= 127 {
		goto oZ
	}
	if uint64(aV) <= 16383 {
		goto o0
	}
	m.StepsLeft = b - 1
	Qf = Fn1999(m, mI, aV)
	a = m.M
	b = m.StepsLeft
	rU = Qf
ar:
	rV = rU + az
	goto oS
oZ:
	*(*uint8)(unsafe.Add(a, uint32(mI))) = uint8(aV)
	rU = 1
	goto ar
o0:
	BS = base.I32_wrap_i64(aV)
	Qd = BS & 127
	*(*uint8)(unsafe.Add(a, uint32(mI)+1)) = uint8(Qd)
	Qe = int32(uint32(BS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mI))) = uint8(Qe)
	rU = 2
	goto ar
oT:
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(as)
	rW = 1
	goto aq
oU:
	BT = base.I32_wrap_i64(as)
	Qg = BT & 127
	*(*uint8)(unsafe.Add(a, uint32(mJ)+1)) = uint8(Qg)
	Qh = int32(uint32(BT)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(Qh)
	rW = 2
	goto aq
oV:
	rY = base.I32_wrap_i64(cj)
	if rY != 0 {
		goto o1
	}
o2:
	rZ = rX + rY
	goto oW
o1:
	Qj = *(*int32)(unsafe.Add(a, uint32(e)+72))
	base.MemoryCopy(m, c+rX, Qj+base.I32_wrap_i64(aV), rY)
	goto o2
oX:
	BW = c + bh
	base.MemoryCopy(m, c+rZ, BW, jb)
	BX = BW
	goto oY
fH:
	m.StepsLeft = b - 1
	Fn2767(m, mK, 16978527, gc)
	a = m.M
	b = m.StepsLeft
	Qm = m.G1
	if Qm == 1 {
		l = mK
		n = gc
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 45
		goto a
	}
	goto fI
fJ:
	Qo = *(*int32)(unsafe.Add(a, _consts[38]))
	mL = base.B2i32(Qo == 0)
	goto fK
fL:
	if mL != 0 {
		B3 = mL
		mN = gc
		goto fR
	}
	Qq = *(*int32)(unsafe.Add(a, _consts[39]))
	mM = Qq
	goto fM
fN:
	m.StepsLeft = b - 1
	Qs = m.T0[mM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	Qt = m.G1
	if Qt == 1 {
		l = mM
		n = gc
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 46
		goto a
	}
	r0 = Qs
	goto fO
fP:
	Qv = 18703064
	BZ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = BZ - r0
	Qw = 18703100
	Qx = *(*int32)(unsafe.Add(a, _consts[41]))
	B0 = Qx - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = B0
	B1 = B0
	B2 = BZ
	goto fQ
fS:
	Qz = *(*int32)(unsafe.Add(a, _consts[42]))
	jc = Qz
	goto fT
fU:
	m.StepsLeft = b - 1
	m.T0[jc].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	QB = m.G1
	if QB == 1 {
		l = jc
		n = mN
		o = i
		p = c
		J = bE
		q = gd
		r = az
		s = fc
		t = bh
		u = fb
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bM
		B = bl
		C = e
		D = bN
		E = ao
		F = ad
		G = j
		H = g
		K = ch
		L = g7
		N = ci
		O = cj
		P = aV
		Q = as
		I = 47
		goto a
	}
	goto fV
fW:
	r3 = 0
	B4 = base.B2i32(ge == 4)
	if B4 != r3 {
		Ey = base.I64_extend_i32_s(ai)
		Ez = Ey << 32
		EA = Ey - 1
		B5 = B4
		B6 = r3
		B7 = ai - 1
		EB = Ez - 4294967296
		EC = Ez
		br = base.I64_extend_i32_u(g) << 37
		goto fX
	}
	cr = aq
	cQ = bm
	bF = ol
	dZ = mO
	bk = ge
	bv = r3
	c4 = ge
	b2 = mP
	bn = ag
	a3 = af
	a4 = ai
	a5 = bZ
	a6 = b0
	a7 = cd
	a8 = ao
	a9 = ad
	bG = om
	bH = on
	bI = oo
	bJ = bo
	bb = bp
	bc = bq
	goto d
fZ:
	tl = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	Ca = base.B2i32(b6 <= tl)
	if b6 <= tl {
		jO = b6
		m1 = jd
		m2 = Ca
		m3 = je
		dR = gf
		cP = gf
		jP = tl
		c9 = op
		goto B
	}
	r4 = Ca
	cC = gf
	cE = b6 + br
	cF = op
	goto f0
f1:
	m.StepsLeft = b - 1
	QG = Fn2829(m, aq, cE)
	a = m.M
	b = m.StepsLeft
	QH = m.G1
	if QH == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = jd
		r = r4
		s = je
		t = gf
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 48
		goto a
	}
	bj = QG
	goto f2
f3:
	QJ = base.B2i32(bj == 0)
	if bj == 0 {
		jO = b6
		m1 = jd
		m2 = QJ
		m3 = je
		dR = bj
		cP = cC
		jP = cE
		c9 = cF
		goto B
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if Cb <= 3 {
		goto o3
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(bj)))
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+2)))
	QM = int32(*(*uint8)(unsafe.Add(a, uint32(Cc)+3)))
	Cd = QL<<8 | QM
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = Cd
	r5 = Cd
o4:
	mQ = base.B2i32(r5 < 4)
	mR = r5
	cp = Cb
	goto f4
o3:
	QK = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	r5 = QK
	goto o4
f5:
	if mQ == 0 {
		goto o5
	}
o6:
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = 267
	Ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	QP = *(*int32)(unsafe.Add(a, uint32(Ce)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = QP
	*(*int64)(unsafe.Add(a, uint32(h)+160)) = cE
	gg = h + 160
	mS = Ce
	goto f6
o5:
	QO = base.B2i32(mR <= cp)
	if mR <= cp {
		mW = mQ
		Ck = QO
		goto gm
	}
	goto o6
f7:
	m.StepsLeft = b - 1
	Fn2767(m, mS, 16978558, gg)
	a = m.M
	b = m.StepsLeft
	QR = m.G1
	if QR == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = gg
		r = mS
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 49
		goto a
	}
	goto f8
f9:
	QT = *(*int32)(unsafe.Add(a, _consts[38]))
	mT = base.B2i32(QT == 0)
	goto ga
gb:
	if mT != 0 {
		mV = gg
		Cj = mT
		goto gh
	}
	QV = *(*int32)(unsafe.Add(a, _consts[39]))
	mU = QV
	goto gc
gd:
	m.StepsLeft = b - 1
	QX = m.T0[mU].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	QY = m.G1
	if QY == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = gg
		r = mU
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 50
		goto a
	}
	r6 = QX
	goto ge
gf:
	Q0 = 18703064
	Cf = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = Cf - r6
	Q1 = 18703100
	Q2 = *(*int32)(unsafe.Add(a, _consts[41]))
	Cg = Q2 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = Cg
	Ch = Cf
	Ci = Cg
	goto gg
gi:
	Q4 = *(*int32)(unsafe.Add(a, _consts[42]))
	jf = Q4
	goto gj
gk:
	m.StepsLeft = b - 1
	m.T0[jf].(func(*base.Module, int32))(m, bj)
	a = m.M
	b = m.StepsLeft
	Q6 = m.G1
	if Q6 == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mV
		r = jf
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 51
		goto a
	}
	goto gl
gn:
	Q9 = *(*int32)(unsafe.Add(a, _consts[38]))
	mX = base.B2i32(Q9 == 0)
	goto gp
gq:
	if mX != 0 {
		mZ = mW
		Cp = mX
		goto gw
	}
	Rb = *(*int32)(unsafe.Add(a, _consts[39]))
	mY = Rb
	goto gr
gs:
	m.StepsLeft = b - 1
	Rd = m.T0[mY].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	Re = m.G1
	if Re == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mW
		r = mY
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 52
		goto a
	}
	r7 = Rd
	goto gt
gu:
	Rg = 18703064
	Cl = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = Cl - r7
	Rh = 18703100
	Ri = *(*int32)(unsafe.Add(a, _consts[41]))
	Cm = Ri - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = Cm
	Cn = Cl
	Co = Cm
	goto gv
gx:
	Rk = *(*int32)(unsafe.Add(a, _consts[42]))
	m0 = Rk
	goto gy
gz:
	m.StepsLeft = b - 1
	m.T0[m0].(func(*base.Module, int32))(m, bj)
	a = m.M
	b = m.StepsLeft
	Rm = m.G1
	if Rm == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = b6
		q = mZ
		r = m0
		s = cp
		t = bj
		u = cC
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cE
		L = cF
		N = br
		O = bo
		P = bp
		Q = bq
		I = 53
		goto a
	}
	goto gA
gB:
	EE = b6 - 1
	Cq = cC - 1
	EF = cF - 4294967296
	Cr = base.B2i32(cp == 4)
	if cp == 4 {
		b6 = EE
		jd = mZ
		B8 = Cr
		je = cp
		gf = Cq
		B9 = cC
		op = EF
		ED = cF
		goto fY
	}
	EG = EE
	Cs = Cr
	Ct = Cq
	EH = EF
	goto gC
gD:
	Cu = 4
	Cv = 0
	Cw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Cx = base.B2i32(cP != Cw)
	if cP != Cw {
		cr = aq
		cQ = bm
		bF = jO
		dZ = Cx
		bk = Cu
		bv = Cv
		c4 = dR
		b2 = cP
		bn = ag
		a3 = af
		a4 = ai
		a5 = bZ
		a6 = b0
		a7 = cd
		a8 = ao
		a9 = ad
		bG = jP
		bH = c9
		bI = br
		bJ = bo
		bb = bp
		bc = bq
		goto d
	}
	EI = c9 >> 32
	g8 = EI
	r8 = Cx
	dS = Cu
	dT = Cv
	cT = br + EI
	goto gE
gF:
	m4 = 0
	Rq = m.G1
	if Rq == 2 {
		goto o7
	}
	gh = aq
	Cy = m4
	r9 = m4
	Cz = m4
	oq = cT
o8:
	Rz = m.G1
	if Rz == 2 {
		goto o9
	}
	jh = m4
pa:
	RG = m.G1
	if RG == 0 {
		goto pb
	}
	sa = Cy
	gi = Cz
pc:
	RH = m.G1
	CC = 0
	if base.B2i32(RH == CC)|base.B2i32(jh == CC) != 0 {
		goto pd
	}
	cD = sa
pe:
	RK = m.G1
	if RK == 0 {
		goto pf
	}
	m5 = gh
	sc = r9
pg:
	RO = m.G1
	if base.B2i32(RO == 0)|base.B2i32(jh == 1) != 0 {
		goto ph
	}
pi:
	RQ = m.G1
	if RQ == 0 {
		goto pj
	}
	m6 = m5
	m7 = sc
pk:
	RS = m.G1
	if RS == 0 {
		goto pl
	}
	m8 = m7
pm:
	RU = m.G1
	if base.B2i32(RU == 0)|base.B2i32(jh == 2) != 0 {
		goto pn
	}
	sd = m8
po:
	RX = m.G1
	if RX == 0 {
		goto pp
	}
	CL = sd
pq:
	CM = CL
pr:
	R2 = m.G1
	if R2 == 0 {
		goto ps
	}
	se = CM
pt:
	R4 = m.G1
	if base.B2i32(R4 == 0)|base.B2i32(jh == 3) != 0 {
		goto pu
	}
pv:
	sf = m6
as:
	R6 = m.G1
	if R6 == 0 {
		goto pw
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Sg = m.G1
	if Sg == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = g8
		q = r8
		r = dS
		s = dT
		t = dR
		u = cP
		v = ag
		w = af
		x = d
		y = f
		z = ai
		A = bZ
		B = b0
		C = e
		D = cd
		E = ao
		F = ad
		G = j
		H = g
		K = cT
		L = c9
		N = br
		O = bo
		P = bp
		Q = bq
		I = 54
		goto a
	}
	b1 = CN
	goto gG
o7:
	Rr = m.G2
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	*(*int32)(unsafe.Add(a, uint32(Rr))) = Rt - 24
	Ru = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(Ru)))
	Rv = *(*int32)(unsafe.Add(a, uint32(jg)))
	Rw = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	Rx = *(*int32)(unsafe.Add(a, uint32(jg)+20))
	UP = *(*int64)(unsafe.Add(a, uint32(jg)+4))
	Ry = *(*int32)(unsafe.Add(a, uint32(jg)+16))
	gh = Rv
	Cy = Ry
	r9 = Rw
	Cz = Rx
	oq = UP
	goto o8
z:
	R7 = m.G2
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)))
	*(*int32)(unsafe.Add(a, uint32(R8))) = nc
	R9 = m.G2
	Sa = m.G2
	Sb = *(*int32)(unsafe.Add(a, uint32(Sa)))
	*(*int32)(unsafe.Add(a, uint32(R9))) = Sb + 4
	Sc = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(Sc)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = m9
	*(*int64)(unsafe.Add(a, uint32(ji)+4)) = oq
	*(*int32)(unsafe.Add(a, uint32(ji)+12)) = nb
	*(*int32)(unsafe.Add(a, uint32(ji)+16)) = na
	*(*int32)(unsafe.Add(a, uint32(ji)+20)) = gi
	Sd = m.G2
	Se = m.G2
	Sf = *(*int32)(unsafe.Add(a, uint32(Se)))
	*(*int32)(unsafe.Add(a, uint32(Sd))) = Sf + 24
	CN = 0
	goto at
o9:
	RA = m.G2
	RB = m.G2
	RC = *(*int32)(unsafe.Add(a, uint32(RB)))
	*(*int32)(unsafe.Add(a, uint32(RA))) = RC - 4
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	RF = *(*int32)(unsafe.Add(a, uint32(RE)))
	jh = RF
	goto pa
pb:
	CA = m.G0
	CB = CA - 16
	m.G0 = CB
	sa = CA
	gi = CB
	goto pc
pd:
	m.StepsLeft = b - 1
	RI = Fn2829(m, gh, oq)
	a = m.M
	b = m.StepsLeft
	RJ = m.G1
	if RJ == 1 {
		m9 = gh
		na = sa
		nb = r9
		nc = 0
		goto z
	}
	cD = RI
	goto pe
pf:
	if cD == 0 {
		goto px
	}
	CD = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if CD <= 3 {
		goto py
	}
	CE = *(*int32)(unsafe.Add(a, uint32(cD)))
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(CE)+2)))
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(CE)+3)))
	CF = RM<<8 | RN
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = CF
	sb = CF
pz:
	if sb < 4 {
		goto au
	}
	if CD < sb {
		goto au
	}
	sf = cD
	goto as
px:
	sf = 0
	goto as
py:
	RL = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	sb = RL
	goto pz
au:
	*(*int32)(unsafe.Add(a, uint32(gh)+44)) = 267
	CG = *(*int32)(unsafe.Add(a, uint32(gh)))
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+12))
	*(*int32)(unsafe.Add(a, uint32(gi)+8)) = CH
	*(*int64)(unsafe.Add(a, uint32(gi))) = oq
	m5 = CG
	sc = CH
	goto pg
ph:
	m.StepsLeft = b - 1
	Fn2767(m, m5, 16978558, gi)
	a = m.M
	b = m.StepsLeft
	CI = 1
	RP = m.G1
	if RP == CI {
		m9 = m5
		na = cD
		nb = sc
		nc = CI
		goto z
	}
	goto pi
pj:
	RR = *(*int32)(unsafe.Add(a, _consts[38]))
	CJ = 0
	m6 = CJ
	m7 = base.B2i32(RR == CJ)
	goto pk
pl:
	if m7 != 0 {
		CM = m7
		goto pr
	}
	RT = *(*int32)(unsafe.Add(a, _consts[39]))
	m8 = RT
	goto pm
pn:
	m.StepsLeft = b - 1
	RV = m.T0[m8].(func(*base.Module, int32) int32)(m, cD)
	a = m.M
	b = m.StepsLeft
	RW = m.G1
	if RW == 1 {
		m9 = m6
		na = cD
		nb = m8
		nc = 2
		goto z
	}
	sd = RV
	goto po
pp:
	RY = 18703064
	RZ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = RZ - sd
	R0 = 18703100
	R1 = *(*int32)(unsafe.Add(a, _consts[41]))
	CK = R1 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = CK
	CL = CK
	goto pq
ps:
	R3 = *(*int32)(unsafe.Add(a, _consts[42]))
	se = R3
	goto pt
pu:
	m.StepsLeft = b - 1
	m.T0[se].(func(*base.Module, int32))(m, cD)
	a = m.M
	b = m.StepsLeft
	R5 = m.G1
	if R5 == 1 {
		m9 = m6
		na = cD
		nb = se
		nc = 3
		goto z
	}
	goto pv
pw:
	m.G0 = gi + 16
	CN = sf
	goto at
gH:
	nd = r8
	goto gI
gJ:
	if nd != 0 {
		g9 = g8
		gj = nd
		gk = dR
		gl = cP
		gm = af
		gn = ai
		gp = bZ
		gq = b0
		gr = cd
		gs = ad
		ha = c9
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	CO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	CP = base.B2i32(el != CO)
	if el != CO {
		g9 = g8
		gj = CP
		gk = dR
		gl = cP
		gm = el
		gn = ai
		gp = bZ
		gq = b0
		gr = cd
		gs = ad
		ha = c9
		goto y
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	jj = Sj - el
	if jj <= 0 {
		nS = aq
		D2 = bm
		hh = g8
		gL = CP
		gM = dS
		gN = dT
		gO = dR
		gP = cP
		gQ = ag
		gR = el
		gS = f
		gT = ai
		gU = bZ
		gV = b0
		gW = jj
		et = b1
		gX = ad
		gY = j
		hi = cT
		hj = c9
		hk = br
		hl = bo
		hm = bp
		hn = bq
		goto h0
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	CR = el + CQ
	EJ = 0
	ne = 0
pA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = CR + ne
	sg = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	sh = sg & 255
	if 0 <= sg {
		nh = sh
		ni = 1
		nj = sg
		goto O
	}
	CS = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	jk = CS & 255
	if 0 <= CS {
		goto pB
	}
	CT = int32(*(*int8)(unsafe.Add(a, uint32(cq)+2)))
	if 0 <= CT {
		goto pC
	}
	dU = h + 280
	si = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	if 0 <= si {
		goto pD
	}
	CU = 255
	CV = si & CU
	CW = int32(*(*int8)(unsafe.Add(a, uint32(cq)+1)))
	sj = CW & CU
	if 0 <= CW {
		goto pE
	}
	CX = int32(*(*int8)(unsafe.Add(a, uint32(cq)+2)))
	jl = (CX&127 | CV<<14) & 2080895
	if 0 <= CX {
		goto pF
	}
	CY = int32(*(*int8)(unsafe.Add(a, uint32(cq)+3)))
	nf = (sj<<14 | CY&127) & 2080895
	if 0 <= CY {
		goto pG
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	sk = CZ | jl<<14
	C0 = base.I32_extend8_s(CZ)
	if 0 <= C0 {
		goto pH
	}
	C1 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+5)))
	sl = C1&255 | nf<<14
	ng = nf | jl<<7
	if 0 <= C1 {
		goto pI
	}
	C2 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+6)))
	C3 = C2&255 | sk<<14
	if 0 <= C2 {
		goto pJ
	}
	C5 = int32(*(*int8)(unsafe.Add(a, uint32(cq)+7)))
	C6 = C5&255 | sl<<14
	C7 = C3 & 2080895
	if 0 <= C5 {
		goto pK
	}
	Sk = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+8)))
	C8 = 15
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C6<<8&532709120|(Sk|C7<<(uint(C8)%32))) | base.I64_extend_i32_u(int32(uint32(C0)>>3)&C8|ng<<4)<<32
	dV = 9
s:
	Sl = *(*int32)(unsafe.Add(a, uint32(h)+280))
	nh = Sl & 2147483647
	ni = dV
	nj = jk
O:
	tm = base.I64_extend_i32_u(nh) + EJ
	sm = ne + ni
	Sm = base.B2i32(sm < jj)
	if sm < jj {
		EJ = tm
		ne = sm
		goto pA
	}
	EK = base.I64_extend_i32_s(el)
	cU = tm
	sn = ne
	so = base.B2i32(EK < tm)
	nk = Sm
	em = el
	dW = CR
	en = cq
	eo = nj
	ep = jj
	dX = CQ
	ey = EK
	goto gK
pB:
	nh = jk | sh<<7&16256
	ni = 2
	nj = jk
	goto O
pC:
	nh = sh<<14&2080768 | jk<<7&16256 | CT
	ni = 3
	nj = jk
	goto O
pD:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(si) & 255
	dV = 1
	goto s
pE:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(CV<<7&16256 | sj)
	dV = 2
	goto s
pF:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(jl | sj<<7&16256)
	dV = 3
	goto s
pG:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(nf | jl<<7)
	dV = 4
	goto s
pH:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(sk|nf<<7) | base.I64_extend_i32_u(int32(uint32(jl)>>18))<<32
	dV = 5
	goto s
pI:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(sl|sk<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ng)>>18))<<32
	dV = 6
	goto s
pJ:
	C4 = 7
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C3&-266354561|sl<<(uint(C4)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ng)>>11))<<32
	dV = C4
	goto s
pK:
	*(*int64)(unsafe.Add(a, uint32(dU))) = base.I64_extend_i32_u(C6&-266354561|C7<<7) | base.I64_extend_i32_u(int32(uint32(ng)>>4))<<32
	dV = 8
	goto s
gL:
	if so == 0 {
		goto pL
	}
pM:
	*(*int32)(unsafe.Add(a, uint32(aq)+44)) = 267
	C9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	Sp = *(*int32)(unsafe.Add(a, uint32(C9)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = Sp
	jm = h + 128
	jn = C9
	goto gM
pL:
	So = base.B2i32(3 < uint64(cU))
	if 3 < uint64(cU) {
		dY = sn
		Da = So
		goto gP
	}
	goto pM
gN:
	m.StepsLeft = b - 1
	Fn2767(m, jn, 16978527, jm)
	a = m.M
	b = m.StepsLeft
	Sr = m.G1
	if Sr == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = jm
		r = dS
		s = dT
		t = jn
		u = nk
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 55
		goto a
	}
	goto gO
gQ:
	nl = base.I32_wrap_i64(cU)
	if dY != 0 {
		goto pN
	}
pO:
	Su = *(*int32)(unsafe.Add(a, uint32(b1)))
	Db = 8
	Sv = nl<<(uint(Db)%32) | int32(uint32(nl&65280)>>(uint(Db)%32))
	*(*uint16)(unsafe.Add(a, uint32(Su)+2)) = uint16(Sv)
	Sw = *(*int32)(unsafe.Add(a, uint32(b1)))
	nm = dY + nl
	fd = Sw
	goto gR
pN:
	base.MemoryCopy(m, nl+dX, dW, dY)
	goto pO
gS:
	m.StepsLeft = b - 1
	Fn2791(m, aq, cT, fd, nm)
	a = m.M
	b = m.StepsLeft
	Sy = m.G1
	if Sy == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = dY
		r = dS
		s = dT
		t = nm
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 56
		goto a
	}
	goto gT
gU:
	SA = *(*int32)(unsafe.Add(a, uint32(e)+68))
	nn = base.B2i32(SA == 0)
	goto gV
gW:
	if nn != 0 {
		np = nn
		goto g0
	}
	SC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	no = SC
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn2870(m, aq, g, no)
	a = m.M
	b = m.StepsLeft
	SE = m.G1
	if SE == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = dY
		r = dS
		s = dT
		t = no
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 57
		goto a
	}
	goto gZ
g1:
	if dY != 0 {
		g9 = cU
		gj = dY
		gk = np
		gl = fd
		gm = em
		gn = dW
		gp = en
		gq = eo
		gr = ep
		gs = dX
		ha = ey
		goto y
	}
	SG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	nq = SG
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn2871(m, aq, g, nq)
	a = m.M
	b = m.StepsLeft
	SI = m.G1
	if SI == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = cU
		q = nq
		r = dS
		s = dT
		t = np
		u = fd
		v = ag
		w = em
		x = d
		y = f
		z = dW
		A = en
		B = eo
		C = e
		D = ep
		E = b1
		F = dX
		G = j
		H = g
		K = cT
		L = ey
		N = br
		O = bo
		P = bp
		Q = bq
		I = 58
		goto a
	}
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn1590(m, b1)
	a = m.M
	b = m.StepsLeft
	SK = m.G1
	if SK == 1 {
		l = aq
		n = bm
		o = i
		p = c
		J = g9
		q = gj
		r = dS
		s = dT
		t = gk
		u = gl
		v = ag
		w = gm
		x = d
		y = f
		z = gn
		A = gp
		B = gq
		C = e
		D = gr
		E = b1
		F = gs
		G = j
		H = g
		K = cT
		L = ha
		N = br
		O = bo
		P = bp
		Q = bq
		I = 59
		goto a
	}
	goto g6
g7:
	SM = *(*int32)(unsafe.Add(a, uint32(i)))
	nr = SM
	goto g8
g9:
	if nr != 0 {
		DW = cr
		jx = cQ
		hc = bF
		gD = nr
		gE = bk
		gF = bv
		gG = c4
		gH = b2
		gI = bn
		gJ = f
		gK = j
		hd = bG
		he = bH
		hf = bI
		hg = bJ
		goto hM
	}
	Dc = bn - bk
	eq = base.B2i32(0 <= Dc)
	c5 = Dc
	goto ha
hb:
	if eq != 0 {
		d0 = cr
		gt = cQ
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+44)) = 267
	Dd = *(*int32)(unsafe.Add(a, uint32(cr)))
	SP = *(*int32)(unsafe.Add(a, uint32(Dd)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = SP
	ns = Dd
	fe = h + 48
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn2767(m, ns, 16978527, fe)
	a = m.M
	b = m.StepsLeft
	SR = m.G1
	if SR == 1 {
		l = ns
		n = fe
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 60
		goto a
	}
	goto he
hf:
	ST = base.B2i32(d == 0)
	if d == 0 {
		aA = ST
		aB = fe
		aC = c
		aW = bF
		aD = eq
		aE = bk
		aF = bv
		aG = c5
		aH = b2
		aI = bn
		aJ = a3
		aK = d
		aL = f
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = j
		aU = g
		aX = bG
		aY = bH
		aZ = bI
		a0 = bJ
		a1 = bb
		a2 = bc
		goto b
	}
	SU = *(*int32)(unsafe.Add(a, _consts[38]))
	nt = base.B2i32(SU == 0)
	goto hg
hh:
	if nt != 0 {
		Di = nt
		nv = fe
		goto hn
	}
	SW = *(*int32)(unsafe.Add(a, _consts[39]))
	nu = SW
	goto hi
hj:
	m.StepsLeft = b - 1
	SY = m.T0[nu].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	SZ = m.G1
	if SZ == 1 {
		l = nu
		n = fe
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 61
		goto a
	}
	sp = SY
	goto hk
hl:
	S1 = 18703064
	De = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = De - sp
	S2 = 18703100
	S3 = *(*int32)(unsafe.Add(a, _consts[41]))
	Df = S3 - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = Df
	Dg = Df
	Dh = De
	goto hm
ho:
	S5 = *(*int32)(unsafe.Add(a, _consts[42]))
	jo = S5
	goto hp
hq:
	m.StepsLeft = b - 1
	m.T0[jo].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	S7 = m.G1
	if S7 == 1 {
		l = jo
		n = nv
		o = i
		p = c
		J = bF
		q = eq
		r = bk
		s = bv
		t = c5
		u = b2
		v = bn
		w = a3
		x = d
		y = f
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = j
		H = g
		K = bG
		L = bH
		N = bI
		O = bJ
		P = bb
		Q = bc
		I = 62
		goto a
	}
	goto hr
ht:
	nw = j - bn
	if nw <= 0 {
		goto av
	}
	if nw == 0 {
		goto av
	}
	base.MemoryCopy(m, c+bk, c+bn, nw)
av:
	sq = f - c5
	Dj = 8
	Dk = sq << (uint(Dj) % 32)
	Ta = Dk | int32(uint32(sq&65280)>>(uint(Dj)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(Ta)
	d1 = sq
	sr = nw
	nx = base.B2i32(gt <= 0)
	ss = Dk
	goto hu
hv:
	if nx != 0 {
		sV = gt
		tq = bF
		sW = bk
		sX = bv
		sY = c5
		sZ = sr
		s0 = nx
		s1 = ss
		s2 = j
		tr = bG
		ts = bH
		tt = bI
		tu = bJ
		goto aa
	}
	Dl = 0
	tn = 0
	st = Dl
	su = Dl
	sv = d1
	ez = base.I64_extend_i32_s(j)
	eA = base.I64_extend_i32_s(bv)
	eB = base.I64_extend_i32_u(c5)
	eC = base.I64_extend_i32_s(bk)
	goto hw
hx:
	EL = tn
	ny = st
	jp = su
	jq = sv
pP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = ny + d
	sw = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	sx = sw & 255
	if 0 <= sw {
		nB = sw
		gu = 1
		gv = sx
		goto P
	}
	Dm = int32(*(*int8)(unsafe.Add(a, uint32(ce)+1)))
	jr = Dm & 255
	if 0 <= Dm {
		goto pQ
	}
	Dn = int32(*(*int8)(unsafe.Add(a, uint32(ce)+2)))
	if 0 <= Dn {
		goto pR
	}
	d2 = h + 280
	sy = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if 0 <= sy {
		goto pS
	}
	Do = 255
	Dp = sy & Do
	Dq = int32(*(*int8)(unsafe.Add(a, uint32(ce)+1)))
	sz = Dq & Do
	if 0 <= Dq {
		goto pT
	}
	Dr = int32(*(*int8)(unsafe.Add(a, uint32(ce)+2)))
	js = (Dr&127 | Dp<<14) & 2080895
	if 0 <= Dr {
		goto pU
	}
	Ds = int32(*(*int8)(unsafe.Add(a, uint32(ce)+3)))
	nz = (sz<<14 | Ds&127) & 2080895
	if 0 <= Ds {
		goto pV
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+4)))
	sA = Dt | js<<14
	Du = base.I32_extend8_s(Dt)
	if 0 <= Du {
		goto pW
	}
	Dv = int32(*(*int8)(unsafe.Add(a, uint32(ce)+5)))
	sB = Dv&255 | nz<<14
	nA = nz | js<<7
	if 0 <= Dv {
		goto pX
	}
	Dw = int32(*(*int8)(unsafe.Add(a, uint32(ce)+6)))
	Dx = Dw&255 | sA<<14
	if 0 <= Dw {
		goto pY
	}
	Dz = int32(*(*int8)(unsafe.Add(a, uint32(ce)+7)))
	DA = Dz&255 | sB<<14
	DB = Dx & 2080895
	if 0 <= Dz {
		goto pZ
	}
	Td = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+8)))
	DC = 15
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(DA<<8&532709120|(Td|DB<<(uint(DC)%32))) | base.I64_extend_i32_u(int32(uint32(Du)>>3)&DC|nA<<4)<<32
	d3 = 9
t:
	Te = *(*int32)(unsafe.Add(a, uint32(h)+280))
	nB = jr
	gu = d3
	gv = Te & 2147483647
P:
	fr = base.I64_extend_i32_u(gv) + EL
	if ez < fr {
		DR = gv
		goto aw
	}
	if fr != eA {
		goto p0
	}
	DO = nB
	DP = ce
	sL = jp
	DQ = gv
	sM = jq
p1:
	sN = ny + gu
	if sN < gt {
		EL = fr
		ny = sN
		jp = sL
		jq = sM
		goto pP
	}
	DT = gt
	hb = fr
	gx = DO
	gy = DP
	gz = sN
	gA = sL
	gB = gu
	gC = DQ
	es = sM
	goto hB
p2:
	*(*int32)(unsafe.Add(a, uint32(d0)+44)) = 267
	DS = *(*int32)(unsafe.Add(a, uint32(d0)))
	Ty = *(*int32)(unsafe.Add(a, uint32(DS)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = Ty
	nF = DS
	tp = fr
	nG = h + 32
	sO = ce
	sP = ny
	sQ = jp
	sR = gu
	sS = DR
	sT = jq
	goto hy
pQ:
	nB = jr
	gu = 2
	gv = sx<<7&16256 | jr
	goto P
pR:
	nB = jr
	gu = 3
	gv = Dn | (sx<<14&2080768 | jr<<7&16256)
	goto P
pS:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sy) & 255
	d3 = 1
	goto t
pT:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(Dp<<7&16256 | sz)
	d3 = 2
	goto t
pU:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(js | sz<<7&16256)
	d3 = 3
	goto t
pV:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(nz | js<<7)
	d3 = 4
	goto t
pW:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sA|nz<<7) | base.I64_extend_i32_u(int32(uint32(js)>>18))<<32
	d3 = 5
	goto t
pX:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(sB|sA<<7&266354560) | base.I64_extend_i32_u(int32(uint32(nA)>>18))<<32
	d3 = 6
	goto t
pY:
	Dy = 7
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(Dx&-266354561|sB<<(uint(Dy)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(nA)>>11))<<32
	d3 = Dy
	goto t
pZ:
	*(*int64)(unsafe.Add(a, uint32(d2))) = base.I64_extend_i32_u(DA&-266354561|DB<<7) | base.I64_extend_i32_u(int32(uint32(nA)>>4))<<32
	d3 = 8
	goto t
aw:
	goto p2
p0:
	if eC < fr {
		goto p3
	}
	EM = 0
p4:
	jt = base.I32_wrap_i64(fr - EM)
	if jt < jp {
		DR = jt
		goto aw
	}
	b3 = c + jq
	ff = jt - jp
	if uint32(ff) <= 127 {
		goto p5
	}
	if uint32(ff) <= 16383 {
		goto p6
	}
	d6 = base.I64_extend_i32_u(ff)
	if uint64(d6) <= 72057594037927935 {
		goto p7
	}
	*(*uint8)(unsafe.Add(a, uint32(b3)+8)) = uint8(d6)
	sJ = base.I32_wrap_i64(d6)
	er = 128
	Tq = int32(uint32(sJ)>>8) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+7)) = uint8(Tq)
	Tr = int32(uint32(sJ)>>15) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+6)) = uint8(Tr)
	Ts = int32(uint32(sJ)>>22) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+5)) = uint8(Ts)
	Tt = base.I32_wrap_i64(int64(uint64(d6)>>29)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+4)) = uint8(Tt)
	Tu = base.I32_wrap_i64(int64(uint64(d6)>>36)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+3)) = uint8(Tu)
	Tv = base.I32_wrap_i64(int64(uint64(d6)>>43)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+2)) = uint8(Tv)
	Tw = base.I32_wrap_i64(int64(uint64(d6)>>50)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(Tw)
	Tx = base.I32_wrap_i64(int64(uint64(d6)>>57)) | er
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tx)
	DN = 9
p8:
	sK = DN
ax:
	DO = ff
	DP = b3
	sL = jt
	DQ = jt
	sM = sK + jq
	goto p1
p3:
	EM = eB
	goto p4
p5:
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ff)
	sK = 1
	goto ax
p6:
	Tf = ff & 127
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(Tf)
	Tg = int32(uint32(ff)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(Tg)
	sK = 2
	goto ax
p7:
	Th = m.G0
	ju = Th - 16
	to = d6
	jv = 1
	sC = ju + 3
	nC = 0
p9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ti = base.I32_wrap_i64(to) | 128
	*(*uint8)(unsafe.Add(a, uint32(nC+(ju+6)))) = uint8(Ti)
	sD = 1
	sE = nC + sD
	EN = int64(uint64(to) >> 7)
	if EN != 0 {
		to = EN
		jv = jv + sD
		sC = sC + sD
		nC = sE
		goto p9
	}
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+6)))
	Tk = Tj & 127
	*(*uint8)(unsafe.Add(a, uint32(ju)+6)) = uint8(Tk)
	DD = jv & 3
	DE = 0
	if 4 <= uint32(jv) {
		goto qa
	}
	DJ = nC
	DK = DE
qb:
	sG = b3 + DK
	sH = ju + 6 + DJ
	DL = DD
qc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(sH))))
	*(*uint8)(unsafe.Add(a, uint32(sG))) = uint8(Tp)
	sI = 1
	DM = DL - sI
	if DM != 0 {
		sG = sG + sI
		sH = sH - sI
		DL = DM
		goto qc
	}
qd:
	DN = sE
	goto p8
qa:
	gw = sC
	sF = DE
qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = b3 + sF
	DF = 3
	Tl = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DF))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(Tl)
	DG = 1
	DH = 2
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DH))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DG))) = uint8(Tm)
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(gw+DG))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DH))) = uint8(Tn)
	To = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	*(*uint8)(unsafe.Add(a, uint32(nD+DF))) = uint8(To)
	DI = 4
	nE = sF + DI
	if jv&-4 != nE {
		gw = gw - DI
		sF = nE
		goto qe
	}
	if DD == 0 {
		goto qd
	}
	DJ = nE ^ -1 + sE
	DK = nE
	goto qb
hz:
	m.StepsLeft = b - 1
	Fn2767(m, nF, 16978527, nG)
	a = m.M
	b = m.StepsLeft
	TA = m.G1
	if TA == 1 {
		l = d0
		n = nF
		o = i
		p = c
		J = tp
		q = d1
		r = nG
		s = sO
		t = sP
		u = sQ
		v = sR
		w = a3
		x = d
		y = sS
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = sT
		H = g
		K = ez
		L = eA
		N = eB
		O = eC
		P = bb
		Q = bc
		I = 63
		goto a
	}
	goto hA
hC:
	DU = *(*int32)(unsafe.Add(a, uint32(i)))
	if DU != 0 {
		nI = DU
		tv = hb
		nJ = gx
		nK = gy
		nL = gz
		nM = gA
		nN = gB
		nO = gC
		jw = es
		or = ez
		os = eA
		ot = eB
		ou = eC
		goto ab
	}
	TC = base.B2i32(d1 != es)
	if d1 != es {
		nI = TC
		tv = hb
		nJ = gx
		nK = gy
		nL = gz
		nM = gA
		nN = gB
		nO = gC
		jw = es
		or = ez
		os = eA
		ot = eB
		ou = eC
		goto ab
	}
	sU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if sU == 1 {
		sV = sU
		tq = hb
		sW = gx
		sX = gy
		sY = gz
		sZ = gA
		s0 = gB
		s1 = gC
		s2 = es
		tr = ez
		ts = eA
		tt = eB
		tu = eC
		goto aa
	}
	nH = sU
	goto hD
hE:
	m.StepsLeft = b - 1
	Fn2871(m, d0, g, nH)
	a = m.M
	b = m.StepsLeft
	TE = m.G1
	if TE == 1 {
		l = d0
		n = nH
		o = i
		p = c
		J = hb
		q = d1
		r = gx
		s = gy
		t = gz
		u = gA
		v = gB
		w = a3
		x = d
		y = gC
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = es
		H = g
		K = ez
		L = eA
		N = eB
		O = eC
		P = bb
		Q = bc
		I = 64
		goto a
	}
	goto hF
hG:
	DV = s2
	goto hH
hI:
	UQ = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	ov = UQ + base.I64_extend_i32_u(g)<<37
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn2791(m, d0, ov, c, jw)
	a = m.M
	b = m.StepsLeft
	TI = m.G1
	if TI == 1 {
		l = d0
		n = nI
		o = i
		p = c
		J = ov
		q = d1
		r = nJ
		s = nK
		t = nL
		u = nM
		v = nN
		w = a3
		x = d
		y = nO
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = jw
		H = g
		K = or
		L = os
		N = ot
		O = ou
		P = bb
		Q = bc
		I = 65
		goto a
	}
	goto hL
hN:
	TK = base.B2i32(d == 0)
	if d == 0 {
		aA = TK
		aB = jx
		aC = c
		aW = hc
		aD = gD
		aE = gE
		aF = gF
		aG = gG
		aH = gH
		aI = gI
		aJ = a3
		aK = d
		aL = gJ
		aM = a4
		aN = a5
		aO = a6
		aP = e
		aQ = a7
		aR = a8
		aS = a9
		aT = gK
		aU = g
		aX = hd
		aY = he
		aZ = hf
		a0 = hg
		a1 = bb
		a2 = bc
		goto b
	}
	TL = *(*int32)(unsafe.Add(a, _consts[38]))
	nP = base.B2i32(TL == 0)
	goto hO
hP:
	if nP != 0 {
		D1 = nP
		nR = jx
		goto hV
	}
	TN = *(*int32)(unsafe.Add(a, _consts[39]))
	nQ = TN
	goto hQ
hR:
	m.StepsLeft = b - 1
	TP = m.T0[nQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	TQ = m.G1
	if TQ == 1 {
		l = nQ
		n = jx
		o = i
		p = c
		J = hc
		q = gD
		r = gE
		s = gF
		t = gG
		u = gH
		v = gI
		w = a3
		x = d
		y = gJ
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = gK
		H = g
		K = hd
		L = he
		N = hf
		O = hg
		P = bb
		Q = bc
		I = 66
		goto a
	}
	s3 = TP
	goto hS
hT:
	TS = 18703064
	DX = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = DX - s3
	TT = 18703100
	TU = *(*int32)(unsafe.Add(a, _consts[41]))
	DY = TU - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = DY
	DZ = DY
	D0 = DX
	goto hU
hW:
	TW = *(*int32)(unsafe.Add(a, _consts[42]))
	jy = TW
	goto hX
hY:
	m.StepsLeft = b - 1
	m.T0[jy].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	TY = m.G1
	if TY == 1 {
		l = jy
		n = nR
		o = i
		p = c
		J = hc
		q = gD
		r = gE
		s = gF
		t = gG
		u = gH
		v = gI
		w = a3
		x = d
		y = gJ
		z = a4
		A = a5
		B = a6
		C = e
		D = a7
		E = a8
		F = a9
		G = gK
		H = g
		K = hd
		L = he
		N = hf
		O = hg
		P = bb
		Q = bc
		I = 67
		goto a
	}
	goto hZ
h1:
	*(*int32)(unsafe.Add(a, uint32(nS)+44)) = 267
	D3 = *(*int32)(unsafe.Add(a, uint32(nS)))
	T2 = *(*int32)(unsafe.Add(a, uint32(D3)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = T2
	nT = D3
	fg = h + 144
	goto h2
h3:
	m.StepsLeft = b - 1
	Fn2767(m, nT, 16978527, fg)
	a = m.M
	b = m.StepsLeft
	T4 = m.G1
	if T4 == 1 {
		l = nT
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 68
		goto a
	}
	goto h4
h5:
	T6 = *(*int32)(unsafe.Add(a, _consts[38]))
	nU = base.B2i32(T6 == 0)
	goto h6
h7:
	if nU != 0 {
		D6 = nU
		goto id
	}
	T8 = *(*int32)(unsafe.Add(a, _consts[39]))
	nV = T8
	goto h8
h9:
	m.StepsLeft = b - 1
	Ua = m.T0[nV].(func(*base.Module, int32) int32)(m, et)
	a = m.M
	b = m.StepsLeft
	Ub = m.G1
	if Ub == 1 {
		l = nV
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 69
		goto a
	}
	s4 = Ua
	goto ia
ib:
	Ud = 18703064
	Ue = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = Ue - s4
	Uf = 18703100
	Ug = *(*int32)(unsafe.Add(a, _consts[41]))
	D4 = Ug - 1
	*(*int32)(unsafe.Add(a, _consts[41])) = D4
	D5 = D4
	goto ic
ie:
	Ui = *(*int32)(unsafe.Add(a, _consts[42]))
	jz = Ui
	goto ig
ih:
	m.StepsLeft = b - 1
	m.T0[jz].(func(*base.Module, int32))(m, et)
	a = m.M
	b = m.StepsLeft
	Uk = m.G1
	if Uk == 1 {
		l = jz
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 70
		goto a
	}
	goto ii
ij:
	m.StepsLeft = b - 1
	Fn1590(m, d)
	a = m.M
	b = m.StepsLeft
	Um = m.G1
	if Um == 1 {
		l = jz
		n = fg
		o = i
		p = c
		J = hh
		q = gL
		r = gM
		s = gN
		t = gO
		u = gP
		v = gQ
		w = gR
		x = d
		y = gS
		z = gT
		A = gU
		B = gV
		C = e
		D = gW
		E = et
		F = gX
		G = gY
		H = g
		K = hi
		L = hj
		N = hk
		O = hl
		P = hm
		Q = hn
		I = 71
		goto a
	}
	goto ik
il:
	Uo = *(*int32)(unsafe.Add(a, uint32(h)+276))
	s5 = Uo
	goto im
in:
	m.StepsLeft = b - 1
	Fn2796(m, s5)
	a = m.M
	b = m.StepsLeft
	Uq = m.G1
	if Uq == 1 {
		l = s5
		n = aB
		o = i
		p = aC
		J = aW
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = aI
		w = aJ
		x = aK
		y = aL
		z = aM
		A = aN
		B = aO
		C = aP
		D = aQ
		E = aR
		F = aS
		G = aT
		H = aU
		K = aX
		L = aY
		N = aZ
		O = a0
		P = a1
		Q = a2
		I = 72
		goto a
	}
	goto io
ip:
	Us = *(*int32)(unsafe.Add(a, uint32(i)))
	m.G0 = h + 336
	m.StepsLeft = b
	return Us
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bJ, CT, CU, CV, CW, CX, a9, CY, CZ, C0, C1, C2, C3, C4, C5, C6 int32
	var C7, C8, C9, Da, Db, Dc, Dd, q4, q5, g0, q6, q7, q8, q9, ra, rb int32
	var rc, rd, re, rf, rg, rh, ri, De, Df, Dg, Dh, Di, Dj, Dk, rj, Dl int32
	var rk, rl, rm, rn, ro, rp, rq, i, z, c, o, g1, g2, g3, g, eq int32
	var a5, bo, j, p, dv, f, a0, l, Dm, rr, mF, fv, iS, Dn, Do, g4 int32
	var Dp, rs, mG, Dq, mH, rt, ru, mI, mJ, mK, rv, bp, Dr, rw, rx, cY int32
	var Ds, iT, iU, Dt, iV, Du, Dv, ry, rz, dw, Dw, iW, mL, Dx, Dy, mM int32
	var mN, cZ, rA, rB, dx, Dz, iX, mO, DA, DB, fw, rC, mP, DC, rD, rE int32
	var dy, DD, iY, mQ, DE, DF, c0, c1, iZ, mR, cI, DG, DH, DI, DJ, DK int32
	var rF, rG, rH, DL, rI, DM, DN, mS, mT, mU, mV, rJ, DO, rK, DP, DQ int32
	var rL, i0, g5, i1, mW, i2, DR, rM, DS, DT, bY, DU, rN, DV, rO, i3 int32
	var rP, DW, DX, rQ, mX, i4, rR, rS, rT, rU, rV, rW, dz, i5, g6, c2 int32
	var g7, cJ, g8, DY, i6, DZ, mY, D0, D1, fx, D2, rX, rY, i7, D3, i8 int32
	var rZ, D4, mZ, r0, i9, D5, D6, r1, m0, m1, g9, ja, jb, D7, r2, D8 int32
	var D9, er, Ea, r3, m2, jc, r4, r5, r6, r7, r8, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, Eb, Ec, r9, jd, sa, m3, m4, fy, m5, m6, c3, Ed, je int32
	var Ee, Ef, fz, jf, dA, jg, es, Eg, Eh, sb, sc, sd, se, Ei, et, ha int32
	var sf, hb, Ej, m7, sg, Ek, sh, si, jh, sj, m8, fA, El, sk, Em, eu int32
	var cK, hc, ev, fB, fC, aj, En, Eo, sl, Ep, Eq, dB, Er, sm, sn, ji int32
	var Es, so, sp, Et, m9, Eu, sq, sr, Ev, ss, Ew, Ex, st, hd, su, sv int32
	var na, nb, Ey, jj, jk, jl, jm, jn, Ez, EA, EB, nc, EC, nd, ne, jo int32
	var nf, ng, ED, sw, sx, he, dC, jp, cL, fD, EE, sy, EF, nh, EG, sz int32
	var sA, EH, sB, ni, sC, sD, ew, dD, jq, ex, ey, EI, sE, EJ, jr, a6 int32
	var EK, c4, sF, EL, ez, sG, eA, hf, EM, nj, sH, nk, sI, sJ, sK, sL int32
	var sM, bZ, c5, c6, sN, sO, nl, EN, EO, hg, sP, sQ, sR, EP, sS, js int32
	var EQ, sT, sU, ER, nm, ES, sV, nn, ET, EU, EV, EW, jt, sW, no, hh int32
	var np, nq, hi, EX, ju, sX, nr, fE, EY, sY, EZ, E0, E1, jv, jw, ns int32
	var nt, nu, jx, E2, sZ, E3, E4, eB, E5, s0, nv, s1, nw, jy, s2, s3 int32
	var nx, E6, hj, s4, s5, s6, s7, s8, s9, ta, eC, hk, eD, eE, eF, eG int32
	var eH, E7, E8, jz, E9, Fa, Fb, jA, Fc, Fd, tb, jB, tc, jC, fF, bh int32
	var cM, b0, ba, Fe, jD, Ff, td, te, ak, Fg, jE, fG, Fh, Fi, tf, Fj int32
	var Fk, Fl, dE, Fm, tg, th, Fn, cN, ti, tj, a7, Fo, jF, fH, Fp, Fq int32
	var tk, Fr, Fs, Ft, dF, Fu, tl, tm, Fv, jG, jH, tn, hl, Fw, to, Fx int32
	var tp, ny, nz, Fy, hm, Fz, nA, tq, tr, ts, tt, nB, FA, FB, hn, ho int32
	var jI, hp, eI, hq, dG, dH, FC, tu, FD, FE, FF, FG, FH, jJ, FI, FJ int32
	var FK, FL, nC, nD, jK, tv, FM, FN, FO, FP, FQ, FR, FS, nE, FT, FU int32
	var jL, FV, tw, FW, FX, jM, tx, FY, nF, FZ, ty, F0, F1, tz, tA, tB int32
	var F2, F3, F4, F5, F6, F7, jN, F8, F9, Ga, tC, Gb, jO, Gc, Gd, Ge int32
	var Gf, Gg, Gh, Gi, Gj, jP, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, tD, Gs int32
	var Gt, Gu, Gv, Gw, Gx, Gy, tE, Gz, GA, GB, GC, GD, tF, GE, cO, GF int32
	var tG, tH, nG, tI, jQ, tJ, tK, jR, tL, jS, tM, jT, GG, GH, nH, nI int32
	var nJ, nK, nL, GI, GJ, GK, GL, tN, hr, tO, hs, eJ, bi, bj, bk, bl int32
	var GM, jU, GN, GO, jV, GP, GQ, GR, tP, GS, GT, tQ, ht, tR, GU, GV int32
	var b1, tS, GW, nM, tT, tU, tV, GX, tW, jW, bq, tX, GY, nN, tY, GZ int32
	var G3, nO, tZ, t0, nP, G4, G5, G6, G7, fI, jX, fJ, jY, G8, t1, G9 int32
	var Ha, Hb, Hc, Hd, t2, He, Hf, eK, fK, Hg, Hh, Hi, Hj, Hk, Hl, Hm int32
	var t3, Hn, t4, Ho, Hp, t5, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, t6, Hy int32
	var Hz, HA, t7, HB, jZ, HC, j0, HD, HE, HF, t8, HG, j1, t9, hu, ua int32
	var ub, uc, ud, ue, ah, ai, ae, af, T, X, V, W, HH, uf, nQ, j2 int32
	var HI, ug, HJ, bb, j3, HK, uh, HL, ui, j4, br, uj, HM, nR, uk, HN int32
	var HO, nS, ul, um, nT, HP, HQ, HR, HS, hv, dI, j5, HT, un, HU, HV int32
	var HW, HX, HY, uo, HZ, H0, eL, fL, H1, H2, H3, H4, H5, H6, H7, up int32
	var H8, uq, H9, Ia, ur, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, us, Ij, Ik int32
	var Il, ut, Im, nU, In, Io, Ip, Iq, Ir, Is, It, Iu, j6, Iv, Iw, Ix int32
	var Iy, Iz, IA, IB, IC, uu, ID, IE, IF, IG, IH, II, IJ, uv, IK, IL int32
	var IM, IN, IO, uw, IP, j7, IQ, j8, IR, IS, IT, ux, IU, j9, uy, hw int32
	var uz, uA, uB, uC, uD, c7, c8, c9, da, IV, IW, uE, hx, uF, fM, fN int32
	var IX, ka, IY, IZ, I0, kb, I1, ch, uG, I2, uH, I3, uI, kc, bs, uJ int32
	var I4, nV, uK, I5, I6, nW, uL, nX, nY, uM, I7, hy, kd, nZ, ke, I8 int32
	var I9, Ja, uN, Jb, kf, uO, hz, uP, uQ, uR, uS, uT, cP, cQ, cR, cS int32
	var Jc, Jd, uU, hA, uV, fO, fP, Je, kg, Jf, Jg, uW, Jh, ci, uX, Ji int32
	var uY, Jj, uZ, kh, bt, u0, Jk, n0, u1, Jl, Jm, n1, u2, n2, n3, u3 int32
	var Jn, hB, ki, n4, kj, Jo, Jp, Jq, u4, Jr, kk, u5, hC, u6, u7, u8 int32
	var u9, va, cj, ck, bS, bT, Js, vb, fQ, kl, Jt, Ju, n5, Jv, vc, vd int32
	var n6, n7, km, hD, n8, Jw, kn, eM, Jx, ve, vf, vg, vh, vi, n9, vj int32
	var Jy, eN, oa, ob, Jz, vk, vl, JA, ko, kp, kq, vm, db, hE, JB, vn int32
	var vo, JC, bc, kr, b2, cT, al, dc, oc, fR, JD, dd, JE, vp, od, JF int32
	var vq, vr, JG, oe, vs, JH, JI, JJ, vt, JK, vu, vv, of, og, cl, JL int32
	var vw, JM, JN, de, JO, vx, oh, JP, vy, vz, JQ, oi, vA, JR, JS, JT int32
	var vB, JU, vC, vD, oj, ks, vE, vF, vG, vH, vI, vJ, vK, hF, hG, eO int32
	var dJ, JV, JW, kt, JX, eP, hH, JY, ok, vL, ol, vM, om, vN, vO, JZ int32
	var hI, hJ, eQ, eR, J0, vP, J1, vQ, ku, on, oo, vR, vS, kv, kw, aF int32
	var fS, df, hK, cm, bU, J2, J3, J4, J5, J6, J7, J8, dK, kx, eS, vT int32
	var hL, vU, hM, op, oq, vV, vW, ky, vX, hN, vY, vZ, J9, Ka, v0, hO int32
	var v1, eT, or, v2, v3, v4, os, v5, v6, Kb, Kc, kz, kA, kB, fT, dL int32
	var Kd, v7, Ke, Kf, dg, Kg, v8, Kh, fU, ot, v9, fV, fW, fX, fY, fZ int32
	var f0, Ki, wa, ou, wb, ov, kC, ow, hP, Kj, wc, wd, eU, eV, dM, eW int32
	var dN, dO, dP, Kk, Kl, ox, we, Km, wf, wg, wh, oy, oz, kD, kE, wi int32
	var hQ, wj, wk, wl, wm, wn, wo, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var Kn, wp, Ko, wq, wr, hR, oA, bu, dQ, bv, bd, bw, be, bf, Kp, kF int32
	var Kq, ws, Kr, ag, kG, Ks, Kt, hS, Ku, wt, wu, oB, kH, wv, hT, ww int32
	var wx, Kv, Kw, wy, wz, oC, wA, wB, oD, wC, f1, Kx, kI, wD, hU, wE int32
	var wF, Ky, Kz, kJ, kK, KA, wG, KB, KC, f2, KD, wH, wI, wJ, wK, oE int32
	var wL, wM, wN, wO, wP, wQ, wR, KE, KF, KG, kL, wS, hV, wT, wU, wV int32
	var oF, wW, wX, wY, wZ, w0, cw, cx, cy, cz, cA, KH, w1, KI, w2, w3 int32
	var dR, w4, f3, w5, dS, KJ, w6, hW, hX, KK, KL, kM, w7, KM, w8, KN int32
	var kN, w9, kO, xa, eX, f4, KO, dT, xb, KP, xc, KQ, oG, xd, KR, kP int32
	var xe, oH, kQ, eY, kR, xf, kS, oI, xg, xh, xi, xj, xk, kT, kU, hY int32
	var f5, kV, hZ, KS, KT, xl, h0, h1, xm, kW, oJ, xn, oK, KU, KV, KW int32
	var kX, kY, KX, xo, KY, KZ, dU, K0, xp, xq, xr, oL, oM, xs, oN, xt int32
	var oO, oP, oQ, oR, oS, oT, K1, oU, xu, oV, f6, oW, oX, oY, K2, K3 int32
	var xv, kZ, k0, xw, k1, oZ, xx, o0, K4, K5, K6, k2, k3, K7, xy, K8 int32
	var K9, f7, La, xz, xA, xB, o1, o2, xC, o3, xD, o4, o5, k4, xE, xF int32
	var xG, xH, xI, xJ, dV, dW, bx, by, bz, bA, bB, Lb, h2, h3, h4, xK int32
	var Lc, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, Ld int32
	var xZ, x0, h5, h6, f8, h7, x1, x2, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, Le, Lf, dX, Lg, x3, x4, x5, x6, x7, bm, b3, aX, b4 int32
	var x8, x9, dY, f9, dZ, b5, b6, d0, b7, b8, b9, ca, cb, Lh, cB, Li int32
	var ya, Lj, Lk, Ll, Lm, Ln, yb, Lo, yc, yd, ye, o6, o7, yf, ga, Lp int32
	var yg, eZ, ik, yh, Lq, yi, Lr, o8, yj, Ls, Lt, Lu, Lv, Lw, gb, yk int32
	var Lx, yl, Ly, o9, ym, yn, Lz, yo, LA, LB, yp, k5, k6, gc, il, gd int32
	var e0, LC, pa, LD, LE, LF, LG, LH, e1, LI, LJ, LK, LL, LM, LN, LO int32
	var pb, k7, ge, k8, k9, yq, yr, LP, LQ, LR, LS, LT, LU, LV, gf, LW int32
	var LX, ys, LY, im, pc, LZ, yt, L0, L2, d1, L6, la, L9, Ma, gg, Mb int32
	var Mc, yu, Md, in, Me, Mf, Mg, Mh, Mi, Mj, yv, yw, Mk, Ml, Mm, Mn int32
	var io, ip, iq, ir, Mo, Mp, Mq, Mr, Ms, Mt, e2, Mu, Mv, Mw, yx, Mx int32
	var e3, My, Mz, lb, MA, pd, pe, MB, MC, pf, MD, pg, yy, lc, is, yz int32
	var yA, gh, gi, e4, gj, yB, yC, gk, it, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, ME, d2, yD, MF, yE, MG, MH, yF, MI, ld, yG, iu, yH, yI int32
	var yJ, yK, yL, aG, aH, ao, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, MJ, yM, MK, yN, yO, n, cC, d, a1, iv, yP, gv int32
	var ph, e5, Y, cD, dh, Z, h, aa, ab, ac, ML, le, MM, d3, yQ, MN int32
	var MO, MP, MQ, yR, e6, iw, MR, yS, MS, yT, yU, yV, yW, pi, yX, MT int32
	var yY, gw, lf, d4, lg, yZ, MU, y0, MV, y1, MW, y2, y3, MX, y4, lh int32
	var e7, pj, gx, pk, MY, MZ, y5, pl, M0, y6, gy, pm, pn, M1, li, y7 int32
	var ix, y8, y9, za, M2, M3, zb, lj, po, M4, M5, M6, d5, M7, M8, zc int32
	var zd, ze, pp, M9, Na, zf, zg, zh, zi, zj, zk, zl, di, pq, pr, iy int32
	var ps, Nb, zm, zn, Nc, Nd, zo, zp, pt, Ne, zq, pu, zr, zs, zt, zu int32
	var zv, lk, zw, zx, zy, Nf, zz, ll, iz, lm, ln, lo, lp, Ng, Nh, Ni int32
	var zA, zB, zC, iA, pv, pw, px, Nj, lq, zD, py, gz, Nk, zE, zF, zG int32
	var zH, zI, d6, dj, cc, aY, cd, e, S, aZ, Nl, lr, Nm, ls, Nn, lt int32
	var No, cU, gA, d7, Np, zJ, pz, Nq, zK, zL, pA, Nr, Ns, lu, Nt, d8 int32
	var gB, Nu, zM, Nv, pB, zN, pC, pD, Nw, zO, zP, pE, Nx, zQ, Ny, zR int32
	var pF, ce, iB, gC, Nz, NA, zS, NB, NC, ND, NE, zT, pG, zU, pH, lv int32
	var iC, dk, cE, dl, dm, NF, NG, zV, zW, zX, zY, lw, pI, NH, pJ, NI int32
	var NJ, NK, NL, NM, gD, NN, NO, NP, NQ, NR, NS, lx, ly, lz, gE, zZ int32
	var z0, NT, NU, NV, NW, NX, NY, NZ, lA, N0, N1, pK, N2, z1, N3, d9 int32
	var pL, N4, z2, z3, N5, N6, e8, N7, z4, z5, N8, lB, pM, pN, N9, lC int32
	var Oa, z6, Ob, z7, Oc, pO, z8, pP, Od, pQ, Oe, Of, Og, Oh, lD, Oi int32
	var z9, Oj, Ok, Ol, Aa, pR, pS, pT, pU, pV, Om, On, Oo, Op, Oq, Or int32
	var gF, Os, Ot, Ou, Ab, Ov, Ac, Ad, gG, bV, Ow, Ox, Ae, pW, Oy, Oz int32
	var OA, Af, lE, OB, OC, OD, Ag, pX, cV, Ah, Ai, Aj, Ak, OE, OF, OG int32
	var OH, OI, Al, pY, Am, pZ, lF, iD, ea, cW, eb, ec, OJ, OK, An, Ao int32
	var Ap, Aq, lG, p0, OL, p1, OM, ON, OO, OP, OQ, gH, OR, OS, OT, OU int32
	var OV, OW, lH, lI, lJ, gI, Ar, As, OX, OY, OZ, O0, O1, O2, O3, lK int32
	var O4, O5, p2, O6, At, O7, ed, p3, O8, Au, Av, O9, Pa, e9, Pb, Aw int32
	var Ax, Pc, lL, p4, p5, Pd, lM, Pe, Ay, Pf, Az, Pg, p6, AA, p7, Ph int32
	var p8, Pi, Pj, Pk, Pl, lN, Pm, AB, Pn, Po, Pp, AC, p9, qa, qb, qc int32
	var qd, Pq, Pr, Ps, Pt, Pu, Pv, gJ, Pw, Px, Py, AD, Pz, AE, AF, iE int32
	var cf, PA, PB, AG, qe, PC, PD, PE, AH, qf, PF, PG, bC, bD, bE, bF int32
	var bG, bH, bI, PH, AI, PI, AJ, AK, AL, am, ee, a8, U, ad, k, PJ int32
	var aW, PK, a2, PL, AM, PM, AN, PN, a3, PO, AO, PP, PQ, AP, AQ, gK int32
	var qg, gL, AR, PR, AS, qh, AT, PS, qi, AU, qj, lO, qk, gM, PT, AV int32
	var bn, PU, AW, PV, AX, PW, AY, lP, ql, lQ, AZ, PX, A0, iF, A1, PY int32
	var A2, iG, A3, lR, gN, PZ, A4, fa, P0, A5, P1, P2, cF, cg, P3, A6 int32
	var P4, A7, P5, A8, lS, qm, gO, A9, P6, Ba, qn, Bb, P7, Bc, Bd, qo int32
	var lT, Be, qp, gP, P8, Bf, P9, qq, qr, fb, Qa, ef, Qb, Bg, Qc, Bh int32
	var Qd, Qe, Qf, lU, Qg, lV, iH, Qh, Bi, eg, Qi, Bj, Qj, Qk, Bk, Bl int32
	var Ql, Bm, a4, Qm, Bn, Qn, Bo, Qo, dn, Qp, eh, Bp, Qq, iI, Qr, Bq int32
	var ei, Qs, Br, Qt, Bs, Qu, iJ, gQ, lW, Qv, gR, lX, Qw, fc, Qx, Bt int32
	var Bu, Qy, lY, iK, do, gS, fd, bW, dp, dq, Qz, lZ, QA, QB, QC, QD int32
	var QE, l4, QF, QG, QH, QI, fe, Bv, Bw, Bx, QJ, QK, QL, QM, QN, QO int32
	var QP, l5, QQ, By, QR, l6, QS, QT, Bz, l7, gT, l8, QU, BA, QV, QW int32
	var ff, QX, l9, QY, QZ, BB, Q0, Q1, Q2, Q3, Q4, BC, Q5, qs, qt, qu int32
	var Q6, Q7, Q8, Q9, Ra, Rb, ma, Rc, Rd, Re, BD, Rf, mb, Rg, qv, Rh int32
	var Ri, Rj, Rk, Rl, Rm, Rn, cG, Ro, Rp, Rq, Rr, Rs, Rt, Ru, BE, Rv int32
	var qw, BF, iL, BG, BH, BI, gU, mc, md, me, BJ, Rw, qx, BK, mf, mg int32
	var qy, Rx, Ry, Rz, BL, BM, RA, RB, BN, RC, RD, BO, RE, RF, RG, RH int32
	var RI, RJ, BP, RK, RL, RM, RN, RO, BQ, RP, mh, RQ, RR, RS, RT, RU int32
	var RV, RW, RX, mi, RY, RZ, R0, R1, R2, R3, R4, R5, BR, R6, R7, R8 int32
	var R9, Sa, Sb, Sc, BS, Sd, Se, Sf, Sg, Sh, BT, Si, fg, Sj, mj, Sk int32
	var qz, qA, Sl, Sm, qB, Sn, So, Sp, Sq, BU, BV, BW, mk, ml, iM, iN int32
	var Sr, Ss, St, Su, Sv, Sw, mm, Sx, Sy, Sz, SA, gV, mn, iO, iP, SB int32
	var SC, SD, SE, SF, SG, SH, BX, SI, BY, SJ, BZ, qC, SK, SL, SM, SN int32
	var SO, gW, SP, SQ, SR, SS, ST, SU, mo, mp, mq, gX, B0, B1, SV, SW int32
	var SX, SY, SZ, S0, S1, mr, S2, S3, qD, S4, B2, S5, ej, qE, S6, B3 int32
	var B4, S7, S8, fh, S9, B5, B6, Ta, ms, qF, qG, Tb, mt, Tc, B7, Td int32
	var B8, Te, qH, B9, qI, Tf, qJ, Tg, Th, Ti, Tj, mu, Tk, Ca, Tl, Tm int32
	var Tn, Cb, qK, qL, qM, qN, qO, To, Tp, Tq, Tr, Ts, Tt, gY, Tu, Tv int32
	var Tw, Cc, Tx, Cd, Ty, Tz, TA, TB, TC, TD, TE, mv, TF, TG, TH, qP int32
	var TI, fi, TJ, mw, TK, qQ, qR, TL, TM, qS, TN, Ce, Cf, x, q, y int32
	var r, s, t, u, v, w, TO, iQ, Cg, TP, Ch, Ci, Cj, Ck, ek, cH int32
	var gZ, el, iR, dr, ds, dt, TQ, TR, Cl, TS, bX, Cm, TT, mx, Cn, Co int32
	var TU, qT, Cp, Cq, Cr, qU, qV, my, TV, qW, mz, mA, TW, Cs, qX, Ct int32
	var TX, Cu, Cv, mB, TY, Cw, Cx, qY, Cy, TZ, T0, Cz, CA, CB, CC, CD int32
	var CE, CF, CG, CH, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, an, aD, aE, T1, em, fj, du, fk, fl, fm, cX, en, eo, fn int32
	var fo, fp, fq, ep, fr, fs, ft, T2, T3, T4, mC, mD, T5, CI, T6, T7 int32
	var fu, T8, CJ, CK, CL, qZ, mE, CM, CN, CO, CP, CQ, q0, q1, q2, q3 int32
	var T9, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, Ua, Ub, Uc, Ud, Ue, Uf, bg, Ug, Uh, Ui int32
	var CR, Uj, CS, Uk int64
	_, _, _, _ = Ml, Of, Pj, Th
	bJ = 0
	CT = m.G1
	if CT == 2 {
		goto aN
	}
	q4 = l0
	q5 = l1
	g0 = l2
	q6 = l3
	q7 = bJ
	q8 = bJ
	q9 = bJ
	ra = bJ
	rb = bJ
	rc = bJ
	rd = bJ
	re = bJ
	rf = bJ
	rg = bJ
	rh = bJ
	ri = bJ
aO:
	De = m.G1
	if De == 2 {
		goto aP
	}
	rj = bJ
aQ:
	Dl = m.G1
	if Dl == 0 {
		goto aR
	}
	rm = q8
	rn = ra
	ro = re
	rp = rg
	rq = ri
aS:
	i = q4
	z = q5
	c = g0
	o = q6
	g1 = q7
	g2 = rm
	g3 = q9
	g = rn
	eq = rb
	a5 = rc
	bo = rd
	j = ro
	p = rj
	dv = rf
	f = rp
	a0 = rh
	l = rq
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dm = m.G1
	if Dm == 0 {
		goto aT
	}
	mF = g1
	fv = g2
	iS = g3
aU:
	Dn = m.G1
	if Dn == 0 {
		goto aV
	}
	mK = mF
	rv = fv
	bp = iS
aW:
	Dr = m.G1
	if Dr == 0 {
		goto aX
	}
	c0 = mK
	c1 = rv
	iZ = eq
	mR = bo
	cI = dv
aY:
	DG = m.G1
	if DG == 0 {
		goto aZ
	}
	i0 = c0
	g5 = bp
	i1 = iZ
	mW = a5
	i2 = mR
a0:
	DR = m.G1
	rM = 0
	if base.B2i32(DR == rM)|base.B2i32(p == rM) != 0 {
		goto a1
	}
	bY = i0
a2:
	DU = m.G1
	if DU == 0 {
		goto a3
	}
	rT = c1
	rU = g5
	rV = mW
	rW = a0
a4:
	dz = bY
	i5 = rT
	g6 = rU
	c2 = i1
	g7 = rV
	cJ = i2
	g8 = rW
C:
	DY = m.G1
	if DY == 0 {
		goto a5
	}
	i6 = i5
a6:
	DZ = m.G1
	if base.B2i32(DZ == 0)|base.B2i32(p == 1) != 0 {
		goto a7
	}
	fx = i6
a8:
	D2 = m.G1
	if D2 == 0 {
		goto a9
	}
	m0 = dz
	m1 = fx
	g9 = g6
	ja = g7
	jb = g8
ba:
	D7 = m.G1
	if base.B2i32(D7 == 0)|base.B2i32(p == 2) != 0 {
		goto bb
	}
	er = m0
bc:
	Ea = m.G1
	if Ea == 0 {
		goto bd
	}
	r6 = m1
	r7 = g9
	r8 = c2
be:
	bK = er
	bL = r6
	bM = r7
	bN = r8
	bO = ja
	bP = cJ
	bQ = cI
	bR = jb
g:
	Eb = m.G1
	if Eb == 0 {
		goto bf
	}
	r9 = bK
bg:
	jd = r9
	sa = bL
	m3 = bM
	m4 = bN
	fy = bO
	m5 = bP
	m6 = bQ
	c3 = bR
bh:
	Ed = m.G1
	if Ed != 0 {
		goto bi
	}
	je = base.B2i32(jd != 23)
bj:
	Ee = m.G1
	if Ee == 0 {
		goto bk
	}
	eu = jd
	cK = je
	hc = m3
	ev = m4
	fB = fy
	fC = m5
	aj = m6
bl:
	En = m.G1
	if En == 0 {
		goto bm
	}
	jj = eu
	jk = cK
	jl = hc
	jm = ev
	jn = fB
bn:
	Ez = m.G1
	if base.B2i32(Ez == 0)|base.B2i32(p == 3) != 0 {
		goto bo
	}
	nc = jk
bp:
	EC = m.G1
	if EC == 0 {
		g1 = jj
		g2 = nc
		g3 = jl
		eq = jm
		a5 = jn
		bo = fC
		dv = aj
		a0 = c3
		goto u
	}
	nd = jj
	ne = nc
	jo = jl
	nf = jm
	ng = jn
bq:
	ED = m.G1
	if ED == 0 {
		goto br
	}
	sx = jo
bs:
	he = nd
	dC = ne
	jp = sx
	cL = nf
	fD = ng
D:
	EE = m.G1
	if EE == 0 {
		goto bt
	}
	ew = he
	dD = dC
	jq = jp
	ex = cL
	ey = fD
E:
	EI = m.G1
	if EI == 0 {
		goto bu
	}
	jr = jq
	a6 = fC
bv:
	EK = m.G1
	if EK == 0 {
		goto bw
	}
	jv = ew
	jw = dD
	ns = jr
	nt = ex
	nu = ey
	jx = c3
bx:
	E2 = m.G1
	if base.B2i32(E2 == 0)|base.B2i32(p == 4) != 0 {
		goto by
	}
	eB = jv
bz:
	E5 = m.G1
	if E5 == 0 {
		goto bA
	}
	s6 = jw
	s7 = ns
	s8 = nt
	s9 = nu
	ta = a6
bB:
	eC = eB
	hk = s6
	eD = s7
	eE = s8
	eF = s9
	eG = ta
	eH = jx
v:
	E7 = m.G1
	if E7 == 0 {
		goto bC
	}
	jz = hk
bD:
	E9 = m.G1
	if base.B2i32(E9 == 0)|base.B2i32(p == 5) != 0 {
		goto bE
	}
	jA = jz
bF:
	Fc = m.G1
	if Fc == 0 {
		goto bG
	}
	tb = eC
bH:
	jB = tb
	tc = jA
	jC = eD
	fF = eE
	bh = eF
	cM = eG
	b0 = aj
	ba = eH
bI:
	Fe = m.G1
	if Fe != 0 {
		goto bJ
	}
	jD = base.B2i32(jB != 55)
bK:
	Ff = m.G1
	if Ff == 0 {
		goto bL
	}
	hn = jB
	ho = jD
	jI = jC
	hp = fF
	eI = bh
	hq = cM
	dG = b0
	dH = ba
bM:
	FC = m.G1
	if base.B2i32(FC == 0)|base.B2i32(p == 6) != 0 {
		goto bN
	}
	jO = jI
bO:
	Gc = m.G1
	if base.B2i32(Gc == 0)|base.B2i32(p == 7) != 0 {
		goto bP
	}
	cO = jO
bQ:
	GF = m.G1
	if GF == 0 {
		goto bR
	}
	nI = hn
	nJ = ho
	nK = hp
	nL = hq
bS:
	GI = m.G1
	if base.B2i32(GI == 0)|base.B2i32(p == 8) != 0 {
		goto bT
	}
bU:
	GK = m.G1
	if GK == 0 {
		goto bV
	}
	tN = nI
bW:
	hr = tN
	tO = nJ
	hs = cO
	eJ = nK
	bi = eI
	bj = nL
	bk = dG
	bl = dH
bX:
	GM = m.G1
	if GM != 0 {
		goto bY
	}
	jU = base.B2i32(hr != 10)
bZ:
	GN = m.G1
	if GN == 0 {
		goto b0
	}
	jV = jU
b1:
	GP = m.G1
	if base.B2i32(GP == 0)|base.B2i32(p == 9) != 0 {
		goto b2
	}
	tP = jV
b3:
	GS = m.G1
	if GS == 0 {
		goto b4
	}
	tQ = hr
b5:
	ht = tQ
	tR = tP
b6:
	GU = m.G1
	if GU == 0 {
		goto b7
	}
	fI = ht
	jX = tR
	fJ = hs
	jY = eJ
b8:
	G8 = m.G1
	if base.B2i32(G8 == 0)|base.B2i32(p == 10) != 0 {
		goto b9
	}
	jZ = jY
ca:
	HC = m.G1
	if HC == 0 {
		goto cb
	}
	j0 = jX
cc:
	HD = m.G1
	if base.B2i32(HD == 0)|base.B2i32(p == 11) != 0 {
		goto cd
	}
	t8 = j0
ce:
	HG = m.G1
	if HG == 0 {
		goto cf
	}
	uc = fI
	ud = t8
	ue = fJ
cg:
	ah = uc
	ai = ud
	ae = ue
	af = jZ
	T = bi
	X = bj
	V = bk
	W = bl
c:
	HH = m.G1
	if HH == 0 {
		goto ch
	}
	nQ = ah
	j2 = ai
ci:
	HI = m.G1
	if HI == 0 {
		goto cj
	}
	bb = nQ
	j3 = j2
ck:
	HK = m.G1
	if HK == 0 {
		goto cl
	}
	hv = j3
	dI = ae
	j5 = af
cm:
	HT = m.G1
	if base.B2i32(HT == 0)|base.B2i32(p == 12) != 0 {
		goto cn
	}
	nU = j5
co:
	In = m.G1
	if base.B2i32(In == 0)|base.B2i32(p == 13) != 0 {
		goto cp
	}
	j7 = nU
cq:
	IQ = m.G1
	if IQ == 0 {
		goto cr
	}
	j8 = hv
cs:
	IR = m.G1
	if base.B2i32(IR == 0)|base.B2i32(p == 14) != 0 {
		goto ct
	}
	ux = j8
cu:
	IU = m.G1
	if IU == 0 {
		goto cv
	}
	uB = bb
	uC = ux
	uD = dI
cw:
	c7 = uB
	c8 = uC
	c9 = uD
	da = j7
l:
	IV = m.G1
	if IV == 0 {
		goto cx
	}
	uE = c7
cy:
	hx = uE
	uF = c8
	fM = c9
	fN = da
cz:
	IX = m.G1
	if IX != 0 {
		goto cA
	}
	ka = base.B2i32(hx != 45)
cB:
	IY = m.G1
	if IY == 0 {
		goto cC
	}
	kb = ka
cD:
	I1 = m.G1
	if I1 == 0 {
		goto cE
	}
	hy = hx
	kd = kb
	nZ = fM
	ke = fN
cF:
	I8 = m.G1
	if base.B2i32(I8 == 0)|base.B2i32(p == 15) != 0 {
		goto cG
	}
	uN = kd
cH:
	Jb = m.G1
	if Jb == 0 {
		goto cI
	}
	uR = hy
	uS = uN
	uT = nZ
cJ:
	cP = uR
	cQ = uS
	cR = uT
	cS = ke
k:
	Jc = m.G1
	if Jc == 0 {
		goto cK
	}
	uU = cP
cL:
	hA = uU
	uV = cQ
	fO = cR
	fP = cS
cM:
	Je = m.G1
	if Je != 0 {
		goto cN
	}
	kg = base.B2i32(hA != 26)
cO:
	Jf = m.G1
	if Jf == 0 {
		goto cP
	}
	hB = hA
	ki = kg
	n4 = fO
	kj = fP
cQ:
	Jo = m.G1
	if base.B2i32(Jo == 0)|base.B2i32(p == 16) != 0 {
		goto cR
	}
	u4 = ki
cS:
	Jr = m.G1
	if Jr == 0 {
		goto cT
	}
	u8 = hB
	u9 = u4
	va = n4
cU:
	cj = u8
	ck = u9
	bS = va
	bT = kj
h:
	Js = m.G1
	if Js == 0 {
		goto cV
	}
	fQ = cj
	kl = ck
cW:
	Jt = m.G1
	if Jt == 0 {
		goto cX
	}
	n6 = fQ
	n7 = kl
	km = bS
	hD = bT
	n8 = X
cY:
	Jw = m.G1
	if Jw == 0 {
		goto cZ
	}
	kv = n6
	kw = n7
	aF = km
	fS = hD
	df = T
	hK = n8
	cm = V
	bU = W
c0:
	J2 = m.G1
	if J2 == 0 {
		goto c1
	}
	kz = kv
	kA = kw
	kB = fS
	fT = df
	dL = hK
c2:
	Kd = m.G1
	if base.B2i32(Kd == 0)|base.B2i32(p == 17) != 0 {
		goto c3
	}
	dg = aF
c4:
	Kg = m.G1
	if Kg == 0 {
		goto c5
	}
	fV = kz
	fW = kA
	fX = dg
	fY = kB
	fZ = fT
	f0 = dL
F:
	Ki = m.G1
	if Ki == 0 {
		goto c6
	}
	ou = fV
	wb = fW
	ov = fX
	kC = fY
	ow = fZ
	hP = f0
c7:
	Kj = m.G1
	if Kj == 0 {
		goto c8
	}
	wd = wb
c9:
	eU = ou
	eV = wd
	dM = ov
	eW = g
	dN = kC
	dO = ow
	dP = hP
o:
	Kk = m.G1
	if Kk == 0 {
		goto da
	}
	wl = eU
	wm = eV
	wn = dM
	wo = eW
db:
	cn = wl
	co = wm
	cp = wn
	cq = wo
	cr = dN
	cs = dO
	ct = dP
	cu = cm
	cv = bU
i:
	Kn = m.G1
	if Kn == 0 {
		goto dc
	}
	wq = cn
	wr = co
dd:
	hR = wq
	oA = wr
	bu = cp
	dQ = cq
	bv = cr
	bd = cs
	bw = ct
	be = cu
	bf = cv
U:
	Kp = m.G1
	if Kp != 0 {
		goto de
	}
	kF = base.B2i32(hR != 9)
df:
	Kq = m.G1
	if Kq == 0 {
		goto dg
	}
	ag = hR
	kG = kF
dh:
	Ks = m.G1
	if Ks == 0 {
		goto di
	}
	hS = kG
dj:
	Ku = m.G1
	if Ku == 0 {
		goto dk
	}
	kJ = hS
	kK = dQ
dl:
	KA = m.G1
	if base.B2i32(KA == 0)|base.B2i32(p == 18) != 0 {
		goto dm
	}
	f2 = kJ
dn:
	KD = m.G1
	if KD == 0 {
		goto do
	}
	wQ = f2
	wR = kK
dp:
	KE = m.G1
	if KE == 0 {
		goto dq
	}
	wZ = wQ
	w0 = wR
dr:
	cw = ag
	cx = wZ
	cy = bu
	cz = w0
	cA = bv
j:
	KH = m.G1
	if KH == 0 {
		goto ds
	}
	w2 = cw
	w3 = cx
dt:
	dR = w2
	w4 = w3
	f3 = cy
	w5 = cz
	dS = cA
du:
	KJ = m.G1
	if KJ == 0 {
		goto dv
	}
	hW = w4
	hX = w5
dw:
	KK = m.G1
	if KK == 0 {
		goto dx
	}
	kT = dR
	kU = hW
	hY = f3
	f5 = hX
	kV = dS
	hZ = j
dy:
	KS = m.G1
	if KS == 0 {
		goto dz
	}
	xl = kU
	h0 = kV
	h1 = hZ
dA:
	xm = kT
	kW = xl
	oJ = hY
	xn = f5
	oK = bw
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KU = m.G1
	if KU == 0 {
		goto dC
	}
	kX = xm
	kY = xn
dD:
	KX = m.G1
	if base.B2i32(KX == 0)|base.B2i32(p == 19) != 0 {
		goto dE
	}
	dU = kX
dF:
	K0 = m.G1
	if K0 == 0 {
		goto dG
	}
	oQ = kW
	oR = oJ
	oS = kY
	oT = oK
dH:
	K1 = m.G1
	if K1 == 0 {
		dV = dU
		dW = oQ
		bx = oR
		by = oS
		bz = h0
		bA = oT
		bB = h1
		goto m
	}
	oU = dU
	xu = oQ
	oV = oR
	f6 = oS
	oW = h0
	oX = oT
	oY = h1
dI:
	K2 = m.G1
	if K2 == 0 {
		goto dJ
	}
	xv = xu
	kZ = oW
	k0 = oY
dK:
	xw = oU
	k1 = xv
	oZ = oV
	xx = f6
	o0 = oX
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K4 = m.G1
	if K4 == 0 {
		goto dM
	}
	k2 = xw
	k3 = xx
dN:
	K7 = m.G1
	if base.B2i32(K7 == 0)|base.B2i32(p == 20) != 0 {
		goto dO
	}
	f7 = k2
dP:
	La = m.G1
	if La == 0 {
		goto dQ
	}
	xF = f7
	xG = k1
	xH = oZ
	xI = k3
	xJ = o0
dR:
	dV = xF
	dW = xG
	bx = xH
	by = xI
	bz = kZ
	bA = xJ
	bB = k0
m:
	Lb = m.G1
	if Lb == 0 {
		goto dS
	}
	xN = dV
	xO = dW
dT:
	xP = xN
	xQ = xO
	xR = bx
	xS = by
	xT = bz
	xU = bd
	xV = bA
	xW = bB
	xX = be
	xY = bf
dU:
	Ld = m.G1
	if Ld == 0 {
		goto dV
	}
	x0 = xQ
dW:
	h5 = i
	h6 = z
	f8 = c
	h7 = o
	x1 = xP
	x2 = x0
	h8 = xR
	h9 = xS
	ia = xT
	ib = xU
	ic = xV
	id = xW
	ie = p
	ig = xX
	ih = f
	ii = xY
	ij = l
dX:
	Le = m.G1
	if Le == 0 {
		goto dY
	}
	x6 = x1
	x7 = x2
dZ:
	bm = h5
	b3 = h6
	aX = f8
	b4 = h7
	x8 = x6
	x9 = x7
	dY = h8
	f9 = h9
	dZ = ia
	b5 = ib
	b6 = ic
	d0 = id
	b7 = ie
	b8 = ig
	b9 = ih
	ca = ii
	cb = ij
d0:
	Lh = m.G1
	if Lh == 0 {
		goto d1
	}
	k5 = x8
	k6 = x9
	gc = dY
	il = f9
	gd = dZ
	e0 = d0
d2:
	LC = m.G1
	if base.B2i32(LC == 0)|base.B2i32(b7 == 21) != 0 {
		goto d3
	}
	e3 = k5
d4:
	My = m.G1
	if My == 0 {
		goto d5
	}
	lb = k6
d6:
	MA = m.G1
	if MA == 0 {
		goto d7
	}
	pe = lb
d8:
	MB = m.G1
	if base.B2i32(MB == 0)|base.B2i32(b7 == 22) != 0 {
		goto d9
	}
ea:
	pf = pe
V:
	MD = m.G1
	if MD == 0 {
		goto eb
	}
	gh = bm
	gi = b3
	e4 = aX
	gj = b4
	yB = e3
	yC = pf
	gk = gc
	it = il
	gl = gd
	gm = b5
	gn = b6
	gp = e0
	gq = b7
	gr = b8
	gs = b9
	gt = ca
	gu = cb
ec:
	ME = m.G1
	if ME == 0 {
		goto ed
	}
	yJ = yB
	yK = yC
	yL = it
ee:
	aG = gh
	aH = gi
	ao = e4
	aI = gj
	aJ = yJ
	aK = yK
	aL = gk
	aM = yL
	aN = gl
	aO = gm
	aP = gn
	aQ = gp
	aR = gq
	aS = gr
	aT = gs
	aU = gt
	aV = gu
e:
	MJ = m.G1
	if MJ == 0 {
		goto ef
	}
	yN = aJ
	yO = aK
eg:
	n = aG
	cC = aH
	d = ao
	a1 = aI
	iv = yN
	yP = yO
	gv = aL
	ph = aM
	e5 = aN
	Y = aO
	cD = aP
	dh = aQ
	Z = aR
	h = aS
	aa = aT
	ab = aU
	ac = aV
eh:
	ML = m.G1
	if ML != 0 {
		goto ei
	}
	le = base.B2i32(iv != 41)
ej:
	MM = m.G1
	if MM == 0 {
		goto ek
	}
	lh = iv
	e7 = le
	pj = gv
	gx = ph
	pk = e5
el:
	MY = m.G1
	if MY == 0 {
		goto em
	}
	gy = lh
	pm = pj
	pn = pk
en:
	M1 = m.G1
	if M1 == 0 {
		goto eo
	}
	lj = gy
	po = pm
ep:
	M4 = m.G1
	if base.B2i32(M4 == 0)|base.B2i32(Z == 23) != 0 {
		goto eq
	}
	d5 = lj
er:
	M7 = m.G1
	if M7 == 0 {
		goto es
	}
	zi = po
	zj = pn
	zk = cD
	zl = dh
et:
	di = d5
	pq = zi
	pr = zj
	iy = zk
	ps = zl
W:
	Nb = m.G1
	if Nb == 0 {
		goto eu
	}
	ll = di
	iz = e7
	lm = pq
	ln = gx
	lo = pr
	lp = ps
ev:
	Ng = m.G1
	if base.B2i32(Ng == 0)|base.B2i32(Z == 24) != 0 {
		goto ew
	}
ex:
	Ni = m.G1
	if Ni == 0 {
		d6 = cC
		dj = ll
		cc = iz
		aY = lm
		cd = ln
		e = lo
		S = iy
		aZ = lp
		goto n
	}
	zA = ll
	zB = iz
	zC = lm
	iA = ln
	pv = lo
	pw = iy
	px = lp
ey:
	Nj = m.G1
	if Nj == 0 {
		goto ez
	}
	zF = cC
	zG = zA
	zH = zB
	zI = zC
eA:
	d6 = zF
	dj = zG
	cc = zH
	aY = zI
	cd = iA
	e = pv
	S = pw
	aZ = px
n:
	Nl = m.G1
	if Nl != 0 {
		goto eB
	}
	lr = base.B2i32(a1 == 0)
eC:
	Nm = m.G1
	if Nm == 0 {
		goto eD
	}
	pF = lr
	ce = dj
	iB = cc
	gC = cd
eE:
	Nz = m.G1
	if Nz == 0 {
		goto eF
	}
	lv = pF
	iC = ce
	dk = iB
	cE = aY
	dl = gC
	dm = aZ
eG:
	NF = m.G1
	if NF == 0 {
		goto eH
	}
	pI = lv
eI:
	NH = m.G1
	if base.B2i32(NH == 0)|base.B2i32(Z == 25) != 0 {
		goto eJ
	}
	Ac = iC
eK:
	Ad = pI
	gG = a1
	bV = Ac
eL:
	Ow = m.G1
	if Ow == 0 {
		goto eM
	}
	pW = Ad
eN:
	Oy = m.G1
	if base.B2i32(Oy == 0)|base.B2i32(Z == 26) != 0 {
		goto eO
	}
eP:
	OA = m.G1
	if OA == 0 {
		goto eQ
	}
	lE = pW
eR:
	OB = m.G1
	if base.B2i32(OB == 0)|base.B2i32(Z == 27) != 0 {
		goto eS
	}
eT:
	OD = m.G1
	if OD == 0 {
		bC = lE
		bD = gG
		bE = bV
		bF = dk
		bG = cE
		bH = dl
		bI = dm
		goto f
	}
	Ag = lE
	pX = gG
	cV = bV
	Ah = dk
	Ai = cE
	Aj = dl
	Ak = dm
eU:
	OE = m.G1
	if OE == 0 {
		goto eV
	}
	lF = Ag
	iD = cV
	ea = Ah
	cW = Ai
	eb = Aj
	ec = Ak
eW:
	OJ = m.G1
	if OJ == 0 {
		goto eX
	}
	p0 = lF
eY:
	OL = m.G1
	if base.B2i32(OL == 0)|base.B2i32(Z == 28) != 0 {
		goto eZ
	}
	AE = iD
e0:
	AF = p0
	iE = pX
	cf = AE
e1:
	PA = m.G1
	if PA == 0 {
		goto e2
	}
	qe = AF
e3:
	PC = m.G1
	if base.B2i32(PC == 0)|base.B2i32(Z == 29) != 0 {
		goto e4
	}
e5:
	PE = m.G1
	if PE == 0 {
		goto e6
	}
	qf = qe
e7:
	PF = m.G1
	if base.B2i32(PF == 0)|base.B2i32(Z == 30) != 0 {
		goto e8
	}
e9:
	bC = qf
	bD = iE
	bE = cf
	bF = ea
	bG = cW
	bH = eb
	bI = ec
f:
	PH = m.G1
	if PH == 0 {
		goto fa
	}
	AJ = bC
	AK = bE
fb:
	AL = AJ
	am = bD
	ee = AK
	a8 = bF
	U = bG
	ad = bH
	k = bI
fc:
	PJ = m.G1
	if PJ != 0 {
		goto fd
	}
	aW = ee - 18
fe:
	PK = m.G1
	if PK == 0 {
		goto ff
	}
	lY = aW
	iK = ee
	do = a8
	gS = U
	fd = ad
	bW = e
	dp = k
	dq = h
fg:
	Qz = m.G1
	if base.B2i32(Qz == 0)|base.B2i32(Z == 31) != 0 {
		goto fh
	}
	mb = lY
fi:
	Rg = m.G1
	if base.B2i32(Rg == 0)|base.B2i32(Z == 32) != 0 {
		goto fj
	}
	mh = mb
fk:
	RQ = m.G1
	if base.B2i32(RQ == 0)|base.B2i32(Z == 33) != 0 {
		goto fl
	}
	fg = iK
fm:
	Sj = m.G1
	if Sj == 0 {
		goto fn
	}
	mj = mh
fo:
	Sk = m.G1
	if Sk == 0 {
		goto fp
	}
	qA = mj
fq:
	Sl = m.G1
	if base.B2i32(Sl == 0)|base.B2i32(Z == 34) != 0 {
		goto fr
	}
fs:
	qB = qA
X:
	Sn = m.G1
	if Sn == 0 {
		goto ft
	}
	mk = qB
	ml = fg
	iM = gS
	iN = fd
fu:
	Sr = m.G1
	if base.B2i32(Sr == 0)|base.B2i32(Z == 35) != 0 {
		goto fv
	}
	fi = ml
fw:
	TJ = m.G1
	if TJ != 0 {
		goto fx
	}
	mw = base.B2i32(fi == 0)
fy:
	TK = m.G1
	if TK == 0 {
		goto fz
	}
	qR = mw
fA:
	TL = m.G1
	if base.B2i32(TL == 0)|base.B2i32(Z == 36) != 0 {
		goto fB
	}
fC:
	qS = qR
Y:
	TN = m.G1
	if TN == 0 {
		goto fD
	}
	Cf = n
fE:
	x = Cf
	q = qS
	y = fi
	r = do
	s = iM
	t = iN
	u = bW
	v = dp
	w = dq
a:
	TO = m.G1
	if TO == 0 {
		goto fF
	}
	Ch = x
	Ci = y
	Cj = r
fG:
	Ck = Ch
	ek = q
	cH = Ci
	gZ = Cj
	el = s
	iR = t
	dr = u
	ds = v
	dt = w
fH:
	TQ = m.G1
	if TQ == 0 {
		goto fI
	}
	CB = Ck
	CC = ek
	CD = d
	CE = cH
	CF = gZ
	CG = el
	CH = iR
fJ:
	ap = CB
	aq = CC
	ar = CD
	as = am
	at = CE
	au = CF
	av = CG
	aw = CH
	ax = dr
	ay = Y
	az = S
	aA = ds
	aB = Z
	aC = dt
	an = aa
	aD = ab
	aE = ac
d:
	T1 = m.G1
	if T1 == 0 {
		goto fK
	}
	em = ap
	fj = aq
	du = ar
	fk = as
	fl = at
	fm = au
	cX = av
	en = aw
	eo = ax
	fn = ay
	fo = az
	fp = aA
	fq = aB
	ep = aC
	fr = an
	fs = aD
	ft = aE
p:
	T2 = m.G1
	if T2 == 0 {
		goto fL
	}
	mC = fl
	mD = fm
fM:
	T5 = m.G1
	if base.B2i32(T5 == 0)|base.B2i32(fq == 37) != 0 {
		goto fN
	}
	fu = mC
fO:
	T8 = m.G1
	if T8 == 0 {
		goto fP
	}
	CO = mD
	CP = cX
	CQ = eo
fQ:
	q0 = fu
	q1 = CO
	q2 = CP
	q3 = CQ
Z:
	T9 = m.G1
	if T9 == 0 {
		goto fR
	}
	m.StepsLeft = b
	return
aN:
	CU = m.G2
	CV = m.G2
	CW = *(*int32)(unsafe.Add(a, uint32(CV)))
	*(*int32)(unsafe.Add(a, uint32(CU))) = CW + -64
	CX = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(CX)))
	CY = *(*int32)(unsafe.Add(a, uint32(a9)))
	CZ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	C0 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	C1 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	C2 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	C3 = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	C4 = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	C5 = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	C6 = *(*int32)(unsafe.Add(a, uint32(a9)+36))
	C7 = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	C8 = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	C9 = *(*int32)(unsafe.Add(a, uint32(a9)+48))
	Da = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	Db = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	Dc = *(*int32)(unsafe.Add(a, uint32(a9)+60))
	Dd = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	q4 = CY
	q5 = Dd
	g0 = CZ
	q6 = C0
	q7 = C1
	q8 = C2
	q9 = C3
	ra = C4
	rb = C5
	rc = C6
	rd = C7
	re = C8
	rf = C9
	rg = Da
	rh = Db
	ri = Dc
	goto aO
b:
	Ua = m.G2
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)))
	*(*int32)(unsafe.Add(a, uint32(Ub))) = R
	Uc = m.G2
	Ud = m.G2
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)))
	*(*int32)(unsafe.Add(a, uint32(Uc))) = Ue + 4
	Uf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(Uf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = A
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(bg)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(bg)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(bg)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(bg)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(bg)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(bg)+48)) = N
	*(*int32)(unsafe.Add(a, uint32(bg)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(bg)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(bg)+60)) = Q
	Ug = m.G2
	Uh = m.G2
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)))
	*(*int32)(unsafe.Add(a, uint32(Ug))) = Ui - -64
	m.StepsLeft = b
	return
aP:
	Df = m.G2
	Dg = m.G2
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	*(*int32)(unsafe.Add(a, uint32(Df))) = Dh - 4
	Di = m.G2
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)))
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	rj = Dk
	goto aQ
aR:
	rk = m.G0
	rl = rk - 96
	m.G0 = rl
	rm = rk
	rn = g0 + 12
	ro = g0 + 24
	rp = rl
	rq = g0 + 28
	goto aS
aT:
	rr = *(*int32)(unsafe.Add(a, uint32(g)))
	mF = rr
	fv = rr - 7
	iS = 11
	goto aU
aV:
	switch fv {
	case 0:
		goto fS
	default:
		jd = mF
		sa = fv
		m3 = iS
		m4 = eq
		fy = a5
		m5 = bo
		m6 = dv
		c3 = a0
		goto bh
	case 5, 6:
		mI = fv
		mJ = iS
	case 7:
		goto fT
	}
aa:
	mK = c
	rv = mI
	bp = mJ
	goto aW
fS:
	Do = *(*int32)(unsafe.Add(a, uint32(j)))
	g4 = *(*int32)(unsafe.Add(a, uint32(Do)))
	if g4 == 0 {
		goto ab
	}
	if g4&3 != 0 {
		goto ab
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(g4)))
	mH = Dp & 31
ac:
	rt = 1
	ru = mH << (uint(rt) % 32)
	mI = ru
	mJ = ru | rt
	goto aa
fT:
	mI = fv
	mJ = 35
	goto aa
ab:
	rs = 1
	mG = base.I32_rotl(g4, int32(31))
	if base.B2i32(uint32(mG) <= 5)&(int32(base.Ui32(int32(43))>>(uint(mG)%32))&rs) == 0 {
		mH = g4&rs | 20
		goto ac
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(mG<<2)+uint32(_consts[44])))
	mH = Dq
	goto ac
aX:
	rw = mK
	rx = eq
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(rw+4)))
	Ds = base.B2i32(cY == 0)
	if cY == 0 {
		bK = cY
		bL = Ds
		bM = bp
		bN = rx
		bO = a5
		bP = bo
		bQ = dv
		bR = a0
		goto g
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cY)))
	iU = base.B2i32(iT&-2 != 2)
	if iT&-2 != 2 {
		rw = cY
		rx = iU
		goto fU
	}
	Dt = base.B2i32(iT != 2)
	if iT != 2 {
		bK = cY
		bL = Dt
		bM = bp
		bN = iU
		bO = a5
		bP = bo
		bQ = dv
		bR = a0
		goto g
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	if iV == 23 {
		goto fV
	}
	mM = cY
	mN = iU
	cZ = iV
fW:
	if cZ != 18 {
		fw = mM
		rC = mN
		mP = cZ
		goto fX
	}
	rA = mM
	rB = mN
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(rA+4)))
	Dz = base.B2i32(dx == 0)
	if dx == 0 {
		bK = dx
		bL = Dz
		bM = bp
		bN = rB
		bO = a5
		bP = bo
		bQ = cZ
		bR = a0
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dx)))
	mO = base.B2i32(iX&-2 != 2)
	if iX&-2 != 2 {
		rA = dx
		rB = mO
		goto fY
	}
	DA = base.B2i32(iX != 2)
	if iX != 2 {
		bK = dx
		bL = DA
		bM = bp
		bN = mO
		bO = a5
		bP = bo
		bQ = cZ
		bR = a0
		goto g
	}
	DB = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	fw = dx
	rC = mO
	mP = DB
fX:
	DC = base.B2i32(mP != 66)
	if mP != 66 {
		bK = fw
		bL = DC
		bM = bp
		bN = rC
		bO = a5
		bP = bo
		bQ = cZ
		bR = a0
		goto g
	}
	rD = fw
	rE = bo
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(rD+4)))
	DD = base.B2i32(dy == 0)
	if dy == 0 {
		bK = fw
		bL = dy
		bM = bp
		bN = DD
		bO = a5
		bP = rE
		bQ = cZ
		bR = a0
		goto g
	}
	iY = *(*int32)(unsafe.Add(a, uint32(dy)))
	mQ = base.B2i32(iY&-2 != 2)
	if iY&-2 != 2 {
		rD = dy
		rE = mQ
		goto fZ
	}
	DE = base.B2i32(iY != 2)
	if iY != 2 {
		bK = fw
		bL = dy
		bM = bp
		bN = DE
		bO = a5
		bP = mQ
		bQ = cZ
		bR = a0
		goto g
	}
	DF = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	c0 = fw
	c1 = dy
	iZ = DF - 15
	mR = mQ
	cI = cZ
	goto aY
fV:
	Du = *(*int32)(unsafe.Add(a, uint32(cY+24)))
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	ry = Dv
	rz = iU
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ry+4)))
	Dw = base.B2i32(dw == 0)
	if dw == 0 {
		bK = dw
		bL = Dw
		bM = bp
		bN = rz
		bO = a5
		bP = bo
		bQ = iV
		bR = a0
		goto g
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dw)))
	mL = base.B2i32(iW&-2 != 2)
	if iW&-2 != 2 {
		ry = dw
		rz = mL
		goto f0
	}
	Dx = base.B2i32(iW != 2)
	if iW != 2 {
		bK = dw
		bL = Dx
		bM = bp
		bN = mL
		bO = a5
		bP = bo
		bQ = iV
		bR = a0
		goto g
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(dw+12)))
	mM = dw
	mN = mL
	cZ = Dy
	goto fW
aZ:
	switch iZ {
	case 0:
		goto f1
	default:
		bK = c0
		bL = c1
		bM = bp
		bN = iZ
		bO = a5
		bP = mR
		bQ = cI
		bR = a0
		goto g
	case 6:
		goto f2
	}
ad:
	mU = c1 + 4
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	if mV != 0 {
		goto f3
	}
f4:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	DP = base.B2i32(rK&16 == 0)
	if rK&16 == 0 {
		goto f5
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	rL = DQ
f6:
	i0 = rL + 44
	g5 = mU
	i1 = mS
	mW = DP
	i2 = mT
	goto a0
ae:
	DM = *(*int32)(unsafe.Add(a, uint32(c0+32)))
	DN = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	mS = DM
	mT = DN
	goto ad
af:
	rF = c0 + 32
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(c0+28)))
	DL = *(*int32)(unsafe.Add(a, uint32(c1+24)))
	rI = *(*int32)(unsafe.Add(a, uint32(DL)))
	if rI != 0 {
		dz = rI
		i5 = c1
		g6 = rF
		c2 = rG
		g7 = a5
		cJ = rH
		g8 = a0
		goto C
	}
	mS = rG
	mT = rH
	goto ad
f2:
	DJ = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	if DK != bp {
		goto ae
	}
	goto af
f1:
	DH = *(*int32)(unsafe.Add(a, uint32(c0+24)))
	DI = *(*int32)(unsafe.Add(a, uint32(DH)))
	if DI != bp {
		goto af
	}
	goto ae
f3:
	rJ = *(*int32)(unsafe.Add(a, uint32(mV)))
	DO = base.B2i32(rJ == 1)
	if rJ == 1 {
		dz = mV
		i5 = c1
		g6 = mU
		c2 = mS
		g7 = DO
		cJ = mT
		g8 = a0
		goto C
	}
	goto f4
f5:
	rL = 0
	goto f6
a1:
	m.StepsLeft = b - 1
	DS = Fn5309(m, i0, 36)
	a = m.M
	b = m.StepsLeft
	DT = m.G1
	if DT == 1 {
		A = i
		B = z
		C = c
		D = o
		E = i0
		F = c1
		G = g5
		H = g
		I = i1
		J = mW
		K = i2
		L = j
		N = cI
		O = f
		P = a0
		Q = l
		R = 0
		goto b
	}
	bY = DS
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(bY))) = 1
	rN = 8
	DV = *(*int32)(unsafe.Add(a, uint32(i+rN)))
	rO = DV + 68
	i3 = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = i3 + 1
	rP = bY + 32
	DW = int32(*(*uint8)(unsafe.Add(a, uint32(rP))))
	DX = DW & 192
	*(*uint8)(unsafe.Add(a, uint32(rP))) = uint8(DX)
	rQ = bY + 4
	mX = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = mX
	*(*int32)(unsafe.Add(a, uint32(g5))) = bY
	CR = 4294967295
	*(*int64)(unsafe.Add(a, uint32(bY+24))) = CR
	*(*int64)(unsafe.Add(a, uint32(bY+16))) = CR
	*(*int32)(unsafe.Add(a, uint32(bY+rN))) = c1
	*(*int32)(unsafe.Add(a, uint32(bY+12))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rR = base.B2i32(i4 == 0)
	if i4 == 0 {
		dz = bY
		i5 = i4
		g6 = rR
		c2 = i1
		g7 = mX
		cJ = i2
		g8 = i3
		goto C
	}
	rS = i4 + 8
	*(*int32)(unsafe.Add(a, uint32(rS))) = bY
	rT = rS
	rU = rR
	rV = mX
	rW = i3
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = dz
	i6 = f + 80
	goto a6
a7:
	mY = 1
	m.StepsLeft = b - 1
	D0 = Fn5308(m, i, cJ, c2, 23, mY, i6)
	a = m.M
	b = m.StepsLeft
	D1 = m.G1
	if D1 == mY {
		A = i
		B = z
		C = c
		D = o
		E = dz
		F = i6
		G = g6
		H = g
		I = c2
		J = g7
		K = cJ
		L = j
		N = cI
		O = f
		P = g8
		Q = l
		R = mY
		goto b
	}
	fx = D0
	goto a8
a9:
	rX = 4
	rY = fx + rX
	i7 = c + rX
	D3 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = D3
	*(*int32)(unsafe.Add(a, uint32(i7))) = fx
	*(*int32)(unsafe.Add(a, uint32(fx+8))) = c
	i8 = *(*int32)(unsafe.Add(a, uint32(rY)))
	if i8 != 0 {
		goto f7
	}
f8:
	rZ = dz + 28
	D4 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	mZ = D4 + 1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = mZ
	r0 = 32
	i9 = dz + r0
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	D6 = D5 | r0
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(D6)
	r1 = base.B2i32(cI == 18)
	if cI == 18 {
		bK = i9
		bL = r1
		bM = i7
		bN = c2
		bO = mZ
		bP = cJ
		bQ = cI
		bR = i8
		goto g
	}
	m0 = i9
	m1 = r1
	g9 = i7
	ja = mZ
	jb = i8
	goto ba
f7:
	*(*int32)(unsafe.Add(a, uint32(i8+8))) = fx
	goto f8
bb:
	r2 = 0
	m.StepsLeft = b - 1
	D8 = Fn5305(m, i, cJ, c2, 9, r2, r2)
	a = m.M
	b = m.StepsLeft
	D9 = m.G1
	if D9 == 1 {
		A = i
		B = z
		C = c
		D = o
		E = m0
		F = m1
		G = g9
		H = g
		I = c2
		J = ja
		K = cJ
		L = j
		N = cI
		O = f
		P = jb
		Q = l
		R = 2
		goto b
	}
	er = D8
	goto bc
bd:
	r3 = er + 4
	m2 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = m2
	*(*int32)(unsafe.Add(a, uint32(g9))) = er
	*(*int32)(unsafe.Add(a, uint32(er+8))) = c
	jc = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = base.B2i32(jc == 0)
	if jc == 0 {
		bK = er
		bL = jc
		bM = r4
		bN = m2
		bO = ja
		bP = cJ
		bQ = cI
		bR = jb
		goto g
	}
	r5 = jc + 8
	*(*int32)(unsafe.Add(a, uint32(r5))) = er
	r6 = r5
	r7 = r4
	r8 = m2
	goto be
bf:
	Ec = *(*int32)(unsafe.Add(a, uint32(g)))
	r9 = Ec
	goto bg
bi:
	je = sa
	goto bj
bk:
	if je != 0 {
		jB = jd
		tc = je
		jC = m3
		fF = m4
		bh = fy
		cM = m5
		b0 = m6
		ba = c3
		goto bI
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(j)))
	fz = *(*int32)(unsafe.Add(a, uint32(Ef)))
	jf = fz + 4
	dA = *(*int32)(unsafe.Add(a, uint32(jf)))
	if dA == 0 {
		goto f9
	}
	jg = 0
	es = dA
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(es)))
	switch Eg - 2 {
	case 0:
		goto gb
	case 1:
		et = es
		ha = fy
		goto G
	case 2:
		goto gc
	default:
		sb = jg
	}
gd:
	sc = *(*int32)(unsafe.Add(a, uint32(es+4)))
	if sc != 0 {
		jg = sb
		es = sc
		goto ga
	}
	et = 0
	ha = fy
G:
	sf = c
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = *(*int32)(unsafe.Add(a, uint32(sf+4)))
	if hb != 0 {
		goto gf
	}
gg:
	m7 = base.B2i32(hb != et)
	if m7 == 0 {
		goto gh
	}
	Em = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = hb
	cK = et
	hc = Em
	ev = dA
	fB = base.B2i32(c == et)
	fC = jf
	aj = fz
	goto bl
f9:
	et = 0
	ha = fy
	goto G
gb:
	sd = es + 36
	se = int32(*(*uint16)(unsafe.Add(a, uint32(sd))))
	Ei = se | jg
	*(*uint16)(unsafe.Add(a, uint32(sd))) = uint16(Ei)
	et = es
	ha = se
	goto G
gc:
	Eh = int32(*(*uint16)(unsafe.Add(a, uint32(es+12))))
	sb = Eh | jg
	goto gd
gf:
	Ej = *(*int32)(unsafe.Add(a, uint32(hb)))
	if Ej&-2 != 2 {
		sf = hb
		goto ge
	}
	goto gg
gh:
	sg = fz + 28
	Ek = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = Ek - 1
	*(*int32)(unsafe.Add(a, uint32(sg))) = sh
	if sh != 0 {
		goto ag
	}
	si = *(*int32)(unsafe.Add(a, uint32(fz+8)))
	*(*int32)(unsafe.Add(a, uint32(si+4))) = dA
	if dA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(dA+8))) = si
ag:
	jh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	sj = 4
	m8 = jh + sj
	fA = *(*int32)(unsafe.Add(a, uint32(c+sj)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = fA
	El = base.B2i32(fA == 0)
	if fA == 0 {
		ap = El
		aq = m8
		ar = c
		as = o
		at = fA
		au = jh
		av = m7
		aw = g
		ax = dA
		ay = ha
		az = jf
		aA = j
		aB = p
		aC = fz
		an = f
		aD = c3
		aE = l
		goto d
	}
	sk = fA + 8
	*(*int32)(unsafe.Add(a, uint32(sk))) = jh
	ap = sk
	aq = m8
	ar = c
	as = o
	at = fA
	au = jh
	av = m7
	aw = g
	ax = dA
	ay = ha
	az = jf
	aA = j
	aB = p
	aC = fz
	an = f
	aD = c3
	aE = l
	goto d
bm:
	if fB != 0 {
		nd = eu
		ne = cK
		jo = hc
		nf = ev
		ng = fB
		goto bq
	}
	Eo = base.B2i32(hc != 2)
	if hc != 2 {
		ew = eu
		dD = cK
		jq = Eo
		ex = ev
		ey = fB
		goto E
	}
	sl = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	Ep = base.B2i32(sl != 23)
	if sl != 23 {
		he = eu
		dC = cK
		jp = Ep
		cL = ev
		fD = fB
		goto D
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(cK+24)))
	dB = *(*int32)(unsafe.Add(a, uint32(Eq)))
	Er = base.B2i32(aj == dB)
	if aj == dB {
		he = eu
		dC = cK
		jp = dB
		cL = ev
		fD = Er
		goto D
	}
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(cK+36))))
	if sm != 0 {
		he = eu
		dC = cK
		jp = dB
		cL = ev
		fD = sm
		goto D
	}
	sn = 28
	ji = aj + sn
	Es = *(*int32)(unsafe.Add(a, uint32(ji)))
	so = 1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Es - so
	sp = dB + sn
	Et = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = Et + so
	m9 = 32
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(aj+m9))))
	sq = Eu & m9
	sr = dB + m9
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(sr))))
	ss = sq | Ev
	*(*uint8)(unsafe.Add(a, uint32(sr))) = uint8(ss)
	Ew = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = dB
	Ex = *(*int32)(unsafe.Add(a, uint32(ji)))
	if Ex != 0 {
		na = ji
		nb = dB
		goto ah
	}
	st = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	hd = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(st+4))) = hd
	su = base.B2i32(hd == 0)
	if hd == 0 {
		na = hd
		nb = su
		goto ah
	}
	sv = hd + 8
	*(*int32)(unsafe.Add(a, uint32(sv))) = st
	na = sv
	nb = su
ah:
	Ey = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jj = na
	jk = Ey
	jl = nb
	jm = ss
	jn = sq
	goto bn
bo:
	m.StepsLeft = b - 1
	EA = Fn5392(m, i, z, jk)
	a = m.M
	b = m.StepsLeft
	EB = m.G1
	if EB == 1 {
		A = i
		B = z
		C = c
		D = o
		E = jj
		F = jk
		G = jl
		H = g
		I = jm
		J = jn
		K = fC
		L = j
		N = aj
		O = f
		P = c3
		Q = l
		R = 3
		goto b
	}
	nc = EA
	goto bp
br:
	sw = base.B2i32(jo != 2)
	if jo != 2 {
		ew = nd
		dD = ne
		jq = sw
		ex = nf
		ey = ng
		goto E
	}
	sx = sw
	goto bs
bt:
	sy = *(*int32)(unsafe.Add(a, uint32(dC+12)))
	EF = base.B2i32(sy != 10)
	if sy != 10 {
		ew = he
		dD = dC
		jq = EF
		ex = cL
		ey = fD
		goto E
	}
	nh = aj + 28
	EG = *(*int32)(unsafe.Add(a, uint32(nh)))
	sz = EG - 1
	*(*int32)(unsafe.Add(a, uint32(nh))) = sz
	if sz != 0 {
		ni = nh
		goto ai
	}
	sA = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, uint32(sA+4))) = cL
	EH = base.B2i32(cL == 0)
	if cL == 0 {
		ni = EH
		goto ai
	}
	sB = cL + 8
	*(*int32)(unsafe.Add(a, uint32(sB))) = sA
	ni = sB
ai:
	*(*int64)(unsafe.Add(a, uint32(g))) = 10
	sC = dC + 28
	Uj = *(*int64)(unsafe.Add(a, uint32(sC)))
	*(*int64)(unsafe.Add(a, uint32(l))) = Uj
	sD = *(*int32)(unsafe.Add(a, uint32(dC+36)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = sD
	g1 = sC
	g2 = sD
	g3 = ni
	eq = cL
	a5 = fD
	bo = fC
	dv = aj
	a0 = c3
	goto u
bu:
	sE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	EJ = *(*int32)(unsafe.Add(a, uint32(sE)))
	jr = base.B2i32(EJ != 2)
	a6 = sE
	goto bv
bw:
	if jr != 0 {
		eC = ew
		hk = dD
		eD = jr
		eE = ex
		eF = ey
		eG = a6
		eH = c3
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	sF = c4 - 15
	switch sF {
	case 0, 6:
	default:
		eC = ew
		hk = dD
		eD = sF
		eE = ex
		eF = ey
		eG = a6
		eH = c4
		goto v
	}
	EL = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	ez = *(*int32)(unsafe.Add(a, uint32(EL)))
	sG = *(*int32)(unsafe.Add(a, uint32(ez+4)))
	if sG == 0 {
		goto gi
	}
	eA = sG
	hf = 0
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EM = *(*int32)(unsafe.Add(a, uint32(eA)))
	nj = EM - 2
	switch nj {
	case 0:
		goto gk
	case 1:
		bZ = eA
		c5 = hf
		c6 = nj
		goto H
	case 2:
		goto gl
	default:
		nk = hf
		sI = nj
	}
gm:
	sJ = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	if sJ != 0 {
		eA = sJ
		hf = nk
		goto gj
	}
	bZ = 0
	c5 = nk
	c6 = sI
H:
	sN = base.B2i32(ew != bZ)
	if sN == 0 {
		goto gn
	}
	EZ = base.B2i32(dD != bZ)
	if dD != bZ {
		eC = sN
		hk = EZ
		eD = bZ
		eE = c5
		eF = c6
		eG = a6
		eH = c4
		goto v
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	E1 = *(*int32)(unsafe.Add(a, uint32(l)))
	jv = E1
	jw = E0
	ns = bZ
	nt = c5
	nu = c6
	jx = c4
	goto bx
gi:
	bZ = 0
	c5 = ex
	c6 = ey
	goto H
gk:
	sK = eA + 36
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(sK))))
	sM = sL | hf
	*(*uint16)(unsafe.Add(a, uint32(sK))) = uint16(sM)
	bZ = eA
	c5 = sM
	c6 = sL
	goto H
gl:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(eA+12))))
	nk = sH | hf
	sI = sH
	goto gm
gn:
	sO = 1
	nl = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	EN = *(*int32)(unsafe.Add(a, uint32(nl)))
	if EN == sO {
		goto gp
	}
	hg = sO
gq:
	sP = a6 + 12
	sQ = 21
	if c4 == sQ {
		goto gr
	}
	sR = sQ
gs:
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR
	EP = base.B2i32(ez == aj)
	if ez == aj {
		ap = EP
		aq = sP
		ar = c
		as = o
		at = hg
		au = nl
		av = bZ
		aw = g
		ax = c5
		ay = c6
		az = a6
		aA = j
		aB = p
		aC = aj
		an = f
		aD = c4
		aE = l
		goto d
	}
	sS = 28
	js = ez + sS
	EQ = *(*int32)(unsafe.Add(a, uint32(js)))
	sT = 1
	*(*int32)(unsafe.Add(a, uint32(js))) = EQ - sT
	sU = aj + sS
	ER = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sU))) = ER + sT
	nm = 32
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(ez+nm))))
	sV = ES & nm
	nn = aj + nm
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	EU = sV | ET
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(EU)
	EV = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	*(*int32)(unsafe.Add(a, uint32(EV))) = aj
	EW = *(*int32)(unsafe.Add(a, uint32(js)))
	if EW != 0 {
		np = sV
		nq = js
		hi = nn
		goto aj
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ez+8)))
	sW = 4
	no = jt + sW
	hh = *(*int32)(unsafe.Add(a, uint32(ez+sW)))
	*(*int32)(unsafe.Add(a, uint32(no))) = hh
	if hh == 0 {
		np = no
		nq = hh
		hi = jt
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(hh+8))) = jt
	np = no
	nq = hh
	hi = jt
aj:
	EX = base.B2i32(hg == 0)
	if hg == 0 {
		ap = EX
		aq = np
		ar = c
		as = o
		at = hg
		au = nq
		av = bZ
		aw = hi
		ax = c5
		ay = c6
		az = a6
		aA = j
		aB = p
		aC = aj
		an = f
		aD = c4
		aE = l
		goto d
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c+8)))
	sX = 4
	nr = ju + sX
	fE = *(*int32)(unsafe.Add(a, uint32(c+sX)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = fE
	EY = base.B2i32(fE == 0)
	if fE == 0 {
		ap = EY
		aq = nr
		ar = c
		as = o
		at = fE
		au = ju
		av = bZ
		aw = hi
		ax = c5
		ay = c6
		az = a6
		aA = j
		aB = p
		aC = aj
		an = f
		aD = c4
		aE = l
		goto d
	}
	sY = fE + 8
	*(*int32)(unsafe.Add(a, uint32(sY))) = ju
	ap = sY
	aq = nr
	ar = c
	as = o
	at = fE
	au = ju
	av = bZ
	aw = hi
	ax = c5
	ay = c6
	az = a6
	aA = j
	aB = p
	aC = aj
	an = f
	aD = c4
	aE = l
	goto d
gp:
	EO = *(*int32)(unsafe.Add(a, uint32(nl+28)))
	hg = base.B2i32(EO < 2)
	goto gq
gr:
	sR = 15
	goto gs
by:
	sZ = 0
	m.StepsLeft = b - 1
	E3 = Fn5305(m, i, jv, jw, 9, sZ, sZ)
	a = m.M
	b = m.StepsLeft
	E4 = m.G1
	if E4 == 1 {
		A = i
		B = z
		C = c
		D = o
		E = jv
		F = jw
		G = ns
		H = g
		I = nt
		J = nu
		K = a6
		L = j
		N = aj
		O = f
		P = jx
		Q = l
		R = 4
		goto b
	}
	eB = E3
	goto bz
bA:
	s0 = 8
	nv = *(*int32)(unsafe.Add(a, uint32(a6+s0)))
	*(*int32)(unsafe.Add(a, uint32(eB+s0))) = nv
	s1 = 4
	nw = eB + s1
	jy = a6 + s1
	s2 = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = s2
	s3 = 0
	nx = base.B2i32(nv == s3)
	if nx == s3 {
		goto gt
	}
	hj = s2
gu:
	s4 = base.B2i32(hj == 0)
	if hj == 0 {
		eC = eB
		hk = hj
		eD = s4
		eE = jy
		eF = nw
		eG = nx
		eH = jx
		goto v
	}
	s5 = hj + 8
	*(*int32)(unsafe.Add(a, uint32(s5))) = eB
	s6 = s5
	s7 = s4
	s8 = jy
	s9 = nw
	ta = nx
	goto bB
gt:
	*(*int32)(unsafe.Add(a, uint32(nv+4))) = eB
	E6 = *(*int32)(unsafe.Add(a, uint32(jy)))
	hj = E6
	goto gu
bC:
	E8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jz = E8
	goto bD
bE:
	m.StepsLeft = b - 1
	Fa = Fn5392(m, i, z, jz)
	a = m.M
	b = m.StepsLeft
	Fb = m.G1
	if Fb == 1 {
		A = i
		B = z
		C = c
		D = o
		E = eC
		F = jz
		G = eD
		H = g
		I = eE
		J = eF
		K = eG
		L = j
		N = aj
		O = f
		P = eH
		Q = l
		R = 5
		goto b
	}
	jA = Fa
	goto bF
bG:
	if jA != 0 {
		g1 = eC
		g2 = jA
		g3 = eD
		eq = eE
		a5 = eF
		bo = eG
		dv = aj
		a0 = eH
		goto u
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(g)))
	tb = Fd
	goto bH
bJ:
	jD = tc
	goto bK
bL:
	if jD != 0 {
		hr = jB
		tO = jD
		hs = jC
		eJ = fF
		bi = bh
		bj = cM
		bk = b0
		bl = ba
		goto bX
	}
	td = c
	te = jC
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(td+8)))
	Fg = base.B2i32(ak == 0)
	if ak == 0 {
		ah = ak
		ai = Fg
		ae = te
		af = fF
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ak)))
	fG = base.B2i32(jE&-2 != 2)
	if jE&-2 != 2 {
		td = ak
		te = fG
		goto gv
	}
	Fh = base.B2i32(jE != 2)
	if jE != 2 {
		ah = ak
		ai = Fh
		ae = fG
		af = fF
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	}
	Fi = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	tf = Fi - 7
	switch tf {
	case 0:
		goto gw
	default:
		ah = ak
		ai = tf
		ae = fG
		af = fF
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	case 5, 6:
		goto gx
	}
ak:
	ti = ak
	tj = cM
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ti+8)))
	Fo = base.B2i32(a7 == 0)
	if a7 == 0 {
		ah = ak
		ai = a7
		ae = Fo
		af = cN
		T = bh
		X = tj
		V = b0
		W = ba
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a7)))
	fH = base.B2i32(jF&-2 != 2)
	if jF&-2 != 2 {
		ti = a7
		tj = fH
		goto gy
	}
	Fp = base.B2i32(jF != 2)
	if jF != 2 {
		ah = ak
		ai = a7
		ae = Fp
		af = cN
		T = bh
		X = fH
		V = b0
		W = ba
		goto c
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	tk = Fq - 7
	switch tk {
	case 0:
		goto gz
	default:
		ah = ak
		ai = a7
		ae = tk
		af = cN
		T = bh
		X = fH
		V = b0
		W = ba
		goto c
	case 5, 6:
		goto gA
	}
gw:
	Fl = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	dE = *(*int32)(unsafe.Add(a, uint32(Fl)))
	Fm = base.B2i32(dE == 0)
	if dE == 0 {
		ah = ak
		ai = Fm
		ae = fG
		af = dE
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	}
	tg = dE & 3
	if tg != 0 {
		ah = ak
		ai = tg
		ae = fG
		af = dE
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	}
	th = *(*int32)(unsafe.Add(a, uint32(dE)))
	Fn = base.B2i32(th&31 != 5)
	if th&31 != 5 {
		ah = ak
		ai = Fn
		ae = fG
		af = dE
		T = bh
		X = cM
		V = b0
		W = ba
		goto c
	}
	cN = dE
	goto ak
gx:
	Fj = *(*int32)(unsafe.Add(a, uint32(ak+24)))
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	cN = Fk
	goto ak
al:
	jH = a7 + 8
	tn = *(*int32)(unsafe.Add(a, uint32(jH)))
	if tn == 0 {
		goto am
	}
	hl = tn
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(hl)))
	switch Fw - 1 {
	case 0:
		goto gC
	case 1:
		goto am
	default:
	}
gD:
	tp = *(*int32)(unsafe.Add(a, uint32(hl+8)))
	if tp != 0 {
		hl = tp
		goto gB
	}
am:
	ny = ak + 8
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	Fy = base.B2i32(nz == 0)
	if nz == 0 {
		nB = Fy
		goto an
	}
	hm = nz
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(hm)))
	nA = Fz - 1
	switch nA {
	case 0:
		goto gF
	case 1:
		nB = nA
		goto an
	default:
		ts = nA
	}
gG:
	tt = *(*int32)(unsafe.Add(a, uint32(hm+8)))
	if tt != 0 {
		hm = tt
		goto gE
	}
	nB = ts
an:
	FA = *(*int32)(unsafe.Add(a, uint32(j)))
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	hn = ak
	ho = a7
	jI = FB >> 1
	hp = cN
	eI = nB
	hq = jH
	dG = jG
	dH = ny
	goto bM
gz:
	Ft = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	dF = *(*int32)(unsafe.Add(a, uint32(Ft)))
	Fu = base.B2i32(dF == 0)
	if dF == 0 {
		ah = ak
		ai = a7
		ae = Fu
		af = cN
		T = bh
		X = fH
		V = dF
		W = ba
		goto c
	}
	tl = dF & 3
	if tl != 0 {
		ah = ak
		ai = a7
		ae = tl
		af = cN
		T = bh
		X = fH
		V = dF
		W = ba
		goto c
	}
	tm = *(*int32)(unsafe.Add(a, uint32(dF)))
	Fv = base.B2i32(tm&31 != 5)
	if tm&31 != 5 {
		ah = ak
		ai = a7
		ae = Fv
		af = cN
		T = bh
		X = fH
		V = dF
		W = ba
		goto c
	}
	jG = dF
	goto al
gA:
	Fr = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	jG = Fs
	goto al
gC:
	to = *(*int32)(unsafe.Add(a, uint32(hl+28)))
	Fx = base.B2i32(0 < to)
	if 0 < to {
		ah = ak
		ai = a7
		ae = hl
		af = cN
		T = Fx
		X = jH
		V = jG
		W = ba
		goto c
	}
	goto gD
gF:
	tq = *(*int32)(unsafe.Add(a, uint32(hm+28)))
	tr = base.B2i32(0 < tq)
	if 0 < tq {
		ah = ak
		ai = a7
		ae = hm
		af = cN
		T = tr
		X = jH
		V = jG
		W = ny
		goto c
	}
	ts = tr
	goto gG
bN:
	tu = 0
	FD = m.G1
	if FD == 2 {
		goto gH
	}
	nC = dG
	nD = hp
	jK = jI
	tv = tu
gI:
	FM = m.G1
	if FM == 2 {
		goto gJ
	}
	nE = tu
gK:
	FT = m.G1
	if FT == 0 {
		goto gL
	}
	jL = tv
gM:
	FV = m.G1
	tw = 0
	if base.B2i32(FV == tw)|base.B2i32(nE == tw) != 0 {
		goto gN
	}
	jM = jL
gO:
	if jK != 0 {
		goto gP
	}
	tx = 0
gQ:
	FY = m.G1
	if FY != 0 {
		goto gR
	}
	nF = tx
gS:
	FZ = m.G1
	if base.B2i32(FZ == 0)|base.B2i32(nE == 1) != 0 {
		goto gT
	}
gU:
	F1 = m.G1
	if F1 == 0 {
		goto gV
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Gb = m.G1
	if Gb == 1 {
		A = i
		B = z
		C = c
		D = o
		E = hn
		F = ho
		G = jI
		H = g
		I = hp
		J = eI
		K = hq
		L = j
		N = dG
		O = f
		P = dH
		Q = l
		R = 6
		goto b
	}
	jO = tC
	goto bO
gH:
	FE = m.G2
	FF = m.G2
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG - 16
	FH = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(FH)))
	FI = *(*int32)(unsafe.Add(a, uint32(jJ)))
	FJ = *(*int32)(unsafe.Add(a, uint32(jJ)+8))
	FK = *(*int32)(unsafe.Add(a, uint32(jJ)+12))
	FL = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	nC = FI
	nD = FL
	jK = FJ
	tv = FK
	goto gI
ap:
	F2 = m.G2
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	*(*int32)(unsafe.Add(a, uint32(F3))) = tB
	F4 = m.G2
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F4))) = F6 + 4
	F7 = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(F7)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = nC
	*(*int32)(unsafe.Add(a, uint32(jN)+4)) = nD
	*(*int32)(unsafe.Add(a, uint32(jN)+8)) = tz
	*(*int32)(unsafe.Add(a, uint32(jN)+12)) = tA
	F8 = m.G2
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(F8))) = Ga + 16
	tC = 0
	goto ao
gJ:
	FN = m.G2
	FO = m.G2
	FP = *(*int32)(unsafe.Add(a, uint32(FO)))
	*(*int32)(unsafe.Add(a, uint32(FN))) = FP - 4
	FQ = m.G2
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	nE = FS
	goto gK
gL:
	FU = *(*int32)(unsafe.Add(a, _consts[45]))
	jL = FU
	goto gM
gN:
	m.StepsLeft = b - 1
	FW = Fn5959(m, jL)
	a = m.M
	b = m.StepsLeft
	FX = m.G1
	if FX == 1 {
		tz = jK
		tA = jL
		tB = 0
		goto ap
	}
	jM = FW
	goto gO
gP:
	tx = 6
	goto gQ
gR:
	nF = jK
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn6707(m, jM, nC, nD, nF)
	a = m.M
	b = m.StepsLeft
	ty = 1
	F0 = m.G1
	if F0 == ty {
		tz = nF
		tA = jM
		tB = ty
		goto ap
	}
	goto gU
gV:
	tC = jM
	goto ao
bP:
	Gd = m.G1
	if Gd == 2 {
		goto gW
	}
	jP = jO
gX:
	Gk = m.G1
	Gl = m.G1
	if Gl == 2 {
		goto gY
	}
	tD = 0
gZ:
	if base.B2i32(Gk == 0)|base.B2i32(tD == 0) != 0 {
		goto g0
	}
g1:
	Gt = m.G1
	if Gt == 0 {
		goto g2
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	GE = m.G1
	if GE == 1 {
		A = i
		B = z
		C = c
		D = o
		E = hn
		F = ho
		G = jO
		H = g
		I = hp
		J = eI
		K = hq
		L = j
		N = dG
		O = f
		P = dH
		Q = l
		R = 7
		goto b
	}
	cO = tF
	goto bQ
gW:
	Ge = m.G2
	Gf = m.G2
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)))
	*(*int32)(unsafe.Add(a, uint32(Ge))) = Gg - 4
	Gh = m.G2
	Gi = *(*int32)(unsafe.Add(a, uint32(Gh)))
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)))
	jP = Gj
	goto gX
g3:
	Gu = m.G2
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)))
	*(*int32)(unsafe.Add(a, uint32(Gv))) = 0
	Gw = m.G2
	Gx = m.G2
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	tE = 4
	*(*int32)(unsafe.Add(a, uint32(Gw))) = Gy + tE
	Gz = m.G2
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)))
	*(*int32)(unsafe.Add(a, uint32(GA))) = jP
	GB = m.G2
	GC = m.G2
	GD = *(*int32)(unsafe.Add(a, uint32(GC)))
	*(*int32)(unsafe.Add(a, uint32(GB))) = GD + tE
	tF = 0
	goto aq
gY:
	Gm = m.G2
	Gn = m.G2
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)))
	*(*int32)(unsafe.Add(a, uint32(Gm))) = Go - 4
	Gp = m.G2
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)))
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	tD = Gr
	goto gZ
g0:
	m.StepsLeft = b - 1
	Fn6521(m, jP)
	a = m.M
	b = m.StepsLeft
	Gs = m.G1
	if Gs == 1 {
		goto g3
	}
	goto g1
g2:
	tF = jP
	goto aq
bR:
	tG = *(*int32)(unsafe.Add(a, uint32(hq)))
	tH = 4
	nG = *(*int32)(unsafe.Add(a, uint32(ho+tH)))
	*(*int32)(unsafe.Add(a, uint32(tG+tH))) = nG
	tI = 0
	jQ = base.B2i32(nG == tI)
	if jQ == tI {
		goto g4
	}
g5:
	tJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	tK = 4
	jR = *(*int32)(unsafe.Add(a, uint32(hn+tK)))
	*(*int32)(unsafe.Add(a, uint32(tJ+tK))) = jR
	tL = 0
	jS = base.B2i32(jR == tL)
	if jS == tL {
		goto g6
	}
	jT = jR
g7:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	GG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(GG))) = cO
	GH = base.B2i32(cO == 0)
	if cO == 0 {
		ah = jT
		ai = GH
		ae = cO
		af = jS
		T = eI
		X = jQ
		V = dG
		W = dH
		goto c
	}
	nH = cO & 3
	if nH != 0 {
		ah = jT
		ai = nH
		ae = cO
		af = jS
		T = eI
		X = jQ
		V = dG
		W = dH
		goto c
	}
	nI = jT
	nJ = nH
	nK = jS
	nL = jQ
	goto bS
g4:
	*(*int32)(unsafe.Add(a, uint32(nG+8))) = tG
	goto g5
g6:
	tM = jR + 8
	*(*int32)(unsafe.Add(a, uint32(tM))) = tJ
	jT = tM
	goto g7
bT:
	m.StepsLeft = b - 1
	Fn4361(m, i, cO)
	a = m.M
	b = m.StepsLeft
	GJ = m.G1
	if GJ == 1 {
		A = i
		B = z
		C = c
		D = o
		E = nI
		F = nJ
		G = cO
		H = g
		I = nK
		J = eI
		K = nL
		L = j
		N = dG
		O = f
		P = dH
		Q = l
		R = 8
		goto b
	}
	goto bU
bV:
	GL = *(*int32)(unsafe.Add(a, uint32(g)))
	tN = GL
	goto bW
bY:
	jU = tO
	goto bZ
b0:
	if jU != 0 {
		ht = hr
		tR = jU
		goto b6
	}
	GO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jV = GO
	goto b1
b2:
	m.StepsLeft = b - 1
	GQ = Fn5392(m, i, z, jV)
	a = m.M
	b = m.StepsLeft
	GR = m.G1
	if GR == 1 {
		A = i
		B = z
		C = c
		D = o
		E = hr
		F = jV
		G = hs
		H = g
		I = eJ
		J = bi
		K = bj
		L = j
		N = bk
		O = f
		P = bl
		Q = l
		R = 9
		goto b
	}
	tP = GQ
	goto b3
b4:
	GT = *(*int32)(unsafe.Add(a, uint32(g)))
	tQ = GT
	goto b5
b7:
	GV = base.B2i32(ht != 47)
	if ht != 47 {
		ah = ht
		ai = GV
		ae = hs
		af = eJ
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	tS = *(*int32)(unsafe.Add(a, uint32(b1)))
	GW = base.B2i32(tS != 2)
	if tS != 2 {
		ah = b1
		ai = GW
		ae = hs
		af = eJ
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	nM = b1 + 12
	tT = *(*int32)(unsafe.Add(a, uint32(nM)))
	tU = base.B2i32(tT&-2 == 50)
	if tT&-2 == 50 {
		xP = b1
		xQ = nM
		xR = tU
		xS = g
		xT = eJ
		xU = bi
		xV = bj
		xW = j
		xX = bk
		xY = bl
		goto dU
	}
	tV = *(*int32)(unsafe.Add(a, uint32(nM)))
	GX = base.B2i32(tV != 25)
	if tV != 25 {
		ah = b1
		ai = GX
		ae = tU
		af = eJ
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b1+24)))
	jW = *(*int32)(unsafe.Add(a, uint32(tW+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(tW)))
	if bq&1 == 0 {
		goto g8
	}
	G3 = base.B2i32(bq&256 == 0)
	if bq&256 == 0 {
		ah = b1
		ai = bq
		ae = jW
		af = G3
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	nO = bq & 14
	tZ = nO | jW
	if tZ != 0 {
		ah = b1
		ai = bq
		ae = tZ
		af = nO
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	t0 = nO
	nP = int32(uint32(bq) >> 17)
g9:
	G4 = base.B2i32(nP != 2849)
	if nP != 2849 {
		ah = b1
		ai = bq
		ae = G4
		af = t0
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	G5 = *(*int32)(unsafe.Add(a, uint32(j)))
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)))
	G7 = *(*int32)(unsafe.Add(a, _consts[29]))
	fI = b1
	jX = bq
	fJ = G6
	jY = G7
	goto b8
g8:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(bq+12))))
	GY = base.B2i32(tX&16 == 0)
	if tX&16 == 0 {
		ah = b1
		ai = bq
		ae = jW
		af = GY
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	tY = nN | jW
	if tY != 0 {
		ah = b1
		ai = bq
		ae = tY
		af = nN
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	GZ = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	t0 = nN
	nP = GZ
	goto g9
b9:
	t1 = 0
	G9 = m.G1
	if G9 == 2 {
		goto ha
	}
	eK = fJ
	fK = jY
hb:
	Hg = m.G1
	if Hg == 2 {
		goto hc
	}
	t3 = t1
hd:
	Hn = m.G1
	if Hn != 0 {
		goto he
	}
	t4 = base.B2i32(eK == 0)
hf:
	Ho = m.G1
	if Ho == 0 {
		goto hg
	}
hh:
	Hp = m.G1
	t5 = 0
	if base.B2i32(Hp == t5)|base.B2i32(t3 == t5) != 0 {
		goto hi
	}
q:
	Hr = m.G1
	if Hr == 0 {
		goto hj
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	HB = m.G1
	if HB == 1 {
		A = i
		B = z
		C = c
		D = o
		E = fI
		F = jX
		G = fJ
		H = g
		I = jY
		J = bi
		K = bj
		L = j
		N = bk
		O = f
		P = bl
		Q = l
		R = 10
		goto b
	}
	jZ = t7
	goto ca
ha:
	Ha = m.G2
	Hb = m.G2
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)))
	*(*int32)(unsafe.Add(a, uint32(Ha))) = Hc - 8
	Hd = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(Hd)))
	He = *(*int32)(unsafe.Add(a, uint32(t2)))
	Hf = *(*int32)(unsafe.Add(a, uint32(t2)+4))
	eK = He
	fK = Hf
	goto hb
hk:
	Hs = m.G2
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)))
	*(*int32)(unsafe.Add(a, uint32(Ht))) = 0
	Hu = m.G2
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = Hw + 4
	Hx = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(Hx)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = eK
	*(*int32)(unsafe.Add(a, uint32(t6)+4)) = fK
	Hy = m.G2
	Hz = m.G2
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	*(*int32)(unsafe.Add(a, uint32(Hy))) = HA + 8
	t7 = 0
	goto ar
hc:
	Hh = m.G2
	Hi = m.G2
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)))
	*(*int32)(unsafe.Add(a, uint32(Hh))) = Hj - 4
	Hk = m.G2
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)))
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)))
	t3 = Hm
	goto hd
he:
	t4 = t1
	goto hf
hg:
	if t4 != 0 {
		goto q
	}
	if eK&3 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(eK+4))) = fK
	if fK == 0 {
		goto q
	}
	if fK&3 != 0 {
		goto q
	}
	goto hh
hi:
	m.StepsLeft = b - 1
	Fn4361(m, eK, fK)
	a = m.M
	b = m.StepsLeft
	Hq = m.G1
	if Hq == 1 {
		goto hk
	}
	goto q
hj:
	t7 = eK
	goto ar
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = jX
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = fJ
	j0 = f - -64
	goto cc
cd:
	m.StepsLeft = b - 1
	HE = Fn5391(m, i, c, 71, 2, j0)
	a = m.M
	b = m.StepsLeft
	HF = m.G1
	if HF == 1 {
		A = i
		B = z
		C = c
		D = o
		E = fI
		F = j0
		G = fJ
		H = g
		I = jZ
		J = bi
		K = bj
		L = j
		N = bk
		O = f
		P = bl
		Q = l
		R = 11
		goto b
	}
	t8 = HE
	goto ce
cf:
	j1 = *(*int32)(unsafe.Add(a, uint32(fI+8)))
	t9 = 4
	hu = *(*int32)(unsafe.Add(a, uint32(fI+t9)))
	*(*int32)(unsafe.Add(a, uint32(j1+t9))) = hu
	ua = base.B2i32(hu == 0)
	if hu == 0 {
		ah = hu
		ai = j1
		ae = ua
		af = jZ
		T = bi
		X = bj
		V = bk
		W = bl
		goto c
	}
	ub = hu + 8
	*(*int32)(unsafe.Add(a, uint32(ub))) = j1
	uc = ub
	ud = j1
	ue = ua
	goto cg
ch:
	uf = *(*int32)(unsafe.Add(a, uint32(g)))
	nQ = uf
	j2 = base.B2i32(uf != 48)
	goto ci
cj:
	if j2 != 0 {
		hx = nQ
		uF = j2
		fM = ae
		fN = af
		goto cz
	}
	ug = *(*int32)(unsafe.Add(a, uint32(c+4)))
	HJ = *(*int32)(unsafe.Add(a, uint32(ug)))
	bb = ug
	j3 = base.B2i32(HJ != 2)
	goto ck
cl:
	if j3 != 0 {
		c7 = bb
		c8 = j3
		c9 = ae
		da = af
		goto l
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	HL = base.B2i32(uh != 25)
	if uh != 25 {
		c7 = bb
		c8 = HL
		c9 = ae
		da = af
		goto l
	}
	ui = *(*int32)(unsafe.Add(a, uint32(bb+24)))
	j4 = *(*int32)(unsafe.Add(a, uint32(ui+4)))
	br = *(*int32)(unsafe.Add(a, uint32(ui)))
	if br&1 == 0 {
		goto hl
	}
	HO = base.B2i32(br&256 == 0)
	if br&256 == 0 {
		c7 = bb
		c8 = br
		c9 = j4
		da = HO
		goto l
	}
	nS = br & 14
	ul = nS | j4
	if ul != 0 {
		c7 = bb
		c8 = br
		c9 = ul
		da = nS
		goto l
	}
	um = nS
	nT = int32(uint32(br) >> 17)
hm:
	HP = base.B2i32(nT != 2849)
	if nT != 2849 {
		c7 = bb
		c8 = br
		c9 = HP
		da = um
		goto l
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(j)))
	HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
	HS = *(*int32)(unsafe.Add(a, _consts[46]))
	hv = br
	dI = HR
	j5 = HS
	goto cm
hl:
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(br+12))))
	HM = base.B2i32(uj&16 == 0)
	if uj&16 == 0 {
		c7 = bb
		c8 = br
		c9 = j4
		da = HM
		goto l
	}
	nR = *(*int32)(unsafe.Add(a, uint32(br+16)))
	uk = nR | j4
	if uk != 0 {
		c7 = bb
		c8 = br
		c9 = uk
		da = nR
		goto l
	}
	HN = *(*int32)(unsafe.Add(a, uint32(br+8)))
	um = nR
	nT = HN
	goto hm
cn:
	un = 0
	HU = m.G1
	if HU == 2 {
		goto hn
	}
	eL = dI
	fL = j5
ho:
	H1 = m.G1
	if H1 == 2 {
		goto hp
	}
	up = un
hq:
	H8 = m.G1
	if H8 != 0 {
		goto hr
	}
	uq = base.B2i32(eL == 0)
hs:
	H9 = m.G1
	if H9 == 0 {
		goto ht
	}
hu:
	Ia = m.G1
	ur = 0
	if base.B2i32(Ia == ur)|base.B2i32(up == ur) != 0 {
		goto hv
	}
r:
	Ic = m.G1
	if Ic == 0 {
		goto hw
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Im = m.G1
	if Im == 1 {
		A = i
		B = z
		C = c
		D = o
		E = bb
		F = hv
		G = dI
		H = g
		I = j5
		J = T
		K = X
		L = j
		N = V
		O = f
		P = W
		Q = l
		R = 12
		goto b
	}
	nU = ut
	goto co
hn:
	HV = m.G2
	HW = m.G2
	HX = *(*int32)(unsafe.Add(a, uint32(HW)))
	*(*int32)(unsafe.Add(a, uint32(HV))) = HX - 8
	HY = m.G2
	uo = *(*int32)(unsafe.Add(a, uint32(HY)))
	HZ = *(*int32)(unsafe.Add(a, uint32(uo)))
	H0 = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	eL = HZ
	fL = H0
	goto ho
hx:
	Id = m.G2
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = 0
	If = m.G2
	Ig = m.G2
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	*(*int32)(unsafe.Add(a, uint32(If))) = Ih + 4
	Ii = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(Ii)))
	*(*int32)(unsafe.Add(a, uint32(us))) = eL
	*(*int32)(unsafe.Add(a, uint32(us)+4)) = fL
	Ij = m.G2
	Ik = m.G2
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)))
	*(*int32)(unsafe.Add(a, uint32(Ij))) = Il + 8
	ut = 0
	goto as
hp:
	H2 = m.G2
	H3 = m.G2
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)))
	*(*int32)(unsafe.Add(a, uint32(H2))) = H4 - 4
	H5 = m.G2
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	up = H7
	goto hq
hr:
	uq = un
	goto hs
ht:
	if uq != 0 {
		goto r
	}
	if eL&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(eL+4))) = fL
	if fL == 0 {
		goto r
	}
	if fL&3 != 0 {
		goto r
	}
	goto hu
hv:
	m.StepsLeft = b - 1
	Fn4361(m, eL, fL)
	a = m.M
	b = m.StepsLeft
	Ib = m.G1
	if Ib == 1 {
		goto hx
	}
	goto r
hw:
	ut = eL
	goto as
cp:
	Io = m.G1
	if Io == 2 {
		goto hy
	}
	j6 = dI
hz:
	Iv = m.G1
	Iw = m.G1
	if Iw == 2 {
		goto hA
	}
	uu = 0
hB:
	if base.B2i32(Iv == 0)|base.B2i32(uu == 0) != 0 {
		goto hC
	}
hD:
	IE = m.G1
	if IE == 0 {
		goto hE
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	IP = m.G1
	if IP == 1 {
		A = i
		B = z
		C = c
		D = o
		E = bb
		F = hv
		G = dI
		H = g
		I = nU
		J = T
		K = X
		L = j
		N = V
		O = f
		P = W
		Q = l
		R = 13
		goto b
	}
	j7 = uw
	goto cq
hy:
	Ip = m.G2
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	*(*int32)(unsafe.Add(a, uint32(Ip))) = Ir - 4
	Is = m.G2
	It = *(*int32)(unsafe.Add(a, uint32(Is)))
	Iu = *(*int32)(unsafe.Add(a, uint32(It)))
	j6 = Iu
	goto hz
hF:
	IF = m.G2
	IG = *(*int32)(unsafe.Add(a, uint32(IF)))
	*(*int32)(unsafe.Add(a, uint32(IG))) = 0
	IH = m.G2
	II = m.G2
	IJ = *(*int32)(unsafe.Add(a, uint32(II)))
	uv = 4
	*(*int32)(unsafe.Add(a, uint32(IH))) = IJ + uv
	IK = m.G2
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IL))) = j6
	IM = m.G2
	IN = m.G2
	IO = *(*int32)(unsafe.Add(a, uint32(IN)))
	*(*int32)(unsafe.Add(a, uint32(IM))) = IO + uv
	uw = 0
	goto at
hA:
	Ix = m.G2
	Iy = m.G2
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)))
	*(*int32)(unsafe.Add(a, uint32(Ix))) = Iz - 4
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	uu = IC
	goto hB
hC:
	m.StepsLeft = b - 1
	Fn6521(m, j6)
	a = m.M
	b = m.StepsLeft
	ID = m.G1
	if ID == 1 {
		goto hF
	}
	goto hD
hE:
	uw = j6
	goto at
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = hv
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dI
	j8 = f + 48
	goto cs
ct:
	m.StepsLeft = b - 1
	IS = Fn5391(m, i, c, 72, 2, j8)
	a = m.M
	b = m.StepsLeft
	IT = m.G1
	if IT == 1 {
		A = i
		B = z
		C = c
		D = o
		E = bb
		F = j8
		G = dI
		H = g
		I = j7
		J = T
		K = X
		L = j
		N = V
		O = f
		P = W
		Q = l
		R = 14
		goto b
	}
	ux = IS
	goto cu
cv:
	j9 = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	uy = 4
	hw = *(*int32)(unsafe.Add(a, uint32(bb+uy)))
	*(*int32)(unsafe.Add(a, uint32(j9+uy))) = hw
	uz = base.B2i32(hw == 0)
	if hw == 0 {
		c7 = hw
		c8 = j9
		c9 = uz
		da = j7
		goto l
	}
	uA = hw + 8
	*(*int32)(unsafe.Add(a, uint32(uA))) = j9
	uB = uA
	uC = j9
	uD = uz
	goto cw
cx:
	IW = *(*int32)(unsafe.Add(a, uint32(g)))
	uE = IW
	goto cy
cA:
	ka = uF
	goto cB
cC:
	if ka != 0 {
		hA = hx
		uV = ka
		fO = fM
		fP = fN
		goto cM
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(j)))
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	kb = base.B2i32(I0 != 1)
	goto cD
cE:
	if kb != 0 {
		cP = hx
		cQ = kb
		cR = fM
		cS = fN
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+4)))
	uG = *(*int32)(unsafe.Add(a, uint32(ch)))
	I2 = base.B2i32(uG != 2)
	if uG != 2 {
		cP = ch
		cQ = I2
		cR = fM
		cS = fN
		goto k
	}
	uH = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	I3 = base.B2i32(uH != 25)
	if uH != 25 {
		cP = ch
		cQ = I3
		cR = fM
		cS = fN
		goto k
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	kc = *(*int32)(unsafe.Add(a, uint32(uI+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(uI)))
	if bs&1 == 0 {
		goto hG
	}
	I6 = base.B2i32(bs&256 == 0)
	if bs&256 == 0 {
		cP = ch
		cQ = bs
		cR = kc
		cS = I6
		goto k
	}
	nW = bs & 14
	uL = nW | kc
	if uL != 0 {
		cP = ch
		cQ = bs
		cR = uL
		cS = nW
		goto k
	}
	nX = nW
	nY = int32(uint32(bs) >> 17)
hH:
	uM = base.B2i32(nY != 2849)
	if nY != 2849 {
		cP = ch
		cQ = bs
		cR = uM
		cS = nX
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bs
	I7 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = I7
	hy = ch
	kd = f + 32
	nZ = uM
	ke = nX
	goto cF
hG:
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+12))))
	I4 = base.B2i32(uJ&16 == 0)
	if uJ&16 == 0 {
		cP = ch
		cQ = bs
		cR = kc
		cS = I4
		goto k
	}
	nV = *(*int32)(unsafe.Add(a, uint32(bs+16)))
	uK = nV | kc
	if uK != 0 {
		cP = ch
		cQ = bs
		cR = uK
		cS = nV
		goto k
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	nX = nV
	nY = I5
	goto hH
cG:
	m.StepsLeft = b - 1
	I9 = Fn5391(m, i, c, 71, 2, kd)
	a = m.M
	b = m.StepsLeft
	Ja = m.G1
	if Ja == 1 {
		A = i
		B = z
		C = c
		D = o
		E = hy
		F = kd
		G = nZ
		H = g
		I = ke
		J = T
		K = X
		L = j
		N = V
		O = f
		P = W
		Q = l
		R = 15
		goto b
	}
	uN = I9
	goto cH
cI:
	kf = *(*int32)(unsafe.Add(a, uint32(hy+8)))
	uO = 4
	hz = *(*int32)(unsafe.Add(a, uint32(hy+uO)))
	*(*int32)(unsafe.Add(a, uint32(kf+uO))) = hz
	uP = base.B2i32(hz == 0)
	if hz == 0 {
		cP = hz
		cQ = kf
		cR = uP
		cS = ke
		goto k
	}
	uQ = hz + 8
	*(*int32)(unsafe.Add(a, uint32(uQ))) = kf
	uR = uQ
	uS = kf
	uT = uP
	goto cJ
cK:
	Jd = *(*int32)(unsafe.Add(a, uint32(g)))
	uU = Jd
	goto cL
cN:
	kg = uV
	goto cO
cP:
	if kg != 0 {
		cj = hA
		ck = kg
		bS = fO
		bT = fP
		goto h
	}
	Jg = *(*int32)(unsafe.Add(a, uint32(j)))
	uW = *(*int32)(unsafe.Add(a, uint32(Jg)))
	Jh = base.B2i32(uW != 1)
	if uW != 1 {
		cj = hA
		ck = Jh
		bS = fO
		bT = fP
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+4)))
	uX = *(*int32)(unsafe.Add(a, uint32(ci)))
	Ji = base.B2i32(uX != 2)
	if uX != 2 {
		cj = ci
		ck = Ji
		bS = fO
		bT = fP
		goto h
	}
	uY = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	Jj = base.B2i32(uY != 25)
	if uY != 25 {
		cj = ci
		ck = Jj
		bS = fO
		bT = fP
		goto h
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	kh = *(*int32)(unsafe.Add(a, uint32(uZ+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if bt&1 == 0 {
		goto hI
	}
	Jm = base.B2i32(bt&256 == 0)
	if bt&256 == 0 {
		cj = ci
		ck = bt
		bS = kh
		bT = Jm
		goto h
	}
	n1 = bt & 14
	u2 = n1 | kh
	if u2 != 0 {
		cj = ci
		ck = bt
		bS = u2
		bT = n1
		goto h
	}
	n2 = n1
	n3 = int32(uint32(bt) >> 17)
hJ:
	u3 = base.B2i32(n3 != 2849)
	if n3 != 2849 {
		cj = ci
		ck = bt
		bS = u3
		bT = n2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bt
	Jn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Jn
	hB = ci
	ki = f + 16
	n4 = u3
	kj = n2
	goto cQ
hI:
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(bt+12))))
	Jk = base.B2i32(u0&16 == 0)
	if u0&16 == 0 {
		cj = ci
		ck = bt
		bS = kh
		bT = Jk
		goto h
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bt+16)))
	u1 = n0 | kh
	if u1 != 0 {
		cj = ci
		ck = bt
		bS = u1
		bT = n0
		goto h
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	n2 = n0
	n3 = Jl
	goto hJ
cR:
	m.StepsLeft = b - 1
	Jp = Fn5391(m, i, c, 72, 2, ki)
	a = m.M
	b = m.StepsLeft
	Jq = m.G1
	if Jq == 1 {
		A = i
		B = z
		C = c
		D = o
		E = hB
		F = ki
		G = n4
		H = g
		I = kj
		J = T
		K = X
		L = j
		N = V
		O = f
		P = W
		Q = l
		R = 16
		goto b
	}
	u4 = Jp
	goto cS
cT:
	kk = *(*int32)(unsafe.Add(a, uint32(hB+8)))
	u5 = 4
	hC = *(*int32)(unsafe.Add(a, uint32(hB+u5)))
	*(*int32)(unsafe.Add(a, uint32(kk+u5))) = hC
	u6 = base.B2i32(hC == 0)
	if hC == 0 {
		cj = hC
		ck = kk
		bS = u6
		bT = kj
		goto h
	}
	u7 = hC + 8
	*(*int32)(unsafe.Add(a, uint32(u7))) = kk
	u8 = u7
	u9 = kk
	va = u6
	goto cU
cV:
	vb = *(*int32)(unsafe.Add(a, uint32(g)))
	fQ = vb
	kl = vb - 15
	goto cW
cX:
	switch kl {
	case 0, 6:
		goto hK
	case 1, 2, 3, 4, 5:
		hR = fQ
		oA = kl
		bu = bS
		dQ = g
		bv = bT
		bd = T
		bw = X
		be = V
		bf = W
		goto U
	default:
	}
	Ju = base.B2i32(fQ != 82)
	if fQ != 82 {
		hR = fQ
		oA = Ju
		bu = bS
		dQ = g
		bv = bT
		bd = T
		bw = X
		be = V
		bf = W
		goto U
	}
hK:
	n5 = 0
	Jv = *(*int32)(unsafe.Add(a, uint32(j)))
	vc = *(*int32)(unsafe.Add(a, uint32(Jv)))
	vd = *(*int32)(unsafe.Add(a, uint32(vc+4)))
	n6 = n5
	n7 = vd
	km = base.B2i32(vd == n5)
	hD = vc
	n8 = n5
	goto cY
cZ:
	if km != 0 {
		eN = n6
		oa = km
		ob = T
		goto au
	}
	kn = 0
	eM = n7
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jx = *(*int32)(unsafe.Add(a, uint32(eM)))
	ve = Jx - 2
	switch ve {
	case 0:
		goto hM
	case 1:
		goto hN
	case 2:
		goto hO
	default:
		vg = kn
		vh = ve
	}
hP:
	vi = *(*int32)(unsafe.Add(a, uint32(eM+4)))
	if vi != 0 {
		kn = vg
		eM = vi
		goto hL
	}
	eN = 0
	oa = vh
	ob = T
au:
	Jz = *(*int32)(unsafe.Add(a, uint32(eN)))
	if Jz != 2 {
		ko = eN
		kp = n8
		goto I
	}
	vk = 1
	vl = int32(*(*uint16)(unsafe.Add(a, uint32(eN+36))))
	JA = base.B2i32(vl&1025 == 0)
	if vl&1025 == 0 {
		ko = eN
		kp = vk
		goto I
	}
	cn = eN
	co = JA
	cp = oa
	cq = g
	cr = hD
	cs = ob
	ct = vk
	cu = V
	cv = W
	goto i
I:
	kq = 0
	vm = 1
	db = c + 8
	hE = *(*int32)(unsafe.Add(a, uint32(db)))
	JB = base.B2i32(hE == kq)
	if hE == kq {
		bc = kq
		kr = JB
		b2 = vm
		goto av
	}
	vn = *(*int32)(unsafe.Add(a, uint32(hE)))
	vo = base.B2i32(vn != 2)
	if vn != 2 {
		bc = kq
		kr = vo
		b2 = vm
		goto av
	}
	JC = *(*int32)(unsafe.Add(a, uint32(hE+12)))
	bc = hE
	kr = vo
	b2 = base.B2i32(JC != 18)
av:
	if kp == 0 {
		hI = ko
		hJ = hD
		eQ = kr
		eR = kp
		goto s
	}
	cT = ko
	al = hD
	dc = kr
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cT+12)))
	fR = base.B2i32(oc != 23)
	if fR == 0 {
		goto hR
	}
	if b2 != 0 {
		goto hS
	}
	if oc != 18 {
		hI = cT
		hJ = al
		eQ = dc
		eR = fR
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(cT+4)))
	if cl == 0 {
		hI = cl
		hJ = al
		eQ = dc
		eR = fR
		goto s
	}
	JL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if JL != 2 {
		hI = cl
		hJ = al
		eQ = dc
		eR = fR
		goto s
	}
	vw = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	JM = *(*int32)(unsafe.Add(a, uint32(g)))
	if vw != JM {
		hI = cl
		hJ = al
		eQ = dc
		eR = vw
		goto s
	}
	JN = *(*int32)(unsafe.Add(a, uint32(cl+24)))
	de = *(*int32)(unsafe.Add(a, uint32(JN)))
	JO = base.B2i32(de == al)
	if de == al {
		cn = cl
		co = JO
		cp = bc
		cq = g
		cr = al
		cs = dc
		ct = de
		cu = b2
		cv = db
		goto i
	}
	vx = 28
	oh = al + vx
	JP = *(*int32)(unsafe.Add(a, uint32(oh)))
	vy = 1
	*(*int32)(unsafe.Add(a, uint32(oh))) = JP - vy
	vz = de + vx
	JQ = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vz))) = JQ + vy
	oi = 32
	vA = de + oi
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(vA))))
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(al+oi))))
	JT = JR | JS&oi
	*(*uint8)(unsafe.Add(a, uint32(vA))) = uint8(JT)
	vB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = de
	JU = *(*int32)(unsafe.Add(a, uint32(oh)))
	if JU != 0 {
		hF = cl
		hG = al
		eO = vB
		dJ = de
		goto w
	}
	vC = *(*int32)(unsafe.Add(a, uint32(al+8)))
	vD = 4
	oj = vC + vD
	ks = *(*int32)(unsafe.Add(a, uint32(al+vD)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = ks
	vE = base.B2i32(ks == 0)
	if ks == 0 {
		hF = cl
		hG = vE
		eO = oj
		dJ = de
		goto w
	}
	vF = cl
	vG = ks
	vH = vC
	vI = vE
	vJ = oj
	vK = de
hT:
	*(*int32)(unsafe.Add(a, uint32(vG+8))) = vH
	hF = vF
	hG = vI
	eO = vJ
	dJ = vK
w:
	JV = *(*int32)(unsafe.Add(a, uint32(hF+24)))
	JW = *(*int32)(unsafe.Add(a, uint32(JV)))
	kt = *(*int32)(unsafe.Add(a, uint32(JW+4)))
	JX = base.B2i32(kt == 0)
	if kt == 0 {
		cn = kt
		co = JX
		cp = bc
		cq = g
		cr = hG
		cs = eO
		ct = dJ
		cu = b2
		cv = db
		goto i
	}
	eP = kt
	hH = 0
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JY = *(*int32)(unsafe.Add(a, uint32(eP)))
	ok = JY - 2
	switch ok {
	case 0:
		goto hV
	case 1:
		cn = eP
		co = hH
		cp = bc
		cq = g
		cr = ok
		cs = eO
		ct = dJ
		cu = b2
		cv = db
		goto i
	case 2:
		goto hW
	default:
		ol = hH
		vM = ok
	}
hX:
	om = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	if om != 0 {
		eP = om
		hH = ol
		goto hU
	}
	cn = om
	co = ol
	cp = bc
	cq = g
	cr = vM
	cs = eO
	ct = dJ
	cu = b2
	cv = db
	goto i
hN:
	ko = eM
	kp = 0
	goto I
hM:
	n9 = eM + 36
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(n9))))
	Jy = vj | kn
	*(*uint16)(unsafe.Add(a, uint32(n9))) = uint16(Jy)
	eN = eM
	oa = n9
	ob = vj
	goto au
hO:
	vf = int32(*(*uint16)(unsafe.Add(a, uint32(eM+12))))
	vg = vf | kn
	vh = vf
	goto hP
J:
	vR = ku + 12
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	kv = vS
	kw = vS - 7
	aF = ku
	fS = vR
	df = on
	hK = oo
	cm = b2
	bU = db
	goto c0
s:
	J0 = base.B2i32(bc == 0)
	if bc == 0 {
		cn = hI
		co = J0
		cp = bc
		cq = g
		cr = hJ
		cs = eQ
		ct = eR
		cu = b2
		cv = db
		goto i
	}
	if b2 != 0 {
		ku = bc
		on = eQ
		oo = eR
		goto J
	}
	vP = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	J1 = *(*int32)(unsafe.Add(a, uint32(vP)))
	if J1 == 2 {
		goto hY
	}
	vQ = bc
hZ:
	ku = vQ
	on = eQ
	oo = eR
	goto J
hS:
	if bc != 0 {
		ku = bc
		on = dc
		oo = fR
		goto J
	}
	cn = cT
	co = oc
	cp = bc
	cq = g
	cr = al
	cs = dc
	ct = fR
	cu = b2
	cv = db
	goto i
hR:
	JD = *(*int32)(unsafe.Add(a, uint32(cT+24)))
	dd = *(*int32)(unsafe.Add(a, uint32(JD)))
	JE = base.B2i32(dd == al)
	if dd == al {
		cn = cT
		co = JE
		cp = bc
		cq = g
		cr = al
		cs = dc
		ct = dd
		cu = b2
		cv = db
		goto i
	}
	vp = 28
	od = al + vp
	JF = *(*int32)(unsafe.Add(a, uint32(od)))
	vq = 1
	*(*int32)(unsafe.Add(a, uint32(od))) = JF - vq
	vr = dd + vp
	JG = *(*int32)(unsafe.Add(a, uint32(vr)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = JG + vq
	oe = 32
	vs = dd + oe
	JH = int32(*(*uint8)(unsafe.Add(a, uint32(vs))))
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(al+oe))))
	JJ = JH | JI&oe
	*(*uint8)(unsafe.Add(a, uint32(vs))) = uint8(JJ)
	vt = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(vt))) = dd
	JK = *(*int32)(unsafe.Add(a, uint32(od)))
	if JK != 0 {
		hF = cT
		hG = al
		eO = vt
		dJ = dd
		goto w
	}
	vu = *(*int32)(unsafe.Add(a, uint32(al+8)))
	vv = 4
	of = vu + vv
	og = *(*int32)(unsafe.Add(a, uint32(al+vv)))
	*(*int32)(unsafe.Add(a, uint32(of))) = og
	if og != 0 {
		vF = cT
		vG = og
		vH = vu
		vI = al
		vJ = of
		vK = dd
		goto hT
	}
	hF = cT
	hG = al
	eO = of
	dJ = dd
	goto w
hV:
	vN = eP + 36
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(vN))))
	JZ = vO | hH
	*(*uint16)(unsafe.Add(a, uint32(vN))) = uint16(JZ)
	cT = eP
	al = dJ
	dc = vO
	goto hQ
hW:
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(eP+12))))
	ol = vL | hH
	vM = vL
	goto hX
hY:
	vQ = vP
	goto hZ
c1:
	switch kw {
	case 0:
		goto h0
	default:
		cn = kv
		co = kw
		cp = aF
		cq = g
		cr = fS
		cs = df
		ct = hK
		cu = cm
		cv = bU
		goto i
	case 6, 38, 40:
		goto h1
	case 7:
		goto h2
	}
h3:
	J9 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)))
	v0 = Ka - 1
	switch v0 {
	case 0:
		goto h4
	default:
		ou = v0
		wb = kx
		ov = aF
		kC = fS
		ow = df
		hP = dK
		goto c7
	case 2:
		goto h5
	}
h6:
	vV = 8
	vW = *(*int32)(unsafe.Add(a, uint32(c+vV)))
	ky = *(*int32)(unsafe.Add(a, uint32(vW+vV)))
	vX = 4
	hN = *(*int32)(unsafe.Add(a, uint32(vW+vX)))
	*(*int32)(unsafe.Add(a, uint32(ky+vX))) = hN
	vY = base.B2i32(hN == 0)
	if hN == 0 {
		eU = hN
		eV = ky
		dM = aF
		eW = vY
		dN = fS
		dO = df
		dP = hK
		goto o
	}
	vZ = hN + 8
	*(*int32)(unsafe.Add(a, uint32(vZ))) = ky
	eU = vZ
	eV = ky
	dM = aF
	eW = vY
	dN = fS
	dO = df
	dP = hK
	goto o
x:
	vT = *(*int32)(unsafe.Add(a, uint32(bU)))
	hL = *(*int32)(unsafe.Add(a, uint32(vT+8)))
	vU = 4
	hM = *(*int32)(unsafe.Add(a, uint32(vT+vU)))
	*(*int32)(unsafe.Add(a, uint32(hL+vU))) = hM
	op = base.B2i32(hM == 0)
	if hM == 0 {
		fV = hM
		fW = eS
		fX = aF
		fY = hL
		fZ = df
		f0 = op
		goto F
	}
	oq = hM + 8
	*(*int32)(unsafe.Add(a, uint32(oq))) = hL
	if eS != 0 {
		em = i
		fj = z
		du = c
		fk = o
		fl = oq
		fm = eS
		cX = aF
		en = g
		eo = hL
		fn = df
		fo = op
		fp = j
		fq = p
		ep = cm
		fr = f
		fs = bU
		ft = l
		goto p
	}
	eU = oq
	eV = eS
	dM = aF
	eW = g
	dN = hL
	dO = df
	dP = op
	goto o
h1:
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	kx = base.B2i32(dK == 21)
	if cm&base.B2i32(kv == 45) != 0 {
		goto h3
	}
	eS = kx
	goto x
h2:
	J8 = *(*int32)(unsafe.Add(a, uint32(g)))
	eS = base.B2i32(J8 != 21)
	goto x
h0:
	J3 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch J3 - 15 {
	case 0:
	default:
		goto h6
	case 6:
		goto h7
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)))
	eS = base.B2i32(J7 == 0)
	goto x
h7:
	J4 = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	J5 = *(*int32)(unsafe.Add(a, uint32(J4)))
	eS = base.B2i32(J5 != 0)
	goto x
h5:
	v3 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	v4 = 4
	os = *(*int32)(unsafe.Add(a, uint32(aF+v4)))
	*(*int32)(unsafe.Add(a, uint32(v3+v4))) = os
	v5 = 0
	v6 = base.B2i32(os == v5)
	if v6 == v5 {
		goto h8
	}
h9:
	Kb = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	Kc = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	kz = Kc
	kA = kx
	kB = Kb
	fT = v6
	dL = dK
	goto c2
h4:
	hO = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	v1 = 4
	eT = *(*int32)(unsafe.Add(a, uint32(aF+v1)))
	*(*int32)(unsafe.Add(a, uint32(hO+v1))) = eT
	or = base.B2i32(eT == 0)
	if eT == 0 {
		fV = eT
		fW = kx
		fX = aF
		fY = hO
		fZ = or
		f0 = dK
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(eT+8))) = hO
	v2 = base.B2i32(dK == 21)
	if dK == 21 {
		em = i
		fj = z
		du = c
		fk = o
		fl = eT
		fm = v2
		cX = aF
		en = g
		eo = hO
		fn = or
		fo = dK
		fp = j
		fq = p
		ep = cm
		fr = f
		fs = bU
		ft = l
		goto p
	}
	eU = eT
	eV = v2
	dM = aF
	eW = g
	dN = hO
	dO = or
	dP = dK
	goto o
h8:
	*(*int32)(unsafe.Add(a, uint32(os+8))) = v3
	goto h9
c3:
	v7 = 0
	m.StepsLeft = b - 1
	Ke = Fn5305(m, i, kB, kz, 9, v7, v7)
	a = m.M
	b = m.StepsLeft
	Kf = m.G1
	if Kf == 1 {
		A = i
		B = z
		C = c
		D = o
		E = kz
		F = kA
		G = aF
		H = g
		I = kB
		J = fT
		K = dL
		L = j
		N = cm
		O = f
		P = bU
		Q = l
		R = 17
		goto b
	}
	dg = Ke
	goto c4
c5:
	v8 = dg + 8
	Kh = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(v8))) = Kh
	*(*int32)(unsafe.Add(a, uint32(bU))) = dg
	*(*int32)(unsafe.Add(a, uint32(dg+4))) = c
	fU = *(*int32)(unsafe.Add(a, uint32(v8)))
	ot = base.B2i32(fU == 0)
	if fU == 0 {
		fV = fU
		fW = kA
		fX = dg
		fY = ot
		fZ = fT
		f0 = dL
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(fU+4))) = dg
	v9 = base.B2i32(dL == 21)
	if dL == 21 {
		em = i
		fj = z
		du = c
		fk = o
		fl = fU
		fm = v9
		cX = dg
		en = g
		eo = ot
		fn = fT
		fo = dL
		fp = j
		fq = p
		ep = cm
		fr = f
		fs = bU
		ft = l
		goto p
	}
	eU = fU
	eV = v9
	dM = dg
	eW = g
	dN = ot
	dO = fT
	dP = dL
	goto o
c6:
	wa = base.B2i32(fW == 0)
	if fW == 0 {
		eU = fV
		eV = wa
		dM = fX
		eW = g
		dN = fY
		dO = fZ
		dP = f0
		goto o
	}
	em = i
	fj = z
	du = c
	fk = o
	fl = fV
	fm = wa
	cX = fX
	en = g
	eo = fY
	fn = fZ
	fo = f0
	fp = j
	fq = p
	ep = cm
	fr = f
	fs = bU
	ft = l
	goto p
c8:
	*(*int32)(unsafe.Add(a, uint32(kC))) = 61
	wc = base.B2i32(hP == 21)
	if hP == 21 {
		em = i
		fj = z
		du = c
		fk = o
		fl = ou
		fm = wc
		cX = ov
		en = g
		eo = kC
		fn = ow
		fo = hP
		fp = j
		fq = p
		ep = cm
		fr = f
		fs = bU
		ft = l
		goto p
	}
	wd = wc
	goto c9
da:
	Kl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ox = *(*int32)(unsafe.Add(a, uint32(Kl)))
	we = ox + 28
	Km = *(*int32)(unsafe.Add(a, uint32(we)))
	wf = Km - 1
	*(*int32)(unsafe.Add(a, uint32(we))) = wf
	if wf != 0 {
		kD = dM
		goto aw
	}
	wg = *(*int32)(unsafe.Add(a, uint32(ox+8)))
	wh = 4
	oy = wg + wh
	oz = *(*int32)(unsafe.Add(a, uint32(ox+wh)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oz
	if oz == 0 {
		kD = oy
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(oz+8))) = wg
	kD = oy
aw:
	kE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	wi = 4
	hQ = *(*int32)(unsafe.Add(a, uint32(c+wi)))
	*(*int32)(unsafe.Add(a, uint32(kE+wi))) = hQ
	wj = base.B2i32(hQ == 0)
	if hQ == 0 {
		cn = hQ
		co = kE
		cp = kD
		cq = wj
		cr = dN
		cs = dO
		ct = dP
		cu = cm
		cv = bU
		goto i
	}
	wk = hQ + 8
	*(*int32)(unsafe.Add(a, uint32(wk))) = kE
	wl = wk
	wm = kE
	wn = kD
	wo = wj
	goto db
dc:
	wp = c + 12
	Ko = *(*int32)(unsafe.Add(a, uint32(wp)))
	wq = Ko
	wr = wp
	goto dd
de:
	kF = oA
	goto df
dg:
	if kF != 0 {
		dR = hR
		w4 = kF
		f3 = bu
		w5 = dQ
		dS = bv
		goto du
	}
	ws = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Kr = *(*int32)(unsafe.Add(a, uint32(ws)))
	ag = ws
	kG = base.B2i32(Kr != 2)
	goto dh
di:
	if kG != 0 {
		cw = ag
		cx = kG
		cy = bu
		cz = dQ
		cA = bv
		goto j
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	hS = Kt - 7
	goto dj
dk:
	switch hS {
	case 0, 1, 5, 6, 7, 11, 15, 21, 23, 25, 40:
		goto ia
	default:
		cw = ag
		cx = hS
		cy = bu
		cz = dQ
		cA = bv
		goto j
	case 34:
		wQ = hS
		wR = dQ
		goto dp
	case 38:
		goto ib
	case 43:
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	Kz = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	kJ = Ky
	kK = Kz
	goto dl
ib:
	Kv = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)))
	switch Kw - 1 {
	case 0:
		goto ic
	default:
	case 2:
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = 61
	f1 = 1
y:
	Kx = base.B2i32(f1 == 0)
	if f1 == 0 {
		cw = ag
		cx = Kx
		cy = bu
		cz = dQ
		cA = bv
		goto j
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	wD = 4
	hU = *(*int32)(unsafe.Add(a, uint32(c+wD)))
	*(*int32)(unsafe.Add(a, uint32(kI+wD))) = hU
	wE = base.B2i32(hU == 0)
	if hU == 0 {
		cw = hU
		cx = kI
		cy = bu
		cz = wE
		cA = bv
		goto j
	}
	wF = hU + 8
	*(*int32)(unsafe.Add(a, uint32(wF))) = kI
	cw = wF
	cx = kI
	cy = bu
	cz = wE
	cA = bv
	goto j
ia:
	wt = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	wu = 4
	oB = *(*int32)(unsafe.Add(a, uint32(ag+wu)))
	*(*int32)(unsafe.Add(a, uint32(wt+wu))) = oB
	if oB != 0 {
		goto ie
	}
ig:
	kH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	wv = 4
	hT = *(*int32)(unsafe.Add(a, uint32(c+wv)))
	*(*int32)(unsafe.Add(a, uint32(kH+wv))) = hT
	ww = base.B2i32(hT == 0)
	if hT == 0 {
		cw = hT
		cx = kH
		cy = bu
		cz = ww
		cA = bv
		goto j
	}
	wx = hT + 8
	*(*int32)(unsafe.Add(a, uint32(wx))) = kH
	cw = wx
	cx = kH
	cy = bu
	cz = ww
	cA = bv
	goto j
ie:
	*(*int32)(unsafe.Add(a, uint32(oB+8))) = wt
	goto ig
id:
	wA = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	wB = 4
	oD = *(*int32)(unsafe.Add(a, uint32(ag+wB)))
	*(*int32)(unsafe.Add(a, uint32(wA+wB))) = oD
	wC = 0
	if oD == wC {
		f1 = wC
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(oD+8))) = wA
	f1 = 0
	goto y
ic:
	wy = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	wz = 4
	oC = *(*int32)(unsafe.Add(a, uint32(ag+wz)))
	*(*int32)(unsafe.Add(a, uint32(wy+wz))) = oC
	if oC == 0 {
		f1 = 1
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(oC+8))) = wy
	f1 = 1
	goto y
dm:
	wG = 1
	m.StepsLeft = b - 1
	KB = Fn5308(m, i, kK, kJ, 53, wG, f)
	a = m.M
	b = m.StepsLeft
	KC = m.G1
	if KC == wG {
		A = i
		B = z
		C = c
		D = o
		E = ag
		F = kJ
		G = bu
		H = kK
		I = bv
		J = bd
		K = bw
		L = j
		N = be
		O = f
		P = bf
		Q = l
		R = 18
		goto b
	}
	f2 = KB
	goto dn
do:
	wH = 8
	wI = f2 + wH
	wJ = ag + wH
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wI))) = wK
	*(*int32)(unsafe.Add(a, uint32(wJ))) = f2
	*(*int32)(unsafe.Add(a, uint32(f2+4))) = ag
	oE = *(*int32)(unsafe.Add(a, uint32(wI)))
	wL = 0
	wM = base.B2i32(oE == wL)
	if wM == wL {
		goto ih
	}
	wO = oE
ii:
	wP = ag + 12
	*(*int32)(unsafe.Add(a, uint32(wP))) = 9
	cw = ag
	cx = wP
	cy = wM
	cz = wO
	cA = wK
	goto j
ih:
	wN = oE + 4
	*(*int32)(unsafe.Add(a, uint32(wN))) = f2
	wO = wN
	goto ii
dq:
	KF = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	if KG == 3 {
		goto ij
	}
	wV = 4
	oF = *(*int32)(unsafe.Add(a, uint32(c+wV)))
	*(*int32)(unsafe.Add(a, uint32(ag+wV))) = oF
	wW = 0
	wX = base.B2i32(oF == wW)
	if wX == wW {
		goto ik
	}
il:
	wY = ag + 12
	*(*int32)(unsafe.Add(a, uint32(wY))) = 61
	wZ = wY
	w0 = wX
	goto dr
ij:
	kL = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	wS = 4
	hV = *(*int32)(unsafe.Add(a, uint32(ag+wS)))
	*(*int32)(unsafe.Add(a, uint32(kL+wS))) = hV
	wT = base.B2i32(hV == 0)
	if hV == 0 {
		cw = hV
		cx = kL
		cy = bu
		cz = wT
		cA = bv
		goto j
	}
	wU = hV + 8
	*(*int32)(unsafe.Add(a, uint32(wU))) = kL
	cw = wU
	cx = kL
	cy = bu
	cz = wT
	cA = bv
	goto j
ik:
	*(*int32)(unsafe.Add(a, uint32(oF+8))) = ag
	goto il
ds:
	w1 = c + 12
	KI = *(*int32)(unsafe.Add(a, uint32(w1)))
	w2 = KI
	w3 = w1
	goto dt
dv:
	w6 = dR - 45
	hW = w6
	hX = base.B2i32(8 < uint32(w6))
	goto dw
dx:
	if hX != 0 {
		dV = dR
		dW = hW
		bx = f3
		by = hX
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	KL = base.B2i32(int32(1)<<(uint(hW)%32)&293 == 0)
	if int32(1)<<(uint(hW)%32)&293 == 0 {
		dV = dR
		dW = KL
		bx = f3
		by = hX
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w7 = *(*int32)(unsafe.Add(a, uint32(kM)))
	KM = base.B2i32(w7 != 2)
	if w7 != 2 {
		eX = f3
		f4 = KM
		goto K
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(kM+12)))
	KN = base.B2i32(w8 != 53)
	if w8 != 53 {
		eX = f3
		f4 = KN
		goto K
	}
	kN = *(*int32)(unsafe.Add(a, uint32(kM+8)))
	w9 = 4
	kO = *(*int32)(unsafe.Add(a, uint32(kM+w9)))
	*(*int32)(unsafe.Add(a, uint32(kN+w9))) = kO
	xa = base.B2i32(kO == 0)
	if kO == 0 {
		eX = xa
		f4 = kN
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(kO+8))) = kN
	eX = xa
	f4 = kN
K:
	KO = base.B2i32(dR != 45)
	if dR != 45 {
		dV = dR
		dW = KO
		bx = eX
		by = f4
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	xb = *(*int32)(unsafe.Add(a, uint32(dT)))
	KP = base.B2i32(xb != 2)
	if xb != 2 {
		dV = dT
		dW = KP
		bx = eX
		by = f4
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	xc = *(*int32)(unsafe.Add(a, uint32(dT+12)))
	KQ = base.B2i32(xc != 49)
	if xc != 49 {
		dV = dT
		dW = KQ
		bx = eX
		by = f4
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	oG = *(*int32)(unsafe.Add(a, uint32(dT+24)))
	xd = *(*int32)(unsafe.Add(a, uint32(oG+4)))
	KR = base.B2i32(xd != 1)
	if xd != 1 {
		dV = dT
		dW = oG
		bx = eX
		by = KR
		bz = dS
		bA = bw
		bB = j
		goto m
	}
	kP = *(*int32)(unsafe.Add(a, uint32(dT+8)))
	xe = 4
	oH = *(*int32)(unsafe.Add(a, uint32(dT+xe)))
	*(*int32)(unsafe.Add(a, uint32(kP+xe))) = oH
	kQ = *(*int32)(unsafe.Add(a, uint32(c+24)))
	eY = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(oG)))
	xf = 0
	kS = base.B2i32(oH == xf)
	if kS == xf {
		goto im
	}
in:
	oI = base.B2i32(eY != kR)
	if oI == 0 {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kR
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 58
	xi = 1
	xj = eY >> (uint(xi) % 32)
	xk = kR >> (uint(xi) % 32)
	kT = eY
	kU = base.B2i32(uint32(kR) < uint32(eY))
	hY = xj
	f5 = xj - xk
	kV = kS
	hZ = xk
	goto dy
im:
	*(*int32)(unsafe.Add(a, uint32(oH+8))) = kP
	goto in
io:
	if eY != 5 {
		xh = c + 12
		*(*int32)(unsafe.Add(a, uint32(xh))) = 58
		aG = i
		aH = z
		ao = c
		aI = o
		aJ = eY
		aK = xh
		aL = kP
		aM = oI
		aN = kS
		aO = bd
		aP = bw
		aQ = kQ
		aR = p
		aS = be
		aT = f
		aU = bf
		aV = l
		goto e
	}
	xg = c + 12
	*(*int64)(unsafe.Add(a, uint32(xg))) = 57
	aG = i
	aH = z
	ao = c
	aI = o
	aJ = eY
	aK = xg
	aL = kP
	aM = oI
	aN = kS
	aO = bd
	aP = bw
	aQ = kQ
	aR = p
	aS = be
	aT = f
	aU = bf
	aV = l
	goto e
dz:
	if kU != 0 {
		oU = kT
		xu = kU
		oV = hY
		f6 = f5
		oW = kV
		oX = bw
		oY = hZ
		goto dI
	}
	KT = base.B2i32(0 <= f5)
	if 0 <= f5 {
		aG = i
		aH = z
		ao = c
		aI = o
		aJ = kT
		aK = KT
		aL = hY
		aM = f5
		aN = kV
		aO = bd
		aP = bw
		aQ = hZ
		aR = p
		aS = be
		aT = f
		aU = bf
		aV = l
		goto e
	}
	xl = hZ - hY
	h0 = c + 28
	h1 = c + 32
	goto dA
dC:
	KV = *(*int32)(unsafe.Add(a, uint32(h0)))
	KW = *(*int32)(unsafe.Add(a, uint32(h1)))
	kX = KW
	kY = KV
	goto dD
dE:
	xo = 0
	m.StepsLeft = b - 1
	KY = Fn5305(m, i, kY, kX, 14, xo, xo)
	a = m.M
	b = m.StepsLeft
	KZ = m.G1
	if KZ == 1 {
		A = i
		B = z
		C = c
		D = o
		E = kX
		F = kW
		G = oJ
		H = kY
		I = h0
		J = bd
		K = oK
		L = h1
		N = be
		O = f
		P = bf
		Q = l
		R = 19
		goto b
	}
	dU = KY
	goto dF
dG:
	xp = 8
	xq = dU + xp
	xr = c + xp
	oL = *(*int32)(unsafe.Add(a, uint32(xr)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = oL
	*(*int32)(unsafe.Add(a, uint32(xr))) = dU
	*(*int32)(unsafe.Add(a, uint32(dU+4))) = c
	oM = *(*int32)(unsafe.Add(a, uint32(xq)))
	xs = 0
	oN = base.B2i32(oM == xs)
	if oN == xs {
		goto ip
	}
	oO = oM
iq:
	oP = kW - 1
	if oP != 0 {
		xm = dU
		kW = oP
		oJ = oN
		xn = oO
		oK = oL
		goto dB
	}
	oQ = oP
	oR = oN
	oS = oO
	oT = oL
	goto dH
ip:
	xt = oM + 4
	*(*int32)(unsafe.Add(a, uint32(xt))) = dU
	oO = xt
	goto iq
dJ:
	K3 = base.B2i32(f6 <= 0)
	if f6 <= 0 {
		aG = i
		aH = z
		ao = c
		aI = o
		aJ = oU
		aK = K3
		aL = oV
		aM = f6
		aN = oW
		aO = bd
		aP = oX
		aQ = oY
		aR = p
		aS = be
		aT = f
		aU = bf
		aV = l
		goto e
	}
	xv = f6 + 1
	kZ = c + 28
	k0 = c + 32
	goto dK
dM:
	K5 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	K6 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = K6
	k3 = K5
	goto dN
dO:
	xy = 0
	m.StepsLeft = b - 1
	K8 = Fn5305(m, i, k3, k2, 9, xy, xy)
	a = m.M
	b = m.StepsLeft
	K9 = m.G1
	if K9 == 1 {
		A = i
		B = z
		C = c
		D = o
		E = k2
		F = k1
		G = oZ
		H = k3
		I = kZ
		J = bd
		K = o0
		L = k0
		N = be
		O = f
		P = bf
		Q = l
		R = 20
		goto b
	}
	f7 = K8
	goto dP
dQ:
	xz = 8
	xA = f7 + xz
	xB = c + xz
	o1 = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = o1
	*(*int32)(unsafe.Add(a, uint32(xB))) = f7
	*(*int32)(unsafe.Add(a, uint32(f7+4))) = c
	o2 = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = 0
	o3 = base.B2i32(o2 == xC)
	if o3 == xC {
		goto ir
	}
	o4 = o2
is:
	o5 = 1
	k4 = k1 - o5
	xE = base.B2i32(o5 < k4)
	if o5 < k4 {
		xw = xE
		k1 = k4
		oZ = o3
		xx = o4
		o0 = o1
		goto dL
	}
	xF = xE
	xG = k4
	xH = o3
	xI = o4
	xJ = o1
	goto dR
ir:
	xD = o2 + 4
	*(*int32)(unsafe.Add(a, uint32(xD))) = f7
	o4 = xD
	goto is
dS:
	h2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	h3 = h2 - 7
	switch h3 {
	case 0:
		h5 = i
		h6 = z
		f8 = c
		h7 = o
		x1 = h2
		x2 = h3
		h8 = bx
		h9 = by
		ia = bz
		ib = bd
		ic = bA
		id = bB
		ie = p
		ig = be
		ih = f
		ii = bf
		ij = l
		goto dX
	default:
		n = i
		cC = z
		d = c
		a1 = o
		iv = h2
		yP = h3
		gv = bx
		ph = by
		e5 = bz
		Y = bd
		cD = bA
		dh = bB
		Z = p
		h = be
		aa = f
		ab = bf
		ac = l
		goto eh
	case 5, 6:
		bm = i
		b3 = z
		aX = c
		b4 = o
		x8 = h2
		x9 = h3
		dY = bx
		f9 = by
		dZ = bz
		b5 = bd
		b6 = bA
		d0 = bB
		b7 = p
		b8 = be
		b9 = f
		ca = bf
		cb = l
		goto d0
	case 35:
		gh = i
		gi = z
		e4 = c
		gj = o
		yB = h2
		yC = h3
		gk = bx
		it = by
		gl = bz
		gm = bd
		gn = bA
		gp = bB
		gq = p
		gr = be
		gs = f
		gt = bf
		gu = l
		goto ec
	case 40:
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	xK = *(*int32)(unsafe.Add(a, uint32(h4)))
	Lc = base.B2i32(xK != 2)
	if xK != 2 {
		aG = i
		aH = z
		ao = c
		aI = o
		aJ = h4
		aK = Lc
		aL = bx
		aM = by
		aN = bz
		aO = bd
		aP = bA
		aQ = bB
		aR = p
		aS = be
		aT = f
		aU = bf
		aV = l
		goto e
	}
	xL = *(*int32)(unsafe.Add(a, uint32(h4+12)))
	xM = base.B2i32(xL != 49)
	if xL != 49 {
		aG = i
		aH = z
		ao = c
		aI = o
		aJ = h4
		aK = xM
		aL = bx
		aM = by
		aN = bz
		aO = bd
		aP = bA
		aQ = bB
		aR = p
		aS = be
		aT = f
		aU = bf
		aV = l
		goto e
	}
	xN = h4
	xO = xM
	goto dT
dV:
	xZ = c + 12
	*(*int32)(unsafe.Add(a, uint32(xZ))) = 7
	x0 = xZ
	goto dW
dY:
	Lf = *(*int32)(unsafe.Add(a, uint32(f8+24)))
	dX = *(*int32)(unsafe.Add(a, uint32(Lf)))
	Lg = base.B2i32(dX == 0)
	if dX == 0 {
		aG = h5
		aH = h6
		ao = f8
		aI = h7
		aJ = dX
		aK = Lg
		aL = h8
		aM = h9
		aN = ia
		aO = ib
		aP = ic
		aQ = id
		aR = ie
		aS = ig
		aT = ih
		aU = ii
		aV = ij
		goto e
	}
	x3 = dX & 3
	if x3 != 0 {
		aG = h5
		aH = h6
		ao = f8
		aI = h7
		aJ = dX
		aK = x3
		aL = h8
		aM = h9
		aN = ia
		aO = ib
		aP = ic
		aQ = id
		aR = ie
		aS = ig
		aT = ih
		aU = ii
		aV = ij
		goto e
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	x5 = base.B2i32(x4&31 != 5)
	if x4&31 != 5 {
		aG = h5
		aH = h6
		ao = f8
		aI = h7
		aJ = dX
		aK = x5
		aL = h8
		aM = h9
		aN = ia
		aO = ib
		aP = ic
		aQ = id
		aR = ie
		aS = ig
		aT = ih
		aU = ii
		aV = ij
		goto e
	}
	x6 = dX
	x7 = x5
	goto dZ
d1:
	cB = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	Li = base.B2i32(cB == 0)
	if cB == 0 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = cB
		aK = Li
		aL = dY
		aM = f9
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	ya = *(*int32)(unsafe.Add(a, uint32(cB)))
	Lj = base.B2i32(ya != 2)
	if ya != 2 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = cB
		aK = Lj
		aL = dY
		aM = f9
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	if Lk != 41 {
		eZ = cB
		ik = f9
		goto ax
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)))
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm+12)))
	if Ln != 0 {
		eZ = cB
		ik = f9
		goto ax
	}
	yb = *(*int32)(unsafe.Add(a, uint32(cB+24)))
	Lo = *(*int32)(unsafe.Add(a, uint32(yb)))
	yc = Lo - 2
	*(*int32)(unsafe.Add(a, uint32(yb))) = yc
	if yc != 3 {
		goto ay
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cB+8)))
	ye = 4
	o6 = *(*int32)(unsafe.Add(a, uint32(cB+ye)))
	*(*int32)(unsafe.Add(a, uint32(yd+ye))) = o6
	if o6 == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(o6+8))) = yd
ay:
	o7 = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	yf = 4
	ga = *(*int32)(unsafe.Add(a, uint32(aX+yf)))
	*(*int32)(unsafe.Add(a, uint32(o7+yf))) = ga
	Lp = base.B2i32(ga == 0)
	if ga == 0 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = ga
		aK = o7
		aL = dY
		aM = Lp
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	yg = ga + 8
	*(*int32)(unsafe.Add(a, uint32(yg))) = o7
	eZ = ga
	ik = yg
ax:
	yh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	Lq = base.B2i32(yh != 2)
	if yh != 2 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = eZ
		aK = Lq
		aL = dY
		aM = ik
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	yi = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	Lr = base.B2i32(yi != 43)
	if yi != 43 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = eZ
		aK = Lr
		aL = dY
		aM = ik
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(eZ+24)))
	yj = *(*int32)(unsafe.Add(a, uint32(o8+4)))
	Ls = base.B2i32(yj != 3)
	if yj != 3 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = o8
		aK = Ls
		aL = dY
		aM = ik
		aN = dZ
		aO = b5
		aP = b6
		aQ = d0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	Lt = *(*int32)(unsafe.Add(a, uint32(o8)))
	Lu = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)))
	Lw = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	gb = *(*int32)(unsafe.Add(a, uint32(Lw+28)))
	yk = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gb == 0 {
		goto az
	}
	if gb&3 != 0 {
		goto az
	}
	if yk&31 == 5 {
		o9 = gb
		goto it
	}
az:
	if yk&8192 != 0 {
		goto iu
	}
	Lx = *(*int32)(unsafe.Add(a, uint32(gb+20)))
	yl = Lx
iv:
	Ly = *(*int32)(unsafe.Add(a, uint32(yl)))
	o9 = Ly
it:
	ym = o9 + 16
	yn = aX + 28
	Lz = *(*int32)(unsafe.Add(a, uint32(yn)))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(o9)+1)))
	LA = base.B2i32(yo&32 == 0)
	if yo&32 == 0 {
		goto iw
	}
	LB = *(*int32)(unsafe.Add(a, uint32(ym)))
	yp = LB
ix:
	k5 = yp
	k6 = Lt >> 1
	gc = LA
	il = Lv
	gd = yn
	e0 = Lz
	goto d2
iu:
	yl = gb + 12
	goto iv
iw:
	yp = ym
	goto ix
d3:
	pa = 0
	LD = m.G1
	if LD == 2 {
		goto iy
	}
	pb = bm
	k7 = il
	ge = k6
	k8 = k5
	k9 = e0
	yq = pa
	yr = pa
iz:
	LP = m.G1
	if LP == 2 {
		goto iA
	}
	gf = pa
iB:
	LW = m.G1
	if LW == 0 {
		goto iC
	}
	im = yq
	pc = yr
iD:
	LZ = m.G1
	yt = 0
	if base.B2i32(LZ == yt)|base.B2i32(gf == yt) != 0 {
		goto iE
	}
	d1 = k8
iF:
	L6 = m.G1
	if L6 != 0 {
		goto iG
	}
	la = base.B2i32(d1 != 2)
iH:
	L9 = m.G1
	if L9 == 0 {
		goto iI
	}
	gg = la
iJ:
	Mb = m.G1
	if base.B2i32(Mb == 0)|base.B2i32(gf == 1) != 0 {
		goto iK
	}
	in = ge
iL:
	Me = m.G1
	if base.B2i32(Me == 0)|base.B2i32(gf == 2) != 0 {
		goto iM
	}
iN:
	Mg = m.G1
	if Mg == 0 {
		goto iO
	}
iP:
	Mh = m.G1
	if base.B2i32(Mh == 0)|base.B2i32(gf == 3) != 0 {
		goto iQ
	}
iR:
	Mj = m.G1
	if Mj == 0 {
		goto aA
	}
	yv = gg
	yw = in
iS:
	Mk = m.G1
	if base.B2i32(Mk == 0)|base.B2i32(gf == 4) != 0 {
		goto iT
	}
aA:
	Mn = m.G1
	if Mn == 0 {
		goto iU
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Mx = m.G1
	if Mx == 1 {
		A = bm
		B = b3
		C = aX
		D = b4
		E = k5
		F = k6
		G = gc
		H = il
		I = gd
		J = b5
		K = b6
		L = e0
		N = b8
		O = b9
		P = ca
		Q = cb
		R = 21
		goto b
	}
	e3 = yx
	goto d4
iy:
	LE = m.G2
	LF = m.G2
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LE))) = LG - 28
	LH = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(LH)))
	LI = *(*int32)(unsafe.Add(a, uint32(e1)))
	LJ = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	LK = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	LL = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	LM = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	LN = *(*int32)(unsafe.Add(a, uint32(e1)+24))
	LO = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	pb = LI
	k7 = LO
	ge = LJ
	k8 = LK
	k9 = LL
	yq = LM
	yr = LN
	goto iz
t:
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	*(*int32)(unsafe.Add(a, uint32(Mp))) = ir
	Mq = m.G2
	Mr = m.G2
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)))
	*(*int32)(unsafe.Add(a, uint32(Mq))) = Ms + 4
	Mt = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = pb
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = io
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = ip
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(e2)+16)) = k9
	*(*int32)(unsafe.Add(a, uint32(e2)+20)) = im
	*(*int32)(unsafe.Add(a, uint32(e2)+24)) = pc
	Mu = m.G2
	Mv = m.G2
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = Mw + 28
	yx = 0
	goto aB
iA:
	LQ = m.G2
	LR = m.G2
	LS = *(*int32)(unsafe.Add(a, uint32(LR)))
	*(*int32)(unsafe.Add(a, uint32(LQ))) = LS - 4
	LT = m.G2
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	LV = *(*int32)(unsafe.Add(a, uint32(LU)))
	gf = LV
	goto iB
iC:
	LX = m.G0
	ys = LX - 16
	m.G0 = ys
	m.StepsLeft = b - 1
	LY = Fn4054(m)
	a = m.M
	b = m.StepsLeft
	im = ys
	pc = LY
	goto iD
iE:
	m.StepsLeft = b - 1
	L0 = Fn6865(m, k7, ge, k8, k9)
	a = m.M
	b = m.StepsLeft
	L2 = m.G1
	if L2 == 1 {
		io = k7
		ip = ge
		iq = k8
		ir = 0
		goto t
	}
	d1 = L0
	goto iF
iG:
	la = k7
	goto iH
iI:
	if la != 0 {
		yv = la
		yw = ge
		goto iS
	}
	m.StepsLeft = b - 1
	Ma = Fn4054(m)
	a = m.M
	b = m.StepsLeft
	gg = Ma
	goto iJ
iK:
	m.StepsLeft = b - 1
	Mc = Fn8378(m, gg, 3601)
	a = m.M
	b = m.StepsLeft
	yu = 1
	Md = m.G1
	if Md == yu {
		io = gg
		ip = ge
		iq = d1
		ir = yu
		goto t
	}
	in = Mc
	goto iL
iM:
	m.StepsLeft = b - 1
	Fn4055(m, pc)
	a = m.M
	b = m.StepsLeft
	Mf = m.G1
	if Mf == 1 {
		io = gg
		ip = in
		iq = d1
		ir = 2
		goto t
	}
	goto iN
iO:
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	goto iP
iQ:
	m.StepsLeft = b - 1
	Fn5311(m, pb, k9, 16994009, im)
	a = m.M
	b = m.StepsLeft
	Mi = m.G1
	if Mi == 1 {
		io = gg
		ip = in
		iq = d1
		ir = 3
		goto t
	}
	goto iR
iT:
	m.StepsLeft = b - 1
	Ml = Fn6522(m, d1)
	a = m.M
	b = m.StepsLeft
	Mm = m.G1
	if Mm == 1 {
		io = yv
		ip = yw
		iq = d1
		ir = 4
		goto t
	}
	goto aA
iU:
	m.G0 = im + 16
	yx = d1
	goto aB
d5:
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = 7
	Mz = *(*int32)(unsafe.Add(a, uint32(aX+24)))
	*(*int32)(unsafe.Add(a, uint32(Mz))) = e3
	lb = base.B2i32(e3 == 0)
	goto d6
d7:
	if lb != 0 {
		pf = lb
		goto V
	}
	pd = e3 & 3
	if pd != 0 {
		pf = pd
		goto V
	}
	pe = pd
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn4361(m, bm, e3)
	a = m.M
	b = m.StepsLeft
	MC = m.G1
	if MC == 1 {
		A = bm
		B = b3
		C = aX
		D = b4
		E = e3
		F = pe
		G = gc
		H = il
		I = gd
		J = b5
		K = b6
		L = e0
		N = b8
		O = b9
		P = ca
		Q = cb
		R = 22
		goto b
	}
	goto ea
eb:
	pg = 4
	yy = *(*int32)(unsafe.Add(a, uint32(aX+pg)))
	lc = *(*int32)(unsafe.Add(a, uint32(yy+8)))
	is = *(*int32)(unsafe.Add(a, uint32(yy+pg)))
	*(*int32)(unsafe.Add(a, uint32(lc+pg))) = is
	yz = base.B2i32(is == 0)
	if is == 0 {
		aG = bm
		aH = b3
		ao = aX
		aI = b4
		aJ = is
		aK = lc
		aL = gc
		aM = yz
		aN = gd
		aO = b5
		aP = b6
		aQ = e0
		aR = b7
		aS = b8
		aT = b9
		aU = ca
		aV = cb
		goto e
	}
	yA = is + 8
	*(*int32)(unsafe.Add(a, uint32(yA))) = lc
	aG = bm
	aH = b3
	ao = aX
	aI = b4
	aJ = yA
	aK = lc
	aL = gc
	aM = yz
	aN = gd
	aO = b5
	aP = b6
	aQ = e0
	aR = b7
	aS = b8
	aT = b9
	aU = ca
	aV = cb
	goto e
ed:
	d2 = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	yD = *(*int32)(unsafe.Add(a, uint32(d2)))
	MF = base.B2i32(yD != 2)
	if yD != 2 {
		aG = gh
		aH = gi
		ao = e4
		aI = gj
		aJ = d2
		aK = MF
		aL = gk
		aM = it
		aN = gl
		aO = gm
		aP = gn
		aQ = gp
		aR = gq
		aS = gr
		aT = gs
		aU = gt
		aV = gu
		goto e
	}
	yE = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	MG = base.B2i32(yE != 41)
	if yE != 41 {
		aG = gh
		aH = gi
		ao = e4
		aI = gj
		aJ = d2
		aK = MG
		aL = gk
		aM = it
		aN = gl
		aO = gm
		aP = gn
		aQ = gp
		aR = gq
		aS = gr
		aT = gs
		aU = gt
		aV = gu
		goto e
	}
	MH = *(*int32)(unsafe.Add(a, uint32(d2+24)))
	yF = *(*int32)(unsafe.Add(a, uint32(MH)))
	MI = base.B2i32(yF != 3)
	if yF != 3 {
		aG = gh
		aH = gi
		ao = e4
		aI = gj
		aJ = d2
		aK = MI
		aL = gk
		aM = it
		aN = gl
		aO = gm
		aP = gn
		aQ = gp
		aR = gq
		aS = gr
		aT = gs
		aU = gt
		aV = gu
		goto e
	}
	ld = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	yG = 4
	iu = *(*int32)(unsafe.Add(a, uint32(d2+yG)))
	*(*int32)(unsafe.Add(a, uint32(ld+yG))) = iu
	yH = base.B2i32(iu == 0)
	if iu == 0 {
		aG = gh
		aH = gi
		ao = e4
		aI = gj
		aJ = iu
		aK = ld
		aL = gk
		aM = yH
		aN = gl
		aO = gm
		aP = gn
		aQ = gp
		aR = gq
		aS = gr
		aT = gs
		aU = gt
		aV = gu
		goto e
	}
	yI = iu + 8
	*(*int32)(unsafe.Add(a, uint32(yI))) = ld
	yJ = yI
	yK = ld
	yL = yH
	goto ee
ef:
	yM = ao + 12
	MK = *(*int32)(unsafe.Add(a, uint32(yM)))
	yN = MK
	yO = yM
	goto eg
ei:
	le = yP
	goto ej
ek:
	if le != 0 {
		d6 = cC
		dj = iv
		cc = le
		aY = gv
		cd = ph
		e = e5
		S = cD
		aZ = dh
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	yQ = *(*int32)(unsafe.Add(a, uint32(d3)))
	MN = base.B2i32(yQ != 2)
	if yQ != 2 {
		d6 = cC
		dj = iv
		cc = MN
		aY = gv
		cd = d3
		e = e5
		S = cD
		aZ = dh
		goto n
	}
	MO = *(*int32)(unsafe.Add(a, uint32(d3+12)))
	if MO != 23 {
		goto iV
	}
	MP = *(*int32)(unsafe.Add(a, uint32(d3+24)))
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	yR = *(*int32)(unsafe.Add(a, uint32(MQ+4)))
	if yR == 0 {
		yY = gv
		goto iW
	}
	e6 = yR
	iw = 0
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MR = *(*int32)(unsafe.Add(a, uint32(e6)))
	yS = MR - 2
	switch yS {
	case 0:
		goto iY
	case 1:
		d6 = cC
		dj = e6
		cc = iw
		aY = yS
		cd = d3
		e = e5
		S = cD
		aZ = dh
		goto n
	case 2:
		goto iZ
	default:
		yT = iw
	}
i0:
	yU = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	yV = 0
	yW = base.B2i32(yU == yV)
	if yW == yV {
		e6 = yU
		iw = yT
		goto iX
	}
	yY = yW
iW:
	gw = d3
	lf = yY
	d4 = 0
	lg = e5
aC:
	yZ = *(*int32)(unsafe.Add(a, uint32(d4)))
	MU = base.B2i32(yZ != 2)
	if yZ != 2 {
		d6 = cC
		dj = MU
		cc = gw
		aY = lf
		cd = d4
		e = lg
		S = cD
		aZ = dh
		goto n
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(d4+12)))
	MV = base.B2i32(y0 != 41)
	if y0 != 41 {
		d6 = cC
		dj = MV
		cc = gw
		aY = lf
		cd = d4
		e = lg
		S = cD
		aZ = dh
		goto n
	}
	y1 = 24
	MW = *(*int32)(unsafe.Add(a, uint32(d4+y1)))
	y2 = *(*int32)(unsafe.Add(a, uint32(MW)))
	y3 = *(*int32)(unsafe.Add(a, uint32(d+y1)))
	MX = *(*int32)(unsafe.Add(a, uint32(y3)))
	y4 = y2 + MX&-2 | 1 - 2
	*(*int32)(unsafe.Add(a, uint32(y3))) = y4
	lh = base.B2i32(gw == 0)
	e7 = gw
	pj = y4
	gx = d4
	pk = y2
	goto el
iV:
	gw = 0
	lf = gv
	d4 = d3
	lg = e5
	goto aC
iY:
	pi = e6 + 36
	yX = int32(*(*uint16)(unsafe.Add(a, uint32(pi))))
	MT = yX | iw
	*(*uint16)(unsafe.Add(a, uint32(pi))) = uint16(MT)
	gw = d3
	lf = pi
	d4 = e6
	lg = yX
	goto aC
iZ:
	MS = int32(*(*uint16)(unsafe.Add(a, uint32(e6+12))))
	yT = MS | iw
	goto i0
em:
	if lh != 0 {
		zA = lh
		zB = e7
		zC = pj
		iA = gx
		pv = pk
		pw = cD
		px = dh
		goto ey
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(e7+24)))
	y5 = *(*int32)(unsafe.Add(a, uint32(MZ)))
	pl = y5 + 28
	M0 = *(*int32)(unsafe.Add(a, uint32(pl)))
	y6 = M0 - 1
	*(*int32)(unsafe.Add(a, uint32(pl))) = y6
	gy = y5
	pm = y6
	pn = pl
	goto en
eo:
	if pm == 0 {
		goto i1
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	M2 = base.B2i32(za&16 == 0)
	if za&16 == 0 {
		goto i2
	}
	M3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	zb = M3
i3:
	lj = zb + 44
	po = M2
	goto ep
i1:
	li = *(*int32)(unsafe.Add(a, uint32(gy+8)))
	y7 = 4
	ix = *(*int32)(unsafe.Add(a, uint32(gy+y7)))
	*(*int32)(unsafe.Add(a, uint32(li+y7))) = ix
	y8 = base.B2i32(ix == 0)
	if ix == 0 {
		di = gy
		pq = ix
		pr = y8
		iy = cD
		ps = li
		goto W
	}
	y9 = ix + 8
	*(*int32)(unsafe.Add(a, uint32(y9))) = li
	di = gy
	pq = y9
	pr = y8
	iy = cD
	ps = li
	goto W
i2:
	zb = 0
	goto i3
eq:
	m.StepsLeft = b - 1
	M5 = Fn5309(m, lj, 36)
	a = m.M
	b = m.StepsLeft
	M6 = m.G1
	if M6 == 1 {
		A = n
		B = cC
		C = d
		D = a1
		E = lj
		F = e7
		G = po
		H = gx
		I = pn
		J = Y
		K = cD
		L = dh
		N = h
		O = aa
		P = ab
		Q = ac
		R = 23
		goto b
	}
	d5 = M5
	goto er
es:
	*(*int64)(unsafe.Add(a, uint32(d5))) = 1
	M8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	zc = M8 + 68
	zd = *(*int32)(unsafe.Add(a, uint32(zc)))
	ze = zd + 1
	*(*int32)(unsafe.Add(a, uint32(zc))) = ze
	pp = d5 + 32
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(pp))))
	Na = M9 & 192
	*(*uint8)(unsafe.Add(a, uint32(pp))) = uint8(Na)
	zf = 24
	CS = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d5+zf))) = CS
	*(*int64)(unsafe.Add(a, uint32(d5+16))) = CS
	zg = d5 + 12
	*(*int32)(unsafe.Add(a, uint32(zg))) = zd
	zh = *(*int32)(unsafe.Add(a, uint32(e7+zf)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = d5
	zi = zh
	zj = zg
	zk = ze
	zl = pp
	goto et
eu:
	zm = 32
	zn = di + zm
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(zn))))
	Nd = Nc | zm
	*(*uint8)(unsafe.Add(a, uint32(zn))) = uint8(Nd)
	zo = 4
	zp = di + zo
	pt = gx + zo
	Ne = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = Ne
	*(*int32)(unsafe.Add(a, uint32(pt))) = di
	*(*int32)(unsafe.Add(a, uint32(di+28))) = 1
	zq = di + 8
	*(*int32)(unsafe.Add(a, uint32(zq))) = gx
	pu = *(*int32)(unsafe.Add(a, uint32(zp)))
	zr = 0
	zs = base.B2i32(pu == zr)
	if zs == zr {
		goto i4
	}
	zu = pu
i5:
	zv = e7
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = *(*int32)(unsafe.Add(a, uint32(zv+4)))
	zw = 0
	zx = base.B2i32(lk == zw)
	if zx == zw {
		goto i7
	}
	zz = zx
i8:
	ll = zz
	iz = lk
	lm = zs
	ln = zu
	lo = zq
	lp = pt
	goto ev
i4:
	zt = pu + 8
	*(*int32)(unsafe.Add(a, uint32(zt))) = di
	zu = zt
	goto i5
i7:
	zy = *(*int32)(unsafe.Add(a, uint32(lk)))
	Nf = base.B2i32(zy&-2 != 2)
	if zy&-2 != 2 {
		zv = lk
		goto i6
	}
	zz = Nf
	goto i8
ew:
	m.StepsLeft = b - 1
	Fn5390(m, n, cC, iz, a1)
	a = m.M
	b = m.StepsLeft
	Nh = m.G1
	if Nh == 1 {
		A = n
		B = cC
		C = d
		D = a1
		E = ll
		F = iz
		G = lm
		H = ln
		I = lo
		J = Y
		K = iy
		L = lp
		N = h
		O = aa
		P = ab
		Q = ac
		R = 24
		goto b
	}
	goto ex
ez:
	lq = *(*int32)(unsafe.Add(a, uint32(iA+8)))
	zD = 4
	py = lq + zD
	gz = *(*int32)(unsafe.Add(a, uint32(iA+zD)))
	*(*int32)(unsafe.Add(a, uint32(py))) = gz
	Nk = base.B2i32(gz == 0)
	if gz == 0 {
		d6 = Nk
		dj = gz
		cc = lq
		aY = py
		cd = iA
		e = pv
		S = pw
		aZ = px
		goto n
	}
	zE = gz + 8
	*(*int32)(unsafe.Add(a, uint32(zE))) = lq
	zF = zE
	zG = gz
	zH = lq
	zI = py
	goto eA
eB:
	lr = d6
	goto eC
eD:
	if lr != 0 {
		bC = lr
		bD = a1
		bE = dj
		bF = cc
		bG = aY
		bH = cd
		bI = aZ
		goto f
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ls != 78 {
		goto i9
	}
ja:
	lt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	No = base.B2i32(lt == 0)
	if lt == 0 {
		bC = No
		bD = a1
		bE = lt
		bF = cc
		bG = aY
		bH = cd
		bI = aZ
		goto f
	}
	cU = lt
	gA = cc
	d7 = cd
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Np = *(*int32)(unsafe.Add(a, uint32(cU)))
	if Np != 2 {
		goto jb
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(cU+12)))
	zK = Nq - 10
	switch zK {
	case 0:
		goto jc
	default:
		bC = zK
		bD = a1
		bE = cU
		bF = gA
		bG = aY
		bH = d7
		bI = aZ
		goto f
	case 13:
		goto jd
	case 17:
		goto je
	}
i9:
	Nn = base.B2i32(ls != 25)
	if ls != 25 {
		AL = Nn
		am = a1
		ee = ls
		a8 = cc
		U = aY
		ad = cd
		k = aZ
		goto fc
	}
	goto ja
jc:
	Nx = base.B2i32(d == 0)
	if d == 0 {
		bC = Nx
		bD = a1
		bE = cU
		bF = gA
		bG = aY
		bH = d7
		bI = aZ
		goto f
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Ny = *(*int32)(unsafe.Add(a, uint32(zQ)))
	zR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	pF = base.B2i32(zR == 78)
	ce = Ny
	iB = zQ
	gC = zR
	goto eE
jb:
	zJ = cU + 4
	pz = *(*int32)(unsafe.Add(a, uint32(zJ)))
	if pz != 0 {
		cU = pz
		goto L
	}
	bC = zJ
	bD = a1
	bE = pz
	bF = gA
	bG = aY
	bH = d7
	bI = aZ
	goto f
jd:
	Nr = *(*int32)(unsafe.Add(a, uint32(cU+24)))
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)))
	lu = *(*int32)(unsafe.Add(a, uint32(Ns+4)))
	Nt = base.B2i32(lu == 0)
	if lu == 0 {
		bC = Nt
		bD = a1
		bE = lu
		bF = gA
		bG = aY
		bH = d7
		bI = aZ
		goto f
	}
	d8 = lu
	gB = 0
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(d8)))
	zM = Nu - 2
	switch zM {
	case 0:
		goto jg
	case 1:
		zP = zM
		pE = d7
		goto aD
	case 2:
		goto jh
	default:
		pB = gB
	}
ji:
	zN = d8 + 4
	pC = *(*int32)(unsafe.Add(a, uint32(zN)))
	if pC != 0 {
		d8 = pC
		gB = pB
		goto jf
	}
	bC = zN
	bD = a1
	bE = pC
	bF = pB
	bG = aY
	bH = d7
	bI = aZ
	goto f
je:
	zL = cU + 4
	pA = *(*int32)(unsafe.Add(a, uint32(zL)))
	if pA != 0 {
		cU = pA
		goto L
	}
	bC = zL
	bD = a1
	bE = pA
	bF = gA
	bG = aY
	bH = d7
	bI = aZ
	goto f
aD:
	if d8 != 0 {
		cU = d8
		gA = gB
		d7 = pE
		goto L
	}
	bC = zP
	bD = a1
	bE = d8
	bF = gB
	bG = aY
	bH = pE
	bI = aZ
	goto f
jg:
	pD = d8 + 36
	Nw = int32(*(*uint16)(unsafe.Add(a, uint32(pD))))
	zO = gB | Nw
	*(*uint16)(unsafe.Add(a, uint32(pD))) = uint16(zO)
	zP = zO
	pE = pD
	goto aD
jh:
	Nv = int32(*(*uint16)(unsafe.Add(a, uint32(d8+12))))
	pB = gB | Nv
	goto ji
eF:
	if pF == 0 {
		goto jj
	}
jk:
	zS = *(*int32)(unsafe.Add(a, uint32(iB+4)))
	if zS != 0 {
		bC = zS
		bD = a1
		bE = ce
		bF = iB
		bG = aY
		bH = gC
		bI = aZ
		goto f
	}
	if ce&1 != 0 {
		goto jl
	}
	NB = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	NC = *(*int32)(unsafe.Add(a, uint32(ce+16)))
	ND = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	NE = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	zT = NC
	pG = ND
	zU = NB
	pH = NE
jm:
	lv = base.B2i32(32767 < uint32(pH))
	iC = pG | 128
	dk = pH
	cE = zT
	dl = pG
	dm = zU
	goto eG
jj:
	NA = base.B2i32(gC != 25)
	if gC != 25 {
		Ag = NA
		pX = a1
		cV = ce
		Ah = iB
		Ai = aY
		Aj = gC
		Ak = aZ
		goto eU
	}
	goto jk
jl:
	zT = int32(uint32(ce)>>1) & 7
	pG = int32(uint32(ce)>>4) & 8191
	zU = 0
	pH = int32(uint32(ce) >> 17)
	goto jm
eH:
	if lv != 0 {
		lw = lv
		goto z
	}
	NG = base.B2i32(8191 < uint32(dl))
	if 8191 < uint32(dl) {
		lw = NG
		goto z
	}
	zV = base.B2i32(7 < uint32(cE))
	if 7 < uint32(cE) {
		lw = zV
		goto z
	}
	if dm != 0 {
		lw = zV
		goto z
	}
	zW = dk<<17 | iC<<4
	zX = 1
	zY = zW | cE<<(uint(zX)%32)
	Ad = zY
	gG = zW
	bV = zY | zX
	goto eL
z:
	pI = lw
	goto eI
eJ:
	pJ = 0
	NI = m.G1
	if NI == 2 {
		goto jn
	}
	lx = dk
	ly = iC
	lz = cE
	gE = dm
	zZ = pJ
	z0 = pJ
jo:
	NT = m.G1
	if NT == 2 {
		goto jp
	}
	lA = pJ
jq:
	N0 = m.G1
	if N0 == 0 {
		goto jr
	}
	d9 = zZ
	pL = z0
js:
	N4 = m.G1
	z2 = 0
	if base.B2i32(N4 == z2)|base.B2i32(lA == z2) != 0 {
		goto jt
	}
	e8 = gE
ju:
	N7 = m.G1
	if N7 == 0 {
		goto jv
	}
	lB = lx
	pM = ly
	pN = lz
jw:
	N9 = m.G1
	if N9 == 0 {
		goto jx
	}
	lC = lB
jy:
	Oa = m.G1
	if base.B2i32(Oa == 0)|base.B2i32(lA == 1) != 0 {
		goto jz
	}
jA:
	z7 = lC
jB:
	Oc = m.G1
	if Oc != 0 {
		goto jC
	}
	pO = pL + 628
jD:
	z8 = z7
	pP = pN
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Od = m.G1
	if Od != 0 {
		goto jF
	}
	pQ = d9 + 12
jG:
	Oe = m.G1
	if base.B2i32(Oe == 0)|base.B2i32(lA == 2) != 0 {
		goto jH
	}
jI:
	Oh = m.G1
	if Oh == 0 {
		goto jJ
	}
	z9 = pP
jK:
	Oj = m.G1
	if Oj == 0 {
		goto jL
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Ov = m.G1
	if Ov == 1 {
		A = n
		B = pI
		C = d
		D = a1
		E = iC
		F = dk
		G = cE
		H = dl
		I = e
		J = Y
		K = S
		L = dm
		N = h
		O = aa
		P = ab
		Q = ac
		R = 25
		goto b
	}
	Ac = Ab
	goto eK
jn:
	NJ = m.G2
	NK = m.G2
	NL = *(*int32)(unsafe.Add(a, uint32(NK)))
	*(*int32)(unsafe.Add(a, uint32(NJ))) = NL - 24
	NM = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(NM)))
	NN = *(*int32)(unsafe.Add(a, uint32(gD)))
	NO = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	NP = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	NQ = *(*int32)(unsafe.Add(a, uint32(gD)+16))
	NR = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	NS = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	lx = NN
	ly = NS
	lz = NO
	gE = NP
	zZ = NQ
	z0 = NR
	goto jo
M:
	Om = m.G2
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	*(*int32)(unsafe.Add(a, uint32(On))) = pV
	Oo = m.G2
	Op = m.G2
	Oq = *(*int32)(unsafe.Add(a, uint32(Op)))
	*(*int32)(unsafe.Add(a, uint32(Oo))) = Oq + 4
	Or = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(Or)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = pR
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = pS
	*(*int32)(unsafe.Add(a, uint32(gF)+8)) = pT
	*(*int32)(unsafe.Add(a, uint32(gF)+12)) = pU
	*(*int32)(unsafe.Add(a, uint32(gF)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(gF)+20)) = pL
	Os = m.G2
	Ot = m.G2
	Ou = *(*int32)(unsafe.Add(a, uint32(Ot)))
	*(*int32)(unsafe.Add(a, uint32(Os))) = Ou + 24
	Ab = 0
	goto aE
jp:
	NU = m.G2
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	*(*int32)(unsafe.Add(a, uint32(NU))) = NW - 4
	NX = m.G2
	NY = *(*int32)(unsafe.Add(a, uint32(NX)))
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)))
	lA = NZ
	goto jq
jr:
	N1 = m.G0
	pK = N1 - 16
	m.G0 = pK
	N2 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(pK)+12)) = 0
	if gE != 0 {
		goto jM
	}
jN:
	d9 = pK
	pL = N2
	goto js
jM:
	z1 = gE + 4
	N3 = *(*int32)(unsafe.Add(a, uint32(z1)))
	*(*int32)(unsafe.Add(a, uint32(z1))) = N3 + 1
	goto jN
jt:
	z3 = 1
	m.StepsLeft = b - 1
	N5 = Fn4841(m, 10, gE, 20, z3)
	a = m.M
	b = m.StepsLeft
	N6 = m.G1
	if N6 == z3 {
		pR = lx
		pS = ly
		pT = lz
		pU = gE
		pV = 0
		goto M
	}
	e8 = N5
	goto ju
jv:
	*(*int32)(unsafe.Add(a, uint32(e8+16))) = lz
	z4 = e8 + 12
	*(*int32)(unsafe.Add(a, uint32(z4))) = ly
	z5 = e8 + 8
	*(*int32)(unsafe.Add(a, uint32(z5))) = lx
	N8 = *(*int32)(unsafe.Add(a, _consts[50]))
	lB = N8
	pM = z5
	pN = z4
	goto jw
jx:
	if lB != 0 {
		z7 = lB
		goto jB
	}
	lC = d9 + 8
	goto jy
jz:
	m.StepsLeft = b - 1
	Fn8975(m, lC)
	a = m.M
	b = m.StepsLeft
	z6 = 1
	Ob = m.G1
	if Ob == z6 {
		pR = lC
		pS = pM
		pT = pN
		pU = e8
		pV = z6
		goto M
	}
	goto jA
jC:
	pO = pM
	goto jD
jF:
	pQ = z8
	goto jG
jH:
	m.StepsLeft = b - 1
	Of = Fn7367(m, pO, e8, 4621, pQ)
	a = m.M
	b = m.StepsLeft
	Og = m.G1
	if Og == 1 {
		pR = pQ
		pS = pO
		pT = pP
		pU = e8
		pV = 2
		goto M
	}
	goto jI
jJ:
	lD = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	Oi = base.B2i32(lD == 0)
	if lD == 0 {
		z8 = Oi
		pP = lD
		goto jE
	}
	z9 = lD
	goto jK
jL:
	Ok = *(*int32)(unsafe.Add(a, _consts[50]))
	if Ok == 0 {
		goto jO
	}
	Aa = z9
jP:
	m.G0 = d9 + 16
	Ab = Aa
	goto aE
jO:
	m.StepsLeft = b - 1
	Fn8978(m, d9+8)
	a = m.M
	b = m.StepsLeft
	Ol = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	Aa = Ol
	goto jP
eM:
	if bV != 0 {
		goto jQ
	}
jR:
	Ae = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(Ae))) = bV
	bC = Ae
	bD = gG
	bE = bV
	bF = dk
	bG = cE
	bH = dl
	bI = dm
	goto f
jS:
	pW = Ox
	goto eN
jQ:
	Ox = base.B2i32(bV&3 == 0)
	if bV&3 == 0 {
		goto jS
	}
	goto jR
eO:
	m.StepsLeft = b - 1
	Fn4361(m, n, bV)
	a = m.M
	b = m.StepsLeft
	Oz = m.G1
	if Oz == 1 {
		A = n
		B = pW
		C = d
		D = gG
		E = bV
		F = dk
		G = cE
		H = dl
		I = e
		J = Y
		K = S
		L = dm
		N = h
		O = aa
		P = ab
		Q = ac
		R = 26
		goto b
	}
	goto eP
eQ:
	Af = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(Af))) = bV
	lE = Af
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn4361(m, n, bV)
	a = m.M
	b = m.StepsLeft
	OC = m.G1
	if OC == 1 {
		A = n
		B = lE
		C = d
		D = gG
		E = bV
		F = dk
		G = cE
		H = dl
		I = e
		J = Y
		K = S
		L = dm
		N = h
		O = aa
		P = ab
		Q = ac
		R = 27
		goto b
	}
	goto eT
eV:
	if cV&1 != 0 {
		goto jT
	}
	OF = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	OG = *(*int32)(unsafe.Add(a, uint32(cV+16)))
	OH = *(*int32)(unsafe.Add(a, uint32(cV+12)))
	OI = *(*int32)(unsafe.Add(a, uint32(cV+8)))
	Al = OG
	pY = OH
	Am = OF
	pZ = OI
jU:
	lF = base.B2i32(32767 < uint32(pZ))
	iD = pY | 128
	ea = pZ
	cW = Al
	eb = pY
	ec = Am
	goto eW
jT:
	Al = int32(uint32(cV)>>1) & 7
	pY = int32(uint32(cV)>>4) & 8191
	Am = 0
	pZ = int32(uint32(cV) >> 17)
	goto jU
eX:
	if lF != 0 {
		lG = lF
		goto A
	}
	OK = base.B2i32(8191 < uint32(eb))
	if 8191 < uint32(eb) {
		lG = OK
		goto A
	}
	An = base.B2i32(7 < uint32(cW))
	if 7 < uint32(cW) {
		lG = An
		goto A
	}
	if ec != 0 {
		lG = An
		goto A
	}
	Ao = ea<<17 | iD<<4
	Ap = 1
	Aq = Ao | cW<<(uint(Ap)%32)
	AF = Aq
	iE = Ao
	cf = Aq | Ap
	goto e1
A:
	p0 = lG
	goto eY
eZ:
	p1 = 0
	OM = m.G1
	if OM == 2 {
		goto jV
	}
	lH = ea
	lI = iD
	lJ = cW
	gI = ec
	Ar = p1
	As = p1
jW:
	OX = m.G1
	if OX == 2 {
		goto jX
	}
	lK = p1
jY:
	O4 = m.G1
	if O4 == 0 {
		goto jZ
	}
	ed = Ar
	p3 = As
j0:
	O8 = m.G1
	Au = 0
	if base.B2i32(O8 == Au)|base.B2i32(lK == Au) != 0 {
		goto j1
	}
	e9 = gI
j2:
	Pb = m.G1
	if Pb == 0 {
		goto j3
	}
	lL = lH
	p4 = lI
	p5 = lJ
j4:
	Pd = m.G1
	if Pd == 0 {
		goto j5
	}
	lM = lL
j6:
	Pe = m.G1
	if base.B2i32(Pe == 0)|base.B2i32(lK == 1) != 0 {
		goto j7
	}
j8:
	Az = lM
j9:
	Pg = m.G1
	if Pg != 0 {
		goto ka
	}
	p6 = p3 + 628
kb:
	AA = Az
	p7 = p5
kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ph = m.G1
	if Ph != 0 {
		goto kd
	}
	p8 = ed + 12
ke:
	Pi = m.G1
	if base.B2i32(Pi == 0)|base.B2i32(lK == 2) != 0 {
		goto kf
	}
kg:
	Pl = m.G1
	if Pl == 0 {
		goto kh
	}
	AB = p7
ki:
	Pn = m.G1
	if Pn == 0 {
		goto kj
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Pz = m.G1
	if Pz == 1 {
		A = n
		B = p0
		C = d
		D = pX
		E = iD
		F = ea
		G = cW
		H = eb
		I = e
		J = Y
		K = S
		L = ec
		N = h
		O = aa
		P = ab
		Q = ac
		R = 28
		goto b
	}
	AE = AD
	goto e0
jV:
	ON = m.G2
	OO = m.G2
	OP = *(*int32)(unsafe.Add(a, uint32(OO)))
	*(*int32)(unsafe.Add(a, uint32(ON))) = OP - 24
	OQ = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(OQ)))
	OR = *(*int32)(unsafe.Add(a, uint32(gH)))
	OS = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	OT = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	OU = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	OV = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	OW = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	lH = OR
	lI = OW
	lJ = OS
	gI = OT
	Ar = OU
	As = OV
	goto jW
N:
	Pq = m.G2
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)))
	*(*int32)(unsafe.Add(a, uint32(Pr))) = qd
	Ps = m.G2
	Pt = m.G2
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)))
	*(*int32)(unsafe.Add(a, uint32(Ps))) = Pu + 4
	Pv = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(Pv)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = p9
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = qa
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = qb
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = qc
	*(*int32)(unsafe.Add(a, uint32(gJ)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(gJ)+20)) = p3
	Pw = m.G2
	Px = m.G2
	Py = *(*int32)(unsafe.Add(a, uint32(Px)))
	*(*int32)(unsafe.Add(a, uint32(Pw))) = Py + 24
	AD = 0
	goto aF
jX:
	OY = m.G2
	OZ = m.G2
	O0 = *(*int32)(unsafe.Add(a, uint32(OZ)))
	*(*int32)(unsafe.Add(a, uint32(OY))) = O0 - 4
	O1 = m.G2
	O2 = *(*int32)(unsafe.Add(a, uint32(O1)))
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	lK = O3
	goto jY
jZ:
	O5 = m.G0
	p2 = O5 - 16
	m.G0 = p2
	O6 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(p2)+12)) = 0
	if gI != 0 {
		goto kk
	}
kl:
	ed = p2
	p3 = O6
	goto j0
kk:
	At = gI + 4
	O7 = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(At))) = O7 + 1
	goto kl
j1:
	Av = 1
	m.StepsLeft = b - 1
	O9 = Fn4841(m, 10, gI, 20, Av)
	a = m.M
	b = m.StepsLeft
	Pa = m.G1
	if Pa == Av {
		p9 = lH
		qa = lI
		qb = lJ
		qc = gI
		qd = 0
		goto N
	}
	e9 = O9
	goto j2
j3:
	*(*int32)(unsafe.Add(a, uint32(e9+16))) = lJ
	Aw = e9 + 12
	*(*int32)(unsafe.Add(a, uint32(Aw))) = lI
	Ax = e9 + 8
	*(*int32)(unsafe.Add(a, uint32(Ax))) = lH
	Pc = *(*int32)(unsafe.Add(a, _consts[50]))
	lL = Pc
	p4 = Ax
	p5 = Aw
	goto j4
j5:
	if lL != 0 {
		Az = lL
		goto j9
	}
	lM = ed + 8
	goto j6
j7:
	m.StepsLeft = b - 1
	Fn8975(m, lM)
	a = m.M
	b = m.StepsLeft
	Ay = 1
	Pf = m.G1
	if Pf == Ay {
		p9 = lM
		qa = p4
		qb = p5
		qc = e9
		qd = Ay
		goto N
	}
	goto j8
ka:
	p6 = p4
	goto kb
kd:
	p8 = AA
	goto ke
kf:
	m.StepsLeft = b - 1
	Pj = Fn7367(m, p6, e9, 4621, p8)
	a = m.M
	b = m.StepsLeft
	Pk = m.G1
	if Pk == 1 {
		p9 = p8
		qa = p6
		qb = p7
		qc = e9
		qd = 2
		goto N
	}
	goto kg
kh:
	lN = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	Pm = base.B2i32(lN == 0)
	if lN == 0 {
		AA = Pm
		p7 = lN
		goto kc
	}
	AB = lN
	goto ki
kj:
	Po = *(*int32)(unsafe.Add(a, _consts[50]))
	if Po == 0 {
		goto km
	}
	AC = AB
kn:
	m.G0 = ed + 16
	AD = AC
	goto aF
km:
	m.StepsLeft = b - 1
	Fn8978(m, ed+8)
	a = m.M
	b = m.StepsLeft
	Pp = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	AC = Pp
	goto kn
e2:
	if cf != 0 {
		goto ko
	}
kp:
	AG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = cf
	bC = AG
	bD = iE
	bE = cf
	bF = ea
	bG = cW
	bH = eb
	bI = ec
	goto f
kq:
	qe = PB
	goto e3
ko:
	PB = base.B2i32(cf&3 == 0)
	if cf&3 == 0 {
		goto kq
	}
	goto kp
e4:
	m.StepsLeft = b - 1
	Fn4361(m, n, cf)
	a = m.M
	b = m.StepsLeft
	PD = m.G1
	if PD == 1 {
		A = n
		B = qe
		C = d
		D = iE
		E = cf
		F = ea
		G = cW
		H = eb
		I = e
		J = Y
		K = S
		L = ec
		N = h
		O = aa
		P = ab
		Q = ac
		R = 29
		goto b
	}
	goto e5
e6:
	AH = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(AH))) = cf
	qf = AH
	goto e7
e8:
	m.StepsLeft = b - 1
	Fn4361(m, n, cf)
	a = m.M
	b = m.StepsLeft
	PG = m.G1
	if PG == 1 {
		A = n
		B = qf
		C = d
		D = iE
		E = cf
		F = ea
		G = cW
		H = eb
		I = e
		J = Y
		K = S
		L = ec
		N = h
		O = aa
		P = ab
		Q = ac
		R = 30
		goto b
	}
	goto e9
fa:
	AI = d + 12
	PI = *(*int32)(unsafe.Add(a, uint32(AI)))
	AJ = AI
	AK = PI
	goto fb
fd:
	aW = AL
	goto fe
ff:
	switch aW {
	case 0:
		goto kr
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		x = n
		q = aW
		y = ee
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	case 10:
		goto ks
	case 12:
		goto kt
	case 35:
		goto ku
	default:
	}
	P9 = base.B2i32(ee != 111)
	if ee != 111 {
		x = n
		q = P9
		y = ee
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	qq = 4
	qr = *(*int32)(unsafe.Add(a, uint32(d+qq)))
	fb = *(*int32)(unsafe.Add(a, uint32(qr)))
	Qa = base.B2i32(fb != qq)
	if fb != qq {
		Ck = n
		ek = Qa
		cH = qr
		gZ = fb
		el = U
		iR = ad
		dr = e
		ds = k
		dt = h
		goto fH
	}
	ef = *(*int32)(unsafe.Add(a, uint32(qr+4)))
	Qb = base.B2i32(ef == 0)
	if ef == 0 {
		x = n
		q = Qb
		y = ef
		r = fb
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(ef)))
	Qc = base.B2i32(Bg != 2)
	if Bg != 2 {
		x = n
		q = Qc
		y = ef
		r = fb
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	Qd = base.B2i32(Bh != 10)
	if Bh != 10 {
		x = n
		q = Qd
		y = ef
		r = fb
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 112
	Qe = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)))
	lU = *(*int32)(unsafe.Add(a, uint32(Qf+4)))
	if lU != 0 {
		x = n
		q = lU
		y = ef
		r = fb
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	lV = Qg + 85
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	Qh = base.B2i32(iH&1 == 0)
	if iH&1 == 0 {
		x = Qh
		q = lU
		y = lV
		r = iH
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	Bi = iH | 2
	*(*uint8)(unsafe.Add(a, uint32(lV))) = uint8(Bi)
	x = Bi
	q = lU
	y = lV
	r = iH
	s = U
	t = ad
	u = e
	v = k
	w = h
	goto a
ku:
	Ql = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Ql)))
	if Bm != 0 {
		x = n
		q = Bm
		y = ee
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Qm = base.B2i32(a4 == 0)
	if a4 == 0 {
		ap = n
		aq = Qm
		ar = d
		as = am
		at = a4
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(a4)))
	Qn = base.B2i32(Bn != 2)
	if Bn != 2 {
		ap = n
		aq = Qn
		ar = d
		as = am
		at = a4
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	Qo = base.B2i32(Bo != 48)
	if Bo != 48 {
		x = n
		q = Qo
		y = a4
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	Qp = base.B2i32(dn == 0)
	if dn == 0 {
		x = n
		q = Qp
		y = a4
		r = dn
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	eh = 2
	Bp = *(*int32)(unsafe.Add(a, uint32(dn)))
	Qq = base.B2i32(Bp != eh)
	if Bp != eh {
		x = n
		q = Qq
		y = a4
		r = dn
		s = U
		t = eh
		u = e
		v = k
		w = h
		goto a
	}
	iI = -2114
	Qr = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	Bq = Qr - 22
	switch Bq {
	case 0, 6, 10:
		goto kv
	default:
		x = n
		q = Bq
		y = a4
		r = dn
		s = iI
		t = eh
		u = e
		v = k
		w = h
		goto a
	case 3:
		iJ = dn
		gQ = iI
		lW = eh
		goto aG
	}
kt:
	eg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Qi = base.B2i32(eg == 0)
	if eg == 0 {
		ap = Qi
		aq = aW
		ar = d
		as = am
		at = eg
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(eg)))
	Qj = base.B2i32(Bj != 2)
	if Bj != 2 {
		ap = Qj
		aq = aW
		ar = d
		as = am
		at = eg
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(eg+12)))
	Bk = Qk - 15
	switch Bk {
	case 0, 6:
		goto kw
	default:
		x = Bk
		q = aW
		y = eg
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
ks:
	fa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P0 = base.B2i32(fa == 0)
	if fa == 0 {
		ap = P0
		aq = aW
		ar = d
		as = am
		at = fa
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(fa)))
	P1 = base.B2i32(A5 != 2)
	if A5 != 2 {
		ap = P1
		aq = aW
		ar = d
		as = am
		at = fa
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	if P2 == 18 {
		goto kx
	}
	cF = d
ky:
	cg = *(*int32)(unsafe.Add(a, uint32(cF+4)))
	P3 = base.B2i32(cg == 0)
	if cg == 0 {
		x = P3
		q = aW
		y = cg
		r = cF
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	P4 = base.B2i32(A6 != 2)
	if A6 != 2 {
		x = P4
		q = aW
		y = cg
		r = cF
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(cg+12)))
	P5 = base.B2i32(A7 != 29)
	if A7 != 29 {
		x = P5
		q = aW
		y = cg
		r = cF
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	A8 = 24
	lS = *(*int32)(unsafe.Add(a, uint32(d+A8)))
	qm = *(*int32)(unsafe.Add(a, uint32(lS)))
	gO = *(*int32)(unsafe.Add(a, uint32(cg+A8)))
	A9 = *(*int32)(unsafe.Add(a, uint32(gO)))
	P6 = base.B2i32(qm != A9)
	if qm != A9 {
		x = P6
		q = qm
		y = cg
		r = cF
		s = gO
		t = lS
		u = e
		v = k
		w = h
		goto a
	}
	Ba = 4
	qn = *(*int32)(unsafe.Add(a, uint32(lS+Ba)))
	Bb = *(*int32)(unsafe.Add(a, uint32(gO+Ba)))
	P7 = base.B2i32(qn != Bb)
	if qn != Bb {
		x = P7
		q = qn
		y = cg
		r = cF
		s = gO
		t = lS
		u = e
		v = k
		w = h
		goto a
	}
	Bc = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	Bd = 4
	qo = *(*int32)(unsafe.Add(a, uint32(cg+Bd)))
	*(*int32)(unsafe.Add(a, uint32(Bc+Bd))) = qo
	if qo != 0 {
		goto kz
	}
kA:
	lT = *(*int32)(unsafe.Add(a, uint32(cF+8)))
	Be = 4
	qp = lT + Be
	gP = *(*int32)(unsafe.Add(a, uint32(cF+Be)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = gP
	P8 = base.B2i32(gP == 0)
	if gP == 0 {
		x = P8
		q = qp
		y = gP
		r = cF
		s = gO
		t = lT
		u = e
		v = k
		w = h
		goto a
	}
	Bf = gP + 8
	*(*int32)(unsafe.Add(a, uint32(Bf))) = lT
	x = Bf
	q = qp
	y = gP
	r = cF
	s = gO
	t = lT
	u = e
	v = k
	w = h
	goto a
kr:
	a2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	PL = base.B2i32(a2 == 0)
	if a2 == 0 {
		ap = PL
		aq = aW
		ar = d
		as = am
		at = a2
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	AM = *(*int32)(unsafe.Add(a, uint32(a2)))
	PM = base.B2i32(AM != 2)
	if AM != 2 {
		ap = PM
		aq = aW
		ar = d
		as = am
		at = a2
		au = a8
		av = U
		aw = ad
		ax = e
		ay = Y
		az = S
		aA = k
		aB = Z
		aC = h
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	AN = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	PN = base.B2i32(AN != 29)
	if AN != 29 {
		x = PN
		q = aW
		y = a2
		r = a8
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	PO = base.B2i32(a3 == 0)
	if a3 == 0 {
		x = PO
		q = aW
		y = a2
		r = a3
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	AO = *(*int32)(unsafe.Add(a, uint32(a3)))
	PP = base.B2i32(AO != 2)
	if AO != 2 {
		x = PP
		q = aW
		y = a2
		r = a3
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	AP = PQ - 18
	switch AP {
	case 0:
	default:
		x = AP
		q = aW
		y = a2
		r = a3
		s = U
		t = ad
		u = e
		v = k
		w = h
		goto a
	case 11:
		goto kB
	}
	bn = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	PU = base.B2i32(bn == 0)
	if bn == 0 {
		x = PU
		q = aW
		y = a2
		r = a3
		s = U
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	AW = *(*int32)(unsafe.Add(a, uint32(bn)))
	PV = base.B2i32(AW != 2)
	if AW != 2 {
		x = PV
		q = aW
		y = a2
		r = a3
		s = U
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	AX = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	PW = base.B2i32(AX != 29)
	if AX != 29 {
		x = PW
		q = aW
		y = a2
		r = a3
		s = U
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	AY = 24
	lP = *(*int32)(unsafe.Add(a, uint32(a2+AY)))
	ql = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, uint32(bn+AY)))
	AZ = *(*int32)(unsafe.Add(a, uint32(lQ)))
	PX = base.B2i32(ql != AZ)
	if ql != AZ {
		x = PX
		q = ql
		y = lP
		r = a3
		s = lQ
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	A0 = 4
	iF = *(*int32)(unsafe.Add(a, uint32(lP+A0)))
	A1 = *(*int32)(unsafe.Add(a, uint32(lQ+A0)))
	PY = base.B2i32(iF != A1)
	if iF != A1 {
		x = PY
		q = iF
		y = lP
		r = a3
		s = lQ
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	A2 = 8
	iG = *(*int32)(unsafe.Add(a, uint32(a3+A2)))
	A3 = 4
	lR = iG + A3
	*(*int32)(unsafe.Add(a, uint32(lR))) = bn
	*(*int32)(unsafe.Add(a, uint32(bn+A2))) = iG
	gN = *(*int32)(unsafe.Add(a, uint32(bn+A3)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = gN
	PZ = base.B2i32(gN == 0)
	if gN == 0 {
		x = PZ
		q = iF
		y = gN
		r = iG
		s = lR
		t = bn
		u = e
		v = k
		w = h
		goto a
	}
	A4 = gN + 8
	*(*int32)(unsafe.Add(a, uint32(A4))) = iG
	x = A4
	q = iF
	y = gN
	r = iG
	s = lR
	t = bn
	u = e
	v = k
	w = h
	goto a
kB:
	AQ = 24
	gK = *(*int32)(unsafe.Add(a, uint32(a2+AQ)))
	qg = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(a3+AQ)))
	AR = *(*int32)(unsafe.Add(a, uint32(gL)))
	PR = base.B2i32(qg != AR)
	if qg != AR {
		x = PR
		q = qg
		y = a2
		r = a3
		s = gL
		t = gK
		u = e
		v = k
		w = h
		goto a
	}
	AS = 4
	qh = *(*int32)(unsafe.Add(a, uint32(gK+AS)))
	AT = *(*int32)(unsafe.Add(a, uint32(gL+AS)))
	PS = base.B2i32(qh != AT)
	if qh != AT {
		x = PS
		q = qh
		y = a2
		r = a3
		s = gL
		t = gK
		u = e
		v = k
		w = h
		goto a
	}
	qi = 8
	AU = *(*int32)(unsafe.Add(a, uint32(a2+qi)))
	*(*int32)(unsafe.Add(a, uint32(a3+qi))) = AU
	qj = 4
	*(*int32)(unsafe.Add(a, uint32(AU+qj))) = a3
	lO = *(*int32)(unsafe.Add(a, uint32(d+qi)))
	qk = lO + qj
	gM = *(*int32)(unsafe.Add(a, uint32(d+qj)))
	*(*int32)(unsafe.Add(a, uint32(qk))) = gM
	PT = base.B2i32(gM == 0)
	if gM == 0 {
		x = PT
		q = qk
		y = gM
		r = lO
		s = gL
		t = gK
		u = e
		v = k
		w = h
		goto a
	}
	AV = gM + 8
	*(*int32)(unsafe.Add(a, uint32(AV))) = lO
	x = AV
	q = qk
	y = gM
	r = lO
	s = gL
	t = gK
	u = e
	v = k
	w = h
	goto a
kx:
	cF = fa
	goto ky
kz:
	*(*int32)(unsafe.Add(a, uint32(qo+8))) = Bc
	goto kA
kw:
	Bl = d + 12
	*(*int32)(unsafe.Add(a, uint32(Bl))) = 32
	x = Bl
	q = aW
	y = eg
	r = a8
	s = U
	t = ad
	u = e
	v = k
	w = h
	goto a
aG:
	Qv = *(*int32)(unsafe.Add(a, uint32(iJ+24)))
	gR = *(*int32)(unsafe.Add(a, uint32(Qv)))
	lX = gR & 1
	if lX != 0 {
		goto kC
	}
	Qw = *(*int32)(unsafe.Add(a, uint32(gR+12)))
	fc = Qw
kD:
	Qx = base.B2i32(fc|gQ != -1)
	if fc|gQ != -1 {
		x = n
		q = Qx
		y = a4
		r = iJ
		s = gQ
		t = lW
		u = gR
		v = fc
		w = lX
		goto a
	}
	Bt = lW & fc
	if Bt != 0 {
		x = n
		q = Bt
		y = a4
		r = iJ
		s = gQ
		t = lW
		u = gR
		v = fc
		w = lX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = 7
	Bu = *(*int32)(unsafe.Add(a, uint32(a4+24)))
	Qy = *(*int32)(unsafe.Add(a, uint32(Bu)))
	lY = Qy
	iK = a4
	do = iJ
	gS = gQ
	fd = Bu
	bW = gR
	dp = fc
	dq = lX
	goto fg
kv:
	ei = *(*int32)(unsafe.Add(a, uint32(dn+4)))
	Qs = base.B2i32(ei == 0)
	if ei == 0 {
		x = n
		q = Qs
		y = a4
		r = ei
		s = iI
		t = eh
		u = e
		v = k
		w = h
		goto a
	}
	Br = *(*int32)(unsafe.Add(a, uint32(ei)))
	Qt = base.B2i32(Br != 2)
	if Br != 2 {
		x = n
		q = Qt
		y = a4
		r = ei
		s = iI
		t = eh
		u = e
		v = k
		w = h
		goto a
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	Qu = base.B2i32(Bs != 25)
	if Bs != 25 {
		x = n
		q = Qu
		y = a4
		r = ei
		s = iI
		t = eh
		u = e
		v = k
		w = h
		goto a
	}
	iJ = ei
	gQ = -2116
	lW = 0
	goto aG
kC:
	fc = int32(uint32(gR)>>4) & 8191
	goto kD
fh:
	lZ = 0
	QA = m.G1
	if QA == 2 {
		goto kE
	}
	fe = lY
	Bv = lZ
	Bw = lZ
	Bx = lZ
kF:
	QJ = m.G1
	if QJ == 2 {
		goto kG
	}
	l5 = lZ
kH:
	QQ = m.G1
	if QQ == 0 {
		goto kI
	}
	l7 = Bv
	gT = Bw
	l8 = Bx
kJ:
	QU = m.G1
	BA = 0
	if base.B2i32(QU == BA)|base.B2i32(l5 == BA) != 0 {
		goto kK
	}
	ff = l7
kL:
	QX = m.G1
	if QX == 0 {
		goto kM
	}
	l9 = l8
kN:
	QY = m.G1
	if QY == 0 {
		goto kO
	}
kP:
	QZ = m.G1
	if base.B2i32(QZ == 0)|base.B2i32(l5 == 1) != 0 {
		goto kQ
	}
O:
	Q1 = m.G1
	if Q1 == 0 {
		goto kR
	}
kS:
	Q2 = m.G1
	if base.B2i32(Q2 == 0)|base.B2i32(l5 == 2) != 0 {
		goto kT
	}
	BC = fe
kU:
	Q5 = m.G1
	if Q5 == 0 {
		goto kV
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Rf = m.G1
	if Rf == 1 {
		A = n
		B = lY
		C = d
		D = am
		E = iK
		F = do
		G = gS
		H = fd
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 31
		goto b
	}
	mb = BD
	goto fi
kE:
	QB = m.G2
	QC = m.G2
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(QB))) = QD - 16
	QE = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(QE)))
	QF = *(*int32)(unsafe.Add(a, uint32(l4)))
	QG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	QH = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	QI = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fe = QF
	Bv = QI
	Bw = QG
	Bx = QH
	goto kF
P:
	Q6 = m.G2
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)))
	*(*int32)(unsafe.Add(a, uint32(Q7))) = qu
	Q8 = m.G2
	Q9 = m.G2
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)))
	*(*int32)(unsafe.Add(a, uint32(Q8))) = Ra + 4
	Rb = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(Rb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = fe
	*(*int32)(unsafe.Add(a, uint32(ma)+4)) = qs
	*(*int32)(unsafe.Add(a, uint32(ma)+8)) = gT
	*(*int32)(unsafe.Add(a, uint32(ma)+12)) = qt
	Rc = m.G2
	Rd = m.G2
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	*(*int32)(unsafe.Add(a, uint32(Rc))) = Re + 16
	BD = 0
	goto aH
kG:
	QK = m.G2
	QL = m.G2
	QM = *(*int32)(unsafe.Add(a, uint32(QL)))
	*(*int32)(unsafe.Add(a, uint32(QK))) = QM - 4
	QN = m.G2
	QO = *(*int32)(unsafe.Add(a, uint32(QN)))
	QP = *(*int32)(unsafe.Add(a, uint32(QO)))
	l5 = QP
	goto kH
kI:
	By = *(*int32)(unsafe.Add(a, uint32(fe)))
	if By&32768 == 0 {
		goto kW
	}
	QR = *(*int32)(unsafe.Add(a, uint32(fe+28)))
	l6 = QR
kX:
	QS = *(*int32)(unsafe.Add(a, _consts[46]))
	QT = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	if 4 < uint32(l6) {
		goto aI
	}
	if uint32(l6) <= 2 {
		goto aI
	}
	Bz = l6<<3 + 20
kY:
	l7 = Bz
	gT = QT
	l8 = QS
	goto kJ
kW:
	l6 = int32(uint32(By)>>16) & 15
	goto kX
aI:
	Bz = 40
	goto kY
kK:
	m.StepsLeft = b - 1
	QV = Fn4357(m, l8, 8, l7)
	a = m.M
	b = m.StepsLeft
	QW = m.G1
	if QW == 1 {
		qs = l7
		qt = l8
		qu = 0
		goto P
	}
	ff = QV
	goto kL
kM:
	*(*int32)(unsafe.Add(a, uint32(ff+12))) = gT
	l9 = base.B2i32(gT == 0)
	goto kN
kO:
	if l9 != 0 {
		goto O
	}
	if gT&3 != 0 {
		goto O
	}
	goto kP
kQ:
	m.StepsLeft = b - 1
	Fn4361(m, ff, gT)
	a = m.M
	b = m.StepsLeft
	BB = 1
	Q0 = m.G1
	if Q0 == BB {
		qs = ff
		qt = l9
		qu = BB
		goto P
	}
	goto O
kR:
	*(*int32)(unsafe.Add(a, uint32(ff+16))) = 0
	goto kS
kT:
	m.StepsLeft = b - 1
	Q3 = Fn4638(m, ff, fe)
	a = m.M
	b = m.StepsLeft
	Q4 = m.G1
	if Q4 == 1 {
		qs = ff
		qt = l9
		qu = 2
		goto P
	}
	BC = Q3
	goto kU
kV:
	BD = BC
	goto aH
fj:
	qv = 0
	Rh = m.G1
	if Rh == 2 {
		goto kZ
	}
	cG = mb
k0:
	Ro = m.G1
	if Ro == 2 {
		goto k1
	}
	BE = qv
k2:
	Rv = m.G1
	if Rv == 0 {
		goto k3
	}
k4:
	RB = m.G1
	BN = 0
	if base.B2i32(RB == BN)|base.B2i32(BE == BN) != 0 {
		goto k5
	}
	BO = cG
k6:
	RE = m.G1
	if RE == 0 {
		goto k7
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	RP = m.G1
	if RP == 1 {
		A = n
		B = mb
		C = d
		D = am
		E = iK
		F = do
		G = gS
		H = fd
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 32
		goto b
	}
	mh = BQ
	goto fk
kZ:
	Ri = m.G2
	Rj = m.G2
	Rk = *(*int32)(unsafe.Add(a, uint32(Rj)))
	*(*int32)(unsafe.Add(a, uint32(Ri))) = Rk - 4
	Rl = m.G2
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)))
	cG = Rn
	goto k0
k8:
	RF = m.G2
	RG = *(*int32)(unsafe.Add(a, uint32(RF)))
	*(*int32)(unsafe.Add(a, uint32(RG))) = 0
	RH = m.G2
	RI = m.G2
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)))
	BP = 4
	*(*int32)(unsafe.Add(a, uint32(RH))) = RJ + BP
	RK = m.G2
	RL = *(*int32)(unsafe.Add(a, uint32(RK)))
	*(*int32)(unsafe.Add(a, uint32(RL))) = cG
	RM = m.G2
	RN = m.G2
	RO = *(*int32)(unsafe.Add(a, uint32(RN)))
	*(*int32)(unsafe.Add(a, uint32(RM))) = RO + BP
	BQ = 0
	goto aJ
k1:
	Rp = m.G2
	Rq = m.G2
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)))
	*(*int32)(unsafe.Add(a, uint32(Rp))) = Rr - 4
	Rs = m.G2
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)))
	BE = Ru
	goto k2
k3:
	if cG == 0 {
		goto B
	}
	if cG&3 != 0 {
		goto B
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cG)))
	if qw&-33519616 != 0 {
		goto B
	}
	BF = 15
	iL = int32(uint32(qw)>>20) & BF
	BG = int32(uint32(qw)>>16) & BF
	if iL == BG {
		goto B
	}
	if iL == 0 {
		goto Q
	}
	BH = cG + 20
	BI = cG + 16
	gU = qv
	mc = qv
	md = 1
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = mc + 1
	BJ = mc + BI
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(BJ))))
	if Rw != 0 {
		BM = gU
		goto aK
	}
	if uint32(me) < uint32(gU) {
		goto la
	}
	qx = me
lb:
	if uint32(iL) <= uint32(qx) {
		goto Q
	}
	if uint32(md) < uint32(gU) {
		goto lc
	}
	BK = md
ld:
	mf = BH + BK<<3
	mg = qx
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = mg + BI
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(qy))))
	if Rx != 0 {
		goto lf
	}
	BL = mg + 1
	if uint32(BL) < uint32(iL) {
		mf = mf + 8
		mg = BL
		goto le
	}
Q:
	RA = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = RA&-15728641 | BG<<20
B:
	goto k4
aK:
	if iL != me {
		gU = BM
		mc = me
		md = md + 1
		goto k9
	}
	goto Q
la:
	qx = gU
	goto lb
lc:
	BK = gU
	goto ld
lf:
	Uk = *(*int64)(unsafe.Add(a, uint32(mf)))
	*(*int64)(unsafe.Add(a, uint32(BH+mc<<3))) = Uk
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(qy))))
	*(*uint8)(unsafe.Add(a, uint32(BJ))) = uint8(Ry)
	*(*int32)(unsafe.Add(a, uint32(mf))) = 10
	Rz = 0
	*(*uint8)(unsafe.Add(a, uint32(qy))) = uint8(Rz)
	BM = mg + 1
	goto aK
k5:
	m.StepsLeft = b - 1
	RC = Fn5968(m, cG)
	a = m.M
	b = m.StepsLeft
	RD = m.G1
	if RD == 1 {
		goto k8
	}
	BO = RC
	goto k6
k7:
	BQ = BO
	goto aJ
fl:
	RR = m.G1
	if RR == 2 {
		goto lg
	}
	mi = mh
lh:
	RY = m.G1
	RZ = m.G1
	if RZ == 2 {
		goto li
	}
	BR = 0
lj:
	if base.B2i32(RY == 0)|base.B2i32(BR == 0) != 0 {
		goto lk
	}
ll:
	R7 = m.G1
	if R7 == 0 {
		goto lm
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Si = m.G1
	if Si == 1 {
		A = n
		B = mh
		C = d
		D = am
		E = iK
		F = do
		G = gS
		H = fd
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 33
		goto b
	}
	fg = BT
	goto fm
lg:
	RS = m.G2
	RT = m.G2
	RU = *(*int32)(unsafe.Add(a, uint32(RT)))
	*(*int32)(unsafe.Add(a, uint32(RS))) = RU - 4
	RV = m.G2
	RW = *(*int32)(unsafe.Add(a, uint32(RV)))
	RX = *(*int32)(unsafe.Add(a, uint32(RW)))
	mi = RX
	goto lh
ln:
	R8 = m.G2
	R9 = *(*int32)(unsafe.Add(a, uint32(R8)))
	*(*int32)(unsafe.Add(a, uint32(R9))) = 0
	Sa = m.G2
	Sb = m.G2
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb)))
	BS = 4
	*(*int32)(unsafe.Add(a, uint32(Sa))) = Sc + BS
	Sd = m.G2
	Se = *(*int32)(unsafe.Add(a, uint32(Sd)))
	*(*int32)(unsafe.Add(a, uint32(Se))) = mi
	Sf = m.G2
	Sg = m.G2
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)))
	*(*int32)(unsafe.Add(a, uint32(Sf))) = Sh + BS
	BT = 0
	goto aL
li:
	R0 = m.G2
	R1 = m.G2
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)))
	*(*int32)(unsafe.Add(a, uint32(R0))) = R2 - 4
	R3 = m.G2
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)))
	R5 = *(*int32)(unsafe.Add(a, uint32(R4)))
	BR = R5
	goto lj
lk:
	m.StepsLeft = b - 1
	Fn6521(m, mi)
	a = m.M
	b = m.StepsLeft
	R6 = m.G1
	if R6 == 1 {
		goto ln
	}
	goto ll
lm:
	BT = mi
	goto aL
fn:
	*(*int32)(unsafe.Add(a, uint32(fd))) = fg
	mj = base.B2i32(fg == 0)
	goto fo
fp:
	if mj != 0 {
		qB = mj
		goto X
	}
	qz = fg & 3
	if qz != 0 {
		qB = qz
		goto X
	}
	qA = qz
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn4361(m, n, fg)
	a = m.M
	b = m.StepsLeft
	Sm = m.G1
	if Sm == 1 {
		A = n
		B = qA
		C = d
		D = am
		E = fg
		F = do
		G = gS
		H = fd
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 34
		goto b
	}
	goto fs
ft:
	if dq != 0 {
		goto lo
	}
	So = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	Sp = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	Sq = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	BU = So
	BV = Sp
	BW = Sq
lp:
	mk = dp & -2049
	ml = BW
	iM = BU
	iN = BV
	goto fu
lo:
	BU = 0
	BV = int32(uint32(bW)>>1) & 7
	BW = int32(uint32(bW) >> 17)
	goto lp
fv:
	Ss = m.G1
	if Ss == 2 {
		goto lq
	}
	gV = ml
	mn = iM
	iO = mk
	iP = iN
lr:
	SB = m.G1
	if SB == 2 {
		goto ls
	}
	BX = 0
lt:
	SI = m.G1
	if SI == 0 {
		goto lu
	}
lv:
	SJ = m.G1
	BZ = 0
	if base.B2i32(SJ == BZ)|base.B2i32(BX == BZ) != 0 {
		goto lw
	}
	Cd = gV
lx:
	Ty = m.G1
	if Ty == 0 {
		qP = Cd
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	TI = m.G1
	if TI == 1 {
		A = n
		B = mk
		C = d
		D = am
		E = ml
		F = do
		G = iM
		H = iN
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 35
		goto b
	}
	fi = qP
	goto fw
lq:
	St = m.G2
	Su = m.G2
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)))
	*(*int32)(unsafe.Add(a, uint32(St))) = Sv - 16
	Sw = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(Sw)))
	Sx = *(*int32)(unsafe.Add(a, uint32(mm)))
	Sy = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	Sz = *(*int32)(unsafe.Add(a, uint32(mm)+8))
	SA = *(*int32)(unsafe.Add(a, uint32(mm)+12))
	gV = Sx
	mn = SA
	iO = Sy
	iP = Sz
	goto lr
ly:
	Tz = m.G2
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)))
	*(*int32)(unsafe.Add(a, uint32(TA))) = 0
	TB = m.G2
	TC = m.G2
	TD = *(*int32)(unsafe.Add(a, uint32(TC)))
	*(*int32)(unsafe.Add(a, uint32(TB))) = TD + 4
	TE = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(TE)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = gV
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(mv)+8)) = iP
	*(*int32)(unsafe.Add(a, uint32(mv)+12)) = mn
	TF = m.G2
	TG = m.G2
	TH = *(*int32)(unsafe.Add(a, uint32(TG)))
	*(*int32)(unsafe.Add(a, uint32(TF))) = TH + 16
	qP = 0
	goto R
ls:
	SC = m.G2
	SD = m.G2
	SE = *(*int32)(unsafe.Add(a, uint32(SD)))
	*(*int32)(unsafe.Add(a, uint32(SC))) = SE - 4
	SF = m.G2
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	SH = *(*int32)(unsafe.Add(a, uint32(SG)))
	BX = SH
	goto lt
lu:
	if 32767 < uint32(gV) {
		goto S
	}
	if 8191 < uint32(iO) {
		goto S
	}
	if 7 < uint32(iP) {
		goto S
	}
	if mn == 0 {
		BY = 1
		qP = gV<<17 | iO<<4 | iP<<(uint(BY)%32) | BY
		goto R
	}
S:
	goto lv
lw:
	qC = 0
	SK = m.G1
	if SK == 2 {
		goto lz
	}
	mo = gV
	mp = iO
	mq = iP
	gX = mn
	B0 = qC
	B1 = qC
lA:
	SV = m.G1
	if SV == 2 {
		goto lB
	}
	mr = qC
lC:
	S2 = m.G1
	if S2 == 0 {
		goto lD
	}
	ej = B0
	qE = B1
lE:
	S6 = m.G1
	B3 = 0
	if base.B2i32(S6 == B3)|base.B2i32(mr == B3) != 0 {
		goto lF
	}
	fh = gX
lG:
	S9 = m.G1
	if S9 == 0 {
		goto lH
	}
	ms = mo
	qF = mp
	qG = mq
lI:
	Tb = m.G1
	if Tb == 0 {
		goto lJ
	}
	mt = ms
lK:
	Tc = m.G1
	if base.B2i32(Tc == 0)|base.B2i32(mr == 1) != 0 {
		goto lL
	}
lM:
	B8 = mt
lN:
	Te = m.G1
	if Te != 0 {
		goto lO
	}
	qH = qE + 628
lP:
	B9 = B8
	qI = qG
lQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Tf = m.G1
	if Tf != 0 {
		goto lR
	}
	qJ = ej + 12
lS:
	Tg = m.G1
	if base.B2i32(Tg == 0)|base.B2i32(mr == 2) != 0 {
		goto lT
	}
lU:
	Tj = m.G1
	if Tj == 0 {
		goto lV
	}
	Ca = qI
lW:
	Tl = m.G1
	if Tl == 0 {
		goto lX
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Tx = m.G1
	if Tx == 1 {
		goto ly
	}
	Cd = Cc
	goto lx
lz:
	SL = m.G2
	SM = m.G2
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	*(*int32)(unsafe.Add(a, uint32(SL))) = SN - 24
	SO = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(SO)))
	SP = *(*int32)(unsafe.Add(a, uint32(gW)))
	SQ = *(*int32)(unsafe.Add(a, uint32(gW)+8))
	SR = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	SS = *(*int32)(unsafe.Add(a, uint32(gW)+16))
	ST = *(*int32)(unsafe.Add(a, uint32(gW)+20))
	SU = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	mo = SP
	mp = SU
	mq = SQ
	gX = SR
	B0 = SS
	B1 = ST
	goto lA
T:
	To = m.G2
	Tp = *(*int32)(unsafe.Add(a, uint32(To)))
	*(*int32)(unsafe.Add(a, uint32(Tp))) = qO
	Tq = m.G2
	Tr = m.G2
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)))
	*(*int32)(unsafe.Add(a, uint32(Tq))) = Ts + 4
	Tt = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(Tt)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = qK
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = qL
	*(*int32)(unsafe.Add(a, uint32(gY)+8)) = qM
	*(*int32)(unsafe.Add(a, uint32(gY)+12)) = qN
	*(*int32)(unsafe.Add(a, uint32(gY)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(gY)+20)) = qE
	Tu = m.G2
	Tv = m.G2
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)))
	*(*int32)(unsafe.Add(a, uint32(Tu))) = Tw + 24
	Cc = 0
	goto aM
lB:
	SW = m.G2
	SX = m.G2
	SY = *(*int32)(unsafe.Add(a, uint32(SX)))
	*(*int32)(unsafe.Add(a, uint32(SW))) = SY - 4
	SZ = m.G2
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)))
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)))
	mr = S1
	goto lC
lD:
	S3 = m.G0
	qD = S3 - 16
	m.G0 = qD
	S4 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(qD)+12)) = 0
	if gX != 0 {
		goto lY
	}
lZ:
	ej = qD
	qE = S4
	goto lE
lY:
	B2 = gX + 4
	S5 = *(*int32)(unsafe.Add(a, uint32(B2)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = S5 + 1
	goto lZ
lF:
	B4 = 1
	m.StepsLeft = b - 1
	S7 = Fn4841(m, 10, gX, 20, B4)
	a = m.M
	b = m.StepsLeft
	S8 = m.G1
	if S8 == B4 {
		qK = mo
		qL = mp
		qM = mq
		qN = gX
		qO = 0
		goto T
	}
	fh = S7
	goto lG
lH:
	*(*int32)(unsafe.Add(a, uint32(fh+16))) = mq
	B5 = fh + 12
	*(*int32)(unsafe.Add(a, uint32(B5))) = mp
	B6 = fh + 8
	*(*int32)(unsafe.Add(a, uint32(B6))) = mo
	Ta = *(*int32)(unsafe.Add(a, _consts[50]))
	ms = Ta
	qF = B6
	qG = B5
	goto lI
lJ:
	if ms != 0 {
		B8 = ms
		goto lN
	}
	mt = ej + 8
	goto lK
lL:
	m.StepsLeft = b - 1
	Fn8975(m, mt)
	a = m.M
	b = m.StepsLeft
	B7 = 1
	Td = m.G1
	if Td == B7 {
		qK = mt
		qL = qF
		qM = qG
		qN = fh
		qO = B7
		goto T
	}
	goto lM
lO:
	qH = qF
	goto lP
lR:
	qJ = B9
	goto lS
lT:
	m.StepsLeft = b - 1
	Th = Fn7367(m, qH, fh, 4621, qJ)
	a = m.M
	b = m.StepsLeft
	Ti = m.G1
	if Ti == 1 {
		qK = qJ
		qL = qH
		qM = qI
		qN = fh
		qO = 2
		goto T
	}
	goto lU
lV:
	mu = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	Tk = base.B2i32(mu == 0)
	if mu == 0 {
		B9 = Tk
		qI = mu
		goto lQ
	}
	Ca = mu
	goto lW
lX:
	Tm = *(*int32)(unsafe.Add(a, _consts[50]))
	if Tm == 0 {
		goto l0
	}
	Cb = Ca
l1:
	m.G0 = ej + 16
	Cc = Cb
	goto aM
l0:
	m.StepsLeft = b - 1
	Fn8978(m, ej+8)
	a = m.M
	b = m.StepsLeft
	Tn = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	Cb = Tn
	goto l1
fx:
	mw = mk
	goto fy
fz:
	if mw != 0 {
		qS = mw
		goto Y
	}
	qQ = fi & 3
	if qQ != 0 {
		qS = qQ
		goto Y
	}
	qR = qQ
	goto fA
fB:
	m.StepsLeft = b - 1
	Fn4361(m, n, fi)
	a = m.M
	b = m.StepsLeft
	TM = m.G1
	if TM == 1 {
		A = n
		B = qR
		C = d
		D = am
		E = fi
		F = do
		G = iM
		H = iN
		I = bW
		J = Y
		K = S
		L = dp
		N = dq
		O = aa
		P = ab
		Q = ac
		R = 36
		goto b
	}
	goto fC
fD:
	Ce = *(*int32)(unsafe.Add(a, uint32(do+24)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = fi
	Cf = Ce
	goto fE
fF:
	iQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Cg = base.B2i32(iQ == 0)
	if iQ == 0 {
		ap = Cg
		aq = q
		ar = d
		as = am
		at = iQ
		au = r
		av = s
		aw = t
		ax = u
		ay = Y
		az = S
		aA = v
		aB = Z
		aC = w
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	TP = *(*int32)(unsafe.Add(a, uint32(iQ)))
	Ch = Cg
	Ci = iQ
	Cj = TP
	goto fG
fI:
	TR = base.B2i32(gZ != 2)
	if gZ != 2 {
		ap = TR
		aq = ek
		ar = d
		as = am
		at = cH
		au = gZ
		av = el
		aw = iR
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	TS = base.B2i32(Cl != 57)
	if Cl != 57 {
		ap = TS
		aq = ek
		ar = d
		as = am
		at = cH
		au = gZ
		av = el
		aw = iR
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Cm = *(*int32)(unsafe.Add(a, uint32(bX)))
	TT = base.B2i32(Cm != 2)
	if Cm != 2 {
		ap = TT
		aq = ek
		ar = d
		as = am
		at = cH
		au = bX
		av = el
		aw = iR
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	if mx&-6 == 0 {
		goto l2
	}
	Cn = mx - 7
	switch Cn {
	case 0, 1, 4, 7, 9, 15, 21, 41:
	default:
		ap = Cn
		aq = ek
		ar = d
		as = am
		at = cH
		au = bX
		av = el
		aw = mx
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
l2:
	Co = *(*int32)(unsafe.Add(a, uint32(d)))
	TU = base.B2i32(Co != 2)
	if Co != 2 {
		ap = TU
		aq = ek
		ar = d
		as = am
		at = cH
		au = bX
		av = el
		aw = mx
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	qT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if qT&-6 == 0 {
		goto l3
	}
	Cp = qT - 7
	switch Cp {
	case 0, 1, 4, 7, 9, 15, 21, 41:
	default:
		ap = Cp
		aq = ek
		ar = d
		as = am
		at = cH
		au = bX
		av = el
		aw = qT
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
l3:
	Cq = *(*int32)(unsafe.Add(a, uint32(cH+8)))
	Cr = 4
	qU = *(*int32)(unsafe.Add(a, uint32(cH+Cr)))
	*(*int32)(unsafe.Add(a, uint32(Cq+Cr))) = qU
	if qU != 0 {
		goto l4
	}
l5:
	qV = 8
	my = bX + qV
	TV = *(*int32)(unsafe.Add(a, uint32(my)))
	qW = 4
	*(*int32)(unsafe.Add(a, uint32(TV+qW))) = d
	mz = d + qW
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(mA+qV))) = bX
	*(*int32)(unsafe.Add(a, uint32(bX+qW))) = mA
	TW = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(d+qV))) = TW
	*(*int32)(unsafe.Add(a, uint32(mz))) = bX
	*(*int32)(unsafe.Add(a, uint32(my))) = d
	Cs = 28
	qX = *(*int32)(unsafe.Add(a, uint32(bX+Cs)))
	Ct = *(*int32)(unsafe.Add(a, uint32(d+Cs)))
	TX = base.B2i32(qX != Ct)
	if qX != Ct {
		ap = TX
		aq = qX
		ar = d
		as = am
		at = my
		au = bX
		av = mA
		aw = mz
		ax = dr
		ay = Y
		az = S
		aA = ds
		aB = Z
		aC = dt
		an = aa
		aD = ab
		aE = ac
		goto d
	}
	Cu = 36
	Cv = bX + Cu
	mB = d + Cu
	TY = int32(*(*uint16)(unsafe.Add(a, uint32(mB))))
	Cw = 1025
	Cx = TY & Cw
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(Cv))))
	Cy = 64510
	TZ = Cx | qY&Cy
	*(*uint16)(unsafe.Add(a, uint32(Cv))) = uint16(TZ)
	T0 = int32(*(*uint16)(unsafe.Add(a, uint32(mB))))
	Cz = T0 & Cy
	CA = Cz | qY&Cw
	*(*uint16)(unsafe.Add(a, uint32(mB))) = uint16(CA)
	CB = CA
	CC = Cz
	CD = Cx
	CE = mB
	CF = qY
	CG = mA
	CH = mz
	goto fJ
l4:
	*(*int32)(unsafe.Add(a, uint32(qU+8))) = Cq
	goto l5
fK:
	m.G0 = an + 96
	m.StepsLeft = b
	return
fL:
	if ep != 0 {
		q0 = fl
		q1 = fm
		q2 = cX
		q3 = eo
		goto Z
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(cX+32)))
	T4 = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	mC = T4
	mD = T3
	goto fM
fN:
	CI = 0
	m.StepsLeft = b - 1
	T6 = Fn5305(m, em, mC, mD, 14, CI, CI)
	a = m.M
	b = m.StepsLeft
	T7 = m.G1
	if T7 == 1 {
		A = em
		B = fj
		C = du
		D = fk
		E = mC
		F = mD
		G = cX
		H = en
		I = eo
		J = fn
		K = fo
		L = fp
		N = ep
		O = fr
		P = fs
		Q = ft
		R = 37
		goto b
	}
	fu = T6
	goto fO
fP:
	CJ = 4
	CK = fu + CJ
	CL = du + CJ
	qZ = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = qZ
	*(*int32)(unsafe.Add(a, uint32(CL))) = fu
	*(*int32)(unsafe.Add(a, uint32(fu+8))) = du
	mE = *(*int32)(unsafe.Add(a, uint32(CK)))
	CM = base.B2i32(mE == 0)
	if mE == 0 {
		q0 = fu
		q1 = mE
		q2 = CM
		q3 = qZ
		goto Z
	}
	CN = mE + 8
	*(*int32)(unsafe.Add(a, uint32(CN))) = fu
	CO = CN
	CP = CM
	CQ = qZ
	goto fQ
fR:
	*(*int32)(unsafe.Add(a, uint32(en))) = 23
	i = em
	z = fj
	c = du
	o = fk
	g1 = q0
	g2 = q1
	g3 = q2
	g = en
	eq = q3
	a5 = fn
	bo = fo
	j = fp
	p = fq
	dv = ep
	f = fr
	a0 = fs
	l = ft
	goto u
}
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, Gi, Gj, Gk, Gl, Gm, al, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv int32
	var Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL int32
	var GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, s4, s5, s6, s7 int32
	var s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn int32
	var to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD int32
	var tE, GY, GZ, G3, G4, G5, G6, G7, tF, G8, G9, c1, nn, tG, tH, tI int32
	var tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY int32
	var tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue int32
	var uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut, uu int32
	var uv, uw, ux, Ha, uy, d, aV, h, k, j, aW, a9, a0, c, a1, a2 int32
	var a3, a4, am, aL, aX, aD, a5, aS, aT, at, aM, l, aE, az, ad, aQ int32
	var aF, ae, aG, au, ag, ah, ai, an, ao, aj, ak, Hb, uz, jc, no, bA int32
	var g, Hc, uA, eo, np, uB, nq, Hd, uC, jd, je, He, Hf, jf, nr, Hg int32
	var uD, ns, Hh, nt, nu, uE, uF, dg, fv, jg, c2, Hi, Hj, nv, nw, Hk int32
	var uG, Hl, Hm, uH, jh, Hn, uI, uJ, nx, ny, Ho, uK, uL, Hp, ha, hb int32
	var dB, ji, fw, nz, uM, uN, uO, hc, uP, nA, nB, nC, nD, Hq, uQ, uR int32
	var uS, c3, c4, dh, dC, Hr, fx, Hs, uT, uU, Ht, uV, nE, uW, uX, uY int32
	var uZ, Hu, nF, nG, nH, hd, u0, u1, jj, Hv, fy, fz, jk, jl, Hw, nI int32
	var Hx, nJ, jm, Hy, Hz, u2, nK, u3, nL, nM, HA, u4, HB, u5, nN, nO int32
	var nP, HC, u6, u7, u8, u9, va, vb, vc, vd, ve, di, jn, vf, vg, bK int32
	var fA, fB, fC, aA, bL, bW, f, ep, i, HD, vh, HE, vi, HF, he, HG int32
	var vj, HH, vk, vl, vm, vn, vo, vp, vq, nQ, vr, nR, nS, vs, vt, nT int32
	var nU, HI, nV, eq, cM, cW, cN, jo, dj, jp, HJ, vu, er, dk, nW, HK int32
	var vv, vw, vx, vy, HL, nX, HM, vz, vA, vB, nY, nZ, n0, n1, af, es int32
	var a6, ay, bM, aY, n, aB, aH, av, ap, HN, dD, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, vK, jq, hf, fD, vL, vM, vN, jr, HO, HP, vO, vP, n2 int32
	var HQ, js, n3, vQ, n4, HR, vR, vS, vT, hg, hh, vU, n5, HS, n6, jt int32
	var vV, n7, vW, n8, HT, dE, et, cw, dF, c5, dG, dH, n9, oa, HU, vX int32
	var HV, vY, HW, vZ, HX, v0, v1, fE, v2, ob, v3, ju, oc, jv, v4, HY int32
	var v5, HZ, v6, v7, od, H0, jw, jx, H1, v8, jy, H2, H3, H4, H5, H6 int32
	var oe, H7, H8, H9, fF, jz, v9, Ia, Ib, Ic, Id, Ie, If, Ig, of, Ih int32
	var Ii, wa, fG, wb, Ij, jA, og, Ik, oh, wc, oi, Il, wd, we, jB, Im int32
	var In, Io, wf, wg, oj, Ip, wh, Iq, Ir, Is, jC, It, wi, ok, Iu, Iv int32
	var Iw, Ix, wj, Iy, Iz, wk, wl, IA, IB, IC, ID, IE, IF, ol, IG, IH int32
	var II, wm, IJ, IK, wn, wo, IL, om, wp, wq, wr, ws, wt, dI, hi, IM int32
	var fH, on, a7, IN, cx, wu, wv, ww, IO, IP, IQ, wx, wy, IR, IS, IT int32
	var oo, op, IU, IV, IW, IX, fI, wz, fJ, wA, jD, IY, hj, oq, or, IZ int32
	var cO, jE, jF, eu, I0, wB, os, I1, I2, I3, I4, I5, ot, I6, I7, I8 int32
	var fK, jG, wC, I9, Ja, Jb, Jc, Jd, Je, Jf, ou, Jg, Jh, wD, fL, wE int32
	var Ji, jH, ov, Jj, ow, wF, ox, Jk, wG, wH, jI, Jl, Jm, Jn, wI, wJ int32
	var oy, Jo, wK, Jp, Jq, Jr, jJ, Js, wL, oz, Jt, Ju, Jv, Jw, wM, Jx int32
	var Jy, wN, wO, Jz, JA, JB, JC, JD, JE, oA, JF, JG, JH, JI, JJ, wP int32
	var jK, ev, wQ, wR, JK, a8, JL, cy, wS, wT, wU, JM, JN, JO, wV, wW int32
	var JP, JQ, JR, oB, oC, JS, JT, JU, JV, fM, wX, jL, jM, JW, JX, fN int32
	var jN, hk, JY, jO, JZ, J0, J1, wY, oD, wZ, J2, w0, w1, w2, w3, c6 int32
	var hl, ew, ex, ey, ez, J3, jP, J4, w4, oE, J5, J6, J7, J8, J9, oF int32
	var Ka, Kb, Kc, fO, jQ, w5, Kd, Ke, Kf, Kg, Kh, Ki, Kj, oG, Kk, Kl int32
	var w6, fP, w7, Km, jR, oH, Kn, oI, w8, oJ, Ko, w9, xa, jS, Kp, Kq int32
	var Kr, xb, xc, oK, Ks, xd, Kt, Ku, Kv, jT, Kw, xe, oL, Kx, Ky, Kz int32
	var KA, xf, KB, KC, xg, xh, KD, KE, KF, KG, KH, KI, oM, KJ, KK, KL int32
	var KM, KN, KO, xi, xj, xk, xl, fQ, oN, eA, KP, xm, oO, xn, oP, oQ int32
	var oR, xo, xp, xq, xr, hm, xs, xt, jU, oS, hn, aC, aN, cz, KQ, xu int32
	var xv, jV, bE, dl, KR, KS, jW, oT, KT, jX, xw, xx, xy, xz, oU, jY int32
	var ho, hp, KU, xA, jZ, xB, KV, KW, j0, KX, j1, KY, KZ, K0, xC, xD int32
	var K1, j2, xE, xF, xG, K2, K3, xH, hq, xI, hr, K4, xJ, j3, K5, K6 int32
	var K7, xK, K8, K9, xL, j4, fR, dJ, eB, dm, La, Lb, hs, xM, Lc, Ld int32
	var Le, xN, Lf, Lg, xO, xP, eC, Lh, j5, Li, xQ, oV, xR, xS, j6, oW int32
	var Lj, Lk, Ll, xT, xU, j7, Lm, j8, Ln, Lo, j9, oX, Lp, ka, xV, xW int32
	var xX, xY, oY, oZ, ht, fS, Lq, xZ, kb, x0, Lr, Ls, kc, Lt, kd, Lu int32
	var Lv, Lw, x1, x2, Lx, ke, x3, x4, x5, hu, x6, Ly, Lz, x7, kf, LA int32
	var LB, LC, x8, kg, hv, hw, hx, LD, x9, ya, fT, yb, fU, kh, ki, kj int32
	var LE, o0, hy, LF, dK, yc, yd, o1, LG, LH, ye, yf, yg, yh, yi, hz int32
	var o2, kk, LI, kl, LJ, LK, yj, yk, yl, eD, km, eE, kn, LL, ym, dn int32
	var o3, yn, LM, hA, o4, hB, LN, eF, yo, LO, fV, yp, yq, hC, o5, yr int32
	var LP, hD, o6, ys, yt, yu, yv, hE, o7, o8, fW, yw, o9, yx, ko, yy int32
	var yz, hF, hG, yA, LQ, LR, kp, pa, pb, pc, LS, yB, eG, yC, fX, yD int32
	var yE, hH, LT, yF, yG, kq, yH, yI, pd, yJ, LU, pe, kr, pf, LV, pg int32
	var ph, pi, yK, pj, dL, c7, yL, yM, yN, yO, yP, yQ, fY, yR, yS, yT int32
	var yU, pk, yV, yW, yX, yY, do, pl, pm, yZ, y0, y1, y2, y3, pn, y4 int32
	var y5, y6, y7, y8, y9, eH, po, za, ks, zb, LW, zc, LX, zd, ze, zf int32
	var zg, zh, zi, pp, hI, zj, fZ, kt, zk, pq, LY, zl, zm, hJ, pr, zn int32
	var zo, zp, zq, zr, zs, ku, kv, kw, zt, zu, ps, hK, cA, eI, hL, pt int32
	var zv, zw, LZ, zx, pu, zy, zz, hM, zA, kx, zB, zC, f0, zD, L0, zE int32
	var zF, zG, zH, L2, hN, hO, zI, pv, pw, zJ, px, zK, py, zL, pz, zM int32
	var ky, hP, eJ, hQ, f1, pA, zN, zO, pB, zP, zQ, zR, zS, kz, zT, zU int32
	var zV, pC, zW, pD, L6, zX, pE, hR, zY, pF, pG, zZ, kA, pH, pI, z0 int32
	var z1, z2, z3, z4, z5, kB, L9, kC, pJ, kD, kE, cX, bX, dM, bY, bN int32
	var bF, ba, cB, cC, cm, cD, cn, Ma, Mb, kF, pK, Mc, kG, z6, z7, z8 int32
	var z9, pL, kH, hS, hT, Md, Aa, kI, Ab, Me, Mf, kJ, Mg, kK, Mh, Mi int32
	var Mj, Ac, Ad, Mk, kL, Ae, Af, Ag, hU, Ah, Ml, Mm, Ai, kM, Mn, Mo int32
	var Mp, Aj, eK, kN, eL, eM, Mq, Mr, hV, Ms, Ak, Mt, Mu, Mv, Al, Am int32
	var Mw, kO, Mx, My, kP, pM, Mz, kQ, An, Ao, Ap, Aq, pN, kR, hW, hX int32
	var MA, Ar, kS, As, MB, MC, kT, MD, kU, ME, MF, MG, At, Au, MH, kV int32
	var Av, Aw, Ax, hY, Ay, MI, MJ, Az, kW, MK, ML, MM, AA, hZ, h0, h1 int32
	var h2, MN, MO, pO, AB, AC, dN, AD, AE, pP, eN, AF, MP, AG, kX, pQ int32
	var AH, AI, MQ, kY, h3, AJ, kZ, AK, AL, AM, AN, MR, h4, AO, pR, h5 int32
	var pS, AP, h6, h7, h8, MS, eO, k0, eP, eQ, MT, k1, MU, MV, MW, AQ int32
	var AR, MX, k2, AS, AT, f2, MY, k3, MZ, M0, pT, pU, M1, AU, M2, M3 int32
	var AV, pV, M4, k4, M5, pW, AW, AX, AY, AZ, h9, A0, dp, pX, pY, M6 int32
	var A1, ia, A2, A3, A4, ib, A5, pZ, p0, p1, A6, A7, ic, p2, p3, A8 int32
	var p4, p5, A9, p6, p7, p8, p9, qa, M7, k5, id, ie, ig, ih, ii, M8 int32
	var Ba, Bb, k6, M9, Na, Nb, Bc, Bd, Be, Nc, ij, ik, Nd, Bf, Bg, Bh int32
	var Bi, Bj, eR, k7, f3, f4, f5, f6, f7, f8, Ne, eS, Nf, Bk, qb, Ng int32
	var Nh, Ni, Nj, Nk, qc, Nl, Nm, Nn, f9, k8, Bl, No, Np, Nq, Nr, Ns int32
	var Nt, Nu, qd, Nv, Nw, Bm, ga, Bn, Nx, k9, qe, Ny, qf, Bo, qg, Nz int32
	var Bp, Bq, la, NA, NB, NC, Br, Bs, qh, ND, Bt, NE, NF, NG, lb, NH int32
	var Bu, qi, NI, NJ, NK, NL, Bv, NM, NN, Bw, Bx, NO, NP, NQ, NR, NS int32
	var NT, qj, NU, NV, NW, NX, NY, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, NZ, qk, ql int32
	var qm, qn, qo, By, qp, qq, qr, lc, qs, Bz, BA, qt, ld, qu, BB, BC int32
	var qv, qw, qx, qy, le, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, qM, qN, N0, bG, dO, dP, dQ, dR, qO, BD, qP, co, qQ, cE int32
	var lf, qR, dS, dT, dU, gb, qS, dV, dW, c8, dX, dY, dZ, d0, dq, d1 int32
	var d2, c9, da, d3, dr, d4, d5, d6, d7, d8, d9, N1, lg, N2, BE, N3 int32
	var BF, BG, BH, BI, ea, BJ, BK, qT, eb, db, qU, qV, N4, BL, lh, BM int32
	var qW, qX, BN, BO, qY, N5, N6, BP, BQ, BR, BS, qZ, ds, li, ff, fg int32
	var N7, N8, q0, N9, il, Oa, BT, Ob, BU, Oc, Od, BV, BW, Oe, q1, Of int32
	var Og, q2, q3, q4, Oh, BX, Oi, Oj, BY, im, dt, Ok, Ol, ec, lj, Om int32
	var BZ, lk, On, Oo, Op, B0, B1, ll, Oq, in, io, Or, B2, B3, B4, B5 int32
	var gc, q5, gd, ge, fh, gf, gg, gh, Os, gi, Ot, B6, q6, Ou, Ov, Ow int32
	var Ox, Oy, q7, Oz, OA, OB, gj, lm, B7, OC, OD, OE, OF, OG, OH, OI int32
	var q8, OJ, OK, B8, gk, B9, OL, ln, q9, OM, ra, Ca, rb, ON, Cb, Cc int32
	var lo, OO, OP, OQ, Cd, Ce, rc, OR, Cf, OS, OT, OU, lp, OV, Cg, rd int32
	var OW, OX, OY, OZ, Ch, O0, O1, Ci, Cj, O2, O3, O4, O5, O6, O7, re int32
	var O8, O9, Pa, Pb, Pc, Pd, Ck, lq, Pe, Pf, Pg, Cl, dc, gl, gm, gn int32
	var gp, ip, rf, iq, du, gq, ir, gr, gs, gt, fi, cP, gu, gv, cQ, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, Ph, lr, Pi, Pj, ls, rg, Pk, lt, Cm, Cn, Co, Cp, rh, lu int32
	var is, it, Pl, Cq, lv, Cr, Pm, Pn, lw, Po, lx, Pp, Pq, Pr, Cs, Ct int32
	var Ps, ly, Cu, Cv, Cw, iu, Cx, Pt, Pu, Cy, lz, Pv, Pw, Px, Cz, lA int32
	var lB, iv, iw, Py, Pz, CA, as, bZ, b0, b1, b2, ri, rj, rk, e, cp int32
	var rl, rm, rn, b3, fj, aK, ro, rp, rq, bO, b4, bB, b5, bP, b6, bH int32
	var b7, bQ, b8, b9, ca, cb, cc, cd, ce, bR, cf, cg, PA, CB, CC, CD int32
	var CE, CF, CG, CH, CI, CJ, CK, CL, CM, PB, CN, PC, CO, ix, CP, PD int32
	var CQ, iy, lC, CR, lD, CS, rr, rs, CT, PE, PF, rt, CU, CV, ru, PG int32
	var CW, CX, iz, PH, iA, rv, iB, CY, CZ, fk, C0, PI, PJ, PK, gP, C1 int32
	var C2, C3, rw, lE, lF, C4, PL, iC, C5, C6, C7, C8, iD, C9, rx, PM int32
	var lG, Da, Db, Dc, Dd, iE, De, ry, lH, Df, Dg, rz, rA, aO, bS, dd int32
	var ed, de, ee, ch, ci, PN, PO, lI, rB, PP, lJ, rC, lK, iF, PQ, Dh int32
	var lL, Di, PR, PS, lM, PT, lN, PU, PV, PW, Dj, Dk, PX, lO, Dl, Dm int32
	var Dn, iG, Do, PY, PZ, Dp, lP, P0, P1, P2, Dq, lQ, fl, cq, P3, P4 int32
	var iH, P5, Dr, P6, P7, P8, Ds, Dt, P9, lR, Qa, Qb, lS, rD, Qc, lT int32
	var Du, Dv, Dw, Dx, rE, lU, iI, iJ, Qd, Dy, lV, Dz, Qe, Qf, lW, Qg int32
	var lX, Qh, Qi, Qj, DA, DB, Qk, lY, DC, DD, DE, iK, DF, Ql, Qm, DG int32
	var lZ, Qn, Qo, Qp, DH, l5, gQ, cY, cZ, Qq, Qr, l6, Qs, l7, Qt, Qu int32
	var Qv, DI, DJ, Qw, DK, fm, l8, Qx, rF, Qy, l9, DL, DM, DN, DO, iL int32
	var ma, iM, Qz, DP, mb, DQ, QA, QB, mc, QC, md, QD, QE, QF, DR, DS int32
	var QG, me, DT, DU, DV, iN, DW, QH, QI, DX, mf, QJ, QK, QL, DY, rG int32
	var gR, gS, fn, QM, QN, iO, QO, DZ, QP, QQ, QR, D0, D1, QS, mg, QT int32
	var QU, mh, rH, QV, mi, D2, D3, D4, D5, rI, rJ, iP, gT, QW, D6, mj int32
	var D7, QX, QY, mk, QZ, ml, Q0, Q1, Q2, D8, D9, Q3, mm, Ea, Eb, Ec int32
	var iQ, Ed, Q4, Q5, Ee, mn, Q6, Q7, Q8, Ef, mo, iR, iS, iT, Q9, Eg int32
	var rK, rL, rM, rN, rO, mp, rP, rQ, mq, rR, rS, rT, rU, rV, rW, rX int32
	var rY, rZ, r0, r1, r2, r3, mr, r4, r5, r6, r7, r8, r9, sa, sb, sc int32
	var sd, se, ms, sf, sg, sh, Ra, Eh, Ei, Ej, Ek, El, aq, bb, bc, bd int32
	var be, fo, bI, gU, aw, gV, ef, cr, cj, bf, eg, aI, fp, cR, gW, aU int32
	var eh, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, Rb, si, mt, sj, mu, Rc, bC, aZ, ck, sk, bx, dv, Rd, Re int32
	var mv, sl, Rf, mw, sm, mx, iU, Rg, Em, my, En, Rh, Ri, mz, Rj, mA int32
	var Rk, Rl, Rm, Eo, Ep, Rn, mB, Eq, Er, Es, iV, Et, Ro, Rp, Eu, mC int32
	var Rq, Rr, Rs, Ev, mD, fq, cl, Rt, Ru, iW, Rv, Ew, Rw, Rx, Ry, Ex int32
	var Ey, Rz, mE, RA, RB, mF, sn, RC, mG, Ez, EA, EB, EC, so, mH, iX int32
	var iY, RD, ED, mI, EE, RE, RF, mJ, RG, mK, RH, RI, RJ, EF, EG, RK int32
	var mL, EH, EI, EJ, iZ, EK, RL, RM, EL, mM, RN, RO, RP, EM, mN, i0 int32
	var cS, cT, RQ, mO, RR, mP, sp, RS, mQ, EN, EO, EP, EQ, sq, sr, gX int32
	var i1, RT, ER, mR, ES, RU, RV, mS, RW, mT, RX, RY, RZ, ET, EU, R0 int32
	var mU, EV, EW, EX, i2, EY, R1, R2, EZ, mV, R3, R4, R5, E0, ss, dw int32
	var dx, dy, R6, R7, gY, R8, E1, R9, Sa, Sb, E2, E3, Sc, Sd, Se, mW int32
	var st, Sf, mX, E4, E5, E6, E7, su, sv, i3, gZ, Sg, E8, mY, E9, Sh int32
	var Si, mZ, Sj, m0, Sk, Sl, Sm, Fa, Fb, Sn, m1, Fc, Fd, Fe, i4, Ff int32
	var So, Sp, Fg, m2, Sq, Sr, Ss, Fh, St, bT, bU, Su, m3, m4, Sv, Fi int32
	var g0, g1, Sw, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, Sx, Sy, Sz, SA, SB, SC, ar int32
	var SD, SE, SF int32
	var Fj, SG, SH, Fk, Fl, Fm, Fn, aP, aJ, SI, Fo, sw, aR, SJ, Fp, Fq int64
	var Fr, sx, sy, Fs, sz, Ft, m5, Fu, g2, m6, Fv, sA, i5, ei, m7, m8 int64
	var sB, fr, fs, Fw, ej, m9, cU, g3, dz, sC, Fx, Fy, bJ, bV, Fz, FA int64
	var FB, FC, FD, SK, SL, SM, SN, na, nb, FE, FF, df, cV, cF, sD, FG int64
	var SO, SP, FH, FI, nc, i6, nd, FJ, sE, sF, ne, FK, FL, sG, sH, SQ int64
	var SR, FM, FN, SS, ST, SU, SV, SW, SX, dA, c0, cG, sI, FO, FP, FQ int64
	var FR, SY, i7, FS, i8, SZ, nf, ng, sJ, sK, sL, sM, i9, cH, FT, FU int64
	var FV, nh, cs, sN, FW, g4, ek, sO, FX, sP, FY, ni, nj, FZ, F0, cI int64
	var cJ, ft, fu, sQ, sR, el, em, g5, g6, g7, g8, F1, F2, F3, F4, sS int64
	var sT, F5, F6, en, S0, S1, S2, S3, S4, S5, S6, S7, S8, S9, Ta, Tb int64
	var Tc, Td, F7, F8, ja, jb, F9, Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, Tm int64
	var Tn, To, Tp, sU, sV, nk, g9, nl, Ga, sW, sX, nm, Gb, Gc, sY, sZ int64
	var Tq, Gd, Tr, Ge, Gf, Ts, Tt, Tu, Tv, Tw, Tx, ct, bD, cK, s0, Gg int64
	var cL, s1, Gh, cu, cv, s2, s3, by, bz, ab, ac int64
	_, _, _, _, _, _, _, _, _, _, _ = Iq, Ix, Jp, Jw, Kt, KA, LL, NE, NL, OS, OZ
	ax = 0
	Fj = 0
	Gi = m.G1
	if Gi == 2 {
		goto aN
	}
	s4 = l0
	s5 = l1
	s6 = l2
	s7 = l3
	s8 = l4
	s9 = ax
	ta = ax
	tb = ax
	tc = ax
	td = ax
	te = ax
	tf = ax
	tg = ax
	th = ax
	ti = ax
	tj = ax
	tk = ax
	tl = ax
	tm = ax
	tn = ax
	to = ax
	tp = ax
	tq = ax
	tr = ax
	ts = ax
	tt = ax
	tu = ax
	tv = ax
	tw = ax
	tx = ax
	ty = ax
	tz = ax
	tA = ax
	tB = ax
	tC = ax
	tD = ax
	tE = ax
	Fk = Fj
	Fl = Fj
aO:
	GY = m.G1
	if GY == 2 {
		goto aP
	}
	tF = ax
aQ:
	G8 = m.G1
	if G8 == 0 {
		goto aR
	}
	tI = ta
	tJ = tc
	tK = tm
	tL = tp
	tM = ts
	tN = tt
	tO = tv
	tP = ty
	tQ = tz
	tR = tA
	tS = tB
	tT = tC
	tU = tD
	tV = tE
aS:
	tW = s4
	tX = s5
	tY = s6
	tZ = s7
	t0 = s8
	t1 = s9
	t2 = tI
	t3 = tb
	t4 = tJ
	t5 = td
	t6 = te
	t7 = tf
	t8 = tg
	t9 = tF
	ua = th
	ub = ti
	uc = tj
	ud = tk
	ue = tl
	uf = tK
	ug = tn
	uh = to
	ui = tL
	uj = tq
	uk = tr
	ul = tM
	um = tN
	un = tu
	uo = tO
	up = tw
	uq = tx
	ur = tP
	us = tQ
	ut = tR
	uu = tS
	uv = tT
	uw = tU
	ux = tV
	Fm = Fk
	Fn = Fl
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ha = m.G1
	if Ha != 0 {
		goto aU
	}
	uy = 0
aV:
	d = tW
	aV = tX
	h = tY
	k = tZ
	j = t0
	aW = uy
	a9 = t2
	a0 = t3
	c = t4
	a1 = t5
	a2 = t6
	a3 = t7
	a4 = t8
	am = t9
	aL = ua
	aX = ub
	aD = uc
	a5 = ud
	aS = ue
	aT = uf
	at = ug
	aM = uh
	l = ui
	aE = uj
	az = uk
	ad = ul
	aQ = um
	aF = un
	ae = uo
	aG = up
	au = uq
	ag = ur
	ah = us
	ai = ut
	an = uu
	ao = uv
	aj = uw
	ak = ux
	aP = Fm
	aJ = Fn
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hb = m.G1
	if Hb == 0 {
		goto aW
	}
	jc = aV
	no = aW
	bA = a9
	g = aT
aX:
	Hc = m.G1
	if Hc == 0 {
		goto aY
	}
	uA = jc
aZ:
	eo = uA
	np = no
	uB = a0
	nq = a2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hd = m.G1
	if Hd == 0 {
		goto a1
	}
	jd = np
	je = uB
a2:
	He = m.G1
	if He == 0 {
		goto a3
	}
	dg = eo
	fv = jd
	jg = je
	c2 = nq
a4:
	Hi = m.G1
	if Hi == 0 {
		goto a5
	}
	nw = jg
a6:
	Hk = m.G1
	uG = 0
	if base.B2i32(Hk == uG)|base.B2i32(am == uG) != 0 {
		goto a7
	}
	uH = nw
a8:
	jh = uH
U:
	Hn = m.G1
	if Hn == 0 {
		goto a9
	}
	nK = dg
	u3 = fv
	nL = jh
	nM = c2
ba:
	HA = m.G1
	if HA == 0 {
		goto bb
	}
	u5 = nK
	nN = u3
	nO = nL
	nP = nM
bc:
	HC = m.G1
	if HC == 0 {
		goto bd
	}
	bK = u5
	fA = nN
	fB = nO
	fC = a1
	aA = nP
	bL = a3
	bW = a4
	f = aX
	ep = a5
	i = aQ
h:
	HD = m.G1
	if HD == 0 {
		goto be
	}
	af = bK
	es = fA
	a6 = fB
	ay = fC
	bM = bL
	aY = bW
	n = aL
	aB = aD
	aH = ep
	av = aS
	ap = aM
	aR = aJ
bf:
	HN = m.G1
	if HN == 0 {
		goto bg
	}
	jw = es
	jx = bA
bh:
	H1 = m.G1
	if base.B2i32(H1 == 0)|base.B2i32(am == 1) != 0 {
		goto bi
	}
bj:
	IK = m.G1
	if IK == 0 {
		c6 = jw
		hl = jx
		ew = a6
		ex = ay
		ey = aA
		ez = bM
		fs = aP
		goto m
	}
	wn = jw
	wo = jx
	sB = aP
bk:
	IL = m.G1
	if IL != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(c)+376)) = uint32(sB)
	om = c + 376
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = om
	wp = om
	wq = -1
	wr = om
bm:
	ws = wn
	wt = wp
	dI = wq
	fr = sB
	hi = wr
bn:
	IM = m.G1
	if IM == 0 {
		goto bo
	}
	cO = ws
	jE = wt
	jF = aA
	eu = bM
bp:
	I0 = m.G1
	if base.B2i32(I0 == 0)|base.B2i32(am == 2) != 0 {
		goto bq
	}
br:
	JJ = m.G1
	if JJ == 0 {
		goto bs
	}
	wP = jE
bt:
	jK = wP
	ev = hi
	wQ = dI
	wR = jF
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JK = m.G1
	if JK == 0 {
		goto bv
	}
	fN = jK
	jN = wQ
	hk = wR
bw:
	JY = m.G1
	if JY == 0 {
		goto bx
	}
	jO = jN
by:
	JZ = m.G1
	if base.B2i32(JZ == 0)|base.B2i32(am == 3) != 0 {
		goto bz
	}
	wY = hk
bA:
	oD = jO
	wZ = wY
bB:
	J2 = m.G1
	if J2 == 0 {
		goto bC
	}
	w2 = ev
	w3 = wZ
bD:
	c6 = cO
	hl = fN
	ew = w2
	ex = oD
	ey = w3
	ez = eu
	fs = fr
m:
	J3 = m.G1
	if J3 != 0 {
		goto bE
	}
	jP = n ^ 8192
bF:
	J4 = m.G1
	if base.B2i32(J4 == 0)|base.B2i32(am == 4) != 0 {
		goto bG
	}
bH:
	KN = m.G1
	if KN == 0 {
		goto bI
	}
	xj = c6
	xk = jP
	xl = ew
	fQ = ex
	oN = ey
	eA = ez
	Fw = fs
bJ:
	KP = m.G1
	if KP == 0 {
		goto bK
	}
	jU = xj
	oS = xk
	hn = xl
	aC = aE
	aN = aF
	cz = aG
	bJ = Fw
	bV = aR
bL:
	KQ = m.G1
	if KQ == 0 {
		goto bM
	}
	jV = jU
	bE = oS
	dl = oN
bN:
	KR = m.G1
	if KR == 0 {
		goto bO
	}
	oU = jV
	jY = hn
	ho = fQ
	hp = aY
bP:
	KU = m.G1
	if jY != 0 {
		goto bQ
	}
	xA = 1
bR:
	if xA != 0 {
		goto bS
	}
	hq = oU
	xI = jY
	hr = eA
bT:
	K4 = m.G1
	if K4 == 0 {
		goto bU
	}
	j3 = xI
bV:
	K5 = m.G1
	if base.B2i32(K5 == 0)|base.B2i32(am == 6) != 0 {
		goto bW
	}
	xK = hq
bX:
	K8 = m.G1
	if K8 == 0 {
		goto bY
	}
	xL = hr
bZ:
	j4 = xK
	fR = j3
	dJ = ho
	eB = xL
	dm = hp
z:
	La = m.G1
	Lb = m.G1
	if Lb != 0 {
		goto b0
	}
	hs = eB & 32
b1:
	if hs != 0 {
		goto b2
	}
	xM = 1
b3:
	if xM != 0 {
		goto b4
	}
	xP = hs
	eC = eB
b5:
	Lh = m.G1
	if Lh != 0 {
		goto b6
	}
	j5 = eC & 32
b7:
	Li = m.G1
	if Li == 0 {
		goto b8
	}
	j6 = j5
	oW = fR
b9:
	Lj = m.G1
	if base.B2i32(Lj == 0)|base.B2i32(am == 8) != 0 {
		goto ca
	}
	xT = j6
cb:
	xU = xT
	j7 = oW
cc:
	Lm = m.G1
	if Lm != 0 {
		goto cd
	}
	j8 = base.B2i32(n&73728 != 8192)
ce:
	Ln = m.G1
	if Ln == 0 {
		goto cf
	}
	oY = j8
	oZ = j7
	ht = dJ
	fS = dl
cg:
	Lq = m.G1
	if fS != 0 {
		goto ch
	}
	xZ = 1
ci:
	if xZ != 0 {
		goto cj
	}
	hu = oY
	x6 = oZ
ck:
	Ly = m.G1
	if Ly == 0 {
		goto cl
	}
	kf = x6
cm:
	LA = m.G1
	if base.B2i32(LA == 0)|base.B2i32(am == 10) != 0 {
		goto cn
	}
	x8 = hu
co:
	kg = x8
	hv = kf
	hw = ht
	hx = fS
A:
	LD = m.G1
	if LD == 0 {
		goto cp
	}
	ya = kg
	fT = bE
	yb = hv
	fU = hw
	kh = hx
	ki = eC
	kj = dm
cq:
	LE = m.G1
	if LE == 0 {
		goto cr
	}
	kC = ya
	pJ = fT
	kD = yb
	kE = fU
	cX = kh
	bX = ki
	dM = kj
	bY = n
	bN = aB
	bF = aH
	ba = av
	cB = at
	cC = ap
	cm = az
	cD = cz
	cn = au
	cI = bJ
	cJ = bV
cs:
	Ma = m.G1
	if Ma == 0 {
		goto ct
	}
	pL = kC
	kH = pJ
	hS = kD
	hT = kE
cu:
	Md = m.G1
	if kH != 0 {
		goto cv
	}
	Aa = 1
cw:
	if Aa != 0 {
		goto cx
	}
	hU = pL
	Ah = kH
cy:
	Ml = m.G1
	if Ml == 0 {
		goto cz
	}
	kM = Ah
cA:
	Mn = m.G1
	if base.B2i32(Mn == 0)|base.B2i32(am == 12) != 0 {
		goto cB
	}
	Aj = kM
cC:
	eK = hU
	kN = Aj
	eL = hS
	eM = hT
B:
	Mq = m.G1
	if Mq == 0 {
		goto cD
	}
	hV = kN
cE:
	Ms = m.G1
	if hV != 0 {
		goto cF
	}
	Ak = 1
cG:
	if Ak != 0 {
		goto cH
	}
	Am = hV
cI:
	Mw = m.G1
	if Mw != 0 {
		goto cJ
	}
	kO = base.B2i32(bY != 65536)
cK:
	Mx = m.G1
	if Mx == 0 {
		goto cL
	}
	pN = eK
	kR = kO
	hW = eL
	hX = eM
cM:
	MA = m.G1
	if kR != 0 {
		goto cN
	}
	Ar = 1
cO:
	if Ar != 0 {
		goto cP
	}
	hY = pN
	Ay = kR
cQ:
	MI = m.G1
	if MI == 0 {
		goto cR
	}
	kW = Ay
cS:
	MK = m.G1
	if base.B2i32(MK == 0)|base.B2i32(am == 15) != 0 {
		goto cT
	}
	AA = kW
cU:
	hZ = hY
	h0 = AA
	h1 = hW
	h2 = hX
C:
	MN = m.G1
	if MN == 0 {
		goto cV
	}
	AB = h0
	AC = h2
	dN = dM
cW:
	AD = hZ
	AE = AB
	pP = h1
	eN = AC
	AF = cX
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MP = m.G1
	if MP == 0 {
		goto cY
	}
	eO = AD
	k0 = AE
	eP = pP
	eQ = AF
cZ:
	MT = m.G1
	if MT == 0 {
		goto c0
	}
	k1 = k0
c1:
	MU = m.G1
	if base.B2i32(MU == 0)|base.B2i32(am == 16) != 0 {
		goto c2
	}
	AQ = k1
c3:
	AR = AQ
c4:
	MX = m.G1
	if MX == 0 {
		goto c5
	}
	AT = AR
	f2 = eN
c6:
	MY = m.G1
	if MY != 0 {
		goto c7
	}
	k3 = base.B2i32(cm == 0)
c8:
	MZ = m.G1
	if MZ == 0 {
		goto c9
	}
	pU = k3
da:
	M1 = m.G1
	if base.B2i32(M1 == 0)|base.B2i32(am == 17) != 0 {
		goto db
	}
	AV = pU
dc:
	pV = AV
V:
	M4 = m.G1
	if M4 != 0 {
		goto dd
	}
	k4 = base.B2i32(0 < bX)
de:
	M5 = m.G1
	if M5 == 0 {
		goto df
	}
	AW = k4
dg:
	AX = eO
	AY = AW
	AZ = eP
	h9 = f2
	A0 = eQ
	dp = bX
	pX = dN
	pY = bF
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M6 = m.G1
	if M6 == 0 {
		goto di
	}
	k5 = AX
	id = AY
	ie = AZ
	ig = A0
	ih = pX
	ii = pY
dj:
	M8 = m.G1
	if M8 == 0 {
		goto dk
	}
	k6 = k5
dl:
	M9 = m.G1
	if base.B2i32(M9 == 0)|base.B2i32(am == 18) != 0 {
		goto dm
	}
	Bc = id
dn:
	Bd = k6
	Be = Bc
do:
	Nc = m.G1
	if Nc == 0 {
		goto dp
	}
	Bg = Bd
	Bh = Be
	Bi = h9
	Bj = dp
dq:
	eR = Bg
	k7 = Bh
	f3 = ie
	f4 = Bi
	f5 = ig
	f6 = Bj
	f7 = ih
	f8 = ii
D:
	Ne = m.G1
	if Ne != 0 {
		goto dr
	}
	eS = eR + 9
ds:
	Nf = m.G1
	if base.B2i32(Nf == 0)|base.B2i32(am == 19) != 0 {
		goto dt
	}
du:
	NY = m.G1
	if NY == 0 {
		dc = d
		gl = af
		gm = h
		gn = k
		gp = j
		ip = eR
		rf = eS
		iq = f3
		du = c
		gq = f4
		ir = f5
		gr = f6
		gs = f7
		gt = am
		fi = bY
		cP = f
		gu = bN
		gv = f8
		cQ = ba
		gw = g
		gx = cB
		gy = cC
		gz = l
		gA = aC
		gB = cm
		gC = ad
		gD = i
		gE = aN
		gF = ae
		gG = cD
		gH = cn
		gI = ag
		gJ = ah
		gK = ai
		gL = an
		gM = ao
		gN = aj
		gO = ak
		g5 = cI
		g6 = cJ
		goto W
	}
	eT = d
	eU = af
	eV = eR
	eW = eS
	eX = f3
	eY = f4
	eZ = f5
	e0 = f6
	e1 = f7
	e2 = bY
	e3 = f
	e4 = bN
	e5 = f8
	e6 = ba
	e7 = cB
	e8 = cC
	e9 = aC
	fa = cm
	fb = i
	fc = aN
	fd = cD
	fe = cn
	ft = cI
	fu = cJ
f:
	NZ = m.G1
	if NZ == 0 {
		goto dv
	}
	qk = eT
	ql = eU
	qm = h
	qn = k
	qo = j
	By = eV
	qp = eW
	qq = eX
	qr = c
	lc = eY
	qs = eZ
	Bz = e0
	BA = e1
	qt = am
	ld = e2
	qu = e3
	BB = e4
	BC = e5
	qv = e6
	qw = g
	qx = e7
	qy = e8
	le = l
	qz = e9
	qA = fa
	qB = ad
	qC = fb
	qD = fc
	qE = ae
	qF = fd
	qG = fe
	qH = ag
	qI = ah
	qJ = ai
	qK = an
	qL = ao
	qM = aj
	qN = ak
	sQ = ft
	sR = fu
dw:
	N0 = m.G1
	if N0 == 0 {
		goto dx
	}
	bG = qk
	dO = ql
	dP = qm
	dQ = qn
	dR = qo
	qO = By
	BD = qp
	qP = qq
	co = qr
	qQ = lc
	cE = qs
	lf = Bz
	qR = BA
	dS = qt
	dT = ld
	dU = qu
	gb = BB
	qS = BC
	dV = qv
	dW = qw
	c8 = qx
	dX = qy
	dY = le
	dZ = qz
	d0 = qA
	dq = qB
	d1 = qC
	d2 = qD
	c9 = qE
	da = qF
	d3 = qG
	dr = qH
	d4 = qI
	d5 = qJ
	d6 = qK
	d7 = qL
	d8 = qM
	d9 = qN
	el = sQ
	em = sR
dy:
	N1 = m.G1
	if N1 != 0 {
		goto dz
	}
	lg = base.B2i32(lf < 0)
dA:
	N2 = m.G1
	if N2 == 0 {
		goto dB
	}
	BG = qO
	BH = lg
	BI = qQ
	ea = gb
dC:
	BJ = BG
	BK = BH
	qT = qP
	eb = BI
	db = lf
	qU = qR
	qV = qS
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N4 = m.G1
	if N4 == 0 {
		goto dE
	}
	qZ = BJ
	ds = BK
	li = qT
	ff = qU
	fg = qV
dF:
	N7 = m.G1
	if N7 == 0 {
		goto dG
	}
	il = qZ
dH:
	Oa = m.G1
	if il != 0 {
		goto dI
	}
	BT = 1
dJ:
	if BT != 0 {
		goto dK
	}
	BW = il
dL:
	Oe = m.G1
	if Oe == 0 {
		goto dM
	}
	q3 = BW
	q4 = ds
dN:
	Oh = m.G1
	if base.B2i32(Oh == 0)|base.B2i32(dS == 21) != 0 {
		goto dO
	}
	BY = q3
dP:
	im = BY
	dt = q4
n:
	Ok = m.G1
	if Ok == 0 {
		goto dQ
	}
	ec = im
	lj = li
dR:
	Om = m.G1
	if Om == 0 {
		goto dS
	}
	lk = lj
dT:
	On = m.G1
	if base.B2i32(On == 0)|base.B2i32(dS == 22) != 0 {
		goto dU
	}
	B0 = dt
dV:
	B1 = B0
	ll = lk
dW:
	Oq = m.G1
	if Oq == 0 {
		goto dX
	}
	B3 = B1
	B4 = eb
	B5 = db
dY:
	gc = ec
	q5 = B3
	gd = ll
	ge = B4
	fh = B5
	gf = ff
	gg = ea
	gh = fg
X:
	Os = m.G1
	if Os != 0 {
		goto dZ
	}
	gi = fh + 18
d0:
	Ot = m.G1
	if base.B2i32(Ot == 0)|base.B2i32(dS == 23) != 0 {
		goto d1
	}
d2:
	Pc = m.G1
	if Pc == 0 {
		goto d3
	}
	lq = gi
d4:
	Pe = m.G1
	if base.B2i32(Pe == 0)|base.B2i32(dS == 24) != 0 {
		goto d5
	}
	Cl = lq
d6:
	dc = bG
	gl = dO
	gm = dP
	gn = dQ
	gp = dR
	ip = gc
	rf = Cl
	iq = gd
	du = co
	gq = ge
	ir = cE
	gr = fh
	gs = gf
	gt = dS
	fi = dT
	cP = dU
	gu = gg
	gv = gh
	cQ = dV
	gw = dW
	gx = c8
	gy = dX
	gz = dY
	gA = dZ
	gB = d0
	gC = dq
	gD = d1
	gE = d2
	gF = c9
	gG = da
	gH = d3
	gI = dr
	gJ = d4
	gK = d5
	gL = d6
	gM = d7
	gN = d8
	gO = d9
	g5 = el
	g6 = em
W:
	Ph = m.G1
	if Ph != 0 {
		goto d7
	}
	lr = base.B2i32(fi != 8192)
d8:
	Pi = m.G1
	if Pi == 0 {
		goto d9
	}
	rh = ip
	lu = lr
	is = iq
	it = ir
ea:
	Pl = m.G1
	if lu != 0 {
		goto eb
	}
	Cq = 1
ec:
	if Cq != 0 {
		goto ed
	}
	iu = rh
	Cx = lu
ee:
	Pt = m.G1
	if Pt == 0 {
		goto ef
	}
	lz = Cx
eg:
	Pv = m.G1
	if base.B2i32(Pv == 0)|base.B2i32(gt == 26) != 0 {
		goto eh
	}
	Cz = lz
ei:
	lA = iu
	lB = Cz
	iv = is
	iw = it
E:
	Py = m.G1
	if Py == 0 {
		goto ej
	}
	as = dc
	bZ = gl
	b0 = gm
	b1 = gn
	b2 = gp
	ri = lA
	rj = lB
	rk = iv
	e = du
	cp = gq
	rl = iw
	rm = gr
	rn = gs
	b3 = gt
	fj = fi
	aK = cP
	ro = gu
	rp = gv
	rq = cQ
	bO = gw
	b4 = gx
	bB = gy
	b5 = gz
	bP = gA
	b6 = gB
	bH = gC
	b7 = gD
	bQ = gE
	b8 = gF
	b9 = gG
	ca = gH
	cb = gI
	cc = gJ
	cd = gK
	ce = gL
	bR = gM
	cf = gN
	cg = gO
	g7 = g5
	g8 = g6
Y:
	PA = m.G1
	if PA == 0 {
		goto ek
	}
	rA = ri
	aO = rj
	bS = rk
	dd = rl
	ed = rm
	de = rn
	ee = ro
	ch = rp
	ci = rq
	cu = g7
	cv = g8
el:
	PN = m.G1
	if PN == 0 {
		goto em
	}
	rC = rA
	lK = cp
	iF = fj
en:
	PQ = m.G1
	if lK != 0 {
		goto eo
	}
	Dh = 1
ep:
	if Dh != 0 {
		goto eq
	}
	iG = rC
	Do = lK
er:
	PY = m.G1
	if PY == 0 {
		goto es
	}
	lP = Do
et:
	P0 = m.G1
	if base.B2i32(P0 == 0)|base.B2i32(b3 == 28) != 0 {
		goto eu
	}
	Dq = iG
ev:
	lQ = Dq
	fl = lP
	cq = iF
F:
	P3 = m.G1
	if P3 == 0 {
		goto ew
	}
	iH = lQ
ex:
	P5 = m.G1
	if iH != 0 {
		goto ey
	}
	Dr = 1
ez:
	if Dr != 0 {
		goto eA
	}
	Dt = iH
eB:
	P9 = m.G1
	if P9 != 0 {
		goto eC
	}
	lR = base.B2i32(bS != 65536)
eD:
	Qa = m.G1
	if Qa == 0 {
		goto eE
	}
	rE = lR
	lU = fl
	iI = ed
	iJ = ee
eF:
	Qd = m.G1
	if lU != 0 {
		goto eG
	}
	Dy = 1
eH:
	if Dy != 0 {
		goto eI
	}
	iK = rE
	DF = lU
eJ:
	Ql = m.G1
	if Ql == 0 {
		goto eK
	}
	lZ = DF
eL:
	Qn = m.G1
	if base.B2i32(Qn == 0)|base.B2i32(b3 == 31) != 0 {
		goto eM
	}
	DH = iK
eN:
	l5 = DH
	gQ = lZ
	cY = iI
	cZ = iJ
G:
	Qq = m.G1
	if Qq == 0 {
		goto eO
	}
	l6 = l5
eP:
	Qs = m.G1
	if Qs == 0 {
		goto eQ
	}
	l7 = l6
eR:
	Qt = m.G1
	if base.B2i32(Qt == 0)|base.B2i32(b3 == 32) != 0 {
		goto eS
	}
	DI = l7
eT:
	DJ = DI
eU:
	Qw = m.G1
	if Qw == 0 {
		goto eV
	}
	fm = DJ
	l8 = dd
eW:
	Qx = m.G1
	if Qx == 0 {
		goto eX
	}
	iL = gQ
	ma = l8
	iM = de
eY:
	Qz = m.G1
	if ma != 0 {
		goto eZ
	}
	DP = 1
e0:
	if DP != 0 {
		goto e1
	}
	iN = fm
	DW = ma
e2:
	QH = m.G1
	if QH == 0 {
		goto e3
	}
	mf = DW
e4:
	QJ = m.G1
	if base.B2i32(QJ == 0)|base.B2i32(b3 == 34) != 0 {
		goto e5
	}
	DY = iN
e6:
	rG = DY
	gR = iL
	gS = mf
	fn = iM
Z:
	QM = m.G1
	if QM == 0 {
		goto e7
	}
	iO = rG
e8:
	QO = m.G1
	if iO != 0 {
		goto e9
	}
	DZ = 1
fa:
	if DZ != 0 {
		goto fb
	}
	D1 = iO
fc:
	QS = m.G1
	if QS != 0 {
		goto fd
	}
	mg = base.B2i32(bS != 8192)
fe:
	QT = m.G1
	if QT == 0 {
		goto ff
	}
	rI = mg
	rJ = bS
	iP = gR
	gT = gS
fg:
	QW = m.G1
	if gT != 0 {
		goto fh
	}
	D6 = 1
fi:
	if D6 != 0 {
		goto fj
	}
	iQ = rI
	Ed = rJ
fk:
	Q4 = m.G1
	if Q4 == 0 {
		goto fl
	}
	mn = Ed
fm:
	Q6 = m.G1
	if base.B2i32(Q6 == 0)|base.B2i32(b3 == 37) != 0 {
		goto fn
	}
	Ef = iQ
fo:
	mo = Ef
	iR = mn
	iS = iP
	iT = gT
H:
	Q9 = m.G1
	if Q9 == 0 {
		goto fp
	}
	rK = as
	rL = bZ
	rM = b0
	rN = b1
	rO = b2
	mp = mo
	rP = aO
	rQ = iR
	mq = e
	rR = iS
	rS = iT
	rT = cY
	rU = fn
	rV = b3
	rW = cq
	rX = aK
	rY = cZ
	rZ = ch
	r0 = ci
	r1 = bO
	r2 = b4
	r3 = bB
	mr = b5
	r4 = bP
	r5 = b6
	r6 = bH
	r7 = b7
	r8 = bQ
	r9 = b8
	sa = b9
	sb = ca
	sc = cb
	sd = cc
	se = cd
	ms = ce
	sf = bR
	sg = cf
	sh = cg
	s2 = cu
	s3 = cv
aa:
	Ra = m.G1
	if Ra == 0 {
		goto fq
	}
	Eh = mp
	Ei = rP
	Ej = rT
	Ek = rU
	El = rZ
fr:
	aq = rK
	bb = rL
	bc = rM
	bd = rN
	be = rO
	fo = Eh
	bI = Ei
	gU = rQ
	aw = mq
	gV = rR
	ef = rS
	cr = Ej
	cj = Ek
	bf = rV
	eg = rW
	aI = rX
	fp = rY
	cR = El
	gW = r0
	aU = r1
	eh = r2
	bg = r3
	bh = mr
	bi = r4
	bj = r5
	bk = r6
	bl = r7
	bm = r8
	bn = r9
	bo = sa
	bp = sb
	bq = sc
	br = sd
	bs = se
	bt = ms
	bu = sf
	bv = sg
	bw = sh
	by = s2
	bz = s3
i:
	Rb = m.G1
	if Rb == 0 {
		goto fs
	}
	bC = fo
	aZ = gU
	ck = gV
	sk = ef
	bx = fp
	dv = gW
ft:
	Rd = m.G1
	if Rd == 0 {
		goto fu
	}
	sm = sk
	mx = eg
	iU = eh
fv:
	Rg = m.G1
	if mx != 0 {
		goto fw
	}
	Em = 1
fx:
	if Em != 0 {
		goto fy
	}
	iV = sm
	Et = mx
fz:
	Ro = m.G1
	if Ro == 0 {
		goto fA
	}
	mC = Et
fB:
	Rq = m.G1
	if base.B2i32(Rq == 0)|base.B2i32(bf == 39) != 0 {
		goto fC
	}
	Ev = iV
fD:
	mD = Ev
	fq = mC
	cl = iU
I:
	Rt = m.G1
	if Rt == 0 {
		goto fE
	}
	iW = mD
fF:
	Rv = m.G1
	if iW != 0 {
		goto fG
	}
	Ew = 1
fH:
	if Ew != 0 {
		goto fI
	}
	Ey = iW
fJ:
	Rz = m.G1
	if Rz != 0 {
		goto fK
	}
	mE = base.B2i32(bx != 65536)
fL:
	RA = m.G1
	if RA == 0 {
		goto fM
	}
	so = mE
	mH = cr
	iX = fq
	iY = cR
fN:
	RD = m.G1
	if mH != 0 {
		goto fO
	}
	ED = 1
fP:
	if ED != 0 {
		goto fQ
	}
	iZ = so
	EK = mH
fR:
	RL = m.G1
	if RL == 0 {
		goto fS
	}
	mM = EK
fT:
	RN = m.G1
	if base.B2i32(RN == 0)|base.B2i32(bf == 42) != 0 {
		goto fU
	}
	EM = iZ
fV:
	mN = EM
	i0 = mM
	cS = iX
	cT = iY
J:
	RQ = m.G1
	if RQ != 0 {
		goto fW
	}
	mO = base.B2i32(cj <= ck)
fX:
	RR = m.G1
	if RR == 0 {
		goto fY
	}
	sq = mO
	sr = i0
	gX = cj
	i1 = dv
fZ:
	RT = m.G1
	if gX != 0 {
		goto f0
	}
	ER = 1
f1:
	if ER != 0 {
		goto f2
	}
	i2 = sq
	EY = sr
f3:
	R1 = m.G1
	if R1 == 0 {
		goto f4
	}
	mV = EY
f5:
	R3 = m.G1
	if base.B2i32(R3 == 0)|base.B2i32(bf == 44) != 0 {
		goto f6
	}
	E0 = i2
f7:
	ss = E0
	dw = mV
	dx = gX
	dy = i1
ab:
	R6 = m.G1
	if R6 == 0 {
		goto f8
	}
	gY = ss
f9:
	R8 = m.G1
	if gY != 0 {
		goto ga
	}
	E1 = 1
gb:
	if E1 != 0 {
		goto gc
	}
	E3 = bI
gd:
	Sc = m.G1
	if Sc == 0 {
		goto ge
	}
	su = E3
	sv = aZ
	i3 = ck
	gZ = gY
gf:
	Sg = m.G1
	if gZ != 0 {
		goto gg
	}
	E8 = 1
gh:
	if E8 != 0 {
		goto gi
	}
	i4 = su
	Ff = sv
gj:
	So = m.G1
	if So == 0 {
		goto gk
	}
	m2 = Ff
gl:
	Sq = m.G1
	if base.B2i32(Sq == 0)|base.B2i32(bf == 47) != 0 {
		goto gm
	}
	Fh = i4
gn:
	St = m.G1
	if St == 0 {
		d = aq
		aV = bb
		h = bc
		k = bd
		j = be
		aW = bC
		a9 = Fh
		a0 = m2
		c = aw
		a1 = i3
		a2 = gZ
		a3 = dw
		a4 = dx
		am = bf
		aL = cS
		aX = aI
		aD = bx
		a5 = cT
		aS = dy
		aT = aU
		at = cl
		aM = bg
		l = bh
		aE = bi
		az = bj
		ad = bk
		aQ = bl
		aF = bm
		ae = bn
		aG = bo
		au = bp
		ag = bq
		ah = br
		ai = bs
		an = bt
		ao = bu
		aj = bv
		ak = bw
		aP = by
		aJ = bz
		goto b
	}
	bT = aw
	bU = aU
c:
	Su = m.G1
	if Su == 0 {
		goto gp
	}
gq:
	m3 = bT
	m4 = bU
K:
	Sv = m.G1
	if Sv != 0 {
		goto gr
	}
	Fi = -1
gs:
	g0 = m3
	g1 = Fi
j:
	Sw = m.G1
	if Sw == 0 {
		goto gt
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Gj = m.G2
	Gk = m.G2
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)))
	*(*int32)(unsafe.Add(a, uint32(Gj))) = Gl - 164
	Gm = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(Gm)))
	Gn = *(*int32)(unsafe.Add(a, uint32(al)))
	Go = *(*int32)(unsafe.Add(a, uint32(al)+8))
	Gp = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Gq = *(*int32)(unsafe.Add(a, uint32(al)+16))
	Gr = *(*int32)(unsafe.Add(a, uint32(al)+20))
	Gs = *(*int32)(unsafe.Add(a, uint32(al)+24))
	Gt = *(*int32)(unsafe.Add(a, uint32(al)+28))
	Gu = *(*int32)(unsafe.Add(a, uint32(al)+32))
	Gv = *(*int32)(unsafe.Add(a, uint32(al)+36))
	Gw = *(*int32)(unsafe.Add(a, uint32(al)+40))
	Gx = *(*int32)(unsafe.Add(a, uint32(al)+44))
	Gy = *(*int32)(unsafe.Add(a, uint32(al)+48))
	SG = *(*int64)(unsafe.Add(a, uint32(al)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(al)+60))
	GA = *(*int32)(unsafe.Add(a, uint32(al)+64))
	SH = *(*int64)(unsafe.Add(a, uint32(al)+68))
	GB = *(*int32)(unsafe.Add(a, uint32(al)+76))
	GC = *(*int32)(unsafe.Add(a, uint32(al)+80))
	GD = *(*int32)(unsafe.Add(a, uint32(al)+84))
	GE = *(*int32)(unsafe.Add(a, uint32(al)+88))
	GF = *(*int32)(unsafe.Add(a, uint32(al)+92))
	GG = *(*int32)(unsafe.Add(a, uint32(al)+96))
	GH = *(*int32)(unsafe.Add(a, uint32(al)+100))
	GI = *(*int32)(unsafe.Add(a, uint32(al)+104))
	GJ = *(*int32)(unsafe.Add(a, uint32(al)+108))
	GK = *(*int32)(unsafe.Add(a, uint32(al)+112))
	GL = *(*int32)(unsafe.Add(a, uint32(al)+116))
	GM = *(*int32)(unsafe.Add(a, uint32(al)+120))
	GN = *(*int32)(unsafe.Add(a, uint32(al)+124))
	GO = *(*int32)(unsafe.Add(a, uint32(al)+128))
	GP = *(*int32)(unsafe.Add(a, uint32(al)+132))
	GQ = *(*int32)(unsafe.Add(a, uint32(al)+136))
	GR = *(*int32)(unsafe.Add(a, uint32(al)+140))
	GS = *(*int32)(unsafe.Add(a, uint32(al)+144))
	GT = *(*int32)(unsafe.Add(a, uint32(al)+148))
	GU = *(*int32)(unsafe.Add(a, uint32(al)+152))
	GV = *(*int32)(unsafe.Add(a, uint32(al)+156))
	GW = *(*int32)(unsafe.Add(a, uint32(al)+160))
	GX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s4 = Gn
	s5 = GX
	s6 = Go
	s7 = Gp
	s8 = Gq
	s9 = Gr
	ta = Gs
	tb = Gt
	tc = Gu
	td = Gv
	te = Gw
	tf = Gx
	tg = Gy
	th = Gz
	ti = GA
	tj = GB
	tk = GC
	tl = GD
	tm = GE
	tn = GF
	to = GG
	tp = GH
	tq = GI
	tr = GJ
	ts = GK
	tt = GL
	tu = GM
	tv = GN
	tw = GO
	tx = GP
	ty = GQ
	tz = GR
	tA = GS
	tB = GT
	tC = GU
	tD = GV
	tE = GW
	Fk = SG
	Fl = SH
	goto aO
a:
	Sx = m.G2
	Sy = *(*int32)(unsafe.Add(a, uint32(Sx)))
	*(*int32)(unsafe.Add(a, uint32(Sy))) = aa
	Sz = m.G2
	SA = m.G2
	SB = *(*int32)(unsafe.Add(a, uint32(SA)))
	*(*int32)(unsafe.Add(a, uint32(Sz))) = SB + 4
	SC = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(SC)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(ar)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(ar)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(ar)+52)) = ab
	*(*int32)(unsafe.Add(a, uint32(ar)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(ar)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(ar)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(ar)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(ar)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(ar)+96)) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(ar)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(ar)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(ar)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(ar)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(ar)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(ar)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(ar)+132)) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(ar)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(ar)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(ar)+156)) = Y
	*(*int32)(unsafe.Add(a, uint32(ar)+160)) = Z
	SD = m.G2
	SE = m.G2
	SF = *(*int32)(unsafe.Add(a, uint32(SE)))
	*(*int32)(unsafe.Add(a, uint32(SD))) = SF + 164
	m.StepsLeft = b
	return 0
aP:
	GZ = m.G2
	G3 = m.G2
	G4 = *(*int32)(unsafe.Add(a, uint32(G3)))
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G4 - 4
	G5 = m.G2
	G6 = *(*int32)(unsafe.Add(a, uint32(G5)))
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	tF = G7
	goto aQ
aR:
	G9 = m.G0
	c1 = G9 - 8128
	m.G0 = c1
	nn = c1 + 448
	tG = c1 + 447
	tH = 0
	tI = c1 + 436
	tJ = c1
	tK = tH
	tL = c1 + 408
	tM = nn
	tN = tH
	tO = nn | 9
	tP = nn | 8
	tQ = c1 + 492
	tR = c1 + 409
	tS = c1 + 407
	tT = tG
	tU = tG
	tV = c1 + 446
	goto aS
aU:
	uy = t1
	goto aV
aW:
	if aT^2147483647 < aW {
		bT = c
		bU = aT
		goto c
	}
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	jc = base.B2i32(uz == 0)
	no = uz
	bA = aV
	g = aW + aT
	goto aX
aY:
	if jc != 0 {
		u5 = jc
		nN = no
		nO = a0
		nP = a2
		goto bc
	}
	uA = bA
	goto aZ
a1:
	uC = np & 255
	jd = uC
	je = base.B2i32(uC == 0)
	goto a2
a3:
	if je == 0 {
		goto gu
	}
	nt = eo
	nu = eo
ac:
	uE = nu - bA
	uF = g ^ 2147483647
	if uF < uE {
		bT = c
		bU = g
		goto c
	}
	dg = nt
	fv = uE
	jg = base.B2i32(d == 0)
	c2 = uF
	goto a4
gu:
	Hf = base.B2i32(jd != 37)
	if jd != 37 {
		nK = eo
		u3 = Hf
		nL = je
		nM = nq
		goto ba
	}
	jf = eo
	nr = eo
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+1))))
	if Hg != 37 {
		nt = jf
		nu = nr
		goto ac
	}
	uD = nr + 1
	ns = jf + 2
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	if Hh == 37 {
		jf = ns
		nr = uD
		goto gv
	}
	nt = ns
	nu = uD
	goto ac
a5:
	if jg != 0 {
		jh = jg
		goto U
	}
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	nv = Hj & 32
	if nv != 0 {
		jh = nv
		goto U
	}
	nw = nv
	goto a6
a7:
	m.StepsLeft = b - 1
	Hl = Fn9714(m, bA, fv, d)
	a = m.M
	b = m.StepsLeft
	Hm = m.G1
	if Hm == 1 {
		o = d
		p = dg
		q = h
		r = k
		s = j
		t = fv
		u = bA
		v = nw
		w = c
		x = a1
		y = c2
		z = a3
		A = a4
		B = aL
		C = aX
		D = aD
		E = a5
		F = aS
		G = g
		H = at
		I = aM
		J = l
		K = aE
		L = az
		N = ad
		O = aQ
		P = aF
		Q = ae
		R = aG
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = aP
		ac = aJ
		aa = 0
		goto a
	}
	uH = Hl
	goto a8
a9:
	if fv != 0 {
		aV = dg
		aW = fv
		a9 = bA
		a0 = jh
		a2 = c2
		aT = g
		goto b
	}
	uI = dg + 1
	uJ = -1
	nx = int32(*(*int8)(unsafe.Add(a, uint32(dg)+1)))
	ny = nx - 48
	Ho = base.B2i32(9 < uint32(ny))
	if 9 < uint32(ny) {
		ha = uI
		hb = nx
		dB = uJ
		ji = Ho
		fw = aQ
		goto ad
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	uL = base.B2i32(uK != 36)
	if uK != 36 {
		ha = uI
		hb = nx
		dB = uJ
		ji = uL
		fw = aQ
		goto ad
	}
	Hp = int32(*(*int8)(unsafe.Add(a, uint32(dg)+3)))
	ha = dg + 3
	hb = Hp
	dB = ny
	ji = uL
	fw = 1
ad:
	nz = 0
	uM = hb - 32
	if 31 < uint32(uM) {
		goto gw
	}
	uN = int32(1) << (uint(uM) % 32)
	if uN&75913 == 0 {
		goto gx
	}
	uO = uN
	hc = ha + 1
	uP = nz
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = uO | uP
	nB = int32(*(*int8)(unsafe.Add(a, uint32(hc))))
	nC = 32
	nD = nB - nC
	Hq = base.B2i32(uint32(nC) <= uint32(nD))
	if uint32(nC) <= uint32(nD) {
		c3 = hc
		c4 = nB
		dh = nA
		dC = Hq
		goto L
	}
	uQ = 1
	uR = uQ << (uint(nD) % 32)
	uS = uR & 75913
	if uS != 0 {
		uO = uR
		hc = hc + uQ
		uP = nA
		goto gy
	}
	c3 = hc
	c4 = nB
	dh = nA
	dC = uS
L:
	if c4 == 42 {
		goto gz
	}
	u1 = 0
	jj = c4 - 48
	Hv = base.B2i32(9 < uint32(jj))
	if 9 < uint32(jj) {
		bK = c3
		fA = Hv
		fB = jj
		fC = c4
		aA = c2
		bL = dB
		bW = dh
		f = u1
		ep = dC
		i = fw
		goto h
	}
	fy = c3
	fz = jj
	jk = u1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(jk) <= 214748364 {
		goto gA
	}
	Hz = int32(*(*int8)(unsafe.Add(a, uint32(fy)+1)))
	u2 = Hz - 48
	if uint32(u2) < 10 {
		fy = fy + 1
		fz = u2
		jk = -1
		goto ae
	}
	bT = c
	bU = g
	goto c
gw:
	c3 = ha
	c4 = hb
	dh = nz
	dC = ji
	goto L
gx:
	c3 = ha
	c4 = hb
	dh = nz
	dC = ji
	goto L
gz:
	Hr = int32(*(*int8)(unsafe.Add(a, uint32(c3)+1)))
	fx = Hr - 48
	Hs = base.B2i32(9 < uint32(fx))
	if 9 < uint32(fx) {
		nE = Hs
		goto af
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	uU = base.B2i32(uT != 36)
	if uT != 36 {
		nE = uU
		goto af
	}
	if d == 0 {
		goto gB
	}
	Ht = *(*int32)(unsafe.Add(a, uint32(fx<<4+k)))
	uV = Ht
gC:
	nF = c3 + 3
	nG = uU
	nH = 1
	hd = uV
gD:
	u0 = base.B2i32(0 <= hd)
	if 0 <= hd {
		bK = nF
		fA = u0
		fB = nG
		fC = c4
		aA = c2
		bL = dB
		bW = dh
		f = hd
		ep = dC
		i = nH
		goto h
	}
	bK = nF
	fA = u0
	fB = nG
	fC = c4
	aA = c2
	bL = dB
	bW = dh | 8192
	f = 0 - hd
	ep = dC
	i = nH
	goto h
af:
	if fw != 0 {
		eT = d
		eU = c3
		eV = fx
		eW = bA
		eX = nE
		eY = c4
		eZ = c2
		e0 = dB
		e1 = dh
		e2 = aL
		e3 = aX
		e4 = aD
		e5 = dC
		e6 = aS
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = fw
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	uW = c3 + 1
	if d == 0 {
		goto gE
	}
	uY = *(*int32)(unsafe.Add(a, uint32(h)))
	uZ = uY + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = uZ
	Hu = *(*int32)(unsafe.Add(a, uint32(uY)))
	nF = uW
	nG = uZ
	nH = 0
	hd = Hu
	goto gD
gB:
	*(*int32)(unsafe.Add(a, uint32(fx<<2+j))) = 10
	uV = 0
	goto gC
gE:
	uX = 0
	bK = uW
	fA = fx
	fB = nE
	fC = c4
	aA = c2
	bL = dB
	bW = dh
	f = uX
	ep = dC
	i = uX
	goto h
gA:
	jl = jk * 10
	Hw = base.B2i32(uint32(jl^2147483647) < uint32(fz))
	if uint32(jl^2147483647) < uint32(fz) {
		goto gF
	}
	nI = fz + jl
gG:
	Hx = int32(*(*int8)(unsafe.Add(a, uint32(fy)+1)))
	nJ = fy + 1
	jm = Hx - 48
	Hy = base.B2i32(uint32(jm) < 10)
	if uint32(jm) < 10 {
		fy = nJ
		fz = jm
		jk = nI
		goto ae
	}
	if uint32(jl^2147483647) < uint32(fz) {
		bT = c
		bU = g
		goto c
	}
	bK = nJ
	fA = nJ
	fB = jm
	fC = Hw
	aA = c2
	bL = dB
	bW = dh
	f = nI
	ep = Hy
	i = fw
	goto h
gF:
	nI = -1
	goto gG
bb:
	u4 = nK + 1
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(u4))))
	eo = u4
	np = HB
	uB = nL
	nq = nM
	goto a0
bd:
	if d != 0 {
		g0 = c
		g1 = g
		goto j
	}
	if aQ == 0 {
		goto gH
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u6 == 0 {
		goto gI
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+16, u6, h)
	a = m.M
	b = m.StepsLeft
	u7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u7 == 0 {
		goto gJ
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+32, u7, h)
	a = m.M
	b = m.StepsLeft
	u8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if u8 == 0 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+48, u8, h)
	a = m.M
	b = m.StepsLeft
	u9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if u9 == 0 {
		goto gL
	}
	m.StepsLeft = b - 1
	Fn9566(m, k - -64, u9, h)
	a = m.M
	b = m.StepsLeft
	va = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if va == 0 {
		goto gM
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+80, va, h)
	a = m.M
	b = m.StepsLeft
	vb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if vb == 0 {
		goto gN
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+96, vb, h)
	a = m.M
	b = m.StepsLeft
	vc = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if vc == 0 {
		goto gO
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+112, vc, h)
	a = m.M
	b = m.StepsLeft
	vd = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if vd == 0 {
		goto gP
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+128, vd, h)
	a = m.M
	b = m.StepsLeft
	ve = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ve == 0 {
		goto gQ
	}
	m.StepsLeft = b - 1
	Fn9566(m, k+144, ve, h)
	a = m.M
	b = m.StepsLeft
	g0 = c
	g1 = 1
	goto j
gH:
	g0 = c
	g1 = 0
	goto j
d:
	jn = di << 2
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = *(*int32)(unsafe.Add(a, uint32(jn+j)))
	if vf != 0 {
		eT = vf
		eU = jn
		eV = nN
		eW = bA
		eX = nO
		eY = a1
		eZ = nP
		e0 = a3
		e1 = a4
		e2 = aL
		e3 = aX
		e4 = aD
		e5 = a5
		e6 = aS
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = aQ
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	vg = jn + 4
	if vg != 40 {
		jn = vg
		goto gR
	}
	g0 = c
	g1 = 1
	goto j
gI:
	di = 1
	goto d
gJ:
	di = 2
	goto d
gK:
	di = 3
	goto d
gL:
	di = 4
	goto d
gM:
	di = 5
	goto d
gN:
	di = 6
	goto d
gO:
	di = 7
	goto d
gP:
	di = 8
	goto d
gQ:
	di = 9
	goto d
be:
	vh = 0
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if HE != 46 {
		goto gS
	}
	vi = int32(*(*int8)(unsafe.Add(a, uint32(bK)+1)))
	if vi == 42 {
		goto gT
	}
	vq = bK + 1
	nQ = vi - 48
	if 9 < uint32(nQ) {
		goto gU
	}
	vr = vq
	nR = 0
	nS = nQ
gV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nR) <= 214748364 {
		goto gW
	}
	nT = -1
gX:
	nU = vr + 1
	HI = int32(*(*int8)(unsafe.Add(a, uint32(nU))))
	nV = HI - 48
	if uint32(nV) < 10 {
		vr = nU
		nR = nT
		nS = nV
		goto gV
	}
	eq = nU
	cM = nT
	cW = nV
	cN = 1
g:
	jo = eq
	dj = vh
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = int32(*(*int8)(unsafe.Add(a, uint32(jo))))
	HJ = base.B2i32(uint32(jp-123) < 4294967238)
	if uint32(jp-123) < 4294967238 {
		eT = d
		eU = jo
		eV = jp
		eW = bA
		eX = dj
		eY = cM
		eZ = aA
		e0 = bL
		e1 = bW
		e2 = aL
		e3 = f
		e4 = cW
		e5 = HJ
		e6 = cN
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = i
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	vu = 1
	er = jo + vu
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj*58+jp)+uint32(_consts[51]))))
	if uint32((dk-vu)&255) < 8 {
		jo = er
		dj = dk
		goto gY
	}
	nW = base.B2i32(dk == 27)
	if nW == 0 {
		goto gZ
	}
	HL = base.B2i32(0 <= bL)
	if 0 <= bL {
		eT = d
		eU = er
		eV = HL
		eW = bA
		eX = dj
		eY = cM
		eZ = aA
		e0 = bL
		e1 = bW
		e2 = aL
		e3 = f
		e4 = cW
		e5 = nW
		e6 = cN
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = i
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	nX = 0
	HM = base.B2i32(d == nX)
	if d == nX {
		aV = er
		aW = nX
		a9 = bA
		a0 = dj
		a1 = cM
		a2 = aA
		a3 = HM
		a4 = bW
		aX = f
		aD = cW
		a5 = nW
		aS = cN
		aT = g
		aQ = i
		goto b
	}
	sw = aJ
ag:
	vz = *(*int32)(unsafe.Add(a, uint32(d)))
	if vz&32 != 0 {
		m3 = c
		m4 = g
		goto K
	}
	vA = bW & -65537
	if bW&8192 != 0 {
		goto g0
	}
	vB = bW
g1:
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(er-1))))
	nZ = base.I32_extend8_s(nY)
	if nY&15 == 3 {
		goto g2
	}
	n0 = nZ
g3:
	if dj != 0 {
		goto g4
	}
	n1 = nZ
g5:
	af = er
	es = n1 - 65
	a6 = dj
	ay = cM
	bM = vz
	aY = nY
	n = vB
	aB = vA
	aH = n0
	av = cN
	ap = n1
	aR = sw
	goto bf
gS:
	eq = bK
	cM = -1
	cW = aD
	cN = 0
	goto g
gT:
	HF = int32(*(*int8)(unsafe.Add(a, uint32(bK)+2)))
	he = HF - 48
	HG = base.B2i32(9 < uint32(he))
	if 9 < uint32(he) {
		vm = HG
		goto ah
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+3)))
	HH = base.B2i32(vj != 36)
	if vj != 36 {
		vm = HH
		goto ah
	}
	if d == 0 {
		goto g6
	}
	vk = 4
	vl = *(*int32)(unsafe.Add(a, uint32(he<<(uint(vk)%32)+k)))
	eq = bK + vk
	cM = vl
	cW = aD
	cN = base.B2i32(0 <= vl)
	goto g
ah:
	if i != 0 {
		eT = d
		eU = bK
		eV = vh
		eW = bA
		eX = he
		eY = vm
		eZ = aA
		e0 = bL
		e1 = bW
		e2 = aL
		e3 = f
		e4 = aD
		e5 = ep
		e6 = aS
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = i
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	vn = bK + 2
	if d == 0 {
		goto g7
	}
	vo = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = vo + 4
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	eq = vn
	cM = vp
	cW = aD
	cN = base.B2i32(0 <= vp)
	goto g
g6:
	*(*int32)(unsafe.Add(a, uint32(he<<2+j))) = 10
	eq = bK + 4
	cM = 0
	cW = aD
	cN = 1
	goto g
g7:
	eq = vn
	cM = 0
	cW = aD
	cN = 1
	goto g
gU:
	eq = vq
	cM = 0
	cW = nQ
	cN = 1
	goto g
gW:
	vs = nR * 10
	if uint32(vs^2147483647) < uint32(nS) {
		goto g8
	}
	vt = nS + vs
g9:
	nT = vt
	goto gX
g8:
	vt = -1
	goto g9
gZ:
	HK = base.B2i32(dk == 0)
	if dk == 0 {
		eT = d
		eU = er
		eV = dk
		eW = bA
		eX = dj
		eY = cM
		eZ = aA
		e0 = bL
		e1 = bW
		e2 = aL
		e3 = f
		e4 = cW
		e5 = HK
		e6 = cN
		e7 = at
		e8 = aM
		e9 = aE
		fa = az
		fb = i
		fc = aF
		fd = aG
		fe = au
		ft = aP
		fu = aJ
		goto f
	}
	vv = 0
	vw = base.B2i32(bL < vv)
	if vw == vv {
		goto ha
	}
	if d == 0 {
		goto hb
	}
	m.StepsLeft = b - 1
	Fn9566(m, c+416, dk, h)
	a = m.M
	b = m.StepsLeft
	sw = aJ
	goto ag
ha:
	if d != 0 {
		vy = bL<<4 + k
		SI = *(*int64)(unsafe.Add(a, uint32(vy)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+424)) = SI
		Fo = *(*int64)(unsafe.Add(a, uint32(vy)))
		*(*int64)(unsafe.Add(a, uint32(c)+416)) = Fo
		sw = Fo
		goto ag
	}
	vx = bL<<2 + j
	*(*int32)(unsafe.Add(a, uint32(vx))) = dk
	tW = d
	tX = er
	tY = h
	tZ = k
	t0 = j
	t1 = dk
	t2 = vx
	t3 = dj
	t4 = c
	t5 = cM
	t6 = aA
	t7 = bL
	t8 = bW
	t9 = am
	ua = aL
	ub = f
	uc = cW
	ud = vw
	ue = cN
	uf = g
	ug = at
	uh = aM
	ui = l
	uj = aE
	uk = az
	ul = ad
	um = i
	un = aF
	uo = ae
	up = aG
	uq = au
	ur = ag
	us = ah
	ut = ai
	uu = an
	uv = ao
	uw = aj
	ux = ak
	Fm = aP
	Fn = aJ
	goto aT
hb:
	g0 = c
	g1 = 0
	goto j
g0:
	vB = vA
	goto g1
g2:
	n0 = nZ & -45
	goto g3
g4:
	n1 = n0
	goto g5
bg:
	switch es {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		xj = es
		xk = bA
		xl = a6
		fQ = ay
		oN = aA
		eA = bM
		Fw = aP
		goto bJ
	default:
		qk = d
		ql = af
		qm = h
		qn = k
		qo = j
		By = es
		qp = bA
		qq = a6
		qr = c
		lc = ay
		qs = aA
		Bz = bM
		BA = aY
		qt = am
		ld = n
		qu = f
		BB = aB
		BC = aH
		qv = av
		qw = g
		qx = at
		qy = ap
		le = l
		qz = aE
		qA = az
		qB = ad
		qC = i
		qD = aF
		qE = ae
		qF = aG
		qG = au
		qH = ag
		qI = ah
		qJ = ai
		qK = an
		qL = ao
		qM = aj
		qN = ak
		sQ = aP
		sR = aR
		goto dw
	case 2:
		goto hc
	case 18:
	case 23, 55:
		jq = ay
		hf = n
		fD = ap
		goto ai
	case 34:
		goto hd
	case 35, 40:
		goto he
	case 44:
		goto hf
	case 45:
		goto hg
	case 46:
		goto hh
	case 47:
		goto hi
	case 50:
		goto hj
	case 52:
		goto hk
	}
	v7 = 0
	od = base.B2i32(ay == v7)
	if od == v7 {
		goto hl
	}
	jw = 0
	jx = od
	goto bh
hc:
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	v6 = base.B2i32(m8 != 0)
	if m8 != 0 {
		wn = es
		wo = v6
		sB = m8
		goto bk
	}
	rK = d
	rL = af
	rM = h
	rN = k
	rO = j
	mp = 0
	rP = v6
	rQ = a6
	mq = c
	rR = ay
	rS = aA
	rT = bM
	rU = aY
	rV = am
	rW = n
	rX = f
	rY = aB
	rZ = aH
	r0 = av
	r1 = g
	r2 = at
	r3 = ap
	mr = l
	r4 = aE
	r5 = az
	r6 = ad
	r7 = i
	r8 = aF
	r9 = ae
	sa = aG
	sb = au
	sc = ag
	sd = ah
	se = ai
	ms = an
	sf = ao
	sg = aj
	sh = ak
	s2 = m8
	s3 = aR
	goto aa
aj:
	v2 = 2147483647
	if uint32(v2) <= uint32(ay) {
		goto hm
	}
	ob = ay
hn:
	m.StepsLeft = b - 1
	v3 = Fn9733(m, fE, 0, ob)
	a = m.M
	b = m.StepsLeft
	if v3 != 0 {
		goto ho
	}
	ju = ob
hp:
	oc = fE + ju
	jv = 0
	v4 = 16782981
	HY = base.B2i32(jv <= ay)
	if jv <= ay {
		aq = d
		bb = af
		bc = h
		bd = k
		be = j
		fo = oc
		bI = fE
		gU = HY
		aw = c
		gV = ay
		ef = aA
		cr = jv
		cj = ju
		bf = am
		eg = n
		aI = f
		fp = aB
		cR = v4
		gW = av
		aU = g
		eh = at
		bg = ap
		bh = l
		bi = aE
		bj = az
		bk = ad
		bl = i
		bm = aF
		bn = ae
		bo = aG
		bp = au
		bq = ag
		br = ah
		bs = ai
		bt = an
		bu = ao
		bv = aj
		bw = ak
		by = aP
		bz = aR
		goto i
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(oc))))
	HZ = base.B2i32(v5 == 0)
	if v5 == 0 {
		aq = d
		bb = af
		bc = h
		bd = k
		be = j
		fo = oc
		bI = fE
		gU = HZ
		aw = c
		gV = ay
		ef = aA
		cr = jv
		cj = ju
		bf = am
		eg = n
		aI = f
		fp = aB
		cR = v4
		gW = av
		aU = g
		eh = at
		bg = ap
		bh = l
		bi = aE
		bj = az
		bk = ad
		bl = i
		bm = aF
		bn = ae
		bo = aG
		bp = au
		bq = ag
		br = ah
		bs = ai
		bt = an
		bu = ao
		bv = aj
		bw = ak
		by = aP
		bz = aR
		goto i
	}
	bT = c
	bU = g
	goto c
hj:
	v0 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if v0 != 0 {
		goto hq
	}
	v1 = 16961994
hr:
	fE = v1
	goto aj
hf:
	vY = *(*int32)(unsafe.Add(a, _consts[52]))
	HW = *(*int32)(unsafe.Add(a, _consts[53]))
	if HW != 0 {
		goto hs
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = 18894020
hs:
	if uint32(vY) <= 76 {
		goto ht
	}
	vZ = 0
hu:
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(vZ<<1)+uint32(_consts[54]))))
	fE = HX + 18656096
	goto aj
hd:
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+416)))
	rK = d
	rL = af
	rM = h
	rN = k
	rO = j
	mp = HV
	rP = bA
	rQ = a6
	mq = c
	rR = ay
	rS = aA
	rT = bM
	rU = aY
	rV = am
	rW = n
	rX = f
	rY = aB
	rZ = aH
	r0 = av
	r1 = g
	r2 = at
	r3 = ap
	mr = l
	r4 = aE
	r5 = az
	r6 = ad
	r7 = i
	r8 = aF
	r9 = ae
	sa = aG
	sb = au
	sc = ag
	sd = ah
	se = ai
	ms = an
	sf = ao
	sg = aj
	sh = ak
	s2 = aP
	s3 = aR
	goto aa
e:
	if av&base.B2i32(cw < 0) != 0 {
		bT = c
		bU = g
		goto c
	}
	if av != 0 {
		goto hv
	}
	n9 = c5
hw:
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if m7 != 0 {
		goto ak
	}
	if cw != 0 {
		goto ak
	}
	aq = d
	bb = af
	bc = h
	bd = k
	be = j
	fo = l
	bI = l
	gU = et
	aw = c
	gV = cw
	ef = aA
	cr = dF
	cj = 0
	bf = am
	eg = c5
	aI = f
	fp = n9
	cR = dG
	gW = av
	aU = g
	eh = at
	bg = dH
	bh = l
	bi = aE
	bj = az
	bk = ad
	bl = i
	bm = aF
	bn = ae
	bo = aG
	bp = au
	bq = ag
	br = ah
	bs = ai
	bt = an
	bu = ao
	bv = aj
	bw = ak
	by = m7
	bz = ei
	goto i
o:
	if uint64(g2) < 4294967296 {
		goto hx
	}
	vU = l
	m6 = g2
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fv = 10
	sA = base.I64_div_u_s(m6, Fv)
	n5 = vU - 1
	HS = base.I32_wrap_i64(m6-sA*Fv) | 48
	*(*uint8)(unsafe.Add(a, uint32(n5))) = uint8(HS)
	if 42949672959 < uint64(m6) {
		vU = n5
		m6 = sA
		goto hy
	}
	n6 = n5
	i5 = sA
hz:
	if i5 == 0 {
		dE = n6
		et = a6
		cw = ay
		dF = hg
		c5 = n
		dG = hh
		dH = ap
		ei = i5
		goto e
	}
	jt = base.I32_wrap_i64(i5)
	vV = n6
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n7 = vV - 1
	vW = 10
	n8 = base.I32_div_u_s(jt, vW)
	HT = jt - n8*vW | 48
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(HT)
	if 9 < uint32(jt) {
		jt = n8
		vV = n7
		goto hA
	}
	dE = n7
	et = n8
	cw = ay
	dF = hg
	c5 = n
	dG = hh
	dH = ap
	ei = i5
	goto e
he:
	m5 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if m5 < 0 {
		goto hB
	}
	if n&2048 != 0 {
		goto hC
	}
	vS = n & 1
	if vS != 0 {
		goto hD
	}
	vT = 16782981
hE:
	hg = vS
	g2 = m5
	hh = vT
	goto o
hh:
	Fs = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if Fs != 0 {
		goto hF
	}
	js = l
hG:
	n3 = 0
	vQ = 16782981
	if n&8 == n3 {
		dE = js
		et = a6
		cw = ay
		dF = n3
		c5 = n
		dG = vQ
		dH = ap
		ei = aR
		goto e
	}
	n4 = ai - js
	HR = base.B2i32(n4 < ay)
	if n4 < ay {
		goto hH
	}
	vR = n4
hI:
	dE = js
	et = HR
	cw = vR
	dF = n3
	c5 = n
	dG = vQ
	dH = ap
	ei = aR
	goto e
ai:
	vL = 0
	vM = 16782981
	Fr = *(*int64)(unsafe.Add(a, uint32(c)+416))
	if Fr == 0 {
		goto hJ
	}
	vN = l
	sx = Fr
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = vN - 1
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(sx)&15)+uint32(_consts[55]))))
	HP = HO | fD&32
	*(*uint8)(unsafe.Add(a, uint32(jr))) = uint8(HP)
	sy = int64(uint64(sx) >> 4)
	vO = base.B2i32(sy != 0)
	if sy != 0 {
		vN = jr
		sx = sy
		goto hK
	}
	if hf&8 == 0 {
		dE = jr
		et = vO
		cw = jq
		dF = vL
		c5 = hf
		dG = vM
		dH = fD
		ei = aR
		goto e
	}
	dE = jr
	et = vO
	cw = jq
	dF = 2
	c5 = hf
	dG = int32(uint32(fD)>>4) + 16782981
	dH = fD
	ei = aR
	goto e
hi:
	vJ = 8
	if uint32(ay) <= uint32(vJ) {
		goto hL
	}
	vK = ay
hM:
	jq = vK
	hf = n | 8
	fD = 120
	goto ai
hg:
	dD = 0
	switch a6 {
	case 0:
		goto hN
	case 1:
		goto hO
	case 2:
		goto hP
	case 3:
		goto hQ
	case 4:
		goto hR
	default:
		aV = af
		aW = dD
		a9 = bA
		a0 = a6
		a1 = ay
		a2 = aA
		a3 = bM
		a4 = aY
		aL = n
		aX = f
		aD = aB
		a5 = aH
		aS = av
		aT = g
		aM = ap
		aQ = i
		aJ = aR
		goto b
	case 6:
		goto hS
	case 7:
		goto hT
	}
hk:
	SJ = *(*int64)(unsafe.Add(a, uint32(c)+416))
	hg = 0
	g2 = SJ
	hh = 16782981
	goto o
hT:
	vI = *(*int32)(unsafe.Add(a, uint32(c)+416))
	Fq = base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(vI))) = Fq
	aV = af
	aW = dD
	a9 = vI
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = Fq
	goto b
hS:
	vH = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(vH))) = g
	aV = af
	aW = dD
	a9 = vH
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = aR
	goto b
hR:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint8)(unsafe.Add(a, uint32(vG))) = uint8(g)
	aV = af
	aW = dD
	a9 = vG
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = aR
	goto b
hQ:
	vF = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*uint16)(unsafe.Add(a, uint32(vF))) = uint16(g)
	aV = af
	aW = dD
	a9 = vF
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = aR
	goto b
hP:
	vE = *(*int32)(unsafe.Add(a, uint32(c)+416))
	Fp = base.I64_extend_i32_s(g)
	*(*int64)(unsafe.Add(a, uint32(vE))) = Fp
	aV = af
	aW = dD
	a9 = vE
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = Fp
	goto b
hO:
	vD = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(vD))) = g
	aV = af
	aW = dD
	a9 = vD
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = aR
	goto b
hN:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+416))
	*(*int32)(unsafe.Add(a, uint32(vC))) = g
	aV = af
	aW = dD
	a9 = vC
	a0 = a6
	a1 = ay
	a2 = aA
	a3 = bM
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aJ = aR
	goto b
hL:
	vK = vJ
	goto hM
hJ:
	dE = l
	et = a6
	cw = jq
	dF = vL
	c5 = hf
	dG = vM
	dH = fD
	ei = aR
	goto e
hF:
	vP = l
	sz = Fs
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n2 = vP - 1
	HQ = base.I32_wrap_i64(sz)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(n2))) = uint8(HQ)
	Ft = int64(uint64(sz) >> 3)
	if Ft != 0 {
		vP = n2
		sz = Ft
		goto hU
	}
	js = n2
	goto hG
hH:
	vR = ay
	goto hI
hB:
	Fu = 0 - m5
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = Fu
	hg = 1
	g2 = Fu
	hh = 16782981
	goto o
hC:
	hg = 1
	g2 = m5
	hh = 16782982
	goto o
hD:
	vT = 16782983
	goto hE
hx:
	n6 = l
	i5 = g2
	goto hz
hv:
	n9 = c5 & -65537
	goto hw
ak:
	oa = base.B2i32(m7 == 0) + (l - dE)
	HU = base.B2i32(oa < cw)
	if oa < cw {
		goto hV
	}
	vX = oa
hW:
	aq = d
	bb = af
	bc = h
	bd = k
	be = j
	fo = l
	bI = dE
	gU = HU
	aw = c
	gV = cw
	ef = aA
	cr = dF
	cj = vX
	bf = am
	eg = c5
	aI = f
	fp = n9
	cR = dG
	gW = av
	aU = g
	eh = at
	bg = dH
	bh = l
	bi = aE
	bj = az
	bk = ad
	bl = i
	bm = aF
	bn = ae
	bo = aG
	bp = au
	bq = ag
	br = ah
	bs = ai
	bt = an
	bu = ao
	bv = aj
	bw = ak
	by = m7
	bz = ei
	goto i
hV:
	vX = cw
	goto hW
ht:
	vZ = vY
	goto hu
hq:
	v1 = v0
	goto hr
hm:
	ob = v2
	goto hn
ho:
	ju = v3 - fE
	goto hp
hl:
	H0 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	ws = es
	wt = od
	dI = ay
	fr = aP
	hi = H0
	goto bn
bi:
	v8 = 32
	jy = 0
	H2 = m.G1
	if H2 == 2 {
		goto hX
	}
	fF = d
	jz = jy
	v9 = jy
hY:
	Ia = m.G1
	if Ia == 2 {
		goto hZ
	}
	of = jy
h0:
	Ih = m.G1
	if Ih == 0 {
		goto h1
	}
	fG = v9
	wb = jy
h2:
	Ij = m.G1
	if Ij == 0 {
		goto h3
	}
	wc = f
	oi = jz
h4:
	Il = m.G1
	if wc != 0 {
		goto h5
	}
	wd = 1
h6:
	if wd != 0 {
		goto h7
	}
	ok = oi
h8:
	Iu = m.G1
	if Iu == 0 {
		goto h9
	}
ia:
	Iw = m.G1
	if base.B2i32(Iw == 0)|base.B2i32(of == 1) != 0 {
		goto ib
	}
p:
	Iz = m.G1
	if Iz == 0 {
		goto ic
	}
al:
	wm = 1
	IJ = m.G1
	if IJ == wm {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = jw
		u = jx
		v = a6
		w = c
		x = ay
		y = aA
		z = bM
		A = aY
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aE
		L = az
		N = ad
		O = i
		P = aF
		Q = ae
		R = aG
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = aP
		ac = aR
		aa = wm
		goto a
	}
	goto bj
hX:
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 - 12
	H6 = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(H6)))
	H7 = *(*int32)(unsafe.Add(a, uint32(oe)))
	H8 = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	H9 = *(*int32)(unsafe.Add(a, uint32(oe)+8))
	fF = H7
	jz = H8
	v9 = H9
	goto hY
am:
	IA = m.G2
	IB = *(*int32)(unsafe.Add(a, uint32(IA)))
	*(*int32)(unsafe.Add(a, uint32(IB))) = wl
	IC = m.G2
	ID = m.G2
	IE = *(*int32)(unsafe.Add(a, uint32(ID)))
	*(*int32)(unsafe.Add(a, uint32(IC))) = IE + 4
	IF = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(IF)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = fF
	*(*int32)(unsafe.Add(a, uint32(ol)+4)) = wk
	*(*int32)(unsafe.Add(a, uint32(ol)+8)) = fG
	IG = m.G2
	IH = m.G2
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	*(*int32)(unsafe.Add(a, uint32(IG))) = II + 12
	goto al
hZ:
	Ib = m.G2
	Ic = m.G2
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
	*(*int32)(unsafe.Add(a, uint32(Ib))) = Id - 4
	Ie = m.G2
	If = *(*int32)(unsafe.Add(a, uint32(Ie)))
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	of = Ig
	goto h0
h1:
	Ii = m.G0
	wa = Ii - 256
	m.G0 = wa
	fG = wa
	wb = base.B2i32(f <= jz)
	goto h2
h3:
	if wb != 0 {
		goto p
	}
	if n&73728 != 0 {
		goto p
	}
	jA = f - jz
	og = 256
	Ik = base.B2i32(uint32(jA) < uint32(og))
	if uint32(jA) < uint32(og) {
		goto id
	}
	oh = og
ie:
	if oh != 0 {
		goto ig
	}
ih:
	wc = Ik
	oi = jA
	goto h4
id:
	oh = jA
	goto ie
ig:
	base.MemoryFill(m, fG, v8, oh)
	goto ih
h5:
	wd = Il
	goto h6
h7:
	we = v8
	jB = oi
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Im = m.G1
	In = m.G1
	if In != 0 {
		goto ij
	}
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	wf = Io & 32
ik:
	if wf != 0 {
		goto il
	}
	wg = 1
im:
	oj = 0
	Ip = m.G1
	if base.B2i32(Ip == oj)|base.B2i32(of == oj) != 0 {
		goto in
	}
	wh = oj
io:
	if wh != 0 {
		goto ip
	}
iq:
	Is = m.G1
	if Is == 0 {
		goto ir
	}
	wi = jB
is:
	ok = wi
	goto h8
ij:
	wf = we
	goto ik
il:
	wg = Im
	goto im
in:
	wh = wg
	goto io
ip:
	m.StepsLeft = b - 1
	Iq = Fn9714(m, fG, 256, fF)
	a = m.M
	b = m.StepsLeft
	Ir = m.G1
	if Ir == 1 {
		wk = jB
		wl = 0
		goto am
	}
	goto iq
ir:
	jC = jB - 256
	It = base.B2i32(255 < uint32(jC))
	if 255 < uint32(jC) {
		we = It
		jB = jC
		goto ii
	}
	wi = jC
	goto is
h9:
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if Iv&32 != 0 {
		goto p
	}
	goto ia
ib:
	m.StepsLeft = b - 1
	Ix = Fn9714(m, fG, ok, fF)
	a = m.M
	b = m.StepsLeft
	wj = 1
	Iy = m.G1
	if Iy == wj {
		wk = ok
		wl = wj
		goto am
	}
	goto p
ic:
	m.G0 = fG + 256
	goto al
bl:
	wp = wo
	wq = ay
	wr = a6
	goto bm
bo:
	fH = 0
	on = hi
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(on)))
	IN = base.B2i32(a7 == 0)
	if a7 == 0 {
		hj = fH
		oq = a7
		or = IN
		goto an
	}
	cx = c + 372
	if cx == 0 {
		goto iu
	}
	if cx != 0 {
		goto iv
	}
	wz = 1
iw:
	fJ = wz
ix:
	if fJ < 0 {
		m3 = c
		m4 = g
		goto K
	}
	wA = base.B2i32(uint32(dI-fH) < uint32(fJ))
	if uint32(dI-fH) < uint32(fJ) {
		hj = fH
		oq = fJ
		or = wA
		goto an
	}
	jD = fH + fJ
	IY = base.B2i32(uint32(jD) < uint32(dI))
	if uint32(jD) < uint32(dI) {
		fH = jD
		on = on + 4
		goto it
	}
	hj = jD
	oq = IY
	or = wA
an:
	IZ = base.B2i32(hj < 0)
	if hj < 0 {
		bT = c
		bU = g
		goto c
	}
	cO = hj
	jE = IZ
	jF = oq
	eu = or
	goto bp
iu:
	fJ = 0
	goto ix
iv:
	if uint32(a7) <= 127 {
		goto iy
	}
	wu = *(*int32)(unsafe.Add(a, _consts[53]))
	if wu != 0 {
		goto iz
	}
	wv = 18894020
	*(*int32)(unsafe.Add(a, _consts[53])) = wv
	ww = wv
iA:
	IO = *(*int32)(unsafe.Add(a, uint32(ww)))
	if IO == 0 {
		goto iB
	}
	if uint32(a7) <= 2047 {
		goto iC
	}
	if base.B2i32(a7&-8192 != 57344)&base.B2i32(55296 <= uint32(a7)) == 0 {
		goto iD
	}
	if uint32(a7-65536) <= 1048575 {
		goto iE
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 25
iF:
	fI = -1
k:
	wz = fI
	goto iw
iy:
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(a7)
	fI = 1
	goto k
iz:
	ww = wu
	goto iA
iB:
	if a7&-128 == 57216 {
		*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(a7)
		fI = 1
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 25
	goto iF
iC:
	IP = a7&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(IP)
	IQ = int32(uint32(a7)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(IQ)
	fI = 2
	goto k
iD:
	wx = 63
	wy = 128
	IR = a7&wx | wy
	*(*uint8)(unsafe.Add(a, uint32(cx)+2)) = uint8(IR)
	IS = int32(uint32(a7)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(IS)
	IT = int32(uint32(a7)>>6)&wx | wy
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(IT)
	fI = 3
	goto k
iE:
	oo = 63
	op = 128
	IU = a7&oo | op
	*(*uint8)(unsafe.Add(a, uint32(cx)+3)) = uint8(IU)
	IV = int32(uint32(a7)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(IV)
	IW = int32(uint32(a7)>>6)&oo | op
	*(*uint8)(unsafe.Add(a, uint32(cx)+2)) = uint8(IW)
	IX = int32(uint32(a7)>>12)&oo | op
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(IX)
	fI = 4
	goto k
bq:
	wB = 32
	os = 0
	I1 = m.G1
	if I1 == 2 {
		goto iG
	}
	fK = d
	jG = cO
	wC = os
iH:
	I9 = m.G1
	if I9 == 2 {
		goto iI
	}
	ou = os
iJ:
	Jg = m.G1
	if Jg == 0 {
		goto iK
	}
	fL = wC
	wE = os
iL:
	Ji = m.G1
	if Ji == 0 {
		goto iM
	}
	wF = f
	ox = jG
iN:
	Jk = m.G1
	if wF != 0 {
		goto iO
	}
	wG = 1
iP:
	if wG != 0 {
		goto iQ
	}
	oz = ox
iR:
	Jt = m.G1
	if Jt == 0 {
		goto iS
	}
iT:
	Jv = m.G1
	if base.B2i32(Jv == 0)|base.B2i32(ou == 1) != 0 {
		goto iU
	}
q:
	Jy = m.G1
	if Jy == 0 {
		goto iV
	}
ao:
	JI = m.G1
	if JI == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = cO
		u = jE
		v = hi
		w = c
		x = dI
		y = jF
		z = eu
		A = aY
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aE
		L = az
		N = ad
		O = i
		P = aF
		Q = ae
		R = aG
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = fr
		ac = aR
		aa = 2
		goto a
	}
	goto br
iG:
	I2 = m.G2
	I3 = m.G2
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)))
	*(*int32)(unsafe.Add(a, uint32(I2))) = I4 - 12
	I5 = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(I5)))
	I6 = *(*int32)(unsafe.Add(a, uint32(ot)))
	I7 = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	I8 = *(*int32)(unsafe.Add(a, uint32(ot)+8))
	fK = I6
	jG = I7
	wC = I8
	goto iH
ap:
	Jz = m.G2
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)))
	*(*int32)(unsafe.Add(a, uint32(JA))) = wO
	JB = m.G2
	JC = m.G2
	JD = *(*int32)(unsafe.Add(a, uint32(JC)))
	*(*int32)(unsafe.Add(a, uint32(JB))) = JD + 4
	JE = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(JE)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = fK
	*(*int32)(unsafe.Add(a, uint32(oA)+4)) = wN
	*(*int32)(unsafe.Add(a, uint32(oA)+8)) = fL
	JF = m.G2
	JG = m.G2
	JH = *(*int32)(unsafe.Add(a, uint32(JG)))
	*(*int32)(unsafe.Add(a, uint32(JF))) = JH + 12
	goto ao
iI:
	Ja = m.G2
	Jb = m.G2
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)))
	*(*int32)(unsafe.Add(a, uint32(Ja))) = Jc - 4
	Jd = m.G2
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)))
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)))
	ou = Jf
	goto iJ
iK:
	Jh = m.G0
	wD = Jh - 256
	m.G0 = wD
	fL = wD
	wE = base.B2i32(f <= jG)
	goto iL
iM:
	if wE != 0 {
		goto q
	}
	if n&73728 != 0 {
		goto q
	}
	jH = f - jG
	ov = 256
	Jj = base.B2i32(uint32(jH) < uint32(ov))
	if uint32(jH) < uint32(ov) {
		goto iW
	}
	ow = ov
iX:
	if ow != 0 {
		goto iY
	}
iZ:
	wF = Jj
	ox = jH
	goto iN
iW:
	ow = jH
	goto iX
iY:
	base.MemoryFill(m, fL, wB, ow)
	goto iZ
iO:
	wG = Jk
	goto iP
iQ:
	wH = wB
	jI = ox
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jl = m.G1
	Jm = m.G1
	if Jm != 0 {
		goto i1
	}
	Jn = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	wI = Jn & 32
i2:
	if wI != 0 {
		goto i3
	}
	wJ = 1
i4:
	oy = 0
	Jo = m.G1
	if base.B2i32(Jo == oy)|base.B2i32(ou == oy) != 0 {
		goto i5
	}
	wK = oy
i6:
	if wK != 0 {
		goto i7
	}
i8:
	Jr = m.G1
	if Jr == 0 {
		goto i9
	}
	wL = jI
ja:
	oz = wL
	goto iR
i1:
	wI = wH
	goto i2
i3:
	wJ = Jl
	goto i4
i5:
	wK = wJ
	goto i6
i7:
	m.StepsLeft = b - 1
	Jp = Fn9714(m, fL, 256, fK)
	a = m.M
	b = m.StepsLeft
	Jq = m.G1
	if Jq == 1 {
		wN = jI
		wO = 0
		goto ap
	}
	goto i8
i9:
	jJ = jI - 256
	Js = base.B2i32(255 < uint32(jJ))
	if 255 < uint32(jJ) {
		wH = Js
		jI = jJ
		goto i0
	}
	wL = jJ
	goto ja
iS:
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if Ju&32 != 0 {
		goto q
	}
	goto iT
iU:
	m.StepsLeft = b - 1
	Jw = Fn9714(m, fL, oz, fK)
	a = m.M
	b = m.StepsLeft
	wM = 1
	Jx = m.G1
	if Jx == wM {
		wN = oz
		wO = wM
		goto ap
	}
	goto q
iV:
	m.G0 = fL + 256
	goto ao
bs:
	if cO != 0 {
		wP = 0
		goto bt
	}
	c6 = 0
	hl = jE
	ew = hi
	ex = dI
	ey = jF
	ez = eu
	fs = fr
	goto m
bv:
	a8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	JL = base.B2i32(a8 == 0)
	if a8 == 0 {
		c6 = cO
		hl = jK
		ew = ev
		ex = JL
		ey = a8
		ez = eu
		fs = fr
		goto m
	}
	cy = c + 372
	if cy == 0 {
		goto jb
	}
	if cy != 0 {
		goto jc
	}
	wX = 1
jd:
	jL = wX
je:
	jM = jL + jK
	JW = base.B2i32(uint32(cO) < uint32(jM))
	if uint32(cO) < uint32(jM) {
		c6 = cO
		hl = jM
		ew = ev
		ex = JW
		ey = jL
		ez = eu
		fs = fr
		goto m
	}
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	fN = jM
	jN = JX & 32
	hk = jL
	goto bw
jb:
	jL = 0
	goto je
jc:
	if uint32(a8) <= 127 {
		goto jf
	}
	wS = *(*int32)(unsafe.Add(a, _consts[53]))
	if wS != 0 {
		goto jg
	}
	wT = 18894020
	*(*int32)(unsafe.Add(a, _consts[53])) = wT
	wU = wT
jh:
	JM = *(*int32)(unsafe.Add(a, uint32(wU)))
	if JM == 0 {
		goto ji
	}
	if uint32(a8) <= 2047 {
		goto jj
	}
	if base.B2i32(a8&-8192 != 57344)&base.B2i32(55296 <= uint32(a8)) == 0 {
		goto jk
	}
	if uint32(a8-65536) <= 1048575 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 25
jm:
	fM = -1
l:
	wX = fM
	goto jd
jf:
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(a8)
	fM = 1
	goto l
jg:
	wU = wS
	goto jh
ji:
	if a8&-128 == 57216 {
		*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(a8)
		fM = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 25
	goto jm
jj:
	JN = a8&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(JN)
	JO = int32(uint32(a8)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(JO)
	fM = 2
	goto l
jk:
	wV = 63
	wW = 128
	JP = a8&wV | wW
	*(*uint8)(unsafe.Add(a, uint32(cy)+2)) = uint8(JP)
	JQ = int32(uint32(a8)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(JQ)
	JR = int32(uint32(a8)>>6)&wV | wW
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(JR)
	fM = 3
	goto l
jl:
	oB = 63
	oC = 128
	JS = a8&oB | oC
	*(*uint8)(unsafe.Add(a, uint32(cy)+3)) = uint8(JS)
	JT = int32(uint32(a8)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(JT)
	JU = int32(uint32(a8)>>6)&oB | oC
	*(*uint8)(unsafe.Add(a, uint32(cy)+2)) = uint8(JU)
	JV = int32(uint32(a8)>>12)&oB | oC
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(JV)
	fM = 4
	goto l
bx:
	if jN != 0 {
		oD = jN
		wZ = hk
		goto bB
	}
	jO = c + 372
	goto by
bz:
	m.StepsLeft = b - 1
	J0 = Fn9714(m, jO, hk, d)
	a = m.M
	b = m.StepsLeft
	J1 = m.G1
	if J1 == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = cO
		u = fN
		v = ev
		w = c
		x = jO
		y = hk
		z = eu
		A = aY
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aE
		L = az
		N = ad
		O = i
		P = aF
		Q = ae
		R = aG
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = fr
		ac = aR
		aa = 3
		goto a
	}
	wY = J0
	goto bA
bC:
	w0 = ev + 4
	w1 = base.B2i32(uint32(fN) < uint32(cO))
	if uint32(fN) < uint32(cO) {
		jK = fN
		ev = w0
		wQ = oD
		wR = w1
		goto bu
	}
	w2 = w0
	w3 = w1
	goto bD
bE:
	jP = hl
	goto bF
bG:
	w4 = 32
	oE = 0
	J5 = m.G1
	if J5 == 2 {
		goto jn
	}
	fO = d
	jQ = c6
	w5 = oE
jo:
	Kd = m.G1
	if Kd == 2 {
		goto jp
	}
	oG = oE
jq:
	Kk = m.G1
	if Kk == 0 {
		goto jr
	}
	fP = w5
	w7 = oE
js:
	Km = m.G1
	if Km == 0 {
		goto jt
	}
	w8 = f
	oJ = jQ
ju:
	Ko = m.G1
	if w8 != 0 {
		goto jv
	}
	w9 = 1
jw:
	if w9 != 0 {
		goto jx
	}
	oL = oJ
jy:
	Kx = m.G1
	if Kx == 0 {
		goto jz
	}
jA:
	Kz = m.G1
	if base.B2i32(Kz == 0)|base.B2i32(oG == 1) != 0 {
		goto jB
	}
r:
	KC = m.G1
	if KC == 0 {
		goto jC
	}
aq:
	KM = m.G1
	if KM == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = c6
		u = jP
		v = ew
		w = c
		x = ex
		y = ey
		z = ez
		A = aY
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aE
		L = az
		N = ad
		O = i
		P = aF
		Q = ae
		R = aG
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = fs
		ac = aR
		aa = 4
		goto a
	}
	goto bH
jn:
	J6 = m.G2
	J7 = m.G2
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)))
	*(*int32)(unsafe.Add(a, uint32(J6))) = J8 - 12
	J9 = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(J9)))
	Ka = *(*int32)(unsafe.Add(a, uint32(oF)))
	Kb = *(*int32)(unsafe.Add(a, uint32(oF)+4))
	Kc = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	fO = Ka
	jQ = Kb
	w5 = Kc
	goto jo
ar:
	KD = m.G2
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	*(*int32)(unsafe.Add(a, uint32(KE))) = xh
	KF = m.G2
	KG = m.G2
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	*(*int32)(unsafe.Add(a, uint32(KF))) = KH + 4
	KI = m.G2
	oM = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = fO
	*(*int32)(unsafe.Add(a, uint32(oM)+4)) = xg
	*(*int32)(unsafe.Add(a, uint32(oM)+8)) = fP
	KJ = m.G2
	KK = m.G2
	KL = *(*int32)(unsafe.Add(a, uint32(KK)))
	*(*int32)(unsafe.Add(a, uint32(KJ))) = KL + 12
	goto aq
jp:
	Ke = m.G2
	Kf = m.G2
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)))
	*(*int32)(unsafe.Add(a, uint32(Ke))) = Kg - 4
	Kh = m.G2
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)))
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)))
	oG = Kj
	goto jq
jr:
	Kl = m.G0
	w6 = Kl - 256
	m.G0 = w6
	fP = w6
	w7 = base.B2i32(f <= jQ)
	goto js
jt:
	if w7 != 0 {
		goto r
	}
	if jP&73728 != 0 {
		goto r
	}
	jR = f - jQ
	oH = 256
	Kn = base.B2i32(uint32(jR) < uint32(oH))
	if uint32(jR) < uint32(oH) {
		goto jD
	}
	oI = oH
jE:
	if oI != 0 {
		goto jF
	}
jG:
	w8 = Kn
	oJ = jR
	goto ju
jD:
	oI = jR
	goto jE
jF:
	base.MemoryFill(m, fP, w4, oI)
	goto jG
jv:
	w9 = Ko
	goto jw
jx:
	xa = w4
	jS = oJ
jH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kp = m.G1
	Kq = m.G1
	if Kq != 0 {
		goto jI
	}
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	xb = Kr & 32
jJ:
	if xb != 0 {
		goto jK
	}
	xc = 1
jL:
	oK = 0
	Ks = m.G1
	if base.B2i32(Ks == oK)|base.B2i32(oG == oK) != 0 {
		goto jM
	}
	xd = oK
jN:
	if xd != 0 {
		goto jO
	}
jP:
	Kv = m.G1
	if Kv == 0 {
		goto jQ
	}
	xe = jS
jR:
	oL = xe
	goto jy
jI:
	xb = xa
	goto jJ
jK:
	xc = Kp
	goto jL
jM:
	xd = xc
	goto jN
jO:
	m.StepsLeft = b - 1
	Kt = Fn9714(m, fP, 256, fO)
	a = m.M
	b = m.StepsLeft
	Ku = m.G1
	if Ku == 1 {
		xg = jS
		xh = 0
		goto ar
	}
	goto jP
jQ:
	jT = jS - 256
	Kw = base.B2i32(255 < uint32(jT))
	if 255 < uint32(jT) {
		xa = Kw
		jS = jT
		goto jH
	}
	xe = jT
	goto jR
jz:
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if Ky&32 != 0 {
		goto r
	}
	goto jA
jB:
	m.StepsLeft = b - 1
	KA = Fn9714(m, fP, oL, fO)
	a = m.M
	b = m.StepsLeft
	xf = 1
	KB = m.G1
	if KB == xf {
		xg = oL
		xh = xf
		goto ar
	}
	goto r
jC:
	m.G0 = fP + 256
	goto aq
bI:
	KO = base.B2i32(c6 < f)
	if c6 < f {
		goto jS
	}
	xi = c6
jT:
	aV = af
	aW = xi
	a9 = KO
	a0 = ew
	a1 = ex
	a2 = ey
	a3 = ez
	a4 = aY
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aQ = i
	aP = fs
	aJ = aR
	goto b
jS:
	xi = f
	goto jT
bK:
	xm = base.B2i32(fQ < 0)
	if av&xm != 0 {
		bT = c
		bU = g
		goto c
	}
	ej = *(*int64)(unsafe.Add(a, uint32(c)+416))
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = 0
	if m9 < 0 {
		goto jU
	}
	if n&2048 != 0 {
		goto jV
	}
	oO = n & 1
	if oO != 0 {
		goto jW
	}
	xn = 16782992
jX:
	oP = oO
	oQ = xn
	cU = m9
	oR = base.B2i32(oO == 0)
as:
	g3 = 0
	dz = 9223090561878065152
	sC = cU & 9223372036854775807
	if sC == dz {
		goto jY
	}
	xo = base.B2i32(uint64(dz) < uint64(sC))
jZ:
	if xo != 0 {
		xr = 1
		goto j0
	}
	if ej|g3|(sC|9223090561878065152) == 0 {
		goto j1
	}
	if 0 <= cU&dz {
		goto j2
	}
	if cU == dz {
		goto j3
	}
	xq = base.B2i32(dz < cU)
j4:
	if xq != 0 {
		goto j5
	}
	xr = base.B2i32(ej^g3|(cU^dz) != 0)
j0:
	hm = xr
s:
	Fx = 9223090561878065152
	Fy = cU & 9223372036854775807
	if Fy == Fx {
		goto j6
	}
	xs = base.B2i32(uint64(Fx) < uint64(Fy))
j7:
	xt = base.B2i32(xs|0 == 0)
	jU = base.B2i32(hm != 0) & xt
	oS = xm
	hn = xt
	aC = oP
	aN = oQ
	cz = oR
	bJ = cU
	bV = ej
	goto bL
jU:
	oP = 1
	oQ = 16782991
	cU = m9 ^ int64(-9223372036854775807-1)
	oR = 0
	goto as
jV:
	oP = 1
	oQ = 16782994
	cU = m9
	oR = 0
	goto as
jW:
	xn = 16782997
	goto jX
jY:
	xo = base.B2i32(ej != g3)
	goto jZ
j1:
	hm = 0
	goto s
j2:
	if cU == dz {
		goto j8
	}
	xp = base.B2i32(cU < dz)
j9:
	if xp != 0 {
		goto ka
	}
	hm = base.B2i32(ej^g3|(cU^dz) != 0)
	goto s
j8:
	xp = base.B2i32(uint64(ej) < uint64(g3))
	goto j9
ka:
	hm = -1
	goto s
j3:
	xq = base.B2i32(uint64(g3) < uint64(ej))
	goto j4
j5:
	hm = -1
	goto s
j6:
	xs = base.B2i32(ej != 0)
	goto j7
bM:
	if jU != 0 {
		ya = jU
		fT = oS
		yb = hn
		fU = fQ
		kh = oN
		ki = eA
		kj = aY
		goto cq
	}
	Fz = bJ & 9223372036854775807
	FA = 9223090561878065152
	if Fz == FA {
		goto kb
	}
	xu = base.B2i32(uint64(FA) < uint64(Fz))
kc:
	FB = bJ & 9223372036854775807
	FC = 9223090561878065152
	if FB == FC {
		goto kd
	}
	xv = base.B2i32(uint64(FC) < uint64(FB))
ke:
	jV = n & 8192
	bE = aC + 3
	dl = xu | xv
	goto bN
kb:
	xu = base.B2i32(bV != 0)
	goto kc
kd:
	xv = base.B2i32(bV != 0)
	goto ke
bO:
	if jV != 0 {
		j4 = jV
		fR = hn
		dJ = fQ
		eB = eA
		dm = aY
		goto z
	}
	KS = base.B2i32(uint32(f) <= uint32(bE))
	if uint32(f) <= uint32(bE) {
		j4 = KS
		fR = hn
		dJ = fQ
		eB = eA
		dm = aY
		goto z
	}
	jW = f - bE
	oT = 256
	KT = base.B2i32(uint32(jW) < uint32(oT))
	if uint32(jW) < uint32(oT) {
		goto kf
	}
	jX = oT
kg:
	xw = 0
	xx = base.B2i32(jX == xw)
	if xx == xw {
		goto kh
	}
	xz = xx
ki:
	oU = jW
	jY = KT
	ho = xz
	hp = jX
	goto bP
kf:
	jX = jW
	goto kg
kh:
	xy = c + 7872
	base.MemoryFill(m, xy, int32(32), jX)
	xz = xy
	goto ki
bQ:
	xA = KU
	goto bR
bS:
	jZ = oU
	xB = jY
kj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KV = m.G1
	if KV == 0 {
		goto kk
	}
	j0 = xB
kl:
	KX = m.G1
	if KX == 0 {
		goto km
	}
	j1 = j0
kn:
	KY = m.G1
	if base.B2i32(KY == 0)|base.B2i32(am == 5) != 0 {
		goto ko
	}
	xC = j1
kp:
	xD = xC
kq:
	K1 = m.G1
	if K1 == 0 {
		goto kr
	}
	xF = jZ
	xG = xD
ks:
	K2 = m.G1
	if K2 != 0 {
		goto kt
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(d)))
	xH = K3
ku:
	hq = xF
	xI = xG
	hr = xH
	goto bT
kk:
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j0 = KW & 32
	goto kl
km:
	if j0 != 0 {
		xD = j0
		goto kq
	}
	j1 = c + 7872
	goto kn
ko:
	m.StepsLeft = b - 1
	KZ = Fn9714(m, j1, 256, d)
	a = m.M
	b = m.StepsLeft
	K0 = m.G1
	if K0 == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = jZ
		u = bE
		v = j1
		w = c
		x = ho
		y = dl
		z = eA
		A = hp
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 5
		goto a
	}
	xC = KZ
	goto kp
kr:
	j2 = jZ - 256
	xE = base.B2i32(255 < uint32(j2))
	if 255 < uint32(j2) {
		jZ = j2
		xB = xE
		goto kj
	}
	xF = j2
	xG = xE
	goto ks
kt:
	xH = eA
	goto ku
bU:
	xJ = hr & 32
	if xJ != 0 {
		j4 = hq
		fR = xJ
		dJ = ho
		eB = hr
		dm = hp
		goto z
	}
	j3 = c + 7872
	goto bV
bW:
	m.StepsLeft = b - 1
	K6 = Fn9714(m, j3, hq, d)
	a = m.M
	b = m.StepsLeft
	K7 = m.G1
	if K7 == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = hq
		u = bE
		v = j3
		w = c
		x = ho
		y = dl
		z = hr
		A = hp
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 6
		goto a
	}
	xK = K6
	goto bX
bY:
	K9 = *(*int32)(unsafe.Add(a, uint32(d)))
	xL = K9
	goto bZ
b0:
	hs = j4
	goto b1
b2:
	xM = La
	goto b3
b4:
	Lc = m.G1
	if base.B2i32(Lc == 0)|base.B2i32(am == 7) != 0 {
		goto kv
	}
	xN = hs
kw:
	Lf = m.G1
	if Lf != 0 {
		goto kx
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(d)))
	xO = Lg
ky:
	xP = xN
	eC = xO
	goto b5
kv:
	m.StepsLeft = b - 1
	Ld = Fn9714(m, aN, aC, d)
	a = m.M
	b = m.StepsLeft
	Le = m.G1
	if Le == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = hs
		u = bE
		v = fR
		w = c
		x = dJ
		y = dl
		z = eB
		A = dm
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 7
		goto a
	}
	xN = Ld
	goto kw
kx:
	xO = eB
	goto ky
b6:
	j5 = xP
	goto b7
b8:
	if j5 != 0 {
		xU = j5
		j7 = fR
		goto cc
	}
	xQ = ap & 32
	if xQ != 0 {
		goto kz
	}
	oV = 16922558
kA:
	if xQ != 0 {
		goto kB
	}
	xR = 16925734
kC:
	if dl != 0 {
		goto kD
	}
	xS = xR
kE:
	j6 = xS
	oW = oV
	goto b9
kz:
	oV = 16846043
	goto kA
kB:
	xR = 16862136
	goto kC
kD:
	xS = oV
	goto kE
ca:
	m.StepsLeft = b - 1
	Lk = Fn9714(m, j6, 3, d)
	a = m.M
	b = m.StepsLeft
	Ll = m.G1
	if Ll == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = j6
		u = bE
		v = oW
		w = c
		x = dJ
		y = dl
		z = eC
		A = dm
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 8
		goto a
	}
	xT = Lk
	goto cb
cd:
	j8 = xU
	goto ce
cf:
	if j8 != 0 {
		kg = j8
		hv = j7
		hw = dJ
		hx = dl
		goto A
	}
	Lo = base.B2i32(uint32(f) <= uint32(bE))
	if uint32(f) <= uint32(bE) {
		kg = Lo
		hv = j7
		hw = dJ
		hx = dl
		goto A
	}
	j9 = f - bE
	oX = 256
	Lp = base.B2i32(uint32(j9) < uint32(oX))
	if uint32(j9) < uint32(oX) {
		goto kF
	}
	ka = oX
kG:
	xV = 0
	xW = base.B2i32(ka == xV)
	if xW == xV {
		goto kH
	}
	xY = xW
kI:
	oY = j9
	oZ = ka
	ht = xY
	fS = Lp
	goto cg
kF:
	ka = j9
	goto kG
kH:
	xX = c + 7872
	base.MemoryFill(m, xX, int32(32), ka)
	xY = xX
	goto kI
ch:
	xZ = Lq
	goto ci
cj:
	kb = oY
	x0 = oZ
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Lr = m.G1
	if Lr == 0 {
		goto kK
	}
	kc = x0
kL:
	Lt = m.G1
	if Lt == 0 {
		goto kM
	}
	kd = kc
kN:
	Lu = m.G1
	if base.B2i32(Lu == 0)|base.B2i32(am == 9) != 0 {
		goto kO
	}
	x1 = kd
kP:
	x2 = x1
kQ:
	Lx = m.G1
	if Lx == 0 {
		goto kR
	}
	x4 = kb
	x5 = x2
kS:
	hu = x4
	x6 = x5
	goto ck
kK:
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kc = Ls & 32
	goto kL
kM:
	if kc != 0 {
		x2 = kc
		goto kQ
	}
	kd = c + 7872
	goto kN
kO:
	m.StepsLeft = b - 1
	Lv = Fn9714(m, kd, 256, d)
	a = m.M
	b = m.StepsLeft
	Lw = m.G1
	if Lw == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = kb
		u = bE
		v = kd
		w = c
		x = ht
		y = fS
		z = eC
		A = dm
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 9
		goto a
	}
	x1 = Lv
	goto kP
kR:
	ke = kb - 256
	x3 = base.B2i32(255 < uint32(ke))
	if 255 < uint32(ke) {
		kb = ke
		x0 = x3
		goto kJ
	}
	x4 = ke
	x5 = x3
	goto kS
cl:
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	x7 = Lz & 32
	if x7 != 0 {
		kg = hu
		hv = x7
		hw = ht
		hx = fS
		goto A
	}
	kf = c + 7872
	goto cm
cn:
	m.StepsLeft = b - 1
	LB = Fn9714(m, kf, hu, d)
	a = m.M
	b = m.StepsLeft
	LC = m.G1
	if LC == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = hu
		u = bE
		v = kf
		w = c
		x = ht
		y = fS
		z = eC
		A = dm
		B = n
		C = f
		D = aB
		E = aH
		F = av
		G = g
		H = at
		I = ap
		J = l
		K = aC
		L = az
		N = ad
		O = i
		P = aN
		Q = ae
		R = cz
		S = au
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = bJ
		ac = bV
		aa = 10
		goto a
	}
	x8 = LB
	goto co
cp:
	if uint32(bE) < uint32(f) {
		goto kT
	}
	x9 = bE
kU:
	aV = af
	aW = x9
	a9 = bE
	a0 = hv
	a1 = hw
	a2 = hx
	a3 = eC
	a4 = dm
	aL = n
	aX = f
	aD = aB
	a5 = aH
	aS = av
	aT = g
	aM = ap
	aE = aC
	aQ = i
	aF = aN
	aG = cz
	aP = bJ
	aJ = bV
	goto b
kT:
	x9 = f
	goto kU
cr:
	o0 = c + 352
	hy = c + 492
	LF = m.G0
	dK = LF - 32
	m.G0 = dK
	yc = base.I32_wrap_i64(int64(uint64(bJ) >> 48))
	yd = 32767
	o1 = yc & yd
	if o1 == yd {
		na = bV
		nb = bJ
		goto M
	}
	if o1 == 0 {
		goto kV
	}
	ye = 16382
	*(*int32)(unsafe.Add(a, uint32(hy))) = o1 - ye
	na = bV
	nb = bJ&281474976710655 | base.I64_extend_i32_u(yc&32768|ye)<<48
M:
	*(*int64)(unsafe.Add(a, uint32(o0))) = na
	*(*int64)(unsafe.Add(a, uint32(o0)+8)) = nb
	m.G0 = dK + 32
	FE = *(*int64)(unsafe.Add(a, uint32(c)+352))
	FF = *(*int64)(unsafe.Add(a, uint32(c)+360))
	m.StepsLeft = b - 1
	Fn9757(m, c+336, FE, FF, FE, FF)
	a = m.M
	b = m.StepsLeft
	df = *(*int64)(unsafe.Add(a, uint32(c)+336))
	cV = *(*int64)(unsafe.Add(a, uint32(c)+344))
	cF = 0
	sD = cV & 9223372036854775807
	FG = 9223090561878065152
	if sD == FG {
		goto kW
	}
	yf = base.B2i32(uint64(FG) < uint64(sD))
kX:
	if yf != 0 {
		yi = 1
		goto kY
	}
	if df|cF|(sD|0) == 0 {
		goto kZ
	}
	if 0 <= cV&cF {
		goto k0
	}
	if cV == cF {
		goto k1
	}
	yh = base.B2i32(cF < cV)
k2:
	if yh != 0 {
		goto k3
	}
	yi = base.B2i32(df^cF|(cV^cF) != 0)
kY:
	hz = yi
t:
	if hz != 0 {
		goto k4
	}
	kl = ap | 32
	LJ = base.B2i32(kl == 97)
	if kl == 97 {
		as = d
		bZ = af
		b0 = h
		b1 = k
		b2 = j
		ri = LJ
		rj = fT
		rk = o0
		e = c
		cp = fU
		rl = kh
		rm = ki
		rn = kj
		b3 = am
		fj = n
		aK = f
		ro = aB
		rp = aH
		rq = av
		bO = g
		b4 = at
		bB = ap
		b5 = l
		bP = aC
		b6 = kl
		bH = ad
		b7 = i
		bQ = aN
		b8 = ae
		b9 = cz
		ca = au
		cb = ag
		cc = ah
		cd = ai
		ce = an
		bR = ao
		cf = aj
		cg = ak
		g7 = df
		g8 = cV
		goto Y
	}
	LK = *(*int32)(unsafe.Add(a, uint32(c)+492))
	if fT != 0 {
		goto k5
	}
	yj = fU
k6:
	eD = LK
	km = kl
	FH = df
	FI = cV
	eE = yj
k7:
	kn = 0
	LL = base.B2i32(eD < kn)
	if eD < kn {
		goto k8
	}
	ym = 6912
k9:
	dn = c + 496 + ym
	o3 = dn
	nc = FH
	i6 = FI
la:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = 0
	LM = m.G0
	hA = LM - 16
	m.G0 = hA
	if i6 < 0 {
		eF = yn
		goto N
	}
	o4 = base.I32_wrap_i64(int64(uint64(i6)>>48)) & 32767
	if uint32(o4) < 16383 {
		eF = yn
		goto N
	}
	if uint32(o4-16415) < 4294967264 {
		eF = -1
		goto N
	}
	nd = i6&281474976710655 | 281474976710656
	hB = 16495 - o4
	if hB&64 != 0 {
		goto lb
	}
	if hB == 0 {
		sE = nc
		sF = nd
		goto at
	}
	FJ = base.I64_extend_i32_u(hB)
	sE = nd<<(uint(base.I64_extend_i32_u(64-hB))%64) | int64(uint64(nc)>>(uint(FJ)%64))
	sF = int64(uint64(nd) >> (uint(FJ) % 64))
at:
	*(*int64)(unsafe.Add(a, uint32(hA))) = sE
	*(*int64)(unsafe.Add(a, uint32(hA)+8)) = sF
	LN = *(*int32)(unsafe.Add(a, uint32(hA)))
	eF = LN
N:
	yo = 16
	m.G0 = hA + yo
	*(*int32)(unsafe.Add(a, uint32(o3))) = eF
	LO = m.G0
	fV = LO - yo
	m.G0 = fV
	yp = c + 304
	if eF != 0 {
		goto lc
	}
	FM = 0
	FN = 0
ld:
	*(*int64)(unsafe.Add(a, uint32(yp))) = FN
	*(*int64)(unsafe.Add(a, uint32(yp)+8)) = FM
	o5 = 16
	m.G0 = fV + o5
	yr = c + 288
	SS = *(*int64)(unsafe.Add(a, uint32(c)+304))
	ST = *(*int64)(unsafe.Add(a, uint32(c)+312))
	LP = m.G0
	hD = LP - o5
	m.G0 = hD
	m.StepsLeft = b - 1
	Fn9757(m, hD, nc, i6, SS, ST^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	SU = *(*int64)(unsafe.Add(a, uint32(hD)+8))
	SV = *(*int64)(unsafe.Add(a, uint32(hD)))
	*(*int64)(unsafe.Add(a, uint32(yr))) = SV
	*(*int64)(unsafe.Add(a, uint32(yr)+8)) = SU
	m.G0 = hD + o5
	SW = *(*int64)(unsafe.Add(a, uint32(c)+288))
	SX = *(*int64)(unsafe.Add(a, uint32(c)+296))
	m.StepsLeft = b - 1
	Fn9760(m, c+272, SW, SX, 4619810130798575616)
	a = m.M
	b = m.StepsLeft
	o6 = o3 + 4
	dA = *(*int64)(unsafe.Add(a, uint32(c)+272))
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	cG = 0
	sI = c0 & 9223372036854775807
	FO = 9223090561878065152
	if sI == FO {
		goto le
	}
	ys = base.B2i32(uint64(FO) < uint64(sI))
lf:
	if ys != 0 {
		yv = 1
		goto lg
	}
	if dA|cG|(sI|0) == 0 {
		goto lh
	}
	if 0 <= c0&cG {
		goto li
	}
	if c0 == cG {
		goto lj
	}
	yu = base.B2i32(cG < c0)
lk:
	if yu != 0 {
		goto ll
	}
	yv = base.B2i32(dA^cG|(c0^cG) != 0)
lg:
	hE = yv
u:
	if hE != 0 {
		o3 = o6
		nc = dA
		i6 = c0
		goto la
	}
	if eD <= 0 {
		goto lm
	}
	o7 = o6
	o8 = eD
	fW = dn
	FP = dA
	FQ = c0
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yw = 29
	if uint32(yw) <= uint32(o8) {
		goto lo
	}
	o9 = o8
lp:
	yx = o7 - 4
	if uint32(yx) < uint32(fW) {
		hF = fW
		nf = FP
		ng = FQ
		goto au
	}
	ko = yx
	FR = 0
lq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SY = int64(*(*uint32)(unsafe.Add(a, uint32(ko))))
	i7 = FR + SY<<(uint(base.I64_extend_i32_u(o9))%64)
	FS = 1000000000
	i8 = base.I64_div_u_s(i7, FS)
	SZ = i7 - i8*FS
	*(*uint32)(unsafe.Add(a, uint32(ko))) = uint32(SZ)
	yy = ko - 4
	if uint32(fW) <= uint32(yy) {
		ko = yy
		FR = i8
		goto lq
	}
	if uint64(i7) < 1000000000 {
		hF = fW
		nf = i8
		ng = i7
		goto au
	}
	yz = fW - 4
	*(*uint32)(unsafe.Add(a, uint32(yz))) = uint32(i8)
	hF = yz
	nf = i8
	ng = i7
au:
	hG = o7
lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hF) < uint32(hG) {
		goto ls
	}
lt:
	LR = *(*int32)(unsafe.Add(a, uint32(c)+492))
	kp = LR - o9
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = kp
	if 0 < kp {
		o7 = hG
		o8 = kp
		fW = hF
		FP = nf
		FQ = ng
		goto ln
	}
	pa = hG
	pb = kp
	pc = hF
	sJ = nf
	sK = ng
lu:
	if pb < 0 {
		goto lv
	}
	dL = pa
	c7 = pc
lw:
	if uint32(dL) <= uint32(c7) {
		fY = 0
		goto av
	}
	yL = (dn - c7) >> 2 * 9
	yM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(yM) < 10 {
		fY = yL
		goto av
	}
	yN = 10
	yO = yL
lx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yP = yO + 1
	yQ = yN * 10
	if uint32(yQ) <= uint32(yM) {
		yN = yQ
		yO = yP
		goto lx
	}
	fY = yP
av:
	if km != 102 {
		goto ly
	}
	yR = 0
lz:
	yS = base.B2i32(km == 103)
	yT = eE - yR - yS&base.B2i32(eE != 0)
	yU = 9
	if yT < (dL-dn)>>2*yU-yU {
		goto lA
	}
	ps = dL
	hK = c7
	cA = fY
	FZ = sJ
	F0 = sK
lB:
	eI = ps
	hL = ps - dn
lC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pt = base.B2i32(uint32(eI) <= uint32(hK))
	if uint32(eI) <= uint32(hK) {
		goto lD
	}
	zv = 4
	zw = eI - zv
	LZ = *(*int32)(unsafe.Add(a, uint32(zw)))
	if LZ == 0 {
		eI = zw
		hL = hL - zv
		goto lC
	}
lD:
	if yS == 0 {
		goto lE
	}
	zx = -1
	if eE != 0 {
		goto lF
	}
	pu = 1
lG:
	zy = base.B2i32(cA < pu) & base.B2i32(-5 < cA)
	if zy != 0 {
		goto lH
	}
	zz = zx
lI:
	hM = pu + zz
	if zy != 0 {
		goto lJ
	}
	zA = -2
lK:
	kx = ap + zA
	zB = n & 8
	if zB != 0 {
		ky = hL
		hP = pt
		eJ = hM
		hQ = zB
		f1 = kx
		goto O
	}
	zC = -9
	if uint32(eI) <= uint32(hK) {
		hN = zC
		hO = pt
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(eI-4)))
	if f0 == 0 {
		hN = zC
		hO = f0
		goto P
	}
	zD = 0
	L0 = base.I32_rem_u_s(f0, int32(10))
	if L0 != 0 {
		hN = zD
		hO = f0
		goto P
	}
	zE = zD
	zF = 10
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zG = zE - 1
	zH = zF * 10
	L2 = base.I32_rem_u_s(f0, zH)
	if L2 == 0 {
		zE = zG
		zF = zH
		goto lL
	}
	hN = zG
	hO = f0
P:
	zI = hL >> 2 * 9
	pv = base.B2i32(kx&-33 != 70)
	if pv == 0 {
		goto lM
	}
	py = 0
	zL = hN + (zI + cA) - 9
	if py < zL {
		goto lN
	}
	pz = py
lO:
	if hM < pz {
		goto lP
	}
	zM = pz
lQ:
	ky = pv
	hP = hO
	eJ = zM
	hQ = py
	f1 = kx
O:
	pA = eJ | hQ
	if pA != 0 {
		goto lR
	}
	zN = 2147483646
lS:
	if zN < eJ {
		bT = c
		bU = g
		goto c
	}
	zO = 0
	pB = eJ + base.B2i32(pA != zO) + 1
	zP = base.B2i32(f1&-33 != 70)
	if zP == zO {
		goto lT
	}
	if cA == 0 {
		goto lU
	}
	zS = cA >> 31
	kz = cA ^ zS - zS
	zT = ad
	zU = ad
lV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zV = 1
	pC = zT - zV
	zW = 10
	pD = base.I32_div_u_s(kz, zW)
	L6 = kz - pD*zW | 48
	*(*uint8)(unsafe.Add(a, uint32(pC))) = uint8(L6)
	zX = zU - zV
	if 9 < uint32(kz) {
		kz = pD
		zT = pC
		zU = zX
		goto lV
	}
	pE = pC
	hR = zX
	zY = pD
lW:
	if 1 < ad-hR {
		kA = pE
		pH = hR
		goto aw
	}
	pF = ak - hR + pE
	pG = hR - c - 446
	zZ = base.B2i32(pG == 0)
	if pG == 0 {
		kA = pF
		pH = zZ
		goto aw
	}
	base.MemoryFill(m, pF, int32(48), pG)
	kA = pF
	pH = zZ
aw:
	pI = kA - 2
	*(*uint8)(unsafe.Add(a, uint32(pI))) = uint8(f1)
	if cA < 0 {
		goto lX
	}
	z0 = 43
lY:
	*(*uint8)(unsafe.Add(a, uint32(kA-1))) = uint8(z0)
	z1 = ad - pI
	if pB^2147483647 < z1 {
		bT = c
		bU = g
		goto c
	}
	z2 = z1
	z3 = pH
	z4 = zY
	z5 = pI
lZ:
	kB = z2 + pB
	L9 = base.B2i32(aC^2147483647 < kB)
	if aC^2147483647 < kB {
		bT = c
		bU = g
		goto c
	}
	kC = kB
	pJ = L9
	kD = z3
	kE = z4
	cX = hK
	bX = eJ
	dM = cA
	bY = n & 73728
	bN = eI
	bF = dn
	ba = kB + aC
	cB = hQ
	cC = f1
	cm = pA
	cD = z5
	cn = zP
	cI = FZ
	cJ = F0
	goto cs
kV:
	FD = 0
	m.StepsLeft = b - 1
	LG = Fn9758(m, bV, bJ, FD, FD)
	a = m.M
	b = m.StepsLeft
	if LG != 0 {
		m.StepsLeft = b - 1
		Fn9760(m, dK, bV, bJ, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		SK = *(*int64)(unsafe.Add(a, uint32(dK)))
		SL = *(*int64)(unsafe.Add(a, uint32(dK)+8))
		m.StepsLeft = b - 1
		Fn9683(m, dK+16, SK, SL, hy)
		a = m.M
		b = m.StepsLeft
		SM = *(*int64)(unsafe.Add(a, uint32(dK)+24))
		SN = *(*int64)(unsafe.Add(a, uint32(dK)+16))
		LH = *(*int32)(unsafe.Add(a, uint32(hy)))
		*(*int32)(unsafe.Add(a, uint32(hy))) = LH - 120
		na = SN
		nb = SM
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	na = bV
	nb = bJ
	goto M
l0:
	m.StepsLeft = b - 1
	Fn9760(m, c+320, df, cV, 4619285842798575616)
	a = m.M
	b = m.StepsLeft
	yk = o2 - 29
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = yk
	SO = *(*int64)(unsafe.Add(a, uint32(c)+328))
	SP = *(*int64)(unsafe.Add(a, uint32(c)+320))
	if fT != 0 {
		goto l1
	}
	yl = fU
l2:
	eD = yk
	km = kk
	FH = SP
	FI = SO
	eE = yl
	goto k7
kW:
	yf = base.B2i32(df != cF)
	goto kX
kZ:
	hz = 0
	goto t
k0:
	if cV == cF {
		goto l3
	}
	yg = base.B2i32(cV < cF)
l4:
	if yg != 0 {
		goto l5
	}
	hz = base.B2i32(df^cF|(cV^cF) != 0)
	goto t
l3:
	yg = base.B2i32(uint64(df) < uint64(cF))
	goto l4
l5:
	hz = -1
	goto t
k1:
	yh = base.B2i32(uint64(cF) < uint64(df))
	goto k2
k3:
	hz = -1
	goto t
k4:
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+492))
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = o2 - 1
	kk = ap | 32
	LI = base.B2i32(kk != 97)
	if kk != 97 {
		goto l0
	}
	as = d
	bZ = af
	b0 = h
	b1 = k
	b2 = j
	ri = o2
	rj = fT
	rk = LI
	e = c
	cp = fU
	rl = kh
	rm = ki
	rn = kj
	b3 = am
	fj = n
	aK = f
	ro = aB
	rp = aH
	rq = av
	bO = g
	b4 = at
	bB = ap
	b5 = l
	bP = aC
	b6 = kk
	bH = ad
	b7 = i
	bQ = aN
	b8 = ae
	b9 = cz
	ca = au
	cb = ag
	cc = ah
	cd = ai
	ce = an
	bR = ao
	cf = aj
	cg = ak
	g7 = df
	g8 = cV
	goto Y
k5:
	yj = 6
	goto k6
l1:
	yl = 6
	goto l2
k8:
	ym = kn
	goto k9
lb:
	sE = int64(uint64(nd) >> (uint(base.I64_extend_i32_u(hB+-64)) % 64))
	sF = 0
	goto at
lc:
	ne = base.I64_extend_i32_u(eF)
	FK = 0
	yq = base.I32_clz(eF)
	hC = 112 - (yq ^ 31)
	if hC&64 != 0 {
		goto l6
	}
	if hC == 0 {
		sG = ne
		sH = FK
		goto ax
	}
	FL = base.I64_extend_i32_u(hC)
	sG = ne << (uint(FL) % 64)
	sH = FK<<(uint(FL)%64) | int64(uint64(ne)>>(uint(base.I64_extend_i32_u(64-hC))%64))
ax:
	*(*int64)(unsafe.Add(a, uint32(fV))) = sG
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = sH
	SQ = *(*int64)(unsafe.Add(a, uint32(fV)+8))
	SR = *(*int64)(unsafe.Add(a, uint32(fV)))
	FM = SQ ^ 281474976710656 + base.I64_extend_i32_u(16414-yq)<<48
	FN = SR
	goto ld
l6:
	sG = 0
	sH = ne << (uint(base.I64_extend_i32_u(hC+-64)) % 64)
	goto ax
le:
	ys = base.B2i32(dA != cG)
	goto lf
lh:
	hE = 0
	goto u
li:
	if c0 == cG {
		goto l7
	}
	yt = base.B2i32(c0 < cG)
l8:
	if yt != 0 {
		goto l9
	}
	hE = base.B2i32(dA^cG|(c0^cG) != 0)
	goto u
l7:
	yt = base.B2i32(uint64(dA) < uint64(cG))
	goto l8
l9:
	hE = -1
	goto u
lj:
	yu = base.B2i32(uint64(cG) < uint64(dA))
	goto lk
ll:
	hE = -1
	goto u
lm:
	pa = o6
	pb = eD
	pc = dn
	sJ = dA
	sK = c0
	goto lu
lo:
	o9 = yw
	goto lp
ls:
	yA = hG - 4
	LQ = *(*int32)(unsafe.Add(a, uint32(yA)))
	if LQ == 0 {
		hG = yA
		goto lr
	}
	goto lt
lv:
	LS = base.I32_div_u_s(eE+45, int32(9))
	yB = LS + 1
	eG = pa
	yC = pb
	fX = pc
ma:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yD = 0 - yC
	yE = 9
	if uint32(yD) < uint32(yE) {
		goto mb
	}
	hH = yE
mc:
	if uint32(eG) <= uint32(fX) {
		goto md
	}
	yG = -1
	kq = fX
	yH = 0
me:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yI = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = int32(uint32(yI)>>(uint(hH)%32)) + yH
	pd = int32(base.Ui32(int32(1000000000))>>(uint(hH)%32)) * (yI & int32(int64(yG<<(uint(hH)%32))^int64(yG)))
	yJ = kq + 4
	if uint32(yJ) < uint32(eG) {
		kq = yJ
		yH = pd
		goto me
	}
	LU = *(*int32)(unsafe.Add(a, uint32(fX)))
	if LU != 0 {
		goto mf
	}
	pe = 4
mg:
	if pd == 0 {
		kr = eG
		pf = pe
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = pd
	kr = eG + 4
	pf = pe
ay:
	LV = *(*int32)(unsafe.Add(a, uint32(c)+492))
	pg = hH + LV
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = pg
	ph = pf + fX
	if km == 102 {
		goto mh
	}
	pi = ph
mi:
	yK = 2
	if yB < (kr-pi)>>(uint(yK)%32) {
		goto mj
	}
	pj = kr
mk:
	if pg < 0 {
		eG = pj
		yC = pg
		fX = ph
		goto ma
	}
	dL = pj
	c7 = ph
	goto lw
mb:
	hH = yD
	goto mc
md:
	LT = *(*int32)(unsafe.Add(a, uint32(fX)))
	if LT != 0 {
		goto ml
	}
	yF = 4
mm:
	kr = eG
	pf = yF
	goto ay
ml:
	yF = 0
	goto mm
mf:
	pe = 0
	goto mg
mh:
	pi = dn
	goto mi
mj:
	pj = pi + yB<<(uint(yK)%32)
	goto mk
ly:
	yR = fY
	goto lz
lA:
	if eD < kn {
		goto mn
	}
	pk = -58620
mo:
	yV = yT + 147456
	yW = 9
	yX = base.I32_div_s(yV, yW)
	yY = yX << 2
	do = pk + (c + 496) + yY
	pl = 10
	pm = yV - yX*yW
	if 7 < pm {
		eH = pl
		goto az
	}
	yZ = 8 - pm
	y0 = 7
	y1 = yZ & y0
	if uint32(y0) <= uint32(pm-1) {
		goto mp
	}
	y5 = pl
mq:
	y6 = y5
	y7 = y1
mr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y8 = y6 * 10
	y9 = y7 - 1
	if y9 != 0 {
		y6 = y8
		y7 = y9
		goto mr
	}
	eH = y8
az:
	po = *(*int32)(unsafe.Add(a, uint32(do)))
	za = base.I32_div_u_s(po, eH)
	ks = po - za*eH
	zb = do + 4
	if base.B2i32(ks == 0)&base.B2i32(zb == dL) != 0 {
		ku = c7
		kv = fY
		kw = do
		ni = sJ
		nj = sK
		goto Q
	}
	if za&1 == 0 {
		goto ms
	}
mt:
	i9 = 4643211215818981376
	cH = 1
R:
	FT = 4611545280939032576
	if dL == zb {
		goto mu
	}
	FU = FT
mv:
	zc = int32(uint32(eH) >> 1)
	if zc != ks {
		goto mw
	}
	FV = FU
mx:
	if uint32(ks) < uint32(zc) {
		goto my
	}
	nh = FV
mz:
	if cz != 0 {
		cs = i9
		sN = nh
		goto aA
	}
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if LX != 45 {
		cs = i9
		sN = nh
		goto aA
	}
	cs = -4580160821035794432
	sN = nh | int64(-9223372036854775807-1)
aA:
	zd = po - ks
	*(*int32)(unsafe.Add(a, uint32(do))) = zd
	FW = 0
	m.StepsLeft = b - 1
	Fn9757(m, c+256, cH, cs, FW, sN)
	a = m.M
	b = m.StepsLeft
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	ek = *(*int64)(unsafe.Add(a, uint32(c)+264))
	ze = 1
	sO = ek & 9223372036854775807
	FX = 9223090561878065152
	if sO == FX {
		goto mA
	}
	zf = base.B2i32(uint64(FX) < uint64(sO))
mB:
	if zf != 0 {
		pp = ze
		goto aB
	}
	sP = cs & 9223372036854775807
	FY = 9223090561878065152
	if sP == FY {
		goto mC
	}
	zg = base.B2i32(uint64(FY) < uint64(sP))
mD:
	if zg != 0 {
		pp = ze
		goto aB
	}
	if g4|cH|(sO|sP) == 0 {
		goto mE
	}
	if 0 <= ek&cs {
		goto mF
	}
	if ek == cs {
		goto mG
	}
	zi = base.B2i32(cs < ek)
mH:
	if zi != 0 {
		goto mI
	}
	pp = base.B2i32(g4^cH|(ek^cs) != 0)
aB:
	hI = pp
v:
	if hI == 0 {
		ku = c7
		kv = fY
		kw = do
		ni = cs
		nj = cH
		goto Q
	}
	zj = eH + zd
	*(*int32)(unsafe.Add(a, uint32(do))) = zj
	if 1000000000 <= uint32(zj) {
		goto mJ
	}
	hJ = c7
	pr = do
mK:
	zn = (dn - hJ) >> 2 * 9
	zo = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if uint32(zo) < 10 {
		ku = hJ
		kv = zn
		kw = pr
		ni = cs
		nj = cH
		goto Q
	}
	zp = 10
	zq = zn
mL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zr = zq + 1
	zs = zp * 10
	if uint32(zs) <= uint32(zo) {
		zp = zs
		zq = zr
		goto mL
	}
	ku = hJ
	kv = zr
	kw = pr
	ni = cs
	nj = cH
Q:
	zt = kw + 4
	if uint32(zt) < uint32(dL) {
		goto mM
	}
	zu = dL
mN:
	ps = zu
	hK = ku
	cA = kv
	FZ = ni
	F0 = nj
	goto lB
mn:
	pk = -65532
	goto mo
mp:
	y2 = pl
	y3 = yZ & -8
mO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = y2 * 100000000
	y4 = y3 - 8
	if y4 != 0 {
		y2 = pn
		y3 = y4
		goto mO
	}
	if y1 == 0 {
		eH = pn
		goto az
	}
	y5 = pn
	goto mq
ms:
	sL = 4643211215818981376
	sM = 0
	if eH != 1000000000 {
		i9 = sL
		cH = sM
		goto R
	}
	if uint32(do) <= uint32(c7) {
		i9 = sL
		cH = sM
		goto R
	}
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(do-4))))
	if LW&1 == 0 {
		i9 = sL
		cH = sM
		goto R
	}
	goto mt
mu:
	FU = 4611404543450677248
	goto mv
mw:
	FV = FT
	goto mx
my:
	nh = 4611123068473966592
	goto mz
mA:
	zf = base.B2i32(g4 != FW)
	goto mB
mC:
	zg = base.B2i32(cH != 0)
	goto mD
mE:
	hI = 0
	goto v
mF:
	if ek == cs {
		goto mP
	}
	zh = base.B2i32(ek < cs)
mQ:
	if zh != 0 {
		goto mR
	}
	hI = base.B2i32(g4^cH|(ek^cs) != 0)
	goto v
mP:
	zh = base.B2i32(uint64(g4) < uint64(cH))
	goto mQ
mR:
	hI = -1
	goto v
mG:
	zi = base.B2i32(uint64(cH) < uint64(g4))
	goto mH
mI:
	hI = -1
	goto v
mJ:
	fZ = ah + (pk + yY)
	kt = c7
mS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(fZ+4))) = 0
	if uint32(fZ) < uint32(kt) {
		goto mT
	}
	pq = kt
mU:
	LY = *(*int32)(unsafe.Add(a, uint32(fZ)))
	zl = LY + 1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = zl
	zm = fZ - 4
	if 999999999 < uint32(zl) {
		fZ = zm
		kt = pq
		goto mS
	}
	hJ = pq
	pr = zm + 4
	goto mK
mT:
	zk = kt - 4
	*(*int32)(unsafe.Add(a, uint32(zk))) = 0
	pq = zk
	goto mU
mM:
	zu = zt
	goto mN
lE:
	ky = hL
	hP = pt
	eJ = eE
	hQ = n & 8
	f1 = ap
	goto O
lF:
	pu = eE
	goto lG
lH:
	zz = cA ^ zx
	goto lI
lJ:
	zA = -1
	goto lK
lM:
	pw = 0
	zJ = hN + zI - 9
	if pw < zJ {
		goto mV
	}
	px = pw
mW:
	if hM < px {
		goto mX
	}
	zK = px
mY:
	ky = pv
	hP = hO
	eJ = zK
	hQ = pw
	f1 = kx
	goto O
mV:
	px = zJ
	goto mW
mX:
	zK = hM
	goto mY
lN:
	pz = zL
	goto lO
lP:
	zM = hM
	goto lQ
lR:
	zN = 2147483645
	goto lS
lT:
	if pB^2147483647 < cA {
		bT = c
		bU = g
		goto c
	}
	zQ = 0
	if zQ < cA {
		goto mZ
	}
	zR = zQ
m0:
	z2 = zR
	z3 = ky
	z4 = hP
	z5 = cz
	goto lZ
mZ:
	zR = cA
	goto m0
lU:
	pE = ad
	hR = ad
	zY = hP
	goto lW
lX:
	z0 = 45
	goto lY
ct:
	if bY != 0 {
		eK = kC
		kN = pJ
		eL = kD
		eM = kE
		goto B
	}
	Mb = base.B2i32(f <= ba)
	if f <= ba {
		eK = kC
		kN = Mb
		eL = kD
		eM = kE
		goto B
	}
	kF = f - ba
	pK = 256
	Mc = base.B2i32(uint32(kF) < uint32(pK))
	if uint32(kF) < uint32(pK) {
		goto m1
	}
	kG = pK
m2:
	z6 = 0
	z7 = base.B2i32(kG == z6)
	if z7 == z6 {
		goto m3
	}
	z9 = z7
m4:
	pL = kF
	kH = Mc
	hS = kG
	hT = z9
	goto cu
m1:
	kG = kF
	goto m2
m3:
	z8 = c + 7872
	base.MemoryFill(m, z8, int32(32), kG)
	z9 = z8
	goto m4
cv:
	Aa = Md
	goto cw
cx:
	kI = pL
	Ab = kH
m5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Me = m.G1
	if Me == 0 {
		goto m6
	}
	kJ = Ab
m7:
	Mg = m.G1
	if Mg == 0 {
		goto m8
	}
	kK = kJ
m9:
	Mh = m.G1
	if base.B2i32(Mh == 0)|base.B2i32(am == 11) != 0 {
		goto na
	}
	Ac = kK
nb:
	Ad = Ac
nc:
	Mk = m.G1
	if Mk == 0 {
		goto nd
	}
	Af = kI
	Ag = Ad
ne:
	hU = Af
	Ah = Ag
	goto cy
m6:
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kJ = Mf & 32
	goto m7
m8:
	if kJ != 0 {
		Ad = kJ
		goto nc
	}
	kK = c + 7872
	goto m9
na:
	m.StepsLeft = b - 1
	Mi = Fn9714(m, kK, 256, d)
	a = m.M
	b = m.StepsLeft
	Mj = m.G1
	if Mj == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = kI
		u = kK
		v = hS
		w = c
		x = hT
		y = cX
		z = bX
		A = dM
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 11
		goto a
	}
	Ac = Mi
	goto nb
nd:
	kL = kI - 256
	Ae = base.B2i32(255 < uint32(kL))
	if 255 < uint32(kL) {
		kI = kL
		Ab = Ae
		goto m5
	}
	Af = kL
	Ag = Ae
	goto ne
cz:
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Ai = Mm & 32
	if Ai != 0 {
		eK = hU
		kN = Ai
		eL = hS
		eM = hT
		goto B
	}
	kM = c + 7872
	goto cA
cB:
	m.StepsLeft = b - 1
	Mo = Fn9714(m, kM, hU, d)
	a = m.M
	b = m.StepsLeft
	Mp = m.G1
	if Mp == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = hU
		u = kM
		v = hS
		w = c
		x = hT
		y = cX
		z = bX
		A = dM
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 12
		goto a
	}
	Aj = Mo
	goto cC
cD:
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hV = Mr & 32
	goto cE
cF:
	Ak = Ms
	goto cG
cH:
	Mt = m.G1
	if base.B2i32(Mt == 0)|base.B2i32(am == 13) != 0 {
		goto nf
	}
	Al = hV
ng:
	Am = Al
	goto cI
nf:
	m.StepsLeft = b - 1
	Mu = Fn9714(m, aN, aC, d)
	a = m.M
	b = m.StepsLeft
	Mv = m.G1
	if Mv == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = eK
		u = hV
		v = eL
		w = c
		x = eM
		y = cX
		z = bX
		A = dM
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 13
		goto a
	}
	Al = Mu
	goto ng
cJ:
	kO = Am
	goto cK
cL:
	if kO != 0 {
		hZ = eK
		h0 = kO
		h1 = eL
		h2 = eM
		goto C
	}
	My = base.B2i32(f <= ba)
	if f <= ba {
		hZ = eK
		h0 = My
		h1 = eL
		h2 = eM
		goto C
	}
	kP = f - ba
	pM = 256
	Mz = base.B2i32(uint32(kP) < uint32(pM))
	if uint32(kP) < uint32(pM) {
		goto nh
	}
	kQ = pM
ni:
	An = 0
	Ao = base.B2i32(kQ == An)
	if Ao == An {
		goto nj
	}
	Aq = Ao
nk:
	pN = kP
	kR = Mz
	hW = kQ
	hX = Aq
	goto cM
nh:
	kQ = kP
	goto ni
nj:
	Ap = c + 7872
	base.MemoryFill(m, Ap, int32(48), kQ)
	Aq = Ap
	goto nk
cN:
	Ar = MA
	goto cO
cP:
	kS = pN
	As = kR
nl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MB = m.G1
	if MB == 0 {
		goto nm
	}
	kT = As
nn:
	MD = m.G1
	if MD == 0 {
		goto no
	}
	kU = kT
np:
	ME = m.G1
	if base.B2i32(ME == 0)|base.B2i32(am == 14) != 0 {
		goto nq
	}
	At = kU
nr:
	Au = At
ns:
	MH = m.G1
	if MH == 0 {
		goto nt
	}
	Aw = kS
	Ax = Au
nu:
	hY = Aw
	Ay = Ax
	goto cQ
nm:
	MC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	kT = MC & 32
	goto nn
no:
	if kT != 0 {
		Au = kT
		goto ns
	}
	kU = c + 7872
	goto np
nq:
	m.StepsLeft = b - 1
	MF = Fn9714(m, kU, 256, d)
	a = m.M
	b = m.StepsLeft
	MG = m.G1
	if MG == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = kS
		u = kU
		v = hW
		w = c
		x = hX
		y = cX
		z = bX
		A = dM
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 14
		goto a
	}
	At = MF
	goto nr
nt:
	kV = kS - 256
	Av = base.B2i32(255 < uint32(kV))
	if 255 < uint32(kV) {
		kS = kV
		As = Av
		goto nl
	}
	Aw = kV
	Ax = Av
	goto nu
cR:
	MJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Az = MJ & 32
	if Az != 0 {
		hZ = hY
		h0 = Az
		h1 = hW
		h2 = hX
		goto C
	}
	kW = c + 7872
	goto cS
cT:
	m.StepsLeft = b - 1
	ML = Fn9714(m, kW, hY, d)
	a = m.M
	b = m.StepsLeft
	MM = m.G1
	if MM == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = hY
		u = kW
		v = hW
		w = c
		x = hX
		y = cX
		z = bX
		A = dM
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 15
		goto a
	}
	AA = ML
	goto cU
cV:
	if cn != 0 {
		bG = d
		dO = af
		dP = h
		dQ = k
		dR = j
		qO = hZ
		BD = h0
		qP = h1
		co = c
		qQ = h2
		cE = cX
		lf = bX
		qR = dM
		dS = am
		dT = bY
		dU = f
		gb = bN
		qS = bF
		dV = ba
		dW = g
		c8 = cB
		dX = cC
		dY = l
		dZ = aC
		d0 = cm
		dq = ad
		d1 = i
		d2 = aN
		c9 = ae
		da = cD
		d3 = cn
		dr = ag
		d4 = ah
		d5 = ai
		d6 = an
		d7 = ao
		d8 = aj
		d9 = ak
		el = cI
		em = cJ
		goto dy
	}
	MO = base.B2i32(uint32(bF) < uint32(cX))
	if uint32(bF) < uint32(cX) {
		goto nv
	}
	pO = cX
nw:
	AB = MO
	AC = pO
	dN = pO
	goto cW
nv:
	pO = bF
	goto nw
cY:
	AG = *(*int32)(unsafe.Add(a, uint32(eN)))
	if AG != 0 {
		goto nx
	}
	AL = 9
	if eN != dN {
		h4 = AL
		goto aC
	}
	AM = pP
	AN = AL
ny:
	MR = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(MR)
	h6 = ag
	h7 = AM
	h8 = AN
w:
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eO = h6
	k0 = MS & 32
	eP = h7
	eQ = h8
	goto cZ
aC:
	AO = h4 + aj
	pR = c + 448
	if uint32(pR) < uint32(AO) {
		goto nz
	}
	h5 = AO
nA:
	pS = h4 + pR - h5
	AP = base.B2i32(pS == 0)
	if pS == 0 {
		h6 = h5
		h7 = AP
		h8 = h4
		goto w
	}
	base.MemoryFill(m, h5, int32(48), pS)
	h6 = h5
	h7 = AP
	h8 = h4
	goto w
nx:
	kX = AG
	pQ = 8
nB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AH = 10
	AI = base.I32_div_u_s(kX, AH)
	MQ = kX - AI*AH | 48
	*(*uint8)(unsafe.Add(a, uint32(c+448+pQ))) = uint8(MQ)
	kY = pQ - 1
	if 9 < uint32(kX) {
		kX = AI
		pQ = kY
		goto nB
	}
	h3 = kY + 1
	AJ = h3 + (c + 448)
	kZ = base.B2i32(eN == dN)
	if kZ == 0 {
		goto nC
	}
	if kY != 8 {
		h6 = AJ
		h7 = kZ
		h8 = h3
		goto w
	}
	AM = kZ
	AN = h3
	goto ny
nC:
	AK = 2
	if kY+AK < AK {
		h6 = AJ
		h7 = kZ
		h8 = h3
		goto w
	}
	h4 = h3
	goto aC
nz:
	h5 = pR
	goto nA
c0:
	if k0 != 0 {
		AR = k0
		goto c4
	}
	k1 = ae - eO
	goto c1
c2:
	m.StepsLeft = b - 1
	MV = Fn9714(m, eO, k1, d)
	a = m.M
	b = m.StepsLeft
	MW = m.G1
	if MW == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = eO
		u = k1
		v = eP
		w = c
		x = eN
		y = eQ
		z = bX
		A = dN
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 16
		goto a
	}
	AQ = MV
	goto c3
c5:
	k2 = eN + 4
	AS = base.B2i32(uint32(k2) <= uint32(bF))
	if uint32(k2) <= uint32(bF) {
		AD = eO
		AE = AS
		pP = eP
		eN = k2
		AF = eQ
		goto cX
	}
	AT = AS
	f2 = k2
	goto c6
c7:
	k3 = AT
	goto c8
c9:
	if k3 != 0 {
		pV = k3
		goto V
	}
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	pT = M0 & 32
	if pT != 0 {
		pV = pT
		goto V
	}
	pU = pT
	goto da
db:
	AU = 1
	m.StepsLeft = b - 1
	M2 = Fn9714(m, 16955226, AU, d)
	a = m.M
	b = m.StepsLeft
	M3 = m.G1
	if M3 == AU {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = eO
		u = pU
		v = eP
		w = c
		x = f2
		y = eQ
		z = bX
		A = dN
		B = bY
		C = f
		D = bN
		E = bF
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 17
		goto a
	}
	AV = M2
	goto dc
dd:
	k4 = pV
	goto de
df:
	if k4 == 0 {
		goto nD
	}
	pW = base.B2i32(uint32(f2) < uint32(bN))
	if pW == 0 {
		goto nE
	}
	AW = pW
	goto dg
nD:
	eR = bX
	k7 = k4
	f3 = eP
	f4 = f2
	f5 = eQ
	f6 = bX
	f7 = dN
	f8 = bF
	goto D
nE:
	eR = bX
	k7 = pW
	f3 = eP
	f4 = f2
	f5 = eQ
	f6 = bX
	f7 = dN
	f8 = bF
	goto D
di:
	A1 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if A1 == 0 {
		goto nF
	}
	ia = A1
	A2 = ae
	A3 = ae
nG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A4 = 1
	ib = A2 - A4
	A5 = 10
	pZ = base.I32_div_u_s(ia, A5)
	p0 = ia - pZ*A5 | 48
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(p0)
	p1 = A3 - A4
	A6 = base.B2i32(9 < uint32(ia))
	if 9 < uint32(ia) {
		ia = pZ
		A2 = ib
		A3 = p1
		goto nG
	}
	if uint32(ib) <= uint32(c+448) {
		p6 = ib
		p7 = pZ
		p8 = p1
		p9 = A6
		qa = p0
		goto aD
	}
	A7 = ib
	ic = p1
	p2 = A6
	p3 = p0
nH:
	A8 = c + 448
	p4 = A8 + A7 - ic
	p5 = ic - A8
	A9 = base.B2i32(p5 == 0)
	if p5 == 0 {
		p6 = p4
		p7 = A9
		p8 = ic
		p9 = p2
		qa = p3
		goto aD
	}
	base.MemoryFill(m, p4, int32(48), p5)
	p6 = p4
	p7 = A9
	p8 = ic
	p9 = p2
	qa = p3
aD:
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k5 = M7 & 32
	id = p6
	ie = p7
	ig = p8
	ih = p9
	ii = qa
	goto dj
nF:
	A7 = ae
	ic = ae
	p2 = pX
	p3 = pY
	goto nH
dk:
	if k5 != 0 {
		Bd = k5
		Be = id
		goto do
	}
	Ba = 9
	if uint32(Ba) <= uint32(dp) {
		goto nI
	}
	Bb = dp
nJ:
	k6 = Bb
	goto dl
nI:
	Bb = Ba
	goto nJ
dm:
	m.StepsLeft = b - 1
	Na = Fn9714(m, id, k6, d)
	a = m.M
	b = m.StepsLeft
	Nb = m.G1
	if Nb == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = k6
		u = id
		v = ie
		w = c
		x = h9
		y = ig
		z = dp
		A = ih
		B = bY
		C = f
		D = bN
		E = ii
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 18
		goto a
	}
	Bc = Na
	goto dn
dp:
	ij = dp - 9
	ik = h9 + 4
	Nd = base.B2i32(uint32(bN) <= uint32(ik))
	if uint32(bN) <= uint32(ik) {
		eR = ij
		k7 = Nd
		f3 = ie
		f4 = ik
		f5 = ig
		f6 = dp
		f7 = ih
		f8 = ii
		goto D
	}
	Bf = base.B2i32(9 < dp)
	if 9 < dp {
		AX = ij
		AY = Bf
		AZ = ie
		h9 = ik
		A0 = ig
		dp = ij
		pX = ih
		pY = ii
		goto dh
	}
	Bg = ij
	Bh = Bf
	Bi = ik
	Bj = ij
	goto dq
dr:
	eS = k7
	goto ds
dt:
	Bk = 48
	qb = 0
	Ng = m.G1
	if Ng == 2 {
		goto nK
	}
	f9 = d
	k8 = 9
	Bl = qb
nL:
	No = m.G1
	if No == 2 {
		goto nM
	}
	qd = qb
nN:
	Nv = m.G1
	if Nv == 0 {
		goto nO
	}
	ga = Bl
	Bn = qb
nP:
	Nx = m.G1
	if Nx == 0 {
		goto nQ
	}
	Bo = eS
	qg = k8
nR:
	Nz = m.G1
	if Bo != 0 {
		goto nS
	}
	Bp = 1
nT:
	if Bp != 0 {
		goto nU
	}
	qi = qg
nV:
	NI = m.G1
	if NI == 0 {
		goto nW
	}
nX:
	NK = m.G1
	if base.B2i32(NK == 0)|base.B2i32(qd == 1) != 0 {
		goto nY
	}
S:
	NN = m.G1
	if NN == 0 {
		goto nZ
	}
aE:
	NX = m.G1
	if NX == 1 {
		o = d
		p = af
		q = h
		r = k
		s = j
		t = eR
		u = eS
		v = f3
		w = c
		x = f4
		y = f5
		z = f6
		A = f7
		B = bY
		C = f
		D = bN
		E = f8
		F = ba
		G = g
		H = cB
		I = cC
		J = l
		K = aC
		L = cm
		N = ad
		O = i
		P = aN
		Q = ae
		R = cD
		S = cn
		T = ag
		U = ah
		V = ai
		W = an
		X = ao
		Y = aj
		Z = ak
		ab = cI
		ac = cJ
		aa = 19
		goto a
	}
	goto du
nK:
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj - 12
	Nk = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(Nk)))
	Nl = *(*int32)(unsafe.Add(a, uint32(qc)))
	Nm = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	Nn = *(*int32)(unsafe.Add(a, uint32(qc)+8))
	f9 = Nl
	k8 = Nm
	Bl = Nn
	goto nL
aF:
	NO = m.G2
	NP = *(*int32)(unsafe.Add(a, uint32(NO)))
	*(*int32)(unsafe.Add(a, uint32(NP))) = Bx
	NQ = m.G2
	NR = m.G2
	NS = *(*int32)(unsafe.Add(a, uint32(NR)))
	*(*int32)(unsafe.Add(a, uint32(NQ))) = NS + 4
	NT = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(NT)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = f9
	*(*int32)(unsafe.Add(a, uint32(qj)+4)) = Bw
	*(*int32)(unsafe.Add(a, uint32(qj)+8)) = ga
	NU = m.G2
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	*(*int32)(unsafe.Add(a, uint32(NU))) = NW + 12
	goto aE
nM:
	Np = m.G2
	Nq = m.G2
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)))
	*(*int32)(unsafe.Add(a, uint32(Np))) = Nr - 4
	Ns = m.G2
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)))
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)))
	qd = Nu
	goto nN
nO:
	Nw = m.G0
	Bm = Nw - 256
	m.G0 = Bm
	ga = Bm
	Bn = base.B2i32(eS <= k8)
	goto nP
nQ:
	if Bn != 0 {
		goto S
	}
	k9 = eS - k8
	qe = 256
	Ny = base.B2i32(uint32(k9) < uint32(qe))
	if uint32(k9) < uint32(qe) {
		goto n0
	}
	qf = qe
n1:
	if qf != 0 {
		goto n2
	}
n3:
	Bo = Ny
	qg = k9
	goto nR
n0:
	qf = k9
	goto n1
n2:
	base.MemoryFill(m, ga, Bk, qf)
	goto n3
nS:
	Bp = Nz
	goto nT
nU:
	Bq = Bk
	la = qg
n4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NA = m.G1
	NB = m.G1
	if NB != 0 {
		goto n5
	}
	NC = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	Br = NC & 32
n6:
	if Br != 0 {
		goto n7
	}
	Bs = 1
n8:
	qh = 0
	ND = m.G1
	if base.B2i32(ND == qh)|base.B2i32(qd == qh) != 0 {
		goto n9
	}
	Bt = qh
oa:
	if Bt != 0 {
		goto ob
	}
oc:
	NG = m.G1
	if NG == 0 {
		goto od
	}
	Bu = la
oe:
	qi = Bu
	goto nV
n5:
	Br = Bq
	goto n6
n7:
	Bs = NA
	goto n8
n9:
	Bt = Bs
	goto oa
ob:
	m.StepsLeft = b - 1
	NE = Fn9714(m, ga, 256, f9)
	a = m.M
	b = m.StepsLeft
	NF = m.G1
	if NF == 1 {
		Bw = la
		Bx = 0
		goto aF
	}
	goto oc
od:
	lb = la - 256
	NH = base.B2i32(255 < uint32(lb))
	if 255 < uint32(lb) {
		Bq = NH
		la = lb
		goto n4
	}
	Bu = lb
	goto oe
nW:
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if NJ&32 != 0 {
		goto S
	}
	goto nX
nY:
	m.StepsLeft = b - 1
	NL = Fn9714(m, ga, qi, f9)
	a = m.M
	b = m.StepsLeft
	Bv = 1
	NM = m.G1
	if NM == Bv {
		Bw = qi
		Bx = Bv
		goto aF
	}
	goto S
nZ:
	m.G0 = ga + 256
	goto aE
dv:
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	m3 = c
	m4 = g
	goto K
dx:
	aq = qk
	bb = ql
	bc = qm
	bd = qn
	be = qo
	fo = le
	bI = qp
	gU = qq
	aw = qr
	gV = lc
	ef = qs
	cr = 0
	cj = lc
	bf = qt
	eg = ld
	aI = qu
	fp = ld
	cR = 16782981
	gW = qv
	aU = qw
	eh = qx
	bg = qy
	bh = le
	bi = qz
	bj = qA
	bk = qB
	bl = qC
	bm = qD
	bn = qE
	bo = qF
	bp = qG
	bq = qH
	br = qI
	bs = qJ
	bt = qK
	bu = qL
	bv = qM
	bw = qN
	by = sQ
	bz = sR
	goto i
dz:
	lg = BD
	goto dA
dB:
	if lg != 0 {
		gc = qO
		q5 = lg
		gd = qP
		ge = qQ
		fh = lf
		gf = qR
		gg = gb
		gh = qS
		goto X
	}
	BE = cE + 4
	N3 = base.B2i32(uint32(cE) < uint32(gb))
	if uint32(cE) < uint32(gb) {
		goto of
	}
	BF = BE
og:
	BG = BE
	BH = N3
	BI = cE
	ea = BF
	goto dC
of:
	BF = gb
	goto og
dE:
	BL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if BL != 0 {
		goto oh
	}
	N6 = 48
	*(*uint8)(unsafe.Add(a, uint32(co)+456)) = uint8(N6)
	BP = dr
	BQ = qT
	BR = qU
	BS = qV
oi:
	qZ = base.B2i32(eb == cE)
	ds = BP
	li = BQ
	ff = BR
	fg = BS
	goto dF
oh:
	lh = BL
	BM = c9
oj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qW = BM - 1
	qX = 10
	BN = base.I32_div_u_s(lh, qX)
	BO = lh - BN*qX | 48
	*(*uint8)(unsafe.Add(a, uint32(qW))) = uint8(BO)
	qY = base.B2i32(uint32(lh) < uint32(qX))
	N5 = base.B2i32(qY == 0)
	if qY == 0 {
		lh = BN
		BM = qW
		goto oj
	}
	BP = qW
	BQ = N5
	BR = qY
	BS = BO
	goto oi
dG:
	if qZ != 0 {
		N9 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
		il = N9 & 32
		goto dH
	}
	N8 = base.B2i32(uint32(ds) <= uint32(co+448))
	if uint32(ds) <= uint32(co+448) {
		im = N8
		dt = ds
		goto n
	}
	q0 = ds - (co + 448)
	if q0 != 0 {
		goto ok
	}
ol:
	im = q0
	dt = co + 448
	goto n
ok:
	base.MemoryFill(m, co+448, int32(48), q0)
	goto ol
dI:
	BT = Oa
	goto dJ
dK:
	Ob = m.G1
	if base.B2i32(Ob == 0)|base.B2i32(dS == 20) != 0 {
		goto om
	}
	BV = il
on:
	BW = BV
	goto dL
om:
	BU = 1
	m.StepsLeft = b - 1
	Oc = Fn9714(m, ds, BU, bG)
	a = m.M
	b = m.StepsLeft
	Od = m.G1
	if Od == BU {
		o = bG
		p = dO
		q = dP
		r = dQ
		s = dR
		t = il
		u = ds
		v = li
		w = co
		x = eb
		y = cE
		z = db
		A = ff
		B = dT
		C = dU
		D = ea
		E = fg
		F = dV
		G = dW
		H = c8
		I = dX
		J = dY
		K = dZ
		L = d0
		N = dq
		O = d1
		P = d2
		Q = c9
		R = da
		S = d3
		T = dr
		U = d4
		V = d5
		W = d6
		X = d7
		Y = d8
		Z = d9
		ab = el
		ac = em
		aa = 20
		goto a
	}
	BV = Oc
	goto on
dM:
	q1 = ds + 1
	Of = base.B2i32(db|c8 == 0)
	if db|c8 == 0 {
		im = Of
		dt = q1
		goto n
	}
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	q2 = Og & 32
	if q2 != 0 {
		im = q2
		dt = q1
		goto n
	}
	q3 = q2
	q4 = q1
	goto dN
dO:
	BX = 1
	m.StepsLeft = b - 1
	Oi = Fn9714(m, 16955226, BX, bG)
	a = m.M
	b = m.StepsLeft
	Oj = m.G1
	if Oj == BX {
		o = bG
		p = dO
		q = dP
		r = dQ
		s = dR
		t = q3
		u = q4
		v = li
		w = co
		x = eb
		y = cE
		z = db
		A = ff
		B = dT
		C = dU
		D = ea
		E = fg
		F = dV
		G = dW
		H = c8
		I = dX
		J = dY
		K = dZ
		L = d0
		N = dq
		O = d1
		P = d2
		Q = c9
		R = da
		S = d3
		T = dr
		U = d4
		V = d5
		W = d6
		X = d7
		Y = d8
		Z = d9
		ab = el
		ac = em
		aa = 21
		goto a
	}
	BY = Oi
	goto dP
dQ:
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	ec = c9 - dt
	lj = Ol & 32
	goto dR
dS:
	if lj != 0 {
		B1 = dt
		ll = lj
		goto dW
	}
	if ec < db {
		goto oo
	}
	BZ = db
op:
	lk = BZ
	goto dT
oo:
	BZ = ec
	goto op
dU:
	m.StepsLeft = b - 1
	Oo = Fn9714(m, dt, lk, bG)
	a = m.M
	b = m.StepsLeft
	Op = m.G1
	if Op == 1 {
		o = bG
		p = dO
		q = dP
		r = dQ
		s = dR
		t = ec
		u = dt
		v = lk
		w = co
		x = eb
		y = cE
		z = db
		A = ff
		B = dT
		C = dU
		D = ea
		E = fg
		F = dV
		G = dW
		H = c8
		I = dX
		J = dY
		K = dZ
		L = d0
		N = dq
		O = d1
		P = d2
		Q = c9
		R = da
		S = d3
		T = dr
		U = d4
		V = d5
		W = d6
		X = d7
		Y = d8
		Z = d9
		ab = el
		ac = em
		aa = 22
		goto a
	}
	B0 = Oo
	goto dV
dX:
	in = db - ec
	io = eb + 4
	Or = base.B2i32(uint32(ea) <= uint32(io))
	if uint32(ea) <= uint32(io) {
		gc = ec
		q5 = Or
		gd = ll
		ge = io
		fh = in
		gf = ff
		gg = ea
		gh = fg
		goto X
	}
	B2 = base.B2i32(0 <= in)
	if 0 <= in {
		BJ = ec
		BK = B2
		qT = ll
		eb = io
		db = in
		qU = ff
		qV = fg
		goto dD
	}
	B3 = B2
	B4 = io
	B5 = in
	goto dY
dZ:
	gi = q5
	goto d0
d1:
	B6 = 48
	q6 = 0
	Ou = m.G1
	if Ou == 2 {
		goto oq
	}
	gj = bG
	lm = 18
	B7 = q6
or:
	OC = m.G1
	if OC == 2 {
		goto os
	}
	q8 = q6
ot:
	OJ = m.G1
	if OJ == 0 {
		goto ou
	}
	gk = B7
	B9 = q6
ov:
	OL = m.G1
	if OL == 0 {
		goto ow
	}
	Ca = gi
	rb = lm
ox:
	ON = m.G1
	if Ca != 0 {
		goto oy
	}
	Cb = 1
oz:
	if Cb != 0 {
		goto oA
	}
	rd = rb
oB:
	OW = m.G1
	if OW == 0 {
		goto oC
	}
oD:
	OY = m.G1
	if base.B2i32(OY == 0)|base.B2i32(q8 == 1) != 0 {
		goto oE
	}
T:
	O1 = m.G1
	if O1 == 0 {
		goto oF
	}
aG:
	Pb = m.G1
	if Pb == 1 {
		o = bG
		p = dO
		q = dP
		r = dQ
		s = dR
		t = gc
		u = gi
		v = gd
		w = co
		x = ge
		y = cE
		z = fh
		A = gf
		B = dT
		C = dU
		D = gg
		E = gh
		F = dV
		G = dW
		H = c8
		I = dX
		J = dY
		K = dZ
		L = d0
		N = dq
		O = d1
		P = d2
		Q = c9
		R = da
		S = d3
		T = dr
		U = d4
		V = d5
		W = d6
		X = d7
		Y = d8
		Z = d9
		ab = el
		ac = em
		aa = 23
		goto a
	}
	goto d2
oq:
	Ov = m.G2
	Ow = m.G2
	Ox = *(*int32)(unsafe.Add(a, uint32(Ow)))
	*(*int32)(unsafe.Add(a, uint32(Ov))) = Ox - 12
	Oy = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(Oy)))
	Oz = *(*int32)(unsafe.Add(a, uint32(q7)))
	OA = *(*int32)(unsafe.Add(a, uint32(q7)+4))
	OB = *(*int32)(unsafe.Add(a, uint32(q7)+8))
	gj = Oz
	lm = OA
	B7 = OB
	goto or
aH:
	O2 = m.G2
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	*(*int32)(unsafe.Add(a, uint32(O3))) = Cj
	O4 = m.G2
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O4))) = O6 + 4
	O7 = m.G2
	re = *(*int32)(unsafe.Add(a, uint32(O7)))
	*(*int32)(unsafe.Add(a, uint32(re))) = gj
	*(*int32)(unsafe.Add(a, uint32(re)+4)) = Ci
	*(*int32)(unsafe.Add(a, uint32(re)+8)) = gk
	O8 = m.G2
	O9 = m.G2
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)))
	*(*int32)(unsafe.Add(a, uint32(O8))) = Pa + 12
	goto aG
os:
	OD = m.G2
	OE = m.G2
	OF = *(*int32)(unsafe.Add(a, uint32(OE)))
	*(*int32)(unsafe.Add(a, uint32(OD))) = OF - 4
	OG = m.G2
	OH = *(*int32)(unsafe.Add(a, uint32(OG)))
	OI = *(*int32)(unsafe.Add(a, uint32(OH)))
	q8 = OI
	goto ot
ou:
	OK = m.G0
	B8 = OK - 256
	m.G0 = B8
	gk = B8
	B9 = base.B2i32(gi <= lm)
	goto ov
ow:
	if B9 != 0 {
		goto T
	}
	ln = gi - lm
	q9 = 256
	OM = base.B2i32(uint32(ln) < uint32(q9))
	if uint32(ln) < uint32(q9) {
		goto oG
	}
	ra = q9
oH:
	if ra != 0 {
		goto oI
	}
oJ:
	Ca = OM
	rb = ln
	goto ox
oG:
	ra = ln
	goto oH
oI:
	base.MemoryFill(m, gk, B6, ra)
	goto oJ
oy:
	Cb = ON
	goto oz
oA:
	Cc = B6
	lo = rb
oK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OO = m.G1
	OP = m.G1
	if OP != 0 {
		goto oL
	}
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	Cd = OQ & 32
oM:
	if Cd != 0 {
		goto oN
	}
	Ce = 1
oO:
	rc = 0
	OR = m.G1
	if base.B2i32(OR == rc)|base.B2i32(q8 == rc) != 0 {
		goto oP
	}
	Cf = rc
oQ:
	if Cf != 0 {
		goto oR
	}
oS:
	OU = m.G1
	if OU == 0 {
		goto oT
	}
	Cg = lo
oU:
	rd = Cg
	goto oB
oL:
	Cd = Cc
	goto oM
oN:
	Ce = OO
	goto oO
oP:
	Cf = Ce
	goto oQ
oR:
	m.StepsLeft = b - 1
	OS = Fn9714(m, gk, 256, gj)
	a = m.M
	b = m.StepsLeft
	OT = m.G1
	if OT == 1 {
		Ci = lo
		Cj = 0
		goto aH
	}
	goto oS
oT:
	lp = lo - 256
	OV = base.B2i32(255 < uint32(lp))
	if 255 < uint32(lp) {
		Cc = OV
		lo = lp
		goto oK
	}
	Cg = lp
	goto oU
oC:
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if OX&32 != 0 {
		goto T
	}
	goto oD
oE:
	m.StepsLeft = b - 1
	OZ = Fn9714(m, gk, rd, gj)
	a = m.M
	b = m.StepsLeft
	Ch = 1
	O0 = m.G1
	if O0 == Ch {
		Ci = rd
		Cj = Ch
		goto aH
	}
	goto T
oF:
	m.G0 = gk + 256
	goto aG
d3:
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	Ck = Pd & 32
	if Ck != 0 {
		dc = bG
		gl = dO
		gm = dP
		gn = dQ
		gp = dR
		ip = gc
		rf = Ck
		iq = gd
		du = co
		gq = ge
		ir = cE
		gr = fh
		gs = gf
		gt = dS
		fi = dT
		cP = dU
		gu = gg
		gv = gh
		cQ = dV
		gw = dW
		gx = c8
		gy = dX
		gz = dY
		gA = dZ
		gB = d0
		gC = dq
		gD = d1
		gE = d2
		gF = c9
		gG = da
		gH = d3
		gI = dr
		gJ = d4
		gK = d5
		gL = d6
		gM = d7
		gN = d8
		gO = d9
		g5 = el
		g6 = em
		goto W
	}
	lq = dq - da
	goto d4
d5:
	m.StepsLeft = b - 1
	Pf = Fn9714(m, da, lq, bG)
	a = m.M
	b = m.StepsLeft
	Pg = m.G1
	if Pg == 1 {
		o = bG
		p = dO
		q = dP
		r = dQ
		s = dR
		t = gc
		u = lq
		v = gd
		w = co
		x = ge
		y = cE
		z = fh
		A = gf
		B = dT
		C = dU
		D = gg
		E = gh
		F = dV
		G = dW
		H = c8
		I = dX
		J = dY
		K = dZ
		L = d0
		N = dq
		O = d1
		P = d2
		Q = c9
		R = da
		S = d3
		T = dr
		U = d4
		V = d5
		W = d6
		X = d7
		Y = d8
		Z = d9
		ab = el
		ac = em
		aa = 24
		goto a
	}
	Cl = Pf
	goto d6
d7:
	lr = rf
	goto d8
d9:
	if lr != 0 {
		lA = ip
		lB = lr
		iv = iq
		iw = ir
		goto E
	}
	Pj = base.B2i32(cP <= cQ)
	if cP <= cQ {
		lA = ip
		lB = Pj
		iv = iq
		iw = ir
		goto E
	}
	ls = cP - cQ
	rg = 256
	Pk = base.B2i32(uint32(ls) < uint32(rg))
	if uint32(ls) < uint32(rg) {
		goto oV
	}
	lt = rg
oW:
	Cm = 0
	Cn = base.B2i32(lt == Cm)
	if Cn == Cm {
		goto oX
	}
	Cp = Cn
oY:
	rh = ls
	lu = Pk
	is = Cp
	it = lt
	goto ea
oV:
	lt = ls
	goto oW
oX:
	Co = du + 7872
	base.MemoryFill(m, Co, int32(32), lt)
	Cp = Co
	goto oY
eb:
	Cq = Pl
	goto ec
ed:
	lv = rh
	Cr = lu
oZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pm = m.G1
	if Pm == 0 {
		goto o0
	}
	lw = Cr
o1:
	Po = m.G1
	if Po == 0 {
		goto o2
	}
	lx = lw
o3:
	Pp = m.G1
	if base.B2i32(Pp == 0)|base.B2i32(gt == 25) != 0 {
		goto o4
	}
	Cs = lx
o5:
	Ct = Cs
o6:
	Ps = m.G1
	if Ps == 0 {
		goto o7
	}
	Cv = lv
	Cw = Ct
o8:
	iu = Cv
	Cx = Cw
	goto ee
o0:
	Pn = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	lw = Pn & 32
	goto o1
o2:
	if lw != 0 {
		Ct = lw
		goto o6
	}
	lx = du + 7872
	goto o3
o4:
	m.StepsLeft = b - 1
	Pq = Fn9714(m, lx, 256, dc)
	a = m.M
	b = m.StepsLeft
	Pr = m.G1
	if Pr == 1 {
		o = dc
		p = gl
		q = gm
		r = gn
		s = gp
		t = lv
		u = lx
		v = is
		w = du
		x = gq
		y = it
		z = gr
		A = gs
		B = fi
		C = cP
		D = gu
		E = gv
		F = cQ
		G = gw
		H = gx
		I = gy
		J = gz
		K = gA
		L = gB
		N = gC
		O = gD
		P = gE
		Q = gF
		R = gG
		S = gH
		T = gI
		U = gJ
		V = gK
		W = gL
		X = gM
		Y = gN
		Z = gO
		ab = g5
		ac = g6
		aa = 25
		goto a
	}
	Cs = Pq
	goto o5
o7:
	ly = lv - 256
	Cu = base.B2i32(255 < uint32(ly))
	if 255 < uint32(ly) {
		lv = ly
		Cr = Cu
		goto oZ
	}
	Cv = ly
	Cw = Cu
	goto o8
ef:
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	Cy = Pu & 32
	if Cy != 0 {
		lA = iu
		lB = Cy
		iv = is
		iw = it
		goto E
	}
	lz = du + 7872
	goto eg
eh:
	m.StepsLeft = b - 1
	Pw = Fn9714(m, lz, iu, dc)
	a = m.M
	b = m.StepsLeft
	Px = m.G1
	if Px == 1 {
		o = dc
		p = gl
		q = gm
		r = gn
		s = gp
		t = iu
		u = lz
		v = is
		w = du
		x = gq
		y = it
		z = gr
		A = gs
		B = fi
		C = cP
		D = gu
		E = gv
		F = cQ
		G = gw
		H = gx
		I = gy
		J = gz
		K = gA
		L = gB
		N = gC
		O = gD
		P = gE
		Q = gF
		R = gG
		S = gH
		T = gI
		U = gJ
		V = gK
		W = gL
		X = gM
		Y = gN
		Z = gO
		ab = g5
		ac = g6
		aa = 26
		goto a
	}
	Cz = Pw
	goto ei
ej:
	Pz = base.B2i32(cQ < cP)
	if cQ < cP {
		goto o9
	}
	CA = cQ
pa:
	d = dc
	aV = gl
	h = gm
	k = gn
	j = gp
	aW = CA
	a9 = Pz
	a0 = iv
	c = du
	a1 = gq
	a2 = iw
	a3 = gr
	a4 = gs
	am = gt
	aL = fi
	aX = cP
	aD = gu
	a5 = gv
	aS = cQ
	aT = gw
	at = gx
	aM = gy
	l = gz
	aE = gA
	az = gB
	ad = gC
	aQ = gD
	aF = gE
	ae = gF
	aG = gG
	au = gH
	ag = gI
	ah = gJ
	ai = gK
	an = gL
	ao = gM
	aj = gN
	ak = gO
	aP = g5
	aJ = g6
	goto b
o9:
	CA = cP
	goto pa
ek:
	CB = 26
	CC = bQ + bB<<(uint(CB)%32)>>31&9
	if uint32(CB) < uint32(cp) {
		sU = g7
		sV = g8
		goto aI
	}
	CD = 27 - cp
	CE = CD & 7
	if CE == 0 {
		goto pb
	}
	CF = cp - 27
	CG = CE
	F1 = 4612530443357519872
	F2 = 0
pc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9760(m, e+240, F2, F1, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	CH = 1
	CI = CF + CH
	F3 = *(*int64)(unsafe.Add(a, uint32(e)+248))
	F4 = *(*int64)(unsafe.Add(a, uint32(e)+240))
	CJ = CG - CH
	if CJ != 0 {
		CF = CI
		CG = CJ
		F1 = F3
		F2 = F4
		goto pc
	}
	CK = 0 - CI
	sS = F3
	sT = F4
pd:
	if uint32(cp) <= 19 {
		goto pe
	}
	ja = sS
	jb = sT
pf:
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(CC))))
	if PB == 45 {
		goto pg
	}
	m.StepsLeft = b - 1
	Fn9757(m, e+96, g7, g8, jb, ja)
	a = m.M
	b = m.StepsLeft
	CP = e + 80
	Tk = *(*int64)(unsafe.Add(a, uint32(e)+96))
	Tl = *(*int64)(unsafe.Add(a, uint32(e)+104))
	PD = m.G0
	CQ = 16
	iy = PD - CQ
	m.G0 = iy
	m.StepsLeft = b - 1
	Fn9757(m, iy, Tk, Tl, jb, ja^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	Tm = *(*int64)(unsafe.Add(a, uint32(iy)+8))
	Tn = *(*int64)(unsafe.Add(a, uint32(iy)))
	*(*int64)(unsafe.Add(a, uint32(CP))) = Tn
	*(*int64)(unsafe.Add(a, uint32(CP)+8)) = Tm
	m.G0 = iy + CQ
	To = *(*int64)(unsafe.Add(a, uint32(e)+88))
	Tp = *(*int64)(unsafe.Add(a, uint32(e)+80))
	sU = Tp
	sV = To
aI:
	lC = *(*int32)(unsafe.Add(a, uint32(e)+492))
	if lC != 0 {
		goto ph
	}
	PF = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+447)) = uint8(PF)
	rt = bR
pi:
	CU = 2
	CV = bP | CU
	ru = rt - CU
	PG = bB + 15
	*(*uint8)(unsafe.Add(a, uint32(ru))) = uint8(PG)
	if lC < 0 {
		goto pj
	}
	CW = 43
pk:
	*(*uint8)(unsafe.Add(a, uint32(rt-1))) = uint8(CW)
	CX = 0
	iz = e + 448
	nk = sU
	g9 = sV
pl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PH = m.G0
	iA = PH - 16
	m.G0 = iA
	rv = base.I32_wrap_i64(int64(uint64(g9)>>48)) & 32767
	if uint32(rv) < 16383 {
		fk = 0
		goto aJ
	}
	if uint32(rv-16415) <= 4294967263 {
		fk = base.I32_wrap_i64(g9>>63) ^ 2147483647
		goto aJ
	}
	nl = g9&281474976710655 | 281474976710656
	iB = 16495 - rv
	if iB&64 != 0 {
		goto pm
	}
	if iB == 0 {
		sW = nk
		sX = nl
		goto aK
	}
	Ga = base.I64_extend_i32_u(iB)
	sW = nl<<(uint(base.I64_extend_i32_u(64-iB))%64) | int64(uint64(nk)>>(uint(Ga)%64))
	sX = int64(uint64(nl) >> (uint(Ga) % 64))
aK:
	*(*int64)(unsafe.Add(a, uint32(iA))) = sW
	*(*int64)(unsafe.Add(a, uint32(iA)+8)) = sX
	CY = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 0 <= g9 {
		goto pn
	}
	CZ = 0 - CY
po:
	fk = CZ
aJ:
	C0 = 16
	m.G0 = iA + C0
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[55]))))
	PJ = PI | bB&32
	*(*uint8)(unsafe.Add(a, uint32(iz))) = uint8(PJ)
	PK = m.G0
	gP = PK - C0
	m.G0 = gP
	C1 = e + 32
	if fk != 0 {
		goto pp
	}
	Ge = 0
	Gf = 0
pq:
	*(*int64)(unsafe.Add(a, uint32(C1))) = Gf
	*(*int64)(unsafe.Add(a, uint32(C1)+8)) = Ge
	lF = 16
	m.G0 = gP + lF
	C4 = e + lF
	Ts = *(*int64)(unsafe.Add(a, uint32(e)+32))
	Tt = *(*int64)(unsafe.Add(a, uint32(e)+40))
	PL = m.G0
	iC = PL - lF
	m.G0 = iC
	m.StepsLeft = b - 1
	Fn9757(m, iC, nk, g9, Ts, Tt^int64(-9223372036854775807-1))
	a = m.M
	b = m.StepsLeft
	Tu = *(*int64)(unsafe.Add(a, uint32(iC)+8))
	Tv = *(*int64)(unsafe.Add(a, uint32(iC)))
	*(*int64)(unsafe.Add(a, uint32(C4))) = Tv
	*(*int64)(unsafe.Add(a, uint32(C4)+8)) = Tu
	m.G0 = iC + lF
	Tw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	Tx = *(*int64)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn9760(m, e, Tw, Tx, 4612530443357519872)
	a = m.M
	b = m.StepsLeft
	ct = *(*int64)(unsafe.Add(a, uint32(e)))
	bD = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cK = 0
	s0 = bD & 9223372036854775807
	Gg = 9223090561878065152
	if s0 == Gg {
		goto pr
	}
	C5 = base.B2i32(uint64(Gg) < uint64(s0))
ps:
	if C5 != 0 {
		C8 = 1
		goto pt
	}
	if ct|cK|(s0|0) == 0 {
		goto pu
	}
	if 0 <= bD&cK {
		goto pv
	}
	if bD == cK {
		goto pw
	}
	C7 = base.B2i32(cK < bD)
px:
	if C7 != 0 {
		goto py
	}
	C8 = base.B2i32(ct^cK|(bD^cK) != 0)
pt:
	iD = C8
x:
	C9 = 1
	rx = iz + C9
	if rx-(e+448) != C9 {
		lG = rx
		goto aL
	}
	if base.B2i32(fj&8 == CX)&base.B2i32(cp <= CX)&base.B2i32(iD == 0) != 0 {
		lG = rx
		goto aL
	}
	PM = 46
	*(*uint8)(unsafe.Add(a, uint32(iz)+1)) = uint8(PM)
	lG = iz + 2
aL:
	cL = 0
	s1 = bD & 9223372036854775807
	Gh = 9223090561878065152
	if s1 == Gh {
		goto pz
	}
	Da = base.B2i32(uint64(Gh) < uint64(s1))
pA:
	if Da != 0 {
		Dd = 1
		goto pB
	}
	if ct|cL|(s1|0) == 0 {
		goto pC
	}
	if 0 <= bD&cL {
		goto pD
	}
	if bD == cL {
		goto pE
	}
	Dc = base.B2i32(cL < bD)
pF:
	if Dc != 0 {
		goto pG
	}
	Dd = base.B2i32(ct^cL|(bD^cL) != 0)
pB:
	iE = Dd
y:
	if iE != 0 {
		iz = lG
		nk = ct
		g9 = bD
		goto pl
	}
	De = bH - ru
	ry = CV + De
	if 2147483645-ry < cp {
		bT = e
		bU = bO
		goto c
	}
	lH = lG - (e + 448)
	Df = 2
	if lH-Df < cp {
		goto pH
	}
	Dg = lH
pI:
	if cp != 0 {
		goto pJ
	}
	rz = lH
pK:
	rA = ry
	aO = rz + ry
	bS = fj & 73728
	dd = lH
	ed = CC
	de = rz
	ee = CV
	ch = De
	ci = ru
	cu = ct
	cv = bD
	goto el
pb:
	CK = CD
	sS = 4612530443357519872
	sT = 0
	goto pd
pe:
	CL = CK
	F5 = sS
	F6 = sT
pL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = 4612530443357519872
	m.StepsLeft = b - 1
	Fn9760(m, e+224, F6, F5, en)
	a = m.M
	b = m.StepsLeft
	S0 = *(*int64)(unsafe.Add(a, uint32(e)+224))
	S1 = *(*int64)(unsafe.Add(a, uint32(e)+232))
	m.StepsLeft = b - 1
	Fn9760(m, e+208, S0, S1, en)
	a = m.M
	b = m.StepsLeft
	S2 = *(*int64)(unsafe.Add(a, uint32(e)+208))
	S3 = *(*int64)(unsafe.Add(a, uint32(e)+216))
	m.StepsLeft = b - 1
	Fn9760(m, e+192, S2, S3, en)
	a = m.M
	b = m.StepsLeft
	S4 = *(*int64)(unsafe.Add(a, uint32(e)+192))
	S5 = *(*int64)(unsafe.Add(a, uint32(e)+200))
	m.StepsLeft = b - 1
	Fn9760(m, e+176, S4, S5, en)
	a = m.M
	b = m.StepsLeft
	S6 = *(*int64)(unsafe.Add(a, uint32(e)+176))
	S7 = *(*int64)(unsafe.Add(a, uint32(e)+184))
	m.StepsLeft = b - 1
	Fn9760(m, e+160, S6, S7, en)
	a = m.M
	b = m.StepsLeft
	S8 = *(*int64)(unsafe.Add(a, uint32(e)+160))
	S9 = *(*int64)(unsafe.Add(a, uint32(e)+168))
	m.StepsLeft = b - 1
	Fn9760(m, e+144, S8, S9, en)
	a = m.M
	b = m.StepsLeft
	Ta = *(*int64)(unsafe.Add(a, uint32(e)+144))
	Tb = *(*int64)(unsafe.Add(a, uint32(e)+152))
	m.StepsLeft = b - 1
	Fn9760(m, e+128, Ta, Tb, en)
	a = m.M
	b = m.StepsLeft
	Tc = *(*int64)(unsafe.Add(a, uint32(e)+128))
	Td = *(*int64)(unsafe.Add(a, uint32(e)+136))
	m.StepsLeft = b - 1
	Fn9760(m, e+112, Tc, Td, en)
	a = m.M
	b = m.StepsLeft
	F7 = *(*int64)(unsafe.Add(a, uint32(e)+120))
	F8 = *(*int64)(unsafe.Add(a, uint32(e)+112))
	CM = CL - 8
	if CM != 0 {
		CL = CM
		F5 = F7
		F6 = F8
		goto pL
	}
	ja = F7
	jb = F8
	goto pf
pg:
	CN = e - -64
	F9 = int64(-9223372036854775807 - 1)
	PC = m.G0
	CO = 16
	ix = PC - CO
	m.G0 = ix
	m.StepsLeft = b - 1
	Fn9757(m, ix, g7, g8^F9, jb, ja^F9)
	a = m.M
	b = m.StepsLeft
	Te = *(*int64)(unsafe.Add(a, uint32(ix)+8))
	Tf = *(*int64)(unsafe.Add(a, uint32(ix)))
	*(*int64)(unsafe.Add(a, uint32(CN))) = Tf
	*(*int64)(unsafe.Add(a, uint32(CN)+8)) = Te
	m.G0 = ix + CO
	Tg = *(*int64)(unsafe.Add(a, uint32(e)+64))
	Th = *(*int64)(unsafe.Add(a, uint32(e)+72))
	m.StepsLeft = b - 1
	Fn9757(m, e+48, jb, ja, Tg, Th)
	a = m.M
	b = m.StepsLeft
	Ti = *(*int64)(unsafe.Add(a, uint32(e)+56))
	Tj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	sU = Tj
	sV = Ti ^ int64(-9223372036854775807-1)
	goto aI
ph:
	CR = lC >> 31
	lD = lC ^ CR - CR
	CS = bH
pM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rr = CS - 1
	rs = 10
	CT = base.I32_div_u_s(lD, rs)
	PE = lD - CT*rs | 48
	*(*uint8)(unsafe.Add(a, uint32(rr))) = uint8(PE)
	if base.B2i32(uint32(lD) < uint32(rs)) == 0 {
		lD = CT
		CS = rr
		goto pM
	}
	rt = rr
	goto pi
pj:
	CW = 45
	goto pk
pm:
	sW = int64(uint64(nl) >> (uint(base.I64_extend_i32_u(iB+-64)) % 64))
	sX = 0
	goto aK
pn:
	CZ = CY
	goto po
pp:
	C2 = fk >> 31
	C3 = fk ^ C2 - C2
	nm = base.I64_extend_i32_u(C3)
	Gb = 0
	rw = base.I32_clz(C3)
	lE = rw + 81
	if lE&64 != 0 {
		goto pN
	}
	if lE == 0 {
		sY = nm
		sZ = Gb
		goto aM
	}
	Gc = base.I64_extend_i32_u(lE)
	sY = nm << (uint(Gc) % 64)
	sZ = Gb<<(uint(Gc)%64) | int64(uint64(nm)>>(uint(base.I64_extend_i32_u(64-lE))%64))
aM:
	*(*int64)(unsafe.Add(a, uint32(gP))) = sY
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = sZ
	Tq = *(*int64)(unsafe.Add(a, uint32(gP)+8))
	if fk < 0 {
		goto pO
	}
	Gd = 0
pP:
	Tr = *(*int64)(unsafe.Add(a, uint32(gP)))
	Ge = Tq ^ 281474976710656 + base.I64_extend_i32_u(16414-rw)<<48 | Gd
	Gf = Tr
	goto pq
pN:
	sY = 0
	sZ = nm << (uint(base.I64_extend_i32_u(rw+17)) % 64)
	goto aM
pO:
	Gd = int64(-9223372036854775807 - 1)
	goto pP
pr:
	C5 = base.B2i32(ct != cK)
	goto ps
pu:
	iD = 0
	goto x
pv:
	if bD == cK {
		goto pQ
	}
	C6 = base.B2i32(bD < cK)
pR:
	if C6 != 0 {
		goto pS
	}
	iD = base.B2i32(ct^cK|(bD^cK) != 0)
	goto x
pQ:
	C6 = base.B2i32(uint64(ct) < uint64(cK))
	goto pR
pS:
	iD = -1
	goto x
pw:
	C7 = base.B2i32(uint64(cK) < uint64(ct))
	goto px
py:
	iD = -1
	goto x
pz:
	Da = base.B2i32(ct != cL)
	goto pA
pC:
	iE = 0
	goto y
pD:
	if bD == cL {
		goto pT
	}
	Db = base.B2i32(bD < cL)
pU:
	if Db != 0 {
		goto pV
	}
	iE = base.B2i32(ct^cL|(bD^cL) != 0)
	goto y
pT:
	Db = base.B2i32(uint64(ct) < uint64(cL))
	goto pU
pV:
	iE = -1
	goto y
pE:
	Dc = base.B2i32(uint64(cL) < uint64(ct))
	goto pF
pG:
	iE = -1
	goto y
pH:
	Dg = cp + Df
	goto pI
pJ:
	rz = Dg
	goto pK
em:
	if bS != 0 {
		lQ = rA
		fl = cp
		cq = fj
		goto F
	}
	PO = base.B2i32(aK <= aO)
	if aK <= aO {
		lQ = PO
		fl = cp
		cq = fj
		goto F
	}
	lI = aK - aO
	rB = 256
	PP = base.B2i32(uint32(lI) < uint32(rB))
	if uint32(lI) < uint32(rB) {
		goto pW
	}
	lJ = rB
pX:
	if lJ != 0 {
		goto pY
	}
pZ:
	rC = lI
	lK = PP
	iF = lJ
	goto en
pW:
	lJ = lI
	goto pX
pY:
	base.MemoryFill(m, e+7872, int32(32), lJ)
	goto pZ
eo:
	Dh = PQ
	goto ep
eq:
	lL = rC
	Di = lK
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	PR = m.G1
	if PR == 0 {
		goto p1
	}
	lM = Di
p2:
	PT = m.G1
	if PT == 0 {
		goto p3
	}
	lN = lM
p4:
	PU = m.G1
	if base.B2i32(PU == 0)|base.B2i32(b3 == 27) != 0 {
		goto p5
	}
	Dj = lN
p6:
	Dk = Dj
p7:
	PX = m.G1
	if PX == 0 {
		goto p8
	}
	Dm = lL
	Dn = Dk
p9:
	iG = Dm
	Do = Dn
	goto er
p1:
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	lM = PS & 32
	goto p2
p3:
	if lM != 0 {
		Dk = lM
		goto p7
	}
	lN = e + 7872
	goto p4
p5:
	m.StepsLeft = b - 1
	PV = Fn9714(m, lN, 256, as)
	a = m.M
	b = m.StepsLeft
	PW = m.G1
	if PW == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = lL
		u = aO
		v = bS
		w = e
		x = lN
		y = dd
		z = ed
		A = de
		B = iF
		C = aK
		D = ee
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 27
		goto a
	}
	Dj = PV
	goto p6
p8:
	lO = lL - 256
	Dl = base.B2i32(255 < uint32(lO))
	if 255 < uint32(lO) {
		lL = lO
		Di = Dl
		goto p0
	}
	Dm = lO
	Dn = Dl
	goto p9
es:
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	Dp = PZ & 32
	if Dp != 0 {
		lQ = iG
		fl = Dp
		cq = iF
		goto F
	}
	lP = e + 7872
	goto et
eu:
	m.StepsLeft = b - 1
	P1 = Fn9714(m, lP, iG, as)
	a = m.M
	b = m.StepsLeft
	P2 = m.G1
	if P2 == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iG
		u = aO
		v = bS
		w = e
		x = lP
		y = dd
		z = ed
		A = de
		B = iF
		C = aK
		D = ee
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 28
		goto a
	}
	Dq = P1
	goto ev
ew:
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	iH = P4 & 32
	goto ex
ey:
	Dr = P5
	goto ez
eA:
	P6 = m.G1
	if base.B2i32(P6 == 0)|base.B2i32(b3 == 29) != 0 {
		goto qa
	}
	Ds = iH
qb:
	Dt = Ds
	goto eB
qa:
	m.StepsLeft = b - 1
	P7 = Fn9714(m, ed, ee, as)
	a = m.M
	b = m.StepsLeft
	P8 = m.G1
	if P8 == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iH
		u = aO
		v = bS
		w = e
		x = fl
		y = dd
		z = ed
		A = de
		B = cq
		C = aK
		D = ee
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 29
		goto a
	}
	Ds = P7
	goto qb
eC:
	lR = Dt
	goto eD
eE:
	if lR != 0 {
		l5 = lR
		gQ = fl
		cY = ed
		cZ = ee
		goto G
	}
	Qb = base.B2i32(aK <= aO)
	if aK <= aO {
		l5 = Qb
		gQ = fl
		cY = ed
		cZ = ee
		goto G
	}
	lS = aK - aO
	rD = 256
	Qc = base.B2i32(uint32(lS) < uint32(rD))
	if uint32(lS) < uint32(rD) {
		goto qc
	}
	lT = rD
qd:
	Du = 0
	Dv = base.B2i32(lT == Du)
	if Dv == Du {
		goto qe
	}
	Dx = Dv
qf:
	rE = lS
	lU = Qc
	iI = Dx
	iJ = lT
	goto eF
qc:
	lT = lS
	goto qd
qe:
	Dw = e + 7872
	base.MemoryFill(m, Dw, int32(48), lT)
	Dx = Dw
	goto qf
eG:
	Dy = Qd
	goto eH
eI:
	lV = rE
	Dz = lU
qg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qe = m.G1
	if Qe == 0 {
		goto qh
	}
	lW = Dz
qi:
	Qg = m.G1
	if Qg == 0 {
		goto qj
	}
	lX = lW
qk:
	Qh = m.G1
	if base.B2i32(Qh == 0)|base.B2i32(b3 == 30) != 0 {
		goto ql
	}
	DA = lX
qm:
	DB = DA
qn:
	Qk = m.G1
	if Qk == 0 {
		goto qo
	}
	DD = lV
	DE = DB
qp:
	iK = DD
	DF = DE
	goto eJ
qh:
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	lW = Qf & 32
	goto qi
qj:
	if lW != 0 {
		DB = lW
		goto qn
	}
	lX = e + 7872
	goto qk
ql:
	m.StepsLeft = b - 1
	Qi = Fn9714(m, lX, 256, as)
	a = m.M
	b = m.StepsLeft
	Qj = m.G1
	if Qj == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = lV
		u = aO
		v = bS
		w = e
		x = lX
		y = dd
		z = iI
		A = de
		B = cq
		C = aK
		D = iJ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 30
		goto a
	}
	DA = Qi
	goto qm
qo:
	lY = lV - 256
	DC = base.B2i32(255 < uint32(lY))
	if 255 < uint32(lY) {
		lV = lY
		Dz = DC
		goto qg
	}
	DD = lY
	DE = DC
	goto qp
eK:
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	DG = Qm & 32
	if DG != 0 {
		l5 = iK
		gQ = DG
		cY = iI
		cZ = iJ
		goto G
	}
	lZ = e + 7872
	goto eL
eM:
	m.StepsLeft = b - 1
	Qo = Fn9714(m, lZ, iK, as)
	a = m.M
	b = m.StepsLeft
	Qp = m.G1
	if Qp == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iK
		u = aO
		v = bS
		w = e
		x = lZ
		y = dd
		z = iI
		A = de
		B = cq
		C = aK
		D = iJ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 31
		goto a
	}
	DH = Qo
	goto eN
eO:
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	l6 = Qr & 32
	goto eP
eQ:
	if l6 != 0 {
		DJ = l6
		goto eU
	}
	l7 = e + 448
	goto eR
eS:
	m.StepsLeft = b - 1
	Qu = Fn9714(m, l7, dd, as)
	a = m.M
	b = m.StepsLeft
	Qv = m.G1
	if Qv == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = l7
		u = aO
		v = bS
		w = e
		x = gQ
		y = dd
		z = cY
		A = de
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 32
		goto a
	}
	DI = Qu
	goto eT
eV:
	DK = de - dd
	fm = DK
	l8 = base.B2i32(DK <= 0)
	goto eW
eX:
	if l8 != 0 {
		rG = fm
		gR = gQ
		gS = l8
		fn = de
		goto Z
	}
	rF = 256
	Qy = base.B2i32(uint32(fm) < uint32(rF))
	if uint32(fm) < uint32(rF) {
		goto qq
	}
	l9 = rF
qr:
	DL = 0
	DM = base.B2i32(l9 == DL)
	if DM == DL {
		goto qs
	}
	DO = DM
qt:
	iL = DO
	ma = Qy
	iM = l9
	goto eY
qq:
	l9 = fm
	goto qr
qs:
	DN = e + 7872
	base.MemoryFill(m, DN, int32(48), l9)
	DO = DN
	goto qt
eZ:
	DP = Qz
	goto e0
e1:
	mb = fm
	DQ = ma
qu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QA = m.G1
	if QA == 0 {
		goto qv
	}
	mc = DQ
qw:
	QC = m.G1
	if QC == 0 {
		goto qx
	}
	md = mc
qy:
	QD = m.G1
	if base.B2i32(QD == 0)|base.B2i32(b3 == 33) != 0 {
		goto qz
	}
	DR = md
qA:
	DS = DR
qB:
	QG = m.G1
	if QG == 0 {
		goto qC
	}
	DU = mb
	DV = DS
qD:
	iN = DU
	DW = DV
	goto e2
qv:
	QB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	mc = QB & 32
	goto qw
qx:
	if mc != 0 {
		DS = mc
		goto qB
	}
	md = e + 7872
	goto qy
qz:
	m.StepsLeft = b - 1
	QE = Fn9714(m, md, 256, as)
	a = m.M
	b = m.StepsLeft
	QF = m.G1
	if QF == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = mb
		u = aO
		v = bS
		w = e
		x = iL
		y = md
		z = cY
		A = iM
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 33
		goto a
	}
	DR = QE
	goto qA
qC:
	me = mb - 256
	DT = base.B2i32(255 < uint32(me))
	if 255 < uint32(me) {
		mb = me
		DQ = DT
		goto qu
	}
	DU = me
	DV = DT
	goto qD
e3:
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	DX = QI & 32
	if DX != 0 {
		rG = iN
		gR = iL
		gS = DX
		fn = iM
		goto Z
	}
	mf = e + 7872
	goto e4
e5:
	m.StepsLeft = b - 1
	QK = Fn9714(m, mf, iN, as)
	a = m.M
	b = m.StepsLeft
	QL = m.G1
	if QL == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iN
		u = aO
		v = bS
		w = e
		x = iL
		y = mf
		z = cY
		A = iM
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 34
		goto a
	}
	DY = QK
	goto e6
e7:
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	iO = QN & 32
	goto e8
e9:
	DZ = QO
	goto fa
fb:
	QP = m.G1
	if base.B2i32(QP == 0)|base.B2i32(b3 == 35) != 0 {
		goto qE
	}
	D0 = iO
qF:
	D1 = D0
	goto fc
qE:
	m.StepsLeft = b - 1
	QQ = Fn9714(m, ci, ch, as)
	a = m.M
	b = m.StepsLeft
	QR = m.G1
	if QR == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iO
		u = aO
		v = bS
		w = e
		x = gR
		y = gS
		z = cY
		A = fn
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 35
		goto a
	}
	D0 = QQ
	goto qF
fd:
	mg = D1
	goto fe
ff:
	if mg != 0 {
		mo = mg
		iR = bS
		iS = gR
		iT = gS
		goto H
	}
	QU = base.B2i32(aK <= aO)
	if aK <= aO {
		mo = QU
		iR = bS
		iS = gR
		iT = gS
		goto H
	}
	mh = aK - aO
	rH = 256
	QV = base.B2i32(uint32(mh) < uint32(rH))
	if uint32(mh) < uint32(rH) {
		goto qG
	}
	mi = rH
qH:
	D2 = 0
	D3 = base.B2i32(mi == D2)
	if D3 == D2 {
		goto qI
	}
	D5 = D3
qJ:
	rI = mh
	rJ = mi
	iP = D5
	gT = QV
	goto fg
qG:
	mi = mh
	goto qH
qI:
	D4 = e + 7872
	base.MemoryFill(m, D4, int32(32), mi)
	D5 = D4
	goto qJ
fh:
	D6 = QW
	goto fi
fj:
	mj = rI
	D7 = rJ
qK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QX = m.G1
	if QX == 0 {
		goto qL
	}
	mk = D7
qM:
	QZ = m.G1
	if QZ == 0 {
		goto qN
	}
	ml = mk
qO:
	Q0 = m.G1
	if base.B2i32(Q0 == 0)|base.B2i32(b3 == 36) != 0 {
		goto qP
	}
	D8 = ml
qQ:
	D9 = D8
qR:
	Q3 = m.G1
	if Q3 == 0 {
		goto qS
	}
	Eb = mj
	Ec = D9
qT:
	iQ = Eb
	Ed = Ec
	goto fk
qL:
	QY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	mk = QY & 32
	goto qM
qN:
	if mk != 0 {
		D9 = mk
		goto qR
	}
	ml = e + 7872
	goto qO
qP:
	m.StepsLeft = b - 1
	Q1 = Fn9714(m, ml, 256, as)
	a = m.M
	b = m.StepsLeft
	Q2 = m.G1
	if Q2 == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = mj
		u = aO
		v = ml
		w = e
		x = iP
		y = gT
		z = cY
		A = fn
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 36
		goto a
	}
	D8 = Q1
	goto qQ
qS:
	mm = mj - 256
	Ea = base.B2i32(255 < uint32(mm))
	if 255 < uint32(mm) {
		mj = mm
		D7 = Ea
		goto qK
	}
	Eb = mm
	Ec = Ea
	goto qT
fl:
	Q5 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	Ee = Q5 & 32
	if Ee != 0 {
		mo = iQ
		iR = Ee
		iS = iP
		iT = gT
		goto H
	}
	mn = e + 7872
	goto fm
fn:
	m.StepsLeft = b - 1
	Q7 = Fn9714(m, mn, iQ, as)
	a = m.M
	b = m.StepsLeft
	Q8 = m.G1
	if Q8 == 1 {
		o = as
		p = bZ
		q = b0
		r = b1
		s = b2
		t = iQ
		u = aO
		v = mn
		w = e
		x = iP
		y = gT
		z = cY
		A = fn
		B = cq
		C = aK
		D = cZ
		E = ch
		F = ci
		G = bO
		H = b4
		I = bB
		J = b5
		K = bP
		L = b6
		N = bH
		O = b7
		P = bQ
		Q = b8
		R = b9
		S = ca
		T = cb
		U = cc
		V = cd
		W = ce
		X = bR
		Y = cf
		Z = cg
		ab = cu
		ac = cv
		aa = 37
		goto a
	}
	Ef = Q7
	goto fo
fp:
	if aO < aK {
		goto qU
	}
	Eg = aO
qV:
	d = as
	aV = bZ
	h = b0
	k = b1
	j = b2
	aW = Eg
	a9 = aO
	a0 = iR
	c = e
	a1 = iS
	a2 = iT
	a3 = cY
	a4 = fn
	am = b3
	aL = cq
	aX = aK
	aD = cZ
	a5 = ch
	aS = ci
	aT = bO
	at = b4
	aM = bB
	l = b5
	aE = bP
	az = b6
	ad = bH
	aQ = b7
	aF = bQ
	ae = b8
	aG = b9
	au = ca
	ag = cb
	ah = cc
	ai = cd
	an = ce
	ao = bR
	aj = cf
	ak = cg
	aP = cu
	aJ = cv
	goto b
qU:
	Eg = aK
	goto qV
fq:
	*(*uint8)(unsafe.Add(a, uint32(mq)+407)) = uint8(mp)
	Eh = mr
	Ei = ms
	Ej = 0
	Ek = 1
	El = 16782981
	goto fr
fs:
	si = fo - bI
	if si < cj {
		goto qW
	}
	mt = si
qX:
	if cr^2147483647 < mt {
		bT = aw
		bU = aU
		goto c
	}
	sj = cr + mt
	if sj < aI {
		goto qY
	}
	mu = sj
qZ:
	Rc = base.B2i32(uint32(ef) < uint32(mu))
	if uint32(ef) < uint32(mu) {
		bT = aw
		bU = aU
		goto c
	}
	bC = mu
	aZ = sj
	ck = si
	sk = Rc
	bx = fp & 73728
	dv = mt
	goto ft
qW:
	mt = cj
	goto qX
qY:
	mu = aI
	goto qZ
fu:
	if bx != 0 {
		mD = sk
		fq = eg
		cl = eh
		goto I
	}
	Re = base.B2i32(aI <= aZ)
	if aI <= aZ {
		mD = Re
		fq = eg
		cl = eh
		goto I
	}
	mv = bC - aZ
	sl = 256
	Rf = base.B2i32(uint32(mv) < uint32(sl))
	if uint32(mv) < uint32(sl) {
		goto q0
	}
	mw = sl
q1:
	if mw != 0 {
		goto q2
	}
q3:
	sm = mv
	mx = Rf
	iU = mw
	goto fv
q0:
	mw = mv
	goto q1
q2:
	base.MemoryFill(m, aw+496, int32(32), mw)
	goto q3
fw:
	Em = Rg
	goto fx
fy:
	my = sm
	En = mx
q4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Rh = m.G1
	if Rh == 0 {
		goto q5
	}
	mz = En
q6:
	Rj = m.G1
	if Rj == 0 {
		goto q7
	}
	mA = mz
q8:
	Rk = m.G1
	if base.B2i32(Rk == 0)|base.B2i32(bf == 38) != 0 {
		goto q9
	}
	Eo = mA
ra:
	Ep = Eo
rb:
	Rn = m.G1
	if Rn == 0 {
		goto rc
	}
	Er = my
	Es = Ep
rd:
	iV = Er
	Et = Es
	goto fz
q5:
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	mz = Ri & 32
	goto q6
q7:
	if mz != 0 {
		Ep = mz
		goto rb
	}
	mA = aw + 496
	goto q8
q9:
	m.StepsLeft = b - 1
	Rl = Fn9714(m, mA, 256, aq)
	a = m.M
	b = m.StepsLeft
	Rm = m.G1
	if Rm == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = my
		z = cr
		A = cj
		B = mA
		C = aI
		D = bx
		E = cR
		F = dv
		G = aU
		H = iU
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 38
		goto a
	}
	Eo = Rl
	goto ra
rc:
	mB = my - 256
	Eq = base.B2i32(255 < uint32(mB))
	if 255 < uint32(mB) {
		my = mB
		En = Eq
		goto q4
	}
	Er = mB
	Es = Eq
	goto rd
fA:
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	Eu = Rp & 32
	if Eu != 0 {
		mD = iV
		fq = Eu
		cl = iU
		goto I
	}
	mC = aw + 496
	goto fB
fC:
	m.StepsLeft = b - 1
	Rr = Fn9714(m, mC, iV, aq)
	a = m.M
	b = m.StepsLeft
	Rs = m.G1
	if Rs == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = iV
		z = cr
		A = cj
		B = mC
		C = aI
		D = bx
		E = cR
		F = dv
		G = aU
		H = iU
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 39
		goto a
	}
	Ev = Rr
	goto fD
fE:
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	iW = Ru & 32
	goto fF
fG:
	Ew = Rv
	goto fH
fI:
	Rw = m.G1
	if base.B2i32(Rw == 0)|base.B2i32(bf == 40) != 0 {
		goto re
	}
	Ex = iW
rf:
	Ey = Ex
	goto fJ
re:
	m.StepsLeft = b - 1
	Rx = Fn9714(m, cR, cr, aq)
	a = m.M
	b = m.StepsLeft
	Ry = m.G1
	if Ry == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = iW
		z = cr
		A = cj
		B = fq
		C = aI
		D = bx
		E = cR
		F = dv
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 40
		goto a
	}
	Ex = Rx
	goto rf
fK:
	mE = Ey
	goto fL
fM:
	if mE != 0 {
		mN = mE
		i0 = cr
		cS = fq
		cT = cR
		goto J
	}
	RB = base.B2i32(aI <= aZ)
	if aI <= aZ {
		mN = RB
		i0 = cr
		cS = fq
		cT = cR
		goto J
	}
	mF = bC - aZ
	sn = 256
	RC = base.B2i32(uint32(mF) < uint32(sn))
	if uint32(mF) < uint32(sn) {
		goto rg
	}
	mG = sn
rh:
	Ez = 0
	EA = base.B2i32(mG == Ez)
	if EA == Ez {
		goto ri
	}
	EC = EA
rj:
	so = mF
	mH = RC
	iX = EC
	iY = mG
	goto fN
rg:
	mG = mF
	goto rh
ri:
	EB = aw + 496
	base.MemoryFill(m, EB, int32(48), mG)
	EC = EB
	goto rj
fO:
	ED = RD
	goto fP
fQ:
	mI = so
	EE = mH
rk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RE = m.G1
	if RE == 0 {
		goto rl
	}
	mJ = EE
rm:
	RG = m.G1
	if RG == 0 {
		goto rn
	}
	mK = mJ
ro:
	RH = m.G1
	if base.B2i32(RH == 0)|base.B2i32(bf == 41) != 0 {
		goto rp
	}
	EF = mK
rq:
	EG = EF
rr:
	RK = m.G1
	if RK == 0 {
		goto rs
	}
	EI = mI
	EJ = EG
rt:
	iZ = EI
	EK = EJ
	goto fR
rl:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	mJ = RF & 32
	goto rm
rn:
	if mJ != 0 {
		EG = mJ
		goto rr
	}
	mK = aw + 496
	goto ro
rp:
	m.StepsLeft = b - 1
	RI = Fn9714(m, mK, 256, aq)
	a = m.M
	b = m.StepsLeft
	RJ = m.G1
	if RJ == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = mI
		z = mK
		A = cj
		B = iX
		C = aI
		D = bx
		E = iY
		F = dv
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 41
		goto a
	}
	EF = RI
	goto rq
rs:
	mL = mI - 256
	EH = base.B2i32(255 < uint32(mL))
	if 255 < uint32(mL) {
		mI = mL
		EE = EH
		goto rk
	}
	EI = mL
	EJ = EH
	goto rt
fS:
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	EL = RM & 32
	if EL != 0 {
		mN = iZ
		i0 = EL
		cS = iX
		cT = iY
		goto J
	}
	mM = aw + 496
	goto fT
fU:
	m.StepsLeft = b - 1
	RO = Fn9714(m, mM, iZ, aq)
	a = m.M
	b = m.StepsLeft
	RP = m.G1
	if RP == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = iZ
		z = mM
		A = cj
		B = iX
		C = aI
		D = bx
		E = iY
		F = dv
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 42
		goto a
	}
	EM = RO
	goto fV
fW:
	mO = mN
	goto fX
fY:
	if mO != 0 {
		ss = mO
		dw = i0
		dx = cj
		dy = dv
		goto ab
	}
	mP = dv - ck
	sp = 256
	RS = base.B2i32(uint32(mP) < uint32(sp))
	if uint32(mP) < uint32(sp) {
		goto ru
	}
	mQ = sp
rv:
	EN = 0
	EO = base.B2i32(mQ == EN)
	if EO == EN {
		goto rw
	}
	EQ = EO
rx:
	sq = mP
	sr = EQ
	gX = RS
	i1 = mQ
	goto fZ
ru:
	mQ = mP
	goto rv
rw:
	EP = aw + 496
	base.MemoryFill(m, EP, int32(48), mQ)
	EQ = EP
	goto rx
f0:
	ER = RT
	goto f1
f2:
	mR = sq
	ES = sr
ry:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RU = m.G1
	if RU == 0 {
		goto rz
	}
	mS = ES
rA:
	RW = m.G1
	if RW == 0 {
		goto rB
	}
	mT = mS
rC:
	RX = m.G1
	if base.B2i32(RX == 0)|base.B2i32(bf == 43) != 0 {
		goto rD
	}
	ET = mT
rE:
	EU = ET
rF:
	R0 = m.G1
	if R0 == 0 {
		goto rG
	}
	EW = mR
	EX = EU
rH:
	i2 = EW
	EY = EX
	goto f3
rz:
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	mS = RV & 32
	goto rA
rB:
	if mS != 0 {
		EU = mS
		goto rF
	}
	mT = aw + 496
	goto rC
rD:
	m.StepsLeft = b - 1
	RY = Fn9714(m, mT, 256, aq)
	a = m.M
	b = m.StepsLeft
	RZ = m.G1
	if RZ == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = mR
		z = mT
		A = gX
		B = cS
		C = aI
		D = bx
		E = cT
		F = i1
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 43
		goto a
	}
	ET = RY
	goto rE
rG:
	mU = mR - 256
	EV = base.B2i32(255 < uint32(mU))
	if 255 < uint32(mU) {
		mR = mU
		ES = EV
		goto ry
	}
	EW = mU
	EX = EV
	goto rH
f4:
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	EZ = R2 & 32
	if EZ != 0 {
		ss = i2
		dw = EZ
		dx = gX
		dy = i1
		goto ab
	}
	mV = aw + 496
	goto f5
f6:
	m.StepsLeft = b - 1
	R4 = Fn9714(m, mV, i2, aq)
	a = m.M
	b = m.StepsLeft
	R5 = m.G1
	if R5 == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = i2
		z = mV
		A = gX
		B = cS
		C = aI
		D = bx
		E = cT
		F = i1
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 44
		goto a
	}
	E0 = R4
	goto f7
f8:
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	gY = R7 & 32
	goto f9
ga:
	E1 = R8
	goto gb
gc:
	R9 = m.G1
	if base.B2i32(R9 == 0)|base.B2i32(bf == 45) != 0 {
		goto rI
	}
	E2 = bI
rJ:
	E3 = E2
	goto gd
rI:
	m.StepsLeft = b - 1
	Sa = Fn9714(m, bI, ck, aq)
	a = m.M
	b = m.StepsLeft
	Sb = m.G1
	if Sb == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = bI
		v = aZ
		w = aw
		x = ck
		y = gY
		z = dw
		A = dx
		B = cS
		C = aI
		D = bx
		E = cT
		F = dy
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 45
		goto a
	}
	E2 = Sa
	goto rJ
ge:
	Sd = base.B2i32(bx != 8192)
	if bx != 8192 {
		d = aq
		aV = bb
		h = bc
		k = bd
		j = be
		aW = bC
		a9 = Sd
		a0 = aZ
		c = aw
		a1 = ck
		a2 = gY
		a3 = dw
		a4 = dx
		am = bf
		aL = cS
		aX = aI
		aD = bx
		a5 = cT
		aS = dy
		aT = aU
		at = cl
		aM = bg
		l = bh
		aE = bi
		az = bj
		ad = bk
		aQ = bl
		aF = bm
		ae = bn
		aG = bo
		au = bp
		ag = bq
		ah = br
		ai = bs
		an = bt
		ao = bu
		aj = bv
		ak = bw
		aP = by
		aJ = bz
		goto b
	}
	Se = base.B2i32(aI <= aZ)
	if aI <= aZ {
		d = aq
		aV = bb
		h = bc
		k = bd
		j = be
		aW = bC
		a9 = Se
		a0 = aZ
		c = aw
		a1 = ck
		a2 = gY
		a3 = dw
		a4 = dx
		am = bf
		aL = cS
		aX = aI
		aD = bx
		a5 = cT
		aS = dy
		aT = aU
		at = cl
		aM = bg
		l = bh
		aE = bi
		az = bj
		ad = bk
		aQ = bl
		aF = bm
		ae = bn
		aG = bo
		au = bp
		ag = bq
		ah = br
		ai = bs
		an = bt
		ao = bu
		aj = bv
		ak = bw
		aP = by
		aJ = bz
		goto b
	}
	mW = bC - aZ
	st = 256
	Sf = base.B2i32(uint32(mW) < uint32(st))
	if uint32(mW) < uint32(st) {
		goto rK
	}
	mX = st
rL:
	E4 = 0
	E5 = base.B2i32(mX == E4)
	if E5 == E4 {
		goto rM
	}
	E7 = E5
rN:
	su = mW
	sv = mX
	i3 = E7
	gZ = Sf
	goto gf
rK:
	mX = mW
	goto rL
rM:
	E6 = aw + 496
	base.MemoryFill(m, E6, int32(32), mX)
	E7 = E6
	goto rN
gg:
	E8 = Sg
	goto gh
gi:
	mY = su
	E9 = sv
rO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sh = m.G1
	if Sh == 0 {
		goto rP
	}
	mZ = E9
rQ:
	Sj = m.G1
	if Sj == 0 {
		goto rR
	}
	m0 = mZ
rS:
	Sk = m.G1
	if base.B2i32(Sk == 0)|base.B2i32(bf == 46) != 0 {
		goto rT
	}
	Fa = m0
rU:
	Fb = Fa
rV:
	Sn = m.G1
	if Sn == 0 {
		goto rW
	}
	Fd = mY
	Fe = Fb
rX:
	i4 = Fd
	Ff = Fe
	goto gj
rP:
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	mZ = Si & 32
	goto rQ
rR:
	if mZ != 0 {
		Fb = mZ
		goto rV
	}
	m0 = aw + 496
	goto rS
rT:
	m.StepsLeft = b - 1
	Sl = Fn9714(m, m0, 256, aq)
	a = m.M
	b = m.StepsLeft
	Sm = m.G1
	if Sm == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = mY
		v = m0
		w = aw
		x = i3
		y = gZ
		z = dw
		A = dx
		B = cS
		C = aI
		D = bx
		E = cT
		F = dy
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 46
		goto a
	}
	Fa = Sl
	goto rU
rW:
	m1 = mY - 256
	Fc = base.B2i32(255 < uint32(m1))
	if 255 < uint32(m1) {
		mY = m1
		E9 = Fc
		goto rO
	}
	Fd = m1
	Fe = Fc
	goto rX
gk:
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	Fg = Sp & 32
	if Fg != 0 {
		d = aq
		aV = bb
		h = bc
		k = bd
		j = be
		aW = bC
		a9 = i4
		a0 = Fg
		c = aw
		a1 = i3
		a2 = gZ
		a3 = dw
		a4 = dx
		am = bf
		aL = cS
		aX = aI
		aD = bx
		a5 = cT
		aS = dy
		aT = aU
		at = cl
		aM = bg
		l = bh
		aE = bi
		az = bj
		ad = bk
		aQ = bl
		aF = bm
		ae = bn
		aG = bo
		au = bp
		ag = bq
		ah = br
		ai = bs
		an = bt
		ao = bu
		aj = bv
		ak = bw
		aP = by
		aJ = bz
		goto b
	}
	m2 = aw + 496
	goto gl
gm:
	m.StepsLeft = b - 1
	Sr = Fn9714(m, m2, i4, aq)
	a = m.M
	b = m.StepsLeft
	Ss = m.G1
	if Ss == 1 {
		o = aq
		p = bb
		q = bc
		r = bd
		s = be
		t = bC
		u = i4
		v = m2
		w = aw
		x = i3
		y = gZ
		z = dw
		A = dx
		B = cS
		C = aI
		D = bx
		E = cT
		F = dy
		G = aU
		H = cl
		I = bg
		J = bh
		K = bi
		L = bj
		N = bk
		O = bl
		P = bm
		Q = bn
		R = bo
		S = bp
		T = bq
		U = br
		V = bs
		W = bt
		X = bu
		Y = bv
		Z = bw
		ab = by
		ac = bz
		aa = 47
		goto a
	}
	Fh = Sr
	goto gn
gp:
	*(*int32)(unsafe.Add(a, _consts[52])) = 61
	goto gq
gr:
	Fi = m4
	goto gs
gt:
	m.G0 = g0 + 8128
	m.StepsLeft = b
	return g1
}
