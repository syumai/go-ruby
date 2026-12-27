package p75

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p65"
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
	iM = Fn9569(m, bb)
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
	Fn9752(m, iU)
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
	i0 = Fn9569(m, be)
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
	Fn9752(m, i8)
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
	fR = 16962244
bS:
	*(*int32)(unsafe.Add(a, _consts[3])) = fR
	b5 = 0
	m.StepsLeft = c - 1
	jM = Fn9546(m, 2, b5, b5)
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
	jR = Fn9569(m, 32)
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
	jY = Fn9569(m, bq)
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
	Fn9752(m, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b6))) = 16858435
	b7 = b6
	goto ca
cb:
	ku = m.G1
	if ku == 2 {
		goto cg
	}
	gc = aS
	bu = b7
	b9 = 16978796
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
	kN = Fn9564(m, ca, b9, bu)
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
	lW = Fn9569(m, bC)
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
	gN = Fn9751(m, cn)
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
	cm = Fn9754(m, gH, gJ)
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
	Fn9752(m, mo)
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
	Fn9752(m, cq)
	a = m.M
	c = m.StepsLeft
	cJ = ij
	goto u
cU:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn9752(m, mq)
	a = m.M
	c = m.StepsLeft
	goto cV
cW:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	m.StepsLeft = c - 1
	Fn9752(m, ms)
	a = m.M
	c = m.StepsLeft
	goto cX
cY:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	m.StepsLeft = c - 1
	Fn9752(m, mu)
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
	*(*int32)(unsafe.Add(a, uint32(cw))) = 16858435
	cx = cw
	goto do
dp:
	mV = m.G1
	if mV == 2 {
		goto du
	}
	gU = aV
	bG = cx
	cz = 16978796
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
	ne = Fn9564(m, cA, cz, bG)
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
func Fn386(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bS, bT, bU, bV, bW, A, bX, bY, bZ, b0, b1, b2, b3, b4, v int32
	var a6, ab, H, a7, l, r, p, b5, b6, b7, b8, b9, ca, cb, c, cc int32
	var cd, a8, ce, I, k, cf, a9, cg, ba, ch, ci, aE, cj, aF, ck, cl int32
	var ac, cm, aG, cn, co, cp, cq, cr, ad, cs, ct, cu, cv, aH, aI, bb int32
	var bc, cw, cx, cy, cz, cA, cB, cC, bd, cD, cE, J, ae, af, aJ, cF int32
	var be, cG, cH, bf, cI, cJ, aK, bg, cK, cL, cM, cN, cO, cP, ag, cQ int32
	var cR, cS, bh, bi, cT, n, cU, aL, cV, cW, K, cX, bj, cY, cZ, c0 int32
	var aM, c1, aN, c2, c3, ah, c4, c5, c6, y, c7, ai, c8, aj, c9, da int32
	var bk, bl, db, ak, dc, bm, dd, de, al, df, dg, bn, dh, di, aO, dj int32
	var bo, L, dk, am, dl, bp, dm, dn, bq, x, N, C, do, dp, O, dq int32
	var br, dr, bs, ds, dt, aP, du, aQ, dv, dw, an, dx, dy, dz, P, dA int32
	var Q, dB, ao, dC, bt, dD, dE, bu, D, bv, dF, dG, R, dH, bw, dI int32
	var dJ, dK, aR, dL, ap, dM, aq, dN, bx, dO, dP, s, dQ, ar, dR, by int32
	var dS, dT, E, dU, dV, S, dW, bz, dX, dY, dZ, aS, d0, as, d1, at int32
	var d2, bA, d3, d4, o, d5, au, d6, bB, d7, d8, F, d9, ea, T, eb int32
	var bC, ec, ed, ee, aT, ef, av, eg, aw, eh, bD, ei, ej, q, ek, ax int32
	var el, bE, em, en, G, eo, ep, U, eq, bF, er, es, et, aU, eu, ay int32
	var ev, az, ew, bG, ex, ey, t, ez, aA, eA, bH, eB, eC, u, eD, eE int32
	var V, eF, bI, eG, eH, eI, aV, eJ, aW, eK, eL, W, eM, bJ, eN, eO int32
	var w, eP, eQ, eR, bK, eS, eT, X, eU, bL, eV, eW, eX, aX, eY, aY int32
	var eZ, e0, aB, e1, e2, e3, bM, e4, e5, Y, e6, bN, e7, e8, e9, aZ int32
	var fa, a0, fb, fc, aC, fd, fe, ff, bO, fg, fh, Z, fi, bP, fj, fk int32
	var fl, a1, fm, a2, fn, fo, aD, fp, fq, fr, bQ, fs, ft, aa, fu, bR int32
	var fv, fw, fx, a3, fy, a4, fz, fA, a5, fB, fC, fD, fE, d, e, f int32
	var g, h, i, j, fF, fG, fH, fI, fJ, fK, B, fL, fM, fN int32
	_ = fC
	z = 0
	bS = m.G1
	if bS == 2 {
		goto g
	}
	v = l0
	a6 = z
	ab = z
	H = z
	a7 = z
	l = z
	r = z
	p = z
h:
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = z
j:
	cc = m.G1
	if cc == 0 {
		goto k
	}
	I = a6
	k = a7
l:
	cf = m.G1
	if I != 0 {
		goto m
	}
	a9 = 1
n:
	if a9 != 0 {
		goto o
	}
	aF = I
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	ac = aF
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	n = ac
t:
	cU = m.G1
	if cU != 0 {
		goto u
	}
	aL = base.B2i32(n == 2)
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	K = aL
x:
	cX = m.G1
	if K != 0 {
		goto y
	}
	bj = 1
z:
	if bj != 0 {
		goto A
	}
	aN = K
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	ah = aN
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 3) != 0 {
		goto E
	}
	y = ah
F:
	c7 = m.G1
	if c7 != 0 {
		goto G
	}
	ai = base.B2i32(y == 2)
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	aj = ai
J:
	c9 = m.G1
	if c9 == 0 {
		goto K
	}
	ak = aj
L:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(c == 4) != 0 {
		goto M
	}
	al = ak
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	bn = al
P:
	dh = m.G1
	if dh == 0 {
		goto Q
	}
	aO = bn
c:
	dj = m.G1
	if dj != 0 {
		goto R
	}
	bo = 43
S:
	L = bo
d:
	dk = m.G1
	if dk == 0 {
		goto T
	}
	am = y
U:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 5) != 0 {
		goto V
	}
	bq = n
W:
	x = bq
	N = am
	C = L
b:
	do = m.G1
	if do == 0 {
		goto X
	}
	O = N
Y:
	dq = m.G1
	if O != 0 {
		goto Z
	}
	br = 1
aa:
	if br != 0 {
		goto ab
	}
	aQ = O
ac:
	dv = m.G1
	if dv == 0 {
		goto ad
	}
	an = aQ
ae:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(c == 7) != 0 {
		goto af
	}
	P = an
ag:
	dA = m.G1
	if dA != 0 {
		goto ah
	}
	Q = base.B2i32(P == 2)
ai:
	dB = m.G1
	if dB == 0 {
		goto aj
	}
	ao = P
ak:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(c == 8) != 0 {
		goto al
	}
	bu = x
am:
	D = bu
	bv = ao
an:
	dF = m.G1
	if dF == 0 {
		goto ao
	}
	R = bv
ap:
	dH = m.G1
	if R != 0 {
		goto aq
	}
	bw = 1
ar:
	if bw != 0 {
		goto as
	}
	ap = R
at:
	dM = m.G1
	if dM == 0 {
		goto au
	}
	aq = Q
av:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	s = aq
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ar = ap
az:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 11) != 0 {
		goto aA
	}
	E = D
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	S = ar
aD:
	dW = m.G1
	if S != 0 {
		goto aE
	}
	bz = 1
aF:
	if bz != 0 {
		goto aG
	}
	as = S
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	at = r
aJ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(c == 13) != 0 {
		goto aK
	}
	o = at
aL:
	d5 = m.G1
	if d5 == 0 {
		goto aM
	}
	au = as
aN:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 14) != 0 {
		goto aO
	}
	F = E
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	T = au
aR:
	eb = m.G1
	if T != 0 {
		goto aS
	}
	bC = 1
aT:
	if bC != 0 {
		goto aU
	}
	av = T
aV:
	eg = m.G1
	if eg == 0 {
		goto aW
	}
	aw = p
aX:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(c == 16) != 0 {
		goto aY
	}
	q = aw
aZ:
	ek = m.G1
	if ek == 0 {
		goto a0
	}
	ax = av
a1:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(c == 17) != 0 {
		goto a2
	}
	G = F
a3:
	eo = m.G1
	if eo == 0 {
		goto a4
	}
	U = ax
a5:
	eq = m.G1
	if U != 0 {
		goto a6
	}
	bF = 1
a7:
	if bF != 0 {
		goto a8
	}
	ay = U
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
	az = l
bb:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(c == 19) != 0 {
		goto bc
	}
	t = ay
bd:
	ez = m.G1
	if ez == 0 {
		goto be
	}
	aA = az
bf:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(c == 20) != 0 {
		goto bg
	}
	u = aA
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	V = G
bj:
	eF = m.G1
	if V != 0 {
		goto bk
	}
	bI = 1
bl:
	if bI != 0 {
		goto bm
	}
	aW = V
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	W = aW
bp:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(c == 22) != 0 {
		goto bq
	}
	w = s
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(c == 23) != 0 {
		goto bs
	}
	bK = W
bt:
	eS = m.G1
	if eS == 0 {
		goto bu
	}
	X = bK
bv:
	eU = m.G1
	if X != 0 {
		goto bw
	}
	bL = 1
bx:
	if bL != 0 {
		goto by
	}
	aY = X
bz:
	eZ = m.G1
	if eZ == 0 {
		goto bA
	}
	aB = aY
bB:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(c == 25) != 0 {
		goto bC
	}
	bM = aB
bD:
	e4 = m.G1
	if e4 == 0 {
		goto bE
	}
	Y = bM
bF:
	e6 = m.G1
	if Y != 0 {
		goto bG
	}
	bN = 1
bH:
	if bN != 0 {
		goto bI
	}
	a0 = Y
bJ:
	fb = m.G1
	if fb == 0 {
		goto bK
	}
	aC = a0
bL:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(c == 27) != 0 {
		goto bM
	}
	bO = aC
bN:
	fg = m.G1
	if fg == 0 {
		goto bO
	}
	Z = bO
bP:
	fi = m.G1
	if Z != 0 {
		goto bQ
	}
	bP = 1
bR:
	if bP != 0 {
		goto bS
	}
	a2 = Z
bT:
	fn = m.G1
	if fn == 0 {
		goto bU
	}
	aD = a2
bV:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 29) != 0 {
		goto bW
	}
	bQ = aD
bX:
	fs = m.G1
	if fs == 0 {
		goto bY
	}
	aa = bQ
bZ:
	fu = m.G1
	if aa != 0 {
		goto b0
	}
	bR = 1
b1:
	if bR != 0 {
		goto b2
	}
	a4 = aa
b3:
	fz = m.G1
	if fz == 0 {
		goto b4
	}
	a5 = a4
b5:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(c == 31) != 0 {
		goto b6
	}
e:
	fE = m.G1
	if fE == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	v = bX
	a6 = b4
	ab = bY
	H = bZ
	a7 = b0
	l = b1
	r = b2
	p = b3
	goto h
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = j
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = i
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 32
	m.StepsLeft = b
	return 0
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	c = cb
	goto j
k:
	cd = m.G0
	a8 = cd - 192
	m.G0 = a8
	ce = *(*int32)(unsafe.Add(a, _consts[11]))
	I = ce
	k = a8
	goto l
m:
	a9 = cf
	goto n
o:
	cg = m.G1
	ba = 0
	if base.B2i32(cg == ba)|base.B2i32(c == ba) != 0 {
		goto b8
	}
	aE = I
b9:
	cj = m.G1
	if cj == 0 {
		goto ca
	}
cb:
	aF = aE
	goto p
b8:
	m.StepsLeft = b - 1
	ch = Fn7829(m, 16810433, 7)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		d = I
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = 0
		goto a
	}
	aE = ch
	goto b9
ca:
	*(*int32)(unsafe.Add(a, _consts[11])) = aE
	goto cb
q:
	m.StepsLeft = b - 1
	cl = Fn7835(m, aF)
	a = m.M
	b = m.StepsLeft
	ac = cl
	goto r
s:
	aG = 0
	cn = m.G1
	if cn == 2 {
		goto cc
	}
	aH = v
	aI = ac
	bb = aG
	bc = aG
cd:
	cw = m.G1
	if cw == 2 {
		goto ce
	}
	bd = aG
cf:
	cD = m.G1
	if cD == 0 {
		goto cg
	}
	ae = aI
	af = bb
	aJ = bc
ch:
	cF = m.G1
	be = 0
	if base.B2i32(cF == be)|base.B2i32(bd == be) != 0 {
		goto ci
	}
	bf = ae
cj:
	cI = m.G1
	if cI == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	cT = m.G1
	if cT == bi {
		d = ac
		e = ab
		f = H
		g = l
		h = r
		i = p
		j = bi
		goto a
	}
	n = bh
	goto t
cc:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aH = cs
	aI = ct
	bb = cu
	bc = cv
	goto cd
cl:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aJ
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	bh = 0
	goto f
ce:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bd = cC
	goto cf
cg:
	cE = m.G0
	J = cE - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aI
	ae = J + 12
	af = J
	aJ = J + 8
	goto ch
ci:
	m.StepsLeft = b - 1
	cG = Fn4659(m, aH, ae, aJ)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto cl
	}
	bf = cG
	goto cj
ck:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.G0 = af + 16
	if bf != 0 {
		goto cm
	}
	aK = 10
cn:
	if aK == 10 {
		goto co
	}
	bg = aK
cp:
	bh = bg
	goto f
cm:
	aK = cJ
	goto cn
co:
	bg = 2
	goto cp
u:
	aL = ab
	goto v
w:
	if aL != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, _consts[12]))
	K = cW
	goto x
y:
	bj = cX
	goto z
A:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(c == 2) != 0 {
		goto cq
	}
	aM = K
cr:
	c1 = m.G1
	if c1 == 0 {
		goto cs
	}
ct:
	aN = aM
	goto B
cq:
	m.StepsLeft = b - 1
	cZ = Fn7829(m, 16840135, 12)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		d = n
		e = K
		f = H
		g = l
		h = r
		i = p
		j = 2
		goto a
	}
	aM = cZ
	goto cr
cs:
	*(*int32)(unsafe.Add(a, _consts[12])) = aM
	goto ct
C:
	m.StepsLeft = b - 1
	c3 = Fn7835(m, aN)
	a = m.M
	b = m.StepsLeft
	ah = c3
	goto D
E:
	m.StepsLeft = b - 1
	c5 = Fn4652(m, v, ah)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = n
		e = ah
		f = H
		g = l
		h = r
		i = p
		j = 3
		goto a
	}
	y = c5
	goto F
G:
	ai = H
	goto H
I:
	if ai != 0 {
		x = n
		N = y
		C = ai
		goto b
	}
	aj = n & 1
	goto J
K:
	if aj != 0 {
		bn = aj
		goto P
	}
	da = base.B2i32(n == 0)
	if n == 0 {
		x = n
		N = y
		C = da
		goto b
	}
	bk = n & 2
	if bk != 0 {
		x = n
		N = y
		C = bk
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	db = base.B2i32(bl&31 != 10)
	if bl&31 != 10 {
		x = n
		N = y
		C = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = 1
	ak = k + 176
	goto L
M:
	bm = 1
	m.StepsLeft = b - 1
	dd = Fn8516(m, n, 60, bm, ak)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == bm {
		d = n
		e = y
		f = ak
		g = l
		h = r
		i = p
		j = 4
		goto a
	}
	al = dd
	goto N
O:
	dg = base.B2i32(al == 0)
	if al == 0 {
		aO = dg
		goto c
	}
	L = 45
	goto d
Q:
	di = base.B2i32(0 <= n)
	if 0 <= n {
		aO = di
		goto c
	}
	L = 45
	goto d
R:
	bo = aO
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(k)+160)) = y
	am = k + 160
	goto U
V:
	bp = 1
	m.StepsLeft = b - 1
	dm = Fn8516(m, n, L, bp, am)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bp {
		d = n
		e = am
		f = L
		g = l
		h = r
		i = p
		j = 5
		goto a
	}
	bq = dm
	goto W
X:
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	O = dp
	goto Y
Z:
	br = dq
	goto aa
ab:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(c == 6) != 0 {
		goto cu
	}
	aP = O
cv:
	du = m.G1
	if du == 0 {
		goto cw
	}
cx:
	aQ = aP
	goto ac
cu:
	bs = 6
	m.StepsLeft = b - 1
	ds = Fn7829(m, 16795408, bs)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		d = x
		e = O
		f = C
		g = l
		h = r
		i = p
		j = bs
		goto a
	}
	aP = ds
	goto cv
cw:
	*(*int32)(unsafe.Add(a, _consts[13])) = aP
	goto cx
ad:
	m.StepsLeft = b - 1
	dw = Fn7835(m, aQ)
	a = m.M
	b = m.StepsLeft
	an = dw
	goto ae
af:
	m.StepsLeft = b - 1
	dy = Fn4652(m, v, an)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		d = x
		e = an
		f = C
		g = l
		h = r
		i = p
		j = 7
		goto a
	}
	P = dy
	goto ag
ah:
	Q = C
	goto ai
aj:
	if Q != 0 {
		D = x
		bv = P
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k)+144)) = P
	ao = k + 144
	goto ak
al:
	bt = 1
	m.StepsLeft = b - 1
	dD = Fn8516(m, x, 43, bt, ao)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bt {
		d = x
		e = ao
		f = Q
		g = l
		h = r
		i = p
		j = 8
		goto a
	}
	bu = dD
	goto am
ao:
	dG = *(*int32)(unsafe.Add(a, _consts[14]))
	R = dG
	goto ap
aq:
	bw = dH
	goto ar
as:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(c == 9) != 0 {
		goto cy
	}
	aR = R
cz:
	dL = m.G1
	if dL == 0 {
		goto cA
	}
cB:
	ap = aR
	goto at
cy:
	m.StepsLeft = b - 1
	dJ = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		d = D
		e = R
		f = Q
		g = l
		h = r
		i = p
		j = 9
		goto a
	}
	aR = dJ
	goto cz
cA:
	*(*int32)(unsafe.Add(a, _consts[14])) = aR
	goto cB
au:
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = 172801
	aq = k + 128
	goto av
aw:
	bx = 1
	m.StepsLeft = b - 1
	dO = Fn8516(m, D, ap, bx, aq)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bx {
		d = D
		e = ap
		f = aq
		g = l
		h = r
		i = p
		j = 10
		goto a
	}
	s = dO
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 172801
	ar = k + 112
	goto az
aA:
	by = 1
	m.StepsLeft = b - 1
	dS = Fn8516(m, D, 37, by, ar)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == by {
		d = D
		e = ar
		f = s
		g = l
		h = r
		i = p
		j = 11
		goto a
	}
	E = dS
	goto aB
aC:
	dV = *(*int32)(unsafe.Add(a, _consts[15]))
	S = dV
	goto aD
aE:
	bz = dW
	goto aF
aG:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(c == 12) != 0 {
		goto cC
	}
	aS = S
cD:
	d0 = m.G1
	if d0 == 0 {
		goto cE
	}
cF:
	as = aS
	goto aH
cC:
	m.StepsLeft = b - 1
	dY = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		d = E
		e = S
		f = s
		g = l
		h = r
		i = p
		j = 12
		goto a
	}
	aS = dY
	goto cD
cE:
	*(*int32)(unsafe.Add(a, _consts[15])) = aS
	goto cF
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = 7201
	at = k + 96
	goto aJ
aK:
	bA = 1
	m.StepsLeft = b - 1
	d3 = Fn8516(m, E, as, bA, at)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bA {
		d = E
		e = as
		f = s
		g = l
		h = at
		i = p
		j = 13
		goto a
	}
	o = d3
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = 7201
	au = k + 80
	goto aN
aO:
	bB = 1
	m.StepsLeft = b - 1
	d7 = Fn8516(m, E, 37, bB, au)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bB {
		d = E
		e = au
		f = s
		g = l
		h = o
		i = p
		j = 14
		goto a
	}
	F = d7
	goto aP
aQ:
	ea = *(*int32)(unsafe.Add(a, _consts[16]))
	T = ea
	goto aR
aS:
	bC = eb
	goto aT
aU:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(c == 15) != 0 {
		goto cG
	}
	aT = T
cH:
	ef = m.G1
	if ef == 0 {
		goto cI
	}
cJ:
	av = aT
	goto aV
cG:
	m.StepsLeft = b - 1
	ed = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		d = F
		e = T
		f = s
		g = l
		h = o
		i = p
		j = 15
		goto a
	}
	aT = ed
	goto cH
cI:
	*(*int32)(unsafe.Add(a, _consts[16])) = aT
	goto cJ
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = 121
	aw = k - -64
	goto aX
aY:
	bD = 1
	m.StepsLeft = b - 1
	ei = Fn8516(m, F, av, bD, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bD {
		d = F
		e = av
		f = s
		g = l
		h = o
		i = aw
		j = 16
		goto a
	}
	q = ei
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 121
	ax = k + 48
	goto a1
a2:
	bE = 1
	m.StepsLeft = b - 1
	em = Fn8516(m, F, 37, bE, ax)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bE {
		d = F
		e = ax
		f = s
		g = l
		h = o
		i = q
		j = 17
		goto a
	}
	G = em
	goto a3
a4:
	ep = *(*int32)(unsafe.Add(a, _consts[17]))
	U = ep
	goto a5
a6:
	bF = eq
	goto a7
a8:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(c == 18) != 0 {
		goto cK
	}
	aU = U
cL:
	eu = m.G1
	if eu == 0 {
		goto cM
	}
cN:
	ay = aU
	goto a9
cK:
	m.StepsLeft = b - 1
	es = Fn7829(m, 16783875, 3)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		d = G
		e = U
		f = s
		g = l
		h = o
		i = q
		j = 18
		goto a
	}
	aU = es
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[17])) = aU
	goto cN
ba:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 3
	az = k + 32
	goto bb
bc:
	bG = 1
	m.StepsLeft = b - 1
	ex = Fn8516(m, G, ay, bG, az)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bG {
		d = G
		e = ay
		f = s
		g = az
		h = o
		i = q
		j = 19
		goto a
	}
	t = ex
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3
	aA = k + 16
	goto bf
bg:
	bH = 1
	m.StepsLeft = b - 1
	eB = Fn8516(m, G, 37, bH, aA)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bH {
		d = G
		e = t
		f = s
		g = aA
		h = o
		i = q
		j = 20
		goto a
	}
	u = eB
	goto bh
bi:
	eE = *(*int32)(unsafe.Add(a, _consts[18]))
	V = eE
	goto bj
bk:
	bI = eF
	goto bl
bm:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 21) != 0 {
		goto cO
	}
	aV = V
cP:
	eJ = m.G1
	if eJ == 0 {
		goto cQ
	}
cR:
	aW = aV
	goto bn
cO:
	m.StepsLeft = b - 1
	eH = Fn7829(m, 16893006, 2)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = V
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 21
		goto a
	}
	aV = eH
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, _consts[18])) = aV
	goto cR
bo:
	m.StepsLeft = b - 1
	eL = Fn7835(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	W = eL
	goto bp
bq:
	bJ = 1
	m.StepsLeft = b - 1
	eN = Fn8516(m, 4881177, 43, bJ, k)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bJ {
		d = W
		e = t
		f = s
		g = u
		h = o
		i = q
		j = 22
		goto a
	}
	w = eN
	goto br
bs:
	m.StepsLeft = b - 1
	eQ = Fn4667(m, v, W, w)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		d = W
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 23
		goto a
	}
	bK = eQ
	goto bt
bu:
	eT = *(*int32)(unsafe.Add(a, _consts[19]))
	X = eT
	goto bv
bw:
	bL = eU
	goto bx
by:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(c == 24) != 0 {
		goto cS
	}
	aX = X
cT:
	eY = m.G1
	if eY == 0 {
		goto cU
	}
cV:
	aY = aX
	goto bz
cS:
	m.StepsLeft = b - 1
	eW = Fn7829(m, 16819813, 4)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		d = X
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 24
		goto a
	}
	aX = eW
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[19])) = aX
	goto cV
bA:
	m.StepsLeft = b - 1
	e0 = Fn7835(m, aY)
	a = m.M
	b = m.StepsLeft
	aB = e0
	goto bB
bC:
	m.StepsLeft = b - 1
	e2 = Fn4667(m, v, aB, o)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		d = aB
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 25
		goto a
	}
	bM = e2
	goto bD
bE:
	e5 = *(*int32)(unsafe.Add(a, _consts[20]))
	Y = e5
	goto bF
bG:
	bN = e6
	goto bH
bI:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(c == 26) != 0 {
		goto cW
	}
	aZ = Y
cX:
	fa = m.G1
	if fa == 0 {
		goto cY
	}
cZ:
	a0 = aZ
	goto bJ
cW:
	m.StepsLeft = b - 1
	e8 = Fn7829(m, 16843811, 3)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		d = Y
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 26
		goto a
	}
	aZ = e8
	goto cX
cY:
	*(*int32)(unsafe.Add(a, _consts[20])) = aZ
	goto cZ
bK:
	m.StepsLeft = b - 1
	fc = Fn7835(m, a0)
	a = m.M
	b = m.StepsLeft
	aC = fc
	goto bL
bM:
	m.StepsLeft = b - 1
	fe = Fn4667(m, v, aC, q)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		d = aC
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 27
		goto a
	}
	bO = fe
	goto bN
bO:
	fh = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = fh
	goto bP
bQ:
	bP = fi
	goto bR
bS:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(c == 28) != 0 {
		goto c0
	}
	a1 = Z
c1:
	fm = m.G1
	if fm == 0 {
		goto c2
	}
c3:
	a2 = a1
	goto bT
c0:
	m.StepsLeft = b - 1
	fk = Fn7829(m, 16906490, 3)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		d = Z
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 28
		goto a
	}
	a1 = fk
	goto c1
c2:
	*(*int32)(unsafe.Add(a, _consts[21])) = a1
	goto c3
bU:
	m.StepsLeft = b - 1
	fo = Fn7835(m, a2)
	a = m.M
	b = m.StepsLeft
	aD = fo
	goto bV
bW:
	m.StepsLeft = b - 1
	fq = Fn4667(m, v, aD, t)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		d = aD
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 29
		goto a
	}
	bQ = fq
	goto bX
bY:
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = ft
	goto bZ
b0:
	bR = fu
	goto b1
b2:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 30) != 0 {
		goto c4
	}
	a3 = aa
c5:
	fy = m.G1
	if fy == 0 {
		goto c6
	}
c7:
	a4 = a3
	goto b3
c4:
	m.StepsLeft = b - 1
	fw = Fn7829(m, 16840135, 12)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		d = aa
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 30
		goto a
	}
	a3 = fw
	goto c5
c6:
	*(*int32)(unsafe.Add(a, _consts[22])) = a3
	goto c7
b4:
	m.StepsLeft = b - 1
	fA = Fn7835(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = fA
	goto b5
b6:
	m.StepsLeft = b - 1
	fC = Fn4667(m, v, a5, u)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		d = a5
		e = t
		f = w
		g = u
		h = o
		i = q
		j = 31
		goto a
	}
	goto e
b7:
	m.G0 = k + 192
	m.StepsLeft = b
	return v
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, dA, dB, dC, dD, dE, e, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, b, X, Y, i, u, ax, bQ, bR, bS, Z int32
	var ay, bT, aa, bU, bV, dU, dV, dW, dX, dY, dZ, d0, ab, d1, d2, ac int32
	var d3, ad, d4, ae, d5, bW, af, d6, az, v, bX, bY, bZ, b0, aA, b1 int32
	var b2, b3, aB, b4, b5, d7, L, b6, b7, aC, w, d, aD, x, d8, N int32
	var aE, d9, aF, ag, aG, ea, aH, b8, aI, eb, ec, y, ed, b9, aJ, ee int32
	var ef, eg, ca, cb, cc, ah, cd, ce, eh, cf, cg, ei, O, aK, aL, aM int32
	var g, q, ej, ch, ek, ci, cj, el, em, ai, en, eo, ck, cl, ep, j int32
	var aN, aO, aP, n, o, z, eq, cm, cn, h, p, aj, er, es, ak, et int32
	var eu, al, co, cp, ev, am, aQ, ew, aR, cq, aS, ex, ey, A, ez, cr int32
	var aT, eA, eB, eC, cs, aU, ct, eD, cu, cv, cw, cx, an, aV, aW, P int32
	var eE, eF, Q, cy, eG, eH, cz, eI, ao, eJ, eK, cA, cB, eL, aX, aY int32
	var eM, R, B, cC, cD, cE, cF, cG, cH, cI, ap, aZ, S, C, cJ, a0 int32
	var a1, a2, cK, cL, a3, cM, aq, a4, a5, cN, a6, cO, ar, a7, a8, a9 int32
	var cP, cQ, cR, ba, cS, bb, cT, T, D, bc, bd, be, bf, bg, bh, bi int32
	var eN, U, bj, cU, bk, bl, eO, cV, cW, bm, bn, bo, bp, bq, eP, eQ int32
	var eR, as, br, eS, bs, cX, bt, eT, eU, E, eV, cY, bu, eW, eX, eY int32
	var cZ, c0, c1, eZ, e0, e1, r, s, F, G, H, e2, bv, e3, at, bw int32
	var e4, bx, c2, by, e5, e6, I, e7, c3, bz, e8, e9, fa, c4, c5, c6 int32
	var fb, bA, J, bB, c7, c8, fc, c9, fd, bC, da, fe, db, ff, bD, dc int32
	var fg, dd, fh, bE, de, fi, df, dg, dh, fj, bF, fk, di, dj, dk, dl int32
	var dm, dn, au, V, av, W, aw, fl, do, bG, fm, dp, fn, fo, bH, fp int32
	var dq, fq, dr, fr, ds, dt, fs, K, t, ft, du, fu, fv, k, fw, dv int32
	var dw, dx, dy, fx, bI, bJ, bK, bL, bM, bN, bO, bP, fy, fz, fA, fB int32
	var fC, fD, f, fE, fF, fG int32
	var dz, fH, fI, fJ, fK int64
	l = 0
	dA = m.G1
	if dA == 2 {
		goto n
	}
	b = l0
	X = l1
	Y = l2
	i = l3
	u = l4
	ax = l5
	bQ = l
	bR = l
	bS = l
	Z = l
	ay = l
	bT = l
	aa = l
	bU = l
	bV = l
o:
	dU = m.G1
	if dU == 2 {
		goto p
	}
	ab = l
q:
	d1 = m.G1
	if d1 == 0 {
		goto r
	}
	w = bQ
	d = bR
	aD = bS
	x = bT
s:
	d8 = m.G1
	if d8 == 0 {
		goto t
	}
	O = i
	aK = w
	aL = aD
	aM = ay
	g = bU
	q = bV
u:
	ej = m.G1
	if O != 0 {
		goto v
	}
	ch = 1
w:
	if ch != 0 {
		goto x
	}
	cl = O
y:
	ep = m.G1
	if ep != 0 {
		goto z
	}
	j = b + 112
A:
	aN = cl
	aO = aK
	aP = aL
	n = Z
	o = aM
	z = x
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eq = m.G1
	if eq == 0 {
		goto B
	}
	h = aN
	p = aO
	aj = aP
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	ak = aj
E:
	et = m.G1
	if et == 0 {
		goto F
	}
	cu = h
	cv = p
	cw = o
G:
	cx = cu
	an = cv
	aV = ak
	aW = n
	P = cw
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eE = m.G1
	eF = m.G1
	if eF != 0 {
		goto I
	}
	Q = base.B2i32(2 < uint32(an))
J:
	if Q != 0 {
		goto K
	}
	cy = 1
L:
	if cy != 0 {
		goto M
	}
	cB = Q
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	be = cB
	bf = an
	bg = aV
	bh = aW
	bi = P
P:
	eN = m.G1
	if eN == 0 {
		au = be
		V = bf
		av = bg
		W = bh
		aw = bi
		goto Q
	}
	U = be
	bj = bf
	cU = bg
	bk = bh
	bl = bi
R:
	eO = m.G1
	if eO == 0 {
		goto S
	}
	cW = cU
T:
	bm = U
	bn = bj
	bo = cW
	bp = bk
	bq = bl
l:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	r = bm
	s = bn
	F = bo
	G = bp
	H = bq
b:
	e2 = m.G1
	if e2 == 0 {
		goto V
	}
	dk = r
	dl = s
	dm = F
	dn = G
W:
	au = dk
	V = dl
	av = dm
	W = dn
	aw = H
Q:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	bG = z
Y:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ab == 2) != 0 {
		goto Z
	}
	bH = au
aa:
	fp = m.G1
	if bH != 0 {
		goto ab
	}
	dq = 1
ac:
	if dq == 0 {
		aN = bH
		aO = V
		aP = av
		n = W
		o = aw
		z = bG
		goto k
	}
	fq = m.G1
	if fq == 0 {
		k = d
		goto a
	}
	dr = W
ad:
	fr = m.G1
	if fr == 0 {
		goto ae
	}
	ds = dr
	dt = j
af:
	fs = m.G1
	if fs == 0 {
		goto ag
	}
	K = ds
	t = dt
c:
	ft = m.G1
	if ft == 0 {
		goto ah
	}
ai:
	k = d
a:
	fw = m.G1
	if fw != 0 {
		goto aj
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dv != 0 {
		goto ak
	}
al:
	dw = 0
am:
	dx = k
	dy = dw
an:
	fx = m.G1
	if fx == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 60
	dE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = dF
	X = dT
	Y = dG
	i = dH
	u = dI
	ax = dJ
	bQ = dK
	bR = dL
	bS = dM
	Z = dN
	ay = dO
	bT = dP
	aa = dQ
	bU = dR
	bV = dS
	goto o
g:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = bP
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bN
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = q
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 60
	m.StepsLeft = c
	return 0
p:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ab = d0
	goto q
r:
	d2 = m.G0
	ac = d2 - 16
	m.G0 = ac
	if i != 0 {
		goto ap
	}
	b7 = 0
aq:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	m.StepsLeft = c - 1
	aC = Fn9751(m, 16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	w = aC
	d = ac
	aD = base.B2i32(aC == 0)
	x = b7
	goto s
ap:
	if i&3 == 0 {
		v = i
		goto e
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d3 == 0 {
		goto ar
	}
	ad = i + 1
	if ad&3 == 0 {
		v = ad
		goto e
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d4 == 0 {
		L = ad
		goto f
	}
	ae = i + 2
	if ae&3 == 0 {
		v = ae
		goto e
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if d5 == 0 {
		L = ae
		goto f
	}
	bW = 3
	af = i + bW
	if af&bW == 0 {
		v = af
		goto e
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if d6 == 0 {
		L = af
		goto f
	}
	az = i + 4
	if az&3 != 0 {
		L = az
		goto f
	}
	v = az
e:
	bX = v - 5
	bY = v - 4
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bZ = 4
	b0 = bX + bZ
	aA = bY + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b2 = -2139062144
	if (16843008-b1|b1)&b2 == b2 {
		bX = b0
		bY = aA
		goto as
	}
	b3 = b0
	aB = aA
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = 1
	b5 = b3 + b4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if d7 != 0 {
		b3 = b5
		aB = aB + b4
		goto at
	}
	L = b5
f:
	b6 = L - i
au:
	b7 = b6
	goto aq
ar:
	b6 = 0
	goto au
t:
	if aD != 0 {
		ds = Z
		dt = aa
		goto af
	}
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 16
	*(*int64)(unsafe.Add(a, uint32(w))) = dz
	N = d + 8
	aE = d + 12
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(x) < uint32(d9-aF) {
		goto aw
	}
	ag = d + 4
	aG = 1
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	b8 = (ea - aH) << (uint(aG) % 32)
	if uint32(b8) <= uint32(aG) {
		goto ax
	}
	aI = b8
ay:
	if aH != 0 {
		goto az
	}
	m.StepsLeft = c - 1
	ec = Fn9751(m, aI)
	a = m.M
	c = m.StepsLeft
	y = ec
aA:
	if y == 0 {
		goto aB
	}
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aJ = ed - b9
	if aJ != 0 {
		goto aC
	}
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = y + (ee - b9)
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = y + (ef-eg)<<(uint(ca)%32)
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	cb = ca
aE:
	if cb != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
aw:
	cc = base.B2i32(uint32(x) < 2)
	if cc == 0 {
		goto aF
	}
	cf = cc
	cg = ay
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = ei
	aK = aF
	aL = cf
	aM = cg
	g = N
	q = aE
	goto u
ax:
	aI = aG
	goto ay
az:
	m.StepsLeft = c - 1
	eb = Fn9754(m, aH, aI)
	a = m.M
	c = m.StepsLeft
	y = eb
	goto aA
aB:
	cb = 0
	goto aE
aC:
	base.MemoryFill(m, y+aJ, int32(0), aJ)
	goto aD
aF:
	ah = x - 1
	cd = 0
	ce = base.B2i32(ah == cd)
	if ce == cd {
		goto aH
	}
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah + eh
	cf = ce
	cg = ah
	goto aG
aH:
	base.MemoryCopy(m, aF, i+1, ah)
	goto aI
v:
	ch = ej
	goto w
x:
	ek = m.G1
	ci = 0
	if base.B2i32(ek == ci)|base.B2i32(ab == ci) != 0 {
		goto aJ
	}
	ai = O
aK:
	en = m.G1
	if en == 0 {
		goto aL
	}
	ck = ai
aM:
	cl = ck
	goto y
aJ:
	cj = 1
	m.StepsLeft = c - 1
	el = Fn684(m, b, cj)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == cj {
		bI = O
		bJ = aK
		bK = aL
		bL = Z
		bM = aM
		bN = x
		bO = aa
		bP = 0
		goto g
	}
	ai = el
	goto aK
aL:
	eo = base.B2i32(ai == 0)
	if ai == 0 {
		k = d
		goto a
	}
	ck = eo
	goto aM
z:
	j = aa
	goto A
B:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	h = cn
	p = cm
	aj = base.B2i32(uint32((cn-48)&255) < 10)
	goto C
D:
	if aj != 0 {
		r = h
		s = p
		F = aj
		G = n
		H = o
		goto b
	}
	es = base.B2i32(uint32((h&223-65)&255) < 26)
	if uint32((h&223-65)&255) < 26 {
		r = h
		s = p
		F = es
		G = n
		H = o
		goto b
	}
	ak = h - 33
	goto E
F:
	switch ak {
	case 0, 3, 5, 6, 7, 8, 9, 10, 12, 13, 14, 25, 26, 28, 30, 31, 62, 93:
		r = h
		s = p
		F = ak
		G = n
		H = o
		goto b
	default:
	case 4:
		goto aN
	}
	eu = base.B2i32(X == 0)
	if X == 0 {
		bm = h
		bn = p
		bo = eu
		bp = n
		bq = o
		goto l
	}
	al = h - 91
	switch al {
	case 0, 2:
		r = h
		s = p
		F = al
		G = n
		H = o
		goto b
	case 1:
		bm = h
		bn = p
		bo = al
		bp = n
		bq = o
		goto l
	default:
		U = h
		bj = p
		cU = al
		bk = n
		bl = o
		goto R
	}
aN:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ev = base.B2i32(uint32(cp+5) < uint32(co))
	if uint32(cp+5) < uint32(co) {
		ct = ev
		goto m
	}
	am = d + 4
	aQ = 1
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	cq = (ew - aR) << (uint(aQ) % 32)
	if uint32(cq) <= uint32(aQ) {
		goto aO
	}
	aS = cq
aP:
	if aR != 0 {
		goto aQ
	}
	m.StepsLeft = c - 1
	ey = Fn9751(m, aS)
	a = m.M
	c = m.StepsLeft
	A = ey
aR:
	if A == 0 {
		goto aS
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = ez - cr
	if aT != 0 {
		goto aT
	}
aU:
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + (eA - cr)
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A + (eB-eC)<<(uint(cs)%32)
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	aU = cs
aV:
	if aU != 0 {
		ct = aU
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
m:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cu = ct
	cv = eD
	cw = 0
	goto G
aO:
	aS = aQ
	goto aP
aQ:
	m.StepsLeft = c - 1
	ex = Fn9754(m, aR, aS)
	a = m.M
	c = m.StepsLeft
	A = ex
	goto aR
aS:
	aU = 0
	goto aV
aT:
	base.MemoryFill(m, A+aT, int32(0), aT)
	goto aU
I:
	Q = cx
	goto J
K:
	cy = eE
	goto L
M:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ab == 1) != 0 {
		goto aW
	}
	ao = Q
aX:
	eJ = m.G1
	if eJ == 0 {
		goto aY
	}
	cA = ao
aZ:
	cB = cA
	goto N
aW:
	m.StepsLeft = c - 1
	eH = Fn684(m, b, 3)
	a = m.M
	c = m.StepsLeft
	cz = 1
	eI = m.G1
	if eI == cz {
		bI = Q
		bJ = an
		bK = aV
		bL = aW
		bM = P
		bN = z
		bO = j
		bP = cz
		goto g
	}
	ao = eH
	goto aX
aY:
	eK = base.B2i32(ao == 0)
	if ao == 0 {
		k = d
		goto a
	}
	cA = eK
	goto aZ
O:
	aX = 16794977
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if eM != 37 {
		K = aX
		t = j
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+1)))
	if uint32((R-48)&255) < 10 {
		goto a0
	}
	switch R&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a0:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+2)))
	cC = B - 48
	if uint32(cC&255) < 10 {
		goto a1
	}
	switch B&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		K = aX
		t = j
		goto c
	}
a1:
	if 96 < uint32(B&255) {
		goto a2
	}
	cD = cC
a3:
	if uint32((B-65)&255) < 6 {
		goto a4
	}
	cE = cD
a5:
	cF = R << 4
	cG = cF - 112
	if 96 < uint32(R&255) {
		goto a6
	}
	cH = cF
a7:
	if uint32((R-65)&255) < 6 {
		goto a8
	}
	cI = cH
a9:
	ap = base.I32_extend8_s(cE + cI)
	if P == 0 {
		goto ba
	}
	if ap <= -65 {
		S = P
		goto d
	}
	K = 16795008
	t = j
	goto c
a2:
	cD = B - 87
	goto a3
a4:
	cE = B - 55
	goto a5
a6:
	cH = cG
	goto a7
a8:
	cI = cG
	goto a9
d:
	C = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ + C
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(ap)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + C
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + C
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - C
	cK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	if 0 <= cL {
		aq = C
		goto h
	}
	a3 = cL & 255
	if a3&224 == 192 {
		aq = 2
		goto h
	}
	if a3&240 == 224 {
		aq = 3
		goto h
	}
	if a3&248 == 240 {
		goto bb
	}
	cM = 0
bc:
	aq = cM
h:
	a4 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a4
	a5 = aq + cK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2 - a4
	cN = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if 0 <= cN {
		ar = C
		goto i
	}
	a6 = cN & 255
	if a6&224 == 192 {
		goto bd
	}
	if a6&240 == 224 {
		goto be
	}
	if a6&248 == 240 {
		goto bf
	}
	cO = 0
bg:
	ar = cO
i:
	a7 = 3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1 + a7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0 + a7
	a8 = ar + a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	a9 = a2 - a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	cP = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	cQ = 0
	cR = base.B2i32(cP < cQ)
	if cR == cQ {
		T = cR
		D = 1
		goto j
	}
	ba = cP & 255
	cS = base.B2i32(ba&224 != 192)
	if cS == 0 {
		T = cS
		D = 2
		goto j
	}
	bb = base.B2i32(ba&240 != 224)
	if bb == 0 {
		T = bb
		D = 3
		goto j
	}
	if ba&248 == 240 {
		goto bh
	}
	cT = 0
bi:
	T = bb
	D = cT
j:
	bc = D + a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	bd = S - 1
	if bd != 0 {
		cx = bc
		an = a9
		aV = D
		aW = T
		P = bd
		goto H
	}
	be = bc
	bf = a9
	bg = D
	bh = T
	bi = bd
	goto P
bj:
	S = 4
	goto d
ba:
	if 0 <= ap {
		goto bk
	}
	aZ = ap & 255
	if aZ&224 == 192 {
		goto bl
	}
	if aZ&240 == 224 {
		goto bm
	}
	if aZ&248 == 240 {
		goto bj
	}
	K = 16795077
	t = j
	goto c
bk:
	S = 1
	goto d
bl:
	S = 2
	goto d
bm:
	S = 3
	goto d
bb:
	cM = 4
	goto bc
bd:
	ar = 2
	goto i
be:
	ar = 3
	goto i
bf:
	cO = 4
	goto bg
bh:
	cT = 4
	goto bi
S:
	cV = base.B2i32(U == 44)
	if U == 44 {
		r = U
		s = bj
		F = cV
		G = bk
		H = bl
		goto b
	}
	cW = cV
	goto T
U:
	if z != 0 {
		e1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(ax))) = e1
		dx = d
		dy = 1
		goto an
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(eR+5) < uint32(eQ) {
		goto bn
	}
	as = d + 4
	br = 1
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	cX = (eS - bs) << (uint(br) % 32)
	if uint32(cX) <= uint32(br) {
		goto bo
	}
	bt = cX
bp:
	if bs != 0 {
		goto bq
	}
	m.StepsLeft = c - 1
	eU = Fn9751(m, bt)
	a = m.M
	c = m.StepsLeft
	E = eU
br:
	if E == 0 {
		goto bs
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = eV - cY
	if bu != 0 {
		goto bt
	}
bu:
	eW = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + (eW - cY)
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E + (eX-eY)<<(uint(cZ)%32)
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	c0 = cZ
bv:
	if c0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		k = d
		goto a
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16924490
	if Y != 0 {
		goto bw
	}
	c1 = 16861857
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	fH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fH
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eZ
	fI = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fI
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e0
	k = d
	goto a
bo:
	bt = br
	goto bp
bq:
	m.StepsLeft = c - 1
	eT = Fn9754(m, bs, bt)
	a = m.M
	c = m.StepsLeft
	E = eT
	goto br
bs:
	c0 = 0
	goto bv
bt:
	base.MemoryFill(m, E+bu, int32(0), bu)
	goto bu
bw:
	c1 = 16864516
	goto bx
V:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(bv) <= uint32(e3+5) {
		goto by
	}
	bA = r
	J = s
bz:
	if base.I32_extend8_s(bA) < 0 {
		goto bA
	}
	bE = J
bB:
	de = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE + de
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = df + de
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dg
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(fi)
	dh = dg
bC:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fj + bF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk + bF
	di = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dj = di - bF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	dk = di
	dl = dj
	dm = dh
	dn = bv
	goto W
by:
	at = d + 4
	bw = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	c2 = (e4 - bx) << (uint(bw) % 32)
	if uint32(c2) <= uint32(bw) {
		goto bD
	}
	by = c2
bE:
	if bx != 0 {
		goto bF
	}
	m.StepsLeft = c - 1
	e6 = Fn9751(m, by)
	a = m.M
	c = m.StepsLeft
	I = e6
bG:
	if I == 0 {
		goto bH
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	bz = e7 - c3
	if bz != 0 {
		goto bI
	}
bJ:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = I + (e8 - c3)
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I + (e9-fa)<<(uint(c4)%32)
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	c5 = c4
bK:
	if c5 == 0 {
		dr = bv
		goto ad
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	bA = fb
	J = c6
	goto bz
bD:
	by = bw
	goto bE
bF:
	m.StepsLeft = c - 1
	e5 = Fn9754(m, bx, by)
	a = m.M
	c = m.StepsLeft
	I = e5
	goto bG
bH:
	c5 = 0
	goto bK
bI:
	base.MemoryFill(m, I+bz, int32(0), bz)
	goto bJ
bA:
	bB = bA & 255
	if bB&224 != 192 {
		goto bL
	}
	bD = J
bM:
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD + dc
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dd + dc
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bE = fh
	goto bB
bL:
	c7 = base.B2i32(bB&240 == 224)
	if c7 == 0 {
		goto bN
	}
	bC = J
bO:
	da = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC + da
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db + da
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bD = ff
	goto bM
bN:
	if bB&248 != 240 {
		dh = c7
		goto bC
	}
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + c8
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c9 + c8
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bC = fd
	goto bO
X:
	do = z + 1
	if V != 0 {
		aN = au
		aO = V
		aP = av
		n = W
		o = aw
		z = do
		goto k
	}
	bG = do
	goto Y
Z:
	dp = 1
	m.StepsLeft = c - 1
	fn = Fn684(m, b, dp)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == dp {
		bI = au
		bJ = V
		bK = av
		bL = W
		bM = aw
		bN = bG
		bO = j
		bP = 2
		goto g
	}
	bH = fn
	goto aa
ab:
	dq = fp
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	k = d
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if Y != 0 {
		goto bP
	}
	du = 16861857
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	fJ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fJ
	fu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	fK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fK
	fv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	goto ai
bP:
	du = 16864516
	goto bQ
aj:
	dw = b
	goto am
ak:
	m.StepsLeft = c - 1
	Fn9752(m, dv)
	a = m.M
	c = m.StepsLeft
	goto al
ao:
	m.G0 = dx + 16
	m.StepsLeft = c
	return dy
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, fL, fM, fN, fO, fP, z, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, K, x, L, b0, P, c6, b1, b2, c7, c8, f, e, f2 int32
	var f3, f4, f5, f6, f7, f8, g, f9, c9, b3, b4, d, aa, ga, da, a0 int32
	var gb, gc, gd, ge, gf, a1, gg, gh, gi, gj, ab, an, aA, db, gk, gl int32
	var gm, gn, gp, gq, gr, b5, gs, ao, gt, gu, dc, dd, de, a2, a3, gv int32
	var b6, df, gw, dg, gx, gy, gz, dh, gA, di, a4, a5, gB, gC, b7, gD int32
	var dj, gE, gF, dk, dl, dm, dn, gG, gH, gI, gJ, gK, gL, a6, gM, gN int32
	var gO, do, gP, h, gQ, dp, a7, a8, gR, gS, dq, gT, a9, ac, gU, ba int32
	var gV, dr, ds, dt, b8, gW, du, gX, gY, gZ, dv, g0, bb, ap, aq, ar int32
	var g1, g2, g3, bc, g4, dw, bd, aB, N, aC, g5, be, g6, b9, g7, g8 int32
	var g9, ha, hb, dx, hc, hd, bf, dy, he, hf, hg, hh, hi, hj, hk, dz int32
	var hl, dA, ai, dB, hm, hn, ho, dC, hp, hq, ca, hr, dD, hs, ht, hu int32
	var hv, hw, hx, hy, dE, hz, hA, hB, dF, hC, dG, hD, dH, dI, dJ, hE int32
	var hF, Q, w, aD, T, hG, hH, dK, dL, bg, bh, hI, dM, hJ, hK, hL int32
	var dN, ad, hM, hN, dO, dP, bi, bj, hO, dQ, hP, hQ, hR, dR, aj, hS int32
	var dS, bk, hT, hU, hV, cb, hW, R, v, cc, c, hX, bl, hY, hZ, dT int32
	var dU, bm, bn, h0, dV, h1, h2, h3, dW, aE, h4, h5, dX, dY, bo, aF int32
	var h6, dZ, h7, h8, h9, d0, cd, ia, ib, bp, d1, ic, id, ie, d2, d3 int32
	var ig, ce, d4, d5, d6, ih, d7, U, as, at, bq, br, ii, d8, d9, bs int32
	var bt, ij, ea, ik, il, im, eb, in, io, ec, ae, bu, ip, cf, iq, ed int32
	var ir, is, it, ee, bv, af, au, iu, ef, iv, iw, ix, iy, iz, eg, iA int32
	var iB, bw, eh, iC, cg, iD, iE, iF, iG, iH, iI, iJ, iK, ei, iL, iM int32
	var ch, iN, ej, iO, iP, ci, iQ, iR, iS, iT, iU, iV, ek, iW, iX, iY int32
	var el, iZ, aG, i0, aH, i1, i2, i3, bx, i4, em, i5, en, eo, cj, aI int32
	var ck, cl, aJ, i6, ep, i7, i8, eq, cm, by, i9, er, es, ja, et, av int32
	var cn, co, eu, jb, jc, ev, cp, ew, bz, aK, ex, jd, je, jf, jg, jh int32
	var ji, ey, jj, bA, bB, cq, cr, cs, jk, jl, jm, S, jn, ct, ez, eA int32
	var jo, cu, eB, ag, V, bC, aL, bD, jp, eC, eD, bE, aM, jq, eE, jr int32
	var js, jt, eF, bF, ju, cv, jv, bG, eG, jw, jx, jy, eH, bH, bI, aw int32
	var jz, eI, jA, jB, jC, jD, jE, eJ, jF, jG, bJ, eK, jH, cw, jI, jJ int32
	var jK, jL, jM, jN, jO, jP, eL, jQ, jR, cx, jS, eM, jT, jU, cy, jV int32
	var jW, jX, jY, jZ, j0, eN, j1, j2, j3, eO, j4, aN, j5, aO, j6, j7 int32
	var j8, bK, j9, eP, eQ, cz, cA, cB, cC, ka, eR, eS, ah, ak, eT, cD int32
	var eU, kb, cE, cF, kc, kd, eV, ke, kf, kg, kh, aP, ki, cG, cH, kj int32
	var kk, eW, kl, aQ, bL, bM, aR, km, kn, ko, ax, kp, eX, eY, eZ, kq int32
	var aS, kr, cI, e0, ks, kt, ku, kv, kw, kx, e1, ky, e2, e3, cJ, cK int32
	var bN, bO, cL, u, W, X, Y, kz, bP, kA, e4, kB, cM, e5, kC, e6 int32
	var cN, e7, kD, e8, al, O, aT, cO, cP, kE, aU, cQ, cR, kF, e9, fa int32
	var kG, kH, fb, bQ, aV, ay, aW, kI, cS, kJ, kK, kL, kM, kN, bR, kO int32
	var kP, kQ, kR, bS, cT, fc, fd, kS, kT, kU, kV, kW, kX, kY, fe, kZ int32
	var k0, k1, cU, cV, k2, ff, k3, k4, fg, k5, k6, k7, k8, k9, la, lb int32
	var bT, lc, ld, le, fh, lf, aX, lg, lh, aY, li, lj, lk, ll, lm, ln int32
	var fi, lo, lp, cW, bU, lq, lr, ls, lt, lu, lv, lw, cX, lx, fj, ly int32
	var lz, cY, lA, lB, fk, lC, fl, fm, lD, lE, lF, lG, lH, lI, fn, lJ int32
	var lK, lL, lM, lN, az, bV, bW, bX, cZ, lO, fo, fp, fq, lP, c0, lQ int32
	var lR, lS, lT, lU, c1, lV, lW, lX, aZ, fr, fs, lY, lZ, l5, l6, l7 int32
	var l8, l9, ft, ma, fu, mb, bY, bZ, mc, fv, c2, md, me, am, mf, c3 int32
	var fw, mg, fx, fy, mh, mi, mj, mk, ml, mm, c4, mn, mo, mp, fz, mq int32
	var fA, A, B, C, D, E, F, G, y, H, I, mr, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, ms, mt, c5, mu, mv, mw, i, j, k, l int32
	var n, o, p, q, r, s, t, mx, my, mz, mA, mB, mC, J, mD, mE int32
	var mF int32
	_ = lB
	Z = 0
	fL = m.G1
	if fL == 2 {
		goto t
	}
	K = l0
	x = l1
	L = l2
	b0 = l3
	P = l4
	c6 = Z
	b1 = Z
	b2 = Z
	c7 = Z
	c8 = Z
	f = Z
	e = Z
u:
	f2 = m.G1
	if f2 == 2 {
		goto v
	}
	g = Z
w:
	f9 = m.G1
	if f9 == 0 {
		goto x
	}
	b4 = c6
	d = c7
	aa = c8
y:
	ga = m.G1
	da = 0
	if base.B2i32(ga == da)|base.B2i32(g == da) != 0 {
		goto z
	}
	h = b1
A:
	gQ = m.G1
	if gQ == 0 {
		goto B
	}
	a7 = b4
	a8 = b2
C:
	gR = m.G1
	if gR == 0 {
		goto D
	}
	a9 = a7
	ac = a8
E:
	gU = m.G1
	if gU == 0 {
		goto F
	}
	ba = a9
G:
	gV = m.G1
	if gV == 0 {
		goto H
	}
	b8 = ba
I:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	gY = m.G1
	if gY == 0 {
		goto L
	}
	bb = K
	ap = x
	aq = P
	ar = b8
M:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	bc = bb
O:
	g4 = m.G1
	if g4 == 0 {
		goto P
	}
	bd = bc
	aB = ap
	N = aq
	aC = ar
c:
	g5 = m.G1
	if g5 != 0 {
		goto Q
	}
	be = aa + 12
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	dG = be
T:
	hD = m.G1
	if hD == 0 {
		goto U
	}
	Q = dG
	w = aB
	aD = aC
	T = ac
V:
	hG = m.G1
	if hG == 0 {
		goto W
	}
	bg = L
	bh = h
X:
	hI = m.G1
	if bg != 0 {
		goto Y
	}
	dM = 1
Z:
	if dM != 0 {
		goto aa
	}
	ad = bh
ab:
	hM = m.G1
	if hM == 0 {
		goto ac
	}
	bi = bg
	bj = aD
ad:
	hO = m.G1
	if bi != 0 {
		goto ae
	}
	dQ = 1
af:
	if dQ != 0 {
		goto ag
	}
	aj = bj
ah:
	hS = m.G1
	if hS == 0 {
		goto ai
	}
	bk = bi
aj:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	cb = Q
al:
	hW = m.G1
	if hW == 0 {
		A = cb
		B = w
		C = bk
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	R = cb
	v = bk
	cc = aj
	c = ad
am:
	hX = m.G1
	if hX != 0 {
		goto an
	}
	bl = base.B2i32(N == 0)
ao:
	hY = m.G1
	if hY == 0 {
		goto ap
	}
	bm = bl
	bn = cc
aq:
	h0 = m.G1
	if bm != 0 {
		goto ar
	}
	dV = 1
as:
	if dV != 0 {
		goto at
	}
	aE = bn
au:
	h4 = m.G1
	if h4 == 0 {
		goto av
	}
	bo = bm
	aF = T
aw:
	h6 = m.G1
	if aF != 0 {
		goto ax
	}
	dZ = 1
ay:
	if dZ != 0 {
		goto az
	}
	cd = bo
aA:
	ia = m.G1
	ib = m.G1
	if ib != 0 {
		goto aB
	}
	bp = base.B2i32(cd == aE)
aC:
	if bp != 0 {
		goto aD
	}
	d1 = 1
aE:
	if d1 != 0 {
		goto aF
	}
	d3 = R
aG:
	ig = m.G1
	if ig == 0 {
		goto aH
	}
	U = d3
	as = w
	at = bp
	bq = aE
	br = aF
aI:
	ii = m.G1
	if ii == 0 {
		goto aJ
	}
	bs = bq
	bt = br
aK:
	ij = m.G1
	if bt != 0 {
		goto aL
	}
	ea = 1
aM:
	if ea != 0 {
		goto aN
	}
	ae = as
	bu = bs
aO:
	ip = m.G1
	if ip == 0 {
		goto aP
	}
	bv = at
	af = bu
	au = bt
aQ:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 11) != 0 {
		goto aR
	}
	aG = ae
aS:
	i0 = m.G1
	if i0 != 0 {
		goto aT
	}
	aH = bv + au
aU:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(g == 12) != 0 {
		goto aV
	}
	bx = U
aW:
	i4 = m.G1
	if i4 == 0 {
		goto aX
	}
	en = bx
	eo = aG
aY:
	cj = en
	aI = eo
	ck = aH
	cl = af
	aJ = au
e:
	i6 = m.G1
	if i6 == 0 {
		goto aZ
	}
	bA = cj
	bB = aI
	cq = ck
	cr = cl
	cs = aJ
a0:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 13) != 0 {
		goto a1
	}
	S = f
a2:
	jn = m.G1
	if jn == 0 {
		goto a3
	}
	ag = bA
	V = bB
	bC = cq
	aL = cr
	bD = cs
a4:
	jp = m.G1
	if jp == 0 {
		goto a5
	}
	bE = bC
	aM = bD
a6:
	jq = m.G1
	if aM != 0 {
		goto a7
	}
	eE = 1
a8:
	if eE != 0 {
		goto a9
	}
	bF = bE
ba:
	ju = m.G1
	if ju == 0 {
		goto bb
	}
	bH = bF
	bI = aL
	aw = aM
bc:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(g == 15) != 0 {
		goto bd
	}
	aN = bI
be:
	j5 = m.G1
	if j5 != 0 {
		goto bf
	}
	aO = bH + aw
bg:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 16) != 0 {
		goto bh
	}
	bK = ag
bi:
	j9 = m.G1
	if j9 == 0 {
		goto bj
	}
	eQ = bK
bk:
	cz = eQ
	cA = aO
	cB = aN
	cC = aw
f:
	ka = m.G1
	if ka != 0 {
		goto bl
	}
	eR = 0
bm:
	eS = cz
	ah = V
	ak = eR
	eT = cB
	cD = cC
	eU = e
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = m.G1
	if kb == 0 {
		goto bo
	}
	aQ = eS
	bL = eT
	bM = cD
	aR = eU
bp:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 17) != 0 {
		goto bq
	}
	ax = bL
br:
	kp = m.G1
	if kp == 0 {
		goto bs
	}
	eZ = aQ
bt:
	kq = m.G1
	if kq == 0 {
		goto bu
	}
	e2 = eZ
	e3 = ah
bv:
	cJ = e2
	cK = e3
	bN = v
	bO = ak
	cL = ax
	u = c
	W = bM
	X = S
	Y = aR
g:
	kz = m.G1
	if kz == 0 {
		goto bw
	}
	al = cJ
	O = cK
	aT = bN
	cO = bO
	cP = cL
bx:
	kE = m.G1
	if kE == 0 {
		goto by
	}
	bQ = al
	aV = aT
	ay = cO
	aW = cP
bz:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(g == 18) != 0 {
		goto bA
	}
	aX = d
bB:
	lg = m.G1
	if lg == 0 {
		goto bC
	}
	aY = bQ
bD:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 19) != 0 {
		goto bE
	}
bF:
	lN = m.G1
	if lN == 0 {
		A = aY
		B = O
		C = aV
		D = ay
		E = aW
		F = u
		G = W
		y = aX
		H = X
		I = Y
		goto b
	}
	az = aY
	bV = aV
	bW = ay
	bX = aW
	cZ = aX
bG:
	lO = m.G1
	fo = 0
	if base.B2i32(lO == fo)&base.B2i32(fo <= az+1073741824) != 0 {
		goto bH
	}
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(g == 20) != 0 {
		goto bI
	}
	fA = cZ
bJ:
	A = az
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fA
	H = X
	I = Y
b:
	mr = m.G1
	if mr == 0 {
		goto bK
	}
	fB = A
	fC = B
	fD = C
	fE = D
	fF = E
	fG = F
	fH = G
	fI = y
	fJ = H
	fK = I
bL:
	ms = m.G1
	if ms == 0 {
		goto bM
	}
	c5 = fB
bN:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(g == 21) != 0 {
		goto bO
	}
bP:
	mw = m.G1
	if mw == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 48
	fP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(z)))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(z)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	fX = *(*int32)(unsafe.Add(a, uint32(z)+32))
	fY = *(*int32)(unsafe.Add(a, uint32(z)+36))
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+40))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = fQ
	x = f1
	L = fR
	b0 = fS
	P = fT
	c6 = fU
	b1 = fV
	b2 = fW
	c7 = fY
	c8 = fX
	f = fZ
	e = f0
	goto u
a:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = t
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = s
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 48
	m.StepsLeft = b
	return 0
v:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	g = f8
	goto w
x:
	c9 = m.G0
	b3 = c9 - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = x
	b4 = c9
	d = 2
	aa = b3
	goto y
z:
	a0 = 0
	gb = m.G1
	if gb == 2 {
		goto bR
	}
	ab = K
	an = 17313196
	aA = a0
	db = a0
bS:
	gk = m.G1
	if gk == 2 {
		goto bT
	}
	b5 = a0
bU:
	gs = m.G1
	if gs != 0 {
		goto bV
	}
	ao = base.B2i32(ab == 0)
bW:
	gt = m.G1
	if gt == 0 {
		goto bX
	}
	de = a0
	a2 = aA
	a3 = ao
bY:
	gv = m.G1
	if gv == 0 {
		goto bZ
	}
b0:
	gw = m.G1
	dg = 0
	if base.B2i32(gw == dg)|base.B2i32(b5 == dg) != 0 {
		goto b1
	}
b2:
	gy = m.G1
	if gy == 0 {
		goto b3
	}
b4:
	gz = m.G1
	if gz == 0 {
		goto b5
	}
	a4 = a2
	a5 = a3
d:
	gB = m.G1
	if gB == 0 {
		goto b6
	}
	b7 = an
b7:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(b5 == 1) != 0 {
		goto b8
	}
b9:
	gF = m.G1
	if gF == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gP = m.G1
	if gP == 1 {
		i = K
		j = x
		k = L
		l = P
		n = b4
		o = b1
		p = b2
		q = d
		r = f
		s = e
		t = 0
		goto a
	}
	h = do
	goto A
bR:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(a1)))
	gh = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ab = gg
	an = gh
	aA = gj
	db = gi
	goto bS
i:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dn
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = ab
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dl
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	do = 0
	goto h
bT:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	b5 = gr
	goto bU
bV:
	ao = db
	goto bW
bX:
	if ao != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	if ab&3 != 0 {
		a4 = aA
		a5 = ao
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gu&31 != 12 {
		a4 = aA
		a5 = ao
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	dd = dc & -2
	de = dd
	a2 = dc
	a3 = dd
	goto bY
bZ:
	b6 = de
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == b6 {
		goto b4
	}
	df = *(*int32)(unsafe.Add(a, uint32(b6+52)))
	if df != 0 {
		b6 = df
		goto cb
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3913(m, a3, an)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		dk = an
		dl = a2
		dm = a3
		dn = 0
		goto i
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	dh = ab + 20
	if a2&1 != 0 {
		goto cc
	}
	gA = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = gA
cd:
	do = di
	goto h
cc:
	di = dh
	goto cd
b6:
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	b7 = gC
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3914(m, ab, b7)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gE = m.G1
	if gE == dj {
		dk = b7
		dl = a4
		dm = a5
		dn = dj
		goto i
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = dp
	a8 = base.B2i32(dp == 2)
	goto C
D:
	if a8 != 0 {
		fB = K
		fC = x
		fD = L
		fE = P
		fF = a7
		fG = h
		fH = a8
		fI = d
		fJ = f
		fK = e
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 2
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gS & -2
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = base.B2i32(gT < dq)
	ac = dq
	goto E
F:
	if a9 != 0 {
		A = K
		B = x
		C = L
		D = P
		E = a9
		F = h
		G = ac
		y = d
		H = f
		I = e
		goto b
	}
	ba = base.B2i32(x == 0)
	goto G
H:
	if ba != 0 {
		bd = K
		aB = x
		N = P
		aC = ba
		goto c
	}
	dr = x & 3
	if dr != 0 {
		bd = K
		aB = x
		N = P
		aC = dr
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	dt = base.B2i32(ds&31 != 6)
	if ds&31 != 6 {
		bd = K
		aB = x
		N = P
		aC = dt
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	b8 = dt
	goto I
J:
	m.StepsLeft = b - 1
	Fn4361(m, K, x)
	a = m.M
	b = m.StepsLeft
	du = 1
	gX = m.G1
	if gX == du {
		i = K
		j = x
		k = L
		l = P
		n = b8
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = du
		goto a
	}
	goto K
L:
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P != 0 {
		goto ce
	}
	dv = 664
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bb = g0
	ap = gZ
	aq = dv
	ar = h + 16
	goto M
ce:
	dv = 663
	goto cf
N:
	m.StepsLeft = b - 1
	g2 = Fn6843(m, bb, ap, aq, h, ar)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		i = bb
		j = ap
		k = L
		l = aq
		n = ar
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 2
		goto a
	}
	bc = g2
	goto O
P:
	dw = base.B2i32(bc != -1)
	if bc != -1 {
		cJ = dw
		cK = ap
		bN = L
		bO = aq
		cL = ar
		u = h
		W = ac
		X = f
		Y = e
		goto g
	}
	A = dw
	B = ap
	C = L
	D = aq
	E = ar
	F = h
	G = ac
	y = d
	H = f
	I = e
	goto b
Q:
	be = bd
	goto R
S:
	b9 = 0
	g7 = m.G1
	if g7 == 2 {
		goto cg
	}
	bf = be
	dy = b9
ch:
	he = m.G1
	if he == 2 {
		goto ci
	}
	dz = b9
cj:
	hl = m.G1
	if hl == 0 {
		goto ck
	}
	ai = dy
	dB = b9
cl:
	hm = m.G1
	if hm == 0 {
		goto cm
	}
cn:
	ho = m.G1
	dC = 0
	if base.B2i32(ho == dC)|base.B2i32(dz == dC) != 0 {
		goto co
	}
	ca = ai
cp:
	hr = m.G1
	if hr == 0 {
		goto cq
	}
cr:
	dD = ca
cs:
	hs = m.G1
	if hs == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hC = m.G1
	if hC == 1 {
		i = be
		j = aB
		k = L
		l = N
		n = aC
		o = h
		p = ac
		q = d
		r = f
		s = e
		t = 3
		goto a
	}
	dG = dF
	goto T
cg:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(dx)))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bf = hc
	dy = hd
	goto ch
cu:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = 0
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = ai
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 8
	dF = 0
	goto j
ci:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dz = hk
	goto cj
ck:
	dA = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = dA
	dB = base.B2i32(dA == 0)
	goto cl
cm:
	if dB != 0 {
		goto k
	}
	if ai&3 != 0 {
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hn&31 == 5 {
		dD = ai
		goto cs
	}
k:
	goto cn
co:
	m.StepsLeft = b - 1
	hp = Fn5985(m, ai, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto cu
	}
	ca = hp
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca
	goto cr
ct:
	dF = dD
	goto j
U:
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = dH
	w = dJ
	aD = base.B2i32(dI <= hE-hF)
	T = dI
	goto V
W:
	if aD != 0 {
		R = Q
		v = L
		cc = aD
		c = h
		goto am
	}
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	dK = 127
	dL = int32(uint32(hH)>>22) & dK
	bg = base.B2i32(dL != dK)
	bh = dL
	goto X
Y:
	dM = hI
	goto Z
aa:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 4) != 0 {
		goto cv
	}
	dN = bh
cw:
	ad = dN
	goto ab
cv:
	m.StepsLeft = b - 1
	hK = Fn3462(m, w)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		i = Q
		j = w
		k = bg
		l = N
		n = aD
		o = bh
		p = T
		q = d
		r = f
		s = e
		t = 4
		goto a
	}
	dN = hK
	goto cw
ac:
	hN = *(*int32)(unsafe.Add(a, uint32(Q)))
	dO = 127
	dP = int32(uint32(hN)>>22) & dO
	bi = base.B2i32(dP != dO)
	bj = dP
	goto ad
ae:
	dQ = hO
	goto af
ag:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(g == 5) != 0 {
		goto cx
	}
	dR = bj
cy:
	aj = dR
	goto ah
cx:
	m.StepsLeft = b - 1
	hQ = Fn3462(m, Q)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		i = Q
		j = w
		k = bi
		l = N
		n = bj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 5
		goto a
	}
	dR = hQ
	goto cy
ai:
	dS = base.B2i32(aj == ad)
	if aj == ad {
		A = Q
		B = w
		C = dS
		D = N
		E = aj
		F = ad
		G = T
		y = d
		H = f
		I = e
		goto b
	}
	bk = dS
	goto aj
ak:
	m.StepsLeft = b - 1
	hU = Fn3496(m, w, Q)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		i = Q
		j = w
		k = bk
		l = N
		n = aj
		o = ad
		p = T
		q = d
		r = f
		s = e
		t = 6
		goto a
	}
	cb = hU
	goto al
an:
	bl = N
	goto ao
ap:
	if bl != 0 {
		bA = R
		bB = w
		cq = bl
		cr = cc
		cs = T
		goto a0
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = 127
	dU = int32(uint32(hZ)>>22) & dT
	bm = base.B2i32(dU != dT)
	bn = dU
	goto aq
ar:
	dV = h0
	goto as
at:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 7) != 0 {
		goto cz
	}
	dW = bn
cA:
	aE = dW
	goto au
cz:
	m.StepsLeft = b - 1
	h2 = Fn3462(m, w)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		i = R
		j = w
		k = v
		l = bm
		n = bn
		o = c
		p = T
		q = d
		r = f
		s = e
		t = 7
		goto a
	}
	dW = h2
	goto cA
av:
	h5 = *(*int32)(unsafe.Add(a, uint32(R)))
	dX = 127
	dY = int32(uint32(h5)>>22) & dX
	bo = dY
	aF = base.B2i32(dY != dX)
	goto aw
ax:
	dZ = h6
	goto ay
az:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 8) != 0 {
		goto cB
	}
	d0 = bo
cC:
	cd = d0
	goto aA
cB:
	m.StepsLeft = b - 1
	h8 = Fn3462(m, R)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		i = R
		j = w
		k = v
		l = bo
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 8
		goto a
	}
	d0 = h8
	goto cC
aB:
	bp = cd
	goto aC
aD:
	d1 = ia
	goto aE
aF:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(g == 9) != 0 {
		goto cD
	}
	d2 = R
cE:
	d3 = d2
	goto aG
cD:
	m.StepsLeft = b - 1
	id = Fn3496(m, w, R)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		i = R
		j = w
		k = v
		l = bp
		n = aE
		o = c
		p = aF
		q = d
		r = f
		s = e
		t = 9
		goto a
	}
	d2 = id
	goto cE
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = ce + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if d6&8192 != 0 {
		goto cF
	}
	d7 = d4
cG:
	U = d7
	as = ce
	at = d5
	bq = d6
	br = base.B2i32(d5 == 0)
	goto aI
cF:
	ih = *(*int32)(unsafe.Add(a, uint32(d4)))
	d7 = ih
	goto cG
aJ:
	if br != 0 {
		cj = U
		aI = as
		ck = at
		cl = bq
		aJ = br
		goto e
	}
	d8 = 127
	d9 = int32(uint32(bq)>>22) & d8
	bs = d9
	bt = base.B2i32(d9 != d8)
	goto aK
aL:
	ea = ij
	goto aM
aN:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(g == 10) != 0 {
		goto cH
	}
	eb = bs
cI:
	in = m.G1
	if in != 0 {
		goto cJ
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = io
cK:
	ae = ec
	bu = eb
	goto aO
cH:
	m.StepsLeft = b - 1
	il = Fn3462(m, as)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		i = U
		j = as
		k = v
		l = at
		n = bs
		o = c
		p = bt
		q = d
		r = f
		s = e
		t = 10
		goto a
	}
	eb = il
	goto cI
cJ:
	ec = as
	goto cK
aP:
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	iq = base.B2i32(cf == bu)
	if cf == bu {
		cj = U
		aI = ae
		ck = at
		cl = iq
		aJ = cf
		goto e
	}
	ed = ae + 16
	ir = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if is&32 != 0 {
		goto cL
	}
	ee = ed
cM:
	bv = ee
	af = U + at
	au = ir
	goto aQ
cL:
	it = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = it
	goto cM
aR:
	ef = 0
	iv = m.G1
	if iv == 2 {
		goto cN
	}
	bw = ae
	eh = ef
cO:
	iC = m.G1
	if iC != 0 {
		goto cP
	}
	cg = 0
cQ:
	iD = m.G1
	iE = m.G1
	if iE == 2 {
		goto cR
	}
	ei = ef
cS:
	if base.B2i32(iD == 0)|base.B2i32(ei == 0) != 0 {
		goto cT
	}
	ch = bw
cU:
	iN = m.G1
	if iN == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iZ = m.G1
	if iZ == 1 {
		i = U
		j = ae
		k = v
		l = bv
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 11
		goto a
	}
	aG = el
	goto aS
cW:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = cg
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	el = 0
	goto l
cN:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(eg)))
	iB = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	bw = iA
	eh = iB
	goto cO
cP:
	cg = eh
	goto cQ
cR:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	ei = iK
	goto cS
cT:
	m.StepsLeft = b - 1
	iL = Fn3462(m, bw)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		goto cW
	}
	ch = iL
	goto cU
cV:
	if ch < 0 {
		ci = cg
		goto m
	}
	ej = ch & 16777215
	iO = *(*int32)(unsafe.Add(a, _consts[24]))
	if iO <= ej {
		ci = 0
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ej<<4)+uint32(_consts[25])))
	ci = iP
m:
	el = ci
	goto l
aT:
	aH = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	i2 = Fn7000(m, aG, U, af, aH)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		i = U
		j = aG
		k = v
		l = aH
		n = af
		o = c
		p = au
		q = d
		r = f
		s = e
		t = 12
		goto a
	}
	bx = i2
	goto aW
aX:
	em = base.B2i32(bx != af)
	if bx != af {
		A = em
		B = aG
		C = v
		D = aH
		E = af
		F = c
		G = au
		y = d
		H = f
		I = e
		goto b
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = em
	eo = i5
	goto aY
aZ:
	ep = aI + 16
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if i7&32 != 0 {
		goto cX
	}
	eq = ep
cY:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	by = cm + 16
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	es = base.B2i32(er&32 == 0)
	if er&32 == 0 {
		goto cZ
	}
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	et = ja
c0:
	av = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if av != 0 {
		goto c1
	}
c2:
	bz = 0
c3:
	if bz != 0 {
		A = bz
		B = av
		C = v
		D = es
		E = by
		F = c
		G = aJ
		y = d
		H = f
		I = e
		goto b
	}
	aK = 0
	ex = c + 16
	m.StepsLeft = b - 1
	Fn7022(m, ex)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jd = Fn7023(m, ex, 1)
	a = m.M
	b = m.StepsLeft
	if jd == aK {
		goto c4
	}
c5:
	cJ = bz
	cK = av
	bN = v
	bO = es
	cL = by
	u = c
	W = aJ
	X = f
	Y = e
	goto g
cX:
	i8 = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = i8
	goto cY
cZ:
	et = by
	goto c0
c1:
	cn = i9 + eq
	co = et
	eu = av
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	ev = jb - jc
	if ev != 0 {
		bz = ev
		goto c3
	}
	cp = 1
	ew = eu - cp
	if ew != 0 {
		cn = cn + cp
		co = co + cp
		eu = ew
		goto c6
	}
	goto c2
c4:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if je == 1 {
		goto c7
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ji))) = aK
	ey = aK + av
c8:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ey
	goto c5
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jg + aK
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ey = jh + (aK + av)
	goto c8
a1:
	m.StepsLeft = b - 1
	jl = Fn3496(m, bB, bA)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		i = bA
		j = bB
		k = v
		l = cq
		n = cr
		o = c
		p = cs
		q = d
		r = f
		s = e
		t = 13
		goto a
	}
	S = jl
	goto a2
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = ct + 16
	eA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if eA&8192 != 0 {
		goto c9
	}
	cu = ez
da:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = cu
	V = eB + cu
	bC = base.B2i32(eB == 0)
	aL = ct
	bD = eA
	goto a4
c9:
	jo = *(*int32)(unsafe.Add(a, uint32(ez)))
	cu = jo
	goto da
a5:
	if bC != 0 {
		cz = ag
		cA = bC
		cB = aL
		cC = bD
		goto f
	}
	eC = 127
	eD = int32(uint32(bD)>>22) & eC
	bE = eD
	aM = base.B2i32(eD != eC)
	goto a6
a7:
	eE = jq
	goto a8
a9:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(g == 14) != 0 {
		goto db
	}
	eF = bE
dc:
	bF = eF
	goto ba
db:
	m.StepsLeft = b - 1
	js = Fn3462(m, aL)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		i = ag
		j = V
		k = v
		l = bE
		n = aL
		o = c
		p = aM
		q = d
		r = S
		s = e
		t = 14
		goto a
	}
	eF = js
	goto dc
bb:
	cv = *(*int32)(unsafe.Add(a, _consts[23]))
	jv = base.B2i32(cv == bF)
	if cv == bF {
		cz = ag
		cA = jv
		cB = cv
		cC = aM
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = bG + 16
	jw = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if jx&32 != 0 {
		goto dd
	}
	eH = eG
de:
	bH = eH
	bI = bG
	aw = jw
	goto bc
dd:
	jy = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = jy
	goto de
bd:
	eI = 0
	jA = m.G1
	if jA == 2 {
		goto df
	}
	bJ = bI
	eK = eI
dg:
	jH = m.G1
	if jH != 0 {
		goto dh
	}
	cw = 0
di:
	jI = m.G1
	jJ = m.G1
	if jJ == 2 {
		goto dj
	}
	eL = eI
dk:
	if base.B2i32(jI == 0)|base.B2i32(eL == 0) != 0 {
		goto dl
	}
	cx = bJ
dm:
	jS = m.G1
	if jS == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j4 = m.G1
	if j4 == 1 {
		i = ag
		j = V
		k = v
		l = bH
		n = bI
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 15
		goto a
	}
	aN = eO
	goto be
do:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = cw
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 8
	eO = 0
	goto n
df:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jG = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bJ = jF
	eK = jG
	goto dg
dh:
	cw = eK
	goto di
dj:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 4
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eL = jP
	goto dk
dl:
	m.StepsLeft = b - 1
	jQ = Fn3462(m, bJ)
	a = m.M
	b = m.StepsLeft
	jR = m.G1
	if jR == 1 {
		goto do
	}
	cx = jQ
	goto dm
dn:
	if cx < 0 {
		cy = cw
		goto o
	}
	eM = cx & 16777215
	jT = *(*int32)(unsafe.Add(a, _consts[24]))
	if jT <= eM {
		cy = 0
		goto o
	}
	jU = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[25])))
	cy = jU
o:
	eO = cy
	goto n
bf:
	aO = bH
	goto bg
bh:
	m.StepsLeft = b - 1
	j7 = Fn7000(m, aN, ag, V, aO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		i = ag
		j = V
		k = v
		l = aO
		n = aN
		o = c
		p = aw
		q = d
		r = S
		s = e
		t = 16
		goto a
	}
	bK = j7
	goto bi
bj:
	eP = base.B2i32(bK != V)
	if bK != V {
		A = eP
		B = V
		C = v
		D = aO
		E = aN
		F = c
		G = aw
		y = d
		H = S
		I = e
		goto b
	}
	eQ = eP
	goto bk
bl:
	eR = cA
	goto bm
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cF = cE + 16
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+1)))
	if kc&32 != 0 {
		goto dp
	}
	eV = cF
dq:
	ke = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aP = Fn6828(m, eV, ke, ah, kg-(kh+ak), S)
	a = m.M
	b = m.StepsLeft
	ki = base.B2i32(aP == -1)
	if aP == -1 {
		A = ki
		B = ah
		C = v
		D = ak
		E = cF
		F = c
		G = cD
		y = d
		H = S
		I = aP
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = cG + 16
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+1)))
	if kj&32 != 0 {
		goto dr
	}
	eW = cH
ds:
	kl = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	aQ = ah + aP
	bL = eW + kl
	bM = cH
	aR = aP
	goto bp
dp:
	kd = *(*int32)(unsafe.Add(a, uint32(cF)))
	eV = kd
	goto dq
dr:
	kk = *(*int32)(unsafe.Add(a, uint32(cH)))
	eW = kk
	goto ds
bq:
	m.StepsLeft = b - 1
	kn = Fn6995(m, S, ah, aQ, bL)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		i = aQ
		j = ah
		k = v
		l = ak
		n = bL
		o = c
		p = bM
		q = d
		r = S
		s = aR
		t = 17
		goto a
	}
	ax = kn
	goto br
bs:
	eX = base.B2i32(aQ == ax)
	if eX != 0 {
		eZ = eX
		goto bt
	}
	eY = ak - ah
	eS = eY
	ah = ax
	ak = ax + eY
	eT = ax
	cD = bM
	eU = aR
	goto bn
bu:
	aS = ak + aR
	kr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	e0 = c + 16
	m.StepsLeft = b - 1
	Fn7022(m, e0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ks = Fn7023(m, e0, 1)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto dt
	}
du:
	e2 = aS
	e3 = cI
	goto bv
dt:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if kt == 1 {
		goto dv
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kx))) = aS
	e1 = aS + cI
dw:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ky))) = e1
	goto du
dv:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv + aS
	kw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = kw + (aS + cI)
	goto dw
bw:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bP
	kA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = kA | 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+36)))
	if bN == 0 {
		goto dx
	}
	if e4&1 != 0 {
		goto dy
	}
	cM = bP
dz:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	kC = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cM + kC
	e6 = cM
	cN = e5
dA:
	e7 = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if e4&1 != 0 {
		goto dB
	}
	e8 = e7
dC:
	al = kD - e8
	O = bP
	aT = base.B2i32(b0 == e7)
	cO = e6
	cP = cN
	goto bx
dx:
	kB = *(*int32)(unsafe.Add(a, uint32(u)+28))
	e6 = bO
	cN = kB
	goto dA
dy:
	cM = 0
	goto dz
dB:
	e8 = bP
	goto dC
by:
	if aT != 0 {
		az = al
		bV = aT
		bW = cO
		bX = cP
		cZ = d
		goto bG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if cQ < O {
		A = al
		B = O
		C = aT
		D = cQ
		E = aU
		F = u
		G = W
		y = d
		H = X
		I = Y
		goto b
	}
	cR = cQ - O
	kF = base.B2i32(al < cR)
	if al < cR {
		goto dD
	}
	e9 = cR
dE:
	fa = aU + 16
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if kG&32 != 0 {
		goto dF
	}
	fb = fa
dG:
	bQ = fb + O
	aV = kF
	ay = e9
	aW = aU
	goto bz
dD:
	e9 = al
	goto dE
dF:
	kH = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = kH
	goto dG
bA:
	cS = 0
	kJ = m.G1
	if kJ == 2 {
		goto dH
	}
	bS = bQ
	cT = ay
	fc = cS
	fd = cS
dI:
	kS = m.G1
	if kS == 2 {
		goto dJ
	}
	fe = cS
dK:
	kZ = m.G1
	if kZ == 0 {
		goto dL
	}
	cU = fc
	cV = fd
dM:
	k2 = m.G1
	ff = 0
	if base.B2i32(k2 == ff)|base.B2i32(fe == ff) != 0 {
		goto dN
	}
	fg = bS
dO:
	k5 = m.G1
	if k5 == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	lf = m.G1
	if lf == 1 {
		i = bQ
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = d
		r = X
		s = Y
		t = 18
		goto a
	}
	aX = fh
	goto bB
dH:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 16
	kN = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(bR)))
	kP = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = kO
	cT = kP
	fc = kR
	fd = kQ
	goto dI
dQ:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = 0
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = cU
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	fh = 0
	goto p
dJ:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	fe = kY
	goto dK
dL:
	k0 = *(*int32)(unsafe.Add(a, _consts[26]))
	k1 = *(*int32)(unsafe.Add(a, _consts[27]))
	cU = k1
	cV = k0
	goto dM
dN:
	m.StepsLeft = b - 1
	k3 = Fn7417(m, cU, bS, cT, cV)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		goto dQ
	}
	fg = k3
	goto dO
dP:
	fh = fg
	goto p
bC:
	lh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aY = lh
	goto bD
bE:
	lj = m.G1
	if lj == 2 {
		goto dR
	}
	cW = aX
	bU = aY
dS:
	lq = m.G1
	if lq == 2 {
		goto dT
	}
	cX = 0
dU:
	lx = m.G1
	fj = 0
	if base.B2i32(lx == fj)|base.B2i32(cX == fj) != 0 {
		goto dV
	}
	cY = bU
dW:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(cX == 1) != 0 {
		goto dX
	}
q:
	lM = m.G1
	if lM == 1 {
		i = aY
		j = O
		k = aV
		l = ay
		n = aW
		o = u
		p = W
		q = aX
		r = X
		s = Y
		t = 19
		goto a
	}
	goto bF
dR:
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm - 8
	ln = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(ln)))
	lo = *(*int32)(unsafe.Add(a, uint32(fi)))
	lp = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	cW = lo
	bU = lp
	goto dS
r:
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = fm
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 4
	lI = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = cW
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = fl
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 8
	goto q
dT:
	lr = m.G2
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lt - 4
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	cX = lw
	goto dU
dV:
	m.StepsLeft = b - 1
	ly = Fn3462(m, bU)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		fl = bU
		fm = 0
		goto r
	}
	cY = ly
	goto dW
dX:
	m.StepsLeft = b - 1
	lB = Fn3491(m, cW, cY)
	a = m.M
	b = m.StepsLeft
	fk = 1
	lC = m.G1
	if lC == fk {
		fl = cY
		fm = fk
		goto r
	}
	goto q
bH:
	fp = 1
	fq = az << (uint(fp) % 32)
	A = fq
	B = O
	C = bV
	D = bW
	E = bX
	F = u
	G = W
	y = fq | fp
	H = X
	I = Y
	goto b
bI:
	c0 = 0
	lQ = m.G1
	if lQ == 2 {
		goto dY
	}
	aZ = az
	fr = c0
	fs = c0
dZ:
	lY = m.G1
	if lY == 2 {
		goto d0
	}
	ft = c0
d1:
	ma = m.G1
	if ma == 0 {
		goto d2
	}
	bY = fr
	bZ = fs
d3:
	mc = m.G1
	fv = 0
	if base.B2i32(mc == fv)|base.B2i32(ft == fv) != 0 {
		goto d4
	}
	am = bY
d5:
	mf = m.G1
	if mf == 0 {
		goto d6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mq = m.G1
	if mq == 1 {
		i = az
		j = O
		k = bV
		l = bW
		n = bX
		o = u
		p = W
		q = cZ
		r = X
		s = Y
		t = 20
		goto a
	}
	fA = fz
	goto bJ
dY:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 12
	lU = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	lW = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	aZ = lV
	fr = lW
	fs = lX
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
	c4 = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = bZ
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + 12
	fz = 0
	goto s
d0:
	lZ = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ft = l9
	goto d1
d2:
	fu = aZ >> 31
	mb = *(*int32)(unsafe.Add(a, _consts[28]))
	bY = mb
	bZ = fu ^ aZ - fu
	goto d3
d4:
	c2 = 1
	m.StepsLeft = b - 1
	md = Fn3147(m, bY, c2, c2)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == c2 {
		goto d7
	}
	am = md
	goto d5
d6:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c3&16384 != 0 {
		goto d8
	}
	mg = *(*int32)(unsafe.Add(a, uint32(am+16)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = bZ
	fx = c3
	fy = 1
d9:
	*(*int32)(unsafe.Add(a, uint32(am+12))) = fy
	if aZ < 0 {
		goto ea
	}
eb:
	fz = am
	goto s
d8:
	fw = c3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(am))) = fw
	fx = fw
	fy = bZ
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(am))) = fx & -8193
	goto eb
bK:
	m.G0 = aa + 16
	m.StepsLeft = b
	return y
bM:
	mt = *(*int32)(unsafe.Add(a, _consts[29]))
	c5 = mt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn3887(m, c5, 16797558, 0)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		i = c5
		j = fC
		k = fD
		l = fE
		n = fF
		o = fG
		p = fH
		q = fI
		r = fJ
		s = fK
		t = 21
		goto a
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1580(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bF, bG, bH, bI, bJ, A, bK, bL, bM, bN, bO, bP, d, aO, aP int32
	var aQ, s, x, bQ, bR, bS, bT, bU, bV, bW, e, bX, bY, aR, S, H int32
	var b, bZ, b0, T, b1, aS, b2, b3, t, b4, b5, aT, b6, aU, b7, I int32
	var r, b8, aV, b9, aW, ca, cb, cc, cd, ce, U, cf, cg, V, ch, ci int32
	var cj, az, ck, cl, aX, cm, cn, aY, aZ, a0, a1, aA, co, cp, W, cq int32
	var cr, B, C, y, cs, a2, aB, X, ct, a3, D, a4, a5, a6, cu, cv int32
	var cw, cx, w, k, Y, u, cy, cz, cA, Z, cB, cC, cD, a7, cE, a8 int32
	var a9, ba, aa, cF, cG, cH, aC, cI, cJ, ab, cK, cL, ac, cM, cN, cO int32
	var aD, cP, cQ, cR, cS, cT, bb, bc, bd, aE, cU, cV, ad, cW, cX, J int32
	var K, cY, be, bf, aF, l, p, cZ, c0, ae, c1, c2, c3, af, ag, c4 int32
	var c5, c6, bg, ah, n, c7, c8, c9, bh, da, bi, db, L, dc, bj, dd int32
	var de, df, dg, dh, ai, di, dj, aj, dk, dl, dm, aG, dn, do, dp, dq int32
	var dr, bk, bl, bm, ds, dt, ak, du, dv, N, dw, q, dx, dy, dz, bn int32
	var dA, bo, dB, O, v, dC, bp, dD, dE, dF, dG, dH, al, dI, dJ, am int32
	var dK, dL, dM, aH, dN, dO, dP, dQ, dR, bq, br, bs, dS, dT, an, dU int32
	var dV, E, F, dW, dX, dY, ao, ap, dZ, d0, d1, bt, aq, o, d2, d3 int32
	var d4, bu, d5, bv, d6, P, d7, bw, d8, d9, ea, eb, ec, ar, ed, ee int32
	var as, ef, eg, eh, aI, ei, ej, ek, el, em, bx, by, bz, en, eo, at int32
	var ep, eq, Q, er, aJ, au, aK, aL, es, et, eu, ev, ew, av, R, aw int32
	var ex, bA, ey, ez, eA, eB, eC, ax, eD, eE, ay, eF, eG, eH, aM, eI int32
	var eJ, eK, eL, eM, bB, bC, bD, bE, eN, eO, aN, eP, eQ, f, g, h int32
	var i, j, eR, eS, eT, eU, eV, eW, G, eX, eY, eZ int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cl, cm, cQ, cS, do, dq, dO, dQ, ej, el, eJ, eL
	z = 0
	bF = m.G1
	if bF == 2 {
		goto j
	}
	d = l0
	aO = z
	aP = z
	aQ = z
	s = z
	x = z
k:
	bQ = m.G1
	if bQ == 2 {
		goto l
	}
	e = z
m:
	bX = m.G1
	if bX == 0 {
		goto n
	}
	S = aO
	H = aP
	b = aQ
o:
	bZ = m.G1
	if bZ == 0 {
		goto p
	}
	T = S
q:
	b1 = m.G1
	aS = 0
	if base.B2i32(b1 == aS)|base.B2i32(e == aS) != 0 {
		goto r
	}
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	I = T
	r = H
u:
	b8 = m.G1
	if I != 0 {
		goto v
	}
	aV = 1
w:
	if aV != 0 {
		goto x
	}
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	U = I
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	V = U
C:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	az = V
E:
	ck = m.G1
	if ck == 0 {
		goto F
	}
	aZ = az
	a0 = s
G:
	a1 = aZ
	aA = a0
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	W = a1
J:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	B = W
	C = r
	y = aA
b:
	cs = m.G1
	if cs == 0 {
		goto M
	}
	aB = B
	X = C
N:
	ct = m.G1
	if X != 0 {
		goto O
	}
	a3 = 1
P:
	if a3 != 0 {
		goto Q
	}
	bf = aB
	aF = X
	l = y
	p = x
R:
	cZ = m.G1
	if cZ == 0 {
		goto S
	}
	ae = bf
T:
	c1 = m.G1
	if c1 == 0 {
		goto U
	}
	af = ae
	ag = aF
V:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	c6 = m.G1
	if c6 == 0 {
		goto Y
	}
	ah = af
	n = ag
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	L = ah
ab:
	dc = m.G1
	if L != 0 {
		goto ac
	}
	bj = 1
ad:
	if bj != 0 {
		goto ae
	}
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	ai = L
ah:
	di = m.G1
	if di == 0 {
		goto ai
	}
	aj = ai
aj:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
	aG = aj
al:
	dn = m.G1
	if dn == 0 {
		goto am
	}
	bl = aG
an:
	bm = bl
ao:
	ds = m.G1
	if ds == 0 {
		goto ap
	}
	ak = bm
aq:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 11) != 0 {
		goto ar
	}
as:
	N = ak
d:
	dw = m.G1
	if dw == 0 {
		goto at
	}
	O = N
	v = n
au:
	dC = m.G1
	if O != 0 {
		goto av
	}
	bp = 1
aw:
	if bp != 0 {
		goto ax
	}
ay:
	dG = m.G1
	if dG == 0 {
		goto az
	}
	al = O
aA:
	dI = m.G1
	if dI == 0 {
		goto aB
	}
	am = al
aC:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 13) != 0 {
		goto aD
	}
	aH = am
aE:
	dN = m.G1
	if dN == 0 {
		goto aF
	}
	br = aH
aG:
	bs = br
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	an = bs
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
aL:
	E = an
	F = v
c:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
	ao = E
	ap = F
aN:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 15) != 0 {
		goto aO
	}
aP:
	d1 = m.G1
	if d1 == 0 {
		goto aQ
	}
	aq = ao
	o = ap
aR:
	d2 = m.G1
	if d2 == 0 {
		goto aS
	}
	P = aq
aT:
	d7 = m.G1
	if P != 0 {
		goto aU
	}
	bw = 1
aV:
	if bw != 0 {
		goto aW
	}
aX:
	eb = m.G1
	if eb == 0 {
		goto aY
	}
	ar = P
aZ:
	ed = m.G1
	if ed == 0 {
		goto a0
	}
	as = ar
a1:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 17) != 0 {
		goto a2
	}
	aI = as
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	by = aI
a5:
	bz = by
a6:
	en = m.G1
	if en == 0 {
		goto a7
	}
	at = bz
a8:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 18) != 0 {
		goto a9
	}
ba:
	Q = at
e:
	er = m.G1
	if er == 0 {
		goto bb
	}
	av = Q
	R = o
	aw = p
bc:
	ex = m.G1
	if av != 0 {
		goto bd
	}
	bA = 1
be:
	if bA != 0 {
		goto bf
	}
bg:
	eB = m.G1
	if eB == 0 {
		goto bh
	}
	ax = av
bi:
	eD = m.G1
	if eD == 0 {
		goto bj
	}
	ay = ax
bk:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 20) != 0 {
		goto bl
	}
	aM = R
bm:
	eI = m.G1
	if eI == 0 {
		goto bn
	}
	bC = ay
bo:
	bD = bC
	bE = aM
bp:
	eN = m.G1
	if eN == 0 {
		goto bq
	}
	aN = bD
br:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 21) != 0 {
		goto bs
	}
g:
	m.StepsLeft = c
	return
j:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bK
	aO = bP
	aP = bL
	aQ = bM
	s = bN
	x = bO
	goto k
a:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = j
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = i
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = c
	return
l:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	e = bW
	goto m
n:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+116))
	S = base.B2i32(aR == 0)
	H = aR
	b = bY
	goto o
p:
	if S != 0 {
		B = S
		C = H
		y = s
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+146)))
	T = b0 * 5
	goto q
r:
	m.StepsLeft = c - 1
	Fn1585(m, H, T)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		f = T
		g = H
		h = s
		i = x
		j = 0
		goto a
	}
	goto s
t:
	t = *(*int32)(unsafe.Add(a, uint32(d)+116))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(b4) <= uint32(t) {
		goto bt
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(b5) <= uint32(t) {
		goto bu
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(t) < uint32(b6)) {
		aU = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(t))) = aU
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = t
		B = aU
		C = t
		y = s
		goto b
	}
bt:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	I = base.B2i32(b7 == 0)
	r = t
	goto u
bu:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = t
	B = aT
	C = t
	y = s
	goto b
v:
	aV = b8
	goto w
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto bv
	}
bw:
	cb = m.G1
	if cb == 0 {
		B = I
		C = r
		y = s
		goto b
	}
	goto y
bv:
	m.StepsLeft = c - 1
	Fn1582(m, b, r)
	a = m.M
	c = m.StepsLeft
	aW = 1
	ca = m.G1
	if ca == aW {
		f = I
		g = r
		h = s
		i = x
		j = aW
		goto a
	}
	goto bw
z:
	cd = base.B2i32(r == 0)
	if r == 0 {
		B = cd
		C = r
		y = s
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, _consts[30]))
	U = base.B2i32(ce == 0)
	goto A
B:
	if U != 0 {
		a1 = U
		aA = s
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	V = cg
	goto C
D:
	m.StepsLeft = c - 1
	ci = m.T0[V].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = V
		g = r
		h = s
		i = x
		j = 2
		goto a
	}
	az = ci
	goto E
F:
	cl = 18703064
	aX = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = aX - az
	cm = 18703100
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	aY = cn - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = aY
	aZ = aY
	a0 = aX
	goto G
I:
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	W = cp
	goto J
K:
	m.StepsLeft = c - 1
	m.T0[W].(func(*base.Module, int32))(m, r)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = W
		g = r
		h = aA
		i = x
		j = 3
		goto a
	}
	goto L
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+228))
	aB = a2
	X = base.B2i32(a2 == 0)
	goto N
O:
	a3 = ct
	goto P
Q:
	D = aB
	a4 = X
	a5 = y
	a6 = x
bx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cu = m.G1
	if cu == 0 {
		goto by
	}
	w = D
	k = a4
	Y = a5
	u = a6
bz:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto bA
	}
bB:
	cA = m.G1
	if cA != 0 {
		goto bC
	}
	Z = base.B2i32(b == 0)
bD:
	cB = m.G1
	if cB == 0 {
		goto bE
	}
	aa = Z
bF:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 5) != 0 {
		goto bG
	}
bH:
	cH = m.G1
	if cH == 0 {
		J = aa
		K = u
		goto f
	}
	aC = aa
h:
	cI = m.G1
	if cI == 0 {
		goto bI
	}
	ab = aC
bJ:
	cK = m.G1
	if cK == 0 {
		goto bK
	}
	ac = ab
bL:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 6) != 0 {
		goto bM
	}
	aD = u
bN:
	cP = m.G1
	if cP == 0 {
		goto bO
	}
	bc = ac
bP:
	bd = bc
	aE = aD
bQ:
	cU = m.G1
	if cU == 0 {
		goto bR
	}
	ad = bd
bS:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 7) != 0 {
		goto bT
	}
bU:
	J = ad
	K = aE
f:
	cY = m.G1
	if w != 0 {
		goto bV
	}
	be = 1
bW:
	if be == 0 {
		D = w
		a4 = k
		a5 = J
		a6 = K
		goto bx
	}
	bf = w
	aF = k
	l = J
	p = K
	goto R
by:
	cv = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	w = cv
	k = D
	Y = cw
	u = cx
	goto bz
bA:
	m.StepsLeft = c - 1
	Fn1586(m, b, u, Y)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		f = w
		g = k
		h = Y
		i = u
		j = 4
		goto a
	}
	goto bB
bC:
	Z = Y
	goto bD
bE:
	if Z != 0 {
		aC = Z
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(cC) <= uint32(k) {
		goto bX
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(cD) <= uint32(k) {
		goto bY
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(k) < uint32(cE)) {
		a8 = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(k))) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = k
		J = a8
		K = u
		goto f
	}
bX:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		aC = ba
		goto h
	}
	aa = ba
	goto bF
bY:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = k
	J = a7
	K = u
	goto f
bG:
	m.StepsLeft = c - 1
	Fn1582(m, b, k)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		f = w
		g = k
		h = aa
		i = u
		j = 5
		goto a
	}
	goto bH
bI:
	cJ = *(*int32)(unsafe.Add(a, _consts[30]))
	ab = base.B2i32(cJ == 0)
	goto bJ
bK:
	if ab != 0 {
		bd = ab
		aE = u
		goto bQ
	}
	cL = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = cL
	goto bL
bM:
	m.StepsLeft = c - 1
	cN = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = w
		g = k
		h = ac
		i = u
		j = 6
		goto a
	}
	aD = cN
	goto bN
bO:
	cQ = 18703064
	cR = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cR - aD
	cS = 18703100
	cT = *(*int32)(unsafe.Add(a, _consts[33]))
	bb = cT - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bb
	bc = bb
	goto bP
bR:
	cV = *(*int32)(unsafe.Add(a, _consts[34]))
	ad = cV
	goto bS
bT:
	m.StepsLeft = c - 1
	m.T0[ad].(func(*base.Module, int32))(m, k)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = w
		g = k
		h = ad
		i = aE
		j = 7
		goto a
	}
	goto bU
bV:
	be = cY
	goto bW
S:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	ae = base.B2i32(c0 == 0)
	goto T
U:
	if ae != 0 {
		E = ae
		F = aF
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	af = c3
	ag = c2
	goto V
W:
	m.StepsLeft = c - 1
	Fn1585(m, ag, af)
	a = m.M
	c = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		f = af
		g = ag
		h = l
		i = p
		j = 8
		goto a
	}
	goto X
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ah = base.B2i32(bg == 0)
	n = bg
	goto Z
aa:
	if ah != 0 {
		N = ah
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(c8) <= uint32(n) {
		goto bZ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(c9) <= uint32(n) {
		goto b0
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(n) < uint32(da)) {
		bi = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(n))) = bi
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = n
		N = bi
		goto d
	}
bZ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+552))
	L = base.B2i32(db == 0)
	goto ab
b0:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = n
	N = bh
	goto d
ac:
	bj = dc
	goto ad
ae:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 9) != 0 {
		goto b1
	}
b2:
	df = m.G1
	if df == 0 {
		N = L
		goto d
	}
	goto af
b1:
	m.StepsLeft = c - 1
	Fn1582(m, b, n)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		f = L
		g = n
		h = l
		i = p
		j = 9
		goto a
	}
	goto b2
ag:
	dh = *(*int32)(unsafe.Add(a, _consts[30]))
	ai = base.B2i32(dh == 0)
	goto ah
ai:
	if ai != 0 {
		bm = ai
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = dj
	goto aj
ak:
	m.StepsLeft = c - 1
	dl = m.T0[aj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = aj
		g = n
		h = l
		i = p
		j = 10
		goto a
	}
	aG = dl
	goto al
am:
	do = 18703064
	dp = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = dp - aG
	dq = 18703100
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	bk = dr - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bk
	bl = bk
	goto an
ap:
	dt = *(*int32)(unsafe.Add(a, _consts[34]))
	ak = dt
	goto aq
ar:
	m.StepsLeft = c - 1
	m.T0[ak].(func(*base.Module, int32))(m, n)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = ak
		g = n
		h = l
		i = p
		j = 11
		goto a
	}
	goto as
at:
	q = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dx = base.B2i32(q == 0)
	if q == 0 {
		E = dx
		F = q
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(dy) <= uint32(q) {
		goto b3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(dz) <= uint32(q) {
		goto b4
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(q) < uint32(dA)) {
		bo = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(q))) = bo
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = q
		E = bo
		F = q
		goto c
	}
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+552))
	O = base.B2i32(dB == 0)
	v = q
	goto au
b4:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = q
	E = bn
	F = q
	goto c
av:
	bp = dC
	goto aw
ax:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 12) != 0 {
		goto b5
	}
b6:
	dF = m.G1
	if dF == 0 {
		E = O
		F = v
		goto c
	}
	goto ay
b5:
	m.StepsLeft = c - 1
	Fn1582(m, b, v)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		f = O
		g = v
		h = l
		i = p
		j = 12
		goto a
	}
	goto b6
az:
	dH = *(*int32)(unsafe.Add(a, _consts[30]))
	al = base.B2i32(dH == 0)
	goto aA
aB:
	if al != 0 {
		bs = al
		goto aH
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[31]))
	am = dJ
	goto aC
aD:
	m.StepsLeft = c - 1
	dL = m.T0[am].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		f = am
		g = v
		h = l
		i = p
		j = 13
		goto a
	}
	aH = dL
	goto aE
aF:
	dO = 18703064
	dP = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = dP - aH
	dQ = 18703100
	dR = *(*int32)(unsafe.Add(a, _consts[33]))
	bq = dR - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bq
	br = bq
	goto aG
aI:
	dT = *(*int32)(unsafe.Add(a, _consts[34]))
	an = dT
	goto aJ
aK:
	m.StepsLeft = c - 1
	m.T0[an].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = an
		g = v
		h = l
		i = p
		j = 14
		goto a
	}
	goto aL
aM:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+104))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ao = dY
	ap = dX
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn1586(m, b, ap, ao)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		f = ao
		g = ap
		h = l
		i = p
		j = 15
		goto a
	}
	goto aP
aQ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+200))
	aq = base.B2i32(bt == 0)
	o = bt
	goto aR
aS:
	if aq != 0 {
		Q = aq
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(d3) <= uint32(o) {
		goto b7
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(d4) <= uint32(o) {
		goto b8
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(o) < uint32(d5)) {
		bv = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(o))) = bv
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = o
		Q = bv
		goto e
	}
b7:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+552))
	P = base.B2i32(d6 == 0)
	goto aT
b8:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = o
	Q = bu
	goto e
aU:
	bw = d7
	goto aV
aW:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 16) != 0 {
		goto b9
	}
ca:
	ea = m.G1
	if ea == 0 {
		Q = P
		goto e
	}
	goto aX
b9:
	m.StepsLeft = c - 1
	Fn1582(m, b, o)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = P
		g = o
		h = l
		i = p
		j = 16
		goto a
	}
	goto ca
aY:
	ec = *(*int32)(unsafe.Add(a, _consts[30]))
	ar = base.B2i32(ec == 0)
	goto aZ
a0:
	if ar != 0 {
		bz = ar
		goto a6
	}
	ee = *(*int32)(unsafe.Add(a, _consts[31]))
	as = ee
	goto a1
a2:
	m.StepsLeft = c - 1
	eg = m.T0[as].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		f = as
		g = o
		h = l
		i = p
		j = 17
		goto a
	}
	aI = eg
	goto a3
a4:
	ej = 18703064
	ek = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ek - aI
	el = 18703100
	em = *(*int32)(unsafe.Add(a, _consts[33]))
	bx = em - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bx
	by = bx
	goto a5
a7:
	eo = *(*int32)(unsafe.Add(a, _consts[34]))
	at = eo
	goto a8
a9:
	m.StepsLeft = c - 1
	m.T0[at].(func(*base.Module, int32))(m, o)
	a = m.M
	c = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		f = at
		g = o
		h = l
		i = p
		j = 18
		goto a
	}
	goto ba
bb:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if aJ != 0 {
		aL = p
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = aK
	if aK == 0 {
		aL = au
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = au
	aL = au
i:
	es = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(es) <= uint32(d) {
		goto cb
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(et) <= uint32(d) {
		goto cc
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(ev)) {
		ew = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ew
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		m.StepsLeft = c
		return
	}
cb:
	av = base.B2i32(aJ == 0)
	R = aJ
	aw = aL
	goto bc
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
bd:
	bA = ex
	goto be
bf:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 19) != 0 {
		goto cd
	}
ce:
	eA = m.G1
	if eA == 0 {
		goto cf
	}
	goto bg
cd:
	m.StepsLeft = c - 1
	Fn1582(m, b, d)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		f = av
		g = R
		h = l
		i = aw
		j = 19
		goto a
	}
	goto ce
cf:
	m.StepsLeft = c
	return
bh:
	eC = *(*int32)(unsafe.Add(a, _consts[30]))
	ax = base.B2i32(eC == 0)
	goto bi
bj:
	if ax != 0 {
		bD = ax
		bE = R
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, _consts[31]))
	ay = eE
	goto bk
bl:
	m.StepsLeft = c - 1
	eG = m.T0[ay].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = ay
		g = R
		h = l
		i = aw
		j = 20
		goto a
	}
	aM = eG
	goto bm
bn:
	eJ = 18703064
	eK = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eK - aM
	eL = 18703100
	eM = *(*int32)(unsafe.Add(a, _consts[33]))
	bB = eM - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bB
	bC = bB
	goto bo
bq:
	eO = *(*int32)(unsafe.Add(a, _consts[34]))
	aN = eO
	goto br
bs:
	m.StepsLeft = c - 1
	m.T0[aN].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = aN
		g = bE
		h = l
		i = aw
		j = 21
		goto a
	}
	goto g
	goto g
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a0, a1, l, dj, H, I, J, a2, dk, dl, a3, a4, n, K, a5, dm int32
	var dn, do, L, h, i, a6, a7, N, a8, a9, O, P, ba, dp, dq, bb int32
	var bc, bd, be, bf, bg, bh, o, dr, ds, Q, R, S, bi, dt, du, bj int32
	var bk, T, bl, j, bm, bn, U, bo, bp, V, W, bq, dv, dw, br, bs int32
	var bt, bu, bv, bw, bx, p, dx, dy, X, Y, Z, by, dz, dA, bz, bA int32
	var aa, bB, bC, ab, q, bD, bE, bF, ac, bG, bH, ad, bI, dB, dC, bJ int32
	var bK, bL, bM, bN, bO, bP, r, dD, dE, ae, af, ag, bQ, dF, dG, bR int32
	var bS, ah, bT, bU, ai, aj, s, bV, bW, bX, dH, dI, t, bY, bZ, dJ int32
	var dK, ak, u, al, b0, dL, dM, v, am, b1, dN, an, b2, b3, ao, b4 int32
	var b5, b6, ap, b7, dO, dP, b8, b9, ca, cb, cc, cd, w, dQ, dR, aq int32
	var ar, as, ce, dS, dT, dU, cf, cg, dV, ch, dW, dX, dY, at, ci, cj int32
	var au, ck, cl, cm, av, cn, dZ, d0, co, cp, cq, cr, cs, ct, x, d1 int32
	var d2, aw, ax, ay, cu, d3, d4, d5, cv, cw, d6, cx, az, aA, k, cy int32
	var cz, aB, cA, cB, cC, aC, aD, cD, d7, d8, cE, cF, cG, cH, cI, cJ int32
	var cK, y, d9, ea, aE, aF, aG, cL, eb, ec, cM, cN, aH, cO, cP, aI int32
	var aJ, aK, aL, aM, aN, aO, f, g, ed, c, d, ee, ef, z, aP, cQ int32
	var eg, eh, ei, aQ, cR, cS, aR, cT, cU, cV, aS, cW, ej, ek, cX, cY int32
	var cZ, c0, c1, c2, A, el, em, aT, aU, aV, c3, en, eo, ep, c4, c5 int32
	var eq, c6, e, B, aW, c7, er, es, C, aX, c8, et, eu, D, aY, c9 int32
	var ev, ew, E, da, ex, ey, db, dc, dd, de, df, dg, F, ez, eA, G int32
	var aZ, dh, eB, eC, eD, di, eE int32
	if l2 != 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(L)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto A
	}
	a6 = 0
	a7 = i
	N = l1 + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = (a6 + a7&223) * -1640531535
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a9 != 0 {
		a6 = a8
		a7 = a9
		N = N + 1
		goto B
	}
	O = a8
C:
	P = h + 8
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ba != 0 {
		goto D
	}
	bc = h + 12
	bd = h + 16
E:
	be = 18703460
	bf = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bf == 0 {
		T = be
		goto d
	}
	bg = bd
	bh = bf
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if O != dr {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Q = l1
	R = ds
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if S == bi {
		goto H
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[35]))))
	if dt != du {
		goto i
	}
I:
	bj = 1
	Q = Q + bj
	R = R + bj
	goto G
J:
	B = 7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))))
	if aW == c7 {
		goto L
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[35]))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[35]))))
	if er == es {
		goto j
	}
	C = 7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))))
	if aX == c8 {
		goto N
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[35]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[35]))))
	if et == eu {
		goto k
	}
	D = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[38]))))
	if aY == c9 {
		goto P
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[35]))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[35]))))
	if ev == ew {
		goto l
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return e
m:
	k = *(*int32)(unsafe.Add(a, uint32(aA+az<<4)+12))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cy == 0 {
		goto Q
	}
	cz = 0
	aB = l1 + 1
	cA = cy
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = (cz + cA&223) * -1640531535
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cC != 0 {
		cz = cB
		aB = aB + 1
		cA = cC
		goto R
	}
	aC = cB
S:
	aD = k + 8
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cD != 0 {
		goto T
	}
	cF = k + 12
	cG = k + 16
U:
	cH = 18703460
	cI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cI == 0 {
		aH = cH
		goto e
	}
	cJ = cI
	cK = cG
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(cK)))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aC != d9 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aE = l1
	aF = ea
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aG == cL {
		goto X
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[35]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[35]))))
	if eb != ec {
		goto n
	}
Y:
	cM = 1
	aE = aE + cM
	aF = aF + cM
	goto W
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < a0 {
		goto Z
	}
aa:
	n = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))))
	if K == a5 {
		goto ac
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[35]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[35]))))
	if dm == dn {
		goto o
	}
	m.StepsLeft = b
	return 0
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a1+l<<4)))
	H = l2
	I = dj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == a2 {
		goto af
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[35]))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[35]))))
	if dk != dl {
		goto ag
	}
ah:
	a3 = 1
	H = H + a3
	I = I + a3
	goto ae
ag:
	a4 = l + 1
	if a4 != a0 {
		l = a4
		goto ad
	}
	goto aa
af:
	if J != 0 {
		goto ah
	}
	az = l
	aA = a1
	goto m
o:
	n = n + 1
	goto ab
ai:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 0
	aA = do
	goto m
ac:
	if K == 0 {
		goto ai
	}
	goto o
A:
	O = 0
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	dq = base.I32_rem_u_s(O, dp)
	bb = ba + dq<<3
	bc = bb
	bd = bb + 4
	goto E
d:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bl != 0 {
		e = bl
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if i == 0 {
		goto aj
	}
	bm = 0
	bn = i
	U = l1 + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = (bm + bn&223) * -1640531535
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bp != 0 {
		bm = bo
		bn = bp
		U = U + 1
		goto ak
	}
	V = bo
al:
	W = j + 8
	bq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bq != 0 {
		goto am
	}
	bs = j + 12
	bt = j + 16
an:
	bu = 18703460
	bv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bv == 0 {
		aa = bu
		goto f
	}
	bw = bt
	bx = bv
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != dx {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = l1
	Y = dy
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Z == by {
		goto aq
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[35]))))
	if dz != dA {
		goto p
	}
ar:
	bz = 1
	X = X + bz
	Y = Y + bz
	goto ap
as:
	T = be
	goto d
i:
	bk = bh - 1
	if bk != 0 {
		bg = o
		bh = bk
		goto F
	}
	goto as
H:
	if S != 0 {
		goto I
	}
	T = o
	goto d
aj:
	V = 0
	goto al
am:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	dw = base.I32_rem_u_s(V, dv)
	br = bq + dw<<3
	bs = br
	bt = br + 4
	goto an
f:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bB != 0 {
		e = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= bC {
		goto at
	}
au:
	ai = 0
	if l1 == ai {
		goto av
	}
	aj = l1
	s = 16910456
	bV = 8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bW == 0 {
		goto ax
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[35]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[35]))))
	if bX != dI {
		bZ = bX
		goto q
	}
	t = 1
	bY = bV - t
	if uint32(t) < uint32(bY) {
		aj = aj + t
		s = s + t
		bV = bY
		goto aw
	}
	ak = 0
r:
	if ak != 0 {
		e = ai
		goto a
	}
	u = 7
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))))
	if al == b0 {
		goto az
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[35]))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[35]))))
	if dL == dM {
		goto s
	}
	v = 7
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[36]))))
	if am == b1 {
		goto aB
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[35]))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[35]))))
	if dW != dX {
		e = ai
		goto a
	}
aC:
	v = v + 1
	goto aA
aD:
	aa = bu
	goto f
p:
	bA = bx - 1
	if bA != 0 {
		bw = p
		bx = bA
		goto ao
	}
	goto aD
aq:
	if Z != 0 {
		goto ar
	}
	aa = p
	goto f
at:
	ab = 2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(L+ab<<4)+12))
	bD = 0
	if i != 0 {
		goto aF
	}
	ad = bD
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bI != 0 {
		goto aH
	}
	bK = q + 12
	bL = q + 16
aI:
	bM = 18703460
	bN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bN == 0 {
		ah = bM
		goto g
	}
	bO = bL
	bP = bN
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(bO)))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ad != dD {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = l1
	af = dE
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if ag == bQ {
		goto aL
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[35]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35]))))
	if dF != dG {
		goto t
	}
aM:
	bR = 1
	ae = ae + bR
	af = af + bR
	goto aK
aF:
	bE = bD
	bF = i
	ac = l1 + 1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = (bE + bF&223) * -1640531535
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bH != 0 {
		bE = bG
		bF = bH
		ac = ac + 1
		goto aN
	}
	ad = bG
	goto aG
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dC = base.I32_rem_u_s(ad, dB)
	bJ = bI + dC<<3
	bK = bJ
	bL = bJ + 4
	goto aI
g:
	bT = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if bT != 0 {
		e = bT
		goto a
	}
	bU = ab + 1
	if bU != bC {
		ab = bU
		goto aE
	}
	goto au
aO:
	ah = bM
	goto g
t:
	bS = bP - 1
	if bS != 0 {
		bO = r
		bP = bS
		goto aJ
	}
	goto aO
aL:
	if ag != 0 {
		goto aM
	}
	ah = r
	goto g
av:
	ak = -1
	goto r
q:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[35]))))
	ak = bZ - dK
	goto r
ax:
	bZ = 0
	goto q
s:
	u = u + 1
	goto ay
aP:
	dY = 16825689
	at = 0
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if ci == at {
		goto aQ
	}
	cj = ci
	au = 16825690
	ck = at
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = (ck + cj&223) * -1640531535
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cm != 0 {
		cj = cm
		au = au + 1
		ck = cl
		goto aR
	}
	av = cl
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if cn != 0 {
		goto aT
	}
	cp = j + 12
	cq = j + 16
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cr != 0 {
		goto aV
	}
aW:
	d6 = *(*int32)(unsafe.Add(a, _consts[40]))
	cx = d6
aX:
	m.StepsLeft = b
	return cx
az:
	if al == 0 {
		goto aP
	}
	goto s
aB:
	if am != 0 {
		goto aC
	}
	dN = 16825670
	an = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if b2 == an {
		goto aY
	}
	b3 = b2
	ao = 16825671
	b4 = an
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = (b4 + b3&223) * -1640531535
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if b6 != 0 {
		b3 = b6
		ao = ao + 1
		b4 = b5
		goto aZ
	}
	ap = b5
a0:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b7 != 0 {
		goto a1
	}
	b9 = h + 12
	ca = h + 16
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(b9)))
	if cb != 0 {
		goto a3
	}
a4:
	dV = *(*int32)(unsafe.Add(a, _consts[40]))
	ch = dV
a5:
	m.StepsLeft = b
	return ch
aY:
	ap = an
	goto a0
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	dP = base.I32_rem_u_s(ap, dO)
	b8 = b7 + dP<<3
	b9 = b8
	ca = b8 + 4
	goto a2
a3:
	cc = ca
	cd = cb
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(cc)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ap != dQ {
		goto u
	}
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = dR
	ar = dN
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as == ce {
		goto a8
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[35]))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[35]))))
	if dT != dU {
		goto u
	}
a9:
	cf = 1
	aq = aq + cf
	ar = ar + cf
	goto a7
u:
	cg = cd - 1
	if cg != 0 {
		cc = w
		cd = cg
		goto a6
	}
	goto a4
a8:
	if as != 0 {
		goto a9
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = dS
	goto a5
aQ:
	av = at
	goto aS
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	d0 = base.I32_rem_u_s(av, dZ)
	co = cn + d0<<3
	cp = co
	cq = co + 4
	goto aU
aV:
	cs = cq
	ct = cr
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(cs)))
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if av != d1 {
		goto v
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aw = d2
	ax = dY
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == cu {
		goto bc
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[35]))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[35]))))
	if d4 != d5 {
		goto v
	}
bd:
	cv = 1
	aw = aw + cv
	ax = ax + cv
	goto bb
v:
	cw = ct - 1
	if cw != 0 {
		cs = x
		ct = cw
		goto ba
	}
	goto aW
bc:
	if ay != 0 {
		goto bd
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cx = d3
	goto aX
Q:
	aC = 0
	goto S
T:
	d7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	d8 = base.I32_rem_u_s(aC, d7)
	cE = cD + d8<<3
	cF = cE
	cG = cE + 4
	goto U
e:
	cO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cO != 0 {
		e = cO
		goto a
	}
	cP = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == cP {
		goto be
	}
	if aI&223 != 83 {
		goto bf
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aJ == 0 {
		goto bg
	}
	if aJ&223 != 81 {
		goto bh
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aK == 0 {
		goto bi
	}
	if aK&223 != 76 {
		goto bj
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aL == 0 {
		goto bk
	}
	if aL&223 != 73 {
		goto bl
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aM == 0 {
		goto bm
	}
	if aM&223 != 84 {
		goto bn
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aN == 0 {
		goto bo
	}
	if aN&223 != 69 {
		goto bp
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aO == 0 {
		goto bq
	}
	if aO == 95 {
		goto br
	}
	f = aO + 17921408
	g = 16910462
c:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = g
	d = ed
b:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[35]))))
	if d != ef {
		e = cP
		goto a
	}
br:
	if az == 1 {
		goto J
	}
	z = 7
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))))
	if aP == cQ {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[35]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[35]))))
	if eg == eh {
		goto w
	}
	m.StepsLeft = b
	return 0
bu:
	aH = cH
	goto e
n:
	cN = cJ - 1
	if cN != 0 {
		cJ = cN
		cK = y
		goto V
	}
	goto bu
X:
	if aG != 0 {
		goto Y
	}
	aH = y
	goto e
be:
	c = 16910456
	d = 0
	goto b
bf:
	f = aI + 17921408
	g = 16910456
	goto c
bg:
	c = 16910457
	d = 0
	goto b
bh:
	f = aJ + 17921408
	g = 16910457
	goto c
bi:
	c = 16910458
	d = 0
	goto b
bj:
	f = aK + 17921408
	g = 16910458
	goto c
bk:
	c = 16910459
	d = 0
	goto b
bl:
	f = aL + 17921408
	g = 16910459
	goto c
bm:
	c = 16910460
	d = 0
	goto b
bn:
	f = aM + 17921408
	g = 16910460
	goto c
bo:
	c = 16910461
	d = 0
	goto b
bp:
	f = aN + 17921408
	g = 16910461
	goto c
bq:
	c = 16910462
	d = 0
	goto b
w:
	z = z + 1
	goto bs
bv:
	ei = 16825689
	aQ = 0
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cR == aQ {
		goto bw
	}
	cS = cR
	aR = 16825690
	cT = aQ
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = (cT + cS&223) * -1640531535
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if cV != 0 {
		cS = cV
		aR = aR + 1
		cT = cU
		goto bx
	}
	aS = cU
by:
	cW = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cW != 0 {
		goto bz
	}
	cY = k + 12
	cZ = k + 16
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if c0 != 0 {
		goto bB
	}
bC:
	eq = *(*int32)(unsafe.Add(a, _consts[40]))
	c6 = eq
bD:
	e = c6
	goto a
bt:
	if aP == 0 {
		goto bv
	}
	goto w
bw:
	aS = aQ
	goto by
bz:
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	ek = base.I32_rem_u_s(aS, ej)
	cX = cW + ek<<3
	cY = cX
	cZ = cX + 4
	goto bA
bB:
	c1 = cZ
	c2 = c0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c1)))
	el = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aS != el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aT = em
	aU = ei
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV == c3 {
		goto bG
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[35]))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[35]))))
	if eo != ep {
		goto x
	}
bH:
	c4 = 1
	aT = aT + c4
	aU = aU + c4
	goto bF
x:
	c5 = c2 - 1
	if c5 != 0 {
		c1 = A
		c2 = c5
		goto bE
	}
	goto bC
bG:
	if aV != 0 {
		goto bH
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c6 = en
	goto bD
j:
	B = B + 1
	goto K
h:
	E = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	da = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if da != 0 {
		goto bI
	}
	dc = E + 12
	dd = E + 16
bJ:
	de = *(*int32)(unsafe.Add(a, uint32(dc)))
	if de != 0 {
		goto bK
	}
bL:
	eE = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b
	return eE
L:
	if aW == 0 {
		goto h
	}
	goto j
k:
	C = C + 1
	goto M
N:
	if aX == 0 {
		goto h
	}
	goto k
l:
	D = D + 1
	goto O
P:
	if aY == 0 {
		goto h
	}
	goto l
bI:
	ex = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ey = base.I32_rem_u_s(int32(1927239730), ex)
	db = da + ey<<3
	dc = db
	dd = db + 4
	goto bJ
bK:
	df = de
	dg = dd
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(dg)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ez != 1927239730 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+eA))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[41]))))
	if aZ == dh {
		goto bO
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35]))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[35]))))
	if eC != eD {
		goto y
	}
bP:
	G = G + 1
	goto bN
y:
	di = df - 1
	if di != 0 {
		df = di
		dg = F
		goto bM
	}
	goto bL
bO:
	if aZ != 0 {
		goto bP
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b
	return eB
}
func Fn2284(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c5, c6, c7, c8, c9, l, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, O, c, bv, bw, bx, by, bz, bA, K, h, dk, dl, dm, dn, do int32
	var dp, dq, n, dr, ds, bB, at, dt, du, dv, dw, Z, aa, o, d, e int32
	var i, dx, bC, dy, aX, aY, bD, dz, bE, bF, bG, bH, bI, j, dA, bJ int32
	var P, au, dB, bK, dC, ab, dD, bL, bM, dE, dF, av, dG, bN, aZ, bO int32
	var bP, D, bQ, bR, bS, bT, L, E, dH, a0, bU, dI, bV, bW, bX, dJ int32
	var aw, bY, dK, bZ, ac, b0, ax, ay, ad, b1, dL, dM, ae, dN, b2, dO int32
	var b3, dP, dQ, dR, b4, a1, b5, b6, dS, a2, b7, a3, a4, a5, dT, a6 int32
	var dU, b8, dV, dW, dX, dY, dZ, a7, F, a8, d0, d1, b9, ca, Q, G int32
	var cb, cc, d2, az, cd, aA, aB, d3, d4, d5, a9, d6, d7, aC, ce, d8 int32
	var ba, cf, aD, cg, ch, ci, cj, ck, cl, p, aE, N, t, d9, R, ea int32
	var eb, ec, ed, ee, cm, ef, cn, eg, af, aF, ag, eh, ei, ej, ek, el int32
	var em, ah, en, eo, ep, eq, S, co, cp, H, er, es, et, eu, ev, ew int32
	var ex, bb, ey, cq, ez, cr, u, ai, eA, eB, cs, eC, ct, eD, eE, bc int32
	var eF, q, eG, eH, eI, eJ, eK, eL, cu, eM, cv, aG, eN, aH, eO, cw int32
	var bd, eP, be, eQ, cx, cy, eR, eS, eT, eU, eV, eW, aj, eX, eY, eZ int32
	var bf, e0, v, e1, e2, e3, cz, cA, e4, cB, e5, e6, aI, f, I, aJ int32
	var aK, e7, e8, e9, ak, fa, cC, al, am, fb, fc, cD, cE, cF, aL, fd int32
	var bg, cG, fe, ff, fg, fh, aM, T, fi, fj, fk, aN, fl, fm, fn, cH int32
	var aO, aP, fo, fp, cI, bh, fq, fr, fs, cJ, bi, bj, ft, cK, cL, fu int32
	var cM, fv, cN, bk, cO, cP, cQ, U, V, an, ao, ap, aq, fw, aQ, ar int32
	var J, W, aR, as, fx, bl, bm, cR, bn, aS, fy, bo, fz, aT, aU, bp int32
	var bq, fA, aV, fB, fC, fD, cS, fE, cT, cU, cV, fF, cW, fG, fH, fI int32
	var fJ, br, aW, fK, fL, fM, fN, cX, cY, fO, cZ, c0, fP, r, fQ, c1 int32
	var k, fR, w, x, y, z, A, B, C, fS, fT, fU, fV, fW, fX, s int32
	var fY, fZ, f0 int32
	var f1, c2, bs, bt, c3, X, f2, bu, c4, Y int64
	g = 0
	c5 = m.G1
	if c5 == 2 {
		goto o
	}
	O = l0
	c = l1
	bv = g
	bw = g
	bx = g
	by = g
	bz = g
	bA = g
	K = g
	h = g
p:
	dk = m.G1
	if dk == 2 {
		goto q
	}
	n = g
r:
	dr = m.G1
	if dr == 0 {
		goto s
	}
	Z = bv
	aa = bw
	o = bx
	d = by
	e = bz
	i = bA
t:
	dx = m.G1
	if dx == 0 {
		goto u
	}
	bE = O
	bF = Z
	bG = aa
v:
	bH = bE
	bI = bF
	j = bG
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if dA == 0 {
		goto x
	}
	P = bH
	au = bI
y:
	dB = m.G1
	if dB == 0 {
		goto z
	}
	ab = au
A:
	dD = m.G1
	bL = 0
	if base.B2i32(dD == bL)|base.B2i32(n == bL) != 0 {
		goto B
	}
	av = P
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	bS = av
	bT = ab
E:
	L = bS
	E = bT
d:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	bU = j
G:
	dI = m.G1
	if dI == 0 {
		r = E
		goto b
	}
	bV = L
	bW = E
	bX = bU
H:
	dJ = m.G1
	if dJ == 0 {
		goto I
	}
	bZ = bV
	ac = bW
	b0 = bX
	ax = o
J:
	ay = bZ
	ad = b0
	b1 = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto L
	}
	ae = b1
M:
	dN = m.G1
	if ae != 0 {
		goto N
	}
	b2 = 1
O:
	if b2 != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	b5 = ay
	b6 = ad
S:
	dS = m.G1
	if dS == 0 {
		k = ac
		goto a
	}
	a2 = b5
	b7 = ac
	a3 = b6
	a4 = ax
	a5 = ae
T:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	a7 = a2
	F = b7
	a8 = a3
V:
	d0 = m.G1
	if d0 == 0 {
		goto W
	}
	b9 = a7
	ca = a8
X:
	Q = b9
	G = ca
	cb = a4
	cc = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto Z
	}
	aA = cb
	aB = cc
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 2) != 0 {
		goto ab
	}
	a9 = aA
ac:
	d6 = m.G1
	if d6 == 0 {
		goto ad
	}
	ci = Q
	cj = G
	ck = a9
	cl = aB
ae:
	p = ci
	aE = cj
	N = ck
	t = cl
f:
	d9 = m.G1
	if d9 != 0 {
		goto af
	}
	R = base.B2i32(p <= F)
ag:
	ea = m.G1
	if ea == 0 {
		goto ah
	}
ai:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(n == 3) != 0 {
		goto aj
	}
ak:
	ed = m.G1
	if ed == 0 {
		goto al
	}
am:
	ee = m.G1
	if ee == 0 {
		goto an
	}
	af = F
	aF = R
	ag = N
ao:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 4) != 0 {
		goto ap
	}
	v = p
aq:
	e1 = m.G1
	if e1 == 0 {
		goto ar
	}
	aI = af
	f = aF
	I = ag
	aJ = t
	aK = h
as:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(n == 5) != 0 {
		goto at
	}
	ak = aI
au:
	fa = m.G1
	if fa == 0 {
		goto av
	}
	al = aJ
	am = aK
aw:
	fb = m.G1
	if fb == 0 {
		goto ax
	}
	aL = ak
ay:
	fd = m.G1
	if fd == 0 {
		goto az
	}
	aM = aL
	T = I
aA:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(n == 6) != 0 {
		goto aB
	}
	aN = aM
aC:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	aO = aN
	aP = T
g:
	fo = m.G1
	if fo == 0 {
		goto aE
	}
aF:
	cI = aO
	bh = aP
aG:
	fq = m.G1
	if fq == 0 {
		goto aH
	}
	bi = cI
	bj = bh
l:
	ft = m.G1
	if ft == 0 {
		goto aI
	}
aJ:
	cK = bi
	cL = bj
aK:
	fu = m.G1
	if fu == 0 {
		goto aL
	}
	cQ = cK
aM:
	U = v
	V = cQ
	an = f
	ao = cL
	ap = al
	aq = am
e:
	fw = m.G1
	if fw == 0 {
		goto aN
	}
	aQ = U
	ar = V
	J = an
	W = ao
	aR = ap
	as = aq
h:
	fx = m.G1
	if fx == 0 {
		goto aO
	}
	aT = aQ
	aU = ar
	bp = W
	bq = aR
aP:
	fA = m.G1
	if fA == 0 {
		goto aQ
	}
	aV = aT
aR:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 7) != 0 {
		goto aS
	}
	cS = aV
aT:
	fE = m.G1
	if fE == 0 {
		goto aU
	}
	cU = cS
aV:
	cV = cU
aW:
	fF = m.G1
	if fF == 0 {
		goto aX
	}
	br = cV
	aW = aU
aY:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(n == 8) != 0 {
		goto aZ
	}
a0:
	fM = m.G1
	if fM == 0 {
		goto a1
	}
	cZ = aW
a2:
	c0 = cZ
a3:
	fP = m.G1
	if fP == 0 {
		goto a4
	}
	r = c0
b:
	fQ = m.G1
	if fQ != 0 {
		goto a5
	}
	c1 = 0
a6:
	k = c1
a:
	fR = m.G1
	if fR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 40
	c9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+32))
	di = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = da
	c = dj
	bv = db
	bw = dc
	bx = dd
	by = de
	bz = df
	bA = dg
	K = dh
	h = di
	goto p
c:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = C
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = B
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 40
	m.StepsLeft = b
	return 0
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	n = dq
	goto r
s:
	ds = m.G0
	bB = ds - 96
	m.G0 = bB
	at = *(*int32)(unsafe.Add(a, uint32(O)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+8))
	du = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = dw - 168
	aa = at
	o = du
	d = bB
	e = dv
	i = dt
	goto t
u:
	switch Z {
	case 0, 2, 11:
		bV = O
		bW = Z
		bX = aa
		goto H
	case 1:
		a2 = O
		b7 = Z
		a3 = aa
		a4 = o
		a5 = K
		goto T
	default:
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+26)))
	dy = base.B2i32(bC&2 == 0)
	if bC&2 == 0 {
		r = dy
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aY = base.B2i32(aX == 0)
	if aX == 0 {
		r = aY
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dz = base.B2i32(0 < bD)
	if 0 < bD {
		r = aY
		goto b
	}
	bE = dz
	bF = aY
	bG = aX
	goto v
x:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = bJ
	au = base.B2i32(bJ < 0)
	goto y
z:
	if au != 0 {
		L = P
		E = au
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bK != 0 {
		L = P
		E = bK
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = dC
	goto A
B:
	bM = 0
	m.StepsLeft = b - 1
	dE = Fn2391(m, bM, c, ab, P)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		w = P
		x = ab
		y = j
		z = o
		A = K
		B = h
		C = bM
		goto c
	}
	av = dE
	goto C
D:
	if av != 0 {
		L = av
		E = ab
		goto d
	}
	m.StepsLeft = b - 1
	bN = Fn2311(m, c)
	a = m.M
	b = m.StepsLeft
	aZ = base.B2i32(65 < uint32(bN))
	if aZ == 0 {
		goto a8
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if bN == 66 {
		goto a9
	}
	bR = base.B2i32(D&255 == 67)
	if D&255 == 67 {
		aQ = bR
		ar = D
		J = j
		W = o
		aR = K
		as = h
		goto h
	}
	bS = bR
	bT = D
	goto E
a8:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	bP = base.B2i32(bO == 65)
	if bO == 65 {
		aQ = bP
		ar = aZ
		J = j
		W = o
		aR = K
		as = h
		goto h
	}
	L = bP
	E = aZ
	goto d
a9:
	bQ = base.B2i32(D&255 != 66)
	if D&255 != 66 {
		L = bQ
		E = D
		goto d
	}
	aQ = bQ
	ar = D
	J = j
	W = o
	aR = K
	as = h
	goto h
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a0 != 0 {
		bH = L
		bI = E
		j = a0
		goto w
	}
	bU = a0
	goto G
I:
	aw = 0
	if o == aw {
		k = aw
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if bY <= 0 {
		k = aw
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bZ = bY
	ac = aw
	b0 = o + 24
	ax = dK
	goto J
L:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = base.B2i32(dM != ax)
	goto M
N:
	b2 = dN
	goto O
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(n == 1) != 0 {
		goto ba
	}
bb:
	dQ = m.G1
	if dQ == 0 {
		k = ac
		goto a
	}
	goto Q
ba:
	m.StepsLeft = b - 1
	Fn2507(m, e, i, c)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dP = m.G1
	if dP == b3 {
		w = ay
		x = ac
		y = ad
		z = ax
		A = ae
		B = h
		C = b3
		goto c
	}
	goto bb
R:
	b4 = ad + 48
	a1 = ay - 1
	if a1 != 0 {
		ay = a1
		ad = b4
		b1 = ae
		goto K
	}
	b5 = a1
	b6 = b4
	goto S
U:
	a6 = 0
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+26)))
	if dU&2 != 0 {
		k = a6
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dV = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if b8 != dV {
		k = a6
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dW != 0 {
		k = a6
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+136))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+40))
	a7 = base.B2i32(0 < dZ)
	F = dY
	a8 = b8
	goto V
W:
	if a7 != 0 {
		d1 = *(*int32)(unsafe.Add(a, uint32(i)+36))
		b9 = 0
		ca = d1
		goto X
	}
	p = 0
	aE = a8
	N = a4
	t = a5
	goto f
Z:
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = base.B2i32(az == c)
	if az == c {
		p = Q
		aE = G
		N = az
		t = cd
		goto f
	}
	aA = az
	aB = cd
	goto aa
ab:
	m.StepsLeft = b - 1
	d4 = Fn2391(m, 0, aA, c, -1)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		w = Q
		x = F
		y = G
		z = aA
		A = aB
		B = h
		C = 2
		goto c
	}
	a9 = d4
	goto ac
ad:
	if a9 == 0 {
		goto bc
	}
	ba = aB
bd:
	cf = G + 24
	aD = Q + 1
	cg = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ch = base.B2i32(aD < cg)
	if aD < cg {
		Q = aD
		G = cf
		cb = ch
		cc = ba
		goto Y
	}
	ci = aD
	cj = cf
	ck = ch
	cl = ba
	goto ae
bc:
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	aC = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = base.B2i32(0 <= aC^ce)
	if 0 <= aC^ce {
		p = Q
		aE = G
		N = d8
		t = aC
		goto f
	}
	ba = aC
	goto bd
af:
	R = aE
	goto ag
ah:
	if R != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1644(m, e, 16806519, d)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		w = p
		x = F
		y = R
		z = N
		A = t
		B = h
		C = 3
		goto c
	}
	goto ak
al:
	U = F
	V = F
	an = R
	ao = N
	ap = t
	aq = h
	goto e
an:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ef = base.B2i32(p < cm)
	if p < cm {
		U = p
		V = ef
		an = R
		ao = N
		ap = t
		aq = h
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+80)))
	af = eg
	aF = cn
	ag = 0
	goto ao
ap:
	ei = m.G1
	if ei == 2 {
		goto be
	}
	S = aF
	co = g
	cp = g
	H = i
	c2 = 0
bf:
	er = m.G1
	if er == 2 {
		goto bg
	}
	bb = g
bh:
	ey = m.G1
	if ey == 0 {
		goto bi
	}
	cr = g
	u = co
	ai = cp
	bt = c2
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	X = bt
bl:
	eB = m.G1
	if u != 0 {
		goto bm
	}
	cs = 1
bn:
	if cs != 0 {
		goto bo
	}
	q = S
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
br:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(bb == 1) != 0 {
		goto bs
	}
	cv = q
bt:
	aG = cv
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	aH = aG
i:
	eO = m.G1
	if eO != 0 {
		goto bw
	}
	cw = u
bx:
	bd = cw
by:
	eP = m.G1
	if eP == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e0 = m.G1
	if e0 == 1 {
		w = p
		x = af
		y = aF
		z = ag
		A = t
		B = h
		C = 4
		goto c
	}
	v = bf
	goto aq
be:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 24
	em = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f1 = *(*int64)(unsafe.Add(a, uint32(ah)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	S = en
	co = ep
	cp = eq
	H = eo
	c2 = f1
	goto bf
m:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cy
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cx
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(aj)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	bf = 0
	goto j
bg:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bb = ex
	goto bh
bi:
	cq = *(*int32)(unsafe.Add(a, uint32(H)+40))
	bs = base.I64_extend_i32_s(cq)
	ez = *(*int32)(unsafe.Add(a, uint32(H)+36))
	cr = base.B2i32(bs&(bs-1) != 0)
	u = ez
	ai = cq
	bt = bs
	goto bj
bk:
	if cr != 0 {
		aH = S
		goto i
	}
	if ai != 0 {
		goto bA
	}
	c3 = 24
bB:
	X = c3
	goto bl
bA:
	c3 = bt * 48
	goto bB
bm:
	cs = eB
	goto bn
bo:
	eC = m.G1
	ct = 0
	if base.B2i32(eC == ct)|base.B2i32(bb == ct) != 0 {
		goto bC
	}
	bc = S
bD:
	eF = m.G1
	if eF == 0 {
		aG = bc
		goto bu
	}
	q = bc
	goto bp
bC:
	m.StepsLeft = b - 1
	eD = Fn1603(m, S, X)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		cx = S
		cy = 0
		goto m
	}
	bc = eD
	goto bD
bq:
	eH = *(*int32)(unsafe.Add(a, uint32(q)+380))
	if uint32(eH) <= uint32(u) {
		goto k
	}
	eI = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(eI) <= uint32(u) {
		goto bE
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if uint32(u) < uint32(eJ) {
		goto k
	}
	f2 = int64(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	if uint64(X) <= uint64(f2) {
		aH = q
		goto i
	}
k:
	goto br
bE:
	if uint64(X) < 129 {
		aH = q
		goto i
	}
	goto k
bs:
	m.StepsLeft = b - 1
	eL = Fn1604(m, q, u, X)
	a = m.M
	b = m.StepsLeft
	cu = 1
	eM = m.G1
	if eM == cu {
		cx = q
		cy = cu
		goto m
	}
	cv = eL
	goto bt
bv:
	if aG != 0 {
		bd = aG
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = u
	bf = -1
	goto j
bw:
	cw = aH
	goto bx
bz:
	be = ai*24 + bd
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(be))) = bu
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = bd
	bf = ai
	goto j
ar:
	e2 = base.B2i32(v < 0)
	if v < 0 {
		U = v
		V = af
		an = e2
		ao = ag
		ap = t
		aq = h
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cz = e3 + v*24
	*(*int32)(unsafe.Add(a, uint32(cz))) = c
	cA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cA != 0 {
		goto bF
	}
	cB = ag
bG:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = af & 255
	f = cz
	I = cB
	aJ = e5
	aK = e6
	goto as
bF:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = e4
	goto bG
at:
	m.StepsLeft = b - 1
	e8 = Fn1815(m, aJ, aK, I, aI, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		w = v
		x = aI
		y = f
		z = I
		A = aJ
		B = aK
		C = 5
		goto c
	}
	ak = e8
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = cC
	am = base.B2i32(cC == 0)
	goto aw
ax:
	if am != 0 {
		bi = ak
		bj = I
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	cD = fc & 32
	if cD != 0 {
		bi = cD
		bj = I
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cE
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cE + cF
	aL = base.B2i32(I != cF)
	goto ay
az:
	if aL != 0 {
		aO = aL
		aP = I
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(al)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(bg)))
	fe = base.B2i32(cG != 1)
	if cG != 1 {
		aO = fe
		aP = bg
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	aM = ff
	T = fh
	goto aA
aB:
	m.StepsLeft = b - 1
	fj = Fn2391(m, 0, aM, T, -1)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		w = v
		x = aM
		y = f
		z = T
		A = al
		B = am
		C = 6
		goto c
	}
	aN = fj
	goto aC
aD:
	if aN != 0 {
		aO = aN
		aP = T
		goto g
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fm)
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cH = int32(uint32(fn)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(cH)
	cI = cH
	bh = T
	goto aG
aE:
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fp)
	goto aF
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	cJ = int32(uint32(fs)>>20) & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(cJ)
	cK = cJ
	cL = bh
	goto aK
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	goto aJ
aL:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	fv = base.B2i32(cM&4 == 0)
	if cM&4 == 0 {
		cP = fv
		goto n
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	if cN != 0 {
		cP = cN
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	cO = bk + 1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cO
	U = v
	V = cO
	an = f
	ao = bk
	ap = al
	aq = am
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = -1
	cQ = cP
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(U)
	c0 = V
	goto a3
aO:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bl&50331648 != 0 {
		r = ar
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(W)))
	if bm <= 0 {
		r = bm
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bn = W + 24
	aS = bm
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cR != fy {
		goto bI
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fz != 0 {
		r = aS
		goto b
	}
	aT = base.B2i32(0 <= bl)
	aU = aS
	bp = cR
	bq = bl
	goto aP
bI:
	bo = aS - 1
	if bo != 0 {
		bn = bn + 48
		aS = bo
		goto bH
	}
	r = bo
	goto b
aQ:
	if aT != 0 {
		cV = aT
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = c4
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = c4
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1156
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = e
	aV = d + 68
	goto aR
aS:
	m.StepsLeft = b - 1
	fC = Fn1763(m, aV, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		w = aV
		x = aU
		y = J
		z = bp
		A = bq
		B = as
		C = 7
		goto c
	}
	cS = fC
	goto aT
aU:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if cT != 0 {
		r = aU
		goto b
	}
	cU = cT
	goto aV
aX:
	cW = 2
	fG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if fG != 0 {
		k = cW
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	fH = 170
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(fJ)
	br = d + 16
	aW = cW
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2507(m, e, i, br)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		w = br
		x = aW
		y = J
		z = bp
		A = bq
		B = as
		C = 8
		goto c
	}
	goto a0
a1:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if fN != 0 {
		k = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	cX = int32(*(*int16)(unsafe.Add(a, uint32(d)+50)))
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(cX)
	cY = cX * 20
	fO = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(cY+fO)+4)) = c
	cZ = cY
	goto a2
a4:
	k = 1
	goto a
a5:
	c1 = r
	goto a6
a7:
	m.G0 = d + 96
	m.StepsLeft = b
	return k
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, fG, fH, fI, fJ, fK, y, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, c, f, S, ag, aE, aa, du, ah, ai int32
	var dv, aj, dw, cg, dx, dy, ak, f1, f2, f3, f4, f5, f6, f7, g, f8 int32
	var dz, dA, f9, ga, al, B, e, aF, am, gb, dB, dC, gc, gd, d, ge int32
	var gf, bh, dD, gg, dE, gh, dF, gi, dG, j, gj, dH, gk, dI, dJ, bi int32
	var bj, gl, gm, ch, gn, ci, dK, dL, dM, an, dN, dO, T, cj, ab, bk int32
	var gp, gq, gr, gs, bl, ao, gt, gu, gv, h, gw, bm, gx, dP, gy, gz int32
	var gA, dQ, bn, bo, gB, bp, gC, gD, dR, gE, dS, dT, bq, br, aG, gF int32
	var gG, bs, gH, dU, gI, gJ, gK, gL, gM, ck, gN, gO, gP, bt, aH, cl int32
	var gQ, gR, gS, gT, gU, gV, gW, cm, gX, dV, gY, gZ, I, g0, g1, dW int32
	var g2, g3, g4, g5, dX, dY, g6, g7, g8, g9, ha, hb, cn, hc, hd, he int32
	var co, hf, cp, hg, ac, hh, dZ, hi, cq, aI, hj, hk, aJ, hl, cr, hm int32
	var hn, ho, hp, hq, aK, hr, hs, ht, hu, J, C, aL, d0, hv, hw, hx int32
	var hy, hz, hA, hB, bu, hC, d1, hD, U, d2, hE, hF, hG, hH, hI, d3 int32
	var hJ, hK, ap, hL, d4, hM, d5, hN, hO, hP, bv, d6, hQ, hR, hS, cs int32
	var ct, hT, d7, aM, hU, d8, cu, cv, cw, cx, hV, hW, hX, hY, hZ, h0 int32
	var aN, h1, h2, h3, cy, h4, cz, h5, bw, bx, h6, cA, d9, ea, eb, ec int32
	var by, bz, bA, h7, ed, bB, ee, ef, eg, eh, ei, cB, ej, cC, cD, ek int32
	var cE, cF, h8, el, h9, em, en, eo, bC, bD, V, bE, G, ia, ep, cG int32
	var aO, ib, ic, eq, er, es, aq, et, cH, W, bF, id, ie, bG, ig, ih int32
	var ii, i, ij, bH, ik, eu, il, im, in, ev, bI, bJ, io, ip, iq, ir int32
	var ew, ex, bK, bL, is, it, bM, iu, ey, iv, iw, ix, iy, iz, cI, iA int32
	var iB, iC, bN, aP, cJ, iD, iE, iF, iG, iH, iI, iJ, cK, iK, ez, iL int32
	var iM, K, iN, iO, eA, iP, iQ, iR, iS, eB, eC, iT, iU, iV, iW, iX int32
	var iY, cL, iZ, i0, i1, cM, i2, cN, i3, ad, i4, eD, i5, bO, ar, i6 int32
	var i7, aQ, i8, cO, i9, ja, jb, jc, jd, aR, je, jf, jg, jh, L, D int32
	var aS, eE, ji, jj, jk, jl, jm, jn, jo, bP, jp, eF, jq, X, eG, jr int32
	var js, jt, ju, jv, eH, jw, jx, as, jy, eI, jz, eJ, jA, jB, jC, bQ int32
	var eK, jD, jE, jF, cP, cQ, jG, eL, aT, jH, eM, cR, cS, cT, cU, jI int32
	var jJ, jK, jL, jM, jN, aU, jO, jP, jQ, cV, jR, cW, jS, bR, eN, jT int32
	var bS, eO, eP, eQ, aV, aW, aX, jU, bT, eR, eS, cX, cY, jV, cZ, eT int32
	var c0, bU, aY, jW, jX, bV, aZ, jY, jZ, j0, z, j1, bW, j2, c1, j3 int32
	var j4, j5, a0, j6, bX, c2, j7, j8, bY, bZ, j9, eU, ka, b0, c3, kb int32
	var eV, kc, kd, ke, kf, kg, c4, kh, ki, kj, b1, a1, c5, kk, kl, km int32
	var kn, ko, kp, kq, c6, kr, eW, ks, kt, N, ku, kv, eX, kw, kx, ky int32
	var kz, eY, eZ, kA, kB, kC, kD, kE, kF, c7, kG, kH, kI, c8, kJ, e0 int32
	var at, b2, au, av, H, aw, O, kK, a2, kL, kM, e1, e2, a3, ae, e3 int32
	var e4, ax, e5, kN, e6, e7, ay, b3, az, kO, e8, kP, e9, kQ, kR, fa int32
	var Y, kS, kT, b4, kU, fb, kV, kW, kX, kY, kZ, c9, k0, k1, k2, b5 int32
	var a4, da, k3, k4, k5, k6, k7, k8, k9, db, la, fc, lb, lc, P, ld int32
	var le, fd, lf, lg, lh, li, fe, ff, lj, lk, ll, lm, ln, lo, dc, lp int32
	var lq, lr, dd, ls, de, lt, af, lu, fg, lv, df, a5, lw, lx, a6, ly int32
	var dg, lz, lA, lB, lC, lD, a7, lE, lF, lG, lH, Q, E, a8, fh, lI int32
	var lJ, lK, lL, lM, lN, lO, b6, lP, fi, lQ, Z, fj, lR, lS, lT, lU int32
	var lV, fk, lW, lX, aA, lY, fl, lZ, fm, l6, l7, l8, b7, fn, l9, ma int32
	var mb, dh, di, mc, fo, a9, md, fp, dj, dk, dl, dm, me, mf, mg, mh int32
	var mi, mj, ba, mk, ml, mm, dn, mn, do, mo, b8, b9, mp, ca, fq, fr int32
	var fs, cb, dp, cc, mq, ft, cd, fu, fv, fw, fx, fy, bb, bc, bd, be int32
	var bf, bg, mr, ce, ms, mt, R, mu, mv, mw, fz, cf, mx, my, mz, dq int32
	var mA, mB, fA, fB, mC, fC, mD, mE, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, mF, mG, mH, mI, mJ, mK, A, mL, mM, mN int32
	var aB, mO, fD, dr, aC, mP, fE, ds, aD, mQ, fF, dt int64
	F = 0
	fG = m.G1
	if fG == 2 {
		goto G
	}
	c = l0
	f = l1
	S = l2
	ag = l3
	aE = l4
	aa = l5
	du = F
	ah = F
	ai = F
	dv = F
	aj = F
	dw = F
	cg = F
	dx = F
	dy = F
	ak = F
H:
	f1 = m.G1
	if f1 == 2 {
		goto I
	}
	g = F
J:
	f8 = m.G1
	if f8 == 0 {
		goto K
	}
	al = du
	B = dv
	e = dw
	aF = dx
	am = dy
L:
	gb = m.G1
	dB = 0
	if base.B2i32(gb == dB)|base.B2i32(g == dB) != 0 {
		goto M
	}
	d = cg
N:
	ge = m.G1
	gf = m.G1
	if gf != 0 {
		goto O
	}
	bh = base.B2i32(aa == 0)
P:
	if bh != 0 {
		goto Q
	}
	dD = 1
R:
	if dD != 0 {
		goto S
	}
	j = aF
T:
	gj = m.G1
	if gj == 0 {
		goto U
	}
	bi = bh
	bj = aa
V:
	gl = m.G1
	if gl == 0 {
		goto W
	}
	ch = bi
X:
	gn = m.G1
	if gn == 0 {
		goto Y
	}
	dK = ch
	dL = ah
	dM = aj
Z:
	an = dK
	dN = bj
	dO = al
	T = dL
	cj = ai
	ab = dM
	bk = ak
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	bl = dN
	ao = dO
ac:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(g == 2) != 0 {
		goto ad
	}
	h = bl
ae:
	gw = m.G1
	if gw != 0 {
		goto af
	}
	bm = base.B2i32(h == 0)
ag:
	gx = m.G1
	if gx == 0 {
		goto ah
	}
	bn = bm
	bo = bk
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	bp = bn
ak:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(g == 3) != 0 {
		goto al
	}
am:
	dR = bp
an:
	gE = m.G1
	if gE == 0 {
		goto ao
	}
	dT = ao
ap:
	bq = dT
	br = dR
	aG = bo
aq:
	gF = m.G1
	if gF == 0 {
		goto ar
	}
	bs = an
as:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	cp = bs
au:
	hg = m.G1
	if hg == 0 {
		by = cp
		bz = bq
		bA = br
		goto p
	}
	ac = cp
av:
	hh = m.G1
	if hh == 0 {
		goto aw
	}
	cq = bq
	aI = br
ax:
	hj = m.G1
	if hj == 0 {
		goto ay
	}
	aJ = cq
az:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	cz = ac
aB:
	h5 = m.G1
	if h5 == 0 {
		by = cz
		bz = aJ
		bA = aI
		goto p
	}
	bw = cz
	bx = aJ
aC:
	h6 = m.G1
	if h6 == 0 {
		goto aD
	}
	eb = bx
	ec = aI
aE:
	by = bw
	bz = eb
	bA = ec
p:
	h7 = m.G1
	if h7 == 0 {
		goto aF
	}
	eg = h
	eh = T
	ei = ab
aG:
	cB = by
	ej = eg
	cC = bz
	cD = eh
	ek = bA
	cE = ei
	cF = aG
aH:
	h8 = m.G1
	if h8 == 0 {
		goto aI
	}
	en = cB
	eo = ej
	bC = cC
	bD = cD
	V = ek
	bE = cE
	G = cF
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	cG = en
	aO = eo
aL:
	ib = m.G1
	if ib == 0 {
		goto aM
	}
	er = cG
	es = bD
aN:
	aq = er
	et = aO
	cH = bC
	W = es
	bF = bE
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = m.G1
	if id == 0 {
		goto aP
	}
	bG = et
aQ:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(g == 6) != 0 {
		goto aR
	}
	i = bG
aS:
	ij = m.G1
	if ij != 0 {
		goto aT
	}
	bH = base.B2i32(i == 0)
aU:
	ik = m.G1
	if ik == 0 {
		goto aV
	}
	bI = bH
	bJ = bF
aW:
	io = m.G1
	if io == 0 {
		goto aX
	}
aY:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 7) != 0 {
		goto aZ
	}
q:
	ir = m.G1
	if ir == 0 {
		goto a0
	}
	ex = bI
a1:
	bK = ex
	bL = bJ
a2:
	is = m.G1
	if is == 0 {
		goto a3
	}
	bM = aq
a4:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(g == 8) != 0 {
		goto a5
	}
	cN = bM
a6:
	i3 = m.G1
	if i3 == 0 {
		aV = cN
		aW = bK
		aX = bL
		goto r
	}
	ad = cN
a7:
	i4 = m.G1
	if i4 == 0 {
		goto a8
	}
	bO = bK
	ar = bL
a9:
	i6 = m.G1
	if i6 == 0 {
		goto ba
	}
	aQ = bO
bb:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 9) != 0 {
		goto bc
	}
	cW = ad
bd:
	jS = m.G1
	if jS == 0 {
		aV = cW
		aW = aQ
		aX = ar
		goto r
	}
	bR = cW
	eN = aQ
be:
	jT = m.G1
	if jT == 0 {
		goto bf
	}
	eP = eN
	eQ = ar
bg:
	aV = bR
	aW = eP
	aX = eQ
r:
	jU = m.G1
	if jU == 0 {
		goto bh
	}
	cX = i
	cY = W
bi:
	jV = m.G1
	if jV == 0 {
		goto bj
	}
	cZ = aV
	eT = cX
	c0 = aW
	bU = cY
	aY = aX
bk:
	jW = m.G1
	if jW == 0 {
		goto bl
	}
	bV = cZ
	aZ = eT
bm:
	jY = m.G1
	if base.B2i32(jY == 0)|base.B2i32(g == 10) != 0 {
		goto bn
	}
	z = bV
bo:
	j1 = m.G1
	if j1 != 0 {
		goto bp
	}
	bW = base.B2i32(z == 0)
bq:
	j2 = m.G1
	if j2 == 0 {
		goto br
	}
	bX = bW
	c2 = bU
bs:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(g == 11) != 0 {
		goto bt
	}
bu:
	bY = bX
	bZ = c2
s:
	j9 = m.G1
	if j9 == 0 {
		goto bv
	}
	b0 = aZ
	c3 = V
bw:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(g == 12) != 0 {
		goto bx
	}
	e0 = z
by:
	at = e0
	b2 = b0
	au = bY
	av = bZ
	H = c3
	aw = aY
	O = G
b:
	kK = m.G1
	if kK != 0 {
		goto bz
	}
	a2 = base.B2i32(ag == 0)
bA:
	kL = m.G1
	if kL == 0 {
		goto bB
	}
	e1 = a2
	e2 = aw
bC:
	a3 = at
	ae = e1
	e3 = au
	e4 = av
	ax = e2
	e5 = e
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = m.G1
	if kN == 0 {
		goto bE
	}
	ay = e3
	b3 = e4
	az = e5
bF:
	kO = m.G1
	if az != 0 {
		goto bG
	}
	e8 = 1
bH:
	if e8 != 0 {
		goto bI
	}
	Y = b3
bJ:
	kS = m.G1
	if kS == 0 {
		goto bK
	}
	b4 = a3
bL:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(g == 14) != 0 {
		goto bM
	}
	de = b4
bN:
	lt = m.G1
	if lt == 0 {
		cb = de
		dp = ay
		cc = az
		goto t
	}
	af = de
bO:
	lu = m.G1
	if lu == 0 {
		goto bP
	}
	df = ay
	a5 = az
bQ:
	lw = m.G1
	if lw == 0 {
		goto bR
	}
	a6 = df
bS:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(g == 15) != 0 {
		goto bT
	}
	do = af
bU:
	mo = m.G1
	if mo == 0 {
		cb = do
		dp = a6
		cc = a5
		goto t
	}
	b8 = do
	b9 = a6
bV:
	mp = m.G1
	if mp == 0 {
		goto bW
	}
	fr = b9
	fs = a5
bX:
	cb = b8
	dp = fr
	cc = fs
t:
	mq = m.G1
	if mq == 0 {
		goto bY
	}
	fw = ae
	fx = dp
	fy = ax
bZ:
	bb = cb
	bc = fw
	bd = fx
	be = Y
	bf = fy
	bg = cc
u:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(g == 16) != 0 {
		goto b0
	}
	R = bb
b1:
	mu = m.G1
	if mu == 0 {
		goto b2
	}
	cf = f
b3:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(g == 17) != 0 {
		goto b4
	}
	dq = c
b5:
	mA = m.G1
	mB = m.G1
	if mB != 0 {
		goto b6
	}
	fA = base.B2i32(R == 0)
b7:
	if fA != 0 {
		goto b8
	}
	fB = 1
b9:
	if fB != 0 {
		goto ca
	}
cb:
	mE = m.G1
	if mE == 0 {
		goto cc
	}
cd:
	m.StepsLeft = b
	return
G:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + -64
	fK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(y)))
	fM = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(y)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(y)+48))
	fX = *(*int32)(unsafe.Add(a, uint32(y)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(y)+56))
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	f0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = fL
	f = f0
	S = fM
	ag = fN
	aE = fO
	aa = fP
	du = fQ
	ah = fS
	ai = fR
	dv = fT
	aj = fU
	dw = fV
	cg = fW
	dx = fY
	dy = fX
	ak = fZ
	goto H
a:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = x
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = w
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - -64
	m.StepsLeft = b
	return
I:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	g = f7
	goto J
K:
	dz = m.G0
	dA = dz + -64
	m.G0 = dA
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ga = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	al = dz
	B = dA
	e = ga
	aF = 0
	am = f9
	goto L
M:
	dC = 0
	m.StepsLeft = b - 1
	gc = Fn2361(m, am, aE, dC)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		k = c
		l = f
		n = aE
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = cg
		v = aF
		w = ak
		x = dC
		goto a
	}
	d = gc
	goto N
O:
	bh = aE
	goto P
Q:
	dD = ge
	goto R
S:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 1) != 0 {
		goto ce
	}
	dG = aF
cf:
	j = dG
	goto T
ce:
	dE = 0
	m.StepsLeft = b - 1
	gh = Fn2230(m, am, aa, dE, dE)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gi = m.G1
	if gi == dF {
		k = c
		l = f
		n = bh
		o = aa
		p = al
		q = ah
		r = ai
		s = aj
		t = e
		u = d
		v = aF
		w = ak
		x = dF
		goto a
	}
	dG = gh
	goto cf
U:
	if d != 0 {
		goto cg
	}
	dJ = aa
ch:
	bi = base.B2i32(S == 0)
	bj = dJ
	goto V
cg:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	dI = gk - 1
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = dI
	dJ = dI
	goto ch
W:
	if bi != 0 {
		en = bi
		eo = bj
		bC = al
		bD = ah
		V = ai
		bE = aj
		G = ak
		goto aJ
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ch = gm
	goto X
Y:
	if ch != 0 {
		ci = 0
		dK = ci
		dL = ci
		dM = ci
		goto Z
	}
	cB = 0
	ej = bj
	cC = al
	cD = ah
	ek = ai
	cE = aj
	cF = ak
	goto aH
ab:
	gq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(T+gq))))
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	bl = gs
	ao = gr
	goto ac
ad:
	m.StepsLeft = b - 1
	gu = Fn1603(m, bl, 52)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = c
		l = f
		n = an
		o = bl
		p = ao
		q = T
		r = cj
		s = ab
		t = e
		u = d
		v = j
		w = bk
		x = 2
		goto a
	}
	h = gu
	goto ae
af:
	bm = cj
	goto ag
ah:
	if bm != 0 {
		bq = ao
		br = bm
		aG = bk
		goto aq
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dP
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	gy = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(gy)
	gz = 76
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = *(*int32)(unsafe.Add(a, uint32(gA)+140))
	bn = dQ
	bo = base.B2i32(dP < dQ)
	goto ai
aj:
	if bo != 0 {
		dR = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = bn
	bp = B + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16966677, bp)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		k = c
		l = f
		n = an
		o = h
		p = ao
		q = T
		r = bp
		s = ab
		t = e
		u = d
		v = j
		w = bo
		x = 3
		goto a
	}
	goto am
ao:
	dS = ao + 1
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(dS)
	dT = dS
	goto ap
ar:
	if an != 0 {
		ac = an
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = gG
	goto as
at:
	dU = 0
	gI = m.G1
	if gI == 2 {
		goto ci
	}
	bt = bs
	aH = h
	cl = dU
cj:
	gQ = m.G1
	if gQ == 2 {
		goto ck
	}
	cm = dU
cl:
	gX = m.G1
	dV = 0
	if base.B2i32(gX == dV)|base.B2i32(cm == dV) != 0 {
		goto cm
	}
	I = cl
cn:
	g0 = m.G1
	if g0 == 0 {
		goto co
	}
cp:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(cm == 1) != 0 {
		goto cq
	}
cr:
	g3 = m.G1
	if g3 == 0 {
		goto cs
	}
ct:
	g4 = m.G1
	if g4 == 0 {
		goto cu
	}
v:
	g5 = m.G1
	if g5 == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hf = m.G1
	if hf == 1 {
		k = c
		l = f
		n = bs
		o = h
		p = bq
		q = T
		r = br
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 4
		goto a
	}
	cp = co
	goto au
ci:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 12
	gM = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	gO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	bt = gN
	aH = gP
	cl = gO
	goto cj
w:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = dY
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = bt
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = dX
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 12
	co = 0
	goto c
ck:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	cm = gW
	goto cl
cm:
	m.StepsLeft = b - 1
	gY = Fn1603(m, bt, 72)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		dX = cl
		dY = 0
		goto w
	}
	I = gY
	goto cn
co:
	if I != 0 {
		goto ct
	}
	if aH == 0 {
		goto v
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn1583(m, bt, aH)
	a = m.M
	b = m.StepsLeft
	dW = 1
	g2 = m.G1
	if g2 == dW {
		dX = I
		dY = dW
		goto w
	}
	goto cr
cs:
	co = I
	goto c
cu:
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aH
	goto v
cv:
	co = I
	goto c
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	hi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cq = dZ
	aI = base.B2i32(dZ < hi)
	goto ax
ay:
	if aI != 0 {
		bw = ac
		bx = cq
		goto aC
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = hk
	goto az
aA:
	cr = 0
	hm = m.G1
	if hm == 2 {
		goto cw
	}
	J = aJ
	C = ac
	aL = h
	d0 = cr
	fD = 0
cx:
	hv = m.G1
	if hv == 2 {
		goto cy
	}
	bu = cr
cz:
	hC = m.G1
	if hC == 0 {
		goto cA
	}
	U = d0
	d2 = cr
cB:
	hE = m.G1
	if hE == 0 {
		goto cC
	}
	dr = fD
cD:
	hI = m.G1
	d3 = 0
	if base.B2i32(hI == d3)|base.B2i32(bu == d3) != 0 {
		goto cE
	}
	ap = U
cF:
	hL = m.G1
	if ap != 0 {
		goto cG
	}
	d4 = 1
cH:
	if d4 == 0 {
		aM = ap
		goto cI
	}
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bu == 1) != 0 {
		goto cJ
	}
cK:
	hO = m.G1
	hP = m.G1
	if hP != 0 {
		goto cL
	}
	bv = base.B2i32(aL == 0)
cM:
	if bv != 0 {
		goto cN
	}
	d6 = 1
cO:
	if d6 != 0 {
		goto cP
	}
cQ:
	hS = m.G1
	if hS == 0 {
		goto cR
	}
	cs = bv
	ct = ap
x:
	hT = m.G1
	if hT != 0 {
		goto cS
	}
	d7 = cs
cT:
	aM = d7
cI:
	hU = m.G1
	if hU == 0 {
		goto cU
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h4 = m.G1
	if h4 == 1 {
		k = c
		l = f
		n = ac
		o = h
		p = aJ
		q = T
		r = aI
		s = ab
		t = e
		u = d
		v = j
		w = aG
		x = 5
		goto a
	}
	cz = cy
	goto aB
cw:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 24
	hq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	hs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mO = *(*int64)(unsafe.Add(a, uint32(aK)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	J = hr
	C = hu
	aL = hs
	d0 = ht
	fD = mO
	goto cx
e:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = cx
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cw
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = dr
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 24
	cy = 0
	goto d
cy:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bu = hB
	goto cz
cA:
	d1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d1 << 1
	hD = *(*int32)(unsafe.Add(a, uint32(J)+380))
	U = d1<<5 | 8
	d2 = base.B2i32(uint32(hD) <= uint32(C))
	goto cB
cC:
	if d2 != 0 {
		goto f
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+372))
	if uint32(hF) <= uint32(C) {
		goto cV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(J)+376))
	if uint32(C) < uint32(hG) {
		goto f
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(J)+334)))
	if uint32(U) <= uint32(hH) {
		cs = C
		ct = U
		goto x
	}
f:
	dr = base.I64_extend_i32_u(U)
	goto cD
cV:
	if 129 <= uint32(U) {
		goto f
	}
	cs = C
	ct = U
	goto x
cE:
	m.StepsLeft = b - 1
	hJ = Fn1604(m, J, C, dr)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		cv = C
		cw = U
		cx = 0
		goto e
	}
	ap = hJ
	goto cF
cG:
	d4 = hL
	goto cH
cJ:
	m.StepsLeft = b - 1
	Fn1783(m, J, C)
	a = m.M
	b = m.StepsLeft
	d5 = 1
	hN = m.G1
	if hN == d5 {
		cv = C
		cw = ap
		cx = d5
		goto e
	}
	goto cK
cL:
	bv = C
	goto cM
cN:
	d6 = hO
	goto cO
cP:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bu == 2) != 0 {
		goto cW
	}
cX:
	goto cQ
cW:
	m.StepsLeft = b - 1
	Fn1583(m, J, aL)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		cv = bv
		cw = ap
		cx = 2
		goto e
	}
	goto cX
cR:
	cy = 0
	goto d
cS:
	d7 = ct
	goto cT
cU:
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	cu = aM + d8<<4
	*(*int32)(unsafe.Add(a, uint32(cu+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cu+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = aL
	cy = aM
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
	cA = bx<<4 + bw
	*(*int32)(unsafe.Add(a, uint32(cA+20))) = 0
	d9 = cA + 12
	*(*int64)(unsafe.Add(a, uint32(d9))) = 0
	ea = cA + 8
	*(*int32)(unsafe.Add(a, uint32(ea))) = h
	eb = ea
	ec = d9
	goto aE
aF:
	ed = T + 2
	bB = ab + 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	ef = base.B2i32(uint32(bB) < uint32(ee))
	if uint32(bB) < uint32(ee) {
		an = by
		dN = ef
		dO = bz
		T = ed
		cj = bA
		ab = bB
		bk = aG
		goto aa
	}
	eg = ef
	eh = ed
	ei = bB
	goto aG
aI:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	h9 = base.B2i32(el == 1)
	if el == 1 {
		goto cY
	}
	em = 13
cZ:
	at = cB
	b2 = h9
	au = cC
	av = cD
	H = em
	aw = cE
	O = cF
	goto b
cY:
	em = 12
	goto cZ
aK:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	cG = ep
	aO = base.B2i32(ep != 2)
	goto aL
aM:
	if aO != 0 {
		cZ = cG
		eT = aO
		c0 = bC
		bU = bD
		aY = bE
		goto bk
	}
	ic = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if !(ic <= 0) {
		eq = 0
		er = eq
		es = eq
		goto aN
	}
	at = 0
	b2 = aO
	au = bC
	av = bD
	H = 12
	aw = bE
	O = G
	goto b
aP:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = ie
	goto aQ
aR:
	m.StepsLeft = b - 1
	ih = Fn1603(m, bG, 52)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		k = c
		l = f
		n = aq
		o = bG
		p = cH
		q = W
		r = V
		s = bF
		t = e
		u = d
		v = j
		w = G
		x = 6
		goto a
	}
	i = ih
	goto aS
aT:
	bH = cH
	goto aU
aV:
	if bH != 0 {
		bK = bH
		bL = bF
		goto a2
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eu
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 1
	il = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(il)
	im = 76
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(im)
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	ev = *(*int32)(unsafe.Add(a, uint32(in)+140))
	bI = base.B2i32(eu < ev)
	bJ = ev
	goto aW
aX:
	if bI != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16966677, B)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		k = c
		l = f
		n = aq
		o = i
		p = bI
		q = W
		r = V
		s = bJ
		t = e
		u = d
		v = j
		w = G
		x = 7
		goto a
	}
	goto q
a0:
	ew = W + 1
	*(*uint16)(unsafe.Add(a, uint32(i)+32)) = uint16(ew)
	ex = ew
	goto a1
a3:
	if aq != 0 {
		ad = aq
		goto a7
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = it
	goto a4
a5:
	ey = 0
	iv = m.G1
	if iv == 2 {
		goto c0
	}
	bN = bM
	aP = i
	cJ = ey
c1:
	iD = m.G1
	if iD == 2 {
		goto c2
	}
	cK = ey
c3:
	iK = m.G1
	ez = 0
	if base.B2i32(iK == ez)|base.B2i32(cK == ez) != 0 {
		goto c4
	}
	K = cJ
c5:
	iN = m.G1
	if iN == 0 {
		goto c6
	}
c7:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(cK == 1) != 0 {
		goto c8
	}
c9:
	iQ = m.G1
	if iQ == 0 {
		goto da
	}
db:
	iR = m.G1
	if iR == 0 {
		goto dc
	}
y:
	iS = m.G1
	if iS == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i2 = m.G1
	if i2 == 1 {
		k = c
		l = f
		n = bM
		o = i
		p = bK
		q = W
		r = V
		s = bL
		t = e
		u = d
		v = j
		w = G
		x = 8
		goto a
	}
	cN = cM
	goto a6
c0:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 12
	iz = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cI)))
	iB = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bN = iA
	aP = iC
	cJ = iB
	goto c1
z:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = eC
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bN
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = eB
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 12
	cM = 0
	goto g
c2:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	cK = iJ
	goto c3
c4:
	m.StepsLeft = b - 1
	iL = Fn1603(m, bN, 72)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		eB = cJ
		eC = 0
		goto z
	}
	K = iL
	goto c5
c6:
	if K != 0 {
		goto db
	}
	if aP == 0 {
		goto y
	}
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1583(m, bN, aP)
	a = m.M
	b = m.StepsLeft
	eA = 1
	iP = m.G1
	if iP == eA {
		eB = K
		eC = eA
		goto z
	}
	goto c9
da:
	cM = K
	goto g
dc:
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aP
	goto y
dd:
	cM = K
	goto g
a8:
	eD = *(*int32)(unsafe.Add(a, uint32(ad)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bO = base.B2i32(eD < i5)
	ar = eD
	goto a9
ba:
	if bO != 0 {
		bR = ad
		eN = bO
		goto be
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = i7
	goto bb
bc:
	cO = 0
	i9 = m.G1
	if i9 == 2 {
		goto de
	}
	L = aQ
	D = ad
	aS = i
	eE = cO
	fE = 0
df:
	ji = m.G1
	if ji == 2 {
		goto dg
	}
	bP = cO
dh:
	jp = m.G1
	if jp == 0 {
		goto di
	}
	X = eE
	eG = cO
dj:
	jr = m.G1
	if jr == 0 {
		goto dk
	}
	ds = fE
dl:
	jv = m.G1
	eH = 0
	if base.B2i32(jv == eH)|base.B2i32(bP == eH) != 0 {
		goto dm
	}
	as = X
dn:
	jy = m.G1
	if as != 0 {
		goto do
	}
	eI = 1
dp:
	if eI == 0 {
		aT = as
		goto dq
	}
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(bP == 1) != 0 {
		goto dr
	}
ds:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto dt
	}
	bQ = base.B2i32(aS == 0)
du:
	if bQ != 0 {
		goto dv
	}
	eK = 1
dw:
	if eK != 0 {
		goto dx
	}
dy:
	jF = m.G1
	if jF == 0 {
		goto dz
	}
	cP = bQ
	cQ = as
A:
	jG = m.G1
	if jG != 0 {
		goto dA
	}
	eL = cP
dB:
	aT = eL
dq:
	jH = m.G1
	if jH == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jR = m.G1
	if jR == 1 {
		k = c
		l = f
		n = ad
		o = i
		p = aQ
		q = W
		r = V
		s = ar
		t = e
		u = d
		v = j
		w = G
		x = 9
		goto a
	}
	cW = cV
	goto bd
de:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	mP = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	L = je
	D = jh
	aS = jf
	eE = jg
	fE = mP
	goto df
i:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = cU
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = cT
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = ds
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 24
	cV = 0
	goto h
dg:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 4
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	bP = jo
	goto dh
di:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = eF << 1
	jq = *(*int32)(unsafe.Add(a, uint32(L)+380))
	X = eF<<5 | 8
	eG = base.B2i32(uint32(jq) <= uint32(D))
	goto dj
dk:
	if eG != 0 {
		goto j
	}
	js = *(*int32)(unsafe.Add(a, uint32(L)+372))
	if uint32(js) <= uint32(D) {
		goto dD
	}
	jt = *(*int32)(unsafe.Add(a, uint32(L)+376))
	if uint32(D) < uint32(jt) {
		goto j
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(L)+334)))
	if uint32(X) <= uint32(ju) {
		cP = D
		cQ = X
		goto A
	}
j:
	ds = base.I64_extend_i32_u(X)
	goto dl
dD:
	if 129 <= uint32(X) {
		goto j
	}
	cP = D
	cQ = X
	goto A
dm:
	m.StepsLeft = b - 1
	jw = Fn1604(m, L, D, ds)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		cS = D
		cT = X
		cU = 0
		goto i
	}
	as = jw
	goto dn
do:
	eI = jy
	goto dp
dr:
	m.StepsLeft = b - 1
	Fn1783(m, L, D)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	jA = m.G1
	if jA == eJ {
		cS = D
		cT = as
		cU = eJ
		goto i
	}
	goto ds
dt:
	bQ = D
	goto du
dv:
	eK = jB
	goto dw
dx:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(bP == 2) != 0 {
		goto dE
	}
dF:
	goto dy
dE:
	m.StepsLeft = b - 1
	Fn1583(m, L, aS)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		cS = bQ
		cT = as
		cU = 2
		goto i
	}
	goto dF
dz:
	cV = 0
	goto h
dA:
	eL = cQ
	goto dB
dC:
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = eM + 1
	cR = aT + eM<<4
	*(*int32)(unsafe.Add(a, uint32(cR+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(cR+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = aS
	cV = aT
	goto h
bf:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ar + 1
	bS = ar<<4 + bR
	*(*int32)(unsafe.Add(a, uint32(bS+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(bS+12))) = 0
	eO = bS + 8
	*(*int32)(unsafe.Add(a, uint32(eO))) = i
	eP = eO
	eQ = bS
	goto bg
bh:
	bT = W + 1
	eR = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	eS = base.B2i32(bT < eR)
	if bT < eR {
		aq = aV
		et = eS
		cH = aW
		W = bT
		bF = aX
		goto aO
	}
	cX = eS
	cY = bT
	goto bi
bj:
	at = aV
	b2 = cX
	au = aW
	av = cY
	H = 12
	aw = aX
	O = G
	goto b
bl:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = jX
	aZ = base.B2i32(cZ == 1)
	goto bm
bn:
	m.StepsLeft = b - 1
	jZ = Fn1603(m, bV, 52)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		k = c
		l = f
		n = bV
		o = aZ
		p = c0
		q = bU
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 10
		goto a
	}
	z = jZ
	goto bo
bp:
	bW = c0
	goto bq
br:
	if bW != 0 {
		bY = bW
		bZ = bU
		goto s
	}
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = aD
	*(*int64)(unsafe.Add(a, uint32(z))) = aD
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = c1
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 1
	j3 = 65535
	*(*uint16)(unsafe.Add(a, uint32(z)+34)) = uint16(j3)
	j4 = 76
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j5)+140))
	j6 = base.B2i32(c1 < a0)
	if c1 < a0 {
		bY = j6
		bZ = a0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = a0
	bX = B + 16
	c2 = a0
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1644(m, c, 16966677, bX)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = c
		l = f
		n = z
		o = aZ
		p = bX
		q = c2
		r = V
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 11
		goto a
	}
	goto bu
bv:
	if aZ != 0 {
		goto dG
	}
	eU = 13
dH:
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = ka
	c3 = eU
	goto bw
dG:
	eU = 12
	goto dH
bx:
	eV = 0
	kc = m.G1
	if kc == 2 {
		goto dI
	}
	b1 = b0
	a1 = z
	c5 = eV
dJ:
	kk = m.G1
	if kk == 2 {
		goto dK
	}
	c6 = eV
dL:
	kr = m.G1
	eW = 0
	if base.B2i32(kr == eW)|base.B2i32(c6 == eW) != 0 {
		goto dM
	}
	N = c5
dN:
	ku = m.G1
	if ku == 0 {
		goto dO
	}
dP:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(c6 == 1) != 0 {
		goto dQ
	}
dR:
	kx = m.G1
	if kx == 0 {
		goto dS
	}
dT:
	ky = m.G1
	if ky == 0 {
		goto dU
	}
B:
	kz = m.G1
	if kz == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kJ = m.G1
	if kJ == 1 {
		k = c
		l = f
		n = z
		o = b0
		p = bY
		q = bZ
		r = c3
		s = aY
		t = e
		u = d
		v = j
		w = G
		x = 12
		goto a
	}
	e0 = c8
	goto by
dI:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 12
	kg = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(c4)))
	ki = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	b1 = kh
	a1 = kj
	c5 = ki
	goto dJ
C:
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eZ
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 4
	kF = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = b1
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = eY
	kG = m.G2
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kI + 12
	c8 = 0
	goto k
dK:
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn - 4
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	c6 = kq
	goto dL
dM:
	m.StepsLeft = b - 1
	ks = Fn1603(m, b1, 72)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		eY = c5
		eZ = 0
		goto C
	}
	N = ks
	goto dN
dO:
	if N != 0 {
		goto dT
	}
	if a1 == 0 {
		goto B
	}
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn1583(m, b1, a1)
	a = m.M
	b = m.StepsLeft
	eX = 1
	kw = m.G1
	if kw == eX {
		eY = N
		eZ = eX
		goto C
	}
	goto dR
dS:
	c8 = N
	goto k
dU:
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a1
	goto B
dV:
	c8 = N
	goto k
bz:
	a2 = b2
	goto bA
bB:
	if a2 != 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if kM <= 0 {
		bb = at
		bc = a2
		bd = au
		be = av
		bf = aw
		bg = e
		goto u
	}
	e1 = ag + 8
	e2 = 0
	goto bC
bE:
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e7 = 0
	ay = e6
	b3 = e7
	az = base.B2i32(e6 == e7)
	goto bF
bG:
	e8 = kO
	goto bH
bI:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(g == 13) != 0 {
		goto dW
	}
	fa = b3
dX:
	Y = fa
	goto bJ
dW:
	e9 = 0
	m.StepsLeft = b - 1
	kQ = Fn2230(m, am, ay, e9, e9)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		k = c
		l = f
		n = a3
		o = ae
		p = ay
		q = b3
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 13
		goto a
	}
	fa = kQ
	goto dX
bK:
	if a3 != 0 {
		af = a3
		goto bO
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = kT
	goto bL
bM:
	fb = 0
	kV = m.G1
	if kV == 2 {
		goto dY
	}
	b5 = b4
	a4 = Y
	da = fb
dZ:
	k3 = m.G1
	if k3 == 2 {
		goto d0
	}
	db = fb
d1:
	la = m.G1
	fc = 0
	if base.B2i32(la == fc)|base.B2i32(db == fc) != 0 {
		goto d2
	}
	P = da
d3:
	ld = m.G1
	if ld == 0 {
		goto d4
	}
d5:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(db == 1) != 0 {
		goto d6
	}
d7:
	lg = m.G1
	if lg == 0 {
		goto d8
	}
d9:
	lh = m.G1
	if lh == 0 {
		goto ea
	}
D:
	li = m.G1
	if li == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ls = m.G1
	if ls == 1 {
		k = c
		l = f
		n = b4
		o = ae
		p = ay
		q = Y
		r = H
		s = ax
		t = az
		u = d
		v = j
		w = O
		x = 14
		goto a
	}
	de = dd
	goto bN
dY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(c9)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	b5 = k0
	a4 = k2
	da = k1
	goto dZ
E:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ff
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 4
	lo = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = b5
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = fe
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + 12
	dd = 0
	goto l
d0:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	db = k9
	goto d1
d2:
	m.StepsLeft = b - 1
	lb = Fn1603(m, b5, 72)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		fe = da
		ff = 0
		goto E
	}
	P = lb
	goto d3
d4:
	if P != 0 {
		goto d9
	}
	if a4 == 0 {
		goto D
	}
	goto d5
d6:
	m.StepsLeft = b - 1
	Fn1583(m, b5, a4)
	a = m.M
	b = m.StepsLeft
	fd = 1
	lf = m.G1
	if lf == fd {
		fe = P
		ff = fd
		goto E
	}
	goto d7
d8:
	dd = P
	goto l
ea:
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a4
	goto D
eb:
	dd = P
	goto l
bP:
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	lv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	df = fg
	a5 = base.B2i32(fg < lv)
	goto bQ
bR:
	if a5 != 0 {
		b8 = af
		b9 = df
		goto bV
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = lx
	goto bS
bT:
	dg = 0
	lz = m.G1
	if lz == 2 {
		goto ec
	}
	Q = a6
	E = af
	a8 = Y
	fh = dg
	fF = 0
ed:
	lI = m.G1
	if lI == 2 {
		goto ee
	}
	b6 = dg
ef:
	lP = m.G1
	if lP == 0 {
		goto eg
	}
	Z = fh
	fj = dg
eh:
	lR = m.G1
	if lR == 0 {
		goto ei
	}
	dt = fF
ej:
	lV = m.G1
	fk = 0
	if base.B2i32(lV == fk)|base.B2i32(b6 == fk) != 0 {
		goto ek
	}
	aA = Z
el:
	lY = m.G1
	if aA != 0 {
		goto em
	}
	fl = 1
en:
	if fl == 0 {
		a9 = aA
		goto eo
	}
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(b6 == 1) != 0 {
		goto ep
	}
eq:
	l7 = m.G1
	l8 = m.G1
	if l8 != 0 {
		goto er
	}
	b7 = base.B2i32(a8 == 0)
es:
	if b7 != 0 {
		goto et
	}
	fn = 1
eu:
	if fn != 0 {
		goto ev
	}
ew:
	mb = m.G1
	if mb == 0 {
		goto ex
	}
	dh = b7
	di = aA
F:
	mc = m.G1
	if mc != 0 {
		goto ey
	}
	fo = dh
ez:
	a9 = fo
eo:
	md = m.G1
	if md == 0 {
		goto eA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	mn = m.G1
	if mn == 1 {
		k = c
		l = f
		n = af
		o = ae
		p = a6
		q = Y
		r = H
		s = ax
		t = a5
		u = d
		v = j
		w = O
		x = 15
		goto a
	}
	do = dn
	goto bU
ec:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 24
	lD = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(a7)))
	lF = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	mQ = *(*int64)(unsafe.Add(a, uint32(a7)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Q = lE
	E = lH
	a8 = lF
	fh = lG
	fF = mQ
	goto ed
n:
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = dm
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 4
	mj = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dl
	*(*int64)(unsafe.Add(a, uint32(ba)+16)) = dt
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 24
	dn = 0
	goto m
ee:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b6 = lO
	goto ef
eg:
	fi = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fi << 1
	lQ = *(*int32)(unsafe.Add(a, uint32(Q)+380))
	Z = fi<<5 | 8
	fj = base.B2i32(uint32(lQ) <= uint32(E))
	goto eh
ei:
	if fj != 0 {
		goto o
	}
	lS = *(*int32)(unsafe.Add(a, uint32(Q)+372))
	if uint32(lS) <= uint32(E) {
		goto eB
	}
	lT = *(*int32)(unsafe.Add(a, uint32(Q)+376))
	if uint32(E) < uint32(lT) {
		goto o
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+334)))
	if uint32(Z) <= uint32(lU) {
		dh = E
		di = Z
		goto F
	}
o:
	dt = base.I64_extend_i32_u(Z)
	goto ej
eB:
	if 129 <= uint32(Z) {
		goto o
	}
	dh = E
	di = Z
	goto F
ek:
	m.StepsLeft = b - 1
	lW = Fn1604(m, Q, E, dt)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		dk = E
		dl = Z
		dm = 0
		goto n
	}
	aA = lW
	goto el
em:
	fl = lY
	goto en
ep:
	m.StepsLeft = b - 1
	Fn1783(m, Q, E)
	a = m.M
	b = m.StepsLeft
	fm = 1
	l6 = m.G1
	if l6 == fm {
		dk = E
		dl = aA
		dm = fm
		goto n
	}
	goto eq
er:
	b7 = E
	goto es
et:
	fn = l7
	goto eu
ev:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(b6 == 2) != 0 {
		goto eC
	}
eD:
	goto ew
eC:
	m.StepsLeft = b - 1
	Fn1583(m, Q, a8)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		dk = b7
		dl = aA
		dm = 2
		goto n
	}
	goto eD
ex:
	dn = 0
	goto m
ey:
	fo = di
	goto ez
eA:
	fp = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = fp + 1
	dj = a9 + fp<<4
	*(*int32)(unsafe.Add(a, uint32(dj+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(dj+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(dj+8))) = a8
	dn = a9
	goto m
bW:
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
	ca = b9<<4 + b8
	*(*int32)(unsafe.Add(a, uint32(ca+20))) = 0
	fq = ca + 12
	*(*int64)(unsafe.Add(a, uint32(fq))) = 0
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = Y
	fr = ca
	fs = fq
	goto bX
bY:
	ft = ae + 16
	cd = ax + 1
	fu = *(*int32)(unsafe.Add(a, uint32(ag)))
	fv = base.B2i32(cd < fu)
	if cd < fu {
		a3 = cb
		ae = ft
		e3 = fv
		e4 = Y
		ax = cd
		e5 = cc
		goto bD
	}
	fw = ft
	fx = fv
	fy = cd
	goto bZ
b0:
	ce = 0
	m.StepsLeft = b - 1
	ms = Fn2163(m, c, bb, d, j, ce, ce, ce, 276955136, ce)
	a = m.M
	b = m.StepsLeft
	mt = m.G1
	if mt == 1 {
		k = c
		l = f
		n = bb
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 16
		goto a
	}
	R = ms
	goto b1
b2:
	if R != 0 {
		goto eE
	}
eF:
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 0
	if S != 0 {
		goto eG
	}
	fz = -1
eH:
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = fz
	cf = B + 36
	goto b3
eE:
	mv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = mv | 134217728
	goto eF
eG:
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+50)))
	fz = mw
	goto eH
b4:
	m.StepsLeft = b - 1
	my = Fn2159(m, c, R, cf)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		k = c
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 17
		goto a
	}
	dq = my
	goto b5
b6:
	fA = dq
	goto b7
b8:
	fB = mA
	goto b9
ca:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(g == 18) != 0 {
		goto eI
	}
eJ:
	goto cb
eI:
	fC = 1
	m.StepsLeft = b - 1
	Fn2039(m, am, R, fC)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == fC {
		k = dq
		l = cf
		n = R
		o = bc
		p = bd
		q = be
		r = H
		s = bf
		t = bg
		u = d
		v = j
		w = O
		x = 18
		goto a
	}
	goto eJ
cc:
	m.G0 = B - -64
	goto cd
}
func Fn2445(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, fA, fB, fC, fD, fE, h, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, fQ, fR, w, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, fS, fT, fU, fV, fW, fX, fY, dh, fZ, f0, f1, f2, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, bN, dr, ds, dt, bO, bP, du, dv, dw, dx int32
	var f3, dy, bQ, f4, dz, dA, dB, dC, dD, dE, dF, c, dG, bR, bS, bT int32
	var bU, t, aO, W, X, K, aP, bV, aQ, f5, f6, aR, f7, dH, dI, dJ int32
	var dK, dL, dM, Y, Z, d, aa, aS, f8, f9, aT, ga, dN, dO, bW, gb int32
	var aU, gc, dP, aV, gd, dQ, bX, aW, ge, ab, gf, bY, bZ, b0, b1, b2 int32
	var b3, ac, ad, aX, gg, dR, dS, gh, gi, aY, gj, dT, dU, ae, L, af int32
	var gk, gl, gm, gn, dV, gp, aZ, gq, dW, gr, N, a0, gs, u, a1, dX int32
	var dY, gt, b4, dZ, d0, b5, gu, a2, b6, gv, gw, gx, gy, q, a3, v int32
	var a4, gz, b7, gA, gB, gC, gD, gE, a5, gF, gG, gH, gI, ag, x, d1 int32
	var b8, gJ, gK, gL, gM, gN, gO, gP, a6, gQ, gR, a7, gS, ah, gT, a8 int32
	var d2, d3, gU, b9, d4, ca, ai, a9, gV, d5, gW, gX, aj, gY, ak, d6 int32
	var d7, gZ, al, g0, ba, d8, d9, g1, cb, ea, cc, bb, cd, g2, g3, eb int32
	var g4, bc, g5, ec, y, O, z, g6, g7, g8, ed, ce, g9, cf, cg, ch int32
	var ci, ha, hb, hc, hd, he, hf, bd, hg, hh, hi, ee, ef, hj, P, hk int32
	var hl, hm, hn, be, am, cj, eg, eh, ei, ho, ej, ck, A, hp, cl, bf int32
	var cm, hq, hr, hs, cn, ek, an, ht, el, em, hu, en, eo, ep, eq, er int32
	var es, et, r, s, i, e, hv, ao, eu, hw, ap, bg, hx, ev, hy, hz int32
	var hA, hB, bh, f, o, hC, Q, hD, B, hE, hF, hG, hH, hI, co, hJ int32
	var hK, hL, ew, ex, cp, hM, hN, hO, hP, hQ, hR, hS, ey, hT, ez, R int32
	var bi, hU, hV, C, eA, hW, cq, hX, eB, hY, hZ, h0, h1, eC, h2, cr int32
	var cs, h3, h4, h5, bj, h6, h7, eD, eE, bk, S, ct, eF, h8, bl, eG int32
	var eH, cu, h9, eI, cv, ia, ib, ic, id, ie, bm, ig, ih, ii, ij, aq int32
	var D, eJ, cw, ik, il, im, in, io, ip, iq, bn, ir, is, bo, it, ar int32
	var iu, bp, eK, eL, iv, cx, eM, cy, as, bq, iw, eN, ix, iy, at, iz int32
	var au, eO, eP, iA, av, iB, br, eQ, eR, iC, cz, eS, cA, bs, cB, iD int32
	var iE, eT, iF, bt, iG, eU, E, T, F, iH, iI, iJ, eV, cC, iK, cD int32
	var cE, cF, cG, iL, iM, iN, iO, iP, iQ, bu, iR, iS, iT, eW, iU, bv int32
	var iV, iW, eX, aw, iX, iY, iZ, i0, i1, i2, i3, cH, i4, i5, i6, eY int32
	var i7, ax, i8, eZ, i9, U, e0, ay, e1, bw, e2, ja, e3, cI, jb, jc int32
	var jd, az, G, je, e4, jf, jg, jh, cJ, ji, cK, jj, cL, jk, jl, jm int32
	var jn, jo, bx, jp, jq, jr, js, aA, H, e5, cM, jt, ju, jv, jw, jx int32
	var jy, jz, by, jA, jB, bz, jC, aB, jD, bA, e6, e7, jE, cN, e8, cO int32
	var aC, bB, jF, e9, jG, jH, aD, jI, aE, fa, fb, jJ, aF, jK, bC, fc int32
	var fd, jL, cP, fe, cQ, bD, cR, jM, jN, ff, jO, bE, jP, fg, I, V int32
	var J, jQ, jR, jS, fh, cS, jT, cT, cU, cV, cW, jU, jV, jW, jX, jY int32
	var jZ, bF, j0, j1, j2, fi, j3, fj, bG, j4, j5, fk, bH, cX, j6, j7 int32
	var bI, aG, bJ, cY, j8, cZ, fl, j9, fm, aH, bK, bL, aI, ka, kb, bM int32
	var kc, fn, kd, c0, fo, ke, p, j, k, l, kf, fp, c1, fq, fr, fs int32
	var ft, fu, c2, c3, fv, c4, kg, fw, kh, fx, ki, fy, fz, kj, aJ, aK int32
	var aL, aM, aN, kk, kl, km, kn, ko, kp, n, kq, kr, ks int32
	g = 0
	fA = m.G1
	if fA == 2 {
		goto E
	}
	w = l0
	c5 = g
	c6 = g
	c7 = g
	c8 = g
	c9 = g
	da = g
	db = g
	dc = g
	dd = g
	de = g
	df = g
	dg = g
F:
	fS = m.G1
	if fS == 2 {
		goto G
	}
	dh = g
H:
	fZ = m.G1
	if fZ == 0 {
		goto I
	}
	di = c8
	dj = da
	dk = db
	dl = dc
	dm = dd
J:
	dn = w
	do = c5
	dp = c6
	dq = c7
	bN = di
	dr = c9
	ds = dj
	dt = dk
	bO = dl
	bP = dm
	du = dh
	dv = de
	dw = df
	dx = dg
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = m.G1
	if f3 == 0 {
		goto L
	}
	dB = do
	dC = bN
	dD = dv
	dE = dw
	dF = dx
M:
	c = dn
	dG = dB
	bR = dp
	bS = dq
	bT = dC
	bU = dr
	t = ds
	aO = dt
	W = bO
	X = bP
	K = du
	aP = dD
	bV = dE
	aQ = dF
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = m.G1
	if f5 == 0 {
		goto O
	}
	aR = dG
P:
	f7 = m.G1
	if f7 == 0 {
		goto Q
	}
	dJ = aR
	dK = bR
	dL = bT
R:
	dM = dJ
	Y = dK
	Z = bS
	d = dL
	aa = bU
	aS = aO
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = m.G1
	if f8 == 0 {
		goto T
	}
	aT = dM
U:
	ga = m.G1
	if ga == 0 {
		goto V
	}
	bW = aT
W:
	gb = m.G1
	if gb == 0 {
		goto X
	}
	b3 = bW
	ac = Y
	ad = Z
	aX = aa
Y:
	gg = m.G1
	dR = 0
	if base.B2i32(gg == dR)|base.B2i32(K == dR) != 0 {
		goto Z
	}
	aY = b3
aa:
	gj = m.G1
	if aY != 0 {
		goto ab
	}
	dT = 1
ac:
	if dT == 0 {
		p = aY
		j = ac
		k = ad
		l = aX
		goto a
	}
	dU = aY
	ae = ac
	L = ad
	af = aX
ad:
	gk = m.G1
	if gk == 0 {
		goto ae
	}
	aZ = dU
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	q = aZ
	a3 = ae
	v = L
	a4 = af
ah:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(K == 1) != 0 {
		goto ai
	}
	P = a3
aj:
	hk = m.G1
	if hk == 0 {
		goto ak
	}
	eq = q
	er = P
	es = v
	et = a4
al:
	r = eq
	s = er
	i = es
	e = et
b:
	hv = m.G1
	if hv == 0 {
		goto am
	}
	ap = r
	bg = s
an:
	hx = m.G1
	if hx == 0 {
		goto ao
	}
	bh = ap
	f = bg
	o = i
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	Q = bh
ar:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(K == 2) != 0 {
		goto as
	}
	ax = Q
at:
	i8 = m.G1
	if i8 == 0 {
		goto au
	}
	eZ = ax
av:
	i9 = m.G1
	if i9 == 0 {
		goto aw
	}
	az = eZ
	G = e
ax:
	je = m.G1
	if az != 0 {
		goto ay
	}
	e4 = 1
az:
	if e4 != 0 {
		goto aA
	}
	cK = az
aB:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(K == 4) != 0 {
		goto aC
	}
	fj = cK
aD:
	bG = fj
aE:
	j4 = m.G1
	if j4 == 0 {
		goto aF
	}
	fk = bG
aG:
	bH = fk
	cX = G
p:
	j6 = m.G1
	if j6 == 0 {
		goto aH
	}
	aH = bH
	bK = f
	bL = o
	aI = cX
k:
	ka = m.G1
	if ka == 0 {
		goto aI
	}
	p = aH
	j = bK
	k = bL
	l = aI
a:
	kf = m.G1
	if kf == 0 {
		goto aJ
	}
	fs = p
	ft = d
aK:
	fu = fs
	c2 = j
	c3 = k
	fv = ft
	c4 = l
aL:
	kg = m.G1
	if kg == 0 {
		goto aM
	}
aN:
	kh = m.G1
	if kh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 52
	fE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fP = *(*int32)(unsafe.Add(a, uint32(h)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = fF
	c5 = fR
	c6 = fG
	c7 = fH
	c8 = fI
	c9 = fJ
	da = fK
	db = fL
	dc = fM
	dd = fN
	de = fO
	df = fP
	dg = fQ
	goto F
c:
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = aN
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 4
	kp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aQ
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 52
	m.StepsLeft = b
	return 0
G:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	dh = fY
	goto H
I:
	f0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+25)))
	di = f2
	dj = f0
	dk = f1
	dl = w + 72
	dm = w + 28
	goto J
L:
	dy = 1
	bQ = bN&255 - dy
	f4 = *(*int32)(unsafe.Add(a, uint32(bP+bQ<<2)))
	dz = bO + bQ<<(uint(dy)%32)
	dA = int32(*(*int16)(unsafe.Add(a, uint32(dz))))
	dB = dz
	dC = bQ
	dD = f4
	dE = base.B2i32(dA != -2)
	dF = dA
	goto M
O:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aR = base.B2i32(f6 <= aO)
	goto P
Q:
	if aR != 0 {
		fu = aR
		c2 = bR
		c3 = bS
		fv = bT
		c4 = bU
		goto aL
	}
	dH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dI = aO * 48
	dJ = dH
	dK = dI
	dL = dH + dI
	goto R
T:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = base.B2i32(aP != f9)
	goto U
V:
	if aT != 0 {
		p = aT
		j = Y
		k = Z
		l = aa
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = base.B2i32(aQ != dN)
	if aQ != dN {
		p = dO
		j = Y
		k = Z
		l = aa
		goto a
	}
	bW = dO
	goto W
X:
	if bV != 0 {
		dU = bW
		ae = Y
		L = Z
		af = aa
		goto ad
	}
	aU = 0
	gc = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	if dP == aU {
		bX = aU
		goto q
	}
	aV = dP
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+5)))
	if gd&32 == 0 {
		bX = aV
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if dQ != 0 {
		aV = dQ
		goto aP
	}
	bX = 0
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ge = base.B2i32(aW == 0)
	if aW == 0 {
		b0 = aW
		b1 = aU
		b2 = ge
		goto r
	}
	ab = aW
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	bY = gf & 32
	if bY == 0 {
		goto aR
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if bZ != 0 {
		ab = bZ
		goto aQ
	}
	b0 = bZ
	b1 = aU
	b2 = bY
r:
	b3 = b0
	ac = b1
	ad = bX
	aX = b2
	goto Y
aR:
	b0 = ab
	b1 = ab
	b2 = bY
	goto r
Z:
	dS = 0
	m.StepsLeft = b - 1
	gh = Fn2391(m, dS, ad, ac, aP)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		aJ = b3
		aK = ac
		aL = ad
		aM = aX
		aN = dS
		goto c
	}
	aY = gh
	goto aa
ab:
	dT = gj
	goto ac
ae:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 2 <= uint32(gl) {
		goto aS
	}
aT:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	aZ = base.B2i32(gp&8 == 0)
	goto af
aS:
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+4)))
	dV = gn & 1
	if dV != 0 {
		p = dV
		j = ae
		k = L
		l = af
		goto a
	}
	goto aT
ag:
	if aZ != 0 {
		r = aZ
		s = ae
		i = L
		e = af
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	gr = base.B2i32(10 < uint32(dW))
	if 10 < uint32(dW) {
		r = gr
		s = ae
		i = L
		e = af
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	gs = base.B2i32(a0 == 0)
	if a0 == 0 {
		r = a0
		s = gs
		i = L
		e = N
		goto b
	}
	u = a0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a1&532480 == 0 {
		goto aV
	}
	dX = 0
	dY = base.B2i32(a1&524288 == dX)
	if dY == dX {
		goto aW
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if b4 != 114 {
		a2 = b4
		goto s
	}
	dZ = b4
	d0 = u + 12
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if b5 != 0 {
		u = b5
		goto aU
	}
	r = b5
	s = dZ
	i = a1
	e = N
	goto b
s:
	b6 = a1 & 32
	if b6 != 0 {
		r = u
		s = a2
		i = b6
		e = N
		goto b
	}
	gv = base.B2i32(a2&255 != 168)
	if a2&255 != 168 {
		r = u
		s = gv
		i = b6
		e = N
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	q = u
	a3 = gy
	v = gw
	a4 = N
	goto ah
aV:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a2 = gu
	goto s
aW:
	gt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dZ = dY
	d0 = gt + 8
	goto aX
ai:
	b7 = 0
	gA = m.G1
	if gA == 2 {
		goto aY
	}
	ag = a3
	x = a4
	d1 = b7
	b8 = b7
aZ:
	gJ = m.G1
	if gJ == 2 {
		goto a0
	}
	a6 = b7
a1:
	gQ = m.G1
	if gQ == 0 {
		goto a2
	}
	a7 = d1
a3:
	gS = m.G1
	if gS == 0 {
		goto a4
	}
	ca = x
	ai = a7
	a9 = b8
a5:
	gV = m.G1
	d5 = 0
	if base.B2i32(gV == d5)|base.B2i32(a6 == d5) != 0 {
		goto a6
	}
	aj = ca
a7:
	gY = m.G1
	if gY == 0 {
		goto a8
	}
	ak = aj
	d6 = ai
	d7 = a9
a9:
	gZ = m.G1
	if gZ == 0 {
		goto ba
	}
	cc = ak
	bb = d6
	cd = d7
bb:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bc
	}
	bc = cc
bd:
	g5 = m.G1
	if bc != 0 {
		goto be
	}
	ec = 1
bf:
	if ec == 0 {
		ce = bc
		goto t
	}
	y = bc
	O = bb
	z = cd
d:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(a6 == 2) != 0 {
		goto bg
	}
	ed = y
bh:
	ce = ed
t:
	g9 = m.G1
	if g9 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ef = 1
	hj = m.G1
	if hj == ef {
		aJ = q
		aK = a3
		aL = v
		aM = a4
		aN = ef
		goto c
	}
	P = ee
	goto aj
aY:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(a5)))
	gG = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ag = gF
	x = gI
	d1 = gG
	b8 = gH
	goto aZ
l:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ci
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ag
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ch
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	ee = 0
	goto u
a0:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	a6 = gP
	goto a1
a2:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	a7 = base.B2i32(gR&4 == 0)
	goto a3
a4:
	if a7 != 0 {
		ak = x
		d6 = a7
		d7 = b8
		goto a9
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+5)))
	if gT&2 != 0 {
		goto bj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d2 = 0
	d3 = base.B2i32(a8 == d2)
	if d3 == d2 {
		goto bk
	}
	d4 = d3
bl:
	ca = d4
	ai = ah
	a9 = a8
	goto a5
bj:
	y = x
	O = ah
	z = ah
	goto d
bk:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+5)))
	b9 = gU & 2
	if b9 != 0 {
		y = b9
		O = ah
		z = a8
		goto d
	}
	d4 = b9
	goto bl
a6:
	m.StepsLeft = b - 1
	gW = Fn1801(m, ag, ai)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cf = ca
		cg = ai
		ch = a9
		ci = 0
		goto l
	}
	aj = gW
	goto a7
a8:
	if aj == 0 {
		y = aj
		O = ai
		z = a9
		goto d
	}
	ce = aj
	goto t
ba:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+5)))
	if g0&2 != 0 {
		goto bm
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	d8 = 0
	d9 = base.B2i32(ba == d8)
	if d9 == d8 {
		goto bn
	}
	ea = d9
bo:
	cc = ea
	bb = al
	cd = ba
	goto bb
bm:
	y = ak
	O = al
	z = al
	goto d
bn:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	cb = g1 & 2
	if cb != 0 {
		y = cb
		O = al
		z = ba
		goto d
	}
	ea = cb
	goto bo
bc:
	m.StepsLeft = b - 1
	g3 = Fn1801(m, ag, bb)
	a = m.M
	b = m.StepsLeft
	eb = 1
	g4 = m.G1
	if g4 == eb {
		cf = cc
		cg = bb
		ch = cd
		ci = eb
		goto l
	}
	bc = g3
	goto bd
be:
	ec = g5
	goto bf
bg:
	m.StepsLeft = b - 1
	g7 = Fn1801(m, ag, z)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		cf = y
		cg = O
		ch = z
		ci = 2
		goto l
	}
	ed = g7
	goto bh
bi:
	ee = ce
	goto u
ak:
	if P == 0 {
		ck = v
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if hl == 1095 {
		ck = v
		goto m
	}
	hm = base.B2i32(v == 0)
	if v == 0 {
		r = q
		s = P
		i = v
		e = hm
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(P)))
	be = hn
	am = v
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cj == eg {
		goto bq
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[35]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[35]))))
	ho = base.B2i32(eh != ei)
	if eh != ei {
		r = q
		s = be
		i = am
		e = ho
		goto b
	}
br:
	ej = 1
	be = be + ej
	am = am + ej
	goto bp
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if A == 0 {
		goto bs
	}
	hp = *(*int32)(unsafe.Add(a, uint32(q)+28))
	cl = W
	bf = X
	cm = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hq == hp {
		goto bu
	}
bv:
	cn = cm + 1
	if A != cn {
		cl = cl + 2
		bf = bf + 4
		cm = cn
		goto bt
	}
	el = cn
bw:
	em = 1
	hu = A + em
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(hu)
	en = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(X+A<<2))) = en
	eo = W + A<<(uint(em)%32)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	*(*uint16)(unsafe.Add(a, uint32(eo))) = uint16(ep)
	eq = ep
	er = eo
	es = en
	et = el
	goto al
bq:
	if cj != 0 {
		goto br
	}
	ck = am
	goto m
v:
	ht = base.B2i32(A != an)
	if A != an {
		r = q
		s = ht
		i = ek
		e = an
		goto b
	}
	el = an
	goto bw
bs:
	ek = ck
	an = 0
	goto v
bu:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(q)+32)))
	if hr == hs {
		ek = bf
		an = cm
		goto v
	}
	goto bv
am:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hw = base.B2i32(ao&eu == 0)
	if ao&eu == 0 {
		p = ao
		j = hw
		k = i
		l = e
		goto a
	}
	ap = ao
	bg = ao & 256
	goto an
ao:
	if bg != 0 {
		aH = ap
		bK = bg
		bL = i
		aI = e
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = base.B2i32(ev == 0)
	if ev == 0 {
		aH = ap
		bK = hy
		bL = i
		aI = e
		goto k
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	bh = base.B2i32(ap&1 == 0)
	f = hz
	o = hB
	goto ap
aq:
	if bh != 0 {
		eZ = bh
		goto av
	}
	Q = f & 255
	goto ar
as:
	B = 0
	hE = m.G1
	if hE == 2 {
		goto bx
	}
	ew = B
	ex = B
	cp = o
by:
	hM = m.G1
	if hM == 2 {
		goto bz
	}
	ey = B
bA:
	hT = m.G1
	if hT == 0 {
		goto bB
	}
	eE = d
	bk = ew
	S = B
	ct = ex
	eF = B
bC:
	h8 = m.G1
	if h8 == 0 {
		goto bD
	}
bE:
	h9 = m.G1
	eI = 0
	if base.B2i32(h9 == eI)|base.B2i32(ey == eI) != 0 {
		goto bF
	}
	bv = bk
bG:
	iV = m.G1
	if iV != 0 {
		goto bH
	}
	if bv == 0 {
		aw = 17924893
		goto i
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bv)))
	eX = iW
bI:
	aw = eX
i:
	iX = m.G1
	if iX == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i7 = m.G1
	if i7 == 1 {
		aJ = Q
		aK = f
		aL = o
		aM = e
		aN = 2
		goto c
	}
	ax = eY
	goto at
bx:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(co)))
	hK = *(*int32)(unsafe.Add(a, uint32(co)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(co)+8))
	ew = hK
	ex = hL
	cp = hJ
	goto by
bK:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cp
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(cH)+8)) = ct
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	eY = 0
	goto w
bz:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ey = hS
	goto bA
bB:
	ez = m.G0
	R = ez + -64
	m.G0 = R
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+5)))
	if hU&16 != 0 {
		goto bL
	}
	bj = bi
bM:
	h6 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	m.StepsLeft = b - 1
	h7 = Fn2311(m, h6)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	eE = eD
	bk = bj
	S = h7
	ct = R
	eF = base.B2i32(eD == 0)
	goto bC
bL:
	hV = 54
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(hV)
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if eA == 176 {
		goto bN
	}
	cq = eA
bO:
	if cq != 177 {
		goto bP
	}
	eB = C
bQ:
	hY = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if hZ < 2 {
		cr = C
		cs = B
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eC = h1 - 1
	h2 = *(*int32)(unsafe.Add(a, uint32(h0+eC<<4+8)))
	cr = h2
	cs = eC
x:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cr
	h3 = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4+cs<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = h5
	bj = ez + -52
	goto bM
bN:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	cq = hW
	goto bO
bP:
	if cq != 139 {
		cr = C
		cs = B
		goto x
	}
	hX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eB = hX
	goto bQ
bD:
	if eF == 0 {
		goto bR
	}
	if S == 0 {
		goto e
	}
	cu = S
bS:
	if cu < 66 {
		goto e
	}
	if cu != 66 {
		goto bT
	}
	if Q != 66 {
		aw = 0
		goto i
	}
e:
	goto bE
bR:
	m.StepsLeft = b - 1
	bl = Fn2311(m, eE)
	a = m.M
	b = m.StepsLeft
	if S < 65 {
		goto y
	}
	if bl < 65 {
		goto y
	}
	eG = 67
	if base.B2i32(uint32(bl) < uint32(eG))&base.B2i32(uint32(S) < uint32(eG)) != 0 {
		goto e
	}
	if 66 < base.I32_extend8_s(Q) {
		goto e
	}
	aw = 0
	goto i
y:
	if bl < 65 {
		goto bU
	}
	eH = bl
bV:
	cu = eH | 64
	goto bS
bU:
	eH = S
	goto bV
bT:
	if 66 < base.I32_extend8_s(Q) {
		goto e
	}
	aw = 0
	goto i
bF:
	cv = 0
	ia = m.G1
	if ia == 2 {
		goto bW
	}
	aq = cp
	D = bk
	eJ = cv
	cw = cv
bX:
	ik = m.G1
	if ik == 2 {
		goto bY
	}
	bn = cv
bZ:
	ir = m.G1
	if ir == 0 {
		goto b0
	}
	bo = eJ
b1:
	it = m.G1
	if it == 0 {
		goto b2
	}
	cy = D
	as = bo
	bq = cw
b3:
	iw = m.G1
	eN = 0
	if base.B2i32(iw == eN)|base.B2i32(bn == eN) != 0 {
		goto b4
	}
	at = cy
b5:
	iz = m.G1
	if iz == 0 {
		goto b6
	}
	au = at
	eO = as
	eP = bq
b7:
	iA = m.G1
	if iA == 0 {
		goto b8
	}
	cA = au
	bs = eO
	cB = eP
b9:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(bn == 1) != 0 {
		goto ca
	}
	bt = cA
cb:
	iG = m.G1
	if bt != 0 {
		goto cc
	}
	eU = 1
cd:
	if eU == 0 {
		cC = bt
		goto z
	}
	E = bt
	T = bs
	F = cB
f:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bn == 2) != 0 {
		goto ce
	}
	eV = E
cf:
	cC = eV
z:
	iK = m.G1
	if iK == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iU = m.G1
	if iU == 1 {
		goto bK
	}
	bv = eW
	goto bG
bW:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(bm)))
	ih = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aq = ig
	D = ij
	eJ = ih
	cw = ii
	goto bX
n:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = cG
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = aq
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cF
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 16
	eW = 0
	goto A
bY:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bn = iq
	goto bZ
b0:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	bo = base.B2i32(is&4 == 0)
	goto b1
b2:
	if bo != 0 {
		au = D
		eO = bo
		eP = cw
		goto b7
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)+16))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+5)))
	if iu&2 != 0 {
		goto ch
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eK = 0
	eL = base.B2i32(bp == eK)
	if eL == eK {
		goto ci
	}
	eM = eL
cj:
	cy = eM
	as = ar
	bq = bp
	goto b3
ch:
	E = D
	T = ar
	F = ar
	goto f
ci:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+5)))
	cx = iv & 2
	if cx != 0 {
		E = cx
		T = ar
		F = bp
		goto f
	}
	eM = cx
	goto cj
b4:
	m.StepsLeft = b - 1
	ix = Fn1801(m, aq, as)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		cD = cy
		cE = as
		cF = bq
		cG = 0
		goto n
	}
	at = ix
	goto b5
b6:
	if at == 0 {
		E = at
		T = as
		F = bq
		goto f
	}
	cC = at
	goto z
b8:
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(av)+5)))
	if iB&2 != 0 {
		goto ck
	}
	br = *(*int32)(unsafe.Add(a, uint32(au)+16))
	eQ = 0
	eR = base.B2i32(br == eQ)
	if eR == eQ {
		goto cl
	}
	eS = eR
cm:
	cA = eS
	bs = av
	cB = br
	goto b9
ck:
	E = au
	T = av
	F = av
	goto f
cl:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(br)+5)))
	cz = iC & 2
	if cz != 0 {
		E = cz
		T = av
		F = br
		goto f
	}
	eS = cz
	goto cm
ca:
	m.StepsLeft = b - 1
	iE = Fn1801(m, aq, bs)
	a = m.M
	b = m.StepsLeft
	eT = 1
	iF = m.G1
	if iF == eT {
		cD = cA
		cE = bs
		cF = cB
		cG = eT
		goto n
	}
	bt = iE
	goto cb
cc:
	eU = iG
	goto cd
ce:
	m.StepsLeft = b - 1
	iI = Fn1801(m, aq, F)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		cD = E
		cE = T
		cF = F
		cG = 2
		goto n
	}
	eV = iI
	goto cf
cg:
	eW = cC
	goto A
bH:
	eX = bv
	goto bI
bJ:
	m.G0 = ct - -64
	eY = aw
	goto w
au:
	if ax != 0 {
		bH = ax
		cX = e
		goto p
	}
	p = ax
	j = f
	k = o
	l = e
	goto a
aw:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	e0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	ay = Fn2311(m, e0)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if e1 != 0 {
		goto cn
	}
	if ay == 0 {
		goto g
	}
	cI = ay
co:
	if cI < 66 {
		goto g
	}
	if cI != 66 {
		goto cp
	}
	jc = base.B2i32(f != 66)
	if f != 66 {
		p = jc
		j = f
		k = o
		l = U
		goto a
	}
g:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	az = base.B2i32(jd != 177)
	G = U
	goto ax
cn:
	m.StepsLeft = b - 1
	bw = Fn2311(m, e1)
	a = m.M
	b = m.StepsLeft
	if ay < 65 {
		goto B
	}
	if bw < 65 {
		goto B
	}
	e2 = 67
	if base.B2i32(uint32(ay) < uint32(e2))&base.B2i32(uint32(bw) < uint32(e2)) != 0 {
		goto g
	}
	ja = base.B2i32(f <= 66)
	if f <= 66 {
		p = ja
		j = f
		k = o
		l = U
		goto a
	}
	goto g
B:
	if bw < 65 {
		goto cq
	}
	e3 = bw
cr:
	cI = e3 | 64
	goto co
cq:
	e3 = ay
	goto cr
cp:
	jb = base.B2i32(f <= 66)
	if f <= 66 {
		p = jb
		j = f
		k = o
		l = U
		goto a
	}
	goto g
ay:
	e4 = je
	goto az
aA:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(K == 3) != 0 {
		goto cs
	}
	cJ = az
ct:
	ji = m.G1
	if ji == 0 {
		bG = cJ
		goto aE
	}
	cK = cJ
	goto aB
cs:
	m.StepsLeft = b - 1
	jg = Fn1799(m, o, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		aJ = az
		aK = f
		aL = o
		aM = G
		aN = 3
		goto c
	}
	cJ = jg
	goto ct
aC:
	cL = 0
	jk = m.G1
	if jk == 2 {
		goto cu
	}
	aA = o
	H = G
	e5 = cL
	cM = cL
cv:
	jt = m.G1
	if jt == 2 {
		goto cw
	}
	by = cL
cx:
	jA = m.G1
	if jA == 0 {
		goto cy
	}
	bz = e5
cz:
	jC = m.G1
	if jC == 0 {
		goto cA
	}
	cO = H
	aC = bz
	bB = cM
cB:
	jF = m.G1
	e9 = 0
	if base.B2i32(jF == e9)|base.B2i32(by == e9) != 0 {
		goto cC
	}
	aD = cO
cD:
	jI = m.G1
	if jI == 0 {
		goto cE
	}
	aE = aD
	fa = aC
	fb = bB
cF:
	jJ = m.G1
	if jJ == 0 {
		goto cG
	}
	cQ = aE
	bD = fa
	cR = fb
cH:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(by == 1) != 0 {
		goto cI
	}
	bE = cQ
cJ:
	jP = m.G1
	if bE != 0 {
		goto cK
	}
	fg = 1
cL:
	if fg == 0 {
		cS = bE
		goto C
	}
	I = bE
	V = bD
	J = cR
h:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(by == 2) != 0 {
		goto cM
	}
	fh = I
cN:
	cS = fh
C:
	jT = m.G1
	if jT == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	j3 = m.G1
	if j3 == 1 {
		aJ = cK
		aK = f
		aL = o
		aM = G
		aN = 4
		goto c
	}
	fj = fi
	goto aD
cu:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 16
	jo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bx)))
	jq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	js = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aA = jp
	H = js
	e5 = jq
	cM = jr
	goto cv
o:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = cW
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aA
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cV
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	fi = 0
	goto D
cw:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	by = jz
	goto cx
cy:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+5)))
	bz = base.B2i32(jB&4 == 0)
	goto cz
cA:
	if bz != 0 {
		aE = H
		fa = bz
		fb = cM
		goto cF
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+16))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	if jD&2 != 0 {
		goto cP
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e6 = 0
	e7 = base.B2i32(bA == e6)
	if e7 == e6 {
		goto cQ
	}
	e8 = e7
cR:
	cO = e8
	aC = aB
	bB = bA
	goto cB
cP:
	I = H
	V = aB
	J = aB
	goto h
cQ:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	cN = jE & 2
	if cN != 0 {
		I = cN
		V = aB
		J = bA
		goto h
	}
	e8 = cN
	goto cR
cC:
	m.StepsLeft = b - 1
	jG = Fn1801(m, aA, aC)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		cT = cO
		cU = aC
		cV = bB
		cW = 0
		goto o
	}
	aD = jG
	goto cD
cE:
	if aD == 0 {
		I = aD
		V = aC
		J = bB
		goto h
	}
	cS = aD
	goto C
cG:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+5)))
	if jK&2 != 0 {
		goto cS
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	fc = 0
	fd = base.B2i32(bC == fc)
	if fd == fc {
		goto cT
	}
	fe = fd
cU:
	cQ = fe
	bD = aF
	cR = bC
	goto cH
cS:
	I = aE
	V = aF
	J = aF
	goto h
cT:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+5)))
	cP = jL & 2
	if cP != 0 {
		I = cP
		V = aF
		J = bC
		goto h
	}
	fe = cP
	goto cU
cI:
	m.StepsLeft = b - 1
	jN = Fn1801(m, aA, bD)
	a = m.M
	b = m.StepsLeft
	ff = 1
	jO = m.G1
	if jO == ff {
		cT = cQ
		cU = bD
		cV = cR
		cW = ff
		goto o
	}
	bE = jN
	goto cJ
cK:
	fg = jP
	goto cL
cM:
	m.StepsLeft = b - 1
	jR = Fn1801(m, aA, J)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		cT = I
		cU = V
		cV = J
		cW = 2
		goto o
	}
	fh = jR
	goto cN
cO:
	fi = cS
	goto D
aF:
	if bG != 0 {
		j5 = *(*int32)(unsafe.Add(a, uint32(bG)))
		fk = j5
		goto aG
	}
	bH = 17924893
	cX = G
	goto p
aH:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = bH
	aG = j7
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bJ == cY {
		goto cW
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[35]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[35]))))
	j9 = base.B2i32(cZ != fl)
	if cZ != fl {
		p = bI
		j = j9
		k = aG
		l = cZ
		goto a
	}
cX:
	fm = 1
	bI = bI + fm
	aG = aG + fm
	goto cV
cW:
	if bJ != 0 {
		goto cX
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	aH = j8
	bK = bJ
	bL = aG
	aI = cY
	goto k
aI:
	if aH&130 == 0 {
		goto j
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(kb)+16))
	if bM == 0 {
		goto j
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if kc != 168 {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(X)))
	kd = *(*int32)(unsafe.Add(a, uint32(bM)+28))
	if fn != kd {
		goto j
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+32)))
	ke = base.B2i32(c0 == fo)
	if c0 == fo {
		p = ke
		j = c0
		k = fn
		l = aI
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aS + 1
	m.StepsLeft = b
	return d
aJ:
	fp = d + 48
	c1 = aS + 1
	fq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fr = base.B2i32(c1 < fq)
	if c1 < fq {
		dM = fr
		Y = j
		Z = k
		d = fp
		aa = l
		aS = c1
		goto S
	}
	fs = fr
	ft = fp
	goto aK
aM:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fw != 0 {
		dG = fu
		bR = c2
		bS = c3
		bT = fv
		bU = c4
		t = fw
		aO = 0
		goto N
	}
	goto aN
aO:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	fy = base.B2i32(uint32(fx) < uint32(ki))
	if fy != 0 {
		fz = fx + 1
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(fz)
		kj = *(*int32)(unsafe.Add(a, uint32(c)))
		dn = c
		do = fy
		dp = c2
		dq = c3
		bN = fz
		dr = c4
		ds = kj
		dt = 0
		bO = W
		bP = X
		du = K
		dv = aP
		dw = bV
		dx = aQ
		goto K
	}
	m.StepsLeft = b
	return 0
}
func Fn2456(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, c3, c4, c5, c6, c7, u, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, W, aQ, aR, aS, aT, bf, aU, bg, bh, aV, di, dj, dk, dl, dm int32
	var dn, do, i, dp, dq, bi, dr, X, D, Y, ds, bj, dt, bk, bl, aW int32
	var du, bm, dv, dw, bn, bo, b, dx, aX, dy, bp, d, bq, Z, aa, E int32
	var j, dz, dA, az, dB, dC, br, dD, bs, dE, bt, dF, dG, aA, ab, ac int32
	var dH, bu, dI, bv, dJ, bw, dK, aY, dL, aB, dM, bx, ad, by, bz, bA int32
	var bB, bC, dN, bD, dO, dP, aC, ae, af, dQ, bE, dR, bF, dS, dT, aZ int32
	var dU, aD, dV, bG, ag, bH, bI, bJ, bK, dW, dX, bL, dY, dZ, ah, I int32
	var ai, aj, d0, bM, d1, d2, d3, a0, d4, a1, d5, bN, J, bO, bP, bQ int32
	var bR, bS, a2, d6, a3, d7, bT, bU, d8, a4, bV, aE, ak, al, K, d9 int32
	var bW, ea, bX, eb, bY, bZ, a5, ec, ed, ee, L, N, aF, ef, b0, eg int32
	var O, am, eh, b1, ei, ej, ek, a6, el, a7, em, b2, P, b3, b4, b5 int32
	var b6, b7, an, en, b8, eo, ep, f, g, aG, eq, b9, er, es, et, ca int32
	var eu, cb, ev, F, ew, cc, ex, ey, ez, eA, eB, aH, eC, eD, aI, eE int32
	var eF, eG, a8, eH, eI, cd, eJ, eK, ce, cf, cg, ch, aJ, eL, eM, ao int32
	var eN, eO, eP, ci, cj, eQ, eR, eS, ck, cl, cm, eT, cn, co, Q, R int32
	var eU, eV, cp, eW, eX, ap, S, aq, ar, eY, cq, eZ, e0, e1, a9, e2 int32
	var ba, e3, cr, T, cs, ct, cu, cv, cw, as, e4, cx, e5, e6, aK, G int32
	var at, e7, cy, e8, cz, e9, fa, bb, fb, aL, fc, cA, au, cB, av, aw int32
	var cC, cD, fd, cE, fe, ff, U, t, ax, fg, cF, fh, fi, fj, bc, fk int32
	var bd, fl, cG, V, cH, cI, cJ, cK, v, fm, cL, fn, fo, h, e, aM int32
	var fp, cM, fq, fr, fs, cN, ft, cO, fu, H, fv, cP, fw, fx, fy, fz int32
	var fA, aN, fB, fC, aO, fD, fE, fF, be, fG, fH, cQ, fI, fJ, cR, cS int32
	var cT, cU, aP, fK, fL, ay, fM, fN, fO, cV, cW, fP, fQ, fR, cX, cY int32
	var cZ, fS, c0, c1, w, x, y, z, A, fT, c2, k, l, n, o, p int32
	var q, r, s, fU, fV, fW, fX, fY, fZ, B, f0, f1, f2 int32
	_, _, _, _ = eI, eJ, fH, fI
	C = 0
	c3 = m.G1
	if c3 == 2 {
		goto f
	}
	W = l0
	aQ = l1
	aR = C
	aS = C
	aT = C
	bf = C
	aU = C
	bg = C
	bh = C
	aV = C
g:
	di = m.G1
	if di == 2 {
		goto h
	}
	i = C
i:
	dp = m.G1
	if dp == 0 {
		goto j
	}
	X = bf
	D = bg
	Y = bh
k:
	ds = m.G1
	if ds == 0 {
		goto l
	}
	aW = W
m:
	du = m.G1
	bm = 0
	if base.B2i32(du == bm)|base.B2i32(i == bm) != 0 {
		goto n
	}
	bn = X
o:
	bo = aW
	b = bn
p:
	dx = m.G1
	if dx != 0 {
		goto q
	}
	aX = base.B2i32(Y == 0)
r:
	dy = m.G1
	if dy == 0 {
		goto s
	}
	bp = aX
t:
	d = bp
	bq = aR
	Z = aS
	aa = aT
	E = aU
	j = aV
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = m.G1
	if dz == 0 {
		goto v
	}
	az = bq
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	aA = az
	ab = Z
	ac = aa
y:
	dH = m.G1
	if ac != 0 {
		goto z
	}
	bu = 1
A:
	if bu != 0 {
		goto B
	}
	aB = aA
C:
	dM = m.G1
	if dM == 0 {
		goto D
	}
	bz = aB
	bA = ac
E:
	bB = bz
	bC = bA
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	aC = bB
	ae = ab
	af = bC
H:
	dQ = m.G1
	if af != 0 {
		goto I
	}
	bE = 1
J:
	if bE != 0 {
		goto K
	}
	aD = aC
L:
	dV = m.G1
	if dV == 0 {
		goto M
	}
	bH = aD
	bI = af
N:
	bJ = bH
	bK = bI
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	ah = bJ
	I = ae
	ai = bK
	aj = E
Q:
	d0 = m.G1
	if aj != 0 {
		goto R
	}
	bM = 1
S:
	if bM != 0 {
		goto T
	}
	a1 = ah
U:
	d5 = m.G1
	if d5 == 0 {
		goto V
	}
	bP = I
	bQ = aj
W:
	bR = a1
	bS = bP
	a2 = bQ
X:
	d6 = m.G1
	if d6 == 0 {
		goto Y
	}
	aE = bR
	ak = bS
	al = ai
	K = a2
d:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	L = aE
	N = ak
	aF = al
aa:
	ef = m.G1
	if ef == 0 {
		goto ab
	}
	O = aF
	am = K
ac:
	eh = m.G1
	if am != 0 {
		goto ad
	}
	b1 = 1
ae:
	if b1 != 0 {
		goto af
	}
	a7 = L
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	b4 = O
	b5 = am
ai:
	b6 = a7
	b7 = b4
	an = b5
aj:
	en = m.G1
	if en == 0 {
		goto ak
	}
	f = b6
	g = N
	aG = b7
al:
	eq = m.G1
	if eq == 0 {
		goto am
	}
	F = aG
an:
	ew = m.G1
	if F != 0 {
		goto ao
	}
	cc = 1
ap:
	if cc != 0 {
		goto aq
	}
ar:
	eA = m.G1
	if eA == 0 {
		goto as
	}
	aH = f
at:
	eC = m.G1
	if eC == 0 {
		goto au
	}
	aI = aH
av:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 6) != 0 {
		goto aw
	}
	a8 = aI
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	cf = a8
	cg = F
az:
	ch = cf
	aJ = cg
aA:
	eL = m.G1
	if eL == 0 {
		goto aB
	}
	ao = ch
aC:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(i == 7) != 0 {
		goto aD
	}
aE:
	eP = m.G1
	if eP == 0 {
		Q = ao
		R = aJ
		goto c
	}
	ci = ao
	cj = aJ
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	cn = ci
	co = cj
aH:
	Q = cn
	R = co
c:
	eU = m.G1
	if eU == 0 {
		goto aI
	}
	ap = Q
	S = g
	aq = R
	ar = an
aJ:
	eY = m.G1
	if ar != 0 {
		goto aK
	}
	cq = 1
aL:
	if cq != 0 {
		goto aM
	}
	ba = ap
aN:
	e3 = m.G1
	if e3 == 0 {
		goto aO
	}
	ct = S
	cu = ar
aP:
	cv = ba
	cw = ct
	as = cu
aQ:
	e4 = m.G1
	if e4 == 0 {
		goto aR
	}
	aK = cv
	G = cw
	at = aq
aS:
	e7 = m.G1
	if at != 0 {
		goto aT
	}
	cy = 1
aU:
	if cy != 0 {
		goto aV
	}
	aL = aK
aW:
	fc = m.G1
	if fc == 0 {
		goto aX
	}
	av = aL
	aw = G
	cC = at
	cD = as
aY:
	fd = m.G1
	if fd == 0 {
		goto aZ
	}
	U = cC
	t = cD
	ax = j
a0:
	fg = m.G1
	if ax != 0 {
		goto a1
	}
	cF = 1
a2:
	if cF != 0 {
		goto a3
	}
	bd = av
a4:
	fl = m.G1
	if fl == 0 {
		goto a5
	}
	cH = U
	cI = ax
a6:
	cJ = bd
	cK = cH
	v = cI
a7:
	fm = m.G1
	if fm == 0 {
		goto a8
	}
	h = cJ
	e = aw
	aM = cK
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	H = aM
bb:
	fv = m.G1
	if H != 0 {
		goto bc
	}
	cP = 1
bd:
	if cP != 0 {
		goto be
	}
bf:
	fz = m.G1
	if fz == 0 {
		goto bg
	}
	aN = h
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	aO = aN
bj:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(i == 12) != 0 {
		goto bk
	}
	be = aO
bl:
	fG = m.G1
	if fG == 0 {
		goto bm
	}
	cS = be
	cT = H
bn:
	cU = cS
	aP = cT
bo:
	fK = m.G1
	if fK == 0 {
		goto bp
	}
	ay = cU
bq:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 13) != 0 {
		goto br
	}
bs:
	fO = m.G1
	if fO == 0 {
		w = ay
		x = e
		y = aP
		z = t
		A = v
		goto b
	}
	cV = ay
	cW = aP
bt:
	fP = m.G1
	if fP == 0 {
		goto bu
	}
	c0 = cV
	c1 = cW
bv:
	w = c0
	x = e
	y = c1
	z = t
	A = v
b:
	fT = m.G1
	if fT == 0 {
		goto bw
	}
e:
	m.StepsLeft = c
	return
f:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 40
	c7 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	da = *(*int32)(unsafe.Add(a, uint32(u)+12))
	db = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+24))
	de = *(*int32)(unsafe.Add(a, uint32(u)+28))
	df = *(*int32)(unsafe.Add(a, uint32(u)+32))
	dg = *(*int32)(unsafe.Add(a, uint32(u)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = c8
	aQ = dh
	aR = c9
	aS = da
	aT = db
	bf = dc
	aU = dd
	bg = de
	bh = df
	aV = dg
	goto g
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = s
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = r
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 40
	m.StepsLeft = c
	return
h:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	i = do
	goto i
j:
	dq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(W)))
	dr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	X = dr
	D = bi
	Y = dq
	goto k
l:
	if X != 0 {
		bo = W
		b = X
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+112))
	if bj == 0 {
		goto bx
	}
	bl = bj
by:
	aW = bl
	goto m
bx:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(D)+27)))
	bk = dt | 128
	*(*uint16)(unsafe.Add(a, uint32(D)+27)) = uint16(bk)
	bl = bk
	goto by
n:
	m.StepsLeft = c - 1
	dv = Fn1764(m, D)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = aW
		l = aR
		n = aS
		o = aT
		p = X
		q = aU
		r = aV
		s = 0
		goto a
	}
	bn = dv
	goto o
q:
	aX = bo
	goto r
s:
	if aX != 0 {
		goto e
	}
	bp = Y
	goto t
v:
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	az = dA
	goto w
x:
	if az != 0 {
		aE = az
		ak = Z
		al = aa
		K = E
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+5)))
	dD = base.B2i32(br&16 == 0)
	if br&16 == 0 {
		aE = dD
		ak = Z
		al = aa
		K = E
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	dE = base.B2i32(bs == 91)
	if bs == 91 {
		aE = dE
		ak = Z
		al = aa
		K = E
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aA = bt
	ab = dG
	ac = base.B2i32(bt < dF)
	goto y
z:
	bu = dH
	goto A
B:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto bz
	}
	aY = aA
bA:
	dL = m.G1
	if dL == 0 {
		bB = aY
		bC = ac
		goto F
	}
	aB = aY
	goto C
bz:
	bv = 0
	m.StepsLeft = c - 1
	dJ = Fn1777(m, b, 76, bv, ab, bv)
	a = m.M
	c = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		k = d
		l = aA
		n = ab
		o = ac
		p = b
		q = E
		r = j
		s = bw
		goto a
	}
	aY = dJ
	goto bA
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = bx + aB*20
	by = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(ad))) = 76
	bz = ad
	bA = bx
	goto E
G:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aC = bD
	ae = dP
	af = base.B2i32(bD < dO)
	goto H
I:
	bE = dQ
	goto J
K:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 2) != 0 {
		goto bB
	}
	aZ = aC
bC:
	dU = m.G1
	if dU == 0 {
		bJ = aZ
		bK = af
		goto O
	}
	aD = aZ
	goto L
bB:
	bF = 0
	m.StepsLeft = c - 1
	dS = Fn1777(m, b, 31, ae, bF, bF)
	a = m.M
	c = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		k = d
		l = aC
		n = ae
		o = af
		p = b
		q = E
		r = j
		s = 2
		goto a
	}
	aZ = dS
	goto bC
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = bG + aD*20
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag))) = 31
	bH = ag
	bI = bG
	goto N
P:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ah = dZ
	I = bL
	ai = dX
	aj = base.B2i32(bL < dY)
	goto Q
R:
	bM = d0
	goto S
T:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(i == 3) != 0 {
		goto bD
	}
	a0 = ah
bE:
	d4 = m.G1
	if d4 == 0 {
		bR = a0
		bS = I
		a2 = aj
		goto X
	}
	a1 = a0
	goto U
bD:
	m.StepsLeft = c - 1
	d2 = Fn1777(m, b, 95, ai, 0, ah)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		k = d
		l = ah
		n = I
		o = ai
		p = b
		q = aj
		r = j
		s = 3
		goto a
	}
	a0 = d2
	goto bE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = bN + I*20
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(J))) = 95
	bP = J
	bQ = bN
	goto W
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+83)))
	if bT == 0 {
		goto bF
	}
	a4 = 18703480
	bV = bT
bG:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a3
	w = a4
	x = a3
	y = bV
	z = a2
	A = j
	goto b
bF:
	bU = a3 * 20
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a4 = bU + d8 - 40
	bV = bU
	goto bG
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bW != 0 {
		w = bW
		x = ak
		y = al
		z = K
		A = j
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if bX != 0 {
		goto bH
	}
	bY = 0
bI:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+112))
	if bZ != 0 {
		goto bJ
	}
	a5 = D
bK:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+27)))
	ed = ec | 2
	*(*uint16)(unsafe.Add(a, uint32(a5)+27)) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	L = ee
	N = bY
	aF = base.B2i32(aQ == 0)
	goto aa
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = eb
	goto bI
bJ:
	a5 = bZ
	goto bK
ab:
	if aF != 0 {
		av = L
		aw = N
		cC = aF
		cD = K
		goto aY
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	O = b0
	am = base.B2i32(b0 < eg)
	goto ac
ad:
	b1 = eh
	goto ae
af:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 4) != 0 {
		goto bL
	}
	a6 = L
bM:
	el = m.G1
	if el == 0 {
		b6 = a6
		b7 = O
		an = am
		goto aj
	}
	a7 = a6
	goto ag
bL:
	m.StepsLeft = c - 1
	ej = Fn1777(m, b, 169, L, N, 0)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = d
		l = L
		n = N
		o = O
		p = b
		q = am
		r = j
		s = 4
		goto a
	}
	a6 = ej
	goto bM
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = b2 + O*20
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(P))) = 169
	b4 = P
	b5 = b2
	goto ai
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+83)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+44))
	f = b8
	g = ep
	aG = base.B2i32(eo == 0)
	goto al
am:
	if aG != 0 {
		ci = f
		cj = aG
		goto aF
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	er = base.B2i32(b9&16 == 0)
	if b9&16 == 0 {
		Q = f
		R = er
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(es) <= uint32(g) {
		goto bN
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(et) <= uint32(g) {
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(g) < uint32(eu)) {
		cb = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(g))) = cb
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = g
		Q = f
		R = cb
		goto c
	}
bN:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+552))
	F = base.B2i32(ev == 0)
	goto an
bO:
	ca = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = g
	Q = f
	R = ca
	goto c
ao:
	cc = ew
	goto ap
aq:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto bP
	}
bQ:
	ez = m.G1
	if ez == 0 {
		Q = f
		R = F
		goto c
	}
	goto ar
bP:
	m.StepsLeft = c - 1
	Fn1582(m, f, g)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = d
		l = f
		n = g
		o = F
		p = b
		q = an
		r = j
		s = 5
		goto a
	}
	goto bQ
as:
	eB = *(*int32)(unsafe.Add(a, _consts[30]))
	aH = base.B2i32(eB == 0)
	goto at
au:
	if aH != 0 {
		ch = aH
		aJ = F
		goto aA
	}
	eD = *(*int32)(unsafe.Add(a, _consts[31]))
	aI = eD
	goto av
aw:
	m.StepsLeft = c - 1
	eF = m.T0[aI].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		k = d
		l = aI
		n = g
		o = F
		p = b
		q = an
		r = j
		s = 6
		goto a
	}
	a8 = eF
	goto ax
ay:
	eI = 18703064
	cd = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cd - a8
	eJ = 18703100
	eK = *(*int32)(unsafe.Add(a, _consts[33]))
	ce = eK - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ce
	cf = ce
	cg = cd
	goto az
aB:
	eM = *(*int32)(unsafe.Add(a, _consts[34]))
	ao = eM
	goto aC
aD:
	m.StepsLeft = c - 1
	m.T0[ao].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		k = d
		l = ao
		n = g
		o = aJ
		p = b
		q = an
		r = j
		s = 7
		goto a
	}
	goto aE
aG:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = eR + eS*20
	cl = ck - 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = g
	cm = ck - 19
	eT = 248
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(eT)
	cn = cm
	co = cl
	goto aH
aI:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ap = eX
	S = cp
	aq = eV
	ar = base.B2i32(cp < eW)
	goto aJ
aK:
	cq = eY
	goto aL
aM:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(i == 8) != 0 {
		goto bR
	}
	a9 = ap
bS:
	e2 = m.G1
	if e2 == 0 {
		cv = a9
		cw = S
		as = ar
		goto aQ
	}
	ba = a9
	goto aN
bR:
	m.StepsLeft = c - 1
	e0 = Fn1777(m, b, 81, aq, ap, 0)
	a = m.M
	c = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		k = d
		l = ap
		n = S
		o = aq
		p = b
		q = ar
		r = j
		s = 8
		goto a
	}
	a9 = e0
	goto bS
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S + 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = cr + S*20
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cs
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(T))) = 81
	ct = T
	cu = cr
	goto aP
aR:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aK = cx
	G = e6
	at = base.B2i32(cx < e5)
	goto aS
aT:
	cy = e7
	goto aU
aV:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(i == 9) != 0 {
		goto bT
	}
	bb = aK
bU:
	fb = m.G1
	if fb == 0 {
		w = bb
		x = G
		y = at
		z = as
		A = j
		goto b
	}
	aL = bb
	goto aW
bT:
	cz = 0
	m.StepsLeft = c - 1
	e9 = Fn1777(m, b, 76, cz, G, cz)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		k = d
		l = aK
		n = G
		o = at
		p = b
		q = as
		r = j
		s = 9
		goto a
	}
	bb = e9
	goto bU
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL + 1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = cA + aL*20
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cB
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(au))) = 76
	w = au
	x = G
	y = cA
	z = as
	A = j
	goto b
aZ:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+56))
	U = cE
	t = ff
	ax = base.B2i32(cE < fe)
	goto a0
a1:
	cF = fg
	goto a2
a3:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 10) != 0 {
		goto bV
	}
	bc = av
bW:
	fk = m.G1
	if fk == 0 {
		cJ = bc
		cK = U
		v = ax
		goto a7
	}
	bd = bc
	goto a4
bV:
	m.StepsLeft = c - 1
	fi = Fn1777(m, b, 168, av, aw, t)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		k = d
		l = av
		n = aw
		o = U
		p = b
		q = t
		r = ax
		s = 10
		goto a
	}
	bc = fi
	goto bW
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = cG + U*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(V))) = 168
	cH = V
	cI = cG
	goto a6
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+83)))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = cL
	e = fo
	aM = base.B2i32(fn == 0)
	goto a9
ba:
	if aM != 0 {
		cV = h
		cW = aM
		goto bt
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	fq = base.B2i32(cM&16 == 0)
	if cM&16 == 0 {
		w = h
		x = e
		y = fq
		z = t
		A = v
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(fr) <= uint32(e) {
		goto bX
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(fs) <= uint32(e) {
		goto bY
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(e) < uint32(ft)) {
		cO = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = cO
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = e
		w = h
		x = e
		y = cO
		z = t
		A = v
		goto b
	}
bX:
	fu = *(*int32)(unsafe.Add(a, uint32(h)+552))
	H = base.B2i32(fu == 0)
	goto bb
bY:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = cN
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = e
	w = h
	x = e
	y = cN
	z = t
	A = v
	goto b
bc:
	cP = fv
	goto bd
be:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(i == 11) != 0 {
		goto bZ
	}
b0:
	fy = m.G1
	if fy == 0 {
		w = h
		x = e
		y = H
		z = t
		A = v
		goto b
	}
	goto bf
bZ:
	m.StepsLeft = c - 1
	Fn1582(m, h, e)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		k = d
		l = h
		n = e
		o = H
		p = b
		q = t
		r = v
		s = 11
		goto a
	}
	goto b0
bg:
	fA = *(*int32)(unsafe.Add(a, _consts[30]))
	aN = base.B2i32(fA == 0)
	goto bh
bi:
	if aN != 0 {
		cU = aN
		aP = H
		goto bo
	}
	fC = *(*int32)(unsafe.Add(a, _consts[31]))
	aO = fC
	goto bj
bk:
	m.StepsLeft = c - 1
	fE = m.T0[aO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		k = d
		l = aO
		n = e
		o = H
		p = b
		q = t
		r = v
		s = 12
		goto a
	}
	be = fE
	goto bl
bm:
	fH = 18703064
	cQ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cQ - be
	fI = 18703100
	fJ = *(*int32)(unsafe.Add(a, _consts[33]))
	cR = fJ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = cR
	cS = cR
	cT = cQ
	goto bn
bp:
	fL = *(*int32)(unsafe.Add(a, _consts[34]))
	ay = fL
	goto bq
br:
	m.StepsLeft = c - 1
	m.T0[ay].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		k = d
		l = ay
		n = e
		o = aP
		p = b
		q = t
		r = v
		s = 13
		goto a
	}
	goto bs
bu:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cX = fQ + fR*20
	cY = cX - 4
	*(*int32)(unsafe.Add(a, uint32(cY))) = e
	cZ = cX - 19
	fS = 248
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(fS)
	c0 = cZ
	c1 = cY
	goto bv
bw:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c2 != 0 {
		d = c2
		bq = w
		Z = x
		aa = y
		E = z
		j = A
		goto u
	}
	goto e
	goto e
}
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c0, c1, c2, c3, c4, aV, c5, c6, c7, S, ae, at, c8, c9, da int32
	var db, dc, dd, de, bF, df, dg, dh, bG, y, di, bH, aW, bI, bJ, dj int32
	var dk, bK, dl, dm, dn, do, dp, k, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, bL, bM, aX, c, e, bN, aY, T, aZ, dz, dA, dB, dC, dD, dE int32
	var dF, i, dG, dH, dI, U, a0, d, dJ, bO, bP, V, dK, bQ, dL, dM int32
	var a1, dN, dO, dP, bR, dQ, a2, bS, a3, a4, dR, au, af, W, dS, bT int32
	var a5, dT, bU, dU, dV, bV, av, f, dW, j, bW, bX, dX, dY, a6, dZ int32
	var d0, d1, bY, d2, bZ, a7, d3, z, d4, d5, d6, a8, b0, b1, d7, b2 int32
	var b3, d8, b4, d9, a9, b5, b6, aw, ba, bb, bc, ea, b7, eb, ax, ag int32
	var E, g, ec, ed, ah, ee, b8, ai, ef, b9, eg, ca, ay, az, X, eh int32
	var cb, ei, ej, ek, el, cc, O, em, aj, en, cd, eo, ep, eq, h, er int32
	var ce, Y, aA, es, cf, et, eu, ev, cg, ew, bd, aB, ex, ey, ez, be int32
	var eA, ch, bf, Z, ak, P, ci, bg, bh, bi, eB, cj, aC, ck, F, cl int32
	var cm, cn, co, bj, G, cp, cq, bk, bl, bm, aD, aE, eC, aF, cr, cs int32
	var ct, Q, al, aG, aH, am, an, ao, eD, eE, aa, ap, ab, l, R, A int32
	var B, eF, aI, eG, aJ, cu, aK, bn, eH, eI, bo, bp, eJ, cv, eK, n int32
	var aL, aM, eL, H, eM, eN, eO, cw, bq, eP, eQ, eR, aq, eS, cx, cy int32
	var br, bs, eT, eU, eV, I, eW, cz, eX, aN, bt, eY, eZ, e0, bu, e1 int32
	var e2, e3, cA, aO, e4, cB, cC, cD, ar, J, aP, as, e5, bv, e6, bw int32
	var aQ, e7, e8, bx, e9, cE, fa, ac, cF, cG, by, cH, cI, cJ, cK, fb int32
	var bz, fc, cL, cM, bA, cN, cO, fd, cP, fe, cQ, K, cR, ff, fg, cS int32
	var cT, fh, fi, cU, fj, fk, fl, cV, fm, cW, aR, fn, o, p, q, r int32
	var s, t, u, v, fo, fp, fq, fr, fs, ft, w, fu, fv, fw, aS, fx int32
	var cX, fy, fz, fA, fB, fC, fD, fE, bB, fF, fG, fH int32
	var fI, C, cY, fJ, bC, bD, fK, cZ, bE, D, aT, L, ad, aU, x int64
	_, _, _ = eO, eQ, e3
	N = 0
	c0 = m.G1
	if c0 == 2 {
		goto o
	}
	S = l0
	ae = l1
	at = l2
p:
	c8 = m.G1
	if c8 == 2 {
		goto q
	}
	bF = N
r:
	df = m.G1
	if df == 0 {
		goto s
	}
t:
	dk = m.G1
	bK = 0
	if base.B2i32(dk == bK)|base.B2i32(bF == bK) != 0 {
		goto u
	}
	cX = S
v:
	fy = m.G1
	if fy == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	S = c5
	ae = c6
	at = c7
	goto p
x:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = S
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = at
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	m.StepsLeft = b
	return 0
q:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bF = de
	goto r
s:
	dg = *(*int32)(unsafe.Add(a, uint32(S)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(S)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(dg+(dh-1)&ae<<2)))
	if bG != 0 {
		goto y
	}
z:
	if at != 0 {
		goto t
	}
	m.StepsLeft = b
	return 0
A:
	aW = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aW != 0 {
		goto B
	}
	m.StepsLeft = b
	return y + 8
y:
	y = bG
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if di == ae {
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bH != 0 {
		y = bH
		goto C
	}
	goto z
B:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = bI
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(bJ)+44))
	*(*int32)(unsafe.Add(a, uint32(bJ)+44)) = dj - 1
	m.StepsLeft = b
	return y + 8
u:
	dl = m.G1
	if dl == 2 {
		goto D
	}
	bL = N
	bM = N
	aX = 0
	c = S
	e = at
	bN = N
	aY = N
	T = ae
	aZ = N
	C = 0
E:
	dz = m.G1
	if dz == 2 {
		goto F
	}
	i = N
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	U = bL
	a0 = bM
	d = bN
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	au = a0
	af = aX
	W = aY
K:
	dS = m.G1
	if au != 0 {
		goto L
	}
	bT = 1
M:
	a5 = 0
	dT = m.G1
	if base.B2i32(dT == a5)|base.B2i32(i == a5) != 0 {
		goto N
	}
	bU = a5
O:
	if bU != 0 {
		goto P
	}
Q:
	dV = m.G1
	if dV == 0 {
		goto R
	}
	av = au
	f = aZ
S:
	dW = m.G1
	if dW == 0 {
		goto T
	}
	aw = U
	ba = av
	bb = af
	bc = W
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto V
	}
W:
	ax = aw
	ag = ba
	E = bb
	g = bc
d:
	ec = m.G1
	if ec == 0 {
		goto X
	}
	ah = ax
Y:
	ee = m.G1
	if ee == 0 {
		goto Z
	}
	ay = ah
	az = ag
	X = E
aa:
	eh = m.G1
	if X != 0 {
		goto ab
	}
	cb = 1
ac:
	if cb != 0 {
		goto ad
	}
	O = ay
ae:
	em = m.G1
	if em == 0 {
		goto af
	}
	aj = az
	D = C
ag:
	en = m.G1
	if aj != 0 {
		goto ah
	}
	cd = 1
ai:
	if cd == 0 {
		bl = O
		bm = aj
		aD = X
		aE = e
		goto i
	}
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(i == 3) != 0 {
		goto aj
	}
	h = X
ak:
	er = m.G1
	if er == 0 {
		goto al
	}
	Y = O
	aA = aj
am:
	es = m.G1
	if aA != 0 {
		goto an
	}
	cf = 1
ao:
	if cf != 0 {
		goto ap
	}
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	bd = aA
	aB = e
as:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto at
	}
	be = Y
au:
	eA = m.G1
	if eA == 0 {
		goto av
	}
	bl = be
	bm = bd
	aD = h
	aE = aB
i:
	eC = m.G1
	if eC == 0 {
		goto aw
	}
	cs = bl
	ct = bm
ax:
	Q = cs
	al = ct
	aG = aD
	aH = aE
	am = d
	an = g
	ao = f
	aT = D
e:
	eD = m.G1
	if eD == 0 {
		goto ay
	}
	aa = Q
	ap = al
	ab = aG
	l = aH
	R = am
	A = an
	B = ao
	L = aT
b:
	eF = m.G1
	if eF != 0 {
		goto az
	}
	aI = base.B2i32(l != 1)
aA:
	eG = m.G1
	if eG == 0 {
		goto aB
	}
	aK = aa
	bn = aI
aC:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(i == 6) != 0 {
		goto aD
	}
aE:
	bo = aK
	bp = bn
j:
	eJ = m.G1
	if eJ == 0 {
		goto aF
	}
	n = bo
	aL = bp
	aM = ab
aG:
	eL = m.G1
	if eL == 0 {
		goto aH
	}
	br = aM
	bs = R
	ad = L
aI:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(i == 7) != 0 {
		goto aJ
	}
	I = br
aK:
	eW = m.G1
	if eW == 0 {
		goto aL
	}
	aN = aL
	bt = bs
aM:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 8) != 0 {
		goto aN
	}
	bu = aN
aO:
	e1 = m.G1
	if e1 == 0 {
		goto aP
	}
	cB = n
	cC = bu
	cD = bt
aQ:
	ar = cB
	J = cC
	aP = I
	as = cD
	aU = ad
f:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	bv = base.B2i32(l != 1)
aS:
	e6 = m.G1
	if e6 == 0 {
		goto aT
	}
	aQ = ar
aU:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
aW:
	bx = aQ
k:
	e9 = m.G1
	if e9 == 0 {
		goto aX
	}
	cG = bx
aY:
	by = cG
	cH = J
	cI = as
	cJ = A
	cK = B
aZ:
	fb = m.G1
	if fb == 0 {
		goto a0
	}
	cL = by
	cM = cH
	bA = cI
	cN = cJ
	cO = cK
a1:
	fd = m.G1
	if fd == 0 {
		goto a2
	}
	cQ = cM
a3:
	K = cL
	cR = cQ
a4:
	ff = m.G1
	if ff == 0 {
		goto a5
	}
	cW = cR
a6:
	aR = cW
g:
	fn = m.G1
	if fn == 0 {
		aS = aR
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fx = m.G1
	if fx == 1 {
		goto x
	}
	cX = aS
	goto v
D:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 44
	dp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	du = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fI = *(*int64)(unsafe.Add(a, uint32(k)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bL = dt
	bM = ds
	aX = dy
	c = dq
	e = dr
	bN = du
	aY = dv
	T = dx
	aZ = dw
	C = fI
	goto E
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = v
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = u
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 44
	aS = 0
	goto c
F:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	i = dF
	goto G
H:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	U = dH
	a0 = base.B2i32(e != 1)
	d = dI
	goto I
J:
	if a0 != 0 {
		a3 = aX
		a4 = aY
		goto h
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = U - bP
	dK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(dK) <= uint32(V) {
		aR = bO
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dL = base.B2i32(uint32(bQ) <= uint32(V))
	if uint32(bQ) <= uint32(V) {
		aR = bO
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, _consts[42]))
	if dM == 0 {
		bR = dL
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[43]))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 < dN+dO {
		bR = a1
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, _consts[44]))
	a2 = a1
	bS = dP
a7:
	if bS == 0 {
		a3 = V
		a4 = a2
		goto h
	}
	if uint32(V) <= uint32(bP) {
		a3 = V
		a4 = a2
		goto h
	}
	aS = 0
	goto c
h:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = base.B2i32(uint32(U) < uint32(dR))
	af = a3
	W = a4
	goto K
l:
	dQ = *(*int32)(unsafe.Add(a, _consts[45]))
	a2 = bR
	bS = dQ
	goto a7
L:
	bT = dS
	goto M
N:
	bU = bT
	goto O
P:
	m.StepsLeft = b - 1
	Fn2683(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = U
		p = au
		q = af
		r = e
		s = d
		t = W
		u = aZ
		x = C
		v = 0
		goto a
	}
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = base.B2i32(bV == 0)
	f = bV
	goto S
T:
	if av != 0 {
		ax = U
		ag = av
		E = af
		g = W
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if bW != 0 {
		ax = j
		ag = bW
		E = af
		g = W
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(dX+1) < uint32(bX) {
		goto a8
	}
a9:
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	a8 = d4 + d5&(d6-1)<<2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	b1 = b0 + 16
	if j != b0 {
		a8 = b1
		goto ba
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = b3
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = d8 - b4
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = d9 - b4
	*(*int32)(unsafe.Add(a, uint32(b3)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b6 = base.B2i32(a9 == b5)
	if a9 == b5 {
		cL = j
		cM = b6
		bA = d
		cN = z
		cO = f
		goto a1
	}
	aw = j
	ba = b6
	bb = a9
	bc = z
	goto U
a8:
	dY = *(*int32)(unsafe.Add(a, _consts[42]))
	if dY == 0 {
		bY = bX
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[43]))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 < dZ+d0 {
		bY = a6
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[44]))
	bZ = a6
	a7 = d1
bb:
	d3 = base.B2i32(a7 == 0)
	if a7 == 0 {
		ax = j
		ag = d3
		E = bZ
		g = W
		goto d
	}
	goto a9
m:
	d2 = *(*int32)(unsafe.Add(a, _consts[45]))
	bZ = bY
	a7 = d2
	goto bb
V:
	m.StepsLeft = b - 1
	Fn2690(m, aw)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eb = m.G1
	if eb == b7 {
		o = aw
		p = ba
		q = bb
		r = e
		s = d
		t = bc
		u = f
		x = C
		v = b7
		goto a
	}
	goto W
X:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = ed
	goto Y
Z:
	if ah != 0 {
		Q = ah
		al = ag
		aG = E
		aH = e
		am = d
		an = g
		ao = f
		aT = C
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if b8 != 0 {
		aa = ah
		ap = b8
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	ef = base.B2i32(ai == 0)
	if ai == 0 {
		aa = ai
		ap = ef
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eg = base.B2i32(uint32(b9) < 3)
	if uint32(b9) < 3 {
		aa = ai
		ap = eg
		ab = E
		l = e
		R = d
		A = g
		B = f
		L = C
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, _consts[47]))
	ay = ai
	az = ca
	X = base.B2i32(ca == 0)
	goto aa
ab:
	cb = eh
	goto ac
ad:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(i == 2) != 0 {
		goto bc
	}
bd:
	ek = m.G1
	if ek != 0 {
		goto be
	}
	el = *(*int32)(unsafe.Add(a, _consts[46]))
	cc = el
bf:
	O = cc
	goto ae
bc:
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		o = ay
		p = az
		q = X
		r = e
		s = d
		t = g
		u = f
		x = C
		v = 2
		goto a
	}
	goto bd
be:
	cc = ay
	goto bf
af:
	if 0 < O {
		goto bg
	}
	fJ = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bC = fJ
	bD = 0 - base.I64_extend_i32_s(O)<<10
bh:
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	cZ = fK * bC
	if bD < cZ {
		goto bi
	}
	bE = cZ
bj:
	aj = base.B2i32(bE < bC)
	D = bE
	goto ag
bg:
	cY = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	bC = cY
	bD = cY * base.I64_extend_i32_u(O)
	goto bh
bi:
	bE = bD
	goto bj
ah:
	cd = en
	goto ai
aj:
	m.StepsLeft = b - 1
	ep = Fn1588(m, D)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		o = O
		p = aj
		q = X
		r = e
		s = d
		t = g
		u = f
		x = D
		v = 3
		goto a
	}
	h = ep
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	ce = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = ce
	aA = base.B2i32(ce == 0)
	goto am
an:
	cf = es
	goto ao
ap:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(i == 4) != 0 {
		goto bk
	}
bl:
	goto aq
bk:
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		o = Y
		p = aA
		q = h
		r = e
		s = d
		t = g
		u = f
		x = D
		v = 4
		goto a
	}
	goto bl
ar:
	cg = base.B2i32(h == 0)
	if h == 0 {
		bl = Y
		bm = cg
		aD = h
		aE = e
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, _consts[31]))
	bd = cg
	aB = ew
	goto as
at:
	m.StepsLeft = b - 1
	ey = m.T0[aB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		o = Y
		p = bd
		q = h
		r = aB
		s = d
		t = g
		u = f
		x = D
		v = 5
		goto a
	}
	be = ey
	goto au
av:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = base.I32_div_s(be, Z)
	if ak&1 == 0 {
		goto bm
	}
	P = bf + h
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ch
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = P + 32
	bg = P
	bh = h + Z
	bi = ak - ci
bn:
	eB = base.B2i32(ak == 1)
	if ak == 1 {
		Q = bg
		al = eB
		aG = bh
		aH = Z
		am = bi
		an = g
		ao = f
		aT = D
		goto e
	}
	cj = bg
	aC = bh
	ck = bi
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = bf + aC
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	cm = 32
	cn = F + cm
	*(*int32)(unsafe.Add(a, uint32(F+12))) = cn
	co = 0
	*(*int32)(unsafe.Add(a, uint32(F+28))) = co
	*(*int32)(unsafe.Add(a, uint32(F+16))) = cj
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aC
	bj = aC + Z
	G = bf + bj
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	cp = G + cm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bj
	cq = bj + Z
	bk = ck - 2
	if bk != 0 {
		cj = G
		aC = cq
		ck = bk
		goto bo
	}
	Q = G
	al = F
	aG = cq
	aH = Z
	am = bk
	an = cp
	ao = cn
	aT = D
	goto e
bm:
	bg = ch
	bh = h
	bi = ak
	goto bn
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cr = base.B2i32(aF == 0)
	if aF == 0 {
		aa = aF
		ap = cr
		ab = aD
		l = aE
		R = d
		A = g
		B = f
		L = D
		goto b
	}
	cs = aF
	ct = cr
	goto ax
ay:
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eE
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	by = Q
	cH = al
	cI = am
	cJ = an
	cK = ao
	goto aZ
az:
	aI = ap
	goto aA
aB:
	if aI != 0 {
		bo = aa
		bp = aI
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	cu = base.B2i32(aJ == 0)
	if aJ == 0 {
		bo = aJ
		bp = cu
		goto j
	}
	aK = aJ
	bn = cu
	goto aC
aD:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = aK
		p = bn
		q = ab
		r = l
		s = R
		t = A
		u = B
		x = L
		v = 6
		goto a
	}
	goto aE
aF:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, _consts[43]))
	n = cv
	aL = 0
	aM = base.B2i32(eK < cv)
	goto aG
aH:
	if aM != 0 {
		cx = aM
		cy = R
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	eM = base.B2i32(H == 0)
	if H == 0 {
		cx = H
		cy = eM
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, _consts[49])) = eN
	eO = 18703436
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cw - 1
	bq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[44])) = base.B2i32(cw <= bq)
	eP = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(eP) < uint32(n) {
		goto bp
	}
bq:
	eQ = 18703068
	eR = *(*int32)(unsafe.Add(a, _consts[53]))
	aq = eR + 1
	*(*int32)(unsafe.Add(a, _consts[53])) = aq
	eS = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(aq) <= uint32(eS) {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aq
	ar = aq
	J = H
	aP = H
	as = bq
	aU = L
	goto f
n:
	br = cx
	bs = cy
	ad = base.I64_extend_i32_s(n)
	goto aI
bp:
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	goto bq
br:
	ar = aq
	J = H
	aP = H
	as = bq
	aU = L
	goto f
aJ:
	m.StepsLeft = b - 1
	eU = Fn1588(m, ad)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		o = n
		p = aL
		q = br
		r = l
		s = bs
		t = A
		u = B
		x = ad
		v = 7
		goto a
	}
	I = eU
	goto aK
aL:
	cz = base.B2i32(I == 0)
	if I == 0 {
		ar = n
		J = aL
		aP = I
		as = cz
		aU = ad
		goto f
	}
	eX = *(*int32)(unsafe.Add(a, _consts[31]))
	aN = eX
	bt = cz
	goto aM
aN:
	m.StepsLeft = b - 1
	eZ = m.T0[aN].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		o = n
		p = aN
		q = I
		r = l
		s = bt
		t = A
		u = B
		x = ad
		v = 8
		goto a
	}
	bu = eZ
	goto aO
aP:
	e2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(e2) < uint32(n) {
		goto bs
	}
bt:
	e3 = 18703072
	cA = *(*int32)(unsafe.Add(a, _consts[55]))
	aO = cA + bu
	*(*int32)(unsafe.Add(a, _consts[55])) = aO
	e4 = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(e4) < uint32(aO) {
		goto bu
	}
bv:
	cB = aO
	cC = I
	cD = cA
	goto aQ
bs:
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[56])) = aO
	goto bv
aR:
	bv = l
	goto aS
aT:
	if bv != 0 {
		bx = ar
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	if bw == 0 {
		bx = bw
		goto k
	}
	aQ = bw
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		o = aQ
		p = J
		q = aP
		r = bv
		s = as
		t = A
		u = B
		x = aU
		v = 9
		goto a
	}
	goto aW
aX:
	cE = 0
	if J == cE {
		aS = cE
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = J + fa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = J
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ac + 32
	cG = ac
	goto aY
a0:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = fc + 1
	K = by
	cR = bz
	goto a4
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = cP + (cO - fe)
	cQ = cP
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c
	fg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cS = 1
	cT = (fg - cS) & T << 2
	fh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fi = *(*int32)(unsafe.Add(a, uint32(cT+fh)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = fi
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = cU
	fj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(fj))) = cU
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = T
	fk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fk + cS
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cT+fl))) = K
	cV = K + 8
	fm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(T) <= uint32(fm) {
		aR = cV
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	cW = cV
	goto a6
w:
	m.StepsLeft = b
	return cX
}
func Fn2694(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, c6, c7, c8, c9, da, C, db, dc, dd, de, df, dg, dh, k, O int32
	var bM, bN, z, n, o, di, dj, dk, dl, dm, dn, do, d, dp, dq, bO int32
	var dr, P, l, ds, bP, dt, bQ, du, dv, ae, dw, dx, a7, dy, dz, af int32
	var dA, dB, ag, dC, dD, bR, dE, Q, dF, dG, dH, ah, dI, dJ, dK, D int32
	var dL, dM, ai, dN, dO, dP, a8, dQ, dR, dS, a9, dT, dU, dV, G, bS int32
	var bT, aj, bU, dW, dX, ak, dY, dZ, d0, al, d1, am, b, A, d2, an int32
	var d3, d4, d5, d6, d7, d8, d9, bV, ba, ea, eb, ec, bW, ed, ee, R int32
	var ef, bX, eg, ao, eh, ei, ej, ek, el, bY, em, en, r, ap, eo, ep int32
	var eq, er, es, et, eu, bZ, ev, ew, aq, b0, ex, ey, b1, ar, ez, b2 int32
	var eA, bb, bc, bd, eB, b3, eC, eD, b4, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, b5, eM, eN, eO, be, eP, E, eQ, b6, bf, eR, eS, eT, bg, bh int32
	var eU, eV, as, at, eW, b7, eX, eY, au, eZ, e0, av, aw, e1, b8, e2 int32
	var e3, ax, e4, e5, ay, S, e6, b9, e7, e8, az, e9, fa, aA, fb, ca int32
	var fc, fd, bi, fe, cb, T, U, ff, fg, aB, aC, V, W, fh, fi, fj int32
	var aD, fk, fl, fm, aE, aF, X, H, fn, fo, fp, aG, fq, fr, fs, aH int32
	var aI, aJ, ft, fu, fv, bj, fw, cc, aK, p, s, t, fx, fy, aL, fz int32
	var fA, fB, Y, fC, cd, fD, fE, fF, ce, fG, fH, Z, fI, cf, fJ, aM int32
	var fK, fL, fM, fN, fO, cg, fP, fQ, u, aN, fR, fS, fT, fU, fV, fW int32
	var fX, ch, fY, fZ, aO, ci, f0, f1, cj, aP, f2, ck, f3, bk, bl, bm int32
	var f4, cl, f5, f6, cm, f7, f8, f9, ga, gb, gc, gd, ge, cn, gf, gg int32
	var gh, bn, gi, aQ, gj, co, bo, gk, bp, aa, gl, gm, I, gn, gp, gq int32
	var bq, gr, gs, gt, gu, gv, cp, gw, gx, v, aR, gy, gz, gA, gB, gC int32
	var gD, gE, cq, gF, gG, aS, cr, gH, gI, cs, aT, gJ, ct, gK, br, bs int32
	var bt, gL, cu, gM, gN, cv, gO, gP, gQ, gR, gS, gT, gU, gV, cw, gW int32
	var gX, gY, bu, gZ, aU, g0, cx, bv, g1, J, g2, g3, K, g4, g5, g6 int32
	var bw, g7, g8, g9, ha, hb, cy, hc, hd, w, aV, he, hf, hg, hh, hi int32
	var hj, hk, cz, hl, hm, aW, cA, hn, ho, cB, aX, hp, cC, hq, bx, by int32
	var bz, hr, cD, hs, ht, cE, hu, hv, hw, hx, hy, hz, hA, hB, cF, hC int32
	var hD, hE, bA, hF, aY, hG, cG, bB, hH, ab, hI, hJ, L, hK, hL, hM int32
	var bC, hN, hO, hP, hQ, hR, cH, hS, hT, x, aZ, hU, hV, hW, hX, hY int32
	var hZ, h0, cI, h1, h2, a0, cJ, h3, h4, cK, a1, h5, cL, h6, bD, bE int32
	var bF, h7, cM, h8, h9, cN, ia, ib, ic, id, ie, ig, ih, ii, cO, ij int32
	var ik, il, bG, im, a2, in, cP, cQ, io, ac, ip, cR, ad, iq, ir, a3 int32
	var is, it, iu, bH, iv, iw, ix, iy, iz, cS, iA, iB, y, a4, iC, iD int32
	var iE, iF, iG, iH, iI, cT, iJ, iK, a5, cU, iL, iM, cV, a6, iN, cW int32
	var iO, bI, bJ, bK, iP, cX, iQ, iR, cY, iS, iT, iU, iV, iW, iX, iY int32
	var iZ, cZ, i0, i1, i2, bL, i3, c0, q, i4, e, f, g, h, i, j int32
	var i5, i6, i7, i8, i9, ja, F, jb, jc, jd int32
	var c1, c2, c3, c4, N, je, jf, jg, jh, ji, c5, jj, jk int64
	_, _ = dR, dU
	B = 0
	c6 = m.G1
	if c6 == 2 {
		goto u
	}
	k = l0
	O = B
	bM = B
	bN = B
	z = B
	n = B
	o = B
v:
	di = m.G1
	if di == 2 {
		goto w
	}
	d = B
x:
	dp = m.G1
	if dp == 0 {
		goto y
	}
	P = bM
	l = bN
z:
	ds = m.G1
	if P != 0 {
		goto A
	}
	bP = 1
B:
	if bP == 0 {
		a7 = P
		goto l
	}
	dt = m.G1
	bQ = 0
	if base.B2i32(dt == bQ)|base.B2i32(d == bQ) != 0 {
		goto C
	}
	ae = P
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	a7 = ae
l:
	dy = m.G1
	if dy == 0 {
		goto F
	}
	af = a7
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	ag = af
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	Q = ag
K:
	dF = m.G1
	if dF == 0 {
		goto L
	}
	ah = O
M:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
	D = Q
O:
	dL = m.G1
	if dL == 0 {
		goto P
	}
	ai = ah
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(d == 3) != 0 {
		goto R
	}
	a8 = ai
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	aj = a8
	bU = D
U:
	dW = m.G1
	if dW == 0 {
		goto V
	}
	ak = bU
W:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	al = ak
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	am = aj
	b = al
	A = z
c:
	d2 = m.G1
	if d2 == 0 {
		goto aa
	}
	an = am
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	ba = an
af:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 6) != 0 {
		goto ag
	}
	bW = ba
ah:
	ed = m.G1
	if ed == 0 {
		goto ai
	}
	R = bW
aj:
	ef = m.G1
	if R != 0 {
		goto ak
	}
	bX = 1
al:
	if bX == 0 {
		bg = R
		bh = A
		goto m
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	E = R
an:
	eQ = m.G1
	if eQ == 0 {
		goto ao
	}
	bf = A
ap:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 8) != 0 {
		goto aq
	}
ar:
	eT = m.G1
	if eT == 0 {
		q = E
		goto b
	}
	bg = E
	bh = bf
m:
	eU = m.G1
	if eU == 0 {
		goto as
	}
	as = bg
	at = bh
at:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(d == 9) != 0 {
		goto au
	}
	au = as
av:
	eZ = m.G1
	if eZ == 0 {
		goto aw
	}
	av = au
	aw = at
ax:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 10) != 0 {
		goto ay
	}
	ax = av
az:
	e4 = m.G1
	if e4 == 0 {
		goto aA
	}
	ay = ax
	S = aw
aB:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 11) != 0 {
		goto aC
	}
	az = ay
aD:
	e9 = m.G1
	if e9 == 0 {
		goto aE
	}
	aA = az
aF:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 12) != 0 {
		goto aG
	}
	bi = aA
aH:
	fe = m.G1
	if fe != 0 {
		goto aI
	}
	cb = base.B2i32(bi == 0)
aJ:
	T = bi
	U = cb
d:
	ff = m.G1
	if ff == 0 {
		goto aK
	}
	aB = T
	aC = U
	V = n
	W = o
aL:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 13) != 0 {
		goto aM
	}
	aD = aB
aN:
	fk = m.G1
	if fk == 0 {
		goto aO
	}
	aE = aD
	aF = aC
	X = V
	H = W
aP:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 14) != 0 {
		goto aQ
	}
	aG = aE
aR:
	fq = m.G1
	if fq == 0 {
		goto aS
	}
	aH = aG
	aI = aF
	aJ = X
aT:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	bj = aH
aV:
	fw = m.G1
	if fw != 0 {
		goto aW
	}
	cc = base.B2i32(bj == 0)
aX:
	aK = bj
	p = cc
	s = aJ
	t = H
n:
	fx = m.G1
	if fx == 0 {
		goto aY
	}
	aL = aK
aZ:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 16) != 0 {
		goto a0
	}
	Y = aL
a1:
	fC = m.G1
	if Y != 0 {
		goto a2
	}
	cd = 1
a3:
	if cd == 0 {
		q = Y
		goto b
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 17) != 0 {
		goto a4
	}
	ce = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	Z = ce
a7:
	fI = m.G1
	if Z != 0 {
		goto a8
	}
	cf = 1
a9:
	if cf != 0 {
		goto ba
	}
	bo = Z
bb:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 19) != 0 {
		goto bc
	}
	I = bo
bd:
	gn = m.G1
	if gn|I == 0 {
		goto be
	}
bf:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(d == 20) != 0 {
		goto bg
	}
	aU = I
bh:
	g0 = m.G1
	if aU != 0 {
		goto bi
	}
	cx = 1
bj:
	if cx == 0 {
		q = aU
		goto b
	}
	bv = aU
bk:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 21) != 0 {
		goto bl
	}
	K = bv
bm:
	g4 = m.G1
	if g4|K == 0 {
		goto bn
	}
bo:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 22) != 0 {
		goto bp
	}
	aY = K
bq:
	hG = m.G1
	if aY != 0 {
		goto br
	}
	cG = 1
bs:
	if cG == 0 {
		q = aY
		goto b
	}
	bB = aY
bt:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 23) != 0 {
		goto bu
	}
	L = bB
bv:
	hK = m.G1
	if hK|L == 0 {
		goto bw
	}
bx:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(d == 24) != 0 {
		goto by
	}
	a2 = L
bz:
	in = m.G1
	if a2 != 0 {
		goto bA
	}
	cP = 1
bB:
	if cP == 0 {
		q = a2
		goto b
	}
	cQ = a2
bC:
	io = m.G1
	if io != 0 {
		goto bD
	}
	ac = 0
bE:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(d == 25) != 0 {
		goto bF
	}
	a3 = b
bG:
	is = m.G1
	if is|a3 == 0 {
		goto bH
	}
bI:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(d == 26) != 0 {
		goto bJ
	}
	c0 = ac
bK:
	q = c0
b:
	i4 = m.G1
	if i4 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 28
	da = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	de = *(*int32)(unsafe.Add(a, uint32(C)+16))
	df = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	k = db
	O = dh
	bM = dc
	bN = dd
	z = de
	n = df
	o = dg
	goto v
a:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = j
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = i
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 28
	m.StepsLeft = c
	return 0
w:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto x
y:
	dq = m.G0
	bO = dq + -64
	m.G0 = bO
	dr = *(*int32)(unsafe.Add(a, _consts[57]))
	P = dr
	l = bO
	goto z
A:
	bP = ds
	goto B
C:
	m.StepsLeft = c - 1
	du = Fn1587(m)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		e = O
		f = P
		g = z
		h = n
		i = o
		j = 0
		goto a
	}
	ae = du
	goto D
E:
	dx = base.B2i32(ae == 0)
	if ae == 0 {
		a7 = dx
		goto l
	}
	q = 7
	goto b
F:
	dz = *(*int32)(unsafe.Add(a, _consts[30]))
	af = base.B2i32(dz == 0)
	goto G
H:
	if af != 0 {
		aj = O
		bU = af
		goto U
	}
	dB = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = dB
	goto I
J:
	m.StepsLeft = c - 1
	dD = m.T0[ag].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	bR = 1
	dE = m.G1
	if dE == bR {
		e = O
		f = ag
		g = z
		h = n
		i = o
		j = bR
		goto a
	}
	Q = dD
	goto K
L:
	dG = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(dG) <= 71 {
		goto bM
	}
bN:
	c1 = *(*int64)(unsafe.Add(a, _consts[61]))
	if c1 <= 0 {
		goto e
	}
	c2 = base.I64_extend_i32_s(Q)
	c3 = int64(*(*uint32)(unsafe.Add(a, _consts[32])))
	if c1-c2 <= c3 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
e:
	dH = *(*int32)(unsafe.Add(a, _consts[58]))
	ah = dH
	goto M
bM:
	*(*int32)(unsafe.Add(a, _consts[60])) = 72
	goto bN
bO:
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
	c4 = *(*int64)(unsafe.Add(a, _consts[62]))
	if c4 == 0 {
		goto e
	}
	if c3 < c4-c2 {
		goto e
	}
	q = 7
	goto b
N:
	m.StepsLeft = c - 1
	dJ = m.T0[ah].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	c = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		e = ah
		f = Q
		g = z
		h = n
		i = o
		j = 2
		goto a
	}
	D = dJ
	goto O
P:
	if D != 0 {
		dM = *(*int32)(unsafe.Add(a, _consts[31]))
		ai = dM
		goto Q
	}
	q = 7
	goto b
R:
	m.StepsLeft = c - 1
	dO = m.T0[ai].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		e = ai
		f = D
		g = z
		h = n
		i = o
		j = 3
		goto a
	}
	a8 = dO
	goto S
T:
	dR = 18703064
	dS = *(*int32)(unsafe.Add(a, _consts[32]))
	a9 = dS + a8
	*(*int32)(unsafe.Add(a, _consts[32])) = a9
	dT = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(dT) < uint32(a9) {
		goto bP
	}
bQ:
	dU = 18703100
	dV = *(*int32)(unsafe.Add(a, _consts[33]))
	G = dV + 1
	*(*int32)(unsafe.Add(a, _consts[33])) = G
	bS = *(*int32)(unsafe.Add(a, _consts[64]))
	bT = base.B2i32(uint32(G) <= uint32(bS))
	if uint32(G) <= uint32(bS) {
		am = G
		b = D
		A = bT
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = G
	am = G
	b = D
	A = bT
	goto c
bP:
	*(*int32)(unsafe.Add(a, _consts[63])) = a9
	goto bQ
V:
	dX = *(*int32)(unsafe.Add(a, _consts[58]))
	ak = dX
	goto W
X:
	m.StepsLeft = c - 1
	dZ = m.T0[ak].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		e = aj
		f = ak
		g = z
		h = n
		i = o
		j = 4
		goto a
	}
	al = dZ
	goto Y
Z:
	if al != 0 {
		am = aj
		b = al
		A = z
		goto c
	}
	q = 7
	goto b
aa:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1186
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1187
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1188
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1190
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	an = b + 56
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn1610(m, 16, an)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		e = an
		f = b
		g = A
		h = n
		i = o
		j = 5
		goto a
	}
	goto ad
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d6 ^ -115042451
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d7 ^ 374959635
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d8 ^ 2088812202
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = d9 ^ -1694259585
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	ba = bV
	goto af
ag:
	m.StepsLeft = c - 1
	eb = Fn1793(m, k, 16943919, 17945876, b, 1191)
	a = m.M
	c = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		e = ba
		f = b
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	bW = eb
	goto ah
ai:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	R = base.B2i32(ee == 0)
	goto aj
ak:
	bX = ef
	goto al
am:
	ao = 0
	eh = m.G1
	if eh == 2 {
		goto bR
	}
	r = k
	ap = ao
bS:
	eo = m.G1
	if eo == 2 {
		goto bT
	}
	bZ = ao
bU:
	ev = m.G1
	if ev == 0 {
		goto bV
	}
	aq = ao
	b0 = ao
bW:
	ex = m.G1
	if ex == 0 {
		goto bX
	}
	bd = ap
bY:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(bZ == b3) != 0 {
		goto bZ
	}
b0:
	eD = m.G1
	if eD == 0 {
		goto b1
	}
	b4 = bd
b2:
	eE = m.G1
	if eE == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eP = m.G1
	if eP == 1 {
		e = R
		f = b
		g = A
		h = n
		i = o
		j = 7
		goto a
	}
	E = be
	goto an
bR:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bY)))
	en = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	r = em
	ap = en
	goto bS
b4:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = r
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = bd
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 8
	be = 0
	goto f
bT:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bZ = eu
	goto bU
bV:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	aq = ew
	b0 = base.B2i32(ap == 3082)
	goto bW
bX:
	if b0|aq&255 == 0 {
		b4 = ap
		goto b2
	}
	ey = base.B2i32(aq&255 == 0)
	if aq&255 == 0 {
		bc = ey
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+220))
	if b1 != 0 {
		bc = b1
		goto o
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(r)+320)) = ar
	*(*uint8)(unsafe.Add(a, uint32(r)+83)) = uint8(ar)
	ez = *(*int32)(unsafe.Add(a, uint32(r)+328))
	b2 = ez - 1
	*(*int32)(unsafe.Add(a, uint32(r)+328)) = b2
	if b2 == ar {
		goto b5
	}
	bb = ar
b6:
	*(*uint16)(unsafe.Add(a, uint32(r)+332)) = uint16(bb)
	bc = bb
o:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = 7
	bd = bc
	goto bY
b5:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(r)+334)))
	bb = eA
	goto b6
bZ:
	m.StepsLeft = c - 1
	Fn1651(m, r, 7)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto b4
	}
	goto b0
b1:
	be = 7
	goto f
b3:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+72))
	be = b4 & eF
	goto f
ao:
	b6 = base.B2i32(E == 0)
	if E == 0 {
		bg = E
		bh = b6
		goto m
	}
	bf = b6
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2700(m, b)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = E
		f = b
		g = bf
		h = n
		i = o
		j = 8
		goto a
	}
	goto ar
as:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = eV
	at = 0
	goto at
au:
	b7 = 0
	m.StepsLeft = c - 1
	eX = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16796184, b7, 1192, b7)
	a = m.M
	c = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = as
		f = b
		g = at
		h = n
		i = o
		j = 9
		goto a
	}
	au = eX
	goto av
aw:
	if au != 0 {
		T = au
		U = at
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = e0
	aw = 0
	goto ax
ay:
	b8 = 0
	m.StepsLeft = c - 1
	e2 = m.T0[av].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16794780, b8, 1193, b8)
	a = m.M
	c = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		e = av
		f = b
		g = aw
		h = n
		i = o
		j = 10
		goto a
	}
	ax = e2
	goto az
aA:
	if ax != 0 {
		T = ax
		U = aw
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = e5
	S = 0
	goto aB
aC:
	b9 = 0
	m.StepsLeft = c - 1
	e7 = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16944244, b9, 1194, b9)
	a = m.M
	c = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		e = ay
		f = b
		g = S
		h = n
		i = o
		j = 11
		goto a
	}
	az = e7
	goto aD
aE:
	if az != 0 {
		T = az
		U = S
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = fa
	goto aF
aG:
	ca = 0
	m.StepsLeft = c - 1
	fc = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16881464, ca, 1195, ca)
	a = m.M
	c = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		e = aA
		f = b
		g = S
		h = n
		i = o
		j = 12
		goto a
	}
	bi = fc
	goto aH
aI:
	cb = S
	goto aJ
aK:
	if U == 0 {
		q = T
		goto b
	}
	je = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = je
	jf = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = jg
	jh = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c5
	fg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = base.I32_wrap_i64(c5)
	aC = 0
	V = l + 16 | 4
	W = fg
	goto aL
aM:
	m.StepsLeft = c - 1
	fi = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aB, b, V, 0)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		e = aB
		f = b
		g = aC
		h = V
		i = W
		j = 13
		goto a
	}
	aD = fi
	goto aN
aO:
	if aD != 0 {
		aK = aD
		p = aC
		s = V
		t = W
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aE = fm
	aF = 0
	X = l + 36
	H = fl
	goto aP
aQ:
	m.StepsLeft = c - 1
	fo = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aE, b, X, 0)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		e = aE
		f = b
		g = aF
		h = X
		i = H
		j = 14
		goto a
	}
	aG = fo
	goto aR
aS:
	if aG != 0 {
		aK = aG
		p = aF
		s = X
		t = H
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+48))
	aH = fs
	aI = l + 52
	aJ = fr
	goto aT
aU:
	m.StepsLeft = c - 1
	fu = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, aH, b, aI, 0)
	a = m.M
	c = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = aH
		f = b
		g = aI
		h = aJ
		i = H
		j = 15
		goto a
	}
	bj = fu
	goto aV
aW:
	cc = aI
	goto aX
aY:
	if p == 0 {
		q = aK
		goto b
	}
	jj = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = jj
	jk = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(l))) = jk
	fy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aL = fy
	goto aZ
a0:
	m.StepsLeft = c - 1
	fA = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b, 16825729, b, l, 0)
	a = m.M
	c = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = aL
		f = b
		g = p
		h = s
		i = t
		j = 16
		goto a
	}
	Y = fA
	goto a1
a2:
	cd = fC
	goto a3
a4:
	m.StepsLeft = c - 1
	fE = Fn1793(m, k, 16907880, 17955296, b, 0)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		e = Y
		f = b
		g = p
		h = s
		i = t
		j = 17
		goto a
	}
	ce = fE
	goto a5
a6:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	Z = base.B2i32(fH == 0)
	goto a7
a8:
	cf = fI
	goto a9
ba:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 18) != 0 {
		goto b7
	}
	aQ = Z
b8:
	gj = m.G1
	if aQ != 0 {
		goto b9
	}
	co = 1
ca:
	if co == 0 {
		q = aQ
		goto b
	}
	bo = aQ
	goto bb
b7:
	aM = 0
	fK = m.G1
	if fK == 2 {
		goto cb
	}
	u = k
	aN = aM
cc:
	fR = m.G1
	if fR == 2 {
		goto cd
	}
	ch = aM
ce:
	fY = m.G1
	if fY == 0 {
		goto cf
	}
	aO = aM
	ci = aM
cg:
	f0 = m.G1
	if f0 == 0 {
		goto ch
	}
	bm = aN
ci:
	f4 = m.G1
	cl = 0
	if base.B2i32(f4 == cl)|base.B2i32(ch == cl) != 0 {
		goto cj
	}
ck:
	f6 = m.G1
	if f6 == 0 {
		goto cl
	}
	cm = bm
cm:
	f7 = m.G1
	if f7 == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gi = m.G1
	if gi == 1 {
		e = Z
		f = b
		g = p
		h = s
		i = t
		j = 18
		goto a
	}
	aQ = bn
	goto b8
cb:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cg)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	u = fP
	aN = fQ
	goto cc
co:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = bm
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	bn = 0
	goto g
cd:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ch = fX
	goto ce
cf:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	aO = fZ
	ci = base.B2i32(aN == 3082)
	goto cg
ch:
	if ci|aO&255 == 0 {
		cm = aN
		goto cm
	}
	f1 = base.B2i32(aO&255 == 0)
	if aO&255 == 0 {
		bl = f1
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)+220))
	if cj != 0 {
		bl = cj
		goto p
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(u)+320)) = aP
	*(*uint8)(unsafe.Add(a, uint32(u)+83)) = uint8(aP)
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+328))
	ck = f2 - 1
	*(*int32)(unsafe.Add(a, uint32(u)+328)) = ck
	if ck == aP {
		goto cp
	}
	bk = aP
cq:
	*(*uint16)(unsafe.Add(a, uint32(u)+332)) = uint16(bk)
	bl = bk
p:
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = 7
	bm = bl
	goto ci
cp:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+334)))
	bk = f3
	goto cq
cj:
	m.StepsLeft = c - 1
	Fn1651(m, u, 7)
	a = m.M
	c = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto co
	}
	goto ck
cl:
	bn = 7
	goto g
cn:
	f8 = *(*int32)(unsafe.Add(a, uint32(u)+72))
	bn = cm & f8
	goto g
b9:
	co = gj
	goto ca
bc:
	bp = 1
	aa = 0
	m.StepsLeft = c - 1
	gl = Fn1813(m, k, 16943919, bp, bp, b, 1196, aa, aa, aa, aa, aa)
	a = m.M
	c = m.StepsLeft
	gm = m.G1
	if gm == bp {
		e = bo
		f = b
		g = p
		h = s
		i = t
		j = 19
		goto a
	}
	I = gl
	goto bd
be:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if gp == 0 {
		bv = I
		goto bk
	}
	goto bf
bg:
	bq = 0
	gr = m.G1
	if gr == 2 {
		goto cr
	}
	v = k
	aR = I
cs:
	gy = m.G1
	if gy == 2 {
		goto ct
	}
	cq = bq
cu:
	gF = m.G1
	if gF == 0 {
		goto cv
	}
	aS = bq
	cr = bq
cw:
	gH = m.G1
	if gH == 0 {
		goto cx
	}
	bt = aR
cy:
	gL = m.G1
	cu = 0
	if base.B2i32(gL == cu)|base.B2i32(cq == cu) != 0 {
		goto cz
	}
cA:
	gN = m.G1
	if gN == 0 {
		goto cB
	}
	cv = bt
cC:
	gO = m.G1
	if gO == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		e = I
		f = b
		g = p
		h = s
		i = t
		j = 20
		goto a
	}
	aU = bu
	goto bh
cr:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 8
	gv = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(cp)))
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = gw
	aR = gx
	goto cs
cE:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = v
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bt
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 8
	bu = 0
	goto h
ct:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cq = gE
	goto cu
cv:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	aS = gG
	cr = base.B2i32(aR == 3082)
	goto cw
cx:
	if cr|aS&255 == 0 {
		cv = aR
		goto cC
	}
	gI = base.B2i32(aS&255 == 0)
	if aS&255 == 0 {
		bs = gI
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)+220))
	if cs != 0 {
		bs = cs
		goto q
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+320)) = aT
	*(*uint8)(unsafe.Add(a, uint32(v)+83)) = uint8(aT)
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+328))
	ct = gJ - 1
	*(*int32)(unsafe.Add(a, uint32(v)+328)) = ct
	if ct == aT {
		goto cF
	}
	br = aT
cG:
	*(*uint16)(unsafe.Add(a, uint32(v)+332)) = uint16(br)
	bs = br
q:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = 7
	bt = bs
	goto cy
cF:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+334)))
	br = gK
	goto cG
cz:
	m.StepsLeft = c - 1
	Fn1651(m, v, 7)
	a = m.M
	c = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto cE
	}
	goto cA
cB:
	bu = 7
	goto h
cD:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+72))
	bu = cv & gP
	goto h
bi:
	cx = g0
	goto bj
bl:
	J = 0
	m.StepsLeft = c - 1
	g2 = Fn1813(m, k, 16893763, J, 2099201, b, 1197, J, J, J, J, J)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		e = bv
		f = b
		g = p
		h = s
		i = t
		j = 21
		goto a
	}
	K = g2
	goto bm
bn:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if g5 == 0 {
		bB = K
		goto bt
	}
	goto bo
bp:
	bw = 0
	g7 = m.G1
	if g7 == 2 {
		goto cH
	}
	w = k
	aV = K
cI:
	he = m.G1
	if he == 2 {
		goto cJ
	}
	cz = bw
cK:
	hl = m.G1
	if hl == 0 {
		goto cL
	}
	aW = bw
	cA = bw
cM:
	hn = m.G1
	if hn == 0 {
		goto cN
	}
	bz = aV
cO:
	hr = m.G1
	cD = 0
	if base.B2i32(hr == cD)|base.B2i32(cz == cD) != 0 {
		goto cP
	}
cQ:
	ht = m.G1
	if ht == 0 {
		goto cR
	}
	cE = bz
cS:
	hu = m.G1
	if hu == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hF = m.G1
	if hF == 1 {
		e = K
		f = b
		g = p
		h = s
		i = t
		j = 22
		goto a
	}
	aY = bA
	goto bq
cH:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 8
	hb = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(cy)))
	hd = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	w = hc
	aV = hd
	goto cI
cU:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = w
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = bz
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	bA = 0
	goto i
cJ:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	cz = hk
	goto cK
cL:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	aW = hm
	cA = base.B2i32(aV == 3082)
	goto cM
cN:
	if cA|aW&255 == 0 {
		cE = aV
		goto cS
	}
	ho = base.B2i32(aW&255 == 0)
	if aW&255 == 0 {
		by = ho
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)+220))
	if cB != 0 {
		by = cB
		goto r
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(w)+320)) = aX
	*(*uint8)(unsafe.Add(a, uint32(w)+83)) = uint8(aX)
	hp = *(*int32)(unsafe.Add(a, uint32(w)+328))
	cC = hp - 1
	*(*int32)(unsafe.Add(a, uint32(w)+328)) = cC
	if cC == aX {
		goto cV
	}
	bx = aX
cW:
	*(*uint16)(unsafe.Add(a, uint32(w)+332)) = uint16(bx)
	by = bx
r:
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 7
	bz = by
	goto cO
cV:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+334)))
	bx = hq
	goto cW
cP:
	m.StepsLeft = c - 1
	Fn1651(m, w, 7)
	a = m.M
	c = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto cU
	}
	goto cQ
cR:
	bA = 7
	goto i
cT:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+72))
	bA = cE & hv
	goto i
br:
	cG = hG
	goto bs
bu:
	ab = 0
	m.StepsLeft = c - 1
	hI = Fn1813(m, k, 16881480, 2, 19922945, b, 1198, ab, ab, ab, ab, ab)
	a = m.M
	c = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		e = bB
		f = b
		g = p
		h = s
		i = t
		j = 23
		goto a
	}
	L = hI
	goto bv
bw:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if hL == 0 {
		cQ = L
		goto bC
	}
	goto bx
by:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto cX
	}
	x = k
	aZ = L
cY:
	hU = m.G1
	if hU == 2 {
		goto cZ
	}
	cI = bC
c0:
	h1 = m.G1
	if h1 == 0 {
		goto c1
	}
	a0 = bC
	cJ = bC
c2:
	h3 = m.G1
	if h3 == 0 {
		goto c3
	}
	bF = aZ
c4:
	h7 = m.G1
	cM = 0
	if base.B2i32(h7 == cM)|base.B2i32(cI == cM) != 0 {
		goto c5
	}
c6:
	h9 = m.G1
	if h9 == 0 {
		goto c7
	}
	cN = bF
c8:
	ia = m.G1
	if ia == 0 {
		goto c9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	im = m.G1
	if im == 1 {
		e = L
		f = b
		g = p
		h = s
		i = t
		j = 24
		goto a
	}
	a2 = bG
	goto bz
cX:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 8
	hR = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(cH)))
	hT = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	x = hS
	aZ = hT
	goto cY
da:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = 0
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = x
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bF
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 8
	bG = 0
	goto j
cZ:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 4
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	cI = h0
	goto c0
c1:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+83)))
	a0 = h2
	cJ = base.B2i32(aZ == 3082)
	goto c2
c3:
	if cJ|a0&255 == 0 {
		cN = aZ
		goto c8
	}
	h4 = base.B2i32(a0&255 == 0)
	if a0&255 == 0 {
		bE = h4
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+220))
	if cK != 0 {
		bE = cK
		goto s
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+320)) = a1
	*(*uint8)(unsafe.Add(a, uint32(x)+83)) = uint8(a1)
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+328))
	cL = h5 - 1
	*(*int32)(unsafe.Add(a, uint32(x)+328)) = cL
	if cL == a1 {
		goto db
	}
	bD = a1
dc:
	*(*uint16)(unsafe.Add(a, uint32(x)+332)) = uint16(bD)
	bE = bD
s:
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 7
	bF = bE
	goto c4
db:
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+334)))
	bD = h6
	goto dc
c5:
	m.StepsLeft = c - 1
	Fn1651(m, x, 7)
	a = m.M
	c = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		goto da
	}
	goto c6
c7:
	bG = 7
	goto j
c9:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bG = cN & ib
	goto j
bA:
	cP = in
	goto bB
bD:
	ac = cQ
	goto bE
bF:
	cR = 1
	ad = 0
	m.StepsLeft = c - 1
	iq = Fn1813(m, k, 16845742, cR, 18874369, b, 1199, ad, ad, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	ir = m.G1
	if ir == cR {
		e = ac
		f = b
		g = p
		h = s
		i = t
		j = 25
		goto a
	}
	a3 = iq
	goto bG
bH:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if it == 0 {
		q = ac
		goto b
	}
	goto bI
bJ:
	bH = 0
	iv = m.G1
	if iv == 2 {
		goto dd
	}
	y = k
	a4 = a3
de:
	iC = m.G1
	if iC == 2 {
		goto df
	}
	cT = bH
dg:
	iJ = m.G1
	if iJ == 0 {
		goto dh
	}
	a5 = bH
	cU = bH
di:
	iL = m.G1
	if iL == 0 {
		goto dj
	}
	bK = a4
dk:
	iP = m.G1
	cX = 0
	if base.B2i32(iP == cX)|base.B2i32(cT == cX) != 0 {
		goto dl
	}
dm:
	iR = m.G1
	if iR == 0 {
		goto dn
	}
	cY = bK
do:
	iS = m.G1
	if iS == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i3 = m.G1
	if i3 == 1 {
		e = ac
		f = a3
		g = p
		h = s
		i = t
		j = 26
		goto a
	}
	c0 = bL
	goto bK
dd:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 8
	iz = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(cS)))
	iB = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	y = iA
	a4 = iB
	goto de
dq:
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = 0
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 4
	iZ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = y
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = bK
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 8
	bL = 0
	goto k
df:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	cT = iI
	goto dg
dh:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+83)))
	a5 = iK
	cU = base.B2i32(a4 == 3082)
	goto di
dj:
	if cU|a5&255 == 0 {
		cY = a4
		goto do
	}
	iM = base.B2i32(a5&255 == 0)
	if a5&255 == 0 {
		bJ = iM
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+220))
	if cV != 0 {
		bJ = cV
		goto t
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+320)) = a6
	*(*uint8)(unsafe.Add(a, uint32(y)+83)) = uint8(a6)
	iN = *(*int32)(unsafe.Add(a, uint32(y)+328))
	cW = iN - 1
	*(*int32)(unsafe.Add(a, uint32(y)+328)) = cW
	if cW == a6 {
		goto dr
	}
	bI = a6
ds:
	*(*uint16)(unsafe.Add(a, uint32(y)+332)) = uint16(bI)
	bJ = bI
t:
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = 7
	bK = bJ
	goto dk
dr:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+334)))
	bI = iO
	goto ds
dl:
	m.StepsLeft = c - 1
	Fn1651(m, y, 7)
	a = m.M
	c = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto dq
	}
	goto dm
dn:
	bL = 7
	goto k
dp:
	iT = *(*int32)(unsafe.Add(a, uint32(y)+72))
	bL = cY & iT
	goto k
bL:
	m.G0 = l - -64
	m.StepsLeft = c
	return q
}
func Fn2713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fn, fo, fp, fq, fr, e, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, au, bl, av, cD, aw, ax, ay int32
	var az, aA, bT, aB, cE, aC, cF, aD, aE, aF, aG, fK, fL, fM, fN, fO int32
	var fP, fQ, am, fR, fS, cG, cH, fT, an, I, i, fU, cI, fV, cJ, cK int32
	var fW, fX, bU, fY, c, fZ, f0, f1, aH, o, f2, cL, f3, f4, cM, f5 int32
	var bm, f6, f7, bn, f8, f9, ga, gb, aI, gc, cN, gd, bo, Z, ge, bp int32
	var ao, cO, cP, cQ, cR, cS, cT, bq, cU, cV, w, cW, k, d, aa, j int32
	var n, cX, x, cY, gf, cZ, bV, gg, c0, p, J, q, br, aJ, gh, ab int32
	var gi, gj, gk, gl, gm, c1, c2, c3, bW, O, ac, y, bs, z, c4, c5 int32
	var bt, gn, gp, gq, gr, c6, c7, c8, c9, bX, bY, da, db, bu, dc, bZ int32
	var dd, de, gs, b0, df, gt, dg, dh, di, dj, dk, dl, dm, dn, b1, do int32
	var bv, b2, aK, b3, bw, bx, by, gu, b4, gv, gw, gx, gy, gz, aL, gA int32
	var gB, gC, gD, gE, bz, aM, b5, bA, dp, gF, gG, gH, gI, gJ, gK, gL int32
	var dq, gM, gN, dr, r, ds, gO, dt, b6, gP, du, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, aN, g1, g2, g3, dv, g4, A, g5, g6, bB int32
	var g7, bC, g8, dw, bD, g9, b7, ap, dx, dy, dz, dA, b8, dB, dC, dD int32
	var b9, dE, dF, ha, aO, ca, dG, hb, dH, dI, dJ, s, aP, t, K, l int32
	var ad, ae, hc, dK, hd, he, aQ, hf, dL, dM, dN, hg, dO, hh, dP, bE int32
	var bF, bG, hi, cb, hj, hk, hl, hm, hn, aR, ho, hp, hq, hr, hs, bH int32
	var aS, cc, bI, dQ, ht, hu, hv, hw, hx, hy, hz, dR, hA, hB, dS, u int32
	var dT, hC, dU, cd, hD, dV, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, aT, hP, hQ, hR, dW, hS, B, hT, hU, bJ, hV, bK, hW, dX, bL int32
	var hX, ce, aq, dY, dZ, d0, d1, cf, d2, d3, d4, cg, d5, d6, hY, aU int32
	var ch, d7, d8, d9, ea, eb, ec, ed, ee, ef, hZ, eg, h0, ci, eh, ei int32
	var ej, ek, el, af, ag, P, Q, C, D, R, E, S, ah, ai, h1, bM int32
	var bN, em, aV, en, eo, h2, cj, ep, eq, bO, er, es, et, eu, ev, ew int32
	var ex, ey, ez, ck, cl, eA, eB, h3, bP, cm, cn, eC, L, T, U, V int32
	var h4, co, h5, h6, cp, eD, eE, eF, eG, eH, h7, eI, eJ, W, X, Y int32
	var aj, eK, eL, h8, eM, eN, eO, eP, eQ, aW, F, G, ar, as, v, H int32
	var h9, ia, ib, cq, eR, ic, id, ie, eS, cr, cs, ct, cu, cv, cw, cx int32
	var ig, ih, eT, cy, eU, eV, eW, eX, eY, ii, ij, eZ, e0, g, ak, aX int32
	var al, N, aY, aZ, ik, il, e1, e2, e3, e4, e5, e6, e7, e8, e9, a0 int32
	var a1, im, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, in, io, ip, iq, ir, is, f, it, iu, iv int32
	var iw, cz, ix, bQ, bj, cA, fa, cB, fb, fc, fd, fe, at, ff, fg, bk int64
	var fh, bR, fi, bS, cC, fj, fk, fl, fm float64
	h = 0
	fn = m.G1
	if fn == 2 {
		goto z
	}
	au = l0
	bl = l1
	av = h
	cD = h
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	bT = h
	aB = h
	cE = h
	aC = h
	cF = h
	aD = h
	aE = h
	aF = h
	aG = h
	cz = 0
A:
	fK = m.G1
	if fK == 2 {
		goto B
	}
	am = h
C:
	fR = m.G1
	if fR == 0 {
		goto D
	}
	an = cD
	I = cE
	i = cF
E:
	fU = m.G1
	if an != 0 {
		goto F
	}
	cI = 1
G:
	if cI != 0 {
		goto H
	}
	c = bl
I:
	fZ = m.G1
	if fZ == 0 {
		goto J
	}
	aH = au
	o = bT
	bQ = cz
K:
	f2 = m.G1
	if aH != 0 {
		goto L
	}
	cL = 1
M:
	if cL == 0 {
		bn = aH
		goto o
	}
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(am == 1) != 0 {
		goto N
	}
	bm = aH
O:
	f6 = m.G1
	if f6 == 0 {
		goto P
	}
	bn = bm
o:
	f8 = m.G1
	if f8 != 0 {
		goto Q
	}
	bj = bQ<<3 | 1
R:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(am == 2) != 0 {
		goto S
	}
	aI = ay
T:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	bo = bn
	Z = aD
V:
	ge = m.G1
	if ge == 0 {
		goto W
	}
	cO = an
	cP = ax
	cQ = az
	cR = aA
	cS = aB
	cT = aE
	bq = aG
X:
	cU = bo
	cV = av
	w = cO
	cW = aw
	k = cP
	d = aI
	aa = cQ
	j = cR
	n = cS
	cX = aC
	x = cT
	cY = aF
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	p = cU
	J = cV
	q = cW
	br = cX
	aJ = cY
aa:
	gh = m.G1
	if gh == 0 {
		goto ab
	}
	bv = p
	b2 = J
	aK = w
	b3 = q
	bw = k
	bx = aa
	by = br
ac:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(am == 3) != 0 {
		goto ad
	}
	A = bv
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	s = A
	aP = b2
	t = aK
	K = b3
	l = bw
	ad = bx
	ae = by
f:
	hc = m.G1
	if hc == 0 {
		goto ag
	}
	aQ = aP
ah:
	hf = m.G1
	if hf == 0 {
		goto ai
	}
	bE = s
	bF = aQ
	bG = K
aj:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(am == 4) != 0 {
		goto ak
	}
	B = bF
al:
	hT = m.G1
	if hT != 0 {
		goto am
	}
	if B&3 == 0 {
		aq = B
		goto g
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if hU == 0 {
		goto an
	}
	bJ = B + 1
	if bJ&3 == 0 {
		aq = bJ
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if hV == 0 {
		aU = bJ
		goto h
	}
	bK = B + 2
	if bK&3 == 0 {
		aq = bK
		goto g
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if hW == 0 {
		aU = bK
		goto h
	}
	dX = 3
	bL = B + dX
	if bL&dX == 0 {
		aq = bL
		goto g
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if hX == 0 {
		aU = bL
		goto h
	}
	ce = B + 4
	if ce&3 != 0 {
		aU = ce
		goto h
	}
	aq = ce
g:
	dY = aq - 5
	dZ = aq - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = 4
	d1 = dY + d0
	cf = dZ + d0
	d2 = *(*int32)(unsafe.Add(a, uint32(cf)))
	d3 = -2139062144
	if (16843008-d2|d2)&d3 == d3 {
		dY = d1
		dZ = cf
		goto ao
	}
	d4 = d1
	cg = cf
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = 1
	d6 = d4 + d5
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if hY != 0 {
		d4 = d6
		cg = cg + d5
		goto ap
	}
	aU = d6
h:
	ch = aU - B
aq:
	d7 = ch
	d8 = j + 1
	d9 = ch + bE
ar:
	ea = bE
	eb = d7
	ec = bG
	ed = d8
	ee = x
	ef = d9
as:
	hZ = m.G1
	if hZ == 0 {
		goto at
	}
	ej = ea
	ek = eb
	el = n
au:
	af = ej
	ag = ek
	P = t
	Q = ec
	C = ef
	D = d
	R = ad
	E = ed
	S = el
	ah = ae
	ai = ee
a:
	h1 = m.G1
	if h1 == 0 {
		goto av
	}
	aV = af
	en = ag
	eo = P
aw:
	h2 = m.G1
	if h2 == 0 {
		goto ax
	}
	es = aV
	et = en
	eu = eo
	ev = Q
ay:
	ew = es
	ex = et
	ey = eu
	ez = ev
	ck = C
	cl = D
	eA = E
	eB = S
az:
	h3 = m.G1
	if h3 != 0 {
		goto aA
	}
	bP = 0
	cm = 4
	cn = bP
	eC = bP
	L = ck
	T = bP
	U = bP
	V = eB
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = h4 + cm
	h5 = *(*int32)(unsafe.Add(a, uint32(co-4)))
	if 0 <= h5 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(co+1))))
	if h6 == 0 {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	eD = cp - 1
	eE = 255
	if uint32((cp^eD)&eE) <= uint32(eD&eE) {
		W = L
		X = T
		Y = U
		aj = V
		goto b
	}
	switch base.I32_ctz(cp) - 2 {
	case 0, 3:
		goto aC
	case 1, 2:
		goto aD
	default:
		W = L
		X = T
		Y = U
		aj = V
	}
b:
	eK = cm + 12
	eL = eC + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL < h8 {
		cm = eK
		cn = cn + 8
		eC = eL
		L = W
		T = X
		U = Y
		V = aj
		goto aB
	}
	eM = eK
	eN = 1
	eO = X
	eP = W
	eQ = base.B2i32(Y != 0)
aE:
	aW = eM
	F = eN
	G = eO
	ar = eP
	as = cl
	v = eA
	H = eQ
i:
	h9 = m.G1
	if h9 == 0 {
		goto aF
	}
	cr = aW
	cs = H
	ct = F
	cu = G
	cv = ar
	cw = as
	cx = v
p:
	ig = m.G1
	if ig == 0 {
		goto aG
	}
	eT = cr
	cy = c
	eU = cs
	eV = ct
	eW = cu
	eX = cx
	eY = i
aH:
	ii = m.G1
	if ii == 0 {
		goto aI
	}
	e0 = Z
aJ:
	g = cy
	ak = eU
	aX = eV
	al = eW
	N = eX
	aY = eY
	aZ = e0
j:
	ik = m.G1
	if ik != 0 {
		goto aK
	}
	if aX == 0 {
		goto aL
	}
	e1 = ak & al
	if N != 0 {
		goto aM
	}
	if e1 != 0 {
		goto aN
	}
	if (ak|al)&1 != 0 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4703696862291427328
	at = 750000
k:
	ff = 1
	if at <= ff {
		goto aP
	}
	fg = at
aQ:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = fg
aR:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aZ
	e9 = 0
aS:
	a0 = aY
	a1 = e9
l:
	im = m.G1
	if im == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 80
	fr = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iw = *(*int64)(unsafe.Add(a, uint32(e)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fF = *(*int32)(unsafe.Add(a, uint32(e)+64))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+72))
	fI = *(*int32)(unsafe.Add(a, uint32(e)+76))
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = fs
	bl = fJ
	av = ft
	cD = fu
	aw = fv
	ax = fw
	ay = fx
	az = fy
	aA = fz
	bT = fA
	aB = fB
	cE = fC
	aC = fD
	cF = fE
	aD = fF
	aE = fG
	aF = fH
	aG = fI
	cz = iw
	goto A
c:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = bi
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bh
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 80
	m.StepsLeft = b
	return 0
B:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	am = fQ
	goto C
D:
	fS = m.G0
	cG = fS - 32
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+108))
	an = base.B2i32(fT == 0)
	I = cH
	i = cG
	goto E
F:
	cI = fU
	goto G
H:
	fV = m.G1
	cJ = 0
	if base.B2i32(fV == cJ)|base.B2i32(am == cJ) != 0 {
		goto aU
	}
	bU = bl
aV:
	fY = m.G1
	if fY == 0 {
		goto aW
	}
	c = bU
	goto I
aU:
	cK = 0
	m.StepsLeft = b - 1
	fW = Fn1608(m, 16879065, cK)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		a2 = au
		a3 = bl
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		a8 = ay
		a9 = az
		ba = aA
		bb = bT
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bk = cz
		bi = cK
		goto c
	}
	bU = fW
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bU
	a0 = i
	a1 = 1
	goto l
J:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ix = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	f1 = *(*int32)(unsafe.Add(a, _consts[57]))
	aH = f1
	o = f0
	bQ = ix
	goto K
L:
	cL = f2
	goto M
N:
	m.StepsLeft = b - 1
	f4 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	cM = 1
	f5 = m.G1
	if f5 == cM {
		a2 = aH
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bk = bQ
		bi = cM
		goto c
	}
	bm = f4
	goto O
P:
	f7 = base.B2i32(bm == 0)
	if bm == 0 {
		bn = f7
		goto o
	}
	a0 = i
	a1 = 7
	goto l
Q:
	bj = bQ
	goto R
S:
	m.StepsLeft = b - 1
	ga = Fn1588(m, bj)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		a2 = bn
		a3 = c
		a4 = av
		a5 = an
		a6 = aw
		a7 = ax
		a8 = ay
		a9 = az
		ba = aA
		bb = o
		bc = aB
		bd = aC
		be = aD
		bf = aE
		bg = aF
		bh = aG
		bk = bj
		bi = 2
		goto c
	}
	aI = ga
	goto T
U:
	if aI == 0 {
		a0 = i
		a1 = 7
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI
	cN = 0
	gd = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = base.B2i32(cN < gd)
	Z = cN
	goto V
W:
	if bo != 0 {
		ao = 0
		cO = ao
		cP = ao
		cQ = ao
		cR = ao
		cS = ao
		cT = ao
		bq = o + 1
		goto X
	}
	bp = 0
	aW = bo
	F = 1
	G = bp
	ar = bp
	as = aI
	v = bp
	H = bp
	goto i
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = cZ + w*12
	gg = *(*int32)(unsafe.Add(a, uint32(bV)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+4)))
	p = gg
	J = bV
	q = c0
	br = base.B2i32(c0 == 64)
	aJ = cZ
	goto aa
ab:
	if br != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = br
		goto f
	}
	ab = base.B2i32(q != 2)
	if base.B2i32(ab == 0)&base.B2i32(o <= p) != 0 {
		s = p
		aP = J
		t = w
		K = q
		l = k
		ad = aa
		ae = ab
		goto f
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(J)+5)))
	if gi == 0 {
		af = p
		ag = J
		P = w
		Q = q
		C = k
		D = d
		R = aa
		E = j
		S = n
		ah = ab
		ai = x
		goto a
	}
	gj = base.B2i32(p < 0)
	if p < 0 {
		goto d
	}
	if o <= p {
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gk - 65 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
d:
	c1 = 0
	c2 = base.B2i32(aa == c1)
	if c2 == c1 {
		goto aZ
	}
	if gj&base.B2i32(ab == 0) != 0 {
		bZ = w
		dd = q
		de = ab
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = w + 1
	if bW < c3 {
		goto a0
	}
	bY = c3
	da = J
	db = bW
a1:
	bu = 0
	dc = base.B2i32(bu < bY)
	if bu < bY {
		ew = dc
		ex = da
		ey = db
		ez = bu
		ck = k
		cl = d
		eA = j
		eB = n
		goto az
	}
	aW = dc
	F = 1
	G = bu
	ar = k
	as = d
	v = j
	H = 0
	goto i
r:
	dn = k + d
	if dk == 65 {
		goto a2
	}
	b1 = 71
a3:
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	do = k + 1
	bv = d + do
	b2 = dn
	aK = dj
	b3 = b1
	bw = do
	bx = dl
	by = dm
	goto ac
s:
	gl = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+p))))
	if gm == 0 {
		di = p
		dj = w
		dk = q
		dl = aa
		dm = ab
		goto r
	}
	goto d
aX:
	if 2 <= uint32((q-65)&255) {
		goto d
	}
	goto s
aY:
	if q != 66 {
		goto d
	}
	goto s
aZ:
	af = c2
	ag = J
	P = w
	Q = q
	C = k
	D = d
	R = 1
	E = j
	S = n
	ah = ab
	ai = x
	goto a
q:
	gs = 61
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(gs)
	b0 = 1
	df = bZ << 3
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = df + gt
	dh = n + b0
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	af = dg
	ag = df
	P = bZ
	Q = dd
	C = k + b0
	D = d
	R = b0
	E = j
	S = dh
	ah = de
	ai = x
	goto a
a0:
	O = J + 17
	ac = bW
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(O-5)))
	bs = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if z != 2 {
		goto a5
	}
	c5 = base.B2i32(o <= y)
	if o <= y {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c5
		goto f
	}
	bt = c5
a6:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if gn == 0 {
		goto a7
	}
	if y < 0 {
		goto e
	}
	if o <= y {
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I)+96))
	switch gp - 65 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
e:
	c6 = base.B2i32(z != 2)
	c7 = 0
	if base.B2i32(c6 == c7)&base.B2i32(y < c7) != 0 {
		bZ = ac
		dd = c6
		de = bt
		goto q
	}
	c8 = O + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = ac + 1
	if bX < c9 {
		O = c8
		ac = bX
		goto a4
	}
	bY = c9
	da = c8
	db = bX
	goto a1
a5:
	c4 = base.B2i32(z == 64)
	if z == 64 {
		s = y
		aP = O
		t = ac
		K = z
		l = k
		ad = bs
		ae = c4
		goto f
	}
	bt = c4
	goto a6
a7:
	af = y
	ag = O
	P = ac
	Q = z
	C = k
	D = d
	R = bs
	E = j
	S = n
	ah = bt
	ai = x
	goto a
t:
	gq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+y))))
	if gr != 0 {
		goto e
	}
	di = y
	dj = ac
	dk = z
	dl = bs
	dm = bt
	goto r
a9:
	if z != 66 {
		goto e
	}
	goto t
a8:
	if 1 < uint32((z-65)&255) {
		goto e
	}
	goto t
a2:
	b1 = 76
	goto a3
ad:
	b4 = 0
	gv = m.G1
	if gv == 2 {
		goto ba
	}
	bz = 6
	aM = bv
	b5 = 16905244
	bA = i
	dp = b4
bb:
	gF = m.G1
	if gF == 2 {
		goto bc
	}
	dq = b4
bd:
	gM = m.G1
	if gM == 0 {
		goto be
	}
	r = dp
	ds = b4
bf:
	gO = m.G1
	if gO == 0 {
		goto bg
	}
	b6 = bz
bh:
	gP = m.G1
	du = 0
	if base.B2i32(gP == du)|base.B2i32(dq == du) != 0 {
		goto bi
	}
bj:
	gR = m.G1
	if gR == 0 {
		goto bk
	}
u:
	gU = m.G1
	if gU == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g4 = m.G1
	if g4 == 1 {
		a2 = bv
		a3 = c
		a4 = b2
		a5 = aK
		a6 = b3
		a7 = bw
		a8 = d
		a9 = bx
		ba = j
		bb = o
		bc = n
		bd = by
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bk = bj
		bi = 3
		goto c
	}
	A = dv
	goto ae
ba:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 20
	gz = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(aL)))
	gB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	bz = gA
	aM = gB
	b5 = gC
	bA = gD
	dp = gE
	goto bb
bm:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = b6
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = r
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 20
	dv = 0
	goto v
bc:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	dq = gL
	goto bd
be:
	gN = m.G0
	dr = gN - 32
	m.G0 = dr
	r = dr
	ds = base.B2i32(bz <= 0)
	goto bf
bg:
	if ds != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bz
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dt
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aM
	b6 = r + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1592(m, b6, b5, bA)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		goto bm
	}
	goto bj
bk:
	gS = *(*int32)(unsafe.Add(a, uint32(r)+24))
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+gS))) = uint8(gT)
	goto u
bl:
	m.G0 = r + 32
	dv = aM
	goto v
af:
	if A&3 == 0 {
		ap = A
		goto m
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if g6 == 0 {
		goto bn
	}
	bB = A + 1
	if bB&3 == 0 {
		ap = bB
		goto m
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if g7 == 0 {
		aO = bB
		goto n
	}
	bC = A + 2
	if bC&3 == 0 {
		ap = bC
		goto m
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if g8 == 0 {
		aO = bC
		goto n
	}
	dw = 3
	bD = A + dw
	if bD&dw == 0 {
		ap = bD
		goto m
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if g9 == 0 {
		aO = bD
		goto n
	}
	b7 = A + 4
	if b7&3 != 0 {
		aO = b7
		goto n
	}
	ap = b7
m:
	dx = ap - 5
	dy = ap - 4
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = 4
	dA = dx + dz
	b8 = dy + dz
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	dC = -2139062144
	if (16843008-dB|dB)&dC == dC {
		dx = dA
		dy = b8
		goto bo
	}
	dD = dA
	b9 = b8
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = 1
	dF = dD + dE
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if ha != 0 {
		dD = dF
		b9 = b9 + dE
		goto bp
	}
	aO = dF
n:
	ca = aO - A
bq:
	dG = aK << 3
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dH = dG + hb
	dI = 1
	dJ = n + dI
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ
	af = ca
	ag = dH
	P = aK
	Q = dG
	C = bw
	D = ca + d
	R = bx
	E = j + dI
	S = dJ
	ah = by
	ai = x
	goto a
bn:
	ca = 0
	goto bq
ag:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+t*12)+5)))
	hd = base.B2i32(dK == 0)
	if dK == 0 {
		cr = s
		cs = hd
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	he = base.B2i32(s < 0)
	if s < 0 {
		cr = s
		cs = he
		ct = t
		cu = K
		cv = l
		cw = d
		cx = j
		goto p
	}
	aQ = base.B2i32(s != bq)
	goto ah
ai:
	if aQ != 0 {
		hh = 77
		*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(hh)
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
		dP = l + 1
		bE = dP
		bF = d + dP
		bG = i + 16
		goto aj
	}
	dL = 0
	dM = base.B2i32(x == dL)
	if dM != dL {
		dN = l + d
		hg = 114
		*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(hg)
		dO = 1
		ea = dN
		eb = aQ
		ec = K
		ed = j
		ee = dO
		ef = l + dO
		goto as
	}
	af = dM
	ag = aQ
	P = t
	Q = K
	C = l
	D = d
	R = ad
	E = j
	S = n
	ah = ae
	ai = 1
	goto a
ak:
	cb = 0
	hj = m.G1
	if hj == 2 {
		goto br
	}
	bH = 6
	aS = bF
	cc = 16905244
	bI = bG
	dQ = cb
bs:
	ht = m.G1
	if ht == 2 {
		goto bt
	}
	dR = cb
bu:
	hA = m.G1
	if hA == 0 {
		goto bv
	}
	u = dQ
	dT = cb
bw:
	hC = m.G1
	if hC == 0 {
		goto bx
	}
	cd = bH
by:
	hD = m.G1
	dV = 0
	if base.B2i32(hD == dV)|base.B2i32(dR == dV) != 0 {
		goto bz
	}
bA:
	hF = m.G1
	if hF == 0 {
		goto bB
	}
w:
	hI = m.G1
	if hI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hS = m.G1
	if hS == 1 {
		a2 = bE
		a3 = c
		a4 = bF
		a5 = t
		a6 = bG
		a7 = l
		a8 = d
		a9 = ad
		ba = j
		bb = o
		bc = n
		bd = ae
		be = Z
		bf = x
		bg = aJ
		bh = bq
		bk = bj
		bi = 4
		goto c
	}
	B = dW
	goto al
br:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 20
	hn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	hp = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bH = ho
	aS = hp
	cc = hq
	bI = hr
	dQ = hs
	goto bs
bD:
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = 0
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 4
	hO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cd
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = u
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 20
	dW = 0
	goto x
bt:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	dR = hz
	goto bu
bv:
	hB = m.G0
	dS = hB - 32
	m.G0 = dS
	u = dS
	dT = base.B2i32(bH <= 0)
	goto bw
bx:
	if dT != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bH
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dU
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aS
	cd = u + 8
	goto by
bz:
	m.StepsLeft = b - 1
	Fn1592(m, cd, cc, bI)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		goto bD
	}
	goto bA
bB:
	hG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+hG))) = uint8(hH)
	goto w
bC:
	m.G0 = u + 32
	dW = aS
	goto x
am:
	d7 = B
	d8 = j
	d9 = l
	goto ar
an:
	ch = 0
	goto aq
at:
	eg = t << 3
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = eg + h0
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(ci)+4)) = uint8(eh)
	ei = n + eh
	*(*int32)(unsafe.Add(a, uint32(ci))) = ei
	ej = ci
	ek = eg
	el = ei
	goto au
av:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = P + 1
	em = base.B2i32(bN < bM)
	if bN < bM {
		cU = bM
		cV = em
		w = bN
		cW = Q
		k = C
		d = D
		aa = R
		j = E
		n = S
		cX = ah
		x = ai
		cY = aJ
		goto Y
	}
	aV = bM
	en = em
	eo = bN
	goto aw
ax:
	cj = 0
	if R != 0 {
		goto bE
	}
	eq = 1
	bO = 0
	er = base.B2i32(aV <= bO)
	if aV <= bO {
		aW = er
		F = eq
		G = cj
		ar = C
		as = D
		v = E
		H = bO
		goto i
	}
	es = er
	et = bO
	eu = eq
	ev = cj
	goto ay
bE:
	ep = 0
	aW = aV
	F = ep
	G = cj
	ar = C
	as = D
	v = E
	H = ep
	goto i
aA:
	eM = ew
	eN = ey
	eO = ez
	eP = ck
	eQ = ex
	goto aE
y:
	*(*uint8)(unsafe.Add(a, uint32(L+cl))) = uint8(eH)
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eI = 1
	eJ = V + eI
	*(*int32)(unsafe.Add(a, uint32(cn+h7))) = eJ
	W = L + eI
	X = eF
	Y = eG
	aj = eJ
	goto b
aC:
	if T != 0 {
		goto bF
	}
	eF = 1
	eG = U
	eH = 62
	goto y
aD:
	if U == 0 {
		eF = T
		eG = 1
		eH = 60
		goto y
	}
	W = L
	X = T
	Y = 1
	aj = V
	goto b
bF:
	W = L
	X = 1
	Y = U
	aj = V
	goto b
aF:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ib != 1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	ic = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if base.B2i32(eR == ic+1)&base.B2i32(0 < v) != 0 {
		eT = cq
		cy = c
		eU = H
		eV = F
		eW = G
		eX = v
		eY = i
		goto aH
	}
	if eR != -1 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	if id != 0 {
		goto bG
	}
	eS = 64
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
	g = c
	ak = H
	aX = F
	al = G
	N = v
	aY = i
	aZ = eS
	goto j
bG:
	ie = *(*int32)(unsafe.Add(a, uint32(I)+60))
	if ie != 0 {
		g = c
		ak = H
		aX = F
		al = G
		N = v
		aY = i
		aZ = Z
		goto j
	}
	eS = 192
	goto bH
aG:
	ih = 0
	*(*uint8)(unsafe.Add(a, uint32(cv+cw))) = uint8(ih)
	a0 = i
	a1 = 19
	goto l
aI:
	*(*int32)(unsafe.Add(a, uint32(cy)+32)) = 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(eT)+4)))
	if ij != 0 {
		goto bI
	}
	eZ = 32
bJ:
	e0 = eZ
	goto aJ
bI:
	eZ = 160
	goto bJ
aK:
	e9 = g
	goto aS
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 1
	if N != 0 {
		goto bK
	}
	fh = float64(25)
bL:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fh
	il = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = il | 1
	goto aR
bK:
	fh = float64(25000)
	goto bL
aM:
	if e1 != 0 {
		goto bM
	}
	if (ak|al)&1 != 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
bO:
	bR = float64(50000)
bP:
	cA = base.I64_trunc_sat_f64_s(base.F64_div(bR, float64(40)))
	if N < 2 {
		at = cA
		goto k
	}
	e2 = N - 1
	e3 = 3
	e4 = e2 & e3
	if uint32(e3) <= uint32(N-2) {
		goto bQ
	}
	fb = cA
	fj = bR
bR:
	e7 = e4
	fc = fb
	fk = fj
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = base.I64_div_s(fc, int64(2))
	fl = base.F64_mul(fk, float64(2.5))
	e8 = e7 - 1
	if e8 != 0 {
		e7 = e8
		fc = fd
		fk = fl
		goto bS
	}
	fe = fd
	fm = fl
bT:
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fm
	at = fe
	goto k
bM:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4677104761256804352
	goto bO
bN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4675386774338404352
	bR = float64(37500)
	goto bP
bQ:
	e5 = e2 & -4
	fa = cA
	fi = bR
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = base.I64_div_s(fa, int64(16))
	bS = float64(2.5)
	cC = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(fi, bS), bS), bS), bS)
	e6 = e5 - 4
	if e6 != 0 {
		e5 = e6
		fa = cB
		fi = cC
		goto bU
	}
	if e4 == 0 {
		fe = cB
		fm = cC
		goto bT
	}
	fb = cB
	fj = cC
	goto bR
aN:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694689663036686336
	at = 187500
	goto k
aO:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4702086249555427328
	at = 562500
	goto k
aP:
	fg = ff
	goto aQ
aT:
	m.G0 = a0 + 32
	m.StepsLeft = b
	return a1
}
func Fn2796(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, dp, dq, dr, ds, dt, v, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, w, bP, a6, a7, a8, a9, ba, bb, bc, bd, dE, dF, dG, dH, dI int32
	var dJ, dK, d, dL, dM, ah, dN, bQ, q, bR, bS, bT, x, O, bU, t int32
	var e, dO, be, bV, B, C, ai, c, dP, dQ, aj, dR, dS, ak, dT, bW int32
	var dU, dV, bf, dW, dX, dY, dZ, d0, bX, bY, bZ, bg, d1, d2, al, d3 int32
	var b0, d4, P, z, d5, b1, b2, D, am, d6, d7, an, d8, d9, ao, ea int32
	var eb, ec, bh, ed, ee, b3, ef, eg, b4, b5, b6, b7, bi, eh, ei, ap int32
	var ej, ek, b8, Q, el, b9, E, aq, em, en, ar, eo, ep, as, eq, er int32
	var es, bj, et, eu, ca, ev, ew, cb, cc, cd, ce, bk, ex, ey, at, ez int32
	var eA, bl, cf, eB, cg, au, s, eC, bm, bn, bo, eD, ch, av, bp, bq int32
	var eE, ci, cj, F, R, br, ck, cl, eF, cm, G, H, eG, eH, aw, eI int32
	var eJ, ax, eK, eL, eM, bs, eN, eO, cn, eP, eQ, co, cp, cq, cr, bt int32
	var eR, eS, ay, eT, eU, eV, eW, cs, S, bu, eX, ct, az, cu, cv, cw int32
	var cx, cy, aA, aB, aC, aD, eY, eZ, aE, e0, e1, aF, e2, e3, e4, bv int32
	var e5, e6, cz, e7, e8, cA, cB, cC, cD, bw, e9, fa, aG, fb, fc, bx int32
	var T, aH, U, V, fd, cE, aI, r, fe, cF, aJ, by, ff, cG, cH, I int32
	var W, bz, cI, cJ, fg, cK, J, K, fh, fi, aK, fj, fk, aL, fl, fm int32
	var fn, bA, fo, fp, cL, fq, fr, cM, cN, cO, cP, bB, fs, ft, aM, fu int32
	var fv, fw, fx, cQ, X, bC, fy, cR, aN, cS, cT, cU, cV, cW, aO, aP int32
	var aQ, aR, fz, fA, aS, fB, fC, aT, fD, fE, fF, bD, fG, fH, cX, fI int32
	var fJ, cY, cZ, c0, c1, bE, fK, fL, aU, fM, fN, c2, c3, Y, Z, aa int32
	var fO, c4, L, aV, fP, fQ, aW, fR, fS, aX, fT, fU, fV, bF, fW, fX int32
	var c5, fY, fZ, c6, c7, c8, c9, bG, f0, f1, aY, f2, f3, bH, bI, f4 int32
	var aZ, da, db, dc, dd, de, df, dg, ab, ac, ad, ae, af, ag, f5, dh int32
	var N, A, a0, f6, f7, a1, f8, f9, a2, ga, gb, gc, bJ, gd, ge, gf int32
	var gg, gh, di, dj, dk, bK, gi, gj, a3, gk, gl, bL, bM, gm, dl, gn int32
	var a4, gp, gq, a5, gr, gs, gt, bN, gu, gv, gw, gx, gy, dm, dn, do int32
	var gz, gA, bO, gB, gC, f, g, h, i, j, k, l, n, o, p, gD int32
	var gE, gF, gG, gH, gI, y, gJ, gK, gL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dX, dZ, ee, ef, eu, ev, eO, eP, e6, e7, fp, fq, fH, fI, fX, fY
	_, _, _, _ = ge, gg, gv, gx
	u = 0
	dp = m.G1
	if dp == 2 {
		goto d
	}
	w = l0
	bP = u
	a6 = u
	a7 = u
	a8 = u
	a9 = u
	ba = u
	bb = u
	bc = u
	bd = u
e:
	dE = m.G1
	if dE == 2 {
		goto f
	}
	d = u
g:
	dL = m.G1
	if dL == 0 {
		goto h
	}
	ah = bP
i:
	dN = m.G1
	if dN == 0 {
		goto j
	}
	bQ = bc
	q = bd
k:
	bR = ah
	bS = a6
	bT = a7
	x = a8
	O = a9
	bU = ba
	t = bb
	e = bQ
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto m
	}
	B = bR
	C = bS
	ai = bT
	c = bU
n:
	dP = m.G1
	if dP == 0 {
		goto o
	}
	aj = ai
p:
	dR = m.G1
	if dR == 0 {
		goto q
	}
	ak = aj
r:
	dT = m.G1
	bW = 0
	if base.B2i32(dT == bW)|base.B2i32(d == bW) != 0 {
		goto s
	}
	bf = O
t:
	dW = m.G1
	if dW == 0 {
		goto u
	}
	bY = ak
v:
	bZ = bY
	bg = bf
w:
	d1 = m.G1
	if d1 == 0 {
		goto x
	}
	al = bZ
y:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
A:
	P = al
	z = bg
B:
	d5 = m.G1
	if d5 == 0 {
		goto C
	}
	D = B
	am = C
D:
	d6 = m.G1
	if d6 == 0 {
		goto E
	}
	an = am
F:
	d8 = m.G1
	if d8 == 0 {
		goto G
	}
	ao = an
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bh = ao
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	b5 = bh
	b6 = P
L:
	b7 = b5
	bi = b6
M:
	eh = m.G1
	if eh == 0 {
		goto N
	}
	ap = b7
O:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto P
	}
Q:
	b8 = ap
	Q = bi
R:
	el = m.G1
	if el == 0 {
		goto S
	}
	E = D
	aq = b8
T:
	em = m.G1
	if em == 0 {
		goto U
	}
	ar = aq
V:
	eo = m.G1
	if eo == 0 {
		goto W
	}
	as = ar
X:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 4) != 0 {
		goto Y
	}
	bj = as
Z:
	et = m.G1
	if et == 0 {
		goto aa
	}
	cc = bj
	cd = Q
ab:
	ce = cc
	bk = cd
ac:
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	at = ce
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 5) != 0 {
		goto af
	}
ag:
	bl = at
	cf = bk
ah:
	eB = m.G1
	if eB == 0 {
		goto ai
	}
	au = E
	s = cf
aj:
	eC = m.G1
	if eC == 0 {
		goto ak
	}
	av = au
	bp = bl
	bq = x
al:
	eE = m.G1
	if eE == 0 {
		goto am
	}
	ci = av
	cj = bp
an:
	F = ci
	R = cj
	br = bq
	ck = z
	cl = t
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = m.G1
	if eF == 0 {
		goto ap
	}
	G = ck
	H = cl
aq:
	eG = m.G1
	if eG == 0 {
		goto ar
	}
	aw = br
as:
	eI = m.G1
	if eI == 0 {
		goto at
	}
	ax = aw
au:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 6) != 0 {
		goto av
	}
	bs = ax
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	cp = bs
	cq = H
ay:
	cr = cp
	bt = cq
az:
	eR = m.G1
	if eR == 0 {
		goto aA
	}
	ay = cr
aB:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	eV = m.G1
	if eV == 0 {
		goto aE
	}
	cs = ay
aF:
	S = cs
	bu = bt
aG:
	eX = m.G1
	if eX == 0 {
		goto aH
	}
	cv = F
	cw = R
	cx = G
aI:
	cy = cv
	aA = cw
	aB = S
	aC = cx
	aD = bu
aJ:
	eY = m.G1
	if eY == 0 {
		goto aK
	}
	aE = cy
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	aF = aE
aN:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	bv = aF
aP:
	e5 = m.G1
	if e5 == 0 {
		goto aQ
	}
	cB = bv
	cC = aA
aR:
	cD = cB
	bw = cC
aS:
	e9 = m.G1
	if e9 == 0 {
		goto aT
	}
	aG = cD
aU:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 9) != 0 {
		goto aV
	}
aW:
	bx = aG
	T = bw
	aH = aB
	U = aC
	V = aD
c:
	fd = m.G1
	if fd == 0 {
		goto aX
	}
	aI = bx
	r = s
aY:
	fe = m.G1
	if fe == 0 {
		goto aZ
	}
	aJ = aI
	by = aH
a0:
	ff = m.G1
	if ff == 0 {
		goto a1
	}
	cG = aJ
	cH = T
a2:
	I = cG
	W = cH
	bz = by
	cI = U
	cJ = V
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto a4
	}
	J = cI
	K = cJ
a5:
	fh = m.G1
	if fh == 0 {
		goto a6
	}
	aK = bz
a7:
	fj = m.G1
	if fj == 0 {
		goto a8
	}
	aL = aK
a9:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 10) != 0 {
		goto ba
	}
	bA = aL
bb:
	fo = m.G1
	if fo == 0 {
		goto bc
	}
	cN = bA
	cO = K
bd:
	cP = cN
	bB = cO
be:
	fs = m.G1
	if fs == 0 {
		goto bf
	}
	aM = cP
bg:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 11) != 0 {
		goto bh
	}
bi:
	fw = m.G1
	if fw == 0 {
		goto bj
	}
	cQ = aM
bk:
	X = cQ
	bC = bB
bl:
	fy = m.G1
	if fy == 0 {
		goto bm
	}
	cT = I
	cU = W
	cV = J
bn:
	cW = cT
	aO = cU
	aP = X
	aQ = cV
	aR = bC
bo:
	fz = m.G1
	if fz == 0 {
		goto bp
	}
	aS = cW
bq:
	fB = m.G1
	if fB == 0 {
		goto br
	}
	aT = aS
bs:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 12) != 0 {
		goto bt
	}
	bD = aT
bu:
	fG = m.G1
	if fG == 0 {
		goto bv
	}
	cZ = bD
	c0 = aO
bw:
	c1 = cZ
	bE = c0
bx:
	fK = m.G1
	if fK == 0 {
		goto by
	}
	aU = c1
bz:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 13) != 0 {
		goto bA
	}
bB:
	c2 = aU
	c3 = bE
	Y = aP
	Z = aQ
	aa = aR
bC:
	fO = m.G1
	if fO == 0 {
		goto bD
	}
	L = c2
	aV = c3
bE:
	fP = m.G1
	if fP == 0 {
		goto bF
	}
	aW = aV
bG:
	fR = m.G1
	if fR == 0 {
		goto bH
	}
	aX = aW
bI:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 14) != 0 {
		goto bJ
	}
	bF = aX
bK:
	fW = m.G1
	if fW == 0 {
		goto bL
	}
	c7 = bF
	c8 = r
bM:
	c9 = c7
	bG = c8
bN:
	f0 = m.G1
	if f0 == 0 {
		goto bO
	}
	aY = c9
bP:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 15) != 0 {
		goto bQ
	}
bR:
	bH = aY
	bI = bG
bS:
	f4 = m.G1
	if f4 == 0 {
		goto bT
	}
	dc = L
	dd = e
bU:
	de = dc
	df = bH
	dg = bI
	ab = Y
	ac = Z
	ad = c
	ae = aa
	af = dd
	ag = q
bV:
	f5 = m.G1
	if f5 == 0 {
		goto bW
	}
	N = de
	A = df
	a0 = dg
bX:
	f6 = m.G1
	if f6 == 0 {
		goto bY
	}
	a1 = a0
bZ:
	f8 = m.G1
	if f8 == 0 {
		goto b0
	}
	a2 = a1
b1:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
	bJ = ac
b3:
	gd = m.G1
	if gd == 0 {
		goto b4
	}
	dj = a2
b5:
	dk = dj
	bK = bJ
b6:
	gi = m.G1
	if gi == 0 {
		goto b7
	}
	a3 = dk
b8:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 17) != 0 {
		goto b9
	}
ca:
	bL = a3
	bM = bK
cb:
	gm = m.G1
	if gm == 0 {
		goto cc
	}
	a4 = N
cd:
	gp = m.G1
	if gp == 0 {
		goto ce
	}
	a5 = a4
cf:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 18) != 0 {
		goto cg
	}
	bN = a5
ch:
	gu = m.G1
	if gu == 0 {
		goto ci
	}
	dn = bN
cj:
	do = dn
ck:
	gz = m.G1
	if gz == 0 {
		goto cl
	}
	bO = do
cm:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 19) != 0 {
		goto cn
	}
b:
	m.StepsLeft = b
	return
d:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 40
	dt = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = du
	bP = dD
	a6 = dv
	a7 = dw
	a8 = dx
	a9 = dy
	ba = dz
	bb = dA
	bc = dB
	bd = dC
	goto e
a:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = p
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = o
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 40
	m.StepsLeft = b
	return
f:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	d = dK
	goto g
h:
	if w == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+52))
	ah = base.B2i32(dM <= 0)
	goto i
j:
	if ah != 0 {
		de = ah
		df = a6
		dg = a7
		ab = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		ag = bd
		goto bV
	}
	bQ = 0
	q = w + 80
	goto k
m:
	be = q + e*104
	bV = *(*int32)(unsafe.Add(a, uint32(be)+72))
	B = be + 72
	C = bV
	ai = base.B2i32(bV == 0)
	c = be
	goto n
o:
	if ai != 0 {
		P = ai
		z = O
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[30]))
	aj = base.B2i32(dQ == 0)
	goto p
q:
	if aj != 0 {
		bZ = aj
		bg = O
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = dS
	goto r
s:
	m.StepsLeft = b - 1
	dU = m.T0[ak].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		f = B
		g = C
		h = ak
		i = x
		j = O
		k = c
		l = t
		n = e
		o = q
		p = 0
		goto a
	}
	bf = dU
	goto t
u:
	dX = 18703064
	dY = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = dY - bf
	dZ = 18703100
	d0 = *(*int32)(unsafe.Add(a, _consts[33]))
	bX = d0 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = bX
	bY = bX
	goto v
x:
	d2 = *(*int32)(unsafe.Add(a, _consts[34]))
	al = d2
	goto y
z:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	d4 = m.G1
	if d4 == b0 {
		f = B
		g = C
		h = al
		i = x
		j = bg
		k = c
		l = t
		n = e
		o = q
		p = b0
		goto a
	}
	goto A
C:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = b1
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = b2
	am = base.B2i32(b2 == b1)
	goto D
E:
	if am != 0 {
		b8 = am
		Q = P
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[30]))
	an = base.B2i32(d7 == 0)
	goto F
G:
	if an != 0 {
		b7 = an
		bi = P
		goto M
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[31]))
	ao = d9
	goto H
I:
	m.StepsLeft = b - 1
	eb = m.T0[ao].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = D
		g = ao
		h = P
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 2
		goto a
	}
	bh = eb
	goto J
K:
	ee = 18703064
	b3 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = b3 - bh
	ef = 18703100
	eg = *(*int32)(unsafe.Add(a, _consts[33]))
	b4 = eg - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = b4
	b5 = b4
	b6 = b3
	goto L
N:
	ei = *(*int32)(unsafe.Add(a, _consts[34]))
	ap = ei
	goto O
P:
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = D
		g = ap
		h = bi
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 3
		goto a
	}
	goto Q
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = b9
	aq = base.B2i32(b9 == 0)
	goto T
U:
	if aq != 0 {
		bl = aq
		cf = Q
		goto ah
	}
	en = *(*int32)(unsafe.Add(a, _consts[30]))
	ar = base.B2i32(en == 0)
	goto V
W:
	if ar != 0 {
		ce = ar
		bk = Q
		goto ac
	}
	ep = *(*int32)(unsafe.Add(a, _consts[31]))
	as = ep
	goto X
Y:
	m.StepsLeft = b - 1
	er = m.T0[as].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = E
		g = as
		h = Q
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 4
		goto a
	}
	bj = er
	goto Z
aa:
	eu = 18703064
	ca = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = ca - bj
	ev = 18703100
	ew = *(*int32)(unsafe.Add(a, _consts[33]))
	cb = ew - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = cb
	cc = cb
	cd = ca
	goto ab
ad:
	ey = *(*int32)(unsafe.Add(a, _consts[34]))
	at = ey
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = E
		g = at
		h = bk
		i = x
		j = z
		k = c
		l = t
		n = e
		o = q
		p = 5
		goto a
	}
	goto ag
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = base.B2i32(cg == 0)
	s = cg
	goto aj
ak:
	if au != 0 {
		bx = au
		T = bl
		aH = x
		U = z
		V = t
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	bn = 1
	bo = bm - bn
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	eD = base.B2i32(bn < bm)
	if bn < bm {
		bx = eD
		T = bo
		aH = x
		U = z
		V = t
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = base.B2i32(ch <= 0)
	bp = bo
	bq = ch
	goto al
am:
	if av != 0 {
		cy = av
		aA = bp
		aB = bq
		aC = z
		aD = t
		goto aJ
	}
	ci = s + 8
	cj = 0
	goto an
ap:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	G = cm
	H = base.B2i32(cm == 0)
	goto aq
ar:
	if H != 0 {
		S = br
		bu = H
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, _consts[30]))
	aw = base.B2i32(eH == 0)
	goto as
at:
	if aw != 0 {
		cr = aw
		bt = H
		goto az
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = eJ
	goto au
av:
	m.StepsLeft = b - 1
	eL = m.T0[ax].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = F
		g = R
		h = s
		i = ax
		j = G
		k = c
		l = H
		n = e
		o = q
		p = 6
		goto a
	}
	bs = eL
	goto aw
ax:
	eO = 18703064
	cn = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cn - bs
	eP = 18703100
	eQ = *(*int32)(unsafe.Add(a, _consts[33]))
	co = eQ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = co
	cp = co
	cq = cn
	goto ay
aA:
	eS = *(*int32)(unsafe.Add(a, _consts[34]))
	ay = eS
	goto aB
aC:
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = F
		g = R
		h = s
		i = ay
		j = G
		k = c
		l = bt
		n = e
		o = q
		p = 7
		goto a
	}
	goto aD
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cs = eW
	goto aF
aH:
	ct = F + 4
	az = R + 1
	cu = base.B2i32(az < S)
	if az < S {
		F = ct
		R = az
		br = S
		ck = cu
		cl = bu
		goto ao
	}
	cv = ct
	cw = az
	cx = cu
	goto aI
aK:
	eZ = *(*int32)(unsafe.Add(a, _consts[30]))
	aE = base.B2i32(eZ == 0)
	goto aL
aM:
	if aE != 0 {
		cD = aE
		bw = aA
		goto aS
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[31]))
	aF = e1
	goto aN
aO:
	m.StepsLeft = b - 1
	e3 = m.T0[aF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		f = aF
		g = aA
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 8
		goto a
	}
	bv = e3
	goto aP
aQ:
	e6 = 18703064
	cz = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cz - bv
	e7 = 18703100
	e8 = *(*int32)(unsafe.Add(a, _consts[33]))
	cA = e8 - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = cA
	cB = cA
	cC = cz
	goto aR
aT:
	fa = *(*int32)(unsafe.Add(a, _consts[34]))
	aG = fa
	goto aU
aV:
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		f = aG
		g = bw
		h = s
		i = aB
		j = aC
		k = c
		l = aD
		n = e
		o = q
		p = 9
		goto a
	}
	goto aW
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aI = base.B2i32(cE == 0)
	r = cE
	goto aY
aZ:
	if aI != 0 {
		c2 = aI
		c3 = T
		Y = aH
		Z = U
		aa = V
		goto bC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = base.B2i32(cF <= 0)
	by = cF
	goto a0
a1:
	if aJ != 0 {
		cW = aJ
		aO = T
		aP = by
		aQ = U
		aR = V
		goto bo
	}
	cG = r + 8
	cH = 0
	goto a2
a4:
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	J = cK
	K = base.B2i32(cK == 0)
	goto a5
a6:
	if K != 0 {
		X = bz
		bC = K
		goto bl
	}
	fi = *(*int32)(unsafe.Add(a, _consts[30]))
	aK = base.B2i32(fi == 0)
	goto a7
a8:
	if aK != 0 {
		cP = aK
		bB = K
		goto be
	}
	fk = *(*int32)(unsafe.Add(a, _consts[31]))
	aL = fk
	goto a9
ba:
	m.StepsLeft = b - 1
	fm = m.T0[aL].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		f = I
		g = W
		h = r
		i = aL
		j = J
		k = c
		l = K
		n = e
		o = q
		p = 10
		goto a
	}
	bA = fm
	goto bb
bc:
	fp = 18703064
	cL = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cL - bA
	fq = 18703100
	fr = *(*int32)(unsafe.Add(a, _consts[33]))
	cM = fr - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = cM
	cN = cM
	cO = cL
	goto bd
bf:
	ft = *(*int32)(unsafe.Add(a, _consts[34]))
	aM = ft
	goto bg
bh:
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		f = I
		g = W
		h = r
		i = aM
		j = J
		k = c
		l = bB
		n = e
		o = q
		p = 11
		goto a
	}
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	cQ = fx
	goto bk
bm:
	cR = I + 32
	aN = W + 1
	cS = base.B2i32(aN < X)
	if aN < X {
		I = cR
		W = aN
		bz = X
		cI = cS
		cJ = bC
		goto a3
	}
	cT = cR
	cU = aN
	cV = cS
	goto bn
bp:
	fA = *(*int32)(unsafe.Add(a, _consts[30]))
	aS = base.B2i32(fA == 0)
	goto bq
br:
	if aS != 0 {
		c1 = aS
		bE = aO
		goto bx
	}
	fC = *(*int32)(unsafe.Add(a, _consts[31]))
	aT = fC
	goto bs
bt:
	m.StepsLeft = b - 1
	fE = m.T0[aT].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = aT
		g = aO
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 12
		goto a
	}
	bD = fE
	goto bu
bv:
	fH = 18703064
	cX = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cX - bD
	fI = 18703100
	fJ = *(*int32)(unsafe.Add(a, _consts[33]))
	cY = fJ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = cY
	cZ = cY
	c0 = cX
	goto bw
by:
	fL = *(*int32)(unsafe.Add(a, _consts[34]))
	aU = fL
	goto bz
bA:
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = aU
		g = bE
		h = r
		i = aP
		j = aQ
		k = c
		l = aR
		n = e
		o = q
		p = 13
		goto a
	}
	goto bB
bD:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	L = c4
	aV = base.B2i32(c4 == 0)
	goto bE
bF:
	if aV != 0 {
		bH = aV
		bI = r
		goto bS
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[30]))
	aW = base.B2i32(fQ == 0)
	goto bG
bH:
	if aW != 0 {
		c9 = aW
		bG = r
		goto bN
	}
	fS = *(*int32)(unsafe.Add(a, _consts[31]))
	aX = fS
	goto bI
bJ:
	m.StepsLeft = b - 1
	fU = m.T0[aX].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = L
		g = aX
		h = r
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 14
		goto a
	}
	bF = fU
	goto bK
bL:
	fX = 18703064
	c5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = c5 - bF
	fY = 18703100
	fZ = *(*int32)(unsafe.Add(a, _consts[33]))
	c6 = fZ - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = c6
	c7 = c6
	c8 = c5
	goto bM
bO:
	f1 = *(*int32)(unsafe.Add(a, _consts[34]))
	aY = f1
	goto bP
bQ:
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		f = L
		g = aY
		h = bG
		i = Y
		j = Z
		k = c
		l = aa
		n = e
		o = q
		p = 15
		goto a
	}
	goto bR
bT:
	base.MemoryFill(m, c, int32(0), int32(104))
	aZ = e + 1
	da = *(*int32)(unsafe.Add(a, uint32(w)+52))
	db = base.B2i32(aZ < da)
	if aZ < da {
		bR = db
		bS = bH
		bT = bI
		x = Y
		O = Z
		bU = c
		t = aa
		e = aZ
		goto l
	}
	dc = db
	dd = aZ
	goto bU
bW:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+32))
	N = w + 32
	A = dh
	a0 = base.B2i32(dh == 0)
	goto bX
bY:
	if a0 != 0 {
		bL = a0
		bM = ac
		goto cb
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[30]))
	a1 = base.B2i32(f7 == 0)
	goto bZ
b0:
	if a1 != 0 {
		dk = a1
		bK = ac
		goto b6
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[31]))
	a2 = f9
	goto b1
b2:
	m.StepsLeft = b - 1
	gb = m.T0[a2].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		f = N
		g = A
		h = a2
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = ag
		p = 16
		goto a
	}
	bJ = gb
	goto b3
b4:
	ge = 18703064
	gf = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gf - bJ
	gg = 18703100
	gh = *(*int32)(unsafe.Add(a, _consts[33]))
	di = gh - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = di
	dj = di
	goto b5
b7:
	gj = *(*int32)(unsafe.Add(a, _consts[34]))
	a3 = gj
	goto b8
b9:
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = N
		g = A
		h = a3
		i = ab
		j = bK
		k = ad
		l = ae
		n = af
		o = ag
		p = 17
		goto a
	}
	goto ca
cc:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dl
	*(*int64)(unsafe.Add(a, uint32(N))) = 0
	gn = *(*int32)(unsafe.Add(a, _consts[30]))
	a4 = base.B2i32(gn == dl)
	goto cd
ce:
	if a4 != 0 {
		do = a4
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, _consts[31]))
	a5 = gq
	goto cf
cg:
	m.StepsLeft = b - 1
	gs = m.T0[a5].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		f = a5
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 18
		goto a
	}
	bN = gs
	goto ch
ci:
	gv = 18703064
	gw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = gw - bN
	gx = 18703100
	gy = *(*int32)(unsafe.Add(a, _consts[33]))
	dm = gy - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = dm
	dn = dm
	goto cj
cl:
	gA = *(*int32)(unsafe.Add(a, _consts[34]))
	bO = gA
	goto cm
cn:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = bO
		g = A
		h = bL
		i = ab
		j = bM
		k = ad
		l = ae
		n = af
		o = ag
		p = 19
		goto a
	}
	goto b
	goto b
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cb, cc, cd, c6, c7, c8, c9, da, db, dc, dd, fW, fX, fY int32
	var fZ, f0, f1, f2, de, f3, f4, df, f5, ce, cf, f6, dg, dh, d, h int32
	var di, dj, a9, ap, n, aq, g, dk, ba, i, f7, f8, dl, c, bb, j int32
	var f9, bc, ga, dm, cg, D, f, gb, gc, gd, X, bd, be, ge, dn, do int32
	var ch, dp, gf, gg, af, gh, dq, dr, gi, gj, ds, dt, du, ci, gk, dv int32
	var ag, ar, B, gl, dw, dx, gm, gn, bf, Y, gp, dy, dz, bg, as, gq int32
	var dA, gr, gs, dB, dC, gt, dD, bh, ah, gu, gv, bi, gw, gx, bj, gy int32
	var gz, gA, cj, gB, gC, dE, gD, gE, dF, dG, dH, dI, ck, gF, gG, bk int32
	var gH, gI, dJ, dK, gJ, dL, dM, dN, bl, at, au, gK, cl, cm, gL, gM int32
	var gN, av, gO, dO, dP, dQ, dR, Z, aw, bm, H, gP, bn, gQ, dS, dT int32
	var dU, dV, gR, ax, ay, bo, gS, gT, gU, bp, dW, dX, gV, P, I, cn int32
	var dY, dZ, d0, co, d1, az, d2, bq, d3, cp, d4, d5, cq, br, d6, d7 int32
	var d8, d9, ea, eb, gW, ec, J, ed, gX, bs, gY, Q, gZ, g0, g1, ee int32
	var ef, eg, cr, eh, g2, ei, cs, g3, g4, g5, bt, ej, ct, ek, el, em int32
	var g6, g7, cu, cv, cw, en, eo, g8, aA, ep, K, eq, g9, bu, er, es int32
	var et, bv, ha, hb, bw, hc, hd, bx, he, hf, hg, cx, hh, hi, eu, hj int32
	var hk, ev, ew, ex, ey, by, hl, hm, aB, hn, ho, hp, ez, aa, eA, ai int32
	var eB, eC, hq, cy, eD, eE, cz, cA, hr, hs, ht, bz, eF, eG, eH, bA int32
	var cB, hu, aC, eI, eJ, eK, bB, bC, bD, hv, hw, hx, aD, aE, aF, aG int32
	var hy, hz, bE, hA, hB, R, L, k, l, hC, eL, hD, hE, hF, eM, cC int32
	var eN, ab, eO, hG, hH, bF, hI, hJ, hK, eP, hL, hM, hN, eQ, eR, cD int32
	var hO, cE, bG, cF, bH, bI, hP, hQ, bJ, bK, hR, hS, hT, eS, eT, eU int32
	var W, N, S, T, U, hU, eV, eW, eX, aH, bL, aI, aJ, aK, hV, eY int32
	var aL, E, aM, eZ, cG, cH, aN, cI, aO, aP, cJ, ac, hW, hX, cK, e0 int32
	var hY, bM, bN, hZ, cL, aj, aQ, e1, e2, aR, bO, h0, cM, e3, aS, e4 int32
	var h1, h2, ak, F, cN, bP, aT, bQ, bR, bS, aU, bT, bU, al, h3, h4 int32
	var bV, e5, e6, cO, bW, h5, e7, aV, e8, e9, bX, h6, fa, fb, fc, fd int32
	var h7, h8, aW, bY, h9, fe, am, ia, ad, ib, cP, cQ, cR, ic, id, ff int32
	var fg, ie, ig, fh, cS, fi, fj, ih, ii, ij, ik, il, bZ, aX, b0, cT int32
	var im, fk, in, b1, b2, io, ip, iq, fl, fm, fn, cU, aY, ir, fo, fp int32
	var cV, cW, cX, is, it, iu, cY, cZ, fq, fr, fs, ft, an, V, ao, c0 int32
	var b3, aZ, a0, a1, ae, a2, a3, a4, iv, iw, c1, ix, fu, fv, c2, iy int32
	var iz, iA, a5, iB, iC, b4, iD, iE, iF, b5, c3, iG, fw, iH, b6, iI int32
	var o, p, q, r, s, t, u, v, w, x, y, z, iJ, iK, iL, iM int32
	var iN, iO, G, iP, iQ, iR int32
	var iS, fx, e, fy, fz, fA, b7, b8, a6, fB, fC, c4, b9, a7, fD, c5 int64
	var ca, fE, fF, iT, a8, A int64
	_, _, _, _ = gC, gD, hi, hj
	O = 0
	fG = m.G1
	if fG == 2 {
		goto u
	}
	cb = l0
	cc = l1
	cd = l2
	fx = l3
	c6 = O
	c7 = O
	c8 = O
	c9 = O
	da = O
	db = O
	dc = O
	dd = O
v:
	fW = m.G1
	if fW == 2 {
		goto w
	}
	de = O
x:
	f3 = m.G1
	if f3 == 0 {
		goto y
	}
	ce = c6
	cf = da
z:
	f6 = m.G1
	if f6 == 0 {
		goto A
	}
	dg = c7
	dh = dd
B:
	d = cb
	h = cc
	di = cd
	e = fx
	dj = ce
	a9 = dg
	ap = c8
	n = de
	aq = c9
	g = cf
	dk = db
	ba = dc
	i = dh
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = m.G1
	if f7 == 0 {
		goto D
	}
	c = di
	bb = dj
	j = dk
E:
	f9 = m.G1
	if f9 == 0 {
		goto F
	}
	cg = bb
	D = a9
	f = ba
G:
	gb = m.G1
	if gb == 0 {
		goto H
	}
	X = cg
	bd = ap
	be = aq
I:
	ge = m.G1
	if ge == 0 {
		goto J
	}
	do = bd
K:
	ch = do
	dp = be
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = m.G1
	if gf == 0 {
		goto M
	}
	af = dp
N:
	gh = m.G1
	dq = 0
	if base.B2i32(gh == dq)|base.B2i32(n == dq) != 0 {
		goto O
	}
P:
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	ci = ch
R:
	gk = m.G1
	if gk != 0 {
		goto S
	}
	dv = ci
T:
	ag = dv
	ar = ci
	B = af
e:
	gl = m.G1
	if gl == 0 {
		goto U
	}
	bf = ag
	Y = ar
V:
	gp = m.G1
	if gp == 0 {
		goto W
	}
	bg = bf
	as = D
X:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(n == 1) != 0 {
		goto Y
	}
Z:
	gs = m.G1
	if gs == 0 {
		R = bg
		L = as
		k = Y
		l = B
		goto b
	}
	dB = bg
	dC = as
aa:
	gt = m.G1
	if gt == 0 {
		goto ab
	}
	bh = dB
	ah = dC
ac:
	gu = m.G1
	if gu == 0 {
		goto ad
	}
	bi = bh
ae:
	gw = m.G1
	if gw == 0 {
		goto af
	}
	bj = bi
ag:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(n == 2) != 0 {
		goto ah
	}
	cj = bj
ai:
	gB = m.G1
	if gB == 0 {
		goto aj
	}
	dG = cj
	dH = Y
ak:
	dI = dG
	ck = dH
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	bk = dI
an:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(n == 3) != 0 {
		goto ao
	}
ap:
	dJ = bk
	dK = ck
aq:
	gJ = m.G1
	if gJ == 0 {
		goto ar
	}
	dM = dJ
as:
	dN = dM
	bl = ah
	at = dK
	au = B
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto au
	}
	cm = dN
av:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(n == 4) != 0 {
		goto aw
	}
ax:
	gN = m.G1
	if gN == 0 {
		goto ay
	}
	Z = cm
	aw = bl
	bm = at
	H = au
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
	bn = bm
aB:
	gQ = m.G1
	if gQ == 0 {
		goto aC
	}
	ax = Z
	ay = aw
	bo = bn
aD:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(n == 5) != 0 {
		goto aE
	}
aF:
	gU = m.G1
	if gU == 0 {
		R = ax
		L = ay
		k = bo
		l = H
		goto b
	}
	bp = ax
	dW = ay
	dX = bo
aG:
	gV = m.G1
	if gV == 0 {
		goto aH
	}
	ep = bp
	K = dW
	eq = dX
aI:
	g9 = m.G1
	if g9 == 0 {
		goto aJ
	}
	et = ep
	bv = eq
aK:
	ha = m.G1
	if ha == 0 {
		goto aL
	}
	bw = et
aM:
	hc = m.G1
	if hc == 0 {
		goto aN
	}
	bx = bw
aO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 6) != 0 {
		goto aP
	}
	cx = bx
aQ:
	hh = m.G1
	if hh == 0 {
		goto aR
	}
	ew = cx
	ex = bv
aS:
	ey = ew
	by = ex
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	aB = ey
aV:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(n == 7) != 0 {
		goto aW
	}
aX:
	hp = m.G1
	if hp == 0 {
		goto aY
	}
	ez = aB
	aa = K
	eA = by
	ai = H
aZ:
	eB = ez
	eC = eA
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = m.G1
	if hq == 0 {
		goto a1
	}
	cz = eB
	cA = eC
a2:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(n == 8) != 0 {
		goto a3
	}
a4:
	ht = m.G1
	if ht == 0 {
		goto a5
	}
	eG = cz
	eH = cA
a6:
	bA = eG
	cB = eH
i:
	hu = m.G1
	if hu == 0 {
		goto a7
	}
	bB = bA
	bC = aa
	bD = cB
a8:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(n == 9) != 0 {
		goto a9
	}
ba:
	hx = m.G1
	if hx == 0 {
		R = bB
		L = bC
		k = bD
		l = ai
		goto b
	}
	aD = bB
	aE = bC
	aF = bD
	aG = ai
j:
	hy = m.G1
	if hy == 0 {
		goto bb
	}
	bE = aD
bc:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(n == 10) != 0 {
		goto bd
	}
be:
	R = bE
	L = aE
	k = aF
	l = aG
b:
	hC = m.G1
	if hC == 0 {
		goto bf
	}
	eN = R
	ab = L
bg:
	eO = eN
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto bi
	}
	bF = eO
bj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(n == 11) != 0 {
		goto bk
	}
bl:
	hK = m.G1
	if hK == 0 {
		goto bm
	}
	cD = bF
bn:
	hO = m.G1
	if hO == 0 {
		W = cD
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
	cE = cD
	bG = ab
	cF = k
	bH = l
	bI = f
k:
	hP = m.G1
	if hP == 0 {
		goto bo
	}
	bJ = cE
	bK = cF
bp:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(n == 12) != 0 {
		goto bq
	}
br:
	hT = m.G1
	if hT == 0 {
		goto bs
	}
	eT = bJ
	eU = bG
bt:
	W = eT
	N = eU
	S = bK
	T = bH
	U = bI
d:
	hU = m.G1
	if hU == 0 {
		goto bu
	}
	eX = W
bv:
	aH = eX
	bL = N
	aI = S
	aJ = T
	aK = U
g:
	hV = m.G1
	if hV == 0 {
		goto bw
	}
	aL = d
	E = h
	aM = c
	a6 = e
	eZ = aH
	cG = bL
	cH = aI
	aN = n
	cI = aJ
	aO = g
	aP = j
	cJ = aK
	ac = i
bx:
	hW = m.G1
	if hW == 0 {
		goto by
	}
	ak = aL
	F = E
	cN = aM
	ca = a6
	bP = eZ
	aT = cG
	bQ = cH
	bR = aN
	bS = cI
	aU = aO
	bT = aP
	bU = cJ
	al = ac
l:
	h3 = m.G1
	h4 = m.G1
	if h4 != 0 {
		goto bz
	}
	bV = base.B2i32(aT < 2)
bA:
	if bV != 0 {
		goto bB
	}
	e5 = 1
bC:
	if e5 == 0 {
		cV = bV
		cW = bP
		cX = aT
		goto m
	}
	e6 = bV
	cO = bP
	bW = aT
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = m.G1
	if h5 == 0 {
		goto bE
	}
	aX = e6
	b0 = cO
	cT = bW
bF:
	im = m.G1
	if im == 0 {
		goto bG
	}
	b1 = b0
	b2 = cT
bH:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(bR == 13) != 0 {
		goto bI
	}
bJ:
	iq = m.G1
	if iq == 0 {
		goto bK
	}
	fm = b1
	fn = b2
bL:
	cU = fm
	aY = fn
bM:
	ir = m.G1
	if ir == 0 {
		goto bN
	}
	fp = aX
bO:
	cV = fp
	cW = cU
	cX = aY
m:
	is = m.G1
	if is == 0 {
		goto bP
	}
	fr = cV
	fs = cW
	ft = cX
bQ:
	an = ak
	V = F
	ao = fr
	a8 = ca
	c0 = fs
	b3 = ft
	aZ = bQ
	a0 = bR
	a1 = bS
	ae = aU
	a2 = bT
	a3 = bU
	a4 = al
n:
	iv = m.G1
	if iv == 0 {
		goto bR
	}
	c1 = c0
bS:
	ix = m.G1
	if ix|c1 == 0 {
		goto bT
	}
	c2 = c1
bU:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(a0 == 14) != 0 {
		goto bV
	}
	a5 = c2
bW:
	iB = m.G1
	if iB == 0 {
		goto bX
	}
	b4 = an
bY:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(a0 == 15) != 0 {
		goto bZ
	}
b0:
	iF = m.G1
	if iF == 0 {
		b6 = ae
		goto h
	}
	b5 = b4
	c3 = a5
o:
	iG = m.G1
	if iG == 0 {
		goto b1
	}
b2:
	b6 = ae
h:
	iI = m.G1
	if iI == 0 {
		goto b3
	}
b4:
	m.StepsLeft = b
	return
u:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 52
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(C)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = fL
	cc = fV
	cd = fM
	fx = iS
	c6 = fN
	c7 = fO
	c8 = fP
	c9 = fQ
	da = fR
	db = fS
	dc = fT
	dd = fU
	goto v
a:
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = z
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN + 4
	iO = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = y
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 52
	m.StepsLeft = b
	return
w:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	de = f2
	goto x
y:
	f4 = m.G0
	df = f4 - 32
	m.G0 = df
	f5 = *(*int32)(unsafe.Add(a, uint32(cb)+44))
	ce = f5
	cf = df
	goto z
A:
	if ce != 0 {
		b6 = cf
		goto h
	}
	dg = base.B2i32(cd == 0)
	dh = cc + 80
	goto B
D:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(f8)+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	c = i + dl*104
	bb = a9 & 1
	j = dl
	goto E
F:
	if bb != 0 {
		cE = bb
		bG = a9
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ga = base.B2i32(bc == 0)
	if bc == 0 {
		cE = ga
		bG = bc
		cF = ap
		bH = aq
		bI = ba
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = dm
	D = bc
	f = dm & 2
	goto G
H:
	if f != 0 {
		ez = cg
		aa = D
		eA = ap
		ai = aq
		goto aZ
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	X = 0
	bd = gd
	be = gc
	goto I
J:
	if bd != 0 {
		ag = X
		ar = bd
		B = be
		goto e
	}
	fy = *(*int64)(unsafe.Add(a, uint32(D)+32))
	dn = base.B2i32(e <= fy)
	if e <= fy {
		ag = X
		ar = dn
		B = be
		goto e
	}
	do = dn
	goto K
M:
	gg = *(*int32)(unsafe.Add(a, uint32(D)+24))
	af = gg
	goto N
O:
	dr = 0
	m.StepsLeft = b - 1
	Fn2819(m, d, D, dr)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		o = d
		p = h
		q = c
		A = e
		r = X
		s = D
		t = ch
		u = af
		v = g
		w = j
		x = f
		y = i
		z = dr
		goto a
	}
	goto P
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ds != 0 {
		ci = ds
		goto R
	}
	dt = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dt != 0 {
		ag = X
		ar = dt
		B = af
		goto e
	}
	fz = *(*int64)(unsafe.Add(a, uint32(D)+32))
	du = base.B2i32(e <= fz)
	if e <= fz {
		ag = X
		ar = du
		B = af
		goto e
	}
	ch = du
	dp = af
	goto L
S:
	dv = X
	goto T
U:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = base.B2i32(B <= dw)
	if B <= dw {
		aD = ag
		aE = D
		aF = dx
		aG = B
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	bf = base.B2i32(B <= gn)
	Y = dx
	goto V
W:
	if bf != 0 {
		dB = bf
		dC = D
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	bg = dz
	as = dy
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2767(m, as, 16978527, g)
	a = m.M
	b = m.StepsLeft
	dA = 1
	gr = m.G1
	if gr == dA {
		o = d
		p = h
		q = c
		A = e
		r = bg
		s = as
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = dA
		goto a
	}
	goto Z
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = base.B2i32(dD == 0)
	ah = dD
	goto ac
ad:
	if bh != 0 {
		dJ = bh
		dK = Y
		goto aq
	}
	gv = *(*int32)(unsafe.Add(a, _consts[30]))
	bi = base.B2i32(gv == 0)
	goto ae
af:
	if bi != 0 {
		dI = bi
		ck = Y
		goto al
	}
	gx = *(*int32)(unsafe.Add(a, _consts[31]))
	bj = gx
	goto ag
ah:
	m.StepsLeft = b - 1
	gz = m.T0[bj].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bj
		s = ah
		t = Y
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 2
		goto a
	}
	cj = gz
	goto ai
aj:
	gC = 18703064
	dE = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = dE - cj
	gD = 18703100
	gE = *(*int32)(unsafe.Add(a, _consts[33]))
	dF = gE - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = dF
	dG = dF
	dH = dE
	goto ak
am:
	gG = *(*int32)(unsafe.Add(a, _consts[34]))
	bk = gG
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bk
		s = ah
		t = ck
		u = B
		v = g
		w = j
		x = f
		y = i
		z = 3
		goto a
	}
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	dL = B - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dL
	dM = dL
	goto as
au:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cl != 0 {
		R = cl
		L = bl
		k = at
		l = au
		goto b
	}
	cm = cl
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2820(m, d, c)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cm
		s = bl
		t = at
		u = au
		v = g
		w = j
		x = f
		y = i
		z = 4
		goto a
	}
	goto ax
ay:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gO = base.B2i32(av == 0)
	if av == 0 {
		R = gO
		L = av
		k = at
		l = au
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	dQ = 8
	dR = (dP<<(uint(dQ)%32) | int32(uint32(dP)>>(uint(dQ)%32))) & 65535
	Z = dR
	aw = av
	bm = base.B2i32(dR == 0)
	H = dO
	goto az
aA:
	if bm != 0 {
		ep = Z
		K = aw
		eq = bm
		goto aI
	}
	bn = base.B2i32(uint32(Z) < 4)
	goto aB
aC:
	if bn == 0 {
		goto b5
	}
	dU = bn
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 267
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	gR = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gR
	ax = g + 16
	ay = dV
	bo = dU
	goto aD
b5:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dT = base.B2i32(Z < dS)
	if Z < dS {
		bp = Z
		dW = aw
		dX = dT
		goto aG
	}
	dU = dT
	goto b6
aE:
	m.StepsLeft = b - 1
	Fn2767(m, ay, 16978527, ax)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = d
		p = h
		q = c
		A = e
		r = ax
		s = ay
		t = bo
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 5
		goto a
	}
	goto aF
aH:
	P = bp + H
	I = c + 88
	cn = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= cn {
		goto b7
	}
	dY = 255
	dZ = cn & dY
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(P)+1)))
	co = d0 & dY
	if 0 <= d0 {
		goto b8
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	az = (d1&127 | dZ<<14) & 2080895
	if 0 <= d1 {
		goto b9
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	bq = (co<<14 | d2&127) & 2080895
	if 0 <= d2 {
		goto ca
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	cp = d3 | az<<14
	d4 = base.I32_extend8_s(d3)
	if 0 <= d4 {
		goto cb
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+5)))
	cq = d5&255 | bq<<14
	br = bq | az<<7
	if 0 <= d5 {
		goto cc
	}
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(P)+6)))
	d7 = d6&255 | cp<<14
	if 0 <= d6 {
		goto cd
	}
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(P)+7)))
	ea = d9&255 | cq<<14
	eb = d7 & 2080895
	if 0 <= d9 {
		goto ce
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	ec = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea<<8&532709120|(gW|eb<<(uint(ec)%32))) | base.I64_extend_i32_u(int32(uint32(d4)>>3)&ec|br<<4)<<32
	J = 9
c:
	ed = J + bp
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ed)
	gX = m.G0
	bs = gX - 16
	m.G0 = bs
	gY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if gY == 0 {
		goto cf
	}
cg:
	m.G0 = bs + 16
	R = ed
	L = I
	k = J
	l = H
	goto b
b7:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cn) & 255
	J = 1
	goto c
b8:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(dZ<<7&16256 | co)
	J = 2
	goto c
b9:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(az | co<<7&16256)
	J = 3
	goto c
ca:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bq | az<<7)
	J = 4
	goto c
cb:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cp|bq<<7) | base.I64_extend_i32_u(int32(uint32(az)>>18))<<32
	J = 5
	goto c
cc:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cq|cp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>18))<<32
	J = 6
	goto c
cd:
	d8 = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(d7&-266354561|cq<<(uint(d8)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(br)>>11))<<32
	J = d8
	goto c
ce:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ea&-266354561|eb<<7) | base.I64_extend_i32_u(int32(uint32(br)>>4))<<32
	J = 8
	goto c
cf:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+68))
	if g0 == 1 {
		goto ch
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	bt = g5 + Q
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	ct = ej & 255
	if 0 <= ej {
		goto ci
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(bt)+1)))
	el = ek & 255
	if 0 <= ek {
		goto cj
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(bt)+2)))
	if 0 <= em {
		goto ck
	}
	m.StepsLeft = b - 1
	g6 = Fn2821(m, bt, bs+8)
	a = m.M
	b = m.StepsLeft
	g7 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cu = g6
	cv = g7 & 2147483647
p:
	cw = cv
	en = cu + Q
cl:
	eo = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = int32(uint32(cw) >> (uint(eo) % 32))
	g8 = cw & eo
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g8)
	aA = en
f:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(aA)
	goto cg
ch:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(g1)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if ee < eg {
		goto cm
	}
	cr = eg
cn:
	if cr <= Q {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ef)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(eh+Q))))
	if g2 != 0 {
		goto cp
	}
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(ei)
	cs = Q + ei
	if cr <= cs {
		goto q
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cs+eh))))
	if g3 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 1
	aA = Q + 2
	goto f
cm:
	cr = ee
	goto cn
co:
	aA = Q
	goto f
cp:
	aA = Q
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	aA = cs
	goto f
ci:
	cw = ct
	en = Q + 1
	goto cl
cj:
	cu = 2
	cv = ct<<7&16256 | el
	goto p
ck:
	cu = 3
	cv = el<<7&16256 | ct<<14&2080768 | em
	goto p
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(K)+4))
	er = *(*int32)(unsafe.Add(a, uint32(K)+8))
	es = base.B2i32(bu <= er)
	if bu <= er {
		dN = es
		bl = K
		at = bu
		au = H
		goto at
	}
	et = es
	bv = bu
	goto aK
aL:
	hb = *(*int32)(unsafe.Add(a, _consts[30]))
	bw = base.B2i32(hb == 0)
	goto aM
aN:
	if bw != 0 {
		ey = bw
		by = bv
		goto aT
	}
	hd = *(*int32)(unsafe.Add(a, _consts[31]))
	bx = hd
	goto aO
aP:
	m.StepsLeft = b - 1
	hf = m.T0[bx].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bx
		s = K
		t = bv
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 6
		goto a
	}
	cx = hf
	goto aQ
aR:
	hi = 18703064
	eu = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = eu - cx
	hj = 18703100
	hk = *(*int32)(unsafe.Add(a, _consts[33]))
	ev = hk - 1
	*(*int32)(unsafe.Add(a, _consts[33])) = ev
	ew = ev
	ex = eu
	goto aS
aU:
	hm = *(*int32)(unsafe.Add(a, _consts[34]))
	aB = hm
	goto aV
aW:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		o = d
		p = h
		q = c
		A = e
		r = aB
		s = K
		t = by
		u = H
		v = g
		w = j
		x = f
		y = i
		z = 7
		goto a
	}
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	R = aB
	L = K
	k = by
	l = H
	goto b
a1:
	cy = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if eD != 0 {
		bA = cy
		cB = eD
		goto i
	}
	fA = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	eE = base.B2i32(fA <= e)
	if fA <= e {
		bA = cy
		cB = eE
		goto i
	}
	cz = cy
	cA = eE
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2823(m, d, aa, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		o = d
		p = h
		q = c
		A = e
		r = cz
		s = aa
		t = cA
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 8
		goto a
	}
	goto a4
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eF = base.B2i32(bz == 0)
	if bz == 0 {
		eB = bz
		eC = eF
		goto a0
	}
	eG = bz
	eH = eF
	goto a6
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = base.B2i32(eI <= aC)
	if eI <= aC {
		aD = bA
		aE = aC
		aF = eJ
		aG = ai
		goto j
	}
	eK = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK
	bB = eK
	bC = aC
	bD = eJ
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2824(m, d, c)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bB
		s = bC
		t = bD
		u = ai
		v = g
		w = j
		x = f
		y = i
		z = 9
		goto a
	}
	goto ba
bb:
	if aD != 0 {
		R = aD
		L = aE
		k = aF
		l = aG
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bE = hz
	goto bc
bd:
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bE
		s = aE
		t = aF
		u = aG
		v = g
		w = j
		x = f
		y = i
		z = 10
		goto a
	}
	goto be
bf:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hD = base.B2i32(eL == 0)
	if eL == 0 {
		aH = hD
		bL = L
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f != 0 {
		goto cq
	}
	hF = base.B2i32(b7 < e)
	if !(b7 < e) {
		W = hF
		N = 0
		S = k
		T = l
		U = f
		goto d
	}
cr:
	eM = 0
	cC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cC != 0 {
		W = cC
		N = eM
		S = k
		T = l
		U = f
		goto d
	}
	eN = cC
	ab = eM
	goto bg
cq:
	hE = base.B2i32(e < b7)
	if e < b7 {
		goto cr
	}
	W = hE
	N = 0
	S = k
	T = l
	U = f
	goto d
bi:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bF = hH
	goto bj
bk:
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, d, c, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bF
		s = ab
		t = k
		u = l
		v = g
		w = j
		x = f
		y = i
		z = 11
		goto a
	}
	goto bl
bm:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hL = base.B2i32(eP == 0)
	if eP == 0 {
		aH = hL
		bL = ab
		aI = k
		aJ = l
		aK = f
		goto g
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if f == 0 {
		goto cs
	}
	hN = base.B2i32(b8 <= e)
	if b8 <= e {
		W = hN
		N = ab
		S = k
		T = l
		U = f
		goto d
	}
ct:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eR = base.B2i32(eQ == 0)
	if eQ == 0 {
		eO = eR
		goto bh
	}
	cD = eR
	goto bn
cs:
	hM = base.B2i32(b8 < e)
	if b8 < e {
		goto ct
	}
	W = hM
	N = ab
	S = k
	T = l
	U = f
	goto d
bo:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bJ = g + 28
	bK = hQ
	goto bp
bq:
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32, int32))(m, d, c, bJ)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		o = d
		p = h
		q = c
		A = e
		r = bJ
		s = bG
		t = bK
		u = bH
		v = g
		w = j
		x = bI
		y = i
		z = 12
		goto a
	}
	goto br
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eT = eS
	eU = base.B2i32(eS == 0)
	goto bt
bu:
	if N != 0 {
		aH = W
		bL = N
		aI = S
		aJ = T
		aK = U
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = base.B2i32(eV == 0)
	if eV == 0 {
		aL = d
		E = h
		aM = c
		a6 = e
		eZ = eW
		cG = N
		cH = S
		aN = n
		cI = T
		aO = g
		aP = j
		cJ = U
		ac = i
		goto bx
	}
	eX = eW
	goto bv
bw:
	eY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ak = d
	F = h
	cN = eY
	ca = e
	bP = aH
	aT = j + eY
	bQ = aI
	bR = n
	bS = aJ
	aU = g
	bT = j
	bU = aK
	al = i
	goto l
by:
	fB = *(*int64)(unsafe.Add(a, uint32(aM)+88))
	fC = *(*int64)(unsafe.Add(a, uint32(E)+64))
	if fB == fC {
		goto cu
	}
	cK = base.B2i32(fB < fC)
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+56))
	hY = base.B2i32(cK != e0)
	if cK != e0 {
		an = aL
		V = E
		ao = aM
		a8 = a6
		c0 = hY
		b3 = cG
		aZ = cH
		a0 = aN
		a1 = cI
		ae = aO
		a2 = aP
		a3 = cJ
		a4 = ac
		goto n
	}
	bM = cK
cv:
	if bM != 0 {
		goto cw
	}
	c4 = 9223372036854775807
cx:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = c4
	bN = *(*int32)(unsafe.Add(a, uint32(E)+72))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+52))
	cL = aP + hZ
	aj = aM
	aQ = cL
	e1 = aP ^ 1
	b9 = c4
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 2
	aR = base.I32_div_s(aQ, e2)
	bO = bN + aR<<(uint(e2)%32)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	if h0 == 0 {
		aS = aj
		c5 = b9
		goto r
	}
	cM = ac + e1*104
	a7 = *(*int64)(unsafe.Add(a, uint32(cM)+88))
	fD = *(*int64)(unsafe.Add(a, uint32(aj)+88))
	if a7 == fD {
		ak = aL
		F = E
		cN = aj
		ca = a6
		bP = aQ
		aT = cL
		bQ = cM
		bR = aN
		bS = bO
		aU = aO
		bT = aR
		bU = bN
		al = ac
		goto l
	}
	if base.B2i32(fD < a7) != bM {
		goto cz
	}
	e3 = cM
cA:
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = a7
	aS = e3
	c5 = a7
r:
	e4 = base.I32_div_s(aS-ac, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(e4)
	h1 = base.B2i32(aQ&-2 == 2)
	if aQ&-2 == 2 {
		an = aL
		V = E
		ao = aS
		a8 = a6
		c0 = h1
		b3 = cL
		aZ = e4
		a0 = aN
		a1 = bO
		ae = aO
		a2 = aR
		a3 = bN
		a4 = ac
		goto n
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(bN+(aR^1)<<2))))
	aj = aS
	aQ = aR
	e1 = h2
	b9 = c5
	goto cy
cu:
	hX = *(*int32)(unsafe.Add(a, uint32(E)+56))
	bM = hX
	goto cv
cw:
	c4 = int64(-9223372036854775807 - 1)
	goto cx
cz:
	if bM != base.B2i32(b9 < a7) {
		aS = aj
		c5 = b9
		goto r
	}
	e3 = aj
	goto cA
bz:
	bV = cN
	goto bA
bB:
	e5 = h3
	goto bC
bE:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	if e7 != 0 {
		cV = e7
		cW = cO
		cX = bW
		goto m
	}
	aV = int32(uint32(bW) >> 1)
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	e9 = 2
	bX = e8 + aV<<(uint(e9)%32)
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fa = base.I32_div_s(h6, e9)
	if fa <= aV {
		goto cB
	}
	fd = e8 + aV<<3
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+4)))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(fd))))
	aW = h7
	bY = h8
cC:
	h9 = 0
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(h9)
	fe = F + 80
	am = fe + bY*104
	ia = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if ia != 0 {
		goto cD
	}
	fj = aW
cE:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(fj)
	bZ = 0
s:
	aX = bZ
	b0 = base.B2i32(bZ == 0)
	cT = aV
	goto bF
cB:
	fb = 1
	fc = (aV - fa) << (uint(fb) % 32)
	aW = fc | fb
	bY = fc
	goto cC
cF:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(am)+101)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+101)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+100)))
	ik = ih | (ii | ij)
	*(*uint8)(unsafe.Add(a, uint32(am)+101)) = uint8(ik)
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+101)) = uint8(il)
	bZ = aW
	goto s
cD:
	ad = fe + aW*104
	ib = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if ib == 0 {
		goto cG
	}
	cP = *(*int32)(unsafe.Add(a, uint32(am)+76))
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if cP < cQ {
		goto cH
	}
	cR = cQ
cI:
	if 0 < cR {
		goto cJ
	}
cK:
	fg = cP - cQ
	if fg != 0 {
		cS = fg
		goto t
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(ie)
	fE = *(*int64)(unsafe.Add(a, uint32(am)+88))
	fF = *(*int64)(unsafe.Add(a, uint32(ad)+88))
	if fE == fF {
		goto cF
	}
	ig = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if ig == base.B2i32(fF < fE) {
		goto cL
	}
	fh = 1
cM:
	cS = fh
t:
	if cS < 0 {
		goto cN
	}
	fi = aW
cO:
	fj = fi
	goto cE
cG:
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(bY)
	bZ = 0
	goto s
cH:
	cR = cP
	goto cI
cJ:
	ic = *(*int32)(unsafe.Add(a, uint32(am)+72))
	id = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	m.StepsLeft = b - 1
	ff = Fn9544(m, ic, id, cR)
	a = m.M
	b = m.StepsLeft
	if ff != 0 {
		cS = ff
		goto t
	}
	goto cK
cL:
	fh = -1
	goto cM
cN:
	fi = bY
	goto cO
bG:
	if b0 != 0 {
		cU = b0
		aY = cT
		goto bM
	}
	fk = al + aX*104
	in = *(*int32)(unsafe.Add(a, uint32(fk)+36))
	b1 = in
	b2 = fk
	goto bH
bI:
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, ak, b2, 0)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		o = ak
		p = F
		q = aX
		A = ca
		r = b1
		s = b2
		t = bQ
		u = bS
		v = aU
		w = bT
		x = bU
		y = al
		z = 13
		goto a
	}
	goto bJ
bK:
	fl = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fm = fl
	fn = fl + aX
	goto bL
bN:
	fo = base.B2i32(1 < aY)
	if 1 < aY {
		e6 = fo
		cO = cU
		bW = aY
		goto bD
	}
	fp = fo
	goto bO
bP:
	it = *(*int32)(unsafe.Add(a, uint32(F)+72))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(it)+4)))
	cY = al + iu*104
	iT = *(*int64)(unsafe.Add(a, uint32(cY)+88))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = iT
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fq = base.B2i32(cZ == 0)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(fq)
	if cZ == 0 {
		b6 = aU
		goto h
	}
	fr = cY
	fs = fq
	ft = cZ
	goto bQ
bR:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+60)))
	c1 = base.B2i32(iw == 0)
	goto bS
bT:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)+96))
	fv = base.B2i32(fu == 0)
	if fu == 0 {
		b5 = an
		c3 = fv
		goto o
	}
	c2 = fv
	goto bU
bV:
	m.StepsLeft = b - 1
	iz = Fn2826(m, V)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		o = an
		p = V
		q = ao
		A = a8
		r = c2
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 14
		goto a
	}
	a5 = iz
	goto bW
bX:
	if a5 != 0 {
		b5 = an
		c3 = a5
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(V)+48))
	b4 = iC
	goto bY
bZ:
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32))(m, V, ao)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		o = b4
		p = V
		q = ao
		A = a8
		r = a5
		s = b3
		t = aZ
		u = a1
		v = ae
		w = a2
		x = a3
		y = a4
		z = 15
		goto a
	}
	goto b0
b1:
	fw = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	iH = base.B2i32(fw == 0)
	if fw == 0 {
		d = b5
		h = V
		di = iH
		e = a8
		dj = c3
		a9 = 1
		ap = aZ
		n = a0
		aq = a1
		g = ae
		dk = a2
		ba = a3
		i = a4
		goto C
	}
	goto b2
b3:
	m.G0 = b6 + 32
	goto b4
}
func Fn2818(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, dG, dH, dI, dJ, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, j, bY, bZ, b0, b1, b2, b3, E, b4, F, b5, dW, dX, dY int32
	var dZ, d0, d1, d2, l, d3, d4, b6, b7, aY, c, T, d5, aZ, a0, a1 int32
	var a2, ap, a3, b8, b9, ca, cb, cc, aq, a4, G, d6, d7, cd, d8, d9 int32
	var U, i, n, H, ar, I, ea, eb, as, ec, ed, ee, ef, V, W, eg int32
	var ce, eh, cf, ei, ej, a5, ek, cg, ch, el, em, a6, en, eo, ci, ep int32
	var X, eq, er, cj, ck, Y, es, a7, et, cl, o, a8, eu, ev, at, ew int32
	var ex, au, ey, ez, Z, eA, cm, eB, eC, eD, av, eE, cn, a9, eF, eG int32
	var eH, eI, aw, eJ, co, ba, eK, cp, cq, bb, bc, eL, cr, aa, eM, bd int32
	var cs, ct, cu, cv, cw, f, cx, cy, cz, eN, cA, be, bf, bg, ab, bh int32
	var ax, eO, eP, r, cB, cC, eQ, eR, eS, bi, bj, cD, bk, eT, cE, cF int32
	var ay, ac, az, p, ad, d, eU, cG, eV, eW, eX, J, K, ae, eY, cH int32
	var eZ, e0, e1, bl, e2, cI, bm, e3, e4, e5, af, e6, bn, ag, cJ, e7 int32
	var e8, e9, aA, fa, cK, fb, fc, fd, fe, ff, aB, fg, fh, fi, cL, cM int32
	var bo, fj, fk, fl, fm, fn, fo, fp, bp, fq, fr, ah, aC, fs, cN, ft int32
	var cO, fu, fv, bq, fw, cP, cQ, fx, fy, cR, fz, cS, cT, fA, cU, cV int32
	var fB, fC, fD, fE, fF, fG, aD, fH, fI, fJ, cW, fK, aE, fL, fM, br int32
	var bs, fN, cX, cY, aF, bt, aG, L, fO, fP, cZ, bu, fQ, fR, c0, aH int32
	var bv, bw, bx, c1, fS, fT, c2, aI, c3, fU, by, c4, fV, fW, fX, aJ int32
	var c5, fY, fZ, f0, bz, f1, c6, c7, f2, aK, c8, f3, f4, f5, bA, f6 int32
	var f7, ai, f8, f9, ga, gb, c9, gc, da, gd, db, ge, gf, bB, bC, gg int32
	var bD, gh, gi, s, t, u, v, w, x, y, z, gj, gk, gl, gm, gn int32
	var gp, g, gq, gr, gs int32
	var bE, gt, gu, gv, dc, bF, dd, de, df, bG, dg, dh, N, O, gw, aL int64
	var aj, bH, aM, aN, ak, di, dj, A, aO, bI, aP, aQ, gx, dk, bJ, dl int64
	var dm, B, bK, gy, q, al, bL, bM, bN, dn, do, bO, am, dp, dq, gz int64
	var dr, gA, aR, bP, ds, dt, bQ, bR, aS, du, P, aT, dv, dw, bS, bT int64
	var dx, dy, bU, bV, gB, bW, dz, Q, aU, dA, R, aV, dB, aW, S, aX int64
	var dC, k, bX, dD, dE, an, dF, ao, gC, gD, C, D int64
	_, _, _ = fP, fR, fT
	h = 0
	bE = 0
	dG = m.G1
	if dG == 2 {
		goto p
	}
	j = l0
	bY = h
	bZ = h
	b0 = h
	b1 = h
	b2 = h
	b3 = h
	E = h
	b4 = h
	F = h
	b5 = h
	dc = bE
	bF = bE
	dd = bE
q:
	dW = m.G1
	if dW == 2 {
		goto r
	}
	l = h
s:
	d3 = m.G1
	if d3 == 0 {
		goto t
	}
	aY = bY
	c = b0
	T = b5
	bG = dc
u:
	d5 = m.G1
	if d5 == 0 {
		goto v
	}
	U = aY
	i = bZ
	n = b1
	H = b2
	ar = b3
	I = b4
	aM = bG
	aN = bF
	ak = dd
w:
	ea = m.G1
	if ea == 0 {
		goto x
	}
	as = j
	A = aM
	aO = aN
y:
	ec = m.G1
	if ec == 0 {
		goto z
	}
	V = as
	W = U
A:
	eg = m.G1
	if V != 0 {
		goto B
	}
	ce = 1
C:
	if ce != 0 {
		goto D
	}
	ch = V
E:
	el = m.G1
	if el == 0 {
		goto F
	}
	a6 = ch
	aP = A
	aQ = aO
G:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
	X = W
I:
	eq = m.G1
	if eq == 0 {
		goto J
	}
	cj = a6
	dk = aP
K:
	ck = cj
	Y = X
	bJ = dk
	dl = aQ
L:
	es = m.G1
	if es == 0 {
		goto M
	}
	o = ck
	a8 = Y
	B = bJ
	bK = dl
c:
	eu = m.G1
	if eu == 0 {
		goto N
	}
	at = a8
	q = bK
O:
	ew = m.G1
	if ew == 0 {
		goto P
	}
	au = at
Q:
	ey = m.G1
	if ey == 0 {
		goto R
	}
	Z = au
S:
	eA = m.G1
	if Z != 0 {
		goto T
	}
	cm = 1
U:
	if cm != 0 {
		goto V
	}
	a9 = Z
W:
	eF = m.G1
	if eF != 0 {
		goto X
	}
	al = q * 28
Y:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
	aw = a9
aa:
	eJ = m.G1
	if aw != 0 {
		goto ab
	}
	co = 1
ac:
	if co == 0 {
		cr = o
		aa = aw
		bN = al
		goto ad
	}
	ba = aw
	bL = al
ae:
	eK = m.G1
	if eK == 0 {
		goto af
	}
	cq = o
ag:
	bb = cq
	bc = ba
	bM = bL
d:
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	cr = bb
	aa = bc
	bN = bM
ad:
	eM = m.G1
	if eM == 0 {
		goto ai
	}
	cu = aa
	cv = i
	cw = n
	do = q
aj:
	f = cr
	cx = cu
	cy = cv
	cz = cw
	bO = bN
	am = do
ak:
	eN = m.G1
	if eN == 0 {
		goto al
	}
	ay = cx
	ac = cy
	az = cz
	p = H
	ad = E
	d = F
	bQ = bO
	bR = am
am:
	eU = m.G1
	if eU == 0 {
		goto an
	}
	J = ay
	K = ac
	ae = az
	P = bQ
	aT = bR
ao:
	eY = m.G1
	if ae != 0 {
		goto ap
	}
	cH = 1
aq:
	if cH != 0 {
		goto ar
	}
	bm = ae
as:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(l == 5) != 0 {
		goto at
	}
	af = K
au:
	e6 = m.G1
	if e6 == 0 {
		goto av
	}
aw:
	bn = J
	ag = af
	cJ = bm
	dv = P
	dw = aT
ax:
	e7 = m.G1
	if e7 == 0 {
		goto ay
	}
	aA = bn
	bU = dv
	bV = dw
az:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(l == 6) != 0 {
		goto aA
	}
	aE = ag
aB:
	fL = m.G1
	if fL == 0 {
		goto aC
	}
aD:
	br = aA
	bs = aE
e:
	fN = m.G1
	if fN == 0 {
		goto aE
	}
	bB = br
	bC = bs
f:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
	bD = bC
g:
	gh = m.G1
	if gh == 0 {
		goto aG
	}
a:
	gi = m.G1
	if gi == 0 {
		goto aH
	}
aI:
	m.StepsLeft = b
	return
p:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 68
	dK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gu = *(*int64)(unsafe.Add(a, uint32(e)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	gv = *(*int64)(unsafe.Add(a, uint32(e)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+64))
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = dL
	bY = dV
	bZ = dM
	b0 = dN
	b1 = dO
	b2 = dP
	b3 = dQ
	E = dR
	b4 = dS
	F = dT
	b5 = dU
	dc = gt
	bF = gu
	dd = gv
	goto q
b:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = z
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = T
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 68
	m.StepsLeft = b
	return
r:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	l = d2
	goto s
t:
	d4 = m.G0
	b6 = d4 - 16
	m.G0 = b6
	de = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = de
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	df = *(*int64)(unsafe.Add(a, uint32(b7)+32))
	aY = base.B2i32(df <= de)
	c = b7
	T = b6
	bG = df
	goto u
v:
	if aY == 0 {
		goto aJ
	}
aK:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(d6)
	goto a
aL:
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(j))) = aj
	cd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	d8 = *(*int32)(unsafe.Add(a, uint32(cd)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+68))
	U = base.B2i32(G != 1)
	i = cd
	n = aq
	H = a4
	ar = G
	I = d9
	aM = bH
	aN = aL
	ak = aj
	goto w
aJ:
	aZ = 0
	a0 = aZ
	a1 = c + 56
	a2 = aZ
	ap = aZ
	dg = bG
	dh = bF
	N = int64(-9223372036854775807 - 1)
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	if b8 != 0 {
		aq = a2
		a4 = b8
		G = ap
		aL = dh
		aj = N
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(a3)))
	b9 = 0
	ca = base.B2i32(ap == b9)
	if ca == b9 {
		goto aN
	}
	cc = ca
aO:
	gw = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gw
	aq = a0
	a4 = cc
	G = 1
	aL = O
	aj = O
h:
	bH = dg - 1
	if bH != 0 {
		a0 = a0 + 1
		a1 = a1 + 4
		a2 = aq
		ap = G
		dg = bH
		dh = aL
		N = aj
		goto aM
	}
	if G != 0 {
		goto aL
	}
	goto aK
aP:
	aq = a2
	a4 = cb
	G = ap + base.B2i32(O == N)
	aL = O
	aj = N
	goto h
aN:
	cb = base.B2i32(N <= O)
	if N <= O {
		goto aP
	}
	cc = cb
	goto aO
x:
	if U != 0 {
		o = j
		a8 = U
		B = aM
		bK = aN
		goto c
	}
	if I != 0 {
		o = j
		a8 = U
		B = aM
		bK = aN
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if eb != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(c)))
	as = base.B2i32(di == dj)
	A = di
	aO = dj
	goto y
z:
	if as != 0 {
		ee = *(*int32)(unsafe.Add(a, uint32(c)+16))
		ef = *(*int32)(unsafe.Add(a, _consts[57]))
		V = ef
		W = ee
		goto A
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = as
	Y = ed
	bJ = A
	dl = aO
	goto L
B:
	ce = eg
	goto C
D:
	eh = m.G1
	cf = 0
	if base.B2i32(eh == cf)|base.B2i32(l == cf) != 0 {
		goto aQ
	}
	a5 = V
aR:
	ek = m.G1
	if a5 != 0 {
		goto aS
	}
	cg = 1
aT:
	if cg == 0 {
		bD = i
		goto g
	}
	ch = a5
	goto E
aQ:
	m.StepsLeft = b - 1
	ei = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		s = V
		t = W
		u = i
		v = n
		w = H
		x = E
		y = F
		C = A
		D = aO
		z = 0
		goto b
	}
	a5 = ei
	goto aR
aS:
	cg = ek
	goto aT
F:
	em = base.B2i32(A == 0)
	if A == 0 {
		goto aU
	}
	bI = A << 1
aV:
	a6 = em
	aP = bI
	aQ = bI * 24
	goto G
aU:
	bI = 64
	goto aV
H:
	m.StepsLeft = b - 1
	eo = Fn1591(m, W, aQ)
	a = m.M
	b = m.StepsLeft
	ci = 1
	ep = m.G1
	if ep == ci {
		s = a6
		t = W
		u = i
		v = n
		w = H
		x = E
		y = F
		C = aP
		D = aQ
		z = ci
		goto b
	}
	X = eo
	goto I
J:
	er = base.B2i32(X == 0)
	if X == 0 {
		bD = i
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	gx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cj = er
	dk = gx
	goto K
M:
	a7 = 24
	*(*int64)(unsafe.Add(a, uint32(Y+base.I32_wrap_i64(bJ)*a7))) = ak
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(Y+et*a7)+8)) = -1
	dm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dm + 1
	cl = Y + base.I32_wrap_i64(dm)*a7
	*(*int32)(unsafe.Add(a, uint32(cl)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(cl)+16)) = n
	goto a
N:
	if ar < 2 {
		goto a
	}
	if I == 1 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 0
	gy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	at = ev
	q = gy
	goto O
P:
	if at != 0 {
		f = o
		cx = at
		cy = i
		cz = n
		bO = B
		am = q
		goto ak
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+44))
	au = ex
	goto Q
R:
	if au != 0 {
		bb = o
		bc = au
		bM = B
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, _consts[57]))
	Z = ez
	goto S
T:
	cm = eA
	goto U
V:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(l == 2) != 0 {
		goto aW
	}
	av = Z
aX:
	eE = m.G1
	if av != 0 {
		goto aY
	}
	cn = 1
aZ:
	if cn == 0 {
		ba = av
		bL = B
		goto ae
	}
	a9 = av
	goto W
aW:
	m.StepsLeft = b - 1
	eC = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		s = o
		t = Z
		u = i
		v = n
		w = H
		x = E
		y = F
		C = B
		D = q
		z = 2
		goto b
	}
	av = eC
	goto aX
aY:
	cn = eE
	goto aZ
X:
	al = B
	goto Y
Z:
	m.StepsLeft = b - 1
	eH = Fn1588(m, al)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		s = o
		t = a9
		u = i
		v = n
		w = H
		x = E
		y = F
		C = al
		D = q
		z = 3
		goto b
	}
	aw = eH
	goto aa
ab:
	co = eJ
	goto ac
af:
	cp = base.B2i32(q <= 0)
	if q <= 0 {
		bb = cp
		bc = ba
		bM = bL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 7
	cq = cp
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto a
ai:
	bd = base.I32_wrap_i64(bN)
	if bd != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aa
	dn = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cs = base.I32_wrap_i64(dn) * 24
	ct = cs + aa
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ct
	cu = ct
	cv = bd
	cw = cs
	do = dn
	goto aj
a0:
	base.MemoryFill(m, aa, int32(0), bd)
	goto a1
al:
	if am <= 0 {
		goto a2
	}
	be = 0
	bf = be
	bg = c + 56
	ab = be
	bh = be
	dp = 0
	dq = am
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bg)))
	gz = *(*int64)(unsafe.Add(a, uint32(ax)))
	if ak == gz {
		goto a4
	}
	bi = ab
	bj = bh
	aR = dq
a5:
	bP = dp + 1
	if bP < aR {
		bf = bf + 1
		bg = bg + 4
		ab = bi
		bh = bj
		dp = bP
		dq = aR
		goto a3
	}
	cD = bi
	bk = bj
	ds = bP
	dt = aR
a6:
	eT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cE = eT + (bk + ar*10)
	cF = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ay = cE
	ac = cF
	az = base.B2i32(uint32(cE) <= uint32(cF))
	p = cD
	ad = bk
	d = f + 32
	bQ = ds
	bR = dt
	goto am
a2:
	cA = 0
	cD = cA
	bk = cA
	ds = bO
	dt = am
	goto a6
a4:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eO+ab<<2))) = bf
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = eP + ab*24
	cB = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cC
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dr
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dr
	m.StepsLeft = b - 1
	eQ = Fn2827(m, cB, cC, r+8, r+16)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		goto a7
	}
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	gA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bi = ab + 1
	bj = bh + eS
	aR = gA
	goto a5
a7:
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(eR)
	goto a8
an:
	if az != 0 {
		bn = ay
		ag = ac
		cJ = az
		dv = bQ
		dw = bR
		goto ax
	}
	if ac != 0 {
		goto a9
	}
	cG = 64
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = base.I64_extend_i32_s(cG)
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = aS << 1
	if uint64(aS) < uint64(base.I64_extend_i32_u(ay)) {
		aS = du
		goto bb
	}
	eW = *(*int32)(unsafe.Add(a, _consts[57]))
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	J = eV
	K = eX
	ae = eW
	P = aS
	aT = du
	goto ao
a9:
	cG = ac
	goto ba
ap:
	cH = eY
	goto aq
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(l == 4) != 0 {
		goto bc
	}
	bl = ae
bd:
	e2 = m.G1
	if bl != 0 {
		goto be
	}
	cI = 1
bf:
	if cI == 0 {
		bB = J
		bC = K
		goto f
	}
	bm = bl
	goto as
bc:
	m.StepsLeft = b - 1
	e0 = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		s = f
		t = J
		u = K
		v = ae
		w = p
		x = ad
		y = d
		C = P
		D = aT
		z = 4
		goto b
	}
	bl = e0
	goto bd
be:
	cI = e2
	goto bf
at:
	m.StepsLeft = b - 1
	e4 = Fn1591(m, K, P)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		s = f
		t = J
		u = K
		v = bm
		w = p
		x = ad
		y = d
		C = P
		D = aT
		z = 5
		goto b
	}
	af = e4
	goto au
av:
	if af == 0 {
		bB = J
		bC = af
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*uint32)(unsafe.Add(a, uint32(f)+40)) = uint32(P)
	goto aw
ay:
	if I != 0 {
		br = bn
		bs = ag
		goto e
	}
	bS = *(*int64)(unsafe.Add(a, uint32(c)))
	bT = base.I64_extend_i32_s(ad)
	dx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	e8 = base.B2i32(bT+dx <= bS)
	if bT+dx <= bS {
		br = e8
		bs = ag
		goto e
	}
	dy = bS + bT
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = e9
	bU = dy
	bV = dy * 48
	goto az
aA:
	cK = 0
	fb = m.G1
	if fb == 2 {
		goto bg
	}
	cL = cK
	cM = cK
	bo = aA
	bW = bV
bh:
	fj = m.G1
	if fj == 2 {
		goto bi
	}
	bp = h
bj:
	fq = m.G1
	if fq == 0 {
		goto bk
	}
	ah = cL
	aC = cM
bl:
	fs = m.G1
	if ah != 0 {
		goto bm
	}
	cN = 1
bn:
	if cN != 0 {
		goto bo
	}
	cQ = ah
bp:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(bp == 1) != 0 {
		goto bq
	}
	cS = aC
br:
	cT = cS
bs:
	fA = m.G1
	if fA == 0 {
		cW = cT
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fK = m.G1
	if fK == 1 {
		s = f
		t = aA
		u = ag
		v = cJ
		w = p
		x = ad
		y = d
		C = bU
		D = bV
		z = 6
		goto b
	}
	aE = cW
	goto aB
bg:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 20
	ff = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(aB)))
	fh = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	gB = *(*int64)(unsafe.Add(a, uint32(aB)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	cL = fi
	cM = fh
	bo = fg
	bW = gB
	goto bh
j:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = cV
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bo
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = aC
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 20
	cW = 0
	goto i
bi:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bp = fp
	goto bj
bk:
	fr = *(*int32)(unsafe.Add(a, _consts[57]))
	ah = fr
	aC = 0
	goto bl
bm:
	cN = fs
	goto bn
bo:
	ft = m.G1
	cO = 0
	if base.B2i32(ft == cO)|base.B2i32(bp == cO) != 0 {
		goto bt
	}
	bq = ah
bu:
	fw = m.G1
	if bq != 0 {
		goto bv
	}
	cP = 1
bw:
	if cP == 0 {
		cT = aC
		goto bs
	}
	cQ = bq
	goto bp
bt:
	m.StepsLeft = b - 1
	fu = Fn1587(m)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		cU = ah
		cV = 0
		goto j
	}
	bq = fu
	goto bu
bv:
	cP = fw
	goto bw
bq:
	m.StepsLeft = b - 1
	fy = Fn1591(m, bo, bW)
	a = m.M
	b = m.StepsLeft
	cR = 1
	fz = m.G1
	if fz == cR {
		cU = cQ
		cV = cR
		goto j
	}
	cS = fy
	goto br
aC:
	if aE != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
		*(*int64)(unsafe.Add(a, uint32(c))) = bU << 1
		goto aD
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(fM)+44)) = 7
	goto a
aE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cX
	if p <= cX {
		goto k
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aF = 0
	dz = 9223372036854775807
	if p != 1 {
		goto bx
	}
	bw = aF
	bx = aF
	S = dz
by:
	c1 = cY + bx*24
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+13)))
	if fS != 0 {
		aI = bw
		k = S
		goto m
	}
	aX = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	fT = base.B2i32(aX < S)
	if aX < S {
		goto bz
	}
	dC = S
bA:
	if aX < S {
		goto bB
	}
	c2 = bw
bC:
	aI = c2
	k = dC
m:
	if k == 9223372036854775807 {
		goto k
	}
	c3 = T + 8
	bX = *(*int64)(unsafe.Add(a, uint32(c3)))
	if bX <= k {
		goto bD
	}
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ai = f7 + aI*24
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	ga = Fn2827(m, f8, f9, ai+8, ai+16)
	a = m.M
	b = m.StepsLeft
	if ga != 0 {
		goto bF
	}
bG:
	if I != 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = 24
	*(*int64)(unsafe.Add(a, uint32(c9+gc*da)+8)) = k
	gd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = c9 + gd*da
	*(*int64)(unsafe.Add(a, uint32(db))) = ak
	ge = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gf = *(*int32)(unsafe.Add(a, uint32(ge+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = gf
	gC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gC + 1
	goto l
k:
	gD = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gD
	goto a
bx:
	bt = aF
	aG = aF
	L = cY + 40
	Q = dz
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(L-27))))
	if fO == 0 {
		goto bI
	}
	bu = bt
	R = Q
bJ:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(L-3))))
	if fQ == 0 {
		goto bK
	}
	aH = bu
	aW = R
bL:
	bv = aG + 2
	if p&2147483646 != bv {
		bt = aH
		aG = bv
		L = L + 48
		Q = aW
		goto bH
	}
	if p&1 == 0 {
		aI = aH
		k = aW
		goto m
	}
	bw = aH
	bx = bv
	S = aW
	goto by
bI:
	aU = *(*int64)(unsafe.Add(a, uint32(L-24)))
	fP = base.B2i32(aU < Q)
	if aU < Q {
		goto bM
	}
	cZ = bt
bN:
	if aU < Q {
		goto bO
	}
	dA = Q
bP:
	bu = cZ
	R = dA
	goto bJ
bM:
	cZ = aG
	goto bN
bO:
	dA = aU
	goto bP
bK:
	aV = *(*int64)(unsafe.Add(a, uint32(L)))
	fR = base.B2i32(aV < R)
	if aV < R {
		goto bQ
	}
	c0 = bu
bR:
	if aV < R {
		goto bS
	}
	dB = R
bT:
	aH = c0
	aW = dB
	goto bL
bQ:
	c0 = aG + 1
	goto bR
bS:
	dB = aV
	goto bT
bz:
	dC = aX
	goto bA
bB:
	c2 = bx
	goto bC
bD:
	dD = 9223372032559808512
	dE = k & dD
	if dE == bX&dD {
		goto bU
	}
	by = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c4 + by
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c4+fV))) = uint8(by)
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = fW + fX
	an = k >> 32
	if uint64(an) <= 127 {
		goto bV
	}
	if uint64(an) <= 16383 {
		goto bW
	}
	m.StepsLeft = b - 1
	f0 = Fn1999(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	bz = f0
n:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = f1 + bz
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c6
	c7 = c6
	dF = dE
bX:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = f2 + c7
	ao = k - dF + 2
	if uint64(ao) <= 127 {
		goto bY
	}
	if uint64(ao) <= 16383 {
		goto bZ
	}
	m.StepsLeft = b - 1
	f5 = Fn1999(m, aK, ao)
	a = m.M
	b = m.StepsLeft
	bA = f5
o:
	*(*int64)(unsafe.Add(a, uint32(c3))) = k
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f6 + bA
	goto bE
bU:
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = fU
	dF = bX
	goto bX
bV:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(an)
	bz = by
	goto n
bW:
	c5 = base.I32_wrap_i64(an)
	fY = c5 & 127
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(fY)
	fZ = int32(uint32(c5)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fZ)
	bz = 2
	goto n
bY:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(ao)
	bA = 1
	goto o
bZ:
	c8 = base.I32_wrap_i64(ao)
	f3 = c8 & 127
	*(*uint8)(unsafe.Add(a, uint32(aK)+1)) = uint8(f3)
	f4 = int32(uint32(c8)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(f4)
	bA = 2
	goto o
bF:
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+13)) = uint8(gb)
	goto bG
aF:
	*(*int32)(unsafe.Add(a, uint32(bB)+44)) = 7
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(bD)+44)) = 7
	goto a
aH:
	m.G0 = T + 16
	goto aI
}
func Fn5323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, A, D, f, ck, cl, cm, aP, W, S, E, L int32
	var F, G, H, eS, eT, eU, eV, eW, eX, eY, j, eZ, e0, N, cn, e1 int32
	var e2, c, aQ, B, e3, co, e4, e5, cp, e6, aR, e7, e8, aS, O, e9 int32
	var fa, cq, fb, bK, fc, cr, fd, fe, aT, ff, fg, fh, cs, aU, bL, fi int32
	var fj, fk, ct, bM, X, fl, fm, fn, fo, fp, fq, h, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, cu, cv, k, bN, bO, Y, at int32
	var aV, Z, cw, au, aa, ab, fE, fF, fG, fH, fI, fJ, fK, T, fL, fM int32
	var bP, fN, fO, aW, I, bQ, fP, cx, fQ, fR, fS, fT, fU, fV, fW, aX int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, cy, cz, f5, f6, cA, f7, f8, f9 int32
	var ga, gb, gc, cB, gd, ge, gf, gg, gh, cC, gi, J, gj, gk, aY, aZ int32
	var gl, cD, gm, gn, gp, gq, gr, a0, gs, gt, gu, gv, bR, bS, a1, cE int32
	var gw, gx, gy, gz, gA, gB, gC, cF, gD, gE, av, bT, bU, gF, cG, bV int32
	var gG, gH, cH, gI, gJ, gK, gL, gM, gN, gO, a2, gP, gQ, gR, cI, cJ int32
	var gS, cK, gT, gU, cL, a3, C, gV, cM, cN, cO, bW, a4, U, ac, gW int32
	var cP, cQ, a5, a6, cR, ad, a7, a8, gX, gY, gZ, cS, cT, aw, cU, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, a9, g9, ha, hb, hc, hd, he, hf int32
	var hg, cV, cW, hh, hi, cX, hj, hk, hl, hm, hn, ho, cY, hp, hq, hr int32
	var hs, ht, cZ, hu, c0, ba, hv, bX, c1, bY, c2, c3, c4, c5, c6, c7 int32
	var bb, bc, bd, hw, c8, c9, hx, da, db, dc, be, ax, bf, ay, az, hy int32
	var bg, hz, hA, hB, hC, hD, dd, hE, de, df, bh, bi, bZ, hF, hG, hH int32
	var hI, dg, dh, di, dj, dk, dl, dm, dn, do, dp, hJ, dq, hK, hL, hM int32
	var hN, hO, dr, hP, hQ, b0, ds, hR, hS, hT, hU, hV, hW, hX, dt, hY int32
	var hZ, bj, h0, b1, b2, h1, du, h2, h3, h4, h5, h6, h7, h8, h9, dv int32
	var ia, ib, ic, id, ie, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, ig, ih, ii, ij, ik, il, i, im, in, io, ip, iq, ir, dw, dx int32
	var is, aA, bk, aq, it, iu, iv, iw, ix, iy, iz, iA, bl, iB, iC, iD int32
	var iE, iF, iG, iH, iI, dy, dz, iJ, iK, dA, iL, iM, iN, iO, iP, iQ int32
	var dB, iR, iS, iT, iU, iV, dC, iW, l, iX, aB, iY, dD, iZ, i0, i1 int32
	var i2, i3, bm, i4, i5, i6, i7, b3, b4, bn, dE, i8, i9, ja, jb, jc int32
	var jd, je, dF, jf, jg, aC, b5, b6, jh, dG, b7, ji, jj, dH, jk, jl int32
	var jm, jn, jo, jp, jq, bo, jr, js, jt, dI, ju, dJ, jv, dK, jw, jx int32
	var dL, b8, bp, P, jy, dM, dN, aD, aE, aF, dO, dP, dQ, bq, ar, aG int32
	var jz, jA, jB, dR, dS, aH, br, bs, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, bt, jL, jM, jN, jO, jP, jQ, jR, jS, dT, dU, jT, jU, dV, jV int32
	var jW, jX, jY, jZ, j0, dW, j1, j2, j3, j4, j5, dX, j6, dY, aI, j7 int32
	var K, dZ, d0, d1, aJ, Q, b9, j8, j9, ka, bu, aK, aL, kb, kc, kd int32
	var ca, ke, d2, cb, d3, d4, kf, kg, d5, cc, bv, d6, bw, bx, by, bz int32
	var bA, bB, kh, d7, ki, bC, bD, kj, bE, kk, cd, kl, km, kn, ko, kp int32
	var ce, kq, kr, ks, bF, d8, d9, kt, ku, kv, kw, kx, ky, kz, ea, kA int32
	var eb, bG, V, kB, ec, cf, cg, ch, kC, ed, kD, kE, bH, kF, kG, ee int32
	var ef, eg, kH, eh, kI, ei, kJ, kK, kL, kM, kN, kO, ci, kP, kQ, kR int32
	var ej, kS, bI, kT, kU, ek, el, em, kV, kW, aM, bJ, aN, kX, kY, kZ int32
	var en, k0, eo, k1, ep, eq, er, es, k2, et, eu, aO, ev, k3, ew, k4 int32
	var k5, k6, ex, R, cj, k7, ey, k8, k9, la, lb, lc, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, ld, le, lf, lg, lh, li, g int32
	var lj, lk, ll int32
	var as, lm, ln, lo, lp, lq, lr, ls, lt int64
	_, _ = hA, hG
	d = 0
	ez = m.G1
	if ez == 2 {
		goto n
	}
	A = l0
	D = l1
	f = l2
	ck = d
	cl = d
	cm = d
	aP = d
	W = d
	S = d
	E = d
	L = d
	F = d
	G = d
	H = d
o:
	eS = m.G1
	if eS == 2 {
		goto p
	}
	j = d
q:
	eZ = m.G1
	if eZ == 0 {
		goto r
	}
	c = ck
	aQ = cl
	B = cm
s:
	e3 = m.G1
	co = 0
	if base.B2i32(e3 == co)|base.B2i32(j == co) != 0 {
		goto t
	}
	cp = aQ
u:
	e6 = m.G1
	if e6 != 0 {
		goto v
	}
	aR = base.B2i32(D == 0)
w:
	e7 = m.G1
	if e7 == 0 {
		goto x
	}
	aS = aR
	O = aP
y:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	bK = aS
A:
	fc = m.G1
	if fc == 0 {
		goto B
	}
	aT = bK
C:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	cs = aT
E:
	aU = cs
	bL = O
d:
	fi = m.G1
	if fi == 0 {
		goto F
	}
	bM = D
	X = bL
G:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	iq = m.G1
	if iq == 0 {
		goto J
	}
	aA = bM
	bk = aU
	aq = W
K:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	l = S
M:
	iX = m.G1
	if iX == 0 {
		goto N
	}
	aB = bk
O:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
	dJ = aA
Q:
	jv = m.G1
	if jv == 0 {
		goto R
	}
	b8 = dJ
	bp = B
	P = L
S:
	jy = m.G1
	if jy == 0 {
		goto T
	}
	dM = aq
	dN = E
	aD = F
	aE = G
	aF = H
U:
	dO = b8
	dP = aB
	dQ = bp
	bq = X
	ar = dM
	aG = dN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = m.G1
	if jz == 0 {
		goto W
	}
	aH = dO
	br = dP
	bs = dQ
X:
	jC = m.G1
	if jC|br == 0 {
		aI = aH >> 1
		goto Y
	}
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	dY = bq
aa:
	aI = dY
Y:
	j7 = m.G1
	if j7 == 0 {
		goto ab
	}
	bu = aH
	aK = br
	aL = bs
ac:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	ca = bu
ae:
	ke = m.G1
	if ke == 0 {
		goto af
	}
	d3 = ar
	d4 = aG
ag:
	kf = m.G1
	if kf == 0 {
		goto ah
	}
	d5 = ca
ai:
	cc = d5
	bv = aK
	d6 = aL
	bw = aI
	bx = d3
	by = d4
	bz = aD
	bA = aE
	bB = aF
aj:
	kh = m.G1
	if kh == 0 {
		goto ak
	}
	bC = cc
	bD = d6
al:
	kj = m.G1
	if kj == 0 {
		goto am
	}
	bE = bC
an:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(j == 8) != 0 {
		goto ao
	}
	bI = bE
ap:
	kT = m.G1
	if kT == 0 {
		goto aq
	}
	aM = f
	bJ = bD
	aN = bw
ar:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(j == 9) != 0 {
		goto as
	}
	en = bI
at:
	k0 = m.G1
	if k0 == 0 {
		goto au
	}
	ep = en
	eq = aM
	er = bJ
	es = aN
av:
	k2 = m.G1
	if k2 == 0 {
		goto aw
	}
ax:
	et = ep
	eu = eq
	aO = er
	ev = es
ay:
	k3 = m.G1
	if k3 == 0 {
		goto az
	}
	R = et
	cj = eu
aA:
	k7 = m.G1
	if cj != 0 {
		goto aB
	}
	ey = 1
aC:
	if ey != 0 {
		goto aD
	}
aE:
	lb = m.G1
	if lb == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 56
	eD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(e)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = eE
	D = eR
	f = eF
	ck = eG
	cl = eH
	cm = eI
	aP = eJ
	W = eK
	S = eL
	E = eM
	L = eN
	F = eO
	G = eP
	H = eQ
	goto o
a:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = z
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = y
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 56
	m.StepsLeft = b
	return 0
p:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	j = eY
	goto q
r:
	e0 = m.G0
	N = e0 + -64
	m.G0 = N
	as = 0
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(N))) = as
	cn = A + 12
	e1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	c = N
	aQ = e2
	B = cn
	goto s
t:
	m.StepsLeft = b - 1
	e4 = Fn7455(m, aQ, c, 48)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = D
		o = f
		p = aQ
		q = B
		r = aP
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 0
		goto a
	}
	cp = e4
	goto u
v:
	aR = cp
	goto w
x:
	if aR != 0 {
		aU = aR
		bL = aP
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = c + 48
	O = e8
	goto y
z:
	m.StepsLeft = b - 1
	fa = Fn7354(m, O, D, aS)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fb = m.G1
	if fb == cq {
		n = D
		o = f
		p = aS
		q = B
		r = O
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = cq
		goto a
	}
	bK = fa
	goto A
B:
	if bK != 0 {
		goto aG
	}
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aT = fe
	goto C
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fd = base.B2i32(0 <= cr)
	if 0 <= cr {
		aU = fd
		bL = O
		goto d
	}
	goto aH
D:
	m.StepsLeft = b - 1
	fg = Fn7357(m, O, D, aT)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		n = D
		o = f
		p = aT
		q = B
		r = O
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 2
		goto a
	}
	cs = fg
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1112686937
	fj = 1132
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(fj)
	lm = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = lm
	fk = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ct = fk + 96
	ln = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = base.I64_rotr(ln, int64(32))
	bM = ct
	X = 0
	goto G
H:
	fm = m.G1
	if fm == 2 {
		goto aI
	}
	cu = d
	cv = d
	k = A
	bN = d
	bO = d
	Y = d
	at = d
	aV = c
	Z = d
	cw = d
	au = d
	aa = d
	ab = d
aJ:
	fE = m.G1
	if fE == 2 {
		goto aK
	}
	T = d
aL:
	fL = m.G1
	if fL == 0 {
		goto aM
	}
	aW = cu
	I = cv
	bQ = cw
aN:
	fP = m.G1
	cx = 0
	if base.B2i32(fP == cx)|base.B2i32(T == cx) != 0 {
		goto aO
	}
	J = bO
aP:
	gj = m.G1
	if gj == 0 {
		goto aQ
	}
	aY = aW
	aZ = bN
aR:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(T == 1) != 0 {
		goto aS
	}
	cK = aY
aT:
	gT = m.G1
	if gT == 0 {
		goto aU
	}
	a3 = cK
	C = aZ
aV:
	gV = m.G1
	if gV == 0 {
		goto aW
	}
	bW = a3
	a4 = I
	U = at
	ac = au
aX:
	gW = m.G1
	if gW == 0 {
		goto aY
	}
	cP = a4
	cQ = Y
	a5 = Z
	a6 = aa
aZ:
	cR = bW
	ad = cP
	a7 = cQ
	a8 = ab
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = m.G1
	if gX != 0 {
		goto a1
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if gY&32 != 0 {
		goto a2
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	cS = gZ
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(cS+ad)))
	aw = cT
	cU = base.B2i32(cT&1 == 0)
a4:
	g0 = m.G1
	if cU|g0 == 0 {
		goto a5
	}
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(T == 2) != 0 {
		goto a6
	}
	c0 = aw
a7:
	ba = c0
a8:
	hv = m.G1
	if hv == 0 {
		goto a9
	}
	c2 = ad
	c3 = a7
	c4 = a8
ba:
	c5 = ba
	c6 = c2
	c7 = c3
	bb = a5
	bc = a6
	bd = c4
bb:
	hw = m.G1
	if hw == 0 {
		goto bc
	}
	be = c5
	ax = c6
	bf = k
	ay = J
	az = c7
bd:
	hy = m.G1
	if hy == 0 {
		goto be
	}
	bg = bf
bf:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(T == 3) != 0 {
		goto bg
	}
bh:
	hC = m.G1
	if hC == 0 {
		goto bi
	}
	de = be
	df = ax
bj:
	bh = de
	bi = df
	bZ = bg
bk:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(T == 4) != 0 {
		goto bl
	}
bm:
	hI = m.G1
	if hI == 0 {
		goto bn
	}
	dg = bh
	dh = bi
	di = bZ
	dj = ay
	dk = az
	dl = U
	dm = bb
	dn = ac
	do = bc
	dp = bd
bo:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(T == 5) != 0 {
		goto bp
	}
bq:
	ie = m.G1
	if ie == 0 {
		goto br
	}
e:
	ip = m.G1
	if ip == 1 {
		n = bM
		o = f
		p = aU
		q = B
		r = X
		s = W
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 3
		goto a
	}
	goto I
aI:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 52
	fq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(h)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(h)+40))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(h)+48))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cu = fD
	cv = fs
	k = fr
	bN = ft
	bO = fu
	Y = fv
	at = fx
	aV = fC
	Z = fy
	cw = fw
	au = fz
	aa = fA
	ab = fB
	goto aJ
b:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ap
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ao
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 52
	goto e
aK:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	T = fK
	goto aL
aM:
	fM = m.G0
	bP = fM - 16
	m.G0 = bP
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+12)))
	aW = fO
	I = bP
	bQ = bP
	goto aN
aO:
	fQ = m.G1
	if fQ == 2 {
		goto bs
	}
	aX = aW
bt:
	fX = m.G1
	fY = m.G1
	if fY == 2 {
		goto bu
	}
	cy = 0
bv:
	if base.B2i32(fX == 0)|base.B2i32(cy == 0) != 0 {
		goto bw
	}
	cA = aX
bx:
	f7 = m.G1
	if f7 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gi = m.G1
	if gi == 1 {
		ae = aW
		af = I
		ag = k
		ah = bN
		ai = bO
		aj = Y
		ak = at
		al = Z
		am = au
		an = aa
		ao = ab
		ap = 0
		goto b
	}
	J = cC
	goto aP
bs:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	aX = fW
	goto bt
bz:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cz
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + cB
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = aX
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + cB
	cC = 0
	goto f
bu:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	cy = f4
	goto bv
bw:
	cz = 0
	m.StepsLeft = b - 1
	f5 = Fn2958(m, cz, aX)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bz
	}
	cA = f5
	goto bx
by:
	cC = cA
	goto f
aQ:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = gk
	aZ = I + 8
	goto aR
aS:
	cD = 0
	gm = m.G1
	if gm == 2 {
		goto bA
	}
	bR = aY
	bS = 3037
	a1 = aZ
	cE = cD
bB:
	gw = m.G1
	if gw == 2 {
		goto bC
	}
	cF = cD
bD:
	gD = m.G1
	if gD == 0 {
		goto bE
	}
	bT = bS
	bU = cE
bF:
	gF = m.G1
	cG = 0
	if base.B2i32(gF == cG)|base.B2i32(cF == cG) != 0 {
		goto bG
	}
	cH = a1
bH:
	gI = m.G1
	if gI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = 1
	gS = m.G1
	if gS == cJ {
		ae = aY
		af = I
		ag = k
		ah = aZ
		ai = J
		aj = Y
		ak = at
		al = Z
		am = au
		an = aa
		ao = ab
		ap = cJ
		goto b
	}
	cK = cI
	goto aT
bA:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 16
	gr = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(a0)))
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bR = gs
	bS = gt
	a1 = gu
	cE = gv
	goto bB
bJ:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = bV
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bR
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bU
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 16
	cI = 0
	goto g
bC:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cF = gC
	goto bD
bE:
	gE = m.G0
	av = gE - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bS
	bT = av + 8
	bU = av
	goto bF
bG:
	bV = 0
	m.StepsLeft = b - 1
	gG = Fn7369(m, bR, 4075, bV, bT, bV)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto bJ
	}
	cH = gG
	goto bH
bI:
	m.G0 = bU + 16
	cI = cH
	goto g
aU:
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(gU+12)))
	a3 = base.B2i32(1073741824 <= uint32(cL))
	C = cL
	goto aV
aW:
	if a3 != 0 {
		dg = a3
		dh = I
		di = k
		dj = J
		dk = Y
		dl = at
		dm = Z
		dn = au
		do = aa
		dp = ab
		goto bo
	}
	cM = C << 2
	cN = (cM + 15) & -16
	cO = I - cN
	m.G0 = cO
	bW = cN
	a4 = base.B2i32(C == 0)
	U = cO
	ac = cM
	goto aX
aY:
	if a4 != 0 {
		c5 = bW
		c6 = a4
		c7 = Y
		bb = Z
		bc = aa
		bd = ab
		goto bb
	}
	cP = 0
	cQ = C
	a5 = J + 12
	a6 = J + 20
	goto aZ
a1:
	aw = cR
	cU = a8
	goto a4
a2:
	cS = a5
	goto a3
a5:
	ba = aw >> 1
	goto a8
a6:
	g2 = m.G1
	if g2 == 2 {
		goto bK
	}
	a9 = aw
bL:
	g9 = m.G1
	ha = m.G1
	if ha == 2 {
		goto bM
	}
	cV = 0
bN:
	if base.B2i32(g9 == 0)|base.B2i32(cV == 0) != 0 {
		goto bO
	}
	cX = a9
bP:
	hj = m.G1
	if hj == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hu = m.G1
	if hu == 1 {
		ae = aw
		af = ad
		ag = k
		ah = C
		ai = J
		aj = a7
		ak = U
		al = a5
		am = ac
		an = a6
		ao = a8
		ap = 2
		goto b
	}
	c0 = cZ
	goto a7
bK:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	a9 = g8
	goto bL
bR:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = cW
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	cY = 4
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cY
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = a9
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + cY
	cZ = 0
	goto h
bM:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cV = hg
	goto bN
bO:
	cW = 0
	m.StepsLeft = b - 1
	hh = Fn5817(m, a9, cW)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto bR
	}
	cX = hh
	goto bP
bQ:
	cZ = cX
	goto h
a9:
	bX = ad + U
	*(*int32)(unsafe.Add(a, uint32(bX))) = ba
	c1 = ad + 4
	bY = a7 - 1
	if bY != 0 {
		cR = ba
		ad = c1
		a7 = bY
		a8 = bX
		goto a0
	}
	c2 = c1
	c3 = bY
	c4 = bX
	goto ba
bc:
	c8 = 12
	c9 = k + c8
	hx = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(hx)))
	db = *(*int32)(unsafe.Add(a, uint32(da+c8)))
	dc = db & 3
	be = db
	ax = da
	bf = base.B2i32(dc == 0)
	ay = dc
	az = c9
	goto bd
be:
	if bf != 0 {
		bh = be
		bi = ax
		bZ = bf
		goto bk
	}
	bg = 4 - ay
	goto bf
bg:
	m.StepsLeft = b - 1
	hA = Fn7455(m, ax, 17961223, bg)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		ae = be
		af = ax
		ag = bg
		ah = C
		ai = ay
		aj = az
		ak = U
		al = bb
		am = ac
		an = bc
		ao = bd
		ap = 3
		goto b
	}
	goto bh
bi:
	hD = *(*int32)(unsafe.Add(a, uint32(az)))
	dd = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(dd+12)))
	de = hE
	df = dd
	goto bj
bl:
	m.StepsLeft = b - 1
	hG = Fn7455(m, bi, U, ac)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		ae = bh
		af = bi
		ag = bZ
		ah = C
		ai = ay
		aj = az
		ak = U
		al = bb
		am = ac
		an = bc
		ao = bd
		ap = 4
		goto b
	}
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(aV+20))) = C
	*(*int32)(unsafe.Add(a, uint32(aV+28))) = bh
	m.G0 = bQ + 16
	goto e
bp:
	dq = 0
	hK = m.G1
	if hK == 2 {
		goto bS
	}
	b0 = 4
	ds = dq
bT:
	hR = m.G1
	if hR == 2 {
		goto bU
	}
	dt = dq
bV:
	hY = m.G1
	if hY == 0 {
		goto bW
	}
	b1 = b0
	b2 = ds
bX:
	h1 = m.G1
	du = 0
	if base.B2i32(h1 == du)|base.B2i32(dt == du) != 0 {
		goto bY
	}
bZ:
	h3 = m.G1
	if h3 == 0 {
		goto b0
	}
b1:
	id = m.G1
	if id == 1 {
		ae = dg
		af = dh
		ag = di
		ah = C
		ai = dj
		aj = dk
		ak = dl
		al = dm
		am = dn
		an = do
		ao = dp
		ap = 5
		goto b
	}
	goto bq
bS:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(dr)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	b0 = hP
	ds = hQ
	goto bT
b2:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = b1
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = b2
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	goto b1
bU:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dt = hX
	goto bV
bW:
	hZ = m.G0
	bj = hZ - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = b0
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = C
	h0 = *(*int32)(unsafe.Add(a, _consts[29]))
	b1 = h0
	b2 = bj
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn3887(m, b1, 16956367, b2)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto b2
	}
	goto bZ
b0:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ir = *(*int32)(unsafe.Add(a, uint32(B)))
	dw = *(*int32)(unsafe.Add(a, uint32(ir+4)))
	dx = dw + 12
	is = *(*int32)(unsafe.Add(a, uint32(dx)))
	aA = dw
	bk = is
	aq = dx
	goto K
L:
	iu = m.G1
	if iu == 2 {
		goto b3
	}
	bl = bk
b4:
	iB = m.G1
	iC = m.G1
	if iC == 2 {
		goto b5
	}
	dy = 0
b6:
	if base.B2i32(iB == 0)|base.B2i32(dy == 0) != 0 {
		goto b7
	}
	dA = bl
b8:
	iL = m.G1
	if iL == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iW = m.G1
	if iW == 1 {
		n = aA
		o = f
		p = bk
		q = B
		r = X
		s = aq
		t = S
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 4
		goto a
	}
	l = dC
	goto M
b3:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bl = iA
	goto b4
ca:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dz
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	dB = 4
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + dB
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = bl
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + dB
	dC = 0
	goto i
b5:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	dy = iI
	goto b6
b7:
	dz = 0
	m.StepsLeft = b - 1
	iJ = Fn2958(m, dz, bl)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		goto ca
	}
	dA = iJ
	goto b8
b9:
	dC = dA
	goto i
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	aB = c + 48
	goto O
P:
	dD = 0
	iZ = m.G1
	if iZ == 2 {
		goto cb
	}
	b3 = aA
	b4 = 3036
	bn = aB
	dE = dD
cc:
	i8 = m.G1
	if i8 == 2 {
		goto cd
	}
	dF = dD
ce:
	jf = m.G1
	if jf == 0 {
		goto cf
	}
	b5 = b4
	b6 = dE
cg:
	jh = m.G1
	dG = 0
	if base.B2i32(jh == dG)|base.B2i32(dF == dG) != 0 {
		goto ch
	}
	dH = bn
ci:
	jk = m.G1
	if jk == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ju = m.G1
	if ju == 1 {
		n = aA
		o = f
		p = aB
		q = B
		r = X
		s = aq
		t = l
		u = E
		v = L
		w = F
		x = G
		y = H
		z = 5
		goto a
	}
	dJ = dI
	goto Q
cb:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 16
	i3 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	i5 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	b3 = i4
	b4 = i5
	bn = i6
	dE = i7
	goto cc
ck:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = b7
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b6
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	dI = 0
	goto j
cd:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 4
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	dF = je
	goto ce
cf:
	jg = m.G0
	aC = jg - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b4
	b5 = aC + 8
	b6 = aC
	goto cg
ch:
	b7 = 0
	m.StepsLeft = b - 1
	ji = Fn7369(m, b3, 4075, b7, b5, b7)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		goto ck
	}
	dH = ji
	goto ci
cj:
	m.G0 = b6 + 16
	dI = dH
	goto j
R:
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	jw = *(*int32)(unsafe.Add(a, uint32(dK)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jx
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	b8 = dK
	bp = base.B2i32(dL == 0)
	P = dL
	goto S
T:
	if bp != 0 {
		cc = b8
		bv = aB
		d6 = bp
		bw = X
		bx = aq
		by = E
		bz = F
		bA = G
		bB = H
		goto aj
	}
	dM = 0
	dN = P
	aD = l + 12
	aE = c - -64
	aF = l + 20
	goto U
W:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if jA&32 != 0 {
		goto cl
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aF)))
	dR = jB
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(dR+ar)))
	aH = dS
	br = base.B2i32(dS&1 == 0)
	bs = bq
	goto X
cl:
	dR = aD
	goto cm
Z:
	jE = m.G1
	if jE == 2 {
		goto cn
	}
	bt = aH
co:
	jL = m.G1
	jM = m.G1
	if jM == 2 {
		goto cp
	}
	dT = 0
cq:
	if base.B2i32(jL == 0)|base.B2i32(dT == 0) != 0 {
		goto cr
	}
	dV = bt
cs:
	jV = m.G1
	if jV == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j6 = m.G1
	if j6 == 1 {
		n = aH
		o = f
		p = br
		q = bs
		r = bq
		s = ar
		t = l
		u = aG
		v = P
		w = aD
		x = aE
		y = aF
		z = 6
		goto a
	}
	dY = dX
	goto aa
cn:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	bt = jK
	goto co
cu:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = dU
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	dW = 4
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + dW
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = bt
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + dW
	dX = 0
	goto k
cp:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	dT = jS
	goto cq
cr:
	dU = 0
	m.StepsLeft = b - 1
	jT = Fn5817(m, bt, dU)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		goto cu
	}
	dV = jT
	goto cs
ct:
	dX = dV
	goto k
ab:
	K = aI - bs
	if uint32(K) < 128 {
		aJ = K
		Q = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(K)
	dZ = int32(uint32(K) >> 8)
	if uint32(K) < 16384 {
		goto cv
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(dZ)
	d0 = int32(uint32(K) >> 16)
	if uint32(K) < 2097152 {
		goto cw
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(d0)
	d1 = int32(uint32(K) >> 24)
	if uint32(K) < 268435456 {
		goto cx
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(d1)
	aJ = 0
	Q = 4
c:
	b9 = 1
	j8 = (aJ<<(uint(b9)%32) | b9) << (uint(Q) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-Q+63))) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	bu = Q + b9
	aK = aE + (Q ^ -1)
	aL = ka
	goto ac
cv:
	aJ = dZ
	Q = 1
	goto c
cw:
	aJ = d0
	Q = 2
	goto c
cx:
	aJ = d1
	Q = 3
	goto c
ad:
	m.StepsLeft = b - 1
	kc = Fn7455(m, aL, aK, bu)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		n = bu
		o = f
		p = aK
		q = aL
		r = aI
		s = ar
		t = l
		u = aG
		v = P
		w = aD
		x = aE
		y = aF
		z = 7
		goto a
	}
	ca = kc
	goto ae
af:
	d2 = ar + 4
	cb = aG - 1
	if cb != 0 {
		dO = ca
		dP = aK
		dQ = aL
		bq = aI
		ar = d2
		aG = cb
		goto V
	}
	d3 = d2
	d4 = cb
	goto ag
ah:
	kg = *(*int32)(unsafe.Add(a, uint32(A+12)))
	d5 = kg
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	ki = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ki
	bC = base.B2i32(f&-3 == 0)
	bD = d7
	goto al
am:
	if bC != 0 {
		ep = bC
		eq = f
		er = bD
		es = bw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	bE = c + 48
	goto an
ao:
	cd = 0
	kl = m.G1
	if kl == 2 {
		goto cy
	}
	bF = bE
	d8 = cd
	d9 = cd
cz:
	kt = m.G1
	if kt == 2 {
		goto cA
	}
	ea = cd
cB:
	kA = m.G1
	if kA == 0 {
		goto cC
	}
	bG = d8
	V = d9
cD:
	kB = m.G1
	if kB == 0 {
		goto cE
	}
	ch = bG
cF:
	kC = m.G1
	ed = 0
	if base.B2i32(kC == ed)|base.B2i32(ea == ed) != 0 {
		goto cG
	}
	bH = V
cH:
	kF = m.G1
	if kF == 0 {
		goto cI
	}
	ee = ch
cJ:
	ef = ee
	eg = bH
cK:
	kH = m.G1
	if kH == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kS = m.G1
	if kS == 1 {
		n = bE
		o = f
		p = bv
		q = bD
		r = bw
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 8
		goto a
	}
	bI = ej
	goto ap
cy:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 12
	kp = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = *(*int32)(unsafe.Add(a, uint32(ce)))
	kr = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	bF = kq
	d8 = ks
	d9 = kr
	goto cz
cM:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = 0
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bF
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ch
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 12
	ej = 0
	goto l
cA:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	ea = kz
	goto cB
cC:
	eb = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = base.B2i32(eb == 0)
	V = eb
	goto cD
cE:
	if bG != 0 {
		cg = bG
		goto m
	}
	ec = V & 3
	if ec != 0 {
		cg = ec
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if cf&31 == 5 {
		ef = cf
		eg = V
		goto cK
	}
	cg = cf
m:
	ch = cg
	goto cF
cG:
	m.StepsLeft = b - 1
	kD = Fn5985(m, V, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		goto cM
	}
	bH = kD
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH
	kG = *(*int32)(unsafe.Add(a, uint32(bH)))
	ee = kG
	goto cJ
cL:
	eh = eg + 16
	if ef&8192 != 0 {
		goto cN
	}
	ei = eh
cO:
	ej = ei
	goto l
cN:
	kI = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = kI
	goto cO
aq:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ek = 12
	el = *(*int32)(unsafe.Add(a, uint32(kU+ek)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	em = A + ek
	kV = *(*int32)(unsafe.Add(a, uint32(em)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	aM = kW
	bJ = el
	aN = em
	goto ar
as:
	m.StepsLeft = b - 1
	kY = Fn7455(m, aM, bI, bJ)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		n = bI
		o = aM
		p = bv
		q = bJ
		r = aN
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 9
		goto a
	}
	en = kY
	goto at
au:
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	k1 = *(*int32)(unsafe.Add(a, uint32(eo)))
	et = eo
	eu = aM
	aO = k1
	ev = aN
	goto ay
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto ax
az:
	ew = aO + 16
	k4 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if k5&32 != 0 {
		goto cP
	}
	ex = ew
cQ:
	R = ex
	cj = base.B2i32(47 < uint32(k4))
	goto aA
cP:
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = k6
	goto cQ
aB:
	ey = k7
	goto aC
aD:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(j == 10) != 0 {
		goto cR
	}
cS:
	la = m.G1
	if la == 0 {
		goto cT
	}
	goto aE
cR:
	m.StepsLeft = b - 1
	Fn3907(m, 16783351, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		n = R
		o = cj
		p = bv
		q = aO
		r = ev
		s = bx
		t = l
		u = by
		v = P
		w = bz
		x = bA
		y = bB
		z = 10
		goto a
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	lo = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(R))) = lt
	lc = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.G0 = c - -64
	m.StepsLeft = b
	return lc
}
func Fn5492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cK, cL, cM, cN, cO, v, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, bE, bF, at, bG, y, z, bH, bI, bJ, bK, cZ, c0, c1, c2, c3 int32
	var c4, c5, i, c6, c7, R, G, bL, w, au, aW, A, bM, c8, aX, aY int32
	var c9, bN, aZ, X, a0, bO, bP, bQ, bR, bS, a1, a2, a3, da, av, db int32
	var bT, aw, a4, ax, ay, dc, az, a5, bU, dd, bV, S, bW, bX, bY, bZ int32
	var f, b0, h, c, j, d, e, t, g, b1, de, df, u, dg, dh, Y int32
	var di, b2, b3, dj, dk, b4, dl, dm, Z, dn, b5, do, dp, aA, dq, aB int32
	var dr, b6, ds, dt, aa, du, a6, a7, a8, dv, b7, C, H, b8, dw, dx int32
	var D, dy, b9, dz, dA, dB, dC, ca, dD, dE, aC, dF, cb, dG, dH, ab int32
	var dI, a9, ba, bb, dJ, cc, aD, ac, ad, dK, cd, dL, dM, aE, dN, ce int32
	var dO, dP, ae, dQ, bc, bd, be, dR, cf, cg, aF, aG, dS, aH, dT, ch int32
	var dU, dV, af, dW, bf, bg, bh, dX, ci, ag, ah, aI, dY, dZ, d0, bi int32
	var bj, cj, d1, d2, ai, aj, d3, ck, d4, d5, d6, d7, aJ, B, cl, d8 int32
	var cm, aK, d9, ea, eb, ak, ec, bk, E, ed, bl, cn, al, ee, aL, co int32
	var ef, cp, eg, cq, bm, eh, aM, cr, cs, ei, ej, bn, am, an, aN, ek int32
	var ct, el, em, ao, en, bo, cu, bp, eo, cv, aO, aP, aQ, aR, ep, cw int32
	var cx, cy, eq, cz, cA, cB, aS, F, ap, T, U, V, er, aT, es, cC int32
	var et, eu, aq, ev, cD, bq, cE, br, ew, ex, ey, aU, aV, bs, ar, bt int32
	var ez, cF, eA, eB, as, eC, bu, bv, eD, cG, cH, cI, cJ, I, J, K int32
	var L, N, O, P, Q, eE, bw, bx, by, bz, bA, bB, bC, bD, eF, eG int32
	var k, l, n, o, p, q, r, s, eH, eI, eJ, eK, eL, eM, x, eN int32
	var eO, eP int32
	_ = dc
	W = 0
	cK = m.G1
	if cK == 2 {
		goto h
	}
	bE = l0
	bF = l1
	at = l2
	bG = l3
	y = l4
	z = l5
	bH = W
	bI = W
	bJ = W
	bK = W
i:
	cZ = m.G1
	if cZ == 2 {
		goto j
	}
	i = W
k:
	c6 = m.G1
	if c6 == 0 {
		goto l
	}
	bY = bH
	bZ = bI
	f = bJ
	b0 = bK
m:
	h = bE
	c = bF
	j = at
	d = bG
	e = z
	t = bY
	g = bZ
	b1 = b0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto o
	}
	u = b1
p:
	dg = m.G1
	if dg == 0 {
		goto q
	}
	Y = u
r:
	di = m.G1
	b2 = 0
	if base.B2i32(di == b2)|base.B2i32(i == b2) != 0 {
		goto s
	}
t:
	dk = m.G1
	if dk == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Y
		goto g
	}
	b4 = Y
u:
	dl = m.G1
	if dl == 0 {
		goto v
	}
	Z = b4
w:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	dp = m.G1
	if dp == 0 {
		bw = h
		bx = c
		by = j
		bz = d
		bA = e
		bB = t
		bC = g
		bD = Z
		goto g
	}
	aA = Z
z:
	dq = m.G1
	if dq == 0 {
		goto A
	}
	aB = j
B:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	aa = t
D:
	du = m.G1
	if du == 0 {
		goto E
	}
	C = aB
	H = aa
	b8 = aA
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	D = b8
H:
	dy = m.G1
	if D != 0 {
		goto I
	}
	b9 = 1
J:
	if b9 != 0 {
		goto K
	}
L:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	aC = C
P:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
	ab = H
R:
	dI = m.G1
	if dI == 0 {
		goto S
	}
	aD = aC
	ac = ab
	ad = D
T:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(i == 6) != 0 {
		goto U
	}
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	aE = aD
X:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 7) != 0 {
		goto Y
	}
	ae = ac
Z:
	dQ = m.G1
	if dQ == 0 {
		goto aa
	}
	cg = aE
	aF = ae
	aG = ad
ab:
	dS = m.G1
	if dS == 0 {
		goto ac
	}
	aH = cg
ad:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 8) != 0 {
		goto ae
	}
	af = aF
af:
	dW = m.G1
	if dW == 0 {
		goto ag
	}
	ag = aH
	ah = af
	aI = aG
ah:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 9) != 0 {
		goto ai
	}
aj:
	d0 = m.G1
	if d0 == 0 {
		I = h
		J = c
		K = ag
		L = d
		N = e
		O = ah
		P = g
		Q = aI
		goto b
	}
	bi = ag
	bj = ah
	cj = aI
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
	ai = bi
	aj = cj
am:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 10) != 0 {
		goto an
	}
ao:
	d5 = m.G1
	if d5 == 0 {
		goto ap
	}
	aJ = ai
	B = bj
	cl = aj
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	aK = cl
as:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(i == 11) != 0 {
		goto at
	}
au:
	eb = m.G1
	if eb == 0 {
		goto av
	}
	bk = aJ
	E = aK
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	am = bk
	an = d
	aN = e
ay:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(i == 12) != 0 {
		goto az
	}
	ao = B
aA:
	en = m.G1
	if en == 0 {
		goto aB
	}
	aO = am
	aP = an
	aQ = aN
	aR = ao
d:
	ep = m.G1
	if ep == 0 {
		goto aC
	}
	cA = aO
	cB = aQ
aD:
	aS = cA
	F = aP
	ap = cB
	T = aR
	U = g
	V = E
e:
	er = m.G1
	if er == 0 {
		goto aE
	}
	aT = aS
aF:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 13) != 0 {
		goto aG
	}
	aq = U
aH:
	ev = m.G1
	if ev == 0 {
		goto aI
	}
	aU = c
	aV = aT
	bs = ap
	ar = T
	bt = aq
aJ:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(i == 14) != 0 {
		goto aK
	}
	as = bt
aL:
	eC = m.G1
	if eC == 0 {
		goto aM
	}
	cH = h
	cI = aV
	cJ = ar
aN:
	I = cH
	J = aU
	K = cI
	L = F
	N = bs
	O = cJ
	P = as
	Q = V
b:
	eE = m.G1
	if eE == 0 {
		goto aO
	}
	bw = I
	bx = J
	by = K
	bz = L
	bA = N
	bB = O
	bC = P
	bD = Q
g:
	eF = m.G1
	if eF == 0 {
		goto aP
	}
	m.StepsLeft = b
	return
h:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 40
	cO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bE = cP
	bF = cY
	at = cQ
	bG = cR
	y = cS
	z = cT
	bH = cU
	bI = cV
	bJ = cW
	bK = cX
	goto i
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = s
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = r
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 40
	m.StepsLeft = b
	return
j:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	i = c5
	goto k
l:
	c7 = m.G0
	R = c7 - 144
	m.G0 = R
	G = *(*int32)(unsafe.Add(a, uint32(z - -64)))
	bL = 8
	w = *(*int32)(unsafe.Add(a, uint32(at+bL)))
	au = *(*int32)(unsafe.Add(a, uint32(z+60)))
	aW = *(*int32)(unsafe.Add(a, uint32(au+bL)))
	A = *(*int32)(unsafe.Add(a, uint32(z+112)))
	bM = aW + A<<2
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(c8) <= uint32(w) {
		goto aQ
	}
	bR = A - 8
	if uint32(A) < uint32(bR) {
		goto aR
	}
	bS = bR
aS:
	a1 = A
	a2 = bM - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) <= uint32(bS) {
		goto f
	}
	a3 = a1 - 1
	da = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(w) < uint32(da) {
		a1 = a3
		a2 = a2 - 4
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(z+112))) = a3
	S = a3 + G
c:
	*(*int32)(unsafe.Add(a, uint32(R)+136)) = S
	bW = at + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(R)+140)) = bX
	bY = S
	bZ = bX
	f = R
	b0 = bW
	goto m
f:
	av = R + 112
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au+8)))
	aw = 0
	a4 = db - 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(uint32(a4-aw)>>1) + aw
	ay = *(*int32)(unsafe.Add(a, uint32(bT+ax<<2)))
	if w == ay {
		goto aV
	}
	dc = base.B2i32(uint32(ay) < uint32(w))
	if uint32(ay) < uint32(w) {
		goto aW
	}
	az = aw
aX:
	if uint32(ay) < uint32(w) {
		goto aY
	}
	a5 = ax - 1
aZ:
	if uint32(az) <= uint32(a5) {
		aw = az
		a4 = a5
		goto aU
	}
	bU = az - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + G
	dd = *(*int32)(unsafe.Add(a, uint32(bT+bU<<2)))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = w - dd
a0:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bV - G
	S = bV
	goto c
aQ:
	aX = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(aX) < uint32(aY) {
		goto a1
	}
a2:
	S = A + G
	goto c
a3:
	bN = A + 9
	if uint32(bN) < uint32(aY) {
		goto a4
	}
	aZ = aY
a5:
	if uint32(aZ) <= uint32(aX) {
		goto f
	}
	X = A
	a0 = aW + A<<2 + 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(w) < uint32(bO) {
		goto a7
	}
	if bO == w {
		goto a8
	}
	bQ = X + 1
	if aZ-1 != bQ {
		X = bQ
		a0 = a0 + 4
		goto a6
	}
	goto f
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(aX<<2+aW)))
	if uint32(c9) <= uint32(w) {
		goto a3
	}
	goto a2
a4:
	aZ = bN
	goto a5
a7:
	*(*int32)(unsafe.Add(a, uint32(z+112))) = X
	S = X + G
	goto c
a8:
	bP = X + 1
	*(*int32)(unsafe.Add(a, uint32(z+112))) = bP
	S = bP + G
	goto c
aR:
	bS = 0
	goto aS
aV:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = G + ax
	goto a0
aW:
	az = ax + 1
	goto aX
aY:
	a5 = a4
	goto aZ
o:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	u = df - 4
	goto p
q:
	switch u {
	case 0:
	default:
		aJ = j
		B = t
		cl = u
		goto aq
	case 2:
		C = j
		H = t
		b8 = u
		goto F
	case 42:
		bi = j
		bj = t
		cj = u
		goto ak
	case 48, 104:
		aA = u
		goto z
	case 50:
		ag = j
		ah = t
		aI = u
		goto ah
	case 51, 65, 79, 89, 120, 122, 138, 140, 141:
		cg = j
		aF = t
		aG = u
		goto ab
	case 82:
		aD = j
		ac = t
		ad = u
		goto T
	case 111:
		b4 = u
		goto u
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Y = dh
	goto r
s:
	b3 = 0
	m.StepsLeft = b - 1
	Fn5517(m, h, c, Y, b3, y, e)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Y
		s = b3
		goto a
	}
	goto t
v:
	dm = *(*int32)(unsafe.Add(a, uint32(j+16)))
	Z = dm
	goto w
x:
	m.StepsLeft = b - 1
	Fn5517(m, h, c, Z, d, 0, e)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	do = m.G1
	if do == b5 {
		k = c
		l = j
		n = d
		o = e
		p = t
		q = g
		r = Z
		s = b5
		goto a
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	aB = f + 48
	goto B
C:
	b6 = 1
	m.StepsLeft = b - 1
	ds = Fn5308(m, h, t, g, 23, b6, aB)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == b6 {
		k = c
		l = aB
		n = d
		o = e
		p = t
		q = g
		r = aA
		s = 2
		goto a
	}
	aa = ds
	goto D
E:
	a6 = c + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = a7
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = aa
	a8 = y + 28
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	b7 = dv + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7
	I = b7
	J = c
	K = a7
	L = d
	N = e
	O = a8
	P = a6
	Q = aA
	goto b
G:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	D = base.B2i32(dx&4 == 0)
	goto H
I:
	b9 = dy
	goto J
K:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 3) != 0 {
		goto a9
	}
ba:
	dB = m.G1
	if dB == 0 {
		aS = C
		F = d
		ap = e
		T = H
		U = g
		V = D
		goto e
	}
	goto L
a9:
	m.StepsLeft = b - 1
	Fn5335(m, h, C, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 3
		goto a
	}
	goto ba
M:
	ca = 1
	m.StepsLeft = b - 1
	Fn5335(m, h, C, c, ca, e)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == ca {
		k = c
		l = C
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 4
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = d
	aC = f - -64
	goto P
Q:
	cb = 1
	m.StepsLeft = b - 1
	dG = Fn5308(m, h, H, g, 23, cb, aC)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cb {
		k = c
		l = aC
		n = d
		o = e
		p = H
		q = g
		r = D
		s = 5
		goto a
	}
	ab = dG
	goto R
S:
	a9 = c + 12
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = ba
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = ab
	bb = d + 28
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	cc = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cc
	I = cc
	J = c
	K = ba
	L = d
	N = e
	O = bb
	P = a9
	Q = D
	goto b
U:
	cd = 1
	m.StepsLeft = b - 1
	Fn5335(m, h, aD, c, cd, e)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == cd {
		k = c
		l = aD
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 6
		goto a
	}
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = d
	aE = f + 80
	goto X
Y:
	ce = 1
	m.StepsLeft = b - 1
	dO = Fn5308(m, h, ac, g, 23, ce, aE)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == ce {
		k = c
		l = aE
		n = d
		o = e
		p = ac
		q = g
		r = ad
		s = 7
		goto a
	}
	ae = dO
	goto Z
aa:
	bc = c + 12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = bd
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = ae
	be = d + 28
	dR = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = dR + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = cf
	I = cf
	J = c
	K = bd
	L = d
	N = e
	O = be
	P = bc
	Q = ad
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = d
	aH = f + 96
	goto ad
ae:
	ch = 1
	m.StepsLeft = b - 1
	dU = Fn5308(m, h, aF, g, 23, ch, aH)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == ch {
		k = c
		l = aH
		n = d
		o = e
		p = aF
		q = g
		r = aG
		s = 8
		goto a
	}
	af = dU
	goto af
ag:
	bf = c + 12
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(af+8))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = af
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = af
	bh = d + 28
	dX = *(*int32)(unsafe.Add(a, uint32(bh)))
	ci = dX + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci
	I = ci
	J = c
	K = bg
	L = d
	N = e
	O = bh
	P = bf
	Q = aG
	goto b
ai:
	m.StepsLeft = b - 1
	Fn5358(m, ag, y, d, h, ah, c, 0, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = c
		l = ag
		n = d
		o = e
		p = ah
		q = g
		r = aI
		s = 9
		goto a
	}
	goto aj
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(bi+24)))
	ai = d2
	aj = f + 136
	goto am
an:
	ck = 1
	m.StepsLeft = b - 1
	Fn5357(m, h, ai, aj, c, 0, e, ck)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == ck {
		k = c
		l = ai
		n = d
		o = e
		p = bj
		q = g
		r = aj
		s = 10
		goto a
	}
	goto ao
ap:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aS = ai
	F = d
	ap = e
	T = d7
	U = d6
	V = aj
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = 0
	cm = f + 112
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = cm
	aK = cm
	goto as
at:
	m.StepsLeft = b - 1
	Fn5335(m, h, aJ, aK, 0, e)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = c
		l = aJ
		n = d
		o = e
		p = B
		q = g
		r = aK
		s = 11
		goto a
	}
	goto au
av:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+116))
	ec = base.B2i32(ak == 0)
	if ak == 0 {
		aS = ec
		F = d
		ap = e
		T = B
		U = g
		V = ak
		goto e
	}
	bk = ak
	E = ak
	goto aw
ax:
	bl = bk
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bl)))
	al = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	ee = base.B2i32(cn&-2 == 2)
	if cn&-2 == 2 {
		goto bc
	}
	if al != 0 {
		bl = al
		goto bb
	}
	aO = al
	aP = d
	aQ = ee
	aR = B
	goto d
bc:
	if al != 0 {
		goto bd
	}
be:
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	if eg&-2 != 2 {
		goto bf
	}
	aM = E
bg:
	cr = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	cs = base.B2i32(cr != 7)
	if cr != 7 {
		aO = aM
		aP = d
		aQ = cs
		aR = B
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ej&-3 != 0 {
		goto bh
	}
	bn = y
bi:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bn
	am = bn
	an = f + 32
	aN = cs
	goto ay
bd:
	aL = al
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	ef = base.B2i32(co&-2 == 2)
	if co&-2 == 2 {
		aO = aL
		aP = d
		aQ = ef
		aR = B
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if cp != 0 {
		aL = cp
		goto bj
	}
	goto be
bf:
	cq = E
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eh&-2 != 2 {
		cq = bm
		goto bk
	}
	aM = bm
	goto bg
bh:
	bn = d
	goto bi
az:
	ct = 1
	m.StepsLeft = b - 1
	el = Fn5308(m, h, B, g, 23, ct, an)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == ct {
		k = c
		l = am
		n = an
		o = aN
		p = B
		q = g
		r = E
		s = 12
		goto a
	}
	ao = el
	goto aA
aB:
	bo = c + 12
	cu = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = cu
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = ao
	bp = am + 28
	eo = *(*int32)(unsafe.Add(a, uint32(bp)))
	cv = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = cv
	I = cv
	J = c
	K = am
	L = an
	N = aN
	O = bp
	P = bo
	Q = E
	goto b
aC:
	cw = c + 12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx+4))) = E
	cy = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy
	eq = *(*int32)(unsafe.Add(a, uint32(f)+116))
	cz = eq + 8
	*(*int32)(unsafe.Add(a, uint32(cz))) = cx
	cA = cz
	cB = cy
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	aT = f + 16
	goto aF
aG:
	cC = 1
	m.StepsLeft = b - 1
	et = Fn5308(m, h, T, U, 15, cC, aT)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cC {
		k = c
		l = aT
		n = F
		o = ap
		p = T
		q = U
		r = V
		s = 13
		goto a
	}
	aq = et
	goto aH
aI:
	cD = aq + 8
	bq = c + 12
	cE = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	*(*int32)(unsafe.Add(a, uint32(bq))) = aq
	*(*int32)(unsafe.Add(a, uint32(cE+4))) = aq
	br = y + 28
	ew = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	ex = *(*int32)(unsafe.Add(a, uint32(f)+140))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+136))
	aU = ey
	aV = ex
	bs = cD
	ar = bq
	bt = br
	goto aJ
aK:
	cF = 1
	m.StepsLeft = b - 1
	eA = Fn5308(m, h, aU, aV, 23, cF, f)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == cF {
		k = aU
		l = aV
		n = F
		o = bs
		p = ar
		q = bt
		r = V
		s = 14
		goto a
	}
	as = eA
	goto aL
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = as
	bv = F + 28
	eD = *(*int32)(unsafe.Add(a, uint32(bv)))
	cG = eD + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cG
	cH = cG
	cI = bu
	cJ = bv
	goto aN
aO:
	m.G0 = f + 144
	m.StepsLeft = b
	return
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(by+20)))
	h = bw
	c = bx
	j = eG
	d = bz
	e = bA
	t = bB
	g = bC
	b1 = bD
	goto n
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ef, eg, eh, ei, ej, g, ek, el, em, en, eo, ep, eq, er, o int32
	var ck, j, B, cl, al, cm, am, es, et, eu, ev, ew, ex, ey, C, ez int32
	var eA, bh, c, an, ao, eB, D, eC, cn, co, eD, eE, eF, eG, eH, bi int32
	var eI, eJ, eK, aI, bj, cp, eL, eM, eN, eO, eP, eQ, eR, cq, eS, eT int32
	var cr, N, eU, cs, ct, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bk int32
	var e5, e6, e7, e8, e9, cu, cv, bl, fa, cw, fb, fc, fd, bm, bn, fe int32
	var cx, bo, bp, E, ff, cy, fg, fh, cz, cA, fi, O, ap, aJ, fj, bq int32
	var fk, fl, fm, fn, fo, aq, fp, fq, fr, fs, ft, br, bs, aK, cB, cC int32
	var fu, fv, fw, fx, fy, fz, fA, cD, fB, fC, bt, cE, fD, fE, fF, bu int32
	var bv, fG, cF, fH, fI, cG, fJ, fK, fL, fM, fN, fO, fP, ar, fQ, fR int32
	var fS, cH, fT, p, fU, cI, fV, cJ, fW, cK, aL, bw, fX, bx, fY, fZ int32
	var f0, f1, f2, cL, f3, f4, by, bz, f5, f6, f7, f8, f9, ga, gb, bA int32
	var gc, cM, gd, ge, bB, gf, gg, cN, gh, P, gi, cO, cP, gj, gk, gl int32
	var gm, gn, gp, cQ, gq, gr, gs, cR, gt, as, gu, aM, gv, cS, aN, at int32
	var cT, gw, gx, aO, gy, au, gz, gA, gB, gC, gD, Q, gE, gF, gG, gH int32
	var gI, gJ, av, bC, cU, h, aw, cV, gK, gL, gM, gN, gO, gP, gQ, F int32
	var gR, gS, cW, aP, aQ, gT, cX, cY, gU, bD, ax, cZ, bE, aR, aS, aT int32
	var gV, bF, aU, bG, bH, gW, c0, c1, gX, gY, c2, k, c3, bI, gZ, c4 int32
	var c5, g0, bJ, g1, g2, c6, c7, c8, c9, g3, bK, aV, G, q, g4, g5 int32
	var aW, g6, g7, da, g8, aX, g9, ha, ay, hb, hc, hd, he, hf, hg, bL int32
	var hh, hi, aY, hj, hk, hl, db, dc, hm, hn, bM, ho, hp, hq, R, S int32
	var T, U, V, hr, hs, ht, hu, hv, hw, W, hx, hy, hz, dd, hA, bN int32
	var hB, de, bO, df, dg, bP, r, dh, bQ, aZ, di, bR, dj, hC, hD, hE int32
	var hF, hG, hH, hI, s, hJ, hK, hL, hM, hN, hO, hP, bS, l, e, dk int32
	var dl, dm, dn, hQ, hR, hS, hT, hU, hV, hW, n, hX, hY, do, dp, hZ int32
	var dq, h0, dr, ds, d, H, a0, bT, bU, h1, h2, a1, a2, h3, dt, du int32
	var h4, h5, h6, h7, h8, a3, h9, ia, ib, ic, bV, bW, a4, dv, id, ie int32
	var ig, ih, ii, ij, ik, dw, il, im, az, bX, bY, in, dx, bZ, io, ip int32
	var dy, iq, ir, is, it, iu, iv, iw, a5, ix, iy, iz, dz, iA, dA, iB int32
	var dB, aA, X, iC, dC, iD, iE, dD, iF, b0, iG, iH, a6, iI, dE, iJ int32
	var iK, aB, iL, iM, dF, b1, t, iN, iO, iP, b2, iQ, dG, b3, iR, iS int32
	var iT, dH, dI, iU, iV, Y, a7, iW, dJ, iX, iY, iZ, i0, i1, a8, i2 int32
	var i3, i4, i5, b4, b5, a9, dK, i6, i7, i8, i9, ja, jb, jc, dL, jd int32
	var je, aC, b6, b7, jf, dM, b8, jg, jh, dN, ji, jj, jk, jl, jm, jn int32
	var jo, ba, jp, jq, jr, dO, js, b9, jt, dP, bb, ju, jv, jw, ca, jx int32
	var jy, jz, jA, jB, dQ, bc, jC, u, v, w, x, y, jD, jE, jF, jG int32
	var jH, jI, z, jJ, jK, jL, dR, jM, dS, jN, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, jO, jP, jQ, jR, jS, jT, i, jU, jV, jW int32
	var dT, jX, jY, aD, aE, jZ, cb, bd, dU, aF, dV, cc, dW, dX, dY, dZ int64
	var cd, be, d0, aG, d1, ce, d2, d3, d4, d5, cf, d6, j0, d7, d8, j1 int64
	var d9, cg, aH, ch, bf, j2, ai, bg, ea, ci, cj, I, J, eb, ec, j3 int64
	var ed, K, j4, L, ee, A, aj, ak int64
	_ = hc
	f = 0
	dT = 0
	ef = m.G1
	if ef == 2 {
		goto r
	}
	o = l0
	ck = l1
	j = l2
	B = l3
	cl = f
	al = f
	cm = f
	am = f
	aD = dT
	aE = dT
s:
	es = m.G1
	if es == 2 {
		goto t
	}
	C = f
u:
	ez = m.G1
	if ez == 0 {
		goto v
	}
	c = ck
	an = cl
	ao = cm
w:
	eB = m.G1
	if eB == 0 {
		goto x
	}
	D = an
y:
	eC = m.G1
	cn = 0
	if base.B2i32(eC == cn)|base.B2i32(C == cn) != 0 {
		goto z
	}
A:
	e9 = m.G1
	if e9 == 0 {
		goto B
	}
	bl = B
	ch = aD
	bf = aE
C:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(C == 1) != 0 {
		goto D
	}
	ai = ch
E:
	fc = m.G1
	if fc == 0 {
		goto F
	}
	bm = bl
	bn = D
	ci = ai
	cj = bf
f:
	fe = m.G1
	if fe == 0 {
		goto G
	}
	cx = ao
H:
	bo = bm
	bp = bn
	E = cx
	I = ci
	J = cj
g:
	ff = m.G1
	if ff == 0 {
		goto I
	}
	O = j
	ap = bo
	aJ = bp
J:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(C == 2) != 0 {
		goto K
	}
	p = aJ
L:
	fU = m.G1
	if fU == 0 {
		goto M
	}
	aL = al
	bw = am
N:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(C == 3) != 0 {
		goto O
	}
	as = bw
P:
	gu = m.G1
	if gu == 0 {
		goto Q
	}
	aM = aL
R:
	gv = m.G1
	if aM != 0 {
		goto S
	}
	cS = 1
T:
	if cS != 0 {
		goto U
	}
	bP = o
	r = c
	dh = O
	bQ = ap
	aZ = p
	di = aM
	bR = E
	dj = as
	eb = I
	ec = J
V:
	hC = m.G1
	if hC == 0 {
		goto W
	}
X:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(C == 5) != 0 {
		goto Y
	}
	dS = bQ
Z:
	jN = m.G1
	if jN == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 48
	ej = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	em = *(*int32)(unsafe.Add(a, uint32(g)+12))
	en = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	jY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ek
	ck = er
	j = el
	B = em
	cl = en
	al = eo
	cm = ep
	am = eq
	aD = jY
	aE = jX
	goto s
b:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = ah
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = ag
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 48
	m.StepsLeft = b
	return 0
t:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	C = ey
	goto u
v:
	eA = m.G0
	bh = eA - 80
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+60)) = j
	c = bh
	an = B - 1
	ao = 0
	goto w
x:
	switch an {
	case 0:
		bm = B
		bn = an
		ci = aD
		cj = aE
		goto f
	case 1:
		bo = B
		bp = an
		E = ao
		I = aD
		J = aE
		goto g
	default:
	}
	D = c - -64
	goto y
z:
	co = 0
	eD = m.G1
	if eD == 2 {
		goto ab
	}
	aI = D
	bj = B
	cp = co
ac:
	eL = m.G1
	if eL == 2 {
		goto ad
	}
	cq = co
ae:
	eS = m.G1
	if eS == 0 {
		goto af
	}
	N = cp
ag:
	eU = m.G1
	cs = 0
	if base.B2i32(eU == cs)|base.B2i32(cq == cs) != 0 {
		goto ah
	}
ai:
	eW = m.G1
	if eW == 0 {
		goto aj
	}
h:
	e8 = m.G1
	if e8 == 1 {
		Z = o
		aa = c
		ab = j
		ac = B
		ad = D
		ae = al
		af = ao
		ag = am
		aj = aD
		ak = aE
		ah = 0
		goto b
	}
	goto A
ab:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	aI = eI
	bj = eJ
	cp = eK
	goto ac
ak:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aI
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = N
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto h
ad:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cq = eR
	goto ae
af:
	eT = m.G0
	cr = eT - 16
	m.G0 = cr
	N = cr
	goto ag
ah:
	ct = 1
	m.StepsLeft = b - 1
	Fn8119(m, N, bj, ct)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == ct {
		goto ak
	}
	goto ai
aj:
	eX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	jZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = jZ
	eY = base.I32_div_s(eX, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = base.I64_extend_i32_s(eY)
	m.G0 = N + 16
	goto h
B:
	cu = c + 16
	cb = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bd = 0
	dU = 1000000000
	aF = 32
	dV = int64(uint64(cb) >> (uint(aF) % 64))
	cc = 4294967295
	dW = cb & cc
	dX = dU * dW
	dY = int64(uint64(dX)>>(uint(aF)%64)) + dU*dV
	dZ = dW*bd + dY&cc
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = cb*bd + bd + bd*dV + int64(uint64(dY)>>(uint(aF)%64)) + int64(uint64(dZ)>>(uint(aF)%64))
	*(*int64)(unsafe.Add(a, uint32(cu))) = dX&cc | dZ<<(uint(aF)%64)
	cd = *(*int64)(unsafe.Add(a, uint32(c)+72))
	be = 0
	d0 = 1000
	aG = 32
	d1 = int64(uint64(cd) >> (uint(aG) % 64))
	ce = 4294967295
	d2 = cd & ce
	d3 = d0 * d2
	d4 = int64(uint64(d3)>>(uint(aG)%64)) + d0*d1
	d5 = d2*be + d4&ce
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cd*be + be + be*d1 + int64(uint64(d4)>>(uint(aG)%64)) + int64(uint64(d5)>>(uint(aG)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = d3&ce | d5<<(uint(aG)%64)
	cf = -1
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j0 = *(*int64)(unsafe.Add(a, uint32(c)))
	d7 = d6 + j0
	if uint64(d7) < uint64(d6) {
		goto al
	}
	d8 = d7
am:
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j1 != 0 {
		goto an
	}
	d9 = d8
ao:
	cg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if cg != 0 {
		goto ap
	}
	aH = d9
aq:
	cv = base.B2i32(aH == 0)
	if aH == 0 {
		bm = cv
		bn = D
		ci = cg
		cj = aH
		goto f
	}
	bl = cv
	ch = cg
	bf = aH
	goto C
al:
	d8 = cf
	goto am
an:
	d9 = cf
	goto ao
ap:
	aH = cf
	goto aq
D:
	m.StepsLeft = b - 1
	j2 = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fb = m.G1
	if fb == cw {
		Z = o
		aa = c
		ab = j
		ac = bl
		ad = D
		ae = al
		af = ao
		ag = am
		aj = ch
		ak = bf
		ah = cw
		goto b
	}
	ai = j2
	goto E
F:
	bg = ai + bf
	fd = base.B2i32(uint64(bg) < uint64(ai))
	if uint64(bg) < uint64(ai) {
		goto ar
	}
	ea = bg
as:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ea
	bo = fd
	bp = D
	E = c + 48
	I = ai
	J = bg
	goto g
ar:
	ea = -1
	goto as
G:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	cx = c + 48
	goto H
I:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy&8192 != 0 {
		goto at
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j+20)))
	fh = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cz = fg
	cA = fh
au:
	fi = *(*int32)(unsafe.Add(a, _consts[74]))
	O = cA
	ap = cz
	aJ = fi
	goto J
at:
	cz = j + 12
	cA = int32(uint32(cy)>>15) & 127
	goto au
K:
	bq = 0
	fk = m.G1
	if fk == 2 {
		goto av
	}
	br = aJ
	bs = 4
	aK = 18067152
	cB = bq
	cC = bq
aw:
	fu = m.G1
	if fu == 2 {
		goto ax
	}
	cD = bq
ay:
	fB = m.G1
	if fB == 0 {
		goto az
	}
	bu = cB
	bv = cC
aA:
	fG = m.G1
	cF = 0
	if base.B2i32(fG == cF)|base.B2i32(cD == cF) != 0 {
		goto aB
	}
	cG = aK
aC:
	fJ = m.G1
	if fJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fT = m.G1
	if fT == 1 {
		Z = o
		aa = c
		ab = O
		ac = ap
		ad = aJ
		ae = al
		af = E
		ag = am
		aj = I
		ak = J
		ah = 2
		goto b
	}
	p = cH
	goto L
av:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 20
	fo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aq)))
	fq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	br = fp
	bs = fq
	aK = fr
	cB = ft
	cC = fs
	goto aw
aE:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bu
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	cH = 0
	goto i
ax:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cD = fA
	goto ay
az:
	fC = m.G0
	bt = fC - 16
	m.G0 = bt
	cE = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cE
	fD = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+12)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+328)))
	bu = fF
	bv = bt
	goto aA
aB:
	m.StepsLeft = b - 1
	fH = Fn4368(m, bu, br, bs, aK)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto aE
	}
	cG = fH
	goto aC
aD:
	m.G0 = bv + 16
	cH = cG
	goto i
M:
	cI = p + 20
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	cJ = fV & 1
	if cJ != 0 {
		goto aF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = fW
aG:
	aL = cK
	bw = cJ
	goto N
aF:
	cK = cI
	goto aG
O:
	bx = 0
	fY = m.G1
	if fY == 2 {
		goto aH
	}
	by = bx
	bz = bx
aI:
	f5 = m.G1
	if f5 == 2 {
		goto aJ
	}
	bA = bx
aK:
	gc = m.G1
	cM = 0
	if base.B2i32(gc == cM)|base.B2i32(bA == cM) != 0 {
		goto aL
	}
	bB = bz
aM:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bA == 1) != 0 {
		goto aN
	}
	P = by
aO:
	gi = m.G1
	if gi == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		Z = o
		aa = c
		ab = O
		ac = ap
		ad = p
		ae = aL
		af = E
		ag = bw
		aj = I
		ak = J
		ah = 3
		goto b
	}
	as = cR
	goto P
aH:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 8
	f2 = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	by = f3
	bz = f4
	goto aI
k:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cP
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = by
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = cO
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 8
	cR = 0
	goto j
aJ:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bA = gb
	goto aK
aL:
	m.StepsLeft = b - 1
	gd = Fn4485(m, 48)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		cO = bz
		cP = 0
		goto k
	}
	bB = gd
	goto aM
aN:
	m.StepsLeft = b - 1
	gg = Fn4485(m, 24)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		cO = bB
		cP = cN
		goto k
	}
	P = gg
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bB
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 18073952
	*(*int64)(unsafe.Add(a, uint32(P))) = 770
	cR = P
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(aL))) = as
	aM = base.B2i32(O <= 0)
	goto R
S:
	cS = gv
	goto T
U:
	aN = O
	at = ap
	cT = aM
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	aO = cT
aS:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(C == 4) != 0 {
		goto aT
	}
	bN = aO
aU:
	hB = m.G1
	if hB == 0 {
		goto aV
	}
	df = aN
	dg = at
aW:
	bP = o
	r = c
	dh = df
	bQ = dg
	aZ = p
	di = bN
	bR = E
	dj = as
	eb = I
	ec = J
	goto V
aR:
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	aO = gx
	goto aS
aT:
	au = 0
	gz = m.G1
	if gz == 2 {
		goto aX
	}
	av = au
	bC = p
	cU = au
	h = aO
	aw = au
	cV = au
aY:
	gK = m.G1
	if gK == 2 {
		goto aZ
	}
	F = au
a0:
	gR = m.G1
	if gR == 0 {
		goto a1
	}
	aP = cU
	aQ = cV
a2:
	gT = m.G1
	if gT == 0 {
		goto a3
	}
	bF = av
	aU = bC
	bG = aP
	bH = aw
a4:
	gW = m.G1
	c0 = 0
	if base.B2i32(gW == c0)|base.B2i32(F == c0) != 0 {
		goto a5
	}
a6:
	gY = m.G1
	if gY == 0 {
		goto a7
	}
	c2 = bF
	k = aU
	c3 = bG
	bI = bH
a8:
	gZ = m.G1
	if gZ == 0 {
		goto a9
	}
	aV = c2
	G = c3
	q = bI
ba:
	g4 = m.G1
	if g4 == 0 {
		goto bb
	}
	aW = aV
bc:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(F == 1) != 0 {
		goto bd
	}
	aX = aW
be:
	g9 = m.G1
	if g9 == 0 {
		goto bf
	}
	ay = aX
bg:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(F == 2) != 0 {
		goto bh
	}
bi:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(F == 3) != 0 {
		goto bj
	}
bk:
	hg = m.G1
	if hg == 0 {
		goto bl
	}
	bL = ay
bm:
	hh = m.G1
	if hh == 0 {
		goto bn
	}
	aY = k
bo:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(F == 4) != 0 {
		goto bp
	}
bq:
	hl = m.G1
	if hl == 0 {
		goto br
	}
	db = bL
	dc = aY
bs:
	hm = m.G1
	if hm == 0 {
		goto bt
	}
	bM = dc
bu:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(F == 5) != 0 {
		goto bv
	}
bw:
	hq = m.G1
	if hq == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hA = m.G1
	if hA == 1 {
		Z = o
		aa = c
		ab = aN
		ac = at
		ad = p
		ae = aO
		af = E
		ag = as
		aj = I
		ak = J
		ah = 4
		goto b
	}
	bN = dd
	goto aU
aX:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 24
	gD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(Q)))
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	av = gJ
	bC = gE
	cU = gF
	h = gI
	aw = gG
	cV = gH
	goto aY
c:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = V
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = aQ
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	dd = 0
	goto l
aZ:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	F = gQ
	goto a0
a1:
	gS = m.G0
	cW = gS - 16
	m.G0 = cW
	aP = base.B2i32(h == 0)
	aQ = cW
	goto a2
a3:
	if aP != 0 {
		aR = av
		aS = aP
		aT = aw
		goto d
	}
	cX = h & 3
	if cX != 0 {
		aR = av
		aS = cX
		aT = aw
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	gU = base.B2i32(cY&31 != 12)
	if cY&31 != 12 {
		aR = av
		aS = gU
		aT = aw
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ax = bD & -2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = base.B2i32(ax == 18067088)
	if ax == 18067088 {
		c2 = cZ
		k = bC
		c3 = ax
		bI = bD
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+52)))
	if bE != 0 {
		ax = bE
		goto by
	}
	aR = cZ
	aS = bE
	aT = bD
d:
	gV = *(*int32)(unsafe.Add(a, _consts[29]))
	bF = aR
	aU = gV
	bG = aS
	bH = aT
	goto a4
a5:
	c1 = 0
	m.StepsLeft = b - 1
	Fn3887(m, aU, 16797439, c1)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		R = bF
		S = aU
		T = bG
		U = bH
		V = c1
		goto c
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	c4 = 20
	c5 = h + c4
	if bI&1 == 0 {
		goto bz
	}
	bJ = c5
bA:
	g1 = *(*int32)(unsafe.Add(a, uint32(k+c4)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	c6 = *(*int32)(unsafe.Add(a, _consts[76]))
	if c6 != 0 {
		bK = c6
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c7
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+28)))
	if c9 == c8 {
		bK = c8
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c9+12)))
	bK = g3
m:
	aV = base.B2i32(bK != g2)
	G = bJ
	q = g1
	goto ba
bz:
	g0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bJ = g0
	goto bA
bb:
	if aV != 0 {
		bL = aV
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	aW = g5
	goto bc
bd:
	m.StepsLeft = b - 1
	g7 = Fn7354(m, aW, h, 0)
	a = m.M
	b = m.StepsLeft
	da = 1
	g8 = m.G1
	if g8 == da {
		R = aW
		S = k
		T = G
		U = q
		V = da
		goto c
	}
	aX = g7
	goto be
bf:
	if aX != 0 {
		db = aX
		dc = k
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = ha
	goto bg
bh:
	m.StepsLeft = b - 1
	hc = Fn7357(m, ay, h, G)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		R = ay
		S = k
		T = G
		U = q
		V = 2
		goto c
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4361(m, k, h)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		R = ay
		S = k
		T = G
		U = q
		V = 3
		goto c
	}
	goto bk
bl:
	m.G0 = aQ + 16
	dd = k
	goto l
bn:
	hi = *(*int32)(unsafe.Add(a, _consts[77]))
	aY = hi
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3887(m, aY, 16820284, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		R = bL
		S = aY
		T = G
		U = q
		V = 4
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	hn = *(*int32)(unsafe.Add(a, _consts[29]))
	bM = hn
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn3887(m, bM, 16901047, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		R = db
		S = bM
		T = G
		U = q
		V = 5
		goto c
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	de = at + 4
	bO = aN - 1
	if bO != 0 {
		aN = bO
		at = de
		cT = bN
		goto aQ
	}
	df = bO
	dg = de
	goto aW
W:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = aZ
	goto X
Y:
	hE = m.G1
	if hE == 2 {
		goto bB
	}
	bS = aZ
	l = bP
	e = bR
	dk = f
	dl = f
	dm = f
	dn = f
	ed = 0
bC:
	hQ = m.G1
	if hQ == 2 {
		goto bD
	}
	n = f
bE:
	hX = m.G1
	if hX == 0 {
		goto bF
	}
	ds = bS
	d = dk
	H = dl
	a0 = dn
bG:
	bT = ds
	bU = dm
	K = ed
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = m.G1
	if h1 == 0 {
		goto bH
	}
	a1 = bT
	a2 = bU
bI:
	h3 = m.G1
	dt = 0
	if base.B2i32(h3 == dt)|base.B2i32(n == dt) != 0 {
		goto bJ
	}
	dA = a1
bK:
	iB = m.G1
	if iB == 0 {
		goto bL
	}
	aA = dA
	X = a2
bM:
	iC = m.G1
	if X != 0 {
		goto bN
	}
	dC = 1
bO:
	if dC != 0 {
		goto bP
	}
	b1 = aA
	t = X
bQ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(n == 3) != 0 {
		goto bR
	}
	b2 = b1
bS:
	iQ = m.G1
	if iQ == 0 {
		goto bT
	}
	b3 = b2
bU:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(n == 4) != 0 {
		goto bV
	}
	L = K
bW:
	iT = m.G1
	if iT == 0 {
		goto bX
	}
	dI = b3
bY:
	iU = m.G1
	if iU == 0 {
		goto bZ
	}
	Y = dI
	a7 = l
b0:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(n == 5) != 0 {
		goto b1
	}
	b9 = a7
b2:
	jt = m.G1
	if jt == 0 {
		goto b3
	}
	bb = e
b4:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(n == 6) != 0 {
		goto b5
	}
	ca = b9
b6:
	jx = m.G1
	if jx == 0 {
		goto b7
	}
b8:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(n == 7) != 0 {
		goto b9
	}
	dQ = Y
ca:
	bc = dQ
e:
	jC = m.G1
	if jC == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	jM = m.G1
	if jM == 1 {
		Z = bP
		aa = r
		ab = dh
		ac = bQ
		ad = aZ
		ae = di
		af = bR
		ag = dj
		aj = eb
		ak = ec
		ah = 5
		goto b
	}
	dS = dR
	goto Z
bB:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 36
	hI = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(s)))
	hK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	j3 = *(*int64)(unsafe.Add(a, uint32(s)+28))
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = hP
	l = hJ
	e = hK
	dk = hL
	dl = hM
	dm = hN
	dn = hO
	ed = j3
	goto bC
a:
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = y
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH + 4
	jI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = A
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 36
	dR = 0
	goto o
bD:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	n = hW
	goto bE
bF:
	hY = m.G0
	do = hY - 48
	m.G0 = do
	dp = bS + 20
	hZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if dq != 0 {
		goto cc
	}
	dr = 0
cd:
	ds = dp
	d = do
	H = dr
	a0 = hZ
	goto bG
cc:
	h0 = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	dr = h0
	goto cd
bH:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	h2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = h2
	a2 = d + 36
	goto bI
bJ:
	du = 0
	h4 = m.G1
	if h4 == 2 {
		goto ce
	}
	bV = a1
	bW = 3626
	a4 = a2
	dv = du
cf:
	id = m.G1
	if id == 2 {
		goto cg
	}
	dw = du
ch:
	il = m.G1
	if il == 0 {
		goto ci
	}
	bX = bW
	bY = dv
cj:
	in = m.G1
	dx = 0
	if base.B2i32(in == dx)|base.B2i32(dw == dx) != 0 {
		goto ck
	}
	dy = a4
cl:
	iq = m.G1
	if iq == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iA = m.G1
	if iA == 1 {
		u = a1
		v = l
		w = e
		x = a2
		A = K
		y = 0
		goto a
	}
	dA = dz
	goto bK
ce:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 16
	h8 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ia = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	bV = h9
	bW = ia
	a4 = ib
	dv = ic
	goto cf
cn:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = bZ
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bY
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 16
	dz = 0
	goto p
cg:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	dw = ik
	goto ch
ci:
	im = m.G0
	az = im - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bW
	bX = az + 8
	bY = az
	goto cj
ck:
	bZ = 0
	m.StepsLeft = b - 1
	io = Fn7369(m, bV, 4075, bZ, bX, bZ)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		goto cn
	}
	dy = io
	goto cl
cm:
	m.G0 = bY + 16
	dz = dy
	goto p
bL:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aA = dB
	X = base.B2i32(dB == 0)
	goto bM
bN:
	dC = iC
	goto bO
bP:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(n == 1) != 0 {
		goto co
	}
	b0 = aA
cp:
	iG = m.G1
	if iG == 0 {
		goto cq
	}
	a6 = b0
cr:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(n == 2) != 0 {
		goto cs
	}
	aB = a6
ct:
	iL = m.G1
	if iL == 0 {
		goto cu
	}
	dF = X
cv:
	b1 = aB
	t = dF
	goto bQ
co:
	m.StepsLeft = b - 1
	iE = Fn6526(m, H, aA)
	a = m.M
	b = m.StepsLeft
	dD = 1
	iF = m.G1
	if iF == dD {
		u = aA
		v = l
		w = e
		x = X
		A = K
		y = dD
		goto a
	}
	b0 = iE
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b0
	iH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iH
	a6 = d + 16
	goto cr
cs:
	dE = 2
	m.StepsLeft = b - 1
	iJ = Fn2960(m, dE, a6)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		u = a6
		v = l
		w = e
		x = X
		A = K
		y = dE
		goto a
	}
	aB = iJ
	goto ct
cu:
	iM = base.B2i32(aB != 2)
	if aB != 2 {
		bc = aB
		goto e
	}
	dF = iM
	goto cv
bR:
	m.StepsLeft = b - 1
	iO = Fn6527(m, l, H, e)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		u = b1
		v = l
		w = e
		x = t
		A = K
		y = 3
		goto a
	}
	b2 = iO
	goto bS
bT:
	if b2 == 0 {
		goto cw
	}
	dG = base.B2i32(e == 0)
	if e == 0 {
		bT = dG
		bU = t
		goto n
	}
	b3 = dG
	goto bU
cw:
	bc = 2
	goto e
bV:
	m.StepsLeft = b - 1
	j4 = Fn7943(m)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		u = b3
		v = l
		w = e
		x = t
		A = K
		y = 4
		goto a
	}
	L = j4
	goto bW
bX:
	ee = *(*int64)(unsafe.Add(a, uint32(e)))
	dH = base.B2i32(uint64(L) < uint64(ee))
	if uint64(L) < uint64(ee) {
		bT = dH
		bU = t
		K = L
		goto n
	}
	dI = dH
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	iV = *(*int32)(unsafe.Add(a, uint32(a0)))
	Y = d + 36
	a7 = iV
	goto b0
b1:
	dJ = 0
	iX = m.G1
	if iX == 2 {
		goto cx
	}
	b4 = a7
	b5 = 3626
	a9 = Y
	dK = dJ
cy:
	i6 = m.G1
	if i6 == 2 {
		goto cz
	}
	dL = dJ
cA:
	jd = m.G1
	if jd == 0 {
		goto cB
	}
	b6 = b5
	b7 = dK
cC:
	jf = m.G1
	dM = 0
	if base.B2i32(jf == dM)|base.B2i32(dL == dM) != 0 {
		goto cD
	}
	dN = a9
cE:
	ji = m.G1
	if ji == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	js = m.G1
	if js == 1 {
		u = Y
		v = a7
		w = e
		x = t
		A = L
		y = 5
		goto a
	}
	b9 = dO
	goto b2
cx:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 16
	i1 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	b4 = i2
	b5 = i3
	a9 = i4
	dK = i5
	goto cy
cG:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = b8
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b7
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	dO = 0
	goto q
cz:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	dL = jc
	goto cA
cB:
	je = m.G0
	aC = je - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b5
	b6 = aC + 8
	b7 = aC
	goto cC
cD:
	b8 = 0
	m.StepsLeft = b - 1
	jg = Fn7369(m, b4, 4075, b8, b6, b8)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		goto cG
	}
	dN = jg
	goto cE
cF:
	m.G0 = b7 + 16
	dO = dN
	goto q
b3:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dP != 0 {
		bb = dP
		goto b4
	}
	bc = 2
	goto e
b5:
	m.StepsLeft = b - 1
	jv = Fn6526(m, H, bb)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		u = Y
		v = b9
		w = bb
		x = t
		A = L
		y = 6
		goto a
	}
	ca = jv
	goto b6
b7:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ca
	jy = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d))) = jy
	goto b8
b9:
	m.StepsLeft = b - 1
	jA = Fn2960(m, 2, d)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		u = Y
		v = ca
		w = bb
		x = t
		A = L
		y = 7
		goto a
	}
	dQ = jA
	goto ca
cb:
	m.G0 = d + 48
	dR = bc
	goto o
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = r - -64
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = r + 60
	m.G0 = r + 80
	m.StepsLeft = b
	return dS
}
func Fn7090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, cI, cJ, cK, cL, cM, h, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, ae, as, g, e, c, f, l, bo, bp, d, cX, cY, cZ, c0, c1 int32
	var c2, c3, q, c4, bq, at, C, c5, br, c6, bs, au, aP, c7, bt, bu int32
	var c8, c9, aQ, da, af, r, db, av, dc, bv, bw, W, dd, de, bx, aw int32
	var df, aR, dg, dh, aS, di, ag, dj, s, by, n, ax, bz, bA, aT, bB int32
	var aU, dk, dl, aV, ay, bC, bD, dm, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var D, bM, X, ah, dn, do, dp, bN, ai, E, t, dq, bO, dr, bP, ds int32
	var dt, az, du, bQ, bR, dv, aW, bS, bT, bU, aX, aY, aZ, a0, a1, dw int32
	var aA, aj, a2, i, a3, bV, dx, bW, aB, aC, j, aD, bX, bY, a4, bZ int32
	var Y, dy, b0, b1, a5, b2, b3, a6, b4, b5, dz, b6, b7, b8, aE, a7 int32
	var F, aF, a8, a9, G, dA, b9, ca, cb, u, Z, aa, cc, dB, dC, cd int32
	var dD, ak, o, H, dE, ce, dF, cf, dG, dH, aG, dI, cg, ba, dJ, bb int32
	var ch, ci, cj, bc, ck, cl, cm, cn, aH, aI, aJ, aK, aL, aM, dK, co int32
	var dL, dM, aN, dN, cp, al, am, an, I, J, ao, ab, K, dO, cq, cr int32
	var L, bd, ap, dP, dQ, dR, ac, ad, dS, cs, dT, dU, aq, dV, ct, be int32
	var cu, cv, dW, v, w, x, y, z, p, A, B, dX, aO, bf, bg, bh int32
	var bi, bj, bk, bl, dY, cw, dZ, cx, cy, cz, bm, cA, cB, cC, cD, bn int32
	var cE, cF, d0, cG, d1, d2, cH, d3, N, O, P, Q, R, S, T, U int32
	var V, d4, d5, d6, d7, d8, d9, k, ea, eb, ec int32
	ar = 0
	cI = m.G1
	if cI == 2 {
		goto g
	}
	ae = l0
	as = l1
	g = l2
	e = l3
	c = l4
	f = l5
	l = l6
	bo = ar
	bp = ar
	d = ar
h:
	cX = m.G1
	if cX == 2 {
		goto i
	}
	q = ar
j:
	c4 = m.G1
	if c4 == 0 {
		goto k
	}
	at = bo
	C = bp
l:
	c5 = m.G1
	if c5 == 0 {
		goto m
	}
	au = ae
	aP = as
n:
	c7 = m.G1
	bt = 0
	if base.B2i32(c7 == bt)|base.B2i32(q == bt) != 0 {
		goto o
	}
	aQ = au
p:
	da = m.G1
	if da == 0 {
		goto q
	}
	af = aQ
	r = aP
r:
	db = m.G1
	if db != 0 {
		goto s
	}
	av = base.B2i32(e == 0)
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	W = av
v:
	dd = m.G1
	if dd == 0 {
		goto w
	}
	aw = af
x:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aS = aw
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ag = aS
B:
	dj = m.G1
	if dj == 0 {
		goto C
	}
	bF = ag
	bG = r
	bH = g
	bI = W
	bJ = C
D:
	bK = bF
	bL = bG
	D = bH
	bM = e
	X = bI
	ah = bJ
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto F
	}
	ai = bK
	E = bL
	t = bM
G:
	dq = m.G1
	if ai != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
	bR = X
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aY = ai
	aZ = D
	a0 = bR
	a1 = ah
M:
	dw = m.G1
	if dw == 0 {
		bm = aY
		cA = E
		cB = aZ
		cC = t
		cD = c
		bn = a0
		cE = a1
		cF = d
		goto N
	}
	aA = aY
	aj = E
	a2 = aZ
	i = t
	a3 = a0
	bV = a1
O:
	dx = m.G1
	if dx == 0 {
		goto P
	}
	aE = aA
	a7 = aj
	F = a2
	aF = i
	a8 = c
	a9 = a3
	G = bV
Q:
	dA = m.G1
	if dA == 0 {
		goto R
	}
	b9 = aF
S:
	ca = aE
	cb = a7
	u = b9
	Z = a8
	aa = a9
	cc = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB == 0 {
		goto U
	}
	ak = ca
	o = cb
	H = cc
V:
	dE = m.G1
	ce = 0
	if H&base.B2i32(dE == ce) == ce {
		goto W
	}
	ba = aa
X:
	dJ = m.G1
	if dJ == 0 {
		goto Y
	}
	ck = ak
	cl = u
	cm = Z
	cn = ba
Z:
	aH = ck
	aI = o
	aJ = cl
	aK = cm
	aL = cn
	aM = H
aa:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(q == 4) != 0 {
		goto ab
	}
	aN = aL
ac:
	dN = m.G1
	if aN != 0 {
		goto ad
	}
	cp = 1
ae:
	if cp == 0 {
		v = aH
		w = aI
		x = F
		y = aJ
		z = aK
		p = aN
		A = G
		B = aM
		goto a
	}
	al = aH
	am = aI
	an = F
	I = aJ
	J = aK
	ao = aN
	ab = G
	K = aM
c:
	dO = m.G1
	if dO|ab == 0 {
		goto af
	}
	cq = al
	cr = am
	L = an
	bd = ao
	ap = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ah
	}
	ac = cq
	ad = cr
ai:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(q == 5) != 0 {
		goto aj
	}
	aq = bd
ak:
	dV = m.G1
	if dV == 0 {
		goto al
	}
	cu = L
	cv = ap
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	v = ac
	w = ad
	x = cu
	y = I
	z = J
	p = aq
	A = cv
	B = K
a:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	aO = v
	bf = w
	bg = x
	bh = y
	bi = z
	bj = p
	bk = A
	bl = B
d:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	cy = aO
	cz = bj
aq:
	bm = cy
	cA = bf
	cB = bg
	cC = bh
	cD = bi
	bn = cz
	cE = bk
	cF = bl
N:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(q == 6) != 0 {
		goto ar
	}
	cH = bm
as:
	d3 = m.G1
	if d3 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 40
	cM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = cN
	as = cW
	g = cO
	e = cP
	c = cQ
	f = cR
	l = cS
	bo = cT
	bp = cU
	d = cV
	goto h
b:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = V
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = U
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	m.StepsLeft = b
	return 0
i:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto j
k:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	at = bq
	C = as | e
	goto l
m:
	if C != 0 {
		af = ae
		r = as
		goto r
	}
	br = base.B2i32(g|c == 0)
	if g|c == 0 {
		v = ae
		w = br
		x = g
		y = e
		z = c
		p = at
		A = C
		B = d
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if c6 <= 1 {
		goto au
	}
	bs = 0
av:
	au = bs
	aP = br
	goto n
au:
	bs = 128
	goto av
o:
	bu = 1
	m.StepsLeft = b - 1
	c8 = Fn7078(m, f, l, au, -1, bu)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == bu {
		N = au
		O = aP
		P = g
		Q = e
		R = c
		S = at
		T = C
		U = d
		V = 0
		goto b
	}
	aQ = c8
	goto p
q:
	m.StepsLeft = b
	return aQ
s:
	av = at
	goto t
u:
	if r != 0 {
		goto aw
	}
	bv = 1
ax:
	if bv == 0 {
		aA = af
		aj = r
		a2 = g
		i = e
		a3 = av
		bV = C
		goto O
	}
	if e != 0 {
		goto ay
	}
	bw = c
az:
	W = base.B2i32(bw == 0)
	goto v
aw:
	bv = av
	goto ax
ay:
	bw = g
	goto az
w:
	if W != 0 {
		ag = af
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if de <= 1 {
		goto aA
	}
	bx = 0
aB:
	aw = bx
	goto x
aA:
	bx = 128
	goto aB
y:
	aR = 1
	m.StepsLeft = b - 1
	dg = Fn7078(m, f, l, aw, -1, aR)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == aR {
		N = aw
		O = r
		P = g
		Q = e
		R = c
		S = W
		T = C
		U = d
		V = aR
		goto b
	}
	aS = dg
	goto z
A:
	m.StepsLeft = b
	return aS
C:
	if e != 0 {
		goto aC
	}
	s = r
aD:
	if e != 0 {
		goto aE
	}
	by = g
aF:
	if by == 0 {
		goto aG
	}
	if s == 0 {
		aO = ag
		bf = r
		bg = g
		bh = e
		bi = c
		bj = W
		bk = s
		bl = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	ay = *(*int32)(unsafe.Add(a, uint32(aV)))
	bC = base.B2i32(ay <= 0)
	if ay <= 0 {
		aO = ag
		bf = bC
		bg = aV
		bh = e
		bi = c
		bj = W
		bk = ay
		bl = d
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	dm = base.B2i32(1 < bD)
	if 1 < bD {
		goto aH
	}
	bE = 128
aI:
	bF = dm
	bG = bC
	bH = aV + 8
	bI = bE
	bJ = ay
	goto D
aC:
	s = e
	goto aD
aE:
	by = c
	goto aF
aG:
	m.StepsLeft = b - 1
	n = Fn9751(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto aJ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ax == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	bz = Fn9751(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto e
	}
	aT = -5
aL:
	if aT != 0 {
		v = ax
		w = r
		x = n
		y = e
		z = c
		p = aT
		A = s
		B = d
		goto a
	}
	bB = 4
	aU = *(*int32)(unsafe.Add(a, uint32(s+bB)))
	*(*int32)(unsafe.Add(a, uint32(n+bB))) = aU
	if aU != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b
	return 0
aJ:
	m.StepsLeft = b
	return -5
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ax
	aT = bA
	goto aL
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto e
aM:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dk, dl, aU)
	goto aN
aH:
	bE = 0
	goto aI
F:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	dp = *(*int32)(unsafe.Add(a, uint32(D-4)))
	bN = dp - 1
	ai = base.B2i32(uint32(bN) < uint32(X))
	E = bN
	t = do
	goto G
H:
	bO = dq
	goto I
J:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(q == 2) != 0 {
		goto aO
	}
	az = X
aP:
	du = m.G1
	if az != 0 {
		goto aQ
	}
	bQ = 1
aR:
	if bQ == 0 {
		v = ai
		w = E
		x = D
		y = t
		z = c
		p = az
		A = ah
		B = d
		goto a
	}
	bR = az
	goto K
aO:
	bP = 1
	m.StepsLeft = b - 1
	ds = Fn7078(m, f, l, X, E, bP)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bP {
		N = ai
		O = E
		P = D
		Q = t
		R = c
		S = X
		T = ah
		U = d
		V = 2
		goto b
	}
	az = ds
	goto aP
aQ:
	bQ = du
	goto aR
L:
	aW = base.B2i32(t != -1)
	if aW == 0 {
		goto aS
	}
	bS = D + 8
	bT = 1
	bU = t + bT
	aX = ah - bT
	if aX != 0 {
		bK = aW
		bL = E
		D = bS
		bM = t
		X = bU
		ah = aX
		goto E
	}
	aY = aW
	aZ = bS
	a0 = bU
	a1 = aX
	goto M
aS:
	m.StepsLeft = b
	return 0
P:
	if a2 == 0 {
		goto aT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = a5 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if c != 0 {
		al = aA
		am = aj
		an = b2
		I = a5
		J = c
		ao = a3
		ab = b3
		K = d
		goto c
	}
	a6 = aj
	b4 = b2
	b5 = b3
aU:
	dz = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if dz <= 1 {
		goto aV
	}
	b6 = 0
aW:
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aE = base.B2i32(b8 <= 0)
	a7 = a6
	F = b4
	aF = b7
	a8 = b8
	a9 = b6
	G = b5
	goto Q
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	aB = bW + 4
	aC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	j = Fn9751(m, 12)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j == 0 {
		goto aY
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	bX = Fn9751(m, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto f
	}
	a4 = -5
a0:
	if a4 != 0 {
		v = aD
		w = j
		x = aB
		y = i
		z = c
		p = a4
		A = aC
		B = d
		goto a
	}
	bZ = 4
	Y = *(*int32)(unsafe.Add(a, uint32(i+bZ)))
	*(*int32)(unsafe.Add(a, uint32(j+bZ))) = Y
	dy = base.B2i32(Y == 0)
	if Y == 0 {
		al = dy
		am = j
		an = aB
		I = i
		J = c
		ao = Y
		ab = aC
		K = d
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, b0, b1, Y)
	al = b0
	am = b1
	an = aB
	I = i
	J = c
	ao = Y
	ab = aC
	K = d
	goto c
aX:
	a6 = i
	b4 = aB
	b5 = aC
	goto aU
aY:
	m.StepsLeft = b
	return -5
f:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = bY
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aD
	a4 = bY
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto f
aV:
	b6 = 128
	goto aW
R:
	if aE != 0 {
		aH = aE
		aI = a7
		aJ = aF
		aK = a8
		aL = a9
		aM = d
		goto aa
	}
	b9 = aF + 8
	goto S
U:
	dC = *(*int32)(unsafe.Add(a, uint32(u-4)))
	cd = dC - 1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	ak = cd
	o = dD
	H = base.B2i32(uint32(cd) < uint32(aa))
	goto V
W:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 3) != 0 {
		goto a1
	}
	aG = aa
a2:
	dI = m.G1
	if aG != 0 {
		goto a3
	}
	cg = 1
a4:
	if cg == 0 {
		v = ak
		w = o
		x = F
		y = u
		z = Z
		p = aG
		A = G
		B = H
		goto a
	}
	ba = aG
	goto X
a1:
	cf = 1
	m.StepsLeft = b - 1
	dG = Fn7078(m, f, l, aa, ak, cf)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == cf {
		N = ak
		O = o
		P = F
		Q = u
		R = Z
		S = aa
		T = G
		U = H
		V = 3
		goto b
	}
	aG = dG
	goto a2
a3:
	cg = dI
	goto a4
Y:
	bb = base.B2i32(o == -1)
	if o == -1 {
		al = bb
		am = o
		an = F
		I = u
		J = Z
		ao = ba
		ab = G
		K = H
		goto c
	}
	ch = u + 8
	ci = 1
	cj = o + ci
	bc = Z - ci
	if bc != 0 {
		ca = bb
		cb = o
		u = ch
		Z = bc
		aa = cj
		cc = H
		goto T
	}
	ck = bb
	cl = ch
	cm = bc
	cn = cj
	goto Z
ab:
	co = 1
	m.StepsLeft = b - 1
	dL = Fn7078(m, f, l, aL, -1, co)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == co {
		N = aH
		O = aI
		P = F
		Q = aJ
		R = aK
		S = aL
		T = G
		U = aM
		V = 4
		goto b
	}
	aN = dL
	goto ac
ad:
	cp = dN
	goto ae
af:
	m.StepsLeft = b
	return 0
ah:
	dQ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	ac = dR
	ad = dQ
	goto ai
aj:
	cs = 1
	m.StepsLeft = b - 1
	dT = Fn7078(m, f, l, ac, ad, cs)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == cs {
		N = ac
		O = ad
		P = L
		Q = I
		R = J
		S = bd
		T = ap
		U = K
		V = 5
		goto b
	}
	aq = dT
	goto ak
al:
	if aq != 0 {
		v = ac
		w = ad
		x = L
		y = I
		z = J
		p = aq
		A = ap
		B = K
		goto a
	}
	ct = L + 8
	be = ap - 1
	if be != 0 {
		cq = ac
		cr = ad
		L = ct
		bd = aq
		ap = be
		goto ag
	}
	cu = ct
	cv = be
	goto am
an:
	m.StepsLeft = b
	return 0
ao:
	m.StepsLeft = b
	return p
ap:
	cw = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	dZ = base.B2i32(1 < cw)
	if 1 < cw {
		goto a5
	}
	cx = 128
a6:
	cy = dZ
	cz = cx
	goto aq
a5:
	cx = 0
	goto a6
ar:
	cG = 1
	m.StepsLeft = b - 1
	d1 = Fn7078(m, f, l, bn, -1, cG)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == cG {
		N = bm
		O = cA
		P = cB
		Q = cC
		R = cD
		S = bn
		T = cE
		U = cF
		V = 6
		goto b
	}
	cH = d1
	goto as
at:
	m.StepsLeft = b
	return cH
}
func Fn7133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, fD, fE, fF, fG, fH, n, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, a1, av, ae, af, a2, cX, cY, i, k, e, f, g, fU int32
	var fV, fW, fX, fY, fZ, f0, u, f1, cZ, c0, G, aw, f2, c1, f3, f4 int32
	var f5, f6, f7, ag, f8, f9, ga, gb, gc, gd, bP, l, ah, bQ, c2, V int32
	var ge, gf, gg, gh, gi, gj, gk, ai, gl, gm, c3, bR, c4, bS, a3, a4 int32
	var gn, c5, a5, gp, c6, gq, gr, gs, gt, gu, gv, gw, a6, gx, gy, gz int32
	var gA, gB, gC, gD, gE, c7, gF, gG, c8, gH, gI, gJ, gK, gL, gM, c9 int32
	var gN, gO, gP, gQ, gR, da, gS, a7, gT, a8, gU, a9, gV, gW, gX, gY int32
	var gZ, bT, g0, g1, g2, ax, db, dc, g3, g4, g5, g6, g7, g8, g9, ay int32
	var ha, hb, dd, de, W, df, az, hc, hd, he, dg, hf, hg, bU, hh, ba int32
	var hi, aA, hj, hk, dh, hl, bb, hm, di, hn, bc, ho, hp, hq, bV, hr int32
	var bW, hs, ht, hu, bd, be, bf, hv, hw, hx, hy, hz, hA, bX, hB, hC int32
	var hD, dj, dk, hE, dl, dm, bY, hF, dn, do, aj, ak, bZ, hG, b0, hH int32
	var hI, hJ, hK, hL, dp, hM, hN, b1, bg, hO, hP, hQ, hR, hS, hT, hU int32
	var bh, hV, dq, hW, hX, o, hY, hZ, h0, dr, h1, bi, h2, ds, h3, dt int32
	var h4, h5, b2, h6, b3, b4, b5, h7, h8, h9, ia, ib, ic, du, id, ie int32
	var ig, dv, ih, X, ii, ij, ik, il, im, in, io, H, ip, iq, ir, is int32
	var it, iu, iv, iw, ix, dw, dx, dy, aB, dz, dA, dB, dC, Y, iy, iz int32
	var iA, iB, iC, iD, iE, al, iF, iG, p, Z, b6, dD, iH, dE, dF, iI int32
	var dG, dH, dI, dJ, dK, dL, dM, iJ, dN, iK, b7, q, b8, aa, am, bj int32
	var ab, bk, iL, dO, iM, iN, J, iO, iP, iQ, iR, iS, iT, iU, dP, iV int32
	var iW, j, dQ, iX, iY, b9, iZ, i0, i1, i2, i3, i4, i5, i6, dR, i7 int32
	var dS, i8, ca, i9, dT, ja, jb, jc, jd, je, jf, jg, dU, jh, ji, jj int32
	var dV, dW, jk, an, jl, aC, jm, jn, aD, jo, aE, jp, jq, jr, js, jt int32
	var bl, ju, jv, jw, jx, bm, dX, dY, dZ, jy, jz, jA, jB, jC, jD, jE int32
	var d0, jF, jG, d1, d2, d3, d4, jH, d5, d6, d7, jI, jJ, jK, cb, d8 int32
	var cc, cd, ce, d9, ea, cf, jL, eb, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var bn, jU, jV, jW, ec, jX, cg, jY, jZ, bo, ch, j0, ed, ci, j1, j2 int32
	var j3, cj, j4, j5, j6, ee, ef, eg, ao, eh, ck, cl, cm, j7, j8, cn int32
	var j9, ei, co, cp, ej, ka, aF, kb, kc, bp, kd, ke, ek, el, kf, cq int32
	var kg, em, cr, kh, en, ki, kj, kk, kl, km, kn, ko, kp, cs, kq, kr int32
	var ks, kt, ku, kv, kw, eo, kx, ep, ky, ct, kz, eq, kA, kB, kC, kD int32
	var kE, kF, kG, er, kH, kI, kJ, kK, kL, kM, kN, kO, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, kP, kQ, kR, kS, kT, kU, I, kV, kW, kX, kY, kZ int32
	var cu, k0, k1, es, k2, cv, et, k3, eu, k4, k5, k6, k7, k8, aO, aP int32
	var aQ, aR, aS, k9, la, lb, lc, ld, le, ap, lf, lg, lh, ev, li, r int32
	var lj, bq, lk, br, ew, ll, c, cw, aT, lm, ex, ln, lo, ey, lp, cx int32
	var lq, s, lr, ls, bs, lt, bt, lu, lv, lw, lx, ly, aU, lz, lA, lB int32
	var lC, lD, ac, aV, ez, eA, eB, lE, lF, lG, lH, lI, lJ, lK, bu, lL int32
	var lM, eC, eD, aW, bv, aX, lN, eE, lO, eF, lP, lQ, bw, lR, lS, lT int32
	var bx, cy, lU, aq, lV, lW, eG, lX, cz, lY, eH, lZ, l5, l6, eI, l7 int32
	var cA, l8, eJ, by, l9, cB, cC, cD, ma, mb, mc, md, me, mf, aY, mg int32
	var mh, mi, eK, mj, bz, mk, ml, ar, mm, mn, mo, mp, mq, mr, eL, ms int32
	var mt, bA, cE, mu, mv, mw, mx, my, mz, mA, mB, eM, eN, cF, mC, mD int32
	var eO, mE, mF, mG, mH, mI, mJ, mK, eP, mL, mM, mN, eQ, mO, h, mP int32
	var eR, eS, cG, mQ, cH, mR, mS, mT, mU, mV, bB, mW, mX, mY, mZ, cI int32
	var bC, eT, eU, m0, m1, m2, m3, m4, m5, m6, eV, m7, m8, cJ, cK, bD int32
	var m9, eW, na, nb, eX, nc, nd, eY, ne, nf, ng, nh, ni, nj, bE, nk int32
	var nl, nm, eZ, nn, aZ, no, cL, e0, np, bF, bG, K, nq, e1, nr, ns int32
	var nt, nu, nv, e2, nw, nx, bH, e3, ny, nz, nA, nB, nC, nD, nE, e4 int32
	var nF, nG, cM, nH, e5, nI, nJ, e6, nK, nL, nM, nN, nO, nP, nQ, e7 int32
	var nR, nS, nT, e8, nU, ad, nV, nW, bI, nX, e9, fa, fb, fc, as, a0 int32
	var fd, fe, nY, ff, nZ, cN, n0, n1, n2, bJ, at, au, n3, fg, n4, n5 int32
	var n6, n7, n8, bK, n9, oa, ob, oc, bL, cO, cP, fh, od, oe, of, og int32
	var oh, oi, oj, fi, ok, ol, cQ, om, fj, on, oo, fk, op, oq, or, os int32
	var ot, ou, ov, bM, ow, ox, oy, fl, oz, bN, oA, oB, oC, oD, fm, bO int32
	var fn, fo, fp, fq, fr, cR, cS, cT, cU, cV, oE, oF, oG, L, N, O int32
	var P, Q, R, S, T, U, oH, fs, ft, cW, fu, fv, fw, fx, fy, fz int32
	var oI, oJ, oK, oL, v, w, x, y, z, A, B, C, D, E, F, oM int32
	var oN, oO, oP, oQ, oR, t, oS, oT, oU int32
	var fA, fB, fC int64
	_, _ = oB, oF
	d = 0
	fD = m.G1
	if fD == 2 {
		goto A
	}
	a1 = l0
	av = l1
	ae = l2
	af = l3
	a2 = l4
	cX = d
	cY = d
	i = d
	k = d
	e = d
	f = d
	g = d
B:
	fU = m.G1
	if fU == 2 {
		goto C
	}
	u = d
D:
	f1 = m.G1
	if f1 == 0 {
		goto E
	}
	G = cX
	aw = cY
F:
	f2 = m.G1
	c1 = 0
	if base.B2i32(f2 == c1)|base.B2i32(u == c1) != 0 {
		goto G
	}
	r = a2
H:
	lj = m.G1
	if lj != 0 {
		goto I
	}
	bq = base.B2i32(ae == 2)
J:
	lk = m.G1
	if lk == 0 {
		goto K
	}
	c = bq
	cw = av
	aT = af
L:
	lm = m.G1
	if aT != 0 {
		goto M
	}
	ex = 1
N:
	if ex != 0 {
		goto O
	}
	s = aT
P:
	lr = m.G1
	if lr == 0 {
		goto Q
	}
	bs = cw
R:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(u == 2) != 0 {
		goto S
	}
	bz = bs
T:
	mk = m.G1
	if mk == 0 {
		goto U
	}
	ar = bz
V:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(u == 3) != 0 {
		goto W
	}
	h = G
X:
	mP = m.G1
	if mP == 0 {
		goto Y
	}
	cG = ar
Z:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(u == 4) != 0 {
		goto aa
	}
	aZ = cG
ab:
	no = m.G1
	if no == 0 {
		goto ac
	}
	bF = aZ
	bG = s
	K = k
ad:
	nq = m.G1
	if base.B2i32(nq == 0)|base.B2i32(u == 5) != 0 {
		goto ae
	}
	ad = i
af:
	nV = m.G1
	if nV == 0 {
		goto ag
	}
	bI = bF
ah:
	nX = m.G1
	if nX == 0 {
		goto ai
	}
	fa = bG
	fb = e
aj:
	fc = bI
	as = fa
	a0 = fb
	fd = f
	fe = g
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nY = m.G1
	if nY == 0 {
		goto al
	}
	bJ = fc
	at = fd
	au = fe
am:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(u == 6) != 0 {
		goto an
	}
	bN = bJ
ao:
	oA = m.G1
	if base.B2i32(oA == 0)|base.B2i32(u == 7) != 0 {
		goto ap
	}
aq:
	oD = m.G1
	if oD == 0 {
		goto ar
	}
	fp = bN
	fq = as
	fr = a0
as:
	cR = fp
	cS = fq
	cT = fr
	cU = at
	cV = au
at:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(u == 8) != 0 {
		goto au
	}
av:
	L = c
	N = cR
	O = cS
	P = h
	Q = ad
	R = K
	S = cT
	T = cU
	U = cV
b:
	oH = m.G1
	if oH == 0 {
		goto aw
	}
	fs = L
	ft = N
	cW = O
	fu = P
	fv = Q
	fw = R
	fx = S
	fy = T
	fz = U
ax:
	oI = m.G1
	if oI == 0 {
		goto ay
	}
az:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(u == 9) != 0 {
		goto aA
	}
aB:
	oL = m.G1
	if oL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 48
	fH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(n)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(n)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(n)+40))
	fS = *(*int32)(unsafe.Add(a, uint32(n)+44))
	fT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = fI
	av = fT
	ae = fJ
	af = fK
	a2 = fL
	cX = fM
	cY = fN
	i = fP
	k = fO
	e = fQ
	f = fR
	g = fS
	goto B
a:
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = F
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ + 4
	oR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+44)) = E
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 48
	m.StepsLeft = b
	return 0
C:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	u = f0
	goto D
E:
	cZ = m.G0
	c0 = cZ - 16
	m.G0 = c0
	G = cZ
	aw = c0
	goto F
G:
	f3 = m.G1
	if f3 == 2 {
		goto aD
	}
	bP = av
	l = a1
	ah = ae
	bQ = af
	c2 = d
	V = a2
aE:
	ge = m.G1
	if ge == 2 {
		goto aF
	}
	ai = d
aG:
	gl = m.G1
	if gl == 0 {
		goto aH
	}
	bS = bP
	a3 = bQ
	a4 = c2
aI:
	gn = m.G1
	if gn == 0 {
		goto aJ
	}
	a5 = bS
aK:
	gp = m.G1
	c6 = 0
	if base.B2i32(gp == c6)|base.B2i32(ai == c6) != 0 {
		goto aL
	}
	a7 = ah
aM:
	gT = m.G1
	if gT == 0 {
		goto aN
	}
	a8 = a5
aO:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(ai == 1) != 0 {
		goto aP
	}
	dl = a7
aQ:
	dm = a8
	bY = dl
aR:
	hF = m.G1
	if hF == 0 {
		goto aS
	}
	aj = dm
	ak = bY
	bZ = a3
aT:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(ai == 2) != 0 {
		goto aU
	}
	X = bZ
aV:
	ii = m.G1
	if ii == 0 {
		goto aW
	}
aX:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(ai == 3) != 0 {
		goto aY
	}
aZ:
	kZ = m.G1
	if kZ == 0 {
		goto a0
	}
	cv = aj
	et = V
a1:
	k3 = m.G1
	if cv != 0 {
		goto a2
	}
	eu = 1
a3:
	if eu != 0 {
		goto l
	}
a4:
	k8 = m.G1
	if k8 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	li = m.G1
	if li == 1 {
		v = a1
		w = av
		x = af
		y = a2
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 0
		goto a
	}
	r = ev
	goto H
aD:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bP = gc
	l = f8
	ah = gd
	bQ = f9
	c2 = gb
	V = ga
	goto aE
c:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = aS
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = l
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = a4
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 24
	ev = 0
	goto m
aF:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ai = gk
	goto aG
aH:
	gm = m.G0
	c3 = 16
	bR = gm - c3
	m.G0 = bR
	*(*int32)(unsafe.Add(a, uint32(l+44))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+c3))) = bQ
	c4 = l + 12
	*(*int32)(unsafe.Add(a, uint32(c4))) = bP
	*(*int64)(unsafe.Add(a, uint32(l+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ah
	bS = base.B2i32(ah != 2)
	a3 = c4
	a4 = bR
	goto aI
aJ:
	if bS != 0 {
		a5 = l + 152
		goto aK
	}
	c5 = l + 152
	*(*int32)(unsafe.Add(a, uint32(c5))) = 2
	dm = c5
	bY = 16963913
	goto aR
aL:
	gq = m.G1
	if gq == 2 {
		goto a6
	}
	a6 = ah
a7:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto a8
	}
	c7 = 0
a9:
	if base.B2i32(gx == 0)|base.B2i32(c7 == 0) != 0 {
		goto ba
	}
	c8 = a6
bb:
	gH = m.G1
	if gH == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		aO = a5
		aP = ah
		aQ = a3
		aR = V
		aS = 0
		goto c
	}
	a7 = da
	goto aM
a6:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	a6 = gw
	goto a7
bd:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	c9 = 4
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + c9
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = a6
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + c9
	da = 0
	goto n
a8:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	c7 = gE
	goto a9
ba:
	m.StepsLeft = b - 1
	gF = Fn7416(m, a6)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bd
	}
	c8 = gF
	goto bb
bc:
	da = c8
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7
	a8 = a4 + 12
	goto aO
aP:
	a9 = 0
	gV = m.G1
	if gV == 2 {
		goto be
	}
	ax = a8
	db = a9
	dc = a9
bf:
	g3 = m.G1
	if g3 == 2 {
		goto bg
	}
	ay = a9
bh:
	ha = m.G1
	if ha == 0 {
		goto bi
	}
	W = db
	df = a9
	az = dc
bj:
	hc = m.G1
	if hc == 0 {
		goto bk
	}
bl:
	he = m.G1
	dg = 0
	if base.B2i32(he == dg)|base.B2i32(ay == dg) != 0 {
		goto bm
	}
	bU = W
bn:
	hh = m.G1
	if hh == 0 {
		goto bo
	}
bp:
	ba = bU
bq:
	hi = m.G1
	if hi != 0 {
		goto br
	}
	aA = az + 12
bs:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(ay == 1) != 0 {
		goto bt
	}
	bb = ba
bu:
	hm = m.G1
	if hm == 0 {
		goto bv
	}
	bc = bb
bw:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(ay == 2) != 0 {
		goto bx
	}
by:
	hq = m.G1
	if hq == 0 {
		goto bz
	}
	bV = bc
bA:
	hr = m.G1
	if hr == 0 {
		goto bB
	}
	bW = bV
bC:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(ay == 3) != 0 {
		goto bD
	}
bE:
	hu = m.G1
	if hu == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dk = 1
	hE = m.G1
	if hE == dk {
		aO = a8
		aP = a7
		aQ = a3
		aR = V
		aS = dk
		goto c
	}
	dl = dj
	goto aQ
be:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 12
	gZ = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ax = g0
	db = g1
	dc = g2
	goto bf
e:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = bf
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bd
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = az
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 12
	dj = 0
	goto o
bg:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ay = g9
	goto bh
bi:
	hb = m.G0
	dd = hb - 16
	m.G0 = dd
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	W = de
	df = base.B2i32(de == 0)
	az = dd
	goto bj
bk:
	if df != 0 {
		goto p
	}
	if W&3 != 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(W)))
	if hd&31 == 5 {
		ba = W
		goto bq
	}
p:
	goto bl
bm:
	m.StepsLeft = b - 1
	hf = Fn5985(m, W, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		bd = ax
		be = W
		bf = 0
		goto e
	}
	bU = hf
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	goto bp
br:
	aA = ax
	goto bs
bt:
	m.StepsLeft = b - 1
	hk = Fn7504(m, ba, aA)
	a = m.M
	b = m.StepsLeft
	dh = 1
	hl = m.G1
	if hl == dh {
		bd = aA
		be = ba
		bf = dh
		goto e
	}
	bb = hk
	goto bu
bv:
	if bb != 0 {
		bV = bb
		goto bA
	}
	di = *(*int32)(unsafe.Add(a, _consts[29]))
	hn = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if hn != 0 {
		bW = di
		goto bC
	}
	bc = di
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn3887(m, bc, 16866665, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		bd = aA
		be = bc
		bf = 2
		goto e
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	m.G0 = az + 16
	dj = bV
	goto o
bD:
	m.StepsLeft = b - 1
	Fn3887(m, bW, 16831350, 0)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		bd = aA
		be = bW
		bf = 3
		goto e
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dn = V - 1
	*(*int32)(unsafe.Add(a, uint32(l+144))) = dn
	*(*int32)(unsafe.Add(a, uint32(l+148))) = bY
	do = l + 128
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	aj = l + 204
	ak = do
	bZ = dn
	goto aT
aU:
	b0 = 0
	hH = m.G1
	if hH == 2 {
		goto bG
	}
	b1 = b0
	bg = b0
bH:
	hO = m.G1
	if hO == 2 {
		goto bI
	}
	bh = b0
bJ:
	hV = m.G1
	dq = 0
	if base.B2i32(hV == dq)|base.B2i32(bh == dq) != 0 {
		goto bK
	}
	o = b1
bL:
	hY = m.G1
	if hY == 0 {
		goto bM
	}
bN:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(bh == 1) != 0 {
		goto bO
	}
	bi = bg
bP:
	h2 = m.G1
	if h2 == 0 {
		goto bQ
	}
bR:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(bh == 2) != 0 {
		goto bS
	}
	b2 = bi
bT:
	h6 = m.G1
	if h6 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ih = m.G1
	if ih == 1 {
		aO = aj
		aP = ak
		aQ = bZ
		aR = V
		aS = 2
		goto c
	}
	X = dv
	goto aV
bG:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 8
	hL = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(dp)))
	hN = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	b1 = hM
	bg = hN
	goto bH
g:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = b5
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(du))) = b3
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = b4
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 8
	dv = 0
	goto q
bI:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	bh = hU
	goto bJ
bK:
	m.StepsLeft = b - 1
	hW = Fn4485(m, 420)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		b3 = b1
		b4 = bg
		b5 = 0
		goto g
	}
	o = hW
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 1649267441664
	goto bN
bO:
	m.StepsLeft = b - 1
	h0 = Fn4485(m, 64)
	a = m.M
	b = m.StepsLeft
	dr = 1
	h1 = m.G1
	if h1 == dr {
		b3 = o
		b4 = bg
		b5 = dr
		goto g
	}
	bi = h0
	goto bP
bQ:
	ds = o + 16
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	goto bR
bS:
	dt = 1
	m.StepsLeft = b - 1
	h4 = Fn4369(m, dt, 32)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == dt {
		b3 = o
		b4 = bi
		b5 = 2
		goto g
	}
	b2 = h4
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b2))) = o
	dv = b2
	goto q
aW:
	*(*int32)(unsafe.Add(a, uint32(aj))) = X
	goto aX
aY:
	ik = m.G1
	if ik == 2 {
		goto bV
	}
	dw = d
	dx = d
	dy = d
	aB = 3454
	dz = d
	dA = d
	dB = d
	dC = d
	Y = l
bW:
	iy = m.G1
	if iy == 2 {
		goto bX
	}
	al = d
bY:
	iF = m.G1
	if iF == 0 {
		goto bZ
	}
	q = dw
	b8 = dx
	aa = dy
	am = dz
	bj = dA
	ab = dB
	bk = dC
b0:
	iL = m.G1
	dO = 0
	if base.B2i32(iL == dO)|base.B2i32(al == dO) != 0 {
		goto b1
	}
	J = b8
b2:
	iO = m.G1
	if iO == 0 {
		goto b3
	}
b4:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(al == 1) != 0 {
		goto b5
	}
	an = bj
b6:
	jl = m.G1
	if jl != 0 {
		goto b7
	}
	aC = base.B2i32(an == 0)
b8:
	jm = m.G1
	if jm == 0 {
		goto b9
	}
	aD = aB
ca:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(al == 2) != 0 {
		goto cb
	}
	cg = am
cc:
	jY = m.G1
	if jY == 0 {
		goto cd
	}
	bo = aD
	ch = cg
ce:
	j0 = m.G1
	if j0 == 0 {
		goto cf
	}
	ci = J
cg:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(al == 3) != 0 {
		goto ch
	}
	cj = bo
ci:
	j4 = m.G1
	if j4 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = cj
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = j5
	ef = j6
	eg = aa
ck:
	ao = ee
	eh = cj
	ck = ch
	cl = ef
	cm = eg
cl:
	j7 = m.G1
	if j7 == 0 {
		goto cm
	}
	em = ao
	cr = eh
cn:
	kh = m.G1
	if cr != 0 {
		goto co
	}
	en = 1
cp:
	if en != 0 {
		goto cq
	}
cr:
	kO = m.G1
	if kO == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 36
	io = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(H)))
	iq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(H)+12))
	is = *(*int32)(unsafe.Add(a, uint32(H)+20))
	it = *(*int32)(unsafe.Add(a, uint32(H)+24))
	iu = *(*int32)(unsafe.Add(a, uint32(H)+28))
	iv = *(*int32)(unsafe.Add(a, uint32(H)+32))
	iw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dw = iq
	dx = ix
	dy = ir
	aB = ip
	dz = it
	dA = is
	dB = iu
	dC = iv
	Y = iw
	goto bW
r:
	kY = m.G1
	if kY == 1 {
		aO = aj
		aP = ak
		aQ = X
		aR = V
		aS = 3
		goto c
	}
	goto aZ
d:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = aN
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = aL
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 36
	goto r
bX:
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB - 4
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	al = iE
	goto bY
bZ:
	iG = m.G0
	p = iG - 80
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 2
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = Z
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = b6
	dD = Z + 72
	iH = *(*int32)(unsafe.Add(a, uint32(dD)))
	if iH == b6 {
		goto ct
	}
cu:
	dE = Z + 84
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if dF&1 != 0 {
		goto cv
	}
	dG = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = dG
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(p))) = 10
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dH
	dI = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(Z+dI)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+16)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+44)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dK+dI)))
	dN = base.B2i32(dM != iJ)
	if dN == dH {
		goto cx
	}
	b7 = b6
cy:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = b7
	q = p
	b8 = b7
	aa = Z
	am = 0
	bj = dN
	ab = dJ
	bk = dM
	goto b0
ct:
	*(*int32)(unsafe.Add(a, uint32(dD))) = p + 28
	goto cu
cv:
	iI = dF & 254
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(iI)
	dG = 1
	goto cw
cx:
	iK = *(*int32)(unsafe.Add(a, uint32(dL+48)))
	b7 = iK
	goto cy
b1:
	m.StepsLeft = b - 1
	iM = Fn4485(m, 24600)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		aG = b8
		aH = aB
		aI = am
		aJ = bj
		aK = ab
		aL = bk
		aM = Y
		aN = 0
		goto d
	}
	J = iM
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78]))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	goto b4
b5:
	iQ = m.G1
	if iQ == 2 {
		goto cz
	}
	j = J
	dQ = 0
cA:
	iX = m.G0
	iY = m.G1
	if iY != 0 {
		goto cB
	}
	b9 = iX
cC:
	iZ = m.G1
	i0 = m.G1
	if i0 == 2 {
		goto cD
	}
	dR = 0
cE:
	if base.B2i32(iZ == 0)|base.B2i32(dR == 0) != 0 {
		goto cF
	}
	dT = j
cG:
	ja = m.G1
	if ja == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dW = 1
	jk = m.G1
	if jk == dW {
		aG = J
		aH = aB
		aI = am
		aJ = bj
		aK = ab
		aL = bk
		aM = Y
		aN = dW
		goto d
	}
	an = dV
	goto b6
cI:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = 0
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = j
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = b9
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 8
	dV = 0
	goto s
cz:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 8
	iU = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(dP)))
	iW = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	j = iV
	dQ = iW
	goto cA
cB:
	b9 = dQ
	goto cC
cD:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	dR = i6
	goto cE
cF:
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	switch i7 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	case 3:
		goto cL
	}
	m.StepsLeft = b - 1
	Fn9640(m, 16979434, 16906837, 108, 16850633)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i9 = m.G1
	if i9 == 1 {
		goto cI
	}
	dT = ca
	goto cG
cJ:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = j
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 24584
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 8
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[82])) = j
	m.StepsLeft = b - 1
	Fn9765(m, j)
	a = m.M
	b = m.StepsLeft
	ca = -1
	goto h
cL:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	ca = i8
	goto h
cK:
	m.StepsLeft = b - 1
	Fn9766(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = 2
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = dS
	ca = dS
	goto h
cH:
	m.G0 = b9
	dV = dT
	goto s
b7:
	aC = bk
	goto b8
b9:
	if aC != 0 {
		bo = aB
		ch = am
		goto ce
	}
	jn = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aD = jn
	goto ca
cb:
	aE = 0
	jp = m.G1
	if jp == 2 {
		goto cM
	}
	bm = aD
	dX = aE
	dY = aE
	dZ = aE
cN:
	jy = m.G1
	if jy == 2 {
		goto cO
	}
	d0 = aE
cP:
	jF = m.G1
	jG = m.G1
	if jG != 0 {
		goto cQ
	}
	d1 = 12
	d2 = *(*int32)(unsafe.Add(a, uint32(bm+d1)))
	d3 = 16
	d4 = d2 + d3
	jH = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+d3)))
	jI = *(*int32)(unsafe.Add(a, uint32(d7+44)))
	jJ = *(*int32)(unsafe.Add(a, uint32(d6+d1)))
	if jI == jJ {
		goto cR
	}
	cb = d5
cS:
	d8 = *(*int32)(unsafe.Add(a, uint32(d2+20)))
	cc = jH
	cd = d8
	ce = cb
	d9 = base.B2i32(cb == d8)
cT:
	if d9 != 0 {
		goto cU
	}
	ea = 1
cV:
	cf = 0
	jL = m.G1
	if base.B2i32(jL == cf)|base.B2i32(d0 == cf) != 0 {
		goto cW
	}
	eb = cf
cX:
	if eb != 0 {
		goto cY
	}
cZ:
	jN = m.G1
	if jN == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jX = m.G1
	if jX == 1 {
		aG = J
		aH = aD
		aI = am
		aJ = an
		aK = ab
		aL = aC
		aM = Y
		aN = 2
		goto d
	}
	cg = ec
	goto cc
cM:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 16
	jt = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(bl)))
	jv = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = ju
	dX = jx
	dY = jv
	dZ = jw
	goto cN
c1:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = 0
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cc
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	ec = 0
	goto t
cO:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = jE
	goto cP
cQ:
	cc = dX
	cd = dY
	ce = dZ
	d9 = aE
	goto cT
cR:
	jK = *(*int32)(unsafe.Add(a, uint32(d7+48)))
	cb = jK
	goto cS
cU:
	ea = jF
	goto cV
cW:
	eb = ea
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn8982(m, cd, ce)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		goto c1
	}
	goto cZ
c0:
	ec = cc
	goto t
cd:
	jZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ao = J
	eh = aD
	ck = cg
	cl = ab
	cm = jZ
	goto cl
cf:
	ed = aa + 12
	*(*int32)(unsafe.Add(a, uint32(ed))) = q
	ci = ed
	goto cg
ch:
	m.StepsLeft = b - 1
	j2 = m.T0[bo].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		aG = ci
		aH = bo
		aI = ch
		aJ = an
		aK = ab
		aL = aC
		aM = Y
		aN = 3
		goto d
	}
	cj = j2
	goto ci
cj:
	ee = ci
	ef = ab
	eg = Y
	goto ck
cm:
	*(*int32)(unsafe.Add(a, uint32(cm+12))) = cl
	j8 = m.G0
	cn = j8 - 16
	m.G0 = cn
	if ao == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, _consts[83]))
	if j9 != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn9752(m, ao)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = cn + 16
	ke = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if ke != 0 {
		goto c3
	}
c4:
	cq = aa + 72
	kg = *(*int32)(unsafe.Add(a, uint32(cq)))
	if kg == q+28 {
		goto c5
	}
c6:
	em = cq
	cr = base.B2i32(an == 0)
	goto cn
c2:
	ei = *(*int32)(unsafe.Add(a, _consts[76]))
	if ei == 0 {
		goto c7
	}
	aF = ei
c8:
	if aF == 0 {
		bp = aF
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, _consts[84]))
	if kb != 0 {
		bp = aF
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	m.StepsLeft = b - 1
	Fn4431(m, kc, ao)
	a = m.M
	b = m.StepsLeft
	goto i
f:
	m.StepsLeft = b - 1
	kd = Fn4342(m, bp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4431(m, kd, ao)
	a = m.M
	b = m.StepsLeft
	goto i
c7:
	co = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = co
	cp = 0
	if co == cp {
		bp = cp
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(co+28)))
	if ej == 0 {
		bp = cp
		goto f
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	aF = ka
	goto c8
c3:
	ek = aa + 84
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el&1 != 0 {
		goto c9
	}
da:
	goto c4
c9:
	kf = el & 254
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(kf)
	goto da
c5:
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	goto c6
co:
	en = kh
	goto cp
cq:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(al == 4) != 0 {
		goto db
	}
dc:
	kN = m.G1
	if kN == 0 {
		goto dd
	}
	goto cr
db:
	kj = m.G1
	if kj == 2 {
		goto de
	}
	cs = aa
df:
	kq = m.G1
	if kq == 2 {
		goto dg
	}
	eo = 0
dh:
	kx = m.G1
	if kx == 0 {
		goto di
	}
	ct = cs
dj:
	kz = m.G1
	eq = 0
	if base.B2i32(kz == eq)|base.B2i32(eo == eq) != 0 {
		goto dk
	}
dl:
	kB = m.G1
	if kB == 0 {
		goto dm
	}
dn:
	kM = m.G1
	if kM == 1 {
		aG = em
		aH = cr
		aI = ck
		aJ = an
		aK = cl
		aL = aC
		aM = cm
		aN = 4
		goto d
	}
	goto dc
de:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	cs = kp
	goto df
do:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	er = 4
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + er
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = ct
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + er
	goto dn
dg:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	eo = kw
	goto dh
di:
	ep = *(*int32)(unsafe.Add(a, uint32(cs+12)))
	*(*int32)(unsafe.Add(a, uint32(ep+16))) = ck
	ky = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	ct = ky
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn9548(m, ct)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto do
	}
	goto dl
dm:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.G0 = q + 80
	goto r
a0:
	fA = 1
	fB = *(*int64)(unsafe.Add(a, uint32(l+248)))
	if uint64(fB) <= uint64(fA) {
		goto dp
	}
	fC = fB
dq:
	cu = X + 20
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	k1 = k0 | 16
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(k1)
	*(*int64)(unsafe.Add(a, uint32(X+24))) = fC
	es = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	k2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cv = base.B2i32(k2 == es)
	et = cu
	goto a1
dp:
	fC = fA
	goto dq
a2:
	eu = k3
	goto a3
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(ai == 4) != 0 {
		goto dr
	}
ds:
	k6 = m.G1
	if k6 == 0 {
		goto dt
	}
du:
	goto a4
dr:
	m.StepsLeft = b - 1
	Fn6107(m, l)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == 1 {
		aO = cv
		aP = ak
		aQ = X
		aR = et
		aS = 4
		goto c
	}
	goto ds
dt:
	k7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if k7 != 0 {
		goto l
	}
	goto du
a5:
	m.G0 = a4 + 16
	ev = X
	goto m
I:
	bq = a1
	goto J
K:
	if bq != 0 {
		L = bq
		N = av
		O = af
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ew = base.B2i32(br == 0)
	if br == 0 {
		L = br
		N = ew
		O = af
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, _consts[85]))
	c = br
	cw = ew
	aT = ll
	goto L
M:
	ex = lm
	goto N
O:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(u == 1) != 0 {
		goto dv
	}
	cx = aT
dw:
	lq = m.G1
	if lq == 0 {
		goto dx
	}
dy:
	s = cx
	goto P
dv:
	m.StepsLeft = b - 1
	lo = Fn7829(m, 16910732, 14)
	a = m.M
	b = m.StepsLeft
	ey = 1
	lp = m.G1
	if lp == ey {
		v = c
		w = cw
		x = aT
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = ey
		goto a
	}
	cx = lo
	goto dw
dx:
	*(*int32)(unsafe.Add(a, _consts[85])) = cx
	goto dy
Q:
	ls = *(*int32)(unsafe.Add(a, _consts[86]))
	bs = ls
	goto R
S:
	bt = 0
	lu = m.G1
	if lu == 2 {
		goto dz
	}
	ac = bs
	aV = s
	ez = bt
	eA = bt
	eB = bt
dA:
	lE = m.G1
	if lE == 2 {
		goto dB
	}
	bu = bt
dC:
	lL = m.G1
	if lL == 0 {
		goto dD
	}
	aW = ez
	bv = eA
	aX = eB
dE:
	lN = m.G1
	if bv != 0 {
		goto dF
	}
	eE = 1
dG:
	if eE == 0 {
		by = aW
		goto j
	}
	lO = m.G1
	eF = 0
	if base.B2i32(lO == eF)|base.B2i32(bu == eF) != 0 {
		goto dH
	}
	bw = bv
dI:
	lR = m.G1
	if lR == 0 {
		goto dJ
	}
	bx = aW
	cy = bw
dK:
	lU = m.G1
	if lU == 0 {
		goto dL
	}
	aq = bx
dM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(bu == 1) != 0 {
		goto dN
	}
	cz = cy
dO:
	lY = m.G1
	if cz != 0 {
		goto dP
	}
	eH = 1
dQ:
	if eH == 0 {
		cA = aq
		goto u
	}
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(bu == 2) != 0 {
		goto dR
	}
	eI = ac
dS:
	l7 = m.G1
	if eI|l7 == 0 {
		by = aq
		goto j
	}
	cA = aq
u:
	l8 = m.G1
	if l8 != 0 {
		goto dT
	}
	eJ = 6
dU:
	by = eJ
j:
	l9 = m.G1
	if l9 == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mj = m.G1
	if mj == 1 {
		v = c
		w = bs
		x = s
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 2
		goto a
	}
	bz = eK
	goto T
dz:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 20
	ly = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(aU)))
	lA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	lD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ac = lz
	aV = lD
	ez = lA
	eA = lB
	eB = lC
	goto dA
k:
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = cD
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 4
	mf = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = aX
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi + 20
	eK = 0
	goto v
dB:
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH - 4
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	bu = lK
	goto dC
dD:
	lM = m.G0
	eC = lM - 16
	m.G0 = eC
	eD = 0
	aW = eD
	bv = base.B2i32(ac == eD)
	aX = eC
	goto dE
dF:
	eE = lN
	goto dG
dH:
	m.StepsLeft = b - 1
	lP = Fn8439(m, ac, aV, aX)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		cB = aW
		cC = bv
		cD = 0
		goto k
	}
	bw = lP
	goto dI
dJ:
	lS = base.B2i32(bw == 0)
	if bw == 0 {
		by = aW
		goto j
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	bx = base.B2i32(lT != 10)
	cy = lS
	goto dK
dL:
	if bx != 0 {
		cA = bx
		goto u
	}
	aq = 0
	goto dM
dN:
	m.StepsLeft = b - 1
	lW = Fn8420(m, ac, aV, 0)
	a = m.M
	b = m.StepsLeft
	eG = 1
	lX = m.G1
	if lX == eG {
		cB = aq
		cC = cy
		cD = eG
		goto k
	}
	cz = lW
	goto dO
dP:
	eH = lY
	goto dQ
dR:
	m.StepsLeft = b - 1
	l5 = Fn8418(m, ac, aV)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		cB = aq
		cC = cz
		cD = 2
		goto k
	}
	eI = l5
	goto dS
dT:
	eJ = cA
	goto dU
dV:
	m.G0 = aX + 16
	eK = by
	goto v
U:
	if bz == 0 {
		L = c
		N = bz
		O = s
		P = G
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	ml = *(*int32)(unsafe.Add(a, _consts[86]))
	ar = ml
	goto V
W:
	mn = m.G1
	if mn == 2 {
		goto dW
	}
	bA = ar
	cE = s
dX:
	mu = m.G1
	mv = m.G1
	if mv == 2 {
		goto dY
	}
	eM = 0
dZ:
	if base.B2i32(mu == 0)|base.B2i32(eM == 0) != 0 {
		goto d0
	}
	eO = bA
d1:
	mE = m.G1
	if mE == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mO = m.G1
	if mO == 1 {
		v = c
		w = ar
		x = s
		y = r
		z = G
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 3
		goto a
	}
	h = eQ
	goto X
dW:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 8
	mr = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mr)))
	ms = *(*int32)(unsafe.Add(a, uint32(eL)))
	mt = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bA = ms
	cE = mt
	goto dX
d3:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = cF
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = bA
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = cE
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 8
	eQ = 0
	goto w
dY:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 4
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	eM = mB
	goto dZ
d0:
	eN = 1
	cF = 0
	m.StepsLeft = b - 1
	mC = Fn8429(m, bA, cE, eN, cF, cF)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == eN {
		goto d3
	}
	eO = mC
	goto d1
d2:
	eQ = eO
	goto w
Y:
	if h == 0 {
		L = c
		N = ar
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	if h&3 != 0 {
		L = c
		N = ar
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(h)))
	eS = base.B2i32(eR&31 != 8)
	if eR&31 != 8 {
		L = c
		N = eS
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	cG = eS
	goto Z
aa:
	cH = 0
	mR = m.G1
	if mR == 2 {
		goto d4
	}
	cI = h
	bC = ae
	eT = cH
	eU = cH
d5:
	m0 = m.G1
	if m0 == 2 {
		goto d6
	}
	eV = cH
d7:
	m7 = m.G1
	if m7 == 0 {
		goto d8
	}
	cK = eT
	bD = eU
d9:
	m9 = m.G1
	eW = 0
	if base.B2i32(m9 == eW)|base.B2i32(eV == eW) != 0 {
		goto ea
	}
	eX = bC
eb:
	nc = m.G1
	if nc == 0 {
		goto ec
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	nn = m.G1
	if nn == 1 {
		v = c
		w = cG
		x = s
		y = r
		z = h
		A = i
		B = k
		C = e
		D = f
		E = g
		F = 4
		goto a
	}
	aZ = eZ
	goto ab
d4:
	mS = m.G2
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mU - 16
	mV = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(mV)))
	mW = *(*int32)(unsafe.Add(a, uint32(bB)))
	mX = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	cI = mW
	bC = mX
	eT = mZ
	eU = mY
	goto d5
ed:
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = 0
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni + 4
	nj = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cI
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cK
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 16
	eZ = 0
	goto x
d6:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	eV = m6
	goto d7
d8:
	m8 = m.G0
	cJ = m8 - 16
	m.G0 = cJ
	cK = cJ + 12
	bD = cJ
	goto d9
ea:
	m.StepsLeft = b - 1
	na = Fn4651(m, cI, bC, cK)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto ed
	}
	eX = na
	goto eb
ec:
	nd = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.G0 = bD + 16
	if eX != 0 {
		goto ee
	}
	eY = 2
ef:
	eZ = eY
	goto x
ee:
	eY = nd
	goto ef
ac:
	if aZ == 2 {
		L = c
		N = aZ
		O = s
		P = h
		Q = i
		R = k
		S = e
		T = f
		U = g
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if cL != 2 {
		fs = c
		ft = aZ
		cW = cL
		fu = h
		fv = i
		fw = k
		fx = e
		fy = f
		fz = g
		goto ax
	}
	e0 = c + 8
	np = *(*int32)(unsafe.Add(a, uint32(e0)))
	bF = np
	bG = cL
	K = e0
	goto ad
ae:
	e1 = 0
	nr = m.G1
	if nr == 2 {
		goto eg
	}
	bH = bF
	e3 = e1
eh:
	ny = m.G1
	if ny == 2 {
		goto ei
	}
	e4 = e1
ej:
	nF = m.G1
	if nF == 0 {
		goto ek
	}
	cM = e3
el:
	nH = m.G1
	e5 = 0
	if base.B2i32(nH == e5)|base.B2i32(e4 == e5) != 0 {
		goto em
	}
	e6 = bH
en:
	nK = m.G1
	if nK == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	nU = m.G1
	if nU == 1 {
		v = c
		w = bF
		x = bG
		y = r
		z = h
		A = i
		B = K
		C = e
		D = f
		E = g
		F = 5
		goto a
	}
	ad = e8
	goto af
eg:
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu - 8
	nv = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = *(*int32)(unsafe.Add(a, uint32(e2)))
	nx = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	bH = nw
	e3 = nx
	goto eh
ep:
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = 0
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 4
	nQ = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bH
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = cM
	nR = m.G2
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = nT + 8
	e8 = 0
	goto y
ei:
	nz = m.G2
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = nB - 4
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	e4 = nE
	goto ej
ek:
	nG = *(*int32)(unsafe.Add(a, _consts[87]))
	cM = nG
	goto el
em:
	m.StepsLeft = b - 1
	nI = Fn2958(m, cM, bH)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		goto ep
	}
	e6 = nI
	goto en
eo:
	e8 = e6
	goto y
ag:
	nW = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = base.B2i32(nW <= 0)
	goto ah
ai:
	if bI != 0 {
		cR = bI
		cS = bG
		cT = e
		cU = f
		cV = g
		goto at
	}
	e9 = 0
	fa = e9
	fb = e9
	goto aj
al:
	ff = 4
	nZ = *(*int32)(unsafe.Add(a, uint32(c+ff)))
	cN = *(*int32)(unsafe.Add(a, uint32(as+nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	n1 = *(*int32)(unsafe.Add(a, uint32(cN+8)))
	n2 = *(*int32)(unsafe.Add(a, uint32(cN+ff)))
	bJ = n2
	at = n0
	au = n1
	goto am
an:
	fg = 0
	n4 = m.G1
	if n4 == 2 {
		goto eq
	}
	bL = at
	cO = au
	cP = bJ
	fh = fg
er:
	od = m.G1
	if od == 2 {
		goto es
	}
	fi = fg
et:
	ok = m.G1
	if ok == 0 {
		goto eu
	}
	cQ = fh
ev:
	om = m.G1
	fj = 0
	if base.B2i32(om == fj)|base.B2i32(fi == fj) != 0 {
		goto ew
	}
	fk = bL
ex:
	op = m.G1
	if op == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	oz = m.G1
	if oz == 1 {
		v = c
		w = bJ
		x = as
		y = r
		z = h
		A = ad
		B = K
		C = a0
		D = at
		E = au
		F = 6
		goto a
	}
	bN = fl
	goto ao
eq:
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 - 16
	n8 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	oa = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = n9
	cO = oa
	cP = ob
	fh = oc
	goto er
ez:
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(or))) = 0
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou + 4
	ov = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = cQ
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy + 16
	fl = 0
	goto z
es:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 4
	oh = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	fi = oj
	goto et
eu:
	ol = *(*int32)(unsafe.Add(a, _consts[27]))
	cQ = ol
	goto ev
ew:
	m.StepsLeft = b - 1
	on = Fn7417(m, cQ, bL, cO, cP)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		goto ez
	}
	fk = on
	goto ex
ey:
	fl = fk
	goto z
ap:
	m.StepsLeft = b - 1
	oB = Fn2972(m, ad, bN)
	a = m.M
	b = m.StepsLeft
	oC = m.G1
	if oC == 1 {
		v = c
		w = bN
		x = as
		y = r
		z = h
		A = ad
		B = K
		C = a0
		D = at
		E = au
		F = 7
		goto a
	}
	goto aq
ar:
	fm = as + 4
	bO = a0 + 1
	fn = *(*int32)(unsafe.Add(a, uint32(K)))
	fo = base.B2i32(bO < fn)
	if bO < fn {
		fc = fo
		as = fm
		a0 = bO
		fd = at
		fe = au
		goto ak
	}
	fp = fo
	fq = fm
	fr = bO
	goto as
au:
	m.StepsLeft = b - 1
	oF = Fn4667(m, h, ae, ad)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == 1 {
		v = c
		w = cR
		x = cS
		y = r
		z = h
		A = ad
		B = K
		C = cT
		D = cU
		E = cV
		F = 8
		goto a
	}
	goto av
aw:
	m.G0 = aw + 16
	m.StepsLeft = b
	return r
ay:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cW
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3907(m, 16808608, aw)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		v = fs
		w = ft
		x = cW
		y = r
		z = fu
		A = fv
		B = fw
		C = fx
		D = fy
		E = fz
		F = 9
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fq, fr, fs, ft, fu, B, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var w, y, d, c2, c3, al, bR, c4, q, fE, fF, fG, fH, fI, fJ, fK int32
	var e, fL, fM, c5, fN, c6, c7, bS, am, t, fO, c8, bT, fP, c9, fQ int32
	var fR, an, fS, da, db, fT, fU, bU, u, fV, fW, dc, fX, z, fY, aP int32
	var fZ, dd, bV, f0, de, aQ, ao, ab, f1, f2, f3, f4, df, ap, f5, dg int32
	var dh, f6, aq, bW, f7, aR, di, f8, aS, bX, bY, f9, dj, aT, ga, gb int32
	var gc, gd, ge, aU, gf, gg, gh, gi, bZ, dk, dl, dm, gj, gk, gl, gm int32
	var gn, gp, gq, dn, gr, gs, b0, ar, gt, P, gu, gv, gw, gx, gy, gz int32
	var do, gA, gB, b1, gC, dp, gD, b2, gE, aV, b3, b4, b5, gF, dq, dr int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, aW, gO, gP, gQ, gR, gS, as, aX int32
	var aY, aZ, gT, ds, gU, gV, ac, b6, b7, b8, gW, gX, dt, du, dv, dw int32
	var at, D, E, ad, gY, a0, gZ, dx, dy, g0, b9, g1, g2, g3, dz, F int32
	var A, a1, g4, g5, g6, ca, g7, Q, a2, g8, a3, g9, ha, hb, dA, au int32
	var hc, hd, cb, a4, cc, a5, cd, a6, R, G, he, hf, hg, hh, hi, hj int32
	var a7, hk, hl, hm, hn, a8, ce, cf, cg, ho, hp, hq, hr, hs, ht, hu int32
	var hv, dB, dC, dD, hw, hx, dE, hy, hz, hA, hB, hC, hD, hE, a9, hF int32
	var hG, hH, dF, hI, ch, hJ, hK, ae, hL, S, hM, hN, hO, hP, dG, hQ int32
	var hR, ci, hS, dH, hT, cj, hU, hV, dI, af, hW, hX, dJ, hY, hZ, dK int32
	var dL, ck, h0, h1, av, h2, dM, dN, dO, h3, dP, dQ, h4, cl, T, h5 int32
	var h6, h7, aw, h8, ax, h9, dR, ia, cm, dS, dT, ba, ay, bb, az, ib int32
	var dU, ic, id, ie, dV, aA, ig, dW, dX, ih, ii, cn, ij, bc, bd, ik int32
	var il, im, dY, co, be, bf, U, bg, in, dZ, d0, d1, cp, io, cq, ip int32
	var iq, ir, is, it, cr, iu, iv, iw, aB, d2, d3, ix, iy, iz, iA, iB int32
	var iC, iD, d4, iE, d5, iF, bh, bi, iG, d6, cs, iH, iI, V, iJ, ct int32
	var d7, iK, d8, d9, iL, iM, iN, iO, iP, iQ, cu, iR, iS, iT, ea, iU int32
	var cv, iV, bj, ag, c, bk, r, H, ah, iW, eb, bl, W, iX, ec, ed int32
	var ee, cw, cx, iY, iZ, i0, cy, i1, cz, p, i2, i3, i4, v, i5, ef int32
	var bm, bn, i6, eg, eh, bo, bp, i7, ei, i8, i9, ja, ej, bq, jb, ek int32
	var el, em, jc, jd, cA, je, jf, jg, en, br, bs, bt, jh, ji, jj, cB int32
	var jk, jl, eo, ep, eq, bu, aC, jm, er, jn, x, cC, jo, jp, jq, I int32
	var jr, bv, js, jt, ju, jv, jw, es, J, jx, jy, jz, ai, jA, jB, et int32
	var bw, X, bx, jC, cD, jD, eu, ev, ew, cE, jE, cF, ex, jF, jG, ey int32
	var cG, cH, ez, jH, jI, eA, cI, eB, cJ, cK, jJ, aD, Y, aE, jK, by int32
	var jL, jM, jN, eC, aj, eD, eE, jO, bz, jP, aF, jQ, jR, jS, jT, jU int32
	var K, jV, jW, jX, jY, jZ, j0, j1, j2, aG, ak, bA, cL, eF, eG, eH int32
	var eI, j3, j4, j5, j6, j7, j8, j9, eJ, ka, cM, kb, eK, eL, eM, eN int32
	var bB, eO, eP, kc, kd, eQ, eR, ke, cN, kf, eS, eT, cO, Z, cP, bC int32
	var bD, cQ, eU, kg, cR, kh, L, cS, ki, eV, kj, kk, cT, kl, km, bE int32
	var kn, ko, kp, kq, kr, ks, kt, ku, N, kv, kw, kx, bF, ky, eW, eX int32
	var bG, eY, eZ, kz, kA, e0, bH, bI, aH, aI, aJ, aK, kB, kC, kD, bJ int32
	var kE, e1, e2, kF, cU, e3, e4, bK, bL, aL, aM, kG, e5, kH, kI, kJ int32
	var e6, bM, kK, e7, e8, kL, kM, cV, kN, bN, bO, kO, kP, kQ, e9, fa int32
	var fb, fc, aN, kR, fd, fe, ff, cW, kS, cX, kT, kU, kV, kW, kX, cY int32
	var kY, kZ, k0, aO, fg, fh, k1, k2, k3, k4, k5, k6, k7, fi, k8, fj int32
	var k9, bP, bQ, la, fk, cZ, lb, lc, aa, ld, c0, fl, le, fm, fn, lf int32
	var lg, lh, li, lj, lk, c1, ll, lm, ln, fo, lo, fp, s, lp, f, g int32
	var h, i, j, k, l, n, o, lq, lr, ls, lt, lu, lv, C, lw, lx int32
	var ly int32
	O = 0
	fq = m.G1
	if fq == 2 {
		goto z
	}
	w = l0
	y = l1
	d = l2
	c2 = O
	c3 = O
	al = O
	bR = O
	c4 = O
	q = O
A:
	fE = m.G1
	if fE == 2 {
		goto B
	}
	e = O
C:
	fL = m.G1
	if fL == 0 {
		goto D
	}
	bS = c2
	am = c3
	t = c4
E:
	fO = m.G1
	if am != 0 {
		goto F
	}
	c8 = 1
G:
	bT = 0
	fP = m.G1
	if base.B2i32(fP == bT)|base.B2i32(e == bT) != 0 {
		goto H
	}
	c9 = bT
I:
	if c9 != 0 {
		goto J
	}
	an = bS
K:
	fS = m.G1
	if fS == 0 {
		goto L
	}
	u = bR
M:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
	z = am
O:
	fY = m.G1
	if fY != 0 {
		goto P
	}
	aP = base.B2i32(w <= 0)
Q:
	fZ = m.G1
	if fZ == 0 {
		goto R
	}
	aQ = w
	ao = aP
	ab = al
S:
	f1 = m.G1
	if f1|aQ == 0 {
		ap = ao >> 1
		goto T
	}
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
	df = aQ
V:
	ap = df
T:
	f5 = m.G1
	if f5 == 0 {
		goto W
	}
	aS = ap
	bX = y
	bY = ao
X:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
Z:
	gS = m.G1
	if gS == 0 {
		s = aS
		goto b
	}
	as = aS
	aX = bX
	aY = bY
	aZ = ab
h:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
ab:
	gV = m.G1
	if gV == 0 {
		goto ac
	}
	ac = as
	b6 = aX
	b7 = aY
	b8 = aZ
i:
	gW = m.G1
	if gW == 0 {
		goto ad
	}
	du = b6
	dv = z
ae:
	dw = ac
	at = du
	D = b7
	E = dv
	ad = b8
af:
	gY = m.G1
	if gY != 0 {
		goto ag
	}
	a0 = base.B2i32(D == 0)
ah:
	gZ = m.G1
	if gZ == 0 {
		goto ai
	}
	F = a0
	A = at
	a1 = D
aj:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(e == 5) != 0 {
		goto ak
	}
	ca = ad
al:
	g7 = m.G1
	if g7 == 0 {
		goto am
	}
	Q = a1
	a2 = ca
an:
	g8 = m.G1
	if g8 == 0 {
		goto ao
	}
	a3 = E
ap:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	dA = a3
ar:
	au = dA
as:
	hc = m.G1
	if hc == 0 {
		goto at
	}
	a5 = F
	cd = Q
	a6 = au
	R = a2
	G = u
au:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 7) != 0 {
		goto av
	}
	ch = a5
aw:
	hJ = m.G1
	if hJ == 0 {
		goto ax
	}
	cl = ch
	T = cd
ay:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
	aw = cl
aA:
	h8 = m.G1
	if h8 != 0 {
		goto aB
	}
	ax = base.B2i32(T < 0)
aC:
	h9 = m.G1
	if h9 == 0 {
		goto aD
	}
	ba = aw
	ay = A
	bb = T
	az = ax
aE:
	ib = m.G1
	if ba != 0 {
		goto aF
	}
	dU = 1
aG:
	if dU != 0 {
		goto aH
	}
	aA = bb
aI:
	ig = m.G1
	if ig == 0 {
		goto aJ
	}
	bc = ba
	bd = d
aK:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	dY = aA
aM:
	co = bc
	be = ay
	bf = bd
	U = dY
	bg = az
j:
	in = m.G1
	if in == 0 {
		goto aN
	}
	cp = co
aO:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(e == 11) != 0 {
		goto aP
	}
	cv = cp
aQ:
	iV = m.G1
	if iV == 0 {
		s = cv
		goto b
	}
	bj = cv
	ag = be
	c = bf
	bk = U
	r = bg
	H = R
	ah = G
d:
	iW = m.G1
	if iW == 0 {
		goto aR
	}
	bl = bj
	W = bk
aS:
	iX = m.G1
	if iX == 0 {
		goto aT
	}
	cx = bl
aU:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(e == 12) != 0 {
		goto aV
	}
	cy = W
aW:
	i1 = m.G1
	if i1 == 0 {
		goto aX
	}
aY:
	cz = cx
	p = cy
aZ:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	v = ah
a1:
	i5 = m.G1
	if i5 == 0 {
		goto a2
	}
	bm = cz
	bn = ag
a3:
	i6 = m.G1
	if i6 == 0 {
		goto a4
	}
	bo = bm
	bp = bn
a5:
	i7 = m.G1
	if bo != 0 {
		goto a6
	}
	ei = 1
a7:
	if ei != 0 {
		goto a8
	}
	bq = bp
a9:
	jb = m.G1
	if jb == 0 {
		goto ba
	}
	br = bo
	bs = bq
	bt = H
bb:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(e == 15) != 0 {
		goto bc
	}
	cB = bs
bd:
	jk = m.G1
	if jk == 0 {
		goto be
	}
	ep = br
bf:
	eq = ep
	bu = cB
	aC = bt
bg:
	jm = m.G1
	if jm == 0 {
		goto bh
	}
	x = eq
	cC = bu
bi:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 16) != 0 {
		goto bj
	}
	I = q
bk:
	jr = m.G1
	if jr != 0 {
		goto bl
	}
	bv = base.B2i32(I == 0)
bm:
	js = m.G1
	if bv|js == 0 {
		goto bn
	}
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 17) != 0 {
		goto bo
	}
	es = bv
bp:
	J = es
bq:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 18) != 0 {
		goto br
	}
	ai = aC
bs:
	jA = m.G1
	if jA == 0 {
		goto bt
	}
	bw = J
	X = r
	bx = ai
bu:
	jC = m.G1
	if jC == 0 {
		goto bv
	}
	aD = bw
	Y = bx
	aE = I
bw:
	jK = m.G1
	if jK == 0 {
		goto bx
	}
	by = X
by:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 19) != 0 {
		goto bz
	}
	eC = by
bA:
	aj = eC
bB:
	if uint32(Y) < uint32(aj) {
		goto bC
	}
	eD = aj
bD:
	if aj != 0 {
		goto bE
	}
	eE = 0
bF:
	jO = m.G1
	if jO != 0 {
		goto bG
	}
	bz = eE
bH:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(e == 20) != 0 {
		goto bI
	}
	eW = aj
bJ:
	eX = bz
	bG = eW
	eY = Y
	eZ = aE
bK:
	kz = m.G1
	if kz == 0 {
		goto bL
	}
	e0 = eX
bM:
	bH = e0
	bI = p
	aH = bG
	aI = eY
	aJ = v
	aK = eZ
bN:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 21) != 0 {
		goto bO
	}
	bJ = x
bP:
	kE = m.G1
	if kE == 0 {
		goto bQ
	}
	bK = bJ
	bL = bH
	aL = bI
	aM = aH
bR:
	kG = m.G1
	if bL != 0 {
		goto bS
	}
	e5 = 1
bT:
	if e5 != 0 {
		goto bU
	}
	bM = bK
bV:
	kK = m.G1
	if kK == 0 {
		goto bW
	}
	bN = bM
	bO = bL
bX:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 23) != 0 {
		goto bY
	}
	e9 = aM
bZ:
	fa = bN
	fb = bO
	fc = aL
	aN = e9
b0:
	kR = m.G1
	if kR == 0 {
		goto b1
	}
	cW = fa
b2:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(e == 24) != 0 {
		goto b3
	}
	fp = cW
b4:
	s = fp
b:
	lp = m.G1
	if lp == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 36
	fu = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(B)))
	fw = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(B)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(B)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(B)+24))
	fB = *(*int32)(unsafe.Add(a, uint32(B)+28))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	w = fv
	y = fD
	d = fw
	c2 = fx
	c3 = fy
	al = fz
	bR = fA
	c4 = fB
	q = fC
	goto A
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = o
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = n
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 36
	m.StepsLeft = b
	return 0
B:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	e = fK
	goto C
D:
	fM = m.G0
	c5 = fM - 16
	m.G0 = c5
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	c6 = 127
	c7 = int32(uint32(fN)>>22) & c6
	bS = c7
	am = base.B2i32(c7 != c6)
	t = c5
	goto E
F:
	c8 = fO
	goto G
H:
	c9 = c8
	goto I
J:
	m.StepsLeft = b - 1
	fQ = Fn3462(m, d)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = w
		g = y
		h = d
		i = bS
		j = am
		k = al
		l = bR
		n = q
		o = 0
		goto a
	}
	an = fQ
	goto K
L:
	da = 0
	if an < da {
		bU = da
		goto k
	}
	db = an & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[24]))
	if fT <= db {
		bU = 0
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(db<<4)+uint32(_consts[25])))
	bU = fU
k:
	u = bU
	goto M
N:
	m.StepsLeft = b - 1
	fW = Fn7491(m, d, u)
	a = m.M
	b = m.StepsLeft
	dc = 1
	fX = m.G1
	if fX == dc {
		f = w
		g = y
		h = d
		i = an
		j = am
		k = al
		l = u
		n = q
		o = dc
		goto a
	}
	z = fW
	goto O
P:
	aP = an
	goto Q
R:
	if aP != 0 {
		as = w
		aX = y
		aY = aP
		aZ = al
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = dd
	bV = base.B2i32(w == 1)
	if w == 1 {
		dw = w
		at = y
		D = dd
		E = z
		ad = bV
		goto af
	}
	f0 = base.B2i32(w != 2)
	if w != 2 {
		as = w
		aX = y
		aY = f0
		aZ = bV
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aQ = base.B2i32(de&1 == 0)
	ao = de
	ab = bV
	goto S
U:
	m.StepsLeft = b - 1
	f3 = Fn5792(m, ao)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = aQ
		g = y
		h = d
		i = ao
		j = z
		k = ab
		l = u
		n = q
		o = 2
		goto a
	}
	df = f3
	goto V
W:
	dg = 0
	dh = base.B2i32(ap < dg)
	if dh == dg {
		goto b6
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = ap + z
	f7 = base.B2i32(0 <= bW)
	if 0 <= bW {
		ac = bW
		b6 = f7
		b7 = aq
		b8 = ab
		goto i
	}
	aR = 2
	if aq == 0 {
		s = aR
		goto b
	}
	if aq&3 != 0 {
		s = aR
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	f8 = base.B2i32(di&31 != 6)
	if di&31 != 6 {
		s = aR
		goto b
	}
	aS = aR
	bX = f8
	bY = aq
	goto X
b6:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ac = ap
	b6 = dh
	b7 = f6
	b8 = ab
	goto i
Y:
	dj = 2
	aT = 0
	ga = m.G1
	if ga == dj {
		goto b7
	}
	bZ = dj
	dk = aT
	dl = aT
	dm = aT
b8:
	gj = m.G1
	if gj == 2 {
		goto b9
	}
	dn = aT
ca:
	gr = m.G1
	if gr == 0 {
		goto cb
	}
	b3 = dk
	b4 = dl
	b5 = dm
cc:
	gF = m.G1
	dq = 0
	if base.B2i32(gF == dq)|base.B2i32(dn == dq) != 0 {
		goto cd
	}
ce:
	gH = m.G1
	if gH == 0 {
		goto cf
	}
l:
	gR = m.G1
	if gR == 1 {
		f = aS
		g = bX
		h = d
		i = bY
		j = z
		k = ab
		l = u
		n = q
		o = 3
		goto a
	}
	goto Z
b7:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	gg = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bZ = gf
	dk = gg
	dl = gi
	dm = gh
	goto b8
cg:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = b4
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	goto l
b9:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	dn = gq
	goto ca
cb:
	gs = m.G0
	b0 = gs - 16
	m.G0 = b0
	ar = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ar
	gt = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	P = gt
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if gu != 0 {
		goto ci
	}
cj:
	gw = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	if gx&2147418113 == 1717960705 {
		goto ck
	}
	do = P + 28
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	gB = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(do) < uint32(gA+gB<<2) {
		P = do
		goto ch
	}
	aV = 0
e:
	b3 = aV
	b4 = ar
	b5 = b0
	goto cc
cl:
	b1 = *(*int32)(unsafe.Add(a, uint32(P+16)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gC&2 != 0 {
		aV = b1
		goto e
	}
	dp = b1
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(dp-4)))
	b2 = gD & -4
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if gE&2 == 0 {
		dp = b2
		goto cm
	}
	aV = b2
	goto e
ci:
	gv = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gv != 0 {
		goto cl
	}
	goto cj
ck:
	gy = *(*int32)(unsafe.Add(a, uint32(P+8)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy+4)))
	aV = gz
	goto e
cd:
	dr = 1
	m.StepsLeft = b - 1
	Fn8544(m, b4, b3, dr, bZ)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == dr {
		goto cg
	}
	goto ce
cf:
	m.G0 = b5 + 16
	goto l
aa:
	ds = 1
	m.StepsLeft = b - 1
	Fn8492(m, as, ds, 2)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == ds {
		f = as
		g = aX
		h = d
		i = aY
		j = z
		k = aZ
		l = u
		n = q
		o = 4
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gX = base.B2i32(ac < z)
	if ac < z {
		goto cn
	}
	dt = z
co:
	du = gX
	dv = dt
	goto ae
cn:
	dt = ac
	goto co
ag:
	a0 = dw
	goto ah
ai:
	if a0 != 0 {
		bj = a0
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	dx = D & 3
	if dx != 0 {
		bj = dx
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	g0 = base.B2i32(dy&31 != 6)
	if dy&31 != 6 {
		bj = g0
		ag = at
		c = d
		bk = D
		r = E
		H = ad
		ah = u
		goto d
	}
	b9 = d + 16
	g1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g2&32 != 0 {
		goto cp
	}
	dz = b9
cq:
	F = dz
	A = b9
	a1 = g1
	goto aj
cp:
	g3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	dz = g3
	goto cq
ak:
	m.StepsLeft = b - 1
	g5 = Fn7492(m, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		f = F
		g = A
		h = d
		i = a1
		j = E
		k = ad
		l = u
		n = q
		o = 5
		goto a
	}
	ca = g5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = E
	Q = F + a1
	a2 = base.B2i32(ca == 0)
	goto an
ao:
	if a2 == 0 {
		au = F + E
		goto as
	}
	a3 = t + 8
	goto ap
aq:
	m.StepsLeft = b - 1
	ha = Fn7509(m, F, Q, a3, u)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		f = F
		g = A
		h = d
		i = Q
		j = a3
		k = a2
		l = u
		n = q
		o = 6
		goto a
	}
	dA = ha
	goto ar
at:
	hd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(Q) < uint32(au) {
		goto cr
	}
	cb = au
cs:
	if au != 0 {
		goto ct
	}
	a4 = 0
cu:
	if a4 != 0 {
		goto cv
	}
	cc = Q
cw:
	a5 = cc - F
	cd = cc
	a6 = a4
	R = cb
	G = hd
	goto au
cr:
	cb = Q
	goto cs
ct:
	a4 = cb
	goto cu
cv:
	cc = a4
	goto cw
av:
	hf = m.G1
	if hf == 2 {
		goto cx
	}
	a8 = G
	ce = d
	cf = a5
	cg = 1
cy:
	ho = m.G1
	hp = m.G1
	if hp == 2 {
		goto cz
	}
	dB = 0
cA:
	if base.B2i32(ho == 0)|base.B2i32(dB == 0) != 0 {
		goto cB
	}
	dE = a8
cC:
	hy = m.G1
	if hy == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hI = m.G1
	if hI == 1 {
		f = a5
		g = A
		h = d
		i = cd
		j = a6
		k = R
		l = G
		n = q
		o = 7
		goto a
	}
	ch = dF
	goto aw
cx:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 16
	hj = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(a7)))
	hl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = hk
	ce = hl
	cf = hm
	cg = hn
	goto cy
cE:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = dD
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = cg
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 16
	dF = 0
	goto m
cz:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dB = hv
	goto cA
cB:
	dC = 1
	dD = 0
	m.StepsLeft = b - 1
	hw = Fn6847(m, a8, ce, cf, cg, dC, dD)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == dC {
		goto cE
	}
	dE = hw
	goto cC
cD:
	dF = dE
	goto m
ax:
	if ch < 0 {
		goto cF
	}
	hK = m.G0
	ae = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(hK-16)+12)) = ae
	hL = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	S = hL
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(S)))
	if hM != 0 {
		goto cH
	}
cI:
	hO = *(*int32)(unsafe.Add(a, uint32(S+16)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if hP&2147418113 == 1717960705 {
		goto cJ
	}
	dG = S + 28
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	hR = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(dG) < uint32(hQ+hR<<2) {
		S = dG
		goto cG
	}
f:
	dK = ae + 68
cK:
	dL = 2
	ck = *(*int32)(unsafe.Add(a, uint32(dK)))
	if ck == 0 {
		av = dL
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if h0&126976 != 8192 {
		av = dL
		goto n
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	av = h1
n:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	dM = 0
	dN = base.B2i32(h2&32 == dM)
	if dN == dM {
		goto cL
	}
	dP = dN
	dQ = av + 36
cM:
	h4 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	cl = dP
	T = h4
	goto ay
cF:
	s = 2
	goto b
o:
	dK = af - 8
	goto cK
g:
	hW = *(*int32)(unsafe.Add(a, uint32(ae - -64)))
	if hW == af {
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(af)))
	dJ = 5
	if hX&dJ != dJ {
		goto o
	}
	hY = *(*int32)(unsafe.Add(a, uint32(af+4)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+1)))
	if hZ&1 == 0 {
		goto o
	}
	goto f
cJ:
	hV = *(*int32)(unsafe.Add(a, uint32(S+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(hV+4)))
	if dI == 0 {
		goto f
	}
	af = dI
	goto g
cN:
	ci = *(*int32)(unsafe.Add(a, uint32(S+16)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if hS&2 != 0 {
		af = ci
		goto g
	}
	dH = ci
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dH-4)))
	cj = hT & -4
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if hU&2 == 0 {
		dH = cj
		goto cO
	}
	af = cj
	goto g
cH:
	hN = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if hN != 0 {
		goto cN
	}
	goto cI
cL:
	dO = av + 44
	h3 = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = dO
	dQ = h3
	goto cM
az:
	m.StepsLeft = b - 1
	h6 = Fn7492(m, d)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		f = cl
		g = A
		h = d
		i = T
		j = a6
		k = R
		l = G
		n = q
		o = 8
		goto a
	}
	aw = h6
	goto aA
aB:
	ax = a6
	goto aC
aD:
	if ax != 0 {
		co = aw
		be = A
		bf = d
		U = T
		bg = ax
		goto j
	}
	if aw != 0 {
		co = aw
		be = A
		bf = d
		U = T
		bg = ax
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if dR&8192 != 0 {
		goto cP
	}
	cm = A
cQ:
	dS = 127
	dT = int32(uint32(dR)>>22) & dS
	ba = base.B2i32(dT != dS)
	ay = cm
	bb = dT
	az = cm + T
	goto aE
cP:
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = ia
	goto cQ
aF:
	dU = ib
	goto aG
aH:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(e == 9) != 0 {
		goto cR
	}
	dV = bb
cS:
	aA = dV
	goto aI
cR:
	m.StepsLeft = b - 1
	id = Fn3462(m, d)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		f = ba
		g = ay
		h = d
		i = bb
		j = az
		k = R
		l = G
		n = q
		o = 9
		goto a
	}
	dV = id
	goto cS
aJ:
	dW = 0
	if aA < dW {
		cn = dW
		goto p
	}
	dX = aA & 16777215
	ih = *(*int32)(unsafe.Add(a, _consts[24]))
	if ih <= dX {
		cn = 0
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dX<<4)+uint32(_consts[25])))
	cn = ii
p:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = cn
	bd = ij & 3145728
	goto aK
aL:
	m.StepsLeft = b - 1
	il = Fn7490(m, ay, az, bc, bd)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		f = bc
		g = ay
		h = bd
		i = aA
		j = az
		k = R
		l = G
		n = q
		o = 10
		goto a
	}
	dY = il
	goto aM
aN:
	dZ = 0
	d0 = base.B2i32(U+1073741824 < dZ)
	if d0 != dZ {
		cp = d0
		goto aO
	}
	d1 = 1
	s = U<<(uint(d1)%32) | d1
	goto b
aP:
	cq = 0
	ip = m.G1
	if ip == 2 {
		goto cT
	}
	aB = U
	d2 = cq
	d3 = cq
cU:
	ix = m.G1
	if ix == 2 {
		goto cV
	}
	d4 = cq
cW:
	iE = m.G1
	if iE == 0 {
		goto cX
	}
	bh = d2
	bi = d3
cY:
	iG = m.G1
	d6 = 0
	if base.B2i32(iG == d6)|base.B2i32(d4 == d6) != 0 {
		goto cZ
	}
	V = bh
c0:
	iJ = m.G1
	if iJ == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iU = m.G1
	if iU == 1 {
		f = cp
		g = be
		h = bf
		i = U
		j = bg
		k = R
		l = G
		n = q
		o = 11
		goto a
	}
	cv = ea
	goto aQ
cT:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 12
	it = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cr)))
	iv = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aB = iu
	d2 = iv
	d3 = iw
	goto cU
c2:
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = 0
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 4
	iQ = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bi
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 12
	ea = 0
	goto q
cV:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 4
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	d4 = iD
	goto cW
cX:
	d5 = aB >> 31
	iF = *(*int32)(unsafe.Add(a, _consts[28]))
	bh = iF
	bi = d5 ^ aB - d5
	goto cY
cZ:
	cs = 1
	m.StepsLeft = b - 1
	iH = Fn3147(m, bh, cs, cs)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == cs {
		goto c2
	}
	V = iH
	goto c0
c1:
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if ct&16384 != 0 {
		goto c3
	}
	iK = *(*int32)(unsafe.Add(a, uint32(V+16)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = bi
	d8 = ct
	d9 = 1
c4:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = d9
	if aB < 0 {
		goto c5
	}
c6:
	ea = V
	goto q
c3:
	d7 = ct&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(V))) = d7
	d8 = d7
	d9 = bi
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(V))) = d8 & -8193
	goto c6
aR:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bl = base.B2i32(eb == 0)
	W = eb
	goto aS
aT:
	if bl != 0 {
		cw = bl
		goto r
	}
	ec = W & 3
	if ec != 0 {
		cw = ec
		goto r
	}
	ed = *(*int32)(unsafe.Add(a, uint32(W)))
	ee = base.B2i32(ed&31 == 5)
	if ed&31 == 5 {
		cz = ee
		p = W
		goto aZ
	}
	cw = ee
r:
	cx = cw
	goto aU
aV:
	m.StepsLeft = b - 1
	iZ = Fn5985(m, W, 5, 16859653, 3377)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		f = cx
		g = ag
		h = c
		i = W
		j = r
		k = H
		l = ah
		n = q
		o = 12
		goto a
	}
	cy = iZ
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cy
	goto aY
a0:
	m.StepsLeft = b - 1
	i3 = Fn3496(m, c, p)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		f = cz
		g = ag
		h = c
		i = p
		j = r
		k = H
		l = ah
		n = q
		o = 13
		goto a
	}
	v = i3
	goto a1
a2:
	ef = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = ef
	bn = ef & 3145728
	goto a3
a4:
	if bn != 0 {
		eq = bm
		bu = bn
		aC = H
		goto bg
	}
	eg = 127
	eh = int32(uint32(bm)>>22) & eg
	bo = base.B2i32(eh != eg)
	bp = eh
	goto a5
a6:
	ei = i7
	goto a7
a8:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 14) != 0 {
		goto c7
	}
	ej = bp
c8:
	bq = ej
	goto a9
c7:
	m.StepsLeft = b - 1
	i9 = Fn3462(m, p)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		f = bo
		g = bp
		h = c
		i = p
		j = r
		k = H
		l = v
		n = q
		o = 14
		goto a
	}
	ej = i9
	goto c8
ba:
	ek = p + 16
	el = 0
	if bq < el {
		cA = el
		goto s
	}
	em = bq & 16777215
	jc = *(*int32)(unsafe.Add(a, _consts[24]))
	if jc <= em {
		cA = 0
		goto s
	}
	jd = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[25])))
	cA = jd
s:
	je = *(*int32)(unsafe.Add(a, uint32(p+12)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if jf&32 != 0 {
		goto c9
	}
	en = ek
da:
	br = en
	bs = cA
	bt = je
	goto bb
c9:
	jg = *(*int32)(unsafe.Add(a, uint32(ek)))
	en = jg
	goto da
bc:
	m.StepsLeft = b - 1
	ji = Fn7430(m, br, bt, bs)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		f = br
		g = bs
		h = c
		i = p
		j = r
		k = bt
		l = v
		n = q
		o = 15
		goto a
	}
	cB = ji
	goto bd
be:
	jl = *(*int32)(unsafe.Add(a, uint32(p)))
	eo = cB | jl&-3145729
	*(*int32)(unsafe.Add(a, uint32(p))) = eo
	ep = eo
	goto bf
bh:
	er = 2
	jn = base.B2i32(bu == 3145728)
	if bu == 3145728 {
		s = er
		goto b
	}
	x = er
	cC = jn
	goto bi
bj:
	m.StepsLeft = b - 1
	jp = Fn7492(m, c)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		f = x
		g = cC
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = q
		o = 16
		goto a
	}
	I = jp
	goto bk
bl:
	bv = cC
	goto bm
bn:
	jt = *(*int32)(unsafe.Add(a, uint32(c+12)))
	J = jt
	goto bq
bo:
	m.StepsLeft = b - 1
	jv = Fn7491(m, c, v)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		f = x
		g = bv
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = I
		o = 17
		goto a
	}
	es = jv
	goto bp
br:
	m.StepsLeft = b - 1
	jy = Fn7491(m, p, v)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		f = x
		g = J
		h = c
		i = p
		j = r
		k = aC
		l = v
		n = I
		o = 18
		goto a
	}
	ai = jy
	goto bs
bt:
	if J < ai {
		s = x
		goto b
	}
	jB = base.B2i32(J-r < ai)
	if J-r < ai {
		goto db
	}
	et = r
dc:
	bw = base.B2i32(J == 0)
	X = et
	bx = jB
	goto bu
db:
	et = J - ai
	goto dc
bv:
	if bw != 0 {
		eX = bw
		bG = X
		eY = bx
		eZ = I
		goto bK
	}
	cD = c + 16
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if jD&32 == 0 {
		goto dd
	}
	eu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if X != 0 {
		cK = eu
		goto t
	}
	ev = eu
de:
	ew = 12
	cE = *(*int32)(unsafe.Add(a, uint32(p+ew)))
	jE = *(*int32)(unsafe.Add(a, uint32(c+ew)))
	if jE < cE {
		s = x
		goto b
	}
	cF = p + 16
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	jF = base.B2i32(ex&32 == 0)
	if ex&32 == 0 {
		goto df
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ey = jG
dg:
	if cE != 0 {
		goto dh
	}
di:
	cJ = 0
dj:
	if cJ != 0 {
		s = x
		goto b
	}
	bH = cJ
	bI = jF
	aH = 0
	aI = bx
	aJ = cF
	aK = I
	goto bN
t:
	jJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = X
	aD = cK
	Y = cK + jJ
	aE = base.B2i32(I == 0)
	goto bw
dd:
	if X == 0 {
		ev = cD
		goto de
	}
	cK = cD
	goto t
df:
	ey = cF
	goto dg
dh:
	cG = ev
	cH = ey
	ez = cE
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	eA = jH - jI
	if eA != 0 {
		cJ = eA
		goto dj
	}
	cI = 1
	eB = ez - cI
	if eB != 0 {
		cG = cG + cI
		cH = cH + cI
		ez = eB
		goto dk
	}
	goto di
bx:
	if aE == 0 {
		aj = aD + X
		goto bB
	}
	by = t + 12
	goto by
bz:
	m.StepsLeft = b - 1
	jM = Fn7509(m, aD, Y, by, v)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		f = x
		g = aD
		h = c
		i = p
		j = by
		k = Y
		l = v
		n = aE
		o = 19
		goto a
	}
	eC = jM
	goto bA
bC:
	eD = Y
	goto bD
bE:
	eE = eD
	goto bF
bG:
	bz = aD
	goto bH
bI:
	aF = 0
	jQ = m.G1
	if jQ == 2 {
		goto dl
	}
	aG = c
	ak = p
	bA = bz
	cL = v
	eF = aF
	eG = aF
	eH = aF
	eI = aF
dm:
	j3 = m.G1
	if j3 == 2 {
		goto dn
	}
	eJ = aF
do:
	ka = m.G1
	if ka == 0 {
		goto dp
	}
	eS = aG
	eT = ak
	cO = bA
	Z = eF
	cP = eG
	bC = eH
	bD = eI
dq:
	cQ = eS
	eU = eT
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = m.G1
	if kg == 0 {
		goto ds
	}
	L = cQ
	cS = eU
dt:
	ki = m.G1
	eV = 0
	if base.B2i32(ki == eV)|base.B2i32(eJ == eV) != 0 {
		goto du
	}
	cT = cS
dv:
	kl = m.G1
	if kl == 0 {
		goto dw
	}
u:
	ko = m.G1
	if ko == 0 {
		goto dx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ky = m.G1
	if ky == 1 {
		f = x
		g = bz
		h = c
		i = p
		j = aj
		k = Y
		l = v
		n = aE
		o = 20
		goto a
	}
	eW = bF
	goto bJ
dl:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 32
	jU = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(K)))
	jW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	j1 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	j2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = jV
	ak = j2
	bA = jW
	cL = jX
	eF = jY
	eG = jZ
	eH = j0
	eI = j1
	goto dm
dy:
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = 0
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt + 4
	ku = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cP
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = bD
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 32
	bF = 0
	goto c
dn:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eJ = j9
	goto do
dp:
	cM = aG + 16
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	if kb&32 == 0 {
		goto dz
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cM)))
	eM = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eM != 0 {
		bB = eL
		eO = eM
		goto v
	}
	eN = eL
dA:
	bF = bA - eN
	goto c
v:
	eP = ak + 16
	kc = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	eQ = 0
	eR = base.B2i32(kd&32 == eQ)
	if eR == eQ {
		goto dB
	}
	cN = eP
dC:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	eS = bA - bB + 1
	eT = eR
	cO = kf
	Z = bB
	cP = cN
	bC = eO
	bD = bB + kc
	goto dq
dz:
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK == 0 {
		eN = cM
		goto dA
	}
	bB = cM
	eO = eK
	goto v
dB:
	ke = *(*int32)(unsafe.Add(a, uint32(eP)))
	cN = ke
	goto dC
ds:
	m.StepsLeft = b - 1
	cR = Fn9734(m, Z, cO, cQ)
	a = m.M
	b = m.StepsLeft
	kh = base.B2i32(cR == 0)
	if cR == 0 {
		goto u
	}
	L = cR
	cS = kh
	goto dt
du:
	m.StepsLeft = b - 1
	kj = Fn7000(m, cL, Z, L, bD)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == 1 {
		goto dy
	}
	cT = kj
	goto dv
dw:
	if L != cT {
		goto dD
	}
	if uint32(bD) < uint32(L+bC) {
		goto w
	}
	m.StepsLeft = b - 1
	km = Fn9544(m, L, cP, bC)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto w
	}
	bF = L - Z
	goto c
dD:
	bE = cT - Z + 1
dE:
	kn = base.B2i32(0 < bE)
	if 0 < bE {
		cQ = bE
		eU = kn
		goto dr
	}
	goto u
w:
	bE = L - Z
	goto dE
dx:
	bF = -1
	goto c
bL:
	kA = base.B2i32(bG < 0)
	if bG < 0 {
		s = x
		goto b
	}
	e0 = kA
	goto bM
bO:
	m.StepsLeft = b - 1
	kC = Fn7492(m, c)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		f = x
		g = bH
		h = c
		i = bI
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 21
		goto a
	}
	bJ = kC
	goto bP
bQ:
	if bJ != 0 {
		fa = bJ
		fb = bH
		fc = bI
		aN = aH
		goto b0
	}
	e1 = c + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e2&8192 != 0 {
		goto dF
	}
	cU = e1
dG:
	e3 = 127
	e4 = int32(uint32(e2)>>22) & e3
	bK = e4
	bL = base.B2i32(e4 != e3)
	aL = cU
	aM = cU + aH
	goto bR
dF:
	kF = *(*int32)(unsafe.Add(a, uint32(e1)))
	cU = kF
	goto dG
bS:
	e5 = kG
	goto bT
bU:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 22) != 0 {
		goto dH
	}
	e6 = bK
dI:
	bM = e6
	goto bV
dH:
	m.StepsLeft = b - 1
	kI = Fn3462(m, c)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		f = bK
		g = bL
		h = c
		i = aL
		j = aM
		k = aI
		l = aJ
		n = aK
		o = 22
		goto a
	}
	e6 = kI
	goto dI
bW:
	e7 = 0
	if bM < e7 {
		cV = e7
		goto x
	}
	e8 = bM & 16777215
	kL = *(*int32)(unsafe.Add(a, _consts[24]))
	if kL <= e8 {
		cV = 0
		goto x
	}
	kM = *(*int32)(unsafe.Add(a, uint32(e8<<4)+uint32(_consts[25])))
	cV = kM
x:
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = cV
	bO = kN & 3145728
	goto bX
bY:
	m.StepsLeft = b - 1
	kP = Fn7490(m, aL, aM, bN, bO)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		f = bN
		g = bO
		h = c
		i = aL
		j = aM
		k = aI
		l = aJ
		n = aK
		o = 23
		goto a
	}
	e9 = kP
	goto bZ
b1:
	fd = 0
	fe = base.B2i32(aN+1073741824 < fd)
	if fe != fd {
		cW = fe
		goto b2
	}
	ff = 1
	s = aN<<(uint(ff)%32) | ff
	goto b
b3:
	cX = 0
	kT = m.G1
	if kT == 2 {
		goto dJ
	}
	aO = aN
	fg = cX
	fh = cX
dK:
	k1 = m.G1
	if k1 == 2 {
		goto dL
	}
	fi = cX
dM:
	k8 = m.G1
	if k8 == 0 {
		goto dN
	}
	bP = fg
	bQ = fh
dO:
	la = m.G1
	fk = 0
	if base.B2i32(la == fk)|base.B2i32(fi == fk) != 0 {
		goto dP
	}
	aa = bP
dQ:
	ld = m.G1
	if ld == 0 {
		goto dR
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lo = m.G1
	if lo == 1 {
		f = cW
		g = fb
		h = c
		i = fc
		j = aN
		k = aI
		l = aJ
		n = aK
		o = 24
		goto a
	}
	fp = fo
	goto b4
dJ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 12
	kX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kY = *(*int32)(unsafe.Add(a, uint32(cY)))
	kZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	aO = kY
	fg = kZ
	fh = k0
	goto dK
dS:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = 0
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aO
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(c1)+8)) = bQ
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 12
	fo = 0
	goto y
dL:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 4
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	fi = k7
	goto dM
dN:
	fj = aO >> 31
	k9 = *(*int32)(unsafe.Add(a, _consts[28]))
	bP = k9
	bQ = fj ^ aO - fj
	goto dO
dP:
	cZ = 1
	m.StepsLeft = b - 1
	lb = Fn3147(m, bP, cZ, cZ)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == cZ {
		goto dS
	}
	aa = lb
	goto dQ
dR:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c0&16384 != 0 {
		goto dT
	}
	le = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(le))) = bQ
	fm = c0
	fn = 1
dU:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = fn
	if aO < 0 {
		goto dV
	}
dW:
	fo = aa
	goto y
dT:
	fl = c0&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	fm = fl
	fn = bQ
	goto dU
dV:
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm & -8193
	goto dW
b5:
	m.G0 = t + 16
	m.StepsLeft = b
	return s
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, h2, h3, h4, h5, h6, J, h7, h8, h9, ia, ib, ic, id, ie, ig int32
	var ih, ii, ij, am, aa, d, e2, aj, e3, c7, aw, V, bE, an, e4, ik int32
	var il, im, in, io, ip, iq, h, ir, is, c8, bF, c, e, it, iu, iv int32
	var e5, c9, e6, iw, ix, aG, aH, iy, da, iz, e7, db, iA, iB, iC, iD int32
	var iE, e8, iF, iG, ax, e9, iH, iI, iJ, iK, iL, iM, iN, dc, iO, fa int32
	var bG, fb, iP, bH, iQ, fc, iR, iS, dd, iT, aI, fd, iU, iV, de, iW int32
	var iX, fe, iY, ff, iZ, fg, fh, fi, i0, i1, i2, i3, i4, i5, fj, i6 int32
	var i7, i8, df, i9, fk, f, ac, ja, fl, fm, jb, dg, fn, jc, jd, je int32
	var j, aJ, T, K, jf, fo, jg, jh, fp, ji, dh, jj, fq, jk, bI, aK int32
	var jl, fr, jm, jn, fs, jo, ft, aL, bJ, jp, fu, jq, di, jr, js, jt int32
	var ju, jv, bK, jw, jx, jy, jz, ay, bL, fv, fw, jA, jB, jC, jD, jE int32
	var jF, jG, dj, jH, jI, fx, aM, ao, jJ, jK, fy, jL, jM, fz, bM, jN int32
	var fA, jO, jP, dk, dl, jQ, fB, jR, jS, fC, fD, fE, fF, jT, jU, jV int32
	var jW, jX, jY, bN, jZ, j0, j1, fG, j2, dm, j3, fH, fI, i, j4, j5 int32
	var aN, bO, j6, j7, j8, g, j9, aO, ka, bP, bQ, az, kb, kc, kd, fJ int32
	var ke, fK, bR, bS, kf, bT, kg, kh, ki, fL, kj, fM, aP, aQ, kk, bU int32
	var kl, km, kn, ko, kp, fN, dn, do, kq, bV, fO, bW, kr, bX, ks, kt int32
	var ku, bY, kv, fP, kw, kx, ky, G, fQ, I, kz, kA, fR, aR, bZ, kB int32
	var kC, kD, D, kE, dp, dq, ad, b0, kF, fS, kG, kH, kI, P, kJ, fT int32
	var fU, fV, dr, kK, aS, kL, kM, kN, kO, kP, aT, kQ, kR, kS, kT, kU int32
	var ae, fW, fX, fY, fZ, kV, kW, kX, kY, kZ, k0, k1, aA, k2, k3, aU int32
	var b1, aB, ds, dt, k4, f0, k5, k6, f1, k7, k8, b2, k9, la, f2, lb int32
	var du, lc, b3, ld, le, b4, lf, lg, lh, aV, li, lj, b5, lk, ll, lm int32
	var dv, dw, ln, lo, dx, lp, lq, lr, aW, aX, aY, ls, lt, lu, lv, lw int32
	var lx, aZ, ly, lz, lA, lB, lC, b6, lD, lE, b7, f3, f4, f5, f6, f7 int32
	var b8, lF, b9, lG, f8, dy, lH, ca, lI, lJ, lK, lL, lM, cb, lN, lO int32
	var lP, a0, f9, ga, lQ, lR, lS, lT, lU, lV, lW, dz, lX, lY, gb, lZ int32
	var cc, ap, gc, l3, cd, l4, gd, l5, l6, ge, l7, l8, gf, l9, ma, gg int32
	var gh, mb, mc, md, me, mf, mg, ce, mh, mi, mj, mk, ml, gi, mm, gj int32
	var X, cf, cg, mn, gk, gl, ch, mo, aC, mp, mq, mr, ms, mt, aq, mu int32
	var mv, mw, mx, my, mz, mA, dA, a1, dB, gm, gn, ci, cj, mB, mC, mD int32
	var mE, mF, mG, mH, ck, mI, mJ, gp, cl, cm, mK, mL, cn, mM, gq, gr int32
	var mN, mO, a2, mP, gs, co, mQ, gt, mR, gu, mS, aD, mT, gv, mU, gw int32
	var dC, dD, mV, mW, mX, dE, mY, dF, dG, dH, dI, dJ, mZ, m0, m1, m2 int32
	var m3, m4, ar, m5, m6, m7, gx, m8, gy, cp, ab, m9, a3, na, nb, nc int32
	var nd, ne, af, nf, ng, nh, ni, nj, nk, nl, nm, nn, a4, dK, dL, dM int32
	var dN, dO, gz, dP, dQ, no, np, nq, nr, ns, nt, nu, dR, nv, nw, dS int32
	var ak, nx, gA, ny, nz, dT, nA, gB, gC, as, gD, dU, dV, dW, nB, nC int32
	var dX, dY, dZ, cq, d0, d1, nD, nE, gE, nF, gF, nG, gG, gH, gI, gJ int32
	var nH, nI, nJ, nK, nL, nM, ag, nN, nO, nP, gK, nQ, cr, nR, cs, nS int32
	var d2, gL, d3, ct, nT, nU, nV, gM, nW, nX, d4, d5, gN, d6, d7, nY int32
	var gO, cu, gP, cv, gQ, d8, gR, nZ, gS, gT, n0, gU, gV, gW, gX, gY int32
	var gZ, g0, cw, n1, g1, g2, g3, n2, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, n3, aE, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, n4, n5, n6, hl, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, n7, n8, cx, n9, oa, ob, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, oc, od, oe, ei, cy, cz, cA, cB, cC, cD, cE, cF, cG, of, og int32
	var cH, oh, oi, oj, hm, hn, ej, ek, el, aF, em, en, eo, ep, eq, er int32
	var es, ok, ol, cI, cJ, om, on, oo, et, eu, ev, ew, ex, ey, ez, cK int32
	var eA, eB, eC, eD, eE, op, cL, oq, or, os, ot, ou, cM, ov, ow, ox int32
	var bo, ho, hp, oy, oz, oA, oB, oC, oD, oE, eF, oF, oG, hq, oH, cN int32
	var at, hr, oI, cO, oJ, hs, oK, oL, ht, oM, oN, hu, oO, oP, hv, hw int32
	var oQ, oR, oS, oT, oU, oV, cP, oW, oX, oY, oZ, o0, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, o1, o2, o3, o4, o5, o6, L int32
	var o7, o8, o9 int32
	var bp, pa, pb, pc, pd, pe, N, U, O, F, R, cQ, pf, hx, al, cR int64
	var hy, hz, cS, hA, hB, hC, hD, hE, hF, eG, eH, eI, eJ, cT, pg, cU int64
	var eK, eL, ph, hG, hH, hI, ah, Q, ai, H, hJ, hK, E, hL, cV, cW int64
	var hM, hN, eM, eN, au, Y, hO, S, W, cX, pi, cY, hP, av, bq, hQ int64
	var br, eO, bs, eP, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, bt int64
	var bu, bv, bw, bx, eQ, eR, eS, eT, eU, by, bz, bA, bB, bC, cZ, c0 int64
	var bD, c1, c2, c3, eV, c4, eW, eX, c5, eY, eZ, e0, e1, pj, c6, y int64
	var z, A, B, C int64
	Z = 0
	bp = 0
	h2 = m.G1
	if h2 == 2 {
		goto v
	}
	am = l0
	aa = l1
	d = l2
	e2 = Z
	aj = Z
	e3 = Z
	c7 = Z
	aw = Z
	V = Z
	bE = Z
	an = Z
	e4 = Z
	N = bp
	U = bp
	O = bp
	F = bp
	R = bp
w:
	ik = m.G1
	if ik == 2 {
		goto x
	}
	h = Z
y:
	ir = m.G1
	if ir == 0 {
		goto z
	}
	bF = e2
	c = e3
	e = e4
A:
	it = m.G1
	if it == 0 {
		goto B
	}
	aG = bF
	aH = c7
C:
	iy = m.G1
	if iy == 0 {
		goto D
	}
	da = am
E:
	iz = m.G1
	e7 = 0
	if base.B2i32(iz == e7)|base.B2i32(h == e7) != 0 {
		goto F
	}
	fk = bE
G:
	f = da
	ac = fk
H:
	ja = m.G1
	if ja == 0 {
		goto I
	}
	j = aa
	aJ = aG
	T = aH
	K = aw
J:
	jf = m.G1
	if aJ != 0 {
		goto K
	}
	fo = 1
L:
	if fo != 0 {
		goto M
	}
	fq = aJ
N:
	jk = m.G1
	if jk == 0 {
		goto O
	}
	bI = fq
	aK = an
P:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	fs = bI
R:
	jo = m.G1
	if jo == 0 {
		goto S
	}
	aL = fs
	bJ = aj
T:
	jp = m.G1
	if bJ != 0 {
		goto U
	}
	fu = 1
V:
	if fu != 0 {
		goto W
	}
	fI = aL
	i = aK
X:
	j4 = m.G1
	if j4 == 0 {
		goto Y
	}
	aN = fI
	bO = bJ
Z:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
	g = ac
ab:
	j9 = m.G1
	if j9 != 0 {
		goto ac
	}
	aO = base.B2i32(g == 0)
ad:
	ka = m.G1
	if ka == 0 {
		goto ae
	}
	bP = aN
	bQ = aO
	az = V
af:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	fJ = bP
ah:
	ke = m.G1
	if ke == 0 {
		goto ai
	}
	bR = fJ
	bS = bQ
	cQ = U
aj:
	kf = m.G1
	if kf == 0 {
		goto ak
	}
	bT = bS
al:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
an:
	ki = m.G1
	if ki == 0 {
		goto ao
	}
	hx = cQ
ap:
	fL = bT
	al = hx
aq:
	kj = m.G1
	if kj == 0 {
		goto ar
	}
	aP = bR
	aQ = fL
	cR = R
as:
	kk = m.G1
	if kk == 0 {
		goto at
	}
	bU = az
au:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
aw:
	kn = m.G1
	if kn == 0 {
		goto ax
	}
	fN = aQ
	hB = N
	hC = O
	hD = cR
ay:
	dn = fN
	do = bU
	hE = hB
	hF = hC
	eG = hD
az:
	kq = m.G1
	if kq == 0 {
		goto aA
	}
	bV = aP
	fO = dn
	bW = do
	eH = hE
	eI = al
	eJ = hF
	cT = eG
aB:
	kr = m.G1
	if kr != 0 {
		goto aC
	}
	bX = c + 32
aD:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
aF:
	ku = m.G1
	if ku == 0 {
		goto aG
	}
	bY = bX
	cU = eH
	eK = eI
	eL = eJ
aH:
	kv = m.G1
	if bY != 0 {
		goto aI
	}
	fP = 1
aJ:
	if fP != 0 {
		goto aK
	}
	hH = cU
aL:
	ky = m.G1
	if ky != 0 {
		goto aM
	}
	hI = 0
aN:
	G = bV
	fQ = bY
	I = bW
	ah = hH
	Q = eK
	ai = eL
	H = hI
aO:
	kz = m.G1
	if kz == 0 {
		goto aP
	}
	aR = fQ
	bZ = T
aQ:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(h == 10) != 0 {
		goto aR
	}
	D = bZ
aS:
	kE = m.G1
	if kE == 0 {
		goto aT
	}
	ad = aR
	b0 = K
aU:
	kF = m.G1
	if b0 != 0 {
		goto aV
	}
	fS = 1
aW:
	if fS != 0 {
		goto aX
	}
aY:
	kI = m.G1
	if kI == 0 {
		goto aZ
	}
	P = b0
	E = F
a0:
	kJ = m.G1
	if kJ == 0 {
		goto a1
	}
	dr = f
	eM = ah
	eN = ai
a2:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 12) != 0 {
		goto a3
	}
a4:
	lC = m.G1
	if lC == 0 {
		goto a5
	}
	b6 = dr
	au = eM
	Y = eN
a6:
	lD = m.G1
	if lD == 0 {
		goto a7
	}
	f5 = b6
	f6 = j
	hO = Q
a8:
	f7 = f5
	b8 = f6
	S = au
	W = hO
	cX = Y
a9:
	lF = m.G1
	if lF != 0 {
		goto ba
	}
	b9 = base.B2i32(S != 0)
bb:
	lG = m.G1
	if lG == 0 {
		goto bc
	}
	dy = b9
bd:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(h == 13) != 0 {
		goto be
	}
bf:
	ml = m.G1
	if ml == 0 {
		goto bg
	}
	gi = dy
bh:
	mm = m.G1
	if mm == 0 {
		goto bi
	}
	X = gi
	cf = b8
	cg = ad
	av = cX
bj:
	mn = m.G1
	if mn == 0 {
		goto bk
	}
	ch = cf
bl:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(h == 14) != 0 {
		goto bm
	}
	gy = cg
bn:
	cp = ch
	ab = gy
g:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(h == 15) != 0 {
		goto bo
	}
	cr = cp
bp:
	nR = m.G1
	if nR == 0 {
		goto bq
	}
	d3 = X
	ct = cr
br:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(h == 16) != 0 {
		goto bs
	}
bt:
	nV = m.G1
	if nV == 0 {
		goto bu
	}
	g4 = d3
	g5 = ct
	g6 = G
	g7 = D
	g8 = P
	g9 = I
	ha = g
	hb = e
	hU = S
	hV = av
	hW = E
	hX = H
bv:
	hc = g4
	hd = g5
	he = g6
	hf = ab
	hg = g7
	hh = g8
	hi = g9
	hj = ha
	hk = hb
	hY = hU
	hZ = hV
	h0 = hW
	h1 = hX
bw:
	n3 = m.G1
	if n3 == 0 {
		goto bx
	}
	aE = hc
	a5 = hd
	a6 = he
	a7 = hf
	a8 = hg
	a9 = hh
	ba = hi
	bb = hj
	bc = i
	bd = hk
	bt = hY
	bu = W
	bv = hZ
	bw = h0
	bx = h1
c:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(h == 17) != 0 {
		goto by
	}
bz:
	n6 = m.G1
	if n6 == 0 {
		goto bA
	}
	hl = aE
	d9 = a5
	ea = a6
	eb = a7
	ec = a8
	ed = a9
	ee = ba
	ef = bb
	eg = bc
	eh = bd
	eQ = bt
	eR = bu
	eS = bv
	eT = bw
	eU = bx
bB:
	n7 = m.G1
	if n7 == 0 {
		goto bC
	}
	cx = hl
bD:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(h == 18) != 0 {
		goto bE
	}
bF:
	ob = m.G1
	if ob == 0 {
		goto bG
	}
	be = cx
	bf = d9
	bg = ea
	bh = eb
	bi = ec
	bj = ed
	bk = ee
	bl = ef
	bm = eg
	bn = eh
	by = eQ
	bz = eR
	bA = eS
	bB = eT
	bC = eU
d:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(h == 19) != 0 {
		goto bH
	}
bI:
	oe = m.G1
	if oe == 0 {
		goto bJ
	}
	ei = be
	cy = bf
	cz = bg
	cA = bh
	cB = bi
	cC = bj
	cD = bk
	cE = bl
	cF = bm
	cG = bn
	cZ = by
	c0 = bz
	bD = bA
	c1 = bB
	c2 = bC
h:
	of = m.G1
	if of == 0 {
		goto bK
	}
	cH = ei
bL:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(h == 20) != 0 {
		goto bM
	}
bN:
	oj = m.G1
	if oj == 0 {
		goto bO
	}
	hm = cH
	hn = cy
	ej = d
	ek = cz
	el = cA
	aF = c
	em = h
	en = cB
	eo = cC
	ep = cD
	eq = cE
	er = cF
	es = cG
	c3 = cZ
	eV = c0
	c4 = bD
	eW = c1
	eX = c2
bP:
	ok = m.G1
	if ok == 0 {
		goto bQ
	}
	cI = hm
	cJ = hn
bR:
	om = m.G1
	if base.B2i32(om == 0)|base.B2i32(em == 21) != 0 {
		goto bS
	}
bT:
	oo = m.G1
	if oo == 0 {
		goto bU
	}
	et = cI
	eu = cJ
	ev = ej
	ew = ek
	ex = el
	ey = aF
	ez = em
	cK = en
	eA = eo
	eB = ep
	eC = eq
	eD = er
	eE = es
	c5 = c3
	eY = eV
	eZ = c4
	e0 = eW
	e1 = eX
i:
	op = m.G1
	if base.B2i32(op == 0)|base.B2i32(ez == 22) != 0 {
		goto bV
	}
bW:
	o0 = m.G1
	if o0 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 88
	h6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(J)))
	h8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(J)+20))
	pa = *(*int64)(unsafe.Add(a, uint32(J)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(J)+32))
	pb = *(*int64)(unsafe.Add(a, uint32(J)+36))
	pc = *(*int64)(unsafe.Add(a, uint32(J)+44))
	id = *(*int32)(unsafe.Add(a, uint32(J)+52))
	pd = *(*int64)(unsafe.Add(a, uint32(J)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(J)+64))
	pe = *(*int64)(unsafe.Add(a, uint32(J)+68))
	ig = *(*int32)(unsafe.Add(a, uint32(J)+76))
	ih = *(*int32)(unsafe.Add(a, uint32(J)+80))
	ii = *(*int32)(unsafe.Add(a, uint32(J)+84))
	ij = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = h7
	aa = ij
	d = h8
	e2 = h9
	aj = ia
	e3 = ib
	c7 = ic
	aw = id
	V = ie
	bE = ig
	an = ih
	e4 = ii
	N = pa
	U = pb
	O = pc
	F = pd
	R = pe
	goto w
a:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = x
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(L)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(L)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = s
	*(*int64)(unsafe.Add(a, uint32(L)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(L)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = v
	*(*int32)(unsafe.Add(a, uint32(L)+84)) = w
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 88
	m.StepsLeft = b
	return 0
x:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	h = iq
	goto y
z:
	is = m.G0
	c8 = is + -64
	m.G0 = c8
	bF = base.B2i32(am <= 0)
	c = c8
	e = c8
	goto A
B:
	if bF != 0 {
		aE = am
		a5 = aa
		a6 = bF
		a7 = aj
		a8 = c7
		a9 = aw
		ba = V
		bb = bE
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(am<<2+aa-4)))
	iv = m.G0
	e5 = 16
	c9 = iv - e5
	m.G0 = c9
	e6 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = e6
	iw = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	m.StepsLeft = b - 1
	ix = Fn8478(m, iw)
	a = m.M
	b = m.StepsLeft
	m.G0 = c9 + e5
	aG = iu
	aH = ix
	goto C
D:
	if aH == 0 {
		f = am
		ac = 2
		goto H
	}
	da = am - 1
	goto E
F:
	db = 0
	iA = m.G1
	if iA == 2 {
		goto bY
	}
	ax = aG
	e9 = db
bZ:
	iH = m.G1
	if iH == 2 {
		goto b0
	}
	dc = db
b1:
	iO = m.G1
	if iO == 0 {
		goto b2
	}
	bG = e9
	fb = db
b3:
	iP = m.G1
	if iP == 0 {
		goto b4
	}
	bH = bG
b5:
	iQ = m.G1
	fc = 0
	if base.B2i32(iQ == fc)|base.B2i32(dc == fc) != 0 {
		goto b6
	}
	dd = ax
b7:
	iT = m.G1
	if iT == 0 {
		goto b8
	}
	aI = dd
	fd = bH
b9:
	iU = m.G1
	if iU == 0 {
		goto ca
	}
	de = fd
cb:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(dc == 1) != 0 {
		goto cc
	}
	ff = aI
cd:
	iZ = m.G1
	if iZ == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i9 = m.G1
	if i9 == 1 {
		k = da
		l = aa
		n = d
		o = aG
		p = aj
		q = c
		r = aH
		s = aw
		t = V
		u = bE
		v = an
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 0
		goto a
	}
	fk = df
	goto G
bY:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 8
	iE = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(e8)))
	iG = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ax = iF
	e9 = iG
	goto bZ
j:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = fi
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fg
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = fh
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	df = 0
	goto e
b0:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dc = iN
	goto b1
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = fa
	fb = fa & 32768
	goto b3
b4:
	if fb != 0 {
		aI = ax
		fd = bG
		goto b9
	}
	bH = int32(uint32(bG)>>16) & 15
	goto b5
b6:
	m.StepsLeft = b - 1
	iR = Fn4637(m, ax, bH)
	a = m.M
	b = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		fg = ax
		fh = bH
		fi = 0
		goto j
	}
	dd = iR
	goto b7
b8:
	df = dd
	goto e
ca:
	iV = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	de = iV
	goto cb
cc:
	m.StepsLeft = b - 1
	iX = Fn4637(m, aI, de)
	a = m.M
	b = m.StepsLeft
	fe = 1
	iY = m.G1
	if iY == fe {
		fg = aI
		fh = de
		fi = fe
		goto j
	}
	ff = iX
	goto cd
ce:
	df = ff
	goto e
I:
	if uint32(f) < 2 {
		aE = f
		a5 = aa
		a6 = aG
		a7 = aj
		a8 = aH
		a9 = aw
		ba = V
		bb = ac
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	fl = 2
	fm = 1
	if f != fl {
		goto cf
	}
	dg = fl
	fn = fm
cg:
	if fn == 0 {
		aE = f
		a5 = aa
		a6 = fm
		a7 = aj
		a8 = dg
		a9 = aw
		ba = V
		bb = ac
		bc = an
		bd = e
		bt = N
		bu = U
		bv = O
		bw = F
		bx = R
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	jd = *(*int32)(unsafe.Add(a, _consts[88]))
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = je
	aJ = jd
	T = dg
	K = jc
	goto J
cf:
	jb = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	dg = jb
	fn = base.B2i32(f == 3)
	goto cg
K:
	fo = jf
	goto L
M:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(h == 1) != 0 {
		goto ch
	}
	dh = aJ
ci:
	jj = m.G1
	if jj == 0 {
		goto cj
	}
ck:
	fq = dh
	goto N
ch:
	m.StepsLeft = b - 1
	jh = Fn7829(m, 16786025, 9)
	a = m.M
	b = m.StepsLeft
	fp = 1
	ji = m.G1
	if ji == fp {
		k = f
		l = j
		n = d
		o = aJ
		p = aj
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = an
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = fp
		goto a
	}
	dh = jh
	goto ci
cj:
	*(*int32)(unsafe.Add(a, _consts[88])) = dh
	goto ck
O:
	bI = c + 32
	aK = 1
	goto P
Q:
	fr = 1
	m.StepsLeft = b - 1
	jm = Fn3371(m, ac, 18730084, fr, bI)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == fr {
		k = f
		l = j
		n = d
		o = bI
		p = aj
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = aK
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 2
		goto a
	}
	fs = jm
	goto R
S:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aL = ft
	bJ = base.B2i32(ft == 10)
	goto T
U:
	fu = jp
	goto V
W:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 3) != 0 {
		goto cl
	}
	dm = aL
cm:
	j3 = m.G1
	if j3 != 0 {
		goto cn
	}
	fH = base.B2i32(dm != 0)
co:
	fI = dm
	i = fH
	goto X
cl:
	di = 0
	jr = m.G1
	if jr == 2 {
		goto cp
	}
	ay = aL
	bL = 16786025
	fv = di
	fw = di
cq:
	jA = m.G1
	if jA == 2 {
		goto cr
	}
	dj = di
cs:
	jH = m.G1
	if jH == 0 {
		goto ct
	}
	aM = fv
	ao = fw
cu:
	jJ = m.G1
	if jJ == 0 {
		goto cv
	}
	jK = m.G1
	fy = 0
	if base.B2i32(jK == fy)|base.B2i32(dj == fy) != 0 {
		goto cw
	}
cx:
	jM = m.G1
	if jM != 0 {
		goto cy
	}
	fz = base.B2i32(ay != 2)
cz:
	bM = fz
k:
	jN = m.G1
	if jN == 0 {
		goto cA
	}
	fA = bM
cB:
	jO = m.G1
	if jO == 0 {
		goto cC
	}
	dk = ay
	dl = bL
cD:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(dj == 1) != 0 {
		goto cE
	}
cF:
	jS = m.G1
	if jS == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j2 = m.G1
	if j2 == 1 {
		k = f
		l = j
		n = d
		o = aL
		p = bJ
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = aK
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 3
		goto a
	}
	dm = fG
	goto cm
cp:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bK)))
	jx = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ay = jw
	bL = jx
	fv = jz
	fw = jy
	goto cq
m:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = fF
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + 4
	jY = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = fC
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = fE
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 16
	fG = 0
	goto l
cr:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	dj = jG
	goto cs
ct:
	jI = m.G0
	fx = jI - 32
	m.G0 = fx
	aM = 1
	ao = fx
	goto cu
cv:
	switch ay {
	case 0:
		goto cH
	default:
	case 6:
		bM = aM
		goto k
	}
	fA = aM
	goto cB
cH:
	bM = 0
	goto k
cw:
	m.StepsLeft = b - 1
	Fn3900(m, 17968656, ao)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		fC = ay
		fD = bL
		fE = aM
		fF = 0
		goto m
	}
	goto cx
cy:
	fz = aM
	goto cz
cA:
	m.G0 = ao + 32
	fG = bM
	goto l
cC:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ay
	jP = *(*int32)(unsafe.Add(a, _consts[29]))
	dk = jP
	dl = ao + 16
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn3887(m, dk, 17968656, dl)
	a = m.M
	b = m.StepsLeft
	fB = 1
	jR = m.G1
	if jR == fB {
		fC = dk
		fD = dl
		fE = fA
		fF = fB
		goto m
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	fH = aK
	goto co
Y:
	j5 = *(*int32)(unsafe.Add(a, _consts[89]))
	aN = 0
	bO = j5
	goto Z
aa:
	m.StepsLeft = b - 1
	j7 = Fn5966(m, j, bO)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == 1 {
		k = f
		l = j
		n = d
		o = aN
		p = bO
		q = c
		r = T
		s = K
		t = V
		u = ac
		v = i
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 4
		goto a
	}
	g = j7
	goto ab
ac:
	aO = bO
	goto ad
ae:
	if aO != 0 {
		bV = aN
		fO = aO
		bW = V
		eH = N
		eI = U
		eJ = O
		cT = R
		goto aB
	}
	if f == 3 {
		hl = f
		d9 = j
		ea = aN
		eb = aO
		ec = T
		ed = K
		ee = V
		ef = g
		eg = i
		eh = e
		eQ = N
		eR = U
		eS = O
		eT = F
		eU = R
		goto bB
	}
	bP = c + 60
	bQ = c + 56
	az = c + 52
	goto af
ag:
	m.StepsLeft = b - 1
	kc = Fn6708(m, j, bP, bQ, az)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		k = f
		l = j
		n = d
		o = bP
		p = bQ
		q = c
		r = T
		s = K
		t = az
		u = g
		v = i
		w = e
		y = N
		z = U
		A = O
		B = F
		C = R
		x = 5
		goto a
	}
	fJ = kc
	goto ah
ai:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bR = fK
	bS = base.B2i32(fK == 2)
	cQ = 0
	goto aj
ak:
	if bS != 0 {
		fL = bS
		al = cQ
		goto aq
	}
	bT = c + 32
	goto al
am:
	m.StepsLeft = b - 1
	Fn7714(m, bT, bR, j)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		k = f
		l = j
		n = d
		o = bR
		p = bT
		q = c
		r = T
		s = K
		t = az
		u = g
		v = i
		w = e
		y = N
		z = cQ
		A = O
		B = F
		C = R
		x = 6
		goto a
	}
	goto an
ao:
	pf = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hx = pf
	goto ap
ar:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = base.B2i32(fM == 2)
	aQ = fM
	cR = al
	goto as
at:
	if aP != 0 {
		dn = aQ
		do = az
		hE = N
		hF = O
		eG = cR
		goto az
	}
	bU = c + 32
	goto au
av:
	m.StepsLeft = b - 1
	Fn7714(m, bU, aQ, j)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		k = f
		l = j
		n = d
		o = aP
		p = aQ
		q = c
		r = T
		s = K
		t = bU
		u = g
		v = i
		w = e
		y = N
		z = al
		A = O
		B = F
		C = cR
		x = 7
		goto a
	}
	goto aw
ax:
	ko = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hy = *(*int64)(unsafe.Add(a, uint32(c)+32))
	hz = base.I64_extend_i32_u(base.B2i32(ko == 0) & base.B2i32(hy != -1))
	cS = hy + hz
	kp = base.B2i32(uint64(al) < uint64(cS))
	if uint64(al) < uint64(cS) {
		goto cI
	}
	hA = al
cJ:
	fN = kp
	hB = cS
	hC = hz
	hD = hA
	goto ay
cI:
	hA = cS
	goto cJ
aA:
	G = aP
	fQ = dn
	I = do
	ah = 1
	Q = al
	ai = 0
	H = eG
	goto aO
aC:
	bX = fO
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7714(m, bX, j, 10)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		k = f
		l = j
		n = d
		o = bV
		p = bX
		q = c
		r = T
		s = K
		t = bW
		u = g
		v = i
		w = e
		y = eH
		z = eI
		A = eJ
		B = F
		C = cT
		x = 8
		goto a
	}
	goto aF
aG:
	pg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bY = base.B2i32(f != 3)
	cU = 1
	eK = 0
	eL = pg
	goto aH
aI:
	fP = kv
	goto aJ
aK:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(h == 9) != 0 {
		goto cK
	}
	hG = cU
cL:
	hH = hG
	goto aL
cK:
	m.StepsLeft = b - 1
	ph = Fn7715(m, K)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		k = f
		l = j
		n = d
		o = bV
		p = bY
		q = c
		r = T
		s = K
		t = bW
		u = g
		v = i
		w = e
		y = cU
		z = eK
		A = eL
		B = F
		C = cT
		x = 9
		goto a
	}
	hG = ph
	goto cL
aM:
	hI = cT
	goto aN
aP:
	kA = base.B2i32(f == 3)
	if f == 3 {
		goto cM
	}
	fR = K
cN:
	aR = kA
	bZ = fR
	goto aQ
cM:
	fR = T
	goto cN
aR:
	m.StepsLeft = b - 1
	kC = Fn5989(m, bZ)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		k = f
		l = j
		n = d
		o = G
		p = aR
		q = c
		r = bZ
		s = K
		t = I
		u = g
		v = i
		w = e
		y = ah
		z = Q
		A = ai
		B = F
		C = H
		x = 10
		goto a
	}
	D = kC
	goto aS
aT:
	if d == 0 {
		be = f
		bf = j
		bg = G
		bh = aR
		bi = D
		bj = K
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	if d&3 != 0 {
		be = f
		bf = j
		bg = G
		bh = aR
		bi = D
		bj = K
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	dq = dp & 2048
	if dq != 0 {
		be = f
		bf = j
		bg = G
		bh = dq
		bi = D
		bj = dp
		bk = I
		bl = g
		bm = i
		bn = e
		by = ah
		bz = Q
		bA = ai
		bB = F
		bC = H
		goto d
	}
	ad = dq
	b0 = base.B2i32(dp&16415 != 16389)
	goto aU
aV:
	fS = kF
	goto aW
aX:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(h == 11) != 0 {
		goto cO
	}
cP:
	goto aY
cO:
	m.StepsLeft = b - 1
	Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		k = f
		l = j
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = b0
		t = I
		u = g
		v = i
		w = e
		y = ah
		z = Q
		A = ai
		B = F
		C = H
		x = 11
		goto a
	}
	goto cP
aZ:
	hJ = int64(*(*int32)(unsafe.Add(a, uint32(d+12))))
	if hJ < 0 {
		goto cQ
	}
	hK = hJ << 3
cR:
	P = base.B2i32(g == 0)
	E = hK
	goto a0
cQ:
	hK = -1
	goto cR
a1:
	if P != 0 {
		b6 = f
		au = ah
		Y = ai
		goto a6
	}
	fT = base.B2i32(uint64(E) < uint64(Q))
	if fT == 0 {
		goto cS
	}
	fV = fT
	hM = ah
	hN = ai
cT:
	dr = fV
	eM = hM
	eN = hN
	goto a2
cS:
	if G != 0 {
		goto cU
	}
	hL = H
cV:
	cV = hL - Q
	cW = E - Q
	fU = base.B2i32(uint64(cV) <= uint64(cW))
	if uint64(cV) <= uint64(cW) {
		f7 = fU
		b8 = j
		S = cV
		W = Q
		cX = cW
		goto a9
	}
	fV = fU
	hM = cV
	hN = cW
	goto cT
cU:
	hL = E
	goto cV
a3:
	aS = 0
	kL = m.G1
	if kL == 2 {
		goto cW
	}
	ae = j
	fW = aS
	fX = aS
	fY = aS
	fZ = aS
cX:
	kV = m.G1
	if kV == 2 {
		goto cY
	}
	aA = aS
cZ:
	k2 = m.G1
	if k2 == 0 {
		goto c0
	}
	b1 = fW
	aB = fX
	ds = fY
	dt = fZ
c1:
	k4 = m.G1
	f0 = 0
	if base.B2i32(k4 == f0)|base.B2i32(aA == f0) != 0 {
		goto c2
	}
	f1 = b1
c3:
	k7 = m.G1
	if k7 == 0 {
		goto c4
	}
	b2 = f1
c5:
	k9 = m.G1
	if base.B2i32(k9 == 0)|base.B2i32(aA == 1) != 0 {
		goto c6
	}
	du = b2
c7:
	lc = m.G1
	if lc != 0 {
		goto c8
	}
	b3 = base.B2i32(du == 0)
c9:
	ld = m.G1
	if ld == 0 {
		goto da
	}
	b4 = b3
db:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(aA == 2) != 0 {
		goto dc
	}
	aV = b4
dd:
	li = m.G1
	if li == 0 {
		goto de
	}
	b5 = ae
df:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(aA == 3) != 0 {
		goto dg
	}
dh:
	lm = m.G1
	if lm == 0 {
		goto di
	}
	dv = b5
	dw = aV
n:
	ln = m.G1
	if ln == 0 {
		goto dj
	}
	dx = dv
dk:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(aA == 4) != 0 {
		goto dl
	}
dm:
	lr = m.G1
	if lr == 0 {
		goto dn
	}
do:
	lB = m.G1
	if lB == 1 {
		k = dr
		l = j
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = eM
		z = Q
		A = eN
		B = E
		C = H
		x = 12
		goto a
	}
	goto a4
cW:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 20
	kP = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	kR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	kU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ae = kQ
	fW = kU
	fX = kR
	fY = kS
	fZ = kT
	goto cX
b:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = aY
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = dt
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 20
	goto do
cY:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	aA = k1
	goto cZ
c0:
	k3 = m.G0
	aU = k3 - 16
	m.G0 = aU
	b1 = aU + 12
	aB = aU
	ds = aU + 8
	dt = aU + 4
	goto c1
c2:
	m.StepsLeft = b - 1
	k5 = Fn6708(m, ae, b1, ds, dt)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		aW = ae
		aX = b1
		aY = 0
		goto b
	}
	f1 = k5
	goto c3
c4:
	k8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	b2 = k8
	goto c5
c6:
	m.StepsLeft = b - 1
	la = Fn7752(m, b2)
	a = m.M
	b = m.StepsLeft
	f2 = 1
	lb = m.G1
	if lb == f2 {
		aW = ae
		aX = b2
		aY = f2
		goto b
	}
	du = la
	goto c7
c8:
	b3 = du
	goto c9
da:
	if b3 != 0 {
		dv = ae
		dw = b3
		goto n
	}
	le = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	b4 = le
	goto db
dc:
	m.StepsLeft = b - 1
	lg = Fn7752(m, b4)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		aW = ae
		aX = b4
		aY = 2
		goto b
	}
	aV = lg
	goto dd
de:
	if aV == 0 {
		dv = ae
		dw = aV
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ae
	lj = *(*int32)(unsafe.Add(a, _consts[90]))
	b5 = lj
	goto df
dg:
	m.StepsLeft = b - 1
	Fn3887(m, b5, 16859037, aB)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		aW = b5
		aX = aV
		aY = 3
		goto b
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	lo = *(*int32)(unsafe.Add(a, _consts[90]))
	dx = lo
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn3887(m, dx, 16858960, 0)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		aW = dx
		aX = dw
		aY = 4
		goto b
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	lE = base.B2i32(uint64(E) < uint64(Y))
	if uint64(E) < uint64(Y) {
		ei = b6
		cy = lE
		cz = G
		cA = ad
		cB = D
		cC = P
		cD = I
		cE = g
		cF = i
		cG = e
		cZ = au
		c0 = Q
		bD = Y
		c1 = E
		c2 = H
		goto h
	}
	b7 = base.B2i32(Y == E)
	f3 = b7 & base.B2i32(b6 == 2)
	if f3 != 0 {
		ei = f3
		cy = b7
		cz = G
		cA = ad
		cB = D
		cC = P
		cD = I
		cE = g
		cF = i
		cG = e
		cZ = au
		c0 = Q
		bD = Y
		c1 = E
		c2 = H
		goto h
	}
	f4 = base.B2i32(uint64(E-Y) < uint64(au))
	if uint64(E-Y) < uint64(au) {
		hm = f4
		hn = b7
		ej = d
		ek = G
		el = ad
		aF = c
		em = h
		en = D
		eo = P
		ep = I
		eq = g
		er = i
		es = e
		c3 = au
		eV = Q
		c4 = Y
		eW = E
		eX = H
		goto bP
	}
	f5 = f4
	f6 = b7
	hO = Y
	goto a8
ba:
	b9 = f7
	goto bb
bc:
	if b9 != 0 {
		gi = b9
		goto bh
	}
	f8 = base.B2i32(D == 1)
	if D == 1 {
		hc = f8
		hd = b8
		he = G
		hf = ad
		hg = D
		hh = P
		hi = I
		hj = g
		hk = e
		hY = S
		hZ = cX
		h0 = E
		h1 = H
		goto bw
	}
	dy = f8
	goto bd
be:
	ca = 0
	lI = m.G1
	if lI == 2 {
		goto dp
	}
	a0 = D
	cY = 0
	f9 = ca
	ga = ca
dq:
	lQ = m.G1
	if lQ == 2 {
		goto dr
	}
	dz = ca
ds:
	lX = m.G1
	if lX == 0 {
		goto dt
	}
	cc = f9
	ap = ga
	gc = ca
du:
	l3 = m.G1
	if l3 == 0 {
		goto dv
	}
	cd = a0
dw:
	l4 = m.G1
	gd = 0
	if base.B2i32(l4 == gd)|base.B2i32(dz == gd) != 0 {
		goto dx
	}
dy:
	l6 = m.G1
	if l6 == 0 {
		goto dz
	}
	ge = cd
dA:
	l7 = m.G1
	if l7 == 0 {
		goto dB
	}
dC:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(dz == 1) != 0 {
		goto dD
	}
dE:
	ma = m.G1
	if ma == 0 {
		goto dF
	}
dG:
	mk = m.G1
	if mk == 1 {
		k = dy
		l = b8
		n = d
		o = G
		p = ad
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = cX
		B = E
		C = H
		x = 13
		goto a
	}
	goto bf
dp:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 20
	lM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = *(*int32)(unsafe.Add(a, uint32(cb)))
	pi = *(*int64)(unsafe.Add(a, uint32(cb)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	a0 = lN
	cY = pi
	f9 = lP
	ga = lO
	goto dq
o:
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = gh
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 4
	mg = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = gg
	*(*int64)(unsafe.Add(a, uint32(ce)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = cc
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 20
	goto dG
dr:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	dz = lW
	goto ds
dt:
	lY = m.G0
	gb = lY - 32
	m.G0 = gb
	lZ = *(*int32)(unsafe.Add(a, _consts[91]))
	cc = lZ
	ap = gb
	gc = base.B2i32(a0&1 == 0)
	goto du
dv:
	if gc != 0 {
		ge = a0
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = cY
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = a0 >> 1
	cd = ap + 16
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn3887(m, cc, 16881938, cd)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		gg = cd
		gh = 0
		goto o
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int64)(unsafe.Add(a, uint32(ap))) = cY
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn3887(m, cc, 16881909, ap)
	a = m.M
	b = m.StepsLeft
	gf = 1
	l9 = m.G1
	if l9 == gf {
		gg = ge
		gh = gf
		goto o
	}
	goto dE
dF:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	hP = int64(uint64(S+7) >> 3)
	gj = base.I32_wrap_i64(hP)
	X = gj
	cf = base.B2i32(uint32(gj) < 9)
	cg = c + 32
	av = hP
	goto bj
bk:
	if cf != 0 {
		cp = cf
		ab = cg
		goto g
	}
	if !(uint32(X) <= 1023) {
		ch = c + 60
		goto bl
	}
	gk = (X + 15) & -16
	gl = e - gk
	m.G0 = gl
	cp = gk
	ab = gl
	goto g
bm:
	aC = 0
	mp = m.G1
	if mp == 2 {
		goto dH
	}
	dA = ch
	a1 = X
	dB = aC
	gm = aC
	gn = aC
	ci = aC
	cj = aC
dI:
	mB = m.G1
	if mB == 2 {
		goto dJ
	}
	ck = aC
dK:
	mI = m.G1
	if mI == 0 {
		goto dL
	}
	cl = gm
	cm = gn
dM:
	mK = m.G1
	if mK == 0 {
		goto dN
	}
	cn = dA
dO:
	mM = m.G1
	gq = 0
	if base.B2i32(mM == gq)|base.B2i32(ck == gq) != 0 {
		goto dP
	}
dQ:
	mO = m.G1
	if mO == 0 {
		goto dR
	}
	a2 = cn
dS:
	mP = m.G1
	if mP == 0 {
		goto dT
	}
	co = cl
dU:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(ck == 1) != 0 {
		goto dV
	}
	aD = co
dW:
	mT = m.G1
	if mT == 0 {
		goto dX
	}
	dC = ci
	dD = cj
dY:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(ck == 2) != 0 {
		goto dZ
	}
	dE = a2
d0:
	mY = m.G1
	if mY == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m8 = m.G1
	if m8 == 1 {
		k = X
		l = ch
		n = d
		o = G
		p = cg
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 14
		goto a
	}
	gy = gx
	goto bn
dH:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 28
	mt = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(aq)))
	mv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	my = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	mz = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dA = mu
	a1 = mA
	dB = mv
	gm = mw
	gn = mx
	ci = my
	cj = mz
	goto dI
f:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = dJ
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dH
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = dI
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 28
	gx = 0
	goto p
dJ:
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE - 4
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	ck = mH
	goto dK
dL:
	mJ = m.G0
	gp = mJ - 16
	m.G0 = gp
	cl = base.B2i32(0 <= a1)
	cm = gp
	goto dM
dN:
	if cl != 0 {
		a2 = dA
		goto dS
	}
	mL = *(*int32)(unsafe.Add(a, _consts[29]))
	cn = mL
	goto dO
dP:
	gr = 0
	m.StepsLeft = b - 1
	Fn3887(m, cn, 16963171, gr)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		dF = cn
		dG = cl
		dH = ci
		dI = cj
		dJ = gr
		goto f
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	gs = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = gs
	co = gs
	goto dU
dV:
	gt = 0
	m.StepsLeft = b - 1
	mR = Fn4353(m, co, gt, 32794, 1610612736, gt, 16)
	a = m.M
	b = m.StepsLeft
	gu = 1
	mS = m.G1
	if mS == gu {
		dF = a2
		dG = co
		dH = ci
		dI = cj
		dJ = gu
		goto f
	}
	aD = mR
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn4363(m)
	a = m.M
	b = m.StepsLeft
	gv = aD + 12
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(gv))) = uint8(mU)
	gw = aD + 4
	*(*int64)(unsafe.Add(a, uint32(gw))) = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = aD
	dC = gv
	dD = gw
	goto dY
dZ:
	m.StepsLeft = b - 1
	mW = Fn4485(m, a1)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		dF = a2
		dG = aD
		dH = dC
		dI = dD
		dJ = 2
		goto f
	}
	dE = mW
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = a1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(dB)
	m.G0 = cm + 16
	gx = dE
	goto p
bo:
	a3 = 0
	na = m.G1
	if na == 2 {
		goto d2
	}
	a4 = D
	dK = ab
	dL = X
	dM = 1
	dN = a3
	dO = 66
	gz = a3
	dP = a3
	dQ = a3
d3:
	no = m.G1
	if no == 2 {
		goto d4
	}
	dR = a3
d5:
	nv = m.G1
	if nv == 0 {
		goto d6
	}
	ak = gz
d7:
	nx = m.G1
	gA = 0
	if base.B2i32(nx == gA)|base.B2i32(dR == gA) != 0 {
		goto d8
	}
	dT = a4
d9:
	nA = m.G1
	if nA == 0 {
		goto ea
	}
	cq = dT
	d0 = dP
	d1 = dQ
eb:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(dR == 1) != 0 {
		goto ec
	}
	gF = cq
ed:
	nG = m.G1
	if nG == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	nQ = m.G1
	if nQ == 1 {
		k = X
		l = cp
		n = d
		o = G
		p = ab
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 15
		goto a
	}
	cr = gK
	goto bp
d2:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 36
	ne = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(af)))
	ng = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nh = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ni = *(*int32)(unsafe.Add(a, uint32(af)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(af)+20))
	nk = *(*int32)(unsafe.Add(a, uint32(af)+24))
	nl = *(*int32)(unsafe.Add(a, uint32(af)+28))
	nm = *(*int32)(unsafe.Add(a, uint32(af)+32))
	nn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a4 = nf
	dK = nn
	dL = ng
	dM = nh
	dN = ni
	dO = nj
	gz = nk
	dP = nl
	dQ = nm
	goto d3
r:
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = gJ
	nJ = m.G2
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = nL + 4
	nM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(nM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = gG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = dO
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = gH
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = gI
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP + 36
	gK = 0
	goto q
d4:
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr - 4
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	dR = nu
	goto d5
d6:
	nw = m.G0
	dS = nw - 16
	m.G0 = dS
	*(*int32)(unsafe.Add(a, uint32(dS)+12)) = a4
	ak = dS
	goto d7
d8:
	m.StepsLeft = b - 1
	ny = Fn5989(m, a4)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		gG = a4
		gH = dP
		gI = dQ
		gJ = 0
		goto r
	}
	dT = ny
	goto d9
ea:
	gB = ak + 12
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(gB))) = dT
	gC = 1
	as = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if as&gC != 0 {
		goto ef
	}
	dV = *(*int32)(unsafe.Add(a, uint32(as)))
	if dV&8192 != 0 {
		goto eg
	}
	dW = -1
eh:
	if dV&16384 == 0 {
		goto ei
	}
	dX = int32(uint32(dV)>>15) & 511
	dY = dW
	dZ = as + 12
s:
	cq = dZ
	d0 = dX
	d1 = dY
	goto eb
ef:
	gD = 1
	dU = as >> 31
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = as>>(uint(gD)%32) ^ dU - dU
	dX = gC
	dY = dU | gD
	dZ = ak + 8
	goto s
eg:
	dW = 1
	goto eh
ei:
	nB = *(*int32)(unsafe.Add(a, uint32(as+12)))
	nC = *(*int32)(unsafe.Add(a, uint32(as+16)))
	dX = nB
	dY = dW
	dZ = nC
	goto s
ec:
	m.StepsLeft = b - 1
	nE = Fn3167(m, d1, cq, d0, dK, dL, dM, dN, dO)
	a = m.M
	b = m.StepsLeft
	gE = 1
	nF = m.G1
	if nF == gE {
		gG = cq
		gH = d0
		gI = d1
		gJ = gE
		goto r
	}
	gF = nE
	goto ed
ee:
	m.G0 = ak + 16
	gK = gF
	goto q
bq:
	if 1 < uint32(cr) {
		et = X
		eu = cr
		ev = d
		ew = G
		ex = ab
		ey = c
		ez = h
		cK = D
		eA = P
		eB = I
		eC = g
		eD = i
		eE = e
		c5 = S
		eY = W
		eZ = av
		e0 = E
		e1 = H
		goto i
	}
	cs = base.I32_wrap_i64(S) & 7
	if cs != 0 {
		goto ej
	}
	gL = X
ek:
	d3 = gL
	ct = cs
	goto br
ej:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(X+ab-1))))
	d2 = int32(uint32(nS) >> (uint(cs) % 32))
	if d2 != 0 {
		et = d2
		eu = cs
		ev = d
		ew = G
		ex = ab
		ey = c
		ez = h
		cK = D
		eA = P
		eB = I
		eC = g
		eD = i
		eE = e
		c5 = S
		eY = W
		eZ = av
		e0 = E
		e1 = H
		goto i
	}
	gL = d2
	goto ek
bs:
	m.StepsLeft = b - 1
	Fn7454(m, d)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		k = d3
		l = ct
		n = d
		o = G
		p = ab
		q = c
		r = D
		s = P
		t = I
		u = g
		v = i
		w = e
		y = S
		z = W
		A = av
		B = E
		C = H
		x = 16
		goto a
	}
	goto bt
bu:
	gM = d + 16
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if nW&32 != 0 {
		goto el
	}
	d4 = gM
em:
	bq = S + W
	if uint64(W) < uint64(bq) {
		goto en
	}
	gV = ct
	gW = G
	gX = D
	gY = P
	gZ = g
	g0 = e
	hR = S
	hS = E
	hT = H
eo:
	cw = c + 60
	n1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if n1 == 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = g2
	if g1 == g2 {
		goto t
	}
	g3 = g1 + 4
	n2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = 0
	m.StepsLeft = b - 1
	Fn4506(m, n2)
	a = m.M
	b = m.StepsLeft
t:
	g4 = cw
	g5 = gV
	g6 = gW
	g7 = gX
	g8 = gY
	g9 = d4
	ha = gZ
	hb = g0
	hU = hR
	hV = bq
	hW = hS
	hX = hT
	goto bv
el:
	nX = *(*int32)(unsafe.Add(a, uint32(gM)))
	d4 = nX
	goto em
en:
	hQ = bq - 1
	br = W
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int64(uint64(br) >> 3)
	if int64(uint64(hQ)>>3) != base.I64_extend32_s(eO) {
		goto eq
	}
	d5 = base.I32_wrap_i64(hQ) & 7
er:
	gN = base.I32_wrap_i64(br) & 7
	d6 = d5 - gN + 1
	bs = base.I64_extend_i32_u(d6) + br
	if i != 0 {
		goto es
	}
	eP = bq - bs
et:
	d7 = ab + base.I32_wrap_i64(int64(uint64(eP)>>3))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	gO = 7
	cu = base.I32_wrap_i64(eP) & gO
	gP = int32(uint32(nY) >> (uint(cu) % 32))
	if i != 0 {
		goto eu
	}
	cv = d5 ^ gO
ev:
	gQ = -1
	d8 = int32(int64(gQ<<(uint(d6)%32)) ^ int64(gQ))
	gR = base.I32_wrap_i64(eO)
	if 9 <= uint32(d6+cu) {
		goto ew
	}
	gS = gP
ex:
	gT = d4 + gR
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = int32(int64(gS&d8<<(uint(cv)%32)) | int64(n0&int32(int64(d8<<(uint(cv)%32))^int64(int32(-1)))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(gU)
	if uint64(bs) < uint64(bq) {
		br = bs
		goto ep
	}
	gV = gU
	gW = cv
	gX = d8
	gY = cu
	gZ = d7
	g0 = gR
	hR = bs
	hS = bs
	hT = eO
	goto eo
eq:
	d5 = 7
	goto er
es:
	eP = br - W
	goto et
eu:
	cv = gN
	goto ev
ew:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(d7+1))))
	gS = int32(int64(gP) | int64(nZ<<(uint(8-cu)%32)))
	goto ex
bx:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
by:
	m.StepsLeft = b - 1
	Fn8492(m, aE, 2, 3)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		k = aE
		l = a5
		n = d
		o = a6
		p = a7
		q = c
		r = a8
		s = a9
		t = ba
		u = bb
		v = bc
		w = bd
		y = bt
		z = bu
		A = bv
		B = bw
		C = bx
		x = 17
		goto a
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	n8 = *(*int32)(unsafe.Add(a, _consts[29]))
	cx = n8
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn3887(m, cx, 16882970, 0)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		k = cx
		l = d9
		n = d
		o = ea
		p = eb
		q = c
		r = ec
		s = ed
		t = ee
		u = ef
		v = eg
		w = eh
		y = eQ
		z = eR
		A = eS
		B = eT
		C = eU
		x = 18
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	Fn3997(m, d)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		k = be
		l = bf
		n = d
		o = bg
		p = bh
		q = c
		r = bi
		s = bj
		t = bk
		u = bl
		v = bm
		w = bn
		y = by
		z = bz
		A = bA
		B = bB
		C = bC
		x = 19
		goto a
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(c))) = bD
	og = *(*int32)(unsafe.Add(a, _consts[90]))
	cH = og
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn3887(m, cH, 16858862, c)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		k = cH
		l = cy
		n = d
		o = cz
		p = cA
		q = c
		r = cB
		s = cC
		t = cD
		u = cE
		v = cF
		w = cG
		y = cZ
		z = c0
		A = bD
		B = c1
		C = c2
		x = 20
		goto a
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = c3
	ol = *(*int32)(unsafe.Add(a, _consts[90]))
	cI = ol
	cJ = aF + 16
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn3887(m, cI, 16858892, cJ)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		k = cI
		l = cJ
		n = ej
		o = ek
		p = el
		q = aF
		r = en
		s = eo
		t = ep
		u = eq
		v = er
		w = es
		y = c3
		z = eV
		A = c4
		B = eW
		C = eX
		x = 21
		goto a
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	cL = 0
	oq = m.G1
	if oq == 2 {
		goto ey
	}
	bo = cK
	c6 = c5
	ho = cL
	hp = cL
ez:
	oy = m.G1
	if oy == 2 {
		goto eA
	}
	eF = cL
eB:
	oF = m.G1
	if oF == 0 {
		goto eC
	}
	cN = ho
	at = hp
	hr = cL
eD:
	oI = m.G1
	if oI == 0 {
		goto eE
	}
	cO = bo
eF:
	oJ = m.G1
	hs = 0
	if base.B2i32(oJ == hs)|base.B2i32(eF == hs) != 0 {
		goto eG
	}
eH:
	oL = m.G1
	if oL == 0 {
		goto eI
	}
	ht = cO
eJ:
	oM = m.G1
	if oM == 0 {
		goto eK
	}
eL:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(eF == 1) != 0 {
		goto eM
	}
eN:
	oP = m.G1
	if oP == 0 {
		goto eO
	}
eP:
	oZ = m.G1
	if oZ == 1 {
		k = et
		l = eu
		n = ev
		o = ew
		p = ex
		q = ey
		r = cK
		s = eA
		t = eB
		u = eC
		v = eD
		w = eE
		y = c5
		z = eY
		A = eZ
		B = e0
		C = e1
		x = 22
		goto a
	}
	goto bW
ey:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 20
	ou = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ou)))
	ov = *(*int32)(unsafe.Add(a, uint32(cM)))
	pj = *(*int64)(unsafe.Add(a, uint32(cM)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	bo = ov
	c6 = pj
	ho = ox
	hp = ow
	goto ez
u:
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = hw
	oS = m.G2
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oS))) = oU + 4
	oV = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = hv
	*(*int64)(unsafe.Add(a, uint32(cP)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(cP)+16)) = cN
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 20
	goto eP
eA:
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB - 4
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	eF = oE
	goto eB
eC:
	oG = m.G0
	hq = oG - 32
	m.G0 = hq
	oH = *(*int32)(unsafe.Add(a, _consts[91]))
	cN = oH
	at = hq
	hr = base.B2i32(bo&1 == 0)
	goto eD
eE:
	if hr != 0 {
		ht = bo
		goto eJ
	}
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = c6
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bo >> 1
	cO = at + 16
	goto eF
eG:
	m.StepsLeft = b - 1
	Fn3887(m, cN, 16881938, cO)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		hv = cO
		hw = 0
		goto u
	}
	goto eH
eI:
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	*(*int64)(unsafe.Add(a, uint32(at))) = c6
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn3887(m, cN, 16881909, at)
	a = m.M
	b = m.StepsLeft
	hu = 1
	oO = m.G1
	if oO == hu {
		hv = ht
		hw = hu
		goto u
	}
	goto eN
eO:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fR, fS, fT, fU, fV, d, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, aN, aO, aP, aQ, aR, bM, aS, aT, dA, aU, aV, f7, f8, f9 int32
	var ga, gb, gc, gd, h, ge, gf, at, aW, c, gg, dB, gh, gi, aX, gj int32
	var aY, au, P, Q, gk, dC, gl, gm, aZ, gn, dD, dE, bN, gp, dF, gq int32
	var gr, gs, gt, gu, bO, gv, dG, gw, gx, gy, gz, gA, gB, gC, dH, gD int32
	var dI, gE, a0, gF, dJ, dK, gG, gH, A, gI, dL, dM, dN, gJ, dO, gK int32
	var gL, gM, gN, gO, gP, gQ, bP, gR, gS, gT, bQ, gU, bR, gV, dP, gW int32
	var dQ, R, gX, a1, gY, a2, gZ, g0, dR, g1, dS, dT, bS, a3, av, aw int32
	var g2, a4, g3, dU, dV, bT, g4, dW, g5, g6, g7, g8, g9, bU, ha, dX int32
	var hb, hc, hd, he, hf, hg, hh, dY, hi, dZ, hj, a5, hk, d0, d1, hl int32
	var hm, B, hn, d2, d3, d4, ho, d5, hp, hq, hr, hs, ht, hu, hv, bV int32
	var hw, hx, hy, bW, hz, bX, hA, d6, hB, d7, ac, hC, a6, hD, bY, d8 int32
	var a7, a8, d9, ea, eb, ec, ed, bZ, b0, b1, hE, b2, hF, hG, hH, hI int32
	var hJ, a9, hK, hL, hM, hN, j, S, ee, ef, hO, hP, hQ, hR, hS, hT int32
	var hU, ax, hV, hW, b3, ba, bb, hX, eg, eh, ei, b4, hY, ej, hZ, h0 int32
	var b5, h1, u, bc, h2, ay, h3, h4, bd, h5, b6, h6, h7, b7, h8, ad int32
	var h9, ia, ib, b8, ic, id, ie, ek, b9, ig, be, bf, bg, bh, ih, ii int32
	var ij, ik, il, im, bi, in, io, ip, el, iq, em, en, ae, af, k, ir int32
	var ag, is, it, iu, iv, f, eo, ep, g, ca, iw, cb, ix, iy, iz, iA int32
	var iB, cc, iC, iD, iE, bj, ao, eq, iF, iG, iH, iI, iJ, iK, iL, er int32
	var iM, iN, es, ap, iO, et, iP, iQ, T, iR, eu, ev, iS, iT, cd, ew int32
	var bk, ce, az, cf, ex, ey, iU, cg, iV, ez, ch, iW, iX, iY, iZ, i0 int32
	var i1, ci, i2, i3, i4, eA, i5, bl, i6, bm, i7, aA, i8, i9, ja, jb int32
	var jc, C, jd, je, jf, jg, jh, ji, jj, jk, jl, aB, cj, ck, cl, cm int32
	var cn, eB, co, cp, jm, jn, jo, jp, jq, jr, js, cq, jt, ju, cr, U int32
	var jv, eC, jw, jx, cs, jy, eD, eE, ah, eF, ct, cu, cv, jz, jA, cw int32
	var cx, cy, bn, cz, cA, jB, jC, eG, jD, eH, jE, eI, eJ, eK, eL, jF int32
	var jG, jH, jI, jJ, jK, D, jL, jM, jN, eM, jO, v, jP, w, E, jQ int32
	var aC, V, jR, bo, jS, eN, eO, cB, jT, eP, jU, jV, jW, jX, jY, cC int32
	var jZ, eQ, j0, j1, j2, j3, j4, j5, j6, eR, j7, eS, j8, bp, j9, eT int32
	var eU, ka, kb, F, kc, eV, eW, eX, kd, eY, ke, kf, kg, kh, ki, kj int32
	var kk, cD, kl, km, kn, cE, ko, cF, kp, eZ, kq, e0, bq, kr, e1, cG int32
	var cH, cI, ks, br, kt, ku, kv, kw, kx, ky, G, kz, kA, kB, kC, kD int32
	var kE, kF, kG, kH, W, cJ, aD, cK, bs, cL, cM, cN, cO, kI, kJ, kK int32
	var kL, kM, kN, kO, bt, kP, e2, bu, kQ, kR, kS, kT, kU, bv, kV, kW int32
	var kX, kY, bw, cP, cQ, e3, kZ, k0, k1, k2, k3, k4, k5, e4, k6, k7 int32
	var k8, cR, cS, k9, e5, la, lb, e6, lc, ld, le, lf, lg, lh, li, bx int32
	var lj, lk, ll, e7, lm, H, ln, lo, cT, e8, e9, by, lp, lq, fa, lr int32
	var bz, ls, lt, cU, lu, fb, lv, lw, lx, ly, lz, fc, lA, lB, ai, aq int32
	var lC, lD, lE, lF, lG, lH, lI, fd, lJ, fe, lK, lL, ff, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, fg, lU, lV, lW, fh, lX, fi, lY, cV, cW, cX int32
	var cY, cZ, lZ, l7, l8, l9, ma, mb, I, mc, md, me, fj, mf, c0, mg int32
	var aE, c1, c2, c3, mh, c4, mi, mj, mk, ml, mm, J, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, c5, X, c6, aF, bA, c7, c8, c9, da, mw, mx int32
	var my, mz, mA, mB, mC, bB, mD, fk, bC, mE, mF, mG, mH, mI, bD, mJ int32
	var mK, mL, mM, bE, db, dc, fl, mN, mO, mP, mQ, mR, mS, mT, fm, mU int32
	var mV, mW, dd, de, mX, fn, mY, mZ, fo, m0, m1, m2, m3, m4, m5, m6 int32
	var bF, m7, m8, m9, fp, na, K, nb, nc, df, fq, fr, bG, nd, ne, fs int32
	var nf, bH, ng, nh, dg, ni, ft, nj, nk, nl, nm, nn, fu, no, np, aj int32
	var ar, nq, nr, ns, nt, nu, nv, nw, fv, nx, fw, ny, nz, fx, nA, nB int32
	var nC, nD, nE, nF, nG, nH, fy, nI, nJ, nK, fz, nL, fA, nM, dh, di int32
	var dj, dk, dl, nN, nO, nP, nQ, nR, nS, L, nT, nU, nV, fB, nW, fC int32
	var fD, nX, l, n, o, p, q, nY, nZ, n0, n1, n2, n3, e, n4, n5 int32
	var n6 int32
	var dm, n7, n8, n9, fE, aG, aH, dn, i, fF, oa, fG, ak, bI, bJ, aI int64
	var ob, oc, al, fH, fI, Y, do, as, od, fJ, aJ, x, y, bK, aK, oe int64
	var of, am, fK, fL, Z, dp, z, aL, dq, fM, dr, fN, N, fO, aa, bL int64
	var aM, og, oh, an, fP, fQ, ab, ds, dt, du, dv, dw, dx, dy, dz, r int64
	var s, t int64
	O = 0
	dm = 0
	fR = m.G1
	if fR == 2 {
		goto I
	}
	aN = l0
	aO = l1
	aP = l2
	aQ = l3
	aR = l4
	bM = l5
	aS = l6
	aT = O
	dA = O
	aU = O
	aV = O
	fE = dm
	aG = dm
	aH = dm
J:
	f7 = m.G1
	if f7 == 2 {
		goto K
	}
	h = O
L:
	ge = m.G1
	if ge == 0 {
		goto M
	}
	aW = bM
	c = dA
	i = fE
N:
	gg = m.G1
	dB = 0
	if base.B2i32(gg == dB)|base.B2i32(h == dB) != 0 {
		goto O
	}
	aX = aW
P:
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	aY = aX
	au = aT
	P = aU
	Q = aV
R:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
T:
	gm = m.G1
	if gm == 0 {
		goto U
	}
	aZ = aY
	ak = aG
	bI = aH
V:
	gn = m.G1
	if gn == 0 {
		goto W
	}
	bN = aZ
	aI = bI
X:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	bR = bN
Z:
	gV = m.G1
	if gV == 0 {
		R = bR
		as = aI
		goto o
	}
	dP = bR
	do = aI
aa:
	gW = m.G1
	if gW != 0 {
		goto ab
	}
	dQ = base.I32_wrap_i64(do)
ac:
	R = dQ
	as = do
o:
	gX = m.G1
	if gX != 0 {
		goto ad
	}
	a1 = base.B2i32(ak&1 == 0)
ae:
	gY = m.G1
	if gY == 0 {
		goto af
	}
	a2 = a1
ag:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(h == 3) != 0 {
		goto ah
	}
	fJ = ak
ai:
	dR = a2
	aJ = fJ
aj:
	g1 = m.G1
	if g1 == 0 {
		goto ak
	}
	bS = R
	a3 = dR
	av = P
	aw = Q
	x = aJ
	y = as
p:
	g2 = m.G1
	if g2 != 0 {
		goto al
	}
	a4 = base.B2i32(i&1 == 0)
am:
	g3 = m.G1
	if g3 == 0 {
		goto an
	}
	bT = a4
	aK = i
ao:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(h == 4) != 0 {
		goto ap
	}
	bX = bT
aq:
	hA = m.G1
	if hA == 0 {
		ac = bX
		z = aK
		goto q
	}
	d6 = bX
	dp = aK
ar:
	hB = m.G1
	if hB != 0 {
		goto as
	}
	d7 = base.I32_wrap_i64(dp)
at:
	ac = d7
	z = dp
q:
	hC = m.G1
	if hC != 0 {
		goto au
	}
	a6 = base.B2i32(ac&1 == 0)
av:
	hD = m.G1
	if hD == 0 {
		goto aw
	}
	bZ = a6
	b0 = av
	b1 = aw
ax:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(h == 5) != 0 {
		goto ay
	}
	em = ac
az:
	en = bZ
	ae = b0
	af = b1
	k = em
aA:
	ir = m.G1
	if ir != 0 {
		goto aB
	}
	ag = base.B2i32(k == 0)
aC:
	is = m.G1
	if is == 0 {
		goto aD
	}
	g = k
	ca = ag
aE:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(h == 6) != 0 {
		goto aF
	}
	bl = ca
aG:
	i6 = m.G1
	if i6 == 0 {
		goto aH
	}
	bm = bl
	aL = z
aI:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(h == 7) != 0 {
		goto aJ
	}
	v = bm
aK:
	jP = m.G1
	if jP == 0 {
		goto aL
	}
	w = g
	E = v
	N = aL
b:
	jQ = m.G1
	if jQ != 0 {
		goto aM
	}
	fO = base.I64_extend_i32_u(w)
aN:
	aC = w
	V = E
	aa = fO
e:
	jR = m.G1
	if jR != 0 {
		goto aO
	}
	bo = base.B2i32(aa&1 == 0)
aP:
	jS = m.G1
	if jS == 0 {
		goto aQ
	}
	cB = bo
	aM = aa
aR:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(h == 8) != 0 {
		goto aS
	}
	cF = cB
aT:
	kp = m.G1
	if kp == 0 {
		bq = cF
		dt = aM
		goto aU
	}
	eZ = cF
	ds = aM
aV:
	kq = m.G1
	if kq != 0 {
		goto aW
	}
	e0 = base.I32_wrap_i64(ds)
aX:
	bq = e0
	dt = ds
aU:
	kr = m.G1
	if base.B2i32(kr == 0)&base.B2i32(bq != 2) != 0 {
		aE = bq
		c1 = V
		c2 = ae
		c3 = af
		dx = dt
		dy = x
		dz = y
		goto r
	}
	e1 = bq
	cG = V
	cH = ae
	cI = af
	du = dt
	dv = x
	dw = y
aY:
	ks = m.G1
	if ks != 0 {
		goto aZ
	}
	br = c + 32
a0:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(h == 9) != 0 {
		goto a1
	}
	c0 = br
a2:
	mg = m.G1
	if mg == 0 {
		fD = c0
		goto a3
	}
	aE = c0
	c1 = cG
	c2 = cH
	c3 = cI
	dx = du
	dy = dv
	dz = dw
r:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(h == 10) != 0 {
		goto a4
	}
	fC = aE
a5:
	fD = fC
a3:
	nX = m.G1
	if nX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 68
	fV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n8 = *(*int64)(unsafe.Add(a, uint32(d)+44))
	n9 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = fW
	aO = f6
	aP = fX
	aQ = fY
	aR = fZ
	bM = f0
	aS = f1
	aT = f2
	dA = f3
	aU = f4
	aV = f5
	fE = n7
	aG = n8
	aH = n9
	goto J
a:
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = q
	n0 = m.G2
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = n2 + 4
	n3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = p
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 + 68
	m.StepsLeft = b
	return 0
K:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	h = gd
	goto L
M:
	gf = m.G0
	at = gf - 80
	m.G0 = at
	dn = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(at)+48)) = dn
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = dn
	aW = at + 24
	c = at
	i = dn
	goto N
O:
	m.StepsLeft = b - 1
	gh = Fn8120(m, aW)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		l = aW
		n = aT
		o = aU
		p = aV
		r = i
		s = aG
		t = aH
		q = 0
		goto a
	}
	aX = gh
	goto P
Q:
	if aX != 0 {
		bS = aX
		a3 = aT
		av = aU
		aw = aV
		x = aG
		y = aH
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	fF = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fF
	aY = c + 16
	au = c + 8
	P = c + 32
	Q = c + 72
	goto R
S:
	m.StepsLeft = b - 1
	Fn8114(m, aY, au, P, Q)
	a = m.M
	b = m.StepsLeft
	dC = 1
	gl = m.G1
	if gl == dC {
		l = aY
		n = au
		o = P
		p = Q
		r = i
		s = aG
		t = aH
		q = dC
		goto a
	}
	goto T
U:
	oa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	fG = *(*int64)(unsafe.Add(a, uint32(c)+72))
	aZ = base.B2i32(fG&1 == 0)
	ak = oa
	bI = fG
	goto V
W:
	if aZ != 0 {
		dP = aZ
		do = bI
		goto aa
	}
	bJ = bI >> 1
	dD = base.B2i32(2147483647 < uint64(bJ+1073741824))
	if dD != 0 {
		bN = dD
		aI = bJ
		goto X
	}
	dE = 1
	R = base.I32_wrap_i64(bJ)<<(uint(dE)%32) | dE
	as = bJ
	goto o
Y:
	dF = 0
	gq = m.G1
	if gq == 2 {
		goto a7
	}
	al = aI
	dG = dF
	fH = 0
a8:
	gw = m.G1
	if gw == 2 {
		goto a9
	}
	dH = dF
ba:
	gD = m.G1
	if gD == 0 {
		goto bb
	}
	a0 = dG
	Y = fH
bc:
	gF = m.G1
	dJ = 0
	if base.B2i32(gF == dJ)|base.B2i32(dH == dJ) != 0 {
		goto bd
	}
	A = a0
be:
	gI = m.G1
	if gI == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gU = m.G1
	if gU == 1 {
		l = bN
		n = au
		o = P
		p = Q
		r = i
		s = ak
		t = aI
		q = 2
		goto a
	}
	bR = bQ
	goto Z
a7:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 20
	gu = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gu)))
	ob = *(*int64)(unsafe.Add(a, uint32(bO)))
	oc = *(*int64)(unsafe.Add(a, uint32(bO)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	al = ob
	dG = gv
	fH = oc
	goto a8
bg:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int64)(unsafe.Add(a, uint32(bP))) = al
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(bP)+12)) = Y
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 20
	bQ = 0
	goto g
a9:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	dH = gC
	goto ba
bb:
	if !(uint64(al+1073741824) <= 2147483647) {
		fI = al >> 63
		gE = *(*int32)(unsafe.Add(a, _consts[28]))
		a0 = gE
		Y = fI ^ al - fI
		goto bc
	}
	dI = 1
	bQ = base.I32_wrap_i64(al)<<(uint(dI)%32) | dI
	goto g
bd:
	dK = 1
	m.StepsLeft = b - 1
	gG = Fn3147(m, a0, 2, dK)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == dK {
		goto bg
	}
	A = gG
	goto be
bf:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if dL&16384 != 0 {
		goto bh
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = Y
	if 4294967296 <= uint64(Y) {
		goto bi
	}
	dO = base.B2i32(base.I32_wrap_i64(Y) != 0)
bj:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dO
bk:
	if al < 0 {
		goto bl
	}
bm:
	bQ = A
	goto g
bh:
	*(*int64)(unsafe.Add(a, uint32(A+12))) = Y
	if base.I32_wrap_i64(Y) != 0 {
		goto bn
	}
	dM = 0
bo:
	if 4294967296 <= uint64(Y) {
		goto bp
	}
	dN = dM
bq:
	*(*int32)(unsafe.Add(a, uint32(A))) = dL&-16744449 | dN
	goto bk
bn:
	dM = 32768
	goto bo
bp:
	dN = 65536
	goto bq
bi:
	dO = 2
	goto bj
bl:
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = gK & -8193
	goto bm
ab:
	dQ = dP
	goto ac
ad:
	a1 = au
	goto ae
af:
	if a1 == 0 {
		dR = a1
		aJ = ak >> 1
		goto aj
	}
	a2 = base.I32_wrap_i64(ak)
	goto ag
ah:
	m.StepsLeft = b - 1
	od = Fn5819(m, a2)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		l = R
		n = a2
		o = P
		p = Q
		r = i
		s = ak
		t = as
		q = 3
		goto a
	}
	fJ = od
	goto ai
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	dS = base.B2i32(R&1 == 0)
	if R&1 == 0 {
		bS = R
		a3 = dS
		av = P
		aw = Q
		x = aJ
		y = as
		goto p
	}
	dT = R >> 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dT
	e1 = dT
	cG = dS
	cH = P
	cI = Q
	du = i
	dv = aJ
	dw = as
	goto aY
al:
	a4 = bS
	goto am
an:
	if a4 != 0 {
		d6 = a4
		dp = i
		goto ar
	}
	bK = i >> 1
	dU = base.B2i32(2147483647 < uint64(bK+1073741824))
	if dU != 0 {
		bT = dU
		aK = bK
		goto ao
	}
	dV = 1
	ac = base.I32_wrap_i64(bK)<<(uint(dV)%32) | dV
	z = bK
	goto q
ap:
	dW = 0
	g5 = m.G1
	if g5 == 2 {
		goto br
	}
	am = aK
	dX = dW
	fK = 0
bs:
	hb = m.G1
	if hb == 2 {
		goto bt
	}
	dY = dW
bu:
	hi = m.G1
	if hi == 0 {
		goto bv
	}
	a5 = dX
	Z = fK
bw:
	hk = m.G1
	d0 = 0
	if base.B2i32(hk == d0)|base.B2i32(dY == d0) != 0 {
		goto bx
	}
	B = a5
by:
	hn = m.G1
	if hn == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hz = m.G1
	if hz == 1 {
		l = bT
		n = a3
		o = av
		p = aw
		r = aK
		s = x
		t = y
		q = 4
		goto a
	}
	bX = bW
	goto aq
br:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 20
	g9 = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(g9)))
	oe = *(*int64)(unsafe.Add(a, uint32(bU)))
	of = *(*int64)(unsafe.Add(a, uint32(bU)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	am = oe
	dX = ha
	fK = of
	goto bs
bA:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = 0
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = am
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(bV)+12)) = Z
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 20
	bW = 0
	goto h
bt:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	dY = hh
	goto bu
bv:
	if !(uint64(am+1073741824) <= 2147483647) {
		fL = am >> 63
		hj = *(*int32)(unsafe.Add(a, _consts[28]))
		a5 = hj
		Z = fL ^ am - fL
		goto bw
	}
	dZ = 1
	bW = base.I32_wrap_i64(am)<<(uint(dZ)%32) | dZ
	goto h
bx:
	d1 = 1
	m.StepsLeft = b - 1
	hl = Fn3147(m, a5, 2, d1)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == d1 {
		goto bA
	}
	B = hl
	goto by
bz:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d2&16384 != 0 {
		goto bB
	}
	ho = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int64)(unsafe.Add(a, uint32(ho))) = Z
	if 4294967296 <= uint64(Z) {
		goto bC
	}
	d5 = base.B2i32(base.I32_wrap_i64(Z) != 0)
bD:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = d5
bE:
	if am < 0 {
		goto bF
	}
bG:
	bW = B
	goto h
bB:
	*(*int64)(unsafe.Add(a, uint32(B+12))) = Z
	if base.I32_wrap_i64(Z) != 0 {
		goto bH
	}
	d3 = 0
bI:
	if 4294967296 <= uint64(Z) {
		goto bJ
	}
	d4 = d3
bK:
	*(*int32)(unsafe.Add(a, uint32(B))) = d2&-16744449 | d4
	goto bE
bH:
	d3 = 32768
	goto bI
bJ:
	d4 = 65536
	goto bK
bC:
	d5 = 2
	goto bD
bF:
	hp = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = hp & -8193
	goto bG
as:
	d7 = d6
	goto at
au:
	a6 = a3
	goto av
aw:
	if a6 != 0 {
		eb = a6
		ec = av
		ed = aw
		goto s
	}
	bY = ac >> 1
	d8 = 1000000000
	a7 = base.I32_div_s(bY, d8)
	a8 = a7 * d8
	d9 = base.B2i32(bY != a8)
	if bY != a8 {
		eb = d9
		ec = a7
		ed = a8
		goto s
	}
	ea = 1
	en = d9
	ae = a7
	af = a8
	k = a7<<(uint(ea)%32) | ea
	goto aA
s:
	bZ = eb
	b0 = ec
	b1 = ed
	goto ax
ay:
	b2 = 0
	hF = m.G1
	if hF == 2 {
		goto bL
	}
	j = ac
	S = 2000000001
	ee = b2
	ef = b2
bM:
	hO = m.G1
	if hO == 2 {
		goto bN
	}
	ax = b2
bO:
	hV = m.G1
	if hV == 0 {
		goto bP
	}
	ba = ee
	bb = ef
bQ:
	hX = m.G1
	if hX == 0 {
		goto bR
	}
	b4 = ba
bS:
	hY = m.G1
	ej = 0
	if base.B2i32(hY == ej)|base.B2i32(ax == ej) != 0 {
		goto bT
	}
	b5 = S
bU:
	h1 = m.G1
	if h1 == 0 {
		b9 = b5
		goto t
	}
	u = b5
	bc = b4
i:
	h2 = m.G1
	if h2 != 0 {
		goto bV
	}
	ay = base.B2i32(u == 0)
bW:
	h3 = m.G1
	if h3 == 0 {
		goto bX
	}
	bd = u
bY:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(ax == 1) != 0 {
		goto bZ
	}
	b7 = bd
b0:
	h8 = m.G1
	if h8 == 0 {
		b9 = b7
		goto t
	}
	ad = b7
j:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(ax == 2) != 0 {
		goto b1
	}
	b8 = j
b2:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(ax == 3) != 0 {
		goto b3
	}
	ek = ad
b4:
	b9 = ek
t:
	ig = m.G1
	if ig == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iq = m.G1
	if iq == 1 {
		l = ac
		n = bZ
		o = b0
		p = b1
		r = z
		s = x
		t = y
		q = 5
		goto a
	}
	em = el
	goto az
bL:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 16
	hJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(a9)))
	hL = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	j = hK
	S = hN
	ee = hL
	ef = hM
	goto bM
f:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = bh
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bb
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 16
	el = 0
	goto u
bN:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	ax = hU
	goto bO
bP:
	hW = m.G0
	b3 = hW - 16
	m.G0 = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = S
	ba = base.B2i32(j == 0)
	bb = b3
	goto bQ
bR:
	if ba != 0 {
		u = S
		bc = ba
		goto i
	}
	eg = j & 3
	if eg != 0 {
		u = S
		bc = eg
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)))
	ei = base.B2i32(eh&31 != 14)
	if eh&31 != 14 {
		u = S
		bc = ei
		goto i
	}
	b4 = ei
	goto bS
bT:
	m.StepsLeft = b - 1
	hZ = Fn3399(m, j, S)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		be = j
		bf = S
		bg = b4
		bh = 0
		goto f
	}
	b5 = hZ
	goto bU
bV:
	ay = bc
	goto bW
bX:
	if ay != 0 {
		ad = u
		goto j
	}
	if u&3 != 0 {
		ad = u
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if h4&31 != 4 {
		ad = u
		goto j
	}
	bd = bb + 12
	goto bY
bZ:
	b6 = 1
	m.StepsLeft = b - 1
	h6 = Fn8603(m, j, 3729, b6, bd)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == b6 {
		be = j
		bf = bd
		bg = ay
		bh = b6
		goto f
	}
	b7 = h6
	goto b0
b1:
	m.StepsLeft = b - 1
	ia = Fn5983(m, j, 15, 16850819, 16831423)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		be = j
		bf = ad
		bg = ay
		bh = 2
		goto f
	}
	b8 = ia
	goto b2
b3:
	m.StepsLeft = b - 1
	id = Fn6770(m, b8, ad)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		be = b8
		bf = ad
		bg = ay
		bh = 3
		goto f
	}
	ek = id
	goto b4
b5:
	m.G0 = bb + 16
	el = b9
	goto u
aB:
	ag = en
	goto aC
aD:
	if ag != 0 {
		f = k
		goto k
	}
	if k&3 != 0 {
		f = k
		goto k
	}
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if it&31 != 15 {
		f = k
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if iu != 3 {
		w = k
		E = ag
		N = z
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f = iv
k:
	if f&1 != 0 {
		goto b6
	}
	if f == 0 {
		w = f
		E = ag
		N = z
		goto b
	}
	if f&2 != 0 {
		w = f
		E = ag
		N = z
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = base.B2i32(eo&31 != 10)
	if eo&31 != 10 {
		w = f
		E = ep
		N = z
		goto b
	}
	g = f
	ca = ep
	goto aE
b6:
	aC = f
	V = ag
	aa = base.I64_extend_i32_s(f)
	goto e
aF:
	cb = 0
	ix = m.G1
	if ix == 2 {
		goto b7
	}
	bj = g
	ao = cb
	eq = cb
b8:
	iF = m.G1
	if iF == 2 {
		goto b9
	}
	er = cb
ca:
	iM = m.G1
	if iM == 0 {
		goto cb
	}
	ap = eq
cc:
	iO = m.G1
	et = 0
	if base.B2i32(iO == et)|base.B2i32(er == et) != 0 {
		goto cd
	}
	T = bj
ce:
	iR = m.G1
	if iR == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i5 = m.G1
	if i5 == 1 {
		l = g
		n = ca
		o = ae
		p = af
		r = z
		s = x
		t = y
		q = 6
		goto a
	}
	bl = eA
	goto aG
b7:
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA - 12
	iB = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(iB)))
	iC = *(*int32)(unsafe.Add(a, uint32(cc)))
	iD = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	bj = iC
	ao = iE
	eq = iD
	goto b8
cg:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bj
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ap
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 12
	eA = 0
	goto v
b9:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	er = iL
	goto ca
cb:
	iN = m.G0
	es = iN - 16
	m.G0 = es
	ap = es
	goto cc
cd:
	m.StepsLeft = b - 1
	iP = Fn5989(m, bj)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		goto cg
	}
	T = iP
	goto ce
cf:
	if T&1 != 0 {
		goto ch
	}
	ev = *(*int32)(unsafe.Add(a, uint32(T)))
	if ev&16384 == 0 {
		goto ci
	}
	cd = T + 12
	ew = int32(uint32(ev)>>15) & 511
cj:
	bk = cd
	ce = ew<<2 + cd
ck:
	az = ce
	cf = bk - ce
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(az) <= uint32(bk) {
		goto cm
	}
	ex = 4
	ey = az - ex
	iU = *(*int32)(unsafe.Add(a, uint32(ey)))
	if iU == 0 {
		az = ey
		cf = cf + ex
		goto cl
	}
cm:
	if az == bk {
		goto cn
	}
	iV = *(*int32)(unsafe.Add(a, uint32(az-4)))
	ez = base.I32_clz(iV)
	if ao != 0 {
		goto co
	}
cp:
	ch = 0 - (cf + int32(uint32(ez)>>3))
w:
	m.G0 = ap + 16
	eA = ch
	goto v
ch:
	eu = T >> 31
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T>>1 ^ eu - eu
	bk = ap + 12
	ce = ap + 16
	goto ck
ci:
	iS = *(*int32)(unsafe.Add(a, uint32(T+16)))
	iT = *(*int32)(unsafe.Add(a, uint32(T+12)))
	cd = iS
	ew = iT
	goto cj
cn:
	cg = 0
	if ao == cg {
		ch = cg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ch = cg
	goto w
co:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez & 7
	goto cp
aH:
	if 8 < uint32(bl) {
		w = g
		E = bl
		N = z
		goto b
	}
	bm = c + 72
	aL = 1
	goto aI
aJ:
	aA = 0
	i8 = m.G1
	if i8 == 2 {
		goto cq
	}
	aB = g
	cj = bm
	ck = 1
	cl = 8
	cm = aA
	cn = 64
	eB = aA
	co = aA
	cp = aA
cr:
	jm = m.G1
	if jm == 2 {
		goto cs
	}
	cq = aA
ct:
	jt = m.G1
	if jt == 0 {
		goto cu
	}
	U = eB
cv:
	jv = m.G1
	eC = 0
	if base.B2i32(jv == eC)|base.B2i32(cq == eC) != 0 {
		goto cw
	}
	cs = aB
cx:
	jy = m.G1
	if jy == 0 {
		goto cy
	}
	bn = cs
	cz = co
	cA = cp
cz:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(cq == 1) != 0 {
		goto cA
	}
	eH = bn
cB:
	jE = m.G1
	if jE == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	jO = m.G1
	if jO == 1 {
		l = g
		n = bm
		o = ae
		p = af
		r = aL
		s = x
		t = y
		q = 7
		goto a
	}
	v = eM
	goto aK
cq:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 36
	jc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(C)))
	je = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(C)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(C)+28))
	jk = *(*int32)(unsafe.Add(a, uint32(C)+32))
	jl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aB = jd
	cj = jl
	ck = je
	cl = jf
	cm = jg
	cn = jh
	eB = ji
	co = jj
	cp = jk
	goto cr
y:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = eL
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = eK
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 36
	eM = 0
	goto x
cs:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	cq = js
	goto ct
cu:
	ju = m.G0
	cr = ju - 16
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = aB
	U = cr
	goto cv
cw:
	m.StepsLeft = b - 1
	jw = Fn5989(m, aB)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		eI = aB
		eJ = co
		eK = cp
		eL = 0
		goto y
	}
	cs = jw
	goto cx
cy:
	eD = U + 12
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = eD
	*(*int32)(unsafe.Add(a, uint32(eD))) = cs
	eE = 1
	ah = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if ah&eE != 0 {
		goto cD
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cu&8192 != 0 {
		goto cE
	}
	cv = -1
cF:
	if cu&16384 == 0 {
		goto cG
	}
	cw = int32(uint32(cu)>>15) & 511
	cx = cv
	cy = ah + 12
z:
	bn = cy
	cz = cw
	cA = cx
	goto cz
cD:
	eF = 1
	ct = ah >> 31
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ah>>(uint(eF)%32) ^ ct - ct
	cw = eE
	cx = ct | eF
	cy = U + 8
	goto z
cE:
	cv = 1
	goto cF
cG:
	jz = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	jA = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	cw = jz
	cx = cv
	cy = jA
	goto z
cA:
	m.StepsLeft = b - 1
	jC = Fn3167(m, cA, bn, cz, cj, ck, cl, cm, cn)
	a = m.M
	b = m.StepsLeft
	eG = 1
	jD = m.G1
	if jD == eG {
		eI = bn
		eJ = cz
		eK = cA
		eL = eG
		goto y
	}
	eH = jC
	goto cB
cC:
	m.G0 = U + 16
	eM = eH
	goto x
aL:
	switch v + 1 {
	case 0:
		goto cH
	case 1:
		aC = g
		V = v
		aa = aL
		goto e
	default:
	}
	if v != 1 {
		w = g
		E = v
		N = aL
		goto b
	}
	dr = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if 4611686018427387903 < uint64(dr) {
		w = g
		E = v
		N = dr
		goto b
	}
	fN = 1
	aC = g
	V = v
	aa = dr<<(uint(fN)%64) | fN
	goto e
cH:
	dq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if 4611686018427387904 < uint64(dq) {
		w = g
		E = v
		N = dq
		goto b
	}
	fM = 1
	aC = g
	V = v
	aa = fM - dq<<(uint(fM)%64)
	goto e
aM:
	fO = N
	goto aN
aO:
	bo = aC
	goto aP
aQ:
	if bo != 0 {
		eZ = bo
		ds = aa
		goto aV
	}
	bL = aa >> 1
	eN = base.B2i32(2147483647 < uint64(bL+1073741824))
	if eN != 0 {
		cB = eN
		aM = bL
		goto aR
	}
	eO = 1
	aE = base.I32_wrap_i64(bL)<<(uint(eO)%32) | eO
	c1 = V
	c2 = ae
	c3 = af
	dx = bL
	dy = x
	dz = y
	goto r
aS:
	eP = 0
	jU = m.G1
	if jU == 2 {
		goto cI
	}
	an = aM
	eQ = eP
	fP = 0
cJ:
	j0 = m.G1
	if j0 == 2 {
		goto cK
	}
	eR = eP
cL:
	j7 = m.G1
	if j7 == 0 {
		goto cM
	}
	bp = eQ
	ab = fP
cN:
	j9 = m.G1
	eT = 0
	if base.B2i32(j9 == eT)|base.B2i32(eR == eT) != 0 {
		goto cO
	}
	F = bp
cP:
	kc = m.G1
	if kc == 0 {
		goto cQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ko = m.G1
	if ko == 1 {
		l = cB
		n = V
		o = ae
		p = af
		r = aM
		s = x
		t = y
		q = 8
		goto a
	}
	cF = cE
	goto aT
cI:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 20
	jY = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(jY)))
	og = *(*int64)(unsafe.Add(a, uint32(cC)))
	oh = *(*int64)(unsafe.Add(a, uint32(cC)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	an = og
	eQ = jZ
	fP = oh
	goto cJ
cR:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = 0
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = an
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(cD)+12)) = ab
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 20
	cE = 0
	goto l
cK:
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 - 4
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	eR = j6
	goto cL
cM:
	if !(uint64(an+1073741824) <= 2147483647) {
		fQ = an >> 63
		j8 = *(*int32)(unsafe.Add(a, _consts[28]))
		bp = j8
		ab = fQ ^ an - fQ
		goto cN
	}
	eS = 1
	cE = base.I32_wrap_i64(an)<<(uint(eS)%32) | eS
	goto l
cO:
	eU = 1
	m.StepsLeft = b - 1
	ka = Fn3147(m, bp, 2, eU)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == eU {
		goto cR
	}
	F = ka
	goto cP
cQ:
	eV = *(*int32)(unsafe.Add(a, uint32(F)))
	if eV&16384 != 0 {
		goto cS
	}
	kd = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int64)(unsafe.Add(a, uint32(kd))) = ab
	if 4294967296 <= uint64(ab) {
		goto cT
	}
	eY = base.B2i32(base.I32_wrap_i64(ab) != 0)
cU:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = eY
cV:
	if an < 0 {
		goto cW
	}
cX:
	cE = F
	goto l
cS:
	*(*int64)(unsafe.Add(a, uint32(F+12))) = ab
	if base.I32_wrap_i64(ab) != 0 {
		goto cY
	}
	eW = 0
cZ:
	if 4294967296 <= uint64(ab) {
		goto c0
	}
	eX = eW
c1:
	*(*int32)(unsafe.Add(a, uint32(F))) = eV&-16744449 | eX
	goto cV
cY:
	eW = 32768
	goto cZ
c0:
	eX = 65536
	goto c1
cT:
	eY = 2
	goto cU
cW:
	ke = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ke & -8193
	goto cX
aW:
	e0 = eZ
	goto aX
aZ:
	br = e1
	goto a0
a1:
	ku = m.G1
	if ku == 2 {
		goto c2
	}
	W = aO
	cJ = O
	aD = aN
	cK = O
	bs = aP
	cL = aQ
	cM = aR
	cN = br
	cO = aS
c3:
	kI = m.G1
	if kI == 2 {
		goto c4
	}
	bt = O
c5:
	kP = m.G1
	e2 = 0
	if base.B2i32(kP == e2)|base.B2i32(bt == e2) != 0 {
		goto c6
	}
	H = cJ
c7:
	ln = m.G1
	if ln == 0 {
		goto c8
	}
	by = cK
c9:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(bt == 1) != 0 {
		goto da
	}
	bz = aD
db:
	ls = m.G1
	if ls == 0 {
		goto dc
	}
	cU = W
dd:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(bt == 2) != 0 {
		goto de
	}
	fi = bz
df:
	lY = m.G1
	if lY == 0 {
		fj = fi
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mf = m.G1
	if mf == 1 {
		l = br
		n = cG
		o = cH
		p = cI
		r = du
		s = dv
		t = dw
		q = 9
		goto a
	}
	c0 = fj
	goto a2
c2:
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx - 36
	ky = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(G)))
	kA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(G)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	kE = *(*int32)(unsafe.Add(a, uint32(G)+24))
	kF = *(*int32)(unsafe.Add(a, uint32(G)+28))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+32))
	kH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	W = kH
	cJ = kG
	aD = kz
	cK = kF
	bs = kA
	cL = kB
	cM = kC
	cN = kD
	cO = kE
	goto c3
m:
	lZ = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cZ
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cO
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = cY
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = cW
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 36
	fj = 0
	goto A
c4:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 4
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	bt = kO
	goto c5
c6:
	bu = 0
	kQ = m.G1
	if kQ == 2 {
		goto dg
	}
	bw = bu
	cP = bu
	cQ = bs
	e3 = bu
dh:
	kZ = m.G1
	if kZ == 2 {
		goto di
	}
	e4 = bu
dj:
	k6 = m.G1
	if k6 == 0 {
		goto dk
	}
	cR = cQ
	cS = e3
dl:
	k9 = m.G1
	e5 = 0
	if base.B2i32(k9 == e5)|base.B2i32(e4 == e5) != 0 {
		goto dm
	}
	e6 = bw
dn:
	lc = m.G1
	if lc == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lm = m.G1
	if lm == 1 {
		cV = W
		cW = cJ
		cX = aD
		cY = cK
		cZ = 0
		goto m
	}
	H = e7
	goto c7
dg:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(bv)))
	kW = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = kV
	cP = kW
	cQ = kX
	e3 = kY
	goto dh
dp:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = 0
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cS
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 16
	e7 = 0
	goto B
di:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	e4 = k5
	goto dj
dk:
	k7 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	k8 = Fn3458(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = k8
	cS = k7
	goto dl
dm:
	m.StepsLeft = b - 1
	la = Fn7442(m, cS, bw, cP, cR)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		goto dp
	}
	e6 = la
	goto dn
do:
	e7 = e6
	goto B
c8:
	if H == 0 {
		goto C
	}
	if H&3 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 0
C:
	lo = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = lo & -3145729
	cT = W << 20
	if cT != 0 {
		goto dq
	}
	e8 = 1024
dr:
	if uint32(cT) < uint32(W) {
		goto ds
	}
	e9 = e8
dt:
	by = e9
	goto c9
dq:
	e8 = cT
	goto dr
ds:
	e9 = W
	goto dt
da:
	m.StepsLeft = b - 1
	lq = Fn8097(m, H, aD, W, bs, cL, cM, 2, cN, cO, by)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lr = m.G1
	if lr == fa {
		cV = W
		cW = H
		cX = aD
		cY = by
		cZ = fa
		goto m
	}
	bz = lq
	goto db
dc:
	lt = *(*int32)(unsafe.Add(a, _consts[27]))
	cU = lt
	goto dd
de:
	fb = 0
	lv = m.G1
	if lv == 2 {
		goto du
	}
	ai = bz
	aq = cU
dv:
	lC = m.G1
	if lC == 2 {
		goto dw
	}
	fd = fb
dx:
	lJ = m.G1
	if lJ != 0 {
		goto dy
	}
	fe = base.B2i32(ai == 0)
dz:
	lK = m.G1
	if lK == 0 {
		goto dA
	}
dB:
	lL = m.G1
	ff = 0
	if base.B2i32(lL == ff)|base.B2i32(fd == ff) != 0 {
		goto dC
	}
c:
	lN = m.G1
	if lN == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lX = m.G1
	if lX == 1 {
		cV = cU
		cW = H
		cX = bz
		cY = by
		cZ = 2
		goto m
	}
	fi = fh
	goto df
du:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 8
	lz = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(lz)))
	lA = *(*int32)(unsafe.Add(a, uint32(fc)))
	lB = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	ai = lA
	aq = lB
	goto dv
dE:
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = 0
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 4
	lT = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = ai
	*(*int32)(unsafe.Add(a, uint32(fg)+4)) = aq
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW + 8
	fh = 0
	goto D
dw:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	fd = lI
	goto dx
dy:
	fe = fb
	goto dz
dA:
	if fe != 0 {
		goto c
	}
	if ai&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = aq
	if aq == 0 {
		goto c
	}
	if aq&3 != 0 {
		goto c
	}
	goto dB
dC:
	m.StepsLeft = b - 1
	Fn4361(m, ai, aq)
	a = m.M
	b = m.StepsLeft
	lM = m.G1
	if lM == 1 {
		goto dE
	}
	goto c
dD:
	fh = ai
	goto D
a4:
	c4 = 0
	mi = m.G1
	if mi == 2 {
		goto dF
	}
	c5 = c4
	X = aO
	c6 = c4
	aF = aN
	bA = aP
	c7 = aQ
	c8 = aR
	c9 = aE
	da = aS
dG:
	mw = m.G1
	if mw == 2 {
		goto dH
	}
	bB = c4
dI:
	mD = m.G1
	fk = 0
	if base.B2i32(mD == fk)|base.B2i32(bB == fk) != 0 {
		goto dJ
	}
	K = c6
dK:
	nb = m.G1
	if nb == 0 {
		goto dL
	}
	bG = c5
dM:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(bB == 1) != 0 {
		goto dN
	}
	bH = aF
dO:
	ng = m.G1
	if ng == 0 {
		goto dP
	}
	dg = X
dQ:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(bB == 2) != 0 {
		goto dR
	}
	fA = bH
dS:
	nM = m.G1
	if nM == 0 {
		fB = fA
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nW = m.G1
	if nW == 1 {
		l = aE
		n = c1
		o = c2
		p = c3
		r = dx
		s = dy
		t = dz
		q = 10
		goto a
	}
	fC = fB
	goto a5
dF:
	mj = m.G2
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = ml - 36
	mm = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(J)))
	mo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	mq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	mr = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(J)+24))
	mt = *(*int32)(unsafe.Add(a, uint32(J)+28))
	mu = *(*int32)(unsafe.Add(a, uint32(J)+32))
	mv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c5 = mt
	X = mv
	c6 = mu
	aF = mn
	bA = mo
	c7 = mp
	c8 = mq
	c9 = mr
	da = ms
	goto dG
n:
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = dl
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR + 4
	nS = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(nS)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = dh
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = dj
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV + 36
	fB = 0
	goto E
dH:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	bB = mC
	goto dI
dJ:
	bC = 0
	mE = m.G1
	if mE == 2 {
		goto dT
	}
	bE = bC
	db = bC
	dc = bA
	fl = bC
dU:
	mN = m.G1
	if mN == 2 {
		goto dV
	}
	fm = bC
dW:
	mU = m.G1
	if mU == 0 {
		goto dX
	}
	dd = dc
	de = fl
dY:
	mX = m.G1
	fn = 0
	if base.B2i32(mX == fn)|base.B2i32(fm == fn) != 0 {
		goto dZ
	}
	fo = bE
d0:
	m0 = m.G1
	if m0 == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	na = m.G1
	if na == 1 {
		dh = c5
		di = X
		dj = c6
		dk = aF
		dl = 0
		goto n
	}
	K = fp
	goto dK
dT:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 16
	mI = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	mK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = mJ
	db = mK
	dc = mL
	fl = mM
	goto dU
d2:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = 0
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = de
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 16
	fp = 0
	goto F
dV:
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ - 4
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	fm = mT
	goto dW
dX:
	mV = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	mW = Fn3458(m, dc)
	a = m.M
	b = m.StepsLeft
	dd = mW
	de = mV
	goto dY
dZ:
	m.StepsLeft = b - 1
	mY = Fn7442(m, de, bE, db, dd)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == 1 {
		goto d2
	}
	fo = mY
	goto d0
d1:
	fp = fo
	goto F
dL:
	if K == 0 {
		goto G
	}
	if K&3 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 0
G:
	nc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = nc & -3145729
	df = X << 20
	if df != 0 {
		goto d3
	}
	fq = 1024
d4:
	if uint32(df) < uint32(X) {
		goto d5
	}
	fr = fq
d6:
	bG = fr
	goto dM
d3:
	fq = df
	goto d4
d5:
	fr = X
	goto d6
dN:
	m.StepsLeft = b - 1
	ne = Fn8097(m, K, aF, X, bA, c7, c8, c9, 0, da, bG)
	a = m.M
	b = m.StepsLeft
	fs = 1
	nf = m.G1
	if nf == fs {
		dh = bG
		di = X
		dj = K
		dk = aF
		dl = fs
		goto n
	}
	bH = ne
	goto dO
dP:
	nh = *(*int32)(unsafe.Add(a, _consts[27]))
	dg = nh
	goto dQ
dR:
	ft = 0
	nj = m.G1
	if nj == 2 {
		goto d7
	}
	aj = bH
	ar = dg
d8:
	nq = m.G1
	if nq == 2 {
		goto d9
	}
	fv = ft
ea:
	nx = m.G1
	if nx != 0 {
		goto eb
	}
	fw = base.B2i32(aj == 0)
ec:
	ny = m.G1
	if ny == 0 {
		goto ed
	}
ee:
	nz = m.G1
	fx = 0
	if base.B2i32(nz == fx)|base.B2i32(fv == fx) != 0 {
		goto ef
	}
d:
	nB = m.G1
	if nB == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nL = m.G1
	if nL == 1 {
		dh = bG
		di = dg
		dj = K
		dk = bH
		dl = 2
		goto n
	}
	fA = fz
	goto dS
d7:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 8
	nn = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(fu)))
	np = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	aj = no
	ar = np
	goto d8
eh:
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = 0
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 4
	nH = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aj
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = ar
	nI = m.G2
	nJ = m.G2
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	*(*int32)(unsafe.Add(a, uint32(nI))) = nK + 8
	fz = 0
	goto H
d9:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 4
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	fv = nw
	goto ea
eb:
	fw = ft
	goto ec
ed:
	if fw != 0 {
		goto d
	}
	if aj&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = ar
	if ar == 0 {
		goto d
	}
	if ar&3 != 0 {
		goto d
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn4361(m, aj, ar)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		goto eh
	}
	goto d
eg:
	fz = aj
	goto H
a6:
	m.G0 = c + 80
	m.StepsLeft = b
	return fD
}
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, fZ, f0, f1, f2, f3, w, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, c, f, F, d, a7, an, dm, ao, G, O, H int32
	var dn, V, ap, gi, gj, gk, gl, gm, gn, gp, g, gq, do, dp, b0, aq int32
	var gr, dq, gs, gt, gu, gv, gw, dr, gx, gy, ds, a8, gz, gA, gB, gC int32
	var gD, gE, gF, b1, gG, gH, dt, b2, gI, du, b3, gJ, gK, gL, gM, gN int32
	var dv, gO, gP, dw, dx, gQ, gR, gS, gT, gU, gV, gW, dy, gX, gY, dz int32
	var gZ, a9, ba, g0, g1, dA, bb, g2, dB, g3, g4, dC, b4, g5, g6, g7 int32
	var g8, g9, ha, hb, dD, hc, hd, he, dE, hf, ar, hg, hh, hi, hj, hk int32
	var dF, hl, dG, dH, hm, hn, ho, hp, hq, hr, dI, hs, ht, hu, hv, hw int32
	var hx, aJ, hy, hz, b5, hA, hB, hC, hD, hE, dJ, hF, hG, dK, dL, hH int32
	var hI, hJ, hK, hL, hM, hN, dM, hO, hP, dN, hQ, bc, bd, hR, hS, dO int32
	var be, hT, dP, hU, hV, dQ, b6, hW, hX, hY, hZ, h0, h1, h2, dR, h3 int32
	var h4, h5, dS, dT, h6, W, h7, h8, dU, b7, b8, b9, h9, ia, ib, dV int32
	var ca, bf, ic, dW, aK, v, id, dX, ie, as, ig, ih, ii, ij, ik, at int32
	var il, im, in, io, ip, iq, cb, bg, cc, dY, dZ, d0, ir, is, it, iu int32
	var iv, iw, ix, d1, iy, iz, cd, iA, iB, d2, d3, bh, ce, cf, cg, ch int32
	var iC, d4, d5, iD, iE, d6, iF, iG, iH, iI, iJ, iK, iL, au, iM, iN int32
	var iO, d7, iP, d8, x, iQ, d9, ea, eb, ec, ed, u, iR, ci, cj, ee int32
	var ck, ef, eg, aL, eh, cl, X, bi, iS, av, bj, bk, bl, ei, iT, ej int32
	var ek, aM, el, em, en, iU, eo, ep, eq, cm, er, iV, es, et, eu, ev int32
	var iW, ae, ew, ex, iX, cn, co, iY, iZ, i0, ey, aN, Y, i1, ez, cp int32
	var i2, eA, i3, i4, i5, i6, i7, aO, i8, i9, ja, jb, jc, af, ag, cq int32
	var cr, eB, jd, je, jf, jg, jh, ji, jj, cs, jk, eC, jl, ct, eD, jm int32
	var eE, jn, eF, eG, eH, bm, cu, cv, jo, eI, jp, jq, bn, jr, eJ, js int32
	var jt, eK, eL, ju, jv, jw, jx, jy, jz, aP, jA, jB, jC, eM, jD, eN int32
	var L, ah, cw, bo, ai, eO, jE, bp, jF, jG, jH, aw, jI, bq, jJ, cx int32
	var cy, jK, jL, aQ, jM, eP, ax, N, aj, eQ, I, jN, eR, jO, br, bs int32
	var J, jP, bt, cz, eS, eT, bu, bv, jQ, jR, jS, cA, jT, y, bw, Z int32
	var jU, bx, jV, cB, cC, jW, jX, by, jY, eU, ay, eV, cD, cE, jZ, eW int32
	var aa, bz, cF, eX, eY, eZ, e0, j0, bA, e1, j1, e2, e3, e, P, Q int32
	var z, B, C, D, j2, j3, aR, j4, j5, cG, j6, j7, j8, j9, ka, e4 int32
	var kb, kc, e5, e6, kd, ke, kf, kg, kh, ki, kj, e7, kk, kl, e8, km int32
	var bB, bC, kn, ko, e9, bD, kp, fa, kq, kr, fb, cH, ks, kt, ku, kv int32
	var kw, kx, ky, fc, kz, kA, kB, fd, kC, R, kD, kE, fe, cI, cJ, cK int32
	var kF, kG, kH, ff, cL, cM, S, kI, cN, kJ, bE, ak, az, kK, cO, cP int32
	var kL, kM, aA, kN, fg, cQ, kO, cR, fh, cS, fi, kP, bF, kQ, cT, kR int32
	var kS, fj, aS, kT, kU, kV, fk, fl, fm, fn, kW, fo, fp, K, cU, aT int32
	var ab, aB, aC, aD, T, aE, kX, kY, aU, kZ, k0, cV, k1, k2, k3, k4 int32
	var k5, fq, k6, k7, fr, fs, k8, k9, la, lb, lc, ld, le, ft, lf, lg int32
	var fu, lh, bG, bH, li, lj, fv, bI, lk, fw, ll, lm, fx, cW, ln, lo int32
	var lp, lq, lr, ls, lt, fy, lu, lv, lw, fz, lx, ac, ly, lz, lA, lB int32
	var lC, lD, fA, cX, aV, lE, lF, bJ, bK, lG, cY, lH, lI, lJ, lK, lL int32
	var aF, lM, lN, lO, lP, lQ, lR, cZ, ad, c0, bL, c1, fB, lS, lT, lU int32
	var lV, lW, lX, lY, c2, lZ, fC, bM, c3, l4, fD, l5, c4, fE, l6, c5 int32
	var c6, l7, fF, l8, l9, aW, U, ma, aG, mb, mc, md, fG, al, c7, c8 int32
	var me, fH, mf, aX, mg, c9, mh, fI, fJ, fK, fL, mi, mj, mk, ml, mm int32
	var mn, aH, mo, mp, mq, mr, ms, bN, bO, bP, aY, aZ, bQ, bR, bS, a0 int32
	var bT, mt, a1, mu, mv, mw, mx, my, a2, mz, mA, mB, mC, mD, da, a3 int32
	var fM, fN, fO, mE, mF, mG, mH, mI, mJ, mK, bU, mL, mM, fP, mN, am int32
	var db, mO, a4, mP, dc, fQ, mQ, dd, de, bV, fR, mR, bW, a5, mS, fS int32
	var mT, mU, df, mV, bX, fT, mW, bY, mX, mY, fU, mZ, fV, fW, m0, m1 int32
	var m2, m3, m4, m5, dg, dh, di, m6, m7, m8, m9, na, nb, a6, nc, nd int32
	var ne, nf, aI, dj, ng, dk, fX, nh, dl, bZ, fY, ni, h, i, j, k int32
	var l, n, o, p, q, r, s, t, nj, nk, nl, nm, nn, no, A, np int32
	var nq, nr int32
	var ns int64
	_, _, _ = hk, mY, m3
	E = 0
	fZ = m.G1
	if fZ == 2 {
		goto ac
	}
	c = l0
	f = l1
	F = l2
	d = l3
	a7 = E
	an = E
	dm = E
	ao = E
	G = E
	O = E
	H = E
	dn = E
	V = E
	ap = E
ad:
	gi = m.G1
	if gi == 2 {
		goto ae
	}
	g = E
af:
	gq = m.G1
	if gq == 0 {
		goto ag
	}
	b0 = dm
	aq = dn
ah:
	gr = m.G1
	dq = 0
	if base.B2i32(gr == dq)|base.B2i32(g == dq) != 0 {
		goto ai
	}
aj:
	hw = m.G1
	if hw == 0 {
		goto ak
	}
	aJ = b0
al:
	hy = m.G1
	if hy|aJ == 0 {
		ca = aJ
		bf = c + 16
		goto u
	}
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 1) != 0 {
		goto am
	}
	W = a7
an:
	h7 = m.G1
	if h7 == 0 {
		goto ao
	}
	b9 = aJ
ap:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(g == 2) != 0 {
		goto aq
	}
	dV = W
ar:
	ca = b9
	bf = dV
u:
	ic = m.G1
	if ic == 0 {
		goto as
	}
	aK = bf
	v = ca
at:
	id = m.G1
	if aK != 0 {
		goto au
	}
	dX = 1
av:
	if dX != 0 {
		goto aw
	}
	x = aK
ax:
	iQ = m.G1
	if iQ == 0 {
		goto ay
	}
	ec = an
	ed = ao
	u = ap
az:
	iR = m.G1
	if iR == 0 {
		goto aA
	}
	cl = ec
	X = ed
	bi = V
aB:
	iS = m.G1
	if iS == 0 {
		goto aC
	}
	cn = cl
	co = bi
aD:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	ey = cn
aF:
	aN = co
	Y = ey
v:
	i1 = m.G1
	if i1 == 0 {
		goto aG
	}
	cp = O
aH:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(g == 5) != 0 {
		goto aI
	}
	eN = x
aJ:
	L = eN
	ah = Y
	cw = X
	bo = cp
	ai = aN
w:
	if L != 0 {
		goto aK
	}
	eO = 0
aL:
	jE = m.G1
	if jE != 0 {
		goto aM
	}
	bp = eO
aN:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(g == 6) != 0 {
		goto aO
	}
	aw = bp
aP:
	jI = m.G1
	if jI != 0 {
		goto aQ
	}
	bq = base.B2i32(F == 0)
aR:
	jJ = m.G1
	if jJ == 0 {
		goto aS
	}
	cy = bq
aT:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(g == 7) != 0 {
		goto aU
	}
aV:
	aQ = cy
x:
	jM = m.G1
	if jM == 0 {
		goto aW
	}
	ax = L
	N = ah
	aj = aw
	eQ = aQ
	I = ai
aX:
	jN = m.G1
	if jN == 0 {
		goto aY
	}
	br = G
	bs = eQ
	J = H
aZ:
	jP = m.G1
	if jP == 0 {
		goto a0
	}
	bu = br
	bv = bs
a1:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(g == 8) != 0 {
		goto a2
	}
	cA = ax
a3:
	jT = m.G1
	if jT == 0 {
		e = cA
		P = N
		Q = aj
		z = bu
		B = bv
		C = J
		D = I
		goto c
	}
	y = cA
	bw = bu
	Z = bv
y:
	jU = m.G1
	if jU == 0 {
		goto a4
	}
	bx = aj
a5:
	jV = m.G1
	if jV == 0 {
		goto a6
	}
	cC = bx
a7:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 9) != 0 {
		goto a8
	}
a9:
	by = cC
z:
	jY = m.G1
	if jY == 0 {
		goto ba
	}
	aa = y
	bz = N
	cF = by
	eX = bw
	eY = Z
	eZ = J
	e0 = I
bb:
	j0 = m.G1
	if j0 == 0 {
		goto bc
	}
	e2 = eX
	e3 = eZ
bd:
	e = aa
	P = bz
	Q = cF
	z = e2
	B = eY
	C = e3
	D = e0
c:
	j2 = m.G1
	if j2 == 0 {
		goto be
	}
	aR = f
bf:
	j4 = m.G1
	if j4|aR == 0 {
		cL = aR
		cM = v
		S = c + 16
		goto A
	}
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(g == 10) != 0 {
		goto bg
	}
	R = v
bh:
	kD = m.G1
	if kD == 0 {
		goto bi
	}
	cK = aR
bj:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(g == 11) != 0 {
		goto bk
	}
	ff = P
bl:
	cL = cK
	cM = R
	S = ff
A:
	kI = m.G1
	if kI == 0 {
		goto bm
	}
	bE = cL
	ak = cM
	az = Q
bn:
	kK = m.G1
	if kK == 0 {
		goto bo
	}
	cP = bE
bp:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 12) != 0 {
		goto bq
	}
br:
	aA = cP
B:
	kN = m.G1
	if kN == 0 {
		goto bs
	}
	K = aA
	cU = e
	aT = S
	ab = ak
	aB = az
	aC = z
	aD = B
	T = C
	aE = D
C:
	kX = m.G1
	if kX == 0 {
		goto bt
	}
	aU = cU
bu:
	kZ = m.G1
	if kZ|aU == 0 {
		cX = aU
		aV = c + 16
		goto D
	}
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(g == 13) != 0 {
		goto bv
	}
	ac = aU
bw:
	ly = m.G1
	if ly == 0 {
		goto bx
	}
by:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(g == 14) != 0 {
		goto bz
	}
	fA = aT
bA:
	cX = ac
	aV = fA
D:
	lE = m.G1
	if lE == 0 {
		goto bB
	}
	bJ = d
	bK = cX
bC:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(g == 15) != 0 {
		goto bD
	}
bE:
	ms = m.G1
	if ms == 0 {
		goto bF
	}
bG:
	bN = K
	bO = bJ
	bP = bK
	aY = aV
	aZ = ab
	bQ = aB
	bR = aC
	bS = aD
	a0 = T
	bT = aE
j:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(g == 16) != 0 {
		goto bH
	}
bI:
	aI = aZ
	dj = a0
E:
	ng = m.G1
	if ng == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 56
	f3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(w)))
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gb = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gc = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gd = *(*int32)(unsafe.Add(a, uint32(w)+40))
	ge = *(*int32)(unsafe.Add(a, uint32(w)+44))
	gf = *(*int32)(unsafe.Add(a, uint32(w)+48))
	gg = *(*int32)(unsafe.Add(a, uint32(w)+52))
	gh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = f4
	f = gh
	F = f5
	d = f6
	a7 = f7
	an = f8
	dm = f9
	ao = ga
	G = gb
	O = gc
	H = gd
	dn = ge
	V = gf
	ap = gg
	goto ad
a:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = t
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = s
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 56
	m.StepsLeft = b
	return 0
ae:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	g = gp
	goto af
ag:
	do = m.G0
	dp = do - 16
	m.G0 = dp
	b0 = do
	aq = dp
	goto ah
ai:
	gs = m.G1
	if gs == 2 {
		goto bK
	}
	ds = 0
	a8 = c
bL:
	gz = m.G1
	if gz == 2 {
		goto bM
	}
	b1 = E
bN:
	gG = m.G1
	if gG == 0 {
		goto bO
	}
	b2 = ds
bP:
	gI = m.G1
	du = 0
	if base.B2i32(gI == du)|base.B2i32(b1 == du) != 0 {
		goto bQ
	}
	ar = b2
bR:
	hg = m.G1
	if hg == 0 {
		goto bS
	}
bT:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(b1 == 1) != 0 {
		goto bU
	}
d:
	hv = m.G1
	if hv == 1 {
		h = f
		i = d
		j = a7
		k = an
		l = b0
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 0
		goto a
	}
	goto aj
bK:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 8
	gw = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(dr)))
	gy = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ds = gy
	a8 = gx
	goto bL
F:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = dH
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a8
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dG
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	goto d
bM:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	b1 = gF
	goto bN
bO:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+1)))
	dt = gH & 64
	if dt != 0 {
		goto d
	}
	b2 = dt
	goto bP
bQ:
	b3 = 0
	gJ = m.G1
	if gJ == 2 {
		goto bV
	}
	dw = b3
	dx = b3
bW:
	gQ = m.G1
	if gQ == 2 {
		goto bX
	}
	dy = b3
bY:
	gX = m.G1
	if gX == 0 {
		goto bZ
	}
	a9 = dw
	ba = dx
b0:
	g0 = m.G1
	if g0 == 0 {
		goto b1
	}
	bb = a9
b2:
	g2 = m.G1
	dB = 0
	if base.B2i32(g2 == dB)|base.B2i32(dy == dB) != 0 {
		goto b3
	}
	dC = bb
b4:
	b4 = dC
G:
	g5 = m.G1
	if g5 == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	hf = m.G1
	if hf == 1 {
		dG = b2
		dH = 0
		goto F
	}
	ar = dE
	goto bR
bV:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 8
	gN = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(dv)))
	gP = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	dw = gO
	dx = gP
	goto bW
b6:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bb
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = ba
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 8
	dE = 0
	goto H
bX:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	dy = gW
	goto bY
bZ:
	gY = m.G0
	dz = gY - 16
	m.G0 = dz
	gZ = *(*int32)(unsafe.Add(a, _consts[92]))
	a9 = gZ
	ba = dz
	goto b0
b1:
	if a9 == 0 {
		goto b7
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[93]))
	if g1 == 0 {
		b4 = a9
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dA
	bb = dA
	goto b2
b7:
	b4 = 18712896
	goto G
b3:
	m.StepsLeft = b - 1
	g3 = Fn8755(m, bb)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto b6
	}
	dC = g3
	goto b4
b5:
	m.G0 = ba + 16
	dE = b4
	goto H
bS:
	if ar == 0 {
		goto I
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(ar+72))))
	if hh != 0 {
		goto I
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(ar+73))))
	if hi != 1 {
		goto d
	}
I:
	goto bT
bU:
	m.StepsLeft = b - 1
	hk = Fn3287(m, a8, ar)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hl = m.G1
	if hl == dF {
		dG = ar
		dH = dF
		goto F
	}
	goto d
ak:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aJ = base.B2i32(hx&64 == 0)
	goto al
am:
	b5 = 0
	hA = m.G1
	if hA == 2 {
		goto b8
	}
	dK = b5
	dL = b5
b9:
	hH = m.G1
	if hH == 2 {
		goto ca
	}
	dM = b5
cb:
	hO = m.G1
	if hO == 0 {
		goto cc
	}
	bc = dK
	bd = dL
cd:
	hR = m.G1
	if hR == 0 {
		goto ce
	}
	be = bc
cf:
	hT = m.G1
	dP = 0
	if base.B2i32(hT == dP)|base.B2i32(dM == dP) != 0 {
		goto cg
	}
	dQ = be
ch:
	b6 = dQ
J:
	hW = m.G1
	if hW == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dT = 1
	h6 = m.G1
	if h6 == dT {
		h = f
		i = d
		j = a7
		k = an
		l = aJ
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = dT
		goto a
	}
	W = dS
	goto an
b8:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hG = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = hF
	dL = hG
	goto b9
cj:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = be
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = bd
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 8
	dS = 0
	goto K
ca:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	dM = hN
	goto cb
cc:
	hP = m.G0
	dN = hP - 16
	m.G0 = dN
	hQ = *(*int32)(unsafe.Add(a, _consts[92]))
	bc = hQ
	bd = dN
	goto cd
ce:
	if bc == 0 {
		goto ck
	}
	hS = *(*int32)(unsafe.Add(a, _consts[93]))
	if hS == 0 {
		b6 = bc
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = dO
	be = dO
	goto cf
ck:
	b6 = 18712896
	goto J
cg:
	m.StepsLeft = b - 1
	hU = Fn8755(m, be)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		goto cj
	}
	dQ = hU
	goto ch
ci:
	m.G0 = bd + 16
	dS = b6
	goto K
ao:
	h8 = base.B2i32(W == 0)
	if W == 0 {
		b8 = h8
		goto k
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(W+72))))
	if dU != 0 {
		b8 = dU
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(W+73))))
	if b7 != 0 {
		b8 = b7
		goto k
	}
	ca = b7
	bf = c + 16
	goto u
k:
	b9 = b8
	goto ap
aq:
	m.StepsLeft = b - 1
	ia = Fn3287(m, c, W)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = f
		i = d
		j = W
		k = an
		l = b9
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 2
		goto a
	}
	dV = ia
	goto ar
as:
	dW = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	aK = dW
	v = dW
	goto at
au:
	dX = id
	goto av
aw:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 3) != 0 {
		goto cl
	}
	d8 = aK
cm:
	x = d8
	goto ax
cl:
	as = 0
	ig = m.G1
	if ig == 2 {
		goto cn
	}
	cb = c
	bg = as
	cc = as
	dY = as
	dZ = as
	d0 = as
co:
	ir = m.G1
	if ir == 2 {
		goto cp
	}
	d1 = as
cq:
	iy = m.G1
	if iy == 0 {
		goto cr
	}
	bh = bg
	ce = cc
	cf = dY
	cg = dZ
	ch = d0
cs:
	iC = m.G1
	d4 = 0
	if base.B2i32(iC == d4)|base.B2i32(d1 == d4) != 0 {
		goto ct
	}
	d6 = bh
cu:
	iF = m.G1
	if iF == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	iP = m.G1
	if iP == 1 {
		h = f
		i = d
		j = aK
		k = an
		l = v
		n = ao
		o = G
		p = O
		q = H
		r = V
		s = ap
		t = 3
		goto a
	}
	d8 = d7
	goto cm
cn:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 24
	ik = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(at)))
	im = *(*int32)(unsafe.Add(a, uint32(at)+4))
	in = *(*int32)(unsafe.Add(a, uint32(at)+8))
	io = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ip = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iq = *(*int32)(unsafe.Add(a, uint32(at)+20))
	cb = il
	bg = im
	cc = in
	dY = iq
	dZ = io
	d0 = ip
	goto co
cw:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cb
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = cf
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	d7 = 0
	goto L
cp:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	d1 = ix
	goto cq
cr:
	iz = m.G0
	cd = iz - 16
	m.G0 = cd
	iA = *(*int32)(unsafe.Add(a, _consts[94]))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA+bg&524287*20+17))))
	d2 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = d2
	if cc != 0 {
		goto cx
	}
	d3 = 53274
cy:
	bh = bg & -1610612737
	ce = d3
	cf = d2
	cg = cd
	ch = iB<<2 + 12
	goto cs
cx:
	d3 = 53530
	goto cy
ct:
	d5 = 1
	m.StepsLeft = b - 1
	iD = Fn4353(m, cf, cb, ce, bh, d5, ch)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == d5 {
		goto cw
	}
	d6 = iD
	goto cu
cv:
	m.G0 = cg + 16
	d7 = d6
	goto L
ay:
	d9 = 0
	ea = base.B2i32(x&3 != d9)
	eb = base.B2i32(x == d9)
	ec = eb
	ed = ea
	u = ea | eb
	goto az
aA:
	if u == 0 {
		goto cz
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ef = ck & 67108864
	if ef != 0 {
		L = x
		ah = ck
		cw = ef
		bo = O
		ai = V
		goto w
	}
	aL = ck
M:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aL
	eh = 0
	cl = base.B2i32(aL&67108864 == eh)
	X = aL
	bi = eh
	goto aB
cA:
	if ci&131072 != 0 {
		goto cB
	}
	eg = 1610612736
cC:
	aL = eg
	goto M
cz:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(ci&31 == 26)&base.B2i32(ci&127002 != 53274) != 0 {
		goto cA
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ee = cj & 67108864
	if ee != 0 {
		L = x
		ah = cj
		cw = ee
		bo = O
		ai = V
		goto w
	}
	aL = cj
	goto M
cB:
	eg = 1879048193
	goto cC
aC:
	if cl == 0 {
		aN = bi
		Y = X
		goto v
	}
	av = 0
	if 174 < uint32(f) {
		goto cD
	}
	bj = f
cE:
	bk = *(*int32)(unsafe.Add(a, _consts[94]))
	bl = bk + X&524287*20
	ei = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if ei == 0 {
		goto N
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bl+16))))
	if uint32(iT) < 10 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, _consts[95]))
	ek = ej + ei<<4 - 16
	if ek == 0 {
		ae = av
		goto b
	}
	aM = ek
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bj != el {
		goto cG
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	ev = bk + iU&524287*20
cH:
	iW = base.I32_div_s(ev-bk, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = iW | X&2146959360
	ae = 1
b:
	ew = 0
	ex = base.B2i32(ae == ew)
	if ex == ew {
		goto cI
	}
	cn = ex
	co = 1
	goto aD
cD:
	bj = int32(uint32(f) >> 4)
	goto cE
N:
	eq = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	if eq == 524287 {
		ae = av
		goto b
	}
	cm = bl
	er = eq
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	if iV == bj {
		ev = cm
		goto cH
	}
	es = 524287
	et = bk + er&es*20
	eu = *(*int32)(unsafe.Add(a, uint32(et+12)))
	if eu != es {
		cm = et
		er = eu
		goto cJ
	}
	ae = av
	goto b
cK:
	ae = av
	goto b
O:
	ep = ej + eo<<4 - 16
	if ep != 0 {
		aM = ep
		goto cF
	}
	goto cK
cG:
	if uint32(bj) < uint32(el) {
		goto cL
	}
	en = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	if en != 0 {
		eo = en
		goto O
	}
	ae = av
	goto b
cL:
	em = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if em == 0 {
		ae = av
		goto b
	}
	eo = em
	goto O
cI:
	iX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	aN = bi
	Y = iX
	goto v
aE:
	m.StepsLeft = b - 1
	iZ = Fn7295(m, x, f)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		h = f
		i = d
		j = x
		k = cn
		l = v
		n = X
		o = G
		p = O
		q = H
		r = co
		s = u
		t = 4
		goto a
	}
	ey = iZ
	goto aF
aG:
	ez = base.B2i32(Y&67108864 == 0)
	if Y&67108864 == 0 {
		ax = x
		N = Y
		aj = X
		eQ = ez
		I = aN
		goto aX
	}
	cp = ez
	goto aH
aI:
	eA = 0
	i3 = m.G1
	if i3 == 2 {
		goto cM
	}
	af = c
	ag = x
	cq = Y
	cr = 1
	eB = eA
cN:
	jd = m.G1
	if jd == 2 {
		goto cO
	}
	cs = eA
cP:
	jk = m.G1
	if jk == 0 {
		goto cQ
	}
	cu = cr
	cv = eB
cR:
	jo = m.G1
	eI = 0
	if base.B2i32(jo == eI)|base.B2i32(cs == eI) != 0 {
		goto cS
	}
	bn = af
cT:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(cs == 1) != 0 {
		goto cU
	}
cV:
	jt = m.G1
	if jt == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jD = m.G1
	if jD == 1 {
		h = f
		i = d
		j = x
		k = Y
		l = v
		n = X
		o = G
		p = cp
		q = H
		r = aN
		s = u
		t = 5
		goto a
	}
	eN = eM
	goto aJ
cM:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 20
	i7 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(i7)))
	i8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	i9 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	af = i8
	ag = jc
	cq = i9
	cr = ja
	eB = jb
	goto cN
Q:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = eL
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = eK
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = cv
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	eM = 0
	goto P
cO:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	cs = jj
	goto cP
cQ:
	eC = 0
	if ag != 0 {
		goto cX
	}
	eF = eC
cY:
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if eG&256 == 0 {
		bm = eC
		goto l
	}
	eH = 1
	if af == 0 {
		bm = eH
		goto l
	}
	if af&3 != 0 {
		bm = eH
		goto l
	}
	bm = base.B2i32(eG&30 != 2)
l:
	cu = cr + eF
	cv = bm
	goto cR
cX:
	jl = *(*int32)(unsafe.Add(a, _consts[94]))
	if ag&3 != 0 {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ct&31 != 26 {
		goto m
	}
	if ct&127002 == 53274 {
		goto m
	}
	if ct&131072 != 0 {
		goto cZ
	}
	eD = 1610612736
c0:
	eE = eD
c1:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jl+eE&524287*20+16))))
	eF = jn
	goto cY
m:
	jm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	eE = jm
	goto c1
cZ:
	eD = 1879048193
	goto c0
cS:
	m.StepsLeft = b - 1
	jp = Fn4849(m, af, cq, cu, cv)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		eK = af
		eL = 0
		goto Q
	}
	bn = jp
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn8384(m, ag, 4585, bn, 0)
	a = m.M
	b = m.StepsLeft
	eJ = 1
	js = m.G1
	if js == eJ {
		eK = bn
		eL = eJ
		goto Q
	}
	goto cV
cW:
	eM = bn
	goto P
aK:
	eO = L + 12
	goto aL
aM:
	bp = cw
	goto aN
aO:
	m.StepsLeft = b - 1
	jG = Fn7357(m, bp, f, F)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		h = f
		i = d
		j = L
		k = ah
		l = v
		n = bp
		o = G
		p = bo
		q = H
		r = ai
		s = u
		t = 6
		goto a
	}
	aw = jG
	goto aP
aQ:
	bq = bo
	goto aR
aS:
	if bq != 0 {
		aQ = bq
		goto x
	}
	cx = F & 3
	if cx != 0 {
		aQ = cx
		goto x
	}
	cy = cx
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4361(m, L, F)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		h = f
		i = d
		j = L
		k = ah
		l = v
		n = aw
		o = G
		p = cy
		q = H
		r = ai
		s = u
		t = 7
		goto a
	}
	goto aV
aW:
	if L != v {
		aa = L
		bz = ah
		cF = aw
		eX = G
		eY = aQ
		eZ = H
		e0 = ai
		goto bb
	}
	eP = base.B2i32(aw == 0)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eP)
	K = f
	cU = eP
	aT = ah
	ab = v
	aB = aw
	aC = G
	aD = aQ
	T = 255
	aE = ai
	goto C
aY:
	eR = *(*int32)(unsafe.Add(a, _consts[94]))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(eR+N&524287*20+16))))
	br = eR
	bs = base.B2i32(I == 0)
	J = jO - 1
	goto aZ
a0:
	if bs != 0 {
		y = ax
		bw = br
		Z = bs
		goto y
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(br+aj&524287*20+17))))
	cz = int32(uint32(aj)>>19) & 127
	eS = base.B2i32(uint32(bt) < uint32(cz))
	if uint32(bt) < uint32(cz) {
		goto c2
	}
	eT = bt
c3:
	if uint32(J&255) < uint32(eT) {
		y = ax
		bw = bt
		Z = eS
		goto y
	}
	bu = 1
	bv = eS
	goto a1
c2:
	eT = cz
	goto c3
a2:
	m.StepsLeft = b - 1
	jR = Fn8397(m, c, ax, aj, N, F)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		h = f
		i = d
		j = ax
		k = N
		l = v
		n = aj
		o = bu
		p = bv
		q = J
		r = I
		s = u
		t = 8
		goto a
	}
	cA = jR
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(y+J&255<<2+12))) = F
	bx = base.B2i32(F == 0)
	goto a5
a6:
	if bx != 0 {
		by = bx
		goto z
	}
	cB = F & 3
	if cB != 0 {
		by = cB
		goto z
	}
	cC = cB
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn4361(m, y, F)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = f
		i = d
		j = y
		k = N
		l = v
		n = cC
		o = bw
		p = Z
		q = J
		r = I
		s = u
		t = 9
		goto a
	}
	goto a9
ba:
	eU = 0
	if I == eU {
		e = y
		P = N
		Q = by
		z = eU
		B = Z
		C = J
		D = I
		goto c
	}
	if u != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if ay&31 != 26 {
		goto n
	}
	if ay&127002 == 53274 {
		goto n
	}
	eV = 0
	cD = base.B2i32(N&268435456 == eV)
	if cD == eV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay & -131078
	e = y
	P = cD
	Q = ay
	z = 1
	B = Z
	C = J
	D = I
	goto c
n:
	cE = y + 8
	jZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	eW = N&-1744306177 | jZ&1677197312
	*(*int32)(unsafe.Add(a, uint32(cE))) = eW
	e = y
	P = eW
	Q = cE
	z = 1
	B = Z
	C = J
	D = I
	goto c
c4:
	*(*int32)(unsafe.Add(a, uint32(y))) = ay | 131072
	e = y
	P = cD
	Q = ay
	z = 1
	B = Z
	C = J
	D = I
	goto c
bc:
	if aa == 0 {
		goto e
	}
	if aa&3 != 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bA&31 != 26 {
		goto e
	}
	if bA&127002 == 53274 {
		goto e
	}
	if bz&268435456 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA & -131078
R:
	e2 = base.B2i32(cF == 0)
	e3 = 255
	goto bd
e:
	e1 = aa + 8
	j1 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = j1&1677197312 | bz&-1677197313
	goto R
c5:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA | 131072
	goto R
be:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(z)
	if e == v {
		K = f
		cU = e
		aT = P
		ab = v
		aB = Q
		aC = z
		aD = B
		T = C
		aE = D
		goto C
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aR = base.B2i32(j3&64 == 0)
	goto bf
bg:
	cG = 0
	j6 = m.G1
	if j6 == 2 {
		goto c6
	}
	e5 = cG
	e6 = cG
c7:
	kd = m.G1
	if kd == 2 {
		goto c8
	}
	e7 = cG
c9:
	kk = m.G1
	if kk == 0 {
		goto da
	}
	bB = e5
	bC = e6
db:
	kn = m.G1
	if kn == 0 {
		goto dc
	}
	bD = bB
dd:
	kp = m.G1
	fa = 0
	if base.B2i32(kp == fa)|base.B2i32(e7 == fa) != 0 {
		goto de
	}
	fb = bD
df:
	cH = fb
S:
	ks = m.G1
	if ks == 0 {
		goto dg
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	kC = m.G1
	if kC == 1 {
		h = aR
		i = d
		j = e
		k = P
		l = v
		n = Q
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 10
		goto a
	}
	R = fd
	goto bh
c6:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(e4)))
	kc = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = kb
	e6 = kc
	goto c7
dh:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = 0
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bD
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bC
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 8
	fd = 0
	goto T
c8:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	e7 = kj
	goto c9
da:
	kl = m.G0
	e8 = kl - 16
	m.G0 = e8
	km = *(*int32)(unsafe.Add(a, _consts[92]))
	bB = km
	bC = e8
	goto db
dc:
	if bB == 0 {
		goto di
	}
	ko = *(*int32)(unsafe.Add(a, _consts[93]))
	if ko == 0 {
		cH = bB
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e9
	bD = e9
	goto dd
di:
	cH = 18712896
	goto S
de:
	m.StepsLeft = b - 1
	kq = Fn8755(m, bD)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		goto dh
	}
	fb = kq
	goto df
dg:
	m.G0 = bC + 16
	fd = cH
	goto T
bi:
	kE = base.B2i32(R == 0)
	if R == 0 {
		cJ = kE
		goto o
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(R+72))))
	if fe != 0 {
		cJ = fe
		goto o
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(R+73))))
	if cI != 0 {
		cJ = cI
		goto o
	}
	cL = cI
	cM = R
	S = c + 16
	goto A
o:
	cK = cJ
	goto bj
bk:
	m.StepsLeft = b - 1
	kG = Fn3287(m, c, R)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		h = cK
		i = d
		j = e
		k = P
		l = R
		n = Q
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 11
		goto a
	}
	ff = kG
	goto bl
bm:
	cN = S + 8
	kJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = e
	bE = base.B2i32(e == 0)
	ak = kJ
	az = cN
	goto bn
bo:
	if bE != 0 {
		aA = bE
		goto B
	}
	cO = e & 3
	if cO != 0 {
		aA = cO
		goto B
	}
	cP = cO
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn4361(m, c, e)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cP
		i = d
		j = e
		k = S
		l = ak
		n = az
		o = z
		p = B
		q = C
		r = D
		s = u
		t = 12
		goto a
	}
	goto br
bs:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(S+12))) = fg
	if ak == fg {
		goto dj
	}
	if e == ak {
		goto dk
	}
	cQ = 0
	kO = m.G0
	cR = kO - 16
	m.G0 = cR
	fh = *(*int32)(unsafe.Add(a, _consts[76]))
	if fh == cQ {
		goto dl
	}
	bF = fh
dm:
	if bF != 0 {
		goto dn
	}
do:
	cT = bF
U:
	m.StepsLeft = b - 1
	kR = Fn4342(m, cT)
	a = m.M
	b = m.StepsLeft
	fj = kR
dp:
	aS = *(*int32)(unsafe.Add(a, uint32(ak&-65536)))
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if kT != 0 {
		goto dq
	}
dr:
	ns = *(*int64)(unsafe.Add(a, uint32(aS+8)))
	kV = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	fk = base.I32_wrap_i64(int64(uint64(ns*base.I64_extend_i32_u(ak-kV)) >> 48))
	fl = int32(1) << (uint(fk) % 32)
	fm = aS + int32(uint32(fk)>>3)&8188 + 1596
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if fl&fn == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn & int32(int64(fl)^int64(int32(-1)))
	kW = *(*int32)(unsafe.Add(a, uint32(aS+36)))
	fo = kW + 512
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if fp == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp - 1
p:
	m.G0 = cR + 16
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
dj:
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
dk:
	bN = aA
	bO = d
	bP = e
	aY = S
	aZ = e
	bQ = az
	bR = z
	bS = B
	a0 = C
	bT = D
	goto j
ds:
	kS = *(*int32)(unsafe.Add(a, uint32(bF+328)))
	fj = kS
	goto dp
dl:
	cS = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = cS
	if cS == 0 {
		cT = cQ
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	if fi == 0 {
		cT = cQ
		goto U
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fi+12)))
	bF = kP
	goto dm
dn:
	kQ = *(*int32)(unsafe.Add(a, _consts[84]))
	if kQ == 0 {
		goto ds
	}
	goto do
dq:
	kU = *(*int32)(unsafe.Add(a, uint32(aS+36)))
	if kU != fj {
		goto p
	}
	goto dr
bt:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = base.B2i32(kY&64 == 0)
	goto bu
bv:
	cV = 0
	k1 = m.G1
	if k1 == 2 {
		goto dt
	}
	fr = cV
	fs = cV
du:
	k8 = m.G1
	if k8 == 2 {
		goto dv
	}
	ft = cV
dw:
	lf = m.G1
	if lf == 0 {
		goto dx
	}
	bG = fr
	bH = fs
dy:
	li = m.G1
	if li == 0 {
		goto dz
	}
	bI = bG
dA:
	lk = m.G1
	fw = 0
	if base.B2i32(lk == fw)|base.B2i32(ft == fw) != 0 {
		goto dB
	}
	fx = bI
dC:
	cW = fx
V:
	ln = m.G1
	if ln == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	lx = m.G1
	if lx == 1 {
		h = K
		i = d
		j = aU
		k = aT
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 13
		goto a
	}
	ac = fz
	goto bw
dt:
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 8
	k5 = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(fq)))
	k7 = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = k6
	fs = k7
	goto du
dE:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = 0
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bI
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = bH
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 8
	fz = 0
	goto W
dv:
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb - 4
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	ft = le
	goto dw
dx:
	lg = m.G0
	fu = lg - 16
	m.G0 = fu
	lh = *(*int32)(unsafe.Add(a, _consts[92]))
	bG = lh
	bH = fu
	goto dy
dz:
	if bG == 0 {
		goto dF
	}
	lj = *(*int32)(unsafe.Add(a, _consts[93]))
	if lj == 0 {
		cW = bG
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = fv
	bI = fv
	goto dA
dF:
	cW = 18712896
	goto V
dB:
	m.StepsLeft = b - 1
	ll = Fn8755(m, bI)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		goto dE
	}
	fx = ll
	goto dC
dD:
	m.G0 = bH + 16
	fz = cW
	goto W
bx:
	if ac == 0 {
		goto X
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if lz != 0 {
		goto X
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if lA == 0 {
		cX = ac
		aV = c + 16
		goto D
	}
X:
	goto by
bz:
	m.StepsLeft = b - 1
	lC = Fn3287(m, c, ac)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = K
		i = d
		j = ac
		k = aT
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 14
		goto a
	}
	fA = lC
	goto bA
bB:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = lF
	bK = T & 255
	goto bC
bD:
	cY = 0
	lH = m.G1
	if lH == 2 {
		goto dG
	}
	cZ = c
	ad = aV
	c0 = K
	bL = bK
	c1 = F
	fB = cY
dH:
	lS = m.G1
	if lS == 2 {
		goto dI
	}
	c2 = cY
dJ:
	lZ = m.G1
	if lZ == 0 {
		goto dK
	}
	bM = fB
	c3 = cY
dL:
	l4 = m.G1
	if l4 == 0 {
		goto dM
	}
	fD = c3
dN:
	l5 = m.G1
	if l5 == 0 {
		goto dO
	}
	c5 = c0
	c6 = c1
dP:
	l7 = m.G1
	fF = 0
	if base.B2i32(l7 == fF)|base.B2i32(c2 == fF) != 0 {
		goto dQ
	}
dR:
	l9 = m.G1
	if l9 == 0 {
		goto f
	}
	aW = c5
	U = c6
dS:
	ma = m.G1
	if ma == 0 {
		goto dT
	}
	c7 = ad
	c8 = U
dU:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(c2 == 1) != 0 {
		goto dV
	}
dW:
	aX = c7
g:
	mg = m.G1
	if mg == 0 {
		goto f
	}
	c9 = aX
Y:
	mh = m.G1
	if mh == 0 {
		goto dX
	}
f:
	mr = m.G1
	if mr == 1 {
		h = K
		i = bJ
		j = bK
		k = aV
		l = ab
		n = aB
		o = aC
		p = aD
		q = T
		r = aE
		s = u
		t = 15
		goto a
	}
	goto bE
dG:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 24
	lL = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, uint32(aF)))
	lN = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	lR = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	cZ = lM
	ad = lN
	c0 = lO
	bL = lP
	c1 = lQ
	fB = lR
	goto dH
Z:
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mj))) = fL
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm + 4
	mn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = fI
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = fJ
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fK
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = bM
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 24
	goto f
dI:
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV - 4
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	c2 = lY
	goto dJ
dK:
	fC = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	bM = fC
	c3 = base.B2i32(fC == 0)
	goto dL
dM:
	if c3 != 0 {
		aX = ad
		goto g
	}
	fD = base.B2i32(bL == 255)
	goto dN
dO:
	if bJ|fD == 0 {
		aW = c0
		U = c1
		goto dS
	}
	c4 = ad + 12
	fE = *(*int32)(unsafe.Add(a, uint32(c4)))
	l6 = base.B2i32(fE == 0)
	if fE == 0 {
		aX = ad
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = l6
	c6 = c4
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn8364(m, cZ, ad)
	a = m.M
	b = m.StepsLeft
	l8 = m.G1
	if l8 == 1 {
		fI = ad
		fJ = c5
		fK = c6
		fL = 0
		goto Z
	}
	goto dR
dT:
	aG = bM + bL<<2 + 12
	if U == 0 {
		al = U
		goto q
	}
	if U&3 != 0 {
		al = U
		goto q
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if mb&1 != 0 {
		al = U
		goto q
	}
	if aW == 0 {
		c9 = aG
		goto Y
	}
	m.StepsLeft = b - 1
	mc = Fn7843(m, aW)
	a = m.M
	b = m.StepsLeft
	if mc != 0 {
		c9 = aG
		goto Y
	}
	m.StepsLeft = b - 1
	md = Fn7842(m, aW)
	a = m.M
	b = m.StepsLeft
	if md != 0 {
		goto dY
	}
	fG = U
dZ:
	al = fG
q:
	*(*int32)(unsafe.Add(a, uint32(aG))) = al
	if al == 0 {
		aX = aG
		goto g
	}
	if al&3 != 0 {
		aX = aG
		goto g
	}
	c7 = aG
	c8 = al
	goto dU
dY:
	fG = 18
	goto dZ
dV:
	m.StepsLeft = b - 1
	Fn4361(m, bM, c8)
	a = m.M
	b = m.StepsLeft
	fH = 1
	mf = m.G1
	if mf == fH {
		fI = c7
		fJ = aW
		fK = c8
		fL = fH
		goto Z
	}
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(c9))) = 18
	goto f
bF:
	if base.B2i32(K&14 == 2)&base.B2i32(174 < uint32(K)) != 0 {
		aI = ab
		dj = T
		goto E
	}
	if base.B2i32(K&14 == 12)&base.B2i32(174 < uint32(K)) != 0 {
		aI = ab
		dj = T
		goto E
	}
	goto bG
bH:
	a1 = 0
	mu = m.G1
	if mu == 2 {
		goto d0
	}
	da = c
	a3 = aY
	fM = a1
	fN = a1
	fO = a1
d1:
	mE = m.G1
	if mE == 2 {
		goto d2
	}
	bU = a1
d3:
	mL = m.G1
	if mL == 0 {
		goto d4
	}
	am = fM
	db = fN
d5:
	mO = m.G1
	if mO == 0 {
		goto d6
	}
	de = db
	bV = fO
	fR = a1
d7:
	mR = m.G1
	if mR == 0 {
		goto d8
	}
	bW = de
	a5 = bV
d9:
	mS = m.G1
	fS = 0
	if base.B2i32(mS == fS)|base.B2i32(bU == fS) != 0 {
		goto ea
	}
	df = bW
eb:
	mV = m.G1
	if mV == 0 {
		fV = df
		fW = a5
		goto ec
	}
	bX = df
	fT = a5
ed:
	mW = m.G1
	if mW != 0 {
		goto ee
	}
	bY = am + 15
ef:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(bU == 1) != 0 {
		goto eg
	}
eh:
	fV = bX
	fW = bY
ec:
	m0 = m.G1
	if m0 == 0 {
		goto ei
	}
ej:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(bU == 2) != 0 {
		goto ek
	}
h:
	m5 = m.G1
	if m5 == 0 {
		goto el
	}
aa:
	nf = m.G1
	if nf == 1 {
		h = bN
		i = bO
		j = bP
		k = aY
		l = aZ
		n = bQ
		o = bR
		p = bS
		q = a0
		r = bT
		s = u
		t = 16
		goto a
	}
	goto bI
d0:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 20
	my = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(a2)))
	mA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	da = mz
	a3 = mA
	fM = mD
	fN = mB
	fO = mC
	goto d1
r:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = di
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + 4
	nb = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = da
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = am
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne + 20
	goto aa
d2:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	bU = mK
	goto d3
d4:
	mM = m.G0
	fP = mM - 16
	m.G0 = fP
	mN = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	am = fP
	db = mN
	goto d5
d6:
	if db != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if a4 == 0 {
		goto h
	}
	mP = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+15)) = uint8(mP)
	if a4&3 != 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if dc&31 != 26 {
		goto s
	}
	if dc&127002 == 53274 {
		goto s
	}
	if dc&131072 != 0 {
		goto em
	}
	fQ = 1610612736
en:
	dd = fQ
eo:
	de = dd
	bV = a4
	fR = base.B2i32(dd&67108864 == 0)
	goto d7
s:
	mQ = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	dd = mQ
	goto eo
em:
	fQ = 1879048193
	goto en
d8:
	if fR != 0 {
		bX = de
		fT = bV
		goto ed
	}
	bW = bV + 12
	a5 = am + 15
	goto d9
ea:
	m.StepsLeft = b - 1
	mT = Fn7370(m, bW, 4583, a5)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		dg = bW
		dh = a5
		di = 0
		goto r
	}
	df = mT
	goto eb
ee:
	bY = fT
	goto ef
eg:
	m.StepsLeft = b - 1
	mY = Fn7302(m, bX, 4584, bY)
	a = m.M
	b = m.StepsLeft
	fU = 1
	mZ = m.G1
	if mZ == fU {
		dg = bX
		dh = bY
		di = fU
		goto r
	}
	goto eh
ei:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+15)))
	if m1 != 1 {
		goto h
	}
	goto ej
ek:
	m.StepsLeft = b - 1
	m3 = Fn8361(m, da, a3)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		dg = fV
		dh = fW
		di = 2
		goto r
	}
	goto h
el:
	m.G0 = am + 16
	goto aa
bJ:
	if aI == 0 {
		goto i
	}
	if aI&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dk&31 != 26 {
		goto i
	}
	if dk&127002 == 53274 {
		goto i
	}
	if dk&131072 != 0 {
		goto ep
	}
	fX = 1610612736
eq:
	dl = fX
er:
	if c&3 != 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bZ&31 != 26 {
		goto t
	}
	if bZ&127002 == 53274 {
		goto t
	}
	if dl&268435456 != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ & -131078
ab:
	m.G0 = aq + 16
	m.StepsLeft = b
	return dj & 255
i:
	nh = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	dl = nh
	goto er
ep:
	fX = 1879048193
	goto eq
t:
	fY = c + 8
	ni = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = ni&1677197312 | dl&-1677197313
	goto ab
es:
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ | 131072
	goto ab
}
func Fn8972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, gs, gt, gu, gv, gw, w, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, aR, F, ap, x, dS, dT, bZ, b0, b1, b2, R, b3 int32
	var b4, gK, gL, gM, gN, gO, gP, gQ, g, gR, dU, dV, b5, c, gS, dW int32
	var gT, dX, dY, gU, gV, dZ, gW, H, gX, d0, d1, d2, d3, aS, gY, d4 int32
	var X, d5, aq, d6, b6, b7, gZ, g0, b8, g1, d7, aT, aU, g2, b9, g3 int32
	var d8, J, d9, g4, aV, aW, S, e, aX, ea, g5, g6, eb, ca, g7, aY int32
	var g8, cb, g9, ec, ha, hb, aZ, y, z, A, a0, a1, cc, h, d, f int32
	var i, j, hc, ar, ed, G, cd, ce, hd, ee, cf, he, as, hf, cg, hg int32
	var hh, ef, a2, hi, ch, eg, hj, hk, ci, eh, hl, hm, cj, ei, hn, ho int32
	var ej, a3, hp, ck, at, ek, el, hq, hr, em, a4, au, cl, hs, cm, ht int32
	var hu, hv, hw, hx, ad, hy, hz, hA, hB, hC, hD, Y, a5, cn, a6, en int32
	var eo, hE, hF, hG, hH, hI, hJ, hK, ep, hL, hM, eq, a7, B, hN, er int32
	var es, hO, et, co, cp, cq, hP, eu, hQ, hR, cr, hS, hT, hU, cs, hV int32
	var hW, hX, hY, hZ, h0, h1, ae, h2, h3, h4, ev, ew, h5, ct, h6, cu int32
	var a8, ex, h7, ey, ez, eA, eB, T, eC, eD, h8, a9, cv, av, h9, ba int32
	var ia, ib, ic, id, aw, eE, bb, bc, cw, ie, bd, ig, ih, ii, ij, ik int32
	var cx, il, im, in, ax, eF, eG, io, ip, iq, ir, is, it, iu, cy, iv int32
	var iw, ix, be, cz, iy, bf, iz, iA, iB, af, ag, ay, eH, iC, iD, iE int32
	var eI, az, eJ, iF, bg, iG, eK, iH, iI, cA, iJ, eL, cB, iK, iL, eM int32
	var iM, eN, aA, iN, iO, eO, cC, iP, iQ, eP, bh, iR, eQ, eR, eS, iS int32
	var iT, iU, iV, iW, iX, cD, iY, iZ, i0, eT, i1, Z, i2, i3, ah, eU int32
	var i4, eV, i5, bi, eW, eX, i6, i7, eY, bj, aB, cE, i8, cF, i9, ja int32
	var jb, jc, jd, ai, je, jf, jg, jh, ji, jj, aa, bk, cG, bl, eZ, e0 int32
	var jk, jl, jm, jn, jo, jp, jq, e1, jr, js, e2, bm, C, jt, e3, e4 int32
	var ju, e5, cH, cI, cJ, jv, e6, jw, jx, cK, jy, jz, jA, cL, jB, jC int32
	var jD, jE, jF, jG, jH, aj, jI, jJ, jK, e7, jL, cM, jM, cN, K, cO int32
	var aC, jN, ak, al, jO, jP, jQ, cP, bn, jR, cQ, aD, jS, cR, e8, jT int32
	var jU, cS, e9, jV, jW, cT, fa, jX, jY, fb, bo, cU, cV, fc, jZ, j0 int32
	var am, bp, bq, j1, cW, j2, j3, j4, j5, j6, an, j7, j8, j9, ka, kb int32
	var kc, ab, br, cX, bs, fd, fe, kd, ke, kf, kg, kh, ki, kj, ff, kk int32
	var kl, fg, bt, D, km, fh, kn, fi, cY, cZ, fj, ko, fk, kp, kq, kr int32
	var ks, kt, ku, kv, kw, kx, ky, kz, kA, ao, kB, kC, kD, kE, kF, fl int32
	var aE, aF, aG, kG, L, N, O, P, kH, kI, kJ, kK, bu, kL, fm, kM int32
	var kN, kO, kP, kQ, bv, kR, kS, kT, kU, c0, c1, aH, fn, kV, kW, kX int32
	var kY, kZ, k0, k1, fo, k2, k3, c2, c3, k4, fp, k5, k6, fq, k7, k8 int32
	var k9, la, lb, lc, ld, bw, le, lf, lg, fr, lh, bx, li, lj, c4, c5 int32
	var c6, c7, c8, lk, c9, ll, lm, ln, lo, lp, by, lq, lr, ls, lt, da int32
	var db, aI, fs, lu, lv, lw, lx, ly, lz, lA, ft, lB, lC, dc, dd, lD int32
	var fu, lE, lF, fv, lG, lH, lI, lJ, lK, lL, lM, bz, lN, lO, lP, fw int32
	var lQ, bA, lR, lS, fx, fy, U, V, Q, W, lT, lU, bB, lV, fz, lW int32
	var lX, lY, lZ, l4, bC, l5, l6, l7, l8, de, df, aJ, fA, l9, ma, mb int32
	var mc, md, me, mf, fB, mg, mh, dg, dh, mi, fC, mj, mk, fD, ml, mm int32
	var mn, mo, mp, mq, mr, bD, ms, mt, mu, fE, mv, di, mw, mx, fF, bE int32
	var my, fG, mz, mA, mB, mC, mD, bF, mE, mF, mG, mH, dj, dk, aK, fH int32
	var mI, mJ, mK, mL, mM, mN, mO, fI, mP, mQ, dl, dm, mR, fJ, mS, mT int32
	var fK, mU, mV, mW, mX, mY, mZ, m0, bG, m1, m2, m3, fL, m4, dn, m5 int32
	var bH, m6, m7, m8, bI, m9, fM, na, nb, nc, nd, ne, bJ, nf, ng, nh int32
	var ni, do, dp, aL, fN, nj, nk, nl, nm, nn, no, np, fO, nq, nr, dq int32
	var dr, ns, fP, nt, nu, fQ, nv, nw, nx, ny, nz, nA, nB, bK, nC, nD int32
	var nE, fR, nF, bL, nG, nH, ds, nI, dt, nJ, nK, nL, nM, nN, bM, nO int32
	var nP, nQ, nR, du, dv, aM, fS, nS, nT, nU, nV, nW, nX, nY, fT, nZ int32
	var n0, dw, dx, n1, fU, n2, n3, fV, n4, n5, n6, n7, n8, n9, oa, bN int32
	var ob, oc, od, fW, oe, bO, of, og, fX, fY, oh, bP, oi, fZ, oj, ok int32
	var ol, om, on, bQ, oo, op, oq, or, dy, dz, aN, f0, os, ot, ou, ov int32
	var ow, ox, oy, f1, oz, oA, dA, dB, oB, f2, oC, oD, f3, oE, oF, oG int32
	var oH, oI, oJ, oK, bR, oL, oM, oN, f4, oO, bS, oP, oQ, dC, oR, f5 int32
	var dD, oS, f6, oT, oU, oV, oW, oX, bT, oY, oZ, o0, o1, dE, dF, aO int32
	var f7, o2, o3, o4, o5, o6, o7, o8, f8, o9, pa, dG, dH, pb, f9, pc int32
	var pd, ga, pe, pf, pg, ph, pi, pj, pk, bU, pl, pm, pn, gb, po, bV int32
	var pp, pq, gc, gd, pr, ps, aP, pt, ge, pu, dI, pv, pw, px, py, pz int32
	var bW, pA, pB, pC, pD, dJ, dK, aQ, gf, pE, pF, pG, pH, pI, pJ, pK int32
	var gg, pL, pM, dL, dM, pN, gh, pO, pP, gi, pQ, pR, pS, pT, pU, pV int32
	var pW, bX, pX, pY, pZ, gj, p0, dN, p1, gk, gl, p2, gm, p3, p4, p5 int32
	var p6, p7, dO, p8, p9, qa, bY, ac, gn, qb, qc, qd, qe, qf, qg, qh int32
	var gp, qi, gq, qj, dP, qk, dQ, ql, gr, qm, qn, qo, qp, qq, qr, qs int32
	var qt, qu, dR, qv, qw, qx, qy, qz, k, l, n, o, p, q, r, s int32
	var t, u, v, qA, qB, qC, qD, qE, qF, E, qG, qH, qI int32
	_, _ = kp, qm
	I = 0
	gs = m.G1
	if gs == 2 {
		goto M
	}
	aR = l0
	F = l1
	ap = l2
	x = l3
	dS = I
	dT = I
	bZ = I
	b0 = I
	b1 = I
	b2 = I
	R = I
	b3 = I
	b4 = I
N:
	gK = m.G1
	if gK == 2 {
		goto O
	}
	g = I
P:
	gR = m.G1
	if gR == 0 {
		goto Q
	}
	b5 = dS
	c = dT
R:
	gS = m.G1
	if F != 0 {
		goto S
	}
	dW = 1
T:
	if dW != 0 {
		goto U
	}
	H = aR
V:
	gX = m.G1
	if gX == 0 {
		goto W
	}
	a0 = ap
	a1 = b5
	cc = bZ
	h = b0
	d = b1
	f = b2
	i = b3
	j = b4
X:
	hc = m.G1
	if hc == 0 {
		goto Y
	}
	G = a0
	cd = a1
	ce = cc
Z:
	hd = m.G1
	if hd == 0 {
		goto aa
	}
	a4 = G
	au = cd
	cl = ce
ab:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(g == 1) != 0 {
		goto ac
	}
	ct = a4
ad:
	h6 = m.G1
	if h6 == 0 {
		goto ae
	}
	cu = ct
	a8 = au
	ex = cl
af:
	h7 = m.G1
	if h7 == 0 {
		goto ag
	}
	eA = a8
	eB = ex
ah:
	T = cu
	eC = eA
	eD = eB
ai:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	bb = eC
	bc = eD
	cw = R
ak:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	Z = cw
am:
	i2 = m.G1
	if i2 == 0 {
		goto an
	}
	bj = T
	aB = bb
	cE = bc
ao:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 3) != 0 {
		goto ap
	}
	cM = bj
aq:
	jM = m.G1
	if jM == 0 {
		goto ar
	}
	cN = cM
	K = aB
	cO = cE
	aC = Z
n:
	jN = m.G1
	if jN == 0 {
		goto as
	}
	ak = cN
	al = cO
at:
	jO = m.G1
	if jO == 0 {
		goto au
	}
	bp = ak
	bq = K
av:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 4) != 0 {
		goto aw
	}
ax:
	kF = m.G1
	if kF != 0 {
		goto ay
	}
	fl = 0
az:
	aE = bp
	aF = bq
	aG = fl
h:
	kG = m.G1
	if kG|d == 0 {
		c4 = H
		c5 = aE
		c6 = aF
		c7 = aG
		c8 = aC
		goto aA
	}
	L = aE
	N = aF
	O = aG
	P = aC
d:
	kH = m.G1
	if kH == 0 {
		goto aB
	}
	bu = H
aC:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(g == 5) != 0 {
		goto aD
	}
	bx = bu
aE:
	li = m.G1
	if li == 0 {
		goto aF
	}
	c4 = bx
	c5 = L
	c6 = N
	c7 = O
	c8 = P
aA:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(g == 6) != 0 {
		goto aG
	}
	bA = c4
aH:
	lR = m.G1
	if lR == 0 {
		goto aI
	}
	fx = bA
aJ:
	fy = fx
	U = c5
	V = c6
	Q = c7
	W = c8
aK:
	lT = m.G1
	if lT == 0 {
		goto aL
	}
	bB = fy
aM:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(g == 7) != 0 {
		goto aN
	}
	di = bB
aO:
	mw = m.G1
	if mw == 0 {
		goto aP
	}
	bE = di
aQ:
	my = m.G1
	if base.B2i32(my == 0)|base.B2i32(g == 8) != 0 {
		goto aR
	}
	dn = bE
aS:
	m5 = m.G1
	if m5 == 0 {
		goto aT
	}
	bH = dn
aU:
	m6 = m.G1
	if m6 == 0 {
		goto aV
	}
	bI = bH
aW:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(g == 9) != 0 {
		goto aX
	}
	bL = bI
aY:
	nG = m.G1
	if nG == 0 {
		goto aZ
	}
	ds = bL
a0:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(g == 10) != 0 {
		goto a1
	}
	bO = ds
a2:
	of = m.G1
	if of == 0 {
		goto a3
	}
	fX = bO
a4:
	fY = fX
a5:
	oh = m.G1
	if oh == 0 {
		goto a6
	}
	bP = fY
a7:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(g == 11) != 0 {
		goto a8
	}
	bS = bP
a9:
	oP = m.G1
	if oP == 0 {
		goto ba
	}
	dC = bS
bb:
	oR = m.G1
	if oR == 0 {
		goto bc
	}
	dD = dC
bd:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(g == 12) != 0 {
		goto be
	}
	bV = dD
bf:
	pp = m.G1
	if pp == 0 {
		goto bg
	}
	gc = bV
bh:
	gd = gc
bi:
	pr = m.G1
	if pr == 0 {
		goto bj
	}
	aP = gd
bk:
	pt = m.G1
	if aP != 0 {
		goto bl
	}
	ge = 1
bm:
	if ge != 0 {
		goto bn
	}
	gl = aP
bo:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(g == 14) != 0 {
		goto bp
	}
c:
	qz = m.G1
	if qz == 0 {
		goto bq
	}
br:
	m.StepsLeft = b
	return
M:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 52
	gw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	gy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+28))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gG = *(*int32)(unsafe.Add(a, uint32(w)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(w)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(w)+48))
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = gx
	F = gJ
	ap = gy
	x = gz
	dS = gA
	dT = gB
	bZ = gC
	b0 = gD
	b1 = gE
	b2 = gF
	R = gG
	b3 = gH
	b4 = gI
	goto N
a:
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qB))) = v
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 4
	qF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = u
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 52
	m.StepsLeft = b
	return
O:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	g = gQ
	goto P
Q:
	dU = m.G0
	dV = dU - 288
	m.G0 = dV
	b5 = dU
	c = dV
	goto R
S:
	dW = gS
	goto T
U:
	gT = m.G1
	dX = 0
	if base.B2i32(gT == dX)|base.B2i32(g == dX) != 0 {
		goto bs
	}
	dZ = aR
bt:
	gW = m.G1
	if gW == 0 {
		goto c
	}
	H = dZ
	goto V
bs:
	dY = 1
	m.StepsLeft = b - 1
	gU = Fn9715(m, 17007799, 34, dY, x)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == dY {
		k = aR
		l = ap
		n = b5
		o = bZ
		p = b0
		q = b1
		r = b2
		s = R
		t = b3
		u = b4
		v = 0
		goto a
	}
	dZ = gU
	goto bt
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	d3 = d2<<2 + d0
	if uint32(d3) <= uint32(ap) {
		X = d1
		goto o
	}
	aS = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if F == gY {
		goto bv
	}
	d4 = aS + 28
	if uint32(d4) < uint32(d3) {
		aS = d4
		goto bu
	}
	X = d1
o:
	d5 = 2
	aq = (F - d0) >> (uint(d5) % 32)
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d6&d5 == 0 {
		goto bw
	}
	d7 = F
bx:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(d7-8)))
	if aU == aT {
		J = aT
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	switch int32(uint32(g2)>>12)&31 - 2 {
	case 0:
		goto by
	default:
		J = aT
	case 4:
		goto bz
	}
e:
	if 0 <= aq {
		goto bA
	}
	if X != 0 {
		goto p
	}
	aV = aq
	aW = 16984341
i:
	S = 0
	e = d6 & 2147418113
	if uint32(e) <= 1431633920 {
		goto bB
	}
	if e <= 2004287488 {
		goto bC
	}
	g8 = base.B2i32(e == 2004287489)
	if e == 2004287489 {
		goto bD
	}
	cb = base.B2i32(e == 2022178817)
	if e == 2022178817 {
		goto bE
	}
	if e != 2040070145 {
		aZ = cb
		goto g
	}
	y = cb
	z = 16911860
	A = S
b:
	a0 = base.B2i32(X == 0)
	a1 = J
	cc = y
	h = z
	d = X
	f = A
	i = aV
	j = aW
	goto X
bv:
	X = aS
	goto o
bw:
	b6 = F
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	if b7 != 0 {
		goto bG
	}
bH:
	g0 = *(*int32)(unsafe.Add(a, uint32(b6-4)))
	b8 = g0 & -4
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if g1&2 == 0 {
		b6 = b8
		goto bF
	}
	d7 = b8
	goto bx
bG:
	gZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if gZ&126976 == 24576 {
		J = b7
		goto e
	}
	goto bH
by:
	b9 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if b9 == 0 {
		J = aT
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if g3&126976 == 24576 {
		goto bI
	}
	d8 = 0
bJ:
	J = d8
	goto e
bz:
	J = aU
	goto e
bI:
	d8 = b9
	goto bJ
p:
	g4 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	aV = g4
	aW = 16983362
	goto i
bA:
	d9 = 16984341
	if uint32(aq) <= uint32(d2) {
		aV = aq
		aW = d9
		goto i
	}
	if X == 0 {
		aV = aq
		aW = d9
		goto i
	}
	goto p
g:
	y = aZ
	z = 16963913
	A = S
	goto b
bK:
	y = aX
	z = 16955333
	A = S
	goto b
bE:
	y = cb
	z = 16926545
	A = S
	goto b
bD:
	y = g8
	z = 16923587
	A = S
	goto b
bL:
	ec = 16934396
	if J == 0 {
		y = aY
		z = ec
		A = S
		goto b
	}
	ha = *(*int32)(unsafe.Add(a, uint32(J+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha+44)))
	y = aY
	z = ec
	A = hb
	goto b
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 16916182
	A = g9 & -4
	goto b
bB:
	if e <= 572653568 {
		goto bN
	}
	eb = base.B2i32(e != 572653569)
	if eb == 0 {
		goto bO
	}
	ca = base.B2i32(e == 858980353)
	if e == 858980353 {
		goto bM
	}
	if e != 1145307137 {
		aZ = ca
		goto g
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(F-4)))
	y = ca
	z = 16920308
	A = g7 & -4
	goto b
bN:
	aX = base.B2i32(e == 0)
	if e == 0 {
		goto bK
	}
	if e != 286326785 {
		aZ = aX
		goto g
	}
	ea = 16932612
	if J == 0 {
		y = aX
		z = ea
		A = S
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+44)))
	y = aX
	z = ea
	A = g6
	goto b
bO:
	y = eb
	z = 16924324
	A = S
	goto b
bC:
	aY = base.B2i32(e == 1431633921)
	if e == 1431633921 {
		goto bL
	}
	if e != 1717960705 {
		aZ = aY
		goto g
	}
	y = aY
	z = 16934390
	A = S
	goto b
Y:
	if a0 != 0 {
		cN = a0
		K = a1
		cO = cc
		aC = R
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ed = base.B2i32(ar == 0)
	if ar == 0 {
		cN = ar
		K = a1
		cO = ed
		aC = R
		goto n
	}
	G = ar
	cd = base.B2i32(ar&255 == 14)
	ce = ed
	goto Z
aa:
	if cd == 0 {
		goto bP
	}
bQ:
	as = 0
	hf = m.G0
	cg = hf - 16
	if G == as {
		goto j
	}
	if G&3 != 0 {
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if hg&31 != 20 {
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(G+16)))
	at = hh
q:
	ek = at + 16
	el = *(*int32)(unsafe.Add(a, uint32(at+12)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if hq&32 != 0 {
		goto bR
	}
	em = ek
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = el
	a4 = c + 144
	au = c + 112
	cl = el
	goto ab
bP:
	ee = G & 3
	if ee != 0 {
		T = G
		eC = ee
		eD = ce
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	he = base.B2i32(cf&31 != 20)
	if cf&31 != 20 {
		cu = G
		a8 = cf
		ex = he
		goto af
	}
	goto bQ
j:
	if 44799 < uint32(G) {
		goto bT
	}
	ef = 8
bU:
	a2 = int32(uint32(G) >> (uint(ef) % 32))
	if a2 == 0 {
		ck = as
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(hi) <= uint32(a2) {
		ck = as
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ch
	eg = ch + 20
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+16))))
	if hj&1 == 0 {
		goto bV
	}
	ci = eg
bW:
	eh = int32(uint32(a2) >> 9)
	hl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(hl) <= uint32(eh) {
		a3 = as
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(hm+eh<<2)))
	if cj == 0 {
		a3 = as
		goto s
	}
	ei = cj + 20
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if hn&1 != 0 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ho
bY:
	a3 = ej + a2&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = cg + 12
	if a3 == 0 {
		goto bZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	ck = hp
r:
	at = ck
	goto q
bT:
	ef = 12
	goto bU
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(eg)))
	ci = hk
	goto bW
bX:
	ej = ei
	goto bY
bZ:
	at = 0
	goto q
bR:
	hr = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = hr
	goto bS
ac:
	cm = 0
	ht = m.G1
	if ht == 2 {
		goto b0
	}
	Y = a4
	a5 = 128
	cn = 16810838
	a6 = au
	en = cm
	eo = cm
b1:
	hE = m.G1
	if hE == 2 {
		goto b2
	}
	ep = cm
b3:
	hL = m.G1
	if hL == 0 {
		goto b4
	}
	a7 = en
	B = eo
b5:
	hN = m.G1
	if hN == 0 {
		goto b6
	}
	cp = a5
	cq = a7
b7:
	hP = m.G1
	eu = 0
	if base.B2i32(hP == eu)|base.B2i32(ep == eu) != 0 {
		goto b8
	}
	cr = cq
b9:
	hS = m.G1
	if hS == 0 {
		goto ca
	}
cb:
	cs = cr
t:
	hV = m.G1
	if hV == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ew = 1
	h5 = m.G1
	if h5 == ew {
		k = H
		l = a4
		n = au
		o = cl
		p = h
		q = d
		r = f
		s = R
		t = i
		u = j
		v = ew
		goto a
	}
	ct = ev
	goto ad
b0:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 24
	hx = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	hz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	Y = hy
	a5 = hz
	cn = hA
	a6 = hB
	en = hD
	eo = hC
	goto b1
cd:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = cq
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 24
	ev = 0
	goto u
b2:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 4
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	ep = hK
	goto b3
b4:
	hM = m.G0
	eq = hM - 32
	m.G0 = eq
	a7 = base.B2i32(Y == 0)
	B = eq
	goto b5
b6:
	if a7 == 0 {
		goto ce
	}
	es = a7
cf:
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	hO = 520
	*(*uint16)(unsafe.Add(a, uint32(B)+12)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 4072
	et = 0
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = et
	if Y != 0 {
		goto cg
	}
	co = et
ch:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = co
	cp = B + 4
	cq = es
	goto b7
ce:
	er = -1
	if a5 <= 0 {
		cs = er
		goto t
	}
	es = er
	goto cf
cg:
	co = a5 - 1
	goto ch
b8:
	m.StepsLeft = b - 1
	hQ = Fn7333(m, cp, cn, a6)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		goto cd
	}
	cr = hQ
	goto b9
ca:
	if Y == 0 {
		cs = cr
		goto t
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(hU)
	goto cb
cc:
	m.G0 = B + 32
	ev = cs
	goto u
ae:
	L = ct
	N = au
	O = 0
	P = R
	goto d
ag:
	ey = 1
	ez = base.B2i32(a8&127007 == 16410)
	if a8&127007 == 16410 {
		L = cu
		N = ez
		O = ey
		P = R
		goto d
	}
	eA = ez
	eB = ey
	goto ah
aj:
	a9 = 1
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv == 0 {
		L = T
		N = cv
		O = a9
		P = R
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(T+4)))
	h9 = *(*int32)(unsafe.Add(a, uint32(av)))
	ba = (cv - h9) >> 2
	if ba < 0 {
		L = T
		N = ba
		O = a9
		P = av
		goto d
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(av+86))))
	if ia&128 == 0 {
		goto ci
	}
	ic = *(*int32)(unsafe.Add(a, uint32(av+80)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+24)))
	aw = id
cj:
	eE = base.B2i32(uint32(aw) < uint32(ba))
	if uint32(aw) < uint32(ba) {
		L = T
		N = eE
		O = a9
		P = aw
		goto d
	}
	bb = eE
	bc = a9
	cw = aw
	goto ak
ci:
	ib = *(*int32)(unsafe.Add(a, uint32(av+88)))
	aw = ib & 8191
	goto cj
al:
	bd = 0
	ig = m.G1
	if ig == 2 {
		goto ck
	}
	ax = d
	eF = bd
	eG = bd
cl:
	io = m.G1
	if io == 2 {
		goto cm
	}
	cy = bd
cn:
	iv = m.G1
	if iv == 0 {
		goto co
	}
	be = eF
	cz = eG
cp:
	iy = m.G1
	if iy == 0 {
		goto cq
	}
	af = ax
	ag = be
	ay = cz
	eH = bd
cr:
	iC = m.G1
	if iC == 0 {
		goto cs
	}
	az = ag
	eJ = eH
ct:
	iF = m.G1
	if iF == 0 {
		goto cu
	}
	bg = af
cv:
	iG = m.G1
	eK = 0
	if base.B2i32(iG == eK)|base.B2i32(cy == eK) != 0 {
		goto cw
	}
	cA = az
cx:
	iJ = m.G1
	if iJ == 0 {
		aA = cA
		goto v
	}
	eL = bg
	cB = cA
cy:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(cy == 1) != 0 {
		goto cz
	}
	eN = cB
cA:
	aA = eN
v:
	iN = m.G1
	if iN == 0 {
		goto cB
	}
	eO = aA
cC:
	cC = eO
cD:
	iP = m.G1
	if iP == 0 {
		goto cE
	}
	eP = cC
cF:
	bh = eP
k:
	iR = m.G1
	if iR == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	i1 = m.G1
	if i1 == 1 {
		k = H
		l = T
		n = bb
		o = bc
		p = h
		q = d
		r = f
		s = cw
		t = i
		u = j
		v = 2
		goto a
	}
	Z = eT
	goto am
ck:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 12
	ik = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(cx)))
	im = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	in = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	ax = il
	eF = im
	eG = in
	goto cl
x:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = eS
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = eQ
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eR
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = ay
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	eT = 0
	goto w
cm:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	cy = iu
	goto cn
co:
	iw = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	be = 0
	cz = ix & 128
	goto cp
cq:
	if cz != 0 {
		bh = be
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	iz = base.B2i32(bf == 0)
	if bf == 0 {
		bh = be
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	iB = *(*int32)(unsafe.Add(a, uint32(ax)))
	af = iB
	ag = iA
	ay = bf
	eH = iz
	goto cr
cs:
	if af != 0 {
		eI = *(*int32)(unsafe.Add(a, uint32(ag)))
		az = eI
		eJ = base.B2i32(eI == af)
		goto ct
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ag+84))))
	if iD&31 == 0 {
		cC = ag
		goto cD
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag+36)))
	aA = iE
	goto v
cu:
	if eJ != 0 {
		eL = af
		cB = az
		goto cy
	}
	bg = (af - az) >> 2
	goto cv
cw:
	m.StepsLeft = b - 1
	iH = Fn5566(m, ay, bg)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		eQ = bg
		eR = az
		eS = 0
		goto x
	}
	cA = iH
	goto cx
cz:
	m.StepsLeft = b - 1
	iL = Fn5565(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	eM = 1
	iM = m.G1
	if iM == eM {
		eQ = eL
		eR = cB
		eS = eM
		goto x
	}
	eN = iL
	goto cA
cB:
	if aA != 0 {
		bh = aA
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	eO = iO
	goto cC
cE:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	eP = iQ
	goto cF
cG:
	eT = bh
	goto w
an:
	if Z == 0 {
		L = T
		N = bb
		O = bc
		P = Z
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(i3+28)))
	eU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ah == 0 {
		goto y
	}
	if ah&3 != 0 {
		goto y
	}
	if eU&31 == 5 {
		bi = ah
		goto cH
	}
y:
	if eU&8192 != 0 {
		goto cI
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	eV = i4
cJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	bi = i5
cH:
	eW = bi + 16
	eX = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if i6&32 != 0 {
		goto cK
	}
	eY = eW
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = eX
	bj = c + 144
	aB = c + 128
	cE = eX
	goto ao
cI:
	eV = ah + 12
	goto cJ
cK:
	i7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = i7
	goto cL
ap:
	cF = 0
	i9 = m.G1
	if i9 == 2 {
		goto cM
	}
	aa = bj
	bk = 128
	cG = 16902779
	bl = aB
	eZ = cF
	e0 = cF
cN:
	jk = m.G1
	if jk == 2 {
		goto cO
	}
	e1 = cF
cP:
	jr = m.G1
	if jr == 0 {
		goto cQ
	}
	bm = eZ
	C = e0
cR:
	jt = m.G1
	if jt == 0 {
		goto cS
	}
	cI = bk
	cJ = bm
cT:
	jv = m.G1
	e6 = 0
	if base.B2i32(jv == e6)|base.B2i32(e1 == e6) != 0 {
		goto cU
	}
	cK = cJ
cV:
	jy = m.G1
	if jy == 0 {
		goto cW
	}
cX:
	cL = cK
z:
	jB = m.G1
	if jB == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	jL = m.G1
	if jL == 1 {
		k = H
		l = bj
		n = aB
		o = cE
		p = h
		q = d
		r = f
		s = Z
		t = i
		u = j
		v = 3
		goto a
	}
	cM = e7
	goto aq
cM:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 24
	jd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = *(*int32)(unsafe.Add(a, uint32(ai)))
	jf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aa = je
	bk = jf
	cG = jg
	bl = jh
	eZ = jj
	e0 = ji
	goto cN
cZ:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 4
	jH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aa
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = cJ
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK + 24
	e7 = 0
	goto A
cO:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	e1 = jq
	goto cP
cQ:
	js = m.G0
	e2 = js - 32
	m.G0 = e2
	bm = base.B2i32(aa == 0)
	C = e2
	goto cR
cS:
	if bm == 0 {
		goto c0
	}
	e4 = bm
c1:
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aa
	ju = 520
	*(*uint16)(unsafe.Add(a, uint32(C)+12)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 4072
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = e5
	if aa != 0 {
		goto c2
	}
	cH = e5
c3:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = cH
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cH
	cI = C + 4
	cJ = e4
	goto cT
c0:
	e3 = -1
	if bk <= 0 {
		cL = e3
		goto z
	}
	e4 = e3
	goto c1
c2:
	cH = bk - 1
	goto c3
cU:
	m.StepsLeft = b - 1
	jw = Fn7333(m, cI, cG, bl)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		goto cZ
	}
	cK = jw
	goto cV
cW:
	if aa == 0 {
		cL = cK
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jA = 0
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(jA)
	goto cX
cY:
	m.G0 = C + 32
	e7 = cL
	goto A
ar:
	L = cM
	N = aB
	O = 0
	P = Z
	goto d
as:
	ak = base.B2i32(K == 0)
	al = 1
	goto at
au:
	if ak != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	if K&3 != 0 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jP = *(*int32)(unsafe.Add(a, uint32(K)))
	if jP&127007 != 24602 {
		aE = ak
		aF = K
		aG = al
		goto h
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(jQ+32)))
	bn = 0
	jR = m.G0
	cQ = jR - 16
	if 174 < uint32(cP) {
		goto c4
	}
	aD = cP
c5:
	if aD == 0 {
		am = bn
		goto f
	}
	jS = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(jS) <= uint32(aD) {
		am = bn
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = cR
	e8 = cR + 20
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if jT&1 == 0 {
		goto c6
	}
	cS = e8
c7:
	e9 = int32(uint32(aD) >> 9)
	jV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if uint32(jV) <= uint32(e9) {
		bo = bn
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(jW+e9<<2)))
	if cT == 0 {
		bo = bn
		goto B
	}
	fa = cT + 20
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+16))))
	if jX&1 != 0 {
		goto c8
	}
	jY = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = jY
c9:
	bo = fb + aD&511<<3 + 8
B:
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = cQ + 12
	cU = 0
	if bo == cU {
		am = cU
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if cV == 0 {
		am = cU
		goto f
	}
	fc = cV + 16
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if jZ&32 == 0 {
		am = fc
		goto f
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	am = j0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	bp = c + 144
	bq = c + 96
	goto av
c4:
	aD = int32(uint32(cP) >> 4)
	goto c5
c6:
	jU = *(*int32)(unsafe.Add(a, uint32(e8)))
	cS = jU
	goto c7
c8:
	fb = fa
	goto c9
aw:
	cW = 0
	j2 = m.G1
	if j2 == 2 {
		goto da
	}
	ab = bp
	br = 128
	cX = 16811484
	bs = bq
	fd = cW
	fe = cW
db:
	kd = m.G1
	if kd == 2 {
		goto dc
	}
	ff = cW
dd:
	kk = m.G1
	if kk == 0 {
		goto de
	}
	bt = fd
	D = fe
df:
	km = m.G1
	if km == 0 {
		goto dg
	}
	cZ = br
	fj = bt
dh:
	ko = m.G1
	fk = 0
	if base.B2i32(ko == fk)|base.B2i32(ff == fk) != 0 {
		goto di
	}
dj:
	kr = m.G1
	if kr == 0 {
		goto dk
	}
l:
	ku = m.G1
	if ku == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	kE = m.G1
	if kE == 1 {
		k = H
		l = bp
		n = bq
		o = al
		p = h
		q = d
		r = f
		s = aC
		t = i
		u = j
		v = 4
		goto a
	}
	goto ax
da:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 24
	j6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(an)))
	j8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(an)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ab = j7
	br = j8
	cX = j9
	bs = ka
	fd = kc
	fe = kb
	goto db
dm:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = 0
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = fj
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 24
	goto C
dc:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ff = kj
	goto dd
de:
	kl = m.G0
	fg = kl - 32
	m.G0 = fg
	bt = base.B2i32(ab == 0)
	D = fg
	goto df
dg:
	if bt == 0 {
		goto dn
	}
	fh = bt
do:
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ab
	kn = 520
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(kn)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 4072
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = fi
	if ab != 0 {
		goto dp
	}
	cY = fi
dq:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cY
	cZ = D + 4
	fj = fh
	goto dh
dn:
	if br <= 0 {
		goto l
	}
	fh = -1
	goto do
dp:
	cY = br - 1
	goto dq
di:
	m.StepsLeft = b - 1
	kp = Fn7333(m, cZ, cX, bs)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		goto dm
	}
	goto dj
dk:
	if ab == 0 {
		goto l
	}
	ks = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(kt)
	goto l
dl:
	m.G0 = D + 32
	goto C
ay:
	fl = al
	goto az
aB:
	kI = *(*int32)(unsafe.Add(a, uint32(H)))
	kJ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	kK = base.I32_div_s(kI+kJ<<2-d, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kK
	bu = c + 80
	goto aC
aD:
	fm = 0
	kM = m.G1
	if kM == 2 {
		goto dr
	}
	c0 = x
	c1 = 16984368
	aH = bu
	fn = fm
ds:
	kV = m.G1
	if kV == 2 {
		goto dt
	}
	fo = fm
du:
	k2 = m.G1
	if k2 == 0 {
		goto dv
	}
	c3 = fn
dw:
	k4 = m.G1
	fp = 0
	if base.B2i32(k4 == fp)|base.B2i32(fo == fp) != 0 {
		goto dx
	}
	fq = aH
dy:
	k7 = m.G1
	if k7 == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	lh = m.G1
	if lh == 1 {
		k = bu
		l = L
		n = N
		o = O
		p = h
		q = d
		r = f
		s = P
		t = i
		u = j
		v = 5
		goto a
	}
	bx = fr
	goto aE
dr:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 16
	kQ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bv)))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	c0 = kR
	c1 = kS
	aH = kT
	fn = kU
	goto ds
dA:
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = 0
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 4
	ld = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = c3
	le = m.G2
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(le))) = lg + 16
	fr = 0
	goto D
dt:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fo = k1
	goto du
dv:
	k3 = m.G0
	c2 = k3 - 16
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aH
	c3 = c2
	goto dw
dx:
	m.StepsLeft = b - 1
	k5 = Fn9564(m, c0, c1, aH)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		goto dA
	}
	fq = k5
	goto dy
dz:
	m.G0 = c3 + 16
	fr = fq
	goto D
aF:
	lj = base.B2i32(0 <= bx)
	if 0 <= bx {
		fy = lj
		U = L
		V = N
		Q = O
		W = P
		goto aK
	}
	goto c
aG:
	c9 = 0
	ll = m.G1
	if ll == 2 {
		goto dB
	}
	da = x
	db = 16990298
	aI = c9
	fs = c9
dC:
	lu = m.G1
	if lu == 2 {
		goto dD
	}
	ft = c9
dE:
	lB = m.G1
	if lB == 0 {
		goto dF
	}
	dd = fs
dG:
	lD = m.G1
	fu = 0
	if base.B2i32(lD == fu)|base.B2i32(ft == fu) != 0 {
		goto dH
	}
	fv = aI
dI:
	lG = m.G1
	if lG == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lQ = m.G1
	if lQ == 1 {
		k = c4
		l = c5
		n = c6
		o = c7
		p = h
		q = d
		r = f
		s = c8
		t = i
		u = j
		v = 6
		goto a
	}
	bA = fw
	goto aH
dB:
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo - 16
	lp = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(lp)))
	lq = *(*int32)(unsafe.Add(a, uint32(by)))
	lr = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(by)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(by)+12))
	da = lq
	db = lr
	aI = ls
	fs = lt
	goto dC
dK:
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = 0
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL + 4
	lM = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = da
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dd
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 16
	fw = 0
	goto E
dD:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	ft = lA
	goto dE
dF:
	lC = m.G0
	dc = lC - 16
	m.G0 = dc
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = aI
	dd = dc
	goto dG
dH:
	m.StepsLeft = b - 1
	lE = Fn9564(m, da, db, aI)
	a = m.M
	b = m.StepsLeft
	lF = m.G1
	if lF == 1 {
		goto dK
	}
	fv = lE
	goto dI
dJ:
	m.G0 = dd + 16
	fw = fv
	goto E
aI:
	lS = base.B2i32(bA < 0)
	if bA < 0 {
		goto c
	}
	fx = lS
	goto aJ
aL:
	lU = base.I32_rem_s(i, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lU
	bB = c - -64
	goto aM
aN:
	fz = 0
	lW = m.G1
	if lW == 2 {
		goto dL
	}
	de = x
	df = j
	aJ = bB
	fA = fz
dM:
	l9 = m.G1
	if l9 == 2 {
		goto dN
	}
	fB = fz
dO:
	mg = m.G1
	if mg == 0 {
		goto dP
	}
	dh = fA
dQ:
	mi = m.G1
	fC = 0
	if base.B2i32(mi == fC)|base.B2i32(fB == fC) != 0 {
		goto dR
	}
	fD = aJ
dS:
	ml = m.G1
	if ml == 0 {
		goto dT
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	mv = m.G1
	if mv == 1 {
		k = bB
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 7
		goto a
	}
	di = fE
	goto aO
dL:
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ - 16
	l4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	l6 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	de = l5
	df = l6
	aJ = l7
	fA = l8
	goto dM
dU:
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = 0
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq + 4
	mr = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = de
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = dh
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + 16
	fE = 0
	goto F
dN:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	fB = mf
	goto dO
dP:
	mh = m.G0
	dg = mh - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = aJ
	dh = dg
	goto dQ
dR:
	m.StepsLeft = b - 1
	mj = Fn9564(m, de, df, aJ)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		goto dU
	}
	fD = mj
	goto dS
dT:
	m.G0 = dh + 16
	fE = fD
	goto F
aP:
	if di < 0 {
		goto c
	}
	mx = *(*int32)(unsafe.Add(a, uint32(F)))
	if mx&2 != 0 {
		goto dV
	}
	fF = 16846163
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fF
	bE = c + 48
	goto aQ
dV:
	fF = 16781659
	goto dW
aR:
	fG = 0
	mz = m.G1
	if mz == 2 {
		goto dX
	}
	dj = x
	dk = 16983789
	aK = bE
	fH = fG
dY:
	mI = m.G1
	if mI == 2 {
		goto dZ
	}
	fI = fG
d0:
	mP = m.G1
	if mP == 0 {
		goto d1
	}
	dm = fH
d2:
	mR = m.G1
	fJ = 0
	if base.B2i32(mR == fJ)|base.B2i32(fI == fJ) != 0 {
		goto d3
	}
	fK = aK
d4:
	mU = m.G1
	if mU == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m4 = m.G1
	if m4 == 1 {
		k = bE
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 8
		goto a
	}
	dn = fL
	goto aS
dX:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 16
	mD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(mD)))
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	mF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	dj = mE
	dk = mF
	aK = mG
	fH = mH
	goto dY
d6:
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = 0
	mX = m.G2
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mZ + 4
	m0 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = dj
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dm
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 16
	fL = 0
	goto G
dZ:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	fI = mO
	goto d0
d1:
	mQ = m.G0
	dl = mQ - 16
	m.G0 = dl
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = aK
	dm = dl
	goto d2
d3:
	m.StepsLeft = b - 1
	mS = Fn9564(m, dj, dk, aK)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		goto d6
	}
	fK = mS
	goto d4
d5:
	m.G0 = dm + 16
	fL = fK
	goto G
aT:
	if dn < 0 {
		goto c
	}
	bH = base.B2i32(f == 0)
	goto aU
aV:
	if bH != 0 {
		ds = bH
		goto a0
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m8 = base.I32_rem_s(m7, int32(10000))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = m8
	bI = c + 32
	goto aW
aX:
	fM = 0
	na = m.G1
	if na == 2 {
		goto d7
	}
	do = x
	dp = 16984417
	aL = bI
	fN = fM
d8:
	nj = m.G1
	if nj == 2 {
		goto d9
	}
	fO = fM
ea:
	nq = m.G1
	if nq == 0 {
		goto eb
	}
	dr = fN
ec:
	ns = m.G1
	fP = 0
	if base.B2i32(ns == fP)|base.B2i32(fO == fP) != 0 {
		goto ed
	}
	fQ = aL
ee:
	nv = m.G1
	if nv == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nF = m.G1
	if nF == 1 {
		k = bI
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 9
		goto a
	}
	bL = fR
	goto aY
d7:
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd - 16
	ne = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ne)))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ni = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	do = nf
	dp = ng
	aL = nh
	fN = ni
	goto d8
eg:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = 0
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = do
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dr
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 16
	fR = 0
	goto H
d9:
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm - 4
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	fO = np
	goto ea
eb:
	nr = m.G0
	dq = nr - 16
	m.G0 = dq
	*(*int32)(unsafe.Add(a, uint32(dq)+12)) = aL
	dr = dq
	goto ec
ed:
	m.StepsLeft = b - 1
	nt = Fn9564(m, do, dp, aL)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		goto eg
	}
	fQ = nt
	goto ee
ef:
	m.G0 = dr + 16
	fR = fQ
	goto H
aZ:
	nH = base.B2i32(0 <= bL)
	if 0 <= bL {
		fY = nH
		goto a5
	}
	goto c
a1:
	dt = 0
	nJ = m.G1
	if nJ == 2 {
		goto eh
	}
	du = x
	dv = 16990306
	aM = dt
	fS = dt
ei:
	nS = m.G1
	if nS == 2 {
		goto ej
	}
	fT = dt
ek:
	nZ = m.G1
	if nZ == 0 {
		goto el
	}
	dx = fS
em:
	n1 = m.G1
	fU = 0
	if base.B2i32(n1 == fU)|base.B2i32(fT == fU) != 0 {
		goto en
	}
	fV = aM
eo:
	n4 = m.G1
	if n4 == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	oe = m.G1
	if oe == 1 {
		k = ds
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 10
		goto a
	}
	bO = fW
	goto a2
eh:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 16
	nN = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bM)))
	nP = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	du = nO
	dv = nP
	aM = nQ
	fS = nR
	goto ei
eq:
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = 0
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 + 4
	oa = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = du
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dx
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 16
	fW = 0
	goto I
ej:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 4
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	fT = nY
	goto ek
el:
	n0 = m.G0
	dw = n0 - 16
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = aM
	dx = dw
	goto em
en:
	m.StepsLeft = b - 1
	n2 = Fn9564(m, du, dv, aM)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		goto eq
	}
	fV = n2
	goto eo
ep:
	m.G0 = dx + 16
	fW = fV
	goto I
a3:
	og = base.B2i32(bO < 0)
	if bO < 0 {
		goto c
	}
	fX = og
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	bP = c + 16
	goto a7
a8:
	fZ = 0
	oj = m.G1
	if oj == 2 {
		goto er
	}
	dy = x
	dz = 16810805
	aN = bP
	f0 = fZ
es:
	os = m.G1
	if os == 2 {
		goto et
	}
	f1 = fZ
eu:
	oz = m.G1
	if oz == 0 {
		goto ev
	}
	dB = f0
ew:
	oB = m.G1
	f2 = 0
	if base.B2i32(oB == f2)|base.B2i32(f1 == f2) != 0 {
		goto ex
	}
	f3 = aN
ey:
	oE = m.G1
	if oE == 0 {
		goto ez
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oO = m.G1
	if oO == 1 {
		k = bP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 11
		goto a
	}
	bS = f4
	goto a9
er:
	ok = m.G2
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = om - 16
	on = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(on)))
	oo = *(*int32)(unsafe.Add(a, uint32(bQ)))
	op = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	oq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	or = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	dy = oo
	dz = op
	aN = oq
	f0 = or
	goto es
eA:
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = 0
	oH = m.G2
	oI = m.G2
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = oJ + 4
	oK = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dy
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = dB
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN + 16
	f4 = 0
	goto J
et:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	f1 = oy
	goto eu
ev:
	oA = m.G0
	dA = oA - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = aN
	dB = dA
	goto ew
ex:
	m.StepsLeft = b - 1
	oC = Fn9564(m, dy, dz, aN)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		goto eA
	}
	f3 = oC
	goto ey
ez:
	m.G0 = dB + 16
	f4 = f3
	goto J
ba:
	oQ = base.B2i32(bS < 0)
	if bS < 0 {
		goto c
	}
	dC = oQ
	goto bb
bc:
	if Q != 0 {
		gd = dC
		goto bi
	}
	f5 = c + 144
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	dD = f5
	goto bd
be:
	f6 = 0
	oT = m.G1
	if oT == 2 {
		goto eB
	}
	dE = x
	dF = 16819134
	aO = c
	f7 = f6
eC:
	o2 = m.G1
	if o2 == 2 {
		goto eD
	}
	f8 = f6
eE:
	o9 = m.G1
	if o9 == 0 {
		goto eF
	}
	dH = f7
eG:
	pb = m.G1
	f9 = 0
	if base.B2i32(pb == f9)|base.B2i32(f8 == f9) != 0 {
		goto eH
	}
	ga = aO
eI:
	pe = m.G1
	if pe == 0 {
		goto eJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	po = m.G1
	if po == 1 {
		k = dD
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 12
		goto a
	}
	bV = gb
	goto bf
eB:
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW - 16
	oX = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(bT)))
	oZ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	dE = oY
	dF = oZ
	aO = o0
	f7 = o1
	goto eC
eK:
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = 0
	ph = m.G2
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(ph))) = pj + 4
	pk = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dE
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dH
	pl = m.G2
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pn + 16
	gb = 0
	goto K
eD:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	f8 = o8
	goto eE
eF:
	pa = m.G0
	dG = pa - 16
	m.G0 = dG
	*(*int32)(unsafe.Add(a, uint32(dG)+12)) = aO
	dH = dG
	goto eG
eH:
	m.StepsLeft = b - 1
	pc = Fn9564(m, dE, dF, aO)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		goto eK
	}
	ga = pc
	goto eI
eJ:
	m.G0 = dH + 16
	gb = ga
	goto K
bg:
	pq = base.B2i32(bV < 0)
	if bV < 0 {
		goto c
	}
	gc = pq
	goto bh
bj:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aP = base.B2i32(ps&32 == 0)
	goto bk
bl:
	ge = pt
	goto bm
bn:
	pu = m.G1
	if base.B2i32(pu == 0)|base.B2i32(g == 13) != 0 {
		goto eL
	}
	dN = aP
eM:
	p1 = m.G1
	gk = 0
	if base.B2i32(p1 == gk)&base.B2i32(dN < gk) != 0 {
		goto c
	}
	gl = dN
	goto bo
eL:
	dI = 0
	pv = m.G1
	if pv == 2 {
		goto eN
	}
	dJ = x
	dK = 16911243
	aQ = dI
	gf = dI
eO:
	pE = m.G1
	if pE == 2 {
		goto eP
	}
	gg = dI
eQ:
	pL = m.G1
	if pL == 0 {
		goto eR
	}
	dM = gf
eS:
	pN = m.G1
	gh = 0
	if base.B2i32(pN == gh)|base.B2i32(gg == gh) != 0 {
		goto eT
	}
	gi = aQ
eU:
	pQ = m.G1
	if pQ == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p0 = m.G1
	if p0 == 1 {
		k = aP
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 13
		goto a
	}
	dN = gj
	goto eM
eN:
	pw = m.G2
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	*(*int32)(unsafe.Add(a, uint32(pw))) = py - 16
	pz = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(pz)))
	pA = *(*int32)(unsafe.Add(a, uint32(bW)))
	pB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	pD = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	dJ = pA
	dK = pB
	aQ = pC
	gf = pD
	goto eO
eW:
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = 0
	pT = m.G2
	pU = m.G2
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(pT))) = pV + 4
	pW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dJ
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dM
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ + 16
	gj = 0
	goto L
eP:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	gg = pK
	goto eQ
eR:
	pM = m.G0
	dL = pM - 16
	m.G0 = dL
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = aQ
	dM = dL
	goto eS
eT:
	m.StepsLeft = b - 1
	pO = Fn9564(m, dJ, dK, aQ)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		goto eW
	}
	gi = pO
	goto eU
eV:
	m.G0 = dM + 16
	gj = gi
	goto L
bp:
	gm = 0
	p3 = m.G1
	if p3 == 2 {
		goto eX
	}
	bY = 10
	ac = x
	gn = gm
eY:
	qb = m.G1
	if qb == 2 {
		goto eZ
	}
	gp = gm
e0:
	qi = m.G1
	if qi == 0 {
		goto e1
	}
	dQ = gn
e2:
	ql = m.G1
	gr = 0
	if base.B2i32(ql == gr)|base.B2i32(gp == gr) != 0 {
		goto e3
	}
e4:
	qo = m.G1
	if qo == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	qy = m.G1
	if qy == 1 {
		k = gl
		l = U
		n = V
		o = Q
		p = h
		q = d
		r = f
		s = W
		t = i
		u = j
		v = 14
		goto a
	}
	goto c
eX:
	p4 = m.G2
	p5 = m.G2
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = p6 - 12
	p7 = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(p7)))
	p8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	p9 = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	bY = p8
	ac = qa
	gn = p9
	goto eY
e5:
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = 0
	qr = m.G2
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = qt + 4
	qu = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(qu)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bY
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = dQ
	qv = m.G2
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qv))) = qx + 12
	goto m
eZ:
	qc = m.G2
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = qe - 4
	qf = m.G2
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	gp = qh
	goto e0
e1:
	gq = bY & 255
	qj = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	if gq == qj {
		goto e6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	qk = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if dP != qk {
		*(*int32)(unsafe.Add(a, uint32(ac)+20)) = dP + 1
		*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(bY)
		goto m
	}
e6:
	dQ = gq
	goto e2
e3:
	m.StepsLeft = b - 1
	qm = Fn9711(m, ac, dQ)
	a = m.M
	b = m.StepsLeft
	qn = m.G1
	if qn == 1 {
		goto e5
	}
	goto e4
bq:
	m.G0 = c + 288
	goto br
}
func Fn9453(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cT, cU, cV, cW, cX, h, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c, d, bk, bl, bm, bn, u, v, w, bo, c8, c9, da, db, dc int32
	var dd, de, C, df, dg, bp, bq, br, dh, aI, bs, g, i, aJ, D, di int32
	var bt, R, s, dj, bu, aK, bv, dk, S, dl, dm, bw, bx, by, bz, T int32
	var U, j, r, aL, bA, bB, dn, aM, do, V, W, bC, aN, bD, dp, dq int32
	var X, aO, dr, Y, aP, Z, aQ, ds, bE, dt, du, aa, dv, bF, bG, dw int32
	var bH, bI, t, E, F, G, dx, ab, bJ, bK, bL, dy, bM, bN, bO, bP int32
	var bQ, dz, bR, dA, e, n, bS, bT, ac, ad, ae, dB, aR, bU, af, dC int32
	var x, k, dD, bV, dE, dF, bW, dG, aS, dH, dI, dJ, aT, dK, bX, bY int32
	var aU, ag, bZ, b0, b1, aV, H, aW, I, b2, b3, ah, b4, b5, dL, ai int32
	var dM, aj, b6, aX, ak, b7, aY, J, K, al, b8, aZ, b9, o, p, a0 int32
	var dN, a1, dO, a2, dP, a3, dQ, ca, a4, dR, a5, dS, cb, a6, dT, a7 int32
	var dU, a8, dV, am, dW, dX, dY, dZ, d0, d1, L, d2, d3, d4, d5, d6 int32
	var cc, cd, ce, y, cf, d7, d8, d9, ea, eb, ec, ed, cg, ee, ch, ef int32
	var a9, an, z, eg, eh, ei, ao, ba, ej, ci, ek, el, bb, cj, ck, em int32
	var cl, N, en, cm, bc, cn, ap, co, cp, cq, cr, cs, bd, ct, cu, eo int32
	var cv, cw, cx, cy, cz, ep, eq, er, es, et, eu, ev, O, ew, ex, ey int32
	var cA, ez, be, eA, A, B, q, P, aq, ar, as, at, au, eB, cB, eC int32
	var bf, av, eD, eE, aw, bg, eF, eG, eH, bh, cC, cD, eI, cE, Q, eJ int32
	var cF, bi, cG, ax, cH, cI, cJ, cK, cL, bj, cM, cN, eK, cO, cP, cQ int32
	var cR, cS, eL, eM, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, eN, eO int32
	var eP, eQ, eR, eS, l, eT, eU, eV int32
	f = 0
	cT = m.G1
	if cT == 2 {
		goto h
	}
	c = l0
	d = l1
	bk = f
	bl = f
	bm = f
	bn = f
	u = f
	v = f
	w = f
	bo = f
i:
	c8 = m.G1
	if c8 == 2 {
		goto j
	}
	C = f
k:
	df = m.G1
	if df == 0 {
		goto l
	}
	g = bk
	i = bl
	aJ = bm
	D = bo
m:
	di = m.G1
	if di == 0 {
		goto n
	}
	R = aJ
	s = bn
o:
	dj = m.G1
	if dj == 0 {
		goto p
	}
	bx = g
	by = R
	bz = s
	T = v
	U = w
q:
	j = bx
	r = i
	aL = by
	bA = bz
	bB = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn != 0 {
		goto s
	}
	aM = aL & 1
t:
	do = m.G1
	if do == 0 {
		goto u
	}
	Y = r
	aP = aM
	Z = bA
	aQ = bB
v:
	ds = m.G1
	bE = 0
	if base.B2i32(ds == bE)|base.B2i32(C == bE) != 0 {
		goto w
	}
	aa = Y
x:
	dv = m.G1
	if dv == 0 {
		goto y
	}
	bH = aa
	bI = Z
z:
	t = bH
	E = aP
	F = bI
	G = aQ
d:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	bK = j
	bL = F
B:
	dy = m.G1
	if dy == 0 {
		goto a
	}
	bM = bK
	bN = t
	bO = E
	bP = bL
	bQ = G
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	e = bM
	n = bN
	bS = bO
	bT = bP
	ac = bQ
	ad = T
	ae = U
E:
	dB = m.G1
	if dB == 0 {
		goto F
	}
	x = bS
	k = bT
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(C == 1) != 0 {
		goto J
	}
	aS = e
K:
	dH = m.G1
	if dH == 0 {
		goto L
	}
	aT = aS
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	ai = aT
O:
	dM = m.G1
	if dM == 0 {
		goto P
	}
	a0 = ai
Q:
	dN = m.G1
	if dN == 0 {
		goto R
	}
	a1 = a0
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	a2 = a1
U:
	dP = m.G1
	if dP == 0 {
		goto V
	}
	a3 = a2
W:
	dQ = m.G1
	if dQ == 0 {
		goto X
	}
	a4 = a3
Y:
	dR = m.G1
	if dR == 0 {
		goto Z
	}
	a5 = a4
aa:
	dS = m.G1
	if dS == 0 {
		goto ab
	}
	a6 = a5
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	a7 = a6
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	a8 = a7
ag:
	dV = m.G1
	if dV != 0 {
		goto ah
	}
	am = d + 8
ai:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(C == 2) != 0 {
		goto aj
	}
	be = c
ak:
	eA = m.G1
	if eA == 0 {
		goto al
	}
	A = be
	B = am
	q = a8
	P = n
	aq = x
	ar = k
	as = ac
	at = ad
	au = ae
e:
	eB = m.G1
	if eB == 0 {
		goto am
	}
	bf = aq
	av = as
an:
	eD = m.G1
	if eD == 0 {
		goto ao
	}
	aw = P
	bg = bf
ap:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(C == 3) != 0 {
		goto aq
	}
	bh = aw
ar:
	cC = 1
	if uint32(bh) <= uint32(cC) {
		goto as
	}
	cD = bh
at:
	eI = m.G1
	if eI != 0 {
		goto au
	}
	cE = cD
av:
	Q = cE
aw:
	eJ = m.G1
	if eJ == 0 {
		goto ax
	}
a:
	eM = m.G1
	if eM == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
h:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 40
	cX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cY
	d = c7
	bk = cZ
	bl = c0
	bm = c1
	bn = c2
	u = c3
	v = c4
	w = c5
	bo = c6
	goto i
c:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aH
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = D
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 40
	m.StepsLeft = b
	return
j:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	C = de
	goto k
l:
	dg = m.G0
	bp = 16
	bq = dg - bp
	m.G0 = bq
	br = 12
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(d+br))) = uint8(dh)
	aI = *(*int32)(unsafe.Add(a, uint32(c+br)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aI
	bs = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	g = aI
	i = bs
	aJ = base.B2i32(uint32(aI) < uint32(bs))
	D = bq
	goto m
n:
	if aJ != 0 {
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		R = bt
		s = bt - 91
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
p:
	switch s {
	case 0:
		goto aA
	case 1:
		e = g
		n = i
		bS = R
		bT = s
		ac = u
		ad = v
		ae = w
		goto E
	case 2:
		goto aB
	default:
	}
	bu = R - 38
	switch bu {
	case 0:
		goto aC
	default:
		A = c
		B = d
		q = g
		P = i
		aq = bu
		ar = s
		as = u
		at = v
		au = w
		goto e
	case 7:
		goto aD
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	S = g + 1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = S
	dl = base.B2i32(uint32(i) <= uint32(S))
	if uint32(i) <= uint32(S) {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dm != 58 {
		goto a
	}
	bw = g + 2
	if uint32(i) <= uint32(bw) {
		goto a
	}
	bx = bw
	by = 0
	bz = dl
	T = c + 40
	U = c + 16
	goto q
aC:
	aK = g + 1
	if uint32(i) <= uint32(aK) {
		A = c
		B = d
		q = g
		P = i
		aq = aK
		ar = s
		as = u
		at = v
		au = w
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dk = base.B2i32(bv != 38)
	if bv != 38 {
		A = c
		B = d
		q = g
		P = i
		aq = dk
		ar = s
		as = u
		at = v
		au = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 2
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 1
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g + 1
	goto a
s:
	aM = aL
	goto t
u:
	if aM == 0 {
		goto aE
	}
aF:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = dq
aG:
	aO = 0
	if aO <= base.I32_extend8_s(X) {
		goto aH
	}
	dr = *(*int32)(unsafe.Add(a, uint32(T)))
	Y = r - j
	aP = aO
	Z = dr
	aQ = X
	goto v
aE:
	V = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch W - 92 {
	case 0:
		t = r
		E = V
		F = V
		G = W
		goto d
	case 1:
		goto a
	default:
	}
	if W != 58 {
		X = W
		goto aG
	}
	bC = j + 1
	aN = base.B2i32(uint32(bC) < uint32(r))
	if aN == 0 {
		goto aI
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	dp = base.B2i32(bD == 93)
	if bD == 93 {
		bM = j
		bN = r
		bO = dp
		bP = V
		bQ = aN
		goto C
	}
	goto aF
aI:
	t = r
	E = 0
	F = V
	G = aN
	goto d
aH:
	t = r
	E = aO
	F = 1
	G = X
	goto d
w:
	m.StepsLeft = b - 1
	dt = Fn9124(m, Z, j, Y)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		ay = c
		az = d
		aA = j
		aB = Y
		aC = aP
		aD = Z
		aE = aQ
		aF = T
		aG = U
		aH = 0
		goto c
	}
	aa = dt
	goto x
y:
	bF = 1
	if uint32(aa) <= uint32(bF) {
		goto aJ
	}
	bG = aa
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = dw
	bI = bG
	goto z
aJ:
	bG = bF
	goto aK
A:
	ab = j + F
	bJ = base.B2i32(uint32(ab) < uint32(t))
	if uint32(ab) < uint32(t) {
		j = ab
		r = t
		aL = E
		bA = bJ
		bB = G
		goto r
	}
	bK = ab
	bL = bJ
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	bR = c + 12
	dA = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dA + 1
	goto a
F:
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	bU = 12
	*(*uint8)(unsafe.Add(a, uint32(d+bU))) = uint8(aR)
	af = e + aR
	*(*int32)(unsafe.Add(a, uint32(c+bU))) = af
	if !(uint32(n) <= uint32(af)) {
		dC = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		x = af
		k = dC - 48
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 92
	goto a
H:
	switch k {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		ai = e
		goto O
	default:
		a8 = e
		goto ag
	case 20, 24, 35, 39, 52, 56, 67, 71:
		goto aL
	case 32, 64:
	case 49:
		a4 = e
		goto Y
	case 50:
		a5 = e
		goto aa
	case 53:
		a6 = e
		goto ac
	case 54:
		a3 = e
		goto W
	case 62:
		a0 = e
		goto Q
	case 66:
		a2 = e
		goto U
	case 68:
		a1 = e
		goto S
	case 70:
		a7 = e
		goto ae
	case 72:
		aT = e
		goto M
	}
	goto I
aL:
	bV = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e + bV
	goto a
J:
	m.StepsLeft = b - 1
	dF = Fn9444(m, c)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dG = m.G1
	if dG == bW {
		ay = c
		az = d
		aA = e
		aB = n
		aC = x
		aD = k
		aE = ac
		aF = ad
		aG = ae
		aH = bW
		goto c
	}
	aS = dF
	goto K
L:
	if aS == 0 {
		dI = *(*int32)(unsafe.Add(a, uint32(c+12)))
		dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI-1))))
		*(*int32)(unsafe.Add(a, uint32(d+8))) = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto a
N:
	bX = 12
	bY = c + bX
	aU = 2
	ag = aT + aU
	*(*int32)(unsafe.Add(a, uint32(bY))) = ag
	bZ = D + bX
	b0 = 0
	b1 = n - ag
	if uint32(b1) <= uint32(n) {
		goto aM
	}
	aV = b0
aN:
	H = 0
	aW = b0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == aU {
		b5 = aU
		goto aP
	}
	if H == aV {
		goto aQ
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ag+H))))
	b2 = I - 48
	if uint32(b2&255) <= 9 {
		ah = b2
		goto f
	}
	if uint32((I-97)&255) <= 5 {
		goto aR
	}
	if 6 <= uint32((I-65)&255) {
		goto aS
	}
	b3 = I - 55
aT:
	ah = b3
f:
	b4 = H + 1
	if uint32(ah) < 16 {
		H = b4
		aW = ah + aW<<4
		goto aO
	}
	b5 = b4 - 1
aP:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b5
aU:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aW
	dL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ag + dL
	goto a
aM:
	aV = b1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aV
	goto aU
aR:
	ah = I - 87
	goto f
aS:
	b3 = -1
	goto aT
P:
	aj = 1
	b6 = n - x
	if uint32(n) < uint32(b6) {
		goto aV
	}
	aX = b6
aW:
	if aX == 1 {
		o = k
		p = aj
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	b7 = ak - 48
	if 10 <= uint32(b7&255) {
		goto aX
	}
	aY = b7
aY:
	if 7 < uint32(aY) {
		o = k
		p = aj
		goto b
	}
	J = aY + k<<3
	K = 2
	if aX == K {
		o = J
		p = K
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ai+3))))
	b8 = al - 48
	if 10 <= uint32(b8&255) {
		goto aZ
	}
	aZ = b8
a0:
	if 7 < uint32(aZ) {
		o = J
		p = K
		goto b
	}
	b9 = 3
	o = J<<(uint(b9)%32) | aZ
	p = b9
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x + p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	goto a
aV:
	aX = 0
	goto aW
aX:
	if uint32((ak-97)&255) < 6 {
		o = k
		p = aj
		goto b
	}
	if 6 <= uint32((ak-65)&255) {
		o = k
		p = aj
		goto b
	}
	aY = ak - 55
	goto aY
aZ:
	if uint32((al-97)&255) < 6 {
		o = J
		p = K
		goto b
	}
	if 6 <= uint32((al-65)&255) {
		o = J
		p = K
		goto b
	}
	aZ = al - 55
	goto a0
R:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 10
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a0 + 2
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a1 + 2
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 13
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a2 + 2
	goto a
X:
	ca = 12
	*(*int32)(unsafe.Add(a, uint32(d+8))) = ca
	*(*int32)(unsafe.Add(a, uint32(c+ca))) = a3 + 2
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 7
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a4 + 2
	goto a
ab:
	cb = 8
	*(*int32)(unsafe.Add(a, uint32(d+cb))) = cb
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a5 + 2
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 27
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a6 + 2
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 11
	*(*int32)(unsafe.Add(a, uint32(c+12))) = a7 + 2
	goto a
ah:
	am = d
	goto ai
aj:
	dX = m.G1
	if dX == 2 {
		goto a1
	}
	cc = 0
	cd = f
	ce = f
	y = c
	cf = f
a2:
	d7 = m.G1
	if d7 == 2 {
		goto a3
	}
	cg = f
a4:
	ee = m.G1
	if ee == 0 {
		goto a5
	}
	a9 = cc
	an = ce
	z = cf
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	ao = a9
	ba = cd
a8:
	ej = m.G1
	ci = 0
	if base.B2i32(ej == ci)|base.B2i32(cg == ci) != 0 {
		goto a9
	}
	bb = ao
ba:
	cj = 1
	if uint32(bb) <= uint32(cj) {
		goto bb
	}
	ck = bb
bc:
	em = m.G1
	if em != 0 {
		goto bd
	}
	cl = ck
be:
	N = cl
bf:
	en = m.G1
	if en == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ez = m.G1
	if ez == 1 {
		ay = c
		az = am
		aA = a8
		aB = n
		aC = x
		aD = k
		aE = ac
		aF = ad
		aG = ae
		aH = 2
		goto c
	}
	be = cA
	goto ak
a1:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = d6
	cd = d3
	ce = d4
	y = d2
	cf = d5
	goto a2
bh:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = z
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	cA = 0
	goto g
a3:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	cg = ed
	goto a4
a5:
	ch = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ef = int32(*(*int8)(unsafe.Add(a, uint32(ch))))
	a9 = base.B2i32(0 <= ef)
	an = 1
	z = ch
	goto a6
a7:
	if a9 != 0 {
		N = an
		goto bf
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(y+40)))
	ao = ei
	ba = eh - z
	goto a8
a9:
	m.StepsLeft = b - 1
	ek = Fn9124(m, ao, z, ba)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bh
	}
	bb = ek
	goto ba
bb:
	ck = cj
	goto bc
bd:
	cl = an
	goto be
bg:
	cm = N & 3
	bc = 0
	if 4 <= uint32(N) {
		goto bi
	}
	cr = bc
	cs = bc
bj:
	bd = cr + z
	ct = cs
	cu = cm
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cv = eo | ct<<8
	cw = 1
	cx = cu - cw
	if cx != 0 {
		bd = bd + cw
		ct = cv
		cu = cx
		goto bk
	}
	cy = cv
bl:
	cz = y + 12
	ep = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = N + ep
	cA = cy
	goto g
bi:
	cn = bc
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = cn + 4
	if ap != N&-4 {
		cn = ap
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(ap+z-4)))
	cp = 16711935
	cq = base.I32_rotr(co&cp, int32(8)) | base.I32_rotr(co, int32(24))&cp
	if cm == 0 {
		cy = cq
		goto bl
	}
	cr = ap
	cs = cq
	goto bj
al:
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	goto a
am:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cB
	eC = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	bf = base.B2i32(0 <= eC)
	av = cB
	goto an
ao:
	if bf != 0 {
		Q = av
		goto aw
	}
	eE = *(*int32)(unsafe.Add(a, uint32(A+40)))
	aw = P - q
	bg = eE
	goto ap
aq:
	m.StepsLeft = b - 1
	eG = Fn9124(m, bg, q, aw)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		ay = A
		az = B
		aA = q
		aB = aw
		aC = bg
		aD = ar
		aE = av
		aF = at
		aG = au
		aH = 3
		goto c
	}
	bh = eG
	goto ar
as:
	cD = cC
	goto at
au:
	cE = av
	goto av
ax:
	cF = Q & 3
	bi = 0
	if 4 <= uint32(Q) {
		goto bn
	}
	cK = bi
	cL = bi
bo:
	bj = q + cL
	cM = cK
	cN = cF
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cO = eK | cM<<8
	cP = 1
	cQ = cN - cP
	if cQ != 0 {
		bj = bj + cP
		cM = cO
		cN = cQ
		goto bp
	}
	cR = cO
bq:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = cR
	cS = A + 12
	eL = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = Q + eL
	goto a
bn:
	cG = bi
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = cG + 4
	if ax != Q&-4 {
		cG = ax
		goto br
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q+ax-4)))
	cI = 16711935
	cJ = base.I32_rotr(cH&cI, int32(8)) | base.I32_rotr(cH, int32(24))&cI
	if cF == 0 {
		cR = cJ
		goto bq
	}
	cK = cJ
	cL = ax
	goto bo
ay:
	m.G0 = D + 16
	goto az
}
