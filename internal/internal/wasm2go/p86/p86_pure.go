package p86

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p76"
	"math"
	"unsafe"
)

func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ep, eq, er, es, et, ac, eu, ev, ew, ex, a4, a5, a6, a7, ey int32
	var ez, eA, eB, eC, eD, eE, a8, eF, cq, a9, eG, cr, eH, eI, eJ, eK int32
	var eL, D, eM, eN, eO, eP, eQ, eR, ba, cs, E, bb, bc, bd, eS, ad int32
	var eT, eU, eV, eW, eX, eY, eZ, be, e0, ct, ae, e1, e2, e3, e4, e5 int32
	var af, e6, e7, e8, e9, o, cu, bf, N, fa, fb, fc, fd, fe, ff, fg int32
	var ag, fh, ah, fi, fj, cv, ai, aj, fk, cw, fl, fm, r, fn, ak, fo int32
	var fp, cx, al, am, fq, fr, cy, fs, cz, ft, fu, cA, cB, cC, cD, cE int32
	var fv, cF, cG, cH, cI, fw, fx, bg, fy, fz, fA, bh, bi, bj, bk, bl int32
	var fB, fC, fD, fE, fF, fG, an, fH, fI, fJ, cJ, fK, u, fL, cK, cL int32
	var cM, ao, bm, cN, fM, cO, fN, cP, fO, O, ap, fP, fQ, cQ, fR, fS int32
	var cR, fT, bn, fU, bo, cS, cT, cU, fV, l, fW, fX, P, fY, bp, fZ int32
	var f0, cV, aq, f1, bq, cW, f2, f3, br, cX, f4, f5, bs, cY, f6, f7 int32
	var cZ, ar, f8, bt, bu, as, c0, c1, c2, c3, c4, c5, f9, ga, gb, gc int32
	var gd, ge, F, gf, gg, gh, at, gi, bv, gj, G, gk, gl, gm, gn, gp int32
	var v, gq, gr, gs, gt, gu, gv, gw, c6, p, s, c, au, c7, av, gx int32
	var gy, gz, gA, gB, gC, gD, e, gE, c8, c9, bw, w, gF, da, bx, gG int32
	var gH, gI, gJ, gK, by, gL, gM, gN, aw, ax, Q, gO, gP, gQ, gR, gS int32
	var gT, gU, t, gV, db, bz, gW, gX, ay, gY, gZ, dc, g0, n, g1, g2 int32
	var R, g3, dd, g4, g5, g6, de, H, g7, g8, bA, g9, df, dg, az, ha int32
	var hb, hc, aA, hd, S, bB, he, hf, hg, T, hh, hi, bC, hj, hk, hl int32
	var bD, hm, dh, di, dj, hn, ho, hp, dk, aB, hq, x, y, z, A, hr int32
	var hs, ht, hu, hv, hw, bE, hx, hy, hz, dl, hA, bF, hB, U, hC, aC int32
	var hD, hE, hF, hG, hH, V, hI, hJ, hK, hL, hM, bG, aD, dm, bH, dn int32
	var hN, hO, hP, hQ, hR, hS, hT, bI, hU, do, bJ, bK, bL, hV, dp, hW int32
	var hX, I, hY, dq, hZ, h0, dr, bM, h1, ds, h2, h3, dt, du, dv, h4 int32
	var h5, h6, h7, h8, h9, W, ia, ib, ic, dw, dx, id, d, ie, ig, ih int32
	var aE, ii, ij, ik, dy, il, im, aF, in, io, aG, ip, dz, iq, ir, is int32
	var it, iu, bN, iv, iw, ix, bO, bP, dA, iy, iz, iA, iB, iC, iD, iE int32
	var bQ, iF, iG, X, iH, aH, aI, iI, dB, iJ, iK, dC, iL, aJ, iM, bR int32
	var iN, iO, dD, iP, dE, dF, iQ, iR, iS, iT, iU, iV, bS, iW, iX, iY int32
	var dG, iZ, q, i0, i1, aK, i2, i3, i4, i5, i6, i7, bT, i8, i9, ja int32
	var aL, bU, aM, jb, jc, jd, je, jf, jg, jh, bV, ji, dH, jj, jk, jl int32
	var dI, jm, jn, dJ, jo, jp, jq, jr, js, jt, bW, ju, jv, jw, dK, jx int32
	var dL, jy, jz, aN, jA, jB, jC, jD, jE, jF, bX, jG, jH, jI, aO, bY int32
	var aP, jJ, jK, jL, jM, jN, jO, jP, bZ, jQ, dM, jR, jS, jT, dN, jU int32
	var jV, dO, jW, jX, jY, jZ, j0, j1, b0, j2, j3, j4, dP, j5, b1, j6 int32
	var j7, J, j8, j9, ka, aQ, kb, kc, kd, ke, kf, kg, b2, kh, ki, kj int32
	var aR, b3, aS, kk, kl, km, kn, ko, kp, kq, b4, kr, dQ, ks, kt, ku int32
	var dR, kv, kw, dS, kx, ky, kz, kA, kB, kC, b5, kD, kE, kF, dT, kG int32
	var b6, kH, dU, dV, dW, kI, dX, b7, b8, kJ, aT, dY, kK, kL, aU, aV int32
	var K, kM, kN, kO, kP, kQ, kR, b9, kS, kT, kU, aW, ca, cb, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, dZ, d0, k3, k4, d1, k5, k6, k7, k8, k9 int32
	var la, lb, cc, lc, ld, le, d2, lf, aX, lg, d3, d4, d5, d6, cd, lh int32
	var d7, ce, d8, Y, Z, li, d9, lj, lk, ll, lm, ln, aY, lo, lp, lq int32
	var lr, cf, cg, aa, ea, ls, lt, lu, lv, lw, lx, ly, eb, lz, lA, ch int32
	var ci, lB, ec, lC, lD, ed, lE, lF, lG, lH, lI, lJ, lK, aZ, lL, lM int32
	var lN, ee, lO, cj, lP, lQ, lR, ef, eg, a0, L, lS, lT, ab, lU, lV int32
	var lW, a1, lX, lY, lZ, l4, l5, l6, ck, l7, l8, l9, a2, cl, cm, ma int32
	var mb, mc, md, me, mf, mg, cn, mh, eh, mi, mj, mk, ei, ml, mm, ej int32
	var mn, mo, mp, mq, mr, ms, co, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, cp, mF, mG, mH, mI, mJ, mK, mL, mM, ek, mN, mO, mP int32
	var mQ, mR, mS, mT, el, mU, mV, mW, mX, mY, mZ, m0, f, g, h, i int32
	var j, k, m1, m2, m3, m4, m5, m6, B, m7, m8, m9, em, na, nb, en int32
	var eo, nc, nd, ne, nf, ng, nh, a3, ni, nj, nk int32
	_, _, _, _, _ = fQ, jl, jT, ku, mk
	C = 0
	ep = m.G1
	if ep == 2 {
		goto D
	}
	a4 = l0
	a5 = l1
	a6 = l2
	a7 = l3
E:
	ey = m.G1
	if ey == 2 {
		goto F
	}
	a8 = C
G:
	eF = m.G1
	if eF == 0 {
		goto H
	}
	a9 = a5
I:
	eG = m.G1
	cr = 0
	if base.B2i32(eG == cr)|base.B2i32(a8 == cr) != 0 {
		goto J
	}
	bv = a9
K:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(a8 == 1) != 0 {
		goto L
	}
M:
	nb = m.G1
	if nb == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
D:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a4 = eu
	a5 = ev
	a6 = ew
	a7 = ex
	goto E
h:
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = eo
	ne = m.G2
	nf = m.G2
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = ng + 4
	nh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a7
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 16
	m.StepsLeft = b
	return
F:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a8 = eE
	goto G
H:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	if cq != 0 {
		goto O
	}
	a9 = cq
	goto I
J:
	eH = m.G1
	if eH == 2 {
		goto P
	}
	ba = C
	cs = C
	E = a6
	bb = a7
	bc = C
	bd = C
Q:
	eS = m.G1
	if eS != 0 {
		goto R
	}
	ad = int32(uint32(E) >> 1)
S:
	eT = m.G1
	if eT == 2 {
		goto T
	}
	be = C
U:
	e0 = m.G1
	ct = 0
	if base.B2i32(e0 == ct)|base.B2i32(be == ct) != 0 {
		goto V
	}
	u = ba
W:
	fL = m.G1
	if fL == 0 {
		goto X
	}
	cL = bc
Y:
	cM = ad
	ao = bb
	bm = cL
	cN = bd
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = m.G1
	if fM == 0 {
		goto aa
	}
	O = cM
	ap = cN
ab:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(be == 1) != 0 {
		goto ac
	}
ad:
	fS = m.G1
	if fS == 0 {
		goto ae
	}
	cT = O
af:
	cU = 0
	fV = m.G1
	if fV == cU {
		at = cU
		goto c
	}
	l = cT
ag:
	fW = m.G1
	if fW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gi = m.G1
	if gi == 1 {
		en = a9
		eo = 0
		goto h
	}
	bv = at
	goto K
P:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 24
	eL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(D)+20))
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ba = eR
	cs = eN
	E = eM
	bb = eQ
	bc = eO
	bd = eP
	goto Q
i:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = c5
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = c4
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	at = 0
	goto c
R:
	ad = cs
	goto S
T:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	be = eZ
	goto U
V:
	ae = 0
	e1 = m.G1
	if e1 == 2 {
		goto ai
	}
	o = ad
	cu = ae
	bf = ae
	N = ae
aj:
	fa = m.G1
	if fa == 2 {
		goto ak
	}
	ag = ae
al:
	fh = m.G1
	if fh != 0 {
		goto am
	}
	ah = base.B2i32(o < 0)
an:
	fi = m.G1
	if fi == 0 {
		goto ao
	}
	ai = ah
	aj = bf
ap:
	fk = m.G1
	cw = 0
	if base.B2i32(fk == cw)|base.B2i32(ag == cw) != 0 {
		goto aq
	}
	r = ai
ar:
	fn = m.G1
	if fn == 0 {
		goto as
	}
	ak = aj
at:
	fo = m.G1
	if fo == 0 {
		goto au
	}
	al = ak
	am = N
av:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(ag == 1) != 0 {
		goto aw
	}
	cz = o
ax:
	ft = m.G1
	if ft == 0 {
		goto ay
	}
	cB = cz
az:
	cC = cB
	cD = al
	cE = am
aA:
	fv = m.G1
	if fv == 0 {
		goto aB
	}
	cF = cC
	cG = r
	cH = cD
	cI = cE
aC:
	fw = m.G1
	if fw == 0 {
		goto aD
	}
	bg = cF
aE:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(ag == 2) != 0 {
		goto aF
	}
aG:
	fA = m.G1
	if fA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fK = m.G1
	if fK == 1 {
		c0 = ba
		c1 = ad
		c2 = bb
		c3 = bc
		c4 = bd
		c5 = 0
		goto i
	}
	u = cJ
	goto W
ai:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(af)))
	e7 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	o = e6
	cu = e9
	bf = e7
	N = e8
	goto aj
d:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bl
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bk
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	cJ = 0
	goto j
ak:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	ag = fg
	goto al
am:
	ah = cu
	goto an
ao:
	if ah != 0 {
		cF = o
		cG = ah
		cH = bf
		cI = N
		goto aC
	}
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	if 4 < uint32(o) {
		goto k
	}
	if uint32(o) <= 2 {
		goto k
	}
	cv = o<<3 + 20
aI:
	ai = fj
	aj = cv
	goto ap
k:
	cv = 40
	goto aI
aq:
	m.StepsLeft = b - 1
	fl = Fn4357(m, ai, 8, aj)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bh = o
		bi = ai
		bj = aj
		bk = N
		bl = 0
		goto d
	}
	r = fl
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = 2
	ak = base.B2i32(uint32(o) < 5)
	goto at
au:
	if ak != 0 {
		cC = o
		cD = ak
		cE = N
		goto aA
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	if fp&16777216 != 0 {
		goto aJ
	}
	cx = 17959920
aK:
	al = r + 16
	am = cx
	goto av
aJ:
	cx = 17959808
	goto aK
aw:
	m.StepsLeft = b - 1
	fr = Fn7340(m, al, am, o)
	a = m.M
	b = m.StepsLeft
	cy = 1
	fs = m.G1
	if fs == cy {
		bh = o
		bi = r
		bj = al
		bk = am
		bl = cy
		goto d
	}
	cz = fr
	goto ax
ay:
	fu = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = fu | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	cB = cA
	goto az
aB:
	cJ = r
	goto j
aD:
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = fx
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3887(m, bg, 16963210, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bh = bg
		bi = cG
		bj = cH
		bk = cI
		bl = 2
		goto d
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cK = 0
	if E == cK {
		at = cK
		goto c
	}
	cL = 0
	goto Y
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if cO&32768 == 0 {
		goto aL
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u+28)))
	cP = fN
aM:
	fO = *(*int32)(unsafe.Add(a, uint32(ao)))
	O = fO
	ap = cP
	goto ab
aL:
	cP = int32(uint32(cO)>>16) & 15
	goto aM
ac:
	m.StepsLeft = b - 1
	fQ = Fn4667(m, u, O, 6)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fR = m.G1
	if fR == cQ {
		c0 = u
		c1 = O
		c2 = ao
		c3 = bm
		c4 = ap
		c5 = cQ
		goto i
	}
	goto ad
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if cR&32768 == 0 {
		goto aN
	}
	fT = *(*int32)(unsafe.Add(a, uint32(u+28)))
	bn = fT
aO:
	fU = base.B2i32(bn == ap)
	if bn == ap {
		l = O
		goto ag
	}
	bo = bm + 2
	cS = base.B2i32(uint32(bo) < uint32(E))
	if uint32(bo) < uint32(E) {
		cM = cS
		ao = ao + 8
		bm = bo
		cN = fU
		goto Z
	}
	cT = cS
	goto af
aN:
	bn = int32(uint32(cR)>>16) & 15
	goto aO
ah:
	if l&255 != 14 {
		goto aP
	}
aQ:
	P = 0
	fY = m.G0
	bp = fY - 16
	if l == P {
		goto e
	}
	if l&3 != 0 {
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if fZ&31 != 20 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bu = f0
l:
	as = bu
f:
	at = as
	goto c
aP:
	if l == 0 {
		as = l
		goto f
	}
	if l&3 != 0 {
		as = l
		goto f
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if fX&31 != 20 {
		as = l
		goto f
	}
	goto aQ
e:
	if 44799 < uint32(l) {
		goto aR
	}
	cV = 8
aS:
	aq = int32(uint32(l) >> (uint(cV) % 32))
	if aq == 0 {
		bt = P
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(f1) <= uint32(aq) {
		bt = P
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bq
	cW = bq + 20
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+16))))
	if f2&1 == 0 {
		goto aT
	}
	br = cW
aU:
	cX = int32(uint32(aq) >> 9)
	f4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(f4) <= uint32(cX) {
		ar = P
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(br+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f5+cX<<2)))
	if bs == 0 {
		ar = P
		goto n
	}
	cY = bs + 20
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+16))))
	if f6&1 != 0 {
		goto aV
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = f7
aW:
	ar = cZ + aq&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = bp + 12
	if ar == 0 {
		goto aX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	bt = f8
m:
	bu = bt
	goto l
aR:
	cV = 12
	goto aS
aT:
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	br = f3
	goto aU
aV:
	cZ = cY
	goto aW
aX:
	bu = 0
	goto l
L:
	G = 0
	gk = m.G1
	if gk == 2 {
		goto aY
	}
	c6 = G
	p = G
	s = G
	c = a4
	au = G
	c7 = G
	av = bv
aZ:
	gx = m.G1
	if gx == 2 {
		goto a0
	}
	e = G
a1:
	gE = m.G1
	if gE == 0 {
		goto a2
	}
	bw = c6
	w = c7
a3:
	gF = m.G1
	da = 0
	if base.B2i32(gF == da)|base.B2i32(e == da) != 0 {
		goto a4
	}
	bF = bw
a5:
	hB = m.G1
	if hB == 0 {
		goto a6
	}
	U = bF
a7:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 1) != 0 {
		goto a8
	}
	d = au
a9:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 2) != 0 {
		goto ba
	}
	aE = U
bb:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(e == 3) != 0 {
		goto bc
	}
	dy = aE
bd:
	il = m.G1
	if il == 0 {
		goto be
	}
	aF = dy
bf:
	in = m.G1
	if in == 0 {
		goto bg
	}
	aG = aF
bh:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 4) != 0 {
		goto bi
	}
	q = s
bj:
	i0 = m.G1
	if i0 == 0 {
		goto bk
	}
	aK = aG
bl:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 5) != 0 {
		goto bm
	}
	dL = aK
bn:
	jy = m.G1
	if jy == 0 {
		goto bo
	}
	aN = dL
bp:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(e == 6) != 0 {
		goto bq
	}
	b1 = aN
br:
	j6 = m.G1
	if j6 == 0 {
		goto bs
	}
	J = p
bt:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(e == 7) != 0 {
		goto bu
	}
	aQ = b1
bv:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 8) != 0 {
		goto bw
	}
	b6 = aQ
bx:
	kH = m.G1
	if kH == 0 {
		eg = b6
		a0 = J
		L = q
		goto by
	}
	dU = b6
	dV = J
	dW = q
bz:
	kI = m.G1
	if kI == 0 {
		goto bA
	}
	aU = dU
	aV = dV
	K = dW
bB:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 9) != 0 {
		goto bC
	}
	aX = aU
bD:
	lg = m.G1
	if lg == 0 {
		goto bE
	}
	Y = aV
	Z = K
bF:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(e == 10) != 0 {
		goto bG
	}
	cj = aX
bH:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(e == 11) != 0 {
		goto bI
	}
	ef = Z
bJ:
	eg = cj
	a0 = Y
	L = ef
by:
	lS = m.G1
	if lS == 0 {
		goto bK
	}
	ab = eg
bL:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(e == 12) != 0 {
		goto bM
	}
	a1 = c
bN:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(e == 13) != 0 {
		goto bO
	}
bP:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(e == 14) != 0 {
		goto bQ
	}
bR:
	m0 = m.G1
	if m0 == 0 {
		goto bS
	}
bT:
	em = 1
	na = m.G1
	if na == em {
		en = bv
		eo = em
		goto h
	}
	goto M
aY:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 28
	gp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	gr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gu = *(*int32)(unsafe.Add(a, uint32(v)+24))
	gv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c6 = gw
	p = gs
	s = gr
	c = gq
	au = gu
	c7 = gt
	av = gv
	goto aZ
a:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = k
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 28
	goto bT
a0:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	e = gD
	goto a1
a2:
	c8 = m.G0
	c9 = c8 - 32
	m.G0 = c9
	bw = c8
	w = c9
	goto a3
a4:
	bx = 0
	gG = m.G1
	if gG == 2 {
		goto bU
	}
	aw = av
	ax = bx
	Q = bx
bV:
	gO = m.G1
	if gO == 2 {
		goto bW
	}
	t = bx
bX:
	gV = m.G1
	db = 0
	if base.B2i32(gV == db)|base.B2i32(t == db) != 0 {
		goto bY
	}
	ay = aw
bZ:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(t == 1) != 0 {
		goto b0
	}
	n = ay
b1:
	g1 = m.G1
	if g1 == 0 {
		goto b2
	}
	R = ax
b3:
	g3 = m.G1
	if R != 0 {
		goto b4
	}
	dd = 1
b5:
	if dd != 0 {
		goto b6
	}
	H = R
b7:
	g7 = m.G1
	if g7 == 0 {
		goto b8
	}
	bA = Q
b9:
	g9 = m.G1
	if g9|bA == 0 {
		goto ca
	}
	az = bA
cb:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(t == 3) != 0 {
		goto cc
	}
	aA = H
cd:
	hd = m.G1
	if hd == 0 {
		goto ce
	}
	S = aA
	bB = az
cf:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(t == 4) != 0 {
		goto cg
	}
	T = bB
ch:
	hh = m.G1
	if hh == 0 {
		goto ci
	}
	bC = S
cj:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(t == 5) != 0 {
		goto ck
	}
	bD = bC
cl:
	hm = m.G1
	if bD != 0 {
		goto cm
	}
	dh = 1
cn:
	if dh == 0 {
		aB = n
		goto g
	}
	di = bD
	dj = T
co:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(t == 6) != 0 {
		goto cp
	}
	dk = n
cq:
	aB = dk
g:
	hq = m.G1
	if hq == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hA = m.G1
	if hA == 1 {
		f = bw
		g = p
		h = s
		i = c
		j = au
		k = 0
		goto a
	}
	bF = dl
	goto a5
bU:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(by)))
	gM = *(*int32)(unsafe.Add(a, uint32(by)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aw = gL
	ax = gN
	Q = gM
	goto bV
b:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = A
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = x
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = z
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 12
	dl = 0
	goto o
bW:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	t = gU
	goto bX
bY:
	bz = 0
	m.StepsLeft = b - 1
	gW = Fn8603(m, aw, 2865, bz, bz)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		x = aw
		y = ax
		z = Q
		A = bz
		goto b
	}
	ay = gW
	goto bZ
b0:
	m.StepsLeft = b - 1
	gZ = Fn7476(m, ay)
	a = m.M
	b = m.StepsLeft
	dc = 1
	g0 = m.G1
	if g0 == dc {
		x = ay
		y = ax
		z = Q
		A = dc
		goto b
	}
	n = gZ
	goto b1
b2:
	m.StepsLeft = b - 1
	g2 = Fn3515(m)
	a = m.M
	b = m.StepsLeft
	R = g2
	goto b3
b4:
	dd = g3
	goto b5
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(t == 2) != 0 {
		goto cs
	}
	de = R
ct:
	H = de
	goto b7
cs:
	m.StepsLeft = b - 1
	g5 = Fn3511(m)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		x = n
		y = R
		z = Q
		A = 2
		goto b
	}
	de = g5
	goto ct
b8:
	g8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bA = base.B2i32(g8 != 1)
	goto b9
ca:
	m.StepsLeft = b - 1
	df = Fn3459(m, H)
	a = m.M
	b = m.StepsLeft
	dg = base.B2i32(df == 0)
	if df == 0 {
		S = H
		bB = dg
		goto cf
	}
	az = dg
	goto cb
cc:
	m.StepsLeft = b - 1
	hb = Fn7432(m, n)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		x = n
		y = H
		z = az
		A = 3
		goto b
	}
	aA = hb
	goto cd
ce:
	if aA == 0 {
		di = aA
		dj = az
		goto co
	}
	aB = n
	goto g
cg:
	m.StepsLeft = b - 1
	hf = Fn3464(m, n)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		x = n
		y = S
		z = bB
		A = 4
		goto b
	}
	T = hf
	goto ch
ci:
	hi = base.B2i32(S == T)
	if S == T {
		aB = n
		goto g
	}
	bC = hi
	goto cj
ck:
	m.StepsLeft = b - 1
	hk = Fn7432(m, n)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		x = n
		y = bC
		z = T
		A = 5
		goto b
	}
	bD = hk
	goto cl
cm:
	dh = hm
	goto cn
cp:
	m.StepsLeft = b - 1
	ho = Fn7549(m, n)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		x = n
		y = di
		z = dj
		A = 6
		goto b
	}
	dk = ho
	goto cq
cr:
	dl = aB
	goto o
a6:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bF
	U = w + 16
	goto a7
a8:
	aC = 0
	hD = m.G1
	if hD == 2 {
		goto cu
	}
	bG = 16991275
	aD = U
	dm = aC
	bH = aC
	dn = aC
cv:
	hN = m.G1
	if hN == 2 {
		goto cw
	}
	bI = aC
cx:
	hU = m.G1
	if hU == 0 {
		goto cy
	}
	bK = dm
	bL = dn
cz:
	hV = m.G1
	dp = 0
	if base.B2i32(hV == dp)|base.B2i32(bI == dp) != 0 {
		goto cA
	}
	I = bK
cB:
	hY = m.G1
	if hY == 0 {
		goto cC
	}
	bM = bH
cD:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(bI == 1) != 0 {
		goto cE
	}
cF:
	h3 = m.G1
	if h3 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dx = 1
	id = m.G1
	if id == dx {
		f = U
		g = p
		h = s
		i = c
		j = au
		k = dx
		goto a
	}
	d = dw
	goto a9
cu:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 20
	hH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(V)))
	hJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(V)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bG = hI
	aD = hM
	dm = hJ
	bH = hK
	dn = hL
	goto cv
q:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dv
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bL
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 20
	dw = 0
	goto p
cw:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	bI = hT
	goto cx
cy:
	do = m.G0
	bJ = do - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aD
	bK = do
	bL = bJ
	goto cz
cA:
	m.StepsLeft = b - 1
	hW = Fn7448(m, 120)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		dt = bK
		du = bH
		dv = 0
		goto q
	}
	I = hW
	goto cB
cC:
	dq = I + 16
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if hZ&32 != 0 {
		goto cH
	}
	dr = dq
cI:
	bM = dr
	goto cD
cH:
	h0 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = h0
	goto cI
cE:
	m.StepsLeft = b - 1
	Fn7335(m, I, bM, bG, aD)
	a = m.M
	b = m.StepsLeft
	ds = 1
	h2 = m.G1
	if h2 == ds {
		dt = I
		du = bM
		dv = ds
		goto q
	}
	goto cF
cG:
	m.G0 = bL + 16
	dw = I
	goto p
ba:
	m.StepsLeft = b - 1
	ig = Fn110(m, 17010062, c)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = U
		g = p
		h = s
		i = c
		j = d
		k = 2
		goto a
	}
	aE = ig
	goto bb
bc:
	m.StepsLeft = b - 1
	ij = Fn7526(m, d, aE)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		f = aE
		g = p
		h = s
		i = c
		j = d
		k = 3
		goto a
	}
	dy = ij
	goto bd
be:
	im = *(*int32)(unsafe.Add(a, uint32(c)+292))
	aF = base.B2i32(im == 0)
	goto bf
bg:
	if aF != 0 {
		dU = aF
		dV = p
		dW = s
		goto bz
	}
	io = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = io
	goto bh
bi:
	dz = 0
	iq = m.G1
	if iq == 2 {
		goto cJ
	}
	bO = aG
	bP = d
	dA = dz
cK:
	iy = m.G1
	if iy == 2 {
		goto cL
	}
	bQ = dz
cM:
	iF = m.G1
	if iF == 0 {
		goto cN
	}
	aH = bP
	aI = dA
cO:
	iI = m.G1
	dB = 0
	if base.B2i32(iI == dB)|base.B2i32(bQ == dB) != 0 {
		goto cP
	}
	dC = aH
cQ:
	iL = m.G1
	if iL != 0 {
		goto cR
	}
	aJ = aI + 8
cS:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(bQ == 1) != 0 {
		goto cT
	}
	dD = aJ
cU:
	iP = m.G1
	if iP == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iZ = m.G1
	if iZ == 1 {
		f = aG
		g = p
		h = s
		i = c
		j = d
		k = 4
		goto a
	}
	q = dG
	goto bj
cJ:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 12
	iu = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(bN)))
	iw = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = iv
	bP = ix
	dA = iw
	goto cK
s:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = dF
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aI
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	dG = 0
	goto r
cL:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	bQ = iE
	goto cM
cN:
	iG = m.G0
	X = iG - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bP
	iH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = iH
	aH = X + 8
	aI = X
	goto cO
cP:
	m.StepsLeft = b - 1
	iJ = Fn7496(m, aH)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		dE = aH
		dF = 0
		goto s
	}
	dC = iJ
	goto cQ
cR:
	aJ = dC
	goto cS
cT:
	bR = 1
	m.StepsLeft = b - 1
	iN = Fn5978(m, bR, aJ, bO)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == bR {
		dE = aJ
		dF = bR
		goto s
	}
	dD = iN
	goto cU
cV:
	m.G0 = aI + 16
	dG = dD
	goto r
bk:
	i1 = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = i1
	goto bl
bm:
	i3 = m.G1
	if i3 == 2 {
		goto cW
	}
	aL = q
	bU = aK
	aM = 1
cX:
	jb = m.G1
	if jb == 2 {
		goto cY
	}
	bV = 0
cZ:
	ji = m.G1
	dH = 0
	if base.B2i32(ji == dH)|base.B2i32(bV == dH) != 0 {
		goto c0
	}
c1:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(bV == 1) != 0 {
		goto c2
	}
c3:
	jn = m.G1
	if jn == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jx = m.G1
	if jx == 1 {
		f = aK
		g = p
		h = q
		i = c
		j = d
		k = 5
		goto a
	}
	dL = dK
	goto bn
cW:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 12
	i7 = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aL = i8
	bU = i9
	aM = ja
	goto cX
u:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = dJ
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aL
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aM
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	dK = 0
	goto t
cY:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	bV = jh
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn8389(m, aL)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		dJ = 0
		goto u
	}
	goto c1
c2:
	m.StepsLeft = b - 1
	jl = Fn8392(m, aL, bU, aM)
	a = m.M
	b = m.StepsLeft
	dI = 1
	jm = m.G1
	if jm == dI {
		dJ = dI
		goto u
	}
	goto c3
c4:
	dK = aM
	goto t
bo:
	jz = *(*int32)(unsafe.Add(a, _consts[7]))
	aN = jz
	goto bp
bq:
	jB = m.G1
	if jB == 2 {
		goto c5
	}
	aO = q
	bY = aN
	aP = 1
c6:
	jJ = m.G1
	if jJ == 2 {
		goto c7
	}
	bZ = 0
c8:
	jQ = m.G1
	dM = 0
	if base.B2i32(jQ == dM)|base.B2i32(bZ == dM) != 0 {
		goto c9
	}
da:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(bZ == 1) != 0 {
		goto db
	}
dc:
	jV = m.G1
	if jV == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j5 = m.G1
	if j5 == 1 {
		f = aN
		g = p
		h = q
		i = c
		j = d
		k = 6
		goto a
	}
	b1 = dP
	goto br
c5:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 12
	jF = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(bX)))
	jH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aO = jG
	bY = jH
	aP = jI
	goto c6
w:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dO
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = aP
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	dP = 0
	goto v
c7:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	bZ = jP
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn8389(m, aO)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		dO = 0
		goto w
	}
	goto da
db:
	m.StepsLeft = b - 1
	jT = Fn8392(m, aO, bY, aP)
	a = m.M
	b = m.StepsLeft
	dN = 1
	jU = m.G1
	if jU == dN {
		dO = dN
		goto w
	}
	goto dc
dd:
	dP = aP
	goto v
bs:
	j7 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = j7
	goto bt
bu:
	m.StepsLeft = b - 1
	j9 = Fn114(m, c, 10)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		f = b1
		g = J
		h = q
		i = c
		j = d
		k = 7
		goto a
	}
	aQ = j9
	goto bv
bw:
	kc = m.G1
	if kc == 2 {
		goto de
	}
	aR = q
	b3 = J
	aS = aQ
df:
	kk = m.G1
	if kk == 2 {
		goto dg
	}
	b4 = 0
dh:
	kr = m.G1
	dQ = 0
	if base.B2i32(kr == dQ)|base.B2i32(b4 == dQ) != 0 {
		goto di
	}
dj:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(b4 == 1) != 0 {
		goto dk
	}
dl:
	kw = m.G1
	if kw == 0 {
		goto dm
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G1
	if kG == 1 {
		f = aQ
		g = J
		h = q
		i = c
		j = d
		k = 8
		goto a
	}
	b6 = dT
	goto bx
de:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(b2)))
	ki = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aR = kh
	b3 = ki
	aS = kj
	goto df
y:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = dS
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = aS
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 12
	dT = 0
	goto x
dg:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	b4 = kq
	goto dh
di:
	m.StepsLeft = b - 1
	Fn8389(m, aR)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		dS = 0
		goto y
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	ku = Fn8392(m, aR, b3, aS)
	a = m.M
	b = m.StepsLeft
	dR = 1
	kv = m.G1
	if kv == dR {
		dS = dR
		goto y
	}
	goto dl
dm:
	dT = aS
	goto x
bA:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(b7) < uint32(dX) {
		goto dn
	}
	b8 = dX
do:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = b8
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kJ) < uint32(aT) {
		goto dq
	}
dr:
	kL = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = b8
	aV = kL
	K = aT
	goto bB
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b7
	b8 = b7
	goto do
dq:
	dY = aT - 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if kK != 10 {
		aT = dY
		goto dp
	}
	goto dr
bC:
	kN = m.G1
	if kN == 2 {
		goto ds
	}
	aW = K
	ca = aU
	cb = aV
dt:
	kV = m.G1
	kW = m.G1
	if kW == 2 {
		goto du
	}
	dZ = 0
dv:
	if base.B2i32(kV == 0)|base.B2i32(dZ == 0) != 0 {
		goto dw
	}
	d1 = aW
dx:
	k5 = m.G1
	if k5 == 0 {
		goto dy
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lf = m.G1
	if lf == 1 {
		f = aU
		g = aV
		h = K
		i = c
		j = d
		k = 9
		goto a
	}
	aX = d2
	goto bD
ds:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 12
	kR = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(kR)))
	kS = *(*int32)(unsafe.Add(a, uint32(b9)))
	kT = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	aW = kS
	ca = kT
	cb = kU
	goto dt
dz:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = d0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aW
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = cb
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 12
	d2 = 0
	goto z
du:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	dZ = k2
	goto dv
dw:
	d0 = 0
	m.StepsLeft = b - 1
	k3 = Fn7490(m, aW, ca, cb, d0)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dz
	}
	d1 = k3
	goto dx
dy:
	d2 = d1
	goto z
bE:
	d3 = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d4) < uint32(K) {
		goto dA
	}
	ce = d3
dB:
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	d8 = aX + 1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d8
	Y = ce
	Z = d8
	goto bF
dA:
	d5 = d3
	d6 = K
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = d6 - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	d7 = base.B2i32(lh == 10) + d5
	if uint32(d4) < uint32(cd) {
		d5 = d7
		d6 = cd
		goto dC
	}
	ce = d7
	goto dB
bG:
	d9 = 0
	lj = m.G1
	if lj == 2 {
		goto dD
	}
	cf = d
	cg = 16892640
	aa = w
	ea = d9
dE:
	ls = m.G1
	if ls == 2 {
		goto dF
	}
	eb = d9
dG:
	lz = m.G1
	if lz == 0 {
		goto dH
	}
	ci = ea
dI:
	lB = m.G1
	ec = 0
	if base.B2i32(lB == ec)|base.B2i32(eb == ec) != 0 {
		goto dJ
	}
	ed = aa
dK:
	lE = m.G1
	if lE == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lO = m.G1
	if lO == 1 {
		f = aX
		g = Y
		h = Z
		i = c
		j = d
		k = 10
		goto a
	}
	cj = ee
	goto bH
dD:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 16
	ln = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(aY)))
	lp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cf = lo
	cg = lp
	aa = lq
	ea = lr
	goto dE
dM:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = 0
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cf
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ci
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 16
	ee = 0
	goto A
dF:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	eb = ly
	goto dG
dH:
	lA = m.G0
	ch = lA - 16
	m.G0 = ch
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = aa
	ci = ch
	goto dI
dJ:
	m.StepsLeft = b - 1
	lC = Fn7330(m, cf, cg, aa)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		goto dM
	}
	ed = lC
	goto dK
dL:
	m.G0 = ci + 16
	ee = ed
	goto A
bI:
	m.StepsLeft = b - 1
	lQ = Fn111(m, c, d, Y, Z)
	a = m.M
	b = m.StepsLeft
	lR = m.G1
	if lR == 1 {
		f = cj
		g = Y
		h = Z
		i = c
		j = d
		k = 11
		goto a
	}
	ef = lQ
	goto bJ
bK:
	lT = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = lT
	goto bL
bM:
	m.StepsLeft = b - 1
	lV = Fn114(m, c, av)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		f = ab
		g = a0
		h = L
		i = c
		j = d
		k = 12
		goto a
	}
	a1 = lV
	goto bN
bO:
	lY = m.G1
	if lY == 2 {
		goto dN
	}
	a2 = L
	cl = ab
	cm = a1
dO:
	ma = m.G1
	if ma == 2 {
		goto dP
	}
	cn = 0
dQ:
	mh = m.G1
	eh = 0
	if base.B2i32(mh == eh)|base.B2i32(cn == eh) != 0 {
		goto dR
	}
dS:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(cn == 1) != 0 {
		goto dT
	}
dU:
	mm = m.G1
	if mm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mw = m.G1
	if mw == 1 {
		f = ab
		g = a0
		h = L
		i = a1
		j = d
		k = 13
		goto a
	}
	goto bP
dN:
	lZ = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l5 - 12
	l6 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	a2 = l7
	cl = l8
	cm = l9
	goto dO
C:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = ej
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(co))) = a2
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cm
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto B
dP:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cn = mg
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn8389(m, a2)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		ej = 0
		goto C
	}
	goto dS
dT:
	m.StepsLeft = b - 1
	mk = Fn8392(m, a2, cl, cm)
	a = m.M
	b = m.StepsLeft
	ei = 1
	ml = m.G1
	if ml == ei {
		ej = ei
		goto C
	}
	goto dU
bQ:
	my = m.G1
	if my == 2 {
		goto dV
	}
	cp = L
dW:
	mF = m.G1
	mG = m.G1
	if mG == 2 {
		goto dX
	}
	ek = 0
dY:
	if base.B2i32(mF == 0)|base.B2i32(ek == 0) != 0 {
		goto dZ
	}
d0:
	mO = m.G1
	if mO == 0 {
		goto d1
	}
d2:
	mZ = m.G1
	if mZ == 1 {
		f = ab
		g = a0
		h = L
		i = a1
		j = d
		k = 14
		goto a
	}
	goto bR
dV:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 4
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	cp = mE
	goto dW
d3:
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = 0
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	el = 4
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + el
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = cp
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + el
	goto d2
dX:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	ek = mM
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn4028(m, cp, 6, 10)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		goto d3
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, cJ, cK, cL, cM, cN, A, cO, cP, cQ, cR, cS, cT, ah, t, q int32
	var bM, bN, n, cU, cV, cW, cX, cY, cZ, c0, c, c1, bO, bP, a7, o int32
	var c2, bQ, a8, c3, c4, c5, c6, c7, ai, c8, c9, da, db, s, j, bR int32
	var bS, dc, dd, de, df, dg, dh, di, a9, dj, bT, B, u, dk, dl, ba int32
	var bb, C, dm, bU, bV, bc, bW, dn, bd, do, be, bf, dp, dq, aj, ak int32
	var bg, al, dr, bX, ds, dt, bY, D, E, v, F, du, bZ, b0, b1, b2 int32
	var dv, dw, bh, dx, b3, dy, dz, b4, b5, b6, b7, b8, dA, dB, dC, dD int32
	var dE, dF, am, dG, dH, dI, b9, dJ, i, dK, dL, Q, dM, ca, dN, dO int32
	var cb, dP, bi, dQ, bj, dR, dS, an, dT, dU, dV, bk, dW, ao, dX, dY int32
	var R, dZ, cc, d0, d1, d2, bl, d3, bm, d4, d5, ap, d6, d7, d8, aq int32
	var d9, cd, bn, ea, S, eb, ec, ed, ee, ef, G, eg, eh, ei, ej, ek int32
	var el, bo, H, ar, ce, as, at, em, en, eo, ep, eq, er, es, T, et int32
	var eu, au, av, w, ev, cf, ew, ex, cg, ey, ez, aw, eA, ch, eB, eC int32
	var bp, ci, eD, eE, cj, ck, eF, ax, ay, az, eG, eH, eI, U, eJ, bq int32
	var eK, eL, aA, eM, eN, eO, aB, eP, cl, aC, aD, aE, aF, aG, eQ, eR int32
	var eS, eT, eU, eV, I, eW, eX, eY, cm, eZ, l, e0, e1, V, e2, cn int32
	var e3, e4, e5, br, e6, aH, e7, J, e8, co, e9, fa, aI, fb, fc, fd int32
	var W, fe, cp, ff, fg, fh, bs, fi, aJ, fj, x, fk, cq, fl, fm, aK int32
	var fn, fo, fp, X, fq, cr, fr, fs, ft, bt, fu, bu, fv, fw, aL, fx int32
	var fy, fz, cs, Y, p, k, fA, fB, Z, fC, ct, fD, fE, fF, bv, fG int32
	var bw, fH, fI, aM, fJ, fK, fL, bx, fM, by, fN, fO, aa, fP, cu, fQ int32
	var fR, fS, bz, fT, bA, fU, fV, aN, fW, fX, fY, aO, fZ, f0, bB, f1 int32
	var ab, f2, f3, f4, f5, f6, K, f7, f8, f9, ga, gb, gc, bC, L, aP int32
	var cv, aQ, aR, gd, ge, gf, gg, gh, gi, gj, ac, gk, gl, aS, aT, y int32
	var gm, cw, gn, gp, cx, gq, gr, aU, gs, cy, gt, gu, bD, cz, gv, gw int32
	var cA, cB, gx, aV, aW, aX, gy, gz, gA, ad, gB, bE, gC, gD, aY, gE int32
	var gF, gG, aZ, gH, cC, a0, a1, a2, a3, a4, gI, gJ, gK, gL, gM, gN int32
	var N, gO, gP, gQ, cD, gR, r, gS, gT, ae, gU, cE, gV, gW, gX, bF int32
	var gY, a5, gZ, z, g0, cF, g1, g2, bG, g3, g4, af, g5, cG, g6, g7 int32
	var g8, bH, g9, a6, ha, hb, cH, hc, hd, bI, he, hf, ag, hg, cI, hh int32
	var hi, hj, bJ, hk, bK, hl, hm, bL, hn, ho, hp, hq, d, e, f, g int32
	var h, hr, hs, ht, hu, hv, hw, O, hx, hy, hz int32
	_ = ho
	P = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	ah = l0
	t = l1
	q = P
	bM = P
	bN = P
	n = P
n:
	cU = m.G1
	if cU == 2 {
		goto o
	}
	c = P
p:
	c1 = m.G1
	if c1 == 0 {
		goto q
	}
	a7 = bM
	o = bN
r:
	c2 = m.G1
	bQ = 0
	if base.B2i32(c2 == bQ)|base.B2i32(c == bQ) != 0 {
		goto s
	}
	i = a7
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	Q = ah
v:
	dM = m.G1
	if Q != 0 {
		goto w
	}
	ca = 1
x:
	if ca != 0 {
		goto y
	}
	bj = Q
z:
	dR = m.G1
	if dR == 0 {
		goto A
	}
	an = bj
B:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
	bk = an
D:
	dW = m.G1
	if dW != 0 {
		goto E
	}
	ao = base.B2i32(bk == 2)
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	R = ao
H:
	dZ = m.G1
	if R != 0 {
		goto I
	}
	cc = 1
J:
	if cc != 0 {
		goto K
	}
	bm = R
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	ap = bm
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
	aq = ap
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	bn = aq
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 5) != 0 {
		goto S
	}
	l = bn
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	V = q
V:
	e2 = m.G1
	if V != 0 {
		goto W
	}
	cn = 1
X:
	if cn != 0 {
		goto Y
	}
	aH = V
Z:
	e7 = m.G1
	if e7 == 0 {
		goto aa
	}
	J = n
ab:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(c == 7) != 0 {
		goto ac
	}
	aI = aH
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
	W = aI
af:
	fe = m.G1
	if W != 0 {
		goto ag
	}
	cp = 1
ah:
	if cp != 0 {
		goto ai
	}
	aJ = W
aj:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	x = J
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 9) != 0 {
		goto am
	}
	aK = aJ
an:
	fn = m.G1
	if fn == 0 {
		goto ao
	}
	X = aK
ap:
	fq = m.G1
	if X != 0 {
		goto aq
	}
	cr = 1
ar:
	if cr != 0 {
		goto as
	}
	bu = X
at:
	fv = m.G1
	if fv == 0 {
		goto au
	}
	aL = bu
av:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 11) != 0 {
		goto aw
	}
	cs = l
ax:
	Y = cs
	p = aL
	k = x
d:
	fA = m.G1
	if fA == 0 {
		goto ay
	}
	Z = Y
az:
	fC = m.G1
	if Z != 0 {
		goto aA
	}
	ct = 1
aB:
	if ct != 0 {
		goto aC
	}
	bw = Z
aD:
	fH = m.G1
	if fH == 0 {
		goto aE
	}
	aM = bw
aF:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 13) != 0 {
		goto aG
	}
	bx = aM
aH:
	fM = m.G1
	if fM != 0 {
		goto aI
	}
	by = base.B2i32(bx == 2)
aJ:
	fN = m.G1
	if fN == 0 {
		goto aK
	}
	aa = by
aL:
	fP = m.G1
	if aa != 0 {
		goto aM
	}
	cu = 1
aN:
	if cu != 0 {
		goto aO
	}
	bA = aa
aP:
	fU = m.G1
	if fU == 0 {
		goto aQ
	}
	aN = bA
aR:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 15) != 0 {
		goto aS
	}
	aO = aN
aT:
	fZ = m.G1
	if fZ == 0 {
		goto aU
	}
	bB = aO
aV:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(c == 16) != 0 {
		goto aW
	}
	r = bB
aX:
	gS = m.G1
	if gS == 0 {
		goto aY
	}
	ae = i
aZ:
	gU = m.G1
	if ae != 0 {
		goto a0
	}
	cE = 1
a1:
	if cE != 0 {
		goto a2
	}
	a5 = ae
a3:
	gZ = m.G1
	if gZ == 0 {
		goto a4
	}
	z = p
a5:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(c == 18) != 0 {
		goto a6
	}
	bG = a5
a7:
	g3 = m.G1
	if g3 == 0 {
		goto a8
	}
	af = bG
a9:
	g5 = m.G1
	if af != 0 {
		goto ba
	}
	cG = 1
bb:
	if cG != 0 {
		goto bc
	}
	a6 = af
bd:
	ha = m.G1
	if ha == 0 {
		goto be
	}
bf:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(c == 20) != 0 {
		goto bg
	}
	bI = a6
bh:
	he = m.G1
	if he == 0 {
		goto bi
	}
	ag = bI
bj:
	hg = m.G1
	if ag != 0 {
		goto bk
	}
	cI = 1
bl:
	if cI != 0 {
		goto bm
	}
	bK = ag
bn:
	hl = m.G1
	if hl == 0 {
		goto bo
	}
	bL = bK
bp:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(c == 22) != 0 {
		goto bq
	}
b:
	hq = m.G1
	if hq == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ah = cO
	t = cT
	q = cP
	bM = cQ
	bN = cR
	n = cS
	goto n
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = h
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = g
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	m.StepsLeft = b
	return 0
o:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c = c0
	goto p
q:
	bO = m.G0
	bP = bO + -64
	m.G0 = bP
	a7 = bO
	o = bP
	goto r
s:
	a8 = 0
	c3 = m.G1
	if c3 == 2 {
		goto bs
	}
	s = 1
	j = ah
	bR = a8
	bS = a8
bt:
	dc = m.G1
	if dc == 2 {
		goto bu
	}
	a9 = a8
bv:
	dj = m.G1
	if dj == 0 {
		goto bw
	}
	B = bR
	u = bS
bx:
	dk = m.G1
	if dk == 0 {
		goto by
	}
	aj = s
	ak = j
	bg = B
	al = u
bz:
	dr = m.G1
	bX = 0
	if base.B2i32(dr == bX)|base.B2i32(a9 == bX) != 0 {
		goto bA
	}
	bY = bg
bB:
	D = aj
	E = ak
	v = bY
	F = al
c:
	du = m.G1
	if du == 0 {
		goto bC
	}
	bZ = D
	b0 = E
	b1 = v
	b2 = F
bD:
	dv = m.G1
	if dv == 0 {
		goto bE
	}
	bh = bZ
bF:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(a9 == 1) != 0 {
		goto bG
	}
bH:
	dz = m.G1
	if dz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		d = ah
		e = q
		f = a7
		g = n
		h = 0
		goto a
	}
	i = b9
	goto t
bs:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = c8
	j = db
	bR = c9
	bS = da
	goto bt
h:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = b8
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b7
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	b9 = 0
	goto g
bu:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto bv
bw:
	bT = 2
	B = bT
	u = base.B2i32(j == bT)
	goto bx
by:
	if u != 0 {
		D = s
		E = j
		v = B
		F = u
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if dl == 0 {
		bZ = s
		b0 = j
		b1 = B
		b2 = u
		goto bD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if ba <= s {
		D = s
		E = j
		v = B
		F = u
		goto c
	}
	if s < 0 {
		goto bJ
	}
	C = s
bK:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dm&32 == 0 {
		goto bL
	}
	bW = 2
	dn = *(*int32)(unsafe.Add(a, uint32(j+44)))
	bd = *(*int32)(unsafe.Add(a, uint32(dn+C<<(uint(bW)%32))))
	if bd == -1 {
		D = C
		E = j
		v = bW
		F = bd
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(j+48)))
	be = bd
	bf = do
bM:
	dp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(bf+C<<2)))
	aj = dq - be
	ak = dp
	bg = bf
	al = be
	goto bz
bJ:
	bb = s + ba
	if bb <= 0 {
		D = bb
		E = j
		v = B
		F = u
		goto c
	}
	C = bb
	goto bK
bL:
	bU = 2
	bV = j + 36
	bc = *(*int32)(unsafe.Add(a, uint32(bV+C<<(uint(bU)%32))))
	if bc == -1 {
		D = C
		E = j
		v = bU
		F = bc
		goto c
	}
	be = bc
	bf = bV + ba<<2
	goto bM
bA:
	m.StepsLeft = b - 1
	ds = Fn7511(m, ak, al, aj)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		b4 = aj
		b5 = ak
		b6 = bg
		b7 = al
		b8 = 0
		goto h
	}
	bY = ds
	goto bB
bC:
	b9 = v
	goto g
bE:
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = dw
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3887(m, bh, 16908104, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dy = m.G1
	if dy == b3 {
		b4 = bh
		b5 = b0
		b6 = b1
		b7 = b2
		b8 = b3
		goto h
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dL = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = dL
	goto v
w:
	ca = dM
	goto x
y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 1) != 0 {
		goto bN
	}
	bi = Q
bO:
	dQ = m.G1
	if dQ == 0 {
		goto bP
	}
bQ:
	bj = bi
	goto z
bN:
	m.StepsLeft = b - 1
	dO = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	cb = 1
	dP = m.G1
	if dP == cb {
		d = Q
		e = q
		f = i
		g = n
		h = cb
		goto a
	}
	bi = dO
	goto bO
bP:
	*(*int32)(unsafe.Add(a, _consts[10])) = bi
	goto bQ
A:
	m.StepsLeft = b - 1
	dS = Fn7835(m, bj)
	a = m.M
	b = m.StepsLeft
	an = dS
	goto B
C:
	m.StepsLeft = b - 1
	dU = Fn4652(m, t, an)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = an
		e = q
		f = i
		g = n
		h = 2
		goto a
	}
	bk = dU
	goto D
E:
	ao = bk
	goto F
G:
	if ao != 0 {
		Y = ao
		p = q
		k = n
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, _consts[12]))
	R = dY
	goto H
I:
	cc = dZ
	goto J
K:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 3) != 0 {
		goto bR
	}
	bl = R
bS:
	d3 = m.G1
	if d3 == 0 {
		goto bT
	}
bU:
	bm = bl
	goto L
bR:
	m.StepsLeft = b - 1
	d1 = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = R
		e = q
		f = i
		g = n
		h = 3
		goto a
	}
	bl = d1
	goto bS
bT:
	*(*int32)(unsafe.Add(a, _consts[12])) = bl
	goto bU
M:
	m.StepsLeft = b - 1
	d5 = Fn7835(m, bm)
	a = m.M
	b = m.StepsLeft
	ap = d5
	goto N
O:
	m.StepsLeft = b - 1
	d7 = Fn4652(m, t, ap)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		d = ap
		e = q
		f = i
		g = n
		h = 4
		goto a
	}
	aq = d7
	goto P
Q:
	cd = base.B2i32(aq != 2)
	if aq != 2 {
		Y = cd
		p = q
		k = n
		goto d
	}
	bn = cd
	goto R
S:
	S = 0
	eb = m.G1
	if eb == 2 {
		goto bV
	}
	bo = i
	H = 10
	ar = S
	ce = S
	as = S
	at = S
bW:
	em = m.G1
	if em == 2 {
		goto bX
	}
	T = S
bY:
	et = m.G1
	if et == 0 {
		goto bZ
	}
	av = bo
	w = ce
b0:
	ev = m.G1
	cf = 0
	if base.B2i32(ev == cf)|base.B2i32(T == cf) != 0 {
		goto b1
	}
	cg = av
b2:
	ey = m.G1
	if ey == 0 {
		goto b3
	}
	aw = cg
b4:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(T == 1) != 0 {
		goto b5
	}
b6:
	eC = m.G1
	if eC == 0 {
		goto b7
	}
	ax = aw
	ay = as
	az = at
b8:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(T == 2) != 0 {
		goto b9
	}
	U = ax
ca:
	eJ = m.G1
	if eJ != 0 {
		goto cb
	}
	bq = base.B2i32(ar == 0)
cc:
	eK = m.G1
	if eK == 0 {
		goto cd
	}
	aA = U
ce:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(T == 3) != 0 {
		goto cf
	}
cg:
	eO = m.G1
	if eO == 0 {
		goto ch
	}
	aB = aA
i:
	eP = m.G1
	if eP == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		d = bn
		e = q
		f = i
		g = n
		h = 5
		goto a
	}
	l = cm
	goto T
bV:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 24
	ef = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(G)+20))
	el = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bo = eg
	H = el
	ar = eh
	ce = ei
	as = ej
	at = ek
	goto bW
e:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aG
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aF
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	cm = 0
	goto j
bX:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	T = es
	goto bY
bZ:
	eu = m.G0
	au = eu - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bo
	av = au + 12
	w = au
	goto b0
b1:
	m.StepsLeft = b - 1
	ew = Fn7496(m, av)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aC = av
		aD = H
		aE = as
		aF = at
		aG = 0
		goto e
	}
	cg = ew
	goto b2
b3:
	ez = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aw = ez
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn7500(m, aw)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eB = m.G1
	if eB == ch {
		aC = aw
		aD = H
		aE = as
		aF = at
		aG = ch
		goto e
	}
	goto b6
b7:
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = bp + 16
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if eD&32 != 0 {
		goto cj
	}
	cj = ci
ck:
	if ar != 0 {
		goto cl
	}
	ck = w + 8
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	ax = eF
	ay = cj
	az = ck
	goto b8
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = eE
	goto ck
cl:
	ck = 0
	goto cm
b9:
	m.StepsLeft = b - 1
	eH = Fn3176(m, ay, ax, az, 0, H, 7)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aC = ax
		aD = H
		aE = ay
		aF = az
		aG = 2
		goto e
	}
	U = eH
	goto ca
cb:
	bq = H
	goto cc
cd:
	if bq != 0 {
		aB = U
		goto i
	}
	if U != 2 {
		aB = U
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aA = eL
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3181(m, aA)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aC = aA
		aD = bq
		aE = ay
		aF = az
		aG = 3
		goto e
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.G0 = w + 16
	if aB == 2 {
		goto cn
	}
	cl = aB
co:
	cm = cl
	goto j
cn:
	cl = 1
	goto co
U:
	e1 = *(*int32)(unsafe.Add(a, _consts[13]))
	V = e1
	goto V
W:
	cn = e2
	goto X
Y:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 6) != 0 {
		goto cp
	}
	br = V
cq:
	e6 = m.G1
	if e6 == 0 {
		goto cr
	}
cs:
	aH = br
	goto Z
cp:
	m.StepsLeft = b - 1
	e4 = Fn7829(m, 16939813, 2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = l
		e = V
		f = i
		g = n
		h = 6
		goto a
	}
	br = e4
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[13])) = br
	goto cs
aa:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 3
	J = o + 48
	goto ab
ac:
	co = 1
	m.StepsLeft = b - 1
	e9 = Fn8516(m, l, aH, co, J)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == co {
		d = l
		e = aH
		f = i
		g = J
		h = 7
		goto a
	}
	aI = e9
	goto ad
ae:
	fc = base.B2i32(aI == 0)
	if aI == 0 {
		Y = l
		p = fc
		k = J
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, _consts[14]))
	W = fd
	goto af
ag:
	cp = fe
	goto ah
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 8) != 0 {
		goto ct
	}
	bs = W
cu:
	fi = m.G1
	if fi == 0 {
		goto cv
	}
cw:
	aJ = bs
	goto aj
ct:
	m.StepsLeft = b - 1
	fg = Fn7829(m, 16939914, 2)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		d = l
		e = W
		f = i
		g = J
		h = 8
		goto a
	}
	bs = fg
	goto cu
cv:
	*(*int32)(unsafe.Add(a, _consts[14])) = bs
	goto cw
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 63
	x = o + 32
	goto al
am:
	cq = 1
	m.StepsLeft = b - 1
	fl = Fn8516(m, l, aJ, cq, x)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cq {
		d = l
		e = aJ
		f = i
		g = x
		h = 9
		goto a
	}
	aK = fl
	goto an
ao:
	fo = base.B2i32(aK == 0)
	if aK == 0 {
		Y = l
		p = fo
		k = x
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, _consts[15]))
	X = fp
	goto ap
aq:
	cr = fq
	goto ar
as:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 10) != 0 {
		goto cx
	}
	bt = X
cy:
	fu = m.G1
	if fu == 0 {
		goto cz
	}
cA:
	bu = bt
	goto at
cx:
	m.StepsLeft = b - 1
	fs = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		d = l
		e = X
		f = i
		g = x
		h = 10
		goto a
	}
	bt = fs
	goto cy
cz:
	*(*int32)(unsafe.Add(a, _consts[15])) = bt
	goto cA
au:
	m.StepsLeft = b - 1
	fw = Fn7835(m, bu)
	a = m.M
	b = m.StepsLeft
	aL = fw
	goto av
aw:
	m.StepsLeft = b - 1
	fy = Fn4667(m, t, aL, l)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = l
		e = aL
		f = i
		g = x
		h = 11
		goto a
	}
	cs = fy
	goto ax
ay:
	fB = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = fB
	goto az
aA:
	ct = fC
	goto aB
aC:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 12) != 0 {
		goto cB
	}
	bv = Z
cC:
	fG = m.G1
	if fG == 0 {
		goto cD
	}
cE:
	bw = bv
	goto aD
cB:
	m.StepsLeft = b - 1
	fE = Fn7829(m, 16781452, 4)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		d = Z
		e = p
		f = i
		g = k
		h = 12
		goto a
	}
	bv = fE
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[16])) = bv
	goto cE
aE:
	m.StepsLeft = b - 1
	fI = Fn7835(m, bw)
	a = m.M
	b = m.StepsLeft
	aM = fI
	goto aF
aG:
	m.StepsLeft = b - 1
	fK = Fn4652(m, t, aM)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = aM
		e = p
		f = i
		g = k
		h = 13
		goto a
	}
	bx = fK
	goto aH
aI:
	by = bx
	goto aJ
aK:
	if by != 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = fO
	goto aL
aM:
	cu = fP
	goto aN
aO:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 14) != 0 {
		goto cF
	}
	bz = aa
cG:
	fT = m.G1
	if fT == 0 {
		goto cH
	}
cI:
	bA = bz
	goto aP
cF:
	m.StepsLeft = b - 1
	fR = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = aa
		e = p
		f = i
		g = k
		h = 14
		goto a
	}
	bz = fR
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[17])) = bz
	goto cI
aQ:
	m.StepsLeft = b - 1
	fV = Fn7835(m, bA)
	a = m.M
	b = m.StepsLeft
	aN = fV
	goto aR
aS:
	m.StepsLeft = b - 1
	fX = Fn4652(m, t, aN)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		d = aN
		e = p
		f = i
		g = k
		h = 15
		goto a
	}
	aO = fX
	goto aT
aU:
	f0 = base.B2i32(aO != 2)
	if aO != 2 {
		goto b
	}
	bB = f0
	goto aV
aW:
	ab = 0
	f2 = m.G1
	if f2 == 2 {
		goto cJ
	}
	bC = i
	L = 10
	aP = ab
	cv = ab
	aQ = ab
	aR = ab
cK:
	gd = m.G1
	if gd == 2 {
		goto cL
	}
	ac = ab
cM:
	gk = m.G1
	if gk == 0 {
		goto cN
	}
	aT = bC
	y = cv
cO:
	gm = m.G1
	cw = 0
	if base.B2i32(gm == cw)|base.B2i32(ac == cw) != 0 {
		goto cP
	}
	cx = aT
cQ:
	gq = m.G1
	if gq == 0 {
		goto cR
	}
	aU = cx
cS:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(ac == 1) != 0 {
		goto cT
	}
cU:
	gu = m.G1
	if gu == 0 {
		goto cV
	}
	aV = aU
	aW = aQ
	aX = aR
cW:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(ac == 2) != 0 {
		goto cX
	}
	ad = aV
cY:
	gB = m.G1
	if gB != 0 {
		goto cZ
	}
	bE = base.B2i32(aP == 0)
c0:
	gC = m.G1
	if gC == 0 {
		goto c1
	}
	aY = ad
c2:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(ac == 3) != 0 {
		goto c3
	}
c4:
	gG = m.G1
	if gG == 0 {
		goto c5
	}
	aZ = aY
k:
	gH = m.G1
	if gH == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		d = bB
		e = p
		f = i
		g = k
		h = 16
		goto a
	}
	r = cD
	goto aX
cJ:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(K)))
	f8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bC = f7
	L = gc
	aP = f8
	cv = f9
	aQ = ga
	aR = gb
	goto cK
f:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = a4
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = a3
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	cD = 0
	goto l
cL:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	ac = gj
	goto cM
cN:
	gl = m.G0
	aS = gl - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bC
	aT = aS + 12
	y = aS
	goto cO
cP:
	m.StepsLeft = b - 1
	gn = Fn7496(m, aT)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		a0 = aT
		a1 = L
		a2 = aQ
		a3 = aR
		a4 = 0
		goto f
	}
	cx = gn
	goto cQ
cR:
	gr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aU = gr
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn7500(m, aU)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gt = m.G1
	if gt == cy {
		a0 = aU
		a1 = L
		a2 = aQ
		a3 = aR
		a4 = cy
		goto f
	}
	goto cU
cV:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = bD + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if gv&32 != 0 {
		goto c7
	}
	cA = cz
c8:
	if aP != 0 {
		goto c9
	}
	cB = y + 8
da:
	gx = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	aV = gx
	aW = cA
	aX = cB
	goto cW
c7:
	gw = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = gw
	goto c8
c9:
	cB = 0
	goto da
cX:
	m.StepsLeft = b - 1
	gz = Fn3176(m, aW, aV, aX, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		a0 = aV
		a1 = L
		a2 = aW
		a3 = aX
		a4 = 2
		goto f
	}
	ad = gz
	goto cY
cZ:
	bE = L
	goto c0
c1:
	if bE != 0 {
		aZ = ad
		goto k
	}
	if ad != 2 {
		aZ = ad
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aY = gD
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3181(m, aY)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		a0 = aY
		a1 = bE
		a2 = aW
		a3 = aX
		a4 = 3
		goto f
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = y + 16
	if aZ == 2 {
		goto db
	}
	cC = aZ
dc:
	cD = cC
	goto l
db:
	cC = 1
	goto dc
aY:
	gT = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = gT
	goto aZ
a0:
	cE = gU
	goto a1
a2:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 17) != 0 {
		goto dd
	}
	bF = ae
de:
	gY = m.G1
	if gY == 0 {
		goto df
	}
dg:
	a5 = bF
	goto a3
dd:
	m.StepsLeft = b - 1
	gW = Fn7829(m, 16939813, 2)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		d = r
		e = p
		f = ae
		g = k
		h = 17
		goto a
	}
	bF = gW
	goto de
df:
	*(*int32)(unsafe.Add(a, _consts[18])) = bF
	goto dg
a4:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	z = o + 16
	goto a5
a6:
	cF = 1
	m.StepsLeft = b - 1
	g1 = Fn8516(m, r, a5, cF, z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == cF {
		d = r
		e = z
		f = a5
		g = k
		h = 18
		goto a
	}
	bG = g1
	goto a7
a8:
	if bG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[19]))
	af = g4
	goto a9
ba:
	cG = g5
	goto bb
bc:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 19) != 0 {
		goto dh
	}
	bH = af
di:
	g9 = m.G1
	if g9 == 0 {
		goto dj
	}
dk:
	a6 = bH
	goto bd
dh:
	m.StepsLeft = b - 1
	g7 = Fn7829(m, 16939914, 2)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		d = r
		e = z
		f = af
		g = k
		h = 19
		goto a
	}
	bH = g7
	goto di
dj:
	*(*int32)(unsafe.Add(a, _consts[19])) = bH
	goto dk
be:
	*(*int32)(unsafe.Add(a, uint32(o))) = 49
	goto bf
bg:
	cH = 1
	m.StepsLeft = b - 1
	hc = Fn8516(m, r, a6, cH, o)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cH {
		d = r
		e = z
		f = a6
		g = k
		h = 20
		goto a
	}
	bI = hc
	goto bh
bi:
	if bI == 0 {
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, _consts[20]))
	ag = hf
	goto bj
bk:
	cI = hg
	goto bl
bm:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 21) != 0 {
		goto dl
	}
	bJ = ag
dm:
	hk = m.G1
	if hk == 0 {
		goto dn
	}
do:
	bK = bJ
	goto bn
dl:
	m.StepsLeft = b - 1
	hi = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		d = r
		e = z
		f = ag
		g = k
		h = 21
		goto a
	}
	bJ = hi
	goto dm
dn:
	*(*int32)(unsafe.Add(a, _consts[20])) = bJ
	goto do
bo:
	m.StepsLeft = b - 1
	hm = Fn7835(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = hm
	goto bp
bq:
	m.StepsLeft = b - 1
	ho = Fn4667(m, t, bL, r)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		d = r
		e = z
		f = bL
		g = k
		h = 22
		goto a
	}
	goto b
br:
	m.G0 = o - -64
	m.StepsLeft = b
	return 1
}
func Fn1280(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, cP, cQ, cR, cS, cT, w, cU, cV, cW, cX, cY, cZ, c0, c1, J int32
	var bu, aV, aW, bv, bw, Q, ad, c2, c3, c4, c5, c6, c7, c8, f, c9 int32
	var da, bx, by, u, aX, q, db, dc, bz, bA, dd, x, R, b, ae, de int32
	var bB, bC, df, dg, dh, di, dj, dk, dl, y, dm, dn, do, dp, dq, dr int32
	var ds, bD, dt, bE, du, dv, dw, bF, dx, dy, bG, bH, dz, dA, dB, dC int32
	var dD, dE, bI, dF, dG, dH, dI, dJ, bJ, dK, d, dL, af, dM, S, ag int32
	var dN, aY, dO, dP, bK, dQ, bL, dR, T, ah, ai, dS, aj, dT, aZ, dU int32
	var dV, dW, dX, dY, bM, dZ, d0, ak, bN, d1, d2, d3, d4, d5, d6, d7 int32
	var bO, d8, bP, C, bQ, d9, ea, eb, bR, ec, ed, a0, ee, bS, ef, eg int32
	var eh, ei, ej, ek, el, bT, em, en, eo, bU, ep, bV, a1, a2, eq, s int32
	var e, bW, p, er, es, et, al, t, eu, am, ev, a3, ew, ex, ey, ez int32
	var eA, bX, eB, eC, an, bY, eD, eE, eF, eG, eH, eI, eJ, bZ, eK, b0 int32
	var D, b1, eL, eM, eN, b2, eO, eP, a4, eQ, b3, eR, eS, eT, eU, eV int32
	var eW, eX, b4, eY, eZ, e0, b5, e1, b6, b7, e2, ao, e3, b8, e4, e5 int32
	var a5, e6, b9, e7, ca, U, K, e8, cb, e9, fa, fb, fc, ap, fd, fe int32
	var a6, ff, fg, fh, cc, aq, E, fi, ar, fj, cd, ce, fk, fl, cf, as int32
	var a7, at, fm, fn, fo, cg, a8, au, av, fp, fq, ch, aw, ax, ay, fr int32
	var fs, ft, ci, a9, ba, fu, V, fv, bb, cj, az, W, bc, aA, fw, ck int32
	var cl, fx, fy, cm, aB, bd, fz, fA, cn, co, fB, cp, fC, cq, aC, aD int32
	var z, r, fD, fE, fF, aE, L, fG, X, fH, cr, fI, fJ, fK, be, fL int32
	var bf, fM, aF, fN, bg, fO, fP, fQ, fR, fS, cs, fT, fU, aG, ct, fV int32
	var fW, fX, fY, fZ, f0, f1, cu, f2, cv, F, cw, f3, f4, f5, cx, f6 int32
	var f7, bh, f8, cy, f9, ga, gb, gc, gd, ge, gf, cz, gg, gh, gi, cA int32
	var gj, cB, gk, aH, cC, gl, gm, cD, gn, aI, Y, A, gp, gq, gr, gs int32
	var G, gt, cE, gu, gv, gw, bi, gx, bj, gy, aJ, gz, gA, gB, gC, gD int32
	var bk, gE, gF, gG, aK, bl, cF, gH, gI, gJ, gK, gL, gM, gN, cG, gO int32
	var gP, bm, gQ, cH, cI, gR, gS, cJ, gT, gU, gV, gW, gX, gY, gZ, bn int32
	var g0, g1, g2, cK, g3, bo, g4, aL, Z, aa, g5, g6, g7, g8, g9, ab int32
	var ha, cL, hb, H, hc, cM, hd, he, hf, cN, aM, bp, aN, hg, hh, hi int32
	var N, I, O, P, hj, cO, bq, br, bs, hk, hl, aO, hm, hn, ho, aP int32
	var aQ, aR, aS, ac, aT, aU, hp, bt, hq, hr, g, h, i, j, k, l int32
	var n, o, hs, ht, hu, hv, hw, hx, B, hy, hz, hA int32
	v = 0
	cP = m.G1
	if cP == 2 {
		goto o
	}
	J = l0
	bu = v
	aV = v
	aW = v
	bv = v
	bw = v
	Q = v
	ad = v
p:
	c2 = m.G1
	if c2 == 2 {
		goto q
	}
	f = v
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	u = bu
	aX = bv
	q = bw
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	x = J
	R = aV
	b = aW
	ae = aX
v:
	de = m.G1
	bB = 0
	if base.B2i32(de == bB)|base.B2i32(f == bB) != 0 {
		goto w
	}
	d = ad
x:
	dL = m.G1
	if dL != 0 {
		goto y
	}
	af = base.B2i32(d == 2)
z:
	dM = m.G1
	if dM == 0 {
		goto A
	}
	S = af
	ag = Q
B:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	bK = ag
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
	T = u
	ah = R
	ai = bK
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	aj = ai
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	bV = ah
J:
	a1 = bV
	a2 = aj
K:
	eq = m.G1
	if eq|T == 0 {
		aP = x
		aQ = T
		aR = a1
		aS = b
		ac = S
		aT = a2
		aU = d
		goto c
	}
	s = T
	e = a1
	bW = S
	p = a2
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	al = x
	t = bW
N:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	am = al
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	b6 = am
R:
	b7 = b6
S:
	e2 = m.G1
	if e2 != 0 {
		goto T
	}
	ao = base.B2i32(e == 2)
U:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	a5 = ao
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	U = a5
	K = s
Y:
	e8 = m.G1
	if U != 0 {
		goto Z
	}
	cb = 1
aa:
	if cb != 0 {
		goto ab
	}
ac:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	ap = 16384 - K
ae:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
ag:
	a6 = ap
ah:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	fh = m.G1
	if fh == 0 {
		goto ak
	}
	aq = a6
	E = K
al:
	fi = m.G1
	if fi == 0 {
		goto am
	}
	as = aq
	a7 = E
	at = t
an:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	cg = as
ap:
	a8 = cg
	au = a7
	av = at
e:
	fp = m.G1
	if fp == 0 {
		goto aq
	}
	aw = a8
	ax = au
	ay = av
ar:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	ft = m.G1
	if ft == 0 {
		aC = aw
		aD = ax
		z = e
		r = ay
		goto d
	}
	ci = aw
	a9 = ax
	ba = ay
au:
	fu = m.G1
	if fu == 0 {
		goto av
	}
	az = ci
	W = a9
	bc = e
	aA = ba
aw:
	fw = m.G1
	if fw == 0 {
		goto ax
	}
	aB = bc
	bd = aA
ay:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
aA:
	cn = aB
	co = bd
aB:
	fB = m.G1
	if fB == 0 {
		goto aC
	}
	cq = az
aD:
	aC = cq
	aD = W
	z = cn
	r = co
d:
	fD = m.G1
	if fD == 0 {
		goto aE
	}
	aE = aC
	L = aD
aF:
	fG = m.G1
	if fG == 0 {
		goto aG
	}
	X = aE
aH:
	fH = m.G1
	if X != 0 {
		goto aI
	}
	cr = 1
aJ:
	if cr != 0 {
		goto aK
	}
	bf = L
aL:
	fM = m.G1
	if fM != 0 {
		goto aM
	}
	aF = q + 12
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 11) != 0 {
		goto aO
	}
	cB = aF
aP:
	gk = m.G1
	if gk == 0 {
		goto aQ
	}
	aI = cB
	Y = bf
	A = z
aR:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	gr = m.G1
	if gr == 0 {
		goto aU
	}
	G = aI
aV:
	gt = m.G1
	if G != 0 {
		goto aW
	}
	cE = 1
aX:
	if cE != 0 {
		goto aY
	}
	bj = Y
aZ:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 14) != 0 {
		goto a0
	}
	bo = bj
a1:
	g4 = m.G1
	if g4 == 0 {
		N = G
		I = bo
		O = A
		P = r
		goto b
	}
	aL = G
	Z = bo
	aa = A
a2:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(f == 15) != 0 {
		goto a3
	}
a4:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 16) != 0 {
		goto a5
	}
	ab = Z
a6:
	ha = m.G1
	if ha == 0 {
		goto a7
	}
	aM = aL
	bp = aa
	aN = r
a8:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 17) != 0 {
		goto a9
	}
ba:
	hi = m.G1
	if hi == 0 {
		goto bb
	}
bc:
	N = aM
	I = ab
	O = bp
	P = aN
b:
	hj = m.G1
	if hj == 0 {
		goto bd
	}
	cO = N
	bq = I
	br = O
	bs = P
be:
	hk = m.G1
	if hk == 0 {
		goto bf
	}
	aO = cO
bg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 18) != 0 {
		goto bh
	}
bi:
	ho = m.G1
	if ho == 0 {
		goto bj
	}
	aP = aO
	aQ = bq
	aR = br
	aS = b
	ac = bs
	aT = p
	aU = d
c:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 19) != 0 {
		goto bk
	}
bl:
	hr = m.G1
	if hr == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = cU
	bu = c1
	aV = cV
	aW = cW
	bv = cX
	bw = cY
	Q = cZ
	ad = c0
	goto p
a:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = o
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 32
	m.StepsLeft = c
	return 0
q:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	f = c8
	goto r
s:
	da = m.G0
	bx = da - 16
	m.G0 = bx
	by = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = by
	aX = base.B2i32(0 < by)
	q = bx
	goto t
u:
	if aX != 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(J)))
		bz = 2
		bA = *(*int32)(unsafe.Add(a, uint32(J)+8))
		dd = *(*int32)(unsafe.Add(a, uint32(bA+u<<(uint(bz)%32)-4)))
		x = bA
		R = bz
		b = dc
		ae = dd
		goto v
	}
	aP = J
	aQ = u
	aR = aV
	aS = aW
	ac = u
	aT = Q
	aU = ad
	goto c
w:
	bC = 0
	df = m.G1
	if df == 2 {
		goto bn
	}
	y = ae
bo:
	dm = m.G1
	if dm == 2 {
		goto bp
	}
	bD = bC
bq:
	dt = m.G1
	if dt != 0 {
		goto br
	}
	bE = base.B2i32(y == 0)
bs:
	du = m.G1
	if du == 0 {
		goto bt
	}
bu:
	dw = m.G1
	bF = 0
	if base.B2i32(dw == bF)|base.B2i32(bD == bF) != 0 {
		goto bv
	}
	bG = y
bw:
	bH = bG
bx:
	dz = m.G1
	if dz == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		g = x
		h = u
		i = R
		j = b
		k = ae
		l = Q
		n = ad
		o = 0
		goto a
	}
	d = bJ
	goto x
bn:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = dl
	goto bo
bz:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bI
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = y
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bI
	bJ = 0
	goto f
bp:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bD = ds
	goto bq
br:
	bE = bC
	goto bs
bt:
	if bE != 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if dv&31 == 8 {
		bH = y
		goto bx
	}
g:
	goto bu
bv:
	m.StepsLeft = c - 1
	dx = Fn5987(m, y, 8, 16856581, 3409)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto bz
	}
	bG = dx
	goto bw
by:
	bJ = bH
	goto f
y:
	af = ae
	goto z
A:
	if af != 0 {
		s = u
		e = R
		bW = af
		p = Q
		goto L
	}
	S = 0
	ag = q + 12
	goto B
C:
	aY = 1
	m.StepsLeft = c - 1
	dO = Fn3371(m, d, 18702604, aY, ag)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == aY {
		g = x
		h = u
		i = R
		j = b
		k = S
		l = ag
		n = d
		o = aY
		goto a
	}
	bK = dO
	goto D
E:
	bL = 2
	dR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = u - 1
	ah = bL
	ai = base.B2i32(dR&-9 == bL)
	goto F
G:
	if ai != 0 {
		a1 = ah
		a2 = ai
		goto K
	}
	aj = q + 12
	goto H
I:
	aZ = 0
	dU = m.G1
	if dU == 2 {
		goto bA
	}
	ak = aj
	bN = aZ
bB:
	d1 = m.G1
	if d1 == 2 {
		goto bC
	}
	bO = aZ
bD:
	d8 = m.G1
	if d8 == 0 {
		goto bE
	}
	C = bN
	bQ = aZ
bF:
	d9 = m.G1
	if d9 == 0 {
		goto bG
	}
bH:
	eb = m.G1
	bR = 0
	if base.B2i32(eb == bR)|base.B2i32(bO == bR) != 0 {
		goto bI
	}
	a0 = C
bJ:
	ee = m.G1
	if ee == 0 {
		goto bK
	}
bL:
	bS = a0
bM:
	ef = m.G1
	if ef == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		g = x
		h = T
		i = ah
		j = b
		k = S
		l = aj
		n = d
		o = 2
		goto a
	}
	bV = bU
	goto J
bA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ak = dZ
	bN = d0
	goto bB
bO:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ak
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = C
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bU = 0
	goto h
bC:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bO = d7
	goto bD
bE:
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = bP
	bQ = base.B2i32(bP == 0)
	goto bF
bG:
	if bQ != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if ea&31 == 5 {
		bS = C
		goto bM
	}
i:
	goto bH
bI:
	m.StepsLeft = c - 1
	ec = Fn5985(m, C, 5, 16859653, 3377)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bO
	}
	a0 = ec
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0
	goto bL
bN:
	bU = bS
	goto h
M:
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = es
	if s != 1 {
		aP = x
		aQ = s
		aR = e
		aS = b
		ac = s
		aT = p
		aU = d
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = base.B2i32(et == 2)
	t = s
	goto N
O:
	if al != 0 {
		b7 = al
		goto S
	}
	am = q + 12
	goto P
Q:
	a3 = 0
	ew = m.G1
	if ew == 2 {
		goto bP
	}
	an = am
	bY = a3
bQ:
	eD = m.G1
	if eD == 2 {
		goto bR
	}
	bZ = a3
bS:
	eK = m.G1
	if eK == 0 {
		goto bT
	}
	D = bY
	b1 = a3
bU:
	eL = m.G1
	if eL == 0 {
		goto bV
	}
bW:
	eN = m.G1
	b2 = 0
	if base.B2i32(eN == b2)|base.B2i32(bZ == b2) != 0 {
		goto bX
	}
	a4 = D
bY:
	eQ = m.G1
	if eQ == 0 {
		goto bZ
	}
b0:
	b3 = a4
b1:
	eR = m.G1
	if eR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e1 = m.G1
	if e1 == 1 {
		g = am
		h = s
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 3
		goto a
	}
	b6 = b5
	goto R
bP:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bX)))
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	an = eB
	bY = eC
	goto bQ
b3:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = an
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = D
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	b5 = 0
	goto j
bR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bZ = eJ
	goto bS
bT:
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	D = b0
	b1 = base.B2i32(b0 == 0)
	goto bU
bV:
	if b1 != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if eM&31 == 5 {
		b3 = D
		goto b1
	}
k:
	goto bW
bX:
	m.StepsLeft = c - 1
	eO = Fn5985(m, D, 5, 16859653, 3377)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto b3
	}
	a4 = eO
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	goto b0
b2:
	b5 = b3
	goto j
T:
	ao = b7
	goto U
V:
	if ao != 0 {
		ci = ao
		a9 = s
		ba = t
		goto au
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e4 = base.B2i32(e == b8)
	if e == b8 {
		cO = e4
		bq = s
		br = e
		bs = t
		goto be
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a5 = base.B2i32(e5&32 == 0)
	goto W
X:
	if a5 == 0 {
		goto b4
	}
b5:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = base.B2i32(ca < 16384)
	K = ca
	goto Y
b4:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = base.B2i32(e == b9)
	if e == b9 {
		aw = e7
		ax = s
		ay = t
		goto ar
	}
	goto b5
Z:
	cb = e8
	goto aa
ab:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 4) != 0 {
		goto b6
	}
b7:
	fb = m.G1
	if fb == 0 {
		a6 = U
		goto ah
	}
	goto ac
b6:
	m.StepsLeft = c - 1
	Fn7454(m, e)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		g = U
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 4
		goto a
	}
	goto b7
ad:
	ap = U
	goto ae
af:
	m.StepsLeft = c - 1
	Fn7499(m, e, ap)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = ap
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 5
		goto a
	}
	goto ag
ai:
	m.StepsLeft = c - 1
	Fn7451(m, e, 0)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = a6
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 6
		goto a
	}
	goto aj
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = base.B2i32(cc == 2)
	E = cc
	goto al
am:
	if aq != 0 {
		a8 = aq
		au = E
		av = t
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fj = base.B2i32(ar <= 0)
	if ar <= 0 {
		a8 = fj
		au = E
		av = ar
		goto e
	}
	cd = E + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fk = base.B2i32(ce&32 == 0)
	if ce&32 == 0 {
		goto b8
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = fl
b9:
	as = cf
	a7 = fk
	at = ar
	goto an
b8:
	cf = cd
	goto b9
ao:
	m.StepsLeft = c - 1
	fn = Fn7455(m, e, as, at)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = as
		h = a7
		i = e
		j = b
		k = at
		l = p
		n = d
		o = 7
		goto a
	}
	cg = fn
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = fq | 32
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	aC = ch
	aD = au
	z = e
	r = av
	goto d
as:
	m.StepsLeft = c - 1
	Fn7454(m, e)
	a = m.M
	c = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		g = aw
		h = ax
		i = e
		j = b
		k = ay
		l = p
		n = d
		o = 8
		goto a
	}
	goto at
av:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = base.B2i32(V&32 == 0)
	if V&32 == 0 {
		aC = fv
		aD = a9
		z = V
		r = ba
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = V & -33
	cj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	az = cj
	W = bb
	bc = V
	aA = base.B2i32(cj <= 0)
	goto aw
ax:
	if aA != 0 {
		cn = bc
		co = aA
		goto aB
	}
	ck = W + 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	fx = base.B2i32(cl&32 == 0)
	if cl&32 == 0 {
		goto ca
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = fy
cb:
	aB = cm
	bd = fx
	goto ay
ca:
	cm = ck
	goto cb
az:
	m.StepsLeft = c - 1
	Fn1281(m, b, aB, az)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = az
		h = W
		i = aB
		j = b
		k = bd
		l = p
		n = d
		o = 9
		goto a
	}
	goto aA
aC:
	cp = q + 8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cp
	fC = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fC
	goto aD
aE:
	fE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aE = base.B2i32(fF&4 == 0)
	L = fE
	goto aF
aG:
	if aE != 0 {
		aL = aE
		Z = L
		aa = z
		goto a2
	}
	X = base.B2i32(L != 2)
	goto aH
aI:
	cr = fH
	goto aJ
aK:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 10) != 0 {
		goto cc
	}
	be = L
cd:
	fL = m.G1
	if fL == 0 {
		N = X
		I = be
		O = z
		P = r
		goto b
	}
	bf = be
	goto aL
cc:
	m.StepsLeft = c - 1
	fJ = Fn1271(m, b)
	a = m.M
	c = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = X
		h = L
		i = z
		j = b
		k = r
		l = p
		n = d
		o = 10
		goto a
	}
	be = fJ
	goto cd
aM:
	aF = X
	goto aN
aO:
	bg = 0
	fO = m.G1
	if fO == 2 {
		goto ce
	}
	aG = aF
	ct = bg
cf:
	fV = m.G1
	if fV == 2 {
		goto cg
	}
	cu = bg
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
	F = ct
	cw = bg
cj:
	f3 = m.G1
	if f3 == 0 {
		goto ck
	}
cl:
	f5 = m.G1
	cx = 0
	if base.B2i32(f5 == cx)|base.B2i32(cu == cx) != 0 {
		goto cm
	}
	bh = F
cn:
	f8 = m.G1
	if f8 == 0 {
		goto co
	}
cp:
	cy = bh
cq:
	f9 = m.G1
	if f9 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gj = m.G1
	if gj == 1 {
		g = aF
		h = bf
		i = z
		j = b
		k = r
		l = p
		n = d
		o = 11
		goto a
	}
	cB = cA
	goto aP
ce:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cs)))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aG = fT
	ct = fU
	goto cf
cs:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aG
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = F
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cA = 0
	goto l
cg:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cu = f1
	goto ch
ci:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = cv
	cw = base.B2i32(cv == 0)
	goto cj
ck:
	if cw != 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if f4&31 == 5 {
		cy = F
		goto cq
	}
m:
	goto cl
cm:
	m.StepsLeft = c - 1
	f6 = Fn5985(m, F, 5, 16859653, 3377)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto cs
	}
	bh = f6
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh
	goto cp
cr:
	cA = cy
	goto l
aQ:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = aH + 16
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if gl&32 != 0 {
		goto ct
	}
	cD = cC
cu:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gn
	Y = aH
	A = cD
	goto aR
ct:
	gm = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gm
	goto cu
aS:
	m.StepsLeft = c - 1
	Fn1281(m, b, A, aI)
	a = m.M
	c = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		g = aI
		h = Y
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 12
		goto a
	}
	goto aT
aU:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.B2i32(gs&32 == 0)
	goto aV
aW:
	cE = gt
	goto aX
aY:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 13) != 0 {
		goto cv
	}
	bi = Y
cw:
	gx = m.G1
	if gx == 0 {
		N = G
		I = bi
		O = A
		P = r
		goto b
	}
	bj = bi
	goto aZ
cv:
	m.StepsLeft = c - 1
	gv = Fn1271(m, b)
	a = m.M
	c = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = G
		h = Y
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 13
		goto a
	}
	bi = gv
	goto cw
a0:
	aJ = 0
	gz = m.G1
	if gz == 2 {
		goto cx
	}
	aK = aJ
	bl = aJ
	cF = aJ
cy:
	gH = m.G1
	if gH == 2 {
		goto cz
	}
	cG = aJ
cA:
	gO = m.G1
	if gO == 0 {
		goto cB
	}
	bm = cF
cC:
	gQ = m.G1
	cH = 0
	if base.B2i32(gQ == cH)|base.B2i32(cG == cH) != 0 {
		goto cD
	}
	cJ = aK
cE:
	gT = m.G1
	if gT == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g3 = m.G1
	if g3 == 1 {
		g = G
		h = bj
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 14
		goto a
	}
	bo = cK
	goto a1
cx:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bk)))
	gF = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aK = gE
	bl = gF
	cF = gG
	goto cy
cG:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cI
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 12
	cK = 0
	goto n
cz:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cG = gN
	goto cA
cB:
	gP = *(*int32)(unsafe.Add(a, _consts[21]))
	bm = gP
	goto cC
cD:
	cI = 0
	m.StepsLeft = c - 1
	gR = Fn7442(m, bm, aK, bl, cI)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto cG
	}
	cJ = gR
	goto cE
cF:
	cK = cJ
	goto n
a3:
	m.StepsLeft = c - 1
	Fn1282(m, b, Z)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		g = aL
		h = Z
		i = aa
		j = b
		k = r
		l = p
		n = d
		o = 15
		goto a
	}
	goto a4
a5:
	m.StepsLeft = c - 1
	g8 = Fn1271(m, b)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		g = aL
		h = Z
		i = aa
		j = b
		k = r
		l = p
		n = d
		o = 16
		goto a
	}
	ab = g8
	goto a6
a7:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hb = base.B2i32(cL&4 == 0)
	if cL&4 == 0 {
		N = hb
		I = ab
		O = aa
		P = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hc = base.B2i32(H == 2)
	if H == 2 {
		N = hc
		I = ab
		O = H
		P = r
		goto b
	}
	cM = H + 16
	hd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if he&32 != 0 {
		goto cH
	}
	cN = cM
cI:
	aM = cN
	bp = H
	aN = hd
	goto a8
cH:
	hf = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = hf
	goto cI
a9:
	m.StepsLeft = c - 1
	Fn1281(m, b, aM, aN)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		g = aM
		h = ab
		i = bp
		j = b
		k = aN
		l = p
		n = d
		o = 17
		goto a
	}
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	goto bc
bd:
	m.G0 = q + 16
	m.StepsLeft = c
	return I
bf:
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = hl
	goto bg
bh:
	m.StepsLeft = c - 1
	Fn3887(m, aO, 16858485, 0)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		g = aO
		h = bq
		i = br
		j = b
		k = bs
		l = p
		n = d
		o = 18
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bt = 1
	m.StepsLeft = c - 1
	Fn8492(m, ac, bt, bt)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == bt {
		g = aP
		h = aQ
		i = aR
		j = aS
		k = ac
		l = aT
		n = aU
		o = 19
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bZ, b0, b1, b2, b3, i, b4, b5, b6, b7, b8, g, j, k, aj int32
	var A, b9, ca, cb, cc, cd, ce, cf, t, cg, ch, l, ci, ak, cj, al int32
	var ck, cl, u, cm, am, an, cn, B, ao, ap, aq, co, ar, cp, cq, C int32
	var cr, cs, ct, n, cu, as, cv, cw, at, cx, v, cy, au, w, cz, D int32
	var av, E, aw, cA, ax, h, ay, cB, az, cC, F, cD, cE, cF, cG, cH int32
	var aA, G, H, cI, I, aB, J, cJ, K, L, x, N, aC, aD, y, O int32
	var cK, cL, P, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, Q, R, S, aU, aV, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, c, a7, a8, d, a9, ba, e, bb, bc, f, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, U, V, W, bA, bB, bC, bD, bE, bF, bG, bH int32
	var X, Y, Z, bI, bJ, bK, bL, bM, bN, bO, aa, ab, ac, bP, bQ, bR int32
	var bS, bT, bU, ad, ae, af, bV, bW, z, o, bX, bY, cM, cN, cO, ag int32
	var ah, ai, cP, cQ, cR, cS, cT, cU, p, cV, cW, cX int32
	var cY, cZ, c0, c1, q, r int64
	_, _, _ = cE, cK, cM
	s = 0
	bZ = m.G1
	if bZ == 2 {
		goto d
	}
	g = l0
	j = l1
	k = s
	aj = s
	A = s
e:
	b9 = m.G1
	if b9 == 2 {
		goto f
	}
	t = s
g:
	cg = m.G1
	if cg == 0 {
		goto h
	}
	l = aj
i:
	ci = m.G1
	if l != 0 {
		goto j
	}
	ak = 1
k:
	if ak != 0 {
		goto l
	}
	an = l
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	ap = an
o:
	aq = ap
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	ar = aq
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	C = ar
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	n = C
v:
	cu = m.G1
	if n != 0 {
		goto w
	}
	as = 1
x:
	if as == 0 {
		w = n
		goto b
	}
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
	v = n
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	w = v
b:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	av = k
C:
	E = av
	aw = w
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	h = E
	ay = aw
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	F = ay
H:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(t == 2) != 0 {
		goto I
	}
J:
	cG = m.G1
	if cG != 0 {
		goto K
	}
	cH = *(*int32)(unsafe.Add(a, _consts[25]))
	aA = cH
L:
	G = h
	H = aA
c:
	cI = m.G1
	if cI != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = H
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(I)
	*(*int32)(unsafe.Add(a, _consts[25])) = I
	aB = I
N:
	J = aB
O:
	cJ = m.G1
	if cJ == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = b4
	j = b8
	k = b5
	aj = b6
	A = b7
	goto e
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ai
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 20
	m.StepsLeft = b
	return
f:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	t = cf
	goto g
h:
	ch = *(*int32)(unsafe.Add(a, _consts[22]))
	l = ch
	goto i
j:
	ak = ci
	goto k
l:
	cj = m.G1
	al = 0
	if base.B2i32(cj == al)|base.B2i32(t == al) != 0 {
		goto R
	}
	u = l
S:
	cm = m.G1
	if u != 0 {
		goto T
	}
	am = 1
U:
	if am == 0 {
		aq = u
		goto p
	}
	an = u
	goto m
R:
	m.StepsLeft = b - 1
	ck = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ag = k
		ah = l
		ai = 0
		goto a
	}
	u = ck
	goto S
T:
	am = cm
	goto U
n:
	B = base.B2i32(g <= 0)
	if j != 0 {
		goto V
	}
	ao = 1
W:
	if ao == 0 {
		ar = B
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	ap = B
	goto o
V:
	ao = B
	goto W
q:
	m.StepsLeft = b
	return
s:
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	C = base.B2i32(cq == 0)
	goto t
u:
	if C != 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[22]))
		n = ct
		goto v
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	J = cs
	goto O
w:
	as = cu
	goto x
y:
	m.StepsLeft = b - 1
	cw = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	at = 1
	cx = m.G1
	if cx == at {
		ag = k
		ah = n
		ai = at
		goto a
	}
	v = cw
	goto z
A:
	au = base.B2i32(v == 0)
	if v == 0 {
		w = au
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[33])) = cY
	cZ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[23])) = cZ
	E = k
	aw = au
	goto D
B:
	c0 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[23])) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[33])) = c1
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	if D != 0 {
		h = D
		ay = w
		goto F
	}
	av = D
	goto C
E:
	q = 0
	*(*int64)(unsafe.Add(a, _consts[25])) = q
	*(*int64)(unsafe.Add(a, _consts[35])) = q
	*(*int64)(unsafe.Add(a, _consts[27])) = q
	*(*int64)(unsafe.Add(a, _consts[32])) = q
	*(*int64)(unsafe.Add(a, _consts[26])) = q
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ax
	G = E
	H = ax
	goto c
G:
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	if az == 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(h)+56))
		F = cC
		goto H
	}
	r = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = r
	*(*int64)(unsafe.Add(a, _consts[39])) = r
	*(*int64)(unsafe.Add(a, _consts[31])) = r
	*(*int64)(unsafe.Add(a, _consts[36])) = r
	*(*int64)(unsafe.Add(a, _consts[28])) = r
	*(*int32)(unsafe.Add(a, _consts[26])) = az
	G = h
	H = 0
	goto c
I:
	m.StepsLeft = b - 1
	cE = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, h, 44, 18703164)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ag = h
		ah = F
		ai = 2
		goto a
	}
	goto J
K:
	aA = A
	goto L
M:
	aB = G
	goto N
P:
	K = J & 255
	if uint32(K) < uint32(g) {
		goto X
	}
	o = g
	bX = j
	bY = K
Y:
	if o != 0 {
		goto Z
	}
aa:
	cM = 18703276
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	cO = cN - o
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(cO)
	goto Q
X:
	L = g
	x = j
	N = K
	aC = base.B2i32(J&255 == 0)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC&1 == 0 {
		goto ac
	}
	y = L
	O = x
ad:
	cK = 18703196
	cL = *(*int32)(unsafe.Add(a, _consts[25]))
	P = cL + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = P
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	aO = *(*int32)(unsafe.Add(a, _consts[35]))
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	aQ = *(*int32)(unsafe.Add(a, _consts[37]))
	aR = *(*int32)(unsafe.Add(a, _consts[38]))
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	aT = P
	Q = aE
	R = aH
	S = aL
	aU = aO
	aV = aS
	aW = aF
	aX = aG
	T = aP
	aY = aI
	aZ = aJ
	a0 = aK
	a1 = aM
	a2 = aR
	a3 = aN
	a4 = aQ
	a5 = 10
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = Q + aW
	c = 16
	a7 = base.I32_rotl(a6^aT, c)
	a8 = aX + a7
	d = 12
	a9 = base.I32_rotl(a8^Q, d)
	ba = a9 + a6
	e = 8
	bb = base.I32_rotl(a7^ba, e)
	bc = a8 + bb
	f = 7
	bd = base.I32_rotl(bc^a9, f)
	be = T + a4
	bf = base.I32_rotl(be^a2, c)
	bg = aV + bf
	bh = base.I32_rotl(bg^T, d)
	bi = bh + be
	bj = bd + bi
	bk = S + a1
	bl = base.I32_rotl(bk^a3, c)
	bm = aU + bl
	bn = base.I32_rotl(bm^S, d)
	bo = bn + bk
	bp = base.I32_rotl(bo^bl, e)
	bq = base.I32_rotl(bj^bp, c)
	br = R + aY
	bs = base.I32_rotl(br^aZ, c)
	bt = a0 + bs
	bu = base.I32_rotl(bt^R, d)
	bv = bu + br
	bw = base.I32_rotl(bv^bs, e)
	bx = bw + bt
	by = bq + bx
	bz = base.I32_rotl(bd^by, d)
	U = bj + bz
	V = base.I32_rotl(U^bq, e)
	W = by + V
	bA = base.I32_rotl(bz^W, f)
	bB = base.I32_rotl(bf^bi, e)
	bC = bg + bB
	bD = base.I32_rotl(bC^bh, f)
	bE = bo + bD
	bF = base.I32_rotl(bE^bw, c)
	bG = bc + bF
	bH = base.I32_rotl(bG^bD, d)
	X = bE + bH
	Y = base.I32_rotl(X^bF, e)
	Z = bG + Y
	bI = base.I32_rotl(Z^bH, f)
	bJ = bm + bp
	bK = base.I32_rotl(bJ^bn, f)
	bL = bv + bK
	bM = base.I32_rotl(bL^bb, c)
	bN = bC + bM
	bO = base.I32_rotl(bK^bN, d)
	aa = bL + bO
	ab = base.I32_rotl(aa^bM, e)
	ac = bN + ab
	bP = base.I32_rotl(bO^ac, f)
	bQ = base.I32_rotl(bu^bx, f)
	bR = ba + bQ
	bS = base.I32_rotl(bR^bB, c)
	bT = bJ + bS
	bU = base.I32_rotl(bQ^bT, d)
	ad = bR + bU
	ae = base.I32_rotl(ad^bS, e)
	af = bT + ae
	bV = base.I32_rotl(bU^af, f)
	bW = a5 - 1
	if bW != 0 {
		aT = ab
		Q = bA
		R = bV
		S = bP
		aU = af
		aV = ac
		aW = ad
		aX = Z
		T = bI
		aY = aa
		aZ = Y
		a0 = W
		a1 = X
		a2 = ae
		a3 = V
		a4 = U
		a5 = bW
		goto ae
	}
	z = 64
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[40])) = ae + aR
	*(*int32)(unsafe.Add(a, _consts[41])) = V + aN
	*(*int32)(unsafe.Add(a, _consts[42])) = Y + aJ
	*(*int32)(unsafe.Add(a, _consts[43])) = ab + P
	*(*int32)(unsafe.Add(a, _consts[44])) = aS + ac
	*(*int32)(unsafe.Add(a, _consts[45])) = af + aO
	*(*int32)(unsafe.Add(a, _consts[46])) = W + aK
	*(*int32)(unsafe.Add(a, _consts[47])) = Z + aG
	*(*int32)(unsafe.Add(a, _consts[48])) = bI + aP
	*(*int32)(unsafe.Add(a, _consts[49])) = bP + aL
	*(*int32)(unsafe.Add(a, _consts[50])) = bV + aH
	*(*int32)(unsafe.Add(a, _consts[51])) = bA + aE
	*(*int32)(unsafe.Add(a, _consts[52])) = U + aQ
	*(*int32)(unsafe.Add(a, _consts[53])) = X + aM
	*(*int32)(unsafe.Add(a, _consts[54])) = aa + aI
	*(*int32)(unsafe.Add(a, _consts[55])) = ad + aF
	if z < y {
		L = y
		x = O
		N = z
		aC = 0
		goto ab
	}
	o = y
	bX = O
	bY = z
	goto Y
ac:
	if N != 0 {
		goto af
	}
ag:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	y = L - aD
	O = aD + x
	goto ad
af:
	base.MemoryCopy(m, x, int32(18703212), N)
	goto ag
Z:
	base.MemoryCopy(m, bX, bY-o+18703212, o)
	goto aa
}
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, d, S, ap, bz, b9, ca, aM, aN, aO, aP, aQ, aR, dD int32
	var dE, dF, dG, dH, dI, dJ, f, dK, dL, cb, aq, c, dM, aS, cc, cd int32
	var ce, cf, cg, ch, ci, g, bA, aT, cj, ck, e, bB, l, bC, bD, dN int32
	var cl, bE, aU, dO, cm, q, ar, H, as, cn, co, cp, dP, cq, cr, j int32
	var n, k, dQ, cs, ct, bF, dR, dS, aV, F, dT, aW, dU, cu, cv, dV int32
	var cw, dW, aX, dX, dY, cx, dZ, aY, d0, d1, d2, d3, aZ, I, d4, d5 int32
	var d6, o, d7, d8, cy, d9, cz, ea, cA, bG, bH, bI, eb, a0, cB, cC int32
	var cD, cE, bJ, bK, bL, bM, bN, ec, cF, at, T, bO, a1, a2, a3, au int32
	var ed, av, bP, cG, cH, bQ, cI, ee, bR, bS, bT, cJ, cK, cL, bU, bV int32
	var bW, bX, bY, bZ, ef, cM, a4, K, a5, a6, a7, a8, a9, ba, eg, cN int32
	var eh, cO, b0, U, L, V, W, X, Y, Z, aa, ei, cP, cQ, bb, ej int32
	var ek, el, aw, ax, N, ay, az, aA, aB, aC, aD, em, en, bc, eo, ep int32
	var bd, eq, er, es, b1, et, eu, ev, ew, ex, cR, cS, cT, b2, ey, ez int32
	var be, eA, eB, aE, ab, ac, O, ad, P, ae, af, ag, ah, eC, bf, eD int32
	var eE, eF, h, Q, cU, cV, J, ai, aj, ak, al, am, eG, cW, bg, i int32
	var eH, bh, eI, eJ, eK, cX, eL, cY, cZ, c0, bi, eM, eN, eO, aF, eP int32
	var eQ, bj, eR, eS, bk, eT, eU, eV, b3, eW, eX, eY, eZ, e0, c1, c2 int32
	var c3, b4, e1, e2, bl, e3, e4, aG, an, ao, e5, bm, e6, e7, e8, e9 int32
	var c4, c5, c6, b5, c7, b6, c8, bn, c9, da, db, b7, dc, fa, dd, aH int32
	var bo, aI, aJ, bp, R, bq, aK, br, bs, bt, aL, bu, fb, fc, de, fd int32
	var df, b8, dg, dh, di, fe, bv, bw, bx, by, ff, fg, dj, dk, dl, fh int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, fi, fj, fk int32
	var fl, fm, fn, E, fo, fp, fq int32
	_, _, _, _ = eu, ew, eX, eZ
	G = 0
	dm = m.G1
	if dm == 2 {
		goto k
	}
	d = l0
	S = l1
	ap = l2
	bz = G
	b9 = G
	ca = G
	aM = G
	aN = G
	aO = G
	aP = G
	aQ = G
	aR = G
l:
	dD = m.G1
	if dD == 2 {
		goto m
	}
	f = G
n:
	dK = m.G1
	if dK == 0 {
		goto o
	}
	aq = b9
	c = ca
p:
	dM = m.G1
	if dM == 0 {
		goto q
	}
	cf = bz
	cg = aq
	ch = aM
	ci = aO
	g = aQ
r:
	bA = S
	aT = ap
	cj = cf
	ck = cg
	e = ch
	bB = aN
	l = ci
	bC = aP
	bD = aR
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto t
	}
	bE = cj
	aU = ck
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	cm = aU
w:
	q = bA
	ar = aT
	H = bE
	as = cm
	cn = bB
	co = bC
	cp = bD
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto y
	}
	j = cn
	n = co
	k = cp
z:
	dQ = m.G1
	if dQ == 0 {
		goto A
	}
	aV = ar
	F = as
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	aW = aV
D:
	dU = m.G1
	cu = 0
	if base.B2i32(dU == cu)|base.B2i32(f == cu) != 0 {
		goto E
	}
F:
	cw = aW
G:
	dW = m.G1
	if dW != 0 {
		goto H
	}
	aX = c + 32
I:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	aY = aX
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	aZ = q
	I = aY
M:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	bG = aZ
	bH = I
	bI = F
Q:
	eb = m.G1
	if eb == 0 {
		goto R
	}
	cD = j
	cE = n
S:
	bJ = bG
	bK = bH
	bL = bI
	bM = cD
	bN = cE
T:
	ec = m.G1
	if ec == 0 {
		goto U
	}
	at = bJ
	T = bK
	bO = H
	a1 = bL
	a2 = bM
	a3 = bN
	au = k
f:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	bU = bO
	bV = a1
	bW = e
	bX = a2
	bY = l
	bZ = a3
W:
	ef = m.G1
	if ef == 0 {
		aH = d
		bo = at
		aI = T
		aJ = bU
		bp = bV
		R = c
		bq = f
		aK = bW
		br = bX
		bs = bY
		bt = bZ
		aL = g
		bu = au
		goto d
	}
	cM = at
	a4 = T
	K = bU
	a5 = bV
	a6 = bW
	a7 = bX
	a8 = bY
	a9 = bZ
	ba = au
X:
	eg = m.G1
	if eg == 0 {
		goto Y
	}
	b0 = cM
	U = a4
	L = K
	V = a5
	W = a6
	X = a7
	Y = a8
	Z = a9
	aa = ba
g:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	bb = b0
aa:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	el = m.G1
	if el == 0 {
		aE = d
		ab = bb
		ac = U
		O = L
		ad = V
		P = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		goto b
	}
	aw = bb
	ax = U
	N = L
	ay = V
	az = W
	aA = X
	aB = Y
	aC = Z
	aD = aa
h:
	em = m.G1
	if em == 0 {
		goto ad
	}
	bc = d
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bd = bc
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	b1 = ay
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	cS = bd
ak:
	cT = cS
	b2 = b1
al:
	ey = m.G1
	if ey == 0 {
		goto am
	}
	be = cT
an:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
ap:
	aE = be
	ab = aw
	ac = ax
	O = N
	ad = b2
	P = az
	ae = aA
	af = aB
	ag = aC
	ah = aD
b:
	eC = m.G1
	if eC != 0 {
		goto aq
	}
	bf = c + 32
ar:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
at:
	eF = m.G1
	if eF == 0 {
		df = O
		b8 = c
		dg = P
		dh = g
		goto au
	}
	h = bf
	Q = ab
	cU = ac
	cV = O
	J = ad
	ai = P
	aj = ae
	ak = af
	al = ag
	am = ah
av:
	eG = m.G1
	if eG == 0 {
		goto aw
	}
	bg = cU
	i = cV
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	bh = bg
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	bi = bh
aB:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 7) != 0 {
		goto aC
	}
aD:
	eO = m.G1
	if eO == 0 {
		aG = h
		an = bi
		ao = J
		goto c
	}
	aF = bi
i:
	eP = m.G1
	if eP == 0 {
		goto aE
	}
	bj = h
aF:
	eR = m.G1
	if eR == 0 {
		goto aG
	}
	bk = bj
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 8) != 0 {
		goto aI
	}
	b3 = J
aJ:
	eW = m.G1
	if eW == 0 {
		goto aK
	}
	c2 = bk
aL:
	c3 = c2
	b4 = b3
aM:
	e1 = m.G1
	if e1 == 0 {
		goto aN
	}
	bl = c3
aO:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
aQ:
	aG = bl
	an = aF
	ao = b4
c:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	bm = c + 32
aS:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto aT
	}
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	c4 = bm
	c5 = Q
	c6 = an
	b5 = i
	c7 = ao
	b6 = c
	c8 = f
	bn = ai
	c9 = aj
	da = ak
	db = al
	b7 = g
	dc = am
aW:
	fa = m.G1
	dd = 0
	if base.B2i32(fa == dd)&base.B2i32(dd <= bn) != 0 {
		bv = b5
		bw = b6
		bx = bn
		by = b7
		goto e
	}
	aH = c4
	bo = c5
	aI = c6
	aJ = b5
	bp = c7
	R = b6
	bq = c8
	aK = bn
	br = c9
	bs = da
	bt = db
	aL = b7
	bu = dc
d:
	fb = m.G1
	if fb == 0 {
		goto aX
	}
aY:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bq == 11) != 0 {
		goto aZ
	}
a0:
	df = aJ
	b8 = R
	dg = aK
	dh = aL
au:
	di = 0
	fe = m.G1
	if fe == di {
		dk = b8
		dl = di
		goto a1
	}
	bv = df
	bw = b8
	bx = dg
	by = dh
e:
	ff = m.G1
	if ff != 0 {
		goto a2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(by+bx<<4)+4))
	dj = fg
a3:
	dk = bw
	dl = dj
a1:
	fh = m.G1
	if fh == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 48
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+44))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = dr
	S = dC
	ap = ds
	bz = dt
	b9 = du
	ca = dv
	aM = dw
	aN = dx
	aO = dy
	aP = dz
	aQ = dA
	aR = dB
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = D
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = C
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return 0
m:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	f = dJ
	goto n
o:
	dL = m.G0
	cb = dL - 336
	m.G0 = cb
	aq = base.B2i32(ap == 0)
	c = cb
	goto p
q:
	if aq != 0 {
		aH = d
		bo = S
		aI = ap
		aJ = bz
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aS <= 0 {
		aH = d
		bo = S
		aI = ap
		aJ = aS
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	cc = aS - 1
	cd = cc << 4
	ce = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cf = aS
	cg = cd
	ch = cc
	ci = cd + ce
	g = ce
	goto r
t:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = cl
	aU = base.B2i32(cl == 0)
	goto u
v:
	if aU != 0 {
		at = bA
		T = aT
		bO = bE
		a1 = aU
		a2 = bB
		a3 = bC
		au = bD
		goto f
	}
	cm = aT
	goto w
y:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	j = cq
	n = cr
	k = base.B2i32(cq != cr)
	goto z
A:
	if k != 0 {
		bG = q
		bH = ar
		bI = as
		goto Q
	}
	if j != 0 {
		bJ = q
		bK = ar
		bL = as
		bM = j
		bN = n
		goto T
	}
	cs = base.B2i32(e != 1)
	if e != 1 {
		c4 = d
		c5 = q
		c6 = ar
		b5 = H
		c7 = cs
		b6 = c
		c8 = f
		bn = e
		c9 = j
		da = l
		db = n
		b7 = g
		dc = k
		goto aW
	}
	ct = c + 32
	bF = 0
	base.MemoryFill(m, ct|4, bF, int32(128))
	base.MemoryFill(m, c+236, bF, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	dR = *(*int32)(unsafe.Add(a, uint32(q)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dR
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = ct
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	aV = base.B2i32(dS == bF)
	F = cs
	goto B
C:
	if aV != 0 {
		cw = aV
		goto G
	}
	aW = c + 32
	goto D
E:
	cv = 0
	m.StepsLeft = b - 1
	Fn1644(m, aW, 16779079, cv)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		r = d
		s = q
		t = aW
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cv
		goto a
	}
	goto F
H:
	aX = cw
	goto I
J:
	m.StepsLeft = b - 1
	dY = Fn1661(m, aX)
	a = m.M
	b = m.StepsLeft
	cx = 1
	dZ = m.G1
	if dZ == cx {
		r = d
		s = q
		t = aX
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cx
		goto a
	}
	aY = dY
	goto K
L:
	d1 = base.B2i32(aY == 0)
	if aY == 0 {
		h = d
		Q = q
		cU = d1
		cV = H
		J = F
		ai = e
		aj = j
		ak = l
		al = n
		am = k
		goto av
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = d3
	I = c + 16
	goto M
N:
	m.StepsLeft = b - 1
	Fn1656(m, d, aZ, 16819180, I)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		r = d
		s = aZ
		t = I
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = 2
		goto a
	}
	goto O
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d7 = base.B2i32(o == 0)
	if o == 0 {
		aE = d
		ab = d7
		ac = I
		O = o
		ad = F
		P = e
		ae = j
		af = l
		ag = n
		ah = k
		goto b
	}
	d8 = base.B2i32(d == 0)
	if d == 0 {
		aw = d8
		ax = I
		N = o
		ay = F
		az = e
		aA = j
		aB = l
		aC = n
		aD = k
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+380))
	d9 = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		b0 = d9
		U = I
		L = o
		V = F
		W = e
		X = j
		Y = l
		Z = n
		aa = k
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+372))
	ea = base.B2i32(uint32(o) < uint32(cz))
	if uint32(o) < uint32(cz) {
		cM = ea
		a4 = I
		K = o
		a5 = F
		a6 = e
		a7 = j
		a8 = l
		a9 = n
		ba = k
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = o
	aE = d
	ab = cA
	ac = I
	O = o
	ad = F
	P = e
	ae = j
	af = l
	ag = n
	ah = k
	goto b
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[60]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[60]))))
	cC = base.B2i32(a0 != cB)
	if a0 != cB {
		at = bG
		T = bH
		bO = H
		a1 = bI
		a2 = cC
		a3 = a0
		au = k
		goto f
	}
	cD = cC
	cE = a0
	goto S
U:
	cF = 1
	q = bJ
	ar = bK
	H = H + cF
	as = bL + cF
	cn = bM
	co = bN
	cp = k
	goto x
V:
	if e != 0 {
		bR = a1
		bS = a2
		bT = a3
		goto j
	}
	av = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[61]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(T+av))))
	cH = base.B2i32(bP != cG)
	if cH == 0 {
		goto a6
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[60]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[60]))))
	ee = base.B2i32(bQ != cI)
	if bQ != cI {
		bR = ee
		bS = bQ
		bT = cH
		goto j
	}
a7:
	av = av + 1
	goto a5
j:
	cJ = l - 16
	cK = base.B2i32(0 < e)
	cL = e - 1
	if 0 < e {
		bA = at
		aT = T
		cj = cK
		ck = bR
		e = cL
		bB = bS
		l = cJ
		bC = bT
		bD = au
		goto s
	}
	bU = cK
	bV = bR
	bW = cL
	bX = bS
	bY = cJ
	bZ = bT
	goto W
a6:
	if bP != 0 {
		goto a7
	}
	bv = av
	bw = c
	bx = 0
	by = g
	goto e
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+376))
	eh = base.B2i32(uint32(K) < uint32(cN))
	if uint32(K) < uint32(cN) {
		b0 = eh
		U = a4
		L = K
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = K
	aE = d
	ab = cO
	ac = a4
	O = K
	ad = a5
	P = a6
	ae = a7
	af = a8
	ag = a9
	ah = ba
	goto b
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+552))
	cQ = base.B2i32(cP == 0)
	if cP == 0 {
		aw = cQ
		ax = U
		N = L
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		goto h
	}
	bb = cQ
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1582(m, d, L)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = d
		s = bb
		t = U
		u = L
		v = V
		w = c
		x = W
		y = X
		z = Y
		A = Z
		B = g
		C = aa
		D = 3
		goto a
	}
	goto ac
ad:
	en = *(*int32)(unsafe.Add(a, _consts[62]))
	bc = base.B2i32(en == 0)
	goto ae
af:
	if bc != 0 {
		cT = bc
		b2 = ay
		goto al
	}
	ep = *(*int32)(unsafe.Add(a, _consts[63]))
	bd = ep
	goto ag
ah:
	m.StepsLeft = b - 1
	er = m.T0[bd].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		r = bd
		s = aw
		t = ax
		u = N
		v = ay
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 4
		goto a
	}
	b1 = er
	goto ai
aj:
	eu = 18703064
	ev = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ev - b1
	ew = 18703100
	ex = *(*int32)(unsafe.Add(a, _consts[65]))
	cR = ex - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = cR
	cS = cR
	goto ak
am:
	ez = *(*int32)(unsafe.Add(a, _consts[66]))
	be = ez
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		r = be
		s = aw
		t = ax
		u = N
		v = b2
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 5
		goto a
	}
	goto ap
aq:
	bf = aE
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1662(m, bf)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		r = bf
		s = ab
		t = ac
		u = O
		v = ad
		w = c
		x = P
		y = ae
		z = af
		A = ag
		B = g
		C = ah
		D = 6
		goto a
	}
	goto at
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = base.B2i32(cW == 0)
	i = cW
	goto ax
ay:
	if bg != 0 {
		aG = h
		an = bg
		ao = J
		goto c
	}
	bh = base.B2i32(h == 0)
	goto az
aA:
	if bh != 0 {
		aF = bh
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(eJ) <= uint32(i) {
		goto a8
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(eK) <= uint32(i) {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(i) < uint32(eL)) {
		cY = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(i))) = cY
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = i
		aG = h
		an = cY
		ao = J
		goto c
	}
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+552))
	c0 = base.B2i32(cZ == 0)
	if cZ == 0 {
		aF = c0
		goto i
	}
	bi = c0
	goto aB
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = i
	aG = h
	an = cX
	ao = J
	goto c
aC:
	m.StepsLeft = b - 1
	Fn1582(m, h, i)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		r = h
		s = Q
		t = bi
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 7
		goto a
	}
	goto aD
aE:
	eQ = *(*int32)(unsafe.Add(a, _consts[62]))
	bj = base.B2i32(eQ == 0)
	goto aF
aG:
	if bj != 0 {
		c3 = bj
		b4 = J
		goto aM
	}
	eS = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = eS
	goto aH
aI:
	m.StepsLeft = b - 1
	eU = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		r = bk
		s = Q
		t = aF
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 8
		goto a
	}
	b3 = eU
	goto aJ
aK:
	eX = 18703064
	eY = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = eY - b3
	eZ = 18703100
	e0 = *(*int32)(unsafe.Add(a, _consts[65]))
	c1 = e0 - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = c1
	c2 = c1
	goto aL
aN:
	e2 = *(*int32)(unsafe.Add(a, _consts[66]))
	bl = e2
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = bl
		s = Q
		t = aF
		u = i
		v = b4
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 9
		goto a
	}
	goto aQ
aR:
	bm = aG
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1662(m, bm)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		r = bm
		s = Q
		t = an
		u = i
		v = ao
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 10
		goto a
	}
	goto aU
aV:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bv = i
	bw = c
	bx = 1
	by = e9
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	goto aY
aZ:
	de = 1
	m.StepsLeft = b - 1
	Fn1656(m, aH, de, 16813710, R)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == de {
		r = aH
		s = bo
		t = aI
		u = aJ
		v = bp
		w = R
		x = aK
		y = br
		z = bs
		A = bt
		B = aL
		C = bu
		D = 11
		goto a
	}
	goto a0
a2:
	dj = bv
	goto a3
a4:
	m.G0 = dk + 336
	m.StepsLeft = b
	return dl
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cs, ct, cu, cv, cw, f, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var c, H, t, o, aT, aU, aV, aW, aX, cG, cH, cI, cJ, cK, cL, cM int32
	var p, cN, aY, aZ, a0, a1, a2, ak, P, a3, a4, a5, a6, a7, al, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, am, an, u int32
	var I, J, cO, cP, Q, cQ, R, cR, cS, v, S, cT, cU, T, cV, bm int32
	var cW, cX, ao, cY, cZ, c0, c1, c2, bn, bo, bp, ap, c3, c4, U, c5 int32
	var bq, c6, aq, ar, as, c7, br, bs, V, bt, W, bu, at, bv, bw, au int32
	var bx, av, by, aw, ax, w, e, q, X, c8, c9, ay, da, bz, K, L int32
	var db, bA, dc, dd, de, df, dg, x, dh, bB, Y, Z, di, bC, dj, dk int32
	var dl, dm, aa, dn, do, dp, bD, dq, i, dr, az, bE, k, d, l, bF int32
	var bG, ab, bH, bI, aA, aB, aC, aD, aE, aF, aG, ac, aH, bJ, bK, bL int32
	var ad, aI, bM, aJ, bN, aK, ae, bO, bP, bQ, bR, N, aL, bS, g, bT int32
	var bU, bV, bW, bX, bY, bZ, af, b0, ag, b1, b2, b3, b4, b5, ah, aM int32
	var b6, aN, b7, aO, aP, b8, b9, ca, cb, aQ, cc, cd, aR, aS, ds, O int32
	var ce, cf, cg, ch, ci, dt, cj, ck, du, y, z, A, B, C, D, E int32
	var dv, dw, dx, dy, dz, dA, h, dB, dC, dD int32
	var cl, dE, dF, ai, aj, cm, cn, j, n, co, r, cp, dG, cq, dH, dI int64
	var cr, F, G int64
	_, _ = cZ, c1
	s = 0
	cl = 0
	cs = m.G1
	if cs == 2 {
		goto f
	}
	c = l0
	H = l1
	t = l2
	o = l3
	aT = s
	aU = s
	aV = s
	aW = s
	aX = s
	ai = cl
	aj = cl
g:
	cG = m.G1
	if cG == 2 {
		goto h
	}
	p = s
i:
	cN = m.G1
	if cN == 0 {
		goto j
	}
	am = aT
	an = aU
	u = aV
	I = aW
	J = aX
k:
	cO = m.G1
	if cO == 0 {
		goto l
	}
	Q = am
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	v = Q
	S = an
o:
	cT = m.G1
	if cT == 0 {
		goto p
	}
	T = S
q:
	cV = m.G1
	bm = 0
	if base.B2i32(cV == bm)|base.B2i32(p == bm) != 0 {
		goto r
	}
	ao = u
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	bo = T
u:
	bp = bo
	ap = ao
v:
	c3 = m.G1
	if c3 == 0 {
		goto w
	}
	U = bp
x:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aq = v
	ar = U
	as = ap
c:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	aw = o
	ax = aq
	w = ar
	e = as
	q = I
	X = J
	j = ai
	n = aj
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ay = aw
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	K = ay
	L = ax
F:
	db = m.G1
	if K != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	x = L
L:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	Y = K
	Z = X
N:
	di = m.G1
	if Y != 0 {
		goto O
	}
	bC = 1
P:
	if bC != 0 {
		goto Q
	}
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aa = Y
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(p == 5) != 0 {
		goto U
	}
	bD = aa
V:
	dq = m.G1
	if dq != 0 {
		goto W
	}
	co = base.I64_extend_i32_s(bD)
X:
	i = x
	r = co
d:
	dr = m.G1
	if dr == 0 {
		goto Y
	}
	aR = i
	aS = e
e:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	ce = aR
	cf = aS
aa:
	cg = ce
	ch = cf
	ci = q
ab:
	dt = m.G1
	if dt == 0 {
		goto ac
	}
	cj = ci
ad:
	ck = cj
ae:
	du = m.G1
	if du == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 52
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dE = *(*int64)(unsafe.Add(a, uint32(f)+36))
	dF = *(*int64)(unsafe.Add(a, uint32(f)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cx
	H = cF
	t = cy
	o = cz
	aT = cA
	aU = cB
	aV = cC
	aW = cD
	aX = cE
	ai = dE
	aj = dF
	goto g
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = G
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 52
	m.StepsLeft = b
	return 0
h:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	p = cM
	goto i
j:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	a0 = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a2 != 0 {
		aZ = a2
		a0 = a1
		goto ah
	}
	ak = a1
ai:
	P = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if a3 != 0 {
		goto aj
	}
	al = P
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if a8 != 0 {
		goto al
	}
	bd = P
am:
	be = -1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if bf != 0 {
		goto an
	}
	bk = be
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+340))
	am = base.B2i32(bd+ak+(bk+al)-bl < -1)
	an = bl
	u = al
	I = 5
	J = ak
	goto k
ag:
	ak = 2
	goto ai
aj:
	a4 = a3
	a5 = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a7 != 0 {
		a4 = a7
		a5 = a6
		goto ap
	}
	al = a6
	goto ak
al:
	a9 = P
	ba = a8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = a9 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bc != 0 {
		a9 = bb
		ba = bc
		goto aq
	}
	bd = bb
	goto am
an:
	bg = be
	bh = bf
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bg + 1
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bj != 0 {
		bg = bi
		bh = bj
		goto ar
	}
	bk = bi
	goto ao
l:
	if am != 0 {
		ck = I
		goto ae
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	Q = base.B2i32(cP == 0)
	goto m
n:
	if Q != 0 {
		aq = Q
		ar = an
		as = u
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cR = base.B2i32(R == 0)
	if R == 0 {
		aq = R
		ar = cR
		as = u
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, _consts[62]))
	v = R
	S = base.B2i32(cS == 0)
	goto o
p:
	if S != 0 {
		bp = S
		ap = u
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, _consts[63]))
	T = cU
	goto q
r:
	m.StepsLeft = b - 1
	cW = m.T0[T].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		y = o
		z = v
		A = T
		B = u
		C = I
		D = J
		F = ai
		G = aj
		E = 0
		goto a
	}
	ao = cW
	goto s
t:
	cZ = 18703064
	c0 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = c0 - ao
	c1 = 18703100
	c2 = *(*int32)(unsafe.Add(a, _consts[65]))
	bn = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bn
	bo = bn
	goto u
w:
	c4 = *(*int32)(unsafe.Add(a, _consts[66]))
	U = c4
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c6 = m.G1
	if c6 == bq {
		y = o
		z = v
		A = U
		B = ap
		C = I
		D = J
		F = ai
		G = aj
		E = bq
		goto a
	}
	goto z
A:
	br = 7
	if t <= br {
		goto as
	}
	bs = t
at:
	V = bs & 2147483640
	bt = 65528
	if uint32(V) < uint32(bt) {
		goto au
	}
	W = bt
av:
	bu = 0
	if bu < o {
		goto aw
	}
	at = bu
ax:
	bv = 0
	bw = base.B2i32(V == bv)
	if bw == bv {
		goto ay
	}
	av = at
	by = J
az:
	cm = base.I64_extend_i32_u(W)
	cn = cm * base.I64_extend_i32_u(av)
	aw = base.B2i32(cn != 0)
	ax = av
	w = V
	e = W
	q = bw
	X = by
	j = cn
	n = cm
	goto B
as:
	bs = br
	goto at
au:
	W = V
	goto av
aw:
	at = o
	goto ax
ay:
	au = base.I32_div_u_s(int32(2147418112), W)
	if au < o {
		goto aA
	}
	bx = at
aB:
	av = bx
	by = au
	goto az
aA:
	bx = au
	goto aB
C:
	if aw != 0 {
		ay = base.B2i32(H == 0)
		goto D
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	aR = ax
	aS = e
	goto e
E:
	if ay != 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[67]))
		K = base.B2i32(bz == 0)
		L = bz
		goto F
	}
	i = H
	r = j
	goto d
G:
	bA = db
	goto H
I:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 2) != 0 {
		goto aC
	}
aD:
	goto J
aC:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 2
		goto a
	}
	goto aD
K:
	m.StepsLeft = b - 1
	df = Fn1588(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 3
		goto a
	}
	x = df
	goto L
M:
	bB = *(*int32)(unsafe.Add(a, _consts[68]))
	Y = base.B2i32(bB == 0)
	Z = bB
	goto N
O:
	bC = di
	goto P
Q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(p == 4) != 0 {
		goto aE
	}
aF:
	goto R
aE:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		y = Y
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 4
		goto a
	}
	goto aF
S:
	if x != 0 {
		dm = *(*int32)(unsafe.Add(a, _consts[63]))
		aa = dm
		goto T
	}
	i = 0
	r = j
	goto d
U:
	m.StepsLeft = b - 1
	do = m.T0[aa].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		y = aa
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 5
		goto a
	}
	bD = do
	goto V
W:
	co = j
	goto X
Y:
	if 384 <= t {
		goto aG
	}
	if 256 <= t {
		goto aH
	}
	az = 0
	if w == az {
		goto aI
	}
	dI = base.I64_div_s(r, n)
	k = base.I32_wrap_i64(dI)
	d = e
	l = az
b:
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(d)
	if i == 0 {
		aR = i
		aS = d
		goto e
	}
	if 0 < k {
		goto aJ
	}
	N = i
	aL = q
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = 0
	if 0 < l {
		goto aL
	}
	aQ = N
	cc = aL
aM:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(base.B2i32(H == cd))
	cg = aQ
	ch = k + l
	ci = cc
	goto ab
aG:
	cp = base.I64_div_s(r, base.I64_extend_i32_u(e+384))
	dG = base.I64_div_s(r-n*base.I64_extend32_s(cp), int64(128))
	k = base.I32_wrap_i64(cp)
	d = e
	l = base.I32_wrap_i64(dG)
	goto b
aH:
	cq = base.I64_div_s(r, base.I64_extend_i32_u(e+128))
	dH = base.I64_div_s(r-n*base.I64_extend32_s(cq), int64(128))
	k = base.I32_wrap_i64(cq)
	d = e
	l = base.I32_wrap_i64(dH)
	goto b
aI:
	bE = 0
	k = bE
	d = bE
	l = az
	goto b
aJ:
	bF = k & 7
	bG = 0
	if 8 <= uint32(k) {
		goto aN
	}
	bK = i
	bL = bG
aO:
	aI = bK
	aJ = bL
	aK = bF
	ad = aI
	bM = aJ
	bN = aK
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	ae = ad + d
	bO = bN - 1
	if bO != 0 {
		aI = ae
		aJ = ad
		aK = bO
		ad = aI
		bM = aJ
		bN = aK
		goto aP
	}
	bP = ae
	bQ = ae
	bR = ae - d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bR
	N = bP
	aL = bQ
	goto aK
aN:
	ab = i
	bH = bG
	bI = k & 2147483640
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	aA = ab + d
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	aB = aA + d
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	aC = aB + d
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	aD = aC + d
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	aE = aD + d
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	aF = aE + d
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	aG = aF + d
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	ac = aG + d
	aH = bI - 8
	if aH != 0 {
		ab = ac
		bH = aG
		bI = aH
		goto aR
	}
	bJ = ac - d
	if bF == 0 {
		bP = ac
		bQ = aH
		bR = bJ
		goto aQ
	}
	bK = ac
	bL = bJ
	goto aO
aL:
	bS = l & 7
	if 8 <= uint32(l) {
		goto aS
	}
	b3 = N
	b4 = 0
	b5 = aL
aT:
	aM = b3
	aN = bS
	aO = b4
	ah = aM
	b6 = aN
	b7 = aO
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	aP = ah + 128
	b8 = b6 - 1
	if b8 != 0 {
		aM = aP
		aN = b8
		aO = ah
		ah = aM
		b6 = aN
		b7 = aO
		goto aU
	}
	b9 = aP
	ca = b5
	cb = aP - 128
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cb
	aQ = b9
	cc = ca
	goto aM
aS:
	g = N
	bT = l & 2147483640
	bU = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	bV = g + 896
	bW = g + 768
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = g + 640
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = g + 512
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	bZ = g + 384
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	af = g + 256
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = g + 128
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	*(*int32)(unsafe.Add(a, uint32(b0))) = g
	ag = g + 1024
	b1 = bT - 8
	if b1 != 0 {
		g = ag
		bT = b1
		bU = bV
		goto aW
	}
	b2 = ag - 128
	if bS == 0 {
		b9 = ag
		ca = af
		cb = b2
		goto aV
	}
	b3 = ag
	b4 = b2
	b5 = af
	goto aT
Z:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = O
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = cr
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 1
	ce = O
	cf = O
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ch
	cj = 0
	goto ad
af:
	m.StepsLeft = b
	return ck
}
func Fn1889(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, v, b8, b9, ca, cb, cc, b, a0, as, F int32
	var f, cd, ce, cf, cg, ch, ci, cj, e, ck, cl, G, cm, a1, cn, co int32
	var at, cp, H, au, cq, a2, w, I, a3, cr, cs, ct, J, cu, a4, cv int32
	var cw, a5, K, a6, a7, a8, a9, ba, bb, bc, bd, cx, cy, be, cz, n int32
	var x, av, cA, L, cB, cC, aw, cD, N, ax, cE, cF, cG, bf, cH, ay int32
	var o, cI, bg, p, O, cJ, cK, P, cL, cM, Q, cN, cO, cP, az, cQ int32
	var cR, bh, cS, cT, bi, bj, bk, bl, aA, cU, cV, R, cW, cX, bm, y int32
	var cY, bn, bo, S, g, cZ, c0, aB, c1, c2, c3, T, U, c4, bp, c5 int32
	var c6, V, W, c7, bq, c8, c9, br, da, db, bs, bt, bu, dc, aC, d int32
	var q, dd, de, X, df, dg, Y, dh, di, Z, dj, bv, dk, dl, aa, ab int32
	var dm, bw, dn, do, bx, by, bz, dp, aD, bA, aE, dq, dr, ac, ds, bB int32
	var dt, du, dv, ad, ae, af, dw, bC, dx, dy, bD, bE, bF, bG, dz, dA int32
	var aF, aG, aH, dB, dC, bH, aI, aJ, r, dD, bI, bJ, bK, z, ag, A int32
	var dE, dF, s, dG, dH, dI, ah, dJ, dK, bL, bM, bN, aK, aL, dL, aM int32
	var ai, bO, dM, B, aj, aN, dN, dO, dP, bP, dQ, aO, aP, aQ, dR, bQ int32
	var dS, C, D, dT, bR, dU, aR, t, dV, dW, ak, dX, dY, dZ, aS, d0 int32
	var bS, al, d1, d2, d3, am, bT, bU, d4, bV, bW, an, ao, ap, d5, d6 int32
	var aT, aU, aV, aW, d7, d8, aX, d9, ea, aq, eb, ec, bX, aY, bY, ed int32
	var ar, aZ, ee, ef, eg, eh, bZ, ei, ej, ek, b0, b1, el, em, en, h int32
	var i, j, k, l, eo, ep, eq, er, es, et, E, eu, ev, ew int32
	var b2 int64
	_, _ = cR, cS
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	b = l0
	a0 = u
	as = u
	F = u
	f = u
j:
	cd = m.G1
	if cd == 2 {
		goto k
	}
	e = u
l:
	ck = m.G1
	if ck == 0 {
		goto m
	}
	G = a0
n:
	cm = m.G1
	a1 = 0
	if base.B2i32(cm == a1)|base.B2i32(e == a1) != 0 {
		goto o
	}
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = G
	au = as
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	a2 = H
t:
	w = a2
	I = au
	a3 = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = m.G1
	if cr == 0 {
		goto v
	}
	J = a3
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cw = m.G1
	if cw == 0 {
		goto z
	}
	a8 = w
	a9 = I
	ba = J
A:
	bb = a8
	bc = a9
	bd = ba
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	n = bb
	x = bc
	av = bd
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	N = n
	ax = av
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	bf = N
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
J:
	ay = bf
	o = ax
c:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	p = ay
	O = x
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	P = O
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	Q = P
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	az = Q
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	bj = az
	bk = o
T:
	bl = bj
	aA = bk
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	R = bl
W:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	bm = R
	y = aA
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	S = p
	g = bm
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	aB = S
ad:
	c1 = m.G1
	if c1 == 0 {
		goto ae
	}
	T = aB
	U = y
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	V = T
	W = U
ah:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	br = V
aj:
	da = m.G1
	if da == 0 {
		goto ak
	}
	bs = br
al:
	bt = bs
	bu = W
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
ao:
	d = bt
	q = bu
d:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	X = g
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	Y = X
as:
	dh = m.G1
	if dh == 0 {
		goto at
	}
	Z = Y
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	aa = Z
	ab = q
aw:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
	bx = aa
ay:
	by = bx
	bz = ab
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	bA = by
	aE = bz
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	ac = bA
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	ad = ac
	ae = aE
	af = f
aG:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bD = ad
aI:
	bE = bD
	bF = ae
	bG = af
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	aF = bE
	aG = bF
	aH = bG
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	bH = d
	aI = aF
	aJ = aG
	r = aH
aO:
	dD = m.G1
	if dD == 0 {
		goto aP
	}
	z = bH
	ag = aI
	A = aJ
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	s = ag
aS:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 8) != 0 {
		goto aT
	}
	ah = z
aU:
	dJ = m.G1
	if dJ == 0 {
		goto aV
	}
	bN = ah
aW:
	aK = bN
	aL = s
e:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	B = aK
	aj = aL
	aN = A
aY:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	bP = aj
a0:
	dQ = m.G1
	if dQ == 0 {
		goto a1
	}
a2:
	aO = B
	aP = bP
	aQ = aN
f:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	C = aP
	D = aQ
a4:
	dT = m.G1
	if dT == 0 {
		goto a5
	}
	aR = aO
	t = r
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	ak = aR
a8:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	aS = ak
ba:
	d0 = m.G1
	if d0 != 0 {
		goto bb
	}
	bS = base.B2i32(aS == 0)
bc:
	al = bS
bd:
	d1 = m.G1
	if d1 == 0 {
		goto be
	}
	bV = al
	bW = C
bf:
	an = bV
	ao = bW
	ap = t
b:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
bh:
	aT = an
	aU = ao
	aV = D
	aW = ap
g:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	aX = aT
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
	aq = aX
bl:
	eb = m.G1
	if eb == 0 {
		goto bm
	}
	ar = aq
	aZ = aU
bn:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 11) != 0 {
		goto bo
	}
bp:
	eg = m.G1
	if eg == 0 {
		goto bq
	}
	bZ = ar
br:
	ei = m.G1
	if ei == 0 {
		goto bs
	}
	b0 = bZ
bt:
	b1 = b0
bu:
	el = m.G1
	if el == 0 {
		goto bv
	}
h:
	em = m.G1
	if em == 0 {
		goto bw
	}
bx:
	m.StepsLeft = c
	return
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b8
	a0 = cc
	as = b9
	F = ca
	f = cb
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	e = cj
	goto l
m:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = cl
	goto n
o:
	m.StepsLeft = c - 1
	Fn1692(m, G)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = G
		i = as
		j = F
		k = f
		l = 0
		goto a
	}
	goto p
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = base.B2i32(cp <= at)
	au = at
	goto r
s:
	if H != 0 {
		bb = H
		bc = au
		bd = F
		goto B
	}
	a2 = 16
	goto t
v:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+w)))
	J = ct
	goto w
x:
	m.StepsLeft = c - 1
	Fn1692(m, J)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	cv = m.G1
	if cv == a4 {
		h = w
		i = I
		j = J
		k = f
		l = a4
		goto a
	}
	goto y
z:
	a5 = w + 48
	K = I + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = base.B2i32(K < a6)
	if K < a6 {
		w = a5
		I = K
		a3 = a7
		goto u
	}
	a8 = a5
	a9 = K
	ba = a7
	goto A
C:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	n = cz
	x = be
	av = base.B2i32(cy == 0)
	goto D
E:
	if av == 0 {
		goto by
	}
	cC = base.B2i32(n == 0)
	if n == 0 {
		ay = cC
		o = n
		goto c
	}
	aw = n
bz:
	cD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	N = cD
	ax = aw
	goto F
by:
	L = 17924776
	cB = base.B2i32(n == L)
	if n == L {
		aw = L
		goto bz
	}
	ay = cB
	o = L
	goto c
G:
	m.StepsLeft = c - 1
	cF = m.T0[N].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		h = N
		i = x
		j = ax
		k = f
		l = 2
		goto a
	}
	bf = cF
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = bg
	O = base.B2i32(bg == 0)
	goto L
M:
	if O != 0 {
		bm = O
		y = o
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, _consts[62]))
	P = base.B2i32(cK == 0)
	goto N
O:
	if P != 0 {
		bl = P
		aA = o
		goto U
	}
	cM = *(*int32)(unsafe.Add(a, _consts[63]))
	Q = cM
	goto P
Q:
	m.StepsLeft = c - 1
	cO = m.T0[Q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		h = p
		i = Q
		j = o
		k = f
		l = 3
		goto a
	}
	az = cO
	goto R
S:
	cR = 18703064
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = bh - az
	cS = 18703100
	cT = *(*int32)(unsafe.Add(a, _consts[65]))
	bi = cT - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bi
	bj = bi
	bk = bh
	goto T
V:
	cV = *(*int32)(unsafe.Add(a, _consts[66]))
	R = cV
	goto W
X:
	m.StepsLeft = c - 1
	m.T0[R].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		h = p
		i = R
		j = aA
		k = f
		l = 4
		goto a
	}
	goto Y
aa:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S = base.B2i32(bo == bn)
	g = bo
	goto ab
ac:
	if S != 0 {
		bH = S
		aI = g
		aJ = y
		r = f
		goto aO
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	aB = base.B2i32(c0 == 6)
	goto ad
ae:
	if aB == 0 {
		goto bA
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if c2 == 0 {
		goto bB
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	T = g
	U = c3
	goto af
bA:
	d = g
	q = y
	goto d
bB:
	d = g
	q = y
	goto d
ag:
	if U != 0 {
		bt = T
		bu = U
		goto am
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	V = bp
	W = c6
	goto ah
ai:
	bq = 1
	m.StepsLeft = c - 1
	c8 = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, 0, bq, 9)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == bq {
		h = V
		i = g
		j = W
		k = f
		l = 5
		goto a
	}
	br = c8
	goto aj
ak:
	db = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bs = db
	goto al
an:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = aC
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(aC)
	goto ao
ap:
	de = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	X = base.B2i32(de < 0)
	goto aq
ar:
	if X != 0 {
		aF = X
		aG = q
		aH = f
		goto aM
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	Y = base.B2i32(dg == 0)
	goto as
at:
	if Y != 0 {
		bA = Y
		aE = q
		goto aC
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	Z = di
	goto au
av:
	if Z != 0 {
		by = Z
		bz = q
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bv)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	aa = bv
	ab = dl
	goto aw
ax:
	bw = 1
	m.StepsLeft = c - 1
	dn = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, 0, bw, 9)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bw {
		h = d
		i = aa
		j = ab
		k = f
		l = 6
		goto a
	}
	bx = dn
	goto ay
aA:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aD
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aD)
	goto aB
aD:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	ac = dr
	goto aE
aF:
	if ac != 0 {
		bE = ac
		bF = aE
		bG = f
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	ad = bB
	ae = dv + 3
	af = du
	goto aG
aH:
	bC = 1
	m.StepsLeft = c - 1
	dx = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, ae, bC, 5)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == bC {
		h = d
		i = ad
		j = ae
		k = af
		l = 7
		goto a
	}
	bD = dx
	goto aI
aK:
	dA = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(dA)
	goto aL
aN:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(dC)
	aT = d
	aU = aF
	aV = aG
	aW = aH
	goto g
aP:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bI != 0 {
		aT = bI
		aU = aI
		aV = aJ
		aW = r
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	z = bJ
	ag = bK
	A = base.B2i32(bK == 0)
	goto aQ
aR:
	if A != 0 {
		aK = z
		aL = ag
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	s = dF
	goto aS
aT:
	m.StepsLeft = c - 1
	dH = m.T0[s].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = z
		i = s
		j = A
		k = r
		l = 8
		goto a
	}
	ah = dH
	goto aU
aV:
	dK = base.B2i32(ah&2048 == 0)
	if ah&2048 == 0 {
		aK = dK
		aL = s
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bM = base.B2i32(bL&5 == 1)
	if bL&5 == 1 {
		aO = bM
		aP = s
		aQ = A
		goto f
	}
	bN = bM
	goto aW
aX:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = base.B2i32(ai == 0)
	if ai == 0 {
		aO = aM
		aP = ai
		aQ = bO
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = aM
	aj = dM
	aN = bO
	goto aY
aZ:
	m.StepsLeft = c - 1
	dO = m.T0[aj].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = B
		i = aj
		j = aN
		k = r
		l = 9
		goto a
	}
	bP = dO
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto a2
a3:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	C = bQ
	D = dS
	goto a4
a5:
	if D != 0 {
		dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		aR = 1
		t = dU
		goto a6
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bR)
	an = bR
	ao = C
	ap = r
	goto b
a7:
	if t != 0 {
		al = aR
		goto bd
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ak = dW
	goto a8
a9:
	m.StepsLeft = c - 1
	dY = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = ak
		i = C
		j = D
		k = t
		l = 10
		goto a
	}
	aS = dY
	goto ba
bb:
	bS = aS
	goto bc
be:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if d2 != 5 {
		goto bC
	}
bD:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(am)
	if al != 0 {
		an = al
		ao = am
		ap = t
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	bU = base.B2i32(bT != 6)
	if bT != 6 {
		an = bU
		ao = am
		ap = t
		goto b
	}
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d4)
	bV = bU
	bW = am
	goto bf
bC:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d3)
	goto bD
bg:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(d6)
	goto bh
bi:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = base.B2i32(d8 == 0)
	goto bj
bk:
	if aX != 0 {
		goto h
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aq = ea
	goto bl
bm:
	if aq != 0 {
		bZ = aq
		goto br
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ec + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bX != 0 {
		goto bE
	}
bF:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ar = 0
	aZ = ed
	goto bn
bE:
	aY = bX
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = 1
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if bY != 0 {
		aY = bY
		goto bG
	}
	goto bF
bo:
	m.StepsLeft = c - 1
	Fn1835(m, aZ, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ar
		i = aZ
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto bp
bq:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(eh)
	b1 = ar
	goto bu
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = base.B2i32(ek == 0)
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1087
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(b1)
	goto h
bw:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	goto bx
}
func Fn1901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, cB, cC, cD, cE, cF, d, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, b, k, i, bF, aD, aE, ah, aF, bG int32
	var bH, aG, aH, aI, aJ, aK, T, cW, cX, cY, cZ, c0, c1, c2, l, c3 int32
	var c4, bI, bJ, aL, p, h, c5, c6, bK, bL, c7, c8, c9, da, db, dc int32
	var ai, ab, q, N, n, r, o, s, t, dd, bM, bN, de, df, aj, dg int32
	var aM, dh, bO, bP, aN, ac, bQ, bR, di, dj, dk, bS, U, aO, O, dl int32
	var dm, bT, dn, V, do, bh, bU, bV, bW, W, aP, dp, dq, dr, P, aQ int32
	var ds, dt, aR, du, dv, dw, bi, dx, dy, bX, dz, dA, bY, bZ, b0, b1 int32
	var aS, dB, dC, ak, dD, dE, dF, b2, b3, bj, bk, bl, bm, bn, dG, dH int32
	var dI, aT, dJ, dK, dL, bo, dM, bp, aU, al, am, an, aV, dN, b4, aW int32
	var ad, aX, dO, dP, aY, dQ, dR, dS, b5, b6, dT, ao, X, bq, aZ, Y int32
	var a0, a1, ap, aq, ar, as, at, au, dU, a2, dV, b7, br, dW, dX, dY int32
	var bs, dZ, b8, d0, d1, a3, d2, av, aw, d3, b9, ca, cb, ax, ae, cc int32
	var cd, ce, a4, cf, bt, d4, d5, cg, bu, af, ay, d6, d7, ag, az, a5 int32
	var d8, ch, d9, ea, eb, bv, ec, ci, cj, a6, ed, bw, a7, ee, ef, eg int32
	var Z, eh, ck, cl, cm, ei, bx, cn, aa, co, cp, a8, by, ej, cq, Q int32
	var ek, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var el, em, en, eo, ep, eq, e, er, es, et int32
	var cr, eu, ev, ew, f, bz, a9, bA, cs, R, ex, ey, ez, aA, j, ct int64
	var S, cu, ba, bB, bb, eA, eB, eC, bc, aB, bd, be, bf, aC, eD, cv int64
	var cw, bC, cx, cy, bD, bg, bE, cz, cA, J, K, L int64
	_, _ = dy, dz
	g = 0
	cr = 0
	cB = m.G1
	if cB == 2 {
		goto f
	}
	b = l0
	k = l1
	i = l2
	f = l3
	bF = g
	aD = g
	aE = g
	ah = g
	aF = g
	bG = g
	bH = g
	aG = g
	aH = g
	aI = g
	aJ = g
	aK = g
	T = g
	bz = cr
	a9 = cr
g:
	cW = m.G1
	if cW == 2 {
		goto h
	}
	l = g
i:
	c3 = m.G1
	if c3 == 0 {
		goto j
	}
	aL = bF
	p = bG
	h = bH
k:
	c5 = m.G1
	if c5 == 0 {
		goto l
	}
	ai = aL
	ab = aD
	q = aE
	N = aF
	n = aG
	r = aH
	o = aI
	s = aJ
	t = aK
	aA = bz
	j = a9
m:
	dd = m.G1
	bM = 0
	if base.B2i32(dd == bM)|base.B2i32(l == bM) != 0 {
		goto n
	}
	aj = ah
o:
	dg = m.G1
	if dg == 0 {
		goto p
	}
	aM = ai
q:
	dh = m.G1
	if dh == 0 {
		goto r
	}
	bO = aM
	bP = ab
	ct = aA
s:
	aN = bO
	ac = bP
	bQ = aj
	bR = T
	S = ct
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = m.G1
	if di == 0 {
		goto u
	}
	U = aN
	aO = bQ
	O = bR
v:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	V = aO
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	bU = ac
	ba = S
z:
	bV = U
	bW = bU
	W = q
	aP = N
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dp = m.G1
	if dp == 0 {
		goto B
	}
	P = bV
	aQ = bW
C:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	aR = aQ
E:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bi = aR
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	bZ = bi
	b0 = aP
I:
	b1 = bZ
	aS = b0
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	ak = b1
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	b2 = W
P:
	b3 = P
	bj = ak
	bk = b2
	bl = V
	bm = aS
	bn = O
	bB = ba
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	aT = b3
S:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
	bo = bl
U:
	dM = m.G1
	if dM == 0 {
		Q = bo
		goto b
	}
	bp = aT
	aU = bj
	al = bk
	am = bo
	an = bm
	aV = bn
	bb = bB
d:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	aW = k
	ad = i
	aX = bp
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	aY = aW
Y:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	b5 = aY
aa:
	b6 = b5
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	ao = b6
	X = ad
	bq = aX
	aZ = aU
	Y = al
	a0 = am
	a1 = an
	ap = n
	aq = r
	ar = o
	as = s
	at = t
	au = aV
	bc = bb
	aB = j
e:
	dU = m.G1
	if dU != 0 {
		goto ad
	}
	a2 = base.B2i32(f <= 0)
ae:
	dV = m.G1
	if dV == 0 {
		goto af
	}
	br = a2
	be = bc
ag:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
	bs = br
ai:
	dZ = m.G1
	if dZ == 0 {
		av = bs
		aw = Y
		aC = be
		goto c
	}
	b8 = bs
	bf = be
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	av = b8
	aw = Y
	aC = bf
c:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	cb = av
	cv = aC
am:
	ax = ao
	ae = X
	cw = f
	cc = cb
	cd = aZ
	ce = aw
	a4 = a0
	cf = a1
	bt = h
	bC = cv
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d4 = m.G1
	if d4 == 0 {
		goto ao
	}
	bD = cw
	bu = cc
	af = cd
	ay = ce
	bg = bC
ap:
	d6 = m.G1
	if d6 == 0 {
		goto aq
	}
	ag = bu
	az = cf
	a5 = bt
ar:
	d8 = m.G1
	if az != 0 {
		goto as
	}
	ch = 1
at:
	if ch != 0 {
		goto au
	}
	cj = az
	a6 = a5
av:
	ed = m.G1
	if ed == 0 {
		goto aw
	}
	bE = bD
	a7 = a4
ax:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(l == 8) != 0 {
		goto ay
	}
	Z = ag
az:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
aB:
	ck = Z
	cl = a7
	cm = a6
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
	cq = cl
aE:
	Q = cq
b:
	ek = m.G1
	if ek == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 88
	cF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ev = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ew = *(*int64)(unsafe.Add(a, uint32(d)+60))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cG
	k = cV
	i = cH
	f = eu
	bF = cI
	aD = cJ
	aE = cK
	ah = cL
	aF = cM
	bG = cN
	bH = cO
	aG = cP
	aH = cQ
	aI = cR
	aJ = cS
	aK = cT
	T = cU
	bz = ev
	a9 = ew
	goto g
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = H
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 88
	m.StepsLeft = c
	return 0
h:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	l = c2
	goto i
j:
	c4 = m.G0
	bI = c4 - 32
	m.G0 = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = base.B2i32(bJ <= 0)
	p = bI
	h = bJ
	goto k
l:
	if aL != 0 {
		ao = k
		X = i
		bq = aL
		aZ = aD
		Y = aE
		a0 = ah
		a1 = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
		bc = bz
		aB = a9
		goto e
	}
	bA = base.I64_extend_i32_s(i) + f
	c6 = base.B2i32(bA <= base.I64_extend_i32_u(h))
	if bA <= base.I64_extend_i32_u(h) {
		ao = k
		X = i
		bq = c6
		aZ = aD
		Y = aE
		a0 = ah
		a1 = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
		bc = bA
		aB = a9
		goto e
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	ex = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	ey = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	ez = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ey
	dc = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	ai = bL & 17334143
	ab = dc
	q = db
	N = c9
	n = bK
	r = bL
	o = c8
	s = c7
	t = da
	aA = cs
	j = ez
	goto m
n:
	bN = 0
	m.StepsLeft = c - 1
	de = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, b, ai, bN)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = k
		v = i
		J = f
		w = ai
		x = ab
		y = q
		z = ah
		A = N
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = T
		K = aA
		L = j
		I = bN
		goto a
	}
	aj = de
	goto o
p:
	if aj != 0 {
		bp = ai
		aU = ab
		al = q
		am = aj
		an = N
		aV = T
		bb = aA
		goto d
	}
	aM = base.B2i32(q == 0)
	goto q
r:
	if aM != 0 {
		b3 = aM
		bj = ab
		bk = q
		bl = aj
		bm = N
		bn = T
		bB = aA
		goto Q
	}
	bO = N
	bP = q
	ct = 0
	goto s
u:
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if j < base.I64_extend_i32_s(aN)+S {
		goto aG
	}
	bS = aN
aH:
	U = bS
	aO = ac + 4
	O = dk
	goto v
aG:
	bS = base.I32_wrap_i64(j - S)
	goto aH
w:
	m.StepsLeft = c - 1
	dm = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, b, aO, U, S)
	a = m.M
	c = m.StepsLeft
	bT = 1
	dn = m.G1
	if dn == bT {
		u = k
		v = i
		J = f
		w = U
		x = ac
		y = q
		z = aO
		A = N
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = S
		L = j
		I = bT
		goto a
	}
	V = dm
	goto x
y:
	if V != 0 {
		bp = U
		aU = ac
		al = q
		am = V
		an = N
		aV = O
		bb = S
		goto d
	}
	cu = base.I64_extend_i32_s(U) + S
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh != 0 {
		aN = U
		ac = bh
		bQ = V
		bR = O
		S = cu
		goto t
	}
	bU = bh
	ba = cu
	goto z
B:
	dq = *(*int32)(unsafe.Add(a, _consts[62]))
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	P = dr
	aQ = base.B2i32(dq == 0)
	goto C
D:
	if aQ != 0 {
		b1 = aQ
		aS = aP
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = dt
	goto E
F:
	m.StepsLeft = c - 1
	dv = m.T0[aR].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		u = k
		v = i
		J = f
		w = P
		x = aR
		y = W
		z = V
		A = aP
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = ba
		L = j
		I = 2
		goto a
	}
	bi = dv
	goto G
H:
	dy = 18703064
	bX = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = bX - bi
	dz = 18703100
	dA = *(*int32)(unsafe.Add(a, _consts[65]))
	bY = dA - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bY
	bZ = bY
	b0 = bX
	goto I
K:
	dC = *(*int32)(unsafe.Add(a, _consts[66]))
	ak = dC
	goto L
M:
	m.StepsLeft = c - 1
	m.T0[ak].(func(*base.Module, int32))(m, W)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		u = k
		v = i
		J = f
		w = P
		x = ak
		y = W
		z = V
		A = aS
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = ba
		L = j
		I = 3
		goto a
	}
	goto N
O:
	if P != 0 {
		bV = P
		bW = ak
		W = P
		aP = aS
		goto A
	}
	b2 = P
	goto P
R:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	aT = dI
	goto S
T:
	m.StepsLeft = c - 1
	dK = m.T0[aT].(func(*base.Module, int32, int32, int32, int64) int32)(m, b, k, i, f)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		u = k
		v = i
		J = f
		w = aT
		x = bj
		y = bk
		z = bl
		A = bm
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = bn
		K = bB
		L = j
		I = 4
		goto a
	}
	bo = dK
	goto U
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = b4
	ad = b + 24
	aX = base.B2i32(b4 == 0)
	goto W
X:
	if aX != 0 {
		b6 = aW
		goto ab
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aY = dP
	goto Y
Z:
	m.StepsLeft = c - 1
	dR = m.T0[aY].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		u = aY
		v = ad
		J = f
		w = aX
		x = aU
		y = al
		z = am
		A = an
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = aV
		K = bb
		L = j
		I = 5
		goto a
	}
	b5 = dR
	goto aa
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	eA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	Q = am
	goto b
ad:
	a2 = bq
	goto ae
af:
	if a2 != 0 {
		b8 = a2
		bf = bc
		goto aj
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b7 = base.B2i32(bd == f)
	if bd == f {
		av = b7
		aw = Y
		aC = bd
		goto c
	}
	br = b7
	be = bd
	goto ag
ah:
	m.StepsLeft = c - 1
	dX = Fn1902(m, b, f)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		u = ao
		v = X
		J = f
		w = br
		x = aZ
		y = Y
		z = a0
		A = a1
		B = h
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = be
		L = aB
		I = 6
		goto a
	}
	bs = dX
	goto ai
ak:
	d1 = base.B2i32(f != 0)
	if f != 0 {
		av = d1
		aw = Y
		aC = bf
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d2 = base.B2i32(a3 == 0)
	if a3 == 0 {
		av = d2
		aw = a3
		aC = bf
		goto c
	}
	if X != 0 {
		goto aI
	}
aJ:
	Q = 0
	goto b
aI:
	base.MemoryCopy(m, a3+4, ao, X)
	goto aJ
al:
	b9 = 0
	ca = base.B2i32(b9 < X)
	if ca != b9 {
		eD = *(*int64)(unsafe.Add(a, uint32(b)+16))
		cb = ca
		cv = eD
		goto am
	}
	Q = 0
	goto b
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cx = base.I64_extend_i32_s(cg)
	cy = base.I64_rem_s(bC, cx)
	bD = cx
	bu = base.B2i32(cy == 0)
	af = d5
	ay = cg
	bg = cy
	goto ap
aq:
	if bu != 0 {
		d7 = *(*int32)(unsafe.Add(a, _consts[22]))
		ag = ay + 4
		az = d7
		a5 = 0
		goto ar
	}
	ck = af
	cl = a4
	cm = bt
	goto aC
as:
	ch = d8
	goto at
au:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 7) != 0 {
		goto aK
	}
	bv = az
aL:
	ec = m.G1
	if ec != 0 {
		goto aM
	}
	ci = base.B2i32(bv != 0)
aN:
	cj = bv
	a6 = ci
	goto av
aK:
	m.StepsLeft = c - 1
	ea = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = ax
		v = ae
		J = bD
		w = ag
		x = af
		y = ay
		z = a4
		A = az
		B = a5
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = bg
		L = aB
		I = 7
		goto a
	}
	bv = ea
	goto aL
aM:
	ci = a5
	goto aN
aw:
	bw = 3082
	if ag <= 0 {
		Q = bw
		goto b
	}
	if a6 != 0 {
		Q = bw
		goto b
	}
	bE = base.I64_extend_i32_u(ag)
	a7 = bw
	goto ax
ay:
	m.StepsLeft = c - 1
	ef = Fn1588(m, bE)
	a = m.M
	c = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		u = ax
		v = ae
		J = bE
		w = ag
		x = af
		y = ay
		z = a7
		A = cj
		B = a6
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = bg
		L = aB
		I = 8
		goto a
	}
	Z = ef
	goto az
aA:
	if Z == 0 {
		Q = a7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	if af != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	goto aB
aO:
	*(*int32)(unsafe.Add(a, uint32(af))) = Z
	goto aP
aD:
	bx = base.I32_wrap_i64(bg)
	cn = ay - bx
	if ae < cn {
		goto aQ
	}
	aa = cn
aR:
	co = 0
	cp = base.B2i32(aa == co)
	if cp == co {
		goto aS
	}
aT:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cA = cz + base.I64_extend_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	a8 = 0
	by = ae - aa
	ej = base.B2i32(a8 < by)
	if a8 < by {
		ax = ax + aa
		ae = by
		cw = cz
		cc = ej
		cd = bx
		ce = aa
		a4 = a8
		cf = cp
		bt = cm
		bC = cA
		goto an
	}
	cq = a8
	goto aE
aQ:
	aa = ae
	goto aR
aS:
	base.MemoryCopy(m, ck+bx+4, ax, aa)
	goto aT
aF:
	m.G0 = p + 32
	m.StepsLeft = c
	return Q
}
func Fn1914(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, H, I, J, K, L, g, N, O, P, Q, R, b, h, u, v int32
	var w, S, T, U, V, W, X, Y, n, Z, aa, x, y, ab, e, k int32
	var c, ac, ad, o, z, ae, af, ag, ah, ai, p, l, aj, A, ak, al int32
	var q, B, am, r, an, ao, ap, aq, ar, as, s, t, at, C, au, f int32
	var av, D, E, F, G, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	b = l0
	h = l1
	u = j
	v = j
	w = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = j
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = u
	k = v
	c = w
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	p = h
	l = k
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
l:
	al = m.G1
	if al == 0 {
		f = l
		goto a
	}
	q = p
	B = l
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	s = b
	t = B
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	f = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = N
	h = O
	u = R
	v = P
	w = Q
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto f
g:
	aa = m.G0
	x = aa - 32
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ab)
	e = y
	k = base.B2i32(uint32(h) < 10)
	c = x
	goto h
i:
	if k != 0 {
		q = h
		B = k
		goto m
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(o)
	z = h - 10
	switch z {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1101
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1102
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 76214
	*(*int32)(unsafe.Add(a, uint32(c))) = 16837379
	p = z
	l = 11
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1101
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1102
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ah
	f = o
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1084
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1085
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = af
	f = o
	goto a
k:
	m.StepsLeft = d - 1
	Fn1577(m, 11, 16911088, c)
	a = m.M
	d = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		D = b
		E = p
		F = l
		G = 0
		goto b
	}
	goto l
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	an = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(an)
	switch q - 2 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1101
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1103
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16943993
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 76238
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16837379
	s = c + 16
	t = 11
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1104
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1105
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ar
	f = r
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1101
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1103
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ap
	f = r
	goto a
p:
	m.StepsLeft = d - 1
	Fn1577(m, 11, 16911088, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		D = s
		E = q
		F = t
		G = C
		goto b
	}
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = d
	return f
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, dk, dl, dm, dn, do, J, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, d, bT, e, bU, a8, ap, ag, bV, bW, bX, dz, dA, dB, dC, dD int32
	var dE, dF, i, dG, dH, bY, a9, dI, bZ, ba, c, f, g, dJ, dK, dL int32
	var dM, ah, h, dN, b0, dO, b1, b2, dP, dQ, dR, dS, E, dT, b3, dU int32
	var b4, dV, dW, dX, b5, ai, aP, dY, b6, aQ, aq, dZ, b7, d0, d1, b8 int32
	var bb, F, ar, d2, b9, aR, ca, aS, d3, aT, cb, ad, as, aU, d4, bc int32
	var cc, cd, bd, be, ce, cf, cg, ch, ci, bf, bg, bh, d5, d6, at, au int32
	var av, d7, d8, d9, ea, aV, aW, K, eb, cj, ec, ed, ck, ee, cl, z int32
	var aX, ef, eg, cm, eh, L, ei, ej, cn, ek, el, em, en, eo, co, ep int32
	var eq, A, cp, er, es, et, eu, ev, ew, ex, cq, ey, ez, eA, eB, eC int32
	var cr, eD, cs, bi, eE, ct, cu, eF, eG, cv, cw, aw, eH, cx, eI, eJ int32
	var eK, eL, eM, eN, cy, eO, eP, eQ, eR, eS, eT, cz, bj, eU, eV, eW int32
	var ax, eX, eY, eZ, cA, aY, e0, e1, cB, cC, bk, e2, e3, ae, S, e4 int32
	var e5, aZ, e6, e7, e8, bl, e9, bm, aj, af, ak, fa, a0, cD, bn, bo int32
	var bp, fb, bq, cE, al, ay, am, az, aA, aB, aC, aD, aE, aF, aG, fc int32
	var fd, fe, k, aa, B, l, ab, br, N, an, O, P, G, ff, fg, bs int32
	var cF, cG, fh, aH, cH, cI, a1, fi, bt, bu, bv, cJ, fj, fk, cK, a2 int32
	var bw, cL, fl, fm, cM, cN, bx, cO, cP, cQ, by, cR, fn, fo, cS, cT int32
	var cU, cV, cW, cX, cY, a3, fp, fq, bz, bA, bB, cZ, fr, fs, c0, c1 int32
	var bC, c2, c3, c4, j, ft, c5, fu, fv, fw, fx, bD, bE, a4, bF, T int32
	var aI, H, fy, fz, bG, ao, fA, bH, fB, c6, c7, aJ, aK, aL, fC, c8 int32
	var c9, da, bI, bJ, bK, fD, fE, C, U, V, n, W, X, Y, Z, D int32
	var I, Q, fF, fG, fH, fI, fJ, a5, fK, fL, fM, db, bL, fN, bM, fO int32
	var fP, fQ, fR, fS, a6, fT, fU, fV, fW, bN, bO, aM, dc, fX, fY, fZ int32
	var f0, f1, f2, f3, dd, f4, f5, bP, bQ, f6, de, f7, f8, df, f9, ga int32
	var gb, gc, gd, ge, gf, a7, gg, gh, gi, dg, gj, dh, gk, gl, aN, aO int32
	var gm, o, p, q, r, s, t, u, v, w, x, y, gn, gp, gq, gr int32
	var gs, gt, R, gu, gv, gw int32
	var di, bR, dj, bS int64
	ac = 0
	dk = m.G1
	if dk == 2 {
		goto u
	}
	d = l0
	bT = l1
	e = l2
	bU = l3
	a8 = ac
	ap = ac
	ag = ac
	bV = ac
	bW = ac
	bX = ac
v:
	dz = m.G1
	if dz == 2 {
		goto w
	}
	i = ac
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	ba = bT
	c = bU
	f = bV
	g = bW
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	ah = ba
	h = bX
B:
	dN = m.G1
	if ah != 0 {
		goto C
	}
	b0 = 1
D:
	if b0 != 0 {
		goto E
	}
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	E = a8
H:
	dT = m.G1
	if E != 0 {
		goto I
	}
	b3 = 1
J:
	if b3 != 0 {
		goto K
	}
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	ai = ah
	aP = ap
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	aQ = aP
	aq = ag
P:
	dZ = m.G1
	if dZ == 0 {
		goto Q
	}
	bb = ai
	F = aQ
	ar = aq
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	bf = bb
	bg = E
	bh = ar
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	at = bf
	au = bg
	av = bh
e:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	aV = at
	aW = au
	K = av
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	ck = aV
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	z = ck
	aX = aW
ab:
	ef = m.G1
	if ef == 0 {
		goto ac
	}
	L = aX
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
af:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	eS = m.G1
	if eS == 0 {
		ae = z
		S = L
		goto c
	}
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	bj = z
ak:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
	ax = bj
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 6) != 0 {
		goto an
	}
ao:
	eZ = m.G1
	if eZ == 0 {
		ae = ax
		S = L
		goto c
	}
	cA = ax
	aY = L
ap:
	e0 = m.G1
	if e0 == 0 {
		goto aq
	}
	bk = cA
ar:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	ae = bk
	S = aY
c:
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	aZ = ae
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	bl = aZ
ax:
	e9 = m.G1
	if e9 == 0 {
		C = d
		U = bl
		V = e
		n = c
		W = S
		X = F
		Y = i
		Z = K
		D = f
		I = g
		Q = h
		goto b
	}
	bm = bl
	aj = S
	af = F
	ak = K
k:
	fa = m.G1
	if fa == 0 {
		goto ay
	}
	cD = bm
	bn = aj
	bo = af
	bp = ak
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	cE = cD
aB:
	al = d
	ay = cE
	am = e
	az = c
	aA = bn
	aB = bo
	aC = i
	aD = bp
	aE = f
	aF = g
	aG = h
l:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aC == 9) != 0 {
		goto aC
	}
aD:
	fe = m.G1
	if fe == 0 {
		C = al
		U = ay
		V = am
		n = az
		W = aA
		X = aB
		Y = aC
		Z = aD
		D = aE
		I = aF
		Q = aG
		goto b
	}
	k = al
	aa = ay
	B = am
	l = az
	ab = aA
	br = aB
	N = aC
	an = aD
	O = aE
	P = aF
	G = aG
m:
	ff = m.G1
	if ff == 0 {
		goto aE
	}
	j = br
aF:
	ft = m.G1
	if j != 0 {
		goto aG
	}
	c5 = 1
aH:
	if c5 != 0 {
		goto aI
	}
aJ:
	fx = m.G1
	if fx == 0 {
		goto aK
	}
	bI = aa
	bJ = ab
	bK = an
aL:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(N == 11) != 0 {
		goto aM
	}
aN:
	C = k
	U = bI
	V = B
	n = l
	W = bJ
	X = j
	Y = N
	Z = bK
	D = O
	I = P
	Q = G
b:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	db = V
	bL = I
aP:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(Y == 12) != 0 {
		goto aQ
	}
	dh = n
aR:
	gk = m.G1
	if gk == 0 {
		goto aS
	}
aT:
	aN = D
	aO = bL
f:
	gm = m.G1
	if gm == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	du = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dp
	bT = dy
	e = dq
	bU = dr
	a8 = ds
	ap = dt
	ag = du
	bV = dv
	bW = dw
	bX = dx
	goto v
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = y
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = x
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 40
	m.StepsLeft = b
	return 0
w:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	i = dF
	goto x
y:
	dH = m.G0
	bY = dH - 16
	m.G0 = bY
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = dI | 64
	bZ = 0
	ba = base.B2i32(e == bZ)
	c = a9
	f = bY
	g = bZ
	goto z
A:
	if ba != 0 {
		aN = f
		aO = g
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dL + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	ah = base.B2i32(dM == 0)
	h = dK
	goto B
C:
	b0 = dN
	goto D
E:
	dO = m.G1
	b1 = 0
	if base.B2i32(dO == b1)|base.B2i32(i == b1) != 0 {
		goto aV
	}
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	goto F
aV:
	b2 = 0
	m.StepsLeft = b - 1
	Fn2027(m, d, e, b2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = d
		p = ah
		q = e
		r = c
		s = a8
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b2
		goto a
	}
	goto aW
aX:
	aN = f
	aO = 1
	goto f
G:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = dS
	goto H
I:
	b3 = dT
	goto J
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 1) != 0 {
		goto aY
	}
aZ:
	dW = m.G1
	if dW == 0 {
		C = d
		U = ah
		V = e
		n = c
		W = E
		X = ap
		Y = i
		Z = ag
		D = f
		I = g
		Q = h
		goto b
	}
	goto L
aY:
	m.StepsLeft = b - 1
	Fn2027(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	dV = m.G1
	if dV == b4 {
		o = d
		p = ah
		q = e
		r = c
		s = E
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b4
		goto a
	}
	goto aZ
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = b5
	aP = base.B2i32(b5 == 0)
	goto N
O:
	if aP != 0 {
		cD = ai
		bn = E
		bo = aP
		bp = ag
		goto az
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aQ = b6
	aq = base.B2i32(b6&223 != 67)
	goto P
Q:
	if aq != 0 {
		bm = ai
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	d0 = base.B2i32(b7&223 != 82)
	if b7&223 != 82 {
		bm = d0
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(h)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bb = b8
	F = d1
	ar = base.B2i32(9 < uint32((b8-48)&255))
	goto R
S:
	if ar != 0 {
		cc = E
		cd = ar
		goto n
	}
	b9 = bb
	aR = E + 1
	ca = ar
	di = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = di*10 + base.I64_extend_i32_u(b9)&255 - 48
	if 4294967295 < uint64(bR) {
		cc = aR
		cd = ca
		goto n
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	d3 = base.B2i32(246 <= uint32((aS-58)&255))
	if 246 <= uint32((aS-58)&255) {
		b9 = aS
		aR = aR + 1
		ca = d3
		di = bR
		goto a0
	}
	aT = base.I32_wrap_i64(bR)
	cb = aS & 255
	if cb != 0 {
		goto a1
	}
	ad = aT
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ad
	if cb != 0 {
		bd = aT
		be = ad
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = base.B2i32(uint32(aT) <= uint32(as))
	if uint32(aT) <= uint32(as) {
		at = as
		au = aU
		av = ad
		goto e
	}
	d4 = base.B2i32(as == 0)
	if as == 0 {
		at = d4
		au = aU
		av = ad
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if bc != 0 {
		cg = bc
		ch = aU
		ci = ad
		goto p
	}
	at = bc
	au = aU
	av = ad
	goto e
p:
	bf = cg
	bg = ch
	bh = ci
	goto T
o:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		at = cf
		au = bd
		av = be
		goto e
	}
	cg = cf
	ch = bd
	ci = be
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	bd = cc
	be = cd
	goto o
a1:
	ad = 0
	goto a2
U:
	m.StepsLeft = b - 1
	Fn2027(m, d, e, 16883185)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = d
		p = bf
		q = e
		r = c
		s = bg
		t = F
		u = bh
		v = f
		w = g
		x = h
		y = 2
		goto a
	}
	goto V
W:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	d9 = d8 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = ea
	aW = f + 12
	K = f + 8
	goto X
Y:
	cj = 0
	m.StepsLeft = b - 1
	ec = Fn1791(m, c, aV, -1, cj, cj, aW, K)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = d
		p = aV
		q = e
		r = c
		s = aW
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 3
		goto a
	}
	ck = ec
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(F)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = cl
	aX = base.B2i32(cl == 0)
	goto ab
ac:
	if aX != 0 {
		cA = z
		aY = aX
		goto ap
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cm = eg & 1
	if cm != 0 {
		ae = z
		S = cm
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eh < z {
		goto a3
	}
a4:
	L = z - 7
	goto ad
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	goto a4
ae:
	switch L {
	case 0:
	default:
		goto ai
	case 2:
		ae = z
		S = L
		goto c
	}
	goto af
ag:
	cn = 0
	ek = m.G1
	if ek == 2 {
		goto a5
	}
	A = c
	cp = cn
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	cq = cn
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	bi = cp
ba:
	eE = m.G1
	ct = 0
	if base.B2i32(eE == ct)|base.B2i32(cq == ct) != 0 {
		goto bb
	}
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
d:
	eR = m.G1
	if eR == 1 {
		o = d
		p = z
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 4
		goto a
	}
	goto ah
a5:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(co)))
	eq = *(*int32)(unsafe.Add(a, uint32(co)+4))
	A = ep
	cp = eq
	goto a6
be:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cu
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = A
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bi
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto d
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cq = ex
	goto a8
a9:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if ez != 0 {
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+84)))
	if eA != 0 {
		goto d
	}
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(A)+220))
	if 0 < eC {
		goto bf
	}
bg:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+332)) = uint16(cr)
	eD = *(*int32)(unsafe.Add(a, uint32(A)+328))
	*(*int32)(unsafe.Add(a, uint32(A)+328)) = eD + 1
	cs = *(*int32)(unsafe.Add(a, uint32(A)+288))
	if cs == cr {
		goto d
	}
	bi = cs
	goto ba
bf:
	*(*int32)(unsafe.Add(a, uint32(A)+320)) = 1
	goto bg
bb:
	cu = 0
	m.StepsLeft = b - 1
	Fn1644(m, bi, 16779079, cu)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto be
	}
	goto bc
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(A)+288))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+164))
	if cw == 0 {
		goto d
	}
	aw = cw
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 7
	eH = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = eH + 1
	cx = *(*int32)(unsafe.Add(a, uint32(aw)+164))
	if cx != 0 {
		aw = cx
		goto bh
	}
	goto d
aj:
	cz = base.B2i32(z&255 == 6)
	if z&255 == 6 {
		ae = cz
		S = L
		goto c
	}
	bj = cz
	goto ak
al:
	m.StepsLeft = b - 1
	eV = Fn1654(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		o = d
		p = bj
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 5
		goto a
	}
	ax = eV
	goto am
an:
	m.StepsLeft = b - 1
	Fn2027(m, d, e, ax)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		o = d
		p = ax
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 6
		goto a
	}
	goto ao
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	cC = base.B2i32(cB == 0)
	if cB == 0 {
		ae = cC
		S = aY
		goto c
	}
	bk = cC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2027(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = d
		p = bk
		q = e
		r = c
		s = aY
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 18689248
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = e5
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = Fn1639(m, aZ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		o = d
		p = aZ
		q = e
		r = c
		s = S
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 8
		goto a
	}
	bl = e7
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	if af != 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	k = d
	aa = a0
	B = e
	l = c
	ab = aj
	br = af
	N = i
	an = ak
	O = f
	P = g
	G = h
	goto m
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bq != 0 {
		k = d
		aa = bq
		B = e
		l = c
		ab = bn
		br = bo
		N = i
		an = bp
		O = f
		P = g
		G = h
		goto m
	}
	cE = bq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2027(m, al, am, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = al
		p = ay
		q = am
		r = az
		s = aA
		t = aB
		u = aD
		v = aE
		w = aF
		x = aG
		y = 9
		goto a
	}
	goto aD
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(fg+G<<4)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cF < cG {
		goto bi
	}
bj:
	c4 = 0
bk:
	j = c4
	goto aF
bi:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = cF
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = base.B2i32(uint32(aH) < 2)
	cI = fh + (aH^cH)<<4
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if bs == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cI)))
	bt = fi
	bu = bs
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv == cJ {
		goto bn
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[60]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[60]))))
	if fj != fk {
		goto bo
	}
bp:
	cK = 1
	bt = bt + cK
	bu = bu + cK
	goto bm
i:
	c3 = aH + 1
	if c3 != cG {
		aH = c3
		goto bl
	}
	goto bj
h:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cM == 0 {
		goto bq
	}
	cN = cM
	bx = aa + 1
	cO = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = (cO + cN&223) * -1640531535
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cQ != 0 {
		cN = cQ
		bx = bx + 1
		cO = cP
		goto br
	}
	by = cP
bs:
	cR = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	if cR != 0 {
		goto bt
	}
	cT = a1 + 28
	cU = a1 + 32
bu:
	cV = 18703460
	cW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cW == 0 {
		bC = cV
		goto j
	}
	cX = cU
	cY = cW
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fp = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if by != fp {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	bz = fq
	bA = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == cZ {
		goto bx
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[60]))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[60]))))
	if fr != fs {
		goto q
	}
by:
	c0 = 1
	bz = bz + c0
	bA = bA + c0
	goto bw
bo:
	if cH != aH {
		goto i
	}
	a2 = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[61]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a2+bs))))
	if bw == cL {
		goto bA
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[60]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[60]))))
	if fl != fm {
		goto i
	}
bB:
	a2 = a2 + 1
	goto bz
bn:
	if bv != 0 {
		goto bp
	}
	goto h
bA:
	if bw != 0 {
		goto bB
	}
	goto h
bq:
	by = 0
	goto bs
bt:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	fo = base.I32_rem_u_s(by, fn)
	cS = cR + fo<<3
	cT = cS
	cU = cS + 4
	goto bu
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if c2 != 0 {
		c4 = c2
		goto bk
	}
	goto i
bC:
	bC = cV
	goto j
q:
	c1 = cY - 1
	if c1 != 0 {
		cX = a3
		cY = c1
		goto bv
	}
	goto bC
bx:
	if bB != 0 {
		goto by
	}
	bC = a3
	goto j
aG:
	c5 = ft
	goto aH
aI:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(N == 10) != 0 {
		goto bD
	}
bE:
	fw = m.G1
	if fw == 0 {
		C = k
		U = aa
		V = B
		n = l
		W = ab
		X = j
		Y = N
		Z = an
		D = O
		I = P
		Q = G
		goto b
	}
	goto aJ
bD:
	m.StepsLeft = b - 1
	Fn2027(m, k, B, 16782762)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = k
		p = aa
		q = B
		r = l
		s = ab
		t = j
		u = an
		v = O
		w = P
		x = G
		y = 10
		goto a
	}
	goto bE
aK:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((bD-48)&255) {
		c6 = bD
		c7 = ab
		goto r
	}
	bE = bD
	a4 = ab + 1
	dj = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dj*10 + base.I64_extend_i32_u(bE)&255 - 48
	if 4294967295 < uint64(bS) {
		c6 = bE
		c7 = a4
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if 246 <= uint32((bF-58)&255) {
		bE = bF
		a4 = a4 + 1
		dj = bS
		goto bF
	}
	T = base.I32_wrap_i64(bS)
	aI = bF & 255
	if aI != 0 {
		goto bG
	}
	H = T
bH:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = H
	if aI != 0 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	if uint32(H) < 2 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(fy) < uint32(T) {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if bG == 0 {
		C = k
		U = bG
		V = B
		n = l
		W = H
		X = j
		Y = N
		Z = T
		D = O
		I = P
		Q = G
		goto b
	}
	ao = bG
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != j {
		goto bJ
	}
bK:
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bH != 0 {
		ao = bH
		goto bI
	}
	C = k
	U = bH
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
s:
	bI = c8
	bJ = c9
	bK = da
	goto aL
g:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if fC == 0 {
		C = k
		U = aJ
		V = B
		n = l
		W = aK
		X = j
		Y = N
		Z = aL
		D = O
		I = P
		Q = G
		goto b
	}
	c8 = aJ
	c9 = aK
	da = aL
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	aJ = c6
	aK = c7
	aL = an
	goto g
bG:
	H = 0
	goto bH
bL:
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if fB != 0 {
		c8 = ao
		c9 = H
		da = T
		goto s
	}
	C = k
	U = ao
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if H == fA {
		goto bL
	}
	goto bK
aM:
	m.StepsLeft = b - 1
	Fn2027(m, k, B, 16883185)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = k
		p = bI
		q = B
		r = l
		s = bJ
		t = j
		u = bK
		v = O
		w = P
		x = G
		y = 11
		goto a
	}
	goto aN
aO:
	fG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH != 0 {
		aN = D
		aO = I
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(fJ+Q<<4)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if uint32(fK+fL+fM) <= uint32(fI) {
		aN = D
		aO = I
		goto f
	}
	db = a5
	bL = 1
	goto aP
aQ:
	bM = 0
	fO = m.G1
	if fO == 2 {
		goto bM
	}
	bN = n
	bO = 16801938
	aM = bM
	dc = bM
bN:
	fX = m.G1
	if fX == 2 {
		goto bO
	}
	dd = bM
bP:
	f4 = m.G1
	if f4 == 0 {
		goto bQ
	}
	bQ = dc
bR:
	f6 = m.G1
	de = 0
	if base.B2i32(f6 == de)|base.B2i32(dd == de) != 0 {
		goto bS
	}
	df = aM
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gj = m.G1
	if gj == 1 {
		o = C
		p = U
		q = db
		r = n
		s = W
		t = X
		u = Z
		v = D
		w = bL
		x = Q
		y = 12
		goto a
	}
	dh = dg
	goto aR
bM:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(a6)))
	fU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bN = fT
	bO = fU
	aM = fV
	dc = fW
	goto bN
bV:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bN
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bQ
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	dg = 0
	goto t
bO:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	dd = f3
	goto bP
bQ:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aM
	bQ = bP
	goto bR
bS:
	m.StepsLeft = b - 1
	f7 = Fn1659(m, bN, bO, aM)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bV
	}
	df = f7
	goto bT
bU:
	m.G0 = bQ + 16
	dg = df
	goto t
aS:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(gl))) = dh
	goto aT
aU:
	m.G0 = aN + 16
	m.StepsLeft = b
	return aO
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, b, f, aj, ak, aa, N int32
	var av, W, aZ, bf, al, ab, aw, bg, ac, ad, ae, af, ag, cA, cB, cC int32
	var cD, cE, cF, cG, o, cH, cI, ax, p, cJ, bh, X, am, cK, cL, bi int32
	var bj, cM, cN, an, r, cO, bk, a0, cP, cQ, O, cR, cS, ah, cT, bl int32
	var cU, bm, cV, cW, cX, ay, bn, cY, cZ, c0, bo, a1, bp, bq, br, c1 int32
	var a2, ai, az, a3, aA, c2, c3, bs, Y, a4, c4, bt, a5, c5, a6, bu int32
	var a7, aB, ao, c6, bv, aC, a8, s, g, h, c7, bw, bx, by, bz, t int32
	var P, q, j, bA, bB, a9, u, n, k, l, c8, c9, aD, da, db, aE int32
	var dc, aF, dd, aG, de, aH, ba, bb, aI, aJ, df, dg, dh, di, v, ap int32
	var dj, dk, bC, dl, dm, bD, Q, dn, do, aK, dp, bE, dq, dr, ds, dt int32
	var aq, bF, du, dv, dw, bc, bG, bH, dx, dy, dz, aL, aM, aN, dA, dB int32
	var bI, bJ, ar, dC, dD, as, dE, dF, bK, dG, aO, dH, dI, bL, at, aP int32
	var bM, dJ, bd, bN, bO, dK, bP, dL, aQ, aR, aS, aT, aU, aV, dM, dN int32
	var dO, bQ, dP, Z, R, S, T, U, V, dQ, bR, bS, aW, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dR, aX, dS int32
	var dT, b9, dU, aY, ca, cb, dV, dW, dX, dY, dZ, d0, au, d1, be, d2 int32
	var d3, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, d4, d5, d6, d7, d8, d9, e, ea, eb, ec int32
	_ = dW
	i = 0
	cc = m.G1
	if cc == 2 {
		goto i
	}
	b = l0
	f = l1
	aj = l2
	ak = l3
	aa = l4
	N = l5
	av = l6
	W = l7
	aZ = i
	bf = i
	al = i
	ab = i
	aw = i
	bg = i
	ac = i
	ad = i
	ae = i
	af = i
	ag = i
j:
	cA = m.G1
	if cA == 2 {
		goto k
	}
	o = i
l:
	cH = m.G1
	if cH == 0 {
		goto m
	}
	ax = bf
	p = bg
n:
	cJ = m.G1
	if cJ == 0 {
		goto o
	}
	X = aZ
	am = ax
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	an = av
	r = aw
r:
	cO = m.G1
	bk = 0
	if base.B2i32(cO == bk)|base.B2i32(o == bk) != 0 {
		goto s
	}
	O = N
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	ah = am
v:
	cT = m.G1
	if ah != 0 {
		goto w
	}
	bl = 1
x:
	if bl != 0 {
		goto y
	}
z:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto A
	}
	ay = base.B2i32(O == 0)
B:
	if ay != 0 {
		goto C
	}
	bn = 1
D:
	if bn != 0 {
		goto E
	}
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	a1 = O
	bp = ay
	bq = ah
	br = r
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
J:
	a2 = a1
	ai = bp
	az = X
	a3 = bq
	aA = br
f:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	aC = aa
	a8 = a2
	s = ai
	g = a3
	h = al
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	bx = aC
	by = a8
	bz = aA
	t = ae
	P = af
N:
	q = bx
	j = by
	bA = W
	bB = az
	a9 = ab
	u = bz
	n = ac
	k = ad
	l = ag
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	aD = bA
Q:
	da = m.G1
	if da == 0 {
		goto R
	}
	bb = aD
	aI = bB
	aJ = a9
S:
	df = m.G1
	if df == 0 {
		goto T
	}
	v = bb
	ap = aI
U:
	dj = m.G1
	if dj|ap != 0 {
		goto V
	}
	Q = 0
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	aK = aJ
Y:
	dp = m.G1
	if aK != 0 {
		goto Z
	}
	bE = 1
aa:
	if bE != 0 {
		goto ab
	}
ac:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto ad
	}
	aq = base.B2i32(Q == 0)
ae:
	if aq != 0 {
		goto af
	}
	bF = 1
ag:
	if bF != 0 {
		goto ah
	}
ai:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
	bc = v
	bG = Q
	bH = aq
ak:
	dx = m.G1
	if dx == 0 {
		goto al
	}
	aL = bc
	aM = bG
	aN = bH
am:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 6) != 0 {
		goto an
	}
ao:
	bI = aL
	bJ = aM
	ar = aN
ap:
	dC = m.G1
	if dC == 0 {
		goto aq
	}
	aQ = bI
	aR = bJ
	aS = ar
	aT = n
	aU = k
	aV = l
ar:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(o == 7) != 0 {
		goto as
	}
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
av:
	Z = aQ
	R = aR
	S = aS
	T = aT
	U = aU
	V = aV
b:
	dQ = m.G1
	if dQ == 0 {
		goto aw
	}
	bU = q
	bV = j
	bW = Z
	bX = u
ax:
	bY = bU
	bZ = bV
	b0 = bW
	b1 = R
	b2 = S
	b3 = bX
	b4 = T
	b5 = U
	b6 = t
	b7 = P
	b8 = V
ay:
	dR = m.G1
	if dR != 0 {
		goto az
	}
	aX = base.B2i32(ak == 0)
aA:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aB
	}
	if aX != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+112))
	aY = b9
	ca = base.B2i32(b9 < dU)
aC:
	if ca != 0 {
		goto aD
	}
	cb = 1
aE:
	if cb != 0 {
		goto aF
	}
aG:
	dZ = m.G1
	if dZ == 0 {
		goto aH
	}
c:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 76
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	co = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ch
	f = cz
	aj = ci
	ak = cj
	aa = ck
	N = cl
	av = cm
	W = cn
	aZ = co
	bf = cp
	al = cq
	ab = cr
	aw = cs
	bg = ct
	ac = cu
	ad = cv
	ae = cw
	af = cx
	ag = cy
	goto j
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = L
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = K
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 76
	m.StepsLeft = c
	return 0
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	o = cG
	goto l
m:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = base.B2i32(N == 0)
	p = cI
	goto n
o:
	if ax != 0 {
		a2 = N
		ai = av
		az = aZ
		a3 = ax
		aA = aw
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	X = bh
	am = base.B2i32(bh == 0)
	goto p
q:
	if am != 0 {
		a1 = N
		bp = av
		bq = am
		br = aw
		goto H
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bi = 1
	bj = cL - bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj + bi
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	an = cN
	r = cM
	goto r
s:
	a0 = 0
	m.StepsLeft = c - 1
	cP = Fn2230(m, r, X, a0, a0)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		w = f
		x = aa
		y = N
		z = an
		A = W
		B = X
		C = am
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = a0
		goto a
	}
	O = cP
	goto t
u:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ah = cS
	goto v
w:
	bl = cT
	goto x
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 1) != 0 {
		goto aJ
	}
aK:
	goto z
aJ:
	m.StepsLeft = c - 1
	Fn2292(m, b, O, an, 16)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cV = m.G1
	if cV == bm {
		w = f
		x = aa
		y = O
		z = an
		A = W
		B = X
		C = ah
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = bm
		goto a
	}
	goto aK
A:
	ay = an
	goto B
C:
	bn = cW
	goto D
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 2) != 0 {
		goto aL
	}
aM:
	goto F
aL:
	m.StepsLeft = c - 1
	Fn1583(m, r, O)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		w = f
		x = aa
		y = O
		z = ay
		A = W
		B = X
		C = ah
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = 2
		goto a
	}
	goto aM
G:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	a2 = O
	ai = bo
	az = X
	a3 = ah
	aA = r
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	goto J
K:
	if aa != 0 {
		goto aN
	}
aO:
	bs = 52
aP:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bs+f))))
	if Y == 1 {
		goto aQ
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y <= a6 {
		goto aR
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + a7
	aB = a7
	ao = a7 + 1
d:
	if ai == 0 {
		goto g
	}
	if W != ao {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if c6 == 0 {
		bv = ai
		goto aS
	}
g:
	bv = 0
aS:
	aC = base.B2i32(Y == 0)
	a8 = aB
	s = bv
	g = ao
	h = Y
	goto L
aN:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	if c3&8 != 0 {
		bs = 50
		goto aP
	}
	goto aO
aQ:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if a4 != 0 {
		a5 = a4 - 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a5)
		c5 = *(*int32)(unsafe.Add(a, uint32(a5&255<<2+b)+132))
		aB = a5
		ao = c5
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bt = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	aB = a4
	ao = bt
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 - Y
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + bu
	aB = a6
	ao = bu
	goto d
M:
	if aC != 0 {
		bY = aC
		bZ = a8
		b0 = W
		b1 = az
		b2 = ab
		b3 = aA
		b4 = ac
		b5 = ad
		b6 = ae
		b7 = af
		b8 = ag
		goto ay
	}
	bw = 1
	bx = g
	by = 0
	bz = 8
	t = h << (uint(bw) % 32)
	P = aj + bw
	goto N
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = c9
	goto Q
R:
	if s == 0 {
		goto aT
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j+aD))))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(dc+j))))
	dd = base.B2i32(aF == 65534)
	if aF == 65534 {
		aH = aE
		ba = dd
		goto h
	}
	aG = aE & 65535
	de = base.B2i32(aG == aF)
	if aG == aF {
		Z = aE
		R = de
		S = aG
		T = n
		U = k
		V = l
		goto b
	}
	aH = aE
	ba = aG
h:
	bb = aH
	aI = base.B2i32(aH&65535 != 65534)
	aJ = ba
	goto S
aT:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(j+aD))))
	aH = db
	ba = a9
	goto h
T:
	if aI != 0 {
		bc = bb
		bG = aI
		bH = aJ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	dg = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(u+dg)))
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	v = di
	ap = dh
	goto U
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(o == 3) != 0 {
		goto aU
	}
	bD = ap
aV:
	Q = bD
	goto W
aU:
	bC = 0
	m.StepsLeft = c - 1
	dl = Fn2230(m, v, ap, bC, bC)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = ap
		C = g
		D = h
		E = aJ
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 3
		goto a
	}
	bD = dl
	goto aV
X:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	aK = do
	goto Y
Z:
	bE = dp
	goto aa
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 4) != 0 {
		goto aW
	}
aX:
	goto ac
aW:
	m.StepsLeft = c - 1
	Fn2210(m, b, Q, q)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = Q
		C = g
		D = h
		E = aK
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 4
		goto a
	}
	goto aX
ad:
	aq = aK
	goto ae
af:
	bF = ds
	goto ag
ah:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(o == 5) != 0 {
		goto aY
	}
aZ:
	goto ai
aY:
	m.StepsLeft = c - 1
	Fn1583(m, v, Q)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = Q
		C = g
		D = h
		E = aq
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 5
		goto a
	}
	goto aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bI = v
	bJ = Q
	ar = aq
	goto ap
al:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = base.I32_extend16_s(bc)
	aM = dy
	aN = dz
	goto am
an:
	m.StepsLeft = c - 1
	Fn2318(m, aM, aN, aj, aL, q)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		w = f
		x = q
		y = j
		z = s
		A = aL
		B = aM
		C = g
		D = h
		E = aN
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 6
		goto a
	}
	goto ao
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = int32(*(*int16)(unsafe.Add(a, uint32(dD+j))))
	dE = base.B2i32(as < 0)
	if as < 0 {
		Z = as
		R = dE
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bK+as*12)+10)))
	if dG&32 != 0 {
		Z = as
		R = bK
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+108))
	dH = base.B2i32(aO <= 0)
	if aO <= 0 {
		Z = aO
		R = dH
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bL = 20
	at = dI + aO*bL
	aP = at - bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	dJ = base.B2i32(bM != 88)
	if bM != 88 {
		Z = at
		R = aP
		S = dJ
		T = n
		U = k
		V = l
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+83)))
	if bN != 0 {
		Z = at
		R = aP
		S = bd
		T = bN
		U = k
		V = l
		goto b
	}
	bO = at - 19
	dK = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	bP = at - 4
	dL = *(*int32)(unsafe.Add(a, uint32(bP)))
	aQ = bP
	aR = aP
	aS = bd
	aT = bO
	aU = dL
	aV = dK
	goto ar
as:
	m.StepsLeft = c - 1
	Fn1781(m, aS, aV, aU)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		w = f
		x = q
		y = j
		z = s
		A = aQ
		B = aR
		C = g
		D = h
		E = aS
		F = u
		G = aT
		H = aU
		I = t
		J = P
		K = aV
		L = 7
		goto a
	}
	goto at
au:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bQ)
	dP = 191
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dP)
	goto av
aw:
	bR = u + 16
	bS = q + 1
	aW = j + 2
	bT = base.B2i32(t != aW)
	if t != aW {
		q = bS
		j = aW
		bA = bT
		bB = R
		a9 = S
		u = bR
		n = T
		k = U
		l = V
		goto O
	}
	bU = bS
	bV = aW
	bW = bT
	bX = bR
	goto ax
az:
	aX = f
	goto aA
aB:
	aY = bZ
	ca = aX
	goto aC
aD:
	cb = dS
	goto aE
aF:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 8) != 0 {
		goto a0
	}
a1:
	dY = m.G1
	if dY == 0 {
		goto c
	}
	goto aG
a0:
	m.StepsLeft = c - 1
	dW = Fn1777(m, p, 98, g, h, ak)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		w = aX
		x = bY
		y = aY
		z = s
		A = b0
		B = b1
		C = g
		D = h
		E = b2
		F = b3
		G = b4
		H = b5
		I = b6
		J = b7
		K = b8
		L = 8
		goto a
	}
	goto a1
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = aY + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+104))
	au = d0 + aY*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(au))) = 98
	goto c
aI:
	if h == 1 {
		goto a2
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h <= d3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
e:
	m.StepsLeft = c
	return g
a2:
	if g == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if 7 < uint32(be) {
		goto e
	}
	d2 = be + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(be<<2+b)+132)) = g
	m.StepsLeft = c
	return g
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ce, cf, cg, ch, ci, h, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, A, c, au, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, cw, cx, cy, cz, cA, cB, cC, W, cD, cE, bq, br, cF, cG, av int32
	var aw, u, cH, cI, bs, bt, ax, cJ, bu, cK, bv, bw, ay, J, K, f int32
	var L, d, B, t, bx, cL, az, N, cM, cN, by, cO, aA, aB, O, cP int32
	var aC, aD, cQ, bz, cR, P, aE, cS, cT, bA, y, C, X, z, cU, cV int32
	var Y, cW, cX, aF, Z, bB, cY, aa, ab, ac, cZ, bC, c0, c1, ad, c2 int32
	var c3, c4, bD, bE, aG, aH, aI, c5, aJ, Q, ae, c6, c7, c8, c9, da int32
	var db, dc, bF, bG, bH, bI, dd, de, df, dg, dh, af, aK, e, di, dj int32
	var dk, dl, ag, ah, D, dm, aL, dn, do, aM, dp, dq, bJ, ai, bK, dr int32
	var ds, bL, aj, ak, dt, du, dv, dw, bM, v, E, bN, bO, bP, dx, bQ int32
	var bR, R, S, F, dy, aN, bS, dz, al, aO, aP, bT, dA, dB, am, aQ int32
	var aR, bU, dC, dD, an, aS, aT, aU, aV, bV, dE, G, H, ao, aW, dF int32
	var aX, aY, dG, ap, aq, T, U, dH, dI, dJ, bW, dK, aZ, dL, bX, dM int32
	var a0, ar, as, at, dN, i, j, k, g, l, n, dO, bY, a1, dP, bZ int32
	var dQ, b0, b1, dR, b2, dS, dT, a2, a3, a4, a5, a6, a7, a8, dU, dV int32
	var dW, dX, dY, dZ, o, d0, d1, d2 int32
	var a9, d3, d4, d5, b3, b4, b5, d6, d7, ba, bb, b6, b7, bc, b8, b9 int64
	var ca, cb, x, bd, I, V, d8, d9, cc, cd, p, q, r, s, be, bf int64
	w = 0
	a9 = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	A = l0
	c = l1
	au = l2
	bg = w
	bh = w
	bi = w
	bj = w
	bk = w
	bl = w
	bm = w
	bn = w
	bo = w
	bp = w
	b3 = a9
	b4 = a9
	b5 = a9
l:
	cw = m.G1
	if cw == 2 {
		goto m
	}
	W = w
n:
	cD = m.G1
	if cD == 0 {
		goto o
	}
	av = bg
	aw = bj
	u = bk
	ba = b3
	bb = b4
p:
	cH = m.G1
	if cH == 0 {
		goto q
	}
	bt = av
	ax = bm
r:
	cJ = m.G1
	if cJ == 0 {
		goto s
	}
	bv = aw
	bw = ax
	b7 = ba
	bc = bb
t:
	ay = bt
	J = bh
	K = bi
	f = bv
	L = bl
	d = bw
	B = bn
	t = bo
	bx = bp
	b8 = b7
	b9 = b5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto v
	}
	az = ay
	N = bx
	x = b8
	bd = b9
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	y = az
	C = J
	X = K
	z = L
	V = bd
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	Y = X
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aa = C
	ab = Y
	ac = B
C:
	cZ = m.G1
	bC = 0
	if base.B2i32(cZ == bC)|base.B2i32(W == bC) != 0 {
		goto D
	}
	ad = aa
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	bE = ad
G:
	aG = bE
	aH = ab
	aI = ac
e:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	cc = x
	cd = V
I:
	aJ = aG
	Q = aH
	ae = aI
	p = cc
	q = cd
f:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	af = y
	aK = aJ
	e = ae
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	ag = af
	ah = aK
	D = Q
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(W == 1) != 0 {
		goto N
	}
	aM = ag
O:
	dp = m.G1
	if dp == 0 {
		goto P
	}
	bL = aM
	aj = ah
	ak = D
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	bM = bL
	v = z
S:
	E = bM
	bN = aj
	bO = ak
	bP = t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto U
	}
	R = bN
	S = bO
	F = bP
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	ap = E
	aq = R
	T = S
	U = F
X:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(W == 2) != 0 {
		goto Y
	}
	bW = ap
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	a0 = bW
	ar = aq
	as = T
	at = U
g:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	i = ar
	j = as
	k = v
	g = d
	l = e
	n = at
	r = p
	s = q
a:
	dO = m.G1
	if dO == 0 {
		goto ac
	}
	bZ = f
ad:
	dQ = m.G1
	if dQ != 0 {
		goto ae
	}
	b0 = g & 65535
af:
	b1 = b0
ag:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
b:
	dT = m.G1
	if dT == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 76
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	co = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+32))
	d3 = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+52))
	d4 = *(*int64)(unsafe.Add(a, uint32(h)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+64))
	d5 = *(*int64)(unsafe.Add(a, uint32(h)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = cj
	c = cv
	au = ck
	bg = cl
	bh = cm
	bi = cn
	bj = co
	bk = cp
	bl = cq
	bm = cr
	bn = cs
	bo = ct
	bp = cu
	b3 = d3
	b4 = d4
	b5 = d5
	goto l
c:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a8
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = a7
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+68)) = bf
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 76
	m.StepsLeft = b
	return
m:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	W = cC
	goto n
o:
	cE = m.G0
	bq = cE - 32
	m.G0 = bq
	d6 = *(*int64)(unsafe.Add(a, uint32(c)))
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	cF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	av = base.B2i32(1 < cG)
	aw = br
	u = bq
	ba = d6
	bb = d7
	goto p
q:
	if av == 0 {
		goto ak
	}
al:
	bs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bt = bs
	ax = base.B2i32(0 < bs)
	goto r
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if cI == 0 {
		goto b
	}
	goto al
s:
	bu = 0
	if ax == bu {
		b1 = bu
		goto ag
	}
	b6 = ba | bb
	cK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bv = cK
	bw = 0
	b7 = b6
	bc = b6 ^ -1
	goto t
v:
	ca = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cb = bc & ca
	az = base.B2i32(cb != 0)
	N = ay
	x = ca
	bd = cb
	goto w
x:
	if az != 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
		s = bd
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I&x == 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
		s = I
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if cN&2 != 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
		s = I
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if by != 0 {
		goto am
	}
an:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)+320))
	if cS != 0 {
		goto ao
	}
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+396))
	y = P
	C = aE
	X = base.B2i32(bA == 0)
	z = bA
	V = I
	goto y
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aA = cO - 4
	aB = by << 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aB+aA)))
	if O == 0 {
		goto h
	}
	cP = base.B2i32(O == f)
	if O == f {
		i = O
		j = cP
		k = aA
		g = d
		l = B
		n = t
		r = x
		s = I
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aC < 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cQ = base.B2i32(f == aD+aC*48)
	if f == aD+aC*48 {
		i = cQ
		j = aD
		k = aA
		g = d
		l = B
		n = t
		r = x
		s = I
		goto a
	}
h:
	bz = aB - 4
	if bz != 0 {
		aB = bz
		goto aq
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 9
	cT = *(*int32)(unsafe.Add(a, uint32(P)+40))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = cT + 1
	goto ap
z:
	if X != 0 {
		aJ = C
		Q = X
		ae = B
		p = x
		q = V
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = base.B2i32(cV == 9)
	goto A
B:
	if Y != 0 {
		aG = C
		aH = Y
		aI = B
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)+104))
	aF = cX + 1
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = aF
	Z = *(*int32)(unsafe.Add(a, uint32(C)+404))
	bB = base.B2i32(uint32(aF) < uint32(Z))
	if uint32(aF) < uint32(Z) {
		aJ = C
		Q = bB
		ae = Z
		p = x
		q = V
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)+400))
	aa = cY
	ab = bB
	ac = Z
	goto C
D:
	m.StepsLeft = b - 1
	c0 = m.T0[z].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a2 = y
		a3 = aa
		a4 = ab
		a5 = z
		a6 = ac
		a7 = t
		be = x
		bf = V
		a8 = 0
		goto c
	}
	ad = c0
	goto E
F:
	c3 = base.B2i32(ad == 0)
	if ad == 0 {
		aG = c3
		aH = ab
		aI = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 9
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bD = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = bD
	bE = bD
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = 0
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cc = d9
	cd = d8
	goto I
J:
	if p != q {
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if c7&63 == 0 {
		goto ar
	}
as:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dc | 8388608
i:
	bF = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	bG = 0
	bH = base.B2i32(bG < bF)
	if bH == bG {
		goto at
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	df = de - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	af = base.B2i32(dh&130 == 0)
	aK = bH
	e = dg
	goto K
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c9+da*48)+20)))
	if db&72 != 0 {
		goto i
	}
	goto as
at:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dd = bI + bF
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dd)
	i = bI
	j = Q
	k = z
	g = d
	l = ae
	n = t
	r = p
	s = q
	goto a
L:
	if af != 0 {
		bL = af
		aj = aK
		ak = Q
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	ag = dj
	ah = dl
	D = u + 4
	goto M
N:
	aL = 1
	m.StepsLeft = b - 1
	dn = Fn2309(m, ag, D, ah, aL)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == aL {
		a2 = ag
		a3 = ah
		a4 = D
		a5 = z
		a6 = e
		a7 = t
		be = p
		bf = q
		a8 = aL
		goto c
	}
	aM = dn
	goto O
P:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dq+1) < 3 {
		goto au
	}
	bJ = 20
av:
	if aM != 0 {
		goto aw
	}
	ai = 20
ax:
	bK = base.B2i32(uint32(ai) <= uint32(d&65535))
	if uint32(ai) <= uint32(d&65535) {
		i = bK
		j = D
		k = z
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	ds = dr | 8192
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(ds)
	i = bK
	j = D
	k = z
	g = ai
	l = e
	n = t
	r = p
	s = q
	goto a
au:
	bJ = 10
	goto av
aw:
	ai = bJ
	goto ax
R:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if du&1 == 0 {
		i = aj
		j = ak
		k = z
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dv != 172 {
		i = aj
		j = ak
		k = z
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = 0
	v = dw
	goto S
U:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+v))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))))
	R = bQ
	S = bR
	F = base.B2i32(bQ != bR)
	goto V
W:
	if F == 0 {
		goto ay
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[60]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[60]))))
	dz = base.B2i32(aN == bS)
	if aN == bS {
		a0 = E
		ar = dz
		as = aN
		at = F
		goto g
	}
	al = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(al+v))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[71]))))
	bT = base.B2i32(aO == aP)
	if bT == 0 {
		goto aA
	}
	if aO != 0 {
		goto j
	}
	G = aP
	H = bT
	ao = 17943752
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if aW == 0 {
		i = aW
		j = G
		k = v
		g = d
		l = e
		n = H
		r = p
		s = q
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(base.B2i32(aW == 65))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1092
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1173
	dG = base.B2i32(aX == aY)
	if aX == aY {
		i = dG
		j = G
		k = v
		g = d
		l = e
		n = H
		r = p
		s = q
		goto a
	}
	ap = aX
	aq = u + 4
	T = G
	U = H
	goto X
ay:
	if R != 0 {
		a0 = E
		ar = R
		as = S
		at = F
		goto g
	}
	G = S
	H = F
	ao = 17943744
	goto d
aB:
	am = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[72]))))
	bU = base.B2i32(aQ == aR)
	if bU == 0 {
		goto aD
	}
	if aQ == 0 {
		goto aE
	}
aF:
	am = am + 1
	goto aC
j:
	al = al + 1
	goto az
aA:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[60]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[60]))))
	if dA == dB {
		goto j
	}
	goto aB
aE:
	G = aR
	H = bU
	ao = 17943760
	goto d
aD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[60]))))
	if dC == dD {
		goto aF
	}
	an = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(an+v))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[73]))))
	aU = base.B2i32(aS == aT)
	if aU == 0 {
		goto aH
	}
	if aS == 0 {
		G = aT
		H = aU
		ao = 17943768
		goto d
	}
aI:
	an = an + 1
	goto aG
aH:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[60]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[60]))))
	dE = base.B2i32(aV != bV)
	if aV != bV {
		i = dE
		j = aV
		k = v
		g = d
		l = e
		n = aU
		r = p
		s = q
		goto a
	}
	goto aI
Y:
	m.StepsLeft = b - 1
	dI = Fn1763(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a2 = ap
		a3 = aq
		a4 = T
		a5 = v
		a6 = e
		a7 = U
		be = p
		bf = q
		a8 = 2
		goto c
	}
	bW = dI
	goto Z
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dL = base.B2i32(aZ <= 0)
	if aZ <= 0 {
		i = dL
		j = T
		k = v
		g = d
		l = e
		n = U
		r = p
		s = q
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dM = bX - aZ<<1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dM)
	i = bX
	j = T
	k = v
	g = d
	l = e
	n = U
	r = p
	s = q
	goto a
ab:
	E = a0 + 1
	bN = ar
	bO = as
	bP = at
	goto T
ac:
	bY = f + 48
	a1 = 1
	dP = base.B2i32(a1 < N)
	if a1 < N {
		ay = N - a1
		J = i
		K = j
		f = bY
		L = k
		d = g
		B = l
		t = n
		bx = dP
		b8 = r
		b9 = s
		goto u
	}
	bZ = bY
	goto ad
ae:
	b0 = bZ
	goto af
ah:
	b2 = au - b1
	dS = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if dS <= b2 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(b2)
	goto b
ai:
	m.G0 = u + 32
	goto aj
}
func Fn2570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var a7, cu, cv, ar, as, cw, a8, a9, N, at, cx, ba, O, cy, bb, C int64
	var au, cz, j, bc, av, bd, be, bf, D, aw, bg, P, bh, o, cA, bi int64
	var cB, E, Q, R, u, ax, bj, cC, bk, cD, h, bl, cE, cF, cG, bm int64
	var cH, i, S, bn, bo, cI, T, U int64
	var ay, cJ, cK, cL, cM, cN, k, cO, cP, cQ, cR, cS, v, bp, l, bq int32
	var br, cT, cU, cV, cW, cX, cY, cZ, F, c0, c1, bs, bt, c2, e, V int32
	var W, c3, bu, c4, bv, az, c5, c6, c7, c8, c9, X, da, db, dc, dd int32
	var Y, p, bw, bx, de, df, dg, dh, di, dj, dk, aA, dl, dm, Z, g int32
	var dn, do, aa, dp, by, dq, bz, dr, ds, dt, du, dv, bA, aB, dw, dx int32
	var G, dy, bB, dz, dA, bC, dB, bD, dC, dD, bE, dE, bF, bG, aC, dF int32
	var dG, dH, dI, bH, bI, bJ, dJ, dK, dL, dM, dN, dO, ab, dP, dQ, dR int32
	var ac, dS, aD, dT, bK, dU, dV, bL, b, dW, bM, H, w, dX, bN, dY int32
	var bO, dZ, d0, d1, aE, d2, d3, ad, d4, ae, d5, d6, bP, bQ, x, y int32
	var af, d7, bR, ag, aF, aG, aH, d8, d9, ah, ai, ea, bS, bT, bU, I int32
	var bV, bW, eb, q, aI, ec, ed, bX, J, ee, ef, eg, eh, aj, bY, bZ int32
	var ei, r, aJ, ej, ek, b0, K, el, em, en, eo, ep, c, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, eq, ca, cb, cc, z, ak, aK, er, es, et int32
	var eu, cd, ce, cf, aL, ev, s, aM, ew, ex, cg, L, ey, ez, eA, eB int32
	var eC, eD, eE, d, ch, ci, cj, ck, cl, cm, cn, co, cp, eF, al, am int32
	var an, ao, ap, eG, eH, eI, eJ, eK, eL, n, eM, eN, eO int32
	var eP, A, aN, aO, eQ, eR, cq, t, aP, eS, eT, eU, eV, eW, cr, aQ float64
	var aR, aS, aT, aU, eX, eY, eZ, e0, e1, aV, aW, e2, e3, e4, e5, e6 float64
	var aX, aY, e7, e8, e9, fa, fb, fc, fd, cs, B, aZ, fe, ff, fg, fh float64
	var fi, a0, ct, a1, a2, fj, fk, fl, fm, fn, a3, a4, fo, fp, fq, fr float64
	var fs, a5, a6, ft, fu, fv, fw, fx, aq float64
	_, _, _ = eh, eo, eB
	a7 = 0
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto n
	}
	v = l0
	bp = l1
	l = l2
	ar = a7
	as = a7
	bq = ay
	br = ay
	A = float64(0)
o:
	cT = m.G1
	if cT == 2 {
		goto p
	}
	F = ay
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	e = bp
	V = bq
	W = br
s:
	c3 = m.G1
	if W != 0 {
		goto t
	}
	bu = 1
u:
	if bu != 0 {
		goto v
	}
	bK = v
w:
	dU = m.G1
	if dU == 0 {
		goto x
	}
	bL = bK
y:
	b = bL
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	N = ar
	at = as
	H = V
	w = W
B:
	dX = m.G1
	if w != 0 {
		goto C
	}
	bN = 1
D:
	if bN != 0 {
		goto E
	}
	O = N
F:
	d1 = m.G1
	if d1 != 0 {
		goto G
	}
	aE = base.B2i32(b == 0)
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	C = O
	au = at
	ad = aE
J:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	j = au
	ae = ad
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	x = l
	D = C
	aw = j
	y = ae
	af = w
	aO = A
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	aG = y
	aH = af
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(F == 2) != 0 {
		goto Q
	}
	cq = aO
R:
	P = D
	ah = aG
	ai = aH
	t = cq
g:
	ea = m.G1
	if ea == 0 {
		goto S
	}
	I = x
	bh = P
	o = aw
	bV = ah
	bW = ai
	cr = t
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	aj = I
	ax = bh
	bj = o
	bY = bV
	bZ = bW
	aR = cr
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	z = aj
	ak = bY
	aK = bZ
X:
	er = m.G1
	if er == 0 {
		goto Y
	}
Z:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(F == 3) != 0 {
		goto aa
	}
	cs = aR
ab:
	B = cs
h:
	eu = m.G1
	if eu == 0 {
		goto ac
	}
	aL = z
i:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
a:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
af:
	m.StepsLeft = f
	return
n:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(k)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eP = *(*float64)(unsafe.Add(a, uint32(k)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(k)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = cO
	bp = cS
	l = cP
	ar = cu
	as = cv
	bq = cQ
	br = cR
	A = eP
	goto o
e:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ap
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = an
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ao
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 44
	m.StepsLeft = f
	return
p:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	F = cZ
	goto q
r:
	c1 = m.G0
	bs = c1 - 32
	m.G0 = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(bt)+16)))
	e = bs
	V = bt
	W = base.B2i32(c2 < 0)
	goto s
t:
	bu = c3
	goto u
v:
	c4 = m.G1
	bv = 0
	if base.B2i32(c4 == bv)|base.B2i32(F == bv) != 0 {
		goto ag
	}
	aD = v
ah:
	dT = m.G1
	if dT == 0 {
		b = aD
		goto z
	}
	bK = aD
	goto w
ag:
	az = 0
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	Y = v
	p = 40
	bw = az
	bx = az
aj:
	de = m.G1
	if de == 2 {
		goto ak
	}
	aA = az
al:
	dl = m.G1
	if dl == 0 {
		goto am
	}
	Z = bw
	g = bx
an:
	dn = m.G1
	if dn == 0 {
		goto ao
	}
	aa = Y
ap:
	dp = m.G1
	if aa != 0 {
		goto aq
	}
	by = 1
ar:
	if by != 0 {
		goto as
	}
at:
	dt = m.G1
	if dt == 0 {
		goto au
	}
j:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	aB = aa
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	G = Z
ay:
	dy = m.G1
	if G != 0 {
		goto az
	}
	bB = 1
aA:
	if bB != 0 {
		goto aB
	}
	bE = G
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	bG = bE
aE:
	aC = bG
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		al = v
		am = l
		T = ar
		U = as
		an = V
		ao = W
		aq = A
		ap = 0
		goto e
	}
	aD = ac
	goto ah
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = da
	p = db
	bw = dd
	bx = dc
	goto aj
k:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bJ
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	ac = 0
	goto f
ak:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aA = dk
	goto al
am:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(0 < p)
	g = dm
	goto an
ao:
	if Z != 0 {
		aB = Y
		goto aw
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	aa = base.B2i32(do&144 == 0)
	goto ap
aq:
	by = dp
	goto ar
as:
	dq = m.G1
	bz = 0
	if base.B2i32(dq == bz)|base.B2i32(aA == bz) != 0 {
		goto aH
	}
aI:
	ds = m.G1
	if ds == 0 {
		goto j
	}
	goto at
aH:
	m.StepsLeft = f - 1
	Fn1649(m, g)
	a = m.M
	f = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bH = aa
		bI = Z
		bJ = 0
		goto k
	}
	goto aI
au:
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(du)
	goto j
av:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	ac = bA
	goto f
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	G = base.B2i32(p <= dx)
	goto ay
az:
	bB = dy
	goto aA
aB:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aA == 1) != 0 {
		goto aJ
	}
	bD = G
aK:
	dC = m.G1
	if dC == 0 {
		goto aL
	}
	bE = bD
	goto aC
aJ:
	m.StepsLeft = f - 1
	dA = Fn1645(m, g, p, 0)
	a = m.M
	f = m.StepsLeft
	bC = 1
	dB = m.G1
	if dB == bC {
		bH = aB
		bI = G
		bJ = bC
		goto k
	}
	bD = dA
	goto aK
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = dD
	goto aF
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	bG = bF
	goto aE
aG:
	dG = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if aC == 0 {
		goto aM
	}
	if p != 0 {
		goto aN
	}
aO:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = dI
	goto f
aM:
	ac = 0
	goto f
aN:
	base.MemoryFill(m, aC, int32(0), p)
	goto aO
x:
	dV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bL = dV
	goto y
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = int64(*(*uint16)(unsafe.Add(a, uint32(bM)+16)))
	a8 = int64(1) << (uint(cw) % 64)
	a9 = a8 & 1125899907104772
	N = a8
	at = a9
	H = bM
	w = base.B2i32(a9 == 0)
	goto B
C:
	bN = dX
	goto D
E:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(F == 1) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 != 0 {
		goto aR
	}
	cx = int64(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	ba = int64(1) << (uint(cx) % 64)
aS:
	O = ba
	goto F
aP:
	m.StepsLeft = f - 1
	Fn1755(m, H, 0)
	a = m.M
	f = m.StepsLeft
	bO = 1
	dZ = m.G1
	if dZ == bO {
		al = b
		am = l
		T = N
		U = at
		an = H
		ao = w
		aq = A
		ap = bO
		goto e
	}
	goto aQ
aR:
	ba = N
	goto aS
G:
	aE = H
	goto H
I:
	if aE != 0 {
		goto a
	}
	if O&6148914691236517205 == 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = cy + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	C = O & 1347440720
	au = bb
	ad = d3
	goto J
K:
	if ad != 0 {
		aj = l
		ax = C
		bj = au
		bY = ad
		bZ = w
		aR = A
		goto V
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = cz
	ae = base.B2i32(C != 0)
	goto L
M:
	if ae != 0 {
		I = l
		bh = C
		o = j
		bV = ae
		bW = w
		cr = A
		goto T
	}
	bc = j - 4503599627370496
	if uint64(bc) <= 18437736874454810624 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(j)
	be = bc
	bf = j
	aN = float64(0)
aU:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d6)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	x = bP
	D = be
	aw = bf
	y = bQ
	af = base.B2i32(bQ&8 == 0)
	aO = aN
	goto N
aT:
	av = base.I64_rem_s(j, int64(16384))
	bd = j - av
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(bd)
	be = av
	bf = bd
	aN = base.F64_convert_i64_s(av)
	goto aU
O:
	if af == 0 {
		goto aV
	}
	bR = 0
	ag = base.B2i32(y&36 == bR)
	if ag == bR {
		goto aW
	}
	aF = y & 18
	if aF == 0 {
		P = D
		ah = aF
		ai = ag
		t = float64(0)
		goto g
	}
	aG = aF
	aH = ag
	goto P
aV:
	eQ = *(*float64)(unsafe.Add(a, uint32(x)))
	P = D
	ah = y
	ai = af
	t = eQ
	goto g
aW:
	bg = *(*int64)(unsafe.Add(a, uint32(x)))
	P = bg
	ah = y
	ai = ag
	t = base.F64_convert_i64_s(bg)
	goto g
Q:
	m.StepsLeft = f - 1
	eR = Fn1595(m, x)
	a = m.M
	f = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		al = b
		am = x
		T = D
		U = aw
		an = aG
		ao = aH
		aq = aO
		ap = 2
		goto e
	}
	cq = eR
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = t
	aP = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aP, t)
	bS = base.F64_gt(base.F64_abs(aP), base.F64_abs(t))
	if bS != 0 {
		goto aX
	}
	bT = e + 24
aY:
	eS = *(*float64)(unsafe.Add(a, uint32(bT)))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bS != 0 {
		goto aZ
	}
	bU = e + 16
a0:
	eU = *(*float64)(unsafe.Add(a, uint32(bU)))
	eV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eT, base.F64_add(eU, base.F64_sub(eS, eV)))
	eW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eW
	goto a
aX:
	bT = e + 16
	goto aY
aZ:
	bU = e + 24
	goto a0
U:
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aI&36 != 0 {
		goto a1
	}
	if aI&8 != 0 {
		goto a2
	}
	bi = 0
	if aI&18 == 0 {
		u = bi
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ec == 0 {
		u = bi
		goto b
	}
	ed = m.G0
	bX = 16
	J = ed - bX
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	m.StepsLeft = f - 1
	eh = Fn1757(m, ee, J+8, ef, eg)
	a = m.M
	f = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + bX
	E = cB
l:
	if E < 0 {
		R = E
		goto m
	}
	Q = E
a3:
	if o <= 0 {
		u = Q
		goto b
	}
	if uint64(Q) <= uint64(o^9223372036854775807) {
		u = Q
		goto b
	}
	aL = I
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u + o
	goto a
m:
	if 0 <= o {
		u = R
		goto b
	}
	if R+1 < -9223372036854775807-o {
		aL = I
		goto i
	}
	u = R
	goto b
a1:
	cA = *(*int64)(unsafe.Add(a, uint32(q)))
	E = cA
	goto l
a2:
	aQ = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(aQ, float64(-9.223372036854775e+18)) != 0 {
		R = int64(-9223372036854775807 - 1)
		goto m
	}
	if base.F64_gt(aQ, float64(9.223372036854775e+18)) != 0 {
		Q = 9223372036854775807
		goto a3
	}
	E = base.I64_trunc_sat_f64_s(aQ)
	goto l
W:
	if ax == 0 {
		ca = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ca)
		cb = *(*int32)(unsafe.Add(a, uint32(aj)))
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
		z = cb
		ak = cc
		aK = base.B2i32(cc&8 == ca)
		goto X
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aJ&36 != 0 {
		goto a4
	}
	if aJ&8 != 0 {
		goto a5
	}
	bk = 0
	if aJ&18 == 0 {
		h = bk
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ej == 0 {
		h = bk
		goto c
	}
	ek = m.G0
	b0 = 16
	K = ek - b0
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(r)+8))
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	m.StepsLeft = f - 1
	eo = Fn1757(m, el, K+8, em, en)
	a = m.M
	f = m.StepsLeft
	cD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	m.G0 = K + b0
	h = cD
c:
	ep = m.G0
	c = ep - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto a6
	}
	aX = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aX
	aY = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aY, aX)
	b7 = base.F64_gt(base.F64_abs(aY), base.F64_abs(aX))
	if b7 != 0 {
		goto a7
	}
	b8 = c + 24
a8:
	e7 = *(*float64)(unsafe.Add(a, uint32(b8)))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b7 != 0 {
		goto a9
	}
	b9 = c + 16
ba:
	e9 = *(*float64)(unsafe.Add(a, uint32(b9)))
	fa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e8, base.F64_add(e9, base.F64_sub(e7, fa)))
	fb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fb
bb:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if eq == 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE + h
	goto a
a4:
	cC = *(*int64)(unsafe.Add(a, uint32(r)))
	h = cC
	goto c
a5:
	aS = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(aS, float64(-9.223372036854775e+18)) != 0 {
		goto bc
	}
	if base.F64_gt(aS, float64(9.223372036854775e+18)) != 0 {
		goto bd
	}
	h = base.I64_trunc_sat_f64_s(aS)
	goto c
bc:
	h = int64(-9223372036854775807 - 1)
	goto c
bd:
	h = 9223372036854775807
	goto c
a6:
	bl = base.I64_rem_s(h, int64(16384))
	aT = base.F64_convert_i64_s(h - bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aU
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aU, aT)
	b1 = base.F64_gt(base.F64_abs(aU), base.F64_abs(aT))
	if b1 != 0 {
		goto be
	}
	b2 = c + 24
bf:
	eX = *(*float64)(unsafe.Add(a, uint32(b2)))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b1 != 0 {
		goto bg
	}
	b3 = c + 16
bh:
	eZ = *(*float64)(unsafe.Add(a, uint32(b3)))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eY, base.F64_add(eZ, base.F64_sub(eX, e0)))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e1
	aV = base.F64_convert_i64_s(bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aV
	aW = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aW, aV)
	b4 = base.F64_gt(base.F64_abs(aW), base.F64_abs(aV))
	if b4 != 0 {
		goto bi
	}
	b5 = c + 24
bj:
	e2 = *(*float64)(unsafe.Add(a, uint32(b5)))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b4 != 0 {
		goto bk
	}
	b6 = c + 16
bl:
	e4 = *(*float64)(unsafe.Add(a, uint32(b6)))
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e3, base.F64_add(e4, base.F64_sub(e2, e5)))
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e6
	goto bb
be:
	b2 = c + 16
	goto bf
bg:
	b3 = c + 24
	goto bh
bi:
	b5 = c + 16
	goto bj
bk:
	b6 = c + 24
	goto bl
a7:
	b8 = c + 16
	goto a8
a9:
	b9 = c + 24
	goto ba
Y:
	if aK == 0 {
		goto bm
	}
	if ak&36 != 0 {
		goto bn
	}
	if ak&18 == 0 {
		B = float64(0)
		goto h
	}
	goto Z
bm:
	fc = *(*float64)(unsafe.Add(a, uint32(z)))
	B = fc
	goto h
bn:
	cF = *(*int64)(unsafe.Add(a, uint32(z)))
	B = base.F64_convert_i64_s(cF)
	goto h
aa:
	m.StepsLeft = f - 1
	fd = Fn1595(m, z)
	a = m.M
	f = m.StepsLeft
	et = m.G1
	if et == 1 {
		al = b
		am = z
		T = ax
		U = bj
		an = ak
		ao = aK
		aq = aR
		ap = 3
		goto e
	}
	cs = fd
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = B
	aZ = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aZ, B)
	cd = base.F64_gt(base.F64_abs(aZ), base.F64_abs(B))
	if cd != 0 {
		goto bo
	}
	ce = e + 24
bp:
	fe = *(*float64)(unsafe.Add(a, uint32(ce)))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cd != 0 {
		goto bq
	}
	cf = e + 16
br:
	fg = *(*float64)(unsafe.Add(a, uint32(cf)))
	fh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ff, base.F64_add(fg, base.F64_sub(fe, fh)))
	fi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fi
	goto a
bo:
	ce = e + 16
	goto bp
bq:
	cf = e + 24
	goto br
ad:
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if aM&36 != 0 {
		goto bs
	}
	if aM&8 != 0 {
		goto bt
	}
	bm = 0
	if aM&18 == 0 {
		i = bm
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ew == 0 {
		i = bm
		goto d
	}
	ex = m.G0
	cg = 16
	L = ex - cg
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	m.StepsLeft = f - 1
	eB = Fn1757(m, ey, L+8, ez, eA)
	a = m.M
	f = m.StepsLeft
	cH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + cg
	i = cH
d:
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(eC)
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(S-4503599627370496) <= 18437736874454810624 {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S)
	ct = float64(0)
bv:
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(eD)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ct
	eE = m.G0
	d = eE - 32
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto bw
	}
	a5 = base.F64_convert_i64_s(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a5
	a6 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a6
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a6, a5)
	cn = base.F64_gt(base.F64_abs(a6), base.F64_abs(a5))
	if cn != 0 {
		goto bx
	}
	co = d + 24
by:
	ft = *(*float64)(unsafe.Add(a, uint32(co)))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cn != 0 {
		goto bz
	}
	cp = d + 16
bA:
	fv = *(*float64)(unsafe.Add(a, uint32(cp)))
	fw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fu, base.F64_add(fv, base.F64_sub(ft, fw)))
	fx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fx
bB:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI + i
	goto a
bs:
	cG = *(*int64)(unsafe.Add(a, uint32(s)))
	i = cG
	goto d
bt:
	a0 = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(a0, float64(-9.223372036854775e+18)) != 0 {
		goto bC
	}
	if base.F64_gt(a0, float64(9.223372036854775e+18)) != 0 {
		goto bD
	}
	i = base.I64_trunc_sat_f64_s(a0)
	goto d
bC:
	i = int64(-9223372036854775807 - 1)
	goto d
bD:
	i = 9223372036854775807
	goto d
bu:
	bn = base.I64_rem_s(S, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S - bn)
	ct = base.F64_convert_i64_s(bn)
	goto bv
bw:
	bo = base.I64_rem_s(i, int64(16384))
	a1 = base.F64_convert_i64_s(i - bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a2, a1)
	ch = base.F64_gt(base.F64_abs(a2), base.F64_abs(a1))
	if ch != 0 {
		goto bE
	}
	ci = d + 24
bF:
	fj = *(*float64)(unsafe.Add(a, uint32(ci)))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ch != 0 {
		goto bG
	}
	cj = d + 16
bH:
	fl = *(*float64)(unsafe.Add(a, uint32(cj)))
	fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fk, base.F64_add(fl, base.F64_sub(fj, fm)))
	fn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fn
	a3 = base.F64_convert_i64_s(bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a4
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a4, a3)
	ck = base.F64_gt(base.F64_abs(a4), base.F64_abs(a3))
	if ck != 0 {
		goto bI
	}
	cl = d + 24
bJ:
	fo = *(*float64)(unsafe.Add(a, uint32(cl)))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ck != 0 {
		goto bK
	}
	cm = d + 16
bL:
	fq = *(*float64)(unsafe.Add(a, uint32(cm)))
	fr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fp, base.F64_add(fq, base.F64_sub(fo, fr)))
	fs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fs
	goto bB
bE:
	ci = d + 16
	goto bF
bG:
	cj = d + 24
	goto bH
bI:
	cl = d + 16
	goto bJ
bK:
	cm = d + 24
	goto bL
bx:
	co = d + 16
	goto by
bz:
	cp = d + 24
	goto bA
ae:
	m.G0 = e + 32
	goto af
}
func Fn2753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dH, dI, dJ, dK, dL, A, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, e, G, bW, bX, bY, U, V, bZ, W, X, Y, dX, dY, dZ int32
	var d0, d1, d2, d3, h, d4, d5, b0, d6, a0, d, d7, d8, d9, ea, O int32
	var Z, c, eb, b1, ec, b2, ed, ee, ao, ef, b3, a1, eg, eh, b4, ei int32
	var B, ej, ek, b5, aa, b6, el, a2, em, b7, a3, ap, en, b8, b9, a4 int32
	var ca, cb, eo, cc, ab, aq, cd, ep, u, P, eq, er, es, ac, ad, a5 int32
	var ar, et, a6, a7, eu, ev, ce, cf, Q, a8, as, cg, ew, ch, ci, ex int32
	var ey, ez, cj, at, ck, cl, a9, ba, cm, eA, bb, cn, bc, J, eB, eC int32
	var eD, eE, eF, eG, eH, eI, co, bd, cp, v, R, cq, cr, cs, eJ, eK int32
	var ae, af, be, au, eL, bf, bg, eM, eN, ct, cu, S, bh, av, cv, eO int32
	var cw, cx, eP, eQ, eR, cy, aw, cz, cA, bi, bj, cB, eS, bk, cC, bl int32
	var K, eT, eU, eV, eW, eX, eY, eZ, e0, cD, ax, bm, bn, w, cE, cF int32
	var cG, cH, cI, e1, ag, ah, bo, ay, e2, bp, bq, e3, e4, cJ, cK, T int32
	var br, az, cL, e5, cM, cN, e6, e7, e8, cO, aA, cP, cQ, bs, bt, cR int32
	var e9, bu, cS, bv, L, fa, fb, fc, fd, fe, ff, fg, fh, cT, bw, bx int32
	var by, cU, cV, cW, cX, cY, bz, bA, cZ, bB, bC, fi, fj, aB, fk, c0 int32
	var z, c1, ai, c2, aj, ak, x, fl, c3, c4, aC, f, fm, fn, fo, fp int32
	var fq, fr, fs, aD, ft, c5, c6, C, c7, E, c8, fu, fv, c9, da, g int32
	var bD, fw, fx, fy, db, bE, fz, fA, fB, dc, bF, fC, fD, fE, aE, fF int32
	var dd, bG, fG, fH, fI, de, bH, fJ, fK, fL, df, bI, fM, fN, fO, dg int32
	var aF, fP, fQ, fR, fS, fT, bJ, fU, dh, aG, di, dj, dk, dl, dm, dn int32
	var bK, bL, bM, fV, aH, do, dp, dq, dr, fW, fX, fY, ds, dt, al, N int32
	var aI, aJ, aK, aL, aM, fZ, f0, f1, f2, aN, f3, f4, aO, f5, f6, f7 int32
	var bN, f8, f9, ga, gb, gc, du, dv, dw, dx, gd, ge, bO, gf, gg, gh int32
	var i, j, k, l, n, o, p, q, r, s, gi, gj, gk, gl, gm, gn int32
	var D, gp, gq, gr int32
	var gs, am, aP, dy, dz, H, bP, dA, I, bQ, dB, y, bR, dC, dD, bS int64
	var dE, gt, aQ, gu, an, dF, gv, aR, gw, aS, gx, aT, dG, bT, gy, aU int64
	var gz, aV, gA, aW, gB, aX, gC, aY, bU, bV, aZ, t int64
	_, _ = f9, gb
	F = 0
	dH = m.G1
	if dH == 2 {
		goto g
	}
	e = l0
	G = l1
	bW = F
	bX = F
	bY = F
	U = F
	V = F
	bZ = F
	W = F
	X = F
	Y = F
	am = 0
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	h = F
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	a0 = bW
	d = bY
l:
	d7 = m.G1
	if d7 == 0 {
		goto m
	}
	O = a0
	Z = bX
	c = bZ
n:
	eb = m.G1
	if Z != 0 {
		goto o
	}
	b1 = 1
p:
	if b1 != 0 {
		goto q
	}
	a1 = Z
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	B = a1
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	a3 = B
	ap = U
c:
	en = m.G1
	if en == 0 {
		goto v
	}
	b9 = O
	a4 = a3
	ca = ap
	cb = V
	dy = am
w:
	eo = m.G1
	if eo == 0 {
		goto x
	}
y:
	cc = b9
	ab = a4
	aq = ca
	cd = cb
	dz = dy
z:
	ep = m.G1
	if ep == 0 {
		goto A
	}
	cV = cc
	cW = aq
	cX = cd
	cY = X
	dD = dz
B:
	bz = cV
	bA = ab
	cZ = cW
	bB = cX
	bC = cY
	bS = dD
C:
	fi = m.G1
	if fi == 0 {
		goto D
	}
	aB = cZ
E:
	fk = m.G1
	if fk == 0 {
		goto F
	}
	c0 = bC
	z = Y
G:
	c1 = bz
	ai = bA
	c2 = aB
	aj = bB
	ak = W
	x = c0
	dE = bS
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto I
	}
	aC = c1
	f = c2
	aQ = dE
J:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	fo = m.G1
	if fo == 0 {
		goto M
	}
	an = aQ
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	aD = aC
R:
	ft = m.G1
	if ft == 0 {
		goto S
	}
	c5 = aD
	c6 = aj
T:
	C = c5
	c7 = ai
	E = c6
	c8 = ak
	dF = an
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = m.G1
	if fu == 0 {
		goto V
	}
	g = c7
	bD = c8
	aR = dF
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
Y:
	fy = m.G1
	if fy == 0 {
		goto Z
	}
	bE = bD
	aS = aR
aa:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	bF = bE
	aT = aS
ae:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	aE = bF
	bT = aT
ai:
	fF = m.G1
	if fF == 0 {
		goto aj
	}
	bG = aE
	aU = bT
ak:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
am:
	fI = m.G1
	if fI == 0 {
		goto an
	}
	bH = bG
	aV = aU
ao:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
	bI = bH
	aW = aV
as:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
au:
	fO = m.G1
	if fO == 0 {
		goto av
	}
	aF = bI
	aX = aW
aw:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
ay:
	fR = m.G1
	if fR == 0 {
		goto az
	}
	aY = aX
aA:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 11) != 0 {
		goto aB
	}
aC:
	bJ = aF
	bU = aY
aD:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	dk = C
	dl = g
	dm = E
aF:
	dn = dk
	bK = dl
	bL = dm
	bM = bJ
	bV = bU
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
	dq = dn
	dr = x
aI:
	fW = m.G1
	if fW == 0 {
		goto aJ
	}
	ds = dq
	dt = bK
aK:
	al = ds
	N = dt
	aI = f
	aJ = bL
	aK = bM
	aL = dr
	aM = z
	aZ = bV
aL:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
aN:
	f1 = m.G1
	if f1 == 0 {
		goto aO
	}
	aN = e
aP:
	f3 = m.G1
	if f3 == 0 {
		goto aQ
	}
	aO = aN
aR:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
	bN = c
aT:
	f8 = m.G1
	if f8 == 0 {
		goto aU
	}
	dv = aO
aV:
	dw = dv
	dx = bN
aW:
	gd = m.G1
	if gd == 0 {
		goto aX
	}
	bO = dw
aY:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 14) != 0 {
		goto aZ
	}
b:
	gh = m.G1
	if gh == 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
g:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 52
	dL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(A)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = dM
	G = dW
	bW = dN
	bX = dO
	bY = dP
	U = dQ
	V = dR
	bZ = dS
	W = dT
	X = dU
	Y = dV
	am = gs
	goto h
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = s
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = r
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 52
	m.StepsLeft = b
	return
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	h = d3
	goto j
k:
	d5 = m.G0
	b0 = d5 - 16
	m.G0 = b0
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a0 = d6
	d = b0
	goto l
m:
	if a0 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[22]))
	O = d9
	Z = ea
	c = e + 44
	goto n
o:
	b1 = eb
	goto p
q:
	ec = m.G1
	b2 = 0
	if base.B2i32(ec == b2)|base.B2i32(h == b2) != 0 {
		goto a2
	}
	ao = Z
a3:
	ef = m.G1
	if ao != 0 {
		goto a4
	}
	b3 = 1
a5:
	if b3 == 0 {
		a3 = ao
		ap = U
		goto c
	}
	a1 = ao
	goto r
a2:
	m.StepsLeft = b - 1
	ed = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		i = e
		j = O
		k = Z
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		t = am
		s = 0
		goto a
	}
	ao = ed
	goto a3
a4:
	b3 = ef
	goto a5
s:
	m.StepsLeft = b - 1
	eh = Fn1591(m, 0, 64)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ei = m.G1
	if ei == b4 {
		i = e
		j = O
		k = a1
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		t = am
		s = b4
		goto a
	}
	B = eh
	goto t
u:
	ek = base.B2i32(B == 0)
	if B == 0 {
		a3 = B
		ap = ek
		goto c
	}
	b5 = 0
	if b5 < O {
		goto a6
	}
	aa = b5
a7:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(aa)
	b6 = 8
	el = int32(uint32(aa) >> (uint(b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(el)
	a2 = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(a2)
	em = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 64
	aP = *(*int64)(unsafe.Add(a, uint32(G)+16))
	b7 = base.B2i32(aP != 0)
	if aP != 0 {
		b9 = b7
		a4 = B
		ca = b6
		cb = a2
		dy = aP
		goto w
	}
	cc = b7
	ab = B
	aq = 4
	cd = a2
	dz = aP
	goto z
a6:
	aa = O
	goto a7
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	b8 = 0
	bz = b8
	bA = b8
	cZ = ap
	bB = V
	bC = X
	bS = am
	goto C
x:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 16777471
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8
	goto y
A:
	u = ab + aq
	P = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if uint32(P) <= 127 {
		goto a8
	}
	if uint32(P) <= 16383 {
		goto a9
	}
	H = base.I64_extend_i32_s(P)
	if uint64(H) <= 72057594037927935 {
		goto ba
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(H)
	bc = base.I32_wrap_i64(H)
	J = 128
	eB = int32(uint32(bc)>>8) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(eB)
	eC = int32(uint32(bc)>>15) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(eC)
	eD = int32(uint32(bc)>>22) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(eD)
	eE = base.I32_wrap_i64(int64(uint64(H)>>29)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(eE)
	eF = base.I32_wrap_i64(int64(uint64(H)>>36)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(eF)
	eG = base.I32_wrap_i64(int64(uint64(H)>>43)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(eG)
	eH = base.I32_wrap_i64(int64(uint64(H)>>50)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eH)
	eI = base.I32_wrap_i64(int64(uint64(H)>>57)) | J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eI)
	co = 9
bb:
	bd = co
d:
	cp = bd + aq
	v = cp + ab
	R = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cq = base.B2i32(127 < uint32(R))
	if cq == 0 {
		goto bc
	}
	cr = base.B2i32(16383 < uint32(R))
	if cr == 0 {
		goto bd
	}
	I = base.I64_extend_i32_s(R)
	if uint64(I) <= 72057594037927935 {
		goto be
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(I)
	bl = base.I32_wrap_i64(I)
	K = 128
	eT = int32(uint32(bl)>>8) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(eT)
	eU = int32(uint32(bl)>>15) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(eU)
	eV = int32(uint32(bl)>>22) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(eV)
	eW = base.I32_wrap_i64(int64(uint64(I)>>29)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(eW)
	eX = base.I32_wrap_i64(int64(uint64(I)>>36)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(eX)
	eY = base.I32_wrap_i64(int64(uint64(I)>>43)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(eY)
	eZ = base.I32_wrap_i64(int64(uint64(I)>>50)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(eZ)
	e0 = base.I32_wrap_i64(int64(uint64(I)>>57)) | K
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(e0)
	cD = 9
bf:
	ax = cr
	bm = cD
e:
	bn = bm + cp
	w = bn + ab
	y = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cE = base.B2i32(127 < uint64(y))
	if cE == 0 {
		goto bg
	}
	cF = base.B2i32(16383 < uint64(y))
	if cF == 0 {
		goto bh
	}
	if uint64(y) <= 72057594037927935 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(y)
	bv = base.I32_wrap_i64(y)
	L = 128
	fa = int32(uint32(bv)>>8) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(fa)
	fb = int32(uint32(bv)>>15) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+6)) = uint8(fb)
	fc = int32(uint32(bv)>>22) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+5)) = uint8(fc)
	fd = base.I32_wrap_i64(int64(uint64(y)>>29)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(fd)
	fe = base.I32_wrap_i64(int64(uint64(y)>>36)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(fe)
	ff = base.I32_wrap_i64(int64(uint64(y)>>43)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(ff)
	fg = base.I32_wrap_i64(int64(uint64(y)>>50)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(fg)
	fh = base.I32_wrap_i64(int64(uint64(y)>>57)) | L
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fh)
	cT = 9
bj:
	bw = cF
	bx = ax
	by = cT
f:
	cU = by + bn
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	cV = cU
	cW = bn
	cX = bw
	cY = bx
	dD = y
	goto B
a8:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(P)
	bd = 1
	goto d
a9:
	eq = P & 127
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eq)
	er = int32(uint32(P)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(er)
	bd = 2
	goto d
ba:
	es = m.G0
	ac = es - 16
	bP = H
	ad = 1
	a5 = ac + 3
	ar = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = base.I32_wrap_i64(bP) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(ac+6)))) = uint8(et)
	a6 = 1
	a7 = ar + a6
	dA = int64(uint64(bP) >> 7)
	if dA != 0 {
		bP = dA
		ad = ad + a6
		a5 = a5 + a6
		ar = a7
		goto bk
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	ev = eu & 127
	*(*uint8)(unsafe.Add(a, uint32(ac)+6)) = uint8(ev)
	ce = ad & 3
	cf = 0
	if 4 <= uint32(ad) {
		goto bl
	}
	ck = ar
	cl = cf
bm:
	a9 = u + cl
	ba = ac + 6 + ck
	cm = ce
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eA)
	bb = 1
	cn = cm - bb
	if cn != 0 {
		a9 = a9 + bb
		ba = ba - bb
		cm = cn
		goto bn
	}
bo:
	co = a7
	goto bb
bl:
	Q = a5
	a8 = cf
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = u + a8
	cg = 3
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cg))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ew)
	ch = 1
	ci = 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ci))))
	*(*uint8)(unsafe.Add(a, uint32(as+ch))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ch))))
	*(*uint8)(unsafe.Add(a, uint32(as+ci))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(as+cg))) = uint8(ez)
	cj = 4
	at = a8 + cj
	if ad&-4 != at {
		Q = Q - cj
		a8 = at
		goto bp
	}
	if ce == 0 {
		goto bo
	}
	ck = at ^ -1 + a7
	cl = at
	goto bm
bc:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(R)
	ax = cq
	bm = 1
	goto e
bd:
	cs = R & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cs)
	eJ = int32(uint32(R)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eJ)
	ax = cs
	bm = 2
	goto e
be:
	eK = m.G0
	ae = eK - 16
	bQ = I
	af = 1
	be = ae + 3
	au = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.I32_wrap_i64(bQ) | 128
	*(*uint8)(unsafe.Add(a, uint32(au+(ae+6)))) = uint8(eL)
	bf = 1
	bg = au + bf
	dB = int64(uint64(bQ) >> 7)
	if dB != 0 {
		bQ = dB
		af = af + bf
		be = be + bf
		au = bg
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	eN = eM & 127
	*(*uint8)(unsafe.Add(a, uint32(ae)+6)) = uint8(eN)
	ct = af & 3
	cu = 0
	if 4 <= uint32(af) {
		goto br
	}
	cz = au
	cA = cu
bs:
	bi = v + cA
	bj = ae + 6 + cz
	cB = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(eS)
	bk = 1
	cC = cB - bk
	if cC != 0 {
		bi = bi + bk
		bj = bj - bk
		cB = cC
		goto bt
	}
bu:
	cD = bg
	goto bf
br:
	S = be
	bh = cu
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = v + bh
	cv = 3
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(S+cv))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(eO)
	cw = 1
	cx = 2
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(S+cx))))
	*(*uint8)(unsafe.Add(a, uint32(av+cw))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+cw))))
	*(*uint8)(unsafe.Add(a, uint32(av+cx))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(av+cv))) = uint8(eR)
	cy = 4
	aw = bh + cy
	if af&-4 != aw {
		S = S - cy
		bh = aw
		goto bv
	}
	if ct == 0 {
		goto bu
	}
	cz = aw ^ -1 + bg
	cA = aw
	goto bs
bg:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	bw = cE
	bx = ax
	by = 1
	goto f
bh:
	cG = base.I32_wrap_i64(y)
	cH = cG & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(cH)
	cI = int32(uint32(cG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cI)
	bw = cI
	bx = cH
	by = 2
	goto f
bi:
	e1 = m.G0
	ag = e1 - 16
	bR = y
	ah = 1
	bo = ag + 3
	ay = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = base.I32_wrap_i64(bR) | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+(ag+6)))) = uint8(e2)
	bp = 1
	bq = ay + bp
	dC = int64(uint64(bR) >> 7)
	if dC != 0 {
		bR = dC
		ah = ah + bp
		bo = bo + bp
		ay = bq
		goto bw
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	e4 = e3 & 127
	*(*uint8)(unsafe.Add(a, uint32(ag)+6)) = uint8(e4)
	cJ = ah & 3
	cK = 0
	if 4 <= uint32(ah) {
		goto bx
	}
	cP = ay
	cQ = cK
by:
	bs = w + cQ
	bt = ag + 6 + cP
	cR = cJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(e9)
	bu = 1
	cS = cR - bu
	if cS != 0 {
		bs = bs + bu
		bt = bt - bu
		cR = cS
		goto bz
	}
bA:
	cT = bq
	goto bj
bx:
	T = bo
	br = cK
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = w + br
	cL = 3
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cL))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(e5)
	cM = 1
	cN = 2
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cN))))
	*(*uint8)(unsafe.Add(a, uint32(az+cM))) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cM))))
	*(*uint8)(unsafe.Add(a, uint32(az+cN))) = uint8(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(az+cL))) = uint8(e8)
	cO = 4
	aA = br + cO
	if ah&-4 != aA {
		T = T - cO
		br = aA
		goto bB
	}
	if cJ == 0 {
		goto bA
	}
	cP = aA ^ -1 + bq
	cQ = aA
	goto by
D:
	fj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aB = base.B2i32(fj <= 0)
	goto E
F:
	if aB != 0 {
		al = bz
		N = bA
		aI = aB
		aJ = bB
		aK = W
		aL = bC
		aM = Y
		aZ = bS
		goto aL
	}
	c0 = 0
	z = G + 32
	goto G
I:
	c3 = x * 12
	c4 = z + c3
	gt = int64(*(*int32)(unsafe.Add(a, uint32(c4))))
	aC = c3
	f = c4
	aQ = gt
	goto J
K:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aQ)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = e
		j = aC
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		t = aQ
		s = 2
		goto a
	}
	goto L
M:
	gu = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	an = gu
	goto N
O:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, an)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = e
		j = aC
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		t = an
		s = 3
		goto a
	}
	goto P
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = base.B2i32(fs <= 0)
	goto R
S:
	if aD != 0 {
		dn = aD
		bK = ai
		bL = aj
		bM = ak
		bV = an
		goto aG
	}
	c5 = 48
	c6 = 0
	goto T
V:
	fv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = fv + C
	da = c9 - 48
	gv = int64(*(*int32)(unsafe.Add(a, uint32(da))))
	g = c9
	bD = da
	aR = gv
	goto W
X:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aR)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bD
		q = x
		r = z
		t = aR
		s = 4
		goto a
	}
	goto Y
Z:
	db = g - 44
	gw = int64(*(*int32)(unsafe.Add(a, uint32(db))))
	bE = db
	aS = gw
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aS)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bE
		q = x
		r = z
		t = aS
		s = 5
		goto a
	}
	goto ac
ad:
	dc = g - 40
	gx = int64(*(*int32)(unsafe.Add(a, uint32(dc))))
	bF = dc
	aT = gx
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aT)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bF
		q = x
		r = z
		t = aT
		s = 6
		goto a
	}
	goto ag
ah:
	dG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	aE = base.B2i32(dG == 0)
	bT = dG
	goto ai
aj:
	if aE != 0 {
		bJ = aE
		bU = bT
		goto aD
	}
	dd = g - 32
	gy = *(*int64)(unsafe.Add(a, uint32(dd)))
	bG = dd
	aU = gy
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aU)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bG
		q = x
		r = z
		t = aU
		s = 7
		goto a
	}
	goto am
an:
	de = g - 24
	gz = *(*int64)(unsafe.Add(a, uint32(de)))
	bH = de
	aV = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aV)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bH
		q = x
		r = z
		t = aV
		s = 8
		goto a
	}
	goto aq
ar:
	df = g - 16
	gA = int64(*(*int32)(unsafe.Add(a, uint32(df))))
	bI = df
	aW = gA
	goto as
at:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aW)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = bI
		q = x
		r = z
		t = aW
		s = 9
		goto a
	}
	goto au
av:
	dg = g - 8
	gB = *(*int64)(unsafe.Add(a, uint32(dg)))
	aF = dg
	aX = gB
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aX)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		t = aX
		s = 10
		goto a
	}
	goto ay
az:
	gC = *(*int64)(unsafe.Add(a, uint32(g)))
	aY = gC
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2741(m, c, d, aY)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = e
		j = C
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		t = aY
		s = 11
		goto a
	}
	goto aC
aE:
	dh = C + 56
	aG = E + 1
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = base.B2i32(aG < di)
	if aG < di {
		C = dh
		c7 = dj
		E = aG
		c8 = bJ
		dF = bU
		goto U
	}
	dk = dh
	dl = dj
	dm = aG
	goto aF
aH:
	aH = x + 1
	do = *(*int32)(unsafe.Add(a, uint32(G)+28))
	dp = base.B2i32(aH < do)
	if aH < do {
		c1 = dp
		ai = bK
		c2 = f
		aj = bL
		ak = bM
		x = aH
		dE = bV
		goto H
	}
	dq = dp
	dr = aH
	goto aI
aJ:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	ds = fX
	dt = fY
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn2791(m, e, 10, N, al)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = e
		j = al
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 12
		goto a
	}
	goto aN
aO:
	if N == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[62]))
	aN = base.B2i32(f2 == 0)
	goto aP
aQ:
	if aN != 0 {
		dw = aN
		dx = c
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = f4
	goto aR
aS:
	m.StepsLeft = b - 1
	f6 = m.T0[aO].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = aO
		j = al
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 13
		goto a
	}
	bN = f6
	goto aT
aU:
	f9 = 18703064
	ga = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ga - bN
	gb = 18703100
	gc = *(*int32)(unsafe.Add(a, _consts[65]))
	du = gc - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = du
	dv = du
	goto aV
aX:
	ge = *(*int32)(unsafe.Add(a, _consts[66]))
	bO = ge
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		i = bO
		j = al
		k = N
		l = aI
		n = aJ
		o = dx
		p = aK
		q = aL
		r = aM
		t = aZ
		s = 14
		goto a
	}
	goto b
a0:
	m.G0 = d + 16
	goto a1
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, y, K, aH, z, bh, L, N, bi, D, A, E, c0, c1, c2 int32
	var c3, c4, c5, c6, h, c7, c8, bj, c9, al, c, da, db, dc, i, S int32
	var dd, bk, de, bl, df, dg, am, dh, bm, aI, di, dj, dk, bn, dl, an int32
	var dm, bo, bp, dn, do, d, dp, bq, aJ, br, ao, O, aK, dq, aL, bs int32
	var ap, k, bt, B, aq, bu, bv, bw, bx, aM, by, aN, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, l, F, bI, G, bJ, H, bK, dr, bL, ds, bM int32
	var ar, C, f, dt, du, as, dv, dw, T, dx, bN, dy, dz, dA, at, dB int32
	var bO, au, dC, dD, dE, dF, av, dG, bP, bQ, bR, dH, dI, bS, aO, aw int32
	var dJ, bT, ax, dK, bU, bV, P, bW, U, V, bX, dL, bY, ay, I, dM int32
	var dN, az, dO, dP, aA, dQ, dR, dS, aP, dT, dU, dV, dW, dX, bZ, b0 int32
	var b1, aQ, dY, dZ, aB, d0, d1, d2, d3, b2, b3, W, d4, b4, aC, b5 int32
	var b6, b7, b8, b9, X, Y, Z, aa, d5, d6, aD, d7, d8, aE, d9, ea int32
	var eb, aR, ec, ed, ee, ef, eg, ca, cb, cc, eh, ei, ab, ej, ek, el int32
	var aS, cd, ac, ad, ce, em, cf, aT, en, eo, cg, ch, aU, ci, ae, aV int32
	var aW, ep, cj, aF, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, eq int32
	var er, cv, cw, cx, aX, aY, aZ, a0, a1, a2, a3, a4, es, cy, et, cz int32
	var cA, aG, a5, cB, a6, cC, af, a7, a8, a9, eu, ev, ew, ag, ah, ex int32
	var cD, ey, ez, eA, ba, eB, cE, cF, eC, eD, eE, eF, Q, eG, cG, eH int32
	var eI, n, o, p, q, r, s, t, u, v, w, eJ, eK, eL, eM, eN int32
	var eO, g, eP, eQ, eR int32
	var eS, ai, aj, bb, bc, R, ak, cH, J, cI, bd, cJ, be, bf, bg, x int64
	_, _, _, _ = dU, dW, ed, ef
	j = 0
	cK = m.G1
	if cK == 2 {
		goto e
	}
	y = l0
	K = l1
	aH = j
	z = j
	bh = j
	L = j
	N = j
	bi = j
	D = j
	A = j
	E = j
	ai = 0
f:
	c0 = m.G1
	if c0 == 2 {
		goto g
	}
	h = j
h:
	c7 = m.G1
	if c7 == 0 {
		goto i
	}
	al = bh
	c = bi
j:
	da = m.G1
	if da == 0 {
		goto k
	}
	i = aH
	S = al
l:
	dd = m.G1
	if S != 0 {
		goto m
	}
	bk = 1
n:
	if bk != 0 {
		goto o
	}
	aI = S
p:
	di = m.G1
	if di != 0 {
		goto q
	}
	aj = base.I64_extend_i32_u(i)
r:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	an = aI
t:
	dm = m.G1
	if an != 0 {
		goto u
	}
	bo = 1
v:
	if bo == 0 {
		d = an
		bc = aj
		goto w
	}
	bp = an
	bb = aj
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	d = bp
	bc = bb
w:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	ao = i
	O = L
	aK = N
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	bD = ao
	bE = z
	bF = aK
	bG = D
	bH = A
	l = E
C:
	F = bD
	bI = bE
	G = O
	bJ = bF
	H = bG
	bK = bH
	R = bc
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto E
	}
	ar = bI
	C = bJ
	f = bK
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	as = ar
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	T = as
J:
	dx = m.G1
	if T != 0 {
		goto K
	}
	bN = 1
L:
	if bN != 0 {
		goto M
	}
	au = T
N:
	dC = m.G1
	if dC != 0 {
		goto O
	}
	ak = base.I64_extend_i32_u(C)
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	av = G
R:
	dG = m.G1
	if av != 0 {
		goto S
	}
	bP = 1
T:
	if bP == 0 {
		aS = F
		cd = au
		ac = av
		ad = C
		ce = H
		cI = ak
		goto U
	}
	bQ = au
	bR = av
	cH = ak
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	bS = bR
X:
	aO = bQ
	aw = bS
	J = cH
Y:
	dJ = m.G1
	if dJ == 0 {
		goto Z
	}
	ax = F
aa:
	dK = m.G1
	if dK == 0 {
		goto ab
	}
	bU = ax
	bV = C
ac:
	P = bU
	bW = aO
	U = aw
	V = bV
	bX = H
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto ae
	}
	ay = bW
	I = bX
af:
	dM = m.G1
	if dM == 0 {
		goto ag
	}
	az = ay
ah:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	aA = az
aj:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	aP = U
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	b0 = aA
an:
	b1 = b0
	aQ = aP
ao:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	aB = b1
aq:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 5) != 0 {
		goto ar
	}
as:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	b2 = aQ
au:
	b3 = aB
	W = b2
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	b6 = P
	b7 = b3
	b8 = V
ax:
	b9 = b6
	X = b7
	Y = W
	Z = b8
	aa = I
ay:
	d5 = m.G1
	if d5 == 0 {
		goto az
	}
	aD = b9
aA:
	d7 = m.G1
	if d7 == 0 {
		goto aB
	}
	aE = aD
aC:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 6) != 0 {
		goto aD
	}
	aR = aE
aE:
	ec = m.G1
	if ec == 0 {
		goto aF
	}
	cb = aR
aG:
	cc = cb
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	ab = cc
aJ:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 7) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		aX = ab
		aY = X
		aZ = d
		a0 = Y
		a1 = Z
		a2 = aa
		a3 = f
		a4 = l
		be = J
		goto c
	}
	aS = ab
	cd = X
	ac = Y
	ad = Z
	ce = aa
	cI = J
U:
	em = m.G1
	if em == 0 {
		goto aM
	}
	cg = cd
	ch = ac
aN:
	aU = aS
	ci = cg
	ae = ch
	aV = ad
	aW = ce
	bd = cI
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	cl = aU
	cm = ci
	cn = aW
aQ:
	co = cl
	cp = cm
	cq = ae
	cr = aV
	cs = cn
	ct = f
	cu = l
	cJ = bd
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	cx = co
aT:
	aX = cx
	aY = cp
	aZ = d
	a0 = cq
	a1 = cr
	a2 = cs
	a3 = ct
	a4 = cu
	be = cJ
c:
	es = m.G1
	if es == 0 {
		goto aU
	}
	cz = aZ
	cA = c
aV:
	aG = aX
	a5 = aY
	cB = cz
	a6 = a0
	cC = a1
	af = cA
	a7 = a2
	a8 = a3
	a9 = a4
	bf = be
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	ag = cB
	ah = cC
aY:
	ex = m.G1
	if ag != 0 {
		goto aZ
	}
	cD = 1
a0:
	if cD != 0 {
		goto a1
	}
	cF = ag
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bg = bf
a4:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 9) != 0 {
		goto a5
	}
	Q = aG
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
d:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
b:
	m.StepsLeft = b
	return
e:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 52
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eS = *(*int64)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = cP
	K = cZ
	aH = cQ
	z = cR
	bh = cS
	L = cT
	N = cU
	bi = cV
	D = cW
	A = cX
	E = cY
	ai = eS
	goto f
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = w
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 52
	m.StepsLeft = b
	return
g:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	h = c6
	goto h
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c8 != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = base.B2i32(c9 < 2)
	c = bj
	goto j
k:
	if al != 0 {
		aG = aH
		a5 = z
		cB = al
		a6 = L
		cC = N
		af = c
		a7 = D
		a8 = A
		a9 = E
		bf = ai
		goto aW
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	i = db*12 + 32
	S = dc
	goto l
m:
	bk = dd
	goto n
o:
	de = m.G1
	bl = 0
	if base.B2i32(de == bl)|base.B2i32(h == bl) != 0 {
		goto a9
	}
	am = S
ba:
	dh = m.G1
	if am != 0 {
		goto bb
	}
	bm = 1
bc:
	if bm == 0 {
		bp = am
		bb = ai
		goto x
	}
	aI = am
	goto p
a9:
	m.StepsLeft = b - 1
	df = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		n = i
		o = z
		p = S
		q = L
		r = N
		s = c
		t = D
		u = A
		v = E
		x = ai
		w = 0
		goto a
	}
	am = df
	goto ba
bb:
	bm = dh
	goto bc
q:
	aj = ai
	goto r
s:
	m.StepsLeft = b - 1
	dk = Fn1588(m, aj)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		n = i
		o = z
		p = aI
		q = L
		r = N
		s = c
		t = D
		u = A
		v = E
		x = aj
		w = bn
		goto a
	}
	an = dk
	goto t
u:
	bo = dm
	goto v
y:
	do = base.B2i32(i == 0)
	if i == 0 {
		aX = i
		aY = z
		aZ = do
		a0 = L
		a1 = N
		a2 = D
		a3 = A
		a4 = E
		be = bb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	m.StepsLeft = b
	return
z:
	bq = 0
	aJ = base.B2i32(i == bq)
	if aJ == bq {
		goto bd
	}
be:
	if aJ == 0 {
		goto bf
	}
bg:
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = base.B2i32(br <= 0)
	O = br
	aK = aJ
	goto A
bd:
	base.MemoryFill(m, d, int32(0), i)
	goto be
bf:
	base.MemoryCopy(m, d, c, i)
	goto bg
B:
	if ao != 0 {
		co = ao
		cp = z
		cq = O
		cr = aK
		cs = D
		ct = A
		cu = E
		cJ = bc
		goto aR
	}
	aL = O & 7
	bs = 0
	if 8 <= uint32(O) {
		goto bh
	}
	bv = z
	bw = bs
	bx = A
bi:
	aM = d + bw*12 + 40
	by = aL
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = by - 1
	if aN != 0 {
		aM = aM + 12
		by = aN
		goto bj
	}
	bz = bv
	bA = aN
	bB = bx
bk:
	bC = 0
	bD = bC
	bE = bz
	bF = bA
	bG = bC
	bH = bB
	l = c + 40
	goto C
bh:
	ap = O & 2147483640
	k = d
	bt = bs
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k+124))) = B
	*(*int32)(unsafe.Add(a, uint32(k+112))) = B
	*(*int32)(unsafe.Add(a, uint32(k+100))) = B
	*(*int32)(unsafe.Add(a, uint32(k+88))) = B
	*(*int32)(unsafe.Add(a, uint32(k+76))) = B
	*(*int32)(unsafe.Add(a, uint32(k - -64))) = B
	*(*int32)(unsafe.Add(a, uint32(k+52))) = B
	*(*int32)(unsafe.Add(a, uint32(k+40))) = B
	aq = bt + 8
	bu = base.B2i32(ap != aq)
	if ap != aq {
		k = k + 96
		bt = aq
		goto bl
	}
	if aL == 0 {
		bz = bu
		bA = aL
		bB = ap
		goto bk
	}
	bv = bu
	bw = aq
	bx = ap
	goto bi
E:
	bL = F + d
	ds = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	bM = ds * 56
	ar = base.B2i32(bM == 0)
	C = bM
	f = bL
	goto F
G:
	if ar != 0 {
		aU = F
		ci = ar
		ae = G
		aV = C
		aW = H
		bd = R
		goto aO
	}
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	as = du
	goto H
I:
	if as != 0 {
		aO = as
		aw = G
		J = R
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	T = dw
	goto J
K:
	bN = dx
	goto L
M:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 2) != 0 {
		goto bm
	}
	at = T
bn:
	dB = m.G1
	if at != 0 {
		goto bo
	}
	bO = 1
bp:
	if bO == 0 {
		bQ = at
		bR = G
		cH = R
		goto V
	}
	au = at
	goto N
bm:
	m.StepsLeft = b - 1
	dz = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = F
		o = T
		p = d
		q = G
		r = C
		s = c
		t = H
		u = f
		v = l
		x = R
		w = 2
		goto a
	}
	at = dz
	goto bn
bo:
	bO = dB
	goto bp
O:
	ak = R
	goto P
Q:
	m.StepsLeft = b - 1
	dE = Fn1588(m, ak)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		n = F
		o = au
		p = d
		q = G
		r = C
		s = c
		t = H
		u = f
		v = l
		x = ak
		w = 3
		goto a
	}
	av = dE
	goto R
S:
	bP = dG
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = dI
	goto X
Z:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(f+40))) = bT
	ax = base.B2i32(aw <= bT)
	goto aa
ab:
	if ax != 0 {
		b9 = ax
		X = aO
		Y = aw
		Z = C
		aa = H
		goto ay
	}
	bU = d + 40
	bV = 0
	goto ac
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	ay = base.B2i32(bY == 0)
	I = bY
	goto af
ag:
	if ay != 0 {
		b3 = ay
		W = U
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, _consts[62]))
	az = base.B2i32(dN == 0)
	goto ah
ai:
	if az != 0 {
		b1 = az
		aQ = U
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, _consts[63]))
	aA = dP
	goto aj
ak:
	m.StepsLeft = b - 1
	dR = m.T0[aA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		n = P
		o = aA
		p = d
		q = U
		r = V
		s = c
		t = I
		u = f
		v = l
		x = J
		w = 4
		goto a
	}
	aP = dR
	goto al
am:
	dU = 18703064
	dV = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = dV - aP
	dW = 18703100
	dX = *(*int32)(unsafe.Add(a, _consts[65]))
	bZ = dX - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = bZ
	b0 = bZ
	goto an
ap:
	dZ = *(*int32)(unsafe.Add(a, _consts[66]))
	aB = dZ
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		n = P
		o = aB
		p = d
		q = aQ
		r = V
		s = c
		t = I
		u = f
		v = l
		x = J
		w = 5
		goto a
	}
	goto as
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = d3
	goto au
aw:
	b4 = P + 12
	aC = V + 1
	b5 = base.B2i32(aC < W)
	if aC < W {
		P = b4
		bW = b5
		U = W
		V = aC
		bX = I
		goto ad
	}
	b6 = b4
	b7 = b5
	b8 = aC
	goto ax
az:
	d6 = *(*int32)(unsafe.Add(a, _consts[62]))
	aD = base.B2i32(d6 == 0)
	goto aA
aB:
	if aD != 0 {
		cc = aD
		goto aH
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[63]))
	aE = d8
	goto aC
aD:
	m.StepsLeft = b - 1
	ea = m.T0[aE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = aE
		o = X
		p = d
		q = Y
		r = Z
		s = c
		t = aa
		u = f
		v = l
		x = J
		w = 6
		goto a
	}
	aR = ea
	goto aE
aF:
	ed = 18703064
	ee = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = ee - aR
	ef = 18703100
	eg = *(*int32)(unsafe.Add(a, _consts[65]))
	ca = eg - 1
	*(*int32)(unsafe.Add(a, _consts[65])) = ca
	cb = ca
	goto aG
aI:
	ei = *(*int32)(unsafe.Add(a, _consts[66]))
	ab = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		n = ab
		o = X
		p = d
		q = Y
		r = Z
		s = c
		t = aa
		u = f
		v = l
		x = J
		w = 7
		goto a
	}
	goto aL
aM:
	cf = 0
	aT = base.B2i32(ad == cf)
	if aT == cf {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(f+40))) = ac
	if aT == 0 {
		goto bs
	}
bt:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = aT
	ch = eo
	goto aN
bq:
	base.MemoryFill(m, ac, int32(0), ad)
	goto br
bs:
	en = *(*int32)(unsafe.Add(a, uint32(aS+l)))
	base.MemoryCopy(m, ac, en, ad)
	goto bt
aP:
	cj = aU + 12
	aF = aW + 1
	ck = base.B2i32(aF < ae)
	if aF < ae {
		F = cj
		bI = ck
		G = ae
		bJ = aV
		H = aF
		bK = f
		R = bd
		goto D
	}
	cl = cj
	cm = ck
	cn = aF
	goto aQ
aS:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = 1
	cw = er - cv
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	cx = cw
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if cy != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = cy
	cA = et
	goto aV
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ew = *(*int32)(unsafe.Add(a, _consts[22]))
	ag = ew
	ah = ev
	goto aY
aZ:
	cD = ex
	goto a0
a1:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 8) != 0 {
		goto bu
	}
	ba = ag
bv:
	eB = m.G1
	if ba != 0 {
		goto bw
	}
	cE = 1
bx:
	if cE == 0 {
		goto d
	}
	cF = ba
	goto a2
bu:
	m.StepsLeft = b - 1
	ez = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = aG
		o = a5
		p = ag
		q = a6
		r = ah
		s = af
		t = a7
		u = a8
		v = a9
		x = bf
		w = 8
		goto a
	}
	ba = ez
	goto bv
bw:
	cE = eB
	goto bx
a3:
	bg = base.I64_extend_i32_u(ah*12 + 56)
	goto a4
a5:
	m.StepsLeft = b - 1
	eE = Fn1591(m, af, bg)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		n = aG
		o = a5
		p = cF
		q = a6
		r = ah
		s = af
		t = a7
		u = a8
		v = a9
		x = bg
		w = 9
		goto a
	}
	Q = eE
	goto a6
a7:
	if Q == 0 {
		goto d
	}
	cG = Q + ah*12
	*(*int32)(unsafe.Add(a, uint32(cG+40))) = 0
	*(*int64)(unsafe.Add(a, uint32(cG+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = eH + 1
	m.StepsLeft = b
	return
a8:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	goto b
}
func Fn2992(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, bS, bT, bU, bV, bW, i, bX, bY, bZ, b0, b1, b2, b3, b, c int32
	var aV, T, j, k, aW, b4, b5, b6, b7, b8, b9, ca, g, cb, cc, aX int32
	var G, h, cd, al, am, H, U, ce, aY, an, cf, aZ, cg, ch, a0, ci int32
	var cj, ao, a1, ck, ap, f, D, I, e, cl, E, cm, a2, cn, aq, a3 int32
	var a4, co, cp, cq, a5, a6, cr, cs, ar, as, at, l, V, au, ct, a7 int32
	var cu, av, a8, cv, cw, a9, cx, cy, aw, ba, bb, W, ax, bc, cz, bd int32
	var X, ay, az, cA, cB, cC, cD, be, aA, bf, bg, cE, bh, cF, bi, bj int32
	var Y, aB, bk, bl, aC, bm, aD, aE, F, bn, bo, aF, aG, Z, bp, n int32
	var aa, ab, cG, bq, br, cH, aH, bs, bt, cI, cJ, bu, J, K, o, bv int32
	var cK, aI, bw, cL, cM, cN, bx, by, cO, cP, L, aJ, N, aK, bz, bA int32
	var ac, aL, cQ, bB, cR, bC, cS, ad, ae, af, ag, cT, cU, cV, aM, cW int32
	var bD, bE, bF, bG, cX, p, q, r, s, t, cY, O, P, Q, R, S int32
	var cZ, c0, c1, ah, aN, aO, aP, aQ, c2, c3, ai, c4, c5, c6, bH, aR int32
	var bI, bJ, bK, bL, c7, bM, c8, c9, da, db, dc, bN, dd, de, aS, bO int32
	var df, dg, dh, di, dj, dk, dl, bP, dm, dn, aj, do, aT, aU, dp, bQ int32
	var dq, dr, ds, dt, du, dv, dw, dx, bR, dy, dz, dA, dB, dC, u, v int32
	var w, x, y, z, A, dD, dE, dF, dG, dH, dI, B, dJ, dK, dL int32
	var ak int64
	C = 0
	bS = m.G1
	if bS == 2 {
		goto i
	}
	b = l0
	c = l1
	aV = C
	T = C
	j = C
	k = C
	aW = C
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	g = C
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	G = aV
	h = aW
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	H = G
	U = T
p:
	ce = m.G1
	if H != 0 {
		goto q
	}
	aY = 1
r:
	an = 0
	cf = m.G1
	if base.B2i32(cf == an)|base.B2i32(g == an) != 0 {
		goto s
	}
	aZ = an
t:
	if aZ != 0 {
		goto u
	}
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	f = H
	D = U
	I = j
	e = k
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	E = I
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	l = f
	V = D
	au = E
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	X = l
	ay = V
	az = au
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	be = X
J:
	aA = be
	bf = ay
	bg = az
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	n = aA
	aa = bf
	ab = bg
M:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	ac = n
	aL = aa
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	ad = ac
	ae = aL
	af = ab
	ag = e
Q:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aM = af
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
U:
	bD = ad
	bE = ae
	bF = aM
	bG = ag
V:
	cX = m.G1
	if cX == 0 {
		goto W
	}
X:
	p = c
	q = bD
	r = bE
	s = bF
	t = bG
b:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	O = p
	P = q
	Q = r
	R = s
	S = t
c:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	ah = O
	aN = P
	aO = Q
	aP = R
	aQ = S
ac:
	c2 = m.G1
	if c2 == 0 {
		goto ad
	}
	ai = b
ae:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	c6 = m.G1
	if c6 == 0 {
		goto ah
	}
	bH = ai
	aR = ah
	bI = aN
	bJ = aO
	bK = aP
	bL = aQ
ai:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bX
	c = b3
	aV = bY
	T = bZ
	j = b0
	k = b1
	aW = b2
	goto j
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = A
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	m.StepsLeft = d
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	g = ca
	goto l
m:
	cc = m.G0
	aX = cc - 16
	m.G0 = aX
	G = base.B2i32(b == 0)
	h = aX
	goto n
o:
	if G != 0 {
		O = c
		P = G
		Q = T
		R = j
		S = k
		goto c
	}
	if b&3 != 0 {
		O = c
		P = G
		Q = T
		R = j
		S = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = al & 2048
	if am != 0 {
		O = c
		P = al
		Q = am
		R = j
		S = k
		goto c
	}
	H = base.B2i32(al&16415 != 16389)
	U = am
	goto p
q:
	aY = ce
	goto r
s:
	aZ = aY
	goto t
u:
	m.StepsLeft = d - 1
	Fn7454(m, b)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		u = b
		v = c
		w = H
		x = U
		y = j
		z = k
		A = 0
		goto a
	}
	goto v
w:
	m.StepsLeft = d - 1
	Fn2953(m, b)
	a = m.M
	d = m.StepsLeft
	a0 = 1
	ci = m.G1
	if ci == a0 {
		u = b
		v = c
		w = H
		x = U
		y = j
		z = k
		A = a0
		goto a
	}
	goto x
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = ao & 8192
	if a1 != 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ap = ck
an:
	f = ao
	D = a1
	I = base.B2i32(ap == c)
	e = ap
	goto z
am:
	ap = int32(uint32(ao)>>15) & 127
	goto an
A:
	if I != 0 {
		p = c
		q = f
		r = D
		s = I
		t = e
		goto b
	}
	if 536870912 <= c {
		ah = c
		aN = f
		aO = D
		aP = I
		aQ = e
		goto ac
	}
	E = base.B2i32(c <= e)
	goto B
C:
	if E != 0 {
		n = f
		aa = D
		ab = E
		goto M
	}
	if D != 0 {
		goto ao
	}
	if f&16777216 != 0 {
		goto ap
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = f
	as = E
	at = cs
d:
	l = ar
	V = base.B2i32(c <= at)
	au = as
	goto D
ao:
	if f&31 == 26 {
		goto aq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = cn
ar:
	a3 = 66584576
	a4 = base.B2i32(aq&a3 == a3)
	if a4 == 0 {
		goto as
	}
	co = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co+16))))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = cq
	a6 = cp - 12
at:
	ar = a5
	as = a4
	at = int32(uint32(a6) >> 2)
	goto d
aq:
	if f&131072 != 0 {
		goto au
	}
	a2 = 1610612736
av:
	aq = a2
	goto ar
au:
	a2 = 1879048193
	goto av
as:
	a5 = f
	a6 = int32(uint32(aq)>>17) & 508
	goto at
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ar = f
	as = E
	at = cr
	goto d
E:
	if V != 0 {
		aA = l
		bf = V
		bg = au
		goto K
	}
	if l&8192 != 0 {
		goto aw
	}
	if l&16777216 != 0 {
		goto ax
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = cy
e:
	ba = base.I32_div_s(aw, int32(2))
	bb = 16
	if bb < ba {
		goto ay
	}
	W = bb
az:
	ax = 536870911 - c
	bc = base.I32_div_s(ax, int32(2))
	cz = base.B2i32(W < ax)
	if W < ax {
		goto aA
	}
	bd = bc
aB:
	X = bd + c
	ay = cz
	az = bc
	goto F
aw:
	if l&31 == 26 {
		goto aC
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = cu
aD:
	a8 = 66584576
	if av&a8 != a8 {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv+16))))
	a9 = cw - 12
aF:
	aw = int32(uint32(a9) >> 2)
	goto e
aC:
	if l&131072 != 0 {
		goto aG
	}
	a7 = 1610612736
aH:
	av = a7
	goto aD
aG:
	a7 = 1879048193
	goto aH
aE:
	a9 = int32(uint32(av)>>17) & 508
	goto aF
ax:
	cx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = cx
	goto e
ay:
	W = ba
	goto az
aA:
	bd = W
	goto aB
G:
	m.StepsLeft = d - 1
	Fn2971(m, b, X)
	a = m.M
	d = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		u = b
		v = c
		w = X
		x = ay
		y = az
		z = e
		A = 2
		goto a
	}
	goto H
I:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	be = cD
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	bh = c - e
	if aA&8192 != 0 {
		goto aI
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bi = cF
aJ:
	bj = bi + e<<2
	Y = bh & 7
	if Y != 0 {
		goto aK
	}
	bm = bj
	aD = Y
	aE = bh
aL:
	if uint32(e-c) <= 4294967288 {
		goto aM
	}
	aG = aE
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&8192 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	p = c
	q = Z
	r = aD
	s = aG
	t = e
	goto b
aI:
	bi = b + 12
	goto aJ
aK:
	aB = bj
	bk = Y
aP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	bl = aB + 4
	aC = bk - 1
	if aC != 0 {
		aB = bl
		bk = aC
		goto aP
	}
	bm = bl
	aD = aC
	aE = c - e - Y
	goto aL
aM:
	F = bm
	bn = aE
aQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ak = 8589934594
	*(*int64)(unsafe.Add(a, uint32(F))) = ak
	*(*int64)(unsafe.Add(a, uint32(F+24))) = ak
	*(*int64)(unsafe.Add(a, uint32(F+16))) = ak
	bo = 8
	*(*int64)(unsafe.Add(a, uint32(F+bo))) = ak
	aF = bn - bo
	if aF != 0 {
		F = F + 32
		bn = aF
		goto aQ
	}
	aG = aF
	goto aN
aO:
	bp = Z&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	p = bp
	q = Z
	r = aD
	s = aG
	t = e
	goto b
N:
	if aa != 0 {
		goto aR
	}
	if n&31 != 26 {
		goto f
	}
	if n&118810 == 53274 {
		goto f
	}
	if n&131072 != 0 {
		goto aS
	}
	br = 1610612736
aT:
	aH = br
aU:
	bs = 66584576
	bt = base.B2i32(aH&bs == bs)
	if bt == 0 {
		goto aV
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI+16))))
	bu = cJ - 12
aW:
	if c <= int32(uint32(bu)>>2) {
		goto aX
	}
	ac = base.B2i32(e <= c+16)
	aL = bt
	goto O
aR:
	bq = n&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	p = bq
	q = n
	r = aa
	s = ab
	t = e
	goto b
f:
	cH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aH = cH
	goto aU
aS:
	br = 1879048193
	goto aT
aV:
	bu = int32(uint32(aH)>>17) & 508
	goto aW
aX:
	J = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&8192 != 0 {
		goto aY
	}
	if o&16777216 != 0 {
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = o
	aJ = cP
g:
	N = L | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if 1073741824 <= uint32(c) {
		bH = b
		aR = c
		bI = L
		bJ = N
		bK = K
		bL = J
		goto ai
	}
	aK = L & 4096
	if c == 0 {
		goto h
	}
	bz = c << 2
	if bz == 0 {
		goto h
	}
	base.MemoryCopy(m, J, K, bz)
h:
	bA = N&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if aK != 0 {
		p = bA
		q = aK
		r = N
		s = K
		t = J
		goto b
	}
	m.StepsLeft = d - 1
	Fn4506(m, K)
	a = m.M
	d = m.StepsLeft
	p = aJ << 2
	q = aK
	r = N
	s = K
	t = J
	goto b
aY:
	if o&31 == 26 {
		goto a0
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aI = cK
a1:
	bw = 66584576
	if aI&bw != bw {
		goto a2
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL+16))))
	cN = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = cN
	by = cM - 12
a3:
	L = bx
	aJ = int32(uint32(by) >> 2)
	goto g
a0:
	if o&131072 != 0 {
		goto a4
	}
	bv = 1610612736
a5:
	aI = bv
	goto a1
a4:
	bv = 1879048193
	goto a5
a2:
	bx = o
	by = int32(uint32(aI)>>17) & 508
	goto a3
aZ:
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	L = o
	aJ = cO
	goto g
P:
	if ac != 0 {
		bD = ac
		bE = aL
		bF = ab
		bG = e
		goto V
	}
	bB = b + 20
	cR = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = b + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bB
	ae = bC
	af = cS
	ag = cR
	goto Q
R:
	m.StepsLeft = d - 1
	cU = Fn4504(m, ag, c, 4, af)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		u = b
		v = c
		w = ad
		x = ae
		y = af
		z = ag
		A = 3
		goto a
	}
	aM = cU
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	goto X
Y:
	m.G0 = h + 16
	m.StepsLeft = d
	return b
Z:
	m.StepsLeft = d - 1
	Fn3997(m, b)
	a = m.M
	d = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = b
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	c3 = *(*int32)(unsafe.Add(a, _consts[74]))
	ai = c3
	goto ae
af:
	m.StepsLeft = d - 1
	Fn3887(m, ai, 16861606, h)
	a = m.M
	d = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		u = ai
		v = ah
		w = aN
		x = aO
		y = aP
		z = aQ
		A = 5
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bM = 0
	c8 = m.G1
	if c8 == 2 {
		goto a6
	}
	aS = 4
	bO = bM
a7:
	df = m.G1
	if df == 2 {
		goto a8
	}
	bP = bM
a9:
	dm = m.G1
	if dm == 0 {
		goto ba
	}
	aT = aS
	aU = bO
bb:
	dp = m.G1
	bQ = 0
	if base.B2i32(dp == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bc
	}
bd:
	dr = m.G1
	if dr == 0 {
		goto be
	}
bf:
	dB = m.G1
	if dB == 1 {
		u = bH
		v = aR
		w = bI
		x = bJ
		y = bK
		z = bL
		A = 6
		goto a
	}
	goto ak
a6:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aS = dd
	bO = de
	goto a7
bg:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aT
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aU
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto bf
a8:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bP = dl
	goto a9
ba:
	dn = m.G0
	aj = dn - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aR
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = do
	aU = aj
	goto bb
bc:
	m.StepsLeft = d - 1
	Fn3887(m, aT, 16956367, aU)
	a = m.M
	d = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, gs, gt, gu, gv, gw, c, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, g, bq, Q, dz, dA, ag, R int32
	var S, T, U, V, aG, W, cm, X, dB, Y, ah, gP, gQ, gR, gS, gT int32
	var gU, gV, j, gW, gX, cn, aH, br, ai, gY, dC, dD, bs, gZ, dE, aj int32
	var g0, g1, g2, g3, g4, Z, g5, g6, g7, g8, g9, ha, hb, co, aI, cp int32
	var dF, dG, bt, bu, hc, hd, he, hf, hg, hh, hi, bv, hj, hk, dH, bw int32
	var bx, hl, hm, by, hn, dI, dJ, ho, hp, aJ, hq, dK, bz, hr, dL, hs int32
	var dM, ht, ak, hu, dN, hv, dO, cq, cr, hw, hx, hy, cs, hz, ct, cu int32
	var cv, cw, cx, hA, hB, hC, hD, hE, hF, aa, hG, hH, hI, dP, hJ, dQ int32
	var dR, dS, f, hK, hL, ab, aK, hM, dT, hN, bA, hO, hP, hQ, hR, hS int32
	var al, hT, hU, hV, hW, hX, hY, am, bB, bC, dU, dV, dW, hZ, h0, h1 int32
	var h2, h3, h4, h5, cy, h6, h7, bD, dX, dY, h8, h9, ia, bE, aL, cz int32
	var ib, dZ, d0, ic, id, J, ie, ig, d1, an, cA, bF, cB, ih, d2, d3 int32
	var d4, d5, ii, d6, d7, d8, d9, ea, ij, eb, ik, il, ec, ed, ee, ef int32
	var eg, im, in, io, ip, iq, ir, ao, is, it, iu, eh, ei, iv, cC, iw int32
	var cD, ix, ej, aM, iy, cE, iz, iA, iB, iC, iD, ap, iE, iF, iG, iH int32
	var iI, iJ, cF, bG, bH, bI, ek, el, iK, iL, iM, iN, iO, iP, iQ, cG int32
	var iR, iS, cH, em, iT, iU, iV, bJ, bK, cI, iW, en, eo, iX, iY, K int32
	var iZ, i0, ep, bL, bM, cJ, i1, eq, er, es, i2, et, eu, ev, ew, i3 int32
	var ex, i4, i5, ey, ez, eA, eB, i6, i7, i8, i9, ja, jb, aq, jc, jd int32
	var je, eC, jf, aN, jg, eD, eE, bN, bO, jh, ji, jj, cK, jk, eF, eG int32
	var cL, D, jl, cM, eH, eI, jm, eJ, bP, cN, E, jn, eK, ar, eL, bQ int32
	var bR, n, aO, cO, ac, ad, eM, ae, jo, eN, jp, aP, L, jq, jr, js int32
	var k, jt, ju, bS, cP, bT, eO, bU, eP, eQ, eR, eS, bV, cQ, cR, N int32
	var jv, cS, jw, jx, jy, jz, jA, cT, jB, jC, jD, cU, eT, cV, jE, jF int32
	var jG, jH, jI, jJ, jK, cW, jL, jM, bW, jN, eU, jO, jP, aQ, jQ, eV int32
	var jR, jS, eW, cX, jT, jU, eX, jV, jW, eY, eZ, e0, jX, jY, jZ, j0 int32
	var j1, j2, cY, j3, j4, j5, e1, j6, as, j7, e2, aR, at, F, e3, au int32
	var e4, j8, aS, e5, j9, ka, e6, e7, e8, e9, fa, kb, bX, bY, kc, bZ int32
	var kd, ke, kf, kg, kh, aT, ki, kj, kk, kl, km, G, av, aU, fb, aV int32
	var kn, ko, kp, kq, kr, ks, kt, aW, ku, aw, kv, kw, fc, fd, cZ, ax int32
	var ay, kx, b0, c0, c1, ky, fe, kz, kA, ff, kB, fg, kC, fh, b1, kD int32
	var kE, fi, kF, aX, kG, kH, kI, kJ, b2, b3, b4, kK, kL, kM, b5, b6 int32
	var b7, b8, kN, kO, kP, kQ, kR, kS, aY, kT, kU, kV, fj, kW, c2, kX int32
	var fk, fl, fm, fn, fo, fp, fq, kY, fr, kZ, fs, b9, aZ, a0, a1, a2 int32
	var a3, a4, k0, ca, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, k1, fH, az, a5, fI, fJ, fK, h, fL, c3, fM, c4, c5, k2 int32
	var fN, c6, c7, k3, c8, k4, c9, da, fO, k5, k6, k7, fP, fQ, fR, k8 int32
	var db, dc, dd, de, df, dg, O, dh, k9, fS, a6, a7, a8, H, fT, a9 int32
	var la, lb, lc, ba, i, ld, fU, le, cb, lf, lg, lh, li, lj, cc, lk int32
	var ll, lm, ln, l, di, bb, fV, lo, lp, lq, lr, ls, lt, lu, cd, lv int32
	var aA, lw, lx, fW, fX, fY, bc, bd, ly, dj, fZ, lz, f0, lA, lB, lC int32
	var f1, lD, f2, ce, lE, lF, f3, lG, dk, lH, be, cf, cg, lI, lJ, lK int32
	var dl, dm, dn, do, lL, lM, lN, lO, lP, lQ, ch, lR, lS, lT, f4, lU int32
	var bf, lV, f5, lW, f6, f7, f8, I, P, f9, aB, ga, lX, bg, gb, lY int32
	var lZ, gc, l3, bh, ci, bi, bj, l4, l5, l6, bk, l7, cj, aC, aD, aE int32
	var aF, l8, ck, gd, dp, dq, l9, cl, bl, bm, bn, af, bo, bp, ma, ge int32
	var gf, dr, ds, dt, du, dv, dw, dx, mb, mc, md, gg, gh, gi, gj, gk int32
	var gl, gm, gn, me, mf, dy, mg, gp, gq, gr, mh, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, mi, mj, mk, ml, mm, mn int32
	var d, mo, mp, mq int32
	_ = jU
	e = 0
	gs = m.G1
	if gs == 2 {
		goto A
	}
	g = l0
	bq = l1
	Q = l2
	dz = e
	dA = e
	ag = e
	R = e
	S = e
	T = e
	U = e
	V = e
	aG = e
	W = e
	cm = e
	X = e
	dB = e
	Y = e
	ah = e
B:
	gP = m.G1
	if gP == 2 {
		goto C
	}
	j = e
D:
	gW = m.G1
	if gW == 0 {
		goto E
	}
	aH = dz
	br = dA
	ai = dB
F:
	gY = m.G1
	if gY == 0 {
		goto G
	}
	bs = aH
H:
	gZ = m.G1
	dE = 0
	if base.B2i32(gZ == dE)|base.B2i32(j == dE) != 0 {
		goto I
	}
	dQ = cm
J:
	dR = bs
	dS = br
	f = dQ
K:
	hK = m.G1
	if hK == 0 {
		goto L
	}
	ab = dR
	aK = dS
M:
	hM = m.G1
	if aK != 0 {
		goto N
	}
	dT = 1
O:
	if dT != 0 {
		goto P
	}
	cD = aG
Q:
	ix = m.G1
	if ix == 0 {
		goto R
	}
	aM = aK
S:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(j == 2) != 0 {
		goto T
	}
	aN = cD
U:
	jg = m.G1
	if jg == 0 {
		goto V
	}
	bN = ab
	bO = ag
W:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(j == 3) != 0 {
		goto X
	}
	cK = aM
Y:
	jk = m.G1
	if jk == 0 {
		goto Z
	}
aa:
	eF = bN
	eG = cK
	cL = bO
	D = aN
ab:
	jl = m.G1
	if jl == 0 {
		goto ac
	}
	bP = eF
	cN = eG
	E = ah
ad:
	jn = m.G1
	if jn == 0 {
		goto ae
	}
	eK = R
	ar = Y
af:
	eL = bP
	bQ = cN
	bR = cL
	n = eK
	aO = S
	cO = T
	ac = U
	ad = V
	eM = W
	ae = X
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = m.G1
	if jo == 0 {
		goto ah
	}
	aP = eL
	L = eM
ai:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(j == 4) != 0 {
		goto aj
	}
	k = cO
ak:
	jt = m.G1
	if jt == 0 {
		goto al
	}
am:
	ju = m.G1
	if ju == 0 {
		goto an
	}
	bV = aP
	cQ = bQ
	cR = bR
	N = aO
ao:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(j == 5) != 0 {
		goto ap
	}
	as = bV
aq:
	j7 = m.G1
	if j7 == 0 {
		goto ar
	}
	e2 = as
	aR = ac
	at = ae
as:
	F = e2
	e3 = cQ
	au = cR
	e4 = ad
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = m.G1
	if j8 == 0 {
		goto au
	}
	bX = e3
	bY = e4
av:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(j == 6) != 0 {
		goto aw
	}
	c2 = bX
ax:
	kX = m.G1
	if kX == 0 {
		goto ay
	}
	fk = F
	fl = c2
	fm = au
	fn = N
	fo = aR
	fp = bY
	fq = at
az:
	kY = m.G1
	if kY == 0 {
		goto aA
	}
	fs = fk
aB:
	b9 = fs
	aZ = fl
	a0 = fm
	a1 = fn
	a2 = fo
	a3 = fp
	a4 = fq
d:
	k0 = m.G1
	if k0 == 0 {
		goto aC
	}
	fu = b9
	fv = n
aD:
	fw = fu
	fx = aZ
	fy = a0
	fz = fv
	fA = a1
	fB = k
	fC = a2
	fD = a3
	fE = L
	fF = a4
	fG = ar
aE:
	k1 = m.G1
	if k1 == 0 {
		goto aF
	}
	fH = fz
	az = fE
	a5 = fG
aG:
	fI = fw
	fJ = fx
	fK = fy
	h = fH
	fL = fA
	c3 = fB
	fM = fC
	c4 = fD
	c5 = fF
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = m.G1
	if k2 == 0 {
		goto aI
	}
	de = fI
	df = fJ
	dg = fK
	O = fL
	dh = fM
aJ:
	k9 = m.G1
	if base.B2i32(k9 == 0)&E != 0 {
		cl = de
		bl = df
		bm = dg
		bn = c3
		af = dh
		bo = c4
		bp = c5
		goto e
	}
	fS = de
	a6 = df
	a7 = dg
	a8 = c3
	H = dh
	fT = c4
	a9 = c5
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = m.G1
	if la == 0 {
		goto aL
	}
	ba = fS
	i = fT
aM:
	ld = m.G1
	if ba != 0 {
		goto aN
	}
	fU = 1
aO:
	if fU != 0 {
		goto aP
	}
	f5 = ba
aQ:
	lW = m.G1
	if lW == 0 {
		goto aR
	}
	f7 = f5
	f8 = a7
	I = a9
aS:
	P = f7
	f9 = a6
	aB = f8
	ga = a8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = m.G1
	if lX == 0 {
		goto aU
	}
	bh = P
	ci = f9
	bi = aB
	bj = ga
aV:
	l4 = m.G1
	if base.B2i32(l4 == 0)|base.B2i32(j == 8) != 0 {
		goto aW
	}
	bk = ci
aX:
	l7 = m.G1
	if l7 == 0 {
		goto aY
	}
	cj = bh
	aC = bk
	aD = bi
	aE = bj
	aF = I
f:
	l8 = m.G1
	if l8 == 0 {
		goto aZ
	}
	dp = cj
	dq = H
a0:
	l9 = m.G1
	if l9 == 0 {
		dr = dp
		ds = aC
		dt = aD
		du = aE
		dv = dq
		dw = i
		dx = aF
		goto a1
	}
	cl = dp
	bl = aC
	bm = aD
	bn = aE
	af = dq
	bo = i
	bp = aF
e:
	ma = m.G1
	if ma == 0 {
		goto a2
	}
	gf = cl
a3:
	dr = gf
	ds = bl
	dt = bm
	du = bn
	dv = af
	dw = bo
	dx = bp
a1:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(j == 9) != 0 {
		goto a4
	}
	gg = dr
a5:
	gh = gg
	gi = ds
	gj = dt
	gk = du
	gl = dv
	gm = dw
	gn = dx
a6:
	me = m.G1
	if me == 0 {
		goto a7
	}
m:
	mf = m.G1
	if mf == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 72
	gw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = gx
	bq = gO
	Q = gy
	dz = gz
	dA = gA
	ag = gB
	R = gC
	S = gD
	T = gE
	U = gF
	V = gG
	aG = gL
	W = gH
	cm = gK
	X = gI
	dB = gJ
	Y = gM
	ah = gN
	goto B
a:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = C
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = B
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 72
	m.StepsLeft = b
	return 0
C:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	j = gV
	goto D
E:
	gX = m.G0
	cn = gX - 16
	m.G0 = cn
	aH = cn
	br = base.B2i32(1023 < uint32(g))
	ai = cn
	goto F
G:
	if br != 0 {
		bs = ai + 8
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	dC = (g + 15) & -16
	dD = aH - dC
	m.G0 = dD
	dR = aH
	dS = dC
	f = dD
	goto K
I:
	aj = 0
	g0 = m.G1
	if g0 == 2 {
		goto a9
	}
	co = bs
	aI = g
	cp = aj
	dF = aj
	dG = aj
	bt = aj
	bu = aj
ba:
	hc = m.G1
	if hc == 2 {
		goto bb
	}
	bv = aj
bc:
	hj = m.G1
	if hj == 0 {
		goto bd
	}
	bw = dF
	bx = dG
be:
	hl = m.G1
	if hl == 0 {
		goto bf
	}
	by = co
bg:
	hn = m.G1
	dI = 0
	if base.B2i32(hn == dI)|base.B2i32(bv == dI) != 0 {
		goto bh
	}
bi:
	hp = m.G1
	if hp == 0 {
		goto bj
	}
	aJ = by
bk:
	hq = m.G1
	if hq == 0 {
		goto bl
	}
	bz = bw
bm:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(bv == 1) != 0 {
		goto bn
	}
	ak = bz
bo:
	hu = m.G1
	if hu == 0 {
		goto bp
	}
	cq = bt
	cr = bu
bq:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bv == 2) != 0 {
		goto br
	}
	cs = aJ
bs:
	hz = m.G1
	if hz == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hJ = m.G1
	if hJ == 1 {
		o = bs
		p = br
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aG
		x = W
		y = cm
		z = X
		A = Y
		B = ah
		C = 0
		goto a
	}
	dQ = dP
	goto J
a9:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 28
	g4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	co = g5
	aI = hb
	cp = g6
	dF = g7
	dG = g8
	bt = g9
	bu = ha
	goto ba
g:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = cx
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = cv
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = cw
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 28
	dP = 0
	goto n
bb:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	bv = hi
	goto bc
bd:
	hk = m.G0
	dH = hk - 16
	m.G0 = dH
	bw = base.B2i32(0 <= aI)
	bx = dH
	goto be
bf:
	if bw != 0 {
		aJ = co
		goto bk
	}
	hm = *(*int32)(unsafe.Add(a, _consts[1]))
	by = hm
	goto bg
bh:
	dJ = 0
	m.StepsLeft = b - 1
	Fn3887(m, by, 16963171, dJ)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		ct = by
		cu = bw
		cv = bt
		cw = bu
		cx = dJ
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	dK = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = dK
	bz = dK
	goto bm
bn:
	dL = 0
	m.StepsLeft = b - 1
	hs = Fn4353(m, bz, dL, 32794, 1610612736, dL, 16)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ht = m.G1
	if ht == dM {
		ct = aJ
		cu = bz
		cv = bt
		cw = bu
		cx = dM
		goto g
	}
	ak = hs
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	dN = ak + 12
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(hv)
	dO = ak + 4
	*(*int64)(unsafe.Add(a, uint32(dO))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ak
	cq = dN
	cr = dO
	goto bq
br:
	m.StepsLeft = b - 1
	hx = Fn4485(m, aI)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		ct = aJ
		cu = ak
		cv = cq
		cw = cr
		cx = 2
		goto g
	}
	cs = hx
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(cp)
	m.G0 = bx + 16
	dP = cs
	goto n
L:
	hL = *(*int32)(unsafe.Add(a, _consts[75]))
	ab = hL
	aK = 0
	goto M
N:
	dT = hM
	goto O
P:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(j == 1) != 0 {
		goto bu
	}
	cC = aG
bv:
	iw = m.G1
	if iw == 0 {
		eF = ab
		eG = aK
		cL = ag
		D = cC
		goto ab
	}
	cD = cC
	goto Q
bu:
	bA = 0
	hO = m.G1
	if hO == 2 {
		goto bw
	}
	am = ab
	bB = 8199
	bC = 24
	dU = bA
	dV = bA
	dW = bA
bx:
	hZ = m.G1
	if hZ == 2 {
		goto by
	}
	cy = bA
bz:
	h6 = m.G1
	if h6 == 0 {
		goto bA
	}
	bE = dU
	aL = dV
	cz = dW
bB:
	ib = m.G1
	dZ = 0
	if base.B2i32(ib == dZ)|base.B2i32(cy == dZ) != 0 {
		goto bC
	}
	J = bC
bD:
	ie = m.G1
	ig = m.G1
	if ig != 0 {
		goto bE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if J&3 != 0 {
		cA = am
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an&31 != 26 {
		cA = an
		goto h
	}
	if an&127002 == 53274 {
		cA = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = an & -131078
	d3 = an
	d4 = d1
	d5 = aL
bF:
	ii = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	d6 = d3
	d7 = d4
	d8 = d5
	d9 = base.B2i32(ii&64 == 0)
bG:
	if d9 != 0 {
		goto bH
	}
	ea = 1
bI:
	if ea != 0 {
		goto bJ
	}
bK:
	il = m.G1
	if il == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ei = 1
	iv = m.G1
	if iv == ei {
		o = ab
		p = aK
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aG
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = ei
		goto a
	}
	cC = eh
	goto bv
bw:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 24
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(al)))
	hU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(al)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(al)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = hT
	bB = hY
	bC = hU
	dU = hV
	dV = hW
	dW = hX
	goto bx
p:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = eg
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = cz
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 24
	eh = 0
	goto o
by:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	cy = h5
	goto bz
bA:
	h7 = m.G0
	bD = h7 - 16
	m.G0 = bD
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dX
	dY = 12
	h8 = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+dY)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+328)))
	bE = bD
	aL = ia
	cz = bD + dY
	goto bB
bC:
	d0 = 1
	m.StepsLeft = b - 1
	ic = Fn4354(m, aL, am, bB, d0, bC, cz)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == d0 {
		ec = am
		ed = bB
		ee = bC
		ef = aL
		eg = 0
		goto p
	}
	J = ic
	goto bD
bE:
	d6 = am
	d7 = bB
	d8 = aL
	d9 = am
	goto bG
h:
	bF = int32(uint32(d1-12) >> 2)
	cB = 127
	ih = base.B2i32(uint32(bF) < uint32(cB))
	if uint32(bF) < uint32(cB) {
		goto bM
	}
	d2 = cB
bN:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = d2<<19 | 1610612736
	d3 = cA
	d4 = bF
	d5 = ih
	goto bF
bM:
	d2 = bF
	goto bN
bH:
	ea = ie
	goto bI
bJ:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(cy == 1) != 0 {
		goto bO
	}
bP:
	goto bK
bO:
	m.StepsLeft = b - 1
	Fn4355(m, J)
	a = m.M
	b = m.StepsLeft
	eb = 1
	ik = m.G1
	if ik == eb {
		ec = d6
		ed = d7
		ee = J
		ef = d8
		eg = eb
		goto p
	}
	goto bP
bL:
	m.G0 = bE + 16
	eh = J
	goto o
R:
	ej = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ej
	aM = ej
	goto S
T:
	cE = 0
	iz = m.G1
	if iz == 2 {
		goto bQ
	}
	cF = aM
	bG = ab
	bH = 7
	bI = 24
	ek = cE
	el = cE
bR:
	iK = m.G1
	if iK == 2 {
		goto bS
	}
	cG = cE
bT:
	iR = m.G1
	if iR == 0 {
		goto bU
	}
	bJ = cF
	bK = ek
	cI = el
bV:
	iW = m.G1
	en = 0
	if base.B2i32(iW == en)|base.B2i32(cG == en) != 0 {
		goto bW
	}
	K = bJ
bX:
	iZ = m.G1
	i0 = m.G1
	if i0 != 0 {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if K&3 != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if bL&31 != 26 {
		goto i
	}
	if bL&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bL & -131078
	er = bL
	es = ep
bZ:
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	et = er
	eu = es
	ev = base.B2i32(i2&64 == 0)
b0:
	if ev != 0 {
		goto b1
	}
	ew = 1
b2:
	if ew != 0 {
		goto b3
	}
b4:
	i5 = m.G1
	if i5 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jf = m.G1
	if jf == 1 {
		o = ab
		p = aM
		q = ag
		r = R
		s = S
		t = T
		u = U
		v = V
		w = cD
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = 2
		goto a
	}
	aN = eC
	goto U
bQ:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 24
	iD = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(ap)))
	iF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cF = iE
	bG = iJ
	bH = iF
	bI = iG
	ek = iH
	el = iI
	goto bR
r:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = eB
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ey
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ez
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eA
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = cI
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 24
	eC = 0
	goto q
bS:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	cG = iQ
	goto bT
bU:
	iS = m.G0
	cH = iS - 16
	m.G0 = cH
	em = 12
	iT = *(*int32)(unsafe.Add(a, uint32(cF+28)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT+em)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU+328)))
	bJ = iV
	bK = cH
	cI = cH + em
	goto bV
bW:
	eo = 1
	m.StepsLeft = b - 1
	iX = Fn4354(m, bJ, bG, bH, eo, bI, cI)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == eo {
		ey = bJ
		ez = bH
		eA = bI
		eB = 0
		goto r
	}
	K = iX
	goto bX
bY:
	et = bH
	eu = bI
	ev = bG
	goto b0
i:
	bM = int32(uint32(ep-12) >> 2)
	cJ = 127
	i1 = base.B2i32(uint32(bM) < uint32(cJ))
	if uint32(bM) < uint32(cJ) {
		goto b6
	}
	eq = cJ
b7:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = eq<<19 | 1610612736
	er = i1
	es = bM
	goto bZ
b6:
	eq = bM
	goto b7
b1:
	ew = iZ
	goto b2
b3:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(cG == 1) != 0 {
		goto b8
	}
b9:
	goto b4
b8:
	m.StepsLeft = b - 1
	Fn4355(m, K)
	a = m.M
	b = m.StepsLeft
	ex = 1
	i4 = m.G1
	if i4 == ex {
		ey = K
		ez = et
		eA = eu
		eB = ex
		goto r
	}
	goto b9
b5:
	m.G0 = bK + 16
	eC = K
	goto q
V:
	eD = aN + 20
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = aN + 12
	*(*int64)(unsafe.Add(a, uint32(eE))) = 0
	bN = eD
	bO = eE
	goto W
X:
	m.StepsLeft = b - 1
	ji = Fn4430(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		o = bN
		p = aM
		q = bO
		r = R
		s = S
		t = T
		u = U
		v = V
		w = aN
		x = W
		y = f
		z = X
		A = Y
		B = ah
		C = 3
		goto a
	}
	cK = ji
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	*(*int32)(unsafe.Add(a, uint32(bN))) = cK
	goto aa
ac:
	cM = 0
	eH = *(*int32)(unsafe.Add(a, uint32(Q)))
	eI = base.B2i32(eH&8192 == cM)
	if eI == cM {
		goto ca
	}
	jm = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	eJ = jm
cb:
	bP = eJ
	cN = eI
	E = base.B2i32(g <= cM)
	goto ad
ca:
	eJ = int32(uint32(eH)>>15) & 127
	goto cb
ae:
	if E != 0 {
		fw = bP
		fx = cN
		fy = cL
		fz = R
		fA = S
		fB = T
		fC = U
		fD = V
		fE = W
		fF = X
		fG = Y
		goto aE
	}
	eK = 0
	ar = base.B2i32(bP < 17)
	goto af
ah:
	eN = n<<2 + bq
	jp = *(*int32)(unsafe.Add(a, uint32(eN)))
	aP = jp
	L = eN
	goto ai
aj:
	m.StepsLeft = b - 1
	jr = Fn5985(m, aP, 7, 16781361, 3361)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		o = aP
		p = bQ
		q = bR
		r = n
		s = aO
		t = cO
		u = ac
		v = ad
		w = D
		x = L
		y = f
		z = ae
		A = ar
		B = E
		C = 4
		goto a
	}
	k = jr
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	goto am
an:
	if ar != 0 {
		fk = aP
		fl = bQ
		fm = bR
		fn = aO
		fo = ac
		fp = ad
		fq = ae
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS&8192 == 0 {
		goto cc
	}
	bU = bS & 4161536
	eP = base.B2i32(524288 < uint32(bU))
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(eP)
	eQ = base.B2i32(uint32(bU) < 524289)
	if uint32(bU) < 524289 {
		b9 = bS
		aZ = eQ
		a0 = bU
		a1 = eP
		a2 = ac
		a3 = ad
		a4 = ae
		goto d
	}
	eR = int32(uint32(bS)>>15) & 127
	eS = eQ
cd:
	bV = eR
	cQ = eS
	cR = 0
	N = k + 12
	goto ao
cc:
	cP = n + f
	bT = *(*int32)(unsafe.Add(a, uint32(k+12)))
	eO = base.B2i32(16 < bT)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(eO)
	if 16 < bT {
		eR = bT
		eS = cP
		goto cd
	}
	b9 = bT
	aZ = cP
	a0 = eO
	a1 = aO
	a2 = ac
	a3 = ad
	a4 = ae
	goto d
ap:
	cS = 0
	jw = m.G1
	if jw == 2 {
		goto ce
	}
	cU = bV
	eT = cS
	cV = cS
cf:
	jE = m.G1
	if jE == 2 {
		goto cg
	}
	cW = cS
ch:
	jL = m.G1
	if jL == 0 {
		goto ci
	}
	bW = eT
cj:
	jN = m.G1
	eU = 0
	if base.B2i32(jN == eU)|base.B2i32(cW == eU) != 0 {
		goto ck
	}
	aQ = bW
cl:
	jQ = m.G1
	if jQ == 0 {
		goto cm
	}
	cX = cV
cn:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(cW == 1) != 0 {
		goto co
	}
cp:
	jW = m.G1
	if jW == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j6 = m.G1
	if j6 == 1 {
		o = bV
		p = cQ
		q = cR
		r = n
		s = N
		t = k
		u = ac
		v = ad
		w = D
		x = L
		y = f
		z = ae
		A = ar
		B = E
		C = 5
		goto a
	}
	as = e1
	goto aq
ce:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 12
	jA = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(cT)))
	jC = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = jB
	eT = jD
	cV = jC
	goto cf
t:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = e0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cU
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = eY
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = eZ
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 12
	e1 = 0
	goto s
cg:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	cW = jK
	goto ch
ci:
	jM = *(*int32)(unsafe.Add(a, _consts[77]))
	bW = jM
	goto cj
ck:
	m.StepsLeft = b - 1
	jO = Fn4367(m, bW, 24, 18072396)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		eY = bW
		eZ = cV
		e0 = 0
		goto t
	}
	aQ = jO
	goto cl
cm:
	eV = aQ + 20
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if jR&1 != 0 {
		goto cr
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = jS
cs:
	cX = eW
	goto cn
cr:
	eW = eV
	goto cs
co:
	m.StepsLeft = b - 1
	jU = Fn7382(m, cX, 18072468, cU)
	a = m.M
	b = m.StepsLeft
	eX = 1
	jV = m.G1
	if jV == eX {
		eY = aQ
		eZ = cX
		e0 = eX
		goto t
	}
	goto cp
cq:
	e1 = aQ
	goto s
ar:
	if as == 0 {
		goto u
	}
	if as&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 0
u:
	e2 = 0
	aR = k + 20
	at = as
	goto as
au:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS&8192 == 0 {
		goto ct
	}
	e6 = base.B2i32(uint32(F) < uint32(int32(uint32(aS)>>15)&127))
	if uint32(F) < uint32(int32(uint32(aS)>>15)&127) {
		e9 = N
		fa = e6
		goto v
	}
	e7 = N
	e8 = e6
cu:
	*(*int32)(unsafe.Add(a, uint32(L))) = at
	b9 = F
	aZ = e7
	a0 = au
	a1 = N
	a2 = aR
	a3 = e8
	a4 = at
	goto d
v:
	kb = *(*int32)(unsafe.Add(a, uint32(e9+au)))
	bX = kb
	bY = fa
	goto av
ct:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	j9 = base.B2i32(e5 <= F)
	if e5 <= F {
		e7 = j9
		e8 = aS
		goto cu
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	e9 = ka
	fa = aS
	goto v
aw:
	bZ = 0
	kd = m.G1
	if kd == 2 {
		goto cv
	}
	G = at
	av = bX
	aU = bZ
	fb = bZ
	aV = bZ
cw:
	kn = m.G1
	if kn == 2 {
		goto cx
	}
	aW = bZ
cy:
	ku = m.G1
	if ku != 0 {
		goto cz
	}
	aw = base.B2i32(G == 0)
cA:
	kv = m.G1
	if kv == 0 {
		goto cB
	}
	cZ = aU
	ax = aw
	ay = aV
cC:
	kx = m.G1
	if kx == 0 {
		goto cD
	}
	c1 = cZ
cE:
	ky = m.G1
	fe = 0
	if base.B2i32(ky == fe)|base.B2i32(aW == fe) != 0 {
		goto cF
	}
cG:
	kA = m.G1
	if kA == 0 {
		goto cH
	}
	ff = c1
cI:
	kB = m.G1
	if kB == 0 {
		goto cJ
	}
	b1 = ff
cK:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(aW == 1) != 0 {
		goto cL
	}
	aX = b1
cM:
	kG = m.G1
	if kG == 0 {
		goto cN
	}
cO:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(aW == 2) != 0 {
		goto cP
	}
b:
	kJ = m.G1
	if kJ == 0 {
		goto cQ
	}
	b2 = aX
	b3 = ax
	b4 = ay
j:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(aW == 3) != 0 {
		goto cR
	}
cS:
	kM = m.G1
	if kM == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kW = m.G1
	if kW == 1 {
		o = F
		p = bX
		q = au
		r = n
		s = N
		t = k
		u = aR
		v = bY
		w = D
		x = L
		y = f
		z = at
		A = ar
		B = E
		C = 6
		goto a
	}
	c2 = fj
	goto ax
cv:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 20
	kh = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(aT)))
	kj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	km = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	G = ki
	av = km
	aU = kj
	fb = kk
	aV = kl
	goto cw
c:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = b8
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = G
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = b7
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 20
	fj = 0
	goto w
cx:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 4
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	aW = kt
	goto cy
cz:
	aw = fb
	goto cA
cB:
	if aw != 0 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	if G&3 != 0 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	kw = *(*int32)(unsafe.Add(a, uint32(G)))
	if kw&31 != 12 {
		b2 = aU
		b3 = aw
		b4 = aV
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fd = fc & -2
	cZ = fd
	ax = fd
	ay = fc
	goto cC
cD:
	b0 = cZ
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 18072396 {
		ff = b0
		goto cI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b0+52)))
	if c0 != 0 {
		b0 = c0
		goto cU
	}
	c1 = c0
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3913(m, ax, 18072396)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		b5 = c1
		b6 = ax
		b7 = ay
		b8 = 0
		goto c
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	fg = G + 20
	if ay&1 != 0 {
		goto cV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = kC
cW:
	b1 = fh
	goto cK
cV:
	fh = fg
	goto cW
cL:
	m.StepsLeft = b - 1
	kE = Fn7390(m, b1, av)
	a = m.M
	b = m.StepsLeft
	fi = 1
	kF = m.G1
	if kF == fi {
		b5 = b1
		b6 = ax
		b7 = ay
		b8 = fi
		goto c
	}
	aX = kE
	goto cM
cN:
	if aX != 0 {
		goto b
	}
	if av == 0 {
		goto b
	}
	if av&3 != 0 {
		goto b
	}
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn4361(m, G, av)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		b5 = aX
		b6 = ax
		b7 = ay
		b8 = 2
		goto c
	}
	goto b
cQ:
	fj = base.B2i32(aX == 0)
	goto w
cR:
	m.StepsLeft = b - 1
	Fn3914(m, G, 16796180)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		b5 = b2
		b6 = b3
		b7 = b4
		b8 = 3
		goto c
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	F = F + 1
	e3 = c2
	au = au + 4
	e4 = bY
	goto at
aA:
	fr = n + f
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(kZ)
	fs = fr
	goto aB
aC:
	ca = n + 1
	ft = base.B2i32(ca != g)
	if ca != g {
		eL = ft
		bQ = aZ
		bR = a0
		n = ca
		aO = a1
		cO = k
		ac = a2
		ad = a3
		eM = L
		ae = a4
		goto ag
	}
	fu = ft
	fv = ca
	goto aD
aF:
	fH = 0
	az = Q + 12
	a5 = Q + 20
	goto aG
aI:
	fN = *(*int32)(unsafe.Add(a, uint32(Q)))
	c6 = fN & 8192
	if c6 == 0 {
		goto cX
	}
	c8 = int32(uint32(fN)>>15) & 127
	k4 = base.B2i32(c8 <= h)
	if c8 <= h {
		goto m
	}
	c9 = c8
	da = k4
cY:
	fO = 2
	k5 = base.B2i32(c9 == 0)
	if c9 == 0 {
		db = k5
		dc = da
		dd = fO
		goto x
	}
	k6 = base.B2i32(h < 0)
	if h < 0 {
		db = k6
		dc = da
		dd = fO
		goto x
	}
	if c6 != 0 {
		goto cZ
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	fP = k7
c0:
	fQ = h << 2
	fR = fP + fQ
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	db = fR
	dc = fQ
	dd = k8
x:
	de = db
	df = dc
	dg = c6
	O = dd
	dh = 0
	goto aJ
cX:
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	k3 = base.B2i32(h < c7)
	if h < c7 {
		c9 = c7
		da = k3
		goto cY
	}
	goto m
cZ:
	fP = az
	goto c0
aL:
	lb = *(*int32)(unsafe.Add(a, uint32(H<<2+bq)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(H+f))))
	ba = base.B2i32(lc != 1)
	i = lb
	goto aM
aN:
	fU = ld
	goto aO
aP:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(j == 7) != 0 {
		goto c1
	}
	bf = ba
c2:
	lV = m.G1
	if lV == 0 {
		goto c3
	}
	f5 = bf
	goto aQ
c1:
	cb = 0
	lf = m.G1
	if lf == 2 {
		goto c4
	}
	l = i
	di = O
	bb = cb
	fV = cb
c5:
	lo = m.G1
	if lo == 2 {
		goto c6
	}
	cd = cb
c7:
	lv = m.G1
	if lv != 0 {
		goto c8
	}
	aA = base.B2i32(l == 0)
c9:
	lw = m.G1
	if lw == 0 {
		goto da
	}
	fY = cb
	bc = bb
	bd = aA
db:
	ly = m.G1
	if ly == 0 {
		goto dc
	}
dd:
	lz = m.G1
	f0 = 0
	if base.B2i32(lz == f0)|base.B2i32(cd == f0) != 0 {
		goto de
	}
df:
	lB = m.G1
	if lB == 0 {
		goto dg
	}
dh:
	lC = m.G1
	if lC == 0 {
		goto di
	}
	ce = l
dj:
	lE = m.G1
	if base.B2i32(lE == 0)|base.B2i32(cd == 1) != 0 {
		goto dk
	}
	dk = ce
dl:
	lH = m.G1
	if lH == 0 {
		goto dm
	}
	be = dk
	cf = bc
	cg = bd
k:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(cd == 2) != 0 {
		goto dn
	}
do:
	lK = m.G1
	if lK == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lU = m.G1
	if lU == 1 {
		o = ba
		p = a6
		q = a7
		r = h
		s = O
		t = a8
		u = H
		v = i
		w = D
		x = az
		y = f
		z = a9
		A = a5
		B = E
		C = 7
		goto a
	}
	bf = f4
	goto c2
c4:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 16
	lj = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(cc)))
	ll = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	l = lk
	di = ll
	bb = ln
	fV = lm
	goto c5
l:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = do
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	lQ = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = dl
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = dm
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 16
	f4 = 0
	goto y
c6:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 4
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	cd = lu
	goto c7
c8:
	aA = fV
	goto c9
da:
	if aA != 0 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	if l&3 != 0 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	if lx&31 != 12 {
		be = l
		cf = bb
		cg = aA
		goto k
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l+16)))
	fX = fW & -2
	fY = fX
	bc = fW
	bd = fX
	goto db
dc:
	dj = fY
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dj == 18072396 {
		goto dh
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(dj+52)))
	if fZ != 0 {
		dj = fZ
		goto dq
	}
	goto dd
de:
	m.StepsLeft = b - 1
	Fn3913(m, bd, 18072396)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		dl = l
		dm = bc
		dn = bd
		do = 0
		goto l
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	f1 = l + 20
	if bc&1 != 0 {
		goto dr
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = lD
ds:
	ce = f2
	goto dj
dr:
	f2 = f1
	goto ds
dk:
	m.StepsLeft = b - 1
	lF = Fn7388(m, ce, di)
	a = m.M
	b = m.StepsLeft
	f3 = 1
	lG = m.G1
	if lG == f3 {
		dl = ce
		dm = bc
		dn = bd
		do = f3
		goto l
	}
	dk = lF
	goto dl
dm:
	f4 = base.B2i32(dk != 0)
	goto y
dn:
	m.StepsLeft = b - 1
	Fn3914(m, be, 16796180)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		dl = be
		dm = cf
		dn = cg
		do = 2
		goto l
	}
	goto do
dp:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	if bf != 0 {
		cl = bf
		bl = a6
		bm = a7
		bn = a8
		af = H
		bo = i
		bp = a9
		goto e
	}
	cj = bf
	aC = a6
	aD = a7
	aE = a8
	aF = a9
	goto f
aR:
	f6 = 0
	f7 = f6
	f8 = f6
	I = i + 12
	goto aS
aU:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&8192 == 0 {
		goto dt
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(P) {
		cj = P
		aC = I
		aD = aB
		aE = bg
		aF = I
		goto f
	}
	gc = I
du:
	l3 = *(*int32)(unsafe.Add(a, uint32(gc+aB)))
	bh = P + 1
	ci = l3
	bi = aB + 4
	bj = bg
	goto aV
dt:
	gb = *(*int32)(unsafe.Add(a, uint32(I)))
	lY = base.B2i32(gb <= P)
	if gb <= P {
		cj = P
		aC = lY
		aD = aB
		aE = bg
		aF = I
		goto f
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	gc = lZ
	goto du
aW:
	m.StepsLeft = b - 1
	l5 = Fn3033(m, O, ci)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		o = bh
		p = ci
		q = bi
		r = h
		s = O
		t = bj
		u = H
		v = i
		w = D
		x = az
		y = f
		z = I
		A = a5
		B = E
		C = 8
		goto a
	}
	bk = l5
	goto aX
aY:
	if bk != 0 {
		cl = bh
		bl = bk
		bm = bi
		bn = bj
		af = H
		bo = i
		bp = I
		goto e
	}
	P = bh
	f9 = bk
	aB = bi
	ga = bj
	goto aT
aZ:
	ck = H + 1
	gd = base.B2i32(ck != g)
	if ck != g {
		fS = gd
		a6 = aC
		a7 = aD
		a8 = aE
		H = ck
		fT = i
		a9 = aF
		goto aK
	}
	dp = gd
	dq = ck
	goto a0
a2:
	ge = base.B2i32(g != af)
	if g != af {
		gh = ge
		gi = bl
		gj = bm
		gk = bn
		gl = af
		gm = bo
		gn = bp
		goto a6
	}
	gf = ge
	goto a3
a4:
	m.StepsLeft = b - 1
	mc = Fn2972(m, D, O)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		o = dr
		p = ds
		q = dt
		r = h
		s = O
		t = du
		u = dv
		v = dw
		w = D
		x = az
		y = f
		z = dx
		A = a5
		B = E
		C = 9
		goto a
	}
	gg = mc
	goto a5
a7:
	fI = gh
	fJ = gi
	fK = gj
	h = h + 1
	fL = O
	c3 = gk
	fM = gl
	c4 = gm
	c5 = gn
	goto aH
a8:
	dy = ai + 8
	mg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if mg == 0 {
		goto z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(dy)))
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = gq
	if gp == gq {
		goto z
	}
	gr = gp + 4
	mh = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int64)(unsafe.Add(a, uint32(gr))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, mh)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = ai + 16
	m.StepsLeft = b
	return D
}
func Fn3312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dg, dh, di, dj, dk, x, dl, dm, dn, do, dp, dq, dr, d, bE int32
	var ak, bF, O, P, bG, ds, dt, du, dv, dw, dx, dy, e, dz, dA, bH int32
	var bI, dB, dC, Q, al, y, dD, bJ, bK, dE, dF, c, dG, am, dH, dI int32
	var dJ, dK, dL, a5, dM, dN, dO, z, a6, a7, dP, dQ, dR, dS, dT, dU int32
	var dV, a8, dW, bL, dX, dY, A, dZ, a9, d0, ba, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, an, bU, d1, bb, d2, d3, bV, d4, d5, bW, bX, bY, bZ int32
	var d6, d7, d8, d9, ea, eb, bc, ec, ed, ee, b0, b1, ef, ao, eg, b2 int32
	var bd, eh, ei, ej, b3, be, b4, bf, b5, b6, b7, ap, bg, aq, n, ek int32
	var el, bh, bi, em, en, ar, eo, b8, b9, ca, as, o, t, ep, cb, cc int32
	var cd, bj, eq, er, es, ce, at, et, eu, ev, au, ew, cf, ex, ey, ez int32
	var cg, B, av, eA, ch, ci, eB, cj, ck, aw, bk, eC, eD, eE, cl, q int32
	var R, eF, eG, bl, bm, eH, eI, S, C, u, eJ, eK, ax, eL, bn, cm int32
	var bo, eM, bp, eN, eO, eP, eQ, eR, cn, eS, eT, co, cp, eU, eV, eW int32
	var eX, eY, eZ, e0, cq, e1, e2, cr, e3, ay, az, e4, e5, cs, aA, e6 int32
	var ct, e7, e8, cu, bq, e9, fa, fb, fc, fd, fe, ff, cv, fg, fh, fi int32
	var cw, fj, r, fk, fl, cx, fm, cy, F, aB, fn, aC, fo, fp, aD, T int32
	var U, fq, fr, fs, aE, ft, cz, fu, cA, cB, G, aF, aG, aH, cC, fv int32
	var cD, br, bs, V, W, aI, fw, cE, cF, X, aJ, aK, fx, bt, cG, p int32
	var cH, cI, aL, H, fy, aM, cJ, aN, aO, fz, bu, bv, cK, cL, bw, I int32
	var fA, bx, fB, fC, fD, fE, fF, cM, fG, fH, cN, cO, fI, fJ, fK, fL int32
	var fM, fN, fO, cP, fP, fQ, cQ, fR, aP, aQ, fS, fT, cR, aR, fU, cS int32
	var fV, fW, cT, by, fX, fY, fZ, f0, f1, f2, f3, cU, f4, f5, f6, cV int32
	var f7, s, f8, f9, cW, ga, cX, J, aS, gb, aT, gc, gd, aU, Y, Z int32
	var ge, gf, gg, aV, gh, gi, cY, K, aW, aX, aY, cZ, gj, c0, bz, aZ int32
	var aa, ab, a0, gk, D, bA, c1, c2, c3, c4, ac, L, ad, ae, af, gl int32
	var c5, v, c6, ag, ah, ai, gm, N, gn, gp, bB, gq, gr, gs, bC, gt int32
	var c7, c8, c9, da, db, gu, gv, dc, a1, aj, a2, a3, a4, gw, dd, gx int32
	var gy, de, gz, gA, bD, gB, gC, gD, f, g, h, i, j, k, l, gE int32
	var gF, gG, gH, gI, gJ, E, gK, gL, gM int32
	var df, gN int64
	w = 0
	dg = m.G1
	if dg == 2 {
		goto v
	}
	d = l0
	bE = w
	ak = w
	bF = w
	O = w
	P = w
	bG = w
w:
	ds = m.G1
	if ds == 2 {
		goto x
	}
	e = w
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	Q = bE
	al = bF
	y = bG
A:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(e == bJ) != 0 {
		goto B
	}
	c = al
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ao = Q
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	bd = ak
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	ap = ao
	bg = bd
	aq = O
	n = P
K:
	ek = m.G1
	if ek == 0 {
		goto L
	}
	bi = ap
M:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	ar = bi
c:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	as = ar
	o = bg
	t = aq
Q:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	bj = as
S:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	es = m.G1
	if es == 0 {
		goto V
	}
	at = bj
W:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	ev = m.G1
	if ev == 0 {
		S = at
		C = o
		u = t
		goto b
	}
	au = at
Z:
	ew = m.G1
	if au != 0 {
		goto aa
	}
	cf = 1
ab:
	if cf != 0 {
		goto ac
	}
ad:
	ez = m.G1
	if ez == 0 {
		goto ae
	}
	B = au
	av = t
af:
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	bk = av
ah:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ai
	}
	cl = B
aj:
	q = cl
	R = bk
ak:
	eF = m.G1
	if eF == 0 {
		goto al
	}
	bm = o
am:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	S = q
	C = bm
	u = R
b:
	eJ = m.G1
	if eJ == 0 {
		goto ap
	}
	ax = S
aq:
	eL = m.G1
	if eL == 0 {
		goto ar
	}
	bo = ax
as:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	r = C
au:
	fk = m.G1
	if fk == 0 {
		goto av
	}
	F = bo
	aB = u
aw:
	fn = m.G1
	if fn == 0 {
		goto ax
	}
	aD = r
	T = aB
	U = n
ay:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 10) != 0 {
		goto az
	}
	aE = aD
aA:
	ft = m.G1
	if ft == 0 {
		goto aB
	}
	cA = F
	cB = aE
aC:
	G = cA
	aF = cB
	aG = T
	aH = U
d:
	if G != 0 {
		goto aD
	}
	cC = d + 16
aE:
	fv = m.G1
	if fv != 0 {
		goto aF
	}
	cD = cC
aG:
	br = G
	bs = aF
	V = aG
	W = aH
	aI = cD
i:
	fw = m.G1
	if fw == 0 {
		goto aH
	}
	X = aI
	aJ = br
	aK = bs
aI:
	fx = m.G1
	if fx == 0 {
		goto aJ
	}
	cG = aK
aK:
	p = X
	cH = aJ
	cI = cG
	aL = V
	H = W
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto aM
	}
	aN = cH
	aO = cI
aN:
	fz = m.G1
	if fz == 0 {
		goto aO
	}
	bw = aN
	I = aL
aP:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 11) != 0 {
		goto aQ
	}
	s = aO
aR:
	f8 = m.G1
	if f8 == 0 {
		goto aS
	}
	J = bw
	aS = H
aT:
	gb = m.G1
	if gb == 0 {
		goto aU
	}
	aU = s
	Y = I
	Z = aS
aV:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(e == 12) != 0 {
		goto aW
	}
	aV = aU
aX:
	gh = m.G1
	if gh == 0 {
		goto aY
	}
	cY = J
aZ:
	K = cY
	aW = aV
	aX = Y
	aY = Z
e:
	if K != 0 {
		goto a0
	}
	cZ = p + 16
a1:
	gj = m.G1
	if gj != 0 {
		goto a2
	}
	c0 = cZ
a3:
	bz = K
	aZ = aW
	aa = aX
	ab = aY
	a0 = c0
j:
	gk = m.G1
	if gk == 0 {
		goto a4
	}
	c2 = a0
	c3 = bz
	c4 = aZ
a5:
	ac = c2
	L = c3
	ad = c4
	ae = aa
	af = ab
f:
	gl = m.G1
	if L != 0 {
		goto a6
	}
	c5 = 1
a7:
	if c5 == 0 {
		c7 = ac
		c8 = L
		c9 = ad
		da = ae
		db = af
		goto a8
	}
	v = ac
	c6 = L
	ag = ad
	ah = ae
	ai = af
a9:
	gm = m.G1
	if gm == 0 {
		goto ba
	}
	bB = c6
bb:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 13) != 0 {
		goto bc
	}
	bC = bB
bd:
	gt = m.G1
	if gt == 0 {
		a1 = v
		aj = bC
		a2 = ag
		a3 = ah
		a4 = ai
		goto k
	}
	c7 = v
	c8 = bC
	c9 = ag
	da = ah
	db = ai
a8:
	gu = m.G1
	if gu == 0 {
		goto be
	}
	dc = c8
bf:
	a1 = c7
	aj = dc
	a2 = c9
	a3 = da
	a4 = db
k:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(e == 14) != 0 {
		goto bg
	}
	de = a1
bh:
	gz = m.G1
	if gz == 0 {
		goto bi
	}
	bD = de
bj:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 15) != 0 {
		goto bk
	}
bl:
	gD = m.G1
	if gD == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 28
	dk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	do = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = dl
	bE = dm
	ak = dr
	bF = dn
	O = do
	P = dp
	bG = dq
	goto w
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = l
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = y
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 28
	m.StepsLeft = b
	return 0
x:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	e = dy
	goto y
z:
	dA = m.G0
	bH = 16
	bI = dA - bH
	m.G0 = bI
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = dC
	al = int32(uint32(dB&65536) >> (uint(bH) % 32))
	y = bI
	goto A
B:
	bK = 0
	m.StepsLeft = b - 1
	dE = Fn3299(m, 2, Q, al, bK)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = d
		g = Q
		h = ak
		i = al
		j = O
		k = P
		l = bK
		goto a
	}
	c = dE
	goto C
D:
	am = 0
	dH = m.G1
	if dH == 2 {
		goto bn
	}
	z = am
	a6 = am
	a7 = am
bo:
	dP = m.G1
	if dP == 2 {
		goto bp
	}
	a8 = am
bq:
	dW = m.G1
	bL = 0
	if base.B2i32(dW == bL)|base.B2i32(a8 == bL) != 0 {
		goto br
	}
	A = a7
bs:
	dZ = m.G1
	if dZ == 0 {
		goto bt
	}
	a9 = a6
bu:
	d0 = m.G1
	if d0 == 0 {
		goto bv
	}
	an = z
	bU = a9
bw:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(a8 == 1) != 0 {
		goto bx
	}
	bV = an
by:
	d4 = m.G1
	if d4 == 0 {
		goto bz
	}
l:
	d5 = m.G1
	if d5 == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b1 = 1
	ef = m.G1
	if ef == b1 {
		f = d
		g = Q
		h = ak
		i = c
		j = O
		k = P
		l = b1
		goto a
	}
	ao = b0
	goto E
bn:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(a5)))
	dN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	z = dM
	a6 = dN
	a7 = dO
	goto bo
n:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bZ
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bW
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bY
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	b0 = 0
	goto m
bp:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a8 = dV
	goto bq
br:
	m.StepsLeft = b - 1
	dX = Fn4485(m, 16)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bW = z
		bX = a6
		bY = a7
		bZ = 0
		goto n
	}
	A = dX
	goto bs
bt:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(A))) = df
	a9 = base.B2i32(z <= 0)
	goto bu
bv:
	if a9 != 0 {
		goto l
	}
	ba = 2
	bM = 3
	bN = int32(uint32(z) >> (uint(bM) % 32))
	bO = bN | int32(uint32(int32(uint32(z)>>(uint(ba)%32))|z|bN)>>(uint(ba)%32))
	bP = 4
	bQ = bO | int32(uint32(bO)>>(uint(bP)%32))
	bR = bQ | int32(uint32(bQ)>>8)
	bS = int32(uint32(bR) >> 16)
	bT = (bR|bS)<<(uint(ba)%32) + bP
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	an = bT << (uint(bM) % 32)
	bU = bS
	goto bw
bx:
	bb = 1
	m.StepsLeft = b - 1
	d2 = Fn4369(m, bb, an)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bb {
		bW = an
		bX = bU
		bY = A
		bZ = bb
		goto n
	}
	bV = d2
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bV
	goto l
bA:
	b0 = A
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 10
	b2 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao
	bd = b2
	goto G
H:
	m.StepsLeft = b - 1
	Fn3298(m, c)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		f = d
		g = ao
		h = bd
		i = c
		j = O
		k = P
		l = 2
		goto a
	}
	goto I
J:
	b3 = c & 3
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if c == 0 {
		bf = be
		goto o
	}
	if b3 != 0 {
		bf = be
		goto o
	}
	b4 = be | 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	bf = b4
o:
	b5 = 80
	b6 = c + b5
	b7 = d + b5
	gN = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = gN
	ap = base.B2i32(bf&8223 != 8194)
	bg = b6
	aq = b3
	n = b7
	goto K
L:
	if ap != 0 {
		ar = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	el = base.B2i32(d == 0)
	if d == 0 {
		ar = el
		goto c
	}
	bh = d & 3
	if bh != 0 {
		ar = bh
		goto c
	}
	bi = bh
	goto M
N:
	m.StepsLeft = b - 1
	Fn4361(m, c, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		f = d
		g = bi
		h = bg
		i = c
		j = aq
		k = n
		l = 3
		goto a
	}
	goto O
P:
	b8 = d + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = c
	ca = 0
	as = base.B2i32(c == ca) | base.B2i32(aq != ca)
	o = b9
	t = base.B2i32(d != b9)
	goto Q
R:
	if t != 0 {
		au = as
		goto Z
	}
	cb = 0
	cc = base.B2i32(as == cb)
	if cc != cb {
		bj = cc
		goto S
	}
	cd = c + 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = c
	S = cd
	C = o
	u = t
	goto b
T:
	m.StepsLeft = b - 1
	Fn4361(m, d, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		f = d
		g = bj
		h = o
		i = c
		j = t
		k = n
		l = 4
		goto a
	}
	goto U
V:
	ce = c + 4
	*(*int32)(unsafe.Add(a, uint32(ce))) = c
	at = ce
	goto W
X:
	m.StepsLeft = b - 1
	Fn4361(m, c, c)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		f = d
		g = at
		h = o
		i = c
		j = t
		k = n
		l = 5
		goto a
	}
	goto Y
aa:
	cf = ew
	goto ab
ac:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 6) != 0 {
		goto bB
	}
bC:
	goto ad
bB:
	m.StepsLeft = b - 1
	Fn4361(m, d, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = d
		g = au
		h = o
		i = c
		j = t
		k = n
		l = 6
		goto a
	}
	goto bC
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	B = cg
	av = base.B2i32(cg == 0)
	goto af
ag:
	if av != 0 {
		aw = av
		goto g
	}
	ch = B & 3
	if ch != 0 {
		aw = ch
		goto g
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	eB = base.B2i32(ci&32 == 0)
	if ci&32 == 0 {
		aw = eB
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(B+68)))
	ck = base.B2i32(cj == o)
	if cj == o {
		q = B
		R = ck
		goto ak
	}
	aw = ck
g:
	bk = aw
	goto ah
ai:
	m.StepsLeft = b - 1
	eD = Fn3312(m, o)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = d
		g = B
		h = o
		i = c
		j = bk
		k = n
		l = 7
		goto a
	}
	cl = eD
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	eG = base.B2i32(q == 0)
	if q == 0 {
		S = q
		C = eG
		u = R
		goto b
	}
	bl = q & 3
	if bl != 0 {
		S = q
		C = bl
		u = R
		goto b
	}
	bm = bl
	goto am
an:
	m.StepsLeft = b - 1
	Fn4361(m, c, q)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		f = d
		g = q
		h = bm
		i = c
		j = R
		k = n
		l = 8
		goto a
	}
	goto ao
ap:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ax = base.B2i32(eK&1 == 0)
	goto aq
ar:
	if ax == 0 {
		goto bD
	}
	cm = ax
bE:
	br = cm
	bs = C
	V = u
	W = n
	aI = d + 16
	goto i
bF:
	bo = bn
	goto as
bD:
	bn = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bn != 0 {
		goto bF
	}
	cm = bn
	goto bE
at:
	bp = 0
	eN = m.G1
	if eN == 2 {
		goto bG
	}
	co = bp
	cp = bp
bH:
	eU = m.G1
	if eU == 2 {
		goto bI
	}
	cq = bp
bJ:
	e1 = m.G1
	if e1 == 0 {
		goto bK
	}
	ay = co
	az = cp
bL:
	e4 = m.G1
	if e4 == 0 {
		goto bM
	}
	aA = ay
bN:
	e6 = m.G1
	ct = 0
	if base.B2i32(e6 == ct)|base.B2i32(cq == ct) != 0 {
		goto bO
	}
	cu = aA
bP:
	bq = cu
p:
	e9 = m.G1
	if e9 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fj = m.G1
	if fj == 1 {
		f = d
		g = bo
		h = C
		i = c
		j = u
		k = n
		l = 9
		goto a
	}
	r = cw
	goto au
bG:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cn)))
	eT = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = eS
	cp = eT
	goto bH
bR:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aA
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	cw = 0
	goto q
bI:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cq = e0
	goto bJ
bK:
	e2 = m.G0
	cr = e2 - 16
	m.G0 = cr
	e3 = *(*int32)(unsafe.Add(a, _consts[79]))
	ay = e3
	az = cr
	goto bL
bM:
	if ay == 0 {
		goto bS
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[80]))
	if e5 == 0 {
		bq = ay
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cs
	aA = cs
	goto bN
bS:
	bq = 18712896
	goto p
bO:
	m.StepsLeft = b - 1
	e7 = Fn8755(m, aA)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bR
	}
	cu = e7
	goto bP
bQ:
	m.G0 = az + 16
	cw = bq
	goto q
av:
	if r == 0 {
		goto r
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(r+72))))
	if fl != 0 {
		goto r
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r+73))))
	if cx == 0 {
		br = cx
		bs = r
		V = u
		W = n
		aI = d + 16
		goto i
	}
r:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cy = 0
	F = cy
	aB = base.B2i32(fm&1 == cy)
	goto aw
ax:
	if aB != 0 {
		G = F
		aF = r
		aG = aB
		aH = n
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+96)))
	fo = base.B2i32(aC == 0)
	if aC == 0 {
		G = F
		aF = r
		aG = aC
		aH = fo
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = fp
	T = aC
	U = y + 8
	goto ay
az:
	m.StepsLeft = b - 1
	fr = Fn7354(m, T, aD, U)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		f = d
		g = F
		h = aD
		i = c
		j = T
		k = U
		l = 10
		goto a
	}
	aE = fr
	goto aA
aB:
	cz = base.B2i32(aE == 0)
	if aE == 0 {
		G = F
		aF = cz
		aG = T
		aH = U
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cA = fu
	cB = cz
	goto aC
aD:
	cC = G
	goto aE
aF:
	cD = d
	goto aG
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	cF = base.B2i32(cE == 0)
	X = cE
	aJ = cF
	aK = cF
	goto aI
aJ:
	if aK != 0 {
		ac = X
		L = aJ
		ad = aK
		ae = V
		af = W
		goto f
	}
	bt = X & 3
	if bt != 0 {
		ac = X
		L = aJ
		ad = bt
		ae = V
		af = W
		goto f
	}
	cG = bt
	goto aK
aM:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	cJ = base.B2i32(aM&31 != 28)
	if aM&31 != 28 {
		v = p
		c6 = aM
		ag = cJ
		ah = aL
		ai = H
		goto a9
	}
	aN = base.B2i32(aM&65536 == 0)
	aO = cJ
	goto aN
aO:
	if aN == 0 {
		goto bT
	}
	cK = aN
	cL = aL
bU:
	bz = cK
	aZ = aO
	aa = cL
	ab = H
	a0 = p + 16
	goto j
bV:
	bw = bv
	I = bu
	goto aP
bT:
	bu = p + 96
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != 0 {
		goto bV
	}
	cK = bv
	cL = bu
	goto bU
aQ:
	bx = 0
	fB = m.G1
	if fB == 2 {
		goto bW
	}
	cN = bx
	cO = bx
bX:
	fI = m.G1
	if fI == 2 {
		goto bY
	}
	cP = bx
bZ:
	fP = m.G1
	if fP == 0 {
		goto b0
	}
	aP = cN
	aQ = cO
b1:
	fS = m.G1
	if fS == 0 {
		goto b2
	}
	aR = aP
b3:
	fU = m.G1
	cS = 0
	if base.B2i32(fU == cS)|base.B2i32(cP == cS) != 0 {
		goto b4
	}
	cT = aR
b5:
	by = cT
s:
	fX = m.G1
	if fX == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f7 = m.G1
	if f7 == 1 {
		f = p
		g = bw
		h = aO
		i = c
		j = I
		k = H
		l = 11
		goto a
	}
	s = cV
	goto aR
bW:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	fH = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = fG
	cO = fH
	goto bX
b7:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = 0
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = aQ
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 8
	cV = 0
	goto t
bY:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	cP = fO
	goto bZ
b0:
	fQ = m.G0
	cQ = fQ - 16
	m.G0 = cQ
	fR = *(*int32)(unsafe.Add(a, _consts[79]))
	aP = fR
	aQ = cQ
	goto b1
b2:
	if aP == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, _consts[80]))
	if fT == 0 {
		by = aP
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cR
	aR = cR
	goto b3
b8:
	by = 18712896
	goto s
b4:
	m.StepsLeft = b - 1
	fV = Fn8755(m, aR)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		goto b7
	}
	cT = fV
	goto b5
b6:
	m.G0 = aQ + 16
	cV = by
	goto t
aS:
	if s == 0 {
		goto u
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if f9 != 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if cW == 0 {
		bz = cW
		aZ = s
		aa = I
		ab = H
		a0 = p + 16
		goto j
	}
u:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cX = 0
	J = cX
	aS = base.B2i32(ga&1 == cX)
	goto aT
aU:
	if aS != 0 {
		K = J
		aW = s
		aX = I
		aY = aS
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	gc = base.B2i32(aT == 0)
	if aT == 0 {
		K = J
		aW = s
		aX = aT
		aY = gc
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = gd
	Y = aT
	Z = y + 12
	goto aV
aW:
	m.StepsLeft = b - 1
	gf = Fn7354(m, Y, aU, Z)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = p
		g = J
		h = aU
		i = c
		j = Y
		k = Z
		l = 12
		goto a
	}
	aV = gf
	goto aX
aY:
	if aV == 0 {
		K = J
		aW = aV
		aX = Y
		aY = Z
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cY = gi
	goto aZ
a0:
	cZ = K
	goto a1
a2:
	c0 = p
	goto a3
a4:
	D = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	bA = base.B2i32(D == 0)
	if D == 0 {
		ac = D
		L = bA
		ad = aZ
		ae = aa
		af = ab
		goto f
	}
	c1 = base.B2i32(D&3 == 0)
	if D&3 == 0 {
		p = D
		cH = bA
		cI = c1
		aL = aa
		H = ab
		goto aL
	}
	c2 = D
	c3 = bA
	c4 = c1
	goto a5
a6:
	c5 = gl
	goto a7
ba:
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if N == 0 {
		goto h
	}
	if N&3 != 0 {
		goto h
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if gn&32 == 0 {
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N+68)))
	if gp == v {
		a1 = v
		aj = N
		a2 = ag
		a3 = ah
		a4 = ai
		goto k
	}
h:
	bB = N
	goto bb
bc:
	m.StepsLeft = b - 1
	gr = Fn3312(m, v)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = v
		g = bB
		h = ag
		i = c
		j = ah
		k = ai
		l = 13
		goto a
	}
	bC = gr
	goto bd
be:
	gv = *(*int32)(unsafe.Add(a, _consts[78]))
	dc = gv
	goto bf
bg:
	dd = 1
	m.StepsLeft = b - 1
	gx = Fn3297(m, c, aj, dd)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == dd {
		f = a1
		g = aj
		h = a2
		i = c
		j = a3
		k = a4
		l = 14
		goto a
	}
	de = gx
	goto bh
bi:
	gA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = gA
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3298(m, bD)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bD
		g = aj
		h = a2
		i = c
		j = a3
		k = a4
		l = 15
		goto a
	}
	goto bl
bm:
	m.G0 = y + 16
	m.StepsLeft = b
	return c
}
func Fn3371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, df, dg, dh, di, dj, f, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, dw, U, V, I, d, bD, aO, aP, bE, aQ, bF, j, bG int32
	var k, dx, dy, dz, dA, dB, dC, dD, l, dE, dF, bH, bI, dG, bJ, ah int32
	var aR, c, aS, D, dH, bK, bL, bM, bN, r, bO, bP, n, o, E, dI int32
	var aT, dJ, bQ, ai, h, dK, aj, dL, ak, dM, bR, dN, dO, W, dP, aU int32
	var dQ, dR, dS, dT, dU, dV, aV, dW, dX, dY, al, aW, aX, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, bS, d7, d8, bT, d9, ea, eb, ec, ed, ee, ef int32
	var aY, eg, eh, ei, bU, bV, ej, am, ek, bW, aZ, el, em, X, bX, en int32
	var eo, ep, eq, er, es, et, eu, an, ev, ew, ex, ey, ez, eA, eB, eC int32
	var bY, bZ, eD, eE, b0, eF, eG, eH, eI, eJ, eK, b1, eL, eM, eN, eO int32
	var eP, b2, eQ, b3, ao, eR, eS, eT, b4, ap, F, eU, b5, b6, b7, a0 int32
	var b8, a1, a2, eV, b9, ca, cb, cc, aq, ar, as, cd, at, eW, au, p int32
	var eX, eY, ce, cf, cg, ch, J, G, ci, H, Y, cj, eZ, a3, e0, a4 int32
	var a5, K, e1, av, e2, e3, e4, aw, e5, ck, ax, e6, e7, e8, e9, fa int32
	var fb, a6, fc, fd, fe, ay, a7, a8, ff, fg, fh, fi, fj, fk, fl, fm int32
	var cl, fn, fo, cm, fp, fq, fr, fs, ft, fu, fv, a9, fw, fx, fy, cn int32
	var fz, az, fA, co, cp, fB, Z, aa, fC, cq, cr, cs, ba, ct, cu, cv int32
	var bb, L, q, s, aA, aB, fD, ab, fE, bc, fF, cw, aC, aD, bd, fG int32
	var fH, fI, fJ, fK, fL, ac, fM, fN, fO, fP, fQ, N, cx, aE, be, cy int32
	var fR, fS, fT, fU, fV, fW, fX, aF, fY, fZ, cz, aG, aH, f0, cA, cB int32
	var aI, ad, f1, bf, f2, cC, aJ, f3, cD, cE, f4, f5, bg, f6, cF, bh int32
	var cG, cH, bi, bj, bk, f7, f8, cI, f9, bl, ga, gb, gc, gd, ge, gf int32
	var cJ, gg, gh, aK, bm, gi, gj, gk, gl, gm, gn, gp, bn, gq, cK, gr int32
	var gs, bo, gt, cL, gu, gv, cM, cN, gw, gx, gy, gz, gA, gB, cO, gC int32
	var gD, gE, gF, gG, bp, bq, br, bs, bt, gH, gI, gJ, gK, gL, gM, ae int32
	var gN, gO, gP, gQ, gR, af, i, gS, ag, cP, bu, cQ, bv, O, cR, cS int32
	var cT, aL, cU, bw, bx, cV, cW, by, cX, cY, cZ, c0, P, Q, R, S int32
	var T, gT, c1, c2, c3, c4, c5, c6, bz, c7, c8, gU, gV, gW, gX, gY int32
	var gZ, c9, g0, g1, aM, bA, g2, g3, g4, g5, g6, g7, g8, bB, g9, da int32
	var ha, hb, bC, hc, db, hd, he, dc, dd, hf, hg, hh, hi, hj, hk, de int32
	var hl, hm, hn, ho, hp, t, u, v, w, x, y, z, A, B, C, hq int32
	var hr, hs, ht, hu, hv, g, hw, hx, hy int32
	var aN int64
	e = 0
	df = m.G1
	if df == 2 {
		goto n
	}
	U = l0
	V = l1
	I = l2
	d = l3
	bD = e
	aO = e
	aP = e
	bE = e
	aQ = e
	bF = e
	j = e
	bG = e
	k = e
o:
	dx = m.G1
	if dx == 2 {
		goto p
	}
	l = e
q:
	dE = m.G1
	if dE == 0 {
		goto r
	}
	ah = U
	aR = bD
	c = bE
	aS = bF
	D = bG
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	bK = ah
	bL = aP
	bM = aQ
	bN = aS
u:
	r = bK
	bO = aR
	bP = aO
	n = bL
	o = bM
	E = bN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto w
	}
	ai = bO
	h = bP
x:
	dK = m.G1
	if dK == 0 {
		goto y
	}
	aj = ai
z:
	dL = m.G1
	if dL == 0 {
		goto A
	}
	ak = aj
B:
	dM = m.G1
	bR = 0
	if base.B2i32(dM == bR)|base.B2i32(l == bR) != 0 {
		goto C
	}
	W = ak
D:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	aU = W
F:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
	am = aU
H:
	ek = m.G1
	if am != 0 {
		goto I
	}
	bW = 1
J:
	if bW == 0 {
		ap = am
		F = o
		goto e
	}
	aZ = am
f:
	el = m.G1
	em = m.G1
	if em != 0 {
		goto K
	}
	X = base.B2i32(o != 2)
L:
	if X != 0 {
		goto M
	}
	bX = 1
N:
	if bX != 0 {
		goto O
	}
	ao = o
P:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	b4 = X
R:
	ap = b4
	F = ao
e:
	eU = m.G1
	if eU == 0 {
		goto S
	}
	b8 = r
	a1 = n
	a2 = E
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	ca = b8
	cb = ap
V:
	cc = ca
	aq = cb
	ar = h
	as = a1
	cd = F
	at = a2
W:
	eW = m.G1
	if eW == 0 {
		goto X
	}
	au = cc
	p = cd
Y:
	eX = m.G1
	if eX == 0 {
		goto Z
	}
	cf = au
	cg = as
	ch = at
aa:
	J = cf
	G = aq
	ci = ar
	H = cg
	Y = ch
	cj = k
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
	a5 = ci
	K = cj
ad:
	e1 = m.G1
	if e1 == 0 {
		goto ae
	}
	av = a5
af:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(l == 4) != 0 {
		goto ag
	}
	aw = av
ah:
	e5 = m.G1
	if e5 == 0 {
		goto ai
	}
	ax = aw
aj:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(l == 5) != 0 {
		goto ak
	}
	az = ax
al:
	fA = m.G1
	if fA == 0 {
		goto am
	}
	cp = az
an:
	fB = m.G1
	if fB == 0 {
		goto ao
	}
ap:
	Z = G
	aa = cp
c:
	fC = m.G1
	if fC == 0 {
		goto aq
	}
	ct = J
	cu = H
	cv = Y
ar:
	bb = ct
	L = Z
	q = aa
	s = cu
	aA = cv
	aB = K
g:
	fD = m.G1
	if fD != 0 {
		goto as
	}
	ab = base.B2i32(c == 0)
at:
	fE = m.G1
	if fE == 0 {
		goto au
	}
	aD = ab
	bd = d
av:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(l == 6) != 0 {
		goto aw
	}
ax:
	gR = m.G1
	if gR == 0 {
		goto ay
	}
	af = aD
	i = bd
h:
	gS = m.G1
	if gS == 0 {
		goto az
	}
	cX = af
	cY = q
	cZ = s
	c0 = c
aA:
	P = cX
	Q = i
	R = cY
	S = cZ
	T = c0
b:
	gT = m.G1
	if gT == 0 {
		goto aB
	}
	c1 = P
	c2 = Q
	c3 = L
	c4 = R
	c5 = S
	c6 = T
	bz = p
	c7 = aA
	c8 = aB
aC:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(l == 7) != 0 {
		goto aD
	}
aE:
	hp = m.G1
	if hp == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 52
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	do = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+40))
	du = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = dk
	V = dw
	I = dm
	d = dn
	bD = do
	aO = dp
	aP = dq
	bE = dr
	aQ = ds
	bF = dt
	j = dl
	bG = du
	k = dv
	goto o
a:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = C
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = B
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 52
	m.StepsLeft = b
	return 0
p:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	l = dD
	goto q
r:
	dF = m.G0
	bH = dF - 16
	m.G0 = bH
	bI = 0
	dG = base.B2i32(U == 2)
	if U == 2 {
		goto aG
	}
	bJ = U
aH:
	ah = base.B2i32(j <= 0)
	aR = bI
	c = bJ
	aS = dG
	D = bH
	goto s
aG:
	bJ = bI
	goto aH
t:
	if ah != 0 {
		cc = ah
		aq = aR
		ar = aO
		as = aP
		cd = aQ
		at = aS
		goto W
	}
	bK = V
	bL = d
	bM = 2
	bN = j
	goto u
w:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if aT&1 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	dJ = Fn7835(m, aT)
	a = m.M
	b = m.StepsLeft
	bQ = dJ
aJ:
	ai = base.B2i32(c == 0)
	h = bQ
	goto x
aI:
	bQ = aT<<8 | 14
	goto aJ
y:
	if ai != 0 {
		aZ = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	aj = base.B2i32(d == 0)
	goto z
A:
	if aj != 0 {
		aU = aj
		goto F
	}
	ak = D + 12
	goto B
C:
	m.StepsLeft = b - 1
	dN = Fn4659(m, c, ak, n)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		t = r
		u = d
		v = ak
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 0
		goto a
	}
	W = dN
	goto D
E:
	if W != 0 {
		ap = W
		F = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 10
	aZ = W
	goto f
G:
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	al = c
	aW = h
	aX = 0
aL:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto aM
	}
	bS = 0
aN:
	if base.B2i32(dZ == 0)|base.B2i32(bS == 0) != 0 {
		goto aO
	}
	bT = al
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	ej = m.G1
	if ej == bV {
		t = r
		u = d
		v = aU
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = bV
		goto a
	}
	am = bU
	goto H
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aV)))
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	al = dW
	aW = dX
	aX = dY
	goto aL
aR:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = al
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 12
	bU = 0
	goto i
aM:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bS = d6
	goto aN
aO:
	m.StepsLeft = b - 1
	d7 = Fn4651(m, al, aW, aX)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aR
	}
	bT = d7
	goto aP
aQ:
	bU = bT
	goto i
I:
	bW = ek
	goto J
K:
	X = aZ
	goto L
M:
	bX = el
	goto N
O:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(l == 2) != 0 {
		goto aS
	}
	b3 = o
aT:
	ao = b3
	goto P
aS:
	eo = m.G1
	if eo == 2 {
		goto aU
	}
	an = 1
aV:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto aW
	}
	bY = 0
aX:
	if base.B2i32(ev == 0)|base.B2i32(bY == 0) != 0 {
		goto aY
	}
	b0 = an
aZ:
	eF = m.G1
	if eF == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eQ = m.G1
	if eQ == 1 {
		t = r
		u = d
		v = X
		w = h
		x = n
		y = c
		z = o
		A = E
		B = k
		C = 2
		goto a
	}
	b3 = b2
	goto aT
aU:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	an = eu
	goto aV
a1:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bZ
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	b1 = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + b1
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = an
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + b1
	b2 = 0
	goto j
aW:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bY = eC
	goto aX
aY:
	bZ = 0
	m.StepsLeft = b - 1
	eD = Fn2958(m, bZ, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto a1
	}
	b0 = eD
	goto aZ
a0:
	b2 = b0
	goto j
Q:
	m.StepsLeft = b - 1
	eS = Fn2972(m, ao, h)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		t = r
		u = d
		v = X
		w = h
		x = n
		y = c
		z = ao
		A = E
		B = k
		C = 3
		goto a
	}
	b4 = eS
	goto R
S:
	b5 = 4
	b6 = r + b5
	b7 = n + b5
	a0 = E - 1
	if a0 != 0 {
		r = b6
		bO = ap
		bP = h
		n = b7
		o = F
		E = a0
		goto v
	}
	b8 = b6
	a1 = b7
	a2 = a0
	goto T
U:
	b9 = base.B2i32(F != 2)
	if F != 2 {
		c1 = b9
		c2 = d
		c3 = j
		c4 = h
		c5 = a1
		c6 = c
		bz = F
		c7 = a2
		c8 = k
		goto aC
	}
	ca = b9
	cb = j
	goto V
X:
	au = base.B2i32(c == 0)
	p = I ^ I>>31
	goto Y
Z:
	if au != 0 {
		bb = au
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	eY = base.B2i32(p <= 0)
	if p <= 0 {
		bb = eY
		L = aq
		q = ar
		s = as
		aA = at
		aB = k
		goto g
	}
	ce = j << 2
	cf = ce + V
	cg = d + ce
	ch = p
	goto aa
ac:
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a3&1 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	e0 = Fn7835(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = e0
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a4
	a5 = a4
	K = base.B2i32(d == 0)
	goto ad
a2:
	a4 = a3<<8 | 14
	goto a3
ae:
	if K != 0 {
		ax = a5
		goto aj
	}
	av = D + 12
	goto af
ag:
	m.StepsLeft = b - 1
	e3 = Fn4659(m, c, av, H)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		t = J
		u = d
		v = G
		w = av
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 4
		goto a
	}
	aw = e3
	goto ah
ai:
	ck = base.B2i32(aw == 0)
	if aw == 0 {
		cp = ck
		goto an
	}
	Z = G + 1
	aa = ck
	goto c
ak:
	e7 = m.G1
	if e7 == 2 {
		goto a4
	}
	ay = c
	a7 = ax
	a8 = 0
a5:
	ff = m.G1
	fg = m.G1
	if fg == 2 {
		goto a6
	}
	cl = 0
a7:
	if base.B2i32(ff == 0)|base.B2i32(cl == 0) != 0 {
		goto a8
	}
	cm = ay
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fz = m.G1
	if fz == 1 {
		t = J
		u = d
		v = G
		w = ax
		x = H
		y = c
		z = p
		A = Y
		B = K
		C = 5
		goto a
	}
	az = cn
	goto al
a4:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 12
	fb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)))
	fd = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	ay = fc
	a7 = fd
	a8 = fe
	goto a5
bb:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ay
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	cn = 0
	goto k
a6:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cl = fm
	goto a7
a8:
	m.StepsLeft = b - 1
	fn = Fn4651(m, ay, a7, a8)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bb
	}
	cm = fn
	goto a9
ba:
	cn = cm
	goto k
am:
	co = base.B2i32(az == 0)
	if az == 0 {
		Z = G
		aa = co
		goto c
	}
	Z = G + 1
	aa = co
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(H))) = 10
	goto ap
aq:
	cq = 4
	cr = J + cq
	cs = H + cq
	ba = Y - 1
	if ba != 0 {
		J = cr
		G = Z
		ci = aa
		H = cs
		Y = ba
		cj = K
		goto ab
	}
	ct = cr
	cu = cs
	cv = ba
	goto ar
as:
	ab = bb
	goto at
au:
	if ab != 0 {
		af = ab
		i = d
		goto h
	}
	if I < 0 {
		af = ab
		i = d
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&32768 == 0 {
		goto bc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cw = fF
bd:
	if d != 0 {
		goto be
	}
	aC = L
bf:
	if uint32(cw) <= uint32(aC) {
		P = bc
		Q = aC
		R = q
		S = s
		T = c
		goto b
	}
	aD = I + j
	bd = aC
	goto av
bc:
	cw = int32(uint32(bc)>>16) & 15
	goto bd
be:
	aC = 0
	goto bf
aw:
	fH = m.G1
	if fH == 2 {
		goto bg
	}
	N = c
	cx = e
	aE = aD
	be = V
	cy = e
bh:
	fR = m.G1
	if fR == 2 {
		goto bi
	}
	aF = e
bj:
	fY = m.G1
	if fY == 0 {
		goto bk
	}
	aG = cx
	aH = cy
bl:
	f0 = m.G1
	if aG != 0 {
		goto bm
	}
	cA = 1
bn:
	if cA != 0 {
		goto bo
	}
	bi = aG
	bj = aE
	bk = be
bp:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(aF == 1) != 0 {
		goto bq
	}
	bl = N
br:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(aF == 2) != 0 {
		goto bs
	}
bt:
	gG = m.G1
	if gG == 0 {
		goto bu
	}
bv:
	gQ = m.G1
	if gQ == 1 {
		t = aD
		u = bd
		v = L
		w = q
		x = s
		y = c
		z = p
		A = aA
		B = aB
		C = 6
		goto a
	}
	goto ax
bg:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 20
	fL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	N = fM
	cx = fN
	aE = fQ
	be = fP
	cy = fO
	goto bh
d:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bt
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bp
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aH
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 20
	goto bv
bi:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	aF = fX
	goto bj
bk:
	fZ = m.G0
	cz = fZ - 16
	m.G0 = cz
	aG = base.B2i32(aE <= 0)
	aH = cz
	goto bl
bm:
	cA = f0
	goto bn
bo:
	cB = aG
	aI = aE
	ad = be
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	aJ = cB
by:
	f3 = m.G1
	cD = 0
	if base.B2i32(f3 == cD)|base.B2i32(aF == cD) != 0 {
		goto bz
	}
	bg = aJ
bA:
	f6 = m.G1
	if f6 == 0 {
		goto bB
	}
	cG = aI
	cH = ad
bC:
	bi = bg
	bj = cG
	bk = cH
	goto bp
bx:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bf&1 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	f2 = Fn7835(m, bf)
	a = m.M
	b = m.StepsLeft
	cC = f2
bE:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cC
	aJ = aH + 12
	goto by
bD:
	cC = bf<<8 | 14
	goto bE
bz:
	cE = 0
	m.StepsLeft = b - 1
	f4 = Fn4659(m, N, aJ, cE)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		bp = N
		bq = aJ
		br = aI
		bs = ad
		bt = cE
		goto d
	}
	bg = f4
	goto bA
bB:
	cF = ad + 4
	bh = aI - 1
	if bh != 0 {
		cB = bg
		aI = bh
		ad = cF
		goto bw
	}
	cG = bh
	cH = cF
	goto bC
bq:
	m.StepsLeft = b - 1
	f8 = Fn4677(m, N)
	a = m.M
	b = m.StepsLeft
	cI = 1
	f9 = m.G1
	if f9 == cI {
		bp = N
		bq = bi
		br = bj
		bs = bk
		bt = cI
		goto d
	}
	bl = f8
	goto br
bs:
	gb = m.G1
	if gb == 2 {
		goto bF
	}
	aK = 16836356
	bm = bl
bG:
	gi = m.G1
	if gi == 2 {
		goto bH
	}
	bn = 0
bI:
	gq = m.G1
	cK = 0
	if base.B2i32(gq == cK)|base.B2i32(bn == cK) != 0 {
		goto bJ
	}
	bo = aK
bK:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(bn == 1) != 0 {
		goto bL
	}
bM:
	gv = m.G1
	if gv == 0 {
		goto bN
	}
bO:
	gF = m.G1
	if gF == 1 {
		bp = bl
		bq = bi
		br = bj
		bs = bk
		bt = 2
		goto d
	}
	goto bt
bF:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 8
	gf = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gh = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aK = gg
	bm = gh
	goto bG
l:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cN
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cM
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bm
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	goto bO
bH:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	bn = gp
	goto bI
bJ:
	m.StepsLeft = b - 1
	gr = Fn3370(m, aK, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		cM = aK
		cN = 0
		goto l
	}
	bo = gr
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4016(m, bo)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gu = m.G1
	if gu == cL {
		cM = bo
		cN = cL
		goto l
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if c != 0 {
		P = af
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	if i == 0 {
		P = af
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	ag = p + j
	if ag <= 0 {
		P = ag
		Q = i
		R = q
		S = s
		T = c
		goto b
	}
	cP = 7
	bu = ag & cP
	cQ = 0
	if uint32(cP) <= uint32(ag-1) {
		goto bP
	}
	cU = q
	bw = cQ
bQ:
	bx = i + bw<<2
	cV = bu
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 10
	cW = bx + 4
	by = cV - 1
	if by != 0 {
		bx = cW
		cV = by
		goto bR
	}
	cX = cW
	cY = cU
	cZ = bw
	c0 = by
	goto aA
bP:
	bv = ag & 2147483640
	O = i
	cR = cQ
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 42949672970
	*(*int64)(unsafe.Add(a, uint32(O))) = aN
	*(*int64)(unsafe.Add(a, uint32(O+24))) = aN
	*(*int64)(unsafe.Add(a, uint32(O+16))) = aN
	cS = 8
	*(*int64)(unsafe.Add(a, uint32(O+cS))) = aN
	cT = O + 32
	aL = cR + cS
	if aL != bv {
		O = cT
		cR = aL
		goto bS
	}
	if bu == 0 {
		P = cT
		Q = i
		R = bv
		S = aL
		T = bu
		goto b
	}
	cU = bv
	bw = aL
	goto bQ
aB:
	m.G0 = D + 16
	m.StepsLeft = b
	return L
aD:
	gV = m.G1
	if gV == 2 {
		goto bT
	}
	aM = 16858213
	bA = bz
bU:
	g2 = m.G1
	if g2 == 2 {
		goto bV
	}
	bB = 0
bW:
	g9 = m.G1
	da = 0
	if base.B2i32(g9 == da)|base.B2i32(bB == da) != 0 {
		goto bX
	}
	bC = aM
bY:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bB == 1) != 0 {
		goto bZ
	}
b0:
	he = m.G1
	if he == 0 {
		goto b1
	}
b2:
	ho = m.G1
	if ho == 1 {
		t = c1
		u = c2
		v = c3
		w = c4
		x = c5
		y = c6
		z = bz
		A = c7
		B = c8
		C = 7
		goto a
	}
	goto aE
bT:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 8
	gZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	g1 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	aM = g0
	bA = g1
	goto bU
m:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = dd
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dc
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = bA
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 8
	goto b2
bV:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	bB = g8
	goto bW
bX:
	m.StepsLeft = b - 1
	ha = Fn3370(m, aM, bA)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		dc = aM
		dd = 0
		goto m
	}
	bC = ha
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4016(m, bC)
	a = m.M
	b = m.StepsLeft
	db = 1
	hd = m.G1
	if hd == db {
		dc = bC
		dd = db
		goto m
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dg, dh, di, dj, dk, E, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, ad, Q, N, w, x, bV, F, bW, B, y, ae, S int32
	var z, dy, dz, dA, dB, dC, dD, dE, g, dF, dG, bX, G, L, dH, aI int32
	var dI, dJ, aJ, dK, bY, dL, dM, bl, dN, dO, bZ, bm, b0, dP, dQ, b1 int32
	var b2, aK, dR, dS, b3, bn, b4, dT, dU, b5, b6, dV, bo, b7, dW, b8 int32
	var dX, dY, aL, b9, ca, dZ, cb, af, aM, d0, aN, d1, d2, d3, d4, d5 int32
	var T, d6, d7, d8, d9, ea, eb, aO, bp, bq, br, bs, cc, ec, ed, ee int32
	var ef, eg, eh, ei, cd, ej, ek, bt, el, ce, em, en, cf, eo, ep, eq int32
	var er, es, et, eu, U, ev, ew, ex, cg, ch, ey, bu, ez, aP, bv, bw int32
	var bx, eA, ci, eB, eC, ag, V, c, d, e, eD, aQ, aR, aS, eE, cj int32
	var eF, eG, eH, eI, ck, R, eJ, aT, eK, aU, cl, ah, cm, cn, aV, W int32
	var aW, eL, ai, eM, eN, eO, eP, eQ, X, eR, eS, eT, eU, eV, eW, Y int32
	var aX, aY, co, cp, cq, eX, eY, eZ, e0, e1, e2, e3, by, e4, e5, aZ int32
	var cr, cs, e6, e7, e8, a0, aj, bz, e9, ct, cu, fa, fb, O, fc, fd int32
	var cv, Z, bA, a1, bB, fe, cw, cx, cy, cz, ff, cA, cB, cC, cD, cE int32
	var fg, cF, fh, fi, cG, cH, cI, cJ, cK, fj, fk, fl, fm, fn, fo, aa int32
	var fp, fq, fr, cL, fs, f, ft, a2, fu, fv, cM, a3, a4, fw, fx, fy int32
	var cN, fz, fA, cO, cP, cQ, a5, fB, cR, cS, fC, cT, ak, a6, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, a7, fL, fM, fN, fO, fP, fQ, fR, fS, cU int32
	var cV, fT, fU, cW, fV, fW, fX, fY, fZ, f0, cX, f1, f2, f3, f4, f5 int32
	var cY, f6, h, f7, f8, f9, cZ, c0, C, c1, H, c2, D, ab, a8, A int32
	var ga, bC, c3, gb, gc, gd, c4, c5, al, a9, ge, am, gf, gg, gh, bD int32
	var gi, bE, c6, bF, c7, c8, c9, ba, bG, gj, gk, gl, da, K, bH, gm int32
	var gn, gp, gq, db, gr, bb, P, gs, gt, gu, bc, gv, bI, bd, gw, dc int32
	var gx, gy, gz, be, gA, gB, gC, dd, an, gD, gE, gF, bf, gG, gH, gI int32
	var bJ, gJ, bg, bh, bi, gK, gL, gM, de, gN, gO, df, ao, ap, aq, ar int32
	var as, at, au, av, aw, gP, bj, gQ, gR, bK, bL, bk, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, gS, ax, ay, ac, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, gT, gU, gV, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, gW, gX, gY, gZ, g0, g1, I, g2, g3, g4 int32
	J = 0
	dg = m.G1
	if dg == 2 {
		goto n
	}
	ad = l0
	Q = l1
	N = l2
	w = J
	x = J
	bV = J
	F = J
	bW = J
	B = J
	y = J
	ae = J
	S = J
	z = J
o:
	dy = m.G1
	if dy == 2 {
		goto p
	}
	g = J
q:
	dF = m.G1
	if dF == 0 {
		goto r
	}
	G = bV
	L = bW
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	aI = ad
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	aJ = aI
w:
	dK = m.G1
	bY = 0
	if base.B2i32(dK == bY)|base.B2i32(g == bY) != 0 {
		goto x
	}
	bl = ae
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	b2 = aJ
	aK = bl
A:
	dR = m.G1
	if dR == 0 {
		goto B
	}
	af = b2
	aM = Q
C:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	bu = N
E:
	ez = m.G1
	if ez == 0 {
		bK = af
		bL = aM
		bk = bu
		bM = w
		bN = x
		bO = G
		bP = F
		bQ = B
		bR = y
		bS = aK
		bT = S
		bU = z
		goto d
	}
	aP = af
	bv = aM
	bw = bu
	bx = aK
F:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	eC = m.G1
	if eC == 0 {
		goto I
	}
	ag = aP
	V = bv
	c = bw
	d = bx
	e = S
e:
	eD = m.G1
	if eD == 0 {
		goto J
	}
	aR = ag
	aS = V
K:
	eE = m.G1
	if aS != 0 {
		goto L
	}
	cj = 1
M:
	if cj != 0 {
		goto N
	}
	R = aR
O:
	eJ = m.G1
	if eJ != 0 {
		goto P
	}
	aT = R & 32768
Q:
	eK = m.G1
	if eK == 0 {
		goto R
	}
	aV = R
	W = aT
	aW = G
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	f = F
U:
	ft = m.G1
	if ft == 0 {
		goto V
	}
	a2 = aV
W:
	fu = m.G1
	if fu == 0 {
		goto X
	}
	a3 = a2
	a4 = aW
Y:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	cN = a3
aa:
	fz = m.G1
	if fz == 0 {
		goto ab
	}
	cP = cN
ac:
	cQ = cP
	a5 = a4
ad:
	fB = m.G1
	if fB == 0 {
		goto ae
	}
	ak = cQ
	a6 = W
af:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	h = B
ah:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	f9 = m.G1
	if f9 == 0 {
		goto ak
	}
	c0 = a6
	C = a5
	c1 = y
	H = z
al:
	c2 = ak
	D = c0
	ab = w
	a8 = x
	A = c1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga == 0 {
		goto an
	}
	al = c2
	a9 = a8
ao:
	ge = m.G1
	if ge == 0 {
		goto ap
	}
	am = a9
aq:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
	bD = al
as:
	gi = m.G1
	if gi == 0 {
		goto at
	}
	c8 = bD
	c9 = am
au:
	ba = c8
	bG = c9
av:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
	da = ba
ax:
	K = da
	bH = bG
f:
	gm = m.G1
	if gm == 0 {
		goto ay
	}
	bb = ab
	P = bH
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 10) != 0 {
		goto aA
	}
	bc = bb
aB:
	gv = m.G1
	if gv == 0 {
		goto aC
	}
	bd = bc
aD:
	gw = m.G1
	if bd != 0 {
		goto aE
	}
	dc = 1
aF:
	if dc != 0 {
		goto aG
	}
aH:
	gz = m.G1
	if gz != 0 {
		goto aI
	}
	be = L + 8
aJ:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
	dd = be
aL:
	an = dd
aM:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 13) != 0 {
		goto aN
	}
	bf = P
aO:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(g == 14) != 0 {
		goto aP
	}
	bJ = K
aQ:
	gJ = m.G1
	if gJ == 0 {
		goto aR
	}
	bg = bJ
	bh = an
	bi = bf
g:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(g == 15) != 0 {
		goto aS
	}
	de = bg
aT:
	gN = m.G1
	if gN == 0 {
		goto aU
	}
	df = de
aV:
	ao = df
	ap = D
	aq = bh
	ar = bi
	as = C
	at = f
	au = h
	av = A
	aw = H
h:
	gP = m.G1
	if gP == 0 {
		goto aW
	}
	bj = ao
aX:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 16) != 0 {
		goto aY
	}
aZ:
	bK = bj
	bL = ap
	bk = c
	bM = aq
	bN = ar
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = d
	bT = e
	bU = aw
d:
	gS = m.G1
	if gS == 0 {
		goto a0
	}
	ax = bK
	ay = bL
	ac = bk
	az = bM
	aA = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	aG = bT
	aH = bU
b:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 17) != 0 {
		goto a1
	}
a2:
	gV = m.G1
	if gV == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 52
	dk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	do = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	du = *(*int32)(unsafe.Add(a, uint32(E)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(E)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dl
	Q = dx
	N = dm
	w = do
	x = dn
	bV = dp
	F = dr
	bW = dq
	B = ds
	y = dt
	ae = du
	S = dv
	z = dw
	goto o
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = v
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = u
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 52
	m.StepsLeft = b
	return 0
p:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	g = dE
	goto q
r:
	dG = m.G0
	bX = dG - 16
	m.G0 = bX
	G = base.B2i32(2 <= uint32(ad))
	L = bX
	goto s
t:
	if G != 0 {
		aP = ad
		bv = Q
		bw = N
		bx = ae
		goto F
	}
	aI = base.B2i32(ad == 0)
	goto u
v:
	if aI != 0 {
		b2 = aI
		aK = ae
		goto A
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aJ = dJ
	goto w
x:
	m.StepsLeft = b - 1
	dL = Fn5985(m, aJ, 8, 16856581, 3409)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		i = aJ
		j = Q
		k = N
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = ae
		t = S
		u = z
		v = 0
		goto a
	}
	bl = dL
	goto y
z:
	dO = m.G0
	bZ = 16
	bm = dO - bZ
	m.G0 = bm
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = b0
	dP = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	m.StepsLeft = b - 1
	dQ = Fn8479(m, dP)
	a = m.M
	b = m.StepsLeft
	m.G0 = bm + bZ
	b1 = base.B2i32(dQ != 0)
	ag = b1
	V = Q
	c = N
	d = bl
	e = base.B2i32(b1 == 0)
	goto e
B:
	dS = m.G0
	b3 = 16
	bn = dS - b3
	m.G0 = bn
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b4
	dT = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	m.StepsLeft = b - 1
	dU = Fn8479(m, dT)
	a = m.M
	b = m.StepsLeft
	m.G0 = bn + b3
	b5 = 0
	b6 = base.B2i32(base.B2i32(dU != 0) == b5)
	if b6 == b5 {
		goto a4
	}
	dV = m.G0
	bo = dV - 16
	m.G0 = bo
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b7
	dW = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	m.StepsLeft = b - 1
	b8 = Fn8496(m, dW)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto a5
	}
	aL = 0
a6:
	m.G0 = bo + 16
	b9 = 0
	ca = base.B2i32(aL&1 == b9)
	if ca == b9 {
		goto a7
	}
	m.StepsLeft = b - 1
	dZ = Fn7835(m, aL)
	a = m.M
	b = m.StepsLeft
	cb = dZ
a8:
	af = cb
	aM = ca
	goto C
a4:
	ag = b6
	V = Q
	c = N
	d = 0
	e = 1
	goto e
a5:
	dX = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+32)))
	aL = dY
	goto a6
a7:
	cb = aL<<8 | 14
	goto a8
D:
	aN = 0
	d1 = m.G1
	if d1 == 2 {
		goto a9
	}
	aO = N
	bp = af
	bq = aN
	br = aN
	bs = 2539
	cc = aN
ba:
	ec = m.G1
	if ec == 2 {
		goto bb
	}
	cd = aN
bc:
	ej = m.G1
	if ej == 0 {
		goto bd
	}
	bt = cc
be:
	el = m.G1
	ce = 0
	if base.B2i32(el == ce)|base.B2i32(cd == ce) != 0 {
		goto bf
	}
	cf = aO
bg:
	eo = m.G1
	if eo == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = 1
	ey = m.G1
	if ey == ch {
		i = af
		j = aM
		k = N
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = aK
		t = S
		u = z
		v = ch
		goto a
	}
	bu = cg
	goto E
a9:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 24
	d5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(T)))
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aO = d6
	bp = d7
	bq = d8
	br = d9
	bs = ea
	cc = eb
	goto ba
bi:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bt
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	cg = 0
	goto i
bb:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cd = ei
	goto bc
bd:
	m.StepsLeft = b - 1
	ek = Fn4038(m)
	a = m.M
	b = m.StepsLeft
	bt = ek
	goto be
bf:
	m.StepsLeft = b - 1
	em = Fn3737(m, aO, bp, bq, br, bs, bt)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bi
	}
	cf = em
	goto bg
bh:
	cg = cf
	goto i
G:
	ci = 1
	m.StepsLeft = b - 1
	Fn8492(m, aP, 0, ci)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == ci {
		i = aP
		j = bv
		k = bw
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = bx
		t = S
		u = z
		v = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if c == 0 {
		ax = ag
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	if c&3 != 0 {
		ax = ag
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&2048 != 0 {
		ax = aQ
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	aR = aQ
	aS = base.B2i32(aQ&16415 != 16389)
	goto K
L:
	cj = eE
	goto M
N:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 3) != 0 {
		goto bj
	}
bk:
	eH = m.G1
	if eH != 0 {
		goto bl
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = eI
bm:
	R = ck
	goto O
bj:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = aR
		j = aS
		k = c
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 3
		goto a
	}
	goto bk
bl:
	ck = aR
	goto bm
P:
	aT = aS
	goto Q
R:
	if aT == 0 {
		goto bn
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cl = base.B2i32(aU == 0)
	if aU == 0 {
		ao = R
		ap = aU
		aq = w
		ar = x
		as = cl
		at = F
		au = B
		av = y
		aw = z
		goto h
	}
	ah = aU
	cm = cl
bo:
	if 4 < uint32(ah) {
		goto j
	}
	if uint32(ah) <= 2 {
		goto j
	}
	cn = ah<<3 + 20
bp:
	aV = cn
	W = ah
	aW = cm
	goto S
bn:
	if R&983040 == 0 {
		ao = R
		ap = aT
		aq = w
		ar = x
		as = G
		at = F
		au = B
		av = y
		aw = z
		goto h
	}
	ah = int32(uint32(R)>>16) & 15
	cm = G
	goto bo
j:
	cn = 40
	goto bp
T:
	ai = 0
	eM = m.G1
	if eM == 2 {
		goto bq
	}
	Y = ai
	aX = 8
	aY = aV
	co = ai
	cp = ai
	cq = ai
br:
	eX = m.G1
	if eX == 2 {
		goto bs
	}
	by = ai
bt:
	e4 = m.G1
	if e4 == 0 {
		goto bu
	}
	a0 = co
	aj = cp
	bz = cq
bv:
	e9 = m.G1
	ct = 0
	if base.B2i32(e9 == ct)|base.B2i32(by == ct) != 0 {
		goto bw
	}
	O = aY
bx:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto by
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if O&3 != 0 {
		bA = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if Z&31 != 26 {
		bA = Z
		goto c
	}
	if Z&127002 == 53274 {
		bA = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z & -131078
	cx = Z
	cy = cv
	cz = aj
bz:
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	cA = cx
	cB = cy
	cC = cz
	cD = base.B2i32(ff&64 == 0)
bA:
	if cD != 0 {
		goto bB
	}
	cE = 1
bC:
	if cE != 0 {
		goto bD
	}
bE:
	fi = m.G1
	if fi == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		i = aV
		j = W
		k = c
		l = w
		n = x
		o = aW
		p = F
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 4
		goto a
	}
	f = cL
	goto U
bq:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 24
	eQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(X)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(X)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = eR
	aX = eW
	aY = eS
	co = eT
	cp = eU
	cq = eV
	goto br
l:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cK
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = bz
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 24
	cL = 0
	goto k
bs:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	by = e3
	goto bt
bu:
	e5 = m.G0
	aZ = e5 - 16
	m.G0 = aZ
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cr
	cs = 12
	e6 = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+cs)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+328)))
	a0 = aZ
	aj = e8
	bz = aZ + cs
	goto bv
bw:
	cu = 1
	m.StepsLeft = b - 1
	fa = Fn4354(m, aj, Y, aX, cu, aY, bz)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cu {
		cG = Y
		cH = aX
		cI = aY
		cJ = aj
		cK = 0
		goto l
	}
	O = fa
	goto bx
by:
	cA = Y
	cB = aX
	cC = aj
	cD = Y
	goto bA
c:
	a1 = int32(uint32(cv-12) >> 2)
	bB = 127
	fe = base.B2i32(uint32(a1) < uint32(bB))
	if uint32(a1) < uint32(bB) {
		goto bG
	}
	cw = bB
bH:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = cw<<19 | 1610612736
	cx = bA
	cy = a1
	cz = fe
	goto bz
bG:
	cw = a1
	goto bH
bB:
	cE = fc
	goto bC
bD:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(by == 1) != 0 {
		goto bI
	}
bJ:
	goto bE
bI:
	m.StepsLeft = b - 1
	Fn4355(m, O)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fh = m.G1
	if fh == cF {
		cG = cA
		cH = cB
		cI = O
		cJ = cC
		cK = cF
		goto l
	}
	goto bJ
bF:
	m.G0 = a0 + 16
	cL = O
	goto k
V:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	a2 = base.B2i32(uint32(W) < 5)
	goto W
X:
	if a2 != 0 {
		cQ = a2
		a5 = aW
		goto ad
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if fv&16777216 != 0 {
		goto bK
	}
	cM = 17959920
bL:
	a3 = f + 16
	a4 = cM
	goto Y
bK:
	cM = 17959808
	goto bL
Z:
	m.StepsLeft = b - 1
	fx = Fn7340(m, a3, a4, W)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = a3
		j = W
		k = c
		l = w
		n = x
		o = a4
		p = f
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 5
		goto a
	}
	cN = fx
	goto aa
ab:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = fA | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	cP = cO
	goto ac
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = cR & 32768
	if cS == 0 {
		goto bM
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cT = fC
bN:
	ak = cT << 1
	a6 = cS
	goto af
bM:
	cT = int32(uint32(cR)>>16) & 15
	goto bN
ag:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	a7 = ak
bP:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	cU = 0
bR:
	if base.B2i32(fL == 0)|base.B2i32(cU == 0) != 0 {
		goto bS
	}
	cW = a7
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f6 = m.G1
	if f6 == 1 {
		i = ak
		j = a6
		k = c
		l = w
		n = x
		o = a5
		p = f
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 6
		goto a
	}
	h = cY
	goto ah
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	a7 = fK
	goto bP
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cV
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cX
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = a7
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + cX
	cY = 0
	goto m
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cU = fS
	goto bR
bS:
	cV = 0
	m.StepsLeft = b - 1
	fT = Fn2958(m, cV, a7)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bV
	}
	cW = fT
	goto bT
bU:
	cY = cW
	goto m
ai:
	m.StepsLeft = b - 1
	Fn4626(m, c, 2671, h)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = ak
		j = a6
		k = c
		l = w
		n = x
		o = a5
		p = f
		q = h
		r = y
		s = d
		t = e
		u = z
		v = 7
		goto a
	}
	goto aj
ak:
	cZ = 0
	c0 = cZ
	C = h + 12
	c1 = cZ
	H = h + 20
	goto al
an:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC&8192 == 0 {
		goto bW
	}
	gd = base.B2i32(int32(uint32(bC)>>15)&127 <= A)
	if int32(uint32(bC)>>15)&127 <= A {
		bg = gd
		bh = ab
		bi = a8
		goto g
	}
	c4 = C
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+D)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c5
	al = c5
	a9 = base.B2i32(d == 0)
	goto ao
bW:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	gb = base.B2i32(c3 <= A)
	if c3 <= A {
		bg = gb
		bh = ab
		bi = a8
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	c4 = gc
	goto bX
ap:
	if a9 != 0 {
		ba = al
		bG = a9
		goto av
	}
	am = L + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	gg = Fn4651(m, d, al, am)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		i = al
		j = D
		k = c
		l = ab
		n = am
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 8
		goto a
	}
	bD = gg
	goto as
at:
	if bD != 0 {
		goto bY
	}
	bF = am
bZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if e != 0 {
		K = c7
		bH = bF
		goto f
	}
	c8 = c7
	c9 = bF
	goto au
bY:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c6 = base.B2i32(bE != 10)
	if bE != 10 {
		K = bE
		bH = c6
		goto f
	}
	bF = c6
	goto bZ
aw:
	m.StepsLeft = b - 1
	gk = Fn8668(m, ba)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = ba
		j = D
		k = c
		l = ab
		n = bG
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 9
		goto a
	}
	da = gk
	goto ax
ay:
	gn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gp&32 != 0 {
		goto b0
	}
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	db = gq
b1:
	gr = *(*int32)(unsafe.Add(a, uint32(db+D+4)))
	bb = gn
	P = gr
	goto az
b0:
	db = C
	goto b1
aA:
	m.StepsLeft = b - 1
	gt = Fn4651(m, f, bb, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		i = K
		j = D
		k = c
		l = bb
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 10
		goto a
	}
	bc = gt
	goto aB
aC:
	if bc != 0 {
		an = bc
		goto aM
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&2048 != 0 {
		ax = K
		ay = D
		ac = c
		az = bI
		aA = P
		aB = C
		aC = f
		aD = h
		aE = A
		aF = d
		aG = e
		aH = H
		goto b
	}
	bd = base.B2i32(bI&16415 != 16389)
	goto aD
aE:
	dc = gw
	goto aF
aG:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 11) != 0 {
		goto b2
	}
b3:
	goto aH
b2:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		i = K
		j = D
		k = c
		l = bd
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 11
		goto a
	}
	goto b3
aI:
	be = bd
	goto aJ
aK:
	m.StepsLeft = b - 1
	gB = Fn4659(m, c, be, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		i = K
		j = D
		k = c
		l = be
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 12
		goto a
	}
	dd = gB
	goto aL
aN:
	m.StepsLeft = b - 1
	gE = Fn4667(m, c, K, P)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		i = K
		j = D
		k = c
		l = an
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 13
		goto a
	}
	bf = gE
	goto aO
aP:
	m.StepsLeft = b - 1
	gH = Fn4667(m, f, K, 2)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = K
		j = D
		k = c
		l = an
		n = bf
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 14
		goto a
	}
	bJ = gH
	goto aQ
aR:
	c2 = bJ
	D = D + 8
	ab = an
	a8 = bf
	A = A + 2
	goto am
aS:
	m.StepsLeft = b - 1
	gL = Fn3021(m, h)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		i = bg
		j = D
		k = c
		l = bh
		n = bi
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 15
		goto a
	}
	de = gL
	goto aT
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	df = gO
	goto aV
aW:
	if ao&-33521664 != 32768 {
		bK = ao
		bL = ap
		bk = c
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = d
		bT = e
		bU = aw
		goto d
	}
	bj = c + 16
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn7381(m, bj)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		i = bj
		j = ap
		k = c
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = d
		t = e
		u = aw
		v = 16
		goto a
	}
	goto aZ
a0:
	m.G0 = L + 16
	m.StepsLeft = b
	return bk
a1:
	m.StepsLeft = b - 1
	Fn3997(m, ac)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		i = ax
		j = ay
		k = ac
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = 17
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, dI, dJ, dK, dL, dM, g, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, o, bj, bk, b8, b9, bl, bm, bn, bo, ca, bp, bq int32
	var br, d0, d1, d2, d3, d4, d5, d6, p, d7, d8, cb, ar, d, d9, cc int32
	var ea, cd, eb, ec, as, ac, ed, ce, cf, ee, ef, eg, cg, eh, bs, bt int32
	var ei, bu, j, ej, ek, ch, ci, e, k, ad, bv, bw, ae, bx, af, ag int32
	var ah, el, by, em, cj, Q, at, au, en, ck, eo, ep, cl, eq, R, er int32
	var es, bz, et, eu, ev, av, ew, ex, cm, cn, l, ey, co, cp, cq, bA int32
	var n, aw, ax, q, cr, ez, eA, eB, ay, h, eC, cs, eD, eE, eF, eG int32
	var eH, az, eI, eJ, eK, eL, bB, bC, bD, ct, eM, eN, eO, eP, eQ, eR int32
	var eS, cu, eT, eU, S, bE, aA, aB, eV, cv, cw, eW, eX, aC, eY, cx int32
	var eZ, cy, e0, e1, e2, e3, e4, e5, aD, e6, e7, e8, cz, e9, aE, fa int32
	var fb, aF, cA, cB, K, c, J, fc, fd, aG, fe, ff, aH, fg, fh, fi int32
	var fj, fk, fl, fm, fn, aI, fo, fp, fq, fr, fs, ft, fu, fv, cC, fw int32
	var fx, cD, fy, cE, fz, fA, fB, fC, fD, fE, fF, cF, fG, fH, fI, fJ int32
	var fK, cG, fL, aJ, fM, fN, fO, aK, fP, fQ, fR, bF, fS, cH, fT, fU int32
	var aL, fV, fW, fX, aM, aN, fY, cI, fZ, f0, f1, f2, f3, cJ, f4, f5 int32
	var aO, cK, f6, bG, f7, f8, f9, ga, gb, gc, gd, ge, cL, gf, gg, bH int32
	var gh, gi, gj, cM, gk, gl, gm, gn, gp, gq, cN, gr, gs, gt, cO, gu int32
	var aP, gv, gw, aQ, cP, cQ, bI, bJ, gx, cR, bK, I, gy, gz, cS, aR int32
	var ai, gA, T, gB, gC, gD, gE, gF, U, gG, gH, gI, gJ, gK, gL, aS int32
	var aT, aU, aV, V, cT, gM, gN, gO, gP, gQ, gR, gS, bL, gT, gU, cU int32
	var L, cV, gV, cW, bM, gW, cX, gX, gY, bN, gZ, bO, g0, g1, cY, g2 int32
	var cZ, bP, g3, c0, c1, g4, g5, g6, g7, g8, g9, W, ha, hb, hc, c2 int32
	var hd, aW, he, c3, c4, c5, X, hf, hg, c6, hh, aX, hi, hj, hk, hl int32
	var hm, hn, ho, hp, aY, hq, hr, hs, ht, hu, hv, hw, hx, c7, hy, hz int32
	var c8, hA, c9, hB, hC, hD, hE, hF, hG, hH, da, hI, hJ, hK, hL, hM int32
	var db, hN, bQ, hO, aZ, hP, hQ, a0, hR, hS, hT, dc, dd, hU, hV, hW int32
	var a1, a2, hX, de, hY, hZ, h0, h1, h2, df, h3, h4, a3, dg, h5, bR int32
	var h6, h7, h8, h9, ia, ib, ic, id, dh, ie, ig, bS, ih, ii, ij, di int32
	var ik, il, im, in, io, ip, dj, iq, ir, is, dk, it, aj, iu, dl, dm int32
	var dn, ak, al, iv, a4, iw, ix, iy, bT, iz, bU, bV, a5, bW, iA, am int32
	var Y, N, O, iB, iC, iD, a6, iE, do, iF, iG, iH, iI, iJ, a7, iK int32
	var iL, iM, iN, bX, bY, bZ, dp, iO, iP, iQ, iR, iS, iT, iU, dq, iV int32
	var iW, Z, b0, a8, a9, iX, dr, ds, iY, iZ, ba, i0, dt, i1, du, i2 int32
	var i3, i4, i5, i6, i7, bb, i8, i9, ja, dv, jb, an, jc, dw, dx, bc int32
	var ao, bd, be, jd, dy, b1, dz, b2, je, dA, jf, jg, b3, jh, ji, ap int32
	var jj, s, t, u, v, w, x, y, z, A, B, C, D, jk, jl, jm int32
	var jn, jo, jp, i, jq, jr, js int32
	var b4, jt, ju, jv, dB, bf, dC, dD, jw, aa, H, aq, jx, ab, bg, b5 int64
	var dE, b6, b7, dF, f, P, E, dG, jy, jz, bh, dH, bi, F, G int64
	r = 0
	b4 = 0
	dI = m.G1
	if dI == 2 {
		goto r
	}
	o = l0
	bj = r
	bk = r
	b8 = r
	b9 = r
	bl = r
	bm = r
	bn = r
	bo = r
	ca = r
	bp = r
	bq = r
	br = r
	dB = b4
	bf = b4
	dC = b4
s:
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	p = r
u:
	d7 = m.G1
	if d7 == 0 {
		goto v
	}
	ar = b8
	d = b9
	aa = dB
	H = dC
w:
	d9 = m.G1
	if d9 == 0 {
		goto x
	}
	as = ar
	ac = ca
	aq = bf
y:
	ed = m.G1
	ce = 0
	if base.B2i32(ed == ce)|base.B2i32(p == ce) != 0 {
		goto z
	}
	ab = aa
A:
	ef = m.G1
	if ef == 0 {
		goto B
	}
	bs = as
	bt = ac
	bg = ab
	b5 = aq
d:
	ei = m.G1
	if ei != 0 {
		goto C
	}
	dE = bg
D:
	bu = bs
	j = bt
	b6 = bg
	b7 = dE
e:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ch = bu
	ci = bl
	e = bo
	k = bq
	dF = b6
F:
	ad = bj
	bv = bk
	bw = ch
	ae = ci
	bx = bm
	af = bn
	ag = bp
	ah = br
	f = dF
	P = b7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto G
	}
	Q = bv
	at = bw
	au = bx
H:
	en = m.G1
	ck = 0
	if j&base.B2i32(en == ck) == ck {
		goto I
	}
	bz = au
J:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	av = bz
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	cm = at
N:
	cn = cm
	l = av
	E = P
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	co = cn
	cp = ag
Q:
	cq = ad
	bA = Q
	n = co
	aw = ae
	ax = af
	q = cp
	cr = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = m.G1
	if ez == 0 {
		goto S
	}
	ay = cq
	h = cr
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(p == 3) != 0 {
		goto U
	}
	aE = bA
V:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto W
	}
	aF = base.B2i32(0 <= aE)
X:
	if aF != 0 {
		goto Y
	}
	cA = 1
Z:
	if cA != 0 {
		goto aa
	}
	bc = aF
	ao = aE
	bd = aw
	be = ax
ab:
	jd = m.G1
	if jd == 0 {
		goto ac
	}
	dz = n
	b2 = q
ad:
	je = m.G1
	if je == 0 {
		goto ae
	}
af:
	jg = m.G1
	if jg == 0 {
		ap = d
		goto b
	}
	b3 = d
g:
	jh = m.G1
	if jh == 0 {
		goto ag
	}
ah:
	ap = b3
b:
	jj = m.G1
	if jj == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 76
	dM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	jt = *(*int64)(unsafe.Add(a, uint32(g)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ju = *(*int64)(unsafe.Add(a, uint32(g)+40))
	jv = *(*int64)(unsafe.Add(a, uint32(g)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = dN
	bj = dZ
	bk = dP
	b8 = dO
	b9 = dQ
	bl = dR
	bm = dS
	bn = dT
	bo = dU
	ca = dV
	bp = dW
	bq = dX
	br = dY
	dB = jt
	bf = ju
	dC = jv
	goto s
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = D
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = C
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 76
	m.StepsLeft = b
	return 0
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	p = d6
	goto u
v:
	d8 = m.G0
	cb = d8 - 20496
	m.G0 = cb
	dD = *(*int64)(unsafe.Add(a, uint32(o+24)))
	jw = *(*int64)(unsafe.Add(a, uint32(o+16)))
	ar = base.B2i32(0 <= dD)
	d = cb
	aa = dD
	H = jw
	goto w
x:
	if ar == 0 {
		goto aj
	}
	cc = 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(o+40))))
	cd = ea & cc
	if cd == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(o+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+8)))
	as = ec
	ac = cc
	aq = -1
	goto y
aj:
	bs = ar
	bt = 1
	bg = aa
	b5 = bf
	goto d
ak:
	bs = cd
	bt = 0
	bg = aa
	b5 = bf
	goto d
z:
	cf = 0
	m.StepsLeft = b - 1
	jx = Fn9588(m, as, aa, cf)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = bj
		t = bk
		u = as
		v = bl
		w = bm
		x = bn
		y = bo
		z = ac
		A = bp
		B = bq
		C = br
		F = aa
		G = aq
		D = cf
		goto a
	}
	ab = jx
	goto A
B:
	eg = base.B2i32(0 <= ab)
	if 0 <= ab {
		bu = eg
		j = ac
		b6 = ab
		b7 = aq
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, _consts[81]))
	eh = base.B2i32(cg == 0)
	if cg == 0 {
		bu = eh
		j = ac
		b6 = ab
		b7 = aq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o+56))) = 16851789
	b3 = d
	goto g
C:
	dE = b5
	goto D
E:
	ek = base.B2i32(H == 0)
	if H == 0 {
		ap = d
		goto b
	}
	ch = ek
	ci = o - -64
	e = o + 36
	k = o + 48
	dF = H
	goto F
G:
	if 16384 <= f {
		goto al
	}
	by = base.I32_wrap_i64(f)
am:
	em = base.B2i32(0 <= H)
	if 0 <= H {
		goto an
	}
	cj = 16384
ao:
	Q = cj
	at = em
	au = by
	goto H
al:
	by = 16384
	goto am
an:
	cj = by
	goto ao
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	R = au
aq:
	er = m.G1
	if er == 0 {
		goto ar
	}
	bz = R
	goto J
ap:
	m.StepsLeft = b - 1
	ep = Fn5190(m, 0, o, d, Q, P)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eq = m.G1
	if eq == cl {
		s = ad
		t = Q
		u = at
		v = ae
		w = au
		x = af
		y = e
		z = j
		A = ag
		B = k
		C = ah
		F = f
		G = P
		D = cl
		goto a
	}
	R = ep
	goto aq
ar:
	es = base.B2i32(R <= 0)
	if R <= 0 {
		ap = d
		goto b
	}
	cn = es
	l = R
	E = P + base.I64_extend_i32_u(R)
	goto O
K:
	m.StepsLeft = b - 1
	eu = Fn5190(m, 0, o, d, Q, -1)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		s = ad
		t = Q
		u = at
		v = ae
		w = bz
		x = af
		y = e
		z = j
		A = ag
		B = k
		C = ah
		F = f
		G = P
		D = 2
		goto a
	}
	av = eu
	goto L
M:
	ex = base.B2i32(av <= 0)
	if av <= 0 {
		ap = d
		goto b
	}
	cm = ex
	goto N
P:
	co = l
	cp = 0
	goto Q
S:
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+8)))
	ay = eB
	h = d + q
	goto T
U:
	cs = 0
	eD = m.G1
	if eD == 2 {
		goto as
	}
	bB = ay
	bC = h
	bD = n
	ct = cs
at:
	eM = m.G1
	if eM == 2 {
		goto au
	}
	cu = cs
av:
	eT = m.G1
	if eT == 0 {
		goto aw
	}
	bE = bC
	aA = bD
	aB = ct
ax:
	eV = m.G1
	cv = 0
	if base.B2i32(eV == cv)|base.B2i32(cu == cv) != 0 {
		goto ay
	}
	aC = aA
az:
	eY = m.G1
	if eY == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e9 = m.G1
	if e9 == 1 {
		s = ay
		t = bA
		u = n
		v = aw
		w = l
		x = ax
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 3
		goto a
	}
	aE = cz
	goto V
as:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(az)))
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bB = eI
	bC = eJ
	bD = eK
	ct = eL
	goto at
aB:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	cz = 0
	goto h
au:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cu = eS
	goto av
aw:
	eU = m.G0
	S = eU - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bC
	bE = S + 8
	aA = S + 4
	aB = S
	goto ax
ay:
	cw = 1
	m.StepsLeft = b - 1
	eW = Fn9602(m, bB, bE, cw, aA)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cw {
		goto aB
	}
	aC = eW
	goto az
aA:
	if aC != 0 {
		goto aC
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cy = eZ
aD:
	m.G0 = aB + 16
	cz = cy
	goto h
aC:
	if aC == 76 {
		goto aE
	}
	cx = aC
aF:
	*(*int32)(unsafe.Add(a, _consts[81])) = cx
	cy = -1
	goto aD
aE:
	cx = 8
	goto aF
W:
	aF = ay
	goto X
Y:
	cA = fa
	goto Z
aa:
	cB = aF
	K = aE
	c = aw
	J = ax
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if fc == 0 {
		goto aH
	}
	aG = cB
aI:
	fe = m.G1
	if fe == 0 {
		goto aJ
	}
	aH = aG
aK:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 4) != 0 {
		goto aL
	}
	aJ = aH
aM:
	fM = m.G1
	if fM == 0 {
		goto aN
	}
	aK = aJ
aO:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(p == 5) != 0 {
		goto aP
	}
	bF = aK
aQ:
	fS = m.G1
	if fS == 0 {
		am = bF
		Y = K
		N = c
		O = J
		goto c
	}
	cH = bF
aR:
	fT = m.G1
	if fT == 0 {
		goto aS
	}
	aL = cH
aT:
	fV = m.G1
	if fV == 0 {
		goto aU
	}
	aM = aL
	aN = K
aV:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(p == 6) != 0 {
		goto aW
	}
	aP = J
aX:
	gv = m.G1
	gw = m.G1
	if gw != 0 {
		goto aY
	}
	aQ = base.B2i32(aP != 2)
aZ:
	if aQ != 0 {
		goto a0
	}
	cP = 1
a1:
	if cP != 0 {
		goto a2
	}
	dn = aQ
	ak = aN
	al = aP
a3:
	iv = m.G1
	if iv == 0 {
		goto a4
	}
	a4 = dn
a5:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(p == 11) != 0 {
		goto a6
	}
	bT = a4
a7:
	iz = m.G1
	if iz == 0 {
		am = bT
		Y = ak
		N = c
		O = al
		goto c
	}
	bU = bT
	bV = ak
	a5 = c
	bW = al
i:
	iA = m.G1
	if iA == 0 {
		goto a8
	}
	am = bU
	Y = bV
	N = a5
	O = bW
c:
	iB = m.G1
	if iB == 0 {
		goto a9
	}
	a6 = am
ba:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(p == 12) != 0 {
		goto bb
	}
	an = Y
bc:
	jc = m.G1
	if jc == 0 {
		goto bd
	}
	dx = a6
be:
	bc = dx
	ao = an
	bd = N
	be = O
	goto ab
aH:
	fd = *(*int32)(unsafe.Add(a, _consts[81]))
	aG = base.B2i32(fd != 27)
	goto aI
aJ:
	if aG != 0 {
		cH = aG
		goto aR
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = ff
	goto aK
aL:
	fh = m.G1
	if fh == 2 {
		goto bf
	}
	aI = aH
bg:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto bh
	}
	cC = 0
bi:
	if base.B2i32(fo == 0)|base.B2i32(cC == 0) != 0 {
		goto bj
	}
	cD = aI
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fL = m.G1
	if fL == 1 {
		s = aH
		t = K
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 4
		goto a
	}
	aJ = cG
	goto aM
bf:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aI = fn
	goto bg
bm:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cF
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = aI
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cF
	cG = 0
	goto j
bh:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cC = fv
	goto bi
bj:
	m.StepsLeft = b - 1
	fw = Fn3915(m, aI, 18080544)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bm
	}
	cD = fw
	goto bk
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	fz = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	cG = base.B2i32(fz&(fA^-1)&10 != 0)
	goto j
aN:
	fN = base.B2i32(aJ == 0)
	if aJ == 0 {
		am = fN
		Y = K
		N = c
		O = J
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = fO
	goto aO
aP:
	m.StepsLeft = b - 1
	fQ = Fn7995(m, 2942, aK)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		s = aK
		t = K
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 5
		goto a
	}
	bF = fQ
	goto aQ
aS:
	fU = *(*int32)(unsafe.Add(a, _consts[81]))
	aL = base.B2i32(fU == 6)
	goto aT
aU:
	if aL != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(e)))
		fX = *(*int32)(unsafe.Add(a, uint32(c)))
		aM = fX
		aN = fW
		goto aV
	}
	bU = aL
	bV = K
	a5 = 16867064
	bW = J
	goto i
aW:
	cI = 0
	fZ = m.G1
	if fZ == 2 {
		goto bn
	}
	aO = aM
	cK = cI
bo:
	f6 = m.G1
	if f6 != 0 {
		goto bp
	}
	bG = 2
bq:
	f7 = m.G1
	f8 = m.G1
	if f8 == 2 {
		goto br
	}
	cL = cI
bs:
	if base.B2i32(f7 == 0)|base.B2i32(cL == 0) != 0 {
		goto bt
	}
	bH = aO
bu:
	gh = m.G1
	if gh == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gu = m.G1
	if gu == 1 {
		s = aM
		t = aN
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 6
		goto a
	}
	aP = cO
	goto aX
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bG
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cO = 0
	goto k
bn:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aO = f4
	cK = f5
	goto bo
bp:
	bG = cK
	goto bq
br:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cL = ge
	goto bs
bt:
	m.StepsLeft = b - 1
	gf = Fn3915(m, aO, 18080544)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	bH = gf
	goto bu
bv:
	gi = *(*int32)(unsafe.Add(a, uint32(bH+248)))
	if gi != 0 {
		goto bx
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH+244)))
	cM = gj
by:
	cO = cM
	goto k
bx:
	cM = bG
	goto by
aY:
	aQ = aM
	goto aZ
a0:
	cP = gv
	goto a1
a2:
	cQ = aQ
	bI = aN
	bJ = aP
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if gx == 0 {
		goto bA
	}
	bK = cQ
	I = bI
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	aR = bK
	ai = bJ
bD:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(p == 7) != 0 {
		goto bE
	}
	aW = aR
bF:
	he = m.G1
	if he == 0 {
		goto bG
	}
	c4 = aW
bH:
	c5 = c4
	X = ai
bI:
	hf = m.G1
	if hf == 0 {
		goto bJ
	}
	aX = c5
bK:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(p == 8) != 0 {
		goto bL
	}
	bQ = aX
bM:
	hO = m.G1
	if hO != 0 {
		goto bN
	}
	aZ = base.B2i32(bQ == 0)
bO:
	hP = m.G1
	if hP == 0 {
		goto bP
	}
	a0 = aZ
bQ:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(p == 9) != 0 {
		goto bR
	}
	dc = a0
bS:
	dd = dc
bT:
	hU = m.G1
	if hU == 0 {
		goto bU
	}
	a1 = dd
	a2 = I
bV:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(p == 10) != 0 {
		goto bW
	}
	aj = X
bX:
	iu = m.G1
	if iu == 0 {
		goto bY
	}
	dm = a1
bZ:
	dn = dm
	ak = a2
	al = aj
	goto a3
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	bK = base.B2i32(cR != -1)
	I = cR
	goto bB
bC:
	if bK != 0 {
		cS = 1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = cS
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = I
		aR = d + 16396
		ai = I + cS
		goto bD
	}
	gz = 18893940
	*(*int32)(unsafe.Add(a, _consts[81])) = 8
	c5 = gz
	X = bJ
	goto bI
bE:
	T = 0
	gB = m.G1
	if gB == 2 {
		goto b0
	}
	aS = ai
	aT = T
	aU = aR
	aV = T
	V = T
	cT = T
b1:
	gM = m.G1
	if gM == 2 {
		goto b2
	}
	bL = T
b3:
	gT = m.G1
	if gT == 0 {
		goto b4
	}
	L = cT
	cV = T
b5:
	gV = m.G1
	if gV == 0 {
		goto b6
	}
	bM = V
b7:
	gW = m.G1
	cX = 0
	if base.B2i32(gW == cX)|base.B2i32(bL == cX) != 0 {
		goto b8
	}
	bN = bM
b9:
	gZ = m.G1
	if gZ == 0 {
		bP = bN
		goto l
	}
	bO = bN
ca:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(bL == 1) != 0 {
		goto cb
	}
	cZ = bO
cc:
	bP = cZ
l:
	g3 = m.G1
	if g3 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hd = m.G1
	if hd == 1 {
		s = aR
		t = I
		u = n
		v = c
		w = l
		x = ai
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 7
		goto a
	}
	aW = c2
	goto bF
b0:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 24
	gF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(U)))
	gH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aS = gG
	aT = gH
	aU = gI
	aV = gJ
	V = gK
	cT = gL
	goto b1
n:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = c1
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = L
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 24
	c2 = 0
	goto m
b2:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bL = gS
	goto b3
b4:
	gU = m.G0
	cU = gU - 16
	m.G0 = cU
	L = cU
	cV = base.B2i32(V == 0)
	goto b5
b6:
	if cV != 0 {
		bO = V
		goto ca
	}
	dG = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if !(1000000 <= uint64(dG)) {
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
		jy = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(L))) = jy
		cW = base.I32_wrap_i64(dG) * 1000
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = cW
		bM = cW
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	bP = -1
	goto l
b8:
	m.StepsLeft = b - 1
	gX = Fn9577(m, aS, aT, aU, aV, L)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		c0 = bM
		c1 = 0
		goto n
	}
	bN = gX
	goto b9
cb:
	m.StepsLeft = b - 1
	g1 = Fn9577(m, aS, aT, aU, aV, 0)
	a = m.M
	b = m.StepsLeft
	cY = 1
	g2 = m.G1
	if g2 == cY {
		c0 = bO
		c1 = cY
		goto n
	}
	cZ = g1
	goto cc
cd:
	m.G0 = L + 16
	c2 = bP
	goto m
bG:
	c3 = base.B2i32(0 <= aW)
	if 0 <= aW {
		am = c3
		Y = I
		N = c
		O = ai
		goto c
	}
	c4 = c3
	goto bH
bJ:
	hg = *(*int32)(unsafe.Add(a, _consts[81]))
	c6 = base.B2i32(hg == 27)
	if c6 != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(c)))
		aX = hh
		goto bK
	}
	bU = c6
	bV = I
	a5 = 16797227
	bW = X
	goto i
bL:
	hj = m.G1
	if hj == 2 {
		goto ce
	}
	aY = aX
cf:
	hq = m.G1
	hr = m.G1
	if hr == 2 {
		goto cg
	}
	c7 = 0
ch:
	if base.B2i32(hq == 0)|base.B2i32(c7 == 0) != 0 {
		goto ci
	}
	c8 = aY
cj:
	hA = m.G1
	if hA == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hN = m.G1
	if hN == 1 {
		s = aX
		t = I
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 8
		goto a
	}
	bQ = db
	goto bM
ce:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aY = hp
	goto cf
cl:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + da
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = aY
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + da
	db = 0
	goto o
cg:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c7 = hx
	goto ch
ci:
	m.StepsLeft = b - 1
	hy = Fn3915(m, aY, 18080544)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cl
	}
	c8 = hy
	goto cj
ck:
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+24)))
	hB = *(*int32)(unsafe.Add(a, uint32(c9+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(c9+20)))
	db = base.B2i32(hB&(hC^-1)&10 != 0)
	goto o
bN:
	aZ = bQ
	goto bO
bP:
	if aZ != 0 {
		dd = aZ
		goto bT
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = hQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	hS = Fn7995(m, 2942, a0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		s = a0
		t = I
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 9
		goto a
	}
	dc = hS
	goto bS
bU:
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = hW
	a2 = hV
	goto bV
bW:
	de = 0
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	a3 = a1
	dg = de
cn:
	h5 = m.G1
	if h5 != 0 {
		goto co
	}
	bR = 2
cp:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto cq
	}
	dh = de
cr:
	if base.B2i32(h6 == 0)|base.B2i32(dh == 0) != 0 {
		goto cs
	}
	bS = a3
ct:
	ih = m.G1
	if ih == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	it = m.G1
	if it == 1 {
		s = a1
		t = a2
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 10
		goto a
	}
	aj = dk
	goto bX
cv:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a3
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bR
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	dk = 0
	goto p
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 8
	h2 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(df)))
	h4 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	a3 = h3
	dg = h4
	goto cn
co:
	bR = dg
	goto cp
cq:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dh = id
	goto cr
cs:
	m.StepsLeft = b - 1
	ie = Fn3915(m, a3, 18080544)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cv
	}
	bS = ie
	goto ct
cu:
	ii = *(*int32)(unsafe.Add(a, uint32(bS+248)))
	if ii != 0 {
		goto cw
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bS+244)))
	di = ij
cx:
	dk = di
	goto p
cw:
	di = bR
	goto cx
bY:
	dl = base.B2i32(aj == 2)
	if aj == 2 {
		cQ = dl
		bI = a2
		bJ = aj
		goto bz
	}
	dm = dl
	goto bZ
a4:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = al
	a4 = d + 16396
	goto a5
a6:
	m.StepsLeft = b - 1
	ix = Fn7995(m, 2939, a4)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		s = a4
		t = ak
		u = n
		v = c
		w = l
		x = al
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 11
		goto a
	}
	bT = ix
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(o+56))) = a5
	b3 = d
	goto g
a9:
	iC = *(*int32)(unsafe.Add(a, uint32(e)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+8)))
	a6 = iD
	goto ba
bb:
	do = 0
	iF = m.G1
	if iF == 2 {
		goto cy
	}
	bX = a6
	bY = h
	bZ = n
	dp = do
cz:
	iO = m.G1
	if iO == 2 {
		goto cA
	}
	dq = do
cB:
	iV = m.G1
	if iV == 0 {
		goto cC
	}
	b0 = bY
	a8 = bZ
	a9 = dp
cD:
	iX = m.G1
	dr = 0
	if base.B2i32(iX == dr)|base.B2i32(dq == dr) != 0 {
		goto cE
	}
	ba = a8
cF:
	i0 = m.G1
	if i0 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jb = m.G1
	if jb == 1 {
		s = a6
		t = Y
		u = n
		v = N
		w = l
		x = O
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 12
		goto a
	}
	an = dv
	goto bc
cy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 16
	iJ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(a7)))
	iL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bX = iK
	bY = iL
	bZ = iM
	dp = iN
	goto cz
cH:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 16
	dv = 0
	goto q
cA:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	dq = iU
	goto cB
cC:
	iW = m.G0
	Z = iW - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bY
	b0 = Z + 8
	a8 = Z + 4
	a9 = Z
	goto cD
cE:
	ds = 1
	m.StepsLeft = b - 1
	iY = Fn9602(m, bX, b0, ds, a8)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == ds {
		goto cH
	}
	ba = iY
	goto cF
cG:
	if ba != 0 {
		goto cI
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	du = i1
cJ:
	m.G0 = a9 + 16
	dv = du
	goto q
cI:
	if ba == 76 {
		goto cK
	}
	dt = ba
cL:
	*(*int32)(unsafe.Add(a, _consts[81])) = dt
	du = -1
	goto cJ
cK:
	dt = 8
	goto cL
bd:
	dw = base.B2i32(an < 0)
	if an < 0 {
		cB = dw
		K = an
		c = N
		J = O
		goto aG
	}
	dx = dw
	goto be
ac:
	jz = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = jz + base.I64_extend_i32_u(ao)
	dy = ao + q
	b1 = n - ao
	if b1 != 0 {
		cq = bc
		bA = ao
		n = b1
		aw = bd
		ax = be
		q = dy
		cr = h
		goto R
	}
	dz = b1
	b2 = dy
	goto ad
ae:
	bh = 0
	dA = base.B2i32(H < bh)
	if H < bh {
		goto cM
	}
	dH = base.I64_extend_i32_u(l)
cN:
	bi = f - dH
	if H < bh {
		ad = bc
		bv = dA
		bw = dz
		ae = bd
		bx = l
		af = be
		ag = b2
		ah = h
		f = bi
		P = E
		goto f
	}
	jf = base.B2i32(0 < bi)
	if 0 < bi {
		ad = bc
		bv = dA
		bw = jf
		ae = bd
		bx = l
		af = be
		ag = b2
		ah = h
		f = bi
		P = E
		goto f
	}
	goto af
cM:
	dH = bh
	goto cN
ag:
	ji = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(o+44))) = ji
	goto ah
ai:
	m.G0 = ap + 20496
	m.StepsLeft = b
	return 0
}
func Fn5425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, f, s, d, g, p, bb, at, bc, bd, Q, cv, cw, cx, cy, cz int32
	var cA, cB, t, cC, cD, au, be, R, av, c, cE, aw, S, ax, cF, h int32
	var bf, bg, J, ay, cG, cH, bh, az, cI, aA, cJ, bi, cK, K, bj, cL int32
	var T, w, aB, U, bk, bl, bm, V, cM, cN, aC, cO, aD, bn, aE, bo int32
	var aF, cP, W, cQ, cR, aG, cS, aH, bp, aI, bq, aJ, br, aK, L, aL int32
	var q, j, k, l, r, cT, X, cU, cV, aM, cW, aN, bs, aO, bt, bu int32
	var Y, cX, bv, cY, Z, aP, bw, n, aa, bx, cZ, u, c0, by, c1, c2 int32
	var aQ, bz, bA, c3, c4, c5, bB, c6, bC, c7, bD, c8, aR, aS, bE, N int32
	var bF, c9, da, ab, ac, db, bG, dc, dd, aT, de, bH, bI, df, bJ, bK int32
	var bL, bM, O, x, dg, dh, aU, di, aV, ad, bN, dj, bO, bP, aW, dk int32
	var aX, aY, ae, aZ, dl, bQ, dm, dn, do, bR, v, a0, P, y, dp, dq int32
	var dr, af, ds, dt, bS, du, dv, bT, ag, dw, bU, dx, dy, z, dz, bV int32
	var bW, ah, dA, dB, dC, bX, bY, a1, dD, ai, a2, bZ, aj, dE, b0, b1 int32
	var a3, b2, b3, b4, b5, dF, b6, b7, b8, A, dG, ak, al, am, dH, dI int32
	var dJ, an, dK, b9, a4, ca, dL, dM, ao, ap, a5, aq, ar, a6, dN, as int32
	var dO, dP, dQ, cb, a7, a8, a9, dR, cc, ba, dS, cd, ce, B, dT, C int32
	var D, E, F, G, H, I, dU, dV, dW, dX, dY, dZ, o, d0, d1, d2 int32
	var cf int64
	e = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	f = l0
	s = l1
	d = l2
	g = l3
	p = l4
	bb = e
	at = e
	bc = e
	bd = e
	Q = e
q:
	cv = m.G1
	if cv == 2 {
		goto r
	}
	t = e
s:
	cC = m.G1
	if cC == 0 {
		goto t
	}
	R = bb
	av = bc
	c = bd
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	Z = R
	aP = at
	bw = e
	n = av
	aa = Q
	bx = e
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	aR = Z
	aS = aP
	bE = bw
	N = aa
	bF = bx
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	ab = aR
	ac = aS
A:
	db = m.G1
	bG = 0
	if base.B2i32(db == bG)|base.B2i32(t == bG) != 0 {
		goto B
	}
	aT = p
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	bJ = aT
	bK = ab
	bL = ac
E:
	bM = bJ
	O = bK
	x = bL
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	ae = bM
	aZ = O
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	v = ae
	a0 = aZ
	P = x
	y = N
f:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	af = a0
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	ag = af
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(t == 2) != 0 {
		goto P
	}
	z = ag
Q:
	dz = m.G1
	if dz == 0 {
		goto R
	}
	ah = z
S:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 3) != 0 {
		goto T
	}
	bX = ah
U:
	bY = bX
	a1 = P
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	ak = d
	al = bY
	am = a1
X:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(t == 4) != 0 {
		goto Y
	}
	an = al
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	ao = ak
	ap = v
	a5 = an
	aq = am
	ar = n
	a6 = y
g:
	dN = m.G1
	if dN != 0 {
		goto ab
	}
	as = c + 28
ac:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(t == 5) != 0 {
		goto ad
	}
	cb = as
ae:
	a7 = cb
	a8 = aq
	a9 = ar
h:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	ce = a8
ag:
	B = ce
c:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 40
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f = cl
	s = cm
	d = cn
	g = co
	p = cp
	bb = cq
	at = cr
	bc = cu
	bd = cs
	Q = ct
	goto q
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = G
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 40
	m.StepsLeft = b
	return 0
r:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	t = cB
	goto s
t:
	cD = m.G0
	au = cD - 32
	m.G0 = au
	be = 1
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = be
	R = base.B2i32(d == 0)
	av = be
	c = au
	goto u
v:
	if R != 0 {
		ao = d
		ap = p
		a5 = R
		aq = at
		ar = av
		a6 = Q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aw & 32512
	if S == 20224 {
		goto ai
	}
	h = d
	bf = aw
aj:
	bg = 0
	J = 1
	ay = int32(uint32(bf)>>8)&127 - 76
	switch ay {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		aK = ay
		L = bg
		aL = e
		goto e
	default:
		q = h
		j = ay
		k = J
		l = bg
		r = e
	}
a:
	if d == q {
		Y = k
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+28)))
	X = cT
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	switch int32(uint32(cU)>>8)&127 - 43 {
	case 0:
		goto an
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ao
	case 45:
		goto ap
	}
	aO = 1
j:
	bt = aO
aq:
	if bt == 0 {
		Y = k
		goto i
	}
	bu = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	Y = bu
i:
	cX = base.B2i32(S != 20224)
	if S != 20224 {
		ao = d
		ap = p
		a5 = cX
		aq = j
		ar = Y
		a6 = l
		goto g
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	Z = base.B2i32(cY&1 == bv)
	aP = j
	bw = S
	n = Y
	aa = l
	bx = r
	goto w
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ax != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(ax)))
		h = ax
		bf = cF
		goto aj
	}
	q = 0
	j = aw
	k = 1
	l = Q
	r = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	q = h
	j = aK
	k = L
	l = L
	r = aL
	goto a
al:
	az = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = int32(uint32(cI)>>8)&127 - 76
	switch aA {
	case 0:
		goto ar
	default:
		q = h
		j = az
		k = J
		l = aA
		r = e
		goto a
	case 2:
		goto k
	}
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bh = cH & 32512
	aK = bh
	L = base.B2i32(bh != 11008)
	aL = e
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	cL = base.B2i32(bj&32512 != 11520)
	if bj&32512 != 11520 {
		q = h
		j = K
		k = J
		l = cL
		r = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(K+28)))
	w = base.B2i32(T != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if T != 0 {
		q = h
		j = K
		k = J
		l = T
		r = w
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if aB == 0 {
		goto as
	}
	U = aB
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U+24)))
	bl = 0
	bm = base.B2i32(bk == bl)
	if bm == bl {
		goto au
	}
av:
	aF = *(*int32)(unsafe.Add(a, uint32(U+32)))
	cP = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	W = cP
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	switch int32(uint32(cQ)>>8)&127 - 43 {
	case 0:
		goto ax
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ay
	case 45:
		goto az
	}
	aI = 1
l:
	bq = aI
aA:
	if bq != 0 {
		br = aF
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	if aJ != 0 {
		U = aJ
		goto at
	}
	q = h
	j = aJ
	k = w
	l = bm
	r = w
	goto a
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(az+24)))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = base.B2i32(bi&32512 != 11008)
	if bi&32512 != 11008 {
		q = h
		j = cK
		k = J
		l = aA
		r = e
		goto a
	}
	goto k
as:
	q = h
	j = aB
	k = 0
	l = T
	r = w
	goto a
m:
	aK = br
	L = 1
	aL = w
	goto e
au:
	V = bk
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	switch int32(uint32(cM)>>8)&127 - 43 {
	case 0:
		goto aC
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto aD
	case 45:
		goto aE
	}
	aE = 1
n:
	bo = aE
aF:
	if bo != 0 {
		br = U
		goto m
	}
	goto av
aD:
	bo = 0
	goto aF
aC:
	aC = V
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	m.StepsLeft = b - 1
	aD = Fn5446(m, cO)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		aE = aD
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aC+32)))
	if bn != 0 {
		aC = bn
		goto aG
	}
	aE = aD
	goto n
aE:
	cN = *(*int32)(unsafe.Add(a, uint32(V+24)))
	V = cN
	goto aB
ay:
	bq = 0
	goto aA
ax:
	aG = W
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.StepsLeft = b - 1
	aH = Fn5446(m, cS)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = aH
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	if bp != 0 {
		aG = bp
		goto aH
	}
	aI = aH
	goto l
az:
	cR = *(*int32)(unsafe.Add(a, uint32(W+24)))
	W = cR
	goto aw
ao:
	bt = 0
	goto aq
an:
	aM = X
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	m.StepsLeft = b - 1
	aN = Fn5446(m, cW)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		aO = aN
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	if bs != 0 {
		aM = bs
		goto aI
	}
	aO = aN
	goto j
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(X+24)))
	X = cV
	goto am
x:
	if Z != 0 {
		v = p
		a0 = Z
		P = aP
		y = aa
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(u+86))))
	by = c0 & 32
	if by != 0 {
		goto aJ
	}
	aQ = u
aK:
	cf = *(*int64)(unsafe.Add(a, uint32(aQ+16)))
	if cf&1 == 0 {
		goto aL
	}
	bz = aQ + 17
aM:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	c3 = base.B2i32(bA&32 == 0)
	if bA&32 == 0 {
		v = p
		a0 = u
		P = c3
		y = aa
		goto f
	}
	if by != 0 {
		goto aN
	}
	bB = u
aO:
	c6 = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	bC = 24
	c7 = *(*int32)(unsafe.Add(a, uint32(d+bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c7+bC)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	aR = u
	aS = 1
	bE = bD
	N = c6
	bF = base.B2i32(c8&32512 != 19456)
	goto y
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	aQ = c2
	goto aK
aL:
	bz = base.I32_wrap_i64(cf)
	goto aM
aN:
	c4 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	bB = c5
	goto aO
z:
	if bF != 0 {
		bM = p
		O = aR
		x = aS
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	ab = da
	ac = c + 28
	goto A
B:
	m.StepsLeft = b - 1
	dc = Fn5447(m, f, s, ab, ac, g, p)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		C = d
		D = p
		E = ab
		F = ac
		G = n
		H = N
		I = 0
		goto b
	}
	aT = dc
	goto C
D:
	bH = 1
	bI = f + 4
	df = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = df
	bL = aT<<(uint(bH)%32) | bH
	goto E
G:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dh | 8192
	aU = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(O+86))))
	if di&32 == aU {
		aX = aU
		aY = O
		goto o
	}
	aV = aU
	ad = O
	bN = f
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad+108)))
	if dj == bN {
		aX = aV
		aY = ad
		goto o
	}
	bO = aV + 1
	bP = *(*int32)(unsafe.Add(a, uint32(ad+104)))
	aW = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aW+86))))
	if dk&32 != 0 {
		aV = bO
		ad = aW
		bN = bP
		goto aP
	}
	aX = bO
	aY = aW
o:
	ae = aX
	aZ = aY
	goto H
I:
	m.StepsLeft = b - 1
	Fn5314(m, f, s, d, N, ae)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dm = m.G1
	if dm == bQ {
		C = d
		D = ae
		E = aZ
		F = x
		G = n
		H = N
		I = bQ
		goto b
	}
	goto J
K:
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == do {
		B = x
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR&1 == 0 {
		B = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bR | 4096
	B = x
	goto c
L:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dq | 2
	dr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = dr
	goto M
N:
	if af != 0 {
		ah = af
		goto S
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(dt - -64)))
	if bS != 0 {
		goto aQ
	}
	du = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+36)))
	bT = dv
aR:
	ag = bT
	goto O
aQ:
	bT = bS
	goto aR
P:
	bU = 0
	m.StepsLeft = b - 1
	dx = Fn5305(m, f, ag, -1, 14, bU, bU)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		C = d
		D = v
		E = ag
		F = P
		G = n
		H = y
		I = 2
		goto b
	}
	z = dx
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bV
	bW = bV + 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bY = z
	a1 = bW
	goto V
T:
	m.StepsLeft = b - 1
	dB = Fn5312(m, f, c, ah, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = v
		E = ah
		F = P
		G = n
		H = y
		I = 3
		goto b
	}
	bX = dB
	goto U
W:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		A = a1
		goto d
	}
	a2 = ai
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	dE = base.B2i32(bZ&-2 == 2)
	if bZ&-2 == 2 {
		goto aT
	}
	if aj != 0 {
		a2 = aj
		goto aS
	}
	A = dE
d:
	dG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = dG
	al = c + 28
	am = A
	goto X
aT:
	b0 = 0
	b1 = base.B2i32(aj == b0)
	if b1 == b0 {
		goto aU
	}
	b5 = b1
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dF != 2 {
		A = b5
		goto d
	}
	b6 = ai + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = base.B2i32(b7 != 30)
	if b7 != 30 {
		A = b8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = 32
	A = b8
	goto d
aU:
	a3 = aj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b3 = base.B2i32(b2&-2 == 2)
	if b2&-2 == 2 {
		A = b3
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if b4 != 0 {
		a3 = b4
		goto aW
	}
	b5 = b3
	goto aV
Y:
	m.StepsLeft = b - 1
	dI = Fn5447(m, f, s, ak, al, g, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		C = ak
		D = v
		E = al
		F = am
		G = n
		H = y
		I = 4
		goto b
	}
	an = dI
	goto Z
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b9 == 0 {
		a7 = an
		a8 = am
		a9 = n
		goto h
	}
	a4 = s + 12
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = b9
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = ca
	a7 = an
	a8 = a4
	a9 = n
	goto h
ab:
	as = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	dP = Fn5447(m, f, s, ao, as, g, ap)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		C = ao
		D = ap
		E = as
		F = aq
		G = ar
		H = a6
		I = 5
		goto b
	}
	cb = dP
	goto ae
af:
	cc = 1
	ba = a7<<(uint(cc)%32) | cc
	dS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 == dS {
		B = ba
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd&1 == 0 {
		B = ba
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd | 4096
	ce = ba
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bf, bg, bh, bi, bj, u, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, g, D, d, z, x, aA, aB, aC, ap, aq, O, bv, bw, bx int32
	var by, bz, bA, bB, i, bC, bD, aD, ar, aE, bE, bF, aF, as, P, h int32
	var bG, aG, bH, bI, e, bJ, bK, aH, aI, aJ, bL, bM, bN, aK, aL, bO int32
	var Q, R, f, bP, aM, bQ, aN, bR, E, bS, at, aO, bT, bU, S, T int32
	var b, U, bV, aP, bW, bX, F, bY, aQ, aR, bZ, b0, b1, V, W, v int32
	var b2, aS, b3, b4, G, b5, aT, b6, b7, X, Y, Z, b8, aU, b9, ca int32
	var H, cb, aV, cc, cd, aa, ab, ac, ce, aW, cf, cg, A, ch, aX, ci int32
	var cj, ad, ae, ck, aY, aZ, cl, cm, I, cn, a0, co, cp, a1, af, ag int32
	var B, ah, cq, a2, cr, cs, J, ct, a3, cu, cv, ai, aj, ak, cw, a4 int32
	var cx, cy, K, cz, a5, cA, a6, al, au, am, cB, a7, cC, cD, C, cE int32
	var av, cF, cG, an, ao, aw, cH, a8, cI, cJ, L, cK, ax, cL, cM, ay int32
	var az, a9, cN, ba, cO, cP, N, cQ, bb, bc, bd, j, k, l, n, o int32
	var p, q, r, s, t, cR, cS, cT, cU, cV, cW, w, cX, cY, cZ int32
	var be int64
	y = 0
	bf = m.G1
	if bf == 2 {
		goto b
	}
	g = l0
	D = l1
	d = l2
	z = l3
	x = l4
	aA = y
	aB = y
	aC = y
	ap = y
	aq = y
	O = y
c:
	bv = m.G1
	if bv == 2 {
		goto d
	}
	i = y
e:
	bC = m.G1
	if bC == 0 {
		goto f
	}
	as = aA
	P = aB
	h = aC
g:
	bG = m.G1
	aG = 0
	if base.B2i32(bG == aG)|base.B2i32(i == aG) != 0 {
		goto h
	}
	e = aq
i:
	bJ = m.G1
	if bJ == 0 {
		goto j
	}
	Q = as
	R = P
	f = ap
k:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto l
	}
	E = Q
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	S = D
	T = E
	b = R
	U = O
o:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 2) != 0 {
		goto p
	}
	F = T
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	V = S
	W = F
	v = U
s:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(i == 3) != 0 {
		goto t
	}
	G = W
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	X = V
	Y = z
	Z = G
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 4) != 0 {
		goto x
	}
	H = Z
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aa = X
	ab = Y
	ac = H
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 5) != 0 {
		goto B
	}
	A = ac
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ad = aa
	ae = ab
E:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 6) != 0 {
		goto F
	}
	I = A
G:
	cn = m.G1
	if cn == 0 {
		goto H
	}
	af = ad
	ag = ae
	B = x
	ah = I
I:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 7) != 0 {
		goto J
	}
	J = ah
K:
	ct = m.G1
	if ct == 0 {
		goto L
	}
	ai = af
	aj = ag
	ak = J
M:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 8) != 0 {
		goto N
	}
	K = ak
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	al = ai
	au = aj
	am = K
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(i == 9) != 0 {
		goto R
	}
	C = am
S:
	cE = m.G1
	if cE == 0 {
		goto T
	}
	an = al
	ao = au
	aw = B
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 10) != 0 {
		goto V
	}
	L = C
W:
	cK = m.G1
	if cK == 0 {
		goto X
	}
	ay = an
	az = d
	a9 = aw
Y:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 11) != 0 {
		goto Z
	}
	N = g
aa:
	cQ = m.G1
	if cQ == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c
	return
b:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 44
	bj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	br = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = bk
	D = bu
	d = bl
	z = bm
	x = bn
	aA = bo
	aB = bp
	aC = bq
	ap = br
	aq = bs
	O = bt
	goto c
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = c
	return
d:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	i = bB
	goto e
f:
	bD = m.G0
	aD = bD - 112
	m.G0 = aD
	ar = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bE = base.B2i32(aE&16 == ar)
	if aE&16 == ar {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aF = bF
ae:
	as = bE
	P = aF + 44
	h = aD
	goto g
ad:
	aF = ar
	goto ae
h:
	m.StepsLeft = c - 1
	bH = Fn5309(m, P, 36)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = D
		k = d
		l = z
		n = x
		o = as
		p = P
		q = ap
		r = aq
		s = O
		t = 0
		goto a
	}
	e = bH
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aH = bK + 68
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	be = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = be
	*(*int64)(unsafe.Add(a, uint32(e+16))) = be
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aI
	aJ = e + 32
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bM = bL & 192
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bM)
	if d != 0 {
		goto af
	}
	aK = -1
ag:
	aL = d + 20
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = bO
	R = aK
	f = aL
	goto k
af:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = bN >> 15
	goto ag
l:
	aM = 0
	m.StepsLeft = c - 1
	bQ = Fn5305(m, g, R, Q, 18, aM, aM)
	a = m.M
	c = m.StepsLeft
	aN = 1
	bR = m.G1
	if bR == aN {
		j = D
		k = d
		l = z
		n = x
		o = Q
		p = R
		q = f
		r = e
		s = O
		t = aN
		goto a
	}
	E = bQ
	goto m
n:
	at = D + 12
	aO = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aO
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = E
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = e
	S = bU >> 15
	T = bT
	b = at
	U = h + 96
	goto o
p:
	aP = 1
	m.StepsLeft = c - 1
	bW = Fn5308(m, g, S, T, 21, aP, U)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == aP {
		j = S
		k = d
		l = z
		n = x
		o = T
		p = b
		q = f
		r = e
		s = U
		t = 2
		goto a
	}
	F = bW
	goto q
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = F
	aR = e + 28
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 3
	V = b1 >> 15
	W = b0
	v = h + 80
	goto s
t:
	aS = 1
	m.StepsLeft = c - 1
	b3 = Fn5308(m, g, V, W, 16, aS, v)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == aS {
		j = V
		k = d
		l = z
		n = x
		o = W
		p = b
		q = f
		r = e
		s = v
		t = 3
		goto a
	}
	G = b3
	goto u
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = G
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = z
	X = b7 >> 15
	Y = h - -64
	Z = b6
	goto w
x:
	aU = 1
	m.StepsLeft = c - 1
	b9 = Fn5308(m, g, X, Z, 7, aU, Y)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == aU {
		j = X
		k = d
		l = Y
		n = x
		o = Z
		p = b
		q = f
		r = e
		s = v
		t = 4
		goto a
	}
	H = b9
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = H
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 7
	aa = cd >> 15
	ab = h + 48
	ac = cc
	goto A
B:
	aW = 1
	m.StepsLeft = c - 1
	cf = Fn5308(m, g, aa, ac, 59, aW, ab)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == aW {
		j = aa
		k = d
		l = ab
		n = x
		o = ac
		p = b
		q = f
		r = e
		s = v
		t = 5
		goto a
	}
	A = cf
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = A
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = cj >> 15
	ae = ci
	goto E
F:
	aY = 0
	aZ = 1
	m.StepsLeft = c - 1
	cl = Fn5346(m, g, ad, ae, 173, 5, aY, aZ, aY)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == aZ {
		j = ad
		k = d
		l = ae
		n = x
		o = A
		p = b
		q = f
		r = e
		s = v
		t = 6
		goto a
	}
	I = cl
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(a0+4))) = I
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = x << 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a1 + 5
	af = cp >> 15
	ag = h + 32
	B = a1
	ah = co
	goto I
J:
	a2 = 1
	m.StepsLeft = c - 1
	cr = Fn5308(m, g, af, ah, 60, a2, ag)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == a2 {
		j = af
		k = d
		l = ag
		n = B
		o = ah
		p = b
		q = f
		r = e
		s = v
		t = 7
		goto a
	}
	J = cr
	goto K
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(J+8))) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(a3+4))) = J
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ai = cv >> 15
	aj = h + 16
	ak = cu
	goto M
N:
	a4 = 1
	m.StepsLeft = c - 1
	cx = Fn5308(m, g, ai, ak, 7, a4, aj)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == a4 {
		j = ai
		k = d
		l = aj
		n = B
		o = ak
		p = b
		q = f
		r = e
		s = v
		t = 8
		goto a
	}
	K = cx
	goto O
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(K+8))) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(a5+4))) = K
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 9
	al = a6 >> 15
	au = a6
	am = cA
	goto Q
R:
	a7 = 1
	m.StepsLeft = c - 1
	cC = Fn5308(m, g, al, am, 60, a7, h)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == a7 {
		j = al
		k = d
		l = au
		n = B
		o = am
		p = b
		q = f
		r = e
		s = v
		t = 9
		goto a
	}
	C = cC
	goto S
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(av+4))) = C
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	an = cG >> 15
	ao = cF
	aw = av
	goto U
V:
	a8 = 0
	m.StepsLeft = c - 1
	cI = Fn5305(m, g, an, ao, 9, a8, a8)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = an
		k = d
		l = ao
		n = aw
		o = C
		p = b
		q = f
		r = e
		s = v
		t = 10
		goto a
	}
	L = cI
	goto W
X:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(L+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = L
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = cL >> 15
	az = cM
	a9 = ax
	goto Y
Z:
	ba = 0
	m.StepsLeft = c - 1
	cO = Fn5305(m, g, ay, az, 9, ba, ba)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = ay
		k = az
		l = ao
		n = a9
		o = L
		p = b
		q = f
		r = e
		s = v
		t = 11
		goto a
	}
	N = cO
	goto aa
ab:
	bb = 8
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(N+bb))) = bc
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(e+bb))) = N
	*(*int32)(unsafe.Add(a, uint32(N+bd))) = e
	m.G0 = h + 112
	goto ac
}
func Fn5803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dW, dX, dY, dZ, d0, y, d1, d2, d3, d4, d5, d6, ag, z, be int32
	var b8, b9, V, d7, d8, d9, ea, eb, ec, ed, d, ee, ef, ca, e, ah int32
	var eg, eh, cb, cc, aw, A, ai, ei, cd, bf, ej, ce, bg, ek, el, em int32
	var en, eo, bh, ep, eq, er, aj, cf, cg, es, et, eu, ev, ew, ex, ey int32
	var ch, ez, ci, eA, ax, ay, eB, cj, bi, eC, eD, K, eE, bj, ck, eF int32
	var cl, cm, eG, eH, eI, eJ, eK, eL, bk, eM, eN, eO, cn, eP, bl, eQ int32
	var bm, ak, eR, az, co, bn, cp, u, f, L, eS, al, eT, eU, cq, am int32
	var c, eV, aA, eW, cr, eX, aB, aC, eY, bo, eZ, e0, e1, e2, e3, W int32
	var e4, e5, e6, e7, e8, e9, bp, aD, aE, aF, cs, ct, fa, fb, fc, fd int32
	var fe, ff, fg, bq, fh, fi, br, cu, fj, fk, fl, aG, aH, bs, fm, cv int32
	var cw, fn, fo, B, fp, fq, cx, aI, aJ, bt, fr, cy, cz, cA, fs, cB int32
	var cC, cD, cE, ft, cF, fu, fv, cG, cH, cI, cJ, fw, fx, fy, fz, fA int32
	var fB, X, fC, fD, fE, cK, cL, fF, s, fG, cM, aK, an, fH, cN, fI int32
	var bu, bv, fJ, fK, fL, cO, cP, aL, fM, cQ, fN, aM, ao, fO, bw, fP int32
	var fQ, fR, fS, fT, Y, fU, fV, fW, fX, fY, fZ, bx, aN, aO, aP, cR int32
	var cS, f0, f1, f2, f3, f4, f5, f6, by, f7, f8, bz, cT, f9, ga, gb int32
	var aQ, aR, bA, gc, cU, cV, gd, ge, C, gf, gg, cW, aS, aT, bB, gh int32
	var cX, cY, cZ, gi, c0, c1, c2, c3, gj, c4, gk, gl, c5, c6, c7, c8 int32
	var gm, gn, gp, gq, gr, gs, Z, gt, gu, gv, c9, gw, q, gx, gy, da int32
	var bC, gz, gA, gB, ap, D, db, aa, gC, dc, ab, gD, gE, gF, bD, gG int32
	var gH, gI, dd, bE, aq, aU, aV, gJ, aW, gK, bF, gL, gM, gN, gO, gP int32
	var bG, gQ, gR, gS, ar, de, df, gT, gU, gV, gW, gX, gY, gZ, dg, g0 int32
	var dh, g1, aX, aY, g2, di, bH, g3, g4, N, g5, bI, dj, g6, dk, dl int32
	var g7, g8, g9, ha, hb, hc, bJ, hd, he, hf, dm, hg, aZ, hh, hi, hj int32
	var hk, hl, hm, dn, hn, ho, a0, bK, hp, hq, hr, hs, ht, hu, hv, hw int32
	var do, hx, hy, dp, hz, hA, hB, hC, hD, hE, hF, dq, hG, hH, hI, dr int32
	var hJ, bL, hK, a1, a2, a3, a4, hL, ds, hM, hN, hO, hP, hQ, dt, hR int32
	var bM, hS, hT, hU, hV, hW, hX, hY, bN, hZ, du, h0, h1, a5, h2, h3 int32
	var dv, h4, dw, h5, dx, dy, h6, h7, h8, h9, ia, ib, dz, ic, id, ie int32
	var dA, ig, bO, ih, O, P, Q, R, ii, ij, ik, il, im, in, io, bP int32
	var ip, iq, ir, v, dB, dC, is, it, iu, iv, iw, ix, iy, dD, iz, dE int32
	var as, iA, iB, iC, a6, bQ, bR, iD, dF, dG, iE, iF, dH, iG, iH, iI int32
	var iJ, iK, iL, iM, bS, iN, iO, iP, dI, iQ, bT, iR, S, T, w, E int32
	var F, iS, a7, at, iT, iU, iV, iW, iX, a8, iY, dJ, iZ, i0, bU, i1 int32
	var bV, bW, a9, bX, bY, i2, dK, i3, i4, i5, i6, i7, i8, i9, dL, ja int32
	var jb, jc, jd, je, jf, jg, dM, jh, ji, bZ, jj, dN, dO, jk, jl, jm int32
	var jn, jo, jp, jq, dP, jr, js, jt, ju, jv, jw, jx, g, jy, h, i int32
	var j, k, l, n, jz, jA, jB, jC, jD, jE, G, jF, jG, jH int32
	var dQ, jI, jJ, t, r, dR, ac, jK, dS, x, b0, dT, b1, b2, ba, au float64
	var dU, ad, b3, b4, dV, U, bb, bc, av, bd, jL, b5, ae, af, H, I float64
	var b6, b7, o, p float64
	J = 0
	dQ = float64(0)
	dW = m.G1
	if dW == 2 {
		goto x
	}
	ag = l0
	z = l1
	be = l2
	b8 = J
	b9 = J
	V = J
	t = dQ
	r = dQ
y:
	d7 = m.G1
	if d7 == 2 {
		goto z
	}
	d = J
A:
	ee = m.G1
	if ee == 0 {
		goto B
	}
	e = b8
	ah = b9
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	aw = ag
	A = z
	ai = be
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	bf = aw
G:
	ej = m.G1
	ce = 0
	if base.B2i32(ej == ce)|base.B2i32(d == ce) != 0 {
		goto H
	}
	bl = ai
I:
	eQ = m.G1
	if eQ == 0 {
		g = bl
		goto b
	}
	bm = bf
	ak = bl
h:
	eR = m.G1
	if eR == 0 {
		goto J
	}
	u = bm
	f = A
	L = ak
K:
	eS = m.G1
	if eS != 0 {
		goto L
	}
	al = base.B2i32(f == 0)
M:
	eT = m.G1
	if eT == 0 {
		goto N
	}
	am = al
	c = V
O:
	eV = m.G1
	if eV == 0 {
		goto P
	}
	aA = L
Q:
	eW = m.G1
	if eW == 0 {
		goto R
	}
	aB = aA
	aC = am
S:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 1) != 0 {
		goto T
	}
	s = aB
U:
	fG = m.G1
	if fG == 0 {
		goto V
	}
	aK = u
	an = aC
	ac = t
W:
	fH = m.G1
	if fH == 0 {
		goto X
	}
	bv = aK
Y:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 2) != 0 {
		goto Z
	}
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	cP = bv
	dS = ac
ac:
	aL = cP
	x = dS
e:
	fM = m.G1
	if fM == 0 {
		goto ad
	}
	aM = aL
	ao = f
	ba = x
	au = r
ae:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
	q = s
ag:
	gx = m.G1
	if gx == 0 {
		goto ah
	}
	bC = aM
ai:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 4) != 0 {
		goto aj
	}
ak:
	gB = m.G1
	if gB == 0 {
		g = q
		goto b
	}
	ap = bC
	D = ao
	db = q
	aa = an
	dU = ba
	ad = au
al:
	gC = m.G1
	if gC == 0 {
		goto am
	}
	ab = db
	b4 = dU
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	bD = ap
ap:
	gG = m.G1
	if gG == 0 {
		goto aq
	}
	bE = bD
	aq = D
	aU = ab
	aV = aa
	bb = b4
	bc = ad
ar:
	gJ = m.G1
	if gJ != 0 {
		goto as
	}
	aW = bE >> 1
at:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	aZ = aW
av:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(d == 7) != 0 {
		goto aw
	}
	bL = aU
ax:
	hK = m.G1
	if hK == 0 {
		g = bL
		goto b
	}
	a1 = aZ
	a2 = aq
	a3 = bL
	a4 = aV
	av = bb
	bd = bc
i:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	bO = a3
az:
	ih = m.G1
	if ih == 0 {
		g = bO
		goto b
	}
	O = a1
	P = a2
	Q = bO
	R = a4
	ae = av
	af = bd
aA:
	ii = m.G1
	if ii == 0 {
		goto aB
	}
aC:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
	bT = Q
aE:
	iR = m.G1
	if iR == 0 {
		g = bT
		goto b
	}
	S = O
	T = P
	w = bT
	E = R
	F = c
	H = ae
	I = af
c:
	iS = m.G1
	if iS == 0 {
		goto aF
	}
	a7 = S
	at = T
aG:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
aI:
	iV = m.G1
	if iV == 0 {
		goto aJ
	}
	a8 = a7
aK:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
	bU = w
aM:
	i1 = m.G1
	if i1 == 0 {
		g = bU
		goto b
	}
	bV = a8
	bW = at
	a9 = bU
	bX = E
	bY = F
	b6 = H
	b7 = I
j:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
aO:
	jx = m.G1
	if jx == 0 {
		goto aP
	}
	g = a9
b:
	jy = m.G1
	if jy == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 40
	d0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jI = *(*float64)(unsafe.Add(a, uint32(y)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	jJ = *(*float64)(unsafe.Add(a, uint32(y)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ag = d1
	z = d6
	be = d2
	b8 = d3
	b9 = d4
	V = d5
	t = jI
	r = jJ
	goto y
a:
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = n
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 4
	jE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	*(*float64)(unsafe.Add(a, uint32(G)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = l
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 40
	m.StepsLeft = b
	return 0
z:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	d = ed
	goto A
B:
	ef = m.G0
	ca = ef - 16
	m.G0 = ca
	e = ca
	ah = base.B2i32(z&1 == 0)
	goto C
D:
	if ah != 0 {
		u = ag
		f = z
		L = be
		goto K
	}
	eh = base.B2i32(z == 1)
	if z == 1 {
		bV = ag
		bW = z
		a9 = eh
		bX = ah
		bY = V
		b6 = t
		b7 = r
		goto j
	}
	cb = 1
	cc = ag >> (uint(cb) % 32)
	aw = base.B2i32(cc != -1073741824)
	A = z >> (uint(cb) % 32)
	ai = cc
	goto E
F:
	if aw != 0 {
		bm = aw
		ak = ai
		goto h
	}
	cd = base.B2i32(A != -1)
	if A != -1 {
		bm = cd
		ak = ai
		goto h
	}
	bf = cd
	goto G
H:
	bg = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	aj = 1073741824
	cf = bg
	cg = bg
aS:
	es = m.G1
	if es == 2 {
		goto aT
	}
	ch = bg
aU:
	ez = m.G1
	if ez == 0 {
		goto aV
	}
	ax = cf
	ay = cg
aW:
	eB = m.G1
	cj = 0
	if base.B2i32(eB == cj)|base.B2i32(ch == cj) != 0 {
		goto aX
	}
	K = ax
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		h = bf
		i = A
		j = ai
		k = ah
		l = V
		o = t
		p = r
		n = 0
		goto a
	}
	bl = cn
	goto I
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bh)))
	eq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	aj = ep
	cf = eq
	cg = er
	goto aS
a0:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = ay
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	cn = 0
	goto k
aT:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ch = ey
	goto aU
aV:
	ci = aj >> 31
	eA = *(*int32)(unsafe.Add(a, _consts[85]))
	ax = eA
	ay = ci ^ aj - ci
	goto aW
aX:
	bi = 1
	m.StepsLeft = b - 1
	eC = Fn3147(m, ax, bi, bi)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bi {
		goto a0
	}
	K = eC
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if bj&16384 != 0 {
		goto a1
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = ay
	cl = bj
	cm = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = cm
	if aj < 0 {
		goto a3
	}
a4:
	cn = K
	goto k
a1:
	ck = bj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	cl = ck
	cm = ay
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(K))) = cl & -8193
	goto a4
J:
	az = base.I32_div_s(ak, A)
	co = ak - A*az
	if 0 < A {
		goto a5
	}
	if co <= 0 {
		bn = az
		goto l
	}
a6:
	bn = az - 1
l:
	cp = 1
	g = bn<<(uint(cp)%32) | cp
	goto b
a5:
	if co < 0 {
		goto a6
	}
	bn = az
	goto l
L:
	al = ah
	goto M
N:
	if al != 0 {
		S = u
		T = f
		w = L
		E = al
		F = V
		H = t
		I = r
		goto c
	}
	if f&2 != 0 {
		S = u
		T = f
		w = L
		E = al
		F = V
		H = t
		I = r
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(f)))
	cq = eU & 31
	am = cq
	c = cq - 4
	goto O
P:
	switch c {
	case 0:
	default:
		O = u
		P = f
		Q = L
		R = am
		ae = t
		af = r
		goto aA
	case 6:
		bE = u
		aq = f
		aU = L
		aV = am
		bb = t
		bc = r
		goto ar
	}
	aA = base.B2i32(L != 47)
	goto Q
R:
	if aA != 0 {
		ap = u
		D = f
		db = aA
		aa = am
		dU = t
		ad = r
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cr
	eX = *(*int32)(unsafe.Add(a, _consts[86]))
	aB = cr
	aC = eX
	goto S
T:
	bo = 0
	eZ = m.G1
	if eZ == 2 {
		goto a7
	}
	bp = aB
	aD = aC
	aE = 4
	aF = 20
	cs = bo
	ct = bo
a8:
	fa = m.G1
	if fa == 2 {
		goto a9
	}
	bq = bo
ba:
	fh = m.G1
	if fh == 0 {
		goto bb
	}
	aG = bp
	aH = cs
	bs = ct
bc:
	fm = m.G1
	cv = 0
	if base.B2i32(fm == cv)|base.B2i32(bq == cv) != 0 {
		goto bd
	}
	B = aG
be:
	fp = m.G1
	fq = m.G1
	if fq != 0 {
		goto bf
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if B&3 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI&31 != 26 {
		goto f
	}
	if aI&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aI & -131078
	cz = aI
	cA = cx
bg:
	fs = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	cB = cz
	cC = cA
	cD = base.B2i32(fs&64 == 0)
bh:
	if cD != 0 {
		goto bi
	}
	cE = 1
bj:
	if cE != 0 {
		goto bk
	}
bl:
	fv = m.G1
	if fv == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cL = 1
	fF = m.G1
	if fF == cL {
		h = u
		i = f
		j = aB
		k = aC
		l = c
		o = t
		p = r
		n = cL
		goto a
	}
	s = cK
	goto U
a7:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bp = e4
	aD = e9
	aE = e5
	aF = e6
	cs = e7
	ct = e8
	goto a8
n:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cJ
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(X))) = cG
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bs
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	cK = 0
	goto m
a9:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bq = fg
	goto ba
bb:
	fi = m.G0
	br = fi - 16
	m.G0 = br
	cu = 12
	fj = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+cu)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+328)))
	aG = fl
	aH = br
	bs = br + cu
	goto bc
bd:
	cw = 1
	m.StepsLeft = b - 1
	fn = Fn4354(m, aG, aD, aE, cw, aF, bs)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == cw {
		cG = aG
		cH = aE
		cI = aF
		cJ = 0
		goto n
	}
	B = fn
	goto be
bf:
	cB = aE
	cC = aF
	cD = aD
	goto bh
f:
	aJ = int32(uint32(cx-12) >> 2)
	bt = 127
	fr = base.B2i32(uint32(aJ) < uint32(bt))
	if uint32(aJ) < uint32(bt) {
		goto bn
	}
	cy = bt
bo:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cy<<19 | 1610612736
	cz = fr
	cA = aJ
	goto bg
bn:
	cy = aJ
	goto bo
bi:
	cE = fp
	goto bj
bk:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bq == 1) != 0 {
		goto bp
	}
bq:
	goto bl
bp:
	m.StepsLeft = b - 1
	Fn4355(m, B)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fu = m.G1
	if fu == cF {
		cG = B
		cH = cB
		cI = cC
		cJ = cF
		goto n
	}
	goto bq
bm:
	m.G0 = aH + 16
	cK = B
	goto m
V:
	cM = s + 12
	dR = base.F64_convert_i32_s(u >> 1)
	*(*float64)(unsafe.Add(a, uint32(cM))) = dR
	aK = base.B2i32(s == 0)
	an = cM
	ac = dR
	goto W
X:
	if aK != 0 {
		aL = aK
		x = ac
		goto e
	}
	cN = s & 3
	if cN != 0 {
		aL = cN
		x = ac
		goto e
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bu = fI & 8
	if bu != 0 {
		aL = bu
		x = ac
		goto e
	}
	bv = bu
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8322(m, s)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = bv
		i = f
		j = s
		k = an
		l = c
		o = ac
		p = r
		n = 2
		goto a
	}
	goto aa
ab:
	cO = s + 12
	jK = *(*float64)(unsafe.Add(a, uint32(cO)))
	cP = cO
	dS = jK
	goto ac
ad:
	b0 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	if base.F64_ne(b0, float64(0)) != 0 {
		goto br
	}
	if base.F64_eq(x, float64(0)) != 0 {
		b1 = x
		b2 = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	dT = base.F64_mul(x, base.F64_copysign(float64(1), b0))
	b1 = dT
	b2 = base.F64_mul(dT, math.Float64frombits(uint64(0x7ff0000000000000)))
o:
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cQ
	fN = *(*int32)(unsafe.Add(a, _consts[86]))
	aM = cQ
	ao = fN
	ba = b1
	au = b2
	goto ae
br:
	b1 = x
	b2 = base.F64_div(x, b0)
	goto o
af:
	bw = 0
	fP = m.G1
	if fP == 2 {
		goto bs
	}
	bx = aM
	aN = ao
	aO = 4
	aP = 20
	cR = bw
	cS = bw
bt:
	f0 = m.G1
	if f0 == 2 {
		goto bu
	}
	by = bw
bv:
	f7 = m.G1
	if f7 == 0 {
		goto bw
	}
	aQ = bx
	aR = cR
	bA = cS
bx:
	gc = m.G1
	cU = 0
	if base.B2i32(gc == cU)|base.B2i32(by == cU) != 0 {
		goto by
	}
	C = aQ
bz:
	gf = m.G1
	gg = m.G1
	if gg != 0 {
		goto bA
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if C&3 != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aS&31 != 26 {
		goto g
	}
	if aS&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aS & -131078
	cY = aS
	cZ = cW
bB:
	gi = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	c0 = cY
	c1 = cZ
	c2 = base.B2i32(gi&64 == 0)
bC:
	if c2 != 0 {
		goto bD
	}
	c3 = 1
bE:
	if c3 != 0 {
		goto bF
	}
bG:
	gl = m.G1
	if gl == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gw = m.G1
	if gw == 1 {
		h = aM
		i = ao
		j = s
		k = an
		l = c
		o = ba
		p = au
		n = 3
		goto a
	}
	q = c9
	goto ag
bs:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 24
	fT = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(Y)))
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bx = fU
	aN = fZ
	aO = fV
	aP = fW
	cR = fX
	cS = fY
	goto bt
q:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = c8
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bA
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 24
	c9 = 0
	goto p
bu:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	by = f6
	goto bv
bw:
	f8 = m.G0
	bz = f8 - 16
	m.G0 = bz
	cT = 12
	f9 = *(*int32)(unsafe.Add(a, uint32(bx+28)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+cT)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+328)))
	aQ = gb
	aR = bz
	bA = bz + cT
	goto bx
by:
	cV = 1
	m.StepsLeft = b - 1
	gd = Fn4354(m, aQ, aN, aO, cV, aP, bA)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cV {
		c5 = aQ
		c6 = aO
		c7 = aP
		c8 = 0
		goto q
	}
	C = gd
	goto bz
bA:
	c0 = aO
	c1 = aP
	c2 = aN
	goto bC
g:
	aT = int32(uint32(cW-12) >> 2)
	bB = 127
	gh = base.B2i32(uint32(aT) < uint32(bB))
	if uint32(aT) < uint32(bB) {
		goto bI
	}
	cX = bB
bJ:
	*(*int32)(unsafe.Add(a, uint32(C+8))) = cX<<19 | 1610612736
	cY = gh
	cZ = aT
	goto bB
bI:
	cX = aT
	goto bJ
bD:
	c3 = gf
	goto bE
bF:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(by == 1) != 0 {
		goto bK
	}
bL:
	goto bG
bK:
	m.StepsLeft = b - 1
	Fn4355(m, C)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	gk = m.G1
	if gk == c4 {
		c5 = C
		c6 = c0
		c7 = c1
		c8 = c4
		goto q
	}
	goto bL
bH:
	m.G0 = aR + 16
	c9 = C
	goto p
ah:
	*(*float64)(unsafe.Add(a, uint32(q+12))) = au
	if q == 0 {
		g = q
		goto b
	}
	if q&3 != 0 {
		g = q
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	da = gy & 8
	if da != 0 {
		g = q
		goto b
	}
	bC = da
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8322(m, q)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = bC
		i = ao
		j = q
		k = an
		l = c
		o = ba
		p = au
		n = 4
		goto a
	}
	goto ak
am:
	b3 = *(*float64)(unsafe.Add(a, uint32(D+12)))
	dc = base.F64_eq(b3, float64(0))
	if dc != 0 {
		bV = ap
		bW = D
		a9 = dc
		bX = aa
		bY = c
		b6 = b3
		b7 = ad
		goto j
	}
	ab = 1
	b4 = b3
	goto an
ao:
	m.StepsLeft = b - 1
	gE = Fn5803(m, ap, D, 47)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		h = ap
		i = D
		j = ab
		k = aa
		l = c
		o = b4
		p = ad
		n = 5
		goto a
	}
	bD = gE
	goto ap
aq:
	dV = *(*float64)(unsafe.Add(a, uint32(bD+12)))
	if base.F64_eq(dV, float64(0)) != 0 {
		g = ab
		goto b
	}
	U = base.F64_floor(dV)
	gH = base.B2i32(base.F64_lt(U, float64(1.073741824e+09)) == 0)
	if base.F64_lt(U, float64(1.073741824e+09)) == 0 {
		a1 = gH
		a2 = D
		a3 = ab
		a4 = aa
		av = U
		bd = ad
		goto i
	}
	gI = base.B2i32(base.F64_ge(U, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(U, float64(-1.073741824e+09)) == 0 {
		a1 = gI
		a2 = D
		a3 = ab
		a4 = aa
		av = U
		bd = ad
		goto i
	}
	dd = 1
	g = base.I32_trunc_sat_f64_s(U)<<(uint(dd)%32) | dd
	goto b
as:
	aW = bE
	goto at
au:
	bF = 0
	gL = m.G1
	if gL == 2 {
		goto bM
	}
	ar = aW
	de = bF
	df = bF
bN:
	gT = m.G1
	if gT == 2 {
		goto bO
	}
	dg = bF
bP:
	g0 = m.G1
	if g0 == 0 {
		goto bQ
	}
	aX = de
	aY = df
bR:
	g2 = m.G1
	di = 0
	if base.B2i32(g2 == di)|base.B2i32(dg == di) != 0 {
		goto bS
	}
	N = aX
bT:
	g5 = m.G1
	if g5 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hg = m.G1
	if hg == 1 {
		h = aW
		i = aq
		j = aU
		k = aV
		l = c
		o = bb
		p = bc
		n = 6
		goto a
	}
	aZ = dm
	goto av
bM:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 12
	gP = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	gR = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ar = gQ
	de = gR
	df = gS
	goto bN
bV:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ar
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = aY
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	dm = 0
	goto r
bO:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	dg = gZ
	goto bP
bQ:
	dh = ar >> 31
	g1 = *(*int32)(unsafe.Add(a, _consts[85]))
	aX = g1
	aY = dh ^ ar - dh
	goto bR
bS:
	bH = 1
	m.StepsLeft = b - 1
	g3 = Fn3147(m, aX, bH, bH)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == bH {
		goto bV
	}
	N = g3
	goto bT
bU:
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	if bI&16384 != 0 {
		goto bW
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = aY
	dk = bI
	dl = 1
bX:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = dl
	if ar < 0 {
		goto bY
	}
bZ:
	dm = N
	goto r
bW:
	dj = bI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	dk = dj
	dl = aY
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(N))) = dk & -8193
	goto bZ
aw:
	hi = m.G1
	if hi == 2 {
		goto b0
	}
	a0 = aZ
	bK = aq
b1:
	hp = m.G1
	hq = m.G1
	if hq == 2 {
		goto b2
	}
	do = 0
b3:
	if base.B2i32(hp == 0)|base.B2i32(do == 0) != 0 {
		goto b4
	}
	dp = a0
b5:
	hz = m.G1
	if hz == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hJ = m.G1
	if hJ == 1 {
		h = aZ
		i = aq
		j = aU
		k = aV
		l = c
		o = bb
		p = bc
		n = 7
		goto a
	}
	bL = dr
	goto ax
b0:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(dn)))
	ho = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	a0 = hn
	bK = ho
	goto b1
b7:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a0
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = bK
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 8
	dr = 0
	goto s
b2:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	do = hw
	goto b3
b4:
	m.StepsLeft = b - 1
	hx = Fn3214(m, a0, bK, 47)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto b7
	}
	dp = hx
	goto b5
b6:
	dr = dp
	goto s
ay:
	ds = 0
	hM = m.G1
	if hM == 2 {
		goto b8
	}
	b5 = av
	bM = ds
b9:
	hS = m.G1
	if hS == 2 {
		goto ca
	}
	bN = ds
cb:
	hZ = m.G1
	du = 0
	if base.B2i32(hZ == du)|base.B2i32(bN == du) != 0 {
		goto cc
	}
	a5 = bM
cd:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bN == 1) != 0 {
		goto ce
	}
	dw = a5
cf:
	h5 = m.G1
	if h5 == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ig = m.G1
	if ig == 1 {
		h = a1
		i = a2
		j = a3
		k = a4
		l = c
		o = av
		p = bd
		n = 8
		goto a
	}
	bO = dA
	goto az
b8:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 12
	hQ = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(hQ)))
	jL = *(*float64)(unsafe.Add(a, uint32(dt)))
	hR = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	b5 = jL
	bM = hR
	goto b9
u:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = dy
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*float64)(unsafe.Add(a, uint32(dz))) = b5
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dx
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 12
	dA = 0
	goto t
ca:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	bN = hY
	goto cb
cc:
	m.StepsLeft = b - 1
	h0 = Fn3194(m, b5)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		dx = bM
		dy = 0
		goto u
	}
	a5 = h0
	goto cd
ce:
	m.StepsLeft = b - 1
	h3 = Fn3162(m, a5)
	a = m.M
	b = m.StepsLeft
	dv = 1
	h4 = m.G1
	if h4 == dv {
		dx = a5
		dy = dv
		goto u
	}
	dw = h3
	goto cf
cg:
	dA = dw
	goto t
aB:
	if O&-2 != 2 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	if Q != 47 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	if R != 15 {
		S = O
		T = P
		w = Q
		E = R
		F = c
		H = ae
		I = af
		goto c
	}
	goto aC
aD:
	ik = m.G1
	if ik == 2 {
		goto ch
	}
	v = P
	dB = J
	dC = J
ci:
	is = m.G1
	if is == 2 {
		goto cj
	}
	dD = J
ck:
	iz = m.G1
	if iz == 0 {
		goto cl
	}
	a6 = v
	bQ = dB
	bR = dC
cm:
	iD = m.G1
	dF = 0
	if base.B2i32(iD == dF)|base.B2i32(dD == dF) != 0 {
		goto cn
	}
	dH = a6
co:
	iG = m.G1
	if iG == 0 {
		dI = dH
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iQ = m.G1
	if iQ == 1 {
		h = O
		i = P
		j = Q
		k = R
		l = c
		o = ae
		p = af
		n = 9
		goto a
	}
	bT = dI
	goto aE
ch:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(bP)))
	iq = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	v = ip
	dB = iq
	dC = ir
	goto ci
cp:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dG
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = a6
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bR
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	dI = 0
	goto v
cj:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dD = iy
	goto ck
cl:
	if v == 0 {
		goto w
	}
	if v&3 != 0 {
		goto w
	}
	as = v + 4
d:
	iA = *(*int32)(unsafe.Add(a, uint32(as)))
	iB = *(*int32)(unsafe.Add(a, uint32(v+16)))
	iC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a6 = iC
	bQ = iA
	bR = iB
	goto cm
w:
	switch v {
	case 0:
		as = 18728596
		goto d
	default:
	case 2:
		goto cq
	case 6:
		goto cr
	}
	if v&1 != 0 {
		goto cs
	}
	dE = 18730076
ct:
	as = dE
	goto d
cr:
	as = 18728592
	goto d
cq:
	as = 18728588
	goto d
cs:
	dE = 18728524
	goto ct
cn:
	dG = 0
	m.StepsLeft = b - 1
	iE = Fn6784(m, bQ, bR, a6, dG)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto cp
	}
	dH = iE
	goto co
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	a7 = e + 12
	at = e + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5774(m, a7, at)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		h = a7
		i = at
		j = w
		k = E
		l = F
		o = H
		p = I
		n = 10
		goto a
	}
	goto aI
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = iX
	goto aK
aL:
	dJ = 1
	m.StepsLeft = b - 1
	iZ = Fn8516(m, a8, w, dJ, e)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == dJ {
		h = a8
		i = at
		j = w
		k = E
		l = F
		o = H
		p = I
		n = 11
		goto a
	}
	bU = iZ
	goto aM
aN:
	dK = 0
	i3 = m.G1
	if i3 == 2 {
		goto cu
	}
	dL = dK
cv:
	ja = m.G1
	if ja == 2 {
		goto cw
	}
	dM = dK
cx:
	jh = m.G1
	if jh == 0 {
		goto cy
	}
	bZ = dL
cz:
	jj = m.G1
	dN = 0
	if base.B2i32(jj == dN)|base.B2i32(dM == dN) != 0 {
		goto cA
	}
cB:
	jl = m.G1
	if jl == 0 {
		goto cC
	}
cD:
	jw = m.G1
	if jw == 1 {
		h = bV
		i = bW
		j = a9
		k = bX
		l = bY
		o = b6
		p = b7
		n = 12
		goto a
	}
	goto aO
cu:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	dL = i9
	goto cv
cE:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = dO
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	dP = 4
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + dP
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = bZ
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + dP
	goto cD
cw:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	dM = jg
	goto cx
cy:
	ji = *(*int32)(unsafe.Add(a, _consts[87]))
	bZ = ji
	goto cz
cA:
	dO = 0
	m.StepsLeft = b - 1
	Fn3887(m, bZ, 16948345, dO)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn6261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, eo, ep, eq, er, es, q, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, n, t, j, l, g, ae, z, cp, Z, an, cq, cr int32
	var cs, eG, eH, eI, eJ, eK, eL, eM, y, eN, eO, ct, cu, eP, eQ, cv int32
	var ao, d, k, af, eR, bi, aa, eS, aF, bj, eT, bk, cw, bl, cx, cy int32
	var cz, cA, o, cB, U, aG, eU, eV, aH, eW, ap, eX, cC, eY, eZ, aq int32
	var e0, cD, bm, e1, aI, cE, bn, bo, bp, bq, e2, aJ, cF, cG, br, bs int32
	var e3, bt, cH, aK, cI, e4, aL, e5, ag, bu, e6, e7, cJ, e8, ar, e9 int32
	var aM, as, at, bv, fa, fb, bw, h, fc, aN, bx, cK, fd, by, cL, bz int32
	var cM, cN, cO, cP, cQ, V, aO, fe, ff, aP, fg, au, fh, fi, fj, av int32
	var fk, cR, bA, fl, aQ, cS, bB, bC, bD, bE, fm, ah, cT, cU, bF, bG int32
	var fn, aR, fo, aS, cV, fp, aT, fq, ai, bH, fr, fs, ft, aw, fu, aU int32
	var aV, aW, fv, cW, s, A, B, u, fw, bI, cX, cY, cZ, bJ, bK, fx int32
	var fy, fz, c0, c, p, f, i, e, fA, c1, c2, aX, ax, fB, fC, c3 int32
	var ay, fD, c4, c5, c6, c7, c8, aY, aZ, a0, a1, aj, ak, al, fE, c9 int32
	var fF, W, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, v, az, bL, a2, bM, da, db, dc, bN, fU, fV, fW, fX, fY, fZ int32
	var f0, bO, f1, f2, dd, f3, f4, f5, de, df, f6, f7, a3, a4, bP, bQ int32
	var f8, dg, f9, ga, dh, gb, di, gc, gd, dj, ge, gf, gg, a5, bR, bS int32
	var bT, gh, gi, dk, gj, dl, gk, dm, dn, do, dp, dq, gl, gm, gn, gp int32
	var gq, gr, D, gs, gt, gu, gv, gw, gx, dr, a6, gy, ds, dt, aA, ab int32
	var E, gz, du, gA, X, gB, gC, gD, gE, gF, F, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, w, aB, bU, a7, bV, dv, dw, dx, bW, gP, gQ, gR int32
	var gS, gT, gU, gV, bX, gW, gX, dy, gY, gZ, g0, dz, dA, g1, g2, a8 int32
	var a9, bY, bZ, g3, dB, g4, g5, dC, g6, dD, g7, g8, dE, g9, ha, hb int32
	var ba, b0, b1, b2, hc, hd, dF, he, dG, hf, dH, dI, dJ, dK, dL, hg int32
	var hh, hi, hj, hk, hl, G, hm, hn, ho, hp, hq, hr, dM, dN, hs, ac int32
	var am, aC, bb, ht, hu, hv, hw, hx, hy, b3, hz, hA, hB, bc, b4, b5 int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, dO, dP, hK, hL, dQ, hM, hN, hO int32
	var hP, hQ, hR, hS, b6, hT, hU, hV, dR, hW, aD, hX, dS, dT, bd, dU int32
	var dV, hY, dW, hZ, dX, dY, b7, b8, b9, ca, cb, cc, h0, cd, ce, dZ int32
	var d0, d1, d2, d3, cf, h1, d4, d5, h2, d6, h3, ad, h4, h5, h6, h7 int32
	var h8, H, h9, ia, ib, ic, id, ie, ig, ih, ii, x, aE, cg, be, ch int32
	var d7, d8, d9, ci, ij, ik, il, im, in, io, ip, cj, iq, ir, ea, is int32
	var it, iu, eb, ec, iv, iw, bf, bg, ck, cl, ix, ed, iy, iz, ee, iA int32
	var ef, iB, iC, eg, iD, iE, iF, bh, cm, cn, co, iG, iH, eh, iI, ei int32
	var iJ, ej, ek, el, em, en, iK, iL, iM, iN, iO, iP, I, iQ, iR, iS int32
	var iT, iU, J, K, L, N, O, P, Q, R, S, T, iV, iW, iX, iY int32
	var iZ, i0, r, i1, i2, i3 int32
	Y = 0
	eo = m.G1
	if eo == 2 {
		goto q
	}
	n = l0
	t = l1
	j = l2
	l = l3
	g = l4
	ae = l5
	z = l6
	cp = Y
	Z = Y
	an = Y
	cq = Y
	cr = Y
	cs = Y
r:
	eG = m.G1
	if eG == 2 {
		goto s
	}
	y = Y
t:
	eN = m.G1
	if eN == 0 {
		goto u
	}
	ao = cp
	d = cq
	k = cr
	af = cs
v:
	eR = m.G1
	if eR == 0 {
		goto w
	}
	cy = ae
	cz = ao
	cA = Z
	o = an
x:
	cB = cy
	U = cz
	aG = cA
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto z
	}
	aH = cB
A:
	eW = m.G1
	if eW == 0 {
		goto B
	}
	ap = aH
C:
	eX = m.G1
	cC = 0
	if base.B2i32(eX == cC)|base.B2i32(y == cC) != 0 {
		goto D
	}
	aq = aG
E:
	e0 = m.G1
	if e0 == 0 {
		goto F
	}
	cD = ap
	bm = aq
G:
	e1 = m.G1
	if e1 == 0 {
		goto H
	}
	bo = cD
	bp = U
	bq = bm
I:
	e2 = m.G1
	if e2 == 0 {
		c = bo
		p = bp
		f = bq
		i = o
		e = d
		goto a
	}
	aJ = bo
	cF = bp
	cG = bq
J:
	br = cF
	bs = cG
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	ag = br
	bu = bs
M:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
	ar = bu
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
	aM = aJ
	as = ag
	at = ar
	bv = o
Q:
	fa = m.G1
	if fa == 0 {
		goto R
	}
	bw = aM
	h = bv
S:
	fc = m.G1
	if fc == 0 {
		goto T
	}
	cN = bw
	cO = as
	cP = at
U:
	cQ = cN
	V = cO
	aO = cP
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto W
	}
	aP = cQ
X:
	fg = m.G1
	if fg == 0 {
		goto Y
	}
	au = aP
Z:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(y == 2) != 0 {
		goto aa
	}
	av = aO
ab:
	fk = m.G1
	if fk == 0 {
		goto ac
	}
	cR = au
	bA = av
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	bC = cR
	bD = V
	bE = bA
af:
	fm = m.G1
	if fm == 0 {
		s = bC
		A = bD
		B = bE
		u = h
		goto c
	}
	ah = bC
	cT = bD
	cU = bE
ag:
	bF = cT
	bG = cU
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	ai = bF
	bH = bG
aj:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(y == 3) != 0 {
		goto ak
	}
	aw = bH
al:
	fu = m.G1
	if fu == 0 {
		goto am
	}
	aU = ah
	aV = ai
	aW = aw
d:
	fv = m.G1
	if fv != 0 {
		goto an
	}
	cW = 2
ao:
	s = cW
	A = aV
	B = aW
	u = h
c:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	bJ = A
	bK = B
aq:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(y == 4) != 0 {
		goto ar
	}
	c0 = d
as:
	c = s
	p = bJ
	f = bK
	i = u
	e = c0
a:
	fA = m.G1
	if fA == 0 {
		goto at
	}
	aX = z
	ax = p
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	a1 = g
	aj = aX
	ak = e
	al = k
aw:
	fE = m.G1
	if a1 != 0 {
		goto ax
	}
	c9 = 1
ay:
	if c9 != 0 {
		goto az
	}
aA:
	gx = m.G1
	if gx == 0 {
		goto aB
	}
	a6 = a1
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	aA = a6
	ab = c
	E = ax
aE:
	gz = m.G1
	if aA != 0 {
		goto aF
	}
	du = 1
aG:
	if du != 0 {
		goto aH
	}
aI:
	hr = m.G1
	if hr == 0 {
		goto aJ
	}
	ac = n
	am = aA
	aC = aj
	bb = f
aK:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(y == 7) != 0 {
		goto aL
	}
	aD = bb
aM:
	hX = m.G1
	if hX == 0 {
		goto aN
	}
	dX = ac
	dY = E
aO:
	b7 = dX
	b8 = am
	b9 = ab
	ca = aC
	cb = dY
	cc = aD
g:
	h0 = m.G1
	if h0 == 0 {
		goto aP
	}
	cd = b7
	ce = b8
	dZ = b9
	d0 = ca
	d1 = cb
	d2 = cc
	d3 = ak
	cf = al
aQ:
	h1 = m.G1
	if h1 == 0 {
		goto aR
	}
	d6 = dZ
aS:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(y == 8) != 0 {
		goto aT
	}
e:
	iU = m.G1
	if iU == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
q:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 52
	es = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eD = *(*int32)(unsafe.Add(a, uint32(q)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = et
	t = eF
	j = eu
	l = ev
	g = ew
	ae = ex
	z = ey
	cp = ez
	Z = eA
	an = eB
	cq = eC
	cr = eD
	cs = eE
	goto r
b:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = T
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = af
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 52
	m.StepsLeft = b
	return
s:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	y = eM
	goto t
u:
	eO = m.G0
	ct = eO - 16
	m.G0 = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if eP != 0 {
		goto aW
	}
	cv = 1
aX:
	ao = base.B2i32(g != cu)
	d = cv
	k = cu
	af = ct
	goto v
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cv = eQ
	goto aX
w:
	if ao != 0 {
		aM = ae
		as = ao
		at = Z
		bv = an
		goto Q
	}
	if ae != 0 {
		c = ae
		p = ao
		f = Z
		i = an
		e = d
		goto a
	}
	bi = base.B2i32(d == 0)
	if d == 0 {
		c = ae
		p = bi
		f = Z
		i = an
		e = d
		goto a
	}
	aa = j + l
	eS = *(*int32)(unsafe.Add(a, _consts[88]))
	if g == eS {
		goto aY
	}
	cx = base.B2i32(uint32(j) < uint32(aa))
	if cx == 0 {
		goto aZ
	}
	cy = cx
	cz = j
	cA = l
	o = aa
	goto x
aY:
	if uint32(aa) <= uint32(j) {
		goto a0
	}
	aF = j
	bj = l
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if eT < 0 {
		goto a2
	}
	bk = 1
	cw = aF + bk
	bl = bj - bk
	if bl != 0 {
		aF = cw
		bj = bl
		goto a1
	}
	c = bk
	p = cw
	f = bl
	i = aa
	e = d
	goto a
a0:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
a2:
	c = 2
	p = aF
	f = bj
	i = aa
	e = d
	goto a
aZ:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
z:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aH = base.B2i32(0 <= eV)
	goto A
B:
	if aH != 0 {
		cD = aH
		bm = aG
		goto G
	}
	ap = 3
	goto C
D:
	m.StepsLeft = b - 1
	eY = Fn3503(m, U, o, g)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		J = n
		K = g
		L = ap
		N = z
		O = U
		P = aG
		Q = o
		R = d
		S = k
		T = 0
		goto b
	}
	aq = eY
	goto E
F:
	if aq <= 0 {
		c = ap
		p = U
		f = aq
		i = o
		e = d
		goto a
	}
	aJ = ap
	cF = U
	cG = aq
	goto J
H:
	aI = 1
	cE = U + aI
	bn = bm - aI
	if bn != 0 {
		cB = aI
		U = cE
		aG = bn
		goto y
	}
	bo = aI
	bp = cE
	bq = bn
	goto I
L:
	bt = br + bs
	cH = base.B2i32(uint32(bt) < uint32(o))
	if cH == 0 {
		goto a3
	}
	aK = bt
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	e4 = base.B2i32(cI < 0)
	if cI < 0 {
		goto a5
	}
	aL = aK + 1
	e5 = base.B2i32(o != aL)
	if o != aL {
		aK = aL
		goto a4
	}
	c = 2
	p = aL
	f = e5
	i = o
	e = d
	goto a
a3:
	c = 2
	p = bt
	f = cH
	i = o
	e = d
	goto a
a5:
	ag = aK
	bu = e4
	goto M
N:
	m.StepsLeft = b - 1
	e7 = Fn3503(m, ag, o, g)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	e8 = m.G1
	if e8 == cJ {
		J = n
		K = g
		L = aJ
		N = z
		O = ag
		P = bu
		Q = o
		R = d
		S = k
		T = cJ
		goto b
	}
	ar = e7
	goto O
P:
	if ar <= 0 {
		c = aJ
		p = ag
		f = ar
		i = o
		e = d
		goto a
	}
	br = ag
	bs = ar
	goto K
R:
	if aM != 0 {
		s = aM
		A = as
		B = at
		u = bv
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, _consts[88]))
	bw = base.B2i32(g != fb)
	h = j + l
	goto S
T:
	if bw == 0 {
		goto a6
	}
	cM = base.B2i32(uint32(j) < uint32(h))
	if cM == 0 {
		goto a7
	}
	cN = cM
	cO = j
	cP = l
	goto U
a6:
	if uint32(h) <= uint32(j) {
		goto a8
	}
	aN = j
	bx = l
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	fd = base.B2i32(cK < 0)
	if cK < 0 {
		aU = fd
		aV = aN
		aW = bx
		goto d
	}
	by = 1
	cL = aN + by
	bz = bx - by
	if bz != 0 {
		aN = cL
		bx = bz
		goto a9
	}
	s = by
	A = cL
	B = bz
	u = h
	goto c
a8:
	s = 1
	A = as
	B = at
	u = h
	goto c
a7:
	s = 1
	A = as
	B = at
	u = h
	goto c
W:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = base.B2i32(0 <= ff)
	goto X
Y:
	if aP != 0 {
		cR = aP
		bA = aO
		goto ad
	}
	au = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	fi = Fn3503(m, V, h, g)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		J = n
		K = g
		L = au
		N = z
		O = V
		P = aO
		Q = h
		R = d
		S = k
		T = 2
		goto b
	}
	av = fi
	goto ab
ac:
	if av <= 0 {
		s = au
		A = V
		B = av
		u = h
		goto c
	}
	ah = au
	cT = V
	cU = av
	goto ag
ae:
	aQ = 1
	cS = V + aQ
	bB = bA - aQ
	if bB != 0 {
		cQ = aQ
		V = cS
		aO = bB
		goto V
	}
	bC = aQ
	bD = cS
	bE = bB
	goto af
ai:
	aR = bF + bG
	fo = base.B2i32(uint32(h) <= uint32(aR))
	if uint32(h) <= uint32(aR) {
		aU = ah
		aV = aR
		aW = fo
		goto d
	}
	aS = aR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	fp = base.B2i32(cV < 0)
	if cV < 0 {
		goto bb
	}
	aT = aS + 1
	fq = base.B2i32(h != aT)
	if h != aT {
		aS = aT
		goto ba
	}
	aU = ah
	aV = aT
	aW = fq
	goto d
bb:
	ai = aS
	bH = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fs = Fn3503(m, ai, h, g)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		J = n
		K = g
		L = ah
		N = z
		O = ai
		P = bH
		Q = h
		R = d
		S = k
		T = 3
		goto b
	}
	aw = fs
	goto al
am:
	if aw <= 0 {
		s = ah
		A = ai
		B = aw
		u = h
		goto c
	}
	bF = ai
	bG = aw
	goto ah
an:
	cW = aU
	goto ao
ap:
	if d != 0 {
		c = s
		p = A
		f = B
		i = u
		e = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[88]))
	cX = base.B2i32(s != 1)
	if s != 1 {
		cZ = bI
		goto h
	}
	cY = base.B2i32(bI == k)
	if bI == k {
		cZ = cY
		goto h
	}
	c = 1
	p = cY
	f = cX
	i = u
	e = 0
	goto a
h:
	bJ = cZ
	bK = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	fy = Fn6249(m, t)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		J = n
		K = g
		L = s
		N = z
		O = bJ
		P = bK
		Q = u
		R = d
		S = k
		T = 4
		goto b
	}
	c0 = fy
	goto as
at:
	c1 = 0
	c2 = base.B2i32(z == c1)
	if c2 == c1 {
		goto bc
	}
bd:
	aX = base.B2i32(c == 1)
	ax = c2
	goto au
bc:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	goto bd
av:
	if aX != 0 {
		ay = aX
		goto i
	}
	fC = base.B2i32(g == k)
	if g == k {
		ay = fC
		goto i
	}
	c3 = base.B2i32(e != 1)
	if e != 1 {
		cd = n
		ce = g
		dZ = c
		d0 = c3
		d1 = ax
		d2 = f
		d3 = e
		cf = k
		goto aQ
	}
	ay = c3
i:
	switch e {
	case 0:
		aY = ay
		aZ = e
		a0 = k
		goto f
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	c7 = 0
	if l <= c7 {
		goto bg
	}
	c8 = c7
bh:
	aY = ay
	aZ = c8
	a0 = k
f:
	a1 = base.B2i32(0 <= l)
	aj = aY
	ak = aZ
	al = a0
	goto aw
bf:
	c5 = 2
	if uint32(c-1) < uint32(c5) {
		goto bi
	}
	c6 = c
bj:
	aY = ay
	aZ = c6
	a0 = k
	goto f
be:
	fD = base.B2i32(c == 1)
	if c == 1 {
		goto bk
	}
	c4 = g
bl:
	aY = fD
	aZ = c
	a0 = c4
	goto f
bk:
	c4 = k
	goto bl
bi:
	c6 = c5
	goto bj
bg:
	c8 = e
	goto bh
ax:
	c9 = fE
	goto ay
az:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(y == 5) != 0 {
		goto bm
	}
bn:
	gw = m.G1
	if gw == 0 {
		goto e
	}
	goto aA
bm:
	W = 0
	fG = m.G1
	if fG == 2 {
		goto bo
	}
	v = n
	az = W
	bL = 16963247
	a2 = W
	bM = W
	da = W
	db = W
	dc = W
	bN = W
bp:
	fU = m.G1
	if fU == 2 {
		goto bq
	}
	bO = W
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	a3 = az
	a4 = da
	bP = db
	bQ = dc
bt:
	f8 = m.G1
	dg = 0
	if base.B2i32(f8 == dg)|base.B2i32(bO == dg) != 0 {
		goto bu
	}
	dh = a3
bv:
	gb = m.G1
	if gb == 0 {
		goto bw
	}
	a5 = v
	bR = dh
	bS = bM
	bT = bN
bx:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bO == 1) != 0 {
		goto by
	}
	dl = a5
bz:
	gk = m.G1
	if gk == 0 {
		goto bA
	}
j:
	gv = m.G1
	if gv == 1 {
		J = n
		K = a1
		L = c
		N = aj
		O = ax
		P = f
		Q = i
		R = ak
		S = al
		T = 5
		goto b
	}
	goto bn
bo:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 36
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fL
	az = fT
	bL = fM
	a2 = fN
	bM = fO
	da = fP
	db = fQ
	dc = fR
	bN = fS
	goto bp
k:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dq
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dp
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 36
	goto j
bq:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bO = f0
	goto br
bs:
	f2 = m.G0
	dd = f2 - 16
	m.G0 = dd
	if az != 0 {
		goto bB
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v+40)))
	f5 = *(*int32)(unsafe.Add(a, uint32(v+36)))
	de = f4 - f5
	df = v + 144
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(df)))
	f7 = *(*int32)(unsafe.Add(a, uint32(v+180)))
	a3 = f7
	a4 = dd
	bP = de
	bQ = f6
	goto bt
bB:
	f3 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	de = f3
	df = az + 8
	goto bC
bu:
	m.StepsLeft = b - 1
	f9 = Fn4924(m, a3)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dm = v
		dn = a3
		do = bM
		dp = bN
		dq = 0
		goto k
	}
	dh = f9
	goto bv
bw:
	di = v + 240
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	gd = gc | 4096
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(gd)
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a2
	dj = v + 260
	ge = *(*int32)(unsafe.Add(a, uint32(dj)))
	gf = *(*int32)(unsafe.Add(a, uint32(v+152)))
	gg = *(*int32)(unsafe.Add(a, uint32(v+156)))
	a5 = gg
	bR = dj
	bS = ge
	bT = gf
	goto bx
by:
	m.StepsLeft = b - 1
	gi = Fn3886(m, bS, bT, bQ, bP, a5, bL, a2)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gj = m.G1
	if gj == dk {
		dm = a5
		dn = bR
		do = bS
		dp = bT
		dq = dk
		goto k
	}
	dl = gi
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl
	m.G0 = a4 + 16
	goto j
aB:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	a6 = base.B2i32(l == dr)
	goto aC
aD:
	if a6 != 0 {
		b7 = n
		b8 = a6
		b9 = c
		ca = aj
		cb = ax
		cc = f
		goto g
	}
	ds = t + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aA = base.B2i32(dt <= l^2147483647)
	ab = ds
	E = dt
	goto aE
aF:
	du = gz
	goto aG
aH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(y == 6) != 0 {
		goto bD
	}
bE:
	hq = m.G1
	if hq == 0 {
		b7 = n
		b8 = aA
		b9 = ab
		ca = aj
		cb = E
		cc = f
		goto g
	}
	goto aI
bD:
	X = 0
	gB = m.G1
	if gB == 2 {
		goto bF
	}
	w = n
	aB = X
	bU = 16861403
	a7 = X
	bV = X
	dv = X
	dw = X
	dx = X
	bW = X
bG:
	gP = m.G1
	if gP == 2 {
		goto bH
	}
	bX = X
bI:
	gW = m.G1
	if gW == 0 {
		goto bJ
	}
	a8 = aB
	a9 = dv
	bY = dw
	bZ = dx
bK:
	g3 = m.G1
	dB = 0
	if base.B2i32(g3 == dB)|base.B2i32(bX == dB) != 0 {
		goto bL
	}
	dC = a8
bM:
	g6 = m.G1
	if g6 == 0 {
		goto bN
	}
	ba = w
	b0 = dC
	b1 = bV
	b2 = bW
bO:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bX == 1) != 0 {
		goto bP
	}
	dG = ba
bQ:
	hf = m.G1
	if hf == 0 {
		goto bR
	}
l:
	hp = m.G1
	if hp == 1 {
		J = n
		K = aA
		L = ab
		N = aj
		O = E
		P = f
		Q = i
		R = ak
		S = al
		T = 6
		goto b
	}
	goto bE
bF:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 36
	gF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w = gG
	aB = gO
	bU = gH
	a7 = gI
	bV = gJ
	dv = gK
	dw = gL
	dx = gM
	bW = gN
	goto bG
m:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dL
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = dK
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	goto l
bH:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bX = gV
	goto bI
bJ:
	gX = m.G0
	dy = gX - 16
	m.G0 = dy
	if aB != 0 {
		goto bS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(w+40)))
	g0 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	dz = gZ - g0
	dA = w + 144
bT:
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(w+180)))
	a8 = g2
	a9 = dy
	bY = dz
	bZ = g1
	goto bK
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dz = gY
	dA = aB + 8
	goto bT
bL:
	m.StepsLeft = b - 1
	g4 = Fn4924(m, a8)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		dH = w
		dI = a8
		dJ = bV
		dK = bW
		dL = 0
		goto m
	}
	dC = g4
	goto bM
bN:
	dD = w + 240
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	g8 = g7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	dE = w + 260
	g9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	ha = *(*int32)(unsafe.Add(a, uint32(w+152)))
	hb = *(*int32)(unsafe.Add(a, uint32(w+156)))
	ba = hb
	b0 = dE
	b1 = g9
	b2 = ha
	goto bO
bP:
	m.StepsLeft = b - 1
	hd = Fn3886(m, b1, b2, bZ, bY, ba, bU, a7)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		dH = ba
		dI = b0
		dJ = b1
		dK = b2
		dL = dF
		goto m
	}
	dG = hd
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dG
	m.G0 = a9 + 16
	goto l
aJ:
	dM = l + E
	dN = t + 12
	hs = *(*int32)(unsafe.Add(a, uint32(dN)))
	ac = hs
	am = dM
	aC = dN
	bb = dM + 1
	goto aK
aL:
	hu = m.G1
	if hu == 2 {
		goto bU
	}
	bc = ac
	b4 = bb
	b5 = 1
bV:
	hC = m.G1
	hD = m.G1
	if hD == 2 {
		goto bW
	}
	dO = 0
bX:
	if base.B2i32(hC == 0)|base.B2i32(dO == 0) != 0 {
		goto bY
	}
	dQ = bc
bZ:
	hM = m.G1
	if hM == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = m.G1
	if hW == 1 {
		J = ac
		K = am
		L = ab
		N = aC
		O = E
		P = bb
		Q = i
		R = ak
		S = al
		T = 7
		goto b
	}
	aD = dR
	goto aM
bU:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(b3)))
	hA = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	bc = hz
	b4 = hA
	b5 = hB
	goto bV
b1:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dP
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bc
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	dR = 0
	goto n
bW:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dO = hJ
	goto bX
bY:
	dP = 0
	m.StepsLeft = b - 1
	hK = Fn4504(m, bc, b4, b5, dP)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto b1
	}
	dQ = hK
	goto bZ
b0:
	dR = dQ
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if l != 0 {
		goto b2
	}
	dV = E
b3:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	hY = *(*int32)(unsafe.Add(a, uint32(aC)))
	dW = am + hY
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hZ)
	dX = dW
	dY = dV
	goto aO
b2:
	dS = -1
	if uint32(ac+E) < uint32(j) {
		goto b4
	}
	dT = j - ac
b5:
	if uint32(j) < uint32(ac) {
		goto b6
	}
	bd = dT
b7:
	if bd == -1 {
		goto b8
	}
	dU = aD + bd
b9:
	base.MemoryCopy(m, E+aD, dU, l)
	dV = bd
	goto b3
b4:
	dT = dS
	goto b5
b6:
	bd = dS
	goto b7
b8:
	dU = j
	goto b9
aP:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+4))) = al
	goto e
aR:
	d4 = 4
	d5 = *(*int32)(unsafe.Add(a, uint32(cf+d4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ce+d4)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(af))) = d5
	d6 = d5
	goto aS
aT:
	ad = 0
	h4 = m.G1
	if h4 == 2 {
		goto ca
	}
	x = cd
	aE = ad
	cg = 16814204
	be = af
	ch = ad
	d7 = ad
	d8 = ad
	d9 = ad
	ci = ad
cb:
	ij = m.G1
	if ij == 2 {
		goto cc
	}
	cj = ad
cd:
	iq = m.G1
	if iq == 0 {
		goto ce
	}
	bf = aE
	bg = d7
	ck = d8
	cl = d9
cf:
	ix = m.G1
	ed = 0
	if base.B2i32(ix == ed)|base.B2i32(cj == ed) != 0 {
		goto cg
	}
	ee = bf
ch:
	iA = m.G1
	if iA == 0 {
		goto ci
	}
	bh = x
	cm = ee
	cn = ch
	co = ci
cj:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(cj == 1) != 0 {
		goto ck
	}
	ei = bh
cl:
	iJ = m.G1
	if iJ == 0 {
		goto cm
	}
o:
	iT = m.G1
	if iT == 1 {
		J = cd
		K = ce
		L = d6
		N = d0
		O = d1
		P = d2
		Q = i
		R = d3
		S = cf
		T = 8
		goto b
	}
	goto e
ca:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 36
	h8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ia = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(H)+16))
	id = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(H)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ii = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = h9
	aE = ii
	cg = ia
	be = ib
	ch = ic
	d7 = id
	d8 = ie
	d9 = ig
	ci = ih
	goto cb
p:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = en
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = el
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = em
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 36
	goto o
cc:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cj = ip
	goto cd
ce:
	ir = m.G0
	ea = ir - 16
	m.G0 = ea
	if aE != 0 {
		goto cn
	}
	it = *(*int32)(unsafe.Add(a, uint32(x+40)))
	iu = *(*int32)(unsafe.Add(a, uint32(x+36)))
	eb = it - iu
	ec = x + 144
co:
	iv = *(*int32)(unsafe.Add(a, uint32(ec)))
	iw = *(*int32)(unsafe.Add(a, uint32(x+180)))
	bf = iw
	bg = ea
	ck = eb
	cl = iv
	goto cf
cn:
	is = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	eb = is
	ec = aE + 8
	goto co
cg:
	m.StepsLeft = b - 1
	iy = Fn4924(m, bf)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		ej = x
		ek = bf
		el = ch
		em = ci
		en = 0
		goto p
	}
	ee = iy
	goto ch
ci:
	ef = x + 240
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	iC = iB | 4096
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	eg = x + 260
	iD = *(*int32)(unsafe.Add(a, uint32(eg)))
	iE = *(*int32)(unsafe.Add(a, uint32(x+152)))
	iF = *(*int32)(unsafe.Add(a, uint32(x+156)))
	bh = iF
	cm = eg
	cn = iD
	co = iE
	goto cj
ck:
	m.StepsLeft = b - 1
	iH = Fn3886(m, cn, co, cl, ck, bh, cg, be)
	a = m.M
	b = m.StepsLeft
	eh = 1
	iI = m.G1
	if iI == eh {
		ej = bh
		ek = cm
		el = cn
		em = co
		en = eh
		goto p
	}
	ei = iH
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cm))) = ei
	m.G0 = bg + 16
	goto o
aU:
	m.G0 = af + 16
	goto aV
}
func Fn6404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dE, dF, dG, dH, dI, z, dJ, dK, dL, dM, dN, dO, dP, dQ, K int32
	var r, d, L, b5, a3, b6, ak, dR, dS, dT, dU, dV, dW, dX, e, dY int32
	var dZ, b7, al, o, d0, d1, E, N, d2, b8, d3, d4, A, d5, am, d6 int32
	var d7, S, d8, a4, d9, ea, an, eb, b9, ca, ec, x, ed, ee, ao, cb int32
	var cc, ef, ap, a5, cd, aq, eg, T, a6, U, eh, ar, ei, ej, ek, el int32
	var em, as, en, eo, ep, eq, F, ce, cf, cg, er, es, et, eu, ev, ew int32
	var ex, ch, ey, ez, a7, ci, V, eA, eB, a8, at, a9, ba, eC, cj, eD int32
	var eE, au, eF, ck, eG, eH, bb, eI, eJ, eK, eL, eM, eN, av, eO, eP int32
	var eQ, cl, eR, bc, eS, aw, eT, eU, eV, ax, bd, be, bf, bg, eW, cm int32
	var eX, eY, W, X, G, B, H, eZ, e0, ay, e1, bh, e2, e3, e4, e5 int32
	var e6, bi, e7, e8, e9, p, cn, co, fa, fb, fc, fd, fe, ff, fg, Y int32
	var fh, fi, cp, bj, Z, fj, fk, cq, cr, cs, az, fl, ct, fm, fn, bk int32
	var fo, O, cu, fp, cv, fq, I, aa, fr, fs, cw, ft, aA, fu, bl, aB int32
	var fv, fw, fx, cx, bm, cy, fy, bn, cz, fz, fA, bo, fB, fC, fD, aC int32
	var aD, aE, fE, fF, fG, fH, fI, fJ, bp, fK, fL, fM, cA, fN, cB, cC int32
	var c, fO, fP, ab, aF, fQ, fR, bq, cD, cE, fS, cF, C, q, aG, s int32
	var fT, aH, fU, cG, cH, cI, br, fV, cJ, fW, fX, fY, fZ, f0, cK, f1 int32
	var f2, aI, cL, f3, f4, f5, f6, f7, f8, f9, bs, ga, gb, ac, gc, cM int32
	var gd, cN, ge, gf, bt, gg, bu, gh, gi, cO, gj, cP, gk, cQ, cR, gl int32
	var gm, gn, gp, gq, gr, cS, gs, gt, gu, cT, gv, aJ, cU, gw, cV, f int32
	var aK, gx, gy, gz, cW, cX, cY, bv, bw, gA, gB, gC, bx, gD, aL, cZ int32
	var c0, c1, aM, by, bz, gE, gF, gG, y, ad, t, ae, gH, gI, gJ, aN int32
	var J, gK, gL, gM, gN, gO, gP, aO, gQ, gR, gS, gT, af, bA, bB, bC int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, c2, g2, g3, c3, g4, g5, g6, g7 int32
	var g8, g9, ha, aP, hb, hc, hd, c4, he, c5, hf, hg, ag, hh, c6, hi int32
	var hj, hk, hl, hm, hn, ho, hp, aQ, hq, hr, hs, ht, hu, hv, hw, hx int32
	var c7, c8, hy, hz, c9, hA, hB, hC, hD, hE, hF, da, hG, hH, hI, hJ int32
	var hK, db, hL, aR, hM, hN, aS, hO, hP, hQ, hR, hS, hT, aT, hU, hV int32
	var hW, hX, ah, bD, bE, bF, hY, hZ, h0, h1, h2, h3, h4, h5, dc, h6 int32
	var h7, dd, h8, h9, ia, ib, ic, id, ie, aU, ig, ih, ii, de, ij, df int32
	var dg, bG, ik, dh, il, aV, ai, u, aW, v, im, in, di, io, bH, bI int32
	var ip, bJ, iq, ir, is, it, iu, bK, iv, iw, ix, P, bL, bM, iy, iz int32
	var iA, iB, iC, iD, iE, aX, iF, dj, iG, iH, aj, iI, iJ, dk, iK, aY int32
	var iL, iM, dl, dm, iN, iO, iP, bN, bO, bP, iQ, iR, iS, iT, iU, iV int32
	var bQ, iW, iX, iY, dn, iZ, w, i0, do, bR, bS, i1, i2, dp, i3, i4 int32
	var bT, i5, i6, i7, aZ, Q, i8, i9, ja, dq, dr, bU, jb, jc, jd, je int32
	var jf, jg, jh, ji, a0, jj, jk, jl, jm, jn, jo, jp, jq, ds, dt, jr int32
	var js, du, jt, ju, jv, jw, jx, jy, dv, jz, jA, jB, jC, jD, dw, jE int32
	var a1, jF, dx, jG, bV, bW, bX, bY, bZ, jH, jI, dy, a2, b0, b1, b2 int32
	var b3, jJ, jK, jL, dz, dA, dB, dC, dD, jM, jN, b4, jO, jP, jQ, g int32
	var h, i, j, k, l, n, jR, jS, jT, jU, jV, jW, D, jX, jY, jZ int32
	R = 0
	dE = m.G1
	if dE == 2 {
		goto x
	}
	K = l0
	r = l1
	d = l2
	L = l3
	b5 = R
	a3 = R
	b6 = R
	ak = R
y:
	dR = m.G1
	if dR == 2 {
		goto z
	}
	e = R
A:
	dY = m.G1
	if dY == 0 {
		goto B
	}
	al = b5
	o = b6
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	E = al
	N = a3
E:
	d2 = m.G1
	b8 = 0
	if base.B2i32(d2 == b8)|base.B2i32(e == b8) != 0 {
		goto F
	}
	A = ak
G:
	d5 = m.G1
	if d5 != 0 {
		goto H
	}
	am = base.B2i32(K != 1)
I:
	d6 = m.G1
	if d6 == 0 {
		goto J
	}
	S = am
K:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 1) != 0 {
		goto L
	}
	an = N
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	b9 = S
	ca = an
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	T = b9
	a6 = r
	U = ca
Q:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 2) != 0 {
		goto R
	}
	bc = a6
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	aw = bc
U:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 3) != 0 {
		goto V
	}
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	ax = T
	bd = aw
	be = E
	bf = U
	bg = A
Y:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 4) != 0 {
		goto Z
	}
aa:
	eY = m.G1
	if eY == 0 {
		goto ab
	}
	W = ax
	X = bd
	G = be
	B = bf
	H = bg
e:
	eZ = m.G1
	if eZ == 0 {
		goto ac
	}
	ay = W
ad:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	cB = H
af:
	cC = ay
	c = cB
ag:
	fO = m.G1
	if fO == 0 {
		goto ah
	}
	ab = cC
	aF = X
ai:
	fQ = m.G1
	if fQ == 0 {
		goto aj
	}
	C = ab
	q = aF
	aG = G
	s = B
ak:
	fT = m.G1
	if fT == 0 {
		goto al
	}
	aH = aG
am:
	fU = m.G1
	if fU == 0 {
		goto an
	}
	br = aH
ao:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	aJ = br
aq:
	if aJ == 2 {
		goto ar
	}
	cU = aJ
as:
	gw = m.G1
	if gw != 0 {
		goto at
	}
	cV = cU
au:
	f = cV
	aK = aJ
f:
	gx = m.G1
	if gx == 0 {
		goto av
	}
	bw = aK
aw:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 7) != 0 {
		goto ax
	}
	bx = bw
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	aM = C
	by = d
	bz = bx
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 8) != 0 {
		goto aB
	}
aC:
	gG = m.G1
	if gG == 0 {
		goto aD
	}
	y = aM
	ad = f
	t = by
	ae = bz
b:
	gH = m.G1
	if gH == 0 {
		goto aE
	}
	aN = ad
	J = ae
aF:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
	c5 = aN
aH:
	hf = m.G1
	if hf == 0 {
		goto aI
	}
	ag = c5
aJ:
	hh = m.G1
	if ag != 0 {
		goto aK
	}
	c6 = 1
aL:
	if c6 != 0 {
		goto aM
	}
	dg = y
	bG = ag
aN:
	ik = m.G1
	if ik == 0 {
		goto aO
	}
	aV = dg
	ai = bG
	u = t
	aW = J
	v = s
aP:
	im = m.G1
	if im == 0 {
		goto aQ
	}
	bI = aV
aR:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(e == 12) != 0 {
		goto aS
	}
	w = aW
aT:
	i0 = m.G1
	if i0 == 0 {
		goto aU
	}
	aZ = bI
	Q = ai
aV:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 13) != 0 {
		goto aW
	}
aX:
	ja = m.G1
	if ja == 0 {
		goto aY
	}
	bU = aZ
aZ:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(e == 14) != 0 {
		goto a0
	}
	a1 = bU
a1:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	bV = a1
	bW = Q
	bX = u
	bY = w
	bZ = v
k:
	jH = m.G1
	if jH == 0 {
		goto a4
	}
	a2 = bV
	b0 = bW
	b1 = bX
	b2 = bY
	b3 = bZ
a5:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
a7:
	jL = m.G1
	if jL == 0 {
		goto a8
	}
	dz = a2
	dA = b0
	dB = b1
	dC = b2
	dD = b3
a9:
	jM = m.G1
	if jM == 0 {
		goto ba
	}
	b4 = dz
bb:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 17) != 0 {
		goto bc
	}
bd:
	jQ = m.G1
	if jQ == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 32
	dI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = dJ
	r = dQ
	d = dK
	L = dL
	b5 = dM
	a3 = dN
	b6 = dO
	ak = dP
	goto y
a:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = n
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 32
	m.StepsLeft = b
	return 0
z:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	e = dX
	goto A
B:
	dZ = m.G0
	b7 = dZ - 32
	m.G0 = b7
	al = base.B2i32(uint32(K-3) <= 4294967293)
	o = b7
	goto C
D:
	if al != 0 {
		ax = K
		bd = r
		be = al
		bf = a3
		bg = ak
		goto Y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = d1
	E = 1
	N = o + 24
	goto E
F:
	m.StepsLeft = b - 1
	d3 = Fn7847(m, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		g = K
		h = r
		i = d
		j = E
		k = N
		l = ak
		n = 0
		goto a
	}
	A = d3
	goto G
H:
	am = K
	goto I
J:
	if am != 0 {
		b9 = am
		ca = N
		goto O
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[89]))
	S = d7
	goto K
L:
	a4 = 1
	m.StepsLeft = b - 1
	d9 = Fn6307(m, S, a4)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == a4 {
		g = S
		h = r
		i = d
		j = E
		k = N
		l = A
		n = a4
		goto a
	}
	an = d9
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = an
	W = S
	X = r
	G = E
	B = an
	H = A
	goto e
P:
	x = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = x
	if x == 0 {
		aq = r
		goto g
	}
	if x&3 != 0 {
		aq = r
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)))
	if ed&31 != 12 {
		aq = r
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ao = ee & -2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = base.B2i32(ao != 18065840)
	if cb == 0 {
		goto bg
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if cc != 0 {
		ao = cc
		goto bf
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ap = ef & -2
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = base.B2i32(ap != 18065712)
	if a5 == 0 {
		goto bi
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if cd != 0 {
		ap = cd
		goto bh
	}
	aq = a5
g:
	eg = *(*int32)(unsafe.Add(a, _consts[11]))
	T = eg
	a6 = aq
	U = x
	goto Q
bg:
	W = ao
	X = cb
	G = 0
	B = x
	H = A
	goto e
bi:
	W = ap
	X = a5
	G = 1
	B = x
	H = A
	goto e
R:
	ar = 0
	ei = m.G1
	if ei == 2 {
		goto bj
	}
	F = U
	ce = ar
	cf = ar
	cg = ar
bk:
	er = m.G1
	if er == 2 {
		goto bl
	}
	ch = ar
bm:
	ey = m.G1
	if ey == 0 {
		goto bn
	}
	a8 = F
	at = ce
	a9 = cf
	ba = cg
bo:
	eC = m.G1
	cj = 0
	if base.B2i32(eC == cj)|base.B2i32(ch == cj) != 0 {
		goto bp
	}
	au = at
bq:
	eF = m.G1
	if eF == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		g = T
		h = a6
		i = d
		j = E
		k = U
		l = A
		n = 2
		goto a
	}
	bc = cl
	goto S
bj:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	eo = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = en
	ce = eo
	cf = eq
	cg = ep
	goto bk
bs:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a9
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	cl = 0
	goto l
bl:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ch = ex
	goto bm
bn:
	ez = m.G0
	a7 = ez - 16
	m.G0 = a7
	if F == 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	V = F + 4
c:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	eB = Fn5947(m, eA)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	at = eB
	a9 = a7 + 15
	ba = a7
	goto bo
m:
	switch F {
	case 0:
		V = 18728596
		goto c
	default:
	case 2:
		goto bt
	case 6:
		goto bu
	}
	if F&1 != 0 {
		goto bv
	}
	ci = 18730076
bw:
	V = ci
	goto c
bu:
	V = 18728592
	goto c
bt:
	V = 18728588
	goto c
bv:
	ci = 18728524
	goto bw
bp:
	m.StepsLeft = b - 1
	eD = Fn8321(m, at, a9, 4561)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		goto bs
	}
	au = eD
	goto bq
br:
	if au == 2 {
		bb = a8
		goto n
	}
	ck = au + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if eG&32 == 0 {
		bb = ck
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ck)))
	bb = eH
n:
	m.G0 = ba + 16
	cl = bb
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bc
	aw = o + 16
	goto U
V:
	m.StepsLeft = b - 1
	Fn3887(m, T, 16964878, aw)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		g = T
		h = aw
		i = d
		j = E
		k = U
		l = A
		n = 3
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cm = 1
	m.StepsLeft = b - 1
	Fn8492(m, ax, cm, 2)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cm {
		g = ax
		h = bd
		i = d
		j = be
		k = bf
		l = bg
		n = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if H != 0 {
		cC = W
		c = H
		goto ag
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ay = e0
	goto ad
ae:
	bh = 0
	e2 = m.G1
	if e2 == 2 {
		goto bx
	}
	p = ay
	cn = bh
	co = bh
by:
	fa = m.G1
	if fa == 2 {
		goto bz
	}
	Y = bh
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
	bj = cn
	Z = co
bC:
	fj = m.G1
	if fj|bj == 0 {
		goto bD
	}
	az = bj
bE:
	fl = m.G1
	ct = 0
	if base.B2i32(fl == ct)|base.B2i32(Y == ct) != 0 {
		goto bF
	}
	bk = p
bG:
	fo = m.G1
	if fo == 0 {
		bm = bk
		cy = az
		goto bH
	}
	O = bk
	cu = az
bI:
	fp = m.G1
	if fp == 0 {
		goto bJ
	}
	I = O
	aa = cu
h:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(Y == 1) != 0 {
		goto bK
	}
	aA = aa
bL:
	fu = m.G1
	if base.B2i32(fu == 0)&base.B2i32(aA == 2) != 0 {
		bn = I
		cz = aA
		goto bM
	}
	bl = I
	aB = aA
bN:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(Y == 2) != 0 {
		goto bO
	}
	cx = bl
bP:
	bm = cx
	cy = aB
bH:
	fy = m.G1
	if fy == 0 {
		goto bQ
	}
	bn = bm
	cz = cy
bM:
	fz = m.G1
	if fz == 0 {
		goto bR
	}
	bo = bn
bS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(Y == 3) != 0 {
		goto bT
	}
bU:
	fD = m.G1
	if fD == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fN = m.G1
	if fN == 1 {
		g = ay
		h = X
		i = d
		j = G
		k = B
		l = H
		n = 5
		goto a
	}
	cB = cA
	goto af
bx:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 12
	e6 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	p = e7
	cn = e9
	co = e8
	goto by
d:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = aE
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aC
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = Z
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 12
	cA = 0
	goto o
bz:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Y = fg
	goto bA
bB:
	fi = m.G0
	cp = fi - 16
	m.G0 = cp
	bj = base.B2i32(p&255 == 14)
	Z = cp
	goto bC
bD:
	fk = base.B2i32(p == 0)
	if p == 0 {
		I = p
		aa = fk
		goto h
	}
	cq = p & 3
	if cq != 0 {
		I = p
		aa = cq
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	cs = base.B2i32(cr&31 != 20)
	if cr&31 != 20 {
		O = p
		cu = cs
		goto bI
	}
	az = cs
	goto bE
bF:
	m.StepsLeft = b - 1
	fm = Fn7822(m, p)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		aC = p
		aD = az
		aE = 0
		goto d
	}
	bk = fm
	goto bG
bJ:
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	fq = base.B2i32(cv&31 != 5)
	if cv&31 != 5 {
		I = O
		aa = fq
		goto h
	}
	bl = O
	aB = O
	goto bN
bK:
	m.StepsLeft = b - 1
	fs = Fn5987(m, I, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ft = m.G1
	if ft == cw {
		aC = I
		aD = aa
		aE = cw
		goto d
	}
	aA = fs
	goto bL
bO:
	m.StepsLeft = b - 1
	fw = Fn7831(m, aB)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		aC = bl
		aD = aB
		aE = 2
		goto d
	}
	cx = fw
	goto bP
bQ:
	m.G0 = Z + 16
	cA = bm
	goto o
bR:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bn
	fA = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = fA
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3887(m, bo, 16859596, Z)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		aC = bo
		aD = cz
		aE = 3
		goto d
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	fP = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ab = B + 20
	aF = fP & 1
	goto ai
aj:
	if G != 0 {
		aV = ab
		ai = aF
		u = d
		aW = G
		v = B
		goto aP
	}
	if aF == 0 {
		goto bW
	}
	bq = ab
bX:
	cD = 16
	cE = bq + cD
	fS = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(fS+cD)))
	C = bq
	q = cF
	aG = base.B2i32(d == cF)
	s = cE
	goto ak
bW:
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	bq = fR
	goto bX
al:
	if aG != 0 {
		y = C
		ad = q
		t = d
		ae = aG
		goto b
	}
	aH = base.B2i32(q == 0)
	goto am
an:
	if aH != 0 {
		f = q
		aK = aH
		goto f
	}
	cG = q & 3
	if cG != 0 {
		f = q
		aK = cG
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)))
	cI = base.B2i32(cH&8223 != 8195)
	if cH&8223 != 8195 {
		f = q
		aK = cI
		goto f
	}
	br = cI
	goto ao
ap:
	cJ = 0
	fW = m.G1
	if fW == 2 {
		goto bY
	}
	aI = q
	cL = cJ
bZ:
	f3 = m.G1
	if f3 == 2 {
		goto b0
	}
	bs = cJ
b1:
	ga = m.G1
	if ga == 0 {
		goto b2
	}
	ac = cL
b3:
	gc = m.G1
	if ac != 0 {
		goto b4
	}
	cM = 1
b5:
	if cM != 0 {
		goto b6
	}
	bu = ac
b7:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bs == 1) != 0 {
		goto b8
	}
	cP = aI
b9:
	gk = m.G1
	if gk == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gv = m.G1
	if gv == 1 {
		g = C
		h = q
		i = d
		j = br
		k = s
		l = c
		n = 6
		goto a
	}
	aJ = cT
	goto aq
bY:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 8
	f0 = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aI = f1
	cL = f2
	goto bZ
q:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cR
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aI
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cQ
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	cT = 0
	goto p
b0:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bs = f9
	goto b1
b2:
	gb = *(*int32)(unsafe.Add(a, _consts[90]))
	ac = gb
	goto b3
b4:
	cM = gc
	goto b5
b6:
	gd = m.G1
	cN = 0
	if base.B2i32(gd == cN)|base.B2i32(bs == cN) != 0 {
		goto cb
	}
	bt = ac
cc:
	gg = m.G1
	if gg == 0 {
		goto cd
	}
ce:
	bu = bt
	goto b7
cb:
	m.StepsLeft = b - 1
	ge = Fn7829(m, 16910577, 17)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cQ = ac
		cR = 0
		goto q
	}
	bt = ge
	goto cc
cd:
	*(*int32)(unsafe.Add(a, _consts[90])) = bt
	goto ce
b8:
	m.StepsLeft = b - 1
	gi = Fn8378(m, aI, bu)
	a = m.M
	b = m.StepsLeft
	cO = 1
	gj = m.G1
	if gj == cO {
		cQ = bu
		cR = cO
		goto q
	}
	cP = gi
	goto b9
ca:
	cT = cP
	goto p
ar:
	cU = q
	goto as
at:
	cV = q
	goto au
av:
	gy = base.B2i32(f == d)
	if f == d {
		y = C
		ad = f
		t = d
		ae = gy
		goto b
	}
	gz = base.B2i32(f == 0)
	if f == 0 {
		bv = gz
		goto r
	}
	cW = f & 3
	if cW != 0 {
		bv = cW
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = base.B2i32(cX&31 == 3)
	if cX&31 == 3 {
		y = C
		ad = f
		t = d
		ae = cY
		goto b
	}
	bv = cY
r:
	bw = bv
	goto aw
ax:
	m.StepsLeft = b - 1
	gB = Fn5974(m, d, f)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		g = C
		h = f
		i = d
		j = bw
		k = s
		l = c
		n = 7
		goto a
	}
	bx = gB
	goto ay
az:
	aL = bx & -3
	if aL != 0 {
		y = C
		ad = f
		t = d
		ae = aL
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[11]))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = base.B2i32(c0&8223 == 8194)
	if c0&8223 == 8194 {
		a2 = cZ
		b0 = f
		b1 = c1
		b2 = aL
		b3 = s
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aM = cZ
	by = c1
	bz = aL
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3887(m, aM, 16994044, o)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		g = aM
		h = f
		i = by
		j = bz
		k = s
		l = c
		n = 8
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	gJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = gJ
	J = gI & 7
	goto aF
aG:
	gL = m.G1
	if gL == 2 {
		goto cf
	}
	af = t
	bA = c
	bB = aN
	bC = J
cg:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto ch
	}
	c2 = 0
ci:
	if base.B2i32(gU == 0)|base.B2i32(c2 == 0) != 0 {
		goto cj
	}
	c3 = af
ck:
	g4 = m.G1
	if g4 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	he = m.G1
	if he == 1 {
		g = y
		h = aN
		i = t
		j = J
		k = s
		l = c
		n = 9
		goto a
	}
	c5 = c4
	goto aH
cf:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 16
	gP = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	gR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	af = gQ
	bA = gR
	bB = gS
	bC = gT
	goto cg
cm:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = af
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bC
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 16
	c4 = 0
	goto s
ch:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	c2 = g1
	goto ci
cj:
	m.StepsLeft = b - 1
	g2 = Fn8597(m, af, bA, bB, bC, af)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto cm
	}
	c3 = g2
	goto ck
cl:
	c4 = c3
	goto s
aI:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ag = base.B2i32(hg&8 == 0)
	goto aJ
aK:
	c6 = hh
	goto aL
aM:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 10) != 0 {
		goto cn
	}
	aR = ag
co:
	hM = m.G1
	if hM == 0 {
		goto cp
	}
	aS = y
cq:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(e == 11) != 0 {
		goto cr
	}
	df = aS
cs:
	dg = df
	bG = aR
	goto aN
cn:
	hj = m.G1
	if hj == 2 {
		goto ct
	}
	aQ = t
cu:
	hq = m.G1
	hr = m.G1
	if hr == 2 {
		goto cv
	}
	c7 = 0
cw:
	if base.B2i32(hq == 0)|base.B2i32(c7 == 0) != 0 {
		goto cx
	}
	c9 = aQ
cy:
	hA = m.G1
	if hA == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hL = m.G1
	if hL == 1 {
		g = y
		h = ag
		i = t
		j = J
		k = s
		l = c
		n = 10
		goto a
	}
	aR = db
	goto co
ct:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aQ = hp
	goto cu
cA:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = 0
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + da
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aQ
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + da
	db = 0
	goto t
cv:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c7 = hx
	goto cw
cx:
	c8 = 1
	m.StepsLeft = b - 1
	hy = Fn3327(m, aQ, c8, 10)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == c8 {
		goto cA
	}
	c9 = hy
	goto cy
cz:
	db = c9
	goto t
cp:
	hN = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aS = hN
	goto cq
cr:
	hP = m.G1
	if hP == 2 {
		goto cB
	}
	ah = aR
	bD = c
	bE = aS
	bF = 1
cC:
	hY = m.G1
	hZ = m.G1
	if hZ == 2 {
		goto cD
	}
	dc = 0
cE:
	if base.B2i32(hY == 0)|base.B2i32(dc == 0) != 0 {
		goto cF
	}
	dd = ah
cG:
	h8 = m.G1
	if h8 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ij = m.G1
	if ij == 1 {
		g = aS
		h = aR
		i = t
		j = J
		k = s
		l = c
		n = 11
		goto a
	}
	df = de
	goto cs
cB:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 16
	hT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	hV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ah = hU
	bD = hV
	bE = hW
	bF = hX
	goto cC
cI:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bF
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	de = 0
	goto u
cD:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	dc = h5
	goto cE
cF:
	m.StepsLeft = b - 1
	h6 = Fn8597(m, ah, bD, bE, bF, ah)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cI
	}
	dd = h6
	goto cG
cH:
	de = dd
	goto u
aO:
	dh = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dh
	il = *(*int32)(unsafe.Add(a, uint32(dh)))
	bV = il
	bW = bG
	bX = t
	bY = J
	bZ = s
	goto k
aQ:
	if ai != 0 {
		goto cJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(aV)))
	di = in
cK:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	bH = io & 8
	if bH != 0 {
		dz = bH
		dA = ai
		dB = u
		dC = aW
		dD = v
		goto a9
	}
	bI = bH
	goto aR
cJ:
	di = aV
	goto cK
aS:
	bJ = 0
	iq = m.G1
	if iq == 2 {
		goto cL
	}
	P = v
	bL = bJ
	bM = bJ
cM:
	iy = m.G1
	if iy == 2 {
		goto cN
	}
	aX = bJ
cO:
	iF = m.G1
	dj = 0
	if base.B2i32(iF == dj)|base.B2i32(aX == dj) != 0 {
		goto cP
	}
	aj = bL
cQ:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(aX == 1) != 0 {
		goto cR
	}
	aY = P
cS:
	iL = m.G1
	iM = m.G1
	if iM != 0 {
		goto cT
	}
	dl = base.B2i32(aY == 2)
cU:
	if dl != 0 {
		goto cV
	}
	dm = 1
cW:
	if dm != 0 {
		goto cX
	}
cY:
	iP = m.G1
	if iP == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iZ = m.G1
	if iZ == 1 {
		g = bI
		h = ai
		i = u
		j = aW
		k = v
		l = c
		n = 12
		goto a
	}
	w = dn
	goto aT
cL:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 12
	iu = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(bK)))
	iw = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	P = iv
	bL = ix
	bM = iw
	goto cM
i:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = bP
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bM
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 12
	dn = 0
	goto v
cN:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	aX = iE
	goto cO
cP:
	m.StepsLeft = b - 1
	iG = Fn8724(m, P)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		bN = P
		bO = bL
		bP = 0
		goto i
	}
	aj = iG
	goto cQ
cR:
	m.StepsLeft = b - 1
	iJ = Fn6291(m, P)
	a = m.M
	b = m.StepsLeft
	dk = 1
	iK = m.G1
	if iK == dk {
		bN = P
		bO = aj
		bP = dk
		goto i
	}
	aY = iJ
	goto cS
cT:
	dl = bM
	goto cU
cV:
	dm = iL
	goto cW
cX:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(aX == 2) != 0 {
		goto c0
	}
c1:
	goto cY
c0:
	m.StepsLeft = b - 1
	Fn6292(m, aj, aY)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		bN = aY
		bO = aj
		bP = 2
		goto i
	}
	goto c1
cZ:
	dn = aj
	goto v
aU:
	do = w
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(do+20)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if bS != 3 {
		goto c3
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	do = i1
	goto c2
j:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aZ = i7 & 7
	Q = bS
	goto aV
c4:
	i2 = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	if i2 == 0 {
		goto j
	}
	dp = w + 20
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if i3&1 == 0 {
		goto c5
	}
	bT = dp
c6:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	i6 = i5 | 768
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(i6)
	goto j
c3:
	switch bS - 1 {
	case 0, 1:
		goto j
	default:
	}
	goto c4
c5:
	i4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	bT = i4
	goto c6
aW:
	m.StepsLeft = b - 1
	Fn8574(m, u, c, 4, w, aZ)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		g = aZ
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 13
		goto a
	}
	goto aX
aY:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dr = base.B2i32(dq&8 == 0)
	if dq&8 == 0 {
		bV = dr
		bW = Q
		bX = u
		bY = w
		bZ = v
		goto k
	}
	bU = dr
	goto aZ
a0:
	jc = m.G1
	if jc == 2 {
		goto c7
	}
	a0 = u
c8:
	jj = m.G1
	jk = m.G1
	if jk == 2 {
		goto c9
	}
	ds = 0
da:
	if base.B2i32(jj == 0)|base.B2i32(ds == 0) != 0 {
		goto db
	}
	du = a0
dc:
	jt = m.G1
	if jt == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jE = m.G1
	if jE == 1 {
		g = bU
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 14
		goto a
	}
	a1 = dw
	goto a1
c7:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	a0 = ji
	goto c8
de:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	dv = 4
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + dv
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = a0
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + dv
	dw = 0
	goto w
c9:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	ds = jq
	goto da
db:
	dt = 1
	m.StepsLeft = b - 1
	jr = Fn3327(m, a0, dt, 10)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == dt {
		goto de
	}
	du = jr
	goto dc
dd:
	dw = du
	goto w
a2:
	dx = 1
	m.StepsLeft = b - 1
	Fn8574(m, a1, c, 4, v, dx)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == dx {
		g = a1
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 15
		goto a
	}
	goto a3
a4:
	if c&1 != 0 {
		goto df
	}
	m.StepsLeft = b - 1
	jI = Fn7835(m, c)
	a = m.M
	b = m.StepsLeft
	dy = jI
dg:
	m.G0 = o + 32
	m.StepsLeft = b
	return dy
df:
	dy = c<<8 | 14
	goto dg
a6:
	m.StepsLeft = b - 1
	Fn3887(m, a2, 16803003, 0)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == 1 {
		g = a2
		h = b0
		i = b1
		j = b2
		k = b3
		l = c
		n = 16
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = jN
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3887(m, b4, 16800928, 0)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		g = b4
		h = dA
		i = dB
		j = dC
		k = dD
		l = c
		n = 17
		goto a
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ca, cb, cc, cd, ce, a4, cf, cg, e, f, ch, ci, cj, ck, cl int32
	var cm, cn, co, a5, cp, cq, cr, cs, ct, z, cu, cv, cw, cx, cy, cz int32
	var D, an, a6, a7, ao, u, cA, cB, cC, cD, cE, cF, cG, h, cH, cI int32
	var ap, a8, aq, d, cJ, a9, V, cK, cL, cM, cN, cO, E, cP, cQ, cR int32
	var cS, cT, ar, as, W, ba, bb, cU, cV, cW, cX, cY, cZ, c0, bc, c1 int32
	var c2, at, bd, c3, c4, c5, au, av, c6, be, c7, c8, bf, c9, da, db int32
	var dc, dd, de, df, F, dg, dh, di, bg, dj, c, dk, aw, dl, dm, bh int32
	var y, s, dn, ax, do, dp, dq, X, dr, ds, bi, bj, dt, bk, bl, Y int32
	var ay, v, du, Z, az, aA, dv, dw, dx, G, dy, dz, bm, aa, t, dA int32
	var dB, dC, bn, dD, bo, dE, ab, A, dF, dG, dH, dI, dJ, dK, H, dL int32
	var dM, dN, dO, dP, bp, g, bq, ac, ad, dQ, dR, dS, dT, dU, dV, dW int32
	var aB, dX, br, bs, aC, I, dY, bt, dZ, d0, aD, d1, d2, d3, bu, bv int32
	var d4, d5, ae, bw, d6, w, aE, d7, d8, d9, bx, by, aF, bz, ea, eb int32
	var bA, bB, ec, J, K, aG, bC, ed, ee, bD, ef, eg, bE, bF, bG, eh int32
	var ei, ej, ek, el, em, L, en, eo, ep, bH, eq, N, er, af, es, bI int32
	var et, eu, ev, ew, ex, aH, ey, ez, eA, ag, O, bJ, eB, eC, eD, eE int32
	var eF, eG, eH, aI, eI, eJ, ah, eK, eL, bK, ai, eM, bL, eN, eO, bM int32
	var eP, aJ, eQ, eR, aK, eS, bN, eT, eU, bO, bP, bQ, eV, eW, eX, eY int32
	var eZ, e0, aL, e1, e2, e3, e4, e5, bR, e6, aM, e7, e8, e9, fa, fb int32
	var fc, bS, fd, fe, aj, aN, ff, fg, fh, fi, fj, fk, fl, aO, fm, bT int32
	var fn, fo, aP, fp, bU, fq, fr, bV, bW, fs, ft, fu, fv, fw, fx, bX int32
	var fy, fz, fA, fB, fC, bY, aQ, aR, aS, aT, fD, fE, ak, fF, fG, fH int32
	var P, B, Q, R, S, fI, fJ, fK, aU, aV, aW, al, aX, am, aY, aZ int32
	var fL, fM, fN, bZ, fO, fP, a0, fQ, a1, fR, fS, fT, fU, fV, b0, fW int32
	var fX, T, b1, fY, fZ, f0, f1, f2, f3, f4, a2, f5, f6, b2, U, b3 int32
	var f7, f8, b4, f9, ga, gb, gc, a3, gd, b5, ge, gf, b6, b7, gg, gh int32
	var gi, gj, gk, gl, b8, gm, gn, gp, gq, gr, i, j, k, l, n, o int32
	var p, q, r, gs, gt, gu, gv, gw, gx, C, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, b9, gJ, gK, gL int32
	_ = ee
	x = 0
	ca = m.G1
	if ca == 2 {
		goto k
	}
	e = l0
	f = l1
l:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto m
	}
	a5 = 0
n:
	if base.B2i32(ch == 0)|base.B2i32(a5 == 0) != 0 {
		goto o
	}
p:
	gC = m.G1
	if gC == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	cg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	e = cf
	f = cg
	goto l
r:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = i
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = j
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 8
	m.StepsLeft = b
	return 0
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a5 = co
	goto n
o:
	cp = m.G1
	if cp == 2 {
		goto s
	}
	D = e
	an = x
	a6 = x
	a7 = x
	ao = x
	u = f
t:
	cA = m.G1
	if cA == 2 {
		goto u
	}
	h = x
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	aq = a6
	d = a7
x:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(h == a9) != 0 {
		goto y
	}
	c = an
z:
	dk = m.G1
	if dk == 0 {
		goto A
	}
	y = aq
	s = ao
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	X = D
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	Y = X
	ay = y
	v = u
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aA = ay
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	G = aA
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	aa = Y
	t = s
P:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	bn = aa
R:
	dD = m.G1
	if dD == 0 {
		goto S
	}
	ab = bn
	A = c
T:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	N = G
V:
	er = m.G1
	if er != 0 {
		goto W
	}
	af = d + 16
X:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	aM = af
ab:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	fC = m.G1
	if fC == 0 {
		goto ae
	}
	bY = aM
	aQ = A
	aR = N
	aS = t
	aT = v
af:
	fD = m.G1
	if fD == 0 {
		goto ag
	}
	ak = bY
ah:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	fH = m.G1
	if fH == 0 {
		goto ak
	}
	P = ak
	B = aQ
	Q = aR
	R = aS
	S = aT
c:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 8) != 0 {
		goto al
	}
am:
	fK = m.G1
	if fK == 0 {
		goto an
	}
	aU = e
	aV = f
	aW = P
	al = B
	aX = Q
	am = d
	aY = R
	aZ = S
ao:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
	bZ = aW
aq:
	fO = m.G1
	if fO == 0 {
		goto ar
	}
	a0 = bZ
as:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 10) != 0 {
		goto at
	}
au:
	gr = m.G1
	if gr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	D = cu
	an = cz
	a6 = cv
	a7 = cw
	ao = cx
	u = cy
	goto t
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = r
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	gB = m.G1
	if gB == 1 {
		goto r
	}
	goto p
u:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	h = cG
	goto v
w:
	cI = m.G0
	ap = cI - 112
	m.G0 = ap
	a8 = ap + 16
	base.MemoryFill(m, a8, int32(0), int32(80))
	aq = a8
	d = ap
	goto x
y:
	V = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	ar = V
	as = 96
	W = 18066108
	ba = V
	bb = V
ax:
	cU = m.G1
	if cU == 2 {
		goto ay
	}
	bc = V
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	au = ba
	av = bb
aB:
	c6 = m.G1
	be = 0
	if base.B2i32(c6 == be)|base.B2i32(bc == be) != 0 {
		goto aC
	}
	bf = W
aD:
	c9 = m.G1
	if c9 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dj = m.G1
	if dj == 1 {
		i = e
		j = f
		k = D
		l = an
		n = aq
		o = d
		p = ao
		q = u
		r = 0
		goto a
	}
	c = bg
	goto z
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ar = cP
	as = cQ
	W = cR
	ba = cT
	bb = cS
	goto ax
aF:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bg = 0
	goto d
ay:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bc = c0
	goto az
aA:
	c2 = m.G0
	at = c2 - 16
	m.G0 = at
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bd
	c3 = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+328)))
	au = c5
	av = at
	goto aB
aC:
	m.StepsLeft = b - 1
	c7 = Fn4368(m, au, ar, as, W)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aF
	}
	bf = c7
	goto aD
aE:
	m.G0 = av + 16
	bg = bf
	goto d
A:
	aw = c + 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if dl&1 != 0 {
		goto aG
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = dm
aH:
	y = bh
	s = aw
	goto B
aG:
	bh = aw
	goto aH
C:
	ax = 1
	m.StepsLeft = b - 1
	Fn6436(m, D, u, ax, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == ax {
		i = e
		j = f
		k = D
		l = c
		n = y
		o = d
		p = s
		q = u
		r = ax
		goto a
	}
	goto D
E:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(y+33))))
	X = dq & 32
	goto F
G:
	if X != 0 {
		bY = X
		aQ = c
		aR = y
		aS = s
		aT = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = c
	ds = base.B2i32(c == 0)
	if c == 0 {
		P = ds
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bi = c & 3
	if bi != 0 {
		P = bi
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		P = dt
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bl = bk & -2
	Y = bl
	ay = bl
	v = bk
	goto H
I:
	Z = ay
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18066108 {
		G = Z
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if az != 0 {
		Z = az
		goto aI
	}
	aA = az
	goto J
K:
	m.StepsLeft = b - 1
	Fn3913(m, Y, 18066108)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = e
		j = f
		k = Y
		l = c
		n = aA
		o = d
		p = s
		q = v
		r = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if v&1 == 0 {
		goto aJ
	}
	bm = s
aK:
	aa = d + 12
	t = bm
	goto P
aJ:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = dz
	goto aK
Q:
	m.StepsLeft = b - 1
	dB = Fn4042(m, 3553, c, aa)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = e
		j = f
		k = aa
		l = c
		n = G
		o = d
		p = t
		q = v
		r = 3
		goto a
	}
	bn = dB
	goto R
S:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bo != 0 {
		aU = e
		aV = f
		aW = bo
		al = c
		aX = G
		am = d
		aY = t
		aZ = v
		goto ao
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = d + 16
	A = dE
	goto T
U:
	dG = m.G1
	if dG == 2 {
		goto aL
	}
	bp = x
	g = t
	bq = x
	ac = ab
	ad = 80
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	aB = x
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	aC = bp
	I = bq
aQ:
	dY = m.G1
	bt = 0
	if base.B2i32(dY == bt)|base.B2i32(aB == bt) != 0 {
		goto aR
	}
	aD = aC
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	aG = aD
	bC = g
aU:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aB == 1) != 0 {
		goto aV
	}
aW:
	eg = m.G1
	if eg == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = m.G1
	if eq == 1 {
		i = e
		j = f
		k = ab
		l = A
		n = G
		o = d
		p = t
		q = v
		r = 4
		goto a
	}
	N = bH
	goto V
aL:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bp = dP
	g = dL
	bq = dN
	ac = dO
	ad = dM
	goto aM
f:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bG
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bH = 0
	goto e
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aB = dW
	goto aO
aP:
	br = m.G0
	bs = br - 96
	m.G0 = bs
	aC = br
	I = bs
	goto aQ
aR:
	m.StepsLeft = b - 1
	dZ = Fn6447(m, g, I, ac, ad)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bE = aC
		bF = g
		bG = 0
		goto f
	}
	aD = dZ
	goto aS
aT:
	if aD < 0 {
		goto aY
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+32))))
	if d3&1 != 0 {
		goto aZ
	}
	by = 44
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF == 2 {
		J = by
		K = g
		goto b
	}
	bz = aF + 16
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if ea&32 != 0 {
		goto a0
	}
	bA = bz
a1:
	if bA == 0 {
		J = by
		K = g
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if bB != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
a3:
	ec = *(*int32)(unsafe.Add(a, _consts[81]))
	J = ec
	K = bB
b:
	aG = J
	bC = K
	goto aU
aY:
	d2 = *(*int32)(unsafe.Add(a, _consts[81]))
	J = d2
	K = g
	goto b
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = bu + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	if d4&32 != 0 {
		goto a4
	}
	ae = bv
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	d6 = m.G0
	w = d6 - 32
	m.G0 = w
	aE = ae
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch d7 {
	case 0:
		goto a7
	default:
	case 9, 10, 32:
		goto a8
	}
	if bw != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w))) = 16907031
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
ba:
	d9 = *(*int32)(unsafe.Add(a, _consts[81]))
	bx = d9
bb:
	m.G0 = w + 32
	J = bx
	K = g
	goto b
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ae = d5
	goto a5
a7:
	bx = 44
	goto bb
a8:
	aE = aE + 1
	goto a6
a9:
	d8 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = d8
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 16907031
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
	goto ba
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eb
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
	goto a3
aV:
	m.StepsLeft = b - 1
	ee = Fn6447(m, I, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bD = 1
	ef = m.G1
	if ef == bD {
		bE = aG
		bF = bC
		bG = bD
		goto f
	}
	goto aW
aX:
	m.G0 = I + 96
	bH = aG
	goto e
W:
	af = ab
	goto X
Y:
	bI = 0
	et = m.G1
	if et == 2 {
		goto bc
	}
	ag = t
	O = af
	bJ = bI
bd:
	eB = m.G1
	if eB == 2 {
		goto be
	}
	aI = bI
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	ah = bJ
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
	ai = ah
bj:
	eM = m.G1
	bL = 0
	if base.B2i32(eM == bL)|base.B2i32(aI == bL) != 0 {
		goto bk
	}
bl:
	eO = m.G1
	if eO == 0 {
		goto bm
	}
	bM = ai
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	aJ = bM
bp:
	eQ = m.G1
	if eQ == 0 {
		goto bq
	}
	aK = ag
br:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aI == 1) != 0 {
		goto bs
	}
bt:
	eU = m.G1
	if eU == 0 {
		goto bu
	}
g:
	e4 = m.G1
	if e4 == 1 {
		i = e
		j = f
		k = af
		l = A
		n = N
		o = d
		p = t
		q = v
		r = 5
		goto a
	}
	goto Z
bc:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	ez = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ag = ey
	O = ez
	bJ = eA
	goto bd
h:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bQ
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bP
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto g
be:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aI = eH
	goto bf
bg:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ah = base.B2i32(eJ == 0)
	goto bh
bi:
	if ah != 0 {
		bM = ah
		goto bn
	}
	m.StepsLeft = b - 1
	eL = Fn9738(m, O, 16825219)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, _consts[81]))
	if eL == 0 {
		aJ = bK
		goto bp
	}
	ai = bK
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn3989(m, ai, O)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bO = ag
		bP = ai
		bQ = 0
		goto h
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	goto g
bq:
	eR = *(*int32)(unsafe.Add(a, uint32(ag+92)))
	aK = eR
	goto br
bs:
	m.StepsLeft = b - 1
	Fn3990(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eT = m.G1
	if eT == bN {
		bO = aK
		bP = aJ
		bQ = bN
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bR = d + 108
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	aM = e6
	goto ab
ac:
	e8 = m.G1
	if e8 == 2 {
		goto bv
	}
	aj = N
	aN = A
bw:
	ff = m.G1
	if ff == 2 {
		goto bx
	}
	aO = 0
by:
	fm = m.G1
	bT = 0
	if base.B2i32(fm == bT)|base.B2i32(aO == bT) != 0 {
		goto bz
	}
	aP = aj
bA:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aO == 1) != 0 {
		goto bB
	}
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
bE:
	fB = m.G1
	if fB == 1 {
		i = e
		j = f
		k = aM
		l = A
		n = N
		o = d
		p = t
		q = v
		r = 6
		goto a
	}
	goto ad
bv:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bS)))
	fe = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aj = fd
	aN = fe
	goto bw
i:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bW
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aN
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	goto bE
bx:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aO = fl
	goto by
bz:
	m.StepsLeft = b - 1
	fn = Fn3988(m, aj, aN)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bV = aj
		bW = 0
		goto i
	}
	aP = fn
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4016(m, aP)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fq = m.G1
	if fq == bU {
		bV = aP
		bW = bU
		goto i
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = fE
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3887(m, ak, 16894553, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = e
		j = f
		k = ak
		l = aQ
		n = aR
		o = d
		p = aS
		q = aT
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn3914(m, B, 16857599)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = e
		j = f
		k = P
		l = B
		n = Q
		o = d
		p = R
		q = S
		r = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	fM = Fn6445(m, al)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = aU
		j = aV
		k = aW
		l = al
		n = aX
		o = am
		p = aY
		q = aZ
		r = 9
		goto a
	}
	bZ = fM
	goto aq
ar:
	fP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a0 = fP
	goto as
at:
	a1 = 0
	fR = m.G1
	if fR == 2 {
		goto bF
	}
	T = a0
	b1 = a1
bG:
	fY = m.G1
	if fY == 2 {
		goto bH
	}
	a2 = a1
bI:
	f5 = m.G1
	if f5 == 0 {
		goto bJ
	}
	U = b1
	b3 = a1
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
bM:
	f8 = m.G1
	b4 = 0
	if base.B2i32(f8 == b4)|base.B2i32(a2 == b4) != 0 {
		goto bN
	}
bO:
	ga = m.G1
	if ga == 0 {
		goto bP
	}
bQ:
	gb = m.G1
	if gb == 0 {
		goto bR
	}
	a3 = U
bS:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a2 == 1) != 0 {
		goto bT
	}
bU:
	gf = m.G1
	if gf == 0 {
		goto bV
	}
bW:
	gq = m.G1
	if gq == 1 {
		i = aU
		j = aV
		k = a0
		l = al
		n = aX
		o = am
		p = aY
		q = aZ
		r = 10
		goto a
	}
	goto au
bF:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 8
	fV = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(b0)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	T = fW
	b1 = fX
	goto bG
j:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = b7
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = T
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	goto bW
bH:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a2 = f4
	goto bI
bJ:
	f6 = m.G0
	b2 = f6 - 16
	m.G0 = b2
	U = b2
	b3 = base.B2i32(4294967287 < uint32(T-9))
	goto bK
bL:
	if b3 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn3907(m, 16903464, U)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		b6 = U
		b7 = 0
		goto j
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	gc = Fn4021(m)
	a = m.M
	b = m.StepsLeft
	a3 = gc
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4036(m, a3, T)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	ge = m.G1
	if ge == b5 {
		b6 = a3
		b7 = b5
		goto j
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, cb, d, aD, aE int32
	var aF, aG, aH, cc, cd, ce, cf, cg, ch, ci, p, cj, ck, aI, aJ, aK int32
	var cl, cm, R, S, T, k, U, cn, aL, co, cp, q, cq, cr, A, cs int32
	var ct, V, r, cu, cv, cw, cx, cy, cz, B, cA, cB, cC, cD, cE, aj int32
	var aM, aN, l, W, cF, cG, cH, cI, cJ, cK, cL, aO, cM, aP, aQ, cN int32
	var h, C, aR, cO, ak, aS, cP, al, am, aT, cQ, X, cR, aU, cS, cT int32
	var an, cU, aV, cV, s, Y, D, Z, aW, cW, aX, aY, E, aZ, a0, a1 int32
	var cX, a2, a3, a4, a5, ao, cY, a6, a7, a8, a9, ba, cZ, c0, bb, c1 int32
	var f, c2, c3, bc, aa, c4, c5, c6, c7, c8, c9, da, F, db, dc, dd int32
	var bd, be, de, ap, df, bf, g, ab, dg, bg, dh, bh, G, di, dj, dk int32
	var ac, dl, dm, bi, t, ad, dn, do, dp, dq, ae, u, af, dr, bj, ds int32
	var dt, du, dv, dw, v, dx, dy, dz, dA, dB, dC, bk, w, H, i, bl int32
	var bm, dD, dE, dF, dG, dH, dI, dJ, aq, dK, dL, bn, bo, bp, e, bq int32
	var I, ar, dM, ag, br, as, dN, dO, bs, bt, at, au, bu, dP, bv, av int32
	var bw, dQ, bx, x, ah, J, ai, by, dR, bz, bA, K, bB, bC, bD, dS int32
	var bE, bF, bG, bH, aw, dT, bI, bJ, bK, bL, bM, dU, dV, bN, dW, n int32
	var dX, bO, ax, dY, bP, dZ, d0, j, d1, d2, d3, bQ, d4, d5, bR, bS int32
	var d6, d7, d8, d9, ea, eb, y, ec, ed, ee, ef, eg, eh, bT, ay, bU int32
	var bV, ei, bW, ej, az, ek, bX, bY, bZ, b0, el, aA, em, aB, en, eo int32
	var ep, aC, eq, er, L, N, O, P, Q, es, et, eu, ev, ew, ex, z int32
	var ey, ez, eA int32
	_, _ = d3, eo
	c = 0
	b1 = m.G1
	if b1 == 2 {
		goto v
	}
	d = l0
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
w:
	cc = m.G1
	if cc == 2 {
		goto x
	}
	p = c
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	R = aD
	S = aE
	T = aF
	k = aG
	U = aH
A:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(p == aL) != 0 {
		goto B
	}
	q = T
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	A = S
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	V = R
	r = U
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ap = V
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	g = ap
	ab = A
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	G = ab
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	ac = g
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	bi = ac
Q:
	t = bi
	ad = G
f:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	ae = ad
	u = q
	af = r
S:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bT = t
	ay = ae
	bU = u
	bV = af
W:
	ei = m.G1
	if ei == 0 {
		goto X
	}
	aB = bT
Y:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 4) != 0 {
		goto Z
	}
aa:
	aC = aB
l:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
g:
	er = m.G1
	if er == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = b6
	aD = cb
	aE = b7
	aF = ca
	aG = b8
	aH = b9
	goto w
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = Q
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = O
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
x:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	p = ci
	goto y
z:
	ck = m.G0
	aI = ck - 16
	m.G0 = aI
	aJ = d + 12
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 10
	aK = d + 4
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aK
	S = cm
	T = cl
	k = aI
	U = aJ
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn8361(m, S, T)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		L = R
		N = S
		O = T
		P = U
		Q = 0
		goto d
	}
	q = co
	goto C
D:
	cr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = cr
	goto E
F:
	if A != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(R)))
		V = ct
		r = k + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	goto g
H:
	cv = m.G1
	if cv == 2 {
		goto ad
	}
	aj = V
	aM = c
	aN = c
	l = A
	W = r
ae:
	cF = m.G1
	if cF == 2 {
		goto af
	}
	aO = c
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	h = aj
	C = aM
	aR = aN
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	am = aR
	aT = c
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	X = h
am:
	cR = m.G1
	aU = 0
	if base.B2i32(cR == aU)|base.B2i32(aO == aU) != 0 {
		goto an
	}
	an = X
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	aV = an
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	bc = l
as:
	aa = bc
h:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = 1
	de = m.G1
	if de == be {
		L = V
		N = A
		O = q
		P = r
		Q = be
		goto d
	}
	ap = bd
	goto I
ad:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = cA
	aM = cE
	aN = cD
	l = cB
	W = cC
	goto ae
au:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bd = 0
	goto m
af:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aO = cL
	goto ag
ah:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	cN = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	h = cN
	C = aQ
	aR = aP
	goto ai
aj:
	if h == 0 {
		goto av
	}
	if h&3 != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&31 != 26 {
		goto i
	}
	if ak&127002 == 53274 {
		goto i
	}
	if ak&131072 != 0 {
		goto aw
	}
	aS = 1610612736
ax:
	al = aS
ay:
	am = al
	aT = base.B2i32(al&67108864 == 0)
	goto ak
av:
	aa = 0
	goto h
i:
	cP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	al = cP
	goto ay
aw:
	aS = 1879048193
	goto ax
al:
	if aT != 0 {
		aV = h
		goto aq
	}
	X = h + 12
	goto am
an:
	m.StepsLeft = b - 1
	cS = Fn7354(m, X, l, W)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto au
	}
	an = cS
	goto ao
ap:
	aa = base.B2i32(an != 0)
	goto h
ar:
	s = 0
	if 174 < uint32(l) {
		goto az
	}
	Y = l
aA:
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	Z = D + am&524287*20
	aW = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aW == 0 {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if uint32(cW) < 10 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, _consts[92]))
	aY = aX + aW<<4 - 16
	if aY == 0 {
		f = s
		goto a
	}
	E = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y != aZ {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a9 = D + cX&524287*20
aD:
	ba = 20
	cZ = base.I32_div_s(a9-D, ba)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(D+cZ&524287*ba+16))))
	bb = 1
	c1 = c0 - bb
	*(*uint8)(unsafe.Add(a, uint32(C+15))) = uint8(c1)
	f = bb
a:
	if f == 0 {
		aa = f
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+15)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2<<2+aV+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c3
	bc = f
	goto as
az:
	Y = int32(uint32(l) >> 4)
	goto aA
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if a4 == 524287 {
		f = s
		goto a
	}
	a5 = a4
	ao = Z
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if cY == Y {
		a9 = ao
		goto aD
	}
	a6 = 524287
	a7 = D + a5&a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if a8 != a6 {
		a5 = a8
		ao = a7
		goto aE
	}
	f = s
	goto a
aF:
	f = s
	goto a
o:
	a3 = aX + a2<<4 - 16
	if a3 != 0 {
		E = a3
		goto aB
	}
	goto aF
aC:
	if uint32(Y) < uint32(aZ) {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if a1 != 0 {
		a2 = a1
		goto o
	}
	f = s
	goto a
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if a0 == 0 {
		f = s
		goto a
	}
	a2 = a0
	goto o
at:
	m.G0 = C + 16
	bd = aa
	goto m
J:
	if ap == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = bf
	ab = base.B2i32(bf == 0)
	goto K
L:
	if ab != 0 {
		t = g
		ad = ab
		goto f
	}
	bg = g & 3
	if bg != 0 {
		t = g
		ad = bg
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bh = dh & 1
	if bh != 0 {
		t = g
		ad = bh
		goto f
	}
	G = d + 20
	goto M
N:
	m.StepsLeft = b - 1
	dj = Fn6551(m, g, 3633, G, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		L = g
		N = G
		O = q
		P = r
		Q = 2
		goto d
	}
	ac = dj
	goto O
P:
	if ac != 0 {
		bT = ac
		ay = G
		bU = q
		bV = r
		goto W
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = dm
	goto Q
R:
	do = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = dq
	u = dp
	af = do
	goto S
T:
	bj = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	bk = bj
	w = t
	H = af
	i = ae
	bl = c
	bm = c
aI:
	dD = m.G1
	if dD == 2 {
		goto aJ
	}
	aq = c
aK:
	dK = m.G1
	if dK == 0 {
		goto aL
	}
	e = bk
	bq = bj
	I = bl
	ar = bm
aM:
	dM = m.G1
	if dM == 0 {
		goto aN
	}
	ax = i
aO:
	dY = m.G1
	bP = 0
	if base.B2i32(dY == bP)|base.B2i32(aq == bP) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 == 0 {
		goto e
	}
	j = ax
b:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
aS:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aq == 1) != 0 {
		goto aT
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto aU
	}
p:
	ef = m.G1
	if ef == 1 {
		L = t
		N = ae
		O = u
		P = af
		Q = 3
		goto d
	}
	goto U
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 24
	dw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = dy
	w = dC
	H = dB
	i = dx
	bl = dz
	bm = dA
	goto aI
q:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bS
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ar
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto p
aJ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aq = dJ
	goto aK
aL:
	dL = m.G0
	bn = dL - 16
	m.G0 = bn
	bo = H + 12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	bq = base.B2i32(bp == 0)
	I = bn
	ar = bo
	goto aM
aN:
	if bq != 0 {
		j = i
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ag == 0 {
		j = i
		goto b
	}
	br = e & 3
	if br == 0 {
		goto aV
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bt&67108864 != 0 {
		j = i
		goto b
	}
	at = bt
r:
	if ag&3 != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if au&31 != 26 {
		goto j
	}
	if au&127002 == 53274 {
		goto j
	}
	if au&131072 != 0 {
		goto aW
	}
	bu = 1610612736
aX:
	bv = bu
aY:
	if at != bv {
		j = i
		goto b
	}
	if br != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av&31 != 26 {
		goto k
	}
	if av&127002 == 53274 {
		goto k
	}
	if av&131072 != 0 {
		goto aZ
	}
	bw = 1610612736
a0:
	bx = bw
a1:
	x = 0
	if 174 < uint32(u) {
		goto a2
	}
	ah = u
a3:
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	ai = J + bx&524287*20
	by = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if by == 0 {
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if uint32(dR) < 10 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[92]))
	bA = bz + by<<4 - 16
	if bA == 0 {
		n = x
		goto c
	}
	K = bA
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah != bB {
		goto a5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bL = J + dS&524287*20
a6:
	bM = 20
	dU = base.I32_div_s(bL-J, bM)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(J+dU&524287*bM+16))))
	bN = 1
	dW = dV - bN
	*(*uint8)(unsafe.Add(a, uint32(I+15))) = uint8(dW)
	n = bN
c:
	if n == 0 {
		j = i
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+15)))
	*(*int32)(unsafe.Add(a, uint32(e+dX<<2+12))) = w
	if w == 0 {
		goto e
	}
	bO = w & 3
	if bO != 0 {
		goto e
	}
	ax = bO
	goto aO
aV:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(as&31 == 26)&base.B2i32(as&127002 != 53274) == 0 {
		goto a7
	}
	if as&131072 != 0 {
		goto a8
	}
	bs = 1610612736
a9:
	at = bs
	goto r
a7:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	if dN&4 != 0 {
		j = i
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	at = dO
	goto r
a8:
	bs = 1879048193
	goto a9
j:
	dP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	bv = dP
	goto aY
aW:
	bu = 1879048193
	goto aX
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bx = dQ
	goto a1
aZ:
	bw = 1879048193
	goto a0
a2:
	ah = int32(uint32(u) >> 4)
	goto a3
s:
	bG = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if bG == 524287 {
		n = x
		goto c
	}
	bH = bG
	aw = ai
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if dT == ah {
		bL = aw
		goto a6
	}
	bI = 524287
	bJ = J + bH&bI*20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	if bK != bI {
		bH = bK
		aw = bJ
		goto ba
	}
	n = x
	goto c
bb:
	n = x
	goto c
t:
	bF = bz + bE<<4 - 16
	if bF != 0 {
		K = bF
		goto a4
	}
	goto bb
a5:
	if uint32(ah) < uint32(bB) {
		goto bc
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if bD != 0 {
		bE = bD
		goto t
	}
	n = x
	goto c
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bC == 0 {
		n = x
		goto c
	}
	bE = bC
	goto t
aP:
	m.StepsLeft = b - 1
	Fn4361(m, e, w)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bR = ax
		bS = 0
		goto q
	}
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	d3 = Fn8361(m, j, H)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	d4 = m.G1
	if d4 == bQ {
		bR = j
		bS = bQ
		goto q
	}
	goto e
aU:
	m.G0 = I + 16
	goto p
V:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = eh
	aC = 1
	goto l
X:
	bW = 2
	ej = m.G0
	az = ej - 16
	m.G0 = az
	ek = *(*int32)(unsafe.Add(a, _consts[93]))
	bX = *(*int32)(unsafe.Add(a, _consts[94]))
	if bX != 0 {
		aA = bX
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aA = bZ
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aA = el
u:
	em = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	m.G0 = az + 16
	if em == aA {
		aC = bW
		goto l
	}
	aB = bW
	goto Y
Z:
	m.StepsLeft = b - 1
	eo = Fn6552(m, ay)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		L = aB
		N = ay
		O = bU
		P = bV
		Q = 4
		goto d
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aC
	goto g
ac:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cI, cJ, cK, cL, cM, A, cN, cO, cP, cQ, cR, cS, cT, e, d int32
	var c, a0, bH, bI, av, cU, cV, cW, cX, cY, cZ, c0, g, c1, c2, bJ int32
	var c3, w, t, c4, aw, c5, bK, c6, c7, a1, c8, X, J, c9, da, db int32
	var Y, a2, a3, ax, dc, dd, K, Z, aa, de, bL, df, a4, dg, dh, di int32
	var dj, dk, ay, dl, dm, dn, do, B, az, bM, bN, dp, dq, dr, ds, dt int32
	var du, dv, ab, dw, dx, bO, dy, aA, x, dz, bP, dA, bQ, dB, dC, bR int32
	var dD, dE, bS, aB, dF, dG, bT, dH, aC, dI, dJ, dK, dL, L, dM, dN int32
	var dO, dP, aD, aE, dQ, dR, dS, dT, dU, dV, aF, dW, dX, dY, bU, bV int32
	var dZ, bW, bX, d0, bY, bZ, h, b0, f, d1, ac, a5, y, d2, b1, d3 int32
	var d4, d5, b2, d6, d7, d8, d9, ea, eb, N, ec, ed, ee, ef, eg, eh int32
	var b3, b4, a6, C, b5, D, ei, ej, ek, el, em, en, eo, O, ep, eq int32
	var a7, er, b6, b7, b8, ad, i, E, a8, es, s, b9, et, ca, aG, eu int32
	var cb, ae, ev, ew, ex, ey, ez, F, eA, eB, eC, eD, eE, eF, eG, a9 int32
	var af, ba, cc, cd, aH, aI, eH, eI, eJ, eK, eL, eM, eN, aJ, eO, eP int32
	var ce, aK, aL, eQ, eR, aM, eS, cf, cg, eT, eU, ag, eV, ch, aN, eW int32
	var ci, eX, cj, eY, P, eZ, ck, e0, cl, bb, bc, e1, e2, e3, bd, e4 int32
	var be, bf, bg, bh, bi, e5, e6, e7, e8, e9, fa, G, fb, fc, fd, cm int32
	var fe, cn, u, ff, fg, co, fh, fi, fj, aO, fk, fl, fm, bj, fn, cp int32
	var cq, cr, aP, bk, bl, fo, fp, fq, bm, fr, bn, fs, cs, ct, cu, ft int32
	var cv, bo, cw, bp, bq, fu, cx, fv, br, bs, fw, fx, fy, cy, cz, fz int32
	var ah, ai, aj, ak, al, am, fA, fB, fC, fD, fE, fF, Q, fG, fH, fI int32
	var cA, fJ, v, fK, fL, cB, an, fM, fN, aQ, fO, fP, fQ, aR, fR, fS int32
	var fT, z, fU, fV, bt, cC, bu, aS, fW, fX, ao, ap, fY, cD, bv, aT int32
	var bw, fZ, f0, f1, aU, aV, f2, f3, f4, cE, bx, aW, aX, by, f5, cF int32
	var f6, aY, bz, f7, f8, f9, aZ, bA, bB, bC, bD, bE, ga, cG, gb, gc int32
	var aq, ar, R, as, at, au, gd, ge, gf, S, T, H, U, V, W, gg int32
	var cH, gh, gi, gj, bF, bG, gk, gl, gm, j, k, l, n, o, p, q int32
	var gn, gp, gq, gr, gs, gt, I, gu, gv, gw int32
	_ = fg
	r = 0
	cI = m.G1
	if cI == 2 {
		goto m
	}
	e = l0
	d = l1
	c = l2
	a0 = r
	bH = r
	bI = r
	av = r
n:
	cU = m.G1
	if cU == 2 {
		goto o
	}
	g = r
p:
	c1 = m.G1
	if c1 == 0 {
		goto q
	}
	w = bH
	t = bI
r:
	c4 = m.G1
	if c4 == 0 {
		goto s
	}
	aw = a0
t:
	c5 = m.G1
	bK = 0
	if base.B2i32(c5 == bK)|base.B2i32(g == bK) != 0 {
		goto u
	}
	a1 = av
v:
	c8 = m.G1
	if c8 == 0 {
		h = aw
		b0 = w
		f = a1
		goto w
	}
	X = aw
	J = a1
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	K = X
	Z = w
	aa = J
z:
	de = m.G1
	if Z != 0 {
		goto A
	}
	bL = 1
B:
	if bL != 0 {
		goto C
	}
	bX = Z
D:
	d0 = m.G1
	if d0 == 0 {
		goto E
	}
	bZ = bX
F:
	h = K
	b0 = bZ
	f = aa
w:
	d1 = m.G1
	if d1 == 0 {
		goto G
	}
	y = b0
H:
	d2 = m.G1
	if y != 0 {
		goto I
	}
	b1 = 1
J:
	if b1 != 0 {
		goto K
	}
L:
	d5 = m.G1
	if e != 0 {
		goto M
	}
	b2 = 1
N:
	if b2 != 0 {
		goto O
	}
	an = h
P:
	fM = m.G1
	if fM == 0 {
		goto Q
	}
	aQ = e
R:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	aR = aQ
T:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	z = an
V:
	fU = m.G1
	if fU == 0 {
		goto W
	}
	cC = aR
X:
	bu = cC
	aS = z
Y:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
aa:
	ao = bu
	ap = aS
e:
	fY = m.G1
	if fY == 0 {
		goto ab
	}
	cD = ao
	bv = ap
	aT = y
	bw = f
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	aU = cD
	aV = d
ae:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
ag:
	f4 = m.G1
	if f4 == 0 {
		goto ah
	}
	cE = aU
	bx = aV
	aW = bv
	aX = aT
	by = bw
ai:
	f5 = m.G1
	if f5 == 0 {
		goto aj
	}
	aY = cE
	bz = c
ak:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	f9 = m.G1
	if f9 == 0 {
		goto an
	}
	aZ = aY
	bA = bx
	bB = bz
	bC = aW
	bD = aX
	bE = by
ao:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(g == 9) != 0 {
		goto ap
	}
aq:
	gc = m.G1
	if gc == 0 {
		goto ar
	}
	aq = aZ
	ar = bA
	R = bB
	as = bC
	at = bD
	au = bE
g:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 10) != 0 {
		goto as
	}
at:
	gf = m.G1
	if gf == 0 {
		goto au
	}
	S = aq
	T = ar
	H = R
	U = as
	V = at
	W = au
b:
	gg = m.G1
	if gg == 0 {
		goto av
	}
	bF = S
	bG = T
aw:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(g == 11) != 0 {
		goto ax
	}
ay:
	gm = m.G1
	if gm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 28
	cM = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cN
	d = cT
	c = cO
	a0 = cP
	bH = cQ
	bI = cR
	av = cS
	goto n
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = q
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = p
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 28
	m.StepsLeft = b
	return 0
o:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g = c0
	goto p
q:
	c2 = m.G0
	bJ = c2 - 48
	m.G0 = bJ
	c3 = *(*int32)(unsafe.Add(a, _consts[95]))
	w = base.B2i32(c3 != c)
	t = bJ
	goto r
s:
	if w != 0 {
		X = a0
		J = av
		goto x
	}
	aw = 18067316
	goto t
u:
	m.StepsLeft = b - 1
	c6 = Fn6664(m)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		j = e
		k = d
		l = c
		n = aw
		o = w
		p = av
		q = 0
		goto a
	}
	a1 = c6
	goto v
y:
	if c == 0 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	if c&3 != 0 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if da&31 != 12 {
		S = e
		T = d
		H = c
		U = X
		V = w
		W = J
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = db & -2
	a2 = Y
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18067252 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if a3 != 0 {
		a2 = a3
		goto aA
	}
	S = e
	T = d
	H = c
	U = a3
	V = Y
	W = J
	goto b
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dc = base.B2i32(ax == 0)
	if ax == 0 {
		cD = e
		bv = dc
		aT = Y
		bw = ax
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	K = dd
	Z = base.B2i32(Y != 18067352)
	aa = ax
	goto z
A:
	bL = de
	goto B
C:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 1) != 0 {
		goto aC
	}
	bW = Z
aD:
	bX = bW
	goto D
aC:
	a4 = 0
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	B = aa
	az = c
	bM = a4
	bN = a4
aF:
	dp = m.G1
	if dp == 2 {
		goto aG
	}
	ab = a4
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	aA = bM
	x = bN
aJ:
	dz = m.G1
	if aA != 0 {
		goto aK
	}
	bP = 1
aL:
	if bP == 0 {
		goto c
	}
	dA = m.G1
	bQ = 0
	if base.B2i32(dA == bQ)|base.B2i32(ab == bQ) != 0 {
		goto aM
	}
	bR = aA
aN:
	dD = m.G1
	if dD == 0 {
		goto aO
	}
	aB = bR
aP:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ab == 1) != 0 {
		goto aQ
	}
	aC = aB
aR:
	dI = m.G1
	if dI == 0 {
		goto aS
	}
aT:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 2) != 0 {
		goto aU
	}
	L = aC
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
aX:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ab == 3) != 0 {
		goto aY
	}
c:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bV = 1
	dZ = m.G1
	if dZ == bV {
		j = e
		k = d
		l = c
		n = K
		o = Z
		p = aa
		q = bV
		goto a
	}
	bW = bU
	goto aD
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	dm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	B = dl
	az = do
	bM = dm
	bN = dn
	goto aF
f:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = x
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	bU = 0
	goto i
aG:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	ab = dv
	goto aH
aI:
	dx = m.G0
	bO = dx - 32
	m.G0 = bO
	dy = *(*int32)(unsafe.Add(a, uint32(B+2500)))
	aA = dy
	x = bO
	goto aJ
aK:
	bP = dz
	goto aL
aM:
	m.StepsLeft = b - 1
	dB = Fn6666(m, x, 16, B)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aD = aA
		aE = 0
		goto f
	}
	bR = dB
	goto aN
aO:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(dE) <= 1 {
		goto a0
	}
	bS = 4
a1:
	aB = bS
	goto aP
a0:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	bS = 5
	goto a1
aQ:
	m.StepsLeft = b - 1
	dG = Fn3169(m, x, aB, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dH = m.G1
	if dH == bT {
		aD = aB
		aE = bT
		goto f
	}
	aC = dG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn9732(m, x, 16)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	dK = Fn6667(m, 18067316, B, aC)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aD = aC
		aE = 2
		goto f
	}
	L = dK
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	if az == 0 {
		goto c
	}
	if L == 0 {
		goto c
	}
	if L&3 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4361(m, az, L)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		aD = L
		aE = 3
		goto f
	}
	goto c
aZ:
	m.G0 = x + 32
	bU = B
	goto i
E:
	bY = base.B2i32(K == 0)
	if K == 0 {
		S = e
		T = d
		H = c
		U = K
		V = bY
		W = aa
		goto b
	}
	bZ = bY
	goto F
G:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if ac != 1 {
		cE = e
		bx = d
		aW = h
		aX = ac
		by = f
		goto ai
	}
	if 2 <= uint32(e) {
		aZ = e
		bA = d
		bB = c
		bC = h
		bD = ac
		bE = f
		goto ao
	}
	if c == 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = ac
		au = f
		goto g
	}
	if c&3 != 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = ac
		au = f
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&2048 != 0 {
		aq = e
		ar = d
		R = c
		as = h
		at = a5
		au = f
		goto g
	}
	y = base.B2i32(a5&16415 != 16389)
	goto H
I:
	b1 = d2
	goto J
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 2) != 0 {
		goto a2
	}
a3:
	goto L
a2:
	m.StepsLeft = b - 1
	Fn7454(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = e
		k = d
		l = c
		n = h
		o = y
		p = f
		q = 2
		goto a
	}
	goto a3
M:
	b2 = d5
	goto N
O:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 3) != 0 {
		goto a4
	}
	v = h
a5:
	fK = m.G1
	if fK == 0 {
		goto a6
	}
	an = v
	goto P
a4:
	d7 = m.G1
	if d7 == 2 {
		goto a7
	}
	b3 = r
	b4 = r
	a6 = r
	C = h
	b5 = r
	D = f
a8:
	ei = m.G1
	if ei == 2 {
		goto a9
	}
	O = r
ba:
	ep = m.G1
	if ep == 0 {
		goto bb
	}
	b8 = 0
	ad = b3
	i = b4
	E = b5
	a8 = r
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	s = a6
	b9 = a8
be:
	et = m.G1
	if et == 0 {
		goto bf
	}
	aG = ad
bg:
	eu = m.G1
	cb = 0
	if base.B2i32(eu == cb)|base.B2i32(O == cb) != 0 {
		goto bh
	}
	cn = aG
bi:
	u = cn
bj:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(O == 1) != 0 {
		goto bk
	}
bl:
	fi = m.G1
	if fi == 0 {
		goto bm
	}
	aO = C
bn:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(O == 2) != 0 {
		goto bo
	}
bp:
	fm = m.G1
	if fm == 0 {
		goto bq
	}
	aP = i
	bk = aO
	bl = D
br:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(O == 3) != 0 {
		goto bs
	}
	bm = aP
bt:
	fr = m.G1
	if fr == 0 {
		goto bu
	}
	cv = u
	bo = bm
	cw = s
	bp = bk
	bq = bl
bv:
	fu = m.G1
	if fu == 0 {
		goto bw
	}
	br = cv
	bs = bp
bx:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(O == 4) != 0 {
		goto by
	}
bz:
	fy = m.G1
	if fy != 0 {
		goto bA
	}
	cy = 1
bB:
	cz = cy
bC:
	fz = m.G1
	if fz == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fJ = m.G1
	if fJ == 1 {
		j = e
		k = d
		l = c
		n = h
		o = y
		p = f
		q = 3
		goto a
	}
	v = cA
	goto a5
a7:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 24
	eb = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	ed = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(N)+20))
	b3 = ee
	b4 = ef
	a6 = eh
	C = ec
	b5 = eg
	D = ed
	goto a8
d:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = am
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aj
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 24
	cA = 0
	goto j
a9:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	O = eo
	goto ba
bb:
	eq = m.G0
	a7 = eq - 16
	m.G0 = a7
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	b6 = er + 31
	b7 = int32(uint32(b6) >> 5)
	b8 = b6
	ad = a7
	i = b7
	E = a7
	a8 = base.B2i32(b7 == 0)
	goto bc
bd:
	if a8 != 0 {
		cv = ad
		bo = i
		cw = a6
		bp = C
		bq = D
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = 0
	s = i << 2
	b9 = base.B2i32(8191 < uint32(b8))
	goto be
bf:
	if b9 != 0 {
		aG = E + 12
		goto bg
	}
	ca = ad - (s+15)&1073741808
	m.G0 = ca
	u = ca
	goto bj
bh:
	ae = 0
	ev = m.G1
	if ev == 2 {
		goto bE
	}
	a9 = aG
	af = s
	ba = 1
	cc = ae
	cd = ae
	aH = ae
	aI = ae
bF:
	eH = m.G1
	if eH == 2 {
		goto bG
	}
	aJ = ae
bH:
	eO = m.G1
	if eO == 0 {
		goto bI
	}
	aK = cc
	aL = cd
bJ:
	eQ = m.G1
	if eQ == 0 {
		goto bK
	}
	aM = a9
bL:
	eS = m.G1
	cf = 0
	if base.B2i32(eS == cf)|base.B2i32(aJ == cf) != 0 {
		goto bM
	}
bN:
	eU = m.G1
	if eU == 0 {
		goto bO
	}
	ag = aM
bP:
	eV = m.G1
	if eV == 0 {
		goto bQ
	}
	aN = aK
bR:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aJ == 1) != 0 {
		goto bS
	}
	P = aN
bT:
	eZ = m.G1
	if eZ == 0 {
		goto bU
	}
	bb = aH
	bc = aI
bV:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aJ == 2) != 0 {
		goto bW
	}
	bd = ag
bX:
	e4 = m.G1
	if e4 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		ah = aG
		ai = i
		aj = s
		ak = C
		al = D
		am = 0
		goto d
	}
	cn = cm
	goto bi
bE:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 28
	ez = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(F)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = eA
	af = eG
	ba = eB
	cc = eC
	cd = eD
	aH = eE
	aI = eF
	goto bF
h:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bi
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bh
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 28
	cm = 0
	goto k
bG:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aJ = eN
	goto bH
bI:
	eP = m.G0
	ce = eP - 16
	m.G0 = ce
	aK = base.B2i32(0 <= af)
	aL = ce
	goto bJ
bK:
	if aK != 0 {
		ag = a9
		goto bP
	}
	eR = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = eR
	goto bL
bM:
	cg = 0
	m.StepsLeft = b - 1
	Fn3887(m, aM, 16963171, cg)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		be = aM
		bf = aK
		bg = aH
		bh = aI
		bi = cg
		goto h
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	ch = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ch
	aN = ch
	goto bR
bS:
	ci = 0
	m.StepsLeft = b - 1
	eX = Fn4353(m, aN, ci, 32794, 1610612736, ci, 16)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eY = m.G1
	if eY == cj {
		be = ag
		bf = aN
		bg = aH
		bh = aI
		bi = cj
		goto h
	}
	P = eX
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	ck = P + 12
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(e0)
	cl = P + 4
	*(*int64)(unsafe.Add(a, uint32(cl))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = P
	bb = ck
	bc = cl
	goto bV
bW:
	m.StepsLeft = b - 1
	e2 = Fn4485(m, af)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		be = ag
		bf = P
		bg = bb
		bh = bc
		bi = 2
		goto h
	}
	bd = e2
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = af
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ba)
	m.G0 = aL + 16
	cm = bd
	goto k
bk:
	m.StepsLeft = b - 1
	fg = Fn6666(m, u, s, i)
	a = m.M
	b = m.StepsLeft
	co = 1
	fh = m.G1
	if fh == co {
		ah = u
		ai = i
		aj = s
		ak = C
		al = D
		am = co
		goto d
	}
	goto bl
bm:
	fj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	aO = fj
	goto bn
bo:
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32, int32))(m, D, u, i)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		ah = u
		ai = i
		aj = s
		ak = aO
		al = D
		am = 2
		goto d
	}
	goto bp
bq:
	bj = u + i<<2
	fn = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	cp = base.B2i32(1 < uint32(fn))
	if cp == 0 {
		goto bZ
	}
	cr = i
b0:
	aP = cr
	bk = bj
	bl = cp
	goto br
bZ:
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cq
	cr = i + cq
	goto b0
bs:
	m.StepsLeft = b - 1
	fp = Fn3169(m, u, aP, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ah = u
		ai = aP
		aj = s
		ak = bk
		al = bl
		am = 3
		goto d
	}
	bm = fp
	goto bt
bu:
	if s != 0 {
		goto b1
	}
b2:
	bn = E + 12
	fs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if fs == 0 {
		goto l
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bn)))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = ct
	if cs == ct {
		goto l
	}
	cu = cs + 4
	ft = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(cu))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, ft)
	a = m.M
	b = m.StepsLeft
l:
	cz = bm
	goto bC
b1:
	base.MemoryFill(m, u, int32(0), s)
	goto b2
bw:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	cx = 8
	fv = *(*int32)(unsafe.Add(a, uint32(bp+cx)))
	br = E + cx
	bs = fv
	goto bx
by:
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32, int32))(m, bq, br, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		ah = br
		ai = bo
		aj = cw
		ak = bs
		al = bq
		am = 4
		goto d
	}
	goto bz
bA:
	cy = bo
	goto bB
bD:
	m.G0 = E + 16
	cA = cz
	goto j
a6:
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	fL = base.B2i32(v == 0)
	if v == 0 {
		ao = fL
		ap = v
		goto e
	}
	cB = base.B2i32(v&3 == 0)
	if v&3 == 0 {
		bu = cB
		aS = v
		goto Y
	}
	ao = cB
	ap = v
	goto e
Q:
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = fN
	goto R
S:
	m.StepsLeft = b - 1
	fP = Fn5989(m, aQ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		j = aQ
		k = d
		l = c
		n = an
		o = y
		p = f
		q = 4
		goto a
	}
	aR = fP
	goto T
U:
	m.StepsLeft = b - 1
	fS = Fn6667(m, an, f, aR)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		j = aR
		k = d
		l = c
		n = an
		o = y
		p = f
		q = 5
		goto a
	}
	z = fS
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	fV = base.B2i32(z == 0)
	if z == 0 {
		ao = fV
		ap = z
		goto e
	}
	bt = z & 3
	if bt != 0 {
		ao = bt
		ap = z
		goto e
	}
	cC = bt
	goto X
Z:
	m.StepsLeft = b - 1
	Fn4361(m, c, aS)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		j = bu
		k = d
		l = c
		n = aS
		o = y
		p = f
		q = 6
		goto a
	}
	goto aa
ab:
	m.G0 = t + 48
	m.StepsLeft = b
	return c
ad:
	f0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = t + 32
	aV = f1
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3887(m, aV, 16816083, aU)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		j = aU
		k = aV
		l = c
		n = bv
		o = aT
		p = bw
		q = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aW+5))))
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cF
	f6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = f6
	bz = cF
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3887(m, aY, 16902885, t)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		j = aY
		k = bx
		l = bz
		n = aW
		o = aX
		p = by
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cG = 1
	m.StepsLeft = b - 1
	Fn8492(m, aZ, 0, cG)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == cG {
		j = aZ
		k = bA
		l = bB
		n = bC
		o = bD
		p = bE
		q = 9
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn3997(m, R)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = aq
		k = ar
		l = R
		n = as
		o = at
		p = au
		q = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cH = 16
	gh = *(*int32)(unsafe.Add(a, uint32(H+cH)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh&-2)))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = gi
	gj = *(*int32)(unsafe.Add(a, _consts[11]))
	bF = t + cH
	bG = gj
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3887(m, bG, 16817870, bF)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		j = bF
		k = bG
		l = H
		n = U
		o = V
		p = W
		q = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6938(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ea, eb, ec, ed, ee, f, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, c, b5, p, b6, T, q, r, be, s, t int32
	var b7, u, an, k, l, eu, ev, ew, ex, ey, ez, eA, n, eB, eC, ao int32
	var eD, ap, v, o, eE, eF, eG, aq, d, eH, b8, b9, eI, eJ, eK, eL int32
	var eM, ca, eN, eO, ar, cb, eP, bf, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var cc, eY, eZ, bg, e0, cd, e1, e2, bh, e3, e4, e5, e6, e7, e8, ce int32
	var e9, fa, fb, cf, fc, i, fd, fe, as, ff, cg, fg, fh, ch, fi, X int32
	var fj, fk, bi, fl, ci, cj, ck, cl, Y, Z, cm, fm, fn, fo, fp, fq int32
	var cn, fr, co, cp, bj, cq, fs, cr, at, aa, ft, cs, ct, au, av, fu int32
	var ab, fv, fw, fx, fy, fz, N, fA, fB, fC, fD, fE, fF, fG, bk, ac int32
	var bl, cu, cv, aw, ax, fH, fI, fJ, fK, fL, fM, fN, ay, fO, fP, cw int32
	var az, aA, fQ, fR, aB, fS, cx, cy, fT, fU, ad, fV, cz, aC, fW, cA int32
	var fX, cB, fY, U, fZ, cC, f0, cD, bm, bn, f1, f2, f3, bo, f4, bp int32
	var bq, br, bs, bt, f5, f6, f7, f8, f9, ga, O, gb, gc, gd, cE, ge int32
	var cF, cG, bu, h, gf, cH, cI, bv, gg, cJ, cK, cL, cM, cN, ae, P int32
	var cO, aD, gh, gi, gj, aE, gk, gl, cP, cQ, cR, aF, bw, bx, cS, by int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, bz, aG, j, aH, aI, aJ int32
	var bA, aK, aL, V, gm, gn, gp, c3, c4, gq, gr, c5, aM, Q, gs, c6 int32
	var c7, c8, c9, W, aN, da, aO, aP, db, dc, gt, dd, bB, R, af, gu int32
	var gv, gw, gx, gy, gz, bC, gA, gB, gC, aQ, bD, bE, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, de, df, gL, gM, dg, gN, gO, gP, gQ, gR, gS, gT int32
	var bF, gU, gV, gW, dh, gX, aR, gY, bG, di, bH, dj, dk, dl, dm, bI int32
	var aS, bJ, aT, aU, aV, ag, gZ, g0, g1, ah, g2, aW, g3, dn, do, dp int32
	var ai, aj, ak, al, K, dq, am, L, g4, g5, bK, g6, dr, g7, ds, dt int32
	var du, aX, g8, g9, ha, bL, hb, hc, hd, he, hf, dv, hg, aY, hh, hi int32
	var hj, bM, hk, hl, dw, aZ, hm, dx, dy, dz, bN, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, hn, a0, ho, dL, dM, dN, hp, dO, bO, a1 int32
	var a2, S, a3, a4, a5, a6, a7, a8, a9, ba, hq, dP, bb, dQ, dR, bc int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, hr, b1, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, hs, d4, ht, hu, hv, hw int32
	var hx, d5, hy, hz, b2, d6, hA, hB, hC, hD, hE, hF, hG, d7, hH, hI int32
	var bd, hJ, b3, b4, hK, d8, hL, hM, hN, hO, hP, hQ, hR, hS, d9, hT int32
	var hU, hV, hW, hX, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, hY, hZ, h0, h1, h2, h3, g, h4, h5, h6 int32
	e = 0
	ea = m.G1
	if ea == 2 {
		goto l
	}
	c = l0
	b5 = e
	p = e
	b6 = e
	T = e
	q = e
	r = e
	be = e
	s = e
	t = e
	b7 = e
	u = e
	an = e
	k = e
	l = e
m:
	eu = m.G1
	if eu == 2 {
		goto n
	}
	n = e
o:
	eB = m.G1
	if eB == 0 {
		goto p
	}
	ap = b5
	v = b6
	o = b7
q:
	eE = m.G1
	if eE == 0 {
		goto r
	}
	aq = ap
	d = be
s:
	eH = m.G1
	b8 = 0
	if base.B2i32(eH == b8)|base.B2i32(n == b8) != 0 {
		goto t
	}
	i = an
u:
	fd = m.G1
	if fd == 0 {
		goto v
	}
	as = aq
w:
	ff = m.G1
	if as != 0 {
		goto x
	}
	cg = 1
y:
	if cg != 0 {
		goto z
	}
	cq = T
A:
	fs = m.G1
	if fs == 0 {
		goto B
	}
	at = as
	aa = cq
C:
	ft = m.G1
	if ft == 0 {
		goto D
	}
	au = at
	av = aa
E:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	cF = u
G:
	cG = au
	bu = av
	h = cF
H:
	gf = m.G1
	if gf == 0 {
		goto I
	}
	bz = cG
	aG = p
	j = v
	aH = bu
	aI = q
	aJ = r
	bA = s
	aK = t
	aL = k
	V = l
J:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	gp = m.G1
	if gp == 0 {
		goto M
	}
	aM = bz
	Q = bA
N:
	gs = m.G1
	if gs == 0 {
		goto O
	}
	c6 = aM
	c7 = aG
	c8 = aI
	c9 = aJ
P:
	W = c6
	aN = c7
	da = aH
	aO = c8
	aP = c9
	db = aK
	dc = aL
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto R
	}
	bB = da
	R = db
	af = dc
S:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
	aR = bB
U:
	gY = m.G1
	if gY == 0 {
		goto V
	}
	dj = W
	dk = aN
	dl = aO
	dm = aP
W:
	bI = dj
	aS = dk
	bJ = aR
	aT = dl
	aU = dm
	aV = R
	ag = af
X:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
	ah = bJ
Z:
	g2 = m.G1
	if g2 != 0 {
		goto aa
	}
	aW = base.B2i32(d <= 0)
ab:
	g3 = m.G1
	if g3 == 0 {
		goto ac
	}
	dn = aW
	do = aT
	dp = aU
	ai = Q
	aj = aV
	ak = i
	al = V
ad:
	K = dn
	dq = aS
	am = do
	L = dp
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = m.G1
	if g4 == 0 {
		goto af
	}
	bK = dq
ag:
	g6 = m.G1
	if g6 == 0 {
		goto ah
	}
	aX = bK
ai:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(n == 6) != 0 {
		goto aj
	}
	bL = aX
ak:
	hb = m.G1
	if hb == 0 {
		goto al
	}
	aY = bL
am:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(n == 7) != 0 {
		goto an
	}
	bM = aY
ao:
	hk = m.G1
	if hk != 0 {
		goto ap
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	dw = hl
aq:
	aZ = dw
ar:
	hm = m.G1
	if hm == 0 {
		goto as
	}
	dA = K
	dB = am
	dC = L
at:
	dD = dA
	dE = aZ
	dF = dB
	dG = dC
	dH = ai
	dI = aj
	dJ = ak
	dK = al
au:
	hn = m.G1
	if hn == 0 {
		goto av
	}
	dO = dD
aw:
	bO = dO
	a1 = dE
	a2 = j
	S = ah
	a3 = dF
	a4 = dG
	a5 = dH
	a6 = dI
	a7 = h
	a8 = dJ
	a9 = ag
	ba = dK
c:
	hq = m.G1
	if hq == 0 {
		goto ax
	}
	dR = bO
ay:
	bc = dR
	bP = a1
	bQ = a2
	bR = S
	bS = a3
	bT = a4
	bU = d
	bV = a5
	bW = a6
	bX = a7
	bY = a8
	bZ = a9
	b0 = ba
d:
	hr = m.G1
	if hr == 0 {
		goto az
	}
	b1 = bc
	dS = bP
	dT = bQ
	dU = bR
	dV = bS
	dW = bT
	dX = bU
	dY = bV
	dZ = bW
	d0 = bX
	d1 = bY
	d2 = bZ
	d3 = b0
aA:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(n == 8) != 0 {
		goto aB
	}
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 60
	ee = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+24))
	el = *(*int32)(unsafe.Add(a, uint32(f)+28))
	em = *(*int32)(unsafe.Add(a, uint32(f)+32))
	en = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	er = *(*int32)(unsafe.Add(a, uint32(f)+52))
	es = *(*int32)(unsafe.Add(a, uint32(f)+56))
	et = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ef
	b5 = eg
	p = eh
	b6 = ei
	T = et
	q = ej
	r = ek
	be = el
	s = em
	t = en
	b7 = eo
	u = ep
	an = eq
	k = er
	l = es
	goto m
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = J
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 60
	m.StepsLeft = b
	return 0
n:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	n = eA
	goto o
p:
	eC = m.G0
	ao = eC - 16
	m.G0 = ao
	eD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 2
	ap = eD
	v = ao
	o = ao
	goto q
r:
	if ap != 0 {
		bc = ap
		bP = p
		bQ = v
		bR = T
		bS = q
		bT = r
		bU = be
		bV = s
		bW = t
		bX = u
		bY = an
		bZ = k
		b0 = l
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aq = eF
	d = eG
	goto s
t:
	b9 = 0
	eI = m.G1
	if eI == 2 {
		goto aE
	}
	ar = aq
	cb = b9
aF:
	eP = m.G1
	if eP != 0 {
		goto aG
	}
	bf = 0
aH:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto aI
	}
	cc = b9
aJ:
	if base.B2i32(eQ == 0)|base.B2i32(cc == 0) != 0 {
		goto aK
	}
	bg = ar
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		w = aq
		x = p
		y = v
		z = T
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = an
		H = k
		I = l
		J = 0
		goto a
	}
	i = cf
	goto u
aN:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ar
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bf
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	cf = 0
	goto e
aE:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)))
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ar = eN
	cb = eO
	goto aF
aG:
	bf = cb
	goto aH
aI:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cc = eX
	goto aJ
aK:
	m.StepsLeft = b - 1
	eY = Fn3462(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto aN
	}
	bg = eY
	goto aL
aM:
	if bg < 0 {
		bh = bf
		goto f
	}
	cd = bg & 16777215
	e1 = *(*int32)(unsafe.Add(a, _consts[96]))
	if e1 <= cd {
		bh = 0
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[97])))
	bh = e2
f:
	cf = bh
	goto e
v:
	fe = *(*int32)(unsafe.Add(a, uint32(i+8)))
	as = base.B2i32(fe != 1)
	goto w
x:
	cg = ff
	goto y
z:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(n == 1) != 0 {
		goto aO
	}
	X = T
aP:
	fj = m.G1
	if fj == 0 {
		goto aQ
	}
	cq = X
	goto A
aO:
	m.StepsLeft = b - 1
	fh = Fn4430(m, d, 8)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fi = m.G1
	if fi == ch {
		w = as
		x = p
		y = v
		z = T
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = ch
		goto a
	}
	X = fh
	goto aP
aQ:
	fk = base.B2i32(d <= 0)
	if d <= 0 {
		bO = fk
		a1 = p
		a2 = v
		S = X
		a3 = q
		a4 = r
		a5 = s
		a6 = t
		a7 = u
		a8 = i
		a9 = k
		ba = l
		goto c
	}
	bi = c + 36
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = fl & 8192
	cj = c + 28
	ck = c + 44
	cl = c + 48
	Y = 0
	Z = X
	cm = d
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci != 0 {
		goto aS
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y+bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cj)))
	cn = fq<<2 + bi
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(cn+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = fr
	co = Y + 4
	cp = Z + 8
	bj = cm - 1
	if bj != 0 {
		Y = co
		Z = cp
		cm = bj
		goto aR
	}
	bO = co
	a1 = ci
	a2 = cp
	S = X
	a3 = bi
	a4 = bj
	a5 = ck
	a6 = cj
	a7 = u
	a8 = cl
	a9 = k
	ba = l
	goto c
aS:
	fm = *(*int32)(unsafe.Add(a, uint32(ck)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = fo
	goto aT
B:
	cr = d << 1
	at = cr
	aa = base.B2i32(127 < uint32(cr))
	goto C
D:
	if aa == 0 {
		goto aU
	}
	if 536870912 <= uint32(at) {
		b1 = at
		dS = p
		dT = v
		dU = aa
		dV = q
		dW = r
		dX = d
		dY = s
		dZ = t
		d0 = u
		d1 = i
		d2 = k
		d3 = l
		goto aA
	}
	au = d << 4
	av = o + 12
	goto E
aU:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cs = d << 4
	ct = v - cs
	m.G0 = ct
	cG = cs
	bu = aa
	h = ct
	goto H
F:
	ab = 0
	fv = m.G1
	if fv == 2 {
		goto aV
	}
	bk = av
	ac = au
	bl = 1
	cu = ab
	cv = ab
	aw = ab
	ax = ab
aW:
	fH = m.G1
	if fH == 2 {
		goto aX
	}
	ay = ab
aY:
	fO = m.G1
	if fO == 0 {
		goto aZ
	}
	az = cu
	aA = cv
a0:
	fQ = m.G1
	if fQ == 0 {
		goto a1
	}
	aB = bk
a2:
	fS = m.G1
	cx = 0
	if base.B2i32(fS == cx)|base.B2i32(ay == cx) != 0 {
		goto a3
	}
a4:
	fU = m.G1
	if fU == 0 {
		goto a5
	}
	ad = aB
a6:
	fV = m.G1
	if fV == 0 {
		goto a7
	}
	aC = az
a8:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(ay == 1) != 0 {
		goto a9
	}
	U = aC
ba:
	fZ = m.G1
	if fZ == 0 {
		goto bb
	}
	bm = aw
	bn = ax
bc:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ay == 2) != 0 {
		goto bd
	}
	bo = ad
be:
	f4 = m.G1
	if f4 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ge = m.G1
	if ge == 1 {
		w = au
		x = p
		y = v
		z = av
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = 2
		goto a
	}
	cF = cE
	goto G
aV:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 28
	fz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bk = fA
	ac = fG
	bl = fB
	cu = fC
	cv = fD
	aw = fE
	ax = fF
	goto aW
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = bt
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bs
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	cE = 0
	goto g
aX:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	ay = fN
	goto aY
aZ:
	fP = m.G0
	cw = fP - 16
	m.G0 = cw
	az = base.B2i32(0 <= ac)
	aA = cw
	goto a0
a1:
	if az != 0 {
		ad = bk
		goto a6
	}
	fR = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = fR
	goto a2
a3:
	cy = 0
	m.StepsLeft = b - 1
	Fn3887(m, aB, 16963171, cy)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		bp = aB
		bq = az
		br = aw
		bs = ax
		bt = cy
		goto b
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cz
	aC = cz
	goto a8
a9:
	cA = 0
	m.StepsLeft = b - 1
	fX = Fn4353(m, aC, cA, 32794, 1610612736, cA, 16)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fY = m.G1
	if fY == cB {
		bp = ad
		bq = aC
		br = aw
		bs = ax
		bt = cB
		goto b
	}
	U = fX
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	cC = U + 12
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(f0)
	cD = U + 4
	*(*int64)(unsafe.Add(a, uint32(cD))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = U
	bm = cC
	bn = cD
	goto bc
bd:
	m.StepsLeft = b - 1
	f2 = Fn4485(m, ac)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bp = ad
		bq = U
		br = bm
		bs = bn
		bt = 2
		goto b
	}
	bo = f2
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bl)
	m.G0 = aA + 16
	cE = bo
	goto g
I:
	cH = 0
	cI = base.B2i32(cH < d)
	if cI == cH {
		goto bg
	}
	bv = c + 36
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = gg & 8192
	cK = c + 28
	cL = c + 44
	cM = c + 48
	cN = 0
	ae = cN
	P = cN
	cO = d
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 0 {
		goto bi
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cL)))
	aE = *(*int32)(unsafe.Add(a, uint32(gj+ae)))
	gk = base.B2i32(aE < 0)
	if aE < 0 {
		aF = P
		bw = aE
		bx = gk
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P<<3+h))) = aE
	gl = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = gl
bj:
	cQ = P<<3 + h + 8
	cR = *(*int32)(unsafe.Add(a, uint32(ae+cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	aF = P + 2
	bw = cR
	bx = cQ
h:
	cS = ae + 4
	by = cO - 1
	if by != 0 {
		ae = cS
		P = aF
		cO = by
		goto bh
	}
	cT = cS
	cU = cJ
	cV = aF
	cW = cK
	cX = bw
	cY = by
	cZ = cL
	c0 = bv
	c1 = bx
	c2 = cM
bk:
	bz = cT
	aG = cU
	j = cV
	aH = cW
	aI = cX
	aJ = cY
	bA = cZ
	aK = c0
	aL = c1
	V = c2
	goto J
bg:
	cT = cI
	cU = p
	cV = 0
	cW = bu
	cX = q
	cY = r
	cZ = s
	c0 = t
	c1 = k
	c2 = l
	goto bk
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(ae+bv)))
	gh = base.B2i32(aD < 0)
	if aD < 0 {
		aF = P
		bw = aD
		bx = gh
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P<<3+h))) = aD
	gi = *(*int32)(unsafe.Add(a, uint32(cK)))
	cP = bv + gi<<2
	goto bj
K:
	m.StepsLeft = b - 1
	Fn9727(m, h, j, 8, 3911)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		w = bz
		x = aG
		y = j
		z = aH
		A = aI
		B = aJ
		C = d
		D = bA
		E = aK
		F = h
		G = i
		H = aL
		I = V
		J = 3
		goto a
	}
	goto L
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = c3 + 16
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	if gq&32 != 0 {
		goto bl
	}
	c5 = c4
bm:
	aM = base.B2i32(j <= 0)
	Q = c5
	goto N
bl:
	gr = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gr
	goto bm
O:
	if aM != 0 {
		bI = aM
		aS = aG
		bJ = aH
		aT = aI
		aU = aJ
		aV = aK
		ag = aL
		goto X
	}
	c6 = h
	c7 = Q
	c8 = j
	c9 = 0
	goto P
R:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	bB = dd
	R = Q + dd
	af = W + 4
	goto S
T:
	gv = m.G1
	if gv == 2 {
		goto bn
	}
	aQ = aN
	bD = R
	bE = i
bo:
	gD = m.G1
	gE = m.G1
	if gE == 2 {
		goto bp
	}
	de = 0
bq:
	if base.B2i32(gD == 0)|base.B2i32(de == 0) != 0 {
		goto br
	}
	dg = aQ
bs:
	gN = m.G1
	if gN == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gX = m.G1
	if gX == 1 {
		w = W
		x = aN
		y = j
		z = bB
		A = aO
		B = aP
		C = d
		D = Q
		E = R
		F = h
		G = i
		H = af
		I = V
		J = 4
		goto a
	}
	aR = dh
	goto U
bn:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bC)))
	gB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aQ = gA
	bD = gB
	bE = gC
	goto bo
bu:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = df
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	dh = 0
	goto i
bp:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	de = gK
	goto bq
br:
	df = 0
	m.StepsLeft = b - 1
	gL = Fn7490(m, aQ, bD, bE, df)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bu
	}
	dg = gL
	goto bs
bt:
	dh = dg
	goto i
V:
	bG = aR + aP
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	di = W + 8
	bH = aO - 1
	if bH != 0 {
		W = di
		aN = R
		da = aR
		aO = bH
		aP = bG
		db = R
		dc = af
		goto Q
	}
	dj = di
	dk = R
	dl = bH
	dm = bG
	goto W
Y:
	m.StepsLeft = b - 1
	g0 = Fn4430(m, d, 8)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		w = bI
		x = aS
		y = j
		z = bJ
		A = aT
		B = aU
		C = d
		D = Q
		E = aV
		F = h
		G = i
		H = ag
		I = V
		J = 5
		goto a
	}
	ah = g0
	goto Z
aa:
	aW = bI
	goto ab
ac:
	if aW != 0 {
		dD = aW
		dE = aS
		dF = aT
		dG = aU
		dH = Q
		dI = aV
		dJ = i
		dK = V
		goto au
	}
	dn = ah
	do = d
	dp = 0
	ai = c + 36
	aj = c + 44
	ak = c + 28
	al = c + 48
	goto ad
af:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bK = g5 & 32
	goto ag
ah:
	if bK == 0 {
		goto bv
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ds = *(*int32)(unsafe.Add(a, uint32(L+g7)))
	if 0 <= ds {
		du = ds
		goto j
	}
bw:
	dt = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	aZ = dt
	goto ar
j:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = du
	aX = o + 4
	goto ai
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(c+L+36)))
	if dr < 0 {
		goto bw
	}
	du = dr
	goto j
aj:
	m.StepsLeft = b - 1
	g9 = Fn9724(m, aX, h, j, 8, 3911)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		w = K
		x = aX
		y = j
		z = ah
		A = am
		B = L
		C = d
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 6
		goto a
	}
	bL = g9
	goto ak
al:
	hc = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hd&32 != 0 {
		goto bx
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	dv = ai + hf<<2
by:
	hg = *(*int32)(unsafe.Add(a, uint32(dv+L)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hg
	aY = o + 4
	goto am
bx:
	he = *(*int32)(unsafe.Add(a, uint32(al)))
	dv = he
	goto by
an:
	m.StepsLeft = b - 1
	hi = Fn9724(m, aY, h, j, 8, 3911)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		w = K
		x = aY
		y = j
		z = ah
		A = am
		B = L
		C = d
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 7
		goto a
	}
	bM = hi
	goto ao
ap:
	dw = bM
	goto aq
as:
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(K+dx))) = aZ
	dy = L + dx
	dz = K + 8
	bN = am - 1
	if bN != 0 {
		K = dz
		dq = aZ
		am = bN
		L = dy
		goto ae
	}
	dA = dz
	dB = bN
	dC = dy
	goto at
av:
	a0 = o + 12
	ho = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ho == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a0)))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = dM
	if dL == dM {
		goto k
	}
	dN = dL + 4
	hp = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dN))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, hp)
	a = m.M
	b = m.StepsLeft
k:
	dO = a0
	goto aw
ax:
	dP = c + 24
	bb = *(*int32)(unsafe.Add(a, uint32(dP)))
	if bb != 0 {
		goto bz
	}
	dQ = S
bA:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if bb != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	dR = S
	goto ay
bz:
	dQ = bb
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4506(m, S)
	a = m.M
	b = m.StepsLeft
	bc = bb
	bP = a1
	bQ = a2
	bR = S
	bS = a3
	bT = a4
	bU = d
	bV = a5
	bW = a6
	bX = a7
	bY = a8
	bZ = a9
	b0 = ba
	goto d
az:
	m.G0 = o + 16
	m.StepsLeft = b
	return bc
aB:
	d4 = 0
	ht = m.G1
	if ht == 2 {
		goto bC
	}
	b2 = b1
	d6 = d4
bD:
	hA = m.G1
	if hA == 2 {
		goto bE
	}
	d7 = d4
bF:
	hH = m.G1
	if hH == 0 {
		goto bG
	}
	b3 = b2
	b4 = d6
bH:
	hK = m.G1
	d8 = 0
	if base.B2i32(hK == d8)|base.B2i32(d7 == d8) != 0 {
		goto bI
	}
bJ:
	hM = m.G1
	if hM == 0 {
		goto bK
	}
bL:
	hW = m.G1
	if hW == 1 {
		w = b1
		x = dS
		y = dT
		z = dU
		A = dV
		B = dW
		C = dX
		D = dY
		E = dZ
		F = d0
		G = d1
		H = d2
		I = d3
		J = 8
		goto a
	}
	goto aC
bC:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 8
	hx = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(d5)))
	hz = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	b2 = hy
	d6 = hz
	goto bD
bM:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = b3
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = b4
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 8
	goto bL
bE:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	d7 = hG
	goto bF
bG:
	hI = m.G0
	bd = hI - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = b2
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 8
	hJ = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = hJ
	b4 = bd
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3887(m, b3, 16956367, b4)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bM
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, ao, h, w, x, aL, cf, bx, cg, by, ch, ci, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, ap, aq, ar, as, at, dX, dY, dZ, d0, d1 int32
	var d2, d3, p, d4, d5, cj, ck, bJ, j, q, d6, d7, aM, f, d8, cl int32
	var X, Y, Z, aa, ab, cm, cn, r, aN, co, aO, bK, au, d9, ea, eb int32
	var aP, aQ, g, ec, cp, ed, ee, av, ef, cq, eg, aR, aS, eh, ei, cr int32
	var ej, ek, cs, el, ct, cu, aw, em, cv, en, cw, aT, bL, bM, n, eo int32
	var cx, y, cy, aU, ax, aV, ep, cz, eq, cA, er, es, et, aW, ac, ad int32
	var eu, ev, ew, aX, ex, ey, cB, aY, cC, ay, az, aA, ez, bN, aZ, a0 int32
	var a1, a2, eA, a3, cD, cE, cF, k, bO, bP, bQ, l, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, eB, cG, cH, cI, ae, cJ, cK, af, ag, ah int32
	var cL, b1, aB, aC, a4, cM, aD, a5, aE, s, aF, aG, a6, aH, aI, eC int32
	var a7, i, eD, eE, eF, a8, a9, eG, eH, eI, cN, cO, cP, o, eJ, cQ int32
	var eK, ba, bb, eL, eM, cR, eN, eO, eP, cS, cT, aJ, eQ, cU, b2, b3 int32
	var b4, z, eR, cV, ai, aj, cW, cX, t, bc, b5, cY, b6, bd, be, eS int32
	var eT, cZ, c0, b7, bf, u, eU, bg, b8, v, eV, c1, c2, c3, ak, c4 int32
	var aK, c5, c6, eW, eX, c7, eY, bh, bi, bj, al, eZ, e0, e1, c8, e2 int32
	var e3, e4, e5, bk, am, an, e6, e7, e8, c9, e9, fa, da, bl, db, dc int32
	var b9, ca, fb, fc, dd, de, df, dg, bm, cb, cc, fd, fe, ff, cd, bn int32
	var bo, fg, fh, fi, fj, fk, bp, bq, br, bs, bt, bu, fl, bv, fm, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, fn, ce, fo, bw, fp, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, fq, fr, fs, ft, fu, fv, d, fw, fx, fy int32
	_ = fh
	e = 0
	ds = m.G1
	if ds == 2 {
		goto g
	}
	ao = l0
	h = l1
	w = l2
	x = l3
	aL = l4
	cf = e
	bx = e
	cg = e
	by = e
	ch = e
	ci = e
	bz = e
	bA = e
	bB = e
	bC = e
	bD = e
	bE = e
	bF = e
	bG = e
	bH = e
	bI = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	p = e
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	bJ = cf
	j = ch
	q = ci
l:
	d6 = m.G1
	if d6 == 0 {
		goto m
	}
	aM = bJ
	f = cg
n:
	d8 = m.G1
	if d8 == 0 {
		goto o
	}
	cl = by
	X = bB
	Y = bD
	Z = bF
	aa = bG
	ab = bI
p:
	cm = aM
	cn = bx
	r = cl
	aN = bz
	co = bA
	aO = bC
	bK = bE
	au = bH
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto r
	}
	aP = cm
	aQ = cn
	g = co
s:
	ec = m.G1
	cp = 0
	if base.B2i32(ec == cp)|base.B2i32(p == cp) != 0 {
		goto t
	}
	av = bK
u:
	ef = m.G1
	if ef == 0 {
		goto v
	}
	aR = aP
	aS = aQ
w:
	eh = m.G1
	if eh|aS == 0 {
		goto x
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	ct = aR
z:
	cu = aS
	aw = ct
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	aT = aw
	bL = cu
	bM = aN
	n = aO
C:
	eo = m.G1
	if eo == 0 {
		goto D
	}
	cx = aT
E:
	y = cx
	cy = bL
	aU = bM
	ax = av
	aV = au
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto G
	}
	aW = cy
	ac = aU
	ad = aV
H:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
	aX = aW
J:
	ex = m.G1
	if ex == 0 {
		goto K
	}
	ay = aX
	az = ac
	aA = ad
b:
	ez = m.G1
	if ez == 0 {
		goto L
	}
	bN = y
	aZ = ay
	a0 = az
	a1 = ax
	a2 = aA
d:
	eA = m.G1
	if eA == 0 {
		goto M
	}
	cE = bN
	cF = r
N:
	k = h
	bO = cE
	bP = aZ
	bQ = cF
	l = q
	bR = a0
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = a1
	bX = Z
	bY = aa
	bZ = a2
	b0 = ab
e:
	eB = m.G1
	if eB == 0 {
		goto O
	}
	cI = bO
	ae = bP
	cJ = bV
	cK = bX
	af = ap
	ag = aq
	ah = ar
P:
	cL = w
	b1 = cI
	aB = bQ
	aC = bR
	a4 = bS
	cM = bT
	aD = bU
	a5 = cJ
	aE = bW
	s = cK
	aF = bY
	aG = bZ
	a6 = b0
	aH = as
	aI = at
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto R
	}
	a7 = cL
	i = cM
S:
	eD = m.G1
	if eD == 0 {
		goto T
	}
	a8 = a7
	a9 = b1
U:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 3) != 0 {
		goto V
	}
	cN = a5
W:
	cO = a8
	cP = a9
	o = cN
X:
	eJ = m.G1
	if eJ == 0 {
		goto Y
	}
	ba = cO
	bb = cP
Z:
	eL = m.G1
	if eL|ba == 0 {
		goto aa
	}
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(p == 4) != 0 {
		goto ab
	}
	cS = bb
ac:
	cT = ba
	aJ = cS
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b3 = cT
	b4 = a4
	z = a6
af:
	eR = m.G1
	if eR == 0 {
		goto ag
	}
	cV = aB
	ai = b4
	aj = aH
ah:
	cW = b3
	cX = aJ
	t = cV
	bc = aC
	b5 = aD
	cY = aE
	b6 = aF
	bd = aG
	be = aI
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	b7 = cW
	bf = cX
	u = cY
ak:
	eU = m.G1
	if eU == 0 {
		goto al
	}
	bg = b7
	b8 = b5
	v = b6
am:
	eV = m.G1
	if eV == 0 {
		goto an
	}
	c1 = bf
	c2 = b8
ao:
	c3 = bg
	ak = c1
	c4 = bc
	aK = c2
	c5 = bd
	c6 = be
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto aq
	}
	bh = c3
	bi = c4
	bj = c5
	al = c6
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(p == 5) != 0 {
		goto as
	}
	c8 = bi
at:
	e2 = m.G1
	if e2 == 0 {
		goto au
	}
	bk = bh
	am = c8
	an = bj
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(p == 6) != 0 {
		goto aw
	}
	c9 = bk
ax:
	e9 = m.G1
	if e9 == 0 {
		goto ay
	}
	dc = c9
	b9 = ak
	ca = aK
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	dd = dc
aB:
	de = dd
	df = b9
	dg = am
	bm = ca
	cb = an
	cc = al
aC:
	fd = m.G1
	if fd == 0 {
		goto aD
	}
	cd = de
	bn = df
	bo = dg
aE:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 7) != 0 {
		goto aF
	}
aG:
	fj = m.G1
	if fj == 0 {
		goto aH
	}
aI:
	bp = bn
	bq = bo
	br = bm
	bs = v
	bt = cb
	bu = cc
f:
	fl = m.G1
	if fl == 0 {
		goto aJ
	}
	dh = t
aK:
	di = bp
	dj = dh
	dk = bq
	dl = ai
	dm = br
	dn = u
	do = bs
	dp = bt
	dq = aj
	dr = bu
aL:
	fn = m.G1
	if fn == 0 {
		goto aM
	}
aN:
	bw = l
c:
	fp = m.G1
	if fp == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 104
	dw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = dx
	h = dW
	w = dy
	x = dz
	aL = dA
	cf = dB
	bx = dD
	cg = dC
	by = dE
	ch = dF
	ci = dG
	bz = dH
	bA = dI
	bB = dJ
	bC = dK
	bD = dL
	bE = dM
	bF = dN
	bG = dO
	bH = dP
	bI = dQ
	ap = dR
	aq = dS
	ar = dT
	as = dU
	at = dV
	goto h
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = W
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = V
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 104
	m.StepsLeft = b
	return 0
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	p = d3
	goto j
k:
	d5 = m.G0
	cj = d5 - 304
	m.G0 = cj
	ck = h - ao
	bJ = base.B2i32(uint32(ck) <= 255)
	j = cj
	q = ck
	goto l
m:
	if bJ != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(w+60)))
		aM = base.B2i32(aL == 0)
		f = d7
		goto n
	}
	bw = -6
	goto c
o:
	if aM != 0 {
		k = h
		bO = aM
		bP = bx
		bQ = by
		l = q
		bR = bz
		bS = bA
		bT = bB
		bU = bC
		bV = bD
		bW = bE
		bX = bF
		bY = bG
		bZ = bH
		b0 = bI
		goto e
	}
	if q != 0 {
		cl = 0
		X = w + 72
		Y = f + 12
		Z = f + 40
		aa = f + 28
		ab = f + 8
		goto p
	}
	base.MemoryFill(m, x, int32(1), int32(256))
	bw = 0
	goto c
r:
	ea = *(*int32)(unsafe.Add(a, uint32(X)))
	eb = *(*int32)(unsafe.Add(a, uint32(Z)))
	aP = eb
	aQ = ea
	g = ao + r
	goto s
t:
	m.StepsLeft = b - 1
	ed = m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aQ, g, h, j, f)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		A = h
		B = w
		C = aP
		D = aQ
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = bK
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 0
		goto a
	}
	av = ed
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = cq
	aS = base.B2i32(cq != eg)
	goto w
x:
	ei = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto aP
	}
	cr = 0
aQ:
	cu = ei
	aw = cr
	goto A
aP:
	cr = aR
	goto aQ
y:
	m.StepsLeft = b - 1
	ek = Fn6993(m, g, h, f)
	a = m.M
	b = m.StepsLeft
	cs = 1
	el = m.G1
	if el == cs {
		A = h
		B = w
		C = aR
		D = aS
		E = r
		F = q
		G = aN
		H = g
		I = X
		J = aO
		K = Y
		L = av
		N = Z
		O = aa
		P = au
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = cs
		goto a
	}
	ct = ek
	goto z
B:
	cv = h - g
	en = base.B2i32(uint32(h) < uint32(aw+g))
	if uint32(h) < uint32(aw+g) {
		goto aR
	}
	cw = aw
aS:
	aT = base.B2i32(av <= 0)
	bL = en
	bM = cv
	n = cw
	goto C
aR:
	cw = cv
	goto aS
D:
	if aT != 0 {
		bN = aT
		aZ = bL
		a0 = bM
		a1 = av
		a2 = au
		goto d
	}
	cx = j
	goto E
G:
	cz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	eq = base.B2i32(cz != 1)
	if cz != 1 {
		ay = eq
		az = aU
		aA = aV
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	er = base.B2i32(n != cA)
	if n != cA {
		ay = er
		az = aU
		aA = aV
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(y+8)))
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = et
	ac = j + 272
	ad = es
	goto H
I:
	m.StepsLeft = b - 1
	ev = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, ad, ac, f)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		A = h
		B = w
		C = y
		D = aW
		E = r
		F = q
		G = ac
		H = g
		I = X
		J = n
		K = Y
		L = ax
		N = Z
		O = aa
		P = ad
		Q = ab
		R = ap
		S = aq
		T = ar
		U = as
		V = at
		W = 2
		goto a
	}
	aX = ev
	goto J
K:
	ey = base.B2i32(aX != n)
	if aX != n {
		ay = ey
		az = ac
		aA = ad
		goto b
	}
	cB = y + 20
	aY = ax - 1
	cC = base.B2i32(aY == 0)
	if aY == 0 {
		bN = cB
		aZ = cC
		a0 = ac
		a1 = aY
		a2 = ad
		goto d
	}
	y = cB
	cy = cC
	aU = ac
	ax = aY
	aV = ad
	goto F
L:
	k = g
	bO = y
	bP = ay
	bQ = r
	l = r
	bR = az
	bS = g
	bT = X
	bU = n
	bV = Y
	bW = ax
	bX = Z
	bY = aa
	bZ = aA
	b0 = ab
	goto e
M:
	a3 = r + n
	cD = base.B2i32(uint32(a3) < uint32(q))
	if uint32(a3) < uint32(q) {
		cm = cD
		cn = aZ
		r = a3
		aN = a0
		co = g
		aO = n
		bK = a1
		au = a2
		goto q
	}
	cE = cD
	cF = a3
	goto N
O:
	cG = l + 1
	base.MemoryFill(m, x, cG, int32(256))
	if l != 0 {
		cH = 0
		cI = cG
		ae = j + 28
		cJ = cH
		cK = cH
		af = f + 12
		ag = f + 8
		ah = w + 72
		goto P
	}
	bw = 0
	goto c
R:
	a7 = base.B2i32(aL == 0)
	i = ao + s
	goto S
T:
	if a7 != 0 {
		cO = a7
		cP = b1
		o = a5
		goto X
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	eF = *(*int32)(unsafe.Add(a, uint32(f+40)))
	a8 = eF
	a9 = eE
	goto U
V:
	m.StepsLeft = b - 1
	eH = m.T0[a8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a9, i, k, j, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		A = k
		B = a8
		C = a9
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = a5
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 3
		goto a
	}
	cN = eH
	goto W
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = base.B2i32(cQ != eK)
	bb = cQ
	goto Z
aa:
	eM = base.B2i32(uint32(i) < uint32(k))
	if uint32(i) < uint32(k) {
		goto aT
	}
	cR = 0
aU:
	cT = eM
	aJ = cR
	goto ad
aT:
	cR = bb
	goto aU
ab:
	m.StepsLeft = b - 1
	eO = Fn6993(m, i, k, f)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		A = k
		B = ba
		C = bb
		D = ae
		E = aB
		F = l
		G = aC
		H = a4
		I = i
		J = aD
		K = o
		L = aE
		N = s
		O = aF
		P = aG
		Q = a6
		R = af
		S = ag
		T = ah
		U = aH
		V = aI
		W = 4
		goto a
	}
	cS = eO
	goto ac
ae:
	cU = k - i
	if uint32(k) < uint32(aJ+i) {
		goto aV
	}
	b2 = aJ
aW:
	b3 = base.B2i32(b2 <= 0)
	b4 = cU
	z = b2
	goto af
aV:
	b2 = cU
	goto aW
ag:
	if b3 != 0 {
		di = aJ
		dj = aB
		dk = aC
		dl = b4
		dm = aD
		dn = aE
		do = aF
		dp = aG
		dq = aH
		dr = aI
		goto aL
	}
	cV = 0
	ai = o & -2
	aj = o & 1
	goto ah
aj:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(t+i))))
	cZ = x + eT
	c0 = l - (t + s)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c0)
	b7 = base.B2i32(o <= 0)
	bf = cZ
	u = c0
	goto ak
al:
	if b7 != 0 {
		bp = bf
		bq = bc
		br = b5
		bs = b6
		bt = bd
		bu = be
		goto f
	}
	bg = base.B2i32(o == 1)
	b8 = 0
	v = t + (j + 272)
	goto am
an:
	if bg != 0 {
		de = bg
		df = bf
		dg = bc
		bm = b8
		cb = bd
		cc = be
		goto aC
	}
	c1 = ae
	c2 = 0
	goto ao
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(ak-20)))
	c7 = f + 28
	eY = *(*int32)(unsafe.Add(a, uint32(c7)))
	bh = c7
	bi = eY
	bj = j + 272
	al = eX
	goto ar
as:
	m.StepsLeft = b - 1
	e0 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, al, bj, f)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		A = k
		B = bh
		C = ak
		D = ae
		E = t
		F = l
		G = bi
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = bj
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 5
		goto a
	}
	c8 = e0
	goto at
au:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(e3+x))) = uint8(u)
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = e5
	am = j + 272
	an = e4
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, an, am, f)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		A = k
		B = bk
		C = ak
		D = ae
		E = t
		F = l
		G = am
		H = ai
		I = i
		J = aK
		K = o
		L = u
		N = s
		O = v
		P = an
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = al
		W = 6
		goto a
	}
	c9 = e7
	goto ax
ay:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fa))) = uint8(u)
	da = ak + 40
	bl = aK + 2
	db = base.B2i32(bl != ai)
	if bl != ai {
		c3 = db
		ak = da
		c4 = am
		aK = bl
		c5 = an
		c6 = al
		goto ap
	}
	dc = db
	b9 = da
	ca = bl
	goto az
aA:
	fc = base.B2i32(aj == 0)
	if aj == 0 {
		bp = b9
		bq = am
		br = ca
		bs = v
		bt = an
		bu = al
		goto f
	}
	dd = fc
	goto aB
aD:
	fe = *(*int32)(unsafe.Add(a, uint32(j+bm*20+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cd = ff
	bn = j + 272
	bo = fe
	goto aE
aF:
	m.StepsLeft = b - 1
	fh = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, bo, bn, f)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		A = k
		B = cd
		C = bn
		D = ae
		E = t
		F = l
		G = bo
		H = ai
		I = i
		J = bm
		K = o
		L = u
		N = s
		O = v
		P = cb
		Q = z
		R = af
		S = ag
		T = ah
		U = aj
		V = cc
		W = 7
		goto a
	}
	goto aG
aH:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(x+fk))) = uint8(u)
	goto aI
aJ:
	bv = t + 1
	fm = base.B2i32(bv < z)
	if bv < z {
		cW = fm
		cX = bp
		t = bv
		bc = bq
		b5 = br
		cY = u
		b6 = bs
		bd = bt
		be = bu
		goto ai
	}
	dh = bv
	goto aK
aM:
	ce = s + z
	fo = base.B2i32(uint32(ce) < uint32(l))
	if uint32(ce) < uint32(l) {
		cL = fo
		b1 = di
		aB = dj
		aC = dk
		a4 = dl
		cM = i
		aD = dm
		a5 = o
		aE = dn
		s = ce
		aF = do
		aG = dp
		a6 = z
		aH = dq
		aI = dr
		goto Q
	}
	goto aN
aO:
	m.G0 = j + 304
	m.StepsLeft = b
	return bw
}
func Fn7105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, by, bz, bA, bB, bC, y, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, V, l, e, f, aC, W, aD, X, aE, Y, Z, aa int32
	var ab, bQ, bR, bS, bT, bU, bV, bW, g, bX, ac, F, ad, aF, P, ae int32
	var A, G, bY, aG, aH, bZ, b0, b1, b2, b3, af, b4, b5, b6, ag, H int32
	var aI, b7, b8, b9, ca, cb, cc, cd, aJ, ce, cf, ah, ai, cg, aK, ch int32
	var ci, aL, cj, ck, cl, cm, cn, co, cp, aj, cq, cr, cs, aM, ct, aN int32
	var cu, aO, aP, cv, aQ, aR, aS, c, I, D, aT, aU, aV, aW, aX, cw int32
	var aY, aZ, a0, a1, a2, Q, J, K, L, d, cx, a3, cy, cz, R, a4 int32
	var a5, a6, cA, ak, cB, a7, E, a8, a9, ba, bb, bc, cC, bd, be, bf int32
	var bg, bh, N, h, i, j, k, cD, cE, cF, al, bi, cG, am, n, S int32
	var cH, bj, cI, cJ, cK, cL, cM, an, cN, cO, cP, ao, O, bk, cQ, cR int32
	var cS, cT, cU, cV, cW, bl, cX, cY, ap, aq, cZ, bm, c0, c1, bn, c2 int32
	var c3, c4, c5, c6, c7, c8, ar, c9, da, db, bo, dc, C, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, x, dq, bp, dr, ds, dt int32
	var du, dv, as, dw, dx, dy, at, T, bq, dz, dA, dB, dC, dD, dE, dF int32
	var br, dG, dH, au, av, dI, bs, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var aw, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bt, d3, d4, d5 int32
	var d6, d7, d8, d9, bu, ea, eb, ec, ed, ee, ax, ef, eg, eh, ay, U int32
	var bv, ei, ej, ek, el, em, en, eo, bw, ep, eq, az, aA, er, bx, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, aB, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, o, p, q, r, s, t, u, v, w, eO int32
	var eP, eQ, eR, eS, eT, z, eU, eV, eW int32
	_, _ = dJ, es
	B = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	V = l0
	l = l1
	e = l2
	f = l3
	aC = B
	W = B
	aD = B
	X = B
	aE = B
	Y = B
	Z = B
	aa = B
	ab = B
h:
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	g = B
j:
	bX = m.G1
	if bX == 0 {
		goto k
	}
	P = V
	ae = aC
	A = aD
	G = aE
l:
	bY = m.G1
	aG = 0
	if base.B2i32(bY == aG)|base.B2i32(g == aG) != 0 {
		goto m
	}
	aN = P
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	aR = aN
	aS = ae
	c = W
	I = Y
p:
	D = aR
	aT = aS
	aU = X
	aV = Z
	aW = aa
	aX = ab
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto r
	}
	Q = aT
	J = aU
	K = aV
	L = aW
	d = aX
s:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	a5 = D
	a6 = Q
w:
	cA = m.G1
	if cA != 0 {
		goto x
	}
	ak = base.B2i32(l == 0)
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	a7 = ak
A:
	E = a7
	a8 = a6
	a9 = J
	ba = I
	bb = K
	bc = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto C
	}
	N = a8
	h = a9
	i = ba
	j = bb
	k = bc
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	bi = E
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	n = bi
	S = N
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	C = S
L:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 8) != 0 {
		goto U
	}
V:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 9) != 0 {
		goto W
	}
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	x = C
Z:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 10) != 0 {
		goto aa
	}
ab:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 11) != 0 {
		goto ac
	}
ad:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 12) != 0 {
		goto ae
	}
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 13) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 14) != 0 {
		goto ai
	}
aj:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 15) != 0 {
		goto ak
	}
al:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 16) != 0 {
		goto am
	}
an:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
ap:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 17) != 0 {
		goto aq
	}
ar:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 18) != 0 {
		goto as
	}
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 19) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 20) != 0 {
		goto aw
	}
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 21) != 0 {
		goto ay
	}
b:
	eN = m.G1
	if eN == 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 52
	bC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = bD
	l = bP
	e = bE
	f = bF
	aC = bG
	W = bH
	aD = bI
	X = bJ
	aE = bK
	Y = bL
	Z = bM
	aa = bN
	ab = bO
	goto h
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = w
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = v
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 52
	m.StepsLeft = b
	return
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto j
k:
	ac = m.G0
	F = ac + -64
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = V
	if e != 0 {
		goto aB
	}
	ad = 18071605
aC:
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = ad
	if e != 0 {
		goto aD
	}
	aF = 18071605
aE:
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = aF
	P = ac + -16
	ae = ac
	A = F
	G = ad
	goto l
aB:
	ad = 18071600
	goto aC
aD:
	aF = 18072105
	goto aE
m:
	aH = 0
	bZ = m.G1
	if bZ == 2 {
		goto aF
	}
	ag = 17003158
	H = P
	aI = aH
aG:
	b7 = m.G1
	if b7 == 2 {
		goto aH
	}
	aJ = aH
aI:
	ce = m.G1
	if ce == 0 {
		goto aJ
	}
	ai = aI
aK:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(aJ == aK) != 0 {
		goto aL
	}
	aL = H
aM:
	cj = m.G1
	if cj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ct = m.G1
	if ct == 1 {
		o = P
		p = ae
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = 0
		goto a
	}
	aN = aM
	goto n
aF:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = b4
	H = b5
	aI = b6
	goto aG
aO:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aM = 0
	goto c
aH:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aJ = cd
	goto aI
aJ:
	cf = m.G0
	ah = cf - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = H
	ai = ah
	goto aK
aL:
	m.StepsLeft = b - 1
	ch = Fn9564(m, 18698352, ag, H)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto aO
	}
	aL = ch
	goto aM
aN:
	m.G0 = ai + 16
	aM = aL
	goto c
o:
	if l != 0 {
		goto aP
	}
	aO = 168
aQ:
	aP = 16
	cv = base.B2i32(80 < f)
	if 80 < f {
		goto aR
	}
	aQ = aP
aS:
	aR = 0
	aS = cv
	c = aQ
	I = aO
	goto p
aP:
	aO = 160
	goto aQ
aR:
	aQ = int32(uint32(f-79)>>1) + aP
	goto aS
r:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[99]))))
	a0 = 1
	a1 = aY + aZ
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[100]))))
	Q = a1
	J = a1 + a2
	K = aY
	L = aZ - a0
	d = a2 - a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn7091(m, K, L, Q, d, J, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cy = m.G1
	if cy == a3 {
		o = D
		p = Q
		q = c
		r = J
		s = I
		t = K
		u = L
		v = d
		w = a3
		goto a
	}
	goto u
v:
	R = D + 8
	a4 = base.B2i32(I != R)
	if I != R {
		D = R
		aT = a4
		aU = J
		aV = K
		aW = L
		aX = d
		goto q
	}
	a5 = R
	a6 = a4
	goto w
x:
	ak = a5
	goto y
z:
	if ak != 0 {
		goto b
	}
	a7 = -104
	goto A
C:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))))
	bf = 1
	bg = bd + be
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))))
	N = bg
	h = bg + bh
	i = be - bf
	j = bd
	k = bh - bf
	goto D
E:
	m.StepsLeft = b - 1
	Fn7091(m, j, i, N, k, h, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		o = E
		p = N
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 2
		goto a
	}
	goto F
G:
	al = E + 8
	if al != 0 {
		E = al
		a8 = N
		a9 = h
		ba = i
		bb = j
		bc = k
		goto B
	}
	bi = al
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = G
	if e != 0 {
		goto aT
	}
	am = 18071605
aU:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = am
	n = am
	S = A + 32
	goto J
aT:
	am = 18072104
	goto aU
K:
	bj = 0
	cI = m.G1
	if cI == 2 {
		goto aV
	}
	ao = 16996260
	O = S
	bk = bj
aW:
	cQ = m.G1
	if cQ == 2 {
		goto aX
	}
	bl = bj
aY:
	cX = m.G1
	if cX == 0 {
		goto aZ
	}
	aq = bk
a0:
	cZ = m.G1
	bm = 0
	if base.B2i32(cZ == bm)|base.B2i32(bl == bm) != 0 {
		goto a1
	}
	bn = O
a2:
	c2 = m.G1
	if c2 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		o = n
		p = S
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 3
		goto a
	}
	C = bo
	goto L
aV:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cN
	O = cO
	bk = cP
	goto aW
a4:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bo = 0
	goto d
aX:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bl = cW
	goto aY
aZ:
	cY = m.G0
	ap = cY - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = O
	aq = ap
	goto a0
a1:
	m.StepsLeft = b - 1
	c0 = Fn9564(m, 18698352, ao, O)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a4
	}
	bn = c0
	goto a2
a3:
	m.G0 = aq + 16
	bo = bn
	goto d
M:
	m.StepsLeft = b - 1
	Fn7091(m, 16951000, 5, 16951006, 0, 16951007, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 4
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn7091(m, 16951275, 7, 16951283, 0, 16951284, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn7091(m, 16955046, 9, 16955056, 0, 16955057, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 6
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn7091(m, 16954480, 9, 16954490, 0, 16954491, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 7
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn7091(m, 16954562, 15, 16954578, 0, 16954579, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 8
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn7091(m, 16954407, 8, 16954416, 0, 16954417, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 9
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	x = A + 16
	goto Z
aa:
	bp = 0
	dr = m.G1
	if dr == 2 {
		goto a5
	}
	at = 16996276
	T = x
	bq = bp
a6:
	dz = m.G1
	if dz == 2 {
		goto a7
	}
	br = bp
a8:
	dG = m.G1
	if dG == 0 {
		goto a9
	}
	av = bq
ba:
	dI = m.G1
	bs = 0
	if base.B2i32(dI == bs)|base.B2i32(br == bs) != 0 {
		goto bb
	}
bc:
	dL = m.G1
	if dL == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = m.G1
	if dV == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 10
		goto a
	}
	goto ab
a5:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	dx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = dw
	T = dx
	bq = dy
	goto a6
be:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto e
a7:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	br = dF
	goto a8
a9:
	dH = m.G0
	au = dH - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = T
	av = au
	goto ba
bb:
	m.StepsLeft = b - 1
	dJ = Fn9564(m, 18698352, at, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto be
	}
	goto bc
bd:
	m.G0 = av + 16
	goto e
ac:
	m.StepsLeft = b - 1
	Fn7091(m, 16954857, 4, 16954862, 0, 16954863, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 11
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7091(m, 16954684, 15, 16954700, 0, 16954701, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 12
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn7091(m, 16954809, 12, 16954822, 0, 16954823, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 13
		goto a
	}
	goto ah
ai:
	bt = 14
	m.StepsLeft = b - 1
	Fn7091(m, 16954632, bt, 16954647, 0, 16954648, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = bt
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn7091(m, 16954913, 7, 16954921, 0, 16954922, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 15
		goto a
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn7091(m, 16954738, 21, 16954760, 0, 16954761, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 16
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	goto ap
aq:
	bu = 0
	ea = m.G1
	if ea == 2 {
		goto bf
	}
	ay = 16996291
	U = A
	bv = bu
bg:
	ei = m.G1
	if ei == 2 {
		goto bh
	}
	bw = bu
bi:
	ep = m.G1
	if ep == 0 {
		goto bj
	}
	aA = bv
bk:
	er = m.G1
	bx = 0
	if base.B2i32(er == bx)|base.B2i32(bw == bx) != 0 {
		goto bl
	}
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eE = m.G1
	if eE == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 17
		goto a
	}
	goto ar
bf:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ef
	U = eg
	bv = eh
	goto bg
bo:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto f
bh:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bw = eo
	goto bi
bj:
	eq = m.G0
	az = eq - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = U
	aA = az
	goto bk
bl:
	m.StepsLeft = b - 1
	es = Fn9564(m, 18698352, ay, U)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bo
	}
	goto bm
bn:
	m.G0 = aA + 16
	goto f
as:
	m.StepsLeft = b - 1
	Fn7091(m, 16950845, 10, 16950856, 0, 16950857, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 18
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn7091(m, 16950808, 12, 16950821, 0, 16950822, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 19
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn7091(m, 16950775, 11, 16950787, 0, 16950788, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 20
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn7091(m, 16779701, 19, 16779721, 0, 16779722, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 21
		goto a
	}
	goto b
az:
	m.G0 = A - -64
	goto aA
}
func Fn7466(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, c1, c2, c3, c4, c5, j, c6, c7, c8, c9, da, db, dc, dd, de int32
	var b, bn, bo, aK, W, K, o, L, bp, df, dg, dh, di, dj, dk, dl int32
	var k, dm, dn, bq, br, X, f, Y, do, z, bs, dp, dq, bt, dr, ds int32
	var Z, dt, C, D, bu, aa, ab, ac, du, dv, bv, dw, dx, aL, aM, bw int32
	var aN, bx, aO, aP, dy, by, aQ, dz, dA, aR, dB, N, ad, dC, bz, ae int32
	var dD, af, dE, dF, dG, dH, dI, E, dJ, dK, dL, dM, dN, dO, aS, ag int32
	var ah, ai, bA, bB, dP, dQ, dR, dS, dT, dU, dV, aT, dW, dX, aU, bC int32
	var dY, dZ, d0, aj, ak, aV, d1, bD, bE, d2, d3, p, d4, d5, bF, al int32
	var am, aW, d6, bG, bH, bI, d7, bJ, bK, bL, bM, d8, bN, d9, ea, bO int32
	var bP, bQ, bR, eb, ec, ed, ee, ef, eg, F, eh, ei, ej, bS, bT, ek int32
	var c, el, aX, bU, bV, aY, aZ, G, em, bW, an, ao, en, bX, eo, ep int32
	var eq, er, bY, a0, es, bZ, b0, b1, b2, et, eu, b3, ap, aq, ar, g int32
	var ev, b4, b5, as, at, ew, b6, ex, ey, ez, b7, au, eA, b8, b9, eB int32
	var eC, a1, eD, eE, ca, cb, h, cc, e, eF, cd, eG, a2, ce, cf, eH int32
	var eI, eJ, cg, ch, eK, eL, a3, a4, a5, O, A, H, eM, av, eN, aw int32
	var eO, eP, eQ, eR, eS, ax, eT, eU, eV, eW, B, ci, cj, ck, eX, eY int32
	var eZ, e0, e1, e2, e3, ay, e4, e5, cl, e6, a6, l, e7, cm, az, e8 int32
	var cn, a7, e9, co, fa, fb, aA, fc, fd, cp, fe, a8, ff, cq, cr, fg int32
	var fh, fi, a9, ba, bb, fj, fk, fl, fm, fn, fo, aB, fp, fq, fr, cs int32
	var fs, P, ft, ct, fu, fv, Q, R, fw, fx, cu, cv, I, fy, cw, fz int32
	var fA, fB, cx, cy, bc, J, fC, fD, cz, bd, fE, cA, fF, fG, fH, fI int32
	var fJ, be, fK, fL, aC, cB, cC, cD, aD, cE, cF, fM, cG, cH, cI, cJ int32
	var aE, aF, bf, fN, bg, cK, cL, bh, bi, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, aG, fW, fX, fY, fZ, f0, f1, f2, f3, cM, f4, f5, f6, f7, f8 int32
	var f9, ga, cN, gb, gc, gd, ge, gf, cO, gg, cP, S, T, U, V, gh int32
	var cQ, bj, aH, bk, gi, gj, cR, cS, aI, cT, cU, gk, gl, gm, cV, aJ int32
	var gn, cW, cX, gp, gq, bl, gr, cY, cZ, gs, bm, gt, q, r, s, t int32
	var u, v, w, x, y, gu, gv, gw, gx, gy, gz, n, gA, gB, gC int32
	var c0 int64
	i = 0
	c1 = m.G1
	if c1 == 2 {
		goto s
	}
	b = l0
	bn = i
	bo = i
	aK = i
	W = i
	K = i
	o = i
	L = i
	bp = i
t:
	df = m.G1
	if df == 2 {
		goto u
	}
	k = i
v:
	dm = m.G1
	if dm == 0 {
		goto w
	}
	X = bn
	f = bo
	Y = bp
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	aa = X
	ab = f
	ac = aK
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	aO = aa
	aP = ab
B:
	dy = m.G1
	by = 0
	if base.B2i32(dy == by)|base.B2i32(k == by) != 0 {
		goto C
	}
	aR = aP
D:
	dB = m.G1
	if dB == 0 {
		bm = aR
		goto i
	}
	N = aO
	ad = aR
e:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	ae = ad
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 1) != 0 {
		goto G
	}
	c = ae
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	aY = N
	aZ = ac
	G = W
J:
	em = m.G1
	if em == 0 {
		goto K
	}
	an = aY
	ao = aZ
L:
	en = m.G1
	if ao != 0 {
		goto M
	}
	bX = 1
N:
	if bX != 0 {
		goto O
	}
	a0 = an
P:
	es = m.G1
	if es == 0 {
		goto Q
	}
	b0 = a0
R:
	b1 = b0
	b2 = ao
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	ap = b1
	aq = b2
	ar = K
	g = L
U:
	ev = m.G1
	if ev == 0 {
		goto V
	}
	as = ap
	at = aq
W:
	ew = m.G1
	if at != 0 {
		goto X
	}
	b6 = 1
Y:
	if b6 != 0 {
		goto Z
	}
	au = as
aa:
	eA = m.G1
	if eA == 0 {
		goto ab
	}
	ca = au
	cb = ar
ac:
	h = ca
	cc = at
	e = cb
ad:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
	O = h
	A = cc
	H = o
af:
	eM = m.G1
	if eM == 0 {
		goto ag
	}
	av = G
ah:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 4) != 0 {
		goto ai
	}
	P = O
aj:
	ft = m.G1
	if ft == 0 {
		goto ak
	}
	cv = P
	I = av
al:
	fy = m.G1
	if fy == 0 {
		goto am
	}
	bc = cv
	J = H
an:
	fC = m.G1
	if fC == 0 {
		goto ao
	}
	bd = bc
ap:
	fE = m.G1
	if I != 0 {
		goto aq
	}
	cA = 1
ar:
	if cA != 0 {
		goto as
	}
at:
	fH = m.G1
	if fH != 0 {
		goto au
	}
	if J == 0 {
		goto av
	}
aw:
	fJ = m.G0
	be = fJ - 16
	m.G0 = be
	fK = *(*int32)(unsafe.Add(a, _consts[94]))
	if fK == 0 {
		goto ax
	}
ay:
	m.G0 = be + 16
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = 131072
	cC = aC | cB
	if int32(uint32(aC&cB)>>17) != 0 {
		goto az
	}
	cD = cC
aA:
	if I != 0 {
		goto aB
	}
	aD = cD
aC:
	cE = 262144
	cF = aD | cE
	fM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fM|aD&cE != 0 {
		goto aD
	}
	cG = cF
aE:
	cH = cF
	cI = cC
	cJ = cG
aF:
	aE = cH
	aF = cI
	bf = cJ
aG:
	fN = m.G1
	if fN == 0 {
		goto aH
	}
	bh = b
	bi = bf
aI:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(k == 6) != 0 {
		goto aJ
	}
	cP = bh
aK:
	S = cP
	T = bi
	U = aE
	V = aF
c:
	gh = m.G1
	if gh == 0 {
		goto aL
	}
	bj = S
	aH = T
	bk = U
aM:
	gi = m.G1
	gj = m.G1
	if gj != 0 {
		goto aN
	}
	if bk != 0 {
		cZ = bj
		goto aO
	}
	cR = 127
	cS = int32(uint32(aH)>>22) & cR
	aI = cS
	cT = base.B2i32(cS != cR)
aP:
	if cT != 0 {
		goto aQ
	}
	cU = 1
aR:
	if cU != 0 {
		goto aS
	}
	aJ = aI
aT:
	gn = m.G1
	if gn == 0 {
		goto aU
	}
	cY = aJ
aV:
	cZ = cY
aO:
	gs = m.G1
	if gs == 0 {
		goto aW
	}
aX:
	bm = c
i:
	gt = m.G1
	if gt == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 36
	c5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	da = *(*int32)(unsafe.Add(a, uint32(j)+20))
	db = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+32))
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = c6
	bn = c7
	bo = de
	aK = c8
	W = c9
	K = da
	o = db
	L = dc
	bp = dd
	goto t
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = y
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = Y
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 36
	m.StepsLeft = d
	return 0
u:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	k = dl
	goto v
w:
	dn = m.G0
	bq = dn - 16
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	X = base.B2i32(br&2048 == 0)
	f = br
	Y = bq
	goto x
y:
	if X != 0 {
		C = X
		D = aK
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[21]))
	bs = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dp = base.B2i32(z != bs)
	if z != bs {
		C = dp
		D = z
		goto b
	}
	if b == 0 {
		goto f
	}
	if b&3 != 0 {
		goto f
	}
	if f&31 != 26 {
		goto f
	}
	if f&127002 != 53274 {
		goto aZ
	}
f:
	dq = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = dq
		D = z
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dr = base.B2i32(bt&67633150 == 0)
	if bt&67633150 == 0 {
		goto j
	}
	C = dr
	D = z
b:
	bu = 12288
	aa = C
	ab = base.B2i32(f&bu != bu)
	ac = D
	goto z
j:
	Z = 12288
	dt = base.B2i32(f&Z == Z)
	if f&Z == Z {
		C = dt
		D = z
		goto b
	}
	bm = b
	goto i
aZ:
	ds = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = ds
		D = z
		goto b
	}
	goto j
A:
	if ab != 0 {
		N = aa
		ad = ab
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+1)))
	dw = base.B2i32(bv&32 == 0)
	if bv&32 == 0 {
		N = aa
		ad = dw
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = dx + 17
	aM = 24
	bw = base.B2i32(uint32(aM) < uint32(aL))
	if uint32(aM) < uint32(aL) {
		goto a0
	}
	aN = aM
a1:
	bx = base.B2i32(uint32(aN) < 513)
	if uint32(aN) < 513 {
		N = bw
		ad = bx
		goto e
	}
	aO = bw
	aP = bx
	goto B
a0:
	aN = aL
	goto a1
C:
	aQ = 0
	m.StepsLeft = d - 1
	dz = Fn7422(m, aQ, b, aQ)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		q = b
		r = aO
		s = aP
		t = ac
		u = W
		v = K
		w = o
		x = L
		y = aQ
		goto a
	}
	aR = dz
	goto D
E:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bz
	ae = bz
	goto F
G:
	af = 0
	dE = m.G1
	if dE == 2 {
		goto a2
	}
	aS = ae
	ag = af
	ah = 8197
	ai = 24
	bA = af
	bB = af
a3:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	aT = af
a5:
	dW = m.G1
	if dW == 0 {
		goto a6
	}
	aj = aS
	ak = bA
	aV = bB
a7:
	d1 = m.G1
	bD = 0
	if base.B2i32(d1 == bD)|base.B2i32(aT == bD) != 0 {
		goto a8
	}
	p = aj
a9:
	d4 = m.G1
	d5 = m.G1
	if d5 != 0 {
		goto ba
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if p&3 != 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al&31 != 26 {
		goto g
	}
	if al&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al & -131078
	bH = al
	bI = bF
bb:
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	bJ = bH
	bK = bI
	bL = base.B2i32(d7&64 == 0)
bc:
	if bL != 0 {
		goto bd
	}
	bM = 1
be:
	if bM != 0 {
		goto bf
	}
bg:
	ea = m.G1
	if ea == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bT = 1
	ek = m.G1
	if ek == bT {
		q = b
		r = N
		s = ae
		t = ac
		u = W
		v = K
		w = o
		x = L
		y = bT
		goto a
	}
	c = bS
	goto H
a2:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aS = dJ
	ag = dO
	ah = dK
	ai = dL
	bA = dM
	bB = dN
	goto a3
l:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bR
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aV
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 24
	bS = 0
	goto k
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aT = dV
	goto a5
a6:
	dX = m.G0
	aU = dX - 16
	m.G0 = aU
	bC = 12
	dY = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+bC)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+328)))
	aj = d0
	ak = aU
	aV = aU + bC
	goto a7
a8:
	bE = 1
	m.StepsLeft = d - 1
	d2 = Fn4354(m, aj, ag, ah, bE, ai, aV)
	a = m.M
	d = m.StepsLeft
	d3 = m.G1
	if d3 == bE {
		bO = aj
		bP = ah
		bQ = ai
		bR = 0
		goto l
	}
	p = d2
	goto a9
ba:
	bJ = ah
	bK = ai
	bL = ag
	goto bc
g:
	am = int32(uint32(bF-12) >> 2)
	aW = 127
	d6 = base.B2i32(uint32(am) < uint32(aW))
	if uint32(am) < uint32(aW) {
		goto bi
	}
	bG = aW
bj:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bG<<19 | 1610612736
	bH = d6
	bI = am
	goto bb
bi:
	bG = am
	goto bj
bd:
	bM = d4
	goto be
bf:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
bl:
	goto bg
bk:
	m.StepsLeft = d - 1
	Fn4355(m, p)
	a = m.M
	d = m.StepsLeft
	bN = 1
	d9 = m.G1
	if d9 == bN {
		bO = p
		bP = bJ
		bQ = bK
		bR = bN
		goto l
	}
	goto bl
bh:
	m.G0 = ak + 16
	bS = p
	goto k
I:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aX
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	bU = base.B2i32(c == aX)
	bV = base.B2i32(c&3 != aX)
	aY = bU
	aZ = bV
	G = bU | bV
	goto J
K:
	if G != 0 {
		b1 = aY
		b2 = aZ
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	an = bW
	ao = bW & 2048
	goto L
M:
	bX = en
	goto N
O:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(k == 2) != 0 {
		goto bm
	}
bn:
	eq = m.G1
	if eq != 0 {
		goto bo
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = er
bp:
	a0 = bY
	goto P
bm:
	m.StepsLeft = d - 1
	Fn8322(m, c)
	a = m.M
	d = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		q = b
		r = an
		s = c
		t = ao
		u = G
		v = K
		w = o
		x = L
		y = 2
		goto a
	}
	goto bn
bo:
	bY = an
	goto bp
Q:
	bZ = a0 | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	b0 = bZ
	goto R
T:
	eu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = b3
	aq = base.B2i32(uint32(b3&532676608) < 12582912)
	ar = 1
	g = eu
	goto U
V:
	if aq != 0 {
		h = ap
		cc = aq
		e = ar
		goto ad
	}
	b4 = 127
	b5 = int32(uint32(ap)>>22) & b4
	as = b5
	at = base.B2i32(b5 != b4)
	goto W
X:
	b6 = ew
	goto Y
Z:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(k == 3) != 0 {
		goto bq
	}
	b7 = as
br:
	au = b7
	goto aa
bq:
	m.StepsLeft = d - 1
	ey = Fn3462(m, b)
	a = m.M
	d = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		q = b
		r = as
		s = c
		t = at
		u = G
		v = ar
		w = o
		x = g
		y = 3
		goto a
	}
	b7 = ey
	goto br
ab:
	b8 = 0
	if au < b8 {
		a1 = b8
		goto m
	}
	b9 = au & 16777215
	eB = *(*int32)(unsafe.Add(a, _consts[96]))
	if eB <= b9 {
		a1 = 0
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b9<<4)+uint32(_consts[97])))
	a1 = eC
m:
	eD = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = eE
	cb = eD
	goto ac
ae:
	if h&8192 == 0 {
		goto bs
	}
	if h&1073745920 != 0 {
		goto bt
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a3 = h
	a4 = o
	a5 = eL
n:
	O = base.B2i32(a3&537014272 == 8192)
	A = a5
	H = a4
	goto af
bs:
	if b == 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	if h&31 != 26 {
		goto d
	}
	if h&118810 == 53274 {
		goto d
	}
	if h&131072 != 0 {
		goto bu
	}
	cd = 1610612736
bv:
	a2 = cd
bw:
	ce = 66584576
	cf = base.B2i32(a2&ce == ce)
	if cf == 0 {
		goto bx
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH+16))))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = eJ
	ch = eI
by:
	a3 = cg
	a4 = cf
	a5 = ch - e - 16
	goto n
d:
	eG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a2 = eG
	goto bw
bu:
	cd = 1879048193
	goto bv
bx:
	cg = h
	ch = int32(uint32(a2)>>17)&508 + 12
	goto by
bt:
	eK = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a3 = h
	a4 = o
	a5 = eK
	goto n
ag:
	if O != 0 {
		cv = O
		I = G
		goto al
	}
	av = c + 16
	goto ah
ai:
	aw = 0
	eO = m.G1
	if eO == 2 {
		goto bz
	}
	B = A
	ci = aw
	cj = aw
	ck = aw
bA:
	eX = m.G1
	if eX == 2 {
		goto bB
	}
	ay = aw
bC:
	e4 = m.G1
	if e4 == 0 {
		goto bD
	}
	a6 = ci
	l = cj
	c0 = 0
bE:
	e7 = m.G1
	if e7 == 0 {
		goto bF
	}
	a7 = ck
bG:
	e9 = m.G1
	co = 0
	if base.B2i32(e9 == co)|base.B2i32(ay == co) != 0 {
		goto bH
	}
bI:
	fb = m.G1
	if fb == 0 {
		goto bJ
	}
	aA = a7
bK:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ay == 1) != 0 {
		goto bL
	}
	a8 = B
bM:
	ff = m.G1
	if ff == 0 {
		goto bN
	}
	cq = a8
	cr = aA
bO:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(ay == 2) != 0 {
		goto bP
	}
bQ:
	fi = m.G1
	if fi == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fs = m.G1
	if fs == 1 {
		q = b
		r = O
		s = c
		t = A
		u = av
		v = e
		w = H
		x = g
		y = 4
		goto a
	}
	P = cs
	goto aj
bz:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(ax)))
	eU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	B = eT
	ci = eW
	cj = eU
	ck = eV
	goto bA
h:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bb
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a9
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a6
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cs = 0
	goto o
bB:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ay = e3
	goto bC
bD:
	e5 = m.G0
	cl = e5 - 32
	m.G0 = cl
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = e6
	l = cl
	c0 = base.I64_extend_i32_u(B)
	goto bE
bF:
	cm = base.I32_wrap_i64(c0)
	az = e + cm
	if uint32(cm) <= uint32(az) {
		aA = az
		goto bK
	}
	m.StepsLeft = d - 1
	e8 = Fn4344(m)
	a = m.M
	d = m.StepsLeft
	if e8 != 0 {
		cq = B
		cr = az
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	a7 = az
	goto bG
bH:
	m.StepsLeft = d - 1
	Fn4345(m, a6, 16889450, l)
	a = m.M
	d = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		a9 = B
		ba = a7
		bb = 0
		goto h
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = d - 1
	fd = Fn4485(m, aA)
	a = m.M
	d = m.StepsLeft
	cp = 1
	fe = m.G1
	if fe == cp {
		a9 = B
		ba = aA
		bb = cp
		goto h
	}
	a8 = fd
	goto bM
bN:
	m.G0 = l + 32
	cs = a8
	goto o
bP:
	m.StepsLeft = d - 1
	Fn4346(m)
	a = m.M
	d = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a9 = cq
		ba = cr
		bb = 2
		goto h
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(av))) = P
	ct = b + 16
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fu&32 != 0 {
		goto bS
	}
	Q = ct
bT:
	if g == 0 {
		goto p
	}
	if g == 0 {
		goto p
	}
	base.MemoryCopy(m, P, Q, g)
p:
	R = P + g
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(fw)
	fx = base.B2i32(e < 2)
	if e < 2 {
		S = R
		T = fx
		U = Q
		V = H
		goto c
	}
	cu = base.B2i32(e == 0)
	if e == 0 {
		S = R
		T = cu
		U = Q
		V = H
		goto c
	}
	base.MemoryFill(m, R, int32(0), e)
	S = R
	T = cu
	U = Q
	V = H
	goto c
bS:
	fv = *(*int32)(unsafe.Add(a, uint32(ct)))
	Q = fv
	goto bT
am:
	cw = 16
	fz = *(*int32)(unsafe.Add(a, uint32(b+cw)))
	*(*int32)(unsafe.Add(a, uint32(c+cw))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fA | fB&1073741824
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx & -1073741825
	cy = 0
	bc = cx
	J = base.B2i32(b == cy) | base.B2i32(b&3 != cy)
	goto an
ao:
	if J != 0 {
		goto bU
	}
	if !(0 <= bc) {
		fD = *(*int32)(unsafe.Add(a, uint32(c)))
		aE = I
		aF = J
		bf = fD
		goto aG
	}
bU:
	cz = b + 20
	*(*int32)(unsafe.Add(a, uint32(cz))) = c
	bd = cz
	goto ap
aq:
	cA = fE
	goto ar
as:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(k == 5) != 0 {
		goto bV
	}
bW:
	goto at
bV:
	m.StepsLeft = d - 1
	Fn4361(m, b, c)
	a = m.M
	d = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		q = b
		r = bd
		s = c
		t = A
		u = I
		v = e
		w = J
		x = g
		y = 5
		goto a
	}
	goto bW
au:
	cH = I
	cI = J
	cJ = bd
	goto aF
av:
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI | 4096
	goto aw
ax:
	fL = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fL
	goto ay
az:
	cD = aC
	goto aA
aB:
	aD = aC
	goto aC
aD:
	cG = aD
	goto aE
aH:
	bg = bf & -262145
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cL = base.B2i32(cK&1 == 0)
	if cK&1 == 0 {
		S = cL
		T = bg
		U = aE
		V = aF
		goto c
	}
	bh = cL
	bi = bg
	goto aI
aJ:
	fP = m.G1
	if fP == 2 {
		goto bX
	}
	aG = c
bY:
	fW = m.G1
	fX = m.G1
	if fX == 2 {
		goto bZ
	}
	cM = 0
b0:
	if base.B2i32(fW == 0)|base.B2i32(cM == 0) != 0 {
		goto b1
	}
b2:
	f5 = m.G1
	if f5 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gg = m.G1
	if gg == 1 {
		q = bh
		r = bi
		s = c
		t = A
		u = aE
		v = e
		w = aF
		x = g
		y = 6
		goto a
	}
	cP = cO
	goto aK
bX:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	aG = fV
	goto bY
b4:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + cN
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aG
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + cN
	cO = 0
	goto q
bZ:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cM = f3
	goto b0
b1:
	m.StepsLeft = d - 1
	Fn6521(m, aG)
	a = m.M
	d = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto b4
	}
	goto b2
b3:
	cO = aG
	goto q
aL:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = 1
	aH = cQ
	bk = base.B2i32(uint32(cQ&532676608) < 12582912)
	goto aM
aN:
	aI = bj
	cT = aH
	goto aP
aQ:
	cU = gi
	goto aR
aS:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(k == 7) != 0 {
		goto b5
	}
	cV = aI
b6:
	aJ = cV
	goto aT
b5:
	m.StepsLeft = d - 1
	gl = Fn3462(m, c)
	a = m.M
	d = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		q = aI
		r = aH
		s = c
		t = A
		u = bk
		v = e
		w = V
		x = g
		y = 7
		goto a
	}
	cV = gl
	goto b6
aU:
	cW = 0
	if aJ < cW {
		bl = cW
		goto r
	}
	cX = aJ & 16777215
	gp = *(*int32)(unsafe.Add(a, _consts[96]))
	if gp <= cX {
		bl = 0
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cX<<4)+uint32(_consts[97])))
	bl = gq
r:
	gr = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	cY = gr
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A + e - cZ
	goto aX
aY:
	m.G0 = Y + 16
	m.StepsLeft = d
	return bm
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dl, dm, dn, do, dp, s, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, o, K, L, b1, a9, b2, V, b3, D, t, r, dB, dC, dD int32
	var dE, dF, dG, dH, e, dI, b4, b5, dJ, ba, c, W, dK, b6, dL, b7 int32
	var dM, dN, bb, dO, d, dP, b8, ag, ah, dQ, b9, ca, ai, aj, dR, cb int32
	var dS, dT, cc, dU, cd, ak, dV, ce, cf, cg, dW, dX, bc, dY, dZ, d0 int32
	var ch, al, am, an, d1, d2, d3, bd, d4, d5, ci, cj, ao, be, X, d6 int32
	var ap, d7, aq, ck, d8, bf, cl, d9, bg, bh, cm, cn, bi, bj, ar, co int32
	var ea, cp, cq, bk, cr, cs, ct, eb, ec, as, bl, N, Y, ed, ee, ef int32
	var bm, eg, Z, aa, eh, ei, ej, p, ek, el, q, em, ab, en, eo, ep int32
	var eq, er, O, es, et, eu, ev, ew, ex, bn, P, at, cu, au, av, ey int32
	var ez, eA, eB, eC, eD, eE, ac, eF, eG, aw, ax, E, eH, cv, eI, eJ int32
	var cw, eK, eL, ay, eM, cx, eN, eO, bo, cy, eP, eQ, cz, cA, eR, az int32
	var aA, aB, eS, eT, eU, ad, eV, bp, eW, eX, aC, eY, eZ, e0, aD, e1 int32
	var cB, aE, aF, aG, aH, aI, e2, e3, e4, e5, e6, e7, Q, e8, e9, fa int32
	var cC, fb, R, fc, aJ, fd, cD, fe, cE, cF, F, G, S, bq, ff, fg int32
	var cG, fh, fi, fj, fk, fl, aK, fm, fn, fo, fp, br, bs, ae, cH, fq int32
	var fr, fs, ft, fu, fv, fw, cI, fx, fy, bt, bu, fz, cJ, fA, fB, cK int32
	var fC, fD, fE, fF, fG, fH, fI, aL, fJ, fK, fL, cL, fM, aM, fN, fO int32
	var fP, aN, fQ, cM, aO, cN, bv, bw, bx, fR, by, fS, fT, fU, fV, fW int32
	var bz, fX, fY, fZ, af, cO, cP, f0, f1, f2, f3, f4, f5, f6, cQ, f7 int32
	var cR, f8, aP, aQ, f9, cS, bA, ga, gb, H, gc, bB, cT, gd, cU, cV int32
	var ge, gf, gg, gh, gi, gj, bC, gk, gl, gm, cW, gn, cX, bD, I, x int32
	var y, gp, cY, aR, gq, cZ, gr, gs, gt, gu, gv, bE, gw, gx, gy, aS int32
	var bF, bG, gz, gA, gB, gC, gD, gE, gF, gG, c0, c1, gH, gI, c2, gJ int32
	var gK, gL, gM, gN, gO, gP, bH, gQ, gR, gS, c3, gT, aT, gU, gV, gW int32
	var aU, gX, c4, bI, aV, gY, bJ, gZ, g0, g1, g2, g3, aW, g4, g5, g6 int32
	var g7, aX, bK, bL, bM, g8, g9, ha, hb, hc, hd, he, hf, c5, c6, hg int32
	var hh, c7, hi, hj, hk, hl, hm, hn, ho, aY, hp, hq, hr, c8, hs, T int32
	var ht, aZ, hu, c9, hv, hw, hx, hy, hz, bN, hA, hB, hC, a0, bO, bP int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, da, db, hL, hM, dc, hN, hO, hP int32
	var hQ, hR, hS, hT, bQ, hU, hV, hW, dd, hX, a1, hY, hZ, h0, a2, h1 int32
	var de, df, U, J, z, A, B, C, h2, h3, a3, h4, h5, h6, bR, h7 int32
	var bS, a4, h8, bT, h9, ia, ib, ic, id, a5, ie, ig, ih, ii, a6, bU int32
	var bV, bW, ij, ik, il, im, in, io, ip, iq, dg, dh, ir, is, di, it int32
	var iu, iv, iw, ix, iy, iz, a7, iA, iB, iC, dj, iD, v, iE, iF, a8 int32
	var iG, iH, iI, bX, iJ, bY, iK, iL, iM, iN, iO, bZ, iP, b0, iQ, dk int32
	var iR, f, g, h, i, j, k, l, n, iS, iT, iU, iV, iW, iX, u int32
	var iY, iZ, i0 int32
	w = 0
	dl = m.G1
	if dl == 2 {
		goto p
	}
	o = l0
	K = l1
	L = l2
	b1 = w
	a9 = w
	b2 = w
	V = w
	b3 = w
	D = w
	t = w
	r = w
q:
	dB = m.G1
	if dB == 2 {
		goto r
	}
	e = w
s:
	dI = m.G1
	if dI == 0 {
		goto t
	}
	ba = b1
	c = b2
	W = b3
u:
	dK = m.G1
	if W != 0 {
		goto v
	}
	b6 = 1
w:
	if b6 != 0 {
		goto x
	}
	d = W
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	ag = ba
	ah = a9
A:
	dQ = m.G1
	if dQ == 0 {
		goto B
	}
	ai = ag
	aj = ah
C:
	dR = m.G1
	if aj != 0 {
		goto D
	}
	cb = 1
E:
	if cb != 0 {
		goto F
	}
	ak = ai
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	al = ak
	am = aj
	an = V
I:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	bd = am
K:
	d4 = m.G1
	if d4 == 0 {
		goto L
	}
	cj = al
M:
	ao = cj
	be = bd
	X = an
N:
	d6 = m.G1
	if d6 != 0 {
		goto O
	}
	ap = base.B2i32(be != 1048576)
P:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	as = ao
	bl = ap
	N = X
	Y = D
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bm = as
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	Z = bm
	aa = bl
V:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	p = t
X:
	ek = m.G1
	if ek == 0 {
		goto Y
	}
	q = Y
Z:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	R = aa
ab:
	fc = m.G1
	if fc != 0 {
		goto ac
	}
	aJ = base.B2i32(R&1 == 0)
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
	cE = aJ
	cF = R
	F = r
af:
	G = cE
	S = cF
	bq = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = m.G1
	if ff == 0 {
		goto ah
	}
ai:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = bq
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	aN = aM
am:
	fQ = m.G1
	if fQ == 0 {
		goto an
	}
	bv = G
	bw = S
	bx = aN
ao:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cX = bw
aq:
	bD = bv
	I = cX
	x = bx
	y = F
d:
	gp = m.G1
	if gp == 0 {
		goto ar
	}
	aR = bD
as:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	aT = aR
au:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	aU = aT
aw:
	gX = m.G1
	if aU != 0 {
		goto ax
	}
	c4 = 1
ay:
	if c4 == 0 {
		U = aU
		J = I
		z = x
		A = q
		B = p
		C = y
		goto b
	}
	bI = aU
	aV = I
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
	T = aV
aB:
	ht = m.G1
	if ht == 0 {
		goto aC
	}
	aZ = bI
aD:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 12) != 0 {
		goto aE
	}
	a1 = aZ
aF:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(e == 13) != 0 {
		goto aG
	}
	a2 = a1
aH:
	h1 = m.G1
	if h1 == 0 {
		goto aI
	}
	df = a2
aJ:
	U = df
	J = T
	z = x
	A = q
	B = p
	C = y
b:
	h2 = m.G1
	if h2 == 0 {
		goto aK
	}
	a3 = U
aL:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 14) != 0 {
		goto aM
	}
	bR = J
aN:
	h7 = m.G1
	if h7 == 0 {
		goto aO
	}
aP:
	bS = a3
	a4 = bR
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 15) != 0 {
		goto aR
	}
	v = a4
aS:
	iE = m.G1
	if iE == 0 {
		goto aT
	}
	a8 = bS
aU:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
	bX = a8
aW:
	iJ = m.G1
	if iJ == 0 {
		goto aX
	}
	bY = bX
aY:
	iK = m.G1
	if iK == 0 {
		goto aZ
	}
a0:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
	bZ = v
a2:
	iP = m.G1
	if iP == 0 {
		goto a3
	}
a4:
	b0 = bZ
a5:
	iQ = m.G1
	if iQ == 0 {
		goto a6
	}
e:
	iR = m.G1
	if iR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 44
	dp = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(s)))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+16))
	du = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = dq
	K = dA
	L = dr
	b1 = ds
	a9 = dt
	b2 = du
	V = dv
	b3 = dw
	D = dx
	t = dy
	r = dz
	goto q
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = n
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = l
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 44
	m.StepsLeft = b
	return 0
r:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	e = dH
	goto s
t:
	b4 = m.G0
	b5 = b4 - 48
	m.G0 = b5
	dJ = *(*int32)(unsafe.Add(a, _consts[104]))
	ba = b4
	c = b5
	W = dJ
	goto u
v:
	b6 = dK
	goto w
x:
	dL = m.G1
	b7 = 0
	if base.B2i32(dL == b7)|base.B2i32(e == b7) != 0 {
		goto a8
	}
	bb = W
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
bb:
	d = bb
	goto y
a8:
	m.StepsLeft = b - 1
	dM = Fn7829(m, 16906511, 4)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		f = ba
		g = a9
		h = V
		i = W
		j = D
		k = t
		l = r
		n = 0
		goto a
	}
	bb = dM
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[104])) = bb
	goto bb
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = b8
	ah = b8 & 3145728
	goto A
B:
	if ah != 0 {
		ao = ag
		be = ah
		X = V
		goto N
	}
	b9 = 127
	ca = int32(uint32(ag)>>22) & b9
	ai = ca
	aj = base.B2i32(ca != b9)
	goto C
D:
	cb = dR
	goto E
F:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto bc
	}
	cd = ai
bd:
	ak = cd
	goto G
bc:
	m.StepsLeft = b - 1
	dT = Fn3462(m, o)
	a = m.M
	b = m.StepsLeft
	cc = 1
	dU = m.G1
	if dU == cc {
		f = ai
		g = aj
		h = V
		i = d
		j = D
		k = t
		l = r
		n = cc
		goto a
	}
	cd = dT
	goto bd
H:
	ce = o + 16
	cf = 0
	if ak < cf {
		bc = cf
		goto f
	}
	cg = ak & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[96]))
	if dW <= cg {
		bc = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[97])))
	bc = dX
f:
	dY = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dZ&32 != 0 {
		goto be
	}
	ch = ce
bf:
	al = bc
	am = ch
	an = dY
	goto I
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	ch = d0
	goto bf
J:
	m.StepsLeft = b - 1
	d2 = Fn7430(m, am, an, al)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		f = al
		g = am
		h = an
		i = d
		j = D
		k = t
		l = r
		n = 2
		goto a
	}
	bd = d2
	goto K
L:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	ci = bd | d5&-3145729
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	cj = ci
	goto M
O:
	ap = be
	goto P
Q:
	if ap != 0 {
		U = ao
		J = ap
		z = X
		A = D
		B = t
		C = r
		goto b
	}
	aq = o + 16
	if ao&8192 == 0 {
		goto bg
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	d9 = base.B2i32(uint32(cl-58) < 4294967286)
	if uint32(cl-58) < 4294967286 {
		U = d9
		J = bf
		z = X
		A = D
		B = t
		C = r
		goto b
	}
	bg = bf
bh:
	bh = o + 12
	cm = *(*int32)(unsafe.Add(a, uint32(bh)))
	cn = 0
	bi = base.B2i32(cm <= cn)
	if bi == cn {
		goto bi
	}
	cs = bg
	ct = bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1065345019
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 18790481920
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16902323
	eb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eb
	ec = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(ec)
	as = c + 20
	bl = cs
	N = ct
	Y = bh
	goto R
bg:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	d8 = base.B2i32(4294967286 <= uint32(ck-58))
	if 4294967286 <= uint32(ck-58) {
		bg = aq
		goto bh
	}
	U = d8
	J = aq
	z = X
	A = D
	B = t
	C = r
	goto b
bi:
	bj = cm + 1
	ar = bg
	co = bi
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if uint32(ea-58) < 4294967286 {
		U = bj
		J = ar
		z = co
		A = bh
		B = t
		C = r
		goto b
	}
	cp = 1
	cq = ar + cp
	bk = bj - cp
	cr = base.B2i32(2 <= bk)
	if 2 <= bk {
		bj = bk
		ar = cq
		co = cr
		goto bk
	}
	cs = cq
	ct = cr
	goto bj
S:
	m.StepsLeft = b - 1
	ee = Fn7419(m, as)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		f = as
		g = bl
		h = N
		i = d
		j = Y
		k = t
		l = r
		n = 3
		goto a
	}
	bm = ee
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bm
	Z = c + 46
	aa = c + 20
	goto V
W:
	m.StepsLeft = b - 1
	ei = Fn7403(m, 18730032, aa, Z)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = Z
		g = aa
		h = N
		i = d
		j = Y
		k = t
		l = r
		n = 4
		goto a
	}
	p = ei
	goto X
Y:
	el = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = el
	goto Z
aa:
	ab = 0
	en = m.G1
	if en == 2 {
		goto bl
	}
	bn = o
	P = 10
	at = ab
	cu = ab
	au = ab
	av = ab
bm:
	ey = m.G1
	if ey == 2 {
		goto bn
	}
	ac = ab
bo:
	eF = m.G1
	if eF == 0 {
		goto bp
	}
	ax = bn
	E = cu
bq:
	eH = m.G1
	cv = 0
	if base.B2i32(eH == cv)|base.B2i32(ac == cv) != 0 {
		goto br
	}
	cw = ax
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
	ay = cw
bu:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ac == 1) != 0 {
		goto bv
	}
bw:
	eO = m.G1
	if eO == 0 {
		goto bx
	}
	az = ay
	aA = au
	aB = av
by:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(ac == 2) != 0 {
		goto bz
	}
	ad = az
bA:
	eV = m.G1
	if eV != 0 {
		goto bB
	}
	bp = base.B2i32(at == 0)
bC:
	eW = m.G1
	if eW == 0 {
		goto bD
	}
	aC = ad
bE:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(ac == 3) != 0 {
		goto bF
	}
bG:
	e0 = m.G1
	if e0 == 0 {
		goto bH
	}
	aD = aC
g:
	e1 = m.G1
	if e1 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		f = Z
		g = aa
		h = N
		i = d
		j = q
		k = p
		l = r
		n = 5
		goto a
	}
	R = cC
	goto ab
bl:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 24
	er = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(O)))
	et = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bn = es
	P = ex
	at = et
	cu = eu
	au = ev
	av = ew
	goto bm
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = aI
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aH
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 24
	cC = 0
	goto h
bn:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ac = eE
	goto bo
bp:
	eG = m.G0
	aw = eG - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bn
	ax = aw + 12
	E = aw
	goto bq
br:
	m.StepsLeft = b - 1
	eI = Fn7496(m, ax)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aE = ax
		aF = P
		aG = au
		aH = av
		aI = 0
		goto c
	}
	cw = eI
	goto bs
bt:
	eL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ay = eL
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn7500(m, ay)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eN = m.G1
	if eN == cx {
		aE = ay
		aF = P
		aG = au
		aH = av
		aI = cx
		goto c
	}
	goto bw
bx:
	bo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cy = bo + 16
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if eP&32 != 0 {
		goto bJ
	}
	cz = cy
bK:
	if at != 0 {
		goto bL
	}
	cA = E + 8
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	az = eR
	aA = cz
	aB = cA
	goto by
bJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eQ
	goto bK
bL:
	cA = 0
	goto bM
bz:
	m.StepsLeft = b - 1
	eT = Fn3176(m, aA, az, aB, 0, P, 7)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aE = az
		aF = P
		aG = aA
		aH = aB
		aI = 2
		goto c
	}
	ad = eT
	goto bA
bB:
	bp = P
	goto bC
bD:
	if bp != 0 {
		aD = ad
		goto g
	}
	if ad != 2 {
		aD = ad
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aC = eX
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn3181(m, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		aE = aC
		aF = bp
		aG = aA
		aH = aB
		aI = 3
		goto c
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.G0 = E + 16
	if aD == 2 {
		goto bN
	}
	cB = aD
bO:
	cC = cB
	goto h
bN:
	cB = 1
	goto bO
ac:
	aJ = Z
	goto ad
ae:
	if aJ != 0 {
		bD = aJ
		I = R
		x = N
		y = r
		goto d
	}
	cD = 1
	fe = *(*int32)(unsafe.Add(a, _consts[105]))
	cE = R | cD
	cF = R >> (uint(cD) % 32)
	F = fe
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto ai
aj:
	cG = 0
	fh = m.G1
	if fh == 2 {
		goto bP
	}
	br = F
	bs = 16892286
	ae = c
	cH = cG
bQ:
	fq = m.G1
	if fq == 2 {
		goto bR
	}
	cI = cG
bS:
	fx = m.G1
	if fx == 0 {
		goto bT
	}
	bu = cH
bU:
	fz = m.G1
	cJ = 0
	if base.B2i32(fz == cJ)|base.B2i32(cI == cJ) != 0 {
		goto bV
	}
	cK = ae
bW:
	fC = m.G1
	if fC == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fM = m.G1
	if fM == 1 {
		f = G
		g = S
		h = bq
		i = d
		j = q
		k = p
		l = F
		n = 6
		goto a
	}
	aM = cL
	goto ak
bP:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 16
	fl = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	fn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	br = fm
	bs = fn
	ae = fo
	cH = fp
	goto bQ
bY:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = br
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bu
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 16
	cL = 0
	goto i
bR:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cI = fw
	goto bS
bT:
	fy = m.G0
	bt = fy - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ae
	bu = bt
	goto bU
bV:
	m.StepsLeft = b - 1
	fA = Fn7329(m, br, bs, ae)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bY
	}
	cK = fA
	goto bW
bX:
	m.G0 = bu + 16
	cL = cK
	goto i
al:
	m.StepsLeft = b - 1
	fO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aM, L)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		f = G
		g = S
		h = aM
		i = d
		j = q
		k = p
		l = F
		n = 7
		goto a
	}
	aN = fO
	goto am
an:
	if aN != 0 {
		goto bZ
	}
	cM = G + 2
	aO = S + 1
	cN = base.B2i32(aO != 1073741824)
	if aO != 1073741824 {
		G = cM
		S = aO
		bq = cN
		goto ag
	}
	bv = cM
	bw = aO
	bx = cN
	goto ao
bZ:
	bD = G
	I = G
	x = aN
	y = F
	goto d
ap:
	by = 0
	fS = m.G1
	if fS == 2 {
		goto b0
	}
	af = 1073741824
	cO = by
	cP = by
b1:
	f0 = m.G1
	if f0 == 2 {
		goto b2
	}
	cQ = by
b3:
	f7 = m.G1
	if f7 == 0 {
		goto b4
	}
	aP = cO
	aQ = cP
b5:
	f9 = m.G1
	cS = 0
	if base.B2i32(f9 == cS)|base.B2i32(cQ == cS) != 0 {
		goto b6
	}
	H = aP
b7:
	gc = m.G1
	if gc == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gn = m.G1
	if gn == 1 {
		f = bv
		g = bw
		h = bx
		i = d
		j = q
		k = p
		l = F
		n = 8
		goto a
	}
	cX = cW
	goto aq
b0:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bz)))
	fY = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	af = fX
	cO = fY
	cP = fZ
	goto b1
b9:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = 0
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = af
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aQ
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cW = 0
	goto j
b2:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cQ = f6
	goto b3
b4:
	cR = af >> 31
	f8 = *(*int32)(unsafe.Add(a, _consts[85]))
	aP = f8
	aQ = cR ^ af - cR
	goto b5
b6:
	bA = 1
	m.StepsLeft = b - 1
	ga = Fn3147(m, aP, bA, bA)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == bA {
		goto b9
	}
	H = ga
	goto b7
b8:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB&16384 != 0 {
		goto ca
	}
	gd = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = aQ
	cU = bB
	cV = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cV
	if af < 0 {
		goto cc
	}
cd:
	cW = H
	goto j
ca:
	cT = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	cU = cT
	cV = aQ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(H))) = cU & -8193
	goto cd
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q<<(uint(cY)%32) | cY
	aR = c + 20
	goto as
at:
	cZ = 2
	gr = m.G1
	if gr == cZ {
		goto ce
	}
	aS = cZ
	bF = aR
	bG = p
cf:
	gz = m.G1
	gA = m.G1
	if gA == 2 {
		goto cg
	}
	c0 = 0
ch:
	if base.B2i32(gz == 0)|base.B2i32(c0 == 0) != 0 {
		goto ci
	}
	c2 = aS
cj:
	gJ = m.G1
	if gJ == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gT = m.G1
	if gT == 1 {
		f = aR
		g = I
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 9
		goto a
	}
	aT = c3
	goto au
ce:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bE)))
	gx = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aS = gw
	bF = gx
	bG = gy
	goto cf
cl:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = c1
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aS
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	c3 = 0
	goto k
cg:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c0 = gG
	goto ch
ci:
	c1 = 0
	m.StepsLeft = b - 1
	gH = Fn7325(m, aS, bF, bG, c1)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		goto cl
	}
	c2 = gH
	goto cj
ck:
	c3 = c2
	goto k
av:
	m.StepsLeft = b - 1
	gV = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aT, L)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		f = aT
		g = I
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 10
		goto a
	}
	aU = gV
	goto aw
ax:
	c4 = gX
	goto ay
aA:
	bJ = 0
	gZ = m.G1
	if gZ == 2 {
		goto cm
	}
	aX = aV
	bK = d
	bL = bJ
	bM = bJ
cn:
	g8 = m.G1
	g9 = m.G1
	if g9 == 2 {
		goto co
	}
	c5 = bJ
cp:
	if base.B2i32(g8 == 0)|base.B2i32(c5 == 0) != 0 {
		goto cq
	}
	c7 = aX
cr:
	hi = m.G1
	if hi == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hs = m.G1
	if hs == 1 {
		f = bI
		g = aV
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 11
		goto a
	}
	T = c8
	goto aB
cm:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 16
	g3 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	g5 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = g4
	bK = g5
	bL = g6
	bM = g7
	goto cn
ct:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 16
	c8 = 0
	goto l
co:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	c5 = hf
	goto cp
cq:
	c6 = 1
	m.StepsLeft = b - 1
	hg = Fn8540(m, aX, bK, bL, bM, c6)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == c6 {
		goto ct
	}
	c7 = hg
	goto cr
cs:
	c8 = c7
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	aZ = c + 20
	goto aD
aE:
	c9 = 2
	hv = m.G1
	if hv == c9 {
		goto cu
	}
	a0 = c9
	bO = aZ
	bP = p
cv:
	hD = m.G1
	hE = m.G1
	if hE == 2 {
		goto cw
	}
	da = 0
cx:
	if base.B2i32(hD == 0)|base.B2i32(da == 0) != 0 {
		goto cy
	}
	dc = a0
cz:
	hN = m.G1
	if hN == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hX = m.G1
	if hX == 1 {
		f = aZ
		g = T
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 12
		goto a
	}
	a1 = dd
	goto aF
cu:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 12
	hz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(bN)))
	hB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	a0 = hA
	bO = hB
	bP = hC
	goto cv
cB:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = db
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 12
	dd = 0
	goto m
cw:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	da = hK
	goto cx
cy:
	db = 0
	m.StepsLeft = b - 1
	hL = Fn7325(m, a0, bO, bP, db)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto cB
	}
	dc = hL
	goto cz
cA:
	dd = dc
	goto m
aG:
	m.StepsLeft = b - 1
	hZ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a1, L)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		f = a1
		g = T
		h = x
		i = d
		j = q
		k = p
		l = y
		n = 13
		goto a
	}
	a2 = hZ
	goto aH
aI:
	de = base.B2i32(a2 == 0)
	if a2 == 0 {
		bI = de
		aV = T
		goto az
	}
	df = de
	goto aJ
aK:
	h3 = *(*int32)(unsafe.Add(a, _consts[21]))
	a3 = h3
	goto aL
aM:
	m.StepsLeft = b - 1
	h5 = Fn7447(m, a3, o)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = a3
		g = J
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 14
		goto a
	}
	bR = h5
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	goto aP
aR:
	bT = 0
	h9 = m.G1
	if h9 == 2 {
		goto cC
	}
	a6 = a4
	bU = d
	bV = bT
	bW = bT
cD:
	ij = m.G1
	ik = m.G1
	if ik == 2 {
		goto cE
	}
	dg = bT
cF:
	if base.B2i32(ij == 0)|base.B2i32(dg == 0) != 0 {
		goto cG
	}
	di = a6
cH:
	it = m.G1
	if it == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iD = m.G1
	if iD == 1 {
		f = bS
		g = a4
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 15
		goto a
	}
	v = dj
	goto aS
cC:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	ig = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = ie
	bU = ig
	bV = ih
	bW = ii
	goto cD
cJ:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bW
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 16
	dj = 0
	goto n
cE:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dg = iq
	goto cF
cG:
	dh = 1
	m.StepsLeft = b - 1
	ir = Fn8540(m, a6, bU, bV, bW, dh)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == dh {
		goto cJ
	}
	di = ir
	goto cH
cI:
	dj = di
	goto n
aT:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = iF
	goto aU
aV:
	m.StepsLeft = b - 1
	iH = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a8, L)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		f = a8
		g = v
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 16
		goto a
	}
	bX = iH
	goto aW
aX:
	if bX != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bY = base.B2i32(v == 0)
	goto aY
aZ:
	if bY != 0 {
		goto o
	}
	if v&3 != 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)))
	if iL&31 == 5 {
		b0 = v
		goto a5
	}
o:
	goto a0
a1:
	m.StepsLeft = b - 1
	iN = Fn5985(m, v, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		f = bY
		g = v
		h = z
		i = d
		j = A
		k = B
		l = C
		n = 17
		goto a
	}
	bZ = iN
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ
	goto a4
a6:
	dk = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if dk != 0 {
		bS = dk
		a4 = b0
		goto aQ
	}
	goto e
a7:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var s, z, q, b5, au, b6, b7, t, bg, dV, dW, dX, dY, dZ, d0, d1 int32
	var e, d2, d3, b8, d4, b9, ca, bh, av, A, d5, cb, bi, d6, cc, d7 int32
	var d8, ad, d9, cd, ce, ea, eb, bj, aw, d, ec, ax, cf, ed, cg, ch int32
	var ee, bk, J, u, K, ef, eg, ci, eh, X, ei, ay, ej, ek, el, em int32
	var cj, F, en, ck, az, aA, eo, ep, cl, aB, cm, eq, bl, bm, aC, bn int32
	var er, cn, aD, es, et, eu, ev, ew, aE, ex, ey, ez, eA, bo, co, cp int32
	var cq, eB, eC, eD, eE, eF, eG, eH, cr, eI, eJ, bp, ae, eK, L, eL int32
	var eM, eN, eO, eP, eQ, cs, eR, eS, bq, eT, ct, eU, br, eV, aF, bs int32
	var bt, bu, eW, cu, cv, eX, eY, eZ, e0, e1, e2, e3, e4, aG, e5, e6 int32
	var e7, e8, e9, af, aH, aI, aJ, aK, aL, fa, cw, fb, fc, aM, N, c int32
	var v, r, O, fd, aN, fe, cx, cy, ff, bv, fg, fh, fi, cz, G, aO int32
	var w, fj, fk, fl, bw, fm, P, B, fn, aP, fo, fp, fq, cA, fr, fs int32
	var cB, ag, ah, ft, cC, aQ, bx, aR, Y, by, fu, cD, fv, fw, fx, fy int32
	var fz, aS, fA, fB, fC, fD, aT, bz, bA, bB, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, cE, cF, cG, fM, fN, cH, fO, fP, fQ, fR, fS, fT, fU, aU int32
	var fV, fW, fX, cI, fY, bC, fZ, f0, Z, f1, Q, f2, f3, f4, f5, cJ int32
	var f6, f7, bD, f8, cK, f9, bE, ga, gb, cL, aa, gc, gd, cM, ge, gf int32
	var cN, cO, bF, gg, gh, ai, gi, cP, cQ, cR, gj, cS, cT, gk, bG, R int32
	var gl, gm, gn, aj, gp, ak, gq, bH, gr, bI, cU, cV, al, aV, aW, aX int32
	var am, gs, cW, gt, gu, gv, cX, an, gw, cY, cZ, gx, gy, bJ, gz, aY int32
	var aZ, gA, gB, gC, c0, bK, a0, a1, S, a2, a3, gD, c1, c2, c3, bL int32
	var gE, bM, gF, gG, gH, gI, gJ, bN, gK, gL, gM, ao, c4, c5, gN, gO int32
	var gP, gQ, gR, gS, gT, c6, gU, c7, gV, a4, a5, gW, c8, bO, gX, gY int32
	var T, gZ, bP, c9, g0, da, db, g1, g2, g3, g4, g5, g6, bQ, g7, g8 int32
	var g9, dc, ha, bR, hb, a6, H, p, U, a7, C, D, hc, dd, a8, V int32
	var hd, de, df, dg, bS, bT, he, hf, hg, bU, hh, bV, ab, hi, hj, hk int32
	var ac, hl, dh, di, bW, hm, hn, ho, a9, hp, dj, dk, hq, bX, dl, dm int32
	var ba, ap, bb, aq, hr, dn, hs, ht, hu, do, ar, hv, dp, dq, hw, hx int32
	var bY, hy, bc, bd, hz, hA, hB, dr, ds, dt, bZ, as, du, hC, dv, dw int32
	var hD, b0, hE, hF, hG, hH, hI, b1, hJ, hK, hL, at, dx, dy, hM, hN int32
	var hO, hP, hQ, hR, hS, dz, hT, dA, hU, be, bf, hV, dB, b2, hW, hX int32
	var W, hY, b3, dC, hZ, dD, dE, h0, h1, h2, h3, h4, h5, b4, h6, h7 int32
	var h8, dF, h9, dG, x, ia, f, g, h, i, j, k, l, n, o, ib int32
	var ic, id, ie, ig, ih, E, ii, ij, ik int32
	I = 0
	dH = m.G1
	if dH == 2 {
		goto t
	}
	s = l0
	z = l1
	q = l2
	b5 = I
	au = I
	b6 = I
	b7 = I
	t = I
	bg = I
u:
	dV = m.G1
	if dV == 2 {
		goto v
	}
	e = I
w:
	d2 = m.G1
	if d2 == 0 {
		goto x
	}
	bh = b5
	av = b6
	A = b7
y:
	d5 = m.G1
	if av != 0 {
		goto z
	}
	cb = 1
A:
	bi = 0
	d6 = m.G1
	if base.B2i32(d6 == bi)|base.B2i32(e == bi) != 0 {
		goto B
	}
	cc = bi
C:
	if cc != 0 {
		goto D
	}
	ad = bh
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aw = av
	d = bg
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	bk = s
	J = ad
	u = au
	K = aw
I:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	X = bk
K:
	ei = m.G1
	if ei != 0 {
		goto L
	}
	ay = base.B2i32(J&1 == 0)
M:
	ej = m.G1
	if ay|ej != 0 {
		goto N
	}
	F = J >> 1
O:
	en = m.G1
	if en == 0 {
		goto P
	}
	bl = X
	bm = ay
	aC = q
	bn = F
Q:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	e9 = m.G1
	if e9 == 0 {
		x = aC
		goto b
	}
	af = bl
	aH = bm
	aI = aC
	aJ = bn
	aK = u
	aL = K
h:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	fc = m.G1
	if fc == 0 {
		goto V
	}
	aM = af
	N = aH
	c = aI
	v = aJ
	r = aK
	O = aL
c:
	fd = m.G1
	if fd != 0 {
		goto W
	}
	aN = base.B2i32(r == 0)
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	G = aN
	aO = N
	w = O
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bw = t
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	P = aO
	B = bw
ad:
	fn = m.G1
	if fn == 0 {
		goto ae
	}
	aP = v
af:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	cA = aP
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	cB = r
aj:
	ag = cA
	ah = cB
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	aR = G
	Y = P
	by = ag
am:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
	bC = aR
ao:
	fZ = m.G1
	if fZ == 0 {
		goto ap
	}
	bG = bC
	R = by
aq:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	aj = ah
as:
	gp = m.G1
	if gp != 0 {
		goto at
	}
	ak = base.B2i32(R < 0)
au:
	gq = m.G1
	if gq == 0 {
		goto av
	}
	al = ak
	aV = Y
	aW = R
	aX = aj
	am = w
aw:
	gs = m.G1
	if aV != 0 {
		goto ax
	}
	cW = 1
ay:
	if cW != 0 {
		goto az
	}
	an = aW
aA:
	gw = m.G1
	if gw == 0 {
		goto aB
	}
	aY = aV
	aZ = c
aC:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
	c0 = an
aE:
	bK = al
	a0 = aY
	a1 = aZ
	S = c0
	a2 = aX
	a3 = am
i:
	gD = m.G1
	if gD == 0 {
		goto aF
	}
	bL = bK
aG:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
	bR = a1
aI:
	hb = m.G1
	if hb == 0 {
		x = bR
		goto b
	}
	a6 = bL
	H = a0
	p = bR
	U = S
	a7 = a2
	C = a3
	D = B
d:
	hc = m.G1
	if hc == 0 {
		goto aJ
	}
	a8 = a6
	V = a7
aK:
	hd = m.G1
	if hd == 0 {
		goto aL
	}
	bT = a8
aM:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	bU = V
aO:
	hh = m.G1
	if hh == 0 {
		goto aP
	}
aQ:
	bV = bT
	ab = bU
aR:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 13) != 0 {
		goto aS
	}
	ac = U
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	bW = bV
aV:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
	a9 = bW
aX:
	hp = m.G1
	if hp == 0 {
		goto aY
	}
	ba = a9
	ap = H
	bb = ac
	aq = ab
aZ:
	hr = m.G1
	if ba != 0 {
		goto a0
	}
	dn = 1
a1:
	if dn != 0 {
		goto a2
	}
	ar = bb
a3:
	hv = m.G1
	if hv == 0 {
		goto a4
	}
	bc = ba
	bd = p
a5:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
	dr = ar
a7:
	ds = bc
	dt = ap
	bZ = bd
	as = dr
	du = aq
a8:
	hC = m.G1
	dv = 0
	if base.B2i32(hC == dv)&base.B2i32(dv <= as+1073741824) != 0 {
		goto a9
	}
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 17) != 0 {
		goto ba
	}
	dG = bZ
bb:
	x = dG
b:
	ia = m.G1
	if ia == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 36
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = dM
	z = dU
	q = dN
	b5 = dO
	au = dP
	b6 = dQ
	b7 = dR
	t = dS
	bg = dT
	goto u
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = o
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = n
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 36
	m.StepsLeft = b
	return 0
v:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	e = d1
	goto w
x:
	d3 = m.G0
	b8 = d3 - 16
	m.G0 = b8
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b9 = 127
	ca = int32(uint32(d4)>>22) & b9
	bh = ca
	av = base.B2i32(ca != b9)
	A = b8
	goto y
z:
	cb = d5
	goto A
B:
	cc = cb
	goto C
D:
	m.StepsLeft = b - 1
	d7 = Fn3462(m, q)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		f = s
		g = z
		h = q
		i = bh
		j = au
		k = av
		l = t
		n = bg
		o = 0
		goto a
	}
	ad = d7
	goto E
F:
	cd = 0
	if ad < cd {
		bj = cd
		goto j
	}
	ce = ad & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[96]))
	if ea <= ce {
		bj = 0
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[97])))
	bj = eb
j:
	aw = base.B2i32(s <= 0)
	d = bj
	goto G
H:
	if aw != 0 {
		af = s
		aH = z
		aI = q
		aJ = ad
		aK = au
		aL = aw
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ax
	cf = 0
	ed = base.B2i32(s == 1)
	if s == 1 {
		aM = s
		N = z
		c = q
		v = cf
		r = ax
		O = ed
		goto c
	}
	cg = base.B2i32(s != 2)
	if s != 2 {
		af = s
		aH = z
		aI = q
		aJ = cf
		aK = ax
		aL = cg
		goto h
	}
	ch = z + 4
	ee = *(*int32)(unsafe.Add(a, uint32(ch)))
	bk = ch
	J = ee
	u = ax
	K = cg
	goto I
J:
	m.StepsLeft = b - 1
	eg = Fn7491(m, q, d)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eh = m.G1
	if eh == ci {
		f = bk
		g = z
		h = q
		i = J
		j = u
		k = K
		l = t
		n = d
		o = ci
		goto a
	}
	X = eg
	goto K
L:
	ay = z
	goto M
N:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 2) != 0 {
		goto bd
	}
	cj = J
be:
	F = cj
	goto O
bd:
	m.StepsLeft = b - 1
	el = Fn5792(m, J)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = X
		g = ay
		h = q
		i = J
		j = u
		k = K
		l = t
		n = d
		o = 2
		goto a
	}
	cj = el
	goto be
P:
	ck = 0
	az = base.B2i32(ck <= F)
	if az == ck {
		goto bf
	}
	ep = base.B2i32(F <= X)
	if F <= X {
		aM = ep
		N = az
		c = q
		v = F
		r = u
		O = K
		goto c
	}
	cl = F
bg:
	aB = 2
	if u == 0 {
		x = aB
		goto b
	}
	if u&3 != 0 {
		x = aB
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	eq = base.B2i32(cm&31 != 6)
	if cm&31 != 6 {
		x = aB
		goto b
	}
	bl = eq
	bm = az
	aC = aB
	bn = cl
	goto Q
bf:
	aA = X + F
	eo = base.B2i32(aA < 0)
	if aA < 0 {
		cl = aA
		goto bg
	}
	aM = eo
	N = az
	c = q
	v = aA
	r = u
	O = K
	goto c
R:
	cn = 2
	aD = 0
	es = m.G1
	if es == cn {
		goto bh
	}
	bo = cn
	co = aD
	cp = aD
	cq = aD
bi:
	eB = m.G1
	if eB == 2 {
		goto bj
	}
	cr = aD
bk:
	eI = m.G1
	if eI == 0 {
		goto bl
	}
	bs = co
	bt = cp
	bu = cq
bm:
	eW = m.G1
	cu = 0
	if base.B2i32(eW == cu)|base.B2i32(cr == cu) != 0 {
		goto bn
	}
bo:
	eY = m.G1
	if eY == 0 {
		goto bp
	}
k:
	e8 = m.G1
	if e8 == 1 {
		f = bl
		g = bm
		h = aC
		i = bn
		j = u
		k = K
		l = t
		n = d
		o = 3
		goto a
	}
	goto S
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(aE)))
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bo = ex
	co = ey
	cp = eA
	cq = ez
	goto bi
bq:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bt
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto k
bj:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cr = eH
	goto bk
bl:
	eJ = m.G0
	bp = eJ - 16
	m.G0 = bp
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ae
	eK = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	L = eK
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if eL != 0 {
		goto bs
	}
bt:
	eN = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO&2147418113 == 1717960705 {
		goto bu
	}
	cs = L + 28
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	eS = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cs) < uint32(eR+eS<<2) {
		L = cs
		goto br
	}
	aF = 0
e:
	bs = aF
	bt = ae
	bu = bp
	goto bm
bv:
	bq = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if eT&2 != 0 {
		aF = bq
		goto e
	}
	ct = bq
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	br = eU & -4
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eV&2 == 0 {
		ct = br
		goto bw
	}
	aF = br
	goto e
bs:
	eM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eM != 0 {
		goto bv
	}
	goto bt
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(L+8)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	aF = eQ
	goto e
bn:
	cv = 1
	m.StepsLeft = b - 1
	Fn8544(m, bt, bs, cv, bo)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cv {
		goto bq
	}
	goto bo
bp:
	m.G0 = bu + 16
	goto k
T:
	cw = 1
	m.StepsLeft = b - 1
	Fn8492(m, af, cw, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cw {
		f = af
		g = aH
		h = aI
		i = aJ
		j = aK
		k = aL
		l = t
		n = d
		o = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aN = aM
	goto X
Y:
	if aN != 0 {
		a6 = aN
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	cx = r & 3
	if cx != 0 {
		a6 = cx
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	ff = base.B2i32(cy&31 != 6)
	if cy&31 != 6 {
		a6 = ff
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	bv = c + 16
	fg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fh&32 != 0 {
		goto bx
	}
	cz = bv
by:
	G = cz
	aO = fg
	w = bv
	goto Z
bx:
	fi = *(*int32)(unsafe.Add(a, uint32(bv)))
	cz = fi
	goto by
aa:
	m.StepsLeft = b - 1
	fk = Fn7492(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = G
		g = aO
		h = c
		i = v
		j = r
		k = w
		l = t
		n = d
		o = 5
		goto a
	}
	bw = fk
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = v
	P = G + aO
	B = base.B2i32(bw == 0)
	goto ad
ae:
	if B != 0 {
		aP = A + 12
		goto af
	}
	ag = G + v
	ah = r
	goto ak
ag:
	m.StepsLeft = b - 1
	fp = Fn7509(m, G, P, aP, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = G
		g = P
		h = c
		i = aP
		j = r
		k = w
		l = B
		n = d
		o = 6
		goto a
	}
	cA = fp
	goto ah
ai:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = fs
	goto aj
al:
	if uint32(P) < uint32(ag) {
		goto bz
	}
	cC = ag
bA:
	if ag != 0 {
		goto bB
	}
	aQ = 0
bC:
	if aQ != 0 {
		goto bD
	}
	bx = P
bE:
	aR = bx - G
	Y = bx
	by = aQ
	goto am
bz:
	cC = P
	goto bA
bB:
	aQ = cC
	goto bC
bD:
	bx = aQ
	goto bE
an:
	cD = 0
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	aT = ah
	bz = c
	bA = aR
	bB = cD
bG:
	fE = m.G1
	fF = m.G1
	if fF == 2 {
		goto bH
	}
	cE = cD
bI:
	if base.B2i32(fE == 0)|base.B2i32(cE == 0) != 0 {
		goto bJ
	}
	cH = aT
bK:
	fO = m.G1
	if fO == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fY = m.G1
	if fY == 1 {
		f = aR
		g = Y
		h = c
		i = by
		j = ah
		k = w
		l = B
		n = d
		o = 7
		goto a
	}
	bC = cI
	goto ao
bF:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	fB = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = fA
	bz = fB
	bA = fC
	bB = fD
	goto bG
bM:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cG
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bB
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cI = 0
	goto l
bH:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cE = fL
	goto bI
bJ:
	cF = 1
	cG = 0
	m.StepsLeft = b - 1
	fM = Fn6847(m, aT, bz, bA, bB, cF, cG)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cF {
		goto bM
	}
	cH = fM
	goto bK
bL:
	cI = cH
	goto l
ap:
	if bC < 0 {
		goto bN
	}
	f0 = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(f0-16)+12)) = Z
	f1 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = f1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f2 != 0 {
		goto bP
	}
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if f5&2147418113 == 1717960705 {
		goto bR
	}
	cJ = Q + 28
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	f7 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(cJ) < uint32(f6+f7<<2) {
		Q = cJ
		goto bO
	}
f:
	cN = Z + 68
bS:
	cO = 2
	bF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if bF == 0 {
		ai = cO
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gg&126976 != 8192 {
		ai = cO
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	ai = gh
m:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	cP = 0
	cQ = base.B2i32(gi&32 == cP)
	if cQ == cP {
		goto bT
	}
	cS = cQ
	cT = ai + 36
bU:
	gk = *(*int32)(unsafe.Add(a, uint32(cT)))
	bG = cS
	R = gk
	goto aq
bN:
	x = 2
	goto b
n:
	cN = aa - 8
	goto bS
g:
	gc = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gc == aa {
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	cM = 5
	if gd&cM != cM {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+1)))
	if gf&1 == 0 {
		goto n
	}
	goto f
bR:
	gb = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cL = *(*int32)(unsafe.Add(a, uint32(gb+4)))
	if cL == 0 {
		goto f
	}
	aa = cL
	goto g
bV:
	bD = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if f8&2 != 0 {
		aa = bD
		goto g
	}
	cK = bD
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cK-4)))
	bE = f9 & -4
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if ga&2 == 0 {
		cK = bE
		goto bW
	}
	aa = bE
	goto g
bP:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if f3 != 0 {
		goto bV
	}
	goto bQ
bT:
	cR = ai + 44
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = cR
	cT = gj
	goto bU
ar:
	m.StepsLeft = b - 1
	gm = Fn7492(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = bG
		g = Y
		h = c
		i = R
		j = ah
		k = w
		l = B
		n = d
		o = 8
		goto a
	}
	aj = gm
	goto as
at:
	ak = bG
	goto au
av:
	if ak != 0 {
		bK = ak
		a0 = Y
		a1 = c
		S = R
		a2 = aj
		a3 = w
		goto i
	}
	if aj != 0 {
		bK = ak
		a0 = Y
		a1 = c
		S = R
		a2 = aj
		a3 = w
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH&8192 != 0 {
		goto bX
	}
	bI = w
bY:
	cU = 127
	cV = int32(uint32(bH)>>22) & cU
	al = R + bI
	aV = base.B2i32(cV != cU)
	aW = cV
	aX = bH
	am = bI
	goto aw
bX:
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = gr
	goto bY
ax:
	cW = gs
	goto ay
az:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 9) != 0 {
		goto bZ
	}
	cX = aW
b0:
	an = cX
	goto aA
bZ:
	m.StepsLeft = b - 1
	gu = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = al
		g = aV
		h = c
		i = aW
		j = aX
		k = am
		l = B
		n = d
		o = 9
		goto a
	}
	cX = gu
	goto b0
aB:
	cY = 0
	if an < cY {
		bJ = cY
		goto o
	}
	cZ = an & 16777215
	gx = *(*int32)(unsafe.Add(a, _consts[96]))
	if gx <= cZ {
		bJ = 0
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cZ<<4)+uint32(_consts[97])))
	bJ = gy
o:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = bJ
	aZ = gz & 3145728
	goto aC
aD:
	m.StepsLeft = b - 1
	gB = Fn7490(m, am, al, aY, aZ)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = al
		g = aY
		h = aZ
		i = an
		j = aX
		k = am
		l = B
		n = d
		o = 10
		goto a
	}
	c0 = gB
	goto aE
aF:
	c1 = 0
	c2 = base.B2i32(S+1073741824 < c1)
	if c2 != c1 {
		bL = c2
		goto aG
	}
	c3 = 1
	x = S<<(uint(c3)%32) | c3
	goto b
aH:
	bM = 0
	gF = m.G1
	if gF == 2 {
		goto b1
	}
	ao = S
	c4 = bM
	c5 = bM
b2:
	gN = m.G1
	if gN == 2 {
		goto b3
	}
	c6 = bM
b4:
	gU = m.G1
	if gU == 0 {
		goto b5
	}
	a4 = c4
	a5 = c5
b6:
	gW = m.G1
	c8 = 0
	if base.B2i32(gW == c8)|base.B2i32(c6 == c8) != 0 {
		goto b7
	}
	T = a4
b8:
	gZ = m.G1
	if gZ == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		f = bL
		g = a0
		h = a1
		i = S
		j = a2
		k = a3
		l = B
		n = d
		o = 11
		goto a
	}
	bR = dc
	goto aI
b1:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bN)))
	gL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ao = gK
	c4 = gL
	c5 = gM
	goto b2
ca:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ao
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = a5
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 12
	dc = 0
	goto p
b3:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	c6 = gT
	goto b4
b5:
	c7 = ao >> 31
	gV = *(*int32)(unsafe.Add(a, _consts[85]))
	a4 = gV
	a5 = c7 ^ ao - c7
	goto b6
b7:
	bO = 1
	m.StepsLeft = b - 1
	gX = Fn3147(m, a4, bO, bO)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == bO {
		goto ca
	}
	T = gX
	goto b8
b9:
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if bP&16384 != 0 {
		goto cb
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = a5
	da = bP
	db = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = db
	if ao < 0 {
		goto cd
	}
ce:
	dc = T
	goto p
cb:
	c9 = bP&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = c9
	da = c9
	db = a5
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(T))) = da & -8193
	goto ce
aJ:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a8 = base.B2i32(dd == 0)
	V = dd
	goto aK
aL:
	if a8 != 0 {
		bS = a8
		goto q
	}
	de = V & 3
	if de != 0 {
		bS = de
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	dg = base.B2i32(df&31 == 5)
	if df&31 == 5 {
		bV = dg
		ab = V
		goto aR
	}
	bS = dg
q:
	bT = bS
	goto aM
aN:
	m.StepsLeft = b - 1
	hf = Fn5985(m, V, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = bT
		g = H
		h = p
		i = U
		j = V
		k = C
		l = D
		n = d
		o = 12
		goto a
	}
	bU = hf
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bU
	goto aQ
aS:
	m.StepsLeft = b - 1
	hj = Fn7548(m, p, ab, U, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		f = bV
		g = H
		h = p
		i = U
		j = ab
		k = C
		l = D
		n = d
		o = 13
		goto a
	}
	ac = hj
	goto aT
aU:
	dh = 0
	di = base.B2i32(dh <= ac)
	if di != dh {
		bW = di
		goto aV
	}
	x = 2
	goto b
aW:
	m.StepsLeft = b - 1
	hn = Fn7492(m, p)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = bW
		g = H
		h = p
		i = ac
		j = ab
		k = C
		l = D
		n = d
		o = 14
		goto a
	}
	a9 = hn
	goto aX
aY:
	if a9 != 0 {
		ds = a9
		dt = H
		bZ = p
		as = ac
		du = ab
		goto a8
	}
	dj = p + 16
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if dk&8192 != 0 {
		goto cf
	}
	bX = dj
cg:
	dl = 127
	dm = int32(uint32(dk)>>22) & dl
	ba = base.B2i32(dm != dl)
	ap = ac + bX
	bb = dm
	aq = bX
	goto aZ
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(dj)))
	bX = hq
	goto cg
a0:
	dn = hr
	goto a1
a2:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 15) != 0 {
		goto ch
	}
	do = bb
ci:
	ar = do
	goto a3
ch:
	m.StepsLeft = b - 1
	ht = Fn3462(m, p)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = ba
		g = ap
		h = p
		i = bb
		j = aq
		k = C
		l = D
		n = d
		o = 15
		goto a
	}
	do = ht
	goto ci
a4:
	dp = 0
	if ar < dp {
		bY = dp
		goto r
	}
	dq = ar & 16777215
	hw = *(*int32)(unsafe.Add(a, _consts[96]))
	if hw <= dq {
		bY = 0
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dq<<4)+uint32(_consts[97])))
	bY = hx
r:
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = bY
	bd = hy & 3145728
	goto a5
a6:
	m.StepsLeft = b - 1
	hA = Fn7490(m, aq, ap, bc, bd)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = bc
		g = ap
		h = bd
		i = ar
		j = aq
		k = C
		l = D
		n = d
		o = 16
		goto a
	}
	dr = hA
	goto a7
a9:
	dw = 1
	x = as<<(uint(dw)%32) | dw
	goto b
ba:
	b0 = 0
	hE = m.G1
	if hE == 2 {
		goto cj
	}
	at = as
	dx = b0
	dy = b0
ck:
	hM = m.G1
	if hM == 2 {
		goto cl
	}
	dz = b0
cm:
	hT = m.G1
	if hT == 0 {
		goto cn
	}
	be = dx
	bf = dy
co:
	hV = m.G1
	dB = 0
	if base.B2i32(hV == dB)|base.B2i32(dz == dB) != 0 {
		goto cp
	}
	W = be
cq:
	hY = m.G1
	if hY == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h9 = m.G1
	if h9 == 1 {
		f = ds
		g = dt
		h = bZ
		i = as
		j = du
		k = C
		l = D
		n = d
		o = 17
		goto a
	}
	dG = dF
	goto bb
cj:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	hK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	at = hJ
	dx = hK
	dy = hL
	goto ck
cs:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = at
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = bf
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dF = 0
	goto s
cl:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dz = hS
	goto cm
cn:
	dA = at >> 31
	hU = *(*int32)(unsafe.Add(a, _consts[85]))
	be = hU
	bf = dA ^ at - dA
	goto co
cp:
	b2 = 1
	m.StepsLeft = b - 1
	hW = Fn3147(m, be, b2, b2)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == b2 {
		goto cs
	}
	W = hW
	goto cq
cr:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b3&16384 != 0 {
		goto ct
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bf
	dD = b3
	dE = 1
cu:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = dE
	if at < 0 {
		goto cv
	}
cw:
	dF = W
	goto s
ct:
	dC = b3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(W))) = dC
	dD = dC
	dE = bf
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(W))) = dD & -8193
	goto cw
bc:
	m.G0 = A + 16
	m.StepsLeft = b
	return x
}
func Fn8095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dR, dS, dT, dU, dV, d, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aa, b7, b8, bd, b9, be, ca, bf, cb, ab, ac int32
	var ad, ae, af, ea, eb, ec, ed, ee, ef, eg, h, eh, ei, cc, cd, ej int32
	var ek, ce, el, cf, em, as, bg, I, P, J, S, en, eo, cg, ep, eq int32
	var er, ch, ci, es, cj, ck, cl, bh, cm, cn, et, co, E, bi, cp, at int32
	var K, eu, bj, ev, bk, cq, ew, ex, bl, ey, cr, cs, ct, bm, T, ez int32
	var bn, eA, eB, bo, eC, eD, bp, cu, eE, eF, eG, ag, cv, au, bq, eH int32
	var av, eI, eJ, eK, eL, eM, aw, eN, eO, eP, eQ, ax, cw, cx, br, eR int32
	var eS, eT, eU, eV, eW, eX, bs, eY, eZ, cy, e0, ay, ah, e1, cz, bt int32
	var e2, e3, az, e4, bu, e5, e6, aA, e7, bv, e8, e9, cA, cB, fa, cC int32
	var cD, cE, fb, fc, fd, fe, ff, fg, aB, fh, fi, fj, cF, fk, cG, aC int32
	var aD, aE, fl, cH, fm, cI, bw, B, i, fn, c, j, k, C, D, cJ int32
	var cK, ai, aj, fo, cL, fp, fq, fr, cM, bx, Q, fs, aF, ft, fu, aG int32
	var fv, cN, cO, fw, fx, fy, fz, fA, by, fB, fC, fD, bz, bA, cP, fE int32
	var fF, fG, fH, fI, fJ, fK, cQ, fL, fM, aH, fN, aI, aJ, fO, cR, fP int32
	var fQ, cS, fR, fS, fT, fU, fV, fW, fX, bB, fY, fZ, f0, cT, f1, bC int32
	var f2, cU, f3, cV, f4, cW, bD, f5, cX, ak, al, aK, am, f6, f7, f8 int32
	var cY, f9, ga, cZ, gb, gc, c0, gd, c1, c2, ge, c3, bE, F, an, R int32
	var gf, gg, gh, ao, gi, gj, aL, gk, gl, gm, gn, gp, aM, gq, gr, gs int32
	var c4, c5, c6, gt, gu, gv, gw, gx, gy, gz, bF, gA, gB, bG, c7, gC int32
	var aN, aO, bH, gD, c8, gE, gF, L, gG, bI, gH, gI, gJ, c9, gK, gL int32
	var da, db, dc, gM, gN, gO, gP, gQ, gR, aP, gS, gT, gU, dd, gV, aQ int32
	var gW, gX, ap, gY, de, gZ, g0, g1, g2, g3, bJ, g4, g5, g6, bK, bL int32
	var df, g7, g8, g9, ha, hb, hc, hd, dg, he, hf, aR, hg, aS, aT, hh int32
	var dh, hi, hj, di, hk, hl, hm, hn, ho, hp, hq, bM, hr, hs, ht, dj int32
	var hu, bN, hv, dk, bO, hw, hx, dl, bP, hy, hz, hA, dm, aU, aV, aW int32
	var aX, hB, dn, do, dp, bQ, hC, dq, bR, G, dr, N, hD, bS, hE, ds int32
	var dt, hF, hG, bT, hH, du, dv, dw, bU, U, hI, dx, hJ, hK, bV, hL int32
	var hM, dy, hN, hO, aY, aZ, hP, a0, hQ, hR, hS, hT, hU, a1, hV, hW int32
	var hX, hY, a2, dz, dA, bW, hZ, h0, h1, h2, h3, h4, h5, bX, h6, h7 int32
	var dB, h8, a3, aq, h9, dC, bY, ia, ib, bZ, ic, b0, id, ie, b1, ig int32
	var b2, ih, ii, ij, dD, dE, dF, ik, il, im, in, io, ip, a4, iq, ir int32
	var is, it, a5, a6, iu, iv, iw, dG, a7, ix, a8, iy, l, n, o, p int32
	var q, r, s, t, u, v, w, x, iz, iA, iB, iC, iD, iE, e, iF int32
	var iG, iH int32
	var dH, iI, iJ, a9, dI, iK, V, iL, b3, ba, dJ, dK, dL, bb, g, O int64
	var iM, bc, dM, W, dN, dO, dP, dQ, b4, X, y, z int64
	var iN, ar, H, Y, iO, b5, b6, Z, A float64
	_ = ih
	f = 0
	dH = 0
	dR = m.G1
	if dR == 2 {
		goto p
	}
	aa = l0
	b7 = f
	b8 = f
	bd = f
	b9 = f
	be = f
	ca = f
	bf = f
	cb = f
	ab = f
	ac = f
	ad = f
	ae = f
	af = f
	a9 = dH
	dI = dH
	ar = float64(0)
q:
	ea = m.G1
	if ea == 2 {
		goto r
	}
	h = f
s:
	eh = m.G1
	if eh == 0 {
		goto t
	}
	as = aa
	bg = b7
	I = b8
	P = b9
	J = ca
	S = cb
u:
	en = m.G1
	if en == 0 {
		goto v
	}
	V = dI
w:
	eo = m.G1
	cg = 0
	if base.B2i32(eo == cg)|base.B2i32(h == cg) != 0 {
		goto x
	}
	b3 = a9
y:
	eq = m.G1
	if eq != 0 {
		goto z
	}
	ba = b3 + V
	er = base.B2i32(uint64(ba) < uint64(V))
	if uint64(ba) < uint64(V) {
		goto A
	}
	dJ = ba
B:
	ch = er
	dK = ba
	dL = dJ
C:
	ci = ch
	bb = dK
	g = dL
D:
	es = m.G1
	if es == 0 {
		goto E
	}
	E = ci
	bi = bg
	cp = bd
	at = be
	K = bf
F:
	eu = m.G1
	if eu == 0 {
		goto G
	}
	bm = bi
	T = cp
H:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	bo = bm
J:
	eC = m.G1
	if eC == 0 {
		goto K
	}
	au = E
	bq = bo
L:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	cG = au
N:
	aC = cG
	aD = bq
	aE = T
c:
	fl = m.G1
	if fl == 0 {
		goto O
	}
	bw = aC
	B = K
	i = ab
P:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
	c = bw
	j = ac
	k = ad
	C = ae
	D = af
R:
	cJ = aD
	cK = I
	ai = aE
	aj = at
	O = bb
	H = ar
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto T
	}
	bx = cJ
	Q = cK
U:
	fs = m.G1
	if fs == 0 {
		goto V
	}
	aF = bx
W:
	ft = m.G1
	if ft == 0 {
		goto X
	}
	aG = aF
Y:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
	bC = aG
aa:
	f2 = m.G1
	if f2 == 0 {
		aU = bC
		aV = Q
		aW = ai
		aX = aj
		X = O
		Z = H
		goto d
	}
	cU = bC
ab:
	f3 = m.G1
	if f3 == 0 {
		goto ac
	}
	ak = cU
	al = Q
	aK = ai
	am = aj
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	cZ = ak
ah:
	gb = m.G1
	if gb == 0 {
		goto ai
	}
	bE = cZ
	F = al
	an = aK
	R = am
aj:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	bc = O
al:
	gh = m.G1
	if gh == 0 {
		goto am
	}
	ao = bE
	W = bc
an:
	gi = m.G1
	if gi == 0 {
		goto ao
	}
	Y = H
ap:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
	aQ = ao
ar:
	gW = m.G1
	if gW == 0 {
		goto as
	}
	ap = an
at:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
	bN = aQ
av:
	hv = m.G1
	if hv == 0 {
		aU = bN
		aV = F
		aW = ap
		aX = R
		X = W
		Z = Y
		goto d
	}
	dk = bN
	bO = ap
	b6 = Y
aw:
	hw = m.G1
	if hw == 0 {
		goto ax
	}
	bP = dk
	b4 = W
ay:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
	dm = bP
aA:
	aU = dm
	aV = F
	aW = bO
	aX = R
	X = b4
	Z = b6
d:
	hB = m.G1
	if hB == 0 {
		goto aB
	}
	bR = aU
	G = aV
	dr = aW
	N = aX
aC:
	hD = m.G1
	if hD == 0 {
		goto aD
	}
	bU = bR
	U = dr
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 10) != 0 {
		goto aF
	}
	bV = bU
aG:
	hL = m.G1
	if hL == 0 {
		goto aH
	}
	aZ = G
aI:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
aK:
	a5 = aZ
	a6 = U
e:
	iu = m.G1
	if iu == 0 {
		goto aL
	}
aM:
	a8 = i
f:
	iy = m.G1
	if iy == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 80
	dV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iN = *(*float64)(unsafe.Add(a, uint32(d)+64))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = dW
	b7 = d9
	b8 = dX
	bd = dY
	b9 = dZ
	be = d0
	ca = d1
	bf = d2
	cb = d3
	ab = d4
	ac = d5
	ad = d6
	ae = d7
	af = d8
	a9 = iI
	dI = iJ
	ar = iN
	goto q
a:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = x
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = w
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 80
	m.StepsLeft = b
	return 0
r:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	h = eg
	goto s
t:
	ei = m.G0
	cc = ei - 16
	m.G0 = cc
	cd = 4
	ej = *(*int32)(unsafe.Add(a, uint32(aa+cd)))
	ek = *(*int32)(unsafe.Add(a, uint32(aa)))
	ce = ek + cd
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aa + 12
	em = *(*int32)(unsafe.Add(a, uint32(cf)))
	as = cf
	bg = ce
	I = ej
	P = em
	J = el
	S = cc
	goto u
v:
	if P == 0 {
		ci = as
		bb = a9
		g = 0
		goto D
	}
	iK = *(*int64)(unsafe.Add(a, uint32(P)))
	V = iK
	goto w
x:
	m.StepsLeft = b - 1
	iL = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		l = as
		n = bg
		o = I
		p = bd
		q = be
		r = bf
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = a9
		z = V
		A = ar
		x = 0
		goto a
	}
	b3 = iL
	goto y
z:
	ch = as
	dK = b3
	dL = V
	goto C
A:
	dJ = -1
	goto B
E:
	cj = *(*int32)(unsafe.Add(a, uint32(J+24)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+180)))
	bh = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 0
	cn = base.B2i32(bh&8192 == cm)
	if cn == cm {
		goto aO
	}
	et = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	co = et
aP:
	E = cj
	bi = co
	cp = bh
	at = cn
	K = ck
	goto F
aO:
	co = int32(uint32(bh)>>15) & 127
	goto aP
G:
	if bi == 0 {
		goto aQ
	}
	cq = K + 160
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	ex = ew & 127
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(ex)
	bl = E + 16
	ey = *(*int32)(unsafe.Add(a, uint32(bl)))
	cr = ey | 2
	*(*int32)(unsafe.Add(a, uint32(bl))) = cr
	cs = bl
	ct = cr
aR:
	bm = cs
	T = ct
	goto H
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(E+16)))
	ev = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bk = bj & (ev ^ -1)
	if bk != 0 {
		cs = bk
		ct = bj
		goto aR
	}
	aC = E
	aD = bk
	aE = bj
	goto c
I:
	bn = 1
	m.StepsLeft = b - 1
	eA = Fn7903(m, K, bn)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bn {
		l = E
		n = bm
		o = I
		p = T
		q = at
		r = K
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = bb
		z = g
		A = ar
		x = bn
		goto a
	}
	bo = eA
	goto J
K:
	if bo == 0 {
		goto aS
	}
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(K+248)))
	if eF != 0 {
		goto aU
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K+244)))
	ag = eG
aV:
	cv = base.B2i32(ag == 2)
	if ag == 2 {
		aC = ag
		aD = cv
		aE = T
		goto c
	}
	au = ag
	bq = cv
	goto L
aS:
	eD = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bp = eD ^ -1
	cu = *(*int32)(unsafe.Add(a, uint32(E+16)))
	eE = base.B2i32(bp&cu&10 == 0)
	if bp&cu&10 == 0 {
		aC = eE
		aD = bp
		aE = T
		goto c
	}
	goto aT
aU:
	ag = 2
	goto aV
M:
	av = 0
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	ax = au
	cw = av
	cx = av
	br = av
aX:
	eR = m.G1
	if eR == 2 {
		goto aY
	}
	bs = av
aZ:
	eY = m.G1
	if eY == 0 {
		goto a0
	}
	ay = cw
	ah = cx
a1:
	e1 = m.G1
	cz = 0
	if base.B2i32(e1 == cz)|base.B2i32(bs == cz) != 0 {
		goto a2
	}
	az = ay
a3:
	e4 = m.G1
	if e4 != 0 {
		goto a4
	}
	bu = base.B2i32(az != 10)
a5:
	e5 = m.G1
	if e5 == 0 {
		goto a6
	}
	aA = az
a7:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(bs == 1) != 0 {
		goto a8
	}
	cA = aA
a9:
	cB = cA
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fk = m.G1
	if fk == 1 {
		l = au
		n = bq
		o = I
		p = T
		q = at
		r = K
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = bb
		z = g
		A = ar
		x = 2
		goto a
	}
	cG = cF
	goto N
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aw)))
	eO = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = eN
	cw = eQ
	cx = eO
	br = eP
	goto aX
h:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cE
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cD
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	cF = 0
	goto g
aY:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bs = eX
	goto aZ
a0:
	eZ = m.G0
	cy = eZ - 16
	m.G0 = cy
	e0 = *(*int32)(unsafe.Add(a, _consts[106]))
	ay = e0
	ah = cy
	goto a1
a2:
	bt = 0
	m.StepsLeft = b - 1
	e2 = Fn8653(m, ax, ay, bt, bt)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cC = ay
		cD = br
		cE = bt
		goto h
	}
	az = e2
	goto a3
a4:
	bu = br
	goto a5
a6:
	if bu != 0 {
		cB = az
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	e6 = *(*int32)(unsafe.Add(a, _consts[107]))
	aA = e6
	goto a7
a8:
	bv = 1
	m.StepsLeft = b - 1
	e8 = Fn8516(m, ax, aA, bv, ah)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bv {
		cC = aA
		cD = bu
		cE = bv
		goto h
	}
	cA = e8
	goto a9
bb:
	m.G0 = ah + 16
	cF = cB
	goto g
O:
	cH = I + 160
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cI = 3
	bw = base.B2i32(fm&cI == cI)
	B = cH
	i = 6
	goto P
Q:
	if bw != 0 {
		a8 = i
		goto f
	}
	c = J + 160
	j = J + 12
	k = I + 8
	C = I + 176
	D = J + 24
	goto R
T:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	fp = base.B2i32(cL != 10)
	if cL != 10 {
		a8 = i
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J+248)))
	if fq != 0 {
		goto bc
	}
	fr = *(*int32)(unsafe.Add(a, uint32(J+244)))
	cM = fr
bd:
	bx = fp
	Q = cM
	goto U
bc:
	cM = 2
	goto bd
V:
	if P != 0 {
		bE = bx
		F = Q
		an = ai
		R = aj
		goto aj
	}
	aF = base.B2i32(Q == 2)
	goto W
X:
	if aF != 0 {
		cU = aF
		goto ab
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = fu
	goto Y
Z:
	cN = 2
	cO = 0
	fw = m.G1
	if fw == cN {
		goto be
	}
	bz = Q
	bA = aG
	cP = cO
bf:
	fE = m.G1
	if fE == 2 {
		goto bg
	}
	cQ = cO
bh:
	fL = m.G1
	if fL == 0 {
		goto bi
	}
	aI = bA
	aJ = cP
bj:
	fO = m.G1
	cR = 0
	if base.B2i32(fO == cR)|base.B2i32(cQ == cR) != 0 {
		goto bk
	}
	cS = aI
bl:
	fR = m.G1
	if fR == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f1 = m.G1
	if f1 == 1 {
		l = c
		n = aG
		o = Q
		p = ai
		q = aj
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 3
		goto a
	}
	bC = cT
	goto aa
be:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(by)))
	fC = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = fB
	bA = fC
	cP = fD
	goto bf
bn:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bz
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aJ
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cT = 0
	goto i
bg:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cQ = fK
	goto bh
bi:
	fM = m.G0
	aH = fM - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = bA
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cN
	fN = *(*int32)(unsafe.Add(a, _consts[108]))
	aI = fN
	aJ = aH
	goto bj
bk:
	m.StepsLeft = b - 1
	fP = Fn8516(m, bz, aI, 2, aJ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bn
	}
	cS = fP
	goto bl
bm:
	m.G0 = aJ + 16
	cT = cS
	goto i
ac:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f4 = cV&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f4)
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = cW + 176
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	cX = f5 + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	ak = cW
	al = cV
	aK = bD
	am = cX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7912(m, ak)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		l = c
		n = ak
		o = al
		p = aK
		q = am
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 4
		goto a
	}
	goto af
ag:
	cY = 0
	m.StepsLeft = b - 1
	f9 = Fn9583(m, cY, cY)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		l = c
		n = ak
		o = al
		p = aK
		q = am
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 5
		goto a
	}
	cZ = f9
	goto ah
ai:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	c0 = gc + 176
	gd = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = gd - 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = al & 3
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c3 = c2 | ge&252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c3)
	aU = c3
	aV = c2
	aW = c1
	aX = am
	X = O
	Z = H
	goto d
ak:
	m.StepsLeft = b - 1
	iM = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		l = c
		n = bE
		o = F
		p = an
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 6
		goto a
	}
	bc = iM
	goto al
am:
	if !(uint64(g) < uint64(bc)) {
		dM = g - bc
		*(*int64)(unsafe.Add(a, uint32(P))) = dM
		ao = base.B2i32(F == 2)
		W = dM
		goto an
	}
	a8 = 0
	goto f
ao:
	if ao != 0 {
		dk = ao
		bO = an
		b6 = H
		goto aw
	}
	Y = base.F64_div(base.F64_convert_i64_u(W), float64(1e+09))
	goto ap
aq:
	aL = 0
	gk = m.G1
	if gk == 2 {
		goto bo
	}
	b5 = Y
	c4 = aL
	c5 = aL
	c6 = aL
bp:
	gt = m.G1
	if gt == 2 {
		goto bq
	}
	bF = aL
br:
	gA = m.G1
	if gA == 0 {
		goto bs
	}
	aN = c4
	aO = c5
	bH = c6
bt:
	gD = m.G1
	c8 = 0
	if base.B2i32(gD == c8)|base.B2i32(bF == c8) != 0 {
		goto bu
	}
	L = aN
bv:
	gG = m.G1
	if gG == 0 {
		goto bw
	}
	bI = aO
bx:
	gH = m.G1
	if gH == 0 {
		goto by
	}
bz:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
b:
	gL = m.G1
	if gL == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gV = m.G1
	if gV == 1 {
		l = c
		n = ao
		o = F
		p = an
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = W
		z = g
		A = Y
		x = 7
		goto a
	}
	aQ = dd
	goto ar
bo:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 20
	gp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gp)))
	iO = *(*float64)(unsafe.Add(a, uint32(aM)))
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	b5 = iO
	c4 = gs
	c5 = gq
	c6 = gr
	goto bp
k:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = dc
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*float64)(unsafe.Add(a, uint32(aP))) = b5
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = bH
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	dd = 0
	goto j
bq:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	bF = gz
	goto br
bs:
	gB = m.G0
	bG = gB - 16
	m.G0 = bG
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = c7
	gC = *(*int32)(unsafe.Add(a, _consts[86]))
	aN = c7
	aO = gC
	bH = bG
	goto bt
bu:
	m.StepsLeft = b - 1
	gE = Fn4356(m, aN, aO, 4, 20)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		da = aN
		db = aO
		dc = 0
		goto k
	}
	L = gE
	goto bv
bw:
	*(*float64)(unsafe.Add(a, uint32(L+12))) = b5
	bI = base.B2i32(L == 0)
	goto bx
by:
	if bI != 0 {
		goto b
	}
	if L&3 != 0 {
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gI&8 != 0 {
		goto b
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn8322(m, L)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gK = m.G1
	if gK == c9 {
		da = L
		db = bI
		dc = c9
		goto k
	}
	goto b
bB:
	m.G0 = bH + 16
	dd = L
	goto j
as:
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = gX
	goto at
au:
	de = 0
	gZ = m.G1
	if gZ == 2 {
		goto bC
	}
	bK = F
	bL = ap
	df = de
bD:
	g7 = m.G1
	if g7 == 2 {
		goto bE
	}
	dg = de
bF:
	he = m.G1
	if he == 0 {
		goto bG
	}
	aS = bL
	aT = df
bH:
	hh = m.G1
	dh = 0
	if base.B2i32(hh == dh)|base.B2i32(dg == dh) != 0 {
		goto bI
	}
	di = aS
bJ:
	hk = m.G1
	if hk == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hu = m.G1
	if hu == 1 {
		l = c
		n = aQ
		o = F
		p = ap
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = W
		z = g
		A = Y
		x = 8
		goto a
	}
	bN = dj
	goto av
bC:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = g4
	bL = g5
	df = g6
	goto bD
bL:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	dj = 0
	goto l
bE:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dg = hd
	goto bF
bG:
	hf = m.G0
	aR = hf - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aQ
	hg = *(*int32)(unsafe.Add(a, _consts[108]))
	aS = hg
	aT = aR
	goto bH
bI:
	m.StepsLeft = b - 1
	hi = Fn8516(m, bK, aS, 2, aT)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto bL
	}
	di = hi
	goto bJ
bK:
	m.G0 = aT + 16
	dj = di
	goto l
ax:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dl = hx&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dl)
	dN = *(*int64)(unsafe.Add(a, uint32(P)))
	dO = 1000000000
	dP = base.I64_div_u_s(dN, dO)
	*(*int64)(unsafe.Add(a, uint32(S))) = dP
	dQ = dN - dP*dO
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(dQ)
	bP = dl
	b4 = dQ
	goto ay
az:
	m.StepsLeft = b - 1
	hz = Fn9583(m, S, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		l = c
		n = bP
		o = F
		p = bO
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = b4
		z = g
		A = b6
		x = 9
		goto a
	}
	dm = hz
	goto aA
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+180)))
	bQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if bQ&8192 != 0 {
		goto bM
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dp+12)))
	dq = hC
bN:
	bR = dq
	G = dn
	dr = bQ
	N = do
	goto aC
bM:
	dq = int32(uint32(bQ)>>15) & 127
	goto bN
aD:
	if bR == 0 {
		goto bO
	}
	dt = N + 160
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hG = hF & 127
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(hG)
	bT = G + 16
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	du = hH | 2
	*(*int32)(unsafe.Add(a, uint32(bT))) = du
	dv = bT
	dw = du
bP:
	bU = dv
	U = dw
	goto aE
bO:
	bS = *(*int32)(unsafe.Add(a, uint32(G+16)))
	hE = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ds = bS & (hE ^ -1)
	if ds != 0 {
		dv = ds
		dw = bS
		goto bP
	}
	a5 = G
	a6 = bS
	goto e
aF:
	dx = 1
	m.StepsLeft = b - 1
	hJ = Fn7903(m, N, dx)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dx {
		l = c
		n = bU
		o = G
		p = U
		q = N
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = X
		z = g
		A = Z
		x = 10
		goto a
	}
	bV = hJ
	goto aG
aH:
	if bV == 0 {
		goto bQ
	}
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(N+248)))
	if hN != 0 {
		goto bS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(N+244)))
	aY = hO
bT:
	if aY == 2 {
		a5 = aY
		a6 = U
		goto e
	}
	aZ = aY
	goto aI
bQ:
	hM = *(*int32)(unsafe.Add(a, uint32(G+20)))
	dy = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if (hM^-1)&dy&10 == 0 {
		a5 = dy
		a6 = U
		goto e
	}
	goto bR
bS:
	aY = 2
	goto bT
aJ:
	a0 = 0
	hQ = m.G1
	if hQ == 2 {
		goto bU
	}
	a2 = aZ
	dz = a0
	dA = a0
	bW = a0
bV:
	hZ = m.G1
	if hZ == 2 {
		goto bW
	}
	bX = a0
bX:
	h6 = m.G1
	if h6 == 0 {
		goto bY
	}
	a3 = dz
	aq = dA
bZ:
	h9 = m.G1
	dC = 0
	if base.B2i32(h9 == dC)|base.B2i32(bX == dC) != 0 {
		goto b0
	}
	bZ = a3
b1:
	ic = m.G1
	if ic != 0 {
		goto b2
	}
	b0 = base.B2i32(bZ != 10)
b3:
	id = m.G1
	if id == 0 {
		goto b4
	}
	b1 = bZ
b5:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bX == 1) != 0 {
		goto b6
	}
m:
	ij = m.G1
	if ij == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	it = m.G1
	if it == 1 {
		l = c
		n = bV
		o = aZ
		p = U
		q = N
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = X
		z = g
		A = Z
		x = 11
		goto a
	}
	goto aK
bU:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 16
	hU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a1)))
	hW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = hV
	dz = hY
	dA = hW
	bW = hX
	goto bV
o:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dF
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dE
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	goto n
bW:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bX = h5
	goto bX
bY:
	h7 = m.G0
	dB = h7 - 16
	m.G0 = dB
	h8 = *(*int32)(unsafe.Add(a, _consts[106]))
	a3 = h8
	aq = dB
	goto bZ
b0:
	bY = 0
	m.StepsLeft = b - 1
	ia = Fn8653(m, a2, a3, bY, bY)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		dD = a3
		dE = bW
		dF = bY
		goto o
	}
	bZ = ia
	goto b1
b2:
	b0 = bW
	goto b3
b4:
	if b0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	ie = *(*int32)(unsafe.Add(a, _consts[107]))
	b1 = ie
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	ih = Fn8516(m, a2, b1, b2, aq)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == b2 {
		dD = b1
		dE = b0
		dF = b2
		goto o
	}
	goto m
b7:
	m.G0 = aq + 16
	goto n
aL:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	iw = iv & 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iw)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a7 = 3
	ix = base.B2i32(dG&a7 != a7)
	if dG&a7 != a7 {
		cJ = ix
		cK = a5
		ai = a6
		aj = N
		O = X
		H = Z
		goto S
	}
	goto aM
aN:
	m.G0 = S + 16
	m.StepsLeft = b
	return a8
}
func Fn8137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, dR, dS, dT, dU, dV, A, dW, dX, dY, dZ, d0, d1, J, K, c int32
	var ci, u, cj, d2, d3, d4, d5, d6, d7, d8, d, d9, ea, ck, q, L int32
	var eb, ax, ec, N, ed, ay, e, ee, ef, cl, cm, O, az, eg, cn, be int32
	var eh, co, cp, aA, ei, cq, bf, ej, ek, el, em, en, P, eo, ep, eq int32
	var er, es, bg, bh, aB, cr, cs, et, eu, ev, ew, ex, ey, ez, ct, eA int32
	var eB, bi, cu, eC, eD, eE, bj, bk, eF, cv, eG, eH, cw, eI, eJ, eK int32
	var eL, eM, eN, eO, Q, eP, eQ, eR, cx, eS, y, eT, cy, eU, eV, aC int32
	var bl, eW, cz, bm, R, eX, eY, cA, eZ, S, e0, e1, e2, aD, e3, cB int32
	var aE, aF, B, e4, e5, e6, T, e7, U, e8, cC, V, e9, fa, aG, C int32
	var aH, fb, cD, fc, fd, fe, ff, fg, W, fh, fi, fj, fk, fl, aI, bn int32
	var bo, bp, bq, fm, fn, fo, fp, fq, fr, fs, ft, cE, cF, fu, fv, cG int32
	var fw, fx, fy, fz, fA, fB, fC, X, fD, fE, fF, cH, fG, r, fH, aJ int32
	var fI, cI, Y, aK, fJ, cJ, br, fK, cK, cL, aL, fL, bs, fM, fN, fO int32
	var fP, fQ, Z, fR, fS, fT, fU, fV, bt, bu, aM, cM, cN, fW, fX, fY int32
	var fZ, f0, f1, f2, cO, f3, f4, bv, cP, f5, f6, f7, bw, bx, f8, cQ int32
	var f9, ga, cR, gb, gc, gd, ge, gf, gg, gh, aa, gi, gj, gk, cS, gl int32
	var v, gm, cT, gn, gp, aN, by, gq, gr, bz, gs, gt, gu, ab, gv, gw int32
	var gx, aO, gy, cU, bA, bB, bC, gz, cV, gA, gB, gC, gD, gE, cW, gF int32
	var gG, bD, cX, gH, gI, gJ, gK, gL, gM, gN, cY, gO, gP, bE, gQ, bF int32
	var bG, gR, cZ, gS, gT, gU, gV, gW, gX, gY, gZ, c0, g0, g1, g2, g3 int32
	var g4, c1, n, bH, D, g5, c2, ac, aP, g6, c3, bI, g7, c4, c5, aQ int32
	var g8, bJ, g9, ha, hb, hc, hd, ad, he, hf, hg, hh, hi, bK, bL, aR int32
	var c6, c7, hj, hk, hl, hm, hn, ho, hp, c8, hq, hr, bM, c9, hs, ht int32
	var hu, bN, bO, hv, da, hw, hx, db, hy, hz, hA, hB, hC, hD, hE, ae int32
	var hF, hG, hH, dc, hI, w, hJ, dd, hK, hL, aS, bP, hM, de, bQ, af int32
	var hN, hO, hP, aT, hQ, hR, hS, bR, hT, aU, aV, l, bS, aW, hU, hV int32
	var hW, x, hX, df, ag, aX, hY, dg, bT, hZ, dh, di, aY, h0, bU, h1 int32
	var h2, h3, h4, h5, ah, h6, h7, h8, h9, ia, bV, bW, aZ, dj, dk, ib int32
	var ic, id, ie, ig, ih, ii, dl, ij, ik, bX, dm, il, im, in, bY, bZ int32
	var io, dn, ip, iq, do, ir, is, it, iu, iv, iw, ix, ai, iy, iz, iA int32
	var dp, iB, s, iC, dq, iD, iE, a0, b0, iF, dr, b1, E, iG, iH, iI int32
	var a1, iJ, ds, iK, iL, iM, iN, iO, b2, iP, iQ, iR, p, a2, b3, iS int32
	var iT, iU, iV, iW, iX, iY, F, iZ, dt, i0, i1, t, i2, aj, i3, b4 int32
	var ak, i4, du, i5, dv, i6, i7, i8, i9, al, ja, dw, jb, jc, a3, jd int32
	var je, jf, jg, a4, jh, ji, jj, am, an, ao, jk, jl, jm, jn, jo, jp int32
	var b5, jq, jr, js, dx, jt, a5, ju, jv, jw, b6, jx, b7, a6, o, a7 int32
	var G, jy, dy, ap, a8, jz, dz, b8, jA, dA, dB, a9, jB, b9, jC, jD int32
	var jE, jF, jG, aq, jH, jI, jJ, jK, jL, ca, cb, ba, dC, dD, jM, jN int32
	var jO, jP, jQ, jR, jS, dE, jT, jU, cc, dF, jV, jW, jX, cd, ce, jY int32
	var dG, jZ, j0, dH, j1, j2, j3, j4, j5, j6, j7, ar, j8, j9, ka, dI int32
	var kb, z, kc, dJ, kd, ke, bb, cf, kf, dK, cg, bc, kg, kh, ki, bd int32
	var kj, kk, kl, dL, H, as, at, au, av, km, ch, dM, dN, dO, dP, kn int32
	var dQ, ko, kp, f, g, h, i, j, k, kq, kr, ks, kt, ku, kv, I int32
	var kw, kx, ky int32
	aw = 0
	dR = m.G1
	if dR == 2 {
		goto B
	}
	J = l0
	K = l1
	c = l2
	ci = aw
	u = aw
	cj = aw
C:
	d2 = m.G1
	if d2 == 2 {
		goto D
	}
	d = aw
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	q = ci
	L = cj
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	ax = J
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	ay = ax
	e = K
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	aA = ay
M:
	ei = m.G1
	cq = 0
	if base.B2i32(ei == cq)|base.B2i32(d == cq) != 0 {
		goto N
	}
	y = q
O:
	eT = m.G1
	if eT == 0 {
		goto P
	}
	bm = aA
	R = u
Q:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 1) != 0 {
		goto R
	}
	S = bm
S:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
	aD = y
U:
	e3 = m.G1
	if aD != 0 {
		goto V
	}
	cB = 1
W:
	if cB == 0 {
		H = S
		as = e
		at = c
		au = aD
		av = R
		goto c
	}
	aE = S
	aF = aD
	B = R
l:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
	T = aE
Y:
	e7 = m.G1
	if e7 != 0 {
		goto Z
	}
	U = T - 2
aa:
	e8 = m.G1
	if e8 == 0 {
		goto ab
	}
	aG = T
	C = U
	aH = B
ac:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	r = aH
ae:
	fH = m.G1
	if fH != 0 {
		goto af
	}
	aJ = base.B2i32(r == 2)
ag:
	fI = m.G1
	if fI == 0 {
		goto ah
	}
	aL = aJ
ai:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	v = C
ak:
	gm = m.G1
	if gm == 0 {
		goto al
	}
	bz = aL
am:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	ab = bz
ao:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
	aO = c
aq:
	gy = m.G1
	if aO != 0 {
		goto ar
	}
	cU = 1
as:
	if cU == 0 {
		H = ab
		as = e
		at = aO
		au = v
		av = r
		goto c
	}
	bA = ab
	bB = aO
	bC = v
at:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	g4 = m.G1
	if g4 == 0 {
		goto aw
	}
	c1 = bA
	n = bB
	bH = bC
	D = r
ax:
	g5 = m.G1
	if g5 == 0 {
		goto ay
	}
	aQ = c1
az:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
	w = e
aB:
	hJ = m.G1
	if hJ == 0 {
		goto aC
	}
	bQ = aQ
	af = bH
aD:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 10) != 0 {
		goto aE
	}
	aT = bQ
aF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 11) != 0 {
		goto aG
	}
	bR = aT
aH:
	hT = m.G1
	if hT == 0 {
		H = bR
		as = w
		at = n
		au = af
		av = D
		goto c
	}
	aU = bR
	aV = w
	l = n
	bS = af
	aW = D
aI:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 12) != 0 {
		goto aJ
	}
	x = bS
aK:
	hX = m.G1
	if hX == 0 {
		goto aL
	}
	aY = aU
aM:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(d == 13) != 0 {
		goto aN
	}
	s = aV
aO:
	iC = m.G1
	if iC == 0 {
		goto aP
	}
	b1 = aY
	E = aW
aQ:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(d == 14) != 0 {
		goto aR
	}
	a1 = b1
aS:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(d == 15) != 0 {
		goto aT
	}
	a5 = a1
aU:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(d == 16) != 0 {
		goto aV
	}
	b6 = a5
aW:
	jx = m.G1
	if jx == 0 {
		H = b6
		as = s
		at = l
		au = x
		av = E
		goto c
	}
	b7 = b6
	a6 = s
	o = l
	a7 = x
	G = E
m:
	jy = m.G1
	if jy == 0 {
		goto aX
	}
	a9 = b7
aY:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(d == 17) != 0 {
		goto aZ
	}
	z = a6
a0:
	kc = m.G1
	if kc == 0 {
		goto a1
	}
	cg = a9
	bc = a7
a2:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 18) != 0 {
		goto a3
	}
	bd = cg
a4:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(d == 19) != 0 {
		goto a5
	}
	dL = bd
a6:
	H = dL
	as = z
	at = o
	au = bc
	av = G
c:
	km = m.G1
	if km == 0 {
		goto a7
	}
	ch = H
	dM = as
	dN = at
	dO = au
	dP = av
a8:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(d == 20) != 0 {
		goto a9
	}
ba:
	kp = m.G1
	if kp == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 24
	dV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(A)))
	dX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	J = dW
	K = d1
	c = dX
	ci = dY
	u = dZ
	cj = d0
	goto C
a:
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = k
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 4
	kv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = L
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky + 24
	m.StepsLeft = b
	return 0
D:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d = d8
	goto E
F:
	ea = m.G0
	ck = ea - 16
	m.G0 = ck
	q = base.B2i32(2 <= uint32(J))
	L = ck
	goto G
H:
	if q != 0 {
		ch = J
		dM = K
		dN = c
		dO = q
		dP = u
		goto a8
	}
	ax = base.B2i32(J == 0)
	goto I
J:
	if ax != 0 {
		b7 = ax
		a6 = K
		o = c
		a7 = q
		G = u
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	ed = base.B2i32(N == 2)
	if N == 2 {
		b7 = ed
		a6 = N
		o = c
		a7 = q
		G = u
		goto m
	}
	ay = N & 1
	e = N
	goto K
L:
	if ay != 0 {
		aE = ay
		aF = q
		B = u
		goto l
	}
	if e == 0 {
		goto n
	}
	if e&2 != 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ef&31 - 5
	switch cl {
	case 0, 5:
		aE = cl
		aF = q
		B = u
		goto l
	default:
	}
n:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	O = c + 4
d:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az == 0 {
		goto bc
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if eg&8220 != 0 {
		goto bd
	}
	co = az
be:
	cp = co
bf:
	aA = cp
	goto M
o:
	switch c {
	case 0:
		O = 18728596
		goto d
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if c&1 != 0 {
		goto bi
	}
	cm = 18730076
bj:
	O = cm
	goto d
bh:
	O = 18728592
	goto d
bg:
	O = 18728588
	goto d
bi:
	cm = 18728524
	goto bj
bc:
	cp = 0
	goto bf
bd:
	cn = az
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(cn+20)))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if eh&8220 != 0 {
		cn = be
		goto bk
	}
	co = be
	goto be
N:
	bf = 0
	ej = m.G1
	if ej == 2 {
		goto bl
	}
	bg = aA
	bh = 32
	aB = 18076992
	cr = bf
	cs = bf
bm:
	et = m.G1
	if et == 2 {
		goto bn
	}
	ct = bf
bo:
	eA = m.G1
	if eA == 0 {
		goto bp
	}
	bj = cr
	bk = cs
bq:
	eF = m.G1
	cv = 0
	if base.B2i32(eF == cv)|base.B2i32(ct == cv) != 0 {
		goto br
	}
	cw = aB
bs:
	eI = m.G1
	if eI == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eS = m.G1
	if eS == 1 {
		f = aA
		g = e
		h = c
		i = q
		j = u
		k = 0
		goto a
	}
	y = cx
	goto O
bl:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 20
	en = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	ep = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	er = *(*int32)(unsafe.Add(a, uint32(P)+12))
	es = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bg = eo
	bh = ep
	aB = eq
	cr = es
	cs = er
	goto bm
bu:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bj
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	cx = 0
	goto p
bn:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ct = ez
	goto bo
bp:
	eB = m.G0
	bi = eB - 16
	m.G0 = bi
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cu
	eC = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+328)))
	bj = eE
	bk = bi
	goto bq
br:
	m.StepsLeft = b - 1
	eG = Fn4368(m, bj, bg, bh, aB)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bu
	}
	cw = eG
	goto bs
bt:
	m.G0 = bk + 16
	cx = cw
	goto p
P:
	cy = y + 20
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if eU&1 == 0 {
		goto bv
	}
	aC = cy
bw:
	*(*int64)(unsafe.Add(a, uint32(aC))) = 1
	*(*int32)(unsafe.Add(a, uint32(aC+20))) = 2
	bl = aC + 28
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	cz = eW&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(cz)
	bm = bl
	R = cz
	goto Q
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(cy)))
	aC = eV
	goto bw
R:
	m.StepsLeft = b - 1
	eY = Fn8135(m, y, c)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eZ = m.G1
	if eZ == cA {
		f = bm
		g = e
		h = c
		i = y
		j = R
		k = cA
		goto a
	}
	S = eY
	goto S
T:
	m.StepsLeft = b - 1
	e1 = Fn8185(m, e, S)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		f = S
		g = e
		h = c
		i = y
		j = R
		k = 2
		goto a
	}
	aD = e1
	goto U
V:
	cB = e3
	goto W
X:
	m.StepsLeft = b - 1
	e5 = Fn8108(m, e)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		f = aE
		g = e
		h = c
		i = aF
		j = B
		k = 3
		goto a
	}
	T = e5
	goto Y
Z:
	U = aF
	goto aa
ab:
	switch U {
	case 0:
	default:
		aU = T
		aV = e
		l = c
		bS = U
		aW = B
		goto aI
	case 8:
		c1 = T
		n = c
		bH = U
		D = B
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	V = c + 4
e:
	e9 = *(*int32)(unsafe.Add(a, _consts[109]))
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = fa
	C = e9
	aH = L + 12
	goto ac
q:
	switch c {
	case 0:
		V = 18728596
		goto e
	default:
	case 2:
		goto bx
	case 6:
		goto by
	}
	if c&1 != 0 {
		goto bz
	}
	cC = 18730076
bA:
	V = cC
	goto e
by:
	V = 18728592
	goto e
bx:
	V = 18728588
	goto e
bz:
	cC = 18728524
	goto bA
ad:
	cD = 2
	fc = m.G1
	if fc == cD {
		goto bB
	}
	aI = aG
	bn = C
	bo = 1
	bp = aH
	bq = cD
bC:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto bD
	}
	cE = 0
bE:
	if base.B2i32(fm == 0)|base.B2i32(cE == 0) != 0 {
		goto bF
	}
	cG = aI
bG:
	fw = m.G1
	if fw == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fG = m.G1
	if fG == 1 {
		f = aG
		g = e
		h = c
		i = C
		j = aH
		k = 4
		goto a
	}
	r = cH
	goto ae
bB:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(W)))
	fi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aI = fh
	bn = fi
	bo = fj
	bp = fk
	bq = fl
	goto bC
bI:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = cF
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bq
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 20
	cH = 0
	goto r
bD:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cE = ft
	goto bE
bF:
	cF = 0
	m.StepsLeft = b - 1
	fu = Fn8528(m, aI, bn, bo, bp, bq, cF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bI
	}
	cG = fu
	goto bG
bH:
	cH = cG
	goto r
af:
	aJ = aG
	goto ag
ah:
	if aJ != 0 {
		bA = aJ
		bB = c
		bC = C
		goto at
	}
	if c == 0 {
		goto s
	}
	if c&3 != 0 {
		goto s
	}
	Y = c + 4
f:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK == 0 {
		goto bJ
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if fJ&8220 != 0 {
		goto bK
	}
	cK = aK
bL:
	cL = cK
bM:
	aL = cL
	goto ai
s:
	switch c {
	case 0:
		Y = 18728596
		goto f
	default:
	case 2:
		goto bN
	case 6:
		goto bO
	}
	if c&1 != 0 {
		goto bP
	}
	cI = 18730076
bQ:
	Y = cI
	goto f
bO:
	Y = 18728592
	goto f
bN:
	Y = 18728588
	goto f
bP:
	cI = 18728524
	goto bQ
bJ:
	cL = 0
	goto bM
bK:
	cJ = aK
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(cJ+20)))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if fK&8220 != 0 {
		cJ = br
		goto bR
	}
	cK = br
	goto bL
aj:
	bs = 0
	fM = m.G1
	if fM == 2 {
		goto bS
	}
	bt = aL
	bu = 32
	aM = 18076992
	cM = bs
	cN = bs
bT:
	fW = m.G1
	if fW == 2 {
		goto bU
	}
	cO = bs
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	bw = cM
	bx = cN
bX:
	f8 = m.G1
	cQ = 0
	if base.B2i32(f8 == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bY
	}
	cR = aM
bZ:
	gb = m.G1
	if gb == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gl = m.G1
	if gl == 1 {
		f = aL
		g = e
		h = c
		i = C
		j = r
		k = 5
		goto a
	}
	v = cS
	goto ak
bS:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 20
	fQ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	fS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bt = fR
	bu = fS
	aM = fT
	cM = fV
	cN = fU
	goto bT
b1:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bw
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 20
	cS = 0
	goto t
bU:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cO = f2
	goto bV
bW:
	f4 = m.G0
	bv = f4 - 16
	m.G0 = bv
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cP
	f5 = *(*int32)(unsafe.Add(a, uint32(cP+28)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+12)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+328)))
	bw = f7
	bx = bv
	goto bX
bY:
	m.StepsLeft = b - 1
	f9 = Fn4368(m, bw, bt, bu, aM)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto b1
	}
	cR = f9
	goto bZ
b0:
	m.G0 = bx + 16
	cS = cR
	goto t
al:
	cT = v + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if gn&1 == 0 {
		goto b2
	}
	aN = cT
b3:
	*(*int64)(unsafe.Add(a, uint32(aN))) = 1
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 2
	by = aN + 28
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	gr = gq&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(by))) = uint16(gr)
	bz = by
	goto am
b2:
	gp = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = gp
	goto b3
an:
	m.StepsLeft = b - 1
	gt = Fn8135(m, v, c)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		f = bz
		g = e
		h = c
		i = v
		j = r
		k = 6
		goto a
	}
	ab = gt
	goto ao
ap:
	m.StepsLeft = b - 1
	gw = Fn8185(m, r, ab)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = ab
		g = e
		h = c
		i = v
		j = r
		k = 7
		goto a
	}
	aO = gw
	goto aq
ar:
	cU = gy
	goto as
au:
	cV = 0
	gA = m.G1
	if gA == 2 {
		goto b4
	}
	bD = e
	cX = cV
b5:
	gH = m.G1
	if gH == 2 {
		goto b6
	}
	cY = cV
b7:
	gO = m.G1
	if gO == 0 {
		goto b8
	}
	bF = bD
	bG = cX
b9:
	gR = m.G1
	cZ = 0
	if base.B2i32(gR == cZ)|base.B2i32(cY == cZ) != 0 {
		goto ca
	}
cb:
	gT = m.G1
	if gT == 0 {
		goto cc
	}
cd:
	g3 = m.G1
	if g3 == 1 {
		f = bA
		g = e
		h = bB
		i = bC
		j = r
		k = 8
		goto a
	}
	goto av
b4:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(cW)))
	gG = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	bD = gF
	cX = gG
	goto b5
ce:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bF
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bG
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 8
	goto cd
b6:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cY = gN
	goto b7
b8:
	gP = m.G0
	bE = gP - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	gQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bF = gQ
	bG = bE
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn3887(m, bF, 16992783, bG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto ce
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if n == 0 {
		goto u
	}
	if n&3 != 0 {
		goto u
	}
	ac = n + 4
g:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aP == 0 {
		goto cf
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if g6&8220 != 0 {
		goto cg
	}
	c4 = aP
ch:
	c5 = c4
ci:
	aQ = c5
	goto az
u:
	switch n {
	case 0:
		ac = 18728596
		goto g
	default:
	case 2:
		goto cj
	case 6:
		goto ck
	}
	if n&1 != 0 {
		goto cl
	}
	c2 = 18730076
cm:
	ac = c2
	goto g
ck:
	ac = 18728592
	goto g
cj:
	ac = 18728588
	goto g
cl:
	c2 = 18728524
	goto cm
cf:
	c5 = 0
	goto ci
cg:
	c3 = aP
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c3+20)))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if g7&8220 != 0 {
		c3 = bI
		goto cn
	}
	c4 = bI
	goto ch
aA:
	bJ = 0
	g9 = m.G1
	if g9 == 2 {
		goto co
	}
	bK = aQ
	bL = 32
	aR = 18076992
	c6 = bJ
	c7 = bJ
cp:
	hj = m.G1
	if hj == 2 {
		goto cq
	}
	c8 = bJ
cr:
	hq = m.G1
	if hq == 0 {
		goto cs
	}
	bN = c6
	bO = c7
ct:
	hv = m.G1
	da = 0
	if base.B2i32(hv == da)|base.B2i32(c8 == da) != 0 {
		goto cu
	}
	db = aR
cv:
	hy = m.G1
	if hy == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hI = m.G1
	if hI == 1 {
		f = aQ
		g = e
		h = n
		i = bH
		j = D
		k = 9
		goto a
	}
	w = dc
	goto aB
co:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 20
	hd = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = *(*int32)(unsafe.Add(a, uint32(ad)))
	hf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bK = he
	bL = hf
	aR = hg
	c6 = hi
	c7 = hh
	goto cp
cx:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = 0
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bN
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 20
	dc = 0
	goto v
cq:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	c8 = hp
	goto cr
cs:
	hr = m.G0
	bM = hr - 16
	m.G0 = bM
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = c9
	hs = *(*int32)(unsafe.Add(a, uint32(c9+28)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+12)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht+328)))
	bN = hu
	bO = bM
	goto ct
cu:
	m.StepsLeft = b - 1
	hw = Fn4368(m, bN, bK, bL, aR)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		goto cx
	}
	db = hw
	goto cv
cw:
	m.G0 = bO + 16
	dc = db
	goto v
aC:
	dd = w + 20
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if hK&1 == 0 {
		goto cy
	}
	aS = dd
cz:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 1
	*(*int32)(unsafe.Add(a, uint32(aS+20))) = 2
	bP = aS + 28
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	de = hM&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bP))) = uint16(de)
	bQ = bP
	af = de
	goto aD
cy:
	hL = *(*int32)(unsafe.Add(a, uint32(dd)))
	aS = hL
	goto cz
aE:
	m.StepsLeft = b - 1
	hO = Fn8135(m, w, n)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		f = bQ
		g = w
		h = n
		i = af
		j = D
		k = 10
		goto a
	}
	aT = hO
	goto aF
aG:
	m.StepsLeft = b - 1
	hR = Fn8106(m, aT)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		f = aT
		g = w
		h = n
		i = af
		j = D
		k = 11
		goto a
	}
	bR = hR
	goto aH
aJ:
	m.StepsLeft = b - 1
	hV = Fn8110(m, aU)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		f = aU
		g = aV
		h = l
		i = bS
		j = aW
		k = 12
		goto a
	}
	x = hV
	goto aK
aL:
	if l == 0 {
		goto w
	}
	if l&3 != 0 {
		goto w
	}
	ag = l + 4
h:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aX == 0 {
		goto cA
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if hY&8220 != 0 {
		goto cB
	}
	dh = aX
cC:
	di = dh
cD:
	aY = di
	goto aM
w:
	switch l {
	case 0:
		ag = 18728596
		goto h
	default:
	case 2:
		goto cE
	case 6:
		goto cF
	}
	if l&1 != 0 {
		goto cG
	}
	df = 18730076
cH:
	ag = df
	goto h
cF:
	ag = 18728592
	goto h
cE:
	ag = 18728588
	goto h
cG:
	df = 18728524
	goto cH
cA:
	di = 0
	goto cD
cB:
	dg = aX
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(dg+20)))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	if hZ&8220 != 0 {
		dg = bT
		goto cI
	}
	dh = bT
	goto cC
aN:
	bU = 0
	h1 = m.G1
	if h1 == 2 {
		goto cJ
	}
	bV = aY
	bW = 32
	aZ = 18076992
	dj = bU
	dk = bU
cK:
	ib = m.G1
	if ib == 2 {
		goto cL
	}
	dl = bU
cM:
	ij = m.G1
	if ij == 0 {
		goto cN
	}
	bY = dj
	bZ = dk
cO:
	io = m.G1
	dn = 0
	if base.B2i32(io == dn)|base.B2i32(dl == dn) != 0 {
		goto cP
	}
	do = aZ
cQ:
	ir = m.G1
	if ir == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iB = m.G1
	if iB == 1 {
		f = aY
		g = aV
		h = l
		i = x
		j = aW
		k = 13
		goto a
	}
	s = dp
	goto aO
cJ:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 20
	h5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(h5)))
	h6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bV = h6
	bW = h7
	aZ = h8
	dj = ia
	dk = h9
	goto cK
cS:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bY
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 20
	dp = 0
	goto x
cL:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	dl = ii
	goto cM
cN:
	ik = m.G0
	bX = ik - 16
	m.G0 = bX
	dm = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dm
	il = *(*int32)(unsafe.Add(a, uint32(dm+28)))
	im = *(*int32)(unsafe.Add(a, uint32(il+12)))
	in = *(*int32)(unsafe.Add(a, uint32(im+328)))
	bY = in
	bZ = bX
	goto cO
cP:
	m.StepsLeft = b - 1
	ip = Fn4368(m, bY, bV, bW, aZ)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto cS
	}
	do = ip
	goto cQ
cR:
	m.G0 = bZ + 16
	dp = do
	goto x
aP:
	dq = s + 20
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if iD&1 == 0 {
		goto cT
	}
	a0 = dq
cU:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 1
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = 2
	b0 = a0 + 28
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	dr = iF&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(dr)
	b1 = b0
	E = dr
	goto aQ
cT:
	iE = *(*int32)(unsafe.Add(a, uint32(dq)))
	a0 = iE
	goto cU
aR:
	m.StepsLeft = b - 1
	iH = Fn8135(m, s, l)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		f = b1
		g = s
		h = l
		i = x
		j = E
		k = 14
		goto a
	}
	a1 = iH
	goto aS
aT:
	ds = 0
	iK = m.G1
	if iK == 2 {
		goto cV
	}
	p = a1
	a2 = x
	b3 = ds
cW:
	iS = m.G1
	if iS == 2 {
		goto cX
	}
	F = ds
cY:
	iZ = m.G1
	dt = 0
	if base.B2i32(iZ == dt)|base.B2i32(F == dt) != 0 {
		goto cZ
	}
	t = a2
c0:
	i2 = m.G1
	if i2 != 0 {
		goto c1
	}
	aj = base.B2i32(p == 0)
c2:
	i3 = m.G1
	if i3 == 0 {
		goto c3
	}
	ak = aj
c4:
	i4 = m.G1
	if ak != 0 {
		goto c5
	}
	du = 1
c6:
	if du != 0 {
		goto c7
	}
c8:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(F == 2) != 0 {
		goto c9
	}
	al = ak
da:
	ja = m.G1
	if ja == 0 {
		goto db
	}
	a3 = al
dc:
	jd = m.G1
	if jd == 0 {
		goto dd
	}
de:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(F == 3) != 0 {
		goto df
	}
j:
	jg = m.G1
	if jg == 0 {
		goto dg
	}
	a4 = a3
k:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(F == 4) != 0 {
		goto dh
	}
di:
	jj = m.G1
	if jj == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jt = m.G1
	if jt == 1 {
		f = a1
		g = s
		h = l
		i = x
		j = E
		k = 15
		goto a
	}
	a5 = dx
	goto aU
cV:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(b2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	p = iP
	a2 = iR
	b3 = iQ
	goto cW
b:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = ao
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = p
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = an
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 12
	dx = 0
	goto y
cX:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	F = iY
	goto cY
cZ:
	m.StepsLeft = b - 1
	i0 = Fn8117(m, a2)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		am = a2
		an = b3
		ao = 0
		goto b
	}
	t = i0
	goto c0
c1:
	aj = b3
	goto c2
c3:
	if aj != 0 {
		a4 = aj
		goto k
	}
	if p&3 != 0 {
		a4 = aj
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b4&2048 != 0 {
		a4 = b4
		goto k
	}
	ak = base.B2i32(b4&16415 != 16389)
	goto c4
c5:
	du = i4
	goto c6
c7:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(F == 1) != 0 {
		goto dk
	}
dl:
	goto c8
dk:
	m.StepsLeft = b - 1
	Fn7454(m, p)
	a = m.M
	b = m.StepsLeft
	dv = 1
	i6 = m.G1
	if i6 == dv {
		am = t
		an = ak
		ao = dv
		goto b
	}
	goto dl
c9:
	m.StepsLeft = b - 1
	i8 = Fn8105(m, p)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		am = t
		an = ak
		ao = 2
		goto b
	}
	al = i8
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(al+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(al+16))) = t
	dw = al + 28
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	jc = jb&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(jc)
	a3 = base.B2i32(t == 0)
	goto dc
dd:
	if a3 != 0 {
		goto j
	}
	if t&3 != 0 {
		goto j
	}
	goto de
df:
	m.StepsLeft = b - 1
	Fn4361(m, p, t)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		am = t
		an = a3
		ao = 3
		goto b
	}
	goto j
dg:
	dx = p
	goto y
dh:
	m.StepsLeft = b - 1
	Fn3997(m, p)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		am = t
		an = a4
		ao = 4
		goto b
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	jv = Fn8123(m, a5)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		f = a5
		g = s
		h = l
		i = x
		j = E
		k = 16
		goto a
	}
	b6 = jv
	goto aW
aX:
	if o == 0 {
		goto z
	}
	if o&3 != 0 {
		goto z
	}
	ap = o + 4
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a8 == 0 {
		goto dm
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if jz&8220 != 0 {
		goto dn
	}
	dA = a8
do:
	dB = dA
dp:
	a9 = dB
	goto aY
z:
	switch o {
	case 0:
		ap = 18728596
		goto i
	default:
	case 2:
		goto dq
	case 6:
		goto dr
	}
	if o&1 != 0 {
		goto ds
	}
	dy = 18730076
dt:
	ap = dy
	goto i
dr:
	ap = 18728592
	goto i
dq:
	ap = 18728588
	goto i
ds:
	dy = 18728524
	goto dt
dm:
	dB = 0
	goto dp
dn:
	dz = a8
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(dz+20)))
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if jA&8220 != 0 {
		dz = b8
		goto du
	}
	dA = b8
	goto do
aZ:
	b9 = 0
	jC = m.G1
	if jC == 2 {
		goto dv
	}
	ca = a9
	cb = 32
	ba = 18076992
	dC = b9
	dD = b9
dw:
	jM = m.G1
	if jM == 2 {
		goto dx
	}
	dE = b9
dy:
	jT = m.G1
	if jT == 0 {
		goto dz
	}
	cd = dC
	ce = dD
dA:
	jY = m.G1
	dG = 0
	if base.B2i32(jY == dG)|base.B2i32(dE == dG) != 0 {
		goto dB
	}
	dH = ba
dC:
	j1 = m.G1
	if j1 == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kb = m.G1
	if kb == 1 {
		f = a9
		g = a6
		h = o
		i = a7
		j = G
		k = 17
		goto a
	}
	z = dI
	goto a0
dv:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 20
	jG = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(aq)))
	jI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ca = jH
	cb = jI
	ba = jJ
	dC = jL
	dD = jK
	goto dw
dE:
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 4
	j7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = cd
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 20
	dI = 0
	goto A
dx:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	dE = jS
	goto dy
dz:
	jU = m.G0
	cc = jU - 16
	m.G0 = cc
	dF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = dF
	jV = *(*int32)(unsafe.Add(a, uint32(dF+28)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+12)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+328)))
	cd = jX
	ce = cc
	goto dA
dB:
	m.StepsLeft = b - 1
	jZ = Fn4368(m, cd, ca, cb, ba)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		goto dE
	}
	dH = jZ
	goto dC
dD:
	m.G0 = ce + 16
	dI = dH
	goto A
a1:
	dJ = z + 20
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if kd&1 == 0 {
		goto dF
	}
	bb = dJ
dG:
	*(*int64)(unsafe.Add(a, uint32(bb))) = 1
	*(*int32)(unsafe.Add(a, uint32(bb+20))) = 2
	cf = bb + 28
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	dK = kf&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(cf))) = uint16(dK)
	cg = cf
	bc = dK
	goto a2
dF:
	ke = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bb = ke
	goto dG
a3:
	m.StepsLeft = b - 1
	kh = Fn8135(m, z, o)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		f = cg
		g = z
		h = o
		i = bc
		j = G
		k = 18
		goto a
	}
	bd = kh
	goto a4
a5:
	m.StepsLeft = b - 1
	kk = Fn8124(m, bd)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		f = bd
		g = z
		h = o
		i = bc
		j = G
		k = 19
		goto a
	}
	dL = kk
	goto a6
a7:
	m.G0 = L + 16
	m.StepsLeft = b
	return H
a9:
	dQ = 1
	m.StepsLeft = b - 1
	Fn8492(m, ch, 0, dQ)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == dQ {
		f = ch
		g = dM
		h = dN
		i = dO
		j = dP
		k = 20
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, dy, dz, dA, dB, dC, h, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, e, f, Q, g, c, b3, aI, b4, b5, af, X, K, dP int32
	var dQ, dR, dS, dT, dU, dV, l, dW, dX, b6, aJ, d, dY, ag, L, dZ int32
	var aK, b7, d0, o, N, d1, Y, b8, O, ah, b9, ca, cb, cc, ai, aL int32
	var aj, cd, ce, cf, aM, aN, cg, ak, Z, aa, ch, aO, d2, ci, ab, R int32
	var p, k, q, n, r, d3, cj, d4, d5, aP, d6, d7, al, S, d8, ac int32
	var d9, ea, eb, ec, ed, t, ee, ef, eg, eh, ei, ej, ek, el, ad, am int32
	var an, aQ, ck, cl, cm, cn, em, en, eo, ep, eq, er, es, co, et, aR int32
	var cp, eu, ev, ew, ex, ey, ao, ap, aS, aT, aU, aV, ez, cq, eA, eB int32
	var aW, eC, aX, aY, eD, cr, eE, eF, eG, eH, eI, eJ, u, eK, eL, eM int32
	var cs, eN, eO, ct, aq, eP, aZ, eQ, eR, eS, a0, ar, cu, eT, a1, v int32
	var a2, cv, cw, as, ae, at, cx, cy, eU, cz, cA, a3, cB, a4, cC, cD int32
	var cE, cF, eV, au, av, a5, cG, a6, cH, cI, a7, a8, a9, ba, bb, aw int32
	var bc, bd, be, eW, bf, bg, bh, bi, bj, bk, bl, bm, bn, eX, cJ, eY int32
	var eZ, e0, e1, e2, e3, e4, cK, e5, e6, e7, e8, e9, fa, fb, cL, fc int32
	var fd, T, bo, fe, cM, ff, fg, fh, fi, fj, fk, fl, fm, cN, fn, fo int32
	var fp, fq, fr, fs, ft, ax, ay, az, aA, aB, aC, aD, aE, aF, fu, cO int32
	var fv, fw, fx, fy, fz, fA, fB, cP, fC, fD, fE, fF, fG, fH, fI, cQ int32
	var fJ, fK, bp, fL, cR, cS, fM, fN, fO, fP, fQ, fR, fS, fT, cT, fU int32
	var fV, fW, fX, fY, fZ, f0, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, f1, cU, f2, f3, f4, f5, f6, f7, f8, cV, f9, ga, gb int32
	var gc, gd, ge, gf, cW, gg, gh, U, bD, gi, cX, gj, gk, gl, gm, gn int32
	var gp, gq, gr, cY, gs, gt, gu, gv, gw, gx, gy, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, gz, cZ, gA, gB, gC, gD, gE, gF int32
	var gG, c0, gH, gI, gJ, gK, gL, gM, gN, c1, gO, gP, V, bR, gQ, c2 int32
	var gR, gS, gT, gU, gV, gW, gX, gY, c3, gZ, g0, g1, g2, g3, g4, g5 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, g6, dh, g7 int32
	var g8, g9, ha, hb, hc, hd, di, he, hf, hg, hh, hi, hj, hk, dj, hl int32
	var hm, W, bS, hn, dk, ho, hp, hq, hr, hs, ht, hu, hv, dl, hw, hx int32
	var hy, hz, hA, hB, hC, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, hD, hE, hF, hG, hH, hI, i, hJ, hK, hL int32
	var hM, bT, dm, bU, P, dn, do, dp, dq, hN, dr, ds, bV, dt, s, hO int64
	var hP, bW, du, hQ, hR, hS, bX, dv, hT, hU, hV, bY, dw, hW, hX, aG int64
	var bZ, b0, aH, b1, b2, dx, J int64
	_, _, _, _, _ = ff, fM, gj, gR, ho
	j = 0
	dy = m.G1
	if dy == 2 {
		goto g
	}
	e = l0
	f = l1
	Q = l2
	g = l3
	c = l4
	b3 = j
	aI = j
	b4 = j
	b5 = j
	af = j
	X = j
	K = j
	bT = 0
h:
	dP = m.G1
	if dP == 2 {
		goto i
	}
	l = j
j:
	dW = m.G1
	if dW == 0 {
		goto k
	}
	aJ = b3
	d = b5
l:
	dY = m.G1
	if dY == 0 {
		goto m
	}
	ab = Q
	R = aJ
	p = aI
	k = b4
	q = af
	n = X
	r = K
	s = bT
n:
	d3 = m.G1
	cj = 0
	if base.B2i32(d3 == cj)|base.B2i32(l == cj) != 0 {
		goto o
	}
p:
	d5 = m.G1
	if d5 == 0 {
		goto q
	}
	al = ab
	S = R
r:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	eO = m.G1
	if eO == 0 {
		goto u
	}
	aZ = al
v:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	eS = m.G1
	if eS == 0 {
		goto y
	}
z:
	a7 = f
	a8 = aZ
	a9 = g
	ba = S
	bb = p
	aw = k
	bc = q
	bd = n
	be = r
	bZ = s
c:
	eW = m.G1
	if eW == 0 {
		goto A
	}
	bf = a7
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = aw
	bl = bc
	bm = bd
	bn = be
	b0 = bZ
B:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
D:
	ft = m.G1
	if ft == 0 {
		goto E
	}
	ax = bf
	ay = bg
	az = bh
	aA = bi
	aB = bj
	aC = bk
	aD = bl
	aE = bm
	aF = bn
	aH = b0
d:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
G:
	f0 = m.G1
	if f0 == 0 {
		goto H
	}
	bq = e
	br = ax
	bs = ay
	bt = az
	bu = c
	bv = aA
	bw = aB
	bx = aC
	by = d
	bz = l
	bA = aD
	bB = aE
	bC = aF
	b1 = aH
I:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bz == 5) != 0 {
		goto J
	}
K:
	gy = m.G1
	if gy == 0 {
		goto L
	}
	bE = bq
	bF = br
	bG = bs
	bH = bt
	bI = bu
	bJ = bv
	bK = bw
	bL = bx
	bM = by
	bN = bz
	bO = bA
	bP = bB
	bQ = bC
	b2 = b1
M:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(bN == 6) != 0 {
		goto N
	}
O:
	g5 = m.G1
	if g5 == 0 {
		goto P
	}
	c4 = bE
	c5 = bF
	c6 = bG
	c7 = bH
	c8 = bI
	c9 = bJ
	da = bK
	db = bL
	dc = bM
	dd = bN
	de = bO
	df = bP
	dg = bQ
	dx = b2
Q:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(dd == 7) != 0 {
		goto R
	}
S:
	hC = m.G1
	if hC == 0 {
		goto T
	}
	m.StepsLeft = b
	return
g:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 56
	dC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(h)+32))
	hM = *(*int64)(unsafe.Add(a, uint32(h)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dN = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = dD
	f = dO
	Q = dE
	g = dF
	c = dG
	b3 = dH
	aI = dI
	b4 = dJ
	b5 = dK
	af = dL
	X = dM
	K = dN
	bT = hM
	goto h
a:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = I
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = H
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 56
	m.StepsLeft = b
	return
i:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	l = dV
	goto j
k:
	dX = m.G0
	b6 = dX - 16
	m.G0 = b6
	aJ = base.B2i32(Q == 0)
	d = b6
	goto l
m:
	if aJ == 0 {
		goto U
	}
	b7 = aI
	do = bT
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	b8 = b7
	O = d0
	dp = do
W:
	ah = Y << 2
	*(*int32)(unsafe.Add(a, uint32(c))) = O + ah
	if ah != 0 {
		goto X
	}
Y:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if Y == b9 {
		a7 = f
		a8 = ah
		a9 = g
		ba = Y
		bb = b8
		aw = O
		bc = af
		bd = X
		be = K
		bZ = dp
		goto c
	}
	ca = 4
	cb = O - ca
	cc = *(*int32)(unsafe.Add(a, uint32(e+ca)))
	ai = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = ai << 2
	aj = cb + aL
	cd = ai
	dq = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	dr = hN | dq<<32
	ds = 1000000000
	bV = base.I64_div_u_s(dr, ds)
	*(*uint32)(unsafe.Add(a, uint32(aj))) = uint32(bV)
	dt = dr - bV*ds
	ce = cd - 1
	if ce != 0 {
		aj = aj - 4
		cd = ce
		dq = dt
		goto aa
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aL+O-4)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
	*(*uint32)(unsafe.Add(a, uint32(cc+aM<<2))) = uint32(dt)
	aN = ai - base.B2i32(cf == 0)
	if aN != 0 {
		ai = aN
		goto Z
	}
	a7 = aL
	a8 = cf
	a9 = cb
	ba = aN
	bb = aM
	aw = O
	bc = cc
	bd = X
	be = K
	bZ = bV
	goto c
ab:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	ak = 63 - base.I32_wrap_i64(base.I64_clz(bU))
	Z = int32(1) << (uint(ak) % 32)
	aa = cg - int32(int64(Z)+int64(L))
	if 4009158167 <= uint32(aa) {
		ax = f
		ay = aa
		az = g
		aA = N
		aB = L
		aC = o
		aD = Z
		aE = ak
		aF = K
		aH = P
		goto d
	}
	ch = 2
	aO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aa)*1097)>>10)) + ch
	d2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((d2-o)>>(uint(ch)%32)) < uint32(aO) {
		bq = e
		br = f
		bs = aa
		bt = g
		bu = c
		bv = N
		bw = aO
		bx = o
		by = d
		bz = l
		bA = Z
		bB = ak
		bC = K
		b1 = P
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	ci = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = o + aO<<(uint(ci)%32)
	ab = aa
	R = N
	p = Z<<(uint(ci)%32) + f
	k = o
	q = Z
	n = ak
	r = d + 8
	s = P
	goto n
ac:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	N = 0 - L
	if 8 < uint32(N) {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((d1-o)>>2) < uint32(N) {
		bf = f
		bg = ag
		bh = g
		bi = N
		bj = L
		bk = o
		bl = af
		bm = X
		bn = K
		b0 = P
		goto B
	}
	Y = N
	b8 = L
	O = o
	dp = P
	goto W
U:
	dm = base.I64_extend_i32_u(Q)
	ag = Q<<2 + f - 4
	L = 0 - Q
	bU = dm - 1
	P = dm * 1097
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dZ != 0 {
		goto ac
	}
	dn = P - 1097
	aK = L + 1
	if aK != 0 {
		ag = ag - 4
		L = aK
		bU = bU - 1
		P = dn
		goto ad
	}
	b7 = aK
	do = dn
	goto V
X:
	base.MemoryCopy(m, O, f, ah)
	goto Y
o:
	m.StepsLeft = b - 1
	Fn9243(m, r, p, ab, g, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		w = e
		x = f
		y = ab
		z = g
		A = c
		B = R
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = 0
		goto a
	}
	goto p
q:
	if 4009158167 <= uint32(R) {
		ax = f
		ay = ab
		az = g
		aA = R
		aB = p
		aC = k
		aD = q
		aE = n
		aF = r
		aH = s
		goto d
	}
	aP = g + n<<3
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(s)>>10))+2) < uint32(d6+d7) {
		bE = e
		bF = f
		bG = aP
		bH = g
		bI = c
		bJ = R
		bK = p
		bL = k
		bM = d
		bN = l
		bO = q
		bP = n
		bQ = r
		b2 = s
		goto M
	}
	al = aP
	S = d + 8
	goto r
s:
	ac = 0
	d9 = m.G1
	if d9 == 2 {
		goto ae
	}
	ad = e
	am = S
	an = al
	aQ = c
	ck = ac
	cl = ac
	cm = ac
	cn = ac
af:
	em = m.G1
	if em == 2 {
		goto ag
	}
	co = ac
ah:
	et = m.G1
	if et == 0 {
		goto ai
	}
	ao = am
	ap = an
	aS = ck
	aT = cl
	aU = cm
	aV = cn
aj:
	ez = m.G1
	cq = 0
	if base.B2i32(ez == cq)|base.B2i32(co == cq) != 0 {
		goto ak
	}
al:
	eB = m.G1
	if eB == 0 {
		goto am
	}
b:
	cs = 1
	eN = m.G1
	if eN == cs {
		w = e
		x = f
		y = al
		z = g
		A = c
		B = S
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = cs
		goto a
	}
	goto t
ae:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 32
	ed = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	ef = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(t)+24))
	el = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ad = ee
	am = ef
	an = eg
	aQ = eh
	ck = el
	cl = ei
	cm = ej
	cn = ek
	goto af
an:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aS
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	goto b
ag:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	co = es
	goto ah
ai:
	aR = 4
	cp = ad + aR
	eu = *(*int32)(unsafe.Add(a, uint32(cp)))
	ev = *(*int32)(unsafe.Add(a, uint32(am+aR)))
	ew = *(*int32)(unsafe.Add(a, uint32(an+aR)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	ey = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = ey
	ap = ex
	aS = ew
	aT = cp
	aU = eu
	aV = ev
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn9235(m, aU, aV, ao, aS, ap, aQ)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto an
	}
	goto al
am:
	aW = ao + ap
	if aW != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto b
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(aT)))
	aX = aW
	aY = eC + aW<<2 - 4
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eD != 0 {
		goto ar
	}
	cr = aX - 1
	if cr != 0 {
		aX = cr
		aY = aY - 4
		goto aq
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ct = 2
	aq = base.I32_wrap_i64(int64(uint64(int64(1097)<<(uint(base.I64_extend_i32_u(n))%64))>>10)) + ct
	eP = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32((eP-k)>>(uint(ct)%32)) < uint32(aq) {
		c4 = e
		c5 = f
		c6 = aq
		c7 = g
		c8 = c
		c9 = S
		da = p
		db = k
		dc = d
		dd = l
		de = q
		df = n
		dg = r
		dx = s
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = k + aq<<2
	aZ = aq
	goto v
w:
	m.StepsLeft = b - 1
	Fn9243(m, d, f, q, g, c)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		w = e
		x = f
		y = aZ
		z = g
		A = c
		B = S
		C = p
		D = k
		E = d
		F = q
		G = n
		H = r
		J = s
		I = 2
		goto a
	}
	goto x
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ar) < uint32(a0) {
		goto as
	}
	v = a0
	a2 = ar
at:
	if v == 0 {
		goto e
	}
	cv = 4
	cw = *(*int32)(unsafe.Add(a, uint32(d+cv)))
	as = *(*int32)(unsafe.Add(a, uint32(e+cv)))
	if v != 1 {
		goto au
	}
	cC = j
	cD = j
av:
	cE = cD << 2
	cF = as + cE
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(cE+cw))))
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(cF))))
	bY = hU + (hV + base.I64_extend_i32_u(cC))
	eV = base.B2i32(999999999 < uint64(bY))
	if 999999999 < uint64(bY) {
		goto aw
	}
	dw = 0
ax:
	hW = dw + bY
	*(*uint32)(unsafe.Add(a, uint32(cF))) = uint32(hW)
	au = eV
ay:
	if uint32(a2) <= uint32(v) {
		a6 = au
		goto f
	}
	if au == 0 {
		a6 = au
		goto f
	}
	av = as + v<<2
	a5 = v + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	aG = hX + 1
	if aG != 1000000000 {
		goto aA
	}
	cG = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(av))) = cG
	if aG != 1000000000 {
		goto aC
	}
	if uint32(a5) < uint32(a2) {
		av = av + 4
		a5 = a5 + 1
		goto az
	}
aC:
	a6 = base.B2i32(aG == 1000000000)
f:
	if a6 == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH + cI
	*(*int32)(unsafe.Add(a, uint32(as+cH<<2))) = cI
e:
	goto z
as:
	cu = (a0 - ar) << 2
	if cu != 0 {
		goto aD
	}
aE:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	v = a1
	a2 = a1
	goto at
aD:
	eT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	base.MemoryFill(m, eT+ar<<2, int32(0), cu)
	goto aE
au:
	ae = as
	at = cw
	cx = j
	cy = j
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	bW = hO + (hP + base.I64_extend_i32_u(cx))
	eU = base.B2i32(999999999 < uint64(bW))
	if 999999999 < uint64(bW) {
		goto aG
	}
	du = 0
aH:
	hQ = du + bW
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(hQ)
	cz = 4
	cA = ae + cz
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(at+cz))))
	hS = int64(*(*uint32)(unsafe.Add(a, uint32(cA))))
	bX = hR + (hS + base.I64_extend_i32_u(eU))
	a3 = base.B2i32(999999999 < uint64(bX))
	if 999999999 < uint64(bX) {
		goto aI
	}
	dv = 0
aJ:
	hT = dv + bX
	*(*uint32)(unsafe.Add(a, uint32(cA))) = uint32(hT)
	cB = 8
	a4 = cy + 2
	if v&-2 != a4 {
		ae = ae + cB
		at = at + cB
		cx = a3
		cy = a4
		goto aF
	}
	if v&1 == 0 {
		au = a3
		goto ay
	}
	cC = a3
	cD = a4
	goto av
aG:
	du = 3294967296
	goto aH
aI:
	dv = 3294967296
	goto aJ
aw:
	dw = 3294967296
	goto ax
aA:
	cG = base.I32_wrap_i64(aG)
	goto aB
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	m.G0 = d + 16
	m.StepsLeft = b
	return
C:
	cJ = 0
	eY = m.G1
	if eY == 2 {
		goto aK
	}
	cK = cJ
aL:
	e5 = m.G1
	if e5 == 2 {
		goto aM
	}
	cL = cJ
aN:
	fc = m.G1
	if fc == 0 {
		goto aO
	}
	bo = cK
aP:
	fe = m.G1
	cM = 0
	if base.B2i32(fe == cM)|base.B2i32(cL == cM) != 0 {
		goto aQ
	}
aR:
	fh = m.G1
	if fh == 0 {
		goto aS
	}
aT:
	fs = m.G1
	if fs == 1 {
		w = e
		x = bf
		y = bg
		z = bh
		A = c
		B = bi
		C = bj
		D = bk
		E = d
		F = bl
		G = bm
		H = bn
		J = b0
		I = 3
		goto a
	}
	goto D
aK:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cK = e4
	goto aL
aU:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + cN
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = bo
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + cN
	goto aT
aM:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cL = fb
	goto aN
aO:
	fd = m.G0
	T = fd - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(T))) = 16788747
	bo = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	ff = Fn9710(m, 18698112, 17008085, bo)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cO = 0
	fv = m.G1
	if fv == 2 {
		goto aV
	}
	cP = cO
aW:
	fC = m.G1
	if fC == 2 {
		goto aX
	}
	cQ = cO
aY:
	fJ = m.G1
	if fJ == 0 {
		goto aZ
	}
	bp = cP
a0:
	fL = m.G1
	cR = 0
	if base.B2i32(fL == cR)|base.B2i32(cQ == cR) != 0 {
		goto a1
	}
a2:
	fO = m.G1
	if fO == 0 {
		goto a3
	}
a4:
	fZ = m.G1
	if fZ == 1 {
		w = e
		x = ax
		y = ay
		z = az
		A = c
		B = aA
		C = aB
		D = aC
		E = d
		F = aD
		G = aE
		H = aF
		J = aH
		I = 4
		goto a
	}
	goto G
aV:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cP = fB
	goto aW
a5:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	cT = 4
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + cT
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = bp
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + cT
	goto a4
aX:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	cQ = fI
	goto aY
aZ:
	fK = *(*int32)(unsafe.Add(a, _consts[110]))
	bp = fK
	goto a0
a1:
	cS = 1
	m.StepsLeft = b - 1
	fM = Fn9715(m, 16999327, 33, cS, bp)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cS {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cU = 0
	f2 = m.G1
	if f2 == 2 {
		goto a6
	}
	cV = cU
a7:
	f9 = m.G1
	if f9 == 2 {
		goto a8
	}
	cW = cU
a9:
	gg = m.G1
	if gg == 0 {
		goto ba
	}
	bD = cV
bb:
	gi = m.G1
	cX = 0
	if base.B2i32(gi == cX)|base.B2i32(cW == cX) != 0 {
		goto bc
	}
bd:
	gl = m.G1
	if gl == 0 {
		goto be
	}
bf:
	gx = m.G1
	if gx == 1 {
		w = bq
		x = br
		y = bs
		z = bt
		A = bu
		B = bv
		C = bw
		D = bx
		E = by
		F = bA
		G = bB
		H = bC
		J = b1
		I = 5
		goto a
	}
	goto K
a6:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cV = f8
	goto a7
bg:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + cY
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bD
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + cY
	goto bf
a8:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cW = gf
	goto a9
ba:
	gh = m.G0
	U = gh - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(U))) = 16788747
	bD = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gj = Fn9710(m, 18698112, 17008085, bD)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cZ = 0
	gA = m.G1
	if gA == 2 {
		goto bh
	}
	c0 = cZ
bi:
	gH = m.G1
	if gH == 2 {
		goto bj
	}
	c1 = cZ
bk:
	gO = m.G1
	if gO == 0 {
		goto bl
	}
	bR = c0
bm:
	gQ = m.G1
	c2 = 0
	if base.B2i32(gQ == c2)|base.B2i32(c1 == c2) != 0 {
		goto bn
	}
bo:
	gT = m.G1
	if gT == 0 {
		goto bp
	}
bq:
	g4 = m.G1
	if g4 == 1 {
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		B = bJ
		C = bK
		D = bL
		E = bM
		F = bO
		G = bP
		H = bQ
		J = b2
		I = 6
		goto a
	}
	goto O
bh:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c0 = gG
	goto bi
br:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	c3 = 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + c3
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = bR
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + c3
	goto bq
bj:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	c1 = gN
	goto bk
bl:
	gP = m.G0
	V = gP - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 542
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16787704
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16906772
	*(*int32)(unsafe.Add(a, uint32(V))) = 16962472
	bR = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gR = Fn9710(m, 18698112, 17008085, bR)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto br
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dh = 0
	g7 = m.G1
	if g7 == 2 {
		goto bs
	}
	di = dh
bt:
	he = m.G1
	if he == 2 {
		goto bu
	}
	dj = dh
bv:
	hl = m.G1
	if hl == 0 {
		goto bw
	}
	bS = di
bx:
	hn = m.G1
	dk = 0
	if base.B2i32(hn == dk)|base.B2i32(dj == dk) != 0 {
		goto by
	}
bz:
	hq = m.G1
	if hq == 0 {
		goto bA
	}
bB:
	hB = m.G1
	if hB == 1 {
		w = c4
		x = c5
		y = c6
		z = c7
		A = c8
		B = c9
		C = da
		D = db
		E = dc
		F = de
		G = df
		H = dg
		J = dx
		I = 7
		goto a
	}
	goto S
bs:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	di = hd
	goto bt
bC:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + dl
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bS
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + dl
	goto bB
bu:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dj = hk
	goto bv
bw:
	hm = m.G0
	W = hm - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16881537
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16857150
	*(*int32)(unsafe.Add(a, uint32(W))) = 16788747
	bS = W
	goto bx
by:
	m.StepsLeft = b - 1
	ho = Fn9710(m, 18698112, 17008085, bS)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto bC
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
