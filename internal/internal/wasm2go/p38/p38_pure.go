package p38

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p28"
	"math"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, ik, il, im, in, io, U, ip, iq, ir, is, it, iu, a9, aG, cN int32
	var bH, bI, bJ, iv, iw, ix, iy, iz, iA, iB, ap, iC, iD, V, bK, ba int32
	var b, iE, cO, cP, ag, ah, ai, iF, n, o, d, I, J, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var p, K, iG, c9, da, aq, aH, iH, q, r, e, L, N, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var s, W, t, C, f, O, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, iI, dM, dN, dO, dP, u, aI, ar int32
	var as, at, iJ, dQ, bL, iK, dR, bb, bc, iL, dS, iM, iN, bM, iO, dT int32
	var dU, bd, dV, iP, dW, dX, dY, iQ, dZ, d0, d1, bN, bO, iR, iS, iT int32
	var iU, d2, d3, d4, d5, d6, d7, d8, iV, v, D, g, P, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, iW int32
	var er, es, et, eu, w, aJ, au, av, aw, iX, ev, bP, iY, ew, be, bf int32
	var iZ, i0, ex, i1, bQ, i2, ey, ez, bg, eA, i3, eB, eC, eD, i4, eE int32
	var eF, eG, bR, bS, i5, i6, i7, i8, eH, eI, eJ, eK, bT, bU, bV, i9 int32
	var x, y, h, Q, R, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, z, X, e4, bW, bX, bY, bZ, ja int32
	var A, E, i, S, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, jb, jc, jd, B, F, j, T, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, je int32
	var jf, jg, jh, ji, aK, b0, aL, fF, fG, fH, ax, ay, aj, ak, al, jj int32
	var bh, fI, fJ, fK, fL, b1, b2, aM, b3, aN, jk, jl, jm, fM, jn, jo int32
	var fN, bi, aO, aP, jp, jq, jr, js, jt, ju, az, jv, jw, jx, jy, jz int32
	var jA, fO, aA, l, b4, fP, aB, jB, jC, jD, jE, jF, jG, jH, bj, jI int32
	var jJ, bk, bl, fQ, jK, jL, fR, b5, jM, jN, jO, bm, aQ, aR, bn, jP int32
	var fS, jQ, fT, jR, jS, Y, jT, jU, fU, jV, bo, bp, Z, jW, fV, bq int32
	var br, jX, jY, fW, jZ, bs, j0, fX, fY, bt, fZ, j1, j2, f0, f1, f2 int32
	var f3, j3, f4, f5, f6, f7, j4, aS, j5, j6, j7, j8, j9, ka, kb, kc int32
	var f8, kd, ke, kf, kg, kh, ki, kj, f9, kk, kl, km, kn, ko, kp, kq int32
	var ga, kr, ks, b6, b7, kt, gb, ku, kv, kw, kx, ky, b8, kz, kA, kB int32
	var gc, bu, b9, kC, kD, kE, kF, kG, kH, kI, gd, kJ, kK, ge, kL, ca int32
	var kM, gf, kN, kO, kP, kQ, kR, kS, kT, kU, kV, cb, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, gg, k6, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li, lj, cc, cd, ce, cf, cg, lk, ll, lm, ln, lo, lp int32
	var aC, lq, lr, ls, lt, lu, gh, lv, bv, lw, lx, ly, lz, bw, bx, by int32
	var lA, ch, lB, lC, lD, lE, lF, aT, lG, lH, lI, lJ, lK, aa, ci, ad int32
	var gi, bz, lL, lM, lN, lO, lP, lQ, lR, cj, lS, bA, lT, bB, lU, gj int32
	var bC, bD, lV, gk, lW, lX, bE, lY, gl, ck, gm, gn, lZ, gp, gq, gr int32
	var gs, l2, gt, l3, l4, gu, gv, gw, gx, l5, l6, l7, l8, l9, ma, aU int32
	var mb, mc, md, me, gy, gz, gA, mf, k, ae, mg, gB, gC, mh, gD, gE int32
	var mi, bF, mj, af, mk, cl, gF, gG, gH, gI, gJ, cm, gK, gL, gM, cn int32
	var gN, ml, co, cp, gO, mm, mn, mo, cq, gP, mp, mq, mr, ms, mt, mu int32
	var cr, cs, ct, cu, cv, mv, aV, mw, mx, my, mz, mA, mB, mC, mD, gQ int32
	var mE, mF, mG, mH, mI, mJ, mK, gR, mL, mM, mN, mO, mP, mQ, mR, gS int32
	var mS, mT, cw, cx, mU, gT, mV, mW, mX, mY, mZ, cy, m0, m1, m2, gU int32
	var bG, cz, m3, m4, m5, m6, m7, m8, m9, gV, na, nb, gW, nc, cA, nd int32
	var gX, ne, nf, ng, nh, ni, nj, nk, nl, nm, cB, nn, no, np, nq, nr int32
	var ns, nt, nu, nv, nw, gY, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG int32
	var nH, nI, nJ, nK, aW, aX, aY, aZ, a0, a1, nL, nM, nN, nO, nP, nQ int32
	var ab, nR, nS, nT int32
	var cC, nU, nV, nW, cD, gZ, g0, a2, cE, cF, g1, g2, g3, cG, G, H int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, aD, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, nX, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, a3, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM int64
	var a4, hN, cH, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, nY, cI, hY int64
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, am, an, ao, a5, aE, aF, nZ, n0, n1, n2, n3, ij, cJ int64
	var cK, cL, cM, a6, a7, a8 int64
	_, _, _ = kN, mj, ne
	ac = 0
	cC = 0
	ik = m.G1
	if ik == 2 {
		goto w
	}
	a9 = l0
	aG = l1
	cN = ac
	bH = ac
	bI = ac
	bJ = ac
	cD = cC
	gZ = cC
	g0 = cC
x:
	iv = m.G1
	if iv == 2 {
		goto y
	}
	ap = ac
z:
	iC = m.G1
	if iC == 0 {
		goto A
	}
	ba = a9
	b = cN
	cE = gZ
	cF = g0
B:
	iE = m.G1
	if iE == 0 {
		goto C
	}
	g2 = cE
	g3 = cF
D:
	cO = ba
	cP = aG
	ag = bH
	ah = bI
	ai = bJ
	cG = cD
	G = g2
	H = g3
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iF = m.G1
	if iF == 0 {
		goto F
	}
	aq = cO
	aH = cP
	aD = cG
G:
	iH = m.G1
	if iH == 0 {
		goto H
	}
	u = aq
	aI = aH
	ar = ag
	as = ah
	at = ai
	a3 = aD
I:
	iJ = m.G1
	if iJ == 0 {
		goto J
	}
	bL = aI
K:
	iK = m.G1
	if iK == 0 {
		goto L
	}
	bb = bL
	bc = ar
M:
	iL = m.G1
	dS = 0
	if base.B2i32(iL == dS)|base.B2i32(ap == dS) != 0 {
		goto N
	}
	bM = bb
O:
	iO = m.G1
	if iO == 0 {
		goto P
	}
	dU = bc
Q:
	bd = bM
	dV = dU
R:
	iP = m.G1
	if iP == 0 {
		goto S
	}
	dZ = u
	d0 = dV
T:
	d1 = dZ
	bN = bd
	bO = d0
U:
	iR = m.G1
	if iR == 0 {
		goto V
	}
	d4 = d1
	d5 = bN
	d6 = bO
	d7 = as
	d8 = at
	hB = a3
W:
	iV = m.G1
	if iV == 0 {
		goto X
	}
	w = d4
	aJ = d5
	au = d6
	av = d7
	aw = d8
	a4 = hB
Y:
	iX = m.G1
	if iX == 0 {
		goto Z
	}
	bP = aJ
aa:
	iY = m.G1
	if iY == 0 {
		goto ab
	}
	be = bP
	bf = au
ac:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(ap == 1) != 0 {
		goto ad
	}
	bQ = be
ae:
	i2 = m.G1
	if i2 == 0 {
		goto af
	}
	ez = bf
ag:
	bg = bQ
	eA = ez
ah:
	i3 = m.G1
	if i3 == 0 {
		goto ai
	}
	eE = w
	eF = eA
aj:
	eG = eE
	bR = bg
	bS = eF
ak:
	i5 = m.G1
	if i5 == 0 {
		goto al
	}
	eJ = eG
	eK = bR
	bT = bS
	bU = av
	bV = aw
	cH = a4
am:
	i9 = m.G1
	if i9 == 0 {
		goto an
	}
	e4 = eJ
	bW = eK
	bX = bT
	bY = bU
	bZ = bV
	cI = cH
ao:
	ja = m.G1
	if ja == 0 {
		goto ap
	}
	fG = e4
	fH = bW
aq:
	ax = fG
	ay = fH
	aj = bX
	ak = bY
	al = bZ
	am = cI
	an = G
	ao = H
k:
	jj = m.G1
	if jj == 0 {
		goto ar
	}
	fK = ax
	fL = ay
as:
	b1 = fK
	b2 = fL
	aM = aj
	b3 = ak
	aN = al
	a5 = am
	aE = an
	aF = ao
p:
	jk = m.G1
	if jk == 0 {
		goto at
	}
	bi = b1
	aO = b2
	aP = b3
au:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(ap == 2) != 0 {
		goto av
	}
aw:
	lu = m.G1
	if lu == 0 {
		goto ax
	}
	bv = bi
ay:
	lw = m.G1
	if lw == 0 {
		goto az
	}
	bw = bv
	bx = aO
	by = aP
aA:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(ap == 3) != 0 {
		goto aB
	}
aC:
	gy = bw
	gz = bx
	gA = by
aD:
	mf = m.G1
	if mf == 0 {
		goto aE
	}
	cr = gy
	cs = gz
	ct = aM
	cu = gA
	cv = aN
	cK = a5
	cL = aE
	cM = aF
q:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(ap == 4) != 0 {
		goto aF
	}
aG:
	nK = m.G1
	if nK == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 48
	io = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(U)))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nU = *(*int64)(unsafe.Add(a, uint32(U)+16))
	is = *(*int32)(unsafe.Add(a, uint32(U)+24))
	nV = *(*int64)(unsafe.Add(a, uint32(U)+28))
	nW = *(*int64)(unsafe.Add(a, uint32(U)+36))
	it = *(*int32)(unsafe.Add(a, uint32(U)+44))
	iu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a9 = ip
	aG = iu
	cN = iq
	bH = ir
	bI = is
	bJ = it
	cD = nU
	gZ = nW
	g0 = nV
	goto x
l:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = a1
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aY
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ab)+28)) = a8
	*(*int64)(unsafe.Add(a, uint32(ab)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = a0
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 48
	m.StepsLeft = c
	return 0
y:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	ap = iB
	goto z
A:
	iD = m.G0
	V = iD - 96
	m.G0 = V
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = bK
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(V)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(V)+64)) = a2
	*(*int64)(unsafe.Add(a, uint32(V)+56)) = a2
	*(*int32)(unsafe.Add(a, uint32(V)+48)) = a9
	*(*int32)(unsafe.Add(a, uint32(V)+52)) = a9 + aG
	ba = base.B2i32(aG <= bK)
	b = V
	cE = a2
	cF = a2
	goto B
C:
	if ba != 0 {
		b1 = ba
		b2 = aG
		aM = bH
		b3 = bI
		aN = bJ
		a5 = cD
		aE = cE
		aF = cF
		goto p
	}
	g1 = 0
	g2 = g1
	g3 = g1
	goto D
F:
	n = b + 48
	o = b + 32
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(I) <= uint32(d) {
		p = 0
		goto e
	}
	J = 1
	cQ = d + J
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	cR = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g4 = base.I64_extend_i32_u(cR & 127)
	*(*int64)(unsafe.Add(a, uint32(o))) = g4
	if 0 <= cR {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cQ) {
		goto aI
	}
	cS = d + 2
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	cT = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	g5 = base.I64_extend_i32_u(cT&127)<<7 | g4
	*(*int64)(unsafe.Add(a, uint32(o))) = g5
	if 0 <= cT {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cS) {
		goto aJ
	}
	cU = d + 3
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	cV = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	g6 = base.I64_extend_i32_u(cV&127)<<14 | g5
	*(*int64)(unsafe.Add(a, uint32(o))) = g6
	if 0 <= cV {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cU) {
		goto aK
	}
	cW = d + 4
	*(*int32)(unsafe.Add(a, uint32(n))) = cW
	cX = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	g7 = base.I64_extend_i32_u(cX&127)<<21 | g6
	*(*int64)(unsafe.Add(a, uint32(o))) = g7
	if 0 <= cX {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cW) {
		goto aL
	}
	cY = d + 5
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	g8 = base.I64_extend_i32_u(cZ&127)<<28 | g7
	*(*int64)(unsafe.Add(a, uint32(o))) = g8
	if 0 <= cZ {
		p = J
		goto e
	}
	if uint32(I) <= uint32(cY) {
		goto aM
	}
	c0 = d + 6
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	g9 = base.I64_extend_i32_u(c1&127)<<35 | g8
	*(*int64)(unsafe.Add(a, uint32(o))) = g9
	if 0 <= c1 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c0) {
		goto aN
	}
	c2 = d + 7
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ha = base.I64_extend_i32_u(c3&127)<<42 | g9
	*(*int64)(unsafe.Add(a, uint32(o))) = ha
	if 0 <= c3 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c2) {
		goto aO
	}
	c4 = d + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = c4
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	hb = base.I64_extend_i32_u(c5&127)<<49 | ha
	*(*int64)(unsafe.Add(a, uint32(o))) = hb
	if 0 <= c5 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c4) {
		goto aP
	}
	c6 = d + 9
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	hc = base.I64_extend_i32_u(c7&127)<<56 | hb
	*(*int64)(unsafe.Add(a, uint32(o))) = hc
	if 0 <= c7 {
		p = J
		goto e
	}
	if uint32(I) <= uint32(c6) {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 10
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+9)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(c8)<<63 | hc
	p = base.B2i32(0 <= c8)
e:
	K = p
h:
	iG = base.B2i32(K == 0)
	if K == 0 {
		b1 = iG
		b2 = o
		aM = ag
		b3 = ah
		aN = ai
		a5 = cG
		aE = G
		aF = H
		goto p
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c9 = base.I32_wrap_i64(hd) & 7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	he = int64(uint64(hd) >> 3)
	da = base.I32_wrap_i64(he)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = da
	aq = da - 1
	aH = c9
	aD = he
	goto G
aI:
	K = 0
	goto h
aJ:
	K = 0
	goto h
aK:
	K = 0
	goto h
aL:
	K = 0
	goto h
aM:
	K = 0
	goto h
aN:
	K = 0
	goto h
aO:
	K = 0
	goto h
aP:
	K = 0
	goto h
H:
	switch aq {
	case 0:
		goto aQ
	case 1:
	case 2:
		d4 = aq
		d5 = aH
		d6 = ag
		d7 = ah
		d8 = ai
		hB = aD
		goto W
	case 3:
		eJ = aq
		eK = aH
		bT = ag
		bU = ah
		bV = ai
		cH = aD
		goto am
	default:
		e4 = aq
		bW = aH
		bX = ag
		bY = ah
		bZ = ai
		cI = aD
		goto ao
	}
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hp
	t = b + 48
	C = b + 32
	*(*int64)(unsafe.Add(a, uint32(C))) = hp
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(O) <= uint32(f) {
		goto a
	}
	du = f + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	dv = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	hq = base.I64_extend_i32_u(dv & 127)
	*(*int64)(unsafe.Add(a, uint32(C))) = hq
	if 0 <= dv {
		goto a
	}
	if uint32(O) <= uint32(du) {
		goto a
	}
	dw = f + 2
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	dx = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	hr = base.I64_extend_i32_u(dx&127)<<7 | hq
	*(*int64)(unsafe.Add(a, uint32(C))) = hr
	if 0 <= dx {
		goto a
	}
	if uint32(O) <= uint32(dw) {
		goto a
	}
	dy = f + 3
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	dz = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	hs = base.I64_extend_i32_u(dz&127)<<14 | hr
	*(*int64)(unsafe.Add(a, uint32(C))) = hs
	if 0 <= dz {
		goto a
	}
	if uint32(O) <= uint32(dy) {
		goto a
	}
	dA = f + 4
	*(*int32)(unsafe.Add(a, uint32(t))) = dA
	dB = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	ht = base.I64_extend_i32_u(dB&127)<<21 | hs
	*(*int64)(unsafe.Add(a, uint32(C))) = ht
	if 0 <= dB {
		goto a
	}
	if uint32(O) <= uint32(dA) {
		goto a
	}
	dC = f + 5
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	dD = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	hu = base.I64_extend_i32_u(dD&127)<<28 | ht
	*(*int64)(unsafe.Add(a, uint32(C))) = hu
	if 0 <= dD {
		goto a
	}
	if uint32(O) <= uint32(dC) {
		goto a
	}
	dE = f + 6
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	dF = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	hv = base.I64_extend_i32_u(dF&127)<<35 | hu
	*(*int64)(unsafe.Add(a, uint32(C))) = hv
	if 0 <= dF {
		goto a
	}
	if uint32(O) <= uint32(dE) {
		goto a
	}
	dG = f + 7
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	dH = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	hw = base.I64_extend_i32_u(dH&127)<<42 | hv
	*(*int64)(unsafe.Add(a, uint32(C))) = hw
	if 0 <= dH {
		goto a
	}
	if uint32(O) <= uint32(dG) {
		goto a
	}
	dI = f + 8
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	hx = base.I64_extend_i32_u(dJ&127)<<49 | hw
	*(*int64)(unsafe.Add(a, uint32(C))) = hx
	if 0 <= dJ {
		goto a
	}
	if uint32(O) <= uint32(dI) {
		goto a
	}
	dK = f + 9
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	dL = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	hy = base.I64_extend_i32_u(dL&127)<<56 | hx
	*(*int64)(unsafe.Add(a, uint32(C))) = hy
	if 0 <= dL {
		goto a
	}
	if uint32(O) <= uint32(dK) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f + 10
	iI = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(iI)<<63 | hy
a:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	dN = base.I32_wrap_i64(hz)
	dO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dP = dN + dO
	u = dN
	aI = dM
	ar = base.B2i32(uint32(dP) <= uint32(dM))
	as = dO
	at = dP
	a3 = hz
	goto I
aQ:
	hf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hf
	q = b + 48
	r = b + 32
	*(*int64)(unsafe.Add(a, uint32(r))) = hf
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(L) <= uint32(e) {
		s = 0
		goto f
	}
	N = 1
	db = e + N
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	dc = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	hg = base.I64_extend_i32_u(dc & 127)
	*(*int64)(unsafe.Add(a, uint32(r))) = hg
	if 0 <= dc {
		s = N
		goto f
	}
	if uint32(L) <= uint32(db) {
		goto aR
	}
	dd = e + 2
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	de = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	hh = base.I64_extend_i32_u(de&127)<<7 | hg
	*(*int64)(unsafe.Add(a, uint32(r))) = hh
	if 0 <= de {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dd) {
		goto aS
	}
	df = e + 3
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	dg = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	hi = base.I64_extend_i32_u(dg&127)<<14 | hh
	*(*int64)(unsafe.Add(a, uint32(r))) = hi
	if 0 <= dg {
		s = N
		goto f
	}
	if uint32(L) <= uint32(df) {
		goto aT
	}
	dh = e + 4
	*(*int32)(unsafe.Add(a, uint32(q))) = dh
	di = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	hj = base.I64_extend_i32_u(di&127)<<21 | hi
	*(*int64)(unsafe.Add(a, uint32(r))) = hj
	if 0 <= di {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dh) {
		goto aU
	}
	dj = e + 5
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	dk = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	hk = base.I64_extend_i32_u(dk&127)<<28 | hj
	*(*int64)(unsafe.Add(a, uint32(r))) = hk
	if 0 <= dk {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dj) {
		goto aV
	}
	dl = e + 6
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	dm = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	hl = base.I64_extend_i32_u(dm&127)<<35 | hk
	*(*int64)(unsafe.Add(a, uint32(r))) = hl
	if 0 <= dm {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dl) {
		goto aW
	}
	dn = e + 7
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	do = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	hm = base.I64_extend_i32_u(do&127)<<42 | hl
	*(*int64)(unsafe.Add(a, uint32(r))) = hm
	if 0 <= do {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dn) {
		goto aX
	}
	dp = e + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	dq = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	hn = base.I64_extend_i32_u(dq&127)<<49 | hm
	*(*int64)(unsafe.Add(a, uint32(r))) = hn
	if 0 <= dq {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dp) {
		goto aY
	}
	dr = e + 9
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	ds = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	ho = base.I64_extend_i32_u(ds&127)<<56 | hn
	*(*int64)(unsafe.Add(a, uint32(r))) = ho
	if 0 <= ds {
		s = N
		goto f
	}
	if uint32(L) <= uint32(dr) {
		s = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e + 10
	dt = int32(*(*int8)(unsafe.Add(a, uint32(e)+9)))
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(dt)<<63 | ho
	s = base.B2i32(0 <= dt)
f:
	W = s
i:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ax = W
	ay = r
	aj = ag
	ak = ah
	al = ai
	am = aD
	an = G
	ao = nX
	goto k
aR:
	W = 0
	goto i
aS:
	W = 0
	goto i
aT:
	W = 0
	goto i
aU:
	W = 0
	goto i
aV:
	W = 0
	goto i
aW:
	W = 0
	goto i
aX:
	W = 0
	goto i
aY:
	W = 0
	goto i
J:
	if ar == 0 {
		goto aZ
	}
	if 2147483639 <= uint32(u) {
		cr = u
		cs = aI
		ct = ar
		cu = as
		cv = at
		cK = a3
		cL = G
		cM = H
		goto q
	}
	bL = base.B2i32(10 < uint32(u))
	goto K
aZ:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(dQ)
	d1 = u
	bN = aI
	bO = ar
	goto U
L:
	if bL != 0 {
		dR = u & 2147483640
		bb = dR + 8
		bc = dR
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a3)
	bd = b + 32
	dV = ar
	goto R
N:
	m.StepsLeft = c - 1
	iM = Fn5883(m, bb)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aW = u
		aX = bb
		aY = bc
		aZ = as
		a0 = at
		a6 = a3
		a7 = G
		a8 = H
		a1 = 0
		goto l
	}
	bM = iM
	goto O
P:
	dT = bc - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	dU = dT
	goto Q
S:
	dW = 0
	dX = base.B2i32(u == dW)
	if dX == dW {
		goto a0
	}
a1:
	dY = u + bd
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(iQ)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dZ = dY
	d0 = dX
	goto T
a0:
	base.MemoryCopy(m, bd, as, u)
	goto a1
V:
	iS = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if iS < 0 {
		goto a2
	}
	d2 = bN
a3:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d3
	hA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	ax = d3
	ay = d2
	aj = bO
	ak = as
	al = at
	am = hA
	an = G
	ao = H
	goto k
a2:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn6053(m, iU)
	a = m.M
	c = m.StepsLeft
	d2 = iT & 2147483647
	goto a3
X:
	hC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hC
	v = b + 48
	D = b + 32
	*(*int64)(unsafe.Add(a, uint32(D))) = hC
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(P) <= uint32(g) {
		goto b
	}
	d9 = g + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	ea = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	hD = base.I64_extend_i32_u(ea & 127)
	*(*int64)(unsafe.Add(a, uint32(D))) = hD
	if 0 <= ea {
		goto b
	}
	if uint32(P) <= uint32(d9) {
		goto b
	}
	eb = g + 2
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	ec = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	hE = base.I64_extend_i32_u(ec&127)<<7 | hD
	*(*int64)(unsafe.Add(a, uint32(D))) = hE
	if 0 <= ec {
		goto b
	}
	if uint32(P) <= uint32(eb) {
		goto b
	}
	ed = g + 3
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	ee = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	hF = base.I64_extend_i32_u(ee&127)<<14 | hE
	*(*int64)(unsafe.Add(a, uint32(D))) = hF
	if 0 <= ee {
		goto b
	}
	if uint32(P) <= uint32(ed) {
		goto b
	}
	ef = g + 4
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	eg = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	hG = base.I64_extend_i32_u(eg&127)<<21 | hF
	*(*int64)(unsafe.Add(a, uint32(D))) = hG
	if 0 <= eg {
		goto b
	}
	if uint32(P) <= uint32(ef) {
		goto b
	}
	eh = g + 5
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	ei = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	hH = base.I64_extend_i32_u(ei&127)<<28 | hG
	*(*int64)(unsafe.Add(a, uint32(D))) = hH
	if 0 <= ei {
		goto b
	}
	if uint32(P) <= uint32(eh) {
		goto b
	}
	ej = g + 6
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	ek = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	hI = base.I64_extend_i32_u(ek&127)<<35 | hH
	*(*int64)(unsafe.Add(a, uint32(D))) = hI
	if 0 <= ek {
		goto b
	}
	if uint32(P) <= uint32(ej) {
		goto b
	}
	el = g + 7
	*(*int32)(unsafe.Add(a, uint32(v))) = el
	em = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	hJ = base.I64_extend_i32_u(em&127)<<42 | hI
	*(*int64)(unsafe.Add(a, uint32(D))) = hJ
	if 0 <= em {
		goto b
	}
	if uint32(P) <= uint32(el) {
		goto b
	}
	en = g + 8
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	eo = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	hK = base.I64_extend_i32_u(eo&127)<<49 | hJ
	*(*int64)(unsafe.Add(a, uint32(D))) = hK
	if 0 <= eo {
		goto b
	}
	if uint32(P) <= uint32(en) {
		goto b
	}
	ep = g + 9
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	eq = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	hL = base.I64_extend_i32_u(eq&127)<<56 | hK
	*(*int64)(unsafe.Add(a, uint32(D))) = hL
	if 0 <= eq {
		goto b
	}
	if uint32(P) <= uint32(ep) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g + 10
	iW = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(iW)<<63 | hL
b:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	es = base.I32_wrap_i64(hM)
	et = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eu = es + et
	w = es
	aJ = er
	au = base.B2i32(uint32(eu) <= uint32(er))
	av = et
	aw = eu
	a4 = hM
	goto Y
Z:
	if au == 0 {
		goto a4
	}
	if 2147483639 <= uint32(w) {
		cr = w
		cs = aJ
		ct = au
		cu = av
		cv = aw
		cK = a4
		cL = G
		cM = H
		goto q
	}
	bP = base.B2i32(10 < uint32(w))
	goto aa
a4:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ev)
	eG = w
	bR = aJ
	bS = au
	goto ak
ab:
	if bP != 0 {
		ew = w & 2147483640
		be = ew + 8
		bf = ew
		goto ac
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a4)
	bg = b + 32
	eA = au
	goto ah
ad:
	m.StepsLeft = c - 1
	i0 = Fn5883(m, be)
	a = m.M
	c = m.StepsLeft
	ex = 1
	i1 = m.G1
	if i1 == ex {
		aW = w
		aX = be
		aY = bf
		aZ = av
		a0 = aw
		a6 = a4
		a7 = G
		a8 = H
		a1 = ex
		goto l
	}
	bQ = i0
	goto ae
af:
	ey = bf - 2147483640
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	ez = ey
	goto ag
ai:
	eB = 0
	eC = base.B2i32(w == eB)
	if eC == eB {
		goto a5
	}
a6:
	eD = w + bg
	i4 = 0
	*(*uint8)(unsafe.Add(a, uint32(eD))) = uint8(i4)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	eE = eD
	eF = eC
	goto aj
a5:
	base.MemoryCopy(m, bg, av, w)
	goto a6
al:
	i6 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if i6 < 0 {
		goto a7
	}
	eH = bR
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eI
	hN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hN
	ax = eI
	ay = eH
	aj = bS
	ak = av
	al = aw
	am = hN
	an = G
	ao = H
	goto k
a7:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn6053(m, i8)
	a = m.M
	c = m.StepsLeft
	eH = i7 & 2147483647
	goto a8
an:
	hO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hO
	x = b + 48
	y = b + 32
	*(*int64)(unsafe.Add(a, uint32(y))) = hO
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(Q) <= uint32(h) {
		z = 0
		goto g
	}
	R = 1
	eL = h + R
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	eM = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	hP = base.I64_extend_i32_u(eM & 127)
	*(*int64)(unsafe.Add(a, uint32(y))) = hP
	if 0 <= eM {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eL) {
		goto a9
	}
	eN = h + 2
	*(*int32)(unsafe.Add(a, uint32(x))) = eN
	eO = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	hQ = base.I64_extend_i32_u(eO&127)<<7 | hP
	*(*int64)(unsafe.Add(a, uint32(y))) = hQ
	if 0 <= eO {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eN) {
		goto ba
	}
	eP = h + 3
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	hR = base.I64_extend_i32_u(eQ&127)<<14 | hQ
	*(*int64)(unsafe.Add(a, uint32(y))) = hR
	if 0 <= eQ {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eP) {
		goto bb
	}
	eR = h + 4
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	eS = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	hS = base.I64_extend_i32_u(eS&127)<<21 | hR
	*(*int64)(unsafe.Add(a, uint32(y))) = hS
	if 0 <= eS {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eR) {
		goto bc
	}
	eT = h + 5
	*(*int32)(unsafe.Add(a, uint32(x))) = eT
	eU = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	hT = base.I64_extend_i32_u(eU&127)<<28 | hS
	*(*int64)(unsafe.Add(a, uint32(y))) = hT
	if 0 <= eU {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eT) {
		goto bd
	}
	eV = h + 6
	*(*int32)(unsafe.Add(a, uint32(x))) = eV
	eW = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	hU = base.I64_extend_i32_u(eW&127)<<35 | hT
	*(*int64)(unsafe.Add(a, uint32(y))) = hU
	if 0 <= eW {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eV) {
		goto be
	}
	eX = h + 7
	*(*int32)(unsafe.Add(a, uint32(x))) = eX
	eY = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	hV = base.I64_extend_i32_u(eY&127)<<42 | hU
	*(*int64)(unsafe.Add(a, uint32(y))) = hV
	if 0 <= eY {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eX) {
		goto bf
	}
	eZ = h + 8
	*(*int32)(unsafe.Add(a, uint32(x))) = eZ
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	hW = base.I64_extend_i32_u(e0&127)<<49 | hV
	*(*int64)(unsafe.Add(a, uint32(y))) = hW
	if 0 <= e0 {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(eZ) {
		goto bg
	}
	e1 = h + 9
	*(*int32)(unsafe.Add(a, uint32(x))) = e1
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	hX = base.I64_extend_i32_u(e2&127)<<56 | hW
	*(*int64)(unsafe.Add(a, uint32(y))) = hX
	if 0 <= e2 {
		z = R
		goto g
	}
	if uint32(Q) <= uint32(e1) {
		z = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h + 10
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+9)))
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(e3)<<63 | hX
	z = base.B2i32(0 <= e3)
g:
	X = z
j:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ax = X
	ay = y
	aj = bT
	ak = bU
	al = bV
	am = cH
	an = nY
	ao = H
	goto k
a9:
	X = 0
	goto j
ba:
	X = 0
	goto j
bb:
	X = 0
	goto j
bc:
	X = 0
	goto j
bd:
	X = 0
	goto j
be:
	X = 0
	goto j
bf:
	X = 0
	goto j
bg:
	X = 0
	goto j
ap:
	switch bW {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	default:
	case 5:
		goto bk
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK = ji
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	b0 = aK
bl:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fF = base.B2i32(uint32(b0) <= uint32(aL))
	if uint32(b0) <= uint32(aL) {
		ax = fF
		ay = aL
		aj = bX
		ak = bY
		al = bZ
		am = cI
		an = G
		ao = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	fG = fF
	fH = aL
	goto aq
bk:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = jh + 4
	goto m
bj:
	h8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h8
	B = b + 48
	F = b + 32
	*(*int64)(unsafe.Add(a, uint32(F))) = h8
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	T = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(T) <= uint32(j) {
		goto c
	}
	fn = j + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	fo = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	h9 = base.I64_extend_i32_u(fo & 127)
	*(*int64)(unsafe.Add(a, uint32(F))) = h9
	if 0 <= fo {
		goto c
	}
	if uint32(T) <= uint32(fn) {
		goto c
	}
	fp = j + 2
	*(*int32)(unsafe.Add(a, uint32(B))) = fp
	fq = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	ia = base.I64_extend_i32_u(fq&127)<<7 | h9
	*(*int64)(unsafe.Add(a, uint32(F))) = ia
	if 0 <= fq {
		goto c
	}
	if uint32(T) <= uint32(fp) {
		goto c
	}
	fr = j + 3
	*(*int32)(unsafe.Add(a, uint32(B))) = fr
	fs = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ib = base.I64_extend_i32_u(fs&127)<<14 | ia
	*(*int64)(unsafe.Add(a, uint32(F))) = ib
	if 0 <= fs {
		goto c
	}
	if uint32(T) <= uint32(fr) {
		goto c
	}
	ft = j + 4
	*(*int32)(unsafe.Add(a, uint32(B))) = ft
	fu = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	ic = base.I64_extend_i32_u(fu&127)<<21 | ib
	*(*int64)(unsafe.Add(a, uint32(F))) = ic
	if 0 <= fu {
		goto c
	}
	if uint32(T) <= uint32(ft) {
		goto c
	}
	fv = j + 5
	*(*int32)(unsafe.Add(a, uint32(B))) = fv
	fw = int32(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	id = base.I64_extend_i32_u(fw&127)<<28 | ic
	*(*int64)(unsafe.Add(a, uint32(F))) = id
	if 0 <= fw {
		goto c
	}
	if uint32(T) <= uint32(fv) {
		goto c
	}
	fx = j + 6
	*(*int32)(unsafe.Add(a, uint32(B))) = fx
	fy = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	ie = base.I64_extend_i32_u(fy&127)<<35 | id
	*(*int64)(unsafe.Add(a, uint32(F))) = ie
	if 0 <= fy {
		goto c
	}
	if uint32(T) <= uint32(fx) {
		goto c
	}
	fz = j + 7
	*(*int32)(unsafe.Add(a, uint32(B))) = fz
	fA = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	ig = base.I64_extend_i32_u(fA&127)<<42 | ie
	*(*int64)(unsafe.Add(a, uint32(F))) = ig
	if 0 <= fA {
		goto c
	}
	if uint32(T) <= uint32(fz) {
		goto c
	}
	fB = j + 8
	*(*int32)(unsafe.Add(a, uint32(B))) = fB
	fC = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	ih = base.I64_extend_i32_u(fC&127)<<49 | ig
	*(*int64)(unsafe.Add(a, uint32(F))) = ih
	if 0 <= fC {
		goto c
	}
	if uint32(T) <= uint32(fB) {
		goto c
	}
	fD = j + 9
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	fE = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	ii = base.I64_extend_i32_u(fE&127)<<56 | ih
	*(*int64)(unsafe.Add(a, uint32(F))) = ii
	if 0 <= fE {
		goto c
	}
	if uint32(T) <= uint32(fD) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = j + 10
	je = int32(*(*int8)(unsafe.Add(a, uint32(j)+9)))
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(je)<<63 | ii
c:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = jf + jg
	goto m
bi:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aK = jd + 8
	goto m
bh:
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hY
	A = b + 48
	E = b + 32
	*(*int64)(unsafe.Add(a, uint32(E))) = hY
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	S = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(S) <= uint32(i) {
		goto d
	}
	e5 = i + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	hZ = base.I64_extend_i32_u(e6 & 127)
	*(*int64)(unsafe.Add(a, uint32(E))) = hZ
	if 0 <= e6 {
		goto d
	}
	if uint32(S) <= uint32(e5) {
		goto d
	}
	e7 = i + 2
	*(*int32)(unsafe.Add(a, uint32(A))) = e7
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	h0 = base.I64_extend_i32_u(e8&127)<<7 | hZ
	*(*int64)(unsafe.Add(a, uint32(E))) = h0
	if 0 <= e8 {
		goto d
	}
	if uint32(S) <= uint32(e7) {
		goto d
	}
	e9 = i + 3
	*(*int32)(unsafe.Add(a, uint32(A))) = e9
	fa = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	h1 = base.I64_extend_i32_u(fa&127)<<14 | h0
	*(*int64)(unsafe.Add(a, uint32(E))) = h1
	if 0 <= fa {
		goto d
	}
	if uint32(S) <= uint32(e9) {
		goto d
	}
	fb = i + 4
	*(*int32)(unsafe.Add(a, uint32(A))) = fb
	fc = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	h2 = base.I64_extend_i32_u(fc&127)<<21 | h1
	*(*int64)(unsafe.Add(a, uint32(E))) = h2
	if 0 <= fc {
		goto d
	}
	if uint32(S) <= uint32(fb) {
		goto d
	}
	fd = i + 5
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	fe = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	h3 = base.I64_extend_i32_u(fe&127)<<28 | h2
	*(*int64)(unsafe.Add(a, uint32(E))) = h3
	if 0 <= fe {
		goto d
	}
	if uint32(S) <= uint32(fd) {
		goto d
	}
	ff = i + 6
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	fg = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	h4 = base.I64_extend_i32_u(fg&127)<<35 | h3
	*(*int64)(unsafe.Add(a, uint32(E))) = h4
	if 0 <= fg {
		goto d
	}
	if uint32(S) <= uint32(ff) {
		goto d
	}
	fh = i + 7
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	fi = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	h5 = base.I64_extend_i32_u(fi&127)<<42 | h4
	*(*int64)(unsafe.Add(a, uint32(E))) = h5
	if 0 <= fi {
		goto d
	}
	if uint32(S) <= uint32(fh) {
		goto d
	}
	fj = i + 8
	*(*int32)(unsafe.Add(a, uint32(A))) = fj
	fk = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	h6 = base.I64_extend_i32_u(fk&127)<<49 | h5
	*(*int64)(unsafe.Add(a, uint32(E))) = h6
	if 0 <= fk {
		goto d
	}
	if uint32(S) <= uint32(fj) {
		goto d
	}
	fl = i + 9
	*(*int32)(unsafe.Add(a, uint32(A))) = fl
	fm = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	h7 = base.I64_extend_i32_u(fm&127)<<56 | h6
	*(*int64)(unsafe.Add(a, uint32(E))) = h7
	if 0 <= fm {
		goto d
	}
	if uint32(S) <= uint32(fl) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i + 10
	jb = int32(*(*int8)(unsafe.Add(a, uint32(i)+9)))
	*(*int64)(unsafe.Add(a, uint32(E))) = base.I64_extend_i32_u(jb)<<63 | h7
d:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b0 = jc
	goto bl
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fJ = base.B2i32(uint32(fI) < uint32(bh))
	if uint32(fI) < uint32(bh) {
		cO = fJ
		cP = bh
		ag = aj
		ah = ak
		ai = al
		cG = am
		G = an
		H = ao
		goto E
	}
	fK = fJ
	fL = bh
	goto as
at:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jm = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if jm < 0 {
		goto bm
	}
	fM = b + 80
bn:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jo = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if jo < 0 {
		goto bo
	}
	fN = b - -64
bp:
	bi = b + 32
	aO = fM
	aP = fN
	goto au
bm:
	fM = jl
	goto bn
bo:
	fN = jn
	goto bp
av:
	jq = m.G1
	if jq == 2 {
		goto bq
	}
	fO = 0
	aA = aP
	l = bi
	b4 = aO
	fP = ac
	aB = ac
br:
	jB = m.G1
	if jB == 2 {
		goto bs
	}
	bj = ac
bt:
	jI = m.G1
	if jI == 0 {
		goto bu
	}
	aQ = fO
	aR = b4
	bn = fP
bv:
	jP = m.G1
	if aR != 0 {
		goto bw
	}
	fS = 1
bx:
	if fS != 0 {
		goto by
	}
	fU = aA
bz:
	jV = m.G1
	if jV == 0 {
		goto bA
	}
	bp = aQ
	Z = fU
bB:
	jW = m.G1
	if jW == 0 {
		goto bC
	}
	bq = bp
	br = aB
bD:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(bj == 1) != 0 {
		goto bE
	}
	bs = bq
bF:
	j0 = m.G1
	if j0 == 0 {
		goto bG
	}
	fX = l
bH:
	fY = bs
	bt = fX
	fZ = br
bI:
	j1 = m.G1
	if j1 == 0 {
		goto bJ
	}
bK:
	f0 = fY
	f1 = Z
	f2 = bt
	f3 = fZ
bL:
	j3 = m.G1
	if j3 == 0 {
		goto bM
	}
	f4 = f0
	f5 = f1
	f6 = f2
	f7 = f3
bN:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(bj == 2) != 0 {
		goto bO
	}
bP:
	lj = m.G1
	if lj == 0 {
		goto bQ
	}
r:
	lt = m.G1
	if lt == 1 {
		aW = bi
		aX = aO
		aY = aM
		aZ = aP
		a0 = aN
		a6 = a5
		a7 = aE
		a8 = aF
		a1 = 2
		goto l
	}
	goto aw
bq:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 24
	ju = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(az)))
	jw = *(*int32)(unsafe.Add(a, uint32(az)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(az)+16))
	jy = *(*int32)(unsafe.Add(a, uint32(az)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fO = jA
	aA = jw
	l = jv
	b4 = jz
	fP = jx
	aB = jy
	goto br
n:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = cg
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = cf
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 24
	goto r
bs:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	bj = jH
	goto bt
bu:
	jJ = m.G0
	bk = jJ - 16
	m.G0 = bk
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bl
	fQ = bk + 12
	if aF != 1 {
		bm = bl
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, _consts[0]))
	if jK == 0 {
		bm = bl
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b4
	*(*int32)(unsafe.Add(a, _consts[2])) = base.B2i32(aE == 1)
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if jL != 0 {
		goto bR
	}
	fR = 16902668
bS:
	*(*int32)(unsafe.Add(a, _consts[3])) = fR
	b5 = 0
	m.StepsLeft = c - 1
	jM = Fn5856(m, 2, b5, b5)
	a = m.M
	c = m.StepsLeft
	if jM == b5 {
		bm = bl
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = jN
	jO = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = jO
o:
	aQ = fQ
	aR = bm
	bn = bk
	goto bv
bR:
	fR = aA
	goto bS
bw:
	fS = jP
	goto bx
by:
	jQ = m.G1
	fT = 0
	if base.B2i32(jQ == fT)|base.B2i32(bj == fT) != 0 {
		goto bT
	}
	Y = aA
bU:
	jT = m.G1
	if jT == 0 {
		goto bV
	}
	fU = Y
	goto bz
bT:
	m.StepsLeft = c - 1
	jR = Fn5883(m, 32)
	a = m.M
	c = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		cc = aQ
		cd = aA
		ce = l
		cf = aB
		cg = 0
		goto n
	}
	Y = jR
	goto bU
bV:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = -9223371899415822305
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+31)) = uint8(jU)
	nZ = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = nZ
	n0 = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = n0
	n1 = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = n1
	n2 = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(Y)+23)) = n2
	f0 = aQ
	f1 = Y
	f2 = l
	f3 = aB
	goto bL
bA:
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if 2147483639 <= uint32(bo) {
		f4 = aQ
		f5 = bo
		f6 = l
		f7 = aB
		goto bN
	}
	bp = base.B2i32(10 < uint32(bo))
	Z = bo
	goto bB
bC:
	if bp != 0 {
		fV = Z & 2147483640
		bq = fV + 8
		br = fV
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(Z)
	fY = bp
	bt = l
	fZ = aB
	goto bI
bE:
	m.StepsLeft = c - 1
	jY = Fn5883(m, bq)
	a = m.M
	c = m.StepsLeft
	fW = 1
	jZ = m.G1
	if jZ == fW {
		cc = bq
		cd = Z
		ce = l
		cf = br
		cg = fW
		goto n
	}
	bs = jY
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br - 2147483640
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	fX = bs
	goto bH
bJ:
	if Z != 0 {
		goto bW
	}
bX:
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bt))) = uint8(j2)
	m.StepsLeft = c - 1
	Fn6053(m, aR)
	a = m.M
	c = m.StepsLeft
	goto bK
bW:
	base.MemoryCopy(m, bt, aR, Z)
	goto bX
bM:
	m.G0 = bn + 16
	goto r
bO:
	aS = 0
	j5 = m.G1
	j6 = m.G1
	if j6 == 2 {
		goto bY
	}
	f8 = 0
bZ:
	if base.B2i32(j5 == aS)|base.B2i32(f8 == 0) != 0 {
		goto b0
	}
b1:
	lc = m.G1
	if lc == 0 {
		goto b2
	}
b3:
	li = m.G1
	if li == 1 {
		cc = f4
		cd = f5
		ce = f6
		cf = f7
		cg = 2
		goto n
	}
	goto bP
b4:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	goto b3
bY:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 4
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	f8 = kc
	goto bZ
b0:
	kd = m.G1
	if kd == 2 {
		goto b5
	}
	f9 = aS
b6:
	kk = m.G1
	if kk == 2 {
		goto b7
	}
	ga = aS
b8:
	kr = m.G1
	if kr == 0 {
		goto b9
	}
	b7 = f9
ca:
	kt = m.G1
	gb = 0
	if base.B2i32(kt == gb)|base.B2i32(ga == gb) != 0 {
		goto cb
	}
cc:
	k0 = m.G1
	if k0 == 0 {
		goto cd
	}
ce:
	lb = m.G1
	if lb == 1 {
		goto b4
	}
	goto b1
b5:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	f9 = kj
	goto b6
cf:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	gg = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + gg
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = b7
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + gg
	goto ce
b7:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	ga = kq
	goto b8
b9:
	ks = m.G0
	b6 = ks - 16
	m.G0 = b6
	*(*int32)(unsafe.Add(a, uint32(b6))) = 16830562
	b7 = b6
	goto ca
cb:
	ku = m.G1
	if ku == 2 {
		goto cg
	}
	gc = aS
	bu = b7
	b9 = 16912112
ch:
	kC = m.G1
	if kC == 2 {
		goto ci
	}
	gd = aS
cj:
	kJ = m.G1
	if kJ == 0 {
		goto ck
	}
	ca = gc
cl:
	kM = m.G1
	gf = 0
	if base.B2i32(kM == gf)|base.B2i32(gd == gf) != 0 {
		goto cm
	}
cn:
	kP = m.G1
	if kP == 0 {
		goto co
	}
cp:
	kZ = m.G1
	if kZ == 1 {
		goto cf
	}
	goto cc
cg:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 12
	ky = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(b8)))
	kA = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	gc = kB
	bu = kA
	b9 = kz
	goto ch
cq:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = b9
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = ca
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 12
	goto cp
ci:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	gd = kI
	goto cj
ck:
	kK = m.G0
	ge = kK - 16
	m.G0 = ge
	*(*int32)(unsafe.Add(a, uint32(ge)+12)) = bu
	kL = *(*int32)(unsafe.Add(a, _consts[10]))
	ca = kL
	goto cl
cm:
	m.StepsLeft = c - 1
	kN = Fn5876(m, ca, b9, bu)
	a = m.M
	c = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		goto cq
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	lv = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	bv = base.B2i32(lv < gh)
	goto ay
az:
	if bv != 0 {
		ly = *(*int32)(unsafe.Add(a, uint32(b)+32))
		lz = *(*int32)(unsafe.Add(a, uint32(b)+36))
		bw = b + 8
		bx = ly
		by = lz
		goto aA
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n3
	gy = bv
	gz = aO
	gA = aP
	goto aD
aB:
	ch = 0
	lB = m.G1
	if lB == 2 {
		goto cr
	}
	aa = bw
	ci = bx
	ad = by
	gi = ch
	bz = ch
cs:
	lL = m.G1
	if lL == 2 {
		goto ct
	}
	cj = ch
cu:
	lS = m.G1
	if lS != 0 {
		goto cv
	}
	bA = base.B2i32(2147483639 <= uint32(ad))
cw:
	lT = m.G1
	if lT == 0 {
		goto cx
	}
	bB = bA
cy:
	lU = m.G1
	if lU == 0 {
		goto cz
	}
	bC = bB
	bD = bz
cA:
	lV = m.G1
	gk = 0
	if base.B2i32(lV == gk)|base.B2i32(cj == gk) != 0 {
		goto cB
	}
	bE = bC
cC:
	lY = m.G1
	if lY == 0 {
		goto cD
	}
	gl = aa
cE:
	ck = gl
	gm = bE
	gn = bD
cF:
	lZ = m.G1
	if lZ == 0 {
		goto cG
	}
	gq = ck
	gr = gm
	gs = gn
cH:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(cj == 1) != 0 {
		goto cI
	}
cJ:
	l4 = m.G1
	if l4 == 0 {
		goto cK
	}
s:
	me = m.G1
	if me == 1 {
		aW = bw
		aX = bx
		aY = aM
		aZ = by
		a0 = aN
		a6 = a5
		a7 = aE
		a8 = aF
		a1 = 3
		goto l
	}
	goto aC
cr:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 20
	lF = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(aT)))
	lH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aa = lG
	ci = lK
	ad = lH
	gi = lI
	bz = lJ
	goto cs
t:
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = gx
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 4
	ma = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = gu
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = gw
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 20
	goto s
ct:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	cj = lR
	goto cu
cv:
	bA = gi
	goto cw
cx:
	if bA != 0 {
		gq = aa
		gr = bA
		gs = bz
		goto cH
	}
	bB = base.B2i32(10 < uint32(ad))
	goto cy
cz:
	if bB != 0 {
		gj = ad & 2147483640
		bC = gj + 8
		bD = gj
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(aa)+11)) = uint8(ad)
	ck = aa
	gm = bB
	gn = bz
	goto cF
cB:
	m.StepsLeft = c - 1
	lW = Fn5883(m, bC)
	a = m.M
	c = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		gu = aa
		gv = bC
		gw = bD
		gx = 0
		goto t
	}
	bE = lW
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bD - 2147483640
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE
	gl = bE
	goto cE
cG:
	gp = ad + 1
	if gp != 0 {
		goto cL
	}
cM:
	goto s
cL:
	base.MemoryCopy(m, ck, ci, gp)
	goto cM
cI:
	m.StepsLeft = c - 1
	Fn43(m)
	a = m.M
	c = m.StepsLeft
	gt = 1
	l3 = m.G1
	if l3 == gt {
		gu = gq
		gv = gr
		gw = gs
		gx = gt
		goto t
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	k = b + 20
	ae = b + 8
	mg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gB = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	if gB < 0 {
		goto cN
	}
	gC = gB
cO:
	if gC != 0 {
		goto cP
	}
cQ:
	mn = int32(*(*int8)(unsafe.Add(a, uint32(b)+19)))
	if mn < 0 {
		goto cR
	}
cS:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gP == 0 {
		goto cT
	}
	cJ = base.I64_extend_i32_u(gP) | base.I64_extend_i32_u(cq)<<32
u:
	mp = int32(*(*int8)(unsafe.Add(a, uint32(b)+43)))
	if mp < 0 {
		goto cU
	}
cV:
	mr = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if mr < 0 {
		goto cW
	}
cX:
	mt = int32(*(*int8)(unsafe.Add(a, uint32(b)+91)))
	if mt < 0 {
		goto cY
	}
cZ:
	m.G0 = b + 96
	m.StepsLeft = c
	return cJ
cN:
	gC = mg
	goto cO
cP:
	m.StepsLeft = c - 1
	Fn41(m, k, 10)
	a = m.M
	c = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gD = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	if gD < 0 {
		goto c0
	}
	gE = gD
c1:
	m.StepsLeft = c - 1
	Fn41(m, k, base.I64_extend_i32_u(gE))
	a = m.M
	c = m.StepsLeft
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(ae)+11)))
	mj = base.B2i32(bF < 0)
	if bF < 0 {
		goto c2
	}
	af = bF
c3:
	mk = *(*int32)(unsafe.Add(a, uint32(ae)))
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl != 0 {
		goto c4
	}
	gM = 128
	if af <= gM {
		goto c5
	}
	cn = af
c6:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cn
	m.StepsLeft = c - 1
	gN = Fn6052(m, cn)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = gN
	ml = *(*int32)(unsafe.Add(a, uint32(k)+4))
	co = gN
	cp = ml
v:
	if af != 0 {
		goto c7
	}
c8:
	mm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = mm + af
	goto cQ
c0:
	gE = mh
	goto c1
c2:
	af = mi
	goto c3
c4:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gG+af <= gF {
		co = cl
		cp = gG
		goto v
	}
	gH = cl
	gI = gF
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gJ = gI << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = gJ
	m.StepsLeft = c - 1
	cm = Fn6055(m, gH, gJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	gK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gK < gL+af {
		gH = cm
		gI = gK
		goto c9
	}
	co = cm
	cp = gL
	goto v
c5:
	cn = gM
	goto c6
c7:
	if bF < 0 {
		goto da
	}
	gO = ae
db:
	base.MemoryCopy(m, co+cp, gO, af)
	goto c8
da:
	gO = mk
	goto db
cR:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn6053(m, mo)
	a = m.M
	c = m.StepsLeft
	goto cS
cT:
	ij = 0
	if cq == 0 {
		cJ = ij
		goto u
	}
	m.StepsLeft = c - 1
	Fn6053(m, cq)
	a = m.M
	c = m.StepsLeft
	cJ = ij
	goto u
cU:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn6053(m, mq)
	a = m.M
	c = m.StepsLeft
	goto cV
cW:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn6053(m, ms)
	a = m.M
	c = m.StepsLeft
	goto cX
cY:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn6053(m, mu)
	a = m.M
	c = m.StepsLeft
	goto cZ
aF:
	aV = 0
	mw = m.G1
	mx = m.G1
	if mx == 2 {
		goto dc
	}
	gQ = 0
dd:
	if base.B2i32(mw == aV)|base.B2i32(gQ == 0) != 0 {
		goto de
	}
df:
	nD = m.G1
	if nD == 0 {
		goto dg
	}
dh:
	nJ = m.G1
	if nJ == 1 {
		aW = cr
		aX = cs
		aY = ct
		aZ = cu
		a0 = cv
		a6 = cK
		a7 = cL
		a8 = cM
		a1 = 4
		goto l
	}
	goto aG
di:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = 0
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	goto dh
dc:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 4
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	gQ = mD
	goto dd
de:
	mE = m.G1
	if mE == 2 {
		goto dj
	}
	gR = aV
dk:
	mL = m.G1
	if mL == 2 {
		goto dl
	}
	gS = aV
dm:
	mS = m.G1
	if mS == 0 {
		goto dn
	}
	cx = gR
do:
	mU = m.G1
	gT = 0
	if base.B2i32(mU == gT)|base.B2i32(gS == gT) != 0 {
		goto dp
	}
dq:
	nr = m.G1
	if nr == 0 {
		goto dr
	}
ds:
	nC = m.G1
	if nC == 1 {
		goto di
	}
	goto df
dj:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	gR = mK
	goto dk
dt:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	gY = 4
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + gY
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = cx
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + gY
	goto ds
dl:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	gS = mR
	goto dm
dn:
	mT = m.G0
	cw = mT - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = 16830562
	cx = cw
	goto do
dp:
	mV = m.G1
	if mV == 2 {
		goto du
	}
	gU = aV
	bG = cx
	cz = 16912112
dv:
	m3 = m.G1
	if m3 == 2 {
		goto dw
	}
	gV = aV
dx:
	na = m.G1
	if na == 0 {
		goto dy
	}
	cA = gU
dz:
	nd = m.G1
	gX = 0
	if base.B2i32(nd == gX)|base.B2i32(gV == gX) != 0 {
		goto dA
	}
dB:
	ng = m.G1
	if ng == 0 {
		goto dC
	}
dD:
	nq = m.G1
	if nq == 1 {
		goto dt
	}
	goto dq
du:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 12
	mZ = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	gU = m2
	bG = m1
	cz = m0
	goto dv
dE:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = 0
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	nm = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cz
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cA
	nn = m.G2
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = np + 12
	goto dD
dw:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	gV = m9
	goto dx
dy:
	nb = m.G0
	gW = nb - 16
	m.G0 = gW
	*(*int32)(unsafe.Add(a, uint32(gW)+12)) = bG
	nc = *(*int32)(unsafe.Add(a, _consts[10]))
	cA = nc
	goto dz
dA:
	m.StepsLeft = c - 1
	ne = Fn5876(m, cA, cz, bG)
	a = m.M
	c = m.StepsLeft
	nf = m.G1
	if nf == 1 {
		goto dE
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn215(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ft, fu, fv, fw, fx, G, fy, fz, fA, fB, fC, fD, fE, fF, fG int32
	var c, c0, a8, a9, s, t, A, c1, e, fH, fI, fJ, fK, fL, fM, fN int32
	var g, fO, fP, c2, ba, ag, fQ, c3, aE, ah, fR, c4, bb, ai, aj, fS int32
	var c5, bY, fT, c6, aF, fU, fV, fW, fX, fY, aG, fZ, f0, f1, f2, f3 int32
	var u, c7, c8, bZ, b0, f4, f5, f6, f7, f8, f9, ga, bc, gb, c9, bd int32
	var be, gc, da, gd, db, ge, gf, B, gg, bf, b1, bg, bh, gh, dc, dd int32
	var bi, bj, gi, de, gj, gk, df, gl, dg, b2, gm, gn, dh, gp, di, dj int32
	var b3, b4, gq, gr, gs, gt, dk, Y, gu, b5, b6, b7, b8, b9, gv, gw int32
	var gx, gy, gz, gA, aH, gB, gC, gD, gE, bk, gF, dl, gG, gH, dm, ca int32
	var H, gI, cb, gJ, cc, dn, h, v, bl, gK, gL, bm, gM, gN, gO, f int32
	var gP, gQ, gR, do, O, aI, gS, dp, gT, cd, gU, gV, gW, gX, gY, dq int32
	var gZ, g0, P, dr, g1, g2, g3, g4, g5, g6, g7, ds, g8, g9, dt, ha int32
	var du, ce, hb, hc, dv, hd, dw, he, hf, dx, hg, hh, dy, hi, hj, hk int32
	var hl, dz, dA, hm, dB, dC, hn, dD, dE, ho, hp, hq, hr, hs, ht, hu int32
	var hv, dF, hw, hx, hy, hz, hA, hB, hC, aJ, dG, hD, hE, hF, cf, hG int32
	var dH, dI, dJ, aK, aL, bn, dK, hH, cg, ak, bo, hI, ch, ci, hJ, hK int32
	var bp, hL, dL, dM, dN, cj, dO, dP, dQ, aM, aN, aO, bq, aP, hM, hN int32
	var dR, dS, aQ, ck, Z, aa, ab, ac, hO, hP, hQ, y, hR, hS, dT, aR int32
	var hT, dU, cl, hU, dV, dW, dX, al, am, d, ad, an, ao, i, hV, dY int32
	var hW, dZ, hX, hY, d0, hZ, h0, h1, d1, br, bs, I, C, h2, h3, h4 int32
	var aS, ap, h5, d2, bt, aq, bu, h6, d3, cm, h7, aT, h8, h9, ia, ib int32
	var ic, aU, id, ie, ig, ih, ii, w, d4, d5, cn, co, ij, ik, il, im int32
	var in, io, ip, bv, iq, d6, bw, bx, ir, d7, is, d8, it, iu, D, iv int32
	var by, cp, bz, bA, iw, d9, ea, bB, bC, ix, eb, iy, iz, ec, iA, ed int32
	var cq, iB, iC, ee, iD, ef, eg, cr, cs, iE, iF, iG, iH, eh, ae, iI int32
	var ct, cu, cv, cw, cx, iJ, iK, iL, iM, iN, iO, aV, iP, iQ, iR, iS int32
	var bD, iT, iU, iV, ei, iW, bE, J, cy, iX, bF, ej, ek, iY, iZ, K int32
	var i0, cz, el, aW, cA, em, i1, i2, i3, i4, i5, bG, cB, bH, aX, aY int32
	var cC, i6, bI, i7, i8, i9, ja, en, eo, bJ, jb, ep, bK, af, L, jc int32
	var eq, jd, cD, je, jf, jg, jh, ji, er, jj, jk, Q, es, jl, jm, jn int32
	var jo, jp, jq, jr, et, js, jt, eu, ju, ev, cE, jv, jw, ew, jx, ex int32
	var jy, jz, ey, jA, jB, ez, jC, jD, jE, jF, eA, eB, jG, eC, eD, jH int32
	var eE, eF, jI, jJ, jK, jL, jM, jN, jO, jP, eG, jQ, jR, jS, jT, jU int32
	var jV, jW, bL, aZ, eH, jX, jY, jZ, cF, eI, eJ, eK, eL, eM, a0, a1 int32
	var bM, j0, cG, bN, ar, j1, cH, cI, j2, j3, bO, j4, eN, eO, eP, cJ int32
	var eQ, eR, eS, bP, bQ, as, bR, at, j5, bS, bT, eT, eU, eV, x, au int32
	var bU, bV, j6, eW, E, j7, j8, a2, j9, av, a3, eX, ka, kb, aw, ax int32
	var eY, eZ, a4, e0, cK, e1, e2, cL, e3, a5, a6, e4, kc, e5, kd, cM int32
	var ay, cN, z, a7, e6, e7, cO, e8, bW, ke, e9, fa, fb, fc, fd, fe int32
	var az, aA, aB, aC, aD, kf, ff, fg, cP, cQ, cR, cS, cT, cU, cV, kg int32
	var R, S, T, U, V, W, X, kh, ki, kj, cW, fh, fi, fj, fk, fl int32
	var fm, kk, fn, kl, km, kn, ko, kp, fo, kq, kr, cX, fp, ks, kt, ku int32
	var kv, kw, kx, ky, fq, kz, kA, bX, kB, cY, cZ, kC, fr, kD, kE, kF int32
	var kG, kH, kI, kJ, kK, fs, kL, kM, kN, kO, kP, j, k, l, n, o int32
	var p, q, r, kQ, kR, kS, kT, kU, kV, N, kW, kX, kY int32
	_ = i0
	F = 0
	ft = m.G1
	if ft == 2 {
		goto B
	}
	c = l0
	c0 = F
	a8 = F
	a9 = F
	s = F
	t = F
	A = F
	c1 = F
	e = F
C:
	fH = m.G1
	if fH == 2 {
		goto D
	}
	g = F
E:
	fO = m.G1
	if fO == 0 {
		goto F
	}
	ba = c0
	ag = c1
G:
	fQ = m.G1
	if fQ == 0 {
		goto H
	}
	bb = ba
	ai = a8
	aj = a9
I:
	fS = m.G1
	if fS == 0 {
		goto J
	}
	bY = bb
K:
	fT = m.G1
	c6 = 0
	if base.B2i32(fT == c6)|base.B2i32(g == c6) != 0 {
		goto L
	}
M:
	bk = bY
r:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 1) != 0 {
		goto N
	}
O:
	gH = m.G1
	if gH == 0 {
		goto P
	}
	ca = bk
	H = aj
Q:
	gI = m.G1
	if gI == 0 {
		goto R
	}
	h = ca
	v = ai
	bl = A
S:
	gK = m.G1
	if gK == 0 {
		goto T
	}
	bm = bl
U:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 2) != 0 {
		goto V
	}
	f = H
W:
	gP = m.G1
	if gP == 0 {
		goto X
	}
	O = t
	aI = bm
Y:
	gS = m.G1
	if aI != 0 {
		goto Z
	}
	dp = 1
aa:
	if dp != 0 {
		goto ab
	}
ac:
	hD = m.G1
	if hD == 0 {
		goto ad
	}
	dH = s
	dI = aI
ae:
	dJ = v
	aK = dH
	aL = O
	bn = dI
	dK = e
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = m.G1
	if hH == 0 {
		goto ag
	}
	ak = dJ
	bo = dK
ah:
	hI = m.G1
	if hI == 0 {
		goto ai
	}
	ci = bo
aj:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 4) != 0 {
		goto ak
	}
al:
	bp = ci
s:
	hL = m.G1
	if hL == 0 {
		goto am
	}
	dO = aK
	dP = aL
	dQ = bn
an:
	aM = ak
	aN = dO
	aO = dP
	bq = dQ
	aP = bp
l:
	hM = m.G1
	if hM == 0 {
		goto ao
	}
	aQ = aM
	ck = f
	Z = aN
	aa = aO
	ab = bq
	ac = aP
ap:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(g == 5) != 0 {
		goto aq
	}
	y = ck
ar:
	hR = m.G1
	if hR == 0 {
		goto as
	}
	dW = h
	dX = aQ
at:
	al = dW
	am = dX
	d = y
	ad = Z
	an = aa
	ao = ab
	i = ac
g:
	hV = m.G1
	if hV == 0 {
		goto au
	}
	br = al
	bs = am
	I = an
	C = ao
av:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
ax:
	h4 = m.G1
	if h4 == 0 {
		goto ay
	}
	bt = br
	aq = bs
	bu = ad
az:
	h6 = m.G1
	if h6 == 0 {
		goto aA
	}
	cm = bt
aB:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 7) != 0 {
		goto aC
	}
aD:
	bD = cm
t:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(g == 8) != 0 {
		goto aE
	}
aF:
	iV = m.G1
	if iV == 0 {
		goto aG
	}
	bE = bD
	J = aq
	cy = bu
aH:
	iX = m.G1
	if iX == 0 {
		goto aI
	}
	bH = bE
	aX = J
	aY = cy
	cC = I
aJ:
	i6 = m.G1
	if i6 == 0 {
		goto aK
	}
	bI = bH
aL:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(g == 9) != 0 {
		goto aM
	}
aN:
	i9 = m.G1
	if i9 == 0 {
		goto aO
	}
	en = aY
aP:
	eo = bI
	bJ = en
aQ:
	jb = m.G1
	if jb == 0 {
		goto aR
	}
	bK = eo
	af = cC
	L = C
aS:
	jc = m.G1
	if bK != 0 {
		goto aT
	}
	eq = 1
aU:
	if eq != 0 {
		goto aV
	}
aW:
	jX = m.G1
	if jX == 0 {
		goto aX
	}
	eJ = bK
	eK = bJ
aY:
	eL = eJ
	eM = aX
	a0 = eK
	a1 = af
	bM = L
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if j0 == 0 {
		goto a0
	}
	bN = eL
	ar = eM
a1:
	j1 = m.G1
	if j1 == 0 {
		goto a2
	}
	cI = bN
a3:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(g == 11) != 0 {
		goto a4
	}
a5:
	bO = cI
u:
	j4 = m.G1
	if j4 == 0 {
		goto a6
	}
	eQ = a0
	eR = a1
	eS = bM
a7:
	bP = bO
	bQ = ar
	as = eQ
	bR = eR
	at = eS
m:
	j5 = m.G1
	if j5 == 0 {
		goto a8
	}
	eV = bP
	x = bQ
	au = as
	bU = bR
	bV = at
a9:
	j6 = m.G1
	if j6 == 0 {
		goto ba
	}
	fa = eV
	fb = x
	fc = au
	fd = bU
	fe = bV
bb:
	az = fa
	aA = fb
	aB = fc
	aC = fd
	aD = fe
h:
	kf = m.G1
	if kf == 0 {
		goto bc
	}
	fg = az
bd:
	cP = fg
	cQ = aA
	cR = d
	cS = aB
	cT = aC
	cU = aD
	cV = i
v:
	kg = m.G1
	if kg == 0 {
		goto be
	}
	R = cP
	S = cQ
	T = cR
	U = cS
	V = cT
	W = cU
	X = cV
d:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(g == 12) != 0 {
		goto bf
	}
bg:
	kj = m.G1
	if kj == 0 {
		goto bh
	}
	cW = R
	fh = S
	fi = T
	fj = U
	fk = V
	fl = W
	fm = X
bi:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 13) != 0 {
		goto bj
	}
bk:
	kP = m.G1
	if kP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 36
	fx = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(G)))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(G)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c = fy
	c0 = fz
	a8 = fA
	a9 = fG
	s = fB
	t = fC
	A = fD
	c1 = fE
	e = fF
	goto C
a:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = r
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = q
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 36
	m.StepsLeft = b
	return 0
D:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	g = fN
	goto E
F:
	fP = m.G0
	c2 = fP - 16
	m.G0 = c2
	ba = base.B2i32(c == 0)
	ag = c2
	goto G
H:
	if ba != 0 {
		R = ba
		S = a8
		T = a9
		U = s
		V = t
		W = A
		X = e
		goto d
	}
	c3 = c & 3
	if c3 != 0 {
		R = c3
		S = a8
		T = a9
		U = s
		V = t
		W = A
		X = e
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = aE & 31
	fR = base.B2i32(ah == 27)
	if ah == 27 {
		R = fR
		S = ah
		T = aE
		U = s
		V = t
		W = A
		X = e
		goto d
	}
	c4 = aE & 2048
	if c4 != 0 {
		R = c4
		S = ah
		T = aE
		U = s
		V = t
		W = A
		X = e
		goto d
	}
	bb = base.B2i32(ah != 5)
	ai = ah
	aj = aE
	goto I
J:
	if bb != 0 {
		bk = bb
		goto r
	}
	c5 = base.B2i32(aj&49152 == 0)
	if aj&49152 == 0 {
		bk = c5
		goto r
	}
	bY = c5
	goto K
L:
	aF = 0
	fU = m.G1
	if fU == 2 {
		goto bm
	}
	u = c
	c7 = aF
	c8 = aF
	bZ = aF
	b0 = aF
bn:
	f4 = m.G1
	if f4 == 2 {
		goto bo
	}
	bc = aF
bp:
	gb = m.G1
	if gb == 0 {
		goto bq
	}
	bd = c7
	be = c8
br:
	gc = m.G1
	if be != 0 {
		goto bs
	}
	da = 1
bt:
	if da == 0 {
		Y = bd
		goto e
	}
	gd = m.G1
	db = 0
	if base.B2i32(gd == db)|base.B2i32(bc == db) != 0 {
		goto bu
	}
bv:
	gf = m.G1
	if gf == 0 {
		goto bw
	}
	bf = bd
	b1 = be
	bg = bZ
	bh = b0
bx:
	gh = m.G1
	if gh == 0 {
		goto by
	}
	bi = bf
	bj = b1
bz:
	gi = m.G1
	if bj != 0 {
		goto bA
	}
	de = 1
bB:
	if de != 0 {
		goto bC
	}
	b2 = bi
bD:
	gm = m.G1
	if gm == 0 {
		goto bE
	}
	di = b2
	dj = bj
bF:
	b3 = di
	b4 = dj
bG:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bc == 2) != 0 {
		goto bH
	}
bI:
	gs = m.G1
	if gs == 0 {
		goto bJ
	}
	dk = b3
bK:
	Y = dk
e:
	gu = m.G1
	if gu == 0 {
		goto bL
	}
w:
	gE = m.G1
	if gE == 1 {
		j = bY
		k = ai
		l = aj
		n = s
		o = t
		p = A
		q = e
		r = 0
		goto a
	}
	goto M
bm:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	u = fZ
	c7 = f3
	c8 = f0
	bZ = f2
	b0 = f1
	goto bn
n:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = b9
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = u
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = b7
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	goto w
bo:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bc = ga
	goto bp
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	bd = c9
	be = base.B2i32(c9&1074321408 == 0)
	goto br
bs:
	da = gc
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn3983(m, u)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		b5 = bd
		b6 = be
		b7 = bZ
		b8 = b0
		b9 = 0
		goto n
	}
	goto bv
bw:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B&8192 == 0 {
		Y = B
		goto e
	}
	if B&1073745920 == 0 {
		Y = B
		goto e
	}
	if u == 0 {
		Y = B
		goto e
	}
	if u&3 != 0 {
		Y = B
		goto e
	}
	if B&31 == 27 {
		Y = B
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bf = B
	b1 = 1
	bg = base.B2i32(uint32(B&532676608) < 12582912)
	bh = gg
	goto bx
by:
	if bg != 0 {
		b3 = bf
		b4 = b1
		goto bG
	}
	dc = 127
	dd = int32(uint32(bf)>>22) & dc
	bi = dd
	bj = base.B2i32(dd != dc)
	goto bz
bA:
	de = gi
	goto bB
bC:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bc == 1) != 0 {
		goto bM
	}
	dg = bi
bN:
	b2 = dg
	goto bD
bM:
	m.StepsLeft = b - 1
	gk = Fn604(m, u)
	a = m.M
	b = m.StepsLeft
	df = 1
	gl = m.G1
	if gl == df {
		b5 = bi
		b6 = bj
		b7 = bg
		b8 = bh
		b9 = df
		goto n
	}
	dg = gk
	goto bN
bE:
	m.StepsLeft = b - 1
	gn = Fn611(m, b2)
	a = m.M
	b = m.StepsLeft
	dh = gn + 12
	gp = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = dh
	dj = gp
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn3975(m, u, bh, 0, b4)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		b5 = b3
		b6 = b4
		b7 = bg
		b8 = bh
		b9 = 2
		goto n
	}
	goto bI
bJ:
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	dk = gt
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(u))) = Y & -3145729
	goto w
N:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	dl = 1
	gG = m.G1
	if gG == dl {
		j = bk
		k = ai
		l = aj
		n = s
		o = t
		p = A
		q = e
		r = dl
		goto a
	}
	goto O
P:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = dm & 8192
	H = dm
	goto Q
R:
	if ca == 0 {
		goto bO
	}
	gJ = base.B2i32(H&4128768 == 0)
	if H&4128768 == 0 {
		cP = gJ
		cQ = ai
		cR = H
		cS = s
		cT = t
		cU = A
		cV = e
		goto v
	}
	cc = int32(uint32(H)>>15) & 127
bP:
	dn = cc << 2
	h = cc
	v = dn
	bl = base.B2i32(base.B2i32(uint32(dn+8) < 321) == 0)
	goto S
bO:
	cb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1 < cb {
		cc = cb
		goto bP
	}
	cP = cb
	cQ = ai
	cR = H
	cS = s
	cT = t
	cU = A
	cV = e
	goto v
T:
	if bl != 0 {
		aQ = v
		ck = H
		Z = s
		aa = t
		ab = bl
		ac = e
		goto ap
	}
	gL = *(*int32)(unsafe.Add(a, _consts[11]))
	bm = gL
	goto U
V:
	m.StepsLeft = b - 1
	gN = Fn169(m, bm, h)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = h
		k = v
		l = H
		n = s
		o = t
		p = bm
		q = e
		r = 2
		goto a
	}
	f = gN
	goto W
X:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gQ&32 != 0 {
		goto bQ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	do = gR
bR:
	O = do
	aI = base.B2i32(uint32(h) < 33)
	goto Y
bQ:
	do = c + 8
	goto bR
Z:
	dp = gS
	goto aa
ab:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 3) != 0 {
		goto bS
	}
bT:
	hA = m.G1
	if hA == 0 {
		goto bU
	}
	goto ac
bS:
	cd = 0
	gU = m.G1
	if gU == 2 {
		goto bV
	}
	P = f
	dr = cd
bW:
	g1 = m.G1
	if g1 == 2 {
		goto bX
	}
	ds = cd
bY:
	g8 = m.G1
	if g8 == 0 {
		goto bZ
	}
	du = cd
	ce = dr
b0:
	hb = m.G1
	if hb == 0 {
		goto b1
	}
b2:
	hh = m.G1
	dy = 0
	if base.B2i32(hh == dy)|base.B2i32(ds == dy) != 0 {
		goto b3
	}
b4:
	hj = m.G1
	if hj == 0 {
		goto b
	}
b5:
	hk = m.G1
	if hk == 0 {
		goto b6
	}
b:
	hz = m.G1
	if hz == 1 {
		j = h
		k = v
		l = f
		n = s
		o = O
		p = aI
		q = e
		r = 3
		goto a
	}
	goto bT
bV:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 8
	gY = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	P = gZ
	dr = g0
	goto bW
b7:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = P
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = ce
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	goto b
bX:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	ds = g7
	goto bY
bZ:
	g9 = *(*int32)(unsafe.Add(a, _consts[12]))
	dt = *(*int32)(unsafe.Add(a, uint32(g9+552)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dt+13))))
	du = base.B2i32(ha&8 == 0)
	ce = dt
	goto b0
b1:
	if du != 0 {
		goto b5
	}
	hc = *(*int32)(unsafe.Add(a, uint32(P&-65536)))
	dv = P & 65535
	hd = base.I32_div_u_s(dv, int32(640))
	dw = hc + hd<<2
	he = *(*int32)(unsafe.Add(a, uint32(dw+456)))
	hf = base.I32_div_u_s(dv, int32(20))
	dx = int32(1) << (uint(hf) % 32)
	if he&dx == 0 {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(dw+1280)))
	if hg&dx != 0 {
		goto b
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1503(m, ce, P)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto b7
	}
	goto b4
b6:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if hl&32 == 0 {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P&-65536)))
	dA = P & 65535
	hm = base.I32_div_u_s(dA, int32(640))
	dB = dz + hm<<2 + 1692
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	hn = base.I32_div_u_s(dA, int32(20))
	dD = int32(1) << (uint(hn) % 32)
	if dC&dD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = int32(int64(dD) | int64(dC))
	dE = dz + 12
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	hp = ho | 2
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(hp)
	goto b
bU:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hB&32 != 0 {
		goto b8
	}
	hC = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aJ = hC
b9:
	if 1073741824 <= uint32(h) {
		cW = h
		fh = v
		fi = f
		fj = aJ
		fk = O
		fl = aI
		fm = e
		goto bi
	}
	dG = base.B2i32(v == 0)
	if v == 0 {
		aM = v
		aN = aJ
		aO = O
		bq = dG
		aP = e
		goto l
	}
	base.MemoryCopy(m, aJ, O, v)
	aM = v
	aN = aJ
	aO = O
	bq = dG
	aP = e
	goto l
b8:
	aJ = f + 8
	goto b9
ad:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if hE&32 != 0 {
		goto ca
	}
	hF = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cf = hF
cb:
	hG = base.B2i32(h == 0)
	if h == 0 {
		aM = v
		aN = cf
		aO = O
		bq = hG
		aP = e
		goto l
	}
	dH = cf
	dI = h
	goto ae
ca:
	cf = f + 8
	goto cb
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	ak = cg
	bo = base.B2i32(cg == 0)
	goto ah
ai:
	if bo != 0 {
		bp = bo
		goto s
	}
	ch = ak & 3
	if ch != 0 {
		bp = ch
		goto s
	}
	ci = ch
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1499(m, f, ak)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		j = h
		k = ak
		l = f
		n = aK
		o = aL
		p = bn
		q = ci
		r = 4
		goto a
	}
	goto al
am:
	dL = 4
	dM = aK + dL
	dN = aL + dL
	cj = bn - 1
	if cj != 0 {
		dJ = ak
		aK = dM
		aL = dN
		bn = cj
		dK = bp
		goto af
	}
	dO = dM
	dP = dN
	dQ = cj
	goto an
ao:
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = hN & -4161537
	dS = dR | h<<15
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	al = dS
	am = aM
	d = f
	ad = aN
	an = aO
	ao = dR
	i = aP
	goto g
aq:
	m.StepsLeft = b - 1
	hP = Fn189(m, c)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		j = h
		k = aQ
		l = ck
		n = Z
		o = aa
		p = ab
		q = ac
		r = 5
		goto a
	}
	y = hP
	goto ar
as:
	hS = base.B2i32(y == 0)
	if y == 0 {
		al = hS
		am = aQ
		d = y
		ad = Z
		an = aa
		ao = ab
		i = ac
		goto g
	}
	dT = y & 3
	if dT != 0 {
		al = dT
		am = aQ
		d = y
		ad = Z
		an = aa
		ao = ab
		i = ac
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	hT = base.B2i32(aR&31 == 27)
	if aR&31 == 27 {
		al = hT
		am = aR
		d = y
		ad = Z
		an = aa
		ao = ab
		i = ac
		goto g
	}
	dU = aR & 2048
	if dU != 0 {
		al = dU
		am = aR
		d = y
		ad = Z
		an = aa
		ao = ab
		i = ac
		goto g
	}
	cl = y + 12
	hU = *(*int32)(unsafe.Add(a, uint32(cl)))
	dV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = dV
	dW = dV
	dX = cl
	goto at
au:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY&8192 != 0 {
		goto cc
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dZ = hW
cd:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hX&32 != 0 {
		goto ce
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	d0 = hY
cf:
	hZ = *(*int32)(unsafe.Add(a, _consts[13]))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+8)))
	m.StepsLeft = b - 1
	h1 = Fn4896(m, h0)
	a = m.M
	b = m.StepsLeft
	if h1 != 0 {
		goto cg
	}
	d1 = 102
ch:
	br = ag + 8
	bs = d0
	I = dZ
	C = d1
	goto av
cc:
	dZ = int32(uint32(dY)>>15) & 127
	goto cd
ce:
	d0 = d + 8
	goto cf
cg:
	d1 = 101
	goto ch
aw:
	m.StepsLeft = b - 1
	Fn4743(m, bs, I, 4, C, br)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		j = br
		k = bs
		l = d
		n = ad
		o = I
		p = C
		q = i
		r = 6
		goto a
	}
	goto ax
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = aS & 31
	h5 = base.B2i32(ap == 27)
	if ap == 27 {
		R = h5
		S = aS
		T = d
		U = ap
		V = I
		W = C
		X = i
		goto d
	}
	d2 = aS & 2048
	if d2 != 0 {
		R = d2
		S = aS
		T = d
		U = ap
		V = I
		W = C
		X = i
		goto d
	}
	bt = base.B2i32(ap != 5)
	aq = aS
	bu = ap
	goto az
aA:
	if bt != 0 {
		bD = bt
		goto t
	}
	d3 = base.B2i32(aq&49152 == 0)
	if aq&49152 == 0 {
		bD = d3
		goto t
	}
	cm = d3
	goto aB
aC:
	aT = 0
	h8 = m.G1
	if h8 == 2 {
		goto ci
	}
	w = c
	d4 = aT
	d5 = aT
	cn = aT
	co = aT
cj:
	ij = m.G1
	if ij == 2 {
		goto ck
	}
	bv = aT
cl:
	iq = m.G1
	if iq == 0 {
		goto cm
	}
	bw = d4
	bx = d5
cn:
	ir = m.G1
	if bx != 0 {
		goto co
	}
	d7 = 1
cp:
	if d7 == 0 {
		ae = bw
		goto f
	}
	is = m.G1
	d8 = 0
	if base.B2i32(is == d8)|base.B2i32(bv == d8) != 0 {
		goto cq
	}
cr:
	iu = m.G1
	if iu == 0 {
		goto cs
	}
	by = bw
	cp = bx
	bz = cn
	bA = co
ct:
	iw = m.G1
	if iw == 0 {
		goto cu
	}
	bB = by
	bC = cp
cv:
	ix = m.G1
	if bC != 0 {
		goto cw
	}
	eb = 1
cx:
	if eb != 0 {
		goto cy
	}
	cq = bB
cz:
	iB = m.G1
	if iB == 0 {
		goto cA
	}
	ef = cq
	eg = bC
cB:
	cr = ef
	cs = eg
cC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(bv == 2) != 0 {
		goto cD
	}
cE:
	iG = m.G1
	if iG == 0 {
		goto cF
	}
	eh = cr
cG:
	ae = eh
f:
	iI = m.G1
	if iI == 0 {
		goto cH
	}
x:
	iS = m.G1
	if iS == 1 {
		j = cm
		k = aq
		l = d
		n = bu
		o = I
		p = C
		q = i
		r = 7
		goto a
	}
	goto aD
ci:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 20
	ic = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(aU)))
	ie = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	w = id
	d4 = ii
	d5 = ie
	cn = ih
	co = ig
	goto cj
o:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = cx
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = cv
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 20
	goto x
ck:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	bv = ip
	goto cl
cm:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	bw = d6
	bx = base.B2i32(d6&1074321408 == 0)
	goto cn
co:
	d7 = ir
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn3983(m, w)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		ct = bw
		cu = bx
		cv = cn
		cw = co
		cx = 0
		goto o
	}
	goto cr
cs:
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if D&8192 == 0 {
		ae = D
		goto f
	}
	if D&1073745920 == 0 {
		ae = D
		goto f
	}
	if w == 0 {
		ae = D
		goto f
	}
	if w&3 != 0 {
		ae = D
		goto f
	}
	if D&31 == 27 {
		ae = D
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	by = D
	cp = 1
	bz = base.B2i32(uint32(D&532676608) < 12582912)
	bA = iv
	goto ct
cu:
	if bz != 0 {
		cr = by
		cs = cp
		goto cC
	}
	d9 = 127
	ea = int32(uint32(by)>>22) & d9
	bB = ea
	bC = base.B2i32(ea != d9)
	goto cv
cw:
	eb = ix
	goto cx
cy:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bv == 1) != 0 {
		goto cI
	}
	ed = bB
cJ:
	cq = ed
	goto cz
cI:
	m.StepsLeft = b - 1
	iz = Fn604(m, w)
	a = m.M
	b = m.StepsLeft
	ec = 1
	iA = m.G1
	if iA == ec {
		ct = bB
		cu = bC
		cv = bz
		cw = bA
		cx = ec
		goto o
	}
	ed = iz
	goto cJ
cA:
	m.StepsLeft = b - 1
	iC = Fn611(m, cq)
	a = m.M
	b = m.StepsLeft
	ee = iC + 12
	iD = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = ee
	eg = iD
	goto cB
cD:
	m.StepsLeft = b - 1
	Fn3975(m, w, bA, 0, cs)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		ct = cr
		cu = cs
		cv = bz
		cw = bA
		cx = 2
		goto o
	}
	goto cE
cF:
	iH = *(*int32)(unsafe.Add(a, uint32(w)))
	eh = iH
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(w))) = ae & -3145729
	goto x
aE:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		j = bD
		k = aq
		l = d
		n = bu
		o = I
		p = C
		q = i
		r = 8
		goto a
	}
	goto aF
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = base.B2i32(ei&8192 == 0)
	J = iW
	cy = ei
	goto aH
aI:
	if bE != 0 {
		eV = bE
		x = J
		au = cy
		bU = I
		bV = C
		goto a9
	}
	if J&4096 == 0 {
		aW = J
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bF == 0 {
		K = J
		goto i
	}
	if bF&3 != 0 {
		K = J
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ej&31 == 27 {
		K = J
		goto i
	}
	if ej&2048 != 0 {
		K = J
		goto i
	}
	ek = bF + 12
	iY = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = iY - 1
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	K = iZ
i:
	i0 = base.B2i32(K&31 == 27)
	if K&31 == 27 {
		aW = K
		goto p
	}
	cz = K & -4097
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if K&31 == 27 {
		aW = cz
		goto p
	}
	el = cz | 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = el
	aW = el
p:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	em = int32(uint32(cA)>>15) & 127
	if aW&8192 != 0 {
		goto cK
	}
	if aW&16777216 != 0 {
		goto cL
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bG = i5
	cB = cA
y:
	bH = base.B2i32(em <= bG)
	aX = bG
	aY = cB
	cC = em
	goto aJ
cK:
	i1 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1))))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = int32(uint32(i2-8) >> 2)
	cB = i3
	goto y
cL:
	i4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bG = i4
	cB = cA
	goto y
aK:
	if bH != 0 {
		eo = bH
		bJ = aY
		goto aQ
	}
	bI = int32(uint32(aY)>>15) & 127
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn182(m, c, bI)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = bI
		k = aX
		l = d
		n = aY
		o = cC
		p = C
		q = i
		r = 9
		goto a
	}
	goto aN
aO:
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	en = ja
	goto aP
aR:
	ep = int32(uint32(bJ)>>15) & 127
	bK = base.B2i32(uint32(ep) < 33)
	af = d + 8
	L = ep
	goto aS
aT:
	eq = jc
	goto aU
aV:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(g == 10) != 0 {
		goto cM
	}
cN:
	jU = m.G1
	if jU == 0 {
		goto cO
	}
	goto aW
cM:
	cD = 0
	je = m.G1
	if je == 2 {
		goto cP
	}
	Q = c
	es = cD
cQ:
	jl = m.G1
	if jl == 2 {
		goto cR
	}
	et = cD
cS:
	js = m.G1
	if js == 0 {
		goto cT
	}
	ev = cD
	cE = es
cU:
	jv = m.G1
	if jv == 0 {
		goto cV
	}
cW:
	jB = m.G1
	ez = 0
	if base.B2i32(jB == ez)|base.B2i32(et == ez) != 0 {
		goto cX
	}
cY:
	jD = m.G1
	if jD == 0 {
		goto c
	}
cZ:
	jE = m.G1
	if jE == 0 {
		goto c0
	}
c:
	jT = m.G1
	if jT == 1 {
		j = bK
		k = aX
		l = d
		n = bJ
		o = af
		p = L
		q = i
		r = 10
		goto a
	}
	goto cN
cP:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 8
	ji = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(ji)))
	jj = *(*int32)(unsafe.Add(a, uint32(er)))
	jk = *(*int32)(unsafe.Add(a, uint32(er)+4))
	Q = jj
	es = jk
	goto cQ
c1:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = 0
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = Q
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = cE
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 8
	goto c
cR:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	et = jr
	goto cS
cT:
	jt = *(*int32)(unsafe.Add(a, _consts[12]))
	eu = *(*int32)(unsafe.Add(a, uint32(jt+552)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eu+13))))
	ev = base.B2i32(ju&8 == 0)
	cE = eu
	goto cU
cV:
	if ev != 0 {
		goto cZ
	}
	jw = *(*int32)(unsafe.Add(a, uint32(Q&-65536)))
	ew = Q & 65535
	jx = base.I32_div_u_s(ew, int32(640))
	ex = jw + jx<<2
	jy = *(*int32)(unsafe.Add(a, uint32(ex+456)))
	jz = base.I32_div_u_s(ew, int32(20))
	ey = int32(1) << (uint(jz) % 32)
	if jy&ey == 0 {
		goto c
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ex+1280)))
	if jA&ey != 0 {
		goto c
	}
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn1503(m, cE, Q)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		goto c1
	}
	goto cY
c0:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if jF&32 == 0 {
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Q&-65536)))
	eB = Q & 65535
	jG = base.I32_div_u_s(eB, int32(640))
	eC = eA + jG<<2 + 1692
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	jH = base.I32_div_u_s(eB, int32(20))
	eE = int32(1) << (uint(jH) % 32)
	if eD&eE != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = int32(int64(eE) | int64(eD))
	eF = eA + 12
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	jJ = jI | 2
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(jJ)
	goto c
cO:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jV&32 != 0 {
		goto c2
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bL = jW
c3:
	aZ = L << 2
	eH = base.B2i32(aZ == 0)
	if aZ == 0 {
		bP = eH
		bQ = bL
		as = aZ
		bR = af
		at = L
		goto m
	}
	base.MemoryCopy(m, bL, af, aZ)
	bP = eH
	bQ = bL
	as = aZ
	bR = af
	at = L
	goto m
c2:
	bL = c + 8
	goto c3
aX:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jY&32 != 0 {
		goto c4
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cF = jZ
c5:
	eI = base.B2i32(L == 0)
	if L == 0 {
		bP = eI
		bQ = aX
		as = cF
		bR = af
		at = L
		goto m
	}
	eJ = eI
	eK = cF
	goto aY
c4:
	cF = c + 8
	goto c5
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cG
	bN = base.B2i32(cG == 0)
	ar = cG
	goto a1
a2:
	if bN != 0 {
		bO = bN
		goto u
	}
	cH = ar & 3
	if cH != 0 {
		bO = cH
		goto u
	}
	cI = cH
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1499(m, c, ar)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		j = cI
		k = ar
		l = d
		n = a0
		o = a1
		p = bM
		q = i
		r = 11
		goto a
	}
	goto a5
a6:
	eN = 4
	eO = a0 + eN
	eP = a1 + eN
	cJ = bM - 1
	if cJ != 0 {
		eL = bO
		eM = ar
		a0 = eO
		a1 = eP
		bM = cJ
		goto aZ
	}
	eQ = eO
	eR = eP
	eS = cJ
	goto a7
a8:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&8192 == 0 {
		eU = int32(uint32(bS)>>15) & 127
		*(*int32)(unsafe.Add(a, uint32(c+8))) = eU
		az = eU
		aA = bS
		aB = as
		aC = bT
		aD = at
		goto h
	}
	eT = bT&-4161537 | bS&4161536
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	az = eT
	aA = bS
	aB = as
	aC = bT
	aD = at
	goto h
ba:
	if x&8192 == 0 {
		goto c6
	}
	if x&31 == 27 {
		a5 = au
		a6 = bV
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x & -4169729
	a5 = au
	a6 = bV
j:
	e4 = 16
	kc = *(*int32)(unsafe.Add(a, uint32(d+e4)))
	e5 = 8
	*(*int32)(unsafe.Add(a, uint32(c+e5))) = bU
	*(*int32)(unsafe.Add(a, uint32(c+e4))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(d+e5)))
	cM = a5
	ay = a6
	cN = kd
z:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cN
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if d == 0 {
		goto A
	}
	if d&3 != 0 {
		goto A
	}
	a7 = base.B2i32(z&31 == 27)
	if a7 == 0 {
		goto c7
	}
	cO = z
c8:
	e8 = cO & -4161537
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	az = e8
	aA = z
	aB = a7
	aC = cO
	aD = ay
	goto h
c9:
	if x&4096 != 0 {
		goto da
	}
	if E == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, _consts[12]))
	if eY != 0 {
		goto db
	}
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
q:
	a5 = au
	a6 = E
	goto j
c6:
	eW = 16
	E = *(*int32)(unsafe.Add(a, uint32(c+eW)))
	j7 = *(*int32)(unsafe.Add(a, uint32(d+eW)))
	if E != j7 {
		goto c9
	}
	if x&31 != 27 {
		goto dc
	}
	a2 = au
dd:
	if a2&8192 != 0 {
		cM = a2
		ay = E
		cN = int32(uint32(a2)>>15) & 127
		goto z
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cM = a2
	ay = E
	cN = j9
	goto z
dc:
	*(*int32)(unsafe.Add(a, uint32(c))) = x & -12289
	j8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = j8
	goto dd
da:
	av = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if av == 0 {
		aw = x
		ax = E
		goto k
	}
	if av&3 != 0 {
		aw = x
		ax = E
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if a3&31 == 27 {
		aw = x
		ax = a3
		goto k
	}
	if a3&2048 != 0 {
		aw = x
		ax = a3
		goto k
	}
	eX = av + 12
	ka = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = ka - 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = kb
	ax = a3
k:
	if aw&31 == 27 {
		a5 = av
		a6 = ax
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw & -4097
	a5 = av
	a6 = ax
	goto j
db:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY+552)))
	m.StepsLeft = b - 1
	a4 = Fn6057(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, E)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto q
	}
	e0 = eZ + 4
	cK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if uint32(cK) < uint32(a4) {
		goto de
	}
	e1 = a4
df:
	*(*int32)(unsafe.Add(a, uint32(e0))) = cK - e1
	e2 = eZ + 632
	cL = *(*int32)(unsafe.Add(a, uint32(e2)))
	if uint32(cL) < uint32(a4) {
		goto dg
	}
	e3 = a4
dh:
	*(*int32)(unsafe.Add(a, uint32(e2))) = cL - e3
	goto q
de:
	e1 = cK
	goto df
dg:
	e3 = cL
	goto dh
di:
	bW = z & -4171777
	*(*int32)(unsafe.Add(a, uint32(d))) = bW | 8192
	ke = base.B2i32(z&31 == 27)
	if z&31 == 27 {
		az = ke
		aA = z
		aB = a7
		aC = bW
		aD = ay
		goto h
	}
	e9 = bW | 10240
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	fa = e9
	fb = z
	fc = a7
	fd = bW
	fe = ay
	goto bb
c7:
	e7 = z & -2049
	*(*int32)(unsafe.Add(a, uint32(d))) = e7
	if a7 == 0 {
		goto di
	}
	cO = e7
	goto c8
A:
	e6 = z & -4161537
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	az = e6
	aA = z
	aB = cM
	aC = bU
	aD = ay
	goto h
bc:
	ff = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ff
	fg = ff
	goto bd
be:
	m.G0 = ag + 16
	m.StepsLeft = b
	return c
bf:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	ki = m.G1
	if ki == 1 {
		j = R
		k = S
		l = T
		n = U
		o = V
		p = W
		q = X
		r = 12
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	fn = 0
	kl = m.G1
	if kl == 2 {
		goto dj
	}
	cX = 4
	fp = fn
dk:
	ks = m.G1
	if ks == 2 {
		goto dl
	}
	fq = fn
dm:
	kz = m.G1
	if kz == 0 {
		goto dn
	}
	cY = cX
	cZ = fp
do:
	kC = m.G1
	fr = 0
	if base.B2i32(kC == fr)|base.B2i32(fq == fr) != 0 {
		goto dp
	}
dq:
	kE = m.G1
	if kE == 0 {
		goto dr
	}
ds:
	kO = m.G1
	if kO == 1 {
		j = cW
		k = fh
		l = fi
		n = fj
		o = fk
		p = fl
		q = fm
		r = 13
		goto a
	}
	goto bk
dj:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 8
	kp = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(fo)))
	kr = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	cX = kq
	fp = kr
	goto dk
dt:
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = 0
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 4
	kK = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = cY
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = cZ
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 8
	goto ds
dl:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 4
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	fq = ky
	goto dm
dn:
	kA = m.G0
	bX = kA - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX))) = cX
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = cW
	kB = *(*int32)(unsafe.Add(a, _consts[14]))
	cY = kB
	cZ = bX
	goto do
dp:
	m.StepsLeft = b - 1
	Fn1016(m, cY, 16898163, cZ)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		goto dt
	}
	goto dq
dr:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn242(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e0, e1, e2, e3, e4, C, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, h, D, c, cN, aO, aP, aQ, cO, e, g, ff, fg, fh, fi, fj int32
	var fk, fl, i, fm, fn, aR, bP, fo, fp, fq, aS, d, fr, fs, bQ, X int32
	var cP, ft, bR, bS, ap, fu, cQ, cR, fv, aq, bT, fw, bU, ar, cS, fx int32
	var cT, cU, cV, cW, cX, cY, aT, j, bV, l, k, as, fy, bW, cZ, bX int32
	var fz, c0, fA, c1, aU, at, au, fB, c2, c3, fC, fD, aV, fE, c4, c5 int32
	var c6, P, fF, bY, av, fG, aW, fH, fI, fJ, c7, fK, c8, Q, fL, fM int32
	var c9, fN, bZ, b0, b1, fO, da, db, dc, dd, b2, de, df, fP, aX, dg int32
	var aY, fQ, b3, aZ, dh, di, dj, dk, dl, b4, b5, fR, fS, fT, dm, Y int32
	var Z, aa, R, fU, dn, ab, a0, z, fV, a1, fW, do, aw, ax, ay, az int32
	var a2, fX, dp, b6, fY, aA, fZ, f0, f1, f2, f3, aB, f4, f5, f6, f7 int32
	var f8, A, dq, dr, b7, b8, f9, ga, gb, gc, gd, ge, gf, a3, gg, ds int32
	var a4, a5, gh, dt, gi, du, gj, gk, E, gl, a6, b9, a7, a8, gm, dv int32
	var dw, a9, ba, gn, dx, gp, gq, dy, gr, dz, ca, gs, gt, dA, gu, dB int32
	var dC, cb, cc, gv, gw, gx, gy, dD, S, gz, cd, ce, cf, cg, ch, gA int32
	var gB, gC, gD, gE, gF, aC, gG, gH, gI, gJ, bb, gK, gL, gM, dE, dF int32
	var ac, aD, I, gN, dG, ci, f, K, gO, gP, gQ, gR, bc, gS, cj, gT int32
	var ck, cl, bd, cm, gU, dH, gV, gW, gX, cn, gY, gZ, aE, dI, aF, dJ int32
	var dK, dL, dM, dN, dO, co, dP, dQ, dR, dS, dT, dU, dV, cp, dW, ad int32
	var dX, dY, dZ, cq, d0, d1, g0, cr, be, d2, cs, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, bf, aG, aH, bg, aI, g1, aJ, ec, ed, ee, ef, eg int32
	var eh, ei, ej, T, ae, F, ek, U, V, el, g2, bh, aK, g3, em, g4 int32
	var ct, g5, g6, g7, g8, g9, cu, ha, hb, hc, aL, en, eo, hd, he, hf int32
	var hg, hh, hi, hj, cv, hk, hl, hm, bi, cw, hn, ep, ho, hp, B, hq int32
	var hr, hs, eq, ht, hu, er, es, cx, et, hv, eu, ev, ew, ex, hw, hx int32
	var hy, hz, hA, hB, cy, hC, hD, hE, ey, hF, ez, bj, hG, hH, hI, W int32
	var hJ, eA, hK, hL, eB, bk, hM, cz, cA, hN, hO, bl, hP, eC, eD, bm int32
	var eE, eF, eG, eH, eI, hQ, cB, bn, bo, bp, bq, br, bs, bt, hR, hS int32
	var bu, hT, hU, hV, af, ag, ah, ai, aj, ak, al, am, hW, hX, hY, aM int32
	var bv, bw, bx, by, bz, bA, bB, hZ, eJ, h0, h1, aN, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, h2, h3, h4, bM, n, L, eK, eL, bN, eM int32
	var an, eN, eO, eP, h5, ao, h6, cC, eQ, cD, cE, eR, eS, cF, cG, cH int32
	var cI, G, eT, eU, eV, cJ, cK, cL, cM, eW, eX, eY, eZ, h7, h8, N int32
	var O, h9, o, p, q, r, s, t, u, v, w, x, y, ia, ib, ic int32
	var id, ie, ig, H, ih, ii, ij int32
	var bO int64
	J = 0
	e0 = m.G1
	if e0 == 2 {
		goto r
	}
	h = l0
	D = l1
	c = l2
	cN = J
	aO = J
	aP = J
	aQ = J
	cO = J
	e = J
	g = J
s:
	ff = m.G1
	if ff == 2 {
		goto t
	}
	i = J
u:
	fm = m.G1
	if fm == 0 {
		goto v
	}
	aS = cN
	d = cO
w:
	fr = m.G1
	if fr == 0 {
		goto x
	}
	aT = h
	j = D
	bV = aS
	l = aO
	k = aP
	as = aQ
y:
	fy = m.G1
	if fy == 0 {
		goto z
	}
	aU = aT
	at = bV
	au = as
A:
	fB = m.G1
	c2 = 0
	if base.B2i32(fB == c2)|base.B2i32(i == c2) != 0 {
		goto B
	}
	aV = aU
C:
	fE = m.G1
	if aV != 0 {
		goto D
	}
	c4 = 1
E:
	if c4 == 0 {
		dn = aV
		ab = at
		a0 = l
		z = au
		goto F
	}
	c5 = aV
	c6 = at
	P = au
G:
	fF = m.G1
	if fF == 0 {
		goto H
	}
	bY = c5
	av = c6
I:
	fG = m.G1
	if fG == 0 {
		goto J
	}
	aW = bY
K:
	fH = m.G1
	if fH|aW != 0 {
		goto L
	}
	Q = l >> 1
M:
	fL = m.G1
	if fL == 0 {
		goto N
	}
	db = Q
	dc = av
	dd = l
O:
	b2 = db
	de = dc
	df = dd
P:
	fP = m.G1
	if fP == 0 {
		goto Q
	}
R:
	aX = b2
	dg = de
	aY = df
S:
	fQ = m.G1
	if fQ == 0 {
		goto T
	}
	b4 = aX
	b5 = dg
U:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	dm = b4
W:
	Y = b5
	Z = aY
	aa = P
	R = dm
d:
	fU = m.G1
	if fU == 0 {
		goto X
	}
Y:
	dn = R
	ab = Y
	a0 = Z
	z = aa
F:
	fV = m.G1
	if fV != 0 {
		goto Z
	}
	a1 = base.B2i32(c == 0)
aa:
	fW = m.G1
	if fW == 0 {
		goto ab
	}
	ay = a1
	az = ab
	a2 = a0
ac:
	fX = m.G1
	if fX == 0 {
		goto ad
	}
	b6 = ay
ae:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 3) != 0 {
		goto af
	}
ag:
	bb = b6
h:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(i == 4) != 0 {
		goto ah
	}
ai:
	gM = m.G1
	if gM == 0 {
		goto aj
	}
	ac = bb
	aD = az
	I = a2
ak:
	gN = m.G1
	if gN == 0 {
		goto al
	}
	ci = ac
	f = aD
	K = k
am:
	gO = m.G1
	if gO == 0 {
		goto an
	}
	bd = ci
	cm = z
ao:
	gU = m.G1
	if bd != 0 {
		goto ap
	}
	dH = 1
aq:
	if dH != 0 {
		goto ar
	}
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	d7 = bd
	d8 = I
	d9 = K
	ea = cm
	eb = e
au:
	bf = d7
	aG = d8
	aH = d9
	bg = ea
	aI = eb
f:
	g1 = m.G1
	if g1 == 0 {
		goto av
	}
	ef = bf
	eg = j
	eh = aG
	ei = aH
	ej = bg
	T = aI
	ae = g
aw:
	F = ef
	ek = eg
	U = eh
	V = ei
	el = ej
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ay
	}
	bh = ek
	aK = el
az:
	g3 = m.G1
	if aK != 0 {
		goto aA
	}
	em = 1
aB:
	if em != 0 {
		goto aC
	}
	bj = bh
aD:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(i == 7) != 0 {
		goto aE
	}
	W = bj
aF:
	hJ = m.G1
	if hJ == 0 {
		goto aG
	}
	bk = aK
aH:
	hM = m.G1
	if hM == 0 {
		goto aI
	}
	cA = bk
aJ:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(i == 8) != 0 {
		goto aK
	}
aL:
	bl = cA
i:
	hP = m.G1
	if hP == 0 {
		goto aM
	}
	eF = F
	eG = W
	eH = U
	eI = V
aN:
	hQ = m.G1
	if hQ == 0 {
		N = c
		O = d
		goto b
	}
	cB = eF
	bn = eG
	bo = f
	bp = eH
	bq = eI
	br = bl
	bs = T
	bt = ae
j:
	hR = m.G1
	if hR == 0 {
		goto aO
	}
	bu = cB
aP:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(i == 9) != 0 {
		goto aQ
	}
aR:
	hV = m.G1
	if hV == 0 {
		goto aS
	}
	af = bu
	ag = bn
	ah = bo
	ai = bp
	aj = bq
	ak = br
	al = bs
	am = bt
e:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(i == 10) != 0 {
		goto aT
	}
aU:
	hY = m.G1
	if hY == 0 {
		goto aV
	}
	aM = af
	bv = ag
	bw = ah
	bx = ai
	by = aj
	bz = ak
	bA = al
	bB = am
k:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(i == 11) != 0 {
		goto aW
	}
aX:
	h1 = m.G1
	if h1 == 0 {
		goto aY
	}
	aN = aM
	bC = bv
	bD = c
	bE = bw
	bF = bx
	bG = by
	bH = bz
	bI = d
	bJ = i
	bK = bA
	bL = bB
l:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(bJ == 12) != 0 {
		goto aZ
	}
a0:
	h4 = m.G1
	if h4 == 0 {
		goto a1
	}
	bM = aN
	n = bC
	L = bD
	eK = bE
	eL = bF
	bN = bG
	eM = bH
	an = bI
	eN = bJ
	eO = bK
	eP = bL
a2:
	h5 = m.G1
	if h5 == 0 {
		goto a3
	}
	eW = bM
	eX = eK
	eY = eL
	eZ = bN
a4:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(eN == 13) != 0 {
		goto a5
	}
a6:
	N = L
	O = an
b:
	h9 = m.G1
	if h9 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 40
	e4 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fc = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fd = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fe = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h = e5
	D = fe
	c = e6
	cN = e7
	aO = e8
	aP = e9
	aQ = fa
	cO = fb
	e = fc
	g = fd
	goto s
a:
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = y
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 4
	ig = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = x
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 40
	m.StepsLeft = b
	return 0
t:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	i = fl
	goto u
v:
	fn = m.G0
	aR = fn - 16
	m.G0 = aR
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bP
	fo = *(*int32)(unsafe.Add(a, _consts[13]))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+8)))
	m.StepsLeft = b - 1
	fq = Fn4896(m, fp)
	a = m.M
	b = m.StepsLeft
	aS = base.B2i32(base.B2i32(fq != bP) == 0)
	d = aR
	goto w
x:
	if aS == 0 {
		goto a8
	}
	cQ = 1
	if h <= 0 {
		aM = h
		bv = D
		bw = cQ
		bx = aO
		by = aP
		bz = aQ
		bA = e
		bB = g
		goto k
	}
	cR = 2
	if h != 1 {
		goto a9
	}
	aq = cQ
	bT = cR
ba:
	if uint32(h) <= uint32(aq) {
		bU = cR
		ar = aq
		goto bb
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aq<<2+D)))
	bU = fw
	ar = aq + 1
bb:
	cS = base.B2i32(ar != h)
	if ar != h {
		aM = h
		bv = D
		bw = cS
		bx = bT
		by = bU
		bz = ar
		bA = e
		bB = g
		goto k
	}
	fx = *(*int32)(unsafe.Add(a, uint32(D)))
	cT = h
	cU = cS
	cV = bT
	cW = bU
	cX = ar
	cY = fx
bc:
	aT = cT - 1
	j = cY
	bV = cU
	l = cV
	k = cW
	as = cX
	goto y
a8:
	if h < 0 {
		aN = h
		bC = D
		bD = c
		bE = aS
		bF = aO
		bG = aP
		bH = aQ
		bI = d
		bJ = i
		bK = e
		bL = g
		goto l
	}
	if h == 0 {
		goto bd
	}
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	bQ = fs
	X = 1
be:
	if uint32(h) <= uint32(X) {
		goto bf
	}
	cP = X << 2
	ft = *(*int32)(unsafe.Add(a, uint32(cP+D)))
	bR = cP
	bS = ft
	ap = X + 1
bg:
	fu = base.B2i32(h != ap)
	if h != ap {
		aN = h
		bC = fu
		bD = c
		bE = bR
		bF = bQ
		bG = bS
		bH = ap
		bI = d
		bJ = i
		bK = e
		bL = g
		goto l
	}
	cT = h + 1
	cU = bR
	cV = bQ
	cW = bS
	cX = ap
	cY = 10
	goto bc
bd:
	bQ = 2
	X = 0
	goto be
bf:
	bR = X
	bS = 2
	ap = X
	goto bg
a9:
	fv = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aq = 2
	bT = fv
	goto ba
z:
	switch aT - 1 {
	case 0:
		goto bh
	case 1:
		c5 = aT
		c6 = bV
		P = as
		goto G
	default:
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bW
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = base.B2i32(cZ&8192 == bW)
	if bX == bW {
		goto bi
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Y = bX
	Z = l
	aa = as
	R = fz
	goto d
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0&8192 != 0 {
		goto bj
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	c1 = fA
bk:
	aU = c1
	at = d + 12
	au = d + 8
	goto A
bi:
	Y = bX
	Z = l
	aa = as
	R = int32(uint32(cZ)>>15) & 127
	goto d
bj:
	c1 = int32(uint32(c0)>>15) & 127
	goto bk
B:
	c3 = 1
	m.StepsLeft = b - 1
	fC = Fn3267(m, l, at, au, aU, c3)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == c3 {
		o = aU
		p = j
		q = c
		r = at
		s = l
		t = k
		u = au
		v = d
		w = e
		x = g
		y = 0
		goto a
	}
	aV = fC
	goto C
D:
	c4 = fE
	goto E
H:
	bY = 0
	av = base.B2i32(l == 2)
	goto I
J:
	if av != 0 {
		b2 = bY
		de = av
		df = l
		goto P
	}
	aW = base.B2i32(l&1 == 0)
	goto K
L:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(i == 1) != 0 {
		goto bl
	}
	c8 = aW
bm:
	Q = c8
	goto M
bl:
	m.StepsLeft = b - 1
	fJ = Fn2657(m, l)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	fK = m.G1
	if fK == c7 {
		o = aW
		p = j
		q = c
		r = av
		s = l
		t = k
		u = P
		v = d
		w = e
		x = g
		y = c7
		goto a
	}
	c8 = fJ
	goto bm
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	fM = base.B2i32(0 <= Q)
	if 0 <= Q {
		aX = Q
		dg = fM
		aY = l
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c9&8192 != 0 {
		goto bn
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bZ = fN
bo:
	b0 = bZ + Q
	b1 = 0
	fO = base.B2i32(b1 < b0)
	if b1 < b0 {
		goto bp
	}
	da = b1
bq:
	db = da
	dc = fO
	dd = bZ
	goto O
bn:
	bZ = int32(uint32(c9)>>15) & 127
	goto bo
bp:
	da = b0
	goto bq
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	goto R
T:
	b3 = base.B2i32(k != 2)
	if b3 == 0 {
		goto br
	}
	dj = 1
	dk = 0
	dl = base.B2i32(k&dj == dk)
	if dl == dk {
		Y = b3
		Z = aY
		aa = P
		R = k >> (uint(dj) % 32)
		goto d
	}
	b4 = dl
	b5 = b3
	goto U
br:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ&8192 == 0 {
		di = *(*int32)(unsafe.Add(a, uint32(c+8)))
		Y = di
		Z = aZ
		aa = P
		R = di - aX
		goto d
	}
	dh = int32(uint32(aZ)>>15) & 127
	Y = dh
	Z = aZ
	aa = P
	R = dh - aX
	goto d
V:
	m.StepsLeft = b - 1
	fS = Fn2657(m, k)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		o = b4
		p = j
		q = c
		r = b5
		s = aY
		t = k
		u = P
		v = d
		w = e
		x = g
		y = 2
		goto a
	}
	dm = fS
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	goto Y
Z:
	a1 = dn
	goto aa
ab:
	if a1 != 0 {
		af = a1
		ag = j
		ah = ab
		ai = a0
		aj = k
		ak = z
		al = e
		am = g
		goto e
	}
	do = c & 3
	if do != 0 {
		af = do
		ag = j
		ah = ab
		ai = a0
		aj = k
		ak = z
		al = e
		am = g
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = aw & 31
	if ax == 27 {
		af = aw
		ag = j
		ah = ab
		ai = ax
		aj = k
		ak = z
		al = e
		am = g
		goto e
	}
	if aw&2048 != 0 {
		af = aw
		ag = j
		ah = ab
		ai = ax
		aj = k
		ak = z
		al = e
		am = g
		goto e
	}
	ay = aw
	az = base.B2i32(ax != 5)
	a2 = ax
	goto ac
ad:
	if az != 0 {
		bb = ay
		goto h
	}
	dp = base.B2i32(ay&49152 == 0)
	if ay&49152 == 0 {
		bb = dp
		goto h
	}
	b6 = dp
	goto ae
af:
	aA = 0
	fZ = m.G1
	if fZ == 2 {
		goto bs
	}
	A = c
	dq = aA
	dr = aA
	b7 = aA
	b8 = aA
bt:
	f9 = m.G1
	if f9 == 2 {
		goto bu
	}
	a3 = aA
bv:
	gg = m.G1
	if gg == 0 {
		goto bw
	}
	a4 = dq
	a5 = dr
bx:
	gh = m.G1
	if a5 != 0 {
		goto by
	}
	dt = 1
bz:
	if dt == 0 {
		S = a4
		goto c
	}
	gi = m.G1
	du = 0
	if base.B2i32(gi == du)|base.B2i32(a3 == du) != 0 {
		goto bA
	}
bB:
	gk = m.G1
	if gk == 0 {
		goto bC
	}
	a6 = a4
	b9 = a5
	a7 = b7
	a8 = b8
bD:
	gm = m.G1
	if gm == 0 {
		goto bE
	}
	a9 = a6
	ba = b9
bF:
	gn = m.G1
	if ba != 0 {
		goto bG
	}
	dx = 1
bH:
	if dx != 0 {
		goto bI
	}
	ca = a9
bJ:
	gs = m.G1
	if gs == 0 {
		goto bK
	}
	dB = ca
	dC = ba
bL:
	cb = dB
	cc = dC
bM:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(a3 == 2) != 0 {
		goto bN
	}
bO:
	gx = m.G1
	if gx == 0 {
		goto bP
	}
	dD = cb
bQ:
	S = dD
c:
	gz = m.G1
	if gz == 0 {
		goto bR
	}
m:
	gJ = m.G1
	if gJ == 1 {
		o = b6
		p = j
		q = c
		r = az
		s = a2
		t = k
		u = z
		v = d
		w = e
		x = g
		y = 3
		goto a
	}
	goto ag
bs:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 20
	f3 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	A = f4
	dq = f8
	dr = f5
	b7 = f7
	b8 = f6
	goto bt
g:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = ch
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = A
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cf
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	goto m
bu:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	a3 = gf
	goto bv
bw:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	a4 = ds
	a5 = base.B2i32(ds&1074321408 == 0)
	goto bx
by:
	dt = gh
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn3983(m, A)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		cd = a4
		ce = a5
		cf = b7
		cg = b8
		ch = 0
		goto g
	}
	goto bB
bC:
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if E&8192 == 0 {
		S = E
		goto c
	}
	if E&1073745920 == 0 {
		S = E
		goto c
	}
	if A == 0 {
		S = E
		goto c
	}
	if A&3 != 0 {
		S = E
		goto c
	}
	if E&31 == 27 {
		S = E
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a6 = E
	b9 = 1
	a7 = base.B2i32(uint32(E&532676608) < 12582912)
	a8 = gl
	goto bD
bE:
	if a7 != 0 {
		cb = a6
		cc = b9
		goto bM
	}
	dv = 127
	dw = int32(uint32(a6)>>22) & dv
	a9 = dw
	ba = base.B2i32(dw != dv)
	goto bF
bG:
	dx = gn
	goto bH
bI:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(a3 == 1) != 0 {
		goto bS
	}
	dz = a9
bT:
	ca = dz
	goto bJ
bS:
	m.StepsLeft = b - 1
	gq = Fn604(m, A)
	a = m.M
	b = m.StepsLeft
	dy = 1
	gr = m.G1
	if gr == dy {
		cd = a9
		ce = ba
		cf = a7
		cg = a8
		ch = dy
		goto g
	}
	dz = gq
	goto bT
bK:
	m.StepsLeft = b - 1
	gt = Fn611(m, ca)
	a = m.M
	b = m.StepsLeft
	dA = gt + 12
	gu = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = dA
	dC = gu
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn3975(m, A, a8, 0, cc)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		cd = cb
		ce = cc
		cf = a7
		cg = a8
		ch = 2
		goto g
	}
	goto bO
bP:
	gy = *(*int32)(unsafe.Add(a, uint32(A)))
	dD = gy
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(A))) = S & -3145729
	goto m
ah:
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		o = bb
		p = j
		q = c
		r = az
		s = a2
		t = k
		u = z
		v = d
		w = e
		x = g
		y = 4
		goto a
	}
	goto ai
aj:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE < 0 {
		N = c
		O = d
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = dE
	aD = base.B2i32(536870910 < dF)
	I = dF
	goto ak
al:
	if aD != 0 {
		cB = ac
		bn = j
		bo = aD
		bp = I
		bq = k
		br = z
		bs = e
		bt = g
		goto j
	}
	if 536870911-I < ac {
		cB = ac
		bn = j
		bo = aD
		bp = I
		bq = k
		br = z
		bs = e
		bt = g
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = base.B2i32(dG&8192 == 0)
	f = ac + I
	K = dG
	goto am
an:
	if ci == 0 {
		goto bU
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gS = base.B2i32(f <= bc)
	if f <= bc {
		bf = bc
		aG = I
		aH = K
		bg = gS
		aI = e
		goto f
	}
	cj = K & 16777216
	if cj != 0 {
		ck = bc
		cl = cj
		goto n
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ck = gT
	cl = cj
n:
	bd = base.B2i32(f < ck)
	cm = cl
	goto ao
bU:
	gP = base.B2i32(f <= int32(uint32(K)>>15)&127)
	if f <= int32(uint32(K)>>15)&127 {
		bf = gP
		aG = I
		aH = K
		bg = z
		aI = e
		goto f
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(gQ))))
	ck = int32(uint32(gR-8) >> 2)
	cl = z
	goto n
ap:
	dH = gU
	goto aq
ar:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(i == 5) != 0 {
		goto bV
	}
bW:
	goto as
bV:
	m.StepsLeft = b - 1
	Fn182(m, c, f)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		o = bd
		p = j
		q = c
		r = f
		s = I
		t = K
		u = cm
		v = d
		w = e
		x = g
		y = 5
		goto a
	}
	goto bW
at:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn&8192 != 0 {
		goto bX
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aE = gY
	dI = gZ
bY:
	aF = f - aE
	dJ = 0
	dK = base.B2i32(aF == dJ)
	if dK == dJ {
		goto bZ
	}
	cr = aF
	be = cn
	d2 = aE
	cs = dK
b0:
	if be&8192 != 0 {
		goto b1
	}
	d6 = c + 8
	*(*int32)(unsafe.Add(a, uint32(d6))) = f
	d7 = d6
	d8 = cr
	d9 = be
	ea = d2
	eb = cs
	goto au
bX:
	aE = int32(uint32(cn)>>15) & 127
	dI = c + 8
	goto bY
bZ:
	dL = aE<<2 + dI
	dM = aF & 7
	dN = 0
	dO = base.B2i32(dM == dN)
	if dO == dN {
		goto b2
	}
	dV = dL
	cp = aF
b3:
	dW = base.B2i32(4294967288 < uint32(aE-f))
	if dW == 0 {
		goto b4
	}
	d0 = cp
	d1 = dW
b5:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = d0
	be = g0
	d2 = d1
	cs = dO
	goto b0
b2:
	co = dL
	dP = aF
	dQ = dM
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = 2
	dR = co + 4
	dS = 1
	dT = dP - dS
	dU = dQ - dS
	if dU != 0 {
		co = dR
		dP = dT
		dQ = dU
		goto b6
	}
	dV = dR
	cp = dT
	goto b3
b4:
	ad = dV
	dX = cp
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ad))) = bO
	*(*int64)(unsafe.Add(a, uint32(ad+24))) = bO
	*(*int64)(unsafe.Add(a, uint32(ad+16))) = bO
	dY = 8
	dZ = ad + dY
	*(*int64)(unsafe.Add(a, uint32(dZ))) = bO
	cq = dX - dY
	if cq != 0 {
		ad = ad + 32
		dX = cq
		goto b7
	}
	d0 = cq
	d1 = dZ
	goto b5
b1:
	d3 = be & -4161537
	d4 = f << 15
	d5 = d3 | d4
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	bf = d3
	aG = cr
	aH = d5
	bg = d4
	aI = cs
	goto f
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ec = base.B2i32(j != 10)
	if j != 10 {
		bM = aJ
		n = j
		L = c
		eK = f
		eL = aG
		bN = aH
		eM = ec
		an = d
		eN = i
		eO = aI
		eP = g
		goto a2
	}
	if f <= aJ {
		N = c
		O = d
		goto b
	}
	ed = 1
	ee = aJ << (uint(ed) % 32)
	ef = aJ
	eg = ee
	eh = ee | ed
	ei = aJ << 2
	ej = ec
	T = c + 8
	ae = c + 16
	goto aw
ay:
	bh = U
	aK = base.B2i32(0 <= F+1073741824)
	goto az
aA:
	em = g3
	goto aB
aC:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(i == 6) != 0 {
		goto b8
	}
	ez = bh
b9:
	bj = ez
	goto aD
b8:
	ct = 0
	g5 = m.G1
	if g5 == 2 {
		goto ca
	}
	aL = F
	en = ct
	eo = ct
cb:
	hd = m.G1
	if hd == 2 {
		goto cc
	}
	cv = ct
cd:
	hk = m.G1
	if hk == 0 {
		goto ce
	}
	bi = en
	cw = eo
cf:
	hn = m.G1
	ep = 0
	if base.B2i32(hn == ep)|base.B2i32(cv == ep) != 0 {
		goto cg
	}
	B = bi
ch:
	hq = m.G1
	if hq == 0 {
		goto ci
	}
cj:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(cv == 1) != 0 {
		goto ck
	}
cl:
	hu = m.G1
	if hu == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hF = m.G1
	if hF == 1 {
		o = F
		p = bh
		q = c
		r = f
		s = U
		t = V
		u = aK
		v = d
		w = T
		x = ae
		y = 6
		goto a
	}
	ez = ey
	goto b9
ca:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 12
	g9 = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(cu)))
	hb = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aL = ha
	en = hc
	eo = hb
	goto cb
p:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = ex
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aL
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = cw
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 12
	ey = 0
	goto o
cc:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cv = hj
	goto cd
ce:
	hl = *(*int32)(unsafe.Add(a, _consts[15]))
	hm = *(*int32)(unsafe.Add(a, _consts[13]))
	bi = hm
	cw = hl
	goto cf
cg:
	m.StepsLeft = b - 1
	ho = Fn1440(m, bi, cw, 10, 20)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		ew = bi
		ex = 0
		goto p
	}
	B = ho
	goto ch
ci:
	hr = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = hr&-253953 | 57344
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4765(m, B)
	a = m.M
	b = m.StepsLeft
	eq = 1
	ht = m.G1
	if ht == eq {
		ew = B
		ex = eq
		goto p
	}
	goto cl
cm:
	er = aL >> 31
	es = er ^ aL - er
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if cx&16384 != 0 {
		goto cn
	}
	hv = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = es
	eu = cx
	ev = 1
co:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ev
	if aL < 0 {
		goto cp
	}
cq:
	ey = B
	goto o
cn:
	et = cx&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	eu = et
	ev = es
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(B))) = eu & -8193
	goto cq
aE:
	m.StepsLeft = b - 1
	hH = Fn5057(m, bj)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		o = F
		p = bj
		q = c
		r = f
		s = U
		t = V
		u = aK
		v = d
		w = T
		x = ae
		y = 7
		goto a
	}
	W = hH
	goto aF
aG:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if eA&8192 == 0 {
		goto cr
	}
	if int32(uint32(eA)>>15)&127 <= F {
		N = c
		O = d
		goto b
	}
	eB = T
cs:
	*(*int32)(unsafe.Add(a, uint32(V+eB))) = W
	bk = base.B2i32(W == 0)
	goto aH
cr:
	hK = *(*int32)(unsafe.Add(a, uint32(T)))
	if hK <= F {
		N = c
		O = d
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	eB = hL
	goto cs
aI:
	if bk != 0 {
		bl = bk
		goto i
	}
	cz = W & 3
	if cz != 0 {
		bl = cz
		goto i
	}
	cA = cz
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1499(m, c, W)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		o = F
		p = W
		q = c
		r = f
		s = U
		t = V
		u = cA
		v = d
		w = T
		x = ae
		y = 8
		goto a
	}
	goto aL
aM:
	eC = V + 4
	eD = U + 2
	bm = F + 1
	eE = base.B2i32(f != bm)
	if f != bm {
		F = bm
		ek = eE
		U = eD
		V = eC
		el = bl
		goto ax
	}
	eF = bm
	eG = eE
	eH = eD
	eI = eC
	goto aN
aO:
	hS = *(*int32)(unsafe.Add(a, _consts[14]))
	bu = hS
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1016(m, bu, 16832925, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		o = bu
		p = bn
		q = c
		r = bo
		s = bp
		t = bq
		u = br
		v = d
		w = bs
		x = bt
		y = 9
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	m.StepsLeft = b - 1
	Fn1119(m, c)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		o = af
		p = ag
		q = c
		r = ah
		s = ai
		t = aj
		u = ak
		v = d
		w = al
		x = am
		y = 10
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	eJ = 1
	m.StepsLeft = b - 1
	Fn4903(m, aM, eJ, 3)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == eJ {
		o = aM
		p = bv
		q = c
		r = bw
		s = bx
		t = by
		u = bz
		v = d
		w = bA
		x = bB
		y = 11
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	Fn4903(m, aN, 0, 2)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		o = aN
		p = bC
		q = bD
		r = bE
		s = bF
		t = bG
		u = bH
		v = bI
		w = bK
		x = bL
		y = 12
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if bN&8192 != 0 {
		goto ct
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	cC = h6
cu:
	if ao == 0 {
		cK = bM
		cL = cC
		cM = bN
		goto q
	}
	eQ = cC + bM<<2
	cD = ao & 7
	if cD == 0 {
		goto cv
	}
	cE = eQ
	eR = cD
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = n
	eS = cE + 4
	cF = eR - 1
	if cF != 0 {
		cE = eS
		eR = cF
		goto cw
	}
	cG = eS
	cH = cF
	cI = ao & -8
cx:
	if uint32(ao) < 8 {
		cK = cG
		cL = cH
		cM = cI
		goto q
	}
	G = cG
	eT = cI
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G+28))) = n
	*(*int32)(unsafe.Add(a, uint32(G+24))) = n
	*(*int32)(unsafe.Add(a, uint32(G+20))) = n
	*(*int32)(unsafe.Add(a, uint32(G+16))) = n
	*(*int32)(unsafe.Add(a, uint32(G+12))) = n
	eU = 8
	*(*int32)(unsafe.Add(a, uint32(G+eU))) = n
	*(*int32)(unsafe.Add(a, uint32(G+4))) = n
	eV = G + 32
	cJ = eT - eU
	if cJ != 0 {
		G = eV
		eT = cJ
		goto cy
	}
	cK = eV
	cL = cH
	cM = cJ
q:
	if n == 0 {
		N = L
		O = an
		goto b
	}
	if n&3 != 0 {
		N = L
		O = an
		goto b
	}
	eW = cK
	eX = ao
	eY = cL
	eZ = cM
	goto a4
ct:
	cC = L + 8
	goto cu
cv:
	cG = eQ
	cH = cD
	cI = ao
	goto cx
a5:
	m.StepsLeft = b - 1
	Fn1499(m, L, n)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		o = eW
		p = n
		q = L
		r = eX
		s = eY
		t = eZ
		u = eM
		v = an
		w = eO
		x = eP
		y = 13
		goto a
	}
	goto a6
a7:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
}
func Fn313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, fL, fM, fN, fO, fP, D, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, ai, bp, O, ax, cs, dx, ct, ay, az, aA int32
	var aB, dy, cu, aC, aD, f5, f6, f7, f8, f9, ga, gb, f, gc, gd, dz int32
	var bq, aS, ge, gf, br, gg, gh, gi, cv, gj, cw, aT, ac, cx, dA, e int32
	var gk, aU, gl, dB, gm, dC, cy, dD, dE, dF, dG, c, g, aj, ao, dH int32
	var ap, d, G, U, B, bs, Y, gn, cz, gp, dI, gq, gr, dJ, dK, dL int32
	var bt, aV, aW, gs, dM, bu, gt, dN, gu, gv, gw, gx, gy, dO, gz, gA int32
	var bv, cA, gB, gC, gD, gE, gF, gG, gH, gI, dP, gJ, gK, dQ, gL, gM int32
	var gN, gO, gP, gQ, gR, dR, gS, gT, gU, dS, gV, dT, dU, aX, gW, gX int32
	var aY, dV, gY, gZ, dW, g0, cB, g1, aE, g2, g3, cC, g4, g5, g6, g7 int32
	var g8, g9, dX, ha, hb, bw, cD, hc, hd, he, hf, hg, hh, hi, hj, dY int32
	var hk, hl, dZ, hm, hn, ho, hp, hq, hr, hs, d0, ht, hu, hv, d1, hw int32
	var cE, hx, ad, aZ, bx, ae, cF, hy, hz, a0, by, hA, d2, hB, hC, hD int32
	var d3, a1, hE, ak, hF, bz, d4, cG, cH, aF, a2, hG, cI, hH, hI, hJ int32
	var hK, hL, cJ, hM, hN, hO, a3, d5, d6, hP, hQ, hR, hS, hT, hU, hV int32
	var cK, hW, hX, hY, bA, cL, hZ, d7, h0, h1, V, h2, h3, h4, d8, h5 int32
	var h6, d9, ea, cM, eb, h7, ec, ed, ee, ef, h8, h9, ia, ib, ic, id int32
	var cN, ie, ig, ih, eg, ii, a4, ij, ik, il, cO, im, aG, K, aq, al int32
	var in, cP, io, am, ar, ip, iq, ir, is, cQ, it, bB, iu, cR, cS, iv int32
	var iw, ix, eh, a5, aH, aI, aJ, aK, aL, aM, iy, iz, P, Z, aN, S int32
	var I, Q, L, iA, bC, iB, ei, bD, iC, iD, iE, iF, iG, iH, ej, iI int32
	var iJ, bE, cT, iK, iL, iM, iN, iO, iP, iQ, iR, ek, iS, iT, el, iU int32
	var iV, iW, iX, iY, iZ, i0, em, i1, i2, i3, en, i4, eo, ep, a6, i5 int32
	var i6, a7, eq, i7, i8, i9, cU, ja, aO, jb, cV, cW, jc, jd, je, jf int32
	var jg, jh, er, ji, jj, bF, cX, jk, jl, jm, jn, jo, jp, jq, jr, es int32
	var js, jt, et, ju, jv, jw, jx, jy, jz, jA, eu, jB, jC, jD, ev, jE int32
	var ew, bG, an, jF, bH, jG, jH, cY, cZ, jI, jJ, jK, af, ex, c0, ey int32
	var bI, ez, jL, eA, eB, eC, eD, eE, c1, eF, aa, J, jM, eG, c2, R int32
	var jN, eH, jO, jP, jQ, eI, jR, bJ, a8, jS, eJ, jT, jU, jV, eK, H int32
	var jW, c3, jX, jY, a9, jZ, eL, bK, j0, j1, j2, j3, j4, j5, eM, j6 int32
	var bL, j7, j8, j9, ka, kb, kc, kd, c4, ke, eN, kf, kg, kh, eO, eP int32
	var ki, eQ, kj, kk, kl, eR, km, kn, ko, kp, kq, kr, eS, ks, kt, ku int32
	var kv, kw, ba, kx, c5, ky, kz, kA, kB, kC, c6, kD, kE, eT, eU, kF int32
	var kG, kH, kI, kJ, kK, kL, c7, kM, kN, kO, bM, c8, kP, eV, kQ, kR int32
	var bb, kS, kT, eW, kU, kV, eX, eY, kW, kX, kY, kZ, k0, k1, c9, k2 int32
	var k3, k4, eZ, k5, da, k6, bN, bO, bP, k7, k8, db, k9, la, lb, lc int32
	var ld, dc, le, lf, e0, e1, lg, lh, li, lj, lk, ll, lm, dd, ln, lo int32
	var lp, bQ, de, lq, e2, lr, ls, bc, lt, lu, e3, lv, lw, e4, e5, lx int32
	var ly, lz, lA, lB, lC, df, lD, lE, lF, e6, lG, dg, lH, dh, bR, di int32
	var lI, lJ, bS, bT, bU, lK, bd, be, bf, bV, bg, bh, lL, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, lM, e7, e8, e9, fa, fb, fc int32
	var b8, b9, ca, cb, cc, cd, fd, ce, aP, cf, as, aQ, at, lN, lO, lP int32
	var fe, lQ, bi, bj, lR, ff, lS, lT, lU, fg, dj, lV, cg, bk, lW, ch int32
	var lX, fh, lY, lZ, dk, l3, l4, dl, fi, fj, dm, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, l5, ft, l6, l7, ag, l8, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, l9, ma, mb, mc, md, me, E, mf int32
	var mg, mh int32
	var dn, mi, mj, mk, w, x, C, do, ml, fu, fv, fw, fx, mm, fy, W float64
	var F, ah, dp, fz, dq, fA, fB, au, av, aw, T, ab, X, mn, dr, mo float64
	var aR, fC, fD, fE, fF, fG, ds, bl, mp, dt, ci, cj, mq, du, dv, dw float64
	var mr, fH, ck, cl, bm, bn, bo, cm, cn, co, cp, cq, cr, fI, fJ, fK float64
	var y, z, A float64
	N = 0
	dn = float64(0)
	fL = m.G1
	if fL == 2 {
		goto A
	}
	ai = l0
	bp = l1
	O = l2
	ax = N
	cs = N
	dx = N
	ct = N
	ay = N
	az = N
	aA = N
	aB = N
	dy = N
	cu = N
	aC = N
	aD = N
	w = dn
	x = dn
	C = dn
B:
	f5 = m.G1
	if f5 == 2 {
		goto C
	}
	f = N
D:
	gc = m.G1
	if gc == 0 {
		goto E
	}
	bq = dx
	aS = dy
F:
	ge = m.G1
	if ge == 0 {
		goto G
	}
	aT = bp
	ac = cs
	cx = bq
	dA = ct
	e = cu
H:
	gk = m.G1
	if gk == 0 {
		goto I
	}
	dD = cx
	dE = dA
	dF = ay
	dG = az
	c = aB
	g = aC
J:
	aj = ai
	ao = aT
	dH = ax
	ap = ac
	d = dD
	G = dE
	U = dF
	B = dG
	bs = aA
	Y = aD
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = m.G1
	if gn != 0 {
		goto L
	}
	cz = ao & 8192
M:
	gp = m.G1
	if gp == 0 {
		goto N
	}
	bt = ao
	aV = cz
	aW = bs
O:
	gs = m.G1
	if gs == 0 {
		goto P
	}
	bu = bt
Q:
	gt = m.G1
	dN = 0
	if base.B2i32(gt == dN)|base.B2i32(f == dN) != 0 {
		goto R
	}
	dT = ap
S:
	dU = bu
	aX = dT
T:
	gW = m.G1
	gX = m.G1
	if gX != 0 {
		goto U
	}
	aY = base.B2i32(B == 10)
V:
	if aY != 0 {
		goto W
	}
	dV = 1
X:
	if dV != 0 {
		goto Y
	}
	aE = aX
Z:
	g2 = m.G1
	if g2 == 0 {
		goto aa
	}
	cC = aj
ab:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 2) != 0 {
		goto ac
	}
	cE = aE
ad:
	hx = m.G1
	if hx == 0 {
		ag = cE
		goto b
	}
	ad = cC
	aZ = aY
	bx = aV
	ae = cE
	cF = aW
h:
	hy = m.G1
	if hy == 0 {
		goto ae
	}
	a0 = bx
	by = cF
af:
	hA = m.G1
	if by != 0 {
		goto ag
	}
	d2 = 1
ah:
	if d2 != 0 {
		goto ai
	}
	a1 = a0
aj:
	hE = m.G1
	if hE != 0 {
		goto ak
	}
	ak = base.B2i32(a1&1 == 0)
al:
	hF = m.G1
	if hF == 0 {
		goto am
	}
	cH = aZ
	aF = a1
	a2 = U
an:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
	a4 = cH
ap:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(f == 5) != 0 {
		goto aq
	}
	cO = ae
ar:
	im = m.G1
	if im == 0 {
		a5 = a4
		aH = aF
		aI = cO
		aJ = a2
		aK = B
		aL = ak
		aM = Y
		goto d
	}
	aG = a4
	K = aF
	aq = cO
	al = a2
as:
	in = m.G1
	if in == 0 {
		goto at
	}
	am = ak
	ar = Y
au:
	ip = m.G1
	if ip == 0 {
		goto av
	}
aw:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(f == 6) != 0 {
		goto ax
	}
	cQ = aq
ay:
	it = m.G1
	if it == 0 {
		a5 = aG
		aH = K
		aI = cQ
		aJ = al
		aK = B
		aL = am
		aM = ar
		goto d
	}
	bB = cQ
az:
	iu = m.G1
	if iu == 0 {
		goto aA
	}
	cS = aG
aB:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 7) != 0 {
		goto aC
	}
	eh = B
aD:
	a5 = cS
	aH = K
	aI = bB
	aJ = al
	aK = eh
	aL = am
	aM = ar
d:
	iy = m.G1
	if iy == 0 {
		goto aE
	}
	P = a5
	Z = aH
	aN = aI
	S = aJ
	I = aK
	Q = aL
	L = aM
i:
	iA = m.G1
	if iA != 0 {
		goto aF
	}
	bC = base.B2i32(S == 0)
aG:
	iB = m.G1
	if iB == 0 {
		goto aH
	}
	bD = bC
aI:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
	eo = aN
aK:
	ep = bD
	a6 = eo
aL:
	i5 = m.G1
	i6 = m.G1
	if i6 != 0 {
		goto aM
	}
	a7 = base.B2i32(I == 10)
aN:
	if a7 != 0 {
		goto aO
	}
	eq = 1
aP:
	if eq != 0 {
		goto aQ
	}
	aO = a6
aR:
	jb = m.G1
	if jb == 0 {
		goto aS
	}
	cW = a7
aT:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(f == 10) != 0 {
		goto aU
	}
	ew = aO
aV:
	bG = cW
	an = ew
e:
	jF = m.G1
	if jF != 0 {
		goto aW
	}
	bH = base.B2i32(L == 0)
aX:
	jG = m.G1
	if jG == 0 {
		goto aY
	}
	cZ = bH
	do = C
aZ:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(f == 11) != 0 {
		goto a0
	}
	fu = w
a1:
	jK = m.G1
	if jK != 0 {
		goto a2
	}
	af = O + 16
a3:
	ex = cZ
	c0 = Z
	ey = an
	bI = d
	ez = G
	fv = fu
	fw = x
	fx = do
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = m.G1
	if jL == 0 {
		goto a5
	}
	eB = ex
	eC = bI
	eD = ez
	fy = fw
a6:
	eE = eB
	c1 = c0
	eF = ey
	aa = eC
	J = eD
	W = fv
	F = fy
	ah = fx
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = m.G1
	if jM == 0 {
		goto a8
	}
	c2 = eE
	R = eF
	T = W
	ab = F
	X = ah
a9:
	jN = m.G1
	if jN == 0 {
		goto ba
	}
	bJ = c2
	a8 = c1
bb:
	jS = m.G1
	if bJ != 0 {
		goto bc
	}
	eJ = 1
bd:
	if eJ != 0 {
		goto be
	}
	H = a8
bf:
	jW = m.G1
	if jW != 0 {
		goto bg
	}
	c3 = base.B2i32(H == 0)
bh:
	jX = m.G1
	if jX == 0 {
		goto bi
	}
	bK = c3
bj:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(f == 13) != 0 {
		goto bk
	}
	ds = ab
bl:
	kw = m.G1
	if kw == 0 {
		bS = bK
		bT = H
		bU = R
		ck = T
		cl = ds
		goto j
	}
	ba = bK
	bl = ds
k:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(f == 14) != 0 {
		goto bm
	}
	da = R
bn:
	k6 = m.G1
	if k6 == 0 {
		bd = ba
		be = H
		bf = da
		bV = aa
		bg = J
		bh = af
		bm = T
		bn = bl
		bo = X
		goto f
	}
	bN = ba
	bO = H
	bP = da
	ci = bl
l:
	k7 = m.G1
	if k7 != 0 {
		goto bo
	}
	cj = base.F64_add(T, X)
bp:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(f == 15) != 0 {
		goto bq
	}
	dg = bP
br:
	lH = m.G1
	if lH == 0 {
		ag = dg
		goto b
	}
	dh = bN
	bR = bO
	di = dg
	dv = cj
	dw = ci
bs:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(f == 16) != 0 {
		goto bt
	}
	fH = dw
bu:
	bS = dh
	bT = bR
	bU = di
	ck = dv
	cl = fH
j:
	lK = m.G1
	if lK == 0 {
		goto bv
	}
	bd = bS
	be = bT
	bf = bU
	bV = aa
	bg = J
	bh = af
	bm = ck
	bn = cl
	bo = X
f:
	lL = m.G1
	if lL == 0 {
		e8 = bd
		e9 = P
		fa = be
		fb = bf
		fc = bg
		b8 = bh
		b9 = I
		ca = Q
		cb = c
		cc = g
		cd = L
		cp = bm
		cq = bn
		cr = bo
		fd = 1
		goto bw
	}
	bW = bd
	bX = P
	bY = be
	bZ = bf
	b0 = bV
	b1 = bg
	b2 = bh
	b3 = I
	b4 = Q
	b5 = c
	b6 = g
	b7 = L
	cm = bm
	cn = bn
	co = bo
g:
	lM = m.G1
	if lM != 0 {
		goto bx
	}
	e7 = 0
by:
	e8 = bW
	e9 = bX
	fa = bY
	fb = bZ
	fc = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
	cd = b7
	cp = cm
	cq = cn
	cr = co
	fd = e7
bw:
	ce = e8
	aP = e9
	cf = fa
	as = fb
	aQ = fd
	at = fc
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = m.G1
	if lN == 0 {
		goto bz
	}
	bi = ce
	bj = cf
bA:
	lR = m.G1
	if bi != 0 {
		goto bB
	}
	ff = 1
bC:
	if ff != 0 {
		goto bD
	}
	dj = bj
bE:
	lV = m.G1
	if lV == 0 {
		goto bF
	}
	cg = bi
	bk = dj
bG:
	lW = m.G1
	if lW == 0 {
		goto bH
	}
	ch = at
bI:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(f == 18) != 0 {
		goto bJ
	}
	dk = as
bK:
	l3 = m.G1
	if l3 == 0 {
		goto bL
	}
	dl = cg
	fi = aP
	fj = bk
	dm = dk
	fk = aQ
	fl = ch
	fm = b8
	fn = b9
	fo = ca
	fp = cb
	fq = e
	fr = cc
	fs = cd
	fI = cp
	fJ = cq
	fK = cr
bM:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(f == 19) != 0 {
		goto bN
	}
bO:
	l7 = m.G1
	if l7 == 0 {
		goto bP
	}
	ag = dm
b:
	l8 = m.G1
	if l8 == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 84
	fP = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(D)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(D)+24))
	mi = *(*float64)(unsafe.Add(a, uint32(D)+28))
	mj = *(*float64)(unsafe.Add(a, uint32(D)+36))
	fW = *(*int32)(unsafe.Add(a, uint32(D)+44))
	fX = *(*int32)(unsafe.Add(a, uint32(D)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(D)+52))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+56))
	mk = *(*float64)(unsafe.Add(a, uint32(D)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+68))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+72))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+76))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+80))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ai = fQ
	bp = f4
	O = fR
	ax = fS
	cs = fU
	dx = fT
	ct = fV
	ay = fW
	az = fX
	aA = fY
	aB = fZ
	dy = f0
	cu = f1
	aC = f2
	aD = f3
	w = mi
	x = mj
	C = mk
	goto B
a:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = v
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+28)) = y
	*(*float64)(unsafe.Add(a, uint32(E)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = r
	*(*float64)(unsafe.Add(a, uint32(E)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = u
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 84
	m.StepsLeft = b
	return 0
C:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	f = gb
	goto D
E:
	gd = m.G0
	dz = gd - 16
	m.G0 = dz
	bq = base.B2i32(2 <= uint32(ai))
	aS = dz
	goto F
G:
	if bq != 0 {
		dl = ai
		fi = bp
		fj = ax
		dm = cs
		fk = bq
		fl = ct
		fm = ay
		fn = az
		fo = aA
		fp = aB
		fq = cu
		fr = aC
		fs = aD
		fI = w
		fJ = x
		fK = C
		goto bM
	}
	if ai != 0 {
		goto bR
	}
	br = 1
bS:
	gg = *(*int32)(unsafe.Add(a, _consts[13]))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	m.StepsLeft = b - 1
	gi = Fn4896(m, gh)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if cv&8192 != 0 {
		goto bT
	}
	gj = *(*int32)(unsafe.Add(a, uint32(O+8)))
	cw = gj
bU:
	if cw == 0 {
		ag = br
		goto b
	}
	aT = cv
	ac = br
	cx = br & 1
	dA = cw
	e = base.B2i32(gi != 0)
	goto H
bR:
	gf = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = gf
	goto bS
bT:
	cw = int32(uint32(cv)>>15) & 127
	goto bU
I:
	if cx != 0 {
		goto bV
	}
	aU = 0
	gl = base.B2i32(ac == aU)
	if ac == aU {
		bW = ai
		bX = aT
		bY = ax
		bZ = ac
		b0 = gl
		b1 = aU
		b2 = ay
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		cm = w
		cn = x
		co = C
		goto g
	}
	dB = ac & 2
	if dB != 0 {
		bW = ai
		bX = aT
		bY = ax
		bZ = ac
		b0 = dB
		b1 = aU
		b2 = ay
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		cm = w
		cn = x
		co = C
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ac)))
	dC = gm&31 - 10
	switch dC {
	case 0, 5:
	default:
		bW = ai
		bX = aT
		bY = ax
		bZ = ac
		b0 = dC
		b1 = aU
		b2 = ay
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		cm = w
		cn = x
		co = C
		goto g
	}
bV:
	cy = 0
	dD = cy
	dE = cy
	dF = cy
	dG = 10
	c = O + 8
	g = O + 16
	goto J
L:
	cz = dH
	goto M
N:
	if cz == 0 {
		goto bW
	}
	dJ = base.B2i32(d < int32(uint32(ao)>>15)&127)
	if d < int32(uint32(ao)>>15)&127 {
		ad = aj
		aZ = ao
		bx = c
		ae = ap
		cF = dJ
		goto h
	}
	dK = c
	dL = dJ
bX:
	bt = base.B2i32(U == 0)
	aV = dK
	aW = dL
	goto O
bW:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	gq = base.B2i32(dI <= d)
	if dI <= d {
		dK = gq
		dL = bs
		goto bX
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = aj
	aZ = ao
	bx = gr
	ae = ap
	cF = bs
	goto h
P:
	if bt != 0 {
		dU = bt
		aX = ap
		goto T
	}
	dM = 1
	bu = U<<(uint(dM)%32) | dM
	goto Q
R:
	gu = m.G1
	if gu == 2 {
		goto bY
	}
	bv = bu
	cA = ap
bZ:
	gB = m.G1
	gC = m.G1
	if gC == 2 {
		goto b0
	}
	dP = 0
b1:
	if base.B2i32(gB == 0)|base.B2i32(dP == 0) != 0 {
		goto b2
	}
	dQ = bv
b3:
	gL = m.G1
	if gL == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		h = aj
		i = bu
		j = aV
		k = ap
		l = d
		n = G
		o = U
		p = B
		q = aW
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = 0
		goto a
	}
	dT = dS
	goto S
bY:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 8
	gy = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(dO)))
	gA = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	bv = gz
	cA = gA
	goto bZ
b5:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bv
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = cA
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 8
	dS = 0
	goto n
b0:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	dP = gI
	goto b1
b2:
	m.StepsLeft = b - 1
	gJ = Fn2674(m, bv, cA)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto b5
	}
	dQ = gJ
	goto b3
b4:
	dS = dQ
	goto n
U:
	aY = dU
	goto V
W:
	dV = gW
	goto X
Y:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(f == 1) != 0 {
		goto b6
	}
	cB = aX
b7:
	g1 = m.G1
	if g1 == 0 {
		ag = cB
		goto b
	}
	aE = cB
	goto Z
b6:
	m.StepsLeft = b - 1
	gZ = Fn3316(m, B, aX)
	a = m.M
	b = m.StepsLeft
	dW = 1
	g0 = m.G1
	if g0 == dW {
		h = aj
		i = aY
		j = aV
		k = aX
		l = d
		n = G
		o = U
		p = B
		q = aW
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = dW
		goto a
	}
	cB = gZ
	goto b7
aa:
	g3 = base.B2i32(aj == 0)
	if aj == 0 {
		ag = aE
		goto b
	}
	if U != 0 {
		ag = aE
		goto b
	}
	cC = g3
	goto ab
ac:
	g5 = m.G1
	if g5 == 2 {
		goto b8
	}
	bw = 1
	cD = aE
b9:
	hc = m.G1
	hd = m.G1
	if hd == 2 {
		goto ca
	}
	dY = 0
cb:
	if base.B2i32(hc == 0)|base.B2i32(dY == 0) != 0 {
		goto cc
	}
	dZ = bw
cd:
	hm = m.G1
	if hm == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hw = m.G1
	if hw == 1 {
		h = cC
		i = aY
		j = aV
		k = aE
		l = d
		n = G
		o = U
		p = B
		q = aW
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = 2
		goto a
	}
	cE = d1
	goto ad
b8:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 8
	g9 = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(dX)))
	hb = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bw = ha
	cD = hb
	goto b9
cf:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bw
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = cD
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	d1 = 0
	goto o
ca:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	dY = hj
	goto cb
cc:
	m.StepsLeft = b - 1
	hk = Fn2674(m, bw, cD)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cf
	}
	dZ = hk
	goto cd
ce:
	d1 = dZ
	goto o
ae:
	hz = *(*int32)(unsafe.Add(a, uint32(bx+G)))
	a0 = hz
	by = base.B2i32(e == 0)
	goto af
ag:
	d2 = hA
	goto ah
ai:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 3) != 0 {
		goto cg
	}
	d3 = a0
ch:
	a1 = d3
	goto aj
cg:
	m.StepsLeft = b - 1
	hC = Fn5057(m, a0)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		h = ad
		i = aZ
		j = a0
		k = ae
		l = d
		n = G
		o = U
		p = B
		q = by
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = 3
		goto a
	}
	d3 = hC
	goto ch
ak:
	ak = by
	goto al
am:
	if ak != 0 {
		aG = aZ
		K = a1
		aq = ae
		al = U
		goto as
	}
	bz = U + a1>>1
	d4 = 0
	cG = base.B2i32(bz+1073741824 < d4)
	if cG != d4 {
		cH = cG
		aF = bz
		a2 = 0
		goto an
	}
	a5 = cG
	aH = bz
	aI = ae
	aJ = bz
	aK = B
	aL = ak
	aM = Y
	goto d
ao:
	cI = 0
	hH = m.G1
	if hH == 2 {
		goto ci
	}
	a3 = aF
	d5 = cI
	d6 = cI
cj:
	hP = m.G1
	if hP == 2 {
		goto ck
	}
	cK = cI
cl:
	hW = m.G1
	if hW == 0 {
		goto cm
	}
	bA = d5
	cL = d6
cn:
	hZ = m.G1
	d7 = 0
	if base.B2i32(hZ == d7)|base.B2i32(cK == d7) != 0 {
		goto co
	}
	V = bA
cp:
	h2 = m.G1
	if h2 == 0 {
		goto cq
	}
cr:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(cK == 1) != 0 {
		goto cs
	}
ct:
	h6 = m.G1
	if h6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ii = m.G1
	if ii == 1 {
		h = ad
		i = cH
		j = aF
		k = ae
		l = d
		n = G
		o = a2
		p = B
		q = ak
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = 4
		goto a
	}
	a4 = eg
	goto ap
ci:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 12
	hL = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	hN = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	a3 = hM
	d5 = hO
	d6 = hN
	goto cj
q:
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ef
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 4
	id = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a3
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cL
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 12
	eg = 0
	goto p
ck:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	cK = hV
	goto cl
cm:
	hX = *(*int32)(unsafe.Add(a, _consts[15]))
	hY = *(*int32)(unsafe.Add(a, _consts[13]))
	bA = hY
	cL = hX
	goto cn
co:
	m.StepsLeft = b - 1
	h0 = Fn1440(m, bA, cL, 10, 20)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		ee = bA
		ef = 0
		goto q
	}
	V = h0
	goto cp
cq:
	h3 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = h3&-253953 | 57344
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4765(m, V)
	a = m.M
	b = m.StepsLeft
	d8 = 1
	h5 = m.G1
	if h5 == d8 {
		ee = V
		ef = d8
		goto q
	}
	goto ct
cu:
	d9 = a3 >> 31
	ea = d9 ^ a3 - d9
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if cM&16384 != 0 {
		goto cv
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = ea
	ec = cM
	ed = 1
cw:
	*(*int32)(unsafe.Add(a, uint32(V+8))) = ed
	if a3 < 0 {
		goto cx
	}
cy:
	eg = V
	goto p
cv:
	eb = cM&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = eb
	ec = eb
	ed = ea
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(V))) = ec & -8193
	goto cy
aq:
	m.StepsLeft = b - 1
	ik = Fn397(m, a4, ae)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		h = ad
		i = a4
		j = aF
		k = ae
		l = d
		n = G
		o = a2
		p = B
		q = ak
		r = c
		s = e
		t = g
		u = Y
		y = w
		z = x
		A = C
		v = 5
		goto a
	}
	cO = ik
	goto ar
at:
	cP = base.B2i32(K == 0) | int32(uint32(K&2)>>1)
	if cP != 0 {
		P = aG
		Z = K
		aN = aq
		S = al
		I = B
		Q = ak
		L = cP
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(K)))
	am = io&31 - 10
	ar = cP
	goto au
av:
	switch am {
	case 0:
	default:
		P = aG
		Z = K
		aN = aq
		S = al
		I = B
		Q = am
		L = ar
		goto i
	case 5:
		bB = aq
		goto az
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	ir = Fn397(m, K, aq)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		h = ad
		i = aG
		j = K
		k = aq
		l = d
		n = G
		o = al
		p = B
		q = am
		r = c
		s = e
		t = g
		u = ar
		y = w
		z = x
		A = C
		v = 6
		goto a
	}
	cQ = ir
	goto ay
aA:
	cR = base.B2i32(B != 10)
	if cR != 0 {
		cS = cR
		goto aB
	}
	a5 = cR
	aH = K
	aI = bB
	aJ = al
	aK = K
	aL = am
	aM = ar
	goto d
aC:
	m.StepsLeft = b - 1
	iw = Fn3316(m, B, K)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		h = ad
		i = cS
		j = K
		k = bB
		l = d
		n = G
		o = al
		p = B
		q = am
		r = c
		s = e
		t = g
		u = ar
		y = w
		z = x
		A = C
		v = 7
		goto a
	}
	eh = iw
	goto aD
aE:
	iz = *(*int32)(unsafe.Add(a, uint32(O)))
	aj = ad
	ao = iz
	dH = aH
	ap = aI
	d = d + 1
	G = G + 4
	U = aJ
	B = aK
	bs = aL
	Y = aM
	goto K
aF:
	bC = ad
	goto aG
aH:
	if bC != 0 {
		ep = bC
		a6 = aN
		goto aL
	}
	ei = 1
	bD = S<<(uint(ei)%32) | ei
	goto aI
aJ:
	iD = m.G1
	if iD == 2 {
		goto cz
	}
	bE = bD
	cT = aN
cA:
	iK = m.G1
	iL = m.G1
	if iL == 2 {
		goto cB
	}
	ek = 0
cC:
	if base.B2i32(iK == 0)|base.B2i32(ek == 0) != 0 {
		goto cD
	}
	el = bE
cE:
	iU = m.G1
	if iU == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	i4 = m.G1
	if i4 == 1 {
		h = bD
		i = P
		j = Z
		k = aN
		l = d
		n = G
		o = S
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = w
		z = x
		A = C
		v = 8
		goto a
	}
	eo = en
	goto aK
cz:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 8
	iH = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(ej)))
	iJ = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	bE = iI
	cT = iJ
	goto cA
cG:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bE
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = cT
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 8
	en = 0
	goto r
cB:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ek = iR
	goto cC
cD:
	m.StepsLeft = b - 1
	iS = Fn2674(m, bE, cT)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto cG
	}
	el = iS
	goto cE
cF:
	en = el
	goto r
aM:
	a7 = ep
	goto aN
aO:
	eq = i5
	goto aP
aQ:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 9) != 0 {
		goto cH
	}
	cU = a6
cI:
	ja = m.G1
	if ja == 0 {
		bG = a7
		an = cU
		goto e
	}
	aO = cU
	goto aR
cH:
	m.StepsLeft = b - 1
	i8 = Fn3316(m, I, a6)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = a7
		i = P
		j = Z
		k = a6
		l = d
		n = G
		o = S
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = w
		z = x
		A = C
		v = 9
		goto a
	}
	cU = i8
	goto cI
aS:
	cV = base.B2i32(d == 0)
	if d == 0 {
		bG = cV
		an = aO
		goto e
	}
	if S != 0 {
		bG = cV
		an = aO
		goto e
	}
	cW = cV
	goto aT
aU:
	jd = m.G1
	if jd == 2 {
		goto cJ
	}
	bF = 1
	cX = aO
cK:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cL
	}
	es = 0
cM:
	if base.B2i32(jk == 0)|base.B2i32(es == 0) != 0 {
		goto cN
	}
	et = bF
cO:
	ju = m.G1
	if ju == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jE = m.G1
	if jE == 1 {
		h = cW
		i = P
		j = Z
		k = aO
		l = d
		n = G
		o = S
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = w
		z = x
		A = C
		v = 10
		goto a
	}
	ew = ev
	goto aV
cJ:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(er)))
	jj = *(*int32)(unsafe.Add(a, uint32(er)+4))
	bF = ji
	cX = jj
	goto cK
cQ:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = 0
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bF
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = cX
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 8
	ev = 0
	goto s
cL:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	es = jr
	goto cM
cN:
	m.StepsLeft = b - 1
	js = Fn2674(m, bF, cX)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		goto cQ
	}
	et = js
	goto cO
cP:
	ev = et
	goto s
aW:
	bH = bG
	goto aX
aY:
	if bH == 0 {
		goto cR
	}
	jH = *(*int32)(unsafe.Add(a, uint32(Z)))
	cY = base.B2i32(jH&31 == 4)
	if cY == 0 {
		goto cS
	}
	cZ = cY
	do = float64(0)
	goto aZ
cR:
	bd = bH
	be = Z
	bf = an
	bV = d
	bg = d
	bh = S
	bm = w
	bn = x
	bo = C
	goto f
cS:
	bd = cY
	be = Z
	bf = an
	bV = d
	bg = d
	bh = S
	bm = w
	bn = x
	bo = C
	goto f
a0:
	m.StepsLeft = b - 1
	ml = Fn2869(m, an)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		h = cZ
		i = P
		j = Z
		k = an
		l = d
		n = G
		o = S
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = w
		z = x
		A = do
		v = 11
		goto a
	}
	fu = ml
	goto a1
a2:
	af = S
	goto a3
a5:
	eA = c0 + 8
	mm = *(*float64)(unsafe.Add(a, uint32(eA)))
	eB = eA
	eC = bI<<2 + 4
	eD = bI + 1
	fy = mm
	goto a6
a8:
	if base.F64_ne(W, W) != 0 {
		au = W
		av = F
		aw = ah
		goto c
	}
	if base.F64_ne(F, F) != 0 {
		goto cT
	}
	dp = base.F64_abs(W)
	fz = base.F64_abs(F)
	if base.F64_eq(fz, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cU
	}
	if base.F64_eq(dp, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		au = W
		av = F
		aw = ah
		goto c
	}
	dq = base.F64_add(W, F)
	fA = base.F64_sub(F, dq)
	if base.F64_ge(dp, fz) != 0 {
		goto cV
	}
	fB = base.F64_add(W, fA)
cW:
	au = dq
	av = fA
	aw = base.F64_add(ah, fB)
c:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	c2 = eG & 8192
	R = eG
	T = au
	ab = av
	X = aw
	goto a9
cT:
	au = F
	av = F
	aw = ah
	goto c
cU:
	if base.F64_ne(dp, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cX
	}
	if base.I64_reinterpret_f64(W)^base.I64_reinterpret_f64(F) < 0 {
		goto cY
	}
	au = F
	av = F
	aw = ah
	goto c
cX:
	au = F
	av = F
	aw = ah
	goto c
cY:
	au = math.Float64frombits(uint64(0x7ff8000000000000))
	av = F
	aw = ah
	goto c
cV:
	fB = base.F64_add(F, base.F64_sub(W, dq))
	goto cW
ba:
	if c2 == 0 {
		goto cZ
	}
	jQ = base.B2i32(int32(uint32(R)>>15)&127 <= J)
	if int32(uint32(R)>>15)&127 <= J {
		bN = jQ
		bO = c
		bP = R
		ci = ab
		goto l
	}
	eI = c
c0:
	jR = *(*int32)(unsafe.Add(a, uint32(eI+aa)))
	bJ = base.B2i32(e == 0)
	a8 = jR
	goto bb
cZ:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	jO = base.B2i32(eH <= J)
	if eH <= J {
		bN = jO
		bO = c1
		bP = R
		ci = ab
		goto l
	}
	jP = *(*int32)(unsafe.Add(a, uint32(af)))
	eI = jP
	goto c0
bc:
	eJ = jS
	goto bd
be:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(f == 12) != 0 {
		goto c1
	}
	eK = a8
c2:
	H = eK
	goto bf
c1:
	m.StepsLeft = b - 1
	jU = Fn5057(m, a8)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		h = bJ
		i = P
		j = a8
		k = R
		l = aa
		n = J
		o = af
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = T
		z = ab
		A = X
		v = 12
		goto a
	}
	eK = jU
	goto c2
bg:
	c3 = bJ
	goto bh
bi:
	if c3 != 0 {
		goto t
	}
	if H&3 != 0 {
		goto t
	}
	jY = *(*int32)(unsafe.Add(a, uint32(H)))
	a9 = jY&31 - 4
	switch a9 {
	case 0:
		goto c3
	default:
		ba = a9
		bl = ab
		goto k
	case 6:
	case 11:
		dh = a9
		bR = H
		di = R
		dv = T
		dw = ab
		goto bs
	}
	bK = a9
	goto bj
t:
	jZ = base.B2i32(H&1 == 0)
	if H&1 == 0 {
		ba = jZ
		bl = ab
		goto k
	}
	eL = H >> 1
	bS = eL
	bT = H
	bU = R
	ck = T
	cl = base.F64_convert_i32_s(eL)
	goto j
c3:
	ex = a9
	c0 = H
	ey = R
	bI = J
	ez = J
	fv = T
	fw = ab
	fx = X
	goto a4
bk:
	j1 = m.G1
	if j1 == 2 {
		goto c4
	}
	bL = H
	dr = float64(0)
c5:
	j7 = m.G1
	if j7 == 2 {
		goto c6
	}
	c4 = 0
c7:
	ke = m.G1
	eN = 0
	if base.B2i32(ke == eN)|base.B2i32(c4 == eN) != 0 {
		goto c8
	}
	aR = dr
c9:
	kg = m.G1
	kh = m.G1
	if kh != 0 {
		goto da
	}
	eO = base.F64_ne(base.F64_abs(aR), math.Float64frombits(uint64(0x7ff0000000000000)))
db:
	if eO != 0 {
		goto dc
	}
	eP = 1
dd:
	if eP != 0 {
		goto de
	}
	fE = aR
df:
	kl = m.G1
	if kl == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kv = m.G1
	if kv == 1 {
		h = bK
		i = P
		j = H
		k = R
		l = aa
		n = J
		o = af
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = T
		z = ab
		A = X
		v = 13
		goto a
	}
	ds = fG
	goto bl
c4:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 12
	j5 = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(j5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	mn = *(*float64)(unsafe.Add(a, uint32(eM)+4))
	bL = j6
	dr = mn
	goto c5
v:
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = eR
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 4
	kr = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = bL
	*(*float64)(unsafe.Add(a, uint32(eS)+4)) = fF
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku + 12
	fG = float64(0)
	goto u
c6:
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka - 4
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	c4 = kd
	goto c7
c8:
	m.StepsLeft = b - 1
	mo = Fn388(m, bL)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		fF = dr
		eR = 0
		goto v
	}
	aR = mo
	goto c9
da:
	eO = bL
	goto db
dc:
	eP = kg
	goto dd
de:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(c4 == 1) != 0 {
		goto dh
	}
di:
	kk = m.G1
	if kk != 0 {
		goto dj
	}
	if base.F64_lt(aR, float64(0)) != 0 {
		goto dk
	}
	fC = math.Float64frombits(uint64(0x7ff0000000000000))
dl:
	fD = fC
dm:
	fE = fD
	goto df
dh:
	m.StepsLeft = b - 1
	Fn1029(m, 16846603, 0)
	a = m.M
	b = m.StepsLeft
	eQ = 1
	kj = m.G1
	if kj == eQ {
		fF = aR
		eR = eQ
		goto v
	}
	goto di
dj:
	fD = aR
	goto dm
dk:
	fC = math.Float64frombits(uint64(0xfff0000000000000))
	goto dl
dg:
	fG = fE
	goto u
bm:
	c5 = 0
	ky = m.G1
	if ky == 2 {
		goto dn
	}
	dt = T
	eT = c5
	eU = c5
do:
	kF = m.G1
	if kF == 2 {
		goto dp
	}
	c7 = c5
dq:
	kM = m.G1
	if kM == 0 {
		goto dr
	}
	bM = eT
	c8 = eU
ds:
	kP = m.G1
	eV = 0
	if base.B2i32(kP == eV)|base.B2i32(c7 == eV) != 0 {
		goto dt
	}
	bb = bM
du:
	kS = m.G1
	if kS == 0 {
		goto dv
	}
dw:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(c7 == 1) != 0 {
		goto dx
	}
dy:
	kV = m.G1
	if kV == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	k5 = m.G1
	if k5 == 1 {
		h = ba
		i = P
		j = H
		k = R
		l = aa
		n = J
		o = af
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = T
		z = bl
		A = X
		v = 14
		goto a
	}
	da = eZ
	goto bn
dn:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 16
	kC = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(kC)))
	mp = *(*float64)(unsafe.Add(a, uint32(c6)))
	kD = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	dt = mp
	eT = kE
	eU = kD
	goto do
x:
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = eY
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 + 4
	k1 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*float64)(unsafe.Add(a, uint32(c9))) = dt
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = c8
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 16
	eZ = 0
	goto w
dp:
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI - 4
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	c7 = kL
	goto dq
dr:
	kN = *(*int32)(unsafe.Add(a, _consts[16]))
	kO = *(*int32)(unsafe.Add(a, _consts[13]))
	bM = kO
	c8 = kN
	goto ds
dt:
	m.StepsLeft = b - 1
	kQ = Fn1440(m, bM, c8, 4, 16)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		eX = bM
		eY = 0
		goto x
	}
	bb = kQ
	goto du
dv:
	*(*float64)(unsafe.Add(a, uint32(bb+8))) = dt
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn4765(m, bb)
	a = m.M
	b = m.StepsLeft
	eW = 1
	kU = m.G1
	if kU == eW {
		eX = bb
		eY = eW
		goto x
	}
	goto dy
dz:
	eZ = bb
	goto w
bo:
	cj = T
	goto bp
bq:
	db = 0
	k9 = m.G1
	if k9 == 2 {
		goto dA
	}
	du = cj
	e0 = db
	e1 = db
dB:
	lg = m.G1
	if lg == 2 {
		goto dC
	}
	dd = db
dD:
	ln = m.G1
	if ln == 0 {
		goto dE
	}
	bQ = e0
	de = e1
dF:
	lq = m.G1
	e2 = 0
	if base.B2i32(lq == e2)|base.B2i32(dd == e2) != 0 {
		goto dG
	}
	bc = bQ
dH:
	lt = m.G1
	if lt == 0 {
		goto dI
	}
dJ:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(dd == 1) != 0 {
		goto dK
	}
dL:
	lw = m.G1
	if lw == 0 {
		goto dM
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lG = m.G1
	if lG == 1 {
		h = bN
		i = P
		j = bO
		k = bP
		l = aa
		n = J
		o = af
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = cj
		z = ci
		A = X
		v = 15
		goto a
	}
	dg = e6
	goto br
dA:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 16
	ld = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ld)))
	mq = *(*float64)(unsafe.Add(a, uint32(dc)))
	le = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	du = mq
	e0 = lf
	e1 = le
	goto dB
z:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = e5
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*float64)(unsafe.Add(a, uint32(df))) = du
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = de
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 16
	e6 = 0
	goto y
dC:
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj - 4
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	dd = lm
	goto dD
dE:
	lo = *(*int32)(unsafe.Add(a, _consts[16]))
	lp = *(*int32)(unsafe.Add(a, _consts[13]))
	bQ = lp
	de = lo
	goto dF
dG:
	m.StepsLeft = b - 1
	lr = Fn1440(m, bQ, de, 4, 16)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		e4 = bQ
		e5 = 0
		goto z
	}
	bc = lr
	goto dH
dI:
	*(*float64)(unsafe.Add(a, uint32(bc+8))) = du
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn4765(m, bc)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	lv = m.G1
	if lv == e3 {
		e4 = bc
		e5 = e3
		goto z
	}
	goto dL
dM:
	e6 = bc
	goto y
bt:
	m.StepsLeft = b - 1
	mr = Fn2869(m, bR)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		h = dh
		i = P
		j = bR
		k = di
		l = aa
		n = J
		o = af
		p = I
		q = Q
		r = c
		s = e
		t = g
		u = L
		y = dv
		z = dw
		A = X
		v = 16
		goto a
	}
	fH = mr
	goto bu
bv:
	eE = bS
	c1 = bT
	eF = bU
	aa = aa + 4
	J = J + 1
	W = ck
	F = cl
	ah = X
	goto a7
bx:
	e7 = b0
	goto by
bz:
	if aQ != 0 {
		cg = ce
		bk = cf
		goto bG
	}
	if aP&8192 == 0 {
		goto dN
	}
	if int32(uint32(aP)>>15)&127 <= at {
		ag = as
		goto b
	}
	fe = O + 8
dO:
	lQ = *(*int32)(unsafe.Add(a, uint32(fe+at<<2)))
	bi = base.B2i32(e == 0)
	bj = lQ
	goto bA
dN:
	lO = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if lO <= at {
		ag = as
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, uint32(O+16)))
	fe = lP
	goto dO
bB:
	ff = lR
	goto bC
bD:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(f == 17) != 0 {
		goto dP
	}
	fg = bj
dQ:
	dj = fg
	goto bE
dP:
	m.StepsLeft = b - 1
	lT = Fn5057(m, bj)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		h = bi
		i = aP
		j = bj
		k = as
		l = aQ
		n = at
		o = b8
		p = b9
		q = ca
		r = cb
		s = e
		t = cc
		u = cd
		y = cp
		z = cq
		A = cr
		v = 17
		goto a
	}
	fg = lT
	goto dQ
bF:
	ce = bi
	cf = dj
	aQ = 1
	goto m
bH:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bk
	ch = at + 1
	goto bI
bJ:
	fh = 1
	m.StepsLeft = b - 1
	lY = Fn5050(m, as, 43, fh, aS)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == fh {
		h = cg
		i = aP
		j = bk
		k = as
		l = aQ
		n = ch
		o = b8
		p = b9
		q = ca
		r = cb
		s = e
		t = cc
		u = cd
		y = cp
		z = cq
		A = cr
		v = 18
		goto a
	}
	dk = lY
	goto bK
bL:
	l4 = *(*int32)(unsafe.Add(a, uint32(O)))
	ce = cg
	aP = l4
	cf = bk
	as = dk
	aQ = 0
	at = ch
	goto m
bN:
	ft = 1
	m.StepsLeft = b - 1
	Fn4903(m, dl, 0, ft)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == ft {
		h = dl
		i = fi
		j = fj
		k = dm
		l = fk
		n = fl
		o = fm
		p = fn
		q = fo
		r = fp
		s = fq
		t = fr
		u = fs
		y = fI
		z = fJ
		A = fK
		v = 19
		goto a
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.G0 = aS + 16
	m.StepsLeft = b
	return ag
}
func Fn433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, gz, gA, gB, gC, gD, P, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, aX, aI, d, C, t, ea, w, H, bG, x, gO, gP, gQ, gR, gS int32
	var gT, gU, u, gV, bH, gW, gX, aY, c, gY, eb, gZ, ec, g0, g1, cy int32
	var g2, ed, g3, ee, bI, aZ, g4, ef, eg, eh, ei, cz, A, y, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, as, hd, he, hf, hg, hh, hi, hj, ej, hk int32
	var ek, hl, cA, hm, el, em, hn, ho, hp, hq, hr, hs, ht, en, hu, hv int32
	var hw, hx, hy, cB, eo, hz, bJ, hA, hB, ep, eq, hC, hD, er, es, cC int32
	var hE, hF, et, cD, eu, cE, hG, hH, hI, hJ, hK, hL, hM, hN, at, hO int32
	var hP, hQ, hR, hS, hT, hU, ev, hV, ew, hW, cF, hX, ex, ey, hY, hZ int32
	var h0, h1, h2, h3, h4, ez, h5, h6, h7, h8, h9, cG, ia, B, ib, ic int32
	var bK, eA, id, eB, ie, ig, ih, ii, ij, eC, ik, il, a0, eD, im, in int32
	var io, ip, iq, ir, is, cH, it, bL, iu, eE, eF, eG, eH, eI, cI, bM int32
	var iv, eJ, iw, ix, cJ, iy, bN, eK, iz, iA, eL, iB, eM, iC, eN, eO int32
	var eP, iD, iE, iF, iG, iH, iI, eQ, iJ, iK, iL, bO, iM, eR, ac, iN int32
	var au, iO, bP, K, iP, iQ, iR, bQ, iS, bR, iT, eS, eT, eU, eV, eW int32
	var eX, a1, eY, bS, av, iU, iV, eZ, e0, e1, e2, iW, e3, e4, iX, a2 int32
	var cK, a3, iY, iZ, i0, a4, i1, e5, cL, e6, e7, cM, i2, e8, e9, fa int32
	var fb, fc, fd, bT, fe, bU, aw, i3, i4, ff, fg, fh, a5, cN, a6, i5 int32
	var i6, i7, a7, i8, fi, fj, I, cO, cP, T, i9, L, U, Y, ja, bV int32
	var fk, ax, jb, a8, fl, jc, cQ, cR, fm, cS, cT, bW, cU, jd, fn, cV int32
	var fo, fp, fq, fr, fs, ad, ae, af, ag, ah, ai, aj, je, ft, jf, jg int32
	var jh, ji, jj, jk, jl, fu, jm, jn, jo, jp, jq, jr, js, fv, jt, ju int32
	var cW, jv, fw, fx, jw, jx, jy, jz, jA, jB, jC, fy, jD, jE, jF, jG int32
	var jH, jI, jJ, bX, J, bY, ak, al, N, Z, jK, aJ, bZ, jL, fz, jM int32
	var jN, aK, aL, jO, cX, ay, jP, fA, cY, jQ, am, fB, fC, fD, fE, cZ int32
	var c0, c1, c2, b0, jR, jS, jT, fF, an, az, aA, jU, fG, fH, c3, fI int32
	var fJ, c4, c5, fK, c6, fL, jV, b1, c7, c8, c9, da, db, dc, dd, de int32
	var jW, fM, jX, jY, b2, a9, ba, bb, bc, bd, be, bf, bg, jZ, j0, b3 int32
	var j1, j2, j3, fN, df, dg, dh, di, dj, dk, dl, dm, dn, do, j4, j5 int32
	var b4, j6, j7, j8, b5, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, j9 int32
	var ka, b6, kb, kc, kd, br, r, aB, b7, V, aM, E, F, s, D, G int32
	var ke, b8, kf, kg, kh, dp, ki, fO, ao, fP, aN, Q, kj, kk, fQ, bs int32
	var kl, fR, km, kn, ko, b9, kp, kq, kr, fS, bt, aO, ks, kt, ku, ca int32
	var kv, kw, kx, cb, ky, kz, kA, bu, kB, fT, fU, dq, fV, dr, cc, kC int32
	var fW, cd, ds, kD, fX, ap, dt, fY, du, aP, dv, aa, dw, aC, dx, kE int32
	var kF, bv, fZ, kG, kH, kI, ce, kJ, kK, kL, f0, bw, bx, kM, kN, kO int32
	var cf, kP, kQ, kR, dy, kS, dz, f1, f2, f3, dA, O, aD, aE, kT, f4 int32
	var dB, kU, kV, kW, kX, kY, kZ, k0, k1, aF, k2, k3, k4, k5, k6, k7 int32
	var k8, f5, k9, f6, la, dC, lb, f7, f8, lc, ld, le, lf, lg, lh, li int32
	var f9, lj, lk, ll, lm, ln, dD, lo, cg, lp, lq, lr, dE, dF, dG, ls int32
	var dH, lt, lu, lv, lw, lx, ch, ly, lz, lA, lB, aQ, aG, ga, gb, lC int32
	var lD, lE, lF, lG, lH, lI, by, lJ, lK, gc, R, ci, lL, gd, lM, ge int32
	var lN, lO, dI, lP, W, lQ, bz, lR, lS, lT, lU, gf, lV, dJ, lW, bA int32
	var lX, cj, ck, lY, lZ, l3, l4, l5, cl, l6, gg, l7, l8, gh, dK, l9 int32
	var cm, cn, co, cp, ma, mb, mc, md, me, mf, cq, mg, mh, mi, gi, mj int32
	var dL, mk, aR, aH, aS, aT, aU, ml, cr, cs, bB, bC, ct, mm, gj, dM int32
	var dN, dO, dP, dQ, dR, gk, dS, dT, gl, dU, gm, gn, gp, dV, bD, cu int32
	var cv, dW, mn, gq, cw, dX, dY, dZ, d0, d1, gr, d2, mo, d3, mp, gs int32
	var d4, gt, gu, gv, e, f, g, h, i, j, k, l, n, o, p, mq int32
	var mr, ms, mt, mu, mv, S, mw, mx, my int32
	var mz, v, gw, aV, gx, mA, d5, mB, X, aq, ar, d6, d7, bE, d8, bF int64
	var z, aW, cx, gy, mC, d9, mD, q int64
	ab = 0
	gz = m.G1
	if gz == 2 {
		goto x
	}
	aX = l0
	aI = l1
	d = l2
	C = ab
	t = ab
	ea = ab
	w = ab
	H = ab
	bG = ab
	x = ab
	v = 0
y:
	gO = m.G1
	if gO == 2 {
		goto z
	}
	u = ab
A:
	gV = m.G1
	if gV != 0 {
		goto B
	}
	bH = base.B2i32(uint32(aX-3) <= 4294967293)
C:
	gW = m.G1
	if gW == 0 {
		goto D
	}
	aY = aX
	c = bH
E:
	gY = m.G1
	if aY != 0 {
		goto F
	}
	eb = 1
G:
	if eb != 0 {
		goto H
	}
	ed = aY
I:
	g3 = m.G1
	if g3 == 0 {
		goto J
	}
	cz = ed
	A = aI
	y = bG
K:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(u == 1) != 0 {
		goto L
	}
	bJ = cz
M:
	hA = m.G1
	if hA == 0 {
		goto N
	}
	cC = bJ
O:
	hE = m.G1
	if hE|cC == 0 {
		goto P
	}
	cE = cC
Q:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(u == 2) != 0 {
		goto R
	}
	B = H
S:
	ib = m.G1
	ic = m.G1
	if ic != 0 {
		goto T
	}
	bK = base.B2i32(B == 0)
U:
	if bK != 0 {
		goto V
	}
	eA = 1
W:
	if eA != 0 {
		goto X
	}
	ac = A
Y:
	iN = m.G1
	if iN != 0 {
		goto Z
	}
	au = base.B2i32(ac&1 == 0)
aa:
	iO = m.G1
	if iO == 0 {
		goto ab
	}
	K = C
ac:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(u == 4) != 0 {
		goto ad
	}
	bQ = au
ae:
	iS = m.G1
	if iS != 0 {
		goto af
	}
	bR = base.B2i32(32768 < K)
ag:
	iT = m.G1
	if iT == 0 {
		goto ah
	}
	eV = bQ
	eW = bR
	eX = t
ai:
	a1 = eV
	eY = eW
	bS = eX
	av = c
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = m.G1
	if iU == 0 {
		goto ak
	}
	a2 = a1
	cK = eY
	a3 = bS
al:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(u == 5) != 0 {
		goto am
	}
	a4 = av
an:
	i1 = m.G1
	if i1 == 0 {
		goto ao
	}
	cL = a2
	e6 = cK
	e7 = a3
	cM = a4
ap:
	i2 = m.G1
	if i2 == 0 {
		goto aq
	}
	fb = cL
	fc = e6
	fd = e7
	aV = v
ar:
	bT = fb
	fe = fc
	bU = fd
	aw = cM
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	if i3 == 0 {
		goto at
	}
	a5 = bT
	cN = fe
	a6 = bU
au:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(u == 6) != 0 {
		goto av
	}
	a7 = aw
aw:
	i8 = m.G1
	if i8 == 0 {
		goto ax
	}
	fj = a5
	I = cN
	cO = K
	cP = a6
	T = a7
	X = aV
ay:
	i9 = m.G1
	if i9 == 0 {
		goto az
	}
	fo = fj
	fp = cO
	fq = cP
	fr = w
	fs = x
aA:
	ad = fo
	ae = I
	af = fp
	ag = fq
	ah = T
	ai = fr
	aj = fs
	aq = X
b:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(u == 7) != 0 {
		goto aB
	}
aC:
	jJ = m.G1
	if jJ == 0 {
		goto aD
	}
	bX = ad
	J = ae
	bY = af
	ak = ag
	al = ah
	N = ai
	Z = aj
	ar = aq
g:
	jK = m.G1
	if jK == 0 {
		goto aE
	}
	aJ = bX
	bZ = bY
aF:
	jL = m.G1
	if jL == 0 {
		goto aG
	}
	c1 = aJ
	c2 = bZ
	b0 = ak
aH:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(u == 8) != 0 {
		goto aI
	}
aJ:
	jT = m.G1
	if jT != 0 {
		goto aK
	}
	fF = J
aL:
	an = fF
	az = c2
	aA = b0
c:
	jU = m.G1
	if jU == 0 {
		goto aM
	}
	fH = an
aN:
	c3 = fH
	fI = J
	fJ = az
	c4 = aA
	c5 = al
	fK = N
	c6 = B
	fL = Z
	d6 = ar
aO:
	jV = m.G1
	if jV == 0 {
		goto aP
	}
	b1 = c3
	c7 = fI
	c8 = fJ
	c9 = c4
	da = c5
	db = fK
	dc = c6
	dd = y
	de = fL
	d7 = d6
aQ:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(u == 9) != 0 {
		goto aR
	}
aS:
	jY = m.G1
	if jY == 0 {
		goto aT
	}
	b2 = b1
	a9 = c7
	ba = c8
	bb = c9
	bc = da
	bd = db
	be = dc
	bf = dd
	bg = de
	bE = d7
h:
	jZ = m.G1
	if jZ == 0 {
		goto aU
	}
	b3 = b2
aV:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(u == 10) != 0 {
		goto aW
	}
aX:
	j3 = m.G1
	if j3 == 0 {
		goto aY
	}
	fN = b3
	df = a9
	dg = d
	dh = ba
	di = bb
	dj = bc
	dk = u
	dl = bd
	dm = be
	dn = bf
	do = bg
	d8 = bE
aZ:
	j4 = m.G1
	if j4 == 0 {
		goto a0
	}
	b4 = fN
a1:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(dk == 11) != 0 {
		goto a2
	}
a3:
	j8 = m.G1
	if j8 == 0 {
		goto a4
	}
	b5 = b4
	bh = df
	bi = dg
	bj = dh
	bk = di
	bl = dj
	bm = dk
	bn = dl
	bo = dm
	bp = dn
	bq = do
	bF = d8
i:
	j9 = m.G1
	if j9 == 0 {
		goto a5
	}
	b6 = b5
a6:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(bm == 12) != 0 {
		goto a7
	}
a8:
	kd = m.G1
	if kd == 0 {
		goto a9
	}
	br = b6
	r = bh
	aB = bi
	b7 = bj
	V = bk
	aM = bl
	E = bm
	F = bn
	s = bo
	D = bp
	G = bq
	z = bF
j:
	ke = m.G1
	if ke != 0 {
		goto ba
	}
	b8 = 3
bb:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(E == 13) != 0 {
		goto bc
	}
	dp = br
bd:
	ki = m.G1
	if ki == 0 {
		goto be
	}
	fO = b8
bf:
	ao = dp
	fP = aB
	aN = fO
	Q = aM
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = m.G1
	if kj == 0 {
		goto bh
	}
	bs = fP
bi:
	kl = m.G1
	if bs != 0 {
		goto bj
	}
	fR = 1
bk:
	if fR != 0 {
		goto bl
	}
	bt = bs
	aO = aN
bm:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(E == 16) != 0 {
		goto bn
	}
	ca = ao
bo:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(E == 17) != 0 {
		goto bp
	}
	cb = ca
bq:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(E == 18) != 0 {
		goto br
	}
	bu = Q
bs:
	kB = m.G1
	if kB == 0 {
		goto bt
	}
	fU = bt
bu:
	dq = cb
	fV = fU
	dr = aO
	cc = bu
bv:
	kC = m.G1
	if kC == 0 {
		goto bw
	}
	cd = fV
	ds = V
bx:
	kD = m.G1
	if cd != 0 {
		goto by
	}
	fX = 1
bz:
	if fX != 0 {
		goto bA
	}
	f3 = dq
	dA = cd
	O = dr
	aD = ds
	aE = cc
bB:
	kT = m.G1
	if kT == 0 {
		goto bC
	}
	dB = f3
bD:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(E == 23) != 0 {
		goto bE
	}
	cg = dB
bF:
	lp = m.G1
	if lp == 0 {
		goto bG
	}
	dG = cg
bH:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(E == 24) != 0 {
		goto bI
	}
	dL = dG
bJ:
	mk = m.G1
	if mk == 0 {
		goto bK
	}
	aR = dL
	aH = O
	aS = aD
	aT = aE
	aU = s
	aW = z
d:
	ml = m.G1
	if ml == 0 {
		goto bL
	}
	cr = aR
	cs = aH
	bB = aS
	bC = aT
	ct = aU
	cx = aW
s:
	mm = m.G1
	if mm == 0 {
		goto bM
	}
	dV = cr
	bD = cs
	cu = bB
	cv = bC
	dW = ct
t:
	mn = m.G1
	if mn == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 48
	gD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	gF = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(P)+28))
	mz = *(*int64)(unsafe.Add(a, uint32(P)+32))
	gL = *(*int32)(unsafe.Add(a, uint32(P)+40))
	gM = *(*int32)(unsafe.Add(a, uint32(P)+44))
	gN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aX = gE
	aI = gN
	d = gF
	C = gG
	t = gH
	ea = gI
	w = gJ
	H = gK
	bG = gL
	x = gM
	v = mz
	goto y
a:
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = p
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 4
	mv = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = o
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + 48
	m.StepsLeft = b
	return 0
z:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	u = gU
	goto A
B:
	bH = ea
	goto C
D:
	if bH != 0 {
		b1 = aX
		c7 = aI
		c8 = C
		c9 = t
		da = bH
		db = w
		dc = H
		dd = bG
		de = x
		d7 = v
		goto aQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aY = base.B2i32(aX != 1)
	c = gX
	goto E
F:
	eb = gY
	goto G
H:
	gZ = m.G1
	ec = 0
	if base.B2i32(gZ == ec)|base.B2i32(u == ec) != 0 {
		goto bO
	}
	cy = aY
bP:
	g2 = m.G1
	if g2 == 0 {
		goto bQ
	}
	ed = cy
	goto I
bO:
	m.StepsLeft = b - 1
	g0 = Fn2698(m, d, c)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = aY
		f = aI
		g = d
		h = C
		i = t
		j = c
		k = w
		l = H
		n = bG
		o = x
		q = v
		p = 0
		goto a
	}
	cy = g0
	goto bP
bQ:
	m.StepsLeft = b
	return cy
J:
	ee = aI + 4
	bI = *(*int32)(unsafe.Add(a, uint32(ee)))
	aZ = c & 1
	if aZ == 0 {
		goto bR
	}
	ei = ee
bS:
	cz = ei
	A = bI
	y = aZ
	goto K
bR:
	g4 = base.B2i32(c == 0)
	if c == 0 {
		b2 = g4
		a9 = bI
		ba = C
		bb = t
		bc = c
		bd = w
		be = H
		bf = aZ
		bg = x
		bE = v
		goto h
	}
	ef = c & 2
	if ef != 0 {
		b2 = ef
		a9 = bI
		ba = C
		bb = t
		bc = c
		bd = w
		be = H
		bf = aZ
		bg = x
		bE = v
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	eh = base.B2i32(eg&31 != 10)
	if eg&31 != 10 {
		b2 = eh
		a9 = bI
		ba = C
		bb = t
		bc = c
		bd = w
		be = H
		bf = aZ
		bg = x
		bE = v
		goto h
	}
	ei = eh
	goto bS
L:
	g6 = m.G1
	if g6 == 2 {
		goto bT
	}
	as = c
bU:
	hd = m.G1
	if hd == 2 {
		goto bV
	}
	ej = 0
bW:
	hk = m.G1
	if hk == 0 {
		goto bX
	}
	cA = as
bY:
	hm = m.G1
	el = 0
	if base.B2i32(hm == el)|base.B2i32(ej == el) != 0 {
		goto bZ
	}
b0:
	ho = m.G1
	if ho == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = 1
	hz = m.G1
	if hz == eo {
		e = cz
		f = A
		g = d
		h = C
		i = t
		j = c
		k = w
		l = H
		n = y
		o = x
		q = v
		p = eo
		goto a
	}
	bJ = cB
	goto M
bT:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	as = hc
	goto bU
b2:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = em
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	en = 4
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + en
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = cA
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + en
	cB = 0
	goto k
bV:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	ej = hj
	goto bW
bX:
	if as&1 != 0 {
		goto b3
	}
	if as == 0 {
		goto l
	}
	if as&2 != 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(as)))
	if ek&31 != 10 {
		goto l
	}
	cB = base.B2i32(ek&8192 == 0)
	goto k
b3:
	cB = int32(uint32(as) >> 31)
	goto k
l:
	hl = *(*int32)(unsafe.Add(a, _consts[17]))
	cA = hl
	goto bY
bZ:
	em = 0
	m.StepsLeft = b - 1
	Fn1016(m, cA, 16811042, em)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto b2
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if bJ != 0 {
		fN = bJ
		df = A
		dg = d
		dh = C
		di = t
		dj = c
		dk = u
		dl = w
		dm = H
		dn = y
		do = x
		d8 = v
		goto aZ
	}
	if A&1 == 0 {
		goto b4
	}
b5:
	if d&1 != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	hD = Fn354(m, d)
	a = m.M
	b = m.StepsLeft
	er = hD
b7:
	if er != 0 {
		goto b8
	}
	es = 0
b9:
	cC = base.B2i32(es == 0)
	goto O
b4:
	hB = base.B2i32(A == 0)
	if A == 0 {
		b5 = hB
		bh = A
		bi = d
		bj = C
		bk = t
		bl = c
		bm = u
		bn = w
		bo = H
		bp = y
		bq = x
		bF = v
		goto i
	}
	ep = A & 2
	if ep != 0 {
		b5 = ep
		bh = A
		bi = d
		bj = C
		bk = t
		bl = c
		bm = u
		bn = w
		bo = H
		bp = y
		bq = x
		bF = v
		goto i
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	hC = base.B2i32(eq&31 != 10)
	if eq&31 != 10 {
		b5 = hC
		bh = A
		bi = d
		bj = C
		bk = t
		bl = c
		bm = u
		bn = w
		bo = H
		bp = y
		bq = x
		bF = v
		goto i
	}
	goto b5
b6:
	er = base.B2i32(d == 1)
	goto b7
b8:
	es = 6
	goto b9
P:
	if c&1 != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	hF = Fn354(m, c)
	a = m.M
	b = m.StepsLeft
	et = hF
cb:
	if et != 0 {
		goto cc
	}
	cD = 0
cd:
	eu = base.B2i32(cD == 0)
	if cD == 0 {
		c3 = eu
		fI = A
		fJ = C
		c4 = t
		c5 = c
		fK = w
		c6 = H
		fL = x
		d6 = v
		goto aO
	}
	cE = eu
	goto Q
ca:
	et = base.B2i32(c == 1)
	goto cb
cc:
	cD = 6
	goto cd
R:
	hH = m.G1
	if hH == 2 {
		goto ce
	}
	at = A
cf:
	hO = m.G1
	if hO == 2 {
		goto cg
	}
	ev = 0
ch:
	hV = m.G1
	if hV == 0 {
		goto ci
	}
	cF = at
cj:
	hX = m.G1
	ex = 0
	if base.B2i32(hX == ex)|base.B2i32(ev == ex) != 0 {
		goto ck
	}
cl:
	hZ = m.G1
	if hZ == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ia = m.G1
	if ia == 1 {
		e = cE
		f = A
		g = d
		h = C
		i = t
		j = c
		k = w
		l = H
		n = y
		o = x
		q = v
		p = 2
		goto a
	}
	B = cG
	goto S
ce:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	at = hN
	goto cf
cn:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = ey
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	ez = 4
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + ez
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = cF
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + ez
	cG = 0
	goto m
cg:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	ev = hU
	goto ch
ci:
	if at&1 != 0 {
		goto co
	}
	if at == 0 {
		goto n
	}
	if at&2 != 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if ew&31 != 10 {
		goto n
	}
	cG = base.B2i32(ew&8192 == 0)
	goto m
co:
	cG = int32(uint32(at) >> 31)
	goto m
n:
	hW = *(*int32)(unsafe.Add(a, _consts[17]))
	cF = hW
	goto cj
ck:
	ey = 0
	m.StepsLeft = b - 1
	Fn1016(m, cF, 16811042, ey)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		goto cn
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bK = cE
	goto U
V:
	eA = ib
	goto W
X:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(u == 3) != 0 {
		goto cp
	}
	eR = A
cq:
	ac = eR
	goto Y
cp:
	eB = 0
	ie = m.G1
	if ie == 2 {
		goto cr
	}
	a0 = A
	eD = eB
cs:
	im = m.G1
	if im == 2 {
		goto ct
	}
	cH = eB
cu:
	it = m.G1
	if it != 0 {
		goto cv
	}
	bL = base.B2i32(a0&1 == 0)
cw:
	iu = m.G1
	if iu == 0 {
		goto cx
	}
	cI = a0
	bM = bL
cy:
	iv = m.G1
	eJ = 0
	if base.B2i32(iv == eJ)|base.B2i32(cH == eJ) != 0 {
		goto cz
	}
	cJ = cI
cA:
	iy = m.G1
	if iy == 0 {
		goto cB
	}
	bN = cJ
	eK = bM
cC:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(cH == 1) != 0 {
		goto cD
	}
	eM = bN
cE:
	iC = m.G1
	if iC == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iM = m.G1
	if iM == 1 {
		e = bK
		f = A
		g = d
		h = C
		i = t
		j = c
		k = w
		l = B
		n = y
		o = x
		q = v
		p = 3
		goto a
	}
	eR = bO
	goto cq
cr:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 8
	ij = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(eC)))
	il = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	a0 = ik
	eD = il
	goto cs
u:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = eP
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eN
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = eO
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	bO = 0
	goto e
ct:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 4
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	cH = is
	goto cu
cv:
	bL = eD
	goto cw
cx:
	if bL != 0 {
		bN = a0
		eK = bL
		goto cC
	}
	eE = 0
	eF = a0 >> 1
	eG = eE - eF
	eH = base.B2i32(eF == -1073741824)
	if eH != eE {
		cI = eH
		bM = eG
		goto cy
	}
	eI = 1
	bO = eG<<(uint(eI)%32) | eI
	goto e
cz:
	m.StepsLeft = b - 1
	iw = Fn360(m, bM)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		eN = cI
		eO = bM
		eP = 0
		goto u
	}
	cJ = iw
	goto cA
cB:
	bO = cJ
	goto e
cD:
	m.StepsLeft = b - 1
	iA = Fn396(m, bN)
	a = m.M
	b = m.StepsLeft
	eL = 1
	iB = m.G1
	if iB == eL {
		eN = bN
		eO = eK
		eP = eL
		goto u
	}
	eM = iA
	goto cE
cF:
	bO = eM
	goto e
Z:
	au = bK
	goto aa
ab:
	if au != 0 {
		fj = au
		I = ac
		cO = C
		cP = t
		T = c
		X = v
		goto ay
	}
	bP = ac >> 1
	switch bP {
	case 0:
		ad = au
		ae = ac
		af = bP
		ag = t
		ah = c
		ai = w
		aj = x
		aq = v
		goto b
	case 1:
		aR = au
		aH = bP
		aS = t
		aT = c
		aU = B
		aW = v
		goto d
	default:
	}
	K = bP
	goto ac
ad:
	m.StepsLeft = b - 1
	iQ = Fn2672(m, d, ac)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = au
		f = ac
		g = d
		h = K
		i = t
		j = c
		k = w
		l = B
		n = y
		o = x
		q = v
		p = 4
		goto a
	}
	bQ = iQ
	goto ae
af:
	bR = ac
	goto ag
ah:
	if bR != 0 {
		cL = bQ
		e6 = bR
		e7 = t
		cM = c
		goto ap
	}
	eS = bQ >> 1
	eT = 0
	eU = base.B2i32(y == eT)
	if eU != eT {
		eV = eS
		eW = eU
		eX = 1
		goto ai
	}
	dV = eS
	bD = K
	cu = 1
	cv = c
	dW = B
	goto t
ak:
	if av&1 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	iV = Fn430(m, av)
	a = m.M
	b = m.StepsLeft
	eZ = iV
cH:
	e0 = 0
	e1 = base.B2i32(eZ&-3 == e0)
	if e1 == e0 {
		goto cI
	}
	e3 = e1
	e4 = bS
cJ:
	iX = base.I32_rem_s(a1*a1, K)
	a2 = iX
	cK = e3
	a3 = e4
	goto al
cG:
	eZ = av << 30 >> 31 & 6
	goto cH
cI:
	e2 = a1 * bS
	iW = base.I32_rem_s(e2, K)
	e3 = e2
	e4 = iW
	goto cJ
am:
	m.StepsLeft = b - 1
	iZ = Fn423(m, av, 3)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		e = a2
		f = cK
		g = d
		h = K
		i = a3
		j = av
		k = w
		l = B
		n = y
		o = x
		q = v
		p = 5
		goto a
	}
	a4 = iZ
	goto an
ao:
	e5 = a4 & 1
	if e5 != 0 {
		dV = a2
		bD = K
		cu = a3
		cv = a4
		dW = B
		goto t
	}
	a1 = a2
	eY = e5
	bS = a3
	av = a4
	goto aj
aq:
	e8 = cL >> 1
	gw = base.I64_extend_i32_u(K)
	e9 = 0
	fa = base.B2i32(y == e9)
	if fa != e9 {
		fb = e8
		fc = fa
		fd = 1
		aV = gw
		goto ar
	}
	cr = e8
	cs = K
	bB = 1
	bC = cM
	ct = B
	cx = gw
	goto s
at:
	if aw&1 != 0 {
		goto cK
	}
	m.StepsLeft = b - 1
	i4 = Fn430(m, aw)
	a = m.M
	b = m.StepsLeft
	ff = i4
cL:
	fg = ff & -3
	if fg == 0 {
		goto cM
	}
	gx = base.I64_extend_i32_s(bT)
	mA = base.I64_rem_s(gx*base.I64_extend_i32_s(bU), aV)
	fh = base.I32_wrap_i64(mA)
	d5 = gx
cN:
	mB = base.I64_rem_u_s(d5*d5, aV)
	a5 = base.I32_wrap_i64(mB)
	cN = fg
	a6 = fh
	goto au
cK:
	ff = aw << 30 >> 31 & 6
	goto cL
cM:
	fh = bU
	d5 = base.I64_extend_i32_s(bT)
	goto cN
av:
	m.StepsLeft = b - 1
	i6 = Fn423(m, aw, 3)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		e = a5
		f = cN
		g = d
		h = K
		i = a6
		j = aw
		k = w
		l = B
		n = y
		o = x
		q = aV
		p = 6
		goto a
	}
	a7 = i6
	goto aw
ax:
	fi = a7 & 1
	if fi != 0 {
		cr = a5
		cs = K
		bB = a6
		bC = a7
		ct = B
		cx = aV
		goto s
	}
	bT = a5
	fe = fi
	bU = a6
	aw = a7
	goto as
az:
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	U = L & 16384
	if U == 0 {
		goto cO
	}
	ax = L & 229376
	jb = base.B2i32(ax == 0)
	if ax == 0 {
		ad = jb
		ae = I
		af = ax
		ag = cP
		ah = T
		ai = L
		aj = U
		aq = X
		goto b
	}
	a8 = I + 8
	fl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fl != 0 {
		bX = a8
		J = I
		bY = ax
		ak = fl
		al = T
		N = L
		Z = U
		ar = X
		goto g
	}
	jc = base.B2i32(ax == 32768)
	if ax == 32768 {
		ad = a8
		ae = I
		af = ax
		ag = jc
		ah = T
		ai = L
		aj = U
		aq = X
		goto b
	}
	cQ = 0
	cR = int32(uint32(L)>>15) & 7
	if cR == cQ {
		ad = a8
		ae = I
		af = cR
		ag = cQ
		ah = T
		ai = L
		aj = U
		aq = X
		goto b
	}
	fm = a8
	cS = cR
	cT = cQ
cP:
	bW = cS<<2 + fm - 4
	cU = cS
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if jd != 0 {
		bX = bW
		J = I
		bY = cU
		ak = cT
		al = T
		N = L
		Z = U
		ar = X
		goto g
	}
	fn = bW - 4
	cV = cU - 1
	if cV != 0 {
		bW = fn
		cU = cV
		goto cQ
	}
	fo = fn
	fp = cV
	fq = cT
	fr = L
	fs = U
	goto aA
cO:
	Y = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ja = base.B2i32(Y == 0)
	if Y == 0 {
		ad = ja
		ae = I
		af = cO
		ag = Y
		ah = T
		ai = L
		aj = U
		aq = X
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I+12)))
	fk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if fk != 0 {
		bX = bV
		J = I
		bY = fk
		ak = Y
		al = T
		N = L
		Z = U
		ar = X
		goto g
	}
	if Y != 1 {
		fm = bV
		cS = Y
		cT = Y
		goto cP
	}
	ad = bV
	ae = I
	af = Y
	ag = Y
	ah = T
	ai = L
	aj = U
	aq = X
	goto b
aB:
	ft = 0
	jf = m.G1
	if jf == 2 {
		goto cR
	}
	fu = ft
cS:
	jm = m.G1
	if jm == 2 {
		goto cT
	}
	fv = ft
cU:
	jt = m.G1
	if jt == 0 {
		goto cV
	}
	cW = fu
cW:
	jv = m.G1
	fw = 0
	if base.B2i32(jv == fw)|base.B2i32(fv == fw) != 0 {
		goto cX
	}
cY:
	jx = m.G1
	if jx == 0 {
		goto cZ
	}
c0:
	jI = m.G1
	if jI == 1 {
		e = ad
		f = ae
		g = d
		h = af
		i = ag
		j = ah
		k = ai
		l = B
		n = y
		o = aj
		q = aq
		p = 7
		goto a
	}
	goto aC
cR:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	fu = jl
	goto cS
c1:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = fx
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	fy = 4
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + fy
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = cW
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + fy
	goto c0
cT:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	fv = js
	goto cU
cV:
	ju = *(*int32)(unsafe.Add(a, _consts[18]))
	cW = ju
	goto cW
cX:
	fx = 0
	m.StepsLeft = b - 1
	Fn1016(m, cW, 16891770, fx)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		goto c1
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aJ = J
	bZ = base.B2i32(J == 0)
	goto aF
aG:
	if bZ != 0 {
		an = aJ
		az = bZ
		aA = ak
		goto c
	}
	fz = aJ & 2
	if fz != 0 {
		an = aJ
		az = fz
		aA = ak
		goto c
	}
	jM = base.B2i32(N&31 != 10)
	if N&31 != 10 {
		an = aJ
		az = jM
		aA = ak
		goto c
	}
	if Z != 0 {
		goto c2
	}
	jN = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aK = ak
	aL = jN
c3:
	jO = base.B2i32(aK == 0)
	if aK == 0 {
		br = jO
		r = J
		aB = d
		b7 = aL
		V = aK
		aM = al
		E = u
		F = N
		s = B
		D = y
		G = Z
		z = ar
		goto j
	}
	cX = aL + aK<<2 - 4
	ay = aK
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if jP != 0 {
		goto c5
	}
	fA = cX - 4
	cY = ay - 1
	if cY != 0 {
		cX = fA
		ay = cY
		goto c4
	}
	br = fA
	r = J
	aB = d
	b7 = aL
	V = cY
	aM = al
	E = u
	F = N
	s = B
	D = y
	G = Z
	z = ar
	goto j
c2:
	aK = int32(uint32(N)>>15) & 7
	aL = J + 8
	goto c3
c5:
	jQ = base.B2i32(ay != 1)
	if ay != 1 {
		cZ = jQ
		c0 = aL
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(aL)))
	if N&8192 != 0 {
		goto c6
	}
	fD = base.B2i32(1073741824 < uint32(am))
	if 1073741824 < uint32(am) {
		cZ = am
		c0 = fD
		goto o
	}
	fE = 1
	an = fE - am<<(uint(fE)%32)
	az = fD
	aA = ay
	goto c
o:
	c1 = cZ
	c2 = c0
	b0 = ay
	goto aH
c6:
	fB = base.B2i32(1073741823 < uint32(am))
	if 1073741823 < uint32(am) {
		cZ = am
		c0 = fB
		goto o
	}
	fC = 1
	an = am<<(uint(fC)%32) | fC
	az = fB
	aA = ay
	goto c
aI:
	m.StepsLeft = b - 1
	Fn352(m, J, b0)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		e = c1
		f = J
		g = d
		h = c2
		i = b0
		j = al
		k = N
		l = B
		n = y
		o = Z
		q = ar
		p = 8
		goto a
	}
	goto aJ
aK:
	fF = c1
	goto aL
aM:
	fG = base.B2i32(an != 3)
	if an != 3 {
		br = fG
		r = J
		aB = d
		b7 = az
		V = aA
		aM = al
		E = u
		F = N
		s = B
		D = y
		G = Z
		z = ar
		goto j
	}
	fH = fG
	goto aN
aP:
	aR = c3
	aH = 1
	aS = c4
	aT = c5
	aU = c6
	aW = d6
	goto d
aR:
	fM = 1
	m.StepsLeft = b - 1
	Fn4903(m, b1, fM, 2)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == fM {
		e = b1
		f = c7
		g = d
		h = c8
		i = c9
		j = da
		k = db
		l = dc
		n = dd
		o = de
		q = d7
		p = 9
		goto a
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	j0 = *(*int32)(unsafe.Add(a, _consts[17]))
	b3 = j0
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1016(m, b3, 16810741, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		e = b3
		f = a9
		g = d
		h = ba
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = bg
		q = bE
		p = 10
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	j5 = *(*int32)(unsafe.Add(a, _consts[19]))
	b4 = j5
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1016(m, b4, 16859974, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		e = b4
		f = df
		g = dg
		h = dh
		i = di
		j = dj
		k = dl
		l = dm
		n = dn
		o = do
		q = d8
		p = 11
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	ka = *(*int32)(unsafe.Add(a, _consts[17]))
	b6 = ka
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1016(m, b6, 16795626, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		e = b6
		f = bh
		g = bi
		h = bj
		i = bk
		j = bl
		k = bn
		l = bo
		n = bp
		o = bq
		q = bF
		p = 12
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	b8 = b7
	goto bb
bc:
	m.StepsLeft = b - 1
	kg = Fn2672(m, aB, r)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = br
		f = r
		g = aB
		h = b8
		i = V
		j = aM
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 13
		goto a
	}
	dp = kg
	goto bd
be:
	if D != 0 {
		dq = dp
		fV = aB
		dr = b8
		cc = aM
		goto bv
	}
	fO = 3
	goto bf
bh:
	if Q&1 != 0 {
		goto c7
	}
	m.StepsLeft = b - 1
	kk = Fn430(m, Q)
	a = m.M
	b = m.StepsLeft
	fQ = kk
c8:
	bs = base.B2i32(fQ&-3 == 0)
	goto bi
c7:
	fQ = Q << 30 >> 31 & 6
	goto c8
bj:
	fR = kl
	goto bk
bl:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(E == 14) != 0 {
		goto c9
	}
	b9 = bs
da:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(E == 15) != 0 {
		goto db
	}
	fS = aN
dc:
	bt = b9
	aO = fS
	goto bm
c9:
	m.StepsLeft = b - 1
	kn = Fn2669(m, aN, ao)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = ao
		f = r
		g = bs
		h = aN
		i = V
		j = Q
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 14
		goto a
	}
	b9 = kn
	goto da
db:
	m.StepsLeft = b - 1
	kq = Fn2672(m, b9, r)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		e = ao
		f = r
		g = b9
		h = aN
		i = V
		j = Q
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 15
		goto a
	}
	fS = kq
	goto dc
bn:
	m.StepsLeft = b - 1
	kt = Fn2669(m, ao, ao)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		e = ao
		f = r
		g = bt
		h = aO
		i = V
		j = Q
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 16
		goto a
	}
	ca = kt
	goto bo
bp:
	m.StepsLeft = b - 1
	kw = Fn2672(m, ca, r)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		e = ca
		f = r
		g = bt
		h = aO
		i = V
		j = Q
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 17
		goto a
	}
	cb = kw
	goto bq
br:
	m.StepsLeft = b - 1
	kz = Fn423(m, Q, 3)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		e = cb
		f = r
		g = bt
		h = aO
		i = V
		j = Q
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 18
		goto a
	}
	bu = kz
	goto bs
bt:
	fT = base.B2i32(bu&1 == 0)
	if bu&1 == 0 {
		ao = cb
		fP = fT
		aN = aO
		Q = bu
		goto bg
	}
	fU = fT
	goto bu
bw:
	fW = cc >> 1
	cd = base.B2i32(fW == 0)
	ds = fW
	goto bx
by:
	fX = kD
	goto bz
bA:
	dt = dq
	du = cd
	dv = dr
	dw = ds
	dx = cc
	ap = dt
	fY = du
	aP = dv
	aa = dw
	aC = dx
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = m.G1
	kF = m.G1
	if kF != 0 {
		goto de
	}
	bv = base.B2i32(aC&2 == 0)
df:
	if bv != 0 {
		goto dg
	}
	fZ = 1
dh:
	if fZ != 0 {
		goto di
	}
	bw = bv
	bx = aP
dj:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(E == 21) != 0 {
		goto dk
	}
	cf = ap
dl:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(E == 22) != 0 {
		goto dm
	}
	dy = cf
dn:
	kS = m.G1
	if kS == 0 {
		goto do
	}
	f1 = aa
	f2 = aC
dp:
	f3 = dy
	dA = bw
	O = bx
	aD = f1
	aE = f2
	goto bB
de:
	bv = fY
	goto df
dg:
	fZ = kE
	goto dh
di:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(E == 19) != 0 {
		goto dq
	}
	ce = bv
dr:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(E == 20) != 0 {
		goto ds
	}
	f0 = aP
dt:
	bw = ce
	bx = f0
	goto dj
dq:
	m.StepsLeft = b - 1
	kH = Fn2669(m, aP, ap)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		e = ap
		f = r
		g = bv
		h = aP
		i = aa
		j = aC
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 19
		goto a
	}
	ce = kH
	goto dr
ds:
	m.StepsLeft = b - 1
	kK = Fn2672(m, ce, r)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		e = ap
		f = r
		g = ce
		h = aP
		i = aa
		j = aC
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 20
		goto a
	}
	f0 = kK
	goto dt
dk:
	m.StepsLeft = b - 1
	kN = Fn2669(m, ap, ap)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		e = ap
		f = r
		g = bw
		h = bx
		i = aa
		j = aC
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 21
		goto a
	}
	cf = kN
	goto dl
dm:
	m.StepsLeft = b - 1
	kQ = Fn2672(m, cf, r)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		e = cf
		f = r
		g = bw
		h = bx
		i = aa
		j = aC
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 22
		goto a
	}
	dy = kQ
	goto dn
do:
	dz = aa >> 1
	if dz != 0 {
		dt = dy
		du = bw
		dv = bx
		dw = dz
		dx = aa
		ap = dt
		fY = du
		aP = dv
		aa = dw
		aC = dx
		goto dd
	}
	f1 = dz
	f2 = aa
	goto dp
bC:
	f4 = base.B2i32(s == 0)
	if s == 0 {
		aR = f4
		aH = O
		aS = aD
		aT = aE
		aU = s
		aW = z
		goto d
	}
	dB = f4
	goto bD
bE:
	kV = m.G1
	if kV == 2 {
		goto du
	}
	aF = O
dv:
	k2 = m.G1
	if k2 == 2 {
		goto dw
	}
	f5 = 0
dx:
	k9 = m.G1
	if k9 == 0 {
		goto dy
	}
	dC = aF
dz:
	lb = m.G1
	f7 = 0
	if base.B2i32(lb == f7)|base.B2i32(f5 == f7) != 0 {
		goto dA
	}
dB:
	ld = m.G1
	if ld == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lo = m.G1
	if lo == 1 {
		e = dB
		f = r
		g = dA
		h = O
		i = aD
		j = aE
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 23
		goto a
	}
	cg = dD
	goto bF
du:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	aF = k1
	goto dv
dD:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = f8
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	f9 = 4
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + f9
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = dC
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + f9
	dD = 0
	goto p
dw:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	f5 = k8
	goto dx
dy:
	if aF&1 != 0 {
		goto dE
	}
	if aF == 0 {
		goto q
	}
	if aF&2 != 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if f6&31 != 10 {
		goto q
	}
	dD = int32(uint32(f6&8192) >> 13)
	goto p
dE:
	dD = base.B2i32(1 < aF)
	goto p
q:
	la = *(*int32)(unsafe.Add(a, _consts[17]))
	dC = la
	goto dz
dA:
	f8 = 0
	m.StepsLeft = b - 1
	Fn1016(m, dC, 16811042, f8)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dD
	}
	goto dB
dC:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	lq = base.B2i32(cg == 0)
	if cg == 0 {
		aR = lq
		aH = O
		aS = aD
		aT = aE
		aU = s
		aW = z
		goto d
	}
	if O&1 != 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	lr = Fn354(m, O)
	a = m.M
	b = m.StepsLeft
	dE = lr
dG:
	if dE != 0 {
		goto dH
	}
	dF = 0
dI:
	if dE != 0 {
		aR = dF
		aH = O
		aS = aD
		aT = aE
		aU = s
		aW = z
		goto d
	}
	dG = dF
	goto bH
dF:
	dE = base.B2i32(O == 1)
	goto dG
dH:
	dF = 6
	goto dI
bI:
	dH = 0
	lt = m.G1
	if lt == 2 {
		goto dJ
	}
	aQ = O
	aG = r
	ga = dH
	gb = dH
dK:
	lC = m.G1
	if lC == 2 {
		goto dL
	}
	by = dH
dM:
	lJ = m.G1
	if lJ == 0 {
		goto dN
	}
	R = ga
	ci = gb
dO:
	lL = m.G1
	if ci != 0 {
		goto dP
	}
	gd = 1
dQ:
	if gd != 0 {
		goto dR
	}
	W = aQ
dS:
	lQ = m.G1
	if lQ != 0 {
		goto dT
	}
	bz = base.B2i32(W == 0)
dU:
	lR = m.G1
	if lR == 0 {
		goto dV
	}
dW:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(by == 1) != 0 {
		goto dX
	}
	dJ = W
dY:
	lW = m.G1
	if lW == 0 {
		dK = dJ
		goto v
	}
	bA = dJ
r:
	lX = m.G1
	if lX == 0 {
		goto dZ
	}
	cj = bA
	ck = aG
d0:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(by == 2) != 0 {
		goto d1
	}
d2:
	l3 = m.G1
	if l3 == 0 {
		goto d3
	}
	cl = cj
d4:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(by == 3) != 0 {
		goto d5
	}
	gh = cl
d6:
	dK = gh
v:
	l9 = m.G1
	if l9 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mj = m.G1
	if mj == 1 {
		e = dG
		f = r
		g = dA
		h = O
		i = aD
		j = aE
		k = F
		l = s
		n = D
		o = G
		q = z
		p = 24
		goto a
	}
	dL = gi
	goto bJ
dJ:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 16
	lx = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(ch)))
	lz = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	aQ = ly
	aG = lB
	ga = lz
	gb = lA
	goto dK
f:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = cp
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cm
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = co
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 16
	gi = 0
	goto w
dL:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	by = lI
	goto dM
dN:
	lK = m.G0
	gc = lK - 16
	m.G0 = gc
	R = gc
	ci = base.B2i32(aQ&1 == 0)
	goto dO
dP:
	gd = lL
	goto dQ
dR:
	lM = m.G1
	ge = 0
	if base.B2i32(lM == ge)|base.B2i32(by == ge) != 0 {
		goto d8
	}
	dI = aQ
d9:
	lP = m.G1
	if lP == 0 {
		dK = dI
		goto v
	}
	W = dI
	goto dS
d8:
	m.StepsLeft = b - 1
	lN = Fn2675(m, aQ, aG)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		cm = aQ
		cn = aG
		co = ci
		cp = 0
		goto f
	}
	dI = lN
	goto d9
dT:
	bz = ci
	goto dU
dV:
	if bz != 0 {
		bA = W
		goto r
	}
	if W&2 != 0 {
		bA = W
		goto r
	}
	lS = *(*int32)(unsafe.Add(a, uint32(W)))
	if lS&31 != 10 {
		bA = W
		goto r
	}
	goto dW
dX:
	m.StepsLeft = b - 1
	lU = Fn402(m, W, aG)
	a = m.M
	b = m.StepsLeft
	gf = 1
	lV = m.G1
	if lV == gf {
		cm = W
		cn = aG
		co = bz
		cp = gf
		goto f
	}
	dJ = lU
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aG
	cj = R + 12
	ck = R + 8
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2639(m, cj, ck)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		cm = cj
		cn = ck
		co = bz
		cp = 2
		goto f
	}
	goto d2
d3:
	l4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cl = l5
	goto d4
d5:
	gg = 1
	m.StepsLeft = b - 1
	l7 = Fn5050(m, cl, 45, gg, R)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == gg {
		cm = cl
		cn = ck
		co = bz
		cp = 3
		goto f
	}
	gh = l7
	goto d6
d7:
	m.G0 = R + 16
	gi = dK
	goto w
bK:
	m.StepsLeft = b
	return dL
bL:
	m.StepsLeft = b
	return aH
bM:
	gj = bC >> 1
	if gj != 0 {
		goto ea
	}
	dU = bB
eb:
	if dU != 0 {
		goto ec
	}
	gm = 0
ed:
	if ct != 0 {
		goto ee
	}
	gn = 0
ef:
	gp = 1
	m.StepsLeft = b
	return (dU-gn)<<(uint(gp)%32) | gp
ea:
	dN = cr
	dP = gj
	dR = bB
	dS = bC
	dM = dN
	dO = dP
	dQ = dR
	gk = dS
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gk&2 == 0 {
		goto eh
	}
	gy = base.I64_extend_i32_s(dM)
	mC = base.I64_rem_s(gy*base.I64_extend_i32_s(dQ), cx)
	dT = base.I32_wrap_i64(mC)
	d9 = gy
ei:
	mD = base.I64_rem_u_s(d9*d9, cx)
	gl = dO >> 1
	if gl != 0 {
		dN = base.I32_wrap_i64(mD)
		dP = gl
		dR = dT
		dS = dO
		dM = dN
		dO = dP
		dQ = dR
		gk = dS
		goto eg
	}
	dU = dT
	goto eb
eh:
	dT = dQ
	d9 = base.I64_extend_i32_s(dM)
	goto ei
ec:
	gm = cs
	goto ed
ee:
	gn = gm
	goto ef
bN:
	gq = cv >> 1
	if gq != 0 {
		goto ej
	}
	d4 = cu
ek:
	if d4 != 0 {
		goto el
	}
	gt = 0
em:
	if dW != 0 {
		goto en
	}
	gu = 0
eo:
	gv = 1
	m.StepsLeft = b
	return (d4-gu)<<(uint(gv)%32) | gv
ej:
	dX = dV
	dZ = gq
	d1 = cu
	d2 = cv
	cw = dX
	dY = dZ
	d0 = d1
	gr = d2
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gr&2 != 0 {
		goto eq
	}
	d3 = d0
er:
	mp = base.I32_rem_s(cw*cw, bD)
	gs = dY >> 1
	if gs != 0 {
		dX = mp
		dZ = gs
		d1 = d3
		d2 = dY
		cw = dX
		dY = dZ
		d0 = d1
		gr = d2
		goto ep
	}
	d4 = d3
	goto ek
eq:
	mo = base.I32_rem_s(cw*d0, bD)
	d3 = mo
	goto er
el:
	gt = bD
	goto em
en:
	gu = gt
	goto eo
}
func Fn735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, ky, kz, kA, kB, kC, G, kD, kE, kF, kG, kH, kI, kJ, kK, kL int32
	var kM, c, aN, dT, hM, hN, hO, dU, dV, dW, r, kN, kO, kP, kQ, kR int32
	var kS, kT, d, kU, hP, hQ, dX, dY, dZ, kV, d0, e, d1, O, d2, br int32
	var P, v, kW, d3, hR, hS, bs, hT, d4, aO, kX, hU, kY, kZ, bt, hV int32
	var hW, hX, k0, hY, hZ, h0, h1, d5, aP, aF, k1, k2, h2, k3, k4, h3 int32
	var bu, h4, h5, h6, h7, k5, f, h8, h9, k6, ia, k7, ib, Y, B, x int32
	var bv, k8, ic, bw, id, aQ, k9, d6, la, lb, lc, ld, le, bx, lf, lg int32
	var lh, li, aR, by, d7, d8, lj, lk, ll, lm, ln, lo, lp, bz, lq, ie int32
	var lr, ls, ae, lt, bA, lu, ig, ih, d9, lv, lw, ii, lx, ea, ly, eb int32
	var lz, lA, lB, ec, ed, ee, ef, lC, lD, lE, lF, lG, lH, bB, lI, lJ int32
	var lK, eg, lL, bC, lM, ij, bD, bE, lN, eh, lO, lP, lQ, lR, lS, bF int32
	var lT, lU, lV, lW, aS, bG, ei, ej, lX, lY, lZ, l3, l4, l5, l6, bH int32
	var l7, ik, l8, l9, af, ma, bI, mb, il, im, ek, mc, md, in, me, el int32
	var mf, em, mg, mh, mi, en, eo, ep, eq, mj, mk, ml, mm, mn, mo, bJ int32
	var mp, mq, mr, er, ms, bK, mt, io, ip, es, et, mu, iq, ir, mv, Q int32
	var z, C, aG, mw, eu, is, mx, ev, my, mz, mA, mB, mC, bL, mD, mE int32
	var mF, mG, aT, bM, ew, ex, mH, mI, mJ, mK, mL, mM, mN, bN, mO, it int32
	var mP, mQ, ag, mR, bO, mS, iu, iv, ey, mT, mU, iw, mV, ez, mW, eA int32
	var mX, mY, mZ, eB, eC, eD, eE, m0, m1, m2, m3, m4, m5, bP, m6, m7 int32
	var m8, eF, m9, bQ, na, ix, bR, bS, nb, eG, nc, nd, ne, nf, ng, bT int32
	var nh, ni, nj, nk, aU, bU, eH, eI, nl, nm, nn, no, np, nq, nr, bV int32
	var ns, iy, nt, nu, ah, nv, bW, nw, iz, iA, eJ, nx, ny, iB, nz, eK int32
	var nA, eL, nB, nC, nD, eM, eN, eO, eP, nE, nF, nG, nH, nI, nJ, bX int32
	var nK, nL, nM, eQ, nN, bY, nO, iC, iD, eR, aH, nP, iE, nQ, ai, Z int32
	var bZ, nR, iF, eS, b0, nS, eT, nT, nU, nV, nW, nX, b1, nY, nZ, n0 int32
	var n1, aV, b2, eU, eV, n2, n3, n4, n5, n6, n7, n8, b3, n9, iG, oa int32
	var ob, aj, oc, b4, od, iH, iI, eW, oe, of, iJ, og, eX, oh, eY, oi int32
	var oj, ok, eZ, e0, e1, e2, ol, om, on, oo, op, oq, b5, or, os, ot int32
	var e3, ou, b6, iK, ov, b7, e4, ow, e5, ox, oy, oz, oA, oB, b8, oC int32
	var oD, oE, oF, aW, b9, e6, e7, oG, oH, oI, oJ, oK, oL, oM, ca, oN int32
	var iL, oO, oP, ak, oQ, cb, oR, iM, iN, e8, oS, oT, iO, oU, e9, oV int32
	var fa, oW, oX, oY, fb, fc, fd, fe, oZ, o0, o1, o2, o3, o4, cc, o5 int32
	var o6, o7, ff, o8, fg, o9, iP, cd, ce, cf, pa, iQ, cg, ch, H, ci int32
	var cj, pb, iR, iS, pc, R, s, D, aI, pd, fh, iT, pe, fi, pf, pg int32
	var ph, pi, pj, ck, pk, pl, pm, pn, aX, cl, fj, fk, po, pp, pq, pr int32
	var ps, pt, pu, cm, pv, iU, pw, px, al, py, cn, pz, iV, iW, fl, pA int32
	var pB, iX, pC, fm, pD, fn, pE, pF, pG, fo, fp, fq, fr, pH, pI, pJ int32
	var pK, pL, pM, co, pN, pO, pP, fs, pQ, cp, pR, iY, cq, cr, pS, ft int32
	var pT, pU, pV, pW, pX, cs, pY, pZ, p0, p1, aY, ct, fu, fv, p2, p3 int32
	var p4, p5, p6, p7, p8, cu, p9, iZ, qa, qb, am, qc, cv, qd, i0, i1 int32
	var fw, qe, qf, i2, qg, fx, qh, fy, qi, qj, qk, fz, fA, fB, fC, ql int32
	var qm, qn, qo, qp, qq, cw, qr, qs, qt, fD, qu, cx, qv, i3, i4, fE int32
	var an, qw, i5, qx, ao, S, cy, qy, i6, fF, qz, i7, cz, qA, fG, qB int32
	var qC, qD, qE, qF, cA, qG, qH, qI, qJ, aZ, cB, fH, fI, qK, qL, qM int32
	var qN, qO, qP, qQ, cC, qR, i8, qS, qT, ap, qU, cD, qV, i9, ja, fJ int32
	var qW, qX, jb, qY, fK, qZ, fL, q0, q1, q2, fM, fN, fO, fP, q3, q4 int32
	var q5, q6, q7, q8, cE, q9, ra, rb, fQ, rc, cF, rd, re, jc, cG, fR int32
	var rf, fS, rg, rh, ri, rj, rk, cH, rl, rm, rn, ro, a0, cI, fT, fU int32
	var rp, rq, rr, rs, rt, ru, rv, cJ, rw, jd, rx, ry, aq, rz, cK, rA int32
	var je, jf, fV, rB, rC, jg, rD, fW, rE, fX, rF, rG, rH, fY, fZ, f0 int32
	var f1, rI, rJ, rK, rL, rM, rN, cL, rO, rP, rQ, f2, rR, f3, rS, jh int32
	var ji, jj, jk, I, J, E, K, L, rT, jl, jm, jn, t, F, aa, f4 int32
	var T, f5, rU, jo, ar, cM, rV, jp, cN, jq, a1, rW, f6, rX, rY, rZ int32
	var r0, r1, cO, r2, r3, r4, r5, a2, cP, f7, f8, r6, r7, r8, r9, sa int32
	var sb, sc, cQ, sd, jr, se, sf, as, sg, cR, sh, js, jt, f9, si, sj int32
	var ju, sk, ga, sl, gb, sm, sn, so, gc, gd, ge, gf, sp, sq, sr, ss int32
	var st, su, cS, sv, sw, sx, gg, sy, cT, sz, jv, cU, cV, sA, gh, sB int32
	var sC, sD, sE, sF, cW, sG, sH, sI, sJ, a3, cX, gi, gj, sK, sL, sM int32
	var sN, sO, sP, sQ, cY, sR, jw, sS, sT, at, sU, cZ, sV, jx, jy, gk int32
	var sW, sX, jz, sY, gl, sZ, gm, s0, s1, s2, gn, gp, gq, gr, s3, s4 int32
	var s5, s6, s7, s8, c0, s9, ta, tb, gs, tc, c1, td, jA, jB, gt, gu int32
	var y, jC, A, jD, te, tf, ab, c2, tg, jE, c3, jF, a4, th, gv, ti int32
	var tj, tk, tl, tm, c4, tn, to, tp, tq, a5, c5, gw, gx, tr, ts, tt int32
	var tu, tv, tw, tx, c6, ty, jG, tz, tA, au, tB, c7, tC, jH, jI, gy int32
	var tD, tE, jJ, tF, gz, tG, gA, tH, tI, tJ, gB, gC, gD, gE, tK, tL int32
	var tM, tN, tO, tP, c8, tQ, tR, tS, gF, tT, c9, tU, jK, da, db, tV int32
	var gG, tW, tX, tY, tZ, t0, dc, t1, t2, t3, t4, a6, dd, gH, gI, t5 int32
	var t6, t7, t8, t9, ua, ub, de, uc, jL, ud, ue, av, uf, df, ug, jM int32
	var jN, gJ, uh, ui, jO, uj, gK, uk, gL, ul, um, un, gM, gN, gO, gP int32
	var uo, up, uq, ur, us, ut, dg, uu, uv, uw, gQ, ux, dh, uy, jP, jQ int32
	var gR, aw, uz, jR, a7, a8, uA, jS, di, dj, ac, uB, dk, uC, uD, jT int32
	var uE, aJ, jU, jV, jW, a9, ba, bb, bc, uF, bd, be, bf, bg, uG, gS int32
	var gT, bh, gU, U, gV, gW, gX, uH, jX, uI, jY, jZ, j0, j1, dl, j2 int32
	var gY, ax, j3, j4, ay, uJ, uK, uL, j5, j6, aK, w, dm, ad, u, az int32
	var uM, uN, bi, uO, gZ, uP, uQ, uR, uS, uT, dn, uU, uV, uW, uX, bj int32
	var do, g0, g1, uY, uZ, u0, u1, u2, u3, u4, dp, u5, j7, u6, u7, aA int32
	var u8, dq, u9, j8, j9, g2, va, vb, ka, vc, g3, vd, g4, ve, vf, vg int32
	var g5, g6, g7, g8, vh, vi, vj, vk, vl, vm, dr, vn, vo, vp, g9, vq int32
	var ds, vr, vs, kb, dt, vt, du, vu, ha, vv, vw, vx, vy, vz, dv, vA int32
	var vB, vC, vD, bk, dw, hb, hc, vE, vF, vG, vH, vI, vJ, vK, dx, vL int32
	var kc, vM, vN, aB, vO, dy, vP, kd, ke, hd, vQ, vR, kf, vS, he, vT int32
	var hf, vU, vV, vW, hg, hh, hi, hj, vX, vY, vZ, v0, v1, v2, dz, v3 int32
	var v4, v5, hk, v6, dA, v7, v8, kg, hl, hm, V, kh, ki, kj, v9, kk int32
	var wa, aL, W, aM, wb, hn, kl, wc, ho, wd, we, wf, wg, wh, dB, wi int32
	var wj, wk, wl, bl, dC, hp, hq, wm, wn, wo, wp, wq, wr, ws, dD, wt int32
	var km, wu, wv, aC, ww, dE, wx, kn, ko, hr, wy, wz, kp, wA, hs, wB int32
	var ht, wC, wD, wE, hu, hv, hw, hx, wF, wG, wH, wI, wJ, wK, dF, wL int32
	var wM, wN, hy, wO, dG, wP, kq, dH, dI, wQ, hz, wR, wS, wT, wU, wV int32
	var dJ, wW, wX, wY, wZ, bm, dK, hA, hB, w0, w1, w2, w3, w4, w5, w6 int32
	var dL, w7, kr, w8, w9, aD, xa, dM, xb, ks, kt, hC, xc, xd, ku, xe int32
	var hD, xf, hE, xg, xh, xi, hF, hG, hH, hI, xj, xk, xl, xm, xn, xo int32
	var dN, xp, xq, xr, hJ, xs, dO, xt, kv, kw, dP, dQ, xu, dR, bn, bo int32
	var xv, hK, dS, kx, aE, bp, bq, xw, hL, xx, g, h, i, j, k, l int32
	var n, o, p, q, xy, xz, xA, xB, xC, xD, N, xE, xF, xG int32
	var xH, xI, xJ, xK, xL, xM int64
	X = 0
	ky = m.G1
	if ky == 2 {
		goto ac
	}
	c = l0
	aN = l1
	dT = l2
	hM = X
	hN = X
	hO = X
	dU = X
	dV = X
	dW = X
	r = X
ad:
	kN = m.G1
	if kN == 2 {
		goto ae
	}
	d = X
af:
	kU = m.G1
	if kU == 0 {
		goto ag
	}
	dX = hM
	dY = hN
	dZ = hO
ah:
	kV = m.G1
	if kV|dZ == 0 {
		goto ai
	}
	d0 = aN
	e = dT
	d1 = dX
	O = dY
	d2 = dZ
	br = dU
	P = dV
	v = dW
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto ak
	}
	hS = d0
	bs = d1
	hT = d2
al:
	d4 = hS
	aO = hT
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = m.G1
	hU = 0
	if base.B2i32(kX == hU)|base.B2i32(d == hU) != 0 {
		goto an
	}
ao:
	kZ = m.G1
	if kZ == 0 {
		goto ap
	}
	hW = d4
	hX = aO
aq:
	k0 = m.G1
	if k0 == 0 {
		goto ar
	}
	hZ = hW
	h0 = bs
	h1 = hX
as:
	d5 = hZ
	aP = h0
	aF = h1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = m.G1
	if k1 == 0 {
		goto au
	}
av:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(d == 1) != 0 {
		goto aw
	}
ax:
	k4 = m.G1
	if k4 == 0 {
		goto ay
	}
	h5 = d5
	h6 = aP
	h7 = aF
az:
	k5 = m.G1
	if k5 == 0 {
		goto c
	}
	f = h5
	h8 = h6
	h9 = h7
aA:
	k6 = m.G1
	if k6 == 0 {
		goto aB
	}
	Y = h8
	B = O
	x = h9
	bv = br
aC:
	k8 = m.G1
	if k8 == 0 {
		goto aD
	}
	aQ = bv
aE:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(d == 2) != 0 {
		goto aF
	}
	bC = Y
aG:
	lM = m.G1
	if lM == 0 {
		goto aH
	}
	bD = bC
	bE = aQ
aI:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(d == 3) != 0 {
		goto aJ
	}
	bK = bD
aK:
	mt = m.G1
	if mt == 0 {
		goto aL
	}
	ip = bK
aM:
	es = ip
	et = bE
S:
	mu = m.G1
	if mu == 0 {
		goto aN
	}
	Q = es
	z = B
	C = et
	aG = P
aO:
	mw = m.G1
	if mw|aG == 0 {
		goto aP
	}
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 4) != 0 {
		goto aQ
	}
	bQ = Q
aR:
	na = m.G1
	if na == 0 {
		goto aS
	}
	bR = bQ
	bS = aG
aT:
	nb = m.G1
	if base.B2i32(nb == 0)|base.B2i32(d == 5) != 0 {
		goto aU
	}
	bY = bR
aV:
	nO = m.G1
	if nO == 0 {
		goto aW
	}
	iD = bY
aX:
	eR = iD
	aH = bS
T:
	nP = m.G1
	if nP == 0 {
		goto aY
	}
	ai = eR
	Z = x
	bZ = C
aZ:
	nR = m.G1
	if nR == 0 {
		goto a0
	}
	b0 = bZ
a1:
	nS = m.G1
	if base.B2i32(nS == 0)|base.B2i32(d == 6) != 0 {
		goto a2
	}
	b6 = ai
a3:
	iK = 0
	ov = m.G1
	if ov == iK {
		cd = b6
		ce = b0
		cf = base.B2i32(iK < b6)
		goto U
	}
	b7 = b6
	e4 = b0
a4:
	ow = m.G1
	if base.B2i32(ow == 0)|base.B2i32(d == 7) != 0 {
		goto a5
	}
	fg = b7
a6:
	o9 = m.G1
	if o9 != 0 {
		goto a7
	}
	iP = int32(uint32(fg) >> 31)
a8:
	cd = fg
	ce = e4
	cf = iP
U:
	pa = m.G1
	if pa == 0 {
		goto a9
	}
	cg = cd
	ch = z
	H = cf
	ci = ce
	cj = aH
e:
	pb = m.G1
	if pb == 0 {
		goto ba
	}
	R = cg
	s = ch
	D = ci
	aI = cj
bb:
	pd = m.G1
	if pd|aI == 0 {
		goto bc
	}
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(d == 8) != 0 {
		goto bd
	}
	cp = R
be:
	pR = m.G1
	if pR == 0 {
		goto bf
	}
	cq = cp
	cr = aI
bg:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(d == 9) != 0 {
		goto bh
	}
	cx = cq
bi:
	qv = m.G1
	if qv == 0 {
		goto bj
	}
	i4 = cx
bk:
	fE = i4
	an = cr
V:
	qw = m.G1
	if qw == 0 {
		goto bl
	}
	ao = fE
	S = H
	cy = D
bm:
	qy = m.G1
	if qy == 0 {
		goto bn
	}
	cz = cy
bo:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(d == 10) != 0 {
		goto bp
	}
	cF = ao
bq:
	rd = m.G1
	if rd == 0 {
		goto br
	}
	cG = cF
	fR = cz
bs:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(d == 11) != 0 {
		goto bt
	}
	f3 = cG
bu:
	rS = m.G1
	if rS == 0 {
		goto bv
	}
	jj = f3
	jk = S
bw:
	I = jj
	J = s
	E = jk
	K = fR
	L = an
b:
	rT = m.G1
	if rT == 0 {
		goto bx
	}
	jm = I
	jn = E
	t = K
	F = L
by:
	aa = jm
	f4 = J
	T = jn
	f5 = v
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rU = m.G1
	if rU == 0 {
		goto bz
	}
	ar = f4
	cM = f5
bA:
	rV = m.G1
	if rV == 0 {
		goto bB
	}
	a1 = cM
bC:
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(d == 12) != 0 {
		goto bD
	}
	cT = ar
bE:
	sz = m.G1
	if sz == 0 {
		goto bF
	}
	cU = cT
	cV = a1
bG:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(d == 13) != 0 {
		goto bH
	}
	c1 = cU
bI:
	td = m.G1
	if td == 0 {
		goto bJ
	}
	jB = c1
bK:
	gt = jB
	gu = cV
X:
	y = aa
	jC = gt
	A = T
	jD = gu
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	te = m.G1
	if te == 0 {
		goto bM
	}
	ab = jC
	c2 = jD
bN:
	tg = m.G1
	if tg == 0 {
		goto bO
	}
	a4 = c2
bP:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(d == 14) != 0 {
		goto bQ
	}
	c9 = ab
bR:
	tU = m.G1
	if tU == 0 {
		goto bS
	}
	da = c9
	db = a4
bT:
	tV = m.G1
	if base.B2i32(tV == 0)|base.B2i32(d == 15) != 0 {
		goto bU
	}
	dh = da
bV:
	uy = m.G1
	if uy == 0 {
		goto bW
	}
	jQ = dh
bX:
	gR = jQ
	aw = db
Y:
	uz = m.G1
	if uz == 0 {
		goto bY
	}
	di = y
	dj = gR
	ac = A
bZ:
	uB = m.G1
	if uB == 0 {
		goto b0
	}
	dk = dj
b1:
	uC = m.G1
	if base.B2i32(uC == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
b3:
	jT = dk
b4:
	uE = m.G1
	if uE == 0 {
		goto b5
	}
	a9 = di
	ba = jT
	bb = ac
	bc = aw
f:
	uF = m.G1
	if uF == 0 {
		goto b6
	}
	bd = a9
	be = ba
	bf = bb
	bg = bc
g:
	uG = m.G1
	if uG == 0 {
		goto b7
	}
	gS = f
	gT = e
	bh = bd
	gU = be
	U = bf
	gV = t
	gW = F
	gX = bg
Z:
	uH = m.G1
	if uH == 0 {
		goto b8
	}
	jY = gS
	jZ = gT
	j0 = gU
b9:
	j1 = jY
	dl = jZ
	j2 = bh
	gY = j0
	ax = gV
	j3 = gW
	j4 = gX
	ay = r
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = m.G1
	if uJ == 0 {
		goto cb
	}
	aK = j1
	w = dl
	dm = j2
	ad = gY
	u = j3
	az = j4
cc:
	uM = m.G1
	if uM == 0 {
		goto cd
	}
	bi = dm
ce:
	uO = m.G1
	if base.B2i32(uO == 0)|base.B2i32(d == 17) != 0 {
		goto cf
	}
	ds = ad
cg:
	vr = m.G1
	if vr == 0 {
		goto ch
	}
	kb = bi
	dt = ds
ci:
	vt = m.G1
	if vt != 0 {
		goto cj
	}
	du = w
ck:
	vu = m.G1
	if base.B2i32(vu == 0)|base.B2i32(d == 18) != 0 {
		goto cl
	}
	dA = dt
cm:
	v7 = m.G1
	if v7 == 0 {
		goto cn
	}
	kg = dA
co:
	hl = du
	hm = kg
aa:
	V = hl
	kh = hm
	ki = ax
	kj = ay
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v9 = m.G1
	if v9 == 0 {
		goto cq
	}
	aL = kh
	W = ki
	aM = kj
cr:
	wb = m.G1
	if wb|aM == 0 {
		goto cs
	}
	wc = m.G1
	if base.B2i32(wc == 0)|base.B2i32(d == 19) != 0 {
		goto ct
	}
	dG = W
cu:
	wP = m.G1
	if wP == 0 {
		goto cv
	}
	dH = dG
	dI = aM
cw:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(d == 20) != 0 {
		goto cx
	}
	dO = dH
cy:
	xt = m.G1
	if xt == 0 {
		goto cz
	}
	kw = dO
cA:
	dP = kw
	dQ = dI
ab:
	xu = m.G1
	if xu == 0 {
		goto cB
	}
	dR = V
	bn = dP
	bo = dQ
h:
	xv = m.G1
	if xv == 0 {
		goto cC
	}
	kx = dR
cD:
	aE = kx
	bp = bn
	bq = bo
d:
	xw = m.G1
	if xw == 0 {
		goto cE
	}
c:
	m.StepsLeft = b
	return
ac:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 40
	kC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kC)))
	kD = *(*int32)(unsafe.Add(a, uint32(G)))
	kE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kJ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kK = *(*int32)(unsafe.Add(a, uint32(G)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(G)+36))
	kM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c = kD
	aN = kM
	dT = kE
	hM = kF
	hN = kG
	hO = kH
	dU = kI
	dV = kJ
	dW = kK
	r = kL
	goto ad
a:
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xz))) = q
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC + 4
	xD = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = p
	xE = m.G2
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	*(*int32)(unsafe.Add(a, uint32(xE))) = xG + 40
	m.StepsLeft = b
	return
ae:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	d = kT
	goto af
ag:
	hP = aN - c
	hQ = hP >> 3
	dX = hP
	dY = hQ
	dZ = base.B2i32(17 <= hQ)
	goto ah
ai:
	gS = aN
	gT = dT
	bh = dX
	gU = dY
	U = aN
	gV = dU
	gW = dV
	gX = dW
	goto Z
ak:
	if e != 0 {
		f = d0
		h8 = d1
		h9 = d2
		goto aA
	}
	d3 = 1
	hR = int32(uint32(O) >> (uint(d3) % 32))
	hS = hR
	bs = O - d3
	hT = hR - d3
	goto al
an:
	m.StepsLeft = b - 1
	Fn804(m, c, aO, bs)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		g = d4
		h = e
		i = bs
		j = O
		k = aO
		l = br
		n = P
		o = v
		p = r
		q = 0
		goto a
	}
	goto ao
ap:
	bt = aO - 1
	hV = base.B2i32(bt != -1)
	if bt != -1 {
		d4 = hV
		aO = bt
		goto am
	}
	hW = hV
	hX = bt
	goto aq
ar:
	hY = O<<3 + c
	hZ = hY
	h0 = O - 2
	h1 = hY - 8
	goto as
au:
	xH = *(*int64)(unsafe.Add(a, uint32(c)))
	xI = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(c))) = xI
	*(*int64)(unsafe.Add(a, uint32(aF))) = xH
	goto av
aw:
	m.StepsLeft = b - 1
	Fn804(m, c, 0, aP)
	a = m.M
	b = m.StepsLeft
	h2 = 1
	k3 = m.G1
	if k3 == h2 {
		g = d5
		h = e
		i = aP
		j = O
		k = aF
		l = br
		n = P
		o = v
		p = r
		q = h2
		goto a
	}
	goto ax
ay:
	h3 = aF - 8
	bu = aP - 1
	h4 = base.B2i32(bu != -1)
	if bu != -1 {
		d5 = h4
		aP = bu
		aF = h3
		goto at
	}
	h5 = h4
	h6 = bu
	h7 = h3
	goto az
aB:
	ia = O<<2&-8 + c
	k7 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = k7
	B = ib
	x = ia
	bv = base.B2i32(ib&1 == 0)
	goto aC
aD:
	if bv != 0 {
		bD = Y
		bE = bv
		goto aI
	}
	ic = 0
	bw = base.B2i32(Y&1 == ic)
	if bw != ic {
		aQ = bw
		goto aE
	}
	id = base.B2i32(B < Y)
	if B < Y {
		cg = id
		ch = B
		H = x
		ci = bw
		cj = P
		goto e
	}
	es = id
	et = bw
	goto S
aF:
	d6 = 0
	la = m.G1
	if la == 2 {
		goto cF
	}
	aR = Y
	by = B
	d7 = d6
	d8 = d6
cG:
	lj = m.G1
	if lj == 2 {
		goto cH
	}
	bz = d6
cI:
	lq = m.G1
	ie = 0
	if base.B2i32(lq == ie)|base.B2i32(bz == ie) != 0 {
		goto cJ
	}
	ae = d7
cK:
	lt = m.G1
	if lt != 0 {
		goto cL
	}
	bA = base.B2i32(ae == 2)
cM:
	lu = m.G1
	if lu == 0 {
		goto cN
	}
	d9 = aR
cO:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(bz == 1) != 0 {
		goto cP
	}
	ea = d9
cQ:
	ly = m.G1
	if ly == 0 {
		goto cR
	}
	eb = ea
cS:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(bz == 2) != 0 {
		goto cT
	}
cU:
	lB = m.G1
	if lB == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	lL = m.G1
	if lL == 1 {
		g = f
		h = e
		i = Y
		j = B
		k = x
		l = aQ
		n = P
		o = v
		p = r
		q = 2
		goto a
	}
	bC = eg
	goto aG
cF:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 16
	le = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(bx)))
	lg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	li = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aR = lf
	by = li
	d7 = lg
	d8 = lh
	goto cG
j:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = ef
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ec
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = ee
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 16
	eg = 0
	goto i
cH:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 4
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	bz = lp
	goto cI
cJ:
	m.StepsLeft = b - 1
	lr = Fn2656(m, aR, by)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		ec = aR
		ed = d7
		ee = d8
		ef = 0
		goto j
	}
	ae = lr
	goto cK
cL:
	bA = d8
	goto cM
cN:
	if bA != 0 {
		eb = aR
		goto cS
	}
	ig = 0
	ih = base.B2i32(ae&1 == ig)
	if ih != ig {
		d9 = ih
		goto cO
	}
	eg = ae >> 1
	goto i
cP:
	m.StepsLeft = b - 1
	lw = Fn2657(m, ae)
	a = m.M
	b = m.StepsLeft
	ii = 1
	lx = m.G1
	if lx == ii {
		ec = d9
		ed = ae
		ee = bA
		ef = ii
		goto j
	}
	ea = lw
	goto cQ
cR:
	eg = ea
	goto i
cT:
	m.StepsLeft = b - 1
	Fn515(m, eb, by)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		ec = eb
		ed = ae
		ee = bA
		ef = 2
		goto j
	}
	goto cU
cV:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ij = base.B2i32(bC <= 0)
	if bC <= 0 {
		es = ij
		et = aQ
		goto S
	}
	cg = ij
	ch = B
	H = x
	ci = aQ
	cj = P
	goto e
aJ:
	eh = 0
	lO = m.G1
	if lO == 2 {
		goto cW
	}
	aS = B
	bG = bD
	ei = eh
	ej = eh
cX:
	lX = m.G1
	if lX == 2 {
		goto cY
	}
	bH = eh
cZ:
	l7 = m.G1
	ik = 0
	if base.B2i32(l7 == ik)|base.B2i32(bH == ik) != 0 {
		goto c0
	}
	af = ei
c1:
	ma = m.G1
	if ma != 0 {
		goto c2
	}
	bI = base.B2i32(af == 2)
c3:
	mb = m.G1
	if mb == 0 {
		goto c4
	}
	ek = aS
c5:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(bH == 1) != 0 {
		goto c6
	}
	el = ek
c7:
	mf = m.G1
	if mf == 0 {
		goto c8
	}
	em = el
c9:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(bH == 2) != 0 {
		goto da
	}
db:
	mi = m.G1
	if mi == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ms = m.G1
	if ms == 1 {
		g = f
		h = e
		i = bD
		j = B
		k = x
		l = bE
		n = P
		o = v
		p = r
		q = 3
		goto a
	}
	bK = er
	goto aK
cW:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 16
	lS = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(bF)))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aS = lT
	bG = lW
	ei = lU
	ej = lV
	goto cX
l:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = eq
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = en
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = ep
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 16
	er = 0
	goto k
cY:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	bH = l6
	goto cZ
c0:
	m.StepsLeft = b - 1
	l8 = Fn2656(m, aS, bG)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		en = aS
		eo = ei
		ep = ej
		eq = 0
		goto l
	}
	af = l8
	goto c1
c2:
	bI = ej
	goto c3
c4:
	if bI != 0 {
		em = aS
		goto c9
	}
	il = 0
	im = base.B2i32(af&1 == il)
	if im != il {
		ek = im
		goto c5
	}
	er = af >> 1
	goto k
c6:
	m.StepsLeft = b - 1
	md = Fn2657(m, af)
	a = m.M
	b = m.StepsLeft
	in = 1
	me = m.G1
	if me == in {
		en = ek
		eo = af
		ep = bI
		eq = in
		goto l
	}
	el = md
	goto c7
c8:
	er = el
	goto k
da:
	m.StepsLeft = b - 1
	Fn515(m, em, bG)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		en = em
		eo = af
		ep = bI
		eq = 2
		goto l
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	io = base.B2i32(bK < 0)
	if bK < 0 {
		cg = io
		ch = B
		H = x
		ci = bE
		cj = P
		goto e
	}
	ip = io
	goto aM
aN:
	iq = f - 8
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	mv = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = mv
	z = iq
	C = ir
	aG = base.B2i32(ir&1 == 0)
	goto aO
aP:
	eu = base.B2i32(Q&1 == 0)
	if Q&1 == 0 {
		bR = Q
		bS = eu
		goto aT
	}
	is = base.B2i32(Q <= C)
	if Q <= C {
		eR = is
		aH = eu
		goto T
	}
	I = is
	J = z
	E = x
	K = C
	L = eu
	goto b
aQ:
	ev = 0
	my = m.G1
	if my == 2 {
		goto dd
	}
	aT = C
	bM = Q
	ew = ev
	ex = ev
de:
	mH = m.G1
	if mH == 2 {
		goto df
	}
	bN = ev
dg:
	mO = m.G1
	it = 0
	if base.B2i32(mO == it)|base.B2i32(bN == it) != 0 {
		goto dh
	}
	ag = ew
di:
	mR = m.G1
	if mR != 0 {
		goto dj
	}
	bO = base.B2i32(ag == 2)
dk:
	mS = m.G1
	if mS == 0 {
		goto dl
	}
	ey = aT
dm:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(bN == 1) != 0 {
		goto dn
	}
	ez = ey
do:
	mW = m.G1
	if mW == 0 {
		goto dp
	}
	eA = ez
dq:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(bN == 2) != 0 {
		goto dr
	}
ds:
	mZ = m.G1
	if mZ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m9 = m.G1
	if m9 == 1 {
		g = f
		h = e
		i = Q
		j = z
		k = x
		l = C
		n = aG
		o = v
		p = r
		q = 4
		goto a
	}
	bQ = eF
	goto aR
dd:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 16
	mC = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(bL)))
	mE = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	aT = mD
	bM = mG
	ew = mE
	ex = mF
	goto de
n:
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = eE
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 + 4
	m5 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = eB
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = eD
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 16
	eF = 0
	goto m
df:
	mI = m.G2
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mK - 4
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	bN = mN
	goto dg
dh:
	m.StepsLeft = b - 1
	mP = Fn2656(m, aT, bM)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		eB = aT
		eC = ew
		eD = ex
		eE = 0
		goto n
	}
	ag = mP
	goto di
dj:
	bO = ex
	goto dk
dl:
	if bO != 0 {
		eA = aT
		goto dq
	}
	iu = 0
	iv = base.B2i32(ag&1 == iu)
	if iv != iu {
		ey = iv
		goto dm
	}
	eF = ag >> 1
	goto m
dn:
	m.StepsLeft = b - 1
	mU = Fn2657(m, ag)
	a = m.M
	b = m.StepsLeft
	iw = 1
	mV = m.G1
	if mV == iw {
		eB = ey
		eC = ag
		eD = bO
		eE = iw
		goto n
	}
	ez = mU
	goto do
dp:
	eF = ez
	goto m
dr:
	m.StepsLeft = b - 1
	Fn515(m, eA, bM)
	a = m.M
	b = m.StepsLeft
	mY = m.G1
	if mY == 1 {
		eB = eA
		eC = ag
		eD = bO
		eE = 2
		goto n
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ix = base.B2i32(0 <= bQ)
	if 0 <= bQ {
		eR = ix
		aH = aG
		goto T
	}
	I = ix
	J = z
	E = x
	K = C
	L = aG
	goto b
aU:
	eG = 0
	nc = m.G1
	if nc == 2 {
		goto du
	}
	aU = bR
	bU = C
	eH = eG
	eI = eG
dv:
	nl = m.G1
	if nl == 2 {
		goto dw
	}
	bV = eG
dx:
	ns = m.G1
	iy = 0
	if base.B2i32(ns == iy)|base.B2i32(bV == iy) != 0 {
		goto dy
	}
	ah = eH
dz:
	nv = m.G1
	if nv != 0 {
		goto dA
	}
	bW = base.B2i32(ah == 2)
dB:
	nw = m.G1
	if nw == 0 {
		goto dC
	}
	eJ = aU
dD:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(bV == 1) != 0 {
		goto dE
	}
	eK = eJ
dF:
	nA = m.G1
	if nA == 0 {
		goto dG
	}
	eL = eK
dH:
	nB = m.G1
	if base.B2i32(nB == 0)|base.B2i32(bV == 2) != 0 {
		goto dI
	}
dJ:
	nD = m.G1
	if nD == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	nN = m.G1
	if nN == 1 {
		g = f
		h = e
		i = bR
		j = z
		k = x
		l = C
		n = bS
		o = v
		p = r
		q = 5
		goto a
	}
	bY = eQ
	goto aV
du:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 16
	ng = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(ng)))
	nh = *(*int32)(unsafe.Add(a, uint32(bT)))
	ni = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aU = nh
	bU = nk
	eH = ni
	eI = nj
	goto dv
p:
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = eP
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 4
	nJ = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eM
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = eO
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 16
	eQ = 0
	goto o
dw:
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no - 4
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	bV = nr
	goto dx
dy:
	m.StepsLeft = b - 1
	nt = Fn2656(m, aU, bU)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		eM = aU
		eN = eH
		eO = eI
		eP = 0
		goto p
	}
	ah = nt
	goto dz
dA:
	bW = eI
	goto dB
dC:
	if bW != 0 {
		eL = aU
		goto dH
	}
	iz = 0
	iA = base.B2i32(ah&1 == iz)
	if iA != iz {
		eJ = iA
		goto dD
	}
	eQ = ah >> 1
	goto o
dE:
	m.StepsLeft = b - 1
	ny = Fn2657(m, ah)
	a = m.M
	b = m.StepsLeft
	iB = 1
	nz = m.G1
	if nz == iB {
		eM = eJ
		eN = ah
		eO = bW
		eP = iB
		goto p
	}
	eK = ny
	goto dF
dG:
	eQ = eK
	goto o
dI:
	m.StepsLeft = b - 1
	Fn515(m, eL, bU)
	a = m.M
	b = m.StepsLeft
	nC = m.G1
	if nC == 1 {
		eM = eL
		eN = ah
		eO = bW
		eP = 2
		goto p
	}
	goto dJ
dK:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	iC = base.B2i32(0 < bY)
	if 0 < bY {
		I = iC
		J = z
		E = x
		K = C
		L = bS
		goto b
	}
	iD = iC
	goto aX
aY:
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	nQ = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = iE
	Z = nQ
	bZ = base.B2i32(iE&1 == 0)
	goto aZ
a0:
	if bZ != 0 {
		b7 = ai
		e4 = bZ
		goto a4
	}
	iF = 0
	eS = base.B2i32(Z&1 == iF)
	if eS == iF {
		cd = ai
		ce = eS
		cf = base.B2i32(ai < Z)
		goto U
	}
	b0 = eS
	goto a1
a2:
	eT = 0
	nT = m.G1
	if nT == 2 {
		goto dL
	}
	aV = Z
	b2 = ai
	eU = eT
	eV = eT
dM:
	n2 = m.G1
	if n2 == 2 {
		goto dN
	}
	b3 = eT
dO:
	n9 = m.G1
	iG = 0
	if base.B2i32(n9 == iG)|base.B2i32(b3 == iG) != 0 {
		goto dP
	}
	aj = eU
dQ:
	oc = m.G1
	if oc != 0 {
		goto dR
	}
	b4 = base.B2i32(aj == 2)
dS:
	od = m.G1
	if od == 0 {
		goto dT
	}
	eW = aV
dU:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(b3 == 1) != 0 {
		goto dV
	}
	eX = eW
dW:
	oh = m.G1
	if oh == 0 {
		goto dX
	}
	eY = eX
dY:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(b3 == 2) != 0 {
		goto dZ
	}
d0:
	ok = m.G1
	if ok == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ou = m.G1
	if ou == 1 {
		g = f
		h = e
		i = ai
		j = z
		k = Z
		l = b0
		n = aH
		o = v
		p = r
		q = 6
		goto a
	}
	b6 = e3
	goto a3
dL:
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW - 16
	nX = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(nX)))
	nY = *(*int32)(unsafe.Add(a, uint32(b1)))
	nZ = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	n0 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	n1 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aV = nY
	b2 = n1
	eU = nZ
	eV = n0
	goto dM
r:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = e2
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = eZ
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = e1
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 16
	e3 = 0
	goto q
dN:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 4
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	b3 = n8
	goto dO
dP:
	m.StepsLeft = b - 1
	oa = Fn2656(m, aV, b2)
	a = m.M
	b = m.StepsLeft
	ob = m.G1
	if ob == 1 {
		eZ = aV
		e0 = eU
		e1 = eV
		e2 = 0
		goto r
	}
	aj = oa
	goto dQ
dR:
	b4 = eV
	goto dS
dT:
	if b4 != 0 {
		eY = aV
		goto dY
	}
	iH = 0
	iI = base.B2i32(aj&1 == iH)
	if iI != iH {
		eW = iI
		goto dU
	}
	e3 = aj >> 1
	goto q
dV:
	m.StepsLeft = b - 1
	of = Fn2657(m, aj)
	a = m.M
	b = m.StepsLeft
	iJ = 1
	og = m.G1
	if og == iJ {
		eZ = eW
		e0 = aj
		e1 = b4
		e2 = iJ
		goto r
	}
	eX = of
	goto dW
dX:
	e3 = eX
	goto q
dZ:
	m.StepsLeft = b - 1
	Fn515(m, eY, b2)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		eZ = eY
		e0 = aj
		e1 = b4
		e2 = 2
		goto r
	}
	goto d0
d1:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	e5 = 0
	ox = m.G1
	if ox == 2 {
		goto d2
	}
	aW = b7
	b9 = Z
	e6 = e5
	e7 = e5
d3:
	oG = m.G1
	if oG == 2 {
		goto d4
	}
	ca = e5
d5:
	oN = m.G1
	iL = 0
	if base.B2i32(oN == iL)|base.B2i32(ca == iL) != 0 {
		goto d6
	}
	ak = e6
d7:
	oQ = m.G1
	if oQ != 0 {
		goto d8
	}
	cb = base.B2i32(ak == 2)
d9:
	oR = m.G1
	if oR == 0 {
		goto ea
	}
	e8 = aW
eb:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(ca == 1) != 0 {
		goto ec
	}
	e9 = e8
ed:
	oV = m.G1
	if oV == 0 {
		goto ee
	}
	fa = e9
ef:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(ca == 2) != 0 {
		goto eg
	}
eh:
	oY = m.G1
	if oY == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	o8 = m.G1
	if o8 == 1 {
		g = f
		h = e
		i = b7
		j = z
		k = Z
		l = e4
		n = aH
		o = v
		p = r
		q = 7
		goto a
	}
	fg = ff
	goto a6
d2:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 16
	oB = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(b8)))
	oD = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	oE = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	oF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aW = oC
	b9 = oF
	e6 = oD
	e7 = oE
	goto d3
t:
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = fe
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 + 4
	o4 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fb
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = fd
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 16
	ff = 0
	goto s
d4:
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ - 4
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	ca = oM
	goto d5
d6:
	m.StepsLeft = b - 1
	oO = Fn2656(m, aW, b9)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		fb = aW
		fc = e6
		fd = e7
		fe = 0
		goto t
	}
	ak = oO
	goto d7
d8:
	cb = e7
	goto d9
ea:
	if cb != 0 {
		fa = aW
		goto ef
	}
	iM = 0
	iN = base.B2i32(ak&1 == iM)
	if iN != iM {
		e8 = iN
		goto eb
	}
	ff = ak >> 1
	goto s
ec:
	m.StepsLeft = b - 1
	oT = Fn2657(m, ak)
	a = m.M
	b = m.StepsLeft
	iO = 1
	oU = m.G1
	if oU == iO {
		fb = e8
		fc = ak
		fd = cb
		fe = iO
		goto t
	}
	e9 = oT
	goto ed
ee:
	ff = e9
	goto s
eg:
	m.StepsLeft = b - 1
	Fn515(m, fa, b9)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		fb = fa
		fc = ak
		fd = cb
		fe = 2
		goto t
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	iP = Z
	goto a8
a9:
	if cf != 0 {
		goto ej
	}
	iQ = z
ek:
	I = cd
	J = z
	E = iQ
	K = ce
	L = aH
	goto b
ej:
	iQ = c
	goto ek
ba:
	iR = *(*int32)(unsafe.Add(a, uint32(H)))
	iS = f - 8
	pc = *(*int32)(unsafe.Add(a, uint32(iS)))
	R = pc
	s = iS
	D = iR
	aI = base.B2i32(iR&1 == 0)
	goto bb
bc:
	fh = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		cq = R
		cr = fh
		goto bg
	}
	iT = base.B2i32(R <= D)
	if R <= D {
		fE = iT
		an = fh
		goto V
	}
	I = iT
	J = s
	E = H
	K = D
	L = fh
	goto b
bd:
	fi = 0
	pf = m.G1
	if pf == 2 {
		goto el
	}
	aX = D
	cl = R
	fj = fi
	fk = fi
em:
	po = m.G1
	if po == 2 {
		goto en
	}
	cm = fi
eo:
	pv = m.G1
	iU = 0
	if base.B2i32(pv == iU)|base.B2i32(cm == iU) != 0 {
		goto ep
	}
	al = fj
eq:
	py = m.G1
	if py != 0 {
		goto er
	}
	cn = base.B2i32(al == 2)
es:
	pz = m.G1
	if pz == 0 {
		goto et
	}
	fl = aX
eu:
	pA = m.G1
	if base.B2i32(pA == 0)|base.B2i32(cm == 1) != 0 {
		goto ev
	}
	fm = fl
ew:
	pD = m.G1
	if pD == 0 {
		goto ex
	}
	fn = fm
ey:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(cm == 2) != 0 {
		goto ez
	}
eA:
	pG = m.G1
	if pG == 0 {
		goto eB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	pQ = m.G1
	if pQ == 1 {
		g = f
		h = e
		i = R
		j = s
		k = H
		l = D
		n = aI
		o = v
		p = r
		q = 8
		goto a
	}
	cp = fs
	goto be
el:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 16
	pj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(pj)))
	pk = *(*int32)(unsafe.Add(a, uint32(ck)))
	pl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	pn = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	aX = pk
	cl = pn
	fj = pl
	fk = pm
	goto em
v:
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = fr
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 4
	pM = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fo
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = fq
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP + 16
	fs = 0
	goto u
en:
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr - 4
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	cm = pu
	goto eo
ep:
	m.StepsLeft = b - 1
	pw = Fn2656(m, aX, cl)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		fo = aX
		fp = fj
		fq = fk
		fr = 0
		goto v
	}
	al = pw
	goto eq
er:
	cn = fk
	goto es
et:
	if cn != 0 {
		fn = aX
		goto ey
	}
	iV = 0
	iW = base.B2i32(al&1 == iV)
	if iW != iV {
		fl = iW
		goto eu
	}
	fs = al >> 1
	goto u
ev:
	m.StepsLeft = b - 1
	pB = Fn2657(m, al)
	a = m.M
	b = m.StepsLeft
	iX = 1
	pC = m.G1
	if pC == iX {
		fo = fl
		fp = al
		fq = cn
		fr = iX
		goto v
	}
	fm = pB
	goto ew
ex:
	fs = fm
	goto u
ez:
	m.StepsLeft = b - 1
	Fn515(m, fn, cl)
	a = m.M
	b = m.StepsLeft
	pF = m.G1
	if pF == 1 {
		fo = fn
		fp = al
		fq = cn
		fr = 2
		goto v
	}
	goto eA
eB:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	iY = base.B2i32(0 <= cp)
	if 0 <= cp {
		fE = iY
		an = aI
		goto V
	}
	I = iY
	J = s
	E = H
	K = D
	L = aI
	goto b
bh:
	ft = 0
	pT = m.G1
	if pT == 2 {
		goto eC
	}
	aY = cq
	ct = D
	fu = ft
	fv = ft
eD:
	p2 = m.G1
	if p2 == 2 {
		goto eE
	}
	cu = ft
eF:
	p9 = m.G1
	iZ = 0
	if base.B2i32(p9 == iZ)|base.B2i32(cu == iZ) != 0 {
		goto eG
	}
	am = fu
eH:
	qc = m.G1
	if qc != 0 {
		goto eI
	}
	cv = base.B2i32(am == 2)
eJ:
	qd = m.G1
	if qd == 0 {
		goto eK
	}
	fw = aY
eL:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(cu == 1) != 0 {
		goto eM
	}
	fx = fw
eN:
	qh = m.G1
	if qh == 0 {
		goto eO
	}
	fy = fx
eP:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(cu == 2) != 0 {
		goto eQ
	}
eR:
	qk = m.G1
	if qk == 0 {
		goto eS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	qu = m.G1
	if qu == 1 {
		g = f
		h = e
		i = cq
		j = s
		k = H
		l = D
		n = cr
		o = v
		p = r
		q = 9
		goto a
	}
	cx = fD
	goto bi
eC:
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW - 16
	pX = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(pX)))
	pY = *(*int32)(unsafe.Add(a, uint32(cs)))
	pZ = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	p0 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	p1 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aY = pY
	ct = p1
	fu = pZ
	fv = p0
	goto eD
x:
	ql = m.G2
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = fC
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp + 4
	qq = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fz
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = fA
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = fB
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 16
	fD = 0
	goto w
eE:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 4
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	cu = p8
	goto eF
eG:
	m.StepsLeft = b - 1
	qa = Fn2656(m, aY, ct)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		fz = aY
		fA = fu
		fB = fv
		fC = 0
		goto x
	}
	am = qa
	goto eH
eI:
	cv = fv
	goto eJ
eK:
	if cv != 0 {
		fy = aY
		goto eP
	}
	i0 = 0
	i1 = base.B2i32(am&1 == i0)
	if i1 != i0 {
		fw = i1
		goto eL
	}
	fD = am >> 1
	goto w
eM:
	m.StepsLeft = b - 1
	qf = Fn2657(m, am)
	a = m.M
	b = m.StepsLeft
	i2 = 1
	qg = m.G1
	if qg == i2 {
		fz = fw
		fA = am
		fB = cv
		fC = i2
		goto x
	}
	fx = qf
	goto eN
eO:
	fD = fx
	goto w
eQ:
	m.StepsLeft = b - 1
	Fn515(m, fy, ct)
	a = m.M
	b = m.StepsLeft
	qj = m.G1
	if qj == 1 {
		fz = fy
		fA = am
		fB = cv
		fC = 2
		goto x
	}
	goto eR
eS:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	i3 = base.B2i32(0 < cx)
	if 0 < cx {
		I = i3
		J = s
		E = H
		K = D
		L = cr
		goto b
	}
	i4 = i3
	goto bk
bl:
	i5 = *(*int32)(unsafe.Add(a, uint32(s)))
	qx = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = i5
	S = qx
	cy = base.B2i32(i5&1 == 0)
	goto bm
bn:
	if cy != 0 {
		cG = ao
		fR = cy
		goto bs
	}
	i6 = 0
	fF = base.B2i32(S&1 == i6)
	if fF != i6 {
		cz = fF
		goto bo
	}
	qz = base.B2i32(ao < S)
	if ao < S {
		goto eT
	}
	i7 = s
eU:
	I = qz
	J = s
	E = i7
	K = fF
	L = an
	goto b
eT:
	i7 = c
	goto eU
bp:
	fG = 0
	qB = m.G1
	if qB == 2 {
		goto eV
	}
	aZ = S
	cB = ao
	fH = fG
	fI = fG
eW:
	qK = m.G1
	if qK == 2 {
		goto eX
	}
	cC = fG
eY:
	qR = m.G1
	i8 = 0
	if base.B2i32(qR == i8)|base.B2i32(cC == i8) != 0 {
		goto eZ
	}
	ap = fH
e0:
	qU = m.G1
	if qU != 0 {
		goto e1
	}
	cD = base.B2i32(ap == 2)
e2:
	qV = m.G1
	if qV == 0 {
		goto e3
	}
	fJ = aZ
e4:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(cC == 1) != 0 {
		goto e5
	}
	fK = fJ
e6:
	qZ = m.G1
	if qZ == 0 {
		goto e7
	}
	fL = fK
e8:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(cC == 2) != 0 {
		goto e9
	}
fa:
	q2 = m.G1
	if q2 == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	rc = m.G1
	if rc == 1 {
		g = f
		h = e
		i = ao
		j = s
		k = S
		l = cz
		n = an
		o = v
		p = r
		q = 10
		goto a
	}
	cF = fQ
	goto bq
eV:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 16
	qF = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(cA)))
	qH = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	qJ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	aZ = qG
	cB = qJ
	fH = qH
	fI = qI
	goto eW
z:
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = fP
	q5 = m.G2
	q6 = m.G2
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = q7 + 4
	q8 = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(q8)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fM
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = fN
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = fO
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb + 16
	fQ = 0
	goto y
eX:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	cC = qQ
	goto eY
eZ:
	m.StepsLeft = b - 1
	qS = Fn2656(m, aZ, cB)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		fM = aZ
		fN = fH
		fO = fI
		fP = 0
		goto z
	}
	ap = qS
	goto e0
e1:
	cD = fI
	goto e2
e3:
	if cD != 0 {
		fL = aZ
		goto e8
	}
	i9 = 0
	ja = base.B2i32(ap&1 == i9)
	if ja != i9 {
		fJ = ja
		goto e4
	}
	fQ = ap >> 1
	goto y
e5:
	m.StepsLeft = b - 1
	qX = Fn2657(m, ap)
	a = m.M
	b = m.StepsLeft
	jb = 1
	qY = m.G1
	if qY == jb {
		fM = fJ
		fN = ap
		fO = cD
		fP = jb
		goto z
	}
	fK = qX
	goto e6
e7:
	fQ = fK
	goto y
e9:
	m.StepsLeft = b - 1
	Fn515(m, fL, cB)
	a = m.M
	b = m.StepsLeft
	q1 = m.G1
	if q1 == 1 {
		fM = fL
		fN = ap
		fO = cD
		fP = 2
		goto z
	}
	goto fa
fb:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	re = base.B2i32(0 < cF)
	if 0 < cF {
		goto fc
	}
	jc = s
fd:
	I = re
	J = s
	E = jc
	K = cz
	L = an
	goto b
fc:
	jc = c
	goto fd
bt:
	fS = 0
	rg = m.G1
	if rg == 2 {
		goto fe
	}
	a0 = cG
	cI = S
	fT = fS
	fU = fS
ff:
	rp = m.G1
	if rp == 2 {
		goto fg
	}
	cJ = fS
fh:
	rw = m.G1
	jd = 0
	if base.B2i32(rw == jd)|base.B2i32(cJ == jd) != 0 {
		goto fi
	}
	aq = fT
fj:
	rz = m.G1
	if rz != 0 {
		goto fk
	}
	cK = base.B2i32(aq == 2)
fl:
	rA = m.G1
	if rA == 0 {
		goto fm
	}
	fV = a0
fn:
	rB = m.G1
	if base.B2i32(rB == 0)|base.B2i32(cJ == 1) != 0 {
		goto fo
	}
	fW = fV
fp:
	rE = m.G1
	if rE == 0 {
		goto fq
	}
	fX = fW
fr:
	rF = m.G1
	if base.B2i32(rF == 0)|base.B2i32(cJ == 2) != 0 {
		goto fs
	}
ft:
	rH = m.G1
	if rH == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	rR = m.G1
	if rR == 1 {
		g = f
		h = e
		i = cG
		j = s
		k = S
		l = fR
		n = an
		o = v
		p = r
		q = 11
		goto a
	}
	f3 = f2
	goto bu
fe:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 16
	rk = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(rk)))
	rl = *(*int32)(unsafe.Add(a, uint32(cH)))
	rm = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	rn = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	a0 = rl
	cI = ro
	fT = rm
	fU = rn
	goto ff
B:
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rJ))) = f1
	rK = m.G2
	rL = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	*(*int32)(unsafe.Add(a, uint32(rK))) = rM + 4
	rN = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(rN)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = fY
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = fZ
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = f0
	rO = m.G2
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rQ + 16
	f2 = 0
	goto A
fg:
	rq = m.G2
	rr = m.G2
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(rq))) = rs - 4
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	cJ = rv
	goto fh
fi:
	m.StepsLeft = b - 1
	rx = Fn2656(m, a0, cI)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		fY = a0
		fZ = fT
		f0 = fU
		f1 = 0
		goto B
	}
	aq = rx
	goto fj
fk:
	cK = fU
	goto fl
fm:
	if cK != 0 {
		fX = a0
		goto fr
	}
	je = 0
	jf = base.B2i32(aq&1 == je)
	if jf != je {
		fV = jf
		goto fn
	}
	f2 = aq >> 1
	goto A
fo:
	m.StepsLeft = b - 1
	rC = Fn2657(m, aq)
	a = m.M
	b = m.StepsLeft
	jg = 1
	rD = m.G1
	if rD == jg {
		fY = fV
		fZ = aq
		f0 = cK
		f1 = jg
		goto B
	}
	fW = rC
	goto fp
fq:
	f2 = fW
	goto A
fs:
	m.StepsLeft = b - 1
	Fn515(m, fX, cI)
	a = m.M
	b = m.StepsLeft
	rG = m.G1
	if rG == 1 {
		fY = fX
		fZ = aq
		f0 = cK
		f1 = 2
		goto B
	}
	goto ft
fu:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	jh = int32(uint32(f3) >> 31)
	if jh != 0 {
		goto fv
	}
	ji = s
fw:
	jj = jh
	jk = ji
	goto bw
fv:
	ji = c
	goto fw
bx:
	jl = *(*int32)(unsafe.Add(a, uint32(E)))
	jm = f - 8
	jn = c
	t = jl
	F = jl & 1
	goto by
bz:
	jo = *(*int32)(unsafe.Add(a, uint32(T)))
	ar = jo
	cM = base.B2i32(jo&1 == 0)
	goto bA
bB:
	if cM != 0 {
		cU = ar
		cV = cM
		goto bG
	}
	jp = 0
	cN = base.B2i32(F == jp)
	if cN != jp {
		a1 = cN
		goto bC
	}
	jq = base.B2i32(ar < t)
	if ar < t {
		bd = aa
		be = jq
		bf = T
		bg = cN
		goto g
	}
	gt = jq
	gu = cN
	goto X
bD:
	f6 = 0
	rX = m.G1
	if rX == 2 {
		goto fx
	}
	a2 = t
	cP = ar
	f7 = f6
	f8 = f6
fy:
	r6 = m.G1
	if r6 == 2 {
		goto fz
	}
	cQ = f6
fA:
	sd = m.G1
	jr = 0
	if base.B2i32(sd == jr)|base.B2i32(cQ == jr) != 0 {
		goto fB
	}
	as = f7
fC:
	sg = m.G1
	if sg != 0 {
		goto fD
	}
	cR = base.B2i32(as == 2)
fE:
	sh = m.G1
	if sh == 0 {
		goto fF
	}
	f9 = a2
fG:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(cQ == 1) != 0 {
		goto fH
	}
	ga = f9
fI:
	sl = m.G1
	if sl == 0 {
		goto fJ
	}
	gb = ga
fK:
	sm = m.G1
	if base.B2i32(sm == 0)|base.B2i32(cQ == 2) != 0 {
		goto fL
	}
fM:
	so = m.G1
	if so == 0 {
		goto fN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	sy = m.G1
	if sy == 1 {
		g = f
		h = e
		i = aa
		j = ar
		k = T
		l = t
		n = F
		o = a1
		p = r
		q = 12
		goto a
	}
	cT = gg
	goto bE
fx:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 16
	r1 = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(r1)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	r5 = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	a2 = r2
	cP = r5
	f7 = r3
	f8 = r4
	goto fy
D:
	sp = m.G2
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = gf
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st + 4
	su = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = gc
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = ge
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx + 16
	gg = 0
	goto C
fz:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	cQ = sc
	goto fA
fB:
	m.StepsLeft = b - 1
	se = Fn2656(m, a2, cP)
	a = m.M
	b = m.StepsLeft
	sf = m.G1
	if sf == 1 {
		gc = a2
		gd = f7
		ge = f8
		gf = 0
		goto D
	}
	as = se
	goto fC
fD:
	cR = f8
	goto fE
fF:
	if cR != 0 {
		gb = a2
		goto fK
	}
	js = 0
	jt = base.B2i32(as&1 == js)
	if jt != js {
		f9 = jt
		goto fG
	}
	gg = as >> 1
	goto C
fH:
	m.StepsLeft = b - 1
	sj = Fn2657(m, as)
	a = m.M
	b = m.StepsLeft
	ju = 1
	sk = m.G1
	if sk == ju {
		gc = f9
		gd = as
		ge = cR
		gf = ju
		goto D
	}
	ga = sj
	goto fI
fJ:
	gg = ga
	goto C
fL:
	m.StepsLeft = b - 1
	Fn515(m, gb, cP)
	a = m.M
	b = m.StepsLeft
	sn = m.G1
	if sn == 1 {
		gc = gb
		gd = as
		ge = cR
		gf = 2
		goto D
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	jv = base.B2i32(cT <= 0)
	if cT <= 0 {
		gt = jv
		gu = a1
		goto X
	}
	bd = aa
	be = jv
	bf = T
	bg = a1
	goto g
bH:
	gh = 0
	sB = m.G1
	if sB == 2 {
		goto fO
	}
	a3 = cU
	cX = t
	gi = gh
	gj = gh
fP:
	sK = m.G1
	if sK == 2 {
		goto fQ
	}
	cY = gh
fR:
	sR = m.G1
	jw = 0
	if base.B2i32(sR == jw)|base.B2i32(cY == jw) != 0 {
		goto fS
	}
	at = gi
fT:
	sU = m.G1
	if sU != 0 {
		goto fU
	}
	cZ = base.B2i32(at == 2)
fV:
	sV = m.G1
	if sV == 0 {
		goto fW
	}
	gk = a3
fX:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(cY == 1) != 0 {
		goto fY
	}
	gl = gk
fZ:
	sZ = m.G1
	if sZ == 0 {
		goto f0
	}
	gm = gl
f1:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(cY == 2) != 0 {
		goto f2
	}
f3:
	s2 = m.G1
	if s2 == 0 {
		goto f4
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	tc = m.G1
	if tc == 1 {
		g = f
		h = e
		i = aa
		j = cU
		k = T
		l = t
		n = F
		o = cV
		p = r
		q = 13
		goto a
	}
	c1 = gs
	goto bI
fO:
	sC = m.G2
	sD = m.G2
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = sE - 16
	sF = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(sF)))
	sG = *(*int32)(unsafe.Add(a, uint32(cW)))
	sH = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	sI = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	sJ = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	a3 = sG
	cX = sJ
	gi = sH
	gj = sI
	goto fP
F:
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = gr
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(s8)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = gn
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = gq
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 16
	gs = 0
	goto E
fQ:
	sL = m.G2
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sL))) = sN - 4
	sO = m.G2
	sP = *(*int32)(unsafe.Add(a, uint32(sO)))
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	cY = sQ
	goto fR
fS:
	m.StepsLeft = b - 1
	sS = Fn2656(m, a3, cX)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		gn = a3
		gp = gi
		gq = gj
		gr = 0
		goto F
	}
	at = sS
	goto fT
fU:
	cZ = gj
	goto fV
fW:
	if cZ != 0 {
		gm = a3
		goto f1
	}
	jx = 0
	jy = base.B2i32(at&1 == jx)
	if jy != jx {
		gk = jy
		goto fX
	}
	gs = at >> 1
	goto E
fY:
	m.StepsLeft = b - 1
	sX = Fn2657(m, at)
	a = m.M
	b = m.StepsLeft
	jz = 1
	sY = m.G1
	if sY == jz {
		gn = gk
		gp = at
		gq = cZ
		gr = jz
		goto F
	}
	gl = sX
	goto fZ
f0:
	gs = gl
	goto E
f2:
	m.StepsLeft = b - 1
	Fn515(m, gm, cX)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		gn = gm
		gp = at
		gq = cZ
		gr = 2
		goto F
	}
	goto f3
f4:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	jA = base.B2i32(c1 < 0)
	if c1 < 0 {
		bd = aa
		be = jA
		bf = T
		bg = cV
		goto g
	}
	jB = jA
	goto bK
bM:
	tf = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = tf
	c2 = base.B2i32(F == 0)
	goto bN
bO:
	if c2 != 0 {
		da = ab
		db = c2
		goto bT
	}
	jE = 0
	c3 = base.B2i32(ab&1 == jE)
	if c3 != jE {
		a4 = c3
		goto bP
	}
	jF = base.B2i32(t < ab)
	if t < ab {
		a9 = y
		ba = jF
		bb = A
		bc = c3
		goto f
	}
	gR = jF
	aw = c3
	goto Y
bQ:
	gv = 0
	ti = m.G1
	if ti == 2 {
		goto f5
	}
	a5 = ab
	c5 = t
	gw = gv
	gx = gv
f6:
	tr = m.G1
	if tr == 2 {
		goto f7
	}
	c6 = gv
f8:
	ty = m.G1
	jG = 0
	if base.B2i32(ty == jG)|base.B2i32(c6 == jG) != 0 {
		goto f9
	}
	au = gw
ga:
	tB = m.G1
	if tB != 0 {
		goto gb
	}
	c7 = base.B2i32(au == 2)
gc:
	tC = m.G1
	if tC == 0 {
		goto gd
	}
	gy = a5
ge:
	tD = m.G1
	if base.B2i32(tD == 0)|base.B2i32(c6 == 1) != 0 {
		goto gf
	}
	gz = gy
gg:
	tG = m.G1
	if tG == 0 {
		goto gh
	}
	gA = gz
gi:
	tH = m.G1
	if base.B2i32(tH == 0)|base.B2i32(c6 == 2) != 0 {
		goto gj
	}
gk:
	tJ = m.G1
	if tJ == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	tT = m.G1
	if tT == 1 {
		g = f
		h = e
		i = y
		j = ab
		k = A
		l = t
		n = F
		o = a4
		p = r
		q = 14
		goto a
	}
	c9 = gF
	goto bR
f5:
	tj = m.G2
	tk = m.G2
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = tl - 16
	tm = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(tm)))
	tn = *(*int32)(unsafe.Add(a, uint32(c4)))
	to = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	tq = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	a5 = tn
	c5 = tq
	gw = to
	gx = tp
	goto f6
H:
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	*(*int32)(unsafe.Add(a, uint32(tL))) = gE
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO + 4
	tP = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = gB
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = gD
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 16
	gF = 0
	goto G
f7:
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu - 4
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	c6 = tx
	goto f8
f9:
	m.StepsLeft = b - 1
	tz = Fn2656(m, a5, c5)
	a = m.M
	b = m.StepsLeft
	tA = m.G1
	if tA == 1 {
		gB = a5
		gC = gw
		gD = gx
		gE = 0
		goto H
	}
	au = tz
	goto ga
gb:
	c7 = gx
	goto gc
gd:
	if c7 != 0 {
		gA = a5
		goto gi
	}
	jH = 0
	jI = base.B2i32(au&1 == jH)
	if jI != jH {
		gy = jI
		goto ge
	}
	gF = au >> 1
	goto G
gf:
	m.StepsLeft = b - 1
	tE = Fn2657(m, au)
	a = m.M
	b = m.StepsLeft
	jJ = 1
	tF = m.G1
	if tF == jJ {
		gB = gy
		gC = au
		gD = c7
		gE = jJ
		goto H
	}
	gz = tE
	goto gg
gh:
	gF = gz
	goto G
gj:
	m.StepsLeft = b - 1
	Fn515(m, gA, c5)
	a = m.M
	b = m.StepsLeft
	tI = m.G1
	if tI == 1 {
		gB = gA
		gC = au
		gD = c7
		gE = 2
		goto H
	}
	goto gk
gl:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	jK = base.B2i32(c9 <= 0)
	if c9 <= 0 {
		gR = jK
		aw = a4
		goto Y
	}
	a9 = y
	ba = jK
	bb = A
	bc = a4
	goto f
bU:
	gG = 0
	tW = m.G1
	if tW == 2 {
		goto gm
	}
	a6 = t
	dd = da
	gH = gG
	gI = gG
gn:
	t5 = m.G1
	if t5 == 2 {
		goto gp
	}
	de = gG
gq:
	uc = m.G1
	jL = 0
	if base.B2i32(uc == jL)|base.B2i32(de == jL) != 0 {
		goto gr
	}
	av = gH
gs:
	uf = m.G1
	if uf != 0 {
		goto gt
	}
	df = base.B2i32(av == 2)
gu:
	ug = m.G1
	if ug == 0 {
		goto gv
	}
	gJ = a6
gw:
	uh = m.G1
	if base.B2i32(uh == 0)|base.B2i32(de == 1) != 0 {
		goto gx
	}
	gK = gJ
gy:
	uk = m.G1
	if uk == 0 {
		goto gz
	}
	gL = gK
gA:
	ul = m.G1
	if base.B2i32(ul == 0)|base.B2i32(de == 2) != 0 {
		goto gB
	}
gC:
	un = m.G1
	if un == 0 {
		goto gD
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ux = m.G1
	if ux == 1 {
		g = f
		h = e
		i = y
		j = da
		k = A
		l = t
		n = F
		o = db
		p = r
		q = 15
		goto a
	}
	dh = gQ
	goto bV
gm:
	tX = m.G2
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tX))) = tZ - 16
	t0 = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(t0)))
	t1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	t2 = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	t3 = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	t4 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	a6 = t1
	dd = t4
	gH = t2
	gI = t3
	goto gn
J:
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(up))) = gP
	uq = m.G2
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	*(*int32)(unsafe.Add(a, uint32(uq))) = us + 4
	ut = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(ut)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = gM
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = gO
	uu = m.G2
	uv = m.G2
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw + 16
	gQ = 0
	goto I
gp:
	t6 = m.G2
	t7 = m.G2
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	*(*int32)(unsafe.Add(a, uint32(t6))) = t8 - 4
	t9 = m.G2
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = *(*int32)(unsafe.Add(a, uint32(ua)))
	de = ub
	goto gq
gr:
	m.StepsLeft = b - 1
	ud = Fn2656(m, a6, dd)
	a = m.M
	b = m.StepsLeft
	ue = m.G1
	if ue == 1 {
		gM = a6
		gN = gH
		gO = gI
		gP = 0
		goto J
	}
	av = ud
	goto gs
gt:
	df = gI
	goto gu
gv:
	if df != 0 {
		gL = a6
		goto gA
	}
	jM = 0
	jN = base.B2i32(av&1 == jM)
	if jN != jM {
		gJ = jN
		goto gw
	}
	gQ = av >> 1
	goto I
gx:
	m.StepsLeft = b - 1
	ui = Fn2657(m, av)
	a = m.M
	b = m.StepsLeft
	jO = 1
	uj = m.G1
	if uj == jO {
		gM = gJ
		gN = av
		gO = df
		gP = jO
		goto J
	}
	gK = ui
	goto gy
gz:
	gQ = gK
	goto I
gB:
	m.StepsLeft = b - 1
	Fn515(m, gL, dd)
	a = m.M
	b = m.StepsLeft
	um = m.G1
	if um == 1 {
		gM = gL
		gN = av
		gO = df
		gP = 2
		goto J
	}
	goto gC
gD:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	jP = base.B2i32(dh < 0)
	if dh < 0 {
		a9 = y
		ba = jP
		bb = A
		bc = db
		goto f
	}
	jQ = jP
	goto bX
bY:
	if uint32(A) <= uint32(y) {
		goto gE
	}
	a7 = y
	a8 = A
gF:
	uA = base.B2i32(uint32(a8) <= uint32(a7))
	if uint32(a8) <= uint32(a7) {
		aa = a7
		f4 = uA
		T = a8
		f5 = aw
		goto W
	}
	jS = a7 + 8
	di = jS
	dj = base.B2i32(f-jS < 9)
	ac = a8
	goto bZ
gE:
	xJ = *(*int64)(unsafe.Add(a, uint32(A)))
	xK = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(A))) = xK
	*(*int64)(unsafe.Add(a, uint32(y))) = xJ
	jR = 8
	a7 = y - jR
	a8 = A + jR
	goto gF
b0:
	if dj != 0 {
		jT = dj
		goto b4
	}
	dk = e - 1
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn735(m, di, f, dk)
	a = m.M
	b = m.StepsLeft
	uD = m.G1
	if uD == 1 {
		g = f
		h = e
		i = di
		j = dk
		k = ac
		l = t
		n = F
		o = aw
		p = r
		q = 16
		goto a
	}
	goto b3
b5:
	aJ = ac - c
	if aJ <= 8 {
		goto c
	}
	jU = int32(uint32(aJ) >> 3)
	jV = e - 1
	jW = base.B2i32(135 < uint32(aJ))
	if 135 < uint32(aJ) {
		d0 = ac
		e = jV
		d1 = aJ
		O = jU
		d2 = ac
		br = jW
		P = F
		v = aw
		goto aj
	}
	gS = ac
	gT = jV
	bh = aJ
	gU = jU
	U = ac
	gV = jW
	gW = F
	gX = aw
	goto Z
b6:
	y = a9 - 8
	jC = ba
	A = bb
	jD = bc
	goto bL
b7:
	aa = bd
	f4 = be
	T = bf + 8
	f5 = bg
	goto W
b8:
	jX = c + 8
	if uint32(U) <= uint32(jX) {
		goto c
	}
	uI = base.B2i32(bh < 9)
	if bh < 9 {
		goto c
	}
	jY = uI
	jZ = c
	j0 = jX
	goto b9
cb:
	uK = *(*int32)(unsafe.Add(a, uint32(dl+12)))
	uL = *(*int32)(unsafe.Add(a, uint32(c)))
	j5 = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	j6 = j5 & 1
	aK = j6
	w = gY
	dm = base.B2i32(j6 == 0)
	ad = uL
	u = j5
	az = uK
	goto cc
cd:
	if dm != 0 {
		kb = dm
		dt = ad
		goto ci
	}
	if ad&1 == 0 {
		bi = w
		goto ce
	}
	uN = base.B2i32(u < ad)
	if u < ad {
		dR = w
		bn = ax
		bo = ay
		goto h
	}
	hl = w
	hm = uN
	goto aa
cf:
	gZ = 0
	uP = m.G1
	if uP == 2 {
		goto gG
	}
	bj = ad
	do = u
	g0 = gZ
	g1 = gZ
gH:
	uY = m.G1
	if uY == 2 {
		goto gI
	}
	dp = gZ
gJ:
	u5 = m.G1
	j7 = 0
	if base.B2i32(u5 == j7)|base.B2i32(dp == j7) != 0 {
		goto gK
	}
	aA = g0
gL:
	u8 = m.G1
	if u8 != 0 {
		goto gM
	}
	dq = base.B2i32(aA == 2)
gN:
	u9 = m.G1
	if u9 == 0 {
		goto gO
	}
	g2 = bj
gP:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(dp == 1) != 0 {
		goto gQ
	}
	g3 = g2
gR:
	vd = m.G1
	if vd == 0 {
		goto gS
	}
	g4 = g3
gT:
	ve = m.G1
	if base.B2i32(ve == 0)|base.B2i32(dp == 2) != 0 {
		goto gU
	}
gV:
	vg = m.G1
	if vg == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	vq = m.G1
	if vq == 1 {
		g = aK
		h = w
		i = bi
		j = ad
		k = U
		l = ax
		n = u
		o = az
		p = ay
		q = 17
		goto a
	}
	ds = g9
	goto cg
gG:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 16
	uT = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(uT)))
	uU = *(*int32)(unsafe.Add(a, uint32(dn)))
	uV = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	uX = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	bj = uU
	do = uX
	g0 = uV
	g1 = uW
	goto gH
L:
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vi))) = g8
	vj = m.G2
	vk = m.G2
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = vl + 4
	vm = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = g5
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(dr)+12)) = g7
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 16
	g9 = 0
	goto K
gI:
	uZ = m.G2
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	*(*int32)(unsafe.Add(a, uint32(uZ))) = u1 - 4
	u2 = m.G2
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	dp = u4
	goto gJ
gK:
	m.StepsLeft = b - 1
	u6 = Fn2656(m, bj, do)
	a = m.M
	b = m.StepsLeft
	u7 = m.G1
	if u7 == 1 {
		g5 = bj
		g6 = g0
		g7 = g1
		g8 = 0
		goto L
	}
	aA = u6
	goto gL
gM:
	dq = g1
	goto gN
gO:
	if dq != 0 {
		g4 = bj
		goto gT
	}
	j8 = 0
	j9 = base.B2i32(aA&1 == j8)
	if j9 != j8 {
		g2 = j9
		goto gP
	}
	g9 = aA >> 1
	goto K
gQ:
	m.StepsLeft = b - 1
	vb = Fn2657(m, aA)
	a = m.M
	b = m.StepsLeft
	ka = 1
	vc = m.G1
	if vc == ka {
		g5 = g2
		g6 = aA
		g7 = dq
		g8 = ka
		goto L
	}
	g3 = vb
	goto gR
gS:
	g9 = g3
	goto K
gU:
	m.StepsLeft = b - 1
	Fn515(m, g4, do)
	a = m.M
	b = m.StepsLeft
	vf = m.G1
	if vf == 1 {
		g5 = g4
		g6 = aA
		g7 = dq
		g8 = 2
		goto L
	}
	goto gV
gW:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	vs = base.B2i32(ds <= 0)
	if ds <= 0 {
		hl = bi
		hm = vs
		goto aa
	}
	dR = bi
	bn = ax
	bo = ay
	goto h
cj:
	du = kb
	goto ck
cl:
	ha = 0
	vv = m.G1
	if vv == 2 {
		goto gX
	}
	bk = u
	dw = dt
	hb = ha
	hc = ha
gY:
	vE = m.G1
	if vE == 2 {
		goto gZ
	}
	dx = ha
g0:
	vL = m.G1
	kc = 0
	if base.B2i32(vL == kc)|base.B2i32(dx == kc) != 0 {
		goto g1
	}
	aB = hb
g2:
	vO = m.G1
	if vO != 0 {
		goto g3
	}
	dy = base.B2i32(aB == 2)
g4:
	vP = m.G1
	if vP == 0 {
		goto g5
	}
	hd = bk
g6:
	vQ = m.G1
	if base.B2i32(vQ == 0)|base.B2i32(dx == 1) != 0 {
		goto g7
	}
	he = hd
g8:
	vT = m.G1
	if vT == 0 {
		goto g9
	}
	hf = he
ha:
	vU = m.G1
	if base.B2i32(vU == 0)|base.B2i32(dx == 2) != 0 {
		goto hb
	}
hc:
	vW = m.G1
	if vW == 0 {
		goto hd
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	v6 = m.G1
	if v6 == 1 {
		g = aK
		h = w
		i = du
		j = dt
		k = U
		l = ax
		n = u
		o = az
		p = ay
		q = 18
		goto a
	}
	dA = hk
	goto cm
gX:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 16
	vz = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(vz)))
	vA = *(*int32)(unsafe.Add(a, uint32(dv)))
	vB = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	vC = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	bk = vA
	dw = vD
	hb = vB
	hc = vC
	goto gY
N:
	vX = m.G2
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = hj
	vZ = m.G2
	v0 = m.G2
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = v1 + 4
	v2 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hg
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(dz)+12)) = hi
	v3 = m.G2
	v4 = m.G2
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	*(*int32)(unsafe.Add(a, uint32(v3))) = v5 + 16
	hk = 0
	goto M
gZ:
	vF = m.G2
	vG = m.G2
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH - 4
	vI = m.G2
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)))
	dx = vK
	goto g0
g1:
	m.StepsLeft = b - 1
	vM = Fn2656(m, bk, dw)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		hg = bk
		hh = hb
		hi = hc
		hj = 0
		goto N
	}
	aB = vM
	goto g2
g3:
	dy = hc
	goto g4
g5:
	if dy != 0 {
		hf = bk
		goto ha
	}
	kd = 0
	ke = base.B2i32(aB&1 == kd)
	if ke != kd {
		hd = ke
		goto g6
	}
	hk = aB >> 1
	goto M
g7:
	m.StepsLeft = b - 1
	vR = Fn2657(m, aB)
	a = m.M
	b = m.StepsLeft
	kf = 1
	vS = m.G1
	if vS == kf {
		hg = hd
		hh = aB
		hi = dy
		hj = kf
		goto N
	}
	he = vR
	goto g8
g9:
	hk = he
	goto M
hb:
	m.StepsLeft = b - 1
	Fn515(m, hf, dw)
	a = m.M
	b = m.StepsLeft
	vV = m.G1
	if vV == 1 {
		hg = hf
		hh = aB
		hi = dy
		hj = 2
		goto N
	}
	goto hc
hd:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	v8 = base.B2i32(dA < 0)
	if dA < 0 {
		dR = du
		bn = ax
		bo = ay
		goto h
	}
	kg = v8
	goto co
cq:
	kk = V - 8
	wa = *(*int32)(unsafe.Add(a, uint32(kk)))
	aL = kk
	W = wa
	aM = base.B2i32(aK == 0)
	goto cr
cs:
	hn = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		dH = W
		dI = hn
		goto cw
	}
	kl = base.B2i32(W <= u)
	if W <= u {
		aE = V
		bp = kl
		bq = hn
		goto d
	}
	dP = kl
	dQ = hn
	goto ab
ct:
	ho = 0
	wd = m.G1
	if wd == 2 {
		goto he
	}
	bl = u
	dC = W
	hp = ho
	hq = ho
hf:
	wm = m.G1
	if wm == 2 {
		goto hg
	}
	dD = ho
hh:
	wt = m.G1
	km = 0
	if base.B2i32(wt == km)|base.B2i32(dD == km) != 0 {
		goto hi
	}
	aC = hp
hj:
	ww = m.G1
	if ww != 0 {
		goto hk
	}
	dE = base.B2i32(aC == 2)
hl:
	wx = m.G1
	if wx == 0 {
		goto hm
	}
	hr = bl
hn:
	wy = m.G1
	if base.B2i32(wy == 0)|base.B2i32(dD == 1) != 0 {
		goto ho
	}
	hs = hr
hp:
	wB = m.G1
	if wB == 0 {
		goto hq
	}
	ht = hs
hr:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(dD == 2) != 0 {
		goto hs
	}
ht:
	wE = m.G1
	if wE == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	wO = m.G1
	if wO == 1 {
		g = aK
		h = w
		i = V
		j = aL
		k = U
		l = W
		n = u
		o = az
		p = aM
		q = 19
		goto a
	}
	dG = hy
	goto cu
he:
	we = m.G2
	wf = m.G2
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	*(*int32)(unsafe.Add(a, uint32(we))) = wg - 16
	wh = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(wh)))
	wi = *(*int32)(unsafe.Add(a, uint32(dB)))
	wj = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	wl = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bl = wi
	dC = wl
	hp = wj
	hq = wk
	goto hf
P:
	wF = m.G2
	wG = *(*int32)(unsafe.Add(a, uint32(wF)))
	*(*int32)(unsafe.Add(a, uint32(wG))) = hx
	wH = m.G2
	wI = m.G2
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	*(*int32)(unsafe.Add(a, uint32(wH))) = wJ + 4
	wK = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = hu
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = hv
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = hw
	wL = m.G2
	wM = m.G2
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = wN + 16
	hy = 0
	goto O
hg:
	wn = m.G2
	wo = m.G2
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	*(*int32)(unsafe.Add(a, uint32(wn))) = wp - 4
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)))
	dD = ws
	goto hh
hi:
	m.StepsLeft = b - 1
	wu = Fn2656(m, bl, dC)
	a = m.M
	b = m.StepsLeft
	wv = m.G1
	if wv == 1 {
		hu = bl
		hv = hp
		hw = hq
		hx = 0
		goto P
	}
	aC = wu
	goto hj
hk:
	dE = hq
	goto hl
hm:
	if dE != 0 {
		ht = bl
		goto hr
	}
	kn = 0
	ko = base.B2i32(aC&1 == kn)
	if ko != kn {
		hr = ko
		goto hn
	}
	hy = aC >> 1
	goto O
ho:
	m.StepsLeft = b - 1
	wz = Fn2657(m, aC)
	a = m.M
	b = m.StepsLeft
	kp = 1
	wA = m.G1
	if wA == kp {
		hu = hr
		hv = aC
		hw = dE
		hx = kp
		goto P
	}
	hs = wz
	goto hp
hq:
	hy = hs
	goto O
hs:
	m.StepsLeft = b - 1
	Fn515(m, ht, dC)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		hu = ht
		hv = aC
		hw = dE
		hx = 2
		goto P
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	kq = base.B2i32(0 <= dG)
	if 0 <= dG {
		aE = V
		bp = kq
		bq = aM
		goto d
	}
	dP = kq
	dQ = aM
	goto ab
cx:
	hz = 0
	wR = m.G1
	if wR == 2 {
		goto hv
	}
	bm = dH
	dK = u
	hA = hz
	hB = hz
hw:
	w0 = m.G1
	if w0 == 2 {
		goto hx
	}
	dL = hz
hy:
	w7 = m.G1
	kr = 0
	if base.B2i32(w7 == kr)|base.B2i32(dL == kr) != 0 {
		goto hz
	}
	aD = hA
hA:
	xa = m.G1
	if xa != 0 {
		goto hB
	}
	dM = base.B2i32(aD == 2)
hC:
	xb = m.G1
	if xb == 0 {
		goto hD
	}
	hC = bm
hE:
	xc = m.G1
	if base.B2i32(xc == 0)|base.B2i32(dL == 1) != 0 {
		goto hF
	}
	hD = hC
hG:
	xf = m.G1
	if xf == 0 {
		goto hH
	}
	hE = hD
hI:
	xg = m.G1
	if base.B2i32(xg == 0)|base.B2i32(dL == 2) != 0 {
		goto hJ
	}
hK:
	xi = m.G1
	if xi == 0 {
		goto hL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	xs = m.G1
	if xs == 1 {
		g = aK
		h = w
		i = V
		j = aL
		k = U
		l = dH
		n = u
		o = az
		p = dI
		q = 20
		goto a
	}
	dO = hJ
	goto cy
hv:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 16
	wV = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	wX = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bm = wW
	dK = wZ
	hA = wX
	hB = wY
	goto hw
R:
	xj = m.G2
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = hI
	xl = m.G2
	xm = m.G2
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	*(*int32)(unsafe.Add(a, uint32(xl))) = xn + 4
	xo = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(xo)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = hF
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = hG
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = hH
	xp = m.G2
	xq = m.G2
	xr = *(*int32)(unsafe.Add(a, uint32(xq)))
	*(*int32)(unsafe.Add(a, uint32(xp))) = xr + 16
	hJ = 0
	goto Q
hx:
	w1 = m.G2
	w2 = m.G2
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	*(*int32)(unsafe.Add(a, uint32(w1))) = w3 - 4
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	dL = w6
	goto hy
hz:
	m.StepsLeft = b - 1
	w8 = Fn2656(m, bm, dK)
	a = m.M
	b = m.StepsLeft
	w9 = m.G1
	if w9 == 1 {
		hF = bm
		hG = hA
		hH = hB
		hI = 0
		goto R
	}
	aD = w8
	goto hA
hB:
	dM = hB
	goto hC
hD:
	if dM != 0 {
		hE = bm
		goto hI
	}
	ks = 0
	kt = base.B2i32(aD&1 == ks)
	if kt != ks {
		hC = kt
		goto hE
	}
	hJ = aD >> 1
	goto Q
hF:
	m.StepsLeft = b - 1
	xd = Fn2657(m, aD)
	a = m.M
	b = m.StepsLeft
	ku = 1
	xe = m.G1
	if xe == ku {
		hF = hC
		hG = aD
		hH = dM
		hI = ku
		goto R
	}
	hD = xd
	goto hG
hH:
	hJ = hD
	goto Q
hJ:
	m.StepsLeft = b - 1
	Fn515(m, hE, dK)
	a = m.M
	b = m.StepsLeft
	xh = m.G1
	if xh == 1 {
		hF = hE
		hG = aD
		hH = dM
		hI = 2
		goto R
	}
	goto hK
hL:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	kv = base.B2i32(dO <= 0)
	if dO <= 0 {
		aE = V
		bp = kv
		bq = dI
		goto d
	}
	kw = kv
	goto cA
cB:
	xL = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(V))) = xL
	V = aL
	kh = aL
	ki = dP
	kj = dQ
	goto cp
cC:
	if uint32(w) <= uint32(c) {
		aE = w
		bp = bn
		bq = bo
		goto d
	}
	hK = w
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = hK - 8
	xM = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(hK))) = xM
	if uint32(c) < uint32(dS) {
		hK = dS
		goto hM
	}
	kx = dS
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aE))) = u
	hL = w + 8
	xx = base.B2i32(uint32(hL) < uint32(U))
	if uint32(hL) < uint32(U) {
		j1 = xx
		dl = w
		j2 = aE
		gY = hL
		ax = bp
		j3 = u
		j4 = az
		ay = bq
		goto ca
	}
	goto c
	goto c
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, fA, fB, fC, fD, fE, A, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var B, f, W, w, d, c9, da, db, t, fO, fP, fQ, fR, fS, fT, fU int32
	var h, fV, fW, dc, dd, fX, fY, de, df, dg, dh, fZ, di, f0, bV, f1 int32
	var aP, g, c, e, f2, f3, aQ, f4, aR, f5, f6, dj, f7, f8, dk, X int32
	var f9, dl, aS, aT, ga, dm, gb, gc, gd, ge, gf, aU, gg, gh, gi, gj int32
	var aq, aV, ar, as, gk, gl, gm, gn, gp, gq, gr, at, gs, dn, bW, gt int32
	var gu, K, gv, gw, do, gx, au, gy, dp, gz, av, aW, gA, dq, gB, gC int32
	var gD, C, gE, gF, gG, gH, gI, dr, aX, gJ, aY, aZ, a0, a1, a2, gK int32
	var gL, gM, gN, gO, gP, a3, gQ, gR, gS, ds, dt, gT, D, gU, a4, gV int32
	var du, gW, gX, dv, bX, dw, gY, Y, dx, gZ, bY, a5, Z, g0, dy, bZ int32
	var b0, g1, g2, g3, aa, g4, dz, dA, b1, a6, g5, dB, g6, g7, ab, g8 int32
	var dC, dD, aw, a7, ax, g9, dE, ha, hb, hc, hd, he, b2, hf, hg, hh int32
	var a8, b3, dF, hi, hj, hk, hl, hm, hn, ho, dG, hp, hq, b4, hr, dH int32
	var dI, hs, ht, dJ, hu, hv, hw, hx, hy, hz, hA, b5, hB, hC, hD, dK int32
	var hE, b6, hF, dL, b7, ac, hG, a9, hH, H, hI, dM, dN, dO, b8, ay int32
	var hJ, ba, hK, hL, hM, hN, hO, ad, hP, hQ, hR, hS, hT, hU, L, dP int32
	var dQ, dR, dS, bb, hV, hW, hX, hY, hZ, h0, h1, b9, h2, h3, h4, dT int32
	var dU, h5, dV, h6, dW, dX, dY, ca, az, ae, N, dZ, d0, cb, h7, d1 int32
	var h8, h9, bc, ia, cc, d2, ib, ic, cd, aA, id, d3, ce, ie, d4, ig int32
	var cf, cg, ch, ih, ii, d5, ij, ci, ik, d6, cj, il, d7, d8, d9, ea int32
	var eb, im, in, io, ip, iq, ir, af, is, it, iu, ec, iv, bd, iw, ed int32
	var O, ag, ix, ck, iy, iz, iA, iB, iC, ee, iD, iE, be, ef, iF, iG int32
	var iH, iI, iJ, iK, iL, eg, iM, iN, cl, iO, eh, cm, iP, iQ, ei, iR int32
	var iS, iT, iU, iV, iW, iX, ej, iY, iZ, i0, ek, i1, cn, i2, el, co int32
	var ah, i3, bf, i4, cp, i5, i6, i7, i8, i9, cq, ja, jb, jc, bg, em int32
	var en, jd, je, jf, jg, jh, ji, jj, eo, jk, ep, bh, P, jl, eq, cr int32
	var cs, ct, jm, er, jn, jo, bi, jp, jq, es, et, eu, jr, ev, js, ew int32
	var jt, ju, jv, jw, jx, jy, cu, jz, jA, jB, ex, jC, ai, jD, jE, bj int32
	var jF, ey, cv, cw, jG, jH, jI, aj, jJ, ez, eA, bk, aB, jK, eB, jL int32
	var jM, ak, eC, jN, aC, jO, jP, jQ, jR, eD, bl, jS, bm, jT, bn, jU int32
	var jV, jW, jX, jY, aD, jZ, j0, j1, j2, j3, cx, bo, eE, cy, eF, j4 int32
	var j5, j6, j7, j8, j9, ka, cz, kb, eG, cA, cB, cC, kc, eH, kd, ke int32
	var al, kf, eI, kg, kh, eJ, cD, ki, eK, kj, kk, eL, eM, eN, kl, km int32
	var kn, ko, kp, kq, aE, kr, ks, kt, eO, ku, eP, cE, v, cF, cG, kv int32
	var eQ, cH, aF, E, I, kw, kx, ky, kz, kA, kB, kC, Q, kD, cI, cJ int32
	var bp, kE, kF, bq, u, x, br, y, kG, eR, am, bs, kH, eS, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, bt, kQ, kR, kS, kT, kU, kV, kW, kX, eT int32
	var kY, kZ, eU, k0, k1, k2, k3, k4, k5, eV, k6, k7, k8, k9, la, eW int32
	var lb, bu, lc, bv, ld, le, lf, lg, lh, bw, li, lj, lk, ll, z, eX int32
	var eY, R, lm, ln, lo, lp, lq, lr, ls, aG, lt, lu, cK, F, an, lv int32
	var eZ, e0, e1, bx, by, lw, e2, lx, ly, ao, lz, lA, aH, aI, lB, lC int32
	var e3, lD, bz, lE, lF, lG, ap, aJ, aK, lH, lI, lJ, cL, cM, cN, lK int32
	var lL, lM, cO, lN, lO, lP, bA, bB, bC, bD, lQ, lR, lS, lT, lU, lV int32
	var bE, lW, lX, lY, e4, lZ, e5, e6, S, l5, l6, T, l7, e7, l8, cP int32
	var l9, ma, mb, mc, md, cQ, me, mf, mg, bF, e8, cR, mh, mi, mj, mk int32
	var ml, mm, mn, bG, mo, mp, e9, aL, mq, fa, mr, ms, aM, mt, bH, mu int32
	var bI, mv, mw, mx, bJ, my, fb, mz, mA, bK, mB, mC, mD, cS, mE, mF int32
	var mG, cT, cU, cV, mH, mI, mJ, mK, mL, mM, cW, mN, mO, mP, mQ, mR int32
	var aN, mS, mT, mU, mV, mW, bL, mX, mY, mZ, m0, U, fc, fd, fe, m1 int32
	var m2, m3, m4, m5, m6, m7, cX, m8, m9, cY, ff, fg, cZ, fh, V, c0 int32
	var na, fi, nb, fj, nc, fk, nd, ne, nf, fl, ng, bM, aO, bN, nh, fm int32
	var fn, ni, nj, c1, nk, c2, fo, c3, nl, nm, c4, c5, nn, c6, no, np int32
	var nq, fp, fq, fr, fs, nr, ns, nt, nu, nv, nw, bO, nx, ny, nz, nA int32
	var nB, nC, nD, bP, bQ, bR, bS, bT, nE, ft, fu, c7, fv, fw, fx, bU int32
	var fy, fz, nF, nG, c8, nH, nI, nJ, i, j, k, l, n, o, p, q int32
	var r, s, nK, nL, nM, nN, nO, nP, G, nQ, nR, nS int32
	_, _ = kA, no
	J = 0
	fA = m.G1
	if fA == 2 {
		goto H
	}
	B = l0
	f = l1
	W = l2
	w = l3
	d = l4
	c9 = J
	da = J
	db = J
	t = J
I:
	fO = m.G1
	if fO == 2 {
		goto J
	}
	h = J
K:
	fV = m.G1
	if fV == 0 {
		goto L
	}
	aP = W
	g = c9
	c = da
	e = db
M:
	f2 = m.G1
	if f2 == 0 {
		goto N
	}
	aQ = aP
O:
	f4 = m.G1
	if f4 == 0 {
		goto P
	}
	aR = aQ
Q:
	f5 = m.G1
	if f5|aR != 0 {
		goto R
	}
	X = w >> 1
S:
	f9 = m.G1
	if f9 == 0 {
		goto T
	}
	aS = X
	aT = w
U:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(h == 1) != 0 {
		goto V
	}
	D = aS
W:
	gU = m.G1
	if gU != 0 {
		goto X
	}
	a4 = base.B2i32(D == 2)
Y:
	gV = m.G1
	if gV == 0 {
		goto Z
	}
	bY = a4
	a5 = D
	Z = aT
aa:
	g0 = m.G1
	if a5 != 0 {
		goto ab
	}
	dy = 1
ac:
	if dy != 0 {
		goto ad
	}
	b1 = bY
	a6 = a5
ae:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(h == 3) != 0 {
		goto af
	}
	ab = a6
ag:
	g8 = m.G1
	if g8 == 0 {
		goto ah
	}
	dD = b1
ai:
	aw = dD
	a7 = ab
	ax = Z
l:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	b6 = a7
ak:
	hF = m.G1
	if hF == 0 {
		cE = aw
		v = b6
		cF = ax
		cG = t
		goto m
	}
	dL = aw
	b7 = b6
	ac = ax
al:
	hG = m.G1
	if hG != 0 {
		goto am
	}
	a9 = base.B2i32(1 < uint32(g))
an:
	hH = m.G1
	if hH == 0 {
		goto ao
	}
	b8 = a9
	ay = b7
ap:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(h == 5) != 0 {
		goto aq
	}
	bd = b8
ar:
	iw = m.G1
	if bd != 0 {
		goto as
	}
	ed = 1
at:
	if ed == 0 {
		bq = bd
		u = ay
		x = ac
		br = g
		y = t
		goto e
	}
	O = bd
	ag = ay
b:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(h == 6) != 0 {
		goto au
	}
	cn = ag
av:
	i2 = m.G1
	if i2 == 0 {
		cE = O
		v = cn
		cF = ac
		cG = t
		goto m
	}
	el = O
	co = cn
	ah = ac
aw:
	i3 = m.G1
	if i3 != 0 {
		goto ax
	}
	bf = c + 28
ay:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(h == 7) != 0 {
		goto az
	}
	ai = bf
aA:
	jD = m.G1
	if jD == 0 {
		goto aB
	}
	bj = co
aC:
	jF = m.G1
	if bj != 0 {
		goto aD
	}
	ey = 1
aE:
	if ey != 0 {
		goto aF
	}
	bk = bj
	aB = t
aG:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(h == 9) != 0 {
		goto aH
	}
	ak = bk
aI:
	eC = 1
	jN = m.G1
	if jN != 0 {
		goto aJ
	}
	aC = base.B2i32(ak&eC == 0)
aK:
	jO = m.G1
	if aC|jO == 0 {
		bl = ak >> (uint(eC) % 32)
		goto aL
	}
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(h == 10) != 0 {
		goto aM
	}
	eD = ak
aN:
	bl = eD
aL:
	jS = m.G1
	if jS == 0 {
		goto aO
	}
	bm = ai
aP:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 11) != 0 {
		goto aQ
	}
	eP = bl
aR:
	cE = bm
	v = eP
	cF = aC
	cG = aB
m:
	kv = m.G1
	if kv == 0 {
		goto aS
	}
	aF = cE
	E = cF
	I = cG
aT:
	kw = m.G1
	if kw == 0 {
		goto aU
	}
aV:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(h == 12) != 0 {
		goto aW
	}
f:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(h == 13) != 0 {
		goto aX
	}
aY:
	kC = m.G1
	if kC == 0 {
		goto aZ
	}
	cJ = aF
	bp = g
a0:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(h == 14) != 0 {
		goto a1
	}
a2:
	bq = cJ
	u = v
	x = E
	br = bp
	y = I
e:
	kG = m.G1
	if kG == 0 {
		goto a3
	}
	am = bq
	bs = br
a4:
	kH = m.G1
	if am != 0 {
		goto a5
	}
	eS = 1
a6:
	if eS != 0 {
		goto a7
	}
	e6 = am
	S = bs
a8:
	l5 = m.G1
	if l5 == 0 {
		goto a9
	}
	T = e6
ba:
	l7 = m.G1
	if T != 0 {
		goto bb
	}
	e7 = 1
bc:
	if e7 != 0 {
		goto bd
	}
be:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(h == 19) != 0 {
		goto bf
	}
bg:
	bP = T
	bQ = u
	bR = x
	bS = S
	bT = y
g:
	nE = m.G1
	if nE == 0 {
		goto bh
	}
	ft = bP
	fu = f
	c7 = bQ
	fv = bR
	fw = d
	fx = bS
	bU = c
	fy = e
	fz = bT
bi:
	nF = m.G1
	if nF == 0 {
		goto bj
	}
	c8 = ft
bk:
	nH = m.G1
	if base.B2i32(nH == 0)|base.B2i32(h == 20) != 0 {
		goto bl
	}
bm:
	nJ = m.G1
	if nJ == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 36
	fE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	fG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	fL = *(*int32)(unsafe.Add(a, uint32(A)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(A)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = fF
	f = fN
	W = fG
	w = fH
	d = fI
	c9 = fJ
	da = fK
	db = fL
	t = fM
	goto I
a:
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = s
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO + 4
	nP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = r
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 36
	m.StepsLeft = b
	return 0
J:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	h = fU
	goto K
L:
	fW = m.G0
	dc = fW - 32
	m.G0 = dc
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if dd&8192 != 0 {
		goto bo
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W+16)))
	fY = *(*int32)(unsafe.Add(a, uint32(W+8)))
	de = fX
	df = fY
bp:
	dg = *(*int32)(unsafe.Add(a, _consts[20]))
	if dg != 0 {
		bV = dg
		goto n
	}
	dh = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[13]))
	di = *(*int32)(unsafe.Add(a, uint32(fZ+28)))
	if di == dh {
		bV = dh
		goto n
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(di+12)))
	bV = f0
n:
	f1 = *(*int32)(unsafe.Add(a, uint32(bV+196)))
	aP = base.B2i32(f1 == 2)
	g = df
	c = dc
	e = de
	goto M
bo:
	de = W + 8
	df = int32(uint32(dd)>>15) & 127
	goto bp
N:
	if aP != 0 {
		bP = B
		bQ = aP
		bR = w
		bS = g
		bT = t
		goto g
	}
	f3 = base.B2i32(g <= 0)
	if g <= 0 {
		bP = B
		bQ = f3
		bR = w
		bS = g
		bT = t
		goto g
	}
	aQ = base.B2i32(w == 2)
	goto O
P:
	if aQ != 0 {
		dL = B
		b7 = aQ
		ac = w
		goto al
	}
	aR = base.B2i32(w&1 == 0)
	goto Q
R:
	f6 = m.G1
	dj = 0
	if base.B2i32(f6 == dj)|base.B2i32(h == dj) != 0 {
		goto bq
	}
	dk = aR
br:
	X = dk
	goto S
bq:
	m.StepsLeft = b - 1
	f7 = Fn2657(m, w)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = B
		j = f
		k = aR
		l = w
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 0
		goto a
	}
	dk = f7
	goto br
T:
	dl = base.B2i32(X < 0)
	if X < 0 {
		ft = B
		fu = f
		c7 = X
		fv = dl
		fw = d
		fx = g
		bU = c
		fy = e
		fz = t
		goto bi
	}
	aS = X + 1
	aT = dl
	goto U
V:
	dm = 1
	gb = m.G1
	if gb == 2 {
		goto bs
	}
	aq = dm
	aV = dm
	ar = B
	as = aS
bt:
	gk = m.G1
	if gk == 2 {
		goto bu
	}
	at = J
bv:
	gs = m.G1
	dn = 0
	if base.B2i32(gs == dn)|base.B2i32(at == dn) != 0 {
		goto bw
	}
	K = aV
bx:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(at == 1) != 0 {
		goto by
	}
	au = ar
bz:
	gy = m.G1
	if gy == 0 {
		goto bA
	}
	av = aq
	aW = as
bB:
	gA = m.G1
	if av != 0 {
		goto bC
	}
	dq = 1
bD:
	if dq == 0 {
		aX = av
		goto h
	}
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(at == 2) != 0 {
		goto bE
	}
	C = av
bF:
	gE = m.G1
	if gE == 0 {
		goto bG
	}
bH:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(at == 3) != 0 {
		goto bI
	}
bJ:
	gH = m.G1
	if gH == 0 {
		goto bK
	}
	dr = C
bL:
	aX = dr
h:
	gJ = m.G1
	if gJ == 0 {
		ds = aX
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dt = 1
	gT = m.G1
	if gT == dt {
		i = B
		j = f
		k = aS
		l = aT
		n = d
		o = g
		p = c
		q = e
		r = t
		s = dt
		goto a
	}
	D = ds
	goto W
bs:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	gh = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aq = gj
	aV = gi
	ar = gg
	as = gh
	goto bt
c:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a2
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = aY
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 16
	ds = 0
	goto o
bu:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	at = gr
	goto bv
bw:
	bW = 0
	m.StepsLeft = b - 1
	gt = Fn5313(m, ar, as, aV, bW, aq, bW)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		aY = aq
		aZ = aV
		a0 = ar
		a1 = as
		a2 = bW
		goto c
	}
	K = gt
	goto bx
by:
	m.StepsLeft = b - 1
	gw = Fn1043(m, K, 17213976)
	a = m.M
	b = m.StepsLeft
	do = 1
	gx = m.G1
	if gx == do {
		aY = aq
		aZ = K
		a0 = ar
		a1 = as
		a2 = do
		goto c
	}
	au = gw
	goto bz
bA:
	dp = au + 8
	gz = *(*int32)(unsafe.Add(a, uint32(dp)))
	av = gz
	aW = dp
	goto bB
bC:
	dq = gA
	goto bD
bE:
	m.StepsLeft = b - 1
	gC = Fn5316(m, K)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		aY = av
		aZ = K
		a0 = au
		a1 = aW
		a2 = 2
		goto c
	}
	C = gC
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(aW))) = C
	if C == 0 {
		aX = C
		goto h
	}
	if C&3 != 0 {
		aX = C
		goto h
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1499(m, K, C)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		aY = C
		aZ = K
		a0 = au
		a1 = aW
		a2 = 3
		goto c
	}
	goto bJ
bK:
	gI = *(*int32)(unsafe.Add(a, uint32(au+8)))
	dr = gI
	goto bL
X:
	a4 = B
	goto Y
Z:
	if a4 != 0 {
		aw = a4
		a7 = D
		ax = aT
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if du&8192 != 0 {
		goto bM
	}
	gW = *(*int32)(unsafe.Add(a, uint32(D+16)))
	gX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	dv = gW
	bX = gX
bN:
	dw = 2
	if bX == 0 {
		Y = dw
		goto p
	}
	if bX <= 0 {
		Y = dw
		goto p
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dv+0)))
	Y = gY
p:
	dx = base.B2i32(Y == 2)
	if Y == 2 {
		aw = dx
		a7 = D
		ax = Y
		goto l
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[21]))
	bY = dx
	a5 = gZ
	Z = Y
	goto aa
bM:
	dv = D + 8
	bX = int32(uint32(du)>>15) & 127
	goto bN
ab:
	dy = g0
	goto ac
ad:
	bZ = bY
	b0 = a5
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(h == 2) != 0 {
		goto bP
	}
	aa = b0
bQ:
	g4 = m.G1
	if g4 == 0 {
		goto bR
	}
	dA = bZ
bS:
	b1 = dA
	a6 = aa
	goto ae
bP:
	m.StepsLeft = b - 1
	g2 = Fn4342(m, 16828789, 4)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = bZ
		j = f
		k = b0
		l = Z
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 2
		goto a
	}
	aa = g2
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, _consts[21])) = aa
	dz = base.B2i32(aa == 0)
	if aa == 0 {
		bZ = dz
		b0 = aa
		goto bO
	}
	dA = dz
	goto bS
af:
	dB = 0
	m.StepsLeft = b - 1
	g6 = Fn5050(m, Z, a6, dB, dB)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		i = b1
		j = f
		k = a6
		l = Z
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 3
		goto a
	}
	ab = g6
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	dC = base.B2i32(ab != 2)
	if ab != 2 {
		el = dC
		co = ab
		ah = Z
		goto aw
	}
	dD = dC
	goto ai
aj:
	dE = 0
	ha = m.G1
	if ha == 2 {
		goto bT
	}
	a8 = 16920720
	b3 = 9
	dF = dE
bU:
	hi = m.G1
	if hi == 2 {
		goto bV
	}
	dG = dE
bW:
	hp = m.G1
	if hp == 0 {
		goto bX
	}
	b4 = dF
bY:
	hr = m.G1
	dH = 0
	if base.B2i32(hr == dH)|base.B2i32(dG == dH) != 0 {
		goto bZ
	}
	dJ = a8
b0:
	hu = m.G1
	if hu == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		i = aw
		j = f
		k = a7
		l = ax
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 4
		goto a
	}
	b6 = dK
	goto ak
bT:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 12
	he = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(b2)))
	hg = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	a8 = hf
	b3 = hg
	dF = hh
	goto bU
b2:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dI
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a8
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b4
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	dK = 0
	goto q
bV:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	dG = ho
	goto bW
bX:
	hq = *(*int32)(unsafe.Add(a, _consts[22]))
	b4 = hq
	goto bY
bZ:
	dI = 0
	m.StepsLeft = b - 1
	hs = Fn4007(m, b4, a8, b3, dI)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto b2
	}
	dJ = hs
	goto b0
b1:
	dK = dJ
	goto q
am:
	a9 = dL
	goto an
ao:
	if a9 != 0 {
		O = a9
		ag = b7
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	hI = base.B2i32(H == 0)
	if H == 0 {
		O = hI
		ag = H
		goto b
	}
	dM = H & 3
	if dM != 0 {
		O = dM
		ag = H
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	dO = base.B2i32(dN&31 != 5)
	if dN&31 != 5 {
		O = dO
		ag = H
		goto b
	}
	b8 = dO
	ay = H
	goto ap
aq:
	ba = 0
	hK = m.G1
	if hK == 2 {
		goto b3
	}
	L = ay
	dP = ba
	dQ = ba
	dR = ba
	dS = ba
	bb = 10
b4:
	hV = m.G1
	if hV == 2 {
		goto b5
	}
	b9 = J
b6:
	h2 = m.G1
	h3 = m.G1
	if h3 != 0 {
		goto b7
	}
	h4 = m.G0
	dT = h4 - 16
	m.G0 = dT
	dU = L + 12
	h5 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	dV = *(*int32)(unsafe.Add(a, uint32(L)))
	if dV&8192 != 0 {
		goto b8
	}
	dW = dU
b9:
	dX = 127
	dY = int32(uint32(dV)>>22) & dX
	ca = dY
	az = dT
	ae = dW
	N = h5
	dZ = base.B2i32(dY != dX)
ca:
	if dZ != 0 {
		goto cb
	}
	d0 = 1
cc:
	cb = 0
	h7 = m.G1
	if base.B2i32(h7 == cb)|base.B2i32(b9 == cb) != 0 {
		goto cd
	}
	d1 = cb
ce:
	if d1 != 0 {
		goto cf
	}
	bc = ca
cg:
	ia = m.G1
	if ia == 0 {
		goto ch
	}
	aA = L
ci:
	id = m.G1
	if id == 0 {
		goto cj
	}
	cf = bc
	cg = ae
	ch = N
ck:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(b9 == 1) != 0 {
		goto cl
	}
	ci = aA
cm:
	ik = m.G1
	if ik != 0 {
		goto cn
	}
	d6 = base.B2i32(ci == bb)
co:
	cj = d6
r:
	il = m.G1
	if il == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iv = m.G1
	if iv == 1 {
		i = b8
		j = f
		k = ay
		l = ac
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 5
		goto a
	}
	bd = ec
	goto ar
b3:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 24
	hO = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	hQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	L = hP
	dP = hR
	dQ = hU
	dR = hS
	dS = hT
	bb = hQ
	goto b4
t:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = eb
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(af))) = d7
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = d9
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ea
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = az
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 24
	ec = 0
	goto s
b5:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 4
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	b9 = h1
	goto b6
b7:
	ca = dP
	az = dQ
	ae = dR
	N = dS
	dZ = 0
	goto ca
b8:
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = h6
	goto b9
cb:
	d0 = h2
	goto cc
cd:
	d1 = d0
	goto ce
cf:
	m.StepsLeft = b - 1
	h8 = Fn604(m, L)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		d7 = L
		d8 = ca
		d9 = ae
		ea = N
		eb = 0
		goto t
	}
	bc = h8
	goto cg
ch:
	cc = 0
	if bc < cc {
		cd = cc
		goto u
	}
	d2 = bc & 16777215
	ib = *(*int32)(unsafe.Add(a, _consts[23]))
	if ib <= d2 {
		cd = cc
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d2*12)+uint32(_consts[24])))
	cd = ic
u:
	aA = cd
	goto ci
cj:
	d3 = 0
	if N == d3 {
		cj = d3
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ce
	if ce != 1 {
		d4 = N - 1
		ig = base.I32_rem_s(d4, ce)
		cf = ae + (d4 - ig)
		cg = ae + N
		ch = az + 12
		goto ck
	}
	ie = int32(*(*int8)(unsafe.Add(a, uint32(ae+N-1))))
	cj = base.B2i32(bb == ie)
	goto r
cl:
	m.StepsLeft = b - 1
	ii = Fn638(m, cf, cg, ch, aA)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	ij = m.G1
	if ij == d5 {
		d7 = aA
		d8 = cf
		d9 = cg
		ea = ch
		eb = d5
		goto t
	}
	ci = ii
	goto cm
cn:
	d6 = ci
	goto co
cp:
	m.G0 = az + 16
	ec = cj
	goto s
as:
	ed = iw
	goto at
au:
	ck = 0
	iy = m.G1
	if iy == 2 {
		goto cq
	}
	be = ck
	ef = ck
cr:
	iF = m.G1
	if iF == 2 {
		goto cs
	}
	eg = ck
ct:
	iM = m.G1
	if iM == 0 {
		goto cu
	}
	cl = ef
cv:
	iO = m.G1
	eh = 0
	if base.B2i32(iO == eh)|base.B2i32(eg == eh) != 0 {
		goto cw
	}
	ei = be
cx:
	iR = m.G1
	if iR == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i1 = m.G1
	if i1 == 1 {
		i = O
		j = f
		k = ag
		l = ac
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 6
		goto a
	}
	cn = ek
	goto av
cq:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 8
	iC = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = *(*int32)(unsafe.Add(a, uint32(ee)))
	iE = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	be = iD
	ef = iE
	goto cr
cz:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = cm
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = be
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = cl
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 8
	ek = 0
	goto v
cs:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	eg = iL
	goto ct
cu:
	iN = *(*int32)(unsafe.Add(a, _consts[25]))
	cl = iN
	goto cv
cw:
	cm = 0
	m.StepsLeft = b - 1
	iP = Fn3998(m, cm, cm, be, cl)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto cz
	}
	ei = iP
	goto cx
cy:
	ek = ei
	goto v
ax:
	bf = el
	goto ay
az:
	cp = 0
	i5 = m.G1
	if i5 == 2 {
		goto cA
	}
	bg = bf
	em = cp
	en = cp
cB:
	jd = m.G1
	if jd == 2 {
		goto cC
	}
	eo = cp
cD:
	jk = m.G1
	if jk == 0 {
		goto cE
	}
	bh = em
	P = en
cF:
	jl = m.G1
	if jl == 0 {
		goto cG
	}
	ct = bh
cH:
	jm = m.G1
	er = 0
	if base.B2i32(jm == er)|base.B2i32(eo == er) != 0 {
		goto cI
	}
	bi = P
cJ:
	jp = m.G1
	if jp == 0 {
		goto cK
	}
	es = ct
cL:
	et = es
	eu = bi
cM:
	jr = m.G1
	if jr == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jC = m.G1
	if jC == 1 {
		i = bf
		j = f
		k = co
		l = ah
		n = d
		o = g
		p = c
		q = e
		r = t
		s = 7
		goto a
	}
	ai = ex
	goto aA
cA:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 12
	i9 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(cq)))
	jb = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	bg = ja
	em = jc
	en = jb
	goto cB
cO:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = 0
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bg
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = ct
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 12
	ex = 0
	goto w
cC:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	eo = jj
	goto cD
cE:
	ep = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = base.B2i32(ep == 0)
	P = ep
	goto cF
cG:
	if bh != 0 {
		cs = bh
		goto x
	}
	eq = P & 3
	if eq != 0 {
		cs = eq
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	if cr&31 == 5 {
		et = cr
		eu = P
		goto cM
	}
	cs = cr
x:
	ct = cs
	goto cH
cI:
	m.StepsLeft = b - 1
	jn = Fn2845(m, P, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		goto cO
	}
	bi = jn
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	jq = *(*int32)(unsafe.Add(a, uint32(bi)))
	es = jq
	goto cL
cN:
	ev = eu + 12
	if et&8192 != 0 {
		goto cP
	}
	ew = ev
cQ:
	ex = ew
	goto w
cP:
	js = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = js
	goto cQ
aB:
	jE = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = jE
	goto aC
aD:
	ey = jF
	goto aE
aF:
	cv = bj
	cw = t
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(h == 8) != 0 {
		goto cS
	}
	aj = cv
cT:
	jJ = m.G1
	if jJ == 0 {
		goto cU
	}
	eA = cw
cV:
	bk = aj
	aB = eA
	goto aG
cS:
	m.StepsLeft = b - 1
	jH = Fn4342(m, 16815381, 6)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		i = ai
		j = f
		k = cv
		l = ah
		n = d
		o = g
		p = c
		q = e
		r = cw
		s = 8
		goto a
	}
	aj = jH
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[26])) = aj
	ez = base.B2i32(aj == 0)
	if aj == 0 {
		cv = aj
		cw = ez
		goto cR
	}
	eA = ez
	goto cV
aH:
	eB = 0
	m.StepsLeft = b - 1
	jL = Fn5050(m, ah, bk, eB, eB)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		i = ai
		j = f
		k = bk
		l = ah
		n = d
		o = g
		p = c
		q = e
		r = aB
		s = 9
		goto a
	}
	ak = jL
	goto aI
aJ:
	aC = ah
	goto aK
aM:
	m.StepsLeft = b - 1
	jQ = Fn2657(m, ak)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		i = ai
		j = f
		k = ak
		l = aC
		n = d
		o = g
		p = c
		q = e
		r = aB
		s = 10
		goto a
	}
	eD = jQ
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	bm = c + 16
	goto aP
aQ:
	bn = 0
	jU = m.G1
	if jU == 2 {
		goto cW
	}
	cx = 16920712
	bo = bm
	eE = bn
	cy = bn
	eF = bn
cX:
	j4 = m.G1
	if j4 == 2 {
		goto cY
	}
	cz = bn
cZ:
	kb = m.G1
	if kb == 0 {
		goto c0
	}
	cB = eE
	cC = eF
c1:
	kc = m.G1
	eH = 0
	if base.B2i32(kc == eH)|base.B2i32(cz == eH) != 0 {
		goto c2
	}
	al = cB
c3:
	kf = m.G1
	if kf == 0 {
		goto c4
	}
	cD = cy
c5:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(cz == 1) != 0 {
		goto c6
	}
c7:
	kk = m.G1
	if kk == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ku = m.G1
	if ku == 1 {
		i = bm
		j = f
		k = bl
		l = aC
		n = d
		o = g
		p = c
		q = e
		r = aB
		s = 11
		goto a
	}
	eP = eO
	goto aR
cW:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 20
	jY = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	j3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cx = jZ
	bo = j3
	eE = j0
	cy = j1
	eF = j2
	goto cX
z:
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(km))) = eN
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp + 4
	kq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cx
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = cC
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 20
	eO = 0
	goto y
cY:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 4
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	cz = ka
	goto cZ
c0:
	eG = m.G0
	cA = eG - 16
	m.G0 = cA
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = bo
	cB = eG
	cC = cA
	goto c1
c2:
	m.StepsLeft = b - 1
	kd = Fn4016(m, 120)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		eL = cB
		eM = cy
		eN = 0
		goto z
	}
	al = kd
	goto c3
c4:
	eI = al + 12
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if kg&32 != 0 {
		goto c9
	}
	eJ = eI
da:
	cD = eJ
	goto c5
c9:
	kh = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = kh
	goto da
c6:
	m.StepsLeft = b - 1
	Fn3923(m, al, cD, cx, bo)
	a = m.M
	b = m.StepsLeft
	eK = 1
	kj = m.G1
	if kj == eK {
		eL = al
		eM = cD
		eN = eK
		goto z
	}
	goto c7
c8:
	m.G0 = cC + 16
	eO = al
	goto y
aS:
	eQ = v + 4
	cH = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cH
	aF = eQ
	E = cH
	I = base.B2i32(cH == 0)
	goto aT
aU:
	if I != 0 {
		goto f
	}
	if E&3 != 0 {
		goto f
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1499(m, v, E)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		i = aF
		j = f
		k = v
		l = E
		n = d
		o = g
		p = c
		q = e
		r = I
		s = 12
		goto a
	}
	goto f
aX:
	m.StepsLeft = b - 1
	kA = Fn1945(m, g, e, v)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		i = aF
		j = f
		k = v
		l = E
		n = d
		o = g
		p = c
		q = e
		r = I
		s = 13
		goto a
	}
	goto aY
aZ:
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	kD = base.B2i32(Q == 0)
	if Q == 0 {
		bq = kD
		u = v
		x = E
		br = Q
		y = I
		goto e
	}
	cI = Q & 3
	if cI != 0 {
		bq = cI
		u = v
		x = E
		br = Q
		y = I
		goto e
	}
	cJ = cI
	bp = Q
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1499(m, v, bp)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		i = cJ
		j = f
		k = v
		l = E
		n = d
		o = bp
		p = c
		q = e
		r = I
		s = 14
		goto a
	}
	goto a2
a3:
	eR = 2
	am = base.B2i32(d == eR)
	bs = eR
	goto a4
a5:
	eS = kH
	goto a6
a7:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(h == 15) != 0 {
		goto db
	}
	bu = bs
dc:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(h == 16) != 0 {
		goto dd
	}
	e5 = am
de:
	e6 = e5
	S = bu
	goto a8
db:
	kJ = m.G1
	if kJ == 2 {
		goto df
	}
	bt = d
dg:
	kQ = m.G1
	kR = m.G1
	if kR == 2 {
		goto dh
	}
	eT = 0
di:
	if base.B2i32(kQ == 0)|base.B2i32(eT == 0) != 0 {
		goto dj
	}
	eU = bt
dk:
	k0 = m.G1
	if k0 == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lb = m.G1
	if lb == 1 {
		i = am
		j = f
		k = u
		l = x
		n = d
		o = bs
		p = c
		q = e
		r = y
		s = 15
		goto a
	}
	bu = eW
	goto dc
df:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 4
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bt = kP
	goto dg
dm:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + eV
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = bt
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + eV
	eW = 0
	goto A
dh:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	eT = kX
	goto di
dj:
	m.StepsLeft = b - 1
	kY = Fn2845(m, bt, 20, 16823582, 3281)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dm
	}
	eU = kY
	goto dk
dl:
	eW = eU
	goto A
dd:
	bv = 0
	ld = m.G1
	if ld == 2 {
		goto dn
	}
	z = bu
	eX = bv
	eY = bv
	R = bv
do:
	lm = m.G1
	if lm == 2 {
		goto dp
	}
	aG = bv
dq:
	lt = m.G1
	if lt == 0 {
		goto dr
	}
	F = eX
	an = eY
ds:
	lv = m.G1
	if lv == 0 {
		goto dt
	}
	bx = z
	by = an
du:
	lw = m.G1
	e2 = 0
	if base.B2i32(lw == e2)|base.B2i32(aG == e2) != 0 {
		goto dv
	}
	ao = bx
dw:
	lz = m.G1
	if lz == 0 {
		goto dx
	}
	aH = by
	aI = R
dy:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(aG == 1) != 0 {
		goto dz
	}
	bz = ao
dA:
	lE = m.G1
	if lE == 0 {
		goto dB
	}
	ap = bz
	aJ = aH
	aK = aI
i:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(aG == 2) != 0 {
		goto dC
	}
dD:
	lJ = m.G1
	if lJ == 0 {
		goto dE
	}
	cL = ap
	cM = aJ
	cN = aK
B:
	lK = m.G1
	if lK == 0 {
		goto dF
	}
	cO = cL
dG:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(aG == 3) != 0 {
		goto dH
	}
dI:
	lP = m.G1
	if lP == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	lZ = m.G1
	if lZ == 1 {
		i = am
		j = f
		k = u
		l = x
		n = d
		o = bu
		p = c
		q = e
		r = y
		s = 16
		goto a
	}
	e5 = e4
	goto de
dn:
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg - 16
	lh = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(bw)))
	lj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	z = li
	eX = ll
	eY = lj
	R = lk
	goto do
d:
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = bD
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 4
	lV = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 16
	e4 = 0
	goto C
dp:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	aG = ls
	goto dq
dr:
	lu = m.G0
	cK = lu - 16
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = z
	F = cK
	an = base.B2i32(z&255 == 14)
	goto ds
dt:
	if an == 0 {
		goto dK
	}
	e1 = an
dL:
	bx = F + 12
	by = e1
	goto du
dK:
	if z == 0 {
		ap = z
		aJ = an
		aK = R
		goto i
	}
	if z&3 != 0 {
		ap = z
		aJ = an
		aK = R
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(z)))
	e0 = base.B2i32(eZ&31 != 20)
	if eZ&31 != 20 {
		ap = z
		aJ = e0
		aK = R
		goto i
	}
	e1 = e0
	goto dL
dv:
	m.StepsLeft = b - 1
	lx = Fn4359(m, bx)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		bA = bx
		bB = by
		bC = R
		bD = 0
		goto d
	}
	ao = lx
	goto dw
dx:
	if ao == 0 {
		cL = ao
		cM = by
		cN = R
		goto B
	}
	lA = *(*int32)(unsafe.Add(a, _consts[28]))
	aH = lA
	aI = F + 8
	goto dy
dz:
	m.StepsLeft = b - 1
	lC = Fn3944(m, aH, ao, aI)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	lD = m.G1
	if lD == e3 {
		bA = ao
		bB = aH
		bC = aI
		bD = e3
		goto d
	}
	bz = lC
	goto dA
dB:
	lF = base.B2i32(bz == 0)
	if bz == 0 {
		cL = lF
		cM = aH
		cN = aI
		goto B
	}
	lG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.G0 = F + 16
	e4 = lG
	goto C
dC:
	m.StepsLeft = b - 1
	Fn1019(m, ap, 20)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		bA = ap
		bB = aJ
		bC = aK
		bD = 2
		goto d
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	lL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = lL
	lM = *(*int32)(unsafe.Add(a, _consts[14]))
	cO = lM
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn1016(m, cO, 16922514, F)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		bA = cO
		bB = cM
		bC = cN
		bD = 3
		goto d
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	l6 = *(*int32)(unsafe.Add(a, _consts[29]))
	T = base.B2i32(f != l6)
	goto ba
bb:
	e7 = l7
	goto bc
bd:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(h == 17) != 0 {
		goto dM
	}
dN:
	mR = m.G1
	if base.B2i32(mR == 0)|base.B2i32(h == 18) != 0 {
		goto dO
	}
dP:
	nB = m.G1
	if nB == 0 {
		bP = T
		bQ = u
		bR = x
		bS = S
		bT = y
		goto g
	}
	goto be
dM:
	cP = 0
	l9 = m.G1
	if l9 == 2 {
		goto dQ
	}
	bF = u
	e8 = cP
	cR = cP
dR:
	mh = m.G1
	if mh == 2 {
		goto dS
	}
	bG = cP
dT:
	mo = m.G1
	if mo == 0 {
		goto dU
	}
	aL = e8
dV:
	mq = m.G1
	fa = 0
	if base.B2i32(mq == fa)|base.B2i32(bG == fa) != 0 {
		goto dW
	}
	aM = bF
dX:
	mt = m.G1
	if mt != 0 {
		goto dY
	}
	bH = base.B2i32(aM == -1)
dZ:
	mu = m.G1
	if mu == 0 {
		goto d0
	}
	bJ = aM
d1:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(bG == 1) != 0 {
		goto d2
	}
d3:
	mA = m.G1
	if mA == 0 {
		goto d4
	}
	bK = bJ
D:
	mB = m.G1
	if mB == 0 {
		goto d5
	}
	cS = bK
d6:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(bG == 2) != 0 {
		goto d7
	}
d8:
	mG = m.G1
	if mG == 0 {
		goto d9
	}
E:
	mQ = m.G1
	if mQ == 1 {
		i = T
		j = f
		k = u
		l = x
		n = d
		o = S
		p = c
		q = e
		r = y
		s = 17
		goto a
	}
	goto dN
dQ:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 12
	md = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(md)))
	me = *(*int32)(unsafe.Add(a, uint32(cQ)))
	mf = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	bF = me
	e8 = mg
	cR = mf
	goto dR
j:
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = cV
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL + 4
	mM = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cT
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = cU
	mN = m.G2
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mN))) = mP + 12
	goto E
dS:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 4
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	bG = mn
	goto dT
dU:
	mp = m.G0
	e9 = mp - 16
	m.G0 = e9
	aL = e9
	goto dV
dW:
	m.StepsLeft = b - 1
	mr = Fn604(m, bF)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		cT = bF
		cU = cR
		cV = 0
		goto j
	}
	aM = mr
	goto dX
dY:
	bH = cR
	goto dZ
d0:
	if bH != 0 {
		mx = *(*int32)(unsafe.Add(a, _consts[17]))
		bJ = mx
		goto d1
	}
	if 3 <= uint32(aM) {
		goto ea
	}
eb:
	m.G0 = aL + 16
	goto E
ea:
	m.StepsLeft = b - 1
	bI = Fn611(m, aM)
	a = m.M
	b = m.StepsLeft
	mv = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	if mv != 1 {
		bK = bI
		goto D
	}
	m.StepsLeft = b - 1
	mw = Fn601(m, bI)
	a = m.M
	b = m.StepsLeft
	if mw != 0 {
		bK = bI
		goto D
	}
	goto eb
d2:
	m.StepsLeft = b - 1
	Fn1016(m, bJ, 16790658, 0)
	a = m.M
	b = m.StepsLeft
	fb = 1
	mz = m.G1
	if mz == fb {
		cT = bJ
		cU = bH
		cV = fb
		goto j
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	mC = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = mC
	mD = *(*int32)(unsafe.Add(a, _consts[30]))
	cS = mD
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1016(m, cS, 16802747, aL)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		cT = cS
		cU = bH
		cV = 2
		goto j
	}
	goto d8
d9:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	aN = 0
	mS = m.G1
	if mS == 2 {
		goto ec
	}
	U = u
	fc = aN
	fd = aN
	fe = aN
ed:
	m1 = m.G1
	if m1 == 2 {
		goto ee
	}
	cX = aN
ef:
	m8 = m.G1
	if m8 == 0 {
		goto eg
	}
	cZ = fc
	fh = aN
	V = fd
	c0 = fe
eh:
	na = m.G1
	if na == 0 {
		goto ei
	}
	bM = U
	aO = cZ
	bN = c0
ej:
	nh = m.G1
	fm = 0
	if base.B2i32(nh == fm)|base.B2i32(cX == fm) != 0 {
		goto ek
	}
	c1 = bM
el:
	nk = m.G1
	if nk == 0 {
		goto em
	}
	c2 = c1
	fo = aO
	c3 = bN
en:
	nl = m.G1
	if nl == 0 {
		goto eo
	}
	c4 = c2
	c5 = fo
ep:
	nn = m.G1
	if base.B2i32(nn == 0)|base.B2i32(cX == 1) != 0 {
		goto eq
	}
k:
	nq = m.G1
	if nq == 0 {
		goto er
	}
F:
	nA = m.G1
	if nA == 1 {
		i = T
		j = f
		k = u
		l = x
		n = d
		o = S
		p = c
		q = e
		r = y
		s = 18
		goto a
	}
	goto dP
ec:
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV - 16
	mW = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(mW)))
	mX = *(*int32)(unsafe.Add(a, uint32(bL)))
	mY = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	U = mX
	fc = m0
	fd = mY
	fe = mZ
	goto ed
G:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = fs
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = fp
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = fq
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 16
	goto F
ee:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	cX = m7
	goto ef
eg:
	m9 = m.G0
	cY = m9 - 16
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = U
	m.StepsLeft = b - 1
	ff = Fn3145(m)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, _consts[31]))
	cZ = fg
	fh = base.B2i32(ff == fg)
	V = cY
	c0 = ff
	goto eh
ei:
	if fh == 0 {
		goto es
	}
et:
	fk = U + 12
	nd = *(*int32)(unsafe.Add(a, uint32(U+8)))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if ne&32 != 0 {
		goto eu
	}
	fl = fk
ev:
	ng = *(*int32)(unsafe.Add(a, _consts[10]))
	bM = ng
	aO = nd
	bN = fl
	goto ej
es:
	fi = 8
	nb = *(*int32)(unsafe.Add(a, uint32(cZ+fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(nb+fi)))
	nc = base.B2i32(0 <= fj)
	if 0 <= fj {
		c2 = U
		fo = nc
		c3 = c0
		goto en
	}
	goto et
eu:
	nf = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = nf
	goto ev
ek:
	fn = 1
	m.StepsLeft = b - 1
	ni = Fn6017(m, bN, fn, aO, bM)
	a = m.M
	b = m.StepsLeft
	nj = m.G1
	if nj == fn {
		fp = bM
		fq = aO
		fr = bN
		fs = 0
		goto G
	}
	c1 = ni
	goto el
em:
	if uint32(aO) <= uint32(c1) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = V + 8
	goto k
eo:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c2
	nm = *(*int32)(unsafe.Add(a, _consts[32]))
	c4 = nm
	c5 = V + 12
	goto ep
eq:
	c6 = 1
	m.StepsLeft = b - 1
	no = Fn5004(m, c3, c4, c6, c5)
	a = m.M
	b = m.StepsLeft
	np = m.G1
	if np == c6 {
		fp = c4
		fq = c5
		fr = c3
		fs = c6
		goto G
	}
	goto k
er:
	m.G0 = V + 16
	goto F
bf:
	m.StepsLeft = b - 1
	Fn1025(m, u, S)
	a = m.M
	b = m.StepsLeft
	nD = m.G1
	if nD == 1 {
		i = T
		j = f
		k = u
		l = x
		n = d
		o = S
		p = c
		q = e
		r = y
		s = 19
		goto a
	}
	goto bg
bh:
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
bj:
	*(*int32)(unsafe.Add(a, uint32(bU))) = c7
	nG = *(*int32)(unsafe.Add(a, _consts[14]))
	c8 = nG
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn1016(m, c8, 16905180, bU)
	a = m.M
	b = m.StepsLeft
	nI = m.G1
	if nI == 1 {
		i = c8
		j = fu
		k = c7
		l = fv
		n = fw
		o = fx
		p = bU
		q = fy
		r = fz
		s = 20
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, fw, fx, fy, fz, fA, e, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, cc, cd, aC, dw, dx int32
	var dy, bC, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, fV int32
	var fW, fX, fY, fZ, f0, f1, dM, f2, X, f3, bD, f4, bE, f5, dN, bF int32
	var f6, ce, aD, dO, dP, dQ, dR, cf, dS, dT, dU, cg, dV, dW, f7, bd int32
	var dX, Y, f8, bG, f9, bH, ga, dY, bI, gb, ch, aE, dZ, d0, d1, d2 int32
	var ci, d3, d4, d5, cj, d6, d7, gc, be, d8, ck, aF, bJ, cl, cm, cn int32
	var gd, ge, gf, co, gg, cp, d9, ea, eb, ec, ed, ee, ef, eg, bf, bK int32
	var aG, n, aH, aq, aI, c, aJ, p, aK, F, aL, aM, V, aN, bL, ar int32
	var aO, aP, aQ, gh, gi, eh, cq, ei, d, bg, bh, W, Z, aa, ab, ac int32
	var ae, gj, ej, aR, bM, gk, bN, gl, bO, gm, cr, gn, ek, bi, gp, cs int32
	var el, gq, em, ct, en, cu, cv, bP, cw, f, gr, eo, o, cx, cy, bQ int32
	var S, bR, ep, gs, cz, cA, cB, eq, er, cC, i, as, gt, es, gu, gv int32
	var Q, gw, bj, gx, gy, af, bS, gz, et, cD, cE, eu, ev, ew, ex, ey int32
	var cF, cG, g, gA, gB, ez, gC, j, gD, bT, bU, cH, cI, eA, gE, gF int32
	var eB, cJ, eC, cK, gG, eD, cL, cM, eE, gH, gI, eF, cN, eG, cO, eH int32
	var eI, T, cP, bV, gJ, gK, gL, U, gM, aS, gN, gO, gP, bW, gQ, eJ int32
	var cQ, gR, gS, gT, cR, gU, bX, eK, gV, gW, eL, at, bk, gX, gY, gZ int32
	var bl, g0, g1, cS, eM, cT, g2, g3, g4, bm, g5, g6, eN, eO, bY, aT int32
	var bZ, g7, eP, ag, aU, ah, bn, ai, aj, g8, cU, cV, cW, eQ, g9, ha int32
	var eR, cX, eS, bo, cY, cZ, c0, eT, eU, c1, c2, c3, eV, c4, c5, hb int32
	var au, b0, bp, c6, aV, aW, hc, bq, hd, he, hf, br, hg, hh, eW, bs int32
	var hi, hj, hk, bt, hl, hm, bu, eX, eY, eZ, aX, aY, aZ, a0, a1, a2 int32
	var hn, e0, ad, av, aw, ak, al, am, ho, b1, e1, e2, e3, b2, e4, a3 int32
	var an, a4, a5, a6, hp, hq, b3, e5, bv, b4, hr, hs, ht, c7, hu, c8 int32
	var e6, c9, e7, K, L, N, O, P, hv, a7, e8, e9, bw, fa, b5, da int32
	var db, dc, dd, G, ao, hw, hx, hy, k, hz, hA, de, df, fb, hB, hC int32
	var fc, dg, fd, dh, fe, di, hD, hE, hF, bx, hG, hH, ff, by, hI, hJ int32
	var hK, bz, hL, hM, bA, fg, dj, b6, hN, hO, hP, b7, hQ, R, q, H int32
	var I, J, r, s, t, u, hR, hS, dk, b8, hT, hU, hV, b9, hW, fh int32
	var fi, fj, a8, dl, dm, a9, ba, bb, bc, hX, dn, hY, do, fk, dp, ca int32
	var hZ, h0, h1, dq, h2, ax, ap, ay, az, aA, aB, h3, fl, fm, fn, fo int32
	var fp, fq, h4, dr, ds, bB, cb, fr, dt, fs, ft, du, fu, dv, h5, fv int32
	var h6, h7, h8, v, w, x, y, z, A, B, C, D, E, h9, ia, ib int32
	var ic, id, ie, h, ig, ih, ii int32
	l = 0
	fw = m.G1
	if fw == 2 {
		goto p
	}
	cc = l0
	cd = l1
	aC = l2
	dw = l3
	dx = l
	dy = l
	bC = l
	dz = l
	dA = l
	dB = l
	dC = l
	dD = l
	dE = l
	dF = l
	dG = l
	dH = l
	dI = l
	dJ = l
	dK = l
	dL = l
q:
	fV = m.G1
	if fV == 2 {
		goto r
	}
	dM = l
s:
	f2 = m.G1
	if f2 == 0 {
		goto t
	}
	ck = dx
	aF = dy
	bJ = dz
	cl = dA
	cm = dB
	cn = dH
u:
	gd = m.G1
	if gd == 0 {
		goto v
	}
	ea = bC
	eb = cm
	ec = dC
	ed = dF
	ee = dG
	ef = dI
	eg = dJ
w:
	bf = cc
	bK = cd
	aG = aC
	n = dw
	aH = ck
	aq = aF
	aI = ea
	c = bJ
	aJ = cl
	p = dM
	aK = eb
	F = ec
	aL = dD
	aM = dE
	V = ed
	aN = ee
	bL = cn
	ar = ef
	aO = eg
	aP = dK
	aQ = dL
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto x
	}
	eh = aG
y:
	cq = eh
	ei = aH
	d = aq
	bg = aI
	bh = aJ
	W = aK
	Z = aL
	aa = aM
	ab = aO
	ac = aP
	ae = aQ
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto A
	}
	aR = cq
	bM = ei
B:
	gk = m.G1
	if gk == 0 {
		goto C
	}
	bN = bM
D:
	gl = m.G1
	if gl == 0 {
		goto E
	}
	bO = bN
F:
	gm = m.G1
	if gm == 0 {
		goto G
	}
	cu = aR
	cv = bO
	bP = bg
	cw = bh
	f = ae
H:
	gr = m.G1
	if gr == 0 {
		goto I
	}
	eo = cw
	o = ac
J:
	cx = cu
	cy = cv
	bQ = bP
	S = eo
	bR = Z
	ep = aa
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto L
	}
	cC = cx
	i = cy
	as = ep
M:
	gt = m.G1
	es = 0
	if base.B2i32(gt == es)|base.B2i32(p == es) != 0 {
		goto N
	}
	Q = bQ
O:
	gw = m.G1
	if gw == 0 {
		goto P
	}
	af = cC
	bS = bR
Q:
	gz = m.G1
	if gz == 0 {
		goto R
	}
	cF = af
	cG = bS
	g = as
S:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(p == 1) != 0 {
		goto T
	}
	j = cG
U:
	gD = m.G1
	if gD == 0 {
		goto V
	}
	T = cF
	cP = Q
	bV = S
W:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(p == 2) != 0 {
		goto X
	}
	U = cP
Y:
	gM = m.G1
	if gM == 0 {
		goto Z
	}
	aS = bV
aa:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(p == 3) != 0 {
		goto ab
	}
	bW = i
ac:
	gQ = m.G1
	if gQ == 0 {
		goto ad
	}
	cQ = bW
ae:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	cR = cQ
ag:
	gU = m.G1
	if gU == 0 {
		bY = cR
		aT = U
		bZ = aS
		goto ah
	}
	bX = cR
	eK = aS
ai:
	gV = m.G1
	if gV == 0 {
		goto aj
	}
	at = U
	bk = eK
ak:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(p == 5) != 0 {
		goto al
	}
	bl = bX
am:
	g0 = m.G1
	if g0 == 0 {
		goto an
	}
	cT = bl
ao:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(p == 6) != 0 {
		goto ap
	}
	bm = cT
aq:
	g5 = m.G1
	if g5 == 0 {
		goto ar
	}
	eO = bm
as:
	bY = eO
	aT = at
	bZ = bk
ah:
	g7 = m.G1
	if g7 == 0 {
		goto at
	}
	ag = T
	aU = bY
	ah = aT
	bn = bZ
	ai = j
	aj = g
l:
	g8 = m.G1
	if g8 == 0 {
		goto au
	}
	eU = bn
av:
	c1 = ag
	c2 = aU
	c3 = ah
	eV = eU
	c4 = ai
	c5 = aj
aw:
	hb = m.G1
	if hb == 0 {
		goto ax
	}
	au = c1
	b0 = c2
	bp = c3
	c6 = eV
	aV = c4
	aW = c5
m:
	hc = m.G1
	if hc != 0 {
		goto ay
	}
	bq = 0
az:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(p == 7) != 0 {
		goto aA
	}
	br = b0
aB:
	hg = m.G1
	if hg == 0 {
		goto aC
	}
	bs = br
aD:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(p == 8) != 0 {
		goto aE
	}
	bt = bp
aF:
	hl = m.G1
	if hl == 0 {
		goto aG
	}
	eY = bs
	eZ = bt
aH:
	aX = au
	aY = eY
	aZ = eZ
	a0 = bq
	a1 = aV
	a2 = aW
f:
	hn = m.G1
	if hn != 0 {
		goto aI
	}
	e0 = 1
aJ:
	ad = aX
	av = aY
	aw = aZ
	ak = e0
	al = a1
	am = a2
c:
	ho = m.G1
	if ho == 0 {
		goto aK
	}
	e2 = av
	e3 = aw
aL:
	b2 = ad
	e4 = e2
	a3 = e3
	an = ak
	a4 = al
	a5 = am
	a6 = o
aM:
	hp = m.G1
	if hp == 0 {
		goto aN
	}
	bv = b2
	b4 = e4
aO:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(p == 9) != 0 {
		goto aP
	}
	c7 = d
aQ:
	hu = m.G1
	if hu == 0 {
		goto aR
	}
	c8 = bv
	e6 = b4
	c9 = c7
	e7 = a3
	K = an
	L = a4
	N = a5
	O = a6
	P = f
aS:
	hv = m.G1
	if hv == 0 {
		goto aT
	}
	dc = c8
	dd = e6
	G = c9
	ao = e7
aU:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(p == 10) != 0 {
		goto aV
	}
	k = dc
aW:
	hz = m.G1
	if hz == 0 {
		goto aX
	}
	di = dd
aY:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(p == 11) != 0 {
		goto aZ
	}
	bx = di
a0:
	hG = m.G1
	if hG == 0 {
		goto a1
	}
	by = bx
a2:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(p == 12) != 0 {
		goto a3
	}
	bz = ao
a4:
	hL = m.G1
	if hL == 0 {
		goto a5
	}
	dj = by
	b6 = bz
a6:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(p == 13) != 0 {
		goto a7
	}
	b7 = dj
a8:
	hQ = m.G1
	if hQ == 0 {
		goto a9
	}
	R = k
	q = b7
	H = G
	I = b6
	J = K
	r = L
	s = N
	t = O
	u = P
b:
	hR = m.G1
	if hR == 0 {
		goto ba
	}
	dk = R
	b8 = H
bb:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(p == 14) != 0 {
		goto bc
	}
	b9 = dk
bd:
	hW = m.G1
	if hW == 0 {
		goto be
	}
	fi = b9
	fj = q
	a8 = b8
	dl = I
	dm = J
	a9 = r
	ba = s
	bb = t
	bc = u
bf:
	hX = m.G1
	if hX == 0 {
		goto bg
	}
	dp = fi
	ca = fj
bh:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(p == 15) != 0 {
		goto bi
	}
	dq = dp
bj:
	h2 = m.G1
	if h2 == 0 {
		goto bk
	}
	ax = ca
	ap = a8
	ay = a9
	az = ba
	aA = bb
	aB = bc
d:
	h3 = m.G1
	if h3 == 0 {
		goto bl
	}
	fl = ax
	fm = ap
	fn = ay
	fo = az
	fp = aA
	fq = aB
bm:
	h4 = m.G1
	if h4 == 0 {
		goto bn
	}
	fv = fl
bo:
	h6 = m.G1
	if h6 == 0 {
		goto bp
	}
n:
	h7 = m.G1
	if h7 == 0 {
		goto bq
	}
k:
	h8 = m.G1
	if h8 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 80
	fA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fM = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cc = fB
	cd = fU
	aC = fC
	dw = fD
	dx = fE
	dy = fF
	bC = fG
	dz = fH
	dA = fI
	dB = fJ
	dC = fK
	dD = fM
	dE = fL
	dF = fN
	dG = fO
	dH = fP
	dI = fQ
	dJ = fR
	dK = fS
	dL = fT
	goto q
a:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = E
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = D
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 80
	m.StepsLeft = b
	return 0
r:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	dM = f1
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(cc)))
	if X&3 == 0 {
		aD = X
		goto g
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if f3 == 0 {
		goto bs
	}
	bD = X + 1
	if bD&3 == 0 {
		aD = bD
		goto g
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if f4 == 0 {
		bd = bD
		goto h
	}
	bE = X + 2
	if bE&3 == 0 {
		aD = bE
		goto g
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if f5 == 0 {
		bd = bE
		goto h
	}
	dN = 3
	bF = X + dN
	if bF&dN == 0 {
		aD = bF
		goto g
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if f6 == 0 {
		bd = bF
		goto h
	}
	ce = X + 4
	if ce&3 != 0 {
		bd = ce
		goto h
	}
	aD = ce
g:
	dO = aD - 5
	dP = aD - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = 4
	dR = dO + dQ
	cf = dP + dQ
	dS = *(*int32)(unsafe.Add(a, uint32(cf)))
	dT = -2139062144
	if (16843008-dS|dS)&dT == dT {
		dO = dR
		dP = cf
		goto bt
	}
	dU = dR
	cg = cf
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = 1
	dW = dU + dV
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if f7 != 0 {
		dU = dW
		cg = cg + dV
		goto bu
	}
	bd = dW
h:
	dX = bd - X
bv:
	Y = *(*int32)(unsafe.Add(a, uint32(cd)))
	if Y&3 == 0 {
		aE = Y
		goto i
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if f8 == 0 {
		goto bw
	}
	bG = Y + 1
	if bG&3 == 0 {
		aE = bG
		goto i
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if f9 == 0 {
		be = bG
		goto j
	}
	bH = Y + 2
	if bH&3 == 0 {
		aE = bH
		goto i
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if ga == 0 {
		be = bH
		goto j
	}
	dY = 3
	bI = Y + dY
	if bI&dY == 0 {
		aE = bI
		goto i
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if gb == 0 {
		be = bI
		goto j
	}
	ch = Y + 4
	if ch&3 != 0 {
		be = ch
		goto j
	}
	aE = ch
i:
	dZ = aE - 5
	d0 = aE - 4
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 4
	d2 = dZ + d1
	ci = d0 + d1
	d3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	d4 = -2139062144
	if (16843008-d3|d3)&d4 == d4 {
		dZ = d2
		d0 = ci
		goto bx
	}
	d5 = d2
	cj = ci
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	d7 = d5 + d6
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if gc != 0 {
		d5 = d7
		cj = cj + d6
		goto by
	}
	be = d7
j:
	d8 = be - Y
bz:
	ck = dX
	aF = X
	bJ = Y
	cl = d8
	cm = aC & 4
	cn = aC & 1
	goto u
bs:
	dX = 0
	goto bv
bw:
	d8 = 0
	goto bz
v:
	if cm != 0 {
		cp = bC
		goto o
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if ge != 46 {
		cp = bC
		goto o
	}
	if cn == 0 {
		goto bA
	}
	co = aF
bB:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gg != 46 {
		goto k
	}
	cp = co
o:
	d9 = 0
	ea = cp
	eb = d9
	ec = ck + aF
	ed = bJ + cl
	ee = aC & 2
	ef = aC & 8
	eg = d9
	goto w
bA:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	co = base.B2i32(gf == 92) + aF
	goto bB
x:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eh = gi
	goto y
A:
	ej = cq & 255
	aR = ej
	bM = base.B2i32(ej == 42)
	goto B
C:
	if bM != 0 {
		fl = bM
		fm = d
		fn = Z
		fo = aa
		fp = ac
		fq = ae
		goto bm
	}
	bN = base.B2i32(aR == 63)
	goto D
E:
	if bN != 0 {
		fi = aR
		fj = bN
		a8 = d
		dl = bg
		dm = bh
		a9 = Z
		ba = aa
		bb = ac
		bc = ae
		goto bf
	}
	bO = base.B2i32(aR != 91)
	goto F
G:
	if bO != 0 {
		c8 = aR
		e6 = bO
		c9 = d
		e7 = bg
		K = bh
		L = Z
		N = aa
		O = ac
		P = ae
		goto aS
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	gn = base.B2i32(cr == 0)
	if cr == 0 {
		ax = gn
		ap = d
		ay = Z
		az = aa
		aA = ac
		aB = ae
		goto d
	}
	ek = base.B2i32(aN != 0)
	if ek&base.B2i32(cr == 47) != 0 {
		ax = ek
		ap = d
		ay = Z
		az = aa
		aA = ac
		aB = ae
		goto d
	}
	bi = d + 1
	gp = base.B2i32(uint32(F) <= uint32(bi))
	if uint32(F) <= uint32(bi) {
		R = bi
		q = gp
		H = d
		I = bg
		J = bh
		r = Z
		s = aa
		t = ac
		u = ae
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cs != 94 {
		goto bC
	}
bD:
	el = d + 2
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	em = el
	ct = gq
	en = 1
bE:
	cu = em
	cv = ct
	bP = base.B2i32(ct&255 == 93)
	cw = 0
	f = en
	goto H
bC:
	if cs != 33 {
		em = bi
		ct = cs
		en = 0
		goto bE
	}
	goto bD
I:
	if bP != 0 {
		b2 = cu
		e4 = cv
		a3 = bP
		an = cw
		a4 = Z
		a5 = aa
		a6 = ac
		goto aM
	}
	eo = 0
	o = V - c
	goto J
L:
	cz = 0
	cA = base.B2i32(bL == cz)
	cB = cA&base.B2i32(cy&255 == 92) + cx
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	er = base.B2i32(eq == cz)
	if eq == cz {
		R = er
		q = cB
		H = d
		I = bQ
		J = S
		r = bR
		s = cA
		t = o
		u = f
		goto b
	}
	cC = er
	i = cB
	as = cA
	goto M
N:
	m.StepsLeft = b - 1
	gu = Fn636(m, i, F, n)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		v = cC
		w = i
		x = d
		y = bQ
		z = S
		A = bR
		B = as
		C = o
		D = f
		E = 0
		goto a
	}
	Q = gu
	goto O
P:
	bj = i + Q
	gx = base.B2i32(uint32(F) <= uint32(bj))
	if uint32(F) <= uint32(bj) {
		R = bj
		q = i
		H = d
		I = Q
		J = S
		r = gx
		s = as
		t = o
		u = f
		goto b
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	af = bj
	bS = base.B2i32(gy != 45)
	goto Q
R:
	if bS != 0 {
		ag = af
		aU = i
		ah = Q
		bn = S
		ai = bS
		aj = as
		goto l
	}
	et = af + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if cD == 93 {
		ag = af
		aU = i
		ah = Q
		bn = S
		ai = cD
		aj = as
		goto l
	}
	cE = as & base.B2i32(cD == 92)
	if cE != 0 {
		goto bF
	}
	eu = 1
bG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+af))))
	ew = base.B2i32(ev == 0)
	if ev == 0 {
		R = af
		q = i
		H = d
		I = Q
		J = S
		r = ew
		s = cE
		t = o
		u = f
		goto b
	}
	ex = af + 2
	if cE != 0 {
		goto bH
	}
	ey = et
bI:
	cF = ex
	cG = ew
	g = ey
	goto S
bF:
	eu = 2
	goto bG
bH:
	ey = ex
	goto bI
T:
	m.StepsLeft = b - 1
	gB = Fn636(m, g, F, n)
	a = m.M
	b = m.StepsLeft
	ez = 1
	gC = m.G1
	if gC == ez {
		v = cF
		w = i
		x = d
		y = Q
		z = S
		A = cG
		B = g
		C = o
		D = f
		E = ez
		goto a
	}
	j = gB
	goto U
V:
	bT = j + g
	if S != 0 {
		aX = bT
		aY = i
		aZ = Q
		a0 = S
		a1 = j
		a2 = g
		goto f
	}
	bU = base.B2i32(o < Q)
	if bU == 0 {
		goto bJ
	}
bK:
	eD = base.B2i32(o < j)
	if eD == 0 {
		goto bL
	}
	eI = eD
bM:
	T = bT
	cP = eI
	bV = bU
	goto W
bJ:
	if Q != 0 {
		goto bN
	}
bO:
	cK = 0
bP:
	gG = base.B2i32(cK == 0)
	if cK == 0 {
		aX = bT
		aY = i
		aZ = gG
		a0 = bU
		a1 = j
		a2 = g
		goto f
	}
	goto bK
bN:
	cH = i
	cI = c
	eA = Q
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	eB = gE - gF
	if eB != 0 {
		cK = eB
		goto bP
	}
	cJ = 1
	eC = eA - cJ
	if eC != 0 {
		cH = cH + cJ
		cI = cI + cJ
		eA = eC
		goto bQ
	}
	goto bO
bL:
	if j != 0 {
		goto bR
	}
bS:
	cO = 0
bT:
	eH = base.B2i32(cO == 0)
	if cO == 0 {
		aX = bT
		aY = i
		aZ = eH
		a0 = bU
		a1 = j
		a2 = g
		goto f
	}
	eI = eH
	goto bM
bR:
	cL = g
	cM = c
	eE = j
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	eF = gH - gI
	if eF != 0 {
		cO = eF
		goto bT
	}
	cN = 1
	eG = eE - cN
	if eG != 0 {
		cL = cL + cN
		cM = cM + cN
		eE = eG
		goto bU
	}
	goto bS
X:
	m.StepsLeft = b - 1
	gK = Fn639(m, c, V, 0, n)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		v = T
		w = i
		x = d
		y = cP
		z = bV
		A = j
		B = g
		C = o
		D = f
		E = 2
		goto a
	}
	U = gK
	goto Y
Z:
	if ar != 0 {
		bX = i
		eK = bV
		goto ai
	}
	aS = 0
	goto aa
ab:
	m.StepsLeft = b - 1
	gO = Fn639(m, i, F, 0, n)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		v = T
		w = i
		x = d
		y = U
		z = aS
		A = j
		B = g
		C = o
		D = f
		E = 3
		goto a
	}
	bW = gO
	goto ac
ad:
	eJ = base.B2i32(uint32(U) < uint32(bW))
	if uint32(U) < uint32(bW) {
		ad = T
		av = eJ
		aw = U
		ak = aS
		al = j
		am = g
		goto c
	}
	cQ = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	gS = Fn639(m, g, F, 0, n)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		v = T
		w = cQ
		x = d
		y = U
		z = aS
		A = j
		B = g
		C = o
		D = f
		E = 4
		goto a
	}
	cR = gS
	goto ag
aj:
	if U <= 127 {
		goto bV
	}
	eL = U
bW:
	at = eL
	bk = 0
	goto ak
bV:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[33]))))
	eL = gW
	goto bW
al:
	m.StepsLeft = b - 1
	gY = Fn639(m, bX, F, 0, n)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		v = T
		w = bX
		x = d
		y = at
		z = bk
		A = j
		B = g
		C = o
		D = f
		E = 5
		goto a
	}
	bl = gY
	goto am
an:
	if bl <= 127 {
		goto bX
	}
	cS = bl
bY:
	eM = base.B2i32(uint32(at) < uint32(cS))
	if uint32(at) < uint32(cS) {
		ad = T
		av = eM
		aw = at
		ak = bk
		al = j
		am = g
		goto c
	}
	cT = eM
	goto ao
bX:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[33]))))
	cS = g1
	goto bY
ap:
	m.StepsLeft = b - 1
	g3 = Fn639(m, g, F, 0, n)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		v = T
		w = cT
		x = d
		y = at
		z = bk
		A = j
		B = g
		C = o
		D = f
		E = 6
		goto a
	}
	bm = g3
	goto aq
ar:
	if bm <= 127 {
		goto bZ
	}
	eN = bm
b0:
	eO = eN
	goto as
bZ:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[33]))))
	eN = g6
	goto b0
at:
	eP = base.B2i32(uint32(aT) <= uint32(bY))
	if uint32(aT) <= uint32(bY) {
		aX = T
		aY = eP
		aZ = aT
		a0 = bZ
		a1 = j
		a2 = g
		goto f
	}
	c1 = T
	c2 = eP
	c3 = aT
	eV = bZ
	c4 = j
	c5 = g
	goto aw
au:
	if bn != 0 {
		aX = ag
		aY = aU
		aZ = ah
		a0 = bn
		a1 = ai
		a2 = aj
		goto f
	}
	cU = base.B2i32(o < ah)
	if cU == 0 {
		goto b1
	}
	if ar != 0 {
		au = ag
		b0 = aU
		bp = ah
		c6 = cU
		aV = ai
		aW = aj
		goto m
	}
	eU = cU
	goto av
b1:
	if ah != 0 {
		goto b2
	}
b3:
	bo = 0
b4:
	cY = 0
	cZ = base.B2i32(bo == cY)
	c0 = base.B2i32(ar == cY)
	if ar == cY {
		ad = ag
		av = bo
		aw = c0
		ak = cZ
		al = ai
		am = aj
		goto c
	}
	eT = base.B2i32(bo == 0)
	if bo == 0 {
		ad = ag
		av = eT
		aw = c0
		ak = cZ
		al = ai
		am = aj
		goto c
	}
	au = ag
	b0 = eT
	bp = c0
	c6 = cZ
	aV = ai
	aW = aj
	goto m
b2:
	cV = aU
	cW = c
	eQ = ah
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	eR = g9 - ha
	if eR != 0 {
		bo = eR
		goto b4
	}
	cX = 1
	eS = eQ - cX
	if eS != 0 {
		cV = cV + cX
		cW = cW + cX
		eQ = eS
		goto b5
	}
	goto b3
ax:
	ad = c1
	av = c2
	aw = c3
	ak = 0
	al = c4
	am = c5
	goto c
ay:
	bq = c6
	goto az
aA:
	m.StepsLeft = b - 1
	he = Fn639(m, c, V, 0, n)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		v = au
		w = b0
		x = d
		y = bp
		z = bq
		A = aV
		B = aW
		C = o
		D = f
		E = 7
		goto a
	}
	br = he
	goto aB
aC:
	if br <= 127 {
		goto b6
	}
	eW = br
b7:
	bs = eW
	goto aD
b6:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[33]))))
	eW = hh
	goto b7
aE:
	m.StepsLeft = b - 1
	hj = Fn639(m, au, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		v = au
		w = bs
		x = d
		y = bp
		z = bq
		A = aV
		B = aW
		C = o
		D = f
		E = 8
		goto a
	}
	bt = hj
	goto aF
aG:
	if bt <= 127 {
		goto b8
	}
	bu = bt
b9:
	eX = base.B2i32(bu != bs)
	if bu != bs {
		ad = au
		av = eX
		aw = bu
		ak = bq
		al = aV
		am = aW
		goto c
	}
	eY = eX
	eZ = bu
	goto aH
b8:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[33]))))
	bu = hm
	goto b9
aI:
	e0 = a0
	goto aJ
aK:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	e1 = base.B2i32(b1 != 93)
	if b1 != 93 {
		cx = ad
		cy = b1
		bQ = e1
		S = ak
		bR = al
		ep = am
		goto K
	}
	e2 = b1
	e3 = e1
	goto aL
aN:
	hq = base.B2i32(an == f)
	if an == f {
		R = b2
		q = hq
		H = d
		I = a3
		J = an
		r = a4
		s = a5
		t = a6
		u = f
		goto b
	}
	b3 = b2 + 1
	e5 = base.B2i32(b3 == 0)
	if b3 == 0 {
		R = b3
		q = e5
		H = d
		I = a3
		J = an
		r = a4
		s = a5
		t = a6
		u = f
		goto b
	}
	bv = b3
	b4 = e5
	goto aO
aP:
	m.StepsLeft = b - 1
	hs = Fn636(m, c, V, n)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		v = bv
		w = b4
		x = d
		y = a3
		z = an
		A = a4
		B = a5
		C = a6
		D = f
		E = 9
		goto a
	}
	c7 = hs
	goto aQ
aR:
	aG = bv
	aH = b4
	aq = bv
	aI = a3
	c = c7 + c
	aJ = an
	aK = W
	aL = a4
	aM = a5
	aO = ab
	aP = a6
	aQ = f
	goto e
aT:
	a7 = c9 + base.B2i32(bL == 0)&base.B2i32(c8 == 92)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e8 != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(bf))) = a7
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if fa == 0 {
		goto cc
	}
	if aN == 0 {
		goto k
	}
	m.StepsLeft = b
	return base.B2i32(fa != 47)
cd:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	da = base.B2i32(b5 == 0)
	if b5 == 0 {
		R = b5
		q = bw
		H = a7
		I = da
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	db = bw & base.B2i32(b5 == 47)
	if db != 0 {
		R = db
		q = bw
		H = a7
		I = da
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	dc = db
	dd = bw
	G = a7
	ao = da
	goto aU
ca:
	e9 = 0
	bw = base.B2i32(aN != e9)
	if bw&base.B2i32(e8 == 47) == e9 {
		goto cd
	}
	goto cb
cc:
	m.StepsLeft = b
	return 0
aV:
	m.StepsLeft = b - 1
	hx = Fn637(m, G, F, n)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		v = dc
		w = dd
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 10
		goto a
	}
	k = hx
	goto aW
aX:
	hA = base.B2i32(k <= 0)
	if k <= 0 {
		R = k
		q = hA
		H = G
		I = ao
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	if V-c < k {
		goto ce
	}
	if k != 0 {
		goto cf
	}
cg:
	dh = 0
ch:
	if dh == 0 {
		aG = k
		aH = dh
		aq = k + G
		aI = ao
		c = k + c
		aJ = K
		aK = W
		aL = L
		aM = N
		aO = ab
		aP = O
		aQ = P
		goto e
	}
ce:
	fe = base.B2i32(ar == 0)
	if ar == 0 {
		R = k
		q = fe
		H = G
		I = ao
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	di = fe
	goto aY
cf:
	de = G
	df = c
	fb = k
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	fc = hB - hC
	if fc != 0 {
		dh = fc
		goto ch
	}
	dg = 1
	fd = fb - dg
	if fd != 0 {
		de = de + dg
		df = df + dg
		fb = fd
		goto ci
	}
	goto cg
aZ:
	m.StepsLeft = b - 1
	hE = Fn639(m, G, F, 0, n)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		v = k
		w = di
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 11
		goto a
	}
	bx = hE
	goto a0
a1:
	if bx <= 127 {
		goto cj
	}
	ff = bx
ck:
	by = ff
	goto a2
cj:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[33]))))
	ff = hH
	goto ck
a3:
	m.StepsLeft = b - 1
	hJ = Fn639(m, c, V, 0, n)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		v = k
		w = by
		x = G
		y = ao
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 12
		goto a
	}
	bz = hJ
	goto a4
a5:
	if bz <= 127 {
		goto cl
	}
	bA = bz
cm:
	fg = base.B2i32(bA != by)
	if bA != by {
		R = k
		q = fg
		H = G
		I = bA
		J = K
		r = L
		s = N
		t = O
		u = P
		goto b
	}
	dj = fg
	b6 = bA
	goto a6
cl:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[33]))))
	bA = hM
	goto cm
a7:
	m.StepsLeft = b - 1
	hO = Fn636(m, c, V, n)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		v = k
		w = dj
		x = G
		y = b6
		z = K
		A = L
		B = N
		C = O
		D = P
		E = 13
		goto a
	}
	b7 = hO
	goto a8
a9:
	aG = k
	aH = b7
	aq = k + G
	aI = b6
	c = b7 + c
	aJ = K
	aK = W
	aL = L
	aM = N
	aO = ab
	aP = O
	aQ = P
	goto e
ba:
	if ab == 0 {
		ax = q
		ap = H
		ay = r
		az = s
		aA = t
		aB = u
		goto d
	}
	hS = base.B2i32(W == 0)
	if W == 0 {
		ax = q
		ap = H
		ay = r
		az = s
		aA = t
		aB = u
		goto d
	}
	dk = hS
	b8 = ab
	goto bb
bc:
	m.StepsLeft = b - 1
	hU = Fn636(m, W, V, n)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		v = dk
		w = q
		x = b8
		y = I
		z = J
		A = r
		B = s
		C = t
		D = u
		E = 14
		goto a
	}
	b9 = hU
	goto bd
be:
	fh = b9 + W
	aG = b9
	aH = q
	aq = b8
	aI = I
	c = fh
	aJ = J
	aK = fh
	aL = r
	aM = s
	aO = ab
	aP = t
	aQ = u
	goto e
bg:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hY = base.B2i32(dn == 0)
	if dn == 0 {
		ax = hY
		ap = a8
		ay = a9
		az = ba
		aA = bb
		aB = bc
		goto d
	}
	do = base.B2i32(aN != 0)
	fk = do & base.B2i32(dn == 47)
	if fk != 0 {
		ax = do
		ap = a8
		ay = a9
		az = ba
		aA = bb
		aB = bc
		goto d
	}
	dp = fk
	ca = do
	goto bh
bi:
	m.StepsLeft = b - 1
	h0 = Fn636(m, c, V, n)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		v = dp
		w = ca
		x = a8
		y = dl
		z = dm
		A = a9
		B = ba
		C = bb
		D = bc
		E = 15
		goto a
	}
	dq = h0
	goto bj
bk:
	aG = dq
	aH = ca
	aq = a8 + 1
	aI = dl
	c = dq + c
	aJ = dm
	aK = W
	aL = a9
	aM = ba
	aO = ab
	aP = bb
	aQ = bc
	goto e
bl:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ap
	goto n
bn:
	dr = fm + 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	bB = dr + 1
	if ds == 42 {
		dr = bB
		goto cn
	}
	cb = bB - 1
	if ds == 92 {
		goto co
	}
	fr = cb
cp:
	if bL != 0 {
		goto cq
	}
	dt = fr
cr:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if fs != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(bf))) = dt
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	m.StepsLeft = b
	return 0
co:
	fr = bB
	goto cp
cu:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fu != 0 {
		goto cv
	}
cw:
	fv = bB
	goto bo
cq:
	dt = cb
	goto cr
cs:
	ft = 0
	du = base.B2i32(aN != ft)
	if du&base.B2i32(fs == 47) == ft {
		goto cu
	}
	goto ct
cv:
	dv = base.B2i32(fu == 47)
	h5 = base.B2i32(dv&du == 0)
	if dv&du == 0 {
		cq = ds
		ei = bB
		d = cb
		bg = h5
		bh = dv
		W = c
		Z = fn
		aa = fo
		ab = cb
		ac = fp
		ae = fq
		goto z
	}
	goto cw
bp:
	*(*int32)(unsafe.Add(a, uint32(bf))) = fv - 1
	goto n
bq:
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
	goto k
br:
	m.StepsLeft = b
	return 1
}
func Fn1297(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, hf, hg, hh, hi, hj, F, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, af, er, cH, cI, es, et, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, hA, hB, hC, hD, hE, hF, hG, cT, hH int32
	var hI, eu, cU, hJ, ev, bI, cV, cW, hK, ew, ex, ey, ez, eA, eB, av int32
	var eC, bJ, ac, aS, ag, aT, eD, aw, aU, ax, ah, aV, aW, aX, aY, aZ int32
	var hL, cX, hM, cY, hN, bK, eE, eF, cZ, bL, c0, c1, hO, eG, a0, hP int32
	var hQ, hR, hS, hT, a1, hU, hV, hW, hX, hY, a2, eH, eI, eJ, eK, hZ int32
	var h0, h1, h2, h3, h4, h5, bM, h6, eL, h7, h8, h9, a3, a4, bN, bO int32
	var ia, eM, ib, eN, ic, id, c2, ie, a5, ig, ih, eO, ii, a6, ij, bP int32
	var c3, ik, eP, il, im, c4, in, io, c5, c6, c7, c8, ip, iq, ir, is int32
	var it, iu, a7, iv, iw, ix, c9, iy, a8, iz, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, x, eY, eZ, e0, D, d, c, G, I, J, e, z, O, A int32
	var K, B, C, iA, e1, iB, iC, iD, e2, e3, da, bQ, ad, y, iE, e4 int32
	var iF, ai, iG, iH, e5, iI, e6, iJ, iK, iL, iM, iN, e7, iO, iP, bR int32
	var e8, iQ, bS, iR, iS, iT, iU, iV, iW, iX, iY, e9, iZ, i0, db, i1 int32
	var fa, i2, i3, dc, i4, i5, i6, i7, i8, i9, fb, ja, jb, jc, fc, fd int32
	var jd, ay, je, fe, jf, jg, dd, ff, fg, bT, jh, bU, ji, bV, jj, jk int32
	var jl, jm, jn, de, jo, jp, jq, a9, fh, fi, jr, js, jt, ju, jv, jw int32
	var jx, ba, jy, jz, fj, fk, aj, fl, bb, jA, jB, jC, fm, jD, jE, df int32
	var jF, bW, jG, bc, jH, jI, fn, jJ, bX, jK, fo, jL, bY, jM, jN, jO int32
	var dg, jP, dh, jQ, jR, jS, bZ, b0, b1, jT, jU, jV, jW, jX, jY, di int32
	var jZ, j0, j1, fp, j2, dj, j3, fq, bd, j4, fr, dk, j5, fs, j6, j7 int32
	var j8, j9, ka, b2, kb, kc, kd, ke, b3, dl, dm, ft, kf, kg, kh, ki int32
	var kj, kk, kl, fu, km, kn, dn, ko, fv, do, kp, kq, fw, kr, ks, kt int32
	var ku, kv, kw, kx, b4, ky, kz, kA, fx, kB, b5, kC, b6, be, kD, kE int32
	var b7, kF, fy, dp, dq, kG, kH, kI, az, kJ, fz, fA, b8, bf, kK, bg int32
	var kL, dr, kM, kN, kO, kP, kQ, bh, kR, kS, kT, kU, kV, b9, ds, dt int32
	var du, dv, kW, kX, kY, kZ, k0, k1, k2, k3, fB, fC, k4, k5, fD, k6 int32
	var k7, k8, k9, la, lb, lc, bi, ld, le, lf, fE, lg, dw, lh, ca, li int32
	var dx, lj, lk, ll, lm, ln, fF, lo, lp, cb, fG, lq, lr, ls, lt, lu int32
	var lv, lw, fH, lx, fI, ak, fJ, ly, lz, lA, fK, lB, lC, dy, lD, fL int32
	var lE, lF, lG, lH, lI, lJ, lK, fM, lL, lM, lN, fN, lO, fO, lP, lQ int32
	var cc, lR, lS, lT, dz, lU, dA, dB, P, lV, fP, lW, lX, fQ, dC, L int32
	var lY, lZ, bj, l1, l2, l3, l4, l5, l6, fR, l7, l8, dD, cd, l9, ma int32
	var mb, mc, md, me, mf, dE, mg, fS, mh, mi, dF, mj, mk, fT, ml, fU int32
	var fV, mm, mn, mo, mp, mq, mr, fW, ms, mt, mu, mv, mw, fX, mx, my int32
	var ce, mz, fY, mA, mB, mC, mD, mE, fZ, mF, mG, cf, f0, mH, cg, mI int32
	var mJ, mK, mL, mM, mN, mO, mP, f1, mQ, mR, dG, mS, f2, mT, mU, dH int32
	var mV, mW, mX, mY, mZ, m0, f3, m1, m2, m3, f4, m4, Z, m5, f5, ch int32
	var dI, N, m6, f6, f7, ci, dJ, ae, m7, m8, cj, m9, aA, f8, na, ck int32
	var dK, nb, nc, nd, ne, dL, nf, f9, ga, dM, dN, bk, ng, gb, gc, dO int32
	var dP, dQ, aa, nh, aB, cl, ni, dR, cm, gd, ge, dS, gf, nj, bl, cn int32
	var co, nk, nl, nm, dT, dU, dV, dW, dX, dY, dZ, d0, nn, no, cp, np int32
	var nq, nr, d1, cq, bm, aC, bn, bo, d2, bp, bq, ns, nt, gg, nu, d3 int32
	var br, bs, nv, nw, nx, d4, ny, cr, nz, nA, nB, aD, cs, aE, aF, aG int32
	var al, aH, aI, aJ, nC, d5, d6, nD, gh, nE, nF, gi, S, bt, bu, ct int32
	var T, U, V, W, X, nG, nH, Y, nI, nJ, nK, aK, nL, nM, gj, bv int32
	var nN, gk, nO, nP, nQ, bw, nR, nS, cu, gl, nT, nU, nV, gm, cv, nW int32
	var d7, gn, nX, nY, d8, gp, bx, gq, nZ, n0, cw, n1, n2, n3, cx, n4 int32
	var n5, n6, n7, n8, n9, gr, oa, ob, by, bz, oc, od, oe, of, og, oh int32
	var oi, d9, oj, gs, ok, gt, gu, ol, om, ea, on, cy, oo, op, eb, oq int32
	var or, gv, os, gw, ot, gx, gy, gz, ou, ov, ow, ox, oy, oz, gA, oA int32
	var oB, oC, ec, oD, ed, oE, aL, cz, ee, bA, am, ab, R, ef, an, aM int32
	var ao, ap, aq, ar, as, at, au, oF, eg, Q, cA, aN, oG, gB, gC, gD int32
	var cB, oH, gE, oI, oJ, oK, oL, oM, gF, oN, oO, cC, gG, oP, cD, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, gH, oY, oZ, eh, o0, gI, o1, o2, ei int32
	var o3, o4, o5, o6, o7, o8, gJ, o9, pa, pb, gK, pc, aO, pd, pe, pf int32
	var ej, gL, pg, ph, gM, gN, gO, gP, bB, bC, bD, aP, pi, aQ, bE, bF int32
	var aR, pj, pk, gQ, pl, ek, bG, bH, pm, pn, po, cE, pp, pq, pr, ps int32
	var gR, gS, gT, gU, gV, el, em, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, pt, cF, pu, pv, pw, px, py, en, pz, pA, pB, cG, eo, g6, pC int32
	var pD, pE, pF, pG, pH, pI, g7, pJ, pK, ep, pL, g8, g9, pM, pN, ha int32
	var pO, pP, pQ, pR, pS, pT, pU, eq, pV, pW, pX, hb, pY, hc, hd, he int32
	var pZ, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, p0, p1, p2, p3, p4, p5, H, p6, p7, p8 int32
	_ = mk
	E = 0
	hf = m.G1
	if hf == 2 {
		goto G
	}
	af = l0
	er = E
	cH = E
	cI = E
	es = E
	et = E
	cJ = E
	cK = E
	cL = E
	cM = E
	cN = E
	cO = E
	cP = E
	cQ = E
	cR = E
	cS = E
H:
	hA = m.G1
	if hA == 2 {
		goto I
	}
	cT = E
J:
	hH = m.G1
	if hH == 0 {
		goto K
	}
	bI = er
	cV = es
	cW = et
L:
	hK = m.G1
	if hK == 0 {
		goto M
	}
	ex = cI
	ey = cK
	ez = cL
	eA = cM
	eB = cN
N:
	av = af
	eC = bI
	bJ = cH
	ac = ex
	aS = cT
	ag = cV
	aT = cW
	eD = cJ
	aw = ey
	aU = ez
	ax = eA
	ah = eB
	aV = cO
	aW = cP
	aX = cQ
	aY = cR
	aZ = cS
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = m.G1
	if hL != 0 {
		goto P
	}
	cX = ag & 8192
Q:
	hM = m.G1
	if hM == 0 {
		goto R
	}
	bL = cX
	c0 = bJ
	c1 = eD
S:
	hO = m.G1
	eG = 0
	if base.B2i32(hO == eG)|base.B2i32(aS == eG) != 0 {
		goto T
	}
	a8 = ag
U:
	iz = m.G1
	if iz == 0 {
		goto V
	}
	eS = bL
	eT = ax
	eU = aV
	eV = aW
	eW = aY
	eX = aZ
W:
	x = av
	eY = eS
	eZ = c0
	e0 = ac
	D = aS
	d = a8
	c = aT
	G = c1
	I = aw
	J = aU
	e = eT
	z = ah
	O = eU
	A = eV
	K = aX
	B = eW
	C = eX
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = m.G1
	if iA == 0 {
		goto Y
	}
	bQ = eY
	ad = eZ
	y = e0
Z:
	iE = m.G1
	if iE == 0 {
		goto aa
	}
	ai = bQ
ab:
	iG = m.G1
	if iG == 0 {
		goto ac
	}
ad:
	iH = m.G1
	if O != 0 {
		goto ae
	}
	e5 = 1
af:
	if e5 != 0 {
		goto ag
	}
	fg = ai
	bT = ad
ah:
	jh = m.G1
	if jh != 0 {
		goto ai
	}
	bU = c + 24
aj:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(D == 2) != 0 {
		goto ak
	}
	dj = bU
al:
	j3 = m.G1
	if j3 == 0 {
		dA = dj
		dB = bT
		P = O
		goto j
	}
	fq = dj
	bd = bT
am:
	j4 = m.G1
	if j4 == 0 {
		goto an
	}
	dk = fq
ao:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(D == 3) != 0 {
		goto ap
	}
	b5 = dk
aq:
	kC = m.G1
	if kC == 0 {
		goto ar
	}
	b6 = b5
	be = bd
c:
	kD = m.G1
	if kD == 0 {
		goto as
	}
	b7 = b6
at:
	kF = m.G1
	if b7 != 0 {
		goto au
	}
	fy = 1
av:
	if fy != 0 {
		goto aw
	}
	b8 = b7
	bf = be
ax:
	kK = m.G1
	if kK != 0 {
		goto ay
	}
	bg = 0
az:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(D == 5) != 0 {
		goto aA
	}
	dw = b8
aB:
	lh = m.G1
	if lh == 0 {
		goto aC
	}
	ca = dw
aD:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(D == 6) != 0 {
		goto aE
	}
	fO = ca
aF:
	lP = m.G1
	if lP == 0 {
		goto aG
	}
	cc = fO
aH:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(D == 7) != 0 {
		goto aI
	}
	dz = cc
aJ:
	lU = m.G1
	if lU == 0 {
		goto aK
	}
aL:
	dA = dz
	dB = bf
	P = bg
j:
	lV = m.G1
	if lV == 0 {
		goto aM
	}
	dC = dA
	L = dB
aN:
	lY = m.G1
	if lY == 0 {
		goto aO
	}
	bj = dC
aP:
	l1 = m.G1
	if base.B2i32(l1 == 0)|base.B2i32(D == 8) != 0 {
		goto aQ
	}
aR:
	mw = m.G1
	if mw == 0 {
		S = x
		bt = bj
		bu = L
		ct = y
		T = G
		U = I
		V = J
		W = P
		X = K
		goto d
	}
	fX = bj
aS:
	mx = m.G1
	if mx == 0 {
		goto aT
	}
	ce = fX
aU:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(D == 9) != 0 {
		goto aV
	}
	Z = K
aW:
	m5 = m.G1
	if m5 == 0 {
		goto aX
	}
	ch = ce
	dI = I
	N = J
aY:
	m6 = m.G1
	if ch != 0 {
		goto aZ
	}
	f6 = 1
a0:
	if f6 == 0 {
		dO = ch
		dP = y
		dQ = G
		aa = dI
		goto k
	}
	f7 = ch
	ci = y
	dJ = G
	ae = dI
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m7 = m.G1
	if m7 == 0 {
		goto a2
	}
	cj = f7
a3:
	m9 = m.G1
	if m9|cj == 0 {
		goto a4
	}
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(D == 10) != 0 {
		goto a5
	}
	dL = cj
a6:
	nf = m.G1
	if nf != 0 {
		goto a7
	}
	f9 = dL + ae
a8:
	ga = dL
	dM = ci
	dN = dJ
	bk = f9
a9:
	ng = m.G1
	if ng == 0 {
		goto ba
	}
	gc = ga
bb:
	dO = gc
	dP = dM
	dQ = dN
	aa = bk
k:
	nh = m.G1
	if nh == 0 {
		goto bc
	}
	bl = dO
	cn = dP
	co = dQ
bd:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(D == 11) != 0 {
		goto be
	}
bf:
	nm = m.G1
	if nm == 0 {
		S = x
		bt = bl
		bu = L
		ct = cn
		T = co
		U = aa
		V = N
		W = P
		X = Z
		goto d
	}
	dT = bl
	dU = L
	dV = cn
	dW = co
	dX = aa
	dY = N
	dZ = P
	d0 = Z
bg:
	nn = m.G1
	if nn == 0 {
		goto bh
	}
	cp = x
bi:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(D == 12) != 0 {
		goto bj
	}
bk:
	nr = m.G1
	if nr == 0 {
		goto bl
	}
	d1 = cp
	cq = dT
	bm = dU
	aC = dV
	bn = dW
	bo = dX
	d2 = dY
	bp = dZ
	bq = d0
l:
	ns = m.G1
	if ns == 0 {
		goto bm
	}
	d3 = d1
	br = cq
	bs = d2
bn:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(D == 13) != 0 {
		goto bo
	}
	d4 = d3
bp:
	ny = m.G1
	if ny == 0 {
		goto bq
	}
	cr = d4
br:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(D == 14) != 0 {
		goto bs
	}
bt:
	nB = m.G1
	if nB == 0 {
		goto bu
	}
	aD = cr
	cs = br
	aE = bm
	aF = aC
	aG = bn
	al = bo
	aH = bs
	aI = bp
	aJ = bq
e:
	nC = m.G1
	if nC == 0 {
		goto bv
	}
	d6 = cs
bw:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(D == 15) != 0 {
		goto bx
	}
	gi = d6
by:
	S = aD
	bt = gi
	bu = aE
	ct = aF
	T = aG
	U = al
	V = aH
	W = aI
	X = aJ
d:
	nG = m.G1
	if nG == 0 {
		goto bz
	}
	Y = ct
bA:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(D == 16) != 0 {
		goto bB
	}
	aK = bt
bC:
	nL = m.G1
	if nL == 0 {
		goto bD
	}
	bv = bu
bE:
	nN = m.G1
	if bv != 0 {
		goto bF
	}
	gk = 1
bG:
	if gk != 0 {
		goto bH
	}
	bx = aK
	gq = bv
bI:
	nZ = m.G1
	if nZ == 0 {
		goto bJ
	}
	cw = gq
bK:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(D == 19) != 0 {
		goto bL
	}
	cx = cw
bM:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(D == 20) != 0 {
		goto bN
	}
	ed = bx
bO:
	oE = m.G1
	if oE == 0 {
		goto bP
	}
	aL = S
	cz = ed
	ee = cx
	bA = Y
	am = D
	ab = d
	R = c
	ef = T
	an = U
	aM = V
	ao = e
	ap = z
	aq = W
	ar = A
	as = X
	at = B
	au = C
m:
	oF = m.G1
	if oF == 0 {
		goto bQ
	}
	Q = cz
	cA = ee
	aN = ef
bR:
	oG = m.G1
	if oG == 0 {
		goto bS
	}
	cB = cA
bT:
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(am == 21) != 0 {
		goto bU
	}
	aO = aN
bV:
	pd = m.G1
	if pd == 0 {
		goto bW
	}
	gM = Q
	gN = cB
	gO = ab
	gP = aO
bX:
	bB = gM
	bC = gN
	bD = gO
	aP = gP
f:
	pi = m.G1
	if pi == 0 {
		goto bY
	}
	aQ = bB
	bE = bC
	bF = bD
	aR = aP
n:
	pj = m.G1
	if pj == 0 {
		goto bZ
	}
	ek = aL
	bG = bA
	bH = aM
b0:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(am == 22) != 0 {
		goto b1
	}
	cE = ek
b2:
	pp = m.G1
	if pp == 0 {
		goto b3
	}
b4:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(am == 23) != 0 {
		goto b5
	}
b6:
	ps = m.G1
	if ps == 0 {
		goto b7
	}
	gR = cE
	gS = aQ
	gT = bE
	gU = bG
	gV = am
	el = bF
	em = R
	gW = aR
	gX = an
	gY = bH
	gZ = ao
	g0 = ap
	g1 = aq
	g2 = ar
	g3 = as
	g4 = at
	g5 = au
b8:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(gV == 24) != 0 {
		goto b9
	}
	hc = el
ca:
	hd = hc
	he = em
cb:
	pZ = m.G1
	if pZ == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + -64
	hj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(F)))
	hl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(F)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(F)+24))
	hq = *(*int32)(unsafe.Add(a, uint32(F)+28))
	hr = *(*int32)(unsafe.Add(a, uint32(F)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(F)+36))
	ht = *(*int32)(unsafe.Add(a, uint32(F)+40))
	hu = *(*int32)(unsafe.Add(a, uint32(F)+44))
	hv = *(*int32)(unsafe.Add(a, uint32(F)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(F)+52))
	hx = *(*int32)(unsafe.Add(a, uint32(F)+56))
	hy = *(*int32)(unsafe.Add(a, uint32(F)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	af = hk
	er = hz
	cH = hl
	cI = hm
	es = hn
	et = ho
	cJ = hp
	cK = hq
	cL = hr
	cM = hs
	cN = ht
	cO = hu
	cP = hv
	cQ = hy
	cR = hw
	cS = hx
	goto H
a:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = w
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = t
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - -64
	m.StepsLeft = b
	return 0
I:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	cT = hG
	goto J
K:
	hI = m.G0
	eu = hI - 32
	m.G0 = eu
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if cU&8192 != 0 {
		goto cd
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ev = hJ
ce:
	bI = base.B2i32(ev == 0)
	cV = cU
	cW = eu
	goto L
cd:
	ev = int32(uint32(cU)>>15) & 127
	goto ce
M:
	if bI != 0 {
		gR = af
		gS = bI
		gT = cH
		gU = cI
		gV = cT
		el = cV
		em = cW
		gW = cJ
		gX = cK
		gY = cL
		gZ = cM
		g0 = cN
		g1 = cO
		g2 = cP
		g3 = cQ
		g4 = cR
		g5 = cS
		goto b8
	}
	ew = 0
	ex = ew
	ey = 1
	ez = ew
	eA = af + 16
	eB = af + 8
	goto N
P:
	cX = eC
	goto Q
R:
	if cX == 0 {
		goto cf
	}
	bK = int32(uint32(ag)>>15) & 127
	eE = base.B2i32(uint32(ac) < uint32(bK))
	if uint32(ac) < uint32(bK) {
		aL = av
		cz = ah
		ee = eE
		bA = ac
		am = aS
		ab = ag
		R = aT
		ef = bK
		an = aw
		aM = aU
		ao = ax
		ap = ah
		aq = aV
		ar = aW
		as = aX
		at = aY
		au = aZ
		goto m
	}
	eF = eE
	cZ = bK
cg:
	bL = cZ + aw - 1
	c0 = eF
	c1 = cZ
	goto S
cf:
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cY <= ac {
		eF = bJ
		cZ = cY
		goto cg
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ax)))
	aL = av
	cz = hN
	ee = bJ
	bA = ac
	am = aS
	ab = ag
	R = aT
	ef = cY
	an = aw
	aM = aU
	ao = ax
	ap = ah
	aq = aV
	ar = aW
	as = aX
	at = aY
	au = aZ
	goto m
T:
	a0 = 0
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	a2 = bL
	eH = a0
	eI = a0
	eJ = a0
	eK = a0
ci:
	hZ = m.G1
	if hZ == 2 {
		goto cj
	}
	bM = a0
ck:
	h6 = m.G1
	if h6 == 0 {
		goto cl
	}
	a3 = eH
	a4 = eI
	bN = eJ
	bO = eK
cm:
	ia = m.G1
	if a3 != 0 {
		goto cn
	}
	eM = 1
co:
	if eM != 0 {
		goto cp
	}
	a5 = a2
cq:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bM == 1) != 0 {
		goto cr
	}
	a6 = a3
cs:
	ij = m.G1
	if ij == 0 {
		goto ct
	}
	bP = a5
	c3 = a4
cu:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(bM == 2) != 0 {
		goto cv
	}
	c4 = bP
cw:
	in = m.G1
	if in == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iy = m.G1
	if iy == 1 {
		f = av
		g = bL
		h = c0
		i = ac
		j = ag
		k = aT
		l = c1
		n = aw
		o = aU
		p = ax
		q = ah
		r = aV
		s = aW
		t = aX
		u = aY
		v = aZ
		w = 0
		goto a
	}
	a8 = c9
	goto U
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 20
	hT = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	hV = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = hU
	eH = hY
	eI = hV
	eJ = hW
	eK = hX
	goto ci
h:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = c8
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c5
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = bO
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 20
	c9 = 0
	goto g
cj:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bM = h5
	goto ck
cl:
	eL = a2 + 13
	m.StepsLeft = b - 1
	h7 = Fn1448(m, eL)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, _consts[13]))
	h9 = *(*int32)(unsafe.Add(a, _consts[22]))
	a3 = base.B2i32(h7 == 0)
	a4 = eL
	bN = h8
	bO = h9
	goto cm
cn:
	eM = ia
	goto co
cp:
	ib = m.G1
	eN = 0
	if base.B2i32(ib == eN)|base.B2i32(bM == eN) != 0 {
		goto cy
	}
	c2 = a2
cz:
	ie = m.G1
	if ie == 0 {
		goto cA
	}
	a5 = c2
	goto cq
cy:
	m.StepsLeft = b - 1
	ic = Fn1440(m, bN, bO, 5, a4)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		c5 = a2
		c6 = a3
		c7 = a4
		c8 = 0
		goto h
	}
	c2 = ic
	goto cz
cA:
	c9 = c2
	goto g
cr:
	m.StepsLeft = b - 1
	ih = Fn1440(m, bN, bO, 8197, 20)
	a = m.M
	b = m.StepsLeft
	eO = 1
	ii = m.G1
	if ii == eO {
		c5 = a5
		c6 = a3
		c7 = a4
		c8 = eO
		goto h
	}
	a6 = ih
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(a6+16))) = a5
	bP = a5 + 1
	c3 = a6 + 12
	goto cu
cv:
	eP = 1
	m.StepsLeft = b - 1
	il = Fn1544(m, bP, eP)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == eP {
		c5 = bP
		c6 = a6
		c7 = c3
		c8 = 2
		goto h
	}
	c4 = il
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(io)
	c9 = a6
	goto g
V:
	eQ = a8 + 4
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	eS = eQ
	eT = eR
	eU = 1
	eV = a8 + 12
	eW = av + 16
	eX = a8 + 8
	goto W
Y:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e1&8192 == 0 {
		goto cB
	}
	if e < int32(uint32(e1)>>15)&127 {
		e2 = z
		goto o
	}
cC:
	iD = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = iD
	hd = d
	he = c
	goto cb
o:
	e3 = e << 2
	da = *(*int32)(unsafe.Add(a, uint32(e3+e2)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = da
	bQ = base.B2i32(da == 0)
	ad = e3
	y = da
	goto Z
cB:
	iB = *(*int32)(unsafe.Add(a, uint32(z)))
	if iB <= e {
		goto cC
	}
	iC = *(*int32)(unsafe.Add(a, uint32(B)))
	e2 = iC
	goto o
aa:
	if bQ != 0 {
		b6 = bQ
		be = ad
		goto c
	}
	e4 = y & 3
	if e4 != 0 {
		b6 = e4
		be = ad
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = iF&31 - 5
	goto ab
ac:
	switch ai {
	case 0:
	default:
		b6 = ai
		be = ad
		goto c
	case 2:
		fq = ai
		bd = ad
		goto am
	}
	goto ad
ae:
	e5 = iH
	goto af
ag:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(D == 1) != 0 {
		goto cD
	}
	ay = ai
cE:
	je = m.G1
	if je == 0 {
		goto cF
	}
	ff = ad
cG:
	fg = ay
	bT = ff
	goto ah
cD:
	e6 = 0
	iJ = m.G1
	if iJ == 2 {
		goto cH
	}
	bR = y
	e8 = e6
cI:
	iQ = m.G1
	if iQ != 0 {
		goto cJ
	}
	bS = 0
cK:
	iR = m.G1
	iS = m.G1
	if iS == 2 {
		goto cL
	}
	e9 = e6
cM:
	if base.B2i32(iR == 0)|base.B2i32(e9 == 0) != 0 {
		goto cN
	}
	db = bR
cO:
	i1 = m.G1
	if i1 == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fd = 1
	jd = m.G1
	if jd == fd {
		f = x
		g = ai
		h = ad
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = O
		s = A
		t = K
		u = B
		v = C
		w = fd
		goto a
	}
	ay = fc
	goto cE
cQ:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bR
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = bS
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 8
	fc = 0
	goto p
cH:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 8
	iN = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(e7)))
	iP = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	bR = iO
	e8 = iP
	goto cI
cJ:
	bS = e8
	goto cK
cL:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	e9 = iY
	goto cM
cN:
	m.StepsLeft = b - 1
	iZ = Fn604(m, bR)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		goto cQ
	}
	db = iZ
	goto cO
cP:
	if db < 0 {
		dc = bS
		goto q
	}
	fa = db & 16777215
	i2 = *(*int32)(unsafe.Add(a, _consts[23]))
	if i2 <= fa {
		dc = bS
		goto q
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(fa*12)+uint32(_consts[24])))
	dc = i3
q:
	fc = dc
	goto p
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	jf = base.B2i32(fe != 1)
	if fe != 1 {
		d1 = x
		cq = ay
		bm = jf
		aC = y
		bn = G
		bo = I
		d2 = J
		bp = O
		bq = K
		goto l
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ay+71))))
	dd = jg & 1
	if dd != 0 {
		d1 = x
		cq = ay
		bm = dd
		aC = y
		bn = G
		bo = I
		d2 = J
		bp = O
		bq = K
		goto l
	}
	ff = dd
	goto cG
ai:
	bU = fg
	goto aj
ak:
	bV = 0
	jj = m.G1
	if jj == 2 {
		goto cR
	}
	a9 = bU
	fh = bV
	fi = bV
cS:
	jr = m.G1
	if jr == 2 {
		goto cT
	}
	ba = bV
cU:
	jy = m.G1
	if jy == 0 {
		goto cV
	}
	aj = fh
	fl = bV
	bb = fi
cW:
	jA = m.G1
	if jA == 0 {
		goto cX
	}
cY:
	jC = m.G1
	fm = 0
	if base.B2i32(jC == fm)|base.B2i32(ba == fm) != 0 {
		goto cZ
	}
	df = aj
c0:
	jF = m.G1
	if jF == 0 {
		goto c1
	}
c2:
	bW = df
c3:
	jG = m.G1
	if jG != 0 {
		goto c4
	}
	bc = bb + 12
c5:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(ba == 1) != 0 {
		goto c6
	}
	bX = bW
c7:
	jK = m.G1
	if jK == 0 {
		goto c8
	}
	bY = bX
c9:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(ba == 2) != 0 {
		goto da
	}
db:
	jO = m.G1
	if jO == 0 {
		goto dc
	}
	dg = bY
dd:
	jP = m.G1
	if jP == 0 {
		goto de
	}
	dh = dg
df:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(ba == 3) != 0 {
		goto dg
	}
dh:
	jS = m.G1
	if jS == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j2 = m.G1
	if j2 == 1 {
		f = x
		g = bU
		h = bT
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = O
		s = A
		t = K
		u = B
		v = C
		w = 2
		goto a
	}
	dj = fp
	goto al
cR:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 12
	jn = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(jn)))
	jo = *(*int32)(unsafe.Add(a, uint32(de)))
	jp = *(*int32)(unsafe.Add(a, uint32(de)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(de)+8))
	a9 = jo
	fh = jp
	fi = jq
	goto cS
b:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = b1
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bZ
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bb
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 12
	fp = 0
	goto r
cT:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	ba = jx
	goto cU
cV:
	jz = m.G0
	fj = jz - 16
	m.G0 = fj
	fk = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = fk
	fl = base.B2i32(fk == 0)
	bb = fj
	goto cW
cX:
	if fl != 0 {
		goto s
	}
	if aj&3 != 0 {
		goto s
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if jB&31 == 5 {
		bW = aj
		goto c3
	}
s:
	goto cY
cZ:
	m.StepsLeft = b - 1
	jD = Fn2845(m, aj, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		bZ = a9
		b0 = aj
		b1 = 0
		goto b
	}
	df = jD
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(a9))) = df
	goto c2
c4:
	bc = a9
	goto c5
c6:
	m.StepsLeft = b - 1
	jI = Fn4059(m, bW, bc)
	a = m.M
	b = m.StepsLeft
	fn = 1
	jJ = m.G1
	if jJ == fn {
		bZ = bc
		b0 = bW
		b1 = fn
		goto b
	}
	bX = jI
	goto c7
c8:
	if bX != 0 {
		dg = bX
		goto dd
	}
	fo = *(*int32)(unsafe.Add(a, _consts[14]))
	jL = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if jL != 0 {
		dh = fo
		goto df
	}
	bY = fo
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1016(m, bY, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		bZ = bc
		b0 = bY
		b1 = 2
		goto b
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.G0 = bb + 16
	fp = dg
	goto r
dg:
	m.StepsLeft = b - 1
	Fn1016(m, dh, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		bZ = bc
		b0 = dh
		b1 = 3
		goto b
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fr = base.B2i32(x == y)
	if x == y {
		dT = fr
		dU = bd
		dV = y
		dW = G
		dX = I
		dY = J
		dZ = O
		d0 = K
		goto bg
	}
	dk = fr
	goto ao
ap:
	fs = 0
	j6 = m.G1
	if j6 == 2 {
		goto dj
	}
	b3 = 807
	dl = x
	dm = y
	ft = fs
dk:
	kf = m.G1
	if kf == 2 {
		goto dl
	}
	fu = fs
dm:
	km = m.G1
	if km == 0 {
		goto dn
	}
	dn = ft
do:
	ko = m.G1
	fv = 0
	if base.B2i32(ko == fv)|base.B2i32(fu == fv) != 0 {
		goto dp
	}
	fw = b3
dq:
	kr = m.G1
	if kr == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kB = m.G1
	if kB == 1 {
		f = x
		g = dk
		h = bd
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = O
		s = A
		t = K
		u = B
		v = C
		w = 3
		goto a
	}
	b5 = fx
	goto aq
dj:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 16
	ka = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(b2)))
	kc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = kb
	dl = kc
	dm = kd
	ft = ke
	goto dk
ds:
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = do
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 4
	kx = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dn
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 16
	fx = 0
	goto t
dl:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	fu = kl
	goto dm
dn:
	m.StepsLeft = b - 1
	kn = Fn1164(m)
	a = m.M
	b = m.StepsLeft
	dn = kn
	goto do
dp:
	do = 0
	m.StepsLeft = b - 1
	kp = Fn4446(m, b3, dl, do, dm, do, dn)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		goto ds
	}
	fw = kp
	goto dq
dr:
	fx = fw
	goto t
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b5
	dA = b5
	dB = bd
	P = O
	goto j
as:
	kE = *(*int32)(unsafe.Add(a, _consts[34]))
	b7 = kE
	goto at
au:
	fy = kF
	goto av
aw:
	dp = b7
	dq = be
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(D == 4) != 0 {
		goto du
	}
	az = dp
dv:
	kJ = m.G1
	if kJ == 0 {
		goto dw
	}
	fA = dq
dx:
	b8 = az
	bf = fA
	goto ax
du:
	m.StepsLeft = b - 1
	kH = Fn4342(m, 16828733, 7)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = x
		g = dp
		h = dq
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = O
		s = A
		t = K
		u = B
		v = C
		w = 4
		goto a
	}
	az = kH
	goto dv
dw:
	*(*int32)(unsafe.Add(a, _consts[34])) = az
	fz = base.B2i32(az == 0)
	if az == 0 {
		dp = az
		dq = fz
		goto dt
	}
	fA = fz
	goto dx
ay:
	bg = O
	goto az
aA:
	dr = 0
	kM = m.G1
	if kM == 2 {
		goto dy
	}
	b9 = y
	ds = b8
	dt = dr
	du = dr
	dv = y
dz:
	kW = m.G1
	kX = m.G1
	if kX == 2 {
		goto dA
	}
	fB = dr
dB:
	if base.B2i32(kW == 0)|base.B2i32(fB == 0) != 0 {
		goto dC
	}
	fD = b9
dD:
	k6 = m.G1
	if k6 == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lg = m.G1
	if lg == 1 {
		f = x
		g = b8
		h = bf
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = bg
		s = A
		t = K
		u = B
		v = C
		w = 5
		goto a
	}
	dw = fE
	goto aB
dy:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 20
	kQ = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bh)))
	kS = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	b9 = kR
	ds = kS
	dt = kT
	du = kU
	dv = kV
	goto dz
dF:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = fC
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = b9
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = dv
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf + 20
	fE = 0
	goto u
dA:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	fB = k3
	goto dB
dC:
	fC = 0
	m.StepsLeft = b - 1
	k4 = Fn4928(m, b9, ds, dt, du, dv, fC)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		goto dF
	}
	fD = k4
	goto dD
dE:
	fE = fD
	goto u
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dw
	ca = c + 28
	goto aD
aE:
	dx = 0
	lj = m.G1
	if lj == 2 {
		goto dG
	}
	cb = ca
	fG = dx
dH:
	lq = m.G1
	if lq == 2 {
		goto dI
	}
	fH = dx
dJ:
	lx = m.G1
	if lx == 0 {
		goto dK
	}
	ak = fG
	fJ = dx
dL:
	ly = m.G1
	if ly == 0 {
		goto dM
	}
dN:
	lA = m.G1
	fK = 0
	if base.B2i32(lA == fK)|base.B2i32(fH == fK) != 0 {
		goto dO
	}
	dy = ak
dP:
	lD = m.G1
	if lD == 0 {
		goto dQ
	}
dR:
	fL = dy
dS:
	lE = m.G1
	if lE == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lO = m.G1
	if lO == 1 {
		f = x
		g = ca
		h = bf
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = bg
		s = A
		t = K
		u = B
		v = C
		w = 6
		goto a
	}
	fO = fN
	goto aF
dG:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 8
	ln = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(fF)))
	lp = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	cb = lo
	fG = lp
	goto dH
dU:
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = 0
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ + 4
	lK = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cb
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = ak
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN + 8
	fN = 0
	goto v
dI:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	fH = lw
	goto dJ
dK:
	fI = *(*int32)(unsafe.Add(a, uint32(cb)))
	ak = fI
	fJ = base.B2i32(fI == 0)
	goto dL
dM:
	if fJ != 0 {
		goto w
	}
	if ak&3 != 0 {
		goto w
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if lz&31 == 5 {
		fL = ak
		goto dS
	}
w:
	goto dN
dO:
	m.StepsLeft = b - 1
	lB = Fn2845(m, ak, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	lC = m.G1
	if lC == 1 {
		goto dU
	}
	dy = lB
	goto dP
dQ:
	*(*int32)(unsafe.Add(a, uint32(cb))) = dy
	goto dR
dT:
	fN = fL
	goto v
aG:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cc = lQ
	goto aH
aI:
	m.StepsLeft = b - 1
	lS = Fn1278(m, cc)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		f = x
		g = cc
		h = bf
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = bg
		s = A
		t = K
		u = B
		v = C
		w = 7
		goto a
	}
	dz = lS
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dz
	goto aL
aM:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	lW = base.B2i32(fP&32 == 0)
	if fP&32 == 0 {
		goto dV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	fQ = lX
dW:
	dC = lW
	L = fQ
	goto aN
dV:
	fQ = A
	goto dW
aO:
	if e != 0 {
		fX = dC
		goto aS
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = lZ
	goto aP
aQ:
	l2 = m.G1
	if l2 == 2 {
		goto dX
	}
	dD = d
	cd = bj
dY:
	l9 = m.G1
	if l9 == 2 {
		goto dZ
	}
	dE = 0
d0:
	mg = m.G1
	fS = 0
	if base.B2i32(mg == fS)|base.B2i32(dE == fS) != 0 {
		goto d1
	}
	dF = cd
d2:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(dE == 1) != 0 {
		goto d3
	}
x:
	mv = m.G1
	if mv == 1 {
		f = x
		g = bj
		h = L
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = P
		s = A
		t = K
		u = B
		v = C
		w = 8
		goto a
	}
	goto aR
dX:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 8
	l6 = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(fR)))
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	dD = l7
	cd = l8
	goto dY
y:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = fV
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = dD
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = fU
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 8
	goto x
dZ:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	dE = mf
	goto d0
d1:
	m.StepsLeft = b - 1
	mh = Fn604(m, cd)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		fU = cd
		fV = 0
		goto y
	}
	dF = mh
	goto d2
d3:
	m.StepsLeft = b - 1
	mk = Fn626(m, dD, dF)
	a = m.M
	b = m.StepsLeft
	fT = 1
	ml = m.G1
	if ml == fT {
		fU = dF
		fV = fT
		goto y
	}
	goto x
aT:
	my = *(*int32)(unsafe.Add(a, uint32(C)))
	ce = my
	goto aU
aV:
	fY = 0
	mA = m.G1
	if mA == 2 {
		goto d4
	}
	cf = d
	f0 = fY
d5:
	mH = m.G1
	if mH != 0 {
		goto d6
	}
	cg = 0
d7:
	mI = m.G1
	mJ = m.G1
	if mJ == 2 {
		goto d8
	}
	f1 = fY
d9:
	if base.B2i32(mI == 0)|base.B2i32(f1 == 0) != 0 {
		goto ea
	}
	dG = cf
eb:
	mS = m.G1
	if mS == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m4 = m.G1
	if m4 == 1 {
		f = x
		g = ce
		h = L
		i = y
		j = d
		k = c
		l = G
		n = I
		o = J
		p = e
		q = z
		r = P
		s = A
		t = K
		u = B
		v = C
		w = 9
		goto a
	}
	Z = f4
	goto aW
ed:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = 0
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cf
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = cg
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 8
	f4 = 0
	goto z
d4:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 8
	mE = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(fZ)))
	mG = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	cf = mF
	f0 = mG
	goto d5
d6:
	cg = f0
	goto d7
d8:
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM - 4
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	f1 = mP
	goto d9
ea:
	m.StepsLeft = b - 1
	mQ = Fn604(m, cf)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto ed
	}
	dG = mQ
	goto eb
ec:
	if dG < 0 {
		dH = cg
		goto A
	}
	f2 = dG & 16777215
	mT = *(*int32)(unsafe.Add(a, _consts[23]))
	if mT <= f2 {
		dH = cg
		goto A
	}
	mU = *(*int32)(unsafe.Add(a, uint32(f2*12)+uint32(_consts[24])))
	dH = mU
A:
	f4 = dH
	goto z
aX:
	f5 = ce + L
	ch = base.B2i32(uint32(f5) <= uint32(L))
	dI = L
	N = f5
	goto aY
aZ:
	f6 = m6
	goto a0
a2:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cj = base.B2i32(m8 != 47)
	goto a3
a4:
	aA = ae + 1
	f8 = ci
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = base.B2i32(uint32(N) <= uint32(aA))
	if uint32(N) <= uint32(aA) {
		dO = aA
		dP = f8
		dQ = na
		aa = ae
		goto k
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dK = aA + 1
	nb = base.B2i32(ck == 47)
	if ck == 47 {
		aA = dK
		f8 = ck
		goto ee
	}
	ga = dK
	dM = ck
	dN = nb
	bk = dK - 1
	goto a9
a5:
	m.StepsLeft = b - 1
	nd = Fn636(m, ae, N, Z)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		f = x
		g = cj
		h = L
		i = ci
		j = d
		k = c
		l = dJ
		n = ae
		o = N
		p = e
		q = z
		r = P
		s = A
		t = Z
		u = B
		v = C
		w = 10
		goto a
	}
	dL = nd
	goto a6
a7:
	f9 = ae
	goto a8
ba:
	gb = base.B2i32(uint32(bk) < uint32(N))
	if uint32(bk) < uint32(N) {
		f7 = gb
		ci = dM
		dJ = dN
		ae = bk
		goto a1
	}
	gc = gb
	goto bb
bc:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cl = aB + 12
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	dR = ni & 32
	if dR == 0 {
		goto ef
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	gd = base.B2i32(cm == 0)
	if cm == 0 {
		aD = x
		cs = cm
		aE = L
		aF = aB
		aG = gd
		al = aa
		aH = N
		aI = P
		aJ = Z
		goto e
	}
	ge = cm
	dS = gd
eg:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	nj = base.B2i32(gf != 47)
	if gf != 47 {
		aD = x
		cs = nj
		aE = L
		aF = aB
		aG = dS
		al = aa
		aH = N
		aI = P
		aJ = Z
		goto e
	}
	bl = aa - L
	cn = aB
	co = dS
	goto bd
ef:
	if cl != 0 {
		ge = cl
		dS = dR
		goto eg
	}
	aD = x
	cs = cl
	aE = L
	aF = aB
	aG = dR
	al = aa
	aH = N
	aI = P
	aJ = Z
	goto e
be:
	m.StepsLeft = b - 1
	Fn4015(m, d, bl)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		f = x
		g = bl
		h = L
		i = cn
		j = d
		k = c
		l = co
		n = aa
		o = N
		p = e
		q = z
		r = P
		s = A
		t = Z
		u = B
		v = C
		w = 11
		goto a
	}
	goto bf
bh:
	no = *(*int32)(unsafe.Add(a, _consts[14]))
	cp = no
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1016(m, cp, 16779185, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		f = cp
		g = dT
		h = dU
		i = dV
		j = d
		k = c
		l = dW
		n = dX
		o = dY
		p = e
		q = z
		r = dZ
		s = A
		t = d0
		u = B
		v = C
		w = 12
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	nt = *(*int32)(unsafe.Add(a, _consts[30]))
	gg = cq + 4
	nu = *(*int32)(unsafe.Add(a, uint32(gg)))
	d3 = gg
	br = nu
	bs = nt
	goto bn
bo:
	m.StepsLeft = b - 1
	nw = Fn4105(m, aC)
	a = m.M
	b = m.StepsLeft
	nx = m.G1
	if nx == 1 {
		f = d3
		g = br
		h = bm
		i = aC
		j = d
		k = c
		l = bn
		n = bo
		o = bs
		p = e
		q = z
		r = bp
		s = A
		t = bq
		u = B
		v = C
		w = 13
		goto a
	}
	d4 = nw
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	cr = c + 16
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1016(m, bs, 16923240, cr)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		f = cr
		g = br
		h = bm
		i = aC
		j = d
		k = c
		l = bn
		n = bo
		o = bs
		p = e
		q = z
		r = bp
		s = A
		t = bq
		u = B
		v = C
		w = 14
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if d5 != 0 {
		S = aD
		bt = d5
		bu = aE
		ct = aF
		T = aG
		U = al
		V = aH
		W = aI
		X = aJ
		goto d
	}
	d6 = d5
	goto bw
bx:
	gh = 1
	m.StepsLeft = b - 1
	nE = Fn4020(m, d, 16892359, gh)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == gh {
		f = aD
		g = d6
		h = aE
		i = aF
		j = d
		k = c
		l = aG
		n = al
		o = aH
		p = e
		q = z
		r = aI
		s = A
		t = aJ
		u = B
		v = C
		w = 15
		goto a
	}
	gi = nE
	goto by
bz:
	nH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = nH
	goto bA
bB:
	m.StepsLeft = b - 1
	nJ = Fn631(m, d, Y)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		f = S
		g = bt
		h = bu
		i = Y
		j = d
		k = c
		l = T
		n = U
		o = V
		p = e
		q = z
		r = W
		s = A
		t = X
		u = B
		v = C
		w = 16
		goto a
	}
	aK = nJ
	goto bC
bD:
	if aK == 0 {
		goto eh
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aK+68)))
	gj = nM & 16777215
ei:
	bv = base.B2i32(gj != 2)
	goto bE
eh:
	gj = 0
	goto ei
bF:
	gk = nN
	goto bG
bH:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(D == 17) != 0 {
		goto ej
	}
	bw = aK
ek:
	nR = m.G1
	nS = m.G1
	if nS != 0 {
		goto el
	}
	cu = base.B2i32(bw != 2)
em:
	if cu != 0 {
		goto en
	}
	gl = 1
eo:
	if gl != 0 {
		goto ep
	}
	cv = bw
eq:
	nW = m.G1
	if nW != 0 {
		goto er
	}
	d7 = 0
	if cv < d7 {
		d8 = d7
		goto B
	}
	gn = cv & 16777215
	nX = *(*int32)(unsafe.Add(a, _consts[23]))
	if nX <= gn {
		d8 = d7
		goto B
	}
	nY = *(*int32)(unsafe.Add(a, uint32(gn*12)+uint32(_consts[24])))
	d8 = nY
B:
	gp = d8
es:
	bx = gp
	gq = cu
	goto bI
ej:
	m.StepsLeft = b - 1
	nP = Fn604(m, d)
	a = m.M
	b = m.StepsLeft
	nQ = m.G1
	if nQ == 1 {
		f = S
		g = aK
		h = bv
		i = Y
		j = d
		k = c
		l = T
		n = U
		o = V
		p = e
		q = z
		r = W
		s = A
		t = X
		u = B
		v = C
		w = 17
		goto a
	}
	bw = nP
	goto ek
el:
	cu = bv
	goto em
en:
	gl = nR
	goto eo
ep:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(D == 18) != 0 {
		goto et
	}
	gm = bw
eu:
	cv = gm
	goto eq
et:
	m.StepsLeft = b - 1
	nU = Fn604(m, Y)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = S
		g = bw
		h = cu
		i = Y
		j = d
		k = c
		l = T
		n = U
		o = V
		p = e
		q = z
		r = W
		s = A
		t = X
		u = B
		v = C
		w = 18
		goto a
	}
	gm = nU
	goto eu
er:
	gp = cv
	goto es
bJ:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = n0
	goto bK
bL:
	m.StepsLeft = b - 1
	n2 = Fn4079(m, d, cw)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		f = S
		g = bx
		h = cw
		i = Y
		j = d
		k = c
		l = T
		n = U
		o = V
		p = e
		q = z
		r = W
		s = A
		t = X
		u = B
		v = C
		w = 19
		goto a
	}
	cx = n2
	goto bM
bN:
	n5 = m.G1
	if n5 == 2 {
		goto ev
	}
	by = d
	bz = bx
ew:
	oc = m.G1
	if oc == 2 {
		goto ex
	}
	d9 = 0
ey:
	oj = m.G1
	if bz != 0 {
		goto ez
	}
	gs = 1
eA:
	if gs != 0 {
		goto eB
	}
	cy = by
eC:
	oo = m.G1
	if oo == 0 {
		goto eD
	}
	eb = bz
eE:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(d9 == 1) != 0 {
		goto eF
	}
	gw = cy
eG:
	ot = m.G1
	if ot == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	oD = m.G1
	if oD == 1 {
		f = S
		g = bx
		h = cx
		i = Y
		j = d
		k = c
		l = T
		n = U
		o = V
		p = e
		q = z
		r = W
		s = A
		t = X
		u = B
		v = C
		w = 20
		goto a
	}
	ed = ec
	goto bO
ev:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 8
	n9 = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(n9)))
	oa = *(*int32)(unsafe.Add(a, uint32(gr)))
	ob = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	by = oa
	bz = ob
	goto ew
C:
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = gz
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 4
	oz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gx
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = gy
	oA = m.G2
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = oC + 8
	ec = 0
	goto i
ex:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	d9 = oi
	goto ey
ez:
	gs = oj
	goto eA
eB:
	ok = m.G1
	gt = 0
	if base.B2i32(ok == gt)|base.B2i32(d9 == gt) != 0 {
		goto eI
	}
	ea = by
eJ:
	on = m.G1
	if on == 0 {
		goto eK
	}
	cy = ea
	goto eC
eI:
	gu = 0
	m.StepsLeft = b - 1
	ol = Fn626(m, by, gu)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		gx = by
		gy = bz
		gz = gu
		goto C
	}
	ea = ol
	goto eJ
eK:
	ec = ea
	goto i
eD:
	op = *(*int32)(unsafe.Add(a, uint32(bz+68)))
	eb = op & 16777215
	goto eE
eF:
	m.StepsLeft = b - 1
	or = Fn626(m, cy, eb)
	a = m.M
	b = m.StepsLeft
	gv = 1
	os = m.G1
	if os == gv {
		gx = cy
		gy = eb
		gz = gv
		goto C
	}
	gw = or
	goto eG
eH:
	ec = gw
	goto i
bP:
	x = S
	eY = ed
	eZ = cx
	e0 = Y
	G = T
	I = U
	J = V
	e = e + 1
	O = W
	K = X
	goto X
bQ:
	eg = *(*int32)(unsafe.Add(a, uint32(cz+aM)))
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = eg
	Q = eg
	cA = base.B2i32(eg == 0)
	aN = 10
	goto bR
bS:
	if cA != 0 {
		bB = Q
		bC = cA
		bD = ab
		aP = aN
		goto f
	}
	gB = Q & 3
	if gB != 0 {
		bB = Q
		bC = gB
		bD = ab
		aP = aN
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(Q)))
	gD = base.B2i32(gC&31 != 5)
	if gC&31 != 5 {
		bB = Q
		bC = gD
		bD = ab
		aP = aN
		goto f
	}
	cB = gD
	goto bT
bU:
	gE = 0
	oI = m.G1
	if oI == 2 {
		goto eL
	}
	cC = Q
	gG = gE
eM:
	oP = m.G1
	if oP != 0 {
		goto eN
	}
	cD = 0
eO:
	oQ = m.G1
	oR = m.G1
	if oR == 2 {
		goto eP
	}
	gH = gE
eQ:
	if base.B2i32(oQ == 0)|base.B2i32(gH == 0) != 0 {
		goto eR
	}
	eh = cC
eS:
	o0 = m.G1
	if o0 == 0 {
		goto eT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	pc = m.G1
	if pc == 1 {
		f = aL
		g = Q
		h = cB
		i = bA
		j = ab
		k = R
		l = aN
		n = an
		o = aM
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		w = 21
		goto a
	}
	aO = gK
	goto bV
eU:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cC
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = cD
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 8
	gK = 0
	goto D
eL:
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL - 8
	oM = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(oM)))
	oN = *(*int32)(unsafe.Add(a, uint32(gF)))
	oO = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	cC = oN
	gG = oO
	goto eM
eN:
	cD = gG
	goto eO
eP:
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU - 4
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	gH = oX
	goto eQ
eR:
	m.StepsLeft = b - 1
	oY = Fn604(m, cC)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		goto eU
	}
	eh = oY
	goto eS
eT:
	if eh < 0 {
		ei = cD
		goto E
	}
	gI = eh & 16777215
	o1 = *(*int32)(unsafe.Add(a, _consts[23]))
	if o1 <= gI {
		ei = cD
		goto E
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(gI*12)+uint32(_consts[24])))
	ei = o2
E:
	gK = ei
	goto D
bW:
	pe = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if pe != 1 {
		aQ = Q
		bE = cB
		bF = ab
		aR = aO
		goto n
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(aO+71))))
	ej = pf & 1
	if ej != 0 {
		aQ = Q
		bE = ej
		bF = ab
		aR = aO
		goto n
	}
	gL = Q + 8
	pg = *(*int32)(unsafe.Add(a, uint32(gL)))
	ph = *(*int32)(unsafe.Add(a, uint32(aL)))
	gM = gL
	gN = ej
	gO = ph
	gP = pg
	goto bX
bY:
	av = aL
	eC = bB
	bJ = bC
	ac = bA + 1
	aS = am
	ag = bD
	aT = R
	eD = aP
	aw = aP + an
	aU = aM + 4
	ax = ao
	ah = ap
	aV = aq
	aW = ar
	aX = as
	aY = at
	aZ = au
	goto O
bZ:
	pk = *(*int32)(unsafe.Add(a, _consts[30]))
	gQ = aR + 4
	pl = *(*int32)(unsafe.Add(a, uint32(gQ)))
	ek = gQ
	bG = pl
	bH = pk
	goto b0
b1:
	m.StepsLeft = b - 1
	pn = Fn4105(m, aQ)
	a = m.M
	b = m.StepsLeft
	po = m.G1
	if po == 1 {
		f = ek
		g = aQ
		h = bE
		i = bG
		j = bF
		k = R
		l = aR
		n = an
		o = bH
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		w = 22
		goto a
	}
	cE = pn
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1016(m, bH, 16923240, R)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		f = cE
		g = aQ
		h = bE
		i = bG
		j = bF
		k = R
		l = aR
		n = an
		o = bH
		p = ao
		q = ap
		r = aq
		s = ar
		t = as
		u = at
		v = au
		w = 23
		goto a
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	cF = 0
	pu = m.G1
	if pu == 2 {
		goto eV
	}
	cG = cF
	eo = cF
	g6 = cF
eW:
	pC = m.G1
	if pC == 2 {
		goto eX
	}
	g7 = cF
eY:
	pJ = m.G1
	if pJ == 0 {
		goto eZ
	}
	ep = g6
e0:
	pL = m.G1
	g8 = 0
	if base.B2i32(pL == g8)|base.B2i32(g7 == g8) != 0 {
		goto e1
	}
	ha = cG
e2:
	pO = m.G1
	if pO == 0 {
		goto e3
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pY = m.G1
	if pY == 1 {
		f = gR
		g = gS
		h = gT
		i = gU
		j = el
		k = em
		l = gW
		n = gX
		o = gY
		p = gZ
		q = g0
		r = g1
		s = g2
		t = g3
		u = g4
		v = g5
		w = 24
		goto a
	}
	hc = hb
	goto ca
eV:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 12
	py = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(py)))
	pz = *(*int32)(unsafe.Add(a, uint32(en)))
	pA = *(*int32)(unsafe.Add(a, uint32(en)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(en)+8))
	cG = pz
	eo = pA
	g6 = pB
	goto eW
e4:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = g9
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = cG
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(eq)+8)) = ep
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 12
	hb = 0
	goto F
eX:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	g7 = pI
	goto eY
eZ:
	pK = *(*int32)(unsafe.Add(a, _consts[22]))
	ep = pK
	goto e0
e1:
	g9 = 0
	m.StepsLeft = b - 1
	pM = Fn4007(m, ep, cG, eo, g9)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == 1 {
		goto e4
	}
	ha = pM
	goto e2
e3:
	hb = ha
	goto F
cc:
	m.G0 = he + 32
	m.StepsLeft = b
	return hd
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, fw, fx, fy, fz, fA, y, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, d, L, e, aH, cC, bc, bd, aI, cD, E, cE, ap, fN int32
	var fO, fP, fQ, fR, fS, fT, g, fU, fV, cF, aJ, U, aK, fW, cG, be int32
	var fX, bf, cH, fY, bg, bh, aL, aM, bi, fZ, cI, aq, f0, f1, f2, f3 int32
	var f4, ab, f5, f6, f7, f8, f9, ga, bj, bk, cJ, bl, cK, cL, gb, gc int32
	var gd, ge, gf, gg, gh, cM, gi, cN, cO, cP, cQ, gj, aN, gk, bm, bn int32
	var cR, cS, bo, ar, gl, cT, gm, bp, bq, gn, gp, cU, gq, cV, br, bs int32
	var gr, cW, gs, gt, gu, gv, gw, gx, gy, gz, cX, gA, cY, gB, gC, gD int32
	var gE, gF, gG, ac, gH, gI, gJ, gK, gL, gM, cZ, c0, c1, aO, h, gN int32
	var c2, gO, as, at, b, gP, c3, gQ, c4, gR, gS, au, N, gT, c5, c6 int32
	var c7, gU, av, aw, aP, gV, c8, gW, aQ, f, gX, c9, da, gY, aR, aS int32
	var aT, gZ, db, dc, g0, dd, de, aU, ax, ay, df, g1, g2, bt, g3, dg int32
	var g4, g5, g6, dh, di, l, bu, g7, bv, dj, dk, g8, bw, dl, dm, aV int32
	var V, bx, aW, dn, F, by, do, bz, g9, dp, ha, dq, hb, hc, hd, dr int32
	var bA, ds, dt, du, dv, dw, he, dx, dy, hf, dz, hg, dA, hh, ad, aX int32
	var az, G, hi, hj, hk, dB, dC, hl, bB, aY, hm, dD, dE, aZ, aA, a0 int32
	var hn, ho, bC, hp, dF, hq, hr, hs, dG, dH, i, bD, ht, bE, dI, dJ int32
	var hu, bF, dK, dL, a1, W, bG, a2, dM, H, bH, dN, bI, hv, dO, hw int32
	var dP, hx, hy, hz, dQ, bJ, dR, dS, dT, dU, dV, hA, dW, dX, hB, dY int32
	var hC, hD, dZ, d0, hE, bK, bL, ae, af, bM, hF, hG, hH, d1, d2, O int32
	var hI, hJ, hK, aB, d3, bN, d4, bO, d5, bP, bQ, bR, bS, bT, bU, bV int32
	var X, z, hL, hM, hN, d6, bW, hO, a3, bX, hP, d7, d8, a4, aC, d9 int32
	var hQ, hR, bY, hS, ea, hT, hU, hV, eb, ec, j, bZ, hW, b0, ed, ee int32
	var hX, b1, ef, eg, a5, Y, b2, a6, eh, I, b3, ei, b4, hY, ej, hZ int32
	var ek, h0, h1, h2, el, b5, em, en, eo, ep, eq, h3, er, es, h4, et int32
	var h5, h6, eu, ev, h7, b6, b7, ew, aD, P, h8, ex, ey, a7, h9, ia int32
	var ib, ic, id, b8, b9, ca, a8, ie, ig, ih, ii, ij, ik, cb, il, im int32
	var in, ez, Z, C, io, ip, iq, ir, is, it, iu, eA, iv, eB, iw, eC int32
	var eD, aE, eE, eF, ix, iy, eG, iz, iA, eH, iB, iC, eI, n, iD, cc int32
	var eJ, eK, iE, cd, eL, eM, a9, aa, ce, ba, eN, J, cf, eO, cg, iF int32
	var eP, iG, eQ, iH, iI, iJ, eR, ch, eS, eT, eU, eV, eW, iK, eX, eY int32
	var iL, eZ, iM, e0, iN, e1, e2, iO, e3, e4, iP, iQ, iR, iS, iT, iU int32
	var ci, iV, iW, iX, cj, iY, bb, iZ, e5, i0, e6, e7, Q, k, R, S int32
	var D, i1, aF, e8, ag, K, e9, fa, ah, i2, i3, aG, fb, i4, fc, fd int32
	var fe, ff, fg, ai, aj, T, ak, al, am, an, ao, i5, fh, ck, i6, fi int32
	var i7, cl, cm, cn, co, cp, cq, cr, cs, i8, i9, ja, ct, cu, cv, cw int32
	var cx, cy, cz, cA, jb, jc, jd, fj, fk, fl, fm, fn, fo, fp, fq, je int32
	var jf, jg, o, p, q, r, s, t, u, v, w, x, jh, ji, jj, jk int32
	var jl, jm, A, jn, jo, jp int32
	var fr, jq, fs, ft, fu, cB, fv float64
	_ = gs
	B = 0
	fw = m.G1
	if fw == 2 {
		goto r
	}
	d = l0
	L = l1
	e = l2
	aH = l3
	cC = B
	bc = B
	bd = B
	aI = B
	cD = B
	E = B
	cE = B
	ap = B
s:
	fN = m.G1
	if fN == 2 {
		goto t
	}
	g = B
u:
	fU = m.G1
	if fU == 0 {
		goto v
	}
	aJ = cC
	U = cD
	aK = cE
w:
	fW = m.G1
	if fW == 0 {
		goto x
	}
	aL = bc
	aM = bd
	bi = aI
y:
	fZ = m.G1
	cI = 0
	if base.B2i32(fZ == cI)|base.B2i32(g == cI) != 0 {
		goto z
	}
A:
	gL = m.G1
	if gL == 0 {
		goto B
	}
	cZ = aK
C:
	c0 = aL
	c1 = aM
	aO = bi
	h = cZ
D:
	gN = m.G1
	if gN == 0 {
		goto E
	}
	as = aJ
	at = c0
	b = c1
F:
	gP = m.G1
	if as != 0 {
		goto G
	}
	c3 = 1
H:
	if c3 == 0 {
		av = as
		aw = aO
		aP = ap
		goto d
	}
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 1) != 0 {
		goto I
	}
J:
	gS = m.G1
	if gS == 0 {
		goto K
	}
	av = as
	aw = aO
	aP = ap
d:
	gV = m.G1
	if gV == 0 {
		goto L
	}
	aQ = at
	f = aP
M:
	gX = m.G1
	if gX == 0 {
		goto N
	}
	aR = av
	aS = aQ
	aT = aw
O:
	gZ = m.G1
	if gZ != 0 {
		goto P
	}
	if aT != 0 {
		ad = aR
		aX = aS
		az = aT
		G = E
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if db != 0 {
		ad = aR
		aX = aS
		az = db
		G = E
		goto f
	}
	dc = d + 456
	g0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 1
	dd = d + 396
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aU = dd
	ax = de
	ay = g0
	df = base.B2i32(de == 0)
Q:
	g1 = m.G1
	if df|g1 == 0 {
		goto R
	}
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	dh = ax
T:
	di = aU
	l = dh
	bu = E
U:
	g7 = m.G1
	if g7 == 0 {
		goto V
	}
	ad = di
	aX = l
	az = ay
	G = bu
f:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 3) != 0 {
		goto W
	}
X:
	hk = m.G1
	if hk == 0 {
		goto Y
	}
	bB = aX
	aY = az
Z:
	hm = m.G1
	if hm == 0 {
		goto aa
	}
	aZ = ad
	aA = bB
	a0 = aY
ab:
	hn = m.G1
	if hn|a0 == 0 {
		goto ac
	}
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	dG = aA
ae:
	dH = aZ
	i = dG
	bD = a0
af:
	ht = m.G1
	if ht == 0 {
		goto ag
	}
	ae = dH
	af = i
	bM = bD
ah:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	hH = m.G1
	if hH == 0 {
		goto ak
	}
	bU = ae
	bV = af
	X = bM
	z = G
al:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(g == 6) != 0 {
		goto am
	}
an:
	hN = m.G1
	if hN == 0 {
		goto ao
	}
	a3 = bU
	bX = bV
ap:
	hP = m.G1
	if hP != 0 {
		goto aq
	}
	if a3 != 0 {
		ew = a3
		aD = bX
		P = X
		goto ar
	}
	d7 = d + 396
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a4 = d7
	aC = d8
	d9 = base.B2i32(d8 == 0)
as:
	hQ = m.G1
	if d9|hQ == 0 {
		goto at
	}
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
	eb = aC
av:
	ec = a4
	j = eb
	bZ = X
aw:
	hW = m.G1
	if hW == 0 {
		goto ax
	}
	ew = ec
	aD = j
	P = bZ
ar:
	h8 = m.G1
	if h8 == 0 {
		goto ay
	}
	a7 = ew
az:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
aB:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(g == 9) != 0 {
		goto aC
	}
aD:
	id = m.G1
	if id == 0 {
		goto aE
	}
	ca = a7
	a8 = aD
aF:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 10) != 0 {
		goto aG
	}
	bb = ca
aH:
	iZ = m.G1
	if iZ == 0 {
		goto aI
	}
	e6 = bb
	e7 = a8
aJ:
	Q = e6
	k = e7
	R = b
	S = P
	D = z
b:
	i1 = m.G1
	if i1 == 0 {
		goto aK
	}
	fc = d
	fd = e
	fe = Q
	ff = R
	fg = S
aL:
	ai = fc
	aj = fd
	T = fe
	ak = k
	al = ff
	am = fg
	an = D
	ao = f
c:
	i5 = m.G1
	if i5 == 0 {
		goto aM
	}
	cl = ai
	cm = aj
	cn = T
	co = ak
	cp = al
	cq = am
	cr = an
	cs = ao
aN:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 11) != 0 {
		goto aO
	}
aP:
	ja = m.G1
	if ja == 0 {
		goto aQ
	}
	ct = cl
	cu = cm
	cv = cn
	cw = co
	cx = cp
	cy = cq
	cz = cr
	cA = cs
aR:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(g == 12) != 0 {
		goto aS
	}
aT:
	jd = m.G1
	if jd == 0 {
		goto aU
	}
	fj = ct
	fk = cu
	fl = cv
	fm = cw
	fn = cx
	fo = cy
	fp = cz
	fq = cA
aV:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(g == 13) != 0 {
		goto aW
	}
aX:
	jg = m.G1
	if jg == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 48
	fA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(y)))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fL = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = fB
	L = fM
	e = fC
	aH = fD
	cC = fE
	bc = fF
	bd = fG
	aI = fH
	cD = fI
	E = fJ
	cE = fK
	ap = fL
	goto s
a:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = x
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = w
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 48
	m.StepsLeft = c
	return 0
t:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	g = fT
	goto u
v:
	fV = m.G0
	cF = fV - 16
	m.G0 = cF
	aJ = e*72 + d
	U = cF
	aK = 0
	goto w
x:
	if aH != 0 {
		c0 = bc
		c1 = bd
		aO = aI
		h = aK
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, _consts[20]))
	if cG != 0 {
		bg = cG
		bh = aI
		goto g
	}
	be = 0
	fX = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = *(*int32)(unsafe.Add(a, uint32(fX+28)))
	cH = base.B2i32(bf == be)
	if bf == be {
		bg = be
		bh = cH
		goto g
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	bg = fY
	bh = cH
g:
	aL = bg
	aM = U + 8
	bi = bh
	goto y
z:
	aq = 0
	f0 = m.G1
	if f0 == 2 {
		goto aZ
	}
	bj = aL
	bk = aM
	cJ = aq
	bl = aq
	cK = aq
	cL = aq
a0:
	gb = m.G1
	if gb == 2 {
		goto a1
	}
	cM = aq
a2:
	gi = m.G1
	if gi == 0 {
		goto a3
	}
	cR = cJ
	cS = bl
	bo = cK
	ar = cL
a4:
	gl = m.G1
	if gl == 0 {
		goto a5
	}
	bp = cS
	bq = bo
a6:
	gn = m.G1
	if gn == 0 {
		goto a7
	}
	br = cR
	bs = bp
a8:
	gr = m.G1
	cW = 0
	if base.B2i32(gr == cW)|base.B2i32(cM == cW) != 0 {
		goto a9
	}
ba:
	gu = m.G1
	if gu == 0 {
		goto bb
	}
h:
	gy = m.G1
	if gy == 0 {
		goto bc
	}
i:
	gz = m.G1
	if gz == 0 {
		goto bd
	}
j:
	gK = m.G1
	if gK == 1 {
		o = d
		p = e
		q = aJ
		r = aL
		s = aM
		t = bi
		u = E
		v = aK
		w = ap
		x = 0
		goto a
	}
	goto A
aZ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 24
	f4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bj = f5
	bk = f6
	cJ = ga
	bl = f8
	cK = f9
	cL = f7
	goto a0
be:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = 0
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bj
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = br
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	goto j
a1:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	cM = gh
	goto a2
a3:
	cN = *(*int32)(unsafe.Add(a, _consts[12]))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+32)))
	cP = *(*int32)(unsafe.Add(a, _consts[20]))
	if cP != 0 {
		bm = bl
		bn = cP
		goto k
	}
	cQ = 0
	gj = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = *(*int32)(unsafe.Add(a, uint32(gj+28)))
	if aN == cQ {
		bm = aN
		bn = cQ
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	bm = aN
	bn = gk
k:
	cR = cO
	cS = bm
	bo = base.B2i32(cO == bn)
	ar = cN
	goto a4
a5:
	if bo != 0 {
		goto i
	}
	cT = ar + 45
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	bp = base.B2i32(gm != 1)
	bq = cT
	goto a6
a7:
	if bp != 0 {
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, _consts[13]))
	cU = gp + 28
	gq = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(gq+24)))
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[35]))) = 0
	br = cU
	bs = cV + 88
	goto a8
a9:
	m.StepsLeft = c - 1
	gs = Fn5860(m, bs)
	a = m.M
	c = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto be
	}
	goto ba
bb:
	gv = *(*int32)(unsafe.Add(a, uint32(br)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+24)))
	m.StepsLeft = c - 1
	Fn4418(m, gw+80)
	a = m.M
	c = m.StepsLeft
bf:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if gx != 0 {
		goto bf
	}
	goto h
bc:
	*(*int32)(unsafe.Add(a, uint32(ar+32))) = bj
	goto i
bd:
	cX = ar + 36
	gA = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = gA + 1
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY
	goto j
B:
	gM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cZ = gM
	goto C
E:
	c2 = d + 13
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	as = base.B2i32(gO&8 == 0)
	at = c2
	b = aJ + 32
	goto F
G:
	c3 = gP
	goto H
I:
	m.StepsLeft = c - 1
	Fn1590(m, d, b)
	a = m.M
	c = m.StepsLeft
	c4 = 1
	gR = m.G1
	if gR == c4 {
		o = d
		p = e
		q = as
		r = at
		s = b
		t = aO
		u = E
		v = h
		w = ap
		x = c4
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	au = e<<3 + L + 4
	N = *(*int32)(unsafe.Add(a, uint32(au)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gT&8 != 0 {
		goto bg
	}
	c6 = base.B2i32(N == 0)
	if N == 0 {
		av = N
		aw = c6
		aP = au
		goto d
	}
	c7 = c6
bh:
	gU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = gU
	ai = d
	aj = e
	T = N
	ak = at
	al = b
	am = c7
	an = E
	ao = au
	goto c
bg:
	c5 = base.B2i32(N == 0)
	if N == 0 {
		av = N
		aw = c5
		aP = au
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	c7 = c5
	goto bh
L:
	c8 = b + 36
	gW = *(*int32)(unsafe.Add(a, uint32(c8)))
	aQ = gW
	f = c8
	goto M
N:
	if aQ != 0 {
		Q = av
		k = aQ
		R = b
		S = aw
		D = E
		goto b
	}
	c9 = e << 2
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[36])))
	gY = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aR = c9
	aS = da
	aT = base.B2i32(uint32(da) <= uint32(gY))
	goto O
P:
	aU = aR
	ax = aS
	ay = aT
	df = E
	goto Q
R:
	g2 = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = g2
	bt = d + 392
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	dg = g3 - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dg
	di = bt
	l = ax
	bu = dg
	goto U
S:
	m.StepsLeft = c - 1
	g5 = Fn1591(m, d)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = d
		p = e
		q = aU
		r = ax
		s = b
		t = ay
		u = E
		v = h
		w = f
		x = 2
		goto a
	}
	dh = g5
	goto T
V:
	bv = *(*int32)(unsafe.Add(a, uint32(l+24)))
	dj = bv + 4
	dk = base.I32_rem_u_s(dj, int32(20))
	if dk == 0 {
		goto bi
	}
	bw = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	dl = bv - dk
	dm = dl + 24
	if 19 < uint32(dm&65532-20) {
		aV = bw
		V = dm
		goto l
	}
	aV = bw
	V = bw + dl + 4
l:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aV)
	*(*int32)(unsafe.Add(a, uint32(l+28))) = V
	*(*int32)(unsafe.Add(a, uint32(l+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+16))) = b
	bx = base.I32_extend16_s(aV)
	aW = base.I32_div_u_s(bv-V+65536, bx)
	*(*uint16)(unsafe.Add(a, uint32(l+2))) = uint16(aW)
	dn = aW*bx + V
	if uint32(V) < uint32(dn) {
		goto bj
	}
bk:
	bA = l + 36
	ds = 40
	*(*int32)(unsafe.Add(a, uint32(bA))) = b + ds
	dt = b + 44
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(l+ds))) = du
	dv = 4
	*(*uint16)(unsafe.Add(a, uint32(l+dv))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(du))) = bA
	dw = b + dv
	he = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = he + dx
	*(*int32)(unsafe.Add(a, uint32(dt))) = bA
	dy = b - -64
	hf = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hf + dx
	dz = b + 68
	hg = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hg + aW&65535
	*(*int32)(unsafe.Add(a, uint32(d+456))) = ay
	dA = l + 20
	hh = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = hh
	Q = dA
	k = l
	R = b
	S = ay
	D = bu
	goto b
bi:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aV = g8
	V = dj
	goto l
bj:
	by = V
	bz = 0
	F = by
	do = bz
bl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(F&-65536)))
	dp = F & 65535
	ha = base.I32_div_u_s(dp, int32(320))
	dq = g9 + ha<<2 + 2516
	hb = *(*int32)(unsafe.Add(a, uint32(dq)))
	hc = base.I32_div_u_s(dp, int32(20))
	*(*int32)(unsafe.Add(a, uint32(dq))) = hb & int32(int64(int32(3)<<(uint(hc<<1)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(F+4))) = do
	hd = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = hd & -33
	dr = F + bx
	if uint32(dr) < uint32(dn) {
		by = dr
		bz = F
		F = by
		do = bz
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l+32))) = F
	goto bk
W:
	m.StepsLeft = c - 1
	Fn1590(m, d, b)
	a = m.M
	c = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		o = d
		p = e
		q = ad
		r = aX
		s = b
		t = az
		u = G
		v = h
		w = f
		x = 3
		goto a
	}
	goto X
Y:
	dB = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if dB != 0 {
		Q = ad
		k = dB
		R = b
		S = az
		D = G
		goto b
	}
	dC = d + 456
	hl = *(*int32)(unsafe.Add(a, uint32(dC)))
	bB = dC
	aY = base.B2i32(hl == 0)
	goto Z
aa:
	if aY != 0 {
		ae = ad
		af = bB
		bM = aY
		goto ah
	}
	dD = d + 396
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aZ = dD
	aA = dE
	a0 = base.B2i32(dE == 0)
	goto ab
ac:
	ho = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ho
	bC = d + 392
	hp = *(*int32)(unsafe.Add(a, uint32(bC)))
	dF = hp - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dF
	dH = bC
	i = aA
	bD = dF
	goto af
ad:
	m.StepsLeft = c - 1
	hr = Fn1591(m, d)
	a = m.M
	c = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = e
		q = aZ
		r = aA
		s = b
		t = a0
		u = G
		v = h
		w = f
		x = 4
		goto a
	}
	dG = hr
	goto ae
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(i+24)))
	dI = bE + 4
	dJ = base.I32_rem_u_s(dI, int32(20))
	if dJ == 0 {
		goto bm
	}
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	dK = bE - dJ
	dL = dK + 24
	if 19 < uint32(dL&65532-20) {
		a1 = bF
		W = dL
		goto m
	}
	a1 = bF
	W = bF + dK + 4
m:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(i+28))) = W
	*(*int32)(unsafe.Add(a, uint32(i+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+16))) = b
	bG = base.I32_extend16_s(a1)
	a2 = base.I32_div_u_s(bE-W+65536, bG)
	*(*uint16)(unsafe.Add(a, uint32(i+2))) = uint16(a2)
	dM = a2*bG + W
	if uint32(W) < uint32(dM) {
		goto bn
	}
bo:
	bJ = i + 36
	dR = 40
	*(*int32)(unsafe.Add(a, uint32(bJ))) = b + dR
	dS = b + 44
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(i+dR))) = dT
	dU = 4
	*(*uint16)(unsafe.Add(a, uint32(i+dU))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(dT))) = bJ
	dV = b + dU
	hA = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(dV))) = hA + dW
	*(*int32)(unsafe.Add(a, uint32(dS))) = bJ
	dX = b - -64
	hB = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = hB + dW
	dY = b + 68
	hC = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = hC + a2&65535
	hD = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = hD
	dZ = d + 456
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	bK = d0 - hE
	if uint32(bK) <= uint32(d0) {
		goto bp
	}
	bL = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bL
	Q = bL
	k = i
	R = bK
	S = bD
	D = G
	goto b
bm:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	a1 = hu
	W = dI
	goto m
bn:
	bH = W
	bI = 0
	H = bH
	dN = bI
br:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(H&-65536)))
	dO = H & 65535
	hw = base.I32_div_u_s(dO, int32(320))
	dP = hv + hw<<2 + 2516
	hx = *(*int32)(unsafe.Add(a, uint32(dP)))
	hy = base.I32_div_u_s(dO, int32(20))
	*(*int32)(unsafe.Add(a, uint32(dP))) = hx & int32(int64(int32(3)<<(uint(hy<<1)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(H+4))) = dN
	hz = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = hz & -33
	dQ = H + bG
	if uint32(dQ) < uint32(dM) {
		bH = dQ
		bI = H
		H = bH
		dN = bI
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(i+32))) = H
	goto bo
bp:
	bL = bK
	goto bq
ai:
	m.StepsLeft = c - 1
	Fn1530(m, d, 256)
	a = m.M
	c = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		o = d
		p = e
		q = ae
		r = af
		s = b
		t = bM
		u = G
		v = h
		w = f
		x = 5
		goto a
	}
	goto aj
ak:
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if d1 != 0 {
		bQ = ae
		bR = af
		bS = d1
		bT = G
		goto n
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if d2 != 0 {
		bQ = ae
		bR = af
		bS = d2
		bT = G
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+68)))
	fr = *(*float64)(unsafe.Add(a, _consts[37]))
	if base.F64_eq(fr, float64(0)) != 0 {
		goto bs
	}
	if O == 0 {
		goto bt
	}
	fs = *(*float64)(unsafe.Add(a, _consts[38]))
	hJ = *(*int32)(unsafe.Add(a, uint32(b+32)))
	hK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ft = base.F64_convert_i32_u(O)
	fu = base.F64_div(base.F64_convert_i32_u(O-(hJ+hK)), base.F64_mul(base.F64_sub(float64(1), fr), ft))
	if base.F64_lt(fs, fu) != 0 {
		goto bu
	}
	cB = fu
bv:
	if base.F64_lt(cB, float64(1)) != 0 {
		goto bw
	}
	fv = cB
bx:
	aB = base.I32_trunc_sat_f64_u(base.F64_mul(fv, ft))
o:
	d3 = *(*int32)(unsafe.Add(a, _consts[39]))
	bN = O + d3
	if uint32(aB) < uint32(bN) {
		goto by
	}
	d4 = bN
bz:
	if d3 != 0 {
		goto bA
	}
	bO = aB
bB:
	d5 = bO - O
	if bO == O {
		goto bC
	}
	bP = d5
bD:
	*(*int32)(unsafe.Add(a, uint32(d+456))) = bP
	bQ = bP
	bR = O
	bS = d5
	bT = bN
n:
	bU = bQ
	bV = bR
	X = bS
	z = bT
	goto al
bs:
	jq = *(*float64)(unsafe.Add(a, _consts[38]))
	aB = base.I32_trunc_sat_f64_u(base.F64_mul(jq, base.F64_convert_i32_u(O)))
	goto o
bt:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	aB = hI
	goto o
bu:
	cB = fs
	goto bv
bw:
	fv = float64(1.1)
	goto bx
by:
	d4 = aB
	goto bz
bA:
	bO = d4
	goto bB
bC:
	bP = 1
	goto bD
am:
	m.StepsLeft = c - 1
	Fn1590(m, d, b)
	a = m.M
	c = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		o = d
		p = e
		q = bU
		r = bV
		s = b
		t = X
		u = z
		v = h
		w = f
		x = 6
		goto a
	}
	goto an
ao:
	d6 = b + 36
	bW = *(*int32)(unsafe.Add(a, uint32(d6)))
	if bW != 0 {
		Q = d6
		k = bW
		R = b
		S = X
		D = z
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d+456)))
	a3 = base.B2i32(hO == 0)
	bX = bW
	goto ap
aq:
	a4 = a3
	aC = bX
	d9 = X
	goto as
at:
	hR = *(*int32)(unsafe.Add(a, uint32(aC+20)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = hR
	bY = d + 392
	hS = *(*int32)(unsafe.Add(a, uint32(bY)))
	ea = hS - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ea
	ec = bY
	j = aC
	bZ = ea
	goto aw
au:
	m.StepsLeft = c - 1
	hU = Fn1591(m, d)
	a = m.M
	c = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		o = d
		p = e
		q = a4
		r = aC
		s = b
		t = X
		u = z
		v = h
		w = f
		x = 7
		goto a
	}
	eb = hU
	goto av
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ed = b0 + 4
	ee = base.I32_rem_u_s(ed, int32(20))
	if ee == 0 {
		goto bE
	}
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	ef = b0 - ee
	eg = ef + 24
	if 19 < uint32(eg&65532-20) {
		a5 = b1
		Y = eg
		goto p
	}
	a5 = b1
	Y = b1 + ef + 4
p:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(j+28))) = Y
	*(*int32)(unsafe.Add(a, uint32(j+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+16))) = b
	b2 = base.I32_extend16_s(a5)
	a6 = base.I32_div_u_s(b0-Y+65536, b2)
	*(*uint16)(unsafe.Add(a, uint32(j+2))) = uint16(a6)
	eh = a6*b2 + Y
	if uint32(Y) < uint32(eh) {
		goto bF
	}
bG:
	b5 = j + 36
	em = 40
	*(*int32)(unsafe.Add(a, uint32(b5))) = b + em
	en = b + 44
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(j+em))) = eo
	ep = 4
	*(*uint16)(unsafe.Add(a, uint32(j+ep))) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(eo))) = b5
	eq = b + ep
	h3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h3 + er
	*(*int32)(unsafe.Add(a, uint32(en))) = b5
	es = b - -64
	h4 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = h4 + er
	et = b + 68
	h5 = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = h5 + a6&65535
	h6 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = h6
	eu = d + 456
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	b6 = ev - h7
	if uint32(b6) <= uint32(ev) {
		goto bH
	}
	b7 = 0
bI:
	*(*int32)(unsafe.Add(a, uint32(eu))) = b7
	Q = b7
	k = j
	R = b6
	S = bZ
	D = z
	goto b
bE:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	a5 = hX
	Y = ed
	goto p
bF:
	b3 = Y
	b4 = 0
	I = b3
	ei = b4
bJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(I&-65536)))
	ej = I & 65535
	hZ = base.I32_div_u_s(ej, int32(320))
	ek = hY + hZ<<2 + 2516
	h0 = *(*int32)(unsafe.Add(a, uint32(ek)))
	h1 = base.I32_div_u_s(ej, int32(20))
	*(*int32)(unsafe.Add(a, uint32(ek))) = h0 & int32(int64(int32(3)<<(uint(h1<<1)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = ei
	h2 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h2 & -33
	el = I + b2
	if uint32(el) < uint32(eh) {
		b3 = el
		b4 = I
		I = b3
		ei = b4
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(j+32))) = I
	goto bG
bH:
	b7 = b6
	goto bI
ay:
	ex = *(*int32)(unsafe.Add(a, uint32(d+608)))
	ey = base.B2i32(ex == 0)
	if ex == 0 {
		cl = d
		cm = e
		cn = ey
		co = aD
		cp = b
		cq = P
		cr = z
		cs = f
		goto aN
	}
	a7 = ey
	goto az
aA:
	m.StepsLeft = c - 1
	Fn1530(m, d, 256)
	a = m.M
	c = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		o = d
		p = e
		q = a7
		r = aD
		s = b
		t = P
		u = z
		v = h
		w = f
		x = 8
		goto a
	}
	goto aB
aC:
	m.StepsLeft = c - 1
	Fn1590(m, d, b)
	a = m.M
	c = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		o = d
		p = e
		q = a7
		r = aD
		s = b
		t = P
		u = z
		v = h
		w = f
		x = 9
		goto a
	}
	goto aD
aE:
	b8 = b + 36
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != 0 {
		Q = b8
		k = b9
		R = b
		S = P
		D = z
		goto b
	}
	ca = b8
	a8 = b9
	goto aF
aG:
	ig = m.G1
	if ig == 2 {
		goto bK
	}
	ez = 0
	Z = d
	C = b
bL:
	io = m.G1
	if io == 2 {
		goto bM
	}
	eA = B
bN:
	iv = m.G1
	if iv != 0 {
		goto bO
	}
	eB = 0
	iw = *(*int32)(unsafe.Add(a, uint32(Z+456)))
	if iw == eB {
		cj = eB
		goto e
	}
	eC = Z + 396
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aE = eD
	eE = eC
	eF = base.B2i32(eD == 0)
bP:
	ix = m.G1
	if eF|ix == 0 {
		goto bQ
	}
	iA = m.G1
	eH = 0
	if base.B2i32(iA == eH)|base.B2i32(eA == eH) != 0 {
		goto bR
	}
	eI = aE
bS:
	n = eI
bT:
	iD = m.G1
	if iD == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	iY = m.G1
	if iY == 1 {
		o = d
		p = e
		q = ca
		r = a8
		s = b
		t = P
		u = z
		v = h
		w = f
		x = 10
		goto a
	}
	bb = cj
	goto aH
bK:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cb)))
	im = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	in = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	ez = in
	Z = il
	C = im
	goto bL
bV:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = 0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = Z
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = aE
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 12
	cj = 0
	goto e
bM:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	eA = iu
	goto bN
bO:
	aE = ez
	eE = B
	eF = 0
	goto bP
bQ:
	iy = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = iy
	eG = Z + 392
	iz = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = iz - 1
	n = aE
	goto bT
bR:
	m.StepsLeft = c - 1
	iB = Fn1591(m, Z)
	a = m.M
	c = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto bV
	}
	eI = iB
	goto bS
bU:
	cc = *(*int32)(unsafe.Add(a, uint32(n+24)))
	eJ = cc + 4
	eK = base.I32_rem_u_s(eJ, int32(20))
	if eK == 0 {
		goto bW
	}
	cd = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	eL = cc - eK
	eM = eL + 24
	if 19 < uint32(eM&65532-20) {
		a9 = cd
		aa = eM
		goto q
	}
	a9 = cd
	aa = cd + eL + 4
q:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(n+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(n+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+16))) = C
	ce = base.I32_extend16_s(a9)
	ba = base.I32_div_u_s(cc-aa+65536, ce)
	*(*uint16)(unsafe.Add(a, uint32(n+2))) = uint16(ba)
	eN = ba*ce + aa
	if uint32(aa) < uint32(eN) {
		goto bX
	}
bY:
	ch = n + 36
	eS = 40
	*(*int32)(unsafe.Add(a, uint32(ch))) = C + eS
	eT = C + 44
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(n+eS))) = eU
	eV = 4
	*(*uint16)(unsafe.Add(a, uint32(n+eV))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(eU))) = ch
	eW = C + eV
	iK = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = iK + eX
	*(*int32)(unsafe.Add(a, uint32(eT))) = ch
	eY = C - -64
	iL = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = iL + eX
	eZ = C + 68
	iM = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = iM + ba&65535
	e0 = C + 36
	iN = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = iN
	*(*int32)(unsafe.Add(a, uint32(e0))) = n
	e1 = Z + 456
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	e3 = e2 - iO
	if uint32(e3) <= uint32(e2) {
		goto bZ
	}
	e4 = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(e1))) = e4
	cj = 1
	goto e
bW:
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	a9 = iE
	aa = eJ
	goto q
bX:
	cf = aa
	cg = 0
	J = cf
	eO = cg
b1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(J&-65536)))
	eP = J & 65535
	iG = base.I32_div_u_s(eP, int32(320))
	eQ = iF + iG<<2 + 2516
	iH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	iI = base.I32_div_u_s(eP, int32(20))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = iH & int32(int64(int32(3)<<(uint(iI<<1)%32))^int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = eO
	iJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = iJ & -33
	eR = J + ce
	if uint32(eR) < uint32(eN) {
		cf = eR
		cg = J
		J = cf
		eO = cg
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(n+32))) = J
	goto bY
bZ:
	e4 = e3
	goto b0
aI:
	if bb == 0 {
		ct = d
		cu = e
		cv = bb
		cw = a8
		cx = b
		cy = P
		cz = z
		cA = f
		goto aR
	}
	e5 = b + 36
	i0 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = e5
	e7 = i0
	goto aJ
aK:
	aF = 0
	e8 = 4
	*(*uint16)(unsafe.Add(a, uint32(k+e8))) = uint16(aF)
	ag = k + 32
	K = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF
	e9 = e<<3 + L
	fa = 8
	*(*int32)(unsafe.Add(a, uint32(e9+fa))) = k
	ah = e9 + e8
	*(*int32)(unsafe.Add(a, uint32(ah))) = K
	i2 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if i3&fa != 0 {
		goto b2
	}
	if K == 0 {
		ai = d
		aj = ah
		T = aF
		ak = k
		al = K
		am = ag
		an = D
		ao = f
		goto c
	}
	fb = d
b3:
	i4 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = i4
	fc = fb
	fd = ah
	fe = K
	ff = K
	fg = ag
	goto aL
b2:
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 499 < uint32(aG) {
		ai = aG
		aj = ah
		T = aF
		ak = k
		al = K
		am = ag
		an = D
		ao = f
		goto c
	}
	if K == 0 {
		ai = aG
		aj = ah
		T = aF
		ak = k
		al = K
		am = ag
		an = D
		ao = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
	fb = aG
	goto b3
aM:
	if aH == 0 {
		goto b4
	}
b5:
	if T == 0 {
		fj = ai
		fk = aj
		fl = T
		fm = ak
		fn = al
		fo = am
		fp = an
		fq = ao
		goto aV
	}
	m.G0 = U + 16
	m.StepsLeft = c
	return T
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = h
	fh = *(*int32)(unsafe.Add(a, _consts[12]))
	ck = fh + 36
	i6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	fi = i6 - 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fi
	*(*int32)(unsafe.Add(a, uint32(U+12))) = fi
	i7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if i7 == 0 {
		goto b6
	}
b7:
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(fh+32))) = 0
	goto b7
aO:
	m.StepsLeft = c - 1
	Fn1035(m, 16883745, 0)
	a = m.M
	c = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		o = cl
		p = cm
		q = cn
		r = co
		s = cp
		t = cq
		u = cr
		v = h
		w = cs
		x = 11
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	m.StepsLeft = c - 1
	Fn1035(m, 16883662, 0)
	a = m.M
	c = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		o = ct
		p = cu
		q = cv
		r = cw
		s = cx
		t = cy
		u = cz
		v = h
		w = cA
		x = 12
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = c - 1
	Fn1434(m)
	a = m.M
	c = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		o = fj
		p = fk
		q = fl
		r = fm
		s = fn
		t = fo
		u = fp
		v = h
		w = fq
		x = 13
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d5, d6, d7, d8, d9, f, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, eq, er, es, b, e, bX, aZ, bY, bZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, et, eu, ev int32
	var ew, ex, ey, ez, R, eA, eB, b0, b1, b2, eC, b3, d, af, eD, b4 int32
	var eE, ag, eF, ah, bd, b5, be, bf, eG, b6, eH, eI, eJ, eK, eL, b7 int32
	var eM, k, eN, eO, eP, eQ, eR, eS, eT, b8, eU, b9, eV, eW, ca, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, cb, e8, e9, fa, ai, fb int32
	var bg, fc, fd, cc, cd, aj, ak, fe, ce, cf, cg, D, E, F, G, H int32
	var I, J, K, ch, S, T, al, U, u, s, t, v, ff, i, fg, ci int32
	var fh, fi, cj, am, r, L, ck, cl, V, fj, cm, bh, an, cn, co, bi int32
	var fk, fl, fm, bj, cp, cq, cr, cs, fn, fo, fp, bk, fq, bl, ct, cu int32
	var W, fr, X, bm, bn, bo, bp, cv, cw, cx, cy, ao, l, j, n, o int32
	var p, fs, cz, bq, cA, cB, cC, cD, cE, cF, br, cG, cH, cI, cJ, ap int32
	var Y, cK, ft, fu, fv, fw, cL, fx, fy, fz, w, fA, Z, cM, fB, cN int32
	var cO, cP, bs, cQ, fC, cR, fD, cS, cT, fE, cU, cV, cW, cX, cY, fF int32
	var aa, fG, cZ, fH, fI, fJ, fK, fL, fM, c0, bt, bu, fN, fO, fP, c1 int32
	var c2, fQ, c3, bv, fR, c4, c5, c6, aq, bw, N, ab, bx, O, c7, fS int32
	var fT, fU, fV, fW, c8, by, ar, c9, bz, bA, fX, ac, da, fY, db, fZ int32
	var dc, f0, dd, f1, f2, f3, de, df, bB, dg, f4, f5, dh, di, bC, dj int32
	var f6, f7, dk, dl, dm, bD, dn, f8, f9, do, dp, bE, dq, ga, gb, bF int32
	var dr, bG, ds, dt, gc, du, dv, dw, gd, as, bH, ge, ad, P, gf, dx int32
	var gg, dy, at, bI, bJ, gh, gi, au, av, aw, gj, bK, gk, dz, dA, dB int32
	var x, y, z, A, B, C, gl, gm, ax, gn, ay, ae, bL, gp, dC, bM int32
	var gq, gr, gs, gt, gu, gv, dD, gw, q, gx, gy, gz, gA, gB, gC, gD int32
	var dE, gE, dF, gF, gG, dG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, dH, gS, gT, gU, az, gV, dI, gW, bN, gX, dJ, dK, gY, dL, gZ int32
	var bO, g0, dM, aA, g1, g2, dN, dO, g3, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, g4, g5, g6, g7, g8, g9 int32
	var g, ha, hb, hc int32
	var hd, aS, aT, bP, bQ, dP, Q, he, dQ, hf, dR, dS, dT, bR, dU, dV float64
	var dW, hg, aU, hh, bS, dX, aV float64
	var hi, bT, hj, bU, dY, dZ, d0, aW, hk, aX, d1, hl, bV, hm, bW, d2 int64
	var d3, d4, aY, hn int64
	h = 0
	d5 = m.G1
	if d5 == 2 {
		goto q
	}
	b = l0
	e = l1
	bX = h
	aZ = h
	bY = h
	bZ = h
	a0 = h
	a1 = h
	a2 = h
	a3 = h
	a4 = h
	a5 = h
	a6 = h
	a7 = h
	a8 = h
	a9 = h
	ba = h
	bb = h
	bc = h
	aS = float64(0)
r:
	et = m.G1
	if et == 2 {
		goto s
	}
	R = h
t:
	eA = m.G1
	if eA == 0 {
		goto u
	}
	b3 = bX
	d = bY
	af = bZ
v:
	eD = m.G1
	if eD == 0 {
		goto w
	}
	ag = b3
x:
	eF = m.G1
	if eF == 0 {
		goto y
	}
	be = ag
	bf = aZ
	bP = aS
z:
	eG = m.G1
	b6 = 0
	if base.B2i32(eG == b6)|base.B2i32(R == b6) != 0 {
		goto A
	}
	bg = be
B:
	fc = m.G1
	if fc == 0 {
		goto C
	}
	cd = bg
	dP = bP
D:
	aj = cd
	ak = bf
	Q = dP
f:
	fe = m.G1
	if fe == 0 {
		goto E
	}
	cf = a0
	cg = a1
	D = a2
	E = a3
	F = a4
	G = a5
	H = a6
	I = a7
	J = a8
	K = a9
	ch = ba
	S = bb
	T = bc
F:
	al = aj
	U = ak
	u = af
	s = cf
	t = cg
	v = ch
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ff = m.G1
	if ff == 0 {
		goto G
	}
	i = al
H:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(R == 1) != 0 {
		goto I
	}
J:
	fi = m.G1
	if fi == 0 {
		goto K
	}
	cv = i
	cw = U
	cx = u
	cy = v
L:
	ao = cv
	l = cw
	j = cx
	n = s
	o = t
	p = cy
h:
	fs = m.G1
	if fs == 0 {
		goto M
	}
	as = ao
	bH = l
N:
	ge = m.G1
	if ge == 0 {
		goto O
	}
	at = as
	bI = bH
	bJ = j
P:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(R == 2) != 0 {
		goto Q
	}
R:
	au = at
	av = bI
	aw = bJ
i:
	gj = m.G1
	if gj == 0 {
		goto S
	}
	dA = au
	dB = av
T:
	x = dA
	y = dB
	z = aw
	A = n
	B = o
	C = p
a:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	ax = x
V:
	gn = m.G1
	if gn == 0 {
		goto W
	}
	ae = ax
	bL = y
	dW = Q
X:
	gp = m.G1
	if gp == 0 {
		goto Y
	}
	bM = bL
	aU = dW
Z:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(R == 3) != 0 {
		goto aa
	}
	dI = bM
ab:
	gW = m.G1
	if gW == 0 {
		goto ac
	}
	dJ = ae
ad:
	dK = dJ
ae:
	gY = m.G1
	if gY == 0 {
		goto af
	}
	dM = dK
ag:
	aA = dM
j:
	g1 = m.G1
	if g1 != 0 {
		goto ah
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e+36)))
	dN = base.B2i32(g2 != 0)
ai:
	dO = dN
aj:
	g3 = m.G1
	if g3 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 84
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hd = *(*float64)(unsafe.Add(a, uint32(f)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+52))
	el = *(*int32)(unsafe.Add(a, uint32(f)+56))
	em = *(*int32)(unsafe.Add(a, uint32(f)+60))
	en = *(*int32)(unsafe.Add(a, uint32(f)+64))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+72))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+76))
	er = *(*int32)(unsafe.Add(a, uint32(f)+80))
	es = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ea
	e = es
	bX = eb
	aZ = ec
	bY = ed
	bZ = ee
	a0 = ef
	a1 = eg
	a2 = eh
	a3 = ei
	a4 = ej
	a5 = ek
	a6 = el
	a7 = em
	a8 = en
	a9 = eo
	ba = ep
	bb = eq
	bc = er
	aS = hd
	goto r
c:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = aR
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(g)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = aQ
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 84
	m.StepsLeft = c
	return 0
s:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	R = ez
	goto t
u:
	eB = m.G0
	b0 = 48
	b1 = eB - b0
	m.G0 = b1
	b2 = e + b0
	eC = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b2
	d = b1
	af = eC
	goto v
w:
	b4 = 0
	if af == b4 {
		dO = b4
		goto aj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b+472)))
	ag = base.B2i32(eE == 0)
	goto x
y:
	if ag != 0 {
		aj = ag
		ak = aZ
		Q = aS
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+484)))
	bd = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ah
		ak = bd
		Q = aS
		goto f
	}
	aT = *(*float64)(unsafe.Add(a, uint32(ah+8)))
	b5 = base.B2i32(base.F64_gt(aT, float64(0)) == 0)
	if base.F64_gt(aT, float64(0)) == 0 {
		aj = b5
		ak = bd
		Q = aT
		goto f
	}
	be = b5
	bf = bd
	bP = aT
	goto z
A:
	eH = m.G1
	if eH == 2 {
		goto al
	}
	k = d
	bT = 0
am:
	eN = m.G1
	if eN == 2 {
		goto an
	}
	b8 = 0
ao:
	eU = m.G1
	if eU != 0 {
		goto ap
	}
	b9 = 0
aq:
	eV = m.G1
	if eV == 0 {
		goto ar
	}
as:
	eW = m.G1
	ca = 0
	if base.B2i32(eW == ca)|base.B2i32(b8 == ca) != 0 {
		goto at
	}
	bU = bT
au:
	eY = m.G1
	if eY == 0 {
		goto av
	}
aw:
	e0 = m.G1
	if e0 == 0 {
		goto ax
	}
ay:
	e1 = m.G1
	if e1 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fb = m.G1
	if fb == 1 {
		aB = be
		aC = bf
		aD = af
		aE = a0
		aF = a1
		aG = a2
		aH = a3
		aI = a4
		aJ = a5
		aK = a6
		aL = a7
		aM = a8
		aN = a9
		aO = ba
		aP = bb
		aQ = bc
		aV = bP
		aR = 0
		goto c
	}
	bg = ai
	goto B
al:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 12
	eL = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(b7)))
	hi = *(*int64)(unsafe.Add(a, uint32(b7)+4))
	k = eM
	bT = hi
	goto am
aA:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = k
	*(*int64)(unsafe.Add(a, uint32(cb)+4)) = bT
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 12
	ai = 0
	goto d
an:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	b8 = eT
	goto ao
ap:
	b9 = 1
	goto aq
ar:
	switch b9 {
	case 0:
	case 1:
		goto aw
	default:
		goto ay
	}
	goto as
at:
	m.StepsLeft = c - 1
	hj = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto aA
	}
	bU = hj
	goto au
av:
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dY
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dY
	dZ = 1000000000
	d0 = base.I64_div_u_s(bU, dZ)
	*(*int64)(unsafe.Add(a, uint32(k))) = d0
	eZ = base.I32_div_u_s(base.I32_wrap_i64(bU-d0*dZ), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(eZ)
	ai = 0
	goto d
ax:
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	ai = 0
	goto d
az:
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
	ai = -1
	goto d
C:
	if bg != 0 {
		goto aB
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hk = *(*int64)(unsafe.Add(a, uint32(d)))
	bQ = base.F64_add(base.F64_mul(base.F64_convert_i32_s(fd*1000), float64(1e-09)), base.F64_convert_i64_s(hk))
aC:
	cc = b + 520
	*(*float64)(unsafe.Add(a, uint32(cc))) = bQ
	cd = cc
	dP = bQ
	goto D
aB:
	bQ = float64(0)
	goto aC
E:
	ce = 0
	cf = 3
	cg = ce
	D = b + 452
	E = b + 396
	F = e - -64
	G = e + 68
	H = b + 392
	I = e + 32
	J = e + 60
	K = b + 1144
	ch = ce
	S = e + 40
	T = e + 48
	goto F
G:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	i = u
	goto H
I:
	m.StepsLeft = c - 1
	Fn1602(m, b, e, d)
	a = m.M
	c = m.StepsLeft
	ci = 1
	fh = m.G1
	if fh == ci {
		aB = i
		aC = U
		aD = u
		aE = s
		aF = t
		aG = D
		aH = E
		aI = F
		aJ = G
		aK = H
		aL = I
		aM = J
		aN = K
		aO = v
		aP = S
		aQ = T
		aV = Q
		aR = ci
		goto c
	}
	goto J
K:
	cj = 36
	am = *(*int32)(unsafe.Add(a, uint32(i+cj)))
	r = am - cj
	if am != S {
		goto aD
	}
	L = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(T))) = L
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = ck + cl
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if V != fj {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)))
	if cm == 0 {
		goto k
	}
	if s <= 0 {
		goto k
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	an = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cm - an
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bh
	*(*int64)(unsafe.Add(a, uint32(i+28))) = 0
	cn = 4
	*(*uint16)(unsafe.Add(a, uint32(i+cn))) = uint16(bh)
	co = *(*int32)(unsafe.Add(a, uint32(i+40)))
	*(*int32)(unsafe.Add(a, uint32(am+cn))) = co
	*(*int32)(unsafe.Add(a, uint32(co))) = am
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(i+20))) = bi
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = fk - an
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = fl - V
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	bj = fm + an
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	cp = s - an
	if L != 0 {
		al = bj
		U = bi
		u = r
		s = cp
		goto g
	}
	ao = bj
	l = bi
	j = r
	n = cp
	o = t
	p = v
	goto h
aD:
	L = r
	goto aE
k:
	cq = 0
	cr = base.B2i32(V <= cq)
	if cr == cq {
		goto aF
	}
	cu = i + 20
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	bn = cu
	bo = cr
	bp = v
aG:
	if L != 0 {
		al = bn
		U = bo
		u = r
		v = bp
		goto g
	}
	cv = bn
	cw = bo
	cx = r
	cy = bp
	goto L
aH:
	W = e + 36
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = fr
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	X = V + v
	bm = base.B2i32(X <= 2048)
	if X <= 2048 {
		bn = bm
		bo = W
		bp = X
		goto aG
	}
	if L != 0 {
		x = bm
		y = W
		z = r
		A = s
		B = t
		C = X
		goto a
	}
	ao = bm
	l = W
	j = r
	n = s
	o = t
	p = X
	goto h
aF:
	cs = e + 28
	fn = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cl + fn
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ck + fo
	if 1023 < t {
		goto aH
	}
	fp = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = fp
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	bl = bk + fq
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	ct = V + t
	if L != 0 {
		al = bl
		U = bk
		u = r
		t = ct
		goto g
	}
	ao = bl
	l = bk
	j = r
	n = s
	o = ct
	p = v
	goto h
M:
	cz = 32
	bq = *(*int32)(unsafe.Add(a, uint32(e+cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(e+28)))
	cB = bq + cA
	he = *(*float64)(unsafe.Add(a, _consts[41]))
	cC = *(*int32)(unsafe.Add(a, uint32(e+68)))
	cD = base.I32_div_s(e-b-cz, int32(18))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[36])))
	if uint32(cE) < uint32(cC) {
		goto aI
	}
	cF = cE
aJ:
	br = base.I32_trunc_sat_f64_u(base.F64_mul(he, base.F64_convert_i32_u(cF)))
	if uint32(br) <= uint32(cB) {
		goto b
	}
	if uint32(cA) <= uint32(bq) {
		goto aK
	}
	cG = 0
aL:
	if cG != 0 {
		goto b
	}
	cH = b + 396
	cI = b + 392
	cJ = e + 36
	ap = cB
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(cH)))
	if Y != 0 {
		goto aN
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if fx&4 != 0 {
		goto aO
	}
aP:
	w = *(*int32)(unsafe.Add(a, uint32(e+68)))
	dQ = *(*float64)(unsafe.Add(a, _consts[37]))
	if base.F64_eq(dQ, float64(0)) != 0 {
		goto aQ
	}
	if w == 0 {
		goto aR
	}
	dR = *(*float64)(unsafe.Add(a, _consts[38]))
	dS = base.F64_convert_i32_u(w)
	dT = base.F64_div(base.F64_convert_i32_u(w-ap), base.F64_mul(base.F64_sub(float64(1), dQ), dS))
	if base.F64_lt(dR, dT) != 0 {
		goto aS
	}
	bR = dT
aT:
	if base.F64_lt(bR, float64(1)) != 0 {
		goto aU
	}
	dU = bR
aV:
	Z = base.I32_trunc_sat_f64_u(base.F64_mul(dU, dS))
l:
	cM = b + 456
	fB = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	cO = cN + w
	if uint32(Z) < uint32(cO) {
		goto aW
	}
	cP = cO
aX:
	if cN != 0 {
		goto aY
	}
	bs = Z
aZ:
	if bs == w {
		goto a0
	}
	cQ = bs - w
a1:
	*(*int32)(unsafe.Add(a, uint32(cM))) = fB + cQ
a2:
	cU = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if cU != 0 {
		x = cU
		y = l
		z = j
		A = n
		B = o
		C = p
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if cV != 0 {
		x = cV
		y = l
		z = j
		A = n
		B = o
		C = p
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+224)))
	if cW != 0 {
		x = cW
		y = l
		z = j
		A = n
		B = o
		C = p
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b+296)))
	if cX != 0 {
		x = cX
		y = l
		z = j
		A = n
		B = o
		C = p
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+368)))
	if cY != 0 {
		x = cY
		y = l
		z = j
		A = n
		B = o
		C = p
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+472)))
	if fF == 0 {
		bt = l
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+484)))
	fG = base.B2i32(aa == 0)
	if aa == 0 {
		bt = fG
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+532)))
	*(*int32)(unsafe.Add(a, uint32(aa+32))) = cZ * 65520
	*(*int32)(unsafe.Add(a, uint32(aa+24))) = cZ * 3276
	fH = *(*int32)(unsafe.Add(a, uint32(b+528)))
	fI = *(*int32)(unsafe.Add(a, uint32(b+340)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b+268)))
	fK = *(*int32)(unsafe.Add(a, uint32(b+196)))
	fL = *(*int32)(unsafe.Add(a, uint32(b+52)))
	fM = *(*int32)(unsafe.Add(a, uint32(b+124)))
	c0 = (fH - (fI + (fJ + (fK + (fL + fM))))) * 20
	*(*int32)(unsafe.Add(a, uint32(aa+28))) = c0
	bt = c0
m:
	bu = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b+456)))
	fO = base.I32_div_u_s(fN+3275, int32(3276))
	fP = *(*int32)(unsafe.Add(a, uint32(b+396)))
	if fP == bu {
		goto n
	}
	c1 = fO << 2
	c2 = b + 392
	fQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(fQ) <= uint32(c1) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c2))) = 0
	c3 = b + 432
	bv = *(*int32)(unsafe.Add(a, uint32(c3)))
	fR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fR != 0 {
		goto a3
	}
	ac = bv
	da = 0
a4:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	db = fY + da
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	fZ = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	dc = 24
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+dc)))
	dd = 4
	*(*int32)(unsafe.Add(a, uint32(b+444))) = f0 + dd
	f1 = *(*int32)(unsafe.Add(a, uint32(ac+db<<2+dd)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+dc)))
	*(*int32)(unsafe.Add(a, uint32(b+448))) = f2 + 65536
n:
	*(*int64)(unsafe.Add(a, uint32(b+60))) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(b+608)))
	if f3 != 0 {
		goto a5
	}
	de = b + 68
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df != 0 {
		goto a6
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(de))) = f5
a7:
	*(*int64)(unsafe.Add(a, uint32(b+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = 0
	dh = b + 140
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di != 0 {
		goto a8
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+164)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = f7
a9:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b+1144))) = dk
	*(*int32)(unsafe.Add(a, uint32(b+164))) = dk
	*(*int64)(unsafe.Add(a, uint32(b+204))) = 0
	dl = b + 212
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm != 0 {
		goto ba
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b+236)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = f9
bb:
	*(*int64)(unsafe.Add(a, uint32(b+276))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+236))) = 0
	do = b + 284
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if dp != 0 {
		goto bc
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b+308)))
	*(*int32)(unsafe.Add(a, uint32(do))) = gb
bd:
	*(*int64)(unsafe.Add(a, uint32(b+348))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+308))) = 0
	bF = b + 356
	dr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dr != 0 {
		goto be
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b+380)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = gc
	du = bF
bf:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b+1144))) = dv
	*(*int32)(unsafe.Add(a, uint32(b+380))) = dv
	dw = du
bg:
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	as = base.B2i32(gd&1 == 0)
	bH = dw
	goto N
b:
	goto a2
aI:
	cF = cC
	goto aJ
aK:
	cG = bq
	goto aL
aN:
	cK = Y + 20
	ft = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fu - 1
	m.StepsLeft = c - 1
	Fn1592(m, e, Y)
	a = m.M
	c = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = fv
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Y
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(Y+4))))
	cL = ap + fw
	if uint32(cL) < uint32(br) {
		ap = cL
		goto aM
	}
	goto b
bh:
	fC = *(*int32)(unsafe.Add(a, uint32(b+456)))
	if uint32(br-ap) <= uint32(fC) {
		goto b
	}
	cR = b + 608
	fD = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fD | cS
	cT = e + 8
	fE = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = fE + cS
	goto b
aO:
	fy = *(*int32)(unsafe.Add(a, uint32(b+536)))
	fz = *(*int32)(unsafe.Add(a, uint32(b+612)))
	if 2 < uint32(fy-fz) {
		goto bh
	}
	goto aP
aQ:
	hf = *(*float64)(unsafe.Add(a, _consts[38]))
	Z = base.I32_trunc_sat_f64_u(base.F64_mul(hf, base.F64_convert_i32_u(w)))
	goto l
aR:
	fA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[36])))
	Z = fA
	goto l
aS:
	bR = dR
	goto aT
aU:
	dU = float64(1.1)
	goto aV
aW:
	cP = Z
	goto aX
aY:
	bs = cP
	goto aZ
a0:
	cQ = 1
	goto a1
a3:
	c4 = b + 440
	c5 = b + 396
	c6 = b + 392
	aq = bv
	bw = 8
	N = c1
	ab = bu
	bx = bu
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aq+bw)))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(O+2))))
	if c7 != 0 {
		goto o
	}
	if N != 0 {
		goto o
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = fS + 1
	fT = *(*int32)(unsafe.Add(a, uint32(O+24)))
	m.StepsLeft = c - 1
	Fn6053(m, fT)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6053(m, O)
	a = m.M
	c = m.StepsLeft
	fU = *(*int32)(unsafe.Add(a, uint32(c3)))
	ar = fU
	c9 = 0
	bz = ab
bj:
	bA = bx + 1
	fX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(bA) < uint32(fX) {
		aq = ar
		bw = bw + 4
		N = c9
		ab = bz
		bx = bA
		goto bi
	}
	ac = ar
	da = bz - bA
	goto a4
o:
	if c7 != 0 {
		by = N
		goto p
	}
	if N == 0 {
		by = N
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(O+20))) = fV
	*(*int32)(unsafe.Add(a, uint32(c5))) = O
	fW = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(c6))) = fW + c8
	by = N - c8
p:
	if ab != bx {
		goto bk
	}
bl:
	ar = aq
	c9 = by
	bz = ab + 1
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aq+8+ab<<2))) = O
	goto bl
a5:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b+348))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+276))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+204))) = aX
	*(*int64)(unsafe.Add(a, uint32(b+132))) = aX
	dw = bt
	goto bg
a6:
	bB = df
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	if dg != 0 {
		bB = dg
		goto bm
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b+92)))
	*(*int32)(unsafe.Add(a, uint32(bB+20))) = f4
	goto a7
a8:
	bC = di
bn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	if dj != 0 {
		bC = dj
		goto bn
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+164)))
	*(*int32)(unsafe.Add(a, uint32(bC+20))) = f6
	goto a9
ba:
	bD = dm
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bD+20)))
	if dn != 0 {
		bD = dn
		goto bo
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b+236)))
	*(*int32)(unsafe.Add(a, uint32(bD+20))) = f8
	goto bb
bc:
	bE = dp
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	if dq != 0 {
		bE = dq
		goto bp
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b+308)))
	*(*int32)(unsafe.Add(a, uint32(bE+20))) = ga
	goto bd
be:
	bG = dr
bq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bG+20)))
	if ds != 0 {
		bG = ds
		goto bq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b+380)))
	*(*int32)(unsafe.Add(a, uint32(bG+20))) = dt
	du = dt
	goto bf
O:
	if as != 0 {
		au = as
		av = bH
		aw = j
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	P = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if P == 0 {
		au = ad
		av = P
		aw = j
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	dx = *(*int32)(unsafe.Add(a, uint32(gf+12)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dx+15))))
	if gg&1 == 0 {
		au = ad
		av = P
		aw = j
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(P+12)))
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = 16777216
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	at = dx + 8
	bI = P
	bJ = dy
	goto P
Q:
	m.StepsLeft = c - 1
	Fn5351(m, d, at, 0)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		aB = at
		aC = bI
		aD = bJ
		aE = n
		aF = o
		aG = D
		aH = E
		aI = F
		aJ = G
		aK = H
		aL = I
		aM = J
		aN = K
		aO = p
		aP = S
		aQ = T
		aV = Q
		aR = 2
		goto c
	}
	goto R
S:
	bK = b + 12
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	dz = gk & 65532
	*(*uint16)(unsafe.Add(a, uint32(bK))) = uint16(dz)
	dA = bK
	dB = dz
	goto T
U:
	gm = *(*int32)(unsafe.Add(a, uint32(b+472)))
	ax = base.B2i32(gm == 0)
	goto V
W:
	if ax != 0 {
		aA = ax
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+484)))
	if ay == 0 {
		aA = ay
		goto j
	}
	dV = *(*float64)(unsafe.Add(a, uint32(ay+8)))
	ae = ay
	bL = base.B2i32(base.F64_gt(dV, float64(0)) == 0)
	dW = dV
	goto X
Y:
	if bL != 0 {
		dK = ae
		goto ae
	}
	dC = b + 520
	hg = *(*float64)(unsafe.Add(a, uint32(dC)))
	bM = dC
	aU = hg
	goto Z
aa:
	gr = m.G1
	if gr == 2 {
		goto br
	}
	q = d
	bV = 0
bs:
	gx = m.G1
	if gx == 2 {
		goto bt
	}
	dE = 0
bu:
	gE = m.G1
	if gE != 0 {
		goto bv
	}
	dF = 0
bw:
	gF = m.G1
	if gF == 0 {
		goto bx
	}
by:
	gG = m.G1
	dG = 0
	if base.B2i32(gG == dG)|base.B2i32(dE == dG) != 0 {
		goto bz
	}
	bW = bV
bA:
	gI = m.G1
	if gI == 0 {
		goto bB
	}
bC:
	gK = m.G1
	if gK == 0 {
		goto bD
	}
bE:
	gL = m.G1
	if gL == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gV = m.G1
	if gV == 1 {
		aB = ae
		aC = bM
		aD = z
		aE = A
		aF = B
		aG = D
		aH = E
		aI = F
		aJ = G
		aK = H
		aL = I
		aM = J
		aN = K
		aO = C
		aP = S
		aQ = T
		aV = aU
		aR = 3
		goto c
	}
	dI = az
	goto ab
br:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(dD)))
	hl = *(*int64)(unsafe.Add(a, uint32(dD)+4))
	q = gw
	bV = hl
	goto bs
bG:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = q
	*(*int64)(unsafe.Add(a, uint32(dH)+4)) = bV
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	az = 0
	goto e
bt:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	dE = gD
	goto bu
bv:
	dF = 1
	goto bw
bx:
	switch dF {
	case 0:
	case 1:
		goto bC
	default:
		goto bE
	}
	goto by
bz:
	m.StepsLeft = c - 1
	hm = Fn5873(m)
	a = m.M
	c = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bG
	}
	bW = hm
	goto bA
bB:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d2
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d2
	d3 = 1000000000
	d4 = base.I64_div_u_s(bW, d3)
	*(*int64)(unsafe.Add(a, uint32(q))) = d4
	gJ = base.I32_div_u_s(base.I32_wrap_i64(bW-d4*d3), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(gJ)
	az = 0
	goto e
bD:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aY
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(q))) = aY
	az = 0
	goto e
bF:
	*(*int32)(unsafe.Add(a, _consts[40])) = 28
	az = -1
	goto e
ac:
	bN = ae + 8
	hh = *(*float64)(unsafe.Add(a, uint32(bN)))
	if dI != 0 {
		goto bH
	}
	gX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hn = *(*int64)(unsafe.Add(a, uint32(d)))
	bS = base.F64_add(base.F64_mul(base.F64_convert_i32_s(gX*1000), float64(1e-09)), base.F64_convert_i64_s(hn))
bI:
	if base.F64_lt(aU, bS) != 0 {
		goto bJ
	}
	dX = float64(0)
bK:
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_add(hh, dX)
	dJ = bN
	goto ad
bH:
	bS = float64(0)
	goto bI
bJ:
	dX = base.F64_sub(bS, aU)
	goto bK
af:
	dL = *(*int32)(unsafe.Add(a, uint32(b+460)))
	gZ = base.B2i32(dL == 0)
	if dL == 0 {
		aA = gZ
		goto j
	}
	bO = b + 476
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = g0 | 16384
	dM = bO
	goto ag
ah:
	dN = aA
	goto ai
ak:
	m.G0 = d + 48
	m.StepsLeft = c
	return dO
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, i4, i5, i6, i7, i8, I, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var fi, r, ao, p, aC, fj, N, Y, C, ji, jj, jk, jl, jm, jn, jo int32
	var d, jp, jq, cV, a9, q, jr, js, fk, jt, ju, fl, c, jv, ba, jw int32
	var aD, jx, fm, jy, bb, jz, jA, jB, jC, jD, bc, jE, jF, jG, jH, bd int32
	var cW, fn, fo, jI, jJ, jK, jL, jM, jN, jO, fp, jP, jQ, jR, cX, cY int32
	var jS, fq, jT, jU, fr, jV, jW, jX, jY, jZ, j0, j1, be, j2, j3, j4 int32
	var fs, ft, j5, bf, j6, fu, j7, bg, j8, cZ, j9, ka, kb, kc, kd, fv int32
	var ke, kf, bh, fw, kg, kh, ki, kj, kk, kl, km, fx, kn, fy, Z, fz int32
	var ko, kp, kq, fA, kr, ks, c0, kt, fB, ku, kv, kw, kx, ky, kz, kA int32
	var fC, kB, kC, kD, fD, kE, aE, kF, aF, kG, kH, kI, kJ, kK, aG, kL int32
	var kM, kN, kO, kP, t, fE, fF, c1, c2, kQ, kR, kS, kT, kU, kV, kW int32
	var bi, kX, fG, bj, bk, kY, fH, kZ, fI, k0, k1, D, k2, bl, c3, bm int32
	var bn, k3, fJ, fK, bo, bp, k4, fL, k5, k6, fM, k7, fN, c4, k8, k9 int32
	var fO, la, fP, fQ, c5, c6, lb, lc, ld, le, fR, aa, lf, c7, c8, c9 int32
	var da, db, lg, lh, li, lj, lk, ll, aH, lm, ln, lo, lp, lq, fS, bq int32
	var lr, ls, br, O, aI, lt, bs, lu, lv, lw, lx, ly, dc, lz, lA, lB int32
	var P, fT, fU, lC, lD, lE, lF, lG, lH, lI, fV, lJ, fW, bt, dd, fX int32
	var lK, fY, fZ, de, bu, lL, f0, df, lM, f1, lN, lO, dg, lP, lQ, lR int32
	var lS, f2, f3, dh, f4, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, di int32
	var l8, l9, ma, bv, mb, aJ, mc, dj, md, bw, me, mf, aK, ab, o, n int32
	var mg, dk, mh, mi, mj, mk, ml, bx, mm, mn, mo, mp, ap, by, f5, f6 int32
	var mq, mr, ms, mt, mu, mv, mw, dl, mx, my, f7, aL, ac, mz, mA, f8 int32
	var mB, mC, f9, bz, mD, ga, mE, mF, dm, dn, mG, gb, mH, mI, gc, gd int32
	var ge, gf, mJ, mK, mL, mM, mN, mO, bA, mP, mQ, mR, gg, mS, gh, mT int32
	var mU, gi, aM, bB, aN, u, mV, gj, do, mW, aO, mX, mY, mZ, m0, m1 int32
	var aP, m2, m3, m4, m5, m6, v, gk, gl, dp, dq, m7, m8, m9, na, nb int32
	var nc, nd, bC, ne, gm, bD, bE, nf, gn, ng, gp, nh, ni, E, nj, bF int32
	var dr, bG, bH, nk, gq, gr, bI, bJ, nl, gs, nm, nn, gt, no, gu, ds int32
	var np, nq, gv, nr, gw, gx, dt, du, ns, nt, nu, nv, gy, ad, nw, dv int32
	var dw, dx, dy, dz, nx, ny, nz, nA, nB, nC, aQ, nD, nE, nF, nG, dA int32
	var nH, aq, nI, gz, gA, dB, ae, nJ, nK, nL, gB, nM, w, nN, gC, gD int32
	var bK, nO, aR, nP, nQ, nR, nS, nT, aS, nU, nV, nW, nX, nY, x, gE int32
	var gF, dC, dD, nZ, n0, n1, n2, n3, n4, n5, bL, n6, gG, bM, bN, n7 int32
	var gH, n8, gI, n9, oa, F, ob, bO, dE, bP, bQ, oc, gJ, gK, bR, bS int32
	var od, gL, oe, of, gM, og, gN, dF, oh, oi, gO, oj, gP, gQ, dG, dH int32
	var ok, ol, om, on, gR, af, oo, dI, dJ, dK, dL, dM, op, oq, or, os int32
	var ot, ou, aT, ov, ow, ox, oy, oz, oA, oB, gS, dN, oC, bT, oD, oE int32
	var oF, oG, oH, dO, oI, oJ, oK, Q, gT, gU, oL, oM, oN, oO, oP, oQ int32
	var oR, gV, oS, gW, bU, dP, gX, oT, gY, gZ, dQ, bV, oU, g0, dR, oV int32
	var g1, oW, oX, dS, oY, oZ, o0, o1, g2, g3, dT, g4, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, pb, dU, pc, pd, pe, bW, pf, bX, pg, g5, bY int32
	var ph, pi, pj, g6, pk, bZ, s, pl, g7, pm, pn, b0, dV, g8, g9, b1 int32
	var ar, po, pp, pq, dW, pr, ha, ps, ag, dX, dY, pt, pu, pv, aU, pw int32
	var R, px, b2, py, pz, pA, hb, hc, aV, pB, pC, aW, pD, hd, pE, b3 int32
	var pF, pG, pH, pI, pJ, b4, pK, pL, pM, pN, b5, dZ, he, hf, pO, pP int32
	var pQ, pR, pS, pT, pU, hg, pV, pW, pX, d0, d1, pY, hh, pZ, p0, hi int32
	var p1, p2, p3, p4, p5, p6, p7, b6, p8, p9, qa, hj, qb, b7, qc, hk int32
	var qd, aX, qe, d2, qf, qg, qh, qi, qj, hl, qk, ql, b8, hm, qm, qn int32
	var qo, qp, qq, qr, qs, hn, qt, ho, ah, hp, qu, qv, qw, hq, qx, qy int32
	var d3, qz, hr, qA, qB, qC, qD, qE, qF, qG, hs, qH, qI, qJ, ht, qK int32
	var aY, qL, aZ, qM, qN, qO, qP, qQ, a0, qR, qS, qT, qU, qV, y, hu int32
	var hv, d4, d5, qW, qX, qY, qZ, q0, q1, q2, b9, q3, hw, ca, cb, q4 int32
	var hx, q5, hy, q6, q7, G, q8, cc, d6, cd, ce, q9, hz, hA, cf, cg int32
	var ra, hB, rb, rc, hC, rd, hD, d7, re, rf, hE, rg, hF, hG, d8, d9 int32
	var rh, ri, rj, rk, hH, ai, rl, ea, eb, ec, ed, ee, rm, rn, ro, rp int32
	var rq, rr, a1, rs, rt, ru, rv, rw, hI, ch, hJ, S, ci, ef, rx, cj int32
	var ry, rz, rA, rB, rC, eg, rD, rE, rF, T, hK, hL, rG, rH, rI, rJ int32
	var rK, rL, rM, hM, rN, hN, ck, eh, hO, rO, hP, hQ, ei, cl, rP, hR int32
	var ej, rQ, hS, rR, rS, ek, rT, rU, rV, rW, hT, hU, el, hV, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, em, r7, r8, r9, cm, sa, a2, sb int32
	var en, sc, cn, sd, se, sf, sg, hW, U, co, V, W, sh, si, hX, sj int32
	var sk, eo, cp, as, sl, hY, sm, sn, so, sp, sq, ep, sr, ss, st, J int32
	var eq, er, su, sv, sw, sx, sy, sz, sA, es, sB, hZ, sC, cq, sD, h0 int32
	var sE, h1, sF, sG, et, sH, h2, sI, sJ, eu, sK, h3, sL, sM, h4, h5 int32
	var sN, sO, sP, sQ, sR, sS, ev, sT, sU, sV, h6, sW, a3, sX, sY, h7 int32
	var cr, a4, sZ, s0, s1, s2, s3, s4, s5, cs, s6, s7, s8, s9, ta, tb int32
	var ew, tc, td, te, ct, ex, ey, tf, tg, th, ti, tj, tk, tl, ez, tm int32
	var h8, tn, to, eA, tp, h9, tq, tr, ia, ib, ts, tt, tu, tv, tw, tx int32
	var eB, ty, tz, tA, tB, tC, ic, eC, cu, eD, eE, eF, eG, tD, tE, cv int32
	var tF, tG, tH, at, aj, au, av, aw, ax, ay, tI, tJ, tK, id, eH, eI int32
	var eJ, eK, eL, eM, tL, tM, cw, tN, tO, tP, eN, cx, cy, cz, cA, cB int32
	var cC, tQ, cD, tR, tS, tT, tU, tV, tW, tX, ie, tY, tZ, t0, t1, t2 int32
	var t3, t4, ig, t5, ih, ii, ij, ik, t6, il, im, cE, cF, t7, t8, t9 int32
	var in, ua, ub, io, uc, ud, ip, iq, ue, uf, ug, uh, ui, uj, uk, ir int32
	var ul, um, un, uo, up, uq, ur, us, cG, ut, uu, uv, is, eO, eP, eQ int32
	var eR, eS, eT, uw, ux, cH, uy, uz, uA, eU, eV, z, ak, al, K, am int32
	var uB, it, uC, az, B, uD, iu, uE, a5, uF, uG, uH, uI, uJ, a6, uK int32
	var uL, uM, uN, uO, A, iv, iw, eW, eX, uP, uQ, uR, uS, uT, uU, uV int32
	var cI, uW, ix, cJ, cK, uX, iy, uY, iz, uZ, u0, H, u1, cL, eY, cM int32
	var cN, u2, iA, iB, cO, cP, u3, iC, u4, u5, iD, u6, iE, eZ, u7, u8 int32
	var iF, u9, iG, iH, e0, e1, va, vb, vc, vd, iI, an, ve, e2, e3, e4 int32
	var e5, e6, vf, vg, vh, vi, vj, vk, a7, vl, vm, vn, vo, vp, vq, vr int32
	var iJ, e7, vs, cQ, vt, vu, vv, vw, vx, e8, vy, vz, vA, X, iK, iL int32
	var vB, vC, vD, vE, vF, vG, vH, iM, vI, iN, cR, e9, iO, vJ, iP, iQ int32
	var fa, cS, vK, iR, fb, vL, iS, vM, vN, fc, vO, vP, vQ, vR, iT, iU int32
	var fd, iV, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, fe, v2, v3, v4 int32
	var cT, v5, a8, v6, v7, v8, v9, cU, wa, iW, ff, wb, iX, wc, wd, we int32
	var wf, wg, wh, wi, iY, wj, wk, wl, wm, wn, wo, wp, iZ, wq, wr, fg int32
	var ws, i0, i1, wt, wu, wv, ww, wx, wy, wz, i2, wA, wB, wC, wD, wE int32
	var wF, wG, aA, wH, wI, i3, fh, wJ, e, f, g, h, i, j, k, l int32
	var wK, wL, wM, wN, wO, wP, L, wQ, wR, wS int32
	_, _ = ue, v8
	aB = 0
	i4 = m.G1
	if i4 == 2 {
		goto Q
	}
	fi = l0
	r = l1
	ao = l2
	p = l3
	aC = l4
	fj = aB
	N = aB
	Y = aB
	C = aB
R:
	ji = m.G1
	if ji == 2 {
		goto S
	}
	d = aB
T:
	jp = m.G1
	if jp == 0 {
		goto U
	}
	a9 = fi
	q = fj
V:
	jr = m.G1
	if jr|a9 != 0 {
		goto W
	}
	c = ao >> 1
X:
	jv = m.G1
	if jv != 0 {
		goto Y
	}
	ba = base.B2i32(c < 0)
Z:
	jw = m.G1
	if jw == 0 {
		goto aa
	}
	aD = ba
ab:
	jx = m.G1
	if aD != 0 {
		goto ac
	}
	fm = 1
ad:
	if fm != 0 {
		goto ae
	}
	fu = aD
af:
	j7 = m.G1
	if j7 != 0 {
		goto ag
	}
	bg = q + 60
ah:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(d == 2) != 0 {
		goto ai
	}
	aE = bg
aj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
al:
	lq = m.G1
	if lq == 0 {
		goto am
	}
	br = aE
	O = N
	aI = Y
an:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	aJ = C
ap:
	mc = m.G1
	if mc == 0 {
		goto aq
	}
	bw = br
ar:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	aK = bw
	ab = O
	o = aI
	n = aJ
m:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(d == 6) != 0 {
		goto au
	}
	gh = aK
av:
	mT = m.G1
	if mT == 0 {
		goto aw
	}
	aN = gh
	u = ab
ax:
	mV = m.G1
	if mV == 0 {
		goto ay
	}
	do = aN
az:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
aB:
	dA = do
w:
	nH = m.G1
	if nH == 0 {
		goto aC
	}
	dB = dA
	ae = r
aD:
	nJ = m.G1
	if base.B2i32(nJ == 0)|base.B2i32(d == 8) != 0 {
		goto aE
	}
aF:
	nL = m.G1
	if nL == 0 {
		goto aG
	}
	w = dB
aH:
	nN = m.G1
	if nN == 0 {
		goto aI
	}
	bK = ae
aJ:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(d == 9) != 0 {
		goto aK
	}
aL:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(d == 10) != 0 {
		goto aM
	}
aN:
	oB = m.G1
	if oB == 0 {
		goto aO
	}
	dN = bK
aP:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(d == 11) != 0 {
		goto aQ
	}
	bX = dN
aR:
	pg = m.G1
	if pg == 0 {
		goto aS
	}
	bY = bX
aT:
	ph = m.G1
	if base.B2i32(ph == 0)|base.B2i32(d == 12) != 0 {
		goto aU
	}
	g6 = w
aV:
	pk = m.G1
	if pk == 0 {
		aA = bY
		goto g
	}
	bZ = g6
	s = bY
aW:
	pl = m.G1
	if pl == 0 {
		goto aX
	}
	ag = bZ
	dX = p
	dY = u
aY:
	pt = m.G1
	if base.B2i32(pt == 0)|base.B2i32(d == 13) != 0 {
		goto aZ
	}
	aU = dX
a0:
	pw = m.G1
	if pw != 0 {
		goto a1
	}
	R = aU & 4
a2:
	px = m.G1
	if px == 0 {
		goto a3
	}
	b2 = aU
a4:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(d == 14) != 0 {
		goto a5
	}
	hb = ag
a6:
	hc = hb
	aV = b2
a7:
	pB = m.G1
	if pB == 0 {
		goto a8
	}
	aW = hc
a9:
	pD = m.G1
	if aW != 0 {
		goto ba
	}
	hd = 1
bb:
	if hd != 0 {
		goto bc
	}
	hk = aW
bd:
	qd = m.G1
	if qd != 0 {
		goto be
	}
	aX = q + 60
bf:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(d == 16) != 0 {
		goto bg
	}
	aY = aV
bh:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(d == 17) != 0 {
		goto bi
	}
bj:
	rw = m.G1
	if rw == 0 {
		goto bk
	}
	S = aX
	ci = aY
	ef = R
bl:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(d == 18) != 0 {
		goto bm
	}
	a2 = ef
bn:
	sb = m.G1
	if sb == 0 {
		goto bo
	}
	cn = ci
bp:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(d == 19) != 0 {
		goto bq
	}
br:
	sf = m.G1
	if sf == 0 {
		goto bs
	}
	hW = S
bt:
	U = hW
	co = cn
	V = a2
	W = o
n:
	sh = m.G1
	if sh == 0 {
		goto bu
	}
	cp = c
	as = co
bv:
	sl = m.G1
	if base.B2i32(sl == 0)|base.B2i32(d == 20) != 0 {
		goto bw
	}
	a3 = cp
bx:
	sX = m.G1
	if sX == 0 {
		goto by
	}
	cr = U
	a4 = a3
bz:
	sZ = m.G1
	if sZ == 0 {
		goto bA
	}
bB:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(d == 21) != 0 {
		goto bC
	}
bD:
	s3 = m.G1
	if s3 == 0 {
		goto bE
	}
bF:
	s4 = m.G1
	if s4 == 0 {
		goto bG
	}
	cs = cr
bH:
	s6 = m.G1
	if base.B2i32(s6 == 0)|base.B2i32(d == 22) != 0 {
		goto bI
	}
bJ:
	tC = m.G1
	if tC == 0 {
		goto bK
	}
	ic = cs
	eC = s
	cu = a4
	eD = as
	eE = V
	eF = W
	eG = n
bL:
	tD = m.G1
	if tD == 0 {
		goto bM
	}
	cv = ic
bN:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(d == 23) != 0 {
		goto bO
	}
bP:
	tH = m.G1
	if tH == 0 {
		goto bQ
	}
	at = cv
	aj = eC
	au = cu
	av = eD
	aw = eE
	ax = eF
	ay = eG
h:
	tI = m.G1
	if base.B2i32(tI == 0)|base.B2i32(d == 24) != 0 {
		goto bR
	}
bS:
	tK = m.G1
	if tK == 0 {
		goto bT
	}
	id = at
	eH = aj
	eI = au
	eJ = av
	eK = aw
	eL = ax
	eM = ay
bU:
	tL = m.G1
	if tL == 0 {
		goto bV
	}
	cw = id
bW:
	tN = m.G1
	if base.B2i32(tN == 0)|base.B2i32(d == 25) != 0 {
		goto bX
	}
bY:
	tP = m.G1
	if tP == 0 {
		goto bZ
	}
	eN = cw
	cx = eH
	cy = eI
	cz = eJ
	cA = eK
	cB = eL
	cC = eM
b0:
	tQ = m.G1
	if base.B2i32(tQ == 0)|base.B2i32(d == 26) != 0 {
		goto b1
	}
b2:
	ur = m.G1
	if ur == 0 {
		goto b3
	}
	cG = eN
b4:
	ut = m.G1
	if base.B2i32(ut == 0)|base.B2i32(d == 27) != 0 {
		goto b5
	}
b6:
	uv = m.G1
	if uv == 0 {
		goto b7
	}
	is = cG
	eO = cx
	eP = cy
	eQ = cz
	eR = cA
	eS = cB
	eT = cC
b8:
	uw = m.G1
	if uw == 0 {
		goto b9
	}
	cH = is
ca:
	uy = m.G1
	if base.B2i32(uy == 0)|base.B2i32(d == 28) != 0 {
		goto cb
	}
cc:
	uA = m.G1
	if uA == 0 {
		goto cd
	}
	eU = cH
	eV = eO
	z = eP
	ak = eQ
	al = eR
	K = eS
	am = eT
x:
	uB = m.G1
	if uB == 0 {
		goto ce
	}
	az = eU
	B = eV
cf:
	uD = m.G1
	if az != 0 {
		goto cg
	}
	iu = 1
ch:
	if iu == 0 {
		cU = az
		goto o
	}
	uE = m.G1
	if base.B2i32(uE == 0)|base.B2i32(d == 29) != 0 {
		goto ci
	}
cj:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(d == 30) != 0 {
		goto ck
	}
cl:
	vr = m.G1
	if vr == 0 {
		goto cm
	}
	e7 = az
cn:
	vs = m.G1
	if base.B2i32(vs == 0)|base.B2i32(d == 31) != 0 {
		goto co
	}
	a8 = e7
cp:
	v6 = m.G1
	if base.B2i32(v6 == 0)&base.B2i32(uint32(a8-z) < 4097) != 0 {
		cU = a8
		goto o
	}
	v7 = m.G1
	if base.B2i32(v7 == 0)|base.B2i32(d == 32) != 0 {
		goto cq
	}
cr:
	cU = a8
o:
	wa = m.G1
	if wa == 0 {
		goto cs
	}
	ff = B
ct:
	wb = m.G1
	if base.B2i32(wb == 0)|base.B2i32(d == 33) != 0 {
		goto cu
	}
cv:
	wG = m.G1
	if wG == 0 {
		goto cw
	}
	aA = ff
g:
	wH = m.G1
	if wH != 0 {
		goto cx
	}
	wI = *(*int32)(unsafe.Add(a, uint32(q)+60))
	i3 = wI
cy:
	fh = i3
y:
	wJ = m.G1
	if wJ == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 36
	i8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(I)))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(I)+20))
	je = *(*int32)(unsafe.Add(a, uint32(I)+24))
	jf = *(*int32)(unsafe.Add(a, uint32(I)+28))
	jg = *(*int32)(unsafe.Add(a, uint32(I)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fi = i9
	r = jh
	ao = ja
	p = jb
	aC = jc
	fj = jd
	N = je
	Y = jf
	C = jg
	goto R
a:
	wK = m.G2
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	*(*int32)(unsafe.Add(a, uint32(wL))) = l
	wM = m.G2
	wN = m.G2
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	*(*int32)(unsafe.Add(a, uint32(wM))) = wO + 4
	wP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = k
	wQ = m.G2
	wR = m.G2
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS + 36
	m.StepsLeft = b
	return 0
S:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	d = jo
	goto T
U:
	jq = m.G0
	cV = jq + -64
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+60)) = p
	a9 = base.B2i32(ao&1 == 0)
	q = cV
	goto V
W:
	js = m.G1
	fk = 0
	if base.B2i32(js == fk)|base.B2i32(d == fk) != 0 {
		goto cA
	}
	fl = ao
cB:
	c = fl
	goto X
cA:
	m.StepsLeft = b - 1
	jt = Fn2657(m, ao)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		e = a9
		f = r
		g = ao
		h = p
		i = N
		j = Y
		k = C
		l = 0
		goto a
	}
	fl = jt
	goto cB
Y:
	ba = a9
	goto Z
aa:
	if ba != 0 {
		ic = ba
		eC = r
		cu = c
		eD = p
		eE = N
		eF = Y
		eG = C
		goto bL
	}
	aD = base.B2i32(p != 2)
	goto ab
ac:
	fm = jx
	goto ad
ae:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(d == 1) != 0 {
		goto cC
	}
	bf = aD
cD:
	j6 = m.G1
	if j6 == 0 {
		goto cE
	}
	fu = bf
	goto af
cC:
	bb = 0
	jz = m.G1
	if jz == 2 {
		goto cF
	}
	bd = bb
	cW = c
	fn = bb
	fo = bb
cG:
	jI = m.G1
	if jI == 2 {
		goto cH
	}
	fp = bb
cI:
	jP = m.G1
	if jP == 0 {
		goto cJ
	}
	cX = fn
	cY = fo
cK:
	jS = m.G1
	fq = 0
	if base.B2i32(jS == fq)|base.B2i32(fp == fq) != 0 {
		goto cL
	}
	fr = bd
cM:
	jV = m.G1
	if jV == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ft = 1
	j5 = m.G1
	if j5 == ft {
		e = aD
		f = r
		g = c
		h = p
		i = N
		j = Y
		k = C
		l = ft
		goto a
	}
	bf = fs
	goto cD
cF:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 16
	jD = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(bc)))
	jF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bd = jE
	cW = jF
	fn = jH
	fo = jG
	goto cG
cO:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = 0
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cX
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 16
	fs = 0
	goto z
cH:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	fp = jO
	goto cI
cJ:
	jQ = *(*int32)(unsafe.Add(a, _consts[25]))
	jR = *(*int32)(unsafe.Add(a, _consts[22]))
	cX = jR
	cY = jQ
	goto cK
cL:
	m.StepsLeft = b - 1
	jT = Fn3998(m, cX, bd, cW, cY)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto cO
	}
	fr = jT
	goto cM
cN:
	fs = fr
	goto z
cE:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = bf
	aK = bf
	ab = N
	o = 1
	n = C
	goto m
ag:
	bg = fu
	goto ah
ai:
	cZ = 0
	j9 = m.G1
	if j9 == 2 {
		goto cP
	}
	bh = bg
	fw = cZ
cQ:
	kg = m.G1
	if kg == 2 {
		goto cR
	}
	fx = cZ
cS:
	kn = m.G1
	if kn == 0 {
		goto cT
	}
	Z = fw
	fz = cZ
cU:
	ko = m.G1
	if ko == 0 {
		goto cV
	}
cW:
	kq = m.G1
	fA = 0
	if base.B2i32(kq == fA)|base.B2i32(fx == fA) != 0 {
		goto cX
	}
	c0 = Z
cY:
	kt = m.G1
	if kt == 0 {
		goto cZ
	}
c0:
	fB = c0
c1:
	ku = m.G1
	if ku == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kE = m.G1
	if kE == 1 {
		e = bg
		f = r
		g = c
		h = p
		i = N
		j = Y
		k = C
		l = 2
		goto a
	}
	aE = fD
	goto aj
cP:
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc - 8
	kd = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = *(*int32)(unsafe.Add(a, uint32(fv)))
	kf = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	bh = ke
	fw = kf
	goto cQ
c3:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bh
	*(*int32)(unsafe.Add(a, uint32(fC)+4)) = Z
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	fD = 0
	goto A
cR:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 4
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	fx = km
	goto cS
cT:
	fy = *(*int32)(unsafe.Add(a, uint32(bh)))
	Z = fy
	fz = base.B2i32(fy == 0)
	goto cU
cV:
	if fz != 0 {
		goto B
	}
	if Z&3 != 0 {
		goto B
	}
	kp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kp&31 == 5 {
		fB = Z
		goto c1
	}
B:
	goto cW
cX:
	m.StepsLeft = b - 1
	kr = Fn2845(m, Z, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		goto c3
	}
	c0 = kr
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(bh))) = c0
	goto c0
c2:
	fD = fB
	goto A
ak:
	aF = 0
	kG = m.G1
	if kG == 2 {
		goto c4
	}
	t = aE
	fE = aF
	fF = aF
	c1 = aF
	c2 = aF
c5:
	kQ = m.G1
	if kQ == 2 {
		goto c6
	}
	bi = aF
c7:
	kX = m.G1
	if kX == 0 {
		goto c8
	}
	bj = fE
	bk = fF
c9:
	kY = m.G1
	if bk != 0 {
		goto da
	}
	fH = 1
db:
	if fH == 0 {
		aa = bj
		goto b
	}
	kZ = m.G1
	fI = 0
	if base.B2i32(kZ == fI)|base.B2i32(bi == fI) != 0 {
		goto dc
	}
dd:
	k1 = m.G1
	if k1 == 0 {
		goto de
	}
	bl = bj
	c3 = bk
	bm = c1
	bn = c2
df:
	k3 = m.G1
	if k3 == 0 {
		goto dg
	}
	bo = bl
	bp = c3
dh:
	k4 = m.G1
	if bp != 0 {
		goto di
	}
	fL = 1
dj:
	if fL != 0 {
		goto dk
	}
	c4 = bo
dl:
	k8 = m.G1
	if k8 == 0 {
		goto dm
	}
	fP = c4
	fQ = bp
dn:
	c5 = fP
	c6 = fQ
do:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(bi == 2) != 0 {
		goto dp
	}
dq:
	ld = m.G1
	if ld == 0 {
		goto dr
	}
	fR = c5
ds:
	aa = fR
b:
	lf = m.G1
	if lf == 0 {
		goto dt
	}
C:
	lp = m.G1
	if lp == 1 {
		e = aE
		f = r
		g = c
		h = p
		i = N
		j = Y
		k = C
		l = 3
		goto a
	}
	goto al
c4:
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ - 20
	kK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(kK)))
	kL = *(*int32)(unsafe.Add(a, uint32(aG)))
	kM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	kP = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	t = kL
	fE = kP
	fF = kM
	c1 = kO
	c2 = kN
	goto c5
p:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = db
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = t
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = c9
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 20
	goto C
c6:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	bi = kW
	goto c7
c8:
	fG = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = fG
	bk = base.B2i32(fG&1074321408 == 0)
	goto c9
da:
	fH = kY
	goto db
dc:
	m.StepsLeft = b - 1
	Fn3983(m, t)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		c7 = bj
		c8 = bk
		c9 = c1
		da = c2
		db = 0
		goto p
	}
	goto dd
de:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if D&8192 == 0 {
		aa = D
		goto b
	}
	if D&1073745920 == 0 {
		aa = D
		goto b
	}
	if t == 0 {
		aa = D
		goto b
	}
	if t&3 != 0 {
		aa = D
		goto b
	}
	if D&31 == 27 {
		aa = D
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bl = D
	c3 = 1
	bm = base.B2i32(uint32(D&532676608) < 12582912)
	bn = k2
	goto df
dg:
	if bm != 0 {
		c5 = bl
		c6 = c3
		goto do
	}
	fJ = 127
	fK = int32(uint32(bl)>>22) & fJ
	bo = fK
	bp = base.B2i32(fK != fJ)
	goto dh
di:
	fL = k4
	goto dj
dk:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(bi == 1) != 0 {
		goto du
	}
	fN = bo
dv:
	c4 = fN
	goto dl
du:
	m.StepsLeft = b - 1
	k6 = Fn604(m, t)
	a = m.M
	b = m.StepsLeft
	fM = 1
	k7 = m.G1
	if k7 == fM {
		c7 = bo
		c8 = bp
		c9 = bm
		da = bn
		db = fM
		goto p
	}
	fN = k6
	goto dv
dm:
	m.StepsLeft = b - 1
	k9 = Fn611(m, c4)
	a = m.M
	b = m.StepsLeft
	fO = k9 + 12
	la = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = fO
	fQ = la
	goto dn
dp:
	m.StepsLeft = b - 1
	Fn3975(m, t, bn, 0, c6)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		c7 = c5
		c8 = c6
		c9 = bm
		da = bn
		db = 2
		goto p
	}
	goto dq
dr:
	le = *(*int32)(unsafe.Add(a, uint32(t)))
	fR = le
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(t))) = aa & -3145729
	goto C
am:
	fS = 0
	bq = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	lr = base.B2i32(c <= bq)
	if c <= bq {
		aK = bq
		ab = lr
		o = fS
		n = C
		goto m
	}
	ls = *(*int32)(unsafe.Add(a, uint32(q)+60))
	br = bq
	O = ls
	aI = fS
	goto an
ao:
	bs = 0
	lu = m.G1
	if lu == 2 {
		goto dw
	}
	P = O
	fT = bs
	fU = bs
dx:
	lC = m.G1
	if lC == 2 {
		goto dy
	}
	fV = bs
dz:
	lJ = m.G1
	if lJ == 0 {
		goto dA
	}
	bt = fT
	dd = fU
	fX = bs
dB:
	lK = m.G1
	if lK == 0 {
		goto dC
	}
	de = bt
	bu = dd
dD:
	lL = m.G1
	if bu != 0 {
		goto dE
	}
	f0 = 1
dF:
	df = 0
	lM = m.G1
	if base.B2i32(lM == df)|base.B2i32(fV == df) != 0 {
		goto dG
	}
	f1 = df
dH:
	if f1 != 0 {
		goto dI
	}
	dg = de
dJ:
	lP = m.G1
	if lP == 0 {
		goto dK
	}
	f2 = dg
	f3 = bu
dL:
	dh = f2
	f4 = f3
dM:
	lT = m.G1
	if lT == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	mb = m.G1
	if mb == 1 {
		e = br
		f = r
		g = c
		h = p
		i = O
		j = aI
		k = C
		l = 4
		goto a
	}
	aJ = bv
	goto ap
dw:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(dc)))
	lA = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	P = lz
	fT = lA
	fU = lB
	goto dx
dO:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = 0
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 + 4
	l7 = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(di))) = P
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = bu
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 12
	bv = 0
	goto i
dy:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fV = lI
	goto dz
dA:
	fW = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = fW
	dd = -13
	fX = base.B2i32(uint32(fW&532676608) < 12582912)
	goto dB
dC:
	if fX != 0 {
		dh = bt
		f4 = dd
		goto dM
	}
	fY = 127
	fZ = int32(uint32(bt)>>22) & fY
	de = fZ
	bu = base.B2i32(fZ != fY)
	goto dD
dE:
	f0 = lL
	goto dF
dG:
	f1 = f0
	goto dH
dI:
	m.StepsLeft = b - 1
	lN = Fn604(m, P)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		goto dO
	}
	dg = lN
	goto dJ
dK:
	m.StepsLeft = b - 1
	lQ = Fn611(m, dg)
	a = m.M
	b = m.StepsLeft
	lR = *(*int32)(unsafe.Add(a, uint32(lQ+12)))
	lS = *(*int32)(unsafe.Add(a, uint32(P)))
	f2 = lS
	f3 = -12 - lR
	goto dL
dN:
	if dh&8192 == 0 {
		goto dP
	}
	if dh&1073745920 != 0 {
		goto dQ
	}
	lW = *(*int32)(unsafe.Add(a, uint32(P+16)))
	bv = lW
	goto i
dP:
	m.StepsLeft = b - 1
	lU = Fn1436(m, P)
	a = m.M
	b = m.StepsLeft
	bv = lU + f4
	goto i
dQ:
	lV = *(*int32)(unsafe.Add(a, uint32(P+8)))
	bv = lV
	goto i
aq:
	dj = c - br
	md = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if uint32(dj) <= uint32(aJ-md) {
		aK = dj
		ab = O
		o = aI
		n = aJ
		goto m
	}
	bw = dj
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4053(m, O, bw)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		e = bw
		f = r
		g = c
		h = p
		i = O
		j = aI
		k = aJ
		l = 5
		goto a
	}
	goto at
au:
	dk = 0
	mh = m.G1
	if mh == 2 {
		goto dR
	}
	ap = aC
	by = 16816850
	f5 = dk
	f6 = dk
dS:
	mq = m.G1
	if mq == 2 {
		goto dT
	}
	dl = dk
dU:
	mx = m.G1
	if mx == 0 {
		goto dV
	}
	aL = f5
	ac = f6
dW:
	mz = m.G1
	if mz == 0 {
		goto dX
	}
	mA = m.G1
	f8 = 0
	if base.B2i32(mA == f8)|base.B2i32(dl == f8) != 0 {
		goto dY
	}
dZ:
	mC = m.G1
	if mC != 0 {
		goto d0
	}
	f9 = base.B2i32(ap != 2)
d1:
	bz = f9
D:
	mD = m.G1
	if mD == 0 {
		goto d2
	}
	ga = bz
d3:
	mE = m.G1
	if mE == 0 {
		goto d4
	}
	dm = ap
	dn = by
d5:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(dl == 1) != 0 {
		goto d6
	}
d7:
	mI = m.G1
	if mI == 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mS = m.G1
	if mS == 1 {
		e = aK
		f = r
		g = c
		h = p
		i = ab
		j = o
		k = n
		l = 6
		goto a
	}
	gh = gg
	goto av
dR:
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk - 16
	ml = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(ml)))
	mm = *(*int32)(unsafe.Add(a, uint32(bx)))
	mn = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = mm
	by = mn
	f5 = mp
	f6 = mo
	goto dS
F:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = gf
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = gc
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = ge
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 16
	gg = 0
	goto E
dT:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	dl = mw
	goto dU
dV:
	my = m.G0
	f7 = my - 32
	m.G0 = f7
	aL = 1
	ac = f7
	goto dW
dX:
	switch ap {
	case 0:
		goto d9
	default:
	case 6:
		bz = aL
		goto D
	}
	ga = aL
	goto d3
d9:
	bz = 0
	goto D
dY:
	m.StepsLeft = b - 1
	Fn1029(m, 17119344, ac)
	a = m.M
	b = m.StepsLeft
	mB = m.G1
	if mB == 1 {
		gc = ap
		gd = by
		ge = aL
		gf = 0
		goto F
	}
	goto dZ
d0:
	f9 = aL
	goto d1
d2:
	m.G0 = ac + 32
	gg = bz
	goto E
d4:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ap
	mF = *(*int32)(unsafe.Add(a, _consts[14]))
	dm = mF
	dn = ac + 16
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1016(m, dm, 17119344, dn)
	a = m.M
	b = m.StepsLeft
	gb = 1
	mH = m.G1
	if mH == gb {
		gc = dm
		gd = dn
		ge = ga
		gf = gb
		goto F
	}
	goto d7
d8:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	mU = base.B2i32(r == 0)
	if r == 0 {
		at = mU
		aj = r
		au = c
		av = p
		aw = ab
		ax = o
		ay = n
		goto h
	}
	gi = r & 3
	if gi != 0 {
		at = gi
		aj = r
		au = c
		av = p
		aw = ab
		ax = o
		ay = n
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	bB = aM & 31
	if bB == 27 {
		at = aM
		aj = r
		au = c
		av = p
		aw = bB
		ax = o
		ay = n
		goto h
	}
	if aM&2048 != 0 {
		at = aM
		aj = r
		au = c
		av = p
		aw = bB
		ax = o
		ay = n
		goto h
	}
	aN = aM
	u = base.B2i32(bB != 5)
	goto ax
ay:
	if u != 0 {
		dA = aN
		goto w
	}
	gj = base.B2i32(aN&49152 == 0)
	if aN&49152 == 0 {
		dA = gj
		goto w
	}
	do = gj
	goto az
aA:
	aO = 0
	mX = m.G1
	if mX == 2 {
		goto ea
	}
	v = r
	gk = aO
	gl = aO
	dp = aO
	dq = aO
eb:
	m7 = m.G1
	if m7 == 2 {
		goto ec
	}
	bC = aO
ed:
	ne = m.G1
	if ne == 0 {
		goto ee
	}
	bD = gk
	bE = gl
ef:
	nf = m.G1
	if bE != 0 {
		goto eg
	}
	gn = 1
eh:
	if gn == 0 {
		ad = bD
		goto c
	}
	ng = m.G1
	gp = 0
	if base.B2i32(ng == gp)|base.B2i32(bC == gp) != 0 {
		goto ei
	}
ej:
	ni = m.G1
	if ni == 0 {
		goto ek
	}
	bF = bD
	dr = bE
	bG = dp
	bH = dq
el:
	nk = m.G1
	if nk == 0 {
		goto em
	}
	bI = bF
	bJ = dr
en:
	nl = m.G1
	if bJ != 0 {
		goto eo
	}
	gs = 1
ep:
	if gs != 0 {
		goto eq
	}
	ds = bI
er:
	np = m.G1
	if np == 0 {
		goto es
	}
	gw = ds
	gx = bJ
et:
	dt = gw
	du = gx
eu:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(bC == 2) != 0 {
		goto ev
	}
ew:
	nu = m.G1
	if nu == 0 {
		goto ex
	}
	gy = dt
ey:
	ad = gy
c:
	nw = m.G1
	if nw == 0 {
		goto ez
	}
G:
	nG = m.G1
	if nG == 1 {
		e = do
		f = r
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 7
		goto a
	}
	goto aB
ea:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 20
	m1 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	m6 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	v = m2
	gk = m6
	gl = m3
	dp = m5
	dq = m4
	goto eb
q:
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = dz
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB + 4
	nC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = dx
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 20
	goto G
ec:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 4
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	bC = nd
	goto ed
ee:
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	bD = gm
	bE = base.B2i32(gm&1074321408 == 0)
	goto ef
eg:
	gn = nf
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn3983(m, v)
	a = m.M
	b = m.StepsLeft
	nh = m.G1
	if nh == 1 {
		dv = bD
		dw = bE
		dx = dp
		dy = dq
		dz = 0
		goto q
	}
	goto ej
ek:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E&8192 == 0 {
		ad = E
		goto c
	}
	if E&1073745920 == 0 {
		ad = E
		goto c
	}
	if v == 0 {
		ad = E
		goto c
	}
	if v&3 != 0 {
		ad = E
		goto c
	}
	if E&31 == 27 {
		ad = E
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(v+8)))
	bF = E
	dr = 1
	bG = base.B2i32(uint32(E&532676608) < 12582912)
	bH = nj
	goto el
em:
	if bG != 0 {
		dt = bF
		du = dr
		goto eu
	}
	gq = 127
	gr = int32(uint32(bF)>>22) & gq
	bI = gr
	bJ = base.B2i32(gr != gq)
	goto en
eo:
	gs = nl
	goto ep
eq:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(bC == 1) != 0 {
		goto eA
	}
	gu = bI
eB:
	ds = gu
	goto er
eA:
	m.StepsLeft = b - 1
	nn = Fn604(m, v)
	a = m.M
	b = m.StepsLeft
	gt = 1
	no = m.G1
	if no == gt {
		dv = bI
		dw = bJ
		dx = bG
		dy = bH
		dz = gt
		goto q
	}
	gu = nn
	goto eB
es:
	m.StepsLeft = b - 1
	nq = Fn611(m, ds)
	a = m.M
	b = m.StepsLeft
	gv = nq + 12
	nr = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = gv
	gx = nr
	goto et
ev:
	m.StepsLeft = b - 1
	Fn3975(m, v, bH, 0, du)
	a = m.M
	b = m.StepsLeft
	nt = m.G1
	if nt == 1 {
		dv = dt
		dw = du
		dx = bG
		dy = bH
		dz = 2
		goto q
	}
	goto ew
ex:
	nv = *(*int32)(unsafe.Add(a, uint32(v)))
	gy = nv
	goto ey
ez:
	*(*int32)(unsafe.Add(a, uint32(v))) = ad & -3145729
	goto G
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	nI = base.B2i32(aq == 0)
	if aq == 0 {
		id = nI
		eH = aq
		eI = c
		eJ = p
		eK = u
		eL = o
		eM = n
		goto bU
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	gA = base.B2i32(gz < 0)
	if gz < 0 {
		eN = gA
		cx = aq
		cy = c
		cz = p
		cA = u
		cB = o
		cC = n
		goto b0
	}
	dB = gA
	ae = aq
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1886(m, ae)
	a = m.M
	b = m.StepsLeft
	nK = m.G1
	if nK == 1 {
		e = dB
		f = ae
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 8
		goto a
	}
	goto aF
aG:
	gB = *(*int32)(unsafe.Add(a, uint32(ae+96)))
	if gB != 0 {
		is = gB
		eO = ae
		eP = c
		eQ = p
		eR = u
		eS = o
		eT = n
		goto b8
	}
	nM = *(*int32)(unsafe.Add(a, uint32(q)+60))
	w = nM
	goto aH
aI:
	if c != 0 {
		bZ = w
		s = ae
		goto aW
	}
	gC = *(*int32)(unsafe.Add(a, uint32(w+8)))
	gD = base.B2i32(gC == 0)
	if gC == 0 {
		aA = gD
		goto g
	}
	bK = gD
	goto aJ
aK:
	aR = 0
	nP = m.G1
	if nP == 2 {
		goto eC
	}
	x = w
	gE = aR
	gF = aR
	dC = aR
	dD = aR
eD:
	nZ = m.G1
	if nZ == 2 {
		goto eE
	}
	bL = aR
eF:
	n6 = m.G1
	if n6 == 0 {
		goto eG
	}
	bM = gE
	bN = gF
eH:
	n7 = m.G1
	if bN != 0 {
		goto eI
	}
	gH = 1
eJ:
	if gH == 0 {
		af = bM
		goto d
	}
	n8 = m.G1
	gI = 0
	if base.B2i32(n8 == gI)|base.B2i32(bL == gI) != 0 {
		goto eK
	}
eL:
	oa = m.G1
	if oa == 0 {
		goto eM
	}
	bO = bM
	dE = bN
	bP = dC
	bQ = dD
eN:
	oc = m.G1
	if oc == 0 {
		goto eO
	}
	bR = bO
	bS = dE
eP:
	od = m.G1
	if bS != 0 {
		goto eQ
	}
	gL = 1
eR:
	if gL != 0 {
		goto eS
	}
	dF = bR
eT:
	oh = m.G1
	if oh == 0 {
		goto eU
	}
	gP = dF
	gQ = bS
eV:
	dG = gP
	dH = gQ
eW:
	ok = m.G1
	if base.B2i32(ok == 0)|base.B2i32(bL == 2) != 0 {
		goto eX
	}
eY:
	om = m.G1
	if om == 0 {
		goto eZ
	}
	gR = dG
e0:
	af = gR
d:
	oo = m.G1
	if oo == 0 {
		goto e1
	}
H:
	oy = m.G1
	if oy == 1 {
		e = w
		f = bK
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 9
		goto a
	}
	goto aL
eC:
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS - 20
	nT = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(nT)))
	nU = *(*int32)(unsafe.Add(a, uint32(aS)))
	nV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	nY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	x = nU
	gE = nY
	gF = nV
	dC = nX
	dD = nW
	goto eD
r:
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = dM
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 4
	ou = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = x
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = dL
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dK
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 20
	goto H
eE:
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 - 4
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	bL = n5
	goto eF
eG:
	gG = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = gG
	bN = base.B2i32(gG&1074321408 == 0)
	goto eH
eI:
	gH = n7
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn3983(m, x)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		dI = bM
		dJ = bN
		dK = dC
		dL = dD
		dM = 0
		goto r
	}
	goto eL
eM:
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if F&8192 == 0 {
		af = F
		goto d
	}
	if F&1073745920 == 0 {
		af = F
		goto d
	}
	if x == 0 {
		af = F
		goto d
	}
	if x&3 != 0 {
		af = F
		goto d
	}
	if F&31 == 27 {
		af = F
		goto d
	}
	ob = *(*int32)(unsafe.Add(a, uint32(x+8)))
	bO = F
	dE = 1
	bP = base.B2i32(uint32(F&532676608) < 12582912)
	bQ = ob
	goto eN
eO:
	if bP != 0 {
		dG = bO
		dH = dE
		goto eW
	}
	gJ = 127
	gK = int32(uint32(bO)>>22) & gJ
	bR = gK
	bS = base.B2i32(gK != gJ)
	goto eP
eQ:
	gL = od
	goto eR
eS:
	oe = m.G1
	if base.B2i32(oe == 0)|base.B2i32(bL == 1) != 0 {
		goto e2
	}
	gN = bR
e3:
	dF = gN
	goto eT
e2:
	m.StepsLeft = b - 1
	of = Fn604(m, x)
	a = m.M
	b = m.StepsLeft
	gM = 1
	og = m.G1
	if og == gM {
		dI = bR
		dJ = bS
		dK = bP
		dL = bQ
		dM = gM
		goto r
	}
	gN = of
	goto e3
eU:
	m.StepsLeft = b - 1
	oi = Fn611(m, dF)
	a = m.M
	b = m.StepsLeft
	gO = oi + 12
	oj = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = gO
	gQ = oj
	goto eV
eX:
	m.StepsLeft = b - 1
	Fn3975(m, x, bQ, 0, dH)
	a = m.M
	b = m.StepsLeft
	ol = m.G1
	if ol == 1 {
		dI = dG
		dJ = dH
		dK = bP
		dL = bQ
		dM = 2
		goto r
	}
	goto eY
eZ:
	on = *(*int32)(unsafe.Add(a, uint32(x)))
	gR = on
	goto e0
e1:
	*(*int32)(unsafe.Add(a, uint32(x))) = af & -3145729
	goto H
aM:
	m.StepsLeft = b - 1
	Fn4015(m, w, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.G1
	if oA == 1 {
		e = w
		f = bK
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 10
		goto a
	}
	goto aN
aO:
	gS = base.B2i32(p != 2)
	if p != 2 {
		aA = gS
		goto g
	}
	dN = gS
	goto aP
aQ:
	bT = 0
	oD = m.G1
	if oD == 2 {
		goto e4
	}
	Q = w
	gT = bT
	gU = bT
e5:
	oL = m.G1
	if oL == 2 {
		goto e6
	}
	gV = bT
e7:
	oS = m.G1
	if oS == 0 {
		goto e8
	}
	bU = gT
	dP = gU
	gX = bT
e9:
	oT = m.G1
	if oT == 0 {
		goto fa
	}
	dQ = bU
	bV = dP
fb:
	oU = m.G1
	if bV != 0 {
		goto fc
	}
	g0 = 1
fd:
	dR = 0
	oV = m.G1
	if base.B2i32(oV == dR)|base.B2i32(gV == dR) != 0 {
		goto fe
	}
	g1 = dR
ff:
	if g1 != 0 {
		goto fg
	}
	dS = dQ
fh:
	oY = m.G1
	if oY == 0 {
		goto fi
	}
	g2 = dS
	g3 = bV
fj:
	dT = g2
	g4 = g3
fk:
	o2 = m.G1
	if o2 == 0 {
		goto fl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pf = m.G1
	if pf == 1 {
		e = w
		f = dN
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 11
		goto a
	}
	bX = bW
	goto aR
e4:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 12
	oH = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(dO)))
	oJ = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	Q = oI
	gT = oJ
	gU = oK
	goto e5
fm:
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = 0
	o8 = m.G2
	o9 = m.G2
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(o8))) = pa + 4
	pb = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = Q
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = bV
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 12
	bW = 0
	goto j
e6:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	gV = oR
	goto e7
e8:
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	bU = gW
	dP = -13
	gX = base.B2i32(uint32(gW&532676608) < 12582912)
	goto e9
fa:
	if gX != 0 {
		dT = bU
		g4 = dP
		goto fk
	}
	gY = 127
	gZ = int32(uint32(bU)>>22) & gY
	dQ = gZ
	bV = base.B2i32(gZ != gY)
	goto fb
fc:
	g0 = oU
	goto fd
fe:
	g1 = g0
	goto ff
fg:
	m.StepsLeft = b - 1
	oW = Fn604(m, Q)
	a = m.M
	b = m.StepsLeft
	oX = m.G1
	if oX == 1 {
		goto fm
	}
	dS = oW
	goto fh
fi:
	m.StepsLeft = b - 1
	oZ = Fn611(m, dS)
	a = m.M
	b = m.StepsLeft
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ+12)))
	o1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	g2 = o1
	g3 = -12 - o0
	goto fj
fl:
	if dT&8192 == 0 {
		goto fn
	}
	if dT&1073745920 != 0 {
		goto fo
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	bW = o5
	goto j
fn:
	m.StepsLeft = b - 1
	o3 = Fn1436(m, Q)
	a = m.M
	b = m.StepsLeft
	bW = o3 + g4
	goto j
fo:
	o4 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bW = o4
	goto j
aS:
	g5 = base.B2i32(uint32(bX) < 4097)
	if uint32(bX) < 4097 {
		aA = g5
		goto g
	}
	bY = g5
	goto aT
aU:
	m.StepsLeft = b - 1
	pi = Fn3980(m, w, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		e = w
		f = bY
		g = c
		h = p
		i = u
		j = o
		k = n
		l = 12
		goto a
	}
	g6 = pi
	goto aV
aX:
	g7 = bZ + 12
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+1)))
	if pm&32 != 0 {
		goto fp
	}
	b0 = g7
fq:
	dV = *(*int32)(unsafe.Add(a, uint32(s+56)))
	g8 = 0
	g9 = base.B2i32(dV <= g8)
	if g9 == g8 {
		goto fr
	}
	ps = *(*int32)(unsafe.Add(a, uint32(s+8)))
	ag = ps
	dX = b0
	dY = g9
	goto aY
fp:
	pn = *(*int32)(unsafe.Add(a, uint32(g7)))
	b0 = pn
	goto fq
fr:
	b1 = s + 52
	if uint32(dV) < uint32(c) {
		goto fs
	}
	ar = c
ft:
	if ar != 0 {
		goto fu
	}
fv:
	pq = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ar + pq
	dW = s + 56
	pr = *(*int32)(unsafe.Add(a, uint32(dW)))
	ha = pr - ar
	*(*int32)(unsafe.Add(a, uint32(dW))) = ha
	eU = ha
	eV = dW
	z = ar
	ak = b0
	al = b1
	K = o
	am = n
	goto x
fs:
	ar = dV
	goto ft
fu:
	po = *(*int32)(unsafe.Add(a, uint32(s+48)))
	pp = *(*int32)(unsafe.Add(a, uint32(b1)))
	base.MemoryCopy(m, b0, po+pp, ar)
	goto fv
aZ:
	m.StepsLeft = b - 1
	pu = Fn5888(m, ag, 3, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.G1
	if pv == 1 {
		e = ag
		f = s
		g = c
		h = dX
		i = dY
		j = o
		k = n
		l = 13
		goto a
	}
	aU = pu
	goto a0
a1:
	R = dY
	goto a2
a3:
	if R != 0 {
		hc = ag
		aV = aU
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU | 4
	b2 = q + 16
	goto a4
a5:
	m.StepsLeft = b - 1
	pz = Fn5888(m, ag, 4, b2)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		e = ag
		f = s
		g = c
		h = b2
		i = R
		j = o
		k = n
		l = 14
		goto a
	}
	hb = pz
	goto a6
a8:
	pC = *(*int32)(unsafe.Add(a, uint32(q)+60))
	aW = base.B2i32(pC != 2)
	goto a9
ba:
	hd = pD
	goto bb
bc:
	pE = m.G1
	if base.B2i32(pE == 0)|base.B2i32(d == 15) != 0 {
		goto fw
	}
	b7 = aW
fx:
	qc = m.G1
	if qc == 0 {
		goto fy
	}
	hk = b7
	goto bd
fw:
	b3 = 0
	pF = m.G1
	if pF == 2 {
		goto fz
	}
	b5 = b3
	dZ = c
	he = b3
	hf = b3
fA:
	pO = m.G1
	if pO == 2 {
		goto fB
	}
	hg = b3
fC:
	pV = m.G1
	if pV == 0 {
		goto fD
	}
	d0 = he
	d1 = hf
fE:
	pY = m.G1
	hh = 0
	if base.B2i32(pY == hh)|base.B2i32(hg == hh) != 0 {
		goto fF
	}
	hi = b5
fG:
	p1 = m.G1
	if p1 == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	qb = m.G1
	if qb == 1 {
		e = aW
		f = s
		g = c
		h = aV
		i = R
		j = o
		k = n
		l = 15
		goto a
	}
	b7 = hj
	goto fx
fz:
	pG = m.G2
	pH = m.G2
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = pI - 16
	pJ = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pK = *(*int32)(unsafe.Add(a, uint32(b4)))
	pL = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	pN = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	b5 = pK
	dZ = pL
	he = pN
	hf = pM
	goto fA
fI:
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = 0
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 + 4
	p7 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = d0
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + 16
	hj = 0
	goto I
fB:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	hg = pU
	goto fC
fD:
	pW = *(*int32)(unsafe.Add(a, _consts[25]))
	pX = *(*int32)(unsafe.Add(a, _consts[22]))
	d0 = pX
	d1 = pW
	goto fE
fF:
	m.StepsLeft = b - 1
	pZ = Fn3998(m, d0, b5, dZ, d1)
	a = m.M
	b = m.StepsLeft
	p0 = m.G1
	if p0 == 1 {
		goto fI
	}
	hi = pZ
	goto fG
fH:
	hj = hi
	goto I
fy:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = b7
	U = b7
	co = aV
	V = R
	W = 1
	goto n
be:
	aX = hk
	goto bf
bg:
	d2 = 0
	qf = m.G1
	if qf == 2 {
		goto fJ
	}
	b8 = aX
	hm = d2
fK:
	qm = m.G1
	if qm == 2 {
		goto fL
	}
	hn = d2
fM:
	qt = m.G1
	if qt == 0 {
		goto fN
	}
	ah = hm
	hp = d2
fO:
	qu = m.G1
	if qu == 0 {
		goto fP
	}
fQ:
	qw = m.G1
	hq = 0
	if base.B2i32(qw == hq)|base.B2i32(hn == hq) != 0 {
		goto fR
	}
	d3 = ah
fS:
	qz = m.G1
	if qz == 0 {
		goto fT
	}
fU:
	hr = d3
fV:
	qA = m.G1
	if qA == 0 {
		goto fW
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	qK = m.G1
	if qK == 1 {
		e = aX
		f = s
		g = c
		h = aV
		i = R
		j = o
		k = n
		l = 16
		goto a
	}
	aY = ht
	goto bh
fJ:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 8
	qj = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(hl)))
	ql = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	b8 = qk
	hm = ql
	goto fK
fX:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = b8
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = ah
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 8
	ht = 0
	goto J
fL:
	qn = m.G2
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = qp - 4
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	hn = qs
	goto fM
fN:
	ho = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = ho
	hp = base.B2i32(ho == 0)
	goto fO
fP:
	if hp != 0 {
		goto K
	}
	if ah&3 != 0 {
		goto K
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if qv&31 == 5 {
		hr = ah
		goto fV
	}
K:
	goto fQ
fR:
	m.StepsLeft = b - 1
	qx = Fn2845(m, ah, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		goto fX
	}
	d3 = qx
	goto fS
fT:
	*(*int32)(unsafe.Add(a, uint32(b8))) = d3
	goto fU
fW:
	ht = hr
	goto J
bi:
	aZ = 0
	qM = m.G1
	if qM == 2 {
		goto fY
	}
	y = aY
	hu = aZ
	hv = aZ
	d4 = aZ
	d5 = aZ
fZ:
	qW = m.G1
	if qW == 2 {
		goto f0
	}
	b9 = aZ
f1:
	q3 = m.G1
	if q3 == 0 {
		goto f2
	}
	ca = hu
	cb = hv
f3:
	q4 = m.G1
	if cb != 0 {
		goto f4
	}
	hx = 1
f5:
	if hx == 0 {
		ai = ca
		goto e
	}
	q5 = m.G1
	hy = 0
	if base.B2i32(q5 == hy)|base.B2i32(b9 == hy) != 0 {
		goto f6
	}
f7:
	q7 = m.G1
	if q7 == 0 {
		goto f8
	}
	cc = ca
	d6 = cb
	cd = d4
	ce = d5
f9:
	q9 = m.G1
	if q9 == 0 {
		goto ga
	}
	cf = cc
	cg = d6
gb:
	ra = m.G1
	if cg != 0 {
		goto gc
	}
	hB = 1
gd:
	if hB != 0 {
		goto ge
	}
	d7 = cf
gf:
	re = m.G1
	if re == 0 {
		goto gg
	}
	hF = d7
	hG = cg
gh:
	d8 = hF
	d9 = hG
gi:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(b9 == 2) != 0 {
		goto gj
	}
gk:
	rj = m.G1
	if rj == 0 {
		goto gl
	}
	hH = d8
gm:
	ai = hH
e:
	rl = m.G1
	if rl == 0 {
		goto gn
	}
L:
	rv = m.G1
	if rv == 1 {
		e = aX
		f = s
		g = c
		h = aY
		i = R
		j = o
		k = n
		l = 17
		goto a
	}
	goto bj
fY:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 20
	qQ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(a0)))
	qS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	qU = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	qV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	y = qR
	hu = qV
	hv = qS
	d4 = qU
	d5 = qT
	goto fZ
s:
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = ee
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 4
	rr = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = ec
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru + 20
	goto L
f0:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	b9 = q2
	goto f1
f2:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	ca = hw
	cb = base.B2i32(hw&1074321408 == 0)
	goto f3
f4:
	hx = q4
	goto f5
f6:
	m.StepsLeft = b - 1
	Fn3983(m, y)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		ea = ca
		eb = cb
		ec = d4
		ed = d5
		ee = 0
		goto s
	}
	goto f7
f8:
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if G&8192 == 0 {
		ai = G
		goto e
	}
	if G&1073745920 == 0 {
		ai = G
		goto e
	}
	if y == 0 {
		ai = G
		goto e
	}
	if y&3 != 0 {
		ai = G
		goto e
	}
	if G&31 == 27 {
		ai = G
		goto e
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cc = G
	d6 = 1
	cd = base.B2i32(uint32(G&532676608) < 12582912)
	ce = q8
	goto f9
ga:
	if cd != 0 {
		d8 = cc
		d9 = d6
		goto gi
	}
	hz = 127
	hA = int32(uint32(cc)>>22) & hz
	cf = hA
	cg = base.B2i32(hA != hz)
	goto gb
gc:
	hB = ra
	goto gd
ge:
	rb = m.G1
	if base.B2i32(rb == 0)|base.B2i32(b9 == 1) != 0 {
		goto gp
	}
	hD = cf
gq:
	d7 = hD
	goto gf
gp:
	m.StepsLeft = b - 1
	rc = Fn604(m, y)
	a = m.M
	b = m.StepsLeft
	hC = 1
	rd = m.G1
	if rd == hC {
		ea = cf
		eb = cg
		ec = cd
		ed = ce
		ee = hC
		goto s
	}
	hD = rc
	goto gq
gg:
	m.StepsLeft = b - 1
	rf = Fn611(m, d7)
	a = m.M
	b = m.StepsLeft
	hE = rf + 12
	rg = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = hE
	hG = rg
	goto gh
gj:
	m.StepsLeft = b - 1
	Fn3975(m, y, ce, 0, d9)
	a = m.M
	b = m.StepsLeft
	ri = m.G1
	if ri == 1 {
		ea = d8
		eb = d9
		ec = cd
		ed = ce
		ee = 2
		goto s
	}
	goto gk
gl:
	rk = *(*int32)(unsafe.Add(a, uint32(y)))
	hH = rk
	goto gm
gn:
	*(*int32)(unsafe.Add(a, uint32(y))) = ai & -3145729
	goto L
bk:
	hI = *(*int32)(unsafe.Add(a, uint32(q)+60))
	ch = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	hJ = base.B2i32(c <= ch)
	if c <= ch {
		U = hI
		co = ch
		V = hJ
		W = o
		goto n
	}
	S = hI
	ci = ch
	ef = hJ
	goto bl
bm:
	cj = 0
	ry = m.G1
	if ry == 2 {
		goto gr
	}
	T = S
	hK = cj
	hL = cj
gs:
	rG = m.G1
	if rG == 2 {
		goto gt
	}
	hM = cj
gu:
	rN = m.G1
	if rN == 0 {
		goto gv
	}
	ck = hK
	eh = hL
	hO = cj
gw:
	rO = m.G1
	if rO == 0 {
		goto gx
	}
	ei = ck
	cl = eh
gy:
	rP = m.G1
	if cl != 0 {
		goto gz
	}
	hR = 1
gA:
	ej = 0
	rQ = m.G1
	if base.B2i32(rQ == ej)|base.B2i32(hM == ej) != 0 {
		goto gB
	}
	hS = ej
gC:
	if hS != 0 {
		goto gD
	}
	ek = ei
gE:
	rT = m.G1
	if rT == 0 {
		goto gF
	}
	hT = ek
	hU = cl
gG:
	el = hT
	hV = hU
gH:
	rX = m.G1
	if rX == 0 {
		goto gI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	sa = m.G1
	if sa == 1 {
		e = S
		f = s
		g = c
		h = ci
		i = ef
		j = o
		k = n
		l = 18
		goto a
	}
	a2 = cm
	goto bn
gr:
	rz = m.G2
	rA = m.G2
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(rz))) = rB - 12
	rC = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(rC)))
	rD = *(*int32)(unsafe.Add(a, uint32(eg)))
	rE = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	rF = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	T = rD
	hK = rE
	hL = rF
	goto gs
gJ:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = 0
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(em))) = T
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(em)+8)) = cl
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 12
	cm = 0
	goto k
gt:
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ - 4
	rK = m.G2
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	hM = rM
	goto gu
gv:
	hN = *(*int32)(unsafe.Add(a, uint32(T)))
	ck = hN
	eh = -13
	hO = base.B2i32(uint32(hN&532676608) < 12582912)
	goto gw
gx:
	if hO != 0 {
		el = ck
		hV = eh
		goto gH
	}
	hP = 127
	hQ = int32(uint32(ck)>>22) & hP
	ei = hQ
	cl = base.B2i32(hQ != hP)
	goto gy
gz:
	hR = rP
	goto gA
gB:
	hS = hR
	goto gC
gD:
	m.StepsLeft = b - 1
	rR = Fn604(m, T)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		goto gJ
	}
	ek = rR
	goto gE
gF:
	m.StepsLeft = b - 1
	rU = Fn611(m, ek)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(rU+12)))
	rW = *(*int32)(unsafe.Add(a, uint32(T)))
	hT = rW
	hU = -12 - rV
	goto gG
gI:
	if el&8192 == 0 {
		goto gK
	}
	if el&1073745920 != 0 {
		goto gL
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	cm = r0
	goto k
gK:
	m.StepsLeft = b - 1
	rY = Fn1436(m, T)
	a = m.M
	b = m.StepsLeft
	cm = rY + hV
	goto k
gL:
	rZ = *(*int32)(unsafe.Add(a, uint32(T+8)))
	cm = rZ
	goto k
bo:
	en = c - ci
	sc = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if uint32(en) <= uint32(a2-sc) {
		U = S
		co = en
		V = a2
		W = o
		goto n
	}
	cn = en
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn4053(m, S, cn)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
		e = S
		f = s
		g = c
		h = cn
		i = a2
		j = o
		k = n
		l = 19
		goto a
	}
	goto br
bs:
	sg = *(*int32)(unsafe.Add(a, uint32(q)+60))
	hW = sg
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = s
	si = *(*int32)(unsafe.Add(a, uint32(s+8)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = si
	hX = U + 12
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if sj&32 != 0 {
		goto gM
	}
	eo = hX
gN:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = eo
	cp = q + 32
	as = eo
	goto bv
gM:
	sk = *(*int32)(unsafe.Add(a, uint32(hX)))
	eo = sk
	goto gN
bw:
	hY = 0
	sm = m.G1
	if sm == 2 {
		goto gO
	}
	J = U
	eq = 1391
	er = cp
gP:
	su = m.G1
	if su == 2 {
		goto gQ
	}
	es = hY
gR:
	sB = m.G1
	if sB != 0 {
		goto gS
	}
	hZ = base.B2i32(J == 0)
gT:
	sC = m.G1
	if sC == 0 {
		goto gU
	}
gV:
	sE = m.G1
	h1 = 0
	if base.B2i32(sE == h1)|base.B2i32(es == h1) != 0 {
		goto gW
	}
	et = J
gX:
	sH = m.G1
	if sH == 0 {
		goto gY
	}
	h2 = et
gZ:
	sI = m.G1
	if sI == 0 {
		goto g0
	}
	eu = h2
g1:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(es == 1) != 0 {
		goto g2
	}
g3:
	sM = m.G1
	if sM == 0 {
		goto g4
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	sW = m.G1
	if sW == 1 {
		e = U
		f = s
		g = cp
		h = as
		i = V
		j = W
		k = n
		l = 20
		goto a
	}
	a3 = h6
	goto bx
gO:
	sn = m.G2
	so = m.G2
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = sp - 12
	sq = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(sq)))
	sr = *(*int32)(unsafe.Add(a, uint32(ep)))
	ss = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	st = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	J = sr
	eq = ss
	er = st
	goto gP
N:
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = h5
	sP = m.G2
	sQ = m.G2
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sP))) = sR + 4
	sS = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = h4
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = eq
	*(*int32)(unsafe.Add(a, uint32(ev)+8)) = er
	sT = m.G2
	sU = m.G2
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(sT))) = sV + 12
	h6 = 0
	goto M
gQ:
	sv = m.G2
	sw = m.G2
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(sv))) = sx - 4
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	es = sA
	goto gR
gS:
	hZ = hY
	goto gT
gU:
	if hZ != 0 {
		goto t
	}
	if J&3 != 0 {
		goto t
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	sD = base.B2i32(cq&31 == 27)
	if cq&524288 != 0 {
		goto g5
	}
	h0 = 1
g6:
	if h0 == 0 {
		h2 = J
		goto gZ
	}
	if cq&31 == 27 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cq | 524288
t:
	goto gV
g5:
	h0 = sD
	goto g6
gW:
	m.StepsLeft = b - 1
	sF = Fn1161(m, eq, er, 1393, J)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		h4 = J
		h5 = 0
		goto N
	}
	et = sF
	goto gX
gY:
	h6 = et
	goto M
g0:
	sJ = *(*int32)(unsafe.Add(a, _consts[43]))
	eu = sJ
	goto g1
g2:
	m.StepsLeft = b - 1
	Fn1016(m, eu, 16831346, 0)
	a = m.M
	b = m.StepsLeft
	h3 = 1
	sL = m.G1
	if sL == h3 {
		h4 = eu
		h5 = h3
		goto N
	}
	goto g3
g4:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	sY = base.B2i32(0 <= a3)
	if 0 <= a3 {
		eU = sY
		eV = s
		z = a3
		ak = as
		al = V
		K = W
		am = n
		goto x
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[40]))
	cr = base.B2i32(h7 != 6)
	a4 = h7
	goto bz
bA:
	if cr != 0 {
		goto bF
	}
	if aC != 0 {
		goto bB
	}
	s0 = *(*int32)(unsafe.Add(a, _consts[44]))
	fh = s0
	goto y
bC:
	m.StepsLeft = b - 1
	Fn1966(m, 0, 16827133)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		e = cr
		f = s
		g = a4
		h = as
		i = V
		j = W
		k = n
		l = 21
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	s5 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	cs = s5
	goto bH
bI:
	s7 = m.G1
	if s7 == 2 {
		goto g7
	}
	ct = 16826354
	ex = a4
	ey = cs
g8:
	tf = m.G1
	if tf == 2 {
		goto g9
	}
	ez = 0
ha:
	tm = m.G1
	h8 = 0
	if base.B2i32(tm == h8)|base.B2i32(ez == h8) != 0 {
		goto hb
	}
	eA = ct
hc:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(ez == 1) != 0 {
		goto hd
	}
he:
	tr = m.G1
	if tr == 0 {
		goto hf
	}
hg:
	tB = m.G1
	if tB == 1 {
		e = cs
		f = s
		g = a4
		h = as
		i = V
		j = W
		k = n
		l = 22
		goto a
	}
	goto bJ
g7:
	s8 = m.G2
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s8))) = ta - 12
	tb = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(tb)))
	tc = *(*int32)(unsafe.Add(a, uint32(ew)))
	td = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	te = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	ct = tc
	ex = td
	ey = te
	goto g8
O:
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tt))) = ib
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw + 4
	tx = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = ia
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(eB)+8)) = ey
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 12
	goto hg
g9:
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti - 4
	tj = m.G2
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	ez = tl
	goto ha
hb:
	m.StepsLeft = b - 1
	tn = Fn1115(m, ct, ex, ey)
	a = m.M
	b = m.StepsLeft
	to = m.G1
	if to == 1 {
		ia = ct
		ib = 0
		goto O
	}
	eA = tn
	goto hc
hd:
	m.StepsLeft = b - 1
	Fn1138(m, eA)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	tq = m.G1
	if tq == h9 {
		ia = eA
		ib = h9
		goto O
	}
	goto he
hf:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	tE = *(*int32)(unsafe.Add(a, _consts[14]))
	cv = tE
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1016(m, cv, 16821086, q)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		e = cv
		f = eC
		g = cu
		h = eD
		i = eE
		j = eF
		k = eG
		l = 23
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn1119(m, aj)
	a = m.M
	b = m.StepsLeft
	tJ = m.G1
	if tJ == 1 {
		e = at
		f = aj
		g = au
		h = av
		i = aw
		j = ax
		k = ay
		l = 24
		goto a
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	tM = *(*int32)(unsafe.Add(a, _consts[45]))
	cw = tM
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1016(m, cw, 16822976, 0)
	a = m.M
	b = m.StepsLeft
	tO = m.G1
	if tO == 1 {
		e = cw
		f = eH
		g = eI
		h = eJ
		i = eK
		j = eL
		k = eM
		l = 25
		goto a
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	cD = 0
	tR = m.G1
	if tR == 2 {
		goto hh
	}
	ie = cD
hi:
	tY = m.G1
	if tY == 2 {
		goto hj
	}
	ig = cD
hk:
	t5 = m.G1
	if t5 == 0 {
		goto hl
	}
	im = cD
	cE = ie
	cF = cD
hm:
	t7 = m.G1
	if t7 == 0 {
		goto hn
	}
ho:
	ud = m.G1
	ip = 0
	if base.B2i32(ud == ip)|base.B2i32(ig == ip) != 0 {
		goto hp
	}
u:
	uq = m.G1
	if uq == 1 {
		e = eN
		f = cx
		g = cy
		h = cz
		i = cA
		j = cB
		k = cC
		l = 26
		goto a
	}
	goto b2
hh:
	tS = m.G2
	tT = m.G2
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = tU - 4
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	ie = tX
	goto hi
hq:
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = 0
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ir = 4
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk + ir
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	*(*int32)(unsafe.Add(a, uint32(um))) = cE
	un = m.G2
	uo = m.G2
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	*(*int32)(unsafe.Add(a, uint32(un))) = up + ir
	goto u
hj:
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 - 4
	t2 = m.G2
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	ig = t4
	goto hk
hl:
	ih = *(*int32)(unsafe.Add(a, _consts[13]))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+28)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+72)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik&8192 != 0 {
		goto hr
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	il = t6
hs:
	im = il
	cE = ii
	cF = ih
	goto hm
hr:
	il = int32(uint32(ik)>>15) & 127
	goto hs
hn:
	if im == 0 {
		goto ht
	}
	in = cE + 52
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	ub = ua & 191
	*(*uint8)(unsafe.Add(a, uint32(in))) = uint8(ub)
	io = cF + 16
	uc = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = uc | 2
hu:
	goto ho
ht:
	t8 = *(*int32)(unsafe.Add(a, uint32(cF+16)))
	t9 = *(*int32)(unsafe.Add(a, uint32(cF+20)))
	if t8&(t9^-1) != 0 {
		goto hu
	}
	goto u
hp:
	iq = 1
	m.StepsLeft = b - 1
	ue = Fn4380(m, cE, iq)
	a = m.M
	b = m.StepsLeft
	uf = m.G1
	if uf == iq {
		goto hq
	}
	goto u
b3:
	us = *(*int32)(unsafe.Add(a, _consts[45]))
	cG = us
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn1016(m, cG, 17111888, 0)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		e = cG
		f = cx
		g = cy
		h = cz
		i = cA
		j = cB
		k = cC
		l = 27
		goto a
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ux = *(*int32)(unsafe.Add(a, _consts[45]))
	cH = ux
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1016(m, cH, 16873023, 0)
	a = m.M
	b = m.StepsLeft
	uz = m.G1
	if uz == 1 {
		e = cH
		f = eO
		g = eP
		h = eQ
		i = eR
		j = eS
		k = eT
		l = 28
		goto a
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	it = *(*int32)(unsafe.Add(a, uint32(q)+60))
	uC = *(*int32)(unsafe.Add(a, uint32(it+8)))
	az = base.B2i32(z == uC)
	B = it
	goto cf
cg:
	iu = uD
	goto ch
ci:
	a5 = 0
	uF = m.G1
	if uF == 2 {
		goto hv
	}
	A = B
	iv = a5
	iw = a5
	eW = a5
	eX = a5
hw:
	uP = m.G1
	if uP == 2 {
		goto hx
	}
	cI = a5
hy:
	uW = m.G1
	if uW == 0 {
		goto hz
	}
	cJ = iv
	cK = iw
hA:
	uX = m.G1
	if cK != 0 {
		goto hB
	}
	iy = 1
hC:
	if iy == 0 {
		an = cJ
		goto f
	}
	uY = m.G1
	iz = 0
	if base.B2i32(uY == iz)|base.B2i32(cI == iz) != 0 {
		goto hD
	}
hE:
	u0 = m.G1
	if u0 == 0 {
		goto hF
	}
	cL = cJ
	eY = cK
	cM = eW
	cN = eX
hG:
	u2 = m.G1
	if u2 == 0 {
		goto hH
	}
	cO = cL
	cP = eY
hI:
	u3 = m.G1
	if cP != 0 {
		goto hJ
	}
	iC = 1
hK:
	if iC != 0 {
		goto hL
	}
	eZ = cO
hM:
	u7 = m.G1
	if u7 == 0 {
		goto hN
	}
	iG = eZ
	iH = cP
hO:
	e0 = iG
	e1 = iH
hP:
	va = m.G1
	if base.B2i32(va == 0)|base.B2i32(cI == 2) != 0 {
		goto hQ
	}
hR:
	vc = m.G1
	if vc == 0 {
		goto hS
	}
	iI = e0
hT:
	an = iI
f:
	ve = m.G1
	if ve == 0 {
		goto hU
	}
P:
	vo = m.G1
	if vo == 1 {
		e = az
		f = B
		g = z
		h = ak
		i = al
		j = K
		k = am
		l = 29
		goto a
	}
	goto cj
hv:
	uG = m.G2
	uH = m.G2
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	*(*int32)(unsafe.Add(a, uint32(uG))) = uI - 20
	uJ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uK = *(*int32)(unsafe.Add(a, uint32(a6)))
	uL = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	uN = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	uO = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	A = uK
	iv = uO
	iw = uL
	eW = uN
	eX = uM
	goto hw
v:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = e6
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = A
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = e4
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 20
	goto P
hx:
	uQ = m.G2
	uR = m.G2
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	*(*int32)(unsafe.Add(a, uint32(uQ))) = uS - 4
	uT = m.G2
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	cI = uV
	goto hy
hz:
	ix = *(*int32)(unsafe.Add(a, uint32(A)))
	cJ = ix
	cK = base.B2i32(ix&1074321408 == 0)
	goto hA
hB:
	iy = uX
	goto hC
hD:
	m.StepsLeft = b - 1
	Fn3983(m, A)
	a = m.M
	b = m.StepsLeft
	uZ = m.G1
	if uZ == 1 {
		e2 = cJ
		e3 = cK
		e4 = eW
		e5 = eX
		e6 = 0
		goto v
	}
	goto hE
hF:
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if H&8192 == 0 {
		an = H
		goto f
	}
	if H&1073745920 == 0 {
		an = H
		goto f
	}
	if A == 0 {
		an = H
		goto f
	}
	if A&3 != 0 {
		an = H
		goto f
	}
	if H&31 == 27 {
		an = H
		goto f
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	cL = H
	eY = 1
	cM = base.B2i32(uint32(H&532676608) < 12582912)
	cN = u1
	goto hG
hH:
	if cM != 0 {
		e0 = cL
		e1 = eY
		goto hP
	}
	iA = 127
	iB = int32(uint32(cL)>>22) & iA
	cO = iB
	cP = base.B2i32(iB != iA)
	goto hI
hJ:
	iC = u3
	goto hK
hL:
	u4 = m.G1
	if base.B2i32(u4 == 0)|base.B2i32(cI == 1) != 0 {
		goto hV
	}
	iE = cO
hW:
	eZ = iE
	goto hM
hV:
	m.StepsLeft = b - 1
	u5 = Fn604(m, A)
	a = m.M
	b = m.StepsLeft
	iD = 1
	u6 = m.G1
	if u6 == iD {
		e2 = cO
		e3 = cP
		e4 = cM
		e5 = cN
		e6 = iD
		goto v
	}
	iE = u5
	goto hW
hN:
	m.StepsLeft = b - 1
	u8 = Fn611(m, eZ)
	a = m.M
	b = m.StepsLeft
	iF = u8 + 12
	u9 = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = iF
	iH = u9
	goto hO
hQ:
	m.StepsLeft = b - 1
	Fn3975(m, A, cN, 0, e1)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		e2 = e0
		e3 = e1
		e4 = cM
		e5 = cN
		e6 = 2
		goto v
	}
	goto hR
hS:
	vd = *(*int32)(unsafe.Add(a, uint32(A)))
	iI = vd
	goto hT
hU:
	*(*int32)(unsafe.Add(a, uint32(A))) = an & -3145729
	goto P
ck:
	m.StepsLeft = b - 1
	Fn4015(m, B, z)
	a = m.M
	b = m.StepsLeft
	vq = m.G1
	if vq == 1 {
		e = az
		f = B
		g = z
		h = ak
		i = al
		j = K
		k = am
		l = 30
		goto a
	}
	goto cl
cm:
	iJ = base.B2i32(K == 0)
	if K == 0 {
		cU = iJ
		goto o
	}
	e7 = iJ
	goto cn
co:
	cQ = 0
	vt = m.G1
	if vt == 2 {
		goto hX
	}
	X = B
	iK = cQ
	iL = cQ
hY:
	vB = m.G1
	if vB == 2 {
		goto hZ
	}
	iM = cQ
h0:
	vI = m.G1
	if vI == 0 {
		goto h1
	}
	cR = iK
	e9 = iL
	iO = cQ
h2:
	vJ = m.G1
	if vJ == 0 {
		goto h3
	}
	fa = cR
	cS = e9
h4:
	vK = m.G1
	if cS != 0 {
		goto h5
	}
	iR = 1
h6:
	fb = 0
	vL = m.G1
	if base.B2i32(vL == fb)|base.B2i32(iM == fb) != 0 {
		goto h7
	}
	iS = fb
h8:
	if iS != 0 {
		goto h9
	}
	fc = fa
ia:
	vO = m.G1
	if vO == 0 {
		goto ib
	}
	iT = fc
	iU = cS
ic:
	fd = iT
	iV = iU
id:
	vS = m.G1
	if vS == 0 {
		goto ie
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	v5 = m.G1
	if v5 == 1 {
		e = e7
		f = B
		g = z
		h = ak
		i = al
		j = K
		k = am
		l = 31
		goto a
	}
	a8 = cT
	goto cp
hX:
	vu = m.G2
	vv = m.G2
	vw = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vu))) = vw - 12
	vx = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(vx)))
	vy = *(*int32)(unsafe.Add(a, uint32(e8)))
	vz = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	X = vy
	iK = vz
	iL = vA
	goto hY
ig:
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = 0
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 + 4
	v1 = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = X
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = cS
	v2 = m.G2
	v3 = m.G2
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = v4 + 12
	cT = 0
	goto l
hZ:
	vC = m.G2
	vD = m.G2
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	*(*int32)(unsafe.Add(a, uint32(vC))) = vE - 4
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	iM = vH
	goto h0
h1:
	iN = *(*int32)(unsafe.Add(a, uint32(X)))
	cR = iN
	e9 = -13
	iO = base.B2i32(uint32(iN&532676608) < 12582912)
	goto h2
h3:
	if iO != 0 {
		fd = cR
		iV = e9
		goto id
	}
	iP = 127
	iQ = int32(uint32(cR)>>22) & iP
	fa = iQ
	cS = base.B2i32(iQ != iP)
	goto h4
h5:
	iR = vK
	goto h6
h7:
	iS = iR
	goto h8
h9:
	m.StepsLeft = b - 1
	vM = Fn604(m, X)
	a = m.M
	b = m.StepsLeft
	vN = m.G1
	if vN == 1 {
		goto ig
	}
	fc = vM
	goto ia
ib:
	m.StepsLeft = b - 1
	vP = Fn611(m, fc)
	a = m.M
	b = m.StepsLeft
	vQ = *(*int32)(unsafe.Add(a, uint32(vP+12)))
	vR = *(*int32)(unsafe.Add(a, uint32(X)))
	iT = vR
	iU = -12 - vQ
	goto ic
ie:
	if fd&8192 == 0 {
		goto ih
	}
	if fd&1073745920 != 0 {
		goto ii
	}
	vV = *(*int32)(unsafe.Add(a, uint32(X+16)))
	cT = vV
	goto l
ih:
	m.StepsLeft = b - 1
	vT = Fn1436(m, X)
	a = m.M
	b = m.StepsLeft
	cT = vT + iV
	goto l
ii:
	vU = *(*int32)(unsafe.Add(a, uint32(X+8)))
	cT = vU
	goto l
cq:
	m.StepsLeft = b - 1
	v8 = Fn3980(m, B, z)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		e = a8
		f = B
		g = z
		h = ak
		i = al
		j = K
		k = am
		l = 32
		goto a
	}
	goto cr
cs:
	if z != 0 {
		aA = B
		goto g
	}
	iW = 2
	if aC == 0 {
		fh = iW
		goto y
	}
	ff = iW
	goto ct
cu:
	iX = 0
	wc = m.G1
	if wc == 2 {
		goto ij
	}
	iY = iX
ik:
	wj = m.G1
	if wj == 2 {
		goto il
	}
	iZ = iX
im:
	wq = m.G1
	if wq == 0 {
		goto in
	}
	fg = iY
io:
	ws = m.G1
	i0 = 0
	if base.B2i32(ws == i0)|base.B2i32(iZ == i0) != 0 {
		goto ip
	}
iq:
	wu = m.G1
	if wu == 0 {
		goto ir
	}
is:
	wF = m.G1
	if wF == 1 {
		e = cU
		f = ff
		g = z
		h = ak
		i = al
		j = K
		k = am
		l = 33
		goto a
	}
	goto cv
ij:
	wd = m.G2
	we = m.G2
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(wd))) = wf - 4
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)))
	iY = wi
	goto ik
it:
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = i1
	wx = m.G2
	wy = m.G2
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	i2 = 4
	*(*int32)(unsafe.Add(a, uint32(wx))) = wz + i2
	wA = m.G2
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	*(*int32)(unsafe.Add(a, uint32(wB))) = fg
	wC = m.G2
	wD = m.G2
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wC))) = wE + i2
	goto is
il:
	wk = m.G2
	wl = m.G2
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	*(*int32)(unsafe.Add(a, uint32(wk))) = wm - 4
	wn = m.G2
	wo = *(*int32)(unsafe.Add(a, uint32(wn)))
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	iZ = wp
	goto im
in:
	wr = *(*int32)(unsafe.Add(a, _consts[46]))
	fg = wr
	goto io
ip:
	i1 = 0
	m.StepsLeft = b - 1
	Fn1016(m, fg, 16860395, i1)
	a = m.M
	b = m.StepsLeft
	wt = m.G1
	if wt == 1 {
		goto it
	}
	goto iq
ir:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	i3 = aA
	goto cy
cz:
	m.G0 = q - -64
	m.StepsLeft = b
	return fh
}
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cJ, cK, cL, cM, cN, A, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, i, y, am, P, e, V, g, bD, bE int32
	var bF, W, an, ao, X, Y, bG, c4, c5, c6, c7, c8, c9, da, j, db int32
	var dc, bH, bI, bJ, ap, K, k, aL, dd, de, bK, bL, df, dg, bM, dh int32
	var di, aq, aM, aN, c, d, dj, bN, dk, dl, h, dm, dn, do, aO, aP int32
	var bO, bP, aQ, ar, Q, as, Z, dp, aR, bQ, aS, at, au, dq, aT, dr int32
	var ds, L, dt, bR, aU, bS, bT, av, aw, bU, du, N, bV, aV, bW, bX int32
	var bY, dv, bZ, b0, aW, dw, b1, b2, f, R, aa, ab, H, dx, b3, dy int32
	var dz, dA, dB, dC, ax, dD, b4, dE, dF, ac, dG, b5, aX, b6, b7, b8 int32
	var aY, aZ, a0, dH, b9, dI, dJ, ad, dK, a1, a2, ay, z, a3, dL, ca int32
	var dM, dN, ae, dO, a4, az, a5, dP, cb, dQ, dR, O, dS, a6, aA, dT int32
	var cc, dU, cd, dV, dW, af, dX, a7, aB, a8, dY, ce, dZ, d0, ag, d1 int32
	var a9, ba, d2, cf, bb, aC, aD, d3, cg, d4, d5, ah, d6, ch, ci, cj int32
	var bc, bd, d7, aE, d8, ck, d9, ea, aF, eb, cl, be, ec, cm, cn, co int32
	var bf, cp, D, E, ed, ee, C, I, ef, eg, aG, eh, ei, ej, ai, ek int32
	var cq, el, em, bg, en, eo, cr, ep, aH, eq, aj, er, cs, es, et, bh int32
	var eu, ct, bi, ev, aI, ew, cu, ex, ey, S, ez, bj, cv, cw, bk, bl int32
	var eA, cx, eB, eC, cy, cz, T, cA, eD, bm, bn, U, bo, F, eE, cB int32
	var eF, eG, J, eH, cC, bp, cD, aJ, eI, cE, eJ, cF, eK, eL, ak, eM int32
	var bq, cG, br, bs, eN, cH, eO, eP, al, eQ, cI, bt, bu, bv, bw, bx int32
	var aK, by, bz, bA, bB, bC, eR, eS, eT, eU, l, n, o, p, q, r int32
	var s, t, u, v, w, x, eV, eW, eX, eY, eZ, e0, B, e1, e2, e3 int32
	G = 0
	cJ = m.G1
	if cJ == 2 {
		goto c
	}
	i = l0
	y = l1
	am = l2
	P = l3
	e = l4
	V = l5
	g = l6
	bD = G
	bE = G
	bF = G
	W = G
	an = G
	ao = G
	X = G
	Y = G
	bG = G
d:
	c4 = m.G1
	if c4 == 2 {
		goto e
	}
	j = G
f:
	db = m.G1
	if db == 0 {
		goto g
	}
	ap = bD
	K = bE
	k = bF
	aL = bG
h:
	dd = m.G1
	if dd == 0 {
		goto i
	}
	aq = P
	aM = ap
	aN = K
	c = an
	d = ao
j:
	dj = m.G1
	bN = 0
	if base.B2i32(dj == bN)|base.B2i32(j == bN) != 0 {
		goto k
	}
	h = Y
l:
	dm = m.G1
	if dm == 0 {
		goto m
	}
	aQ = aq
	ar = aM
	Q = aN
	as = W
	Z = X
n:
	dp = m.G1
	if dp == 0 {
		goto o
	}
	at = aQ
	au = Q
p:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	L = at
r:
	dt = m.G1
	if dt == 0 {
		goto s
	}
	bS = ar
	bT = au
t:
	av = L
	aw = bS
	bU = bT
u:
	du = m.G1
	if du == 0 {
		goto v
	}
	f = av
	R = aw
	aa = bU
	ab = as
	H = Z
w:
	dx = m.G1
	if R != 0 {
		goto x
	}
	b3 = 1
y:
	if b3 != 0 {
		goto z
	}
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	ax = aa
C:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	ac = ax
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	b7 = R
	b8 = ab
G:
	aY = b7
	aZ = ac
	a0 = b8
H:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	ad = aY
J:
	dK = m.G1
	if dK == 0 {
		goto K
	}
	ay = ad
	z = aZ
	a3 = a0
L:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	ae = ay
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	az = ae
	a5 = a3
P:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 6) != 0 {
		goto Q
	}
	O = az
R:
	dS = m.G1
	if dS == 0 {
		goto S
	}
	aA = a5
T:
	dT = m.G1
	if V != 0 {
		goto U
	}
	cc = 1
V:
	if cc != 0 {
		goto W
	}
	cj = O
	bc = aA
	bd = H
X:
	d7 = m.G1
	if d7 == 0 {
		goto Y
	}
	aE = cj
Z:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 10) != 0 {
		goto aa
	}
	aF = aE
ab:
	eb = m.G1
	if eb == 0 {
		goto ac
	}
	cn = z
	co = bd
ad:
	bf = aF
	cp = cn
	D = bc
	E = co
ae:
	ed = m.G1
	if ed == 0 {
		goto af
	}
	C = bf
	I = cp
ag:
	ef = m.G1
	if ef == 0 {
		goto ah
	}
	aG = y
ai:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 11) != 0 {
		goto aj
	}
	ai = aG
ak:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(j == 12) != 0 {
		goto al
	}
am:
	em = m.G1
	if em == 0 {
		cr = ai
		goto an
	}
	bg = ai
ao:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(j == 13) != 0 {
		goto ap
	}
aq:
	cr = bg
an:
	ep = m.G1
	if ep != 0 {
		goto ar
	}
	aH = base.B2i32(V == 0)
as:
	eq = m.G1
	if eq == 0 {
		goto at
	}
	aj = aH
au:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(j == 14) != 0 {
		goto av
	}
	bh = g
aw:
	eu = m.G1
	if eu == 0 {
		cz = aj
		T = bh
		cA = I
		goto ax
	}
	ct = aj
	bi = bh
ay:
	ev = m.G1
	if ev == 0 {
		goto az
	}
	aI = ct
aA:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 15) != 0 {
		goto aB
	}
	S = I
aC:
	ez = m.G1
	if ez == 0 {
		goto aD
	}
	bk = aI
	bl = bi
aE:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 16) != 0 {
		goto aF
	}
	cy = bl
aG:
	cz = bk
	T = cy
	cA = S
ax:
	eD = m.G1
	if eD == 0 {
		goto aH
	}
	U = cz
	bo = e
	F = cA
aI:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 17) != 0 {
		goto aJ
	}
	J = bo
aK:
	eH = m.G1
	if eH == 0 {
		goto aL
	}
	aJ = T
aM:
	eI = m.G1
	if V != 0 {
		goto aN
	}
	cE = 1
aO:
	if cE != 0 {
		goto aP
	}
	br = f
	bs = J
aQ:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(j == 19) != 0 {
		goto aR
	}
	al = br
aS:
	eQ = m.G1
	if eQ == 0 {
		goto aT
	}
	bt = U
	bu = al
	bv = bs
	bw = aJ
	bx = C
	aK = F
	by = D
	bz = c
	bA = d
	bB = E
	bC = h
b:
	eR = m.G1
	if eR == 0 {
		goto aU
	}
aV:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(j == 20) != 0 {
		goto aW
	}
aX:
	eU = m.G1
	if eU == 0 {
		goto aY
	}
	m.StepsLeft = b
	return
c:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + -64
	cN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+60))
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = cO
	y = c3
	am = cP
	P = cQ
	e = cR
	V = cS
	g = cT
	bD = cV
	bE = cU
	bF = cW
	W = cX
	an = cY
	ao = cZ
	X = c0
	Y = c1
	bG = c2
	goto d
a:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = x
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - -64
	m.StepsLeft = b
	return
e:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	j = da
	goto f
g:
	dc = m.G0
	bH = dc - 144
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	ap = base.B2i32(bJ == 0)
	K = bJ
	k = bH
	aL = bI
	goto h
i:
	if ap != 0 {
		bt = y
		bu = P
		bv = e
		bw = g
		bx = ap
		aK = K
		by = W
		bz = an
		bA = ao
		bB = X
		bC = Y
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(g+44)))
	bK = *(*int32)(unsafe.Add(a, uint32(de+324)))
	bL = base.B2i32(uint32(bK) < uint32(K))
	if uint32(bK) < uint32(K) {
		bt = y
		bu = P
		bv = e
		bw = g
		bx = bL
		aK = K
		by = W
		bz = an
		bA = ao
		bB = X
		bC = Y
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	bM = K << 2
	dh = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	di = *(*int32)(unsafe.Add(a, uint32(bM+dh-4)))
	aq = di
	aM = bL
	aN = bM
	c = df
	d = dg
	goto j
k:
	m.StepsLeft = b - 1
	dk = Fn4347(m, aq)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		l = y
		n = aq
		o = e
		p = g
		q = aM
		r = aN
		s = W
		t = c
		u = d
		v = X
		w = Y
		x = 0
		goto a
	}
	h = dk
	goto l
m:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if dn&4 != 0 {
		goto aZ
	}
	aO = 0
a0:
	aP = *(*int32)(unsafe.Add(a, uint32(aO+32)))
	bO = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	aQ = base.B2i32(uint32(bP) < uint32(bO+36))
	ar = bO
	Q = bP
	as = aO
	Z = aP
	goto n
aZ:
	do = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aO = do
	goto a0
o:
	if aQ == 0 {
		goto a1
	}
	if uint32(Q) <= 35 {
		goto a2
	}
	aS = Q
a3:
	at = aS + 12
	au = aS
	goto p
a1:
	av = Z
	aw = ar
	bU = Q
	goto u
a2:
	aR = Q
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = aR << 1
	if uint32(aR) < 18 {
		aR = bQ
		goto a4
	}
	aS = bQ
	goto a3
q:
	aT = 1
	m.StepsLeft = b - 1
	dr = Fn1544(m, at, aT)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == aT {
		l = y
		n = at
		o = e
		p = g
		q = ar
		r = au
		s = as
		t = c
		u = d
		v = Z
		w = h
		x = aT
		goto a
	}
	L = dr
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(as+32))) = L
	*(*int32)(unsafe.Add(a, uint32(L+8))) = au
	bR = L + 4
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = aU
	*(*int32)(unsafe.Add(a, uint32(L))) = aU
	bS = aU
	bT = bR
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(av+4))) = aw + 36
	N = av + aw
	bV = 16
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(N+bV))) = aV
	bW = 12
	bX = N + bW
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	dv = *(*int32)(unsafe.Add(a, uint32(i+bW)))
	bZ = dv + 56
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 + bY
	aW = N + 44
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	b1 = dw & 240
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(N+40))) = aV
	*(*int64)(unsafe.Add(a, uint32(N+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(N+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(N+24))) = b0
	b2 = *(*int32)(unsafe.Add(a, uint32(aL+bV)))
	f = bX
	R = base.B2i32(b2 == aV)
	aa = b2
	ab = aW
	H = b1
	goto w
x:
	b3 = dx
	goto y
z:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 2) != 0 {
		goto a5
	}
a6:
	dA = m.G1
	if dA == 0 {
		aY = R
		aZ = aa
		a0 = ab
		goto H
	}
	goto A
a5:
	m.StepsLeft = b - 1
	Fn2271(m, i, aa, e, 0, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		l = y
		n = f
		o = e
		p = g
		q = R
		r = aa
		s = ab
		t = c
		u = d
		v = H
		w = h
		x = 2
		goto a
	}
	goto a6
B:
	dC = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = dC
	ax = k + 128
	goto C
D:
	b4 = 1
	m.StepsLeft = b - 1
	dE = Fn2247(m, i, d, c, 19, b4, ax)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == b4 {
		l = y
		n = f
		o = e
		p = g
		q = R
		r = ax
		s = ab
		t = c
		u = d
		v = H
		w = h
		x = 3
		goto a
	}
	ac = dE
	goto E
F:
	b5 = e + 12
	aX = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = aX
	*(*int32)(unsafe.Add(a, uint32(b5))) = ac
	b6 = aX + 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = ac
	b7 = b6
	b8 = aX
	goto G
I:
	b9 = 0
	m.StepsLeft = b - 1
	dI = Fn2244(m, i, d, c, 40, b9, b9)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		l = y
		n = f
		o = e
		p = g
		q = aY
		r = aZ
		s = a0
		t = c
		u = d
		v = H
		w = h
		x = 4
		goto a
	}
	ad = dI
	goto J
K:
	a1 = e + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = ad
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 6
	ay = k + 112
	z = a1
	a3 = a2
	goto L
M:
	ca = 1
	m.StepsLeft = b - 1
	dM = Fn2247(m, i, d, c, 19, ca, ay)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == ca {
		l = y
		n = f
		o = e
		p = g
		q = ay
		r = z
		s = a3
		t = c
		u = d
		v = H
		w = h
		x = 5
		goto a
	}
	ae = dM
	goto N
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = a4
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = h
	az = k + 96
	a5 = a4
	goto P
Q:
	cb = 1
	m.StepsLeft = b - 1
	dQ = Fn2247(m, i, d, c, 13, cb, az)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == cb {
		l = y
		n = f
		o = e
		p = g
		q = az
		r = z
		s = a5
		t = c
		u = d
		v = H
		w = h
		x = 6
		goto a
	}
	O = dQ
	goto R
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(O+8))) = a6
	*(*int32)(unsafe.Add(a, uint32(z))) = O
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = O
	aA = a6
	goto T
U:
	cc = dT
	goto V
W:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 7) != 0 {
		goto a7
	}
	af = O
a8:
	dX = m.G1
	if dX == 0 {
		goto a9
	}
	aB = af
	a8 = aA
ba:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 8) != 0 {
		goto bb
	}
	ag = aB
bc:
	d1 = m.G1
	if d1 == 0 {
		goto bd
	}
	bb = ag
	aC = a8
	aD = H
be:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 9) != 0 {
		goto bf
	}
	ah = bb
bg:
	d6 = m.G1
	if d6 == 0 {
		goto bh
	}
	cj = ah
	bc = aC
	bd = aD
	goto X
a7:
	cd = 0
	m.StepsLeft = b - 1
	dV = Fn2244(m, i, d, c, 40, cd, cd)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		l = y
		n = f
		o = e
		p = g
		q = O
		r = z
		s = aA
		t = c
		u = d
		v = H
		w = h
		x = 7
		goto a
	}
	af = dV
	goto a8
a9:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = af
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = f
	aB = k + 80
	a8 = a7
	goto ba
bb:
	ce = 1
	m.StepsLeft = b - 1
	dZ = Fn2247(m, i, d, c, 73, ce, aB)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == ce {
		l = y
		n = f
		o = e
		p = g
		q = aB
		r = z
		s = a8
		t = c
		u = d
		v = H
		w = h
		x = 8
		goto a
	}
	ag = dZ
	goto bc
bd:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = a9
	*(*int32)(unsafe.Add(a, uint32(z))) = ag
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = ag
	ba = f + 28
	d2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	cf = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cf
	bb = ba
	aC = a9
	aD = cf
	goto be
bf:
	cg = 0
	m.StepsLeft = b - 1
	d4 = Fn2244(m, i, d, c, 39, cg, cg)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		l = y
		n = f
		o = e
		p = g
		q = bb
		r = z
		s = aC
		t = c
		u = d
		v = aD
		w = h
		x = 9
		goto a
	}
	ah = d4
	goto bg
bh:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = ch
	ci = ch + 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ah
	bf = ah
	cp = ci
	D = aC
	E = aD
	goto ae
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = f
	aE = k - -64
	goto Z
aa:
	ck = 1
	m.StepsLeft = b - 1
	d9 = Fn2247(m, i, d, c, 73, ck, aE)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == ck {
		l = y
		n = f
		o = e
		p = g
		q = aE
		r = z
		s = bc
		t = c
		u = d
		v = bd
		w = h
		x = 10
		goto a
	}
	aF = d9
	goto ab
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = cl
	*(*int32)(unsafe.Add(a, uint32(cl+4))) = aF
	be = f + 28
	ec = *(*int32)(unsafe.Add(a, uint32(be)))
	cm = ec + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = cm
	cn = be
	co = cm
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bf
	ee = *(*int32)(unsafe.Add(a, uint32(y+28)))
	C = base.B2i32(am == 0)
	I = ee
	goto ag
ah:
	if C != 0 {
		bg = y
		goto ao
	}
	eg = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aG = eg
	goto ai
aj:
	m.StepsLeft = b - 1
	ei = Fn2409(m, aG, g)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		l = aG
		n = f
		o = e
		p = g
		q = C
		r = I
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 11
		goto a
	}
	ai = ei
	goto ak
al:
	cq = 1
	m.StepsLeft = b - 1
	Fn2410(m, i, I, am, ai, e, g, cq)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == cq {
		l = ai
		n = f
		o = e
		p = g
		q = C
		r = I
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 12
		goto a
	}
	goto am
ap:
	m.StepsLeft = b - 1
	Fn2271(m, i, I, e, 0, g)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		l = bg
		n = f
		o = e
		p = g
		q = C
		r = I
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 13
		goto a
	}
	goto aq
ar:
	aH = cr
	goto as
at:
	if aH != 0 {
		ct = aH
		bi = g
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 3
	aj = k + 32
	goto au
av:
	cs = 1
	m.StepsLeft = b - 1
	es = Fn2247(m, i, d, c, 44, cs, aj)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == cs {
		l = aj
		n = f
		o = e
		p = g
		q = C
		r = I
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 14
		goto a
	}
	bh = es
	goto aw
az:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 5
	aI = k + 48
	goto aA
aB:
	cu = 1
	m.StepsLeft = b - 1
	ex = Fn2247(m, i, d, c, 41, cu, aI)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cu {
		l = aI
		n = f
		o = e
		p = bi
		q = C
		r = I
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 15
		goto a
	}
	S = ex
	goto aC
aD:
	bj = e + 12
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = cv
	*(*int32)(unsafe.Add(a, uint32(bj))) = S
	cw = cv + 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = S
	bk = cw
	bl = bj
	goto aE
aF:
	cx = 0
	m.StepsLeft = b - 1
	eB = Fn2244(m, i, d, c, 42, cx, cx)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		l = bk
		n = f
		o = e
		p = bl
		q = C
		r = S
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 16
		goto a
	}
	cy = eB
	goto aG
aH:
	bm = e + 12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(bm))) = T
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = T
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = h
	U = k + 16
	bo = bn
	F = bm
	goto aI
aJ:
	cB = 1
	m.StepsLeft = b - 1
	eF = Fn2247(m, i, d, c, 14, cB, U)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == cB {
		l = U
		n = f
		o = bo
		p = T
		q = C
		r = F
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 17
		goto a
	}
	J = eF
	goto aK
aL:
	cC = 8
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(J+cC))) = bp
	cD = 4
	*(*int32)(unsafe.Add(a, uint32(bp+cD))) = J
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	*(*int32)(unsafe.Add(a, uint32(f+cC))) = J
	*(*int32)(unsafe.Add(a, uint32(J+cD))) = f
	aJ = bp
	goto aM
aN:
	cE = eI
	goto aO
aP:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 18) != 0 {
		goto bi
	}
	ak = f
bj:
	eM = m.G1
	if eM == 0 {
		goto bk
	}
	cG = J
bl:
	br = ak
	bs = cG
	goto aQ
bi:
	cF = 0
	m.StepsLeft = b - 1
	eK = Fn2244(m, i, d, c, 42, cF, cF)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		l = U
		n = f
		o = J
		p = aJ
		q = C
		r = F
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 18
		goto a
	}
	ak = eK
	goto bj
bk:
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = bq
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(bq+4))) = ak
	cG = bq
	goto bl
aR:
	cH = 0
	m.StepsLeft = b - 1
	eO = Fn2244(m, i, d, c, 39, cH, cH)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		l = U
		n = br
		o = bs
		p = aJ
		q = C
		r = F
		s = D
		t = c
		u = d
		v = E
		w = h
		x = 19
		goto a
	}
	al = eO
	goto aS
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = cI
	*(*int32)(unsafe.Add(a, uint32(F))) = al
	*(*int32)(unsafe.Add(a, uint32(cI+4))) = al
	m.G0 = k + 144
	m.StepsLeft = b
	return
aU:
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1035(m, 16781671, k)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		l = bt
		n = bu
		o = bv
		p = bw
		q = bx
		r = aK
		s = by
		t = bz
		u = bA
		v = bB
		w = bC
		x = 20
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cW, cX, cY, cZ, c0, D, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, c, n, ao, R, f, ap, g, bK, ab int32
	var bL, ac, bM, ad, aq, ar, ae, dh, di, dj, dk, dl, dm, dn, o, do int32
	var dp, bN, bO, I, af, k, dq, dr, ds, dt, du, bP, dv, as, aR, d int32
	var e, dw, bQ, dx, dy, i, dz, dA, dB, aS, aT, bR, bS, bT, aU, S int32
	var at, au, ag, av, dC, aV, bU, aW, aw, ax, dD, aX, dE, dF, J, dG int32
	var bV, bW, aY, bX, bY, bZ, ay, b0, b1, az, dH, b2, aZ, K, b3, b4 int32
	var b5, b6, dI, b7, b8, b9, dJ, dK, dL, dM, a0, a1, ca, cb, a2, T int32
	var aA, U, aB, j, dN, a3, cc, a4, aC, aD, dO, cd, dP, dQ, L, dR int32
	var ce, cf, a5, cg, ch, ci, aE, cj, aF, ck, dS, N, cl, cm, cn, co int32
	var dT, cp, a6, cq, a7, dU, cr, h, a8, a9, ba, bb, dV, cs, dW, dX int32
	var V, dY, bc, bd, l, aG, be, dZ, d0, d1, W, d2, bf, aH, bg, d3 int32
	var ct, d4, d5, ah, d6, bh, bi, d7, ai, X, aj, d8, d9, ea, cu, eb int32
	var cv, ec, ed, Y, ee, bj, aI, bk, ef, cw, eg, eh, ak, ei, bl, bm int32
	var ej, cx, bn, aJ, aK, ek, cy, el, em, al, en, cz, cA, bo, cB, bp int32
	var eo, aL, ep, cC, eq, er, aM, es, cD, bq, et, cE, cF, cG, cH, G int32
	var O, P, eu, ev, Q, H, ew, cI, ex, cJ, ey, ez, eA, eB, eC, cK int32
	var eD, cL, eE, eF, am, eG, br, bs, cM, cN, cO, cP, cQ, aN, bt, bu int32
	var eH, aO, eI, cR, eJ, eK, Z, eL, bv, bw, aP, bx, an, eM, cS, eN int32
	var eO, aa, eP, cT, cU, cV, by, bz, bA, bB, bC, aQ, bD, bE, bF, bG int32
	var bH, bI, bJ, eQ, eR, eS, eT, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, eU, eV, eW, eX, eY, eZ, E, e0, e1, e2 int32
	F = 0
	cW = m.G1
	if cW == 2 {
		goto d
	}
	c = l0
	n = l1
	ao = l2
	R = l3
	f = l4
	ap = l5
	g = l6
	bK = F
	ab = F
	bL = F
	ac = F
	bM = F
	ad = F
	aq = F
	ar = F
	ae = F
e:
	dh = m.G1
	if dh == 2 {
		goto f
	}
	o = F
g:
	do = m.G1
	if do == 0 {
		goto h
	}
	I = bK
	af = bL
	k = bM
i:
	dq = m.G1
	if dq == 0 {
		goto j
	}
	as = R
	aR = af
	d = aq
	e = ar
k:
	dw = m.G1
	bQ = 0
	if base.B2i32(dw == bQ)|base.B2i32(o == bQ) != 0 {
		goto l
	}
	i = ae
m:
	dz = m.G1
	if dz == 0 {
		goto n
	}
	aU = as
	S = I
	at = ab
	au = aR
	ag = ac
	av = ad
o:
	dC = m.G1
	if dC == 0 {
		goto p
	}
	aw = aU
	ax = S
q:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	J = aw
s:
	dG = m.G1
	if dG == 0 {
		goto t
	}
	bX = ax
	bY = au
	bZ = av
u:
	ay = J
	b0 = bX
	b1 = bY
	az = bZ
v:
	dH = m.G1
	if dH == 0 {
		goto w
	}
	a2 = ay
	T = b0
	aA = at
	U = b1
	aB = ag
	j = az
x:
	dN = m.G1
	if dN == 0 {
		goto y
	}
	aC = a2
	aD = T
z:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	L = aC
B:
	dR = m.G1
	if dR == 0 {
		goto C
	}
	cg = aD
	ch = aA
	ci = U
D:
	aE = L
	cj = cg
	aF = ch
	ck = ci
E:
	dS = m.G1
	if dS == 0 {
		goto F
	}
	h = aE
	a8 = cj
	a9 = aF
	ba = ck
	bb = aB
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 3) != 0 {
		goto H
	}
	V = a9
I:
	dY = m.G1
	if dY == 0 {
		goto J
	}
	l = a8
	aG = ba
	be = bb
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(o == 4) != 0 {
		goto L
	}
	W = V
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	aH = aG
	bg = be
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(o == 5) != 0 {
		goto P
	}
	ah = W
Q:
	d6 = m.G1
	if d6 == 0 {
		goto R
	}
	ai = ah
	X = aH
	aj = bg
S:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(o == 6) != 0 {
		goto T
	}
U:
	ea = m.G1
	if ap != 0 {
		goto V
	}
	cu = 1
W:
	if cu != 0 {
		goto X
	}
	bo = ai
	cB = X
	bp = aj
Y:
	eo = m.G1
	if eo == 0 {
		goto Z
	}
	aL = cB
aa:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(o == 10) != 0 {
		goto ab
	}
	aM = bo
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	cF = l
	cG = aL
ae:
	cH = cF
	G = aM
	O = cG
	P = bp
af:
	eu = m.G1
	if eu == 0 {
		goto ag
	}
	Q = n
	H = cH
ah:
	ew = m.G1
	if Q != 0 {
		goto ai
	}
	cI = 1
aj:
	if cI != 0 {
		goto ak
	}
al:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(o == 12) != 0 {
		goto am
	}
b:
	eC = m.G1
	if ap != 0 {
		goto an
	}
	cK = 1
ao:
	if cK != 0 {
		goto ap
	}
	cQ = Q
	aN = g
	bt = H
	bu = j
aq:
	eH = m.G1
	if eH == 0 {
		goto ar
	}
	aO = cQ
as:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(o == 14) != 0 {
		goto at
	}
	Z = bu
au:
	eL = m.G1
	if eL == 0 {
		goto av
	}
	aP = aO
	bx = f
	an = bt
aw:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 15) != 0 {
		goto ax
	}
	aa = c
ay:
	eP = m.G1
	if eP == 0 {
		goto az
	}
	by = aa
	bz = aP
	bA = h
	bB = bx
	bC = aN
	aQ = an
	bD = G
	bE = O
	bF = P
	bG = Z
	bH = d
	bI = e
	bJ = i
c:
	eQ = m.G1
	if eQ == 0 {
		goto aA
	}
aB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(o == 16) != 0 {
		goto aC
	}
aD:
	eT = m.G1
	if eT == 0 {
		goto aE
	}
	m.StepsLeft = b
	return
d:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + -64
	c0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	da = *(*int32)(unsafe.Add(a, uint32(D)+40))
	db = *(*int32)(unsafe.Add(a, uint32(D)+44))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+48))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+52))
	de = *(*int32)(unsafe.Add(a, uint32(D)+56))
	df = *(*int32)(unsafe.Add(a, uint32(D)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = c1
	n = dg
	ao = c2
	R = c3
	f = c4
	ap = c5
	g = c6
	bK = c7
	ab = c8
	bL = c9
	ac = da
	bM = db
	ad = dc
	aq = dd
	ar = de
	ae = df
	goto e
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = C
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = B
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - -64
	m.StepsLeft = b
	return
f:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	o = dn
	goto g
h:
	dp = m.G0
	bN = dp - 112
	m.G0 = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n+16)))
	I = bO
	af = base.B2i32(bO == 0)
	k = bN
	goto i
j:
	if af != 0 {
		by = c
		bz = n
		bA = R
		bB = f
		bC = g
		aQ = I
		bD = ab
		bE = af
		bF = ac
		bG = ad
		bH = aq
		bI = ar
		bJ = ae
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g+44)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+324)))
	if uint32(ds) < uint32(I) {
		by = c
		bz = n
		bA = R
		bB = f
		bC = g
		aQ = I
		bD = ab
		bE = af
		bF = ac
		bG = ad
		bH = aq
		bI = ar
		bJ = ae
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	du = *(*int32)(unsafe.Add(a, uint32(R)))
	bP = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	dv = *(*int32)(unsafe.Add(a, uint32(bP+I<<2-4)))
	as = dv
	aR = bP
	d = dt
	e = du
	goto k
l:
	m.StepsLeft = b - 1
	dx = Fn4347(m, as)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		p = c
		q = n
		r = as
		s = f
		t = g
		u = I
		v = ab
		w = aR
		x = ac
		y = ad
		z = d
		A = e
		B = ae
		C = 0
		goto a
	}
	i = dx
	goto m
n:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dA&4 != 0 {
		goto aF
	}
	aS = 0
aG:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	bR = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bS = bR + 36
	bT = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	aU = base.B2i32(uint32(bT) < uint32(bS))
	S = bT
	at = aS
	au = bS
	ag = aT
	av = bR
	goto o
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aS = dB
	goto aG
p:
	if aU == 0 {
		goto aH
	}
	if uint32(S) <= 35 {
		goto aI
	}
	aW = S
aJ:
	aw = aW + 12
	ax = aW
	goto q
aH:
	ay = ag
	b0 = S
	b1 = au
	az = av
	goto v
aI:
	aV = S
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aV << 1
	if uint32(aV) < 18 {
		aV = bU
		goto aK
	}
	aW = bU
	goto aJ
r:
	aX = 1
	m.StepsLeft = b - 1
	dE = Fn1544(m, aw, aX)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == aX {
		p = c
		q = n
		r = aw
		s = f
		t = g
		u = ax
		v = at
		w = au
		x = ag
		y = av
		z = d
		A = e
		B = i
		C = aX
		goto a
	}
	J = dE
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(at+32))) = J
	bV = J + 8
	*(*int32)(unsafe.Add(a, uint32(bV))) = ax
	bW = J + 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = aY
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	bX = bW
	bY = bV
	bZ = aY
	goto u
w:
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(ay+b2))) = az + 36
	aZ = 0
	K = ay + az
	*(*int32)(unsafe.Add(a, uint32(K+16))) = aZ
	b3 = 12
	b4 = K + b3
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = c + b3
	dI = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = dI + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 + b5
	*(*int32)(unsafe.Add(a, uint32(K+40))) = aZ
	*(*int64)(unsafe.Add(a, uint32(K+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(K+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(K+24))) = b8
	b9 = K + 44
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	dK = dJ & 240
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(dK)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if dL&b2 != 0 {
		goto aL
	}
	a0 = aZ
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	ca = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	a2 = base.B2i32(uint32(cb) < uint32(ca+36))
	T = cb
	aA = ca
	U = a1
	aB = a0
	j = b4
	goto x
aL:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	a0 = dM
	goto aM
y:
	if a2 == 0 {
		goto aN
	}
	if uint32(T) <= 35 {
		goto aO
	}
	a4 = T
aP:
	aC = a4 + 12
	aD = a4
	goto z
aN:
	aE = U
	cj = T
	aF = aA
	ck = U
	goto E
aO:
	a3 = T
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = a3 << 1
	if uint32(a3) < 18 {
		a3 = cc
		goto aQ
	}
	a4 = cc
	goto aP
A:
	cd = 1
	m.StepsLeft = b - 1
	dP = Fn1544(m, aC, cd)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == cd {
		p = c
		q = n
		r = aC
		s = f
		t = g
		u = aD
		v = aA
		w = U
		x = aB
		y = j
		z = d
		A = e
		B = i
		C = 2
		goto a
	}
	L = dP
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(U))) = L
	*(*int32)(unsafe.Add(a, uint32(aB+32))) = L
	ce = L + 8
	*(*int32)(unsafe.Add(a, uint32(ce))) = aD
	cf = L + 4
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(cf))) = a5
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	cg = cf
	ch = a5
	ci = ce
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = aF + 36
	N = aE + aF
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(N+16))) = cl
	cm = 12
	cn = N + cm
	co = 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	dT = *(*int32)(unsafe.Add(a, uint32(c+cm)))
	cp = dT + 56
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = a6 + co
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	*(*int32)(unsafe.Add(a, uint32(N+40))) = cl
	*(*int64)(unsafe.Add(a, uint32(N+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(N+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(N+24))) = a6
	a7 = N + 44
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cr = dU & 240
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cr)
	h = cn
	a8 = a7
	a9 = a6
	ba = cr
	bb = cq
	goto G
H:
	cs = 0
	m.StepsLeft = b - 1
	dW = Fn2244(m, c, e, d, 17, cs, cs)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = a8
		v = a9
		w = ba
		x = bb
		y = j
		z = d
		A = e
		B = i
		C = 3
		goto a
	}
	V = dW
	goto I
J:
	bc = f + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(V+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(bc))) = V
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = V
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 6
	*(*int32)(unsafe.Add(a, uint32(k)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 13
	l = bc
	aG = k + 96
	be = bd
	goto K
L:
	m.StepsLeft = b - 1
	d0 = Fn2247(m, c, e, d, 47, 3, aG)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = V
		w = aG
		x = be
		y = j
		z = d
		A = e
		B = i
		C = 4
		goto a
	}
	W = d0
	goto M
N:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = bf
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = W
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = j
	aH = k + 80
	bg = bf
	goto O
P:
	ct = 1
	m.StepsLeft = b - 1
	d4 = Fn2247(m, c, e, d, 73, ct, aH)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == ct {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = W
		w = aH
		x = bg
		y = j
		z = d
		A = e
		B = i
		C = 5
		goto a
	}
	ah = d4
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = bh
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = ah
	bi = j + 28
	d7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d7 + 1
	ai = bi
	X = n + 20
	aj = bh
	goto S
T:
	m.StepsLeft = b - 1
	Fn2287(m, c, i, X, d, f, g)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = ai
		w = X
		x = aj
		y = j
		z = d
		A = e
		B = i
		C = 6
		goto a
	}
	goto U
V:
	cu = ea
	goto W
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(o == 7) != 0 {
		goto aR
	}
	Y = ai
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
	aI = X
	bk = aj
aU:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(o == 8) != 0 {
		goto aV
	}
	ak = Y
aW:
	ei = m.G1
	if ei == 0 {
		goto aX
	}
	bn = ak
	aJ = aI
	aK = bk
aY:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(o == 9) != 0 {
		goto aZ
	}
	al = bn
a0:
	en = m.G1
	if en == 0 {
		goto a1
	}
	bo = al
	cB = aJ
	bp = aK
	goto Y
aR:
	cv = 0
	m.StepsLeft = b - 1
	ec = Fn2244(m, c, e, d, 40, cv, cv)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = ai
		w = X
		x = aj
		y = j
		z = d
		A = e
		B = i
		C = 7
		goto a
	}
	Y = ec
	goto aS
aT:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = bj
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = h
	aI = k - -64
	bk = bj
	goto aU
aV:
	cw = 1
	m.StepsLeft = b - 1
	eg = Fn2247(m, c, e, d, 72, cw, aI)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == cw {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = Y
		w = aI
		x = bk
		y = j
		z = d
		A = e
		B = i
		C = 8
		goto a
	}
	ak = eg
	goto aW
aX:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = bl
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = ak
	bm = h + 28
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	cx = ej + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cx
	bn = bm
	aJ = cx
	aK = bl
	goto aY
aZ:
	cy = 0
	m.StepsLeft = b - 1
	el = Fn2244(m, c, e, d, 39, cy, cy)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = bn
		w = aJ
		x = aK
		y = j
		z = d
		A = e
		B = i
		C = 9
		goto a
	}
	al = el
	goto a0
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = cz
	cA = cz + 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cH = cA
	G = al
	O = aJ
	P = aK
	goto af
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = h
	aL = k + 48
	goto aa
ab:
	cC = 1
	m.StepsLeft = b - 1
	eq = Fn2247(m, c, e, d, 72, cC, aL)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cC {
		p = c
		q = n
		r = h
		s = f
		t = g
		u = l
		v = bo
		w = aL
		x = bp
		y = j
		z = d
		A = e
		B = i
		C = 10
		goto a
	}
	aM = eq
	goto ac
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aM+8))) = cD
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = aM
	bq = h + 28
	et = *(*int32)(unsafe.Add(a, uint32(bq)))
	cE = et + 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cE
	cF = bq
	cG = cE
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(G+4))) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = G
	*(*int32)(unsafe.Add(a, uint32(f+12))) = j
	ev = *(*int32)(unsafe.Add(a, uint32(n+36)))
	Q = base.B2i32(ao == 0)
	H = ev
	goto ah
ai:
	cI = ew
	goto aj
ak:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(o == 11) != 0 {
		goto a2
	}
a3:
	ez = m.G1
	if ez == 0 {
		goto b
	}
	goto al
a2:
	cJ = 1
	m.StepsLeft = b - 1
	Fn2410(m, c, H, ao, i, f, g, cJ)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == cJ {
		p = c
		q = Q
		r = h
		s = f
		t = g
		u = H
		v = G
		w = O
		x = P
		y = j
		z = d
		A = e
		B = i
		C = 11
		goto a
	}
	goto a3
am:
	m.StepsLeft = b - 1
	Fn2271(m, c, H, f, 0, g)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		p = c
		q = Q
		r = h
		s = f
		t = g
		u = H
		v = G
		w = O
		x = P
		y = j
		z = d
		A = e
		B = i
		C = 12
		goto a
	}
	goto b
an:
	cK = eC
	goto ao
ap:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(o == 13) != 0 {
		goto a4
	}
	am = H
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
	cN = Q
	cO = g
	cP = j
a7:
	cQ = cN
	aN = cO
	bt = am
	bu = cP
	goto aq
a4:
	cL = 0
	m.StepsLeft = b - 1
	eE = Fn2244(m, c, e, d, 40, cL, cL)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		p = c
		q = Q
		r = h
		s = f
		t = g
		u = H
		v = G
		w = O
		x = P
		y = j
		z = d
		A = e
		B = i
		C = 13
		goto a
	}
	am = eE
	goto a5
a6:
	br = f + 12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = am
	cM = bs + 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = am
	cN = cM
	cO = bs
	cP = br
	goto a7
ar:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 7
	aO = k + 32
	goto as
at:
	cR = 1
	m.StepsLeft = b - 1
	eJ = Fn2247(m, c, e, d, 20, cR, aO)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cR {
		p = c
		q = aO
		r = h
		s = f
		t = aN
		u = bt
		v = G
		w = O
		x = P
		y = bu
		z = d
		A = e
		B = i
		C = 14
		goto a
	}
	Z = eJ
	goto au
av:
	bv = f + 12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(bv))) = Z
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i
	aP = k + 16
	bx = bw
	an = bv
	goto aw
ax:
	cS = 1
	m.StepsLeft = b - 1
	eN = Fn2247(m, c, e, d, 14, cS, aP)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cS {
		p = c
		q = aP
		r = h
		s = bx
		t = aN
		u = an
		v = G
		w = O
		x = P
		y = Z
		z = d
		A = e
		B = i
		C = 15
		goto a
	}
	aa = eN
	goto ay
az:
	cT = 8
	cU = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(aa+cT))) = cU
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(cU+cV))) = aa
	*(*int32)(unsafe.Add(a, uint32(an))) = h
	*(*int32)(unsafe.Add(a, uint32(h+cT))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa+cV))) = h
	m.G0 = k + 112
	m.StepsLeft = b
	return
aA:
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1035(m, 16781671, k)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		p = by
		q = bz
		r = bA
		s = bB
		t = bC
		u = aQ
		v = bD
		w = bE
		x = bF
		y = bG
		z = bH
		A = bI
		B = bJ
		C = 16
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eK, eL, eM, eN, eO, e, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, I int32
	var aA, aW, aq, T, Y, ar, bO, bP, c3, bQ, bR, bS, c4, c5, bT, c6 int32
	var bU, bV, bW, c7, bX, bY, bZ, fd, fe, ff, fg, fh, fi, fj, i, fk int32
	var fl, c8, c9, fm, fn, da, aX, b0, b1, U, b2, as, fo, aY, d, db int32
	var dc, dd, g, de, df, j, k, dg, O, dh, di, h, V, F, P, l int32
	var n, aB, fp, fq, dj, dk, c, aC, at, fr, fs, aD, ft, dl, fu, fv int32
	var fw, b3, fx, fy, aZ, aE, aF, fz, dm, dn, fA, fB, fC, fD, fE, a0 int32
	var fF, fG, fH, fI, a1, b4, b5, do, fJ, fK, fL, fM, fN, fO, fP, dp int32
	var fQ, fR, b6, fS, dq, fT, fU, dr, fV, fW, fX, fY, fZ, f0, f1, a2 int32
	var f2, f3, f4, ds, f5, b7, f6, a3, b8, b9, f7, f8, dt, f9, du, Q int32
	var dv, ak, ga, gb, au, dw, gc, gd, ge, ca, gf, dx, gg, dy, gh, gi int32
	var aG, al, aH, gj, gk, gl, gm, gn, gp, gq, gr, dz, gs, dA, a4, gt int32
	var gu, a5, cb, a6, a7, gv, a8, cc, gw, dB, gx, gy, gz, gA, gB, gC int32
	var gD, cd, gE, ce, gF, dC, gG, K, dD, dE, W, R, L, gH, av, gI int32
	var dF, gJ, gK, a9, dG, gL, cf, aI, gM, dH, gN, gO, gP, cg, gQ, gR int32
	var ba, aJ, aK, gS, dI, gT, gU, gV, gW, gX, bb, gY, gZ, g0, g1, bc int32
	var ch, ci, dJ, g2, g3, g4, g5, g6, g7, g8, dK, g9, ha, cj, hb, dL int32
	var hc, hd, dM, he, hf, hg, hh, hi, hj, hk, bd, hl, hm, hn, dN, ho int32
	var ck, hp, be, bf, cl, hq, hr, hs, dO, Z, dP, cm, ht, aL, hu, bg int32
	var hv, hw, hx, cn, hy, dQ, co, hz, dR, hA, hB, aM, am, aN, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, dS, hK, dT, bh, hL, hM, bi, cp, bj, bk int32
	var hN, bl, cq, hO, dU, hP, hQ, hR, hS, hT, hU, hV, cr, hW, cs, hX int32
	var dV, hY, an, aO, S, G, N, H, J, hZ, bm, h0, h1, h2, h3, h4 int32
	var aP, dW, bn, ct, h5, bo, h6, h7, h8, h9, ia, bp, ib, ic, id, ie int32
	var cu, cv, dX, bq, ig, ih, ii, ij, ik, il, im, dY, in, io, ip, cw int32
	var cx, iq, dZ, ir, is, d0, it, iu, iv, iw, ix, iy, iz, br, iA, iB int32
	var iC, d1, iD, aQ, iE, d2, d3, bs, bt, iF, iG, iH, cy, iI, bu, iJ int32
	var d4, iK, iL, aR, iM, d5, d6, d7, d8, d9, ea, bv, bw, bx, X, iN int32
	var iO, iP, eb, iQ, iR, aS, ao, aw, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var ec, i0, ed, by, i1, i2, bz, cz, bA, bB, i3, bC, cA, i4, ee, i5 int32
	var i6, i7, i8, i9, ja, jb, cB, jc, aa, jd, je, ab, jf, ef, jg, jh int32
	var aT, ji, eg, eh, ei, jj, ej, jk, ek, bD, cC, bE, jl, el, jm, jn int32
	var ax, jo, em, en, eo, cD, cE, jp, ep, jq, jr, aU, js, eq, er, es int32
	var et, eu, ay, ac, ad, ae, af, ag, ah, ai, aj, jt, ev, bF, ew, cF int32
	var cG, cH, cI, cJ, ex, bG, cK, bH, cL, cM, cN, cO, cP, cQ, ju, bI int32
	var jv, ey, jw, jx, aV, jy, ez, eA, eB, bJ, az, cR, cS, ap, bK, bL int32
	var bM, cT, cU, cV, cW, cX, cY, jz, jA, cZ, jB, jC, jD, c0, jE, eC int32
	var eD, eE, eF, c1, jF, eG, jG, jH, bN, jI, eH, eI, eJ, c2, jJ, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, jK int32
	var jL, jM, jN, jO, jP, f, jQ, jR, jS int32
	_, _, _ = gv, hN, i3
	E = 0
	eK = m.G1
	if eK == 2 {
		goto o
	}
	I = l0
	aA = l1
	aW = l2
	aq = l3
	T = l4
	Y = l5
	ar = l6
	bO = l7
	bP = l8
	c3 = E
	bQ = E
	bR = E
	bS = E
	c4 = E
	c5 = E
	bT = E
	c6 = E
	bU = E
	bV = E
	bW = E
	c7 = E
	bX = E
	bY = E
	bZ = E
p:
	fd = m.G1
	if fd == 2 {
		goto q
	}
	i = E
r:
	fk = m.G1
	if fk == 0 {
		goto s
	}
	aX = aW
	b0 = c3
	b1 = c4
	U = c5
	b2 = c6
	as = c7
t:
	fo = m.G1
	if fo == 0 {
		goto u
	}
	d = aX
	db = b0
	dc = bS
	dd = bT
	g = bU
	de = bV
	df = bW
	j = bY
	k = bZ
v:
	dg = aA
	O = db
	dh = bQ
	di = bR
	h = dc
	V = b1
	F = dd
	P = b2
	l = de
	n = df
	aB = bX
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fp = m.G1
	if fp == 0 {
		goto x
	}
	c = dg
	aC = dh
	at = di
y:
	fr = m.G1
	if fr == 0 {
		goto z
	}
	aD = aC
A:
	ft = m.G1
	if ft == 0 {
		goto B
	}
	aZ = aD
	aE = at
	aF = aB
C:
	fz = m.G1
	dm = 0
	if base.B2i32(fz == dm)|base.B2i32(i == dm) != 0 {
		goto D
	}
	b7 = aZ
E:
	f6 = m.G1
	if f6 == 0 {
		Q = b7
		dv = aE
		ak = aF
		goto F
	}
	a3 = b7
	b8 = aE
	b9 = aF
G:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
	du = a3
I:
	Q = du
	dv = b8
	ak = b9
F:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto J
	}
	au = base.B2i32(O&-3 == 0)
K:
	if au != 0 {
		goto L
	}
	dw = 1
M:
	if dw != 0 {
		goto N
	}
	dx = O
O:
	gg = m.G1
	if gg == 0 {
		goto P
	}
	aG = dx
	al = au
	aH = V
Q:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	ce = P
S:
	gF = m.G1
	if gF == 0 {
		goto T
	}
	K = aG
	dD = Q
	dE = al
	W = aH
	R = ce
	L = ak
U:
	gH = m.G1
	if gH == 0 {
		goto V
	}
	cf = dD
	aI = dE
W:
	gM = m.G1
	if gM == 0 {
		goto X
	}
	ba = cf
	aJ = aI
	aK = F
Y:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	ck = ba
aa:
	hp = m.G1
	if hp == 0 {
		Z = ck
		dP = aJ
		cm = aK
		goto ab
	}
	be = ck
	bf = aJ
	cl = aK
ac:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
	dO = be
ae:
	Z = dO
	dP = bf
	cm = cl
ab:
	ht = m.G1
	if ht != 0 {
		goto af
	}
	aL = base.B2i32(K&-3 == 0)
ag:
	hu = m.G1
	if hu == 0 {
		goto ah
	}
	bg = cm
ai:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(i == 6) != 0 {
		goto aj
	}
	cn = K
ak:
	hy = m.G1
	if hy == 0 {
		ay = c
		ac = cn
		ad = Z
		ae = aL
		af = h
		ag = W
		ah = bg
		ai = R
		aj = L
		goto b
	}
	dQ = cn
	co = bg
al:
	hz = m.G1
	if hz == 0 {
		goto am
	}
	aM = dQ
	am = aL
	aN = W
an:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
	cs = R
ap:
	hX = m.G1
	if hX == 0 {
		goto aq
	}
	an = aM
	aO = Z
	S = am
	G = aN
	N = co
	H = cs
	J = L
c:
	hZ = m.G1
	if hZ != 0 {
		goto ar
	}
	bm = an & -3
as:
	h0 = m.G1
	if h0 == 0 {
		goto at
	}
	bn = an
	ct = bm
au:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(i == 8) != 0 {
		goto av
	}
	aQ = bn
aw:
	iE = m.G1
	if iE == 0 {
		goto ax
	}
	d3 = ct
ay:
	bs = aQ
	bt = d3
az:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(i == 9) != 0 {
		goto aA
	}
	cy = bs
aB:
	iI = m.G1
	if iI == 0 {
		goto aC
	}
	bu = cy
aD:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(i == 10) != 0 {
		goto aE
	}
	aR = bu
aF:
	iM = m.G1
	if iM == 0 {
		goto aG
	}
	d8 = bt
	d9 = S
	ea = h
aH:
	bv = aR
	bw = d8
	bx = d9
	X = ea
h:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(i == 11) != 0 {
		goto aI
	}
aJ:
	iP = m.G1
	if iP == 0 {
		goto aK
	}
	aS = bv
	ao = bw
	aw = bx
aL:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(i == 12) != 0 {
		goto aM
	}
	aa = aS
aN:
	jd = m.G1
	if jd == 0 {
		goto aO
	}
	ab = c
aP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(i == 13) != 0 {
		goto aQ
	}
	aT = ao
aR:
	ji = m.G1
	if ji == 0 {
		goto aS
	}
	bD = aT
	cC = aw
	bE = N
aT:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(i == 14) != 0 {
		goto aU
	}
	ax = bD
aV:
	jo = m.G1
	if jo == 0 {
		goto aW
	}
	cD = cC
	cE = J
aX:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(i == 15) != 0 {
		goto aY
	}
	aU = ab
aZ:
	js = m.G1
	if js == 0 {
		goto a0
	}
	es = aa
	et = ax
	eu = X
a1:
	ay = aU
	ac = es
	ad = et
	ae = cD
	af = eu
	ag = G
	ah = bE
	ai = H
	aj = cE
b:
	jt = m.G1
	if jt == 0 {
		goto a2
	}
	cF = ay
	cG = d
	cH = ac
	cI = ad
	cJ = ae
	ex = af
	bG = ag
	cK = ah
	bH = ai
	cL = g
	cM = l
	cN = n
	cO = aj
	cP = j
	cQ = k
a3:
	ju = m.G1
	if ju != 0 {
		goto a4
	}
	bI = 0
a5:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(i == 16) != 0 {
		goto a6
	}
	aV = cG
a7:
	jy = m.G1
	if jy == 0 {
		goto a8
	}
	eB = cF
	bJ = aV
	az = cH
	cR = cI
	cS = cJ
	ap = bI
	bK = bG
	bL = cK
	bM = bH
	cT = cL
	cU = cM
	cV = cN
	cW = cO
	cX = cP
	cY = cQ
a9:
	jz = m.G1
	if jz == 0 {
		goto ba
	}
	cZ = eB
bb:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(i == 17) != 0 {
		goto bc
	}
	c0 = cZ
bd:
	jE = m.G1
	if jE == 0 {
		goto be
	}
	c1 = c0
bf:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(i == 18) != 0 {
		goto bg
	}
	bN = bJ
bh:
	jI = m.G1
	if jI == 0 {
		goto bi
	}
	eJ = ap
bj:
	c2 = eJ
i:
	jJ = m.G1
	if jJ == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 96
	eO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fa = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fb = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = eP
	aA = fc
	aW = eQ
	aq = eR
	T = eS
	Y = eT
	ar = eU
	bO = eV
	bP = eW
	c3 = eX
	bQ = eY
	bR = eZ
	bS = e0
	c4 = e1
	c5 = e2
	bT = e3
	c6 = e4
	bU = e5
	bV = e6
	bW = e7
	c7 = e8
	bX = e9
	bY = fa
	bZ = fb
	goto p
a:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = D
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	jP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = C
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 96
	m.StepsLeft = b
	return 0
q:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	i = fj
	goto r
s:
	fl = m.G0
	c8 = fl - 48
	m.G0 = c8
	c9 = aW + 4
	fm = *(*int32)(unsafe.Add(a, uint32(c9)))
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	da = *(*int32)(unsafe.Add(a, uint32(aA)))
	aX = base.B2i32(da == 0)
	b0 = c9
	b1 = fm
	U = c8
	b2 = fn
	as = da
	goto t
u:
	if aX != 0 {
		cF = aA
		cG = aX
		cH = b0
		cI = bQ
		cJ = bR
		ex = bS
		bG = b1
		cK = bT
		bH = b2
		cL = bU
		cM = bV
		cN = bW
		cO = bX
		cP = bY
		cQ = bZ
		goto a3
	}
	aY = 0
	d = aq + 12
	db = 2
	dc = aY
	dd = aY
	g = T + 44
	de = aY
	df = aY
	j = aA + 8
	k = 17232360
	goto v
x:
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	dj = *(*int32)(unsafe.Add(a, uint32(l+fq)))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	c = dj
	aC = dk
	at = base.B2i32(dk == 48)
	goto y
z:
	if at != 0 {
		K = O
		dD = aC
		dE = at
		W = V
		R = P
		L = aB
		goto U
	}
	fs = base.B2i32(aC != 141)
	if aC != 141 {
		an = O
		aO = fs
		S = at
		G = V
		N = F
		H = P
		J = aB
		goto c
	}
	aD = c + 40
	goto A
B:
	if Y != 0 {
		a3 = aD
		b8 = at
		b9 = aB
		goto G
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if dl&8 != 0 {
		goto bl
	}
	if dl&4 == 0 {
		goto bm
	}
	fw = *(*int32)(unsafe.Add(a, _consts[48]))
	b3 = fw
j:
	fx = *(*int32)(unsafe.Add(a, uint32(aD)))
	fy = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	aZ = fy
	aE = b3
	aF = fx
	goto C
bl:
	fu = *(*int32)(unsafe.Add(a, _consts[25]))
	b3 = fu
	goto j
bm:
	fv = *(*int32)(unsafe.Add(a, uint32(T+48)))
	b3 = fv
	goto j
D:
	dn = 0
	fA = m.G1
	if fA == 2 {
		goto bn
	}
	a1 = aF
	b4 = aZ
	b5 = aE
	do = dn
bo:
	fJ = m.G1
	if fJ == 2 {
		goto bp
	}
	dp = dn
bq:
	fQ = m.G1
	if fQ == 0 {
		goto br
	}
	b6 = do
bs:
	fS = m.G1
	dq = 0
	if base.B2i32(fS == dq)|base.B2i32(dp == dq) != 0 {
		goto bt
	}
	dr = a1
bu:
	fV = m.G1
	if fV == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f5 = m.G1
	if f5 == 1 {
		o = c
		p = d
		q = O
		r = aZ
		s = aE
		t = h
		u = V
		v = F
		w = P
		x = g
		y = l
		z = n
		A = aF
		B = j
		C = k
		D = 0
		goto a
	}
	b7 = ds
	goto E
bn:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(a0)))
	fG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = fF
	b4 = fG
	b5 = fH
	do = fI
	goto bo
bw:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b6
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	ds = 0
	goto k
bp:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	dp = fP
	goto bq
br:
	fR = *(*int32)(unsafe.Add(a, _consts[22]))
	b6 = fR
	goto bs
bt:
	m.StepsLeft = b - 1
	fT = Fn3998(m, b6, a1, b4, b5)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bw
	}
	dr = fT
	goto bu
bv:
	ds = dr
	goto k
H:
	m.StepsLeft = b - 1
	f8 = Fn2416(m, I, T, c, a3, Y, ar)
	a = m.M
	b = m.StepsLeft
	dt = 1
	f9 = m.G1
	if f9 == dt {
		o = c
		p = d
		q = O
		r = a3
		s = b8
		t = h
		u = V
		v = F
		w = P
		x = g
		y = l
		z = n
		A = b9
		B = j
		C = k
		D = dt
		goto a
	}
	du = f8
	goto I
J:
	au = dv
	goto K
L:
	dw = ga
	goto M
N:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(i == 2) != 0 {
		goto bx
	}
	ca = O
by:
	gf = m.G1
	if gf == 0 {
		ay = c
		ac = ca
		ad = Q
		ae = au
		af = h
		ag = V
		ah = F
		ai = P
		aj = ak
		goto b
	}
	dx = ca
	goto O
bx:
	m.StepsLeft = b - 1
	gd = Fn4082(m, O, Q)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		o = c
		p = d
		q = O
		r = Q
		s = au
		t = h
		u = V
		v = F
		w = P
		x = g
		y = l
		z = n
		A = ak
		B = j
		C = k
		D = 2
		goto a
	}
	ca = gd
	goto by
P:
	if n != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(g)))
		gh = *(*int32)(unsafe.Add(a, uint32(c+12)))
		gi = *(*int32)(unsafe.Add(a, uint32(dy+364)))
		aG = gi
		al = dy + 332
		aH = gh
		goto Q
	}
	ay = c
	ac = Q
	ad = Q
	ae = au
	af = h
	ag = V
	ah = F
	ai = P
	aj = ak
	goto b
R:
	gk = m.G1
	if gk == 2 {
		goto bz
	}
	dz = 0
bA:
	gs = m.G1
	if gs == 0 {
		goto bB
	}
bC:
	gw = m.G1
	dB = 0
	if base.B2i32(gw == dB)|base.B2i32(dz == dB) != 0 {
		goto bD
	}
bE:
	gy = m.G1
	if gy == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gE = m.G1
	if gE == 1 {
		o = c
		p = d
		q = aG
		r = Q
		s = al
		t = h
		u = aH
		v = F
		w = P
		x = g
		y = l
		z = n
		A = ak
		B = j
		C = k
		D = 3
		goto a
	}
	ce = cd
	goto S
bG:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	cd = 0
	goto d
bz:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	dz = gr
	goto bA
bB:
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(uint32(dA) <= uint32(aH)) {
		goto bC
	}
	a4 = aH - dA
	gt = *(*int32)(unsafe.Add(a, uint32(al+4)))
	gu = *(*int32)(unsafe.Add(a, uint32(al+12)))
	a5 = 0
	cb = gt - 1
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(uint32(cb-a5)>>1) + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(gu+a6<<2)))
	if a7 == a4 {
		goto bI
	}
	gv = base.B2i32(uint32(a7) < uint32(a4))
	if uint32(a7) < uint32(a4) {
		goto bJ
	}
	a8 = a5
bK:
	if uint32(a7) < uint32(a4) {
		goto bL
	}
	cc = a6 - 1
bM:
	if uint32(a8) <= uint32(cc) {
		a5 = a8
		cb = cc
		goto bH
	}
	cd = a8 + aG - 1
	goto d
bI:
	cd = aG + a6
	goto d
bJ:
	a8 = a6 + 1
	goto bK
bL:
	cc = cb
	goto bM
bD:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bG
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dC = c + 4
	gG = *(*int32)(unsafe.Add(a, uint32(dC)))
	ay = dC
	ac = Q
	ad = Q
	ae = al
	af = h
	ag = gG
	ah = F
	ai = ce
	aj = ak
	goto b
V:
	av = *(*int32)(unsafe.Add(a, uint32(c+24)))
	gI = base.B2i32(av == 0)
	if av == 0 {
		an = K
		aO = av
		S = gI
		G = W
		N = F
		H = R
		J = L
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(av+16)))
	gJ = base.B2i32(dF != 1)
	if dF != 1 {
		an = K
		aO = av
		S = gJ
		G = W
		N = F
		H = R
		J = L
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(av+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	gL = base.B2i32(dG != 141)
	if dG != 141 {
		an = K
		aO = a9
		S = gL
		G = W
		N = F
		H = R
		J = L
		goto c
	}
	cf = a9
	aI = a9 + 40
	goto W
X:
	if Y != 0 {
		be = cf
		bf = aI
		cl = F
		goto ac
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if dH&8 != 0 {
		goto bN
	}
	if dH&4 == 0 {
		goto bO
	}
	gP = *(*int32)(unsafe.Add(a, _consts[48]))
	cg = gP
l:
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	gR = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ba = cg
	aJ = gR
	aK = gQ
	goto Y
bN:
	gN = *(*int32)(unsafe.Add(a, _consts[25]))
	cg = gN
	goto l
bO:
	gO = *(*int32)(unsafe.Add(a, uint32(T+48)))
	cg = gO
	goto l
Z:
	dI = 0
	gT = m.G1
	if gT == 2 {
		goto bP
	}
	bc = aK
	ch = aJ
	ci = ba
	dJ = dI
bQ:
	g2 = m.G1
	if g2 == 2 {
		goto bR
	}
	dK = dI
bS:
	g9 = m.G1
	if g9 == 0 {
		goto bT
	}
	cj = dJ
bU:
	hb = m.G1
	dL = 0
	if base.B2i32(hb == dL)|base.B2i32(dK == dL) != 0 {
		goto bV
	}
	dM = bc
bW:
	he = m.G1
	if he == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ho = m.G1
	if ho == 1 {
		o = c
		p = d
		q = K
		r = ba
		s = aJ
		t = h
		u = W
		v = aK
		w = R
		x = g
		y = l
		z = n
		A = L
		B = j
		C = k
		D = 4
		goto a
	}
	ck = dN
	goto aa
bP:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 16
	gX = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(bb)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bc = gY
	ch = gZ
	ci = g0
	dJ = g1
	goto bQ
bY:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = cj
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 16
	dN = 0
	goto m
bR:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	dK = g8
	goto bS
bT:
	ha = *(*int32)(unsafe.Add(a, _consts[22]))
	cj = ha
	goto bU
bV:
	m.StepsLeft = b - 1
	hc = Fn3998(m, cj, bc, ch, ci)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bY
	}
	dM = hc
	goto bW
bX:
	dN = dM
	goto m
ad:
	m.StepsLeft = b - 1
	hr = Fn2416(m, I, T, be, bf, Y, ar)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = c
		p = d
		q = K
		r = be
		s = bf
		t = h
		u = W
		v = cl
		w = R
		x = g
		y = l
		z = n
		A = L
		B = j
		C = k
		D = 5
		goto a
	}
	dO = hr
	goto ae
af:
	aL = dP
	goto ag
ah:
	if aL != 0 {
		dQ = K
		co = cm
		goto al
	}
	bg = 1
	goto ai
aj:
	m.StepsLeft = b - 1
	hw = Fn4082(m, K, Z)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		o = c
		p = d
		q = K
		r = Z
		s = aL
		t = h
		u = W
		v = bg
		w = R
		x = g
		y = l
		z = n
		A = L
		B = j
		C = k
		D = 6
		goto a
	}
	cn = hw
	goto ak
am:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	hA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hB = *(*int32)(unsafe.Add(a, uint32(dR+364)))
	aM = hB
	am = dR + 332
	aN = hA
	goto an
ao:
	hD = m.G1
	if hD == 2 {
		goto bZ
	}
	dS = 0
b0:
	hK = m.G1
	if hK == 0 {
		goto b1
	}
b2:
	hO = m.G1
	dU = 0
	if base.B2i32(hO == dU)|base.B2i32(dS == dU) != 0 {
		goto b3
	}
b4:
	hQ = m.G1
	if hQ == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hW = m.G1
	if hW == 1 {
		o = c
		p = d
		q = aM
		r = Z
		s = am
		t = h
		u = aN
		v = co
		w = R
		x = g
		y = l
		z = n
		A = L
		B = j
		C = k
		D = 7
		goto a
	}
	cs = cr
	goto ap
b6:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	cr = 0
	goto e
bZ:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dS = hJ
	goto b0
b1:
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(uint32(dT) <= uint32(aN)) {
		goto b2
	}
	bh = aN - dT
	hL = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hM = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bi = 0
	cp = hL - 1
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(uint32(cp-bi)>>1) + bi
	bk = *(*int32)(unsafe.Add(a, uint32(hM+bj<<2)))
	if bk == bh {
		goto b8
	}
	hN = base.B2i32(uint32(bk) < uint32(bh))
	if uint32(bk) < uint32(bh) {
		goto b9
	}
	bl = bi
ca:
	if uint32(bk) < uint32(bh) {
		goto cb
	}
	cq = bj - 1
cc:
	if uint32(bl) <= uint32(cq) {
		bi = bl
		cp = cq
		goto b7
	}
	cr = bl + aM - 1
	goto e
b8:
	cr = aM + bj
	goto e
b9:
	bl = bj + 1
	goto ca
cb:
	cq = cp
	goto cc
b3:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto b6
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	dV = c + 4
	hY = *(*int32)(unsafe.Add(a, uint32(dV)))
	ay = dV
	ac = Z
	ad = Z
	ae = am
	af = h
	ag = hY
	ah = 1
	ai = cs
	aj = L
	goto b
ar:
	bm = aO
	goto as
at:
	if bm != 0 {
		bs = an
		bt = bm
		goto az
	}
	if Y != 0 {
		goto cd
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(T+48)))
	aP = h4
f:
	dW = base.B2i32(as != 1)
	if as != 1 {
		bv = aP
		bw = dW
		bx = S
		X = h
		goto h
	}
	bn = aP
	ct = dW
	goto au
cd:
	if ar != 0 {
		aP = ar
		goto f
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(g)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1+288)))
	if k != h2 {
		aP = Y
		goto f
	}
	h3 = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = h3
	goto f
av:
	bo = 0
	h6 = m.G1
	if h6 == 2 {
		goto ce
	}
	cu = bo
	cv = bn
	dX = bo
	bq = bo
cf:
	ig = m.G1
	if ig == 2 {
		goto cg
	}
	dY = bo
ch:
	in = m.G1
	if in == 0 {
		goto ci
	}
	cw = cv
	cx = dX
cj:
	iq = m.G1
	dZ = 0
	if base.B2i32(iq == dZ)|base.B2i32(dY == dZ) != 0 {
		goto ck
	}
	d0 = bq
cl:
	it = m.G1
	if it == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iD = m.G1
	if iD == 1 {
		o = c
		p = d
		q = bn
		r = ct
		s = S
		t = h
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 8
		goto a
	}
	aQ = d1
	goto aw
ce:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 16
	ia = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = *(*int32)(unsafe.Add(a, uint32(bp)))
	ic = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	id = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cu = ic
	cv = id
	dX = ie
	bq = ib
	goto cf
cn:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cx
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 16
	d1 = 0
	goto n
cg:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	dY = im
	goto ch
ci:
	io = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	ip = Fn600(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = ip
	cx = io
	goto cj
ck:
	m.StepsLeft = b - 1
	ir = Fn4007(m, cx, bq, cu, cw)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		goto cn
	}
	d0 = ir
	goto cl
cm:
	d1 = d0
	goto n
ax:
	d2 = base.B2i32(aQ&-3 == 0)
	if aQ&-3 == 0 {
		bv = aQ
		bw = d2
		bx = S
		X = h
		goto h
	}
	d3 = d2
	goto ay
aA:
	m.StepsLeft = b - 1
	iG = Fn3979(m, bs)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		o = c
		p = d
		q = bs
		r = bt
		s = S
		t = h
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 9
		goto a
	}
	cy = iG
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = cy
	bu = U + 32
	goto aD
aE:
	d4 = 1
	m.StepsLeft = b - 1
	iK = Fn2247(m, I, H, G, 19, d4, bu)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == d4 {
		o = c
		p = d
		q = bu
		r = bt
		s = S
		t = h
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 10
		goto a
	}
	aR = iK
	goto aF
aG:
	d5 = aR + 8
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	d7 = d6 + 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = aR
	d8 = d7
	d9 = d5
	ea = h + 1
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2271(m, I, c, aq, 0, T)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		o = c
		p = d
		q = bv
		r = bw
		s = bx
		t = X
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 11
		goto a
	}
	goto aJ
aK:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	iR = *(*int32)(unsafe.Add(a, uint32(eb+364)))
	aS = iR
	ao = eb + 332
	aw = iQ
	goto aL
aM:
	iT = m.G1
	if iT == 2 {
		goto co
	}
	ec = 0
cp:
	i0 = m.G1
	if i0 == 0 {
		goto cq
	}
cr:
	i4 = m.G1
	ee = 0
	if base.B2i32(i4 == ee)|base.B2i32(ec == ee) != 0 {
		goto cs
	}
ct:
	i6 = m.G1
	if i6 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jc = m.G1
	if jc == 1 {
		o = c
		p = d
		q = aS
		r = ao
		s = aw
		t = X
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 12
		goto a
	}
	aa = cB
	goto aN
cv:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	cB = 0
	goto g
co:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	ec = iZ
	goto cp
cq:
	ed = *(*int32)(unsafe.Add(a, uint32(ao)))
	if !(uint32(ed) <= uint32(aw)) {
		goto cr
	}
	by = aw - ed
	i1 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	bz = 0
	cz = i1 - 1
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(uint32(cz-bz)>>1) + bz
	bB = *(*int32)(unsafe.Add(a, uint32(i2+bA<<2)))
	if bB == by {
		goto cx
	}
	i3 = base.B2i32(uint32(bB) < uint32(by))
	if uint32(bB) < uint32(by) {
		goto cy
	}
	bC = bz
cz:
	if uint32(bB) < uint32(by) {
		goto cA
	}
	cA = bA - 1
cB:
	if uint32(bC) <= uint32(cA) {
		bz = bC
		cz = cA
		goto cw
	}
	cB = bC + aS - 1
	goto g
cx:
	cB = aS + bA
	goto g
cy:
	bC = bA + 1
	goto cz
cA:
	cA = cz
	goto cB
cs:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 63, 16841497)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto cv
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	je = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = je
	goto aP
aQ:
	ef = 0
	m.StepsLeft = b - 1
	jg = Fn2244(m, I, aa, ab, 40, ef, ef)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		o = ab
		p = d
		q = aa
		r = ao
		s = aw
		t = X
		u = G
		v = N
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 13
		goto a
	}
	aT = jg
	goto aR
aS:
	eg = 8
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aT+eg))) = eh
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	*(*int32)(unsafe.Add(a, uint32(eh+4))) = aT
	ei = 1
	jj = *(*int32)(unsafe.Add(a, uint32(I+eg)))
	ej = jj + 168
	jk = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = jk + ei
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 440533313
	bD = U + 16
	cC = ek
	bE = ei
	goto aT
aU:
	el = 1
	m.StepsLeft = b - 1
	jm = Fn2247(m, I, aa, ab, 58, el, bD)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == el {
		o = ab
		p = d
		q = aa
		r = bD
		s = cC
		t = X
		u = G
		v = bE
		w = H
		x = g
		y = l
		z = n
		A = J
		B = j
		C = k
		D = 14
		goto a
	}
	ax = jm
	goto aV
aW:
	em = ax + 8
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	eo = en + 4
	*(*int32)(unsafe.Add(a, uint32(eo))) = ax
	cD = eo
	cE = em
	goto aX
aY:
	ep = 0
	m.StepsLeft = b - 1
	jq = Fn2244(m, I, aa, ab, 24, ep, ep)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		o = ab
		p = d
		q = aa
		r = ax
		s = cD
		t = X
		u = G
		v = bE
		w = H
		x = g
		y = l
		z = n
		A = cE
		B = j
		C = k
		D = 15
		goto a
	}
	aU = jq
	goto aZ
a0:
	eq = aU + 8
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	*(*int32)(unsafe.Add(a, uint32(er+4))) = aU
	es = 2
	et = eq
	eu = X + 1
	goto a1
a2:
	ev = l + 4
	bF = n + 1
	ew = base.B2i32(as == bF)
	if as == bF {
		eB = ew
		bJ = d
		az = ac
		cR = ad
		cS = ae
		ap = af
		bK = ag
		bL = ah
		bM = ai
		cT = g
		cU = ev
		cV = bF
		cW = aj
		cX = j
		cY = k
		goto a9
	}
	dg = ew
	O = ac
	dh = ad
	di = ae
	h = af
	V = ag
	F = ah
	P = ai
	l = ev
	n = bF
	aB = aj
	goto w
a4:
	bI = ex
	goto a5
a6:
	ey = 0
	m.StepsLeft = b - 1
	jw = Fn2244(m, I, bH, bG, 17, ey, ey)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		o = cF
		p = cG
		q = cH
		r = cI
		s = cJ
		t = bI
		u = bG
		v = cK
		w = bH
		x = cL
		y = cM
		z = cN
		A = cO
		B = cP
		C = cQ
		D = 16
		goto a
	}
	aV = jw
	goto a7
a8:
	ez = aq + 12
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = eA
	*(*int32)(unsafe.Add(a, uint32(ez))) = aV
	*(*int32)(unsafe.Add(a, uint32(eA+4))) = aV
	c2 = bI
	goto i
ba:
	jA = base.B2i32(az&-3 == 0)
	if az&-3 == 0 {
		c2 = ap
		goto i
	}
	cZ = jA
	goto bb
bc:
	m.StepsLeft = b - 1
	jC = Fn3979(m, az)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		o = cZ
		p = bJ
		q = az
		r = cR
		s = cS
		t = ap
		u = bK
		v = bL
		w = bM
		x = cT
		y = cU
		z = cV
		A = cW
		B = cX
		C = cY
		D = 17
		goto a
	}
	c0 = jC
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(U))) = c0
	eC = 19
	if (bO|bL)&1 != 0 {
		goto cC
	}
	eD = 22
cD:
	if bP != 0 {
		goto cE
	}
	eE = eD
cF:
	if ap != 0 {
		goto cG
	}
	eF = eE
cH:
	c1 = eF
	goto bf
cC:
	eD = 21
	goto cD
cE:
	eE = eC
	goto cF
cG:
	eF = eC
	goto cH
bg:
	eG = 1
	m.StepsLeft = b - 1
	jG = Fn2247(m, I, bM, bK, c1, eG, U)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == eG {
		o = c1
		p = bJ
		q = az
		r = cR
		s = cS
		t = ap
		u = bK
		v = bL
		w = bM
		x = cT
		y = cU
		z = cV
		A = cW
		B = cX
		C = cY
		D = 18
		goto a
	}
	bN = jG
	goto bh
bi:
	eH = aq + 12
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bN+8))) = eI
	*(*int32)(unsafe.Add(a, uint32(eH))) = bN
	*(*int32)(unsafe.Add(a, uint32(eI+4))) = bN
	eJ = ap + 1
	goto bj
bk:
	m.G0 = U + 48
	m.StepsLeft = b
	return c2
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c3, c4, c5, c6, c7, x, c8, c9, da, db, dc, dd, de, df, dg int32
	var A, q, l, w, D, bI, bJ, bK, E, dh, di, dj, dk, dl, dm, dn int32
	var c, do, dp, bL, bM, F, G, n, dq, S, dr, bN, bO, ds, dt, bc int32
	var du, o, bP, dv, dw, an, ao, ap, dx, bQ, dy, bR, dz, T, dA, bS int32
	var bd, bT, dB, aq, U, V, dC, dD, bU, dE, ar, W, dF, bV, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, be, dO, dP, dQ, dR, dS, dT, dU, bW, dV int32
	var dW, bf, bX, as, dX, bY, dY, dZ, bZ, d0, d1, d2, d3, d4, d5, b0 int32
	var d6, d7, d8, d9, ea, bg, eb, bh, ec, b1, bi, at, ed, b2, ee, ef int32
	var I, eg, b3, b4, bj, b5, au, av, eh, ei, ej, aw, ek, el, b6, b7 int32
	var b8, b9, ca, em, cb, en, eo, ax, J, ay, az, ep, cc, eq, er, X int32
	var es, bk, cd, et, eu, B, aA, aB, aC, ev, ce, ew, ex, Y, ey, cf int32
	var cg, ch, ez, eA, aD, aE, Z, bl, bm, eB, ci, eC, eD, aa, eE, cj int32
	var K, L, ab, N, ck, cl, aF, eF, eG, H, aG, eH, eI, eJ, aH, eK int32
	var eL, eM, aI, bn, eN, eO, eP, bo, eQ, p, s, r, aJ, cm, bp, aK int32
	var eR, eS, aL, eT, eU, eV, bq, eW, eX, eY, aM, aN, aO, eZ, cn, e0 int32
	var e1, ac, e2, co, br, cp, e3, aP, ad, ae, e4, e5, cq, e6, aQ, af int32
	var e7, cr, e8, e9, fa, fb, fc, fd, fe, ff, bs, fg, fh, fi, fj, fk int32
	var fl, fm, cs, fn, fo, bt, ct, aR, fp, cu, fq, fr, cv, fs, ft, fu int32
	var fv, fw, fx, cw, fy, fz, fA, fB, fC, bu, fD, bv, fE, cx, bw, aS int32
	var fF, cy, fG, fH, O, fI, cz, cA, bx, cB, aT, aU, fJ, fK, fL, aV int32
	var fM, fN, cC, cD, cE, cF, cG, fO, cH, fP, fQ, aW, aX, aY, aZ, fR int32
	var cI, fS, fT, ag, fU, cJ, by, cK, cL, fV, fW, ah, a0, a1, ai, bz int32
	var bA, fX, cM, fY, fZ, aj, f0, cN, t, P, u, cO, cP, bB, cQ, f1 int32
	var cR, f2, a2, ak, a3, y, f3, cS, f4, f5, Q, f6, bC, cT, v, f7 int32
	var f8, f9, bD, ga, gb, gc, a4, a5, a6, gd, cU, ge, gf, al, gg, cV int32
	var gh, gi, a7, a8, a9, gj, cW, gk, gl, am, gm, cX, cY, gn, gp, bE int32
	var ba, bF, gq, cZ, gr, gs, bb, gt, c0, bG, gu, c1, gv, bH, gw, c2 int32
	var C, gx, d, e, f, g, h, i, j, k, gy, gz, gA, gB, gC, gD int32
	var z, gE, gF, gG int32
	R = 0
	c3 = m.G1
	if c3 == 2 {
		goto g
	}
	A = l0
	q = l1
	l = l2
	w = l3
	D = l4
	bI = R
	bJ = R
	bK = R
	E = R
h:
	dh = m.G1
	if dh == 2 {
		goto i
	}
	c = R
j:
	do = m.G1
	if do == 0 {
		goto k
	}
	F = bI
	G = bJ
	n = bK
l:
	dq = m.G1
	if dq == 0 {
		goto m
	}
	S = F
n:
	dr = m.G1
	bN = 0
	if base.B2i32(dr == bN)|base.B2i32(c == bN) != 0 {
		goto o
	}
	bc = A
p:
	du = m.G1
	if du == 0 {
		goto q
	}
	o = bc
	bP = S
r:
	dv = m.G1
	if dv == 0 {
		goto s
	}
	an = D
	ao = bP
	ap = G
t:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 1) != 0 {
		goto u
	}
	T = an
v:
	dA = m.G1
	if dA == 0 {
		goto w
	}
	aq = T
	U = ap
	V = E
x:
	dC = m.G1
	if dC == 0 {
		goto y
	}
	ar = aq
	W = ao
z:
	dF = m.G1
	if W != 0 {
		goto A
	}
	bV = 1
B:
	if bV != 0 {
		goto C
	}
	bi = ar
	at = W
D:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 3) != 0 {
		goto E
	}
	I = at
F:
	eg = m.G1
	if eg == 0 {
		goto G
	}
	au = bi
	av = I
H:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 4) != 0 {
		goto I
	}
	aw = au
J:
	ek = m.G1
	if ek == 0 {
		goto K
	}
	b6 = aw
L:
	b7 = b6
	b8 = av
	b9 = U
	ca = V
M:
	em = m.G1
	if em == 0 {
		goto N
	}
	ax = b7
	J = b8
	ay = b9
	az = ca
O:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(c == 5) != 0 {
		goto P
	}
	X = ax
Q:
	es = m.G1
	if es == 0 {
		goto R
	}
	B = q
	aA = X
	aB = ay
	aC = az
S:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(c == 6) != 0 {
		goto T
	}
	Y = aA
U:
	ey = m.G1
	if ey == 0 {
		goto V
	}
	aD = l
	aE = Y
	Z = J
	bl = aB
	bm = aC
W:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(c == 7) != 0 {
		goto X
	}
	aa = aD
Y:
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	K = o
	L = B
	ab = aa
	N = aE
	ck = Z
	cl = bl
	aF = bm
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	H = ck
	aG = cl
ac:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(c == 8) != 0 {
		goto ad
	}
	aH = aG
ae:
	eK = m.G1
	if eK == 0 {
		goto af
	}
	aI = ab
	bn = aH
ag:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 9) != 0 {
		goto ah
	}
	bo = K
ai:
	eQ = m.G1
	if eQ == 0 {
		goto aj
	}
	p = bo
	s = L
	r = aI
	aJ = N
	cm = H
	bp = bn
	aK = aF
ak:
	eR = m.G1
	if eR == 0 {
		goto al
	}
	aL = cm
am:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(c == 10) != 0 {
		goto an
	}
	bq = aJ
ao:
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	aM = bq
	aN = aL
	aO = bp
aq:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 11) != 0 {
		goto ar
	}
	ac = aM
as:
	e2 = m.G1
	if e2 == 0 {
		goto at
	}
	aP = ac
	ad = aO
	ae = aK
au:
	e4 = m.G1
	if e4 == 0 {
		goto av
	}
	aQ = aP
	af = aN
aw:
	e7 = m.G1
	if af != 0 {
		goto ax
	}
	cr = 1
ay:
	if cr != 0 {
		goto az
	}
	bw = aQ
	aS = af
aA:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 13) != 0 {
		goto aB
	}
	O = aS
aC:
	fI = m.G1
	if fI == 0 {
		goto aD
	}
	aT = bw
	aU = O
aE:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 14) != 0 {
		goto aF
	}
	aV = aT
aG:
	fM = m.G1
	if fM == 0 {
		goto aH
	}
	cC = aV
aI:
	cD = cC
	cE = aU
	cF = ad
	cG = ae
aJ:
	fO = m.G1
	if fO == 0 {
		goto aK
	}
	aW = cD
	aX = cE
	aY = cF
	aZ = cG
aL:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(c == 15) != 0 {
		goto aM
	}
	ag = aX
aN:
	fU = m.G1
	if fU == 0 {
		goto aO
	}
	ah = s
	a0 = r
	a1 = aW
	ai = ag
	bz = aY
	bA = aZ
aP:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(c == 16) != 0 {
		goto aQ
	}
	aj = a0
aR:
	f0 = m.G1
	if f0 == 0 {
		goto aS
	}
	t = p
	P = ah
	u = aj
	cO = a1
	cP = ai
	bB = bz
	cQ = bA
aT:
	f1 = m.G1
	if f1 == 0 {
		goto aU
	}
	a2 = cO
	ak = cP
	a3 = bB
	y = cQ
aV:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(c == 17) != 0 {
		goto aW
	}
	Q = a3
aX:
	f6 = m.G1
	if f6 == 0 {
		goto aY
	}
	v = a2
aZ:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(c == 18) != 0 {
		goto a0
	}
	bD = P
a1:
	ga = m.G1
	if ga == 0 {
		goto a2
	}
	a4 = bD
	a5 = ak
	a6 = Q
a3:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 19) != 0 {
		goto a4
	}
	al = a4
a5:
	gg = m.G1
	if gg == 0 {
		goto a6
	}
	a7 = al
	a8 = a5
	a9 = a6
a7:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(c == 20) != 0 {
		goto a8
	}
	am = a7
a9:
	gm = m.G1
	if gm == 0 {
		goto ba
	}
	bE = am
	ba = u
	bF = a8
bb:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(c == 21) != 0 {
		goto bc
	}
	bb = ba
bd:
	gt = m.G1
	if gt == 0 {
		goto be
	}
bf:
	bG = bF
e:
	gu = m.G1
	if gu == 0 {
		goto bg
	}
bh:
	bH = bG
f:
	gw = m.G1
	if gw != 0 {
		goto bi
	}
	c2 = 1
bj:
	C = c2
b:
	gx = m.G1
	if gx == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 36
	c7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	da = *(*int32)(unsafe.Add(a, uint32(x)+12))
	db = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(x)+24))
	de = *(*int32)(unsafe.Add(a, uint32(x)+28))
	df = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	A = c8
	q = dg
	l = c9
	w = da
	D = db
	bI = dc
	bJ = dd
	bK = de
	E = df
	goto h
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = k
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = j
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 36
	m.StepsLeft = b
	return 0
i:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	c = dn
	goto j
k:
	dp = m.G0
	bL = dp - 128
	m.G0 = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(uint32(bM)>>8)&127 - 43
	G = bM
	n = bL
	goto l
m:
	switch F {
	case 0:
	default:
		t = A
		P = q
		u = l
		cO = D
		cP = F
		bB = G
		cQ = E
		goto aT
	case 33:
		K = A
		L = q
		ab = l
		N = D
		ck = F
		cl = G
		aF = E
		goto aa
	case 34:
		p = A
		s = q
		r = l
		aJ = D
		cm = F
		bp = G
		aK = E
		goto ak
	case 35:
		o = A
		bP = F
		goto r
	}
	S = 0
	goto n
o:
	bO = 0
	m.StepsLeft = b - 1
	ds = Fn2341(m, A, q, l, w, bO, D)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = A
		e = q
		f = l
		g = D
		h = S
		i = G
		j = E
		k = bO
		goto a
	}
	bc = ds
	goto p
q:
	if 0 <= bc {
		bH = S
		goto f
	}
	C = S
	goto b
s:
	dw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	an = G >> 15
	ao = 0
	ap = dw
	goto t
u:
	bQ = 0
	m.StepsLeft = b - 1
	dy = Fn2244(m, o, an, ap, 40, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dz = m.G1
	if dz == bR {
		d = o
		e = q
		f = l
		g = an
		h = ao
		i = ap
		j = E
		k = bR
		goto a
	}
	T = dy
	goto v
w:
	bS = q + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(bS))) = T
	bT = bd + 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = T
	dB = *(*int32)(unsafe.Add(a, uint32(l+24)))
	aq = dB
	U = bT
	V = bd
	goto x
y:
	if aq != 0 {
		au = aq
		av = ao
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bU = dD + 52
	dE = *(*int32)(unsafe.Add(a, uint32(bU)))
	ar = bU
	W = dE
	goto z
A:
	bV = dF
	goto B
C:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(c == 2) != 0 {
		goto bl
	}
	bh = ar
bm:
	ec = m.G1
	if ec != 0 {
		goto bn
	}
	b1 = bh >> 1
bo:
	bi = bh
	at = b1
	goto D
bl:
	dH = m.G1
	if dH == 2 {
		goto bp
	}
	be = o
bq:
	dO = m.G1
	if dO == 2 {
		goto br
	}
	bW = 0
bs:
	dV = m.G1
	if dV == 0 {
		goto bt
	}
	as = be
bu:
	dX = m.G1
	bY = 0
	if base.B2i32(dX == bY)|base.B2i32(bW == bY) != 0 {
		goto bv
	}
	bZ = as
bw:
	d0 = m.G1
	if d0 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eb = m.G1
	if eb == 1 {
		d = o
		e = q
		f = l
		g = ar
		h = W
		i = U
		j = V
		k = 2
		goto a
	}
	bh = bg
	goto bm
bp:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	be = dN
	goto bq
by:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + b0
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = as
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + b0
	bg = 0
	goto c
br:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bW = dU
	goto bs
bt:
	dW = *(*int32)(unsafe.Add(a, uint32(be+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(dW - -64)))
	if !(0 <= bf+1073741824) {
		as = bf
		goto bu
	}
	bX = 1
	bg = bf<<(uint(bX)%32) | bX
	goto c
bv:
	m.StepsLeft = b - 1
	dY = Fn360(m, as)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto by
	}
	bZ = dY
	goto bw
bx:
	bg = bZ
	goto c
bn:
	b1 = W
	goto bo
E:
	b2 = 0
	m.StepsLeft = b - 1
	ee = Fn2244(m, o, at, -1, 17, b2, b2)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		d = o
		e = q
		f = l
		g = bi
		h = at
		i = U
		j = V
		k = 3
		goto a
	}
	I = ee
	goto F
G:
	b3 = I + 8
	b4 = q + 12
	bj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = bj
	*(*int32)(unsafe.Add(a, uint32(b4))) = I
	b5 = bj + 4
	*(*int32)(unsafe.Add(a, uint32(b5))) = I
	b7 = b5
	b8 = I
	b9 = bj
	ca = b3
	goto M
I:
	m.StepsLeft = b - 1
	ei = Fn2254(m, o, q, au, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		d = o
		e = q
		f = l
		g = au
		h = av
		i = U
		j = V
		k = 4
		goto a
	}
	aw = ei
	goto J
K:
	el = base.B2i32(aw == 0)
	if aw == 0 {
		C = av
		goto b
	}
	b6 = el
	goto L
N:
	cb = l + 20
	en = *(*int32)(unsafe.Add(a, uint32(cb)))
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n)+80)) = 0
	ax = en
	J = cb
	ay = eo >> 15
	az = n + 80
	goto O
P:
	cc = 1
	m.StepsLeft = b - 1
	eq = Fn2247(m, o, ay, ax, 35, cc, az)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == cc {
		d = o
		e = q
		f = l
		g = ax
		h = J
		i = ay
		j = az
		k = 5
		goto a
	}
	X = eq
	goto Q
R:
	bk = q + 12
	cd = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = cd
	*(*int32)(unsafe.Add(a, uint32(bk))) = X
	*(*int32)(unsafe.Add(a, uint32(cd+4))) = X
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = 13
	B = bk
	aA = et
	aB = eu >> 15
	aC = n - -64
	goto S
T:
	ce = 1
	m.StepsLeft = b - 1
	ew = Fn2247(m, o, aB, aA, 49, ce, aC)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == ce {
		d = o
		e = B
		f = l
		g = aA
		h = J
		i = aB
		j = aC
		k = 6
		goto a
	}
	Y = ew
	goto U
V:
	cf = Y + 8
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	ch = cg + 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = Y
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	eA = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = w
	aD = eA >> 15
	aE = n + 48
	Z = ez
	bl = ch
	bm = cf
	goto W
X:
	ci = 1
	m.StepsLeft = b - 1
	eC = Fn2247(m, o, aD, Z, 72, ci, aE)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == ci {
		d = o
		e = B
		f = aD
		g = aE
		h = Z
		i = bl
		j = bm
		k = 7
		goto a
	}
	aa = eC
	goto Y
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = cj
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	*(*int32)(unsafe.Add(a, uint32(cj+4))) = aa
	bG = Z
	goto e
ab:
	eG = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	H = 0
	aG = eG
	goto ac
ad:
	m.StepsLeft = b - 1
	eI = Fn2342(m, K, L, aG, w, N)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		d = K
		e = L
		f = ab
		g = N
		h = H
		i = aG
		j = aF
		k = 8
		goto a
	}
	aH = eI
	goto ae
af:
	eL = base.B2i32(aH == 0)
	if aH == 0 {
		C = H
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aI = eM
	bn = eL
	goto ag
ah:
	m.StepsLeft = b - 1
	eO = Fn2342(m, K, L, aI, w, N)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		d = K
		e = L
		f = aI
		g = N
		h = H
		i = bn
		j = aF
		k = 9
		goto a
	}
	bo = eO
	goto ai
aj:
	if bo != 0 {
		bH = H
		goto f
	}
	C = H
	goto b
al:
	eS = *(*int32)(unsafe.Add(a, uint32(r+24)))
	aL = eS
	goto am
an:
	m.StepsLeft = b - 1
	eU = Fn2342(m, p, s, aL, w, aJ)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		d = p
		e = s
		f = r
		g = aJ
		h = aL
		i = bp
		j = aK
		k = 10
		goto a
	}
	bq = eU
	goto ao
ap:
	if bq != 0 {
		eX = *(*int32)(unsafe.Add(a, uint32(r+20)))
		eY = *(*int32)(unsafe.Add(a, uint32(r)))
		aM = eY >> 15
		aN = 0
		aO = eX
		goto aq
	}
	C = 0
	goto b
ar:
	cn = 0
	m.StepsLeft = b - 1
	e0 = Fn2244(m, p, aM, aO, 40, cn, cn)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		d = p
		e = s
		f = r
		g = aM
		h = aN
		i = aO
		j = aK
		k = 11
		goto a
	}
	ac = e0
	goto as
at:
	co = s + 12
	br = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = br
	*(*int32)(unsafe.Add(a, uint32(co))) = ac
	cp = br + 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = ac
	e3 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aP = e3
	ad = cp
	ae = br
	goto au
av:
	if aP != 0 {
		aT = aP
		aU = aN
		goto aE
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cq = e5 + 52
	e6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	aQ = cq
	af = e6
	goto aw
ax:
	cr = e7
	goto ay
az:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(c == 12) != 0 {
		goto bz
	}
	bv = aQ
bA:
	fE = m.G1
	if fE != 0 {
		goto bB
	}
	cx = bv >> 1
bC:
	bw = bv
	aS = cx
	goto aA
bz:
	e9 = m.G1
	if e9 == 2 {
		goto bD
	}
	bs = p
bE:
	fg = m.G1
	if fg == 2 {
		goto bF
	}
	cs = 0
bG:
	fn = m.G1
	if fn == 0 {
		goto bH
	}
	aR = bs
bI:
	fp = m.G1
	cu = 0
	if base.B2i32(fp == cu)|base.B2i32(cs == cu) != 0 {
		goto bJ
	}
	cv = aR
bK:
	fs = m.G1
	if fs == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fD = m.G1
	if fD == 1 {
		d = p
		e = s
		f = r
		g = aQ
		h = af
		i = ad
		j = ae
		k = 12
		goto a
	}
	bv = bu
	goto bA
bD:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bs = ff
	goto bE
bM:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cw = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cw
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = aR
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cw
	bu = 0
	goto d
bF:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cs = fm
	goto bG
bH:
	fo = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(fo - -64)))
	if !(0 <= bt+1073741824) {
		aR = bt
		goto bI
	}
	ct = 1
	bu = bt<<(uint(ct)%32) | ct
	goto d
bJ:
	m.StepsLeft = b - 1
	fq = Fn360(m, aR)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bM
	}
	cv = fq
	goto bK
bL:
	bu = cv
	goto d
bB:
	cx = af
	goto bC
aB:
	cy = 0
	m.StepsLeft = b - 1
	fG = Fn2244(m, p, aS, -1, 17, cy, cy)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		d = p
		e = s
		f = r
		g = bw
		h = aS
		i = ad
		j = ae
		k = 13
		goto a
	}
	O = fG
	goto aC
aD:
	cz = O + 8
	cA = s + 12
	bx = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = bx
	*(*int32)(unsafe.Add(a, uint32(cA))) = O
	cB = bx + 4
	*(*int32)(unsafe.Add(a, uint32(cB))) = O
	cD = cB
	cE = O
	cF = bx
	cG = cz
	goto aJ
aF:
	m.StepsLeft = b - 1
	fK = Fn2254(m, p, s, aT, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = p
		e = s
		f = r
		g = aT
		h = aU
		i = ad
		j = ae
		k = 14
		goto a
	}
	aV = fK
	goto aG
aH:
	fN = base.B2i32(aV == 0)
	if aV == 0 {
		C = aU
		goto b
	}
	cC = fN
	goto aI
aK:
	cH = r + 20
	fP = *(*int32)(unsafe.Add(a, uint32(cH)))
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = 5
	aW = cH
	aX = fP
	aY = fQ >> 15
	aZ = n + 112
	goto aL
aM:
	cI = 1
	m.StepsLeft = b - 1
	fS = Fn2247(m, p, aY, aX, 49, cI, aZ)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == cI {
		d = p
		e = s
		f = r
		g = aW
		h = aX
		i = aY
		j = aZ
		k = 15
		goto a
	}
	ag = fS
	goto aN
aO:
	cJ = ag + 8
	by = s + 12
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	*(*int32)(unsafe.Add(a, uint32(by))) = ag
	cL = cK + 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = ag
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = w
	ah = by
	a0 = fW >> 15
	a1 = n + 96
	ai = fV
	bz = cL
	bA = cJ
	goto aP
aQ:
	cM = 1
	m.StepsLeft = b - 1
	fY = Fn2247(m, p, a0, ai, 72, cM, a1)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cM {
		d = p
		e = ah
		f = a0
		g = a1
		h = ai
		i = bz
		j = bA
		k = 16
		goto a
	}
	aj = fY
	goto aR
aS:
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = cN
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	*(*int32)(unsafe.Add(a, uint32(cN+4))) = aj
	bG = ai
	goto e
aU:
	cR = u + 20
	f2 = *(*int32)(unsafe.Add(a, uint32(cR)))
	a2 = bB >> 15
	ak = 0
	a3 = f2
	y = cR
	goto aV
aW:
	cS = 0
	m.StepsLeft = b - 1
	f4 = Fn2244(m, t, a2, a3, 40, cS, cS)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		d = t
		e = P
		f = u
		g = a2
		h = ak
		i = a3
		j = y
		k = 17
		goto a
	}
	Q = f4
	goto aX
aY:
	bC = P + 12
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = cT
	*(*int32)(unsafe.Add(a, uint32(bC))) = Q
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = Q
	v = bC
	goto aZ
a0:
	m.StepsLeft = b - 1
	f8 = Fn2254(m, t, P, u, 0)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		d = t
		e = P
		f = u
		g = v
		h = ak
		i = Q
		j = y
		k = 18
		goto a
	}
	bD = f8
	goto a1
a2:
	if bD == 0 {
		C = ak
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	a4 = gb
	a5 = gc >> 15
	a6 = n + 32
	goto a3
a4:
	cU = 1
	m.StepsLeft = b - 1
	ge = Fn2247(m, t, a5, a4, 35, cU, a6)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == cU {
		d = t
		e = a4
		f = u
		g = v
		h = a5
		i = a6
		j = y
		k = 19
		goto a
	}
	al = ge
	goto a5
a6:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(al+8))) = cV
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = al
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	gi = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 13
	a7 = gh
	a8 = gi >> 15
	a9 = n + 16
	goto a7
a8:
	cW = 1
	m.StepsLeft = b - 1
	gk = Fn2247(m, t, a8, a7, 49, cW, a9)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cW {
		d = t
		e = a7
		f = u
		g = v
		h = a8
		i = a9
		j = y
		k = 20
		goto a
	}
	am = gk
	goto a9
ba:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(am+8))) = cX
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	cY = cX + 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = am
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	bE = gn
	ba = gp >> 15
	bF = cY
	goto bb
bc:
	cZ = 1
	m.StepsLeft = b - 1
	gr = Fn2247(m, t, ba, bE, 72, cZ, n)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == cZ {
		d = t
		e = bE
		f = ba
		g = v
		h = bF
		i = a9
		j = y
		k = 21
		goto a
	}
	bb = gr
	goto bd
be:
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bb+8))) = c0
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	*(*int32)(unsafe.Add(a, uint32(c0+4))) = bb
	goto bf
bg:
	c1 = w + 28
	gv = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = gv + 1
	goto bh
bi:
	c2 = bH
	goto bj
bk:
	m.G0 = n + 128
	m.StepsLeft = b
	return C
}
func Fn2447(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aA, a0, a1, a2, a3, a4, ae, a5, a6, a7, c, d, aB, a8, a9, ba int32
	var bb, bc, bd, be, e, bf, k, bg, bh, bi, x, bj, aC, af, bk, aD int32
	var bl, bm, n, bn, y, bo, bp, aE, bq, z, br, bs, bt, ag, bu, bv int32
	var bw, aF, bx, A, by, aG, ah, bz, bA, bB, o, bC, B, bD, bE, bF int32
	var C, bG, bH, bI, ai, bJ, bK, bL, aH, bM, D, bN, aI, aj, bO, bP int32
	var bQ, p, bR, E, bS, bT, bU, F, bV, bW, bX, ak, bY, bZ, b0, aJ int32
	var b1, G, b2, aK, al, b3, b4, b5, q, b6, H, b7, b8, b9, I, ca int32
	var cb, cc, am, cd, ce, cf, aL, cg, J, ch, aM, an, ci, cj, ck, r int32
	var cl, K, cm, cn, co, L, cp, cq, cr, ao, cs, ct, cu, aN, cv, N int32
	var cw, aO, ap, cx, cy, cz, s, cA, O, cB, cC, cD, P, cE, cF, cG int32
	var aq, cH, cI, cJ, aP, cK, Q, cL, aQ, ar, cM, cN, cO, t, cP, R int32
	var cQ, cR, cS, S, cT, cU, cV, as, cW, cX, cY, aR, cZ, T, c0, aS int32
	var at, c1, c2, c3, u, c4, U, c5, c6, c7, V, c8, c9, da, au, db int32
	var dc, dd, aT, de, W, df, aU, av, dg, dh, di, v, dj, X, dk, dl int32
	var dm, Y, dn, do, dp, aw, dq, dr, ds, aV, dt, Z, du, aW, ax, dv int32
	var dw, dx, w, dy, aa, dz, dA, dB, l, dC, dD, dE, j, dF, aX, dG int32
	var dH, dI, dJ, aY, ay, dK, ab, ac, dL, dM, ad, dN, dO, dP, aZ, dQ int32
	var f, g, h, i, dR, dS, dT, dU, dV, dW, az, dX, dY, dZ int32
	var d0, d1 int64
	aA = 0
	a0 = m.G1
	if a0 == 2 {
		goto m
	}
	c = l0
	d = l1
	aB = aA
n:
	a8 = m.G1
	if a8 == 2 {
		goto o
	}
	e = aA
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	k = aB
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	x = k
t:
	bj = m.G1
	if x != 0 {
		goto u
	}
	aC = 1
v:
	if aC != 0 {
		goto w
	}
	y = x
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	z = y
z:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	ag = z
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	A = ag
D:
	by = m.G1
	if A != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
	B = A
H:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	C = B
J:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	ai = C
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	D = ai
N:
	bN = m.G1
	if D != 0 {
		goto O
	}
	aI = 1
P:
	if aI != 0 {
		goto Q
	}
	E = D
R:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	F = E
T:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
	ak = F
V:
	bY = m.G1
	if bY == 0 {
		goto W
	}
	G = ak
X:
	b2 = m.G1
	if G != 0 {
		goto Y
	}
	aK = 1
Z:
	if aK != 0 {
		goto aa
	}
	H = G
ab:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 10) != 0 {
		goto ac
	}
	I = H
ad:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 11) != 0 {
		goto ae
	}
	am = I
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
	J = am
ah:
	ch = m.G1
	if J != 0 {
		goto ai
	}
	aM = 1
aj:
	if aM != 0 {
		goto ak
	}
	K = J
al:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 13) != 0 {
		goto am
	}
	L = K
an:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 14) != 0 {
		goto ao
	}
	ao = L
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	N = ao
ar:
	cw = m.G1
	if N != 0 {
		goto as
	}
	aO = 1
at:
	if aO != 0 {
		goto au
	}
	O = N
av:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(e == 16) != 0 {
		goto aw
	}
	P = O
ax:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 17) != 0 {
		goto ay
	}
	aq = P
az:
	cH = m.G1
	if cH == 0 {
		goto aA
	}
	Q = aq
aB:
	cL = m.G1
	if Q != 0 {
		goto aC
	}
	aQ = 1
aD:
	if aQ != 0 {
		goto aE
	}
	R = Q
aF:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 19) != 0 {
		goto aG
	}
	S = R
aH:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 20) != 0 {
		goto aI
	}
	as = S
aJ:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
	T = as
aL:
	c0 = m.G1
	if T != 0 {
		goto aM
	}
	aS = 1
aN:
	if aS != 0 {
		goto aO
	}
	U = T
aP:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 22) != 0 {
		goto aQ
	}
	V = U
aR:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 23) != 0 {
		goto aS
	}
	au = V
aT:
	db = m.G1
	if db == 0 {
		goto aU
	}
	W = au
aV:
	df = m.G1
	if W != 0 {
		goto aW
	}
	aU = 1
aX:
	if aU != 0 {
		goto aY
	}
	X = W
aZ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 25) != 0 {
		goto a0
	}
	Y = X
a1:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 26) != 0 {
		goto a2
	}
	aw = Y
a3:
	dq = m.G1
	if dq == 0 {
		goto a4
	}
	Z = aw
a5:
	du = m.G1
	if Z != 0 {
		goto a6
	}
	aW = 1
a7:
	if aW != 0 {
		goto a8
	}
	aa = Z
a9:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 28) != 0 {
		goto ba
	}
	l = aa
bb:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 29) != 0 {
		goto bc
	}
	j = d
bd:
	dF = m.G1
	if dF != 0 {
		goto be
	}
	if j == 2 {
		goto c
	}
	aX = base.B2i32(j&1 == 0)
bf:
	dG = m.G1
	if aX|dG != 0 {
		goto bg
	}
	ay = j >> 1
bh:
	dK = m.G1
	if dK == 0 {
		goto bi
	}
	ab = ay
	ac = l
b:
	dL = m.G1
	if dL == 0 {
		goto bj
	}
	ad = c
bk:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 31) != 0 {
		goto bl
	}
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aZ = ad
bo:
	dQ = m.G1
	if dQ == 0 {
		goto bp
	}
c:
	m.StepsLeft = a
	return
m:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(b, uint32(a2)))
	*(*int32)(unsafe.Add(b, uint32(a1))) = a3 - 12
	a4 = m.G2
	ae = *(*int32)(unsafe.Add(b, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(b, uint32(ae)))
	a6 = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	a7 = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	c = a5
	d = a7
	aB = a6
	goto n
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(b, uint32(dR)))
	*(*int32)(unsafe.Add(b, uint32(dS))) = i
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(b, uint32(dU)))
	*(*int32)(unsafe.Add(b, uint32(dT))) = dV + 4
	dW = m.G2
	az = *(*int32)(unsafe.Add(b, uint32(dW)))
	*(*int32)(unsafe.Add(b, uint32(az))) = f
	*(*int32)(unsafe.Add(b, uint32(az)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(az)+8)) = h
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(b, uint32(dY)))
	*(*int32)(unsafe.Add(b, uint32(dX))) = dZ + 12
	m.StepsLeft = a
	return
o:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	*(*int32)(unsafe.Add(b, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(b, uint32(bc)))
	be = *(*int32)(unsafe.Add(b, uint32(bd)))
	e = be
	goto p
q:
	switch d {
	case 0:
		goto bq
	default:
	case 2:
		goto br
	case 6:
		aZ = c
		goto bo
	}
	k = base.B2i32(d == 0)
	goto r
bq:
	*(*int64)(unsafe.Add(b, uint32(c))) = 192
	m.StepsLeft = a
	return
br:
	d0 = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(c))) = d0
	m.StepsLeft = a
	return
s:
	if k != 0 {
		ab = d
		ac = k
		goto b
	}
	if d&3 != 0 {
		ab = d
		ac = k
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(d)))
	if bh&31 != 8 {
		ab = d
		ac = k
		goto b
	}
	d1 = *(*int64)(unsafe.Add(b, _consts[49]))
	*(*int64)(unsafe.Add(b, uint32(c))) = d1
	bi = *(*int32)(unsafe.Add(b, _consts[50]))
	x = bi
	goto t
u:
	aC = bj
	goto v
w:
	af = x
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = m.G1
	aD = 0
	if base.B2i32(bk == aD)|base.B2i32(e == aD) != 0 {
		goto bt
	}
	n = af
bu:
	bn = m.G1
	if bn == 0 {
		goto bv
	}
bw:
	y = n
	goto x
bt:
	m.StepsLeft = a - 1
	bl = Fn4342(m, 16846420, 18)
	b = m.M
	a = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = c
		g = d
		h = af
		i = 0
		goto a
	}
	n = bl
	goto bu
bv:
	*(*int32)(unsafe.Add(b, _consts[50])) = n
	if n == 0 {
		af = n
		goto bs
	}
	goto bw
y:
	m.StepsLeft = a - 1
	bp = Fn4347(m, y)
	b = m.M
	a = m.StepsLeft
	aE = 1
	bq = m.G1
	if bq == aE {
		f = c
		g = d
		h = y
		i = aE
		goto a
	}
	z = bp
	goto z
A:
	m.StepsLeft = a - 1
	bs = Fn1647(m, d, z)
	b = m.M
	a = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = c
		g = d
		h = z
		i = 2
		goto a
	}
	ag = bs
	goto B
C:
	switch ag {
	case 0:
		goto bx
	default:
	case 6:
		goto by
	}
bz:
	bx = *(*int32)(unsafe.Add(b, _consts[51]))
	A = bx
	goto D
d:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aF)
	goto bz
bx:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aF = bw & -2
	goto d
by:
	bv = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aF = bv | 1
	goto d
E:
	aG = by
	goto F
G:
	ah = A
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 3) != 0 {
		goto bB
	}
	o = ah
bC:
	bC = m.G1
	if bC == 0 {
		goto bD
	}
bE:
	B = o
	goto H
bB:
	m.StepsLeft = a - 1
	bA = Fn4342(m, 16817992, 21)
	b = m.M
	a = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = c
		g = d
		h = ah
		i = 3
		goto a
	}
	o = bA
	goto bC
bD:
	*(*int32)(unsafe.Add(b, _consts[51])) = o
	if o == 0 {
		ah = o
		goto bA
	}
	goto bE
I:
	m.StepsLeft = a - 1
	bE = Fn4347(m, B)
	b = m.M
	a = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		f = c
		g = d
		h = B
		i = 4
		goto a
	}
	C = bE
	goto J
K:
	m.StepsLeft = a - 1
	bH = Fn1647(m, d, C)
	b = m.M
	a = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		f = c
		g = d
		h = C
		i = 5
		goto a
	}
	ai = bH
	goto L
M:
	switch ai {
	case 0:
		goto bF
	default:
	case 6:
		goto bG
	}
bH:
	bM = *(*int32)(unsafe.Add(b, _consts[52]))
	D = bM
	goto N
e:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aH)
	goto bH
bF:
	bL = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aH = bL & -3
	goto e
bG:
	bK = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aH = bK | 2
	goto e
O:
	aI = bN
	goto P
Q:
	aj = D
bI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 6) != 0 {
		goto bJ
	}
	p = aj
bK:
	bR = m.G1
	if bR == 0 {
		goto bL
	}
bM:
	E = p
	goto R
bJ:
	m.StepsLeft = a - 1
	bP = Fn4342(m, 16817970, 21)
	b = m.M
	a = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = c
		g = d
		h = aj
		i = 6
		goto a
	}
	p = bP
	goto bK
bL:
	*(*int32)(unsafe.Add(b, _consts[52])) = p
	if p == 0 {
		aj = p
		goto bI
	}
	goto bM
S:
	m.StepsLeft = a - 1
	bT = Fn4347(m, E)
	b = m.M
	a = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		f = c
		g = d
		h = E
		i = 7
		goto a
	}
	F = bT
	goto T
U:
	m.StepsLeft = a - 1
	bW = Fn1647(m, d, F)
	b = m.M
	a = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = c
		g = d
		h = F
		i = 8
		goto a
	}
	ak = bW
	goto V
W:
	switch ak {
	case 0:
		goto bN
	default:
	case 6:
		goto bO
	}
bP:
	b1 = *(*int32)(unsafe.Add(b, _consts[53]))
	G = b1
	goto X
f:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aJ)
	goto bP
bN:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aJ = b0 & -5
	goto f
bO:
	bZ = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aJ = bZ | 4
	goto f
Y:
	aK = b2
	goto Z
aa:
	al = G
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 9) != 0 {
		goto bR
	}
	q = al
bS:
	b6 = m.G1
	if b6 == 0 {
		goto bT
	}
bU:
	H = q
	goto ab
bR:
	m.StepsLeft = a - 1
	b4 = Fn4342(m, 16817556, 23)
	b = m.M
	a = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		f = c
		g = d
		h = al
		i = 9
		goto a
	}
	q = b4
	goto bS
bT:
	*(*int32)(unsafe.Add(b, _consts[53])) = q
	if q == 0 {
		al = q
		goto bQ
	}
	goto bU
ac:
	m.StepsLeft = a - 1
	b8 = Fn4347(m, H)
	b = m.M
	a = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		f = c
		g = d
		h = H
		i = 10
		goto a
	}
	I = b8
	goto ad
ae:
	m.StepsLeft = a - 1
	cb = Fn1647(m, d, I)
	b = m.M
	a = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		f = c
		g = d
		h = I
		i = 11
		goto a
	}
	am = cb
	goto af
ag:
	switch am {
	case 0:
		goto bV
	default:
	case 6:
		goto bW
	}
bX:
	cg = *(*int32)(unsafe.Add(b, _consts[54]))
	J = cg
	goto ah
g:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aL)
	goto bX
bV:
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aL = cf & -9
	goto g
bW:
	ce = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aL = ce | 8
	goto g
ai:
	aM = ch
	goto aj
ak:
	an = J
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 12) != 0 {
		goto bZ
	}
	r = an
b0:
	cl = m.G1
	if cl == 0 {
		goto b1
	}
b2:
	K = r
	goto al
bZ:
	m.StepsLeft = a - 1
	cj = Fn4342(m, 16818873, 20)
	b = m.M
	a = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = c
		g = d
		h = an
		i = 12
		goto a
	}
	r = cj
	goto b0
b1:
	*(*int32)(unsafe.Add(b, _consts[54])) = r
	if r == 0 {
		an = r
		goto bY
	}
	goto b2
am:
	m.StepsLeft = a - 1
	cn = Fn4347(m, K)
	b = m.M
	a = m.StepsLeft
	co = m.G1
	if co == 1 {
		f = c
		g = d
		h = K
		i = 13
		goto a
	}
	L = cn
	goto an
ao:
	m.StepsLeft = a - 1
	cq = Fn1647(m, d, L)
	b = m.M
	a = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = c
		g = d
		h = L
		i = 14
		goto a
	}
	ao = cq
	goto ap
aq:
	switch ao {
	case 0:
		goto b3
	default:
	case 6:
		goto b4
	}
b5:
	cv = *(*int32)(unsafe.Add(b, _consts[55]))
	N = cv
	goto ar
h:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aN)
	goto b5
b3:
	cu = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aN = cu & -17
	goto h
b4:
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aN = ct | 16
	goto h
as:
	aO = cw
	goto at
au:
	ap = N
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 15) != 0 {
		goto b7
	}
	s = ap
b8:
	cA = m.G1
	if cA == 0 {
		goto b9
	}
ca:
	O = s
	goto av
b7:
	m.StepsLeft = a - 1
	cy = Fn4342(m, 16818848, 24)
	b = m.M
	a = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = c
		g = d
		h = ap
		i = 15
		goto a
	}
	s = cy
	goto b8
b9:
	*(*int32)(unsafe.Add(b, _consts[55])) = s
	if s == 0 {
		ap = s
		goto b6
	}
	goto ca
aw:
	m.StepsLeft = a - 1
	cC = Fn4347(m, O)
	b = m.M
	a = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = c
		g = d
		h = O
		i = 16
		goto a
	}
	P = cC
	goto ax
ay:
	m.StepsLeft = a - 1
	cF = Fn1647(m, d, P)
	b = m.M
	a = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		f = c
		g = d
		h = P
		i = 17
		goto a
	}
	aq = cF
	goto az
aA:
	switch aq {
	case 0:
		goto cb
	default:
	case 6:
		goto cc
	}
cd:
	cK = *(*int32)(unsafe.Add(b, _consts[56]))
	Q = cK
	goto aB
i:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aP)
	goto cd
cb:
	cJ = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aP = cJ & -33
	goto i
cc:
	cI = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aP = cI | 32
	goto i
aC:
	aQ = cL
	goto aD
aE:
	ar = Q
ce:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 18) != 0 {
		goto cf
	}
	t = ar
cg:
	cP = m.G1
	if cP == 0 {
		goto ch
	}
ci:
	R = t
	goto aF
cf:
	m.StepsLeft = a - 1
	cN = Fn4342(m, 16824949, 21)
	b = m.M
	a = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = c
		g = d
		h = ar
		i = 18
		goto a
	}
	t = cN
	goto cg
ch:
	*(*int32)(unsafe.Add(b, _consts[56])) = t
	if t == 0 {
		ar = t
		goto ce
	}
	goto ci
aG:
	m.StepsLeft = a - 1
	cR = Fn4347(m, R)
	b = m.M
	a = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		f = c
		g = d
		h = R
		i = 19
		goto a
	}
	S = cR
	goto aH
aI:
	m.StepsLeft = a - 1
	cU = Fn1647(m, d, S)
	b = m.M
	a = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		f = c
		g = d
		h = S
		i = 20
		goto a
	}
	as = cU
	goto aJ
aK:
	switch as {
	case 0:
		goto cj
	default:
	case 6:
		goto ck
	}
cl:
	cZ = *(*int32)(unsafe.Add(b, _consts[57]))
	T = cZ
	goto aL
j:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aR)
	goto cl
cj:
	cY = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aR = cY & -193
	goto j
ck:
	cX = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aR = cX&-193 | 64
	goto j
aM:
	aS = c0
	goto aN
aO:
	at = T
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 21) != 0 {
		goto cn
	}
	u = at
co:
	c4 = m.G1
	if c4 == 0 {
		goto cp
	}
cq:
	U = u
	goto aP
cn:
	m.StepsLeft = a - 1
	c2 = Fn4342(m, 16824883, 27)
	b = m.M
	a = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = d
		h = at
		i = 21
		goto a
	}
	u = c2
	goto co
cp:
	*(*int32)(unsafe.Add(b, _consts[57])) = u
	if u == 0 {
		at = u
		goto cm
	}
	goto cq
aQ:
	m.StepsLeft = a - 1
	c6 = Fn4347(m, U)
	b = m.M
	a = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		f = c
		g = d
		h = U
		i = 22
		goto a
	}
	V = c6
	goto aR
aS:
	m.StepsLeft = a - 1
	c9 = Fn1647(m, d, V)
	b = m.M
	a = m.StepsLeft
	da = m.G1
	if da == 1 {
		f = c
		g = d
		h = V
		i = 23
		goto a
	}
	au = c9
	goto aT
aU:
	switch au {
	case 0:
		goto cr
	default:
	case 6:
		goto cs
	}
ct:
	de = *(*int32)(unsafe.Add(b, _consts[58]))
	W = de
	goto aV
k:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aT)
	goto ct
cr:
	dd = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aT = dd & -257
	goto k
cs:
	dc = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aT = dc | 256
	goto k
aW:
	aU = df
	goto aX
aY:
	av = W
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 24) != 0 {
		goto cv
	}
	v = av
cw:
	dj = m.G1
	if dj == 0 {
		goto cx
	}
cy:
	X = v
	goto aZ
cv:
	m.StepsLeft = a - 1
	dh = Fn4342(m, 16859685, 16)
	b = m.M
	a = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = c
		g = d
		h = av
		i = 24
		goto a
	}
	v = dh
	goto cw
cx:
	*(*int32)(unsafe.Add(b, _consts[58])) = v
	if v == 0 {
		av = v
		goto cu
	}
	goto cy
a0:
	m.StepsLeft = a - 1
	dl = Fn4347(m, X)
	b = m.M
	a = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = c
		g = d
		h = X
		i = 25
		goto a
	}
	Y = dl
	goto a1
a2:
	m.StepsLeft = a - 1
	do = Fn1647(m, d, Y)
	b = m.M
	a = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = c
		g = d
		h = Y
		i = 26
		goto a
	}
	aw = do
	goto a3
a4:
	switch aw {
	case 0:
		goto cz
	default:
	case 6:
		goto cA
	}
cB:
	dt = *(*int32)(unsafe.Add(b, _consts[59]))
	Z = dt
	goto a5
l:
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aV)
	goto cB
cz:
	ds = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aV = ds & -513
	goto l
cA:
	dr = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	aV = dr | 512
	goto l
a6:
	aW = du
	goto a7
a8:
	ax = Z
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 27) != 0 {
		goto cD
	}
	w = ax
cE:
	dy = m.G1
	if dy == 0 {
		goto cF
	}
cG:
	aa = w
	goto a9
cD:
	m.StepsLeft = a - 1
	dw = Fn4342(m, 16824503, 11)
	b = m.M
	a = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		f = c
		g = d
		h = ax
		i = 27
		goto a
	}
	w = dw
	goto cE
cF:
	*(*int32)(unsafe.Add(b, _consts[59])) = w
	if w == 0 {
		ax = w
		goto cC
	}
	goto cG
ba:
	m.StepsLeft = a - 1
	dA = Fn4347(m, aa)
	b = m.M
	a = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = d
		h = aa
		i = 28
		goto a
	}
	l = dA
	goto bb
bc:
	m.StepsLeft = a - 1
	dD = Fn1647(m, d, l)
	b = m.M
	a = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		f = c
		g = d
		h = l
		i = 29
		goto a
	}
	j = dD
	goto bd
be:
	aX = l
	goto bf
bg:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 30) != 0 {
		goto cH
	}
	aY = j
cI:
	ay = aY
	goto bh
cH:
	m.StepsLeft = a - 1
	dI = Fn2657(m, j)
	b = m.M
	a = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = c
		g = j
		h = l
		i = 30
		goto a
	}
	aY = dI
	goto cI
bi:
	*(*int32)(unsafe.Add(b, uint32(c+4))) = ay
	m.StepsLeft = a
	return
bj:
	dM = *(*int32)(unsafe.Add(b, _consts[17]))
	ad = dM
	goto bk
bl:
	m.StepsLeft = a - 1
	Fn1016(m, ad, 16824008, 0)
	b = m.M
	a = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = ad
		g = ab
		h = ac
		i = 31
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int64)(unsafe.Add(b, uint32(aZ))) = 4294967297
	goto c
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, hX, hY, hZ, h0, h1, g, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, j, c, k, af int32
	var O, R, cN, cO, eg, eh, ei, a8, aw, ej, ag, ek, el, ax, ay, aR int32
	var ah, io, ip, iq, ir, is, it, iu, i, iv, iw, em, ix, bw, iy, bx int32
	var iz, en, by, iA, cP, aS, eo, ep, eq, er, cQ, es, et, eu, cR, ev int32
	var ew, iB, a9, cS, iC, bz, iD, bA, iE, ex, bB, iF, cT, aT, ey, ez int32
	var eA, eB, cU, eC, eD, eE, cV, eF, eG, iG, ba, eH, eI, iH, bC, iI int32
	var bD, iJ, eJ, bE, iK, cW, aU, eK, eL, eM, eN, cX, eO, eP, eQ, cY int32
	var eR, eS, iL, bb, eT, eU, eV, eW, eX, iM, cZ, e, d, aV, c0, aF int32
	var bc, iN, eY, iO, iP, bF, iQ, iR, bG, iS, bH, iT, eZ, bI, iU, c1 int32
	var aW, e0, e1, e2, e3, c2, e4, e5, e6, c3, e7, e8, iV, bd, az, aX int32
	var e9, aA, fa, bJ, fb, fc, c4, c5, fd, bK, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, c6, iW, ft, iX, fu, iY, fv int32
	var be, c7, fw, c8, bL, bM, bN, fx, fy, fz, fA, fB, c9, da, db, dc int32
	var bO, fC, fD, fE, dd, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, de, aY, bP, aG, df, fT, iZ, bf, i0, fU, i1, fV, i2 int32
	var fW, dg, fX, aZ, bg, bQ, fY, i3, fZ, i4, f0, i5, f1, dh, f2, f3 int32
	var f4, f5, f6, aB, aC, i6, i7, f7, i8, di, i9, aH, ja, an, f8, bR int32
	var jb, jc, f9, dj, ga, gb, gc, dk, jd, je, gd, ge, jf, bS, dl, dm int32
	var bT, P, bh, W, S, T, X, jg, dn, jh, ji, jj, jk, jl, do, jm int32
	var jn, jo, bU, gf, gg, jp, jq, jr, js, jt, ju, jv, gh, jw, gi, bV int32
	var aI, jx, gj, dp, dq, dr, jy, gk, jz, jA, bW, jB, jC, gl, gm, gn int32
	var jD, gp, jE, gq, jF, jG, jH, jI, jJ, jK, ds, jL, jM, jN, gr, jO int32
	var ai, jP, jQ, gs, bX, aJ, jR, gt, gu, dt, a0, du, bi, gv, dv, gw int32
	var gx, bY, bZ, gy, gz, jS, dw, gA, gB, bj, jT, jU, jV, bk, jW, jX int32
	var jY, bl, jZ, gC, gD, gE, gF, gG, dx, a1, gH, gI, a2, j0, aj, b0 int32
	var gJ, b1, j1, b2, dy, b3, dz, dA, dB, b4, gK, b5, b6, j2, gL, gM int32
	var j3, gN, gO, dC, b7, dD, dE, dF, b8, gP, b9, ca, gQ, aK, aL, aM int32
	var aN, aO, j4, gR, gS, ap, ak, Y, dG, ao, Z, bm, a3, j5, j6, gT int32
	var j7, j8, j9, gU, ka, gV, kb, cb, dH, kc, dI, kd, ke, kf, kg, kh int32
	var dJ, ki, kj, kk, cc, gW, gX, kl, km, kn, ko, kp, kq, kr, gY, ks int32
	var gZ, cd, aP, kt, g0, dK, dL, dM, ku, g1, kv, kw, ce, kx, ky, g2 int32
	var g3, g4, kz, g5, kA, g6, kB, kC, kD, kE, kF, kG, dN, kH, kI, kJ int32
	var g7, kK, aa, kL, kM, g8, aD, cf, kN, g9, ha, dO, a4, dP, bn, hb int32
	var dQ, hc, hd, cg, ch, he, hf, kO, hg, aQ, kP, kQ, hh, kR, kS, kT int32
	var hi, bo, kU, kV, kW, bp, kX, hj, hk, hl, hm, hn, a5, dR, a6, ho int32
	var kY, al, ci, cj, dS, dT, ck, dU, dV, dW, cl, hp, cm, cn, kZ, hq int32
	var hr, k0, dX, hs, dY, co, dZ, d0, d1, cp, ht, cq, cr, hu, aq, ar int32
	var as, at, au, k1, aE, l, f, ab, U, ac, E, F, G, H, I, J int32
	var K, k2, k3, L, k4, k5, k6, hv, k7, k8, k9, hw, cs, la, ct, lb int32
	var hx, lc, ld, le, lf, lg, cu, lh, li, lj, lk, d2, d3, cv, hy, ll int32
	var lm, ln, lo, lp, lq, lr, hz, ls, lt, bq, d4, d5, lu, hA, d6, lv int32
	var lw, hB, lx, ly, lz, lA, lB, lC, lD, cw, lE, lF, lG, hC, lH, hD int32
	var lI, br, lJ, lK, hE, hF, hG, d7, bs, am, lL, cx, lM, lN, lO, d8 int32
	var lP, lQ, lR, cy, lS, hH, lT, lU, lV, lW, lX, hI, lY, lZ, cz, hJ int32
	var l6, l7, l8, l9, ma, mb, mc, hK, md, me, d9, mf, hL, ea, mg, mh int32
	var hM, mi, mj, mk, ml, mm, mn, mo, hN, mp, mq, mr, hO, ms, V, mt int32
	var hP, mu, mv, cA, hQ, bt, ad, ae, mw, mx, my, av, mz, cB, mA, mB int32
	var mC, cC, mD, cD, mE, mF, mG, cE, mH, mI, mJ, cF, a7, mK, mL, mM int32
	var bu, mN, hR, mO, mP, mQ, mR, cG, cH, mS, mT, mU, mV, hS, mW, eb int32
	var cI, mX, mY, mZ, m0, m1, hT, bv, m2, ec, cJ, ed, ee, ef, cK, hU int32
	var cL, cM, hV, hW, Q, m3, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, m4, m5, m6, m7, m8, m9, h, na, nb int32
	var nc int32
	_, _, _, _ = iZ, mP, mT, mY
	N = 0
	hX = m.G1
	if hX == 2 {
		goto Q
	}
	j = l0
	c = l1
	k = l2
	af = l3
	O = l4
	R = l5
	cN = N
	cO = N
	eg = N
	eh = N
	ei = N
	a8 = N
	aw = N
	ej = N
	ag = N
	ek = N
	el = N
	ax = N
	ay = N
	aR = N
	ah = N
R:
	io = m.G1
	if io == 2 {
		goto S
	}
	i = N
T:
	iv = m.G1
	if iv == 0 {
		goto U
	}
	cZ = cO
	e = eg
	d = eh
	aV = ei
	c0 = ej
	aF = ek
	bc = el
V:
	iN = m.G1
	eY = 0
	if base.B2i32(iN == eY)|base.B2i32(i == eY) != 0 {
		goto W
	}
	bF = c0
X:
	iQ = m.G1
	if iQ == 0 {
		goto Y
	}
	aB = cN
	aC = cZ
Z:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(i == 1) != 0 {
		goto aa
	}
	di = bF
ab:
	i9 = m.G1
	if i9 != 0 {
		goto ac
	}
	aH = base.B2i32(di == 0)
ad:
	ja = m.G1
	if ja == 0 {
		goto ae
	}
	bS = af
	dl = aB
	dm = aC
	bT = aV
	P = a8
	bh = aw
	W = aH
	S = ax
	T = ay
	X = aR
af:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(i == 2) != 0 {
		goto ag
	}
	ai = bS
ah:
	jP = m.G1
	if jP == 0 {
		goto ai
	}
	bX = dl
	aJ = dm
aj:
	jR = m.G1
	if jR == 0 {
		goto ak
	}
	bj = bX
al:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(i == 3) != 0 {
		goto am
	}
	bk = bT
an:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 4) != 0 {
		goto ao
	}
	bl = aJ
ap:
	jZ = m.G1
	if jZ == 0 {
		goto aq
	}
	gE = ai
	gF = O
	gG = bj
ar:
	dx = gE
	a1 = gF
	gH = gG
	gI = bl
	a2 = bk
as:
	j0 = m.G1
	if j0 == 0 {
		goto at
	}
	aK = dx
	aL = a1
	aM = gH
	aN = gI
	aO = a2
e:
	j4 = m.G1
	if j4 == 0 {
		goto au
	}
	gR = aK
	gS = aN
	ap = ah
av:
	ak = gR
	Y = aL
	dG = aM
	ao = gS
	Z = aO
	bm = bh
	a3 = ag
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = m.G1
	if j5 == 0 {
		goto ax
	}
	cb = dG
	dH = bm
ay:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(i == 5) != 0 {
		goto az
	}
	aa = cb
aA:
	kL = m.G1
	if kL == 0 {
		goto aB
	}
	aD = dH
	cf = a3
aC:
	kN = m.G1
	if kN == 0 {
		goto aD
	}
	aQ = cf
aE:
	kP = m.G1
	if kP == 0 {
		goto aF
	}
aG:
	kQ = m.G1
	if Z != 0 {
		goto aH
	}
	hh = 1
aI:
	if hh != 0 {
		goto aJ
	}
	bo = Z
aK:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(i == 7) != 0 {
		goto aL
	}
	bp = aD
aM:
	kX = m.G1
	if kX == 0 {
		goto aN
	}
	hl = Y
	hm = aa
	hn = bp
aO:
	a5 = hl
	dR = hm
	a6 = bo
	ho = hn
aP:
	kY = m.G1
	if kY == 0 {
		goto aQ
	}
	aq = a5
	ar = dR
	as = a6
	at = ho
	au = aQ
c:
	k1 = m.G1
	if k1 == 0 {
		goto aR
	}
	aE = ak
	l = aq
	f = ar
	ab = ao
	U = as
	ac = P
	E = at
	F = W
	G = au
	H = S
	I = T
	J = X
	K = ap
d:
	k2 = m.G1
	if k2 == 0 {
		goto aS
	}
	L = aE
aT:
	k4 = m.G1
	if k4 == 0 {
		goto aU
	}
aV:
	k6 = m.G1
	if U != 0 {
		goto aW
	}
	hv = 1
aX:
	if hv != 0 {
		goto aY
	}
	cs = U
aZ:
	la = m.G1
	if la == 0 {
		goto a0
	}
	ct = j
a1:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(i == 9) != 0 {
		goto a2
	}
	hD = ct
a3:
	lI = m.G1
	if lI == 0 {
		goto a4
	}
	hF = hD
	hG = ab
a5:
	d7 = hF
	bs = hG
	am = cs
w:
	lL = m.G1
	if lL != 0 {
		goto a6
	}
	cx = e + 24
a7:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(i == 10) != 0 {
		goto a8
	}
	d8 = cx
a9:
	lP = m.G1
	if lP == 0 {
		goto ba
	}
	cy = d8
bb:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(i == 11) != 0 {
		goto bc
	}
	V = ac
bd:
	mt = m.G1
	if mt == 0 {
		goto be
	}
	bt = cy
	ad = c
	ae = bs
bf:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(i == 12) != 0 {
		goto bg
	}
	av = d
bh:
	mz = m.G1
	if mz == 0 {
		goto bi
	}
	cB = bt
bj:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(i == 13) != 0 {
		goto bk
	}
	cC = cB
bl:
	mD = m.G1
	if mD == 0 {
		goto bm
	}
	cD = cC
bn:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(i == 14) != 0 {
		goto bo
	}
	cE = cD
bp:
	mH = m.G1
	if mH == 0 {
		goto bq
	}
	cF = cE
	a7 = f
br:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(i == 15) != 0 {
		goto bs
	}
	bu = cF
bt:
	mN = m.G1
	if bu != 0 {
		goto bu
	}
	hR = 1
bv:
	if hR == 0 {
		cG = bu
		cH = a7
		goto x
	}
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(i == 16) != 0 {
		goto bw
	}
bx:
	mR = m.G1
	if mR == 0 {
		Q = a7
		goto b
	}
	cG = bu
	cH = a7
x:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(i == 17) != 0 {
		goto by
	}
bz:
	mV = m.G1
	if mV == 0 {
		goto bA
	}
	eb = cG
	cI = cH
y:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(i == 18) != 0 {
		goto bB
	}
bC:
	m0 = m.G1
	if m0 == 0 {
		goto bD
	}
	bv = cI
f:
	m2 = m.G1
	if m2 == 0 {
		goto bE
	}
	hW = bv
bF:
	Q = hW
b:
	m3 = m.G1
	if m3 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 84
	h1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ib = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ic = *(*int32)(unsafe.Add(a, uint32(g)+44))
	id = *(*int32)(unsafe.Add(a, uint32(g)+48))
	ie = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ig = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ih = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ii = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+68))
	ik = *(*int32)(unsafe.Add(a, uint32(g)+72))
	il = *(*int32)(unsafe.Add(a, uint32(g)+76))
	im = *(*int32)(unsafe.Add(a, uint32(g)+80))
	in = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = h2
	c = in
	k = h3
	af = h4
	O = h5
	R = h6
	cN = h7
	cO = h8
	eg = h9
	eh = ia
	ei = ic
	a8 = ib
	aw = id
	ej = ie
	ag = ig
	ek = ih
	el = ii
	ax = ij
	ay = ik
	aR = il
	ah = im
	goto R
a:
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = D
	m6 = m.G2
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = m8 + 4
	m9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = C
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc + 84
	m.StepsLeft = b
	return 0
S:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	i = iu
	goto T
U:
	iw = m.G0
	em = iw - 32
	m.G0 = em
	if R != 0 {
		goto bH
	}
bI:
	if k != 0 {
		goto bJ
	}
	if c&3 == 0 {
		aU = c
		goto g
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iH == 0 {
		goto bK
	}
	bC = c + 1
	if bC&3 == 0 {
		aU = bC
		goto g
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if iI == 0 {
		bb = bC
		goto h
	}
	bD = c + 2
	if bD&3 == 0 {
		aU = bD
		goto g
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if iJ == 0 {
		bb = bD
		goto h
	}
	eJ = 3
	bE = c + eJ
	if bE&eJ == 0 {
		aU = bE
		goto g
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if iK == 0 {
		bb = bE
		goto h
	}
	cW = c + 4
	if cW&3 != 0 {
		bb = cW
		goto h
	}
	aU = cW
g:
	eK = aU - 5
	eL = aU - 4
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = 4
	eN = eK + eM
	cX = eL + eM
	eO = *(*int32)(unsafe.Add(a, uint32(cX)))
	eP = -2139062144
	if (16843008-eO|eO)&eP == eP {
		eK = eN
		eL = cX
		goto bL
	}
	eQ = eN
	cY = cX
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = 1
	eS = eQ + eR
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if iL != 0 {
		eQ = eS
		cY = cY + eR
		goto bM
	}
	bb = eS
h:
	eT = bb - c
bN:
	eU = cO
	eV = eT
	eW = 0
bO:
	eX = j + 224
	iM = *(*int32)(unsafe.Add(a, uint32(eX)))
	cZ = eU
	e = em
	d = eV
	aV = 0
	c0 = eX
	aF = iM
	bc = eW
	goto V
bH:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	goto bI
bJ:
	if k&3 == 0 {
		aS = k
		goto i
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ix == 0 {
		goto bP
	}
	bw = k + 1
	if bw&3 == 0 {
		aS = bw
		goto i
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if iy == 0 {
		a9 = bw
		goto j
	}
	bx = k + 2
	if bx&3 == 0 {
		aS = bx
		goto i
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if iz == 0 {
		a9 = bx
		goto j
	}
	en = 3
	by = k + en
	if by&en == 0 {
		aS = by
		goto i
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if iA == 0 {
		a9 = by
		goto j
	}
	cP = k + 4
	if cP&3 != 0 {
		a9 = cP
		goto j
	}
	aS = cP
i:
	eo = aS - 5
	ep = aS - 4
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 4
	er = eo + eq
	cQ = ep + eq
	es = *(*int32)(unsafe.Add(a, uint32(cQ)))
	et = -2139062144
	if (16843008-es|es)&et == et {
		eo = er
		ep = cQ
		goto bQ
	}
	eu = er
	cR = cQ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 1
	ew = eu + ev
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if iB != 0 {
		eu = ew
		cR = cR + ev
		goto bR
	}
	a9 = ew
j:
	cS = a9 - k
bS:
	if c&3 == 0 {
		aT = c
		goto k
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iC == 0 {
		goto bT
	}
	bz = c + 1
	if bz&3 == 0 {
		aT = bz
		goto k
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if iD == 0 {
		ba = bz
		goto l
	}
	bA = c + 2
	if bA&3 == 0 {
		aT = bA
		goto k
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if iE == 0 {
		ba = bA
		goto l
	}
	ex = 3
	bB = c + ex
	if bB&ex == 0 {
		aT = bB
		goto k
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if iF == 0 {
		ba = bB
		goto l
	}
	cT = c + 4
	if cT&3 != 0 {
		ba = cT
		goto l
	}
	aT = cT
k:
	ey = aT - 5
	ez = aT - 4
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 4
	eB = ey + eA
	cU = ez + eA
	eC = *(*int32)(unsafe.Add(a, uint32(cU)))
	eD = -2139062144
	if (16843008-eC|eC)&eD == eD {
		ey = eB
		ez = cU
		goto bU
	}
	eE = eB
	cV = cU
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 1
	eG = eE + eF
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if iG != 0 {
		eE = eG
		cV = cV + eF
		goto bV
	}
	ba = eG
l:
	eH = ba - c
bW:
	if af != 0 {
		goto bX
	}
	eI = 115
bY:
	eU = cS
	eV = eH - cS
	eW = eI
	goto bO
bP:
	cS = 0
	goto bS
bT:
	eH = 0
	goto bW
bX:
	eI = 114
	goto bY
bK:
	eT = 0
	goto bN
W:
	m.StepsLeft = b - 1
	iO = Fn2503(m, j)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		n = j
		o = c
		p = af
		q = O
		r = cN
		s = cZ
		t = d
		u = aV
		v = a8
		w = aw
		x = c0
		y = ag
		z = ax
		A = ay
		B = aR
		C = ah
		D = 0
		goto a
	}
	bF = iO
	goto X
Y:
	if c&3 == 0 {
		aW = c
		goto m
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if iR == 0 {
		goto bZ
	}
	bG = c + 1
	if bG&3 == 0 {
		aW = bG
		goto m
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if iS == 0 {
		bd = bG
		goto n
	}
	bH = c + 2
	if bH&3 == 0 {
		aW = bH
		goto m
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if iT == 0 {
		bd = bH
		goto n
	}
	eZ = 3
	bI = c + eZ
	if bI&eZ == 0 {
		aW = bI
		goto m
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if iU == 0 {
		bd = bI
		goto n
	}
	c1 = c + 4
	if c1&3 != 0 {
		bd = c1
		goto n
	}
	aW = c1
m:
	e0 = aW - 5
	e1 = aW - 4
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 4
	e3 = e0 + e2
	c2 = e1 + e2
	e4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	e5 = -2139062144
	if (16843008-e4|e4)&e5 == e5 {
		e0 = e3
		e1 = c2
		goto b0
	}
	e6 = e3
	c3 = c2
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = 1
	e8 = e6 + e7
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if iV != 0 {
		e6 = e8
		c3 = c3 + e7
		goto b1
	}
	bd = e8
n:
	az = bd - c
b2:
	aX = -22609762
	e9 = 0
	if uint32(az) < 4 {
		goto b3
	}
	aA = c & 3
	switch aA - 1 {
	case 0:
		goto b4
	case 1:
		ft = e9
		goto z
	case 2:
		fu = e9
		goto A
	default:
	}
	fa = 4
	bJ = az - fa
	if bJ&fa != 0 {
		goto b5
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	fc = int32(uint32(fb*-862048943)>>15) | fb*1520566272 ^ aX
	c4 = c + 4
	c5 = int32(uint32(fc*461845907)>>21) | fc*967612416
	fd = bJ
b6:
	if uint32(bJ) < 4 {
		aZ = c4
		bg = c5
		bQ = bJ
		goto o
	}
	bK = c4
	fe = c5
	ff = fd
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	fh = -862048943
	fi = 15
	fj = 1520566272
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = int32(uint32(fk*fh)>>(uint(fi)%32)) | fk*fj ^ fe
	fm = 461845907
	fn = 21
	fo = 967612416
	fp = int32(uint32(fg*fh)>>(uint(fi)%32)) | fg*fj ^ (int32(uint32(fl*fm)>>(uint(fn)%32)) | fl*fo)
	fq = int32(uint32(fp*fm)>>(uint(fn)%32)) | fp*fo
	fr = 8
	fs = bK + fr
	c6 = ff - fr
	if 3 < uint32(c6) {
		bK = fs
		fe = fq
		ff = c6
		goto b7
	}
	aZ = fs
	bg = fq
	bQ = c6
o:
	fY = 0
	switch bQ - 1 {
	case 0:
		f0 = fY
		goto B
	case 1:
		fZ = fY
		goto C
	case 2:
		goto b8
	default:
		f2 = bg
	}
b9:
	f3 = az ^ f2
	f4 = 16
	f5 = (int32(uint32(f3)>>(uint(f4)%32)) ^ f3) * -2048144789
	f6 = (int32(uint32(f5)>>13) ^ f5) * -1028477387
	aB = int32(uint32(f6)>>(uint(f4)%32)) ^ f6
	aC = e + 24
	goto Z
bZ:
	az = 0
	goto b2
D:
	f2 = (f1 ^ dh - base.I32_rotl(dh, int32(7))) * 461845907
	goto b9
b3:
	aZ = c
	bg = aX
	bQ = az
	goto o
A:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	fv = 3
	be = aA << (uint(fv) % 32)
	c7 = (fu | iY) << (uint(be) % 32)
	fw = 4
	c8 = fw - aA
	bL = c8 << (uint(fv) % 32)
	bM = c + c8
	bN = az - c8
	if uint32(bN) < uint32(fw) {
		aY = bM
		bP = aX
		aG = bN
		df = c7
		goto E
	}
	fx = az + aA
	if fx&4 == 0 {
		goto ca
	}
	c9 = bM
	da = aX
	db = bN
	dc = c7
cb:
	if fx&-4 == 8 {
		aY = c9
		bP = da
		aG = db
		df = dc
		goto E
	}
	bO = c9
	fC = da
	fD = db
	fE = dc
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(bO)))
	fG = int32(int64(dd<<(uint(bL)%32)) | int64(int32(uint32(fF)>>(uint(be)%32))))
	fH = -862048943
	fI = 15
	fJ = 1520566272
	fK = int32(int64(int32(uint32(fE)>>(uint(be)%32))) | int64(fF<<(uint(bL)%32)))
	fL = int32(uint32(fK*fH)>>(uint(fI)%32)) | fK*fJ ^ fC
	fM = 461845907
	fN = 21
	fO = 967612416
	fP = int32(uint32(fG*fH)>>(uint(fI)%32)) | fG*fJ ^ (int32(uint32(fL*fM)>>(uint(fN)%32)) | fL*fO)
	fQ = int32(uint32(fP*fM)>>(uint(fN)%32)) | fP*fO
	fR = 8
	fS = bO + fR
	de = fD - fR
	if 3 < uint32(de) {
		bO = fS
		fC = fQ
		fD = de
		fE = dd
		goto cc
	}
	aY = fS
	bP = fQ
	aG = de
	df = dd
E:
	fT = 0
	iZ = base.B2i32(uint32(aG) < uint32(aA))
	if uint32(aG) < uint32(aA) {
		goto cd
	}
	bf = aA
ce:
	switch bf - 1 {
	case 0:
		fV = fT
		goto F
	case 1:
		fU = fT
		goto G
	case 2:
		goto cf
	default:
		fW = bf
	}
cg:
	dg = int32(int64(fW<<(uint(bL)%32)) | int64(int32(uint32(df)>>(uint(be)%32))))
	if uint32(aG) < uint32(aA) {
		f1 = bP
		dh = dg
		goto D
	}
	fX = dg*1520566272 | int32(uint32(dg*-862048943)>>15) ^ bP
	aZ = aY + bf
	bg = int32(uint32(fX*461845907)>>21) | fX*967612416
	bQ = aG - bf
	goto o
z:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	fu = iX<<8 | ft
	goto A
b4:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	ft = iW << 16
	goto z
b5:
	c4 = c
	c5 = aX
	fd = az
	goto b6
ca:
	fy = *(*int32)(unsafe.Add(a, uint32(bM)))
	fz = int32(int64(int32(uint32(c7)>>(uint(be)%32))) | int64(fy<<(uint(bL)%32)))
	fA = int32(uint32(fz*-862048943)>>15) | fz*1520566272 ^ aX
	fB = 4
	c9 = bM + fB
	da = int32(uint32(fA*461845907)>>21) | fA*967612416
	db = bN - fB
	dc = fy
	goto cb
cd:
	bf = aG
	goto ce
F:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fW = fV | i2
	goto cg
G:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+1))))
	fV = i1<<8 | fU
	goto F
cf:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+2))))
	fU = i0 << 16
	goto G
B:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	f1 = bg
	dh = f0 | i5
	goto D
C:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	f0 = i4<<8 | fZ
	goto B
b8:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+2))))
	fZ = i3 << 16
	goto C
aa:
	m.StepsLeft = b - 1
	i7 = Fn3944(m, bF, aB, aC)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	i8 = m.G1
	if i8 == f7 {
		n = j
		o = c
		p = af
		q = O
		r = aB
		s = aC
		t = d
		u = aV
		v = a8
		w = aw
		x = bF
		y = ag
		z = ax
		A = ay
		B = aR
		C = ah
		D = f7
		goto a
	}
	di = i7
	goto ab
ac:
	aH = di
	goto ad
ae:
	if aH != 0 {
		aE = af
		l = O
		f = aB
		ab = aC
		U = aV
		ac = a8
		E = aw
		F = aH
		G = ag
		H = ax
		I = ay
		J = aR
		K = ah
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if an == 2 {
		aE = af
		l = O
		f = aB
		ab = aC
		U = aV
		ac = an
		E = aw
		F = aH
		G = ag
		H = ax
		I = ay
		J = aR
		K = ah
		goto d
	}
	f8 = 0
	bR = an & 1
	if bR != 0 {
		goto ch
	}
	if an == 0 {
		aE = af
		l = O
		f = aB
		ab = aC
		U = f8
		ac = an
		E = aw
		F = aH
		G = ag
		H = ax
		I = ay
		J = bR
		K = ah
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(an)))
	if jb == 0 {
		aE = af
		l = O
		f = aB
		ab = aC
		U = f8
		ac = an
		E = aw
		F = aH
		G = ag
		H = ax
		I = ay
		J = bR
		K = ah
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(an+8)))
	f9 = jc
ci:
	dj = 0
	ga = base.B2i32(af != dj)
	gb = base.B2i32(af == dj)
	gc = aF + 8
	dk = base.B2i32(k != dj)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if jd&32 != 0 {
		goto cj
	}
	je = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	gd = je
ck:
	ge = f9 << 2
	jf = *(*int32)(unsafe.Add(a, uint32(gd+ge)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = jf
	bS = e + 28
	dl = ge
	dm = dk
	bT = gb
	P = an
	bh = ga
	W = gc
	S = ga & dk
	T = dk & gb
	X = bR
	goto af
ch:
	f9 = an >> 1
	goto ci
cj:
	gd = gc
	goto ck
ag:
	dn = 0
	jh = m.G1
	if jh == 2 {
		goto cl
	}
	bU = bS
	gf = dn
	gg = dn
cm:
	jp = m.G1
	if jp == 2 {
		goto cn
	}
	gh = dn
co:
	jw = m.G1
	if jw == 0 {
		goto cp
	}
	bV = gf
	aI = gg
cq:
	jx = m.G1
	if jx == 0 {
		goto cr
	}
	dr = bV
cs:
	jy = m.G1
	gk = 0
	if base.B2i32(jy == gk)|base.B2i32(gh == gk) != 0 {
		goto ct
	}
	bW = aI
cu:
	jB = m.G1
	if jB == 0 {
		goto cv
	}
	gl = dr
cw:
	gm = gl
	gn = bW
cx:
	jD = m.G1
	if jD == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	jO = m.G1
	if jO == 1 {
		n = j
		o = c
		p = bS
		q = O
		r = dl
		s = dm
		t = d
		u = bT
		v = P
		w = bh
		x = W
		y = ag
		z = S
		A = T
		B = X
		C = ah
		D = 2
		goto a
	}
	ai = gr
	goto ah
cl:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 12
	jl = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(do)))
	jn = *(*int32)(unsafe.Add(a, uint32(do)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(do)+8))
	bU = jm
	gf = jo
	gg = jn
	goto cm
cz:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bU
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dr
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 12
	gr = 0
	goto H
cn:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	gh = jv
	goto co
cp:
	gi = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = base.B2i32(gi == 0)
	aI = gi
	goto cq
cr:
	if bV != 0 {
		dq = bV
		goto I
	}
	gj = aI & 3
	if gj != 0 {
		dq = gj
		goto I
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dp&31 == 5 {
		gm = dp
		gn = aI
		goto cx
	}
	dq = dp
I:
	dr = dq
	goto cs
ct:
	m.StepsLeft = b - 1
	jz = Fn2845(m, aI, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto cz
	}
	bW = jz
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW
	jC = *(*int32)(unsafe.Add(a, uint32(bW)))
	gl = jC
	goto cw
cy:
	gp = gn + 12
	if gm&8192 != 0 {
		goto cA
	}
	gq = gp
cB:
	gr = gq
	goto H
cA:
	jE = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = jE
	goto cB
ai:
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gs = *(*int32)(unsafe.Add(a, uint32(jQ+8)))
	bX = base.B2i32(gs < d)
	aJ = gs
	goto aj
ak:
	if bX == 0 {
		goto cC
	}
	gB = bX
cD:
	aK = ai
	aL = O
	aM = gB
	aN = aJ
	aO = 0
	goto e
cE:
	bj = gA
	goto al
cC:
	if d == 0 {
		goto cF
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if gt == 0 {
		goto cG
	}
	gu = 1
	dt = ai + gu
	a0 = c
	du = d - gu
	bi = gt
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bi != gv {
		bY = a0
		bZ = bi
		goto p
	}
	if gv == 0 {
		bY = a0
		bZ = bi
		goto p
	}
	if du == 0 {
		bY = a0
		bZ = bi
		goto p
	}
	dv = 1
	gw = a0 + dv
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gx != 0 {
		dt = dt + dv
		a0 = gw
		du = du - dv
		bi = gx
		goto cH
	}
	bY = gw
	bZ = 0
p:
	gy = bY
	gz = bZ
cI:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	dw = gz - jS
cJ:
	if dw == 0 {
		goto cK
	}
	gA = base.B2i32(O == 0)
	if O == 0 {
		goto cE
	}
	gB = gA
	goto cD
cF:
	dw = 0
	goto cJ
cG:
	gy = c
	gz = 0
	goto cI
cK:
	dx = ai
	a1 = O
	gH = dw
	gI = aJ
	a2 = 0
	goto as
am:
	m.StepsLeft = b - 1
	jU = Fn2496(m, j)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		n = j
		o = c
		p = ai
		q = O
		r = bj
		s = aJ
		t = d
		u = bT
		v = P
		w = bh
		x = W
		y = ag
		z = S
		A = T
		B = X
		C = ah
		D = 3
		goto a
	}
	bk = jU
	goto an
ao:
	m.StepsLeft = b - 1
	jX = Fn2522(m, ai, aJ, c, d, bc, bk)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		n = j
		o = c
		p = ai
		q = O
		r = bj
		s = aJ
		t = d
		u = bk
		v = P
		w = bh
		x = W
		y = ag
		z = S
		A = T
		B = X
		C = ah
		D = 4
		goto a
	}
	bl = jX
	goto ap
aq:
	if bl != 0 {
		gC = 1
		gD = *(*int32)(unsafe.Add(a, uint32(bl+8)))
		gE = gD + ai + gC
		gF = gC
		gG = gD
		goto ar
	}
	aK = ai
	aL = 0
	aM = bj
	aN = bl
	aO = bk
	goto e
at:
	aj = dx + d
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	gJ = 0
	b1 = base.B2i32(b0 == gJ)
	if b1 == gJ {
		goto cL
	}
	if k != 0 {
		aK = b0
		aL = a1
		aM = b1
		aN = aj
		aO = a2
		goto e
	}
	Q = 117
	goto b
cL:
	j1 = base.B2i32(b0 != 46)
	if b0 != 46 {
		aK = j1
		aL = a1
		aM = b1
		aN = aj
		aO = a2
		goto e
	}
	if S == 0 {
		goto cM
	}
	gO = b1
cN:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if b7 == 0 {
		b9 = dC
		ca = b7
		goto q
	}
	if dC != b7 {
		b9 = dC
		ca = b7
		goto q
	}
	dD = aj + 1
	dE = 16865223
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if b8 == 0 {
		b9 = dF
		ca = b8
		goto q
	}
	gP = 1
	if dF == b8 {
		dD = dD + gP
		dE = dE + gP
		goto cO
	}
	b9 = dF
	ca = b8
q:
	gQ = ca - b9
	if gQ != 0 {
		aK = gQ
		aL = a1
		aM = gO
		aN = aj
		aO = a2
		goto e
	}
	Q = 114
	goto b
cM:
	b2 = 115
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if b3 == 0 {
		b5 = dy
		b6 = b3
		goto r
	}
	if dy != b3 {
		b5 = dy
		b6 = b3
		goto r
	}
	dz = aj + 1
	dA = 16815195
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if b4 == 0 {
		b5 = dB
		b6 = b4
		goto r
	}
	gK = 1
	if dB == b4 {
		dz = dz + gK
		dA = dA + gK
		goto cP
	}
	b5 = dB
	b6 = b4
r:
	if b6-b5 == 0 {
		Q = b2
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	gL = base.B2i32(j2 != 111)
	if gL == 0 {
		goto cQ
	}
	gN = gL
cR:
	if T != 0 {
		aK = gN
		aL = a1
		aM = b2
		aN = aj
		aO = a2
		goto e
	}
	gO = b2
	goto cN
cQ:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	j3 = base.B2i32(gM == 0)
	if gM == 0 {
		Q = b2
		goto b
	}
	gN = j3
	goto cR
au:
	gR = 1
	gS = P + 12
	ap = aF + 16
	goto av
ax:
	if X != 0 {
		aE = ak
		l = Y
		f = dG
		ab = ao
		U = Z
		ac = P
		E = bm
		F = W
		G = a3
		H = S
		I = T
		J = X
		K = ap
		goto d
	}
	j6 = base.B2i32(P == 0)
	if P == 0 {
		aE = ak
		l = Y
		f = j6
		ab = ao
		U = Z
		ac = P
		E = bm
		F = W
		G = a3
		H = S
		I = T
		J = X
		K = ap
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(P)))
	j7 = base.B2i32(uint32(gT) <= uint32(ak))
	if uint32(gT) <= uint32(ak) {
		aE = ak
		l = Y
		f = j7
		ab = ao
		U = Z
		ac = P
		E = bm
		F = W
		G = a3
		H = S
		I = T
		J = X
		K = ap
		goto d
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if j8&32 != 0 {
		goto cS
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	gU = j9
cT:
	ka = *(*int32)(unsafe.Add(a, uint32(ao)))
	gV = ka << 2
	kb = *(*int32)(unsafe.Add(a, uint32(gU+gV)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kb
	cb = e + 28
	dH = gV
	goto ay
cS:
	gU = W
	goto cT
az:
	dI = 0
	kd = m.G1
	if kd == 2 {
		goto cU
	}
	cc = cb
	gW = dI
	gX = dI
cV:
	kl = m.G1
	if kl == 2 {
		goto cW
	}
	gY = dI
cX:
	ks = m.G1
	if ks == 0 {
		goto cY
	}
	cd = gW
	aP = gX
cZ:
	kt = m.G1
	if kt == 0 {
		goto c0
	}
	dM = cd
c1:
	ku = m.G1
	g1 = 0
	if base.B2i32(ku == g1)|base.B2i32(gY == g1) != 0 {
		goto c2
	}
	ce = aP
c3:
	kx = m.G1
	if kx == 0 {
		goto c4
	}
	g2 = dM
c5:
	g3 = g2
	g4 = ce
c6:
	kz = m.G1
	if kz == 0 {
		goto c7
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kK = m.G1
	if kK == 1 {
		n = j
		o = c
		p = ak
		q = Y
		r = cb
		s = ao
		t = d
		u = Z
		v = P
		w = dH
		x = W
		y = a3
		z = S
		A = T
		B = X
		C = ap
		D = 5
		goto a
	}
	aa = g7
	goto aA
cU:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 12
	kh = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(kh)))
	ki = *(*int32)(unsafe.Add(a, uint32(dJ)))
	kj = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	cc = ki
	gW = kk
	gX = kj
	goto cV
c8:
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = 0
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 4
	kG = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = cc
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = dM
	kH = m.G2
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kJ + 12
	g7 = 0
	goto J
cW:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	gY = kr
	goto cX
cY:
	gZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = base.B2i32(gZ == 0)
	aP = gZ
	goto cZ
c0:
	if cd != 0 {
		dL = cd
		goto K
	}
	g0 = aP & 3
	if g0 != 0 {
		dL = g0
		goto K
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dK&31 == 5 {
		g3 = dK
		g4 = aP
		goto c6
	}
	dL = dK
K:
	dM = dL
	goto c1
c2:
	m.StepsLeft = b - 1
	kv = Fn2845(m, aP, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto c8
	}
	ce = kv
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce
	ky = *(*int32)(unsafe.Add(a, uint32(ce)))
	g2 = ky
	goto c5
c7:
	g5 = g4 + 12
	if g3&8192 != 0 {
		goto c9
	}
	g6 = g5
da:
	g7 = g6
	goto J
c9:
	kA = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = kA
	goto da
aB:
	kM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g8 = *(*int32)(unsafe.Add(a, uint32(kM+8)))
	aD = g8
	cf = base.B2i32(g8 < d)
	goto aC
aD:
	if cf != 0 {
		aq = Y
		ar = aa
		as = Z
		at = aD
		au = cf
		goto c
	}
	if d == 0 {
		goto db
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if g9 == 0 {
		goto dc
	}
	ha = 1
	dO = aa + ha
	a4 = c
	dP = d - ha
	bn = g9
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if bn != hb {
		cg = a4
		ch = bn
		goto s
	}
	if hb == 0 {
		cg = a4
		ch = bn
		goto s
	}
	if dP == 0 {
		cg = a4
		ch = bn
		goto s
	}
	dQ = 1
	hc = a4 + dQ
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if hd != 0 {
		dO = dO + dQ
		a4 = hc
		dP = dP - dQ
		bn = hd
		goto dd
	}
	cg = hc
	ch = 0
s:
	he = cg
	hf = ch
de:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	hg = hf - kO
df:
	aQ = base.B2i32(hg == 0)
	goto aE
db:
	hg = 0
	goto df
dc:
	he = c
	hf = 0
	goto de
aF:
	if aQ != 0 {
		a5 = Y
		dR = aa
		a6 = Z
		ho = aD
		goto aP
	}
	if Y != 0 {
		aq = Y
		ar = aa
		as = Z
		at = aD
		au = aQ
		goto c
	}
	goto aG
aH:
	hh = kQ
	goto aI
aJ:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(i == 6) != 0 {
		goto dg
	}
	hi = Z
dh:
	bo = hi
	goto aK
dg:
	m.StepsLeft = b - 1
	kS = Fn2496(m, j)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		n = j
		o = c
		p = ak
		q = Y
		r = aa
		s = ao
		t = d
		u = Z
		v = P
		w = aD
		x = W
		y = aQ
		z = S
		A = T
		B = X
		C = ap
		D = 6
		goto a
	}
	hi = kS
	goto dh
aL:
	m.StepsLeft = b - 1
	kV = Fn2522(m, aa, aD, c, d, bc, bo)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		n = j
		o = c
		p = ak
		q = Y
		r = aa
		s = ao
		t = d
		u = bo
		v = P
		w = aD
		x = W
		y = aQ
		z = S
		A = T
		B = X
		C = ap
		D = 7
		goto a
	}
	bp = kV
	goto aM
aN:
	if bp != 0 {
		hj = *(*int32)(unsafe.Add(a, uint32(bp+8)))
		hk = 1
		hl = hk
		hm = hj + aa + hk
		hn = hj
		goto aO
	}
	aq = 0
	ar = aa
	as = bo
	at = bp
	au = aQ
	goto c
aQ:
	al = dR + d
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cj = base.B2i32(ci == 46)
	if cj == 0 {
		goto di
	}
	if S == 0 {
		goto dj
	}
	hs = cj
dk:
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if co == 0 {
		cq = dY
		cr = co
		goto t
	}
	if dY != co {
		cq = dY
		cr = co
		goto t
	}
	dZ = al + 1
	d0 = 16865223
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if cp == 0 {
		cq = d1
		cr = cp
		goto t
	}
	ht = 1
	if d1 == cp {
		dZ = dZ + ht
		d0 = d0 + ht
		goto dl
	}
	cq = d1
	cr = cp
t:
	hu = cr - cq
	if hu != 0 {
		aq = a5
		ar = hu
		as = a6
		at = al
		au = hs
		goto c
	}
	Q = 114
	goto b
di:
	if ci != 0 {
		aq = a5
		ar = ci
		as = a6
		at = al
		au = cj
		goto c
	}
	if k != 0 {
		aq = a5
		ar = ci
		as = a6
		at = al
		au = cj
		goto c
	}
	Q = 117
	goto b
dj:
	dS = 115
	dT = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ck == 0 {
		cm = dT
		cn = ck
		goto u
	}
	if dT != ck {
		cm = dT
		cn = ck
		goto u
	}
	dU = al + 1
	dV = 16815195
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if cl == 0 {
		cm = dW
		cn = cl
		goto u
	}
	hp = 1
	if dW == cl {
		dU = dU + hp
		dV = dV + hp
		goto dm
	}
	cm = dW
	cn = cl
u:
	if cn-cm == 0 {
		Q = dS
		goto b
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	hq = base.B2i32(kZ != 111)
	if hq == 0 {
		goto dn
	}
	dX = hq
do:
	if T != 0 {
		aq = a5
		ar = dS
		as = a6
		at = al
		au = dX
		goto c
	}
	hs = dX
	goto dk
dn:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	k0 = base.B2i32(hr == 0)
	if hr == 0 {
		Q = dS
		goto b
	}
	dX = k0
	goto do
aR:
	ak = ak + 1
	Y = aq
	dG = ar
	ao = ao + 4
	Z = as
	bm = at
	a3 = au
	goto aw
aS:
	k3 = *(*int32)(unsafe.Add(a, uint32(j+244)))
	L = k3
	goto aT
aU:
	if l != 0 {
		d7 = j
		bs = ab
		am = U
		goto w
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k5 == 47 {
		d7 = j
		bs = ab
		am = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	goto aV
aW:
	hv = k6
	goto aX
aY:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(i == 8) != 0 {
		goto dp
	}
	hw = U
dq:
	cs = hw
	goto aZ
dp:
	m.StepsLeft = b - 1
	k8 = Fn2496(m, j)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		n = j
		o = c
		p = L
		q = l
		r = f
		s = ab
		t = d
		u = U
		v = ac
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 8
		goto a
	}
	hw = k8
	goto dq
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cs
	ct = e + 4
	goto a1
a2:
	hx = 0
	lc = m.G1
	if lc == 2 {
		goto dr
	}
	d2 = L
	d3 = 1565
	cv = ct
	hy = hx
ds:
	ll = m.G1
	if ll == 2 {
		goto dt
	}
	hz = hx
du:
	ls = m.G1
	if ls == 0 {
		goto dv
	}
	d4 = d3
	d5 = hy
dw:
	lu = m.G1
	hA = 0
	if base.B2i32(lu == hA)|base.B2i32(hz == hA) != 0 {
		goto dx
	}
	hB = cv
dy:
	lx = m.G1
	if lx == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	lH = m.G1
	if lH == 1 {
		n = ct
		o = c
		p = L
		q = l
		r = f
		s = ab
		t = d
		u = cs
		v = ac
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 9
		goto a
	}
	hD = hC
	goto a3
dr:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 16
	lg = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(cu)))
	li = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	d2 = lh
	d3 = li
	cv = lj
	hy = lk
	goto ds
dA:
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = d6
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 4
	lD = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = d2
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = d5
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 16
	hC = 0
	goto L
dt:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 4
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	hz = lr
	goto du
dv:
	lt = m.G0
	bq = lt - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = d3
	d4 = bq + 8
	d5 = bq
	goto dw
dx:
	d6 = 0
	m.StepsLeft = b - 1
	lv = Fn3958(m, d2, 2338, d6, d4, d6)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		goto dA
	}
	hB = lv
	goto dy
dz:
	m.G0 = d5 + 16
	hC = hB
	goto L
a4:
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lJ = base.B2i32(R == 0)
	if R == 0 {
		hE = lJ
		goto M
	}
	lK = base.B2i32(br == 0)
	if br == 0 {
		hE = lK
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	bv = f
	goto f
M:
	if br != 0 {
		bv = f
		goto f
	}
	hF = hE
	hG = br
	goto a5
a6:
	cx = d7
	goto a7
a8:
	m.StepsLeft = b - 1
	lN = Fn3946(m, L, c, cx)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		n = cx
		o = c
		p = L
		q = l
		r = f
		s = bs
		t = d
		u = am
		v = ac
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 10
		goto a
	}
	d8 = lN
	goto a9
ba:
	if d8 != 0 {
		goto dB
	}
	if k == 0 {
		goto N
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if lR == 0 {
		goto N
	}
	Q = 0
	goto b
dB:
	if R == 0 {
		bv = f
		goto f
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(R))) = lQ
	bv = f
	goto f
N:
	cy = d + 3
	goto bb
bc:
	hH = 0
	lT = m.G1
	if lT == 2 {
		goto dC
	}
	cz = cy
	hJ = hH
dD:
	l6 = m.G1
	if l6 == 2 {
		goto dE
	}
	hK = hH
dF:
	md = m.G1
	if md == 0 {
		goto dG
	}
	d9 = hJ
dH:
	mf = m.G1
	hL = 0
	if base.B2i32(mf == hL)|base.B2i32(hK == hL) != 0 {
		goto dI
	}
	hM = cz
dJ:
	mi = m.G1
	if mi == 0 {
		goto dK
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ms = m.G1
	if ms == 1 {
		n = cy
		o = c
		p = L
		q = l
		r = f
		s = bs
		t = d
		u = am
		v = ac
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 11
		goto a
	}
	V = hO
	goto bd
dC:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 8
	lX = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(hI)))
	lZ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	cz = lY
	hJ = lZ
	goto dD
dL:
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = ea
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 4
	mo = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = cz
	*(*int32)(unsafe.Add(a, uint32(hN)+4)) = d9
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 8
	hO = 0
	goto O
dE:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	hK = mc
	goto dF
dG:
	me = *(*int32)(unsafe.Add(a, _consts[25]))
	d9 = me
	goto dH
dI:
	ea = 0
	m.StepsLeft = b - 1
	mg = Fn3998(m, ea, ea, cz, d9)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		goto dL
	}
	hM = mg
	goto dJ
dK:
	hO = hM
	goto O
be:
	hP = V + 12
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if mu&32 != 0 {
		goto dM
	}
	cA = hP
dN:
	if d == 0 {
		goto P
	}
	if d == 0 {
		goto P
	}
	base.MemoryCopy(m, cA, c, d)
P:
	hQ = cA + d
	*(*int32)(unsafe.Add(a, uint32(hQ))) = 6451758
	bt = e + 24
	ad = hQ
	ae = cA
	goto bf
dM:
	mv = *(*int32)(unsafe.Add(a, uint32(hP)))
	cA = mv
	goto dN
bg:
	m.StepsLeft = b - 1
	mx = Fn3946(m, L, ae, bt)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		n = bt
		o = ad
		p = L
		q = l
		r = f
		s = ae
		t = d
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 12
		goto a
	}
	av = mx
	goto bh
bi:
	if av != 0 {
		eb = bt
		cI = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 7303982
	cB = e + 24
	goto bj
bk:
	m.StepsLeft = b - 1
	mB = Fn3946(m, L, ae, cB)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		n = cB
		o = ad
		p = L
		q = l
		r = f
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 13
		goto a
	}
	cC = mB
	goto bl
bm:
	if cC != 0 {
		eb = cC
		cI = f
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 7303982
	cD = e + 24
	goto bn
bo:
	m.StepsLeft = b - 1
	mF = Fn3946(m, L, ae, cD)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		n = cD
		o = ad
		p = L
		q = l
		r = f
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 14
		goto a
	}
	cE = mF
	goto bp
bq:
	if cE != 0 {
		cG = cE
		cH = f
		goto x
	}
	mI = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+2)) = uint8(mI)
	mJ = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(mJ)
	cF = e + 24
	a7 = 0
	goto br
bs:
	m.StepsLeft = b - 1
	mL = Fn3946(m, L, ae, cF)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		n = cF
		o = ad
		p = L
		q = l
		r = a7
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 15
		goto a
	}
	bu = mL
	goto bt
bu:
	hR = mN
	goto bv
bw:
	m.StepsLeft = b - 1
	mP = Fn3980(m, V, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		n = bu
		o = ad
		p = L
		q = l
		r = a7
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 16
		goto a
	}
	goto bx
by:
	m.StepsLeft = b - 1
	mT = Fn3980(m, V, 0)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		n = cG
		o = ad
		p = L
		q = l
		r = cH
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 17
		goto a
	}
	goto bz
bA:
	hS = 115
	if R == 0 {
		Q = hS
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(R))) = mW
	Q = hS
	goto b
bB:
	m.StepsLeft = b - 1
	mY = Fn3980(m, V, 0)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		n = eb
		o = ad
		p = L
		q = l
		r = cI
		s = ae
		t = av
		u = am
		v = V
		w = E
		x = F
		y = G
		z = H
		A = I
		B = J
		C = K
		D = 18
		goto a
	}
	goto bC
bD:
	if R != 0 {
		goto dO
	}
dP:
	if av != 0 {
		goto dQ
	}
	hT = 115
dR:
	Q = hT
	goto b
dO:
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(R))) = m1
	goto dP
dQ:
	hT = 114
	goto dR
bE:
	if k == 0 {
		goto dS
	}
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cJ == 0 {
		cL = ec
		cM = cJ
		goto v
	}
	if ec != cJ {
		cL = ec
		cM = cJ
		goto v
	}
	ed = k + 1
	ee = 16865223
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if cK == 0 {
		cL = ef
		cM = cK
		goto v
	}
	hU = 1
	if ef == cK {
		ed = ed + hU
		ee = ee + hU
		goto dT
	}
	cL = ef
	cM = cK
v:
	if cM-cL != 0 {
		goto dU
	}
	hV = 114
dV:
	hW = hV
	goto bF
dS:
	Q = 117
	goto b
dU:
	hV = 115
	goto dV
bG:
	m.G0 = e + 32
	m.StepsLeft = b
	return Q
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, fY, fZ, f0, f1, f2, g, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, h, al, c, dq, dr, am, an, ao, a3, ap, ds int32
	var z, aq, E, gh, gi, gj, gk, gl, gm, gn, d, gp, gq, bU, ar, a4 int32
	var I, gr, gs, as, at, gt, dt, du, gu, gv, gw, gx, gy, a5, gz, gA int32
	var gB, gC, a6, bV, bW, bX, gD, gE, gF, gG, gH, gI, gJ, bY, gK, dv int32
	var dw, gL, gM, au, gN, gO, gP, dx, gQ, bZ, gR, dy, dz, gS, gT, gU int32
	var gV, gW, gX, a7, gY, gZ, g0, dA, g1, b0, g2, av, dB, dC, g3, b1 int32
	var b2, b3, b4, b5, b6, g4, dD, g5, g6, g7, g8, g9, dE, ha, hb, b7 int32
	var dF, hc, hd, he, hf, hg, hh, hi, dG, hj, hk, a8, hl, b8, b9, hm int32
	var dH, hn, ho, hp, hq, hr, hs, ht, hu, dI, hv, hw, hx, dJ, hy, hz int32
	var ca, cb, X, a9, hA, dK, dL, dM, dN, ba, Y, Q, dO, bb, dP, dQ int32
	var aw, hB, dR, cc, i, hC, hD, bc, dS, Z, cd, dT, dU, hE, dV, dW int32
	var dX, hF, dY, ax, dZ, ay, d0, d1, ce, cf, cg, bd, ch, ci, hG, hH int32
	var hI, d2, d3, d4, d5, d6, hJ, d7, cj, ck, cl, cm, cn, co, hK, d8 int32
	var cp, d9, ea, hL, eb, A, B, cq, cr, az, aA, cs, e, C, f, hM int32
	var aB, hN, hO, hP, hQ, hR, aC, hS, hT, hU, hV, hW, D, ec, ed, ct int32
	var cu, hX, hY, hZ, h0, h1, h2, h3, be, h4, ee, bf, bg, h5, ef, h6 int32
	var eg, h7, h8, F, h9, bh, cv, bi, bj, ia, eh, ei, bk, bl, ib, ej int32
	var ic, id, ek, ie, el, cw, ig, ih, em, ii, en, eo, cx, cy, ij, ik int32
	var il, im, ep, J, in, eq, cz, cA, cB, cC, cD, io, ip, iq, ir, is int32
	var it, aD, iu, iv, iw, ix, iy, er, bm, bn, bo, iz, es, et, bp, bq int32
	var iA, eu, iB, iC, iD, ev, br, iE, cE, ew, iF, iG, cF, ex, iH, ey int32
	var ez, eA, eB, G, iI, eC, aE, bs, iJ, eD, cG, iK, iL, iM, bt, bu int32
	var bv, aa, R, iN, bw, eE, cH, cI, iO, ab, bx, H, iP, iQ, eF, eG int32
	var cJ, aF, iR, eH, iS, iT, by, iU, aG, S, iV, ac, iW, eI, ad, aH int32
	var iX, eJ, eK, eL, eM, cK, eN, iY, eO, iZ, bz, bA, i0, cL, i1, i2 int32
	var i3, i4, i5, aI, i6, i7, i8, i9, cM, ae, af, eP, ja, jb, jc, jd int32
	var je, jf, jg, aJ, jh, ji, eQ, T, eR, jj, eS, eT, jk, jl, bB, jm int32
	var eU, jn, jo, aK, jp, jq, jr, aL, bC, js, jt, eV, ju, aM, jv, cN int32
	var cO, cP, jw, jx, jy, eW, eX, eY, jz, jA, jB, bD, bE, bF, bG, jC int32
	var jD, jE, jF, jG, jH, aN, jI, jJ, jK, eZ, jL, cQ, jM, aO, aP, aQ int32
	var aR, aS, jN, e0, e1, cR, cS, cT, cU, cV, bH, jO, e2, cW, jP, jQ int32
	var e3, cX, cY, e4, jR, e5, e6, e7, e8, e9, ag, K, ah, fa, U, L int32
	var fb, jS, jT, jU, ai, aj, jV, jW, jX, jY, V, jZ, aT, j0, j1, j2 int32
	var j3, fc, cZ, j4, aU, fd, j5, fe, j6, j7, ff, N, j8, fg, fh, fi int32
	var aV, ak, j9, fj, fk, fl, fm, bI, fn, c0, c1, c2, c3, c4, c5, c6 int32
	var ka, kb, bJ, kc, kd, ke, c7, c8, c9, da, db, dc, dd, de, kf, kg int32
	var kh, fo, fp, fq, fr, fs, ft, fu, fv, ki, kj, fw, kk, fx, fy, fz int32
	var df, fA, dg, aW, aX, W, bK, aY, kl, bL, km, kn, fB, fC, bM, bN int32
	var ko, fD, kp, kq, kr, fE, bO, ks, dh, fF, kt, ku, di, O, kv, kw int32
	var fG, fH, fI, bP, bQ, kx, fJ, fK, dj, dk, bR, ky, dl, kz, fL, bS int32
	var aZ, fM, fN, a0, kA, kB, kC, P, a1, kD, a2, kE, kF, kG, kH, fO int32
	var bT, kI, kJ, dm, dn, kK, kL, kM, do, fP, kN, fQ, kO, fR, fS, fT int32
	var kP, fU, fV, kQ, kR, kS, kT, kU, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, kV, kW, kX, kY, kZ, k0, x, k1, k2, k3 int32
	var k4, fW, fX, dp int64
	y = 0
	fY = m.G1
	if fY == 2 {
		goto w
	}
	h = l0
	al = l1
	c = l2
	dq = y
	dr = y
	am = y
	an = y
	ao = y
	a3 = y
	ap = y
	ds = y
	z = y
	aq = y
	E = y
x:
	gh = m.G1
	if gh == 2 {
		goto y
	}
	d = y
z:
	gp = m.G1
	if gp == 0 {
		goto A
	}
	ar = dq
	a4 = dr
	I = ds
B:
	gr = m.G1
	if gr == 0 {
		goto C
	}
	as = ar
	at = a4
D:
	gt = m.G1
	dt = 0
	if base.B2i32(gt == dt)|base.B2i32(d == dt) != 0 {
		goto E
	}
	b0 = ap
F:
	g2 = m.G1
	if g2 == 0 {
		ca = as
		cb = at
		X = b0
		a9 = aq
		goto j
	}
	av = as
	dB = at
	dC = b0
G:
	g3 = m.G1
	if g3 == 0 {
		goto H
	}
	b4 = av
	b5 = dB
	b6 = dC
I:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
K:
	hz = m.G1
	if hz == 0 {
		goto L
	}
	ca = b4
	cb = b5
	X = b6
	a9 = aq
j:
	hA = m.G1
	if hA == 0 {
		goto M
	}
	dL = ca
	dM = am
	dN = a3
N:
	ba = h
	Y = al
	Q = dL
	dO = cb
	bb = dM
	dP = an
	dQ = ao
	aw = dN
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = m.G1
	if hB == 0 {
		goto P
	}
	cc = dO
	i = dP
Q:
	hC = m.G1
	if hC == 0 {
		goto R
	}
	cf = ba
	cg = Y
	bd = Q
	ch = cc
	ci = dQ
S:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(d == 2) != 0 {
		goto T
	}
U:
	hI = m.G1
	if hI == 0 {
		goto V
	}
	d2 = cf
	d3 = cg
	d4 = bd
	d5 = ch
	d6 = ci
W:
	hJ = m.G1
	if hJ != 0 {
		goto X
	}
	d7 = aw + 1
Y:
	cj = d2
	ck = d3
	cl = d4
	cm = d5
	cn = d6
	co = d7
Z:
	hK = m.G1
	if hK == 0 {
		goto aa
	}
	d9 = cl
	ea = bb
ab:
	hL = m.G1
	if hL != 0 {
		goto ac
	}
	eb = 1
ad:
	A = cj
	B = ck
	cq = d9
	cr = cm
	az = ea
	aA = i
	cs = cn
	e = co
	C = X
	f = eb
ae:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 3) != 0 {
		goto af
	}
ag:
	iy = m.G1
	if iy == 0 {
		goto ah
	}
	bm = cq
	bn = cr
	bo = cs
ai:
	iz = m.G1
	if iz == 0 {
		goto aj
	}
	bp = bm
	bq = bn
ak:
	iA = m.G1
	if bq != 0 {
		goto al
	}
	eu = 1
am:
	if eu != 0 {
		goto an
	}
	br = bp
ao:
	iE = m.G1
	if iE == 0 {
		goto ap
	}
	ey = br
	ez = bo
aq:
	eA = ey
	eB = bq
	G = ez
ar:
	iI = m.G1
	if iI == 0 {
		goto as
	}
	aE = eA
	bs = eB
at:
	iJ = m.G1
	if iJ == 0 {
		goto au
	}
	bu = aE
	bv = bs
	aa = az
	R = aA
av:
	iN = m.G1
	if iN == 0 {
		goto aw
	}
	ab = bu
	bx = bv
	H = R
ax:
	iP = m.G1
	if iP == 0 {
		goto ay
	}
	cJ = bx
	aF = G
az:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 5) != 0 {
		goto aA
	}
	by = aa
aB:
	iU = m.G1
	if iU == 0 {
		goto aC
	}
	eM = cJ
	cK = by
	eN = aF
aD:
	iY = m.G1
	if iY == 0 {
		goto aE
	}
	bz = eM
	bA = eN
aF:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(d == 6) != 0 {
		goto aG
	}
	cQ = bz
aH:
	jM = m.G1
	if jM == 0 {
		goto aI
	}
aJ:
	aO = cQ
	aP = cK
	aQ = H
	aR = bA
	aS = z
c:
	jN = m.G1
	if jN == 0 {
		goto aK
	}
	e1 = aO
aL:
	cR = ab
	cS = e1
	cT = aP
	cU = aQ
	cV = aR
	bH = aS
k:
	jO = m.G1
	if jO == 0 {
		goto aM
	}
	e5 = cR
	e6 = cS
	e7 = cT
	e8 = cU
	e9 = cV
	ag = E
aN:
	K = e5
	ah = e6
	fa = e7
	U = e8
	L = e9
	fb = bH
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = m.G1
	if jS == 0 {
		goto aP
	}
	ai = fa
	aj = fb
aQ:
	jV = m.G1
	if jV == 0 {
		goto aR
	}
aS:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(d == 7) != 0 {
		goto aT
	}
	V = ai
aU:
	jZ = m.G1
	if jZ == 0 {
		goto aV
	}
	aT = aj
aW:
	j0 = m.G1
	if j0|aT != 0 {
		goto aX
	}
	cZ = V >> 1
aY:
	j4 = m.G1
	if j4 == 0 {
		goto aZ
	}
	aU = cZ
	fd = aT
a0:
	j5 = m.G1
	if j5 == 0 {
		goto a1
	}
	fh = aU
	fi = fd
a2:
	aV = fh
	ak = fi
g:
	j9 = m.G1
	if j9 == 0 {
		goto a3
	}
	c0 = K
	c1 = ah
	c2 = aV
	c3 = U
	c4 = L
	c5 = ak
	c6 = ag
a4:
	ka = m.G1
	if ka == 0 {
		goto a5
	}
	bJ = A
a6:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(d == 9) != 0 {
		goto a7
	}
a8:
	ke = m.G1
	if ke == 0 {
		goto a9
	}
	c7 = bJ
	c8 = c0
	c9 = c1
	da = c2
	db = c3
	dc = c4
	dd = c5
	de = c6
ba:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(d == 10) != 0 {
		goto bb
	}
bc:
	kh = m.G1
	if kh == 0 {
		goto bd
	}
	fo = c7
	fp = c8
	fq = c9
	fr = da
	fs = db
	ft = dc
	fu = dd
	fv = de
be:
	ki = m.G1
	if ki == 0 {
		goto bf
	}
	fx = fp
	fy = fr
	fz = fs
bg:
	df = fo
	fA = fx
	dg = fq
	aW = fy
	aX = fz
	W = ft
	bK = fu
	aY = fv
bh:
	kl = m.G1
	if kl == 0 {
		goto bi
	}
	bL = fA
bj:
	km = m.G1
	if km == 0 {
		goto bk
	}
	bM = bL
	bN = dg
bl:
	ko = m.G1
	if bN != 0 {
		goto bm
	}
	fD = 1
bn:
	if fD != 0 {
		goto bo
	}
	bO = bM
bp:
	ks = m.G1
	if ks == 0 {
		goto bq
	}
	fH = bO
	fI = bN
br:
	bP = fH
	bQ = fI
h:
	kx = m.G1
	if kx == 0 {
		goto bs
	}
	dj = bP
	dk = bQ
	bR = aX
bt:
	ky = m.G1
	if ky == 0 {
		goto bu
	}
	dl = dj
bv:
	kz = m.G1
	if dl != 0 {
		goto bw
	}
	fL = 1
bx:
	if fL != 0 {
		goto by
	}
bz:
	kQ = m.G1
	if kQ == 0 {
		goto bA
	}
bB:
	kR = m.G1
	if kR|bR&532676608 == 0 {
		goto l
	}
d:
	kS = m.G1
	if kS == 0 {
		goto bC
	}
l:
	kU = m.G1
	if kU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 56
	f2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(g)))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+32))
	gb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	gd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ge = *(*int32)(unsafe.Add(a, uint32(g)+48))
	gf = *(*int32)(unsafe.Add(a, uint32(g)+52))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = f3
	al = gg
	c = f4
	dq = f5
	dr = f6
	am = f7
	an = f8
	ao = f9
	a3 = ga
	ap = gc
	ds = gb
	z = gd
	aq = ge
	E = gf
	goto x
a:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = w
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = v
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 56
	m.StepsLeft = b
	return 0
y:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	d = gn
	goto z
A:
	gq = m.G0
	bU = gq - 16
	m.G0 = bU
	ar = bU
	a4 = base.B2i32(uint32(h) < 256)
	I = bU
	goto B
C:
	if a4 != 0 {
		av = ar
		dB = a4
		dC = ap
		goto G
	}
	gs = base.B2i32(1073741824 <= uint32(h))
	if 1073741824 <= uint32(h) {
		b4 = ar
		b5 = gs
		b6 = ap
		goto I
	}
	as = h << 2
	at = ar + 12
	goto D
E:
	du = 0
	gu = m.G1
	if gu == 2 {
		goto bE
	}
	a6 = at
	bV = as
	bW = h
	bX = du
bF:
	gD = m.G1
	if gD == 2 {
		goto bG
	}
	bY = du
bH:
	gK = m.G1
	dv = 0
	if base.B2i32(gK == dv)|base.B2i32(bY == dv) != 0 {
		goto bI
	}
	au = bX
bJ:
	gN = m.G1
	if gN == 0 {
		goto bK
	}
bL:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bY == 1) != 0 {
		goto bM
	}
	bZ = a6
bN:
	gR = m.G1
	if gR == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	g1 = m.G1
	if g1 == 1 {
		j = h
		k = al
		l = as
		n = at
		o = am
		p = an
		q = ao
		r = a3
		s = ap
		t = z
		u = aq
		v = E
		w = 0
		goto a
	}
	b0 = dA
	goto F
bE:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 16
	gy = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(a5)))
	gA = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = gz
	bV = gC
	bW = gA
	bX = gB
	goto bF
n:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = dz
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = dy
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 16
	dA = 0
	goto m
bG:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	bY = gJ
	goto bH
bI:
	dw = 0
	m.StepsLeft = b - 1
	gL = Fn1437(m, dw, 32794, 20)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		dy = bX
		dz = dw
		goto n
	}
	au = gL
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(a6))) = au
	goto bL
bM:
	m.StepsLeft = b - 1
	gP = Fn1509(m, bV)
	a = m.M
	b = m.StepsLeft
	dx = 1
	gQ = m.G1
	if gQ == dx {
		dy = au
		dz = dx
		goto n
	}
	bZ = gP
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(au+16))) = bW
	*(*int32)(unsafe.Add(a, uint32(au+8))) = bZ
	dA = bZ
	goto m
H:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b1
	b2 = (h<<2 + 15) & -16
	b3 = av - b2
	m.G0 = b3
	if h != 0 {
		ca = av
		cb = b2
		X = b3
		a9 = b1
		goto j
	}
	A = h
	B = al
	cq = av
	cr = b2
	az = am
	aA = an
	cs = ao
	e = 0
	C = b3
	f = b1
	goto ae
J:
	dD = 0
	g5 = m.G1
	if g5 == 2 {
		goto bP
	}
	b7 = h
	dF = dD
bQ:
	hc = m.G1
	if hc == 2 {
		goto bR
	}
	dG = dD
bS:
	hj = m.G1
	if hj == 0 {
		goto bT
	}
	b8 = b7
	b9 = dF
bU:
	hm = m.G1
	dH = 0
	if base.B2i32(hm == dH)|base.B2i32(dG == dH) != 0 {
		goto bV
	}
bW:
	ho = m.G1
	if ho == 0 {
		goto bX
	}
bY:
	dJ = 1
	hy = m.G1
	if hy == dJ {
		j = h
		k = al
		l = b4
		n = b5
		o = am
		p = an
		q = ao
		r = a3
		s = b6
		t = z
		u = aq
		v = E
		w = dJ
		goto a
	}
	goto K
bP:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 8
	g9 = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(g9)))
	ha = *(*int32)(unsafe.Add(a, uint32(dE)))
	hb = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	b7 = ha
	dF = hb
	goto bQ
bZ:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = b8
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = b9
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	goto bY
bR:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	dG = hi
	goto bS
bT:
	hk = m.G0
	a8 = hk - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 4
	hl = *(*int32)(unsafe.Add(a, _consts[14]))
	b8 = hl
	b9 = a8
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1016(m, b8, 16898163, b9)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto bZ
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dK = 0
	dL = dK
	dM = h
	dN = dK
	goto N
P:
	dR = *(*int32)(unsafe.Add(a, uint32(Y+Q)))
	cc = base.B2i32(dR == 0)
	i = dR
	goto Q
R:
	if cc != 0 {
		goto o
	}
	if i&3 != 0 {
		goto o
	}
	hD = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = hD & 31
b0:
	*(*int32)(unsafe.Add(a, uint32(Q+X))) = Z
	cd = Z - 5
	switch cd {
	case 0:
		goto b1
	default:
		dV = Y
		dW = cd
		dX = Z
	case 5, 16:
		d2 = ba
		d3 = Y
		d4 = Q
		d5 = cd
		d6 = Z
		goto W
	}
b2:
	hF = *(*int32)(unsafe.Add(a, _consts[17]))
	if i == 0 {
		goto p
	}
	if i&3 != 0 {
		goto p
	}
	ax = i + 4
e:
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dZ != 0 {
		goto b3
	}
b4:
	ce = 0
b5:
	*(*int32)(unsafe.Add(a, uint32(I))) = ce
	cf = ce
	cg = dV
	bd = hF
	ch = dW
	ci = dX
	goto S
b6:
	dU = Q + X
	hE = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(dU))) = hE
	dV = dU
	dW = dS
	dX = bc
	goto b2
o:
	bc = base.I32_rotl(i, int32(31))
	if uint32(bc) <= 5 {
		goto b7
	}
b8:
	Z = i&1 | 20
	goto b0
b7:
	dS = int32(base.Ui32(int32(43))>>(uint(bc)%32)) & 1
	if dS != 0 {
		goto b6
	}
	goto b8
b1:
	dT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	cj = ba
	ck = Y
	cl = Q
	cm = dT
	cn = Z
	co = aw + dT
	goto Z
p:
	switch i {
	case 0:
		ax = 17863916
		goto e
	default:
	case 2:
		goto b9
	case 6:
		goto ca
	}
	if i&1 != 0 {
		goto cb
	}
	dY = 17865128
cc:
	ax = dY
	goto e
ca:
	ax = 17863912
	goto e
b9:
	ax = 17863908
	goto e
cb:
	dY = 17863836
	goto cc
b3:
	ay = dZ
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if base.B2i32(ay&3 == 0)&base.B2i32(d0&8223 == 8194) != 0 {
		goto ce
	}
	if d0&31 != 28 {
		ce = ay
		goto b5
	}
ce:
	d1 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if d1 != 0 {
		ay = d1
		goto cd
	}
	goto b4
T:
	m.StepsLeft = b - 1
	Fn1016(m, bd, 16901122, I)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		j = cf
		k = cg
		l = bd
		n = ch
		o = bb
		p = i
		q = ci
		r = aw
		s = X
		t = z
		u = a9
		v = E
		w = 2
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	d7 = aw
	goto Y
aa:
	d8 = cl + 4
	cp = bb - 1
	if cp != 0 {
		ba = cj
		Y = ck
		Q = d8
		dO = cm
		bb = cp
		dP = i
		dQ = cn
		aw = co
		goto O
	}
	d9 = d8
	ea = cp
	goto ab
ac:
	eb = a9
	goto ad
af:
	aB = 0
	hN = m.G1
	if hN == 2 {
		goto cf
	}
	D = c
	ec = aB
	ed = aB
	ct = aB
	cu = aB
cg:
	hX = m.G1
	if hX == 2 {
		goto ch
	}
	be = aB
ci:
	h4 = m.G1
	if h4 == 0 {
		goto cj
	}
	bf = ec
	bg = ed
ck:
	h5 = m.G1
	if bg != 0 {
		goto cl
	}
	ef = 1
cm:
	if ef == 0 {
		J = bf
		goto b
	}
	h6 = m.G1
	eg = 0
	if base.B2i32(h6 == eg)|base.B2i32(be == eg) != 0 {
		goto cn
	}
co:
	h8 = m.G1
	if h8 == 0 {
		goto cp
	}
	bh = bf
	cv = bg
	bi = ct
	bj = cu
cq:
	ia = m.G1
	if ia == 0 {
		goto cr
	}
	bk = bh
	bl = cv
cs:
	ib = m.G1
	if bl != 0 {
		goto ct
	}
	ej = 1
cu:
	if ej != 0 {
		goto cv
	}
	cw = bk
cw:
	ig = m.G1
	if ig == 0 {
		goto cx
	}
	en = cw
	eo = bl
cy:
	cx = en
	cy = eo
cz:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(be == 2) != 0 {
		goto cA
	}
cB:
	il = m.G1
	if il == 0 {
		goto cC
	}
	ep = cx
cD:
	J = ep
b:
	in = m.G1
	eq = 3145728
	if base.B2i32(in == 0)&base.B2i32(J&eq == eq) != 0 {
		goto cE
	}
q:
	ix = m.G1
	if ix == 1 {
		j = A
		k = B
		l = cq
		n = cr
		o = az
		p = aA
		q = cs
		r = e
		s = C
		t = z
		u = f
		v = E
		w = 3
		goto a
	}
	goto ag
cf:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 20
	hR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(aC)))
	hT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	D = hS
	ec = hW
	ed = hT
	ct = hV
	cu = hU
	goto cg
i:
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = cD
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 4
	it = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = D
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = cB
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 20
	goto q
ch:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	be = h3
	goto ci
cj:
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	bf = ee
	bg = base.B2i32(ee&1074321408 == 0)
	goto ck
cl:
	ef = h5
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn3983(m, D)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		cz = bf
		cA = bg
		cB = ct
		cC = cu
		cD = 0
		goto i
	}
	goto co
cp:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F&8192 == 0 {
		J = F
		goto b
	}
	if F&1073745920 == 0 {
		J = F
		goto b
	}
	if D == 0 {
		J = F
		goto b
	}
	if D&3 != 0 {
		J = F
		goto b
	}
	if F&31 == 27 {
		J = F
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bh = F
	cv = 1
	bi = base.B2i32(uint32(F&532676608) < 12582912)
	bj = h9
	goto cq
cr:
	if bi != 0 {
		cx = bh
		cy = cv
		goto cz
	}
	eh = 127
	ei = int32(uint32(bh)>>22) & eh
	bk = ei
	bl = base.B2i32(ei != eh)
	goto cs
ct:
	ej = ib
	goto cu
cv:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(be == 1) != 0 {
		goto cF
	}
	el = bk
cG:
	cw = el
	goto cw
cF:
	m.StepsLeft = b - 1
	id = Fn604(m, D)
	a = m.M
	b = m.StepsLeft
	ek = 1
	ie = m.G1
	if ie == ek {
		cz = bk
		cA = bl
		cB = bi
		cC = bj
		cD = ek
		goto i
	}
	el = id
	goto cG
cx:
	m.StepsLeft = b - 1
	ih = Fn611(m, cw)
	a = m.M
	b = m.StepsLeft
	em = ih + 12
	ii = *(*int32)(unsafe.Add(a, uint32(em)))
	en = em
	eo = ii
	goto cy
cA:
	m.StepsLeft = b - 1
	Fn3975(m, D, bj, 0, cy)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		cz = cx
		cA = cy
		cB = bi
		cC = bj
		cD = 2
		goto i
	}
	goto cB
cC:
	im = *(*int32)(unsafe.Add(a, uint32(D)))
	ep = im
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(D))) = J & -3145729
	goto q
ah:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = er
	bn = base.B2i32(uint32(er&532676608) < 12582912)
	bo = 1
	goto ai
aj:
	if bn != 0 {
		eA = bm
		eB = bn
		G = bo
		goto ar
	}
	es = 127
	et = int32(uint32(bm)>>22) & es
	bp = et
	bq = base.B2i32(et != es)
	goto ak
al:
	eu = iA
	goto am
an:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(d == 4) != 0 {
		goto cH
	}
	ev = bp
cI:
	br = ev
	goto ao
cH:
	m.StepsLeft = b - 1
	iC = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		j = A
		k = B
		l = bp
		n = bq
		o = az
		p = aA
		q = bo
		r = e
		s = C
		t = z
		u = f
		v = E
		w = 4
		goto a
	}
	ev = iC
	goto cI
ap:
	cE = 0
	if br < cE {
		cF = cE
		goto r
	}
	ew = br & 16777215
	iF = *(*int32)(unsafe.Add(a, _consts[23]))
	if iF <= ew {
		cF = cE
		goto r
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ew*12)+uint32(_consts[24])))
	cF = iG
r:
	ex = cF + 12
	iH = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = ex
	ez = iH
	goto aq
as:
	eC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aE = eC
	bs = base.B2i32(e^2147483647 < eC)
	goto at
au:
	if bs != 0 {
		c0 = aE
		c1 = bs
		c2 = az
		c3 = aA
		c4 = G
		c5 = z
		c6 = E
		goto a4
	}
	eD = aE + e
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if cG&8192 == 0 {
		goto cJ
	}
	if cG&1073745920 != 0 {
		bt = aE
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bt = iM
s:
	bu = bt
	bv = base.B2i32(eD <= bt)
	aa = cG
	R = eD
	goto av
cJ:
	iK = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	bt = iL - G - 12
	goto s
aw:
	if bv != 0 {
		cR = bu
		cS = bv
		cT = aa
		cU = R
		cV = G
		bH = z
		goto k
	}
	if 1073741822 < R {
		goto cK
	}
	bw = bu
cL:
	if bw < R {
		goto cM
	}
	cI = bw
cN:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ab = cI
	bx = iO & 32
	H = cI + G
	goto ax
cK:
	bw = R
	goto cL
cM:
	eE = bw
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = G + eE<<1
	if cH < R {
		eE = cH
		goto cO
	}
	cI = cH
	goto cN
ay:
	if bx != 0 {
		eM = bx
		cK = aa
		eN = G
		goto aD
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(iQ))))
	eG = base.B2i32(H <= eF-12)
	if H <= eF-12 {
		cR = ab
		cS = eG
		cT = aa
		cU = H
		cV = G
		bH = z
		goto k
	}
	cJ = eG
	aF = c + 12
	goto az
aA:
	eH = 1
	m.StepsLeft = b - 1
	iS = Fn1544(m, H, eH)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == eH {
		j = A
		k = B
		l = ab
		n = cJ
		o = aa
		p = H
		q = aF
		r = e
		s = C
		t = z
		u = f
		v = E
		w = 5
		goto a
	}
	by = iS
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&8192 != 0 {
		goto cP
	}
	ac = aF
cQ:
	iW = base.B2i32(aG == 0)
	if aG == 0 {
		ad = iW
		goto t
	}
	eI = base.B2i32(aG == 0)
	if aG == 0 {
		ad = eI
		goto t
	}
	base.MemoryCopy(m, by, ac, aG)
	ad = eI
t:
	aH = c + 12
	*(*int32)(unsafe.Add(a, uint32(aH))) = by
	iX = base.B2i32(c == 0)
	if c == 0 {
		aO = S
		aP = iX
		aQ = aH
		aR = ac
		aS = ad
		goto c
	}
	eJ = c & 3
	if eJ != 0 {
		aO = S
		aP = eJ
		aQ = aH
		aR = ac
		aS = ad
		goto c
	}
	eK = base.B2i32(S&31 == 27)
	if S&31 == 27 {
		aO = S
		aP = eK
		aQ = aH
		aR = ac
		aS = ad
		goto c
	}
	eL = S&-405505 | 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	aO = eL
	aP = eK
	aQ = aH
	aR = ac
	aS = ad
	goto c
cP:
	iV = *(*int32)(unsafe.Add(a, uint32(aF)))
	ac = iV
	goto cQ
aE:
	eO = c + 12
	iZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	bz = iZ
	bA = eO
	goto aF
aG:
	cL = 0
	i1 = m.G1
	if i1 == 2 {
		goto cR
	}
	cM = bz
	ae = H
	af = 1
	eP = cL
	fW = 0
cS:
	ja = m.G1
	if ja == 2 {
		goto cT
	}
	aJ = cL
cU:
	jh = m.G1
	if jh == 0 {
		goto cV
	}
	T = eP
	eR = cL
	dp = fW
cW:
	jj = m.G1
	if jj == 0 {
		goto cX
	}
	bB = cM
cY:
	jm = m.G1
	eU = 0
	if base.B2i32(jm == eU)|base.B2i32(aJ == eU) != 0 {
		goto cZ
	}
c0:
	jo = m.G1
	if jo == 0 {
		goto c1
	}
	aK = bB
c2:
	jp = m.G1
	if jp == 0 {
		goto c3
	}
	aL = ae
	bC = af
c4:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aJ == 1) != 0 {
		goto c5
	}
	aM = bC
c6:
	jv = m.G1
	if jv == 0 {
		goto c7
	}
	cN = aK
	cO = aL
	cP = aM
c8:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(aJ == 2) != 0 {
		goto c9
	}
da:
	jy = m.G1
	if jy == 0 {
		goto db
	}
	eW = cN
	eX = cO
	eY = cP
dc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(aJ == 3) != 0 {
		goto dd
	}
de:
	jB = m.G1
	if jB == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jL = m.G1
	if jL == 1 {
		j = A
		k = B
		l = ab
		n = bz
		o = cK
		p = H
		q = bA
		r = e
		s = C
		t = z
		u = f
		v = E
		w = 6
		goto a
	}
	cQ = eZ
	goto aH
cR:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 24
	i5 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	k4 = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cM = i6
	ae = i9
	af = i7
	eP = i8
	fW = k4
	goto cS
f:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = bG
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = T
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dp
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 24
	eZ = 0
	goto u
cT:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 4
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	aJ = jg
	goto cU
cV:
	ji = m.G0
	eQ = ji - 16
	m.G0 = eQ
	fX = base.I64_extend_i32_u(ae) * base.I64_extend_i32_u(af)
	T = eQ
	eR = base.B2i32(int64(uint64(fX)>>32) == 0)
	dp = fX
	goto cW
cX:
	if eR != 0 {
		aK = cM
		goto c2
	}
	eS = *(*int32)(unsafe.Add(a, _consts[14]))
	eT = *(*int32)(unsafe.Add(a, _consts[12]))
	if eT != 0 {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(T))) = ae
	bB = eS
	goto cY
dg:
	jk = *(*int32)(unsafe.Add(a, uint32(eT+552)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+12))))
	if jl&32 != 0 {
		cN = eS
		cO = ae
		cP = af
		goto c8
	}
	goto dh
cZ:
	m.StepsLeft = b - 1
	Fn1433(m, bB, 16781206, T)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		bD = bB
		bE = ae
		bF = af
		bG = 0
		goto f
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	jq = *(*int32)(unsafe.Add(a, _consts[12]))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+552)))
	aL = jr
	bC = base.I32_wrap_i64(dp)
	goto c4
c5:
	m.StepsLeft = b - 1
	jt = Fn1473(m, aL, aK, bC)
	a = m.M
	b = m.StepsLeft
	eV = 1
	ju = m.G1
	if ju == eV {
		bD = aK
		bE = aL
		bF = bC
		bG = eV
		goto f
	}
	aM = jt
	goto c6
c7:
	if aM == 0 {
		eW = aK
		eX = aL
		eY = aM
		goto dc
	}
	m.G0 = T + 16
	eZ = aM
	goto u
c9:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		bD = cN
		bE = cO
		bF = cP
		bG = 2
		goto f
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		bD = eW
		bE = eX
		bF = eY
		bG = 3
		goto f
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cQ
	goto aJ
aK:
	e0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(e0))) = ab
	e1 = e0
	goto aL
aM:
	e2 = c + 12
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	jP = base.B2i32(cW&8192 == 0)
	if cW&8192 == 0 {
		goto di
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = jQ
dj:
	cX = c + 8
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	e4 = e3 + cY
	jR = base.B2i32(f == 0)
	if f == 0 {
		df = A
		fA = jR
		dg = jP
		aW = cY
		aX = cW
		W = e4
		bK = bH
		aY = cX
		goto bh
	}
	e5 = B
	e6 = A
	e7 = cY
	e8 = C
	e9 = e4
	ag = cX
	goto aN
di:
	e3 = e2
	goto dj
aP:
	jT = *(*int32)(unsafe.Add(a, uint32(U)))
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = jU
	aj = jT - 5
	goto aQ
aR:
	switch aj {
	case 0:
		aU = ai
		fd = aj
		goto a0
	default:
		c7 = A
		c8 = K
		c9 = ah
		da = ai
		db = U
		dc = L
		dd = aj
		de = ag
		goto ba
	case 5, 16:
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	jX = Fn2708(m, ai, 511)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		j = A
		k = B
		l = K
		n = ah
		o = ai
		p = U
		q = L
		r = e
		s = C
		t = aj
		u = f
		v = ag
		w = 7
		goto a
	}
	V = jX
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(K))) = V
	aT = base.B2i32(V&1 == 0)
	goto aW
aX:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(d == 8) != 0 {
		goto dk
	}
	fc = V
dl:
	cZ = fc
	goto aY
dk:
	m.StepsLeft = b - 1
	j2 = Fn2657(m, V)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		j = A
		k = B
		l = K
		n = ah
		o = V
		p = U
		q = L
		r = e
		s = C
		t = aT
		u = f
		v = ag
		w = 8
		goto a
	}
	fc = j2
	goto dl
aZ:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cZ)
	aV = 1
	ak = aT
	goto g
a1:
	fe = aU + 12
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if j6&32 != 0 {
		goto dm
	}
	ff = fe
dn:
	N = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	j8 = base.B2i32(N == 0)
	if N == 0 {
		aV = N
		ak = j8
		goto g
	}
	fg = base.B2i32(N == 0)
	if N == 0 {
		aV = N
		ak = fg
		goto g
	}
	base.MemoryCopy(m, L, ff, N)
	fh = N
	fi = fg
	goto a2
dm:
	j7 = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = j7
	goto dn
a3:
	fj = 4
	fk = K + fj
	fl = U + fj
	fm = aV + L
	bI = ah - 1
	fn = base.B2i32(bI == 0)
	if bI == 0 {
		fo = A
		fp = fk
		fq = bI
		fr = fn
		fs = fl
		ft = fm
		fu = ak
		fv = ag
		goto be
	}
	K = fk
	ah = bI
	fa = fn
	U = fl
	L = fm
	fb = ak
	goto aO
a5:
	kb = *(*int32)(unsafe.Add(a, _consts[14]))
	bJ = kb
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1016(m, bJ, 16832968, 0)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		j = bJ
		k = B
		l = c0
		n = c1
		o = c2
		p = c3
		q = c4
		r = e
		s = C
		t = c5
		u = f
		v = c6
		w = 9
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn1035(m, 16857350, 0)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		j = c7
		k = B
		l = c8
		n = c9
		o = da
		p = db
		q = dc
		r = e
		s = C
		t = dd
		u = f
		v = de
		w = 10
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	kj = *(*int32)(unsafe.Add(a, uint32(c)))
	fw = c + 8
	kk = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = fw
	fy = kk
	fz = kj
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(aY))) = aW + e
	bL = base.B2i32(12582911 < uint32(aX&532676608))
	goto bj
bk:
	if bL != 0 {
		fB = 127
		fC = int32(uint32(aX)>>22) & fB
		bM = fC
		bN = base.B2i32(fC != fB)
		goto bl
	}
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(kn)
	bP = bL
	bQ = dg
	goto h
bm:
	fD = ko
	goto bn
bo:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 11) != 0 {
		goto do
	}
	fE = bM
dp:
	bO = fE
	goto bp
do:
	m.StepsLeft = b - 1
	kq = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		j = df
		k = B
		l = bM
		n = bN
		o = aW
		p = aX
		q = W
		r = e
		s = C
		t = bK
		u = f
		v = aY
		w = 11
		goto a
	}
	fE = kq
	goto dp
bq:
	dh = 0
	if bO < dh {
		di = dh
		goto v
	}
	fF = bO & 16777215
	kt = *(*int32)(unsafe.Add(a, _consts[23]))
	if kt <= fF {
		di = dh
		goto v
	}
	ku = *(*int32)(unsafe.Add(a, uint32(fF*12)+uint32(_consts[24])))
	di = ku
v:
	O = *(*int32)(unsafe.Add(a, uint32(di+12)))
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(kv)
	kw = base.B2i32(O < 2)
	if O < 2 {
		bP = O
		bQ = kw
		goto h
	}
	fG = base.B2i32(O == 0)
	if O == 0 {
		bP = O
		bQ = fG
		goto h
	}
	base.MemoryFill(m, W, int32(0), O)
	fH = O
	fI = fG
	goto br
bs:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	fK = fJ & 3145728
	dj = fK
	dk = base.B2i32(fK == 2097152)
	bR = fJ
	goto bt
bu:
	if dk != 0 {
		goto bB
	}
	if dj != 1048576 {
		goto d
	}
	dl = base.B2i32(f == 0)
	goto bv
bw:
	fL = kz
	goto bx
by:
	bS = df
	aZ = B
	fM = dl
	fN = dk
	a0 = C
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = m.G1
	if kA == 0 {
		goto dr
	}
	P = fM
	a1 = fN
ds:
	kD = m.G1
	if kD == 0 {
		goto dt
	}
	a2 = a1
du:
	kE = m.G1
	if kE|a2 != 0 {
		goto dv
	}
	bT = P >> 1
dw:
	kI = m.G1
	if kI == 0 {
		goto dx
	}
	dm = bT
	dn = a2
dy:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(d == 13) != 0 {
		goto dz
	}
dA:
	kM = m.G1
	if kM == 0 {
		goto dB
	}
	do = dm
	fP = dn
dC:
	kN = m.G1
	if kN == 0 {
		goto dD
	}
	fR = do
dE:
	fS = fR
	fT = fP
dF:
	kP = m.G1
	if kP == 0 {
		goto dG
	}
dH:
	goto bz
dr:
	kB = *(*int32)(unsafe.Add(a, uint32(a0)))
	kC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	P = kC
	a1 = kB - 5
	goto ds
dt:
	switch a1 {
	case 0:
		do = P
		fP = a1
		goto dC
	default:
		dm = P
		dn = a1
		goto dy
	case 5, 16:
	}
	a2 = base.B2i32(P&1 == 0)
	goto du
dv:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 12) != 0 {
		goto dI
	}
	fO = P
dJ:
	bT = fO
	goto dw
dI:
	m.StepsLeft = b - 1
	kG = Fn2657(m, P)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		j = bS
		k = aZ
		l = P
		n = a2
		o = aW
		p = bR
		q = W
		r = e
		s = a0
		t = bK
		u = f
		v = aY
		w = 12
		goto a
	}
	fO = kG
	goto dJ
dx:
	kJ = base.B2i32(uint32(bT) <= 127)
	if uint32(bT) <= 127 {
		fS = kJ
		fT = a2
		goto dF
	}
	goto d
dz:
	m.StepsLeft = b - 1
	Fn1035(m, 16857350, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		j = bS
		k = aZ
		l = dm
		n = dn
		o = aW
		p = bR
		q = W
		r = e
		s = a0
		t = bK
		u = f
		v = aY
		w = 13
		goto a
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	fQ = *(*int32)(unsafe.Add(a, uint32(do)))
	kO = base.B2i32(fQ&3145728 != 1048576)
	if fQ&3145728 != 1048576 {
		goto d
	}
	fR = kO
	goto dE
dG:
	fU = 4
	fV = bS - 1
	if fV != 0 {
		bS = fV
		aZ = aZ + fU
		fM = fS
		fN = fT
		a0 = a0 + fU
		goto dq
	}
	goto dH
bA:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	goto d
bC:
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = kT & -3145729
	goto l
bD:
	m.G0 = I + 16
	m.StepsLeft = b
	return c
}
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d4, d5, d6, d7, d8, J, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var C, v, cs, ct, cu, cv, q, e, s, ei, ej, ek, el, em, en, eo int32
	var f, ep, eq, bc, er, cw, cx, bd, d, ai, O, es, cy, be, et, cz int32
	var eu, ev, aj, ew, bf, cA, ex, ey, bg, y, ak, ez, al, eA, cB, cC int32
	var eB, S, eC, bh, eD, eE, eF, eG, eH, bi, eI, eJ, eK, F, bj, cD int32
	var eL, eM, eN, eO, eP, eQ, eR, bk, eS, cE, Z, cF, eT, bl, eU, cG int32
	var cH, bm, eV, cI, eW, eX, bn, eY, cJ, bo, eZ, e0, cK, e1, cL, cM int32
	var cN, e2, cO, am, e3, cP, cQ, e4, e5, e6, e7, e8, e9, bp, fa, fb int32
	var fc, aa, cR, fd, an, fe, cS, ff, ao, bq, fg, fh, fi, L, D, T int32
	var fj, ap, fk, cT, cU, cV, br, bs, fl, fm, fn, bt, fo, aq, bu, fp int32
	var fq, fr, cW, fs, ar, ab, cX, as, ft, at, fu, bv, fv, fw, fx, fy int32
	var fz, bw, fA, fB, fC, G, bx, cY, fD, fE, fF, fG, fH, fI, fJ, by int32
	var fK, cZ, ac, c0, fL, bz, fM, c1, c2, bA, fN, c3, fO, fP, bB, fQ int32
	var c4, bC, fR, fS, c5, fT, c6, c7, c8, fU, c9, au, fV, da, db, fW int32
	var fX, fY, fZ, f0, f1, bD, f2, f3, f4, ad, f5, av, f6, dc, c, dd int32
	var de, bE, f7, f8, f9, df, r, U, ga, gb, dg, aw, ae, gc, dh, gd int32
	var bF, ge, gf, gg, gh, gi, gj, gk, N, gl, gm, gn, gp, gq, gr, gs int32
	var ax, gt, bG, di, dj, gu, gv, dk, gw, gx, dl, gy, gz, gA, bH, gB int32
	var gC, gD, gE, gF, dm, gG, gH, gI, gJ, gK, gL, gM, z, gN, gO, gP int32
	var dn, do, bI, bJ, gQ, gR, gS, gT, gU, gV, bK, gW, gX, gY, dp, dq int32
	var V, gZ, g0, g1, g2, g3, g4, g5, bL, g6, g7, dr, ds, bM, bN, bO int32
	var g8, g9, dt, du, bP, dv, dw, bQ, ha, dx, hb, hc, ay, hd, bR, dy int32
	var he, hf, bS, hg, dz, bT, hh, dA, hi, dB, dC, hj, hk, hl, hm, hn int32
	var ho, bU, hp, hq, hr, hs, ht, hu, dD, A, P, hv, bV, az, hw, hx int32
	var hy, hz, aA, aB, hA, hB, dE, aC, W, aD, bW, dF, bX, dG, hC, u int32
	var Q, hD, hE, hF, B, E, hG, hH, hI, af, hJ, X, hK, hL, hM, hN int32
	var aE, aF, hO, hP, hQ, w, t, hR, dH, hS, hT, H, aG, R, hU, hV int32
	var hW, dI, hX, aH, hY, hZ, h0, ag, h1, aI, h2, h3, h4, dJ, h5, dK int32
	var dL, h6, dM, bY, h7, dN, bZ, h8, dO, dP, dQ, b0, b1, b2, b3, b4 int32
	var b5, b6, h9, ia, aJ, aK, ib, ic, id, dR, b7, b8, b9, ca, cb, cc int32
	var cd, ie, ig, aL, aM, ih, ii, ij, ce, cf, aN, aO, aP, aQ, aR, aS int32
	var ik, il, im, aT, aU, in, io, ip, dS, dT, aV, cg, ch, ci, cj, ck int32
	var iq, ir, dU, is, aW, cl, it, iu, iv, cm, aX, aY, aZ, a0, a1, a2 int32
	var a3, iw, ix, a4, iy, iz, iA, ah, cn, a5, a6, a7, a8, a9, ba, iB int32
	var bb, iC, dV, iD, iE, I, dW, co, dX, cp, dY, dZ, d0, iF, d1, cq int32
	var cr, iG, d2, d3, iH, iI, iJ, Y, iK, g, h, i, j, k, l, n int32
	var o, p, iL, iM, iN, iO, iP, iQ, K, iR, iS, iT int32
	_, _ = iD, iI
	x = 0
	d4 = m.G1
	if d4 == 2 {
		goto v
	}
	C = l0
	v = l1
	cs = x
	ct = x
	cu = x
	cv = x
	q = x
	e = x
	s = x
w:
	ei = m.G1
	if ei == 2 {
		goto x
	}
	f = x
y:
	ep = m.G1
	if ep == 0 {
		goto z
	}
	bd = cs
	d = ct
	ai = cu
	O = cv
A:
	es = m.G1
	if ai != 0 {
		goto B
	}
	cy = 1
C:
	be = 0
	et = m.G1
	if base.B2i32(et == be)|base.B2i32(f == be) != 0 {
		goto D
	}
	cz = be
E:
	if cz != 0 {
		goto F
	}
	aj = bd
G:
	ew = m.G1
	if ew == 0 {
		goto H
	}
	y = aj
	ak = ai
I:
	ez = m.G1
	if ez == 0 {
		goto J
	}
	al = ak
K:
	eA = m.G1
	if eA == 0 {
		goto L
	}
	S = al
M:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
	an = v
O:
	fe = m.G1
	if fe == 0 {
		goto P
	}
	ao = C
	bq = an
Q:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
S:
	fi = m.G1
	if fi == 0 {
		goto T
	}
	L = ao
	D = bq
	T = S
g:
	fj = m.G1
	if fj == 0 {
		goto U
	}
	ap = O
V:
	fk = m.G1
	if fk == 0 {
		goto W
	}
	bs = ap
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	bt = D
Z:
	fo = m.G1
	if fo == 0 {
		goto aa
	}
ab:
	aq = bt
	bu = bs
ac:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 4) != 0 {
		goto ad
	}
	cW = aq
ae:
	fs = m.G1
	if fs == 0 {
		Y = L
		goto c
	}
	ar = L
	ab = cW
	cX = T
	as = bu
af:
	ft = m.G1
	if ft != 0 {
		goto ag
	}
	at = d + 72
ah:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 5) != 0 {
		goto ai
	}
	av = at
aj:
	f6 = m.G1
	if av != 0 {
		goto ak
	}
	dc = 1
al:
	if dc == 0 {
		dQ = ar
		b0 = ab
		b1 = y
		b2 = av
		b3 = as
		b4 = q
		b5 = e
		b6 = s
		goto am
	}
	c = ar
	dd = ab
	de = av
	bE = as
an:
	f7 = m.G1
	if f7 == 0 {
		goto ao
	}
	r = dd
	U = de
ap:
	ga = m.G1
	if ga == 0 {
		goto aq
	}
	aw = y
	ae = bE
ar:
	gc = m.G1
	if ae != 0 {
		goto as
	}
	dh = 1
at:
	if dh == 0 {
		A = aw
		P = ae
		goto b
	}
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 6) != 0 {
		goto au
	}
av:
	gM = m.G1
	if gM == 0 {
		goto aw
	}
	bI = aw
	bJ = ae
ax:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(f == 7) != 0 {
		goto ay
	}
az:
	ht = m.G1
	if ht == 0 {
		goto aA
	}
	dD = bI
aB:
	A = dD
	P = bJ
b:
	hv = m.G1
	if hv == 0 {
		goto aC
	}
	u = A
	Q = P
aD:
	hD = m.G1
	if hD == 0 {
		goto aE
	}
	B = U
	E = s
aF:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(f == 8) != 0 {
		goto aG
	}
	af = r
aH:
	hJ = m.G1
	if hJ != 0 {
		goto aI
	}
	X = af + 401
aJ:
	hK = m.G1
	if hK == 0 {
		goto aK
	}
	aE = c
	aF = af
aL:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(f == 9) != 0 {
		goto aM
	}
aN:
	hQ = m.G1
	if hQ == 0 {
		goto aO
	}
	w = aE
	t = aF
aP:
	hR = m.G1
	if hR == 0 {
		goto aQ
	}
	H = Q
	aG = X
	R = e
aR:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(f == 10) != 0 {
		goto aS
	}
	dI = aG
aT:
	hX = m.G1
	if hX != 0 {
		goto aU
	}
	aH = t + H + 1
aV:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 11) != 0 {
		goto aW
	}
	ag = aH
aX:
	h1 = m.G1
	if h1 == 0 {
		goto aY
	}
	aI = u
aZ:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 12) != 0 {
		goto a0
	}
	dJ = aI
a1:
	h5 = m.G1
	if h5 == 0 {
		goto a2
	}
	dQ = w
	b0 = t
	b1 = dJ
	b2 = B
	b3 = H
	b4 = ag
	b5 = R
	b6 = E
am:
	h9 = m.G1
	if h9 == 0 {
		goto a3
	}
	aJ = dQ
	aK = b0
a4:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(f == 13) != 0 {
		goto a5
	}
a6:
	id = m.G1
	if id == 0 {
		goto a7
	}
	dR = aJ
	b7 = aK
	b8 = b1
	b9 = b2
	ca = b3
	cb = b4
	cc = b5
	cd = b6
a8:
	ie = m.G1
	if ie == 0 {
		goto a9
	}
	aL = dR
	aM = b7
ba:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(f == 14) != 0 {
		goto bb
	}
bc:
	ij = m.G1
	if ij == 0 {
		goto bd
	}
	ce = aL
	cf = aM
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
	aR = cc
	aS = cd
l:
	ik = m.G1
	if ik == 0 {
		goto be
	}
	aT = ce
	aU = cf
bf:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(f == 15) != 0 {
		goto bg
	}
bh:
	ip = m.G1
	if ip == 0 {
		goto bi
	}
	dS = aT
	dT = aU
	aV = aN
	cg = aO
	ch = aP
	ci = aQ
	cj = aR
	ck = aS
bj:
	iq = m.G1
	if iq == 0 {
		goto bk
	}
	aW = dS
	cl = dT
bl:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(f == 16) != 0 {
		goto bm
	}
bn:
	iv = m.G1
	if iv == 0 {
		goto bo
	}
	cm = aW
	aX = cl
	aY = aV
	aZ = cg
	a0 = ch
	a1 = ci
	a2 = cj
	a3 = ck
m:
	iw = m.G1
	if iw == 0 {
		goto bp
	}
	a4 = cm
bq:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(f == 17) != 0 {
		goto br
	}
bs:
	iA = m.G1
	if iA == 0 {
		goto bt
	}
	ah = a4
	cn = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
n:
	iB = m.G1
	if iB != 0 {
		goto bu
	}
	bb = d + 79
bv:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(f == 18) != 0 {
		goto bw
	}
bx:
	I = ah
	dW = bb
	co = a5
	dX = a6
	cp = a7
	dY = a8
	dZ = a9
	d0 = ba
by:
	iF = m.G1
	if iF == 0 {
		goto bz
	}
	d2 = dW
	d3 = co
bA:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 19) != 0 {
		goto bB
	}
bC:
	Y = I
c:
	iK = m.G1
	if iK == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 36
	d8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(J)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(J)+28))
	eg = *(*int32)(unsafe.Add(a, uint32(J)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	C = d9
	v = eh
	cs = ea
	ct = eb
	cu = ed
	cv = ec
	q = ee
	e = ef
	s = eg
	goto w
a:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = p
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = o
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 36
	m.StepsLeft = b
	return 0
x:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	f = eo
	goto y
z:
	eq = m.G0
	bc = eq - 80
	m.G0 = bc
	er = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = 127
	cx = int32(uint32(er)>>22) & cw
	bd = cx
	d = bc
	ai = base.B2i32(cx != cw)
	O = bc
	goto A
B:
	cy = es
	goto C
D:
	cz = cy
	goto E
F:
	m.StepsLeft = b - 1
	eu = Fn604(m, C)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = C
		h = v
		i = bd
		j = ai
		k = O
		l = q
		n = e
		o = s
		p = 0
		goto a
	}
	aj = eu
	goto G
H:
	bf = 0
	if aj < bf {
		bg = bf
		goto o
	}
	cA = aj & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[23]))
	if ex <= cA {
		bg = bf
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(cA*12)+uint32(_consts[24])))
	bg = ey
o:
	y = bg
	ak = v & 1
	goto I
J:
	if ak != 0 {
		ar = C
		ab = v
		cX = ak
		as = O
		goto af
	}
	al = base.B2i32(v == 0)
	goto K
L:
	if al != 0 {
		L = C
		D = v
		T = al
		goto g
	}
	cB = v & 2
	if cB != 0 {
		L = C
		D = v
		T = cB
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	eB = base.B2i32(cC&31 != 10)
	if cC&31 != 10 {
		L = C
		D = v
		T = eB
		goto g
	}
	S = d + 72
	goto M
N:
	bh = 0
	eD = m.G1
	if eD == 2 {
		goto bE
	}
	F = v
	bj = S
	cD = bh
bF:
	eL = m.G1
	if eL == 2 {
		goto bG
	}
	bk = bh
bH:
	eS = m.G1
	if eS == 0 {
		goto bI
	}
	Z = cD
	cF = bh
bJ:
	eT = m.G1
	if eT == 0 {
		goto bK
	}
	bm = Z
bL:
	eV = m.G1
	cI = 0
	if base.B2i32(eV == cI)|base.B2i32(bk == cI) != 0 {
		goto bM
	}
	bn = bm
bN:
	eY = m.G1
	if eY == 0 {
		goto bO
	}
	bo = bn
bP:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(bk == 1) != 0 {
		goto bQ
	}
	cL = F
bR:
	cM = cL
	cN = bo
bS:
	e2 = m.G1
	if e2 == 0 {
		goto bT
	}
	cO = cN
bU:
	am = cO
h:
	e3 = m.G1
	if e3 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = 1
	fd = m.G1
	if fd == cR {
		g = C
		h = v
		i = y
		j = S
		k = O
		l = q
		n = e
		o = s
		p = cR
		goto a
	}
	an = aa
	goto O
bE:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	F = eI
	bj = eJ
	cD = eK
	goto bF
p:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = cQ
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = F
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = cP
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	aa = 0
	goto d
bG:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bk = eR
	goto bH
bI:
	cE = 1
	Z = cE
	cF = base.B2i32(F&cE == 0)
	goto bJ
bK:
	if cF == 0 {
		goto bW
	}
	if F == 0 {
		am = Z
		goto h
	}
	if F&2 != 0 {
		am = Z
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if cG&31 != 10 {
		am = Z
		goto h
	}
	cH = cG & 8192
	if cH == 0 {
		goto bX
	}
	bm = cH
	goto bL
bW:
	bl = F >> 1
	eU = base.B2i32(0 <= bl)
	if 0 <= bl {
		cM = bl
		cN = eU
		goto bS
	}
	aa = 2
	goto d
bX:
	aa = 2
	goto d
bM:
	m.StepsLeft = b - 1
	eW = Fn367(m, F)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cP = bm
		cQ = 0
		goto p
	}
	bn = eW
	goto bN
bO:
	cJ = base.B2i32(uint32(bn) <= 4)
	if cJ != 0 {
		bo = cJ
		goto bP
	}
	aa = 3
	goto d
bQ:
	m.StepsLeft = b - 1
	e0 = Fn382(m, F)
	a = m.M
	b = m.StepsLeft
	cK = 1
	e1 = m.G1
	if e1 == cK {
		cP = bo
		cQ = cK
		goto p
	}
	cL = e0
	goto bR
bT:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM
	cO = 0
	goto bU
bV:
	aa = am
	goto d
P:
	cS = base.B2i32(an == 0)
	if an == 0 {
		c = C
		dd = cS
		de = S
		bE = O
		goto an
	}
	ff = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = ff
	bq = cS
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1016(m, ao, 16846973, 0)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = ao
		h = bq
		i = y
		j = S
		k = O
		l = q
		n = e
		o = s
		p = 2
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = D
	ap = base.B2i32(D == 0)
	goto V
W:
	if ap != 0 {
		br = ap
		goto q
	}
	cT = D & 3
	if cT != 0 {
		br = cT
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	cV = base.B2i32(cU&31 == 5)
	if cU&31 == 5 {
		aq = D
		bu = cV
		goto ac
	}
	br = cV
q:
	bs = br
	goto X
Y:
	m.StepsLeft = b - 1
	fm = Fn2845(m, D, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = L
		h = D
		i = y
		j = T
		k = bs
		l = q
		n = e
		o = s
		p = 3
		goto a
	}
	bt = fm
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bt
	goto ab
ad:
	m.StepsLeft = b - 1
	fq = Fn4079(m, L, aq)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = L
		h = aq
		i = y
		j = T
		k = bu
		l = q
		n = e
		o = s
		p = 4
		goto a
	}
	cW = fq
	goto ae
ag:
	at = cX
	goto ah
ai:
	bv = 0
	fv = m.G1
	if fv == 2 {
		goto bY
	}
	G = ab
	bx = at
	cY = bv
bZ:
	fD = m.G1
	if fD == 2 {
		goto b0
	}
	by = bv
b1:
	fK = m.G1
	if fK == 0 {
		goto b2
	}
	ac = cY
	c0 = bv
b3:
	fL = m.G1
	if fL == 0 {
		goto b4
	}
	bA = ac
b5:
	fN = m.G1
	c3 = 0
	if base.B2i32(fN == c3)|base.B2i32(by == c3) != 0 {
		goto b6
	}
	bB = bA
b7:
	fQ = m.G1
	if fQ == 0 {
		goto b8
	}
	bC = bB
b9:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(by == 1) != 0 {
		goto ca
	}
	c6 = G
cb:
	c7 = c6
	c8 = bC
cc:
	fU = m.G1
	if fU == 0 {
		goto cd
	}
	c9 = c8
ce:
	au = c9
i:
	fV = m.G1
	if fV == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f5 = m.G1
	if f5 == 1 {
		g = ar
		h = ab
		i = y
		j = at
		k = as
		l = q
		n = e
		o = s
		p = 5
		goto a
	}
	av = ad
	goto aj
bY:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(bw)))
	fB = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	G = fA
	bx = fB
	cY = fC
	goto bZ
r:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = db
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = G
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = da
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 12
	ad = 0
	goto e
b0:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	by = fJ
	goto b1
b2:
	cZ = 1
	ac = cZ
	c0 = base.B2i32(G&cZ == 0)
	goto b3
b4:
	if c0 == 0 {
		goto cg
	}
	if G == 0 {
		au = ac
		goto i
	}
	if G&2 != 0 {
		au = ac
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c1&31 != 10 {
		au = ac
		goto i
	}
	c2 = c1 & 8192
	if c2 == 0 {
		goto ch
	}
	bA = c2
	goto b5
cg:
	bz = G >> 1
	fM = base.B2i32(0 <= bz)
	if 0 <= bz {
		c7 = bz
		c8 = fM
		goto cc
	}
	ad = 2
	goto e
ch:
	ad = 2
	goto e
b6:
	m.StepsLeft = b - 1
	fO = Fn367(m, G)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		da = bA
		db = 0
		goto r
	}
	bB = fO
	goto b7
b8:
	c4 = base.B2i32(uint32(bB) <= 4)
	if c4 != 0 {
		bC = c4
		goto b9
	}
	ad = 3
	goto e
ca:
	m.StepsLeft = b - 1
	fS = Fn382(m, G)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fT = m.G1
	if fT == c5 {
		da = bC
		db = c5
		goto r
	}
	c6 = fS
	goto cb
cd:
	*(*int32)(unsafe.Add(a, uint32(bx))) = c7
	c9 = 0
	goto ce
cf:
	ad = au
	goto e
ak:
	dc = f6
	goto al
ao:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if y == 0 {
		goto ci
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	df = f9 & 16777215
cj:
	r = f8
	U = df
	goto ap
ci:
	df = 0
	goto cj
aq:
	switch U {
	case 0, 2:
	default:
		u = y
		Q = bE
		goto aD
	}
	gb = base.B2i32(256 <= uint32(r))
	if 256 <= uint32(r) {
		dR = c
		b7 = r
		b8 = y
		b9 = U
		ca = gb
		cb = q
		cc = e
		cd = s
		goto a8
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(r)
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = dg
	ae = base.B2i32(dg&1074321408 == 0)
	goto ar
as:
	dh = gc
	goto at
au:
	bF = 0
	ge = m.G1
	if ge == 2 {
		goto ck
	}
	N = c
cl:
	gl = m.G1
	if gl == 2 {
		goto cm
	}
	ax = bF
cn:
	gt = m.G1
	if gt == 0 {
		goto co
	}
	di = bF
	dj = bF
cp:
	gu = m.G1
	if gu == 0 {
		goto cq
	}
cr:
	gv = m.G1
	dk = 0
	if base.B2i32(gv == dk)|base.B2i32(ax == dk) != 0 {
		goto cs
	}
f:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(ax == 1) != 0 {
		goto ct
	}
cu:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(ax == 2) != 0 {
		goto cv
	}
j:
	gL = m.G1
	if gL == 1 {
		g = c
		h = r
		i = aw
		j = U
		k = ae
		l = q
		n = e
		o = s
		p = 6
		goto a
	}
	goto av
ck:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	N = gk
	goto cl
k:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bH
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + dm
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = N
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + dm
	goto j
cm:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	ax = gs
	goto cn
co:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if bG&575488 == 0 {
		goto j
	}
	di = bG
	dj = base.B2i32(bG&49152 == 0)
	goto cp
cq:
	if dj != 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	if N&3 != 0 {
		goto f
	}
	if di&31 != 5 {
		goto f
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn4072(m, N)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bH = 0
		goto k
	}
	goto f
ct:
	m.StepsLeft = b - 1
	Fn4057(m, N)
	a = m.M
	b = m.StepsLeft
	dl = 1
	gy = m.G1
	if gy == dl {
		bH = dl
		goto k
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn4073(m, N)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		bH = 2
		goto k
	}
	goto j
aw:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	gN = base.B2i32(z&8192 == 0)
	if z&8192 == 0 {
		A = z
		P = gN
		goto b
	}
	gO = base.B2i32(z&1073745920 == 0)
	if z&1073745920 == 0 {
		A = z
		P = gO
		goto b
	}
	gP = base.B2i32(c == 0)
	if c == 0 {
		A = z
		P = gP
		goto b
	}
	dn = c & 3
	if dn != 0 {
		A = z
		P = dn
		goto b
	}
	do = base.B2i32(z&31 == 27)
	if z&31 == 27 {
		A = z
		P = do
		goto b
	}
	bI = z
	bJ = do
	goto ax
ay:
	gR = m.G1
	if gR == 2 {
		goto cw
	}
	dp = x
	dq = x
	V = c
cx:
	gZ = m.G1
	if gZ == 2 {
		goto cy
	}
	bL = x
cz:
	g6 = m.G1
	if g6 == 0 {
		goto cA
	}
	ds = 0
	bM = dp
	bN = dq
	bO = x
cB:
	g8 = m.G1
	g9 = m.G1
	if g9 != 0 {
		goto cC
	}
	if ds != 0 {
		bT = bM
		goto cD
	}
	dt = 127
	du = int32(uint32(bO)>>22) & dt
	bP = du
	dv = base.B2i32(du != dt)
cE:
	if dv != 0 {
		goto cF
	}
	dw = 1
cG:
	bQ = 0
	ha = m.G1
	if base.B2i32(ha == bQ)|base.B2i32(bL == bQ) != 0 {
		goto cH
	}
	dx = bQ
cI:
	if dx != 0 {
		goto cJ
	}
	ay = bP
cK:
	hd = m.G1
	if hd == 0 {
		goto cL
	}
	dz = ay
cM:
	bT = dz
cD:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(bL == 1) != 0 {
		goto cN
	}
s:
	hs = m.G1
	if hs == 1 {
		g = c
		h = r
		i = bI
		j = U
		k = bJ
		l = q
		n = e
		o = s
		p = 7
		goto a
	}
	goto az
cw:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bK)))
	gX = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	dp = gX
	dq = gY
	V = gW
	goto cx
t:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dC
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = V
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dB
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bN
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	goto s
cy:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bL = g5
	goto cz
cA:
	g7 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	ds = base.B2i32(uint32(dr&532676608) < 12582912)
	bM = 1
	bN = g7
	bO = dr
	goto cB
cC:
	bP = bM
	dv = bO
	goto cE
cF:
	dw = g8
	goto cG
cH:
	dx = dw
	goto cI
cJ:
	m.StepsLeft = b - 1
	hb = Fn604(m, V)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		dB = bP
		dC = 0
		goto t
	}
	ay = hb
	goto cK
cL:
	bR = 0
	if ay < bR {
		bS = bR
		goto u
	}
	dy = ay & 16777215
	he = *(*int32)(unsafe.Add(a, _consts[23]))
	if he <= dy {
		bS = bR
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dy*12)+uint32(_consts[24])))
	bS = hf
u:
	hg = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	dz = hg
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3975(m, V, bN, 0, bT)
	a = m.M
	b = m.StepsLeft
	dA = 1
	hi = m.G1
	if hi == dA {
		dB = bT
		dC = dA
		goto t
	}
	goto s
aA:
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	dD = hu
	goto aB
aC:
	if A&8192 == 0 {
		goto cO
	}
	aA = c + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 2147483647 {
		cm = c
		aX = r
		aY = A
		aZ = aA
		a0 = aB
		a1 = q
		a2 = e
		a3 = s
		goto m
	}
	if A&1073745920 != 0 {
		goto cP
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	hB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dE = A
	aC = aA
	W = aB
	aD = hA
	bW = hB
cQ:
	dF = dE & 3145728
	if aD <= W {
		ah = c
		cn = r
		a5 = dF
		a6 = aC
		a7 = W
		a8 = aD
		a9 = e
		ba = bW
		goto n
	}
	bX = W + bW
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(r)
	dG = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = W + dG
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+dG))) = uint8(hC)
	I = c
	dW = r
	co = dF
	dX = aC
	cp = W
	dY = aD
	dZ = e
	d0 = bX
	goto by
cO:
	bV = c + 8
	az = *(*int32)(unsafe.Add(a, uint32(bV)))
	hw = base.B2i32(az == 2147483647)
	if az == 2147483647 {
		cm = c
		aX = r
		aY = hw
		aZ = bV
		a0 = az
		a1 = q
		a2 = e
		a3 = s
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	hz = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = hz
	aC = bV
	W = az
	aD = hy - 13
	bW = c + 12
	goto cQ
cP:
	ah = c
	cn = r
	a5 = A & 3145728
	a6 = aA
	a7 = aB
	a8 = q
	a9 = e
	ba = s
	goto n
aE:
	hE = *(*int32)(unsafe.Add(a, uint32(c)))
	hF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = hF
	E = hE
	goto aF
aG:
	m.StepsLeft = b - 1
	hH = Fn640(m, r, u)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		g = c
		h = r
		i = u
		j = B
		k = Q
		l = q
		n = e
		o = E
		p = 8
		goto a
	}
	af = hH
	goto aH
aI:
	X = q
	goto aJ
aK:
	switch X {
	case 0:
		ce = c
		cf = af
		aN = u
		aO = B
		aP = Q
		aQ = X
		aR = e
		aS = E
		goto l
	case 1:
	default:
		w = c
		t = af
		goto aP
	}
	hL = *(*int32)(unsafe.Add(a, uint32(u+4)))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hM
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = hL
	hN = *(*int32)(unsafe.Add(a, _consts[19]))
	aE = hN
	aF = d + 16
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1016(m, aE, 16801415, aF)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		g = aE
		h = aF
		i = u
		j = B
		k = Q
		l = X
		n = e
		o = E
		p = 9
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if t == 0 {
		ce = w
		cf = t
		aN = u
		aO = B
		aP = Q
		aQ = X
		aR = e
		aS = E
		goto l
	}
	dH = Q - (t+16)&-16
	m.G0 = dH
	hS = *(*int32)(unsafe.Add(a, uint32(u+28)))
	hT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	H = dH
	aG = hT
	R = hS
	goto aR
aS:
	m.StepsLeft = b - 1
	hV = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, aG, H, u)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		g = w
		h = t
		i = u
		j = B
		k = H
		l = aG
		n = R
		o = E
		p = 10
		goto a
	}
	dI = hV
	goto aT
aU:
	aH = dI
	goto aV
aW:
	m.StepsLeft = b - 1
	hZ = Fn637(m, H, aH, u)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		g = w
		h = t
		i = u
		j = B
		k = H
		l = aH
		n = R
		o = E
		p = 11
		goto a
	}
	ag = hZ
	goto aX
aY:
	if t != ag {
		dS = w
		dT = t
		aV = u
		cg = B
		ch = H
		ci = ag
		cj = R
		ck = E
		goto bj
	}
	aI = t + B
	goto aZ
a0:
	m.StepsLeft = b - 1
	h3 = Fn3980(m, w, aI)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		g = w
		h = t
		i = aI
		j = B
		k = H
		l = ag
		n = R
		o = E
		p = 12
		goto a
	}
	dJ = h3
	goto a1
a2:
	dK = w + 12
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if dL&8192 != 0 {
		goto cR
	}
	dM = dK
cS:
	bY = E & 3145728
	if t != 0 {
		goto cT
	}
	dN = dL
cU:
	if bY != 3145728 {
		goto cV
	}
	bZ = 0
cW:
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if 127 < uint32(h8) {
		goto cX
	}
	dO = bZ
cY:
	if bY == 1048576 {
		goto cZ
	}
	dP = bZ
c0:
	*(*int32)(unsafe.Add(a, uint32(w))) = dN&-3145729 | dP
	Y = w
	goto c
cR:
	h6 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = h6
	goto cS
cT:
	if t != 0 {
		goto c1
	}
c2:
	h7 = *(*int32)(unsafe.Add(a, uint32(w)))
	dN = h7
	goto cU
c1:
	base.MemoryCopy(m, B+dM, H, t)
	goto c2
cV:
	bZ = bY
	goto cW
cX:
	dO = 2097152
	goto cY
cZ:
	dP = dO
	goto c0
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b0 >> 1
	ia = *(*int32)(unsafe.Add(a, _consts[19]))
	aJ = ia
	aK = d - -64
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1016(m, aJ, 16846998, aK)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		g = aJ
		h = aK
		i = b1
		j = b2
		k = b3
		l = b4
		n = b5
		o = b6
		p = 13
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b7
	ig = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = ig
	aM = d + 48
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1016(m, aL, 16846952, aM)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		g = aL
		h = aM
		i = b8
		j = b9
		k = ca
		l = cb
		n = cc
		o = cd
		p = 14
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	il = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = il
	im = *(*int32)(unsafe.Add(a, _consts[19]))
	aT = im
	aU = d + 32
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1016(m, aT, 16846952, aU)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		g = aT
		h = aU
		i = aN
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = 15
		goto a
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ir = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ir
	is = *(*int32)(unsafe.Add(a, _consts[19]))
	aW = is
	cl = dU
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1016(m, aW, 16801415, d)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = aW
		h = cl
		i = aV
		j = cg
		k = ch
		l = ci
		n = cj
		o = ck
		p = 16
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ix = *(*int32)(unsafe.Add(a, _consts[14]))
	a4 = ix
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1016(m, a4, 16832968, 0)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		g = a4
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		n = a2
		o = a3
		p = 17
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	bb = cn
	goto bv
bw:
	dV = 1
	m.StepsLeft = b - 1
	iD = Fn4018(m, ah, bb, dV, 0)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == dV {
		g = ah
		h = bb
		i = a5
		j = a6
		k = a7
		l = a8
		n = a9
		o = ba
		p = 18
		goto a
	}
	goto bx
bz:
	if cp != 0 {
		goto c3
	}
	d1 = 0
c4:
	if d1 != 0 {
		Y = I
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	cr = cq & -3145729
	iG = int32(*(*int8)(unsafe.Add(a, uint32(d)+79)))
	if 0 <= iG {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cr | 2097152
	if cq&532676608 != 8388608 {
		Y = I
		goto c
	}
	d2 = cr
	d3 = cq
	goto bA
c3:
	d1 = base.B2i32(co != 1048576)
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(I))) = cr | 1048576
	Y = I
	goto c
bB:
	m.StepsLeft = b - 1
	iI = Fn626(m, I, 0)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		g = I
		h = d2
		i = d3
		j = dX
		k = cp
		l = dY
		n = dZ
		o = d0
		p = 19
		goto a
	}
	goto bC
bD:
	m.G0 = d + 80
	m.StepsLeft = b
	return Y
}
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fs, ft, fu, fv, fw, A, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, E, J, c, c7, aO, Y, aP, r, c8, s, t, F int32
	var u, fK, fL, fM, fN, fO, fP, fQ, d, fR, fS, c9, fT, ao, B, fU int32
	var da, fV, db, dc, fW, fX, fY, fZ, f0, f1, f2, dd, f3, f4, f5, f6 int32
	var f7, f8, f9, de, ga, gb, aQ, gc, df, b3, gd, dg, ge, gf, ap, gg int32
	var dh, gh, gi, gj, gk, gl, gm, di, gn, gp, gq, gr, gs, dj, gt, aR int32
	var gu, gv, aS, gw, dk, b4, b5, gx, gy, dl, gz, Z, gA, dm, dn, do int32
	var b6, gB, dp, b7, gC, b8, aa, gD, b9, gE, gF, gG, ca, aT, dq, dr int32
	var aU, cb, aq, gH, gI, gJ, aV, gK, ds, aW, cc, cd, gL, gM, dt, du int32
	var aX, ar, aY, aZ, as, at, gN, dv, a0, ce, cf, cg, ch, ci, gO, dw int32
	var gP, gQ, dx, cj, K, ab, R, a1, gR, a2, gS, au, a3, gT, gU, gV int32
	var dy, gW, gX, dz, a4, H, ac, gY, gZ, g0, g1, dA, v, g2, a5, g3 int32
	var a6, g4, g5, g6, g7, dB, av, g8, ck, g9, dC, ha, dD, w, a7, cl int32
	var a8, S, hb, dE, T, a9, hc, dF, dG, dH, cm, cn, hd, he, hf, co int32
	var hg, ba, dI, hh, bb, hi, dJ, dK, dL, dM, dN, dO, x, dP, y, C int32
	var hj, dQ, I, bc, hk, bd, hl, hm, be, dR, cp, cq, hn, cr, ho, hp int32
	var hq, hr, hs, ht, hu, ad, hv, hw, hx, hy, hz, hA, hB, bf, hC, dS int32
	var dT, cs, dU, hD, hE, dV, dW, hF, dX, hG, hH, hI, dY, hJ, hK, hL int32
	var hM, ct, hN, hO, hP, hQ, hR, dZ, hS, hT, hU, hV, hW, hX, U, V int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, aw, h6, h7, h8, h9, ia, ib, ic int32
	var d0, id, d1, ie, cu, ig, d2, d3, ih, ii, ij, ik, il, im, in, d4 int32
	var io, ip, iq, ir, is, it, iu, cv, iv, iw, ix, iy, iz, iA, iB, W int32
	var iC, iD, iE, iF, iG, iH, iI, cw, iJ, cx, iK, cy, d5, d6, d7, iL int32
	var iM, d8, iN, iO, iP, d9, iQ, iR, ea, iS, iT, iU, iV, iW, eb, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, ec, z, ed, i5, cz, i6, i7, ee, i8 int32
	var i9, ja, ef, jb, L, cA, ae, ax, af, jc, eg, eh, bg, bh, jd, ei int32
	var je, jf, jg, ej, bi, jh, cB, ek, ji, jj, cC, el, jk, em, en, cD int32
	var bj, jl, eo, jm, jn, bk, jo, bl, jp, ay, jq, ep, N, az, aA, aB int32
	var O, P, jr, js, cE, aC, ag, jt, eq, er, bm, bn, ju, es, jv, jw int32
	var jx, et, bo, jy, cF, eu, jz, jA, cG, ev, jB, ew, ex, ey, bp, jC int32
	var cH, ez, jD, bq, br, bs, jE, cI, jF, jG, jH, jI, jJ, aD, jK, jL int32
	var jM, jN, cJ, ah, ai, eA, jO, jP, jQ, jR, jS, jT, jU, aE, jV, jW int32
	var eB, X, eC, jX, eD, eE, jY, jZ, bt, j0, eF, j1, j2, aF, j3, j4 int32
	var j5, aG, bu, j6, j7, eG, j8, aH, j9, cK, cL, cM, ka, kb, kc, eH int32
	var eI, eJ, kd, ke, kf, bv, bw, bx, by, kg, kh, ki, kj, kk, kl, aI int32
	var km, kn, ko, eK, kp, cN, kq, cO, bz, aj, ak, al, am, kr, ks, cP int32
	var kt, bA, cQ, ku, cR, eL, eM, kv, cS, kw, eN, kx, eO, eP, eQ, eR int32
	var aJ, an, bB, bC, ky, eS, kz, kA, kB, eT, bD, kC, cT, kD, kE, kF int32
	var kG, kH, eU, kI, kJ, Q, bE, kK, kL, kM, kN, kO, kP, kQ, aK, kR int32
	var cU, kS, cV, eV, eW, eX, kT, kU, eY, kV, kW, kX, eZ, kY, kZ, k0 int32
	var k1, k2, k3, k4, bF, k5, k6, k7, k8, k9, la, e0, lb, lc, ld, le int32
	var lf, lg, e1, lh, e2, e3, e4, cW, cX, bG, cY, li, bH, bI, cZ, aL int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, lj, lk, bR, ll, lm, ln, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, lo, lp, lq, lr, ls, lt, lu, e5 int32
	var lv, lw, aM, aN, lx, ly, lz, lA, lB, lC, lD, c0, lE, e6, lF, e7 int32
	var e8, lG, lH, c1, lI, b2, lJ, lK, c2, lL, lM, e9, lN, fa, lO, fb int32
	var fc, fd, lP, lQ, lR, lS, lT, lU, fe, lV, lW, lX, c3, lY, ff, lZ int32
	var l3, fg, fh, c4, fi, fj, fk, fl, fm, fn, fo, fp, l4, l5, c5, l6 int32
	var l7, l8, l9, e, f, g, h, i, j, k, l, n, o, p, q, ma int32
	var mb, mc, md, me, mf, D, mg, mh, mi int32
	var mj, fq, fr, c6 int64
	_, _, _ = kX, lm, l7
	G = 0
	fs = m.G1
	if fs == 2 {
		goto E
	}
	E = l0
	J = l1
	c = l2
	c7 = G
	aO = G
	Y = G
	aP = G
	r = G
	c8 = G
	s = G
	t = G
	F = G
	u = G
F:
	fK = m.G1
	if fK == 2 {
		goto G
	}
	d = G
H:
	fR = m.G1
	if fR == 0 {
		goto I
	}
	ao = c7
	B = c8
J:
	fU = m.G1
	if ao != 0 {
		goto K
	}
	da = 1
L:
	if da != 0 {
		goto M
	}
	dp = ao
	b7 = aO
N:
	gC = m.G1
	if gC == 0 {
		goto O
	}
	b8 = dp
	aa = aP
P:
	gD = m.G1
	if gD == 0 {
		goto Q
	}
	aU = b8
	cb = b7
	aq = Y
R:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
	aV = cb
T:
	gK = m.G1
	if gK == 0 {
		goto U
	}
	aW = aU
	cc = aV
	cd = aq
p:
	gL = m.G1
	if gL != 0 {
		goto V
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	dt = base.B2i32(aW == 1)
	du = gM
W:
	aX = J
	ar = aW
	aY = cc
	aZ = cd
	as = dt
	at = du
q:
	gN = m.G1
	if gN == 0 {
		goto X
	}
	dv = at
Y:
	a0 = dv
	ce = aX
	cf = ar
	cg = aY
	ch = aZ
	ci = as
Z:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 3) != 0 {
		goto aa
	}
ab:
	gQ = m.G1
	if gQ == 0 {
		goto ac
	}
	dx = a0
	cj = ce
	K = cf
	ab = cg
	R = ch
	a1 = ci
ad:
	gR = m.G1
	if gR != 0 {
		goto ae
	}
	a2 = base.B2i32(ab == 2)
af:
	gS = m.G1
	if gS == 0 {
		goto ag
	}
	au = a2
	a3 = cj
ah:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	dy = a3
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	a4 = dy
	H = ab
	ac = a1
al:
	gY = m.G1
	if gY == 0 {
		goto am
	}
an:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 5) != 0 {
		goto ao
	}
	dA = au
ap:
	v = dA
aq:
	g2 = m.G1
	if g2 != 0 {
		goto ar
	}
	a5 = H - 2
as:
	g3 = m.G1
	if g3 == 0 {
		goto at
	}
	a6 = a5
au:
	g4 = m.G1
	if g4|a6 != 0 {
		goto av
	}
	av = H >> 1
aw:
	g8 = m.G1
	if g8 == 0 {
		goto ax
	}
	w = a6
	a7 = K
	cl = av
	a8 = R
	S = ac
ay:
	hb = m.G1
	if hb == 0 {
		goto az
	}
	T = a7
	a9 = cl
aA:
	hc = m.G1
	if hc == 0 {
		goto aB
	}
	cn = a9
aC:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(d == 7) != 0 {
		goto aD
	}
	co = T
aE:
	hg = m.G1
	if hg == 0 {
		goto aF
	}
aG:
	ba = co
	dI = cn
aH:
	hh = m.G1
	if hh == 0 {
		goto aI
	}
	dK = dI
	dL = a8
	dM = S
	dN = F
aJ:
	dO = ba
	x = dK
	dP = dL
	y = dM
	C = dN
aK:
	hj = m.G1
	if hj == 0 {
		goto aL
	}
	I = dO
	bc = dP
aM:
	hk = m.G1
	if hk == 0 {
		goto aN
	}
	bd = bc
aO:
	hl = m.G1
	if hl == 0 {
		goto aP
	}
	cp = I
	cq = bd
aQ:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 8) != 0 {
		goto aR
	}
aS:
	U = cp
	V = cq
c:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(d == 9) != 0 {
		goto aT
	}
aU:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 10) != 0 {
		goto aV
	}
aW:
	i3 = m.G1
	if i3 == 0 {
		goto aX
	}
	ec = U
aY:
	z = ec
	ed = V
aZ:
	i5 = m.G1
	if i5 != 0 {
		goto a0
	}
	cz = z & 8192
a1:
	i6 = m.G1
	if i6 == 0 {
		goto a2
	}
	L = cz
	cA = r
	ae = s
	ax = t
	af = u
a3:
	jc = m.G1
	if jc == 0 {
		goto a4
	}
	bg = z
	bh = cA
a5:
	jd = m.G1
	if bh != 0 {
		goto a6
	}
	ei = 1
a7:
	if ei != 0 {
		goto a8
	}
	bi = bg
a9:
	jh = m.G1
	if jh == 0 {
		goto ba
	}
	em = bi
	en = bh
bb:
	cD = em
	bj = en
bc:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(d == 12) != 0 {
		goto bd
	}
	bk = cD
be:
	jo = m.G1
	if jo == 0 {
		goto bf
	}
	N = bk
	az = L
	aA = bj
	aB = ae
	O = ax
	P = af
d:
	jr = m.G1
	if jr == 0 {
		goto bg
	}
	cE = az
	aC = aA
	ag = aB
bh:
	jt = m.G1
	if jt == 0 {
		goto bi
	}
	bm = N
	bn = cE
bj:
	ju = m.G1
	if bn != 0 {
		goto bk
	}
	es = 1
bl:
	if es != 0 {
		goto bm
	}
	bo = bm
bn:
	jy = m.G1
	if jy == 0 {
		goto bo
	}
	ew = bo
	ex = bn
bp:
	ey = ew
	bp = ex
bq:
	jC = m.G1
	if jC == 0 {
		goto br
	}
	bq = ey
	br = bp
	bs = aC
bs:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 14) != 0 {
		goto bt
	}
	cN = bq
bu:
	kq = m.G1
	if kq == 0 {
		goto bv
	}
bw:
	cO = cN
	bz = br
	aj = bs
	ak = ag
	al = O
	am = P
r:
	kr = m.G1
	if kr == 0 {
		goto bx
	}
	bA = w
	cQ = cO
by:
	ku = m.G1
	if ku == 0 {
		goto bz
	}
	aJ = bA
	an = cQ
	bB = x
	bC = bz
bA:
	ky = m.G1
	if aJ != 0 {
		goto bB
	}
	eS = 1
bC:
	if eS != 0 {
		goto bD
	}
	bD = bB
bE:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(d == 16) != 0 {
		goto bF
	}
bG:
	lf = m.G1
	if lf == 0 {
		goto bH
	}
	e3 = aJ
	e4 = an
bI:
	cW = e3
	cX = e4
	bG = bD
	cY = bC
bJ:
	li = m.G1
	if li == 0 {
		goto bK
	}
	cZ = cW
	aL = cX
	bJ = bG
	bK = cY
	bL = y
	bM = aj
	bN = ak
	bO = al
	bP = C
	bQ = am
bL:
	lj = m.G1
	if lj == 0 {
		goto bM
	}
	bR = cZ
bN:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 17) != 0 {
		goto bO
	}
bP:
	bS = bR
	bT = aL
	bU = bJ
	bV = bK
	bW = bL
	bX = bM
	bY = bN
	bZ = bO
	b0 = bP
	b1 = bQ
s:
	lo = m.G1
	if lo|v == 0 {
		goto e
	}
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 18) != 0 {
		goto bQ
	}
	ff = v
bR:
	lZ = m.G1
	if lZ == 0 {
		goto bS
	}
	fg = ff
	fh = bS
	c4 = bT
	fi = bU
	fj = bV
	fk = bW
	fl = bX
	fm = bY
	fn = bZ
	fo = b0
	fp = b1
bT:
	l4 = m.G1
	if l4 == 0 {
		goto bU
	}
	c5 = fg
bV:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 19) != 0 {
		goto bW
	}
e:
	l9 = m.G1
	if l9 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 52
	fw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(A)))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	fD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	fE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	fF = *(*int32)(unsafe.Add(a, uint32(A)+36))
	fG = *(*int32)(unsafe.Add(a, uint32(A)+40))
	fH = *(*int32)(unsafe.Add(a, uint32(A)+44))
	fI = *(*int32)(unsafe.Add(a, uint32(A)+48))
	fJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	E = fx
	J = fJ
	c = fy
	c7 = fz
	aO = fB
	Y = fA
	aP = fC
	r = fD
	c8 = fE
	s = fF
	t = fG
	F = fH
	u = fI
	goto F
a:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = q
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = p
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 52
	m.StepsLeft = b
	return 0
G:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	d = fQ
	goto H
I:
	fS = m.G0
	c9 = fS - 16
	m.G0 = c9
	fT = *(*int32)(unsafe.Add(a, _consts[65]))
	ao = fT
	B = c9
	goto J
K:
	da = fU
	goto L
M:
	fV = m.G1
	db = 0
	if base.B2i32(fV == db)|base.B2i32(d == db) != 0 {
		goto bY
	}
	aR = ao
bZ:
	gu = m.G1
	if gu == 0 {
		goto b0
	}
	aS = aO
b1:
	gw = m.G1
	if aS != 0 {
		goto b2
	}
	dk = 1
b3:
	if dk != 0 {
		goto b4
	}
	do = aR
	b6 = aS
b5:
	gB = m.G1
	if gB == 0 {
		goto b6
	}
b7:
	dp = do
	b7 = b6
	goto N
bY:
	dc = 0
	fW = m.G1
	if fW == 2 {
		goto b8
	}
	dd = dc
b9:
	f3 = m.G1
	if f3 == 2 {
		goto ca
	}
	de = dc
cb:
	ga = m.G1
	if ga == 0 {
		goto cc
	}
	aQ = dd
cd:
	gc = m.G1
	if aQ != 0 {
		goto ce
	}
	df = 1
cf:
	if df != 0 {
		goto cg
	}
	dh = aQ
ch:
	gh = m.G1
	if gh == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gt = m.G1
	if gt == 1 {
		e = E
		f = J
		g = ao
		h = aO
		i = Y
		j = aP
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 0
		goto a
	}
	aR = dj
	goto bZ
b8:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	dd = f2
	goto b9
cj:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	di = 4
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + di
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = b3
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + di
	dj = 0
	goto t
ca:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	de = f9
	goto cb
cc:
	gb = *(*int32)(unsafe.Add(a, _consts[66]))
	aQ = gb
	goto cd
ce:
	df = gc
	goto cf
cg:
	b3 = aQ
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = m.G1
	dg = 0
	if base.B2i32(gd == dg)|base.B2i32(de == dg) != 0 {
		goto cl
	}
	ap = b3
cm:
	gg = m.G1
	if gg == 0 {
		goto cn
	}
co:
	dh = ap
	goto ch
cl:
	m.StepsLeft = b - 1
	ge = Fn4342(m, 16832606, 8)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto cj
	}
	ap = ge
	goto cm
cn:
	*(*int32)(unsafe.Add(a, _consts[66])) = ap
	if ap == 0 {
		b3 = ap
		goto ck
	}
	goto co
ci:
	dj = dh
	goto t
b0:
	*(*int32)(unsafe.Add(a, _consts[65])) = aR
	gv = *(*int32)(unsafe.Add(a, _consts[67]))
	aS = gv
	goto b1
b2:
	dk = gw
	goto b3
b4:
	b4 = aR
	b5 = aS
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 1) != 0 {
		goto cq
	}
	Z = b5
cr:
	gA = m.G1
	if gA == 0 {
		goto cs
	}
	dn = b4
ct:
	do = dn
	b6 = Z
	goto b5
cq:
	m.StepsLeft = b - 1
	gy = Fn4342(m, 16777700, 8)
	a = m.M
	b = m.StepsLeft
	dl = 1
	gz = m.G1
	if gz == dl {
		e = E
		f = J
		g = b4
		h = b5
		i = Y
		j = aP
		k = r
		l = s
		n = t
		o = F
		p = u
		q = dl
		goto a
	}
	Z = gy
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[67])) = Z
	dm = base.B2i32(Z == 0)
	if Z == 0 {
		b4 = dm
		b5 = Z
		goto cp
	}
	dn = dm
	goto ct
b6:
	*(*int32)(unsafe.Add(a, _consts[68])) = b6
	goto b7
O:
	b8 = base.B2i32(E <= 0)
	aa = 1
	goto P
Q:
	if b8 == 0 {
		goto cu
	}
	aT = 0
	dq = base.B2i32(E < aT)
	if E < aT {
		a0 = E
		ce = dq
		cf = aT
		cg = b7
		ch = Y
		ci = aa
		goto Z
	}
	dr = 2
	aX = dq
	ar = aT
	aY = dr
	aZ = Y
	as = aa
	at = dr
	goto q
cv:
	aU = gE
	cb = b9
	aq = ca
	goto R
cu:
	b9 = 2
	gE = *(*int32)(unsafe.Add(a, uint32(E<<(uint(b9)%32)+J-4)))
	gF = *(*int32)(unsafe.Add(a, _consts[13]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+8)))
	m.StepsLeft = b - 1
	ca = Fn4895(m, gG)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto cv
	}
	aW = E
	cc = b9
	cd = ca
	goto p
S:
	m.StepsLeft = b - 1
	gI = Fn1634(m, aU)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		e = E
		f = J
		g = aU
		h = cb
		i = aq
		j = aa
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 2
		goto a
	}
	aV = gI
	goto T
U:
	ds = E - 1
	if ds != 0 {
		aW = ds
		cc = aV
		cd = aq
		goto p
	}
	aX = J
	ar = 0
	aY = aV
	aZ = aq
	as = aa
	at = 2
	goto q
V:
	dt = aa
	du = E
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = at
	if as != 0 {
		dx = at
		cj = aX
		K = ar
		ab = aY
		R = aZ
		a1 = as
		goto ad
	}
	dv = ar
	goto Y
aa:
	dw = 1
	m.StepsLeft = b - 1
	Fn4903(m, a0, 0, dw)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == dw {
		e = a0
		f = ce
		g = cf
		h = cg
		i = ch
		j = ci
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 3
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	a2 = dx
	goto af
ag:
	if a2 != 0 {
		fg = a2
		fh = cj
		c4 = K
		fi = ab
		fj = R
		fk = a1
		fl = r
		fm = s
		fn = t
		fo = F
		fp = u
		goto bT
	}
	au = 0
	a3 = B + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	gU = Fn513(m, ab, 17865144, 2, a3)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = au
		f = a3
		g = K
		h = ab
		i = R
		j = a1
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 4
		goto a
	}
	dy = gU
	goto aj
ak:
	gX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a4 = dz - 2
	H = gX
	ac = dz
	goto al
am:
	switch a4 {
	case 0, 8:
		v = au
		goto aq
	default:
	}
	goto an
ao:
	m.StepsLeft = b - 1
	g0 = Fn608(m, ac)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = au
		f = a4
		g = K
		h = H
		i = R
		j = ac
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 5
		goto a
	}
	dA = g0
	goto ap
ar:
	a5 = a4
	goto as
at:
	switch a5 {
	case 0, 8:
		cZ = a5
		aL = K
		bJ = H
		bK = R
		bL = ac
		bM = r
		bN = s
		bO = t
		bP = F
		bQ = u
		goto bL
	default:
	}
	a6 = base.B2i32(H&1 == 0)
	goto au
av:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 6) != 0 {
		goto cw
	}
	dB = H
cx:
	av = dB
	goto aw
cw:
	m.StepsLeft = b - 1
	g6 = Fn2657(m, H)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		e = v
		f = a6
		g = K
		h = H
		i = R
		j = ac
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 6
		goto a
	}
	dB = g6
	goto cx
ax:
	ck = 63
	g9 = base.B2i32(ck < av)
	if ck < av {
		goto cy
	}
	dC = ck
cz:
	if v != 0 {
		goto cA
	}
	dD = 1
cB:
	w = dD
	a7 = base.B2i32(K == 1)
	cl = 0
	a8 = g9
	S = dC
	goto ay
cy:
	dC = av
	goto cz
cA:
	ha = *(*int32)(unsafe.Add(a, uint32(v+12)))
	dD = ha
	goto cB
az:
	if a7 != 0 {
		dE = *(*int32)(unsafe.Add(a, uint32(B)+12))
		T = dE
		a9 = base.B2i32(dE == 0)
		goto aA
	}
	dO = a7
	x = cl
	dP = a8
	y = S
	C = 0
	goto aK
aB:
	if a9 != 0 {
		cm = a9
		goto u
	}
	dF = T & 3
	if dF != 0 {
		cm = dF
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	dH = base.B2i32(dG&31 == 5)
	if dG&31 == 5 {
		ba = T
		dI = dH
		goto aH
	}
	cm = dH
u:
	cn = cm
	goto aC
aD:
	m.StepsLeft = b - 1
	he = Fn2845(m, T, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		e = v
		f = w
		g = T
		h = cn
		i = a8
		j = S
		k = r
		l = s
		n = t
		o = F
		p = u
		q = 7
		goto a
	}
	co = he
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = co
	goto aG
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	hi = base.B2i32(bb < S)
	if bb < S {
		goto cC
	}
	dJ = bb
cD:
	dK = bb
	dL = hi
	dM = dJ
	dN = base.B2i32(c != ba)
	goto aJ
cC:
	dJ = S
	goto cD
aL:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	I = dQ
	bc = base.B2i32(dQ&575488 == 0)
	goto aM
aN:
	if bc != 0 {
		z = I
		ed = bc
		goto aZ
	}
	bd = base.B2i32(I&49152 == 0)
	goto aO
aP:
	if bd != 0 {
		U = I
		V = bd
		goto c
	}
	hm = base.B2i32(c == 0)
	if c == 0 {
		U = I
		V = hm
		goto c
	}
	be = c & 3
	if be != 0 {
		U = I
		V = be
		goto c
	}
	dR = base.B2i32(I&31 != 5)
	if I&31 != 5 {
		U = dR
		V = be
		goto c
	}
	cp = dR
	cq = be
	goto aQ
aR:
	cr = 0
	ho = m.G1
	if ho == 2 {
		goto cE
	}
	ad = c
cF:
	hv = m.G1
	if hv == 2 {
		goto cG
	}
	bf = cr
cH:
	hC = m.G1
	if hC == 0 {
		goto cI
	}
	cs = cr
	dU = cr
cJ:
	hD = m.G1
	hE = m.G1
	if hE != 0 {
		goto cK
	}
	if dU != 0 {
		goto cL
	}
	dV = base.B2i32(cs != 32768)
cM:
	if dV != 0 {
		goto cN
	}
	dW = 1
cO:
	if dW != 0 {
		goto cP
	}
cQ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(bf == 1) != 0 {
		goto cR
	}
cS:
	hK = m.G1
	if hK == 0 {
		goto cT
	}
cL:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(bf == 2) != 0 {
		goto cU
	}
j:
	hX = m.G1
	if hX == 1 {
		e = v
		f = w
		g = cp
		h = x
		i = cq
		j = y
		k = r
		l = s
		n = t
		o = C
		p = u
		q = 8
		goto a
	}
	goto aS
cE:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	ad = hu
	goto cF
k:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ct
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	dZ = 4
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + dZ
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = ad
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + dZ
	goto j
cG:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bf = hB
	goto cH
cI:
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dS & -49153
	dT = dS & 49152
	cs = dT
	dU = base.B2i32(dT == 16384)
	goto cJ
cK:
	dV = cs
	goto cM
cN:
	dW = hD
	goto cO
cP:
	hF = m.G1
	dX = 0
	if base.B2i32(hF == dX)|base.B2i32(bf == dX) != 0 {
		goto cV
	}
cW:
	hH = m.G1
	if hH == 0 {
		goto j
	}
	goto cQ
cV:
	m.StepsLeft = b - 1
	Fn1122(m, ad)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		ct = 0
		goto k
	}
	goto cW
cR:
	m.StepsLeft = b - 1
	Fn1035(m, 16795906, 0)
	a = m.M
	b = m.StepsLeft
	dY = 1
	hJ = m.G1
	if hJ == dY {
		ct = dY
		goto k
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	m.StepsLeft = b - 1
	Fn1121(m, ad)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		ct = 2
		goto k
	}
	goto j
aT:
	hZ = m.G1
	if hZ == 2 {
		goto cX
	}
	aw = c
cY:
	h6 = m.G1
	if h6 == 2 {
		goto cZ
	}
	d0 = 0
c0:
	id = m.G1
	if id == 0 {
		goto c1
	}
	cu = aw
c2:
	ig = m.G1
	d2 = 0
	if base.B2i32(ig == d2)|base.B2i32(d0 == d2) != 0 {
		goto c3
	}
c4:
	ii = m.G1
	if ii == 0 {
		goto c5
	}
b:
	it = m.G1
	if it == 1 {
		e = v
		f = w
		g = U
		h = x
		i = V
		j = y
		k = r
		l = s
		n = t
		o = C
		p = u
		q = 9
		goto a
	}
	goto aU
cX:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	aw = h5
	goto cY
c6:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = d3
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	d4 = 4
	*(*int32)(unsafe.Add(a, uint32(il))) = in + d4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = cu
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + d4
	goto b
cZ:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	d0 = ic
	goto c0
c1:
	if aw == 0 {
		goto b
	}
	if aw&3 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if d1&31 == 27 {
		goto b
	}
	if d1&524288 == 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, _consts[43]))
	cu = ie
	goto c2
c3:
	d3 = 0
	m.StepsLeft = b - 1
	Fn1016(m, cu, 16859702, d3)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto c6
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	cv = 0
	iv = m.G1
	if iv == 2 {
		goto c7
	}
	W = c
c8:
	iC = m.G1
	if iC == 2 {
		goto c9
	}
	cw = cv
da:
	iJ = m.G1
	if iJ != 0 {
		goto db
	}
	cx = base.B2i32(W == 0)
dc:
	iK = m.G1
	if iK == 0 {
		goto dd
	}
	d6 = cx
	d7 = cv
de:
	iL = m.G1
	if iL == 0 {
		goto df
	}
dg:
	iM = m.G1
	d8 = 0
	if base.B2i32(iM == d8)|base.B2i32(cw == d8) != 0 {
		goto dh
	}
l:
	iO = m.G1
	if iO == 0 {
		goto v
	}
f:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(cw == 1) != 0 {
		goto di
	}
dj:
	iR = m.G1
	if iR == 0 {
		goto dk
	}
v:
	i2 = m.G1
	if i2 == 1 {
		e = v
		f = w
		g = U
		h = x
		i = V
		j = y
		k = r
		l = s
		n = t
		o = C
		p = u
		q = 10
		goto a
	}
	goto aW
c7:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	W = iB
	goto c8
w:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = ea
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	eb = 4
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + eb
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = W
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + eb
	goto v
c9:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cw = iI
	goto da
db:
	cx = cv
	goto dc
dd:
	if cx != 0 {
		goto f
	}
	if W&3 != 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	d5 = cy & 31
	if d5 == 27 {
		goto f
	}
	if cy&2048 != 0 {
		goto f
	}
	d6 = cy
	d7 = base.B2i32(d5 != 5)
	goto de
df:
	if d7 != 0 {
		goto l
	}
	if d6&49152 == 0 {
		goto l
	}
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn4019(m, W)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		ea = 0
		goto w
	}
	goto l
di:
	m.StepsLeft = b - 1
	Fn1119(m, W)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	iQ = m.G1
	if iQ == d9 {
		ea = d9
		goto w
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = i4
	goto aY
a0:
	cz = ed
	goto a1
a2:
	if cz != 0 {
		goto dl
	}
	ef = c + 12
dm:
	jb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	L = w + y
	cA = 1
	ae = ef
	ax = jb
	af = base.B2i32(uint32(z&532676608) < 12582912)
	goto a3
dl:
	i7 = base.B2i32(c == 0)
	if c == 0 {
		N = z
		az = i7
		aA = r
		aB = s
		O = t
		P = u
		goto d
	}
	ee = c & 3
	if ee != 0 {
		N = z
		az = ee
		aA = r
		aB = s
		O = t
		P = u
		goto d
	}
	i8 = base.B2i32(z&31 == 27)
	if z&31 == 27 {
		N = z
		az = i8
		aA = r
		aB = s
		O = t
		P = u
		goto d
	}
	i9 = base.B2i32(z&1073745920 == 0)
	if z&1073745920 == 0 {
		N = z
		az = i9
		aA = r
		aB = s
		O = t
		P = u
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ef = ja
	goto dm
a4:
	if af != 0 {
		cD = z
		bj = cA
		goto bc
	}
	eg = 127
	eh = int32(uint32(z)>>22) & eg
	bg = eh
	bh = base.B2i32(eh != eg)
	goto a5
a6:
	ei = jd
	goto a7
a8:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(d == 11) != 0 {
		goto dn
	}
	ej = bg
do:
	bi = ej
	goto a9
dn:
	m.StepsLeft = b - 1
	jf = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		e = v
		f = w
		g = bg
		h = x
		i = L
		j = y
		k = bh
		l = ae
		n = ax
		o = C
		p = af
		q = 11
		goto a
	}
	ej = jf
	goto do
ba:
	cB = 0
	if bi < cB {
		cC = cB
		goto x
	}
	ek = bi & 16777215
	ji = *(*int32)(unsafe.Add(a, _consts[23]))
	if ji <= ek {
		cC = cB
		goto x
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ek*12)+uint32(_consts[24])))
	cC = jj
x:
	el = cC + 12
	jk = *(*int32)(unsafe.Add(a, uint32(el)))
	em = el
	en = jk
	goto bb
bd:
	eo = 1
	m.StepsLeft = b - 1
	jm = Fn1544(m, L, eo)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == eo {
		e = v
		f = w
		g = cD
		h = x
		i = L
		j = y
		k = bj
		l = ae
		n = ax
		o = C
		p = af
		q = 12
		goto a
	}
	bk = jm
	goto be
bf:
	bl = bj + ax
	jp = base.B2i32(uint32(bl) < uint32(L))
	if uint32(bl) < uint32(L) {
		goto dp
	}
	ay = L
dq:
	if ay == 0 {
		goto y
	}
	if ay == 0 {
		goto y
	}
	base.MemoryCopy(m, bk, ae, ay)
y:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bk
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	ep = jq & -1073745921
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	cO = ep
	bz = ay
	aj = bl
	ak = ae
	al = jp
	am = af
	goto r
dp:
	ay = bl
	goto dq
bg:
	js = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cE = 1
	aC = js
	ag = base.B2i32(uint32(N&532676608) < 12582912)
	goto bh
bi:
	if ag != 0 {
		ey = N
		bp = cE
		goto bq
	}
	eq = 127
	er = int32(uint32(N)>>22) & eq
	bm = er
	bn = base.B2i32(er != eq)
	goto bj
bk:
	es = ju
	goto bl
bm:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(d == 13) != 0 {
		goto dr
	}
	et = bm
ds:
	bo = et
	goto bn
dr:
	m.StepsLeft = b - 1
	jw = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		e = v
		f = w
		g = bm
		h = x
		i = bn
		j = y
		k = aC
		l = ag
		n = O
		o = C
		p = P
		q = 13
		goto a
	}
	et = jw
	goto ds
bo:
	cF = 0
	if bo < cF {
		cG = cF
		goto z
	}
	eu = bo & 16777215
	jz = *(*int32)(unsafe.Add(a, _consts[23]))
	if jz <= eu {
		cG = cF
		goto z
	}
	jA = *(*int32)(unsafe.Add(a, uint32(eu*12)+uint32(_consts[24])))
	cG = jA
z:
	ev = cG + 12
	jB = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = ev
	ex = jB
	goto bp
br:
	cH = w + y
	if cH == bp+aC {
		cO = cH
		bz = bp
		aj = aC
		ak = ag
		al = O
		am = P
		goto r
	}
	ez = c + 12
	jD = *(*int32)(unsafe.Add(a, uint32(ez)))
	bq = cH
	br = ez
	bs = jD
	goto bs
bt:
	cI = 0
	jF = m.G1
	if jF == 2 {
		goto dt
	}
	cJ = bs
	ah = bq
	ai = 1
	eA = cI
	fq = 0
du:
	jO = m.G1
	if jO == 2 {
		goto dv
	}
	aE = cI
dw:
	jV = m.G1
	if jV == 0 {
		goto dx
	}
	X = eA
	eC = cI
	c6 = fq
dy:
	jX = m.G1
	if jX == 0 {
		goto dz
	}
	bt = cJ
dA:
	j0 = m.G1
	eF = 0
	if base.B2i32(j0 == eF)|base.B2i32(aE == eF) != 0 {
		goto dB
	}
dC:
	j2 = m.G1
	if j2 == 0 {
		goto dD
	}
	aF = bt
dE:
	j3 = m.G1
	if j3 == 0 {
		goto dF
	}
	aG = ah
	bu = ai
dG:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(aE == 1) != 0 {
		goto dH
	}
	aH = bu
dI:
	j9 = m.G1
	if j9 == 0 {
		goto dJ
	}
	cK = aF
	cL = aG
	cM = aH
dK:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(aE == 2) != 0 {
		goto dL
	}
dM:
	kc = m.G1
	if kc == 0 {
		goto dN
	}
	eH = cK
	eI = cL
	eJ = cM
dO:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(aE == 3) != 0 {
		goto dP
	}
dQ:
	kf = m.G1
	if kf == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	kp = m.G1
	if kp == 1 {
		e = v
		f = w
		g = bq
		h = x
		i = br
		j = y
		k = bs
		l = ag
		n = O
		o = C
		p = P
		q = 14
		goto a
	}
	cN = eK
	goto bu
dt:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 24
	jJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(aD)))
	jL = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	mj = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cJ = jK
	ah = jN
	ai = jL
	eA = jM
	fq = mj
	goto du
g:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = by
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bv
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = c6
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 24
	eK = 0
	goto A
dv:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	aE = jU
	goto dw
dx:
	jW = m.G0
	eB = jW - 16
	m.G0 = eB
	fr = base.I64_extend_i32_u(ah) * base.I64_extend_i32_u(ai)
	X = eB
	eC = base.B2i32(int64(uint64(fr)>>32) == 0)
	c6 = fr
	goto dy
dz:
	if eC != 0 {
		aF = cJ
		goto dE
	}
	eD = *(*int32)(unsafe.Add(a, _consts[14]))
	eE = *(*int32)(unsafe.Add(a, _consts[12]))
	if eE != 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(X))) = ah
	bt = eD
	goto dA
dS:
	jY = *(*int32)(unsafe.Add(a, uint32(eE+552)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY+12))))
	if jZ&32 != 0 {
		cK = eD
		cL = ah
		cM = ai
		goto dK
	}
	goto dT
dB:
	m.StepsLeft = b - 1
	Fn1433(m, bt, 16781206, X)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		bv = bt
		bw = ah
		bx = ai
		by = 0
		goto g
	}
	goto dC
dD:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	j4 = *(*int32)(unsafe.Add(a, _consts[12]))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4+552)))
	aG = j5
	bu = base.I32_wrap_i64(c6)
	goto dG
dH:
	m.StepsLeft = b - 1
	j7 = Fn1473(m, aG, aF, bu)
	a = m.M
	b = m.StepsLeft
	eG = 1
	j8 = m.G1
	if j8 == eG {
		bv = aF
		bw = aG
		bx = bu
		by = eG
		goto g
	}
	aH = j7
	goto dI
dJ:
	if aH == 0 {
		eH = aF
		eI = aG
		eJ = aH
		goto dO
	}
	m.G0 = X + 16
	eK = aH
	goto A
dL:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		bv = cK
		bw = cL
		bx = cM
		by = 2
		goto g
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		bv = eH
		bw = eI
		bx = eJ
		by = 3
		goto g
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(br))) = cN
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = x
	ks = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cP = x + ks
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(kt)
	if w < 2 {
		goto B
	}
	if w == 0 {
		goto B
	}
	base.MemoryFill(m, cP, int32(0), w)
B:
	bA = base.B2i32(C == 0)
	cQ = cP
	goto by
bz:
	if bA != 0 {
		cW = bA
		cX = cQ
		bG = x
		cY = bz
		goto bJ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eL = cR + 12
	eM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eM&8192 != 0 {
		goto dU
	}
	cS = eL
dV:
	if x != 0 {
		goto dW
	}
	eO = cR
	eP = eM
dX:
	eQ = 127
	eR = int32(uint32(eP)>>22) & eQ
	aJ = base.B2i32(eR != eQ)
	an = eO
	bB = eR
	bC = cS
	goto bA
dU:
	kv = *(*int32)(unsafe.Add(a, uint32(eL)))
	cS = kv
	goto dV
dW:
	if x != 0 {
		goto dY
	}
dZ:
	eN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = eN
	eP = kx
	goto dX
dY:
	kw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	base.MemoryCopy(m, kw, cS, x)
	goto dZ
bB:
	eS = ky
	goto bC
bD:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(d == 15) != 0 {
		goto d0
	}
	eT = bB
d1:
	bD = eT
	goto bE
d0:
	m.StepsLeft = b - 1
	kA = Fn604(m, an)
	a = m.M
	b = m.StepsLeft
	kB = m.G1
	if kB == 1 {
		e = v
		f = aJ
		g = an
		h = bB
		i = bC
		j = y
		k = aj
		l = ak
		n = al
		o = C
		p = am
		q = 15
		goto a
	}
	eT = kA
	goto d1
bF:
	cT = 0
	kD = m.G1
	if kD == 2 {
		goto d2
	}
	Q = c
	bE = bD
d3:
	kK = m.G1
	if kK == 2 {
		goto d4
	}
	aK = cT
d5:
	kR = m.G1
	if kR != 0 {
		goto d6
	}
	cU = base.B2i32(Q == 0)
d7:
	kS = m.G1
	if kS == 0 {
		goto d8
	}
	eW = cU
	eX = cT
d9:
	kT = m.G1
	if kT == 0 {
		goto ea
	}
eb:
	kU = m.G1
	eY = 0
	if base.B2i32(kU == eY)|base.B2i32(aK == eY) != 0 {
		goto ec
	}
m:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(aK == 1) != 0 {
		goto ed
	}
ee:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(aK == 2) != 0 {
		goto ef
	}
eg:
	k1 = m.G1
	if k1 == 0 {
		goto C
	}
h:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(aK == 3) != 0 {
		goto eh
	}
ei:
	k4 = m.G1
	if k4 == 0 {
		goto ej
	}
C:
	le = m.G1
	if le == 1 {
		e = v
		f = aJ
		g = an
		h = bD
		i = bC
		j = y
		k = aj
		l = ak
		n = al
		o = C
		p = am
		q = 16
		goto a
	}
	goto bG
d2:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 8
	kH = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(eU)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	Q = kI
	bE = kJ
	goto d3
i:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = bF
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = Q
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = bE
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 8
	goto C
d4:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	aK = kQ
	goto d5
d6:
	cU = cT
	goto d7
d8:
	if cU != 0 {
		goto h
	}
	if Q&3 != 0 {
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	eV = cV & 31
	if eV == 27 {
		goto h
	}
	if cV&2048 != 0 {
		goto h
	}
	eW = cV
	eX = base.B2i32(eV != 5)
	goto d9
ea:
	if eX != 0 {
		goto m
	}
	if eW&49152 == 0 {
		goto m
	}
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn4019(m, Q)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == 1 {
		bF = 0
		goto i
	}
	goto m
ed:
	m.StepsLeft = b - 1
	kX = Fn620(m, bE)
	a = m.M
	b = m.StepsLeft
	eZ = 1
	kY = m.G1
	if kY == eZ {
		bF = eZ
		goto i
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn625(m, Q, bE)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		bF = 2
		goto i
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn1119(m, Q)
	a = m.M
	b = m.StepsLeft
	k3 = m.G1
	if k3 == 1 {
		bF = 3
		goto i
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	lg = *(*int32)(unsafe.Add(a, uint32(an)))
	e1 = lg & 3145728
	lh = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = e1 | lh&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	e3 = e2
	e4 = e1
	goto bI
bK:
	if c == 0 {
		bI = bG
		goto n
	}
	if c&3 != 0 {
		bI = bG
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH&31 == 27 {
		bI = bH
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH | 8192
	bI = bH
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = y
	bS = cW
	bT = cX
	bU = bI
	bV = cY
	bW = y
	bX = aj
	bY = ak
	bZ = al
	b0 = C
	b1 = am
	goto s
bM:
	if aL != 1 {
		bS = cZ
		bT = aL
		bU = bJ
		bV = bK
		bW = bL
		bX = bM
		bY = bN
		bZ = bO
		b0 = bP
		b1 = bQ
		goto s
	}
	lk = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bR = lk
	goto bN
bO:
	m.StepsLeft = b - 1
	lm = Fn4098(m, c, bR)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		e = v
		f = bR
		g = aL
		h = bJ
		i = bK
		j = bL
		k = bM
		l = bN
		n = bO
		o = bP
		p = bQ
		q = 17
		goto a
	}
	goto bP
bQ:
	lq = m.G1
	if lq == 2 {
		goto ek
	}
	aM = c
	aN = v
el:
	lx = m.G1
	if lx == 2 {
		goto em
	}
	c0 = 0
en:
	lE = m.G1
	if aN != 0 {
		goto eo
	}
	e6 = 1
ep:
	if e6 != 0 {
		goto eq
	}
	b2 = aM
er:
	lJ = m.G1
	if lJ == 0 {
		goto es
	}
	c2 = aN
et:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(c0 == 1) != 0 {
		goto eu
	}
	fa = b2
ev:
	lO = m.G1
	if lO == 0 {
		goto ew
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	lY = m.G1
	if lY == 1 {
		e = v
		f = bS
		g = bT
		h = bU
		i = bV
		j = bW
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = 18
		goto a
	}
	ff = c3
	goto bR
ek:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 8
	lu = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(lu)))
	lv = *(*int32)(unsafe.Add(a, uint32(e5)))
	lw = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	aM = lv
	aN = lw
	goto el
D:
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = fd
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + 4
	lU = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fb
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = fc
	lV = m.G2
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = lX + 8
	c3 = 0
	goto o
em:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	c0 = lD
	goto en
eo:
	e6 = lE
	goto ep
eq:
	lF = m.G1
	e7 = 0
	if base.B2i32(lF == e7)|base.B2i32(c0 == e7) != 0 {
		goto ex
	}
	c1 = aM
ey:
	lI = m.G1
	if lI == 0 {
		goto ez
	}
	b2 = c1
	goto er
ex:
	e8 = 0
	m.StepsLeft = b - 1
	lG = Fn626(m, aM, e8)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		fb = aM
		fc = aN
		fd = e8
		goto D
	}
	c1 = lG
	goto ey
ez:
	c3 = c1
	goto o
es:
	lK = *(*int32)(unsafe.Add(a, uint32(aN+68)))
	c2 = lK & 16777215
	goto et
eu:
	m.StepsLeft = b - 1
	lM = Fn626(m, b2, c2)
	a = m.M
	b = m.StepsLeft
	e9 = 1
	lN = m.G1
	if lN == e9 {
		fb = b2
		fc = c2
		fd = e9
		goto D
	}
	fa = lM
	goto ev
ew:
	c3 = fa
	goto o
bS:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l3 & -3145729
	goto e
bU:
	if c4 != 1 {
		goto e
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c5 = l5
	goto bV
bW:
	m.StepsLeft = b - 1
	l7 = Fn4098(m, c, c5)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		e = c5
		f = fh
		g = c4
		h = fi
		i = fj
		j = fk
		k = fl
		l = fm
		n = fn
		o = fo
		p = fp
		q = 19
		goto a
	}
	goto e
bX:
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn4667(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, dF, dG, dH, dI, dJ, C, dK, dL, dM, dN, dO, c, U, bz, aM int32
	var bA, dP, dQ, dR, dS, dT, dU, dV, d, dW, dX, bB, V, j, dY, W int32
	var dZ, bC, bD, X, Y, l, d0, bE, Z, aa, d1, bF, bG, aN, bH, bI int32
	var aO, D, d2, bJ, aP, d3, d4, d5, d6, d7, aQ, d8, d9, ea, E, bK int32
	var bL, eb, ec, ed, ee, ef, eg, eh, aR, ei, ej, ek, ab, aS, el, bM int32
	var em, en, n, eo, ep, eq, bN, er, es, bO, bP, aT, bQ, et, bR, bS int32
	var bT, bU, eu, ev, ew, ex, ey, ez, aU, eA, eB, eC, bV, eD, aV, eE int32
	var r, bW, eF, ac, eG, bX, bY, bZ, ad, eH, eI, b0, eJ, aW, eK, w int32
	var ae, eL, af, eM, b1, eN, eO, b2, e, ag, eP, b3, eQ, aX, eR, b4 int32
	var b5, aY, b6, b7, ah, eS, b8, b9, ca, ai, eT, eU, eV, aZ, eW, x int32
	var F, eX, eY, cb, eZ, e0, cc, t, a0, G, e1, aj, e2, e3, e4, e5 int32
	var cd, H, e6, ce, ak, cf, cg, I, ch, al, a1, e7, am, ci, y, e8 int32
	var an, e9, cj, o, a2, fa, ck, cl, a3, cm, cn, ao, fb, co, cp, cq int32
	var ap, fc, fd, fe, a4, ff, z, aq, fg, ar, fh, cr, fi, fj, cs, u int32
	var a5, as, fk, at, fl, fm, fn, fo, ct, J, fp, cu, au, cv, cw, cx int32
	var a6, a7, cy, cz, cA, fq, a8, cB, cC, cD, K, cE, cF, fr, cG, a9 int32
	var av, cH, cI, cJ, cK, cL, ba, bb, aw, fs, cM, cN, bc, bd, be, ft int32
	var cO, cP, cQ, bf, cR, fu, cS, cT, L, fv, cU, p, bg, fw, cV, cW int32
	var bh, cX, cY, ax, fx, cZ, c0, c1, ay, fy, fz, fA, bi, fB, A, az int32
	var fC, aA, fD, c2, fE, fF, c3, v, bj, aB, fG, aC, fH, fI, fJ, fK int32
	var c4, N, fL, c5, aD, c6, c7, c8, bk, c9, bl, bm, O, fM, da, aE int32
	var aF, fN, db, dc, bn, dd, de, bo, P, fO, bp, fP, fQ, fR, fS, fT int32
	var bq, fU, fV, fW, Q, df, dg, fX, fY, fZ, f0, f1, f2, f3, br, f4 int32
	var f5, f6, aG, bs, f7, dh, f8, f9, q, ga, gb, gc, di, gd, ge, dj int32
	var dk, bt, dl, gf, dm, dn, do, dp, gg, gh, gi, gj, gk, gl, bu, gm int32
	var gn, gp, dq, gq, bv, gr, s, dr, gs, aH, gt, ds, dt, du, aI, gu int32
	var gv, gw, bw, gx, B, aJ, gy, aK, gz, dv, gA, gB, dw, R, aL, gC int32
	var gD, k, dx, gE, gF, dy, dz, dA, bx, gG, gH, dB, dC, dD, by, dE int32
	var gI, gJ, f, g, h, i, gK, gL, gM, gN, gO, gP, S, gQ, gR, gS int32
	T = 0
	dF = m.G1
	if dF == 2 {
		goto x
	}
	c = l0
	U = l1
	bz = T
	aM = T
	bA = T
y:
	dP = m.G1
	if dP == 2 {
		goto z
	}
	d = T
A:
	dW = m.G1
	if dW == 0 {
		goto B
	}
	V = bz
	j = bA
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	W = U
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	X = W
	Y = V
	l = aM
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	Z = X
	aa = Y
I:
	d1 = m.G1
	if d1 == 0 {
		goto J
	}
	aO = Z
	D = aa
K:
	d2 = m.G1
	bJ = 0
	if base.B2i32(d2 == bJ)|base.B2i32(d == bJ) != 0 {
		goto L
	}
	aV = aO
M:
	eE = m.G1
	if eE == 0 {
		e = aV
		ag = D
		goto c
	}
	r = aV
	bW = D
N:
	eF = m.G1
	if eF != 0 {
		goto O
	}
	ac = base.B2i32(r == 0)
P:
	eG = m.G1
	if eG == 0 {
		goto Q
	}
	ad = ac
R:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	aW = r
T:
	eK = m.G1
	if eK == 0 {
		e = aW
		ag = ad
		goto c
	}
	w = aW
	ae = ad
d:
	eL = m.G1
	if eL == 0 {
		goto U
	}
	af = ae
V:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 2) != 0 {
		goto W
	}
	b2 = w
X:
	e = b2
	ag = af
c:
	eP = m.G1
	if eP == 0 {
		goto Y
	}
	aX = ag
Z:
	eR = m.G1
	if eR == 0 {
		goto aa
	}
	ah = aX
ab:
	eS = m.G1
	if eS == 0 {
		goto ac
	}
	ai = ah
ad:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 3) != 0 {
		goto ae
	}
	aZ = e
af:
	eW = m.G1
	if eW == 0 {
		t = aZ
		a0 = ai
		G = l
		goto k
	}
	x = aZ
	F = ai
e:
	eX = m.G1
	if eX == 0 {
		goto ag
	}
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 4) != 0 {
		goto ai
	}
	cc = x
aj:
	t = cc
	a0 = F
	G = l
k:
	e1 = m.G1
	if e1 != 0 {
		goto ak
	}
	aj = base.B2i32(t&1 == 0)
al:
	e2 = m.G1
	if aj|e2 != 0 {
		goto am
	}
	H = t >> 1
an:
	e6 = m.G1
	if e6 == 0 {
		goto ao
	}
	am = H
	ci = aj
	y = G
ap:
	e8 = m.G1
	if e8 != 0 {
		goto aq
	}
	an = base.B2i32(am&253952 != 8192)
ar:
	e9 = m.G1
	if e9 == 0 {
		goto as
	}
	o = am
	a2 = an
at:
	fa = m.G1
	if fa == 0 {
		goto au
	}
	ao = a2
av:
	fb = m.G1
	if fb == 0 {
		goto aw
	}
	ap = ao
ax:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 6) != 0 {
		goto ay
	}
	a4 = o
az:
	ff = m.G1
	if ff == 0 {
		u = a4
		a5 = ap
		as = y
		goto l
	}
	z = a4
	aq = ap
f:
	fg = m.G1
	if fg == 0 {
		goto aA
	}
	ar = aq
aB:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
	cs = z
aD:
	u = cs
	a5 = ar
	as = y
l:
	fk = m.G1
	if fk != 0 {
		goto aE
	}
	at = base.B2i32(u&1 == 0)
aF:
	fl = m.G1
	if at|fl != 0 {
		goto aG
	}
	J = u >> 1
aH:
	fp = m.G1
	if fp == 0 {
		goto aI
	}
	K = J
	cE = at
	cF = as
aJ:
	fr = m.G1
	if fr != 0 {
		goto aK
	}
	cG = 253952
	a9 = (K+cG)&cG | K&-253953
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a9
	av = K & 511
	cH = base.B2i32(av == 0)
	if av == 0 {
		bc = av
		bd = a9
		be = cH
		goto m
	}
	cI = a9 & -512
	cJ = cI
	cK = cH
	cL = cI | (av - 1)
aL:
	ba = cJ
	bb = cK
	aw = cL
n:
	fs = m.G1
	if fs == 0 {
		goto aM
	}
	cN = ba
aN:
	bc = aw
	bd = cN
	be = bb
m:
	ft = m.G1
	if ft == 0 {
		goto aO
	}
	cS = bc
	cT = bd
	L = be
aP:
	fv = m.G1
	if fv == 0 {
		goto aQ
	}
	p = cS
	bg = cT
aR:
	fw = m.G1
	if fw == 0 {
		goto aS
	}
	ax = bg
aT:
	fx = m.G1
	if fx == 0 {
		goto aU
	}
	ay = ax
aV:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 9) != 0 {
		goto aW
	}
	bi = p
aX:
	fB = m.G1
	if fB == 0 {
		v = bi
		bj = ay
		aB = L
		goto o
	}
	A = bi
	az = ay
g:
	fC = m.G1
	if fC == 0 {
		goto aY
	}
	aA = az
aZ:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 10) != 0 {
		goto a0
	}
	c3 = A
a1:
	v = c3
	bj = aA
	aB = L
o:
	fG = m.G1
	if fG != 0 {
		goto a2
	}
	aC = base.B2i32(v&1 == 0)
a3:
	fH = m.G1
	if aC|fH != 0 {
		goto a4
	}
	N = v >> 1
a5:
	fL = m.G1
	if fL == 0 {
		goto a6
	}
	bl = N
	bm = aC
	O = aB
a7:
	fM = m.G1
	if fM == 0 {
		goto a8
	}
	aE = bl
	aF = bm
a9:
	fN = m.G1
	if fN == 0 {
		goto ba
	}
	bo = aE
	P = aF
bb:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(d == 12) != 0 {
		goto bc
	}
	bv = bo
bd:
	gr = m.G1
	if gr == 0 {
		R = bv
		aL = P
		goto h
	}
	s = bv
	dr = P
be:
	gs = m.G1
	if gs != 0 {
		goto bf
	}
	aH = base.B2i32(s == 0)
bg:
	gt = m.G1
	if gt == 0 {
		goto bh
	}
	aI = aH
bi:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(d == 13) != 0 {
		goto bj
	}
	bw = s
bk:
	gx = m.G1
	if gx == 0 {
		R = bw
		aL = aI
		goto h
	}
	B = bw
	aJ = aI
i:
	gy = m.G1
	if gy == 0 {
		goto bl
	}
	aK = aJ
bm:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 14) != 0 {
		goto bn
	}
	dw = B
bo:
	R = dw
	aL = aK
h:
	gC = m.G1
	if gC == 0 {
		goto bp
	}
	k = R
	dx = aL
bq:
	gE = m.G1
	if gE != 0 {
		goto br
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(k)>>9)&15+dx-1))))
	if gF == int32(uint32(k)>>13)&31 {
		goto bs
	}
	dz = (k - -8192)&253952 | k&-253953
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dz
	if k&511 == 0 {
		goto j
	}
	dA = (k+1)&511 | dz&-512
bt:
	bx = dA
p:
	gG = m.G1
	if gG == 0 {
		goto bu
	}
j:
	gH = m.G1
	if gH == 0 {
		goto bv
	}
b:
	gJ = m.G1
	if gJ == 0 {
		goto bw
	}
bx:
	m.StepsLeft = b
	return
x:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	dL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = dK
	U = dO
	bz = dL
	aM = dM
	bA = dN
	goto y
a:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = i
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 20
	m.StepsLeft = b
	return
z:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	d = dV
	goto A
B:
	dX = m.G0
	bB = dX - 80
	m.G0 = bB
	V = base.B2i32(U == 0)
	j = bB
	goto C
D:
	if V != 0 {
		goto b
	}
	W = base.B2i32(0 <= U)
	goto E
F:
	if W != 0 {
		cS = W
		cT = V
		L = aM
		goto aP
	}
	bC = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	X = bD
	Y = bC
	l = base.B2i32(bD&261632 != 8704)
	goto G
H:
	if l != 0 {
		am = X
		ci = Y
		y = l
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = X&-261633 | 260096
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bE
	aa = base.B2i32(bE&1 == 0)
	goto I
J:
	if aa != 0 {
		r = Z
		bW = aa
		goto N
	}
	bF = 1
	bG = Z >> (uint(bF) % 32)
	aN = bG - bF
	bH = base.B2i32(bG < -1073741823)
	if bH != 0 {
		aO = bH
		D = aN
		goto K
	}
	bI = 1
	e = aN<<(uint(bI)%32) | bI
	ag = aN
	goto c
L:
	aP = 0
	d3 = m.G1
	if d3 == 2 {
		goto by
	}
	E = D
	bK = aP
	bL = aP
bz:
	eb = m.G1
	if eb == 2 {
		goto bA
	}
	aR = aP
bB:
	ei = m.G1
	if ei == 0 {
		goto bC
	}
	ab = bK
	aS = bL
bD:
	el = m.G1
	bM = 0
	if base.B2i32(el == bM)|base.B2i32(aR == bM) != 0 {
		goto bE
	}
	n = ab
bF:
	eo = m.G1
	if eo == 0 {
		goto bG
	}
bH:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aR == 1) != 0 {
		goto bI
	}
bJ:
	es = m.G1
	if es == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eD = m.G1
	if eD == 1 {
		f = aO
		g = D
		h = l
		i = 0
		goto a
	}
	aV = bV
	goto M
by:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	E = d8
	bK = ea
	bL = d9
	goto bz
r:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bU
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	bV = 0
	goto q
bA:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aR = eh
	goto bB
bC:
	ej = *(*int32)(unsafe.Add(a, _consts[15]))
	ek = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = ek
	aS = ej
	goto bD
bE:
	m.StepsLeft = b - 1
	em = Fn1440(m, ab, aS, 10, 20)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bT = ab
		bU = 0
		goto r
	}
	n = em
	goto bF
bG:
	ep = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ep&-253953 | 57344
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4765(m, n)
	a = m.M
	b = m.StepsLeft
	bN = 1
	er = m.G1
	if er == bN {
		bT = n
		bU = bN
		goto r
	}
	goto bJ
bK:
	bO = E >> 31
	bP = bO ^ E - bO
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if aT&16384 != 0 {
		goto bL
	}
	et = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(et))) = bP
	bR = aT
	bS = 1
bM:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bS
	if E < 0 {
		goto bN
	}
bO:
	bV = n
	goto q
bL:
	bQ = aT&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	bR = bQ
	bS = bP
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(n))) = bR & -8193
	goto bO
O:
	ac = bW
	goto P
Q:
	if ac != 0 {
		w = r
		ae = ac
		goto d
	}
	bX = r & 2
	if bX != 0 {
		w = r
		ae = bX
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	bZ = base.B2i32(bY&31 != 10)
	if bY&31 != 10 {
		w = r
		ae = bZ
		goto d
	}
	ad = bZ
	goto R
S:
	m.StepsLeft = b - 1
	eI = Fn402(m, r, 3)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eJ = m.G1
	if eJ == b0 {
		f = r
		g = ad
		h = l
		i = b0
		goto a
	}
	aW = eI
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 3
	af = j + 16
	goto V
W:
	b1 = 1
	m.StepsLeft = b - 1
	eN = Fn5050(m, w, 45, b1, af)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == b1 {
		f = w
		g = af
		h = l
		i = 2
		goto a
	}
	b2 = eN
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	eQ = base.B2i32(b3&511 == 0)
	if b3&511 == 0 {
		bc = e
		bd = eQ
		be = l
		goto m
	}
	aX = base.B2i32(e&1 == 0)
	goto Z
aa:
	if aX != 0 {
		ah = base.B2i32(e == 0)
		goto ab
	}
	b4 = 1
	b5 = base.I32_rem_s(e>>(uint(b4)%32), int32(400))
	aY = b5 << (uint(b4) % 32)
	b6 = aY + 800
	if b5 < 0 {
		goto bP
	}
	b7 = aY
bQ:
	t = b7 | 1
	a0 = aY
	G = b6
	goto k
bP:
	b7 = b6
	goto bQ
ac:
	if ah != 0 {
		x = e
		F = ah
		goto e
	}
	b8 = e & 2
	if b8 != 0 {
		x = e
		F = b8
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = base.B2i32(b9&31 != 10)
	if b9&31 != 10 {
		x = e
		F = ca
		goto e
	}
	ai = ca
	goto ad
ae:
	m.StepsLeft = b - 1
	eU = Fn409(m, e, 801)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = e
		g = ai
		h = l
		i = 3
		goto a
	}
	aZ = eU
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(j))) = 801
	goto ah
ai:
	cb = 1
	m.StepsLeft = b - 1
	eZ = Fn5050(m, x, 37, cb, j)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == cb {
		f = x
		g = F
		h = l
		i = 4
		goto a
	}
	cc = eZ
	goto aj
ak:
	aj = a0
	goto al
am:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 5) != 0 {
		goto bR
	}
	cd = t
bS:
	H = cd
	goto an
bR:
	m.StepsLeft = b - 1
	e4 = Fn2657(m, t)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		f = t
		g = aj
		h = G
		i = 5
		goto a
	}
	cd = e4
	goto bS
ao:
	ce = 0
	if H < ce {
		goto bT
	}
	ak = H
bU:
	if ak&3 == 0 {
		goto bV
	}
	ch = G
bW:
	al = 365
	a1 = ch
s:
	e7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ba = al
	bb = a1
	aw = al | e7&-512
	goto n
bT:
	ak = ce - H
	goto bU
bV:
	cf = 366
	cg = 100
	I = base.I32_div_u_s(ak, cg)
	if I*cg != ak {
		al = cf
		a1 = I
		goto s
	}
	if I&3 == 0 {
		al = cf
		a1 = I
		goto s
	}
	ch = I
	goto bW
aq:
	an = ci
	goto ar
as:
	if an != 0 {
		K = am
		cE = an
		cF = y
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cj
	a2 = base.B2i32(cj&1 == 0)
	goto at
au:
	if a2 != 0 {
		ao = base.B2i32(o == 0)
		goto av
	}
	ck = 1
	cl = base.I32_rem_s(o>>(uint(ck)%32), int32(400))
	a3 = cl << (uint(ck) % 32)
	cm = a3 + 800
	if cl < 0 {
		goto bX
	}
	cn = a3
bY:
	u = cn | 1
	a5 = a3
	as = cm
	goto l
bX:
	cn = cm
	goto bY
aw:
	if ao != 0 {
		z = o
		aq = ao
		goto f
	}
	co = o & 2
	if co != 0 {
		z = o
		aq = co
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	cq = base.B2i32(cp&31 != 10)
	if cp&31 != 10 {
		z = o
		aq = cq
		goto f
	}
	ap = cq
	goto ax
ay:
	m.StepsLeft = b - 1
	fd = Fn409(m, o, 801)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = o
		g = ap
		h = y
		i = 6
		goto a
	}
	a4 = fd
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 801
	ar = j + 32
	goto aB
aC:
	cr = 1
	m.StepsLeft = b - 1
	fi = Fn5050(m, z, 37, cr, ar)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == cr {
		f = z
		g = ar
		h = y
		i = 7
		goto a
	}
	cs = fi
	goto aD
aE:
	at = a5
	goto aF
aG:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 8) != 0 {
		goto bZ
	}
	ct = u
b0:
	J = ct
	goto aH
bZ:
	m.StepsLeft = b - 1
	fn = Fn2657(m, u)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		f = u
		g = at
		h = as
		i = 8
		goto a
	}
	ct = fn
	goto b0
aI:
	cu = 0
	if J < cu {
		goto b1
	}
	au = J
b2:
	if au&3 == 0 {
		goto b3
	}
b4:
	a6 = 17210852
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cy = 7680
	cz = a7 + cy
	cA = 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cz)>>9)&15+a6-cA))))
	a8 = fq&31<<13 | (cz&cy | a7&-261633)
	cB = a7 & 511
	cC = a8&-512 | (cB - cA)
	if cB != 0 {
		goto b5
	}
	cD = a8
b6:
	ba = a8
	bb = cC
	aw = cD
	goto n
b1:
	au = cu - J
	goto b2
b3:
	cv = 17210840
	cw = 100
	cx = base.I32_div_u_s(au, cw)
	if cx*cw != au {
		a6 = cv
		goto t
	}
	if cx&3 == 0 {
		a6 = cv
		goto t
	}
	goto b4
b5:
	cD = cC
	goto b6
aK:
	cJ = cE
	cK = cF
	cL = K
	goto aL
aM:
	cM = c + 16
	*(*int32)(unsafe.Add(a, uint32(cM))) = aw
	cN = cM
	goto aN
aO:
	cO = c + 20
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	cQ = 7
	bf = int32(uint32(cP)>>6) & cQ
	if bf == cQ {
		goto b
	}
	if bf != 0 {
		goto b7
	}
	cR = 384
b8:
	fu = cP&65087 | cR
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(fu)
	goto b
b7:
	cR = bf<<6 + -64
	goto b8
aQ:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	p = cU
	bg = base.B2i32(cU&1 == 0)
	goto aR
aS:
	if bg != 0 {
		ax = base.B2i32(p == 0)
		goto aT
	}
	cV = 1
	cW = base.I32_rem_s(p>>(uint(cV)%32), int32(400))
	bh = cW << (uint(cV) % 32)
	cX = bh + 800
	if cW < 0 {
		goto b9
	}
	cY = bh
ca:
	v = cY | 1
	bj = bh
	aB = cX
	goto o
b9:
	cY = cX
	goto ca
aU:
	if ax != 0 {
		A = p
		az = ax
		goto g
	}
	cZ = p & 2
	if cZ != 0 {
		A = p
		az = cZ
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	c1 = base.B2i32(c0&31 != 10)
	if c0&31 != 10 {
		A = p
		az = c1
		goto g
	}
	ay = c1
	goto aV
aW:
	m.StepsLeft = b - 1
	fz = Fn409(m, p, 801)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		f = p
		g = ay
		h = L
		i = 9
		goto a
	}
	bi = fz
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = 801
	aA = j - -64
	goto aZ
a0:
	c2 = 1
	m.StepsLeft = b - 1
	fE = Fn5050(m, A, 37, c2, aA)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == c2 {
		f = A
		g = aA
		h = L
		i = 10
		goto a
	}
	c3 = fE
	goto a1
a2:
	aC = bj
	goto a3
a4:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(d == 11) != 0 {
		goto cb
	}
	c4 = v
cc:
	N = c4
	goto a5
cb:
	m.StepsLeft = b - 1
	fJ = Fn2657(m, v)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		f = v
		g = aC
		h = aB
		i = 11
		goto a
	}
	c4 = fJ
	goto cc
a6:
	c5 = 0
	if N < c5 {
		goto cd
	}
	aD = N
ce:
	if aD&3 != 0 {
		bk = 17210852
		goto u
	}
	c6 = 100
	c7 = base.I32_div_u_s(aD, c6)
	if aD != c7*c6 {
		bk = 17210840
		goto u
	}
	if c7&3 != 0 {
		goto cf
	}
	c8 = 17210840
cg:
	bk = c8
u:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bl = c9
	bm = bk
	O = base.B2i32(c9&261632 != 260096)
	goto a7
cd:
	aD = c5 - N
	goto ce
cf:
	c8 = 17210852
	goto cg
a8:
	if O != 0 {
		k = bl
		dx = bm
		goto bq
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = da
	aF = base.B2i32(da&1 == 0)
	goto a9
ba:
	if aF != 0 {
		s = aE
		dr = aF
		goto be
	}
	db = 1
	dc = aE >> (uint(db) % 32)
	bn = dc + db
	dd = base.B2i32(dc == 1073741823)
	if dd != 0 {
		bo = dd
		P = bn
		goto bb
	}
	de = 1
	R = bn<<(uint(de)%32) | de
	aL = bn
	goto h
bc:
	bp = 0
	fP = m.G1
	if fP == 2 {
		goto ch
	}
	Q = P
	df = bp
	dg = bp
ci:
	fX = m.G1
	if fX == 2 {
		goto cj
	}
	br = bp
ck:
	f4 = m.G1
	if f4 == 0 {
		goto cl
	}
	aG = df
	bs = dg
cm:
	f7 = m.G1
	dh = 0
	if base.B2i32(f7 == dh)|base.B2i32(br == dh) != 0 {
		goto cn
	}
	q = aG
co:
	ga = m.G1
	if ga == 0 {
		goto cp
	}
cq:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(br == 1) != 0 {
		goto cr
	}
cs:
	ge = m.G1
	if ge == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gq = m.G1
	if gq == 1 {
		f = bo
		g = P
		h = O
		i = 12
		goto a
	}
	bv = dq
	goto bd
ch:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(bq)))
	fV = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	Q = fU
	df = fW
	dg = fV
	goto ci
w:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = dp
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = Q
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bs
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 12
	dq = 0
	goto v
cj:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	br = f3
	goto ck
cl:
	f5 = *(*int32)(unsafe.Add(a, _consts[15]))
	f6 = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = f6
	bs = f5
	goto cm
cn:
	m.StepsLeft = b - 1
	f8 = Fn1440(m, aG, bs, 10, 20)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		do = aG
		dp = 0
		goto w
	}
	q = f8
	goto co
cp:
	gb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = gb&-253953 | 57344
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4765(m, q)
	a = m.M
	b = m.StepsLeft
	di = 1
	gd = m.G1
	if gd == di {
		do = q
		dp = di
		goto w
	}
	goto cs
ct:
	dj = Q >> 31
	dk = dj ^ Q - dj
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt&16384 != 0 {
		goto cu
	}
	gf = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = dk
	dm = bt
	dn = 1
cv:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = dn
	if Q < 0 {
		goto cw
	}
cx:
	dq = q
	goto v
cu:
	dl = bt&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = dl
	dm = dl
	dn = dk
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(q))) = dm & -8193
	goto cx
bf:
	aH = dr
	goto bg
bh:
	if aH != 0 {
		B = s
		aJ = aH
		goto i
	}
	ds = s & 2
	if ds != 0 {
		B = s
		aJ = ds
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	du = base.B2i32(dt&31 != 10)
	if dt&31 != 10 {
		B = s
		aJ = du
		goto i
	}
	aI = du
	goto bi
bj:
	m.StepsLeft = b - 1
	gv = Fn397(m, s, 3)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		f = s
		g = aI
		h = O
		i = 13
		goto a
	}
	bw = gv
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 3
	aK = j + 48
	goto bm
bn:
	dv = 1
	m.StepsLeft = b - 1
	gA = Fn5050(m, B, 43, dv, aK)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == dv {
		f = B
		g = aK
		h = O
		i = 14
		goto a
	}
	dw = gA
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	gD = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = gD&-262144 | 8705
	goto p
br:
	dA = k
	goto bt
bs:
	dy = k&-261633 | (k+512)&7680 | 8192
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dy
	if k&511 == 0 {
		goto j
	}
	bx = (k+1)&511 | dy&-246272
	goto p
bu:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bx
	goto j
bv:
	dB = c + 20
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	dD = 7
	by = int32(uint32(dC)>>6) & dD
	if by == dD {
		goto b
	}
	if uint32(by) < 6 {
		goto cy
	}
	dE = -6
cz:
	gI = dC&65087 + (dE+by)<<6
	*(*uint16)(unsafe.Add(a, uint32(dB))) = uint16(gI)
	goto b
cy:
	dE = 1
	goto cz
bw:
	m.G0 = j + 80
	goto bx
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, hl, hm, hn, ho, hp, e, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, aS, aT, aU, V int32
	var T, bA, ep, eq, bB, bC, cV, er, bD, bE, es, bF, bG, bH, bI, bJ int32
	var bK, hL, hM, hN, hO, hP, hQ, hR, n, hS, et, eu, hT, ev, ew, ex int32
	var cW, ey, ez, hU, cX, cY, eA, cZ, c0, bL, hV, eB, aV, aW, am, bM int32
	var j, aX, hW, eC, c1, hX, hY, hZ, h0, h1, bN, h2, h3, h4, h5, an int32
	var s, ae, eD, h6, h7, h8, h9, ia, ib, ic, aY, id, eE, eF, aZ, ie int32
	var c2, a0, ig, eG, eH, ih, ii, a1, ij, ik, a2, a3, il, eI, im, eJ int32
	var in, bO, io, bP, ip, eK, iq, ir, c3, is, eL, eM, c4, eN, it, eO int32
	var eP, eQ, eR, iu, iv, c5, iw, ix, iy, bQ, bR, bS, bT, bU, iz, iA int32
	var iB, iC, iD, iE, bV, iF, iG, iH, c6, iI, c, iJ, iK, eS, iL, k int32
	var iM, eT, c7, iN, c8, iO, a4, eU, eV, eW, eX, eY, eZ, o, t, u int32
	var v, e0, h, e1, l, d, Y, c9, af, da, ag, iP, bW, iQ, e2, e3 int32
	var db, ao, ah, w, iR, e4, iS, e5, e6, iT, aD, e7, iU, e8, iV, dc int32
	var e9, fa, fb, iW, dd, fc, de, aE, df, a5, fd, dg, fe, ff, bX, bY int32
	var fg, dh, fh, iX, fi, bZ, di, iY, fj, iZ, i0, fk, fl, dj, i1, dk int32
	var dl, i2, i3, dm, i4, fm, b0, b1, i5, dn, i6, fn, a6, b2, a7, i int32
	var p, b3, q, Z, i7, do, dp, i8, i9, aF, ja, jb, fo, jc, jd, fp int32
	var b4, je, dq, dr, jf, jg, ds, jh, fq, b5, fr, fs, ft, fu, fv, fw int32
	var fx, dt, W, fy, fz, du, dv, b6, b7, ji, jj, fA, fB, fC, fD, fE int32
	var dw, dx, ap, aG, jk, jl, b8, jm, dy, jn, jo, jp, jq, jr, b9, js int32
	var jt, ju, jv, aq, x, ai, fF, jw, jx, jy, jz, jA, jB, jC, a8, jD int32
	var fG, fH, a9, jE, dz, ba, jF, fI, fJ, jG, jH, bb, jI, jJ, bc, bd int32
	var jK, fK, jL, fL, jM, ca, jN, cb, jO, fM, jP, jQ, dA, jR, fN, fO int32
	var dB, fP, jS, fQ, fR, fS, fT, jT, jU, dC, jV, jW, jX, cc, cd, ce int32
	var cf, cg, jY, jZ, j0, j1, j2, j3, ch, j4, j5, j6, dD, j7, aa, j8 int32
	var fU, j9, fV, ka, dE, fW, ci, be, kb, fX, kc, kd, ke, kf, kg, fY int32
	var kh, fZ, dF, cj, f0, f1, f2, f3, dG, dH, dI, dJ, dK, ki, f4, dL int32
	var ck, cl, dM, cm, cn, co, kj, kk, kl, km, f5, bf, f6, bg, cp, cq int32
	var dN, cr, kn, f7, f8, f9, dO, ko, dP, dQ, kp, kq, dR, kr, ga, cs int32
	var ct, ks, dS, kt, gb, bh, cu, bi, cv, cw, ku, dT, dU, kv, kw, dV int32
	var kx, gc, gd, ge, aH, ar, as, at, au, av, aw, ax, ky, cx, gf, gg int32
	var gh, gi, U, gj, aI, r, gk, bj, aj, bk, bl, kz, kA, gl, gm, gn int32
	var aJ, ab, bm, bn, bo, kB, gp, cy, cz, kC, dW, kD, aK, gq, kE, gr int32
	var kF, dX, gs, gt, kG, kH, dY, gu, dZ, aL, d0, bp, gv, d1, gw, gx int32
	var cA, cB, gy, gz, kI, kJ, kK, ak, aM, gA, d2, cC, gB, gC, d3, d4 int32
	var d5, gD, gE, X, gF, gG, gH, gI, d6, gJ, gK, gL, bq, cD, d7, br int32
	var d8, d9, aN, kL, ea, eb, kM, kN, ec, kO, gM, gN, gO, aO, gP, gQ int32
	var aP, ed, ee, ay, kP, kQ, cE, kR, ef, kS, kT, kU, kV, kW, cF, kX int32
	var kY, kZ, k0, az, y, al, gR, k1, k2, k3, k4, k5, k6, k7, bs, k8 int32
	var gS, gT, bt, k9, eg, bu, la, gU, gV, lb, lc, bv, ld, le, bw, bx int32
	var lf, gW, lg, gX, lh, cG, li, cH, lj, gY, lk, ll, eh, lm, gZ, g0 int32
	var ei, g1, ln, g2, g3, g4, g5, lo, lp, ej, lq, lr, ls, cI, cJ, cK int32
	var cL, cM, lt, lu, lv, lw, lx, ly, cN, lz, lA, lB, ek, lC, aA, lD int32
	var g6, lE, lF, cO, g7, by, aQ, lG, g8, lH, lI, lJ, lK, lL, lM, g9 int32
	var el, cP, lN, ha, hb, lO, cQ, cR, bz, cS, aR, cT, lP, cU, lQ, hc int32
	var aB, ac, aC, ad, lR, hd, he, em, hf, en, lS, hg, hh, hi, hj, hk int32
	var lT, eo, lU, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, lV, lW, lX, lY, lZ, l6, f, l7, l8, l9 int32
	_ = lK
	g = 0
	hl = m.G1
	if hl == 2 {
		goto C
	}
	aS = l0
	aT = l1
	aU = l2
	V = l3
	T = l4
	bA = l5
	ep = g
	eq = g
	bB = g
	bC = g
	cV = g
	er = g
	bD = g
	bE = g
	es = g
	bF = g
	bG = g
	bH = g
	bI = g
	bJ = g
	bK = g
D:
	hL = m.G1
	if hL == 2 {
		goto E
	}
	n = g
F:
	hS = m.G1
	if hS == 0 {
		goto G
	}
	aV = aS
	aW = aU
	am = ep
	bM = eq
	j = er
	aX = es
H:
	hW = m.G1
	eC = 0
	if base.B2i32(hW == eC)|base.B2i32(n == eC) != 0 {
		goto I
	}
	c = cV
J:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(n == 1) != 0 {
		goto K
	}
	k = bE
L:
	iM = m.G1
	if iM == 0 {
		goto M
	}
	c7 = aV
N:
	iN = m.G1
	if iN == 0 {
		goto O
	}
	c8 = c7
P:
	iO = m.G1
	if iO == 0 {
		goto Q
	}
	eW = c8
	eX = bM
	eY = bB
	eZ = bD
	o = bG
	t = bH
	u = bI
	v = bJ
R:
	e0 = eW
	h = aT
	e1 = aW
	l = am
	d = eX
	Y = eY
	c9 = bC
	af = eZ
	da = bF
	ag = bK
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = m.G1
	if iP == 0 {
		goto T
	}
	db = e0
	ao = e1
	ah = c9
	w = da
U:
	iR = m.G1
	if iR == 0 {
		goto V
	}
	bZ = db
	di = ao
W:
	iY = m.G1
	if iY == 0 {
		goto X
	}
	a7 = bZ
	i = di
	p = Y
	b3 = ah
	q = af
	Z = ag
Y:
	i7 = m.G1
	if i7 == 0 {
		goto Z
	}
	dp = b3
aa:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(n == 2) != 0 {
		goto ab
	}
ac:
	aF = dp
o:
	ja = m.G1
	if ja == 0 {
		goto ad
	}
	b4 = a7
ae:
	je = m.G1
	if je == 0 {
		goto af
	}
	dr = b4
ag:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(n == 3) != 0 {
		goto ah
	}
ai:
	ds = dr
p:
	jh = m.G1
	if jh == 0 {
		goto aj
	}
	b6 = ds
	b7 = aF
ak:
	ji = m.G1
	if ji == 0 {
		goto al
	}
	fB = b6
	fC = p
	fD = b7
am:
	fE = fB
	dw = i
	dx = d
	ap = fC
	aG = fD
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = m.G1
	if jk == 0 {
		goto ao
	}
	b8 = fE
ap:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(n == 4) != 0 {
		goto aq
	}
	aa = dw
ar:
	j8 = m.G1
	if j8 == 0 {
		goto as
	}
	ci = b8
	be = dx
at:
	kb = m.G1
	fX = 0
	if v&base.B2i32(kb == fX) == fX {
		goto au
	}
av:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(n == 6) != 0 {
		goto aw
	}
	fY = ci
ax:
	kh = m.G1
	if kh == 0 {
		goto ay
	}
	f1 = fY
	f2 = ap
	f3 = aG
az:
	dG = f1
	dH = aa
	dI = be
	dJ = f2
	dK = f3
q:
	ki = m.G1
	if ki != 0 {
		goto aA
	}
	f4 = 0
aB:
	dL = dG
	ck = dH
	cl = f4
	dM = dJ
	cm = dK
	cn = q
	co = Z
r:
	kj = m.G1
	if kj == 0 {
		goto aC
	}
	bf = dL
	f6 = ck
	bg = cl
	cp = dM
	cq = cm
	dN = cn
	cr = co
aD:
	kn = m.G1
	if kn == 0 {
		goto aE
	}
	bi = bf
	cv = f6
	cw = dN
aF:
	ku = m.G1
	if ku == 0 {
		goto aG
	}
	dU = cv
aH:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(n == 7) != 0 {
		goto aI
	}
aJ:
	dV = dU
s:
	kx = m.G1
	if kx == 0 {
		goto aK
	}
	gd = bi
	ge = bg
aL:
	aH = gd
	ar = h
	as = dV
	at = ge
	au = cp
	av = cq
	aw = cw
	ax = cr
c:
	ky = m.G1
	if ky == 0 {
		goto aM
	}
	gg = aH
	gh = l
aN:
	gi = gg
	U = ar
	gj = as
	aI = gh
	r = at
	gk = au
	bj = av
	aj = aw
	bk = w
	bl = ax
aO:
	kz = m.G1
	if kz == 0 {
		goto aP
	}
	gl = gi
aQ:
	gm = gl
	gn = gj
	aJ = T
	ab = aI
	bm = gk
	bn = j
	bo = k
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = m.G1
	if kB == 0 {
		goto aS
	}
	cy = gm
	cz = gn
aT:
	kC = m.G1
	if kC == 0 {
		goto aU
	}
	bq = cy
	cD = cz
	d7 = aJ
	br = ab
	d8 = bm
	d9 = bn
	aN = bo
aV:
	kL = m.G1
	if kL == 0 {
		goto aW
	}
	eb = cD
aX:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(n == 8) != 0 {
		goto aY
	}
aZ:
	ec = eb
t:
	kO = m.G1
	if kO == 0 {
		goto a0
	}
	gN = bq
	gO = ec
	aO = d8
	gP = d9
a1:
	gQ = gN
	aP = gO
	ed = d7
	ee = br
	ay = gP
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kP = m.G1
	if kP == 0 {
		goto a3
	}
	cE = gQ
a4:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(n == 9) != 0 {
		goto a5
	}
	aA = cE
a6:
	lD = m.G1
	if lD == 0 {
		goto a7
	}
	by = ed
	aQ = ee
a8:
	lG = m.G1
	if aO != 0 {
		goto a9
	}
	g8 = 1
ba:
	if g8 != 0 {
		goto bb
	}
bc:
	lJ = m.G1
	if base.B2i32(lJ == 0)|base.B2i32(n == 11) != 0 {
		goto bd
	}
be:
	lM = m.G1
	if lM == 0 {
		goto bf
	}
	ha = aP
	hb = ay
bg:
	lO = m.G1
	if lO == 0 {
		aB = U
		ac = V
		aC = aQ
		ad = c
		goto b
	}
	cQ = ha
	cR = by
	bz = aQ
	cS = aO
	aR = hb
	cT = aN
i:
	lP = m.G1
	if lP == 0 {
		goto bh
	}
	hc = bz
bi:
	aB = U
	ac = V
	aC = hc
	ad = c
b:
	lR = m.G1
	if lR == 0 {
		goto bj
	}
	em = ac
	hf = aC
	en = ad
bk:
	lS = m.G1
	if lS == 0 {
		goto bl
	}
	hh = hf
bm:
	hi = em
	hj = hh
	hk = en
bn:
	lT = m.G1
	if lT == 0 {
		goto bo
	}
bp:
	eo = hk
u:
	lU = m.G1
	if lU == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 84
	hp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	hr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	hz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	hA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	hD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	hE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	hG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	hH = *(*int32)(unsafe.Add(a, uint32(e)+72))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+76))
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = hq
	aT = hK
	aU = hr
	V = hs
	T = ht
	bA = hu
	ep = hv
	eq = hw
	bB = hx
	bC = hy
	cV = hz
	er = hA
	bD = hB
	bE = hC
	es = hD
	bF = hE
	bG = hF
	bH = hG
	bI = hH
	bJ = hI
	bK = hJ
	goto D
a:
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = S
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 4
	l6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = R
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 84
	m.StepsLeft = b
	return 0
E:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	n = hR
	goto F
G:
	et = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	hT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	ev = eu + hT<<2
	if ev == 0 {
		goto br
	}
	ex = 0
	cW = ev - 28
	ey = cW - et
	ez = base.B2i32(-28 <= ey)
	if ez == ex {
		cZ = ez
		c0 = cW
		bL = ex
		goto v
	}
	hU = base.I32_div_s(ey, int32(28))
	cX = hU + 1
	if uint32(aU) < uint32(cX) {
		goto bs
	}
	cY = cX
bt:
	if aU < 0 {
		goto bu
	}
	eA = cY
bv:
	cZ = cY
	c0 = cW
	bL = eA
v:
	hV = *(*int32)(unsafe.Add(a, _consts[69]))
	eB = 12
	aV = bL*eB + eB
	aW = hV
	am = et
	bM = cZ
	j = c0
	aX = bL
	goto H
br:
	ew = 0
	cZ = eu
	c0 = ew
	bL = ew
	goto v
bs:
	cY = aU
	goto bt
bu:
	eA = cX
	goto bv
I:
	c1 = 0
	hX = m.G1
	if hX == 2 {
		goto bw
	}
	an = aW
	s = aV
	ae = 17213976
	eD = c1
bx:
	h6 = m.G1
	if h6 == 2 {
		goto by
	}
	aY = c1
bz:
	id = m.G1
	if id == 0 {
		goto bA
	}
	eF = c1
	aZ = eD
bB:
	ie = m.G1
	if ie == 0 {
		goto bC
	}
	a0 = aZ
bD:
	ig = m.G1
	eG = 0
	if base.B2i32(ig == eG)|base.B2i32(aY == eG) != 0 {
		goto bE
	}
	a1 = ae
bF:
	ij = m.G1
	if ij == 0 {
		goto bG
	}
	a2 = a1
	a3 = a0
w:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aY == 1) != 0 {
		goto bH
	}
	bO = a2
bI:
	io = m.G1
	if io != 0 {
		goto bJ
	}
	bP = bO + 16
bK:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(aY == 2) != 0 {
		goto bL
	}
	c3 = s
bM:
	is = m.G1
	if is == 0 {
		goto bN
	}
bO:
	eL = bP
	eM = c3
	c4 = bO
	eN = a3
bP:
	it = m.G1
	if it == 0 {
		goto bQ
	}
	eO = eL
	eP = eM
	eQ = c4
	eR = eN
bR:
	iu = m.G1
	if iu == 0 {
		goto bS
	}
	c5 = eO
bT:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(aY == 3) != 0 {
		goto bU
	}
bV:
	iy = m.G1
	if iy == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iI = m.G1
	if iI == 1 {
		z = aV
		A = aT
		B = aW
		C = T
		D = am
		E = bM
		F = bB
		G = bC
		H = cV
		I = j
		J = bD
		K = bE
		L = bF
		N = bG
		O = bH
		P = bI
		Q = bJ
		R = bK
		S = 0
		goto a
	}
	c = c6
	goto J
bw:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 16
	h1 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	an = h2
	s = h3
	ae = h4
	eD = h5
	goto bx
d:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = bU
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bT
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 16
	c6 = 0
	goto j
by:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	aY = ic
	goto bz
bA:
	eE = *(*int32)(unsafe.Add(a, uint32(ae+32)))
	eF = base.B2i32(eE&2 == 0)
	aZ = eE
	goto bB
bC:
	if eF != 0 {
		a2 = ae
		a3 = aZ
		goto w
	}
	if aZ&1 == 0 {
		eO = an
		eP = s
		eQ = ae
		eR = aZ
		goto bR
	}
	c2 = s + 16
	if 320 < uint32(c2) {
		a2 = ae
		a3 = c2
		goto w
	}
	a0 = c2
	goto bD
bE:
	eH = 0
	m.StepsLeft = b - 1
	ih = Fn1446(m, an, 2, eH, ae, a0)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		bQ = an
		bR = s
		bS = ae
		bT = a0
		bU = eH
		goto d
	}
	a1 = ih
	goto bF
bG:
	ik = base.B2i32(s == 0)
	if s == 0 {
		eL = ik
		eM = s
		c4 = a1
		eN = a0
		goto bP
	}
	base.MemoryFill(m, a1+16, int32(0), s)
	c6 = a1
	goto j
bH:
	eI = 0
	m.StepsLeft = b - 1
	im = Fn1446(m, an, eI, eI, a2, 20)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	in = m.G1
	if in == eJ {
		bQ = an
		bR = s
		bS = a2
		bT = a3
		bU = eJ
		goto d
	}
	bO = im
	goto bI
bJ:
	bP = an
	goto bK
bL:
	eK = 1
	m.StepsLeft = b - 1
	iq = Fn1441(m, eK, s)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == eK {
		bQ = bP
		bR = s
		bS = bO
		bT = a3
		bU = 2
		goto d
	}
	c3 = iq
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(bP))) = c3
	goto bO
bQ:
	c6 = c4
	goto j
bS:
	iv = *(*int32)(unsafe.Add(a, _consts[17]))
	c5 = iv
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1016(m, c5, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		bQ = c5
		bR = eP
		bS = eQ
		bT = eR
		bU = 3
		goto d
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	iK = Fn1043(m, c, 17213976)
	a = m.M
	b = m.StepsLeft
	eS = 1
	iL = m.G1
	if iL == eS {
		z = aV
		A = aT
		B = aW
		C = T
		D = am
		E = bM
		F = bB
		G = bC
		H = c
		I = j
		J = bD
		K = bE
		L = bF
		N = bG
		O = bH
		P = bI
		Q = bJ
		R = bK
		S = eS
		goto a
	}
	k = iK
	goto L
M:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	c7 = base.B2i32(aX == eT)
	goto N
O:
	if c7 != 0 {
		em = V
		hf = am
		en = c
		goto bk
	}
	c8 = base.B2i32(am == j)
	goto P
Q:
	if c8 != 0 {
		aB = aT
		ac = V
		aC = am
		ad = c
		goto b
	}
	a4 = 0
	eU = base.B2i32(c&3 != a4)
	eV = base.B2i32(c == a4)
	eW = eU
	eX = a4
	eY = a4
	eZ = a4
	o = k + 12
	t = k + 8
	u = eV
	v = eU | eV
	goto R
T:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	iQ = base.B2i32(aX <= bW)
	if aX <= bW {
		gi = bW
		U = h
		gj = iQ
		aI = l
		r = d
		gk = Y
		bj = c9
		aj = af
		bk = da
		bl = ag
		goto aO
	}
	e2 = l + 8
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	db = bW
	ao = e3
	ah = base.B2i32(e3 == 0)
	w = e2
	goto U
V:
	if ah != 0 {
		bf = db
		f6 = ao
		bg = d
		cp = Y
		cq = ah
		dN = af
		cr = ag
		goto aD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	iS = base.B2i32(e4 == 0)
	if e4 == 0 {
		aH = iS
		ar = h
		as = ao
		at = d
		au = Y
		av = ah
		aw = af
		ax = ag
		goto c
	}
	e5 = 0
	e6 = base.B2i32(h <= e5)
	if e6 == e5 {
		goto bX
	}
	if T != 0 {
		goto bY
	}
	fi = ao
bZ:
	bZ = Y & 1
	di = fi
	goto W
bX:
	aH = e6
	ar = h - 1
	as = ao
	at = d
	au = Y
	av = ah
	aw = af
	ax = ag
	goto c
bY:
	iT = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(iT+52)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aD == 0 {
		goto x
	}
	if aD&3 != 0 {
		goto x
	}
	if e7&31 == 5 {
		dc = aD
		goto b0
	}
x:
	if e7&8192 != 0 {
		goto b1
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	e8 = iU
b2:
	iV = *(*int32)(unsafe.Add(a, uint32(e8)))
	dc = iV
b0:
	e9 = dc + 12
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	fb = base.B2i32(fa&32 == 0)
	if fa&32 == 0 {
		goto b3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e9)))
	dd = iW
b4:
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if fc == 0 {
		goto b5
	}
	de = 17214013
	aE = dd
	df = 9
	a5 = fc
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if a5 != fd {
		bX = aE
		bY = a5
		goto k
	}
	if fd == 0 {
		bX = aE
		bY = a5
		goto k
	}
	if df == 0 {
		bX = aE
		bY = a5
		goto k
	}
	dg = 1
	fe = aE + dg
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if ff != 0 {
		de = de + dg
		aE = fe
		df = df - dg
		a5 = ff
		goto b6
	}
	bX = fe
	bY = 0
k:
	fg = bX
	dh = bY
b7:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	iX = base.B2i32(dh-fh == 0)
	if dh-fh == 0 {
		aH = iX
		ar = h
		as = fb
		at = d
		au = Y
		av = ah
		aw = af
		ax = ag
		goto c
	}
	fi = fb
	goto bZ
b1:
	e8 = aD + 8
	goto b2
b3:
	dd = e9
	goto b4
b5:
	fg = dd
	dh = 0
	goto b7
X:
	if bZ != 0 {
		dL = bZ
		ck = di
		cl = d
		dM = Y
		cm = ah
		cn = af
		co = ag
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fj + 1
	iZ = *(*int32)(unsafe.Add(a, uint32(w)))
	i0 = *(*int32)(unsafe.Add(a, uint32(l)))
	fk = fj * 12
	fl = fk + o
	dj = *(*int32)(unsafe.Add(a, uint32(l+16)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if i1&2 == 0 {
		goto b8
	}
	fm = dj
b9:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(fm-8)))
	if b1 == b0 {
		a6 = b0
		goto e
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	switch int32(uint32(i5)>>12)&15 - 2 {
	case 0:
		goto ca
	default:
		a6 = b0
	case 4:
		goto cb
	}
e:
	b2 = a6
cc:
	*(*int32)(unsafe.Add(a, uint32(fl))) = b2
	a7 = b2
	i = iZ
	p = i0
	b3 = base.B2i32(b2 == 0)
	q = fl
	Z = fk
	goto Y
b8:
	dk = dj
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dk-8)))
	if dl != 0 {
		goto ce
	}
cf:
	i3 = *(*int32)(unsafe.Add(a, uint32(dk-4)))
	dm = i3 & -4
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if i4&2 == 0 {
		dk = dm
		goto cd
	}
	fm = dm
	goto b9
ce:
	i2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if i2&61440 == 24576 {
		a6 = dl
		goto e
	}
	goto cf
ca:
	dn = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	if dn == 0 {
		a6 = b0
		goto e
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if i6&61440 == 24576 {
		goto cg
	}
	fn = 0
ch:
	a6 = fn
	goto e
cb:
	b2 = b1
	goto cc
cg:
	fn = dn
	goto ch
Z:
	if b3 != 0 {
		aF = b3
		goto o
	}
	do = a7 & 3
	if do != 0 {
		aF = do
		goto o
	}
	dp = do
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1499(m, c, a7)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		z = a7
		A = h
		B = i
		C = T
		D = l
		E = d
		F = p
		G = dp
		H = c
		I = j
		J = q
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = Z
		S = 2
		goto a
	}
	goto ac
ad:
	jb = *(*int32)(unsafe.Add(a, uint32(w)))
	fo = 8
	jc = *(*int32)(unsafe.Add(a, uint32(jb+fo)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc+176))))
	if jd&fo == 0 {
		*(*int32)(unsafe.Add(a, uint32(q+4))) = i
		b4 = base.B2i32(i == 0)
		goto ae
	}
	fp = q + 4
	*(*int64)(unsafe.Add(a, uint32(fp))) = 0
	dL = fp
	ck = i
	cl = d + 1
	dM = p
	cm = aF
	cn = q
	co = Z
	goto r
af:
	if b4 != 0 {
		ds = b4
		goto p
	}
	dq = i & 3
	if dq != 0 {
		ds = dq
		goto p
	}
	dr = dq
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1499(m, c, i)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		z = dr
		A = h
		B = i
		C = T
		D = l
		E = d
		F = p
		G = aF
		H = c
		I = j
		J = q
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = Z
		S = 3
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = p
	if d == 0 {
		dv = aF
		goto y
	}
	fq = d & 3
	if fq != 0 {
		goto ci
	}
	fx = q
	dt = d
cj:
	if uint32(d) < 4 {
		dv = dt
		goto y
	}
	W = fx - 44
	fy = dt
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W+40))) = p
	*(*int32)(unsafe.Add(a, uint32(W+36))) = i
	*(*int32)(unsafe.Add(a, uint32(W+28))) = p
	*(*int32)(unsafe.Add(a, uint32(W+24))) = i
	*(*int32)(unsafe.Add(a, uint32(W+16))) = p
	*(*int32)(unsafe.Add(a, uint32(W+12))) = i
	fz = 4
	*(*int32)(unsafe.Add(a, uint32(W+fz))) = p
	du = fy - fz
	if du != 0 {
		W = W - 48
		fy = du
		goto ck
	}
	dv = du
y:
	b6 = base.B2i32(bA == 0)
	b7 = dv
	goto ak
ci:
	b5 = t + Z
	fr = fq
	fs = d
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = p
	*(*int32)(unsafe.Add(a, uint32(b5-4))) = i
	ft = b5 - 12
	fu = 1
	fv = fs - fu
	fw = fr - fu
	if fw != 0 {
		b5 = ft
		fr = fw
		fs = fv
		goto cl
	}
	fx = ft + 4
	dt = fv
	goto cj
al:
	if b6 != 0 {
		dG = b6
		dH = i
		dI = d
		dJ = p
		dK = b7
		goto q
	}
	jj = base.B2i32(2147483646 < uint32(d))
	if 2147483646 < uint32(d) {
		dG = jj
		dH = i
		dI = d
		dJ = p
		dK = b7
		goto q
	}
	fA = d * -12
	fB = fA
	fC = q + fA
	fD = d + 2
	goto am
ao:
	jl = *(*int32)(unsafe.Add(a, _consts[71]))
	b8 = jl
	goto ap
aq:
	dy = 0
	jn = m.G1
	if jn == 2 {
		goto cm
	}
	aq = b8
	x = 8
	ai = 17213940
	fF = dy
cn:
	jw = m.G1
	if jw == 2 {
		goto co
	}
	a8 = dy
cp:
	jD = m.G1
	if jD == 0 {
		goto cq
	}
	fH = dy
	a9 = fF
cr:
	jE = m.G1
	if jE == 0 {
		goto cs
	}
	ba = a9
ct:
	jF = m.G1
	fI = 0
	if base.B2i32(jF == fI)|base.B2i32(a8 == fI) != 0 {
		goto cu
	}
	bb = ai
cv:
	jI = m.G1
	if jI == 0 {
		goto cw
	}
	bc = bb
	bd = ba
z:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(a8 == 1) != 0 {
		goto cx
	}
	ca = bc
cy:
	jN = m.G1
	if jN != 0 {
		goto cz
	}
	cb = ca + 16
cA:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(a8 == 2) != 0 {
		goto cB
	}
	dA = x
cC:
	jR = m.G1
	if jR == 0 {
		goto cD
	}
cE:
	fN = cb
	fO = dA
	dB = ca
	fP = bd
cF:
	jS = m.G1
	if jS == 0 {
		goto cG
	}
	fQ = fN
	fR = fO
	fS = dB
	fT = fP
cH:
	jT = m.G1
	if jT == 0 {
		goto cI
	}
	dC = fQ
cJ:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(a8 == 3) != 0 {
		goto cK
	}
cL:
	jX = m.G1
	if jX == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j7 = m.G1
	if j7 == 1 {
		z = b8
		A = h
		B = dw
		C = T
		D = l
		E = dx
		F = ap
		G = aG
		H = c
		I = j
		J = q
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = Z
		S = 4
		goto a
	}
	aa = dD
	goto ar
cm:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 16
	jr = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(b9)))
	jt = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aq = js
	x = jt
	ai = ju
	fF = jv
	goto cn
f:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = cg
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cc
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = cf
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 16
	dD = 0
	goto l
co:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 4
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	a8 = jC
	goto cp
cq:
	fG = *(*int32)(unsafe.Add(a, uint32(ai+32)))
	fH = base.B2i32(fG&2 == 0)
	a9 = fG
	goto cr
cs:
	if fH != 0 {
		bc = ai
		bd = a9
		goto z
	}
	if a9&1 == 0 {
		fQ = aq
		fR = x
		fS = ai
		fT = a9
		goto cH
	}
	dz = x + 16
	if 320 < uint32(dz) {
		bc = ai
		bd = dz
		goto z
	}
	ba = dz
	goto ct
cu:
	fJ = 0
	m.StepsLeft = b - 1
	jG = Fn1446(m, aq, 2, fJ, ai, ba)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		cc = aq
		cd = x
		ce = ai
		cf = ba
		cg = fJ
		goto f
	}
	bb = jG
	goto cv
cw:
	jJ = base.B2i32(x == 0)
	if x == 0 {
		fN = jJ
		fO = x
		dB = bb
		fP = ba
		goto cF
	}
	base.MemoryFill(m, bb+16, int32(0), x)
	dD = bb
	goto l
cx:
	fK = 0
	m.StepsLeft = b - 1
	jL = Fn1446(m, aq, fK, fK, bc, 20)
	a = m.M
	b = m.StepsLeft
	fL = 1
	jM = m.G1
	if jM == fL {
		cc = aq
		cd = x
		ce = bc
		cf = bd
		cg = fL
		goto f
	}
	ca = jL
	goto cy
cz:
	cb = aq
	goto cA
cB:
	fM = 1
	m.StepsLeft = b - 1
	jP = Fn1441(m, fM, x)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == fM {
		cc = cb
		cd = x
		ce = ca
		cf = bd
		cg = 2
		goto f
	}
	dA = jP
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(cb))) = dA
	goto cE
cG:
	dD = dB
	goto l
cI:
	jU = *(*int32)(unsafe.Add(a, _consts[17]))
	dC = jU
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn1016(m, dC, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		cc = dC
		cd = fR
		ce = fS
		cf = fT
		cg = 3
		goto f
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	fU = aa + 16
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+12))))
	fV = j9 & 2
	if fV == 0 {
		goto cN
	}
	dE = fU
cO:
	*(*int32)(unsafe.Add(a, uint32(dE))) = ap
	fW = dE + 4
	*(*int32)(unsafe.Add(a, uint32(fW))) = c
	ci = fW
	be = fV
	goto at
cN:
	ka = *(*int32)(unsafe.Add(a, uint32(fU)))
	dE = ka
	goto cO
au:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(n == 5) != 0 {
		goto cP
	}
cQ:
	goto av
cP:
	m.StepsLeft = b - 1
	Fn1499(m, aa, c)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		z = ci
		A = h
		B = aa
		C = T
		D = l
		E = be
		F = ap
		G = aG
		H = c
		I = j
		J = q
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = Z
		S = 5
		goto a
	}
	goto cQ
aw:
	m.StepsLeft = b - 1
	kf = Fn5057(m, aa)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		z = ci
		A = h
		B = aa
		C = T
		D = l
		E = be
		F = ap
		G = aG
		H = c
		I = j
		J = q
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = Z
		S = 6
		goto a
	}
	fY = kf
	goto ax
ay:
	fZ = ap + 12
	dF = 1
	cj = aG - dF
	f0 = base.B2i32(dF < cj)
	if dF < cj {
		fE = f0
		dw = aa
		dx = be
		ap = fZ
		aG = cj
		goto an
	}
	f1 = f0
	f2 = fZ
	f3 = cj
	goto az
aA:
	f4 = dI
	goto aB
aC:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk+8)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	f5 = km & -2
	aH = f5
	ar = h
	as = ck
	at = cl
	au = base.B2i32(f5 == 4)
	av = cm
	aw = cn
	ax = co
	goto c
aE:
	f7 = 0
	f8 = base.B2i32(h <= f7)
	if f8 == f7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
	f9 = o + bf*12
	dO = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if ko&2 == 0 {
		goto cS
	}
	ga = dO
cT:
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ga-8)))
	if ct == cs {
		bh = cs
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ct)))
	switch int32(uint32(ks)>>12)&15 - 2 {
	case 0:
		goto cU
	default:
		bh = cs
	case 4:
		goto cV
	}
g:
	cu = bh
cW:
	*(*int32)(unsafe.Add(a, uint32(f9))) = cu
	bi = cu
	cv = base.B2i32(cu == 0)
	cw = f9
	goto aF
cR:
	aH = bf
	ar = h - 1
	as = f8
	at = bg
	au = cp
	av = cq
	aw = dN
	ax = cr
	goto c
cS:
	dP = dO
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP-8)))
	if dQ != 0 {
		goto cY
	}
cZ:
	kq = *(*int32)(unsafe.Add(a, uint32(dP-4)))
	dR = kq & -4
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if kr&2 == 0 {
		dP = dR
		goto cX
	}
	ga = dR
	goto cT
cY:
	kp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if kp&61440 == 24576 {
		bh = dQ
		goto g
	}
	goto cZ
cU:
	dS = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if dS == 0 {
		bh = cs
		goto g
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dS)))
	if kt&61440 == 24576 {
		goto c0
	}
	gb = 0
c1:
	bh = gb
	goto g
cV:
	cu = ct
	goto cW
c0:
	gb = dS
	goto c1
aG:
	if cv != 0 {
		dV = cv
		goto s
	}
	dT = bi & 3
	if dT != 0 {
		dV = dT
		goto s
	}
	dU = dT
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1499(m, c, bi)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		z = bi
		A = h
		B = dU
		C = T
		D = l
		E = bg
		F = cp
		G = cq
		H = c
		I = j
		J = cw
		K = k
		L = w
		N = o
		O = t
		P = u
		Q = v
		R = cr
		S = 7
		goto a
	}
	goto aJ
aK:
	gc = cw + 4
	*(*int64)(unsafe.Add(a, uint32(gc))) = 0
	gd = gc
	ge = bg + 1
	goto aL
aM:
	cx = l + 28
	gf = base.B2i32(j != cx)
	if j != cx {
		e0 = gf
		h = ar
		e1 = as
		l = cx
		d = at
		Y = au
		c9 = av
		af = aw
		da = w
		ag = ax
		goto S
	}
	gg = gf
	gh = cx
	goto aN
aP:
	if r == 0 {
		aB = U
		ac = V
		aC = aI
		ad = c
		goto b
	}
	kA = base.B2i32(aI == j)
	if aI == j {
		aB = U
		ac = V
		aC = aI
		ad = c
		goto b
	}
	gl = kA
	goto aQ
aS:
	gp = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	cy = gp
	cz = base.B2i32(gp == 0)
	goto aT
aU:
	if cz != 0 {
		cQ = cz
		cR = aJ
		bz = ab
		cS = bm
		aR = bn
		cT = bo
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dW == 0 {
		cQ = dW
		cR = aJ
		bz = ab
		cS = bm
		aR = bn
		cT = bo
		goto i
	}
	if aJ != 0 {
		goto c2
	}
	ak = cy
	aM = dW
c3:
	gA = r - 1
	d2 = r & 3
	if d2 != 0 {
		goto c4
	}
	d4 = aj
	d5 = r
	gD = d2
c5:
	gE = base.B2i32(uint32(gA) < 3)
	if gE == 0 {
		goto c6
	}
	gJ = gE
	gK = d4
	gL = d5
c7:
	bq = ak
	cD = base.B2i32(ak == 0)
	d7 = gJ
	br = gK
	d8 = gL
	d9 = gD
	aN = gA
	goto aV
c2:
	kD = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(kD+52)))
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aK == 0 {
		goto A
	}
	if aK&3 != 0 {
		goto A
	}
	if gq&31 == 5 {
		dX = aK
		goto c8
	}
A:
	if gq&8192 != 0 {
		goto c9
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aK+16)))
	gr = kE
da:
	kF = *(*int32)(unsafe.Add(a, uint32(gr)))
	dX = kF
c8:
	gs = dX + 12
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+1)))
	kG = base.B2i32(gt&32 == 0)
	if gt&32 == 0 {
		goto db
	}
	kH = *(*int32)(unsafe.Add(a, uint32(gs)))
	dY = kH
dc:
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if gu == 0 {
		goto dd
	}
	dZ = 17214013
	aL = dY
	d0 = 9
	bp = gu
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bp != gv {
		cA = aL
		cB = bp
		goto m
	}
	if gv == 0 {
		cA = aL
		cB = bp
		goto m
	}
	if d0 == 0 {
		cA = aL
		cB = bp
		goto m
	}
	d1 = 1
	gw = aL + d1
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if gx != 0 {
		dZ = dZ + d1
		aL = gw
		d0 = d0 - d1
		bp = gx
		goto de
	}
	cA = gw
	cB = 0
m:
	gy = cA
	gz = cB
df:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	if gz-kI == 0 {
		cQ = kG
		cR = aJ
		bz = ab
		cS = bm
		aR = bn
		cT = bo
		goto i
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	kK = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	ak = kK
	aM = kJ
	goto c3
c9:
	gr = aK + 8
	goto da
db:
	dY = gs
	goto dc
dd:
	gy = dY
	gz = 0
	goto df
c4:
	cC = aj
	gB = d2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = ak
	gC = cC - 12
	d3 = gB - 1
	if d3 != 0 {
		cC = gC
		gB = d3
		goto dg
	}
	d4 = gC
	d5 = r & -4
	gD = d3
	goto c5
c6:
	X = d4 + 8
	gF = d5
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM
	gG = 4
	*(*int32)(unsafe.Add(a, uint32(X-gG))) = ak
	*(*int32)(unsafe.Add(a, uint32(X-12))) = aM
	*(*int32)(unsafe.Add(a, uint32(X-16))) = ak
	*(*int32)(unsafe.Add(a, uint32(X-24))) = aM
	*(*int32)(unsafe.Add(a, uint32(X-28))) = ak
	*(*int32)(unsafe.Add(a, uint32(X-36))) = aM
	gH = X - 40
	*(*int32)(unsafe.Add(a, uint32(gH))) = ak
	gI = X - 48
	d6 = gF - gG
	if d6 != 0 {
		X = gI
		gF = d6
		goto dh
	}
	gJ = gH
	gK = gI
	gL = d6
	goto c7
aW:
	if cD != 0 {
		ec = cD
		goto t
	}
	ea = bq & 3
	if ea != 0 {
		ec = ea
		goto t
	}
	eb = ea
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn1499(m, c, bq)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		z = bq
		A = U
		B = eb
		C = d7
		D = br
		E = r
		F = d8
		G = bj
		H = c
		I = d9
		J = aj
		K = aN
		L = bk
		N = o
		O = t
		P = u
		Q = v
		R = bl
		S = 8
		goto a
	}
	goto aZ
a0:
	if bA == 0 {
		aB = U
		ac = V
		aC = br
		ad = c
		goto b
	}
	if r <= 0 {
		aB = U
		ac = V
		aC = br
		ad = c
		goto b
	}
	gM = r * -12
	gN = gM
	gO = r + 1
	aO = u | base.B2i32(c&3 != 0)
	gP = aj + gM
	goto a1
a3:
	kQ = *(*int32)(unsafe.Add(a, _consts[71]))
	cE = kQ
	goto a4
a5:
	ef = 0
	kS = m.G1
	if kS == 2 {
		goto di
	}
	az = cE
	y = 8
	al = 17213940
	gR = ef
dj:
	k1 = m.G1
	if k1 == 2 {
		goto dk
	}
	bs = ef
dl:
	k8 = m.G1
	if k8 == 0 {
		goto dm
	}
	gT = ef
	bt = gR
dn:
	k9 = m.G1
	if k9 == 0 {
		goto do
	}
	bu = bt
dp:
	la = m.G1
	gU = 0
	if base.B2i32(la == gU)|base.B2i32(bs == gU) != 0 {
		goto dq
	}
	bv = al
dr:
	ld = m.G1
	if ld == 0 {
		goto ds
	}
	bw = bv
	bx = bu
B:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(bs == 1) != 0 {
		goto dt
	}
	cG = bw
du:
	li = m.G1
	if li != 0 {
		goto dv
	}
	cH = cG + 16
dw:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(bs == 2) != 0 {
		goto dx
	}
	eh = y
dy:
	lm = m.G1
	if lm == 0 {
		goto dz
	}
dA:
	gZ = cH
	g0 = eh
	ei = cG
	g1 = bx
dB:
	ln = m.G1
	if ln == 0 {
		goto dC
	}
	g2 = gZ
	g3 = g0
	g4 = ei
	g5 = g1
dD:
	lo = m.G1
	if lo == 0 {
		goto dE
	}
	ej = g2
dF:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(bs == 3) != 0 {
		goto dG
	}
dH:
	ls = m.G1
	if ls == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lC = m.G1
	if lC == 1 {
		z = cE
		A = U
		B = aP
		C = ed
		D = ee
		E = r
		F = aO
		G = bj
		H = c
		I = ay
		J = aj
		K = aN
		L = bk
		N = o
		O = t
		P = u
		Q = v
		R = bl
		S = 9
		goto a
	}
	aA = ek
	goto a6
di:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 16
	kW = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(kW)))
	kX = *(*int32)(unsafe.Add(a, uint32(cF)))
	kY = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	az = kX
	y = kY
	al = kZ
	gR = k0
	goto dj
h:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = cM
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cI
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = cL
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 16
	ek = 0
	goto n
dk:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	bs = k7
	goto dl
dm:
	gS = *(*int32)(unsafe.Add(a, uint32(al+32)))
	gT = base.B2i32(gS&2 == 0)
	bt = gS
	goto dn
do:
	if gT != 0 {
		bw = al
		bx = bt
		goto B
	}
	if bt&1 == 0 {
		g2 = az
		g3 = y
		g4 = al
		g5 = bt
		goto dD
	}
	eg = y + 16
	if 320 < uint32(eg) {
		bw = al
		bx = eg
		goto B
	}
	bu = eg
	goto dp
dq:
	gV = 0
	m.StepsLeft = b - 1
	lb = Fn1446(m, az, 2, gV, al, bu)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		cI = az
		cJ = y
		cK = al
		cL = bu
		cM = gV
		goto h
	}
	bv = lb
	goto dr
ds:
	le = base.B2i32(y == 0)
	if y == 0 {
		gZ = le
		g0 = y
		ei = bv
		g1 = bu
		goto dB
	}
	base.MemoryFill(m, bv+16, int32(0), y)
	ek = bv
	goto n
dt:
	gW = 0
	m.StepsLeft = b - 1
	lg = Fn1446(m, az, gW, gW, bw, 20)
	a = m.M
	b = m.StepsLeft
	gX = 1
	lh = m.G1
	if lh == gX {
		cI = az
		cJ = y
		cK = bw
		cL = bx
		cM = gX
		goto h
	}
	cG = lg
	goto du
dv:
	cH = az
	goto dw
dx:
	gY = 1
	m.StepsLeft = b - 1
	lk = Fn1441(m, gY, y)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == gY {
		cI = cH
		cJ = y
		cK = cG
		cL = bx
		cM = 2
		goto h
	}
	eh = lk
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(cH))) = eh
	goto dA
dC:
	ek = ei
	goto n
dE:
	lp = *(*int32)(unsafe.Add(a, _consts[17]))
	ej = lp
	goto dF
dG:
	m.StepsLeft = b - 1
	Fn1016(m, ej, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		cI = ej
		cJ = g3
		cK = g4
		cL = g5
		cM = 3
		goto h
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	g6 = aA + 16
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aA+12))))
	if lE&2 == 0 {
		goto dJ
	}
	cO = g6
dK:
	*(*int32)(unsafe.Add(a, uint32(cO))) = ay
	g7 = cO + 4
	*(*int32)(unsafe.Add(a, uint32(g7))) = c
	by = g7
	aQ = cO
	goto a8
dJ:
	lF = *(*int32)(unsafe.Add(a, uint32(g6)))
	cO = lF
	goto dK
a9:
	g8 = lG
	goto ba
bb:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(n == 10) != 0 {
		goto dL
	}
dM:
	goto bc
dL:
	m.StepsLeft = b - 1
	Fn1499(m, aA, c)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		z = aA
		A = U
		B = aP
		C = by
		D = aQ
		E = r
		F = aO
		G = bj
		H = c
		I = ay
		J = aj
		K = aN
		L = bk
		N = o
		O = t
		P = u
		Q = v
		R = bl
		S = 10
		goto a
	}
	goto dM
bd:
	m.StepsLeft = b - 1
	lK = Fn5057(m, aA)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		z = aA
		A = U
		B = aP
		C = by
		D = aQ
		E = r
		F = aO
		G = bj
		H = c
		I = ay
		J = aj
		K = aN
		L = bk
		N = o
		O = t
		P = u
		Q = v
		R = bl
		S = 11
		goto a
	}
	goto be
bf:
	g9 = ay + 12
	el = 1
	cP = aP - el
	lN = base.B2i32(el < cP)
	if el < cP {
		gQ = lN
		aP = cP
		ed = by
		ee = aQ
		ay = g9
		goto a2
	}
	ha = cP
	hb = g9
	goto bg
bh:
	cU = bz + 28
	lQ = base.B2i32(aR != cU)
	if aR != cU {
		gm = lQ
		gn = cQ
		aJ = cR
		ab = cU
		bm = cS
		bn = aR
		bo = cT
		goto aR
	}
	hc = cU
	goto bi
bj:
	if ac == 0 {
		eo = ad
		goto u
	}
	hd = 0
	if hd < aB {
		goto dN
	}
	he = hd
dO:
	hi = ac
	hj = he
	hk = ad
	goto bn
dN:
	he = -1
	goto dO
bl:
	hg = 0
	if em == hg {
		eo = en
		goto u
	}
	hh = hg
	goto bm
bo:
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	goto bp
bq:
	m.StepsLeft = b
	return eo
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, eY, eZ, e0, e1, e2, R, e3, e4, e5, e6, e7, e8, c, s, e int32
	var j, cP, cQ, e9, fa, fb, fc, fd, fe, ff, h, fg, fh, cR, fi, i int32
	var d, fj, fk, fl, cS, fm, fn, bt, fo, cT, ag, fp, fq, fr, fs, ft int32
	var G, fu, fv, fw, fx, fy, fz, fA, t, aA, S, cU, bu, cV, bv, fB int32
	var fC, fD, fE, fF, fG, fH, bw, fI, cW, bx, by, aB, fJ, cX, bz, fK int32
	var fL, aC, fM, bA, fN, cY, cZ, ah, bB, c0, aD, c1, aE, c2, c3, fO int32
	var c4, fP, bC, c5, bD, fQ, fR, c6, fS, fT, fU, fV, c7, c8, c9, da int32
	var fW, fX, fY, fZ, f0, f1, H, f2, f3, f4, f5, f6, db, f7, dc, dd int32
	var de, f8, df, aF, f9, ga, dg, bE, aG, gb, dh, gc, gd, ge, gf, gg int32
	var I, gh, gi, gj, gk, gl, gm, gn, di, f, dj, bF, w, C, bG, gp int32
	var gq, gr, gs, gt, gu, gv, dk, gw, dl, aH, ai, gx, T, aj, gy, dm int32
	var aI, dn, aJ, do, dp, gz, bH, ak, gA, dq, aK, dr, aL, ds, dt, gB int32
	var bI, gC, du, dv, gD, gE, gF, gG, gH, gI, gJ, dw, gK, gL, gM, gN int32
	var gO, gP, gQ, dx, gR, gS, U, bJ, gT, dy, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, dz, g2, g3, g4, g5, g6, g7, g8, aM, bK, g9, ha, dA, bL int32
	var hb, hc, dB, dC, hd, dD, bM, he, hf, hg, hh, hi, hj, hk, J, hl int32
	var hm, hn, dE, ho, hp, y, al, bN, aN, am, hq, dF, bO, V, hr, K int32
	var D, bP, bQ, dG, dH, hs, bR, bS, ht, dI, hu, hv, hw, hx, hy, hz int32
	var hA, dJ, hB, hC, hD, hE, hF, hG, hH, dK, hI, hJ, W, bT, hK, dL int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, dM, hT, hU, hV, hW, hX, hY, hZ int32
	var bU, bV, h0, bW, dN, bX, bY, h1, an, ao, h2, h3, h4, h5, aO, dO int32
	var aP, bZ, b0, b1, aQ, h6, aR, h7, h8, h9, b2, dP, dQ, dR, dS, dT int32
	var b3, ia, z, dU, X, aS, aT, aU, ap, ib, aV, ic, id, ie, aW, ig int32
	var ih, ii, x, dV, E, b4, b5, dW, aq, ij, ik, il, aX, aY, im, in int32
	var io, dX, dY, ip, b6, iq, b7, ir, dZ, aZ, b8, b9, ca, cb, cc, Y int32
	var is, it, a0, iu, ar, iv, iw, ix, iy, iz, L, iA, iB, iC, iD, iE int32
	var iF, iG, u, a1, Z, d0, cd, d1, ce, iH, iI, iJ, iK, iL, iM, iN int32
	var cf, iO, d2, cg, ch, a2, iP, d3, ci, iQ, iR, a3, iS, cj, iT, d4 int32
	var d5, as, ck, d6, a4, d7, a5, d8, d9, iU, ea, iV, cl, eb, cm, iW int32
	var iX, ec, iY, iZ, i0, i1, ed, ee, ef, eg, i2, i3, i4, i5, i6, i7 int32
	var N, i8, i9, ja, jb, jc, aa, eh, a6, cn, co, cp, a7, jd, je, jf int32
	var a8, a9, jg, jh, ji, at, ba, cq, bb, ei, ej, A, jj, jk, jl, jm int32
	var au, ab, O, F, jn, jo, jp, jq, jr, js, jt, ju, ek, jv, el, av int32
	var jw, em, bc, cr, bd, be, jx, aw, cs, jy, jz, en, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, bf, jK, ax, jL, jM, jN, jO, jP, P, jQ int32
	var jR, jS, jT, jU, jV, jW, v, bg, ac, eo, ct, ep, cu, jX, jY, jZ int32
	var j0, j1, j2, j3, cv, j4, eq, cw, cx, bh, j5, er, cy, j6, j7, bi int32
	var j8, cz, j9, es, et, ay, cA, eu, bj, ev, bk, ew, ex, ka, ey, kb int32
	var cB, ez, cC, kc, kd, eA, ke, kf, kg, kh, eB, eC, eD, eE, ki, kj int32
	var kk, kl, km, kn, Q, ko, kp, kq, kr, ks, ad, eF, bl, cD, cE, cF int32
	var bm, kt, ku, kv, bn, bo, kw, kx, ky, az, eG, bp, cG, cH, cI, bq int32
	var kz, kA, kB, br, bs, kC, kD, kE, cJ, eH, eI, eJ, eK, eL, cK, kF int32
	var cL, eM, eN, eO, eP, eQ, cM, kG, eR, kH, kI, kJ, kK, kL, kM, kN int32
	var eS, kO, kP, kQ, kR, kS, kT, kU, eT, kV, kW, ae, cN, kX, eU, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, eV, k6, k7, k8, k9, la, lb, lc, eW int32
	var eX, ld, g, le, k, l, n, o, p, q, r, lf, lg, lh, li, lj int32
	var lk, af, ll, lm, ln int32
	var cO, lo float64
	_, _, _, _, _, _, _ = fR, gU, hL, iX, jx, kd, kY
	B = 0
	eY = m.G1
	if eY == 2 {
		goto r
	}
	c = l0
	s = l1
	e = l2
	j = B
	cP = B
	cQ = B
s:
	e9 = m.G1
	if e9 == 2 {
		goto t
	}
	h = B
u:
	fg = m.G1
	if fg == 0 {
		goto v
	}
	i = cP
	d = cQ
w:
	fj = m.G1
	if fj == 0 {
		goto x
	}
	bt = s
y:
	fo = m.G1
	cT = 0
	if base.B2i32(fo == cT)|base.B2i32(h == cT) != 0 {
		goto z
	}
A:
	f6 = m.G1
	if f6 == 0 {
		goto B
	}
	bE = bt
	aG = e
C:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
E:
	hp = m.G1
	if hp == 0 {
		g = d
		goto a
	}
	y = c
	al = bE
	bN = aG
	aN = h
	am = d
F:
	hq = m.G1
	if hq == 0 {
		goto G
	}
	bO = bN
	V = i
H:
	hr = m.G1
	if hr == 0 {
		goto I
	}
	bR = bO
	bS = j
J:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aN == 2) != 0 {
		goto K
	}
L:
	hZ = m.G1
	if hZ == 0 {
		goto M
	}
	bU = bR
	bV = bS
N:
	h0 = m.G1
	if h0 == 0 {
		goto O
	}
	dN = bU
P:
	bX = dN
	bY = bV
i:
	h1 = m.G1
	if h1 == 0 {
		goto Q
	}
R:
	an = bX
	ao = bY
d:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aN == 3) != 0 {
		goto S
	}
T:
	h4 = m.G1
	if h4 == 0 {
		goto U
	}
	aO = y
	dO = al
	aP = an
	bZ = aN
	b0 = ao
	b1 = V
	aQ = am
V:
	h6 = m.G1
	if h6 != 0 {
		goto W
	}
	aR = aP + 16
X:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(bZ == 4) != 0 {
		goto Y
	}
Z:
	h9 = m.G1
	if h9 == 0 {
		g = aQ
		goto a
	}
	b2 = aO
	dP = aR
	dQ = aP
	dR = bZ
	dS = b0
	dT = b1
	b3 = aQ
aa:
	ia = m.G1
	if ia == 0 {
		goto ab
	}
	z = b2
	dU = dP
	X = dQ
	aS = dR
	aT = dS
	aU = dT
	ap = b3
ac:
	ib = m.G1
	if ib == 0 {
		goto ad
	}
	aV = dU
ae:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(aS == 5) != 0 {
		goto af
	}
ag:
	ie = m.G1
	if ie == 0 {
		goto ah
	}
	aW = aV
ai:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(aS == 6) != 0 {
		goto aj
	}
ak:
	ii = m.G1
	if ii == 0 {
		goto al
	}
	x = z
	dV = aW
	E = X
	b4 = aS
	b5 = aT
	dW = aU
	aq = ap
am:
	ij = m.G1
	if ij == 0 {
		goto an
	}
	aX = dV
	aY = dW
ao:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(b4 == 7) != 0 {
		goto ap
	}
aq:
	io = m.G1
	if io == 0 {
		goto ar
	}
	aZ = x
	b8 = aX
	b9 = E
	ca = b4
	cb = b5
	cc = aY
	Y = aq
as:
	is = m.G1
	if is == 0 {
		goto at
	}
	a0 = b8
au:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(ca == 8) != 0 {
		goto av
	}
aw:
	jc = m.G1
	if jc == 0 {
		g = Y
		goto a
	}
	aa = aZ
	eh = a0
	a6 = b9
	cn = ca
	co = cb
	cp = cc
	a7 = Y
ax:
	jd = m.G1
	if jd == 0 {
		goto ay
	}
	a8 = eh
	a9 = a6
az:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(cn == 9) != 0 {
		goto aA
	}
aB:
	ji = m.G1
	if ji == 0 {
		goto aC
	}
	at = aa
	ba = a8
	cq = a9
	bb = cn
	ei = co
	ej = cp
	A = a7
aD:
	jj = m.G1
	if jj == 0 {
		goto aE
	}
	au = ba
	ab = cq
	O = ei
	F = ej
aF:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(bb == 10) != 0 {
		goto aG
	}
aH:
	jI = m.G1
	if jI == 0 {
		goto aI
	}
	bf = au
aJ:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(bb == 11) != 0 {
		goto aK
	}
aL:
	ks = m.G1
	if ks == 0 {
		g = A
		goto a
	}
	ad = at
	eF = bf
	bl = ab
	cD = bb
	cE = O
	cF = F
	bm = A
aM:
	kt = m.G1
	if kt == 0 {
		goto aN
	}
	bn = eF
	bo = bl
aO:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(cD == 12) != 0 {
		goto aP
	}
aQ:
	ky = m.G1
	if ky == 0 {
		goto aR
	}
	az = ad
	eG = bn
	bp = bo
	cG = cD
	cH = cE
	cI = cF
	bq = bm
aS:
	kz = m.G1
	if kz == 0 {
		goto aT
	}
	br = eG
	bs = bp
aU:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(cG == 13) != 0 {
		goto aV
	}
aW:
	kE = m.G1
	if kE == 0 {
		g = bq
		goto a
	}
	cJ = az
	eH = br
	eI = bs
	eJ = cG
	eK = cH
	eL = cI
	cK = bq
aX:
	kF = m.G1
	if kF == 0 {
		goto aY
	}
	cL = cJ
	eM = eH
	eN = eI
	eO = eJ
	eP = eK
	eQ = eL
	cM = cK
aZ:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(eO == 14) != 0 {
		goto a0
	}
a1:
	lc = m.G1
	if lc == 0 {
		goto a2
	}
	eW = cL
	eX = cM
a3:
	ld = m.G1
	if ld == 0 {
		goto a4
	}
a5:
	g = eX
a:
	le = m.G1
	if le == 0 {
		goto a6
	}
a7:
	m.StepsLeft = b
	return
r:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 24
	e2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	c = e3
	s = e4
	e = e5
	j = e8
	cP = e6
	cQ = e7
	goto s
b:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = r
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(af))) = k
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = o
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 24
	m.StepsLeft = b
	return
t:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	h = ff
	goto u
v:
	fh = m.G0
	cR = fh - 48
	m.G0 = cR
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	i = fi - 51
	d = cR
	goto w
x:
	switch i {
	case 0:
		eW = c
		eX = d
		goto a3
	default:
		cL = c
		eM = s
		eN = e
		eO = h
		eP = j
		eQ = i
		cM = d
		goto aZ
	case 3:
	case 17:
		y = c
		al = s
		bN = e
		aN = h
		am = d
		goto F
	case 31:
		aO = c
		dO = s
		aP = e
		bZ = h
		b0 = j
		b1 = i
		aQ = d
		goto V
	case 57:
		b2 = c
		dP = s
		dQ = e
		dR = h
		dS = j
		dT = i
		b3 = d
		goto aa
	case 72:
		z = c
		dU = s
		X = e
		aS = h
		aT = j
		aU = i
		ap = d
		goto ac
	case 74:
		x = c
		dV = s
		E = e
		b4 = h
		b5 = j
		dW = i
		aq = d
		goto am
	case 85:
		aZ = c
		b8 = s
		b9 = e
		ca = h
		cb = j
		cc = i
		Y = d
		goto as
	case 86:
		aa = c
		eh = s
		a6 = e
		cn = h
		co = j
		cp = i
		a7 = d
		goto ax
	case 87:
		at = c
		ba = s
		cq = e
		bb = h
		ei = j
		ej = i
		A = d
		goto aD
	case 90:
		ad = c
		eF = s
		bl = e
		cD = h
		cE = j
		cF = i
		bm = d
		goto aM
	case 92:
		az = c
		eG = s
		bp = e
		cG = h
		cH = j
		cI = i
		bq = d
		goto aS
	case 93:
		cJ = c
		eH = s
		eI = e
		eJ = h
		eK = j
		eL = i
		cK = d
		goto aX
	}
	cO = *(*float64)(unsafe.Add(a, uint32(e+16)))
	if base.F64_eq(base.F64_abs(cO), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a8
	}
	cS = base.F64_ne(cO, float64(0))
	if cS == 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = cO
	bt = cS
	goto y
a8:
	fk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	if fl == 45 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn5546(m, c, 16777625, 8)
	a = m.M
	b = m.StepsLeft
	g = d
	goto a
ba:
	m.StepsLeft = b - 1
	Fn5547(m, c, 45)
	a = m.M
	b = m.StepsLeft
	goto bb
a9:
	fm = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	if fn == 45 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn5546(m, c, 16891756, 3)
	a = m.M
	b = m.StepsLeft
	g = d
	goto a
bc:
	m.StepsLeft = b - 1
	Fn5547(m, c, 45)
	a = m.M
	b = m.StepsLeft
	goto bd
z:
	ag = 0
	fp = m.G1
	if fp == 2 {
		goto be
	}
	t = c
	aA = 16833223
	S = d
	cU = ag
	bu = ag
	cV = ag
	bv = ag
bf:
	fB = m.G1
	if fB == 2 {
		goto bg
	}
	bw = ag
bh:
	fI = m.G1
	if fI == 0 {
		goto bi
	}
	by = cU
	aB = cV
bj:
	fJ = m.G1
	cX = 0
	if base.B2i32(fJ == cX)|base.B2i32(bw == cX) != 0 {
		goto bk
	}
	aC = by
bl:
	fM = m.G1
	if fM != 0 {
		goto bm
	}
	bA = base.B2i32(aC < 0)
bn:
	fN = m.G1
	if fN == 0 {
		goto bo
	}
	bC = aC
	c5 = bA
	bD = bv
bp:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(bw == 1) != 0 {
		goto bq
	}
br:
	fT = m.G1
	if fT == 0 {
		goto bs
	}
e:
	fV = m.G1
	if fV == 0 {
		goto bt
	}
j:
	f5 = m.G1
	if f5 == 1 {
		k = c
		l = bt
		n = e
		o = j
		p = i
		q = d
		r = 0
		goto b
	}
	goto A
be:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 28
	ft = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	fv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(G)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(G)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	t = fu
	aA = fA
	S = fv
	cU = fw
	bu = fx
	cV = fy
	bv = fz
	goto bf
k:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = da
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = t
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = c9
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 28
	goto j
bg:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bw = fH
	goto bh
bi:
	cW = m.G0
	bx = cW - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = S
	by = cW
	aB = bx
	goto bj
bk:
	bz = 0
	m.StepsLeft = b - 1
	fK = Fn6024(m, bz, bz, aA, S)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		c7 = by
		c8 = bu
		c9 = bv
		da = bz
		goto k
	}
	aC = fK
	goto bl
bm:
	bA = bu
	goto bn
bo:
	if bA != 0 {
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	cZ = aC + 1
	ah = cY + cZ
	bB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(bB) < uint32(ah) {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = S
	fP = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bC = cY + fP
	c5 = ah
	bD = cZ
	goto bp
bu:
	if bB == 0 {
		goto bw
	}
	aD = bB
bx:
	if uint32(aD) < uint32(ah) {
		goto by
	}
	c2 = aD
bz:
	c3 = t + 8
	fO = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.StepsLeft = b - 1
	c4 = Fn6055(m, fO, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	if c4 == 0 {
		goto e
	}
	goto bv
bw:
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(t+4))) = c0
	aD = c0
	goto bx
by:
	c1 = aD
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = c1 << 1
	if uint32(aE) < uint32(ah) {
		c1 = aE
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = aE
	c2 = aE
	goto bz
bq:
	m.StepsLeft = b - 1
	fR = Fn6024(m, bC, bD, aA, S)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	fS = m.G1
	if fS == c6 {
		c7 = bC
		c8 = c5
		c9 = bD
		da = c6
		goto k
	}
	goto br
bs:
	fU = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = fU - 1
	goto e
bt:
	m.G0 = aB + 16
	goto j
B:
	db = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	dc = Fn6036(m, db, 46, f7)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		goto bB
	}
	dd = -1
bC:
	if dd != -1 {
		g = d
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	df = Fn6036(m, de, 101, f8)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto bD
	}
	aF = -1
bE:
	f9 = base.B2i32(aF != -1)
	if aF != -1 {
		goto bF
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = ga
bG:
	bE = f9
	aG = dg
	goto C
bB:
	dd = dc - db
	goto bC
bD:
	aF = df - de
	goto bE
bF:
	dg = aF
	goto bG
D:
	dh = 2
	gc = m.G1
	if gc == dh {
		goto bH
	}
	di = B
	f = c
	dj = B
	bF = B
	w = dh
	C = aG
	bG = 16891757
bI:
	gp = m.G1
	if gp == 2 {
		goto bJ
	}
	dk = B
bK:
	gw = m.G1
	if gw == 0 {
		goto bL
	}
	aH = di
	ai = dj
bM:
	gx = m.G1
	if gx|aH == 0 {
		goto bN
	}
	gC = m.G1
	du = 0
	if base.B2i32(gC == du)|base.B2i32(dk == du) != 0 {
		goto bO
	}
bP:
	g8 = m.G1
	if g8 == 0 {
		goto bQ
	}
	aM = aH
	bK = bF
l:
	g9 = m.G1
	if g9 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if w != 0 {
		goto bS
	}
bT:
	ha = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dA = ha
bU:
	bL = dA
bV:
	hb = m.G1
	if hb == 0 {
		goto bW
	}
	dD = bL
bX:
	bM = dD
m:
	he = m.G1
	if he == 0 {
		goto bY
	}
c:
	dE = 1
	ho = m.G1
	if ho == dE {
		k = c
		l = bE
		n = aG
		o = j
		p = i
		q = d
		r = dE
		goto b
	}
	goto E
bH:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 28
	gg = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(I)))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(I)+16))
	gm = *(*int32)(unsafe.Add(a, uint32(I)+20))
	gn = *(*int32)(unsafe.Add(a, uint32(I)+24))
	di = gl
	f = gh
	dj = gn
	bF = gm
	w = gk
	C = gi
	bG = gj
	goto bI
bZ:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = ai
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 28
	goto c
bJ:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	dk = gv
	goto bK
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = base.B2i32(uint32(dl) < uint32(C))
	ai = dl
	goto bM
bN:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ai == C {
		goto b0
	}
	ak = ai + w
	if uint32(ak) <= uint32(T) {
		goto b1
	}
	if T == 0 {
		goto b2
	}
	aK = T
b3:
	if uint32(aK) < uint32(ak) {
		goto b4
	}
	ds = aK
b5:
	dt = f + 8
	gB = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.StepsLeft = b - 1
	bI = Fn6055(m, gB, ds)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dt))) = bI
	if bI != 0 {
		aM = bI
		bK = ak
		goto l
	}
	bL = 0
	goto bV
b0:
	aj = w + C
	if uint32(aj) <= uint32(T) {
		goto b6
	}
	if T == 0 {
		goto b7
	}
	aI = T
b8:
	if uint32(aI) < uint32(aj) {
		goto b9
	}
	do = aI
ca:
	dp = f + 8
	gz = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.StepsLeft = b - 1
	bH = Fn6055(m, gz, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dp))) = bH
	if bH == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	bM = bH
	goto m
b6:
	gy = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	bM = gy
	goto m
b7:
	dm = 1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dm
	aI = dm
	goto b8
b9:
	dn = aI
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = dn << 1
	if uint32(aJ) < uint32(aj) {
		dn = aJ
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aJ
	do = aJ
	goto ca
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aM = gA
	bK = ak
	goto l
b2:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dq
	aK = dq
	goto b3
b4:
	dr = aK
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = dr << 1
	if uint32(aL) < uint32(ak) {
		dr = aL
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aL
	ds = aL
	goto b5
bO:
	dv = 0
	gD = m.G1
	if gD == 2 {
		goto cd
	}
	dw = dv
ce:
	gK = m.G1
	if gK == 2 {
		goto cf
	}
	dx = dv
cg:
	gR = m.G1
	if gR == 0 {
		goto ch
	}
	bJ = dw
ci:
	gT = m.G1
	dy = 0
	if base.B2i32(gT == dy)|base.B2i32(dx == dy) != 0 {
		goto cj
	}
ck:
	gW = m.G1
	if gW == 0 {
		goto cl
	}
cm:
	g7 = m.G1
	if g7 == 1 {
		goto bZ
	}
	goto bP
cd:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dw = gJ
	goto ce
cn:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + dz
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = bJ
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + dz
	goto cm
cf:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	dx = gQ
	goto cg
ch:
	gS = m.G0
	U = gS - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 340
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16783700
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 16864196
	*(*int32)(unsafe.Add(a, uint32(U))) = 16828490
	bJ = U
	goto ci
cj:
	m.StepsLeft = b - 1
	gU = Fn6012(m, 17843864, 16936608, bJ)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto cn
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	dA = aM
	goto bU
bS:
	base.MemoryFill(m, aM+ai, int32(0), w)
	goto bT
bW:
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = hc - (w + C)
	if dB != 0 {
		goto co
	}
cp:
	hd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	dD = hd
	goto bX
co:
	dC = bL + C
	base.MemoryCopy(m, dC+w, dC, dB)
	goto cp
bY:
	if w == 0 {
		goto c
	}
	base.MemoryCopy(m, bM+C, bG, w)
	goto c
G:
	dF = *(*int32)(unsafe.Add(a, uint32(bN+16)))
	m.StepsLeft = b - 1
	Fn5546(m, y, 16891764, 2)
	a = m.M
	b = m.StepsLeft
	bO = dF
	V = dF
	goto H
I:
	K = bO
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if D != 68 {
		goto cr
	}
	hs = *(*int32)(unsafe.Add(a, uint32(K+16)))
	K = hs
	goto cq
cs:
	bR = K
	bS = bP
	goto J
cr:
	if D != 123 {
		goto ct
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(K+28))))
	dH = base.B2i32(dG == 0)
	if dG == 0 {
		bX = dH
		bY = D
		goto i
	}
	an = dH
	ao = D
	goto d
ct:
	if D == 82 {
		bU = K
		bV = D
		goto N
	}
	bP = base.B2i32(D != 54)
	if D != 54 {
		goto cs
	}
	lo = *(*float64)(unsafe.Add(a, uint32(K+16)))
	bQ = base.F64_gt(lo, float64(0))
	if bQ != 0 {
		bX = bQ
		bY = bP
		goto i
	}
	an = bQ
	ao = bP
	goto d
K:
	dI = 0
	hu = m.G1
	if hu == 2 {
		goto cu
	}
	dJ = dI
cv:
	hB = m.G1
	if hB == 2 {
		goto cw
	}
	dK = dI
cx:
	hI = m.G1
	if hI == 0 {
		goto cy
	}
	bT = dJ
cz:
	hK = m.G1
	dL = 0
	if base.B2i32(hK == dL)|base.B2i32(dK == dL) != 0 {
		goto cA
	}
cB:
	hN = m.G1
	if hN == 0 {
		goto cC
	}
cD:
	hY = m.G1
	if hY == 1 {
		k = y
		l = al
		n = bR
		o = bS
		p = V
		q = am
		r = 2
		goto b
	}
	goto L
cu:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	dJ = hA
	goto cv
cE:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = 0
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + dM
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = bT
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + dM
	goto cD
cw:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	dK = hH
	goto cx
cy:
	hJ = m.G0
	W = hJ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 487
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16814220
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(W))) = 16912678
	bT = W
	goto cz
cA:
	m.StepsLeft = b - 1
	hL = Fn6012(m, 17843864, 16936608, bT)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		goto cE
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bU+28))))
	if bW != 0 {
		an = bW
		ao = bV
		goto d
	}
	dN = bW
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5547(m, y, 43)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn5611(m, y, al, V)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		k = y
		l = al
		n = an
		o = ao
		p = V
		q = am
		r = 3
		goto b
	}
	goto T
U:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if h5 == 123 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	Fn5546(m, y, 16902835, 2)
	a = m.M
	b = m.StepsLeft
	g = am
	goto a
cF:
	m.StepsLeft = b - 1
	Fn5547(m, y, 42)
	a = m.M
	b = m.StepsLeft
	goto cG
W:
	aR = dO
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5575(m, aO, aR)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = aO
		l = aR
		n = aP
		o = b0
		p = b1
		q = aQ
		r = 4
		goto b
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn5546(m, b2, 16824280, 3)
	a = m.M
	b = m.StepsLeft
	g = b3
	goto a
ad:
	m.StepsLeft = b - 1
	Fn5547(m, z, 40)
	a = m.M
	b = m.StepsLeft
	aV = X + 16
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5575(m, z, aV)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		k = z
		l = aV
		n = X
		o = aT
		p = aU
		q = ap
		r = 5
		goto b
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5547(m, z, 47)
	a = m.M
	b = m.StepsLeft
	aW = X + 32
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5575(m, z, aW)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		k = z
		l = aW
		n = X
		o = aT
		p = aU
		q = ap
		r = 6
		goto b
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5547(m, z, 41)
	a = m.M
	b = m.StepsLeft
	g = ap
	goto a
an:
	m.StepsLeft = b - 1
	Fn5547(m, x, 47)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(E+40)))
	il = *(*int32)(unsafe.Add(a, uint32(E+44)))
	aX = il
	aY = ik
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5550(m, x, aY, aX)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		k = x
		l = aX
		n = E
		o = b5
		p = aY
		q = aq
		r = 7
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5547(m, x, 47)
	a = m.M
	b = m.StepsLeft
	dX = E + 2
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if dY&16 != 0 {
		goto cH
	}
	b6 = dY
cI:
	if b6&4 != 0 {
		goto cJ
	}
	b7 = b6
cK:
	if b7&8 != 0 {
		goto cL
	}
	dZ = b7
cM:
	if dZ&128 == 0 {
		g = aq
		goto a
	}
	m.StepsLeft = b - 1
	Fn5546(m, x, 16822026, 1)
	a = m.M
	b = m.StepsLeft
	g = aq
	goto a
cH:
	m.StepsLeft = b - 1
	Fn5546(m, x, 16823242, 1)
	a = m.M
	b = m.StepsLeft
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	b6 = ip
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn5546(m, x, 16828421, 1)
	a = m.M
	b = m.StepsLeft
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	b7 = iq
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5546(m, x, 16780657, 1)
	a = m.M
	b = m.StepsLeft
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	dZ = ir
	goto cM
at:
	it = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = it
	a0 = Y + 16
	goto au
av:
	ar = 0
	iv = m.G1
	if iv == 2 {
		goto cN
	}
	u = aZ
	a1 = 16886036
	Z = a0
	d0 = ar
	cd = ar
	d1 = ar
	ce = ar
cO:
	iH = m.G1
	if iH == 2 {
		goto cP
	}
	cf = ar
cQ:
	iO = m.G1
	if iO == 0 {
		goto cR
	}
	ch = d0
	a2 = d1
cS:
	iP = m.G1
	d3 = 0
	if base.B2i32(iP == d3)|base.B2i32(cf == d3) != 0 {
		goto cT
	}
	a3 = ch
cU:
	iS = m.G1
	if iS != 0 {
		goto cV
	}
	cj = base.B2i32(a3 < 0)
cW:
	iT = m.G1
	if iT == 0 {
		goto cX
	}
	cl = a3
	eb = cj
	cm = ce
cY:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(cf == 1) != 0 {
		goto cZ
	}
c0:
	iZ = m.G1
	if iZ == 0 {
		goto c1
	}
f:
	i1 = m.G1
	if i1 == 0 {
		goto c2
	}
n:
	jb = m.G1
	if jb == 1 {
		k = aZ
		l = a0
		n = b9
		o = cb
		p = cc
		q = Y
		r = 8
		goto b
	}
	goto aw
cN:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 28
	iz = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(L)))
	iB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(L)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(L)+24))
	iG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	u = iA
	a1 = iG
	Z = iB
	d0 = iC
	cd = iD
	d1 = iE
	ce = iF
	goto cO
o:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = eg
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ed
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ee
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = ef
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 28
	goto n
cP:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	cf = iN
	goto cQ
cR:
	d2 = m.G0
	cg = d2 - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = Z
	ch = d2
	a2 = cg
	goto cS
cT:
	ci = 0
	m.StepsLeft = b - 1
	iQ = Fn6024(m, ci, ci, a1, Z)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		ed = ch
		ee = cd
		ef = ce
		eg = ci
		goto o
	}
	a3 = iQ
	goto cU
cV:
	cj = cd
	goto cW
cX:
	if cj != 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	d5 = a3 + 1
	as = d4 + d5
	ck = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(ck) < uint32(as) {
		goto c3
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = Z
	iV = *(*int32)(unsafe.Add(a, uint32(u+8)))
	cl = d4 + iV
	eb = as
	cm = d5
	goto cY
c3:
	if ck == 0 {
		goto c5
	}
	a4 = ck
c6:
	if uint32(a4) < uint32(as) {
		goto c7
	}
	d8 = a4
c8:
	d9 = u + 8
	iU = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.StepsLeft = b - 1
	ea = Fn6055(m, iU, d8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	if ea == 0 {
		goto f
	}
	goto c4
c5:
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(u+4))) = d6
	a4 = d6
	goto c6
c7:
	d7 = a4
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = d7 << 1
	if uint32(a5) < uint32(as) {
		d7 = a5
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = a5
	d8 = a5
	goto c8
cZ:
	m.StepsLeft = b - 1
	iX = Fn6024(m, cl, cm, a1, Z)
	a = m.M
	b = m.StepsLeft
	ec = 1
	iY = m.G1
	if iY == ec {
		ed = cl
		ee = eb
		ef = cm
		eg = ec
		goto o
	}
	goto c0
c1:
	i0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i0 - 1
	goto f
c2:
	m.G0 = a2 + 16
	goto n
ay:
	m.StepsLeft = b - 1
	Fn5547(m, aa, 34)
	a = m.M
	b = m.StepsLeft
	je = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	jf = *(*int32)(unsafe.Add(a, uint32(a6+20)))
	a8 = je
	a9 = jf
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5550(m, aa, a8, a9)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		k = aa
		l = a8
		n = a9
		o = co
		p = cp
		q = a7
		r = 9
		goto b
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5547(m, aa, 34)
	a = m.M
	b = m.StepsLeft
	g = a7
	goto a
aE:
	jk = *(*int32)(unsafe.Add(a, uint32(ba)))
	jl = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	jm = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	au = jm
	ab = jl
	O = jk
	F = A + 40
	goto aF
aG:
	jo = m.G1
	if jo == 2 {
		goto da
	}
	ek = 0
db:
	jv = m.G1
	if jv == 0 {
		goto dc
	}
dd:
	jz = m.G1
	en = 0
	if base.B2i32(jz == en)|base.B2i32(ek == en) != 0 {
		goto de
	}
df:
	jB = m.G1
	if jB == 0 {
		goto dg
	}
g:
	jH = m.G1
	if jH == 1 {
		k = at
		l = au
		n = ab
		o = O
		p = F
		q = A
		r = 10
		goto b
	}
	goto aH
dh:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	goto g
da:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	ek = ju
	goto db
dc:
	el = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(uint32(el) <= uint32(ab)) {
		goto dd
	}
	av = ab - el
	jw = *(*int32)(unsafe.Add(a, uint32(O+4)))
	em = *(*int32)(unsafe.Add(a, uint32(O+12)))
	bc = 0
	cr = jw - 1
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(uint32(cr-bc)>>1) + bc
	be = *(*int32)(unsafe.Add(a, uint32(em+bd<<2)))
	if be == av {
		goto dj
	}
	jx = base.B2i32(uint32(be) < uint32(av))
	if uint32(be) < uint32(av) {
		goto dk
	}
	aw = bc
dl:
	if uint32(be) < uint32(av) {
		goto dm
	}
	cs = bd - 1
dn:
	if uint32(aw) <= uint32(cs) {
		bc = aw
		cr = cs
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + au - 1
	jy = *(*int32)(unsafe.Add(a, uint32(em+aw<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = av - jy
	goto g
dj:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = au + bd
	goto g
dk:
	aw = bd + 1
	goto dl
dm:
	cs = cr
	goto dn
de:
	m.StepsLeft = b - 1
	Fn5941(m, 16783780, 16864100, 93, 16820071)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto dh
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = jJ
	bf = A + 32
	goto aJ
aK:
	ax = 0
	jL = m.G1
	if jL == 2 {
		goto do
	}
	v = at
	bg = 16863254
	ac = bf
	eo = ax
	ct = ax
	ep = ax
	cu = ax
dp:
	jX = m.G1
	if jX == 2 {
		goto dq
	}
	cv = ax
dr:
	j4 = m.G1
	if j4 == 0 {
		goto ds
	}
	cx = eo
	bh = ep
dt:
	j5 = m.G1
	er = 0
	if base.B2i32(j5 == er)|base.B2i32(cv == er) != 0 {
		goto du
	}
	bi = cx
dv:
	j8 = m.G1
	if j8 != 0 {
		goto dw
	}
	cz = base.B2i32(bi < 0)
dx:
	j9 = m.G1
	if j9 == 0 {
		goto dy
	}
	cB = bi
	ez = cz
	cC = cu
dz:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(cv == 1) != 0 {
		goto dA
	}
dB:
	kf = m.G1
	if kf == 0 {
		goto dC
	}
h:
	kh = m.G1
	if kh == 0 {
		goto dD
	}
p:
	kr = m.G1
	if kr == 1 {
		k = at
		l = bf
		n = ab
		o = O
		p = F
		q = A
		r = 11
		goto b
	}
	goto aL
do:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 28
	jP = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(P)))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	jU = *(*int32)(unsafe.Add(a, uint32(P)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(P)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	v = jQ
	bg = jW
	ac = jR
	eo = jS
	ct = jT
	ep = jU
	cu = jV
	goto dp
q:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eE
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = eD
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 28
	goto p
dq:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cv = j3
	goto dr
ds:
	eq = m.G0
	cw = eq - 16
	m.G0 = cw
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = ac
	cx = eq
	bh = cw
	goto dt
du:
	cy = 0
	m.StepsLeft = b - 1
	j6 = Fn6024(m, cy, cy, bg, ac)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		eB = cx
		eC = ct
		eD = cu
		eE = cy
		goto q
	}
	bi = j6
	goto dv
dw:
	cz = ct
	goto dx
dy:
	if cz != 0 {
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	et = bi + 1
	ay = es + et
	cA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(cA) < uint32(ay) {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ac
	kb = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cB = es + kb
	ez = ay
	cC = et
	goto dz
dE:
	if cA == 0 {
		goto dG
	}
	bj = cA
dH:
	if uint32(bj) < uint32(ay) {
		goto dI
	}
	ew = bj
dJ:
	ex = v + 8
	ka = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.StepsLeft = b - 1
	ey = Fn6055(m, ka, ew)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	if ey == 0 {
		goto h
	}
	goto dF
dG:
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(v+4))) = eu
	bj = eu
	goto dH
dI:
	ev = bj
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ev << 1
	if uint32(bk) < uint32(ay) {
		ev = bk
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = bk
	ew = bk
	goto dJ
dA:
	m.StepsLeft = b - 1
	kd = Fn6024(m, cB, cC, bg, ac)
	a = m.M
	b = m.StepsLeft
	eA = 1
	ke = m.G1
	if ke == eA {
		eB = cB
		eC = ez
		eD = cC
		eE = eA
		goto q
	}
	goto dB
dC:
	kg = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = kg - 1
	goto h
dD:
	m.G0 = bh + 16
	goto p
aN:
	m.StepsLeft = b - 1
	Fn5547(m, ad, 34)
	a = m.M
	b = m.StepsLeft
	ku = *(*int32)(unsafe.Add(a, uint32(bl+40)))
	kv = *(*int32)(unsafe.Add(a, uint32(bl+44)))
	bn = ku
	bo = kv
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5550(m, ad, bn, bo)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		k = ad
		l = bn
		n = bo
		o = cE
		p = cF
		q = bm
		r = 12
		goto b
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5547(m, ad, 34)
	a = m.M
	b = m.StepsLeft
	g = bm
	goto a
aT:
	m.StepsLeft = b - 1
	Fn5547(m, az, 58)
	a = m.M
	b = m.StepsLeft
	kA = *(*int32)(unsafe.Add(a, uint32(bp+40)))
	kB = *(*int32)(unsafe.Add(a, uint32(bp+44)))
	br = kA
	bs = kB
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5550(m, az, br, bs)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		k = az
		l = br
		n = bs
		o = cH
		p = cI
		q = bq
		r = 13
		goto b
	}
	goto aW
aY:
	m.StepsLeft = b - 1
	Fn5546(m, cJ, 16834881, 4)
	a = m.M
	b = m.StepsLeft
	g = cK
	goto a
a0:
	eR = 0
	kH = m.G1
	if kH == 2 {
		goto dL
	}
	eS = eR
dM:
	kO = m.G1
	if kO == 2 {
		goto dN
	}
	eT = eR
dO:
	kV = m.G1
	if kV == 0 {
		goto dP
	}
	cN = eS
dQ:
	kX = m.G1
	eU = 0
	if base.B2i32(kX == eU)|base.B2i32(eT == eU) != 0 {
		goto dR
	}
dS:
	k0 = m.G1
	if k0 == 0 {
		goto dT
	}
dU:
	lb = m.G1
	if lb == 1 {
		k = cL
		l = eM
		n = eN
		o = eP
		p = eQ
		q = cM
		r = 14
		goto b
	}
	goto a1
dL:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	eS = kN
	goto dM
dV:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = 0
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	eV = 4
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + eV
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = cN
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + eV
	goto dU
dN:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	eT = kU
	goto dO
dP:
	kW = m.G0
	ae = kW - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 598
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 16847778
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 16864139
	*(*int32)(unsafe.Add(a, uint32(ae))) = 16912678
	cN = ae
	goto dQ
dR:
	m.StepsLeft = b - 1
	kY = Fn6012(m, 17843864, 16936608, cN)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		goto dV
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn5546(m, eW, 16839630, 5)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	m.G0 = g + 48
	goto a7
}
func Fn5692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, hE, hF, hG, hH, hI, A, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, c, bi, e3, e4, e5, e6, Z, aa, S, ab, T, hU, hV, hW int32
	var hX, hY, hZ, h0, d, h1, h2, e7, e8, e9, ac, ad, ae, t, h3, h4 int32
	var fa, bj, bk, bl, h5, fb, h6, h7, aH, h8, fc, h9, cM, cN, fd, fe int32
	var bm, bn, bo, ia, ff, ib, ic, aI, bp, fg, fh, id, cO, cP, ie, cQ int32
	var ig, bq, af, F, G, H, ih, ii, ij, ik, il, im, br, J, U, in int32
	var cR, io, fi, fj, bs, az, cS, ip, iq, ir, cT, is, it, fk, fl, fm int32
	var cU, bt, bu, iu, iv, iw, fn, ix, fo, fp, cV, iy, fq, iz, bv, cW int32
	var aA, iA, cX, iB, iC, iD, iE, iF, iG, iH, cY, iI, fr, V, fs, iJ int32
	var iK, iL, iM, ft, iN, iO, iP, fu, iQ, iR, fv, iS, iT, iU, iV, iW int32
	var fw, iX, fx, iY, fy, fz, fA, fB, ag, aJ, iZ, cZ, i0, i1, i2, fC int32
	var i3, fD, bw, c0, u, i4, i5, fE, c1, fF, bx, c2, c3, c4, v, c5 int32
	var w, r, i6, fG, c6, i7, i8, i9, ja, fH, fI, jb, s, B, C, q int32
	var z, x, jc, jd, je, jf, aB, jg, jh, ji, jj, jk, ah, jl, jm, jn int32
	var jo, jp, jq, jr, ai, aj, fJ, by, fK, bz, bA, js, jt, ju, jv, jw int32
	var jx, jy, bB, jz, jA, fL, jB, bC, aK, jC, c7, jD, fM, fN, fO, aL int32
	var bD, K, bE, bF, bG, jE, fP, jF, jG, c8, jH, jI, c9, da, db, dc int32
	var dd, de, jJ, fQ, jK, jL, fR, fS, fT, fU, fV, fW, jM, jN, df, jO int32
	var jP, jQ, jR, dg, dh, di, dj, dk, dl, dm, jS, jT, jU, jV, jW, jX int32
	var ak, jY, jZ, j0, fX, j1, dn, j2, do, j3, j4, j5, dp, al, j6, j7 int32
	var j8, fY, fZ, f0, aC, L, aM, bH, aN, aO, j9, ka, kb, kc, kd, ke int32
	var dq, kf, kg, kh, bI, dr, ds, ki, kj, kk, kl, km, kn, ko, kp, f1 int32
	var f2, kq, kr, f3, ks, kt, ku, kv, kw, kx, ky, dt, kz, kA, kB, f4 int32
	var kC, bJ, kD, kE, aP, aQ, aR, aS, aT, aU, kF, kG, kH, aD, kI, kJ int32
	var kK, kL, kM, am, kN, kO, kP, kQ, kR, kS, kT, an, ao, f5, bK, f6 int32
	var bL, bM, kU, kV, kW, kX, kY, kZ, k0, bN, k1, k2, f7, k3, bO, aV int32
	var k4, du, k5, f8, f9, ga, aW, bP, N, bQ, bR, bS, k6, gb, k7, k8 int32
	var dv, k9, la, dw, dx, dy, dz, dA, dB, lb, gc, lc, ld, gd, ge, gf int32
	var gg, gh, gi, le, lf, dC, lg, lh, li, lj, dD, dE, dF, dG, dH, dI int32
	var dJ, lk, ll, lm, ln, lo, lp, ap, lq, lr, ls, gj, lt, dK, lu, aX int32
	var aY, aZ, a0, a1, a2, lv, lw, lx, aE, ly, lz, lA, lB, lC, aq, lD int32
	var lE, lF, lG, lH, lI, lJ, ar, as, gk, bT, gl, bU, bV, lK, lL, lM int32
	var lN, lO, lP, lQ, bW, lR, lS, gm, lT, bX, a3, lU, dL, lV, gn, gp int32
	var gq, a4, bY, O, bZ, b0, b1, lW, gr, lX, lY, dM, lZ, l2, dN, dO int32
	var dP, dQ, dR, dS, l3, gs, l4, l5, gt, gu, gv, gw, gx, gy, l6, l7 int32
	var dT, l8, l9, ma, mb, dU, dV, dW, dX, dY, dZ, d0, mc, md, me, mf int32
	var mg, mh, at, mi, mj, mk, gz, ml, d1, mm, b2, b3, b4, b5, b6, b7 int32
	var mn, mo, mp, b8, d2, d3, d4, d5, d6, mq, gA, gB, gC, b9, ca, d7 int32
	var d8, d9, mr, cb, ms, ea, mt, mu, mv, mw, mx, my, mz, eb, mA, gD int32
	var W, gE, mB, mC, mD, mE, gF, mF, mG, mH, gG, mI, mJ, gH, mK, mL int32
	var mM, mN, mO, gI, mP, gJ, mQ, gK, gL, gM, cc, cd, ce, mR, gN, ec int32
	var ed, I, mS, mT, mU, ee, ef, eg, a5, a6, a7, a8, a9, ba, bb, mV int32
	var mW, mX, mY, mZ, cf, bc, cg, m0, eh, m1, m2, m3, m4, m5, m6, m7 int32
	var ei, m8, gO, X, gP, m9, na, nb, nc, gQ, nd, ne, nf, gR, ng, nh int32
	var gS, ni, nj, nk, nl, nm, gT, nn, ej, no, gU, ek, el, em, en, eo int32
	var ep, eq, er, es, np, nq, ch, nr, gV, ns, nt, nu, nv, nw, ci, nx int32
	var ny, nz, nA, et, eu, bd, gW, nB, nC, nD, nE, nF, nG, nH, gX, nI int32
	var nJ, ev, ew, nK, gY, nL, nM, gZ, nN, nO, nP, nQ, nR, nS, nT, cj int32
	var nU, nV, nW, g0, nX, g1, nY, g2, g3, ex, ey, ez, eA, eB, eC, eD int32
	var eE, nZ, n0, ck, cl, n1, g4, n2, n3, n4, n5, n6, cm, n7, n8, n9 int32
	var oa, eF, eG, be, g5, ob, oc, od, oe, of, og, oh, g6, oi, oj, eH int32
	var eI, ok, g7, ol, om, g8, on, oo, op, oq, or, os, ot, cn, ou, ov int32
	var ow, g9, ox, ha, oy, hb, hc, eJ, eK, eL, eM, eN, eO, eP, eQ, oz int32
	var hd, oA, co, cp, oB, he, oC, oD, oE, oF, oG, cq, oH, oI, oJ, oK int32
	var eR, eS, bf, hf, oL, oM, oN, oO, oP, oQ, oR, hg, oS, oT, eT, eU int32
	var oU, hh, oV, oW, hi, oX, oY, oZ, o0, o1, o2, o3, cr, o4, o5, o6 int32
	var hj, o7, hk, o8, aF, cs, ct, bg, cu, cv, cw, cx, cy, cz, o9, pa int32
	var pb, pc, pd, hl, P, Q, aG, R, Y, au, av, aw, ax, ay, pe, eV int32
	var y, pf, pg, ph, eW, hm, hn, ho, hp, cA, cB, bh, cC, cD, cE, cF int32
	var cG, cH, cI, pi, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, pj, pk int32
	var eX, eY, pl, hA, pm, pn, po, pp, pq, cJ, pr, ps, pt, pu, eZ, e0 int32
	var cK, hB, pv, pw, px, py, pz, pA, pB, hC, pC, pD, e1, e2, pE, hD int32
	var pF, pG, pH, pI, pJ, pK, pL, pM, pN, cL, pO, pP, pQ, pR, pS, e int32
	var f, g, h, i, j, k, l, n, o, p, pT, pU, pV, pW, pX, pY int32
	var D, pZ, p0, p1 int32
	_, _, _, _ = jP, lh, l9, pF
	E = 0
	hE = m.G1
	if hE == 2 {
		goto B
	}
	c = l0
	bi = l1
	e3 = E
	e4 = E
	e5 = E
	e6 = E
	Z = E
	aa = E
	S = E
	ab = E
	T = E
C:
	hU = m.G1
	if hU == 2 {
		goto D
	}
	d = E
E:
	h1 = m.G1
	if h1 == 0 {
		goto F
	}
	ac = e3
	ad = e4
	ae = e5
	t = e6
G:
	h3 = m.G1
	if h3 == 0 {
		goto H
	}
	bk = bi
	bl = ad
I:
	h5 = m.G1
	fb = 0
	if base.B2i32(h5 == fb)|base.B2i32(d == fb) != 0 {
		goto J
	}
	aH = ac
K:
	h8 = m.G1
	if h8 == 0 {
		goto L
	}
	bm = bk
	bn = bl
	bo = ae
M:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(d == 1) != 0 {
		goto N
	}
O:
	ic = m.G1
	if ic == 0 {
		cA = c
		cB = bm
		bh = aH
		cC = bn
		cD = bo
		cE = Z
		cF = aa
		cG = S
		cH = ab
		cI = T
		goto c
	}
	aI = bm
	bp = aH
	fg = bn
	fh = bo
P:
	id = m.G1
	if id == 0 {
		goto Q
	}
	bq = fg
	af = fh
	F = Z
	G = aa
	H = ab
R:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
T:
	ij = m.G1
	if ij == 0 {
		goto U
	}
	br = bp
	J = S
	U = T
V:
	in = m.G1
	if in == 0 {
		goto W
	}
	bs = aI
	az = br
	cS = bq
X:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
	cT = cS
Z:
	is = m.G1
	if is == 0 {
		goto aa
	}
	fm = bs
ab:
	cU = fm
	bt = az
	bu = cT
ac:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
ae:
	iw = m.G1
	if iw == 0 {
		goto af
	}
	fo = cU
	fp = bt
	cV = bu
ag:
	iy = m.G1
	if iy == 0 {
		goto ah
	}
	bv = fo
	cW = fp
	aA = af
ai:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	fx = bv
ak:
	iY = m.G1
	if iY == 0 {
		goto al
	}
	fz = fx
am:
	fA = fz
	fB = cW
	ag = cV
	aJ = aA
an:
	iZ = m.G1
	if iZ == 0 {
		goto ao
	}
	fF = fA
	bx = fB
	c2 = ag
	c3 = aJ
	c4 = F
	v = G
	c5 = J
	w = H
	r = U
ap:
	i6 = m.G1
	if i6 == 0 {
		goto aq
	}
	c6 = fF
ar:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(d == 6) != 0 {
		goto as
	}
at:
	i9 = m.G1
	if i9 == 0 {
		goto au
	}
	s = c6
	B = bx
	C = c2
	q = c3
	z = c4
	x = c5
av:
	jc = m.G1
	if jc == 0 {
		goto aw
	}
ax:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 7) != 0 {
		goto ay
	}
az:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	dn = C
aB:
	j2 = m.G1
	if j2 == 0 {
		P = c
		Q = s
		aG = B
		R = dn
		Y = q
		au = z
		av = v
		aw = x
		ax = w
		ay = r
		goto b
	}
	do = dn
aC:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
aE:
	j5 = m.G1
	if j5 == 0 {
		goto aF
	}
	aC = B
	L = do
	aM = z
	bH = v
	aN = x
	aO = w
aG:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(d == 10) != 0 {
		goto aH
	}
	bJ = bH
aI:
	kD = m.G1
	if kD == 0 {
		goto aJ
	}
	aP = aC
	aQ = L
	aR = aM
	aS = bJ
	aT = aN
	aU = aO
aK:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 12) != 0 {
		goto aN
	}
	dK = aQ
aO:
	lu = m.G1
	if lu == 0 {
		P = c
		Q = s
		aG = aP
		R = dK
		Y = q
		au = aR
		av = aS
		aw = aT
		ax = aU
		ay = r
		goto b
	}
	aX = aP
	aY = dK
	aZ = aR
	a0 = aS
	a1 = aT
	a2 = aU
aP:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 13) != 0 {
		goto aQ
	}
aR:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(d == 14) != 0 {
		goto aS
	}
	d1 = aY
aT:
	mm = m.G1
	if mm == 0 {
		P = c
		Q = s
		aG = aX
		R = d1
		Y = q
		au = aZ
		av = a0
		aw = a1
		ax = a2
		ay = r
		goto b
	}
	b2 = aX
	b3 = d1
	b4 = aZ
	b5 = a0
	b6 = a1
	b7 = a2
aU:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
aW:
	mp = m.G1
	if mp == 0 {
		gK = b2
		gL = b3
		gM = b4
		cc = b5
		cd = b6
		ce = b7
		goto aX
	}
	b8 = b2
	d2 = b3
	d3 = b4
	d4 = b5
	d5 = b6
	d6 = b7
aY:
	mq = m.G1
	if mq == 0 {
		goto aZ
	}
	gB = b8
a0:
	gC = gB
	b9 = d2
	ca = d3
	d7 = d4
	d8 = d5
	d9 = d6
a1:
	mr = m.G1
	if mr != 0 {
		goto a2
	}
	cb = c + 264
a3:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(d == 16) != 0 {
		goto a4
	}
	gJ = cb
a5:
	mQ = m.G1
	if mQ == 0 {
		goto a6
	}
a7:
	gK = gJ
	gL = b9
	gM = ca
	cc = d7
	cd = d8
	ce = d9
aX:
	mR = m.G1
	if mR == 0 {
		goto a8
	}
	ef = s
	eg = gK
	a5 = gL
	a6 = q
	a7 = gM
	a8 = cc
	a9 = cd
	ba = ce
	bb = r
a9:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(d == 17) != 0 {
		goto ba
	}
bb:
	mX = m.G1
	if mX == 0 {
		goto bc
	}
	cf = c
	bc = ef
	cg = eg
bd:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(d == 18) != 0 {
		goto be
	}
	ej = cf
bf:
	no = m.G1
	if no == 0 {
		goto bg
	}
	gU = ej
	ek = bc
	el = cg
	em = a5
	en = a6
	eo = a7
	ep = a8
	eq = a9
	er = ba
	es = bb
bh:
	np = m.G1
	if np == 0 {
		goto bi
	}
	ch = gU
bj:
	nr = m.G1
	if base.B2i32(nr == 0)|base.B2i32(d == 19) != 0 {
		goto bk
	}
	g1 = ch
bl:
	nY = m.G1
	if nY == 0 {
		goto bm
	}
	g2 = g1
	g3 = ek
	ex = el
	ey = em
	ez = en
	eA = eo
	eB = ep
	eC = eq
	eD = er
	eE = es
bn:
	nZ = m.G1
	if nZ == 0 {
		goto bo
	}
	ck = g2
	cl = g3
bp:
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(d == 20) != 0 {
		goto bq
	}
	ha = ck
br:
	oy = m.G1
	if oy == 0 {
		goto bs
	}
	hb = ha
	hc = cl
	eJ = ex
	eK = ey
	eL = ez
	eM = eA
	eN = eB
	eO = eC
	eP = eD
	eQ = eE
bt:
	oz = m.G1
	if oz == 0 {
		goto bu
	}
	co = hb
	cp = hc
bv:
	oB = m.G1
	if base.B2i32(oB == 0)|base.B2i32(d == 21) != 0 {
		goto bw
	}
	hk = co
bx:
	o8 = m.G1
	if o8 == 0 {
		goto by
	}
	aF = hk
	cs = cp
	ct = eJ
	bg = eK
	cu = eL
	cv = eM
	cw = eN
	cx = eO
	cy = eP
	cz = eQ
bz:
	o9 = m.G1
	if base.B2i32(o9 == 0)|base.B2i32(d == 22) != 0 {
		goto bA
	}
bB:
	pb = m.G1
	if base.B2i32(pb == 0)|base.B2i32(d == 23) != 0 {
		goto bC
	}
	hl = bg
bD:
	P = aF
	Q = cs
	aG = ct
	R = hl
	Y = cu
	au = cv
	av = cw
	aw = cx
	ax = cy
	ay = cz
b:
	pe = m.G1
	if pe == 0 {
		goto bE
	}
	hn = P
	ho = Q
	hp = aG
bF:
	cA = hn
	cB = ho
	bh = hp
	cC = R
	cD = Y
	cE = au
	cF = av
	cG = aw
	cH = ax
	cI = ay
c:
	pi = m.G1
	if pi == 0 {
		goto bG
	}
	hq = cA
	hr = cB
	hs = bh
	ht = cC
	hu = cD
	hv = cE
	hw = cF
	hx = cG
	hy = cH
	hz = cI
bH:
	pj = m.G1
	if pj == 0 {
		goto bI
	}
	eX = hq
	eY = hr
bJ:
	pl = m.G1
	if base.B2i32(pl == 0)|base.B2i32(d == 24) != 0 {
		goto bK
	}
bL:
	pS = m.G1
	if pS == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 44
	hI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(A)))
	hK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hP = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+36))
	hS = *(*int32)(unsafe.Add(a, uint32(A)+40))
	hT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = hJ
	bi = hT
	e3 = hK
	e4 = hL
	e5 = hM
	e6 = hN
	Z = hO
	aa = hP
	S = hQ
	ab = hR
	T = hS
	goto C
a:
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = p
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 4
	pY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = o
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 44
	m.StepsLeft = b
	return 0
D:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	d = h0
	goto E
F:
	h2 = m.G0
	e7 = h2 - 80
	m.G0 = e7
	e8 = c + 200
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	ac = e8
	ad = e9
	ae = e9 - 47
	t = e7
	goto G
H:
	switch ae {
	case 0:
		aI = bi
		bp = ac
		fg = ad
		fh = ae
		goto P
	case 1:
		fF = bi
		bx = ac
		c2 = ad
		c3 = ae
		c4 = Z
		v = aa
		c5 = S
		w = ab
		r = T
		goto ap
	default:
	}
	h4 = base.B2i32(ad != 148)
	if ad != 148 {
		ef = h4
		eg = ac
		a5 = ad
		a6 = ae
		a7 = Z
		a8 = aa
		a9 = S
		ba = ab
		bb = T
		goto a9
	}
	fa = 164
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = fa
	bj = *(*int32)(unsafe.Add(a, uint32(c+180)))
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = fa
	bk = t + 68
	bl = t + 56
	goto I
J:
	m.StepsLeft = b - 1
	h6 = Fn5696(m, c, bk, ac, bl)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		e = c
		f = bk
		g = ac
		h = bl
		i = ae
		j = Z
		k = aa
		l = S
		n = ab
		o = T
		p = 0
		goto a
	}
	aH = h6
	goto K
L:
	fc = *(*int32)(unsafe.Add(a, uint32(c+368)))
	if fc == 0 {
		goto k
	}
	if fc == 17232336 {
		cM = 4
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c+288)))
	if h9 != 17232360 {
		goto k
	}
	cM = 8
l:
	cN = aH + 2
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cN))))
	fe = cM | fd
	*(*uint16)(unsafe.Add(a, uint32(cN))) = uint16(fe)
	bm = fe
	bn = cN
	bo = fd
	goto M
k:
	cM = 0
	goto l
N:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	ff = 1
	ib = m.G1
	if ib == ff {
		e = c
		f = bm
		g = aH
		h = bn
		i = bo
		j = Z
		k = aa
		l = S
		n = ab
		o = T
		p = ff
		goto a
	}
	goto O
Q:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(c+368))) = cO
	cP = c + 4
	ie = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 1
	cQ = c + 16
	ig = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cO
	bq = cO
	af = cP
	F = cQ
	G = ie
	H = ig
	goto R
S:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		e = c
		f = aI
		g = bp
		h = bq
		i = af
		j = F
		k = G
		l = S
		n = H
		o = T
		p = 2
		goto a
	}
	goto T
U:
	ik = *(*int32)(unsafe.Add(a, uint32(c+196)))
	il = *(*int32)(unsafe.Add(a, uint32(c+192)))
	im = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = base.B2i32(im != 4)
	J = il
	U = ik
	goto V
W:
	if br != 0 {
		cR = c + 24
		io = *(*int32)(unsafe.Add(a, uint32(cR)))
		fi = 1
		fj = io << (uint(fi) % 32)
		*(*int32)(unsafe.Add(a, uint32(cR))) = fj
		bs = (aI + fi) & 65535
		az = cR
		cS = fj
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	cU = aI
	bt = br
	bu = bq
	goto ac
Y:
	m.StepsLeft = b - 1
	iq = Fn5628(m, c, 25, bs)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		e = c
		f = bs
		g = az
		h = cS
		i = af
		j = F
		k = G
		l = J
		n = H
		o = U
		p = 3
		goto a
	}
	cT = iq
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	*(*int32)(unsafe.Add(a, uint32(af))) = G
	it = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = int32(uint32(it) >> 1)
	fk = *(*int32)(unsafe.Add(a, uint32(c+200)))
	fl = base.B2i32(fk != 4)
	if fk != 4 {
		fo = fl
		fp = az
		cV = cT
		goto ag
	}
	fm = fl
	goto ab
ad:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		e = c
		f = cU
		g = bt
		h = bu
		i = af
		j = F
		k = G
		l = J
		n = H
		o = U
		p = 4
		goto a
	}
	goto ae
af:
	fn = c + 192
	ix = *(*int32)(unsafe.Add(a, uint32(fn)))
	fA = fn
	fB = bt
	ag = bu
	aJ = ix
	goto an
ah:
	fq = c + 196
	iz = *(*int32)(unsafe.Add(a, uint32(fq)))
	bv = c + 264
	cW = fq
	aA = iz
	goto ai
aj:
	cX = 0
	iB = m.G1
	if iB == 2 {
		goto bN
	}
	cY = cX
bO:
	iI = m.G1
	if iI == 0 {
		goto bP
	}
	V = cX
	fs = cX
bQ:
	iJ = m.G1
	if iJ == 0 {
		goto bR
	}
	iM = m.G1
	ft = 0
	if base.B2i32(iM == ft)|base.B2i32(cY == ft) != 0 {
		goto bS
	}
bT:
	iO = m.G1
	if iO == 0 {
		goto bU
	}
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(cY == 1) != 0 {
		goto bV
	}
bW:
	iR = m.G1
	if iR == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iX = m.G1
	if iX == 1 {
		e = c
		f = bv
		g = cW
		h = cV
		i = aA
		j = F
		k = G
		l = J
		n = H
		o = U
		p = 5
		goto a
	}
	fx = fw
	goto ak
n:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = fv
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	fw = 0
	goto m
bN:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	cY = iH
	goto bO
bP:
	m.StepsLeft = b - 1
	fr = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	V = fr
	fs = base.B2i32(fr == 0)
	goto bQ
bR:
	if fs == 0 {
		goto bY
	}
bZ:
	fw = base.B2i32(V != 0)
	goto m
bY:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 71
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aA
	iK = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(V)+21)) = uint8(iK)
	iL = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = iL
	m.StepsLeft = b - 1
	Fn5589(m, bv, V)
	a = m.M
	b = m.StepsLeft
	goto bZ
bS:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		fv = 0
		goto n
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	fu = 1
	iQ = m.G1
	if iQ == fu {
		fv = fu
		goto n
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c+188))) = 163
	fy = c + 192
	*(*int32)(unsafe.Add(a, uint32(fy))) = aA
	fz = fy
	goto am
ao:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+196)))
	if ag == 0 {
		bw = F
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if i0 != 1 {
		bw = F
		goto o
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fC = i2 + 2
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(fC))))
	fD = i3 & 65534
	*(*uint16)(unsafe.Add(a, uint32(fC))) = uint16(fD)
	bw = fD
o:
	c0 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = b - 1
	u = Fn6052(m, c0)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto d
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(u-4))))
	if i4&3 == 0 {
		goto d
	}
	if c0 == 0 {
		goto d
	}
	base.MemoryFill(m, u, int32(0), c0)
d:
	if u == 0 {
		gU = c
		ek = cZ
		el = u
		em = ag
		en = aJ
		eo = bw
		ep = G
		eq = J
		er = H
		es = U
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cZ
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = J
	i5 = 48
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(i5)
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = fE + 1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	cA = c
	cB = fE
	bh = u
	cC = c1
	cD = aJ
	cE = bw
	cF = G
	cG = J
	cH = H
	cI = U
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 1
	fG = c + 368
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	c6 = fG
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		e = c
		f = c6
		g = bx
		h = c2
		i = c3
		j = c4
		k = v
		l = c5
		n = w
		o = r
		p = 6
		goto a
	}
	goto at
au:
	ja = *(*int32)(unsafe.Add(a, uint32(c+196)))
	fH = *(*int32)(unsafe.Add(a, uint32(bx)))
	fI = c + 192
	jb = *(*int32)(unsafe.Add(a, uint32(fI)))
	s = jb
	B = fH
	C = c + 188
	q = ja
	z = fI
	x = fH - 23
	goto av
aw:
	switch x {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 43:
		gC = B
		b9 = C
		ca = z
		d7 = v
		d8 = x
		d9 = w
		goto a1
	case 13:
		aX = B
		aY = C
		aZ = z
		a0 = v
		a1 = x
		a2 = w
		goto aP
	case 35:
		do = C
		goto aC
	case 42:
		b2 = B
		b3 = C
		b4 = z
		b5 = v
		b6 = x
		b7 = w
		goto aU
	case 44:
		aP = B
		aQ = C
		aR = z
		aS = v
		aT = x
		aU = w
		goto aK
	default:
		b8 = B
		d2 = C
		d3 = z
		d4 = v
		d5 = x
		d6 = w
		goto aY
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		e = c
		f = s
		g = B
		h = C
		i = q
		j = z
		k = v
		l = x
		n = w
		o = r
		p = 7
		goto a
	}
	goto az
aA:
	aB = 0
	jg = m.G1
	if jg == 2 {
		goto b0
	}
	ai = c
	aj = C
	fJ = aB
	by = aB
	fK = aB
	bz = aB
	bA = aB
b1:
	js = m.G1
	if js == 2 {
		goto b2
	}
	bB = aB
b3:
	jz = m.G1
	if jz == 0 {
		goto b4
	}
	bC = fJ
	aK = fK
b5:
	jC = m.G1
	if jC == 0 {
		goto b6
	}
	aL = ai
	bD = aj
	K = bC
	bE = by
	bF = bz
	bG = bA
b7:
	jE = m.G1
	fP = 0
	if base.B2i32(jE == fP)|base.B2i32(bB == fP) != 0 {
		goto b8
	}
	c8 = bE
b9:
	jH = m.G1
	if jH == 0 {
		goto ca
	}
	c9 = aL
	da = bD
	db = K
	dc = c8
	dd = bF
	de = bG
cb:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(bB == 1) != 0 {
		goto cc
	}
cd:
	jL = m.G1
	if jL == 0 {
		goto ce
	}
	fR = c9
	fS = da
	fT = db
	fU = dc
	fV = dd
	fW = de
cf:
	jM = m.G1
	if jM == 0 {
		goto cg
	}
	df = fR
ch:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(bB == 2) != 0 {
		goto ci
	}
cj:
	jR = m.G1
	if jR == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	j1 = m.G1
	if j1 == 1 {
		e = c
		f = s
		g = B
		h = C
		i = q
		j = z
		k = v
		l = x
		n = w
		o = r
		p = 8
		goto a
	}
	dn = fX
	goto aB
b0:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 28
	jk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(ah)))
	jm = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	jr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = jl
	aj = jr
	fJ = jm
	by = jo
	fK = jn
	bz = jp
	bA = jq
	goto b1
e:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = dm
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = dl
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 28
	fX = 0
	goto p
b2:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bB = jy
	goto b3
b4:
	jA = m.G0
	fL = jA - 16
	m.G0 = fL
	jB = *(*int32)(unsafe.Add(a, uint32(aj)))
	bC = base.B2i32(jB != 23)
	aK = fL
	goto b5
b6:
	if bC != 0 {
		c9 = ai
		da = aj
		db = bC
		dc = by
		dd = bz
		de = bA
		goto cb
	}
	m.StepsLeft = b - 1
	c7 = Fn6054(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		fR = ai
		fS = aj
		fT = c7
		fU = by
		fV = bz
		fW = bA
		goto cf
	}
	jD = *(*int32)(unsafe.Add(a, uint32(ai)))
	fM = jD + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	fO = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	aL = fN
	bD = fO
	K = c7
	bE = ai + 316
	bF = fO - fN
	bG = fM
	goto b7
b8:
	m.StepsLeft = b - 1
	jF = Fn5568(m, bE, aL, bF)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		dg = aL
		dh = bD
		di = K
		dj = bE
		dk = bF
		dl = bG
		dm = 0
		goto e
	}
	c8 = jF
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bG
	jI = 10
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(jI)
	m.G0 = aK + 16
	fX = K
	goto p
cc:
	m.StepsLeft = b - 1
	Fn5941(m, 16882035, 16864238, 2362, 16838225)
	a = m.M
	b = m.StepsLeft
	fQ = 1
	jK = m.G1
	if jK == fQ {
		dg = c9
		dh = da
		di = db
		dj = dc
		dk = dd
		dl = de
		dm = fQ
		goto e
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 20
	jN = *(*int32)(unsafe.Add(a, _consts[10]))
	df = jN
	goto ch
ci:
	m.StepsLeft = b - 1
	jP = Fn6012(m, df, 16925499, aK)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		dg = df
		dh = fS
		di = fT
		dj = fU
		dk = fV
		dl = fW
		dm = 2
		goto e
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		e = c
		f = s
		g = B
		h = do
		i = q
		j = z
		k = v
		l = x
		n = w
		o = r
		p = 9
		goto a
	}
	goto aE
aF:
	dp = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	m.StepsLeft = b - 1
	al = Fn6052(m, dp)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto f
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(al-4))))
	if j6&3 == 0 {
		goto f
	}
	if dp == 0 {
		goto f
	}
	base.MemoryFill(m, al, int32(0), dp)
f:
	j7 = base.B2i32(al == 0)
	if al == 0 {
		g2 = c
		g3 = s
		ex = j7
		ey = al
		ez = q
		eA = z
		eB = v
		eC = x
		eD = w
		eE = r
		goto bn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = j8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(c+196)))
	f0 = *(*int32)(unsafe.Add(a, uint32(c+192)))
	aC = f0
	L = al
	aM = fY
	bH = c + 316
	aN = fZ
	aO = fZ - f0
	goto aG
aH:
	ka = m.G1
	if ka == 2 {
		goto cl
	}
	bI = bH
	dr = aC
	ds = aO
cm:
	ki = m.G1
	kj = m.G1
	if kj == 2 {
		goto cn
	}
	f1 = 0
co:
	if base.B2i32(ki == 0)|base.B2i32(f1 == 0) != 0 {
		goto cp
	}
	f3 = bI
cq:
	ks = m.G1
	if ks == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	kC = m.G1
	if kC == 1 {
		e = c
		f = s
		g = aC
		h = L
		i = q
		j = aM
		k = bH
		l = aN
		n = aO
		o = r
		p = 10
		goto a
	}
	bJ = f4
	goto aI
cl:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 12
	ke = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(ke)))
	kf = *(*int32)(unsafe.Add(a, uint32(dq)))
	kg = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	bI = kf
	dr = kg
	ds = kh
	goto cm
cs:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = f2
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bI
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(dt)+8)) = ds
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 12
	f4 = 0
	goto q
cn:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	f1 = kp
	goto co
cp:
	f2 = 0
	m.StepsLeft = b - 1
	kq = Fn5569(m, bI, dr, ds, f2)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto cs
	}
	f3 = kq
	goto cq
cr:
	f4 = f3
	goto q
aJ:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aM
	kE = 62
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(kE)
	P = c
	Q = s
	aG = aC
	R = L
	Y = q
	au = aM
	av = bJ
	aw = aN
	ax = aO
	ay = r
	goto b
aL:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		e = c
		f = s
		g = aP
		h = aQ
		i = q
		j = aR
		k = aS
		l = aT
		n = aU
		o = r
		p = 11
		goto a
	}
	goto aM
aN:
	aD = 0
	kI = m.G1
	if kI == 2 {
		goto ct
	}
	an = c
	ao = aQ
	f5 = aD
	bK = aD
	f6 = aD
	bL = aD
	bM = aD
cu:
	kU = m.G1
	if kU == 2 {
		goto cv
	}
	bN = aD
cw:
	k1 = m.G1
	if k1 == 0 {
		goto cx
	}
	bO = f5
	aV = f6
cy:
	k4 = m.G1
	if k4 == 0 {
		goto cz
	}
	aW = an
	bP = ao
	N = bO
	bQ = bK
	bR = bL
	bS = bM
cA:
	k6 = m.G1
	gb = 0
	if base.B2i32(k6 == gb)|base.B2i32(bN == gb) != 0 {
		goto cB
	}
	dv = bQ
cC:
	k9 = m.G1
	if k9 == 0 {
		goto cD
	}
	dw = aW
	dx = bP
	dy = N
	dz = dv
	dA = bR
	dB = bS
cE:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(bN == 1) != 0 {
		goto cF
	}
cG:
	ld = m.G1
	if ld == 0 {
		goto cH
	}
	gd = dw
	ge = dx
	gf = dy
	gg = dz
	gh = dA
	gi = dB
cI:
	le = m.G1
	if le == 0 {
		goto cJ
	}
	dC = gd
cK:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(bN == 2) != 0 {
		goto cL
	}
cM:
	lj = m.G1
	if lj == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lt = m.G1
	if lt == 1 {
		e = c
		f = s
		g = aP
		h = aQ
		i = q
		j = aR
		k = aS
		l = aT
		n = aU
		o = r
		p = 12
		goto a
	}
	dK = gj
	goto aO
ct:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 28
	kM = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(am)))
	kO = *(*int32)(unsafe.Add(a, uint32(am)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(am)+16))
	kR = *(*int32)(unsafe.Add(a, uint32(am)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(am)+24))
	kT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = kN
	ao = kT
	f5 = kO
	bK = kQ
	f6 = kP
	bL = kR
	bM = kS
	goto cu
g:
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = dJ
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 4
	lp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = dG
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = dI
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 28
	gj = 0
	goto r
cv:
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX - 4
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	bN = k0
	goto cw
cx:
	k2 = m.G0
	f7 = k2 - 16
	m.G0 = f7
	k3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	bO = base.B2i32(k3 != 67)
	aV = f7
	goto cy
cz:
	if bO != 0 {
		dw = an
		dx = ao
		dy = bO
		dz = bK
		dA = bL
		dB = bM
		goto cE
	}
	m.StepsLeft = b - 1
	du = Fn6054(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		gd = an
		ge = ao
		gf = du
		gg = bK
		gh = bL
		gi = bM
		goto cI
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(an)))
	f8 = k5 + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	aW = f9
	bP = ga
	N = du
	bQ = an + 316
	bR = ga - f9
	bS = f8
	goto cA
cB:
	m.StepsLeft = b - 1
	k7 = Fn5568(m, bQ, aW, bR)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		dD = aW
		dE = bP
		dF = N
		dG = bQ
		dH = bR
		dI = bS
		dJ = 0
		goto g
	}
	dv = k7
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bS
	la = 79
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(la)
	m.G0 = aV + 16
	gj = N
	goto r
cF:
	m.StepsLeft = b - 1
	Fn5941(m, 16877982, 16864238, 5115, 16838187)
	a = m.M
	b = m.StepsLeft
	gc = 1
	lc = m.G1
	if lc == gc {
		dD = dw
		dE = dx
		dF = dy
		dG = dz
		dH = dA
		dI = dB
		dJ = gc
		goto g
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 20
	lf = *(*int32)(unsafe.Add(a, _consts[10]))
	dC = lf
	goto cK
cL:
	m.StepsLeft = b - 1
	lh = Fn6012(m, dC, 16925499, aV)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		dD = dC
		dE = ge
		dF = gf
		dG = gg
		dH = gh
		dI = gi
		dJ = 2
		goto g
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		e = c
		f = s
		g = aX
		h = aY
		i = q
		j = aZ
		k = a0
		l = a1
		n = a2
		o = r
		p = 13
		goto a
	}
	goto aR
aS:
	aE = 0
	ly = m.G1
	if ly == 2 {
		goto cO
	}
	ar = c
	as = aY
	gk = aE
	bT = aE
	gl = aE
	bU = aE
	bV = aE
cP:
	lK = m.G1
	if lK == 2 {
		goto cQ
	}
	bW = aE
cR:
	lR = m.G1
	if lR == 0 {
		goto cS
	}
	bX = gk
	a3 = gl
cT:
	lU = m.G1
	if lU == 0 {
		goto cU
	}
	a4 = ar
	bY = as
	O = bX
	bZ = bT
	b0 = bU
	b1 = bV
cV:
	lW = m.G1
	gr = 0
	if base.B2i32(lW == gr)|base.B2i32(bW == gr) != 0 {
		goto cW
	}
	dM = bZ
cX:
	lZ = m.G1
	if lZ == 0 {
		goto cY
	}
	dN = a4
	dO = bY
	dP = O
	dQ = dM
	dR = b0
	dS = b1
cZ:
	l3 = m.G1
	if base.B2i32(l3 == 0)|base.B2i32(bW == 1) != 0 {
		goto c0
	}
c1:
	l5 = m.G1
	if l5 == 0 {
		goto c2
	}
	gt = dN
	gu = dO
	gv = dP
	gw = dQ
	gx = dR
	gy = dS
c3:
	l6 = m.G1
	if l6 == 0 {
		goto c4
	}
	dT = gt
c5:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(bW == 2) != 0 {
		goto c6
	}
c7:
	mb = m.G1
	if mb == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ml = m.G1
	if ml == 1 {
		e = c
		f = s
		g = aX
		h = aY
		i = q
		j = aZ
		k = a0
		l = a1
		n = a2
		o = r
		p = 14
		goto a
	}
	d1 = gz
	goto aT
cO:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 28
	lC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(aq)))
	lE = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	lJ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = lD
	as = lJ
	gk = lE
	bT = lG
	gl = lF
	bU = lH
	bV = lI
	goto cP
h:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = d0
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dW
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = dX
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = dZ
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 28
	gz = 0
	goto s
cQ:
	lL = m.G2
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN - 4
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	bW = lQ
	goto cR
cS:
	lS = m.G0
	gm = lS - 16
	m.G0 = gm
	lT = *(*int32)(unsafe.Add(a, uint32(as)))
	bX = base.B2i32(lT != 36)
	a3 = gm
	goto cT
cU:
	if bX != 0 {
		dN = ar
		dO = as
		dP = bX
		dQ = bT
		dR = bU
		dS = bV
		goto cZ
	}
	m.StepsLeft = b - 1
	dL = Fn6054(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	if dL == 0 {
		gt = ar
		gu = as
		gv = dL
		gw = bT
		gx = bU
		gy = bV
		goto c3
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ar)))
	gn = lV + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(as+4)))
	gq = *(*int32)(unsafe.Add(a, uint32(as+8)))
	a4 = gp
	bY = gq
	O = dL
	bZ = ar + 316
	b0 = gq - gp
	b1 = gn
	goto cV
cW:
	m.StepsLeft = b - 1
	lX = Fn5568(m, bZ, a4, b0)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		dU = a4
		dV = bY
		dW = O
		dX = bZ
		dY = b0
		dZ = b1
		d0 = 0
		goto h
	}
	dM = lX
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = dM
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b1
	l2 = 30
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(l2)
	m.G0 = a3 + 16
	gz = O
	goto s
c0:
	m.StepsLeft = b - 1
	Fn5941(m, 16877927, 16864238, 3496, 16838152)
	a = m.M
	b = m.StepsLeft
	gs = 1
	l4 = m.G1
	if l4 == gs {
		dU = dN
		dV = dO
		dW = dP
		dX = dQ
		dY = dR
		dZ = dS
		d0 = gs
		goto h
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 20
	l7 = *(*int32)(unsafe.Add(a, _consts[10]))
	dT = l7
	goto c5
c6:
	m.StepsLeft = b - 1
	l9 = Fn6012(m, dT, 16925499, a3)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		dU = dT
		dV = gu
		dW = gv
		dX = gw
		dY = gx
		dZ = gy
		d0 = 2
		goto h
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		e = c
		f = s
		g = b2
		h = b3
		i = q
		j = b4
		k = b5
		l = b6
		n = b7
		o = r
		p = 15
		goto a
	}
	goto aW
aZ:
	gA = base.B2i32(b8 == 122)
	if b8 == 122 {
		aF = c
		cs = s
		ct = gA
		bg = d2
		cu = q
		cv = d3
		cw = d4
		cx = d5
		cy = d6
		cz = r
		goto bz
	}
	gB = gA
	goto a0
a2:
	cb = gC
	goto a3
a4:
	ea = 0
	mt = m.G1
	if mt == 2 {
		goto c9
	}
	eb = ea
da:
	mA = m.G1
	if mA == 0 {
		goto db
	}
	W = ea
	gE = ea
dc:
	mB = m.G1
	if mB == 0 {
		goto dd
	}
	mE = m.G1
	gF = 0
	if base.B2i32(mE == gF)|base.B2i32(eb == gF) != 0 {
		goto de
	}
df:
	mG = m.G1
	if mG == 0 {
		goto dg
	}
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(eb == 1) != 0 {
		goto dh
	}
di:
	mJ = m.G1
	if mJ == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	mP = m.G1
	if mP == 1 {
		e = c
		f = s
		g = cb
		h = b9
		i = q
		j = ca
		k = d7
		l = d8
		n = d9
		o = r
		p = 16
		goto a
	}
	gJ = gI
	goto a5
u:
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = gH
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO + 4
	gI = 0
	goto t
c9:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	eb = mz
	goto da
db:
	m.StepsLeft = b - 1
	gD = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	W = gD
	gE = base.B2i32(gD == 0)
	goto dc
dd:
	if gE == 0 {
		goto dk
	}
dl:
	gI = base.B2i32(W != 0)
	goto t
dk:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 72
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = q
	mC = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(W)+21)) = uint8(mC)
	mD = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = mD
	m.StepsLeft = b - 1
	Fn5589(m, cb, W)
	a = m.M
	b = m.StepsLeft
	goto dl
de:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		gH = 0
		goto u
	}
	goto df
dg:
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	gG = 1
	mI = m.G1
	if mI == gG {
		gH = gG
		goto u
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 163
	*(*int32)(unsafe.Add(a, uint32(ca))) = q
	goto a7
a8:
	gN = *(*int32)(unsafe.Add(a, uint32(c+208)))
	ec = *(*int32)(unsafe.Add(a, uint32(c+204)))
	ed = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	I = Fn6052(m, ed)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto i
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(I-4))))
	if mS&3 == 0 {
		goto i
	}
	if ed == 0 {
		goto i
	}
	base.MemoryFill(m, I, int32(0), ed)
i:
	if I == 0 {
		hb = c
		hc = s
		eJ = gN
		eK = I
		eL = q
		eM = ec
		eN = cc
		eO = cd
		eP = ce
		eQ = r
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ec
	mT = 103
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(c)))
	ee = mU + 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	P = c
	Q = s
	aG = ee
	R = I
	Y = q
	au = ec
	av = cc
	aw = cd
	ax = ce
	ay = r
	goto b
ba:
	m.StepsLeft = b - 1
	Fn5627(m, c)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		e = c
		f = ef
		g = eg
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		n = ba
		o = bb
		p = 17
		goto a
	}
	goto bb
bc:
	mY = *(*int32)(unsafe.Add(a, uint32(c+192)))
	mZ = *(*int32)(unsafe.Add(a, uint32(c+196)))
	cf = mZ
	bc = c + 264
	cg = mY
	goto bd
be:
	eh = 0
	m1 = m.G1
	if m1 == 2 {
		goto dm
	}
	ei = eh
dn:
	m8 = m.G1
	if m8 == 0 {
		goto do
	}
	X = eh
	gP = eh
dp:
	m9 = m.G1
	if m9 == 0 {
		goto dq
	}
	nc = m.G1
	gQ = 0
	if base.B2i32(nc == gQ)|base.B2i32(ei == gQ) != 0 {
		goto dr
	}
ds:
	ne = m.G1
	if ne == 0 {
		goto dt
	}
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(ei == 1) != 0 {
		goto du
	}
dv:
	nh = m.G1
	if nh == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nn = m.G1
	if nn == 1 {
		e = cf
		f = bc
		g = cg
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		n = ba
		o = bb
		p = 18
		goto a
	}
	ej = gT
	goto bf
w:
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = gS
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 4
	gT = 0
	goto v
dm:
	m2 = m.G2
	m3 = m.G2
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = m4 - 4
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	ei = m7
	goto dn
do:
	m.StepsLeft = b - 1
	gO = Fn6054(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	X = gO
	gP = base.B2i32(gO == 0)
	goto dp
dq:
	if gP == 0 {
		goto dx
	}
dy:
	gT = base.B2i32(X != 0)
	goto v
dx:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 39
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cg
	na = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint8)(unsafe.Add(a, uint32(X)+21)) = uint8(na)
	nb = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = nb
	m.StepsLeft = b - 1
	Fn5589(m, bc, X)
	a = m.M
	b = m.StepsLeft
	goto dy
dr:
	m.StepsLeft = b - 1
	Fn5941(m, 16868774, 16864422, 755, 16847632)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		gS = 0
		goto w
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
du:
	m.StepsLeft = b - 1
	Fn5941(m, 16847646, 16864422, 758, 16847632)
	a = m.M
	b = m.StepsLeft
	gR = 1
	ng = m.G1
	if ng == gR {
		gS = gR
		goto w
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	cA = ej
	cB = bc
	bh = 0
	cC = a5
	cD = a6
	cE = a7
	cF = a8
	cG = a9
	cH = ba
	cI = bb
	goto c
bi:
	*(*int32)(unsafe.Add(a, uint32(t))) = 36
	nq = *(*int32)(unsafe.Add(a, _consts[10]))
	ch = nq
	goto bj
bk:
	gV = 0
	ns = m.G1
	if ns == 2 {
		goto dz
	}
	et = ch
	eu = 16925499
	bd = t
	gW = gV
dA:
	nB = m.G1
	if nB == 2 {
		goto dB
	}
	gX = gV
dC:
	nI = m.G1
	if nI == 0 {
		goto dD
	}
	ew = gW
dE:
	nK = m.G1
	gY = 0
	if base.B2i32(nK == gY)|base.B2i32(gX == gY) != 0 {
		goto dF
	}
	gZ = bd
dG:
	nN = m.G1
	if nN == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nX = m.G1
	if nX == 1 {
		e = ch
		f = ek
		g = el
		h = em
		i = en
		j = eo
		k = ep
		l = eq
		n = er
		o = es
		p = 19
		goto a
	}
	g1 = g0
	goto bl
dz:
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv - 16
	nw = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, uint32(ci)))
	ny = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	et = nx
	eu = ny
	bd = nz
	gW = nA
	goto dA
dI:
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = 0
	nQ = m.G2
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nQ))) = nS + 4
	nT = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = et
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ew
	nU = m.G2
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = nW + 16
	g0 = 0
	goto x
dB:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 4
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	gX = nH
	goto dC
dD:
	nJ = m.G0
	ev = nJ - 16
	m.G0 = ev
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bd
	ew = ev
	goto dE
dF:
	m.StepsLeft = b - 1
	nL = Fn5876(m, et, eu, bd)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		goto dI
	}
	gZ = nL
	goto dG
dH:
	m.G0 = ew + 16
	g0 = gZ
	goto x
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 20
	n0 = *(*int32)(unsafe.Add(a, _consts[10]))
	ck = n0
	cl = t + 48
	goto bp
bq:
	g4 = 0
	n2 = m.G1
	if n2 == 2 {
		goto dJ
	}
	eF = ck
	eG = 16925499
	be = cl
	g5 = g4
dK:
	ob = m.G1
	if ob == 2 {
		goto dL
	}
	g6 = g4
dM:
	oi = m.G1
	if oi == 0 {
		goto dN
	}
	eI = g5
dO:
	ok = m.G1
	g7 = 0
	if base.B2i32(ok == g7)|base.B2i32(g6 == g7) != 0 {
		goto dP
	}
	g8 = be
dQ:
	on = m.G1
	if on == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ox = m.G1
	if ox == 1 {
		e = ck
		f = cl
		g = ex
		h = ey
		i = ez
		j = eA
		k = eB
		l = eC
		n = eD
		o = eE
		p = 20
		goto a
	}
	ha = g9
	goto br
dJ:
	n3 = m.G2
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n5 - 16
	n6 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(n6)))
	n7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	n8 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	eF = n7
	eG = n8
	be = n9
	g5 = oa
	goto dK
dS:
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(op))) = 0
	oq = m.G2
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(oq))) = os + 4
	ot = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eF
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = eI
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow + 16
	g9 = 0
	goto y
dL:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 4
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	g6 = oh
	goto dM
dN:
	oj = m.G0
	eH = oj - 16
	m.G0 = eH
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = be
	eI = eH
	goto dO
dP:
	m.StepsLeft = b - 1
	ol = Fn5876(m, eF, eG, be)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == 1 {
		goto dS
	}
	g8 = ol
	goto dQ
dR:
	m.G0 = eI + 16
	g9 = g8
	goto y
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	hd = 16
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = hd
	oA = *(*int32)(unsafe.Add(a, _consts[10]))
	co = oA
	cp = t + hd
	goto bv
bw:
	he = 0
	oC = m.G1
	if oC == 2 {
		goto dT
	}
	eR = co
	eS = 16925499
	bf = cp
	hf = he
dU:
	oL = m.G1
	if oL == 2 {
		goto dV
	}
	hg = he
dW:
	oS = m.G1
	if oS == 0 {
		goto dX
	}
	eU = hf
dY:
	oU = m.G1
	hh = 0
	if base.B2i32(oU == hh)|base.B2i32(hg == hh) != 0 {
		goto dZ
	}
	hi = bf
d0:
	oX = m.G1
	if oX == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	o7 = m.G1
	if o7 == 1 {
		e = co
		f = cp
		g = eJ
		h = eK
		i = eL
		j = eM
		k = eN
		l = eO
		n = eP
		o = eQ
		p = 21
		goto a
	}
	hk = hj
	goto bx
dT:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 16
	oG = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(oG)))
	oH = *(*int32)(unsafe.Add(a, uint32(cq)))
	oI = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	eR = oH
	eS = oI
	bf = oJ
	hf = oK
	goto dU
d2:
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = 0
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 4
	o3 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = eR
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = eS
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = eU
	o4 = m.G2
	o5 = m.G2
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = o6 + 16
	hj = 0
	goto z
dV:
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO - 4
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	hg = oR
	goto dW
dX:
	oT = m.G0
	eT = oT - 16
	m.G0 = eT
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = bf
	eU = eT
	goto dY
dZ:
	m.StepsLeft = b - 1
	oV = Fn5876(m, eR, eS, bf)
	a = m.M
	b = m.StepsLeft
	oW = m.G1
	if oW == 1 {
		goto d2
	}
	hi = oV
	goto d0
d1:
	m.G0 = eU + 16
	hj = hi
	goto z
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	m.StepsLeft = b - 1
	Fn5627(m, aF)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		e = aF
		f = cs
		g = ct
		h = bg
		i = cu
		j = cv
		k = cw
		l = cx
		n = cy
		o = cz
		p = 22
		goto a
	}
	goto bB
bC:
	m.StepsLeft = b - 1
	pc = Fn5742(m, aF, bg)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		e = aF
		f = cs
		g = ct
		h = bg
		i = cu
		j = cv
		k = cw
		l = cx
		n = cy
		o = cz
		p = 23
		goto a
	}
	hl = pc
	goto bD
bE:
	eV = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(28)))
	m.StepsLeft = b - 1
	y = Fn6052(m, eV)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto j
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(y-4))))
	if pf&3 == 0 {
		goto j
	}
	if eV == 0 {
		goto j
	}
	base.MemoryFill(m, y, int32(0), eV)
j:
	if y == 0 {
		hq = P
		hr = Q
		hs = y
		ht = R
		hu = Y
		hv = au
		hw = av
		hx = aw
		hy = ax
		hz = ay
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	pg = 49
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(pg)
	ph = *(*int32)(unsafe.Add(a, uint32(P)))
	eW = ph + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = eW
	hm = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hm
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eW
	hn = hm
	ho = eW
	hp = y
	goto bF
bG:
	m.G0 = t + 80
	m.StepsLeft = b
	return bh
bI:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = 28
	pk = *(*int32)(unsafe.Add(a, _consts[10]))
	eX = pk
	eY = t + 32
	goto bJ
bK:
	hA = 0
	pm = m.G1
	if pm == 2 {
		goto d3
	}
	eZ = eX
	e0 = 16925499
	cK = eY
	hB = hA
d4:
	pv = m.G1
	if pv == 2 {
		goto d5
	}
	hC = hA
d6:
	pC = m.G1
	if pC == 0 {
		goto d7
	}
	e2 = hB
d8:
	pE = m.G1
	hD = 0
	if base.B2i32(pE == hD)|base.B2i32(hC == hD) != 0 {
		goto d9
	}
ea:
	pH = m.G1
	if pH == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pR = m.G1
	if pR == 1 {
		e = eX
		f = eY
		g = hs
		h = ht
		i = hu
		j = hv
		k = hw
		l = hx
		n = hy
		o = hz
		p = 24
		goto a
	}
	goto bL
d3:
	pn = m.G2
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = pp - 16
	pq = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(pq)))
	pr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ps = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	pu = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	eZ = pr
	e0 = ps
	cK = pt
	hB = pu
	goto d4
ec:
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 0
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM + 4
	pN = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eZ
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = e2
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ + 16
	goto A
d5:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 4
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	hC = pB
	goto d6
d7:
	pD = m.G0
	e1 = pD - 16
	m.G0 = e1
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = cK
	e2 = e1
	goto d8
d9:
	m.StepsLeft = b - 1
	pF = Fn5876(m, eZ, e0, cK)
	a = m.M
	b = m.StepsLeft
	pG = m.G1
	if pG == 1 {
		goto ec
	}
	goto ea
eb:
	m.G0 = e2 + 16
	goto A
bM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, cR, b, cS, cT, aK, aL, cU, cV, aM, cW, aN, cX, aO, P, cY int32
	var aP, aQ, Q, k, aR, cZ, aS, ak, al, c0, c1, aT, am, aU, c2, c3 int32
	var aV, aW, aX, c4, c5, aY, R, aZ, h, l, S, a0, a1, a2, an, a3 int32
	var ao, c6, d, E, F, a4, a5, a6, a7, c7, a8, G, c8, a9, ba, bb int32
	var bc, bd, c9, be, H, da, bf, bg, bh, bi, bj, db, bk, I, dc, bl int32
	var bm, bn, bo, dd, bp, de, ap, bq, br, bs, df, i, T, dg, dh, bt int32
	var bu, bv, bw, bx, U, di, V, by, n, bz, dj, bA, aq, dk, bB, o int32
	var dl, bC, dm, ar, dn, do, p, dp, dq, dr, ds, as, bD, dt, at, bE int32
	var W, bF, bG, bH, J, du, dv, K, dw, bI, bJ, bK, bL, bM, bN, bO int32
	var X, dx, Y, bP, q, bQ, dy, bR, au, dz, bS, r, dA, bT, dB, av int32
	var dC, dD, s, dE, dF, dG, dH, aw, bU, dI, ax, bV, dJ, dK, dL, bW int32
	var bX, bY, bZ, b0, b1, Z, dM, aa, b2, t, b3, dN, b4, ay, dO, b5 int32
	var u, dP, b6, dQ, az, dR, dS, v, dT, dU, dV, dW, aA, b7, dX, aB int32
	var b8, ab, ac, ad, b9, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ca, cb, ex, aC, cc, cd, ae, ey int32
	var af, ce, w, cf, ez, cg, aD, eA, ch, x, eB, ci, eC, aE, eD, eE int32
	var y, eF, eG, eH, eI, aF, cj, eJ, ck, cl, cm, L, eK, N, eL, ag int32
	var eM, ah, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var cn, e1, e2, O, co, cp, e3, cq, e4, cr, cs, ct, ai, cu, z, cv int32
	var e5, cw, aG, e6, cx, A, e7, cy, e8, aH, e9, fa, B, fb, fc, fd int32
	var fe, aI, cz, cA, cB, ff, fg, fh, fi, cC, e, C, D, cD, cE, cF int32
	var cG, cH, j, aj, aJ, cI, cJ, fj, cK, cL, cM, fk, cN, cO, cP, cQ int32
	var fl, fm, fn, fo, g int32
	var fp, fq, fr int64
	f = 0
	cR = m.G0
	b = cR - 4272
	m.G0 = b
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cS != 36 {
		g = f
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cT != 50 {
		g = f
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	aL = aK - 97
	if 25 < uint32(aL) {
		g = f
		goto a
	}
	if int32(1)<<(uint(aL)%32)&41943036 != 0 {
		g = f
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if cU != 36 {
		g = f
		goto a
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	aM = cV - 48
	if 1 < uint32(aM) {
		g = f
		goto a
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	aN = cW - 48
	if 9 < uint32(aN) {
		g = f
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if cX != 36 {
		g = f
		goto a
	}
	aO = int32(1) << (uint(aN+aM*10) % 32)
	if uint32(aO) < uint32(l3) {
		g = f
		goto a
	}
	P = b + 4248
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	aP = cY - 32
	if 95 < uint32(aP) {
		R = -1
		goto c
	}
	aQ = aP
	Q = 0
	k = l1 + 9
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[78]))))
	if 63 < uint32(aR) {
		R = -1
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	aS = cZ - 32
	if 95 < uint32(aS) {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[78]))))
	if 63 < uint32(ak) {
		goto b
	}
	al = Q + P
	c0 = aR<<2 | int32(uint32(ak)>>4)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(c0)
	if 14 < uint32(Q) {
		R = 0
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aT = c1 - 32
	if 95 < uint32(aT) {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[78]))))
	if 63 < uint32(am) {
		goto b
	}
	aU = 1
	c2 = ak<<4 | int32(uint32(am)>>2)
	*(*uint8)(unsafe.Add(a, uint32(al+aU))) = uint8(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aU))))
	aV = c3 - 32
	if 95 < uint32(aV) {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[78]))))
	if 63 < uint32(aW) {
		goto b
	}
	aX = 2
	c4 = aW | am<<6
	*(*uint8)(unsafe.Add(a, uint32(al+aX))) = uint8(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aX))))
	aY = c5 - 32
	if uint32(aY) < 96 {
		aQ = aY
		Q = Q + 3
		k = k + 4
		goto d
	}
b:
	R = -1
c:
	if R != 0 {
		g = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	h = 16711935
	l = 8
	S = 24
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.I32_rotr(aZ&h, l) | base.I32_rotr(aZ, S)&h
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.I32_rotr(a0&h, l) | base.I32_rotr(a0, S)&h
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.I32_rotr(a1&h, l) | base.I32_rotr(a1, S)&h
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.I32_rotr(a2&h, l) | base.I32_rotr(a2, S)&h
	an = b + l
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[83]))))
	ao = 0
	c6 = m.G0
	d = c6 - 16
	E = l0
	F = ao
	a4 = ao
	a5 = ao
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a8 = a6 << 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	if c7 != 0 {
		goto f
	}
	G = l0
g:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a9 = a8 | c8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = 8
	bb = a7 << (uint(ba) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb
	bc = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	bd = bb | bc
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	be = a9 << (uint(ba) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = be
	if c9 != 0 {
		goto h
	}
	H = l0
i:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bf = be | da
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	bg = 8
	bh = bd << (uint(bg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	bi = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	bj = bh | bi
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bj
	db = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bk = bf << (uint(bg) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	if db != 0 {
		goto j
	}
	I = l0
k:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bl = bk | dc
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	bm = bj << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	bn = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	bo = bm | bn
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bo
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bp = *(*int32)(unsafe.Add(a, uint32(d+l+a3&1<<2)))
	*(*int32)(unsafe.Add(a, uint32(b+4176+F))) = bp
	de = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(an+F))) = bp ^ de
	ap = bl ^ bo | a4
	if dd != 0 {
		goto l
	}
	bq = l0
m:
	br = (bn|(bc|bi))&128 | a5
	bs = F + 4
	if bs != 72 {
		E = bq
		F = bs
		a4 = ap
		a5 = br
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = df ^ (65536-(ap&65535|int32(uint32(ap)>>16)))&(a3<<15&(br<<9))
	i = b + 80
	base.MemoryCopy(m, i, int32(17811988), int32(4096))
	T = b + 8
	dg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	bt = b + 1104
	bu = b + 2128
	bv = b + 3152
	bw = dg
	bx = dh
	U = T
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	V = b + 16
	by = bx
	n = di ^ bw
	bz = -2
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	bA = 255
	aq = 2
	dk = *(*int32)(unsafe.Add(a, uint32(bv+n&bA<<(uint(aq)%32))))
	bB = 6
	o = 1020
	dl = *(*int32)(unsafe.Add(a, uint32(bu+int32(uint32(n)>>(uint(bB)%32))&o)))
	bC = 22
	dm = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(n)>>(uint(bC)%32))&o)))
	ar = 14
	dn = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(n)>>(uint(ar)%32))&o)))
	do = *(*int32)(unsafe.Add(a, uint32(V-4)))
	p = dk + (dl ^ (dm + dn)) ^ (do ^ by)
	dp = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(p)>>(uint(bC)%32))&o)))
	dq = *(*int32)(unsafe.Add(a, uint32(bt+int32(uint32(p)>>(uint(ar)%32))&o)))
	dr = *(*int32)(unsafe.Add(a, uint32(bu+int32(uint32(p)>>(uint(bB)%32))&o)))
	ds = *(*int32)(unsafe.Add(a, uint32(bv+p&bA<<(uint(aq)%32))))
	as = dj ^ (dp + dq ^ dr + ds) ^ n
	bD = bz + aq
	if uint32(bD) < uint32(ar) {
		V = V + 8
		by = p
		n = as
		bz = bD
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)+68))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = as
	at = dt ^ p
	*(*int32)(unsafe.Add(a, uint32(U))) = at
	bE = U + 8
	if uint32(bE) < uint32(T) {
		bw = at
		bx = as
		U = bE
		goto n
	}
	W = 16
	bF = at
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = 16
	bH = 8
	J = b + bH
	du = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	K = J + W
	dw = *(*int32)(unsafe.Add(a, uint32(K-12)))
	bI = K - bH
	bJ = b + 1104
	bK = b + 2128
	bL = b + 3152
	bM = b + 80
	bN = du ^ bF
	bO = dv ^ dw
	X = bI
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	Y = b + bG
	bP = bO
	q = dx ^ bN
	bQ = -2
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)))
	bR = 255
	au = 2
	dz = *(*int32)(unsafe.Add(a, uint32(bL+q&bR<<(uint(au)%32))))
	bS = 6
	r = 1020
	dA = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(q)>>(uint(bS)%32))&r)))
	bT = 22
	dB = *(*int32)(unsafe.Add(a, uint32(bM+int32(uint32(q)>>(uint(bT)%32))&r)))
	av = 14
	dC = *(*int32)(unsafe.Add(a, uint32(bJ+int32(uint32(q)>>(uint(av)%32))&r)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	s = dz + (dA ^ (dB + dC)) ^ (dD ^ bP)
	dE = *(*int32)(unsafe.Add(a, uint32(bM+int32(uint32(s)>>(uint(bT)%32))&r)))
	dF = *(*int32)(unsafe.Add(a, uint32(bJ+int32(uint32(s)>>(uint(av)%32))&r)))
	dG = *(*int32)(unsafe.Add(a, uint32(bK+int32(uint32(s)>>(uint(bS)%32))&r)))
	dH = *(*int32)(unsafe.Add(a, uint32(bL+s&bR<<(uint(au)%32))))
	aw = dy ^ (dE + dF ^ dG + dH) ^ q
	bU = bQ + au
	if uint32(bU) < uint32(av) {
		Y = Y + 8
		bP = s
		q = aw
		bQ = bU
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)+68))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aw
	ax = dI ^ s
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	bV = X + 8
	if uint32(bV) < uint32(bI) {
		bN = ax
		bO = aw
		X = bV
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	dL = *(*int32)(unsafe.Add(a, uint32(K-4)))
	bW = b + 1104
	bX = b + 2128
	bY = b + 3152
	bZ = b + 80
	b0 = ax ^ dJ
	b1 = dK ^ dL
	Z = K
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	aa = b + 16
	b2 = b1
	t = dM ^ b0
	b3 = -2
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = 255
	ay = 2
	dO = *(*int32)(unsafe.Add(a, uint32(bY+t&b4<<(uint(ay)%32))))
	b5 = 6
	u = 1020
	dP = *(*int32)(unsafe.Add(a, uint32(bX+int32(uint32(t)>>(uint(b5)%32))&u)))
	b6 = 22
	dQ = *(*int32)(unsafe.Add(a, uint32(bZ+int32(uint32(t)>>(uint(b6)%32))&u)))
	az = 14
	dR = *(*int32)(unsafe.Add(a, uint32(bW+int32(uint32(t)>>(uint(az)%32))&u)))
	dS = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	v = dO + (dP ^ (dQ + dR)) ^ (dS ^ b2)
	dT = *(*int32)(unsafe.Add(a, uint32(bZ+int32(uint32(v)>>(uint(b6)%32))&u)))
	dU = *(*int32)(unsafe.Add(a, uint32(bW+int32(uint32(v)>>(uint(az)%32))&u)))
	dV = *(*int32)(unsafe.Add(a, uint32(bX+int32(uint32(v)>>(uint(b5)%32))&u)))
	dW = *(*int32)(unsafe.Add(a, uint32(bY+v&b4<<(uint(ay)%32))))
	aA = dN ^ (dT + dU ^ dV + dW) ^ t
	b7 = b3 + ay
	if uint32(b7) < uint32(az) {
		aa = aa + 8
		b2 = v
		t = aA
		b3 = b7
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(J)+68))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aA
	aB = dX ^ v
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	b8 = Z + 8
	if uint32(b8) < uint32(K) {
		b0 = aB
		b1 = aA
		Z = b8
		goto s
	}
	if uint32(W-bG) < 4144 {
		W = W + 16
		bF = aB
		goto p
	}
	ab = b + 1104
	ac = b + 2128
	ad = b + 3152
	b9 = aO
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0 ^ d1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d2 ^ d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4 ^ d5
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d6 ^ d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d8 ^ d9
	ea = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ea ^ eb
	ec = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec ^ ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ee ^ ef
	eg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eg ^ eh
	ei = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei ^ ej
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek ^ el
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	en = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = em ^ en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eo ^ ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eq ^ er
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	et = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es ^ et
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eu ^ ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	ca = ew
	cb = 1
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex ^ ca
	aC = 0
	cc = aC
	cd = aC
	ae = aC
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = b + 16
	ce = cd
	w = ey ^ cc
	cf = -2
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(af)))
	cg = 255
	aD = 2
	eA = *(*int32)(unsafe.Add(a, uint32(ad+w&cg<<(uint(aD)%32))))
	ch = 6
	x = 1020
	eB = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(w)>>(uint(ch)%32))&x)))
	ci = 22
	eC = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(w)>>(uint(ci)%32))&x)))
	aE = 14
	eD = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(w)>>(uint(aE)%32))&x)))
	eE = *(*int32)(unsafe.Add(a, uint32(af-4)))
	y = eA + (eB ^ (eC + eD)) ^ (eE ^ ce)
	eF = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(y)>>(uint(ci)%32))&x)))
	eG = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(y)>>(uint(aE)%32))&x)))
	eH = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(y)>>(uint(ch)%32))&x)))
	eI = *(*int32)(unsafe.Add(a, uint32(ad+y&cg<<(uint(aD)%32))))
	aF = ez ^ (eF + eG ^ eH + eI) ^ w
	cj = cf + aD
	if uint32(cj) < uint32(aE) {
		af = af + 8
		ce = y
		w = aF
		cf = cj
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ck = 8
	cl = b + ck + ae
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = aF
	cm = eJ ^ y
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	if uint32(ae) < 4160 {
		cc = cm
		cd = aF
		ae = ae + ck
		goto w
	}
	if cb&1 != 0 {
		goto y
	}
	cn = b9 - 1
	if cn != 0 {
		b9 = cn
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = f
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	co = 2
	cp = O << (uint(co) % 32)
	e3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[103])))
	cq = (O | 1) << (uint(co) % 32)
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[103])))
	cr = e3
	cs = e4
	ct = 64
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = b + 16
	cu = cs
	z = cr ^ e2
	cv = -2
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	cw = 255
	aG = 2
	e6 = *(*int32)(unsafe.Add(a, uint32(ad+z&cw<<(uint(aG)%32))))
	cx = 6
	A = 1020
	e7 = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(z)>>(uint(cx)%32))&A)))
	cy = 22
	e8 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(z)>>(uint(cy)%32))&A)))
	aH = 14
	e9 = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(z)>>(uint(aH)%32))&A)))
	fa = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	B = e6 + (e7 ^ (e8 + e9)) ^ (fa ^ cu)
	fb = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(B)>>(uint(cy)%32))&A)))
	fc = *(*int32)(unsafe.Add(a, uint32(ab+int32(uint32(B)>>(uint(aH)%32))&A)))
	fd = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(B)>>(uint(cx)%32))&A)))
	fe = *(*int32)(unsafe.Add(a, uint32(ad+B&cw<<(uint(aG)%32))))
	aI = e5 ^ (fb + fc ^ fd + fe) ^ z
	cz = cv + aG
	if uint32(cz) < uint32(aH) {
		ai = ai + 8
		cu = B
		z = aI
		cv = cz
		goto B
	}
	cA = B ^ e1
	cB = ct - 1
	if cB != 0 {
		cr = cA
		cs = aI
		ct = cB
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(P+cq))) = aI
	*(*int32)(unsafe.Add(a, uint32(P+cp))) = cA
	if uint32(O) < 4 {
		O = O + 2
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ff
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fr
	fg = int32(*(*int8)(unsafe.Add(a, uint32(l1)+28)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+uint32(_consts[104]))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh&48)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+28)) = uint8(fi)
	cC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	e = 16711935
	C = 8
	D = 24
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.I32_rotr(cC&e, C) | base.I32_rotr(cC, D)&e
	cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.I32_rotr(cD&e, C) | base.I32_rotr(cD, D)&e
	cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = base.I32_rotr(cE&e, C) | base.I32_rotr(cE, D)&e
	cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.I32_rotr(cF&e, C) | base.I32_rotr(cF, D)&e
	cG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = base.I32_rotr(cG&e, C) | base.I32_rotr(cG, D)&e
	cH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I32_rotr(cH&e, C) | base.I32_rotr(cH, D)&e
	j = l2 + 29
	aj = 0
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aJ = aj + P
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cJ = 2
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cI)>>(uint(cJ)%32)))+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(fj)
	cK = 1
	cL = 4
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+cK))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cI<<(uint(cL)%32)&48|int32(uint32(cM)>>(uint(cL)%32)))+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(j+cK))) = uint8(fk)
	cN = cM << (uint(cJ) % 32) & 60
	if aj != 21 {
		goto D
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(fn)
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+60)) = uint8(fo)
	g = l2
a:
	m.G0 = b + 4272
	m.StepsLeft = c
	return g
f:
	G = E + 1
	goto g
h:
	H = G + 1
	goto i
j:
	I = H + 1
	goto k
l:
	bq = I + 1
	goto m
y:
	L = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L ^ eK
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N ^ eL
	ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag ^ eM
	ah = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah ^ eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L ^ eO
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N ^ eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag ^ eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah ^ eR
	eS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L ^ eS
	eT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N ^ eT
	eU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag ^ eU
	eV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah ^ eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L ^ eW
	eX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N ^ eX
	eY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag ^ eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah ^ eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L ^ e0
	ca = N
	cb = 0
	goto v
D:
	cO = 3
	cP = 2
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+cP))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&63)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(j+cO))) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cN+int32(uint32(cQ)>>6))+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(j+cP))) = uint8(fm)
	j = j + 4
	aj = aj + cO
	goto C
}
func Fn6029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c4, c5, c6, c7, c8, c, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, d, X, t, u, aD, q, B, al int32
	var bU, bd, aE, bV, Y, C, bW, am, D, dq, dr, ds, dt, du, dv, dw int32
	var z, dx, dy, be, dz, bX, v, bf, j, w, dA, dB, bY, dC, f, E int32
	var dD, bZ, dE, dF, aF, dG, b0, an, r, dH, dI, dJ, ao, A, dK, dL int32
	var b1, dM, aG, dN, b2, aH, aI, dO, dP, dQ, aJ, dR, b3, b4, bg, bh int32
	var bi, dS, Z, b5, aK, b6, b7, bj, aL, bk, bl, bm, bn, dT, b8, aM int32
	var aN, aO, bo, aP, dU, b9, ca, cb, cc, cd, dV, ce, cf, cg, ch, ci int32
	var aQ, aR, F, bp, ap, aq, x, dW, cj, ck, aS, bq, ar, br, bs, dX int32
	var cl, cm, cn, co, cp, bt, k, i, g, aT, bu, n, l, s, G, dY int32
	var cq, dZ, aa, h, d0, d1, d2, aU, d3, aV, d4, d5, as, y, d6, d7 int32
	var d8, bv, d9, cr, bw, aW, at, ea, eb, ec, au, ed, bx, by, av, ee int32
	var aX, cs, ct, cu, bz, aw, bA, bB, H, bC, bD, bE, bF, aY, ax, bG int32
	var cv, cw, cx, cy, cz, cA, cB, cC, ab, ac, ad, ae, af, ag, ah, ai int32
	var I, aj, ef, cD, cE, cF, bH, cG, cH, cI, cJ, cK, cL, eg, cM, cN int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, ak, cO, eh, aZ, cP, a0, cQ, cR int32
	var o, cS, ay, ei, az, bQ, cT, bR, a1, a2, aA, bS, ej, bT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, a3, a4, aB, a5, a6, a7, aC, a8 int32
	var a9, ba, bb, bc, ek, el, em, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, en, eo, ep, eq, er, es, e, et, eu, ev int32
	p = 0
	c4 = m.G1
	if c4 == 2 {
		goto m
	}
	d = l0
	X = l1
	t = l2
	u = l3
	aD = l4
	q = l5
	B = l6
	al = l7
	bU = p
	bd = p
	aE = p
	bV = p
	Y = p
	C = p
	bW = p
	am = p
	D = p
n:
	dq = m.G1
	if dq == 2 {
		goto o
	}
	z = p
p:
	dx = m.G1
	if dx == 0 {
		goto q
	}
	v = aD
	bf = bU
	j = bV
	w = bW
r:
	dA = m.G1
	if dA == 0 {
		goto s
	}
	f = bf
	E = bd
t:
	dD = m.G1
	bZ = 0
	if base.B2i32(dD == bZ)|base.B2i32(z == bZ) != 0 {
		goto u
	}
	aF = aE
v:
	dG = m.G1
	if dG == 0 {
		goto w
	}
	an = aF
	r = am
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	ao = B
	A = E
z:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	aG = an
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	aH = ao
	aI = aG
D:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(z == 2) != 0 {
		goto E
	}
	aJ = aH
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	b4 = aJ
H:
	bg = b4
	bh = A
	bi = aI
d:
	dS = m.G1
	if dS == 0 {
		goto I
	}
	aL = bg
	bk = f
	bl = bh
	bm = bi
	bn = r
e:
	dT = m.G1
	if aL != 0 {
		goto J
	}
	b8 = 1
K:
	if b8 == 0 {
		goto f
	}
	aM = aL
	aN = bk
	aO = bl
	bo = bm
	aP = bn
g:
	dU = m.G1
	if dU == 0 {
		goto L
	}
	b9 = aM
	ca = aN
	cb = aO
	cc = bo
	cd = aP
M:
	dV = m.G1
	if dV == 0 {
		goto N
	}
	cf = b9
	cg = cb
	ch = j
	ci = Y
O:
	aQ = cf
	aR = ca
	F = cg
	bp = cc
	ap = ch
	aq = ci
	x = cd
h:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	aS = v
	bq = q
	ar = aQ
	br = bp
	bs = aq
Q:
	dX = m.G1
	if dX == 0 {
		goto R
	}
	cn = aS
	co = ap
	cp = C
S:
	bt = cn
	k = bq
	i = ar
	g = aR
	aT = F
	bu = br
	n = co
	l = bs
	s = cp
	G = D
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = m.G1
	if dY == 0 {
		goto T
	}
	aa = bt
	h = bu
U:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(z == 3) != 0 {
		goto V
	}
	aU = aT
W:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	aV = aU
Y:
	d4 = m.G1
	if d4 == 0 {
		goto Z
	}
	as = aa
	y = aV
aa:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(z == 4) != 0 {
		goto ab
	}
	bv = G
ac:
	d9 = m.G1
	if d9 == 0 {
		goto ad
	}
	aW = as
	at = bv
ae:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(z == 5) != 0 {
		goto af
	}
	au = aW
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	bx = au
	by = y
	av = at
j:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	cv = bx
	cw = k
	cx = i
	cy = g
	cz = by
	cA = n
	cB = l
	cC = s
aj:
	ab = cv
	ac = cw
	ad = cx
	ae = cy
	af = cz
	ag = h
	ah = cA
	ai = cB
	I = cC
	aj = av
b:
	ef = m.G1
	if ef == 0 {
		goto ak
	}
	cD = ab
	cE = ac
	cF = ad
	bH = ae
	cG = af
	cH = ag
	cI = ah
	cJ = ai
	cK = I
	cL = aj
al:
	eg = m.G1
	if eg == 0 {
		goto am
	}
	cM = cH
	cN = cK
an:
	bI = cD
	bJ = cE
	bK = cF
	bL = bH
	bM = cG
	bN = cM
	bO = cI
	bP = cJ
	ak = cN
	cO = cL
ao:
	eh = m.G1
	if eh == 0 {
		goto ap
	}
	cU = d
	cV = bI
	cW = bK
	cX = bL
	cY = bM
	cZ = bO
	c0 = bP
	c1 = ak
	c2 = x
	c3 = cO
aq:
	a3 = cU
	a4 = cV
	aB = bJ
	a5 = cW
	a6 = cX
	a7 = cY
	aC = bN
	a8 = cZ
	a9 = c0
	ba = c1
	bb = c2
	bc = c3
c:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(z == 6) != 0 {
		goto ar
	}
f:
	em = m.G1
	if em == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
m:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 68
	c8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	do = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = c9
	X = dp
	t = da
	u = db
	aD = dc
	q = dd
	B = de
	al = df
	bU = dg
	bd = dh
	aE = di
	bV = dj
	Y = dk
	C = dl
	bW = dm
	am = dn
	D = do
	goto n
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = W
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 68
	m.StepsLeft = b
	return
o:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	z = dw
	goto p
q:
	dy = m.G0
	be = dy - 496
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be))) = d
	dz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	v = bX
	bf = base.B2i32(bX != 1)
	j = dz
	w = be
	goto r
s:
	if bf == 0 {
		goto au
	}
av:
	bY = q<<2 + al
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = d - dC
	E = bY
	goto t
au:
	dB = base.B2i32(j == 0)
	if j == 0 {
		aL = B
		bk = dB
		bl = bd
		bm = aE
		bn = am
		goto e
	}
	goto av
u:
	m.StepsLeft = b - 1
	dE = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, f, d, u)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		J = d
		K = v
		L = q
		N = B
		O = f
		P = E
		Q = aE
		R = j
		S = Y
		T = C
		U = am
		V = D
		W = 0
		goto a
	}
	aF = dE
	goto v
w:
	b0 = base.B2i32(aF <= 0)
	if aF <= 0 {
		aL = B
		bk = f
		bl = E
		bm = b0
		bn = am
		goto e
	}
	an = b0
	r = 0 - X
	goto x
y:
	if B != 0 {
		bg = B
		bh = E
		bi = an
		goto d
	}
	dI = base.B2i32(q < 2)
	if q < 2 {
		bg = dI
		bh = E
		bi = an
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E-8)))
	ao = dJ
	A = d + r
	goto z
A:
	m.StepsLeft = b - 1
	dL = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, A, f, u)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	dM = m.G1
	if dM == b1 {
		J = d
		K = v
		L = q
		N = ao
		O = f
		P = A
		Q = an
		R = j
		S = Y
		T = C
		U = r
		V = D
		W = b1
		goto a
	}
	aG = dL
	goto B
C:
	b2 = base.B2i32(0 <= aG)
	if 0 <= aG {
		aM = ao
		aN = f
		aO = A
		bo = b2
		aP = r
		goto g
	}
	aH = A - ao
	aI = b2
	goto D
E:
	m.StepsLeft = b - 1
	dP = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, aH, f, u)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		J = d
		K = v
		L = q
		N = aH
		O = f
		P = A
		Q = aI
		R = j
		S = Y
		T = C
		U = r
		V = D
		W = 2
		goto a
	}
	aJ = dP
	goto F
G:
	b3 = base.B2i32(0 <= aJ)
	if 0 <= aJ {
		aM = b3
		aN = f
		aO = A
		bo = aI
		aP = r
		goto g
	}
	b4 = b3
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	Z = base.I32_ctz(v - 1)
	if Z != 0 {
		goto aw
	}
	aK = base.I32_ctz(j)
	b6 = base.B2i32(aK == 0)
	if aK == 0 {
		b9 = aK
		ca = f
		cb = Z
		cc = b6
		cd = r
		goto M
	}
	b7 = b6
	bj = aK + 32
ax:
	aQ = bj
	aR = f
	F = bj - 32
	bp = b7
	ap = j
	aq = 0
	x = r
	goto h
aw:
	b5 = base.B2i32(31 < uint32(Z))
	if 31 < uint32(Z) {
		b7 = b5
		bj = 32
		goto ax
	}
	aQ = Z
	aR = f
	F = Z
	bp = b5
	ap = v
	aq = j
	x = r
	goto h
J:
	b8 = dT
	goto K
L:
	a3 = d
	a4 = v
	aB = q
	a5 = aM
	a6 = aN
	a7 = aO
	aC = d
	a8 = j
	a9 = Y
	ba = C
	bb = aP
	bc = D
	goto c
N:
	ce = 0
	cf = ce
	cg = ce
	ch = v
	ci = j
	goto O
P:
	cj = int32(uint32(ap) >> (uint(F) % 32))
	ck = int32(int64(cj) | int64(aq<<(uint(32-F)%32)))
	aS = base.B2i32(ck != 1)
	bq = q + aQ
	ar = int32(uint32(aq) >> (uint(F) % 32))
	br = cj
	bs = ck
	goto Q
R:
	if aS == 0 {
		goto ay
	}
	cm = aS
az:
	cn = cm
	co = w | 8
	cp = 2
	goto S
ay:
	cl = base.B2i32(ar == 0)
	if ar == 0 {
		cD = cl
		cE = bq
		cF = ar
		bH = aR
		cG = F
		cH = br
		cI = ap
		cJ = bs
		cK = C
		cL = D
		goto al
	}
	cm = cl
	goto az
T:
	cq = al + k<<2
	dZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	aa = cq
	h = g - dZ
	goto U
V:
	m.StepsLeft = b - 1
	d1 = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d, u)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		J = d
		K = aa
		L = k
		N = i
		O = g
		P = aT
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = G
		W = 3
		goto a
	}
	aU = d1
	goto W
X:
	if !(aU <= 0) {
		aV = base.B2i32(k < 2)
		goto Y
	}
	ab = aa
	ac = k
	ad = i
	ae = g
	af = aU
	ag = g
	ah = n
	ai = l
	I = s
	aj = G
	goto b
Z:
	if aV != 0 {
		bx = aa
		by = aV
		av = G
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aa-8)))
	as = d5
	y = g + x
	goto aa
ab:
	m.StepsLeft = b - 1
	d7 = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, y, h, u)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		J = d
		K = as
		L = k
		N = i
		O = g
		P = y
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = G
		W = 4
		goto a
	}
	bv = d7
	goto ac
ad:
	cr = 0
	bw = base.B2i32(bv < cr)
	if bw != cr {
		aW = y - as
		at = bw
		goto ae
	}
	ab = as
	ac = k
	ad = i
	ae = g
	af = y
	ag = g
	ah = n
	ai = l
	I = s
	aj = bw
	goto b
af:
	m.StepsLeft = b - 1
	eb = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, aW, h, u)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		J = d
		K = aW
		L = k
		N = i
		O = g
		P = y
		Q = h
		R = n
		S = l
		T = s
		U = x
		V = at
		W = 5
		goto a
	}
	au = eb
	goto ag
ah:
	if au < 0 {
		bx = au
		by = y
		av = at
		goto j
	}
	ab = au
	ac = k
	ad = i
	ae = g
	af = y
	ag = g
	ah = n
	ai = l
	I = s
	aj = at
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	aX = base.I32_ctz(l - 1)
	if aX == 0 {
		goto aA
	}
	cu = 32
	if uint32(cu) <= uint32(aX) {
		bz = cu
		goto k
	}
	aw = aX
	bA = l
	bB = aX
	H = i
l:
	bC = 1
	bD = s + bC
	bE = n + 4
	bF = k + bB
	aY = int32(uint32(H) >> (uint(aw) % 32))
	ax = int32(int64(int32(uint32(bA)>>(uint(aw)%32))) | int64(H<<(uint(32-aw)%32)))
	bG = base.B2i32(ax != bC)
	if ax != bC {
		bt = bG
		k = bF
		i = aY
		g = h
		aT = H
		bu = h
		n = bE
		l = ax
		s = bD
		G = av
		goto i
	}
	if aY != 0 {
		bt = bG
		k = bF
		i = aY
		g = h
		aT = H
		bu = h
		n = bE
		l = ax
		s = bD
		G = av
		goto i
	}
	cv = bG
	cw = bF
	cx = aY
	cy = h
	cz = H
	cA = bE
	cB = ax
	cC = bD
	goto aj
k:
	aw = bz - 32
	bA = i
	bB = bz
	H = 0
	goto l
aA:
	cs = base.I32_ctz(i)
	if cs == 0 {
		ct = 0
		aw = ct
		bA = l
		bB = ct
		H = i
		goto l
	}
	bz = cs + 32
	goto k
ak:
	if uint32(I) < 2 {
		a3 = d
		a4 = ab
		aB = ac
		a5 = ad
		a6 = ae
		a7 = af
		aC = ag
		a8 = ah
		a9 = ai
		ba = I
		bb = x
		bc = aj
		goto c
	}
	bI = ab
	bJ = ac
	bK = ad
	bL = ae
	bM = af
	bN = ag
	bO = ah
	bP = ai
	ak = I
	cO = aj
	goto ao
am:
	cM = bH
	cN = 2
	goto an
ap:
	aZ = w + ak<<2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = w + 240
	if X == 0 {
		a3 = d
		a4 = bI
		aB = bJ
		a5 = bK
		a6 = bL
		a7 = bM
		aC = bN
		a8 = bO
		a9 = bP
		ba = ak
		bb = x
		bc = aZ
		goto c
	}
	cP = ak & -2
	a0 = X
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	cR = 256
	if uint32(cR) <= uint32(a0) {
		goto aC
	}
	o = a0
aD:
	cS = 0
	ay = base.B2i32(o == cS)
	if ay == cS {
		goto aE
	}
aF:
	az = w
	bQ = cQ
	cT = cP
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = az + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ay == 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(az))) = o + bQ
	a2 = az + 8
	aA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ay == 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bR))) = o + a1
	bS = cT - 2
	if bS != 0 {
		az = a2
		bQ = aA
		cT = bS
		goto aG
	}
	if ak&1 != 0 {
		goto aL
	}
aM:
	bT = a0 - o
	if bT != 0 {
		a0 = bT
		goto aB
	}
	cU = o
	cV = a2
	cW = a1
	cX = aA
	cY = bS
	cZ = ay
	c0 = bR
	c1 = bT
	c2 = cP
	c3 = aZ
	goto aq
aC:
	o = cR
	goto aD
aE:
	ei = *(*int32)(unsafe.Add(a, uint32(aZ)))
	base.MemoryCopy(m, ei, cQ, o)
	goto aF
aH:
	base.MemoryCopy(m, bQ, a1, o)
	goto aI
aJ:
	base.MemoryCopy(m, a1, aA, o)
	goto aK
aL:
	if ay == 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(a2))) = o + aA
	goto aM
aN:
	ej = *(*int32)(unsafe.Add(a, uint32(az+12)))
	base.MemoryCopy(m, aA, ej, o)
	goto aO
ar:
	m.StepsLeft = b - 1
	Fn6028(m, aC, X, t, u, aB, al)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		J = a3
		K = a4
		L = aB
		N = a5
		O = a6
		P = a7
		Q = aC
		R = a8
		S = a9
		T = ba
		U = bb
		V = bc
		W = 6
		goto a
	}
	goto f
as:
	m.G0 = w + 496
	goto at
}
