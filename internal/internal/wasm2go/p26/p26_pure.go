package p26

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p16"
	"unsafe"
)

func Fn140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, eE, eF, eG, eH, eI, V, eJ, eK, eL, eM, eN, eO, eP, c, ax int32
	var C, aj, L, cT, D, eQ, eR, eS, eT, eU, eV, eW, e, eX, eY, cU int32
	var n, eZ, e0, cV, ay, aZ, e1, cW, e2, cX, e3, e4, e5, cY, a0, e6 int32
	var e7, e8, cZ, c0, e9, fa, c1, az, a1, fb, c2, fc, c3, fd, fe, ff int32
	var c4, b0, fg, fh, b1, fi, fj, fk, c5, c6, fl, fm, c7, aA, a2, fn int32
	var c8, fo, fp, fq, fr, c9, a3, fs, ft, fu, a4, A, fv, b2, fw, fx int32
	var fy, a5, da, b3, aB, db, a6, fz, a7, fA, fB, aC, dc, fC, dd, a8 int32
	var aD, N, aE, a9, fD, de, fE, fF, fG, fH, df, ba, fI, fJ, fK, W int32
	var E, y, dg, dh, fL, fM, fN, F, f, fO, fP, bb, fQ, di, fR, fS int32
	var b4, fT, bc, fU, b5, fV, fW, fX, fY, fZ, b6, f0, f1, f2, bd, dj int32
	var dk, f3, f4, f5, f6, f7, f8, f9, dl, ga, dm, be, X, gb, dn, b7 int32
	var b8, b9, gc, do, gd, ge, bf, gf, gg, dp, dq, dr, gh, ds, gi, dt int32
	var gj, gk, gl, gm, gn, gp, ca, gq, gr, gs, du, gt, ak, gu, gv, bg int32
	var gw, dv, bh, O, aF, gx, dw, gy, gz, gA, gB, dx, bi, gC, gD, gE int32
	var al, am, an, bj, gF, dy, dz, bk, gG, gH, gI, ao, ap, aq, bl, gJ int32
	var dA, dB, bm, gK, gL, gM, aG, ar, as, bn, gN, dC, dD, bo, gO, gP int32
	var gQ, aH, at, au, bp, gR, dE, dF, bq, gS, gT, gU, q, B, r, P int32
	var d, gV, gW, gX, br, gY, dG, gZ, g0, g1, g2, g3, cb, g4, g5, g6 int32
	var bs, cc, dH, g7, g8, g9, ha, hb, hc, hd, dI, he, hf, cd, hg, dJ int32
	var dK, hh, hi, dL, hj, hk, hl, hm, hn, ho, hp, ce, hq, hr, hs, dM int32
	var ht, cf, hu, bt, hv, hw, hx, aI, x, hy, dN, hz, hA, hB, hC, hD int32
	var hE, bu, hF, hG, hH, hI, Y, cg, dO, ch, hJ, hK, hL, hM, hN, hO int32
	var hP, Q, hQ, hR, bv, hS, dP, ci, hT, hU, hV, hW, hX, bw, hY, hZ int32
	var h0, h1, Z, z, R, dQ, h2, h3, h4, h5, h6, h7, h8, aJ, h9, dR int32
	var dS, aK, ia, cj, aL, ib, dT, dU, ic, id, aM, ie, ig, aN, aO, ih int32
	var dV, ii, dW, ij, bx, ik, by, il, dX, im, in, ck, io, dY, dZ, cl int32
	var d0, ip, d1, d2, d3, d4, iq, ir, cm, is, it, iu, bz, bA, bB, bC int32
	var bD, iv, iw, ix, iy, iz, iA, bE, iB, iC, iD, cn, iE, p, iF, d5 int32
	var iG, d6, iH, bF, co, cp, iI, iJ, d7, iK, o, iL, aP, iM, d8, bG int32
	var aQ, iN, cq, cr, iO, iP, cs, iQ, d9, bH, aR, iR, ct, cu, iS, iT int32
	var cv, iU, ea, bI, aS, iV, cw, cx, iW, iX, cy, iY, eb, bJ, aT, iZ int32
	var cz, cA, i0, i1, cB, i2, ec, cC, bK, i3, i4, i5, aa, ab, ac, ad int32
	var ae, i6, i7, i8, i9, ja, jb, bL, jc, jd, je, jf, jg, jh, ed, I int32
	var ji, af, jj, ee, jk, jl, G, jm, jn, bM, jo, cD, jp, jq, jr, js int32
	var jt, cE, ju, jv, jw, bN, ef, eg, jx, jy, jz, jA, jB, jC, jD, eh int32
	var jE, ei, bO, ag, jF, ej, cF, cG, cH, jG, ek, jH, jI, bP, jJ, jK int32
	var el, em, en, jL, eo, jM, ep, jN, jO, jP, jQ, jR, jS, cI, jT, jU int32
	var jV, eq, jW, av, jX, jY, jZ, bQ, j0, er, bR, S, es, et, j1, j2 int32
	var j3, j4, eu, bS, j5, j6, j7, ev, T, bT, ah, j8, j9, U, ka, ew int32
	var kb, kc, H, kd, ke, kf, kg, s, t, u, v, w, kh, cJ, cK, J int32
	var cL, cM, ki, kj, kk, ex, ey, kl, cN, km, kn, ko, kp, kq, kr, cO int32
	var ks, kt, ku, cP, bU, bV, kv, kw, kx, ky, kz, kA, kB, cQ, kC, kD int32
	var ez, kE, eA, kF, kG, cR, kH, eB, kI, kJ, eC, eD, kK, kL, kM, kN int32
	var kO, kP, cS, kQ, kR, kS, kT, kU, aU, aV, aw, aW, aX, kV, kW, kX int32
	var bW, bX, aY, bY, bZ, kY, kZ, k0, g, h, i, j, k, l, k1, k2 int32
	var k3, k4, k5, k6, ai, k7, k8, k9 int32
	var la, lb, lc, ld int64
	K = 0
	eE = m.G1
	if eE == 2 {
		goto w
	}
	c = l0
	ax = l1
	C = l2
	aj = l3
	L = K
	cT = K
	D = K
x:
	eQ = m.G1
	if eQ == 2 {
		goto y
	}
	e = K
z:
	eX = m.G1
	if eX == 0 {
		goto A
	}
	n = cT
B:
	eZ = m.G1
	if eZ == 0 {
		goto C
	}
	ay = ax
	aZ = aj
D:
	e1 = m.G1
	if ay != 0 {
		goto E
	}
	cW = 1
F:
	if cW != 0 {
		goto G
	}
	a0 = aZ
H:
	e6 = m.G1
	if e6 == 0 {
		goto I
	}
	cZ = ay
	c0 = a0
J:
	e9 = m.G1
	if e9 == 0 {
		goto K
	}
	az = cZ
	a1 = c0
L:
	fb = m.G1
	if az != 0 {
		goto M
	}
	c2 = 1
N:
	if c2 != 0 {
		goto O
	}
	b0 = a1
P:
	fg = m.G1
	if fg == 0 {
		goto Q
	}
	c5 = az
	c6 = b0
R:
	fl = m.G1
	if fl == 0 {
		goto S
	}
	aA = c5
	a2 = c6
T:
	fn = m.G1
	if aA != 0 {
		goto U
	}
	c8 = 1
V:
	if c8 != 0 {
		goto W
	}
	a3 = a2
X:
	fs = m.G1
	if fs == 0 {
		goto Y
	}
	a4 = aA
	A = a3
Z:
	fv = m.G1
	if fv != 0 {
		goto aa
	}
	b2 = base.B2i32(A == 0)
ab:
	fw = m.G1
	if fw == 0 {
		goto ac
	}
	a8 = a4
	aD = C
	N = A
	aE = b2
	a9 = D
ad:
	fD = m.G1
	if aE != 0 {
		goto ae
	}
	de = 1
af:
	if de != 0 {
		goto ag
	}
	ba = a8
ah:
	fI = m.G1
	if fI == 0 {
		goto ai
	}
	W = ba
	E = aD
	y = N
	dg = aE
	dh = a9
aj:
	fL = m.G1
	if fL == 0 {
		goto ak
	}
	F = dg
	f = dh
al:
	fO = m.G1
	if fO == 0 {
		goto am
	}
	bb = W
an:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 4) != 0 {
		goto ao
	}
	b4 = bb
ap:
	fT = m.G1
	if fT == 0 {
		goto aq
	}
	bc = b4
ar:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 5) != 0 {
		goto as
	}
	ak = bc
at:
	gu = m.G1
	if gu == 0 {
		goto au
	}
	bh = E
	O = y
	aF = F
av:
	gx = m.G1
	if aF != 0 {
		goto aw
	}
	dw = 1
ax:
	if dw != 0 {
		goto ay
	}
	bi = bh
az:
	gC = m.G1
	if gC == 0 {
		goto aA
	}
	al = ak
	am = bi
	an = O
	bj = aF
aB:
	gF = m.G1
	if gF == 0 {
		goto aC
	}
	bk = bj
aD:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 7) != 0 {
		goto aE
	}
aF:
	gI = m.G1
	if gI == 0 {
		s = al
		t = am
		u = an
		v = bk
		w = f
		goto b
	}
	ao = al
	ap = am
	aq = an
	bl = bk
aG:
	gJ = m.G1
	if gJ == 0 {
		goto aH
	}
	bm = bl
aI:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 8) != 0 {
		goto aJ
	}
aK:
	gM = m.G1
	if gM == 0 {
		s = ao
		t = ap
		u = aq
		v = bm
		w = f
		goto b
	}
	aG = ao
	ar = ap
	as = aq
	bn = bm
aL:
	gN = m.G1
	if gN == 0 {
		goto aM
	}
	bo = bn
aN:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(e == 9) != 0 {
		goto aO
	}
aP:
	gQ = m.G1
	if gQ == 0 {
		s = aG
		t = ar
		u = as
		v = bo
		w = f
		goto b
	}
	aH = aG
	at = ar
	au = as
	bp = bo
aQ:
	gR = m.G1
	if gR == 0 {
		goto aR
	}
	bq = bp
aS:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 10) != 0 {
		goto aT
	}
aU:
	gU = m.G1
	if gU == 0 {
		s = aH
		t = at
		u = au
		v = bq
		w = f
		goto b
	}
	q = aH
	B = at
	r = au
	P = bq
	d = f
d:
	gV = m.G1
	if gV == 0 {
		goto aV
	}
	br = P
aW:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(e == 11) != 0 {
		goto aX
	}
	cf = br
aY:
	hu = m.G1
	if hu != 0 {
		goto aZ
	}
	bt = base.B2i32(cf == 0)
a0:
	hv = m.G1
	if hv == 0 {
		goto a1
	}
	aI = B
	x = bt
a2:
	hy = m.G1
	if aI != 0 {
		goto a3
	}
	dN = 1
a4:
	if dN != 0 {
		goto a5
	}
	I = aI
a6:
	ji = m.G1
	if ji == 0 {
		goto a7
	}
	af = q
a8:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(e == 13) != 0 {
		goto a9
	}
	G = r
ba:
	jm = m.G1
	if jm == 0 {
		goto bb
	}
	bM = af
bc:
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(e == 14) != 0 {
		goto bd
	}
	av = bM
be:
	jX = m.G1
	jY = m.G1
	if jY != 0 {
		goto bf
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = n + 32
	if bQ == 0 {
		s = av
		t = I
		u = bQ
		v = x
		w = d
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = er
	S = bQ
	es = base.B2i32(uint32(bQ) <= uint32(j0-er))
bg:
	if es != 0 {
		goto bh
	}
	et = 1
bi:
	if et != 0 {
		goto bj
	}
	bS = bR
bk:
	j5 = m.G1
	if j5 == 0 {
		goto bl
	}
	ev = av
	T = bS
	bT = S
	ah = x
bm:
	j8 = m.G1
	if j8 == 0 {
		goto bn
	}
	U = ev
bo:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(e == 16) != 0 {
		goto bp
	}
	H = bT
bq:
	kd = m.G1
	if kd == 0 {
		goto br
	}
bs:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(e == 17) != 0 {
		goto bt
	}
bu:
	s = U
	t = T
	u = H
	v = ah
	w = d
b:
	kh = m.G1
	if kh == 0 {
		goto bv
	}
	cJ = s
	cK = t
	J = u
	cL = v
	cM = w
bw:
	ki = m.G1
	if ki == 0 {
		goto bx
	}
by:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 18) != 0 {
		goto bz
	}
bA:
	kU = m.G1
	if kU == 0 {
		goto bB
	}
	aU = cJ
	aV = cK
	aw = J
	aW = cL
	aX = cM
g:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(e == 19) != 0 {
		goto bC
	}
bD:
	kX = m.G1
	if kX == 0 {
		goto bE
	}
	bW = aU
	bX = aV
	aY = aw
	bY = aW
	bZ = aX
h:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(e == 20) != 0 {
		goto bF
	}
bG:
	k0 = m.G1
	if k0 == 0 {
		goto bH
	}
	m.StepsLeft = b
	return
w:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 28
	eI = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	eK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(V)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(V)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = eJ
	ax = eP
	C = eK
	aj = eL
	L = eM
	cT = eN
	D = eO
	goto x
a:
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = l
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 + 4
	k6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = k
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 28
	m.StepsLeft = b
	return
y:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	e = eW
	goto z
A:
	eY = m.G0
	cU = eY + -64
	m.G0 = cU
	n = cU
	goto B
C:
	switch aj {
	case 0:
		cZ = ax
		c0 = aj
		goto J
	default:
		a4 = ax
		A = aj
		goto Z
	case 2:
	case 6:
		c5 = ax
		c6 = aj
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = base.B2i32(3 < uint32(e0-cV))
	aZ = cV
	goto D
E:
	cW = e1
	goto F
G:
	e2 = m.G1
	cX = 0
	if base.B2i32(e2 == cX)|base.B2i32(e == cX) != 0 {
		goto bI
	}
bJ:
	e4 = m.G1
	if e4 != 0 {
		goto bK
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = e5
bL:
	a0 = cY
	goto H
bI:
	m.StepsLeft = b - 1
	Fn85(m, c, 4)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		g = ay
		h = C
		i = aZ
		j = L
		k = D
		l = 0
		goto a
	}
	goto bJ
bK:
	cY = aZ
	goto bL
I:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(a0+e7))) = 1819047278
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e8 + 4
	s = ay
	t = C
	u = a0
	v = L
	w = D
	goto b
K:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = base.B2i32(4 < uint32(fa-c1))
	a1 = c1
	goto L
M:
	c2 = fb
	goto N
O:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 1) != 0 {
		goto bM
	}
bN:
	fe = m.G1
	if fe != 0 {
		goto bO
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = ff
bP:
	b0 = c4
	goto P
bM:
	m.StepsLeft = b - 1
	Fn85(m, c, 5)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	fd = m.G1
	if fd == c3 {
		g = az
		h = C
		i = a1
		j = L
		k = D
		l = c3
		goto a
	}
	goto bN
bO:
	c4 = a1
	goto bP
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = b0 + fh
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(b1)+4)) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b1))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fk + 5
	s = az
	t = C
	u = b1
	v = L
	w = D
	goto b
S:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = base.B2i32(3 < uint32(fm-c7))
	a2 = c7
	goto T
U:
	c8 = fn
	goto V
W:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 2) != 0 {
		goto bQ
	}
bR:
	fq = m.G1
	if fq != 0 {
		goto bS
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = fr
bT:
	a3 = c9
	goto X
bQ:
	m.StepsLeft = b - 1
	Fn85(m, c, 4)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		g = aA
		h = C
		i = a2
		j = L
		k = D
		l = 2
		goto a
	}
	goto bR
bS:
	c9 = a2
	goto bT
Y:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(a3+ft))) = 1702195828
	fu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fu + 4
	s = aA
	t = C
	u = a3
	v = L
	w = D
	goto b
aa:
	b2 = L
	goto ab
ac:
	if b2 == 0 {
		goto bU
	}
bV:
	fy = base.B2i32(A&1 == 0)
	if A&1 == 0 {
		q = a4
		B = C
		r = A
		P = fy
		d = D
		goto d
	}
	a5 = A >> 1
	da = A >> 31
	b3 = 19
	aB = a5 ^ da - da
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 10
	a6 = base.I32_div_u_s(aB, db)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aB-a6*db)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(b3+(n+32)))) = uint8(fz)
	a7 = b3 - 1
	fA = base.B2i32(9 < uint32(aB))
	if 9 < uint32(aB) {
		b3 = a7
		aB = a6
		goto bW
	}
	if a5 < 0 {
		goto bX
	}
	aC = a7
bY:
	if aC == 19 {
		s = a6
		t = aC
		u = a6
		v = fA
		w = a5
		goto b
	}
	dc = 19 - aC
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = dd
	aD = aC
	N = dc
	aE = base.B2i32(uint32(dc) <= uint32(fC-dd))
	a9 = a5
	goto ad
bU:
	fx = base.B2i32(A&3 == 0)
	if A&3 == 0 {
		W = a4
		E = C
		y = A
		dg = fx
		dh = D
		goto aj
	}
	goto bV
bX:
	fB = 45
	*(*uint8)(unsafe.Add(a, uint32(a7+(n+32)))) = uint8(fB)
	aC = a7 - 1
	goto bY
ae:
	de = fD
	goto af
ag:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 3) != 0 {
		goto bZ
	}
b0:
	fG = m.G1
	if fG != 0 {
		goto b1
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	df = fH
b2:
	ba = df
	goto ah
bZ:
	m.StepsLeft = b - 1
	Fn85(m, c, N)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		g = a8
		h = aD
		i = N
		j = aE
		k = a9
		l = 3
		goto a
	}
	goto b0
b1:
	df = a8
	goto b2
ai:
	if N != 0 {
		goto b3
	}
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + fK
	s = ba
	t = aD
	u = N
	v = aE
	w = a9
	goto b
b3:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, fJ+ba, aD+n+33, N)
	goto b4
ak:
	fM = *(*int32)(unsafe.Add(a, uint32(y)))
	fN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	F = fN
	f = fM&31 - 4
	goto al
am:
	switch f {
	case 0:
		aH = W
		at = E
		au = y
		bp = F
		goto aQ
	case 1:
		aG = W
		ar = E
		as = y
		bn = F
		goto aL
	default:
		q = W
		B = E
		r = y
		P = F
		d = f
		goto d
	case 3:
		ao = W
		ap = E
		aq = y
		bl = F
		goto aG
	case 4:
		al = W
		am = E
		an = y
		bj = F
		goto aB
	case 6:
	}
	fP = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = fP
	goto an
ao:
	di = 0
	m.StepsLeft = b - 1
	fR = Fn5050(m, y, bb, di, di)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		g = bb
		h = E
		i = y
		j = F
		k = f
		l = 4
		goto a
	}
	b4 = fR
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b4
	bc = n + 32
	goto ar
as:
	b5 = 0
	fV = m.G1
	if fV == 2 {
		goto b5
	}
	bd = bc
	dj = b5
	dk = b5
b6:
	f3 = m.G1
	if f3 == 2 {
		goto b7
	}
	dl = b5
b8:
	ga = m.G1
	if ga == 0 {
		goto b9
	}
	be = dj
	X = dk
ca:
	gb = m.G1
	if gb == 0 {
		goto cb
	}
	b9 = be
cc:
	gc = m.G1
	do = 0
	if base.B2i32(gc == do)|base.B2i32(dl == do) != 0 {
		goto cd
	}
	bf = X
ce:
	gf = m.G1
	if gf == 0 {
		goto cf
	}
	dp = b9
cg:
	dq = dp
	dr = bf
ch:
	gh = m.G1
	if gh == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = m.G1
	if gt == 1 {
		g = bc
		h = E
		i = y
		j = F
		k = f
		l = 5
		goto a
	}
	ak = du
	goto at
b5:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	f1 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	bd = f0
	dj = f2
	dk = f1
	goto b6
cj:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = 0
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = bd
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	du = 0
	goto j
b7:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	dl = f9
	goto b8
b9:
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = base.B2i32(dm == 0)
	X = dm
	goto ca
cb:
	if be != 0 {
		b8 = be
		goto k
	}
	dn = X & 3
	if dn != 0 {
		b8 = dn
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b7&31 == 5 {
		dq = b7
		dr = X
		goto ch
	}
	b8 = b7
k:
	b9 = b8
	goto cc
cd:
	m.StepsLeft = b - 1
	gd = Fn2845(m, X, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto cj
	}
	bf = gd
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	gg = *(*int32)(unsafe.Add(a, uint32(bf)))
	dp = gg
	goto cg
ci:
	ds = dr + 12
	if dq&8192 != 0 {
		goto ck
	}
	dt = ds
cl:
	du = dt
	goto j
ck:
	gi = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = gi
	goto cl
au:
	gv = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(gv)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = n + 32
	if bg == 0 {
		s = ak
		t = E
		u = bg
		v = F
		w = f
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = dv
	O = bg
	aF = base.B2i32(uint32(bg) <= uint32(gw-dv))
	goto av
aw:
	dw = gx
	goto ax
ay:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 6) != 0 {
		goto cm
	}
cn:
	gA = m.G1
	if gA != 0 {
		goto co
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = gB
cp:
	bi = dx
	goto az
cm:
	m.StepsLeft = b - 1
	Fn85(m, c, O)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = ak
		h = bh
		i = O
		j = aF
		k = f
		l = 6
		goto a
	}
	goto cn
co:
	dx = bh
	goto cp
aA:
	if O != 0 {
		goto cq
	}
cr:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + gE
	s = ak
	t = bi
	u = O
	v = aF
	w = f
	goto b
cq:
	gD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, gD+bi, ak, O)
	goto cr
aC:
	dy = *(*int32)(unsafe.Add(a, _consts[4]))
	dz = base.B2i32(dy != bj)
	if dy != bj {
		q = al
		B = am
		r = an
		P = dz
		d = f
		goto d
	}
	bk = dz
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn145(m, c, al, am, an)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = al
		h = am
		i = an
		j = bk
		k = f
		l = 7
		goto a
	}
	goto aF
aH:
	dA = *(*int32)(unsafe.Add(a, _consts[5]))
	dB = base.B2i32(dA != bl)
	if dA != bl {
		q = ao
		B = ap
		r = aq
		P = dB
		d = f
		goto d
	}
	bm = dB
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn146(m, c, ao, ap, aq)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		g = ao
		h = ap
		i = aq
		j = bm
		k = f
		l = 8
		goto a
	}
	goto aK
aM:
	dC = *(*int32)(unsafe.Add(a, _consts[6]))
	dD = base.B2i32(dC != bn)
	if dC != bn {
		q = aG
		B = ar
		r = as
		P = dD
		d = f
		goto d
	}
	bo = dD
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn144(m, c, c, ar, as)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		g = aG
		h = ar
		i = as
		j = bo
		k = f
		l = 9
		goto a
	}
	goto aP
aR:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	dF = base.B2i32(dE != bp)
	if dE != bp {
		q = aH
		B = at
		r = au
		P = dF
		d = f
		goto d
	}
	bq = dF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn148(m, c, c, at, au)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		g = aH
		h = at
		i = au
		j = bq
		k = f
		l = 10
		goto a
	}
	goto aU
aV:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+35)))
	if gW == 1 {
		cJ = q
		cK = B
		J = r
		cL = P
		cM = d
		goto bw
	}
	gX = *(*int32)(unsafe.Add(a, _consts[8]))
	br = gX
	goto aW
aX:
	dG = 0
	gZ = m.G1
	if gZ == 2 {
		goto cs
	}
	bs = r
	cc = br
	dH = dG
ct:
	g7 = m.G1
	if g7 == 2 {
		goto cu
	}
	dI = dG
cv:
	he = m.G1
	if he == 0 {
		goto cw
	}
	cd = dH
cx:
	hg = m.G1
	dJ = 0
	if base.B2i32(hg == dJ)|base.B2i32(dI == dJ) != 0 {
		goto cy
	}
	dL = bs
cz:
	hj = m.G1
	if hj == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ht = m.G1
	if ht == 1 {
		g = q
		h = B
		i = r
		j = br
		k = d
		l = 11
		goto a
	}
	cf = dM
	goto aY
cs:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	bs = g4
	cc = g5
	dH = g6
	goto ct
cB:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = dK
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = bs
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cd
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	dM = 0
	goto l
cu:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dI = hd
	goto cv
cw:
	hf = *(*int32)(unsafe.Add(a, _consts[9]))
	cd = hf
	goto cx
cy:
	dK = 0
	m.StepsLeft = b - 1
	hh = Fn4926(m, cd, bs, cc, dK)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		goto cB
	}
	dL = hh
	goto cz
cA:
	dM = dL
	goto l
aZ:
	bt = cf
	goto a0
a1:
	if bt != 0 {
		ev = q
		T = B
		bT = r
		ah = bt
		goto bm
	}
	hw = *(*int32)(unsafe.Add(a, _consts[8]))
	hx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aI = hx
	x = hw
	goto a2
a3:
	dN = hy
	goto a4
a5:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 12) != 0 {
		goto cC
	}
cD:
	jg = m.G1
	if jg != 0 {
		goto cE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ed = jh
cF:
	I = ed
	goto a6
cC:
	hA = m.G1
	if hA == 2 {
		goto cG
	}
	Y = q
	cg = K
	dO = K
	ch = K
cH:
	hJ = m.G1
	if hJ == 2 {
		goto cI
	}
	Q = K
cJ:
	hQ = m.G1
	if hQ == 0 {
		goto cK
	}
	bv = dO
cL:
	hS = m.G1
	dP = 0
	if base.B2i32(hS == dP)|base.B2i32(Q == dP) != 0 {
		goto cM
	}
	p = ch
cN:
	iF = m.G1
	if iF == 0 {
		goto cO
	}
	co = cg
	cp = bv
cP:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(Q == 1) != 0 {
		goto cQ
	}
	o = co
cR:
	iL = m.G1
	if iL == 0 {
		goto cS
	}
	bG = Y
	aQ = cp
cT:
	iN = m.G1
	if iN == 0 {
		goto cU
	}
	cr = bG
cV:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(Q == 2) != 0 {
		goto cW
	}
cX:
	cs = cr
m:
	iQ = m.G1
	if iQ == 0 {
		goto cY
	}
	bH = cs
	aR = aQ
cZ:
	iR = m.G1
	if iR == 0 {
		goto c0
	}
	cu = bH
c1:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(Q == 3) != 0 {
		goto c2
	}
c3:
	cv = cu
n:
	iU = m.G1
	if iU == 0 {
		goto c4
	}
	bI = cv
	aS = aR
c5:
	iV = m.G1
	if iV == 0 {
		goto c6
	}
	cx = bI
c7:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(Q == 4) != 0 {
		goto c8
	}
c9:
	cy = cx
o:
	iY = m.G1
	if iY == 0 {
		goto da
	}
	bJ = cy
	aT = aS
db:
	iZ = m.G1
	if iZ == 0 {
		goto dc
	}
	cA = bJ
dd:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(Q == 5) != 0 {
		goto de
	}
df:
	cB = cA
p:
	i2 = m.G1
	if i2 == 0 {
		goto dg
	}
	cC = cB
	bK = o
dh:
	i3 = m.G1
	if i3 == 0 {
		goto di
	}
dj:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(Q == 6) != 0 {
		goto dk
	}
e:
	jf = m.G1
	if jf == 1 {
		g = q
		h = aI
		i = r
		j = x
		k = d
		l = 12
		goto a
	}
	goto cD
cG:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	Y = hF
	cg = hI
	dO = hG
	ch = hH
	goto cH
c:
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = ae
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 4
	jb = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aa
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = ad
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 16
	goto e
cI:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	Q = hP
	goto cJ
cK:
	hR = *(*int32)(unsafe.Add(a, _consts[10]))
	bv = hR
	goto cL
cM:
	ci = 0
	hT = m.G1
	if hT == 2 {
		goto dl
	}
	Z = bv
	z = 36
	R = 17107704
	dQ = ci
dm:
	h2 = m.G1
	if h2 == 2 {
		goto dn
	}
	aJ = ci
do:
	h9 = m.G1
	if h9 == 0 {
		goto dp
	}
	dS = ci
	aK = dQ
dq:
	ia = m.G1
	if ia == 0 {
		goto dr
	}
	aL = aK
ds:
	ib = m.G1
	dT = 0
	if base.B2i32(ib == dT)|base.B2i32(aJ == dT) != 0 {
		goto dt
	}
	aM = R
du:
	ie = m.G1
	if ie == 0 {
		goto dv
	}
	aN = aM
	aO = aL
q:
	ih = m.G1
	if base.B2i32(ih == 0)|base.B2i32(aJ == 1) != 0 {
		goto dw
	}
	bx = aN
dx:
	ik = m.G1
	if ik != 0 {
		goto dy
	}
	by = bx + 16
dz:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aJ == 2) != 0 {
		goto dA
	}
	ck = z
dB:
	io = m.G1
	if io == 0 {
		goto dC
	}
dD:
	dY = by
	dZ = ck
	cl = bx
	d0 = aO
dE:
	ip = m.G1
	if ip == 0 {
		goto dF
	}
	d1 = dY
	d2 = dZ
	d3 = cl
	d4 = d0
dG:
	iq = m.G1
	if iq == 0 {
		goto dH
	}
	cm = d1
dI:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(aJ == 3) != 0 {
		goto dJ
	}
dK:
	iu = m.G1
	if iu == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iE = m.G1
	if iE == 1 {
		aa = Y
		ab = cg
		ac = bv
		ad = ch
		ae = 0
		goto c
	}
	p = cn
	goto cN
dl:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(bw)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Z = hY
	z = hZ
	R = h0
	dQ = h1
	goto dm
f:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = bD
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bz
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bC
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 16
	cn = 0
	goto i
dn:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	aJ = h8
	goto do
dp:
	dR = *(*int32)(unsafe.Add(a, uint32(R+32)))
	dS = base.B2i32(dR&2 == 0)
	aK = dR
	goto dq
dr:
	if dS != 0 {
		aN = R
		aO = aK
		goto q
	}
	if aK&1 == 0 {
		d1 = Z
		d2 = z
		d3 = R
		d4 = aK
		goto dG
	}
	cj = z + 16
	if 320 < uint32(cj) {
		aN = R
		aO = cj
		goto q
	}
	aL = cj
	goto ds
dt:
	dU = 0
	m.StepsLeft = b - 1
	ic = Fn1446(m, Z, 2, dU, R, aL)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		bz = Z
		bA = z
		bB = R
		bC = aL
		bD = dU
		goto f
	}
	aM = ic
	goto du
dv:
	ig = base.B2i32(z == 0)
	if z == 0 {
		dY = ig
		dZ = z
		cl = aM
		d0 = aL
		goto dE
	}
	base.MemoryFill(m, aM+16, int32(0), z)
	cn = aM
	goto i
dw:
	dV = 0
	m.StepsLeft = b - 1
	ii = Fn1446(m, Z, dV, dV, aN, 20)
	a = m.M
	b = m.StepsLeft
	dW = 1
	ij = m.G1
	if ij == dW {
		bz = Z
		bA = z
		bB = aN
		bC = aO
		bD = dW
		goto f
	}
	bx = ii
	goto dx
dy:
	by = Z
	goto dz
dA:
	dX = 1
	m.StepsLeft = b - 1
	im = Fn1441(m, dX, z)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == dX {
		bz = by
		bA = z
		bB = bx
		bC = aO
		bD = 2
		goto f
	}
	ck = im
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(by))) = ck
	goto dD
dF:
	cn = cl
	goto i
dH:
	ir = *(*int32)(unsafe.Add(a, _consts[11]))
	cm = ir
	goto dI
dJ:
	m.StepsLeft = b - 1
	Fn1016(m, cm, 16778580, 0)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		bz = cm
		bA = d2
		bB = d3
		bC = d4
		bD = 3
		goto f
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	d5 = p + 16
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	d6 = iG & 2
	if d6 == 0 {
		goto dM
	}
	bF = d5
dN:
	*(*int32)(unsafe.Add(a, uint32(bF)+28)) = 1024
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = 100
	co = bF
	cp = d6
	goto cP
dM:
	iH = *(*int32)(unsafe.Add(a, uint32(d5)))
	bF = iH
	goto dN
cQ:
	m.StepsLeft = b - 1
	iJ = Fn1043(m, p, 17107704)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	iK = m.G1
	if iK == d7 {
		aa = Y
		ab = co
		ac = cp
		ad = p
		ae = d7
		goto c
	}
	o = iJ
	goto cR
cS:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = iM
	la = *(*int64)(unsafe.Add(a, uint32(aP)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(aP)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ld
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = o
	d8 = *(*int32)(unsafe.Add(a, uint32(o)))
	bG = base.B2i32(d8 == 0)
	aQ = d8
	goto cT
cU:
	if bG != 0 {
		cs = bG
		goto m
	}
	cq = aQ & 3
	if cq != 0 {
		cs = cq
		goto m
	}
	cr = cq
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn1499(m, p, aQ)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		aa = cr
		ab = o
		ac = aQ
		ad = p
		ae = 2
		goto c
	}
	goto cX
cY:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = base.B2i32(d9 == 0)
	aR = d9
	goto cZ
c0:
	if bH != 0 {
		cv = bH
		goto n
	}
	ct = aR & 3
	if ct != 0 {
		cv = ct
		goto n
	}
	cu = ct
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1499(m, p, aR)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		aa = cu
		ab = o
		ac = aR
		ad = p
		ae = 3
		goto c
	}
	goto c3
c4:
	ea = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bI = base.B2i32(ea == 0)
	aS = ea
	goto c5
c6:
	if bI != 0 {
		cy = bI
		goto o
	}
	cw = aS & 3
	if cw != 0 {
		cy = cw
		goto o
	}
	cx = cw
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1499(m, p, aS)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == 1 {
		aa = cx
		ab = o
		ac = aS
		ad = p
		ae = 4
		goto c
	}
	goto c9
da:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bJ = base.B2i32(eb == 0)
	aT = eb
	goto db
dc:
	if bJ != 0 {
		cB = bJ
		goto p
	}
	cz = aT & 3
	if cz != 0 {
		cB = cz
		goto p
	}
	cA = cz
	goto dd
de:
	m.StepsLeft = b - 1
	Fn1499(m, p, aT)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		aa = cA
		ab = o
		ac = aT
		ad = p
		ae = 5
		goto c
	}
	goto df
dg:
	ec = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cC = base.B2i32(ec == 0)
	bK = ec
	goto dh
di:
	if cC != 0 {
		goto e
	}
	if bK&3 != 0 {
		goto e
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1499(m, p, bK)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		aa = cC
		ab = bK
		ac = aT
		ad = p
		ae = 6
		goto c
	}
	goto e
cE:
	ed = aI
	goto cF
a7:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = I
	af = n + 16
	goto a8
a9:
	ee = 1
	m.StepsLeft = b - 1
	jk = Fn5050(m, r, x, ee, af)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == ee {
		g = af
		h = I
		i = r
		j = x
		k = d
		l = 13
		goto a
	}
	G = jk
	goto ba
bb:
	if G == 0 {
		aU = af
		aV = I
		aw = G
		aW = x
		aX = d
		goto g
	}
	if G&3 != 0 {
		aU = af
		aV = I
		aw = G
		aW = x
		aX = d
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(G)))
	if jn&31 != 5 {
		aU = af
		aV = I
		aw = G
		aW = x
		aX = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = G
	bM = n + 32
	goto bc
bd:
	cD = 0
	jp = m.G1
	if jp == 2 {
		goto dO
	}
	bN = bM
	ef = cD
	eg = cD
dP:
	jx = m.G1
	if jx == 2 {
		goto dQ
	}
	eh = cD
dR:
	jE = m.G1
	if jE == 0 {
		goto dS
	}
	bO = ef
	ag = eg
dT:
	jF = m.G1
	if jF == 0 {
		goto dU
	}
	cH = bO
dV:
	jG = m.G1
	ek = 0
	if base.B2i32(jG == ek)|base.B2i32(eh == ek) != 0 {
		goto dW
	}
	bP = ag
dX:
	jJ = m.G1
	if jJ == 0 {
		goto dY
	}
	el = cH
dZ:
	em = el
	en = bP
d0:
	jL = m.G1
	if jL == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jW = m.G1
	if jW == 1 {
		g = bM
		h = I
		i = G
		j = x
		k = d
		l = 14
		goto a
	}
	av = eq
	goto be
dO:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 12
	jt = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = *(*int32)(unsafe.Add(a, uint32(cE)))
	jv = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bN = ju
	ef = jw
	eg = jv
	goto dP
d2:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = 0
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = bN
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cH
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 12
	eq = 0
	goto r
dQ:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	eh = jD
	goto dR
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = base.B2i32(ei == 0)
	ag = ei
	goto dT
dU:
	if bO != 0 {
		cG = bO
		goto s
	}
	ej = ag & 3
	if ej != 0 {
		cG = ej
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cF&31 == 5 {
		em = cF
		en = ag
		goto d0
	}
	cG = cF
s:
	cH = cG
	goto dV
dW:
	m.StepsLeft = b - 1
	jH = Fn2845(m, ag, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		goto d2
	}
	bP = jH
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	jK = *(*int32)(unsafe.Add(a, uint32(bP)))
	el = jK
	goto dZ
d1:
	eo = en + 12
	if em&8192 != 0 {
		goto d3
	}
	ep = eo
d4:
	eq = ep
	goto r
d3:
	jM = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = jM
	goto d4
bf:
	bR = I
	S = G
	es = x
	goto bg
bh:
	et = jX
	goto bi
bj:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 15) != 0 {
		goto d5
	}
d6:
	j3 = m.G1
	if j3 != 0 {
		goto d7
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eu = j4
d8:
	bS = eu
	goto bk
d5:
	m.StepsLeft = b - 1
	Fn85(m, c, S)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		g = av
		h = bR
		i = S
		j = x
		k = d
		l = 15
		goto a
	}
	goto d6
d7:
	eu = bR
	goto d8
bl:
	if S != 0 {
		goto d9
	}
ea:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S + j7
	s = av
	t = bS
	u = S
	v = x
	w = d
	goto b
d9:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, j6+bS, av, S)
	goto ea
bn:
	j9 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = j9
	goto bo
bp:
	ew = 0
	m.StepsLeft = b - 1
	kb = Fn5050(m, bT, U, ew, ew)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = U
		h = T
		i = bT
		j = ah
		k = d
		l = 16
		goto a
	}
	H = kb
	goto bq
br:
	if H == 0 {
		bW = U
		bX = T
		aY = H
		bY = ah
		bZ = d
		goto h
	}
	if H&3 != 0 {
		bW = U
		bX = T
		aY = H
		bY = ah
		bZ = d
		goto h
	}
	ke = *(*int32)(unsafe.Add(a, uint32(H)))
	if ke&31 != 5 {
		bW = U
		bX = T
		aY = H
		bY = ah
		bZ = d
		goto h
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn144(m, c, c, T, H)
	a = m.M
	b = m.StepsLeft
	kg = m.G1
	if kg == 1 {
		g = U
		h = T
		i = H
		j = ah
		k = d
		l = 17
		goto a
	}
	goto bu
bv:
	m.G0 = n - -64
	m.StepsLeft = b
	return
bx:
	if J == 0 {
		goto t
	}
	if J&3 != 0 {
		goto t
	}
	kj = *(*int32)(unsafe.Add(a, uint32(J+4)))
	cN = kj
u:
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	goto by
t:
	switch J {
	case 0:
		ey = 17863916
		goto eb
	default:
	case 6:
		goto ec
	}
	if J&1 != 0 {
		goto ed
	}
	ex = 17865128
ee:
	ey = ex
eb:
	kl = *(*int32)(unsafe.Add(a, uint32(ey)))
	cN = kl
	goto u
ec:
	kk = *(*int32)(unsafe.Add(a, _consts[12]))
	cN = kk
	goto u
ed:
	ex = 17863836
	goto ee
bz:
	kn = m.G1
	if kn == 2 {
		goto ef
	}
	cP = J
	bU = 16873300
	bV = n
eg:
	kv = m.G1
	if kv == 2 {
		goto eh
	}
	cQ = 0
ei:
	kC = m.G1
	if kC == 0 {
		goto ej
	}
ek:
	kE = m.G1
	eA = 0
	if base.B2i32(kE == eA)|base.B2i32(cQ == eA) != 0 {
		goto el
	}
	cR = bU
em:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(cQ == 1) != 0 {
		goto en
	}
eo:
	kJ = m.G1
	if kJ == 0 {
		goto ep
	}
eq:
	kT = m.G1
	if kT == 1 {
		g = cJ
		h = cK
		i = J
		j = cL
		k = cM
		l = 18
		goto a
	}
	goto bA
ef:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cO)))
	kt = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cP = ks
	bU = kt
	bV = ku
	goto eg
v:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = eD
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cP
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = bV
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 12
	goto eq
eh:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	cQ = kB
	goto ei
ej:
	kD = m.G0
	ez = kD - 16
	m.G0 = ez
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = bV
	goto ek
el:
	m.StepsLeft = b - 1
	kF = Fn3931(m, bU, bV)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		eC = bU
		eD = 0
		goto v
	}
	cR = kF
	goto em
en:
	m.StepsLeft = b - 1
	Fn158(m, cP, cR)
	a = m.M
	b = m.StepsLeft
	eB = 1
	kI = m.G1
	if kI == eB {
		eC = cR
		eD = eB
		goto v
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	Fn1019(m, aw, 5)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		g = aU
		h = aV
		i = aw
		j = aW
		k = aX
		l = 19
		goto a
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	m.StepsLeft = b - 1
	Fn1019(m, aY, 5)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		g = bW
		h = bX
		i = aY
		j = bY
		k = bZ
		l = 20
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, es, et, eu, ev, ew, f, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, c, aG, e, F, b9, ca, H, cb, cc, I, J int32
	var bj, K, L, eL, eM, eN, eO, eP, eQ, eR, h, eS, eT, cd, ce, cf int32
	var aH, aI, y, d, eU, cg, eV, ch, eW, eX, aj, V, G, eY, ak, eZ int32
	var ci, e0, cj, e1, e2, e3, ck, aJ, e4, e5, e6, e7, e8, z, al, e9 int32
	var fa, aK, cl, fb, bk, fc, fd, fe, cm, bl, ff, fg, fh, fi, cn, aL int32
	var aM, fj, co, fk, am, fl, fm, fn, fo, fp, W, fq, fr, fs, ft, fu int32
	var fv, A, bm, cp, bn, bo, bp, fw, fx, fy, fz, fA, fB, fC, bq, fD int32
	var fE, aN, aO, X, fF, cq, fG, fH, br, fI, fJ, cr, N, bs, fK, fL int32
	var fM, cs, aP, ct, cu, fN, cv, fO, fP, fQ, cw, cx, fR, fS, fT, fU int32
	var cy, cz, cA, cB, fV, fW, fX, fY, fZ, f0, Y, f1, f2, f3, f4, f5 int32
	var cC, i, w, cD, x, O, cE, P, Q, f6, cF, cG, cH, f7, cI, aQ int32
	var aR, f8, aS, f9, cJ, ga, aT, aU, gb, cK, gc, cL, gd, ge, gf, cM int32
	var bt, gg, gh, gi, gj, aV, cN, aW, bu, gk, an, gl, gm, gn, gp, gq int32
	var Z, gr, gs, gt, gu, gv, gw, B, bv, cO, bw, bx, by, gx, gy, gz int32
	var gA, gB, gC, gD, bz, gE, gF, aX, aY, aa, gG, cP, gH, gI, bA, gJ int32
	var gK, cQ, R, bB, gL, gM, gN, cR, aZ, cS, cT, gO, cU, gP, gQ, gR int32
	var cV, cW, gS, gT, gU, gV, cX, cY, cZ, c0, gW, gX, gY, gZ, g0, g1 int32
	var ab, g2, g3, g4, g5, bC, ao, g6, g7, a0, g8, c1, c2, c3, c4, bD int32
	var ap, bE, a1, g9, ha, a2, hb, bF, hc, hd, he, hf, hg, bG, hh, hi int32
	var hj, a3, c5, c6, hk, hl, hm, hn, ho, hp, hq, c7, hr, c8, a4, S int32
	var hs, c9, bH, bI, bJ, ht, da, hu, hv, a5, hw, hx, db, dc, dd, hy int32
	var de, hz, df, hA, hB, hC, hD, hE, hF, bK, hG, hH, hI, dg, hJ, aq int32
	var hK, hL, dh, C, a6, hM, hN, di, a7, a8, hO, dj, hP, hQ, hR, hS int32
	var dk, bL, hT, dl, dm, dn, do, dp, dq, dr, ds, dt, bM, bN, bO, hU int32
	var bP, du, bQ, ar, bR, as, at, hV, hW, hX, dv, dw, hY, au, a9, hZ int32
	var h0, h1, av, aw, ax, ay, az, h2, dx, aA, aB, h3, dy, h4, aC, h5 int32
	var h6, h7, h8, h9, ac, ia, ib, ic, id, ie, ig, D, bS, dz, bT, bU int32
	var bV, ih, ii, ij, ik, il, im, in, bW, io, ip, ba, bb, ad, iq, dA int32
	var ir, is, bX, it, iu, dB, T, bY, iv, iw, ix, dC, bc, dD, dE, iy int32
	var dF, iz, iA, iB, dG, dH, iC, iD, iE, iF, dI, dJ, dK, dL, iG, iH int32
	var iI, iJ, iK, iL, ae, iM, iN, iO, iP, iQ, dM, iR, dN, dO, dP, bd int32
	var iS, iT, aD, iU, aE, iV, iW, iX, iY, iZ, af, i0, i1, i2, i3, i4 int32
	var i5, E, bZ, dQ, b0, b1, b2, i6, i7, i8, i9, ja, jb, jc, b3, jd int32
	var je, be, bf, ag, jf, dR, jg, jh, b4, ji, jj, dS, U, b5, jk, jl int32
	var jm, dT, bg, dU, dV, jn, dW, jo, jp, jq, dX, dY, jr, js, jt, ju int32
	var dZ, d0, d1, d2, jv, jw, jx, jy, jz, jA, ah, jB, jC, jD, jE, jF int32
	var b6, d3, ai, aF, jG, jH, d4, jI, bh, d5, d6, jJ, d7, jK, jL, jM int32
	var d8, b7, jN, jO, jP, jQ, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var jR, ej, ek, el, em, bi, en, eo, ep, eq, er, jS, jT, b8, jU, jV int32
	var jW, j, k, l, n, o, p, q, r, s, t, u, jX, jY, jZ, j0 int32
	var j1, j2, g, j3, j4, j5 int32
	v = 0
	es = m.G1
	if es == 2 {
		goto s
	}
	c = l0
	aG = l1
	e = l2
	F = l3
	b9 = v
	ca = v
	H = v
	cb = v
	cc = v
	I = v
	J = v
	bj = v
	K = v
	L = v
t:
	eL = m.G1
	if eL == 2 {
		goto u
	}
	h = v
v:
	eS = m.G1
	if eS == 0 {
		goto w
	}
	aH = b9
	aI = ca
	y = cb
	d = cc
x:
	eU = m.G1
	if eU == 0 {
		goto y
	}
	aj = aH
	V = aI
	G = bj
z:
	eY = m.G1
	if eY == 0 {
		goto A
	}
	ak = aG
B:
	eZ = m.G1
	if ak != 0 {
		goto C
	}
	ci = 1
D:
	if ci != 0 {
		goto E
	}
	aJ = V
F:
	e4 = m.G1
	if e4 == 0 {
		goto G
	}
	z = ak
	al = aJ
H:
	e9 = m.G1
	fa = m.G1
	if fa != 0 {
		goto I
	}
	aK = base.B2i32(al != G)
J:
	if aK != 0 {
		goto K
	}
	cl = 1
L:
	if cl != 0 {
		goto M
	}
	bl = al
N:
	ff = m.G1
	if ff == 0 {
		goto O
	}
	aL = aK
	aM = bl
P:
	fj = m.G1
	if aL != 0 {
		goto Q
	}
	co = 1
R:
	if co != 0 {
		goto S
	}
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	cC = aM
	i = G
	w = L
V:
	cD = aL
	x = cC
	O = H
	cE = I
	P = J
	Q = K
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = m.G1
	if f6 == 0 {
		goto X
	}
	aQ = cD
	aR = cE
Y:
	f8 = m.G1
	if f8 == 0 {
		goto Z
	}
	aS = aQ
aa:
	f9 = m.G1
	if f9 == 0 {
		goto ab
	}
	aT = aS
	aU = aR
ac:
	gb = m.G1
	if aU != 0 {
		goto ad
	}
	cK = 1
ae:
	if cK != 0 {
		goto af
	}
	bt = aT
ag:
	gg = m.G1
	if gg == 0 {
		goto ah
	}
	aW = bt
	bu = aU
ai:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
ak:
	bC = aW
	ao = bu
c:
	g6 = m.G1
	if g6 == 0 {
		goto al
	}
	a0 = bC
am:
	g8 = m.G1
	if g8 == 0 {
		goto an
	}
	c2 = a0
	c3 = ao
ao:
	c4 = c2
	bD = O
	ap = c3
	bE = P
	a1 = Q
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = m.G1
	if g9 == 0 {
		goto aq
	}
	a2 = c4
ar:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	aq = bD
at:
	hK = m.G1
	if hK == 0 {
		goto au
	}
	C = a2
	a6 = bE
av:
	hM = m.G1
	if hM == 0 {
		goto aw
	}
	a7 = a6
	a8 = a1
ax:
	hO = m.G1
	if a8 != 0 {
		goto ay
	}
	dj = 1
az:
	if dj != 0 {
		goto aA
	}
	bL = a7
aB:
	hT = m.G1
	if hT == 0 {
		goto aC
	}
	dr = C
	ds = bL
	dt = a8
aD:
	bM = dr
	bN = ds
	bO = dt
aE:
	hU = m.G1
	if hU == 0 {
		goto aF
	}
	du = ap
aG:
	bQ = bM
	ar = aq
	bR = du
	as = bN
	at = bO
d:
	hV = m.G1
	if hV == 0 {
		goto aH
	}
	au = bQ
	a9 = bR
aI:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(h == 7) != 0 {
		goto aJ
	}
aK:
	h1 = m.G1
	if h1 == 0 {
		goto aL
	}
	av = au
	aw = ar
	ax = a9
	ay = as
	az = at
aM:
	h2 = m.G1
	if h2 == 0 {
		goto aN
	}
	aA = z
	aB = x
aO:
	h3 = m.G1
	if aA != 0 {
		goto aP
	}
	dy = 1
aQ:
	if dy == 0 {
		ai = aA
		aF = d
		goto b
	}
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(h == 8) != 0 {
		goto aR
	}
aS:
	iQ = m.G1
	if iQ == 0 {
		goto aT
	}
	dO = aA
aU:
	dP = dO
	bd = d
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	aD = dP
aX:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(h == 9) != 0 {
		goto aY
	}
aZ:
	jF = m.G1
	if jF == 0 {
		goto a0
	}
	d3 = bd
a1:
	ai = aD
	aF = d3
b:
	jG = m.G1
	jH = m.G1
	if jH != 0 {
		goto a2
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = d4
	d5 = base.B2i32(d4 != jI)
a3:
	if d5 != 0 {
		goto a4
	}
	d6 = 1
a5:
	if d6 != 0 {
		goto a6
	}
	b7 = bh
a7:
	jN = m.G1
	if jN == 0 {
		goto a8
	}
a9:
	d9 = ai
	ea = av
	eb = b7
	ec = aw
	ed = aF
	ee = ax
	ef = ay
	eg = i
	eh = az
	ei = w
ba:
	jR = m.G1
	if jR == 0 {
		goto bb
	}
	ej = d9
	ek = ea
	el = eb
	em = ec
	bi = ed
	en = ee
	eo = ef
	ep = eg
	eq = eh
	er = ei
bc:
	jS = m.G1
	if jS == 0 {
		goto bd
	}
	b8 = el
be:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(h == 11) != 0 {
		goto bf
	}
bg:
	jW = m.G1
	if jW == 0 {
		goto bh
	}
	m.StepsLeft = b
	return
s:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 56
	ew = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	c = ex
	aG = ey
	e = ez
	F = eA
	b9 = eB
	ca = eC
	H = eK
	cb = eD
	cc = eE
	I = eF
	J = eG
	bj = eH
	K = eI
	L = eJ
	goto t
a:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = u
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = n
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 56
	m.StepsLeft = b
	return
u:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	h = eR
	goto v
w:
	eT = m.G0
	cd = eT - 16
	m.G0 = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aH = base.B2i32(cf == 0)
	aI = cf
	y = cd
	d = ce
	goto x
y:
	if base.B2i32(aH == 0)&base.B2i32(aI <= d) != 0 {
		ej = aG
		ek = aH
		el = aI
		em = H
		bi = d
		en = I
		eo = J
		ep = bj
		eq = K
		er = L
		goto bc
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if cg&8192 != 0 {
		goto bi
	}
	eV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ch = eV
bj:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ch
	V = eW
	G = eX
	goto z
bi:
	ch = int32(uint32(cg)>>15) & 127
	goto bj
A:
	if aj != 0 {
		z = aG
		al = V
		goto H
	}
	ak = base.B2i32(1 < uint32(G-V))
	goto B
C:
	ci = eZ
	goto D
E:
	e0 = m.G1
	cj = 0
	if base.B2i32(e0 == cj)|base.B2i32(h == cj) != 0 {
		goto bk
	}
bl:
	e2 = m.G1
	if e2 != 0 {
		goto bm
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = e3
bn:
	aJ = ck
	goto F
bk:
	m.StepsLeft = b - 1
	Fn85(m, c, 2)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		j = ak
		k = aj
		l = V
		n = H
		o = d
		p = I
		q = J
		r = G
		s = K
		t = L
		u = 0
		goto a
	}
	goto bl
bm:
	ck = V
	goto bn
G:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e6 = 23899
	*(*uint16)(unsafe.Add(a, uint32(aJ+e5))) = uint16(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e7 + 2
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e8 - 1
	d9 = ak
	ea = aj
	eb = aJ
	ec = H
	ed = d
	ee = I
	ef = J
	eg = G
	eh = K
	ei = L
	goto ba
I:
	aK = aj
	goto J
K:
	cl = e9
	goto L
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 1) != 0 {
		goto bo
	}
bp:
	fd = m.G1
	if fd != 0 {
		goto bq
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = fe
br:
	bl = cm
	goto N
bo:
	bk = 1
	m.StepsLeft = b - 1
	Fn85(m, c, bk)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bk {
		j = z
		k = aK
		l = al
		n = H
		o = d
		p = I
		q = J
		r = G
		s = K
		t = L
		u = bk
		goto a
	}
	goto bp
bq:
	cm = al
	goto br
O:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fh = 91
	*(*uint8)(unsafe.Add(a, uint32(bl+fg))) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fi + 1
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = base.B2i32(cn == 0)
	aM = cn
	goto P
Q:
	co = fj
	goto R
S:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(h == 2) != 0 {
		goto bs
	}
bt:
	goto T
bs:
	am = 0
	fl = m.G1
	if fl == 2 {
		goto bu
	}
	A = c
	bm = aM
	cp = am
	bn = am
	bo = am
	bp = am
bv:
	fw = m.G1
	if fw == 2 {
		goto bw
	}
	bq = am
bx:
	fD = m.G1
	if fD == 0 {
		goto by
	}
	aO = bm
	X = cp
bz:
	fF = m.G1
	cq = 0
	if base.B2i32(fF == cq)|base.B2i32(bq == cq) != 0 {
		goto bA
	}
	br = bo
bB:
	fI = m.G1
	if fI == 0 {
		goto bC
	}
	N = aO
	bs = bn
bD:
	fK = m.G1
	fL = m.G1
	if fL != 0 {
		goto bE
	}
	if bs != 0 {
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aP = cs
	ct = base.B2i32(uint32(N) <= uint32(fM-cs))
bF:
	if ct != 0 {
		goto bG
	}
	cu = 1
bH:
	if cu != 0 {
		goto bI
	}
	cx = aP
bJ:
	fR = m.G1
	if fR == 0 {
		goto bK
	}
e:
	fU = m.G1
	if fU == 0 {
		goto bL
	}
f:
	f4 = m.G1
	if f4 == 1 {
		j = z
		k = aL
		l = aM
		n = H
		o = d
		p = I
		q = J
		r = G
		s = K
		t = L
		u = 2
		goto a
	}
	goto bt
bu:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 24
	fp = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	fr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(W)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A = fq
	bm = fv
	cp = fr
	bn = fs
	bo = ft
	bp = fu
	goto bv
g:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cB
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bp
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 24
	goto f
bw:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bq = fC
	goto bx
by:
	fE = m.G0
	aN = fE - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bm
	aO = aN + 12
	X = aN
	goto bz
bA:
	m.StepsLeft = b - 1
	fG = Fn4055(m, aO)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		cy = aO
		cz = bn
		cA = bo
		cB = 0
		goto g
	}
	br = fG
	goto bB
bC:
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = X + 12
	N = cr
	bs = base.B2i32(cr == 0)
	goto bD
bE:
	aP = bs
	ct = bp
	goto bF
bG:
	cu = fK
	goto bH
bI:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(bq == 1) != 0 {
		goto bM
	}
bN:
	fP = m.G1
	if fP != 0 {
		goto bO
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cw = fQ
bP:
	cx = cw
	goto bJ
bM:
	m.StepsLeft = b - 1
	Fn85(m, A, N)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fO = m.G1
	if fO == cv {
		cy = N
		cz = aP
		cA = br
		cB = cv
		goto g
	}
	goto bN
bO:
	cw = aP
	goto bP
bK:
	if N != 0 {
		goto bQ
	}
bR:
	fT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fT + N
	goto e
bQ:
	fS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	base.MemoryCopy(m, fS+cx, br, N)
	goto bR
bL:
	m.G0 = X + 16
	goto f
U:
	cC = 0
	i = F + 8
	w = d + 1
	goto V
X:
	cF = *(*int32)(unsafe.Add(a, uint32(F)))
	cG = 0
	cH = base.B2i32(cF&8192 == cG)
	if cH == cG {
		goto bS
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(i)))
	cI = f7
bT:
	aQ = base.B2i32(cI <= x)
	aR = cH
	goto Y
bS:
	cI = int32(uint32(cF)>>15) & 127
	goto bT
Z:
	if aQ != 0 {
		av = aQ
		aw = O
		ax = aR
		ay = P
		az = Q
		goto aM
	}
	aS = base.B2i32(x == 0)
	goto aa
ab:
	if aS != 0 {
		bC = aS
		ao = aR
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = cJ
	aU = base.B2i32(cJ != ga)
	goto ac
ad:
	cK = gb
	goto ae
af:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(h == 3) != 0 {
		goto bU
	}
bV:
	ge = m.G1
	if ge != 0 {
		goto bW
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cM = gf
bX:
	bt = cM
	goto ag
bU:
	cL = 1
	m.StepsLeft = b - 1
	Fn85(m, c, cL)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == cL {
		j = z
		k = aT
		l = x
		n = O
		o = d
		p = aU
		q = P
		r = i
		s = Q
		t = w
		u = 3
		goto a
	}
	goto bV
bW:
	cM = aT
	goto bX
ah:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gi = 44
	*(*uint8)(unsafe.Add(a, uint32(gh+bt))) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gj + 1
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = base.B2i32(aV == 0)
	if aV == 0 {
		bC = aV
		ao = cN
		goto c
	}
	aW = aV
	bu = cN
	goto ai
aj:
	an = 0
	gl = m.G1
	if gl == 2 {
		goto bY
	}
	B = c
	bv = aW
	cO = an
	bw = an
	bx = an
	by = an
bZ:
	gx = m.G1
	if gx == 2 {
		goto b0
	}
	bz = an
b1:
	gE = m.G1
	if gE == 0 {
		goto b2
	}
	aY = bv
	aa = cO
b3:
	gG = m.G1
	cP = 0
	if base.B2i32(gG == cP)|base.B2i32(bz == cP) != 0 {
		goto b4
	}
	bA = bx
b5:
	gJ = m.G1
	if gJ == 0 {
		goto b6
	}
	R = aY
	bB = bw
b7:
	gL = m.G1
	gM = m.G1
	if gM != 0 {
		goto b8
	}
	if bB != 0 {
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aZ = cR
	cS = base.B2i32(uint32(R) <= uint32(gN-cR))
b9:
	if cS != 0 {
		goto ca
	}
	cT = 1
cb:
	if cT != 0 {
		goto cc
	}
	cW = aZ
cd:
	gS = m.G1
	if gS == 0 {
		goto ce
	}
h:
	gV = m.G1
	if gV == 0 {
		goto cf
	}
i:
	g5 = m.G1
	if g5 == 1 {
		j = z
		k = aW
		l = x
		n = O
		o = d
		p = bu
		q = P
		r = i
		s = Q
		t = w
		u = 4
		goto a
	}
	goto ak
bY:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 24
	gq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(Z)))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	B = gr
	bv = gw
	cO = gs
	bw = gt
	bx = gu
	by = gv
	goto bZ
j:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = c0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = by
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	goto i
b0:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 4
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	bz = gD
	goto b1
b2:
	gF = m.G0
	aX = gF - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bv
	aY = aX + 12
	aa = aX
	goto b3
b4:
	m.StepsLeft = b - 1
	gH = Fn4055(m, aY)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		cX = aY
		cY = bw
		cZ = bx
		c0 = 0
		goto j
	}
	bA = gH
	goto b5
b6:
	gK = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aa + 12
	R = cQ
	bB = base.B2i32(cQ == 0)
	goto b7
b8:
	aZ = bB
	cS = by
	goto b9
ca:
	cT = gL
	goto cb
cc:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(bz == 1) != 0 {
		goto cg
	}
ch:
	gQ = m.G1
	if gQ != 0 {
		goto ci
	}
	gR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cV = gR
cj:
	cW = cV
	goto cd
cg:
	m.StepsLeft = b - 1
	Fn85(m, B, R)
	a = m.M
	b = m.StepsLeft
	cU = 1
	gP = m.G1
	if gP == cU {
		cX = R
		cY = aZ
		cZ = bA
		c0 = cU
		goto j
	}
	goto ch
ci:
	cV = aZ
	goto cj
ce:
	if R != 0 {
		goto ck
	}
cl:
	gU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = gU + R
	goto h
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, gT+cW, bA, R)
	goto cl
cf:
	m.G0 = aa + 16
	goto i
al:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = base.B2i32(g7 == 0)
	goto am
an:
	if a0 != 0 {
		bQ = a0
		ar = O
		bR = ao
		as = P
		at = Q
		goto d
	}
	c1 = base.B2i32(d < 0)
	if d < 0 {
		bQ = c1
		ar = O
		bR = ao
		as = P
		at = Q
		goto d
	}
	c2 = c1
	c3 = w
	goto ao
aq:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ha
	a2 = y + 12
	goto ar
as:
	bF = 0
	hc = m.G1
	if hc == 2 {
		goto cm
	}
	a3 = a2
	c5 = bF
	c6 = bF
cn:
	hk = m.G1
	if hk == 2 {
		goto co
	}
	c7 = bF
cp:
	hr = m.G1
	if hr == 0 {
		goto cq
	}
	a4 = c5
	S = c6
cr:
	hs = m.G1
	if hs == 0 {
		goto cs
	}
	bJ = a4
ct:
	ht = m.G1
	da = 0
	if base.B2i32(ht == da)|base.B2i32(c7 == da) != 0 {
		goto cu
	}
	a5 = S
cv:
	hw = m.G1
	if hw == 0 {
		goto cw
	}
	db = bJ
cx:
	dc = db
	dd = a5
cy:
	hy = m.G1
	if hy == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hJ = m.G1
	if hJ == 1 {
		j = z
		k = a2
		l = x
		n = bD
		o = d
		p = ap
		q = bE
		r = i
		s = a1
		t = w
		u = 5
		goto a
	}
	aq = dg
	goto at
cm:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 12
	hg = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(bG)))
	hi = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	a3 = hh
	c5 = hj
	c6 = hi
	goto cn
cA:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = a3
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = bJ
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	dg = 0
	goto k
co:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	c7 = hq
	goto cp
cq:
	c8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = base.B2i32(c8 == 0)
	S = c8
	goto cr
cs:
	if a4 != 0 {
		bI = a4
		goto l
	}
	c9 = S & 3
	if c9 != 0 {
		bI = c9
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH&31 == 5 {
		dc = bH
		dd = S
		goto cy
	}
	bI = bH
l:
	bJ = bI
	goto ct
cu:
	m.StepsLeft = b - 1
	hu = Fn2845(m, S, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		goto cA
	}
	a5 = hu
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5
	hx = *(*int32)(unsafe.Add(a, uint32(a5)))
	db = hx
	goto cx
cz:
	de = dd + 12
	if dc&8192 != 0 {
		goto cB
	}
	df = de
cC:
	dg = df
	goto k
cB:
	hz = *(*int32)(unsafe.Add(a, uint32(de)))
	df = hz
	goto cC
au:
	hL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = y + 12
	C = dh
	a6 = base.B2i32(dh == 0)
	goto av
aw:
	if a6 != 0 {
		bM = C
		bN = a6
		bO = a1
		goto aE
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = di
	a8 = base.B2i32(uint32(C) <= uint32(hN-di))
	goto ax
ay:
	dj = hO
	goto az
aA:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 6) != 0 {
		goto cD
	}
cE:
	hR = m.G1
	if hR != 0 {
		goto cF
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = hS
cG:
	bL = dk
	goto aB
cD:
	m.StepsLeft = b - 1
	Fn85(m, c, C)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		j = z
		k = C
		l = x
		n = aq
		o = d
		p = ap
		q = a7
		r = i
		s = a8
		t = w
		u = 6
		goto a
	}
	goto cE
cF:
	dk = a7
	goto cG
aC:
	dl = 0
	dm = base.B2i32(C == dl)
	if dm == dl {
		goto cH
	}
	do = dm
cI:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dq = dp + C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	dr = dq
	ds = dp
	dt = do
	goto aD
cH:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dn+bL, aq, C)
	do = dn
	goto cI
aF:
	bP = ap - 1
	if bP != 0 {
		c4 = bM
		bD = aq
		ap = bP
		bE = bN
		a1 = bO
		goto ap
	}
	du = bP
	goto aG
aH:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if hW&32 != 0 {
		goto cJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dv = hX
cK:
	dw = x << 2
	hY = *(*int32)(unsafe.Add(a, uint32(dv+dw)))
	au = hY
	a9 = dw
	goto aI
cJ:
	dv = i
	goto cK
aJ:
	m.StepsLeft = b - 1
	Fn140(m, c, z, e, au)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		j = z
		k = au
		l = x
		n = ar
		o = d
		p = a9
		q = as
		r = i
		s = at
		t = w
		u = 7
		goto a
	}
	goto aK
aL:
	cD = au
	x = x + 1
	O = ar
	cE = a9
	P = as
	Q = at
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	dx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = base.B2i32(dx == 0)
	aB = dx
	goto aO
aP:
	dy = h3
	goto aQ
aR:
	aC = 0
	h5 = m.G1
	if h5 == 2 {
		goto cL
	}
	D = c
	bS = aB
	dz = aC
	bT = aC
	bU = aC
	bV = aC
cM:
	ih = m.G1
	if ih == 2 {
		goto cN
	}
	bW = aC
cO:
	io = m.G1
	if io == 0 {
		goto cP
	}
	bb = bS
	ad = dz
cQ:
	iq = m.G1
	dA = 0
	if base.B2i32(iq == dA)|base.B2i32(bW == dA) != 0 {
		goto cR
	}
	bX = bU
cS:
	it = m.G1
	if it == 0 {
		goto cT
	}
	T = bb
	bY = bT
cU:
	iv = m.G1
	iw = m.G1
	if iw != 0 {
		goto cV
	}
	if bY != 0 {
		goto m
	}
	ix = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bc = dC
	dD = base.B2i32(uint32(T) <= uint32(ix-dC))
cW:
	if dD != 0 {
		goto cX
	}
	dE = 1
cY:
	if dE != 0 {
		goto cZ
	}
	dH = bc
c0:
	iC = m.G1
	if iC == 0 {
		goto c1
	}
m:
	iF = m.G1
	if iF == 0 {
		goto c2
	}
n:
	iP = m.G1
	if iP == 1 {
		j = aA
		k = av
		l = aB
		n = aw
		o = d
		p = ax
		q = ay
		r = i
		s = az
		t = w
		u = 8
		goto a
	}
	goto aS
cL:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 24
	h9 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(ac)))
	ib = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	id = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ie = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	D = ia
	bS = ig
	dz = ib
	bT = ic
	bU = id
	bV = ie
	goto cM
o:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = dL
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bV
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 24
	goto n
cN:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 4
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	bW = in
	goto cO
cP:
	ip = m.G0
	ba = ip - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bS
	bb = ba + 12
	ad = ba
	goto cQ
cR:
	m.StepsLeft = b - 1
	ir = Fn4055(m, bb)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		dI = bb
		dJ = bT
		dK = bU
		dL = 0
		goto o
	}
	bX = ir
	goto cS
cT:
	iu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	T = dB
	bY = base.B2i32(dB == 0)
	goto cU
cV:
	bc = bY
	dD = bV
	goto cW
cX:
	dE = iv
	goto cY
cZ:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(bW == 1) != 0 {
		goto c3
	}
c4:
	iA = m.G1
	if iA != 0 {
		goto c5
	}
	iB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dG = iB
c6:
	dH = dG
	goto c0
c3:
	m.StepsLeft = b - 1
	Fn85(m, D, T)
	a = m.M
	b = m.StepsLeft
	dF = 1
	iz = m.G1
	if iz == dF {
		dI = T
		dJ = bc
		dK = bX
		dL = dF
		goto o
	}
	goto c4
c5:
	dG = bc
	goto c6
c1:
	if T != 0 {
		goto c7
	}
c8:
	iE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = iE + T
	goto m
c7:
	iD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, iD+dH, bX, T)
	goto c8
c2:
	m.G0 = ad + 16
	goto n
aT:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	iR = base.B2i32(dM == 0)
	if dM == 0 {
		ai = iR
		aF = d
		goto b
	}
	dN = base.B2i32(d <= 0)
	if d <= 0 {
		ai = dN
		aF = d
		goto b
	}
	dO = dN
	goto aU
aW:
	iT = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = iT
	goto aX
aY:
	aE = 0
	iV = m.G1
	if iV == 2 {
		goto c9
	}
	E = c
	bZ = aD
	dQ = aE
	b0 = aE
	b1 = aE
	b2 = aE
da:
	i6 = m.G1
	if i6 == 2 {
		goto db
	}
	b3 = aE
dc:
	jd = m.G1
	if jd == 0 {
		goto dd
	}
	bf = bZ
	ag = dQ
de:
	jf = m.G1
	dR = 0
	if base.B2i32(jf == dR)|base.B2i32(b3 == dR) != 0 {
		goto df
	}
	b4 = b1
dg:
	ji = m.G1
	if ji == 0 {
		goto dh
	}
	U = bf
	b5 = b0
di:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto dj
	}
	if b5 != 0 {
		goto p
	}
	jm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bg = dT
	dU = base.B2i32(uint32(U) <= uint32(jm-dT))
dk:
	if dU != 0 {
		goto dl
	}
	dV = 1
dm:
	if dV != 0 {
		goto dn
	}
	dY = bg
do:
	jr = m.G1
	if jr == 0 {
		goto dp
	}
p:
	ju = m.G1
	if ju == 0 {
		goto dq
	}
q:
	jE = m.G1
	if jE == 1 {
		j = aD
		k = av
		l = aB
		n = aw
		o = bd
		p = ax
		q = ay
		r = i
		s = az
		t = w
		u = 9
		goto a
	}
	goto aZ
c9:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 24
	iZ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	i1 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	E = i0
	bZ = i5
	dQ = i1
	b0 = i2
	b1 = i3
	b2 = i4
	goto da
r:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = d2
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = d1
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = b2
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 24
	goto q
db:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	b3 = jc
	goto dc
dd:
	je = m.G0
	be = je - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bZ
	bf = be + 12
	ag = be
	goto de
df:
	m.StepsLeft = b - 1
	jg = Fn4055(m, bf)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		dZ = bf
		d0 = b0
		d1 = b1
		d2 = 0
		goto r
	}
	b4 = jg
	goto dg
dh:
	jj = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ag + 12
	U = dS
	b5 = base.B2i32(dS == 0)
	goto di
dj:
	bg = b5
	dU = b2
	goto dk
dl:
	dV = jk
	goto dm
dn:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(b3 == 1) != 0 {
		goto dr
	}
ds:
	jp = m.G1
	if jp != 0 {
		goto dt
	}
	jq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dX = jq
du:
	dY = dX
	goto do
dr:
	m.StepsLeft = b - 1
	Fn85(m, E, U)
	a = m.M
	b = m.StepsLeft
	dW = 1
	jo = m.G1
	if jo == dW {
		dZ = U
		d0 = bg
		d1 = b4
		d2 = dW
		goto r
	}
	goto ds
dt:
	dX = bg
	goto du
dp:
	if U != 0 {
		goto dv
	}
dw:
	jt = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = jt + U
	goto p
dv:
	js = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, js+dY, b4, U)
	goto dw
dq:
	m.G0 = ag + 16
	goto q
a0:
	b6 = bd - 1
	if b6 != 0 {
		dP = aD
		bd = b6
		goto aV
	}
	d3 = b6
	goto a1
a2:
	bh = aB
	d5 = ai
	goto a3
a4:
	d6 = jG
	goto a5
a6:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(h == 10) != 0 {
		goto dx
	}
dy:
	jL = m.G1
	if jL != 0 {
		goto dz
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = jM
dA:
	b7 = d8
	goto a7
dx:
	d7 = 1
	m.StepsLeft = b - 1
	Fn85(m, c, d7)
	a = m.M
	b = m.StepsLeft
	jK = m.G1
	if jK == d7 {
		j = ai
		k = av
		l = bh
		n = aw
		o = aF
		p = ax
		q = ay
		r = i
		s = az
		t = w
		u = 10
		goto a
	}
	goto dy
dz:
	d8 = bh
	goto dA
a8:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jP = 93
	*(*uint8)(unsafe.Add(a, uint32(b7+jO))) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jQ + 1
	goto a9
bb:
	m.G0 = y + 16
	m.StepsLeft = b
	return
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bi
	jT = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	b8 = jT
	goto be
bf:
	m.StepsLeft = b - 1
	Fn1016(m, b8, 16813875, y)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		j = ej
		k = ek
		l = b8
		n = em
		o = bi
		p = en
		q = eo
		r = ep
		s = eq
		t = er
		u = 11
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn628(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == l0 {
		return 16907015
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn1541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, tv, tw, tx, ty, tz, aB, tA, tB, tC, tD, tE, tF, tG, tH, tI int32
	var tJ, tK, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, tL, tM, tN int32
	var tO, tP, tQ, tR, l, tS, mB, mC, mD, c, mE, E, aV, F, mF, mG int32
	var T, aC, J, es, et, tT, tU, hP, eu, tV, mH, mI, tW, hQ, mJ, mK int32
	var tX, tY, mL, mM, tZ, ev, A, dc, hR, t0, mN, hS, t1, t2, t3, t4 int32
	var t5, bQ, t6, t7, t8, t9, ua, ub, be, ew, hT, ex, mO, mP, uc, ud int32
	var ue, uf, ug, uh, ui, mQ, uj, uk, mR, ey, U, ul, mS, mT, um, mU int32
	var hU, hV, hW, un, mV, uo, up, hX, uq, ur, us, hY, ut, uu, uv, uw int32
	var ux, uy, uz, bR, uA, uB, uC, mW, uD, O, uE, ez, uF, eA, dd, de int32
	var uG, hZ, uH, uI, uJ, uK, uL, bS, uM, uN, uO, uP, uQ, uR, bf, eB int32
	var h0, eC, mX, mY, uS, uT, uU, uV, uW, uX, uY, mZ, uZ, u0, m0, eD int32
	var V, u1, m1, m2, u2, m3, h1, h2, h3, u3, m4, u4, u5, h4, u6, u7 int32
	var u8, h5, u9, va, vb, vc, vd, ve, vf, bT, vg, vh, vi, m5, m6, vj int32
	var h6, vk, bU, bg, m7, vl, m8, bV, vm, vn, vo, eE, vp, m9, vq, vr int32
	var vs, vt, vu, na, vv, vw, df, nb, vx, vy, vz, vA, vB, vC, vD, nc int32
	var vE, nd, eF, h7, vF, ne, nf, vG, vH, eG, vI, ng, vJ, vK, h8, vL int32
	var vM, vN, vO, vP, vQ, nh, vR, vS, vT, ni, vU, h9, vV, eH, dg, vW int32
	var ia, vX, vY, vZ, v0, v1, bW, v2, v3, v4, v5, v6, v7, bh, eI, ib int32
	var eJ, nj, nk, v8, v9, wa, wb, wc, wd, we, nl, wf, wg, nm, eK, W int32
	var wh, nn, no, wi, np, ic, id, ie, wj, nq, wk, wl, ig, wm, wn, wo int32
	var ih, wp, wq, wr, ws, wt, wu, wv, bX, ww, wx, wy, nr, wz, ii, wA int32
	var B, w, dh, ns, wB, wC, nt, wD, bi, eL, wE, nu, wF, ij, wG, nv int32
	var eM, eN, wH, wI, wJ, nw, eO, eP, wK, nx, ny, aN, aD, eQ, wL, nz int32
	var eR, aW, wM, nA, di, wN, nB, eS, ik, wO, wP, wQ, aE, nC, wR, a2 int32
	var dj, bY, wS, eT, il, wT, wU, wV, bZ, eU, nD, eV, eW, im, wW, eX int32
	var nE, nF, nG, bj, in, b0, bk, b1, wX, wY, nH, b2, nI, nJ, wZ, w0 int32
	var io, eY, ip, iq, w1, ir, w2, w3, w4, w5, w6, b3, w7, w8, w9, xa int32
	var xb, xc, bl, eZ, is, e0, nK, nL, xd, xe, xf, xg, xh, xi, xj, nM int32
	var xk, xl, nN, e1, X, xm, nO, nP, xn, nQ, it, iu, iv, xo, nR, xp int32
	var xq, iw, xr, xs, xt, ix, xu, xv, xw, xx, xy, xz, xA, b4, xB, xC int32
	var xD, nS, xE, nT, D, aF, y, aG, aH, aI, xF, nU, nV, G, e2, K int32
	var H, xG, aw, e3, iy, xH, xI, xJ, aO, nW, xK, nX, e4, e5, xL, nY int32
	var xM, b5, xN, dk, a3, bm, xO, dl, xP, iz, xQ, xR, xS, xT, xU, b6 int32
	var xV, xW, xX, xY, xZ, x0, bn, e6, iA, e7, nZ, n0, x1, x2, x3, x4 int32
	var x5, x6, x7, n1, x8, x9, n2, e8, Y, ya, n3, n4, yb, n5, iB, iC int32
	var iD, yc, n6, yd, ye, iE, yf, yg, yh, iF, yi, yj, yk, yl, ym, yn int32
	var yo, b7, yp, yq, yr, n7, ys, iG, yt, e9, fa, yu, n8, yv, n9, dm int32
	var fb, yw, iH, yx, yy, yz, yA, yB, b8, yC, yD, yE, yF, yG, yH, bo int32
	var fc, iI, fd, oa, ob, yI, yJ, yK, yL, yM, yN, yO, oc, yP, yQ, od int32
	var fe, Z, yR, oe, of, yS, og, iJ, iK, iL, yT, oh, yU, yV, iM, yW int32
	var yX, yY, iN, yZ, y0, y1, y2, y3, y4, y5, b9, y6, y7, y8, oi, y9 int32
	var iO, za, Q, L, aa, ff, R, oj, aP, ok, zb, fg, zc, zd, fh, ca int32
	var cb, ze, iP, zf, zg, zh, zi, zj, cc, zk, zl, zm, zn, zo, zp, bp int32
	var fi, iQ, fj, ol, om, zq, zr, zs, zt, zu, zv, zw, on, zx, zy, oo int32
	var fk, ab, zz, op, oq, zA, or, iR, iS, iT, zB, os, zC, zD, iU, zE int32
	var zF, zG, iV, zH, zI, zJ, zK, zL, zM, zN, cd, zO, zP, zQ, ot, zR int32
	var iW, zS, fl, ou, fm, fn, fo, zT, ov, ow, ox, zU, fp, iX, zV, fq int32
	var zW, zX, zY, zZ, z0, iY, z1, z2, z3, a4, oy, oz, z4, z5, z6, z7 int32
	var z8, z9, Aa, oA, Ab, oB, fr, iZ, oC, Ac, oD, oE, i0, fs, Ad, oF int32
	var i1, Ae, oG, Af, Ag, i2, Ah, Ai, Aj, Ak, oH, oI, i3, oJ, Al, Am int32
	var An, Ao, Ap, Aq, Ar, As, At, Au, i4, Av, Aw, Ax, ft, Ay, i5, Az int32
	var fu, dn, do, AA, i6, AB, AC, AD, AE, AF, ce, AG, AH, AI, AJ, AK int32
	var AL, bq, fv, i7, fw, oK, oL, AM, AN, AO, AP, AQ, AR, AS, oM, AT int32
	var AU, oN, fx, ac, AV, oO, oP, AW, oQ, i8, i9, ja, AX, oR, AY, AZ int32
	var jb, A0, A1, A2, jc, A3, A4, A5, A6, A7, A8, A9, cf, Ba, Bb, Bc int32
	var oS, Bd, jd, Be, fy, oT, oU, oV, oW, fz, oX, fA, Bf, je, jf, Bg int32
	var jg, Bh, Bi, jh, fB, dp, fC, dq, fD, fE, Bj, ji, Bk, Bl, Bm, Bn int32
	var Bo, cg, Bp, Bq, Br, Bs, Bt, Bu, br, fF, jj, fG, oY, oZ, Bv, Bw int32
	var Bx, By, Bz, BA, BB, o0, BC, BD, o1, fH, ad, BE, o2, o3, BF, o4 int32
	var jk, jl, jm, BG, o5, BH, BI, jn, BJ, BK, BL, jo, BM, BN, BO, BP int32
	var BQ, BR, BS, ch, BT, BU, BV, o6, BW, jp, BX, a5, ci, fI, o7, bs int32
	var fJ, o8, cj, BY, BZ, o9, a6, ck, fK, B0, pa, fL, pb, pc, pd, pe int32
	var B1, pf, fM, dr, ds, fN, fO, B2, jq, B3, B4, B5, B6, B7, cl, B8 int32
	var B9, Ca, Cb, Cc, Cd, bt, fP, jr, fQ, pg, ph, Ce, Cf, Cg, Ch, Ci int32
	var Cj, Ck, pi, Cl, Cm, pj, fR, ae, Cn, pk, pl, Co, pm, js, jt, ju int32
	var Cp, pn, Cq, Cr, jv, Cs, Ct, Cu, jw, Cv, Cw, Cx, Cy, Cz, CA, CB int32
	var cm, CC, CD, CE, po, CF, jx, CG, dt, du, a7, cn, co, CH, fS, dv int32
	var dw, CI, jy, CJ, CK, CL, CM, CN, cp, CO, CP, CQ, CR, CS, CT, bu int32
	var fT, jz, fU, pp, pq, CU, CV, CW, CX, CY, CZ, C0, pr, C1, C2, ps int32
	var fV, af, C3, pt, pu, C4, pv, jA, jB, jC, C5, pw, C6, C7, jD, C8 int32
	var C9, Da, jE, Db, Dc, Dd, De, Df, Dg, Dh, cq, Di, Dj, Dk, px, Dl int32
	var jF, Dm, dx, jG, jH, py, cr, fW, fX, fY, Dn, Do, fZ, dy, dz, Dp int32
	var jI, Dq, Dr, Ds, Dt, Du, cs, Dv, Dw, Dx, Dy, Dz, DA, bv, f0, jJ int32
	var f1, pz, pA, DB, DC, DD, DE, DF, DG, DH, pB, DI, DJ, pC, f2, ag int32
	var DK, pD, pE, DL, pF, jK, jL, jM, DM, pG, DN, DO, jN, DP, DQ, DR int32
	var jO, DS, DT, DU, DV, DW, DX, DY, ct, DZ, D0, D1, pH, D2, jP, D3 int32
	var dA, jQ, jR, cu, f3, pI, pJ, f4, D4, jS, jT, D5, pK, f5, dB, dC int32
	var f6, f7, D6, jU, D7, D8, D9, Ea, Eb, cv, Ec, Ed, Ee, Ef, Eg, Eh int32
	var bw, f8, jV, f9, pL, pM, Ei, Ej, Ek, El, Em, En, Eo, pN, Ep, Eq int32
	var pO, ga, ah, Er, pP, pQ, Es, pR, jW, jX, jY, Et, pS, Eu, Ev, jZ int32
	var Ew, Ex, Ey, j0, Ez, EA, EB, EC, ED, EE, EF, cw, EG, EH, EI, pT int32
	var EJ, j1, EK, a8, gb, j2, pU, dD, cx, cy, cz, EL, pV, j3, dE, gc int32
	var EM, pW, EN, EO, j4, gd, dF, ge, dG, EP, j5, EQ, ER, ES, ET, EU int32
	var cA, EV, EW, EX, EY, EZ, E0, bx, gf, j6, gg, pX, pY, E1, E2, E3 int32
	var E4, E5, E6, E7, pZ, E8, E9, p0, gh, ai, Fa, p1, p2, Fb, p3, j7 int32
	var j8, j9, Fc, p4, Fd, Fe, ka, Ff, Fg, Fh, kb, Fi, Fj, Fk, Fl, Fm int32
	var Fn, Fo, cB, Fp, Fq, Fr, p5, Fs, kc, Ft, dH, kd, gi, cC, Fu, ke int32
	var Fv, Fw, cD, gj, kf, kg, dI, dJ, dK, dL, Fx, Fy, p6, dM, p7, Fz int32
	var FA, kh, gk, dN, gl, dO, FB, ki, FC, FD, FE, FF, FG, cE, FH, FI int32
	var FJ, FK, FL, FM, by, gm, kj, gn, p8, p9, FN, FO, FP, FQ, FR, FS int32
	var FT, qa, FU, FV, qb, gp, aj, FW, qc, qd, FX, qe, kk, kl, km, FY int32
	var qf, FZ, F0, kn, F1, F2, F3, ko, F4, F5, F6, F7, F8, F9, Ga, cF int32
	var Gb, Gc, Gd, qg, Ge, kp, Gf, ax, dP, cG, kq, P, aX, dQ, aY, Gg int32
	var kr, Gh, Gi, Gj, Gk, Gl, qh, Gm, Gn, cH, qi, Go, Gp, Gq, Gr, Gs int32
	var Gt, Gu, qj, Gv, gq, qk, Gw, gr, ks, Gx, ql, Gy, Gz, qm, dR, GA int32
	var GB, GC, GD, GE, GF, GG, qn, GH, GI, GJ, qo, GK, kt, GL, gs, GM int32
	var GN, GO, gt, dS, dT, GP, ku, GQ, GR, GS, GT, GU, cI, GV, GW, GX int32
	var GY, GZ, G3, bz, gu, kv, gv, qp, qq, G4, G5, G6, G7, G8, G9, Ha int32
	var qr, Hb, Hc, qs, gw, ak, Hd, qt, qu, He, qv, kw, kx, ky, Hf, qw int32
	var Hg, Hh, kz, Hi, Hj, Hk, kA, Hl, Hm, Hn, Ho, Hp, Hq, Hr, cJ, Hs int32
	var Ht, Hu, qx, Hv, kB, Hw, gx, dU, qy, Hx, Hy, Hz, HA, HB, HC, gy int32
	var bA, HD, gz, dV, dW, HE, kC, HF, HG, HH, HI, HJ, cK, HK, HL, HM int32
	var HN, HO, HP, bB, gA, kD, gB, qz, qA, HQ, HR, HS, HT, HU, HV, HW int32
	var qB, HX, HY, qC, gC, al, HZ, qD, qE, H0, qF, kE, kF, kG, H1, qG int32
	var H2, H3, kH, H4, H5, H6, kI, H7, H8, H9, Ia, Ib, Ic, Id, cL, Ie int32
	var If, Ig, qH, Ih, kJ, Ii, kK, kL, kM, Ij, Ik, gD, dX, dY, Il, kN int32
	var Im, In, Io, Ip, Iq, cM, Ir, Is, It, Iu, Iv, Iw, bC, gE, kO, gF int32
	var qI, qJ, Ix, Iy, Iz, IA, IB, IC, ID, qK, IE, IF, qL, gG, am, IG int32
	var qM, qN, IH, qO, kP, kQ, kR, II, qP, IJ, IK, kS, IL, IM, IN, kT int32
	var IO, IP, IQ, IR, IS, IT, IU, cN, IV, IW, IX, qQ, IY, kU, IZ, I int32
	var aQ, a9, qR, aJ, kV, aZ, S, I0, I1, qS, gH, I2, cO, I3, qT, a0 int32
	var gI, dZ, I4, gJ, I5, I6, cP, qU, I7, qV, I8, kW, qW, qX, qY, I9 int32
	var Ja, kX, qZ, q0, Jb, Jc, kY, gK, d0, gL, gM, d1, gN, Jd, kZ, Je int32
	var Jf, Jg, Jh, Ji, cQ, Jj, Jk, Jl, Jm, Jn, Jo, bD, gO, k0, gP, q1 int32
	var q2, Jp, Jq, Jr, Js, Jt, Ju, Jv, q3, Jw, Jx, q4, gQ, an, Jy, q5 int32
	var q6, Jz, q7, k1, k2, k3, JA, q8, JB, JC, k4, JD, JE, JF, k5, JG int32
	var JH, JI, JJ, JK, JL, JM, cR, JN, JO, JP, q9, JQ, k6, JR, ba, ay int32
	var d2, N, az, ao, JS, JT, JU, ra, k7, rb, rc, d3, JV, k8, JW, gR int32
	var d4, d5, JX, k9, JY, JZ, J0, J1, J2, cS, J3, J4, J5, J6, J7, J8 int32
	var bE, gS, la, gT, rd, re, J9, Ka, Kb, Kc, Kd, Ke, Kf, rf, Kg, Kh int32
	var rg, gU, ap, Ki, rh, ri, Kj, rj, lb, lc, ld, Kk, rk, Kl, Km, le int32
	var Kn, Ko, Kp, lf, Kq, Kr, Ks, Kt, Ku, Kv, Kw, cT, Kx, Ky, Kz, rl int32
	var KA, lg, KB, d6, gV, gW, KC, KD, KE, lh, gX, d7, d8, KF, li, KG int32
	var KH, KI, KJ, KK, cU, KL, KM, KN, KO, KP, KQ, bF, gY, lj, gZ, rm int32
	var rn, KR, KS, KT, KU, KV, KW, KX, ro, KY, KZ, rp, g0, aq, K0, rq int32
	var rr, K1, rs, lk, ll, lm, K2, rt, K3, K4, ln, K5, K6, K7, lo, K8 int32
	var K9, La, Lb, Lc, Ld, Le, cV, Lf, Lg, Lh, ru, Li, lp, Lj, x, z int32
	var C, lq, bG, lr, aR, ls, Lk, g1, Ll, Lm, Ln, Lo, Lp, Lq, Lr, Ls int32
	var g2, Lt, Lu, Lv, Lw, Lx, Ly, Lz, rv, LA, rw, LB, rx, LC, ry, rz int32
	var LD, LE, LF, LG, LH, LI, LJ, LK, LL, rA, LM, LN, LO, LP, LQ, rB int32
	var LR, lt, LS, g3, aS, aT, LT, lu, LU, LV, LW, LX, LY, cW, LZ, L0 int32
	var L2, L6, L9, Ma, bH, g4, lv, g5, rC, rD, Mb, Mc, Md, Me, Mf, Mg int32
	var Mh, rE, Mi, Mj, rF, g6, ar, Mk, rG, rH, Ml, rI, lw, lx, ly, Mm int32
	var rJ, Mn, Mo, lz, Mp, Mq, Mr, lA, Ms, Mt, Mu, Mv, Mw, Mx, My, cX int32
	var Mz, MA, MB, rK, MC, g7, MD, lB, ME, bI, aA, MF, MG, g8, MH, rL int32
	var MI, MJ, MK, ML, MM, rM, MN, MO, d9, rN, MP, MQ, MR, MS, MT, MU int32
	var MV, rO, MW, rP, g9, lC, MX, rQ, rR, MY, MZ, ha, M0, rS, M1, M2 int32
	var lD, M3, M4, M5, M6, M7, M8, rT, M9, Na, Nb, rU, Nc, hb, Nd, ea int32
	var rV, lE, lF, Ne, rW, rX, Nf, Ng, lG, rY, rZ, r0, r1, r2, hc, aK int32
	var bb, aU, Nh, lH, Ni, Nj, Nk, Nl, Nm, cY, Nn, No, Np, Nq, Nr, Ns int32
	var bJ, hd, lI, he, r3, r4, Nt, Nu, Nv, Nw, Nx, Ny, Nz, r5, NA, NB int32
	var r6, hf, as, NC, r7, r8, ND, r9, lJ, lK, lL, NE, sa, NF, NG, lM int32
	var NH, NI, NJ, lN, NK, NL, NM, NN, NO, NP, NQ, cZ, NR, NS, NT, sb int32
	var NU, hg, NV, a1, eb, NW, sc, sd, NX, NY, hh, c0, c1, c2, NZ, N0 int32
	var N1, ec, N2, N3, bc, se, bK, ed, ee, bL, N4, ef, N5, hi, N6, N7 int32
	var c3, sf, N8, sg, N9, lO, sh, si, sj, Oa, Ob, sk, sl, sm, Oc, sn int32
	var so, Od, lP, hj, eg, hk, hl, eh, hm, Oe, lQ, Of, Og, Oh, Oi, Oj int32
	var c4, Ok, Ol, Om, On, Oo, Op, bM, hn, lR, ho, sp, sq, Oq, Or, Os int32
	var Ot, Ou, Ov, Ow, sr, Ox, Oy, ss, hp, at, Oz, st, su, OA, sv, lS int32
	var lT, lU, OB, sw, OC, OD, lV, OE, OF, OG, lW, OH, OI, OJ, OK, OL int32
	var OM, ON, c5, OO, OP, OQ, sx, OR, lX, OS, hq, c6, sy, bN, ei, lY int32
	var ej, OT, OU, hr, OV, sz, OW, OX, OY, OZ, O0, sA, O1, O2, ek, sB int32
	var O3, O4, O5, O6, O7, O8, O9, sC, Pa, sD, hs, lZ, Pb, sE, sF, Pc int32
	var Pd, ht, Pe, sG, Pf, Pg, l3, Ph, Pi, Pj, Pk, Pl, Pm, sH, Pn, Po int32
	var Pp, sI, Pq, l4, Pr, sJ, sK, hu, el, em, hv, Ps, l5, Pt, Pu, Pv int32
	var Pw, Px, c7, Py, Pz, PA, PB, PC, PD, bO, hw, l6, hx, sL, sM, PE int32
	var PF, PG, PH, PI, PJ, PK, sN, PL, PM, sO, hy, au, PN, sP, sQ, PO int32
	var sR, l7, l8, l9, PP, sS, PQ, PR, ma, PS, PT, PU, mb, PV, PW, PX int32
	var PY, PZ, P0, P1, c8, P2, P3, P4, sT, P5, mc, P6, md, c9, sU, hz int32
	var me, en, mf, P7, sV, P8, sW, eo, mg, hA, P9, sX, sY, sZ, s0, Qa int32
	var hB, hC, hD, hE, ep, hF, bd, eq, s1, mh, Qb, Qc, hG, Qd, s2, Qe int32
	var Qf, Qg, Qh, Qi, s3, Qj, Qk, er, s4, Ql, Qm, Qn, Qo, Qp, Qq, Qr int32
	var s5, Qs, s6, hH, mi, Qt, s7, s8, Qu, Qv, hI, Qw, s9, Qx, Qy, mj int32
	var Qz, QA, QB, QC, QD, QE, ta, QF, QG, QH, tb, QI, tc, QJ, QK, td int32
	var te, hJ, hK, QL, QM, hL, QN, mk, QO, QP, QQ, QR, QS, da, QT, QU int32
	var QV, QW, QX, QY, bP, hM, ml, hN, tf, tg, QZ, Q0, Q1, Q2, Q3, Q4 int32
	var Q5, th, Q6, Q7, ti, hO, av, Q8, tj, Q9, tk, mm, mn, tl, Ra, tm int32
	var Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, db, Rn, Ro, Rp int32
	var Rq, d, e, f, g, h, i, j, k, Rr, tn, to, tp, tq, tr, ts int32
	var tt, tu, mo, Rs, mp, Rt, Ru, Rv, n, o, p, q, r, s, t, u int32
	var v, Rw, Rx, Ry, Rz, RA, RB, aL, RC, RD, RE int32
	var RF, RG, RH, RI, RJ, RK, RL int64
	_ = Rb
	aM = 0
	tv = m.G1
	if tv == 2 {
		goto aE
	}
	mq = l0
	mr = l1
	ms = l2
	mt = aM
	mu = aM
	mv = aM
	mw = aM
	mx = aM
	my = aM
	mz = aM
	mA = aM
aF:
	tL = m.G1
	if tL == 2 {
		goto aG
	}
	l = aM
aH:
	tS = m.G1
	if tS == 0 {
		goto aI
	}
	mD = mt
	c = mv
	mE = mz
aJ:
	E = mq
	aV = mr
	F = ms
	mF = mD
	mG = mu
	T = mw
	aC = mx
	J = my
	es = mE
	et = mA
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tT = m.G1
	if tT == 0 {
		goto aL
	}
	hP = mF
	eu = mG
aM:
	tV = m.G1
	if tV == 0 {
		goto aN
	}
	dc = hP
	hR = eu
aO:
	t0 = m.G1
	mN = 0
	if base.B2i32(t0 == mN)|base.B2i32(l == mN) != 0 {
		goto aP
	}
	O = hR
aQ:
	uE = m.G1
	if uE == 0 {
		goto aR
	}
	ez = dc
aS:
	uF = m.G1
	if uF == 0 {
		goto aT
	}
	eA = aV
	dd = F
	de = ez
aU:
	uG = m.G1
	if base.B2i32(uG == 0)|base.B2i32(l == 1) != 0 {
		goto aV
	}
	h6 = eA
aW:
	vk = m.G1
	if vk == 0 {
		d = E
		e = h6
		f = dd
		g = de
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	bU = h6
	bg = dd
	m7 = de
aX:
	vl = m.G1
	if vl == 0 {
		goto aY
	}
	bV = m7
aZ:
	vm = m.G1
	if base.B2i32(vm == 0)|base.B2i32(l == 2) != 0 {
		goto a0
	}
	eE = bg
a1:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(l == 3) != 0 {
		goto a2
	}
	h9 = eE
a3:
	vV = m.G1
	if vV == 0 {
		goto a4
	}
	eH = bU
	dg = h9
a5:
	vW = m.G1
	if base.B2i32(vW == 0)|base.B2i32(l == 4) != 0 {
		goto a6
	}
	ii = eH
a7:
	wA = m.G1
	if wA == 0 {
		d = E
		e = ii
		f = dg
		g = bV
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	B = ii
	w = dg
	dh = bV
	ns = O
a8:
	wB = m.G1
	if wB == 0 {
		goto a9
	}
	bi = ns
	eL = aC
ba:
	wE = m.G1
	if wE == 0 {
		goto bb
	}
	eM = dh
	eN = bi
bc:
	wH = m.G1
	if base.B2i32(wH == 0)|base.B2i32(l == 5) != 0 {
		goto bd
	}
	nw = eM
be:
	eO = nw
	eP = eN
j:
	wK = m.G1
	if wK == 0 {
		goto bf
	}
	aN = eO
	aD = eP
	eQ = eL
bg:
	wL = m.G1
	if wL == 0 {
		goto bh
	}
	eR = T
	aW = eQ
bi:
	wM = m.G1
	if wM == 0 {
		goto bj
	}
	di = eR
bk:
	wN = m.G1
	if wN == 0 {
		goto bl
	}
	eS = E
	ik = aW
bm:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(l == 6) != 0 {
		goto bn
	}
bo:
	wQ = m.G1
	if wQ == 0 {
		goto bp
	}
	aE = eS
	nC = ik
bq:
	wR = m.G1
	if wR == 0 {
		goto br
	}
	eV = aE
	eW = di
	im = nC
o:
	wW = m.G1
	if wW == 0 {
		goto bs
	}
	nF = aN
	nG = im
bt:
	bj = eV
	in = nF
	b0 = eW
	bk = nG
	b1 = J
p:
	wX = m.G1
	if wX == 0 {
		goto bu
	}
	eY = in
	ip = aD
	iq = bk
bv:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(l == 7) != 0 {
		goto bw
	}
	nT = ip
bx:
	D = bj
	aF = eY
	y = nT
	aG = b0
	aH = iq
	aI = b1
d:
	xF = m.G1
	if xF == 0 {
		goto by
	}
	G = aF
	e2 = aG
	K = aH
	H = aI
bz:
	xG = m.G1
	if xG == 0 {
		goto bA
	}
	e3 = D
	iy = e2
bB:
	xH = m.G1
	if base.B2i32(xH == 0)|base.B2i32(l == 8) != 0 {
		goto bC
	}
bD:
	xJ = m.G1
	if xJ == 0 {
		goto bE
	}
	aO = e3
	nW = iy
bF:
	xK = m.G1
	if xK == 0 {
		goto bG
	}
	b5 = nW
bH:
	xN = m.G1
	if xN == 0 {
		goto bI
	}
	dk = B
	a3 = y
	bm = K
bJ:
	xO = m.G1
	if xO == 0 {
		goto bK
	}
	dl = w
bL:
	xP = m.G1
	if base.B2i32(xP == 0)|base.B2i32(l == 9) != 0 {
		goto bM
	}
	iG = dk
bN:
	yt = m.G1
	if yt == 0 {
		d = aO
		e = iG
		f = dl
		g = G
		h = a3
		i = b5
		j = bm
		k = H
		goto a
	}
	e9 = iG
	fa = dl
bO:
	yu = m.G1
	if yu == 0 {
		goto bP
	}
	dm = fa
	fb = G
bQ:
	yw = m.G1
	if base.B2i32(yw == 0)|base.B2i32(l == 10) != 0 {
		goto bR
	}
	iO = e9
bS:
	za = m.G1
	if za == 0 {
		d = aO
		e = iO
		f = dm
		g = fb
		h = a3
		i = b5
		j = bm
		k = H
		goto a
	}
	Q = aO
	L = iO
	aa = dm
	ff = fb
	R = a3
	oj = b5
	aP = bm
bT:
	ok = 12288
	zb = m.G1
	if zb != 0 {
		goto bU
	}
	fg = base.B2i32(ff&ok != ok)
bV:
	zc = m.G1
	if zc == 0 {
		goto bW
	}
	fh = ff
	ca = fg
	cb = H
bX:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(l == 11) != 0 {
		goto bY
	}
	iW = fh
bZ:
	zS = m.G1
	if zS == 0 {
		goto b0
	}
	fm = iW
	fn = ca
	fo = cb
b1:
	zT = m.G1
	if zT == 0 {
		goto b2
	}
	fp = fm
	iX = fn
b3:
	zV = m.G1
	if base.B2i32(zV == 0)|base.B2i32(l == 12) != 0 {
		goto b4
	}
	i5 = iX
b5:
	Az = m.G1
	if Az == 0 {
		goto b6
	}
	fu = fp
	dn = i5
	do = fo
b7:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(l == 13) != 0 {
		goto b8
	}
	jd = fu
b9:
	Be = m.G1
	if Be == 0 {
		goto ca
	}
	oU = jd
	oV = R
cb:
	oW = oU
	fz = oV
	oX = dn
	fA = do
cc:
	Bf = m.G1
	if Bf == 0 {
		goto cd
	}
	fB = L
	dp = aa
	fC = oW
	dq = fz
	fD = oX
	fE = aP
ce:
	Bj = m.G1
	if base.B2i32(Bj == 0)|base.B2i32(l == 14) != 0 {
		goto cf
	}
	jp = fB
cg:
	BX = m.G1
	if BX == 0 {
		d = Q
		e = jp
		f = dp
		g = fC
		h = dq
		i = fD
		j = fE
		k = fA
		goto a
	}
	a5 = Q
	ci = jp
	fI = dp
	o7 = fC
	bs = dq
	fJ = fD
	o8 = fE
	cj = fA
ch:
	BY = m.G1
	if BY == 0 {
		goto ci
	}
	a6 = fI
	ck = o7
	fK = o8
cj:
	B0 = m.G1
	if B0 == 0 {
		goto ck
	}
	fM = ci
	dr = a6
	ds = bs
	fN = fJ
	fO = fK
cl:
	B2 = m.G1
	if base.B2i32(B2 == 0)|base.B2i32(l == 15) != 0 {
		goto cm
	}
	jx = fM
cn:
	CG = m.G1
	if CG == 0 {
		d = a5
		e = jx
		f = dr
		g = ck
		h = ds
		i = fN
		j = fO
		k = cj
		goto a
	}
	dt = jx
	du = dr
	a7 = ds
	cn = fN
	co = fO
k:
	CH = m.G1
	if CH == 0 {
		goto co
	}
	fS = dt
	dv = du
	dw = ck
cp:
	CI = m.G1
	if base.B2i32(CI == 0)|base.B2i32(l == 16) != 0 {
		goto cq
	}
	jF = fS
cr:
	Dm = m.G1
	if Dm == 0 {
		d = a5
		e = jF
		f = dv
		g = dw
		h = a7
		i = cn
		j = co
		k = cj
		goto a
	}
	dx = a5
	jG = jF
	jH = dv
	py = dw
	cr = a7
	fW = cn
	fX = co
	fY = cj
cs:
	Dn = m.G1
	if Dn == 0 {
		goto ct
	}
	fZ = jG
	dy = jH
	dz = py
cu:
	Dp = m.G1
	if base.B2i32(Dp == 0)|base.B2i32(l == 17) != 0 {
		goto cv
	}
	jP = fZ
cw:
	D3 = m.G1
	if D3 == 0 {
		d = dx
		e = jP
		f = dy
		g = dz
		h = cr
		i = fW
		j = fX
		k = fY
		goto a
	}
	dA = dx
	jQ = jP
	jR = dy
	cu = dz
	f3 = cr
	pI = fW
	pJ = fX
	f4 = fY
cx:
	D4 = m.G1
	if D4 == 0 {
		goto cy
	}
	f5 = jQ
	dB = jR
	dC = f3
	f6 = pI
	f7 = pJ
cz:
	D6 = m.G1
	if base.B2i32(D6 == 0)|base.B2i32(l == 18) != 0 {
		goto cA
	}
	j1 = f5
cB:
	EK = m.G1
	if EK == 0 {
		d = dA
		e = j1
		f = dB
		g = cu
		h = dC
		i = f6
		j = f7
		k = f4
		goto a
	}
	a8 = dA
	gb = j1
	j2 = dB
	pU = cu
	dD = dC
	cx = f6
	cy = f7
	cz = f4
cC:
	EL = m.G1
	if EL == 0 {
		goto cD
	}
	dE = j2
	gc = pU
cE:
	EM = m.G1
	if EM == 0 {
		goto cF
	}
	gd = gb
	dF = dE
	ge = gc
	dG = dD
cG:
	EP = m.G1
	if base.B2i32(EP == 0)|base.B2i32(l == 19) != 0 {
		goto cH
	}
	kc = gd
cI:
	Ft = m.G1
	if Ft == 0 {
		d = a8
		e = kc
		f = dF
		g = ge
		h = dG
		i = cx
		j = cy
		k = cz
		goto a
	}
	dH = kc
	kd = dF
	gi = ge
	cC = dG
cJ:
	Fu = m.G1
	if Fu == 0 {
		goto cK
	}
	cD = a8
	gj = dH
	kf = kd
	kg = gi
	dI = cC
	dJ = cx
	dK = cy
	dL = cz
cL:
	Fx = m.G1
	if Fx == 0 {
		goto cM
	}
	gk = gj
	dN = kf
	gl = kg
	dO = dI
cN:
	FB = m.G1
	if base.B2i32(FB == 0)|base.B2i32(l == 20) != 0 {
		goto cO
	}
	kp = gk
cP:
	Gf = m.G1
	if Gf == 0 {
		d = cD
		e = kp
		f = dN
		g = gl
		h = dO
		i = dJ
		j = dK
		k = dL
		goto a
	}
	ax = cD
	dP = kp
	cG = dN
	kq = gl
	P = dO
	aX = dJ
	dQ = dK
	aY = dL
cQ:
	Gg = m.G1
	if base.B2i32(Gg == 0)|base.B2i32(l == 21) != 0 {
		goto cR
	}
	kt = kq
cS:
	GL = m.G1
	if GL != 0 {
		goto cT
	}
	gs = base.B2i32(kt == 0)
cU:
	GM = m.G1
	if GM == 0 {
		goto cV
	}
	gt = dP
	dS = cG
	dT = gs
cW:
	GP = m.G1
	if base.B2i32(GP == 0)|base.B2i32(l == 22) != 0 {
		goto cX
	}
	kB = gt
cY:
	Hw = m.G1
	if Hw == 0 {
		d = ax
		e = kB
		f = dS
		g = dT
		h = P
		i = aX
		j = dQ
		k = aY
		goto a
	}
	gx = kB
	dU = dS
	qy = dT
cZ:
	Hx = m.G1
	if Hx == 0 {
		goto c0
	}
	gy = qy
	bA = dQ
c1:
	HD = m.G1
	if HD == 0 {
		goto c2
	}
	gz = gx
	dV = dU
	dW = gy
c3:
	HE = m.G1
	if base.B2i32(HE == 0)|base.B2i32(l == 23) != 0 {
		goto c4
	}
	kJ = gz
c5:
	Ii = m.G1
	if Ii == 0 {
		d = ax
		e = kJ
		f = dV
		g = dW
		h = P
		i = aX
		j = bA
		k = aY
		goto a
	}
	kK = kJ
	kL = dV
	kM = dW
c6:
	Ij = m.G1
	if Ij == 0 {
		goto c7
	}
	gD = kK
	dX = kL
	dY = kM
c8:
	Il = m.G1
	if base.B2i32(Il == 0)|base.B2i32(l == 24) != 0 {
		goto c9
	}
	kU = gD
da:
	IZ = m.G1
	if IZ == 0 {
		d = ax
		e = kU
		f = dX
		g = dY
		h = P
		i = aX
		j = bA
		k = aY
		goto a
	}
	I = ax
	aQ = kU
	a9 = dX
	qR = dY
	aJ = P
	kV = aX
	aZ = bA
	S = aY
db:
	I0 = m.G1
	if I0 == 0 {
		goto dc
	}
	gH = qR
dd:
	I2 = m.G1
	if I2 == 0 {
		goto de
	}
	gK = aQ
	d0 = a9
	gL = gH
	gM = aJ
	d1 = kV
	gN = aZ
df:
	Jd = m.G1
	if base.B2i32(Jd == 0)|base.B2i32(l == 25) != 0 {
		goto dg
	}
	k6 = gK
dh:
	JR = m.G1
	if JR == 0 {
		d = I
		e = k6
		f = d0
		g = gL
		h = gM
		i = d1
		j = gN
		k = S
		goto a
	}
	ba = k6
	ay = d0
	d2 = gL
	N = gM
	az = d1
	ao = gN
f:
	JS = m.G1
	if JS == 0 {
		goto di
	}
	d3 = d2
dj:
	JV = m.G1
	if JV == 0 {
		goto dk
	}
	gR = ba
	d4 = ay
	d5 = d3
dl:
	JX = m.G1
	if base.B2i32(JX == 0)|base.B2i32(l == 26) != 0 {
		goto dm
	}
	lg = gR
dn:
	KB = m.G1
	if KB == 0 {
		d = I
		e = lg
		f = d4
		g = d5
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	d6 = lg
	gV = d4
	gW = d5
do:
	KC = m.G1
	if KC == 0 {
		goto dp
	}
	gX = d6
	d7 = gV
	d8 = gW
dq:
	KF = m.G1
	if base.B2i32(KF == 0)|base.B2i32(l == 27) != 0 {
		goto dr
	}
	lp = gX
ds:
	Lj = m.G1
	if Lj == 0 {
		d = I
		e = lp
		f = d7
		g = d8
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	x = I
	z = lp
	C = d7
	lq = d8
	bG = N
	lr = az
	aR = ao
	ls = S
dt:
	Lk = m.G1
	if Lk != 0 {
		goto du
	}
	g1 = int32(uint32(lq)>>12) & 15
dv:
	Ll = m.G1
	if base.B2i32(Ll == 0)|base.B2i32(l == 28) != 0 {
		goto dw
	}
	lt = g1
dx:
	LS = m.G1
	if LS == 0 {
		goto dy
	}
	g3 = lt
	aS = lr
	aT = ls
dz:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(l == 29) != 0 {
		goto dA
	}
	g7 = g3
dB:
	MD = m.G1
	if MD == 0 {
		goto dC
	}
	bI = g7
	aA = bG
dD:
	MF = m.G1
	if MF == 0 {
		goto dE
	}
	g8 = bI
dF:
	MH = m.G1
	if base.B2i32(MH == 0)|base.B2i32(l == 30) != 0 {
		goto dG
	}
	hb = aR
dH:
	Nd = m.G1
	if Nd == 0 {
		goto dI
	}
	hc = g8
	aK = aS
	bb = hb
	aU = aT
dJ:
	Nh = m.G1
	if base.B2i32(Nh == 0)|base.B2i32(l == 31) != 0 {
		goto dK
	}
	hg = hc
dL:
	NV = m.G1
	if NV == 0 {
		goto dM
	}
	hh = C
	c0 = hg
	c1 = aA
	c2 = bb
dN:
	NZ = m.G1
	if base.B2i32(NZ == 0)|base.B2i32(l == 32) != 0 {
		goto dO
	}
	ec = hh
dP:
	N2 = m.G1
	if N2 == 0 {
		goto dQ
	}
	bc = ec
	se = c0
	bK = c1
	ed = aK
	ee = c2
	bL = aU
dR:
	N4 = m.G1
	if N4 == 0 {
		goto dS
	}
	hj = z
	eg = bc
	hk = se
	hl = bK
	eh = ed
	hm = ee
dT:
	Oe = m.G1
	if base.B2i32(Oe == 0)|base.B2i32(l == 33) != 0 {
		goto dU
	}
	lX = hj
dV:
	OS = m.G1
	if OS == 0 {
		d = x
		e = lX
		f = eg
		g = hk
		h = hl
		i = eh
		j = hm
		k = bL
		goto a
	}
	hq = lX
	c6 = eg
	sy = hk
	bN = hl
	ei = eh
	lY = hm
	ej = bL
dW:
	OT = m.G1
	if OT == 0 {
		goto dX
	}
	hr = sy
dY:
	OV = m.G1
	if base.B2i32(OV == 0)|base.B2i32(l == 34) != 0 {
		goto dZ
	}
	l4 = hr
d0:
	Pr = m.G1
	if Pr == 0 {
		goto d1
	}
	hu = hq
	el = c6
	em = l4
	hv = lY
d2:
	Ps = m.G1
	if base.B2i32(Ps == 0)|base.B2i32(l == 35) != 0 {
		goto d3
	}
	mc = hu
d4:
	P6 = m.G1
	if P6 == 0 {
		d = x
		e = mc
		f = el
		g = em
		h = bN
		i = ei
		j = hv
		k = ej
		goto a
	}
	md = mc
	c9 = el
	sU = em
	hz = bN
	me = ei
	en = hv
	mf = ej
d5:
	P7 = m.G1
	if P7 == 0 {
		goto d6
	}
	ep = md
	hF = c9
	bd = sU
	eq = hz
	s1 = me
	mh = mf
d7:
	Qb = m.G1
	if Qb == 0 {
		goto d8
	}
	hG = s1
d9:
	Qd = m.G1
	if base.B2i32(Qd == 0)|base.B2i32(l == 36) != 0 {
		goto ea
	}
	tc = mh
eb:
	QJ = m.G1
	if QJ != 0 {
		goto ec
	}
	QK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	if QK&32 != 0 {
		goto ed
	}
	td = 16938476
ee:
	te = td
ef:
	hJ = tc
	hK = te
eg:
	QL = m.G1
	if QL == 0 {
		goto eh
	}
	hL = hF
ei:
	QN = m.G1
	if base.B2i32(QN == 0)|base.B2i32(l == 37) != 0 {
		goto ej
	}
ek:
	d = x
	e = ep
	f = hL
	g = bd
	h = eq
	i = hK
	j = en
	k = hJ
a:
	Rr = m.G1
	if Rr == 0 {
		goto el
	}
	to = d
	tp = e
	tq = f
	tr = g
	ts = h
	tt = i
	tu = j
	mo = k
em:
	Rs = m.G1
	if Rs == 0 {
		goto en
	}
	mp = to
eo:
	Rt = m.G1
	if base.B2i32(Rt == 0)|base.B2i32(l == 38) != 0 {
		goto ep
	}
eq:
	Rv = m.G1
	if Rv == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty - 44
	tz = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(tz)))
	tA = *(*int32)(unsafe.Add(a, uint32(aB)))
	tB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	tE = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	tF = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	tG = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	tH = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	tI = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	tJ = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	tK = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mq = tA
	mr = tK
	ms = tB
	mt = tC
	mu = tD
	mv = tE
	mw = tF
	mx = tG
	my = tH
	mz = tI
	mA = tJ
	goto aF
b:
	Rw = m.G2
	Rx = *(*int32)(unsafe.Add(a, uint32(Rw)))
	*(*int32)(unsafe.Add(a, uint32(Rx))) = v
	Ry = m.G2
	Rz = m.G2
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)))
	*(*int32)(unsafe.Add(a, uint32(Ry))) = RA + 4
	RB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(RB)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = n
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(aL)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(aL)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(aL)+40)) = et
	RC = m.G2
	RD = m.G2
	RE = *(*int32)(unsafe.Add(a, uint32(RD)))
	*(*int32)(unsafe.Add(a, uint32(RC))) = RE + 44
	m.StepsLeft = b
	return 0
aG:
	tM = m.G2
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = tO - 4
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	l = tR
	goto aH
aI:
	mB = m.G0
	mC = mB - 528
	m.G0 = mC
	mD = mB
	c = mC
	mE = 0
	goto aJ
aL:
	tU = base.I32_rem_u_s(F, int32(20))
	hP = tU
	eu = base.B2i32(F == 0)
	goto aM
aN:
	if eu == 0 {
		goto es
	}
	mI = eu
et:
	if F == 0 {
		goto q
	}
	if F&3 != 0 {
		goto q
	}
	tW = *(*int32)(unsafe.Add(a, uint32(F)))
	mJ = tW & 31
eu:
	switch mJ {
	case 0:
		ev = 16877528
		goto g
	case 1:
		goto ev
	case 2:
		goto ew
	case 3:
		goto ex
	case 4:
		goto ey
	case 5:
		goto ez
	case 6:
		goto eA
	case 7:
		goto eB
	case 8:
		goto eC
	case 9:
		goto eD
	case 10:
		goto eE
	case 11:
		goto eF
	case 12:
		goto eG
	case 13:
		goto eH
	case 14:
		goto eI
	case 15:
		goto eJ
	default:
	case 17:
		goto eK
	case 18:
		goto eL
	case 19:
		goto eM
	case 20:
		goto eN
	case 21:
		goto eO
	case 22:
		goto eP
	case 26:
		goto eQ
	case 28:
		goto eR
	case 29:
		goto eS
	case 30:
		goto eT
	}
	A = 16815667
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	dc = c + 32
	hR = mI
	goto aO
es:
	mH = base.B2i32(F&3 == 0)
	if F&3 == 0 {
		B = aV
		w = F
		dh = hP
		ns = mH
		goto a8
	}
	mI = mH
	goto et
g:
	A = ev
	goto c
eU:
	tZ = *(*int32)(unsafe.Add(a, uint32(hQ<<2)+uint32(_consts[15])))
	ev = tZ
	goto g
q:
	hQ = base.I32_rotl(F, int32(31))
	if base.B2i32(uint32(hQ) <= 5)&(int32(base.Ui32(int32(43))>>(uint(hQ)%32))&1) != 0 {
		goto eU
	}
	mJ = F&1 | 20
	goto eu
eG:
	mK = 16884055
	if F == 0 {
		ev = mK
		goto g
	}
	tX = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if 2 < uint32(tX-1) {
		ev = mK
		goto g
	}
	tY = *(*int32)(unsafe.Add(a, uint32(F+8)))
	mL = *(*int32)(unsafe.Add(a, uint32(tY)))
	if mL != 0 {
		goto eV
	}
	mM = 16884055
eW:
	A = mM
	goto c
eS:
	A = 16878078
	goto c
eT:
	A = 16882896
	goto c
eR:
	A = 16870844
	goto c
eQ:
	A = 16872727
	goto c
eP:
	A = 16876676
	goto c
eO:
	A = 16874004
	goto c
eN:
	A = 16874114
	goto c
eM:
	A = 16877245
	goto c
eL:
	A = 16877065
	goto c
eK:
	A = 16874449
	goto c
eJ:
	A = 16875018
	goto c
eI:
	A = 16868700
	goto c
eH:
	A = 16875593
	goto c
eF:
	A = 16877853
	goto c
eE:
	A = 16874013
	goto c
eD:
	A = 16870322
	goto c
eC:
	A = 16875545
	goto c
eB:
	A = 16868561
	goto c
eA:
	A = 16872547
	goto c
ez:
	A = 16876164
	goto c
ey:
	A = 16870347
	goto c
ex:
	A = 16877780
	goto c
ew:
	A = 16870799
	goto c
ev:
	A = 16870331
	goto c
eV:
	mM = mL
	goto eW
aP:
	hS = 0
	t1 = m.G1
	if t1 == 2 {
		goto eX
	}
	be = E
	ew = aV
	hT = 16804314
	ex = dc
	mO = hS
	mP = hS
eY:
	uc = m.G1
	if uc == 2 {
		goto eZ
	}
	mQ = hS
e0:
	uj = m.G1
	if uj == 0 {
		goto e1
	}
	ey = mO
	U = mP
e2:
	ul = m.G1
	if ul == 0 {
		goto e3
	}
	hV = ew
	hW = ey
e4:
	un = m.G1
	mV = 0
	if base.B2i32(un == mV)|base.B2i32(mQ == mV) != 0 {
		goto e5
	}
	hX = hW
e6:
	uq = m.G1
	if uq == 0 {
		goto e7
	}
e8:
	hY = hX
r:
	ut = m.G1
	if ut == 0 {
		goto e9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	uD = m.G1
	if uD == 1 {
		n = E
		o = aV
		p = F
		q = dc
		r = hR
		s = T
		t = aC
		u = J
		v = 0
		goto b
	}
	O = mW
	goto aQ
eX:
	t2 = m.G2
	t3 = m.G2
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(t2))) = t4 - 24
	t5 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(t5)))
	t6 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	t7 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ua = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	ub = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	be = t6
	ew = t7
	hT = t8
	ex = t9
	mO = ub
	mP = ua
	goto eY
fa:
	uu = m.G2
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = 0
	uw = m.G2
	ux = m.G2
	uy = *(*int32)(unsafe.Add(a, uint32(ux)))
	*(*int32)(unsafe.Add(a, uint32(uw))) = uy + 4
	uz = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = be
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = hT
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(bR)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = hW
	uA = m.G2
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = uC + 24
	mW = 0
	goto s
eZ:
	ud = m.G2
	ue = m.G2
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	*(*int32)(unsafe.Add(a, uint32(ud))) = uf - 4
	ug = m.G2
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	mQ = ui
	goto e0
e1:
	uk = m.G0
	mR = uk - 32
	m.G0 = mR
	ey = base.B2i32(be == 0)
	U = mR
	goto e2
e3:
	if ey == 0 {
		goto fb
	}
	mT = ey
fc:
	*(*int32)(unsafe.Add(a, uint32(U))) = ex
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = be
	um = 520
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(um)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 2337
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = mU
	if be != 0 {
		goto fd
	}
	hU = mU
fe:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = hU
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = hU
	hV = U + 4
	hW = mT
	goto e4
fb:
	mS = -1
	if ew <= 0 {
		hY = mS
		goto r
	}
	mT = mS
	goto fc
fd:
	hU = ew - 1
	goto fe
e5:
	m.StepsLeft = b - 1
	uo = Fn3926(m, hV, hT, ex)
	a = m.M
	b = m.StepsLeft
	up = m.G1
	if up == 1 {
		goto fa
	}
	hX = uo
	goto e6
e7:
	if be == 0 {
		hY = hX
		goto r
	}
	ur = *(*int32)(unsafe.Add(a, uint32(U)+4))
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(ur))) = uint8(us)
	goto e8
e9:
	m.G0 = U + 32
	mW = hY
	goto s
aR:
	if uint32(aV) <= uint32(O) {
		d = E
		e = aV
		f = F
		g = dc
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	ez = base.B2i32(F&1 == 0)
	goto aS
aT:
	if ez != 0 {
		bU = aV
		bg = F
		m7 = ez
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F >> 1
	eA = aV - O
	dd = E + O
	de = c + 16
	goto aU
aV:
	hZ = 0
	uH = m.G1
	if uH == 2 {
		goto ff
	}
	bf = dd
	eB = eA
	h0 = 16855146
	eC = de
	mX = hZ
	mY = hZ
fg:
	uS = m.G1
	if uS == 2 {
		goto fh
	}
	mZ = hZ
fi:
	uZ = m.G1
	if uZ == 0 {
		goto fj
	}
	eD = mX
	V = mY
fk:
	u1 = m.G1
	if u1 == 0 {
		goto fl
	}
	h2 = eB
	h3 = eD
fm:
	u3 = m.G1
	m4 = 0
	if base.B2i32(u3 == m4)|base.B2i32(mZ == m4) != 0 {
		goto fn
	}
	h4 = h3
fo:
	u6 = m.G1
	if u6 == 0 {
		goto fp
	}
fq:
	h5 = h4
t:
	u9 = m.G1
	if u9 == 0 {
		goto fr
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m6 = 1
	vj = m.G1
	if vj == m6 {
		n = E
		o = eA
		p = dd
		q = de
		r = O
		s = T
		t = aC
		u = J
		v = m6
		goto b
	}
	h6 = m5
	goto aW
ff:
	uI = m.G2
	uJ = m.G2
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uI))) = uK - 24
	uL = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(uL)))
	uM = *(*int32)(unsafe.Add(a, uint32(bS)))
	uN = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	uQ = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	bf = uM
	eB = uN
	h0 = uO
	eC = uP
	mX = uR
	mY = uQ
	goto fg
fs:
	va = m.G2
	vb = *(*int32)(unsafe.Add(a, uint32(va)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = 0
	vc = m.G2
	vd = m.G2
	ve = *(*int32)(unsafe.Add(a, uint32(vd)))
	*(*int32)(unsafe.Add(a, uint32(vc))) = ve + 4
	vf = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bf
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = h0
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = eC
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = h3
	vg = m.G2
	vh = m.G2
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = vi + 24
	m5 = 0
	goto u
fh:
	uT = m.G2
	uU = m.G2
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	*(*int32)(unsafe.Add(a, uint32(uT))) = uV - 4
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	mZ = uY
	goto fi
fj:
	u0 = m.G0
	m0 = u0 - 32
	m.G0 = m0
	eD = base.B2i32(bf == 0)
	V = m0
	goto fk
fl:
	if eD == 0 {
		goto ft
	}
	m2 = eD
fu:
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bf
	u2 = 520
	*(*uint16)(unsafe.Add(a, uint32(V)+12)) = uint16(u2)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 2337
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = m3
	if bf != 0 {
		goto fv
	}
	h1 = m3
fw:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h1
	h2 = V + 4
	h3 = m2
	goto fm
ft:
	m1 = -1
	if eB <= 0 {
		h5 = m1
		goto t
	}
	m2 = m1
	goto fu
fv:
	h1 = eB - 1
	goto fw
fn:
	m.StepsLeft = b - 1
	u4 = Fn3926(m, h2, h0, eC)
	a = m.M
	b = m.StepsLeft
	u5 = m.G1
	if u5 == 1 {
		goto fs
	}
	h4 = u4
	goto fo
fp:
	if bf == 0 {
		h5 = h4
		goto t
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u8 = 0
	*(*uint8)(unsafe.Add(a, uint32(u7))) = uint8(u8)
	goto fq
fr:
	m.G0 = V + 32
	m5 = h5
	goto u
aY:
	m8 = base.B2i32(bg&254 != 14)
	if bg&254 != 14 {
		d = E
		e = bU
		f = bg
		g = m8
		h = O
		i = T
		j = aC
		k = J
		goto a
	}
	bV = m8
	goto aZ
a0:
	m.StepsLeft = b - 1
	vn = Fn4335(m, bg)
	a = m.M
	b = m.StepsLeft
	vo = m.G1
	if vo == 1 {
		n = E
		o = bU
		p = bg
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 2
		goto b
	}
	eE = vn
	goto a1
a2:
	m9 = 0
	vq = m.G1
	if vq == 2 {
		goto fx
	}
	df = eE
	nb = m9
fy:
	vx = m.G1
	if vx == 2 {
		goto fz
	}
	nc = m9
fA:
	vE = m.G1
	if vE == 0 {
		goto fB
	}
	eF = df
	h7 = nb
fC:
	vF = m.G1
	ne = 0
	if base.B2i32(vF == ne)|base.B2i32(nc == ne) != 0 {
		goto fD
	}
	eG = eF
fE:
	vI = m.G1
	if vI == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	vU = m.G1
	if vU == 1 {
		n = E
		o = bU
		p = eE
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 3
		goto b
	}
	h9 = ni
	goto a3
fx:
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt - 8
	vu = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(vu)))
	vv = *(*int32)(unsafe.Add(a, uint32(na)))
	vw = *(*int32)(unsafe.Add(a, uint32(na)+4))
	df = vv
	nb = vw
	goto fy
fG:
	vL = m.G2
	vM = *(*int32)(unsafe.Add(a, uint32(vL)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = nf
	vN = m.G2
	vO = m.G2
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = vP + 4
	vQ = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = eF
	*(*int32)(unsafe.Add(a, uint32(nh)+4)) = h7
	vR = m.G2
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	*(*int32)(unsafe.Add(a, uint32(vR))) = vT + 8
	ni = 0
	goto v
fz:
	vy = m.G2
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	*(*int32)(unsafe.Add(a, uint32(vy))) = vA - 4
	vB = m.G2
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	nc = vD
	goto fA
fB:
	if 170 < uint32(df) {
		goto fH
	}
	nd = df
fI:
	eF = nd
	h7 = 0
	goto fC
fH:
	nd = int32(uint32(df) >> 4)
	goto fI
fD:
	nf = 0
	m.StepsLeft = b - 1
	vG = Fn4333(m, eF, nf)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		goto fG
	}
	eG = vG
	goto fE
fF:
	if eG == 0 {
		h8 = h7
		goto w
	}
	ng = eG + 12
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	if vJ&32 == 0 {
		h8 = ng
		goto w
	}
	vK = *(*int32)(unsafe.Add(a, uint32(ng)))
	h8 = vK
w:
	ni = h8
	goto v
a4:
	*(*int32)(unsafe.Add(a, uint32(c))) = h9
	eH = bU - O
	dg = E + O
	goto a5
a6:
	ia = 0
	vX = m.G1
	if vX == 2 {
		goto fJ
	}
	bh = dg
	eI = eH
	ib = 16804313
	eJ = c
	nj = ia
	nk = ia
fK:
	v8 = m.G1
	if v8 == 2 {
		goto fL
	}
	nl = ia
fM:
	wf = m.G1
	if wf == 0 {
		goto fN
	}
	eK = nj
	W = nk
fO:
	wh = m.G1
	if wh == 0 {
		goto fP
	}
	id = eI
	ie = eK
fQ:
	wj = m.G1
	nq = 0
	if base.B2i32(wj == nq)|base.B2i32(nl == nq) != 0 {
		goto fR
	}
	ig = ie
fS:
	wm = m.G1
	if wm == 0 {
		goto fT
	}
fU:
	ih = ig
x:
	wp = m.G1
	if wp == 0 {
		goto fV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	wz = m.G1
	if wz == 1 {
		n = E
		o = eH
		p = dg
		q = bV
		r = O
		s = T
		t = aC
		u = J
		v = 4
		goto b
	}
	ii = nr
	goto a7
fJ:
	vY = m.G2
	vZ = m.G2
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = v0 - 24
	v1 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	v3 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	v4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	v6 = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	v7 = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	bh = v2
	eI = v3
	ib = v4
	eJ = v5
	nj = v7
	nk = v6
	goto fK
fW:
	wq = m.G2
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	*(*int32)(unsafe.Add(a, uint32(wr))) = 0
	ws = m.G2
	wt = m.G2
	wu = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(ws))) = wu + 4
	wv = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bh
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ib
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(bX)+20)) = ie
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy + 24
	nr = 0
	goto y
fL:
	v9 = m.G2
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(v9))) = wb - 4
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	nl = we
	goto fM
fN:
	wg = m.G0
	nm = wg - 32
	m.G0 = nm
	eK = base.B2i32(bh == 0)
	W = nm
	goto fO
fP:
	if eK == 0 {
		goto fX
	}
	no = eK
fY:
	*(*int32)(unsafe.Add(a, uint32(W))) = eJ
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bh
	wi = 520
	*(*uint16)(unsafe.Add(a, uint32(W)+12)) = uint16(wi)
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 2337
	np = 0
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = np
	if bh != 0 {
		goto fZ
	}
	ic = np
f0:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = ic
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ic
	id = W + 4
	ie = no
	goto fQ
fX:
	nn = -1
	if eI <= 0 {
		ih = nn
		goto x
	}
	no = nn
	goto fY
fZ:
	ic = eI - 1
	goto f0
fR:
	m.StepsLeft = b - 1
	wk = Fn3926(m, id, ib, eJ)
	a = m.M
	b = m.StepsLeft
	wl = m.G1
	if wl == 1 {
		goto fW
	}
	ig = wk
	goto fS
fT:
	if bh == 0 {
		ih = ig
		goto x
	}
	wn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wo = 0
	*(*uint8)(unsafe.Add(a, uint32(wn))) = uint8(wo)
	goto fU
fV:
	m.G0 = W + 32
	nr = ih
	goto y
a9:
	wC = *(*int32)(unsafe.Add(a, _consts[16]))
	nt = *(*int32)(unsafe.Add(a, uint32(wC+552)))
	wD = *(*int32)(unsafe.Add(a, uint32(nt+444)))
	bi = nt
	eL = base.B2i32(uint32(w) < uint32(wD))
	goto ba
bb:
	if eL != 0 {
		eO = dh
		eP = bi
		goto j
	}
	if dh != 0 {
		eO = dh
		eP = bi
		goto j
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bi+448)))
	wF = base.B2i32(uint32(nu) < uint32(w))
	if uint32(nu) < uint32(w) {
		eO = wF
		eP = bi
		goto j
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi+432)))
	if ij != 0 {
		goto f1
	}
	nv = 0
f2:
	eM = ij + 8
	eN = nv
	goto bc
f1:
	wG = *(*int32)(unsafe.Add(a, uint32(ij)))
	nv = wG
	goto f2
bd:
	m.StepsLeft = b - 1
	wI = Fn6027(m, w, eM, eN, 4, 939)
	a = m.M
	b = m.StepsLeft
	wJ = m.G1
	if wJ == 1 {
		n = E
		o = B
		p = w
		q = eM
		r = eN
		s = T
		t = eL
		u = J
		v = 5
		goto b
	}
	nw = wI
	goto be
bf:
	nx = *(*int32)(unsafe.Add(a, uint32(w)))
	ny = 0
	aN = nx
	aD = ny
	eQ = base.B2i32(nx == ny)
	goto bg
bh:
	if eQ != 0 {
		D = E
		aF = aN
		y = aD
		aG = T
		aH = eQ
		aI = J
		goto d
	}
	nz = aN & 31
	eR = base.B2i32(30 < uint32(nz))
	aW = nz
	goto bi
bj:
	if eR != 0 {
		eV = E
		eW = eR
		im = aW
		goto o
	}
	nA = int32(1) << (uint(aW) % 32) & 1946157057
	if nA != 0 {
		D = E
		aF = aN
		y = aD
		aG = nA
		aH = aW
		aI = J
		goto d
	}
	di = base.B2i32(aW == 2)
	goto bk
bl:
	if di != 0 {
		aE = E
		nC = aW
		goto bq
	}
	nB = base.B2i32(aW != 27)
	if aW != 27 {
		eV = E
		eW = di
		im = nB
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 27
	eS = c + 512
	ik = nB
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn1035(m, 16779491, eS)
	a = m.M
	b = m.StepsLeft
	wP = m.G1
	if wP == 1 {
		n = eS
		o = B
		p = w
		q = aN
		r = aD
		s = di
		t = ik
		u = J
		v = 6
		goto b
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	a2 = w + 4
	dj = *(*int32)(unsafe.Add(a, uint32(a2)))
	bY = base.B2i32(dj == 0)
	if dj == 0 {
		D = aE
		aF = aN
		y = aD
		aG = a2
		aH = dj
		aI = bY
		goto d
	}
	wS = base.B2i32(aN&8192 == 0)
	if aN&8192 == 0 {
		bj = aE
		in = wS
		b0 = a2
		bk = dj
		b1 = bY
		goto p
	}
	eT = 0
	il = *(*int32)(unsafe.Add(a, uint32(w - -64)))
	if il == eT {
		bZ = eT
		goto l
	}
	if il&3 != 0 {
		bZ = eT
		goto l
	}
	wT = *(*int32)(unsafe.Add(a, uint32(il)))
	if wT&31 != 2 {
		bZ = eT
		goto l
	}
	wU = *(*int32)(unsafe.Add(a, uint32(w+4)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU - -64)))
	bZ = base.B2i32(wV != w)
l:
	if bZ != 0 {
		D = aE
		aF = bZ
		y = aD
		aG = a2
		aH = dj
		aI = bY
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eU != 0 {
		bj = aE
		in = bZ
		b0 = a2
		bk = eU
		b1 = bY
		goto p
	}
	nD = base.B2i32(uint32(B) < 21)
	if uint32(B) < 21 {
		D = aE
		aF = nD
		y = aD
		aG = a2
		aH = eU
		aI = bY
		goto d
	}
	RF = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(aE)+13)) = RF
	RG = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = RG
	RH = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(aE))) = RH
	D = aE
	aF = nD
	y = 0
	aG = a2
	aH = eU
	aI = bY
	goto d
bs:
	eX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	nE = base.B2i32(eX == 0)
	if eX == 0 {
		D = eV
		aF = nE
		y = aD
		aG = eW
		aH = eX
		aI = J
		goto d
	}
	nF = nE
	nG = eX
	goto bt
bu:
	wY = base.B2i32(bk&-3 == 0)
	if bk&-3 == 0 {
		D = bj
		aF = wY
		y = aD
		aG = b0
		aH = bk
		aI = b1
		goto d
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	if nH != 0 {
		goto f3
	}
	b2 = 2
f4:
	nI = base.B2i32(b2 == 2)
	if b2 == 2 {
		D = bj
		aF = b2
		y = aD
		aG = b0
		aH = nI
		aI = b1
		goto d
	}
	nJ = b2 + 12
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	if wZ&32 != 0 {
		goto f5
	}
	io = nJ
f6:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = io
	eY = c + 496
	ip = io
	iq = nI
	goto bv
f3:
	b2 = nH
	goto f4
f5:
	w0 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	io = w0
	goto f6
bw:
	ir = 0
	w2 = m.G1
	if w2 == 2 {
		goto f7
	}
	bl = bj
	eZ = B
	is = 16900712
	e0 = eY
	nK = ir
	nL = ir
f8:
	xd = m.G1
	if xd == 2 {
		goto f9
	}
	nM = ir
ga:
	xk = m.G1
	if xk == 0 {
		goto gb
	}
	e1 = nK
	X = nL
gc:
	xm = m.G1
	if xm == 0 {
		goto gd
	}
	iu = eZ
	iv = e1
ge:
	xo = m.G1
	nR = 0
	if base.B2i32(xo == nR)|base.B2i32(nM == nR) != 0 {
		goto gf
	}
	iw = iv
gg:
	xr = m.G1
	if xr == 0 {
		goto gh
	}
gi:
	ix = iw
z:
	xu = m.G1
	if xu == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	xE = m.G1
	if xE == 1 {
		n = bj
		o = B
		p = w
		q = eY
		r = ip
		s = b0
		t = iq
		u = b1
		v = 7
		goto b
	}
	nT = nS
	goto bx
f7:
	w3 = m.G2
	w4 = m.G2
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	*(*int32)(unsafe.Add(a, uint32(w3))) = w5 - 24
	w6 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(w6)))
	w7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	w8 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	xa = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	xb = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	xc = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	bl = w7
	eZ = w8
	is = w9
	e0 = xa
	nK = xc
	nL = xb
	goto f8
gk:
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xw))) = 0
	xx = m.G2
	xy = m.G2
	xz = *(*int32)(unsafe.Add(a, uint32(xy)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = xz + 4
	xA = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(xA)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = bl
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = is
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = e0
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = iv
	xB = m.G2
	xC = m.G2
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	*(*int32)(unsafe.Add(a, uint32(xB))) = xD + 24
	nS = 0
	goto A
f9:
	xe = m.G2
	xf = m.G2
	xg = *(*int32)(unsafe.Add(a, uint32(xf)))
	*(*int32)(unsafe.Add(a, uint32(xe))) = xg - 4
	xh = m.G2
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	nM = xj
	goto ga
gb:
	xl = m.G0
	nN = xl - 32
	m.G0 = nN
	e1 = base.B2i32(bl == 0)
	X = nN
	goto gc
gd:
	if e1 == 0 {
		goto gl
	}
	nP = e1
gm:
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bl
	xn = 520
	*(*uint16)(unsafe.Add(a, uint32(X)+12)) = uint16(xn)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 2337
	nQ = 0
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = nQ
	if bl != 0 {
		goto gn
	}
	it = nQ
gp:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = it
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = it
	iu = X + 4
	iv = nP
	goto ge
gl:
	nO = -1
	if eZ <= 0 {
		ix = nO
		goto z
	}
	nP = nO
	goto gm
gn:
	it = eZ - 1
	goto gp
gf:
	m.StepsLeft = b - 1
	xp = Fn3926(m, iu, is, e0)
	a = m.M
	b = m.StepsLeft
	xq = m.G1
	if xq == 1 {
		goto gk
	}
	iw = xp
	goto gg
gh:
	if bl == 0 {
		ix = iw
		goto z
	}
	xs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xt = 0
	*(*uint8)(unsafe.Add(a, uint32(xs))) = uint8(xt)
	goto gi
gj:
	m.G0 = X + 32
	nS = ix
	goto A
by:
	if uint32(B) <= uint32(y) {
		d = D
		e = B
		f = w
		g = aF
		h = y
		i = aG
		j = aH
		k = aI
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(w)))
	nV = nU & 31
	G = nU
	e2 = nV
	K = w + 12
	H = base.B2i32(nV == 7)
	goto bz
bA:
	if H != 0 {
		aO = D
		nW = e2
		goto bF
	}
	aw = e2 - 1
	switch aw {
	case 0:
		ax = D
		dP = B
		cG = w
		kq = G
		P = y
		aX = aw
		dQ = K
		aY = H
		goto cQ
	case 1, 2:
		a8 = D
		gb = B
		j2 = w
		pU = G
		dD = y
		cx = aw
		cy = K
		cz = H
		goto cC
	default:
		d = D
		e = B
		f = w
		g = G
		h = y
		i = aw
		j = K
		k = H
		goto a
	case 4:
		Q = D
		L = B
		aa = w
		ff = G
		R = y
		oj = aw
		aP = K
		goto bT
	case 7:
		dA = D
		jQ = B
		jR = w
		cu = G
		f3 = y
		pI = aw
		pJ = K
		f4 = H
		goto cx
	case 11:
		I = D
		aQ = B
		a9 = w
		qR = G
		aJ = y
		kV = aw
		aZ = K
		S = H
		goto db
	case 19:
		a5 = D
		ci = B
		fI = w
		o7 = G
		bs = y
		fJ = aw
		o8 = K
		cj = H
		goto ch
	case 25:
		x = D
		z = B
		C = w
		lq = G
		bG = y
		lr = aw
		aR = K
		ls = H
		goto dt
	case 26:
	case 27:
		cD = D
		gj = B
		kf = w
		kg = G
		dI = y
		dJ = aw
		dK = K
		dL = H
		goto cL
	case 29:
		dx = D
		jG = B
		jH = w
		py = G
		cr = y
		fW = aw
		fX = K
		fY = H
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 27
	e3 = c + 48
	iy = aw
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1035(m, 16779553, e3)
	a = m.M
	b = m.StepsLeft
	xI = m.G1
	if xI == 1 {
		n = e3
		o = B
		p = w
		q = G
		r = y
		s = iy
		t = K
		u = H
		v = 8
		goto b
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	nX = 0
	e4 = base.B2i32(G&4096 == nX)
	if e4 != nX {
		b5 = e4
		goto bH
	}
	if uint32(B) <= uint32(y+10) {
		d = aO
		e = B
		f = w
		g = G
		h = y
		i = e4
		j = K
		k = H
		goto a
	}
	e5 = aO + y
	xL = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(e5)+7)) = xL
	RI = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(e5))) = RI
	if es != 0 {
		goto gq
	}
	nY = aO
gr:
	xM = *(*int32)(unsafe.Add(a, uint32(K)))
	E = e5
	aV = B - y
	F = xM
	mF = e5
	mG = y
	T = e4
	aC = K
	J = H
	es = 1
	et = nY
	goto aK
gq:
	nY = et
	goto gr
bI:
	dk = B - y
	a3 = aO + y
	bm = base.B2i32(G&8192 == 0)
	goto bJ
bK:
	if bm != 0 {
		e9 = dk
		fa = w
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16920939
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16882237
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = int32(uint32(G)>>15) & 127
	dl = c + 96
	goto bL
bM:
	iz = 0
	xQ = m.G1
	if xQ == 2 {
		goto gs
	}
	bn = a3
	e6 = dk
	iA = 16905522
	e7 = dl
	nZ = iz
	n0 = iz
gt:
	x1 = m.G1
	if x1 == 2 {
		goto gu
	}
	n1 = iz
gv:
	x8 = m.G1
	if x8 == 0 {
		goto gw
	}
	e8 = nZ
	Y = n0
gx:
	ya = m.G1
	if ya == 0 {
		goto gy
	}
	iC = e6
	iD = e8
gz:
	yc = m.G1
	n6 = 0
	if base.B2i32(yc == n6)|base.B2i32(n1 == n6) != 0 {
		goto gA
	}
	iE = iD
gB:
	yf = m.G1
	if yf == 0 {
		goto gC
	}
gD:
	iF = iE
B:
	yi = m.G1
	if yi == 0 {
		goto gE
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ys = m.G1
	if ys == 1 {
		n = aO
		o = dk
		p = dl
		q = G
		r = a3
		s = b5
		t = bm
		u = H
		v = 9
		goto b
	}
	iG = n7
	goto bN
gs:
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT - 24
	xU = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(xU)))
	xV = *(*int32)(unsafe.Add(a, uint32(b6)))
	xW = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	xX = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	xY = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	xZ = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	x0 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	bn = xV
	e6 = xW
	iA = xX
	e7 = xY
	nZ = x0
	n0 = xZ
	goto gt
gF:
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = 0
	yl = m.G2
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	*(*int32)(unsafe.Add(a, uint32(yl))) = yn + 4
	yo = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(yo)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = bn
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = iA
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = e7
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = iD
	yp = m.G2
	yq = m.G2
	yr = *(*int32)(unsafe.Add(a, uint32(yq)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = yr + 24
	n7 = 0
	goto C
gu:
	x2 = m.G2
	x3 = m.G2
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	*(*int32)(unsafe.Add(a, uint32(x2))) = x4 - 4
	x5 = m.G2
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	n1 = x7
	goto gv
gw:
	x9 = m.G0
	n2 = x9 - 32
	m.G0 = n2
	e8 = base.B2i32(bn == 0)
	Y = n2
	goto gx
gy:
	if e8 == 0 {
		goto gG
	}
	n4 = e8
gH:
	*(*int32)(unsafe.Add(a, uint32(Y))) = e7
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bn
	yb = 520
	*(*uint16)(unsafe.Add(a, uint32(Y)+12)) = uint16(yb)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 2337
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+28)) = n5
	if bn != 0 {
		goto gI
	}
	iB = n5
gJ:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = iB
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = iB
	iC = Y + 4
	iD = n4
	goto gz
gG:
	n3 = -1
	if e6 <= 0 {
		iF = n3
		goto B
	}
	n4 = n3
	goto gH
gI:
	iB = e6 - 1
	goto gJ
gA:
	m.StepsLeft = b - 1
	yd = Fn3926(m, iC, iA, e7)
	a = m.M
	b = m.StepsLeft
	ye = m.G1
	if ye == 1 {
		goto gF
	}
	iE = yd
	goto gB
gC:
	if bn == 0 {
		iF = iE
		goto B
	}
	yg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	yh = 0
	*(*uint8)(unsafe.Add(a, uint32(yg))) = uint8(yh)
	goto gD
gE:
	m.G0 = Y + 32
	n7 = iF
	goto C
bP:
	RJ = *(*int64)(unsafe.Add(a, uint32(fa+8)))
	n8 = c + 80
	yv = *(*int32)(unsafe.Add(a, uint32(fa+16)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = yv
	n9 = 16920939
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = n9
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = RJ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n9
	dm = c - -64
	fb = n8
	goto bQ
bR:
	iH = 0
	yx = m.G1
	if yx == 2 {
		goto gK
	}
	bo = a3
	fc = e9
	iI = 16814356
	fd = dm
	oa = iH
	ob = iH
gL:
	yI = m.G1
	if yI == 2 {
		goto gM
	}
	oc = iH
gN:
	yP = m.G1
	if yP == 0 {
		goto gO
	}
	fe = oa
	Z = ob
gP:
	yR = m.G1
	if yR == 0 {
		goto gQ
	}
	iK = fc
	iL = fe
gR:
	yT = m.G1
	oh = 0
	if base.B2i32(yT == oh)|base.B2i32(oc == oh) != 0 {
		goto gS
	}
	iM = iL
gT:
	yW = m.G1
	if yW == 0 {
		goto gU
	}
gV:
	iN = iM
D:
	yZ = m.G1
	if yZ == 0 {
		goto gW
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	y9 = m.G1
	if y9 == 1 {
		n = aO
		o = e9
		p = dm
		q = fb
		r = a3
		s = b5
		t = bm
		u = H
		v = 10
		goto b
	}
	iO = oi
	goto bS
gK:
	yy = m.G2
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yA - 24
	yB = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(yB)))
	yC = *(*int32)(unsafe.Add(a, uint32(b8)))
	yD = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	yE = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	yF = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	yG = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	yH = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	bo = yC
	fc = yD
	iI = yE
	fd = yF
	oa = yH
	ob = yG
	goto gL
gX:
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = 0
	y2 = m.G2
	y3 = m.G2
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y4 + 4
	y5 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(y5)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = bo
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = iI
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = iL
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 + 24
	oi = 0
	goto E
gM:
	yJ = m.G2
	yK = m.G2
	yL = *(*int32)(unsafe.Add(a, uint32(yK)))
	*(*int32)(unsafe.Add(a, uint32(yJ))) = yL - 4
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = *(*int32)(unsafe.Add(a, uint32(yN)))
	oc = yO
	goto gN
gO:
	yQ = m.G0
	od = yQ - 32
	m.G0 = od
	fe = base.B2i32(bo == 0)
	Z = od
	goto gP
gQ:
	if fe == 0 {
		goto gY
	}
	of = fe
gZ:
	*(*int32)(unsafe.Add(a, uint32(Z))) = fd
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bo
	yS = 520
	*(*uint16)(unsafe.Add(a, uint32(Z)+12)) = uint16(yS)
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = 2337
	og = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = og
	if bo != 0 {
		goto g0
	}
	iJ = og
g1:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = iJ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = iJ
	iK = Z + 4
	iL = of
	goto gR
gY:
	oe = -1
	if fc <= 0 {
		iN = oe
		goto D
	}
	of = oe
	goto gZ
g0:
	iJ = fc - 1
	goto g1
gS:
	m.StepsLeft = b - 1
	yU = Fn3926(m, iK, iI, fd)
	a = m.M
	b = m.StepsLeft
	yV = m.G1
	if yV == 1 {
		goto gX
	}
	iM = yU
	goto gT
gU:
	if bo == 0 {
		iN = iM
		goto D
	}
	yX = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	yY = 0
	*(*uint8)(unsafe.Add(a, uint32(yX))) = uint8(yY)
	goto gV
gW:
	m.G0 = Z + 32
	oi = iN
	goto E
bU:
	fg = oj
	goto bV
bW:
	if fg != 0 {
		fm = ff
		fn = fg
		fo = H
		goto b1
	}
	zd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = zd
	fh = Q + R
	ca = L - R
	cb = c + 128
	goto bX
bY:
	iP = 0
	zf = m.G1
	if zf == 2 {
		goto g2
	}
	bp = fh
	fi = ca
	iQ = 16855013
	fj = cb
	ol = iP
	om = iP
g3:
	zq = m.G1
	if zq == 2 {
		goto g4
	}
	on = iP
g5:
	zx = m.G1
	if zx == 0 {
		goto g6
	}
	fk = ol
	ab = om
g7:
	zz = m.G1
	if zz == 0 {
		goto g8
	}
	iS = fi
	iT = fk
g9:
	zB = m.G1
	os = 0
	if base.B2i32(zB == os)|base.B2i32(on == os) != 0 {
		goto ha
	}
	iU = iT
hb:
	zE = m.G1
	if zE == 0 {
		goto hc
	}
hd:
	iV = iU
F:
	zH = m.G1
	if zH == 0 {
		goto he
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	zR = m.G1
	if zR == 1 {
		n = Q
		o = L
		p = aa
		q = fh
		r = R
		s = ca
		t = aP
		u = cb
		v = 11
		goto b
	}
	iW = ot
	goto bZ
g2:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 24
	zj = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(zj)))
	zk = *(*int32)(unsafe.Add(a, uint32(cc)))
	zl = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	zm = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	zo = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	zp = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	bp = zk
	fi = zl
	iQ = zm
	fj = zn
	ol = zp
	om = zo
	goto g3
hf:
	zI = m.G2
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	*(*int32)(unsafe.Add(a, uint32(zJ))) = 0
	zK = m.G2
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zK))) = zM + 4
	zN = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(zN)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = bp
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = iS
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(cd)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(cd)+20)) = iT
	zO = m.G2
	zP = m.G2
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)))
	*(*int32)(unsafe.Add(a, uint32(zO))) = zQ + 24
	ot = 0
	goto G
g4:
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt - 4
	zu = m.G2
	zv = *(*int32)(unsafe.Add(a, uint32(zu)))
	zw = *(*int32)(unsafe.Add(a, uint32(zv)))
	on = zw
	goto g5
g6:
	zy = m.G0
	oo = zy - 32
	m.G0 = oo
	fk = base.B2i32(bp == 0)
	ab = oo
	goto g7
g8:
	if fk == 0 {
		goto hg
	}
	oq = fk
hh:
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bp
	zA = 520
	*(*uint16)(unsafe.Add(a, uint32(ab)+12)) = uint16(zA)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 2337
	or = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = or
	if bp != 0 {
		goto hi
	}
	iR = or
hj:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = iR
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = iR
	iS = ab + 4
	iT = oq
	goto g9
hg:
	op = -1
	if fi <= 0 {
		iV = op
		goto F
	}
	oq = op
	goto hh
hi:
	iR = fi - 1
	goto hj
ha:
	m.StepsLeft = b - 1
	zC = Fn3926(m, iS, iQ, fj)
	a = m.M
	b = m.StepsLeft
	zD = m.G1
	if zD == 1 {
		goto hf
	}
	iU = zC
	goto hb
hc:
	if bp == 0 {
		iV = iU
		goto F
	}
	zF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	zG = 0
	*(*uint8)(unsafe.Add(a, uint32(zF))) = uint8(zG)
	goto hd
he:
	m.G0 = ab + 32
	ot = iV
	goto G
b0:
	fl = iW + R
	ou = base.B2i32(uint32(fl) < uint32(L))
	if uint32(fl) < uint32(L) {
		oW = ou
		fz = fl
		oX = ca
		fA = cb
		goto cc
	}
	d = Q
	e = L
	f = aa
	g = ou
	h = fl
	i = ca
	j = aP
	k = cb
	goto a
b2:
	if fm&8192 == 0 {
		goto hk
	}
	ox = fn
hl:
	zU = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	fp = zU
	iX = ox
	goto b3
hk:
	if uint32(L) <= uint32(R+8) {
		d = Q
		e = L
		f = aa
		g = fm
		h = R
		i = fn
		j = aP
		k = fo
		goto a
	}
	ov = Q + R
	ow = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(ov)+8)) = uint8(ow)
	RK = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(ov))) = RK
	ox = ow
	goto hl
b4:
	fq = 0
	zW = m.G1
	if zW == 2 {
		goto hm
	}
	a4 = aa
	oy = fq
	oz = fq
hn:
	z4 = m.G1
	if z4 == 2 {
		goto ho
	}
	oA = fq
hp:
	Ab = m.G1
	if Ab == 0 {
		goto hq
	}
	fr = oy
	iZ = oz
	oC = fq
hr:
	Ac = m.G1
	if Ac == 0 {
		goto hs
	}
	i0 = fr
	fs = iZ
ht:
	Ad = m.G1
	if fs != 0 {
		goto hu
	}
	oF = 1
hv:
	i1 = 0
	Ae = m.G1
	if base.B2i32(Ae == i1)|base.B2i32(oA == i1) != 0 {
		goto hw
	}
	oG = i1
hx:
	if oG != 0 {
		goto hy
	}
	i2 = i0
hz:
	Ah = m.G1
	if Ah == 0 {
		goto hA
	}
	oH = i2
	oI = fs
hB:
	i3 = oH
	oJ = oI
hC:
	Al = m.G1
	if Al == 0 {
		goto hD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Ay = m.G1
	if Ay == 1 {
		n = Q
		o = L
		p = aa
		q = fp
		r = R
		s = iX
		t = aP
		u = fo
		v = 12
		goto b
	}
	i5 = ft
	goto b5
hm:
	zX = m.G2
	zY = m.G2
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)))
	*(*int32)(unsafe.Add(a, uint32(zX))) = zZ - 12
	z0 = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(z0)))
	z1 = *(*int32)(unsafe.Add(a, uint32(iY)))
	z2 = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(iY)+8))
	a4 = z1
	oy = z2
	oz = z3
	goto hn
hE:
	Ap = m.G2
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = 0
	Ar = m.G2
	As = m.G2
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = At + 4
	Au = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = a4
	*(*int32)(unsafe.Add(a, uint32(i4)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(i4)+8)) = fs
	Av = m.G2
	Aw = m.G2
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(Av))) = Ax + 12
	ft = 0
	goto h
ho:
	z5 = m.G2
	z6 = m.G2
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)))
	*(*int32)(unsafe.Add(a, uint32(z5))) = z7 - 4
	z8 = m.G2
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	oA = Aa
	goto hp
hq:
	oB = *(*int32)(unsafe.Add(a, uint32(a4)))
	fr = oB
	iZ = -13
	oC = base.B2i32(uint32(oB&532676608) < 12582912)
	goto hr
hs:
	if oC != 0 {
		i3 = fr
		oJ = iZ
		goto hC
	}
	oD = 127
	oE = int32(uint32(fr)>>22) & oD
	i0 = oE
	fs = base.B2i32(oE != oD)
	goto ht
hu:
	oF = Ad
	goto hv
hw:
	oG = oF
	goto hx
hy:
	m.StepsLeft = b - 1
	Af = Fn604(m, a4)
	a = m.M
	b = m.StepsLeft
	Ag = m.G1
	if Ag == 1 {
		goto hE
	}
	i2 = Af
	goto hz
hA:
	m.StepsLeft = b - 1
	Ai = Fn611(m, i2)
	a = m.M
	b = m.StepsLeft
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai+12)))
	Ak = *(*int32)(unsafe.Add(a, uint32(a4)))
	oH = Ak
	oI = -12 - Aj
	goto hB
hD:
	if i3&8192 == 0 {
		goto hF
	}
	if i3&1073745920 != 0 {
		goto hG
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	ft = Ao
	goto h
hF:
	m.StepsLeft = b - 1
	Am = Fn1436(m, a4)
	a = m.M
	b = m.StepsLeft
	ft = Am + oJ
	goto h
hG:
	An = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	ft = An
	goto h
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = i5
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fp
	fu = Q + R
	dn = L - R
	do = c + 144
	goto b7
b8:
	i6 = 0
	AB = m.G1
	if AB == 2 {
		goto hH
	}
	bq = fu
	fv = dn
	i7 = 16852597
	fw = do
	oK = i6
	oL = i6
hI:
	AM = m.G1
	if AM == 2 {
		goto hJ
	}
	oM = i6
hK:
	AT = m.G1
	if AT == 0 {
		goto hL
	}
	fx = oK
	ac = oL
hM:
	AV = m.G1
	if AV == 0 {
		goto hN
	}
	i9 = fv
	ja = fx
hO:
	AX = m.G1
	oR = 0
	if base.B2i32(AX == oR)|base.B2i32(oM == oR) != 0 {
		goto hP
	}
	jb = ja
hQ:
	A0 = m.G1
	if A0 == 0 {
		goto hR
	}
hS:
	jc = jb
H:
	A3 = m.G1
	if A3 == 0 {
		goto hT
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Bd = m.G1
	if Bd == 1 {
		n = Q
		o = L
		p = aa
		q = fu
		r = R
		s = dn
		t = aP
		u = do
		v = 13
		goto b
	}
	jd = oS
	goto b9
hH:
	AC = m.G2
	AD = m.G2
	AE = *(*int32)(unsafe.Add(a, uint32(AD)))
	*(*int32)(unsafe.Add(a, uint32(AC))) = AE - 24
	AF = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(AF)))
	AG = *(*int32)(unsafe.Add(a, uint32(ce)))
	AH = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	AI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	AJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	AK = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	AL = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	bq = AG
	fv = AH
	i7 = AI
	fw = AJ
	oK = AL
	oL = AK
	goto hI
hU:
	A4 = m.G2
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	*(*int32)(unsafe.Add(a, uint32(A5))) = 0
	A6 = m.G2
	A7 = m.G2
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = A8 + 4
	A9 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = bq
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = i9
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = i7
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = fw
	*(*int32)(unsafe.Add(a, uint32(cf)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(cf)+20)) = ja
	Ba = m.G2
	Bb = m.G2
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)))
	*(*int32)(unsafe.Add(a, uint32(Ba))) = Bc + 24
	oS = 0
	goto I
hJ:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 4
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	oM = AS
	goto hK
hL:
	AU = m.G0
	oN = AU - 32
	m.G0 = oN
	fx = base.B2i32(bq == 0)
	ac = oN
	goto hM
hN:
	if fx == 0 {
		goto hV
	}
	oP = fx
hW:
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bq
	AW = 520
	*(*uint16)(unsafe.Add(a, uint32(ac)+12)) = uint16(AW)
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = 2337
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = oQ
	if bq != 0 {
		goto hX
	}
	i8 = oQ
hY:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = i8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i8
	i9 = ac + 4
	ja = oP
	goto hO
hV:
	oO = -1
	if fv <= 0 {
		jc = oO
		goto H
	}
	oP = oO
	goto hW
hX:
	i8 = fv - 1
	goto hY
hP:
	m.StepsLeft = b - 1
	AY = Fn3926(m, i9, i7, fw)
	a = m.M
	b = m.StepsLeft
	AZ = m.G1
	if AZ == 1 {
		goto hU
	}
	jb = AY
	goto hQ
hR:
	if bq == 0 {
		jc = jb
		goto H
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	A2 = 0
	*(*uint8)(unsafe.Add(a, uint32(A1))) = uint8(A2)
	goto hS
hT:
	m.G0 = ac + 32
	oS = jc
	goto I
ca:
	fy = jd + R
	oT = base.B2i32(uint32(L) <= uint32(fy))
	if uint32(L) <= uint32(fy) {
		d = Q
		e = L
		f = aa
		g = oT
		h = fy
		i = dn
		j = aP
		k = do
		goto a
	}
	oU = oT
	oV = fy
	goto cb
cd:
	je = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	jf = 0
	Bg = base.B2i32(jf < je)
	if jf < je {
		goto hZ
	}
	jg = jf
h0:
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if Bh&32 != 0 {
		goto h1
	}
	jh = aP
h2:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = jh
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = jg
	fB = L - fz
	dp = c + 112
	fC = jg
	dq = Q + fz
	fD = Bg
	fE = jh
	goto ce
hZ:
	jg = je
	goto h0
h1:
	Bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	jh = Bi
	goto h2
cf:
	ji = 0
	Bk = m.G1
	if Bk == 2 {
		goto h3
	}
	br = dq
	fF = fB
	jj = 16912058
	fG = dp
	oY = ji
	oZ = ji
h4:
	Bv = m.G1
	if Bv == 2 {
		goto h5
	}
	o0 = ji
h6:
	BC = m.G1
	if BC == 0 {
		goto h7
	}
	fH = oY
	ad = oZ
h8:
	BE = m.G1
	if BE == 0 {
		goto h9
	}
	jl = fF
	jm = fH
ia:
	BG = m.G1
	o5 = 0
	if base.B2i32(BG == o5)|base.B2i32(o0 == o5) != 0 {
		goto ib
	}
	jn = jm
ic:
	BJ = m.G1
	if BJ == 0 {
		goto id
	}
ie:
	jo = jn
J:
	BM = m.G1
	if BM == 0 {
		goto ig
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	BW = m.G1
	if BW == 1 {
		n = Q
		o = fB
		p = dp
		q = fC
		r = dq
		s = fD
		t = fE
		u = fA
		v = 14
		goto b
	}
	jp = o6
	goto cg
h3:
	Bl = m.G2
	Bm = m.G2
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)))
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bn - 24
	Bo = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(Bo)))
	Bp = *(*int32)(unsafe.Add(a, uint32(cg)))
	Bq = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	Br = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	Bs = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Bt = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	Bu = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	br = Bp
	fF = Bq
	jj = Br
	fG = Bs
	oY = Bu
	oZ = Bt
	goto h4
ih:
	BN = m.G2
	BO = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = 0
	BP = m.G2
	BQ = m.G2
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)))
	*(*int32)(unsafe.Add(a, uint32(BP))) = BR + 4
	BS = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(BS)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = br
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = jj
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = fG
	*(*int32)(unsafe.Add(a, uint32(ch)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(ch)+20)) = jm
	BT = m.G2
	BU = m.G2
	BV = *(*int32)(unsafe.Add(a, uint32(BU)))
	*(*int32)(unsafe.Add(a, uint32(BT))) = BV + 24
	o6 = 0
	goto K
h5:
	Bw = m.G2
	Bx = m.G2
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = By - 4
	Bz = m.G2
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	o0 = BB
	goto h6
h7:
	BD = m.G0
	o1 = BD - 32
	m.G0 = o1
	fH = base.B2i32(br == 0)
	ad = o1
	goto h8
h9:
	if fH == 0 {
		goto ii
	}
	o3 = fH
ij:
	*(*int32)(unsafe.Add(a, uint32(ad))) = fG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = br
	BF = 520
	*(*uint16)(unsafe.Add(a, uint32(ad)+12)) = uint16(BF)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 2337
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = o4
	if br != 0 {
		goto ik
	}
	jk = o4
il:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = jk
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = jk
	jl = ad + 4
	jm = o3
	goto ia
ii:
	o2 = -1
	if fF <= 0 {
		jo = o2
		goto J
	}
	o3 = o2
	goto ij
ik:
	jk = fF - 1
	goto il
ib:
	m.StepsLeft = b - 1
	BH = Fn3926(m, jl, jj, fG)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		goto ih
	}
	jn = BH
	goto ic
id:
	if br == 0 {
		jo = jn
		goto J
	}
	BK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	BL = 0
	*(*uint8)(unsafe.Add(a, uint32(BK))) = uint8(BL)
	goto ie
ig:
	m.G0 = ad + 32
	o6 = jo
	goto K
ci:
	BZ = *(*int32)(unsafe.Add(a, uint32(fI+16)))
	o9 = *(*int32)(unsafe.Add(a, uint32(fI+12)))
	a6 = o9
	ck = BZ
	fK = base.B2i32(o9 == 0)
	goto cj
ck:
	if fK != 0 {
		dt = ci
		du = a6
		a7 = bs
		cn = fJ
		co = fK
		goto k
	}
	pa = a6 & 3
	if pa != 0 {
		dt = ci
		du = a6
		a7 = bs
		cn = fJ
		co = pa
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a6)))
	pb = base.B2i32(fL&31 != 5)
	if fL&31 != 5 {
		dt = ci
		du = a6
		a7 = bs
		cn = pb
		co = fL
		goto k
	}
	pc = a6 + 12
	pd = 0
	pe = base.B2i32(fL&8192 == pd)
	if pe == pd {
		goto im
	}
	pf = pc
in:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = pf
	fM = ci - bs
	dr = c + 176
	ds = a5 + bs
	fN = pb
	fO = pe
	goto cl
im:
	B1 = *(*int32)(unsafe.Add(a, uint32(pc)))
	pf = B1
	goto in
cm:
	jq = 0
	B3 = m.G1
	if B3 == 2 {
		goto io
	}
	bt = ds
	fP = fM
	jr = 16861829
	fQ = dr
	pg = jq
	ph = jq
ip:
	Ce = m.G1
	if Ce == 2 {
		goto iq
	}
	pi = jq
ir:
	Cl = m.G1
	if Cl == 0 {
		goto is
	}
	fR = pg
	ae = ph
it:
	Cn = m.G1
	if Cn == 0 {
		goto iu
	}
	jt = fP
	ju = fR
iv:
	Cp = m.G1
	pn = 0
	if base.B2i32(Cp == pn)|base.B2i32(pi == pn) != 0 {
		goto iw
	}
	jv = ju
ix:
	Cs = m.G1
	if Cs == 0 {
		goto iy
	}
iz:
	jw = jv
L:
	Cv = m.G1
	if Cv == 0 {
		goto iA
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	CF = m.G1
	if CF == 1 {
		n = a5
		o = fM
		p = dr
		q = ck
		r = ds
		s = fN
		t = fO
		u = cj
		v = 15
		goto b
	}
	jx = po
	goto cn
io:
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 - 24
	B7 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(B7)))
	B8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	B9 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ca = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Cb = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Cc = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Cd = *(*int32)(unsafe.Add(a, uint32(cl)+20))
	bt = B8
	fP = B9
	jr = Ca
	fQ = Cb
	pg = Cd
	ph = Cc
	goto ip
iB:
	Cw = m.G2
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	*(*int32)(unsafe.Add(a, uint32(Cx))) = 0
	Cy = m.G2
	Cz = m.G2
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	*(*int32)(unsafe.Add(a, uint32(Cy))) = CA + 4
	CB = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(CB)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = bt
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = jt
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = jr
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = fQ
	*(*int32)(unsafe.Add(a, uint32(cm)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(cm)+20)) = ju
	CC = m.G2
	CD = m.G2
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	*(*int32)(unsafe.Add(a, uint32(CC))) = CE + 24
	po = 0
	goto M
iq:
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch - 4
	Ci = m.G2
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)))
	pi = Ck
	goto ir
is:
	Cm = m.G0
	pj = Cm - 32
	m.G0 = pj
	fR = base.B2i32(bt == 0)
	ae = pj
	goto it
iu:
	if fR == 0 {
		goto iC
	}
	pl = fR
iD:
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bt
	Co = 520
	*(*uint16)(unsafe.Add(a, uint32(ae)+12)) = uint16(Co)
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = 2337
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = pm
	if bt != 0 {
		goto iE
	}
	js = pm
iF:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = js
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = js
	jt = ae + 4
	ju = pl
	goto iv
iC:
	pk = -1
	if fP <= 0 {
		jw = pk
		goto L
	}
	pl = pk
	goto iD
iE:
	js = fP - 1
	goto iF
iw:
	m.StepsLeft = b - 1
	Cq = Fn3926(m, jt, jr, fQ)
	a = m.M
	b = m.StepsLeft
	Cr = m.G1
	if Cr == 1 {
		goto iB
	}
	jv = Cq
	goto ix
iy:
	if bt == 0 {
		jw = jv
		goto L
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Cu = 0
	*(*uint8)(unsafe.Add(a, uint32(Ct))) = uint8(Cu)
	goto iz
iA:
	m.G0 = ae + 32
	po = jw
	goto M
co:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = du
	fS = dt - a7
	dv = a5 + a7
	dw = c + 160
	goto cp
cq:
	jy = 0
	CJ = m.G1
	if CJ == 2 {
		goto iG
	}
	bu = dv
	fT = fS
	jz = 16861839
	fU = dw
	pp = jy
	pq = jy
iH:
	CU = m.G1
	if CU == 2 {
		goto iI
	}
	pr = jy
iJ:
	C1 = m.G1
	if C1 == 0 {
		goto iK
	}
	fV = pp
	af = pq
iL:
	C3 = m.G1
	if C3 == 0 {
		goto iM
	}
	jB = fT
	jC = fV
iN:
	C5 = m.G1
	pw = 0
	if base.B2i32(C5 == pw)|base.B2i32(pr == pw) != 0 {
		goto iO
	}
	jD = jC
iP:
	C8 = m.G1
	if C8 == 0 {
		goto iQ
	}
iR:
	jE = jD
N:
	Db = m.G1
	if Db == 0 {
		goto iS
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Dl = m.G1
	if Dl == 1 {
		n = a5
		o = fS
		p = dv
		q = dw
		r = a7
		s = cn
		t = co
		u = cj
		v = 16
		goto b
	}
	jF = px
	goto cr
iG:
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM - 24
	CN = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(CN)))
	CO = *(*int32)(unsafe.Add(a, uint32(cp)))
	CP = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	CR = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	CS = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	CT = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	bu = CO
	fT = CP
	jz = CQ
	fU = CR
	pp = CT
	pq = CS
	goto iH
iT:
	Dc = m.G2
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)))
	*(*int32)(unsafe.Add(a, uint32(Dd))) = 0
	De = m.G2
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	*(*int32)(unsafe.Add(a, uint32(De))) = Dg + 4
	Dh = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(Dh)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = bu
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = jB
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = jz
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = fU
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = jC
	Di = m.G2
	Dj = m.G2
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)))
	*(*int32)(unsafe.Add(a, uint32(Di))) = Dk + 24
	px = 0
	goto O
iI:
	CV = m.G2
	CW = m.G2
	CX = *(*int32)(unsafe.Add(a, uint32(CW)))
	*(*int32)(unsafe.Add(a, uint32(CV))) = CX - 4
	CY = m.G2
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)))
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)))
	pr = C0
	goto iJ
iK:
	C2 = m.G0
	ps = C2 - 32
	m.G0 = ps
	fV = base.B2i32(bu == 0)
	af = ps
	goto iL
iM:
	if fV == 0 {
		goto iU
	}
	pu = fV
iV:
	*(*int32)(unsafe.Add(a, uint32(af))) = fU
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bu
	C4 = 520
	*(*uint16)(unsafe.Add(a, uint32(af)+12)) = uint16(C4)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 2337
	pv = 0
	*(*int32)(unsafe.Add(a, uint32(af)+28)) = pv
	if bu != 0 {
		goto iW
	}
	jA = pv
iX:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = jA
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = jA
	jB = af + 4
	jC = pu
	goto iN
iU:
	pt = -1
	if fT <= 0 {
		jE = pt
		goto N
	}
	pu = pt
	goto iV
iW:
	jA = fT - 1
	goto iX
iO:
	m.StepsLeft = b - 1
	C6 = Fn3926(m, jB, jz, fU)
	a = m.M
	b = m.StepsLeft
	C7 = m.G1
	if C7 == 1 {
		goto iT
	}
	jD = C6
	goto iP
iQ:
	if bu == 0 {
		jE = jD
		goto N
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Da = 0
	*(*uint8)(unsafe.Add(a, uint32(C9))) = uint8(Da)
	goto iR
iS:
	m.G0 = af + 32
	px = jE
	goto O
ct:
	Do = *(*int32)(unsafe.Add(a, uint32(jH+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Do
	fZ = jG - cr
	dy = dx + cr
	dz = c + 192
	goto cu
cv:
	jI = 0
	Dq = m.G1
	if Dq == 2 {
		goto iY
	}
	bv = dy
	f0 = fZ
	jJ = 16814595
	f1 = dz
	pz = jI
	pA = jI
iZ:
	DB = m.G1
	if DB == 2 {
		goto i0
	}
	pB = jI
i1:
	DI = m.G1
	if DI == 0 {
		goto i2
	}
	f2 = pz
	ag = pA
i3:
	DK = m.G1
	if DK == 0 {
		goto i4
	}
	jL = f0
	jM = f2
i5:
	DM = m.G1
	pG = 0
	if base.B2i32(DM == pG)|base.B2i32(pB == pG) != 0 {
		goto i6
	}
	jN = jM
i7:
	DP = m.G1
	if DP == 0 {
		goto i8
	}
i9:
	jO = jN
P:
	DS = m.G1
	if DS == 0 {
		goto ja
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	D2 = m.G1
	if D2 == 1 {
		n = dx
		o = fZ
		p = dy
		q = dz
		r = cr
		s = fW
		t = fX
		u = fY
		v = 17
		goto b
	}
	jP = pH
	goto cw
iY:
	Dr = m.G2
	Ds = m.G2
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)))
	*(*int32)(unsafe.Add(a, uint32(Dr))) = Dt - 24
	Du = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dv = *(*int32)(unsafe.Add(a, uint32(cs)))
	Dw = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	Dx = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	Dy = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Dz = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	DA = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	bv = Dv
	f0 = Dw
	jJ = Dx
	f1 = Dy
	pz = DA
	pA = Dz
	goto iZ
jb:
	DT = m.G2
	DU = *(*int32)(unsafe.Add(a, uint32(DT)))
	*(*int32)(unsafe.Add(a, uint32(DU))) = 0
	DV = m.G2
	DW = m.G2
	DX = *(*int32)(unsafe.Add(a, uint32(DW)))
	*(*int32)(unsafe.Add(a, uint32(DV))) = DX + 4
	DY = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(DY)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = bv
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = jL
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = jJ
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = f1
	*(*int32)(unsafe.Add(a, uint32(ct)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(ct)+20)) = jM
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 + 24
	pH = 0
	goto Q
i0:
	DC = m.G2
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DC))) = DE - 4
	DF = m.G2
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	pB = DH
	goto i1
i2:
	DJ = m.G0
	pC = DJ - 32
	m.G0 = pC
	f2 = base.B2i32(bv == 0)
	ag = pC
	goto i3
i4:
	if f2 == 0 {
		goto jc
	}
	pE = f2
jd:
	*(*int32)(unsafe.Add(a, uint32(ag))) = f1
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bv
	DL = 520
	*(*uint16)(unsafe.Add(a, uint32(ag)+12)) = uint16(DL)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = 2337
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = pF
	if bv != 0 {
		goto je
	}
	jK = pF
jf:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = jK
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = jK
	jL = ag + 4
	jM = pE
	goto i5
jc:
	pD = -1
	if f0 <= 0 {
		jO = pD
		goto P
	}
	pE = pD
	goto jd
je:
	jK = f0 - 1
	goto jf
i6:
	m.StepsLeft = b - 1
	DN = Fn3926(m, jL, jJ, f1)
	a = m.M
	b = m.StepsLeft
	DO = m.G1
	if DO == 1 {
		goto jb
	}
	jN = DN
	goto i7
i8:
	if bv == 0 {
		jO = jN
		goto P
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	DR = 0
	*(*uint8)(unsafe.Add(a, uint32(DQ))) = uint8(DR)
	goto i9
ja:
	m.G0 = ag + 32
	pH = jO
	goto Q
cy:
	jS = cu & 32768
	if jS != 0 {
		goto jg
	}
	jT = 65
jh:
	if jS != 0 {
		goto ji
	}
	pK = int32(uint32(cu)>>16) & 15
jj:
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = pK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = jT
	f5 = jQ - f3
	dB = c + 208
	dC = dA + f3
	f6 = jT
	f7 = jS
	goto cz
jg:
	jT = 83
	goto jh
ji:
	D5 = *(*int32)(unsafe.Add(a, uint32(jR+24)))
	pK = D5
	goto jj
cA:
	jU = 0
	D7 = m.G1
	if D7 == 2 {
		goto jk
	}
	bw = dC
	f8 = f5
	jV = 16852510
	f9 = dB
	pL = jU
	pM = jU
jl:
	Ei = m.G1
	if Ei == 2 {
		goto jm
	}
	pN = jU
jn:
	Ep = m.G1
	if Ep == 0 {
		goto jo
	}
	ga = pL
	ah = pM
jp:
	Er = m.G1
	if Er == 0 {
		goto jq
	}
	jX = f8
	jY = ga
jr:
	Et = m.G1
	pS = 0
	if base.B2i32(Et == pS)|base.B2i32(pN == pS) != 0 {
		goto js
	}
	jZ = jY
jt:
	Ew = m.G1
	if Ew == 0 {
		goto ju
	}
jv:
	j0 = jZ
R:
	Ez = m.G1
	if Ez == 0 {
		goto jw
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	EJ = m.G1
	if EJ == 1 {
		n = dA
		o = f5
		p = dB
		q = cu
		r = dC
		s = f6
		t = f7
		u = f4
		v = 18
		goto b
	}
	j1 = pT
	goto cB
jk:
	D8 = m.G2
	D9 = m.G2
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)))
	*(*int32)(unsafe.Add(a, uint32(D8))) = Ea - 24
	Eb = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(Eb)))
	Ec = *(*int32)(unsafe.Add(a, uint32(cv)))
	Ed = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	Ee = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	Ef = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Eg = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	Eh = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	bw = Ec
	f8 = Ed
	jV = Ee
	f9 = Ef
	pL = Eh
	pM = Eg
	goto jl
jx:
	EA = m.G2
	EB = *(*int32)(unsafe.Add(a, uint32(EA)))
	*(*int32)(unsafe.Add(a, uint32(EB))) = 0
	EC = m.G2
	ED = m.G2
	EE = *(*int32)(unsafe.Add(a, uint32(ED)))
	*(*int32)(unsafe.Add(a, uint32(EC))) = EE + 4
	EF = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(EF)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bw
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = jX
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = jV
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = f9
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(cw)+20)) = jY
	EG = m.G2
	EH = m.G2
	EI = *(*int32)(unsafe.Add(a, uint32(EH)))
	*(*int32)(unsafe.Add(a, uint32(EG))) = EI + 24
	pT = 0
	goto S
jm:
	Ej = m.G2
	Ek = m.G2
	El = *(*int32)(unsafe.Add(a, uint32(Ek)))
	*(*int32)(unsafe.Add(a, uint32(Ej))) = El - 4
	Em = m.G2
	En = *(*int32)(unsafe.Add(a, uint32(Em)))
	Eo = *(*int32)(unsafe.Add(a, uint32(En)))
	pN = Eo
	goto jn
jo:
	Eq = m.G0
	pO = Eq - 32
	m.G0 = pO
	ga = base.B2i32(bw == 0)
	ah = pO
	goto jp
jq:
	if ga == 0 {
		goto jy
	}
	pQ = ga
jz:
	*(*int32)(unsafe.Add(a, uint32(ah))) = f9
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bw
	Es = 520
	*(*uint16)(unsafe.Add(a, uint32(ah)+12)) = uint16(Es)
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = 2337
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = pR
	if bw != 0 {
		goto jA
	}
	jW = pR
jB:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = jW
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = jW
	jX = ah + 4
	jY = pQ
	goto jr
jy:
	pP = -1
	if f8 <= 0 {
		j0 = pP
		goto R
	}
	pQ = pP
	goto jz
jA:
	jW = f8 - 1
	goto jB
js:
	m.StepsLeft = b - 1
	Eu = Fn3926(m, jX, jV, f9)
	a = m.M
	b = m.StepsLeft
	Ev = m.G1
	if Ev == 1 {
		goto jx
	}
	jZ = Eu
	goto jt
ju:
	if bw == 0 {
		j0 = jZ
		goto R
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Ey = 0
	*(*uint8)(unsafe.Add(a, uint32(Ex))) = uint8(Ey)
	goto jv
jw:
	m.G0 = ah + 32
	pT = j0
	goto S
cD:
	pV = *(*int32)(unsafe.Add(a, uint32(j2+76)))
	if pV != 0 {
		goto jC
	}
	j3 = 2
jD:
	dE = j3
	gc = base.B2i32(j3 == 2)
	goto cE
jC:
	j3 = pV
	goto jD
cF:
	if gc != 0 {
		dH = gb
		kd = dE
		gi = gc
		cC = dD
		goto cJ
	}
	pW = dE + 12
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+1)))
	if EN&32 != 0 {
		goto jE
	}
	j4 = pW
jF:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = j4
	gd = gb - dD
	dF = c + 224
	ge = j4
	dG = a8 + dD
	goto cG
jE:
	EO = *(*int32)(unsafe.Add(a, uint32(pW)))
	j4 = EO
	goto jF
cH:
	j5 = 0
	EQ = m.G1
	if EQ == 2 {
		goto jG
	}
	bx = dG
	gf = gd
	j6 = 16804314
	gg = dF
	pX = j5
	pY = j5
jH:
	E1 = m.G1
	if E1 == 2 {
		goto jI
	}
	pZ = j5
jJ:
	E8 = m.G1
	if E8 == 0 {
		goto jK
	}
	gh = pX
	ai = pY
jL:
	Fa = m.G1
	if Fa == 0 {
		goto jM
	}
	j8 = gf
	j9 = gh
jN:
	Fc = m.G1
	p4 = 0
	if base.B2i32(Fc == p4)|base.B2i32(pZ == p4) != 0 {
		goto jO
	}
	ka = j9
jP:
	Ff = m.G1
	if Ff == 0 {
		goto jQ
	}
jR:
	kb = ka
T:
	Fi = m.G1
	if Fi == 0 {
		goto jS
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fs = m.G1
	if Fs == 1 {
		n = a8
		o = gd
		p = dF
		q = ge
		r = dG
		s = cx
		t = cy
		u = cz
		v = 19
		goto b
	}
	kc = p5
	goto cI
jG:
	ER = m.G2
	ES = m.G2
	ET = *(*int32)(unsafe.Add(a, uint32(ES)))
	*(*int32)(unsafe.Add(a, uint32(ER))) = ET - 24
	EU = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(EU)))
	EV = *(*int32)(unsafe.Add(a, uint32(cA)))
	EW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	EX = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	EY = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	EZ = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	E0 = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	bx = EV
	gf = EW
	j6 = EX
	gg = EY
	pX = E0
	pY = EZ
	goto jH
jT:
	Fj = m.G2
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)))
	*(*int32)(unsafe.Add(a, uint32(Fk))) = 0
	Fl = m.G2
	Fm = m.G2
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)))
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn + 4
	Fo = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(Fo)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = bx
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = j6
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(cB)+20)) = j9
	Fp = m.G2
	Fq = m.G2
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)))
	*(*int32)(unsafe.Add(a, uint32(Fp))) = Fr + 24
	p5 = 0
	goto U
jI:
	E2 = m.G2
	E3 = m.G2
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4 - 4
	E5 = m.G2
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)))
	pZ = E7
	goto jJ
jK:
	E9 = m.G0
	p0 = E9 - 32
	m.G0 = p0
	gh = base.B2i32(bx == 0)
	ai = p0
	goto jL
jM:
	if gh == 0 {
		goto jU
	}
	p2 = gh
jV:
	*(*int32)(unsafe.Add(a, uint32(ai))) = gg
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bx
	Fb = 520
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(Fb)
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = 2337
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = p3
	if bx != 0 {
		goto jW
	}
	j7 = p3
jX:
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = j7
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = j7
	j8 = ai + 4
	j9 = p2
	goto jN
jU:
	p1 = -1
	if gf <= 0 {
		kb = p1
		goto T
	}
	p2 = p1
	goto jV
jW:
	j7 = gf - 1
	goto jX
jO:
	m.StepsLeft = b - 1
	Fd = Fn3926(m, j8, j6, gg)
	a = m.M
	b = m.StepsLeft
	Fe = m.G1
	if Fe == 1 {
		goto jT
	}
	ka = Fd
	goto jP
jQ:
	if bx == 0 {
		kb = ka
		goto T
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Fh = 0
	*(*uint8)(unsafe.Add(a, uint32(Fg))) = uint8(Fh)
	goto jR
jS:
	m.G0 = ai + 32
	p5 = kb
	goto U
cK:
	if uint32(dH) <= uint32(cC+6) {
		d = a8
		e = dH
		f = kd
		g = gi
		h = cC
		i = cx
		j = cy
		k = cz
		goto a
	}
	ke = a8 + cC
	Fv = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ke)+3)) = Fv
	Fw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(ke))) = Fw
	d = a8
	e = dH
	f = ke
	g = gi
	h = cC
	i = cx
	j = cy
	k = cz
	goto a
cM:
	Fy = *(*int32)(unsafe.Add(a, uint32(kf+4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(Fy+76)))
	if p6 != 0 {
		goto jY
	}
	dM = 2
jZ:
	if dM == 2 {
		d = cD
		e = gj
		f = dM
		g = kg
		h = dI
		i = dJ
		j = dK
		k = dL
		goto a
	}
	p7 = dM + 12
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+1)))
	if Fz&32 != 0 {
		goto j0
	}
	kh = p7
j1:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = kh
	gk = gj - dI
	dN = c + 240
	gl = kh
	dO = cD + dI
	goto cN
jY:
	dM = p6
	goto jZ
j0:
	FA = *(*int32)(unsafe.Add(a, uint32(p7)))
	kh = FA
	goto j1
cO:
	ki = 0
	FC = m.G1
	if FC == 2 {
		goto j2
	}
	by = dO
	gm = gk
	kj = 16800271
	gn = dN
	p8 = ki
	p9 = ki
j3:
	FN = m.G1
	if FN == 2 {
		goto j4
	}
	qa = ki
j5:
	FU = m.G1
	if FU == 0 {
		goto j6
	}
	gp = p8
	aj = p9
j7:
	FW = m.G1
	if FW == 0 {
		goto j8
	}
	kl = gm
	km = gp
j9:
	FY = m.G1
	qf = 0
	if base.B2i32(FY == qf)|base.B2i32(qa == qf) != 0 {
		goto ka
	}
	kn = km
kb:
	F1 = m.G1
	if F1 == 0 {
		goto kc
	}
kd:
	ko = kn
V:
	F4 = m.G1
	if F4 == 0 {
		goto ke
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Ge = m.G1
	if Ge == 1 {
		n = cD
		o = gk
		p = dN
		q = gl
		r = dO
		s = dJ
		t = dK
		u = dL
		v = 20
		goto b
	}
	kp = qg
	goto cP
j2:
	FD = m.G2
	FE = m.G2
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	*(*int32)(unsafe.Add(a, uint32(FD))) = FF - 24
	FG = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(FG)))
	FH = *(*int32)(unsafe.Add(a, uint32(cE)))
	FI = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	FK = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	FL = *(*int32)(unsafe.Add(a, uint32(cE)+16))
	FM = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	by = FH
	gm = FI
	kj = FJ
	gn = FK
	p8 = FM
	p9 = FL
	goto j3
kf:
	F5 = m.G2
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)))
	*(*int32)(unsafe.Add(a, uint32(F6))) = 0
	F7 = m.G2
	F8 = m.G2
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
	*(*int32)(unsafe.Add(a, uint32(F7))) = F9 + 4
	Ga = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(Ga)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = by
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = kl
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = gn
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(cF)+20)) = km
	Gb = m.G2
	Gc = m.G2
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	*(*int32)(unsafe.Add(a, uint32(Gb))) = Gd + 24
	qg = 0
	goto W
j4:
	FO = m.G2
	FP = m.G2
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)))
	*(*int32)(unsafe.Add(a, uint32(FO))) = FQ - 4
	FR = m.G2
	FS = *(*int32)(unsafe.Add(a, uint32(FR)))
	FT = *(*int32)(unsafe.Add(a, uint32(FS)))
	qa = FT
	goto j5
j6:
	FV = m.G0
	qb = FV - 32
	m.G0 = qb
	gp = base.B2i32(by == 0)
	aj = qb
	goto j7
j8:
	if gp == 0 {
		goto kg
	}
	qd = gp
kh:
	*(*int32)(unsafe.Add(a, uint32(aj))) = gn
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = by
	FX = 520
	*(*uint16)(unsafe.Add(a, uint32(aj)+12)) = uint16(FX)
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = 2337
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = qe
	if by != 0 {
		goto ki
	}
	kk = qe
kj:
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = kk
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = kk
	kl = aj + 4
	km = qd
	goto j9
kg:
	qc = -1
	if gm <= 0 {
		ko = qc
		goto V
	}
	qd = qc
	goto kh
ki:
	kk = gm - 1
	goto kj
ka:
	m.StepsLeft = b - 1
	FZ = Fn3926(m, kl, kj, gn)
	a = m.M
	b = m.StepsLeft
	F0 = m.G1
	if F0 == 1 {
		goto kf
	}
	kn = FZ
	goto kb
kc:
	if by == 0 {
		ko = kn
		goto V
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	F3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F2))) = uint8(F3)
	goto kd
ke:
	m.G0 = aj + 32
	qg = ko
	goto W
cR:
	kr = 0
	Gh = m.G1
	if Gh == 2 {
		goto kk
	}
	cH = cG
	qi = kr
kl:
	Go = m.G1
	if Go == 2 {
		goto km
	}
	qj = kr
kn:
	Gv = m.G1
	if Gv == 0 {
		goto ko
	}
	gq = qi
	qk = kr
kp:
	Gw = m.G1
	if Gw == 0 {
		goto kq
	}
	ks = gq
kr:
	Gx = m.G1
	ql = 0
	if base.B2i32(Gx == ql)|base.B2i32(qj == ql) != 0 {
		goto ks
	}
	qm = ks
kt:
	dR = qm
i:
	GA = m.G1
	if GA == 0 {
		goto ku
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	GK = m.G1
	if GK == 1 {
		n = ax
		o = dP
		p = cG
		q = kq
		r = P
		s = aX
		t = dQ
		u = aY
		v = 21
		goto b
	}
	kt = qo
	goto cS
kk:
	Gi = m.G2
	Gj = m.G2
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)))
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk - 8
	Gl = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(Gl)))
	Gm = *(*int32)(unsafe.Add(a, uint32(qh)))
	Gn = *(*int32)(unsafe.Add(a, uint32(qh)+4))
	cH = Gm
	qi = Gn
	goto kl
kv:
	GB = m.G2
	GC = *(*int32)(unsafe.Add(a, uint32(GB)))
	*(*int32)(unsafe.Add(a, uint32(GC))) = 0
	GD = m.G2
	GE = m.G2
	GF = *(*int32)(unsafe.Add(a, uint32(GE)))
	*(*int32)(unsafe.Add(a, uint32(GD))) = GF + 4
	GG = m.G2
	qn = *(*int32)(unsafe.Add(a, uint32(GG)))
	*(*int32)(unsafe.Add(a, uint32(qn))) = cH
	*(*int32)(unsafe.Add(a, uint32(qn)+4)) = ks
	GH = m.G2
	GI = m.G2
	GJ = *(*int32)(unsafe.Add(a, uint32(GI)))
	*(*int32)(unsafe.Add(a, uint32(GH))) = GJ + 8
	qo = 0
	goto X
km:
	Gp = m.G2
	Gq = m.G2
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr - 4
	Gs = m.G2
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)))
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	qj = Gu
	goto kn
ko:
	gq = 1
	qk = base.B2i32(cH == 0)
	goto kp
kq:
	if qk != 0 {
		dR = gq
		goto i
	}
	if cH&3 != 0 {
		dR = gq
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cH)))
	switch gr&31 - 1 {
	case 0:
		goto kw
	case 1, 2:
		goto kx
	default:
	}
	ks = gr
	goto kr
kx:
	dR = int32(uint32(gr) >> 16)
	goto i
kw:
	dR = int32(uint32(gr) >> 16)
	goto i
ks:
	m.StepsLeft = b - 1
	Gy = Fn4806(m, cH)
	a = m.M
	b = m.StepsLeft
	Gz = m.G1
	if Gz == 1 {
		goto kv
	}
	qm = Gy
	goto kt
ku:
	qo = base.B2i32(dR == 2)
	goto X
cT:
	gs = kt
	goto cU
cV:
	if gs != 0 {
		gx = dP
		dU = cG
		qy = gs
		goto cZ
	}
	GN = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	GO = *(*int32)(unsafe.Add(a, uint32(GN+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = GO
	gt = dP - P
	dS = ax + P
	dT = c + 256
	goto cW
cX:
	ku = 0
	GQ = m.G1
	if GQ == 2 {
		goto ky
	}
	bz = dS
	gu = gt
	kv = 16781125
	gv = dT
	qp = ku
	qq = ku
kz:
	G4 = m.G1
	if G4 == 2 {
		goto kA
	}
	qr = ku
kB:
	Hb = m.G1
	if Hb == 0 {
		goto kC
	}
	gw = qp
	ak = qq
kD:
	Hd = m.G1
	if Hd == 0 {
		goto kE
	}
	kx = gu
	ky = gw
kF:
	Hf = m.G1
	qw = 0
	if base.B2i32(Hf == qw)|base.B2i32(qr == qw) != 0 {
		goto kG
	}
	kz = ky
kH:
	Hi = m.G1
	if Hi == 0 {
		goto kI
	}
kJ:
	kA = kz
Y:
	Hl = m.G1
	if Hl == 0 {
		goto kK
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Hv = m.G1
	if Hv == 1 {
		n = ax
		o = gt
		p = dS
		q = dT
		r = P
		s = aX
		t = dQ
		u = aY
		v = 22
		goto b
	}
	kB = qx
	goto cY
ky:
	GR = m.G2
	GS = m.G2
	GT = *(*int32)(unsafe.Add(a, uint32(GS)))
	*(*int32)(unsafe.Add(a, uint32(GR))) = GT - 24
	GU = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(GU)))
	GV = *(*int32)(unsafe.Add(a, uint32(cI)))
	GW = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	GY = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	GZ = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	G3 = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	bz = GV
	gu = GW
	kv = GX
	gv = GY
	qp = G3
	qq = GZ
	goto kz
kL:
	Hm = m.G2
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
	*(*int32)(unsafe.Add(a, uint32(Hn))) = 0
	Ho = m.G2
	Hp = m.G2
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)))
	*(*int32)(unsafe.Add(a, uint32(Ho))) = Hq + 4
	Hr = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(Hr)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bz
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = kv
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(cJ)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(cJ)+20)) = ky
	Hs = m.G2
	Ht = m.G2
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)))
	*(*int32)(unsafe.Add(a, uint32(Hs))) = Hu + 24
	qx = 0
	goto Z
kA:
	G5 = m.G2
	G6 = m.G2
	G7 = *(*int32)(unsafe.Add(a, uint32(G6)))
	*(*int32)(unsafe.Add(a, uint32(G5))) = G7 - 4
	G8 = m.G2
	G9 = *(*int32)(unsafe.Add(a, uint32(G8)))
	Ha = *(*int32)(unsafe.Add(a, uint32(G9)))
	qr = Ha
	goto kB
kC:
	Hc = m.G0
	qs = Hc - 32
	m.G0 = qs
	gw = base.B2i32(bz == 0)
	ak = qs
	goto kD
kE:
	if gw == 0 {
		goto kM
	}
	qu = gw
kN:
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bz
	He = 520
	*(*uint16)(unsafe.Add(a, uint32(ak)+12)) = uint16(He)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 2337
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = qv
	if bz != 0 {
		goto kO
	}
	kw = qv
kP:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = kw
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = kw
	kx = ak + 4
	ky = qu
	goto kF
kM:
	qt = -1
	if gu <= 0 {
		kA = qt
		goto Y
	}
	qu = qt
	goto kN
kO:
	kw = gu - 1
	goto kP
kG:
	m.StepsLeft = b - 1
	Hg = Fn3926(m, kx, kv, gv)
	a = m.M
	b = m.StepsLeft
	Hh = m.G1
	if Hh == 1 {
		goto kL
	}
	kz = Hg
	goto kH
kI:
	if bz == 0 {
		kA = kz
		goto Y
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Hk = 0
	*(*uint8)(unsafe.Add(a, uint32(Hj))) = uint8(Hk)
	goto kJ
kK:
	m.G0 = ak + 32
	qx = kA
	goto Z
c0:
	Hy = int32(*(*uint16)(unsafe.Add(a, uint32(dU)+2)))
	Hz = *(*int32)(unsafe.Add(a, _consts[26]))
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)))
	HB = *(*int32)(unsafe.Add(a, uint32(HA+Hy*24+12)))
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	gy = HB
	bA = base.B2i32(HC&32 == 0)
	goto c1
c2:
	if bA != 0 {
		kK = gx
		kL = dU
		kM = gy
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = gy
	gz = gx - P
	dV = ax + P
	dW = c + 288
	goto c3
c4:
	kC = 0
	HF = m.G1
	if HF == 2 {
		goto kQ
	}
	bB = dV
	gA = gz
	kD = 16861814
	gB = dW
	qz = kC
	qA = kC
kR:
	HQ = m.G1
	if HQ == 2 {
		goto kS
	}
	qB = kC
kT:
	HX = m.G1
	if HX == 0 {
		goto kU
	}
	gC = qz
	al = qA
kV:
	HZ = m.G1
	if HZ == 0 {
		goto kW
	}
	kF = gA
	kG = gC
kX:
	H1 = m.G1
	qG = 0
	if base.B2i32(H1 == qG)|base.B2i32(qB == qG) != 0 {
		goto kY
	}
	kH = kG
kZ:
	H4 = m.G1
	if H4 == 0 {
		goto k0
	}
k1:
	kI = kH
aa:
	H7 = m.G1
	if H7 == 0 {
		goto k2
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Ih = m.G1
	if Ih == 1 {
		n = ax
		o = gz
		p = dV
		q = dW
		r = P
		s = aX
		t = bA
		u = aY
		v = 23
		goto b
	}
	kJ = qH
	goto c5
kQ:
	HG = m.G2
	HH = m.G2
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	*(*int32)(unsafe.Add(a, uint32(HG))) = HI - 24
	HJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(HJ)))
	HK = *(*int32)(unsafe.Add(a, uint32(cK)))
	HL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	HM = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	HN = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	HO = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	HP = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	bB = HK
	gA = HL
	kD = HM
	gB = HN
	qz = HP
	qA = HO
	goto kR
k3:
	H8 = m.G2
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)))
	*(*int32)(unsafe.Add(a, uint32(H9))) = 0
	Ia = m.G2
	Ib = m.G2
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)))
	*(*int32)(unsafe.Add(a, uint32(Ia))) = Ic + 4
	Id = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(Id)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = bB
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = kF
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(cL)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(cL)+20)) = kG
	Ie = m.G2
	If = m.G2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = Ig + 24
	qH = 0
	goto ab
kS:
	HR = m.G2
	HS = m.G2
	HT = *(*int32)(unsafe.Add(a, uint32(HS)))
	*(*int32)(unsafe.Add(a, uint32(HR))) = HT - 4
	HU = m.G2
	HV = *(*int32)(unsafe.Add(a, uint32(HU)))
	HW = *(*int32)(unsafe.Add(a, uint32(HV)))
	qB = HW
	goto kT
kU:
	HY = m.G0
	qC = HY - 32
	m.G0 = qC
	gC = base.B2i32(bB == 0)
	al = qC
	goto kV
kW:
	if gC == 0 {
		goto k4
	}
	qE = gC
k5:
	*(*int32)(unsafe.Add(a, uint32(al))) = gB
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bB
	H0 = 520
	*(*uint16)(unsafe.Add(a, uint32(al)+12)) = uint16(H0)
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 2337
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = qF
	if bB != 0 {
		goto k6
	}
	kE = qF
k7:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = kE
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = kE
	kF = al + 4
	kG = qE
	goto kX
k4:
	qD = -1
	if gA <= 0 {
		kI = qD
		goto aa
	}
	qE = qD
	goto k5
k6:
	kE = gA - 1
	goto k7
kY:
	m.StepsLeft = b - 1
	H2 = Fn3926(m, kF, kD, gB)
	a = m.M
	b = m.StepsLeft
	H3 = m.G1
	if H3 == 1 {
		goto k3
	}
	kH = H2
	goto kZ
k0:
	if bB == 0 {
		kI = kH
		goto aa
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	H6 = 0
	*(*uint8)(unsafe.Add(a, uint32(H5))) = uint8(H6)
	goto k1
k2:
	m.G0 = al + 32
	qH = kI
	goto ab
c7:
	Ik = *(*int32)(unsafe.Add(a, uint32(kL+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = Ik
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = kM
	gD = kK - P
	dX = ax + P
	dY = c + 272
	goto c8
c9:
	kN = 0
	Im = m.G1
	if Im == 2 {
		goto k8
	}
	bC = dX
	gE = gD
	kO = 16814389
	gF = dY
	qI = kN
	qJ = kN
k9:
	Ix = m.G1
	if Ix == 2 {
		goto la
	}
	qK = kN
lb:
	IE = m.G1
	if IE == 0 {
		goto lc
	}
	gG = qI
	am = qJ
ld:
	IG = m.G1
	if IG == 0 {
		goto le
	}
	kQ = gE
	kR = gG
lf:
	II = m.G1
	qP = 0
	if base.B2i32(II == qP)|base.B2i32(qK == qP) != 0 {
		goto lg
	}
	kS = kR
lh:
	IL = m.G1
	if IL == 0 {
		goto li
	}
lj:
	kT = kS
ac:
	IO = m.G1
	if IO == 0 {
		goto lk
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	IY = m.G1
	if IY == 1 {
		n = ax
		o = gD
		p = dX
		q = dY
		r = P
		s = aX
		t = bA
		u = aY
		v = 24
		goto b
	}
	kU = qQ
	goto da
k8:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 24
	Iq = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Ir = *(*int32)(unsafe.Add(a, uint32(cM)))
	Is = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	It = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	Iu = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	Iv = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	Iw = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	bC = Ir
	gE = Is
	kO = It
	gF = Iu
	qI = Iw
	qJ = Iv
	goto k9
ll:
	IP = m.G2
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)))
	*(*int32)(unsafe.Add(a, uint32(IQ))) = 0
	IR = m.G2
	IS = m.G2
	IT = *(*int32)(unsafe.Add(a, uint32(IS)))
	*(*int32)(unsafe.Add(a, uint32(IR))) = IT + 4
	IU = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(IU)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bC
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = kQ
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = kO
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(cN)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(cN)+20)) = kR
	IV = m.G2
	IW = m.G2
	IX = *(*int32)(unsafe.Add(a, uint32(IW)))
	*(*int32)(unsafe.Add(a, uint32(IV))) = IX + 24
	qQ = 0
	goto ad
la:
	Iy = m.G2
	Iz = m.G2
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)))
	*(*int32)(unsafe.Add(a, uint32(Iy))) = IA - 4
	IB = m.G2
	IC = *(*int32)(unsafe.Add(a, uint32(IB)))
	ID = *(*int32)(unsafe.Add(a, uint32(IC)))
	qK = ID
	goto lb
lc:
	IF = m.G0
	qL = IF - 32
	m.G0 = qL
	gG = base.B2i32(bC == 0)
	am = qL
	goto ld
le:
	if gG == 0 {
		goto lm
	}
	qN = gG
ln:
	*(*int32)(unsafe.Add(a, uint32(am))) = gF
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bC
	IH = 520
	*(*uint16)(unsafe.Add(a, uint32(am)+12)) = uint16(IH)
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 2337
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(am)+28)) = qO
	if bC != 0 {
		goto lo
	}
	kP = qO
lp:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = kP
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kP
	kQ = am + 4
	kR = qN
	goto lf
lm:
	qM = -1
	if gE <= 0 {
		kT = qM
		goto ac
	}
	qN = qM
	goto ln
lo:
	kP = gE - 1
	goto lp
lg:
	m.StepsLeft = b - 1
	IJ = Fn3926(m, kQ, kO, gF)
	a = m.M
	b = m.StepsLeft
	IK = m.G1
	if IK == 1 {
		goto ll
	}
	kS = IJ
	goto lh
li:
	if bC == 0 {
		kT = kS
		goto ac
	}
	IM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	IN = 0
	*(*uint8)(unsafe.Add(a, uint32(IM))) = uint8(IN)
	goto lj
lk:
	m.G0 = am + 32
	qQ = kT
	goto ad
dc:
	m.StepsLeft = b - 1
	I1 = Fn1042(m, a9, 17120188)
	a = m.M
	b = m.StepsLeft
	if I1 != 0 {
		goto lq
	}
	qS = 0
lr:
	gH = base.B2i32(qS == 0)
	goto dd
lq:
	qS = 6
	goto lr
de:
	if gH != 0 {
		ba = aQ
		ay = a9
		d2 = gH
		N = aJ
		az = kV
		ao = aZ
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	I3 = base.B2i32(cO == 0)
	if cO == 0 {
		ba = aQ
		ay = a9
		d2 = cO
		N = aJ
		az = I3
		ao = aZ
		goto f
	}
	qT = *(*int32)(unsafe.Add(a, uint32(cO+12)))
	if qT != 0 {
		ba = aQ
		ay = a9
		d2 = cO
		N = aJ
		az = qT
		ao = aZ
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cO+8)))
	gI = base.B2i32(a0 == 0)
	if a0 == 0 {
		ba = aQ
		ay = a9
		d2 = a0
		N = aJ
		az = gI
		ao = aZ
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	if dZ == 0 {
		d = I
		e = aQ
		f = dZ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(dZ+60)))
	if I4 == 0 {
		d = I
		e = aQ
		f = dZ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dZ+52)))
	if gJ == 0 {
		goto ae
	}
	if gJ&3 != 0 {
		goto ae
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if I5&31 == 30 {
		d = I
		e = aQ
		f = gJ
		g = a0
		h = aJ
		i = gI
		j = aZ
		k = S
		goto a
	}
ae:
	I6 = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(I6+52)))
	qU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cP == 0 {
		goto af
	}
	if cP&3 != 0 {
		goto af
	}
	if qU&31 == 5 {
		kW = cP
		goto ls
	}
af:
	if qU&8192 != 0 {
		goto lt
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(cP+16)))
	qV = I7
lu:
	I8 = *(*int32)(unsafe.Add(a, uint32(qV)))
	kW = I8
ls:
	qW = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	qX = *(*int32)(unsafe.Add(a, uint32(qW+60)))
	qY = qX + 12
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+1)))
	if I9&32 != 0 {
		goto lv
	}
	kX = qY
lw:
	qZ = *(*int32)(unsafe.Add(a, uint32(qW - -64)))
	q0 = kW + 12
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+1)))
	if Jb&32 != 0 {
		goto lx
	}
	kY = q0
ly:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = qZ
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = kY
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = kX
	gK = aQ - aJ
	d0 = c + 336
	gL = kX
	gM = kY
	d1 = I + aJ
	gN = qZ
	goto df
lt:
	qV = cP + 8
	goto lu
lv:
	Ja = *(*int32)(unsafe.Add(a, uint32(qY)))
	kX = Ja
	goto lw
lx:
	Jc = *(*int32)(unsafe.Add(a, uint32(q0)))
	kY = Jc
	goto ly
dg:
	kZ = 0
	Je = m.G1
	if Je == 2 {
		goto lz
	}
	bD = d1
	gO = gK
	k0 = 16861799
	gP = d0
	q1 = kZ
	q2 = kZ
lA:
	Jp = m.G1
	if Jp == 2 {
		goto lB
	}
	q3 = kZ
lC:
	Jw = m.G1
	if Jw == 0 {
		goto lD
	}
	gQ = q1
	an = q2
lE:
	Jy = m.G1
	if Jy == 0 {
		goto lF
	}
	k2 = gO
	k3 = gQ
lG:
	JA = m.G1
	q8 = 0
	if base.B2i32(JA == q8)|base.B2i32(q3 == q8) != 0 {
		goto lH
	}
	k4 = k3
lI:
	JD = m.G1
	if JD == 0 {
		goto lJ
	}
lK:
	k5 = k4
ag:
	JG = m.G1
	if JG == 0 {
		goto lL
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	JQ = m.G1
	if JQ == 1 {
		n = I
		o = gK
		p = d0
		q = gL
		r = gM
		s = d1
		t = gN
		u = S
		v = 25
		goto b
	}
	k6 = q9
	goto dh
lz:
	Jf = m.G2
	Jg = m.G2
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)))
	*(*int32)(unsafe.Add(a, uint32(Jf))) = Jh - 24
	Ji = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(Ji)))
	Jj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Jk = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	Jm = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	Jn = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	Jo = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	bD = Jj
	gO = Jk
	k0 = Jl
	gP = Jm
	q1 = Jo
	q2 = Jn
	goto lA
lM:
	JH = m.G2
	JI = *(*int32)(unsafe.Add(a, uint32(JH)))
	*(*int32)(unsafe.Add(a, uint32(JI))) = 0
	JJ = m.G2
	JK = m.G2
	JL = *(*int32)(unsafe.Add(a, uint32(JK)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = JL + 4
	JM = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(JM)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bD
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = k2
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = k0
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = gP
	*(*int32)(unsafe.Add(a, uint32(cR)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(cR)+20)) = k3
	JN = m.G2
	JO = m.G2
	JP = *(*int32)(unsafe.Add(a, uint32(JO)))
	*(*int32)(unsafe.Add(a, uint32(JN))) = JP + 24
	q9 = 0
	goto ah
lB:
	Jq = m.G2
	Jr = m.G2
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)))
	*(*int32)(unsafe.Add(a, uint32(Jq))) = Js - 4
	Jt = m.G2
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)))
	q3 = Jv
	goto lC
lD:
	Jx = m.G0
	q4 = Jx - 32
	m.G0 = q4
	gQ = base.B2i32(bD == 0)
	an = q4
	goto lE
lF:
	if gQ == 0 {
		goto lN
	}
	q6 = gQ
lO:
	*(*int32)(unsafe.Add(a, uint32(an))) = gP
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bD
	Jz = 520
	*(*uint16)(unsafe.Add(a, uint32(an)+12)) = uint16(Jz)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = 2337
	q7 = 0
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = q7
	if bD != 0 {
		goto lP
	}
	k1 = q7
lQ:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = k1
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = k1
	k2 = an + 4
	k3 = q6
	goto lG
lN:
	q5 = -1
	if gO <= 0 {
		k5 = q5
		goto ag
	}
	q6 = q5
	goto lO
lP:
	k1 = gO - 1
	goto lQ
lH:
	m.StepsLeft = b - 1
	JB = Fn3926(m, k2, k0, gP)
	a = m.M
	b = m.StepsLeft
	JC = m.G1
	if JC == 1 {
		goto lM
	}
	k4 = JB
	goto lI
lJ:
	if bD == 0 {
		k5 = k4
		goto ag
	}
	JE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	JF = 0
	*(*uint8)(unsafe.Add(a, uint32(JE))) = uint8(JF)
	goto lK
lL:
	m.G0 = an + 32
	q9 = k5
	goto ah
di:
	if ay == 0 {
		goto e
	}
	if ay&3 != 0 {
		goto e
	}
	JT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if JT&31 != 12 {
		goto e
	}
	JU = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if 2 < uint32(JU-1) {
		goto e
	}
	ra = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if ra == 0 {
		goto e
	}
	k7 = ra
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k7 == 17120776 {
		goto lS
	}
	rb = *(*int32)(unsafe.Add(a, uint32(k7+24)))
	if rb != 0 {
		k7 = rb
		goto lR
	}
e:
	rc = 0
lT:
	d3 = base.B2i32(rc == 0)
	goto dj
lS:
	rc = 1
	goto lT
dk:
	if d3 != 0 {
		d6 = ba
		gV = ay
		gW = d3
		goto do
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	if k8 == 0 {
		d = I
		e = ba
		f = k8
		g = d3
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	JW = *(*int32)(unsafe.Add(a, uint32(k8+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = JW
	gR = ba - N
	d4 = I + N
	d5 = c + 304
	goto dl
dm:
	k9 = 0
	JY = m.G1
	if JY == 2 {
		goto lU
	}
	bE = d4
	gS = gR
	la = 16861809
	gT = d5
	rd = k9
	re = k9
lV:
	J9 = m.G1
	if J9 == 2 {
		goto lW
	}
	rf = k9
lX:
	Kg = m.G1
	if Kg == 0 {
		goto lY
	}
	gU = rd
	ap = re
lZ:
	Ki = m.G1
	if Ki == 0 {
		goto l0
	}
	lc = gS
	ld = gU
l1:
	Kk = m.G1
	rk = 0
	if base.B2i32(Kk == rk)|base.B2i32(rf == rk) != 0 {
		goto l2
	}
	le = ld
l3:
	Kn = m.G1
	if Kn == 0 {
		goto l4
	}
l5:
	lf = le
ai:
	Kq = m.G1
	if Kq == 0 {
		goto l6
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	KA = m.G1
	if KA == 1 {
		n = I
		o = gR
		p = d4
		q = d5
		r = N
		s = az
		t = ao
		u = S
		v = 26
		goto b
	}
	lg = rl
	goto dn
lU:
	JZ = m.G2
	J0 = m.G2
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)))
	*(*int32)(unsafe.Add(a, uint32(JZ))) = J1 - 24
	J2 = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(J2)))
	J3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	J4 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	J5 = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	J6 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	J7 = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	J8 = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	bE = J3
	gS = J4
	la = J5
	gT = J6
	rd = J8
	re = J7
	goto lV
l7:
	Kr = m.G2
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)))
	*(*int32)(unsafe.Add(a, uint32(Ks))) = 0
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv + 4
	Kw = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(Kw)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = bE
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = lc
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = la
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = ld
	Kx = m.G2
	Ky = m.G2
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)))
	*(*int32)(unsafe.Add(a, uint32(Kx))) = Kz + 24
	rl = 0
	goto aj
lW:
	Ka = m.G2
	Kb = m.G2
	Kc = *(*int32)(unsafe.Add(a, uint32(Kb)))
	*(*int32)(unsafe.Add(a, uint32(Ka))) = Kc - 4
	Kd = m.G2
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)))
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)))
	rf = Kf
	goto lX
lY:
	Kh = m.G0
	rg = Kh - 32
	m.G0 = rg
	gU = base.B2i32(bE == 0)
	ap = rg
	goto lZ
l0:
	if gU == 0 {
		goto l8
	}
	ri = gU
l9:
	*(*int32)(unsafe.Add(a, uint32(ap))) = gT
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bE
	Kj = 520
	*(*uint16)(unsafe.Add(a, uint32(ap)+12)) = uint16(Kj)
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = 2337
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = rj
	if bE != 0 {
		goto ma
	}
	lb = rj
mb:
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = lb
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = lb
	lc = ap + 4
	ld = ri
	goto l1
l8:
	rh = -1
	if gS <= 0 {
		lf = rh
		goto ai
	}
	ri = rh
	goto l9
ma:
	lb = gS - 1
	goto mb
l2:
	m.StepsLeft = b - 1
	Kl = Fn3926(m, lc, la, gT)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		goto l7
	}
	le = Kl
	goto l3
l4:
	if bE == 0 {
		lf = le
		goto ai
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Kp = 0
	*(*uint8)(unsafe.Add(a, uint32(Ko))) = uint8(Kp)
	goto l5
l6:
	m.G0 = ap + 32
	rl = lf
	goto aj
dp:
	KD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 2 < uint32(KD-1) {
		d = I
		e = d6
		f = gV
		g = gW
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	KE = *(*int32)(unsafe.Add(a, uint32(gV+8)))
	lh = *(*int32)(unsafe.Add(a, uint32(KE)))
	if lh == 0 {
		d = I
		e = d6
		f = lh
		g = gW
		h = N
		i = az
		j = ao
		k = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = lh
	gX = d6 - N
	d7 = I + N
	d8 = c + 320
	goto dq
dr:
	li = 0
	KG = m.G1
	if KG == 2 {
		goto mc
	}
	bF = d7
	gY = gX
	lj = 16804314
	gZ = d8
	rm = li
	rn = li
md:
	KR = m.G1
	if KR == 2 {
		goto me
	}
	ro = li
mf:
	KY = m.G1
	if KY == 0 {
		goto mg
	}
	g0 = rm
	aq = rn
mh:
	K0 = m.G1
	if K0 == 0 {
		goto mi
	}
	ll = gY
	lm = g0
mj:
	K2 = m.G1
	rt = 0
	if base.B2i32(K2 == rt)|base.B2i32(ro == rt) != 0 {
		goto mk
	}
	ln = lm
ml:
	K5 = m.G1
	if K5 == 0 {
		goto mm
	}
mn:
	lo = ln
ak:
	K8 = m.G1
	if K8 == 0 {
		goto mo
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Li = m.G1
	if Li == 1 {
		n = I
		o = gX
		p = d7
		q = d8
		r = N
		s = az
		t = ao
		u = S
		v = 27
		goto b
	}
	lp = ru
	goto ds
mc:
	KH = m.G2
	KI = m.G2
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	*(*int32)(unsafe.Add(a, uint32(KH))) = KJ - 24
	KK = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(KK)))
	KL = *(*int32)(unsafe.Add(a, uint32(cU)))
	KM = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	KN = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	KO = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	KP = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	KQ = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	bF = KL
	gY = KM
	lj = KN
	gZ = KO
	rm = KQ
	rn = KP
	goto md
mp:
	K9 = m.G2
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*int32)(unsafe.Add(a, uint32(La))) = 0
	Lb = m.G2
	Lc = m.G2
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)))
	*(*int32)(unsafe.Add(a, uint32(Lb))) = Ld + 4
	Le = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(Le)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bF
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = ll
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = lj
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = lm
	Lf = m.G2
	Lg = m.G2
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)))
	*(*int32)(unsafe.Add(a, uint32(Lf))) = Lh + 24
	ru = 0
	goto al
me:
	KS = m.G2
	KT = m.G2
	KU = *(*int32)(unsafe.Add(a, uint32(KT)))
	*(*int32)(unsafe.Add(a, uint32(KS))) = KU - 4
	KV = m.G2
	KW = *(*int32)(unsafe.Add(a, uint32(KV)))
	KX = *(*int32)(unsafe.Add(a, uint32(KW)))
	ro = KX
	goto mf
mg:
	KZ = m.G0
	rp = KZ - 32
	m.G0 = rp
	g0 = base.B2i32(bF == 0)
	aq = rp
	goto mh
mi:
	if g0 == 0 {
		goto mq
	}
	rr = g0
mr:
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bF
	K1 = 520
	*(*uint16)(unsafe.Add(a, uint32(aq)+12)) = uint16(K1)
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = 2337
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = rs
	if bF != 0 {
		goto ms
	}
	lk = rs
mt:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = lk
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = lk
	ll = aq + 4
	lm = rr
	goto mj
mq:
	rq = -1
	if gY <= 0 {
		lo = rq
		goto ak
	}
	rr = rq
	goto mr
ms:
	lk = gY - 1
	goto mt
mk:
	m.StepsLeft = b - 1
	K3 = Fn3926(m, ll, lj, gZ)
	a = m.M
	b = m.StepsLeft
	K4 = m.G1
	if K4 == 1 {
		goto mp
	}
	ln = K3
	goto ml
mm:
	if bF == 0 {
		lo = ln
		goto ak
	}
	K6 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	K7 = 0
	*(*uint8)(unsafe.Add(a, uint32(K6))) = uint8(K7)
	goto mn
mo:
	m.G0 = aq + 32
	ru = lo
	goto al
du:
	g1 = lq
	goto dv
dw:
	Lm = m.G1
	if Lm == 2 {
		goto mu
	}
	g2 = g1
mv:
	Lt = m.G1
	if Lt == 2 {
		goto mw
	}
	rv = aM
mx:
	LA = m.G1
	rw = 0
	LB = m.G1
	if LB != 0 {
		goto my
	}
	rx = base.B2i32(uint32(g2) < 14)
mz:
	if base.B2i32(LA == rw)&rx == 0 {
		goto mA
	}
mB:
	LF = m.G1
	if LF == 0 {
		goto mC
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	LR = m.G1
	if LR == 1 {
		n = x
		o = z
		p = C
		q = g1
		r = bG
		s = lr
		t = aR
		u = ls
		v = 28
		goto b
	}
	lt = rB
	goto dx
mu:
	Ln = m.G2
	Lo = m.G2
	Lp = *(*int32)(unsafe.Add(a, uint32(Lo)))
	*(*int32)(unsafe.Add(a, uint32(Ln))) = Lp - 4
	Lq = m.G2
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	g2 = Ls
	goto mv
mD:
	LH = m.G2
	LI = *(*int32)(unsafe.Add(a, uint32(LH)))
	*(*int32)(unsafe.Add(a, uint32(LI))) = rz
	LJ = m.G2
	LK = m.G2
	LL = *(*int32)(unsafe.Add(a, uint32(LK)))
	rA = 4
	*(*int32)(unsafe.Add(a, uint32(LJ))) = LL + rA
	LM = m.G2
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LN))) = g2
	LO = m.G2
	LP = m.G2
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)))
	*(*int32)(unsafe.Add(a, uint32(LO))) = LQ + rA
	rB = 0
	goto am
mw:
	Lu = m.G2
	Lv = m.G2
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)))
	*(*int32)(unsafe.Add(a, uint32(Lu))) = Lw - 4
	Lx = m.G2
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)))
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)))
	rv = Lz
	goto mx
my:
	rx = rw
	goto mz
mA:
	LC = m.G1
	ry = 0
	if base.B2i32(LC == ry)|base.B2i32(rv == ry) != 0 {
		goto mE
	}
mF:
	LE = m.G1
	if LE == 0 {
		goto mG
	}
	goto mB
mE:
	rz = 0
	m.StepsLeft = b - 1
	Fn1035(m, 16846216, rz)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		goto mD
	}
	goto mF
mG:
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	LG = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[27])))
	rB = LG
	goto am
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = lt
	g3 = x + bG
	aS = z - bG
	aT = c + 480
	goto dz
dA:
	lu = 0
	LU = m.G1
	if LU == 2 {
		goto mH
	}
	bH = g3
	g4 = aS
	lv = 16915788
	g5 = aT
	rC = lu
	rD = lu
mI:
	Mb = m.G1
	if Mb == 2 {
		goto mJ
	}
	rE = lu
mK:
	Mi = m.G1
	if Mi == 0 {
		goto mL
	}
	g6 = rC
	ar = rD
mM:
	Mk = m.G1
	if Mk == 0 {
		goto mN
	}
	lx = g4
	ly = g6
mO:
	Mm = m.G1
	rJ = 0
	if base.B2i32(Mm == rJ)|base.B2i32(rE == rJ) != 0 {
		goto mP
	}
	lz = ly
mQ:
	Mp = m.G1
	if Mp == 0 {
		goto mR
	}
mS:
	lA = lz
an:
	Ms = m.G1
	if Ms == 0 {
		goto mT
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	MC = m.G1
	if MC == 1 {
		n = x
		o = z
		p = C
		q = g3
		r = bG
		s = aS
		t = aR
		u = aT
		v = 29
		goto b
	}
	g7 = rK
	goto dB
mH:
	LV = m.G2
	LW = m.G2
	LX = *(*int32)(unsafe.Add(a, uint32(LW)))
	*(*int32)(unsafe.Add(a, uint32(LV))) = LX - 24
	LY = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(LY)))
	LZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	L0 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	L2 = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	L6 = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	L9 = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	Ma = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	bH = LZ
	g4 = L0
	lv = L2
	g5 = L6
	rC = Ma
	rD = L9
	goto mI
mU:
	Mt = m.G2
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)))
	*(*int32)(unsafe.Add(a, uint32(Mu))) = 0
	Mv = m.G2
	Mw = m.G2
	Mx = *(*int32)(unsafe.Add(a, uint32(Mw)))
	*(*int32)(unsafe.Add(a, uint32(Mv))) = Mx + 4
	My = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(My)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = bH
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = lx
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = lv
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(cX)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = ly
	Mz = m.G2
	MA = m.G2
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	*(*int32)(unsafe.Add(a, uint32(Mz))) = MB + 24
	rK = 0
	goto ao
mJ:
	Mc = m.G2
	Md = m.G2
	Me = *(*int32)(unsafe.Add(a, uint32(Md)))
	*(*int32)(unsafe.Add(a, uint32(Mc))) = Me - 4
	Mf = m.G2
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)))
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	rE = Mh
	goto mK
mL:
	Mj = m.G0
	rF = Mj - 32
	m.G0 = rF
	g6 = base.B2i32(bH == 0)
	ar = rF
	goto mM
mN:
	if g6 == 0 {
		goto mV
	}
	rH = g6
mW:
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bH
	Ml = 520
	*(*uint16)(unsafe.Add(a, uint32(ar)+12)) = uint16(Ml)
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = 2337
	rI = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = rI
	if bH != 0 {
		goto mX
	}
	lw = rI
mY:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = lw
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = lw
	lx = ar + 4
	ly = rH
	goto mO
mV:
	rG = -1
	if g4 <= 0 {
		lA = rG
		goto an
	}
	rH = rG
	goto mW
mX:
	lw = g4 - 1
	goto mY
mP:
	m.StepsLeft = b - 1
	Mn = Fn3926(m, lx, lv, g5)
	a = m.M
	b = m.StepsLeft
	Mo = m.G1
	if Mo == 1 {
		goto mU
	}
	lz = Mn
	goto mQ
mR:
	if bH == 0 {
		lA = lz
		goto an
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	Mr = 0
	*(*uint8)(unsafe.Add(a, uint32(Mq))) = uint8(Mr)
	goto mS
mT:
	m.G0 = ar + 32
	rK = lA
	goto ao
dC:
	lB = g7 + bG
	if uint32(z) <= uint32(lB) {
		d = x
		e = z
		f = C
		g = g7
		h = lB
		i = aS
		j = aR
		k = aT
		goto a
	}
	ME = *(*int32)(unsafe.Add(a, uint32(C)))
	bI = int32(uint32(ME)>>12)&15 - 6
	aA = lB
	goto dD
dE:
	switch bI {
	case 0:
	case 1:
		bc = C
		se = bI
		bK = aA
		ed = aS
		ee = aR
		bL = aT
		goto dR
	default:
		d = x
		e = z
		f = C
		g = bI
		h = aA
		i = aS
		j = aR
		k = aT
		goto a
	case 5:
		hq = z
		c6 = C
		sy = bI
		bN = aA
		ei = aS
		lY = aR
		ej = aT
		goto dW
	case 6:
		md = z
		c9 = C
		sU = bI
		hz = aA
		me = aS
		en = aR
		mf = aT
		goto d5
	}
	MG = *(*int32)(unsafe.Add(a, uint32(C+12)))
	g8 = MG
	goto dF
dG:
	rL = 0
	MI = m.G1
	if MI == 2 {
		goto mZ
	}
	d9 = g8
	rN = rL
m0:
	MP = m.G1
	if MP == 2 {
		goto m1
	}
	rO = rL
m2:
	MW = m.G1
	if MW == 0 {
		goto m3
	}
	g9 = d9
	lC = rN
m4:
	MX = m.G1
	rQ = 0
	if base.B2i32(MX == rQ)|base.B2i32(rO == rQ) != 0 {
		goto m5
	}
	ha = g9
m6:
	M0 = m.G1
	if M0 == 0 {
		goto m7
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Nc = m.G1
	if Nc == 1 {
		n = x
		o = z
		p = C
		q = g8
		r = aA
		s = aS
		t = aR
		u = aT
		v = 30
		goto b
	}
	hb = rU
	goto dH
mZ:
	MJ = m.G2
	MK = m.G2
	ML = *(*int32)(unsafe.Add(a, uint32(MK)))
	*(*int32)(unsafe.Add(a, uint32(MJ))) = ML - 8
	MM = m.G2
	rM = *(*int32)(unsafe.Add(a, uint32(MM)))
	MN = *(*int32)(unsafe.Add(a, uint32(rM)))
	MO = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	d9 = MN
	rN = MO
	goto m0
m8:
	M3 = m.G2
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)))
	*(*int32)(unsafe.Add(a, uint32(M4))) = rR
	M5 = m.G2
	M6 = m.G2
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)))
	*(*int32)(unsafe.Add(a, uint32(M5))) = M7 + 4
	M8 = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(M8)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = g9
	*(*int32)(unsafe.Add(a, uint32(rT)+4)) = lC
	M9 = m.G2
	Na = m.G2
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)))
	*(*int32)(unsafe.Add(a, uint32(M9))) = Nb + 8
	rU = 0
	goto ap
m1:
	MQ = m.G2
	MR = m.G2
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	*(*int32)(unsafe.Add(a, uint32(MQ))) = MS - 4
	MT = m.G2
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	rO = MV
	goto m2
m3:
	if 170 < uint32(d9) {
		goto m9
	}
	rP = d9
na:
	g9 = rP
	lC = 0
	goto m4
m9:
	rP = int32(uint32(d9) >> 4)
	goto na
m5:
	rR = 0
	m.StepsLeft = b - 1
	MY = Fn4333(m, g9, rR)
	a = m.M
	b = m.StepsLeft
	MZ = m.G1
	if MZ == 1 {
		goto m8
	}
	ha = MY
	goto m6
m7:
	if ha == 0 {
		lD = lC
		goto aq
	}
	rS = ha + 12
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+1)))
	if M1&32 == 0 {
		lD = rS
		goto aq
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(rS)))
	lD = M2
aq:
	rU = lD
	goto ap
dI:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	rV = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if rV == 0 {
		goto nb
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(rV))))
	lF = lE & 15
	if 12 <= uint32(lF) {
		to = x
		tp = z
		tq = C
		tr = ea
		ts = aA
		tt = lE
		tu = hb
		mo = lF
		goto em
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(lF<<2)+uint32(_consts[28])))
	rW = Ne
	rX = int32(uint32(lE)>>6) & 1
nc:
	Nf = *(*int32)(unsafe.Add(a, uint32(C+16)))
	Ng = *(*int32)(unsafe.Add(a, uint32(C+4)))
	*(*int32)(unsafe.Add(a, uint32(c+384))) = Ng
	*(*int32)(unsafe.Add(a, uint32(c+380))) = Nf
	*(*int32)(unsafe.Add(a, uint32(c+376))) = rX
	*(*int32)(unsafe.Add(a, uint32(c+372))) = rW
	if ea&2097152 != 0 {
		goto nd
	}
	lG = 16938476
ne:
	*(*int32)(unsafe.Add(a, uint32(c+368))) = lG
	if ea&1048576 != 0 {
		goto nf
	}
	rY = 16938476
ng:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = rY
	if ea&524288 != 0 {
		goto nh
	}
	rZ = 16938476
ni:
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = rZ
	r0 = int32(uint32(ea)>>16) & 3
	if r0 == 2 {
		goto nj
	}
	r1 = 16815210
nk:
	if r0 == 1 {
		goto nl
	}
	r2 = r1
nm:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = r2
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = hb
	hc = x + aA
	aK = c + 352
	bb = z - aA
	aU = lG
	goto dJ
nb:
	rW = 16874299
	rX = -1
	goto nc
nd:
	lG = 16780990
	goto ne
nf:
	rY = 16864053
	goto ng
nh:
	rZ = 16813713
	goto ni
nj:
	r1 = 16828244
	goto nk
nl:
	r2 = 16864871
	goto nm
dK:
	lH = 0
	Ni = m.G1
	if Ni == 2 {
		goto nn
	}
	bJ = hc
	hd = bb
	lI = 16814296
	he = aK
	r3 = lH
	r4 = lH
no:
	Nt = m.G1
	if Nt == 2 {
		goto np
	}
	r5 = lH
nq:
	NA = m.G1
	if NA == 0 {
		goto nr
	}
	hf = r3
	as = r4
ns:
	NC = m.G1
	if NC == 0 {
		goto nt
	}
	lK = hd
	lL = hf
nu:
	NE = m.G1
	sa = 0
	if base.B2i32(NE == sa)|base.B2i32(r5 == sa) != 0 {
		goto nv
	}
	lM = lL
nw:
	NH = m.G1
	if NH == 0 {
		goto nx
	}
ny:
	lN = lM
ar:
	NK = m.G1
	if NK == 0 {
		goto nz
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	NU = m.G1
	if NU == 1 {
		n = x
		o = z
		p = C
		q = hc
		r = aA
		s = aK
		t = bb
		u = aU
		v = 31
		goto b
	}
	hg = sb
	goto dL
nn:
	Nj = m.G2
	Nk = m.G2
	Nl = *(*int32)(unsafe.Add(a, uint32(Nk)))
	*(*int32)(unsafe.Add(a, uint32(Nj))) = Nl - 24
	Nm = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(Nm)))
	Nn = *(*int32)(unsafe.Add(a, uint32(cY)))
	No = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	Np = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	Nq = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	Nr = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	Ns = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	bJ = Nn
	hd = No
	lI = Np
	he = Nq
	r3 = Ns
	r4 = Nr
	goto no
nA:
	NL = m.G2
	NM = *(*int32)(unsafe.Add(a, uint32(NL)))
	*(*int32)(unsafe.Add(a, uint32(NM))) = 0
	NN = m.G2
	NO = m.G2
	NP = *(*int32)(unsafe.Add(a, uint32(NO)))
	*(*int32)(unsafe.Add(a, uint32(NN))) = NP + 4
	NQ = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(NQ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bJ
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = lK
	*(*int32)(unsafe.Add(a, uint32(cZ)+8)) = lI
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = lL
	NR = m.G2
	NS = m.G2
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	*(*int32)(unsafe.Add(a, uint32(NR))) = NT + 24
	sb = 0
	goto as
np:
	Nu = m.G2
	Nv = m.G2
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)))
	*(*int32)(unsafe.Add(a, uint32(Nu))) = Nw - 4
	Nx = m.G2
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)))
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	r5 = Nz
	goto nq
nr:
	NB = m.G0
	r6 = NB - 32
	m.G0 = r6
	hf = base.B2i32(bJ == 0)
	as = r6
	goto ns
nt:
	if hf == 0 {
		goto nB
	}
	r8 = hf
nC:
	*(*int32)(unsafe.Add(a, uint32(as))) = he
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bJ
	ND = 520
	*(*uint16)(unsafe.Add(a, uint32(as)+12)) = uint16(ND)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = 2337
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = r9
	if bJ != 0 {
		goto nD
	}
	lJ = r9
nE:
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = lJ
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = lJ
	lK = as + 4
	lL = r8
	goto nu
nB:
	r7 = -1
	if hd <= 0 {
		lN = r7
		goto ar
	}
	r8 = r7
	goto nC
nD:
	lJ = hd - 1
	goto nE
nv:
	m.StepsLeft = b - 1
	NF = Fn3926(m, lK, lI, he)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == 1 {
		goto nA
	}
	lM = NF
	goto nw
nx:
	if bJ == 0 {
		lN = lM
		goto ar
	}
	NI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	NJ = 0
	*(*uint8)(unsafe.Add(a, uint32(NI))) = uint8(NJ)
	goto ny
nz:
	m.G0 = as + 32
	sb = lN
	goto as
dM:
	a1 = hg + aA
	if uint32(z) <= uint32(a1) {
		d = x
		e = z
		f = C
		g = hg
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if eb == 0 {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	if uint32(z) <= uint32(a1+7) {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if NW&15 != 0 {
		d = x
		e = z
		f = C
		g = eb
		h = a1
		i = aK
		j = bb
		k = aU
		goto a
	}
	sc = x + a1
	*(*int64)(unsafe.Add(a, uint32(sc))) = 16450229191125024
	sd = 8
	NX = *(*int32)(unsafe.Add(a, uint32(C+sd)))
	NY = *(*int32)(unsafe.Add(a, uint32(NX+sd)))
	hh = NY
	c0 = sc
	c1 = a1
	c2 = z - a1
	goto dN
dO:
	m.StepsLeft = b - 1
	N0 = Fn1541(m, c0, c2, hh)
	a = m.M
	b = m.StepsLeft
	N1 = m.G1
	if N1 == 1 {
		n = x
		o = z
		p = hh
		q = c0
		r = c1
		s = aK
		t = c2
		u = aU
		v = 32
		goto b
	}
	ec = N0
	goto dP
dQ:
	if uint32(z-1) <= uint32(c1) {
		d = x
		e = z
		f = ec
		g = c0
		h = c1
		i = aK
		j = c2
		k = aU
		goto a
	}
	N3 = 41
	*(*uint16)(unsafe.Add(a, uint32(ec))) = uint16(N3)
	d = x
	e = z
	f = ec
	g = c0
	h = c1
	i = aK
	j = c2
	k = aU
	goto a
dS:
	ef = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if ef == 0 {
		d = x
		e = z
		f = bc
		g = ef
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(ef+60)))
	if N5 == 0 {
		d = x
		e = z
		f = bc
		g = ef
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ef+52)))
	if hi == 0 {
		goto at
	}
	if hi&3 != 0 {
		goto at
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if N6&31 == 30 {
		d = x
		e = z
		f = bc
		g = hi
		h = bK
		i = ed
		j = ee
		k = bL
		goto a
	}
at:
	N7 = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(N7+52)))
	sf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c3 == 0 {
		goto au
	}
	if c3&3 != 0 {
		goto au
	}
	if sf&31 == 5 {
		lO = c3
		goto nF
	}
au:
	if sf&8192 != 0 {
		goto nG
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(c3+16)))
	sg = N8
nH:
	N9 = *(*int32)(unsafe.Add(a, uint32(sg)))
	lO = N9
nF:
	sh = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	si = *(*int32)(unsafe.Add(a, uint32(sh+60)))
	sj = si + 12
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(si)+1)))
	if Oa&32 != 0 {
		goto nI
	}
	sk = sj
nJ:
	sl = *(*int32)(unsafe.Add(a, uint32(sh - -64)))
	sm = lO + 12
	Oc = int32(*(*uint8)(unsafe.Add(a, uint32(lO)+1)))
	sn = 0
	so = base.B2i32(Oc&32 == sn)
	if so == sn {
		goto nK
	}
	lP = sm
nL:
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = sl
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = lP
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = sk
	hj = z - bK
	eg = c + 416
	hk = so
	hl = lP
	eh = x + bK
	hm = sl
	goto dT
nG:
	sg = c3 + 8
	goto nH
nI:
	Ob = *(*int32)(unsafe.Add(a, uint32(sj)))
	sk = Ob
	goto nJ
nK:
	Od = *(*int32)(unsafe.Add(a, uint32(sm)))
	lP = Od
	goto nL
dU:
	lQ = 0
	Of = m.G1
	if Of == 2 {
		goto nM
	}
	bM = eh
	hn = hj
	lR = 16861799
	ho = eg
	sp = lQ
	sq = lQ
nN:
	Oq = m.G1
	if Oq == 2 {
		goto nO
	}
	sr = lQ
nP:
	Ox = m.G1
	if Ox == 0 {
		goto nQ
	}
	hp = sp
	at = sq
nR:
	Oz = m.G1
	if Oz == 0 {
		goto nS
	}
	lT = hn
	lU = hp
nT:
	OB = m.G1
	sw = 0
	if base.B2i32(OB == sw)|base.B2i32(sr == sw) != 0 {
		goto nU
	}
	lV = lU
nV:
	OE = m.G1
	if OE == 0 {
		goto nW
	}
nX:
	lW = lV
av:
	OH = m.G1
	if OH == 0 {
		goto nY
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	OR = m.G1
	if OR == 1 {
		n = x
		o = hj
		p = eg
		q = hk
		r = hl
		s = eh
		t = hm
		u = bL
		v = 33
		goto b
	}
	lX = sx
	goto dV
nM:
	Og = m.G2
	Oh = m.G2
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)))
	*(*int32)(unsafe.Add(a, uint32(Og))) = Oi - 24
	Oj = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(Oj)))
	Ok = *(*int32)(unsafe.Add(a, uint32(c4)))
	Ol = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	Om = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	On = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	Oo = *(*int32)(unsafe.Add(a, uint32(c4)+16))
	Op = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	bM = Ok
	hn = Ol
	lR = Om
	ho = On
	sp = Op
	sq = Oo
	goto nN
nZ:
	OI = m.G2
	OJ = *(*int32)(unsafe.Add(a, uint32(OI)))
	*(*int32)(unsafe.Add(a, uint32(OJ))) = 0
	OK = m.G2
	OL = m.G2
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	*(*int32)(unsafe.Add(a, uint32(OK))) = OM + 4
	ON = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(ON)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bM
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = lT
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(c5)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(c5)+20)) = lU
	OO = m.G2
	OP = m.G2
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)))
	*(*int32)(unsafe.Add(a, uint32(OO))) = OQ + 24
	sx = 0
	goto aw
nO:
	Or = m.G2
	Os = m.G2
	Ot = *(*int32)(unsafe.Add(a, uint32(Os)))
	*(*int32)(unsafe.Add(a, uint32(Or))) = Ot - 4
	Ou = m.G2
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)))
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	sr = Ow
	goto nP
nQ:
	Oy = m.G0
	ss = Oy - 32
	m.G0 = ss
	hp = base.B2i32(bM == 0)
	at = ss
	goto nR
nS:
	if hp == 0 {
		goto n0
	}
	su = hp
n1:
	*(*int32)(unsafe.Add(a, uint32(at))) = ho
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bM
	OA = 520
	*(*uint16)(unsafe.Add(a, uint32(at)+12)) = uint16(OA)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = 2337
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = sv
	if bM != 0 {
		goto n2
	}
	lS = sv
n3:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = lS
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = lS
	lT = at + 4
	lU = su
	goto nT
n0:
	st = -1
	if hn <= 0 {
		lW = st
		goto av
	}
	su = st
	goto n1
n2:
	lS = hn - 1
	goto n3
nU:
	m.StepsLeft = b - 1
	OC = Fn3926(m, lT, lR, ho)
	a = m.M
	b = m.StepsLeft
	OD = m.G1
	if OD == 1 {
		goto nZ
	}
	lV = OC
	goto nV
nW:
	if bM == 0 {
		lW = lV
		goto av
	}
	OF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	OG = 0
	*(*uint8)(unsafe.Add(a, uint32(OF))) = uint8(OG)
	goto nX
nY:
	m.G0 = at + 32
	sx = lW
	goto aw
dX:
	OU = *(*int32)(unsafe.Add(a, uint32(c6+8)))
	hr = OU
	goto dY
dZ:
	sz = 0
	OW = m.G1
	if OW == 2 {
		goto n4
	}
	ek = hr
	sB = sz
n5:
	O3 = m.G1
	if O3 == 2 {
		goto n6
	}
	sC = sz
n7:
	Pa = m.G1
	if Pa == 0 {
		goto n8
	}
	hs = ek
	lZ = sB
n9:
	Pb = m.G1
	sE = 0
	if base.B2i32(Pb == sE)|base.B2i32(sC == sE) != 0 {
		goto oa
	}
	ht = hs
ob:
	Pe = m.G1
	if Pe == 0 {
		goto oc
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Pq = m.G1
	if Pq == 1 {
		n = x
		o = hq
		p = c6
		q = hr
		r = bN
		s = ei
		t = lY
		u = ej
		v = 34
		goto b
	}
	l4 = sI
	goto d0
n4:
	OX = m.G2
	OY = m.G2
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)))
	*(*int32)(unsafe.Add(a, uint32(OX))) = OZ - 8
	O0 = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(O0)))
	O1 = *(*int32)(unsafe.Add(a, uint32(sA)))
	O2 = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	ek = O1
	sB = O2
	goto n5
od:
	Ph = m.G2
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)))
	*(*int32)(unsafe.Add(a, uint32(Pi))) = sF
	Pj = m.G2
	Pk = m.G2
	Pl = *(*int32)(unsafe.Add(a, uint32(Pk)))
	*(*int32)(unsafe.Add(a, uint32(Pj))) = Pl + 4
	Pm = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(Pm)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = hs
	*(*int32)(unsafe.Add(a, uint32(sH)+4)) = lZ
	Pn = m.G2
	Po = m.G2
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	*(*int32)(unsafe.Add(a, uint32(Pn))) = Pp + 8
	sI = 0
	goto ax
n6:
	O4 = m.G2
	O5 = m.G2
	O6 = *(*int32)(unsafe.Add(a, uint32(O5)))
	*(*int32)(unsafe.Add(a, uint32(O4))) = O6 - 4
	O7 = m.G2
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = *(*int32)(unsafe.Add(a, uint32(O8)))
	sC = O9
	goto n7
n8:
	if 170 < uint32(ek) {
		goto oe
	}
	sD = ek
of:
	hs = sD
	lZ = 0
	goto n9
oe:
	sD = int32(uint32(ek) >> 4)
	goto of
oa:
	sF = 0
	m.StepsLeft = b - 1
	Pc = Fn4333(m, hs, sF)
	a = m.M
	b = m.StepsLeft
	Pd = m.G1
	if Pd == 1 {
		goto od
	}
	ht = Pc
	goto ob
oc:
	if ht == 0 {
		l3 = lZ
		goto ay
	}
	sG = ht + 12
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+1)))
	if Pf&32 == 0 {
		l3 = sG
		goto ay
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(sG)))
	l3 = Pg
ay:
	sI = l3
	goto ax
d1:
	sJ = *(*int32)(unsafe.Add(a, uint32(c6+4)))
	RL = *(*int64)(unsafe.Add(a, uint32(c6+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = RL
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = l4
	if sJ != 0 {
		goto og
	}
	sK = 16874299
oh:
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = sK
	hu = hq - bN
	el = x + bN
	em = c + 432
	hv = sJ
	goto d2
og:
	sK = 16845254
	goto oh
d3:
	l5 = 0
	Pt = m.G1
	if Pt == 2 {
		goto oi
	}
	bO = el
	hw = hu
	l6 = 16900152
	hx = em
	sL = l5
	sM = l5
oj:
	PE = m.G1
	if PE == 2 {
		goto ok
	}
	sN = l5
ol:
	PL = m.G1
	if PL == 0 {
		goto om
	}
	hy = sL
	au = sM
on:
	PN = m.G1
	if PN == 0 {
		goto oo
	}
	l8 = hw
	l9 = hy
op:
	PP = m.G1
	sS = 0
	if base.B2i32(PP == sS)|base.B2i32(sN == sS) != 0 {
		goto oq
	}
	ma = l9
or:
	PS = m.G1
	if PS == 0 {
		goto os
	}
ot:
	mb = ma
az:
	PV = m.G1
	if PV == 0 {
		goto ou
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	P5 = m.G1
	if P5 == 1 {
		n = x
		o = hu
		p = el
		q = em
		r = bN
		s = ei
		t = hv
		u = ej
		v = 35
		goto b
	}
	mc = sT
	goto d4
oi:
	Pu = m.G2
	Pv = m.G2
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)))
	*(*int32)(unsafe.Add(a, uint32(Pu))) = Pw - 24
	Px = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(Px)))
	Py = *(*int32)(unsafe.Add(a, uint32(c7)))
	Pz = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	PA = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	PB = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	PC = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	PD = *(*int32)(unsafe.Add(a, uint32(c7)+20))
	bO = Py
	hw = Pz
	l6 = PA
	hx = PB
	sL = PD
	sM = PC
	goto oj
ov:
	PW = m.G2
	PX = *(*int32)(unsafe.Add(a, uint32(PW)))
	*(*int32)(unsafe.Add(a, uint32(PX))) = 0
	PY = m.G2
	PZ = m.G2
	P0 = *(*int32)(unsafe.Add(a, uint32(PZ)))
	*(*int32)(unsafe.Add(a, uint32(PY))) = P0 + 4
	P1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(P1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = l8
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = hx
	*(*int32)(unsafe.Add(a, uint32(c8)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = l9
	P2 = m.G2
	P3 = m.G2
	P4 = *(*int32)(unsafe.Add(a, uint32(P3)))
	*(*int32)(unsafe.Add(a, uint32(P2))) = P4 + 24
	sT = 0
	goto aA
ok:
	PF = m.G2
	PG = m.G2
	PH = *(*int32)(unsafe.Add(a, uint32(PG)))
	*(*int32)(unsafe.Add(a, uint32(PF))) = PH - 4
	PI = m.G2
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)))
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)))
	sN = PK
	goto ol
om:
	PM = m.G0
	sO = PM - 32
	m.G0 = sO
	hy = base.B2i32(bO == 0)
	au = sO
	goto on
oo:
	if hy == 0 {
		goto ow
	}
	sQ = hy
ox:
	*(*int32)(unsafe.Add(a, uint32(au))) = hx
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bO
	PO = 520
	*(*uint16)(unsafe.Add(a, uint32(au)+12)) = uint16(PO)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 2337
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = sR
	if bO != 0 {
		goto oy
	}
	l7 = sR
oz:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = l7
	l8 = au + 4
	l9 = sQ
	goto op
ow:
	sP = -1
	if hw <= 0 {
		mb = sP
		goto az
	}
	sQ = sP
	goto ox
oy:
	l7 = hw - 1
	goto oz
oq:
	m.StepsLeft = b - 1
	PQ = Fn3926(m, l8, l6, hx)
	a = m.M
	b = m.StepsLeft
	PR = m.G1
	if PR == 1 {
		goto ov
	}
	ma = PQ
	goto or
os:
	if bO == 0 {
		mb = ma
		goto az
	}
	PT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	PU = 0
	*(*uint8)(unsafe.Add(a, uint32(PT))) = uint8(PU)
	goto ot
ou:
	m.G0 = au + 32
	sT = mb
	goto aA
d6:
	sV = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if sV == 0 {
		goto oA
	}
	sW = *(*int32)(unsafe.Add(a, uint32(sV+76)))
	if sW != 0 {
		goto oB
	}
	eo = 2
oC:
	mg = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	hA = base.B2i32(eo != 2)
	if hA == 0 {
		goto oD
	}
	sY = eo + 12
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+1)))
	s0 = base.B2i32(sZ&32 == 0)
	if sZ&32 == 0 {
		hB = sY
		hC = mg
		hD = s0
		hE = hA
		goto m
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(sY)))
	hB = Qa
	hC = mg
	hD = s0
	hE = hA
m:
	ep = md - hz
	hF = hB
	bd = hC
	eq = x + hz
	s1 = hD
	mh = hE
	goto d7
oA:
	P8 = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	hB = 16886555
	hC = P8
	hD = me
	hE = mf
	goto m
oB:
	eo = sW
	goto oC
oD:
	P9 = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if P9 != 0 {
		goto oE
	}
	sX = 16886555
oF:
	hB = sX
	hC = mg
	hD = eo
	hE = hA
	goto m
oE:
	sX = 16885955
	goto oF
d8:
	if bd != 0 {
		Qc = *(*int32)(unsafe.Add(a, uint32(bd+12)))
		hG = Qc
		goto d9
	}
	hJ = 16886555
	hK = 16938476
	goto eg
ea:
	s2 = 0
	Qe = m.G1
	if Qe == 2 {
		goto oG
	}
	er = hG
	s4 = s2
oH:
	Ql = m.G1
	if Ql == 2 {
		goto oI
	}
	s5 = s2
oJ:
	Qs = m.G1
	if Qs == 0 {
		goto oK
	}
	hH = er
	mi = s4
oL:
	Qt = m.G1
	s7 = 0
	if base.B2i32(Qt == s7)|base.B2i32(s5 == s7) != 0 {
		goto oM
	}
	hI = hH
oN:
	Qw = m.G1
	if Qw == 0 {
		goto oO
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	QI = m.G1
	if QI == 1 {
		n = x
		o = ep
		p = hF
		q = bd
		r = eq
		s = hG
		t = en
		u = mh
		v = 36
		goto b
	}
	tc = tb
	goto eb
oG:
	Qf = m.G2
	Qg = m.G2
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)))
	*(*int32)(unsafe.Add(a, uint32(Qf))) = Qh - 8
	Qi = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(Qi)))
	Qj = *(*int32)(unsafe.Add(a, uint32(s3)))
	Qk = *(*int32)(unsafe.Add(a, uint32(s3)+4))
	er = Qj
	s4 = Qk
	goto oH
oP:
	Qz = m.G2
	QA = *(*int32)(unsafe.Add(a, uint32(Qz)))
	*(*int32)(unsafe.Add(a, uint32(QA))) = s8
	QB = m.G2
	QC = m.G2
	QD = *(*int32)(unsafe.Add(a, uint32(QC)))
	*(*int32)(unsafe.Add(a, uint32(QB))) = QD + 4
	QE = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(QE)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = hH
	*(*int32)(unsafe.Add(a, uint32(ta)+4)) = mi
	QF = m.G2
	QG = m.G2
	QH = *(*int32)(unsafe.Add(a, uint32(QG)))
	*(*int32)(unsafe.Add(a, uint32(QF))) = QH + 8
	tb = 0
	goto aB
oI:
	Qm = m.G2
	Qn = m.G2
	Qo = *(*int32)(unsafe.Add(a, uint32(Qn)))
	*(*int32)(unsafe.Add(a, uint32(Qm))) = Qo - 4
	Qp = m.G2
	Qq = *(*int32)(unsafe.Add(a, uint32(Qp)))
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)))
	s5 = Qr
	goto oJ
oK:
	if 170 < uint32(er) {
		goto oQ
	}
	s6 = er
oR:
	hH = s6
	mi = 0
	goto oL
oQ:
	s6 = int32(uint32(er) >> 4)
	goto oR
oM:
	s8 = 0
	m.StepsLeft = b - 1
	Qu = Fn4333(m, hH, s8)
	a = m.M
	b = m.StepsLeft
	Qv = m.G1
	if Qv == 1 {
		goto oP
	}
	hI = Qu
	goto oN
oO:
	if hI == 0 {
		mj = mi
		goto aC
	}
	s9 = hI + 12
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(hI)+1)))
	if Qx&32 == 0 {
		mj = s9
		goto aC
	}
	Qy = *(*int32)(unsafe.Add(a, uint32(s9)))
	mj = Qy
aC:
	tb = mj
	goto aB
ec:
	te = hG
	goto ef
ed:
	td = 16867954
	goto ee
eh:
	QM = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(c+464))) = QM
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = hK
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = hJ
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = hF
	hL = c + 448
	goto ei
ej:
	mk = 0
	QO = m.G1
	if QO == 2 {
		goto oS
	}
	bP = eq
	hM = ep
	ml = 16814403
	hN = hL
	tf = mk
	tg = mk
oT:
	QZ = m.G1
	if QZ == 2 {
		goto oU
	}
	th = mk
oV:
	Q6 = m.G1
	if Q6 == 0 {
		goto oW
	}
	hO = tf
	av = tg
oX:
	Q8 = m.G1
	if Q8 == 0 {
		goto oY
	}
	mn = hM
	tl = hO
oZ:
	Ra = m.G1
	tm = 0
	if base.B2i32(Ra == tm)|base.B2i32(th == tm) != 0 {
		goto o0
	}
o1:
	Rd = m.G1
	if Rd == 0 {
		goto o2
	}
n:
	Rg = m.G1
	if Rg == 0 {
		goto o3
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Rq = m.G1
	if Rq == 1 {
		n = x
		o = ep
		p = hL
		q = bd
		r = eq
		s = hK
		t = en
		u = hJ
		v = 37
		goto b
	}
	goto ek
oS:
	QP = m.G2
	QQ = m.G2
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)))
	*(*int32)(unsafe.Add(a, uint32(QP))) = QR - 24
	QS = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(QS)))
	QT = *(*int32)(unsafe.Add(a, uint32(da)))
	QU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	QV = *(*int32)(unsafe.Add(a, uint32(da)+8))
	QW = *(*int32)(unsafe.Add(a, uint32(da)+12))
	QX = *(*int32)(unsafe.Add(a, uint32(da)+16))
	QY = *(*int32)(unsafe.Add(a, uint32(da)+20))
	bP = QT
	hM = QU
	ml = QV
	hN = QW
	tf = QY
	tg = QX
	goto oT
o4:
	Rh = m.G2
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)))
	*(*int32)(unsafe.Add(a, uint32(Ri))) = 0
	Rj = m.G2
	Rk = m.G2
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk)))
	*(*int32)(unsafe.Add(a, uint32(Rj))) = Rl + 4
	Rm = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(Rm)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bP
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(db)+8)) = ml
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = hN
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = tl
	Rn = m.G2
	Ro = m.G2
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)))
	*(*int32)(unsafe.Add(a, uint32(Rn))) = Rp + 24
	goto aD
oU:
	Q0 = m.G2
	Q1 = m.G2
	Q2 = *(*int32)(unsafe.Add(a, uint32(Q1)))
	*(*int32)(unsafe.Add(a, uint32(Q0))) = Q2 - 4
	Q3 = m.G2
	Q4 = *(*int32)(unsafe.Add(a, uint32(Q3)))
	Q5 = *(*int32)(unsafe.Add(a, uint32(Q4)))
	th = Q5
	goto oV
oW:
	Q7 = m.G0
	ti = Q7 - 32
	m.G0 = ti
	hO = base.B2i32(bP == 0)
	av = ti
	goto oX
oY:
	if hO == 0 {
		goto o5
	}
	tj = hO
o6:
	*(*int32)(unsafe.Add(a, uint32(av))) = hN
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bP
	Q9 = 520
	*(*uint16)(unsafe.Add(a, uint32(av)+12)) = uint16(Q9)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = 2337
	tk = 0
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = tk
	if bP != 0 {
		goto o7
	}
	mm = tk
o8:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = mm
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = mm
	mn = av + 4
	tl = tj
	goto oZ
o5:
	if hM <= 0 {
		goto n
	}
	tj = -1
	goto o6
o7:
	mm = hM - 1
	goto o8
o0:
	m.StepsLeft = b - 1
	Rb = Fn3926(m, mn, ml, hN)
	a = m.M
	b = m.StepsLeft
	Rc = m.G1
	if Rc == 1 {
		goto o4
	}
	goto o1
o2:
	if bP == 0 {
		goto n
	}
	Re = *(*int32)(unsafe.Add(a, uint32(av)+4))
	Rf = 0
	*(*uint8)(unsafe.Add(a, uint32(Re))) = uint8(Rf)
	goto n
o3:
	m.G0 = av + 32
	goto aD
el:
	m.G0 = c + 528
	if es != 0 {
		goto o9
	}
	tn = d
pa:
	m.StepsLeft = b
	return tn
o9:
	tn = et
	goto pa
en:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = mo
	mp = c + 400
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1035(m, 16906491, mp)
	a = m.M
	b = m.StepsLeft
	Ru = m.G1
	if Ru == 1 {
		n = mp
		o = tp
		p = tq
		q = tr
		r = ts
		s = tt
		t = tu
		u = mo
		v = 38
		goto b
	}
	goto eq
er:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, hQ, hR, hS, hT, hU, P, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, d int32
	var U, aF, aG, O, cM, ac, c, a9, R, bF, eP, eQ, bG, eR, eS, ad int32
	var ag, bH, al, am, bI, an, ah, ik, il, im, in, io, ip, iq, f, ir int32
	var eT, eU, is, it, e, D, E, bJ, iu, eV, iv, eW, cN, iw, ix, ba int32
	var iy, cO, cP, eX, eY, eZ, e0, aw, ao, cQ, ax, iz, e1, iA, iB, iC int32
	var e2, e3, bK, ap, g, iD, iE, iF, ae, iG, iH, e4, e5, bL, bM, iI int32
	var e6, iJ, e7, iK, iL, aH, iM, cR, cS, e8, bb, cT, cU, iN, e9, iO int32
	var iP, bc, iQ, fa, cV, fb, fc, fd, cW, bN, cX, cY, iR, fe, iS, iT int32
	var bd, iU, ff, fg, cZ, fh, fi, fj, fk, c0, c1, bO, bP, iV, fl, fm int32
	var fn, c2, fo, c3, fp, fq, fr, bQ, c4, be, F, B, G, H, iW, fs int32
	var iX, iY, aI, iZ, c5, ft, fu, bR, fv, fw, bS, bf, S, c6, J, K int32
	var i0, i1, i2, bg, i3, fx, fy, i4, i5, c7, c8, fz, fA, fB, c9, bT int32
	var aJ, bU, da, bh, i6, db, fC, dc, bV, bW, i7, fD, i8, i9, ay, ja int32
	var fE, dd, fF, fG, bX, bY, fH, jb, fI, de, az, fJ, fK, fL, fM, jc int32
	var fN, fO, fP, jd, je, jf, jg, df, dg, fQ, fR, dh, C, aK, bZ, aL int32
	var bi, jh, di, fS, dj, b0, b1, ji, fT, jj, jk, aA, jl, fU, fV, dk int32
	var fW, fX, fY, b2, fZ, b3, f0, jm, aB, f1, f2, f3, f4, jn, f5, dl int32
	var dm, jo, f6, I, dn, do, dp, jp, f7, jq, jr, bj, js, dq, dr, f8 int32
	var f9, ga, b4, X, ds, L, dt, jt, gb, ju, jv, bk, jw, du, dv, jx int32
	var gc, dw, dx, dy, jy, gd, jz, jA, aq, jB, dz, ge, b5, N, jC, jD int32
	var jE, b6, jF, gf, jG, jH, bl, jI, dA, gg, gh, gi, gj, b7, bm, jJ int32
	var b8, aM, jK, b9, jL, dB, ca, ai, jM, gk, jN, jO, aC, jP, dC, dD int32
	var cb, Y, cc, jQ, cd, jR, gl, jS, jT, bn, jU, dE, gm, gn, gp, gq int32
	var dF, dG, dH, aN, jV, gr, jW, jX, aO, jY, dI, ce, dJ, jZ, gs, j0 int32
	var j1, aD, j2, dK, bo, cf, j3, gt, j4, j5, dL, j6, gu, V, cg, ch int32
	var ci, aa, j7, cj, j8, ck, j9, gv, ka, kb, aP, kc, dM, dN, gw, dO int32
	var ar, dP, kd, gx, ke, kf, aQ, kg, dQ, gy, dR, dS, kh, gz, ki, kj int32
	var bp, kk, dT, gA, gB, gC, gD, cl, cm, cn, kl, km, bq, gE, kn, gF int32
	var ko, kp, aR, kq, dU, dV, co, as, dW, kr, gG, ks, kt, aS, ku, dX int32
	var gH, dY, dZ, kv, gI, kw, kx, br, ky, d0, gJ, gK, gL, gM, gN, d1 int32
	var d2, d3, aT, kz, cp, kA, gO, kB, kC, aE, kD, cq, cr, kE, cs, aU int32
	var ct, kF, gP, kG, kH, aV, kI, d4, gQ, d5, d6, kJ, gR, kK, kL, gS int32
	var gT, gU, aW, gV, d7, d8, kM, d9, ea, gW, eb, bs, ec, kN, gX, kO int32
	var kP, bt, kQ, ed, gY, gZ, g0, ee, ef, eg, eh, ei, cu, kR, g1, aX int32
	var aY, af, Z, bu, kS, cv, kT, cw, kU, cx, kV, g2, kW, kX, aZ, kY int32
	var ej, ek, g3, el, ab, em, kZ, g4, k0, k1, a0, k2, en, cy, eo, k3 int32
	var g5, k4, k5, a1, k6, ep, g6, eq, er, k7, g7, k8, k9, bv, la, es int32
	var g8, g9, ha, et, eu, ev, ew, lb, hb, lc, ld, a2, le, ex, ey, hc int32
	var hd, he, cz, cA, ez, lf, cB, lg, hf, cC, bw, lh, hg, li, lj, a3 int32
	var lk, eA, eB, cD, a4, cE, ll, hh, lm, ln, a5, lo, eC, hi, hj, hk int32
	var bx, cF, eD, cG, lp, lq, by, hl, lr, hm, ls, lt, bz, lu, eE, eF int32
	var hn, ho, hp, hq, hr, hs, ht, hu, lv, hv, hw, hx, hy, cH, bA, bB int32
	var at, au, av, aj, ak, lw, cI, lx, ly, lz, a6, lA, eG, eH, hz, eI int32
	var W, eJ, lB, hA, hB, lC, lD, a7, lE, eK, cJ, eL, lF, hC, lG, lH int32
	var a8, lI, hD, hE, hF, eM, lJ, hG, eN, cK, bC, lK, cL, lL, hH, lM int32
	var lN, bD, lO, eO, hI, hJ, hK, hL, lP, lQ, hM, lR, lS, bE, lT, hN int32
	var hO, hP, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, lU, lV, lW, lX, lY, lZ, Q, ma, mb, mc int32
	T = 0
	hQ = m.G1
	if hQ == 2 {
		goto d
	}
	d = l0
	U = l1
	aF = l2
	aG = l3
	O = l4
	cM = l5
	ac = l6
	c = l7
	a9 = l8
	R = l9
	bF = T
	eP = T
	eQ = T
	bG = T
	eR = T
	eS = T
	ad = T
	ag = T
	bH = T
	al = T
	am = T
	bI = T
	an = T
	ah = T
e:
	ik = m.G1
	if ik == 2 {
		goto f
	}
	f = T
g:
	ir = m.G1
	if ir == 0 {
		goto h
	}
	e = eP
	D = eQ
	E = eR
	bJ = eS
i:
	iu = m.G1
	if a9 != 0 {
		goto j
	}
	eV = 1
k:
	if eV != 0 {
		goto l
	}
	aw = bF
	ao = bG
	cQ = bJ
	ax = bH
m:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
o:
	iB = m.G1
	if iB == 0 {
		goto p
	}
	bK = aF
	ap = cQ
	g = bI
q:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	ae = bK
s:
	iG = m.G1
	if iG == 0 {
		goto t
	}
	bL = aG
	bM = ac
u:
	iI = m.G1
	if O != 0 {
		goto v
	}
	e6 = 1
w:
	if e6 != 0 {
		goto x
	}
	cW = bL
	bN = bM
	cX = ao
	cY = ap
y:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 5) != 0 {
		goto z
	}
	bd = bN
A:
	iU = m.G1
	if iU == 0 {
		goto B
	}
	fi = cW
	fj = cX
	fk = cY
C:
	c0 = fi
	c1 = bd
	bO = fj
	bP = fk
c:
	iV = m.G1
	if iV == 0 {
		goto D
	}
	bQ = c0
	c4 = c1
	be = aw
	F = ax
	B = al
	G = am
	H = an
E:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 6) != 0 {
		goto F
	}
	aI = bQ
G:
	iZ = m.G1
	if iZ == 0 {
		goto H
	}
	bS = ae
	bf = c4
	S = bO
	c6 = bP
	J = ag
	K = ah
I:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(f == 7) != 0 {
		goto J
	}
	bg = bS
K:
	i3 = m.G1
	if i3 == 0 {
		goto L
	}
	c9 = bg
	bT = aI
	aJ = bf
	bU = be
	da = c6
	bh = ad
M:
	i6 = m.G1
	if i6 == 0 {
		goto N
	}
	bV = c9
	bW = aJ
O:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(f == 8) != 0 {
		goto P
	}
	ay = bV
Q:
	ja = m.G1
	if ja == 0 {
		goto R
	}
	fF = bT
	fG = bW
S:
	bX = ay
	bY = fF
	fH = fG
T:
	jb = m.G1
	if jb == 0 {
		goto U
	}
	dh = bX
	C = bY
	aK = fH
	bZ = bU
	aL = da
	bi = bh
V:
	jh = m.G1
	if jh == 0 {
		goto W
	}
	b0 = dh
	b1 = aK
X:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
	aA = b0
Z:
	jl = m.G1
	if jl == 0 {
		goto aa
	}
	fW = b1
	fX = bZ
	fY = aL
ab:
	b2 = aA
	fZ = fW
	b3 = fX
	f0 = fY
ac:
	jm = m.G1
	if jm == 0 {
		goto ad
	}
	I = b2
	dn = fZ
	do = b3
	dp = f0
ae:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
	bj = do
ag:
	js = m.G1
	if js == 0 {
		goto ah
	}
	b4 = U
	X = dn
	ds = bj
	L = dp
	dt = bi
ai:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	bk = ds
ak:
	jw = m.G1
	if jw == 0 {
		goto al
	}
	dw = b4
	dx = bk
	dy = dt
am:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(f == 12) != 0 {
		goto an
	}
	aq = dx
ao:
	jB = m.G1
	if jB == 0 {
		goto ap
	}
	b5 = dw
	N = dy
aq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(f == 13) != 0 {
		goto ar
	}
as:
	jE = m.G1
	if jE == 0 {
		goto at
	}
	b6 = b5
au:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
	bl = R
aw:
	jI = m.G1
	if jI == 0 {
		goto ax
	}
	gh = b6
	gi = aq
ay:
	gj = gh
	b7 = bl
	bm = gi
az:
	jJ = m.G1
	if jJ == 0 {
		goto aA
	}
	b8 = gj
	aM = X
aB:
	jK = m.G1
	if jK == 0 {
		goto aC
	}
	b9 = b8
aD:
	jL = m.G1
	if jL == 0 {
		goto aE
	}
	ca = b9
	ai = b7
aF:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(f == 15) != 0 {
		goto aG
	}
	aC = O
aH:
	jP = m.G1
	if jP == 0 {
		goto aI
	}
	cb = ca
	Y = aM
	cc = bm
aJ:
	jQ = m.G1
	if jQ == 0 {
		goto aK
	}
	cd = cb
aL:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(f == 16) != 0 {
		goto aM
	}
	bn = aC
aN:
	jU = m.G1
	if jU == 0 {
		goto aO
	}
	gn = cd
	gp = cc
	gq = S
aP:
	dF = gn
	dG = bn
	dH = gp
	aN = gq
aQ:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(f == 17) != 0 {
		goto aR
	}
	aO = dG
aS:
	jY = m.G1
	if jY == 0 {
		goto aT
	}
	ce = dF
	dJ = dH
aU:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(f == 18) != 0 {
		goto aV
	}
	aD = aO
aW:
	j2 = m.G1
	if j2 == 0 {
		goto aX
	}
	bo = ce
	cf = dJ
aY:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(f == 19) != 0 {
		goto aZ
	}
	dL = Y
a0:
	j6 = m.G1
	if j6 == 0 {
		gT = bo
		gU = aD
		aW = dL
		gV = ai
		d7 = cf
		d8 = aN
		goto a1
	}
	gu = bo
	V = aD
	cg = dL
	ch = ai
	ci = cf
	aa = aN
a2:
	j7 = m.G1
	if j7 != 0 {
		goto a3
	}
	cj = base.B2i32(V == 0)
a4:
	j8 = m.G1
	if j8 == 0 {
		goto a5
	}
	ck = cj
a6:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(f == 20) != 0 {
		goto a7
	}
	aP = ch
a8:
	kc = m.G1
	if kc == 0 {
		goto a9
	}
	dO = ck
	ar = cg
	dP = ci
ba:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 21) != 0 {
		goto bb
	}
	aQ = aP
bc:
	kg = m.G1
	if kg == 0 {
		goto bd
	}
	dR = dO
	dS = dP
be:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(f == 22) != 0 {
		goto bf
	}
	bp = aQ
bg:
	kk = m.G1
	if kk == 0 {
		goto bh
	}
	gB = dR
	gC = dS
bi:
	gD = gB
	cl = ar
	cm = bp
	cn = gC
bj:
	kl = m.G1
	km = m.G1
	if km != 0 {
		goto bk
	}
	bq = aa & 4096
bl:
	if bq != 0 {
		goto bm
	}
	gE = 1
bn:
	if gE != 0 {
		goto bo
	}
	gN = bq
	d1 = cl
	d2 = cm
	d3 = cn
	aT = aa
bp:
	kz = m.G1
	if kz == 0 {
		goto bq
	}
	cp = gN
br:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(f == 26) != 0 {
		goto bs
	}
	aE = d2
bt:
	kD = m.G1
	if kD == 0 {
		goto bu
	}
	cs = cp
	aU = d1
	ct = d3
bv:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(f == 27) != 0 {
		goto bw
	}
	aV = V
bx:
	kI = m.G1
	if kI == 0 {
		goto by
	}
	d5 = cs
	d6 = aE
bz:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(f == 28) != 0 {
		goto bA
	}
	gS = aU
bB:
	gT = d5
	gU = aV
	aW = gS
	gV = d6
	d7 = ct
	d8 = aT
a1:
	kM = m.G1
	if kM == 0 {
		goto bC
	}
	eb = gT
	bs = gU
	ec = gV
bD:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(f == 29) != 0 {
		goto bE
	}
	bt = aW
bF:
	kQ = m.G1
	if kQ == 0 {
		goto bG
	}
	gZ = eb
	g0 = ec
bH:
	ee = gZ
	ef = bs
	eg = bt
	eh = g0
	ei = d7
	cu = d8
bI:
	kR = m.G1
	if kR == 0 {
		goto bJ
	}
	g1 = ee
	aX = ef
	aY = eg
	af = eh
	Z = ei
	bu = cu
bK:
	kS = m.G1
	if kS != 0 {
		goto bL
	}
	cv = base.B2i32(aY == 0)
bM:
	kT = m.G1
	if kT == 0 {
		goto bN
	}
	cw = cv
bO:
	kU = m.G1
	if kU == 0 {
		goto bP
	}
	cx = cw
bQ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(f == 30) != 0 {
		goto bR
	}
	aZ = aX
bS:
	kY = m.G1
	if kY == 0 {
		goto bT
	}
	el = cx
	ab = aY
	em = bu
bU:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 31) != 0 {
		goto bV
	}
	a0 = aZ
bW:
	k2 = m.G1
	if k2 == 0 {
		goto bX
	}
	cy = el
	eo = em
bY:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(f == 32) != 0 {
		goto bZ
	}
	a1 = a0
b0:
	k6 = m.G1
	if k6 == 0 {
		goto b1
	}
	eq = cy
	er = eo
b2:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(f == 33) != 0 {
		goto b3
	}
	bv = a1
b4:
	la = m.G1
	if la == 0 {
		goto b5
	}
	g9 = eq
	ha = er
b6:
	et = g9
	eu = bv
	ev = ab
	ew = ha
b7:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(f == 34) != 0 {
		goto b8
	}
	a2 = ev
b9:
	le = m.G1
	if le == 0 {
		goto ca
	}
	he = et
	cz = eu
	cA = a2
	ez = ew
cb:
	lf = m.G1
	if lf != 0 {
		goto cc
	}
	cB = base.B2i32(G == 0)
cd:
	lg = m.G1
	if lg == 0 {
		goto ce
	}
	cC = cB
	bw = ez
cf:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 35) != 0 {
		goto cg
	}
	a3 = cz
ch:
	lk = m.G1
	if lk == 0 {
		goto ci
	}
	cD = cC
	a4 = cA
	cE = af
cj:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(f == 36) != 0 {
		goto ck
	}
	a5 = a3
cl:
	lo = m.G1
	if lo == 0 {
		goto cm
	}
	hk = cD
	bx = a5
	cF = a4
	eD = cE
	cG = bw
cn:
	lp = m.G1
	lq = m.G1
	if lq != 0 {
		goto co
	}
	by = base.B2i32(bx == 0)
cp:
	if by != 0 {
		goto cq
	}
	hl = 1
cr:
	if hl != 0 {
		goto cs
	}
	hr = by
	hs = bx
	ht = cF
	hu = cG
ct:
	lv = m.G1
	if lv == 0 {
		goto cu
	}
	hx = hr
	hy = J
cv:
	cH = hx
	bA = hs
	bB = ht
	at = eD
	au = Z
	av = hu
	aj = hy
	ak = K
b:
	lw = m.G1
	if lw != 0 {
		goto cw
	}
	cI = ak | 1
cx:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(f == 38) != 0 {
		goto cy
	}
	a6 = bA
cz:
	lA = m.G1
	if lA == 0 {
		goto cA
	}
	eI = cI
	W = bB
	eJ = c
cB:
	lB = m.G1
	if base.B2i32(lB == 0)|base.B2i32(f == 39) != 0 {
		goto cC
	}
	a7 = eJ
cD:
	lE = m.G1
	if lE == 0 {
		goto cE
	}
	cJ = eI
	eL = a6
cF:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(f == 40) != 0 {
		goto cG
	}
	a8 = a7
cH:
	lI = m.G1
	if lI == 0 {
		goto cI
	}
	eN = cJ
	cK = eL
	bC = a8
cJ:
	lK = m.G1
	if lK == 0 {
		goto cK
	}
	cL = eN
cL:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(f == 41) != 0 {
		goto cM
	}
	bD = C
cN:
	lO = m.G1
	if lO == 0 {
		goto cO
	}
	hI = cK
cP:
	hJ = cL
	hK = bD
	hL = hI
cQ:
	lP = m.G1
	if lP == 0 {
		goto cR
	}
cS:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(f == 42) != 0 {
		goto cT
	}
	bE = d
cU:
	lT = m.G1
	if lT == 0 {
		goto cV
	}
cW:
	m.StepsLeft = b
	return
d:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 96
	hU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(P)))
	hW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(P)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(P)+52))
	h8 = *(*int32)(unsafe.Add(a, uint32(P)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(P)+60))
	ia = *(*int32)(unsafe.Add(a, uint32(P)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(P)+68))
	ic = *(*int32)(unsafe.Add(a, uint32(P)+72))
	id = *(*int32)(unsafe.Add(a, uint32(P)+76))
	ie = *(*int32)(unsafe.Add(a, uint32(P)+80))
	ig = *(*int32)(unsafe.Add(a, uint32(P)+84))
	ih = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ii = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d = hV
	U = ij
	aF = hW
	aG = hX
	O = hY
	cM = hZ
	ac = h0
	c = h1
	a9 = h2
	R = h3
	bF = h4
	eP = h5
	eQ = h6
	bG = h7
	eR = h8
	eS = h9
	ad = ia
	ag = ib
	bH = ic
	al = id
	am = ie
	bI = ig
	an = ih
	ah = ii
	goto e
a:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = A
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cM
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(Q)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+92)) = z
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 96
	m.StepsLeft = b
	return
f:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	f = iq
	goto g
h:
	eT = m.G0
	eU = eT - 288
	m.G0 = eU
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	it = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e = eU
	D = it
	E = is
	bJ = eT
	goto i
j:
	eV = iu
	goto k
l:
	iv = m.G1
	eW = 0
	if base.B2i32(iv == eW)|base.B2i32(f == eW) != 0 {
		goto cX
	}
	ba = bG
cY:
	iy = m.G1
	if iy == 0 {
		goto cZ
	}
	eY = bF
	eZ = bJ
	e0 = bH
c0:
	aw = eY
	ao = ba
	cQ = eZ
	ax = e0
	goto m
cX:
	cN = 0
	m.StepsLeft = b - 1
	iw = Fn2244(m, d, E, D, 17, cN, cN)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		h = U
		i = aF
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = bF
		q = bG
		r = bJ
		s = ad
		t = ag
		u = bH
		v = al
		w = am
		x = bI
		y = an
		z = ah
		A = cN
		goto a
	}
	ba = iw
	goto cY
cZ:
	cO = c + 12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = cP
	*(*int32)(unsafe.Add(a, uint32(cO))) = ba
	eX = cP + 4
	*(*int32)(unsafe.Add(a, uint32(eX))) = ba
	eY = cP
	eZ = eX
	e0 = cO
	goto c0
n:
	m.StepsLeft = b - 1
	Fn2271(m, d, aF, c, 0, R)
	a = m.M
	b = m.StepsLeft
	e1 = 1
	iA = m.G1
	if iA == e1 {
		h = U
		i = aF
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = aw
		q = ao
		r = cQ
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = bI
		y = an
		z = ah
		A = e1
		goto a
	}
	goto o
p:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if iC == 133 {
		goto c1
	}
	e2 = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = e2
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = e3
	bK = e + 280
	ap = e + 284
	g = base.B2i32(O != e3)
	goto q
c1:
	e2 = 4
	goto c2
r:
	m.StepsLeft = b - 1
	iE = Fn2415(m, aG, O, ap, bK, d, c, R, ac)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		h = U
		i = bK
		j = aG
		k = O
		l = ac
		n = c
		o = R
		p = aw
		q = ao
		r = ap
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 2
		goto a
	}
	ae = iE
	goto s
t:
	if O == 0 {
		goto c3
	}
c4:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+284)))
	e5 = base.B2i32(e4&64 == 0)
	if e4&64 == 0 {
		c0 = e5
		c1 = ac
		bO = ao
		bP = ap
		goto c
	}
	bL = e5
	bM = 36
	goto u
c3:
	iH = base.B2i32(ae <= 0)
	if ae <= 0 {
		c0 = iH
		c1 = ac
		bO = ao
		bP = ap
		goto c
	}
	goto c4
v:
	e6 = iI
	goto w
x:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(f == 3) != 0 {
		goto c5
	}
	aH = bL
c6:
	iM = m.G1
	if iM == 0 {
		goto c7
	}
	bb = bM
	cT = ao
	cU = ap
c8:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(f == 4) != 0 {
		goto c9
	}
	bc = aH
da:
	iQ = m.G1
	if iQ != 0 {
		goto db
	}
	fa = bc + 8
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cV
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*int32)(unsafe.Add(a, uint32(cV+4))) = bc
	fb = cV
	fc = fa
	fd = 39
dc:
	cW = bc
	bN = fd
	cX = fb
	cY = fc
	goto y
c5:
	e7 = 0
	m.StepsLeft = b - 1
	iK = Fn2244(m, d, E, D, 40, e7, e7)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		h = U
		i = ae
		j = bL
		k = O
		l = bM
		n = c
		o = R
		p = aw
		q = ao
		r = ap
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 3
		goto a
	}
	aH = iK
	goto c6
c7:
	cR = c + 12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = cS
	*(*int32)(unsafe.Add(a, uint32(cR))) = aH
	e8 = cS + 4
	*(*int32)(unsafe.Add(a, uint32(e8))) = aH
	bb = cR
	cT = cS
	cU = e8
	goto c8
c9:
	e9 = 0
	m.StepsLeft = b - 1
	iO = Fn2244(m, d, E, D, 36, e9, e9)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		h = U
		i = ae
		j = aH
		k = O
		l = bb
		n = c
		o = R
		p = aw
		q = cT
		r = cU
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 4
		goto a
	}
	bc = iO
	goto da
db:
	fb = cT
	fc = cU
	fd = bb
	goto dc
z:
	fe = 0
	m.StepsLeft = b - 1
	iS = Fn2244(m, d, E, D, bN, fe, fe)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		h = U
		i = ae
		j = cW
		k = O
		l = bN
		n = c
		o = R
		p = aw
		q = cX
		r = cY
		s = ad
		t = ag
		u = ax
		v = al
		w = am
		x = g
		y = an
		z = ah
		A = 5
		goto a
	}
	bd = iS
	goto A
B:
	ff = bd + 8
	fg = c + 12
	cZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cZ
	*(*int32)(unsafe.Add(a, uint32(fg))) = bd
	fh = cZ + 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = bd
	fi = fh
	fj = cZ
	fk = ff
	goto C
D:
	fl = ae + 1
	fm = g + fl
	fn = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+280))
	if c2 == fn {
		goto dd
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fo + fm
	fp = fo
de:
	fq = 1
	fr = c3 << (uint(fq) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = fr | fq
	bQ = e + 272
	c4 = c3
	be = fn
	F = c2
	B = fl
	G = fp
	H = fr
	goto E
dd:
	c3 = fm
	fp = 0
	goto de
F:
	fs = 1
	m.StepsLeft = b - 1
	iX = Fn2247(m, d, E, D, 41, fs, bQ)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == fs {
		h = U
		i = ae
		j = bQ
		k = O
		l = c4
		n = c
		o = R
		p = be
		q = bO
		r = bP
		s = ad
		t = ag
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ah
		A = 6
		goto a
	}
	aI = iX
	goto G
H:
	c5 = c + 12
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aI+8))) = ft
	*(*int32)(unsafe.Add(a, uint32(c5))) = aI
	fu = ft + 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = aI
	bR = 1
	fv = *(*int32)(unsafe.Add(a, uint32(e)+284))
	fw = fv << (uint(bR) % 32)
	bS = fw&-12290 | bR
	bf = c5
	S = fv
	c6 = fu
	J = ae<<(uint(bR)%32) | bR
	K = fw
	goto I
J:
	m.StepsLeft = b - 1
	i1 = Fn2281(m, d, E, D, 145, J, 0, bS, F)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		h = U
		i = bS
		j = aI
		k = O
		l = bf
		n = c
		o = R
		p = be
		q = S
		r = c6
		s = ad
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 7
		goto a
	}
	bg = i1
	goto K
L:
	fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = fx
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	fy = 4
	*(*int32)(unsafe.Add(a, uint32(fx+fy))) = bg
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if i4&fy != 0 {
		goto df
	}
	c7 = be
dg:
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+32)))
	fz = *(*int32)(unsafe.Add(a, uint32(c8+4)))
	fA = fz + 36
	fB = *(*int32)(unsafe.Add(a, uint32(c8+8)))
	c9 = base.B2i32(uint32(fB) < uint32(fA))
	bT = fz
	aJ = fB
	bU = c7
	da = fA
	bh = c8
	goto M
df:
	i5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c7 = i5
	goto dg
N:
	if c9 == 0 {
		goto dh
	}
	if uint32(aJ) <= 35 {
		goto di
	}
	dc = aJ
dj:
	bV = dc + 12
	bW = dc
	goto O
dh:
	bX = bh
	bY = bT
	fH = aJ
	goto T
di:
	db = aJ
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = db << 1
	if uint32(db) < 18 {
		db = fC
		goto dk
	}
	dc = fC
	goto dj
P:
	fD = 1
	m.StepsLeft = b - 1
	i8 = Fn1544(m, bV, fD)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == fD {
		h = U
		i = bV
		j = bT
		k = O
		l = bW
		n = c
		o = R
		p = bU
		q = S
		r = da
		s = bh
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 8
		goto a
	}
	ay = i8
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bh))) = ay
	*(*int32)(unsafe.Add(a, uint32(bU+32))) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = bW
	fE = ay + 4
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(fE))) = dd
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd
	fF = dd
	fG = fE
	goto S
U:
	fI = 4
	*(*int32)(unsafe.Add(a, uint32(bX+fI))) = bY + 36
	de = 0
	az = bX + bY
	*(*int32)(unsafe.Add(a, uint32(az+16))) = de
	fJ = 12
	fK = az + fJ
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	fM = d + fJ
	jc = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = jc + 56
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fO + fL
	*(*int32)(unsafe.Add(a, uint32(az+40))) = de
	*(*int64)(unsafe.Add(a, uint32(az+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(az+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(az+24))) = fO
	fP = az + 44
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	je = jd & 240
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(je)
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if jf&fI != 0 {
		goto dl
	}
	df = de
dm:
	dg = *(*int32)(unsafe.Add(a, uint32(df+32)))
	fQ = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	fR = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	dh = base.B2i32(uint32(fR) < uint32(fQ+36))
	C = fK
	aK = fR
	bZ = fQ
	aL = dg
	bi = df
	goto V
dl:
	jg = *(*int32)(unsafe.Add(a, uint32(fM)))
	df = jg
	goto dm
W:
	if dh == 0 {
		goto dn
	}
	if uint32(aK) <= 35 {
		goto do
	}
	dj = aK
dp:
	b0 = dj + 12
	b1 = dj
	goto X
dn:
	b2 = aL
	fZ = aK
	b3 = bZ
	f0 = aL
	goto ac
do:
	di = aK
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = di << 1
	if uint32(di) < 18 {
		di = fS
		goto dq
	}
	dj = fS
	goto dp
Y:
	fT = 1
	m.StepsLeft = b - 1
	jj = Fn1544(m, b0, fT)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == fT {
		h = U
		i = b0
		j = C
		k = O
		l = b1
		n = c
		o = R
		p = bZ
		q = S
		r = aL
		s = bi
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 9
		goto a
	}
	aA = jj
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aA
	*(*int32)(unsafe.Add(a, uint32(bi+32))) = aA
	fU = aA + 8
	*(*int32)(unsafe.Add(a, uint32(fU))) = b1
	fV = aA + 4
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(fV))) = dk
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk
	fW = fV
	fX = dk
	fY = fU
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = b3 + 36
	aB = b2 + b3
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(aB+16))) = f1
	f2 = 12
	f3 = aB + f2
	f4 = 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	jn = *(*int32)(unsafe.Add(a, uint32(d+f2)))
	f5 = jn + 56
	dl = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = dl + f4
	*(*int32)(unsafe.Add(a, uint32(aB+40))) = f1
	*(*int64)(unsafe.Add(a, uint32(aB+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(aB+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(aB+24))) = dl
	dm = aB + 44
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	f6 = jo & 240
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(f6)
	I = f3
	dn = dm
	do = dl
	dp = f6
	goto ae
af:
	f7 = 0
	m.StepsLeft = b - 1
	jq = Fn2244(m, d, E, D, 40, f7, f7)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		h = U
		i = I
		j = C
		k = O
		l = dn
		n = c
		o = R
		p = do
		q = S
		r = dp
		s = bi
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 10
		goto a
	}
	bj = jq
	goto ag
ah:
	dq = c + 12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bj+8))) = dr
	*(*int32)(unsafe.Add(a, uint32(dq))) = bj
	*(*int32)(unsafe.Add(a, uint32(dr+4))) = bj
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = C
	f9 = 72
	if f8 == f9 {
		goto dr
	}
	ga = f9
ds:
	b4 = e + 256
	X = dq
	ds = f8
	L = ga
	dt = dr
	goto ai
dr:
	ga = 73
	goto ds
aj:
	gb = 1
	m.StepsLeft = b - 1
	ju = Fn2247(m, d, E, D, L, gb, b4)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == gb {
		h = b4
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = ds
		q = S
		r = L
		s = dt
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 11
		goto a
	}
	bk = ju
	goto ak
al:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = du
	*(*int32)(unsafe.Add(a, uint32(X))) = bk
	*(*int32)(unsafe.Add(a, uint32(du+4))) = bk
	dv = C + 28
	jx = *(*int32)(unsafe.Add(a, uint32(dv)))
	gc = jx + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = gc
	dw = gc
	dx = dv
	dy = du
	goto am
an:
	gd = 0
	m.StepsLeft = b - 1
	jz = Fn2244(m, d, E, D, 39, gd, gd)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		h = dw
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = dx
		q = S
		r = L
		s = dy
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 12
		goto a
	}
	aq = jz
	goto ao
ap:
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = dz
	*(*int32)(unsafe.Add(a, uint32(X))) = aq
	ge = dz + 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = aq
	b5 = ge
	N = dz
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2271(m, d, cM, c, 0, R)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		h = b5
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = aq
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 13
		goto a
	}
	goto as
at:
	if a9 != 0 {
		gj = b5
		b7 = R
		bm = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = H + 3
	b6 = e + 240
	goto au
av:
	gf = 1
	m.StepsLeft = b - 1
	jG = Fn2247(m, d, E, D, 45, gf, b6)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == gf {
		h = b6
		i = I
		j = C
		k = O
		l = X
		n = c
		o = R
		p = aq
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 14
		goto a
	}
	bl = jG
	goto aw
ax:
	dA = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = dA
	*(*int32)(unsafe.Add(a, uint32(X))) = bl
	gg = dA + 4
	*(*int32)(unsafe.Add(a, uint32(gg))) = bl
	gh = gg
	gi = dA
	goto ay
aA:
	b8 = base.B2i32(S&1 == 0)
	aM = S & 64
	goto aB
aC:
	if b8 != 0 {
		g1 = b8
		aX = O
		aY = aM
		af = b7
		Z = bm
		bu = S
		goto bK
	}
	b9 = base.B2i32(aM == 0)
	goto aD
aE:
	if b9 != 0 {
		gu = b9
		V = O
		cg = aM
		ch = b7
		ci = bm
		aa = S
		goto a2
	}
	if O != 0 {
		goto dt
	}
	dB = 5
du:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dB
	ca = e + 224
	ai = dB
	goto aF
dt:
	dB = 7
	goto du
aG:
	gk = 1
	m.StepsLeft = b - 1
	jN = Fn2247(m, d, E, D, 44, gk, ca)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == gk {
		h = ca
		i = I
		j = C
		k = O
		l = aM
		n = c
		o = ai
		p = bm
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 15
		goto a
	}
	aC = jN
	goto aH
aI:
	dC = c + 12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = dD
	*(*int32)(unsafe.Add(a, uint32(dC))) = aC
	*(*int32)(unsafe.Add(a, uint32(dD+4))) = aC
	cb = S & 4096
	Y = dC
	cc = dD
	goto aJ
aK:
	if cb != 0 {
		dF = cb
		dG = aC
		dH = cc
		aN = S
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 6
	cd = e + 208
	goto aL
aM:
	gl = 1
	m.StepsLeft = b - 1
	jS = Fn2247(m, d, E, D, 35, gl, cd)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == gl {
		h = cd
		i = I
		j = C
		k = aC
		l = Y
		n = c
		o = ai
		p = cc
		q = S
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 16
		goto a
	}
	bn = jS
	goto aN
aO:
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(bn+8))) = dE
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn
	gm = dE + 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = bn
	gn = gm
	gp = dE
	gq = S | 4096
	goto aP
aR:
	gr = 0
	m.StepsLeft = b - 1
	jW = Fn2244(m, d, E, D, 42, gr, gr)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = dF
		i = I
		j = C
		k = dG
		l = Y
		n = c
		o = ai
		p = dH
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 17
		goto a
	}
	aO = jW
	goto aS
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aO+8))) = dI
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	*(*int32)(unsafe.Add(a, uint32(dI+4))) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 3
	ce = e + 192
	dJ = dI
	goto aU
aV:
	gs = 1
	m.StepsLeft = b - 1
	j0 = Fn2247(m, d, E, D, 34, gs, ce)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == gs {
		h = ce
		i = I
		j = C
		k = aO
		l = Y
		n = c
		o = ai
		p = dJ
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 18
		goto a
	}
	aD = j0
	goto aW
aX:
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aD+8))) = dK
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(dK+4))) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = ai
	bo = e + 176
	cf = dK
	goto aY
aZ:
	gt = 1
	m.StepsLeft = b - 1
	j4 = Fn2247(m, d, E, D, 45, gt, bo)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == gt {
		h = bo
		i = I
		j = C
		k = aD
		l = Y
		n = c
		o = ai
		p = cf
		q = aN
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 19
		goto a
	}
	dL = j4
	goto a0
a3:
	cj = gu
	goto a4
a5:
	if cj != 0 {
		gD = cj
		cl = cg
		cm = ch
		cn = ci
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = 7
	ck = e + 160
	goto a6
a7:
	gv = 1
	m.StepsLeft = b - 1
	ka = Fn2247(m, d, E, D, 41, gv, ck)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == gv {
		h = ck
		i = I
		j = C
		k = V
		l = cg
		n = c
		o = ch
		p = ci
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 20
		goto a
	}
	aP = ka
	goto a8
a9:
	dM = c + 12
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = dN
	*(*int32)(unsafe.Add(a, uint32(dM))) = aP
	gw = dN + 4
	*(*int32)(unsafe.Add(a, uint32(gw))) = aP
	dO = gw
	ar = dM
	dP = dN
	goto ba
bb:
	gx = 0
	m.StepsLeft = b - 1
	ke = Fn2244(m, d, E, D, 42, gx, gx)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		h = dO
		i = I
		j = C
		k = V
		l = ar
		n = c
		o = aP
		p = dP
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 21
		goto a
	}
	aQ = ke
	goto bc
bd:
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aQ+8))) = dQ
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ
	gy = dQ + 4
	*(*int32)(unsafe.Add(a, uint32(gy))) = aQ
	dR = gy
	dS = dQ
	goto be
bf:
	gz = 0
	m.StepsLeft = b - 1
	ki = Fn2244(m, d, E, D, 39, gz, gz)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		h = dR
		i = I
		j = C
		k = V
		l = ar
		n = c
		o = aQ
		p = dS
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 22
		goto a
	}
	bp = ki
	goto bg
bh:
	dT = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(bp+8))) = dT
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp
	gA = dT + 4
	*(*int32)(unsafe.Add(a, uint32(gA))) = bp
	gB = gA
	gC = dT
	goto bi
bk:
	bq = gD
	goto bl
bm:
	gE = kl
	goto bn
bo:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 23) != 0 {
		goto dv
	}
	aR = cm
dw:
	kq = m.G1
	if kq == 0 {
		goto dx
	}
	co = bq
	as = cl
	dW = cn
dy:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(f == 24) != 0 {
		goto dz
	}
	aS = aR
dA:
	ku = m.G1
	if ku == 0 {
		goto dB
	}
	dY = co
	dZ = dW
dC:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 25) != 0 {
		goto dD
	}
	br = aS
dE:
	ky = m.G1
	if ky != 0 {
		goto dF
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(br+8))) = d0
	*(*int32)(unsafe.Add(a, uint32(as))) = br
	gJ = d0 + 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = br
	gK = gJ
	gL = d0
	gM = aa | 4096
dG:
	gN = gK
	d1 = as
	d2 = br
	d3 = gL
	aT = gM
	goto bp
dv:
	gF = 0
	m.StepsLeft = b - 1
	ko = Fn2244(m, d, E, D, 42, gF, gF)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		h = bq
		i = I
		j = C
		k = V
		l = cl
		n = c
		o = cm
		p = cn
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 23
		goto a
	}
	aR = ko
	goto dw
dx:
	dU = c + 12
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = dV
	*(*int32)(unsafe.Add(a, uint32(dU))) = aR
	*(*int32)(unsafe.Add(a, uint32(dV+4))) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = 6
	co = e + 144
	as = dU
	dW = dV
	goto dy
dz:
	gG = 1
	m.StepsLeft = b - 1
	ks = Fn2247(m, d, E, D, 35, gG, co)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == gG {
		h = co
		i = I
		j = C
		k = V
		l = as
		n = c
		o = aR
		p = dW
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 24
		goto a
	}
	aS = ks
	goto dA
dB:
	dX = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = dX
	*(*int32)(unsafe.Add(a, uint32(as))) = aS
	gH = dX + 4
	*(*int32)(unsafe.Add(a, uint32(gH))) = aS
	dY = gH
	dZ = dX
	goto dC
dD:
	gI = 0
	m.StepsLeft = b - 1
	kw = Fn2244(m, d, E, D, 42, gI, gI)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		h = dY
		i = I
		j = C
		k = V
		l = as
		n = c
		o = aS
		p = dZ
		q = aa
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 25
		goto a
	}
	br = kw
	goto dE
dF:
	gK = dY
	gL = dZ
	gM = aa
	goto dG
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 3
	cp = e + 128
	goto br
bs:
	gO = 1
	m.StepsLeft = b - 1
	kB = Fn2247(m, d, E, D, 34, gO, cp)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == gO {
		h = cp
		i = I
		j = C
		k = V
		l = d1
		n = c
		o = d2
		p = d3
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 26
		goto a
	}
	aE = kB
	goto bt
bu:
	cq = c + 12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = cr
	*(*int32)(unsafe.Add(a, uint32(cq))) = aE
	*(*int32)(unsafe.Add(a, uint32(cr+4))) = aE
	kE = base.B2i32(V == 0)
	if V == 0 {
		ee = kE
		ef = V
		eg = cq
		eh = aE
		ei = cr
		cu = aT
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 7
	cs = e + 112
	aU = cq
	ct = cr
	goto bv
bw:
	gP = 1
	m.StepsLeft = b - 1
	kG = Fn2247(m, d, E, D, 45, gP, cs)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == gP {
		h = cs
		i = I
		j = C
		k = V
		l = aU
		n = c
		o = aE
		p = ct
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 27
		goto a
	}
	aV = kG
	goto bx
by:
	d4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = d4
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	gQ = d4 + 4
	*(*int32)(unsafe.Add(a, uint32(gQ))) = aV
	d5 = gQ
	d6 = d4
	goto bz
bA:
	gR = 0
	m.StepsLeft = b - 1
	kK = Fn2244(m, d, E, D, 39, gR, gR)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		h = d5
		i = I
		j = C
		k = aV
		l = aU
		n = c
		o = d6
		p = ct
		q = aT
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 28
		goto a
	}
	gS = kK
	goto bB
bC:
	d9 = c + 12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = ea
	*(*int32)(unsafe.Add(a, uint32(d9))) = aW
	gW = ea + 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = aW
	eb = gW
	bs = d9
	ec = ea
	goto bD
bE:
	gX = 0
	m.StepsLeft = b - 1
	kO = Fn2244(m, d, E, D, 39, gX, gX)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == 1 {
		h = eb
		i = I
		j = C
		k = bs
		l = aW
		n = c
		o = ec
		p = d7
		q = d8
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 29
		goto a
	}
	bt = kO
	goto bF
bG:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt+8))) = ed
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	gY = ed + 4
	*(*int32)(unsafe.Add(a, uint32(gY))) = bt
	gZ = gY
	g0 = ed
	goto bH
bJ:
	cH = ee
	bA = ef
	bB = eg
	at = eh
	au = ei
	av = cu
	aj = J
	ak = cu << 1
	goto b
bL:
	cv = g1
	goto bM
bN:
	if cv != 0 {
		he = cv
		cz = aX
		cA = aY
		ez = bu
		goto cb
	}
	cw = base.B2i32(aX == 0)
	goto bO
bP:
	if cw != 0 {
		et = cw
		eu = aX
		ev = aY
		ew = bu
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 5
	cx = e + 96
	goto bQ
bR:
	g2 = 1
	m.StepsLeft = b - 1
	kW = Fn2247(m, d, E, D, 44, g2, cx)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == g2 {
		h = cx
		i = I
		j = C
		k = aX
		l = aY
		n = c
		o = af
		p = Z
		q = bu
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 30
		goto a
	}
	aZ = kW
	goto bS
bT:
	ej = c + 12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = ek
	*(*int32)(unsafe.Add(a, uint32(ej))) = aZ
	g3 = ek + 4
	*(*int32)(unsafe.Add(a, uint32(g3))) = aZ
	el = g3
	ab = ej
	em = ek
	goto bU
bV:
	g4 = 0
	m.StepsLeft = b - 1
	k0 = Fn2244(m, d, E, D, 42, g4, g4)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		h = el
		i = I
		j = C
		k = aZ
		l = ab
		n = c
		o = af
		p = Z
		q = em
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 31
		goto a
	}
	a0 = k0
	goto bW
bX:
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = en
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0
	*(*int32)(unsafe.Add(a, uint32(en+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 7
	cy = e + 80
	eo = en
	goto bY
bZ:
	g5 = 1
	m.StepsLeft = b - 1
	k4 = Fn2247(m, d, E, D, 45, g5, cy)
	a = m.M
	b = m.StepsLeft
	k5 = m.G1
	if k5 == g5 {
		h = cy
		i = I
		j = C
		k = a0
		l = ab
		n = c
		o = af
		p = Z
		q = eo
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 32
		goto a
	}
	a1 = k4
	goto b0
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = ep
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1
	g6 = ep + 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = a1
	eq = g6
	er = ep
	goto b2
b3:
	g7 = 0
	m.StepsLeft = b - 1
	k8 = Fn2244(m, d, E, D, 39, g7, g7)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		h = eq
		i = I
		j = C
		k = a1
		l = ab
		n = c
		o = af
		p = Z
		q = er
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 33
		goto a
	}
	bv = k8
	goto b4
b5:
	es = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(bv+8))) = es
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv
	g8 = es + 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = bv
	g9 = g8
	ha = es
	goto b6
b8:
	hb = 0
	m.StepsLeft = b - 1
	lc = Fn2244(m, d, E, D, 42, hb, hb)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		h = et
		i = I
		j = C
		k = eu
		l = ev
		n = c
		o = af
		p = Z
		q = ew
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 34
		goto a
	}
	a2 = lc
	goto b9
ca:
	ex = c + 12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = ey
	*(*int32)(unsafe.Add(a, uint32(ex))) = a2
	*(*int32)(unsafe.Add(a, uint32(ey+4))) = a2
	hc = 1
	hd = B << (uint(hc) % 32)
	cH = hd
	bA = ex
	bB = a2
	at = af
	au = Z
	av = ey
	aj = hd | hc
	ak = K
	goto b
cc:
	cB = he
	goto cd
ce:
	if cB != 0 {
		hk = cB
		bx = cz
		cF = cA
		eD = af
		cG = ez
		goto cn
	}
	hf = (G + g) << 1
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = hf + 3
	cC = e - -64
	bw = hf
	goto cf
cg:
	hg = 1
	m.StepsLeft = b - 1
	li = Fn2247(m, d, E, D, 43, hg, cC)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == hg {
		h = cC
		i = I
		j = C
		k = cz
		l = cA
		n = c
		o = af
		p = Z
		q = bw
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 35
		goto a
	}
	a3 = li
	goto ch
ci:
	eA = c + 12
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = eB
	*(*int32)(unsafe.Add(a, uint32(eA))) = a3
	*(*int32)(unsafe.Add(a, uint32(eB+4))) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bw | 1
	cD = e + 48
	a4 = eA
	cE = eB
	goto cj
ck:
	hh = 1
	m.StepsLeft = b - 1
	lm = Fn2247(m, d, E, D, 43, hh, cD)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == hh {
		h = cD
		i = I
		j = C
		k = a3
		l = a4
		n = c
		o = cE
		p = Z
		q = bw
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 36
		goto a
	}
	a5 = lm
	goto cl
cm:
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5+8))) = eC
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(eC+4))) = a5
	hi = 1
	hj = B << (uint(hi) % 32)
	cH = hj
	bA = a5
	bB = a4
	at = cE
	au = Z
	av = eC
	aj = hj | hi
	ak = K
	goto b
co:
	by = hk
	goto cp
cq:
	hl = lp
	goto cr
cs:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(f == 37) != 0 {
		goto dH
	}
	bz = cF
dI:
	lu = m.G1
	if lu == 0 {
		goto dJ
	}
	ho = by
	hp = bx
	hq = cG
dK:
	hr = ho
	hs = hp
	ht = bz
	hu = hq
	goto ct
dH:
	hm = 0
	m.StepsLeft = b - 1
	ls = Fn2244(m, d, E, D, 42, hm, hm)
	a = m.M
	b = m.StepsLeft
	lt = m.G1
	if lt == 1 {
		h = by
		i = I
		j = C
		k = bx
		l = cF
		n = c
		o = eD
		p = Z
		q = cG
		r = L
		s = N
		t = J
		u = F
		v = B
		w = G
		x = g
		y = H
		z = K
		A = 37
		goto a
	}
	bz = ls
	goto dI
dJ:
	eE = c + 12
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = eF
	*(*int32)(unsafe.Add(a, uint32(eE))) = bz
	hn = eF + 4
	*(*int32)(unsafe.Add(a, uint32(hn))) = bz
	ho = hn
	hp = eE
	hq = eF
	goto dK
cu:
	hv = 1
	hw = B << (uint(hv) % 32)
	hx = hw
	hy = hw | hv
	goto cv
cw:
	cI = cH
	goto cx
cy:
	m.StepsLeft = b - 1
	ly = Fn2281(m, d, E, D, 146, aj, 0, cI, F)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		h = cI
		i = I
		j = C
		k = bA
		l = bB
		n = c
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 38
		goto a
	}
	a6 = ly
	goto cz
cA:
	eG = c + 12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = eH
	*(*int32)(unsafe.Add(a, uint32(eG))) = a6
	hz = eH + 4
	*(*int32)(unsafe.Add(a, uint32(hz))) = a6
	eI = hz
	W = eG
	eJ = eH
	goto cB
cC:
	hA = 39
	hB = 0
	m.StepsLeft = b - 1
	lC = Fn2244(m, d, E, D, hA, hB, hB)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		h = eI
		i = I
		j = C
		k = a6
		l = W
		n = eJ
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = hA
		goto a
	}
	a7 = lC
	goto cD
cE:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = eK
	*(*int32)(unsafe.Add(a, uint32(W))) = a7
	*(*int32)(unsafe.Add(a, uint32(eK+4))) = a7
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	cJ = e + 32
	eL = eK
	goto cF
cG:
	hC = 1
	m.StepsLeft = b - 1
	lG = Fn2247(m, d, E, D, 71, hC, cJ)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == hC {
		h = cJ
		i = I
		j = C
		k = eL
		l = W
		n = a7
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 40
		goto a
	}
	a8 = lG
	goto cH
cI:
	hD = 8
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(a8+hD))) = hE
	hF = 4
	*(*int32)(unsafe.Add(a, uint32(hE+hF))) = a8
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(C+hD))) = a8
	eM = I + 28
	lJ = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = lJ + 1
	hG = a8 + hF
	*(*int32)(unsafe.Add(a, uint32(hG))) = C
	eN = hG
	cK = eM
	bC = H + 3
	goto cJ
cK:
	if a9 != 0 {
		hJ = eN
		hK = C
		hL = cK
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bC
	cL = e + 16
	goto cL
cM:
	hH = 1
	m.StepsLeft = b - 1
	lM = Fn2247(m, d, E, D, 45, hH, cL)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == hH {
		h = cL
		i = I
		j = C
		k = cK
		l = W
		n = bC
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 41
		goto a
	}
	bD = lM
	goto cN
cO:
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bD+8))) = eO
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	*(*int32)(unsafe.Add(a, uint32(eO+4))) = bD
	hI = eO
	goto cP
cR:
	*(*int32)(unsafe.Add(a, uint32(e))) = bC
	goto cS
cT:
	hM = 1
	m.StepsLeft = b - 1
	lR = Fn2247(m, d, E, D, 46, hM, e)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == hM {
		h = hJ
		i = I
		j = hK
		k = hL
		l = W
		n = bC
		o = at
		p = au
		q = av
		r = L
		s = N
		t = aj
		u = F
		v = B
		w = G
		x = g
		y = H
		z = ak
		A = 42
		goto a
	}
	bE = lR
	goto cU
cV:
	hN = 8
	hO = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(bE+hN))) = hO
	hP = 4
	*(*int32)(unsafe.Add(a, uint32(hO+hP))) = bE
	*(*int32)(unsafe.Add(a, uint32(W))) = I
	*(*int32)(unsafe.Add(a, uint32(I+hN))) = bE
	*(*int32)(unsafe.Add(a, uint32(bE+hP))) = I
	m.G0 = e + 288
	goto cW
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, kr, ks, kt, ku, kv, E, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, at, au, ad, bV, aX, fP, av, d1, aw, fQ, fR int32
	var fS, ax, ay, kK, kL, kM, kN, kO, kP, kQ, i, kR, kS, fT, fU, bW int32
	var c, aY, kT, d2, bX, bY, fV, fW, fX, fY, kU, fZ, bZ, d3, d4, d5 int32
	var d6, b0, b1, kV, f0, f1, kW, kX, aZ, kY, f2, f3, a0, d7, b2, b3 int32
	var b4, ae, a1, b5, kZ, d8, k0, k1, k2, k3, k4, f4, k5, k6, f5, f6 int32
	var k7, k8, k9, la, lb, lc, ld, f7, le, lf, f8, lg, f9, b6, a2, lh int32
	var li, ga, lj, lk, ll, lm, ln, lo, lp, lq, lr, gb, ls, lt, lu, gc int32
	var gd, lv, d9, lw, b7, b8, lx, az, ly, lz, lA, lB, lC, Q, lD, lE int32
	var lF, lG, lH, lI, lJ, lK, lL, a3, b9, ea, a4, ge, gf, gg, gh, gi int32
	var lM, lN, lO, lP, lQ, lR, lS, ca, lT, lU, eb, gj, lV, ec, lW, gk int32
	var ed, ee, cb, ef, eg, lX, gl, gm, lY, lZ, W, l5, l6, cc, l7, l8 int32
	var gn, l9, ma, mb, mc, md, me, mf, eh, ei, ej, mg, mh, mi, mj, mk int32
	var ml, R, mm, mn, mo, mp, mq, d, h, ek, el, a5, gp, em, en, eo int32
	var mr, ms, cd, gq, gr, gs, a6, mt, gt, a7, a8, mu, gu, mv, mw, mx int32
	var gv, gw, my, ep, eq, gx, er, mz, es, gy, gz, mA, gA, gB, gC, gD int32
	var f, g, y, e, et, D, C, ce, eu, O, cf, mB, ev, gE, mC, mD int32
	var mE, mF, mG, mH, mI, cg, gF, ch, ew, mJ, gG, mK, gH, ci, ex, ey int32
	var gI, mL, mM, mN, mO, mP, mQ, mR, cj, ez, gJ, gK, gL, mS, gM, eA int32
	var ck, gN, gO, eB, cl, S, X, mT, gP, eC, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, cm, m2, m3, m4, m5, m6, m7, m8, m9, gQ, gR, na, nb, gS int32
	var nc, nd, ne, nf, ng, nh, gT, ni, nj, nk, nl, nm, gU, nn, G, no int32
	var np, cn, gV, gW, aA, a9, nq, nr, co, ns, nt, nu, eD, nv, gX, nw int32
	var nx, cp, ba, ny, nz, nA, eE, nB, cq, nC, nD, nE, eF, nF, nG, gY int32
	var eG, gZ, g0, g1, g2, H, nH, g3, g4, g5, nI, g6, nJ, eH, cr, nK int32
	var cs, nL, nM, nN, nO, nP, ct, nQ, nR, nS, nT, bb, g7, g8, g9, nU int32
	var nV, nW, nX, nY, nZ, n0, eI, n1, n2, ha, n3, cu, cv, eJ, n4, hb int32
	var n5, n6, af, n7, eK, n8, eL, n9, oa, hc, ob, oc, od, oe, hd, he int32
	var hf, of, og, oh, oi, oj, ok, cw, ol, om, on, hg, oo, B, op, eM int32
	var oq, or, hh, hi, bc, Y, J, os, ot, ou, ov, ow, ox, cx, oy, cy int32
	var oz, hj, hk, hl, oA, oB, hm, oC, oD, hn, bd, be, cz, cA, oE, ho int32
	var oF, oG, eN, oH, hp, hq, bf, hr, oI, oJ, oK, cB, cC, cD, oL, hs int32
	var oM, oN, bg, oO, ht, hu, oP, oQ, cE, cF, eO, oR, hv, oS, oT, ag int32
	var oU, hw, hx, hy, hz, hA, oV, oW, hB, oX, oY, cG, cH, cI, eP, oZ int32
	var hC, hD, o0, o1, hE, hF, hG, aB, eQ, o2, eR, hH, hI, bh, eS, bi int32
	var o3, o4, o5, o6, bj, bk, cJ, o7, hJ, o8, o9, eT, pa, hK, eU, eV int32
	var eW, bl, eX, eY, pb, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, T int32
	var U, hV, A, z, ah, pc, hW, bm, cK, pd, aC, pe, pf, pg, hX, ph int32
	var pi, pj, cL, pk, pl, pm, bn, pn, hY, po, pp, pq, pr, ps, pt, pu int32
	var pv, eZ, pw, px, py, pz, pA, pB, pC, hZ, pD, pE, e0, h0, cM, pF int32
	var h1, pG, pH, h2, pI, pJ, pK, pL, pM, pN, h3, pO, pP, pQ, pR, pS int32
	var e1, pT, e2, pU, h4, cN, pV, h5, pW, pX, aD, pY, h6, h7, h8, cO int32
	var pZ, cP, p0, p1, p2, h9, ia, ib, Z, p3, cQ, e3, cR, cS, cT, p4 int32
	var ic, id, ie, p5, p6, ig, p7, p8, ih, bo, bp, cU, cV, p9, ii, qa int32
	var qb, e4, qc, ij, ik, bq, il, qd, qe, qf, cW, cX, cY, qg, im, qh int32
	var qi, br, qj, in, io, qk, ql, cZ, c0, e5, qm, ip, qn, qo, ai, qp int32
	var iq, ir, is, it, iu, qq, qr, iv, qs, qt, c1, c2, c3, e6, qu, iw int32
	var ix, qv, qw, iy, iz, iA, aE, e7, qx, iB, iC, iD, iE, bs, aF, bt int32
	var aG, qy, c4, qz, c5, qA, iF, iG, iH, qB, qC, iI, qD, qE, iJ, bu int32
	var bv, c6, c7, qF, iK, qG, qH, e8, qI, iL, iM, bw, iN, qJ, qK, qL int32
	var c8, c9, da, qM, iO, qN, qO, bx, qP, iP, iQ, qQ, qR, db, dc, e9 int32
	var qS, iR, qT, qU, aj, qV, iS, iT, iU, iV, iW, qW, qX, iX, qY, qZ int32
	var dd, de, df, fa, q0, iY, iZ, q1, q2, i0, i1, i2, by, i3, q3, i4 int32
	var i5, i6, i7, i8, i9, dg, ja, jb, q4, jc, jd, q5, je, dh, V, di int32
	var bz, q6, q7, dj, fb, jf, jg, q8, q9, jh, fc, fd, ji, ra, jj, jk int32
	var jl, bA, bB, aH, ak, rb, rc, dk, rd, re, rf, fe, rg, bC, ff, rh int32
	var dl, ri, rj, rk, dm, dn, do, dp, rl, jm, rm, rn, aI, ro, jn, jo int32
	var jp, aJ, aK, K, fg, bD, rp, bE, rq, rr, dq, rs, rt, ru, fh, rv int32
	var bF, fi, rw, rx, ry, dr, ds, dt, rz, jq, rA, rB, bG, rC, jr, js int32
	var rD, rE, du, bH, aL, aM, rF, bI, rG, jt, rH, rI, fj, rJ, fk, dv int32
	var rK, ju, rL, rM, jv, jw, bJ, rN, jx, jy, jz, fl, dw, dx, rO, rP int32
	var rQ, jA, rR, rS, rT, dy, dz, rU, jB, jC, rV, rW, bK, rX, jD, jE int32
	var jF, jG, jH, aN, aO, aP, aQ, aR, rY, jI, jJ, fm, fn, fo, fp, rZ int32
	var jK, r0, fq, jL, fr, jM, jN, jO, bL, al, P, am, dA, aS, an, r1 int32
	var dB, r2, jP, jQ, fs, r3, r4, jR, r5, jS, jT, bM, bN, dC, dD, dE int32
	var r6, jU, r7, r8, ft, r9, aa, jV, jW, jX, jY, sa, jZ, sb, j0, dF int32
	var aT, dG, fu, dH, sc, j1, sd, se, aU, sf, fv, fw, sg, sh, dI, bO int32
	var fx, ao, si, j2, sj, sk, ab, sl, j3, fy, sm, sn, so, sp, dJ, dK int32
	var dL, fz, sq, j4, j5, sr, ss, j6, j7, j8, j9, ka, kb, kc, aV, st int32
	var kd, ke, L, ap, I, fA, fB, fC, aq, ac, ar, as, su, sv, sw, dM int32
	var dN, dO, sx, kf, sy, sz, bP, sA, fD, sB, sC, dP, fE, dQ, sD, kg int32
	var sE, sF, bQ, sG, kh, sH, sI, dR, dS, dT, sJ, ki, sK, sL, bR, sM int32
	var fF, sN, sO, dU, fG, dV, sP, kj, kk, sQ, sR, kl, fH, fI, bS, km int32
	var kn, bT, fJ, aW, bU, fK, sS, fL, dW, ko, sT, fM, fN, sU, sV, fO int32
	var sW, kp, dX, dY, sX, kq, dZ, d0, sY, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, sZ, s0, s1, s2, s3, s4, F, s5, s6 int32
	var s7 int32
	_ = oa
	N = 0
	kr = m.G1
	if kr == 2 {
		goto y
	}
	at = l0
	au = l1
	ad = l2
	bV = l3
	aX = l4
	fP = N
	av = N
	d1 = N
	aw = N
	fQ = N
	fR = N
	fS = N
	ax = N
	ay = N
z:
	kK = m.G1
	if kK == 2 {
		goto A
	}
	i = N
B:
	kR = m.G1
	if kR == 0 {
		goto C
	}
	bW = fP
	c = fQ
	aY = fS
D:
	kT = m.G1
	if kT == 0 {
		goto E
	}
	bZ = ad
	d3 = bV
	d4 = aX
	d5 = bW
	d6 = d1
	b0 = fR
	b1 = aY
F:
	kV = m.G1
	f0 = 0
	if base.B2i32(kV == f0)|base.B2i32(i == f0) != 0 {
		goto G
	}
	aZ = at
H:
	kY = m.G1
	if kY == 0 {
		goto I
	}
	a0 = aZ
	d7 = bZ
	b2 = d3
	b3 = d4
	b4 = d5
	ae = d6
	a1 = b0
	b5 = b1
J:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(i == 1) != 0 {
		goto K
	}
	d9 = au
L:
	lw = m.G1
	if lw == 0 {
		goto M
	}
	b7 = d9
	b8 = d7
N:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
P:
	mq = m.G1
	if mq == 0 {
		goto Q
	}
	d = a0
	h = b7
	ek = b8
	el = b2
	a5 = b3
	gp = b4
	em = ae
	en = a1
	eo = b5
R:
	mr = m.G1
	ms = m.G1
	if ms != 0 {
		goto S
	}
	cd = base.B2i32(a5 == 0)
T:
	if cd != 0 {
		goto U
	}
	gq = 1
V:
	if gq != 0 {
		goto W
	}
	es = ek
	gy = en
	gz = eo
X:
	mA = m.G1
	if mA == 0 {
		goto Y
	}
	gB = a5
	gC = av
	gD = em
	f = ax
Z:
	g = es
	y = el
	e = gB
	et = cd
	D = gC
	C = gD
	ce = aw
	eu = gy
	O = gz
	cf = ay
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = m.G1
	if mB == 0 {
		goto aa
	}
	ch = et
	ew = eu
ab:
	mJ = m.G1
	if mJ == 0 {
		goto ac
	}
	eB = ch
	cl = ce
	S = ew
	X = cf
ad:
	mT = m.G1
	if mT|eB == 0 {
		goto ae
	}
	eC = eB
af:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
	G = eC
ah:
	no = m.G1
	np = m.G1
	if np != 0 {
		goto ai
	}
	cn = base.B2i32(S == 0)
aj:
	if cn != 0 {
		goto ak
	}
	gV = 1
al:
	if gV != 0 {
		goto am
	}
	g1 = cn
	g2 = S
	H = O
an:
	nH = m.G1
	if nH == 0 {
		goto ao
	}
	eH = g1
	cr = g2
ap:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	B = cr
ar:
	op = m.G1
	if op == 0 {
		goto as
	}
	bc = G
	Y = eH
	J = X
at:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	ou = m.G1
	if ou == 0 {
		goto aw
	}
ax:
	ov = m.G1
	if base.B2i32(ov == 0)|base.B2i32(i == 10) != 0 {
		goto ay
	}
az:
	ox = m.G1
	if ox != 0 {
		goto aA
	}
	cx = base.B2i32(C == 0)
aB:
	oy = m.G1
	if oy == 0 {
		goto aC
	}
	cy = cx
aD:
	oz = m.G1
	if oz == 0 {
		goto aE
	}
	bd = cy
	be = D
	cz = C
	cA = Y
aF:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(i == 11) != 0 {
		goto aG
	}
	eN = cz
aH:
	oH = m.G1
	if oH == 0 {
		hF = bd
		hG = be
		aB = eN
		eQ = cA
		goto aI
	}
	hp = bd
	hq = be
	bf = eN
	hr = cA
aJ:
	oI = m.G1
	if oI == 0 {
		goto aK
	}
	cB = hp
	cC = hq
	cD = hr
aL:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(i == 12) != 0 {
		goto aM
	}
	bg = cC
aN:
	oO = m.G1
	if oO == 0 {
		goto aO
	}
	cE = cB
	cF = bg
	eO = cD
aP:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(i == 13) != 0 {
		goto aQ
	}
	ag = cF
aR:
	oU = m.G1
	if oU == 0 {
		goto aS
	}
	cG = cE
	cH = ag
	cI = bf
	eP = eO
aT:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(i == 14) != 0 {
		goto aU
	}
	hE = cI
aV:
	hF = cG
	hG = cH
	aB = hE
	eQ = eP
aI:
	o2 = m.G1
	if o2 == 0 {
		goto aW
	}
	hI = hF
	bh = hG
	eS = aB
	bi = eQ
aX:
	o3 = m.G1
	if o3 == 0 {
		goto aY
	}
	bj = hI
	bk = bh
	cJ = eS
aZ:
	o7 = m.G1
	if base.B2i32(o7 == 0)|base.B2i32(i == 15) != 0 {
		goto a0
	}
	eT = cJ
a1:
	pa = m.G1
	if pa == 0 {
		fH = g
		fI = y
		bS = e
		km = bj
		kn = bk
		bT = eT
		fJ = bi
		aW = B
		bU = H
		fK = J
		goto a2
	}
	hK = bj
	eU = bk
	eV = eT
	eW = bi
	bl = B
	eX = H
	eY = J
a3:
	pb = m.G1
	if pb == 0 {
		goto a4
	}
	hM = hK
a5:
	hN = hM
	hO = eU
	hP = eV
	hQ = eW
	hR = bl
	hS = eX
	hT = eY
a6:
	hU = hN
	T = hO
	U = hP
	hV = hQ
	A = hR
	z = hS
	ah = hT
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = m.G1
	if pc == 0 {
		goto a8
	}
	bm = hU
	cK = hV
a9:
	pd = m.G1
	if pd == 0 {
		goto ba
	}
	aC = cK
bb:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(i == 16) != 0 {
		goto bc
	}
	hX = bm
bd:
	ph = m.G1
	if ph == 0 {
		goto be
	}
	cL = hX
bf:
	pk = m.G1
	if pk == 0 {
		goto bg
	}
	bn = cL
bh:
	pn = m.G1
	if bn != 0 {
		goto bi
	}
	hY = 1
bj:
	if hY != 0 {
		goto bk
	}
	cN = bn
bl:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(i == 18) != 0 {
		goto bm
	}
	aD = cN
bn:
	pY = m.G1
	if pY == 0 {
		goto bo
	}
	cO = aD
bp:
	pZ = m.G1
	if pZ != 0 {
		goto bq
	}
	cP = c + 256
br:
	p0 = m.G1
	if base.B2i32(p0 == 0)|base.B2i32(i == 19) != 0 {
		goto bs
	}
	h9 = cO
bt:
	ia = h9
	ib = cP
	Z = ah
bu:
	p3 = m.G1
	if p3 == 0 {
		goto bv
	}
	cR = ia
	cS = T
	cT = ib
bw:
	p4 = m.G1
	if p4 == 0 {
		goto bx
	}
	bo = cR
	bp = cS
	cU = U
	cV = cT
by:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(i == 20) != 0 {
		goto bz
	}
	e4 = cU
bA:
	qc = m.G1
	if qc == 0 {
		iz = bo
		iA = bp
		aE = e4
		e7 = cV
		goto bB
	}
	ij = bo
	ik = bp
	bq = e4
	il = cV
bC:
	qd = m.G1
	if qd == 0 {
		goto bD
	}
	cW = ij
	cX = ik
	cY = il
bE:
	qg = m.G1
	if base.B2i32(qg == 0)|base.B2i32(i == 21) != 0 {
		goto bF
	}
	br = cX
bG:
	qj = m.G1
	if qj == 0 {
		goto bH
	}
	cZ = cW
	c0 = br
	e5 = cY
bI:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(i == 22) != 0 {
		goto bJ
	}
	ai = c0
bK:
	qp = m.G1
	if qp == 0 {
		goto bL
	}
	c1 = cZ
	c2 = ai
	c3 = bq
	e6 = e5
bM:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(i == 23) != 0 {
		goto bN
	}
	iy = c3
bO:
	iz = c1
	iA = c2
	aE = iy
	e7 = e6
bB:
	qx = m.G1
	if qx == 0 {
		goto bP
	}
	iE = iz
	bs = iA
	aF = aE
	bt = e7
	aG = Z
bQ:
	qy = m.G1
	if qy != 0 {
		goto bR
	}
	c4 = base.B2i32(aF == 0)
bS:
	qz = m.G1
	if qz == 0 {
		goto bT
	}
	c5 = c4
bU:
	qA = m.G1
	if qA == 0 {
		goto bV
	}
	bu = c5
	bv = bs
	c6 = aF
	c7 = bt
bW:
	qF = m.G1
	if base.B2i32(qF == 0)|base.B2i32(i == 24) != 0 {
		goto bX
	}
	e8 = c6
bY:
	qI = m.G1
	if qI == 0 {
		i1 = bu
		i2 = bv
		by = e8
		i3 = c7
		goto bZ
	}
	iL = bu
	iM = bv
	bw = e8
	iN = c7
b0:
	qJ = m.G1
	if qJ == 0 {
		goto b1
	}
	c8 = iL
	c9 = iM
	da = iN
b2:
	qM = m.G1
	if base.B2i32(qM == 0)|base.B2i32(i == 25) != 0 {
		goto b3
	}
	bx = c9
b4:
	qP = m.G1
	if qP == 0 {
		goto b5
	}
	db = c8
	dc = bx
	e9 = da
b6:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(i == 26) != 0 {
		goto b7
	}
	aj = dc
b8:
	qV = m.G1
	if qV == 0 {
		goto b9
	}
	dd = db
	de = aj
	df = bw
	fa = e9
ca:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(i == 27) != 0 {
		goto cb
	}
	i0 = df
cc:
	i1 = dd
	i2 = de
	by = i0
	i3 = fa
bZ:
	q3 = m.G1
	if q3 == 0 {
		goto cd
	}
	i7 = i1
	i8 = i2
ce:
	i9 = i7
	dg = i8
	ja = by
	jb = i3
cf:
	q4 = m.G1
	if q4 == 0 {
		goto cg
	}
	dh = i9
	V = ja
	di = jb
	bz = aG
ch:
	q6 = m.G1
	if q6 == 0 {
		goto ci
	}
	bA = dh
	bB = dg
	aH = di
	ak = bz
cj:
	rb = m.G1
	if rb == 0 {
		goto ck
	}
	dk = bB
cl:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(i == 28) != 0 {
		goto cm
	}
	fe = bA
cn:
	rg = m.G1
	if rg == 0 {
		aN = fe
		aO = dk
		aP = V
		aQ = aH
		aR = ak
		goto b
	}
	bC = fe
	ff = dk
l:
	rh = m.G1
	if rh == 0 {
		goto co
	}
	dm = bC
	dn = ff
	do = V
	dp = aH
cp:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(i == 29) != 0 {
		goto cq
	}
	aI = do
cr:
	ro = m.G1
	if ro == 0 {
		goto cs
	}
	aJ = dm
	aK = dn
	K = aI
	fg = dp
	bD = ak
m:
	rp = m.G1
	if rp != 0 {
		goto ct
	}
	bE = base.B2i32(y == 0)
cu:
	rq = m.G1
	if rq == 0 {
		goto cv
	}
	dq = aK
cw:
	rs = m.G1
	if base.B2i32(rs == 0)|base.B2i32(i == 30) != 0 {
		goto cx
	}
	fh = aJ
cy:
	rv = m.G1
	if rv == 0 {
		aN = fh
		aO = dq
		aP = K
		aQ = bE
		aR = bD
		goto b
	}
	bF = fh
	fi = dq
n:
	rw = m.G1
	if rw == 0 {
		goto cz
	}
	dr = fi
	ds = bE
	dt = bD
cA:
	rz = m.G1
	if base.B2i32(rz == 0)|base.B2i32(i == 31) != 0 {
		goto cB
	}
	bG = dr
cC:
	rC = m.G1
	if rC == 0 {
		goto cD
	}
	du = bF
	bH = bG
	aL = ds
	aM = dt
cE:
	rF = m.G1
	if rF == 0 {
		goto cF
	}
	bI = du
cG:
	rG = m.G1
	if base.B2i32(rG == 0)|base.B2i32(i == 32) != 0 {
		goto cH
	}
	fj = bH
cI:
	rJ = m.G1
	if rJ == 0 {
		jw = bI
		bJ = fj
		goto cJ
	}
	fk = bI
	dv = fj
cK:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(i == 33) != 0 {
		goto cL
	}
	jv = dv
cM:
	jw = fk
	bJ = jv
cJ:
	rN = m.G1
	if rN == 0 {
		goto cN
	}
	fl = jw
	dw = bJ
	dx = aL
cO:
	rO = m.G1
	if base.B2i32(rO == 0)|base.B2i32(i == 34) != 0 {
		goto cP
	}
	jA = fl
cQ:
	rR = m.G1
	if rR == 0 {
		goto cR
	}
	dy = jA
	dz = K
cS:
	rU = m.G1
	if base.B2i32(rU == 0)|base.B2i32(i == 35) != 0 {
		goto cT
	}
	bK = dz
cU:
	rX = m.G1
	if rX == 0 {
		goto cV
	}
	jG = dy
	jH = dx
cW:
	aN = jG
	aO = dw
	aP = bK
	aQ = jH
	aR = aM
b:
	rY = m.G1
	if rY != 0 {
		goto cX
	}
	jI = 0
cY:
	jJ = aN
	fm = aO
	fn = aQ
	fo = aR
	fp = jI
cZ:
	rZ = m.G1
	if rZ == 0 {
		goto c0
	}
	jM = jJ
	jN = A
	jO = z
c1:
	bL = jM
	al = fm
	P = fp
	am = fn
	dA = jN
	aS = jO
	an = fo
c2:
	r1 = m.G1
	if r1 == 0 {
		goto c3
	}
	dB = y
c4:
	r2 = m.G1
	if r2 == 0 {
		goto c5
	}
	bM = g
	bN = dB
	dC = e
	dD = dA
	dE = aS
c6:
	r6 = m.G1
	if base.B2i32(r6 == 0)|base.B2i32(i == 36) != 0 {
		goto c7
	}
	ft = dE
c8:
	r9 = m.G1
	if r9 == 0 {
		j7 = bM
		j8 = bN
		j9 = dC
		ka = bL
		kb = al
		kc = dD
		aV = ft
		goto c9
	}
	aa = bM
	jV = bN
	jW = dC
	jX = dD
	jY = ft
da:
	sa = m.G1
	if sa == 0 {
		goto db
	}
	dF = jV
	aT = jW
	dG = bL
	fu = jX
	dH = jY
dc:
	sc = m.G1
	if base.B2i32(sc == 0)|base.B2i32(i == 37) != 0 {
		goto dd
	}
	aU = dH
de:
	sf = m.G1
	if sf == 0 {
		goto df
	}
	dI = dF
	bO = dG
	fx = al
	ao = fu
dg:
	si = m.G1
	if base.B2i32(si == 0)|base.B2i32(i == 38) != 0 {
		goto dh
	}
	ab = aU
di:
	sl = m.G1
	if sl == 0 {
		goto dj
	}
	dJ = aa
	dK = dI
	dL = aT
	fz = fx
dk:
	sq = m.G1
	if base.B2i32(sq == 0)|base.B2i32(i == 39) != 0 {
		goto dl
	}
	j6 = ab
dm:
	j7 = dJ
	j8 = dK
	j9 = dL
	ka = bO
	kb = fz
	kc = ao
	aV = j6
c9:
	st = m.G1
	if st == 0 {
		goto dn
	}
	L = j7
	ap = j8
	I = j9
	fA = ka
	fB = kb
	fC = P
	aq = am
	ac = kc
	ar = aV
	as = an
o:
	su = m.G1
	if su == 0 {
		goto do
	}
	dM = fA
	dN = fB
	dO = fC
dp:
	sx = m.G1
	if base.B2i32(sx == 0)|base.B2i32(i == 40) != 0 {
		goto dq
	}
	bP = dO
dr:
	sA = m.G1
	if sA == 0 {
		goto ds
	}
	dP = dM
	fE = dN
	dQ = bP
dt:
	sD = m.G1
	if base.B2i32(sD == 0)|base.B2i32(i == 41) != 0 {
		goto du
	}
	bQ = dQ
dv:
	sG = m.G1
	if sG == 0 {
		goto dw
	}
	dR = dP
	dS = fE
	dT = bQ
dx:
	sJ = m.G1
	if base.B2i32(sJ == 0)|base.B2i32(i == 42) != 0 {
		goto dy
	}
	bR = dT
dz:
	sM = m.G1
	if sM == 0 {
		goto dA
	}
	dU = dR
	fG = dS
	dV = bR
dB:
	sP = m.G1
	if base.B2i32(sP == 0)|base.B2i32(i == 43) != 0 {
		goto dC
	}
	kl = dV
dD:
	fH = L
	fI = ap
	bS = I
	km = dU
	kn = fG
	bT = kl
	fJ = aq
	aW = ac
	bU = ar
	fK = as
a2:
	sS = m.G1
	if sS == 0 {
		goto dE
	}
	dW = km
	ko = kn
dF:
	sT = m.G1
	if sT == 0 {
		goto dG
	}
	fN = dW
dH:
	sU = m.G1
	if base.B2i32(sU == 0)|base.B2i32(i == 44) != 0 {
		goto dI
	}
dJ:
	fO = fN
p:
	sW = m.G1
	if sW == 0 {
		goto dK
	}
dL:
	dX = c
	dY = bU
c:
	sX = m.G1
	if sX != 0 {
		goto dM
	}
	kq = 1
dN:
	dZ = dX
	d0 = kq
d:
	sY = m.G1
	if sY == 0 {
		goto dO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 56
	kv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(E)))
	kx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(E)+12))
	kz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	kA = *(*int32)(unsafe.Add(a, uint32(E)+20))
	kB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	kC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	kD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	kE = *(*int32)(unsafe.Add(a, uint32(E)+36))
	kF = *(*int32)(unsafe.Add(a, uint32(E)+40))
	kG = *(*int32)(unsafe.Add(a, uint32(E)+44))
	kH = *(*int32)(unsafe.Add(a, uint32(E)+48))
	kI = *(*int32)(unsafe.Add(a, uint32(E)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = kw
	au = kJ
	ad = kx
	bV = ky
	aX = kz
	fP = kA
	av = kB
	d1 = kC
	aw = kD
	fQ = kE
	fR = kF
	fS = kG
	ax = kH
	ay = kI
	goto z
a:
	sZ = m.G2
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(s0))) = x
	s1 = m.G2
	s2 = m.G2
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	*(*int32)(unsafe.Add(a, uint32(s1))) = s3 + 4
	s4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = w
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 56
	m.StepsLeft = b
	return 0
A:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 4
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	i = kQ
	goto B
C:
	kS = m.G0
	fT = kS - 272
	m.G0 = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	bW = base.B2i32(fU == 0)
	c = fT
	aY = fU
	goto D
E:
	if bW != 0 {
		fV = bW
		fW = d1
		goto dP
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	bX = int32(uint32(d2)>>8) & 127
	bY = bX - 43
	switch bY {
	case 0:
		d = at
		h = au
		ek = ad
		el = bV
		a5 = aX
		gp = bY
		em = bX
		en = d2
		eo = aY
		goto R
	case 1:
		fV = bY
		fW = bX
	default:
		a0 = at
		d7 = ad
		b2 = bV
		b3 = aX
		b4 = bY
		ae = bX
		a1 = d2
		b5 = aY
		goto J
	}
dP:
	fX = 0
	if aX != 0 {
		dZ = c
		d0 = fX
		goto d
	}
	fY = ad + 20
	kU = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	bZ = fZ >> 15
	d3 = fY
	d4 = fZ
	d5 = fV
	d6 = fW
	b0 = kU
	b1 = fX
	goto F
G:
	f1 = 1
	m.StepsLeft = b - 1
	kW = Fn2247(m, at, bZ, b0, 37, f1, c)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == f1 {
		j = at
		k = au
		l = bZ
		n = d3
		o = d4
		p = d5
		q = av
		r = d6
		s = aw
		t = b0
		u = b1
		v = ax
		w = ay
		x = 0
		goto a
	}
	aZ = kW
	goto H
I:
	f2 = au + 12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(aZ+8))) = f3
	*(*int32)(unsafe.Add(a, uint32(f2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(f3+4))) = aZ
	dZ = c
	d0 = b1
	goto d
K:
	d8 = 0
	k0 = m.G1
	if k0 == 2 {
		goto dQ
	}
	f5 = d8
	f6 = d8
dR:
	k7 = m.G1
	if k7 == 2 {
		goto dS
	}
	f7 = d8
dT:
	le = m.G1
	if le == 0 {
		goto dU
	}
	b6 = f5
	a2 = f6
dV:
	lh = m.G1
	if lh == 0 {
		goto dW
	}
dX:
	li = m.G1
	ga = 0
	if base.B2i32(li == ga)|base.B2i32(f7 == ga) != 0 {
		goto dY
	}
dZ:
	lk = m.G1
	if lk == 0 {
		goto d0
	}
d1:
	ll = m.G1
	if ll == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gd = 1
	lv = m.G1
	if lv == gd {
		j = a0
		k = au
		l = d7
		n = b2
		o = b3
		p = b4
		q = av
		r = ae
		s = aw
		t = a1
		u = b5
		v = ax
		w = ay
		x = gd
		goto a
	}
	d9 = gc
	goto L
dQ:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 8
	k4 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = k6
	f6 = k5
	goto dR
d3:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = 0
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = a2
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = b6
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 8
	gc = 0
	goto q
dS:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	f7 = ld
	goto dT
dU:
	lf = m.G0
	f8 = lf - 16
	m.G0 = f8
	if uint32(ae) <= 111 {
		goto d4
	}
	f9 = 0
d5:
	b6 = f9
	a2 = f8
	goto dV
d4:
	lg = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[29])))
	f9 = lg
	goto d5
dW:
	if b6 != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, a2)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		goto d3
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	m.G0 = a2 + 16
	gc = b6
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d9
	b7 = a1 >> 15
	b8 = c + 16
	goto N
O:
	az = 0
	ly = m.G1
	if ly == 2 {
		goto d6
	}
	a3 = a0
	b9 = b7
	ea = 16800392
	a4 = b8
	ge = az
	gf = az
	gg = az
	gh = az
	gi = az
d7:
	lM = m.G1
	if lM == 2 {
		goto d8
	}
	ca = az
d9:
	lT = m.G1
	if lT == 0 {
		goto ea
	}
	ed = ge
	ee = gf
	cb = gg
	ef = gh
	eg = gi
eb:
	lX = m.G1
	gl = 0
	if base.B2i32(lX == gl)|base.B2i32(ca == gl) != 0 {
		goto ec
	}
	W = a4
ed:
	l5 = m.G1
	if l5 == 0 {
		goto ee
	}
	cc = b9
ef:
	l7 = m.G1
	if l7 == 0 {
		goto eg
	}
eh:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(ca == 1) != 0 {
		goto ei
	}
e:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(ca == 2) != 0 {
		goto ej
	}
ek:
	mc = m.G1
	if mc == 0 {
		goto f
	}
el:
	md = m.G1
	if md == 0 {
		goto em
	}
f:
	mf = m.G1
	if mf == 0 {
		goto en
	}
r:
	mp = m.G1
	if mp == 1 {
		j = a0
		k = b7
		l = b8
		n = b2
		o = b3
		p = b4
		q = av
		r = ae
		s = aw
		t = a1
		u = b5
		v = ax
		w = ay
		x = 2
		goto a
	}
	goto P
d6:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 36
	lC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(Q)))
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	lH = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	lJ = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	lK = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	lL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a3 = lD
	b9 = lL
	ea = lE
	a4 = lF
	ge = lG
	gf = lH
	gg = lI
	gh = lJ
	gi = lK
	goto d7
g:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = ej
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ei
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = ee
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cb
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ef
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = eg
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 36
	goto r
d8:
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP - 4
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	ca = lS
	goto d9
ea:
	lU = m.G0
	eb = lU - 16
	m.G0 = eb
	gj = a3 + 12
	lV = *(*int32)(unsafe.Add(a, uint32(gj)))
	ec = *(*int32)(unsafe.Add(a, uint32(lV)))
	m.StepsLeft = b - 1
	lW = Fn2448(m, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = a4
	if ec != 6 {
		goto eo
	}
	gk = 0
ep:
	ed = ec
	ee = eb
	cb = gj
	ef = gk
	eg = lW
	goto eb
eo:
	gk = ec
	goto ep
ec:
	gm = 0
	m.StepsLeft = b - 1
	lY = Fn1015(m, ef, eg, b9, -1, gm, ea, a4)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		eh = b9
		ei = a4
		ej = gm
		goto g
	}
	W = lY
	goto ed
ee:
	switch ed {
	case 0:
		goto el
	default:
		goto f
	case 2:
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = W
	cc = base.B2i32(W == 0)
	goto ef
eg:
	if cc != 0 {
		goto e
	}
	if W&3 != 0 {
		goto e
	}
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn1499(m, a3, W)
	a = m.M
	b = m.StepsLeft
	gn = 1
	l9 = m.G1
	if l9 == gn {
		eh = cc
		ei = W
		ej = gn
		goto g
	}
	goto e
ej:
	m.StepsLeft = b - 1
	Fn1170(m, W)
	a = m.M
	b = m.StepsLeft
	mb = m.G1
	if mb == 1 {
		eh = cc
		ei = W
		ej = 2
		goto g
	}
	goto ek
em:
	me = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(me))) = 6
	goto f
en:
	m.G0 = ee + 16
	goto r
Q:
	dZ = c
	d0 = -1
	goto d
S:
	cd = gp
	goto T
U:
	gq = mr
	goto V
W:
	gr = ek
	gs = en
	a6 = eo
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = m.G1
	if mt == 0 {
		goto er
	}
	a7 = gr
	a8 = gs
es:
	mu = m.G1
	if a7 != 0 {
		goto et
	}
	gu = 1
eu:
	if gu != 0 {
		goto ev
	}
	gw = a7
ew:
	my = m.G1
	if my == 0 {
		goto ex
	}
	gx = gw
	er = a6
ey:
	mz = m.G1
	if mz == 0 {
		dX = c
		dY = er
		goto c
	}
	es = gx
	gy = a8
	gz = er
	goto X
er:
	gt = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	a7 = base.B2i32(gt == 0)
	a8 = gt
	goto es
et:
	gu = mu
	goto eu
ev:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(i == 3) != 0 {
		goto ez
	}
	gv = a7
eA:
	gw = gv
	goto ew
ez:
	m.StepsLeft = b - 1
	mw = Fn2254(m, d, h, a8, a5)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		j = d
		k = h
		l = a7
		n = el
		o = a5
		p = cd
		q = av
		r = em
		s = aw
		t = a8
		u = a6
		v = ax
		w = ay
		x = 3
		goto a
	}
	gv = mw
	goto eA
ex:
	ep = a6 + 32
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if eq != 0 {
		gr = ep
		gs = a8
		a6 = eq
		goto eq
	}
	gx = ep
	er = eq
	goto ey
Y:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = gA
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = c + 256
	gB = h + 12
	gC = 1
	gD = gA
	f = es + 20
	goto Z
aa:
	ev = 0
	gE = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if gE == ev {
		cg = ev
		goto h
	}
	mC = *(*int32)(unsafe.Add(a, uint32(gE)))
	switch int32(uint32(mC)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 51, 52:
		goto eB
	default:
		cg = ev
	}
h:
	gF = cg
eC:
	ch = base.B2i32(gF == 0)
	ew = 1
	goto ab
eB:
	mD = *(*int32)(unsafe.Add(a, uint32(O+32)))
	mE = *(*int32)(unsafe.Add(a, uint32(mD+24)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	switch int32(uint32(mF)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cg = 1
		goto h
	case 4, 51:
		goto eD
	default:
	}
	cg = 0
	goto h
eD:
	mG = *(*int32)(unsafe.Add(a, uint32(d+12)))
	mH = *(*int32)(unsafe.Add(a, uint32(mG+76)))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(mH))))
	gF = base.B2i32(mI&192 == 64)
	goto eC
ac:
	if ch != 0 {
		hN = ch
		hO = D
		hP = C
		hQ = ce
		hR = ew
		hS = O
		hT = cf
		goto a6
	}
	gG = 32
	mK = *(*int32)(unsafe.Add(a, uint32(O+gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(mK+gG)))
	if gH == 0 {
		goto eE
	}
	ci = gH
	ex = 1
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = 0
	gI = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	if gI == ey {
		cj = ey
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(gI)))
	switch int32(uint32(mL)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 36, 37, 38, 42, 50, 51, 52:
		goto eG
	default:
		cj = ey
	}
i:
	ez = cj
eH:
	gJ = base.B2i32(ez == 0)
	if ez == 0 {
		eA = ex
		ck = gJ
		goto s
	}
	gK = ex + 1
	gL = 32
	mS = *(*int32)(unsafe.Add(a, uint32(ci+gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(mS+gL)))
	if gM != 0 {
		ci = gM
		ex = gK
		goto eF
	}
	eA = gK
	ck = gJ
s:
	gN = 0
	gO = base.B2i32(C != gN)
	eB = base.B2i32(ck|(gO|base.B2i32(D == gN)) != 1)
	cl = gO
	S = eA
	X = ck
	goto ad
eE:
	eA = 1
	ck = 0
	goto s
eG:
	mM = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+24)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	switch int32(uint32(mO)>>8)&127 - 59 {
	case 0, 1, 2, 3, 9, 36, 37, 38, 42, 50, 52:
		cj = 1
		goto i
	case 4, 51:
		goto eI
	default:
	}
	cj = 0
	goto i
eI:
	mP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP+76)))
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mQ))))
	ez = base.B2i32(mR&192 == 64)
	goto eH
ae:
	gP = base.B2i32(S < 2048)
	if S < 2048 {
		hK = gP
		eU = D
		eV = C
		eW = cl
		bl = S
		eX = O
		eY = X
		goto a3
	}
	eC = gP
	goto af
ag:
	mV = m.G1
	if mV == 2 {
		goto eJ
	}
	cm = S
eK:
	m2 = m.G1
	m3 = m.G1
	if m3 == 2 {
		goto eL
	}
	gQ = 0
eM:
	if base.B2i32(m2 == 0)|base.B2i32(gQ == 0) != 0 {
		goto eN
	}
	gS = cm
eO:
	nc = m.G1
	if nc == 0 {
		goto eP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	nn = m.G1
	if nn == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = eC
		q = D
		r = C
		s = cl
		t = S
		u = O
		v = f
		w = X
		x = 4
		goto a
	}
	G = gU
	goto ah
eJ:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 4
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	cm = m1
	goto eK
eQ:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = gR
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	gT = 4
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + gT
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = cm
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + gT
	gU = 0
	goto t
eL:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	gQ = m9
	goto eM
eN:
	gR = 0
	m.StepsLeft = b - 1
	na = Fn169(m, gR, cm)
	a = m.M
	b = m.StepsLeft
	nb = m.G1
	if nb == 1 {
		goto eQ
	}
	gS = na
	goto eO
eP:
	gU = gS
	goto t
ai:
	cn = cl
	goto aj
ak:
	gV = no
	goto al
am:
	gW = cn
	aA = S
	a9 = O
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nq = m.G1
	if nq == 0 {
		goto eS
	}
	co = gW
eT:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(i == 5) != 0 {
		goto eU
	}
	eD = co
eV:
	nv = m.G1
	if nv == 0 {
		goto eW
	}
	cp = eD
	ba = a9
eX:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(i == 6) != 0 {
		goto eY
	}
	eE = cp
eZ:
	nB = m.G1
	if nB == 0 {
		goto e0
	}
	cq = eE
e1:
	nC = m.G1
	if base.B2i32(nC == 0)|base.B2i32(i == 7) != 0 {
		goto e2
	}
	eF = cq
e3:
	nF = m.G1
	if nF == 0 {
		goto e4
	}
	gZ = aA
	g0 = ba
e5:
	g1 = eF
	g2 = gZ
	H = g0
	goto an
eS:
	nr = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	co = nr
	goto eT
eU:
	m.StepsLeft = b - 1
	nt = Fn2333(m, co, d)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = co
		t = aA
		u = a9
		v = f
		w = X
		x = 5
		goto a
	}
	eD = nt
	goto eV
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = eD
	gX = a9 + 32
	nw = *(*int32)(unsafe.Add(a, uint32(gX)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+24)))
	cp = nx
	ba = gX
	goto eX
eY:
	m.StepsLeft = b - 1
	nz = Fn2333(m, cp, d)
	a = m.M
	b = m.StepsLeft
	nA = m.G1
	if nA == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = cp
		t = aA
		u = ba
		v = f
		w = X
		x = 6
		goto a
	}
	eE = nz
	goto eZ
e0:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = eE
	cq = c + 248
	goto e1
e2:
	m.StepsLeft = b - 1
	nD = Fn185(m, G, cq, 2)
	a = m.M
	b = m.StepsLeft
	nE = m.G1
	if nE == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = cq
		t = aA
		u = ba
		v = f
		w = X
		x = 7
		goto a
	}
	eF = nD
	goto e3
e4:
	nG = *(*int32)(unsafe.Add(a, uint32(ba)))
	gY = *(*int32)(unsafe.Add(a, uint32(nG+32)))
	eG = aA - 1
	if eG != 0 {
		gW = eF
		aA = eG
		a9 = gY
		goto eR
	}
	gZ = eG
	g0 = gY
	goto e5
ao:
	g3 = *(*int32)(unsafe.Add(a, uint32(G)))
	g4 = 0
	g5 = base.B2i32(g3&8192 == g4)
	if g5 == g4 {
		goto e6
	}
	nI = *(*int32)(unsafe.Add(a, uint32(G+8)))
	g6 = nI
e7:
	nJ = base.I32_div_s(g6, int32(2))
	eH = g5
	cr = nJ
	goto ap
e6:
	g6 = int32(uint32(g3)>>15) & 127
	goto e7
aq:
	cs = 0
	nL = m.G1
	if nL == 2 {
		goto e8
	}
	bb = cr
	g7 = cs
	g8 = cs
	g9 = cs
e9:
	nU = m.G1
	if nU == 2 {
		goto fa
	}
	eI = cs
fb:
	n1 = m.G1
	if n1 == 0 {
		goto fc
	}
	cu = g7
	cv = g8
	eJ = g9
fd:
	n4 = m.G1
	hb = 0
	if base.B2i32(n4 == hb)|base.B2i32(eI == hb) != 0 {
		goto fe
	}
	af = cu
ff:
	n7 = m.G1
	if n7 == 0 {
		goto fg
	}
	eK = cv
fh:
	n8 = m.G1
	if n8 == 0 {
		goto fi
	}
	eL = eK
fj:
	n9 = m.G1
	if base.B2i32(n9 == 0)|base.B2i32(eI == 1) != 0 {
		goto fk
	}
fl:
	oc = m.G1
	if oc == 0 {
		goto fm
	}
u:
	oe = m.G1
	if oe == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	oo = m.G1
	if oo == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = G
		q = D
		r = C
		s = eH
		t = cr
		u = H
		v = f
		w = X
		x = 8
		goto a
	}
	B = hg
	goto ar
e8:
	nM = m.G2
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nM))) = nO - 16
	nP = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(nP)))
	nQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	nR = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	nT = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	bb = nQ
	g7 = nT
	g8 = nR
	g9 = nS
	goto e9
w:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = hf
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bb
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = eJ
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 16
	hg = 0
	goto v
fa:
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX - 4
	nY = m.G2
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	eI = n0
	goto fb
fc:
	n2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if 4 < uint32(bb) {
		goto fo
	}
	ha = 48
fp:
	n3 = *(*int32)(unsafe.Add(a, _consts[9]))
	cu = n3
	cv = n2
	eJ = ha
	goto fd
fo:
	ha = 44
	goto fp
fe:
	m.StepsLeft = b - 1
	n5 = Fn1440(m, cu, cv, 8, eJ)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		hd = cu
		he = cv
		hf = 0
		goto w
	}
	af = n5
	goto ff
fg:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = 2
	eK = base.B2i32(uint32(bb) < 5)
	goto fh
fi:
	if eK != 0 {
		goto u
	}
	eL = af + 12
	goto fj
fk:
	m.StepsLeft = b - 1
	oa = Fn3934(m, eL, 17111240, bb)
	a = m.M
	b = m.StepsLeft
	hc = 1
	ob = m.G1
	if ob == hc {
		hd = af
		he = eL
		hf = hc
		goto w
	}
	goto fl
fm:
	od = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = od | 32768
	goto u
fn:
	hg = af
	goto v
as:
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	if eM&8192 != 0 {
		goto fq
	}
	oq = *(*int32)(unsafe.Add(a, uint32(G+16)))
	or = *(*int32)(unsafe.Add(a, uint32(G+8)))
	hh = oq
	hi = or
fr:
	bc = hi
	Y = hh
	J = eM
	goto at
fq:
	hh = G + 8
	hi = int32(uint32(eM)>>15) & 127
	goto fr
au:
	m.StepsLeft = b - 1
	Fn1686(m, bc, Y, B)
	a = m.M
	b = m.StepsLeft
	ot = m.G1
	if ot == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bc
		q = D
		r = C
		s = Y
		t = B
		u = H
		v = f
		w = J
		x = 9
		goto a
	}
	goto av
aw:
	if B == 0 {
		goto x
	}
	if B&3 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
x:
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4765(m, B)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bc
		q = D
		r = C
		s = Y
		t = B
		u = H
		v = f
		w = J
		x = 10
		goto a
	}
	goto az
aA:
	cx = bc
	goto aB
aC:
	if cx != 0 {
		hI = cx
		bh = D
		eS = C
		bi = Y
		goto aX
	}
	cy = base.B2i32(D == 0)
	goto aD
aE:
	if cy != 0 {
		hp = cy
		hq = D
		bf = C
		hr = Y
		goto aJ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if hj != 0 {
		goto fs
	}
	hm = Y
ft:
	oC = *(*int32)(unsafe.Add(a, uint32(f)))
	oD = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = C<<(uint(hn)%32) | hn
	bd = oD >> 15
	be = oC
	cz = c + 240
	cA = hm
	goto aF
fs:
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	hl = hk + 4
	*(*int32)(unsafe.Add(a, uint32(hl))) = hj
	oA = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(oB+8))) = hk
	hm = hl
	goto ft
aG:
	ho = 1
	m.StepsLeft = b - 1
	oF = Fn2247(m, d, bd, be, 37, ho, cz)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == ho {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bd
		q = be
		r = cz
		s = cA
		t = B
		u = H
		v = f
		w = J
		x = 11
		goto a
	}
	eN = oF
	goto aH
aK:
	oJ = *(*int32)(unsafe.Add(a, uint32(f)))
	oK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 3
	cB = oK >> 15
	cC = oJ
	cD = c + 224
	goto aL
aM:
	hs = 1
	m.StepsLeft = b - 1
	oM = Fn2247(m, d, cB, cC, 20, hs, cD)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == hs {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cB
		q = cC
		r = bf
		s = cD
		t = B
		u = H
		v = f
		w = J
		x = 12
		goto a
	}
	bg = oM
	goto aN
aO:
	ht = bg + 8
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	*(*int32)(unsafe.Add(a, uint32(hu+4))) = bg
	oP = *(*int32)(unsafe.Add(a, uint32(g)))
	oQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = oP >> 15
	cF = oQ
	eO = ht
	goto aP
aQ:
	hv = 0
	m.StepsLeft = b - 1
	oS = Fn2244(m, d, cE, cF, 42, hv, hv)
	a = m.M
	b = m.StepsLeft
	oT = m.G1
	if oT == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cE
		q = cF
		r = bf
		s = eO
		t = B
		u = H
		v = f
		w = J
		x = 13
		goto a
	}
	ag = oS
	goto aR
aS:
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(hw+4))) = ag
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = hw
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	hx = *(*int32)(unsafe.Add(a, uint32(c)+260))
	hy = 0
	hz = base.B2i32(hx == hy)
	if hz == hy {
		goto fu
	}
	hB = hz
fv:
	oX = *(*int32)(unsafe.Add(a, uint32(g)))
	oY = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = oX >> 15
	cH = oY
	cI = bf<<1 + 3
	eP = hB
	goto aT
fu:
	hA = ag + 4
	*(*int32)(unsafe.Add(a, uint32(hA))) = hx
	oV = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(oW+8))) = ag
	hB = hA
	goto fv
aU:
	hC = 0
	hD = 1
	m.StepsLeft = b - 1
	o0 = Fn2281(m, d, cG, cH, 166, cI, hC, hD, hC)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == hD {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cG
		q = cH
		r = cI
		s = eP
		t = B
		u = H
		v = f
		w = J
		x = 14
		goto a
	}
	hE = o0
	goto aV
aW:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(eR+4))) = aB
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = eR
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	hH = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = hH
	L = g
	ap = y
	I = e
	fA = hH
	fB = eR
	fC = aB
	aq = eQ
	ac = B
	ar = H
	as = J
	goto o
aY:
	o4 = base.B2i32(bh == 0)
	if bh == 0 {
		L = g
		ap = y
		I = e
		fA = o4
		fB = bh
		fC = eS
		aq = bi
		ac = B
		ar = H
		as = J
		goto o
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)))
	o6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = B
	bj = o6 >> 15
	bk = c + 208
	cJ = o5
	goto aZ
a0:
	hJ = 1
	m.StepsLeft = b - 1
	o8 = Fn2247(m, d, bj, cJ, 30, hJ, bk)
	a = m.M
	b = m.StepsLeft
	o9 = m.G1
	if o9 == hJ {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bj
		q = bk
		r = cJ
		s = bi
		t = B
		u = H
		v = f
		w = J
		x = 15
		goto a
	}
	eT = o8
	goto a1
a4:
	hL = base.B2i32(bl == 0)
	if bl == 0 {
		bL = hL
		al = eU
		P = eV
		am = eW
		dA = bl
		aS = eX
		an = eY
		goto c2
	}
	hM = hL
	goto a5
a8:
	hW = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bm = hW
	cK = base.B2i32(hW == 0)
	goto a9
ba:
	if cK != 0 {
		iE = bm
		bs = T
		aF = U
		bt = cK
		aG = ah
		goto bQ
	}
	aC = c + 256
	goto bb
bc:
	m.StepsLeft = b - 1
	pf = Fn2254(m, d, aC, bm, 0)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bm
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 16
		goto a
	}
	hX = pf
	goto bd
be:
	pi = *(*int32)(unsafe.Add(a, uint32(z+32)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi+24)))
	cL = pj
	goto bf
bg:
	if cL != 0 {
		cO = cL
		goto bp
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	pm = *(*int32)(unsafe.Add(a, uint32(pl+52)))
	bn = pm
	goto bh
bi:
	hY = pn
	goto bj
bk:
	po = m.G1
	if base.B2i32(po == 0)|base.B2i32(i == 17) != 0 {
		goto fw
	}
	e2 = bn
fx:
	pU = m.G1
	if pU != 0 {
		goto fy
	}
	h4 = e2 >> 1
fz:
	cN = h4
	goto bl
fw:
	pp = m.G1
	if pp == 2 {
		goto fA
	}
	eZ = d
fB:
	pw = m.G1
	if pw == 2 {
		goto fC
	}
	hZ = 0
fD:
	pD = m.G1
	if pD == 0 {
		goto fE
	}
	cM = eZ
fF:
	pF = m.G1
	h1 = 0
	if base.B2i32(pF == h1)|base.B2i32(hZ == h1) != 0 {
		goto fG
	}
	h2 = cM
fH:
	pI = m.G1
	if pI == 0 {
		goto fI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	pT = m.G1
	if pT == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bn
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 17
		goto a
	}
	e2 = e1
	goto fx
fA:
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps - 4
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	eZ = pv
	goto fB
fJ:
	pJ = m.G2
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = 0
	pL = m.G2
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	h3 = 4
	*(*int32)(unsafe.Add(a, uint32(pL))) = pN + h3
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = cM
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + h3
	e1 = 0
	goto j
fC:
	px = m.G2
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(px))) = pz - 4
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	hZ = pC
	goto fD
fE:
	pE = *(*int32)(unsafe.Add(a, uint32(eZ+8)))
	e0 = *(*int32)(unsafe.Add(a, uint32(pE - -64)))
	if !(0 <= e0+1073741824) {
		cM = e0
		goto fF
	}
	h0 = 1
	e1 = e0<<(uint(h0)%32) | h0
	goto j
fG:
	m.StepsLeft = b - 1
	pG = Fn360(m, cM)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		goto fJ
	}
	h2 = pG
	goto fH
fI:
	e1 = h2
	goto j
fy:
	h4 = e2
	goto fz
bm:
	h5 = 0
	m.StepsLeft = b - 1
	pW = Fn2244(m, d, cN, -1, 17, h5, h5)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cN
		q = T
		r = U
		s = aC
		t = A
		u = z
		v = f
		w = ah
		x = 18
		goto a
	}
	aD = pW
	goto bn
bo:
	h6 = aD + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	h8 = h7 + 4
	*(*int32)(unsafe.Add(a, uint32(h8))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = aD
	ia = aD
	ib = h8
	Z = h6
	goto bu
bq:
	cP = aC
	goto br
bs:
	m.StepsLeft = b - 1
	p1 = Fn2254(m, d, cP, cO, 0)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cO
		q = T
		r = U
		s = cP
		t = A
		u = z
		v = f
		w = ah
		x = 19
		goto a
	}
	h9 = p1
	goto bt
bv:
	cQ = U + 2
	e3 = base.B2i32(256 <= cQ)
	if e3 != 0 {
		cR = cQ
		cS = base.B2i32(T == 0)
		cT = e3
		goto bw
	}
	jJ = cQ
	fm = T
	fn = e3
	fo = Z
	fp = cQ
	goto cZ
bx:
	if cS != 0 {
		ij = cR
		ik = cS
		bq = U
		il = cT
		goto bC
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if ic != 0 {
		goto fK
	}
	ig = cT
fL:
	p7 = *(*int32)(unsafe.Add(a, uint32(f)))
	p8 = *(*int32)(unsafe.Add(a, uint32(g)))
	ih = 1
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = cR<<(uint(ih)%32) | ih
	bo = p8 >> 15
	bp = c + 160
	cU = p7
	cV = ig
	goto by
fK:
	id = *(*int32)(unsafe.Add(a, uint32(e)))
	ie = id + 4
	*(*int32)(unsafe.Add(a, uint32(ie))) = ic
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(p6+8))) = id
	ig = ie
	goto fL
bz:
	ii = 1
	m.StepsLeft = b - 1
	qa = Fn2247(m, d, bo, cU, 37, ii, bp)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == ii {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bo
		q = bp
		r = cU
		s = cV
		t = A
		u = z
		v = f
		w = Z
		x = 20
		goto a
	}
	e4 = qa
	goto bA
bD:
	qe = *(*int32)(unsafe.Add(a, uint32(f)))
	qf = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 3
	cW = qf >> 15
	cX = qe
	cY = c + 144
	goto bE
bF:
	im = 1
	m.StepsLeft = b - 1
	qh = Fn2247(m, d, cW, cX, 20, im, cY)
	a = m.M
	b = m.StepsLeft
	qi = m.G1
	if qi == im {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cW
		q = cX
		r = bq
		s = cY
		t = A
		u = z
		v = f
		w = Z
		x = 21
		goto a
	}
	br = qh
	goto bG
bH:
	in = br + 8
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	*(*int32)(unsafe.Add(a, uint32(io+4))) = br
	qk = *(*int32)(unsafe.Add(a, uint32(g)))
	ql = *(*int32)(unsafe.Add(a, uint32(f)))
	cZ = qk >> 15
	c0 = ql
	e5 = in
	goto bI
bJ:
	ip = 0
	m.StepsLeft = b - 1
	qn = Fn2244(m, d, cZ, c0, 42, ip, ip)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = cZ
		q = c0
		r = bq
		s = e5
		t = A
		u = z
		v = f
		w = Z
		x = 22
		goto a
	}
	ai = qn
	goto bK
bL:
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iq+4))) = ai
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = iq
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	ir = *(*int32)(unsafe.Add(a, uint32(c)+260))
	is = 0
	it = base.B2i32(ir == is)
	if it == is {
		goto fM
	}
	iv = it
fN:
	qs = *(*int32)(unsafe.Add(a, uint32(g)))
	qt = *(*int32)(unsafe.Add(a, uint32(f)))
	c1 = qs >> 15
	c2 = qt
	c3 = bq<<1 + 7
	e6 = iv
	goto bM
fM:
	iu = ai + 4
	*(*int32)(unsafe.Add(a, uint32(iu))) = ir
	qq = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qr+8))) = ai
	iv = iu
	goto fN
bN:
	iw = 0
	ix = 1
	m.StepsLeft = b - 1
	qv = Fn2281(m, d, c1, c2, 166, c3, iw, ix, iw)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == ix {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c1
		q = c2
		r = c3
		s = e6
		t = A
		u = z
		v = f
		w = Z
		x = 23
		goto a
	}
	iy = qv
	goto bO
bP:
	iB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iB+4))) = aE
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = iB
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = iC
	iD = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = iD
	aN = iD
	aO = iC
	aP = aE
	aQ = e7
	aR = Z
	goto b
bR:
	c4 = iE
	goto bS
bT:
	if c4 != 0 {
		i9 = c4
		dg = bs
		ja = aF
		jb = bt
		goto cf
	}
	c5 = base.B2i32(bs == 0)
	goto bU
bV:
	if c5 != 0 {
		iL = c5
		iM = bs
		bw = aF
		iN = bt
		goto b0
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if iF != 0 {
		goto fO
	}
	iI = bt
fP:
	qD = *(*int32)(unsafe.Add(a, uint32(f)))
	qE = *(*int32)(unsafe.Add(a, uint32(g)))
	iJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aF<<(uint(iJ)%32) | iJ
	bu = qE >> 15
	bv = qD
	c6 = c + 128
	c7 = iI
	goto bW
fO:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	iH = iG + 4
	*(*int32)(unsafe.Add(a, uint32(iH))) = iF
	qB = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qC+8))) = iG
	iI = iH
	goto fP
bX:
	iK = 1
	m.StepsLeft = b - 1
	qG = Fn2247(m, d, bu, bv, 37, iK, c6)
	a = m.M
	b = m.StepsLeft
	qH = m.G1
	if qH == iK {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bu
		q = bv
		r = c6
		s = c7
		t = A
		u = z
		v = f
		w = aG
		x = 24
		goto a
	}
	e8 = qG
	goto bY
b1:
	qK = *(*int32)(unsafe.Add(a, uint32(f)))
	qL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3
	c8 = qL >> 15
	c9 = qK
	da = c + 112
	goto b2
b3:
	iO = 1
	m.StepsLeft = b - 1
	qN = Fn2247(m, d, c8, c9, 20, iO, da)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == iO {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = c8
		q = c9
		r = bw
		s = da
		t = A
		u = z
		v = f
		w = aG
		x = 25
		goto a
	}
	bx = qN
	goto b4
b5:
	iP = bx + 8
	iQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	*(*int32)(unsafe.Add(a, uint32(iQ+4))) = bx
	qQ = *(*int32)(unsafe.Add(a, uint32(g)))
	qR = *(*int32)(unsafe.Add(a, uint32(f)))
	db = qQ >> 15
	dc = qR
	e9 = iP
	goto b6
b7:
	iR = 0
	m.StepsLeft = b - 1
	qT = Fn2244(m, d, db, dc, 42, iR, iR)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = db
		q = dc
		r = bw
		s = e9
		t = A
		u = z
		v = f
		w = aG
		x = 26
		goto a
	}
	aj = qT
	goto b8
b9:
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(iS+4))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = iS
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	iT = *(*int32)(unsafe.Add(a, uint32(c)+260))
	iU = 0
	iV = base.B2i32(iT == iU)
	if iV == iU {
		goto fQ
	}
	iX = iV
fR:
	qY = *(*int32)(unsafe.Add(a, uint32(g)))
	qZ = *(*int32)(unsafe.Add(a, uint32(f)))
	dd = qY >> 15
	de = qZ
	df = bw<<1 + 3
	fa = iX
	goto ca
fQ:
	iW = aj + 4
	*(*int32)(unsafe.Add(a, uint32(iW))) = iT
	qW = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(e))) = qW
	qX = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(qX+8))) = aj
	iX = iW
	goto fR
cb:
	iY = 0
	iZ = 1
	m.StepsLeft = b - 1
	q1 = Fn2281(m, d, dd, de, 166, df, iY, iZ, iY)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == iZ {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dd
		q = de
		r = df
		s = fa
		t = A
		u = z
		v = f
		w = aG
		x = 27
		goto a
	}
	i0 = q1
	goto cc
cd:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i4+4))) = by
	*(*int32)(unsafe.Add(a, uint32(by+8))) = i4
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = i5
	i6 = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = i6
	i7 = i6
	i8 = i5
	goto ce
cg:
	jc = *(*int32)(unsafe.Add(a, uint32(z+32)))
	jd = *(*int32)(unsafe.Add(a, uint32(jc+24)))
	q5 = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = int32(uint32(q5)>>8) & 127
	dh = jc
	V = jd
	di = je
	bz = base.B2i32(je != 45)
	goto ch
ci:
	if bz == 0 {
		goto fS
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(dh+32)))
	jh = 0
	fc = base.B2i32(q9 == jh)
	fd = base.B2i32(dg != jh)
	ji = fc & fd
	ra = base.B2i32(di != 95)
	if di != 95 {
		aJ = fd
		aK = ji
		K = V
		fg = ra
		bD = fc
		goto m
	}
	jj = fd
	jk = ji
	jl = fc
fT:
	bA = jj
	bB = jk
	aH = base.B2i32(y == 0)
	ak = jl
	goto cj
fS:
	q7 = *(*int32)(unsafe.Add(a, uint32(dh+32)))
	dj = 0
	fb = base.B2i32(dg != dj)
	jf = base.B2i32(q7 == dj) & fb
	jg = *(*int32)(unsafe.Add(a, uint32(V+24)))
	q8 = base.B2i32(jg == dj)
	if jg == dj {
		jj = fb
		jk = jf
		jl = bz
		goto fT
	}
	aJ = fb
	aK = jf
	K = V
	fg = q8
	bD = bz
	goto m
ck:
	if aH != 0 {
		bC = bA
		ff = bB
		goto l
	}
	rc = base.B2i32(bB == 0)
	if bB == 0 {
		bC = bA
		ff = rc
		goto l
	}
	dk = 0
	goto cl
cm:
	m.StepsLeft = b - 1
	re = Fn2254(m, d, h, V, 0)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bA
		q = dk
		r = V
		s = aH
		t = A
		u = z
		v = f
		w = ak
		x = 28
		goto a
	}
	fe = re
	goto cn
co:
	dl = 0
	ri = base.B2i32(bC == dl)
	if bC == dl {
		aN = ri
		aO = dl
		aP = V
		aQ = aH
		aR = ak
		goto b
	}
	rj = *(*int32)(unsafe.Add(a, uint32(f)))
	rk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	dm = rk >> 15
	dn = dl
	do = rj
	dp = c - -64
	goto cp
cq:
	jm = 1
	m.StepsLeft = b - 1
	rm = Fn2247(m, d, dm, do, 37, jm, dp)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == jm {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dm
		q = dn
		r = do
		s = dp
		t = A
		u = z
		v = f
		w = ak
		x = 29
		goto a
	}
	aI = rm
	goto cr
cs:
	jn = aI + 8
	jo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jo
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	jp = jo + 4
	*(*int32)(unsafe.Add(a, uint32(jp))) = aI
	aN = jp
	aO = dn
	aP = aI
	aQ = jn
	aR = ak
	goto b
ct:
	bE = fg
	goto cu
cv:
	if bE != 0 {
		bF = aJ
		fi = aK
		goto n
	}
	rr = base.B2i32(aK == 0)
	if aK == 0 {
		bF = aJ
		fi = rr
		goto n
	}
	dq = 0
	goto cw
cx:
	m.StepsLeft = b - 1
	rt = Fn2254(m, d, h, K, 0)
	a = m.M
	b = m.StepsLeft
	ru = m.G1
	if ru == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = aJ
		q = dq
		r = K
		s = bE
		t = A
		u = z
		v = f
		w = bD
		x = 30
		goto a
	}
	fh = rt
	goto cy
cz:
	rx = *(*int32)(unsafe.Add(a, uint32(f)))
	ry = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	dr = rx
	ds = ry >> 15
	dt = c + 96
	goto cA
cB:
	jq = 1
	m.StepsLeft = b - 1
	rA = Fn2247(m, d, ds, dr, 20, jq, dt)
	a = m.M
	b = m.StepsLeft
	rB = m.G1
	if rB == jq {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bF
		q = dr
		r = K
		s = ds
		t = A
		u = z
		v = f
		w = dt
		x = 31
		goto a
	}
	bG = rA
	goto cC
cD:
	jr = bG + 8
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	*(*int32)(unsafe.Add(a, uint32(js+4))) = bG
	rD = *(*int32)(unsafe.Add(a, uint32(f)))
	rE = *(*int32)(unsafe.Add(a, uint32(g)))
	du = base.B2i32(bF == 0)
	bH = rE >> 15
	aL = rD
	aM = jr
	goto cE
cF:
	if du != 0 {
		fk = du
		dv = bH
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 1
	bI = c + 80
	goto cG
cH:
	jt = 1
	m.StepsLeft = b - 1
	rH = Fn2247(m, d, bH, aL, 37, jt, bI)
	a = m.M
	b = m.StepsLeft
	rI = m.G1
	if rI == jt {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = bI
		q = bH
		r = K
		s = aL
		t = A
		u = z
		v = f
		w = aM
		x = 32
		goto a
	}
	fj = rH
	goto cI
cL:
	ju = 0
	m.StepsLeft = b - 1
	rL = Fn2244(m, d, dv, aL, 42, ju, ju)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fk
		q = dv
		r = K
		s = aL
		t = A
		u = z
		v = f
		w = aM
		x = 33
		goto a
	}
	jv = rL
	goto cM
cN:
	jx = bJ + 8
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jy
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	jz = jy + 4
	*(*int32)(unsafe.Add(a, uint32(jz))) = bJ
	fl = jz
	dw = 0
	dx = jx
	goto cO
cP:
	m.StepsLeft = b - 1
	rP = Fn2254(m, d, h, K, 0)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = fl
		q = dw
		r = K
		s = dx
		t = A
		u = z
		v = f
		w = aM
		x = 34
		goto a
	}
	jA = rP
	goto cQ
cR:
	rS = *(*int32)(unsafe.Add(a, uint32(g)))
	rT = *(*int32)(unsafe.Add(a, uint32(f)))
	dy = rS >> 15
	dz = rT
	goto cS
cT:
	jB = 0
	jC = 1
	m.StepsLeft = b - 1
	rV = Fn2281(m, d, dy, dz, 167, 5, jB, jC, jB)
	a = m.M
	b = m.StepsLeft
	rW = m.G1
	if rW == jC {
		j = d
		k = h
		l = g
		n = y
		o = e
		p = dy
		q = dw
		r = dz
		s = dx
		t = A
		u = z
		v = f
		w = aM
		x = 35
		goto a
	}
	bK = rV
	goto cU
cV:
	jD = bK + 8
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	jF = jE + 4
	*(*int32)(unsafe.Add(a, uint32(jF))) = bK
	jG = jF
	jH = jD
	goto cW
cX:
	jI = aP
	goto cY
c0:
	jK = 32
	r0 = *(*int32)(unsafe.Add(a, uint32(z+jK)))
	fq = r0 + jK
	jL = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = A - 1
	if fr != 0 {
		hU = fq
		T = fm
		U = fp
		hV = fn
		A = fr
		z = jL
		ah = fo
		goto a7
	}
	jM = fq
	jN = fr
	jO = jL
	goto c1
c3:
	if aS != 0 {
		et = bL
		D = al
		C = P
		ce = am
		eu = dA
		O = aS
		cf = an
		goto k
	}
	if P == 0 {
		dX = c
		dY = aS
		goto c
	}
	dB = base.B2i32(al == 0)
	goto c4
c5:
	if dB != 0 {
		aa = g
		jV = dB
		jW = e
		jX = dA
		jY = aS
		goto da
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if jP != 0 {
		goto fU
	}
	jR = e
fV:
	r5 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	jT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P<<(uint(jT)%32) | jT
	bM = jS >> 15
	bN = c + 48
	dC = jR
	dD = jS
	dE = r5
	goto c6
fU:
	jQ = h + 12
	fs = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(fs+4))) = jP
	r3 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(r4+8))) = fs
	jR = fs
	goto fV
c7:
	jU = 1
	m.StepsLeft = b - 1
	r7 = Fn2247(m, d, bM, dE, 37, jU, bN)
	a = m.M
	b = m.StepsLeft
	r8 = m.G1
	if r8 == jU {
		j = d
		k = h
		l = bM
		n = bN
		o = dC
		p = bL
		q = al
		r = P
		s = am
		t = dD
		u = dE
		v = f
		w = an
		x = 36
		goto a
	}
	ft = r7
	goto c8
db:
	jZ = aa + 20
	sb = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	dF = j0 >> 15
	aT = jZ
	dG = c + 32
	fu = j0
	dH = sb
	goto dc
dd:
	j1 = 1
	m.StepsLeft = b - 1
	sd = Fn2247(m, d, dF, dH, 20, j1, dG)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == j1 {
		j = d
		k = h
		l = aa
		n = dF
		o = aT
		p = dG
		q = al
		r = P
		s = am
		t = fu
		u = dH
		v = f
		w = an
		x = 37
		goto a
	}
	aU = sd
	goto de
df:
	fv = h + 12
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = fw
	*(*int32)(unsafe.Add(a, uint32(fv))) = aU
	*(*int32)(unsafe.Add(a, uint32(fw+4))) = aU
	sg = *(*int32)(unsafe.Add(a, uint32(aT)))
	sh = *(*int32)(unsafe.Add(a, uint32(aa)))
	dI = sh >> 15
	bO = sg
	fx = fw
	ao = fv
	goto dg
dh:
	j2 = 0
	m.StepsLeft = b - 1
	sj = Fn2244(m, d, dI, bO, 42, j2, j2)
	a = m.M
	b = m.StepsLeft
	sk = m.G1
	if sk == 1 {
		j = d
		k = h
		l = aa
		n = dI
		o = aT
		p = bO
		q = fx
		r = P
		s = am
		t = ao
		u = aU
		v = f
		w = an
		x = 38
		goto a
	}
	ab = sj
	goto di
dj:
	j3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j3+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = j3
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	fy = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if fy != 0 {
		goto fW
	}
fX:
	so = *(*int32)(unsafe.Add(a, uint32(aT)))
	sp = *(*int32)(unsafe.Add(a, uint32(aa)))
	dJ = sp >> 15
	dK = so
	dL = P<<1 + 3
	fz = fy
	goto dk
fW:
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = fy
	sm = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(ao))) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(c)+260))
	*(*int32)(unsafe.Add(a, uint32(sn+8))) = ab
	goto fX
dl:
	j4 = 0
	j5 = 1
	m.StepsLeft = b - 1
	sr = Fn2281(m, d, dJ, dK, 166, dL, j4, j5, j4)
	a = m.M
	b = m.StepsLeft
	ss = m.G1
	if ss == j5 {
		j = d
		k = h
		l = dJ
		n = dK
		o = dL
		p = bO
		q = fz
		r = P
		s = am
		t = ao
		u = ab
		v = f
		w = an
		x = 39
		goto a
	}
	j6 = sr
	goto dm
dn:
	kd = h + 12
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = ke
	*(*int32)(unsafe.Add(a, uint32(kd))) = aV
	*(*int32)(unsafe.Add(a, uint32(ke+4))) = aV
	dX = c
	dY = aV
	goto c
do:
	sv = *(*int32)(unsafe.Add(a, uint32(f)))
	sw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 3
	dM = sw >> 15
	dN = c + 192
	dO = sv
	goto dp
dq:
	kf = 1
	m.StepsLeft = b - 1
	sy = Fn2247(m, d, dM, dO, 20, kf, dN)
	a = m.M
	b = m.StepsLeft
	sz = m.G1
	if sz == kf {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dM
		q = dN
		r = dO
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 40
		goto a
	}
	bP = sy
	goto dr
ds:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = fD
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	*(*int32)(unsafe.Add(a, uint32(fD+4))) = bP
	sB = *(*int32)(unsafe.Add(a, uint32(L)))
	sC = *(*int32)(unsafe.Add(a, uint32(f)))
	dP = sB >> 15
	fE = fD
	dQ = sC
	goto dt
du:
	kg = 0
	m.StepsLeft = b - 1
	sE = Fn2244(m, d, dP, dQ, 42, kg, kg)
	a = m.M
	b = m.StepsLeft
	sF = m.G1
	if sF == 1 {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dP
		q = fE
		r = dQ
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 41
		goto a
	}
	bQ = sE
	goto dv
dw:
	kh = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bQ+8))) = kh
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	*(*int32)(unsafe.Add(a, uint32(kh+4))) = bQ
	sH = *(*int32)(unsafe.Add(a, uint32(f)))
	sI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ac
	dR = sI >> 15
	dS = c + 176
	dT = sH
	goto dx
dy:
	ki = 1
	m.StepsLeft = b - 1
	sK = Fn2247(m, d, dR, dT, 19, ki, dS)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == ki {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dR
		q = dS
		r = dT
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 42
		goto a
	}
	bR = sK
	goto dz
dA:
	fF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bR+8))) = fF
	*(*int32)(unsafe.Add(a, uint32(I))) = bR
	*(*int32)(unsafe.Add(a, uint32(fF+4))) = bR
	sN = *(*int32)(unsafe.Add(a, uint32(L)))
	sO = *(*int32)(unsafe.Add(a, uint32(f)))
	dU = sN >> 15
	fG = fF
	dV = sO
	goto dB
dC:
	kj = 0
	kk = 1
	m.StepsLeft = b - 1
	sQ = Fn2281(m, d, dU, dV, 167, 5, kj, kk, kj)
	a = m.M
	b = m.StepsLeft
	sR = m.G1
	if sR == kk {
		j = d
		k = h
		l = L
		n = ap
		o = I
		p = dU
		q = fG
		r = dV
		s = aq
		t = ac
		u = ar
		v = f
		w = as
		x = 43
		goto a
	}
	kl = sQ
	goto dD
dE:
	fL = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = fL
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	*(*int32)(unsafe.Add(a, uint32(fL+4))) = bT
	dW = base.B2i32(aW == 0)
	ko = fL
	goto dF
dG:
	if dW != 0 {
		fO = dW
		goto p
	}
	fM = aW & 3
	if fM != 0 {
		fO = fM
		goto p
	}
	fN = fM
	goto dH
dI:
	m.StepsLeft = b - 1
	Fn1499(m, d, aW)
	a = m.M
	b = m.StepsLeft
	sV = m.G1
	if sV == 1 {
		j = d
		k = h
		l = fH
		n = fI
		o = bS
		p = fN
		q = ko
		r = bT
		s = fJ
		t = aW
		u = bU
		v = f
		w = fK
		x = 44
		goto a
	}
	goto dJ
dK:
	kp = 0
	if bU != 0 {
		g = fH
		y = fI
		e = bS
		et = fO
		D = kp
		C = kp
		ce = fJ
		eu = aW
		O = bU
		cf = fK
		goto k
	}
	goto dL
dM:
	kq = dY
	goto dN
dO:
	m.G0 = dZ + 272
	m.StepsLeft = b
	return d0
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, nM, nN, nO, nP, nQ, G, nR, nS, nT, nU, nV, nW, nX, nY, nZ int32
	var n0, n1, n2, n3, n4, n5, e, d, B, D, x, K, iw, ix, iy, bn int32
	var bo, iz, bp, bq, br, n6, n7, n8, n9, oa, ob, oc, f, od, iA, iB int32
	var iC, c, oe, iD, iE, bs, bt, a0, of, iF, iG, iH, aQ, iI, dr, bu int32
	var bv, iJ, bw, bx, og, oh, iK, oi, ab, by, bz, oj, iL, ok, ol, fN int32
	var om, on, cs, oo, iM, op, iN, oq, or, os, ot, ou, ov, ow, fO, ox int32
	var oy, oz, oA, oB, oC, oD, iO, oE, oF, fP, iP, ds, oG, iQ, oH, oI int32
	var iR, oJ, oK, oL, oM, oN, oO, iS, oP, oQ, oR, oS, oT, fQ, oU, fR int32
	var oV, iT, dt, oW, iU, oX, iV, oY, bA, oZ, iW, iX, fS, iY, bB, ct int32
	var o0, o1, o2, iZ, bC, L, du, a1, bD, o3, i0, fT, i1, E, o4, a2 int32
	var ao, o5, a3, i2, bE, bF, i3, fU, dv, o6, dw, i4, o7, i5, o8, i6 int32
	var i7, i8, o9, fV, dx, dy, dz, dA, dB, fW, dC, pa, pb, pc, pd, pe int32
	var pf, S, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, i9, dD int32
	var fX, dE, dF, dG, bG, dH, ja, fY, dI, fZ, ps, pt, pu, pv, pw, px int32
	var py, ac, pz, jb, jc, pA, dJ, cu, cv, pB, jd, f0, pC, pD, pE, pF int32
	var pG, je, pH, pI, jf, jg, pJ, pK, pL, pM, pN, pO, pP, jh, pQ, pR int32
	var pS, dK, f1, pT, ji, pU, pV, f2, pW, pX, pY, pZ, p0, p1, p2, jj int32
	var p3, p4, p5, jk, p6, V, p7, dL, p8, p9, qa, qb, qc, f3, qd, qe int32
	var qf, jl, jm, jn, qg, qh, qi, qj, qk, ql, qm, dM, qn, qo, qp, qq int32
	var cw, cx, dN, qr, jo, qs, jp, qt, qu, f4, qv, dO, qw, qx, jq, qy int32
	var bH, qz, jr, f5, qA, qB, qC, js, qD, f6, f7, f8, qE, qF, qG, qH int32
	var qI, qJ, f9, qK, qL, qM, ga, jt, qN, W, qO, gb, qP, ju, jv, jw int32
	var jx, ad, jy, ae, af, jz, qQ, jA, jB, jC, cy, a4, ap, ag, qR, jD int32
	var qS, gc, qT, qU, qV, qW, qX, gd, qY, qZ, q0, ge, jE, jF, q1, q2 int32
	var q3, q4, q5, q6, q7, gf, q8, gg, q9, ra, rb, dP, gh, gi, rc, jG int32
	var rd, re, dQ, rf, rg, jH, rh, jI, ri, jJ, jK, rj, rk, rl, rm, rn int32
	var ro, gj, rp, rq, rr, jL, rs, gk, rt, gl, ru, gm, rv, rw, rx, ry int32
	var rz, jM, rA, rB, jN, jO, rC, rD, rE, rF, rG, rH, rI, jP, rJ, rK int32
	var jQ, rL, jR, dR, cz, rM, rN, jS, rO, rP, rQ, rR, rS, rT, rU, rV int32
	var rW, jT, rX, rY, rZ, jU, r0, gn, r1, dS, r2, bI, r3, r4, r5, r6 int32
	var r7, aq, r8, r9, sa, sb, sc, sd, se, sf, sg, cA, dT, gp, cB, jV int32
	var jW, jX, jY, jZ, sh, si, sj, sk, sl, sm, sn, dU, so, sp, gq, j0 int32
	var sq, gr, sr, j1, gs, gt, dV, gu, gv, ss, j2, j3, st, su, aR, sv int32
	var sw, dW, sx, sy, j4, sz, sA, sB, sC, sD, sE, sF, gw, gx, gy, sG int32
	var sH, sI, sJ, sK, sL, ar, sM, sN, sO, sP, sQ, j5, a5, sR, sS, sT int32
	var cC, sU, bJ, sV, dX, sW, sX, sY, sZ, j6, j7, dY, s0, s1, s2, s3 int32
	var s4, s5, s6, j8, j9, ka, s7, kb, s8, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, s9, ta, tb, tc, td, te, T, tf, tg, th, kc, ti, N int32
	var tj, tk, cD, tl, tm, tn, bK, to, kd, gz, ke, kf, ah, kg, ai, kh int32
	var ki, aS, O, cE, kj, gA, gB, tp, kk, tq, tr, kl, ts, tt, km, dZ int32
	var gC, kn, ko, tu, d0, X, d1, Y, tv, kp, kq, kr, bL, cF, aC, Z int32
	var tw, ks, tx, gD, ty, tz, tA, tB, tC, gE, tD, tE, tF, gF, kt, ku int32
	var tG, tH, tI, tJ, tK, tL, tM, gG, tN, gH, tO, tP, tQ, d2, gI, gJ int32
	var tR, kv, tS, tT, d3, tU, tV, kw, tW, kx, tX, ky, kz, tY, tZ, t0 int32
	var t1, t2, t3, gK, t4, t5, t6, kA, t7, gL, t8, gM, t9, gN, ua, ub int32
	var uc, ud, ue, kB, uf, ug, kC, kD, uh, ui, uj, uk, ul, um, un, kE int32
	var uo, up, kF, uq, kG, d4, cG, ur, us, kH, ut, uu, uv, uw, ux, uy int32
	var uz, uA, uB, kI, uC, uD, uE, kJ, uF, gO, uG, d5, d6, uH, bM, uI int32
	var uJ, uK, uL, uM, aD, uN, uO, uP, uQ, uR, uS, uT, uU, uV, cH, d7 int32
	var gP, cI, kK, kL, kM, kN, kO, uW, uX, uY, uZ, u0, u1, u2, d8, u3 int32
	var u4, gQ, kP, u5, gR, u6, kQ, gS, gT, d9, gU, gV, u7, kR, kS, u8 int32
	var u9, aT, va, vb, ea, vc, vd, kT, ve, vf, vg, vh, vi, vj, vk, gW int32
	var gX, gY, vl, vm, vn, vo, vp, vq, aE, vr, vs, vt, vu, vv, kU, kV int32
	var bN, vw, kW, kX, eb, ec, vx, vy, vz, gZ, vA, a6, kY, cJ, cK, cL int32
	var cM, vB, kZ, ed, vC, k0, vD, vE, g0, vF, k1, ee, ef, k2, eg, eh int32
	var vG, vH, k3, vI, ei, cN, vJ, k4, vK, vL, vM, vN, vO, vP, vQ, vR int32
	var g1, vS, vT, vU, vV, vW, vX, vY, k5, vZ, v0, g2, k6, ej, v1, k7 int32
	var v2, v3, k8, v4, v5, v6, v7, v8, v9, k9, wa, wb, wc, wd, we, g3 int32
	var wf, g4, wg, la, g5, ek, wh, lb, wi, wj, cO, wk, lc, ld, g6, le int32
	var lf, lg, lh, el, cP, cQ, em, cR, cS, wl, li, wm, g7, g8, lj, lk int32
	var ll, wn, aU, aF, aG, lm, cT, ln, bO, cU, cV, bP, bQ, bR, wo, lo int32
	var wp, g9, en, wq, wr, lp, ws, eo, cW, wt, lq, wu, wv, ww, wx, wy int32
	var wz, wA, wB, ha, wC, wD, wE, wF, wG, wH, wI, lr, wJ, wK, hb, ls int32
	var ep, wL, lt, wM, wN, lu, wO, wP, wQ, wR, wS, wT, lv, wU, wV, wW int32
	var wX, wY, hc, wZ, hd, w0, lw, he, eq, w1, lx, w2, w3, bS, w4, hf int32
	var hg, ly, hh, er, w5, w6, w7, lz, lA, lB, lC, hi, w8, w9, lD, lE int32
	var xa, es, et, hj, eu, ev, xb, lF, xc, xd, cX, xe, lG, lH, lI, lJ int32
	var xf, C, H, F, lK, lL, lM, hk, ew, hl, ex, ey, ez, xg, xh, lN int32
	var xi, eA, eB, eC, xj, lO, xk, xl, aa, xm, lP, xn, hm, eD, xo, lQ int32
	var lR, bT, lS, bU, lT, eE, bV, lU, bW, bX, xp, xq, lV, xr, aj, bY int32
	var bZ, xs, lW, xt, xu, hn, xv, xw, cY, xx, lX, xy, xz, xA, xB, xC int32
	var xD, xE, xF, ho, xG, xH, xI, xJ, xK, xL, xM, lY, xN, xO, hp, lZ int32
	var eF, xP, l6, xQ, xR, l7, xS, xT, xU, xV, xW, xX, l8, xY, xZ, x0 int32
	var x1, x2, hq, x3, hr, x4, l9, eG, x5, ma, x6, x7, b0, x8, hs, ht int32
	var mb, b1, cZ, x9, ya, yb, mc, aV, eH, a7, a8, a9, yc, md, hu, me int32
	var eI, yd, ye, yf, mf, eJ, eK, eL, yg, mg, yh, yi, ba, yj, hv, mh int32
	var eM, yk, mi, mj, eN, eO, eP, eQ, eR, eS, eT, eU, yl, ym, yn, hw int32
	var yo, yp, mk, ml, mm, hx, mn, mo, hy, hz, hA, hB, hC, yq, yr, ys int32
	var yt, eV, eW, eX, yu, mp, yv, yw, c0, yx, hD, hE, hF, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, mz, c1, hG, hH, hI, hJ, c2, hK, hL, hM int32
	var yy, yz, mA, hN, yA, mB, yB, yC, mC, yD, y, A, U, I, mD, hO int32
	var hP, c3, c4, hQ, c5, c6, c7, yE, yF, yG, eY, yH, mE, yI, yJ, R int32
	var yK, mF, yL, mG, eZ, b2, e0, yM, yN, mH, mI, b3, mJ, b4, mK, e1 int32
	var b5, mL, b6, b7, yO, yP, mM, yQ, ak, b8, b9, yR, mN, yS, yT, hR int32
	var yU, yV, c8, yW, mO, yX, yY, yZ, y0, y1, y2, y3, y4, hS, y5, y6 int32
	var y7, y8, y9, za, zb, mP, zc, zd, hT, mQ, e2, ze, mR, zf, zg, mS int32
	var zh, zi, zj, zk, zl, zm, mT, zn, zo, zp, zq, zr, hU, zs, hV, zt int32
	var mU, e3, zu, mV, zv, zw, ca, zx, hW, hX, mW, cb, c9, zy, zz, zA int32
	var mX, al, e4, bb, e5, bc, zB, mY, hY, mZ, e6, zC, m0, zD, zE, m1 int32
	var e7, e8, e9, cc, zF, m2, zG, zH, da, zI, hZ, m3, zJ, zK, fa, db int32
	var fb, fc, zL, m4, zM, zN, dc, zO, m5, h0, m6, zP, m7, fd, cd, fe int32
	var ff, fg, fh, fi, zQ, zR, m8, dd, fj, de, df, dg, dh, di, dj, zS int32
	var zT, zU, m9, zV, zW, na, fk, fl, h1, fm, zX, nb, zY, zZ, dk, z0 int32
	var nc, nd, dl, fn, fo, fp, fq, bd, dm, fr, fs, ft, fu, fv, fw, z1 int32
	var h2, z2, z3, z4, z5, z6, ne, z7, z8, nf, ng, z9, Aa, Ab, Ac, Ad int32
	var Ae, Af, nh, Ag, Ah, ni, Ai, nj, fx, dn, Aj, Ak, nk, Al, Am, An int32
	var Ao, Ap, Aq, Ar, As, At, nl, Au, Av, Aw, nm, Ax, h3, Ay, fy, Az int32
	var ce, AA, AB, AC, AD, AE, aH, AF, AG, AH, AI, AJ, AK, AL, AM, AN int32
	var do, fz, h4, dp, nn, no, np, nq, nr, AO, AP, AQ, AR, AS, AT, AU int32
	var fA, AV, AW, h5, ns, AX, h6, AY, nt, h7, h8, fB, h9, ia, AZ, nu int32
	var nv, A0, A1, aW, A2, A3, fC, A4, A5, nw, A6, A7, A8, A9, Ba, Bb int32
	var Bc, ib, ic, id, Bd, Be, Bf, Bg, Bh, Bi, aI, Bj, Bk, Bl, Bm, Bn int32
	var fD, fE, fF, nx, ie, ig, ih, ii, ij, ik, il, fG, fH, im, in, io int32
	var Bo, Bp, Bq, fI, fJ, Br, ny, Bs, Bt, dq, Bu, nz, nA, cf, aJ, fK int32
	var cg, am, an, ip, iq, ch, ir, ci, be, bf, cj, ck, cl, Bv, nB, nC int32
	var nD, Bw, cm, cn, co, Bx, nE, By, Bz, nF, fL, BA, nG, BB, BC, is int32
	var BD, bg, cp, BE, BF, cq, BG, nH, BH, BI, BJ, BK, nI, BL, BM, nJ int32
	var it, iu, iv, BN, aK, aL, aX, aY, aZ, cr, bh, aM, bi, aN, bj, aO int32
	var aP, bk, bl, bm, BO, BP, fM, BQ, nK, BR, BS, BT, BU, BV, BW, BX int32
	var nL, BY, BZ, P, Q, B0, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, B1, B2, B3, B4, B5, B6, J, B7, B8, B9 int32
	_, _ = s1, BY
	z = 0
	nM = m.G1
	if nM == 2 {
		goto T
	}
	e = l0
	d = l1
	B = l2
	D = l3
	x = l4
	K = l5
	iw = z
	ix = z
	iy = z
	bn = z
	bo = z
	iz = z
	bp = z
	bq = z
	br = z
U:
	n6 = m.G1
	if n6 == 2 {
		goto V
	}
	f = z
W:
	od = m.G1
	if od == 0 {
		goto X
	}
	iC = iw
	c = iz
Y:
	oe = m.G1
	if oe == 0 {
		goto Z
	}
	bs = iC
	bt = ix
	a0 = iy
aa:
	of = m.G1
	if of == 0 {
		goto ab
	}
	iF = bt
	iG = a0
	iH = bn
	aQ = br
ac:
	iI = bs
	dr = iF
	bu = iG
	bv = iH
	iJ = bo
	bw = bp
	bx = bq
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	og = m.G1
	if og == 0 {
		goto ae
	}
	ab = iI
	by = dr
	bz = iJ
af:
	oj = m.G1
	if oj == 0 {
		goto ag
	}
	cs = ab
ah:
	oo = m.G1
	if cs != 0 {
		goto ai
	}
	iM = 1
aj:
	if iM != 0 {
		goto ak
	}
	dt = cs
al:
	oW = m.G1
	if base.B2i32(oW == 0)|base.B2i32(f == 1) != 0 {
		goto am
	}
	bA = dt
an:
	oZ = m.G1
	if oZ == 0 {
		goto ao
	}
	bB = bA
	ct = bz
e:
	o0 = m.G1
	if base.B2i32(o0 == 0)|base.B2i32(f == 2) != 0 {
		goto ap
	}
	iZ = bB
aq:
	bC = iZ
	L = bu
	du = ct
	a1 = bw
	bD = bx
A:
	o3 = m.G1
	if o3 == 0 {
		goto ar
	}
	i1 = by
	E = bv
as:
	o4 = m.G1
	if o4 == 0 {
		goto at
	}
	dx = B
	dy = bC
	dz = i1
	dA = du
	dB = a1
	fW = bD
	dC = aQ
au:
	pa = m.G1
	if base.B2i32(pa == 0)|base.B2i32(f == 3) != 0 {
		goto av
	}
	N = fW
aw:
	tj = m.G1
	if tj == 0 {
		goto ax
	}
	cD = dx
ay:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(f == 4) != 0 {
		goto az
	}
	bK = dy
aA:
	to = m.G1
	if to == 0 {
		goto aB
	}
	ke = cD
	kf = x
	ah = K
	kg = bK
	ai = L
aC:
	kh = ke
	ki = D
	aS = kf
	O = kg
	cE = dz
	kj = dA
	gA = dB
	gB = dC
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tp = m.G1
	if tp == 0 {
		goto aE
	}
	X = kh
	d1 = ki
	Y = kj
aF:
	tv = m.G1
	if tv == 0 {
		goto aG
	}
	bL = d1
	cF = cE
	aC = gA
	Z = gB
aH:
	tw = m.G1
	if aC != 0 {
		goto aI
	}
	ks = 1
aJ:
	if ks != 0 {
		goto aK
	}
	gM = cF
aL:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(f == 6) != 0 {
		goto aM
	}
	gO = gM
aN:
	uG = m.G1
	if uG == 0 {
		goto aO
	}
	d5 = bL
	d6 = gO
aP:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
aR:
	vv = m.G1
	if vv != 0 {
		goto aS
	}
	kU = 2
aT:
	kV = d5
	bN = kU
aU:
	vw = m.G1
	if vw == 0 {
		goto aV
	}
	eb = kV
	ec = aS
aW:
	vx = m.G1
	if base.B2i32(vx == 0)|base.B2i32(f == 8) != 0 {
		goto aX
	}
	gZ = X
aY:
	vA = m.G1
	if vA == 0 {
		el = gZ
		cP = eb
		cQ = ec
		em = bN
		cR = aC
		cS = Z
		goto f
	}
	a6 = gZ
	kY = eb
	cJ = ec
	cK = bN
	cL = aC
	cM = Z
aZ:
	vB = m.G1
	if vB == 0 {
		goto a0
	}
	ed = kY
a1:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(f == 9) != 0 {
		goto a2
	}
	g0 = a6
a3:
	vF = m.G1
	if vF == 0 {
		el = g0
		cP = ed
		cQ = cJ
		em = cK
		cR = cL
		cS = cM
		goto f
	}
	k1 = g0
	ee = ed
	ef = cJ
	k2 = cK
	eg = cL
	eh = cM
a4:
	vG = m.G1
	if vG == 0 {
		goto a5
	}
	ei = k1
	cN = k2
a6:
	vJ = m.G1
	if cN != 0 {
		goto a7
	}
	k4 = 1
a8:
	if k4 != 0 {
		goto a9
	}
	g5 = ei
	ek = cN
ba:
	wh = m.G1
	if base.B2i32(wh == 0)|base.B2i32(f == 11) != 0 {
		goto bb
	}
	cO = ek
bc:
	wk = m.G1
	if wk == 0 {
		goto bd
	}
	lf = g5
	lg = ee
	lh = eg
be:
	el = lf
	cP = lg
	cQ = ef
	em = cO
	cR = lh
	cS = eh
f:
	wl = m.G1
	if wl == 0 {
		goto bf
	}
	lj = el
	lk = O
	ll = em
bg:
	wn = m.G1
	if wn == 0 {
		goto bh
	}
	aU = lj
	aF = cP
	aG = cQ
	lm = ah
	cT = lk
	ln = ll
	bO = ai
	cU = E
	cV = Y
	bP = cR
	bQ = N
	bR = cS
bi:
	wo = m.G1
	if wo == 0 {
		goto bj
	}
	g9 = lm
	en = ln
bk:
	wq = m.G1
	if wq == 0 {
		goto bl
	}
	eo = g9
	cW = en
bm:
	wt = m.G1
	if cW != 0 {
		goto bn
	}
	lq = 1
bo:
	if lq != 0 {
		goto bp
	}
	he = eo
	eq = cW
bq:
	w1 = m.G1
	if base.B2i32(w1 == 0)|base.B2i32(f == 13) != 0 {
		goto br
	}
	bS = eq
bs:
	w4 = m.G1
	if w4 == 0 {
		goto bt
	}
	hh = he
	er = bS
bu:
	w5 = m.G1
	if base.B2i32(w5 == 0)|base.B2i32(f == 14) != 0 {
		goto bv
	}
	lz = hh
bw:
	lA = lz
	lB = cT
	lC = er
	hi = cU
bx:
	w8 = m.G1
	if w8 == 0 {
		goto by
	}
	es = aU
	et = lA
	hj = lB
	eu = lC
	ev = cV
bz:
	xb = m.G1
	if base.B2i32(xb == 0)|base.B2i32(f == 15) != 0 {
		goto bA
	}
	cX = eu
bB:
	xe = m.G1
	if xe == 0 {
		goto bC
	}
	C = es
	H = aF
	F = aG
	lK = et
	lL = hj
	lM = cX
	hk = bO
	ew = hi
	hl = ev
	ex = bP
	ey = bQ
	ez = bR
bD:
	xg = m.G1
	if xg == 0 {
		goto bE
	}
	eA = lK
	eB = lL
	eC = lM
bF:
	xj = m.G1
	if base.B2i32(xj == 0)|base.B2i32(f == 16) != 0 {
		goto bG
	}
	aa = hl
bH:
	xm = m.G1
	if xm == 0 {
		goto bI
	}
	hm = eC
	eD = hk
bJ:
	xo = m.G1
	if xo == 0 {
		goto bK
	}
	lR = eA
	bT = eD
	lS = ew
bL:
	bU = lR
	lT = eB
	eE = hm
	bV = lS
	lU = ex
	bW = ey
	bX = ez
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xp = m.G1
	if xp == 0 {
		goto bN
	}
	aj = lT
	bY = eE
	bZ = lU
bO:
	xs = m.G1
	if xs == 0 {
		goto bP
	}
	cY = aj
bQ:
	xx = m.G1
	if cY != 0 {
		goto bR
	}
	lX = 1
bS:
	if lX != 0 {
		goto bT
	}
	eG = cY
bU:
	x5 = m.G1
	if base.B2i32(x5 == 0)|base.B2i32(f == 18) != 0 {
		goto bV
	}
	b0 = eG
bW:
	x8 = m.G1
	if x8 == 0 {
		goto bX
	}
	b1 = b0
	cZ = bZ
g:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(f == 19) != 0 {
		goto bY
	}
	mc = b1
bZ:
	aV = bU
	eH = mc
	a7 = cZ
	a8 = bW
	a9 = bX
B:
	yc = m.G1
	if yc == 0 {
		goto b0
	}
	me = bY
	eI = bV
b1:
	yd = m.G1
	if yd == 0 {
		goto b2
	}
	eJ = eH
	eK = me
	eL = bT
b3:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(f == 20) != 0 {
		goto b4
	}
	ba = eK
b5:
	yj = m.G1
	if yj == 0 {
		goto b6
	}
	eN = aV
	eO = eJ
	eP = ba
	eQ = eL
	eR = eI
	eS = a7
	eT = a8
	eU = a9
b7:
	yl = m.G1
	if base.B2i32(yl == 0)|base.B2i32(f == 21) != 0 {
		goto b8
	}
	hw = eP
b9:
	yo = m.G1
	if yo == 0 {
		goto ca
	}
	mm = eO
cb:
	hx = eN
	mn = mm
	mo = hw
	hy = eQ
	hz = eR
	hA = eS
	hB = eT
	hC = eU
cc:
	yq = m.G1
	if yq == 0 {
		goto cd
	}
	eV = C
	eW = mn
	eX = mo
ce:
	yu = m.G1
	if base.B2i32(yu == 0)|base.B2i32(f == 22) != 0 {
		goto cf
	}
	c0 = eX
cg:
	yx = m.G1
	if yx == 0 {
		goto ch
	}
	mu = eV
	mv = eW
	mw = c0
	mx = hz
	my = aa
ci:
	mz = mu
	c1 = hx
	hG = mv
	hH = mw
	hI = hy
	hJ = mx
	c2 = my
	hK = hA
	hL = hB
	hM = hC
cj:
	yy = m.G1
	if yy == 0 {
		goto ck
	}
	hN = mz
cl:
	yA = m.G1
	if base.B2i32(yA == 0)|base.B2i32(f == 23) != 0 {
		goto cm
	}
	mC = e
cn:
	yD = m.G1
	if yD == 0 {
		goto co
	}
	y = mC
	A = hN
	U = H
	I = F
	mD = c1
	hO = hG
	hP = hH
	c3 = hI
	c4 = hJ
	hQ = c2
	c5 = hK
	c6 = hL
	c7 = hM
cp:
	yE = m.G1
	if yE == 0 {
		goto cq
	}
	eY = mD
cr:
	yH = m.G1
	if base.B2i32(yH == 0)|base.B2i32(f == 24) != 0 {
		goto cs
	}
	R = hQ
ct:
	yK = m.G1
	if yK == 0 {
		goto cu
	}
	eZ = eY
	b2 = hO
	e0 = hP
cv:
	yM = m.G1
	if yM == 0 {
		goto cw
	}
	mI = eZ
	b3 = c3
	mJ = c4
cx:
	b4 = mI
	mK = b2
	e1 = e0
	b5 = mJ
	mL = c5
	b6 = c6
	b7 = c7
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yO = m.G1
	if yO == 0 {
		goto cz
	}
	ak = mK
	b8 = e1
	b9 = mL
cA:
	yR = m.G1
	if yR == 0 {
		goto cB
	}
	c8 = ak
cC:
	yW = m.G1
	if c8 != 0 {
		goto cD
	}
	mO = 1
cE:
	if mO != 0 {
		goto cF
	}
	e3 = c8
cG:
	zu = m.G1
	if base.B2i32(zu == 0)|base.B2i32(f == 26) != 0 {
		goto cH
	}
	ca = e3
cI:
	zx = m.G1
	if zx == 0 {
		goto cJ
	}
	cb = ca
	c9 = b9
h:
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(f == 27) != 0 {
		goto cK
	}
	mX = cb
cL:
	al = b4
	e4 = mX
	bb = c9
	e5 = b6
	bc = b7
C:
	zB = m.G1
	if zB == 0 {
		goto cM
	}
	mZ = b8
	e6 = b5
cN:
	zC = m.G1
	if zC == 0 {
		goto cO
	}
	e7 = e4
	e8 = mZ
	e9 = b3
	cc = e5
cP:
	zF = m.G1
	if base.B2i32(zF == 0)|base.B2i32(f == 28) != 0 {
		goto cQ
	}
	da = e7
cR:
	zI = m.G1
	if zI == 0 {
		goto cS
	}
	fa = da
	db = e8
	fb = e9
	fc = e6
cT:
	zL = m.G1
	if base.B2i32(zL == 0)|base.B2i32(f == 29) != 0 {
		goto cU
	}
	dc = fa
cV:
	zO = m.G1
	if zO == 0 {
		goto cW
	}
	m7 = al
	fd = dc
	cd = db
	fe = fb
	ff = fc
	fg = bb
	fh = cc
	fi = bc
cX:
	zQ = m.G1
	if zQ == 0 {
		goto cY
	}
	dd = m7
	fj = fd
	de = cd
	df = fe
	dg = ff
	dh = fg
	di = fh
	dj = fi
D:
	zS = m.G1
	if base.B2i32(zS == 0)|base.B2i32(f == 30) != 0 {
		goto cZ
	}
	m9 = U
c0:
	zV = m.G1
	if zV == 0 {
		goto c1
	}
	fk = A
	fl = m9
	h1 = fj
	fm = de
c2:
	zX = m.G1
	if base.B2i32(zX == 0)|base.B2i32(f == 31) != 0 {
		goto c3
	}
	dk = fm
c4:
	z0 = m.G1
	if z0 == 0 {
		goto c5
	}
	dl = y
	fn = fk
	fo = fl
	fp = I
	fq = dd
	bd = h1
	dm = dk
	fr = df
	fs = dg
	ft = R
	fu = dh
	fv = di
	fw = dj
c6:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(f == 32) != 0 {
		goto c7
	}
	h3 = d
c8:
	Ay = m.G1
	if Ay == 0 {
		goto c9
	}
	fy = h3
da:
	Az = m.G1
	if base.B2i32(Az == 0)|base.B2i32(f == 33) != 0 {
		goto db
	}
dc:
	Bn = m.G1
	if Bn == 0 {
		goto dd
	}
	fD = dl
	fE = fy
	fF = fn
	nx = fo
	ie = fp
	ig = fq
	ih = bd
	ii = dm
	ij = f
	ik = fr
	il = fs
	fG = ft
	fH = c
	im = fu
	in = fv
	io = fw
de:
	Bo = m.G1
	if Bo == 0 {
		goto df
	}
	fI = fF
	fJ = nx
dg:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(ij == 34) != 0 {
		goto dh
	}
	dq = ii
di:
	Bu = m.G1
	if Bu == 0 {
		goto dj
	}
	cf = fD
	aJ = fE
	fK = fI
	cg = fJ
	am = ie
	an = ig
	ip = ih
	iq = dq
	ch = ij
	ir = ik
	ci = il
	be = fG
	bf = fH
	cj = im
	ck = in
	cl = io
E:
	Bv = m.G1
	if Bv == 0 {
		goto dk
	}
	cm = ip
	cn = iq
	co = ir
dl:
	Bx = m.G1
	if Bx == 0 {
		goto dm
	}
	fL = fK
dn:
	BA = m.G1
	if base.B2i32(BA == 0)|base.B2i32(ch == 35) != 0 {
		goto do
	}
	is = cf
dp:
	BD = m.G1
	if BD == 0 {
		it = is
		iu = fL
		iv = cg
		goto F
	}
	bg = is
	cp = fL
dq:
	BE = m.G1
	if BE == 0 {
		goto dr
	}
	cq = cg
ds:
	BG = m.G1
	if cq != 0 {
		goto dt
	}
	nH = 1
du:
	if nH != 0 {
		goto dv
	}
dw:
	BK = m.G1
	if base.B2i32(BK == 0)|base.B2i32(ch == 37) != 0 {
		goto dx
	}
	nJ = bg
dy:
	it = nJ
	iu = cp
	iv = cq
F:
	BN = m.G1
	if BN == 0 {
		goto dz
	}
	aK = it
	aL = aJ
	aX = iu
	aY = iv
	aZ = am
	cr = an
	bh = cm
	aM = cn
	bi = ch
	aN = co
	bj = ci
	aO = be
	aP = bf
	bk = cj
	bl = ck
	bm = cl
d:
	BO = m.G1
	if BO == 0 {
		goto dA
	}
	fM = cr
dB:
	BQ = m.G1
	if BQ == 0 {
		goto dC
	}
dD:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(bi == 38) != 0 {
		goto dE
	}
dF:
	BW = m.G1
	if BW == 0 {
		P = aO
		Q = aP
		goto b
	}
i:
	BX = m.G1
	if base.B2i32(BX == 0)|base.B2i32(bi == 39) != 0 {
		goto dG
	}
dH:
	P = aO
	Q = aP
b:
	B0 = m.G1
	if B0 == 0 {
		goto dI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 60
	nQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(G)))
	nS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	nV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	nW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	nX = *(*int32)(unsafe.Add(a, uint32(G)+28))
	nY = *(*int32)(unsafe.Add(a, uint32(G)+32))
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+36))
	n0 = *(*int32)(unsafe.Add(a, uint32(G)+40))
	n1 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	n2 = *(*int32)(unsafe.Add(a, uint32(G)+48))
	n3 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	n4 = *(*int32)(unsafe.Add(a, uint32(G)+56))
	n5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = nR
	d = n5
	B = nS
	D = nT
	x = nU
	K = nV
	iw = nW
	ix = nX
	iy = nY
	bn = nZ
	bo = n0
	iz = n1
	bp = n2
	bq = n3
	br = n4
	goto U
a:
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B2))) = w
	B3 = m.G2
	B4 = m.G2
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B3))) = B5 + 4
	B6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(B6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = v
	B7 = m.G2
	B8 = m.G2
	B9 = *(*int32)(unsafe.Add(a, uint32(B8)))
	*(*int32)(unsafe.Add(a, uint32(B7))) = B9 + 60
	m.StepsLeft = b
	return 0
V:
	n7 = m.G2
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n9 - 4
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	f = oc
	goto W
X:
	iA = m.G0
	iB = iA - 128
	m.G0 = iB
	iC = iA
	c = iB
	goto Y
Z:
	if B != 0 {
		iD = *(*int32)(unsafe.Add(a, uint32(B)))
		iE = int32(uint32(iD)>>8) & 127
		bs = iE
		bt = iD
		a0 = iE - 43
		goto aa
	}
	P = 0
	Q = c
	goto b
ab:
	switch a0 {
	case 0:
	default:
		dl = e
		fn = B
		fo = D
		fp = x
		fq = K
		bd = bs
		dm = bt
		fr = a0
		fs = bn
		ft = bo
		fu = bp
		fv = bq
		fw = br
		goto c6
	case 33:
		C = B
		H = D
		F = x
		lK = K
		lL = bs
		lM = bt
		hk = a0
		ew = bn
		hl = bo
		ex = bp
		ey = bq
		ez = br
		goto bD
	case 34:
		y = e
		A = B
		U = D
		I = x
		mD = K
		hO = bs
		hP = bt
		c3 = a0
		c4 = bn
		hQ = bo
		c5 = bp
		c6 = bq
		c7 = br
		goto cp
	case 35:
		aU = B
		aF = D
		aG = x
		lm = K
		cT = bs
		ln = bt
		bO = a0
		cU = bn
		cV = bo
		bP = bp
		bQ = bq
		bR = br
		goto bi
	}
	iF = B
	iG = 0
	iH = -1
	aQ = e + 12
	goto ac
ae:
	oh = *(*int32)(unsafe.Add(a, uint32(dr+24)))
	iK = dr + 32
	oi = *(*int32)(unsafe.Add(a, uint32(iK)))
	ab = oh
	by = iK
	bz = oi
	goto af
ag:
	if bz == 0 {
		goto dJ
	}
	if ab != 0 {
		bB = ab
		ct = bz
		goto e
	}
	om = *(*int32)(unsafe.Add(a, uint32(aQ)))
	on = *(*int32)(unsafe.Add(a, uint32(om+52)))
	cs = on
	goto ah
dJ:
	iL = *(*int32)(unsafe.Add(a, uint32(ab)))
	ok = base.B2i32(iL&32512 != 11520)
	if iL&32512 != 11520 {
		bB = ab
		ct = ok
		goto e
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(ab+28))))
	fN = ol & 1
	if fN != 0 {
		bB = ab
		ct = fN
		goto e
	}
	bC = ab
	L = ab
	du = fN
	a1 = bw
	bD = bx
	goto A
ai:
	iM = oo
	goto aj
ak:
	op = m.G1
	iN = 0
	if base.B2i32(op == iN)|base.B2i32(f == iN) != 0 {
		goto dK
	}
	fR = cs
dL:
	oV = m.G1
	if oV != 0 {
		goto dM
	}
	iT = fR >> 1
dN:
	dt = iT
	goto al
dK:
	oq = m.G1
	if oq == 2 {
		goto dO
	}
	fO = e
dP:
	ox = m.G1
	if ox == 2 {
		goto dQ
	}
	iO = 0
dR:
	oE = m.G1
	if oE == 0 {
		goto dS
	}
	ds = fO
dT:
	oG = m.G1
	iQ = 0
	if base.B2i32(oG == iQ)|base.B2i32(iO == iQ) != 0 {
		goto dU
	}
	iR = ds
dV:
	oJ = m.G1
	if oJ == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	oU = m.G1
	if oU == 1 {
		g = e
		h = d
		i = B
		j = D
		k = x
		l = K
		n = cs
		o = by
		p = bu
		q = bv
		r = bz
		s = c
		t = bw
		u = bx
		v = aQ
		w = 0
		goto a
	}
	fR = fQ
	goto dL
dO:
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot - 4
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	fO = ow
	goto dP
dX:
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = 0
	oM = m.G2
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	iS = 4
	*(*int32)(unsafe.Add(a, uint32(oM))) = oO + iS
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = ds
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT + iS
	fQ = 0
	goto j
dQ:
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA - 4
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	iO = oD
	goto dR
dS:
	oF = *(*int32)(unsafe.Add(a, uint32(fO+8)))
	fP = *(*int32)(unsafe.Add(a, uint32(oF - -64)))
	if !(0 <= fP+1073741824) {
		ds = fP
		goto dT
	}
	iP = 1
	fQ = fP<<(uint(iP)%32) | iP
	goto j
dU:
	m.StepsLeft = b - 1
	oH = Fn360(m, ds)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
		goto dX
	}
	iR = oH
	goto dV
dW:
	fQ = iR
	goto j
dM:
	iT = fR
	goto dN
am:
	iU = 0
	m.StepsLeft = b - 1
	oX = Fn2244(m, e, dt, -1, 17, iU, iU)
	a = m.M
	b = m.StepsLeft
	iV = 1
	oY = m.G1
	if oY == iV {
		g = e
		h = d
		i = B
		j = D
		k = x
		l = K
		n = dt
		o = by
		p = bu
		q = bv
		r = bz
		s = c
		t = bw
		u = bx
		v = aQ
		w = iV
		goto a
	}
	bA = oX
	goto an
ao:
	iW = bA + 8
	iX = d + 12
	fS = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = fS
	*(*int32)(unsafe.Add(a, uint32(iX))) = bA
	iY = fS + 4
	*(*int32)(unsafe.Add(a, uint32(iY))) = bA
	bC = bA
	L = bu
	du = iY
	a1 = iW
	bD = fS
	goto A
ap:
	m.StepsLeft = b - 1
	o1 = Fn2254(m, e, d, bB, 0)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		g = e
		h = d
		i = B
		j = D
		k = x
		l = K
		n = bB
		o = by
		p = bu
		q = bv
		r = ct
		s = c
		t = bw
		u = bx
		v = aQ
		w = 2
		goto a
	}
	iZ = o1
	goto aq
ar:
	i0 = bv + 1
	fT = *(*int32)(unsafe.Add(a, uint32(by)))
	if fT != 0 {
		iI = bC
		dr = fT
		bu = L
		bv = i0
		iJ = du
		bw = a1
		bx = bD
		goto ad
	}
	i1 = fT
	E = i0
	goto as
at:
	a2 = E + 1
	if L == 0 {
		P = a2
		Q = c
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+24)))
	if ao == 0 {
		aK = e
		aL = d
		aX = B
		aY = D
		aZ = x
		cr = K
		bh = bC
		aM = ao
		bi = f
		aN = L
		bj = E
		aO = a2
		aP = c
		bk = a1
		bl = bD
		bm = aQ
		goto d
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if o5&32512 != 11008 {
		aK = e
		aL = d
		aX = B
		aY = D
		aZ = x
		cr = K
		bh = bC
		aM = ao
		bi = f
		aN = L
		bj = E
		aO = a2
		aP = c
		bk = a1
		bl = bD
		bm = aQ
		goto d
	}
	a3 = ao
	i2 = a1
	bE = 1
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(a3+24)))
	if bF != 0 {
		goto dZ
	}
	dv = i2
d0:
	o6 = base.B2i32(x == 0)
	if x == 0 {
		aK = e
		aL = d
		aX = B
		aY = D
		aZ = x
		cr = o6
		bh = a3
		aM = ao
		bi = f
		aN = L
		bj = E
		aO = a2
		aP = c
		bk = dv
		bl = bE
		bm = bF
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dw | 64
	if bE <= 1 {
		goto d1
	}
d2:
	i6 = dw | 2112
	*(*int32)(unsafe.Add(a, uint32(x))) = i6
	aK = e
	aL = d
	aX = B
	aY = D
	aZ = x
	cr = i6
	bh = a3
	aM = ao
	bi = f
	aN = L
	bj = dw
	aO = a2
	aP = c
	bk = dv
	bl = bE
	bm = bF
	goto d
d3:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = 0
	dx = c + 124
	dy = fV
	dz = ao
	dA = a2
	dB = fU
	fW = i7
	dC = bF
	goto au
d4:
	i7 = bE + 1
	i8 = 32
	o9 = *(*int32)(unsafe.Add(a, uint32(a3+i8)))
	fV = *(*int32)(unsafe.Add(a, uint32(o9+i8)))
	if fV != 0 {
		a3 = fV
		i2 = fU
		bE = i7
		goto dY
	}
	goto d3
dZ:
	i3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	fU = base.B2i32(i3&32512 == 25856)
	if i3&32512 == 25856 {
		goto d4
	}
	dv = fU
	goto d0
d1:
	i4 = 32
	o7 = *(*int32)(unsafe.Add(a, uint32(a3+i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(o7+i4)))
	o8 = base.B2i32(i5 == 0)
	if i5 == 0 {
		aK = e
		aL = d
		aX = B
		aY = D
		aZ = x
		cr = o8
		bh = a3
		aM = ao
		bi = f
		aN = L
		bj = dw
		aO = a2
		aP = c
		bk = dv
		bl = bE
		bm = bF
		goto d
	}
	goto d2
av:
	pb = m.G1
	if pb == 2 {
		goto d5
	}
	i9 = z
	dD = z
	fX = L
	dE = z
	dF = z
	dG = z
	bG = dx
	dH = z
	ja = z
	fY = z
	dI = z
	fZ = e
d6:
	ps = m.G1
	if ps == 2 {
		goto d7
	}
	ac = z
d8:
	pz = m.G1
	if pz == 0 {
		goto d9
	}
	dJ = i9
	cu = fX
	cv = ja
ea:
	pB = m.G1
	jd = 0
	if base.B2i32(pB == jd)|base.B2i32(ac == jd) != 0 {
		goto eb
	}
	V = fY
ec:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(ac == 1) != 0 {
		goto ed
	}
	W = dF
ee:
	qO = m.G1
	if qO != 0 {
		goto ef
	}
	gb = base.B2i32(cu == 0)
eg:
	qP = m.G1
	if qP == 0 {
		goto eh
	}
	ju = dG
	jv = dH
ei:
	jw = gb
	jx = dD
	ad = cu
	jy = dE
	ae = ju
	af = jv
	jz = dI
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = m.G1
	if qQ == 0 {
		goto ek
	}
	cy = jw
	a4 = jx
	ap = jy
	ag = jz
el:
	qR = m.G1
	jD = 0
	if ag&base.B2i32(qR == jD) == jD {
		goto em
	}
	gl = cy
en:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(ac == 3) != 0 {
		goto eo
	}
	gn = gl
ep:
	r1 = m.G1
	if r1 == 0 {
		goto eq
	}
	dS = gn
er:
	r2 = m.G1
	if base.B2i32(r2 == 0)|base.B2i32(ac == 4) != 0 {
		goto es
	}
et:
	sQ = m.G1
	if sQ != 0 {
		goto eu
	}
	j5 = 2
ev:
	a5 = j5
ew:
	sR = m.G1
	if base.B2i32(sR == 0)|base.B2i32(ac == 5) != 0 {
		goto ex
	}
	cC = a4
ey:
	sU = m.G1
	if sU != 0 {
		goto ez
	}
	bJ = base.B2i32(cC == 2)
eA:
	sV = m.G1
	if sV == 0 {
		goto eB
	}
	dX = cC
eC:
	sW = m.G1
	if base.B2i32(sW == 0)|base.B2i32(ac == 6) != 0 {
		goto eD
	}
eE:
	sY = m.G1
	if sY == 0 {
		goto eF
	}
	j7 = dX
eG:
	dY = j7
eH:
	s0 = m.G1
	if base.B2i32(s0 == 0)|base.B2i32(ac == 7) != 0 {
		goto eI
	}
eJ:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(ac == 8) != 0 {
		goto eK
	}
eL:
	s5 = m.G1
	if s5 == 0 {
		goto eM
	}
G:
	s8 = m.G1
	if s8 == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ti = m.G1
	if ti == 1 {
		g = e
		h = d
		i = dx
		j = D
		k = x
		l = K
		n = dy
		o = dz
		p = L
		q = E
		r = dA
		s = c
		t = dB
		u = fW
		v = dC
		w = 3
		goto a
	}
	N = kc
	goto aw
d5:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 48
	pf = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(pf)))
	pg = *(*int32)(unsafe.Add(a, uint32(S)))
	ph = *(*int32)(unsafe.Add(a, uint32(S)+8))
	pi = *(*int32)(unsafe.Add(a, uint32(S)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(S)+24))
	pl = *(*int32)(unsafe.Add(a, uint32(S)+28))
	pm = *(*int32)(unsafe.Add(a, uint32(S)+32))
	pn = *(*int32)(unsafe.Add(a, uint32(S)+36))
	po = *(*int32)(unsafe.Add(a, uint32(S)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(S)+44))
	pq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(S)+12))
	i9 = pr
	dD = pi
	fX = pq
	dE = pk
	dF = pm
	dG = pn
	bG = ph
	dH = pj
	ja = pl
	fY = po
	dI = pp
	fZ = pg
	goto d6
c:
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = aB
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 4
	te = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(T))) = fZ
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = cv
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = aA
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th + 48
	kc = 0
	goto H
d7:
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv - 4
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	ac = py
	goto d8
d9:
	jb = m.G0
	jc = jb - 16
	m.G0 = jc
	pA = *(*int32)(unsafe.Add(a, uint32(fX+24)))
	dJ = jb
	cu = pA
	cv = jc
	goto ea
eb:
	f0 = 0
	pC = m.G1
	if pC == 2 {
		goto eO
	}
	jf = f0
	jg = f0
eP:
	pJ = m.G1
	if pJ == 2 {
		goto eQ
	}
	jh = f0
eR:
	pQ = m.G1
	if pQ == 0 {
		goto eS
	}
	dK = jf
	f1 = jg
eT:
	pT = m.G1
	ji = 0
	if base.B2i32(pT == ji)|base.B2i32(jh == ji) != 0 {
		goto eU
	}
	f2 = dK
eV:
	pW = m.G1
	if pW == 0 {
		goto eW
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	p6 = m.G1
	if p6 == 1 {
		as = dJ
		at = dD
		au = cu
		av = dE
		aw = dF
		ax = dG
		ay = dH
		az = fY
		aA = dI
		aB = 0
		goto c
	}
	V = jk
	goto ec
eO:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 8
	pG = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = *(*int32)(unsafe.Add(a, uint32(je)))
	pI = *(*int32)(unsafe.Add(a, uint32(je)+4))
	jf = pH
	jg = pI
	goto eP
eX:
	pX = m.G2
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = 0
	pZ = m.G2
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(pZ))) = p1 + 4
	p2 = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = dK
	*(*int32)(unsafe.Add(a, uint32(jj)+4)) = f1
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 + 8
	jk = 0
	goto I
eQ:
	pK = m.G2
	pL = m.G2
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pK))) = pM - 4
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	jh = pP
	goto eR
eS:
	pR = *(*int32)(unsafe.Add(a, _consts[4]))
	pS = *(*int32)(unsafe.Add(a, _consts[9]))
	dK = pS
	f1 = pR
	goto eT
eU:
	m.StepsLeft = b - 1
	pU = Fn1440(m, dK, f1, 8, 48)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		goto eX
	}
	f2 = pU
	goto eV
eW:
	*(*int32)(unsafe.Add(a, uint32(f2+8))) = 2
	jk = f2
	goto I
ed:
	dL = 0
	p8 = m.G1
	if p8 == 2 {
		goto eY
	}
	jl = dL
	jm = dL
	jn = dL
eZ:
	qg = m.G1
	if qg == 2 {
		goto e0
	}
	dM = dL
e1:
	qn = m.G1
	if qn == 0 {
		goto e2
	}
	cw = jl
	cx = jm
	dN = jn
e3:
	qr = m.G1
	if cx != 0 {
		goto e4
	}
	jo = 1
e5:
	if jo != 0 {
		goto e6
	}
	dO = cw
e7:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(dM == 1) != 0 {
		goto e8
	}
	bH = dO
e9:
	qz = m.G1
	if qz == 0 {
		goto fa
	}
	f5 = cx
fb:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(dM == 2) != 0 {
		goto fc
	}
	js = f5
fd:
	qD = m.G1
	if qD == 0 {
		goto fe
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jt = 1
	qN = m.G1
	if qN == jt {
		as = dJ
		at = dD
		au = cu
		av = dE
		aw = dF
		ax = dG
		ay = dH
		az = V
		aA = dI
		aB = jt
		goto c
	}
	W = ga
	goto ee
eY:
	p9 = m.G2
	qa = m.G2
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = qb - 12
	qc = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(qc)))
	qd = *(*int32)(unsafe.Add(a, uint32(f3)))
	qe = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	qf = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	jl = qd
	jm = qf
	jn = qe
	goto eZ
l:
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = f8
	qG = m.G2
	qH = m.G2
	qI = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qG))) = qI + 4
	qJ = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = f6
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = dN
	qK = m.G2
	qL = m.G2
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = qM + 12
	ga = 0
	goto k
e0:
	qh = m.G2
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(qh))) = qj - 4
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	dM = qm
	goto e1
e2:
	qo = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	qp = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	qq = *(*int32)(unsafe.Add(a, _consts[9]))
	cw = qo
	cx = base.B2i32(qp == 0)
	dN = qq
	goto e3
e4:
	jo = qr
	goto e5
e6:
	qs = m.G1
	jp = 0
	if base.B2i32(qs == jp)|base.B2i32(dM == jp) != 0 {
		goto ff
	}
	f4 = cw
fg:
	qv = m.G1
	if qv == 0 {
		goto fh
	}
	dO = f4
	goto e7
ff:
	m.StepsLeft = b - 1
	qt = Fn1440(m, dN, cw, 8199, 8)
	a = m.M
	b = m.StepsLeft
	qu = m.G1
	if qu == 1 {
		f6 = cw
		f7 = cx
		f8 = 0
		goto l
	}
	f4 = qt
	goto fg
fh:
	ga = f4
	goto k
e8:
	m.StepsLeft = b - 1
	qx = Fn1440(m, dN, dO, 7, 20)
	a = m.M
	b = m.StepsLeft
	jq = 1
	qy = m.G1
	if qy == jq {
		f6 = dO
		f7 = cx
		f8 = jq
		goto l
	}
	bH = qx
	goto e9
fa:
	jr = bH + 12
	*(*int32)(unsafe.Add(a, uint32(jr))) = 0
	f5 = jr
	goto fb
fc:
	m.StepsLeft = b - 1
	qB = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	qC = m.G1
	if qC == 1 {
		f6 = bH
		f7 = f5
		f8 = 2
		goto l
	}
	js = qB
	goto fd
fe:
	*(*int32)(unsafe.Add(a, uint32(bH+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(bH+16))) = js
	ga = bH
	goto k
ef:
	gb = dJ
	goto eg
eh:
	if gb != 0 {
		goto G
	}
	ju = 0
	jv = 1
	goto ei
ek:
	jA = *(*int32)(unsafe.Add(a, uint32(ad+24)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = int32(uint32(jB)>>8) & 127
	cy = jA
	a4 = jB
	ap = jC
	ag = base.B2i32(jC != 101)
	goto el
em:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(ac == 2) != 0 {
		goto fi
	}
	gk = cy
fj:
	rt = m.G1
	if rt == 0 {
		a5 = gk
		goto ew
	}
	gl = gk
	goto en
fi:
	gc = 0
	qT = m.G1
	if qT == 2 {
		goto fk
	}
	ge = cy
	jE = gc
	jF = gc
fl:
	q1 = m.G1
	if q1 == 2 {
		goto fm
	}
	gf = gc
fn:
	q8 = m.G1
	if q8 == 0 {
		goto fo
	}
	dP = ge
	gh = jE
	gi = jF
fp:
	rc = m.G1
	jG = 0
	if base.B2i32(rc == jG)|base.B2i32(gf == jG) != 0 {
		goto fq
	}
	dQ = dP
fr:
	rf = m.G1
	if base.B2i32(rf == 0)|base.B2i32(gf == 1) != 0 {
		goto fs
	}
	jI = dQ
ft:
	ri = m.G1
	if ri == 0 {
		goto fu
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	rs = m.G1
	if rs == 1 {
		as = cy
		at = a4
		au = ad
		av = ap
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 2
		goto c
	}
	gk = jL
	goto fj
fk:
	qU = m.G2
	qV = m.G2
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	*(*int32)(unsafe.Add(a, uint32(qU))) = qW - 12
	qX = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(qX)))
	qY = *(*int32)(unsafe.Add(a, uint32(gd)))
	qZ = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	ge = qY
	jE = q0
	jF = qZ
	goto fl
K:
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = jK
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 4
	ro = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = jJ
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(gj)+8)) = gh
	rp = m.G2
	rq = m.G2
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = rr + 12
	jL = 0
	goto J
fm:
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 - 4
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	gf = q7
	goto fn
fo:
	gg = *(*int32)(unsafe.Add(a, uint32(ge+24)))
	q9 = *(*int32)(unsafe.Add(a, uint32(gg+12)))
	ra = *(*int32)(unsafe.Add(a, uint32(gg+8)))
	rb = *(*int32)(unsafe.Add(a, uint32(gg+4)))
	dP = rb
	gh = ra
	gi = q9
	goto fp
fq:
	m.StepsLeft = b - 1
	rd = Fn4341(m, gi, gh, dP)
	a = m.M
	b = m.StepsLeft
	re = m.G1
	if re == 1 {
		jJ = dP
		jK = 0
		goto K
	}
	dQ = rd
	goto fr
fs:
	m.StepsLeft = b - 1
	rg = Fn4347(m, dQ)
	a = m.M
	b = m.StepsLeft
	jH = 1
	rh = m.G1
	if rh == jH {
		jJ = dQ
		jK = jH
		goto K
	}
	jI = rg
	goto ft
fu:
	jL = jI
	goto J
eo:
	gm = 0
	rv = m.G1
	if rv == 2 {
		goto fv
	}
	jN = gm
	jO = gm
fw:
	rC = m.G1
	if rC == 2 {
		goto fx
	}
	jP = gm
fy:
	rJ = m.G1
	if rJ == 0 {
		goto fz
	}
	dR = jN
	cz = jO
fA:
	rM = m.G1
	if rM == 0 {
		goto fB
	}
fC:
	rN = m.G1
	jS = 0
	if base.B2i32(rN == jS)|base.B2i32(jP == jS) != 0 {
		goto fD
	}
fE:
	rP = m.G1
	if rP == 0 {
		goto fF
	}
fG:
	rQ = m.G1
	if rQ == 0 {
		goto fH
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r0 = m.G1
	if r0 == 1 {
		as = gl
		at = a4
		au = ad
		av = ap
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 3
		goto c
	}
	gn = jU
	goto ep
fv:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 8
	rz = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(rz)))
	rA = *(*int32)(unsafe.Add(a, uint32(jM)))
	rB = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	jN = rB
	jO = rA
	goto fw
fI:
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = 0
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 4
	rW = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = cz
	*(*int32)(unsafe.Add(a, uint32(jT)+4)) = dR
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 8
	jU = 0
	goto L
fx:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 4
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	jP = rI
	goto fy
fz:
	rK = m.G0
	jQ = rK - 16
	m.G0 = jQ
	if uint32(ap) <= 111 {
		goto fJ
	}
	jR = 0
fK:
	dR = jR
	cz = jQ
	goto fA
fJ:
	rL = *(*int32)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[29])))
	jR = rL
	goto fK
fB:
	if dR != 0 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ap
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, cz)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		goto fI
	}
	goto fE
fF:
	base.Wasm_trap_unreachable()
	for {
	}
fH:
	m.G0 = cz + 16
	jU = dR
	goto L
eq:
	*(*int32)(unsafe.Add(a, uint32(cv))) = gn
	dS = a4 >> 15
	goto er
es:
	bI = 0
	r3 = m.G1
	if r3 == 2 {
		goto fL
	}
	cA = fZ
	dT = dS
	gp = 16900429
	cB = cv
	jV = bI
	jW = bI
	jX = bI
	jY = bI
	jZ = bI
fM:
	sh = m.G1
	if sh == 2 {
		goto fN
	}
	dU = bI
fO:
	so = m.G1
	if so == 0 {
		goto fP
	}
	gs = jV
	gt = jW
	dV = jX
	gu = jY
	gv = jZ
fQ:
	ss = m.G1
	j2 = 0
	if base.B2i32(ss == j2)|base.B2i32(dU == j2) != 0 {
		goto fR
	}
	aR = cB
fS:
	sv = m.G1
	if sv == 0 {
		goto fT
	}
	dW = dT
fU:
	sx = m.G1
	if sx == 0 {
		goto fV
	}
fW:
	sy = m.G1
	if base.B2i32(sy == 0)|base.B2i32(dU == 1) != 0 {
		goto fX
	}
m:
	sA = m.G1
	if base.B2i32(sA == 0)|base.B2i32(dU == 2) != 0 {
		goto fY
	}
fZ:
	sC = m.G1
	if sC == 0 {
		goto n
	}
f0:
	sD = m.G1
	if sD == 0 {
		goto f1
	}
n:
	sF = m.G1
	if sF == 0 {
		goto f2
	}
M:
	sP = m.G1
	if sP == 1 {
		as = dS
		at = a4
		au = ad
		av = ap
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 4
		goto c
	}
	goto et
fL:
	r4 = m.G2
	r5 = m.G2
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	*(*int32)(unsafe.Add(a, uint32(r4))) = r6 - 36
	r7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(r7)))
	r8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	r9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	sa = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	sb = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	sc = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	sd = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	se = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	sf = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	sg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cA = r8
	dT = sg
	gp = r9
	cB = sa
	jV = sb
	jW = sc
	jX = sd
	jY = se
	jZ = sf
	goto fM
o:
	sG = m.G2
	sH = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = gy
	sI = m.G2
	sJ = m.G2
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	*(*int32)(unsafe.Add(a, uint32(sI))) = sK + 4
	sL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = gp
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = dV
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = gu
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = gv
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO + 36
	goto M
fN:
	si = m.G2
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(si))) = sk - 4
	sl = m.G2
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	dU = sn
	goto fO
fP:
	sp = m.G0
	gq = sp - 16
	m.G0 = gq
	j0 = cA + 12
	sq = *(*int32)(unsafe.Add(a, uint32(j0)))
	gr = *(*int32)(unsafe.Add(a, uint32(sq)))
	m.StepsLeft = b - 1
	sr = Fn2448(m, cA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gq)+12)) = cB
	if gr != 6 {
		goto f3
	}
	j1 = 0
f4:
	gs = gr
	gt = gq
	dV = j0
	gu = j1
	gv = sr
	goto fQ
f3:
	j1 = gr
	goto f4
fR:
	j3 = 0
	m.StepsLeft = b - 1
	st = Fn1015(m, gu, gv, dT, -1, j3, gp, cB)
	a = m.M
	b = m.StepsLeft
	su = m.G1
	if su == 1 {
		gw = dT
		gx = cB
		gy = j3
		goto o
	}
	aR = st
	goto fS
fT:
	switch gs {
	case 0:
		goto f0
	default:
		goto n
	case 2:
	}
	sw = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = aR
	dW = base.B2i32(aR == 0)
	goto fU
fV:
	if dW != 0 {
		goto m
	}
	if aR&3 != 0 {
		goto m
	}
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn1499(m, cA, aR)
	a = m.M
	b = m.StepsLeft
	j4 = 1
	sz = m.G1
	if sz == j4 {
		gw = dW
		gx = aR
		gy = j4
		goto o
	}
	goto m
fY:
	m.StepsLeft = b - 1
	Fn1170(m, aR)
	a = m.M
	b = m.StepsLeft
	sB = m.G1
	if sB == 1 {
		gw = dW
		gx = aR
		gy = 2
		goto o
	}
	goto fZ
f1:
	sE = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(sE))) = 6
	goto n
f2:
	m.G0 = gt + 16
	goto M
eu:
	j5 = dS
	goto ev
ex:
	m.StepsLeft = b - 1
	sS = Fn1647(m, V, a5)
	a = m.M
	b = m.StepsLeft
	sT = m.G1
	if sT == 1 {
		as = a5
		at = a4
		au = ad
		av = ap
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 5
		goto c
	}
	cC = sS
	goto ey
ez:
	bJ = ap
	goto eA
eB:
	if bJ != 0 {
		dY = cC
		goto eH
	}
	dX = cC >> 1
	goto eC
eD:
	m.StepsLeft = b - 1
	Fn181(m, W, dX, 0)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		as = a5
		at = dX
		au = ad
		av = bJ
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 6
		goto c
	}
	goto eE
eF:
	sZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	j6 = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = j6
	j7 = j6
	goto eG
eI:
	m.StepsLeft = b - 1
	s1 = Fn1661(m, V, a5, af)
	a = m.M
	b = m.StepsLeft
	s2 = m.G1
	if s2 == 1 {
		as = a5
		at = dY
		au = ad
		av = bJ
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 7
		goto c
	}
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn181(m, W, ae, 6)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		as = a5
		at = dY
		au = ad
		av = bJ
		aw = W
		ax = ae
		ay = af
		az = V
		aA = ag
		aB = 8
		goto c
	}
	goto eL
eM:
	s6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	j8 = 1
	j9 = s6 + j8
	*(*int32)(unsafe.Add(a, uint32(bG))) = j9
	ka = 32
	s7 = *(*int32)(unsafe.Add(a, uint32(ad+ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(s7+ka)))
	if kb != 0 {
		jw = j9
		jx = dY
		ad = kb
		jy = bJ
		ae = ae + j8
		af = af + 2
		jz = ag
		goto ej
	}
	goto G
eN:
	m.G0 = cv + 16
	kc = W
	goto H
ax:
	tk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cD = tk
	goto ay
az:
	m.StepsLeft = b - 1
	tm = Fn1547(m, cD, 8)
	a = m.M
	b = m.StepsLeft
	tn = m.G1
	if tn == 1 {
		g = e
		h = d
		i = cD
		j = D
		k = x
		l = K
		n = dy
		o = dz
		p = L
		q = E
		r = dA
		s = c
		t = dB
		u = N
		v = dC
		w = 4
		goto a
	}
	bK = tm
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	kd = bK + 4
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(kd))) = gz
	ke = kd
	kf = gz
	ah = bK + 8
	kg = gz
	ai = e + 12
	goto aC
aE:
	kk = cE + 32
	tq = *(*int32)(unsafe.Add(a, uint32(kk)))
	tr = *(*int32)(unsafe.Add(a, uint32(tq+24)))
	kl = *(*int32)(unsafe.Add(a, uint32(N)))
	if kl&8192 != 0 {
		goto f5
	}
	ts = *(*int32)(unsafe.Add(a, uint32(N+16)))
	tt = *(*int32)(unsafe.Add(a, uint32(N+8)))
	km = ts
	dZ = tt
f6:
	gC = 2
	if dZ == 0 {
		d0 = gC
		goto p
	}
	if O < 0 {
		goto f7
	}
	if dZ <= O {
		d0 = gC
		goto p
	}
	ko = O
f8:
	tu = *(*int32)(unsafe.Add(a, uint32(km+ko<<2)))
	d0 = tu
p:
	X = tr
	d1 = base.B2i32(d0 == 0)
	Y = kk
	goto aF
f5:
	km = N + 8
	dZ = int32(uint32(kl)>>15) & 127
	goto f6
f7:
	kn = dZ + O
	if 0 <= kn {
		ko = kn
		goto f8
	}
	d0 = gC
	goto p
aG:
	if d1 != 0 {
		a6 = X
		kY = d1
		cJ = aS
		cK = cE
		cL = gA
		cM = gB
		goto aZ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = int32(uint32(kq)>>8) & 127
	bL = kq
	cF = kp
	aC = base.B2i32(kr != 101)
	Z = kr
	goto aH
aI:
	ks = tw
	goto aJ
aK:
	tx = m.G1
	if base.B2i32(tx == 0)|base.B2i32(f == 5) != 0 {
		goto f9
	}
	gL = cF
ga:
	t8 = m.G1
	if t8 == 0 {
		kV = bL
		bN = gL
		goto aU
	}
	gM = gL
	goto aL
f9:
	gD = 0
	ty = m.G1
	if ty == 2 {
		goto gb
	}
	gF = cF
	kt = gD
	ku = gD
gc:
	tG = m.G1
	if tG == 2 {
		goto gd
	}
	gG = gD
ge:
	tN = m.G1
	if tN == 0 {
		goto gf
	}
	d2 = gF
	gI = kt
	gJ = ku
gg:
	tR = m.G1
	kv = 0
	if base.B2i32(tR == kv)|base.B2i32(gG == kv) != 0 {
		goto gh
	}
	d3 = d2
gi:
	tU = m.G1
	if base.B2i32(tU == 0)|base.B2i32(gG == 1) != 0 {
		goto gj
	}
	kx = d3
gk:
	tX = m.G1
	if tX == 0 {
		goto gl
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	t7 = m.G1
	if t7 == 1 {
		g = e
		h = d
		i = X
		j = bL
		k = aS
		l = ah
		n = O
		o = cF
		p = ai
		q = E
		r = Y
		s = c
		t = aC
		u = N
		v = Z
		w = 5
		goto a
	}
	gL = kA
	goto ga
gb:
	tz = m.G2
	tA = m.G2
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	*(*int32)(unsafe.Add(a, uint32(tz))) = tB - 12
	tC = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(tC)))
	tD = *(*int32)(unsafe.Add(a, uint32(gE)))
	tE = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(gE)+8))
	gF = tD
	kt = tF
	ku = tE
	goto gc
O:
	tY = m.G2
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = kz
	t0 = m.G2
	t1 = m.G2
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	*(*int32)(unsafe.Add(a, uint32(t0))) = t2 + 4
	t3 = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(t3)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = ky
	*(*int32)(unsafe.Add(a, uint32(gK)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(gK)+8)) = gI
	t4 = m.G2
	t5 = m.G2
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t4))) = t6 + 12
	kA = 0
	goto N
gd:
	tH = m.G2
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tH))) = tJ - 4
	tK = m.G2
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	gG = tM
	goto ge
gf:
	gH = *(*int32)(unsafe.Add(a, uint32(gF+24)))
	tO = *(*int32)(unsafe.Add(a, uint32(gH+12)))
	tP = *(*int32)(unsafe.Add(a, uint32(gH+8)))
	tQ = *(*int32)(unsafe.Add(a, uint32(gH+4)))
	d2 = tQ
	gI = tP
	gJ = tO
	goto gg
gh:
	m.StepsLeft = b - 1
	tS = Fn4341(m, gJ, gI, d2)
	a = m.M
	b = m.StepsLeft
	tT = m.G1
	if tT == 1 {
		ky = d2
		kz = 0
		goto O
	}
	d3 = tS
	goto gi
gj:
	m.StepsLeft = b - 1
	tV = Fn4347(m, d3)
	a = m.M
	b = m.StepsLeft
	kw = 1
	tW = m.G1
	if tW == kw {
		ky = d3
		kz = kw
		goto O
	}
	kx = tV
	goto gk
gl:
	kA = kx
	goto N
aM:
	gN = 0
	ua = m.G1
	if ua == 2 {
		goto gm
	}
	kC = gN
	kD = gN
gn:
	uh = m.G1
	if uh == 2 {
		goto gp
	}
	kE = gN
gq:
	uo = m.G1
	if uo == 0 {
		goto gr
	}
	d4 = kC
	cG = kD
gs:
	ur = m.G1
	if ur == 0 {
		goto gt
	}
gu:
	us = m.G1
	kH = 0
	if base.B2i32(us == kH)|base.B2i32(kE == kH) != 0 {
		goto gv
	}
gw:
	uu = m.G1
	if uu == 0 {
		goto gx
	}
gy:
	uv = m.G1
	if uv == 0 {
		goto gz
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	uF = m.G1
	if uF == 1 {
		g = e
		h = d
		i = X
		j = bL
		k = aS
		l = ah
		n = O
		o = gM
		p = ai
		q = E
		r = Y
		s = c
		t = aC
		u = N
		v = Z
		w = 6
		goto a
	}
	gO = kJ
	goto aN
gm:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 8
	ue = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(ue)))
	uf = *(*int32)(unsafe.Add(a, uint32(kB)))
	ug = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	kC = ug
	kD = uf
	goto gn
gA:
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(ux))) = 0
	uy = m.G2
	uz = m.G2
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	*(*int32)(unsafe.Add(a, uint32(uy))) = uA + 4
	uB = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = cG
	*(*int32)(unsafe.Add(a, uint32(kI)+4)) = d4
	uC = m.G2
	uD = m.G2
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = uE + 8
	kJ = 0
	goto P
gp:
	ui = m.G2
	uj = m.G2
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uk - 4
	ul = m.G2
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	kE = un
	goto gq
gr:
	up = m.G0
	kF = up - 16
	m.G0 = kF
	if uint32(Z) <= 111 {
		goto gB
	}
	kG = 0
gC:
	d4 = kG
	cG = kF
	goto gs
gB:
	uq = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[29])))
	kG = uq
	goto gC
gt:
	if d4 != 0 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = Z
	goto gu
gv:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, cG)
	a = m.M
	b = m.StepsLeft
	ut = m.G1
	if ut == 1 {
		goto gA
	}
	goto gw
gx:
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	m.G0 = cG + 16
	kJ = d4
	goto P
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gO
	d5 = c + 16
	d6 = bL >> 15
	goto aP
aQ:
	bM = 0
	uI = m.G1
	if uI == 2 {
		goto gD
	}
	cH = e
	d7 = d6
	gP = 16900429
	cI = d5
	kK = bM
	kL = bM
	kM = bM
	kN = bM
	kO = bM
gE:
	uW = m.G1
	if uW == 2 {
		goto gF
	}
	d8 = bM
gG:
	u3 = m.G1
	if u3 == 0 {
		goto gH
	}
	gS = kK
	gT = kL
	d9 = kM
	gU = kN
	gV = kO
gI:
	u7 = m.G1
	kR = 0
	if base.B2i32(u7 == kR)|base.B2i32(d8 == kR) != 0 {
		goto gJ
	}
	aT = cI
gK:
	va = m.G1
	if va == 0 {
		goto gL
	}
	ea = d7
gM:
	vc = m.G1
	if vc == 0 {
		goto gN
	}
gO:
	vd = m.G1
	if base.B2i32(vd == 0)|base.B2i32(d8 == 1) != 0 {
		goto gP
	}
q:
	vf = m.G1
	if base.B2i32(vf == 0)|base.B2i32(d8 == 2) != 0 {
		goto gQ
	}
gR:
	vh = m.G1
	if vh == 0 {
		goto r
	}
gS:
	vi = m.G1
	if vi == 0 {
		goto gT
	}
r:
	vk = m.G1
	if vk == 0 {
		goto gU
	}
Q:
	vu = m.G1
	if vu == 1 {
		g = e
		h = d
		i = X
		j = d5
		k = aS
		l = ah
		n = O
		o = d6
		p = ai
		q = E
		r = Y
		s = c
		t = aC
		u = N
		v = Z
		w = 7
		goto a
	}
	goto aR
gD:
	uJ = m.G2
	uK = m.G2
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = uL - 36
	uM = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(uM)))
	uN = *(*int32)(unsafe.Add(a, uint32(aD)))
	uO = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	uQ = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	uR = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	uT = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	uU = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	uV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cH = uN
	d7 = uV
	gP = uO
	cI = uP
	kK = uQ
	kL = uR
	kM = uS
	kN = uT
	kO = uU
	goto gE
s:
	vl = m.G2
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	*(*int32)(unsafe.Add(a, uint32(vm))) = gY
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp + 4
	vq = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(vq)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cH
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = gP
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = gS
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = gT
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = d9
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = gU
	*(*int32)(unsafe.Add(a, uint32(aE)+32)) = gV
	vr = m.G2
	vs = m.G2
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(vr))) = vt + 36
	goto Q
gF:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 4
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	d8 = u2
	goto gG
gH:
	u4 = m.G0
	gQ = u4 - 16
	m.G0 = gQ
	kP = cH + 12
	u5 = *(*int32)(unsafe.Add(a, uint32(kP)))
	gR = *(*int32)(unsafe.Add(a, uint32(u5)))
	m.StepsLeft = b - 1
	u6 = Fn2448(m, cH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gQ)+12)) = cI
	if gR != 6 {
		goto gV
	}
	kQ = 0
gW:
	gS = gR
	gT = gQ
	d9 = kP
	gU = kQ
	gV = u6
	goto gI
gV:
	kQ = gR
	goto gW
gJ:
	kS = 0
	m.StepsLeft = b - 1
	u8 = Fn1015(m, gU, gV, d7, -1, kS, gP, cI)
	a = m.M
	b = m.StepsLeft
	u9 = m.G1
	if u9 == 1 {
		gW = d7
		gX = cI
		gY = kS
		goto s
	}
	aT = u8
	goto gK
gL:
	switch gS {
	case 0:
		goto gS
	default:
		goto r
	case 2:
	}
	vb = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = aT
	ea = base.B2i32(aT == 0)
	goto gM
gN:
	if ea != 0 {
		goto q
	}
	if aT&3 != 0 {
		goto q
	}
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1499(m, cH, aT)
	a = m.M
	b = m.StepsLeft
	kT = 1
	ve = m.G1
	if ve == kT {
		gW = ea
		gX = aT
		gY = kT
		goto s
	}
	goto q
gQ:
	m.StepsLeft = b - 1
	Fn1170(m, aT)
	a = m.M
	b = m.StepsLeft
	vg = m.G1
	if vg == 1 {
		gW = ea
		gX = aT
		gY = 2
		goto s
	}
	goto gR
gT:
	vj = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = 6
	goto r
gU:
	m.G0 = gT + 16
	goto Q
aS:
	kU = d6
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(ah+aS<<2))) = bN
	kW = aS + 1
	kX = base.B2i32(X == 0)
	if X == 0 {
		k1 = X
		ee = kX
		ef = kW
		k2 = bN
		eg = aC
		eh = Z
		goto a4
	}
	eb = kX
	ec = kW
	goto aW
aX:
	m.StepsLeft = b - 1
	vy = Fn2254(m, e, d, X, 0)
	a = m.M
	b = m.StepsLeft
	vz = m.G1
	if vz == 1 {
		g = e
		h = d
		i = X
		j = eb
		k = ec
		l = ah
		n = O
		o = bN
		p = ai
		q = E
		r = Y
		s = c
		t = aC
		u = N
		v = Z
		w = 8
		goto a
	}
	gZ = vy
	goto aY
a0:
	kZ = base.B2i32(a6 == 0)
	if a6 == 0 {
		el = a6
		cP = kZ
		cQ = cJ
		em = cK
		cR = cL
		cS = cM
		goto f
	}
	ed = kZ
	goto a1
a2:
	k0 = 1
	m.StepsLeft = b - 1
	vD = Fn2254(m, e, d, a6, k0)
	a = m.M
	b = m.StepsLeft
	vE = m.G1
	if vE == k0 {
		g = e
		h = d
		i = a6
		j = ed
		k = cJ
		l = ah
		n = O
		o = cK
		p = ai
		q = E
		r = Y
		s = c
		t = cL
		u = N
		v = cM
		w = 9
		goto a
	}
	g0 = vD
	goto a3
a5:
	vH = *(*int32)(unsafe.Add(a, uint32(ai)))
	k3 = vH + 52
	vI = *(*int32)(unsafe.Add(a, uint32(k3)))
	ei = k3
	cN = vI
	goto a6
a7:
	k4 = vJ
	goto a8
a9:
	vK = m.G1
	if base.B2i32(vK == 0)|base.B2i32(f == 10) != 0 {
		goto gX
	}
	g4 = ei
gY:
	wg = m.G1
	if wg != 0 {
		goto gZ
	}
	la = g4 >> 1
g0:
	g5 = g4
	ek = la
	goto ba
gX:
	vL = m.G1
	if vL == 2 {
		goto g1
	}
	g1 = e
g2:
	vS = m.G1
	if vS == 2 {
		goto g3
	}
	k5 = 0
g4:
	vZ = m.G1
	if vZ == 0 {
		goto g5
	}
	ej = g1
g6:
	v1 = m.G1
	k7 = 0
	if base.B2i32(v1 == k7)|base.B2i32(k5 == k7) != 0 {
		goto g7
	}
	k8 = ej
g8:
	v4 = m.G1
	if v4 == 0 {
		goto g9
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	wf = m.G1
	if wf == 1 {
		g = e
		h = d
		i = ei
		j = ee
		k = ef
		l = ah
		n = O
		o = cN
		p = ai
		q = E
		r = Y
		s = c
		t = eg
		u = N
		v = eh
		w = 10
		goto a
	}
	g4 = g3
	goto gY
g1:
	vM = m.G2
	vN = m.G2
	vO = *(*int32)(unsafe.Add(a, uint32(vN)))
	*(*int32)(unsafe.Add(a, uint32(vM))) = vO - 4
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	g1 = vR
	goto g2
ha:
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v6))) = 0
	v7 = m.G2
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	k9 = 4
	*(*int32)(unsafe.Add(a, uint32(v7))) = v9 + k9
	wa = m.G2
	wb = *(*int32)(unsafe.Add(a, uint32(wa)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = ej
	wc = m.G2
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(wc))) = we + k9
	g3 = 0
	goto t
g3:
	vT = m.G2
	vU = m.G2
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	*(*int32)(unsafe.Add(a, uint32(vT))) = vV - 4
	vW = m.G2
	vX = *(*int32)(unsafe.Add(a, uint32(vW)))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	k5 = vY
	goto g4
g5:
	v0 = *(*int32)(unsafe.Add(a, uint32(g1+8)))
	g2 = *(*int32)(unsafe.Add(a, uint32(v0 - -64)))
	if !(0 <= g2+1073741824) {
		ej = g2
		goto g6
	}
	k6 = 1
	g3 = g2<<(uint(k6)%32) | k6
	goto t
g7:
	m.StepsLeft = b - 1
	v2 = Fn360(m, ej)
	a = m.M
	b = m.StepsLeft
	v3 = m.G1
	if v3 == 1 {
		goto ha
	}
	k8 = v2
	goto g8
g9:
	g3 = k8
	goto t
gZ:
	la = cN
	goto g0
bb:
	lb = 0
	m.StepsLeft = b - 1
	wi = Fn2244(m, e, ek, -1, 17, lb, lb)
	a = m.M
	b = m.StepsLeft
	wj = m.G1
	if wj == 1 {
		g = e
		h = d
		i = g5
		j = ee
		k = ef
		l = ah
		n = O
		o = ek
		p = ai
		q = E
		r = Y
		s = c
		t = eg
		u = N
		v = eh
		w = 11
		goto a
	}
	cO = wi
	goto bc
bd:
	lc = cO + 8
	ld = d + 12
	g6 = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = g6
	*(*int32)(unsafe.Add(a, uint32(ld))) = cO
	le = g6 + 4
	*(*int32)(unsafe.Add(a, uint32(le))) = cO
	lf = le
	lg = g6
	lh = lc
	goto be
bf:
	li = O + 1
	wm = *(*int32)(unsafe.Add(a, uint32(Y)))
	g7 = wm + 32
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if g8 != 0 {
		kh = g7
		ki = cP
		aS = cQ
		O = li
		cE = g8
		kj = Y
		gA = cR
		gB = cS
		goto aD
	}
	lj = g7
	lk = li
	ll = g8
	goto bg
bh:
	P = E
	Q = c
	goto b
bj:
	lo = aU + 24
	wp = *(*int32)(unsafe.Add(a, uint32(lo)))
	g9 = lo
	en = wp
	goto bk
bl:
	if en != 0 {
		hh = g9
		er = en
		goto bu
	}
	wr = *(*int32)(unsafe.Add(a, uint32(e+12)))
	lp = wr + 52
	ws = *(*int32)(unsafe.Add(a, uint32(lp)))
	eo = lp
	cW = ws
	goto bm
bn:
	lq = wt
	goto bo
bp:
	wu = m.G1
	if base.B2i32(wu == 0)|base.B2i32(f == 12) != 0 {
		goto hb
	}
	hd = eo
hc:
	w0 = m.G1
	if w0 != 0 {
		goto hd
	}
	lw = hd >> 1
he:
	he = hd
	eq = lw
	goto bq
hb:
	wv = m.G1
	if wv == 2 {
		goto hf
	}
	ha = e
hg:
	wC = m.G1
	if wC == 2 {
		goto hh
	}
	lr = 0
hi:
	wJ = m.G1
	if wJ == 0 {
		goto hj
	}
	ep = ha
hk:
	wL = m.G1
	lt = 0
	if base.B2i32(wL == lt)|base.B2i32(lr == lt) != 0 {
		goto hl
	}
	lu = ep
hm:
	wO = m.G1
	if wO == 0 {
		goto hn
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	wZ = m.G1
	if wZ == 1 {
		g = e
		h = d
		i = aU
		j = aF
		k = aG
		l = eo
		n = cT
		o = cW
		p = bO
		q = cU
		r = cV
		s = c
		t = bP
		u = bQ
		v = bR
		w = 12
		goto a
	}
	hd = hc
	goto hc
hf:
	ww = m.G2
	wx = m.G2
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ww))) = wy - 4
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	ha = wB
	goto hg
ho:
	wP = m.G2
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)))
	*(*int32)(unsafe.Add(a, uint32(wQ))) = 0
	wR = m.G2
	wS = m.G2
	wT = *(*int32)(unsafe.Add(a, uint32(wS)))
	lv = 4
	*(*int32)(unsafe.Add(a, uint32(wR))) = wT + lv
	wU = m.G2
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	*(*int32)(unsafe.Add(a, uint32(wV))) = ep
	wW = m.G2
	wX = m.G2
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = wY + lv
	hc = 0
	goto u
hh:
	wD = m.G2
	wE = m.G2
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = wF - 4
	wG = m.G2
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	lr = wI
	goto hi
hj:
	wK = *(*int32)(unsafe.Add(a, uint32(ha+8)))
	hb = *(*int32)(unsafe.Add(a, uint32(wK - -64)))
	if !(0 <= hb+1073741824) {
		ep = hb
		goto hk
	}
	ls = 1
	hc = hb<<(uint(ls)%32) | ls
	goto u
hl:
	m.StepsLeft = b - 1
	wM = Fn360(m, ep)
	a = m.M
	b = m.StepsLeft
	wN = m.G1
	if wN == 1 {
		goto ho
	}
	lu = wM
	goto hm
hn:
	hc = lu
	goto u
hd:
	lw = cW
	goto he
br:
	lx = 0
	m.StepsLeft = b - 1
	w2 = Fn2244(m, e, eq, -1, 17, lx, lx)
	a = m.M
	b = m.StepsLeft
	w3 = m.G1
	if w3 == 1 {
		g = e
		h = d
		i = aU
		j = aF
		k = aG
		l = he
		n = cT
		o = eq
		p = bO
		q = cU
		r = cV
		s = c
		t = bP
		u = bQ
		v = bR
		w = 13
		goto a
	}
	bS = w2
	goto bs
bt:
	hf = d + 12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bS+8))) = hg
	*(*int32)(unsafe.Add(a, uint32(hf))) = bS
	ly = hg + 4
	*(*int32)(unsafe.Add(a, uint32(ly))) = bS
	lA = ly
	lB = hf
	lC = bS
	hi = hg
	goto bx
bv:
	m.StepsLeft = b - 1
	w6 = Fn2254(m, e, d, er, 0)
	a = m.M
	b = m.StepsLeft
	w7 = m.G1
	if w7 == 1 {
		g = e
		h = d
		i = aU
		j = aF
		k = aG
		l = hh
		n = cT
		o = er
		p = bO
		q = cU
		r = cV
		s = c
		t = bP
		u = bQ
		v = bR
		w = 14
		goto a
	}
	lz = w6
	goto bw
by:
	w9 = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	lD = 1
	lE = *(*int32)(unsafe.Add(a, uint32(aU)))
	xa = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (0 - xa&lD) & 6
	es = c + 32
	et = lE >> 15
	hj = lE
	eu = w9
	ev = lD
	goto bz
bA:
	lF = 1
	m.StepsLeft = b - 1
	xc = Fn2247(m, e, et, eu, 35, lF, es)
	a = m.M
	b = m.StepsLeft
	xd = m.G1
	if xd == lF {
		g = e
		h = d
		i = es
		j = aF
		k = aG
		l = et
		n = hj
		o = eu
		p = bO
		q = hi
		r = ev
		s = c
		t = bP
		u = bQ
		v = bR
		w = 15
		goto a
	}
	cX = xc
	goto bB
bC:
	lG = d + 12
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(cX+8))) = lH
	*(*int32)(unsafe.Add(a, uint32(lG))) = cX
	*(*int32)(unsafe.Add(a, uint32(lH+4))) = cX
	lI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if lI&1 != 0 {
		goto hp
	}
hq:
	if aG == 0 {
		P = ev
		Q = c
		goto b
	}
	lJ = 1
	xf = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = xf | lJ
	P = lJ
	Q = c
	goto b
hp:
	*(*int32)(unsafe.Add(a, uint32(aF))) = lI & -2
	goto hq
bE:
	if F != 0 {
		goto hr
	}
hs:
	lN = C + 24
	xi = *(*int32)(unsafe.Add(a, uint32(lN)))
	eA = 0
	eB = lN
	eC = xi
	goto bF
hr:
	xh = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = xh | 1
	goto hs
bG:
	lO = 0
	m.StepsLeft = b - 1
	xk = Fn2369(m, e, d, eC, H, lO, lO)
	a = m.M
	b = m.StepsLeft
	xl = m.G1
	if xl == 1 {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = eA
		n = eB
		o = eC
		p = hk
		q = ew
		r = hl
		s = c
		t = ex
		u = ey
		v = ez
		w = 16
		goto a
	}
	aa = xk
	goto bH
bI:
	lP = *(*int32)(unsafe.Add(a, uint32(C+28)))
	xn = *(*int32)(unsafe.Add(a, uint32(lP)))
	hm = lP
	eD = base.B2i32(xn&32512 != 11008)
	goto bJ
bK:
	if eD != 0 {
		eN = eA
		eO = eB
		eP = hm
		eQ = eD
		eR = ew
		eS = ex
		eT = ey
		eU = ez
		goto b7
	}
	lQ = 0
	lR = lQ
	bT = e + 12
	lS = lQ
	goto bL
bN:
	xq = *(*int32)(unsafe.Add(a, uint32(eE+24)))
	lV = eE + 32
	xr = *(*int32)(unsafe.Add(a, uint32(lV)))
	aj = xq
	bY = lV
	bZ = xr
	goto bO
bP:
	if bZ == 0 {
		goto ht
	}
	if aj != 0 {
		b1 = aj
		cZ = bZ
		goto g
	}
	xv = *(*int32)(unsafe.Add(a, uint32(bT)))
	xw = *(*int32)(unsafe.Add(a, uint32(xv+52)))
	cY = xw
	goto bQ
ht:
	lW = *(*int32)(unsafe.Add(a, uint32(aj)))
	xt = base.B2i32(lW&32512 != 11520)
	if lW&32512 != 11520 {
		b1 = aj
		cZ = xt
		goto g
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(aj+28))))
	hn = xu & 1
	if hn != 0 {
		b1 = aj
		cZ = hn
		goto g
	}
	aV = aj
	eH = aj
	a7 = hn
	a8 = bW
	a9 = bX
	goto B
bR:
	lX = xx
	goto bS
bT:
	xy = m.G1
	if base.B2i32(xy == 0)|base.B2i32(f == 17) != 0 {
		goto hu
	}
	hr = cY
hv:
	x4 = m.G1
	if x4 != 0 {
		goto hw
	}
	l9 = hr >> 1
hx:
	eG = l9
	goto bU
hu:
	xz = m.G1
	if xz == 2 {
		goto hy
	}
	ho = e
hz:
	xG = m.G1
	if xG == 2 {
		goto hA
	}
	lY = 0
hB:
	xN = m.G1
	if xN == 0 {
		goto hC
	}
	eF = ho
hD:
	xP = m.G1
	l6 = 0
	if base.B2i32(xP == l6)|base.B2i32(lY == l6) != 0 {
		goto hE
	}
	l7 = eF
hF:
	xS = m.G1
	if xS == 0 {
		goto hG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	x3 = m.G1
	if x3 == 1 {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = bU
		n = cY
		o = bY
		p = bT
		q = bV
		r = aa
		s = c
		t = bZ
		u = bW
		v = bX
		w = 17
		goto a
	}
	hr = hq
	goto hv
hy:
	xA = m.G2
	xB = m.G2
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	*(*int32)(unsafe.Add(a, uint32(xA))) = xC - 4
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	ho = xF
	goto hz
hH:
	xT = m.G2
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	*(*int32)(unsafe.Add(a, uint32(xU))) = 0
	xV = m.G2
	xW = m.G2
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	l8 = 4
	*(*int32)(unsafe.Add(a, uint32(xV))) = xX + l8
	xY = m.G2
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = eF
	x0 = m.G2
	x1 = m.G2
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)))
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2 + l8
	hq = 0
	goto v
hA:
	xH = m.G2
	xI = m.G2
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xH))) = xJ - 4
	xK = m.G2
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	lY = xM
	goto hB
hC:
	xO = *(*int32)(unsafe.Add(a, uint32(ho+8)))
	hp = *(*int32)(unsafe.Add(a, uint32(xO - -64)))
	if !(0 <= hp+1073741824) {
		eF = hp
		goto hD
	}
	lZ = 1
	hq = hp<<(uint(lZ)%32) | lZ
	goto v
hE:
	m.StepsLeft = b - 1
	xQ = Fn360(m, eF)
	a = m.M
	b = m.StepsLeft
	xR = m.G1
	if xR == 1 {
		goto hH
	}
	l7 = xQ
	goto hF
hG:
	hq = l7
	goto v
hw:
	l9 = hr
	goto hx
bV:
	ma = 0
	m.StepsLeft = b - 1
	x6 = Fn2244(m, e, eG, -1, 17, ma, ma)
	a = m.M
	b = m.StepsLeft
	x7 = m.G1
	if x7 == 1 {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = bU
		n = eG
		o = bY
		p = bT
		q = bV
		r = aa
		s = c
		t = bZ
		u = bW
		v = bX
		w = 18
		goto a
	}
	b0 = x6
	goto bW
bX:
	hs = d + 12
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(b0+8))) = ht
	*(*int32)(unsafe.Add(a, uint32(hs))) = b0
	mb = ht + 4
	*(*int32)(unsafe.Add(a, uint32(mb))) = b0
	aV = bU
	eH = b0
	a7 = mb
	a8 = hs
	a9 = ht
	goto B
bY:
	m.StepsLeft = b - 1
	ya = Fn2254(m, e, d, b1, 0)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = bU
		n = b1
		o = bY
		p = bT
		q = bV
		r = aa
		s = c
		t = cZ
		u = bW
		v = bX
		w = 19
		goto a
	}
	mc = ya
	goto bZ
b0:
	md = bV + 1
	hu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hu != 0 {
		bU = aV
		lT = eH
		eE = hu
		bV = md
		lU = a7
		bW = a8
		bX = a9
		goto bM
	}
	me = hu
	eI = md
	goto b1
b2:
	ye = *(*int32)(unsafe.Add(a, uint32(C+20)))
	yf = *(*int32)(unsafe.Add(a, uint32(C)))
	mf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = (eI-base.B2i32(aV != 0))<<(uint(mf)%32) | mf
	eJ = c - -64
	eK = ye
	eL = yf >> 15
	goto b3
b4:
	mg = 1
	m.StepsLeft = b - 1
	yh = Fn2247(m, e, eL, eK, 34, mg, eJ)
	a = m.M
	b = m.StepsLeft
	yi = m.G1
	if yi == mg {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = aV
		n = eJ
		o = eK
		p = eL
		q = eI
		r = aa
		s = c
		t = a7
		u = a8
		v = a9
		w = 20
		goto a
	}
	ba = yh
	goto b5
b6:
	hv = ba + 8
	mh = d + 12
	eM = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = eM
	*(*int32)(unsafe.Add(a, uint32(mh))) = ba
	*(*int32)(unsafe.Add(a, uint32(eM+4))) = ba
	yk = *(*int32)(unsafe.Add(a, uint32(C+24)))
	mi = *(*int32)(unsafe.Add(a, uint32(yk)))
	mj = base.B2i32(mi&32512 == 11008)
	if mi&32512 == 11008 {
		hx = aV
		mn = mj
		mo = ba
		hy = hv
		hz = eM
		hA = a7
		hB = a8
		hC = a9
		goto cc
	}
	mz = C
	c1 = aV
	hG = mj
	hH = ba
	hI = hv
	hJ = eM
	c2 = aa
	hK = a7
	hL = a8
	hM = a9
	goto cj
b8:
	m.StepsLeft = b - 1
	ym = Fn2254(m, e, d, eP, 0)
	a = m.M
	b = m.StepsLeft
	yn = m.G1
	if yn == 1 {
		g = e
		h = d
		i = C
		j = H
		k = F
		l = eN
		n = eO
		o = eP
		p = eQ
		q = eR
		r = aa
		s = c
		t = eS
		u = eT
		v = eU
		w = 21
		goto a
	}
	hw = ym
	goto b9
ca:
	yp = *(*int32)(unsafe.Add(a, uint32(eO)))
	mk = *(*int32)(unsafe.Add(a, uint32(yp)))
	ml = base.B2i32(mk&32512 != 11008)
	if mk&32512 != 11008 {
		fD = e
		fE = d
		fF = C
		nx = H
		ie = F
		ig = eN
		ih = ml
		ii = hw
		ij = f
		ik = eQ
		il = eR
		fG = aa
		fH = c
		im = eS
		in = eT
		io = eU
		goto de
	}
	mm = ml
	goto cb
cd:
	yr = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ys = *(*int32)(unsafe.Add(a, uint32(C)))
	yt = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = (0 - yt&1) & 6
	eV = c + 48
	eW = ys >> 15
	eX = yr
	goto ce
cf:
	mp = 1
	m.StepsLeft = b - 1
	yv = Fn2247(m, e, eW, eX, 35, mp, eV)
	a = m.M
	b = m.StepsLeft
	yw = m.G1
	if yw == mp {
		g = e
		h = d
		i = eV
		j = H
		k = F
		l = hx
		n = eW
		o = eX
		p = hy
		q = hz
		r = aa
		s = c
		t = hA
		u = hB
		v = hC
		w = 22
		goto a
	}
	c0 = yv
	goto cg
ch:
	hD = d + 12
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(c0+8))) = hE
	*(*int32)(unsafe.Add(a, uint32(hD))) = c0
	*(*int32)(unsafe.Add(a, uint32(hE+4))) = c0
	hF = *(*int32)(unsafe.Add(a, uint32(H)))
	mq = 0
	mr = base.B2i32(hF&1 == mq)
	if mr == mq {
		goto hI
	}
	mt = mr
hJ:
	mu = mt
	mv = hD
	mw = hF
	mx = hE
	my = aa + 1
	goto ci
hI:
	ms = hF & -2
	*(*int32)(unsafe.Add(a, uint32(H))) = ms
	mt = ms
	goto hJ
ck:
	if c1 == 0 {
		P = c2
		Q = c
		goto b
	}
	yz = *(*int32)(unsafe.Add(a, uint32(F)))
	mA = yz | 64
	*(*int32)(unsafe.Add(a, uint32(F))) = mA
	hN = mA
	goto cl
cm:
	mB = 1
	m.StepsLeft = b - 1
	yB = Fn2328(m, e, d, c1, mB, 0)
	a = m.M
	b = m.StepsLeft
	yC = m.G1
	if yC == mB {
		g = e
		h = d
		i = hN
		j = H
		k = F
		l = c1
		n = hG
		o = hH
		p = hI
		q = hJ
		r = c2
		s = c
		t = hK
		u = hL
		v = hM
		w = 23
		goto a
	}
	mC = yB
	goto cn
co:
	P = c2 + 1
	Q = c
	goto b
cq:
	if I != 0 {
		goto hK
	}
hL:
	yG = *(*int32)(unsafe.Add(a, uint32(A+24)))
	eY = yG
	goto cr
hK:
	yF = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = yF | 1
	goto hL
cs:
	mE = 0
	m.StepsLeft = b - 1
	yI = Fn2369(m, y, d, eY, U, mE, mE)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = eY
		n = hO
		o = hP
		p = c3
		q = c4
		r = hQ
		s = c
		t = c5
		u = c6
		v = c7
		w = 24
		goto a
	}
	R = yI
	goto ct
cu:
	mF = *(*int32)(unsafe.Add(a, uint32(A+28)))
	yL = *(*int32)(unsafe.Add(a, uint32(mF)))
	mG = yL & 32512
	eZ = base.B2i32(mG == 11520)
	b2 = mG
	e0 = mF
	goto cv
cw:
	if eZ != 0 {
		m7 = eZ
		fd = b2
		cd = e0
		fe = c3
		ff = c4
		fg = c5
		fh = c6
		fi = c7
		goto cX
	}
	yN = base.B2i32(b2 != 11008)
	if b2 != 11008 {
		dd = yN
		fj = b2
		de = e0
		df = c3
		dg = c4
		dh = c5
		di = c6
		dj = c7
		goto D
	}
	mH = 0
	mI = mH
	b3 = y + 12
	mJ = mH
	goto cx
cz:
	yP = *(*int32)(unsafe.Add(a, uint32(e1+24)))
	mM = e1 + 32
	yQ = *(*int32)(unsafe.Add(a, uint32(mM)))
	ak = yP
	b8 = mM
	b9 = yQ
	goto cA
cB:
	if b9 == 0 {
		goto hM
	}
	if ak != 0 {
		cb = ak
		c9 = b9
		goto h
	}
	yU = *(*int32)(unsafe.Add(a, uint32(b3)))
	yV = *(*int32)(unsafe.Add(a, uint32(yU+52)))
	c8 = yV
	goto cC
hM:
	mN = *(*int32)(unsafe.Add(a, uint32(ak)))
	yS = base.B2i32(mN&32512 != 11520)
	if mN&32512 != 11520 {
		cb = ak
		c9 = yS
		goto h
	}
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(ak+28))))
	hR = yT & 1
	if hR != 0 {
		cb = ak
		c9 = hR
		goto h
	}
	al = ak
	e4 = ak
	bb = hR
	e5 = b6
	bc = b7
	goto C
cD:
	mO = yW
	goto cE
cF:
	yX = m.G1
	if base.B2i32(yX == 0)|base.B2i32(f == 25) != 0 {
		goto hN
	}
	hV = c8
hO:
	zt = m.G1
	if zt != 0 {
		goto hP
	}
	mU = hV >> 1
hQ:
	e3 = mU
	goto cG
hN:
	yY = m.G1
	if yY == 2 {
		goto hR
	}
	hS = y
hS:
	y5 = m.G1
	if y5 == 2 {
		goto hT
	}
	mP = 0
hU:
	zc = m.G1
	if zc == 0 {
		goto hV
	}
	e2 = hS
hW:
	ze = m.G1
	mR = 0
	if base.B2i32(ze == mR)|base.B2i32(mP == mR) != 0 {
		goto hX
	}
	mS = e2
hY:
	zh = m.G1
	if zh == 0 {
		goto hZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	zs = m.G1
	if zs == 1 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = b4
		n = c8
		o = b8
		p = b3
		q = b5
		r = R
		s = c
		t = b9
		u = b6
		v = b7
		w = 25
		goto a
	}
	hV = hU
	goto hO
hR:
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 - 4
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)))
	hS = y4
	goto hS
h0:
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zj))) = 0
	zk = m.G2
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	mT = 4
	*(*int32)(unsafe.Add(a, uint32(zk))) = zm + mT
	zn = m.G2
	zo = *(*int32)(unsafe.Add(a, uint32(zn)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = e2
	zp = m.G2
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = zr + mT
	hU = 0
	goto w
hT:
	y6 = m.G2
	y7 = m.G2
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
	*(*int32)(unsafe.Add(a, uint32(y6))) = y8 - 4
	y9 = m.G2
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	zb = *(*int32)(unsafe.Add(a, uint32(za)))
	mP = zb
	goto hU
hV:
	zd = *(*int32)(unsafe.Add(a, uint32(hS+8)))
	hT = *(*int32)(unsafe.Add(a, uint32(zd - -64)))
	if !(0 <= hT+1073741824) {
		e2 = hT
		goto hW
	}
	mQ = 1
	hU = hT<<(uint(mQ)%32) | mQ
	goto w
hX:
	m.StepsLeft = b - 1
	zf = Fn360(m, e2)
	a = m.M
	b = m.StepsLeft
	zg = m.G1
	if zg == 1 {
		goto h0
	}
	mS = zf
	goto hY
hZ:
	hU = mS
	goto w
hP:
	mU = hV
	goto hQ
cH:
	mV = 0
	m.StepsLeft = b - 1
	zv = Fn2244(m, y, e3, -1, 17, mV, mV)
	a = m.M
	b = m.StepsLeft
	zw = m.G1
	if zw == 1 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = b4
		n = e3
		o = b8
		p = b3
		q = b5
		r = R
		s = c
		t = b9
		u = b6
		v = b7
		w = 26
		goto a
	}
	ca = zv
	goto cI
cJ:
	hW = d + 12
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = hX
	*(*int32)(unsafe.Add(a, uint32(hW))) = ca
	mW = hX + 4
	*(*int32)(unsafe.Add(a, uint32(mW))) = ca
	al = b4
	e4 = ca
	bb = mW
	e5 = hW
	bc = hX
	goto C
cK:
	m.StepsLeft = b - 1
	zz = Fn2254(m, y, d, cb, 0)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = b4
		n = cb
		o = b8
		p = b3
		q = b5
		r = R
		s = c
		t = c9
		u = b6
		v = b7
		w = 27
		goto a
	}
	mX = zz
	goto cL
cM:
	mY = b5 + 1
	hY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if hY != 0 {
		b4 = al
		mK = e4
		e1 = hY
		b5 = mY
		mL = bb
		b6 = e5
		b7 = bc
		goto cy
	}
	mZ = hY
	e6 = mY
	goto cN
cO:
	m0 = A + 20
	zD = *(*int32)(unsafe.Add(a, uint32(m0)))
	zE = *(*int32)(unsafe.Add(a, uint32(A)))
	m1 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = (e6-base.B2i32(al != 0))<<(uint(m1)%32) | m1
	e7 = c + 112
	e8 = zD
	e9 = zE >> 15
	cc = m0
	goto cP
cQ:
	m2 = 1
	m.StepsLeft = b - 1
	zG = Fn2247(m, y, e9, e8, 27, m2, e7)
	a = m.M
	b = m.StepsLeft
	zH = m.G1
	if zH == m2 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = al
		n = e7
		o = e8
		p = e9
		q = e6
		r = R
		s = c
		t = bb
		u = cc
		v = bc
		w = 28
		goto a
	}
	da = zG
	goto cR
cS:
	hZ = d + 12
	m3 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(da+8))) = m3
	*(*int32)(unsafe.Add(a, uint32(hZ))) = da
	*(*int32)(unsafe.Add(a, uint32(m3+4))) = da
	zJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	zK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	fa = zJ
	db = hZ
	fb = c + 96
	fc = zK >> 15
	goto cT
cU:
	m4 = 1
	m.StepsLeft = b - 1
	zM = Fn2247(m, y, fc, fa, 34, m4, fb)
	a = m.M
	b = m.StepsLeft
	zN = m.G1
	if zN == m4 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = al
		n = fa
		o = db
		p = fb
		q = fc
		r = R
		s = c
		t = bb
		u = cc
		v = bc
		w = 29
		goto a
	}
	dc = zM
	goto cV
cW:
	m5 = dc + 8
	h0 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = h0
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	m6 = h0 + 4
	*(*int32)(unsafe.Add(a, uint32(m6))) = dc
	zP = base.B2i32(al == 0)
	if al == 0 {
		P = R
		Q = c
		goto b
	}
	cf = y
	aJ = d
	fK = A
	cg = U
	am = I
	an = al
	ip = zP
	iq = m6
	ch = f
	ir = m5
	ci = h0
	be = R
	bf = c
	cj = bb
	ck = cc
	cl = bc
	goto E
cY:
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(cd+28))))
	m8 = zR & 1
	if m8 != 0 {
		dd = m8
		fj = fd
		de = cd
		df = fe
		dg = ff
		dh = fg
		di = fh
		dj = fi
		goto D
	}
	cf = y
	aJ = d
	fK = A
	cg = U
	am = I
	an = cd
	ip = fd
	iq = cd
	ch = f
	ir = fe
	ci = ff
	be = R
	bf = c
	cj = fg
	ck = fh
	cl = fi
	goto E
cZ:
	m.StepsLeft = b - 1
	zT = Fn2254(m, y, d, de, 0)
	a = m.M
	b = m.StepsLeft
	zU = m.G1
	if zU == 1 {
		g = y
		h = d
		i = A
		j = U
		k = I
		l = dd
		n = fj
		o = de
		p = df
		q = dg
		r = R
		s = c
		t = dh
		u = di
		v = dj
		w = 30
		goto a
	}
	m9 = zT
	goto c0
c1:
	zW = *(*int32)(unsafe.Add(a, uint32(A+20)))
	na = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	fk = c + 80
	fl = na >> 15
	h1 = na
	fm = zW
	goto c2
c3:
	nb = 1
	m.StepsLeft = b - 1
	zY = Fn2247(m, y, fl, fm, 34, nb, fk)
	a = m.M
	b = m.StepsLeft
	zZ = m.G1
	if zZ == nb {
		g = y
		h = d
		i = fk
		j = fl
		k = I
		l = dd
		n = h1
		o = fm
		p = df
		q = dg
		r = R
		s = c
		t = dh
		u = di
		v = dj
		w = 31
		goto a
	}
	dk = zY
	goto c4
c5:
	nc = d + 12
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(dk+8))) = nd
	*(*int32)(unsafe.Add(a, uint32(nc))) = dk
	*(*int32)(unsafe.Add(a, uint32(nd+4))) = dk
	P = R
	Q = c
	goto b
c7:
	h2 = 0
	z2 = m.G1
	if z2 == 2 {
		goto h1
	}
	nf = h2
	ng = h2
h2:
	z9 = m.G1
	if z9 == 2 {
		goto h3
	}
	nh = h2
h4:
	Ag = m.G1
	if Ag == 0 {
		goto h5
	}
	fx = nf
	dn = ng
h6:
	Aj = m.G1
	if Aj == 0 {
		goto h7
	}
h8:
	Ak = m.G1
	nk = 0
	if base.B2i32(Ak == nk)|base.B2i32(nh == nk) != 0 {
		goto h9
	}
ia:
	Am = m.G1
	if Am == 0 {
		goto ib
	}
ic:
	An = m.G1
	if An == 0 {
		goto id
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Ax = m.G1
	if Ax == 1 {
		g = dl
		h = d
		i = fn
		j = fo
		k = fp
		l = fq
		n = bd
		o = dm
		p = fr
		q = fs
		r = ft
		s = c
		t = fu
		u = fv
		v = fw
		w = 32
		goto a
	}
	h3 = nm
	goto c8
h1:
	z3 = m.G2
	z4 = m.G2
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5 - 8
	z6 = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(z6)))
	z7 = *(*int32)(unsafe.Add(a, uint32(ne)))
	z8 = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	nf = z8
	ng = z7
	goto h2
ie:
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(Ap))) = 0
	Aq = m.G2
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(Aq))) = As + 4
	At = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = dn
	*(*int32)(unsafe.Add(a, uint32(nl)+4)) = fx
	Au = m.G2
	Av = m.G2
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(Au))) = Aw + 8
	nm = 0
	goto R
h3:
	Aa = m.G2
	Ab = m.G2
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ac - 4
	Ad = m.G2
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)))
	nh = Af
	goto h4
h5:
	Ah = m.G0
	ni = Ah - 16
	m.G0 = ni
	if uint32(bd) <= 111 {
		goto ig
	}
	nj = 0
ih:
	fx = nj
	dn = ni
	goto h6
ig:
	Ai = *(*int32)(unsafe.Add(a, uint32(bd<<2)+uint32(_consts[29])))
	nj = Ai
	goto ih
h7:
	if fx != 0 {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = bd
	goto h8
h9:
	m.StepsLeft = b - 1
	Fn1035(m, 16863176, dn)
	a = m.M
	b = m.StepsLeft
	Al = m.G1
	if Al == 1 {
		goto ie
	}
	goto ia
ib:
	base.Wasm_trap_unreachable()
	for {
	}
id:
	m.G0 = dn + 16
	nm = fx
	goto R
c9:
	*(*int32)(unsafe.Add(a, uint32(c))) = h3
	fy = dm >> 15
	goto da
db:
	ce = 0
	AA = m.G1
	if AA == 2 {
		goto ii
	}
	do = dl
	fz = fy
	h4 = 16900400
	dp = c
	nn = ce
	no = ce
	np = ce
	nq = ce
	nr = ce
ij:
	AO = m.G1
	if AO == 2 {
		goto ik
	}
	fA = ce
il:
	AV = m.G1
	if AV == 0 {
		goto im
	}
	h7 = nn
	h8 = no
	fB = np
	h9 = nq
	ia = nr
in:
	AZ = m.G1
	nu = 0
	if base.B2i32(AZ == nu)|base.B2i32(fA == nu) != 0 {
		goto io
	}
	aW = dp
ip:
	A2 = m.G1
	if A2 == 0 {
		goto iq
	}
	fC = fz
ir:
	A4 = m.G1
	if A4 == 0 {
		goto is
	}
it:
	A5 = m.G1
	if base.B2i32(A5 == 0)|base.B2i32(fA == 1) != 0 {
		goto iu
	}
x:
	A7 = m.G1
	if base.B2i32(A7 == 0)|base.B2i32(fA == 2) != 0 {
		goto iv
	}
iw:
	A9 = m.G1
	if A9 == 0 {
		goto y
	}
ix:
	Ba = m.G1
	if Ba == 0 {
		goto iy
	}
y:
	Bc = m.G1
	if Bc == 0 {
		goto iz
	}
S:
	Bm = m.G1
	if Bm == 1 {
		g = dl
		h = fy
		i = fn
		j = fo
		k = fp
		l = fq
		n = bd
		o = dm
		p = fr
		q = fs
		r = ft
		s = c
		t = fu
		u = fv
		v = fw
		w = 33
		goto a
	}
	goto dc
ii:
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD - 36
	AE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(AE)))
	AF = *(*int32)(unsafe.Add(a, uint32(aH)))
	AG = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	AH = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	AI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	AJ = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	AK = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	AL = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	AM = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	AN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	do = AF
	fz = AN
	h4 = AG
	dp = AH
	nn = AI
	no = AJ
	np = AK
	nq = AL
	nr = AM
	goto ij
z:
	Bd = m.G2
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = id
	Bf = m.G2
	Bg = m.G2
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	*(*int32)(unsafe.Add(a, uint32(Bf))) = Bh + 4
	Bi = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = ib
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = h4
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = h7
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = h8
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = fB
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = h9
	*(*int32)(unsafe.Add(a, uint32(aI)+32)) = ia
	Bj = m.G2
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(Bj))) = Bl + 36
	goto S
ik:
	AP = m.G2
	AQ = m.G2
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AP))) = AR - 4
	AS = m.G2
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	fA = AU
	goto il
im:
	AW = m.G0
	h5 = AW - 16
	m.G0 = h5
	ns = do + 12
	AX = *(*int32)(unsafe.Add(a, uint32(ns)))
	h6 = *(*int32)(unsafe.Add(a, uint32(AX)))
	m.StepsLeft = b - 1
	AY = Fn2448(m, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h5)+12)) = dp
	if h6 != 6 {
		goto iA
	}
	nt = 0
iB:
	h7 = h6
	h8 = h5
	fB = ns
	h9 = nt
	ia = AY
	goto in
iA:
	nt = h6
	goto iB
io:
	nv = 0
	m.StepsLeft = b - 1
	A0 = Fn1015(m, h9, ia, fz, -1, nv, h4, dp)
	a = m.M
	b = m.StepsLeft
	A1 = m.G1
	if A1 == 1 {
		ib = fz
		ic = dp
		id = nv
		goto z
	}
	aW = A0
	goto ip
iq:
	switch h7 {
	case 0:
		goto ix
	default:
		goto y
	case 2:
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(A3))) = aW
	fC = base.B2i32(aW == 0)
	goto ir
is:
	if fC != 0 {
		goto x
	}
	if aW&3 != 0 {
		goto x
	}
	goto it
iu:
	m.StepsLeft = b - 1
	Fn1499(m, do, aW)
	a = m.M
	b = m.StepsLeft
	nw = 1
	A6 = m.G1
	if A6 == nw {
		ib = fC
		ic = aW
		id = nw
		goto z
	}
	goto x
iv:
	m.StepsLeft = b - 1
	Fn1170(m, aW)
	a = m.M
	b = m.StepsLeft
	A8 = m.G1
	if A8 == 1 {
		ib = fC
		ic = aW
		id = 2
		goto z
	}
	goto iw
iy:
	Bb = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = 6
	goto y
iz:
	m.G0 = h8 + 16
	goto S
dd:
	P = 2
	Q = c
	goto b
df:
	Bp = *(*int32)(unsafe.Add(a, uint32(fF)))
	Bq = *(*int32)(unsafe.Add(a, uint32(fF+20)))
	fI = Bq
	fJ = Bp >> 15
	goto dg
dh:
	ny = 0
	m.StepsLeft = b - 1
	Bs = Fn2244(m, fD, fJ, fI, 33, ny, ny)
	a = m.M
	b = m.StepsLeft
	Bt = m.G1
	if Bt == 1 {
		g = fD
		h = fE
		i = fI
		j = fJ
		k = ie
		l = ig
		n = ih
		o = ii
		p = ik
		q = il
		r = fG
		s = fH
		t = im
		u = in
		v = io
		w = 34
		goto a
	}
	dq = Bs
	goto di
dj:
	nz = fE + 12
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(dq+8))) = nA
	*(*int32)(unsafe.Add(a, uint32(nz))) = dq
	*(*int32)(unsafe.Add(a, uint32(nA+4))) = dq
	P = fG
	Q = fH
	goto b
dk:
	nB = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = nB | 64
	nC = 24
	nD = *(*int32)(unsafe.Add(a, uint32(an+nC)))
	Bw = *(*int32)(unsafe.Add(a, uint32(nD+nC)))
	cm = nD
	cn = nB
	co = Bw
	goto dl
dm:
	if co == 0 {
		goto iC
	}
iD:
	nF = cn | 2112
	*(*int32)(unsafe.Add(a, uint32(am))) = nF
	fL = nF
	goto dn
iC:
	nE = 32
	By = *(*int32)(unsafe.Add(a, uint32(cm+nE)))
	Bz = *(*int32)(unsafe.Add(a, uint32(By+nE)))
	if Bz == 0 {
		bg = cf
		cp = fK
		goto dq
	}
	goto iD
do:
	nG = 1
	m.StepsLeft = b - 1
	BB = Fn2328(m, cf, aJ, an, nG, 0)
	a = m.M
	b = m.StepsLeft
	BC = m.G1
	if BC == nG {
		g = cf
		h = aJ
		i = fL
		j = cg
		k = am
		l = an
		n = cm
		o = cn
		p = co
		q = ci
		r = be
		s = bf
		t = cj
		u = ck
		v = cl
		w = 35
		goto a
	}
	is = BB
	goto dp
dr:
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	cq = base.B2i32(BF&2 == 0)
	goto ds
dt:
	nH = BG
	goto du
dv:
	BH = m.G1
	if base.B2i32(BH == 0)|base.B2i32(ch == 36) != 0 {
		goto iE
	}
iF:
	BJ = m.G1
	if BJ == 0 {
		it = bg
		iu = cp
		iv = cq
		goto F
	}
	goto dw
iE:
	m.StepsLeft = b - 1
	Fn2370(m, bg, aJ, cp, an, am)
	a = m.M
	b = m.StepsLeft
	BI = m.G1
	if BI == 1 {
		g = bg
		h = aJ
		i = cp
		j = cq
		k = am
		l = an
		n = cm
		o = cn
		p = co
		q = ci
		r = be
		s = bf
		t = cj
		u = ck
		v = cl
		w = 36
		goto a
	}
	goto iF
dx:
	nI = 1
	m.StepsLeft = b - 1
	BL = Fn2328(m, bg, aJ, an, nI, 0)
	a = m.M
	b = m.StepsLeft
	BM = m.G1
	if BM == nI {
		g = bg
		h = aJ
		i = cp
		j = cq
		k = am
		l = an
		n = cm
		o = cn
		p = co
		q = ci
		r = be
		s = bf
		t = cj
		u = ck
		v = cl
		w = 37
		goto a
	}
	nJ = BL
	goto dy
dz:
	P = be + 1
	Q = bf
	goto b
dA:
	BP = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	fM = BP
	goto dB
dC:
	if fM != 0 {
		goto i
	}
	nK = 32
	BR = *(*int32)(unsafe.Add(a, uint32(aM+nK)))
	BS = *(*int32)(unsafe.Add(a, uint32(BR+nK)))
	if BS != 0 {
		goto i
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if BT&2 == 0 {
		goto i
	}
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn2370(m, aK, aL, aX, aN, aZ)
	a = m.M
	b = m.StepsLeft
	BV = m.G1
	if BV == 1 {
		g = aK
		h = aL
		i = aX
		j = aY
		k = aZ
		l = fM
		n = bh
		o = aM
		p = aN
		q = bj
		r = aO
		s = aP
		t = bk
		u = bl
		v = bm
		w = 38
		goto a
	}
	goto dF
dG:
	nL = 1
	m.StepsLeft = b - 1
	BY = Fn2328(m, aK, aL, aN, nL, 0)
	a = m.M
	b = m.StepsLeft
	BZ = m.G1
	if BZ == nL {
		g = aK
		h = aL
		i = aX
		j = aY
		k = aZ
		l = fM
		n = bh
		o = aM
		p = aN
		q = bj
		r = aO
		s = aP
		t = bk
		u = bl
		v = bm
		w = 39
		goto a
	}
	goto dH
dI:
	m.G0 = Q + 128
	m.StepsLeft = b
	return P
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, xX, xY, xZ, x0, x1, G, x2, x3, x4, x5, x6, x7, x8, x9, ya int32
	var yb, yc, yd, ye, yf, yg, yh, x, A, c, d, ob, a9, ap, T, ba int32
	var U, V, W, oc, X, jD, Y, yi, yj, yk, yl, ym, yn, yo, e, yp int32
	var od, oe, jE, C, yq, jF, of, fD, og, jG, cK, yr, oh, aF, ys, yt int32
	var yu, yv, yw, bb, yx, yy, yz, yA, yB, yC, yD, oi, jH, jI, oj, jJ int32
	var jK, jL, yE, yF, yG, yH, yI, yJ, yK, jM, yL, ok, ol, jN, bR, yM int32
	var om, on, yN, yO, bS, yP, oo, op, oq, fE, jO, or, cL, fF, yQ, os int32
	var yR, yS, yT, ot, ou, ov, yU, yV, ow, fG, yW, ox, yX, yY, oy, oz int32
	var oA, oB, oC, oD, oE, yZ, y0, y1, y2, y3, y4, bc, y5, y6, y7, oF int32
	var y8, oG, y9, jP, jQ, oH, oI, za, oJ, zb, oK, fH, ad, zc, oL, cM int32
	var aq, zd, oM, ze, fI, zf, zg, zh, zi, zj, jR, zk, zl, zm, oN, oO int32
	var oP, zn, zo, zp, zq, zr, zs, zt, fJ, zu, zv, zw, zx, cN, cO, fK int32
	var zy, oQ, zz, oR, zA, zB, jS, zC, fL, zD, zE, oS, zF, bT, zG, oT int32
	var jT, zH, zI, zJ, oU, zK, jU, jV, jW, zL, zM, zN, zO, zP, zQ, jX int32
	var zR, zS, zT, jY, oV, zU, bU, zV, oW, jZ, zW, fM, zX, zY, zZ, z0 int32
	var z1, bV, z2, z3, z4, z5, z6, z7, j0, fN, j1, cP, j2, oX, z8, z9 int32
	var Aa, Ab, Ac, Ad, Ae, j3, Af, Ag, bd, j4, fO, j5, fP, Ah, oY, j6 int32
	var Ai, oZ, o0, Aj, Ak, j7, Al, Am, j8, j9, An, Ao, o1, Ap, o2, Aq int32
	var o3, o4, o5, o6, Ar, As, At, Au, Av, Aw, bW, Ax, Ay, Az, o7, AA int32
	var o8, AB, o9, pa, pb, pc, AC, ka, AD, pd, kb, bX, AE, aG, AF, AG int32
	var AH, AI, AJ, be, AK, AL, AM, AN, AO, AP, AQ, pe, kc, kd, pf, ke int32
	var kf, kg, AR, AS, AT, AU, AV, AW, AX, kh, AY, pg, ph, ki, bY, AZ int32
	var pi, pj, A0, A1, bZ, A2, pk, pl, pm, fQ, kj, pn, cQ, fR, A3, po int32
	var A4, A5, A6, pp, pq, pr, A7, A8, ps, fS, A9, pt, Ba, Bb, pu, pv int32
	var pw, px, py, pz, pA, Bc, Bd, Be, Bf, Bg, Bh, bf, Bi, Bj, Bk, pB int32
	var Bl, pC, Bm, cR, Bn, pD, pE, pF, kk, kl, Bo, fT, pG, pH, pI, pJ int32
	var pK, fU, cS, Bp, pL, cT, b0, Bq, pM, Br, fV, Bs, Bt, Bu, Bv, Bw int32
	var km, Bx, By, Bz, pN, pO, pP, BA, BB, BC, BD, BE, BF, BG, fW, BH int32
	var BI, BJ, BK, cU, cV, fX, BL, pQ, BM, pR, BN, BO, kn, BP, fY, BQ int32
	var BR, pS, BS, b1, BT, pT, ko, BU, BV, BW, pU, BX, kp, kq, kr, BY int32
	var BZ, B0, B1, B2, B3, ks, B4, B5, B6, kt, B7, b2, B8, pV, ku, B9 int32
	var fZ, Ca, Cb, Cc, Cd, Ce, b3, Cf, Cg, Ch, Ci, Cj, Ck, kv, f0, kw int32
	var cW, kx, pW, Cl, Cm, Cn, Co, Cp, Cq, Cr, ky, Cs, Ct, bg, kz, f1 int32
	var kA, f2, Cu, pX, kB, Cv, pY, pZ, Cw, Cx, kC, Cy, Cz, kD, kE, CA int32
	var CB, p0, CC, p1, CD, p2, p3, p4, p5, CE, CF, CG, CH, CI, CJ, b4 int32
	var CK, CL, CM, p6, CN, p7, CO, p8, p9, qa, qb, CP, kF, CQ, qc, qd int32
	var kG, kH, qe, kI, CR, f3, qf, qg, qh, f4, f5, f6, Z, ar, CS, qi int32
	var qj, qk, ak, aH, ql, aa, as, cX, f7, qm, CT, f8, qn, CU, CV, CW int32
	var qo, b5, CX, CY, qp, CZ, C0, C1, qq, qr, f9, bh, ga, C2, gb, C3 int32
	var C4, C5, C6, C7, kJ, C8, C9, Da, cY, qs, qt, Db, Dc, Dd, De, Df int32
	var Dg, Dh, cZ, Di, Dj, qu, qv, bi, qw, c0, Dk, Dl, Dm, qx, Dn, Do int32
	var kK, Dp, gc, Dq, c1, Dr, Ds, qy, Dt, gd, Du, qz, Dv, ge, Dw, Dx int32
	var Dy, kL, Dz, kM, DA, DB, DC, gf, gg, gh, DD, DE, DF, DG, DH, DI int32
	var kN, DJ, DK, DL, qA, DM, b6, DN, b7, DO, gi, DP, gj, DQ, DR, DS int32
	var DT, DU, kO, DV, DW, DX, c2, qB, qC, DY, DZ, D0, D1, D2, D3, D4 int32
	var c3, D5, D6, qD, qE, bj, qF, c4, D7, D8, D9, qG, Ea, Eb, kP, Ec int32
	var gk, Ed, c5, Ee, Ef, qH, Eg, gl, Eh, qI, Ei, gm, Ej, Ek, El, kQ int32
	var Em, kR, En, Eo, Ep, gn, gp, gq, Eq, Er, Es, Et, Eu, Ev, kS, Ew int32
	var Ex, Ey, qJ, Ez, qK, c6, EA, EB, EC, bk, aI, bl, at, aJ, au, av int32
	var aK, aL, t, ED, EE, qL, qM, EF, EG, qN, aM, gr, EH, EI, qO, EJ int32
	var qP, qQ, qR, qS, EK, kT, kU, gs, kV, u, v, B, EL, qT, qU, aN int32
	var kW, kX, qV, EM, qW, c7, qX, kY, EN, qY, EO, qZ, EP, EQ, ER, ES int32
	var q0, q1, ET, q2, EU, q3, q4, EV, gt, gu, q5, q6, q7, q8, kZ, q9 int32
	var gv, k0, k1, k2, k3, k4, k5, EW, EX, EY, ra, rb, rc, bm, rd, re int32
	var rf, b8, k6, c8, EZ, rg, rh, gw, gx, aO, E0, E1, E2, c9, E3, gy int32
	var ri, b9, rj, rk, rl, rm, rn, E4, gz, gA, ro, E5, rp, k7, E6, da int32
	var db, gB, rq, rr, rs, rt, ru, rv, E7, rw, rx, k8, ry, k9, la, lb int32
	var aP, E8, rz, E9, gC, gD, Fa, rA, Fb, rB, rC, al, gE, lc, ld, dc int32
	var ca, Fc, rD, Fd, aw, gF, D, Fe, Ff, Fg, cb, Fh, dd, de, rE, le int32
	var gG, rF, rG, lf, gH, rH, rI, rJ, bn, aQ, bo, gI, Fi, gJ, gK, lg int32
	var lh, rK, li, rL, rM, lj, df, dg, dh, di, dj, dk, gL, gM, rN, rO int32
	var lk, rP, rQ, rR, gN, gO, Fj, rS, Fk, Fl, Fm, aR, Fn, rT, Fo, Fp int32
	var cc, Fq, dl, dm, rU, rV, dn, cd, do, rW, Fr, gP, gQ, ll, lm, rX int32
	var ln, rY, rZ, lo, dp, dq, dr, lp, lq, lr, gR, gS, r0, r1, ls, r2 int32
	var r3, r4, gT, gU, Fs, r5, Ft, lt, gV, gW, Fu, Fv, Fw, gX, Fx, Fy int32
	var bp, ce, Fz, gY, gZ, lu, lv, r6, lw, r7, r8, lx, ds, dt, du, r9 int32
	var sa, sb, g0, g1, sc, sd, ly, se, sf, sg, g2, g3, FA, sh, FB, g4 int32
	var bq, br, FC, FD, g5, FE, g6, FF, FG, FH, FI, FJ, g7, FK, FL, FM int32
	var FN, ax, si, lz, sj, FO, FP, FQ, FR, FS, FT, FU, lA, FV, FW, sk int32
	var g8, dv, FX, g9, sl, lB, dw, FY, sm, sn, FZ, F0, ha, F1, F2, so int32
	var F3, cf, sp, sq, sr, lC, lD, F4, ss, st, F5, F6, su, F7, F8, sv int32
	var sw, sx, F9, Ga, Gb, Gc, Gd, Ge, hb, Gf, Gg, Gh, Gi, Gj, lE, hc int32
	var Gk, hd, sy, Gl, lF, sz, sA, sB, sC, sD, he, dx, dy, dz, dA, dB int32
	var Gm, hf, sE, sF, sG, Gn, lG, sH, sI, sJ, z, y, E, sK, sL, J int32
	var dC, sM, Go, sN, sO, ay, ae, hg, Gp, Gq, dD, Gr, sP, Gs, sQ, Gt int32
	var Gu, aS, Gv, hh, Gw, Gx, dE, Gy, Gz, GA, hi, GB, sR, sS, sT, sU int32
	var sV, N, GC, dF, sW, sX, sY, hj, dG, sZ, s0, dH, s1, s2, hk, s3 int32
	var dI, s4, s5, dJ, s6, lH, hl, dK, s7, s8, dL, s9, ta, tb, af, ab int32
	var ag, aT, GD, hm, hn, lI, lJ, tc, lK, td, te, lL, dM, dN, dO, cg int32
	var ch, ci, ho, hp, tf, tg, lM, th, ti, tj, hq, hr, GE, tk, GF, dP int32
	var hs, ht, GG, ah, dQ, cj, tl, GH, dR, GI, tm, dS, dT, tn, lN, hu int32
	var to, tp, lO, hv, tq, tr, ts, bs, aU, bt, hw, GJ, hx, hy, lP, lQ int32
	var tt, lR, tu, tv, lS, dU, dV, dW, dX, dY, dZ, hz, hA, tw, tx, lT int32
	var ty, tz, tA, hB, hC, GK, tB, GL, GM, tC, GN, GO, hD, GP, bu, GQ int32
	var GR, ck, d0, tD, tE, d1, cl, d2, tF, GS, hE, hF, lU, lV, tG, lW int32
	var tH, tI, lX, d3, d4, d5, lY, lZ, l4, hG, hH, tJ, tK, l5, tL, tM int32
	var tN, d6, hI, GT, tO, tP, GU, l6, d7, GV, tQ, GW, GX, cm, GY, tR int32
	var hJ, cn, GZ, tS, l7, G3, tT, G4, G5, bv, G6, l8, tU, l9, hK, G7 int32
	var tV, G8, G9, d8, Ha, tW, tX, co, bw, ma, Hb, mb, hL, d9, Hc, Hd int32
	var He, hM, Hf, mc, tY, tZ, t0, t1, md, me, K, mf, Hg, ea, t2, t3 int32
	var t4, hN, eb, t5, t6, ec, t7, t8, hO, t9, ed, ua, ub, ee, uc, mg int32
	var hP, ef, ud, ue, eg, uf, ug, uh, ai, ac, aj, aV, Hh, hQ, hR, mh int32
	var mi, ui, mj, uj, uk, mk, eh, ei, ej, cp, cq, cr, hS, hT, ul, um int32
	var ml, un, uo, up, ek, hU, Hi, uq, ur, Hj, us, el, em, en, eo, Hk int32
	var Hl, Hm, ut, Hn, uu, uv, uw, ux, Ho, uy, ep, eq, uz, mm, hV, uA int32
	var uB, mn, hW, uC, uD, uE, bx, aW, by, hX, Hp, hY, hZ, mo, mp, uF int32
	var mq, uG, uH, mr, er, es, et, eu, ev, ew, h0, h1, uI, uJ, ms, uK int32
	var uL, uM, h2, h3, Hq, uN, Hr, bz, ex, bA, bB, Hs, h4, Ht, Hu, Hv int32
	var Hw, Hx, h5, Hy, Hz, HA, HB, az, uO, mt, uP, HC, HD, HE, HF, HG int32
	var HH, HI, mu, HJ, HK, uQ, h6, ey, HL, h7, uR, mv, ez, HM, uS, uT int32
	var HN, HO, h8, HP, HQ, uU, HR, cs, uV, uW, uX, mw, mx, HS, uY, uZ int32
	var HT, HU, u0, HV, HW, u1, u2, u3, HX, HY, HZ, H0, H1, H2, h9, H3 int32
	var H4, H5, H6, H7, u4, ia, my, u5, u6, u7, eA, ib, H8, u8, eB, eC int32
	var u9, mz, ic, va, vb, mA, id, vc, vd, ve, bC, aX, bD, ie, H9, ig int32
	var ih, mB, mC, vf, mD, vg, vh, mE, eD, eE, eF, eG, eH, eI, ii, ij int32
	var vi, vj, mF, vk, vl, vm, ik, il, Ia, vn, Ib, Ic, im, Id, Ie, If int32
	var Ig, Ih, in, Ii, Ij, Ik, Il, aA, vo, mG, vp, Im, In, Io, Ip, Iq int32
	var Ir, Is, mH, It, Iu, vq, io, eJ, Iv, ip, vr, mI, eK, Iw, vs, vt int32
	var Ix, Iy, iq, Iz, IA, vu, IB, ct, vv, vw, vx, mJ, mK, IC, vy, vz int32
	var ID, IE, vA, IF, IG, vB, vC, vD, IH, II, IJ, IK, IL, IM, ir, IN int32
	var IO, IP, IQ, IR, mL, is, vE, vF, vG, aY, it, aZ, cu, a0, IS, iu int32
	var vH, vI, eL, IT, IU, mM, cv, IV, IW, IX, iv, IY, IZ, eM, eN, vJ int32
	var vK, eO, cw, eP, vL, I0, iw, ix, mN, mO, vM, mP, vN, vO, mQ, eQ int32
	var eR, eS, mR, mS, mT, iy, iz, vP, vQ, mU, vR, vS, vT, iA, iB, I1 int32
	var vU, I2, mV, vV, mW, mX, mY, mZ, m0, m1, vW, I3, iC, I4, I5, O int32
	var iD, bE, bF, iE, bG, bH, bI, bJ, bK, F, I6, vX, iF, a1, I7, eT int32
	var I8, vY, I9, eU, Ja, Jb, Jc, Jd, Je, eV, Jf, Jg, Jh, Ji, Jj, iG int32
	var eW, vZ, v0, v1, Jk, Jl, Jm, Jn, Jo, Jp, Jq, m2, Jr, Js, v2, Jt int32
	var Ju, a2, m3, Jv, Jw, Jx, iH, m4, Jy, v3, v4, Jz, JA, m5, JB, JC int32
	var JD, m6, m7, m8, JE, m9, JF, JG, JH, v5, v6, v7, v8, JI, JJ, JK int32
	var JL, JM, JN, eX, JO, JP, JQ, JR, JS, JT, v9, wa, wb, a3, cx, am int32
	var bL, wc, wd, JU, iI, we, JV, JW, JX, wf, na, JY, JZ, wg, J0, eY int32
	var eZ, J1, wh, J2, J3, J4, iJ, J5, J6, nb, e0, e1, wi, wj, e2, cy int32
	var e3, wk, J7, iK, iL, nc, nd, wl, ne, wm, wn, nf, e4, e5, e6, ng int32
	var nh, ni, iM, iN, wo, wp, nj, wq, wr, ws, iO, iP, J8, wt, J9, iQ int32
	var Ka, e7, cz, cA, e8, cB, cC, Kb, wu, iR, H, Kc, wv, ww, wx, aB int32
	var bM, an, wy, a4, iS, e9, wz, Kd, iT, wA, Ke, Kf, wB, nk, Kg, Kh int32
	var nl, Ki, Kj, bN, aC, fa, Kk, Kl, Km, fb, Kn, fc, fd, wC, nm, iU int32
	var wD, wE, nn, iV, wF, wG, wH, bO, a5, bP, iW, Ko, iX, iY, no, np int32
	var wI, nq, wJ, wK, nr, fe, ff, fg, fh, fi, fj, iZ, i0, wL, wM, ns int32
	var wN, wO, wP, i1, i2, Kp, wQ, Kq, Kr, i3, Ks, Kt, Ku, Kv, Kw, i4 int32
	var Kx, Ky, Kz, KA, aD, wR, nt, wS, KB, KC, KD, KE, KF, KG, KH, nu int32
	var KI, KJ, wT, i5, fk, KK, i6, wU, nv, fl, KL, wV, wW, KM, KN, i7 int32
	var KO, KP, wX, KQ, cD, wY, wZ, w0, nw, nx, KR, w1, w2, KS, KT, w3 int32
	var KU, KV, w4, w5, w6, KW, KX, KY, KZ, K0, K1, i8, K2, K3, K4, K5 int32
	var K6, i9, cE, cF, cG, P, Q, R, S, K7, K8, ja, K9, jb, La, ny int32
	var Lb, w7, nz, nA, Lc, jc, Ld, Le, Lf, Lg, Lh, nB, Li, Lj, Lk, w8 int32
	var w9, nC, Ll, Lm, Ln, Lo, Lp, Lq, Lr, jd, Ls, xa, xb, nD, fm, Lt int32
	var xc, xd, Lu, Lv, fn, Lw, je, Lx, Ly, xe, Lz, fo, LA, LB, LC, LD int32
	var xf, LE, nE, nF, nG, LF, LG, LH, LI, LJ, LK, nH, LL, LM, LN, xg int32
	var LO, jf, LP, xh, jg, LQ, nI, xi, xj, LR, LS, xk, nJ, fp, jh, bQ int32
	var LT, LU, LV, ji, LW, LX, fq, fr, xl, xm, fs, cH, ft, xn, LY, jj int32
	var jk, nK, nL, xo, nM, xp, xq, nN, fu, fv, fw, nO, nP, nQ, jl, jm int32
	var xr, xs, nR, xt, xu, xv, jn, jo, LZ, xw, L0, nS, jp, fx, ao, aE int32
	var L2, jq, L6, cI, L9, xx, xy, xz, Ma, xA, xB, nT, nU, fy, Mb, nV int32
	var Mc, Md, Me, Mf, Mg, nW, Mh, Mi, Mj, nX, nY, xC, Mk, Ml, Mm, Mn int32
	var Mo, Mp, Mq, xD, Mr, Ms, jr, nZ, Mt, xE, Mu, Mv, xF, Mw, Mx, My int32
	var Mz, MA, MB, MC, n0, MD, ME, MF, xG, MG, fz, MH, js, MI, xH, MJ int32
	var MK, ML, MM, MN, xI, MO, MP, cJ, xJ, MQ, MR, MS, MT, MU, MV, MW int32
	var jt, MX, ju, MY, MZ, M0, fA, M1, xK, M2, M3, fB, M4, n1, n2, M5 int32
	var xL, M6, M7, xM, xN, M8, M9, Na, n3, n4, n5, Nb, Nc, Nd, Ne, Nf int32
	var Ng, xO, Nh, Ni, Nj, xP, Nk, n6, Nl, xQ, xR, n7, jv, n8, Nm, Nn int32
	var No, n9, a6, Np, xS, Nq, Nr, a7, Ns, jw, Nt, Nu, jx, Nv, Nw, Nx int32
	var xT, jy, Ny, xU, Nz, NA, a8, NB, jz, NC, ND, jA, NE, xV, NF, NG int32
	var xW, jB, NH, jC, NI, NJ, NK, fC, NL, oa, NM, NN, NO, NP, NQ, w int32
	var NR, f, g, h, i, j, k, l, n, o, p, q, r, s, NS, NT int32
	var NU, NV, NW, NX, I, NY, NZ, N0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Fk, Ft, FB, F3, GF, GL, Hr, HR, Ib, IB, I2, JF, J9, Kq, KQ, L0
	_ = NO
	L = 0
	xX = m.G1
	if xX == 2 {
		goto a8
	}
	x = l0
	A = l1
	c = l2
	d = l3
	ob = L
	a9 = L
	ap = L
	T = L
	ba = L
	U = L
	V = L
	W = L
	oc = L
	X = L
	jD = L
	Y = L
a9:
	yi = m.G1
	if yi == 2 {
		goto ba
	}
	e = L
bb:
	yp = m.G1
	if yp == 0 {
		goto bc
	}
	jE = ob
	C = oc
bd:
	yq = m.G1
	if yq == 0 {
		goto be
	}
	jG = jE
	cK = jD
bf:
	yr = m.G1
	oh = 0
	if base.B2i32(yr == oh)|base.B2i32(e == oh) != 0 {
		goto bg
	}
	oG = jG
bh:
	y9 = m.G1
	if y9 == 0 {
		goto bi
	}
	oH = oG
	oI = cK
bj:
	za = m.G1
	if za == 0 {
		goto bk
	}
	fH = oH
	ad = oI
bl:
	zc = m.G1
	if zc == 0 {
		goto bm
	}
	cM = fH
	aq = a9
bn:
	zd = m.G1
	if cM != 0 {
		goto bo
	}
	oM = 1
bp:
	if oM != 0 {
		goto bq
	}
	pb = cM
	pc = ap
br:
	AC = m.G1
	if AC == 0 {
		goto bs
	}
	kb = pb
	bX = pc
bt:
	AE = m.G1
	if base.B2i32(AE == 0)|base.B2i32(e == 3) != 0 {
		goto bu
	}
	pC = kb
bv:
	Bm = m.G1
	if Bm == 0 {
		goto bw
	}
	pF = pC
	kk = aq
	kl = bX
bx:
	Bo = m.G1
	if Bo == 0 {
		goto by
	}
	pH = pF
	pI = ba
bz:
	pJ = pH
	pK = kk
	fU = kl
	cS = pI
bA:
	Bp = m.G1
	if Bp == 0 {
		goto bB
	}
	cT = pJ
	b0 = pK
bC:
	Bq = m.G1
	if cT != 0 {
		goto bD
	}
	pM = 1
bE:
	if pM != 0 {
		goto bF
	}
	qa = cT
	qb = fU
bG:
	CP = m.G1
	if CP == 0 {
		goto bH
	}
	qd = qa
	kG = b0
	kH = qb
	qe = cS
	kI = ad
bI:
	CR = m.G1
	if CR == 0 {
		goto bJ
	}
	qg = qd
	qh = qe
bK:
	f4 = qg
	f5 = kG
	f6 = kH
	Z = qh
	ar = kI
p:
	CS = m.G1
	if CS == 0 {
		goto bL
	}
	qj = f5
	qk = f6
	ak = V
	aH = X
bM:
	ql = f4
	aa = qj
	as = qk
	cX = T
	f7 = U
	qm = W
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CT = m.G1
	if CT == 0 {
		goto bO
	}
	f9 = ql
	bh = f7
	ga = qm
bP:
	C2 = m.G1
	if base.B2i32(C2 == 0)|base.B2i32(e == 6) != 0 {
		goto bQ
	}
	b6 = cX
bR:
	DN = m.G1
	if DN != 0 {
		goto bS
	}
	b7 = base.B2i32(ga == 2)
bT:
	DO = m.G1
	if DO == 0 {
		goto bU
	}
	gi = f9
bV:
	DP = m.G1
	if base.B2i32(DP == 0)|base.B2i32(e == 7) != 0 {
		goto bW
	}
	qK = gi
bX:
	c6 = qK
bY:
	EA = m.G1
	if base.B2i32(EA == 0)|base.B2i32(e == 8) != 0 {
		goto bZ
	}
b0:
	EC = m.G1
	if EC == 0 {
		goto b1
	}
	bk = c6
	aI = aa
	bl = as
	at = b6
	aJ = Z
	au = bh
	av = ak
	aK = b7
	aL = aH
	t = ar
e:
	ED = m.G1
	if ED == 0 {
		goto b2
	}
	aM = bk
	gr = bl
b3:
	EH = m.G1
	if EH == 0 {
		goto b4
	}
	kU = aI
	gs = gr
	kV = aJ
	u = aK
	v = aL
	B = Y
b5:
	EL = m.G1
	if EL == 0 {
		goto b6
	}
	gv = aM
	k0 = kU
	k1 = gs
	k2 = at
	k3 = kV
	k4 = au
	k5 = av
b7:
	EW = m.G1
	if base.B2i32(EW == 0)|base.B2i32(e == 9) != 0 {
		goto b8
	}
b9:
	EY = m.G1
	if EY == 0 {
		goto ca
	}
	rb = gv
	rc = k2
	bm = k5
cb:
	rd = rb
	re = k0
	rf = k1
	b8 = rc
	k6 = k3
	c8 = k4
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	EZ = m.G1
	if EZ == 0 {
		goto cd
	}
	gw = rd
	gx = re
	aO = rf
ce:
	E0 = m.G1
	if base.B2i32(E0 == 0)|base.B2i32(e == 10) != 0 {
		goto cf
	}
	c9 = gx
cg:
	E3 = m.G1
	if E3 == 0 {
		goto ch
	}
	rr = gw
	rs = c9
	rt = b8
	ru = k6
	rv = c8
ci:
	E7 = m.G1
	if E7 != 0 {
		goto cj
	}
	rw = 0
ck:
	rx = rr
	k8 = rs
	ry = aO
	k9 = rt
	la = ru
	lb = rv
	aP = rw
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E8 = m.G1
	if E8 == 0 {
		goto cm
	}
	gC = rx
	gD = ry
cn:
	Fa = m.G1
	if Fa == 0 {
		goto co
	}
	rB = k8
	rC = gD
cp:
	al = gC
	gE = rB
	lc = rC
	ld = k9
	dc = la
	ca = lb
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fc = m.G1
	if Fc == 0 {
		goto cr
	}
	aw = gE
	gF = lc
	D = ld
cs:
	Fe = m.G1
	if base.B2i32(Fe == 0)|base.B2i32(e == 11) != 0 {
		goto ct
	}
	cb = gF
cu:
	Fh = m.G1
	if Fh == 0 {
		goto cv
	}
	Fl = m.G1
	if Fl == 0 {
		goto cw
	}
	aR = dc
cx:
	Fn = m.G1
	if base.B2i32(Fn == 0)|base.B2i32(e == 12) != 0 {
		goto cy
	}
	cc = cb
cz:
	Fq = m.G1
	if Fq == 0 {
		goto cA
	}
	gV = cc
	gW = ca
cB:
	Fu = m.G1
	if base.B2i32(Fu == 0)|base.B2i32(e == 13) != 0 {
		goto cC
	}
	gX = gV
cD:
	Fx = m.G1
	if Fx == 0 {
		goto cE
	}
	g4 = gX
	bq = aR
	br = gW
q:
	FC = m.G1
	if FC == 0 {
		goto cF
	}
	g5 = g4
cG:
	FE = m.G1
	if base.B2i32(FE == 0)|base.B2i32(e == 14) != 0 {
		goto cH
	}
cI:
	Gj = m.G1
	if Gj == 0 {
		goto cJ
	}
	sB = al
	sC = aw
	sD = g5
cK:
	he = sB
	dx = sC
	dy = sD
	dz = D
	dA = bq
	dB = br
r:
	Gm = m.G1
	if Gm == 0 {
		goto cL
	}
	sF = he
	sG = aP
cM:
	Gn = m.G1
	if Gn == 0 {
		goto cN
	}
	sI = sF
	sJ = dy
	z = dA
	y = sG
cO:
	E = x
	sK = sI
	sL = dx
	J = sJ
	dC = dz
	sM = dB
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Go = m.G1
	if Go == 0 {
		goto cQ
	}
	ay = sK
	ae = sL
	hg = sM
cR:
	Gp = m.G1
	if Gp == 0 {
		goto cS
	}
	dD = hg
cT:
	Gr = m.G1
	if dD != 0 {
		goto cU
	}
	sP = 1
cV:
	if sP != 0 {
		goto cW
	}
	ah = ay
	dQ = ae
	cj = dC
	tl = dD
cX:
	GH = m.G1
	if GH != 0 {
		goto cY
	}
	dR = base.B2i32(z != -1)
cZ:
	GI = m.G1
	if GI == 0 {
		goto c0
	}
	GM = m.G1
	if base.B2i32(GM == 0)|base.B2i32(e == 17) != 0 {
		goto c1
	}
	hD = dQ
c2:
	GP = m.G1
	if GP != 0 {
		goto c3
	}
	bu = base.B2i32(hD != -1)
c4:
	GQ = m.G1
	if GQ == 0 {
		goto c5
	}
	l6 = hD
	d7 = cj
c6:
	GV = m.G1
	if base.B2i32(GV == 0)|base.B2i32(e == 18) != 0 {
		goto c7
	}
	cm = l6
c8:
	GY = m.G1
	if GY == 0 {
		goto c9
	}
	hJ = cm
	cn = d7
da:
	GZ = m.G1
	if GZ == 0 {
		goto db
	}
	l7 = hJ
dc:
	G3 = m.G1
	if base.B2i32(G3 == 0)|base.B2i32(e == 19) != 0 {
		goto dd
	}
	bv = l7
de:
	G6 = m.G1
	if G6 == 0 {
		goto df
	}
	l9 = bv
	hK = cn
dg:
	G7 = m.G1
	if base.B2i32(G7 == 0)|base.B2i32(e == 20) != 0 {
		goto dh
	}
	d8 = l9
di:
	Ha = m.G1
	if Ha == 0 {
		goto dj
	}
	tX = bu
dk:
	co = d8
	bw = hK
	ma = tX
ak:
	Hb = m.G1
	if Hb == 0 {
		goto dl
	}
	hL = co
	d9 = ma
dm:
	Hc = m.G1
	if base.B2i32(Hc == 0)|base.B2i32(e == 21) != 0 {
		goto dn
	}
	hM = hL
do:
	Hf = m.G1
	if Hf == 0 {
		goto dp
	}
	tZ = E
	t0 = hM
	t1 = bw
dq:
	md = tZ
	me = t0
	K = t1
	mf = d9
al:
	Hg = m.G1
	if Hg == 0 {
		goto dr
	}
	us = md
ds:
	el = us
	em = me
	en = K
	eo = mf
s:
	Hk = m.G1
	if base.B2i32(Hk == 0)|base.B2i32(e == 22) != 0 {
		goto dt
	}
	ut = el
du:
	Hn = m.G1
	if Hn == 0 {
		goto dv
	}
	uu = ut
	uv = em
	uw = en
	ux = eo
dw:
	Ho = m.G1
	if Ho == 0 {
		goto dx
	}
	bz = uu
	ex = uv
	bA = uw
	bB = ux
t:
	Hs = m.G1
	if base.B2i32(Hs == 0)|base.B2i32(e == 23) != 0 {
		goto dy
	}
dz:
	H7 = m.G1
	if H7 == 0 {
		goto dA
	}
	u6 = ah
	u7 = ex
dB:
	eA = u6
	ib = u7
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H8 = m.G1
	if H8 == 0 {
		goto dD
	}
	Ic = m.G1
	if base.B2i32(Ic == 0)|base.B2i32(e == 24) != 0 {
		goto dE
	}
dF:
	IR = m.G1
	if IR == 0 {
		goto dG
	}
	vF = eA
	vG = ib
dH:
	aY = bz
	it = vF
	aZ = vG
	cu = bA
	a0 = bB
u:
	IS = m.G1
	if IS == 0 {
		goto dI
	}
	vI = it
	eL = J
dJ:
	IT = m.G1
	if IT == 0 {
		goto dK
	}
	mM = vI
	cv = cu
dL:
	IV = m.G1
	if base.B2i32(IV == 0)|base.B2i32(e == 25) != 0 {
		goto dM
	}
	iv = mM
dN:
	IY = m.G1
	if IY == 0 {
		goto dO
	}
	mV = aY
	vV = iv
	mW = aZ
	mX = eL
	mY = cv
	mZ = z
	m0 = a0
	m1 = y
dP:
	if A != 0 {
		goto dQ
	}
	vW = 1942
dR:
	I3 = m.G1
	if I3 != 0 {
		goto dS
	}
	iC = vW
dT:
	I4 = m.G1
	if base.B2i32(I4 == 0)|base.B2i32(e == 26) != 0 {
		goto dU
	}
dV:
	O = mV
	iD = iC
	bE = mW
	bF = mX
	iE = mY
	bG = mZ
	bH = m0
	bI = m1
	bJ = u
	bK = v
	F = B
v:
	I6 = m.G1
	if I6 == 0 {
		goto dW
	}
	iF = iD
	a1 = iE
dX:
	I7 = m.G1
	if I7 == 0 {
		goto dY
	}
	eT = iF
dZ:
	I8 = m.G1
	if eT != 0 {
		goto d0
	}
	vY = 1
d1:
	if vY != 0 {
		goto d2
	}
d3:
	JT = m.G1
	if JT == 0 {
		goto d4
	}
	wa = eT
	wb = bE
	a3 = bG
	cx = bI
d5:
	am = wa
	bL = wb
	wc = bF
	wd = bJ
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JU = m.G1
	if JU == 0 {
		goto d7
	}
	eY = wc
	eZ = wd
d8:
	J1 = m.G1
	if eZ != 0 {
		goto d9
	}
	wh = 1
ea:
	if wh == 0 {
		iQ = eY
		goto am
	}
	J2 = m.G1
	if base.B2i32(J2 == 0)|base.B2i32(e == 28) != 0 {
		goto eb
	}
	iJ = eY
ec:
	J5 = m.G1
	if J5 == 0 {
		goto ed
	}
	iQ = iJ
am:
	Ka = m.G1
	if Ka == 0 {
		goto ee
	}
	e7 = am
	cz = bL
	cA = iQ
	e8 = a3
	cB = cx
	cC = eZ
h:
	Kb = m.G1
	if Kb == 0 {
		goto ef
	}
	iR = e7
	H = e8
eg:
	Kc = m.G1
	if Kc == 0 {
		goto eh
	}
	ww = iR
	wx = cA
	aB = cB
	bM = bK
ei:
	an = ww
	wy = cz
	a4 = wx
	iS = a1
	e9 = bH
	wz = cC
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kd = m.G1
	if Kd == 0 {
		goto ek
	}
	bN = wy
	aC = iS
	fa = wz
el:
	Kk = m.G1
	if base.B2i32(Kk == 0)|base.B2i32(e == 29) != 0 {
		goto em
	}
	fb = e9
en:
	Kn = m.G1
	if Kn == 0 {
		goto eo
	}
	Kr = m.G1
	if base.B2i32(Kr == 0)|base.B2i32(e == 30) != 0 {
		goto ep
	}
eq:
	K6 = m.G1
	if K6 == 0 {
		goto er
	}
	i9 = an
	cE = bN
	cF = a4
	cG = aC
	P = fb
	Q = aB
	R = fa
	S = bM
w:
	K7 = m.G1
	if K7 == 0 {
		goto es
	}
	ja = i9
et:
	K9 = m.G1
	if K9 == 0 {
		goto eu
	}
	jb = ja
ev:
	La = m.G1
	if La == 0 {
		goto ew
	}
	nz = jb
	nA = cF
ex:
	Lc = m.G1
	if base.B2i32(Lc == 0)|base.B2i32(e == 31) != 0 {
		goto ey
	}
	jf = nz
ez:
	LP = m.G1
	if LP == 0 {
		goto eA
	}
eB:
	xh = jf
	jg = nA
eC:
	LQ = m.G1
	if LQ == 0 {
		goto eD
	}
	nJ = O
	fp = xh
	jh = cE
	bQ = cG
eE:
	LT = m.G1
	if base.B2i32(LT == 0)|base.B2i32(e == 32) != 0 {
		goto eF
	}
	ji = nJ
eG:
	LW = m.G1
	if LW == 0 {
		goto eH
	}
	nS = ji
	jp = fp
	fx = jh
	ao = jg
	aE = bQ
an:
	L2 = m.G1
	if L2 != 0 {
		goto eI
	}
	jq = base.B2i32(A == 0)
eJ:
	L6 = m.G1
	if L6 == 0 {
		goto eK
	}
	nT = jq
	nU = jp
	fy = fx
eL:
	Mb = m.G1
	if base.B2i32(Mb == 0)|base.B2i32(e == 33) != 0 {
		goto eM
	}
	fz = nU
eN:
	MH = m.G1
	if MH != 0 {
		goto eO
	}
	js = fy * 20
eP:
	MI = m.G1
	if base.B2i32(MI == 0)|base.B2i32(e == 34) != 0 {
		goto eQ
	}
	n6 = fy
eR:
	Nl = m.G1
	if Nl == 0 {
		goto eS
	}
	xR = js
eT:
	n7 = xR
	jv = fz
	n8 = n6
ao:
	Nm = m.G1
	if Nm == 0 {
		goto eU
	}
	n9 = n7
	a6 = n8
eV:
	Np = m.G1
	if base.B2i32(Np == 0)|base.B2i32(e == 35) != 0 {
		goto eW
	}
	a7 = jv
eX:
	Ns = m.G1
	if Ns != 0 {
		goto eY
	}
	jw = base.B2i32(a7 == -1)
eZ:
	Nt = m.G1
	if Nt == 0 {
		goto e0
	}
	jx = jw
e1:
	Nv = m.G1
	if base.B2i32(Nv == 0)|base.B2i32(e == 36) != 0 {
		goto e2
	}
	xT = jx
e3:
	jy = xT
ap:
	Ny = m.G1
	if base.B2i32(Ny == 0)|base.B2i32(e == 37) != 0 {
		goto e4
	}
	a8 = a7
e5:
	NB = m.G1
	if NB != 0 {
		goto e6
	}
	jz = base.B2i32(a8 == -1)
e7:
	NC = m.G1
	if NC == 0 {
		goto e8
	}
	jA = jz
e9:
	NE = m.G1
	if base.B2i32(NE == 0)|base.B2i32(e == 38) != 0 {
		goto fa
	}
	xW = jA
fb:
	jB = xW
aq:
	NH = m.G1
	if NH != 0 {
		goto fc
	}
	jC = 0
fd:
	NI = m.G1
	if base.B2i32(NI == 0)|base.B2i32(e == 39) != 0 {
		goto fe
	}
	fC = a8
ff:
	NL = m.G1
	if NL != 0 {
		goto fg
	}
	oa = base.B2i32(fC == -1)
fh:
	NM = m.G1
	if NM == 0 {
		goto fi
	}
fj:
	NN = m.G1
	if base.B2i32(NN == 0)|base.B2i32(e == 40) != 0 {
		goto fk
	}
x:
	NQ = m.G1
	if NQ == 0 {
		goto fl
	}
fm:
	w = jC
b:
	NR = m.G1
	if NR == 0 {
		goto fn
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	xY = m.G2
	xZ = m.G2
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = x0 + -64
	x1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(x1)))
	x2 = *(*int32)(unsafe.Add(a, uint32(G)))
	x3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	x4 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	x5 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	x6 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	x7 = *(*int32)(unsafe.Add(a, uint32(G)+24))
	x8 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	x9 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	ya = *(*int32)(unsafe.Add(a, uint32(G)+36))
	yb = *(*int32)(unsafe.Add(a, uint32(G)+40))
	yc = *(*int32)(unsafe.Add(a, uint32(G)+44))
	yd = *(*int32)(unsafe.Add(a, uint32(G)+48))
	ye = *(*int32)(unsafe.Add(a, uint32(G)+52))
	yf = *(*int32)(unsafe.Add(a, uint32(G)+56))
	yg = *(*int32)(unsafe.Add(a, uint32(G)+60))
	yh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	x = x2
	A = yh
	c = x3
	d = x4
	ob = x5
	a9 = x6
	ap = x7
	T = x8
	ba = x9
	U = yb
	V = ya
	W = yc
	oc = yd
	X = ye
	jD = yf
	Y = yg
	goto a9
a:
	NS = m.G2
	NT = *(*int32)(unsafe.Add(a, uint32(NS)))
	*(*int32)(unsafe.Add(a, uint32(NT))) = s
	NU = m.G2
	NV = m.G2
	NW = *(*int32)(unsafe.Add(a, uint32(NV)))
	*(*int32)(unsafe.Add(a, uint32(NU))) = NW + 4
	NX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(NX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+60)) = r
	NY = m.G2
	NZ = m.G2
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)))
	*(*int32)(unsafe.Add(a, uint32(NY))) = N0 - -64
	m.StepsLeft = b
	return 0
ba:
	yj = m.G2
	yk = m.G2
	yl = *(*int32)(unsafe.Add(a, uint32(yk)))
	*(*int32)(unsafe.Add(a, uint32(yj))) = yl - 4
	ym = m.G2
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	e = yo
	goto bb
bc:
	od = m.G0
	oe = od - 112
	m.G0 = oe
	jE = od
	C = oe
	goto bd
be:
	if A != 0 {
		oH = jE
		oI = jD
		goto bj
	}
	jF = x + 32
	of = int32(*(*uint16)(unsafe.Add(a, uint32(jF))))
	fD = 24
	og = base.B2i32(of&fD != fD)
	if of&fD != fD {
		qd = og
		kG = a9
		kH = ap
		qe = ba
		kI = jF
		goto bI
	}
	jG = og
	cK = jF
	goto bf
bg:
	aF = 0
	ys = m.G1
	if ys == 2 {
		goto fo
	}
	oi = aF
	jH = aF
	jI = aF
	oj = aF
	jJ = aF
	jK = aF
	jL = aF
fp:
	yE = m.G1
	if yE == 2 {
		goto fq
	}
	jM = aF
fr:
	yL = m.G1
	if yL == 0 {
		goto fs
	}
	jN = oi
	bR = oj
ft:
	yM = m.G1
	om = 0
	if base.B2i32(yM == om)|base.B2i32(jM == om) != 0 {
		goto fu
	}
	bS = jI
fv:
	yP = m.G1
	if yP == 0 {
		goto fw
	}
	op = jH
	oq = jJ
	fE = jK
	jO = jL
fx:
	or = jN
	cL = op
	fF = oq
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yQ = m.G1
	if yQ == 0 {
		goto fz
	}
	fG = or
fA:
	yW = m.G1
	if base.B2i32(yW == 0)|base.B2i32(jM == 1) != 0 {
		goto fB
	}
fC:
	yY = m.G1
	if yY == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	y8 = m.G1
	if y8 == 1 {
		f = x
		g = jG
		h = a9
		i = ap
		j = T
		k = ba
		l = U
		n = V
		o = W
		p = X
		q = cK
		r = Y
		s = 0
		goto a
	}
	oG = oF
	goto bh
fo:
	yt = m.G2
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	*(*int32)(unsafe.Add(a, uint32(yt))) = yv - 28
	yw = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(yw)))
	yx = *(*int32)(unsafe.Add(a, uint32(bb)))
	yy = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	yA = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	yB = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	yC = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	yD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	oi = yx
	jH = yy
	jI = yD
	oj = yz
	jJ = yA
	jK = yB
	jL = yC
	goto fp
as:
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(y0))) = oE
	y1 = m.G2
	y2 = m.G2
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(y1))) = y3 + 4
	y4 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = oy
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = oA
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = oB
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = oC
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = oD
	y5 = m.G2
	y6 = m.G2
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	*(*int32)(unsafe.Add(a, uint32(y5))) = y7 + 28
	oF = 0
	goto ar
fq:
	yF = m.G2
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	*(*int32)(unsafe.Add(a, uint32(yF))) = yH - 4
	yI = m.G2
	yJ = *(*int32)(unsafe.Add(a, uint32(yI)))
	yK = *(*int32)(unsafe.Add(a, uint32(yJ)))
	jM = yK
	goto fr
fs:
	ok = m.G0
	ol = ok - 16
	m.G0 = ol
	jN = ok
	bR = ol
	goto ft
fu:
	on = 1
	m.StepsLeft = b - 1
	yN = Fn1689(m, on)
	a = m.M
	b = m.StepsLeft
	yO = m.G1
	if yO == on {
		oy = jN
		oz = jH
		oA = jI
		oB = jJ
		oC = jK
		oD = jL
		oE = 0
		goto as
	}
	bS = yN
	goto fv
fw:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = bS
	oo = 0
	op = oo
	oq = oo
	fE = bS + 8
	jO = bS + 16
	goto fx
fz:
	os = *(*int32)(unsafe.Add(a, uint32(bS)))
	if os&8192 == 0 {
		goto fE
	}
	if uint32(cL) < uint32(int32(uint32(os)>>15)&127) {
		ot = fE
		goto at
	}
fF:
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bR + 12
	yT = *(*int32)(unsafe.Add(a, _consts[30]))
	m.G0 = bR + 16
	oF = yT
	goto ar
at:
	ou = *(*int32)(unsafe.Add(a, uint32(ot+fF)))
	ov = ou + 12
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+1)))
	if yU&32 != 0 {
		goto fG
	}
	ow = ov
fH:
	fG = ow
	goto fA
fE:
	yR = *(*int32)(unsafe.Add(a, uint32(fE)))
	if yR <= cL {
		goto fF
	}
	yS = *(*int32)(unsafe.Add(a, uint32(jO)))
	ot = yS
	goto at
fG:
	yV = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = yV
	goto fH
fB:
	m.StepsLeft = b - 1
	Fn1687(m, fG, 0)
	a = m.M
	b = m.StepsLeft
	ox = 1
	yX = m.G1
	if yX == ox {
		oy = fG
		oz = cL
		oA = bS
		oB = fF
		oC = fE
		oD = jO
		oE = ox
		goto as
	}
	goto fC
fD:
	or = fG
	cL = cL + 1
	fF = fF + 4
	goto fy
bi:
	jP = x + 84
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	if jQ != 0 {
		f4 = jP
		f5 = a9
		f6 = ap
		Z = jQ
		ar = cK
		goto p
	}
	bk = jP
	aI = a9
	bl = ap
	at = T
	aJ = jQ
	au = U
	av = V
	aK = W
	aL = X
	t = cK
	goto e
bk:
	base.MemoryFill(m, A, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = 2
	oJ = x + 32
	zb = int32(*(*uint16)(unsafe.Add(a, uint32(oJ))))
	oK = 24
	fH = base.B2i32(zb&oK != oK)
	ad = oJ
	goto bl
bm:
	if fH != 0 {
		pF = fH
		kk = a9
		kl = ap
		goto bx
	}
	oL = *(*int32)(unsafe.Add(a, _consts[30]))
	cM = base.B2i32(oL&-3 == 0)
	aq = oL
	goto bn
bo:
	oM = zd
	goto bp
bq:
	ze = m.G1
	if base.B2i32(ze == 0)|base.B2i32(e == 1) != 0 {
		goto fI
	}
	bU = cM
fJ:
	zV = m.G1
	if zV == 0 {
		goto fK
	}
	jZ = ap
fL:
	zW = m.G1
	if base.B2i32(zW == 0)|base.B2i32(e == 2) != 0 {
		goto fM
	}
	o8 = jZ
fN:
	AB = m.G1
	if AB == 0 {
		goto fO
	}
	pa = o8
fP:
	pb = bU
	pc = pa
	goto br
fI:
	fI = 0
	zf = m.G1
	if zf == 2 {
		goto fQ
	}
	oN = fI
	oO = fI
	oP = fI
fR:
	zn = m.G1
	if zn == 2 {
		goto fS
	}
	fJ = fI
fT:
	zu = m.G1
	if zu == 0 {
		goto fU
	}
	cN = oN
	cO = oO
	fK = oP
fV:
	zy = m.G1
	if cO != 0 {
		goto fW
	}
	oQ = 1
fX:
	if oQ != 0 {
		goto fY
	}
	fL = cN
fZ:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(fJ == 1) != 0 {
		goto f0
	}
	bT = fL
f1:
	zG = m.G1
	if zG == 0 {
		goto f2
	}
	jT = cO
f3:
	zH = m.G1
	if base.B2i32(zH == 0)|base.B2i32(fJ == 2) != 0 {
		goto f4
	}
	oU = jT
f5:
	zK = m.G1
	if zK == 0 {
		goto f6
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oV = 1
	zU = m.G1
	if zU == oV {
		f = x
		g = cM
		h = aq
		i = ap
		j = T
		k = ba
		l = U
		n = V
		o = W
		p = X
		q = ad
		r = Y
		s = oV
		goto a
	}
	bU = jY
	goto fJ
fQ:
	zg = m.G2
	zh = m.G2
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	*(*int32)(unsafe.Add(a, uint32(zg))) = zi - 12
	zj = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(zj)))
	zk = *(*int32)(unsafe.Add(a, uint32(jR)))
	zl = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	oN = zk
	oO = zm
	oP = zl
	goto fR
z:
	zL = m.G2
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	*(*int32)(unsafe.Add(a, uint32(zM))) = jW
	zN = m.G2
	zO = m.G2
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	*(*int32)(unsafe.Add(a, uint32(zN))) = zP + 4
	zQ = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(zQ)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jU
	*(*int32)(unsafe.Add(a, uint32(jX)+4)) = jV
	*(*int32)(unsafe.Add(a, uint32(jX)+8)) = fK
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT + 12
	jY = 0
	goto y
fS:
	zo = m.G2
	zp = m.G2
	zq = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zo))) = zq - 4
	zr = m.G2
	zs = *(*int32)(unsafe.Add(a, uint32(zr)))
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	fJ = zt
	goto fT
fU:
	zv = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	zw = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	zx = *(*int32)(unsafe.Add(a, _consts[9]))
	cN = zv
	cO = base.B2i32(zw == 0)
	fK = zx
	goto fV
fW:
	oQ = zy
	goto fX
fY:
	zz = m.G1
	oR = 0
	if base.B2i32(zz == oR)|base.B2i32(fJ == oR) != 0 {
		goto f7
	}
	jS = cN
f8:
	zC = m.G1
	if zC == 0 {
		goto f9
	}
	fL = jS
	goto fZ
f7:
	m.StepsLeft = b - 1
	zA = Fn1440(m, fK, cN, 8199, 8)
	a = m.M
	b = m.StepsLeft
	zB = m.G1
	if zB == 1 {
		jU = cN
		jV = cO
		jW = 0
		goto z
	}
	jS = zA
	goto f8
f9:
	jY = jS
	goto y
f0:
	m.StepsLeft = b - 1
	zE = Fn1440(m, fK, fL, 7, 20)
	a = m.M
	b = m.StepsLeft
	oS = 1
	zF = m.G1
	if zF == oS {
		jU = fL
		jV = cO
		jW = oS
		goto z
	}
	bT = zE
	goto f1
f2:
	oT = bT + 12
	*(*int32)(unsafe.Add(a, uint32(oT))) = 0
	jT = oT
	goto f3
f4:
	m.StepsLeft = b - 1
	zI = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	zJ = m.G1
	if zJ == 1 {
		jU = bT
		jV = jT
		jW = 2
		goto z
	}
	oU = zI
	goto f5
f6:
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(bT+16))) = oU
	jY = bT
	goto y
fK:
	oW = bU + 4
	*(*int32)(unsafe.Add(a, uint32(oW))) = 0
	jZ = oW
	goto fL
fM:
	fM = 0
	zX = m.G1
	if zX == 2 {
		goto ga
	}
	j0 = aq
	fN = 3073
	j1 = fM
	cP = 1940
	j2 = bU
	oX = fM
gb:
	z8 = m.G1
	if z8 == 2 {
		goto gc
	}
	j3 = fM
gd:
	Af = m.G1
	if Af == 0 {
		goto ge
	}
	fO = j0
	j5 = j1
	fP = oX
gf:
	Ah = m.G1
	if fO != 0 {
		goto gg
	}
	oY = 1
gh:
	j6 = 0
	Ai = m.G1
	if base.B2i32(Ai == j6)|base.B2i32(j3 == j6) != 0 {
		goto gi
	}
	oZ = j6
gj:
	if oZ != 0 {
		goto gk
	}
	j7 = j5
gl:
	Al = m.G1
	if Al == 0 {
		goto gm
	}
	j8 = fO
	j9 = fN
gn:
	An = m.G1
	if base.B2i32(An == 0)|base.B2i32(j3 == 1) != 0 {
		goto gp
	}
	o2 = cP
gq:
	Aq = m.G1
	if Aq == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	AA = m.G1
	if AA == 1 {
		f = x
		g = bU
		h = aq
		i = jZ
		j = T
		k = ba
		l = U
		n = V
		o = W
		p = X
		q = ad
		r = Y
		s = 2
		goto a
	}
	o8 = o7
	goto fN
ga:
	zY = m.G2
	zZ = m.G2
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	*(*int32)(unsafe.Add(a, uint32(zY))) = z0 - 24
	z1 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(z1)))
	z2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	z3 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	z4 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	z5 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	z6 = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	z7 = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	j0 = z2
	fN = z3
	j1 = z4
	cP = z5
	j2 = z6
	oX = z7
	goto gb
av:
	Ar = m.G2
	As = *(*int32)(unsafe.Add(a, uint32(Ar)))
	*(*int32)(unsafe.Add(a, uint32(As))) = o6
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av + 4
	Aw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(Aw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = o3
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = o4
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = o5
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = j2
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = fP
	Ax = m.G2
	Ay = m.G2
	Az = *(*int32)(unsafe.Add(a, uint32(Ay)))
	*(*int32)(unsafe.Add(a, uint32(Ax))) = Az + 24
	o7 = 0
	goto au
gc:
	z9 = m.G2
	Aa = m.G2
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(z9))) = Ab - 4
	Ac = m.G2
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	j3 = Ae
	goto gd
ge:
	Ag = m.G0
	bd = Ag - 32
	m.G0 = bd
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+28)) = j4
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = j1
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = fN
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = j0
	fO = base.B2i32(cP == j4)
	j5 = j4
	fP = bd
	goto gf
gg:
	oY = Ah
	goto gh
gi:
	oZ = oY
	goto gj
gk:
	o0 = 0
	m.StepsLeft = b - 1
	Aj = Fn2940(m, cP, j2, o0, -1)
	a = m.M
	b = m.StepsLeft
	Ak = m.G1
	if Ak == 1 {
		o3 = fO
		o4 = fN
		o5 = j5
		o6 = o0
		goto av
	}
	j7 = Aj
	goto gl
gm:
	Am = *(*int32)(unsafe.Add(a, _consts[9]))
	j8 = fP + 12
	j9 = Am
	goto gn
gp:
	m.StepsLeft = b - 1
	Ao = Fn5061(m, 2859, j8, j7, j9)
	a = m.M
	b = m.StepsLeft
	o1 = 1
	Ap = m.G1
	if Ap == o1 {
		o3 = j8
		o4 = j9
		o5 = j7
		o6 = o1
		goto av
	}
	o2 = Ao
	goto gq
gr:
	m.G0 = fP + 32
	o7 = o2
	goto au
fO:
	o9 = A + 84
	*(*int32)(unsafe.Add(a, uint32(o9))) = bU
	pa = o9
	goto fP
bs:
	ka = A + 32
	AD = int32(*(*uint16)(unsafe.Add(a, uint32(ka))))
	pd = AD | 24
	*(*uint16)(unsafe.Add(a, uint32(ka))) = uint16(pd)
	kb = ka
	bX = pd
	goto bt
bu:
	aG = 0
	AF = m.G1
	if AF == 2 {
		goto gs
	}
	pe = aG
	kc = aG
	kd = aG
	pf = aG
	ke = aG
	kf = aG
	kg = aG
gt:
	AR = m.G1
	if AR == 2 {
		goto gu
	}
	kh = aG
gv:
	AY = m.G1
	if AY == 0 {
		goto gw
	}
	ki = pe
	bY = pf
gx:
	AZ = m.G1
	pi = 0
	if base.B2i32(AZ == pi)|base.B2i32(kh == pi) != 0 {
		goto gy
	}
	bZ = kd
gz:
	A2 = m.G1
	if A2 == 0 {
		goto gA
	}
	pl = kc
	pm = ke
	fQ = kf
	kj = kg
gB:
	pn = ki
	cQ = pl
	fR = pm
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A3 = m.G1
	if A3 == 0 {
		goto gD
	}
	fS = pn
gE:
	A9 = m.G1
	if base.B2i32(A9 == 0)|base.B2i32(kh == 1) != 0 {
		goto gF
	}
gG:
	Bb = m.G1
	if Bb == 0 {
		goto gH
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Bl = m.G1
	if Bl == 1 {
		f = x
		g = kb
		h = aq
		i = bX
		j = T
		k = ba
		l = U
		n = V
		o = W
		p = X
		q = ad
		r = Y
		s = 3
		goto a
	}
	pC = pB
	goto bv
gs:
	AG = m.G2
	AH = m.G2
	AI = *(*int32)(unsafe.Add(a, uint32(AH)))
	*(*int32)(unsafe.Add(a, uint32(AG))) = AI - 28
	AJ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(AJ)))
	AK = *(*int32)(unsafe.Add(a, uint32(be)))
	AL = *(*int32)(unsafe.Add(a, uint32(be)+4))
	AM = *(*int32)(unsafe.Add(a, uint32(be)+8))
	AN = *(*int32)(unsafe.Add(a, uint32(be)+16))
	AO = *(*int32)(unsafe.Add(a, uint32(be)+20))
	AP = *(*int32)(unsafe.Add(a, uint32(be)+24))
	AQ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	pe = AK
	kc = AL
	kd = AQ
	pf = AM
	ke = AN
	kf = AO
	kg = AP
	goto gt
ax:
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bd))) = pA
	Be = m.G2
	Bf = m.G2
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)))
	*(*int32)(unsafe.Add(a, uint32(Be))) = Bg + 4
	Bh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(Bh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = pu
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = pv
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = pw
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = px
	*(*int32)(unsafe.Add(a, uint32(bf)+20)) = py
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = pz
	Bi = m.G2
	Bj = m.G2
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = Bk + 28
	pB = 0
	goto aw
gu:
	AS = m.G2
	AT = m.G2
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	*(*int32)(unsafe.Add(a, uint32(AS))) = AU - 4
	AV = m.G2
	AW = *(*int32)(unsafe.Add(a, uint32(AV)))
	AX = *(*int32)(unsafe.Add(a, uint32(AW)))
	kh = AX
	goto gv
gw:
	pg = m.G0
	ph = pg - 16
	m.G0 = ph
	ki = pg
	bY = ph
	goto gx
gy:
	pj = 1
	m.StepsLeft = b - 1
	A0 = Fn1689(m, pj)
	a = m.M
	b = m.StepsLeft
	A1 = m.G1
	if A1 == pj {
		pu = ki
		pv = kc
		pw = kd
		px = ke
		py = kf
		pz = kg
		pA = 0
		goto ax
	}
	bZ = A0
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	pk = 0
	pl = pk
	pm = pk
	fQ = bZ + 8
	kj = bZ + 16
	goto gB
gD:
	po = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if po&8192 == 0 {
		goto gI
	}
	if uint32(cQ) < uint32(int32(uint32(po)>>15)&127) {
		pp = fQ
		goto ay
	}
gJ:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	A6 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.G0 = bY + 16
	pB = A6
	goto aw
ay:
	pq = *(*int32)(unsafe.Add(a, uint32(pp+fR)))
	pr = pq + 12
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(pq)+1)))
	if A7&32 != 0 {
		goto gK
	}
	ps = pr
gL:
	fS = ps
	goto gE
gI:
	A4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if A4 <= cQ {
		goto gJ
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(kj)))
	pp = A5
	goto ay
gK:
	A8 = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = A8
	goto gL
gF:
	m.StepsLeft = b - 1
	Fn1687(m, fS, 0)
	a = m.M
	b = m.StepsLeft
	pt = 1
	Ba = m.G1
	if Ba == pt {
		pu = fS
		pv = cQ
		pw = bZ
		px = fR
		py = fQ
		pz = kj
		pA = pt
		goto ax
	}
	goto gG
gH:
	pn = fS
	cQ = cQ + 1
	fR = fR + 4
	goto gC
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(x+84)))
	Bn = base.B2i32(cR == 0)
	if cR == 0 {
		bk = Bn
		aI = aq
		bl = bX
		at = T
		aJ = cR
		au = U
		av = V
		aK = W
		aL = X
		t = ad
		goto e
	}
	pD = *(*int32)(unsafe.Add(a, uint32(A+84)))
	pE = base.B2i32(pD == 0)
	if pD == 0 {
		pJ = pE
		pK = aq
		fU = bX
		cS = cR
		goto bA
	}
	f4 = pE
	f5 = aq
	f6 = bX
	Z = cR
	ar = ad
	goto p
by:
	fT = *(*int32)(unsafe.Add(a, uint32(x+84)))
	pG = base.B2i32(fT == 0)
	if fT == 0 {
		bk = pG
		aI = kk
		bl = kl
		at = T
		aJ = fT
		au = U
		av = V
		aK = W
		aL = X
		t = ad
		goto e
	}
	pH = pG
	pI = fT
	goto bz
bB:
	pL = *(*int32)(unsafe.Add(a, _consts[30]))
	cT = base.B2i32(pL&-3 == 0)
	b0 = pL
	goto bC
bD:
	pM = Bq
	goto bE
bF:
	Br = m.G1
	if base.B2i32(Br == 0)|base.B2i32(e == 4) != 0 {
		goto gM
	}
	b2 = cT
gN:
	B8 = m.G1
	if B8 == 0 {
		goto gO
	}
	ku = fU
gP:
	B9 = m.G1
	if base.B2i32(B9 == 0)|base.B2i32(e == 5) != 0 {
		goto gQ
	}
	p7 = ku
gR:
	CO = m.G1
	if CO == 0 {
		goto gS
	}
	p9 = p7
gT:
	qa = b2
	qb = p9
	goto bG
gM:
	fV = 0
	Bs = m.G1
	if Bs == 2 {
		goto gU
	}
	pN = fV
	pO = fV
	pP = fV
gV:
	BA = m.G1
	if BA == 2 {
		goto gW
	}
	fW = fV
gX:
	BH = m.G1
	if BH == 0 {
		goto gY
	}
	cU = pN
	cV = pO
	fX = pP
gZ:
	BL = m.G1
	if cV != 0 {
		goto g0
	}
	pQ = 1
g1:
	if pQ != 0 {
		goto g2
	}
	fY = cU
g3:
	BQ = m.G1
	if base.B2i32(BQ == 0)|base.B2i32(fW == 1) != 0 {
		goto g4
	}
	b1 = fY
g5:
	BT = m.G1
	if BT == 0 {
		goto g6
	}
	ko = cV
g7:
	BU = m.G1
	if base.B2i32(BU == 0)|base.B2i32(fW == 2) != 0 {
		goto g8
	}
	pU = ko
g9:
	BX = m.G1
	if BX == 0 {
		goto ha
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	B7 = m.G1
	if B7 == 1 {
		f = x
		g = cT
		h = b0
		i = fU
		j = T
		k = cS
		l = U
		n = V
		o = W
		p = X
		q = ad
		r = Y
		s = 4
		goto a
	}
	b2 = kt
	goto gN
gU:
	Bt = m.G2
	Bu = m.G2
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	*(*int32)(unsafe.Add(a, uint32(Bt))) = Bv - 12
	Bw = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(Bw)))
	Bx = *(*int32)(unsafe.Add(a, uint32(km)))
	By = *(*int32)(unsafe.Add(a, uint32(km)+8))
	Bz = *(*int32)(unsafe.Add(a, uint32(km)+4))
	pN = Bx
	pO = Bz
	pP = By
	goto gV
B:
	BY = m.G2
	BZ = *(*int32)(unsafe.Add(a, uint32(BY)))
	*(*int32)(unsafe.Add(a, uint32(BZ))) = kr
	B0 = m.G2
	B1 = m.G2
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)))
	*(*int32)(unsafe.Add(a, uint32(B0))) = B2 + 4
	B3 = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(B3)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = kp
	*(*int32)(unsafe.Add(a, uint32(ks)+4)) = kq
	*(*int32)(unsafe.Add(a, uint32(ks)+8)) = fX
	B4 = m.G2
	B5 = m.G2
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = B6 + 12
	kt = 0
	goto A
gW:
	BB = m.G2
	BC = m.G2
	BD = *(*int32)(unsafe.Add(a, uint32(BC)))
	*(*int32)(unsafe.Add(a, uint32(BB))) = BD - 4
	BE = m.G2
	BF = *(*int32)(unsafe.Add(a, uint32(BE)))
	BG = *(*int32)(unsafe.Add(a, uint32(BF)))
	fW = BG
	goto gX
gY:
	BI = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	BJ = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	BK = *(*int32)(unsafe.Add(a, _consts[9]))
	cU = BI
	cV = base.B2i32(BJ == 0)
	fX = BK
	goto gZ
g0:
	pQ = BL
	goto g1
g2:
	BM = m.G1
	pR = 0
	if base.B2i32(BM == pR)|base.B2i32(fW == pR) != 0 {
		goto hb
	}
	kn = cU
hc:
	BP = m.G1
	if BP == 0 {
		goto hd
	}
	fY = kn
	goto g3
hb:
	m.StepsLeft = b - 1
	BN = Fn1440(m, fX, cU, 8199, 8)
	a = m.M
	b = m.StepsLeft
	BO = m.G1
	if BO == 1 {
		kp = cU
		kq = cV
		kr = 0
		goto B
	}
	kn = BN
	goto hc
hd:
	kt = kn
	goto A
g4:
	m.StepsLeft = b - 1
	BR = Fn1440(m, fX, fY, 7, 20)
	a = m.M
	b = m.StepsLeft
	pS = 1
	BS = m.G1
	if BS == pS {
		kp = fY
		kq = cV
		kr = pS
		goto B
	}
	b1 = BR
	goto g5
g6:
	pT = b1 + 12
	*(*int32)(unsafe.Add(a, uint32(pT))) = 0
	ko = pT
	goto g7
g8:
	m.StepsLeft = b - 1
	BV = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	BW = m.G1
	if BW == 1 {
		kp = b1
		kq = ko
		kr = 2
		goto B
	}
	pU = BV
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(b1+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(b1+16))) = pU
	kt = b1
	goto A
gO:
	pV = b2 + 4
	*(*int32)(unsafe.Add(a, uint32(pV))) = 0
	ku = pV
	goto gP
gQ:
	fZ = 0
	Ca = m.G1
	if Ca == 2 {
		goto he
	}
	kv = b0
	f0 = 3073
	kw = fZ
	cW = 1940
	kx = b2
	pW = fZ
hf:
	Cl = m.G1
	if Cl == 2 {
		goto hg
	}
	ky = fZ
hh:
	Cs = m.G1
	if Cs == 0 {
		goto hi
	}
	f1 = kv
	kA = kw
	f2 = pW
hj:
	Cu = m.G1
	if f1 != 0 {
		goto hk
	}
	pX = 1
hl:
	kB = 0
	Cv = m.G1
	if base.B2i32(Cv == kB)|base.B2i32(ky == kB) != 0 {
		goto hm
	}
	pY = kB
hn:
	if pY != 0 {
		goto ho
	}
	kC = kA
hp:
	Cy = m.G1
	if Cy == 0 {
		goto hq
	}
	kD = f1
	kE = f0
hr:
	CA = m.G1
	if base.B2i32(CA == 0)|base.B2i32(ky == 1) != 0 {
		goto hs
	}
	p1 = cW
ht:
	CD = m.G1
	if CD == 0 {
		goto hu
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	CN = m.G1
	if CN == 1 {
		f = x
		g = b2
		h = b0
		i = ku
		j = T
		k = cS
		l = U
		n = V
		o = W
		p = X
		q = ad
		r = Y
		s = 5
		goto a
	}
	p7 = p6
	goto gR
he:
	Cb = m.G2
	Cc = m.G2
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)))
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cd - 24
	Ce = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(Ce)))
	Cf = *(*int32)(unsafe.Add(a, uint32(b3)))
	Cg = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Ci = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Cj = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	Ck = *(*int32)(unsafe.Add(a, uint32(b3)+20))
	kv = Cf
	f0 = Cg
	kw = Ch
	cW = Ci
	kx = Cj
	pW = Ck
	goto hf
aA:
	CE = m.G2
	CF = *(*int32)(unsafe.Add(a, uint32(CE)))
	*(*int32)(unsafe.Add(a, uint32(CF))) = p5
	CG = m.G2
	CH = m.G2
	CI = *(*int32)(unsafe.Add(a, uint32(CH)))
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI + 4
	CJ = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(CJ)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = p2
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = p3
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = p4
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(b4)+16)) = kx
	*(*int32)(unsafe.Add(a, uint32(b4)+20)) = f2
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM + 24
	p6 = 0
	goto az
hg:
	Cm = m.G2
	Cn = m.G2
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)))
	*(*int32)(unsafe.Add(a, uint32(Cm))) = Co - 4
	Cp = m.G2
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	ky = Cr
	goto hh
hi:
	Ct = m.G0
	bg = Ct - 32
	m.G0 = bg
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(bg)+28)) = kz
	*(*int32)(unsafe.Add(a, uint32(bg)+24)) = kw
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = f0
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = kv
	f1 = base.B2i32(cW == kz)
	kA = kz
	f2 = bg
	goto hj
hk:
	pX = Cu
	goto hl
hm:
	pY = pX
	goto hn
ho:
	pZ = 0
	m.StepsLeft = b - 1
	Cw = Fn2940(m, cW, kx, pZ, -1)
	a = m.M
	b = m.StepsLeft
	Cx = m.G1
	if Cx == 1 {
		p2 = f1
		p3 = f0
		p4 = kA
		p5 = pZ
		goto aA
	}
	kC = Cw
	goto hp
hq:
	Cz = *(*int32)(unsafe.Add(a, _consts[9]))
	kD = f2 + 12
	kE = Cz
	goto hr
hs:
	m.StepsLeft = b - 1
	CB = Fn5061(m, 2859, kD, kC, kE)
	a = m.M
	b = m.StepsLeft
	p0 = 1
	CC = m.G1
	if CC == p0 {
		p2 = kD
		p3 = kE
		p4 = kC
		p5 = p0
		goto aA
	}
	p1 = CB
	goto ht
hu:
	m.G0 = f2 + 32
	p6 = p1
	goto az
gS:
	p8 = A + 84
	*(*int32)(unsafe.Add(a, uint32(p8))) = b2
	p9 = p8
	goto gT
bH:
	kF = A + 32
	CQ = int32(*(*uint16)(unsafe.Add(a, uint32(kF))))
	qc = CQ | 24
	*(*uint16)(unsafe.Add(a, uint32(kF))) = uint16(qc)
	f4 = kF
	f5 = b0
	f6 = qc
	Z = cS
	ar = ad
	goto p
bJ:
	f3 = *(*int32)(unsafe.Add(a, uint32(x+84)))
	qf = base.B2i32(f3 == 0)
	if f3 == 0 {
		bk = qf
		aI = kG
		bl = kH
		at = T
		aJ = f3
		au = U
		av = V
		aK = W
		aL = X
		t = kI
		goto e
	}
	qg = qf
	qh = f3
	goto bK
bL:
	qi = 0
	qj = qi
	qk = qi
	ak = Z + 8
	aH = Z + 16
	goto bM
bO:
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if f8&8192 == 0 {
		goto hv
	}
	CW = base.B2i32(uint32(int32(uint32(f8)>>15)&127) <= uint32(aa))
	if uint32(int32(uint32(f8)>>15)&127) <= uint32(aa) {
		bk = ak
		aI = aa
		bl = as
		at = cX
		aJ = Z
		au = f7
		av = ak
		aK = CW
		aL = aH
		t = ar
		goto e
	}
	qo = ak
hw:
	b5 = *(*int32)(unsafe.Add(a, uint32(qo+as)))
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if CX&32 != 0 {
		goto hx
	}
	CY = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	qp = CY
hy:
	CZ = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(C)+92)) = CZ
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if C0&32 != 0 {
		goto hz
	}
	C1 = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	qq = C1
hA:
	qr = *(*int32)(unsafe.Add(a, uint32(qq+4)))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = qr
	f9 = 0
	bh = C + 92
	ga = qr
	goto bP
hv:
	qn = *(*int32)(unsafe.Add(a, uint32(ak)))
	CU = base.B2i32(qn <= aa)
	if qn <= aa {
		bk = CU
		aI = aa
		bl = as
		at = cX
		aJ = Z
		au = f7
		av = ak
		aK = f8
		aL = aH
		t = ar
		goto e
	}
	CV = *(*int32)(unsafe.Add(a, uint32(aH)))
	qo = CV
	goto hw
hx:
	qp = b5 + 8
	goto hy
hz:
	qq = b5 + 8
	goto hA
bQ:
	gb = 0
	C3 = m.G1
	if C3 == 2 {
		goto hB
	}
	cY = bh
	qs = gb
	qt = gb
hC:
	Db = m.G1
	if Db == 2 {
		goto hD
	}
	cZ = gb
hE:
	Di = m.G1
	if Di == 0 {
		goto hF
	}
	bi = qs
	qw = gb
	c0 = qt
hG:
	Dk = m.G1
	if Dk == 0 {
		goto hH
	}
hI:
	Dm = m.G1
	qx = 0
	if base.B2i32(Dm == qx)|base.B2i32(cZ == qx) != 0 {
		goto hJ
	}
	kK = bi
hK:
	Dp = m.G1
	if Dp == 0 {
		goto hL
	}
hM:
	gc = kK
hN:
	Dq = m.G1
	if Dq != 0 {
		goto hO
	}
	c1 = c0 + 12
hP:
	Dr = m.G1
	if base.B2i32(Dr == 0)|base.B2i32(cZ == 1) != 0 {
		goto hQ
	}
	gd = gc
hR:
	Du = m.G1
	if Du == 0 {
		goto hS
	}
	ge = gd
hT:
	Dw = m.G1
	if base.B2i32(Dw == 0)|base.B2i32(cZ == 2) != 0 {
		goto hU
	}
hV:
	Dy = m.G1
	if Dy == 0 {
		goto hW
	}
	kL = ge
hX:
	Dz = m.G1
	if Dz == 0 {
		goto hY
	}
	kM = kL
hZ:
	DA = m.G1
	if base.B2i32(DA == 0)|base.B2i32(cZ == 3) != 0 {
		goto h0
	}
h1:
	DC = m.G1
	if DC == 0 {
		goto h2
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	DM = m.G1
	if DM == 1 {
		f = x
		g = f9
		h = aa
		i = as
		j = cX
		k = Z
		l = bh
		n = ak
		o = ga
		p = aH
		q = ar
		r = Y
		s = 6
		goto a
	}
	b6 = qA
	goto bR
hB:
	C4 = m.G2
	C5 = m.G2
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = C6 - 12
	C7 = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(C7)))
	C8 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	C9 = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(kJ)+8))
	cY = C8
	qs = C9
	qt = Da
	goto hC
i:
	DD = m.G2
	DE = *(*int32)(unsafe.Add(a, uint32(DD)))
	*(*int32)(unsafe.Add(a, uint32(DE))) = gh
	DF = m.G2
	DG = m.G2
	DH = *(*int32)(unsafe.Add(a, uint32(DG)))
	*(*int32)(unsafe.Add(a, uint32(DF))) = DH + 4
	DI = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(DI)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = gf
	*(*int32)(unsafe.Add(a, uint32(kN)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(kN)+8)) = c0
	DJ = m.G2
	DK = m.G2
	DL = *(*int32)(unsafe.Add(a, uint32(DK)))
	*(*int32)(unsafe.Add(a, uint32(DJ))) = DL + 12
	qA = 0
	goto aB
hD:
	Dc = m.G2
	Dd = m.G2
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	*(*int32)(unsafe.Add(a, uint32(Dc))) = De - 4
	Df = m.G2
	Dg = *(*int32)(unsafe.Add(a, uint32(Df)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)))
	cZ = Dh
	goto hE
hF:
	Dj = m.G0
	qu = Dj - 16
	m.G0 = qu
	qv = *(*int32)(unsafe.Add(a, uint32(cY)))
	bi = qv
	qw = base.B2i32(qv == 0)
	c0 = qu
	goto hG
hH:
	if qw != 0 {
		goto aC
	}
	if bi&3 != 0 {
		goto aC
	}
	Dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if Dl&31 == 5 {
		gc = bi
		goto hN
	}
aC:
	goto hI
hJ:
	m.StepsLeft = b - 1
	Dn = Fn2845(m, bi, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	Do = m.G1
	if Do == 1 {
		gf = cY
		gg = bi
		gh = 0
		goto i
	}
	kK = Dn
	goto hK
hL:
	*(*int32)(unsafe.Add(a, uint32(cY))) = kK
	goto hM
hO:
	c1 = cY
	goto hP
hQ:
	m.StepsLeft = b - 1
	Ds = Fn4059(m, gc, c1)
	a = m.M
	b = m.StepsLeft
	qy = 1
	Dt = m.G1
	if Dt == qy {
		gf = c1
		gg = gc
		gh = qy
		goto i
	}
	gd = Ds
	goto hR
hS:
	if gd != 0 {
		kL = gd
		goto hX
	}
	qz = *(*int32)(unsafe.Add(a, _consts[31]))
	Dv = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if Dv != 0 {
		kM = qz
		goto hZ
	}
	ge = qz
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn1016(m, ge, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	Dx = m.G1
	if Dx == 1 {
		gf = c1
		gg = ge
		gh = 2
		goto i
	}
	goto hV
hW:
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	m.G0 = c0 + 16
	qA = kL
	goto aB
h0:
	m.StepsLeft = b - 1
	Fn1016(m, kM, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	DB = m.G1
	if DB == 1 {
		gf = c1
		gg = kM
		gh = 3
		goto i
	}
	goto h1
h2:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	b7 = ga
	goto bT
bU:
	if b7 != 0 {
		c6 = f9
		goto bY
	}
	gi = C + 88
	goto bV
bW:
	gj = 0
	DQ = m.G1
	if DQ == 2 {
		goto h3
	}
	c2 = gi
	qB = gj
	qC = gj
h4:
	DY = m.G1
	if DY == 2 {
		goto h5
	}
	c3 = gj
h6:
	D5 = m.G1
	if D5 == 0 {
		goto h7
	}
	bj = qB
	qF = gj
	c4 = qC
h8:
	D7 = m.G1
	if D7 == 0 {
		goto h9
	}
ia:
	D9 = m.G1
	qG = 0
	if base.B2i32(D9 == qG)|base.B2i32(c3 == qG) != 0 {
		goto ib
	}
	kP = bj
ic:
	Ec = m.G1
	if Ec == 0 {
		goto id
	}
ie:
	gk = kP
ig:
	Ed = m.G1
	if Ed != 0 {
		goto ih
	}
	c5 = c4 + 12
ii:
	Ee = m.G1
	if base.B2i32(Ee == 0)|base.B2i32(c3 == 1) != 0 {
		goto ij
	}
	gl = gk
ik:
	Eh = m.G1
	if Eh == 0 {
		goto il
	}
	gm = gl
im:
	Ej = m.G1
	if base.B2i32(Ej == 0)|base.B2i32(c3 == 2) != 0 {
		goto in
	}
io:
	El = m.G1
	if El == 0 {
		goto ip
	}
	kQ = gm
iq:
	Em = m.G1
	if Em == 0 {
		goto ir
	}
	kR = kQ
is:
	En = m.G1
	if base.B2i32(En == 0)|base.B2i32(c3 == 3) != 0 {
		goto it
	}
iu:
	Ep = m.G1
	if Ep == 0 {
		goto iv
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Ez = m.G1
	if Ez == 1 {
		f = x
		g = gi
		h = aa
		i = as
		j = b6
		k = Z
		l = bh
		n = ak
		o = b7
		p = aH
		q = ar
		r = Y
		s = 7
		goto a
	}
	qK = qJ
	goto bX
h3:
	DR = m.G2
	DS = m.G2
	DT = *(*int32)(unsafe.Add(a, uint32(DS)))
	*(*int32)(unsafe.Add(a, uint32(DR))) = DT - 12
	DU = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(DU)))
	DV = *(*int32)(unsafe.Add(a, uint32(kO)))
	DW = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	DX = *(*int32)(unsafe.Add(a, uint32(kO)+8))
	c2 = DV
	qB = DW
	qC = DX
	goto h4
j:
	Eq = m.G2
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)))
	*(*int32)(unsafe.Add(a, uint32(Er))) = gq
	Es = m.G2
	Et = m.G2
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)))
	*(*int32)(unsafe.Add(a, uint32(Es))) = Eu + 4
	Ev = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = gn
	*(*int32)(unsafe.Add(a, uint32(kS)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(kS)+8)) = c4
	Ew = m.G2
	Ex = m.G2
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	*(*int32)(unsafe.Add(a, uint32(Ew))) = Ey + 12
	qJ = 0
	goto aD
h5:
	DZ = m.G2
	D0 = m.G2
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)))
	*(*int32)(unsafe.Add(a, uint32(DZ))) = D1 - 4
	D2 = m.G2
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)))
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)))
	c3 = D4
	goto h6
h7:
	D6 = m.G0
	qD = D6 - 16
	m.G0 = qD
	qE = *(*int32)(unsafe.Add(a, uint32(c2)))
	bj = qE
	qF = base.B2i32(qE == 0)
	c4 = qD
	goto h8
h9:
	if qF != 0 {
		goto aE
	}
	if bj&3 != 0 {
		goto aE
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if D8&31 == 5 {
		gk = bj
		goto ig
	}
aE:
	goto ia
ib:
	m.StepsLeft = b - 1
	Ea = Fn2845(m, bj, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	Eb = m.G1
	if Eb == 1 {
		gn = c2
		gp = bj
		gq = 0
		goto j
	}
	kP = Ea
	goto ic
id:
	*(*int32)(unsafe.Add(a, uint32(c2))) = kP
	goto ie
ih:
	c5 = c2
	goto ii
ij:
	m.StepsLeft = b - 1
	Ef = Fn4059(m, gk, c5)
	a = m.M
	b = m.StepsLeft
	qH = 1
	Eg = m.G1
	if Eg == qH {
		gn = c5
		gp = gk
		gq = qH
		goto j
	}
	gl = Ef
	goto ik
il:
	if gl != 0 {
		kQ = gl
		goto iq
	}
	qI = *(*int32)(unsafe.Add(a, _consts[31]))
	Ei = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if Ei != 0 {
		kR = qI
		goto is
	}
	gm = qI
	goto im
in:
	m.StepsLeft = b - 1
	Fn1016(m, gm, 16835833, 0)
	a = m.M
	b = m.StepsLeft
	Ek = m.G1
	if Ek == 1 {
		gn = c5
		gp = gm
		gq = 2
		goto j
	}
	goto io
ip:
	base.Wasm_trap_unreachable()
	for {
	}
ir:
	m.G0 = c4 + 16
	qJ = kQ
	goto aD
it:
	m.StepsLeft = b - 1
	Fn1016(m, kR, 16812483, 0)
	a = m.M
	b = m.StepsLeft
	Eo = m.G1
	if Eo == 1 {
		gn = c5
		gp = kR
		gq = 3
		goto j
	}
	goto iu
iv:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.StepsLeft = b - 1
	Fn1687(m, b6, c6)
	a = m.M
	b = m.StepsLeft
	EB = m.G1
	if EB == 1 {
		f = x
		g = c6
		h = aa
		i = as
		j = b6
		k = Z
		l = bh
		n = ak
		o = b7
		p = aH
		q = ar
		r = Y
		s = 8
		goto a
	}
	goto b0
b1:
	ql = c6
	aa = aa + 1
	as = as + 4
	cX = b6
	f7 = bh
	qm = b7
	goto bN
b2:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if EE&4 == 0 {
		goto aF
	}
	qL = 0
	if A == qL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A+52))) = qL
	qM = A + 32
	EF = int32(*(*uint16)(unsafe.Add(a, uint32(qM))))
	EG = EF | 4
	*(*uint16)(unsafe.Add(a, uint32(qM))) = uint16(EG)
aF:
	qN = *(*int32)(unsafe.Add(a, uint32(x+68)))
	aM = qN
	gr = base.B2i32(qN == 0)
	goto b3
b4:
	if gr != 0 {
		O = x
		iD = aM
		bE = aI
		bF = gr
		iE = at
		bG = aJ
		bH = au
		bI = av
		bJ = aK
		bK = aL
		F = Y
		goto v
	}
	EI = *(*int32)(unsafe.Add(a, uint32(x+28)))
	qO = EI + 8
	EJ = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = *(*int32)(unsafe.Add(a, uint32(aM)))
	qQ = qP & 8192
	qR = 0
	qS = base.B2i32(qQ == qR)
	if qS == qR {
		goto iw
	}
	EK = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	kT = EK
ix:
	kU = qO
	gs = base.B2i32(kT <= 0)
	kV = qS
	u = EJ
	v = kT
	B = qQ
	goto b5
iw:
	kT = int32(uint32(qP)>>15) & 127
	goto ix
b6:
	if gs != 0 {
		mV = x
		vV = aM
		mW = kU
		mX = gs
		mY = at
		mZ = kV
		m0 = au
		m1 = av
		goto dP
	}
	qT = aM + 8
	qU = 0
	aN = u
	kW = qU
	kX = qU
	qV = v
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != 0 {
		goto iz
	}
	EM = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	qW = EM
iA:
	c7 = *(*int32)(unsafe.Add(a, uint32(qW+kW)))
	qX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if qX&8192 == 0 {
		goto iB
	}
	ES = *(*int32)(unsafe.Add(a, uint32(c7+12)))
	q0 = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ES >> (uint(q0) % 32)
	q1 = c7 + 8
	ET = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(aN+4))) = ET >> (uint(q0) % 32)
	q2 = u + kX*20
	if 65536 < uint32(qX&4161536) {
		q3 = q1
		q4 = q2
		goto aG
	}
	gt = q2
	gu = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(gt+8))) = -1
	q5 = gt + 16
	*(*int32)(unsafe.Add(a, uint32(q5))) = gu
	q6 = kW + 4
	q7 = 1
	q8 = kX + q7
	kZ = qV - q7
	if kZ != 0 {
		aN = aN + 20
		kW = q6
		kX = q8
		qV = kZ
		goto iy
	}
	if A != 0 {
		goto iC
	}
	q9 = 1942
iD:
	gv = q9
	k0 = q6
	k1 = q5
	k2 = q8
	k3 = kZ
	k4 = qT
	k5 = gu
	goto b7
aG:
	EV = *(*int32)(unsafe.Add(a, uint32(q3+8)))
	gt = q4
	gu = base.B2i32(EV&-3 != 0)
	goto aH
iE:
	EU = *(*int32)(unsafe.Add(a, uint32(kY)))
	q3 = EU
	q4 = aN
	goto aG
iz:
	qW = qT
	goto iA
iB:
	kY = c7 + 16
	EN = *(*int32)(unsafe.Add(a, uint32(kY)))
	qY = 4
	EO = *(*int32)(unsafe.Add(a, uint32(EN+qY)))
	qZ = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = EO >> (uint(qZ) % 32)
	EP = *(*int32)(unsafe.Add(a, uint32(kY)))
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)))
	*(*int32)(unsafe.Add(a, uint32(aN+qY))) = EQ >> (uint(qZ) % 32)
	ER = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	if 2 < ER {
		goto iE
	}
	gt = aN
	gu = 0
	goto aH
iC:
	q9 = 1941
	goto iD
b8:
	m.StepsLeft = b - 1
	Fn6030(m, u, v, 20, gv)
	a = m.M
	b = m.StepsLeft
	EX = m.G1
	if EX == 1 {
		f = x
		g = gv
		h = k0
		i = k1
		j = k2
		k = k3
		l = k4
		n = k5
		o = u
		p = v
		q = t
		r = B
		s = 9
		goto a
	}
	goto b9
ca:
	ra = v * 20
	rb = ra
	rc = 0
	bm = u + ra
	goto cb
cd:
	rg = u + b8*20
	rh = *(*int32)(unsafe.Add(a, uint32(rg+4)))
	*(*int32)(unsafe.Add(a, uint32(C)+92)) = rh
	gw = rg
	gx = C + 92
	aO = rh
	goto ce
cf:
	m.StepsLeft = b - 1
	E1 = Fn6027(m, gx, u, v, 20, 1942)
	a = m.M
	b = m.StepsLeft
	E2 = m.G1
	if E2 == 1 {
		f = x
		g = gw
		h = gx
		i = aO
		j = b8
		k = k6
		l = c8
		n = bm
		o = u
		p = v
		q = t
		r = B
		s = 10
		goto a
	}
	c9 = E1
	goto cg
ch:
	gy = gw + 12
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(gy))) = ri
	if c9 == ri {
		da = c9
		db = c8
		goto C
	}
	b9 = c9
	rj = c8
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) < uint32(b9) {
		goto iG
	}
	rn = rj
iH:
	E4 = base.B2i32(uint32(bm) <= uint32(b9))
	if uint32(bm) <= uint32(b9) {
		da = E4
		db = rn
		goto C
	}
	gz = b9
	gA = 1
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = *(*int32)(unsafe.Add(a, uint32(gz)))
	E5 = base.B2i32(ro != aO)
	if ro != aO {
		da = gA
		db = E5
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(gz+8))) = b8
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA
	rp = gA + 1
	k7 = gz + 20
	E6 = base.B2i32(uint32(k7) < uint32(bm))
	if uint32(k7) < uint32(bm) {
		gz = k7
		gA = rp
		goto iI
	}
	da = rp
	db = E6
C:
	gB = b8 + 1
	rq = base.B2i32(v != gB)
	if v != gB {
		rd = rq
		re = da
		rf = aO
		b8 = gB
		k6 = gy
		c8 = db
		goto cc
	}
	rr = rq
	rs = da
	rt = gB
	ru = gy
	rv = db
	goto ci
iG:
	rk = b9 - 20
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = base.B2i32(rl == aO)
	if rl == aO {
		b9 = rk
		rj = rm
		goto iF
	}
	rn = rm
	goto iH
cj:
	rw = bm
	goto ck
cm:
	rz = u + aP*20
	E9 = *(*int32)(unsafe.Add(a, uint32(rz)))
	gC = rz
	gD = base.B2i32(E9 == -1)
	goto cn
co:
	if gD != 0 {
		he = gC
		dx = k8
		dy = gD
		dz = k9
		dA = la
		dB = lb
		goto r
	}
	rA = gC + 12
	Fb = *(*int32)(unsafe.Add(a, uint32(rA)))
	rB = Fb
	rC = rA
	goto cp
cr:
	if gE != 0 {
		he = al
		dx = gE
		dy = lc
		dz = ld
		dA = dc
		dB = ca
		goto r
	}
	rD = al + 4
	Fd = *(*int32)(unsafe.Add(a, uint32(rD)))
	aw = rD
	gF = Fd
	D = -1
	goto cs
ct:
	m.StepsLeft = b - 1
	Ff = Fn3067(m, gF, A, c, d)
	a = m.M
	b = m.StepsLeft
	Fg = m.G1
	if Fg == 1 {
		f = x
		g = al
		h = aw
		i = gF
		j = D
		k = dc
		l = ca
		n = aP
		o = u
		p = v
		q = t
		r = B
		s = 11
		goto a
	}
	cb = Ff
	goto cu
cv:
	if cb < 0 {
		w = D
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 58
	if c == 0 {
		w = D
		goto b
	}
	if d == 0 {
		w = D
		goto b
	}
	dd = 16890689
	if d == 0 {
		goto iJ
	}
	de = d - 1
	if (c^dd)&3 != 0 {
		goto iK
	}
	if de == 0 {
		goto iL
	}
	rE = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(rE)
	if rE == 0 {
		goto iM
	}
	le = c + 1
	gG = d - 2
	rF = 16890690
	if gG == 0 {
		bn = le
		aQ = rF
		bo = gG
		gI = base.B2i32(gG != 0)
		goto D
	}
	rG = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(rG)
	if rG == 0 {
		di = le
		dj = rF
		dk = gG
		goto k
	}
	lf = c + 2
	gH = d - 3
	rH = 16890691
	if gH == 0 {
		bn = lf
		aQ = rH
		bo = gH
		gI = base.B2i32(gH != 0)
		goto D
	}
	rI = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(rI)
	if rI == 0 {
		di = lf
		dj = rH
		dk = gH
		goto k
	}
	rJ = d - 4
	bn = c + 3
	aQ = 16890692
	bo = rJ
	gI = base.B2i32(rJ != 0)
D:
	if gI == 0 {
		gN = bn
		gO = aQ
		goto E
	}
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if Fi == 0 {
		df = bn
		dg = aQ
		dh = bo
		goto F
	}
	if uint32(bo) < 4 {
		df = bn
		dg = aQ
		dh = bo
		goto F
	}
	gJ = bn
	gK = aQ
	lg = bo
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = *(*int32)(unsafe.Add(a, uint32(gK)))
	rK = -2139062144
	if (16843008-lh|lh)&rK != rK {
		di = gJ
		dj = gK
		dk = lg
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = lh
	li = 4
	rL = gJ + li
	rM = gK + li
	lj = lg - li
	if 3 < uint32(lj) {
		gJ = rL
		gK = rM
		lg = lj
		goto iN
	}
	df = rL
	dg = rM
	dh = lj
F:
	if dh == 0 {
		gN = df
		gO = dg
		goto E
	}
	di = df
	dj = dg
	dk = dh
k:
	gL = di
	gM = dj
	rN = dk
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	*(*uint8)(unsafe.Add(a, uint32(gL))) = uint8(rO)
	if rO == 0 {
		gN = gL
		gO = gM
		goto E
	}
	lk = 1
	rP = gL + lk
	rQ = gM + lk
	rR = rN - lk
	if rR != 0 {
		gL = rP
		gM = rQ
		rN = rR
		goto iO
	}
	gN = rP
	gO = rQ
E:
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(Fj)
	rS = gO
iP:
	m.StepsLeft = b - 1
	Fk = Fn6046(m, rS)
	a = m.M
	b = m.StepsLeft
	w = D
	goto b
iJ:
	rS = dd
	goto iP
iK:
	df = c
	dg = dd
	dh = de
	goto F
iL:
	bn = c
	aQ = dd
	bo = de
	gI = base.B2i32(de != 0)
	goto D
iM:
	di = c
	dj = dd
	dk = de
	goto k
cw:
	if cb != 0 {
		g4 = cb
		bq = dc
		br = ca
		goto q
	}
	Fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	aR = Fm
	goto cx
cy:
	rT = 1
	m.StepsLeft = b - 1
	Fo = Fn5888(m, aR, rT, 0)
	a = m.M
	b = m.StepsLeft
	Fp = m.G1
	if Fp == rT {
		f = x
		g = al
		h = aw
		i = cb
		j = D
		k = aR
		l = ca
		n = aP
		o = u
		p = v
		q = t
		r = B
		s = 12
		goto a
	}
	cc = Fo
	goto cz
cA:
	if cc == -1 {
		goto iQ
	}
	lt = cc & 1
	if lt != 0 {
		g4 = cc
		bq = aR
		br = lt
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = cc | 1
	gV = C + 80
	gW = lt
	goto cB
iQ:
	if c == 0 {
		w = D
		goto b
	}
	if d == 0 {
		w = D
		goto b
	}
	dl = 16907815
	if d == 0 {
		goto iR
	}
	dm = d - 1
	if (c^dl)&3 != 0 {
		goto iS
	}
	if dm == 0 {
		goto iT
	}
	rU = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(rU)
	if rU == 0 {
		goto iU
	}
	rV = d - 2
	dn = c + 1
	cd = 16907816
	do = rV
	rW = base.B2i32(rV != 0)
iV:
	if rW == 0 {
		gT = dn
		gU = cd
		goto G
	}
	Fr = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if Fr == 0 {
		dp = dn
		dq = cd
		dr = do
		goto H
	}
	if uint32(do) < 4 {
		dp = dn
		dq = cd
		dr = do
		goto H
	}
	gP = dn
	gQ = cd
	ll = do
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = *(*int32)(unsafe.Add(a, uint32(gQ)))
	rX = -2139062144
	if (16843008-lm|lm)&rX != rX {
		lp = gP
		lq = gQ
		lr = ll
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = lm
	ln = 4
	rY = gP + ln
	rZ = gQ + ln
	lo = ll - ln
	if 3 < uint32(lo) {
		gP = rY
		gQ = rZ
		ll = lo
		goto iW
	}
	dp = rY
	dq = rZ
	dr = lo
H:
	if dr == 0 {
		gT = dp
		gU = dq
		goto G
	}
	lp = dp
	lq = dq
	lr = dr
aI:
	gR = lp
	gS = lq
	r0 = lr
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(r1)
	if r1 == 0 {
		gT = gR
		gU = gS
		goto G
	}
	ls = 1
	r2 = gR + ls
	r3 = gS + ls
	r4 = r0 - ls
	if r4 != 0 {
		gR = r2
		gS = r3
		r0 = r4
		goto iX
	}
	gT = r2
	gU = r3
G:
	Fs = 0
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(Fs)
	r5 = gU
iY:
	m.StepsLeft = b - 1
	Ft = Fn6046(m, r5)
	a = m.M
	b = m.StepsLeft
	w = D
	goto b
iR:
	r5 = dl
	goto iY
iS:
	dp = c
	dq = dl
	dr = dm
	goto H
iT:
	dn = c
	cd = dl
	do = dm
	rW = base.B2i32(dm != 0)
	goto iV
iU:
	lp = c
	lq = dl
	lr = dm
	goto aI
cC:
	m.StepsLeft = b - 1
	Fv = Fn5888(m, aR, 2, gV)
	a = m.M
	b = m.StepsLeft
	Fw = m.G1
	if Fw == 1 {
		f = x
		g = al
		h = aw
		i = gV
		j = D
		k = aR
		l = gW
		n = aP
		o = u
		p = v
		q = t
		r = B
		s = 13
		goto a
	}
	gX = Fv
	goto cD
cE:
	Fy = base.B2i32(gX != -1)
	if gX != -1 {
		g4 = Fy
		bq = aR
		br = gW
		goto q
	}
	if c == 0 {
		w = D
		goto b
	}
	if d == 0 {
		w = D
		goto b
	}
	bp = 16907800
	if d == 0 {
		goto iZ
	}
	ce = d - 1
	if (c^bp)&3 != 0 {
		goto i0
	}
	if base.B2i32(ce != 0) == 0 {
		g2 = c
		g3 = bp
		goto I
	}
	Fz = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if Fz == 0 {
		ds = c
		dt = bp
		du = ce
		goto J
	}
	if uint32(ce) < 4 {
		ds = c
		dt = bp
		du = ce
		goto J
	}
	gY = c
	gZ = bp
	lu = ce
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int32)(unsafe.Add(a, uint32(gZ)))
	r6 = -2139062144
	if (16843008-lv|lv)&r6 != r6 {
		r9 = gY
		sa = gZ
		sb = lu
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = lv
	lw = 4
	r7 = gY + lw
	r8 = gZ + lw
	lx = lu - lw
	if 3 < uint32(lx) {
		gY = r7
		gZ = r8
		lu = lx
		goto i1
	}
	ds = r7
	dt = r8
	du = lx
J:
	if du == 0 {
		g2 = ds
		g3 = dt
		goto I
	}
	r9 = ds
	sa = dt
	sb = du
i2:
	g0 = r9
	g1 = sa
	sc = sb
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(sd)
	if sd == 0 {
		g2 = g0
		g3 = g1
		goto I
	}
	ly = 1
	se = g0 + ly
	sf = g1 + ly
	sg = sc - ly
	if sg != 0 {
		g0 = se
		g1 = sf
		sc = sg
		goto i3
	}
	g2 = se
	g3 = sf
I:
	FA = 0
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(FA)
	sh = g3
i4:
	m.StepsLeft = b - 1
	FB = Fn6046(m, sh)
	a = m.M
	b = m.StepsLeft
	w = D
	goto b
iZ:
	sh = bp
	goto i4
i0:
	ds = c
	dt = bp
	du = ce
	goto J
cF:
	FD = *(*int32)(unsafe.Add(a, uint32(aw)))
	g5 = FD
	goto cG
cH:
	g6 = 0
	FF = m.G1
	if FF == 2 {
		goto i5
	}
	ax = g5
	si = g6
	lz = g6
	sj = g6
i6:
	FO = m.G1
	if FO == 2 {
		goto i7
	}
	lA = g6
i8:
	FV = m.G1
	if FV == 0 {
		goto i9
	}
	g8 = si
	dv = sj
ja:
	FX = m.G1
	if FX == 0 {
		goto jb
	}
	lB = g8
	dw = lz
jc:
	FY = m.G1
	sm = 0
	if base.B2i32(FY == sm)|base.B2i32(lA == sm) != 0 {
		goto jd
	}
	ha = lB
je:
	F1 = m.G1
	if F1 == 0 {
		goto jf
	}
	sq = ha
	sr = dw
jg:
	lC = sq
	lD = sr
aJ:
	F4 = m.G1
	if F4 == 0 {
		goto jh
	}
	ss = lC
	st = lD
ji:
	F5 = m.G1
	if F5 == 0 {
		goto jj
	}
jk:
	F6 = m.G1
	if base.B2i32(F6 == 0)|base.B2i32(lA == 1) != 0 {
		goto jl
	}
jm:
	F8 = m.G1
	if F8 == 0 {
		goto jn
	}
aK:
	Gi = m.G1
	if Gi == 1 {
		f = x
		g = al
		h = aw
		i = g5
		j = D
		k = bq
		l = br
		n = aP
		o = u
		p = v
		q = t
		r = B
		s = 14
		goto a
	}
	goto cI
i5:
	FG = m.G2
	FH = m.G2
	FI = *(*int32)(unsafe.Add(a, uint32(FH)))
	*(*int32)(unsafe.Add(a, uint32(FG))) = FI - 16
	FJ = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FK = *(*int32)(unsafe.Add(a, uint32(g7)))
	FL = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	FM = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	FN = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	ax = FK
	si = FN
	lz = FL
	sj = FM
	goto i6
aL:
	F9 = m.G2
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)))
	*(*int32)(unsafe.Add(a, uint32(Ga))) = sx
	Gb = m.G2
	Gc = m.G2
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)))
	*(*int32)(unsafe.Add(a, uint32(Gb))) = Gd + 4
	Ge = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(Ge)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = ax
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = sv
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = sw
	*(*int32)(unsafe.Add(a, uint32(hb)+12)) = dv
	Gf = m.G2
	Gg = m.G2
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)))
	*(*int32)(unsafe.Add(a, uint32(Gf))) = Gh + 16
	goto aK
i7:
	FP = m.G2
	FQ = m.G2
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	*(*int32)(unsafe.Add(a, uint32(FP))) = FR - 4
	FS = m.G2
	FT = *(*int32)(unsafe.Add(a, uint32(FS)))
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	lA = FU
	goto i8
i9:
	FW = m.G0
	sk = FW - 16
	m.G0 = sk
	g8 = base.B2i32(ax < 0)
	dv = sk
	goto ja
jb:
	if g8 != 0 {
		lC = g8
		lD = lz
		goto aJ
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[38]))
	sl = base.B2i32(uint32(ax) <= uint32(g9))
	if uint32(ax) <= uint32(g9) {
		lC = sl
		lD = g9
		goto aJ
	}
	lB = sl
	dw = g9
	goto jc
jd:
	sn = 0
	m.StepsLeft = b - 1
	FZ = Fn5888(m, ax, 3, sn)
	a = m.M
	b = m.StepsLeft
	F0 = m.G1
	if F0 == 1 {
		sv = lB
		sw = dw
		sx = sn
		goto aL
	}
	ha = FZ
	goto je
jf:
	if ha == -1 {
		goto jo
	}
jp:
	so = dw
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F3 = 17841772
	cf = *(*int32)(unsafe.Add(a, _consts[38]))
	if so == cf {
		goto jr
	}
	sp = cf
js:
	*(*int32)(unsafe.Add(a, _consts[38])) = sp
	if uint32(cf) < uint32(ax) {
		so = cf
		goto jq
	}
	sq = cf
	sr = cf
	goto jg
jo:
	F2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if F2 == 8 {
		ss = ha
		st = dw
		goto ji
	}
	goto jp
jr:
	sp = ax
	goto js
jh:
	m.G0 = dv + 16
	goto aK
jj:
	*(*int32)(unsafe.Add(a, uint32(dv))) = ax
	goto jk
jl:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, dv)
	a = m.M
	b = m.StepsLeft
	su = 1
	F7 = m.G1
	if F7 == su {
		sv = ss
		sw = st
		sx = su
		goto aL
	}
	goto jm
jn:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	lE = -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lE
	hc = *(*int32)(unsafe.Add(a, uint32(al+8)))
	Gk = base.B2i32(hc == lE)
	if hc == lE {
		he = hc
		dx = aw
		dy = Gk
		dz = D
		dA = bq
		dB = br
		goto r
	}
	hd = u + hc*20
	sy = hd + 12
	Gl = *(*int32)(unsafe.Add(a, uint32(sy)))
	lF = Gl - 1
	*(*int32)(unsafe.Add(a, uint32(sy))) = lF
	sz = *(*int32)(unsafe.Add(a, uint32(hd)))
	sA = base.B2i32(sz != -1)
	if sz != -1 {
		al = hd
		gE = lF
		lc = sA
		ld = D
		dc = bq
		ca = br
		goto cq
	}
	sB = hd
	sC = lF
	sD = sA
	goto cK
cL:
	hf = aP + 1
	sE = base.B2i32(v != hf)
	if v != hf {
		rx = sE
		k8 = dx
		ry = dy
		k9 = dz
		la = dA
		lb = dB
		aP = hf
		goto cl
	}
	sF = sE
	sG = hf
	goto cM
cN:
	lG = 0
	sH = base.B2i32(c != lG)
	sI = sH
	sJ = lG
	z = -1
	y = sH & base.B2i32(d != lG)
	goto cO
cQ:
	sN = u + J*20
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	ay = sN
	ae = sO
	hg = base.B2i32(sO == -1)
	goto cR
cS:
	if hg != 0 {
		aY = E
		it = ay
		aZ = ae
		cu = dC
		a0 = hg
		goto u
	}
	Gq = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	dD = base.B2i32(Gq != ae)
	goto cT
cU:
	sP = Gr
	goto cV
cW:
	Gs = m.G1
	if base.B2i32(Gs == 0)|base.B2i32(e == 15) != 0 {
		goto jt
	}
	aS = dC
ju:
	Gv = m.G1
	if Gv != 0 {
		goto jv
	}
	hh = base.B2i32(aS != -1)
jw:
	Gw = m.G1
	if Gw == 0 {
		goto jx
	}
	dE = hh
jy:
	Gy = m.G1
	if base.B2i32(Gy == 0)|base.B2i32(e == 16) != 0 {
		goto jz
	}
	hi = ae
jA:
	GB = m.G1
	if GB != 0 {
		goto jB
	}
	sR = base.B2i32(hi != -1)
	if hi != -1 {
		dP = ay
		hs = sR
		ht = dE
		goto aM
	}
	if y == 0 {
		goto jC
	}
	sS = sR
	sT = 16907800
jD:
	sU = sS
	sV = dE
	N = sT
jE:
	GC = m.G1
	if GC == 0 {
		goto jF
	}
	dP = N
	hs = sU
	ht = sV
aM:
	GG = m.G1
	if GG == 0 {
		goto jG
	}
	ah = dP
	dQ = hs
	cj = aS
	tl = ht
	goto cX
jt:
	sQ = 1
	m.StepsLeft = b - 1
	Gt = Fn5888(m, ae, sQ, 0)
	a = m.M
	b = m.StepsLeft
	Gu = m.G1
	if Gu == sQ {
		f = E
		g = ay
		h = ae
		i = J
		j = dC
		k = z
		l = dD
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 15
		goto a
	}
	aS = Gt
	goto ju
jv:
	hh = dD
	goto jw
jx:
	if hh == 0 {
		goto jH
	}
	Gx = base.B2i32(aS&1 == 0)
	if aS&1 == 0 {
		dP = ay
		hs = ae
		ht = Gx
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = aS & -2
	dE = C + 48
	goto jy
jH:
	if y != 0 {
		sU = ae
		sV = hh
		N = 16907815
		goto jE
	}
	w = -1
	goto b
jz:
	m.StepsLeft = b - 1
	Gz = Fn5888(m, ae, 2, dE)
	a = m.M
	b = m.StepsLeft
	GA = m.G1
	if GA == 1 {
		f = E
		g = ay
		h = ae
		i = J
		j = aS
		k = z
		l = dE
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 16
		goto a
	}
	hi = Gz
	goto jA
jB:
	sS = hi
	sT = ay
	goto jD
jC:
	w = -1
	goto b
jF:
	if d == 0 {
		goto jI
	}
	dF = d - 1
	if (c^N)&3 != 0 {
		goto jJ
	}
	sW = 0
	if N&3 == sW {
		goto aN
	}
	if dF == 0 {
		goto aN
	}
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(sX)
	if sX == 0 {
		goto jK
	}
	sY = 1
	hj = c + sY
	dG = d - 2
	sZ = 0
	s0 = base.B2i32(dG != sZ)
	dH = N + sY
	if dH&3 == sZ {
		af = hj
		ab = dH
		ag = dG
		aT = s0
		goto c
	}
	if dG == 0 {
		af = hj
		ab = dH
		ag = dG
		aT = s0
		goto c
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(s1)
	if s1 == 0 {
		cg = hj
		ch = dH
		ci = dG
		goto f
	}
	s2 = 2
	hk = c + s2
	s3 = 3
	dI = d - s3
	s4 = 0
	s5 = base.B2i32(dI != s4)
	dJ = N + s2
	if dJ&s3 == s4 {
		af = hk
		ab = dJ
		ag = dI
		aT = s5
		goto c
	}
	if dI == 0 {
		af = hk
		ab = dJ
		ag = dI
		aT = s5
		goto c
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(s6)
	if s6 == 0 {
		cg = hk
		ch = dJ
		ci = dI
		goto f
	}
	lH = 3
	hl = c + lH
	dK = d - 4
	s7 = 0
	s8 = base.B2i32(dK != s7)
	dL = N + lH
	if dL&lH == s7 {
		af = hl
		ab = dL
		ag = dK
		aT = s8
		goto c
	}
	if dK == 0 {
		af = hl
		ab = dL
		ag = dK
		aT = s8
		goto c
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	*(*uint8)(unsafe.Add(a, uint32(hl))) = uint8(s9)
	if s9 == 0 {
		cg = hl
		ch = dL
		ci = dK
		goto f
	}
	ta = 4
	tb = d - 5
	af = c + ta
	ab = N + ta
	ag = tb
	aT = base.B2i32(tb != 0)
c:
	if aT == 0 {
		hq = af
		hr = ab
		goto K
	}
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if GD == 0 {
		dM = af
		dN = ab
		dO = ag
		goto L
	}
	if uint32(ag) < 4 {
		dM = af
		dN = ab
		dO = ag
		goto L
	}
	hm = af
	hn = ab
	lI = ag
jL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(hn)))
	tc = -2139062144
	if (16843008-lJ|lJ)&tc != tc {
		cg = hm
		ch = hn
		ci = lI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = lJ
	lK = 4
	td = hm + lK
	te = hn + lK
	lL = lI - lK
	if 3 < uint32(lL) {
		hm = td
		hn = te
		lI = lL
		goto jL
	}
	dM = td
	dN = te
	dO = lL
L:
	if dO == 0 {
		hq = dM
		hr = dN
		goto K
	}
	cg = dM
	ch = dN
	ci = dO
f:
	ho = cg
	hp = ch
	tf = ci
jM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(tg)
	if tg == 0 {
		hq = ho
		hr = hp
		goto K
	}
	lM = 1
	th = ho + lM
	ti = hp + lM
	tj = tf - lM
	if tj != 0 {
		ho = th
		hp = ti
		tf = tj
		goto jM
	}
	hq = th
	hr = ti
K:
	GE = 0
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(GE)
	tk = hr
jN:
	m.StepsLeft = b - 1
	GF = Fn6046(m, tk)
	a = m.M
	b = m.StepsLeft
	w = -1
	goto b
jI:
	tk = N
	goto jN
jJ:
	dM = c
	dN = N
	dO = dF
	goto L
aN:
	af = c
	ab = N
	ag = dF
	aT = base.B2i32(dF != sW)
	goto c
jK:
	cg = c
	ch = N
	ci = dF
	goto f
jG:
	*(*int32)(unsafe.Add(a, uint32(dP))) = -1
	aY = E
	it = dP
	aZ = hs
	cu = aS
	a0 = ht
	goto u
cY:
	dR = tl
	goto cZ
c0:
	if dR != 0 {
		uu = E
		uv = dQ
		uw = cj
		ux = dR
		goto dw
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 58
	tm = -1
	if y == 0 {
		w = tm
		goto b
	}
	dS = 16813197
	if d == 0 {
		goto jO
	}
	dT = d - 1
	if (c^dS)&3 != 0 {
		goto jP
	}
	if dT == 0 {
		goto jQ
	}
	tn = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(tn)
	if tn == 0 {
		goto jR
	}
	lN = c + 1
	hu = d - 2
	to = 16813198
	if hu == 0 {
		bs = lN
		aU = to
		bt = hu
		hw = base.B2i32(hu != 0)
		goto M
	}
	tp = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(tp)
	if tp == 0 {
		dX = lN
		dY = to
		dZ = hu
		goto l
	}
	lO = c + 2
	hv = d - 3
	tq = 16813199
	if hv == 0 {
		bs = lO
		aU = tq
		bt = hv
		hw = base.B2i32(hv != 0)
		goto M
	}
	tr = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(tr)
	if tr == 0 {
		dX = lO
		dY = tq
		dZ = hv
		goto l
	}
	ts = d - 4
	bs = c + 3
	aU = 16813200
	bt = ts
	hw = base.B2i32(ts != 0)
M:
	if hw == 0 {
		hB = bs
		hC = aU
		goto N
	}
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if GJ == 0 {
		dU = bs
		dV = aU
		dW = bt
		goto O
	}
	if uint32(bt) < 4 {
		dU = bs
		dV = aU
		dW = bt
		goto O
	}
	hx = bs
	hy = aU
	lP = bt
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(hy)))
	tt = -2139062144
	if (16843008-lQ|lQ)&tt != tt {
		dX = hx
		dY = hy
		dZ = lP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = lQ
	lR = 4
	tu = hx + lR
	tv = hy + lR
	lS = lP - lR
	if 3 < uint32(lS) {
		hx = tu
		hy = tv
		lP = lS
		goto jS
	}
	dU = tu
	dV = tv
	dW = lS
O:
	if dW == 0 {
		hB = dU
		hC = dV
		goto N
	}
	dX = dU
	dY = dV
	dZ = dW
l:
	hz = dX
	hA = dY
	tw = dZ
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(tx)
	if tx == 0 {
		hB = hz
		hC = hA
		goto N
	}
	lT = 1
	ty = hz + lT
	tz = hA + lT
	tA = tw - lT
	if tA != 0 {
		hz = ty
		hA = tz
		tw = tA
		goto jT
	}
	hB = ty
	hC = tz
N:
	GK = 0
	*(*uint8)(unsafe.Add(a, uint32(hB))) = uint8(GK)
	tB = hC
jU:
	m.StepsLeft = b - 1
	GL = Fn6046(m, tB)
	a = m.M
	b = m.StepsLeft
	w = tm
	goto b
jO:
	tB = dS
	goto jU
jP:
	dU = c
	dV = dS
	dW = dT
	goto O
jQ:
	bs = c
	aU = dS
	bt = dT
	hw = base.B2i32(dT != 0)
	goto M
jR:
	dX = c
	dY = dS
	dZ = dT
	goto l
c1:
	tC = 1
	m.StepsLeft = b - 1
	GN = Fn5888(m, dQ, tC, 0)
	a = m.M
	b = m.StepsLeft
	GO = m.G1
	if GO == tC {
		f = E
		g = ah
		h = dQ
		i = J
		j = cj
		k = z
		l = dR
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 17
		goto a
	}
	hD = GN
	goto c2
c3:
	bu = dR
	goto c4
c5:
	if bu != 0 {
		hJ = hD
		cn = cj
		goto da
	}
	GR = base.B2i32(y == 0)
	if y == 0 {
		l9 = GR
		hK = cj
		goto dg
	}
	ck = 16907815
	if d == 0 {
		goto jV
	}
	d0 = d - 1
	if (c^ck)&3 != 0 {
		goto jW
	}
	if d0 == 0 {
		goto jX
	}
	tD = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(tD)
	if tD == 0 {
		goto jY
	}
	tE = d - 2
	d1 = c + 1
	cl = 16907816
	d2 = tE
	tF = base.B2i32(tE != 0)
jZ:
	if tF == 0 {
		d6 = d1
		hI = cl
		goto P
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if GS == 0 {
		d3 = d1
		d4 = cl
		d5 = d2
		goto Q
	}
	if uint32(d2) < 4 {
		d3 = d1
		d4 = cl
		d5 = d2
		goto Q
	}
	hE = d1
	hF = cl
	lU = d2
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(hF)))
	tG = -2139062144
	if (16843008-lV|lV)&tG != tG {
		lY = hE
		lZ = hF
		l4 = lU
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = lV
	lW = 4
	tH = hE + lW
	tI = hF + lW
	lX = lU - lW
	if 3 < uint32(lX) {
		hE = tH
		hF = tI
		lU = lX
		goto j0
	}
	d3 = tH
	d4 = tI
	d5 = lX
Q:
	if d5 == 0 {
		d6 = d3
		hI = d4
		goto P
	}
	lY = d3
	lZ = d4
	l4 = d5
aO:
	hG = lY
	hH = lZ
	tJ = l4
j1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(tK)
	if tK == 0 {
		d6 = hG
		hI = hH
		goto P
	}
	l5 = 1
	tL = hG + l5
	tM = hH + l5
	tN = tJ - l5
	if tN != 0 {
		hG = tL
		hH = tM
		tJ = tN
		goto j1
	}
	d6 = tL
	hI = tM
P:
	GT = 0
	*(*uint8)(unsafe.Add(a, uint32(d6))) = uint8(GT)
	tO = d6
	tP = hI
j2:
	m.StepsLeft = b - 1
	GU = Fn6046(m, tP)
	a = m.M
	b = m.StepsLeft
	l6 = GU + (tO - c)
	d7 = ck
	goto c6
jV:
	tO = c
	tP = ck
	goto j2
jW:
	d3 = c
	d4 = ck
	d5 = d0
	goto Q
jX:
	d1 = c
	cl = ck
	d2 = d0
	tF = base.B2i32(d0 != 0)
	goto jZ
jY:
	lY = c
	lZ = ck
	l4 = d0
	goto aO
c7:
	tQ = 1
	m.StepsLeft = b - 1
	GW = Fn5888(m, z, tQ, 0)
	a = m.M
	b = m.StepsLeft
	GX = m.G1
	if GX == tQ {
		f = E
		g = ah
		h = l6
		i = J
		j = d7
		k = z
		l = bu
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 18
		goto a
	}
	cm = GW
	goto c8
c9:
	tR = base.B2i32(cm != -1)
	if cm != -1 {
		co = cm
		bw = d7
		ma = tR
		goto ak
	}
	md = E
	me = cm
	K = d7
	mf = tR
	goto al
db:
	tS = base.B2i32(hJ&1 == 0)
	if hJ&1 == 0 {
		bz = E
		ex = tS
		bA = cn
		bB = bu
		goto t
	}
	l7 = tS
	goto dc
dd:
	tT = 1
	m.StepsLeft = b - 1
	G4 = Fn5888(m, z, tT, 0)
	a = m.M
	b = m.StepsLeft
	G5 = m.G1
	if G5 == tT {
		f = E
		g = ah
		h = l7
		i = J
		j = cn
		k = z
		l = bu
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 19
		goto a
	}
	bv = G4
	goto de
df:
	l8 = base.B2i32(bv != -1)
	if bv != -1 {
		co = bv
		bw = cn
		ma = l8
		goto ak
	}
	tU = base.B2i32(y == 0)
	if y == 0 {
		el = tU
		em = bv
		en = cn
		eo = l8
		goto s
	}
	md = tU
	me = bv
	K = 16907815
	mf = l8
	goto al
dh:
	tV = 1
	m.StepsLeft = b - 1
	G8 = Fn5888(m, z, tV, 0)
	a = m.M
	b = m.StepsLeft
	G9 = m.G1
	if G9 == tV {
		f = E
		g = ah
		h = l9
		i = J
		j = hK
		k = z
		l = bu
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 20
		goto a
	}
	d8 = G8
	goto di
dj:
	tW = base.B2i32(d8 == -1)
	if d8 == -1 {
		el = E
		em = d8
		en = hK
		eo = tW
		goto s
	}
	tX = tW
	goto dk
dl:
	mb = co & 1
	if mb != 0 {
		bz = E
		ex = co
		bA = bw
		bB = mb
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = co | 1
	hL = C - -64
	d9 = mb
	goto dm
dn:
	m.StepsLeft = b - 1
	Hd = Fn5888(m, z, 2, hL)
	a = m.M
	b = m.StepsLeft
	He = m.G1
	if He == 1 {
		f = E
		g = ah
		h = hL
		i = J
		j = bw
		k = z
		l = d9
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 21
		goto a
	}
	hM = Hd
	goto do
dp:
	mc = base.B2i32(hM != -1)
	if hM != -1 {
		bz = E
		ex = mc
		bA = bw
		bB = d9
		goto t
	}
	tY = base.B2i32(y == 0)
	if y == 0 {
		el = tY
		em = mc
		en = bw
		eo = d9
		goto s
	}
	tZ = tY
	t0 = mc
	t1 = 16907800
	goto dq
dr:
	if d == 0 {
		goto j3
	}
	ea = d - 1
	if (c^K)&3 != 0 {
		goto j4
	}
	t2 = 0
	if K&3 == t2 {
		goto aP
	}
	if ea == 0 {
		goto aP
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t3)
	if t3 == 0 {
		goto j5
	}
	t4 = 1
	hN = c + t4
	eb = d - 2
	t5 = 0
	t6 = base.B2i32(eb != t5)
	ec = K + t4
	if ec&3 == t5 {
		ai = hN
		ac = ec
		aj = eb
		aV = t6
		goto d
	}
	if eb == 0 {
		ai = hN
		ac = ec
		aj = eb
		aV = t6
		goto d
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(t7)
	if t7 == 0 {
		cp = hN
		cq = ec
		cr = eb
		goto g
	}
	t8 = 2
	hO = c + t8
	t9 = 3
	ed = d - t9
	ua = 0
	ub = base.B2i32(ed != ua)
	ee = K + t8
	if ee&t9 == ua {
		ai = hO
		ac = ee
		aj = ed
		aV = ub
		goto d
	}
	if ed == 0 {
		ai = hO
		ac = ee
		aj = ed
		aV = ub
		goto d
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	*(*uint8)(unsafe.Add(a, uint32(hO))) = uint8(uc)
	if uc == 0 {
		cp = hO
		cq = ee
		cr = ed
		goto g
	}
	mg = 3
	hP = c + mg
	ef = d - 4
	ud = 0
	ue = base.B2i32(ef != ud)
	eg = K + mg
	if eg&mg == ud {
		ai = hP
		ac = eg
		aj = ef
		aV = ue
		goto d
	}
	if ef == 0 {
		ai = hP
		ac = eg
		aj = ef
		aV = ue
		goto d
	}
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(uf)
	if uf == 0 {
		cp = hP
		cq = eg
		cr = ef
		goto g
	}
	ug = 4
	uh = d - 5
	ai = c + ug
	ac = K + ug
	aj = uh
	aV = base.B2i32(uh != 0)
d:
	if aV == 0 {
		ek = ai
		hU = ac
		goto R
	}
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if Hh == 0 {
		eh = ai
		ei = ac
		ej = aj
		goto S
	}
	if uint32(aj) < 4 {
		eh = ai
		ei = ac
		ej = aj
		goto S
	}
	hQ = ai
	hR = ac
	mh = aj
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(hR)))
	ui = -2139062144
	if (16843008-mi|mi)&ui != ui {
		cp = hQ
		cq = hR
		cr = mh
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = mi
	mj = 4
	uj = hQ + mj
	uk = hR + mj
	mk = mh - mj
	if 3 < uint32(mk) {
		hQ = uj
		hR = uk
		mh = mk
		goto j6
	}
	eh = uj
	ei = uk
	ej = mk
S:
	if ej == 0 {
		ek = eh
		hU = ei
		goto R
	}
	cp = eh
	cq = ei
	cr = ej
g:
	hS = cp
	hT = cq
	ul = cr
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(um)
	if um == 0 {
		ek = hS
		hU = hT
		goto R
	}
	ml = 1
	un = hS + ml
	uo = hT + ml
	up = ul - ml
	if up != 0 {
		hS = un
		hT = uo
		ul = up
		goto j7
	}
	ek = un
	hU = uo
R:
	Hi = 0
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(Hi)
	uq = ek
	ur = hU
j8:
	m.StepsLeft = b - 1
	Hj = Fn6046(m, ur)
	a = m.M
	b = m.StepsLeft
	us = Hj + (uq - c)
	goto ds
j3:
	uq = c
	ur = K
	goto j8
j4:
	eh = c
	ei = K
	ej = ea
	goto S
aP:
	ai = c
	ac = K
	aj = ea
	aV = base.B2i32(ea != t2)
	goto d
j5:
	cp = c
	cq = K
	cr = ea
	goto g
dt:
	m.StepsLeft = b - 1
	Hl = Fn5905(m, z)
	a = m.M
	b = m.StepsLeft
	Hm = m.G1
	if Hm == 1 {
		f = el
		g = ah
		h = em
		i = J
		j = en
		k = z
		l = eo
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 22
		goto a
	}
	ut = Hl
	goto du
dv:
	w = -1
	goto b
dx:
	*(*int32)(unsafe.Add(a, _consts[32])) = 58
	uy = -1
	if y == 0 {
		w = uy
		goto b
	}
	ep = 16890689
	if d == 0 {
		goto j9
	}
	eq = d - 1
	if (c^ep)&3 != 0 {
		goto ka
	}
	if eq == 0 {
		goto kb
	}
	uz = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(uz)
	if uz == 0 {
		goto kc
	}
	mm = c + 1
	hV = d - 2
	uA = 16890690
	if hV == 0 {
		bx = mm
		aW = uA
		by = hV
		hX = base.B2i32(hV != 0)
		goto T
	}
	uB = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(mm))) = uint8(uB)
	if uB == 0 {
		eu = mm
		ev = uA
		ew = hV
		goto m
	}
	mn = c + 2
	hW = d - 3
	uC = 16890691
	if hW == 0 {
		bx = mn
		aW = uC
		by = hW
		hX = base.B2i32(hW != 0)
		goto T
	}
	uD = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(mn))) = uint8(uD)
	if uD == 0 {
		eu = mn
		ev = uC
		ew = hW
		goto m
	}
	uE = d - 4
	bx = c + 3
	aW = 16890692
	by = uE
	hX = base.B2i32(uE != 0)
T:
	if hX == 0 {
		h2 = bx
		h3 = aW
		goto U
	}
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if Hp == 0 {
		er = bx
		es = aW
		et = by
		goto V
	}
	if uint32(by) < 4 {
		er = bx
		es = aW
		et = by
		goto V
	}
	hY = bx
	hZ = aW
	mo = by
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = *(*int32)(unsafe.Add(a, uint32(hZ)))
	uF = -2139062144
	if (16843008-mp|mp)&uF != uF {
		eu = hY
		ev = hZ
		ew = mo
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = mp
	mq = 4
	uG = hY + mq
	uH = hZ + mq
	mr = mo - mq
	if 3 < uint32(mr) {
		hY = uG
		hZ = uH
		mo = mr
		goto kd
	}
	er = uG
	es = uH
	et = mr
V:
	if et == 0 {
		h2 = er
		h3 = es
		goto U
	}
	eu = er
	ev = es
	ew = et
m:
	h0 = eu
	h1 = ev
	uI = ew
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(uJ)
	if uJ == 0 {
		h2 = h0
		h3 = h1
		goto U
	}
	ms = 1
	uK = h0 + ms
	uL = h1 + ms
	uM = uI - ms
	if uM != 0 {
		h0 = uK
		h1 = uL
		uI = uM
		goto ke
	}
	h2 = uK
	h3 = uL
U:
	Hq = 0
	*(*uint8)(unsafe.Add(a, uint32(h2))) = uint8(Hq)
	uN = h3
kf:
	m.StepsLeft = b - 1
	Hr = Fn6046(m, uN)
	a = m.M
	b = m.StepsLeft
	w = uy
	goto b
j9:
	uN = ep
	goto kf
ka:
	er = c
	es = ep
	et = eq
	goto V
kb:
	bx = c
	aW = ep
	by = eq
	hX = base.B2i32(eq != 0)
	goto T
kc:
	eu = c
	ev = ep
	ew = eq
	goto m
dy:
	h4 = 0
	Ht = m.G1
	if Ht == 2 {
		goto kg
	}
	az = z
	uO = h4
	mt = h4
	uP = h4
kh:
	HC = m.G1
	if HC == 2 {
		goto ki
	}
	mu = h4
kj:
	HJ = m.G1
	if HJ == 0 {
		goto kk
	}
	h6 = uO
	ey = uP
kl:
	HL = m.G1
	if HL == 0 {
		goto km
	}
	mv = h6
	ez = mt
kn:
	HM = m.G1
	uS = 0
	if base.B2i32(HM == uS)|base.B2i32(mu == uS) != 0 {
		goto ko
	}
	h8 = mv
kp:
	HP = m.G1
	if HP == 0 {
		goto kq
	}
	uW = h8
	uX = ez
kr:
	mw = uW
	mx = uX
aQ:
	HS = m.G1
	if HS == 0 {
		goto ks
	}
	uY = mw
	uZ = mx
kt:
	HT = m.G1
	if HT == 0 {
		goto ku
	}
kv:
	HU = m.G1
	if base.B2i32(HU == 0)|base.B2i32(mu == 1) != 0 {
		goto kw
	}
kx:
	HW = m.G1
	if HW == 0 {
		goto ky
	}
aR:
	H6 = m.G1
	if H6 == 1 {
		f = bz
		g = ah
		h = ex
		i = J
		j = bA
		k = z
		l = bB
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 23
		goto a
	}
	goto dz
kg:
	Hu = m.G2
	Hv = m.G2
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	*(*int32)(unsafe.Add(a, uint32(Hu))) = Hw - 16
	Hx = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(Hx)))
	Hy = *(*int32)(unsafe.Add(a, uint32(h5)))
	Hz = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	HA = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	HB = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	az = Hy
	uO = HB
	mt = Hz
	uP = HA
	goto kh
aS:
	HX = m.G2
	HY = *(*int32)(unsafe.Add(a, uint32(HX)))
	*(*int32)(unsafe.Add(a, uint32(HY))) = u3
	HZ = m.G2
	H0 = m.G2
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	*(*int32)(unsafe.Add(a, uint32(HZ))) = H1 + 4
	H2 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(H2)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = az
	*(*int32)(unsafe.Add(a, uint32(h9)+4)) = u1
	*(*int32)(unsafe.Add(a, uint32(h9)+8)) = u2
	*(*int32)(unsafe.Add(a, uint32(h9)+12)) = ey
	H3 = m.G2
	H4 = m.G2
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
	*(*int32)(unsafe.Add(a, uint32(H3))) = H5 + 16
	goto aR
ki:
	HD = m.G2
	HE = m.G2
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	*(*int32)(unsafe.Add(a, uint32(HD))) = HF - 4
	HG = m.G2
	HH = *(*int32)(unsafe.Add(a, uint32(HG)))
	HI = *(*int32)(unsafe.Add(a, uint32(HH)))
	mu = HI
	goto kj
kk:
	HK = m.G0
	uQ = HK - 16
	m.G0 = uQ
	h6 = base.B2i32(az < 0)
	ey = uQ
	goto kl
km:
	if h6 != 0 {
		mw = h6
		mx = mt
		goto aQ
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[38]))
	uR = base.B2i32(uint32(az) <= uint32(h7))
	if uint32(az) <= uint32(h7) {
		mw = uR
		mx = h7
		goto aQ
	}
	mv = uR
	ez = h7
	goto kn
ko:
	uT = 0
	m.StepsLeft = b - 1
	HN = Fn5888(m, az, 3, uT)
	a = m.M
	b = m.StepsLeft
	HO = m.G1
	if HO == 1 {
		u1 = mv
		u2 = ez
		u3 = uT
		goto aS
	}
	h8 = HN
	goto kp
kq:
	if h8 == -1 {
		goto kz
	}
kA:
	uU = ez
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HR = 17841772
	cs = *(*int32)(unsafe.Add(a, _consts[38]))
	if uU == cs {
		goto kC
	}
	uV = cs
kD:
	*(*int32)(unsafe.Add(a, _consts[38])) = uV
	if uint32(cs) < uint32(az) {
		uU = cs
		goto kB
	}
	uW = cs
	uX = cs
	goto kr
kz:
	HQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if HQ == 8 {
		uY = h8
		uZ = ez
		goto kt
	}
	goto kA
kC:
	uV = az
	goto kD
ks:
	m.G0 = ey + 16
	goto aR
ku:
	*(*int32)(unsafe.Add(a, uint32(ey))) = az
	goto kv
kw:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, ey)
	a = m.M
	b = m.StepsLeft
	u0 = 1
	HV = m.G1
	if HV == u0 {
		u1 = uY
		u2 = uZ
		u3 = u0
		goto aS
	}
	goto kx
ky:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(ah))) = z
	u4 = ah + 8
	ia = *(*int32)(unsafe.Add(a, uint32(u4)))
	my = -1
	*(*int32)(unsafe.Add(a, uint32(u4))) = my
	u5 = base.B2i32(ia == my)
	if ia == my {
		aY = bz
		it = ia
		aZ = u5
		cu = bA
		a0 = bB
		goto u
	}
	u6 = ia
	u7 = u5
	goto dB
dD:
	*(*int32)(unsafe.Add(a, _consts[32])) = 58
	u8 = -1
	if y == 0 {
		w = u8
		goto b
	}
	eB = 16890689
	if d == 0 {
		goto kE
	}
	eC = d - 1
	if (c^eB)&3 != 0 {
		goto kF
	}
	if eC == 0 {
		goto kG
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u9)
	if u9 == 0 {
		goto kH
	}
	mz = c + 1
	ic = d - 2
	va = 16890690
	if ic == 0 {
		bC = mz
		aX = va
		bD = ic
		ie = base.B2i32(ic != 0)
		goto W
	}
	vb = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(vb)
	if vb == 0 {
		eG = mz
		eH = va
		eI = ic
		goto n
	}
	mA = c + 2
	id = d - 3
	vc = 16890691
	if id == 0 {
		bC = mA
		aX = vc
		bD = id
		ie = base.B2i32(id != 0)
		goto W
	}
	vd = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(mA))) = uint8(vd)
	if vd == 0 {
		eG = mA
		eH = vc
		eI = id
		goto n
	}
	ve = d - 4
	bC = c + 3
	aX = 16890692
	bD = ve
	ie = base.B2i32(ve != 0)
W:
	if ie == 0 {
		ik = bC
		il = aX
		goto X
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if H9 == 0 {
		eD = bC
		eE = aX
		eF = bD
		goto Y
	}
	if uint32(bD) < 4 {
		eD = bC
		eE = aX
		eF = bD
		goto Y
	}
	ig = bC
	ih = aX
	mB = bD
kI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ih)))
	vf = -2139062144
	if (16843008-mC|mC)&vf != vf {
		eG = ig
		eH = ih
		eI = mB
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = mC
	mD = 4
	vg = ig + mD
	vh = ih + mD
	mE = mB - mD
	if 3 < uint32(mE) {
		ig = vg
		ih = vh
		mB = mE
		goto kI
	}
	eD = vg
	eE = vh
	eF = mE
Y:
	if eF == 0 {
		ik = eD
		il = eE
		goto X
	}
	eG = eD
	eH = eE
	eI = eF
n:
	ii = eG
	ij = eH
	vi = eI
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(vj)
	if vj == 0 {
		ik = ii
		il = ij
		goto X
	}
	mF = 1
	vk = ii + mF
	vl = ij + mF
	vm = vi - mF
	if vm != 0 {
		ii = vk
		ij = vl
		vi = vm
		goto kJ
	}
	ik = vk
	il = vl
X:
	Ia = 0
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(Ia)
	vn = il
kK:
	m.StepsLeft = b - 1
	Ib = Fn6046(m, vn)
	a = m.M
	b = m.StepsLeft
	w = u8
	goto b
kE:
	vn = eB
	goto kK
kF:
	eD = c
	eE = eB
	eF = eC
	goto Y
kG:
	bC = c
	aX = eB
	bD = eC
	ie = base.B2i32(eC != 0)
	goto W
kH:
	eG = c
	eH = eB
	eI = eC
	goto n
dE:
	im = 0
	Id = m.G1
	if Id == 2 {
		goto kL
	}
	aA = ib
	vo = im
	mG = im
	vp = im
kM:
	Im = m.G1
	if Im == 2 {
		goto kN
	}
	mH = im
kO:
	It = m.G1
	if It == 0 {
		goto kP
	}
	io = vo
	eJ = vp
kQ:
	Iv = m.G1
	if Iv == 0 {
		goto kR
	}
	mI = io
	eK = mG
kS:
	Iw = m.G1
	vs = 0
	if base.B2i32(Iw == vs)|base.B2i32(mH == vs) != 0 {
		goto kT
	}
	iq = mI
kU:
	Iz = m.G1
	if Iz == 0 {
		goto kV
	}
	vw = iq
	vx = eK
kW:
	mJ = vw
	mK = vx
aT:
	IC = m.G1
	if IC == 0 {
		goto kX
	}
	vy = mJ
	vz = mK
kY:
	ID = m.G1
	if ID == 0 {
		goto kZ
	}
k0:
	IE = m.G1
	if base.B2i32(IE == 0)|base.B2i32(mH == 1) != 0 {
		goto k1
	}
k2:
	IG = m.G1
	if IG == 0 {
		goto k3
	}
aU:
	IQ = m.G1
	if IQ == 1 {
		f = bz
		g = eA
		h = ib
		i = J
		j = bA
		k = z
		l = bB
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 24
		goto a
	}
	goto dF
kL:
	Ie = m.G2
	If = m.G2
	Ig = *(*int32)(unsafe.Add(a, uint32(If)))
	*(*int32)(unsafe.Add(a, uint32(Ie))) = Ig - 16
	Ih = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(Ih)))
	Ii = *(*int32)(unsafe.Add(a, uint32(in)))
	Ij = *(*int32)(unsafe.Add(a, uint32(in)+8))
	Ik = *(*int32)(unsafe.Add(a, uint32(in)+12))
	Il = *(*int32)(unsafe.Add(a, uint32(in)+4))
	aA = Ii
	vo = Il
	mG = Ij
	vp = Ik
	goto kM
aV:
	IH = m.G2
	II = *(*int32)(unsafe.Add(a, uint32(IH)))
	*(*int32)(unsafe.Add(a, uint32(II))) = vD
	IJ = m.G2
	IK = m.G2
	IL = *(*int32)(unsafe.Add(a, uint32(IK)))
	*(*int32)(unsafe.Add(a, uint32(IJ))) = IL + 4
	IM = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(IM)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = aA
	*(*int32)(unsafe.Add(a, uint32(ir)+4)) = vB
	*(*int32)(unsafe.Add(a, uint32(ir)+8)) = vC
	*(*int32)(unsafe.Add(a, uint32(ir)+12)) = eJ
	IN = m.G2
	IO = m.G2
	IP = *(*int32)(unsafe.Add(a, uint32(IO)))
	*(*int32)(unsafe.Add(a, uint32(IN))) = IP + 16
	goto aU
kN:
	In = m.G2
	Io = m.G2
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	*(*int32)(unsafe.Add(a, uint32(In))) = Ip - 4
	Iq = m.G2
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)))
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)))
	mH = Is
	goto kO
kP:
	Iu = m.G0
	vq = Iu - 16
	m.G0 = vq
	io = base.B2i32(aA < 0)
	eJ = vq
	goto kQ
kR:
	if io != 0 {
		mJ = io
		mK = mG
		goto aT
	}
	ip = *(*int32)(unsafe.Add(a, _consts[38]))
	vr = base.B2i32(uint32(aA) <= uint32(ip))
	if uint32(aA) <= uint32(ip) {
		mJ = vr
		mK = ip
		goto aT
	}
	mI = vr
	eK = ip
	goto kS
kT:
	vt = 0
	m.StepsLeft = b - 1
	Ix = Fn5888(m, aA, 3, vt)
	a = m.M
	b = m.StepsLeft
	Iy = m.G1
	if Iy == 1 {
		vB = mI
		vC = eK
		vD = vt
		goto aV
	}
	iq = Ix
	goto kU
kV:
	if iq == -1 {
		goto k4
	}
k5:
	vu = eK
k6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IB = 17841772
	ct = *(*int32)(unsafe.Add(a, _consts[38]))
	if vu == ct {
		goto k7
	}
	vv = ct
k8:
	*(*int32)(unsafe.Add(a, _consts[38])) = vv
	if uint32(ct) < uint32(aA) {
		vu = ct
		goto k6
	}
	vw = ct
	vx = ct
	goto kW
k4:
	IA = *(*int32)(unsafe.Add(a, _consts[32]))
	if IA == 8 {
		vy = iq
		vz = eK
		goto kY
	}
	goto k5
k7:
	vv = aA
	goto k8
kX:
	m.G0 = eJ + 16
	goto aU
kZ:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aA
	goto k0
k1:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, eJ)
	a = m.M
	b = m.StepsLeft
	vA = 1
	IF = m.G1
	if IF == vA {
		vB = vy
		vC = vz
		vD = vA
		goto aV
	}
	goto k2
k3:
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	mL = -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = mL
	is = *(*int32)(unsafe.Add(a, uint32(eA+8)))
	vE = base.B2i32(is != mL)
	if is != mL {
		eA = is
		ib = vE
		goto dC
	}
	vF = is
	vG = vE
	goto dH
dI:
	iu = J + 1
	vH = base.B2i32(v != iu)
	if v != iu {
		E = aY
		sK = vH
		sL = aZ
		J = iu
		dC = cu
		sM = a0
		goto cP
	}
	vI = vH
	eL = iu
	goto dJ
dK:
	IU = base.B2i32(z == -1)
	if z == -1 {
		O = aY
		iD = IU
		bE = aZ
		bF = eL
		iE = cu
		bG = z
		bH = a0
		bI = y
		bJ = u
		bK = v
		F = B
		goto v
	}
	mM = 0
	cv = -1
	goto dL
dM:
	m.StepsLeft = b - 1
	IW = Fn5905(m, z)
	a = m.M
	b = m.StepsLeft
	IX = m.G1
	if IX == 1 {
		f = aY
		g = mM
		h = aZ
		i = eL
		j = cv
		k = z
		l = a0
		n = y
		o = u
		p = v
		q = t
		r = B
		s = 25
		goto a
	}
	iv = IW
	goto dN
dO:
	IZ = base.B2i32(iv != -1)
	if iv != -1 {
		O = aY
		iD = IZ
		bE = aZ
		bF = eL
		iE = cv
		bG = z
		bH = a0
		bI = y
		bJ = u
		bK = v
		F = B
		goto v
	}
	if y == 0 {
		w = cv
		goto b
	}
	eM = 16839307
	if d == 0 {
		goto k9
	}
	eN = d - 1
	if (c^eM)&3 != 0 {
		goto la
	}
	if eN == 0 {
		goto lb
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(vJ)
	if vJ == 0 {
		goto lc
	}
	vK = d - 2
	eO = c + 1
	cw = 16839308
	eP = vK
	vL = base.B2i32(vK != 0)
ld:
	if vL == 0 {
		iA = eO
		iB = cw
		goto Z
	}
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if I0 == 0 {
		eQ = eO
		eR = cw
		eS = eP
		goto aa
	}
	if uint32(eP) < 4 {
		eQ = eO
		eR = cw
		eS = eP
		goto aa
	}
	iw = eO
	ix = cw
	mN = eP
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ix)))
	vM = -2139062144
	if (16843008-mO|mO)&vM != vM {
		mR = iw
		mS = ix
		mT = mN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = mO
	mP = 4
	vN = iw + mP
	vO = ix + mP
	mQ = mN - mP
	if 3 < uint32(mQ) {
		iw = vN
		ix = vO
		mN = mQ
		goto le
	}
	eQ = vN
	eR = vO
	eS = mQ
aa:
	if eS == 0 {
		iA = eQ
		iB = eR
		goto Z
	}
	mR = eQ
	mS = eR
	mT = eS
aW:
	iy = mR
	iz = mS
	vP = mT
lf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(vQ)
	if vQ == 0 {
		iA = iy
		iB = iz
		goto Z
	}
	mU = 1
	vR = iy + mU
	vS = iz + mU
	vT = vP - mU
	if vT != 0 {
		iy = vR
		iz = vS
		vP = vT
		goto lf
	}
	iA = vR
	iB = vS
Z:
	I1 = 0
	*(*uint8)(unsafe.Add(a, uint32(iA))) = uint8(I1)
	vU = iB
lg:
	m.StepsLeft = b - 1
	I2 = Fn6046(m, vU)
	a = m.M
	b = m.StepsLeft
	w = cv
	goto b
k9:
	vU = eM
	goto lg
la:
	eQ = c
	eR = eM
	eS = eN
	goto aa
lb:
	eO = c
	cw = eM
	eP = eN
	vL = base.B2i32(eN != 0)
	goto ld
lc:
	mR = c
	mS = eM
	mT = eN
	goto aW
dQ:
	vW = 1941
	goto dR
dS:
	iC = vV
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn6030(m, u, v, 20, iC)
	a = m.M
	b = m.StepsLeft
	I5 = m.G1
	if I5 == 1 {
		f = mV
		g = iC
		h = mW
		i = mX
		j = mY
		k = mZ
		l = m0
		n = m1
		o = u
		p = v
		q = t
		r = B
		s = 26
		goto a
	}
	goto dV
dW:
	vX = *(*int32)(unsafe.Add(a, uint32(O+72)))
	iF = base.B2i32(vX == 0)
	a1 = vX
	goto dX
dY:
	if iF != 0 {
		e7 = iF
		cz = bE
		cA = bF
		e8 = bG
		cB = bI
		cC = bJ
		goto h
	}
	eT = base.B2i32(A == 0)
	goto dZ
d0:
	vY = I8
	goto d1
d2:
	I9 = m.G1
	if base.B2i32(I9 == 0)|base.B2i32(e == 27) != 0 {
		goto lh
	}
li:
	JS = m.G1
	if JS == 0 {
		e7 = eT
		cz = bE
		cA = bF
		e8 = bG
		cB = bI
		cC = bJ
		goto h
	}
	goto d3
lh:
	eU = 0
	Ja = m.G1
	if Ja == 2 {
		goto lj
	}
	iG = 16815701
	eW = eU
	vZ = eU
	v0 = eU
	v1 = eU
lk:
	Jk = m.G1
	if Jk == 2 {
		goto ll
	}
	m2 = eU
lm:
	Jr = m.G1
	if Jr == 0 {
		goto ln
	}
	a2 = vZ
	m3 = v0
lo:
	Jv = m.G1
	if Jv == 0 {
		goto lp
	}
	iH = m3
	m4 = v1
lq:
	Jy = m.G1
	v3 = 0
	if base.B2i32(Jy == v3)|base.B2i32(m2 == v3) != 0 {
		goto lr
	}
	m5 = eW
ls:
	JB = m.G1
	if JB == 0 {
		goto lt
	}
	m6 = iG
	m7 = m5
	m8 = iH
lu:
	JE = m.G1
	if base.B2i32(JE == 0)|base.B2i32(m2 == 1) != 0 {
		goto lv
	}
aX:
	JH = m.G1
	if JH == 0 {
		goto lw
	}
aY:
	JR = m.G1
	if JR == 1 {
		f = O
		g = eT
		h = bE
		i = bF
		j = a1
		k = bG
		l = bH
		n = bI
		o = bJ
		p = bK
		q = t
		r = F
		s = 27
		goto a
	}
	goto li
lj:
	Jb = m.G2
	Jc = m.G2
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)))
	*(*int32)(unsafe.Add(a, uint32(Jb))) = Jd - 20
	Je = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(Je)))
	Jf = *(*int32)(unsafe.Add(a, uint32(eV)))
	Jg = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	Jh = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	Ji = *(*int32)(unsafe.Add(a, uint32(eV)+16))
	Jj = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	iG = Jf
	eW = Jj
	vZ = Jg
	v0 = Jh
	v1 = Ji
	goto lk
aZ:
	JI = m.G2
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)))
	*(*int32)(unsafe.Add(a, uint32(JJ))) = v8
	JK = m.G2
	JL = m.G2
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	*(*int32)(unsafe.Add(a, uint32(JK))) = JM + 4
	JN = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(JN)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = v5
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = v6
	*(*int32)(unsafe.Add(a, uint32(eX)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = v7
	*(*int32)(unsafe.Add(a, uint32(eX)+16)) = m4
	JO = m.G2
	JP = m.G2
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(JO))) = JQ + 20
	goto aY
ll:
	Jl = m.G2
	Jm = m.G2
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
	*(*int32)(unsafe.Add(a, uint32(Jl))) = Jn - 4
	Jo = m.G2
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)))
	m2 = Jq
	goto lm
ln:
	Js = m.G0
	v2 = Js - 16
	m.G0 = v2
	m.StepsLeft = b - 1
	Jt = Fn5168(m)
	a = m.M
	b = m.StepsLeft
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)))
	a2 = v2
	m3 = base.B2i32(Ju == 2)
	goto lo
lp:
	if m3 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = eW
	m.StepsLeft = b - 1
	Jw = Fn5106(m, a2+8)
	a = m.M
	b = m.StepsLeft
	Jx = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	iH = Jw
	m4 = Jx
	goto lq
lr:
	v4 = 0
	m.StepsLeft = b - 1
	Jz = Fn1023(m, v4, iH, m4, iG, eW)
	a = m.M
	b = m.StepsLeft
	JA = m.G1
	if JA == 1 {
		v5 = iG
		v6 = eW
		v7 = iH
		v8 = v4
		goto aZ
	}
	m5 = Jz
	goto ls
lt:
	JC = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = m5
	JD = *(*int32)(unsafe.Add(a, _consts[44]))
	m6 = JC
	m7 = JD
	m8 = a2 + 12
	goto lu
lv:
	m9 = 1
	m.StepsLeft = b - 1
	JF = Fn5004(m, m6, m7, m9, m8)
	a = m.M
	b = m.StepsLeft
	JG = m.G1
	if JG == m9 {
		v5 = m6
		v6 = m7
		v7 = m8
		v8 = m9
		goto aZ
	}
	goto aX
lw:
	m.G0 = a2 + 16
	goto aY
d4:
	v9 = 0
	wa = v9
	wb = v9
	a3 = a1 + 8
	cx = a1 + 16
	goto d5
d7:
	iI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if iI&8192 == 0 {
		goto lx
	}
	JX = base.B2i32(uint32(int32(uint32(iI)>>15)&127) <= uint32(am))
	if uint32(int32(uint32(iI)>>15)&127) <= uint32(am) {
		e7 = am
		cz = bL
		cA = a3
		e8 = a3
		cB = cx
		cC = JX
		goto h
	}
	wf = a3
ly:
	na = *(*int32)(unsafe.Add(a, uint32(bL+wf)))
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(na)+1)))
	if JY&32 != 0 {
		goto lz
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(na+16)))
	wg = JZ
lA:
	J0 = *(*int32)(unsafe.Add(a, uint32(wg)))
	eY = J0 >> 1
	eZ = 0
	goto d8
lx:
	we = *(*int32)(unsafe.Add(a, uint32(a3)))
	JV = base.B2i32(we <= am)
	if we <= am {
		e7 = am
		cz = bL
		cA = JV
		e8 = a3
		cB = cx
		cC = iI
		goto h
	}
	JW = *(*int32)(unsafe.Add(a, uint32(cx)))
	wf = JW
	goto ly
lz:
	wg = na + 8
	goto lA
d9:
	wh = J1
	goto ea
eb:
	m.StepsLeft = b - 1
	J3 = Fn5905(m, eY)
	a = m.M
	b = m.StepsLeft
	J4 = m.G1
	if J4 == 1 {
		f = O
		g = am
		h = bL
		i = eY
		j = a1
		k = a3
		l = bH
		n = cx
		o = eZ
		p = bK
		q = t
		r = F
		s = 28
		goto a
	}
	iJ = J3
	goto ec
ed:
	J6 = base.B2i32(iJ != -1)
	if iJ != -1 {
		iQ = J6
		goto am
	}
	nb = -1
	if c == 0 {
		w = nb
		goto b
	}
	if d == 0 {
		w = nb
		goto b
	}
	e0 = 16839307
	if d == 0 {
		goto lB
	}
	e1 = d - 1
	if (c^e0)&3 != 0 {
		goto lC
	}
	if e1 == 0 {
		goto lD
	}
	wi = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(wi)
	if wi == 0 {
		goto lE
	}
	wj = d - 2
	e2 = c + 1
	cy = 16839308
	e3 = wj
	wk = base.B2i32(wj != 0)
lF:
	if wk == 0 {
		iO = e2
		iP = cy
		goto ab
	}
	J7 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if J7 == 0 {
		e4 = e2
		e5 = cy
		e6 = e3
		goto ac
	}
	if uint32(e3) < 4 {
		e4 = e2
		e5 = cy
		e6 = e3
		goto ac
	}
	iK = e2
	iL = cy
	nc = e3
lG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(iL)))
	wl = -2139062144
	if (16843008-nd|nd)&wl != wl {
		ng = iK
		nh = iL
		ni = nc
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = nd
	ne = 4
	wm = iK + ne
	wn = iL + ne
	nf = nc - ne
	if 3 < uint32(nf) {
		iK = wm
		iL = wn
		nc = nf
		goto lG
	}
	e4 = wm
	e5 = wn
	e6 = nf
ac:
	if e6 == 0 {
		iO = e4
		iP = e5
		goto ab
	}
	ng = e4
	nh = e5
	ni = e6
a0:
	iM = ng
	iN = nh
	wo = ni
lH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(wp)
	if wp == 0 {
		iO = iM
		iP = iN
		goto ab
	}
	nj = 1
	wq = iM + nj
	wr = iN + nj
	ws = wo - nj
	if ws != 0 {
		iM = wq
		iN = wr
		wo = ws
		goto lH
	}
	iO = wq
	iP = wr
ab:
	J8 = 0
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(J8)
	wt = iP
lI:
	m.StepsLeft = b - 1
	J9 = Fn6046(m, wt)
	a = m.M
	b = m.StepsLeft
	w = nb
	goto b
lB:
	wt = e0
	goto lI
lC:
	e4 = c
	e5 = e0
	e6 = e1
	goto ac
lD:
	e2 = c
	cy = e0
	e3 = e1
	wk = base.B2i32(e1 != 0)
	goto lF
lE:
	ng = c
	nh = e0
	ni = e1
	goto a0
ee:
	am = am + 1
	bL = bL + 4
	wc = iQ
	wd = eZ
	goto d6
ef:
	wu = *(*int32)(unsafe.Add(a, uint32(O+80)))
	iR = base.B2i32(wu == 0)
	H = wu
	goto eg
eh:
	if iR != 0 {
		i9 = iR
		cE = cz
		cF = cA
		cG = a1
		P = bH
		Q = cB
		R = cC
		S = bK
		goto w
	}
	wv = 0
	ww = wv
	wx = wv
	aB = H + 8
	bM = H + 16
	goto ei
ek:
	iT = *(*int32)(unsafe.Add(a, uint32(H)))
	if iT&8192 == 0 {
		goto lJ
	}
	if uint32(int32(uint32(iT)>>15)&127) <= uint32(an) {
		i9 = an
		cE = aB
		cF = a4
		cG = iS
		P = e9
		Q = aB
		R = iT
		S = bM
		goto w
	}
	wB = aB
lK:
	nk = *(*int32)(unsafe.Add(a, uint32(wB+a4)))
	Kg = int32(*(*uint8)(unsafe.Add(a, uint32(nk)+1)))
	if Kg&32 != 0 {
		goto lL
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(nk+16)))
	nl = Kh
lM:
	Ki = *(*int32)(unsafe.Add(a, uint32(nl+4)))
	Kj = *(*int32)(unsafe.Add(a, uint32(nl)))
	bN = Kj >> 1
	aC = -1
	fa = Ki
	goto el
lJ:
	wA = *(*int32)(unsafe.Add(a, uint32(aB)))
	Ke = base.B2i32(wA <= an)
	if wA <= an {
		i9 = an
		cE = Ke
		cF = a4
		cG = iS
		P = e9
		Q = aB
		R = iT
		S = bM
		goto w
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(bM)))
	wB = Kf
	goto lK
lL:
	nl = nk + 8
	goto lM
em:
	m.StepsLeft = b - 1
	Kl = Fn3067(m, bN, A, c, d)
	a = m.M
	b = m.StepsLeft
	Km = m.G1
	if Km == 1 {
		f = O
		g = an
		h = bN
		i = a4
		j = aC
		k = H
		l = e9
		n = aB
		o = fa
		p = bM
		q = t
		r = F
		s = 29
		goto a
	}
	fb = Kl
	goto en
eo:
	if fb < 0 {
		w = aC
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 58
	if c == 0 {
		w = aC
		goto b
	}
	if d == 0 {
		w = aC
		goto b
	}
	fc = 16890689
	if d == 0 {
		goto lN
	}
	fd = d - 1
	if (c^fc)&3 != 0 {
		goto lO
	}
	if fd == 0 {
		goto lP
	}
	wC = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(wC)
	if wC == 0 {
		goto lQ
	}
	nm = c + 1
	iU = d - 2
	wD = 16890690
	if iU == 0 {
		bO = nm
		a5 = wD
		bP = iU
		iW = base.B2i32(iU != 0)
		goto ad
	}
	wE = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(wE)
	if wE == 0 {
		fh = nm
		fi = wD
		fj = iU
		goto o
	}
	nn = c + 2
	iV = d - 3
	wF = 16890691
	if iV == 0 {
		bO = nn
		a5 = wF
		bP = iV
		iW = base.B2i32(iV != 0)
		goto ad
	}
	wG = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(wG)
	if wG == 0 {
		fh = nn
		fi = wF
		fj = iV
		goto o
	}
	wH = d - 4
	bO = c + 3
	a5 = 16890692
	bP = wH
	iW = base.B2i32(wH != 0)
ad:
	if iW == 0 {
		i1 = bO
		i2 = a5
		goto ae
	}
	Ko = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if Ko == 0 {
		fe = bO
		ff = a5
		fg = bP
		goto af
	}
	if uint32(bP) < 4 {
		fe = bO
		ff = a5
		fg = bP
		goto af
	}
	iX = bO
	iY = a5
	no = bP
lR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(iY)))
	wI = -2139062144
	if (16843008-np|np)&wI != wI {
		fh = iX
		fi = iY
		fj = no
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(iX))) = np
	nq = 4
	wJ = iX + nq
	wK = iY + nq
	nr = no - nq
	if 3 < uint32(nr) {
		iX = wJ
		iY = wK
		no = nr
		goto lR
	}
	fe = wJ
	ff = wK
	fg = nr
af:
	if fg == 0 {
		i1 = fe
		i2 = ff
		goto ae
	}
	fh = fe
	fi = ff
	fj = fg
o:
	iZ = fh
	i0 = fi
	wL = fj
lS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(i0))))
	*(*uint8)(unsafe.Add(a, uint32(iZ))) = uint8(wM)
	if wM == 0 {
		i1 = iZ
		i2 = i0
		goto ae
	}
	ns = 1
	wN = iZ + ns
	wO = i0 + ns
	wP = wL - ns
	if wP != 0 {
		iZ = wN
		i0 = wO
		wL = wP
		goto lS
	}
	i1 = wN
	i2 = wO
ae:
	Kp = 0
	*(*uint8)(unsafe.Add(a, uint32(i1))) = uint8(Kp)
	wQ = i2
lT:
	m.StepsLeft = b - 1
	Kq = Fn6046(m, wQ)
	a = m.M
	b = m.StepsLeft
	w = aC
	goto b
lN:
	wQ = fc
	goto lT
lO:
	fe = c
	ff = fc
	fg = fd
	goto af
lP:
	bO = c
	a5 = fc
	bP = fd
	iW = base.B2i32(fd != 0)
	goto ad
lQ:
	fh = c
	fi = fc
	fj = fd
	goto o
ep:
	i3 = 0
	Ks = m.G1
	if Ks == 2 {
		goto lU
	}
	aD = bN
	wR = i3
	nt = i3
	wS = i3
lV:
	KB = m.G1
	if KB == 2 {
		goto lW
	}
	nu = i3
lX:
	KI = m.G1
	if KI == 0 {
		goto lY
	}
	i5 = wR
	fk = wS
lZ:
	KK = m.G1
	if KK == 0 {
		goto l0
	}
	nv = i5
	fl = nt
l1:
	KL = m.G1
	wV = 0
	if base.B2i32(KL == wV)|base.B2i32(nu == wV) != 0 {
		goto l2
	}
	i7 = nv
l3:
	KO = m.G1
	if KO == 0 {
		goto l4
	}
	wZ = i7
	w0 = fl
l5:
	nw = wZ
	nx = w0
a1:
	KR = m.G1
	if KR == 0 {
		goto l6
	}
	w1 = nw
	w2 = nx
l7:
	KS = m.G1
	if KS == 0 {
		goto l8
	}
l9:
	KT = m.G1
	if base.B2i32(KT == 0)|base.B2i32(nu == 1) != 0 {
		goto ma
	}
mb:
	KV = m.G1
	if KV == 0 {
		goto mc
	}
a2:
	K5 = m.G1
	if K5 == 1 {
		f = O
		g = an
		h = bN
		i = a4
		j = aC
		k = H
		l = fb
		n = aB
		o = fa
		p = bM
		q = t
		r = F
		s = 30
		goto a
	}
	goto eq
lU:
	Kt = m.G2
	Ku = m.G2
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	*(*int32)(unsafe.Add(a, uint32(Kt))) = Kv - 16
	Kw = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(Kw)))
	Kx = *(*int32)(unsafe.Add(a, uint32(i4)))
	Ky = *(*int32)(unsafe.Add(a, uint32(i4)+8))
	Kz = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	KA = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	aD = Kx
	wR = KA
	nt = Ky
	wS = Kz
	goto lV
a3:
	KW = m.G2
	KX = *(*int32)(unsafe.Add(a, uint32(KW)))
	*(*int32)(unsafe.Add(a, uint32(KX))) = w6
	KY = m.G2
	KZ = m.G2
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	*(*int32)(unsafe.Add(a, uint32(KY))) = K0 + 4
	K1 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(K1)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = aD
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = w4
	*(*int32)(unsafe.Add(a, uint32(i8)+8)) = w5
	*(*int32)(unsafe.Add(a, uint32(i8)+12)) = fk
	K2 = m.G2
	K3 = m.G2
	K4 = *(*int32)(unsafe.Add(a, uint32(K3)))
	*(*int32)(unsafe.Add(a, uint32(K2))) = K4 + 16
	goto a2
lW:
	KC = m.G2
	KD = m.G2
	KE = *(*int32)(unsafe.Add(a, uint32(KD)))
	*(*int32)(unsafe.Add(a, uint32(KC))) = KE - 4
	KF = m.G2
	KG = *(*int32)(unsafe.Add(a, uint32(KF)))
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	nu = KH
	goto lX
lY:
	KJ = m.G0
	wT = KJ - 16
	m.G0 = wT
	i5 = base.B2i32(aD < 0)
	fk = wT
	goto lZ
l0:
	if i5 != 0 {
		nw = i5
		nx = nt
		goto a1
	}
	i6 = *(*int32)(unsafe.Add(a, _consts[38]))
	wU = base.B2i32(uint32(aD) <= uint32(i6))
	if uint32(aD) <= uint32(i6) {
		nw = wU
		nx = i6
		goto a1
	}
	nv = wU
	fl = i6
	goto l1
l2:
	wW = 0
	m.StepsLeft = b - 1
	KM = Fn5888(m, aD, 3, wW)
	a = m.M
	b = m.StepsLeft
	KN = m.G1
	if KN == 1 {
		w4 = nv
		w5 = fl
		w6 = wW
		goto a3
	}
	i7 = KM
	goto l3
l4:
	if i7 == -1 {
		goto md
	}
me:
	wX = fl
mf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KQ = 17841772
	cD = *(*int32)(unsafe.Add(a, _consts[38]))
	if wX == cD {
		goto mg
	}
	wY = cD
mh:
	*(*int32)(unsafe.Add(a, _consts[38])) = wY
	if uint32(cD) < uint32(aD) {
		wX = cD
		goto mf
	}
	wZ = cD
	w0 = cD
	goto l5
md:
	KP = *(*int32)(unsafe.Add(a, _consts[32]))
	if KP == 8 {
		w1 = i7
		w2 = fl
		goto l7
	}
	goto me
mg:
	wY = aD
	goto mh
l6:
	m.G0 = fk + 16
	goto a2
l8:
	*(*int32)(unsafe.Add(a, uint32(fk))) = aD
	goto l9
ma:
	m.StepsLeft = b - 1
	Fn1035(m, 16894177, fk)
	a = m.M
	b = m.StepsLeft
	w3 = 1
	KU = m.G1
	if KU == w3 {
		w4 = w1
		w5 = w2
		w6 = w3
		goto a3
	}
	goto mb
mc:
	base.Wasm_trap_unreachable()
	for {
	}
er:
	an = an + 1
	wy = bN
	a4 = a4 + 4
	iS = aC
	e9 = fb
	wz = fa
	goto ej
es:
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ja = base.B2i32(K8&128 == 0)
	goto et
eu:
	if ja != 0 {
		nS = O
		jp = ja
		fx = cE
		ao = cF
		aE = cG
		goto an
	}
	jb = base.B2i32(A == 0)
	goto ev
ew:
	if jb != 0 {
		xh = jb
		jg = cF
		goto eC
	}
	ny = A + 32
	Lb = int32(*(*uint16)(unsafe.Add(a, uint32(ny))))
	w7 = Lb | 128
	*(*uint16)(unsafe.Add(a, uint32(ny))) = uint16(w7)
	nz = ny
	nA = w7
	goto ex
ey:
	jc = 0
	Ld = m.G1
	if Ld == 2 {
		goto mi
	}
	w8 = jc
	w9 = jc
	nC = jc
mj:
	Ll = m.G1
	if Ll == 2 {
		goto mk
	}
	jd = jc
ml:
	Ls = m.G1
	if Ls == 0 {
		goto mm
	}
	nD = w8
	fm = w9
mn:
	Lt = m.G1
	xc = 0
	if base.B2i32(Lt == xc)|base.B2i32(jd == xc) != 0 {
		goto mo
	}
	fn = nD
mp:
	Lw = m.G1
	if Lw == 0 {
		goto mq
	}
	je = nC
mr:
	Lx = m.G1
	if base.B2i32(Lx == 0)|base.B2i32(jd == 1) != 0 {
		goto ms
	}
	fo = fn
mt:
	LA = m.G1
	if LA == 0 {
		goto mu
	}
mv:
	LB = m.G1
	if base.B2i32(LB == 0)|base.B2i32(jd == 2) != 0 {
		goto mw
	}
	xf = fo
mx:
	LE = m.G1
	if LE == 0 {
		goto my
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	LO = m.G1
	if LO == 1 {
		f = O
		g = nz
		h = cE
		i = nA
		j = cG
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 31
		goto a
	}
	jf = xg
	goto ez
mi:
	Le = m.G2
	Lf = m.G2
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	*(*int32)(unsafe.Add(a, uint32(Le))) = Lg - 12
	Lh = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(Lh)))
	Li = *(*int32)(unsafe.Add(a, uint32(nB)))
	Lj = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	Lk = *(*int32)(unsafe.Add(a, uint32(nB)+8))
	w8 = Li
	w9 = Lj
	nC = Lk
	goto mj
ag:
	LF = m.G2
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(LG))) = nG
	LH = m.G2
	LI = m.G2
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)))
	*(*int32)(unsafe.Add(a, uint32(LH))) = LJ + 4
	LK = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(LK)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nE
	*(*int32)(unsafe.Add(a, uint32(nH)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(nH)+8)) = nF
	LL = m.G2
	LM = m.G2
	LN = *(*int32)(unsafe.Add(a, uint32(LM)))
	*(*int32)(unsafe.Add(a, uint32(LL))) = LN + 12
	xg = 0
	goto a4
mk:
	Lm = m.G2
	Ln = m.G2
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)))
	*(*int32)(unsafe.Add(a, uint32(Lm))) = Lo - 4
	Lp = m.G2
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)))
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	jd = Lr
	goto ml
mm:
	xa = m.G0
	xb = xa - 16
	m.G0 = xb
	nD = xa
	fm = xb
	goto mn
mo:
	xd = 0
	m.StepsLeft = b - 1
	Lu = Fn1861(m, 8, xd)
	a = m.M
	b = m.StepsLeft
	Lv = m.G1
	if Lv == 1 {
		nE = nD
		nF = nC
		nG = xd
		goto ag
	}
	fn = Lu
	goto mp
mq:
	*(*int32)(unsafe.Add(a, uint32(fm)+12)) = fn
	je = fn + 8
	goto mr
ms:
	m.StepsLeft = b - 1
	Ly = Fn4746(m)
	a = m.M
	b = m.StepsLeft
	xe = 1
	Lz = m.G1
	if Lz == xe {
		nE = fn
		nF = je
		nG = xe
		goto ag
	}
	fo = Ly
	goto mt
mu:
	*(*int32)(unsafe.Add(a, uint32(je))) = fo
	goto mv
mw:
	m.StepsLeft = b - 1
	LC = Fn4002(m, fo)
	a = m.M
	b = m.StepsLeft
	LD = m.G1
	if LD == 1 {
		nE = fo
		nF = je
		nG = 2
		goto ag
	}
	xf = LC
	goto mx
my:
	m.StepsLeft = b - 1
	Fn1864(m, fm+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = fm + 16
	xg = xf
	goto a4
eA:
	*(*int32)(unsafe.Add(a, uint32(jf+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(A+92))) = jf
	goto eB
eD:
	nI = *(*int32)(unsafe.Add(a, uint32(O+92)))
	xi = nI + 12
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+1)))
	LR = base.B2i32(xj&32 == 0)
	if xj&32 == 0 {
		goto mz
	}
	LS = *(*int32)(unsafe.Add(a, uint32(xi)))
	xk = LS
mA:
	nJ = LR
	fp = xk
	jh = nI
	bQ = -1
	goto eE
mz:
	xk = xi
	goto mA
eF:
	m.StepsLeft = b - 1
	LU = Fn5920(m, fp)
	a = m.M
	b = m.StepsLeft
	LV = m.G1
	if LV == 1 {
		f = nJ
		g = fp
		h = jh
		i = jg
		j = bQ
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 32
		goto a
	}
	ji = LU
	goto eG
eH:
	LX = base.B2i32(ji != -1)
	if ji != -1 {
		nS = LX
		jp = fp
		fx = jh
		ao = jg
		aE = bQ
		goto an
	}
	if c == 0 {
		w = bQ
		goto b
	}
	if d == 0 {
		w = bQ
		goto b
	}
	fq = 16808511
	if d == 0 {
		goto mB
	}
	fr = d - 1
	if (c^fq)&3 != 0 {
		goto mC
	}
	if fr == 0 {
		goto mD
	}
	xl = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(xl)
	if xl == 0 {
		goto mE
	}
	xm = d - 2
	fs = c + 1
	cH = 16808512
	ft = xm
	xn = base.B2i32(xm != 0)
mF:
	if xn == 0 {
		jn = fs
		jo = cH
		goto ah
	}
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if LY == 0 {
		fu = fs
		fv = cH
		fw = ft
		goto ai
	}
	if uint32(ft) < 4 {
		fu = fs
		fv = cH
		fw = ft
		goto ai
	}
	jj = fs
	jk = cH
	nK = ft
mG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(jk)))
	xo = -2139062144
	if (16843008-nL|nL)&xo != xo {
		nO = jj
		nP = jk
		nQ = nK
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = nL
	nM = 4
	xp = jj + nM
	xq = jk + nM
	nN = nK - nM
	if 3 < uint32(nN) {
		jj = xp
		jk = xq
		nK = nN
		goto mG
	}
	fu = xp
	fv = xq
	fw = nN
ai:
	if fw == 0 {
		jn = fu
		jo = fv
		goto ah
	}
	nO = fu
	nP = fv
	nQ = fw
a5:
	jl = nO
	jm = nP
	xr = nQ
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(xs)
	if xs == 0 {
		jn = jl
		jo = jm
		goto ah
	}
	nR = 1
	xt = jl + nR
	xu = jm + nR
	xv = xr - nR
	if xv != 0 {
		jl = xt
		jm = xu
		xr = xv
		goto mH
	}
	jn = xt
	jo = xu
ah:
	LZ = 0
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(LZ)
	xw = jo
mI:
	m.StepsLeft = b - 1
	L0 = Fn6046(m, xw)
	a = m.M
	b = m.StepsLeft
	w = bQ
	goto b
mB:
	xw = fq
	goto mI
mC:
	fu = c
	fv = fq
	fw = fr
	goto ai
mD:
	fs = c
	cH = fq
	ft = fr
	xn = base.B2i32(fr != 0)
	goto mF
mE:
	nO = c
	nP = fq
	nQ = fr
	goto a5
eI:
	jq = nS
	goto eJ
eK:
	if jq != 0 {
		n7 = jq
		jv = jp
		n8 = fx
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(A+68)))
	L9 = base.B2i32(cI == 0)
	if cI == 0 {
		n7 = L9
		jv = cI
		n8 = fx
		goto ao
	}
	xx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if xx&8192 != 0 {
		goto mJ
	}
	xz = cI + 8
	Ma = *(*int32)(unsafe.Add(a, uint32(xz)))
	xA = xz
	xB = Ma
mK:
	nT = xA
	nU = cI
	fy = xB
	goto eL
mJ:
	xy = int32(uint32(xx) >> 15)
	xA = xy
	xB = xy & 127
	goto mK
eM:
	nV = 0
	Mc = m.G1
	if Mc == 2 {
		goto mL
	}
	nX = 8
	nY = nV
	xC = nV
mM:
	Mk = m.G1
	if Mk == 2 {
		goto mN
	}
	xD = nV
mO:
	Mr = m.G1
	if Mr == 0 {
		goto mP
	}
	jr = nX
	nZ = xC
mQ:
	Mt = m.G1
	xE = 0
	if base.B2i32(Mt == xE)|base.B2i32(xD == xE) != 0 {
		goto mR
	}
	xF = jr
mS:
	Mw = m.G1
	if Mw == 0 {
		goto mT
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	MG = m.G1
	if MG == 1 {
		f = nT
		g = nU
		h = fy
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 33
		goto a
	}
	fz = xG
	goto eN
mL:
	Md = m.G2
	Me = m.G2
	Mf = *(*int32)(unsafe.Add(a, uint32(Me)))
	*(*int32)(unsafe.Add(a, uint32(Md))) = Mf - 12
	Mg = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(Mg)))
	Mh = *(*int32)(unsafe.Add(a, uint32(nW)))
	Mi = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	Mj = *(*int32)(unsafe.Add(a, uint32(nW)+8))
	nX = Mh
	nY = Mi
	xC = Mj
	goto mM
mU:
	Mx = m.G2
	My = *(*int32)(unsafe.Add(a, uint32(Mx)))
	*(*int32)(unsafe.Add(a, uint32(My))) = 0
	Mz = m.G2
	MA = m.G2
	MB = *(*int32)(unsafe.Add(a, uint32(MA)))
	*(*int32)(unsafe.Add(a, uint32(Mz))) = MB + 4
	MC = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(MC)))
	*(*int32)(unsafe.Add(a, uint32(n0))) = jr
	*(*int32)(unsafe.Add(a, uint32(n0)+4)) = nY
	*(*int32)(unsafe.Add(a, uint32(n0)+8)) = nZ
	MD = m.G2
	ME = m.G2
	MF = *(*int32)(unsafe.Add(a, uint32(ME)))
	*(*int32)(unsafe.Add(a, uint32(MD))) = MF + 12
	xG = 0
	goto a6
mN:
	Ml = m.G2
	Mm = m.G2
	Mn = *(*int32)(unsafe.Add(a, uint32(Mm)))
	*(*int32)(unsafe.Add(a, uint32(Ml))) = Mn - 4
	Mo = m.G2
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)))
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)))
	xD = Mq
	goto mO
mP:
	Ms = *(*int32)(unsafe.Add(a, _consts[9]))
	jr = nX<<12 | 26
	nZ = Ms
	goto mQ
mR:
	m.StepsLeft = b - 1
	Mu = Fn1440(m, nZ, nY, jr, 20)
	a = m.M
	b = m.StepsLeft
	Mv = m.G1
	if Mv == 1 {
		goto mU
	}
	xF = Mu
	goto mS
mT:
	xG = xF
	goto a6
eO:
	js = nT
	goto eP
eQ:
	xH = 0
	MJ = m.G1
	if MJ == 2 {
		goto mV
	}
	cJ = js
	xJ = xH
mW:
	MQ = m.G1
	if MQ == 2 {
		goto mX
	}
	jt = xH
mY:
	MX = m.G1
	if MX != 0 {
		goto mZ
	}
	ju = base.B2i32(cJ < 0)
m0:
	MY = m.G1
	if MY == 0 {
		goto m1
	}
	fA = ju
m2:
	M1 = m.G1
	xK = 0
	if base.B2i32(M1 == xK)|base.B2i32(jt == xK) != 0 {
		goto m3
	}
	fB = cJ
m4:
	M4 = m.G1
	if M4 == 0 {
		goto m5
	}
	n1 = fB
	n2 = fA
m6:
	M5 = m.G1
	if base.B2i32(M5 == 0)|base.B2i32(jt == 1) != 0 {
		goto m7
	}
m8:
	M7 = m.G1
	if M7 == 0 {
		goto m9
	}
	xM = n1
	xN = n2
na:
	M8 = m.G1
	if base.B2i32(M8 == 0)|base.B2i32(jt == 2) != 0 {
		goto nb
	}
nc:
	Na = m.G1
	if Na == 0 {
		goto nd
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Nk = m.G1
	if Nk == 1 {
		f = js
		g = fz
		h = fy
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 34
		goto a
	}
	n6 = xP
	goto eR
mV:
	MK = m.G2
	ML = m.G2
	MM = *(*int32)(unsafe.Add(a, uint32(ML)))
	*(*int32)(unsafe.Add(a, uint32(MK))) = MM - 8
	MN = m.G2
	xI = *(*int32)(unsafe.Add(a, uint32(MN)))
	MO = *(*int32)(unsafe.Add(a, uint32(xI)))
	MP = *(*int32)(unsafe.Add(a, uint32(xI)+4))
	cJ = MO
	xJ = MP
	goto mW
aj:
	Nb = m.G2
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	*(*int32)(unsafe.Add(a, uint32(Nc))) = n5
	Nd = m.G2
	Ne = m.G2
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)))
	*(*int32)(unsafe.Add(a, uint32(Nd))) = Nf + 4
	Ng = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(Ng)))
	*(*int32)(unsafe.Add(a, uint32(xO))) = n3
	*(*int32)(unsafe.Add(a, uint32(xO)+4)) = n4
	Nh = m.G2
	Ni = m.G2
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)))
	*(*int32)(unsafe.Add(a, uint32(Nh))) = Nj + 8
	xP = 0
	goto a7
mX:
	MR = m.G2
	MS = m.G2
	MT = *(*int32)(unsafe.Add(a, uint32(MS)))
	*(*int32)(unsafe.Add(a, uint32(MR))) = MT - 4
	MU = m.G2
	MV = *(*int32)(unsafe.Add(a, uint32(MU)))
	MW = *(*int32)(unsafe.Add(a, uint32(MV)))
	jt = MW
	goto mY
mZ:
	ju = xJ
	goto m0
m1:
	if ju != 0 {
		n1 = cJ
		n2 = ju
		goto m6
	}
	MZ = *(*int32)(unsafe.Add(a, _consts[16]))
	M0 = *(*int32)(unsafe.Add(a, uint32(MZ+552)))
	fA = M0
	goto m2
m3:
	m.StepsLeft = b - 1
	M2 = Fn1430(m, fA, cJ)
	a = m.M
	b = m.StepsLeft
	M3 = m.G1
	if M3 == 1 {
		n3 = cJ
		n4 = fA
		n5 = 0
		goto aj
	}
	fB = M2
	goto m4
m5:
	if fB == 0 {
		xM = fB
		xN = fA
		goto na
	}
	xP = fB
	goto a7
m7:
	m.StepsLeft = b - 1
	Fn1475(m)
	a = m.M
	b = m.StepsLeft
	xL = 1
	M6 = m.G1
	if M6 == xL {
		n3 = n1
		n4 = n2
		n5 = xL
		goto aj
	}
	goto m8
m9:
	base.Wasm_trap_unreachable()
	for {
	}
nb:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	M9 = m.G1
	if M9 == 1 {
		n3 = xM
		n4 = xN
		n5 = 2
		goto aj
	}
	goto nc
nd:
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	*(*int32)(unsafe.Add(a, uint32(A+28))) = fz
	xQ = fz + 8
	*(*int32)(unsafe.Add(a, uint32(xQ))) = n6
	xR = xQ
	goto eT
eU:
	Nn = 17882132
	No = *(*int32)(unsafe.Add(a, _consts[32]))
	n9 = Nn
	a6 = No
	goto eV
eW:
	xS = 0
	m.StepsLeft = b - 1
	Nq = Fn5888(m, xS, 3, xS)
	a = m.M
	b = m.StepsLeft
	Nr = m.G1
	if Nr == 1 {
		f = n9
		g = jv
		h = a6
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 35
		goto a
	}
	a7 = Nq
	goto eX
eY:
	jw = n9
	goto eZ
e0:
	if jw != 0 {
		jy = jw
		goto ap
	}
	Nu = base.B2i32(a7&4 == 0)
	if a7&4 == 0 {
		jy = Nu
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = a7 & -5
	jx = C + 32
	goto e1
e2:
	m.StepsLeft = b - 1
	Nw = Fn5888(m, 0, 4, jx)
	a = m.M
	b = m.StepsLeft
	Nx = m.G1
	if Nx == 1 {
		f = jx
		g = a7
		h = a6
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 36
		goto a
	}
	xT = Nw
	goto e3
e4:
	xU = 1
	m.StepsLeft = b - 1
	Nz = Fn5888(m, xU, 3, 0)
	a = m.M
	b = m.StepsLeft
	NA = m.G1
	if NA == xU {
		f = jy
		g = a7
		h = a6
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 37
		goto a
	}
	a8 = Nz
	goto e5
e6:
	jz = jy
	goto e7
e8:
	if jz != 0 {
		jB = jz
		goto aq
	}
	ND = base.B2i32(a8&4 == 0)
	if a8&4 == 0 {
		jB = ND
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = a8 & -5
	jA = C + 16
	goto e9
fa:
	xV = 1
	m.StepsLeft = b - 1
	NF = Fn5888(m, xV, 4, jA)
	a = m.M
	b = m.StepsLeft
	NG = m.G1
	if NG == xV {
		f = jA
		g = a8
		h = a6
		i = ao
		j = aE
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 38
		goto a
	}
	xW = NF
	goto fb
fc:
	jC = aE
	goto fd
fe:
	m.StepsLeft = b - 1
	NJ = Fn5888(m, 2, 3, 0)
	a = m.M
	b = m.StepsLeft
	NK = m.G1
	if NK == 1 {
		f = jB
		g = a8
		h = a6
		i = ao
		j = jC
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 39
		goto a
	}
	fC = NJ
	goto ff
fg:
	oa = jB
	goto fh
fi:
	if oa != 0 {
		goto x
	}
	if fC&4 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fC & -5
	goto fj
fk:
	m.StepsLeft = b - 1
	NO = Fn5888(m, 2, 4, C)
	a = m.M
	b = m.StepsLeft
	NP = m.G1
	if NP == 1 {
		f = oa
		g = fC
		h = a6
		i = ao
		j = jC
		k = H
		l = P
		n = Q
		o = R
		p = S
		q = t
		r = F
		s = 40
		goto a
	}
	goto x
fl:
	*(*int32)(unsafe.Add(a, _consts[32])) = a6
	goto fm
fn:
	m.G0 = C + 112
	m.StepsLeft = b
	return w
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, lR, lS, lT, lU, lV, x, lW, lX, lY, lZ, l9, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, f3, dS, h7, h8 int32
	var h9, ia, ib, dT, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int32
	var ip, mq, mr, ms, mt, mu, mv, mw, iq, mx, my, f4, ir, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, f5, dU, iB, iC, iD, iE, f6, iF, f7, iG int32
	var iH, dV, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, mz, dW, iS, iT int32
	var iU, iV, j, e, f, g, h, k, d, i, l, f8, f9, c, n, dX int32
	var o, aK, p, q, r, s, t, u, mA, iW, mB, mC, cj, mD, dY, mE int32
	var ga, iX, iY, gb, iZ, z, bn, bo, mF, i0, mG, gc, mH, mI, i1, mJ int32
	var ck, mK, i2, i3, gd, cl, cm, aG, mL, i4, i5, c8, ge, gf, i6, dZ int32
	var gg, i7, i8, i9, ja, gh, d0, mM, mN, jb, jc, mO, d1, gi, gj, mP int32
	var gk, d2, mQ, mR, c9, d3, d4, mS, mT, mU, gl, mV, jd, d5, d6, d7 int32
	var mW, d8, mX, bP, mY, mZ, m0, m1, m2, aP, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, da, je, bQ, jf, aH, d9, jg, ea, jh, eb int32
	var ji, jj, nf, ng, nh, ni, nj, nk, nl, cn, nm, nn, db, no, ec, gm int32
	var jk, jl, gn, bp, gp, co, bq, ed, np, ee, gq, nq, jm, gr, cp, jn int32
	var nr, bR, ns, jo, nt, nu, ef, nv, nw, jp, jq, eg, jr, js, jt, nx int32
	var ju, gs, br, eh, ny, ei, bS, nz, nA, jv, nB, gt, nC, nD, gu, nE int32
	var ej, jw, gv, gw, nF, nG, nH, jx, nI, jy, nJ, jz, ek, nK, el, nL int32
	var gx, nM, nN, nO, nP, nQ, cq, nR, nS, nT, nU, nV, nW, bT, em, gy int32
	var en, jA, jB, nX, nY, nZ, n0, n1, n2, n3, jC, n4, n5, jD, eo, aL int32
	var n6, jE, jF, n7, jG, gz, gA, gB, n8, jH, n9, oa, gC, ob, oc, od int32
	var gD, oe, of, og, oh, oi, oj, ok, cr, ol, om, on, jI, oo, jJ, op int32
	var gE, oq, jK, or, os, ot, ou, jL, dc, ov, dd, de, df, dg, dh, ow int32
	var ox, oy, oz, oA, oB, aQ, oC, oD, oE, jM, oF, ep, oG, oH, eq, jN int32
	var di, bC, oI, oJ, oK, er, oL, es, cs, oM, ct, oN, oO, oP, oQ, oR int32
	var aZ, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, a0, gF, jO, jP, bs int32
	var jQ, et, jR, jS, gG, o2, o3, o4, o5, o6, o7, o8, jT, o9, pa, eu int32
	var gH, ev, jU, jV, bD, gI, gJ, jW, ew, gK, pb, jX, jY, jZ, j0, gL int32
	var gM, j1, j2, gN, gO, j3, dj, pc, gP, dk, ex, dl, pd, pe, j4, pf int32
	var pg, gQ, ph, gR, j5, ey, j6, j7, j8, bt, gS, gT, j9, ez, gU, pi int32
	var ka, kb, kc, kd, gV, eA, ke, kf, kg, pj, kh, pk, ki, eB, pl, pm int32
	var pn, po, pp, pq, pr, a1, ps, pt, pu, kj, pv, gW, pw, gX, kk, kl int32
	var px, km, eC, py, eD, pz, eE, pA, pB, pC, pD, pE, bE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, eF, kn, gY, ko, kp, gZ, bu, eG, pN, pO, pP int32
	var pQ, pR, pS, pT, kq, pU, pV, kr, ks, kt, dm, dn, g0, g1, pW, ku int32
	var kv, eH, g2, pX, kw, kx, ky, kz, kA, kB, pY, g3, eI, pZ, kC, p0 int32
	var p1, kD, p2, kE, eJ, p3, p4, p5, p6, p7, p8, p9, bF, qa, qb, qc int32
	var kF, qd, eK, qe, qf, g4, g5, g6, g7, eL, eM, g8, kG, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, qg, hn, kH, cu, cv int32
	var cw, bU, cx, cy, cz, eN, cA, cB, bV, bv, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, qh, qi, eO, qj, qk, ql, ho, qm, do, bG, bH, cM int32
	var bW, dp, dq, dr, ds, bX, kI, bI, dt, du, dv, dw, dx, bY, dy, dz int32
	var cN, dA, qn, qo, qp, eP, hp, dB, qq, kJ, kK, kL, eQ, kM, hq, hr int32
	var eR, hs, eS, eT, qr, kN, qs, qt, ht, qu, eU, eV, eW, dC, eX, eY int32
	var eZ, kO, e0, e1, e2, dD, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var qv, fd, qw, kP, qx, qy, hu, qz, fe, ff, fg, dE, fh, fi, fj, kQ int32
	var fk, fl, fm, dF, dG, fn, fo, fp, fq, fr, fs, ft, fu, fv, qA, fw int32
	var qB, kR, qC, qD, kS, qE, kT, bZ, cO, cP, b0, cQ, cR, cS, kU, bJ int32
	var b1, cT, bK, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, qF, fx, qG int32
	var kV, qH, qI, kW, qJ, hv, kX, aC, w, A, H, I, az, ab, b2, ac int32
	var aI, hw, v, bL, hx, aD, bw, a2, aE, bx, aA, aF, aB, qK, c4, qL int32
	var kY, qM, qN, fy, dH, qO, fz, qP, kZ, by, k0, k1, k2, qQ, hy, c5 int32
	var bM, fA, qR, dI, fB, k3, k4, k5, fC, fD, fE, fF, dJ, hz, hA, hB int32
	var qS, qT, qU, dK, qV, qW, k6, k7, k8, c6, hC, hD, qX, k9, la, lb int32
	var lc, fG, hE, fH, qY, qZ, fI, q0, ld, q1, q2, hF, q3, hG, le, aV int32
	var lf, q4, lg, lh, li, lj, aW, c7, lk, aR, aS, D, ll, q5, lm, aT int32
	var aM, q6, q7, q8, ln, lo, lp, fJ, q9, fK, ra, lq, rb, rc, lr, rd int32
	var ls, fL, dL, re, lt, rf, rg, fM, rh, ri, hH, hI, rj, lu, lv, lw int32
	var rk, lx, fN, dM, dN, dO, rl, ly, lz, hJ, hK, hL, rm, fO, fP, fQ int32
	var dP, fR, fS, dQ, fT, rn, lA, lB, lC, lD, lE, lF, a3, a4, a5, aX int32
	var a6, a7, a8, bN, a9, ba, bb, aY, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, ro, fU, rp, lG, rq, rr, hM, rs, hN, hO, hP, hQ, hR, hS int32
	var hT, hU, hV, hW, fV, fW, lH, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var rt, b3, b4, bm, bO, bz, b5, aU, b6, b7, bA, dR, bB, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ru, rv, rw, fX, rx, fY, ry, rz, E int32
	var B, J, K, L, N, F, O, G, P, Q, C, R, S, T, U, V int32
	var W, X, Y, Z, aa, rA, fZ, lI, lJ, lK, lL, lM, lN, lO, lP, f0 int32
	var rB, h6, ci, f1, f2, rC, rD, lQ, aN, aO, rE, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, rF, rG, rH, rI, rJ, rK, y, rL, rM, rN int32
	var rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3 int64
	var r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj int64
	var sk, sl, sm, sn int64
	_ = or
	aJ = 0
	lR = m.G1
	if lR == 2 {
		goto F
	}
	f3 = l0
	dS = l1
	h7 = l2
	h8 = l3
	h9 = l4
	ia = l5
	ib = l6
	dT = l7
	ic = l8
	id = aJ
	ie = aJ
	ig = aJ
	ih = aJ
	ii = aJ
	ij = aJ
	ik = aJ
	il = aJ
	im = aJ
	in = aJ
	io = aJ
	ip = aJ
G:
	mq = m.G1
	if mq == 2 {
		goto H
	}
	iq = aJ
I:
	mx = m.G1
	if mx == 0 {
		goto J
	}
	iu = id
	iv = ig
	iw = ik
	ix = il
	iy = in
	iz = io
	iA = ip
K:
	f5 = f3
	dU = dS
	iB = h7
	iC = h8
	iD = h9
	iE = ia
	f6 = ib
	iF = dT
	f7 = ic
	iG = iu
	iH = ie
	dV = iv
	iI = ih
	iJ = ii
	iK = iq
	iL = ij
	iM = iw
	iN = ix
	iO = im
	iP = iy
	iQ = iz
	iR = iA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mz = m.G1
	if mz == 0 {
		goto M
	}
	iT = iF
	iU = iG
	iV = iI
N:
	j = f5
	e = dU
	f = iB
	g = iC
	h = iD
	k = iE
	d = f6
	i = iT
	l = f7
	f8 = iU
	f9 = iH
	c = dV
	n = iV
	dX = iJ
	o = iK
	aK = iL
	p = iM
	q = iN
	r = iO
	s = iP
	t = iQ
	u = iR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = m.G1
	iW = 0
	if base.B2i32(mA == iW)|base.B2i32(o == iW) != 0 {
		goto P
	}
	cj = f8
Q:
	mD = m.G1
	if mD == 0 {
		goto R
	}
	dY = f9
S:
	mE = m.G1
	if mE == 0 {
		goto T
	}
	z = cj
	bn = dY
	bo = dX
U:
	mF = m.G1
	if mF == 0 {
		goto V
	}
	gc = bn
W:
	mH = m.G1
	if base.B2i32(mH == 0)|base.B2i32(o == 1) != 0 {
		goto X
	}
	ck = gc
Y:
	mK = m.G1
	if mK == 0 {
		goto Z
	}
	cl = ck
	cm = bo
	aG = aK
aa:
	mL = m.G1
	if mL == 0 {
		goto ab
	}
	d1 = z
	gi = cl
	gj = cm
ac:
	mP = m.G1
	if mP == 0 {
		goto ad
	}
	c9 = d1
	d3 = gi
	d4 = gj
ae:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(o == 2) != 0 {
		goto af
	}
	gl = i
ag:
	mV = m.G1
	if mV == 0 {
		E = j
		B = e
		J = f
		K = g
		L = h
		N = k
		F = d
		O = gl
		G = l
		P = c9
		Q = d3
		C = c
		R = n
		S = d4
		T = o
		U = aG
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto a
	}
	jd = gl
	d5 = c9
	d6 = d3
	d7 = d4
ah:
	mW = m.G1
	if mW != 0 {
		goto ai
	}
	d8 = c + 12
aj:
	mX = m.G1
	if base.B2i32(mX == 0)|base.B2i32(o == 3) != 0 {
		goto ak
	}
	ep = d8
al:
	oG = m.G1
	if oG == 0 {
		goto am
	}
	eq = ep
	jN = d5
	di = d6
	bC = d7
an:
	oI = m.G1
	if oI == 0 {
		goto ao
	}
	er = jN
ap:
	oL = m.G1
	if oL == 0 {
		goto aq
	}
	es = eq
	cs = er
ar:
	oM = m.G1
	if base.B2i32(oM == 0)|base.B2i32(o == 4) != 0 {
		goto as
	}
	gW = es
at:
	pw = m.G1
	if pw == 0 {
		goto au
	}
	km = gW
	eC = cs
av:
	py = m.G1
	if py != 0 {
		goto aw
	}
	eD = c + 12
ax:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(o == 5) != 0 {
		goto ay
	}
	eK = eD
az:
	qe = m.G1
	if qe == 0 {
		goto aA
	}
	g4 = j
	g5 = e
	g6 = f
	g7 = g
	eL = h
	eM = k
	g8 = d
	kG = eK
	g9 = l
	ha = eC
	hb = di
	hc = c
	hd = n
	he = bC
	hf = o
	hg = aG
	hh = p
	hi = q
	hj = r
	hk = s
	hl = t
	hm = u
aB:
	qg = m.G1
	if qg == 0 {
		goto aC
	}
	kH = kG
aD:
	cu = g4
	cv = g5
	cw = g6
	bU = g7
	cx = eL
	cy = eM
	cz = g8
	eN = kH
	cA = g9
	cB = ha
	bV = hb
	bv = hc
	cC = hd
	cD = he
	cE = hf
	cF = hg
	cG = hh
	cH = hi
	cI = hj
	cJ = hk
	cK = hl
	cL = hm
g:
	qh = m.G1
	if qh == 0 {
		goto aE
	}
	eO = eN
aF:
	qj = m.G1
	if base.B2i32(qj == 0)|base.B2i32(cE == 6) != 0 {
		goto aG
	}
	ho = eO
aH:
	qm = m.G1
	if qm == 0 {
		E = cu
		B = cv
		J = cw
		K = bU
		L = cx
		N = cy
		F = cz
		O = ho
		G = cA
		P = cB
		Q = bV
		C = bv
		R = cC
		S = cD
		T = cE
		U = cF
		V = cG
		W = cH
		X = cI
		Y = cJ
		Z = cK
		aa = cL
		goto a
	}
	do = cu
	bG = cv
	bH = cw
	cM = bU
	bW = cx
	dp = cy
	dq = cz
	dr = ho
	ds = cA
	bX = cB
	kI = bV
	bI = bv
	dt = cC
	du = cD
	dv = cE
	dw = cF
	dx = cG
	bY = cH
	dy = cI
	dz = cJ
	cN = cK
	dA = cL
aI:
	qn = m.G1
	if qn == 0 {
		goto aJ
	}
	eS = dr
	eT = kI
aK:
	qr = m.G1
	if base.B2i32(qr == 0)|base.B2i32(dv == 7) != 0 {
		goto aL
	}
	ht = eS
aM:
	qu = m.G1
	if qu == 0 {
		E = do
		B = bG
		J = bH
		K = cM
		L = bW
		N = dp
		F = dq
		O = ht
		G = ds
		P = bX
		Q = eT
		C = bI
		R = dt
		S = du
		T = dv
		U = dw
		V = dx
		W = bY
		X = dy
		Y = dz
		Z = cN
		aa = dA
		goto a
	}
	eU = do
	eV = bG
	eW = bH
	dC = cM
	eX = bW
	eY = dp
	eZ = dq
	kO = ht
	e0 = ds
	e1 = bX
	e2 = eT
	dD = bI
	e3 = dt
	e4 = du
	e5 = dv
	e6 = dw
	e7 = dx
	e8 = bY
	e9 = dy
	fa = dz
	fb = cN
	fc = dA
aN:
	qv = m.G1
	if qv != 0 {
		goto aO
	}
	fd = dD + 11
aP:
	qw = m.G1
	if base.B2i32(qw == 0)|base.B2i32(e5 == 8) != 0 {
		goto aQ
	}
	hu = fd
aR:
	qz = m.G1
	if qz == 0 {
		goto aS
	}
	fe = eU
	ff = eV
	fg = eW
	dE = dC
	fh = eX
	fi = eY
	fj = eZ
	kQ = hu
	fk = e0
	fl = e1
	fm = e2
	dF = dD
	dG = e3
	fn = e4
	fo = e5
	fp = e6
	fq = e7
	fr = e8
	fs = e9
	ft = fa
	fu = fb
	fv = fc
aT:
	qA = m.G1
	if qA != 0 {
		goto aU
	}
	fw = dF + 11
aV:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(fo == 9) != 0 {
		goto aW
	}
	kS = fw
aX:
	qE = m.G1
	if qE == 0 {
		goto aY
	}
	bZ = fe
	cO = ff
	cP = fg
	b0 = dE
	cQ = fh
	cR = fi
	cS = fj
	kU = kS
	bJ = fk
	b1 = fl
	cT = fm
	bK = dF
	cU = dG
	cV = fn
	cW = fo
	cX = fp
	cY = fq
	cZ = fr
	c0 = fs
	c1 = ft
	c2 = fu
	c3 = fv
aZ:
	qF = m.G1
	if qF != 0 {
		goto a0
	}
	fx = bK + 11
a1:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(cW == 10) != 0 {
		goto a2
	}
	kW = fx
a3:
	qJ = m.G1
	if qJ == 0 {
		goto a4
	}
	aC = bZ
	w = cO
	A = cP
	H = b0
	I = cQ
	az = cR
	ab = cS
	b2 = kW
	ac = bJ
	aI = b1
	hw = cT
	v = bK
	bL = cU
	hx = cV
	aD = cW
	bw = cX
	a2 = cY
	aE = cZ
	bx = c0
	aA = c1
	aF = c2
	aB = c3
a5:
	qK = m.G1
	if qK == 0 {
		goto a6
	}
	fy = hw
	dH = hx
a7:
	qO = m.G1
	if qO == 0 {
		goto a8
	}
	fz = b2
a9:
	qP = m.G1
	if qP == 0 {
		goto ba
	}
	kZ = fz
bb:
	by = kZ
	k0 = fy
	k1 = bL
	k2 = dH
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qQ = m.G1
	if qQ == 0 {
		goto bd
	}
	c5 = k0
	bM = k1
	fA = k2
be:
	qR = m.G1
	if qR == 0 {
		goto bf
	}
	dJ = by
	hz = c5
	hA = bM
	hB = fA
bg:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(aD == 11) != 0 {
		goto bh
	}
	dK = hz
bi:
	qV = m.G1
	if qV == 0 {
		goto bj
	}
	k6 = dK
	k7 = hA
bk:
	k8 = dJ
	c6 = k6
	hC = k7
	hD = hB
bl:
	qX = m.G1
	if qX == 0 {
		goto bm
	}
	la = k8
	lb = c6
bn:
	lc = la
	fG = lb
	hE = hC
	fH = hD
bo:
	qY = m.G1
	if qY == 0 {
		goto bp
	}
	fI = lc
bq:
	q0 = m.G1
	if base.B2i32(q0 == 0)|base.B2i32(aD == 12) != 0 {
		goto br
	}
	hF = fI
bs:
	q3 = m.G1
	if q3 == 0 {
		goto bt
	}
	hG = hF
	le = fG
	aV = hE
	lf = fH
bu:
	q4 = m.G1
	if q4 == 0 {
		goto bv
	}
	lh = hG
	li = lf
	lj = bw
	aW = a2
bw:
	c7 = lh
	lk = aI
	aR = le
	aS = li
	D = lj
	ll = bx
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = m.G1
	if q5 == 0 {
		goto by
	}
	aT = lk
	aM = ll
bz:
	q6 = m.G1
	if q6 == 0 {
		goto bA
	}
	fJ = c7
bB:
	q9 = m.G1
	if q9 == 0 {
		goto bC
	}
	fK = fJ
bD:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(aD == 13) != 0 {
		goto bE
	}
	lr = fK
bF:
	rd = m.G1
	if rd == 0 {
		goto bG
	}
	fL = lr
	dL = aT
bH:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(aD == 14) != 0 {
		goto bI
	}
	fM = fL
bJ:
	rh = m.G1
	if rh == 0 {
		goto bK
	}
	hH = fM
	hI = dL
bL:
	rj = m.G1
	if rj == 0 {
		goto bM
	}
	lu = hH
	lv = hI
bN:
	if aS != 0 {
		goto bO
	}
	lw = 1
bP:
	rk = m.G1
	if rk != 0 {
		goto bQ
	}
	lx = lw
bR:
	fN = lu
	dM = lv
	dN = aS
	dO = lx
p:
	rl = m.G1
	if rl == 0 {
		goto bS
	}
	hK = fN
	hL = aR
bT:
	rm = m.G1
	if rm == 0 {
		a3 = aC
		a4 = w
		a5 = A
		aX = H
		a6 = I
		a7 = az
		a8 = ab
		bN = hK
		a9 = ac
		ba = dM
		bb = hL
		aY = v
		bc = aV
		bd = dN
		be = aD
		bf = dO
		bg = aW
		bh = aE
		bi = aM
		bj = aA
		bk = aF
		bl = aB
		goto d
	}
	fO = hK
	fP = dM
	fQ = hL
	dP = aV
	fR = dN
	fS = dO
	dQ = aW
	fT = aM
h:
	rn = m.G1
	if rn == 0 {
		goto bU
	}
	lD = fO
	lE = fP
	lF = dQ
bV:
	a3 = aC
	a4 = w
	a5 = A
	aX = H
	a6 = I
	a7 = az
	a8 = ab
	bN = lD
	a9 = ac
	ba = lE
	bb = fQ
	aY = v
	bc = dP
	bd = fR
	be = aD
	bf = fS
	bg = lF
	bh = aE
	bi = fT
	bj = aA
	bk = aF
	bl = aB
d:
	ro = m.G1
	if ro != 0 {
		goto bW
	}
	fU = aY + 11
bX:
	rp = m.G1
	if base.B2i32(rp == 0)|base.B2i32(be == 15) != 0 {
		goto bY
	}
	hM = fU
bZ:
	rs = m.G1
	if rs == 0 {
		E = a3
		B = a4
		J = a5
		K = aX
		L = a6
		N = a7
		F = a8
		O = hM
		G = a9
		P = ba
		Q = bb
		C = aY
		R = bc
		S = bd
		T = be
		U = bf
		V = bg
		W = bh
		X = bi
		Y = bj
		Z = bk
		aa = bl
		goto a
	}
	hN = a3
	hO = a4
	hP = a5
	hQ = aX
	hR = a6
	hS = a7
	hT = a8
	hU = hM
	hV = a9
	hW = ba
	fV = bb
	fW = aY
	lH = bc
	hX = bd
	hY = be
	hZ = bf
	h0 = bg
	h1 = bh
	h2 = bi
	h3 = bj
	h4 = bk
	h5 = bl
b0:
	rt = m.G1
	if rt == 0 {
		goto b1
	}
	b3 = hN
	b4 = hO
	bm = hP
	bO = hQ
	bz = hR
	b5 = hS
	aU = hT
	b6 = hU
	b7 = hV
	bA = hW
	dR = fV
	bB = fW
	b8 = lH
	b9 = hX
	ca = hY
	cb = hZ
	cc = h0
	cd = h1
	ce = h2
	cf = h3
	cg = h4
	ch = h5
i:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(ca == 16) != 0 {
		goto b2
	}
	fX = dR
b3:
	rx = m.G1
	if rx == 0 {
		goto b4
	}
	E = b3
	B = b4
	J = bm
	K = bO
	L = bz
	N = b5
	F = aU
	O = b6
	G = b7
	P = bA
	Q = fX
	C = bB
	R = b8
	S = b9
	T = ca
	U = cb
	V = cc
	W = cd
	X = ce
	Y = cf
	Z = cg
	aa = ch
a:
	rA = m.G1
	if rA == 0 {
		goto b5
	}
	lJ = O
	lK = P
b6:
	lL = E
	lM = F
	lN = lJ
	lO = G
	lP = lK
	f0 = C
b7:
	rB = m.G1
	if rB == 0 {
		goto b8
	}
	ci = lM
	f1 = lP
	f2 = f0
j:
	rC = m.G1
	if rC == 0 {
		goto b9
	}
	lQ = f1
ca:
	aN = lQ
	aO = f2
c:
	rE = m.G1
	if rE == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU - 84
	lV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(x)))
	lX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	l9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(x)+24))
	mb = *(*int32)(unsafe.Add(a, uint32(x)+28))
	mc = *(*int32)(unsafe.Add(a, uint32(x)+32))
	md = *(*int32)(unsafe.Add(a, uint32(x)+36))
	me = *(*int32)(unsafe.Add(a, uint32(x)+40))
	mf = *(*int32)(unsafe.Add(a, uint32(x)+44))
	mg = *(*int32)(unsafe.Add(a, uint32(x)+48))
	mh = *(*int32)(unsafe.Add(a, uint32(x)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(x)+56))
	mj = *(*int32)(unsafe.Add(a, uint32(x)+60))
	mk = *(*int32)(unsafe.Add(a, uint32(x)+64))
	ml = *(*int32)(unsafe.Add(a, uint32(x)+68))
	mm = *(*int32)(unsafe.Add(a, uint32(x)+72))
	mn = *(*int32)(unsafe.Add(a, uint32(x)+76))
	mo = *(*int32)(unsafe.Add(a, uint32(x)+80))
	mp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f3 = lW
	dS = mp
	h7 = lX
	h8 = lY
	h9 = lZ
	ia = l9
	ib = ma
	dT = mb
	ic = mc
	id = md
	ie = me
	ig = mf
	ih = mg
	ii = mh
	ij = mi
	ik = mj
	il = mk
	im = ml
	in = mo
	io = mm
	ip = mn
	goto G
b:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = ay
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = at
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = av
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 84
	m.StepsLeft = b
	return 0
H:
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt - 4
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	iq = mw
	goto I
J:
	my = m.G0
	f4 = my - 16
	m.G0 = f4
	ir = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = ir
	is = 1
	it = 2
	iu = ir
	iv = f4
	iw = is
	ix = dT & it
	iy = dT & -3
	iz = dS - is
	iA = dS - it
	goto K
M:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	iS = base.B2i32(uint32(dU) <= uint32(dW))
	if uint32(dU) <= uint32(dW) {
		lL = f5
		lM = f6
		lN = dW
		lO = f7
		lP = iS
		f0 = dV
		goto b7
	}
	iT = dW
	iU = iS
	iV = 0
	goto N
P:
	m.StepsLeft = b - 1
	mB = Fn637(m, i, e, f)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = i
		al = l
		am = f8
		an = f9
		ao = c
		ap = n
		aq = dX
		ar = aK
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = 0
		goto b
	}
	cj = mB
	goto Q
R:
	if cj <= 0 {
		ci = d
		f1 = cj
		f2 = c
		goto j
	}
	dY = base.B2i32(cj != 1)
	goto S
T:
	if dY != 0 {
		b3 = j
		b4 = e
		bm = f
		bO = g
		bz = h
		b5 = k
		aU = d
		b6 = i
		b7 = l
		bA = cj
		dR = dY
		bB = c
		b8 = n
		b9 = dX
		ca = o
		cb = aK
		cc = p
		cd = q
		ce = r
		cf = s
		cg = t
		ch = u
		goto i
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	iX = base.I32_extend8_s(ga)
	iY = 0
	gb = base.B2i32(iY <= iX)
	if gb != iY {
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(iX)
		iZ = i + 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = iZ
		z = iZ
		bn = ga - 35
		bo = gb
		goto U
	}
	b3 = j
	b4 = e
	bm = f
	bO = g
	bz = h
	b5 = k
	aU = d
	b6 = i
	b7 = l
	bA = 1
	dR = ga
	bB = c
	b8 = n
	b9 = gb
	ca = o
	cb = aK
	cc = p
	cd = q
	ce = r
	cf = s
	cg = t
	ch = u
	goto i
V:
	switch bn {
	case 0:
		do = j
		bG = e
		bH = f
		cM = g
		bW = h
		dp = k
		dq = d
		dr = i
		ds = l
		bX = z
		kI = bn
		bI = c
		dt = n
		du = bo
		dv = o
		dw = aK
		dx = p
		bY = q
		dy = r
		dz = s
		cN = t
		dA = u
		goto aI
	default:
		a3 = j
		a4 = e
		a5 = f
		aX = g
		a6 = h
		a7 = k
		a8 = d
		bN = i
		a9 = l
		ba = z
		bb = bn
		aY = c
		bc = n
		bd = bo
		be = o
		bf = aK
		bg = p
		bh = q
		bi = r
		bj = s
		bk = t
		bl = u
		goto d
	case 5:
		aC = j
		w = e
		A = f
		H = g
		I = h
		az = k
		ab = d
		b2 = i
		ac = l
		aI = z
		hw = bn
		v = c
		bL = n
		hx = bo
		aD = o
		bw = aK
		a2 = p
		aE = q
		bx = r
		aA = s
		aF = t
		aB = u
		goto a5
	case 6:
		bZ = j
		cO = e
		cP = f
		b0 = g
		cQ = h
		cR = k
		cS = d
		kU = i
		bJ = l
		b1 = z
		cT = bn
		bK = c
		cU = n
		cV = bo
		cW = o
		cX = aK
		cY = p
		cZ = q
		c0 = r
		c1 = s
		c2 = t
		c3 = u
		goto aZ
	case 56:
		eU = j
		eV = e
		eW = f
		dC = g
		eX = h
		eY = k
		eZ = d
		kO = i
		e0 = l
		e1 = z
		e2 = bn
		dD = c
		e3 = n
		e4 = bo
		e5 = o
		e6 = aK
		e7 = p
		e8 = q
		e9 = r
		fa = s
		fb = t
		fc = u
		goto aN
	case 57:
	case 58:
		fe = j
		ff = e
		fg = f
		dE = g
		fh = h
		fi = k
		fj = d
		kQ = i
		fk = l
		fl = z
		fm = bn
		dF = c
		dG = n
		fn = bo
		fo = o
		fp = aK
		fq = p
		fr = q
		fs = r
		ft = s
		fu = t
		fv = u
		goto aT
	}
	i0 = base.B2i32(e != z)
	if i0 != 0 {
		gc = i0
		goto W
	}
	mG = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(mG)
	rO = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = rO
	rP = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = rP
	rQ = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(d))) = rQ
	aN = -1
	aO = c
	goto c
X:
	m.StepsLeft = b - 1
	mI = Fn637(m, z, e, f)
	a = m.M
	b = m.StepsLeft
	i1 = 1
	mJ = m.G1
	if mJ == i1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = i
		al = l
		am = z
		an = gc
		ao = c
		ap = n
		aq = bo
		ar = aK
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = i1
		goto b
	}
	ck = mI
	goto Y
Z:
	if ck <= 0 {
		ci = d
		f1 = z
		f2 = c
		goto j
	}
	i2 = base.B2i32(ck == 1)
	if i2 != 0 {
		i3 = i + 2
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = i3
		gd = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(gd)
		cl = gd
		cm = i3
		aG = gd - 48
		goto aa
	}
	b3 = j
	b4 = e
	bm = f
	bO = g
	bz = h
	b5 = k
	aU = d
	b6 = i
	b7 = l
	bA = ck + 1
	dR = ck
	bB = c
	b8 = n
	b9 = i2
	ca = o
	cb = aK
	cc = p
	cd = q
	ce = r
	cf = s
	cg = t
	ch = u
	goto i
ab:
	switch aG {
	case 0, 19, 29, 51, 72:
		jb = cl
		jc = cm
	case 1, 2, 3, 4, 5, 6, 7:
		goto cc
	default:
		cu = j
		cv = e
		cw = f
		bU = g
		cx = h
		cy = k
		cz = d
		eN = i
		cA = l
		cB = z
		bV = cl
		bv = c
		cC = n
		cD = cm
		cE = o
		cF = aG
		cG = p
		cH = q
		cI = r
		cJ = s
		cK = t
		cL = u
		goto g
	case 32, 64:
		g4 = j
		g5 = e
		g6 = f
		g7 = g
		eL = h
		eM = k
		g8 = d
		kG = i
		g9 = l
		ha = z
		hb = cl
		hc = c
		hd = n
		he = cm
		hf = o
		hg = aG
		hh = p
		hi = q
		hj = r
		hk = s
		hl = t
		hm = u
		goto aB
	case 69:
		eq = i
		jN = z
		di = cl
		bC = cm
		goto an
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	mO = *(*int32)(unsafe.Add(a, _consts[50]))
	d1 = base.B2i32(f != mO)
	gi = jb
	gj = jc
	goto ac
cc:
	i4 = e - z
	i5 = 3
	if uint32(i4) < uint32(i5) {
		goto ce
	}
	c8 = i5
cf:
	ge = c + 4
	gf = 0
	if c8 == gf {
		goto cg
	}
	i6 = c8
	dZ = z
	gg = gf
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if uint32((i7-56)&255) < 248 {
		gh = dZ
		d0 = gg
		goto q
	}
	i8 = (i7-48)&255 | gg<<3
	i9 = 1
	ja = i6 - i9
	if ja != 0 {
		i6 = ja
		dZ = dZ + i9
		gg = i8
		goto ch
	}
	gh = z + c8
	d0 = i8
q:
	*(*int32)(unsafe.Add(a, uint32(ge))) = gh - z
	mM = base.B2i32(127 < uint32(d0))
	if 127 < uint32(d0) {
		jb = c8
		jc = ge
		goto cd
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	cu = j
	cv = e
	cw = f
	bU = g
	cx = h
	cy = k
	cz = d
	eN = i
	cA = l
	cB = mM
	bV = mN
	bv = c
	cC = n
	cD = ge
	cE = o
	cF = aG
	cG = p
	cH = q
	cI = r
	cJ = s
	cK = t
	cL = u
	goto g
ce:
	c8 = i4
	goto cf
cg:
	gh = z
	d0 = gf
	goto q
ad:
	if d1 != 0 {
		jd = i
		d5 = d1
		d6 = gi
		d7 = gj
		goto ah
	}
	gk = -1
	m.StepsLeft = b - 1
	d2 = Fn3486(m, c+12, e, d)
	a = m.M
	b = m.StepsLeft
	mQ = base.B2i32(d2 == gk)
	if d2 == gk {
		aN = gk
		aO = c
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(d2)
	mR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c9 = mR - i
	d3 = d2
	d4 = mQ
	goto ae
af:
	m.StepsLeft = b - 1
	mT = Fn4020(m, g, i, c9)
	a = m.M
	b = m.StepsLeft
	mU = m.G1
	if mU == 1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = i
		al = l
		am = c9
		an = d3
		ao = c
		ap = n
		aq = d4
		ar = aG
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = 2
		goto b
	}
	gl = mT
	goto ag
ai:
	d8 = jd
	goto aj
ak:
	bP = 0
	mY = m.G1
	if mY == 2 {
		goto ci
	}
	da = e
	je = bP
	bQ = f
	jf = bP
	aH = d
	d9 = d8
	jg = bP
	ea = g
	jh = bP
	eb = h
	ji = bP
	jj = bP
cj:
	nf = m.G1
	if nf == 2 {
		goto ck
	}
	cn = bP
cl:
	nm = m.G1
	if nm == 0 {
		goto cm
	}
	gn = je
	bp = jf
	gp = jg
	co = jh
	bq = ji
	ed = jj
cn:
	np = m.G1
	if np == 0 {
		goto co
	}
	ee = gn
	gq = gp
cp:
	nq = m.G1
	if nq == 0 {
		goto cq
	}
	jm = gq
cr:
	gr = ee
	cp = jm
	jn = ed
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = m.G1
	if nr != 0 {
		goto ct
	}
	bR = cp + bq
cu:
	ns = m.G1
	jo = 0
	if base.B2i32(ns == jo)|base.B2i32(cn == jo) != 0 {
		goto cv
	}
	ef = gr
cw:
	nv = m.G1
	if nv == 0 {
		goto cx
	}
	js = ef
	jt = cp
cy:
	nx = m.G1
	if nx != 0 {
		goto cz
	}
	ju = co
cA:
	gs = js
	br = ju
	eh = bR
r:
	ny = m.G1
	if ny == 0 {
		goto cB
	}
	ei = da
	bS = gs
cC:
	nz = m.G1
	if base.B2i32(nz == 0)|base.B2i32(cn == 1) != 0 {
		goto cD
	}
	gt = ei
cE:
	nC = m.G1
	if nC == 0 {
		goto cF
	}
	gu = gt
cG:
	nE = m.G1
	if nE|gu == 0 {
		goto cH
	}
	gv = gu
	gw = eh
cI:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(cn == 2) != 0 {
		goto cJ
	}
	jx = gv
cK:
	nI = m.G1
	if nI == 0 {
		goto cL
	}
	jz = jx
	ek = gw
cM:
	nK = m.G1
	if nK == 0 {
		goto cN
	}
	el = jz
cO:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(cn == 3) != 0 {
		goto cP
	}
	jJ = el
cQ:
	op = m.G1
	if op != 0 {
		goto cR
	}
	gE = bp + 7
cS:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(cn == 4) != 0 {
		goto cT
	}
k:
	ot = m.G1
	if ot == 0 {
		goto cU
	}
	jL = bS
cV:
	dc = jL
f:
	ov = m.G1
	if ov == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	oF = m.G1
	if oF == 1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = d8
		al = l
		am = d5
		an = d6
		ao = c
		ap = n
		aq = d7
		ar = aG
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = 3
		goto b
	}
	ep = jM
	goto al
ci:
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 - 48
	m2 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	m4 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m6 = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m8 = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	m9 = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	na = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	nb = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	nc = *(*int32)(unsafe.Add(a, uint32(aP)+40))
	nd = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	ne = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	da = ne
	je = m9
	bQ = m4
	jf = na
	aH = m7
	d9 = m3
	jg = m8
	ea = m5
	jh = nd
	eb = m6
	ji = nb
	jj = nc
	goto cj
e:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = dh
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d9
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ea
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(aQ)+28)) = de
	*(*int32)(unsafe.Add(a, uint32(aQ)+32)) = bp
	*(*int32)(unsafe.Add(a, uint32(aQ)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(aQ)+40)) = dg
	*(*int32)(unsafe.Add(a, uint32(aQ)+44)) = co
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 48
	jM = 0
	goto s
ck:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	cn = nl
	goto cl
cm:
	nn = m.G0
	db = nn - 16
	m.G0 = db
	no = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = no
	ec = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	gm = db - (ec+15)&-16
	m.G0 = gm
	if ec != 0 {
		goto cX
	}
cY:
	m.StepsLeft = b - 1
	jk = Fn3486(m, db+12, da, aH)
	a = m.M
	b = m.StepsLeft
	jl = -1
	gn = jl
	bp = db
	gp = jk
	co = ec
	bq = gm
	ed = base.B2i32(jk == jl)
	goto cn
cX:
	base.MemoryFill(m, gm, int32(0), ec)
	goto cY
co:
	if ed != 0 {
		dc = gn
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(gp)
	ee = base.B2i32(co < 2)
	gq = 1
	goto cp
cq:
	if ee != 0 {
		gs = ee
		br = gq
		eh = ed
		goto r
	}
	jm = 1
	goto cr
ct:
	bR = jn
	goto cu
cv:
	m.StepsLeft = b - 1
	nt = Fn637(m, bq, bR, bQ)
	a = m.M
	b = m.StepsLeft
	nu = m.G1
	if nu == 1 {
		dd = da
		de = gr
		df = cp
		dg = bR
		dh = 0
		goto e
	}
	ef = nt
	goto cw
cx:
	nw = base.B2i32(-2 < ef)
	if -2 < ef {
		gs = nw
		br = cp
		eh = bR
		goto r
	}
	jp = -1
	m.StepsLeft = b - 1
	jq = Fn3486(m, bp+12, da, aH)
	a = m.M
	b = m.StepsLeft
	if jq == jp {
		dc = jp
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(jq)
	eg = cp + 1
	jr = base.B2i32(co != eg)
	if co != eg {
		gr = jr
		cp = eg
		jn = bR
		goto cs
	}
	js = jr
	jt = eg
	goto cy
cz:
	ju = jt
	goto cA
cB:
	ei = br + bq
	bS = -1
	goto cC
cD:
	m.StepsLeft = b - 1
	nA = Fn637(m, bq, ei, bQ)
	a = m.M
	b = m.StepsLeft
	jv = 1
	nB = m.G1
	if nB == jv {
		dd = ei
		de = bS
		df = br
		dg = eh
		dh = jv
		goto e
	}
	gt = nA
	goto cE
cF:
	if gt != -1 {
		gu = base.B2i32(1 < uint32(br))
		goto cG
	}
	nD = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(aH)+24)) = uint8(nD)
	rR = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = rR
	rS = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = rS
	rT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(aH))) = rT
	dc = bS
	goto f
cH:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	jw = base.B2i32(0 <= ej)
	if 0 <= ej {
		jz = jw
		ek = ej
		goto cM
	}
	gv = jw
	gw = ej
	goto cI
cJ:
	m.StepsLeft = b - 1
	nG = Fn4020(m, ea, bq, br)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		dd = gv
		de = bS
		df = br
		dg = gw
		dh = 2
		goto e
	}
	jx = nG
	goto cK
cL:
	jy = *(*int32)(unsafe.Add(a, uint32(eb)))
	if jy == 0 {
		goto cZ
	}
	if bQ == jy {
		goto k
	}
	nJ = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(aH)+40)) = nJ
	rU = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(aH)+32)) = rU
	rV = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = rV
	rW = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = rW
	rX = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = rX
	rY = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(aH))) = rY
	dc = -1
	goto f
cZ:
	*(*int32)(unsafe.Add(a, uint32(eb))) = bQ
	goto k
cN:
	*(*int32)(unsafe.Add(a, uint32(bp))) = ek
	el = bp + 7
	goto cO
cP:
	gx = 0
	nM = m.G1
	if nM == 2 {
		goto c0
	}
	bT = el
	em = 5
	gy = 16868943
	en = bp
	jA = gx
	jB = gx
c1:
	nX = m.G1
	if nX == 2 {
		goto c2
	}
	jC = gx
c3:
	n4 = m.G1
	if n4 == 0 {
		goto c4
	}
	eo = jA
	aL = jB
c5:
	n6 = m.G1
	if n6 == 0 {
		goto c6
	}
	gA = em
	gB = eo
c7:
	n8 = m.G1
	jH = 0
	if base.B2i32(n8 == jH)|base.B2i32(jC == jH) != 0 {
		goto c8
	}
	gC = gB
c9:
	ob = m.G1
	if ob == 0 {
		goto da
	}
db:
	gD = gC
t:
	oe = m.G1
	if oe == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oo = m.G1
	if oo == 1 {
		dd = el
		de = bS
		df = br
		dg = ek
		dh = 3
		goto e
	}
	jJ = jI
	goto cQ
c0:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 24
	nQ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(cq)))
	nS = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	nV = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(cq)+20))
	bT = nR
	em = nS
	gy = nT
	en = nU
	jA = nW
	jB = nV
	goto c1
dd:
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(og))) = 0
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 4
	ok = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ok)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bT
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(cr)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(cr)+20)) = gB
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 24
	jI = 0
	goto u
c2:
	nY = m.G2
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	*(*int32)(unsafe.Add(a, uint32(nY))) = n0 - 4
	n1 = m.G2
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	jC = n3
	goto c3
c4:
	n5 = m.G0
	jD = n5 - 32
	m.G0 = jD
	eo = base.B2i32(bT == 0)
	aL = jD
	goto c5
c6:
	if eo == 0 {
		goto de
	}
	jF = eo
df:
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bT
	n7 = 520
	*(*uint16)(unsafe.Add(a, uint32(aL)+12)) = uint16(n7)
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = 2337
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = jG
	if bT != 0 {
		goto dg
	}
	gz = jG
dh:
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = gz
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = gz
	gA = aL + 4
	gB = jF
	goto c7
de:
	jE = -1
	if em <= 0 {
		gD = jE
		goto t
	}
	jF = jE
	goto df
dg:
	gz = em - 1
	goto dh
c8:
	m.StepsLeft = b - 1
	n9 = Fn3926(m, gA, gy, en)
	a = m.M
	b = m.StepsLeft
	oa = m.G1
	if oa == 1 {
		goto dd
	}
	gC = n9
	goto c9
da:
	if bT == 0 {
		gD = gC
		goto t
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	od = 0
	*(*uint8)(unsafe.Add(a, uint32(oc))) = uint8(od)
	goto db
dc:
	m.G0 = aL + 32
	jI = gD
	goto u
cR:
	gE = jJ
	goto cS
cT:
	jK = 4
	m.StepsLeft = b - 1
	or = Fn4020(m, ea, gE, jK)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == 1 {
		dd = gE
		de = bS
		df = br
		dg = ek
		dh = jK
		goto e
	}
	goto k
cU:
	ou = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ou
	jL = 0
	goto cV
cW:
	m.G0 = bp + 16
	jM = dc
	goto s
am:
	oH = base.B2i32(ep == 0)
	if ep == 0 {
		E = j
		B = e
		J = f
		K = g
		L = h
		N = k
		F = d
		O = oH
		G = l
		P = d5
		Q = d6
		C = c
		R = n
		S = d7
		T = o
		U = aG
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto a
	}
	aN = -1
	aO = c
	goto c
ao:
	if e != bC {
		oK = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
		er = base.B2i32(oK != 123)
		goto ap
	}
	oJ = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(oJ)
	rZ = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = rZ
	r0 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r0
	r1 = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(d))) = r1
	aN = -1
	aO = c
	goto c
aq:
	if er != 0 {
		km = eq
		eC = er
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eq + 3
	es = c + 12
	cs = -1
	goto ar
as:
	ct = 0
	oN = m.G1
	if oN == 2 {
		goto di
	}
	a0 = e
	gF = h
	jO = ct
	jP = ct
	bs = d
	jQ = ct
	et = es
	jR = ct
	jS = ct
	gG = g
dj:
	o2 = m.G1
	if o2 == 2 {
		goto dk
	}
	jT = ct
dl:
	o9 = m.G1
	if o9 == 0 {
		goto dm
	}
	j2 = jO
	gN = jP
	gO = jQ
	j3 = jR
	dj = jS
dn:
	pc = m.G1
	if pc == 0 {
		goto do
	}
	gP = gO
dp:
	dk = j2
	ex = gN
	dl = j3
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = m.G1
	if base.B2i32(pd == 0)&base.B2i32(7 <= uint32(dl)) != 0 {
		goto dr
	}
	pe = m.G1
	j4 = 0
	if base.B2i32(pe == j4)|base.B2i32(jT == j4) != 0 {
		goto ds
	}
	gQ = ex
dt:
	ph = m.G1
	if ph == 0 {
		goto du
	}
	kf = dk
	kg = gQ
dv:
	pj = m.G1
	if pj == 0 {
		goto dw
	}
	kh = kg
dx:
	pk = m.G1
	if pk != 0 {
		goto dy
	}
	r5 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(bs)+13)) = r5
	r6 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = r6
	r7 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(bs))) = r7
	ki = -1
dz:
	eB = ki
l:
	pl = m.G1
	if pl == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	pv = m.G1
	if pv == 1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = es
		al = l
		am = cs
		an = di
		ao = c
		ap = n
		aq = bC
		ar = aG
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = 4
		goto b
	}
	gW = kj
	goto at
di:
	oO = m.G2
	oP = m.G2
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = oQ - 40
	oR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	oT = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	oV = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	oW = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(aZ)+24))
	oY = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	oZ = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	o0 = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	o1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = o1
	gF = oU
	jO = oX
	jP = oW
	bs = oV
	jQ = o0
	et = oS
	jR = oY
	jS = oZ
	gG = oT
	goto dj
dB:
	pm = m.G2
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = 0
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 4
	pr = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = et
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = ex
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = dk
	*(*int32)(unsafe.Add(a, uint32(a1)+28)) = dl
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = gP
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu + 40
	kj = 0
	goto v
dk:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 4
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	jT = o8
	goto dl
dm:
	pa = m.G0
	eu = pa - 16
	m.G0 = eu
	gH = *(*int32)(unsafe.Add(a, uint32(et)))
	if uint32(a0) <= uint32(gH) {
		bD = gH
		goto w
	}
	ev = gH
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = int32(*(*int8)(unsafe.Add(a, uint32(ev))))
	if base.B2i32(jU != 32)&base.B2i32(uint32(jU-14) < 4294967291) != 0 {
		bD = ev
		goto w
	}
	jV = ev + 1
	if jV != a0 {
		ev = jV
		goto dC
	}
	bD = a0
w:
	gI = a0 - bD
	gJ = 0
	if gI == gJ {
		goto dD
	}
	jW = gI
	ew = bD
	gK = gJ
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[64]))))
	if 15 < uint32(jX) {
		gL = ew
		gM = gK
		goto x
	}
	jY = 1
	jZ = gK<<4 | jX
	j0 = jW - jY
	if j0 != 0 {
		jW = j0
		ew = ew + jY
		gK = jZ
		goto dE
	}
	gL = bD + gI
	gM = jZ
x:
	*(*int32)(unsafe.Add(a, uint32(eu+12))) = gL - bD
	j1 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	j2 = bD
	gN = gM
	gO = base.B2i32(j1 == 0)
	j3 = j1
	dj = eu
	goto dn
dD:
	gL = bD
	gM = gJ
	goto x
do:
	if gO != 0 {
		kh = gN
		goto dx
	}
	gP = 0 - a0
	goto dp
dr:
	r2 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(bs)+14)) = r2
	r3 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = r3
	r4 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(bs))) = r4
	eB = -1
	goto l
ds:
	m.StepsLeft = b - 1
	pf = Fn3487(m, ex, gG, gF, bs)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		goto dB
	}
	gQ = pf
	goto dt
du:
	if gQ != 0 {
		eB = -1
		goto l
	}
	gR = dk + dl
	if uint32(a0) <= uint32(gR) {
		goto dF
	}
	j5 = gP + dl + dk
	ey = gR
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(ey))))
	if j6 == 32 {
		goto y
	}
	if 4294967291 <= uint32(j6-14) {
		goto y
	}
	bt = ey
z:
	gS = a0 - bt
	gT = 0
	if gS == gT {
		goto dH
	}
	j9 = gS
	ez = bt
	gU = gT
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+uint32(_consts[64]))))
	if 15 < uint32(ka) {
		gV = ez
		eA = gU
		goto A
	}
	kb = 1
	kc = gU<<4 | ka
	kd = j9 - kb
	if kd != 0 {
		j9 = kd
		ez = ez + kb
		gU = kc
		goto dI
	}
	gV = bt + gS
	eA = kc
A:
	*(*int32)(unsafe.Add(a, uint32(dj+12))) = gV - bt
	ke = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if ke != 0 {
		dk = bt
		ex = eA
		dl = ke
		goto dq
	}
	kf = bt
	kg = eA
	goto dv
dF:
	bt = gR
	goto z
dJ:
	bt = a0
	goto z
y:
	j7 = 1
	j8 = j5 + j7
	if j8 != 0 {
		j5 = j8
		ey = ey + j7
		goto dG
	}
	goto dJ
dH:
	gV = bt
	eA = gT
	goto A
dw:
	*(*int32)(unsafe.Add(a, uint32(et))) = kf
	eB = 0
	goto l
dy:
	ki = kh
	goto dz
dA:
	m.G0 = dj + 16
	kj = eB
	goto v
au:
	if gW != 0 {
		aN = cs
		aO = c
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != gX {
		goto dK
	}
dL:
	r8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+13)) = r8
	r9 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r9
	sa = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d))) = sa
	aN = cs
	aO = c
	goto c
dK:
	kk = gX + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kk
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	px = base.B2i32(kl == 125)
	if kl == 125 {
		E = j
		B = e
		J = f
		K = g
		L = h
		N = k
		F = d
		O = px
		G = l
		P = cs
		Q = kk
		C = c
		R = n
		S = bC
		T = o
		U = aG
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto a
	}
	goto dL
aw:
	eD = km
	goto ax
ay:
	eE = 0
	pA = m.G1
	if pA == 2 {
		goto dM
	}
	eF = g
	kn = eE
	gY = h
	ko = eE
	kp = eE
	gZ = e
	bu = d
	eG = eD
dN:
	pN = m.G1
	if pN == 2 {
		goto dO
	}
	kq = eE
dP:
	pU = m.G1
	if pU == 0 {
		goto dQ
	}
	dm = kn
	dn = ko
	g0 = kp
	g1 = gZ
dR:
	pW = m.G1
	if pW == 0 {
		goto dS
	}
	g3 = dn
	eI = g1
dT:
	pZ = m.G1
	kC = 0
	if base.B2i32(pZ == kC)|base.B2i32(kq == kC) != 0 {
		goto dU
	}
	kD = eF
dV:
	p2 = m.G1
	if p2 == 0 {
		goto dW
	}
	kE = eI
dX:
	eJ = kE
m:
	p3 = m.G1
	if p3 == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qd = m.G1
	if qd == 1 {
		ad = j
		ae = e
		af = f
		ag = g
		ah = h
		ai = k
		aj = d
		ak = eD
		al = l
		am = eC
		an = di
		ao = c
		ap = n
		aq = bC
		ar = aG
		as = p
		at = q
		au = r
		av = s
		aw = t
		ax = u
		ay = 5
		goto b
	}
	eK = kF
	goto az
dM:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 32
	pE = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(bE)))
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	pM = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	eF = pH
	kn = pK
	gY = pI
	ko = pL
	kp = pM
	gZ = pG
	bu = pJ
	eG = pF
	goto dN
dZ:
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p5))) = 0
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 4
	p9 = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = eG
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = g3
	*(*int32)(unsafe.Add(a, uint32(bF)+28)) = g0
	qa = m.G2
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qa))) = qc + 32
	kF = 0
	goto B
dO:
	pO = m.G2
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pQ - 4
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	kq = pT
	goto dP
dQ:
	pV = m.G0
	kr = pV - 16
	m.G0 = kr
	ks = *(*int32)(unsafe.Add(a, uint32(eG)))
	kt = ks + 4
	dm = kr
	dn = ks
	g0 = kt
	g1 = base.B2i32(uint32(kt) <= uint32(gZ))
	goto dR
dS:
	if g1 == 0 {
		goto d0
	}
	ku = 4
	kv = ku
	eH = dn
	g2 = 0
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(pX)+uint32(_consts[64]))))
	if 15 < uint32(kw) {
		kA = eH
		kB = g2
		goto d2
	}
	kx = 1
	ky = g2<<4 | kw
	kz = kv - kx
	if kz != 0 {
		kv = kz
		eH = eH + kx
		g2 = ky
		goto d1
	}
	kA = dn + ku
	kB = ky
d2:
	*(*int32)(unsafe.Add(a, uint32(dm+12))) = kA - dn
	pY = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	if pY != 4 {
		goto d3
	}
	g3 = kB
	eI = -1
	goto dT
d0:
	sb = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(bu)+15)) = sb
	sc = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = sc
	sd = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(bu))) = sd
	eJ = -1
	goto m
d3:
	se = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(bu)+15)) = se
	sf = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = sf
	sg = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(bu))) = sg
	eJ = -1
	goto m
dU:
	m.StepsLeft = b - 1
	p0 = Fn3487(m, g3, eF, gY, bu)
	a = m.M
	b = m.StepsLeft
	p1 = m.G1
	if p1 == 1 {
		goto dZ
	}
	kD = p0
	goto dV
dW:
	if kD != 0 {
		eJ = eI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = g0
	kE = 0
	goto dX
dY:
	m.G0 = dm + 16
	kF = eJ
	goto B
aA:
	qf = base.B2i32(eK == 0)
	if eK == 0 {
		E = j
		B = e
		J = f
		K = g
		L = h
		N = k
		F = d
		O = qf
		G = l
		P = eC
		Q = di
		C = c
		R = n
		S = bC
		T = o
		U = aG
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto a
	}
	aN = -1
	aO = c
	goto c
aC:
	hn = *(*int32)(unsafe.Add(a, uint32(eL)))
	if hn != 0 {
		cu = g4
		cv = g5
		cw = g6
		bU = g7
		cx = eL
		cy = eM
		cz = g8
		eN = hn
		cA = g9
		cB = ha
		bV = hb
		bv = hc
		cC = hd
		cD = he
		cE = hf
		cF = hg
		cG = hh
		cH = hi
		cI = hj
		cJ = hk
		cK = hl
		cL = hm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = 1
	kH = hn
	goto aD
aE:
	*(*uint8)(unsafe.Add(a, uint32(bv)+10)) = uint8(bV)
	qi = 92
	*(*uint8)(unsafe.Add(a, uint32(bv)+9)) = uint8(qi)
	eO = bv + 9
	goto aF
aG:
	m.StepsLeft = b - 1
	qk = Fn4020(m, bU, eO, 2)
	a = m.M
	b = m.StepsLeft
	ql = m.G1
	if ql == 1 {
		ad = cu
		ae = cv
		af = cw
		ag = bU
		ah = cx
		ai = cy
		aj = cz
		ak = eO
		al = cA
		am = cB
		an = bV
		ao = bv
		ap = cC
		aq = cD
		ar = cF
		as = cG
		at = cH
		au = cI
		av = cJ
		aw = cK
		ax = cL
		ay = 6
		goto b
	}
	ho = qk
	goto aH
aJ:
	qo = base.B2i32(bY == 0)
	if bY == 0 {
		goto C
	}
	if dt != 0 {
		goto C
	}
	qp = base.B2i32(uint32(bG) <= uint32(bX))
	if uint32(bG) <= uint32(bX) {
		hr = dr
		eR = bX
		hs = qp
		goto D
	}
	eP = dr + 2
	hp = cN - dr
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(eP-1))))
	*(*uint8)(unsafe.Add(a, uint32(bI)+11)) = uint8(dB)
	if dB == 10 {
		hr = dB
		eR = eP
		hs = hp
		goto D
	}
	qq = base.B2i32(0 <= base.I32_extend8_s(dB))
	if 0 <= base.I32_extend8_s(dB) {
		eQ = qq
		goto n
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if kJ != 0 {
		eQ = kJ
		goto n
	}
	kK = *(*int32)(unsafe.Add(a, _consts[71]))
	kL = base.B2i32(bH != kK)
	if bH != kK {
		eQ = kL
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = bH
	eQ = kL
n:
	kM = 1
	hq = hp - kM
	if hq != 0 {
		eP = eP + kM
		hp = hq
		goto d4
	}
	hr = eQ
	eR = bG
	hs = hq
D:
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = eR
	E = do
	B = bG
	J = bH
	K = cM
	L = bW
	N = dp
	F = dq
	O = hr
	G = ds
	P = eR
	Q = hs
	C = bI
	R = 0
	S = du
	T = dv
	U = dw
	V = dx
	W = bY
	X = dy
	Y = dz
	Z = cN
	aa = dA
	goto a
C:
	eS = bI + 11
	eT = qo
	goto aK
aL:
	kN = 1
	m.StepsLeft = b - 1
	qs = Fn4020(m, cM, eS, kN)
	a = m.M
	b = m.StepsLeft
	qt = m.G1
	if qt == kN {
		ad = do
		ae = bG
		af = bH
		ag = cM
		ah = bW
		ai = dp
		aj = dq
		ak = eS
		al = ds
		am = bX
		an = eT
		ao = bI
		ap = dt
		aq = du
		ar = dw
		as = dx
		at = bY
		au = dy
		av = dz
		aw = cN
		ax = dA
		ay = 7
		goto b
	}
	ht = qs
	goto aM
aO:
	fd = kO
	goto aP
aQ:
	kP = 1
	m.StepsLeft = b - 1
	qx = Fn4020(m, dC, fd, kP)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == kP {
		ad = eU
		ae = eV
		af = eW
		ag = dC
		ah = eX
		ai = eY
		aj = eZ
		ak = fd
		al = e0
		am = e1
		an = e2
		ao = dD
		ap = e3
		aq = e4
		ar = e6
		as = e7
		at = e8
		au = e9
		av = fa
		aw = fb
		ax = fc
		ay = 8
		goto b
	}
	hu = qx
	goto aR
aS:
	E = eU
	B = eV
	J = eW
	K = dC
	L = eX
	N = eY
	F = eZ
	O = hu
	G = e0
	P = e1
	Q = e2
	C = dD
	R = e3 + 1
	S = e4
	T = e5
	U = e6
	V = e7
	W = e8
	X = e9
	Y = fa
	Z = fb
	aa = fc
	goto a
aU:
	fw = kQ
	goto aV
aW:
	kR = 1
	m.StepsLeft = b - 1
	qC = Fn4020(m, dE, fw, kR)
	a = m.M
	b = m.StepsLeft
	qD = m.G1
	if qD == kR {
		ad = fe
		ae = ff
		af = fg
		ag = dE
		ah = fh
		ai = fi
		aj = fj
		ak = fw
		al = fk
		am = fl
		an = fm
		ao = dF
		ap = dG
		aq = fn
		ar = fp
		as = fq
		at = fr
		au = fs
		av = ft
		aw = fu
		ax = fv
		ay = 9
		goto b
	}
	kS = qC
	goto aX
aY:
	kT = base.B2i32(dG != 0)
	E = fe
	B = ff
	J = fg
	K = dE
	L = fh
	N = fi
	F = fj
	O = kT
	G = fk
	P = fl
	Q = fm
	C = dF
	R = dG - kT
	S = fn
	T = fo
	U = fp
	V = fq
	W = fr
	X = fs
	Y = ft
	Z = fu
	aa = fv
	goto a
a0:
	fx = kU
	goto a1
a2:
	kV = 1
	m.StepsLeft = b - 1
	qH = Fn4020(m, b0, fx, kV)
	a = m.M
	b = m.StepsLeft
	qI = m.G1
	if qI == kV {
		ad = bZ
		ae = cO
		af = cP
		ag = b0
		ah = cQ
		ai = cR
		aj = cS
		ak = fx
		al = bJ
		am = b1
		an = cT
		ao = bK
		ap = cU
		aq = cV
		ar = cX
		as = cY
		at = cZ
		au = c0
		av = c1
		aw = c2
		ax = c3
		ay = 10
		goto b
	}
	kW = qH
	goto a3
a4:
	hv = base.B2i32(bJ == 0)
	if bJ == 0 {
		E = bZ
		B = cO
		J = cP
		K = b0
		L = cQ
		N = cR
		F = cS
		O = hv
		G = bJ
		P = b1
		Q = cT
		C = bK
		R = cU
		S = cV
		T = cW
		U = cX
		V = cY
		W = cZ
		X = c0
		Y = c1
		Z = c2
		aa = c3
		goto a
	}
	if cU != 0 {
		E = bZ
		B = cO
		J = cP
		K = b0
		L = cQ
		N = cR
		F = cS
		O = hv
		G = bJ
		P = b1
		Q = cT
		C = bK
		R = cU
		S = cV
		T = cW
		U = cX
		V = cY
		W = cZ
		X = c0
		Y = c1
		Z = c2
		aa = c3
		goto a
	}
	kX = cY - 1
	if kX != 0 {
		E = bZ
		B = cO
		J = cP
		K = b0
		L = cQ
		N = cR
		F = cS
		O = hv
		G = bJ
		P = b1
		Q = cT
		C = bK
		R = 0
		S = cV
		T = cW
		U = cX
		V = kX
		W = cZ
		X = c0
		Y = c1
		Z = c2
		aa = c3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1
	aN = 0
	aO = bK
	goto c
a6:
	if bL != 0 {
		fO = b2
		fP = aI
		fQ = hw
		dP = bL
		fR = hx
		fS = bw
		dQ = a2
		fT = bx
		goto h
	}
	c4 = b2 + 2
	qL = base.B2i32(uint32(w) <= uint32(c4))
	if uint32(w) <= uint32(c4) {
		fO = b2
		fP = aI
		fQ = c4
		dP = bL
		fR = qL
		fS = bw
		dQ = a2
		fT = bx
		goto h
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	qM = base.B2i32(kY != 63)
	if kY != 63 {
		fO = b2
		fP = aI
		fQ = c4
		dP = bL
		fR = qM
		fS = bw
		dQ = a2
		fT = bx
		goto h
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	fy = c4
	dH = base.B2i32(qN != 35)
	goto a7
a8:
	if dH != 0 {
		hG = b2
		le = fy
		aV = bL
		lf = dH
		goto bu
	}
	fz = base.B2i32(uint32(w) <= uint32(aI))
	goto a9
ba:
	if fz != 0 {
		lc = fz
		fG = fy
		hE = bL
		fH = dH
		goto bo
	}
	kZ = aI
	goto bb
bd:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(hy)
	c5 = by + 1
	bM = hy
	fA = base.B2i32(hy != 92)
	goto be
bf:
	if fA == 0 {
		goto d5
	}
	dI = base.B2i32(bM == 41)
	if bM == 41 {
		hN = aC
		hO = w
		hP = A
		hQ = H
		hR = I
		hS = az
		hT = ab
		hU = by
		hV = ac
		hW = aI
		fV = c5
		fW = v
		lH = bM
		hX = dI
		hY = aD
		hZ = bw
		h0 = a2
		h1 = aE
		h2 = bx
		h3 = aA
		h4 = aF
		h5 = aB
		goto b0
	}
	fB = base.B2i32(0 <= base.I32_extend8_s(bM))
	if 0 <= base.I32_extend8_s(bM) {
		k8 = by
		c6 = c5
		hC = fB
		hD = dI
		goto bl
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if k3 != 0 {
		fC = by
		fD = k3
		fE = fB
		fF = dI
		goto o
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[71]))
	k5 = base.B2i32(A != k4)
	if A != k4 {
		fC = by
		fD = k5
		fE = fB
		fF = dI
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = A
	fC = by
	fD = k5
	fE = fB
	fF = dI
o:
	dJ = fC
	hz = fD
	hA = fE
	hB = fF
	goto bg
d5:
	fC = c5
	fD = c5
	fE = bM
	fF = fA
	goto o
bh:
	m.StepsLeft = b - 1
	qT = Fn637(m, dJ, w, A)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		ad = aC
		ae = w
		af = A
		ag = H
		ah = I
		ai = az
		aj = ab
		ak = dJ
		al = ac
		am = aI
		an = hz
		ao = v
		ap = hA
		aq = hB
		ar = bw
		as = a2
		at = aE
		au = bx
		av = aA
		aw = aF
		ax = aB
		ay = 11
		goto b
	}
	dK = qT
	goto bi
bj:
	qW = base.B2i32(dK <= 0)
	if dK <= 0 {
		ci = ab
		f1 = aI
		f2 = v
		goto j
	}
	k6 = dJ + dK
	k7 = qW
	goto bk
bm:
	k9 = base.B2i32(uint32(c6) < uint32(w))
	if uint32(c6) < uint32(w) {
		by = c6
		k0 = k9
		k1 = hC
		k2 = hD
		goto bc
	}
	la = c6
	lb = k9
	goto bn
bp:
	qZ = 40
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(qZ)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aI
	fI = v + 11
	goto bq
br:
	ld = 1
	m.StepsLeft = b - 1
	q1 = Fn4020(m, H, fI, ld)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == ld {
		ad = aC
		ae = w
		af = A
		ag = H
		ah = I
		ai = az
		aj = ab
		ak = fI
		al = ac
		am = aI
		an = fG
		ao = v
		ap = hE
		aq = fH
		ar = bw
		as = a2
		at = aE
		au = bx
		av = aA
		aw = aF
		ax = aB
		ay = 12
		goto b
	}
	hF = q1
	goto bs
bt:
	E = aC
	B = w
	J = A
	K = H
	L = I
	N = az
	F = ab
	O = hF
	G = ac
	P = aI
	Q = fG
	C = v
	R = 0
	S = fH
	T = aD
	U = bw
	V = a2
	W = aE
	X = bx
	Y = aA
	Z = aF
	aa = aB
	goto a
bv:
	lg = 0
	lh = aB - hG
	li = lg
	lj = lg
	aW = ac + a2
	goto bw
by:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = lm
	aM = lm - 41
	goto bz
bA:
	switch aM {
	case 0, 17:
	default:
		a3 = aC
		a4 = w
		a5 = A
		aX = H
		a6 = I
		a7 = az
		a8 = ab
		bN = c7
		a9 = ac
		ba = aT
		bb = aR
		aY = v
		bc = aV
		bd = aS
		be = aD
		bf = D
		bg = aW
		bh = aE
		bi = aM
		bj = aA
		bk = aF
		bl = aB
		goto d
	case 4:
		goto d6
	case 56, 59, 64, 68, 76:
		fN = c7
		dM = aT
		dN = aS
		dO = D
		goto p
	case 79:
		lu = c7
		lv = aT
		goto bN
	}
	q7 = base.B2i32(D == 0)
	if D == 0 {
		a3 = aC
		a4 = w
		a5 = A
		aX = H
		a6 = I
		a7 = az
		a8 = ab
		bN = q7
		a9 = ac
		ba = aT
		bb = aR
		aY = v
		bc = aV
		bd = aS
		be = aD
		bf = D
		bg = aW
		bh = aE
		bi = aM
		bj = aA
		bk = aF
		bl = aB
		goto d
	}
	q8 = base.B2i32(D != -1)
	if D != -1 {
		goto E
	}
	if aE != 0 {
		goto E
	}
	a3 = aC
	a4 = w
	a5 = A
	aX = H
	a6 = I
	a7 = az
	a8 = ab
	bN = q8
	a9 = ac
	ba = aT
	bb = aR
	aY = v
	bc = aV
	bd = aS
	be = aD
	bf = D
	bg = aW
	bh = 0
	bi = aM
	bj = aA
	bk = aF
	bl = aB
	goto d
d6:
	fN = c7
	dM = aT
	dN = 1
	dO = D
	goto p
E:
	ln = 1
	lo = base.B2i32(D != ln)
	if aE != 0 {
		goto d7
	}
	lp = ln
d8:
	if lp == 0 {
		a3 = aC
		a4 = w
		a5 = A
		aX = H
		a6 = I
		a7 = az
		a8 = ab
		bN = lo
		a9 = ac
		ba = aT
		bb = aR
		aY = v
		bc = aV
		bd = aS
		be = aD
		bf = D
		bg = aW
		bh = aE
		bi = aM
		bj = aA
		bk = aF
		bl = aB
		goto d
	}
	fJ = base.B2i32(aT != 58)
	goto bB
d7:
	lp = lo
	goto d8
bC:
	if fJ != 0 {
		hH = fJ
		hI = aT
		goto bL
	}
	fK = v + 11
	goto bD
bE:
	lq = 1
	m.StepsLeft = b - 1
	rb = Fn4020(m, H, fK, lq)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == lq {
		ad = aC
		ae = w
		af = A
		ag = H
		ah = I
		ai = az
		aj = ab
		ak = fK
		al = ac
		am = aT
		an = aR
		ao = v
		ap = aV
		aq = aS
		ar = D
		as = aW
		at = aE
		au = aM
		av = aA
		aw = aF
		ax = aB
		ay = 13
		goto b
	}
	lr = rb
	goto bF
bG:
	if D == 1 {
		goto d9
	}
	ls = 0
ea:
	fL = v + 12
	dL = aA | ls
	goto bH
d9:
	ls = 2
	goto ea
bI:
	lt = 1
	m.StepsLeft = b - 1
	rf = Fn3391(m, fL, w, A, H, I, az, ab, dL, lt)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == lt {
		ad = aC
		ae = w
		af = A
		ag = H
		ah = I
		ai = az
		aj = ab
		ak = fL
		al = ac
		am = dL
		an = aR
		ao = v
		ap = aV
		aq = aS
		ar = D
		as = aW
		at = aE
		au = aM
		av = aA
		aw = aF
		ax = aB
		ay = 14
		goto b
	}
	fM = rf
	goto bJ
bK:
	ri = base.B2i32(0 <= fM)
	if 0 <= fM {
		f5 = aC
		dU = w
		iB = A
		iC = H
		iD = I
		iE = az
		f6 = ab
		iF = ri
		f7 = ac
		iG = dL
		iH = aR
		dV = v
		iI = aV
		iJ = aS
		iK = aD
		iL = D
		iM = aW
		iN = aE
		iO = aM
		iP = aA
		iQ = aF
		iR = aB
		goto L
	}
	aN = -1
	aO = v
	goto c
bM:
	a3 = aC
	a4 = w
	a5 = A
	aX = H
	a6 = I
	a7 = az
	a8 = ab
	bN = hH
	a9 = ac
	ba = hI
	bb = aR
	aY = v
	bc = aV
	bd = aS
	be = aD
	bf = D
	bg = aW
	bh = base.B2i32(D == 1)
	bi = aM
	bj = aA
	bk = aF
	bl = aB
	goto d
bO:
	lw = -1
	goto bP
bQ:
	lx = D
	goto bR
bS:
	ly = 1
	lz = aR + ly
	hJ = fN - ly
	if hJ != 0 {
		c7 = hJ
		lk = dM
		aR = lz
		aS = dN
		D = dO
		ll = aM
		goto bx
	}
	hK = hJ
	hL = lz
	goto bT
bU:
	lA = 0
	lB = base.B2i32(dP == lA)
	lC = lB & base.B2i32(ac != lA)
	lD = lC
	lE = lB
	lF = dQ + lC
	goto bV
bW:
	fU = bN
	goto bX
bY:
	lG = 1
	m.StepsLeft = b - 1
	rq = Fn4020(m, aX, fU, lG)
	a = m.M
	b = m.StepsLeft
	rr = m.G1
	if rr == lG {
		ad = a3
		ae = a4
		af = a5
		ag = aX
		ah = a6
		ai = a7
		aj = a8
		ak = fU
		al = a9
		am = ba
		an = bb
		ao = aY
		ap = bc
		aq = bd
		ar = bf
		as = bg
		at = bh
		au = bi
		av = bj
		aw = bk
		ax = bl
		ay = 15
		goto b
	}
	hM = rq
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = fV
	E = hN
	B = hO
	J = hP
	K = hQ
	L = hR
	N = hS
	F = hT
	O = hU
	G = hV
	P = hW
	Q = fV
	C = fW
	R = 0
	S = hX
	T = hY
	U = hZ
	V = h0
	W = h1
	X = h2
	Y = h3
	Z = h4
	aa = h5
	goto a
b2:
	m.StepsLeft = b - 1
	rv = Fn4020(m, bO, b6, bA)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		ad = b3
		ae = b4
		af = bm
		ag = bO
		ah = bz
		ai = b5
		aj = aU
		ak = b6
		al = b7
		am = bA
		an = dR
		ao = bB
		ap = b8
		aq = b9
		ar = cb
		as = cc
		at = cd
		au = ce
		av = cf
		aw = cg
		ax = ch
		ay = 16
		goto b
	}
	fX = rv
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = b6 + bA
	fY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if fY == 0 {
		goto eb
	}
	ry = base.B2i32(bm == fY)
	if bm == fY {
		E = b3
		B = b4
		J = bm
		K = bO
		L = bz
		N = b5
		F = aU
		O = ry
		G = b7
		P = bA
		Q = fX
		C = bB
		R = b8
		S = b9
		T = ca
		U = cb
		V = cc
		W = cd
		X = ce
		Y = cf
		Z = cg
		aa = ch
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(aU)+32)) = rz
	sh = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = sh
	si = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = si
	sj = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = sj
	sk = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(aU))) = sk
	aN = -1
	aO = bB
	goto c
eb:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bm
	E = b3
	B = b4
	J = bm
	K = bO
	L = bz
	N = b5
	F = aU
	O = fY
	G = b7
	P = bA
	Q = fX
	C = bB
	R = b8
	S = b9
	T = ca
	U = cb
	V = cc
	W = cd
	X = ce
	Y = cf
	Z = cg
	aa = ch
	goto a
b5:
	fZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lI = base.B2i32(uint32(fZ) < uint32(B))
	if uint32(fZ) < uint32(B) {
		j = E
		e = B
		f = J
		g = K
		h = L
		k = N
		d = F
		i = fZ
		l = G
		f8 = lI
		f9 = Q
		c = C
		n = R
		dX = S
		o = T
		aK = U
		p = V
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		goto O
	}
	lJ = fZ
	lK = lI
	goto b6
b8:
	h6 = 0
	if lO == h6 {
		aN = h6
		aO = f0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = lN
	aN = h6
	aO = f0
	goto c
b9:
	rD = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ci)+24)) = rD
	sl = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(ci)+16)) = sl
	sm = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = sm
	sn = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(ci))) = sn
	lQ = -1
	goto ca
cb:
	m.G0 = aO + 16
	m.StepsLeft = b
	return aN
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, q7, q8, q9, ra, rb, W, rc, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA int32
	var bp, de, a4, l9, jA, ab, ac, ma, aw, V, jB, mb, ad, jC, P, df int32
	var ae, T, dg, Q, U, mc, aU, k, l, rB, rC, rD, rE, rF, rG, rH int32
	var j, rI, rJ, md, me, rK, rL, rM, es, R, et, g, rN, mf, rO, bL int32
	var eu, mg, mh, rP, ev, dh, cC, jD, mi, mj, ew, bA, aV, aW, aX, aY int32
	var aQ, rQ, rR, mk, rS, rT, ml, aL, rU, jE, mm, mn, rV, rW, cD, bq int32
	var rX, rY, jF, rZ, r0, r1, r2, r3, mo, r4, r5, ex, mp, r6, r7, r8 int32
	var r9, sa, sb, sc, mq, sd, se, jG, sf, mr, sg, sh, ms, si, sj, sk int32
	var sl, sm, sn, so, mt, sp, sq, sr, mu, mv, ss, jH, st, b8, su, sv int32
	var ey, sw, sx, sy, di, sz, sA, b9, mw, sB, sC, sD, jI, sE, dj, sF int32
	var sG, mx, sH, sI, jJ, sJ, dk, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var sK, sL, sM, eI, eJ, c, dl, af, aM, aN, f, Y, e, sN, sO, my int32
	var mz, eK, ba, sP, mA, sQ, sR, sS, mB, eL, sT, jK, mC, sU, sV, jL int32
	var eM, bb, n, sW, eN, sX, mD, mE, mF, mG, jM, sY, sZ, s0, cE, s1 int32
	var mH, jN, jO, s2, s3, s4, dm, s5, s6, mI, mJ, mK, mL, mM, jP, jQ int32
	var s7, s8, s9, mN, mO, ta, dn, mP, eO, do, ca, tb, mQ, mR, mS, jR int32
	var eP, tc, td, te, dp, tf, tg, eQ, th, ti, tj, eR, eS, tk, mT, tl int32
	var dq, bc, as, tm, tn, dr, to, mU, tp, jS, tq, tr, ts, tt, tu, mV int32
	var tv, tw, ds, mW, tx, ty, tz, tA, tB, tC, tD, mX, tE, mY, mZ, jT int32
	var tF, jU, m0, tG, tH, m1, tI, eT, tJ, m2, m3, tK, tL, m4, tM, m5 int32
	var tN, tO, tP, tQ, tR, tS, tT, m6, tU, tV, tW, m7, tX, m8, tY, m9 int32
	var tZ, jV, eU, bM, t0, t1, t2, eV, t3, eW, eX, eY, t4, t5, t6, na int32
	var t7, t8, nb, t9, nc, bB, eZ, br, e0, at, ua, jW, e1, nd, ne, ub int32
	var jX, nf, ng, cb, bd, be, d, bf, h, aR, i, uc, e2, ud, nh, ue int32
	var e3, uf, ug, uh, ui, uj, jY, uk, ul, um, ni, nj, nk, un, uo, up int32
	var uq, ur, us, ut, e4, uu, uv, uw, ux, dt, du, e5, uy, nl, uz, nm int32
	var uA, uB, jZ, uC, e6, uD, uE, nn, uF, cF, uG, no, j0, uH, uI, uJ int32
	var np, uK, j1, j2, j3, uL, uM, uN, uO, uP, uQ, j4, uR, uS, uT, j5 int32
	var uU, nq, uV, uW, nr, dv, ak, uX, e7, uY, ns, nt, e8, e9, uZ, nu int32
	var u0, u1, u2, nv, fa, u3, j6, nw, u4, u5, j7, u6, u7, u8, nx, fb int32
	var fc, fd, u9, va, vb, j8, vc, vd, ny, nz, j9, dw, dx, ve, ka, vf int32
	var vg, kb, nA, nB, nC, nD, bN, nE, bO, bP, kc, bs, kd, nF, nG, bC int32
	var a5, bQ, vh, nH, vi, ke, bD, bR, cG, vj, cH, nI, nJ, fe, ff, nK int32
	var fg, vk, cI, vl, vm, vn, dy, vo, vp, vq, kf, vr, nL, vs, nM, nN int32
	var nO, vt, nP, nQ, cc, cd, ce, dz, cf, cg, ch, vu, fh, nR, kg, kh int32
	var vv, nS, nT, nU, nV, nW, nX, nY, bg, nZ, n0, n1, vw, n2, n3, n4 int32
	var n5, n6, bE, bF, bG, fi, dA, n7, ki, bh, ci, bi, aZ, vx, fj, vy int32
	var vz, vA, a6, vB, n8, kj, a0, cJ, vC, bH, n9, cK, dB, kk, kl, vD int32
	var vE, cL, vF, vG, vH, dC, vI, vJ, vK, km, vL, oa, vM, ob, oc, vN int32
	var od, oe, bS, bT, cM, bU, bV, bW, bX, bY, vO, of, kn, vP, og, oh int32
	var bt, dD, oi, cj, ax, oj, cN, aq, cO, cP, cQ, vQ, ok, vR, vS, ol int32
	var om, vT, dE, au, ay, fk, vU, on, vV, fl, vW, vX, vY, vZ, v0, ko int32
	var v1, v2, v3, oo, op, oq, v4, v5, v6, v7, v8, v9, wa, fm, wb, wc int32
	var wd, we, dF, dG, fn, wf, or, wg, os, wh, wi, kp, wj, fo, wk, wl int32
	var ot, wm, cR, wn, ou, kq, wo, wp, wq, ov, wr, kr, ks, kt, ws, wt int32
	var wu, wv, ww, wx, ku, wy, wz, wA, kv, wB, ow, a1, wC, wD, wE, wF int32
	var wG, a7, wH, ox, oy, bu, bj, bv, bZ, oz, ck, cl, a8, oA, wI, fp int32
	var oB, aS, kw, wJ, wK, wL, fq, wM, bw, wN, fr, b0, wO, wP, wQ, b1 int32
	var wR, wS, wT, kx, wU, oC, wV, wW, wX, ky, wY, oD, wZ, cS, fs, oE int32
	var oF, oG, oH, oI, cT, kz, ft, fu, fv, w0, oJ, oK, fw, fx, fy, fz int32
	var fA, fB, w1, dH, dI, cU, cV, cW, cm, cX, oL, cY, aO, bk, cZ, bl int32
	var bm, bn, w2, fC, w3, oM, w4, oN, w5, w6, w7, w8, w9, oO, xa, xb int32
	var fD, oP, xc, xd, xe, xf, xg, xh, xi, oQ, xj, xk, kA, xl, oR, xm int32
	var xn, oS, xo, xp, xq, xr, xs, xt, xu, oT, xv, xw, xx, oU, xy, oV int32
	var bo, xz, xA, xB, oW, xC, xD, xE, xF, xG, oX, xH, xI, fE, oY, xJ int32
	var fF, xK, xL, xM, xN, xO, xP, xQ, xR, oZ, xS, xT, kB, xU, o0, xV int32
	var xW, kC, xX, xY, xZ, x0, x1, x2, o1, x3, x4, x5, o2, x6, bI, x7 int32
	var o3, b2, b3, bx, kD, kE, dJ, c0, bJ, x8, x9, ya, by, yb, yc, fG int32
	var yd, ye, yf, c1, yg, o4, dK, yh, o5, o6, fH, dL, fI, yi, kF, o7 int32
	var o8, o9, pa, pb, pc, fJ, fK, fL, fM, fN, fO, yj, pd, fP, c2, dM int32
	var dN, c3, ah, pe, dO, ag, dP, dQ, dR, pf, dS, yk, pg, dT, fQ, fR int32
	var yl, ph, ym, fS, yn, yo, yp, yq, yr, kG, ys, yt, yu, pi, pj, pk int32
	var yv, yw, yx, yy, yz, yA, yB, fT, yC, yD, yE, yF, dU, dV, fU, yG int32
	var pl, yH, pm, yI, yJ, kH, yK, fV, yL, yM, pn, yN, c4, yO, po, kI int32
	var yP, yQ, yR, pp, yS, kJ, kK, kL, yT, yU, yV, yW, yX, yY, kM, yZ int32
	var y0, y1, kN, y2, pq, y3, pr, y4, ps, pt, kO, Z, ai, y5, kP, y6 int32
	var y7, y8, y9, za, fW, zb, zc, zd, ze, fX, kQ, kR, kS, zf, zg, zh int32
	var zi, zj, zk, zl, zm, pu, pv, pw, zn, zo, px, zp, zq, zr, zs, zt int32
	var zu, zv, fY, zw, zx, zy, py, zz, fZ, zA, pz, kT, pA, pB, pC, pD int32
	var aj, ar, cn, pE, pF, a9, pG, pH, co, al, am, aT, aP, zB, dW, zC int32
	var cp, zD, zE, zF, zG, pI, zH, zI, kU, zJ, pJ, zK, kV, zL, zM, pK int32
	var f0, zN, pL, pM, kW, zO, zP, b4, pN, pO, zQ, pP, f1, c5, S, an int32
	var zR, zS, pQ, pR, f2, zT, pS, zU, pT, zV, zW, f3, zX, zY, pU, pV int32
	var zZ, f4, pW, pX, pY, z0, f5, kX, kY, z1, z2, z3, cq, pZ, bK, c6 int32
	var z4, f6, z5, f7, z6, z7, z8, z9, Aa, Ab, kZ, Ac, Ad, Ae, f8, k0 int32
	var k1, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, p0, An, Ao, p1, Ap, Aq, Ar int32
	var As, At, Au, Av, k2, Aw, Ax, Ay, p2, Az, f9, AA, AB, AC, ga, AD int32
	var p3, p4, AE, p5, p6, AF, AG, gb, k3, AH, AI, AJ, dX, p7, dY, AK int32
	var p8, p9, gc, gd, AL, AM, AN, AO, AP, AQ, k4, AR, AS, AT, ge, k5 int32
	var k6, AU, AV, AW, AX, AY, AZ, A0, A1, qa, A2, A3, qb, A4, A5, A6 int32
	var A7, A8, A9, Ba, k7, Bb, Bc, Bd, qc, Be, gf, Bf, c7, k8, cr, c8 int32
	var dZ, Bg, gg, Bh, Bi, Bj, gh, Bk, qd, k9, Bl, la, Bm, qe, Bn, qf int32
	var Bo, qg, qh, qi, qj, qk, lb, lc, ld, bz, Bp, ql, qm, gi, le, b5 int32
	var Bq, qn, qo, b6, lf, qp, c9, d0, qq, Br, Bs, qr, da, cs, Bt, Bu int32
	var Bv, db, Bw, Bx, By, gj, Bz, BA, BB, d1, BC, BD, qs, qt, d2, qu int32
	var lg, BE, qv, gk, qw, qx, qy, qz, qA, lh, gl, qB, gm, gn, BF, li int32
	var gp, qC, qD, qE, qF, qG, ct, gq, cu, cv, cw, b7, cx, cy, cz, BG int32
	var d3, BH, qH, BI, lj, BJ, BK, BL, BM, BN, lk, BO, BP, BQ, ll, qI int32
	var qJ, BR, BS, BT, BU, BV, BW, BX, qK, BY, gr, BZ, cA, B0, B1, B2 int32
	var B3, B4, B5, qL, B6, B7, lm, B8, qM, B9, ln, Ca, gs, lo, lp, Cb int32
	var qN, qO, Cc, Cd, Ce, Cf, Cg, Ch, Ci, lq, Cj, Ck, Cl, Cm, Cn, qP int32
	var Co, Cp, Cq, Cr, Cs, gt, Ct, Cu, Cv, Cw, gu, lr, ls, lt, Cx, Cy int32
	var Cz, CA, CB, CC, CD, CE, qQ, qR, qS, CF, CG, qT, CH, CI, CJ, CK int32
	var CL, CM, CN, gv, CO, CP, CQ, qU, CR, gw, CS, qV, qW, gx, lu, gy int32
	var gz, gA, gB, gC, gD, gE, CT, qX, qY, qZ, ao, a2, a3, az, aA, aB int32
	var aC, ap, av, aD, aE, aF, aG, aH, aI, aJ, aK, CU, q0, d4, cB, CV int32
	var dc, CW, CX, CY, q1, CZ, C0, C1, lv, C2, q2, q3, q4, lw, lx, q5 int32
	var C3, q6, d5, d6, dd, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, C4, ly, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, C5, C6, g2, C7, C8, C9, lz, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, Da, Db, hs, Dc, Dd, De, lA, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, Df, Dg, hS, Dh, Di, Dj, lB, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih, ii, Dk, Dl, ij, Dm, Dn, Do, lC, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, Dp, Dq, iJ, Dr, Ds, Dt, lD, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, Du, Dv, i9, Dw, Dx, Dy, lE, ja, jb, jc, jd, je, jf int32
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, Dz, DA, jz, DB, DC, DD, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var l5, l6, l7, DE, DF, l8, DG, DH, DI, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, DJ, DK, DL, DM, DN, DO, X, DP, DQ, DR int32
	aa = 0
	q7 = m.G1
	if q7 == 2 {
		goto ad
	}
	bp = l0
	de = l1
	a4 = l2
	l9 = aa
	jA = aa
	ab = aa
	ac = aa
	ma = aa
	aw = aa
	V = aa
	jB = aa
	mb = aa
	ad = aa
	jC = aa
	P = aa
	df = aa
	ae = aa
	T = aa
	dg = aa
	Q = aa
	U = aa
	mc = aa
	aU = aa
	k = aa
	l = aa
ae:
	rB = m.G1
	if rB == 2 {
		goto af
	}
	j = aa
ag:
	rI = m.G1
	if rI == 0 {
		goto ah
	}
	es = l9
	R = ma
	et = mb
	g = mc
ai:
	rN = m.G1
	if rN == 0 {
		goto aj
	}
	ew = bp
	bA = de
	aV = es
	aW = jA
	aX = jB
	aY = et
	aQ = jC
ak:
	rQ = m.G1
	if rQ|ew == 0 {
		aL = aQ >> 1
		goto al
	}
	rR = m.G1
	mk = 0
	if base.B2i32(rR == mk)|base.B2i32(j == mk) != 0 {
		goto am
	}
	ml = dg
an:
	aL = ml
al:
	rU = m.G1
	if rU == 0 {
		goto ao
	}
	cD = ew
	bq = df
ap:
	rX = m.G1
	if rX == 0 {
		goto aq
	}
ar:
	rY = m.G1
	if base.B2i32(rY == 0)|base.B2i32(j == 1) != 0 {
		goto as
	}
	jH = a4
at:
	st = m.G1
	if st == 0 {
		d5 = cD
		d6 = bA
		dd = jH
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = P
		ej = bq
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	b8 = jH
au:
	su = m.G1
	if su == 0 {
		goto av
	}
	ey = cD
aw:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(j == 2) != 0 {
		goto ax
	}
	di = ey
ay:
	sz = m.G1
	sA = m.G1
	if sA != 0 {
		goto az
	}
	b9 = base.B2i32(R == 0)
aA:
	if b9 != 0 {
		goto aB
	}
	mw = 1
aC:
	if mw != 0 {
		goto aD
	}
	dj = di
aE:
	sF = m.G1
	if sF == 0 {
		goto aF
	}
aG:
	sG = m.G1
	if base.B2i32(sG == 0)|base.B2i32(j == 4) != 0 {
		goto aH
	}
	jJ = b8
aI:
	sJ = m.G1
	if sJ == 0 {
		d5 = dj
		d6 = b9
		dd = jJ
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = P
		ej = bq
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	dk = dj
	ez = b9
	eA = jJ
	eB = aV
	eC = aW
	eD = aX
	eE = aY
	eF = aQ
	eG = bq
	eH = aL
u:
	sK = m.G1
	if base.B2i32(sK == 0)|base.B2i32(j == 5) != 0 {
		goto aJ
	}
aK:
	sM = m.G1
	if sM == 0 {
		goto aL
	}
	eI = dk
	eJ = ez
	c = eA
	dl = eB
	af = eC
	aM = eD
	aN = eE
	f = eF
	Y = eG
	e = eH
g:
	sN = m.G1
	if sN == 0 {
		goto aM
	}
	eK = eI
	ba = eJ
aN:
	sP = m.G1
	if ba != 0 {
		goto aO
	}
	mA = 1
aP:
	if mA != 0 {
		goto aQ
	}
	eL = eK
aR:
	sT = m.G1
	if sT == 0 {
		goto aS
	}
	eM = eL
	bb = dl
	n = aU
aT:
	sW = m.G1
	if sW == 0 {
		goto aU
	}
	eN = eM
aV:
	sX = m.G1
	if sX == 0 {
		goto aW
	}
	jM = eN
aX:
	sY = m.G1
	if base.B2i32(sY == 0)|base.B2i32(j == 7) != 0 {
		goto aY
	}
	cE = aw
aZ:
	s1 = m.G1
	if s1 == 0 {
		goto a0
	}
	jN = jM
	jO = cE
a1:
	s2 = m.G1
	if base.B2i32(s2 == 0)|base.B2i32(j == 8) != 0 {
		goto a2
	}
	dm = jO
a3:
	s5 = m.G1
	if s5 == 0 {
		goto a4
	}
	mL = jN
	mM = dm
a5:
	jP = mL
	jQ = mM
a6:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(j == 9) != 0 {
		goto a7
	}
a8:
	s9 = m.G1
	if s9 == 0 {
		goto a9
	}
	mN = jP
	mO = jQ
ba:
	ta = m.G1
	if ta == 0 {
		goto bb
	}
	eO = mN
	do = ba
	ca = mO
bc:
	tb = m.G1
	if tb == 0 {
		goto bd
	}
	eP = eO
be:
	tc = m.G1
	if base.B2i32(tc == 0)|base.B2i32(j == 10) != 0 {
		goto bf
	}
	dp = ca
bg:
	tf = m.G1
	if tf == 0 {
		goto bh
	}
	eQ = eP
bi:
	th = m.G1
	if base.B2i32(th == 0)|base.B2i32(j == 11) != 0 {
		goto bj
	}
bk:
	tj = m.G1
	if tj == 0 {
		goto bl
	}
	eR = eQ
	eS = dp
v:
	tk = m.G1
	if base.B2i32(tk == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
bn:
	dq = eR
	bc = do
	as = eS
e:
	tm = m.G1
	if tm == 0 {
		goto bo
	}
	dr = dq
bp:
	to = m.G1
	if dr != 0 {
		goto bq
	}
	mU = 1
br:
	if mU != 0 {
		goto bs
	}
	eW = dr
	eX = bb
	eY = af
bt:
	t4 = m.G1
	if base.B2i32(t4 == 0)|base.B2i32(j == 15) != 0 {
		goto bu
	}
bv:
	t6 = m.G1
	if base.B2i32(t6 == 0)|base.B2i32(j == 16) != 0 {
		goto bw
	}
	nb = eW
bx:
	t9 = m.G1
	if t9 != 0 {
		goto by
	}
	nc = as
bz:
	bB = nb
	eZ = bc
	br = nc
	e0 = eY
	at = as
h:
	ua = m.G1
	if ua == 0 {
		goto bA
	}
	cb = eZ
	bd = e0
	be = ab
	d = ac
	bf = aM
	h = aN
	aR = ad
	i = ae
bB:
	uc = m.G1
	if uc == 0 {
		goto bC
	}
	e2 = V
bD:
	ud = m.G1
	if R != 0 {
		goto bE
	}
	nh = 1
bF:
	if nh != 0 {
		goto bG
	}
	dv = cb
	ak = e2
bH:
	uX = m.G1
	if uX != 0 {
		goto bI
	}
	e7 = dv & 3145728
bJ:
	uY = m.G1
	if uY == 0 {
		goto bK
	}
	e8 = e7
	e9 = dv
bL:
	uZ = m.G1
	if e9 != 0 {
		goto bM
	}
	nu = 1
bN:
	if nu != 0 {
		goto bO
	}
	fa = e8
bP:
	u3 = m.G1
	if u3 == 0 {
		goto bQ
	}
	fb = fa
	fc = e9
	fd = br
bR:
	u9 = m.G1
	if base.B2i32(u9 == 0)|base.B2i32(j == 19) != 0 {
		goto bS
	}
	j8 = fb
bT:
	vc = m.G1
	if vc == 0 {
		goto bU
	}
	nz = fc
bV:
	j9 = j8
	dw = nz
	dx = fd
bW:
	ve = m.G1
	if ve != 0 {
		goto bX
	}
	ka = base.B2i32(j9 == 1048576)
bY:
	vf = m.G1
	if vf == 0 {
		goto bZ
	}
	nA = ka
	nB = dw
	nC = dx
	nD = bd
	bN = aR
	nE = T
	bO = U
b0:
	bP = nA
	kc = nB
	bs = nC
	kd = nD
	nF = be
	nG = R
	bC = bf
	a5 = Y
	bQ = nE
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = m.G1
	if vh == 0 {
		goto b2
	}
	ke = kc
	bD = kd
	bR = nF
	cG = nG
b3:
	vj = m.G1
	if vj == 0 {
		goto b4
	}
	fg = ke
b5:
	vk = m.G1
	if vk == 0 {
		goto b6
	}
	cI = fg
b7:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(j == 20) != 0 {
		goto b8
	}
	dy = bC
b9:
	vo = m.G1
	if vo == 0 {
		goto ca
	}
	nN = cI
	nO = dy
cb:
	vt = m.G1
	if vt == 0 {
		goto cc
	}
	nP = nN
	nQ = bQ
cd:
	cc = bP
	cd = nP
	ce = bR
	dz = cG
	cf = nO
	cg = a5
	ch = nQ
f:
	vu = m.G1
	if vu == 0 {
		goto ce
	}
	kg = bs
	kh = dz
cf:
	vv = m.G1
	if vv == 0 {
		ao = cc
		a2 = cd
		a3 = kg
		az = bD
		aA = ce
		aB = kh
		aC = at
		ap = ak
		av = cf
		aD = bN
		aE = P
		aF = cg
		aG = ch
		aH = Q
		aI = bO
		aJ = k
		aK = l
		goto b
	}
	nS = cc
	nT = cd
	nU = kg
	nV = bD
	nW = ce
	nX = kh
	nY = cf
	bg = bN
	nZ = cg
	n0 = ch
	n1 = bO
cg:
	vw = m.G1
	if vw == 0 {
		goto ch
	}
	n3 = nS
	n4 = nT
	n5 = nU
	n6 = nX
	bE = n0
	bF = n1
ci:
	bG = n3
	fi = n4
	dA = n5
	n7 = nV
	ki = nW
	bh = n6
	ci = at
	bi = nY
	aZ = nZ
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = m.G1
	if vx != 0 {
		goto ck
	}
	fj = g + 12
cl:
	vy = m.G1
	if base.B2i32(vy == 0)|base.B2i32(j == 21) != 0 {
		goto cm
	}
	a6 = fj
cn:
	vB = m.G1
	if vB == 0 {
		goto co
	}
	kj = fi
	a0 = dA
	cJ = ki
cp:
	vC = m.G1
	if vC == 0 {
		goto cq
	}
	kl = kj
cr:
	vD = m.G1
	if vD == 0 {
		goto cs
	}
	cL = kl
ct:
	vF = m.G1
	if base.B2i32(vF == 0)|base.B2i32(j == 22) != 0 {
		goto cu
	}
	dC = bi
cv:
	vI = m.G1
	if vI == 0 {
		goto cw
	}
	ob = cL
	oc = dC
cx:
	vN = m.G1
	if vN == 0 {
		goto cy
	}
	od = ob
	oe = bh
cz:
	bS = bG
	bT = od
	cM = a6
	bU = cJ
	bV = oe
	bW = ci
	bX = oc
	bY = aZ
c:
	vO = m.G1
	if vO == 0 {
		goto cA
	}
	kn = cM
cB:
	vP = m.G1
	if vP == 0 {
		ao = bS
		a2 = bT
		a3 = a0
		az = kn
		aA = bU
		aB = bV
		aC = bW
		ap = ak
		av = bX
		aD = bg
		aE = P
		aF = bY
		aG = bE
		aH = Q
		aI = bF
		aJ = k
		aK = l
		goto b
	}
	og = bS
	oh = bT
	bt = a0
	dD = kn
	oi = bU
	cj = bV
	ax = bW
	oj = ak
	cN = bX
	aq = bg
	cO = bY
	cP = bE
	cQ = bF
cC:
	vQ = m.G1
	if vQ == 0 {
		goto cD
	}
	dE = og
	au = oh
	ay = oi
	fk = oj
cE:
	vU = m.G1
	if cj != 0 {
		goto cF
	}
	on = 1
cG:
	if on != 0 {
		goto cH
	}
	a1 = fk
cI:
	wC = m.G1
	if base.B2i32(wC == 0)|base.B2i32(j == 24) != 0 {
		goto cJ
	}
cK:
	wE = m.G1
	if base.B2i32(wE == 0)|base.B2i32(j == 25) != 0 {
		goto cL
	}
	a7 = dD
cM:
	wH = m.G1
	if wH == 0 {
		goto cN
	}
	ox = dE
	oy = cj
	bu = P
	bj = cP
	bv = cQ
cO:
	bZ = ox
	oz = bt
	ck = oy
	cl = cN
	a8 = cO
	oA = Q
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wI = m.G1
	if wI == 0 {
		goto cQ
	}
	aS = oz
	kw = oA
cR:
	wJ = m.G1
	if base.B2i32(wJ == 0)|base.B2i32(j == 26) != 0 {
		goto cS
	}
	fq = bZ
cT:
	wM = m.G1
	if wM != 0 {
		goto cU
	}
	bw = base.B2i32(fq != aS)
cV:
	wN = m.G1
	if wN == 0 {
		goto cW
	}
	fr = fq
	b0 = ck
cX:
	wO = m.G1
	if base.B2i32(wO == 0)|base.B2i32(j == 27) != 0 {
		goto cY
	}
	b1 = cl
cZ:
	wR = m.G1
	if wR == 0 {
		goto c0
	}
	oF = fr
	oG = aS
	oH = b0
	oI = a8
c1:
	cT = oF
	kz = oG
	ft = oH
	fu = b1
	fv = oI
w:
	w0 = m.G1
	if w0 == 0 {
		goto c2
	}
	oK = kz
c3:
	fw = cT
	fx = oK
	fy = ft
	fz = fu
	fA = fv
	fB = bw
x:
	w1 = m.G1
	if w1 == 0 {
		goto c4
	}
	dH = fw
	dI = au
	cU = fx
	cV = a7
	cW = ay
	cm = fy
	cX = ax
	oL = a1
	cY = fz
	aO = aq
	bk = bu
	cZ = fA
	bl = bj
	bm = fB
	bn = bv
c5:
	w2 = m.G1
	if w2 != 0 {
		goto c6
	}
	fC = 0
c7:
	w3 = m.G1
	if cm != 0 {
		goto c8
	}
	oM = 1
c9:
	if oM != 0 {
		goto da
	}
	bo = fC
db:
	xz = m.G1
	if base.B2i32(xz == 0)|base.B2i32(j == 29) != 0 {
		goto dc
	}
dd:
	xB = m.G1
	if base.B2i32(xB == 0)|base.B2i32(j == 30) != 0 {
		goto de
	}
	bI = dI
df:
	x7 = m.G1
	if x7 == 0 {
		goto dg
	}
	o3 = dH
	b2 = cW
	b3 = cm
dh:
	bx = o3
	kD = cU
	kE = cV
	dJ = cX
	c0 = cY
	bJ = cZ
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x8 = m.G1
	if base.B2i32(x8 == 0)|base.B2i32(j == 31) != 0 {
		goto dj
	}
	by = kD
dk:
	yb = m.G1
	if yb == 0 {
		goto dl
	}
	fG = kE
dm:
	yd = m.G1
	if base.B2i32(yd == 0)|base.B2i32(j == 32) != 0 {
		goto dn
	}
	c1 = c0
do:
	yg = m.G1
	if yg == 0 {
		goto dp
	}
	o8 = bx
	o9 = by
	pa = fG
	pb = dJ
	pc = bJ
dq:
	fJ = o8
	fK = o9
	fL = pa
	fM = pb
	fN = c1
	fO = pc
y:
	yj = m.G1
	if yj == 0 {
		goto dr
	}
	pd = fJ
	fP = bI
	c2 = fK
	dM = fL
	dN = b2
	c3 = b3
	ah = fM
	pe = bo
	dO = fN
	ag = aO
	dP = bk
	dQ = fO
	dR = bl
	pf = bm
	dS = bn
ds:
	yk = m.G1
	if yk == 0 {
		goto dt
	}
	dT = pd
	fQ = pe
	fR = pf
du:
	yl = m.G1
	if c3 != 0 {
		goto dv
	}
	ph = 1
dw:
	if ph != 0 {
		goto dx
	}
	kO = fP
	Z = fQ
	ai = fR
dy:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(j == 34) != 0 {
		goto dz
	}
	fZ = kO
dA:
	zA = m.G1
	if zA == 0 {
		goto dB
	}
	pA = dT
	pB = fZ
	pC = dM
	pD = dP
	aj = dR
	ar = l
dC:
	cn = pA
	pE = pB
	pF = c2
	a9 = pC
	pG = dN
	pH = c3
	co = dO
	al = pD
	am = dQ
	aT = dS
	aP = k
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zB = m.G1
	if zB == 0 {
		goto dE
	}
	f1 = pE
	c5 = pF
	S = pG
	an = pH
dF:
	zR = m.G1
	if zR == 0 {
		goto dG
	}
	f2 = f1
dH:
	zT = m.G1
	if d != 0 {
		goto dI
	}
	pS = 1
dJ:
	if pS != 0 {
		goto dK
	}
	cq = cn
	pZ = f2
	bK = c5
	c6 = co
dL:
	z4 = m.G1
	if z4 != 0 {
		goto dM
	}
	f6 = base.B2i32(a9 != 1)
dN:
	z5 = m.G1
	if z5 == 0 {
		goto dO
	}
	f7 = f6
dP:
	z6 = m.G1
	if base.B2i32(z6 == 0)|base.B2i32(j == 37) != 0 {
		goto dQ
	}
	f9 = f7
dR:
	AA = m.G1
	if base.B2i32(AA == 0)|base.B2i32(j == 38) != 0 {
		goto dS
	}
	ga = c6
dT:
	AD = m.G1
	if AD == 0 {
		goto dU
	}
	gb = cq
	k3 = f9
dV:
	AH = m.G1
	if base.B2i32(AH == 0)|base.B2i32(j == 39) != 0 {
		goto dW
	}
dX:
	AJ = m.G1
	if AJ == 0 {
		goto dY
	}
	dX = gb
	p7 = k3
	dY = ga
dZ:
	AK = m.G1
	if AK == 0 {
		goto d0
	}
	gc = p7
	gd = a9
d1:
	AL = m.G1
	if base.B2i32(AL == 0)|base.B2i32(j == 40) != 0 {
		goto d2
	}
	gf = gc
d3:
	Bf = m.G1
	if Bf == 0 {
		goto d4
	}
	c7 = dX
	k8 = gf
	cr = bK
	c8 = gd
	dZ = dY
z:
	Bg = m.G1
	if Bg != 0 {
		goto d5
	}
	gg = cr - c7
d6:
	Bh = m.G1
	if base.B2i32(Bh == 0)|base.B2i32(j == 41) != 0 {
		goto d7
	}
	gh = dZ
d8:
	Bk = m.G1
	if Bk == 0 {
		goto d9
	}
	qg = c7
	qh = gg
	qi = al
ea:
	qj = qg
	qk = qh
	lb = cr
	lc = c8
	ld = gh
	bz = qi
eb:
	Bp = m.G1
	if Bp == 0 {
		goto ec
	}
	gi = qj
	le = qk
	b5 = aT
ed:
	Bq = m.G1
	if Bq == 0 {
		goto ee
	}
	qn = gi
	qo = lc
ef:
	b6 = qn
	lf = le
	qp = lb
	c9 = qo
	d0 = ld
	qq = aP
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Br = m.G1
	if Br == 0 {
		goto eh
	}
	da = qp
	cs = qq
ei:
	Bt = m.G1
	if Bt == 0 {
		goto ej
	}
	db = lf
ek:
	Bw = m.G1
	if base.B2i32(Bw == 0)|base.B2i32(j == 42) != 0 {
		goto el
	}
	gj = d0
em:
	Bz = m.G1
	if Bz == 0 {
		goto en
	}
	qs = db
	qt = da
eo:
	d2 = qs
	qu = qt
	lg = gj
ep:
	BE = m.G1
	if BE == 0 {
		goto eq
	}
	qx = b6
	qy = qu
	qz = c9
er:
	qA = qx
	lh = d2
	gl = qy
	qB = qz
	gm = lg
	gn = cs
es:
	BF = m.G1
	if BF == 0 {
		goto et
	}
	qD = qA
	qE = lh
	qF = qB
	qG = am
eu:
	ct = qD
	gq = qE
	cu = gl
	cv = qF
	cw = gm
	b7 = bz
	cx = qG
	cy = b5
	cz = gn
i:
	BG = m.G1
	if BG != 0 {
		goto ev
	}
	d3 = base.B2i32(S == 0)
ew:
	BH = m.G1
	if BH == 0 {
		goto ex
	}
ey:
	BI = m.G1
	if base.B2i32(BI == 0)|base.B2i32(j == 43) != 0 {
		goto ez
	}
A:
	Cn = m.G1
	if base.B2i32(Cn == 0)|base.B2i32(j == 44) != 0 {
		goto eA
	}
	gw = d3
eB:
	CS = m.G1
	if CS == 0 {
		goto eC
	}
	qW = gw
eD:
	gx = ct
	lu = qW
	gy = cu
	gz = cv
	gA = cw
	gB = b7
	gC = cx
	gD = cy
	gE = cz
B:
	CT = m.G1
	if CT == 0 {
		goto eE
	}
	qZ = lu
eF:
	ao = gx
	a2 = qZ
	a3 = gy
	az = gz
	aA = S
	aB = an
	aC = ah
	ap = Z
	av = gA
	aD = ag
	aE = gB
	aF = gC
	aG = aj
	aH = ai
	aI = gD
	aJ = gE
	aK = ar
b:
	CU = m.G1
	if CU == 0 {
		goto eG
	}
	d4 = a2
	cB = a3
eH:
	CV = m.G1
	if CV == 0 {
		goto eI
	}
	dc = d4
eJ:
	CW = m.G1
	if base.B2i32(CW == 0)|base.B2i32(j == 45) != 0 {
		goto eK
	}
	q1 = ao
eL:
	CZ = m.G1
	if CZ == 0 {
		goto eM
	}
	q4 = q1
eN:
	lw = q4
	lx = dc
C:
	if ap != 0 {
		goto eO
	}
	q5 = c
eP:
	C3 = m.G1
	if C3 != 0 {
		goto eQ
	}
	q6 = q5
eR:
	d5 = lw
	d6 = lx
	dd = q6
	d7 = cB
	d8 = az
	d9 = aA
	ea = d
	eb = aB
	ec = aC
	ed = ap
	ee = av
	ef = h
	eg = aD
	eh = f
	ei = aE
	ej = aF
	ek = i
	el = aG
	em = e
	en = aH
	eo = aI
	ep = n
	eq = aJ
	er = aK
d:
	C4 = m.G1
	if C4 == 0 {
		goto eS
	}
	ly = d5
	gF = d6
	gG = dd
	gH = d7
	gI = d8
	gJ = d9
	gK = ea
	gL = eb
	gM = ec
	gN = ed
	gO = ee
	gP = ef
	gQ = eg
	gR = eh
	gS = ei
	gT = ej
	gU = ek
	gV = el
	gW = em
	gX = en
	gY = eo
	gZ = ep
	g0 = eq
	g1 = er
D:
	C5 = m.G1
	if C5 == 0 {
		goto eT
	}
	g2 = ly
eU:
	C7 = m.G1
	if base.B2i32(C7 == 0)|base.B2i32(j == 46) != 0 {
		goto eV
	}
eW:
	C9 = m.G1
	if C9 == 0 {
		goto eX
	}
	lz = g2
	g3 = gF
	g4 = gG
	g5 = gH
	g6 = j
	g7 = gI
	g8 = gJ
	g9 = gK
	ha = gL
	hb = gM
	hc = gN
	hd = gO
	he = gP
	hf = gQ
	hg = gR
	hh = gS
	hi = gT
	hj = gU
	hk = gV
	hl = gW
	hm = gX
	hn = gY
	ho = g
	hp = gZ
	hq = g0
	hr = g1
E:
	Da = m.G1
	if Da == 0 {
		goto eY
	}
	hs = lz
eZ:
	Dc = m.G1
	if base.B2i32(Dc == 0)|base.B2i32(g6 == 47) != 0 {
		goto e0
	}
e1:
	De = m.G1
	if De == 0 {
		goto e2
	}
	lA = hs
	ht = g3
	hu = g4
	hv = g5
	hw = g6
	hx = g7
	hy = g8
	hz = g9
	hA = ha
	hB = hb
	hC = hc
	hD = hd
	hE = he
	hF = hf
	hG = hg
	hH = hh
	hI = hi
	hJ = hj
	hK = hk
	hL = hl
	hM = hm
	hN = hn
	hO = ho
	hP = hp
	hQ = hq
	hR = hr
F:
	Df = m.G1
	if Df == 0 {
		goto e3
	}
	hS = lA
e4:
	Dh = m.G1
	if base.B2i32(Dh == 0)|base.B2i32(hw == 48) != 0 {
		goto e5
	}
e6:
	Dj = m.G1
	if Dj == 0 {
		goto e7
	}
	lB = hS
	hT = ht
	hU = hu
	hV = hv
	hW = hw
	hX = hx
	hY = hy
	hZ = hz
	h0 = hA
	h1 = hB
	h2 = hC
	h3 = hD
	h4 = hE
	h5 = hF
	h6 = hG
	h7 = hH
	h8 = hI
	h9 = hJ
	ia = hK
	ib = hL
	ic = hM
	id = hN
	ie = hO
	ig = hP
	ih = hQ
	ii = hR
G:
	Dk = m.G1
	if Dk == 0 {
		goto e8
	}
	ij = lB
e9:
	Dm = m.G1
	if base.B2i32(Dm == 0)|base.B2i32(hW == 49) != 0 {
		goto fa
	}
fb:
	Do = m.G1
	if Do == 0 {
		goto fc
	}
	lC = ij
	ik = hT
	il = hU
	im = hV
	in = hW
	io = hX
	ip = hY
	iq = hZ
	ir = h0
	is = h1
	it = h2
	iu = h3
	iv = h4
	iw = h5
	ix = h6
	iy = h7
	iz = h8
	iA = h9
	iB = ia
	iC = ib
	iD = ic
	iE = id
	iF = ie
	iG = ig
	iH = ih
	iI = ii
H:
	Dp = m.G1
	if Dp == 0 {
		goto fd
	}
	iJ = lC
fe:
	Dr = m.G1
	if base.B2i32(Dr == 0)|base.B2i32(in == 50) != 0 {
		goto ff
	}
fg:
	Dt = m.G1
	if Dt == 0 {
		goto fh
	}
	lD = iJ
	iK = ik
	iL = il
	iM = im
	iN = in
	iO = io
	iP = ip
	iQ = iq
	iR = ir
	iS = is
	iT = it
	iU = iu
	iV = iv
	iW = iw
	iX = ix
	iY = iy
	iZ = iz
	i0 = iA
	i1 = iB
	i2 = iC
	i3 = iD
	i4 = iE
	i5 = iF
	i6 = iG
	i7 = iH
	i8 = iI
I:
	Du = m.G1
	if Du == 0 {
		goto fi
	}
	i9 = lD
fj:
	Dw = m.G1
	if base.B2i32(Dw == 0)|base.B2i32(iN == 51) != 0 {
		goto fk
	}
fl:
	Dy = m.G1
	if Dy == 0 {
		goto fm
	}
	lE = i9
	ja = iK
	jb = iL
	jc = iM
	jd = iN
	je = iO
	jf = iP
	jg = iQ
	jh = iR
	ji = iS
	jj = iT
	jk = iU
	jl = iV
	jm = iW
	jn = iX
	jo = iY
	jp = iZ
	jq = i0
	jr = i1
	js = i2
	jt = i3
	ju = i4
	jv = i5
	jw = i6
	jx = i7
	jy = i8
J:
	Dz = m.G1
	if Dz == 0 {
		goto fn
	}
	jz = lE
fo:
	DB = m.G1
	if base.B2i32(DB == 0)|base.B2i32(jd == 52) != 0 {
		goto fp
	}
fq:
	DD = m.G1
	if DD == 0 {
		goto fr
	}
	lF = jz
	lG = ja
	lH = jb
	lI = jc
	lJ = jd
	lK = je
	lL = jf
	lM = jg
	lN = jh
	lO = ji
	lP = jj
	lQ = jk
	lR = jl
	lS = jm
	lT = jn
	lU = jo
	lV = jp
	lW = jq
	lX = jr
	lY = js
	lZ = jt
	l3 = ju
	l4 = jv
	l5 = jw
	l6 = jx
	l7 = jy
K:
	DE = m.G1
	if DE == 0 {
		goto fs
	}
	l8 = lF
ft:
	DG = m.G1
	if base.B2i32(DG == 0)|base.B2i32(lJ == 53) != 0 {
		goto fu
	}
fv:
	DI = m.G1
	if DI == 0 {
		goto fw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 100
	rb = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(rb)))
	rc = *(*int32)(unsafe.Add(a, uint32(W)))
	rd = *(*int32)(unsafe.Add(a, uint32(W)+8))
	re = *(*int32)(unsafe.Add(a, uint32(W)+12))
	rf = *(*int32)(unsafe.Add(a, uint32(W)+16))
	rg = *(*int32)(unsafe.Add(a, uint32(W)+20))
	rh = *(*int32)(unsafe.Add(a, uint32(W)+24))
	ri = *(*int32)(unsafe.Add(a, uint32(W)+28))
	rj = *(*int32)(unsafe.Add(a, uint32(W)+32))
	rk = *(*int32)(unsafe.Add(a, uint32(W)+36))
	rl = *(*int32)(unsafe.Add(a, uint32(W)+40))
	rm = *(*int32)(unsafe.Add(a, uint32(W)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(W)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(W)+52))
	rp = *(*int32)(unsafe.Add(a, uint32(W)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(W)+60))
	rr = *(*int32)(unsafe.Add(a, uint32(W)+64))
	rs = *(*int32)(unsafe.Add(a, uint32(W)+68))
	rt = *(*int32)(unsafe.Add(a, uint32(W)+72))
	ru = *(*int32)(unsafe.Add(a, uint32(W)+76))
	rv = *(*int32)(unsafe.Add(a, uint32(W)+80))
	rw = *(*int32)(unsafe.Add(a, uint32(W)+84))
	rx = *(*int32)(unsafe.Add(a, uint32(W)+88))
	ry = *(*int32)(unsafe.Add(a, uint32(W)+92))
	rz = *(*int32)(unsafe.Add(a, uint32(W)+96))
	rA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bp = rc
	de = rA
	a4 = rd
	l9 = re
	jA = rf
	ab = rh
	ac = rg
	ma = ri
	aw = rj
	V = rk
	jB = rl
	mb = rm
	ad = rn
	jC = ro
	P = rq
	df = rp
	ae = rr
	T = rs
	dg = rt
	Q = ru
	U = rv
	mc = rw
	aU = rx
	k = ry
	l = rz
	goto ae
a:
	DJ = m.G2
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)))
	*(*int32)(unsafe.Add(a, uint32(DK))) = O
	DL = m.G2
	DM = m.G2
	DN = *(*int32)(unsafe.Add(a, uint32(DM)))
	*(*int32)(unsafe.Add(a, uint32(DL))) = DN + 4
	DO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(DO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(X)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(X)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(X)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(X)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(X)+96)) = N
	DP = m.G2
	DQ = m.G2
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	*(*int32)(unsafe.Add(a, uint32(DP))) = DR + 100
	m.StepsLeft = b
	return 0
af:
	rC = m.G2
	rD = m.G2
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rC))) = rE - 4
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	j = rH
	goto ag
ah:
	rJ = m.G0
	md = rJ - 16
	m.G0 = md
	me = 0
	rK = *(*int32)(unsafe.Add(a, _consts[9]))
	rL = *(*int32)(unsafe.Add(a, uint32(rK+8)))
	m.StepsLeft = b - 1
	rM = Fn4896(m, rL)
	a = m.M
	b = m.StepsLeft
	es = me
	R = base.B2i32(rM != me)
	et = base.B2i32(bp < 0)
	g = md
	goto ai
aj:
	if et != 0 {
		dk = bp
		ez = de
		eA = a4
		eB = es
		eC = jA
		eD = jB
		eE = et
		eF = jC
		eG = df
		eH = dg
		goto u
	}
	mf = 2
	if bp != 0 {
		goto fx
	}
	bL = es
	eu = mf
fy:
	mg = base.B2i32(uint32(bL) < uint32(bp))
	if mg == 0 {
		ev = mg
		dh = mf
		cC = bL
		goto fz
	}
	mh = bL << 2
	rP = *(*int32)(unsafe.Add(a, uint32(mh+de)))
	ev = mh
	dh = rP
	cC = bL + 1
fz:
	jD = base.B2i32(cC != bp)
	if cC != bp {
		dk = bp
		ez = jD
		eA = a4
		eB = bL
		eC = eu
		eD = cC
		eE = ev
		eF = dh
		eG = df
		eH = dg
		goto u
	}
	mi = base.B2i32(bp == 2)
	if mi == 0 {
		goto fA
	}
	ew = base.B2i32(dh&1 == 0)
	bA = jD
	aV = bL
	aW = eu
	aX = cC
	aY = ev
	aQ = dh
	goto ak
fx:
	rO = *(*int32)(unsafe.Add(a, uint32(de)))
	bL = 1
	eu = rO
	goto fy
fA:
	mj = 0
	eI = mi
	eJ = jD
	c = a4
	dl = bL
	af = eu
	aM = cC
	aN = ev
	f = dh
	Y = mj
	e = mj
	goto g
am:
	m.StepsLeft = b - 1
	rS = Fn2657(m, aQ)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		o = ew
		p = bA
		q = a4
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = P
		D = df
		E = ae
		F = T
		G = dg
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 0
		goto a
	}
	ml = rS
	goto an
ao:
	jE = 1
	mm = 0
	mn = base.B2i32(mm < aL)
	if mn == mm {
		goto fB
	}
	rV = base.B2i32(aL != 1)
	if aL != 1 {
		eI = rV
		eJ = bA
		c = a4
		dl = aV
		af = aW
		aM = aX
		aN = aY
		f = aQ
		Y = jE
		e = aL
		goto g
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	cD = rW
	bq = jE
	goto ap
fB:
	eI = mn
	eJ = bA
	c = a4
	dl = aV
	af = aW
	aM = aX
	aN = aY
	f = 2
	Y = jE
	e = aL
	goto g
aq:
	if cD != 0 {
		b8 = a4
		goto au
	}
	if R != 0 {
		d5 = cD
		d6 = bA
		dd = a4
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = P
		ej = bq
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	goto ar
as:
	jF = 0
	rZ = m.G1
	if rZ == 2 {
		goto fC
	}
	ex = jF
	mp = jF
fD:
	r6 = m.G1
	if r6 == 2 {
		goto fE
	}
	mq = jF
fF:
	sd = m.G1
	if sd == 0 {
		goto fG
	}
	jG = mp
fH:
	sf = m.G1
	mr = 0
	if base.B2i32(sf == mr)|base.B2i32(mq == mr) != 0 {
		goto fI
	}
	ms = ex
fJ:
	si = m.G1
	if si == 0 {
		goto fK
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	mv = 1
	ss = m.G1
	if ss == mv {
		o = cD
		p = bA
		q = a4
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = P
		D = bq
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = mv
		goto a
	}
	jH = mu
	goto at
fC:
	r0 = m.G2
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r0))) = r2 - 8
	r3 = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(r3)))
	r4 = *(*int32)(unsafe.Add(a, uint32(mo)))
	r5 = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	ex = r4
	mp = r5
	goto fD
fL:
	sj = m.G2
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	*(*int32)(unsafe.Add(a, uint32(sk))) = 0
	sl = m.G2
	sm = m.G2
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = sn + 4
	so = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(so)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = ex
	*(*int32)(unsafe.Add(a, uint32(mt)+4)) = jG
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr + 8
	mu = 0
	goto L
fE:
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 - 4
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	mq = sc
	goto fF
fG:
	se = *(*int32)(unsafe.Add(a, _consts[5]))
	jG = se
	goto fH
fI:
	m.StepsLeft = b - 1
	sg = Fn169(m, jG, ex)
	a = m.M
	b = m.StepsLeft
	sh = m.G1
	if sh == 1 {
		goto fL
	}
	ms = sg
	goto fJ
fK:
	mu = ms
	goto L
av:
	sv = *(*int32)(unsafe.Add(a, _consts[6]))
	ey = sv
	goto aw
ax:
	m.StepsLeft = b - 1
	sx = Fn4012(m, ey, b8)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		o = ey
		p = bA
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = P
		D = bq
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 2
		goto a
	}
	di = sx
	goto ay
az:
	b9 = bA
	goto aA
aB:
	mw = sz
	goto aC
aD:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(j == 3) != 0 {
		goto fM
	}
	jI = di
fN:
	sE = m.G1
	if sE == 0 {
		d5 = jI
		d6 = b9
		dd = b8
		d7 = aV
		d8 = aW
		d9 = ab
		ea = ac
		eb = R
		ec = aw
		ed = V
		ee = aX
		ef = aY
		eg = ad
		eh = aQ
		ei = P
		ej = bq
		ek = ae
		el = T
		em = aL
		en = Q
		eo = U
		ep = aU
		eq = k
		er = l
		goto d
	}
	dj = jI
	goto aE
fM:
	m.StepsLeft = b - 1
	sC = Fn5057(m, di)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		o = di
		p = b9
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = P
		D = bq
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 3
		goto a
	}
	jI = sC
	goto fN
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	goto aG
aH:
	mx = 1
	m.StepsLeft = b - 1
	sH = Fn171(m, mx, g)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == mx {
		o = dj
		p = b9
		q = b8
		r = aV
		s = aW
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aX
		z = aY
		A = ad
		B = aQ
		C = P
		D = bq
		E = ae
		F = T
		G = aL
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 4
		goto a
	}
	jJ = sH
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4903(m, dk, 0, 2)
	a = m.M
	b = m.StepsLeft
	sL = m.G1
	if sL == 1 {
		o = dk
		p = ez
		q = eA
		r = eB
		s = eC
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = eD
		z = eE
		A = ad
		B = eF
		C = P
		D = eG
		E = ae
		F = T
		G = eH
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 5
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	sO = *(*int32)(unsafe.Add(a, uint32(c)))
	my = 127
	mz = int32(uint32(sO)>>22) & my
	eK = mz
	ba = base.B2i32(mz != my)
	goto aN
aO:
	mA = sP
	goto aP
aQ:
	sQ = m.G1
	if base.B2i32(sQ == 0)|base.B2i32(j == 6) != 0 {
		goto fO
	}
	mB = eK
fP:
	eL = mB
	goto aR
fO:
	m.StepsLeft = b - 1
	sR = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	sS = m.G1
	if sS == 1 {
		o = eK
		p = ba
		q = c
		r = dl
		s = af
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = aU
		L = k
		N = l
		O = 6
		goto a
	}
	mB = sR
	goto fP
aS:
	jK = 0
	if eL < jK {
		jL = jK
		goto M
	}
	mC = eL & 16777215
	sU = *(*int32)(unsafe.Add(a, _consts[76]))
	if sU <= mC {
		jL = jK
		goto M
	}
	sV = *(*int32)(unsafe.Add(a, uint32(mC*12)+uint32(_consts[77])))
	jL = sV
M:
	eM = base.B2i32(af == 2)
	bb = 2
	n = jL
	goto aT
aU:
	if eM != 0 {
		mN = eM
		mO = aw
		goto ba
	}
	eN = base.B2i32(af == 0)
	goto aV
aW:
	if eN != 0 {
		mG = eN
		goto N
	}
	mD = af & 3
	if mD != 0 {
		mG = mD
		goto N
	}
	mE = *(*int32)(unsafe.Add(a, uint32(af)))
	mF = base.B2i32(2 <= uint32(mE&31-5))
	if 2 <= uint32(mE&31-5) {
		jN = mF
		jO = aw
		goto a1
	}
	dq = mF
	bc = ba
	as = af
	goto e
N:
	jM = mG
	goto aX
aY:
	m.StepsLeft = b - 1
	sZ = Fn2847(m, af, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		o = jM
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = aw
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 7
		goto a
	}
	cE = sZ
	goto aZ
a0:
	mH = base.B2i32(cE == 2)
	if cE == 2 {
		jP = mH
		jQ = cE
		goto a6
	}
	dq = mH
	bc = ba
	as = cE
	goto e
a2:
	m.StepsLeft = b - 1
	s3 = Fn2847(m, af, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	s4 = m.G1
	if s4 == 1 {
		o = jN
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = jO
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 8
		goto a
	}
	dm = s3
	goto a3
a4:
	s6 = base.B2i32(dm != 2)
	if dm != 2 {
		dq = s6
		bc = ba
		as = dm
		goto e
	}
	mI = 2
	mJ = *(*int32)(unsafe.Add(a, uint32(af)))
	mK = base.B2i32(mJ&31 == 6)
	if mJ&31 == 6 {
		dq = mK
		bc = ba
		as = mI
		goto e
	}
	mL = mK
	mM = mI
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn1019(m, af, 6)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		o = jP
		p = ba
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = jQ
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 9
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	dn = *(*int32)(unsafe.Add(a, _consts[78]))
	mP = base.B2i32(dn == 2)
	if dn == 2 {
		bB = 0
		eZ = mP
		br = bb
		e0 = af
		at = dn
		goto h
	}
	eO = base.B2i32(dn == 0)
	do = mP
	ca = dn
	goto bc
bd:
	if eO != 0 {
		jR = eO
		goto O
	}
	mQ = ca & 3
	if mQ != 0 {
		jR = mQ
		goto O
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ca)))
	mS = base.B2i32(uint32(mR&31-5) < 2)
	if uint32(mR&31-5) < 2 {
		eR = mS
		eS = ca
		goto v
	}
	jR = mS
O:
	eP = jR
	goto be
bf:
	m.StepsLeft = b - 1
	td = Fn2847(m, ca, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	te = m.G1
	if te == 1 {
		o = eP
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = ca
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 10
		goto a
	}
	dp = td
	goto bg
bh:
	switch dp {
	case 0, 2:
	default:
		eR = eP
		eS = dp
		goto v
	}
	tg = *(*int32)(unsafe.Add(a, _consts[11]))
	eQ = tg
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn1016(m, eQ, 16812862, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.G1
	if ti == 1 {
		o = eQ
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = dp
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 11
		goto a
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	mT = 1
	m.StepsLeft = b - 1
	Fn1027(m, mT, 16835381, 0)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == mT {
		o = eR
		p = do
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = eS
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 12
		goto a
	}
	goto bn
bo:
	tn = *(*int32)(unsafe.Add(a, uint32(as)))
	dr = base.B2i32(tn&31 != 6)
	goto bp
bq:
	mU = to
	goto br
bs:
	tp = m.G1
	if base.B2i32(tp == 0)|base.B2i32(j == 13) != 0 {
		goto fQ
	}
	m8 = dr
fR:
	tY = m.G1
	if tY == 0 {
		goto fS
	}
	jV = m8
	eU = bb
	bM = af
fT:
	t0 = m.G1
	if base.B2i32(t0 == 0)|base.B2i32(j == 14) != 0 {
		goto fU
	}
	eV = jV
fV:
	t3 = m.G1
	if t3 == 0 {
		goto fW
	}
	eW = eV
	eX = eU
	eY = bM
	goto bt
fQ:
	jS = 0
	tq = m.G1
	if tq == 2 {
		goto fX
	}
	ds = as
	mW = jS
fY:
	tx = m.G1
	if tx == 2 {
		goto fZ
	}
	mX = jS
f0:
	tE = m.G1
	if tE == 0 {
		goto f1
	}
	mZ = jS
	jT = mW
f2:
	tF = m.G1
	if tF == 0 {
		goto f3
	}
	eT = ds
f4:
	tJ = m.G1
	m2 = 0
	if base.B2i32(tJ == m2)|base.B2i32(mX == m2) != 0 {
		goto f5
	}
f6:
	tL = m.G1
	if tL == 0 {
		goto f7
	}
	m4 = eT
f8:
	tM = m.G1
	if tM == 0 {
		goto f9
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	tX = m.G1
	if tX == 1 {
		o = dr
		p = bc
		q = c
		r = bb
		s = af
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 13
		goto a
	}
	m8 = m7
	goto fR
fX:
	tr = m.G2
	ts = m.G2
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = tt - 8
	tu = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(mV)))
	tw = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	ds = tv
	mW = tw
	goto fY
ga:
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = m3
	tQ = m.G2
	tR = m.G2
	tS = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tQ))) = tS + 4
	tT = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(tT)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = eT
	*(*int32)(unsafe.Add(a, uint32(m6)+4)) = jT
	tU = m.G2
	tV = m.G2
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW + 8
	m7 = 0
	goto P
fZ:
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA - 4
	tB = m.G2
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	mX = tD
	goto f0
f1:
	mY = *(*int32)(unsafe.Add(a, uint32(ds+8)))
	mZ = base.B2i32(mY == 0)
	jT = mY
	goto f2
f3:
	if mZ != 0 {
		goto Q
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	if jU == 0 {
		goto Q
	}
	m0 = jU + 12
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+1)))
	if tG&32 != 0 {
		goto gb
	}
	m1 = m0
gc:
	if m1 != 0 {
		m4 = ds
		goto f8
	}
Q:
	tI = *(*int32)(unsafe.Add(a, _consts[11]))
	eT = tI
	goto f4
gb:
	tH = *(*int32)(unsafe.Add(a, uint32(m0)))
	m1 = tH
	goto gc
f5:
	m3 = 0
	m.StepsLeft = b - 1
	Fn1016(m, eT, 16812938, m3)
	a = m.M
	b = m.StepsLeft
	tK = m.G1
	if tK == 1 {
		goto ga
	}
	goto f6
f7:
	base.Wasm_trap_unreachable()
	for {
	}
f9:
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	tN = *(*int32)(unsafe.Add(a, uint32(jT+52)))
	m7 = int32(uint32(m5)>>12)&16 | tN&7 | int32(uint32(m5)>>13)&32
	goto P
fS:
	m9 = as + 12
	tZ = *(*int32)(unsafe.Add(a, uint32(m9)))
	jV = m9
	eU = as
	bM = tZ
	goto fT
fU:
	m.StepsLeft = b - 1
	t1 = Fn4108(m, bM, 2)
	a = m.M
	b = m.StepsLeft
	t2 = m.G1
	if t2 == 1 {
		o = jV
		p = bc
		q = c
		r = eU
		s = bM
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 14
		goto a
	}
	eV = t1
	goto fV
fW:
	if eV != 0 {
		bB = eV
		eZ = bc
		br = eU
		e0 = bM
		at = as
		goto h
	}
	bB = 1
	eZ = bc
	br = bM
	e0 = bM
	at = bM
	goto h
bu:
	m.StepsLeft = b - 1
	Fn4109(m, as)
	a = m.M
	b = m.StepsLeft
	t5 = m.G1
	if t5 == 1 {
		o = eW
		p = bc
		q = c
		r = eX
		s = eY
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 15
		goto a
	}
	goto bv
bw:
	na = 1
	m.StepsLeft = b - 1
	t7 = Fn4108(m, as, na)
	a = m.M
	b = m.StepsLeft
	t8 = m.G1
	if t8 == na {
		o = eW
		p = bc
		q = c
		r = eX
		s = eY
		t = ab
		u = ac
		v = R
		w = as
		x = V
		y = aM
		z = aN
		A = ad
		B = f
		C = P
		D = Y
		E = ae
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 16
		goto a
	}
	nb = t7
	goto bx
by:
	nc = eX
	goto bz
bA:
	jW = c + 12
	e1 = 0
	nd = *(*int32)(unsafe.Add(a, uint32(c)))
	ne = base.B2i32(nd&8192 == e1)
	if ne == e1 {
		goto gd
	}
	jX = jW
ge:
	nf = c + 8
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	cb = nd
	bd = nf
	be = ne
	d = jX
	bf = e1 - (base.B2i32(e != e1) | base.B2i32(f != 2))
	h = jW
	aR = ng + jX
	i = ng
	goto bB
gd:
	ub = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = ub
	goto ge
bC:
	switch bB - 1 {
	case 0:
		og = bB
		oh = cb
		bt = br
		dD = bd
		oi = be
		cj = R
		ax = at
		oj = V
		cN = bf
		aq = aR
		cO = Y
		cP = T
		cQ = U
		goto cC
	case 1:
		pd = bB
		fP = cb
		c2 = br
		dM = bd
		dN = be
		c3 = R
		ah = at
		pe = V
		dO = bf
		ag = aR
		dP = P
		dQ = Y
		dR = T
		pf = Q
		dS = U
		goto ds
	case 2:
		dH = bB
		dI = cb
		cU = br
		cV = bd
		cW = be
		cm = R
		cX = at
		oL = V
		cY = bf
		aO = aR
		bk = P
		cZ = Y
		bl = T
		bm = Q
		bn = U
		goto c5
	default:
	}
	e2 = 0
	goto bD
bE:
	nh = ud
	goto bF
bG:
	ue = m.G1
	if base.B2i32(ue == 0)|base.B2i32(j == 17) != 0 {
		goto gf
	}
	nq = e2
gg:
	uV = m.G1
	if uV != 0 {
		goto gh
	}
	uW = *(*int32)(unsafe.Add(a, uint32(c)))
	nr = uW
gi:
	dv = nr
	ak = nq
	goto bH
gf:
	e3 = 0
	uf = m.G1
	if uf == 2 {
		goto gj
	}
	ni = e3
	nj = e3
	nk = e3
gk:
	un = m.G1
	if un == 2 {
		goto gl
	}
	e4 = e3
gm:
	uu = m.G1
	if uu == 0 {
		goto gn
	}
	dt = ni
	du = nj
	e5 = nk
gp:
	uy = m.G1
	if du != 0 {
		goto gq
	}
	nl = 1
gr:
	if nl != 0 {
		goto gs
	}
	e6 = dt
gt:
	uD = m.G1
	if base.B2i32(uD == 0)|base.B2i32(e4 == 1) != 0 {
		goto gu
	}
	cF = e6
gv:
	uG = m.G1
	if uG == 0 {
		goto gw
	}
	j0 = du
gx:
	uH = m.G1
	if base.B2i32(uH == 0)|base.B2i32(e4 == 2) != 0 {
		goto gy
	}
	np = j0
gz:
	uK = m.G1
	if uK == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	uU = m.G1
	if uU == 1 {
		o = bB
		p = cb
		q = c
		r = br
		s = bd
		t = be
		u = d
		v = R
		w = at
		x = e2
		y = bf
		z = h
		A = aR
		B = f
		C = P
		D = Y
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 17
		goto a
	}
	nq = j5
	goto gg
gj:
	ug = m.G2
	uh = m.G2
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	*(*int32)(unsafe.Add(a, uint32(ug))) = ui - 12
	uj = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(uj)))
	uk = *(*int32)(unsafe.Add(a, uint32(jY)))
	ul = *(*int32)(unsafe.Add(a, uint32(jY)+8))
	um = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	ni = uk
	nj = um
	nk = ul
	goto gk
k:
	uL = m.G2
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = j3
	uN = m.G2
	uO = m.G2
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	*(*int32)(unsafe.Add(a, uint32(uN))) = uP + 4
	uQ = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j1
	*(*int32)(unsafe.Add(a, uint32(j4)+4)) = j2
	*(*int32)(unsafe.Add(a, uint32(j4)+8)) = e5
	uR = m.G2
	uS = m.G2
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	*(*int32)(unsafe.Add(a, uint32(uR))) = uT + 12
	j5 = 0
	goto j
gl:
	uo = m.G2
	up = m.G2
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	*(*int32)(unsafe.Add(a, uint32(uo))) = uq - 4
	ur = m.G2
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	e4 = ut
	goto gm
gn:
	uv = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	uw = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	ux = *(*int32)(unsafe.Add(a, _consts[9]))
	dt = uv
	du = base.B2i32(uw == 0)
	e5 = ux
	goto gp
gq:
	nl = uy
	goto gr
gs:
	uz = m.G1
	nm = 0
	if base.B2i32(uz == nm)|base.B2i32(e4 == nm) != 0 {
		goto gB
	}
	jZ = dt
gC:
	uC = m.G1
	if uC == 0 {
		goto gD
	}
	e6 = jZ
	goto gt
gB:
	m.StepsLeft = b - 1
	uA = Fn1440(m, e5, dt, 8199, 8)
	a = m.M
	b = m.StepsLeft
	uB = m.G1
	if uB == 1 {
		j1 = dt
		j2 = du
		j3 = 0
		goto k
	}
	jZ = uA
	goto gC
gD:
	j5 = jZ
	goto j
gu:
	m.StepsLeft = b - 1
	uE = Fn1440(m, e5, e6, 7, 20)
	a = m.M
	b = m.StepsLeft
	nn = 1
	uF = m.G1
	if uF == nn {
		j1 = e6
		j2 = du
		j3 = nn
		goto k
	}
	cF = uE
	goto gv
gw:
	no = cF + 12
	*(*int32)(unsafe.Add(a, uint32(no))) = 0
	j0 = no
	goto gx
gy:
	m.StepsLeft = b - 1
	uI = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	uJ = m.G1
	if uJ == 1 {
		j1 = cF
		j2 = j0
		j3 = 2
		goto k
	}
	np = uI
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(cF+16))) = np
	j5 = cF
	goto j
gh:
	nr = cb
	goto gi
bI:
	e7 = bB
	goto bJ
bK:
	if e7 != 0 {
		j9 = e7
		dw = dv
		dx = br
		goto bW
	}
	ns = 127
	nt = int32(uint32(dv)>>22) & ns
	e8 = nt
	e9 = base.B2i32(nt != ns)
	goto bL
bM:
	nu = uZ
	goto bN
bO:
	u0 = m.G1
	if base.B2i32(u0 == 0)|base.B2i32(j == 18) != 0 {
		goto gE
	}
	nv = e8
gF:
	fa = nv
	goto bP
gE:
	m.StepsLeft = b - 1
	u1 = Fn604(m, c)
	a = m.M
	b = m.StepsLeft
	u2 = m.G1
	if u2 == 1 {
		o = e8
		p = e9
		q = c
		r = br
		s = bd
		t = be
		u = d
		v = R
		w = at
		x = ak
		y = bf
		z = h
		A = aR
		B = f
		C = P
		D = Y
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 18
		goto a
	}
	nv = u1
	goto gF
bQ:
	j6 = 0
	if fa < j6 {
		j7 = j6
		goto R
	}
	nw = fa & 16777215
	u4 = *(*int32)(unsafe.Add(a, _consts[76]))
	if u4 <= nw {
		j7 = j6
		goto R
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(nw*12)+uint32(_consts[77])))
	j7 = u5
R:
	u6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if u7&32 != 0 {
		goto gG
	}
	nx = h
gH:
	fb = nx
	fc = u6
	fd = j7
	goto bR
gG:
	u8 = *(*int32)(unsafe.Add(a, uint32(h)))
	nx = u8
	goto gH
bS:
	m.StepsLeft = b - 1
	va = Fn3992(m, fb, fc, fd)
	a = m.M
	b = m.StepsLeft
	vb = m.G1
	if vb == 1 {
		o = fb
		p = fc
		q = c
		r = fd
		s = bd
		t = be
		u = d
		v = R
		w = at
		x = ak
		y = bf
		z = h
		A = aR
		B = f
		C = P
		D = Y
		E = i
		F = T
		G = e
		H = Q
		I = U
		J = g
		K = n
		L = k
		N = l
		O = 19
		goto a
	}
	j8 = va
	goto bT
bU:
	vd = *(*int32)(unsafe.Add(a, uint32(c)))
	ny = vd&-3145729 | j8
	*(*int32)(unsafe.Add(a, uint32(c))) = ny
	nz = ny
	goto bV
bX:
	ka = j9
	goto bY
bZ:
	if ka == 0 {
		goto gI
	}
	if uint32(aR) <= uint32(d) {
		goto gJ
	}
	kb = 0
	nA = kb
	nB = 1
	nC = kb
	nD = d
	bN = base.B2i32(f != 2)
	nE = kb
	bO = c + 8
	goto b0
gI:
	vg = base.B2i32(uint32(d) < uint32(aR))
	if uint32(d) < uint32(aR) {
		nS = vg
		nT = dw
		nU = dx
		nV = bd
		nW = be
		nX = R
		nY = bf
		bg = aR
		nZ = Y
		n0 = T
		n1 = U
		goto cg
	}
	ao = 0
	a2 = dw
	a3 = dx
	az = bd
	aA = be
	aB = R
	aC = at
	ap = ak
	av = bf
	aD = aR
	aE = P
	aF = Y
	aG = T
	aH = Q
	aI = U
	aJ = k
	aK = l
	goto b
gJ:
	ao = 0
	a2 = dw
	a3 = dx
	az = bd
	aA = be
	aB = R
	aC = at
	ap = ak
	av = bf
	aD = aR
	aE = P
	aF = Y
	aG = T
	aH = Q
	aI = U
	aJ = k
	aK = l
	goto b
b2:
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bs+d))))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(nH)+uint32(_consts[79]))))
	ke = base.B2i32(kc == 0)
	bD = kd + 1
	bR = vi
	cG = nH + 17207920
	goto b3
b4:
	if ke != 0 {
		fg = base.B2i32(bR&255 == 0)
		goto b5
	}
	cH = bD - d
	nI = 0
	nJ = base.B2i32(bR&255 == nI)
	if nJ == nI {
		goto gK
	}
	fe = 0
	ff = base.B2i32(f != 2)
	if ff == fe {
		goto gL
	}
	nK = base.B2i32(a5 < e)
	if a5 < e {
		cc = bP
		cd = fe
		ce = ff
		dz = nK
		cf = bC
		cg = a5
		ch = cH
		goto f
	}
	ao = bP
	a2 = fe
	a3 = bs
	az = bD
	aA = ff
	aB = nK
	aC = at
	ap = ak
	av = bC
	aD = bN
	aE = P
	aF = a5
	aG = cH
	aH = Q
	aI = bO
	aJ = k
	aK = l
	goto b
gK:
	cc = cH
	cd = 1
	ce = nJ
	dz = cH
	cf = bC
	cg = a5
	ch = bQ
	goto f
gL:
	cc = bP
	cd = fe
	ce = ff
	dz = cH
	cf = bC
	cg = a5
	ch = cH
	goto f
b6:
	if fg != 0 {
		nN = fg
		nO = bC
		goto cb
	}
	cI = bQ - bP
	goto b7
b8:
	m.StepsLeft = b - 1
	vm = Fn4110(m, ak, c, bP, cI, bC)
	a = m.M
	b = m.StepsLeft
	vn = m.G1
	if vn == 1 {
		o = bP
		p = cI
		q = c
		r = bs
		s = bD
		t = bR
		u = d
		v = cG
		w = at
		x = ak
		y = bC
		z = h
		A = bN
		B = f
		C = P
		D = a5
		E = i
		F = bQ
		G = e
		H = Q
		I = bO
		J = g
		K = n
		L = k
		N = l
		O = 20
		goto a
	}
	dy = vm
	goto b9
ca:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vp&32 != 0 {
		goto gM
	}
	kf = h
gN:
	vr = base.B2i32(kf != d)
	if kf != d {
		ly = vr
		gF = cI
		gG = c
		gH = bs
		gI = bD
		gJ = bR
		gK = d
		gL = cG
		gM = at
		gN = ak
		gO = dy
		gP = h
		gQ = bN
		gR = f
		gS = P
		gT = a5
		gU = i
		gV = bQ
		gW = e
		gX = Q
		gY = bO
		gZ = n
		g0 = k
		g1 = l
		goto D
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bO)))
	vs = base.B2i32(i != nL)
	if i != nL {
		ly = vs
		gF = cI
		gG = c
		gH = bs
		gI = bD
		gJ = bR
		gK = d
		gL = cG
		gM = at
		gN = ak
		gO = dy
		gP = h
		gQ = bN
		gR = f
		gS = P
		gT = a5
		gU = i
		gV = bQ
		gW = e
		gX = Q
		gY = bO
		gZ = n
		g0 = k
		g1 = l
		goto D
	}
	nM = 1
	cc = bs + nM
	cd = nM
	ce = bR
	dz = cG
	cf = dy
	cg = bN + a5
	ch = bQ
	goto f
gM:
	vq = *(*int32)(unsafe.Add(a, uint32(h)))
	kf = vq
	goto gN
cc:
	nP = 0
	nQ = bs + 1
	goto cd
ce:
	fh = bs + 1
	nR = base.B2i32(i != fh)
	if i != fh {
		bP = cc
		kc = cd
		bs = fh
		kd = bD
		nF = ce
		nG = nR
		bC = cf
		a5 = cg
		bQ = ch
		goto b1
	}
	kg = fh
	kh = nR
	goto cf
ch:
	n2 = 0
	n3 = n2
	n4 = 1
	n5 = d
	n6 = n2
	bE = c + 8
	bF = base.B2i32(f != 2)
	goto ci
ck:
	fj = n7
	goto cl
cm:
	m.StepsLeft = b - 1
	vz = Fn639(m, dA, bg, fj, n)
	a = m.M
	b = m.StepsLeft
	vA = m.G1
	if vA == 1 {
		o = bG
		p = fi
		q = c
		r = dA
		s = fj
		t = ki
		u = d
		v = bh
		w = ci
		x = ak
		y = bi
		z = h
		A = bg
		B = f
		C = P
		D = aZ
		E = i
		F = bE
		G = e
		H = Q
		I = bF
		J = g
		K = n
		L = k
		N = l
		O = 21
		goto a
	}
	a6 = vz
	goto cn
co:
	n8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kj = base.B2i32(fi == 0)
	a0 = n8 + dA
	cJ = n8
	goto cp
cq:
	if kj != 0 {
		kl = base.B2i32(uint32(a6-9) < 5)
		goto cr
	}
	bH = a0 - d
	n9 = 1
	cK = base.B2i32(5 <= uint32(a6-9))
	if cK == 0 {
		goto gO
	}
	dB = base.B2i32(a6 != 32)
	if dB == 0 {
		goto gP
	}
	kk = 0
	if f == 2 {
		goto gQ
	}
	if e <= aZ {
		ao = bG
		a2 = kk
		a3 = a0
		az = dB
		aA = bH
		aB = bh
		aC = cK
		ap = ak
		av = bi
		aD = bg
		aE = P
		aF = aZ
		aG = bE
		aH = Q
		aI = bF
		aJ = k
		aK = l
		goto b
	}
	bS = bG
	bT = kk
	cM = dB
	bU = bH
	bV = bH
	bW = cK
	bX = bi
	bY = aZ
	goto c
gO:
	bS = bH
	bT = n9
	cM = a6
	bU = bH
	bV = bh
	bW = cK
	bX = bi
	bY = aZ
	goto c
gP:
	bS = bH
	bT = n9
	cM = dB
	bU = bH
	bV = bh
	bW = cK
	bX = bi
	bY = aZ
	goto c
gQ:
	bS = bG
	bT = kk
	cM = dB
	bU = bH
	bV = bH
	bW = cK
	bX = bi
	bY = aZ
	goto c
cs:
	if kl == 0 {
		goto gR
	}
gS:
	cL = bh - bG
	goto ct
gR:
	vE = base.B2i32(a6 != 32)
	if a6 != 32 {
		ob = vE
		oc = bi
		goto cx
	}
	goto gS
cu:
	m.StepsLeft = b - 1
	vG = Fn4110(m, ak, c, bG, cL, bi)
	a = m.M
	b = m.StepsLeft
	vH = m.G1
	if vH == 1 {
		o = bG
		p = cL
		q = c
		r = a0
		s = a6
		t = cJ
		u = d
		v = bh
		w = ci
		x = ak
		y = bi
		z = h
		A = bg
		B = f
		C = P
		D = aZ
		E = i
		F = bE
		G = e
		H = Q
		I = bF
		J = g
		K = n
		L = k
		N = l
		O = 22
		goto a
	}
	dC = vG
	goto cv
cw:
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if vJ&32 != 0 {
		goto gT
	}
	km = h
gU:
	vL = base.B2i32(km != d)
	if km != d {
		lz = vL
		g3 = cL
		g4 = c
		g5 = a0
		g6 = j
		g7 = a6
		g8 = cJ
		g9 = d
		ha = bh
		hb = ci
		hc = ak
		hd = dC
		he = h
		hf = bg
		hg = f
		hh = P
		hi = aZ
		hj = i
		hk = bE
		hl = e
		hm = Q
		hn = bF
		ho = g
		hp = n
		hq = k
		hr = l
		goto E
	}
	oa = *(*int32)(unsafe.Add(a, uint32(bE)))
	vM = base.B2i32(i != oa)
	if i != oa {
		lz = vM
		g3 = cL
		g4 = c
		g5 = a0
		g6 = j
		g7 = a6
		g8 = cJ
		g9 = d
		ha = bh
		hb = ci
		hc = ak
		hd = dC
		he = h
		hf = bg
		hg = f
		hh = P
		hi = aZ
		hj = i
		hk = bE
		hl = e
		hm = Q
		hn = bF
		ho = g
		hp = n
		hq = k
		hr = l
		goto E
	}
	bS = a0 - d
	bT = 1
	cM = a6
	bU = cJ
	bV = bh
	bW = ci
	bX = dC
	bY = aZ + bF
	goto c
gT:
	vK = *(*int32)(unsafe.Add(a, uint32(h)))
	km = vK
	goto gU
cy:
	od = 0
	oe = a0 - d
	goto cz
cA:
	of = base.B2i32(uint32(a0) < uint32(bg))
	if uint32(a0) < uint32(bg) {
		bG = bS
		fi = bT
		dA = a0
		n7 = of
		ki = bU
		bh = bV
		ci = bW
		bi = bX
		aZ = bY
		goto cj
	}
	kn = of
	goto cB
cD:
	ok = bt + 12
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	if vR&32 != 0 {
		goto gV
	}
	ol = ok
gW:
	om = bt + 8
	vT = *(*int32)(unsafe.Add(a, uint32(om)))
	dE = om
	au = vT
	ay = ol
	fk = 0
	goto cE
gV:
	vS = *(*int32)(unsafe.Add(a, uint32(ok)))
	ol = vS
	goto gW
cF:
	on = vU
	goto cG
cH:
	vV = m.G1
	if base.B2i32(vV == 0)|base.B2i32(j == 23) != 0 {
		goto gX
	}
	ow = fk
gY:
	a1 = ow
	goto cI
gX:
	fl = 0
	vW = m.G1
	if vW == 2 {
		goto gZ
	}
	oo = fl
	op = fl
	oq = fl
g0:
	v4 = m.G1
	if v4 == 2 {
		goto g1
	}
	fm = fl
g2:
	wb = m.G1
	if wb == 0 {
		goto g3
	}
	dF = oo
	dG = op
	fn = oq
g4:
	wf = m.G1
	if dG != 0 {
		goto g5
	}
	or = 1
g6:
	if or != 0 {
		goto g7
	}
	fo = dF
g8:
	wk = m.G1
	if base.B2i32(wk == 0)|base.B2i32(fm == 1) != 0 {
		goto g9
	}
	cR = fo
ha:
	wn = m.G1
	if wn == 0 {
		goto hb
	}
	kq = dG
hc:
	wo = m.G1
	if base.B2i32(wo == 0)|base.B2i32(fm == 2) != 0 {
		goto hd
	}
	ov = kq
he:
	wr = m.G1
	if wr == 0 {
		goto hf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	wB = m.G1
	if wB == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = ay
		u = d
		v = cj
		w = ax
		x = fk
		y = cN
		z = h
		A = aq
		B = f
		C = P
		D = cO
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 23
		goto a
	}
	ow = kv
	goto gY
gZ:
	vX = m.G2
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ - 12
	v0 = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	v2 = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	v3 = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	oo = v1
	op = v3
	oq = v2
	goto g0
m:
	ws = m.G2
	wt = *(*int32)(unsafe.Add(a, uint32(ws)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = kt
	wu = m.G2
	wv = m.G2
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wu))) = ww + 4
	wx = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(wx)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kr
	*(*int32)(unsafe.Add(a, uint32(ku)+4)) = ks
	*(*int32)(unsafe.Add(a, uint32(ku)+8)) = fn
	wy = m.G2
	wz = m.G2
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA + 12
	kv = 0
	goto l
g1:
	v5 = m.G2
	v6 = m.G2
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	*(*int32)(unsafe.Add(a, uint32(v5))) = v7 - 4
	v8 = m.G2
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	fm = wa
	goto g2
g3:
	wc = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	wd = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	we = *(*int32)(unsafe.Add(a, _consts[9]))
	dF = wc
	dG = base.B2i32(wd == 0)
	fn = we
	goto g4
g5:
	or = wf
	goto g6
g7:
	wg = m.G1
	os = 0
	if base.B2i32(wg == os)|base.B2i32(fm == os) != 0 {
		goto hg
	}
	kp = dF
hh:
	wj = m.G1
	if wj == 0 {
		goto hi
	}
	fo = kp
	goto g8
hg:
	m.StepsLeft = b - 1
	wh = Fn1440(m, fn, dF, 8199, 8)
	a = m.M
	b = m.StepsLeft
	wi = m.G1
	if wi == 1 {
		kr = dF
		ks = dG
		kt = 0
		goto m
	}
	kp = wh
	goto hh
hi:
	kv = kp
	goto l
g9:
	m.StepsLeft = b - 1
	wl = Fn1440(m, fn, fo, 7, 20)
	a = m.M
	b = m.StepsLeft
	ot = 1
	wm = m.G1
	if wm == ot {
		kr = fo
		ks = dG
		kt = ot
		goto m
	}
	cR = wl
	goto ha
hb:
	ou = cR + 12
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
	kq = ou
	goto hc
hd:
	m.StepsLeft = b - 1
	wp = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	wq = m.G1
	if wq == 1 {
		kr = cR
		ks = kq
		kt = 2
		goto m
	}
	ov = wp
	goto he
hf:
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(cR+16))) = ov
	kv = cR
	goto l
cJ:
	m.StepsLeft = b - 1
	Fn4109(m, c)
	a = m.M
	b = m.StepsLeft
	wD = m.G1
	if wD == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = ay
		u = d
		v = cj
		w = ax
		x = a1
		y = cN
		z = h
		A = aq
		B = f
		C = P
		D = cO
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 24
		goto a
	}
	goto cK
cL:
	m.StepsLeft = b - 1
	wF = Fn631(m, c, bt)
	a = m.M
	b = m.StepsLeft
	wG = m.G1
	if wG == 1 {
		o = dE
		p = au
		q = c
		r = bt
		s = dD
		t = ay
		u = d
		v = cj
		w = ax
		x = a1
		y = cN
		z = h
		A = aq
		B = f
		C = P
		D = cO
		E = i
		F = cP
		G = e
		H = Q
		I = cQ
		J = g
		K = n
		L = k
		N = l
		O = 25
		goto a
	}
	a7 = wF
	goto cM
cN:
	if !(uint32(aq) <= uint32(d)) {
		ox = d
		oy = d
		bu = base.B2i32(f == 2)
		bj = ax + 12
		bv = c + 8
		goto cO
	}
	ao = 0
	a2 = au
	a3 = bt
	az = a7
	aA = ay
	aB = cj
	aC = ax
	ap = a1
	av = cN
	aD = aq
	aE = P
	aF = cO
	aG = cP
	aH = Q
	aI = cQ
	aJ = k
	aK = l
	goto b
cQ:
	m.StepsLeft = b - 1
	fp = Fn3382(m, ay, au, bZ, aq-bZ, a7)
	a = m.M
	b = m.StepsLeft
	oB = base.B2i32(fp < 0)
	if fp < 0 {
		fw = bZ
		fx = fp
		fy = ck
		fz = cl
		fA = a8
		fB = oB
		goto x
	}
	aS = bZ + fp
	kw = oB
	goto cR
cS:
	m.StepsLeft = b - 1
	wK = Fn3531(m, a7, bZ, aS, aq)
	a = m.M
	b = m.StepsLeft
	wL = m.G1
	if wL == 1 {
		o = bZ
		p = au
		q = c
		r = aS
		s = a7
		t = ay
		u = d
		v = ck
		w = ax
		x = a1
		y = cl
		z = h
		A = aq
		B = f
		C = bu
		D = a8
		E = i
		F = bj
		G = e
		H = kw
		I = bv
		J = g
		K = n
		L = k
		N = l
		O = 26
		goto a
	}
	fq = wK
	goto cT
cU:
	bw = kw
	goto cV
cW:
	if bw != 0 {
		cT = fq
		kz = aS
		ft = ck
		fu = cl
		fv = a8
		goto w
	}
	fr = ck - d
	b0 = aS - ck
	goto cX
cY:
	m.StepsLeft = b - 1
	wP = Fn4110(m, a1, c, fr, b0, cl)
	a = m.M
	b = m.StepsLeft
	wQ = m.G1
	if wQ == 1 {
		o = fr
		p = au
		q = c
		r = aS
		s = a7
		t = ay
		u = d
		v = b0
		w = ax
		x = a1
		y = cl
		z = h
		A = aq
		B = f
		C = bu
		D = a8
		E = i
		F = bj
		G = e
		H = bw
		I = bv
		J = g
		K = n
		L = k
		N = l
		O = 27
		goto a
	}
	b1 = wP
	goto cZ
c0:
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if wS&32 != 0 {
		goto hj
	}
	kx = h
hk:
	wU = base.B2i32(kx != d)
	if kx != d {
		lA = wU
		ht = au
		hu = c
		hv = aS
		hw = j
		hx = a7
		hy = ay
		hz = d
		hA = b0
		hB = ax
		hC = a1
		hD = b1
		hE = h
		hF = aq
		hG = f
		hH = bu
		hI = a8
		hJ = i
		hK = bj
		hL = e
		hM = bw
		hN = bv
		hO = g
		hP = n
		hQ = k
		hR = l
		goto F
	}
	oC = *(*int32)(unsafe.Add(a, uint32(bv)))
	wV = base.B2i32(i != oC)
	if i != oC {
		lA = wV
		ht = au
		hu = c
		hv = aS
		hw = j
		hx = a7
		hy = ay
		hz = d
		hA = b0
		hB = ax
		hC = a1
		hD = b1
		hE = h
		hF = aq
		hG = f
		hH = bu
		hI = a8
		hJ = i
		hK = bj
		hL = e
		hM = bw
		hN = bv
		hO = g
		hP = n
		hQ = k
		hR = l
		goto F
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if wW&32 != 0 {
		goto hl
	}
	ky = bj
hm:
	wY = base.B2i32(ky != ay)
	if ky != ay {
		lB = wY
		hT = au
		hU = c
		hV = aS
		hW = j
		hX = a7
		hY = ay
		hZ = d
		h0 = b0
		h1 = ax
		h2 = a1
		h3 = b1
		h4 = h
		h5 = aq
		h6 = f
		h7 = bu
		h8 = a8
		h9 = i
		ia = bj
		ib = e
		ic = bw
		id = bv
		ie = g
		ig = n
		ih = k
		ii = l
		goto G
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	wZ = base.B2i32(au != oD)
	if au != oD {
		lB = wZ
		hT = au
		hU = c
		hV = aS
		hW = j
		hX = a7
		hY = ay
		hZ = d
		h0 = b0
		h1 = ax
		h2 = a1
		h3 = b1
		h4 = h
		h5 = aq
		h6 = f
		h7 = bu
		h8 = a8
		h9 = i
		ia = bj
		ib = e
		ic = bw
		id = bv
		ie = g
		ig = n
		ih = k
		ii = l
		goto G
	}
	cS = au + aS
	if bu != 0 {
		goto hn
	}
	fs = a8 + 1
	oE = base.B2i32(e <= fs)
	if e <= fs {
		fw = cS
		fx = oE
		fy = cS
		fz = b1
		fA = fs
		fB = bw
		goto x
	}
	oF = cS
	oG = oE
	oH = cS
	oI = fs
	goto c1
hj:
	wT = *(*int32)(unsafe.Add(a, uint32(h)))
	kx = wT
	goto hk
hl:
	wX = *(*int32)(unsafe.Add(a, uint32(bj)))
	ky = wX
	goto hm
hn:
	cT = cS
	kz = aS
	ft = cS
	fu = b1
	fv = a8
	goto w
c2:
	oJ = base.B2i32(uint32(cT) < uint32(aq))
	if uint32(cT) < uint32(aq) {
		bZ = cT
		oz = oJ
		ck = ft
		cl = fu
		a8 = fv
		oA = bw
		goto cP
	}
	oK = oJ
	goto c3
c4:
	ao = fw - d
	a2 = au
	a3 = fx
	az = a7
	aA = ay
	aB = fy
	aC = ax
	ap = a1
	av = fz
	aD = aq
	aE = bu
	aF = fA
	aG = bj
	aH = fB
	aI = bv
	aJ = k
	aK = l
	goto b
c6:
	fC = oL
	goto c7
c8:
	oM = w3
	goto c9
da:
	w4 = m.G1
	if base.B2i32(w4 == 0)|base.B2i32(j == 28) != 0 {
		goto ho
	}
	oV = fC
hp:
	bo = oV
	goto db
ho:
	oN = 0
	w5 = m.G1
	if w5 == 2 {
		goto hq
	}
	fD = i
	oP = oN
hr:
	xc = m.G1
	if xc == 2 {
		goto hs
	}
	oQ = oN
ht:
	xj = m.G1
	if xj == 0 {
		goto hu
	}
	kA = oP
hv:
	xl = m.G1
	oR = 0
	if base.B2i32(xl == oR)|base.B2i32(oQ == oR) != 0 {
		goto hw
	}
	oS = fD
hx:
	xo = m.G1
	if xo == 0 {
		goto hy
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	xy = m.G1
	if xy == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = cW
		u = d
		v = cm
		w = cX
		x = fC
		y = cY
		z = h
		A = aO
		B = f
		C = bk
		D = cZ
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 28
		goto a
	}
	oV = oU
	goto hp
hq:
	w6 = m.G2
	w7 = m.G2
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)))
	*(*int32)(unsafe.Add(a, uint32(w6))) = w8 - 8
	w9 = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(w9)))
	xa = *(*int32)(unsafe.Add(a, uint32(oO)))
	xb = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	fD = xa
	oP = xb
	goto hr
hz:
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xq))) = 0
	xr = m.G2
	xs = m.G2
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	*(*int32)(unsafe.Add(a, uint32(xr))) = xt + 4
	xu = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(xu)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = fD
	*(*int32)(unsafe.Add(a, uint32(oT)+4)) = kA
	xv = m.G2
	xw = m.G2
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	*(*int32)(unsafe.Add(a, uint32(xv))) = xx + 8
	oU = 0
	goto S
hs:
	xd = m.G2
	xe = m.G2
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	*(*int32)(unsafe.Add(a, uint32(xd))) = xf - 4
	xg = m.G2
	xh = *(*int32)(unsafe.Add(a, uint32(xg)))
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	oQ = xi
	goto ht
hu:
	xk = *(*int32)(unsafe.Add(a, _consts[5]))
	kA = xk
	goto hv
hw:
	m.StepsLeft = b - 1
	xm = Fn169(m, kA, fD)
	a = m.M
	b = m.StepsLeft
	xn = m.G1
	if xn == 1 {
		goto hz
	}
	oS = xm
	goto hx
hy:
	oU = oS
	goto S
dc:
	m.StepsLeft = b - 1
	Fn4109(m, c)
	a = m.M
	b = m.StepsLeft
	xA = m.G1
	if xA == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = cW
		u = d
		v = cm
		w = cX
		x = bo
		y = cY
		z = h
		A = aO
		B = f
		C = bk
		D = cZ
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 29
		goto a
	}
	goto dd
de:
	oW = 0
	xC = m.G1
	if xC == 2 {
		goto hA
	}
	fE = c
	oY = oW
hB:
	xJ = m.G1
	if xJ != 0 {
		goto hC
	}
	fF = 0
hD:
	xK = m.G1
	xL = m.G1
	if xL == 2 {
		goto hE
	}
	oZ = oW
hF:
	if base.B2i32(xK == 0)|base.B2i32(oZ == 0) != 0 {
		goto hG
	}
	kB = fE
hH:
	xU = m.G1
	if xU == 0 {
		goto hI
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	x6 = m.G1
	if x6 == 1 {
		o = dH
		p = dI
		q = c
		r = cU
		s = cV
		t = cW
		u = d
		v = cm
		w = cX
		x = bo
		y = cY
		z = h
		A = aO
		B = f
		C = bk
		D = cZ
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 30
		goto a
	}
	bI = o2
	goto df
hJ:
	xX = m.G2
	xY = *(*int32)(unsafe.Add(a, uint32(xX)))
	*(*int32)(unsafe.Add(a, uint32(xY))) = 0
	xZ = m.G2
	x0 = m.G2
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)))
	*(*int32)(unsafe.Add(a, uint32(xZ))) = x1 + 4
	x2 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(x2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = fE
	*(*int32)(unsafe.Add(a, uint32(o1)+4)) = fF
	x3 = m.G2
	x4 = m.G2
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	*(*int32)(unsafe.Add(a, uint32(x3))) = x5 + 8
	o2 = 0
	goto T
hA:
	xD = m.G2
	xE = m.G2
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = xF - 8
	xG = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(xG)))
	xH = *(*int32)(unsafe.Add(a, uint32(oX)))
	xI = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	fE = xH
	oY = xI
	goto hB
hC:
	fF = oY
	goto hD
hE:
	xM = m.G2
	xN = m.G2
	xO = *(*int32)(unsafe.Add(a, uint32(xN)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = xO - 4
	xP = m.G2
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	oZ = xR
	goto hF
hG:
	m.StepsLeft = b - 1
	xS = Fn604(m, fE)
	a = m.M
	b = m.StepsLeft
	xT = m.G1
	if xT == 1 {
		goto hJ
	}
	kB = xS
	goto hH
hI:
	if kB < 0 {
		kC = fF
		goto U
	}
	o0 = kB & 16777215
	xV = *(*int32)(unsafe.Add(a, _consts[76]))
	if xV <= o0 {
		kC = fF
		goto U
	}
	xW = *(*int32)(unsafe.Add(a, uint32(o0*12)+uint32(_consts[77])))
	kC = xW
U:
	o2 = kC
	goto T
dg:
	if !(uint32(aO) <= uint32(d)) {
		o3 = d
		b2 = c + 8
		b3 = base.B2i32(f == 2)
		goto dh
	}
	ao = 0
	a2 = bI
	a3 = cU
	az = cV
	aA = cW
	aB = cm
	aC = cX
	ap = bo
	av = cY
	aD = aO
	aE = bk
	aF = cZ
	aG = bl
	aH = bm
	aI = bn
	aJ = k
	aK = l
	goto b
dj:
	m.StepsLeft = b - 1
	x9 = Fn637(m, bx, aO, bI)
	a = m.M
	b = m.StepsLeft
	ya = m.G1
	if ya == 1 {
		o = bx
		p = bI
		q = c
		r = kD
		s = kE
		t = b2
		u = d
		v = b3
		w = dJ
		x = bo
		y = c0
		z = h
		A = aO
		B = f
		C = bk
		D = bJ
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 31
		goto a
	}
	by = x9
	goto dk
dl:
	yc = base.B2i32(by <= 0)
	if by <= 0 {
		fJ = bx
		fK = by
		fL = yc
		fM = dJ
		fN = c0
		fO = bJ
		goto y
	}
	fG = bx - d
	goto dm
dn:
	m.StepsLeft = b - 1
	ye = Fn4110(m, bo, c, fG, by, c0)
	a = m.M
	b = m.StepsLeft
	yf = m.G1
	if yf == 1 {
		o = bx
		p = bI
		q = c
		r = by
		s = fG
		t = b2
		u = d
		v = b3
		w = dJ
		x = bo
		y = c0
		z = h
		A = aO
		B = f
		C = bk
		D = bJ
		E = i
		F = bl
		G = e
		H = bm
		I = bn
		J = g
		K = n
		L = k
		N = l
		O = 32
		goto a
	}
	c1 = ye
	goto do
dp:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dK = base.B2i32(o4&32 == 0)
	if o4&32 == 0 {
		goto hK
	}
	yh = *(*int32)(unsafe.Add(a, uint32(h)))
	o5 = yh
hL:
	if o5 != d {
		lC = bx
		ik = bI
		il = c
		im = by
		in = j
		io = h
		ip = b2
		iq = d
		ir = b3
		is = dK
		it = bo
		iu = c1
		iv = h
		iw = aO
		ix = f
		iy = bk
		iz = bJ
		iA = i
		iB = bl
		iC = e
		iD = bm
		iE = bn
		iF = g
		iG = n
		iH = k
		iI = l
		goto H
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	fH = base.B2i32(i != o6)
	if i != o6 {
		lC = bx
		ik = bI
		il = c
		im = by
		in = j
		io = fH
		ip = b2
		iq = d
		ir = b3
		is = dK
		it = bo
		iu = c1
		iv = h
		iw = aO
		ix = f
		iy = bk
		iz = bJ
		iA = i
		iB = bl
		iC = e
		iD = bm
		iE = bn
		iF = g
		iG = n
		iH = k
		iI = l
		goto H
	}
	dL = bx + by
	if b3 == 0 {
		goto hM
	}
	kF = bJ
hN:
	o7 = base.B2i32(uint32(dL) < uint32(aO))
	if uint32(dL) < uint32(aO) {
		bx = dL
		kD = o7
		kE = fH
		dJ = dK
		c0 = c1
		bJ = kF
		goto di
	}
	o8 = dL
	o9 = o7
	pa = fH
	pb = dK
	pc = kF
	goto dq
hK:
	o5 = h
	goto hL
hM:
	fI = bJ + 1
	yi = base.B2i32(e <= fI)
	if e <= fI {
		fJ = dL
		fK = yi
		fL = fH
		fM = dK
		fN = c1
		fO = fI
		goto y
	}
	kF = fI
	goto hN
dr:
	ao = fJ - d
	a2 = bI
	a3 = fK
	az = fL
	aA = b2
	aB = b3
	aC = fM
	ap = bo
	av = fN
	aD = aO
	aE = bk
	aF = fO
	aG = bl
	aH = bm
	aI = bn
	aJ = k
	aK = l
	goto b
dt:
	pg = 0
	dT = pg
	fQ = pg
	fR = i
	goto du
dv:
	ph = yl
	goto dw
dx:
	ym = m.G1
	if base.B2i32(ym == 0)|base.B2i32(j == 33) != 0 {
		goto hO
	}
	pq = fQ
hP:
	y3 = m.G1
	if y3 != 0 {
		goto hQ
	}
	pr = c + 8
	y4 = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = pr
	pt = y4
hR:
	kO = ps
	Z = pq
	ai = pt
	goto dy
hO:
	fS = 0
	yn = m.G1
	if yn == 2 {
		goto hS
	}
	pi = fS
	pj = fS
	pk = fS
hT:
	yv = m.G1
	if yv == 2 {
		goto hU
	}
	fT = fS
hV:
	yC = m.G1
	if yC == 0 {
		goto hW
	}
	dU = pi
	dV = pj
	fU = pk
hX:
	yG = m.G1
	if dV != 0 {
		goto hY
	}
	pl = 1
hZ:
	if pl != 0 {
		goto h0
	}
	fV = dU
h1:
	yL = m.G1
	if base.B2i32(yL == 0)|base.B2i32(fT == 1) != 0 {
		goto h2
	}
	c4 = fV
h3:
	yO = m.G1
	if yO == 0 {
		goto h4
	}
	kI = dV
h5:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(fT == 2) != 0 {
		goto h6
	}
	pp = kI
h7:
	yS = m.G1
	if yS == 0 {
		goto h8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	y2 = m.G1
	if y2 == 1 {
		o = dT
		p = fP
		q = c
		r = c2
		s = dM
		t = dN
		u = d
		v = c3
		w = ah
		x = fQ
		y = dO
		z = h
		A = ag
		B = f
		C = dP
		D = dQ
		E = i
		F = dR
		G = e
		H = fR
		I = dS
		J = g
		K = n
		L = k
		N = l
		O = 33
		goto a
	}
	pq = kN
	goto hP
hS:
	yo = m.G2
	yp = m.G2
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yo))) = yq - 12
	yr = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(yr)))
	ys = *(*int32)(unsafe.Add(a, uint32(kG)))
	yt = *(*int32)(unsafe.Add(a, uint32(kG)+8))
	yu = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	pi = ys
	pj = yu
	pk = yt
	goto hT
o:
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = kL
	yV = m.G2
	yW = m.G2
	yX = *(*int32)(unsafe.Add(a, uint32(yW)))
	*(*int32)(unsafe.Add(a, uint32(yV))) = yX + 4
	yY = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(yY)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kJ
	*(*int32)(unsafe.Add(a, uint32(kM)+4)) = kK
	*(*int32)(unsafe.Add(a, uint32(kM)+8)) = fU
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 + 12
	kN = 0
	goto n
hU:
	yw = m.G2
	yx = m.G2
	yy = *(*int32)(unsafe.Add(a, uint32(yx)))
	*(*int32)(unsafe.Add(a, uint32(yw))) = yy - 4
	yz = m.G2
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	fT = yB
	goto hV
hW:
	yD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	yE = Fn1448(m, 8)
	a = m.M
	b = m.StepsLeft
	yF = *(*int32)(unsafe.Add(a, _consts[9]))
	dU = yD
	dV = base.B2i32(yE == 0)
	fU = yF
	goto hX
hY:
	pl = yG
	goto hZ
h0:
	yH = m.G1
	pm = 0
	if base.B2i32(yH == pm)|base.B2i32(fT == pm) != 0 {
		goto h9
	}
	kH = dU
ia:
	yK = m.G1
	if yK == 0 {
		goto ib
	}
	fV = kH
	goto h1
h9:
	m.StepsLeft = b - 1
	yI = Fn1440(m, fU, dU, 8199, 8)
	a = m.M
	b = m.StepsLeft
	yJ = m.G1
	if yJ == 1 {
		kJ = dU
		kK = dV
		kL = 0
		goto o
	}
	kH = yI
	goto ia
ib:
	kN = kH
	goto n
h2:
	m.StepsLeft = b - 1
	yM = Fn1440(m, fU, fV, 7, 20)
	a = m.M
	b = m.StepsLeft
	pn = 1
	yN = m.G1
	if yN == pn {
		kJ = fV
		kK = dV
		kL = pn
		goto o
	}
	c4 = yM
	goto h3
h4:
	po = c4 + 12
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	kI = po
	goto h5
h6:
	m.StepsLeft = b - 1
	yQ = Fn1544(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	yR = m.G1
	if yR == 1 {
		kJ = c4
		kK = kI
		kL = 2
		goto o
	}
	pp = yQ
	goto h7
h8:
	*(*int32)(unsafe.Add(a, uint32(c4+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c4+16))) = pp
	kN = c4
	goto n
hQ:
	ps = fP
	pt = fR
	goto hR
dz:
	kP = 0
	y6 = m.G1
	if y6 == 2 {
		goto ic
	}
	fX = c2
	kQ = c
	kR = kP
	kS = kP
id:
	zf = m.G1
	zg = m.G1
	if zg == 2 {
		goto ie
	}
	pu = kP
ig:
	if base.B2i32(zf == 0)|base.B2i32(pu == 0) != 0 {
		goto ih
	}
	px = fX
ii:
	zp = m.G1
	if zp == 0 {
		goto ij
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	zz = m.G1
	if zz == 1 {
		o = dT
		p = kO
		q = c
		r = c2
		s = dM
		t = dN
		u = d
		v = c3
		w = ah
		x = Z
		y = dO
		z = h
		A = ag
		B = f
		C = dP
		D = dQ
		E = i
		F = dR
		G = e
		H = ai
		I = dS
		J = g
		K = n
		L = k
		N = l
		O = 34
		goto a
	}
	fZ = py
	goto dA
ic:
	y7 = m.G2
	y8 = m.G2
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)))
	*(*int32)(unsafe.Add(a, uint32(y7))) = y9 - 16
	za = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(za)))
	zb = *(*int32)(unsafe.Add(a, uint32(fW)))
	zc = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	zd = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	ze = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = zb
	kQ = zc
	kR = zd
	kS = ze
	goto id
ik:
	zq = m.G2
	zr = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = pw
	zs = m.G2
	zt = m.G2
	zu = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zs))) = zu + 4
	zv = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(zv)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = fX
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = kQ
	*(*int32)(unsafe.Add(a, uint32(fY)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = kS
	zw = m.G2
	zx = m.G2
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	*(*int32)(unsafe.Add(a, uint32(zw))) = zy + 16
	py = 0
	goto V
ie:
	zh = m.G2
	zi = m.G2
	zj = *(*int32)(unsafe.Add(a, uint32(zi)))
	*(*int32)(unsafe.Add(a, uint32(zh))) = zj - 4
	zk = m.G2
	zl = *(*int32)(unsafe.Add(a, uint32(zk)))
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	pu = zm
	goto ig
ih:
	pv = 1
	pw = 0
	m.StepsLeft = b - 1
	zn = Fn3394(m, fX, kQ, kR, kS, pv, pw)
	a = m.M
	b = m.StepsLeft
	zo = m.G1
	if zo == pv {
		goto ik
	}
	px = zn
	goto ii
ij:
	py = px
	goto V
dB:
	pz = base.B2i32(fZ < 0)
	if fZ < 0 {
		ao = dT
		a2 = pz
		a3 = c2
		az = dM
		aA = dN
		aB = c3
		aC = ah
		ap = Z
		av = dO
		aD = ag
		aE = dP
		aF = dQ
		aG = dR
		aH = ai
		aI = dS
		aJ = k
		aK = l
		goto b
	}
	kT = 0
	pA = kT
	pB = pz
	pC = kT
	pD = kT
	aj = c + 8
	ar = ai + 1
	goto dC
dE:
	dW = *(*int32)(unsafe.Add(a, _consts[9]))
	zC = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	cp = zC
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if zD != 0 {
		goto im
	}
in:
	zF = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	if zG&2147418113 == 1717960705 {
		goto io
	}
	pI = cp + 28
	zH = *(*int32)(unsafe.Add(a, uint32(dW)))
	zI = *(*int32)(unsafe.Add(a, uint32(dW+4)))
	if uint32(pI) < uint32(zH+zI<<2) {
		cp = pI
		goto il
	}
W:
	pL = dW + 52
ip:
	pM = 2
	kW = *(*int32)(unsafe.Add(a, uint32(pL)))
	if kW == 0 {
		b4 = pM
		goto X
	}
	zO = *(*int32)(unsafe.Add(a, uint32(kW)))
	if zO&61440 != 8192 {
		b4 = pM
		goto X
	}
	zP = *(*int32)(unsafe.Add(a, uint32(kW+12)))
	b4 = zP
X:
	if Z == 0 {
		goto iq
	}
ir:
	pO = b4 + 24
	zQ = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(zQ)))
	f1 = base.B2i32(al != pP)
	c5 = pP
	S = b4
	an = pO
	goto dF
p:
	zN = *(*int32)(unsafe.Add(a, uint32(dW+48)))
	if zN == f0 {
		goto W
	}
	pL = f0 - 8
	goto ip
io:
	zM = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	pK = *(*int32)(unsafe.Add(a, uint32(zM+4)))
	if pK == 0 {
		goto W
	}
	f0 = pK
	goto p
is:
	kU = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	if zJ&2 != 0 {
		f0 = kU
		goto p
	}
	pJ = kU
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zK = *(*int32)(unsafe.Add(a, uint32(pJ-4)))
	kV = zK & -4
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(kV))))
	if zL&2 == 0 {
		pJ = kV
		goto it
	}
	f0 = kV
	goto p
im:
	zE = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if zE != 0 {
		goto is
	}
	goto in
iq:
	if b4 == 0 {
		goto q
	}
	if b4&3 != 0 {
		goto q
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if pN&31 == 27 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = pN | 16384
q:
	goto ir
dG:
	if f1 != 0 {
		c7 = cn
		k8 = f1
		cr = c5
		c8 = a9
		dZ = co
		goto z
	}
	zS = *(*int32)(unsafe.Add(a, uint32(S+28)))
	pQ = *(*int32)(unsafe.Add(a, uint32(zS)))
	pR = base.B2i32(al != pQ)
	if al != pQ {
		c7 = cn
		k8 = pR
		cr = c5
		c8 = a9
		dZ = co
		goto z
	}
	f2 = pR
	goto dH
dI:
	pS = zT
	goto dJ
dK:
	zU = m.G1
	if base.B2i32(zU == 0)|base.B2i32(j == 35) != 0 {
		goto iu
	}
	f3 = co
iv:
	zX = m.G1
	if zX == 0 {
		goto iw
	}
	f5 = cn
	kX = f2
	kY = c5
ix:
	z1 = m.G1
	if base.B2i32(z1 == 0)|base.B2i32(j == 36) != 0 {
		goto iy
	}
iz:
	z3 = m.G1
	if z3 == 0 {
		goto iA
	}
	cq = f5
	pZ = kX
	bK = kY
	c6 = f3
	goto dL
iu:
	pT = 0
	m.StepsLeft = b - 1
	zV = Fn4110(m, Z, c, pT, pT, co)
	a = m.M
	b = m.StepsLeft
	zW = m.G1
	if zW == 1 {
		o = cn
		p = f2
		q = c
		r = c5
		s = a9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = co
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 35
		goto a
	}
	f3 = zV
	goto iv
iw:
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	pU = 0
	pV = base.B2i32(zY&32 == pU)
	if pV == pU {
		goto iB
	}
	f4 = h
iC:
	if f4 == 0 {
		goto iD
	}
	pY = pV
iE:
	z0 = *(*int32)(unsafe.Add(a, _consts[80]))
	f5 = z0
	kX = pY
	kY = f4
	goto ix
iB:
	zZ = *(*int32)(unsafe.Add(a, uint32(h)))
	f4 = zZ
	goto iC
iD:
	pW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	pX = base.B2i32(i == pW)
	if i == pW {
		gx = cn
		lu = pX
		gy = f4
		gz = a9
		gA = f3
		gB = al
		gC = am
		gD = aT
		gE = aP
		goto B
	}
	pY = pX
	goto iE
iy:
	m.StepsLeft = b - 1
	Fn1016(m, f5, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	z2 = m.G1
	if z2 == 1 {
		o = f5
		p = kX
		q = c
		r = kY
		s = a9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = f3
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 36
		goto a
	}
	goto iz
iA:
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	f6 = pZ
	goto dN
dO:
	if f6 != 0 {
		dX = cq
		p7 = f6
		dY = c6
		goto dZ
	}
	f7 = cq + d
	goto dP
dQ:
	z7 = m.G1
	if z7 == 2 {
		goto iF
	}
	f8 = f7
	k0 = ag
	k1 = n
iG:
	Af = m.G1
	Ag = m.G1
	if Ag == 2 {
		goto iH
	}
	p0 = 0
iI:
	if base.B2i32(Af == 0)|base.B2i32(p0 == 0) != 0 {
		goto iJ
	}
	p1 = f8
iK:
	Ap = m.G1
	if Ap == 0 {
		goto iL
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Az = m.G1
	if Az == 1 {
		o = cq
		p = f7
		q = c
		r = bK
		s = a9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = c6
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 37
		goto a
	}
	f9 = p2
	goto dR
iF:
	z8 = m.G2
	z9 = m.G2
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	*(*int32)(unsafe.Add(a, uint32(z8))) = Aa - 12
	Ab = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = *(*int32)(unsafe.Add(a, uint32(kZ)))
	Ad = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	Ae = *(*int32)(unsafe.Add(a, uint32(kZ)+8))
	f8 = Ac
	k0 = Ad
	k1 = Ae
	goto iG
iM:
	Aq = m.G2
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = 0
	As = m.G2
	At = m.G2
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(As))) = Au + 4
	Av = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(Av)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = f8
	*(*int32)(unsafe.Add(a, uint32(k2)+4)) = k0
	*(*int32)(unsafe.Add(a, uint32(k2)+8)) = k1
	Aw = m.G2
	Ax = m.G2
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)))
	*(*int32)(unsafe.Add(a, uint32(Aw))) = Ay + 12
	p2 = 0
	goto Y
iH:
	Ah = m.G2
	Ai = m.G2
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Aj - 4
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	Am = *(*int32)(unsafe.Add(a, uint32(Al)))
	p0 = Am
	goto iI
iJ:
	m.StepsLeft = b - 1
	An = Fn3529(m, f8, k0, k1)
	a = m.M
	b = m.StepsLeft
	Ao = m.G1
	if Ao == 1 {
		goto iM
	}
	p1 = An
	goto iK
iL:
	p2 = p1
	goto Y
dS:
	m.StepsLeft = b - 1
	AB = Fn4110(m, Z, c, cq, f9, c6)
	a = m.M
	b = m.StepsLeft
	AC = m.G1
	if AC == 1 {
		o = cq
		p = f9
		q = c
		r = bK
		s = a9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = c6
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 38
		goto a
	}
	ga = AB
	goto dT
dU:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p4 = base.B2i32(p3&32 == 0)
	if p3&32 == 0 {
		goto iN
	}
	AE = *(*int32)(unsafe.Add(a, uint32(h)))
	p5 = AE
iO:
	if p5 == d {
		goto iP
	}
iQ:
	AG = *(*int32)(unsafe.Add(a, _consts[80]))
	gb = AG
	k3 = p4
	goto dV
iN:
	p5 = h
	goto iO
iP:
	p6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	AF = base.B2i32(i == p6)
	if i == p6 {
		qj = AF
		qk = p4
		lb = bK
		lc = a9
		ld = ga
		bz = al
		goto eb
	}
	goto iQ
dW:
	m.StepsLeft = b - 1
	Fn1016(m, gb, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		o = gb
		p = k3
		q = c
		r = bK
		s = a9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = ga
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 39
		goto a
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	p8 = 1
	p9 = base.B2i32(al != ai)
	if p9 != 0 {
		gc = d + al
		gd = p8
		goto d1
	}
	ct = dX
	gq = p9
	cu = bK
	cv = p8
	cw = dY
	b7 = ar
	cx = am
	cy = aT
	cz = aP
	goto i
d2:
	AM = m.G1
	if AM == 2 {
		goto iR
	}
	ge = gc
	k5 = ag
	k6 = n
iS:
	AU = m.G1
	AV = m.G1
	if AV == 2 {
		goto iT
	}
	qa = 0
iU:
	if base.B2i32(AU == 0)|base.B2i32(qa == 0) != 0 {
		goto iV
	}
	qb = ge
iW:
	A4 = m.G1
	if A4 == 0 {
		goto iX
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Be = m.G1
	if Be == 1 {
		o = dX
		p = gc
		q = c
		r = bK
		s = gd
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = dY
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 40
		goto a
	}
	gf = qc
	goto d3
iR:
	AN = m.G2
	AO = m.G2
	AP = *(*int32)(unsafe.Add(a, uint32(AO)))
	*(*int32)(unsafe.Add(a, uint32(AN))) = AP - 12
	AQ = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(AQ)))
	AR = *(*int32)(unsafe.Add(a, uint32(k4)))
	AS = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	AT = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	ge = AR
	k5 = AS
	k6 = AT
	goto iS
iY:
	A5 = m.G2
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)))
	*(*int32)(unsafe.Add(a, uint32(A6))) = 0
	A7 = m.G2
	A8 = m.G2
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A7))) = A9 + 4
	Ba = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(Ba)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = ge
	*(*int32)(unsafe.Add(a, uint32(k7)+4)) = k5
	*(*int32)(unsafe.Add(a, uint32(k7)+8)) = k6
	Bb = m.G2
	Bc = m.G2
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bb))) = Bd + 12
	qc = 0
	goto Z
iT:
	AW = m.G2
	AX = m.G2
	AY = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AW))) = AY - 4
	AZ = m.G2
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)))
	A1 = *(*int32)(unsafe.Add(a, uint32(A0)))
	qa = A1
	goto iU
iV:
	m.StepsLeft = b - 1
	A2 = Fn3529(m, ge, k5, k6)
	a = m.M
	b = m.StepsLeft
	A3 = m.G1
	if A3 == 1 {
		goto iY
	}
	qb = A2
	goto iW
iX:
	qc = qb
	goto Z
d4:
	ct = dX
	gq = gf
	cu = bK
	cv = gd
	cw = dY
	b7 = gf + al
	cx = am
	cy = aT
	cz = aP
	goto i
d5:
	gg = k8
	goto d6
d7:
	m.StepsLeft = b - 1
	Bi = Fn4110(m, Z, c, c7, gg, dZ)
	a = m.M
	b = m.StepsLeft
	Bj = m.G1
	if Bj == 1 {
		o = c7
		p = gg
		q = c
		r = cr
		s = c8
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = dZ
		z = h
		A = ag
		B = f
		C = al
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = aT
		J = g
		K = n
		L = aP
		N = ar
		O = 41
		goto a
	}
	gh = Bi
	goto d8
d9:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k9 = base.B2i32(qd&32 == 0)
	if qd&32 == 0 {
		goto iZ
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(h)))
	la = Bl
i0:
	Bm = base.B2i32(la != d)
	if la != d {
		lD = Bm
		iK = k9
		iL = c
		iM = cr
		iN = j
		iO = c8
		iP = S
		iQ = d
		iR = an
		iS = ah
		iT = Z
		iU = gh
		iV = h
		iW = ag
		iX = f
		iY = al
		iZ = am
		i0 = i
		i1 = aj
		i2 = e
		i3 = ai
		i4 = aT
		i5 = g
		i6 = n
		i7 = aP
		i8 = ar
		goto I
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aj)))
	Bn = base.B2i32(i != qe)
	if i != qe {
		lD = Bn
		iK = k9
		iL = c
		iM = cr
		iN = j
		iO = c8
		iP = S
		iQ = d
		iR = an
		iS = ah
		iT = Z
		iU = gh
		iV = h
		iW = ag
		iX = f
		iY = al
		iZ = am
		i0 = i
		i1 = aj
		i2 = e
		i3 = ai
		i4 = aT
		i5 = g
		i6 = n
		i7 = aP
		i8 = ar
		goto I
	}
	qf = *(*int32)(unsafe.Add(a, uint32(S+28)))
	Bo = *(*int32)(unsafe.Add(a, uint32(qf)))
	qg = qf
	qh = k9
	qi = Bo
	goto ea
iZ:
	la = h
	goto i0
ec:
	ql = S + 20
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	gi = base.B2i32(qm < 2)
	le = qm
	b5 = ql
	goto ed
ee:
	if gi != 0 {
		qA = gi
		lh = le
		gl = lb
		qB = lc
		gm = ld
		gn = aP
		goto es
	}
	qn = 4
	qo = 1
	goto ef
eh:
	Bs = *(*int32)(unsafe.Add(a, uint32(an)))
	qr = *(*int32)(unsafe.Add(a, uint32(Bs+b6)))
	da = qr
	cs = base.B2i32(qr == -1)
	goto ei
ej:
	if cs != 0 {
		d2 = lf
		qu = da
		lg = d0
		goto ep
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(S+28)))
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu+b6)))
	db = Bv - da
	goto ek
el:
	m.StepsLeft = b - 1
	Bx = Fn4110(m, Z, c, da, db, d0)
	a = m.M
	b = m.StepsLeft
	By = m.G1
	if By == 1 {
		o = b6
		p = db
		q = c
		r = da
		s = c9
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = d0
		z = h
		A = ag
		B = f
		C = bz
		D = am
		E = i
		F = aj
		G = e
		H = ai
		I = b5
		J = g
		K = n
		L = cs
		N = ar
		O = 42
		goto a
	}
	gj = Bx
	goto em
en:
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if BA&32 != 0 {
		goto i1
	}
	d1 = h
i2:
	if d1 != d {
		lE = b6
		ja = db
		jb = c
		jc = d1
		jd = j
		je = c9
		jf = S
		jg = d
		jh = an
		ji = ah
		jj = Z
		jk = gj
		jl = h
		jm = ag
		jn = f
		jo = bz
		jp = am
		jq = i
		jr = aj
		js = e
		jt = ai
		ju = b5
		jv = g
		jw = n
		jx = cs
		jy = ar
		goto J
	}
	BC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if i != BC {
		lE = b6
		ja = db
		jb = c
		jc = d1
		jd = j
		je = c9
		jf = S
		jg = d
		jh = an
		ji = ah
		jj = Z
		jk = gj
		jl = h
		jm = ag
		jn = f
		jo = bz
		jp = am
		jq = i
		jr = aj
		js = e
		jt = ai
		ju = b5
		jv = g
		jw = n
		jx = cs
		jy = ar
		goto J
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b5)))
	qs = BD
	qt = d1
	goto eo
i1:
	BB = *(*int32)(unsafe.Add(a, uint32(h)))
	d1 = BB
	goto i2
eq:
	qv = b6 + 4
	gk = c9 + 1
	qw = base.B2i32(gk < d2)
	if gk < d2 {
		b6 = qv
		lf = d2
		qp = qw
		c9 = gk
		d0 = lg
		qq = cs
		goto eg
	}
	qx = qv
	qy = qw
	qz = gk
	goto er
et:
	li = 0
	if f == 2 {
		goto i3
	}
	gp = am + 1
	qC = base.B2i32(e <= gp)
	if e <= gp {
		gx = bz
		lu = qC
		gy = gl
		gz = li
		gA = gm
		gB = bz
		gC = gp
		gD = b5
		gE = gn
		goto B
	}
	qD = bz
	qE = qC
	qF = li
	qG = gp
	goto eu
i3:
	ct = bz
	gq = lh
	cu = gl
	cv = li
	cw = gm
	b7 = bz
	cx = am
	cy = b5
	cz = gn
	goto i
ev:
	d3 = gq
	goto ew
ex:
	if d3 != 0 {
		goto A
	}
	if S == 0 {
		goto r
	}
	if S&3 != 0 {
		goto r
	}
	qH = *(*int32)(unsafe.Add(a, uint32(S)))
	if qH&31 == 27 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = qH & -16385
r:
	goto ey
ez:
	lj = 0
	BJ = m.G1
	if BJ == 2 {
		goto i4
	}
	ll = S
	qI = lj
	qJ = lj
i5:
	BR = m.G1
	if BR == 2 {
		goto i6
	}
	qK = lj
i7:
	BY = m.G1
	if BY == 0 {
		goto i8
	}
	lo = qI
	lp = qJ
i9:
	Cb = m.G1
	qN = 0
	if base.B2i32(Cb == qN)|base.B2i32(qK == qN) != 0 {
		goto ja
	}
aa:
	Cm = m.G1
	if Cm == 1 {
		o = ct
		p = d3
		q = c
		r = cu
		s = cv
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = cw
		z = h
		A = ag
		B = f
		C = b7
		D = cx
		E = i
		F = aj
		G = e
		H = ai
		I = cy
		J = g
		K = n
		L = cz
		N = ar
		O = 43
		goto a
	}
	goto A
i4:
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM - 12
	BN = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(BN)))
	BO = *(*int32)(unsafe.Add(a, uint32(lk)))
	BP = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	BQ = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	ll = BO
	qI = BP
	qJ = BQ
	goto i5
jb:
	Cd = m.G2
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)))
	*(*int32)(unsafe.Add(a, uint32(Ce))) = 0
	Cf = m.G2
	Cg = m.G2
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)))
	*(*int32)(unsafe.Add(a, uint32(Cf))) = Ch + 4
	Ci = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(Ci)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ll
	*(*int32)(unsafe.Add(a, uint32(lq)+4)) = lo
	*(*int32)(unsafe.Add(a, uint32(lq)+8)) = lp
	Cj = m.G2
	Ck = m.G2
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)))
	*(*int32)(unsafe.Add(a, uint32(Cj))) = Cl + 12
	goto aa
i6:
	BS = m.G2
	BT = m.G2
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	*(*int32)(unsafe.Add(a, uint32(BS))) = BU - 4
	BV = m.G2
	BW = *(*int32)(unsafe.Add(a, uint32(BV)))
	BX = *(*int32)(unsafe.Add(a, uint32(BW)))
	qK = BX
	goto i7
i8:
	gr = *(*int32)(unsafe.Add(a, _consts[9]))
	BZ = *(*int32)(unsafe.Add(a, uint32(gr+8)))
	cA = BZ
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if B0 != 0 {
		goto jd
	}
je:
	B2 = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)))
	if B3&2147418113 == 1717960705 {
		goto jf
	}
	qL = cA + 28
	B6 = *(*int32)(unsafe.Add(a, uint32(gr)))
	B7 = *(*int32)(unsafe.Add(a, uint32(gr+4)))
	if uint32(qL) < uint32(B6+B7<<2) {
		cA = qL
		goto jc
	}
	gs = 0
s:
	lo = gs
	lp = gr
	goto i9
jg:
	lm = *(*int32)(unsafe.Add(a, uint32(cA+16)))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	if B8&2 != 0 {
		gs = lm
		goto s
	}
	qM = lm
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(qM-4)))
	ln = B9 & -4
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	if Ca&2 == 0 {
		qM = ln
		goto jh
	}
	gs = ln
	goto s
jd:
	B1 = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	if B1 != 0 {
		goto jg
	}
	goto je
jf:
	B4 = *(*int32)(unsafe.Add(a, uint32(cA+8)))
	B5 = *(*int32)(unsafe.Add(a, uint32(B4+4)))
	gs = B5
	goto s
ja:
	qO = 1
	m.StepsLeft = b - 1
	Fn4951(m, lp, lo, qO, ll)
	a = m.M
	b = m.StepsLeft
	Cc = m.G1
	if Cc == qO {
		goto jb
	}
	goto aa
eA:
	qP = 0
	Co = m.G1
	if Co == 2 {
		goto ji
	}
	gu = ah
	lr = c
	ls = b7
	lt = qP
jj:
	Cx = m.G1
	Cy = m.G1
	if Cy == 2 {
		goto jk
	}
	qQ = qP
jl:
	if base.B2i32(Cx == 0)|base.B2i32(qQ == 0) != 0 {
		goto jm
	}
	qT = gu
jn:
	CH = m.G1
	if CH == 0 {
		goto jo
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	CR = m.G1
	if CR == 1 {
		o = ct
		p = d3
		q = c
		r = cu
		s = cv
		t = S
		u = d
		v = an
		w = ah
		x = Z
		y = cw
		z = h
		A = ag
		B = f
		C = b7
		D = cx
		E = i
		F = aj
		G = e
		H = ai
		I = cy
		J = g
		K = n
		L = cz
		N = ar
		O = 44
		goto a
	}
	gw = qU
	goto eB
ji:
	Cp = m.G2
	Cq = m.G2
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq)))
	*(*int32)(unsafe.Add(a, uint32(Cp))) = Cr - 16
	Cs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(Cs)))
	Ct = *(*int32)(unsafe.Add(a, uint32(gt)))
	Cu = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	Cv = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gu = Ct
	lr = Cu
	ls = Cv
	lt = Cw
	goto jj
jp:
	CI = m.G2
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	*(*int32)(unsafe.Add(a, uint32(CJ))) = qS
	CK = m.G2
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CK))) = CM + 4
	CN = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(CN)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gu
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = lr
	*(*int32)(unsafe.Add(a, uint32(gv)+8)) = ls
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = lt
	CO = m.G2
	CP = m.G2
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = CQ + 16
	qU = 0
	goto ab
jk:
	Cz = m.G2
	CA = m.G2
	CB = *(*int32)(unsafe.Add(a, uint32(CA)))
	*(*int32)(unsafe.Add(a, uint32(Cz))) = CB - 4
	CC = m.G2
	CD = *(*int32)(unsafe.Add(a, uint32(CC)))
	CE = *(*int32)(unsafe.Add(a, uint32(CD)))
	qQ = CE
	goto jl
jm:
	qR = 1
	qS = 0
	m.StepsLeft = b - 1
	CF = Fn3394(m, gu, lr, ls, lt, qR, qS)
	a = m.M
	b = m.StepsLeft
	CG = m.G1
	if CG == qR {
		goto jp
	}
	qT = CF
	goto jn
jo:
	qU = qT
	goto ab
eC:
	qV = base.B2i32(0 <= gw)
	if 0 <= gw {
		cn = ct
		pE = qV
		pF = cu
		a9 = cv
		pG = S
		pH = an
		co = cw
		al = b7
		am = cx
		aT = cy
		aP = cz
		goto dD
	}
	qW = qV
	goto eD
eE:
	qX = base.B2i32(S == 0)
	if S == 0 {
		ao = gx
		a2 = qX
		a3 = gy
		az = gz
		aA = S
		aB = an
		aC = ah
		ap = Z
		av = gA
		aD = ag
		aE = gB
		aF = gC
		aG = aj
		aH = ai
		aI = gD
		aJ = gE
		aK = ar
		goto b
	}
	if S == 0 {
		goto t
	}
	if S&3 != 0 {
		goto t
	}
	qY = *(*int32)(unsafe.Add(a, uint32(S)))
	if qY&31 == 27 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = qY & -16385
t:
	qZ = qX
	goto eF
eG:
	q0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d4 = base.B2i32(q0 <= 0)
	cB = q0
	goto eH
eI:
	if d4 != 0 {
		lw = ao
		lx = d4
		goto C
	}
	if f != 2 {
		goto ac
	}
	if e < 0 {
		goto ac
	}
	if cB <= ao {
		lw = ao
		lx = d4
		goto C
	}
ac:
	dc = cB - ao
	goto eJ
eK:
	m.StepsLeft = b - 1
	CX = Fn4110(m, ap, c, ao, dc, av)
	a = m.M
	b = m.StepsLeft
	CY = m.G1
	if CY == 1 {
		o = ao
		p = dc
		q = c
		r = cB
		s = az
		t = aA
		u = d
		v = aB
		w = aC
		x = ap
		y = av
		z = h
		A = aD
		B = f
		C = aE
		D = aF
		E = i
		F = aG
		G = e
		H = aH
		I = aI
		J = g
		K = n
		L = aJ
		N = aK
		O = 45
		goto a
	}
	q1 = CX
	goto eL
eM:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if C0&32 != 0 {
		goto jq
	}
	lv = h
jr:
	C2 = base.B2i32(lv != d)
	if lv != d {
		lF = C2
		lG = dc
		lH = c
		lI = cB
		lJ = j
		lK = az
		lL = aA
		lM = d
		lN = aB
		lO = aC
		lP = ap
		lQ = av
		lR = h
		lS = aD
		lT = f
		lU = aE
		lV = aF
		lW = i
		lX = aG
		lY = e
		lZ = aH
		l3 = aI
		l4 = g
		l5 = n
		l6 = aJ
		l7 = aK
		goto K
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	q3 = base.B2i32(i != q2)
	if i != q2 {
		lF = q3
		lG = dc
		lH = c
		lI = cB
		lJ = j
		lK = az
		lL = aA
		lM = d
		lN = aB
		lO = aC
		lP = ap
		lQ = av
		lR = h
		lS = aD
		lT = f
		lU = aE
		lV = aF
		lW = i
		lX = aG
		lY = e
		lZ = aH
		l3 = aI
		l4 = g
		l5 = n
		l6 = aJ
		l7 = aK
		goto K
	}
	q4 = q3
	goto eN
jq:
	C1 = *(*int32)(unsafe.Add(a, uint32(h)))
	lv = C1
	goto jr
eO:
	q5 = ap
	goto eP
eQ:
	q6 = c
	goto eR
eS:
	m.G0 = g + 16
	m.StepsLeft = b
	return dd
eT:
	C6 = *(*int32)(unsafe.Add(a, _consts[80]))
	g2 = C6
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn1016(m, g2, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	C8 = m.G1
	if C8 == 1 {
		o = g2
		p = gF
		q = gG
		r = gH
		s = gI
		t = gJ
		u = gK
		v = gL
		w = gM
		x = gN
		y = gO
		z = gP
		A = gQ
		B = gR
		C = gS
		D = gT
		E = gU
		F = gV
		G = gW
		H = gX
		I = gY
		J = g
		K = gZ
		L = g0
		N = g1
		O = 46
		goto a
	}
	goto eW
eX:
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	Db = *(*int32)(unsafe.Add(a, _consts[80]))
	hs = Db
	goto eZ
e0:
	m.StepsLeft = b - 1
	Fn1016(m, hs, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	Dd = m.G1
	if Dd == 1 {
		o = hs
		p = g3
		q = g4
		r = g5
		s = g7
		t = g8
		u = g9
		v = ha
		w = hb
		x = hc
		y = hd
		z = he
		A = hf
		B = hg
		C = hh
		D = hi
		E = hj
		F = hk
		G = hl
		H = hm
		I = hn
		J = ho
		K = hp
		L = hq
		N = hr
		O = 47
		goto a
	}
	goto e1
e2:
	base.Wasm_trap_unreachable()
	for {
	}
e3:
	Dg = *(*int32)(unsafe.Add(a, _consts[80]))
	hS = Dg
	goto e4
e5:
	m.StepsLeft = b - 1
	Fn1016(m, hS, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	Di = m.G1
	if Di == 1 {
		o = hS
		p = ht
		q = hu
		r = hv
		s = hx
		t = hy
		u = hz
		v = hA
		w = hB
		x = hC
		y = hD
		z = hE
		A = hF
		B = hG
		C = hH
		D = hI
		E = hJ
		F = hK
		G = hL
		H = hM
		I = hN
		J = hO
		K = hP
		L = hQ
		N = hR
		O = 48
		goto a
	}
	goto e6
e7:
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	Dl = *(*int32)(unsafe.Add(a, _consts[80]))
	ij = Dl
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn1016(m, ij, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	Dn = m.G1
	if Dn == 1 {
		o = ij
		p = hT
		q = hU
		r = hV
		s = hX
		t = hY
		u = hZ
		v = h0
		w = h1
		x = h2
		y = h3
		z = h4
		A = h5
		B = h6
		C = h7
		D = h8
		E = h9
		F = ia
		G = ib
		H = ic
		I = id
		J = ie
		K = ig
		L = ih
		N = ii
		O = 49
		goto a
	}
	goto fb
fc:
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	Dq = *(*int32)(unsafe.Add(a, _consts[80]))
	iJ = Dq
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn1016(m, iJ, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	Ds = m.G1
	if Ds == 1 {
		o = iJ
		p = ik
		q = il
		r = im
		s = io
		t = ip
		u = iq
		v = ir
		w = is
		x = it
		y = iu
		z = iv
		A = iw
		B = ix
		C = iy
		D = iz
		E = iA
		F = iB
		G = iC
		H = iD
		I = iE
		J = iF
		K = iG
		L = iH
		N = iI
		O = 50
		goto a
	}
	goto fg
fh:
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	Dv = *(*int32)(unsafe.Add(a, _consts[80]))
	i9 = Dv
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn1016(m, i9, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	Dx = m.G1
	if Dx == 1 {
		o = i9
		p = iK
		q = iL
		r = iM
		s = iO
		t = iP
		u = iQ
		v = iR
		w = iS
		x = iT
		y = iU
		z = iV
		A = iW
		B = iX
		C = iY
		D = iZ
		E = i0
		F = i1
		G = i2
		H = i3
		I = i4
		J = i5
		K = i6
		L = i7
		N = i8
		O = 51
		goto a
	}
	goto fl
fm:
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	DA = *(*int32)(unsafe.Add(a, _consts[80]))
	jz = DA
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn1016(m, jz, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	DC = m.G1
	if DC == 1 {
		o = jz
		p = ja
		q = jb
		r = jc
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
		E = jq
		F = jr
		G = js
		H = jt
		I = ju
		J = jv
		K = jw
		L = jx
		N = jy
		O = 52
		goto a
	}
	goto fq
fr:
	base.Wasm_trap_unreachable()
	for {
	}
fs:
	DF = *(*int32)(unsafe.Add(a, _consts[80]))
	l8 = DF
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn1016(m, l8, 16859807, 0)
	a = m.M
	b = m.StepsLeft
	DH = m.G1
	if DH == 1 {
		o = l8
		p = lG
		q = lH
		r = lI
		s = lK
		t = lL
		u = lM
		v = lN
		w = lO
		x = lP
		y = lQ
		z = lR
		A = lS
		B = lT
		C = lU
		D = lV
		E = lW
		F = lX
		G = lY
		H = lZ
		I = l3
		J = l4
		K = l5
		L = l6
		N = l7
		O = 53
		goto a
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, qe, qf, qg, qh, qi, ad, qj, qk, ql, qm, qn, qo, qp, qq, qr int32
	var qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH int32
	var qI, qJ, L, eF, eG, X, jQ, cy, dw, jR, hd, cz, aB, Y, ax, R int32
	var aY, aa, aJ, ab, ac, aC, S, T, U, V, cA, W, g, qK, qL, qM int32
	var qN, qO, qP, qQ, h, qR, jS, eH, eI, K, qS, jT, qT, qU, ah, qV int32
	var jU, bX, eJ, qW, jV, jW, jX, he, hf, qX, qY, jY, qZ, hg, q0, cB int32
	var jZ, q1, j0, eK, bY, q2, j1, j2, j3, hh, hi, q3, q4, q5, hj, q6 int32
	var j4, aK, q7, q8, eL, eM, q9, eN, eO, j5, ra, hk, j6, rb, dx, cC int32
	var aZ, ag, f, rc, dy, rd, j7, re, rf, hl, rg, a0, hm, rh, ri, rj int32
	var d, rk, cD, rl, rm, rn, hn, ro, rp, eP, j8, rq, rr, rs, j9, c int32
	var rt, ka, ru, rv, eQ, kb, kc, eR, bZ, cE, cF, rw, eS, rx, ry, rz int32
	var eT, rA, rB, rC, dz, kd, ke, kf, kg, eU, eV, e, rD, ho, kh, rE int32
	var ki, kj, rF, hp, hq, kk, kl, hr, hs, a1, aj, am, rG, ht, eW, km int32
	var hu, eX, hv, bD, eY, rH, rI, rJ, eZ, rK, rL, e0, kn, bd, ko, cG int32
	var rM, e1, rN, kp, kq, rO, kr, rP, hw, rQ, rR, rS, rT, rU, ks, rV int32
	var rW, kt, ku, rX, rY, rZ, r0, r1, r2, r3, kv, r4, r5, r6, e2, hx int32
	var r7, kw, r8, r9, hy, sa, sb, sc, sd, se, sf, sg, kx, sh, si, sj int32
	var ky, sk, kz, dA, sl, dB, sm, sn, hz, so, sp, sq, sr, ss, hA, st int32
	var su, sv, e3, kA, kB, sw, sx, sy, sz, sA, sB, sC, hB, sD, sE, sF int32
	var e4, hC, sG, kC, sH, sI, a2, sJ, sK, sL, kD, sM, sN, kE, sO, kF int32
	var kG, kH, sP, sQ, sR, sS, sT, sU, hD, sV, sW, sX, kI, sY, kJ, kK int32
	var e5, sZ, s0, s1, kL, kM, hE, e6, s2, e7, s3, s4, s5, dC, s6, kN int32
	var kO, kP, hF, e8, kQ, s7, e9, s8, s9, ta, fa, tb, kR, kS, tc, cH int32
	var hG, kT, dD, td, kU, kV, kW, te, kX, kY, kZ, tf, hH, k0, k1, tg int32
	var hI, fb, th, k2, k3, hJ, hK, ti, fc, fd, tj, tk, tl, fe, tm, hL int32
	var k4, k5, cI, k6, hM, hN, be, bE, tn, ff, to, tp, tq, dE, tr, ts int32
	var tt, k7, aL, bf, fg, tu, k8, k9, hO, fh, tv, tw, tx, fi, ty, tz int32
	var la, b0, hP, tA, lb, tB, hQ, tC, tD, tE, tF, tG, lc, tH, tI, ld int32
	var le, tJ, tK, tL, tM, tN, tO, tP, lf, tQ, tR, tS, fj, hR, tT, lg int32
	var tU, tV, hS, tW, tX, tY, tZ, t0, t1, t2, lh, t3, t4, t5, li, t6 int32
	var lj, cJ, t7, fk, t8, t9, hT, ua, ub, uc, ud, ue, hU, uf, ug, uh int32
	var fl, lk, ll, ui, uj, uk, ul, um, un, uo, hV, up, uq, ur, fm, hW int32
	var us, lm, ut, uu, a3, uv, uw, ux, ln, uy, uz, lo, uA, lp, lq, lr int32
	var uB, uC, uD, uE, uF, uG, hX, uH, uI, uJ, ls, uK, lt, lu, dF, uL int32
	var dG, uM, uN, hY, uO, uP, uQ, uR, uS, hZ, uT, uU, uV, fn, lv, lw int32
	var uW, uX, uY, uZ, u0, u1, u2, h0, u3, u4, u5, fo, h1, u6, lx, u7 int32
	var u8, a4, u9, va, vb, ly, vc, vd, lz, ve, lA, lB, lC, vf, vg, vh int32
	var vi, vj, vk, h2, vl, vm, vn, lD, vo, lE, lF, fp, vp, vq, vr, lG int32
	var lH, lI, h3, fq, fr, vs, fs, ft, vt, vu, vv, dH, vw, lJ, lK, vx int32
	var lL, h4, b1, b2, fu, b3, b4, P, Q, vy, vz, lM, vA, vB, lN, lO int32
	var h5, h6, h7, cK, vC, dI, vD, vE, vF, vG, vH, dJ, vI, vJ, vK, vL int32
	var vM, aM, lP, lQ, h8, h9, vN, vO, vP, vQ, vR, vS, vT, fv, vU, lR int32
	var fw, fx, vV, lS, vW, lT, vX, vY, a5, vZ, fy, ia, fz, fA, v0, lU int32
	var lV, fB, fC, v1, lW, v2, v3, lX, v4, lY, ib, v5, v6, lZ, v7, l4 int32
	var l5, ic, id, v8, v9, wa, wb, l6, bF, wc, l7, ie, ig, ih, ii, ij int32
	var wd, we, wf, wg, wh, wi, dK, wj, wk, wl, wm, wn, wo, wp, ik, l8 int32
	var l9, wq, cL, fD, fE, N, cM, O, wr, fF, fG, ws, ma, wt, wu, dL int32
	var wv, il, ww, mb, mc, md, aD, aE, aF, an, bg, ai, im, in, ay, dM int32
	var at, ak, aN, dN, az, au, aO, wx, wy, wz, bG, wA, fH, wB, wC, fI int32
	var wD, wE, wF, ao, wG, fJ, b5, wH, me, wI, wJ, wK, mf, aP, wL, aG int32
	var io, wM, mg, wN, wO, fK, wP, wQ, ip, wR, wS, wT, wU, wV, iq, wW int32
	var wX, wY, fL, mh, mi, wZ, w0, w1, w2, w3, w4, w5, ir, w6, w7, w8 int32
	var fM, is, w9, mj, xa, xb, a6, xc, xd, xe, mk, xf, xg, ml, xh, mm int32
	var mn, mo, xi, xj, xk, xl, xm, xn, it, xo, xp, xq, mp, xr, mq, mr int32
	var fN, xs, xt, xu, xv, xw, xx, ms, xy, xz, fO, iu, xA, xB, xC, xD int32
	var xE, xF, xG, xH, mt, xI, xJ, mu, xK, xL, xM, xN, xO, xP, xQ, mv int32
	var xR, xS, xT, mw, xU, bH, xV, iv, xW, mx, iw, ix, xX, xY, xZ, my int32
	var aQ, fP, x0, fQ, fR, x1, x2, mz, fS, fT, fU, x3, x4, x5, iy, x6 int32
	var mA, iz, iA, iB, iC, iD, x7, mB, mC, dO, mD, iE, mE, mF, iF, mG int32
	var x8, x9, fV, fW, ya, yb, yc, dP, dQ, dR, cN, dS, dT, dU, yd, mH int32
	var mI, mJ, fX, cO, cP, mK, bI, fY, cQ, mL, dV, ye, mM, mN, fZ, dW int32
	var dX, yf, mO, f0, iG, yg, iH, yh, yi, yj, yk, yl, dY, ym, yn, yo int32
	var yp, iI, cR, cS, mP, yq, yr, ys, yt, yu, yv, yw, dZ, yx, yy, mQ int32
	var b6, mR, yz, mS, mT, yA, yB, f1, yC, mU, yD, yE, d0, yF, yG, yH int32
	var d1, f2, yI, yJ, mV, yK, d2, yL, iJ, iK, iL, yM, yN, yO, mW, mX int32
	var mY, yP, yQ, yR, f3, f4, f5, f6, yS, yT, yU, yV, yW, yX, d3, yY int32
	var yZ, y0, mZ, y1, iM, y2, m0, iN, cT, iO, y3, y4, f7, y5, y6, y7 int32
	var m1, y8, iP, iQ, m2, y9, za, m3, iR, m4, m5, m6, m7, iS, zb, m8 int32
	var m9, na, nb, nc, nd, f8, cU, f9, iT, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, zc, ne, nf, ap, ng, a7, nh, iU, aU, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, zd, ni, cV, gk, ze, zf, b7, gl, zg int32
	var nj, nk, gm, gn, zh, nl, zi, zj, zk, nm, gp, zl, iV, nn, zm, zn int32
	var iW, no, np, nq, zo, nr, ns, d4, nt, iX, nu, nv, iY, nw, gq, gr int32
	var b8, zp, zq, gs, gt, iZ, Z, bh, d5, aq, d6, d7, b9, cW, ca, i0 int32
	var cb, bi, cc, cd, ce, cf, cg, zr, zs, nx, i1, cX, ny, i2, nz, nA int32
	var i3, i4, nB, nC, nD, nE, nF, gu, gv, d8, nG, i5, nH, gw, gx, nI int32
	var nJ, gy, nK, i6, gz, gA, nL, nM, nN, i7, nO, nP, gB, gC, nQ, nR int32
	var nS, nT, nU, nV, nW, gD, gE, gF, zt, nX, zu, zv, d9, zw, gG, zx int32
	var nY, nZ, ar, aH, aI, al, gH, ea, aR, eb, aA, av, aS, cY, aT, i8 int32
	var aV, a8, zy, zz, zA, aw, zB, zC, gI, zD, zE, zF, as, zG, gJ, gK int32
	var zH, n0, zI, zJ, zK, n1, bj, zL, i9, zM, n2, zN, n3, gL, gM, zO int32
	var zP, ja, zQ, zR, zS, zT, zU, jb, zV, zW, zX, gN, n4, n5, zY, zZ int32
	var z0, z1, z2, z3, z4, jc, z5, z6, z7, gO, jd, z8, n6, z9, Aa, a9 int32
	var Ab, Ac, Ad, n7, Ae, Af, n8, Ag, n9, oa, ob, Ah, Ai, Aj, Ak, Al int32
	var Am, je, An, Ao, Ap, oc, Aq, od, oe, gP, Ar, As, At, Au, Av, Aw int32
	var of, Ax, Ay, gQ, jf, Az, AA, AB, AC, AD, AE, AF, AG, og, AH, AI int32
	var oh, AJ, AK, AL, AM, AN, AO, AP, oi, AQ, AR, AS, oj, AT, bU, AU int32
	var AV, ok, ol, jg, jh, AW, AX, AY, om, ec, aW, AZ, on, ji, jj, jk int32
	var A0, A1, A2, oo, A3, op, oq, gR, bV, aX, bk, gS, bW, A4, or, os int32
	var gT, cZ, c0, A5, ot, gU, jl, A6, jm, A7, A8, A9, Ba, Bb, ed, Bc int32
	var Bd, Be, Bf, jn, c1, c2, ou, Bg, Bh, Bi, Bj, Bk, Bl, Bm, ee, Bn int32
	var Bo, ov, ch, ow, Bp, ox, oy, Bq, Br, gV, Bs, oz, Bt, Bu, ef, Bv int32
	var Bw, Bx, eg, gW, By, Bz, oA, BA, eh, BB, jo, jp, jq, BC, BD, BE int32
	var oB, oC, oD, BF, BG, BH, gX, gY, gZ, g0, BI, BJ, BK, BL, BM, BN int32
	var ei, BO, BP, BQ, oE, BR, jr, BS, oF, ci, g1, g2, BT, g3, BU, BV int32
	var g4, BW, BX, BY, js, BZ, jt, ju, oG, B0, B1, oH, jv, oI, jw, oJ int32
	var oK, oL, jx, g5, B2, oM, oN, jy, oO, g6, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, cj, ba, ck, bl, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var B3, oX, c3, g7, B4, B5, ej, cv, B6, B7, oY, oZ, g8, o0, o1, B8 int32
	var B9, Ca, o2, g9, Cb, jz, o3, Cc, Cd, jA, o4, o5, Ce, o6, o7, ek int32
	var o8, jB, o9, pa, jC, pb, ha, c4, hb, Cf, Cg, el, jD, jE, pc, pd int32
	var jF, jG, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr int32
	var ps, pt, Ch, bb, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bc, bw int32
	var bx, by, bz, bA, bB, Ci, bC, em, en, eo, ep, eq, er, es, cw, c5 int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, Cj, Ck, Cl, Cm, Cn, Co, Cp int32
	var Cq, pu, Cr, Cs, eC, eD, Ct, Cu, Cv, Cw, Cx, Cy, Cz, jH, CA, pv int32
	var CB, pw, px, CC, CD, py, CE, jI, CF, CG, jJ, CH, CI, pz, CJ, CK int32
	var pA, pB, pC, CL, CM, CN, CO, CP, CQ, pD, CR, CS, CT, CU, CV, pE int32
	var c6, c7, cx, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, CW, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, dv, pN, pO, pP, pQ, jK, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, p1, p2, CX, p3, p4, eE, p5, jL, p6, p7, jM, p8, CY int32
	var CZ, jN, C0, C1, C2, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var C3, C4, C5, C6, C7, C8, ae, C9, Da, Db int32
	var p9, hc, Dc, qa, qb, jO, Dd, qc, qd, jP int64
	_ = CI
	af = 0
	qe = m.G1
	if qe == 2 {
		goto V
	}
	L = l0
	eF = l1
	eG = l2
	X = l3
	jQ = af
	cy = af
	dw = af
	jR = af
	hd = af
	cz = af
	aB = af
	Y = af
	ax = af
	R = af
	aY = af
	aa = af
	aJ = af
	ab = af
	ac = af
	aC = af
	S = af
	T = af
	U = af
	V = af
	cA = af
	W = af
	g = af
W:
	qK = m.G1
	if qK == 2 {
		goto X
	}
	h = af
Y:
	qR = m.G1
	if qR == 0 {
		goto Z
	}
	eI = jQ
	K = jR
aa:
	qS = m.G1
	jT = 0
	if base.B2i32(qS == jT)|base.B2i32(h == jT) != 0 {
		goto ab
	}
	ah = hd
ac:
	qV = m.G1
	if qV == 0 {
		goto ad
	}
	bX = eF
	eJ = eG
ae:
	qW = m.G1
	if qW == 0 {
		goto af
	}
	hf = eJ
ag:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(h == 1) != 0 {
		goto ah
	}
	hg = bX
ai:
	q0 = m.G1
	if q0 == 0 {
		goto aj
	}
ak:
	cB = hg
	jZ = hf
al:
	q1 = m.G1
	if q1 == 0 {
		goto am
	}
	eK = jZ
	bY = eI
an:
	q2 = m.G1
	if q2 == 0 {
		goto ao
	}
	hi = eK
ap:
	q3 = m.G1
	if base.B2i32(q3 == 0)|base.B2i32(h == 2) != 0 {
		goto aq
	}
	hj = bY
ar:
	q6 = m.G1
	if q6 == 0 {
		goto as
	}
at:
	j4 = hi
	aK = hj
au:
	q7 = m.G1
	if q7 == 0 {
		goto av
	}
	eL = j4
	eM = dw
aw:
	q9 = m.G1
	if q9 == 0 {
		goto ax
	}
	dx = eL
	cC = cy
	aZ = eM
	ag = cz
	f = cA
ay:
	rc = m.G1
	if rc == 0 {
		goto az
	}
	dy = cB
aA:
	rd = m.G1
	if base.B2i32(rd == 0)|base.B2i32(h == 3) != 0 {
		goto aB
	}
	hl = dx
aC:
	rg = m.G1
	if rg == 0 {
		c6 = L
		c7 = dy
		cx = hl
		c8 = X
		c9 = aK
		da = cC
		db = aZ
		dc = ah
		dd = ag
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = f
		dt = W
		du = g
		goto d
	}
	a0 = dy
	hm = hl
aD:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(h == 4) != 0 {
		goto aE
	}
	d = aY
aF:
	rk = m.G1
	if rk != 0 {
		goto aG
	}
	cD = d
aH:
	rl = m.G1
	if base.B2i32(rl == 0)|base.B2i32(h == 5) != 0 {
		goto aI
	}
	hn = cC
aJ:
	ro = m.G1
	rp = m.G1
	if rp != 0 {
		goto aK
	}
	eP = base.B2i32(cD == hn)
aL:
	if eP != 0 {
		goto aM
	}
	j8 = 1
aN:
	if j8 != 0 {
		goto aO
	}
	c = cD
aP:
	rt = m.G1
	if rt == 0 {
		goto aQ
	}
	eR = a0
	bZ = aK
	cE = eP
	cF = aJ
aR:
	rw = m.G1
	if rw == 0 {
		goto aS
	}
	eS = eR
aT:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(h == 7) != 0 {
		goto aU
	}
	eT = eS
aV:
	rA = m.G1
	if rA == 0 {
		goto aW
	}
	ke = eT
	kf = bZ
	kg = cF
aX:
	eU = ke
	eV = kf
	e = kg
i:
	rD = m.G1
	if rD == 0 {
		goto aY
	}
	hr = eU
	hs = eV
	a1 = cE
	aj = aB
	am = aC
aZ:
	rG = m.G1
	if rG == 0 {
		goto a0
	}
	eX = hr
	hv = hs
	bD = aZ
	eY = ax
a1:
	rH = m.G1
	if base.B2i32(rH == 0)|base.B2i32(h == 8) != 0 {
		goto a2
	}
	eZ = eX
a3:
	rK = m.G1
	rL = m.G1
	if rL != 0 {
		goto a4
	}
	e0 = base.B2i32(eZ == -1)
a5:
	if e0 != 0 {
		goto a6
	}
	kn = 1
a7:
	if kn != 0 {
		goto a8
	}
	kP = eZ
	hF = e0
	e8 = eY
a9:
	kQ = kP
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = m.G1
	if s7 != 0 {
		goto bb
	}
	e9 = K + 24
bc:
	s8 = m.G1
	if base.B2i32(s8 == 0)|base.B2i32(h == 13) != 0 {
		goto bd
	}
	fa = e9
be:
	tb = m.G1
	if tb == 0 {
		goto bf
	}
	kS = fa
bg:
	tc = m.G1
	if tc == 0 {
		goto bh
	}
	k2 = kS
	k3 = hF
	hJ = bD
	hK = e8
bi:
	ti = m.G1
	if ti == 0 {
		goto bj
	}
	fc = k2
	fd = k3
bk:
	tj = m.G1
	if base.B2i32(tj == 0)|base.B2i32(h == 14) != 0 {
		goto bl
	}
	fe = fc
bm:
	tm = m.G1
	if tm == 0 {
		goto bn
	}
	k4 = hJ
	k5 = hK
bo:
	cI = fe
	k6 = fd
	hM = a1
	hN = k4
	be = ah
	bE = k5
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tn = m.G1
	if tn != 0 {
		goto bq
	}
	ff = K + 24
br:
	to = m.G1
	if base.B2i32(to == 0)|base.B2i32(h == 15) != 0 {
		goto bs
	}
	dE = ff
bt:
	tr = m.G1
	if tr == 0 {
		goto bu
	}
	aL = dE
	bf = hM
	fg = hN
bv:
	tu = m.G1
	if tu == 0 {
		goto bw
	}
	hO = cI
	fh = fg
bx:
	tv = m.G1
	if base.B2i32(tv == 0)|base.B2i32(h == 16) != 0 {
		goto by
	}
	fi = hO
bz:
	ty = m.G1
	if ty == 0 {
		goto bA
	}
	b0 = fi
	hP = fh
bB:
	tA = m.G1
	if bE != 0 {
		goto bC
	}
	lb = 1
bD:
	if lb != 0 {
		goto bE
	}
	cJ = bE
bF:
	t7 = m.G1
	if t7 != 0 {
		goto bG
	}
	fk = base.B2i32(1073741823 < uint32(b0))
bH:
	t8 = m.G1
	if fk|t8 != 0 {
		goto bI
	}
	lu = 1
	dF = b0<<(uint(lu)%32) | lu
bJ:
	uL = m.G1
	if uL != 0 {
		goto bK
	}
	dG = base.B2i32(1073741823 < uint32(aL))
bL:
	uM = m.G1
	if dG|uM != 0 {
		goto bM
	}
	lF = 1
	fp = aL<<(uint(lF)%32) | lF
bN:
	vp = m.G1
	if base.B2i32(vp == 0)|base.B2i32(h == 20) != 0 {
		goto bO
	}
	lG = dF
bP:
	lH = lG
	lI = fp
	h3 = dG
	fq = be
	fr = cJ
bQ:
	vs = m.G1
	if vs == 0 {
		goto bR
	}
	fs = lH
	ft = lI
bS:
	vt = m.G1
	if base.B2i32(vt == 0)|base.B2i32(h == 21) != 0 {
		goto bT
	}
	dH = fs
bU:
	vw = m.G1
	if vw == 0 {
		goto bV
	}
	lK = h3
bW:
	vx = m.G1
	if vx != 0 {
		goto bX
	}
	lL = 0
bY:
	h4 = dH
	b1 = ft
	b2 = bf
	fu = lK
	b3 = fq
	b4 = ag
	P = fr
	Q = lL
r:
	vy = m.G1
	if vy == 0 {
		goto bZ
	}
	h7 = h4
	cK = aj
b0:
	vC = m.G1
	if base.B2i32(vC == 0)|base.B2i32(h == 22) != 0 {
		goto b1
	}
b2:
	wn = m.G1
	if wn == 0 {
		goto b3
	}
	cL = h7
	fD = X
	fE = fu
	N = aa
	cM = ab
	O = ac
b4:
	wr = m.G1
	if wr == 0 {
		goto b5
	}
	fF = fD
	fG = Y
b6:
	ws = m.G1
	if base.B2i32(ws == 0)|base.B2i32(h == 23) != 0 {
		goto b7
	}
	dL = fE
b8:
	wv = m.G1
	if wv != 0 {
		goto b9
	}
	il = base.B2i32(uint32(cL) < uint32(N))
ca:
	ww = m.G1
	if ww == 0 {
		goto cb
	}
	mb = il
	mc = b4
	md = fG
	aD = T
	aE = U
	aF = W
cc:
	an = L
	bg = cL
	ai = mb
	im = b1
	in = b2
	ay = dL
	dM = b3
	at = mc
	ak = cK
	aN = md
	dN = R
	az = cM
	au = S
	aO = V
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = m.G1
	if base.B2i32(wx == 0)|base.B2i32(h == 24) != 0 {
		goto ce
	}
	bG = im
cf:
	wA = m.G1
	if wA != 0 {
		goto cg
	}
	fH = base.B2i32(bG <= 0)
ch:
	wB = m.G1
	if wB == 0 {
		goto ci
	}
	fI = fH
cj:
	wD = m.G1
	if base.B2i32(wD == 0)|base.B2i32(h == 25) != 0 {
		goto ck
	}
	ao = fI
cl:
	wG = m.G1
	if wG == 0 {
		goto cm
	}
	fJ = dM
	b5 = dN
cn:
	wH = m.G1
	if b5 != 0 {
		goto co
	}
	me = 1
cp:
	if me != 0 {
		goto cq
	}
	aP = fJ
cr:
	wL = m.G1
	if wL == 0 {
		goto cs
	}
	aG = bg
	io = bG
ct:
	wM = m.G1
	if wM == 0 {
		goto cu
	}
	fK = io
cv:
	wP = m.G1
	if wP|fK != 0 {
		goto cw
	}
	mr = 1
	fN = ao<<(uint(mr)%32) | mr
cx:
	xs = m.G1
	if base.B2i32(xs == 0)|base.B2i32(h == 28) != 0 {
		goto cy
	}
	bH = fN
cz:
	xV = m.G1
	if xV == 0 {
		goto cA
	}
	ix = b5
cB:
	xX = m.G1
	if base.B2i32(xX == 0)|base.B2i32(h == 29) != 0 {
		goto cC
	}
	my = bH
cD:
	aQ = my
	fP = ix
j:
	x0 = m.G1
	if x0 == 0 {
		goto cE
	}
	fS = ao
	fT = fP
	fU = au
cF:
	x3 = m.G1
	if base.B2i32(x3 == 0)|base.B2i32(h == 30) != 0 {
		goto cG
	}
	iy = aP
cH:
	x6 = m.G1
	if x6 == 0 {
		goto cI
	}
	mA = aG
	iz = aQ
	iA = fS
	iB = iy
	iC = fT
	iD = fU
cJ:
	x7 = m.G1
	if x7 == 0 {
		goto cK
	}
	fV = an
	fW = mA
cL:
	ya = m.G1
	if base.B2i32(ya == 0)|base.B2i32(h == 31) != 0 {
		goto cM
	}
cN:
	yc = m.G1
	if yc == 0 {
		goto cO
	}
	dP = fV
	dQ = fW
	dR = iz
	cN = iA
	dS = iB
	dT = iC
	dU = iD
e:
	yd = m.G1
	if yd == 0 {
		goto cP
	}
	mH = dR
	mI = at
	mJ = dU
cQ:
	fX = dP
	cO = dQ
	cP = mH
	mK = cN
	bI = dS
	fY = mI
	cQ = aN
	mL = dT
	dV = mJ
cR:
	ye = m.G1
	if ye == 0 {
		goto cS
	}
	fZ = mK
	dW = mL
	dX = aO
cT:
	yf = m.G1
	if yf == 0 {
		goto cU
	}
	f0 = ay
	iG = az
cV:
	yg = m.G1
	if base.B2i32(yg == 0)|base.B2i32(h == 32) != 0 {
		goto cW
	}
	iM = ai
cX:
	y2 = m.G1
	if y2 != 0 {
		goto cY
	}
	m0 = iM + fZ
cZ:
	iN = iM
	cT = m0
	iO = iG
c0:
	y3 = m.G1
	if y3 == 0 {
		goto c1
	}
	f7 = fZ
c2:
	y5 = m.G1
	if base.B2i32(y5 == 0)|base.B2i32(h == 33) != 0 {
		goto c3
	}
	m1 = f7
c4:
	y8 = m.G1
	if y8 == 0 {
		goto c5
	}
	m9 = cP
	na = m1
	nb = cT
	nc = ak
	nd = cQ
c6:
	f8 = fX
	cU = cO
	f9 = iN
	iT = m9
	ga = na
	gb = nb
	gc = bI
	gd = fY
	ge = nc
	gf = nd
	gg = dW
	gh = iO
	gi = dV
	gj = dX
s:
	zc = m.G1
	if zc == 0 {
		goto c7
	}
	nf = iT
c8:
	ap = f8
	ng = cU
	a7 = f9
	nh = nf
	iU = ga
	aU = gb
	bJ = gc
	bK = gd
	bL = ge
	bM = gf
	bN = gg
	bO = gh
	bP = gi
	bQ = aD
	bR = aE
	bS = gj
	bT = aF
c9:
	zd = m.G1
	if zd == 0 {
		goto da
	}
	cV = ng
	gk = nh
db:
	ze = m.G1
	if ze == 0 {
		goto dc
	}
	b7 = gk
	gl = iU
dd:
	zg = m.G1
	if zg == 0 {
		goto de
	}
	gm = cV
	gn = gl
df:
	zh = m.G1
	if gn != 0 {
		goto dg
	}
	nl = 1
dh:
	if nl != 0 {
		goto di
	}
	gp = gm
dj:
	zl = m.G1
	if zl == 0 {
		goto dk
	}
	no = gp
dl:
	np = no
	nq = gn
dm:
	zo = m.G1
	if zo == 0 {
		goto dn
	}
do:
	gq = np
	gr = b7
	b8 = nq
dp:
	zp = m.G1
	if zp == 0 {
		goto dq
	}
	Z = ap
	bh = gq
	d5 = a7
	aq = gr
	d6 = b8
	d7 = aU
	b9 = bJ
	cW = bK
	ca = bL
	i0 = bM
	cb = bN
	bi = bO
	cc = bP
	cd = bQ
	ce = bR
	cf = bS
	cg = bT
dr:
	zr = m.G1
	if zr == 0 {
		goto ds
	}
	gD = d5
	gE = i0
	gF = bi
dt:
	zt = m.G1
	if base.B2i32(zt == 0)|base.B2i32(h == 35) != 0 {
		goto du
	}
	d9 = d7
dv:
	zw = m.G1
	if zw != 0 {
		goto dw
	}
	gG = base.B2i32(uint32(bh) < uint32(N))
dx:
	zx = m.G1
	if zx == 0 {
		goto dy
	}
	nY = cW
	nZ = gE
	ar = cd
	aH = cf
	aI = cg
dz:
	al = bh
	gH = gG
	ea = d6
	aR = d9
	eb = b9
	aA = nY
	av = ca
	aS = nZ
	cY = cb
	aT = gF
	i8 = cc
	aV = ce
	a8 = g
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zy = m.G1
	if base.B2i32(zy == 0)|base.B2i32(h == 36) != 0 {
		goto dB
	}
	aw = i8
dC:
	zB = m.G1
	if zB == 0 {
		goto dD
	}
	gI = gH
dE:
	zD = m.G1
	if base.B2i32(zD == 0)|base.B2i32(h == 37) != 0 {
		goto dF
	}
	as = ea
dG:
	zG = m.G1
	if zG == 0 {
		goto dH
	}
	gJ = gI
	gK = eb
dI:
	zH = m.G1
	if gJ != 0 {
		goto dJ
	}
	n0 = 1
dK:
	if n0 != 0 {
		goto dL
	}
	bj = gK
dM:
	zL = m.G1
	if zL != 0 {
		goto dN
	}
	i9 = base.B2i32(255 < uint32(as))
dO:
	zM = m.G1
	if zM == 0 {
		goto dP
	}
	gL = i9
	gM = cY
dQ:
	zO = m.G1
	if zO|gL != 0 {
		goto dR
	}
	oe = 1
	gP = as<<(uint(oe)%32) | oe
dS:
	Ar = m.G1
	if base.B2i32(Ar == 0)|base.B2i32(h == 40) != 0 {
		goto dT
	}
	bU = gP
dU:
	AU = m.G1
	if AU == 0 {
		goto dV
	}
	jh = gM
dW:
	AW = m.G1
	if base.B2i32(AW == 0)|base.B2i32(h == 41) != 0 {
		goto dX
	}
	om = bU
dY:
	ec = jh
	aW = om
f:
	AZ = m.G1
	if AZ == 0 {
		goto dZ
	}
	ji = aS
	jj = ec
	jk = aV
d0:
	A0 = m.G1
	if base.B2i32(A0 == 0)|base.B2i32(h == 42) != 0 {
		goto d1
	}
	oo = bj
d2:
	A3 = m.G1
	if A3 != 0 {
		goto d3
	}
	op = aW
	oq = 1
d4:
	gR = aW
	bV = op
	aX = oo
	bk = ji
	gS = jk
	bW = oq
k:
	A4 = m.G1
	if A4 == 0 {
		goto d5
	}
	gT = gR
	cZ = gS
	c0 = a8
d6:
	A5 = m.G1
	if A5 == 0 {
		goto d7
	}
	gU = aR
	jl = aT
d8:
	A6 = m.G1
	if base.B2i32(A6 == 0)|base.B2i32(h == 43) != 0 {
		goto d9
	}
	jr = aA
ea:
	BS = m.G1
	if BS != 0 {
		goto eb
	}
	oF = gT + jr
ec:
	ci = oF
	g1 = jr
	g2 = jl
ed:
	BT = m.G1
	if BT != 0 {
		goto ee
	}
	g3 = base.B2i32(al == ci)
ef:
	BU = m.G1
	if BU == 0 {
		goto eg
	}
	g4 = g3
eh:
	BW = m.G1
	if base.B2i32(BW == 0)|base.B2i32(h == 44) != 0 {
		goto ei
	}
	js = g4
ej:
	BZ = m.G1
	if BZ == 0 {
		goto ek
	}
	oK = js
	oL = bk
el:
	jx = oK
	g5 = oL
t:
	B2 = m.G1
	if B2 == 0 {
		goto em
	}
	oQ = al
	oR = jx
	oS = bV
	oT = ci
	oU = av
en:
	oV = oQ
	oW = oR
	cj = oS
	ba = oT
	ck = aX
	bl = g1
	cl = oU
	cm = g5
	cn = bW
	co = g2
	cp = aw
	cq = ar
	cr = cZ
	cs = aH
	ct = aI
	cu = c0
eo:
	B3 = m.G1
	if B3 == 0 {
		goto ep
	}
	c3 = oV
	g7 = oW
eq:
	B4 = m.G1
	if B4 == 0 {
		goto er
	}
	ej = g7
	cv = aq
es:
	B6 = m.G1
	B7 = m.G1
	if B7 != 0 {
		goto et
	}
	if ej != 0 {
		o5 = c3
		goto eu
	}
	oY = 127
	oZ = int32(uint32(c3)>>22) & oY
	g8 = oZ
	o0 = base.B2i32(oZ != oY)
ev:
	if o0 != 0 {
		goto ew
	}
	o1 = 1
ex:
	if o1 != 0 {
		goto ey
	}
	g9 = g8
ez:
	Cb = m.G1
	if Cb == 0 {
		goto eA
	}
	o4 = g9
eB:
	o5 = o4
eu:
	Ce = m.G1
	if Ce == 0 {
		goto eC
	}
eD:
	ha = o5
	c4 = ej
	hb = cv
eE:
	Cf = m.G1
	if Cf == 0 {
		goto eF
	}
	pc = ha
	pd = hb
eG:
	jF = Z
	jG = pc
	pe = c4
	pf = pd
	pg = cj
	ph = ba
	pi = ck
	pj = bl
	pk = cl
	pl = cm
	pm = cn
	pn = co
	po = cp
	pp = cq
	pq = cr
	pr = cs
	ps = ct
	pt = cu
eH:
	Ch = m.G1
	if Ch == 0 {
		goto eI
	}
eJ:
	bb = jF
	bm = jG
	bn = pe
	bo = pf
	bp = pg
	bq = ph
	br = pi
	bs = pj
	bt = pk
	bu = pl
	bv = pm
	bc = pn
	bw = po
	bx = pp
	by = pq
	bz = pr
	bA = ps
	bB = pt
b:
	Ci = m.G1
	if Ci == 0 {
		goto eK
	}
eL:
	bC = bb
	em = bm
	en = bn
	eo = bo
	ep = bp
	eq = bq
	er = br
	es = bs
	cw = bt
	c5 = bu
	et = bv
	eu = N
	ev = bc
	ew = bw
	ex = bx
	ey = by
	ez = bz
	eA = bA
	eB = bB
u:
	Cj = m.G1
	if Cj == 0 {
		goto eM
	}
eN:
	Cl = m.G1
	if base.B2i32(Cl == 0)|base.B2i32(h == 46) != 0 {
		goto eO
	}
eP:
	CV = m.G1
	if CV != 0 {
		goto eQ
	}
	pE = bC
eR:
	c6 = bC
	c7 = em
	cx = pE
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	dd = es
	de = cw
	df = c5
	dg = P
	dh = et
	di = d
	dj = eu
	dk = e
	dl = ev
	dm = O
	dn = Q
	do = ew
	dp = ex
	dq = ey
	dr = ez
	ds = f
	dt = eA
	du = eB
d:
	CW = m.G1
	if CW == 0 {
		goto eS
	}
	pF = c6
	pG = c7
	pH = cx
	pI = c8
	pJ = c9
	pK = da
	pL = db
	pM = dc
	dv = dd
	pN = de
	pO = df
	pP = dg
	pQ = dh
	jK = di
	pR = dj
	pS = dk
	pT = dl
	pU = dm
	pV = dn
	pW = do
	pX = dp
	pY = dq
	pZ = dr
	p0 = ds
	p1 = dt
	p2 = du
eT:
	CX = m.G1
	if CX == 0 {
		goto eU
	}
	jN = pF
eV:
	C0 = m.G1
	if base.B2i32(C0 == 0)|base.B2i32(h == 47) != 0 {
		goto eW
	}
eX:
	C2 = m.G1
	if C2 == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 108
	qi = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(ad)))
	qk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ql = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	qn = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	qo = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	qp = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	qq = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	qs = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	qt = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	qu = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	qv = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	qw = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(ad)+60))
	qy = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	qz = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	qA = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	qB = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	qC = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	qD = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	qF = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	qG = *(*int32)(unsafe.Add(a, uint32(ad)+96))
	qH = *(*int32)(unsafe.Add(a, uint32(ad)+100))
	qI = *(*int32)(unsafe.Add(a, uint32(ad)+104))
	qJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	L = qj
	eF = qJ
	eG = qk
	X = ql
	jQ = qm
	cy = qn
	dw = qo
	jR = qp
	hd = qt
	cz = qq
	aB = qr
	Y = qs
	ax = qw
	R = qu
	aY = qv
	aa = qx
	aJ = qy
	ab = qz
	ac = qA
	aC = qB
	S = qC
	T = qD
	U = qE
	V = qF
	cA = qG
	W = qH
	g = qI
	goto W
a:
	C3 = m.G2
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	*(*int32)(unsafe.Add(a, uint32(C4))) = J
	C5 = m.G2
	C6 = m.G2
	C7 = *(*int32)(unsafe.Add(a, uint32(C6)))
	*(*int32)(unsafe.Add(a, uint32(C5))) = C7 + 4
	C8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(C8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = i
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(ae)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(ae)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(ae)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(ae)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(ae)+104)) = I
	C9 = m.G2
	Da = m.G2
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	*(*int32)(unsafe.Add(a, uint32(C9))) = Db + 108
	m.StepsLeft = b
	return 0
X:
	qL = m.G2
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = qN - 4
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	h = qQ
	goto Y
Z:
	jS = m.G0
	eH = jS - 1104
	m.G0 = eH
	*(*int32)(unsafe.Add(a, uint32(eH)+1096)) = eG
	*(*int32)(unsafe.Add(a, uint32(eH)+1100)) = eF
	eI = jS
	K = eH
	goto aa
ab:
	m.StepsLeft = b - 1
	qT = Fn4046(m, L)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		i = L
		j = eF
		k = eG
		l = X
		n = eI
		o = cy
		p = dw
		q = hd
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = 0
		goto a
	}
	ah = qT
	goto ac
ad:
	jU = *(*int32)(unsafe.Add(a, uint32(K)+1100))
	bX = jU
	eJ = base.B2i32(jU == 0)
	goto ae
af:
	if eJ != 0 {
		he = eJ
		goto v
	}
	jV = bX & 3
	if jV != 0 {
		he = jV
		goto v
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bX)))
	jX = base.B2i32(jW&31 == 5)
	if jW&31 == 5 {
		cB = bX
		jZ = jX
		goto al
	}
	he = jX
v:
	hf = he
	goto ag
ah:
	m.StepsLeft = b - 1
	qY = Fn2845(m, bX, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	jY = 1
	qZ = m.G1
	if qZ == jY {
		i = L
		j = bX
		k = hf
		l = X
		n = eI
		o = cy
		p = dw
		q = ah
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = jY
		goto a
	}
	hg = qY
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(K)+1100)) = hg
	goto ak
am:
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+1096))
	eK = base.B2i32(j0 == 0)
	bY = j0
	goto an
ao:
	if eK != 0 {
		hh = eK
		goto w
	}
	j1 = bY & 3
	if j1 != 0 {
		hh = j1
		goto w
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	j3 = base.B2i32(j2&31 == 5)
	if j2&31 == 5 {
		j4 = j3
		aK = bY
		goto au
	}
	hh = j3
w:
	hi = hh
	goto ap
aq:
	m.StepsLeft = b - 1
	q4 = Fn2845(m, bY, 5, 16831442, 3265)
	a = m.M
	b = m.StepsLeft
	q5 = m.G1
	if q5 == 1 {
		i = L
		j = cB
		k = hi
		l = X
		n = bY
		o = cy
		p = dw
		q = ah
		r = cz
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = cA
		H = W
		I = g
		J = 2
		goto a
	}
	hj = q4
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(K)+1096)) = hj
	goto at
av:
	q8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	eL = 2
	eM = base.B2i32(q8 == 0)
	goto aw
ax:
	if eM != 0 {
		c6 = L
		c7 = cB
		cx = eL
		c8 = X
		c9 = aK
		da = cy
		db = eM
		dc = ah
		dd = cz
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = cA
		dt = W
		du = g
		goto d
	}
	eN = L + 12
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	j5 = base.B2i32(eO&8192 == 0)
	if eO&8192 == 0 {
		goto eZ
	}
	ra = *(*int32)(unsafe.Add(a, uint32(eN)))
	hk = ra
e0:
	j6 = base.B2i32(hk == 0)
	if hk == 0 {
		c6 = L
		c7 = cB
		cx = eL
		c8 = X
		c9 = aK
		da = j6
		db = eO
		dc = ah
		dd = j5
		de = aB
		df = Y
		dg = ax
		dh = R
		di = aY
		dj = aa
		dk = aJ
		dl = ab
		dm = ac
		dn = aC
		do = S
		dp = T
		dq = U
		dr = V
		ds = eN
		dt = W
		du = g
		goto d
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	dx = rb
	cC = j6
	aZ = eO
	ag = j5
	f = eN
	goto ay
eZ:
	hk = eN
	goto e0
az:
	if dx != 0 {
		a0 = cB
		hm = dx
		goto aD
	}
	dy = K + 1100
	goto aA
aB:
	j7 = 1
	m.StepsLeft = b - 1
	re = Fn4216(m, j7, dy, L)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == j7 {
		i = L
		j = dy
		k = dx
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 3
		goto a
	}
	hl = re
	goto aC
aE:
	m.StepsLeft = b - 1
	ri = Fn631(m, L, a0)
	a = m.M
	b = m.StepsLeft
	rj = m.G1
	if rj == 1 {
		i = L
		j = a0
		k = hm
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = aY
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 4
		goto a
	}
	d = ri
	goto aF
aG:
	cD = hm
	goto aH
aI:
	m.StepsLeft = b - 1
	rm = Fn631(m, L, aK)
	a = m.M
	b = m.StepsLeft
	rn = m.G1
	if rn == 1 {
		i = L
		j = a0
		k = cD
		l = X
		n = aK
		o = cC
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 5
		goto a
	}
	hn = rm
	goto aJ
aK:
	eP = hn
	goto aL
aM:
	j8 = ro
	goto aN
aO:
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(h == 6) != 0 {
		goto e1
	}
	j9 = cD
e2:
	c = j9
	goto aP
e1:
	m.StepsLeft = b - 1
	rr = Fn631(m, a0, aK)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
		i = L
		j = a0
		k = cD
		l = X
		n = aK
		o = eP
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = aJ
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 6
		goto a
	}
	j9 = rr
	goto e2
aQ:
	ka = a0 + 12
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	if ru&32 != 0 {
		goto e3
	}
	eQ = ka
e4:
	kb = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = eQ
	kc = kb + eQ
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = kc
	eR = base.B2i32(kb < 2)
	bZ = eQ
	cE = kc
	cF = 1
	goto aR
e3:
	rv = *(*int32)(unsafe.Add(a, uint32(ka)))
	eQ = rv
	goto e4
aS:
	if eR != 0 {
		eU = eR
		eV = bZ
		e = cF
		goto i
	}
	eS = K + 20
	goto aT
aU:
	m.StepsLeft = b - 1
	ry = Fn638(m, bZ, cE, eS, c)
	a = m.M
	b = m.StepsLeft
	rz = m.G1
	if rz == 1 {
		i = L
		j = eS
		k = c
		l = X
		n = bZ
		o = cE
		p = aZ
		q = ah
		r = ag
		s = aB
		t = Y
		u = ax
		v = R
		w = d
		x = aa
		y = cF
		z = ab
		A = ac
		B = aC
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 7
		goto a
	}
	eT = ry
	goto aV
aW:
	rB = base.B2i32(eT != 94)
	if eT != 94 {
		eU = rB
		eV = bZ
		e = cF
		goto i
	}
	rC = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dz = bZ + rC
	kd = base.B2i32(uint32(cE) <= uint32(dz))
	if uint32(cE) <= uint32(dz) {
		eU = dz
		eV = kd
		e = cF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = dz
	ke = dz
	kf = kd
	kg = 0
	goto aX
aY:
	ho = *(*int32)(unsafe.Add(a, uint32(K)+1096))
	kh = ho + 12
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+1)))
	ki = 0
	kj = base.B2i32(rE&32 == ki)
	if kj == ki {
		goto e5
	}
	hp = kh
e6:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = hq
	*(*int32)(unsafe.Add(a, uint32(K)+44)) = hq
	p9 = 0
	*(*int64)(unsafe.Add(a, uint32(K)+28)) = p9
	*(*int64)(unsafe.Add(a, uint32(K)+48)) = p9
	kk = *(*int32)(unsafe.Add(a, uint32(ho+8)))
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = hp
	kl = hp + kk
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = kl
	hr = kl
	hs = kk
	a1 = kj
	aj = aZ & 3145728
	am = hq
	goto aZ
e5:
	rF = *(*int32)(unsafe.Add(a, uint32(kh)))
	hp = rF
	goto e6
a0:
	if e != 0 {
		k2 = hr
		k3 = hs
		hJ = aZ
		hK = ax
		goto bi
	}
	ht = -1024
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = ht + (K - -64)
	hc = 4294967297
	*(*int64)(unsafe.Add(a, uint32(eW+1048))) = hc
	*(*int64)(unsafe.Add(a, uint32(eW+1040))) = hc
	km = eW + 1032
	*(*int64)(unsafe.Add(a, uint32(km))) = hc
	*(*int64)(unsafe.Add(a, uint32(eW+1024))) = hc
	hu = ht + 32
	if hu != 0 {
		ht = hu
		goto e7
	}
	eX = K + 44
	hv = hu
	bD = km
	eY = 0
	goto a1
a2:
	m.StepsLeft = b - 1
	rI = Fn4284(m, eX, c)
	a = m.M
	b = m.StepsLeft
	rJ = m.G1
	if rJ == 1 {
		i = L
		j = eX
		k = c
		l = X
		n = hv
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = eY
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 8
		goto a
	}
	eZ = rI
	goto a3
a4:
	e0 = hv
	goto a5
a6:
	kn = rK
	goto a7
a8:
	bd = eZ
	ko = e0
	cG = eY
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rM = m.G1
	if rM != 0 {
		goto e9
	}
	e1 = base.B2i32(255 < uint32(bd))
fa:
	rN = m.G1
	if e1|rN == 0 {
		goto fb
	}
	rO = m.G1
	if cG != 0 {
		goto fc
	}
	kr = 1
fd:
	if kr != 0 {
		goto fe
	}
	dA = cG
ff:
	sl = m.G1
	if sl != 0 {
		goto fg
	}
	dB = base.B2i32(1073741823 < uint32(bd))
fh:
	sm = m.G1
	if dB|sm != 0 {
		goto fi
	}
	kK = 1
	e5 = bd<<(uint(kK)%32) | kK
fj:
	sZ = m.G1
	if base.B2i32(sZ == 0)|base.B2i32(h == 11) != 0 {
		goto fk
	}
	kL = e5
fl:
	kM = kL
	hE = dB
	e6 = dA
fm:
	s2 = m.G1
	if s2 != 0 {
		goto fn
	}
	e7 = K + 44
fo:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(h == 12) != 0 {
		goto fp
	}
	dC = e7
fq:
	s6 = m.G1
	if s6 == 0 {
		goto fr
	}
	kO = hE
fs:
	kP = dC
	hF = kO
	e8 = e6
	goto a9
e9:
	e1 = ko
	goto fa
fb:
	kp = K - -64
	kq = kp + bd<<2
	*(*int32)(unsafe.Add(a, uint32(kq))) = -1
	kM = kq
	hE = kp
	e6 = cG
	goto fm
fc:
	kr = rO
	goto fd
fe:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(h == 9) != 0 {
		goto ft
	}
	kz = cG
fu:
	dA = kz
	goto ff
ft:
	hw = 0
	rQ = m.G1
	if rQ == 2 {
		goto fv
	}
	kt = hw
	ku = hw
fw:
	rX = m.G1
	if rX == 2 {
		goto fx
	}
	kv = hw
fy:
	r4 = m.G1
	if r4 == 0 {
		goto fz
	}
	e2 = kt
	hx = ku
fA:
	r7 = m.G1
	kw = 0
	if base.B2i32(r7 == kw)|base.B2i32(kv == kw) != 0 {
		goto fB
	}
	hy = e2
fC:
	sa = m.G1
	if sa == 0 {
		goto fD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	sk = m.G1
	if sk == 1 {
		i = L
		j = bd
		k = c
		l = X
		n = e1
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = cG
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 9
		goto a
	}
	kz = ky
	goto fu
fv:
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT - 8
	rU = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(rU)))
	rV = *(*int32)(unsafe.Add(a, uint32(ks)))
	rW = *(*int32)(unsafe.Add(a, uint32(ks)+4))
	kt = rV
	ku = rW
	goto fw
fE:
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sc))) = 0
	sd = m.G2
	se = m.G2
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	*(*int32)(unsafe.Add(a, uint32(sd))) = sf + 4
	sg = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = e2
	*(*int32)(unsafe.Add(a, uint32(kx)+4)) = hx
	sh = m.G2
	si = m.G2
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	*(*int32)(unsafe.Add(a, uint32(sh))) = sj + 8
	ky = 0
	goto x
fx:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 4
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	kv = r3
	goto fy
fz:
	r5 = *(*int32)(unsafe.Add(a, _consts[4]))
	r6 = *(*int32)(unsafe.Add(a, _consts[9]))
	e2 = r6
	hx = r5
	goto fA
fB:
	m.StepsLeft = b - 1
	r8 = Fn1440(m, e2, hx, 8, 48)
	a = m.M
	b = m.StepsLeft
	r9 = m.G1
	if r9 == 1 {
		goto fE
	}
	hy = r8
	goto fC
fD:
	*(*int32)(unsafe.Add(a, uint32(hy+8))) = 2
	ky = hy
	goto x
fg:
	dB = e1
	goto fh
fi:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(h == 10) != 0 {
		goto fF
	}
	kJ = bd
fG:
	e5 = kJ
	goto fj
fF:
	hz = 0
	so = m.G1
	if so == 2 {
		goto fH
	}
	e3 = bd
	kA = hz
	kB = hz
fI:
	sw = m.G1
	if sw == 2 {
		goto fJ
	}
	hB = hz
fK:
	sD = m.G1
	if sD == 0 {
		goto fL
	}
	e4 = kA
	hC = kB
fM:
	sG = m.G1
	kC = 0
	if base.B2i32(sG == kC)|base.B2i32(hB == kC) != 0 {
		goto fN
	}
	a2 = e4
fO:
	sJ = m.G1
	if sJ == 0 {
		goto fP
	}
fQ:
	sL = m.G1
	if base.B2i32(sL == 0)|base.B2i32(hB == 1) != 0 {
		goto fR
	}
fS:
	sN = m.G1
	if sN == 0 {
		goto fT
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	sY = m.G1
	if sY == 1 {
		i = L
		j = bd
		k = c
		l = X
		n = dB
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = dA
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 10
		goto a
	}
	kJ = kI
	goto fG
fH:
	sp = m.G2
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sp))) = sr - 12
	ss = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(ss)))
	st = *(*int32)(unsafe.Add(a, uint32(hA)))
	su = *(*int32)(unsafe.Add(a, uint32(hA)+8))
	sv = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	e3 = st
	kA = sv
	kB = su
	goto fI
z:
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = kH
	sR = m.G2
	sS = m.G2
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	*(*int32)(unsafe.Add(a, uint32(sR))) = sT + 4
	sU = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(sU)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = e3
	*(*int32)(unsafe.Add(a, uint32(hD)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(hD)+8)) = hC
	sV = m.G2
	sW = m.G2
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	*(*int32)(unsafe.Add(a, uint32(sV))) = sX + 12
	kI = 0
	goto y
fJ:
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz - 4
	sA = m.G2
	sB = *(*int32)(unsafe.Add(a, uint32(sA)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	hB = sC
	goto fK
fL:
	sE = *(*int32)(unsafe.Add(a, _consts[81]))
	sF = *(*int32)(unsafe.Add(a, _consts[9]))
	e4 = sF
	hC = sE
	goto fM
fN:
	m.StepsLeft = b - 1
	sH = Fn1440(m, e4, hC, 10, 20)
	a = m.M
	b = m.StepsLeft
	sI = m.G1
	if sI == 1 {
		kG = e4
		kH = 0
		goto z
	}
	a2 = sH
	goto fO
fP:
	sK = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = sK&-253953 | 57344
	goto fQ
fR:
	m.StepsLeft = b - 1
	Fn4765(m, a2)
	a = m.M
	b = m.StepsLeft
	kD = 1
	sM = m.G1
	if sM == kD {
		kG = a2
		kH = kD
		goto z
	}
	goto fS
fT:
	kE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if kE&16384 != 0 {
		goto fU
	}
	sO = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = e3
	kF = 1
fV:
	*(*int32)(unsafe.Add(a, uint32(a2+8))) = kF
	kI = a2
	goto y
fU:
	*(*int32)(unsafe.Add(a, uint32(a2))) = kE&-229377 | 32768
	kF = e3
	goto fV
fk:
	m.StepsLeft = b - 1
	s0 = Fn1661(m, dA, e5, 6)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		i = L
		j = e5
		k = c
		l = X
		n = dB
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = dA
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 11
		goto a
	}
	kL = s0
	goto fl
fn:
	e7 = kM
	goto fo
fp:
	m.StepsLeft = b - 1
	s4 = Fn4284(m, e7, c)
	a = m.M
	b = m.StepsLeft
	s5 = m.G1
	if s5 == 1 {
		i = L
		j = e7
		k = c
		l = X
		n = hE
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = e6
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 12
		goto a
	}
	dC = s4
	goto fq
fr:
	kN = base.B2i32(dC != -1)
	if dC != -1 {
		bd = dC
		ko = kN
		cG = e6
		goto e8
	}
	kO = kN
	goto fs
bb:
	e9 = kQ
	goto bc
bd:
	m.StepsLeft = b - 1
	s9 = Fn4284(m, e9, c)
	a = m.M
	b = m.StepsLeft
	ta = m.G1
	if ta == 1 {
		i = L
		j = e9
		k = c
		l = X
		n = hF
		o = a1
		p = bD
		q = ah
		r = ag
		s = aj
		t = Y
		u = e8
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 13
		goto a
	}
	fa = s9
	goto be
bf:
	kR = base.B2i32(fa != -1)
	if fa != -1 {
		kQ = kR
		goto ba
	}
	kS = kR
	goto bg
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hG = 0
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = -1
	dD = hG + (K - -64)
	td = *(*int32)(unsafe.Add(a, uint32(dD)))
	if td == kT {
		goto fX
	}
	kU = cH
fY:
	*(*int32)(unsafe.Add(a, uint32(dD))) = kU
	kV = -1
	kW = dD + 4
	te = *(*int32)(unsafe.Add(a, uint32(kW)))
	if te == kV {
		goto fZ
	}
	kX = cH
f0:
	*(*int32)(unsafe.Add(a, uint32(kW))) = kX
	kY = -1
	kZ = dD + 8
	tf = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if tf == kY {
		goto f1
	}
	hH = cH
f2:
	*(*int32)(unsafe.Add(a, uint32(kZ))) = hH
	k0 = -1
	k1 = dD + 12
	tg = *(*int32)(unsafe.Add(a, uint32(k1)))
	if tg == k0 {
		goto f3
	}
	hI = cH
f4:
	*(*int32)(unsafe.Add(a, uint32(k1))) = hI
	fb = hG + 16
	th = base.B2i32(fb != 1024)
	if fb != 1024 {
		hG = fb
		goto fW
	}
	h4 = th
	b1 = cH
	b2 = fb
	fu = hI
	b3 = ah
	b4 = hH
	P = e8
	Q = cH
	goto r
fX:
	kU = kT
	goto fY
fZ:
	kX = kV
	goto f0
f1:
	hH = kY
	goto f2
f3:
	hI = k0
	goto f4
bj:
	base.MemoryFill(m, K - -64, int32(255), int32(1024))
	fc = K + 44
	fd = -1
	goto bk
bl:
	m.StepsLeft = b - 1
	tk = Fn4284(m, fc, c)
	a = m.M
	b = m.StepsLeft
	tl = m.G1
	if tl == 1 {
		i = L
		j = fc
		k = c
		l = X
		n = fd
		o = a1
		p = hJ
		q = ah
		r = ag
		s = aj
		t = Y
		u = hK
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 14
		goto a
	}
	fe = tk
	goto bm
bn:
	hL = base.B2i32(fe != -1)
	if hL != 0 {
		k4 = hL
		k5 = 0
		goto bo
	}
	h4 = fe
	b1 = fd
	b2 = a1
	fu = hL
	b3 = ah
	b4 = ag
	P = 0
	Q = am
	goto r
bq:
	ff = k6
	goto br
bs:
	m.StepsLeft = b - 1
	tp = Fn4284(m, ff, c)
	a = m.M
	b = m.StepsLeft
	tq = m.G1
	if tq == 1 {
		i = L
		j = cI
		k = c
		l = X
		n = ff
		o = hM
		p = hN
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 15
		goto a
	}
	dE = tp
	goto bt
bu:
	ts = *(*int32)(unsafe.Add(a, uint32(K)+28))
	tt = base.B2i32(dE == -1)
	if dE == -1 {
		goto f5
	}
	k7 = dE
f6:
	aL = k7
	bf = tt
	fg = base.B2i32(255 < uint32(cI))
	goto bv
f5:
	k7 = ts
	goto f6
bw:
	if fg != 0 {
		b0 = cI
		hP = fg
		goto bB
	}
	k8 = K - -64
	k9 = k8 + cI<<2
	*(*int32)(unsafe.Add(a, uint32(k9))) = aL
	hO = k9
	fh = k8
	goto bx
by:
	m.StepsLeft = b - 1
	tw = Fn640(m, aL, c)
	a = m.M
	b = m.StepsLeft
	tx = m.G1
	if tx == 1 {
		i = L
		j = hO
		k = c
		l = X
		n = aL
		o = bf
		p = fh
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 16
		goto a
	}
	fi = tw
	goto bz
bA:
	tz = base.B2i32(fi == 1)
	if fi == 1 {
		goto f7
	}
	la = 0
f8:
	lH = tz
	lI = aL
	h3 = fh
	fq = la
	fr = bE
	goto bQ
f7:
	la = be
	goto f8
bC:
	lb = tA
	goto bD
bE:
	tB = m.G1
	if base.B2i32(tB == 0)|base.B2i32(h == 17) != 0 {
		goto f9
	}
	lj = bE
ga:
	cJ = lj
	goto bF
f9:
	hQ = 0
	tC = m.G1
	if tC == 2 {
		goto gb
	}
	ld = hQ
	le = hQ
gc:
	tJ = m.G1
	if tJ == 2 {
		goto gd
	}
	lf = hQ
ge:
	tQ = m.G1
	if tQ == 0 {
		goto gf
	}
	fj = ld
	hR = le
gg:
	tT = m.G1
	lg = 0
	if base.B2i32(tT == lg)|base.B2i32(lf == lg) != 0 {
		goto gh
	}
	hS = fj
gi:
	tW = m.G1
	if tW == 0 {
		goto gj
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	t6 = m.G1
	if t6 == 1 {
		i = L
		j = b0
		k = c
		l = X
		n = aL
		o = bf
		p = hP
		q = be
		r = ag
		s = aj
		t = Y
		u = bE
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 17
		goto a
	}
	lj = li
	goto ga
gb:
	tD = m.G2
	tE = m.G2
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tF - 8
	tG = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(tG)))
	tH = *(*int32)(unsafe.Add(a, uint32(lc)))
	tI = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	ld = tH
	le = tI
	goto gc
gk:
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = 0
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 + 4
	t2 = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = fj
	*(*int32)(unsafe.Add(a, uint32(lh)+4)) = hR
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 8
	li = 0
	goto A
gd:
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM - 4
	tN = m.G2
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	lf = tP
	goto ge
gf:
	tR = *(*int32)(unsafe.Add(a, _consts[4]))
	tS = *(*int32)(unsafe.Add(a, _consts[9]))
	fj = tS
	hR = tR
	goto gg
gh:
	m.StepsLeft = b - 1
	tU = Fn1440(m, fj, hR, 8, 48)
	a = m.M
	b = m.StepsLeft
	tV = m.G1
	if tV == 1 {
		goto gk
	}
	hS = tU
	goto gi
gj:
	*(*int32)(unsafe.Add(a, uint32(hS+8))) = 2
	li = hS
	goto A
bG:
	fk = hP
	goto bH
bI:
	t9 = m.G1
	if base.B2i32(t9 == 0)|base.B2i32(h == 18) != 0 {
		goto gl
	}
	lt = b0
gm:
	dF = lt
	goto bJ
gl:
	hT = 0
	ua = m.G1
	if ua == 2 {
		goto gn
	}
	fl = b0
	lk = hT
	ll = hT
gp:
	ui = m.G1
	if ui == 2 {
		goto gq
	}
	hV = hT
gr:
	up = m.G1
	if up == 0 {
		goto gs
	}
	fm = lk
	hW = ll
gt:
	us = m.G1
	lm = 0
	if base.B2i32(us == lm)|base.B2i32(hV == lm) != 0 {
		goto gu
	}
	a3 = fm
gv:
	uv = m.G1
	if uv == 0 {
		goto gw
	}
gx:
	ux = m.G1
	if base.B2i32(ux == 0)|base.B2i32(hV == 1) != 0 {
		goto gy
	}
gz:
	uz = m.G1
	if uz == 0 {
		goto gA
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	uK = m.G1
	if uK == 1 {
		i = L
		j = b0
		k = c
		l = X
		n = aL
		o = bf
		p = fk
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 18
		goto a
	}
	lt = ls
	goto gm
gn:
	ub = m.G2
	uc = m.G2
	ud = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(ub))) = ud - 12
	ue = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(ue)))
	uf = *(*int32)(unsafe.Add(a, uint32(hU)))
	ug = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	uh = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	fl = uf
	lk = uh
	ll = ug
	goto gp
C:
	uB = m.G2
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uC))) = lr
	uD = m.G2
	uE = m.G2
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(uD))) = uF + 4
	uG = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(uG)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = fl
	*(*int32)(unsafe.Add(a, uint32(hX)+4)) = lq
	*(*int32)(unsafe.Add(a, uint32(hX)+8)) = hW
	uH = m.G2
	uI = m.G2
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	*(*int32)(unsafe.Add(a, uint32(uH))) = uJ + 12
	ls = 0
	goto B
gq:
	uj = m.G2
	uk = m.G2
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	*(*int32)(unsafe.Add(a, uint32(uj))) = ul - 4
	um = m.G2
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	hV = uo
	goto gr
gs:
	uq = *(*int32)(unsafe.Add(a, _consts[81]))
	ur = *(*int32)(unsafe.Add(a, _consts[9]))
	fm = ur
	hW = uq
	goto gt
gu:
	m.StepsLeft = b - 1
	ut = Fn1440(m, fm, hW, 10, 20)
	a = m.M
	b = m.StepsLeft
	uu = m.G1
	if uu == 1 {
		lq = fm
		lr = 0
		goto C
	}
	a3 = ut
	goto gv
gw:
	uw = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = uw&-253953 | 57344
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn4765(m, a3)
	a = m.M
	b = m.StepsLeft
	ln = 1
	uy = m.G1
	if uy == ln {
		lq = a3
		lr = ln
		goto C
	}
	goto gz
gA:
	lo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if lo&16384 != 0 {
		goto gB
	}
	uA = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	*(*int32)(unsafe.Add(a, uint32(uA))) = fl
	lp = 1
gC:
	*(*int32)(unsafe.Add(a, uint32(a3+8))) = lp
	ls = a3
	goto B
gB:
	*(*int32)(unsafe.Add(a, uint32(a3))) = lo&-229377 | 32768
	lp = fl
	goto gC
bK:
	dG = fk
	goto bL
bM:
	uN = m.G1
	if base.B2i32(uN == 0)|base.B2i32(h == 19) != 0 {
		goto gD
	}
	lE = aL
gE:
	fp = lE
	goto bN
gD:
	hY = 0
	uO = m.G1
	if uO == 2 {
		goto gF
	}
	fn = aL
	lv = hY
	lw = hY
gG:
	uW = m.G1
	if uW == 2 {
		goto gH
	}
	h0 = hY
gI:
	u3 = m.G1
	if u3 == 0 {
		goto gJ
	}
	fo = lv
	h1 = lw
gK:
	u6 = m.G1
	lx = 0
	if base.B2i32(u6 == lx)|base.B2i32(h0 == lx) != 0 {
		goto gL
	}
	a4 = fo
gM:
	u9 = m.G1
	if u9 == 0 {
		goto gN
	}
gO:
	vb = m.G1
	if base.B2i32(vb == 0)|base.B2i32(h0 == 1) != 0 {
		goto gP
	}
gQ:
	vd = m.G1
	if vd == 0 {
		goto gR
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	vo = m.G1
	if vo == 1 {
		i = L
		j = dF
		k = c
		l = X
		n = aL
		o = bf
		p = dG
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 19
		goto a
	}
	lE = lD
	goto gE
gF:
	uP = m.G2
	uQ = m.G2
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = uR - 12
	uS = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	uU = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	uV = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	fn = uT
	lv = uV
	lw = uU
	goto gG
E:
	vf = m.G2
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	*(*int32)(unsafe.Add(a, uint32(vg))) = lC
	vh = m.G2
	vi = m.G2
	vj = *(*int32)(unsafe.Add(a, uint32(vi)))
	*(*int32)(unsafe.Add(a, uint32(vh))) = vj + 4
	vk = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(vk)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = fn
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = lB
	*(*int32)(unsafe.Add(a, uint32(h2)+8)) = h1
	vl = m.G2
	vm = m.G2
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	*(*int32)(unsafe.Add(a, uint32(vl))) = vn + 12
	lD = 0
	goto D
gH:
	uX = m.G2
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	*(*int32)(unsafe.Add(a, uint32(uX))) = uZ - 4
	u0 = m.G2
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	h0 = u2
	goto gI
gJ:
	u4 = *(*int32)(unsafe.Add(a, _consts[81]))
	u5 = *(*int32)(unsafe.Add(a, _consts[9]))
	fo = u5
	h1 = u4
	goto gK
gL:
	m.StepsLeft = b - 1
	u7 = Fn1440(m, fo, h1, 10, 20)
	a = m.M
	b = m.StepsLeft
	u8 = m.G1
	if u8 == 1 {
		lB = fo
		lC = 0
		goto E
	}
	a4 = u7
	goto gM
gN:
	va = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = va&-253953 | 57344
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn4765(m, a4)
	a = m.M
	b = m.StepsLeft
	ly = 1
	vc = m.G1
	if vc == ly {
		lB = a4
		lC = ly
		goto E
	}
	goto gQ
gR:
	lz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if lz&16384 != 0 {
		goto gS
	}
	ve = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = fn
	lA = 1
gT:
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = lA
	lD = a4
	goto D
gS:
	*(*int32)(unsafe.Add(a, uint32(a4))) = lz&-229377 | 32768
	lA = fn
	goto gT
bO:
	m.StepsLeft = b - 1
	vq = Fn1661(m, cJ, dF, fp)
	a = m.M
	b = m.StepsLeft
	vr = m.G1
	if vr == 1 {
		i = L
		j = dF
		k = c
		l = X
		n = fp
		o = bf
		p = dG
		q = be
		r = ag
		s = aj
		t = Y
		u = cJ
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 20
		goto a
	}
	lG = vq
	goto bP
bR:
	fs = K + 44
	ft = -1
	goto bS
bT:
	m.StepsLeft = b - 1
	vu = Fn4284(m, fs, c)
	a = m.M
	b = m.StepsLeft
	vv = m.G1
	if vv == 1 {
		i = L
		j = fs
		k = c
		l = X
		n = ft
		o = bf
		p = h3
		q = fq
		r = ag
		s = aj
		t = Y
		u = fr
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = am
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 21
		goto a
	}
	dH = vu
	goto bU
bV:
	lJ = base.B2i32(dH != -1)
	if dH != -1 {
		cI = dH
		k6 = ft
		hM = bf
		hN = lJ
		be = fq
		bE = fr
		goto bp
	}
	lK = lJ
	goto bW
bX:
	lL = am
	goto bY
bZ:
	vz = base.B2i32(aj != 2097152)
	if aj != 2097152 {
		h5 = vz
		h6 = aj
		goto F
	}
	lM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	vA = base.B2i32(lM != 1)
	if lM != 1 {
		h5 = vA
		h6 = 2097152
		goto F
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	lN = vB & 1
	if lN != 0 {
		goto gU
	}
	lO = 1048576
gV:
	h5 = lN
	h6 = lO
F:
	h7 = h5
	cK = h6
	goto b0
gU:
	lO = 2097152
	goto gV
b1:
	dI = 0
	vD = m.G1
	if vD == 2 {
		goto gW
	}
	aM = L
	lP = dI
	lQ = dI
	h8 = dI
	h9 = dI
gX:
	vN = m.G1
	if vN == 2 {
		goto gY
	}
	fv = dI
gZ:
	vU = m.G1
	if vU == 0 {
		goto g0
	}
	fw = lP
	fx = lQ
g1:
	vV = m.G1
	if fx != 0 {
		goto g2
	}
	lS = 1
g3:
	if lS == 0 {
		bF = fw
		goto c
	}
	vW = m.G1
	lT = 0
	if base.B2i32(vW == lT)|base.B2i32(fv == lT) != 0 {
		goto g4
	}
g5:
	vY = m.G1
	if vY == 0 {
		goto g6
	}
	fy = fw
	ia = fx
	fz = h8
	fA = h9
g7:
	v0 = m.G1
	if v0 == 0 {
		goto g8
	}
	fB = fy
	fC = ia
g9:
	v1 = m.G1
	if fC != 0 {
		goto ha
	}
	lW = 1
hb:
	if lW != 0 {
		goto hc
	}
	ib = fB
hd:
	v5 = m.G1
	if v5 == 0 {
		goto he
	}
	l4 = ib
	l5 = fC
hf:
	ic = l4
	id = l5
hg:
	v8 = m.G1
	if base.B2i32(v8 == 0)|base.B2i32(fv == 2) != 0 {
		goto hh
	}
hi:
	wa = m.G1
	if wa == 0 {
		goto hj
	}
	l6 = ic
hk:
	bF = l6
c:
	wc = m.G1
	l7 = 3145728
	if base.B2i32(wc == 0)&base.B2i32(bF&l7 == l7) != 0 {
		goto hl
	}
G:
	wm = m.G1
	if wm == 1 {
		i = L
		j = h7
		k = c
		l = X
		n = b1
		o = b2
		p = fu
		q = b3
		r = b4
		s = cK
		t = Y
		u = P
		v = R
		w = d
		x = aa
		y = e
		z = ab
		A = ac
		B = Q
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 22
		goto a
	}
	goto b2
gW:
	vE = m.G2
	vF = m.G2
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	*(*int32)(unsafe.Add(a, uint32(vE))) = vG - 20
	vH = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(vH)))
	vI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	vJ = *(*int32)(unsafe.Add(a, uint32(dJ)+8))
	vK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	vL = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	vM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	aM = vI
	lP = vM
	lQ = vJ
	h8 = vL
	h9 = vK
	goto gX
l:
	wd = m.G2
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	*(*int32)(unsafe.Add(a, uint32(we))) = ij
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 4
	wi = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(wi)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aM
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(dK)+12)) = ii
	*(*int32)(unsafe.Add(a, uint32(dK)+16)) = ih
	wj = m.G2
	wk = m.G2
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = wl + 20
	goto G
gY:
	vO = m.G2
	vP = m.G2
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = vQ - 4
	vR = m.G2
	vS = *(*int32)(unsafe.Add(a, uint32(vR)))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	fv = vT
	goto gZ
g0:
	lR = *(*int32)(unsafe.Add(a, uint32(aM)))
	fw = lR
	fx = base.B2i32(lR&1074321408 == 0)
	goto g1
g2:
	lS = vV
	goto g3
g4:
	m.StepsLeft = b - 1
	Fn3983(m, aM)
	a = m.M
	b = m.StepsLeft
	vX = m.G1
	if vX == 1 {
		ie = fw
		ig = fx
		ih = h8
		ii = h9
		ij = 0
		goto l
	}
	goto g5
g6:
	a5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if a5&8192 == 0 {
		bF = a5
		goto c
	}
	if a5&1073745920 == 0 {
		bF = a5
		goto c
	}
	if aM == 0 {
		bF = a5
		goto c
	}
	if aM&3 != 0 {
		bF = a5
		goto c
	}
	if a5&31 == 27 {
		bF = a5
		goto c
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	fy = a5
	ia = 1
	fz = base.B2i32(uint32(a5&532676608) < 12582912)
	fA = vZ
	goto g7
g8:
	if fz != 0 {
		ic = fy
		id = ia
		goto hg
	}
	lU = 127
	lV = int32(uint32(fy)>>22) & lU
	fB = lV
	fC = base.B2i32(lV != lU)
	goto g9
ha:
	lW = v1
	goto hb
hc:
	v2 = m.G1
	if base.B2i32(v2 == 0)|base.B2i32(fv == 1) != 0 {
		goto hm
	}
	lY = fB
hn:
	ib = lY
	goto hd
hm:
	m.StepsLeft = b - 1
	v3 = Fn604(m, aM)
	a = m.M
	b = m.StepsLeft
	lX = 1
	v4 = m.G1
	if v4 == lX {
		ie = fB
		ig = fC
		ih = fz
		ii = fA
		ij = lX
		goto l
	}
	lY = v3
	goto hn
he:
	m.StepsLeft = b - 1
	v6 = Fn611(m, ib)
	a = m.M
	b = m.StepsLeft
	lZ = v6 + 12
	v7 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l4 = lZ
	l5 = v7
	goto hf
hh:
	m.StepsLeft = b - 1
	Fn3975(m, aM, fA, 0, id)
	a = m.M
	b = m.StepsLeft
	v9 = m.G1
	if v9 == 1 {
		ie = ic
		ig = id
		ih = fz
		ii = fA
		ij = 2
		goto l
	}
	goto hi
hj:
	wb = *(*int32)(unsafe.Add(a, uint32(aM)))
	l6 = wb
	goto hk
hl:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF & -3145729
	goto G
b3:
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if wo&32 != 0 {
		goto ho
	}
	ik = f
hp:
	l8 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	l9 = c + 12
	wq = *(*int32)(unsafe.Add(a, uint32(l9)))
	cL = ik
	fD = base.B2i32(X == 0)
	fE = l9
	N = l8 + ik
	cM = l8
	O = wq
	goto b4
ho:
	wp = *(*int32)(unsafe.Add(a, uint32(f)))
	ik = wp
	goto hp
b5:
	if fD != 0 {
		Z = L
		bh = cL
		d5 = fD
		aq = b1
		d6 = b2
		d7 = fE
		b9 = b3
		cW = b4
		ca = cK
		i0 = Y
		cb = R
		bi = cM
		cc = S
		cd = T
		ce = U
		cf = V
		cg = W
		goto dr
	}
	fF = cM + O
	fG = 0
	goto b6
b7:
	ma = 1
	m.StepsLeft = b - 1
	wt = Fn1544(m, fF, ma)
	a = m.M
	b = m.StepsLeft
	wu = m.G1
	if wu == ma {
		i = L
		j = cL
		k = c
		l = fF
		n = b1
		o = b2
		p = fE
		q = b3
		r = b4
		s = cK
		t = fG
		u = P
		v = R
		w = d
		x = N
		y = e
		z = cM
		A = O
		B = Q
		C = S
		D = T
		E = U
		F = V
		G = f
		H = W
		I = g
		J = 23
		goto a
	}
	dL = wt
	goto b8
b9:
	il = fF
	goto ca
cb:
	if il != 0 {
		mb = dL
		mc = -1
		md = 0
		aD = c + 28
		aE = d + 20
		aF = base.B2i32(c == d)
		goto cc
	}
	ap = L
	ng = cL
	a7 = dL
	nh = b1
	iU = b2
	aU = dL
	bJ = b3
	bK = b4
	bL = cK
	bM = fG
	bN = R
	bO = cM
	bP = S
	bQ = T
	bR = U
	bS = V
	bT = W
	goto c9
ce:
	m.StepsLeft = b - 1
	wy = Fn637(m, bg, N, d)
	a = m.M
	b = m.StepsLeft
	wz = m.G1
	if wz == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = im
		o = in
		p = ay
		q = dM
		r = at
		s = ak
		t = aN
		u = P
		v = dN
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 24
		goto a
	}
	bG = wy
	goto cf
cg:
	fH = in
	goto ch
ci:
	if fH != 0 {
		mA = bg
		iz = bG
		iA = fH
		iB = dM
		iC = dN
		iD = au
		goto cJ
	}
	wC = *(*int32)(unsafe.Add(a, uint32(aE)))
	fI = wC
	goto cj
ck:
	m.StepsLeft = b - 1
	wE = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, bg, N, d)
	a = m.M
	b = m.StepsLeft
	wF = m.G1
	if wF == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = bG
		o = fI
		p = ay
		q = dM
		r = at
		s = ak
		t = aN
		u = P
		v = dN
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 25
		goto a
	}
	ao = wE
	goto cl
cm:
	fJ = bG
	b5 = base.B2i32(c == d)
	goto cn
co:
	me = wH
	goto cp
cq:
	wI = m.G1
	if base.B2i32(wI == 0)|base.B2i32(h == 26) != 0 {
		goto hq
	}
	mf = fJ
hr:
	aP = mf
	goto cr
hq:
	m.StepsLeft = b - 1
	wJ = Fn640(m, ao, c)
	a = m.M
	b = m.StepsLeft
	wK = m.G1
	if wK == 1 {
		i = an
		j = bg
		k = c
		l = ai
		n = bG
		o = ao
		p = ay
		q = fJ
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 26
		goto a
	}
	mf = wJ
	goto hr
cs:
	aG = bg + bG
	io = base.B2i32(255 < uint32(ao))
	goto ct
cu:
	if io == 0 {
		goto hs
	}
	wO = base.B2i32(P == 0)
	if P == 0 {
		dP = an
		dQ = aG
		dR = wO
		cN = ao
		dS = aP
		dT = b5
		dU = au
		goto e
	}
	fK = base.B2i32(1073741823 < uint32(ao))
	goto cv
hs:
	mg = ao << 2
	wN = *(*int32)(unsafe.Add(a, uint32(mg+(K - -64))))
	aQ = wN
	fP = mg
	goto j
cw:
	wQ = m.G1
	if base.B2i32(wQ == 0)|base.B2i32(h == 27) != 0 {
		goto ht
	}
	mq = fK
hu:
	fN = mq
	goto cx
ht:
	ip = 0
	wR = m.G1
	if wR == 2 {
		goto hv
	}
	fL = ao
	mh = ip
	mi = ip
hw:
	wZ = m.G1
	if wZ == 2 {
		goto hx
	}
	ir = ip
hy:
	w6 = m.G1
	if w6 == 0 {
		goto hz
	}
	fM = mh
	is = mi
hA:
	w9 = m.G1
	mj = 0
	if base.B2i32(w9 == mj)|base.B2i32(ir == mj) != 0 {
		goto hB
	}
	a6 = fM
hC:
	xc = m.G1
	if xc == 0 {
		goto hD
	}
hE:
	xe = m.G1
	if base.B2i32(xe == 0)|base.B2i32(ir == 1) != 0 {
		goto hF
	}
hG:
	xg = m.G1
	if xg == 0 {
		goto hH
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	xr = m.G1
	if xr == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = fK
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 27
		goto a
	}
	mq = mp
	goto hu
hv:
	wS = m.G2
	wT = m.G2
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	*(*int32)(unsafe.Add(a, uint32(wS))) = wU - 12
	wV = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(wV)))
	wW = *(*int32)(unsafe.Add(a, uint32(iq)))
	wX = *(*int32)(unsafe.Add(a, uint32(iq)+8))
	wY = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	fL = wW
	mh = wY
	mi = wX
	goto hw
I:
	xi = m.G2
	xj = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = mo
	xk = m.G2
	xl = m.G2
	xm = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xk))) = xm + 4
	xn = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(xn)))
	*(*int32)(unsafe.Add(a, uint32(it))) = fL
	*(*int32)(unsafe.Add(a, uint32(it)+4)) = mn
	*(*int32)(unsafe.Add(a, uint32(it)+8)) = is
	xo = m.G2
	xp = m.G2
	xq = *(*int32)(unsafe.Add(a, uint32(xp)))
	*(*int32)(unsafe.Add(a, uint32(xo))) = xq + 12
	mp = 0
	goto H
hx:
	w0 = m.G2
	w1 = m.G2
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)))
	*(*int32)(unsafe.Add(a, uint32(w0))) = w2 - 4
	w3 = m.G2
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	ir = w5
	goto hy
hz:
	w7 = *(*int32)(unsafe.Add(a, _consts[81]))
	w8 = *(*int32)(unsafe.Add(a, _consts[9]))
	fM = w8
	is = w7
	goto hA
hB:
	m.StepsLeft = b - 1
	xa = Fn1440(m, fM, is, 10, 20)
	a = m.M
	b = m.StepsLeft
	xb = m.G1
	if xb == 1 {
		mn = fM
		mo = 0
		goto I
	}
	a6 = xa
	goto hC
hD:
	xd = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = xd&-253953 | 57344
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn4765(m, a6)
	a = m.M
	b = m.StepsLeft
	mk = 1
	xf = m.G1
	if xf == mk {
		mn = a6
		mo = mk
		goto I
	}
	goto hG
hH:
	ml = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ml&16384 != 0 {
		goto hI
	}
	xh = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	*(*int32)(unsafe.Add(a, uint32(xh))) = fL
	mm = 1
hJ:
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = mm
	mp = a6
	goto H
hI:
	*(*int32)(unsafe.Add(a, uint32(a6))) = ml&-229377 | 32768
	mm = fL
	goto hJ
cy:
	xt = m.G1
	if xt == 2 {
		goto hK
	}
	fO = P
	iu = fN
hL:
	xA = m.G1
	xB = m.G1
	if xB == 2 {
		goto hM
	}
	mt = 0
hN:
	if base.B2i32(xA == 0)|base.B2i32(mt == 0) != 0 {
		goto hO
	}
	mu = fO
hP:
	xK = m.G1
	if xK == 0 {
		goto hQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	xU = m.G1
	if xU == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = fN
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = b5
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 28
		goto a
	}
	bH = mw
	goto cz
hK:
	xu = m.G2
	xv = m.G2
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	*(*int32)(unsafe.Add(a, uint32(xu))) = xw - 8
	xx = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(xx)))
	xy = *(*int32)(unsafe.Add(a, uint32(ms)))
	xz = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	fO = xy
	iu = xz
	goto hL
hR:
	xL = m.G2
	xM = *(*int32)(unsafe.Add(a, uint32(xL)))
	*(*int32)(unsafe.Add(a, uint32(xM))) = 0
	xN = m.G2
	xO = m.G2
	xP = *(*int32)(unsafe.Add(a, uint32(xO)))
	*(*int32)(unsafe.Add(a, uint32(xN))) = xP + 4
	xQ = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(xQ)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = fO
	*(*int32)(unsafe.Add(a, uint32(mv)+4)) = iu
	xR = m.G2
	xS = m.G2
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = xT + 8
	mw = 0
	goto J
hM:
	xC = m.G2
	xD = m.G2
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xC))) = xE - 4
	xF = m.G2
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	mt = xH
	goto hN
hO:
	m.StepsLeft = b - 1
	xI = Fn1648(m, fO, iu, 2)
	a = m.M
	b = m.StepsLeft
	xJ = m.G1
	if xJ == 1 {
		goto hR
	}
	mu = xI
	goto hP
hQ:
	mw = mu
	goto J
cA:
	iv = base.B2i32(bH != 2)
	if iv == 0 {
		goto hS
	}
	xW = base.B2i32(e == 0)
	if e == 0 {
		dP = an
		dQ = aG
		dR = bH
		cN = ao
		dS = aP
		dT = xW
		dU = au
		goto e
	}
	mx = 0
	iw = base.B2i32(bH&1 == mx)
	if iw == mx {
		goto hT
	}
	ix = iw
	goto cB
hS:
	if e != 0 {
		dP = an
		dQ = aG
		dR = Q
		cN = ao
		dS = aP
		dT = iv
		dU = au
		goto e
	}
	aQ = Q
	fP = iv
	goto j
hT:
	aQ = bH >> 1
	fP = iw
	goto j
cC:
	m.StepsLeft = b - 1
	xY = Fn2657(m, bH)
	a = m.M
	b = m.StepsLeft
	xZ = m.G1
	if xZ == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = bH
		o = ao
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = ix
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = au
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 29
		goto a
	}
	my = xY
	goto cD
cE:
	fQ = base.B2i32(aQ == -1)
	if aQ == -1 {
		dP = an
		dQ = aG
		dR = aQ
		cN = ao
		dS = aP
		dT = fQ
		dU = au
		goto e
	}
	fR = base.B2i32(aQ != at)
	if fR != 0 {
		fS = fR
		fT = fQ
		fU = 1
		goto cF
	}
	x1 = base.B2i32(ak != 1048576)
	if ak != 1048576 {
		f8 = an
		cU = aG
		f9 = ai
		iT = x1
		ga = fR
		gb = ay
		gc = aP
		gd = at
		ge = ak
		gf = aN
		gg = fQ
		gh = az
		gi = au
		gj = aO
		goto s
	}
	x2 = base.B2i32(127 < uint32(at))
	if 127 < uint32(at) {
		goto hU
	}
	mz = 1048576
hV:
	f8 = an
	cU = aG
	f9 = ai
	iT = x2
	ga = fR
	gb = ay
	gc = aP
	gd = at
	ge = mz
	gf = aN
	gg = fQ
	gh = az
	gi = au
	gj = aO
	goto s
hU:
	mz = 2097152
	goto hV
cG:
	m.StepsLeft = b - 1
	x4 = Fn640(m, aQ, c)
	a = m.M
	b = m.StepsLeft
	x5 = m.G1
	if x5 == 1 {
		i = an
		j = aG
		k = c
		l = ai
		n = aQ
		o = fS
		p = ay
		q = aP
		r = at
		s = ak
		t = aN
		u = P
		v = fT
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = fU
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 30
		goto a
	}
	iy = x4
	goto cH
cI:
	fX = an
	cO = aG
	cP = aQ
	mK = fS
	bI = iy
	fY = aQ
	cQ = 1
	mL = fT
	dV = fU
	goto cR
cK:
	if ai == 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(a, _consts[16]))
	if mB != 0 {
		goto hW
	}
	m.StepsLeft = b - 1
	Fn6053(m, ai)
	a = m.M
	b = m.StepsLeft
m:
	x8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = x8
	x9 = *(*int32)(unsafe.Add(a, _consts[31]))
	fV = x9
	fW = K + 16
	goto cL
hW:
	mC = *(*int32)(unsafe.Add(a, uint32(mB+552)))
	m.StepsLeft = b - 1
	dO = Fn6057(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, ai)
	a = m.M
	b = m.StepsLeft
	if dO == 0 {
		goto m
	}
	mD = mC + 4
	iE = *(*int32)(unsafe.Add(a, uint32(mD)))
	if uint32(iE) < uint32(dO) {
		goto hX
	}
	mE = dO
hY:
	*(*int32)(unsafe.Add(a, uint32(mD))) = iE - mE
	mF = mC + 632
	iF = *(*int32)(unsafe.Add(a, uint32(mF)))
	if uint32(iF) < uint32(dO) {
		goto hZ
	}
	mG = dO
h0:
	*(*int32)(unsafe.Add(a, uint32(mF))) = iF - mG
	goto m
hX:
	mE = iE
	goto hY
hZ:
	mG = iF
	goto h0
cM:
	m.StepsLeft = b - 1
	Fn1016(m, fV, 16801387, fW)
	a = m.M
	b = m.StepsLeft
	yb = m.G1
	if yb == 1 {
		i = fV
		j = fW
		k = c
		l = ai
		n = iz
		o = iA
		p = ay
		q = iB
		r = at
		s = ak
		t = aN
		u = P
		v = iC
		w = d
		x = N
		y = e
		z = az
		A = O
		B = Q
		C = iD
		D = aD
		E = aE
		F = aO
		G = f
		H = aF
		I = g
		J = 31
		goto a
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	mH = cN
	mI = -1
	mJ = aF
	goto cQ
cS:
	mM = ay - ai
	mN = bI + mM
	fZ = mM
	dW = mN
	dX = base.B2i32(mN <= az)
	goto cT
cU:
	if dX != 0 {
		iN = ai
		cT = ay
		iO = az
		goto c0
	}
	mO = dW + (N - cO)
	f0 = O + mO
	iG = mO
	goto cV
cW:
	iH = 0
	yh = m.G1
	if yh == 2 {
		goto h1
	}
	iI = ai
	cR = f0
	cS = 1
	mP = iH
	qa = 0
h2:
	yq = m.G1
	if yq == 2 {
		goto h3
	}
	dZ = iH
h4:
	yx = m.G1
	if yx == 0 {
		goto h5
	}
	b6 = mP
	mR = iH
	jO = qa
h6:
	yz = m.G1
	if yz == 0 {
		goto h7
	}
	f1 = iI
h8:
	yC = m.G1
	mU = 0
	if base.B2i32(yC == mU)|base.B2i32(dZ == mU) != 0 {
		goto h9
	}
ia:
	yE = m.G1
	if yE == 0 {
		goto ib
	}
	d0 = f1
ic:
	yF = m.G1
	if yF == 0 {
		goto id
	}
	d1 = cR
	f2 = cS
ie:
	yI = m.G1
	if base.B2i32(yI == 0)|base.B2i32(dZ == 1) != 0 {
		goto ig
	}
	d2 = f2
ih:
	yL = m.G1
	if yL == 0 {
		goto ii
	}
	iJ = d0
	iK = d1
	iL = d2
ij:
	yM = m.G1
	if base.B2i32(yM == 0)|base.B2i32(dZ == 2) != 0 {
		goto ik
	}
il:
	yO = m.G1
	if yO == 0 {
		goto im
	}
	mW = iJ
	mX = iK
	mY = iL
in:
	yP = m.G1
	if base.B2i32(yP == 0)|base.B2i32(dZ == 3) != 0 {
		goto io
	}
ip:
	yR = m.G1
	if yR == 0 {
		goto iq
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	y1 = m.G1
	if y1 == 1 {
		i = fX
		j = cO
		k = c
		l = ai
		n = cP
		o = fZ
		p = f0
		q = bI
		r = fY
		s = ak
		t = cQ
		u = P
		v = dW
		w = d
		x = N
		y = e
		z = iG
		A = O
		B = Q
		C = dV
		D = aD
		E = aE
		F = dX
		G = f
		H = aF
		I = g
		J = 32
		goto a
	}
	iM = mZ
	goto cX
h1:
	yi = m.G2
	yj = m.G2
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk - 24
	yl = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(yl)))
	ym = *(*int32)(unsafe.Add(a, uint32(dY)))
	yn = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	yo = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	Dc = *(*int64)(unsafe.Add(a, uint32(dY)+16))
	yp = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	iI = ym
	cR = yp
	cS = yn
	mP = yo
	qa = Dc
	goto h2
g:
	yS = m.G2
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	*(*int32)(unsafe.Add(a, uint32(yT))) = f6
	yU = m.G2
	yV = m.G2
	yW = *(*int32)(unsafe.Add(a, uint32(yV)))
	*(*int32)(unsafe.Add(a, uint32(yU))) = yW + 4
	yX = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = f3
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(d3)+12)) = b6
	*(*int64)(unsafe.Add(a, uint32(d3)+16)) = jO
	yY = m.G2
	yZ = m.G2
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = y0 + 24
	mZ = 0
	goto K
h3:
	yr = m.G2
	ys = m.G2
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	*(*int32)(unsafe.Add(a, uint32(yr))) = yt - 4
	yu = m.G2
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	dZ = yw
	goto h4
h5:
	yy = m.G0
	mQ = yy - 16
	m.G0 = mQ
	qb = base.I64_extend_i32_u(cR) * base.I64_extend_i32_u(cS)
	b6 = mQ
	mR = base.B2i32(int64(uint64(qb)>>32) == 0)
	jO = qb
	goto h6
h7:
	if mR != 0 {
		d0 = iI
		goto ic
	}
	mS = *(*int32)(unsafe.Add(a, _consts[31]))
	mT = *(*int32)(unsafe.Add(a, _consts[16]))
	if mT != 0 {
		goto ir
	}
is:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(b6))) = cR
	f1 = mS
	goto h8
ir:
	yA = *(*int32)(unsafe.Add(a, uint32(mT+552)))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA+12))))
	if yB&32 != 0 {
		iJ = mS
		iK = cR
		iL = cS
		goto ij
	}
	goto is
h9:
	m.StepsLeft = b - 1
	Fn1433(m, f1, 16781206, b6)
	a = m.M
	b = m.StepsLeft
	yD = m.G1
	if yD == 1 {
		f3 = f1
		f4 = cR
		f5 = cS
		f6 = 0
		goto g
	}
	goto ia
ib:
	base.Wasm_trap_unreachable()
	for {
	}
id:
	yG = *(*int32)(unsafe.Add(a, _consts[16]))
	yH = *(*int32)(unsafe.Add(a, uint32(yG+552)))
	d1 = yH
	f2 = base.I32_wrap_i64(jO)
	goto ie
ig:
	m.StepsLeft = b - 1
	yJ = Fn1473(m, d1, d0, f2)
	a = m.M
	b = m.StepsLeft
	mV = 1
	yK = m.G1
	if yK == mV {
		f3 = d0
		f4 = d1
		f5 = f2
		f6 = mV
		goto g
	}
	d2 = yJ
	goto ih
ii:
	if d2 == 0 {
		mW = d0
		mX = d1
		mY = d2
		goto in
	}
	m.G0 = b6 + 16
	mZ = d2
	goto K
ik:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	yN = m.G1
	if yN == 1 {
		f3 = iJ
		f4 = iK
		f5 = iL
		f6 = 2
		goto g
	}
	goto il
im:
	base.Wasm_trap_unreachable()
	for {
	}
io:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	yQ = m.G1
	if yQ == 1 {
		f3 = mW
		f4 = mX
		f5 = mY
		f6 = 3
		goto g
	}
	goto ip
iq:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m0 = f0
	goto cZ
c1:
	y4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	f7 = y4
	goto c2
c3:
	m.StepsLeft = b - 1
	y6 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, cP, cT, c)
	a = m.M
	b = m.StepsLeft
	y7 = m.G1
	if y7 == 1 {
		i = fX
		j = cO
		k = c
		l = iN
		n = cP
		o = f7
		p = cT
		q = bI
		r = fY
		s = ak
		t = cQ
		u = P
		v = dW
		w = d
		x = N
		y = e
		z = iO
		A = O
		B = Q
		C = dV
		D = aD
		E = aE
		F = dX
		G = f
		H = aF
		I = g
		J = 33
		goto a
	}
	m1 = y6
	goto c4
c5:
	if dV == 0 {
		goto it
	}
	m7 = cQ
iu:
	if 127 < uint32(cP) {
		goto iv
	}
	iS = 1048576
iw:
	zb = base.B2i32(ak == 1048576)
	if ak == 1048576 {
		goto ix
	}
	m8 = ak
iy:
	m9 = iS
	na = zb
	nb = cT + bI
	nc = m8
	nd = m7
	goto c6
it:
	if bI != 0 {
		goto iz
	}
iA:
	m5 = 0
iB:
	if m5 != 0 {
		goto iC
	}
	m6 = cQ
iD:
	m7 = m6
	goto iu
iz:
	iP = cO
	iQ = cT
	m2 = bI
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	m3 = y9 - za
	if m3 != 0 {
		m5 = m3
		goto iB
	}
	iR = 1
	m4 = m2 - iR
	if m4 != 0 {
		iP = iP + iR
		iQ = iQ + iR
		m2 = m4
		goto iE
	}
	goto iA
iC:
	m6 = 1
	goto iD
iv:
	iS = 2097152
	goto iw
ix:
	m8 = iS
	goto iy
c7:
	ne = base.B2i32(uint32(cU) < uint32(N))
	if uint32(cU) < uint32(N) {
		an = f8
		bg = cU
		ai = f9
		im = ne
		in = ga
		ay = gb
		dM = gc
		at = gd
		ak = ge
		aN = gf
		dN = gg
		az = gh
		au = gi
		aO = gj
		goto cd
	}
	nf = ne
	goto c8
da:
	ni = *(*int32)(unsafe.Add(a, uint32(ap)))
	cV = ni
	gk = base.B2i32(ni&8192 == 0)
	goto db
dc:
	if gk != 0 {
		gq = cV
		gr = gk
		b8 = iU
		goto dp
	}
	zf = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = zf
	gl = base.B2i32(uint32(cV&532676608) < 12582912)
	goto dd
de:
	if gl != 0 {
		np = cV
		nq = gl
		goto dm
	}
	nj = 127
	nk = int32(uint32(cV)>>22) & nj
	gm = nk
	gn = base.B2i32(nk != nj)
	goto df
dg:
	nl = zh
	goto dh
di:
	zi = m.G1
	if base.B2i32(zi == 0)|base.B2i32(h == 34) != 0 {
		goto iF
	}
	nm = gm
iG:
	gp = nm
	goto dj
iF:
	m.StepsLeft = b - 1
	zj = Fn604(m, ap)
	a = m.M
	b = m.StepsLeft
	zk = m.G1
	if zk == 1 {
		i = ap
		j = gm
		k = c
		l = a7
		n = b7
		o = gn
		p = aU
		q = bJ
		r = bK
		s = bL
		t = bM
		u = P
		v = bN
		w = d
		x = N
		y = e
		z = bO
		A = O
		B = Q
		C = bP
		D = bQ
		E = bR
		F = bS
		G = f
		H = bT
		I = g
		J = 34
		goto a
	}
	nm = zj
	goto iG
dk:
	iV = 0
	if gp < iV {
		iW = iV
		goto L
	}
	nn = gp & 16777215
	zm = *(*int32)(unsafe.Add(a, _consts[76]))
	if zm <= nn {
		iW = iV
		goto L
	}
	zn = *(*int32)(unsafe.Add(a, uint32(nn*12)+uint32(_consts[77])))
	iW = zn
L:
	no = iW
	goto dl
dn:
	if b7 == 0 {
		goto n
	}
	nr = *(*int32)(unsafe.Add(a, _consts[16]))
	if nr != 0 {
		goto iH
	}
	m.StepsLeft = b - 1
	Fn6053(m, b7)
	a = m.M
	b = m.StepsLeft
n:
	goto do
iH:
	ns = *(*int32)(unsafe.Add(a, uint32(nr+552)))
	m.StepsLeft = b - 1
	d4 = Fn6057(m, b7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, b7)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		goto n
	}
	nt = ns + 4
	iX = *(*int32)(unsafe.Add(a, uint32(nt)))
	if uint32(iX) < uint32(d4) {
		goto iI
	}
	nu = d4
iJ:
	*(*int32)(unsafe.Add(a, uint32(nt))) = iX - nu
	nv = ns + 632
	iY = *(*int32)(unsafe.Add(a, uint32(nv)))
	if uint32(iY) < uint32(d4) {
		goto iK
	}
	nw = d4
iL:
	*(*int32)(unsafe.Add(a, uint32(nv))) = iY - nw
	goto n
iI:
	nu = iX
	goto iJ
iK:
	nw = iY
	goto iL
dq:
	zq = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(zq)
	if O < 2 {
		goto M
	}
	if O == 0 {
		goto M
	}
	base.MemoryFill(m, aU, int32(0), O)
M:
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = aU - a7
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = a7
	if ap == 0 {
		bb = ap
		bm = gq
		bn = a7
		bo = gr
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	if ap&3 != 0 {
		bb = ap
		bm = gq
		bn = a7
		bo = gr
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ap)))
	gt = base.B2i32(gs&31 == 27)
	if gs&31 == 27 {
		bb = ap
		bm = gs
		bn = a7
		bo = gt
		bp = b8
		bq = aU
		br = bJ
		bs = bK
		bt = bL
		bu = bM
		bv = bN
		bc = bO
		bw = bP
		bx = bQ
		by = bR
		bz = bS
		bA = bT
		bB = g
		goto b
	}
	iZ = gs | 8192
	*(*int32)(unsafe.Add(a, uint32(ap))) = iZ
	if gt == 0 {
		jF = ap
		jG = iZ
		pe = a7
		pf = gt
		pg = b8
		ph = aU
		pi = bJ
		pj = bK
		pk = bL
		pl = bM
		pm = bN
		pn = bO
		po = bP
		pp = bQ
		pq = bR
		pr = bS
		ps = bT
		pt = g
		goto eH
	}
	bb = ap
	bm = iZ
	bn = a7
	bo = gt
	bp = b8
	bq = aU
	br = bJ
	bs = bK
	bt = bL
	bu = bM
	bv = bN
	bc = bO
	bw = bP
	bx = bQ
	by = bR
	bz = bS
	bA = bT
	bB = g
	goto b
ds:
	zs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if zs != 1 {
		goto iM
	}
iN:
	if uint32(N) <= uint32(bh) {
		goto iO
	}
	nx = 0
	if bi != 1 {
		goto iP
	}
	gA = bh
	nL = d7
	nM = b9
	nN = cW
	i7 = ca
	nO = nx
	nP = N
iQ:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gC = *(*int32)(unsafe.Add(a, uint32(K - -64 + gB<<2)))
	if gC != -1 {
		goto iR
	}
	nS = nO
	nT = gB
iS:
	if 127 < uint32(nT) {
		goto iT
	}
	nU = 1048576
iU:
	if i7 == 1048576 {
		goto iV
	}
	nV = i7
iW:
	bC = Z
	em = gA
	en = d5
	eo = gB
	ep = gC
	eq = nL
	er = nM
	es = nN
	cw = nV
	c5 = nS
	et = cb
	eu = nP
	ev = bi
	ew = cc
	ex = cd
	ey = ce
	ez = cf
	eA = cg
	eB = g
	goto u
N:
	nW = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(bi), float64(1.2)))
	gD = O + nW
	gE = 0
	gF = nW
	goto dt
iM:
	if b9 == 0 {
		goto N
	}
	if P != 0 {
		goto N
	}
	goto iN
iO:
	c6 = Z
	c7 = bh
	cx = 2
	c8 = d5
	c9 = aq
	da = d6
	db = d7
	dc = b9
	dd = cW
	de = ca
	df = i0
	dg = P
	dh = cb
	di = d
	dj = N
	dk = e
	dl = bi
	dm = O
	dn = Q
	do = cc
	dp = cd
	dq = ce
	dr = cf
	ds = f
	dt = cg
	du = g
	goto d
iP:
	i1 = bi & 1
	cX = bh
	ny = cW
	i2 = ca
	nz = nx
	nA = bi & -2
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	i4 = *(*int32)(unsafe.Add(a, uint32(K - -64 + i3<<2)))
	if i4 != -1 {
		goto iY
	}
	nD = nz
	nE = i3
iZ:
	if 127 < uint32(nE) {
		goto i0
	}
	nF = 1048576
i1:
	if i2 == 1048576 {
		goto i2
	}
	gu = i2
i3:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cX+1))))
	d8 = *(*int32)(unsafe.Add(a, uint32(K - -64 + gv<<2)))
	if d8 != -1 {
		goto i4
	}
	gw = ny
	gx = nD
	nI = gv
i5:
	if 127 < uint32(nI) {
		goto i6
	}
	nJ = 1048576
i7:
	if gu == 1048576 {
		goto i8
	}
	gy = gu
i9:
	nK = 2
	i6 = cX + nK
	gz = nA - nK
	if gz != 0 {
		cX = i6
		ny = gw
		i2 = gy
		nz = gx
		nA = gz
		goto iX
	}
	if i1 == 0 {
		bC = Z
		em = i6
		en = d5
		eo = gv
		ep = gu
		eq = d8
		er = i1
		es = gw
		cw = gy
		c5 = gx
		et = cb
		eu = gz
		ev = bi
		ew = cc
		ex = cd
		ey = ce
		ez = cf
		eA = cg
		eB = g
		goto u
	}
	gA = i6
	nL = d8
	nM = i1
	nN = gw
	i7 = gy
	nO = gx
	nP = gz
	goto iQ
iY:
	if e != 0 {
		goto ja
	}
	nB = Q
jb:
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(nB)
	if e != 0 {
		goto jc
	}
	nC = i3
jd:
	nD = 1
	nE = nC
	goto iZ
ja:
	nB = i4
	goto jb
jc:
	nC = i4
	goto jd
i0:
	nF = 2097152
	goto i1
i2:
	gu = nF
	goto i3
i4:
	nG = 1
	if e != 0 {
		goto je
	}
	i5 = Q
jf:
	*(*uint8)(unsafe.Add(a, uint32(cX+nG))) = uint8(i5)
	if e != 0 {
		goto jg
	}
	nH = gv
jh:
	gw = i5
	gx = nG
	nI = nH
	goto i5
je:
	i5 = d8
	goto jf
jg:
	nH = d8
	goto jh
i6:
	nJ = 2097152
	goto i7
i8:
	gy = nJ
	goto i9
iR:
	if e != 0 {
		goto ji
	}
	nQ = Q
jj:
	*(*uint8)(unsafe.Add(a, uint32(gA))) = uint8(nQ)
	if e != 0 {
		goto jk
	}
	nR = gB
jl:
	nS = 1
	nT = nR
	goto iS
ji:
	nQ = gC
	goto jj
jk:
	nR = gC
	goto jl
iT:
	nU = 2097152
	goto iU
iV:
	nV = nU
	goto iW
du:
	nX = 1
	m.StepsLeft = b - 1
	zu = Fn1544(m, gD, nX)
	a = m.M
	b = m.StepsLeft
	zv = m.G1
	if zv == nX {
		i = Z
		j = bh
		k = c
		l = gD
		n = aq
		o = d6
		p = d7
		q = b9
		r = cW
		s = ca
		t = gE
		u = P
		v = cb
		w = d
		x = N
		y = e
		z = gF
		A = O
		B = Q
		C = cc
		D = cd
		E = ce
		F = cf
		G = f
		H = cg
		I = g
		J = 35
		goto a
	}
	d9 = zu
	goto dv
dw:
	gG = gD
	goto dx
dy:
	if gG != 0 {
		nY = d9
		nZ = 0
		ar = base.B2i32(c == d)
		aH = c + 28
		aI = d + 20
		goto dz
	}
	oV = bh
	oW = gG
	cj = d6
	ba = d9
	ck = b9
	bl = d9
	cl = ca
	cm = gE
	cn = cb
	co = gF
	cp = cc
	cq = cd
	cr = ce
	cs = cf
	ct = cg
	cu = g
	goto eo
dB:
	m.StepsLeft = b - 1
	zz = Fn637(m, al, N, d)
	a = m.M
	b = m.StepsLeft
	zA = m.G1
	if zA == 1 {
		i = Z
		j = al
		k = c
		l = gH
		n = aq
		o = ea
		p = aR
		q = eb
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = i8
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 36
		goto a
	}
	aw = zz
	goto dC
dD:
	if aw <= 0 {
		pF = Z
		pG = al
		pH = c
		pI = gH
		pJ = aq
		pK = ea
		pL = aR
		pM = eb
		dv = aA
		pN = av
		pO = aS
		pP = P
		pQ = cY
		jK = d
		pR = N
		pS = e
		pT = aT
		pU = O
		pV = Q
		pW = aw
		pX = ar
		pY = aV
		pZ = aH
		p0 = f
		p1 = aI
		p2 = a8
		goto eT
	}
	zC = *(*int32)(unsafe.Add(a, uint32(aI)))
	gI = zC
	goto dE
dF:
	m.StepsLeft = b - 1
	zE = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, al, N, d)
	a = m.M
	b = m.StepsLeft
	zF = m.G1
	if zF == 1 {
		i = Z
		j = al
		k = c
		l = gI
		n = aq
		o = ea
		p = aR
		q = eb
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 37
		goto a
	}
	as = zE
	goto dG
dH:
	gJ = base.B2i32(c == d)
	gK = aw
	goto dI
dJ:
	n0 = zH
	goto dK
dL:
	zI = m.G1
	if base.B2i32(zI == 0)|base.B2i32(h == 38) != 0 {
		goto jm
	}
	n1 = gK
jn:
	bj = n1
	goto dM
jm:
	m.StepsLeft = b - 1
	zJ = Fn640(m, as, c)
	a = m.M
	b = m.StepsLeft
	zK = m.G1
	if zK == 1 {
		i = Z
		j = al
		k = c
		l = gJ
		n = aq
		o = as
		p = aR
		q = gK
		r = aA
		s = av
		t = aS
		u = P
		v = cY
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 38
		goto a
	}
	n1 = zJ
	goto jn
dN:
	i9 = gJ
	goto dO
dP:
	if i9 == 0 {
		goto jo
	}
	n3 = base.B2i32(P == 0)
	if P == 0 {
		ec = n3
		aW = aq
		goto f
	}
	gL = base.B2i32(1073741823 < uint32(as))
	gM = n3
	goto dQ
jo:
	n2 = as << 2
	zN = *(*int32)(unsafe.Add(a, uint32(n2+(K - -64))))
	ec = n2
	aW = zN
	goto f
dR:
	zP = m.G1
	if base.B2i32(zP == 0)|base.B2i32(h == 39) != 0 {
		goto jp
	}
	od = gL
jq:
	gP = od
	goto dS
jp:
	ja = 0
	zQ = m.G1
	if zQ == 2 {
		goto jr
	}
	gN = as
	n4 = ja
	n5 = ja
js:
	zY = m.G1
	if zY == 2 {
		goto jt
	}
	jc = ja
ju:
	z5 = m.G1
	if z5 == 0 {
		goto jv
	}
	gO = n4
	jd = n5
jw:
	z8 = m.G1
	n6 = 0
	if base.B2i32(z8 == n6)|base.B2i32(jc == n6) != 0 {
		goto jx
	}
	a9 = gO
jy:
	Ab = m.G1
	if Ab == 0 {
		goto jz
	}
jA:
	Ad = m.G1
	if base.B2i32(Ad == 0)|base.B2i32(jc == 1) != 0 {
		goto jB
	}
jC:
	Af = m.G1
	if Af == 0 {
		goto jD
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Aq = m.G1
	if Aq == 1 {
		i = Z
		j = al
		k = c
		l = gL
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = gM
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 39
		goto a
	}
	od = oc
	goto jq
jr:
	zR = m.G2
	zS = m.G2
	zT = *(*int32)(unsafe.Add(a, uint32(zS)))
	*(*int32)(unsafe.Add(a, uint32(zR))) = zT - 12
	zU = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(zU)))
	zV = *(*int32)(unsafe.Add(a, uint32(jb)))
	zW = *(*int32)(unsafe.Add(a, uint32(jb)+8))
	zX = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	gN = zV
	n4 = zX
	n5 = zW
	goto js
P:
	Ah = m.G2
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = ob
	Aj = m.G2
	Ak = m.G2
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)))
	*(*int32)(unsafe.Add(a, uint32(Aj))) = Al + 4
	Am = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(Am)))
	*(*int32)(unsafe.Add(a, uint32(je))) = gN
	*(*int32)(unsafe.Add(a, uint32(je)+4)) = oa
	*(*int32)(unsafe.Add(a, uint32(je)+8)) = jd
	An = m.G2
	Ao = m.G2
	Ap = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(An))) = Ap + 12
	oc = 0
	goto O
jt:
	zZ = m.G2
	z0 = m.G2
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	*(*int32)(unsafe.Add(a, uint32(zZ))) = z1 - 4
	z2 = m.G2
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)))
	jc = z4
	goto ju
jv:
	z6 = *(*int32)(unsafe.Add(a, _consts[81]))
	z7 = *(*int32)(unsafe.Add(a, _consts[9]))
	gO = z7
	jd = z6
	goto jw
jx:
	m.StepsLeft = b - 1
	z9 = Fn1440(m, gO, jd, 10, 20)
	a = m.M
	b = m.StepsLeft
	Aa = m.G1
	if Aa == 1 {
		oa = gO
		ob = 0
		goto P
	}
	a9 = z9
	goto jy
jz:
	Ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ac&-253953 | 57344
	goto jA
jB:
	m.StepsLeft = b - 1
	Fn4765(m, a9)
	a = m.M
	b = m.StepsLeft
	n7 = 1
	Ae = m.G1
	if Ae == n7 {
		oa = a9
		ob = n7
		goto P
	}
	goto jC
jD:
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if n8&16384 != 0 {
		goto jE
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	*(*int32)(unsafe.Add(a, uint32(Ag))) = gN
	n9 = 1
jF:
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = n9
	oc = a9
	goto O
jE:
	*(*int32)(unsafe.Add(a, uint32(a9))) = n8&-229377 | 32768
	n9 = gN
	goto jF
dT:
	As = m.G1
	if As == 2 {
		goto jG
	}
	gQ = P
	jf = gP
jH:
	Az = m.G1
	AA = m.G1
	if AA == 2 {
		goto jI
	}
	og = 0
jJ:
	if base.B2i32(Az == 0)|base.B2i32(og == 0) != 0 {
		goto jK
	}
	oh = gQ
jL:
	AJ = m.G1
	if AJ == 0 {
		goto jM
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	AT = m.G1
	if AT == 1 {
		i = Z
		j = al
		k = c
		l = gP
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = gM
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 40
		goto a
	}
	bU = oj
	goto dU
jG:
	At = m.G2
	Au = m.G2
	Av = *(*int32)(unsafe.Add(a, uint32(Au)))
	*(*int32)(unsafe.Add(a, uint32(At))) = Av - 8
	Aw = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(Aw)))
	Ax = *(*int32)(unsafe.Add(a, uint32(of)))
	Ay = *(*int32)(unsafe.Add(a, uint32(of)+4))
	gQ = Ax
	jf = Ay
	goto jH
jN:
	AK = m.G2
	AL = *(*int32)(unsafe.Add(a, uint32(AK)))
	*(*int32)(unsafe.Add(a, uint32(AL))) = 0
	AM = m.G2
	AN = m.G2
	AO = *(*int32)(unsafe.Add(a, uint32(AN)))
	*(*int32)(unsafe.Add(a, uint32(AM))) = AO + 4
	AP = m.G2
	oi = *(*int32)(unsafe.Add(a, uint32(AP)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = gQ
	*(*int32)(unsafe.Add(a, uint32(oi)+4)) = jf
	AQ = m.G2
	AR = m.G2
	AS = *(*int32)(unsafe.Add(a, uint32(AR)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = AS + 8
	oj = 0
	goto Q
jI:
	AB = m.G2
	AC = m.G2
	AD = *(*int32)(unsafe.Add(a, uint32(AC)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = AD - 4
	AE = m.G2
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	AG = *(*int32)(unsafe.Add(a, uint32(AF)))
	og = AG
	goto jJ
jK:
	m.StepsLeft = b - 1
	AH = Fn1648(m, gQ, jf, 2)
	a = m.M
	b = m.StepsLeft
	AI = m.G1
	if AI == 1 {
		goto jN
	}
	oh = AH
	goto jL
jM:
	oj = oh
	goto Q
dV:
	if bU == 2 {
		goto jO
	}
	if e == 0 {
		gR = bU
		bV = as
		aX = bj
		bk = aS
		gS = aV
		bW = ar
		goto k
	}
	ok = 1
	ol = 0
	jg = base.B2i32(bU&ok == ol)
	if jg == ol {
		ec = jg
		aW = bU >> (uint(ok) % 32)
		goto f
	}
	jh = jg
	goto dW
jO:
	AV = base.B2i32(e == 0)
	if e == 0 {
		ec = AV
		aW = Q
		goto f
	}
	gR = Q
	bV = as
	aX = bj
	bk = aS
	gS = aV
	bW = ar
	goto k
dX:
	m.StepsLeft = b - 1
	AX = Fn2657(m, bU)
	a = m.M
	b = m.StepsLeft
	AY = m.G1
	if AY == 1 {
		i = Z
		j = al
		k = c
		l = bU
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = aS
		u = P
		v = jh
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = aV
		F = aH
		G = f
		H = aI
		I = a8
		J = 41
		goto a
	}
	om = AX
	goto dY
dZ:
	on = base.B2i32(aW == -1)
	if aW == -1 {
		gR = aW
		bV = as
		aX = bj
		bk = aS
		gS = on
		bW = ar
		goto k
	}
	ji = 1
	jj = ar
	jk = on
	goto d0
d1:
	m.StepsLeft = b - 1
	A1 = Fn640(m, aW, c)
	a = m.M
	b = m.StepsLeft
	A2 = m.G1
	if A2 == 1 {
		i = Z
		j = al
		k = c
		l = aW
		n = aq
		o = as
		p = aR
		q = bj
		r = aA
		s = av
		t = ji
		u = P
		v = jj
		w = d
		x = N
		y = e
		z = aT
		A = O
		B = Q
		C = aw
		D = ar
		E = jk
		F = aH
		G = f
		H = aI
		I = a8
		J = 42
		goto a
	}
	oo = A1
	goto d2
d3:
	op = as
	oq = jj
	goto d4
d5:
	or = aR - aA
	os = aX + or
	gT = or
	cZ = os
	c0 = base.B2i32(os <= aT)
	goto d6
d7:
	if c0 != 0 {
		ci = aR
		g1 = aA
		g2 = aT
		goto ed
	}
	ot = cZ + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(N-al), float64(1.2)))
	gU = O + ot
	jl = ot
	goto d8
d9:
	jm = 0
	A7 = m.G1
	if A7 == 2 {
		goto jP
	}
	jn = aA
	c1 = gU
	c2 = 1
	ou = jm
	qc = 0
jQ:
	Bg = m.G1
	if Bg == 2 {
		goto jR
	}
	ee = jm
jS:
	Bn = m.G1
	if Bn == 0 {
		goto jT
	}
	ch = ou
	ow = jm
	jP = qc
jU:
	Bp = m.G1
	if Bp == 0 {
		goto jV
	}
	gV = jn
jW:
	Bs = m.G1
	oz = 0
	if base.B2i32(Bs == oz)|base.B2i32(ee == oz) != 0 {
		goto jX
	}
jY:
	Bu = m.G1
	if Bu == 0 {
		goto jZ
	}
	ef = gV
j0:
	Bv = m.G1
	if Bv == 0 {
		goto j1
	}
	eg = c1
	gW = c2
j2:
	By = m.G1
	if base.B2i32(By == 0)|base.B2i32(ee == 1) != 0 {
		goto j3
	}
	eh = gW
j4:
	BB = m.G1
	if BB == 0 {
		goto j5
	}
	jo = ef
	jp = eg
	jq = eh
j6:
	BC = m.G1
	if base.B2i32(BC == 0)|base.B2i32(ee == 2) != 0 {
		goto j7
	}
j8:
	BE = m.G1
	if BE == 0 {
		goto j9
	}
	oB = jo
	oC = jp
	oD = jq
ka:
	BF = m.G1
	if base.B2i32(BF == 0)|base.B2i32(ee == 3) != 0 {
		goto kb
	}
kc:
	BH = m.G1
	if BH == 0 {
		goto kd
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	BR = m.G1
	if BR == 1 {
		i = Z
		j = al
		k = c
		l = gT
		n = aq
		o = bV
		p = gU
		q = aX
		r = aA
		s = av
		t = bk
		u = P
		v = bW
		w = d
		x = N
		y = e
		z = jl
		A = O
		B = Q
		C = aw
		D = ar
		E = cZ
		F = aH
		G = f
		H = aI
		I = c0
		J = 43
		goto a
	}
	jr = oE
	goto ea
jP:
	A8 = m.G2
	A9 = m.G2
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Ba - 24
	Bb = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(Bb)))
	Bc = *(*int32)(unsafe.Add(a, uint32(ed)))
	Bd = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	Be = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	Dd = *(*int64)(unsafe.Add(a, uint32(ed)+16))
	Bf = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	jn = Bc
	c1 = Bf
	c2 = Bd
	ou = Be
	qc = Dd
	goto jQ
h:
	BI = m.G2
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	*(*int32)(unsafe.Add(a, uint32(BJ))) = g0
	BK = m.G2
	BL = m.G2
	BM = *(*int32)(unsafe.Add(a, uint32(BL)))
	*(*int32)(unsafe.Add(a, uint32(BK))) = BM + 4
	BN = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(BN)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = gX
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(ei)+8)) = gZ
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = ch
	*(*int64)(unsafe.Add(a, uint32(ei)+16)) = jP
	BO = m.G2
	BP = m.G2
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)))
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ + 24
	oE = 0
	goto R
jR:
	Bh = m.G2
	Bi = m.G2
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bh))) = Bj - 4
	Bk = m.G2
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	ee = Bm
	goto jS
jT:
	Bo = m.G0
	ov = Bo - 16
	m.G0 = ov
	qd = base.I64_extend_i32_u(c1) * base.I64_extend_i32_u(c2)
	ch = ov
	ow = base.B2i32(int64(uint64(qd)>>32) == 0)
	jP = qd
	goto jU
jV:
	if ow != 0 {
		ef = jn
		goto j0
	}
	ox = *(*int32)(unsafe.Add(a, _consts[31]))
	oy = *(*int32)(unsafe.Add(a, _consts[16]))
	if oy != 0 {
		goto ke
	}
kf:
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(ch))) = c1
	gV = ox
	goto jW
ke:
	Bq = *(*int32)(unsafe.Add(a, uint32(oy+552)))
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(Bq+12))))
	if Br&32 != 0 {
		jo = ox
		jp = c1
		jq = c2
		goto j6
	}
	goto kf
jX:
	m.StepsLeft = b - 1
	Fn1433(m, gV, 16781206, ch)
	a = m.M
	b = m.StepsLeft
	Bt = m.G1
	if Bt == 1 {
		gX = gV
		gY = c1
		gZ = c2
		g0 = 0
		goto h
	}
	goto jY
jZ:
	base.Wasm_trap_unreachable()
	for {
	}
j1:
	Bw = *(*int32)(unsafe.Add(a, _consts[16]))
	Bx = *(*int32)(unsafe.Add(a, uint32(Bw+552)))
	eg = Bx
	gW = base.I32_wrap_i64(jP)
	goto j2
j3:
	m.StepsLeft = b - 1
	Bz = Fn1473(m, eg, ef, gW)
	a = m.M
	b = m.StepsLeft
	oA = 1
	BA = m.G1
	if BA == oA {
		gX = ef
		gY = eg
		gZ = gW
		g0 = oA
		goto h
	}
	eh = Bz
	goto j4
j5:
	if eh == 0 {
		oB = ef
		oC = eg
		oD = eh
		goto ka
	}
	m.G0 = ch + 16
	oE = eh
	goto R
j7:
	m.StepsLeft = b - 1
	Fn1434(m)
	a = m.M
	b = m.StepsLeft
	BD = m.G1
	if BD == 1 {
		gX = jo
		gY = jp
		gZ = jq
		g0 = 2
		goto h
	}
	goto j8
j9:
	base.Wasm_trap_unreachable()
	for {
	}
kb:
	m.StepsLeft = b - 1
	Fn1431(m)
	a = m.M
	b = m.StepsLeft
	BG = m.G1
	if BG == 1 {
		gX = oB
		gY = oC
		gZ = oD
		g0 = 3
		goto h
	}
	goto kc
kd:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	oF = gU
	goto ec
ee:
	g3 = gT
	goto ef
eg:
	if g3 != 0 {
		jx = g3
		g5 = bk
		goto t
	}
	BV = *(*int32)(unsafe.Add(a, uint32(aH)))
	g4 = BV
	goto eh
ei:
	m.StepsLeft = b - 1
	BX = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, bV, ci, c)
	a = m.M
	b = m.StepsLeft
	BY = m.G1
	if BY == 1 {
		i = Z
		j = al
		k = c
		l = g4
		n = aq
		o = bV
		p = ci
		q = aX
		r = g1
		s = av
		t = bk
		u = P
		v = bW
		w = d
		x = N
		y = e
		z = g2
		A = O
		B = Q
		C = aw
		D = ar
		E = cZ
		F = aH
		G = f
		H = aI
		I = c0
		J = 44
		goto a
	}
	js = BX
	goto ej
ek:
	if bW != 0 {
		jx = js
		g5 = bk
		goto t
	}
	if aX != 0 {
		goto kg
	}
kh:
	jw = 0
ki:
	if jw != 0 {
		goto kj
	}
	oJ = bk
kk:
	oK = jw
	oL = oJ
	goto el
kg:
	jt = al
	ju = ci
	oG = aX
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	B1 = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	oH = B0 - B1
	if oH != 0 {
		jw = oH
		goto ki
	}
	jv = 1
	oI = oG - jv
	if oI != 0 {
		jt = jt + jv
		ju = ju + jv
		oG = oI
		goto kl
	}
	goto kh
kj:
	oJ = 1
	goto kk
em:
	if 127 < uint32(bV) {
		goto km
	}
	oM = 1048576
kn:
	oN = base.B2i32(av == 1048576)
	if av == 1048576 {
		goto ko
	}
	jy = av
kp:
	oO = ci + aX
	g6 = al + aw
	oP = base.B2i32(uint32(g6) < uint32(N))
	if uint32(g6) < uint32(N) {
		al = g6
		gH = oP
		ea = oN
		aR = oO
		eb = aX
		aA = g1
		av = jy
		aS = g5
		cY = bW
		aT = g2
		i8 = aw
		aV = cZ
		a8 = c0
		goto dA
	}
	oQ = g6
	oR = oP
	oS = oN
	oT = oO
	oU = jy
	goto en
km:
	oM = 2097152
	goto kn
ko:
	jy = oM
	goto kp
ep:
	oX = *(*int32)(unsafe.Add(a, uint32(Z)))
	c3 = oX
	g7 = base.B2i32(oX&8192 == 0)
	goto eq
er:
	if g7 != 0 {
		ha = c3
		c4 = g7
		hb = aq
		goto eE
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ej = base.B2i32(uint32(c3&532676608) < 12582912)
	cv = B5
	goto es
et:
	g8 = c3
	o0 = ej
	goto ev
ew:
	o1 = B6
	goto ex
ey:
	B8 = m.G1
	if base.B2i32(B8 == 0)|base.B2i32(h == 45) != 0 {
		goto kq
	}
	o2 = g8
kr:
	g9 = o2
	goto ez
kq:
	m.StepsLeft = b - 1
	B9 = Fn604(m, Z)
	a = m.M
	b = m.StepsLeft
	Ca = m.G1
	if Ca == 1 {
		i = Z
		j = g8
		k = c
		l = ej
		n = cv
		o = cj
		p = ba
		q = ck
		r = bl
		s = cl
		t = cm
		u = P
		v = cn
		w = d
		x = N
		y = e
		z = co
		A = O
		B = Q
		C = cp
		D = cq
		E = cr
		F = cs
		G = f
		H = ct
		I = cu
		J = 45
		goto a
	}
	o2 = B9
	goto kr
eA:
	jz = 0
	if g9 < jz {
		jA = jz
		goto S
	}
	o3 = g9 & 16777215
	Cc = *(*int32)(unsafe.Add(a, _consts[76]))
	if Cc <= o3 {
		jA = jz
		goto S
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(o3*12)+uint32(_consts[77])))
	jA = Cd
S:
	o4 = jA
	goto eB
eC:
	if cv == 0 {
		goto o
	}
	o6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if o6 != 0 {
		goto ks
	}
	m.StepsLeft = b - 1
	Fn6053(m, cv)
	a = m.M
	b = m.StepsLeft
o:
	goto eD
ks:
	o7 = *(*int32)(unsafe.Add(a, uint32(o6+552)))
	m.StepsLeft = b - 1
	ek = Fn6057(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, cv)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto o
	}
	o8 = o7 + 4
	jB = *(*int32)(unsafe.Add(a, uint32(o8)))
	if uint32(jB) < uint32(ek) {
		goto kt
	}
	o9 = ek
ku:
	*(*int32)(unsafe.Add(a, uint32(o8))) = jB - o9
	pa = o7 + 632
	jC = *(*int32)(unsafe.Add(a, uint32(pa)))
	if uint32(jC) < uint32(ek) {
		goto kv
	}
	pb = ek
kw:
	*(*int32)(unsafe.Add(a, uint32(pa))) = jC - pb
	goto o
kt:
	o9 = jB
	goto ku
kv:
	pb = jC
	goto kw
eF:
	Cg = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(Cg)
	if O < 2 {
		goto T
	}
	if O == 0 {
		goto T
	}
	base.MemoryFill(m, ba, int32(0), O)
T:
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = ba - bl
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = bl
	if Z == 0 {
		bb = Z
		bm = ha
		bn = c4
		bo = hb
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	if Z&3 != 0 {
		bb = Z
		bm = ha
		bn = c4
		bo = hb
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(Z)))
	jD = base.B2i32(el&31 == 27)
	if el&31 == 27 {
		bb = Z
		bm = el
		bn = c4
		bo = jD
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	jE = el | 8192
	*(*int32)(unsafe.Add(a, uint32(Z))) = jE
	if el&31 == 27 {
		bb = Z
		bm = jE
		bn = c4
		bo = jD
		bp = cj
		bq = ba
		br = ck
		bs = bl
		bt = cl
		bu = cm
		bv = cn
		bc = co
		bw = cp
		bx = cq
		by = cr
		bz = cs
		bA = ct
		bB = cu
		goto b
	}
	pc = jE
	pd = jD
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG & -397313
	goto eJ
eK:
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = bc
	goto eL
eM:
	if c5 == 0 {
		goto kx
	}
	if cw != 3145728 {
		goto ky
	}
kz:
	goto eN
kx:
	c6 = bC
	c7 = em
	cx = 2
	c8 = en
	c9 = eo
	da = ep
	db = eq
	dc = er
	dd = es
	de = cw
	df = c5
	dg = P
	dh = et
	di = d
	dj = eu
	dk = e
	dl = ev
	dm = O
	dn = Q
	do = ew
	dp = ex
	dq = ey
	dr = ez
	ds = f
	dt = eA
	du = eB
	goto d
ky:
	Ck = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw | Ck&-3145729
	goto kz
eO:
	Cm = m.G1
	if Cm == 2 {
		goto kA
	}
	eC = bC
	eD = c
kB:
	Ct = m.G1
	if Ct == 2 {
		goto kC
	}
	jH = 0
kD:
	CA = m.G1
	if eD != 0 {
		goto kE
	}
	pv = 1
kF:
	if pv != 0 {
		goto kG
	}
	jI = eC
kH:
	CF = m.G1
	if CF == 0 {
		goto kI
	}
	jJ = eD
kJ:
	CH = m.G1
	if base.B2i32(CH == 0)|base.B2i32(jH == 1) != 0 {
		goto kK
	}
kL:
	CK = m.G1
	if CK == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	CU = m.G1
	if CU == 1 {
		i = bC
		j = em
		k = c
		l = en
		n = eo
		o = ep
		p = eq
		q = er
		r = es
		s = cw
		t = c5
		u = P
		v = et
		w = d
		x = eu
		y = e
		z = ev
		A = O
		B = Q
		C = ew
		D = ex
		E = ey
		F = ez
		G = f
		H = eA
		I = eB
		J = 46
		goto a
	}
	goto eP
kA:
	Cn = m.G2
	Co = m.G2
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	*(*int32)(unsafe.Add(a, uint32(Cn))) = Cp - 8
	Cq = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cr = *(*int32)(unsafe.Add(a, uint32(pu)))
	Cs = *(*int32)(unsafe.Add(a, uint32(pu)+4))
	eC = Cr
	eD = Cs
	goto kB
U:
	CL = m.G2
	CM = *(*int32)(unsafe.Add(a, uint32(CL)))
	*(*int32)(unsafe.Add(a, uint32(CM))) = pC
	CN = m.G2
	CO = m.G2
	CP = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CN))) = CP + 4
	CQ = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(CQ)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pA
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = pB
	CR = m.G2
	CS = m.G2
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	*(*int32)(unsafe.Add(a, uint32(CR))) = CT + 8
	goto p
kC:
	Cu = m.G2
	Cv = m.G2
	Cw = *(*int32)(unsafe.Add(a, uint32(Cv)))
	*(*int32)(unsafe.Add(a, uint32(Cu))) = Cw - 4
	Cx = m.G2
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)))
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	jH = Cz
	goto kD
kE:
	pv = CA
	goto kF
kG:
	CB = m.G1
	pw = 0
	if base.B2i32(CB == pw)|base.B2i32(jH == pw) != 0 {
		goto kM
	}
	py = eC
kN:
	CE = m.G1
	if CE == 0 {
		goto p
	}
	jI = py
	goto kH
kM:
	px = 0
	m.StepsLeft = b - 1
	CC = Fn626(m, eC, px)
	a = m.M
	b = m.StepsLeft
	CD = m.G1
	if CD == 1 {
		pA = eC
		pB = eD
		pC = px
		goto U
	}
	py = CC
	goto kN
kI:
	CG = *(*int32)(unsafe.Add(a, uint32(eD+68)))
	jJ = CG & 16777215
	goto kJ
kK:
	m.StepsLeft = b - 1
	CI = Fn626(m, jI, jJ)
	a = m.M
	b = m.StepsLeft
	pz = 1
	CJ = m.G1
	if CJ == pz {
		pA = jI
		pB = jJ
		pC = pz
		goto U
	}
	goto kL
eQ:
	pE = c
	goto eR
eS:
	m.G0 = K + 1104
	m.StepsLeft = b
	return cx
eU:
	if dv == 0 {
		goto q
	}
	p3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if p3 != 0 {
		goto kO
	}
	m.StepsLeft = b - 1
	Fn6053(m, dv)
	a = m.M
	b = m.StepsLeft
q:
	CY = *(*int32)(unsafe.Add(a, uint32(jK+4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = CY
	CZ = *(*int32)(unsafe.Add(a, _consts[31]))
	jN = CZ
	goto eV
kO:
	p4 = *(*int32)(unsafe.Add(a, uint32(p3+552)))
	m.StepsLeft = b - 1
	eE = Fn6057(m, dv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6053(m, dv)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto q
	}
	p5 = p4 + 4
	jL = *(*int32)(unsafe.Add(a, uint32(p5)))
	if uint32(jL) < uint32(eE) {
		goto kP
	}
	p6 = eE
kQ:
	*(*int32)(unsafe.Add(a, uint32(p5))) = jL - p6
	p7 = p4 + 632
	jM = *(*int32)(unsafe.Add(a, uint32(p7)))
	if uint32(jM) < uint32(eE) {
		goto kR
	}
	p8 = eE
kS:
	*(*int32)(unsafe.Add(a, uint32(p7))) = jM - p8
	goto q
kP:
	p6 = jL
	goto kQ
kR:
	p8 = jM
	goto kS
eW:
	m.StepsLeft = b - 1
	Fn1016(m, jN, 16801387, K)
	a = m.M
	b = m.StepsLeft
	C1 = m.G1
	if C1 == 1 {
		i = jN
		j = pG
		k = pH
		l = pI
		n = pJ
		o = pK
		p = pL
		q = pM
		r = dv
		s = pN
		t = pO
		u = pP
		v = pQ
		w = jK
		x = pR
		y = pS
		z = pT
		A = pU
		B = pV
		C = pW
		D = pX
		E = pY
		F = pZ
		G = p0
		H = p1
		I = p2
		J = 47
		goto a
	}
	goto eX
eY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4756(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d0, hP, e, hQ, aG, d1, aH, hR, ap, hS, hT, hU, bv, hV, g, cg int32
	var hW, hX, aI, d2, ch, O, d, aJ, d3, aK, hY, ci, cj, aL, q, bw int32
	var bx, d4, ck, aM, P, d5, d6, aN, d7, cl, d8, cm, d9, cn, z, by int32
	var aq, bz, c, ea, eb, co, cp, cq, cr, cs, ct, ec, ed, cu, ee, ef int32
	var eg, cv, cw, cx, cy, eh, aO, ei, ej, G, Q, ek, bA, el, hZ, em int32
	var en, bB, cz, eo, h0, ep, eq, bC, h1, cA, er, cB, h2, bD, cC, aP int32
	var cD, cE, es, h3, et, eu, cF, cG, h4, aQ, h5, H, ev, h6, h7, ew int32
	var ex, h8, aR, h9, ar, ey, ia, cH, bE, ez, eA, ib, eB, cI, ic, cJ int32
	var bF, eC, cK, id, eD, eE, eF, aS, eG, aT, as, eH, at, eI, ie, ig int32
	var eJ, ih, au, av, D, R, bG, bH, cL, cM, aU, bI, cN, cO, ii, ij int32
	var eK, aV, ik, eL, cP, il, eM, im, aw, S, in, aW, io, I, eN, ip int32
	var iq, eO, eP, ir, aX, is, ax, eQ, it, cQ, aY, iu, bJ, eR, eS, eT int32
	var eU, bK, cR, eV, eW, iv, aZ, iw, cS, ay, ix, cT, az, iy, cU, aA int32
	var iz, cV, cW, eX, eY, eZ, e0, a0, cX, cY, bL, bM, bN, iA, T, iB int32
	var h, e1, cZ, e2, e3, bO, e4, e5, e6, e7, e8, iC, i, l, r, U int32
	var V, e9, c0, fa, bP, fb, fc, fd, fe, ff, fg, a1, s, c1, fh, fi int32
	var fj, fk, A, fl, a2, fm, c2, fn, c3, c4, iD, fo, bQ, bR, c5, fp int32
	var fq, iE, iF, fr, c6, c7, iG, fs, ft, a3, a4, a5, fu, fv, fw, c8 int32
	var c9, fx, fy, bS, da, fz, fA, fB, fC, iH, fD, db, dc, iI, fE, fF int32
	var dd, a6, fG, iJ, iK, fH, iL, fI, fJ, a7, W, a8, iM, a9, J, fK int32
	var iN, fL, fM, de, df, fN, iO, ba, iP, aB, fO, dg, dh, iQ, bT, fP int32
	var di, fQ, iR, dj, iS, fR, fS, fT, f, o, t, u, bb, fU, fV, fW int32
	var fX, B, fY, bc, fZ, dk, f0, dl, dm, iT, f1, bU, bV, dn, f2, f3 int32
	var iU, iV, f4, do, dp, iW, f5, f6, bd, be, bf, f7, f8, f9, dq, dr int32
	var ga, gb, bW, ds, gc, gd, ge, gf, iX, gg, dt, du, iY, gh, gi, dv int32
	var E, gj, gk, iZ, gl, gm, gn, gp, gq, dw, dx, gr, gs, gt, bg, K int32
	var i0, i1, gu, gv, bX, gw, gx, gy, gz, gA, dy, bY, dz, i2, i3, gB int32
	var bh, i4, gC, dA, gD, aC, p, i5, gE, i6, i7, F, gF, dB, gG, gH int32
	var bZ, gI, gJ, gK, i8, dC, gL, gM, gN, gO, i9, ja, gP, bi, bj, gQ int32
	var bk, L, gR, dD, gS, gT, b0, gU, gV, gW, dE, gX, jb, X, Y, dF int32
	var jc, bl, b1, bm, bn, b2, dG, dH, jd, gY, gZ, je, b3, g0, b4, b5 int32
	var b6, b7, jf, g1, Z, aa, ab, v, w, n, j, k, x, dI, jg, jh int32
	var g2, bo, ji, g3, dJ, g4, dK, jj, jk, g5, bp, jl, g6, dL, g7, dM int32
	var jm, jn, g8, bq, jo, g9, dN, jp, ha, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, aD, C, al, aE, am, dO, jq, jr, hb, br, js, hc, dP, hd int32
	var he, b8, b9, ca, cb, bs, bt int32
	var bu, jt, N, hf, hg, hh, hi, ju, jv, hj, hk, hl, hm, jw, jx, hn int64
	var ho, hp, hq, jy, jz, hr, hs, ht, hu, jA, jB, hv int64
	var hw, y, cc, jC, hx, hy, dQ, jD, dR, hz, jE, hA, dS, jF, dT, aF float64
	var an, cd, hB, hC, hD, hE, dU, dV, hF, hG, hH, hI, hJ, ce, hK, hL float64
	var dW, cf, ao, dX, hM, hN, dY, dZ, hO float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hQ, hY, h5, h6, h9, io, ip, is, iw, ix, iy, iz, iP, i5
	d0 = 0
	hP = m.G0
	e = hP - 16
	m.G0 = e
	bu = base.I64_reinterpret_f64(l0)
	jt = int64(uint64(bu) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(jt)
	hw = base.F64_abs(l0)
	hQ = base.B2i32(bu < 0)
	if bu < 0 {
		goto ak
	}
	N = bu
al:
	aG = base.I32_wrap_i64(int64(uint64(N) >> 32))
	d1 = 2146435072
	if aG&d1 == d1 {
		goto am
	}
	if bu < 0 {
		goto an
	}
	y = l0
ao:
	if base.F64_eq(y, float64(0)) != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	g = Fn4750(m, y, e+8, e+12)
	a = m.M
	b = m.StepsLeft
	cg = int32(uint32(aG)>>20) & 2047
	if cg != 0 {
		goto aq
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = hW + hX
	if 33 <= aI+1074 {
		goto ar
	}
	d2 = base.I32_wrap_i64(N) << (uint(-1042-aI) % 32)
as:
	hf = base.I64_reinterpret_f64(base.F64_convert_i32_u(d2)) - 139611588448485376
	ch = aI - 1
at:
	cc = base.F64_add(base.F64_mul(base.F64_convert_i32_s(ch), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(hf), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	O = base.I32_trunc_sat_f64_s(cc) - base.F64_ne(cc, base.F64_trunc(cc))&base.F64_lt(cc, float64(0))
	if 22 < uint32(O) {
		d = O
		goto A
	}
	jC = *(*float64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[82])))
	if base.F64_lt(y, jC) == 0 {
		d = O
		goto A
	}
	d = O - 1
A:
	aJ = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = d3 + (ch ^ -1)
	hY = base.B2i32(aJ <= aK)
	if aJ <= aK {
		goto au
	}
	ci = aJ - aK
av:
	if aJ <= aK {
		goto aw
	}
	cj = 0
ax:
	if 0 <= d {
		goto ay
	}
	aL = cj
	q = ci - d
	bw = d0
	bx = 0 - d
az:
	d4 = -1
	ck = 1
	if uint32(l1) <= 9 {
		goto aA
	}
	aM = 0
aB:
	if uint32(aM) < 6 {
		goto aC
	}
	P = aM - 4
aD:
	switch P - 2 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		d5 = ck
		goto B
	case 3:
		d7 = ck
		goto C
	default:
		cn = 18
		z = d4
		by = ck
		aq = d4
		bz = d0
	}
D:
	m.StepsLeft = b - 1
	c = Fn6052(m, cn+1)
	a = m.M
	b = m.StepsLeft
	if 5 < uint32(aM) {
		goto e
	}
	if 14 < uint32(z) {
		goto e
	}
	if 0 < d {
		goto aG
	}
	cu = 2
	if d == 0 {
		goto aH
	}
	ee = 0
	ef = ee - d
	jE = *(*float64)(unsafe.Add(a, uint32(ef&15<<3)+uint32(_consts[82])))
	hA = base.F64_mul(y, jE)
	eg = ef >> 4
	if eg == ee {
		aF = hA
		aO = cu
		goto p
	}
	dS = hA
	cv = eg
	cw = 17211840
	cx = cu
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cv&1 != 0 {
		goto aJ
	}
	dT = dS
	cy = cx
aK:
	eh = cv >> 1
	if eh != 0 {
		dS = dT
		cv = eh
		cw = cw + 8
		cx = cy
		goto aI
	}
	aF = dT
	aO = cy
p:
	if z <= 0 {
		goto q
	}
	if uint32(O) < 23 {
		goto q
	}
	if base.F64_lt(aF, float64(1)) == 0 {
		goto q
	}
	if aq <= 0 {
		goto e
	}
	ei = 1
	an = base.F64_mul(aF, float64(10))
	ej = aO + ei
	G = d - ei
	Q = aq
aL:
	cd = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(ej), an), float64(7))) - 234187180623265792)
	if Q == 0 {
		goto aM
	}
	bA = c + 1
	hC = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[83])))
	if by != 0 {
		goto aN
	}
	bC = base.I32_trunc_sat_f64_s(an)
	h1 = bC + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h1)
	hJ = base.F64_mul(hC, cd)
	ce = base.F64_sub(an, base.F64_convert_i32_s(bC))
	if base.F64_eq(ce, float64(0)) != 0 {
		cf = ce
		aP = bA
		cD = bC
		goto E
	}
	if Q == 1 {
		cf = ce
		aP = bA
		cD = bC
		goto E
	}
	hK = ce
	cA = 1
	er = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = base.F64_mul(hK, float64(10))
	cB = base.I32_trunc_sat_f64_s(hL)
	h2 = cB + 48
	*(*uint8)(unsafe.Add(a, uint32(cA+c))) = uint8(h2)
	bD = cA + 1
	dW = base.F64_sub(hL, base.F64_convert_i32_s(cB))
	if base.F64_ne(dW, float64(0)) != 0 {
		goto aP
	}
	cC = bD
aQ:
	if bD != cC {
		hK = dW
		cA = bD
		er = cC
		goto aO
	}
	cf = dW
	aP = bD + c
	cD = cB
E:
	if base.F64_gt(cf, base.F64_add(hJ, float64(0.5))) != 0 {
		aT = aP
		as = G
		goto f
	}
	if base.F64_lt(cf, base.F64_sub(float64(0.5), hJ)) == 0 {
		goto aR
	}
	cE = aP + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = cE - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(cE-2))))
	if h3 == 48 {
		cE = es
		goto aS
	}
	aj = es
	ak = c
	aD = l3
	C = g
	al = l5
	aE = G
	am = e
g:
	if C == 0 {
		goto F
	}
	dO = C + 4
	jq = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jq <= 15 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn6053(m, C)
	a = m.M
	b = m.StepsLeft
F:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(he)
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE + 1
	if al == he {
		bs = ak
		bt = am
		goto h
	}
	b8 = aj
	b9 = ak
	ca = al
	cb = am
s:
	*(*int32)(unsafe.Add(a, uint32(ca))) = b8
	bs = b9
	bt = cb
h:
	m.G0 = bt + 16
	m.StepsLeft = b
	return bs
ak:
	N = base.I64_reinterpret_f64(hw)
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9999
	if base.I32_wrap_i64(N) != 0 {
		goto G
	}
	if aG&1048575 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aH = Fn6052(m, 9)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aH)+1)) = 34186468354778734
	hR = 73
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(hR)
	if l5 == 0 {
		bs = aH
		bt = e
		goto h
	}
	b8 = aH + 8
	b9 = aH
	ca = l5
	cb = e
	goto s
G:
	m.StepsLeft = b - 1
	ap = Fn6052(m, 4)
	a = m.M
	b = m.StepsLeft
	hS = 78
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(hS)
	hT = int32(*(*uint16)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(ap)+1)) = uint16(hT)
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint8)(unsafe.Add(a, uint32(ap)+3)) = uint8(hU)
	if l5 == 0 {
		bs = ap
		bt = e
		goto h
	}
	b8 = ap + 3
	b9 = ap
	ca = l5
	cb = e
	goto s
an:
	y = hw
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	bv = Fn6052(m, 2)
	a = m.M
	b = m.StepsLeft
	hV = 48
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(hV)
	if l5 == 0 {
		bs = bv
		bt = e
		goto h
	}
	b8 = bv + 1
	b9 = bv
	ca = l5
	cb = e
	goto s
aq:
	hf = N&4503599627370495 | 4607182418800017408
	ch = cg - 1023
	goto at
ar:
	d2 = int32(int64(aG<<(uint(-1010-aI)%32)) | int64(int32(uint32(base.I32_wrap_i64(N))>>(uint(aI+1042)%32))))
	goto as
au:
	ci = aJ
	goto av
aw:
	cj = aK
	goto ax
ay:
	aL = cj + d
	q = ci
	bw = d
	bx = 0
	goto az
C:
	cl = 1
	d8 = l2 + d
	cm = d8 + cl
	if cm <= cl {
		goto aT
	}
	d9 = cm
aU:
	cn = d9
	z = cm
	by = d7
	aq = d8
	bz = l2
	goto D
aF:
	d7 = 0
	goto C
B:
	d6 = 1
	if l2 <= d6 {
		goto aV
	}
	aN = l2
aW:
	cn = aN
	z = aN
	by = d5
	aq = aN
	bz = aN
	goto D
aE:
	d5 = 0
	goto B
aA:
	aM = l1
	goto aB
aC:
	P = aM
	goto aD
aV:
	aN = d6
	goto aW
aT:
	d9 = cl
	goto aU
b:
	aj = ac
	ak = ad
	aD = ae
	C = af
	al = ag
	aE = ah
	am = ai
	goto g
a:
	if n == 0 {
		goto H
	}
	dI = n + 4
	jg = *(*int32)(unsafe.Add(a, uint32(dI)))
	if jg <= 15 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn6053(m, n)
	a = m.M
	b = m.StepsLeft
H:
	if j == 0 {
		ac = v
		ad = c
		ae = l3
		af = w
		ag = l5
		ah = x
		ai = e
		goto b
	}
	if k == 0 {
		goto u
	}
	if j == k {
		goto u
	}
	dK = k + 4
	jj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if jj <= 15 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn6053(m, k)
	a = m.M
	b = m.StepsLeft
u:
	dM = j + 4
	jm = *(*int32)(unsafe.Add(a, uint32(dM)))
	if jm <= 15 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6053(m, j)
	a = m.M
	b = m.StepsLeft
	ac = v
	ad = c
	ae = l3
	af = w
	ag = l5
	ah = x
	ai = e
	goto b
c:
	v = c
	w = Z
	n = aa
	j = ab
	k = 0
	x = bz ^ -1
	goto a
i:
	jf = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jf)
	g1 = 1
	v = c + g1
	w = b4
	n = b5
	j = b6
	k = 0
	x = b7 + g1
	goto a
aX:
	b3 = 0
	if z < b3 {
		goto aY
	}
	g0 = 0
	if base.F64_le(y, base.F64_mul(ao, float64(5))) != 0 {
		Z = g
		aa = g0
		ab = b3
		goto c
	}
	b4 = g
	b5 = g0
	b6 = b3
	b7 = d
	goto i
j:
	if q <= 0 {
		cL = au
		cM = D
		aU = q
		goto I
	}
	if D <= 0 {
		cL = au
		cM = D
		aU = q
		goto I
	}
	if uint32(q) < uint32(D) {
		goto aZ
	}
	bH = D
a0:
	cL = au - bH
	cM = D - bH
	aU = q - bH
I:
	if bx <= 0 {
		goto a1
	}
	if R == 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	im = Fn4751(m, g, bx)
	a = m.M
	b = m.StepsLeft
	aw = im
	S = av
k:
	in = *(*int32)(unsafe.Add(a, _consts[86]))
	aW = in
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW == 0 {
		goto a3
	}
	io = 17865636
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	if aW == I {
		goto a4
	}
	eN = I
a5:
	*(*int32)(unsafe.Add(a, _consts[86])) = eN
	if I == -1 {
		aW = I
		goto J
	}
	if aW != I {
		aW = I
		goto J
	}
	ip = 17865636
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	eO = *(*int32)(unsafe.Add(a, _consts[86]))
	if eO == -1 {
		goto a6
	}
	eP = eO
a7:
	*(*int32)(unsafe.Add(a, _consts[86])) = eP
	aY = I
a8:
	*(*int32)(unsafe.Add(a, uint32(aY+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(aY+12))) = 4294967296
	if 0 < bw {
		goto a9
	}
	bJ = aY
ba:
	eR = base.I32_wrap_i64(N)
	eS = 0
	eT = base.B2i32(1 < P)&R | base.B2i32(eR|aG&1048575 != eS) | base.B2i32(uint64(N) < 9007199254740992)
	eU = base.B2i32(eT == eS)
	bK = cM + eU
	cR = cL + eU
	if bw != 0 {
		goto bb
	}
	eZ = 1
bc:
	e0 = (eZ + bK) & 31
	if e0 != 0 {
		goto bd
	}
	a0 = 0
be:
	if 5 <= uint32(a0) {
		goto bf
	}
	if a0 == 4 {
		bL = bK
		bM = cR
		bN = aU
		goto K
	}
	cY = a0 + 28
	bL = cY + bK
	bM = cR + cY
	bN = cY + aU
K:
	if 0 < bM {
		goto bg
	}
	T = aw
bh:
	if 0 < bL {
		goto bi
	}
	h = bJ
bj:
	if uint32(O) < 23 {
		goto l
	}
	e1 = 16
	cZ = *(*int32)(unsafe.Add(a, uint32(T+e1)))
	e2 = h + e1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if cZ == e3 {
		goto bk
	}
	if 0 <= cZ-e3 {
		goto l
	}
bl:
	e7 = d - 1
	m.StepsLeft = b - 1
	e8 = Fn4749(m, T, 10, 0)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		i = e8
		l = S
		r = e7
		U = aq
		goto L
	}
	m.StepsLeft = b - 1
	iC = Fn4749(m, S, 10, 0)
	a = m.M
	b = m.StepsLeft
	i = e8
	l = iC
	r = e7
	U = aq
L:
	if 0 < U {
		goto bm
	}
	switch P - 3 {
	case 0, 2:
		goto bn
	default:
	}
bm:
	if R != 0 {
		goto bo
	}
	if bN <= 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	fI = Fn4753(m, l, bN)
	a = m.M
	b = m.StepsLeft
	fJ = fI
	a7 = fI
bq:
	if eT == 0 {
		goto br
	}
	fR = fJ
bs:
	fS = 1
	fT = eR & fS
	f = i
	o = c
	t = fR
	u = a7
	bb = fS
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = 0
	fU = 16
	fV = *(*int32)(unsafe.Add(a, uint32(f+fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(h+fU)))
	if fV < fW {
		E = 0
		goto m
	}
	fX = 20
	B = f + fX
	fY = 1
	bc = fW - fY
	fZ = bc << 2
	dk = B + fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = h + fX
	dm = dl + fZ
	iT = *(*int32)(unsafe.Add(a, uint32(dm)))
	f1 = iT + fY
	bU = base.I32_div_u_s(f0, f1)
	if uint32(f0) < uint32(f1) {
		be = fV
		bf = bc
		goto N
	}
	bV = B
	dn = dl
	hp = ho
	hq = ho
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int64(*(*uint32)(unsafe.Add(a, uint32(bV))))
	jz = int64(*(*uint32)(unsafe.Add(a, uint32(dn))))
	hr = jz*base.I64_extend_i32_u(bU) + hq
	hs = jy - (hp + hr&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bV))) = uint32(hs)
	f2 = 4
	ht = 32
	f3 = dn + f2
	if uint32(f3) <= uint32(dm) {
		bV = bV + f2
		dn = f3
		hp = int64(uint64(hs)>>(uint(ht)%64)) & 1
		hq = int64(uint64(hr) >> (uint(ht) % 64))
		goto bt
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if iU != 0 {
		goto bu
	}
	f4 = dk - 4
	if uint32(f4) <= uint32(B) {
		goto bv
	}
	do = bc
	dp = f4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if iW != 0 {
		bd = do
		goto O
	}
	f5 = do - 1
	f6 = dp - 4
	if uint32(B) < uint32(f6) {
		do = f5
		dp = f6
		goto bw
	}
	bd = f5
O:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = bd
	be = bd
	bf = bd
N:
	f7 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if f7 == be {
		goto bx
	}
	if be-f7 < 0 {
		E = bU
		goto m
	}
P:
	bW = B
	ds = dl
	hu = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jA = int64(*(*uint32)(unsafe.Add(a, uint32(bW))))
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(ds))))
	hv = jA - (hu + jB)
	*(*uint32)(unsafe.Add(a, uint32(bW))) = uint32(hv)
	gc = 4
	gd = ds + gc
	if uint32(gd) <= uint32(dm) {
		bW = bW + gc
		ds = gd
		hu = int64(uint64(hv)>>32) & 1
		goto by
	}
	ge = bU + 1
	gf = B + bf<<2
	iX = *(*int32)(unsafe.Add(a, uint32(gf)))
	if iX != 0 {
		E = ge
		goto m
	}
	gg = gf - 4
	if uint32(gg) <= uint32(B) {
		dv = bf
		goto Q
	}
	dt = gg
	du = bf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if iY != 0 {
		dv = du
		goto Q
	}
	gh = du - 1
	gi = dt - 4
	if uint32(B) < uint32(gi) {
		dt = gi
		du = gh
		goto bz
	}
	dv = gh
Q:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = dv
	E = ge
m:
	gj = 16
	gk = f + gj
	iZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	gl = *(*int32)(unsafe.Add(a, uint32(u+gj)))
	gm = iZ - gl
	if gm != 0 {
		bg = gm
		goto R
	}
	gn = f + 20
	gp = gl << 2
	gq = gn + gp
	dw = gp + u + 16
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = gq - 4
	gr = *(*int32)(unsafe.Add(a, uint32(dx)))
	gs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if gr != gs {
		goto bB
	}
	if uint32(gn) < uint32(dx) {
		gq = dx
		dw = dw - 4
		goto bA
	}
	bg = 0
R:
	m.StepsLeft = b - 1
	K = Fn4754(m, h, t)
	a = m.M
	b = m.StepsLeft
	i0 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if i0 != 0 {
		bY = 1
		goto S
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(gk)))
	gu = *(*int32)(unsafe.Add(a, uint32(K+16)))
	gv = i1 - gu
	if gv != 0 {
		bY = gv
		goto S
	}
	bX = gu << 2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = 16
	gx = *(*int32)(unsafe.Add(a, uint32(bX+f+gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(bX+K+gw)))
	if gx != gy {
		goto bD
	}
	gA = bX - 4
	if uint32(f+20) < uint32(f+gA+20) {
		bX = gA
		goto bC
	}
	dy = 0
bE:
	if K == 0 {
		aC = dy
		goto T
	}
	bY = dy
S:
	dz = K + 4
	i2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 15 < i2 {
		goto bF
	}
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	gB = i3 << 2
	bh = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[87]))) = bh
	if bh == -1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	i4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	gC = i4 << 2
	dA = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87])))
	if bh == dA {
		goto bG
	}
	gD = dA
bH:
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[87]))) = gD
	if bh != dA {
		goto U
	}
	aC = bY
T:
	p = E + 48
	i5 = base.B2i32(P == 1)
	if P == 1 {
		goto V
	}
	if aC|fT != 0 {
		goto V
	}
	if p == 57 {
		dF = f
		goto x
	}
	if 0 < bg {
		goto bI
	}
	gE = p
bJ:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(gE)
	v = o + 1
	w = f
	n = h
	j = t
	k = u
	x = r
	goto a
f:
	eH = 1
	at = aT - eH
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eI != 57 {
		goto bL
	}
	if c != at {
		at = at - 1
		goto bK
	}
	ie = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ie)
	ig = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ig)
	aj = c + eH
	ak = c
	aD = l3
	C = g
	al = l5
	aE = as + 1
	am = e
	goto g
W:
	ao = *(*float64)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[82])))
	eB = 0
	if base.B2i32(bz < eB)&base.B2i32(z <= eB) != 0 {
		goto aX
	}
	cI = base.I32_trunc_sat_f64_s(base.F64_div(y, ao))
	ic = cI + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ic)
	cJ = c + 1
	dX = base.F64_sub(y, base.F64_mul(base.F64_convert_i32_s(cI), ao))
	if base.F64_eq(dX, float64(0)) != 0 {
		ac = cJ
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	if z != 1 {
		goto bM
	}
	aS = cJ
	eG = cI
	dZ = dX
bN:
	hO = base.F64_add(dZ, dZ)
	if base.F64_lt(ao, hO) != 0 {
		goto bO
	}
	if base.F64_ne(ao, hO) != 0 {
		ac = aS
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	if eG&1 == 0 {
		ac = aS
		ad = c
		ae = l3
		af = g
		ag = l5
		ah = d
		ai = e
		goto b
	}
	aT = aS
	as = d
	goto f
bP:
	eA = 0
	if 14 < d {
		goto bQ
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ib < 0 {
		au = q
		av = eA
		D = aL
		R = cF
		bG = 1
		goto j
	}
	goto W
bR:
	if cg != 0 {
		goto bS
	}
	cG = et + 1075
bT:
	h4 = *(*int32)(unsafe.Add(a, _consts[86]))
	aQ = h4
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto bU
	}
	h5 = 17865636
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	if aQ == H {
		goto bV
	}
	ev = H
bW:
	*(*int32)(unsafe.Add(a, _consts[86])) = ev
	if H == -1 {
		aQ = H
		goto X
	}
	if aQ != H {
		aQ = H
		goto X
	}
	h6 = 17865636
	h7 = *(*int32)(unsafe.Add(a, uint32(H)))
	ew = *(*int32)(unsafe.Add(a, _consts[86]))
	if ew == -1 {
		goto bX
	}
	ex = ew
bY:
	*(*int32)(unsafe.Add(a, _consts[86])) = ex
	bE = H
bZ:
	*(*int32)(unsafe.Add(a, uint32(bE+20))) = 1
	*(*int64)(unsafe.Add(a, uint32(bE+12))) = 4294967296
	ez = 0
	au = cG + q
	av = bE
	D = cG + aL
	R = ez
	bG = ez
	goto j
aR:
	cF = 1
	if cD&cF == 0 {
		goto bP
	}
	aT = aP
	as = G
	goto f
e:
	et = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(d <= 14)&base.B2i32(0 <= et) != 0 {
		goto W
	}
	if by != 0 {
		goto bR
	}
	eu = 0
	au = q
	av = eu
	D = aL
	R = 1
	bG = eu
	goto j
aG:
	ea = int32(uint32(d) >> 4)
	eb = 3
	if d&256 == 0 {
		goto b0
	}
	co = ea & 15
	cp = eb
	hx = base.F64_div(y, float64(1e+256))
b1:
	hy = *(*float64)(unsafe.Add(a, uint32(d&15<<(uint(eb)%32))+uint32(_consts[82])))
	if co != 0 {
		goto b2
	}
	hz = hy
	ed = cp
b3:
	aF = base.F64_div(hx, hz)
	aO = ed
	goto p
b0:
	co = ea
	cp = 2
	hx = y
	goto b1
b2:
	dQ = hy
	cq = co
	cr = 17211840
	cs = cp
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq&1 != 0 {
		goto b5
	}
	dR = dQ
	ct = cs
b6:
	ec = int32(uint32(cq) >> 1)
	if ec != 0 {
		dQ = dR
		cq = ec
		cr = cr + 8
		cs = ct
		goto b4
	}
	hz = dR
	ed = ct
	goto b3
b5:
	jD = *(*float64)(unsafe.Add(a, uint32(cr)))
	dR = base.F64_mul(dQ, jD)
	ct = cs + 1
	goto b6
aH:
	aF = y
	aO = cu
	goto p
aJ:
	jF = *(*float64)(unsafe.Add(a, uint32(cw)))
	dT = base.F64_mul(dS, jF)
	cy = cx + 1
	goto aK
q:
	an = aF
	ej = aO
	G = d
	Q = z
	goto aL
aM:
	ek = 0
	hB = base.F64_add(an, float64(-5))
	if base.F64_lt(cd, hB) != 0 {
		goto b7
	}
	if base.F64_lt(hB, base.F64_neg(cd)) == 0 {
		goto e
	}
	Z = g
	aa = 0
	ab = ek
	goto c
b7:
	b4 = g
	b5 = 0
	b6 = ek
	b7 = G
	goto i
aN:
	el = base.I32_trunc_sat_f64_s(an)
	hZ = el + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(hZ)
	hD = base.F64_sub(an, base.F64_convert_i32_s(el))
	hE = base.F64_sub(base.F64_div(float64(0.5), hC), cd)
	if base.F64_lt(hD, hE) != 0 {
		aj = bA
		ak = c
		aD = l3
		C = g
		al = l5
		aE = G
		am = e
		goto g
	}
	em = 1
	if Q <= em {
		goto b8
	}
	en = Q
b9:
	dU = hD
	bB = bA
	cz = en - 1
	dV = hE
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.F64_lt(base.F64_sub(float64(1), dU), dV) != 0 {
		aT = bB
		as = G
		goto f
	}
	if cz == 0 {
		goto e
	}
	hF = float64(10)
	hG = base.F64_mul(dU, hF)
	eo = base.I32_trunc_sat_f64_s(hG)
	h0 = eo + 48
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(h0)
	ep = 1
	eq = bB + ep
	hH = base.F64_sub(hG, base.F64_convert_i32_s(eo))
	hI = base.F64_mul(dV, hF)
	if base.F64_lt(hH, hI) == 0 {
		dU = hH
		bB = eq
		cz = cz - ep
		dV = hI
		goto ca
	}
	aj = eq
	ak = c
	aD = l3
	C = g
	al = l5
	aE = G
	am = e
	goto g
b8:
	en = em
	goto b9
aP:
	cC = er
	goto aQ
bS:
	cG = 54 - d3
	goto bT
bU:
	h8 = *(*int32)(unsafe.Add(a, _consts[88]))
	aR = h8
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((aR-17865696)>>3+4) {
		goto cc
	}
	h9 = 17841844
	ar = *(*int32)(unsafe.Add(a, _consts[88]))
	if aR == ar {
		goto cd
	}
	ey = ar
ce:
	*(*int32)(unsafe.Add(a, _consts[88])) = ey
	if aR != ar {
		aR = ar
		goto cb
	}
	if ar != 0 {
		cH = ar
		goto cf
	}
cc:
	m.StepsLeft = b - 1
	ia = Fn6052(m, 32)
	a = m.M
	b = m.StepsLeft
	cH = ia
cf:
	*(*int64)(unsafe.Add(a, uint32(cH+4))) = 8589934593
	bE = cH
	goto bZ
bV:
	ev = -1
	goto bW
bX:
	ex = h7
	goto bY
cd:
	ey = aR + 32
	goto ce
bQ:
	au = q
	av = eA
	D = aL
	R = cF
	bG = 1
	goto j
bM:
	bF = cJ
	eC = z - 1
	hM = dX
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = base.F64_mul(hM, float64(10))
	cK = base.I32_trunc_sat_f64_s(base.F64_div(hN, ao))
	id = cK + 48
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(id)
	dY = base.F64_sub(hN, base.F64_mul(base.F64_convert_i32_s(cK), ao))
	if base.F64_eq(dY, float64(0)) != 0 {
		goto ch
	}
	eD = 1
	eE = bF + eD
	eF = eC - eD
	if eF != 0 {
		bF = eE
		eC = eF
		hM = dY
		goto cg
	}
	aS = eE
	eG = cK
	dZ = dY
	goto bN
ch:
	ac = bF + 1
	ad = c
	ae = l3
	af = g
	ag = l5
	ah = d
	ai = e
	goto b
bO:
	aT = aS
	as = d
	goto f
bL:
	eJ = 1
	ih = eI + eJ
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ih)
	aj = at + eJ
	ak = c
	aD = l3
	C = g
	al = l5
	aE = as
	am = e
	goto g
aZ:
	bH = q
	goto a0
a1:
	aw = g
	S = av
	goto k
ci:
	m.StepsLeft = b - 1
	Fn6053(m, g)
	a = m.M
	b = m.StepsLeft
	aw = cN
	S = bI
	goto k
a2:
	m.StepsLeft = b - 1
	bI = Fn4751(m, av, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cN = Fn4752(m, bI, g)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		aw = cN
		S = bI
		goto k
	}
	cO = g + 4
	ii = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 15 < ii {
		goto ci
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cO)))
	eK = ij << 2
	aV = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[87]))) = aV
	if aV == -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	ik = *(*int32)(unsafe.Add(a, uint32(cO)))
	eL = ik << 2
	cP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[87])))
	il = base.B2i32(aV == cP)
	if aV == cP {
		goto cj
	}
	eM = cP
ck:
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[87]))) = eM
	if il == 0 {
		goto Y
	}
	aw = cN
	S = bI
	goto k
cj:
	eM = g
	goto ck
a3:
	ir = *(*int32)(unsafe.Add(a, _consts[88]))
	aX = ir
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((aX-17865696)>>3+4) {
		goto cm
	}
	is = 17841844
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	if aX == ax {
		goto cn
	}
	eQ = ax
co:
	*(*int32)(unsafe.Add(a, _consts[88])) = eQ
	if aX != ax {
		aX = ax
		goto cl
	}
	if ax != 0 {
		cQ = ax
		goto cp
	}
cm:
	m.StepsLeft = b - 1
	it = Fn6052(m, 32)
	a = m.M
	b = m.StepsLeft
	cQ = it
cp:
	*(*int64)(unsafe.Add(a, uint32(cQ+4))) = 8589934593
	aY = cQ
	goto a8
a4:
	eN = -1
	goto a5
a6:
	eP = iq
	goto a7
cn:
	eQ = aX + 32
	goto co
a9:
	m.StepsLeft = b - 1
	iu = Fn4751(m, aY, bw)
	a = m.M
	b = m.StepsLeft
	bJ = iu
	goto ba
bb:
	eV = 16
	eW = bJ + eV
	iv = *(*int32)(unsafe.Add(a, uint32(eW)))
	aZ = *(*int32)(unsafe.Add(a, uint32(eW+iv<<2)))
	iw = base.B2i32(uint32(aZ) < 65536)
	if uint32(aZ) < 65536 {
		goto cq
	}
	cS = 0
cr:
	if uint32(aZ) < 65536 {
		goto cs
	}
	ay = aZ
ct:
	ix = base.B2i32(uint32(ay) < 16777216)
	if uint32(ay) < 16777216 {
		goto cu
	}
	cT = cS
cv:
	if uint32(ay) < 16777216 {
		goto cw
	}
	az = ay
cx:
	iy = base.B2i32(uint32(az) < 268435456)
	if uint32(az) < 268435456 {
		goto cy
	}
	cU = cT
cz:
	if uint32(az) < 268435456 {
		goto cA
	}
	aA = az
cB:
	iz = base.B2i32(uint32(aA) < 1073741824)
	if uint32(aA) < 1073741824 {
		goto cC
	}
	cV = cU
cD:
	if uint32(aA) < 1073741824 {
		goto cE
	}
	cW = aA
cF:
	if uint32(cW) < 1073741824 {
		goto cG
	}
	eX = cV + 1
cH:
	if cW < 0 {
		goto cI
	}
	eY = eX
cJ:
	eZ = 32 - eY
	goto bc
cq:
	cS = eV
	goto cr
cs:
	ay = aZ << 16
	goto ct
cu:
	cT = cS | 8
	goto cv
cw:
	az = ay << 8
	goto cx
cy:
	cU = cT | 4
	goto cz
cA:
	aA = az << 4
	goto cB
cC:
	cV = cU | 2
	goto cD
cE:
	cW = aA << 2
	goto cF
cG:
	eX = 32
	goto cH
cI:
	eY = cV
	goto cJ
bd:
	a0 = 32 - e0
	goto be
bf:
	cX = a0 - 4
	bL = cX + bK
	bM = cR + cX
	bN = cX + aU
	goto K
bg:
	m.StepsLeft = b - 1
	iA = Fn4753(m, aw, bM)
	a = m.M
	b = m.StepsLeft
	T = iA
	goto bh
bi:
	m.StepsLeft = b - 1
	iB = Fn4753(m, bJ, bL)
	a = m.M
	b = m.StepsLeft
	h = iB
	goto bj
l:
	i = T
	l = S
	r = d
	U = z
	goto L
bk:
	bO = cZ << 2
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(T+bO+16)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bO+e2)))
	if e4 != e5 {
		goto cL
	}
	e6 = bO - 4
	if uint32(T+20) < uint32(T+e6+20) {
		bO = e6
		goto cK
	}
	goto l
cL:
	if uint32(e5) <= uint32(e4) {
		goto l
	}
	goto bl
bn:
	if U < 0 {
		Z = i
		aa = h
		ab = l
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn4749(m, h, 5, 0)
	a = m.M
	b = m.StepsLeft
	e9 = 16
	c0 = *(*int32)(unsafe.Add(a, uint32(i+e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(V+e9)))
	if c0 == fa {
		goto cM
	}
	if 0 < c0-fa {
		b4 = i
		b5 = V
		b6 = l
		b7 = r
		goto i
	}
	Z = i
	aa = V
	ab = l
	goto c
cM:
	bP = c0 << 2
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 16
	fc = *(*int32)(unsafe.Add(a, uint32(bP+i+fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(bP+V+fb)))
	if fc != fd {
		goto cO
	}
	fe = bP - 4
	if uint32(i+20) < uint32(i+fe+20) {
		bP = fe
		goto cN
	}
	Z = i
	aa = V
	ab = l
	goto c
cO:
	if uint32(fc) < uint32(fd) {
		Z = i
		aa = V
		ab = l
		goto c
	}
	b4 = i
	b5 = V
	b6 = l
	b7 = r
	goto i
n:
	b2 = b1
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = b2 - 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if dH != 57 {
		goto cQ
	}
	if c != dG {
		b2 = dG
		goto cP
	}
	jd = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(jd)
	v = c + 1
	w = bl
	n = h
	j = bm
	k = bn
	x = r + 1
	goto a
x:
	jc = 57
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(jc)
	bl = dF
	b1 = o + 1
	bm = t
	bn = u
	goto n
d:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	v = o + 1
	w = X
	n = h
	j = t
	k = u
	x = r
	goto a
y:
	if p == 57 {
		dF = F
		goto x
	}
	X = F
	Y = E + 49
	goto d
cR:
	if dB-gH <= 0 {
		X = F
		Y = p
		goto d
	}
	goto y
Z:
	m.StepsLeft = b - 1
	L = Fn4753(m, gP, 1)
	a = m.M
	b = m.StepsLeft
	gR = 16
	dD = *(*int32)(unsafe.Add(a, uint32(L+gR)))
	gS = h + gR
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if dD == gT {
		goto cS
	}
	if 0 < dD-gT {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
aa:
	dE = bi + 1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = dE - 1
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(dE-2))))
	if jb == 48 {
		dE = gX
		goto cT
	}
	v = gX
	w = L
	n = h
	j = bj
	k = bk
	x = r
	goto a
bo:
	ff = 1
	if U <= ff {
		goto cU
	}
	fg = U
cV:
	a1 = c
	s = i
	c1 = fg - 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = 0
	fh = 16
	fi = *(*int32)(unsafe.Add(a, uint32(s+fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(h+fh)))
	if fi < fj {
		a6 = 0
		goto o
	}
	fk = 20
	A = s + fk
	fl = 1
	a2 = fj - fl
	fm = a2 << 2
	c2 = A + fm
	fn = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = h + fk
	c4 = c3 + fm
	iD = *(*int32)(unsafe.Add(a, uint32(c4)))
	fo = iD + fl
	bQ = base.I32_div_u_s(fn, fo)
	if uint32(fn) < uint32(fo) {
		a4 = fi
		a5 = a2
		goto ab
	}
	bR = A
	c5 = c3
	hh = hg
	hi = hg
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int64(*(*uint32)(unsafe.Add(a, uint32(bR))))
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(c5))))
	hj = jv*base.I64_extend_i32_u(bQ) + hi
	hk = ju - (hh + hj&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(bR))) = uint32(hk)
	fp = 4
	hl = 32
	fq = c5 + fp
	if uint32(fq) <= uint32(c4) {
		bR = bR + fp
		c5 = fq
		hh = int64(uint64(hk)>>(uint(hl)%64)) & 1
		hi = int64(uint64(hj) >> (uint(hl) % 64))
		goto cX
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if iE != 0 {
		goto cY
	}
	fr = c2 - 4
	if uint32(fr) <= uint32(A) {
		goto cZ
	}
	c6 = a2
	c7 = fr
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if iG != 0 {
		a3 = c6
		goto ac
	}
	fs = c6 - 1
	ft = c7 - 4
	if uint32(A) < uint32(ft) {
		c6 = fs
		c7 = ft
		goto c0
	}
	a3 = fs
ac:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = a3
	a4 = a3
	a5 = a3
ab:
	fu = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if fu == a4 {
		goto c1
	}
	if a4-fu < 0 {
		a6 = bQ
		goto o
	}
ad:
	bS = A
	da = c3
	hm = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(da))))
	hn = jw - (hm + jx)
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(hn)
	fz = 4
	fA = da + fz
	if uint32(fA) <= uint32(c4) {
		bS = bS + fz
		da = fA
		hm = int64(uint64(hn)>>32) & 1
		goto c2
	}
	fB = bQ + 1
	fC = A + a5<<2
	iH = *(*int32)(unsafe.Add(a, uint32(fC)))
	if iH != 0 {
		a6 = fB
		goto o
	}
	fD = fC - 4
	if uint32(fD) <= uint32(A) {
		dd = a5
		goto ae
	}
	db = fD
	dc = a5
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(db)))
	if iI != 0 {
		dd = dc
		goto ae
	}
	fE = dc - 1
	fF = db - 4
	if uint32(A) < uint32(fF) {
		db = fF
		dc = fE
		goto c3
	}
	dd = fE
ae:
	*(*int32)(unsafe.Add(a, uint32(s+16))) = dd
	a6 = fB
o:
	fG = a6 + 48
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(fG)
	iJ = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if iJ != 0 {
		goto af
	}
	iK = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if 2 <= iK {
		goto af
	}
	v = a1 + 1
	w = s
	n = h
	j = l
	k = 0
	x = r
	goto a
cU:
	fg = ff
	goto cV
c4:
	gP = s
	bi = a1 + 1
	bj = l
	gQ = fG
	bk = 0
	goto Z
cY:
	iF = *(*int32)(unsafe.Add(a, uint32(s+16)))
	a4 = iF
	a5 = a2
	goto ab
cZ:
	a3 = a2
	goto ac
c1:
	fv = a4 << 2
	fw = A + fv
	c8 = h + fv + 16
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = fw - 4
	fx = *(*int32)(unsafe.Add(a, uint32(c9)))
	fy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fx != fy {
		goto c6
	}
	if uint32(A) < uint32(c9) {
		fw = c9
		c8 = c8 - 4
		goto c5
	}
	goto ad
c6:
	if uint32(fy) <= uint32(fx) {
		goto ad
	}
	a6 = bQ
	goto o
af:
	if c1 == 0 {
		goto c4
	}
	fH = 1
	m.StepsLeft = b - 1
	iL = Fn4749(m, s, 10, 0)
	a = m.M
	b = m.StepsLeft
	a1 = a1 + fH
	s = iL
	c1 = c1 - fH
	goto cW
bp:
	fJ = l
	a7 = l
	goto bq
br:
	W = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if 16 <= W {
		goto c7
	}
	a8 = W << 2
	iM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	a9 = iM
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 == 0 {
		goto c8
	}
	J = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	if J == a9 {
		goto c9
	}
	fK = J
da:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87]))) = fK
	if J == -1 {
		a9 = J
		goto ag
	}
	if J != a9 {
		a9 = J
		goto ag
	}
	iN = *(*int32)(unsafe.Add(a, uint32(J)))
	fL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87])))
	if fL == -1 {
		goto db
	}
	fM = fL
dc:
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[87]))) = fM
	di = J
dd:
	fQ = di + 12
	*(*int64)(unsafe.Add(a, uint32(fQ))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	dj = iR<<2 + 8
	if dj == 0 {
		goto ah
	}
	if dj == 0 {
		goto ah
	}
	base.MemoryCopy(m, fQ, a7+12, dj)
ah:
	m.StepsLeft = b - 1
	iS = Fn4753(m, di, 1)
	a = m.M
	b = m.StepsLeft
	fR = iS
	goto bs
ai:
	*(*int32)(unsafe.Add(a, uint32(bT+8))) = fP
	*(*int32)(unsafe.Add(a, uint32(bT+4))) = W
	di = bT
	goto dd
z:
	m.StepsLeft = b - 1
	iQ = Fn6052(m, dh&-8)
	a = m.M
	b = m.StepsLeft
	bT = iQ
	fP = dg
	goto ai
c7:
	dg = int32(1) << (uint(W) % 32)
	dh = int32(int64(int32(4)<<(uint(W)%32)) + int64(int32(27)))
	goto z
c8:
	de = int32(1) << (uint(W) % 32)
	df = int32(int64(int32(4)<<(uint(W)%32)) + int64(int32(27)))
	fN = int32(uint32(df) >> 3)
	iO = *(*int32)(unsafe.Add(a, _consts[88]))
	ba = iO
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 288 < uint32((ba-17865696)>>3+fN) {
		dg = de
		dh = df
		goto z
	}
	iP = 17841844
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	if aB == ba {
		goto df
	}
	fO = aB
dg:
	*(*int32)(unsafe.Add(a, _consts[88])) = fO
	if aB != ba {
		ba = aB
		goto de
	}
	if aB != 0 {
		bT = aB
		fP = de
		goto ai
	}
	dg = de
	dh = df
	goto z
c9:
	fK = -1
	goto da
db:
	fM = iN
	goto dc
df:
	fO = ba + fN<<3
	goto dg
bu:
	iV = *(*int32)(unsafe.Add(a, uint32(f+16)))
	be = iV
	bf = bc
	goto N
bv:
	bd = bc
	goto O
bx:
	f8 = be << 2
	f9 = B + f8
	dq = h + f8 + 16
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = f9 - 4
	ga = *(*int32)(unsafe.Add(a, uint32(dr)))
	gb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if ga != gb {
		goto di
	}
	if uint32(B) < uint32(dr) {
		f9 = dr
		dq = dq - 4
		goto dh
	}
	goto P
di:
	if uint32(gb) <= uint32(ga) {
		goto P
	}
	E = bU
	goto m
bB:
	if uint32(gr) < uint32(gs) {
		goto dj
	}
	gt = 1
dk:
	bg = gt
	goto R
dj:
	gt = -1
	goto dk
bD:
	if uint32(gx) < uint32(gy) {
		goto dl
	}
	gz = 1
dm:
	dy = gz
	goto bE
dl:
	gz = -1
	goto dm
bF:
	m.StepsLeft = b - 1
	Fn6053(m, K)
	a = m.M
	b = m.StepsLeft
	aC = bY
	goto T
bG:
	gD = K
	goto bH
V:
	if 0 <= bg {
		goto dn
	}
do:
	i6 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if i6 == 0 {
		goto dp
	}
	if aC <= 0 {
		X = f
		Y = p
		goto d
	}
dq:
	m.StepsLeft = b - 1
	F = Fn4753(m, f, 1)
	a = m.M
	b = m.StepsLeft
	gF = 16
	dB = *(*int32)(unsafe.Add(a, uint32(F+gF)))
	gG = h + gF
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	if dB != gH {
		goto cR
	}
	bZ = dB << 2
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bZ+F+16)))
	gJ = *(*int32)(unsafe.Add(a, uint32(bZ+gG)))
	if gI != gJ {
		goto ds
	}
	gK = bZ - 4
	if uint32(F+20) < uint32(F+gK+20) {
		bZ = gK
		goto dr
	}
	if E&1 == 0 {
		X = F
		Y = p
		goto d
	}
	goto y
bI:
	gE = E + 49
	goto bJ
aj:
	if 0 < aC {
		goto dt
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	dC = o + 1
	if bb == U {
		gP = f
		bi = dC
		bj = t
		gQ = p
		bk = u
		goto Z
	}
	m.StepsLeft = b - 1
	gL = Fn4749(m, f, 10, 0)
	a = m.M
	b = m.StepsLeft
	if t == u {
		goto du
	}
	gN = 10
	gO = 0
	m.StepsLeft = b - 1
	i9 = Fn4749(m, u, gN, gO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ja = Fn4749(m, t, gN, gO)
	a = m.M
	b = m.StepsLeft
	f = gL
	o = dC
	t = ja
	u = i9
	bb = bb + 1
	goto M
dn:
	if P == 1 {
		goto aj
	}
	if bg|fT != 0 {
		goto aj
	}
	goto do
dp:
	if aC <= 0 {
		X = f
		Y = p
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if 1 < i7 {
		goto dq
	}
	X = f
	Y = p
	goto d
ds:
	if uint32(gJ) <= uint32(gI) {
		goto y
	}
	X = F
	Y = p
	goto d
dt:
	if p == 57 {
		dF = f
		goto x
	}
	i8 = E + 49
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(i8)
	v = o + 1
	w = f
	n = h
	j = t
	k = u
	x = r
	goto a
du:
	m.StepsLeft = b - 1
	gM = Fn4749(m, t, 10, 0)
	a = m.M
	b = m.StepsLeft
	f = gL
	o = dC
	t = gM
	u = gM
	bb = bb + 1
	goto M
cS:
	b0 = dD << 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b0+L+16)))
	gV = *(*int32)(unsafe.Add(a, uint32(b0+gS)))
	if gU != gV {
		goto dw
	}
	gW = b0 - 4
	if uint32(L+20) < uint32(L+gW+20) {
		b0 = gW
		goto dv
	}
	if gQ&1 != 0 {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
	goto aa
dw:
	if uint32(gV) <= uint32(gU) {
		bl = L
		b1 = bi
		bm = bj
		bn = bk
		goto n
	}
	goto aa
cQ:
	gY = 0
	if bG&base.B2i32(dH&1 == gY) == gY {
		goto dx
	}
dy:
	v = b2
	w = bl
	n = h
	j = bm
	k = bn
	x = r
	goto a
dx:
	gZ = 1
	je = dH + gZ
	*(*uint8)(unsafe.Add(a, uint32(b2-gZ))) = uint8(je)
	goto dy
aY:
	Z = g
	aa = 0
	ab = b3
	goto c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(dI)))
	g2 = jh << 2
	bo = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[87]))) = bo
	if bo == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	ji = *(*int32)(unsafe.Add(a, uint32(dI)))
	g3 = ji << 2
	dJ = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[87])))
	if bo == dJ {
		goto dz
	}
	g4 = dJ
dA:
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[87]))) = g4
	if bo != dJ {
		goto t
	}
	goto H
dz:
	g4 = n
	goto dA
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dK)))
	g5 = jk << 2
	bp = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[87]))) = bp
	if bp == -1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	jl = *(*int32)(unsafe.Add(a, uint32(dK)))
	g6 = jl << 2
	dL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[87])))
	if bp == dL {
		goto dB
	}
	g7 = dL
dC:
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[87]))) = g7
	if bp != dL {
		goto v
	}
	goto u
dB:
	g7 = k
	goto dC
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = *(*int32)(unsafe.Add(a, uint32(dM)))
	g8 = jn << 2
	bq = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[87]))) = bq
	if bq == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	jo = *(*int32)(unsafe.Add(a, uint32(dM)))
	g9 = jo << 2
	dN = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87])))
	jp = base.B2i32(bq == dN)
	if bq == dN {
		goto dD
	}
	ha = dN
dE:
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[87]))) = ha
	if jp == 0 {
		goto w
	}
	ac = v
	ad = c
	ae = l3
	af = w
	ag = l5
	ah = x
	ai = e
	goto b
dD:
	ha = j
	goto dE
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dO)))
	hb = jr << 2
	br = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[87]))) = br
	if br == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	js = *(*int32)(unsafe.Add(a, uint32(dO)))
	hc = js << 2
	dP = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[87])))
	if br == dP {
		goto dF
	}
	hd = dP
dG:
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[87]))) = hd
	if br != dP {
		goto r
	}
	goto F
dF:
	hd = C
	goto dG
}
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, eX, eY, eZ, e0, e1, aG, e2, e3, e4, e5, e6, aH, a8, a9, ba int32
	var bb, e7, e8, e9, fa, fb, fc, fd, fe, cU, ff, fg, fh, fi, fj, p int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, v, cV, k int32
	var bR, N, b, W, X, bS, bc, E, bd, cW, fx, fy, fz, fA, fB, fC int32
	var fD, Y, fE, fF, cX, fG, be, i, fH, cY, fI, fJ, d, fK, cZ, fL int32
	var bf, bg, fM, fN, c0, fO, fP, c1, fQ, c2, c3, e, fR, bT, fS, fT int32
	var fU, fV, c4, c5, F, aI, fW, O, fX, Z, j, fY, fZ, f0, f1, bh int32
	var f2, bi, f3, Q, bj, f4, aJ, c6, f5, bU, c7, G, f6, c8, aK, f7 int32
	var c9, bV, da, aL, f8, aM, f9, bk, db, dc, bW, ga, bl, bm, ao, aN int32
	var gb, gc, gd, dd, de, bn, ge, gf, bX, df, ap, dg, dh, bo, bp, bY int32
	var aO, bZ, b0, bq, H, di, dj, dk, b1, gg, gh, br, dl, dm, b2, bs int32
	var dn, gi, bt, do, B, bu, bv, dp, gj, dq, gk, gl, gm, dr, b3, I int32
	var gn, gp, ds, b4, dt, aP, du, b5, dv, aQ, dw, b6, dx, bw, dy, b7 int32
	var dz, bx, dA, b8, dB, by, dC, b9, dD, bz, dE, ca, dF, bA, dG, dH int32
	var cb, cc, aR, cd, ce, cf, bB, w, dI, dJ, dK, dL, gq, gr, bC, dM int32
	var dN, cg, aS, gs, bD, dO, ch, dP, aq, R, bE, bF, bG, ci, gt, cj int32
	var gu, gv, gw, gx, gy, dQ, dR, gz, bH, gA, gB, gC, g, dS, dT, gD int32
	var ck, dU, gE, gF, cl, aT, dV, gG, cm, dW, gH, gI, cn, aU, dX, gJ int32
	var co, dY, gK, gL, cp, aV, dZ, gM, cq, d0, gN, gO, cr, aW, d1, gP int32
	var cs, d2, gQ, gR, ct, aX, d3, d4, gS, cu, d5, gT, gU, aY, d6, d7 int32
	var d8, gV, cv, d9, gW, aa, ea, gX, gY, gZ, g0, cw, aZ, eb, ar, cx int32
	var g1, ab, P, g2, cy, g3, g4, g5, g6, ec, a0, a1, ac, ad, ae, af int32
	var n, x, q, y, z, ed, g7, l, bI, cz, ag, A, as, at, g8, g9 int32
	var ha, r, hb, hc, hd, he, hf, ee, ef, bJ, a2, hg, hh, hi, S, ah int32
	var eg, hj, ai, bK, cA, eh, ei, hk, hl, hm, ej, a3, hn, T, ek, ho int32
	var el, hp, hq, hr, cB, U, J, aj, hs, ht, cC, hu, em, en, cD, hv int32
	var cE, eo, cF, hw, a4, s, hx, hy, hz, hA, C, K, L, ep, hB, o int32
	var cG, a5, au, cH, bL, hC, hD, hE, t, hF, hG, hH, hI, hJ, cI, cJ int32
	var av, a6, cK, hK, hL, hM, ak, al, am, eq, hN, bM, er, es, et, eu int32
	var hO, hP, hQ, ev, ew, hR, V, bN, bO, bP, cL, hS, cM, hT, hU, hV int32
	var hW, hX, ex, ey, hY, bQ, hZ, h0, h1, h, h2, cN, an, ez, eA, h3 int32
	var eB, h4, cO, eC, h5, eD, h6, cP, eE, h7, eF, h8, cQ, eG, h9, eH int32
	var ia, eI, cR, ib, eJ, ic, eK, cS, id, eL, ie, eM, cT, ig, eN, f int32
	var ih, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, ii, ij, ik, il, im int32
	var in, u, io, ip, iq, eO, eP, eQ, eR, eS, eT, ir, eU, is, it, iu int32
	var iv, iw, ix, iy, a7, iz, iA, iB int32
	var eV, eW int64
	D = 0
	eX = m.G1
	if eX == 2 {
		goto r
	}
	aH = l0
	a8 = l1
	a9 = l2
	ba = l3
	bb = l4
s:
	e7 = m.G1
	e8 = m.G1
	if e8 == 2 {
		goto t
	}
	cU = 0
u:
	if base.B2i32(e7 == 0)|base.B2i32(cU == 0) != 0 {
		goto v
	}
	eU = aH
w:
	is = m.G1
	if is == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 20
	e1 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = e2
	a8 = e3
	a9 = e4
	ba = e5
	bb = e6
	goto s
y:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = eS
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 20
	m.StepsLeft = c
	return 0
t:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cU = fe
	goto u
v:
	ff = m.G1
	if ff == 2 {
		goto z
	}
	v = a9
	cV = D
	k = bb
	bR = D
	N = a8
	b = ba
	W = D
	X = aH
	bS = D
	bc = D
	E = D
	bd = D
	cW = D
A:
	fx = m.G1
	if fx == 2 {
		goto B
	}
	Y = D
C:
	fE = m.G1
	if fE == 0 {
		goto D
	}
	be = cV
	i = cW
E:
	fH = m.G1
	cY = 0
	if base.B2i32(fH == cY)|base.B2i32(Y == cY) != 0 {
		goto F
	}
	d = bS
G:
	fK = m.G1
	if fK == 0 {
		goto H
	}
	bf = be
	bg = bR
I:
	fM = m.G1
	if fM|bf == 0 {
		goto J
	}
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(Y == 1) != 0 {
		goto K
	}
	c2 = bg
L:
	c3 = bf
	e = c2
M:
	fR = m.G1
	if fR != 0 {
		goto N
	}
	bT = base.B2i32(125152 < uint32(d-65))
O:
	fS = m.G1
	if fS == 0 {
		goto P
	}
	l = bT
	bI = N
	cz = W
	ag = X
	A = bc
	as = E
	at = bd
Q:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(Y == 2) != 0 {
		goto R
	}
	r = bI
S:
	hb = m.G1
	hc = m.G1
	if hc != 0 {
		goto T
	}
	if 125152 < uint32(r-65) {
		S = r
		ah = as
		goto g
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>13)&524286)+uint32(_consts[93]))))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(r&127<<1)+uint32(_consts[94]))))
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>6)&254)+uint32(_consts[95]))))
	ee = hd + (he + hf)
	if 3084 < uint32(ee) {
		S = r
		ah = as
		goto g
	}
	ef = int32(*(*int16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[96]))))
	if ef < 0 {
		S = r
		ah = as
		goto g
	}
	bJ = ef * 20
	a2 = bJ + 17629604
	if a2 == 0 {
		S = r
		ah = a2
		goto g
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[97])))
	if hg != r {
		S = r
		ah = a2
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	if hh&7 != 1 {
		S = r
		ah = a2
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	S = hi
	ah = a2
g:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	eg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ai = S
	bK = eg
	cA = ah
	eh = base.B2i32(eg == hj)
U:
	if eh != 0 {
		goto V
	}
	ei = 1
W:
	if ei != 0 {
		goto X
	}
	a3 = bK
Y:
	hn = m.G1
	if hn == 0 {
		goto Z
	}
	o = l
	cG = e
	a5 = ai
	au = ag
	cH = d
	bL = cA
aa:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(Y == 4) != 0 {
		goto ab
	}
	t = cG
ac:
	hF = m.G1
	hG = m.G1
	if hG != 0 {
		goto ad
	}
	if 125152 < uint32(t-65) {
		ak = t
		al = au
		am = A
		goto h
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>13)&524286)+uint32(_consts[93]))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(t&127<<1)+uint32(_consts[94]))))
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&254)+uint32(_consts[95]))))
	cI = hH + (hI + hJ)
	if 3084 < uint32(cI) {
		ak = t
		al = cI
		am = A
		goto h
	}
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(cI<<1)+uint32(_consts[96]))))
	if cJ < 0 {
		ak = t
		al = cJ
		am = A
		goto h
	}
	av = cJ * 20
	a6 = av + 17629604
	if a6 == 0 {
		ak = t
		al = av
		am = a6
		goto h
	}
	cK = av + 17629600
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	if t != hK {
		ak = t
		al = cK
		am = a6
		goto h
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[98])))
	if hL&7 != 1 {
		ak = t
		al = cK
		am = a6
		goto h
	}
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[99])))
	ak = hM
	al = cK
	am = a6
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ak
	eq = *(*int32)(unsafe.Add(a, uint32(k+8)))
	hN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bM = eq
	er = al
	es = am
	et = base.B2i32(eq == hN)
ae:
	if et != 0 {
		goto af
	}
	eu = 1
ag:
	if eu != 0 {
		goto ah
	}
	ew = bM
ai:
	hR = m.G1
	if hR == 0 {
		goto aj
	}
	eN = o
ak:
	f = eN
a:
	ih = m.G1
	if ih == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = m.G1
	if ir == 1 {
		goto y
	}
	eU = eT
	goto w
z:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 52
	fj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ft = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = fw
	cV = fn
	k = fk
	bR = fo
	N = fl
	b = fm
	W = fp
	X = fv
	bS = fq
	bc = fr
	E = fs
	bd = ft
	cW = fu
	goto A
i:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = aF
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = i
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 52
	eO = aH
	eP = a8
	eQ = a9
	eR = ba
	eS = bb
	eT = 0
	goto m
B:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	Y = fD
	goto C
D:
	fF = m.G0
	cX = fF + -64
	m.G0 = cX
	fG = *(*int32)(unsafe.Add(a, uint32(k+20)))
	be = fG
	i = cX
	goto E
F:
	m.StepsLeft = c - 1
	fI = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, N, v, k)
	a = m.M
	c = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		aw = be
		ax = bR
		ay = N
		az = W
		aA = X
		aB = bS
		aC = bc
		aD = E
		aE = bd
		aF = 0
		goto i
	}
	d = fI
	goto G
H:
	cZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	fL = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bf = base.B2i32(cZ != fL)
	bg = cZ
	goto I
J:
	fN = base.B2i32(uint32(N) < uint32(v))
	if uint32(N) < uint32(v) {
		goto am
	}
	c0 = 0
an:
	c3 = fN
	e = c0
	goto M
am:
	c0 = bg
	goto an
K:
	m.StepsLeft = c - 1
	fP = Fn3529(m, N, v, k)
	a = m.M
	c = m.StepsLeft
	c1 = 1
	fQ = m.G1
	if fQ == c1 {
		aw = bf
		ax = bg
		ay = N
		az = W
		aA = X
		aB = d
		aC = bc
		aD = E
		aE = bd
		aF = c1
		goto i
	}
	c2 = fP
	goto L
N:
	bT = c3
	goto O
P:
	if bT != 0 {
		aa = W
		goto j
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[93]))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[95]))))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[94]))))
	c4 = fT + (fU + fV)
	if 3084 < uint32(c4) {
		aa = W
		goto j
	}
	c5 = int32(*(*int16)(unsafe.Add(a, uint32(c4<<1)+uint32(_consts[96]))))
	if c5 < 0 {
		aa = W
		goto j
	}
	F = c5 * 20
	aI = F + 17629604
	if aI == 0 {
		aa = aI
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	if d != fW {
		aa = aI
		goto j
	}
	O = 1
	fX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	Z = fX & 7
	if Z == O {
		goto ao
	}
	bW = 0
	ga = base.B2i32(X&1073741824 == bW)
	if X&1073741824 == bW {
		ac = bW
		ad = aI
		ae = Z
		af = ga
		goto f
	}
	bl = 0
	bm = i + 16
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bl+(F+17629608))))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ao
	aN = 1
	if 125154 < uint32(ao-97) {
		ap = aN
		goto k
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>13)&524286)+uint32(_consts[89]))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>6)&254)+uint32(_consts[91]))))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(ao&127<<1)+uint32(_consts[90]))))
	dd = gb + (gc + gd)
	if 2773 < uint32(dd) {
		ap = aN
		goto k
	}
	de = int32(*(*int16)(unsafe.Add(a, uint32(dd<<1)+uint32(_consts[92]))))
	if de < 0 {
		ap = aN
		goto k
	}
	bn = de * 20
	if bn+17249940 == 0 {
		ap = aN
		goto k
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[100])))
	if ge != ao {
		ap = aN
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[101])))
	bX = gf & 7
	if bX == 0 {
		goto n
	}
	df = bX << 2
	if df == 0 {
		goto n
	}
	base.MemoryCopy(m, bm+4, bn+17249944, df)
n:
	ap = bX + 1
k:
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(i+dg+bl))) = ap
	dh = bl + dg
	if Z<<2 != dh {
		bl = dh
		bm = bm + 16
		goto ap
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Z != 2 {
		goto aq
	}
	if bo <= 0 {
		goto ar
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bY = 0
	aO = bY
	bZ = bY
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bp <= 0 {
		bt = aO
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i+16+bZ<<2)))
	if bp != 1 {
		goto at
	}
	dm = 0
	b2 = aO
au:
	bs = b + b2*20
	*(*int32)(unsafe.Add(a, uint32(bs))) = e
	*(*int32)(unsafe.Add(a, uint32(bs+8))) = b0
	dn = 2
	*(*int32)(unsafe.Add(a, uint32(bs+4))) = dn
	gi = *(*int32)(unsafe.Add(a, uint32(i+32+dm<<(uint(dn)%32))))
	*(*int32)(unsafe.Add(a, uint32(bs+12))) = gi
	bt = b2 + 1
o:
	do = bZ + 1
	if bo != do {
		aO = bt
		bZ = do
		goto as
	}
	B = bt
av:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	if 7963 < uint32(bu-97) {
		f = B
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	if 7963 < uint32(bv-97) {
		f = B
		goto a
	}
	dp = 7
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(dp)%32)))+uint32(_consts[103]))))
	dq = 127
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bu&dq)+uint32(_consts[103]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(dp)%32)))+uint32(_consts[103]))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(bv&dq)+uint32(_consts[103]))))
	dr = gj + (gk + (gl + gm)) + 3
	if 78 < uint32(dr) {
		f = B
		goto a
	}
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(dr<<1)+uint32(_consts[104]))))
	if b3 < 0 {
		f = B
		goto a
	}
	I = b3 & 65535 * 20
	gn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	if gn != bu {
		f = B
		goto a
	}
	if I+17277856 == -8 {
		f = B
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	if bv != gp {
		f = B
		goto a
	}
	eV = base.I64_extend_i32_u(b3) & 65535
	ds = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	if ds != d {
		goto aw
	}
	aP = B
ax:
	if int64(1)<<(uint(eV)%64)&540431957423390527 != 0 {
		f = aP
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	if du != d {
		goto ay
	}
	aQ = aP
az:
	if int64(1)<<(uint(eV)%64)&36028794880032960 != 0 {
		f = aQ
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	if dw != d {
		goto aA
	}
	bw = aQ
aB:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	if dy != d {
		goto aC
	}
	bx = bw
aD:
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	if dA != d {
		goto aE
	}
	by = bx
aF:
	dC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[112])))
	if dC != d {
		goto aG
	}
	bz = by
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	if d == dE {
		f = bz
		goto a
	}
	ca = b + bz*20
	*(*int32)(unsafe.Add(a, uint32(ca))) = e
	*(*int32)(unsafe.Add(a, uint32(ca+8))) = dE
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = dF
	f = bz + dF
	goto a
b:
	if X&1073741824 == 0 {
		f = n
		goto a
	}
	ed = e + N
	if uint32(v) <= uint32(ed) {
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	g7 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	l = n
	bI = g7
	cz = x
	ag = ed
	A = q
	as = y
	at = z
	goto Q
f:
	n = ac
	x = ad
	q = d
	y = ae
	z = af
	goto b
j:
	ea = 0
	gX = base.B2i32(125154 < uint32(d-97))
	if 125154 < uint32(d-97) {
		ac = ea
		ad = aa
		ae = E
		af = gX
		goto f
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>13)&524286)+uint32(_consts[89]))))
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(d&127<<1)+uint32(_consts[90]))))
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&254)+uint32(_consts[91]))))
	cw = gY + (gZ + g0)
	aZ = base.B2i32(2773 < uint32(cw))
	if 2773 < uint32(cw) {
		ac = ea
		ad = aa
		ae = E
		af = aZ
		goto f
	}
	eb = int32(*(*int16)(unsafe.Add(a, uint32(cw<<1)+uint32(_consts[92]))))
	if eb < 0 {
		a0 = aa
		a1 = aZ
		goto l
	}
	ar = eb * 20
	cx = ar + 17249940
	if cx == 0 {
		a0 = cx
		a1 = aZ
		goto l
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[100])))
	if d != g1 {
		a0 = cx
		a1 = aZ
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	if ab&4 != 0 {
		a0 = ab
		a1 = aZ
		goto l
	}
	P = ab & 3
	g2 = base.B2i32(P == 0)
	if P == 0 {
		a0 = ab
		a1 = g2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = cy
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g3
	g4 = base.B2i32(P == cy)
	if P == cy {
		ac = P
		ad = ab
		ae = E
		af = g4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g5
	g6 = base.B2i32(P == 2)
	if P == 2 {
		ac = P
		ad = ab
		ae = E
		af = g6
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = e
	ec = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ec
	ac = P
	ad = ab
	ae = E
	af = ec
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	fY = base.B2i32(125154 < uint32(j-97))
	if 125154 < uint32(j-97) {
		n = O
		x = aI
		q = j
		y = Z
		z = fY
		goto b
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&524286)+uint32(_consts[89]))))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(j&127<<1)+uint32(_consts[90]))))
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&254)+uint32(_consts[91]))))
	bh = fZ + (f0 + f1)
	f2 = base.B2i32(2773 < uint32(bh))
	if 2773 < uint32(bh) {
		n = O
		x = bh
		q = j
		y = Z
		z = f2
		goto b
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(bh<<1)+uint32(_consts[92]))))
	f3 = base.B2i32(bi < 0)
	if bi < 0 {
		n = O
		x = bi
		q = j
		y = Z
		z = f3
		goto b
	}
	Q = bi * 20
	bj = Q + 17249940
	f4 = base.B2i32(bj == 0)
	if bj == 0 {
		n = O
		x = Q
		q = j
		y = bj
		z = f4
		goto b
	}
	aJ = Q + 17249936
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[100])))
	f5 = base.B2i32(j != c6)
	if j != c6 {
		n = O
		x = aJ
		q = j
		y = bj
		z = f5
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	c7 = bU & 4
	if c7 != 0 {
		n = O
		x = aJ
		q = j
		y = bU
		z = c7
		goto b
	}
	G = bU & 3
	f6 = base.B2i32(G == 0)
	if G == 0 {
		n = O
		x = aJ
		q = j
		y = G
		z = f6
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	if d != c8 {
		goto aI
	}
	aK = O
aJ:
	f7 = base.B2i32(G == 1)
	if G == 1 {
		n = aK
		x = aJ
		q = j
		y = G
		z = f7
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[115])))
	if d != c9 {
		goto aK
	}
	aL = aK
aL:
	f8 = base.B2i32(G == 2)
	if G == 2 {
		n = aL
		x = aJ
		q = j
		y = G
		z = f8
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116])))
	f9 = base.B2i32(d == aM)
	if d == aM {
		n = aL
		x = aM
		q = j
		y = G
		z = f9
		goto b
	}
	bk = aL*20 + b
	*(*int32)(unsafe.Add(a, uint32(bk))) = e
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = aM
	db = bk + 4
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	n = aL + dc
	x = aM
	q = j
	y = bk
	z = db
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c8
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	aK = 2
	goto aJ
aK:
	bV = aK*20 + b
	*(*int32)(unsafe.Add(a, uint32(bV))) = e
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = c9
	da = 1
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = da
	aL = aK + da
	goto aL
p:
	R = 0
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	if 867 < uint32(bE-102) {
		g = R
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	if 867 < uint32(bF-102) {
		g = R
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	if 867 < uint32(bG-102) {
		g = R
		goto d
	}
	ci = 7
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(ci)%32)))+uint32(_consts[118]))))
	cj = 127
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bE&cj)+uint32(_consts[118]))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(ci)%32)))+uint32(_consts[118]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bF&cj)+uint32(_consts[118]))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bG&cj)+uint32(_consts[118]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(ci)%32)))+uint32(_consts[118]))))
	dQ = gt + (gu + (gv + (gw + (gx + gy))))
	if 25 < uint32(dQ) {
		g = R
		goto d
	}
	dR = dQ + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(dR))%64)&106102737862656 == 0 {
		g = R
		goto d
	}
	gz = int32(*(*int16)(unsafe.Add(a, uint32(dR<<1)+uint32(_consts[119]))))
	bH = gz * 24
	gA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[120])))
	if bE != gA {
		g = R
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[121])))
	if bF != gB {
		g = R
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[122])))
	if bG != gC {
		g = R
		goto d
	}
	g = bH + 17279052
d:
	if g == 0 {
		f = aq
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(dS&7-3) < 4294967294 {
		f = aq
		goto a
	}
	dT = g + 4
	gD = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gD != d {
		goto aM
	}
	cl = dS
	aT = aq
aN:
	if cl&6 == 0 {
		f = aT
		goto a
	}
	dV = g + 8
	gG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if gG != d {
		goto aO
	}
	cn = cl
	aU = aT
aP:
	if uint32(cn&7) < 3 {
		f = aU
		goto a
	}
	dX = g + 12
	gJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	if gJ != d {
		goto aQ
	}
	cp = cn
	aV = aU
aR:
	if cp&4 == 0 {
		f = aV
		goto a
	}
	dZ = g + 16
	gM = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if gM != d {
		goto aS
	}
	cr = cp
	aW = aV
aT:
	if uint32(cr&7) < 5 {
		f = aW
		goto a
	}
	d1 = g + 20
	gP = *(*int32)(unsafe.Add(a, uint32(d1)))
	if gP != d {
		goto aU
	}
	ct = cr
	aX = aW
aV:
	d3 = 6
	if ct&d3 != d3 {
		f = aX
		goto a
	}
	d4 = g + 24
	gS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if gS != d {
		goto aW
	}
	aY = aX
	d6 = ct
aX:
	d7 = 7
	if d6&d7 != d7 {
		f = aY
		goto a
	}
	d8 = g + 28
	gV = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d == gV {
		f = aY
		goto a
	}
	cv = b + aY*20
	*(*int32)(unsafe.Add(a, uint32(cv))) = e
	d9 = 1
	*(*int32)(unsafe.Add(a, uint32(cv+4))) = d9
	gW = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cv+8))) = gW
	f = aY + d9
	goto a
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = dG
	cc = D
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < dH {
		goto a0
	}
	ch = cb
a1:
	dP = cc + 1
	if dP != bo {
		cb = ch
		cc = dP
		goto aZ
	}
	aq = ch
	goto p
aq:
	if 0 < bo {
		goto aY
	}
	aq = 0
	goto p
ar:
	B = 0
	goto av
at:
	bq = i + 36
	H = b + aO*20
	di = 0
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	dj = 8
	*(*int32)(unsafe.Add(a, uint32(H+dj))) = b0
	dk = 4
	b1 = 2
	*(*int32)(unsafe.Add(a, uint32(H+dk))) = b1
	*(*int32)(unsafe.Add(a, uint32(H+28))) = b0
	*(*int32)(unsafe.Add(a, uint32(H+24))) = b1
	*(*int32)(unsafe.Add(a, uint32(H+20))) = e
	gg = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(H+32))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(bq-dk)))
	*(*int32)(unsafe.Add(a, uint32(H+12))) = gh
	br = di - b1
	if bY-bp&2147483646 != br {
		bq = bq + dj
		H = H + 40
		di = br
		goto a2
	}
	dl = aO - br
	if bp&1 == 0 {
		bt = dl
		goto o
	}
	dm = 0 - br
	b2 = dl
	goto au
aw:
	b4 = b + B*20
	*(*int32)(unsafe.Add(a, uint32(b4))) = e
	*(*int32)(unsafe.Add(a, uint32(b4+8))) = ds
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(b4+4))) = dt
	aP = B + dt
	goto ax
ay:
	b5 = b + aP*20
	*(*int32)(unsafe.Add(a, uint32(b5))) = e
	*(*int32)(unsafe.Add(a, uint32(b5+8))) = du
	dv = 1
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = dv
	aQ = aP + dv
	goto az
aA:
	b6 = b + aQ*20
	*(*int32)(unsafe.Add(a, uint32(b6))) = e
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = dw
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = dx
	bw = aQ + dx
	goto aB
aC:
	b7 = b + bw*20
	*(*int32)(unsafe.Add(a, uint32(b7))) = e
	*(*int32)(unsafe.Add(a, uint32(b7+8))) = dy
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(b7+4))) = dz
	bx = bw + dz
	goto aD
aE:
	b8 = b + bx*20
	*(*int32)(unsafe.Add(a, uint32(b8))) = e
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = dA
	dB = 1
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = dB
	by = bx + dB
	goto aF
aG:
	b9 = b + by*20
	*(*int32)(unsafe.Add(a, uint32(b9))) = e
	*(*int32)(unsafe.Add(a, uint32(b9+8))) = dC
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(b9+4))) = dD
	bz = by + dD
	goto aH
a0:
	aR = cb
	cd = 0
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA <= 0 {
		bD = aR
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+32+cd<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+16+cc<<2)))
	if bA != 1 {
		goto a4
	}
	dN = 0
	cg = aR
a5:
	aS = b + cg*20
	*(*int32)(unsafe.Add(a, uint32(aS))) = e
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = ce
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = cf
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = 3
	gs = *(*int32)(unsafe.Add(a, uint32(i+48+dN<<2)))
	*(*int32)(unsafe.Add(a, uint32(aS+16))) = gs
	bD = cg + 1
q:
	dO = cd + 1
	if dH != dO {
		aR = bD
		cd = dO
		goto a3
	}
	ch = bD
	goto a1
a4:
	bB = i + 52
	w = b + aR*20
	dI = 0
a6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ce
	dJ = 8
	*(*int32)(unsafe.Add(a, uint32(w+dJ))) = cf
	dK = 4
	dL = 3
	*(*int32)(unsafe.Add(a, uint32(w+dK))) = dL
	*(*int32)(unsafe.Add(a, uint32(w+32))) = ce
	*(*int32)(unsafe.Add(a, uint32(w+28))) = cf
	*(*int32)(unsafe.Add(a, uint32(w+24))) = dL
	*(*int32)(unsafe.Add(a, uint32(w+20))) = e
	gq = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w+36))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(bB-dK)))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = gr
	bC = dI - 2
	if bC != dG-bA&2147483646 {
		bB = bB + dJ
		w = w + 40
		dI = bC
		goto a6
	}
	dM = aR - bC
	if bA&1 == 0 {
		bD = dM
		goto q
	}
	dN = 0 - bC
	cg = dM
	goto a5
aM:
	ck = b + aq*20
	*(*int32)(unsafe.Add(a, uint32(ck))) = e
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(ck+4))) = dU
	gE = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ck+8))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)))
	cl = gF
	aT = aq + dU
	goto aN
aO:
	cm = b + aT*20
	*(*int32)(unsafe.Add(a, uint32(cm))) = e
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(cm+4))) = dW
	gH = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(cm+8))) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = gI
	aU = aT + dW
	goto aP
aQ:
	co = b + aU*20
	*(*int32)(unsafe.Add(a, uint32(co))) = e
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(co+4))) = dY
	gK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(co+8))) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = gL
	aV = aU + dY
	goto aR
aS:
	cq = b + aV*20
	*(*int32)(unsafe.Add(a, uint32(cq))) = e
	d0 = 1
	*(*int32)(unsafe.Add(a, uint32(cq+4))) = d0
	gN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(cq+8))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = gO
	aW = aV + d0
	goto aT
aU:
	cs = b + aW*20
	*(*int32)(unsafe.Add(a, uint32(cs))) = e
	d2 = 1
	*(*int32)(unsafe.Add(a, uint32(cs+4))) = d2
	gQ = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(cs+8))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = gR
	aX = aW + d2
	goto aV
aW:
	cu = b + aX*20
	*(*int32)(unsafe.Add(a, uint32(cu))) = e
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(cu+4))) = d5
	gT = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(cu+8))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = aX + d5
	d6 = gU
	goto aX
l:
	ac = 0
	ad = a0
	ae = E
	af = a1
	goto f
R:
	m.StepsLeft = c - 1
	g9 = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ag, v, k)
	a = m.M
	c = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aw = l
		ax = e
		ay = bI
		az = cz
		aA = ag
		aB = d
		aC = A
		aD = as
		aE = at
		aF = 2
		goto i
	}
	r = g9
	goto S
T:
	ai = r
	bK = cz
	cA = as
	eh = at
	goto U
V:
	ei = hb
	goto W
X:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(Y == 3) != 0 {
		goto a7
	}
	ej = bK
a8:
	a3 = ej
	goto Y
a7:
	m.StepsLeft = c - 1
	hl = Fn3529(m, ag, v, k)
	a = m.M
	c = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		aw = l
		ax = e
		ay = ai
		az = bK
		aA = ag
		aB = d
		aC = A
		aD = cA
		aE = at
		aF = 3
		goto i
	}
	ej = hl
	goto a8
Z:
	T = e + a3
	if 7963 < uint32(A-97) {
		C = l
		K = e
		L = d
		goto c
	}
	if 7963 < uint32(ai-97) {
		C = l
		K = e
		L = d
		goto c
	}
	ek = 7
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(ek)%32)))+uint32(_consts[103]))))
	el = 127
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(A&el)+uint32(_consts[103]))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(ek)%32)))+uint32(_consts[103]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(ai&el)+uint32(_consts[103]))))
	cB = ho + (hp + (hq + hr)) + 3
	if 78 < uint32(cB) {
		C = l
		K = cB
		L = d
		goto c
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(cB<<1)+uint32(_consts[104]))))
	if U < 0 {
		C = l
		K = U
		L = d
		goto c
	}
	J = U & 65535 * 20
	aj = J + 17277856
	hs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	if A != hs {
		C = l
		K = U
		L = aj
		goto c
	}
	if aj == -8 {
		C = l
		K = U
		L = aj
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	if ht != ai {
		C = l
		K = U
		L = aj
		goto c
	}
	cC = b + l*20
	*(*int32)(unsafe.Add(a, uint32(cC))) = T
	hu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(cC+8))) = hu
	em = 1
	*(*int32)(unsafe.Add(a, uint32(cC+4))) = em
	en = l + em
	eW = int64(1) << (uint(base.I64_extend_i32_u(U)) % 64)
	if eW&540431957423390527 != 0 {
		goto a9
	}
	cD = b + en*20
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	hv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = hv
	*(*int32)(unsafe.Add(a, uint32(cD+4))) = 1
	cE = l + 2
	if eW&36028794880032960 != 0 {
		goto ba
	}
	eo = 20
	cF = b + cE*eo
	*(*int32)(unsafe.Add(a, uint32(cF))) = T
	hw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = hw
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(cF+4))) = a4
	s = b + l*eo
	hx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(s+128))) = hx
	*(*int32)(unsafe.Add(a, uint32(s+124))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+120))) = T
	hy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(s+108))) = hy
	*(*int32)(unsafe.Add(a, uint32(s+104))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+100))) = T
	hz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(s+88))) = hz
	*(*int32)(unsafe.Add(a, uint32(s+84))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+80))) = T
	hA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(s+68))) = hA
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = a4
	*(*int32)(unsafe.Add(a, uint32(s+60))) = T
	C = l + 7
	K = s
	L = aj
c:
	ep = a3 + ag
	if uint32(v) <= uint32(ep) {
		f = C
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	o = C
	cG = K
	a5 = ep
	au = hB
	cH = L
	bL = T
	goto aa
a9:
	C = en
	K = U
	L = aj
	goto c
ba:
	C = cE
	K = cE
	L = aj
	goto c
ab:
	m.StepsLeft = c - 1
	hD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, a5, v, k)
	a = m.M
	c = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		aw = o
		ax = cG
		ay = a5
		az = a3
		aA = au
		aB = cH
		aC = A
		aD = bL
		aE = at
		aF = 4
		goto i
	}
	t = hD
	goto ac
ad:
	bM = t
	er = au
	es = A
	et = au
	goto ae
af:
	eu = hF
	goto ag
ah:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(Y == 5) != 0 {
		goto bb
	}
	ev = bM
bc:
	ew = ev
	goto ai
bb:
	m.StepsLeft = c - 1
	hP = Fn3529(m, a5, v, k)
	a = m.M
	c = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		aw = o
		ax = bM
		ay = a5
		az = a3
		aA = er
		aB = cH
		aC = es
		aD = bL
		aE = at
		aF = 5
		goto i
	}
	ev = hP
	goto bc
aj:
	V = 0
	bN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if 867 < uint32(bN-102) {
		h = V
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if 867 < uint32(bO-102) {
		h = V
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if 867 < uint32(bP-102) {
		h = V
		goto e
	}
	cL = 7
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(cL)%32)))+uint32(_consts[118]))))
	cM = 127
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bN&cM)+uint32(_consts[118]))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(cL)%32)))+uint32(_consts[118]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bO&cM)+uint32(_consts[118]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bP&cM)+uint32(_consts[118]))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(cL)%32)))+uint32(_consts[118]))))
	ex = hS + (hT + (hU + (hV + (hW + hX))))
	if 25 < uint32(ex) {
		h = V
		goto e
	}
	ey = ex + 21
	if int64(1)<<(uint(base.I64_extend_i32_u(ey))%64)&106102737862656 == 0 {
		h = V
		goto e
	}
	hY = int32(*(*int16)(unsafe.Add(a, uint32(ey<<1)+uint32(_consts[119]))))
	bQ = hY * 24
	hZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	if bN != hZ {
		h = V
		goto e
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[121])))
	if bO != h0 {
		h = V
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[122])))
	if bP != h1 {
		h = V
		goto e
	}
	h = bQ + 17279052
e:
	if h == 0 {
		f = o
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h2&7-3) < 4294967294 {
		f = o
		goto a
	}
	cN = b + o*20
	an = ew + bL
	*(*int32)(unsafe.Add(a, uint32(cN))) = an
	ez = 4
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(cN+ez))) = eA
	h3 = *(*int32)(unsafe.Add(a, uint32(h+ez)))
	*(*int32)(unsafe.Add(a, uint32(cN+8))) = h3
	eB = o + eA
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h4&6 == 0 {
		goto bd
	}
	cO = b + eB*20
	*(*int32)(unsafe.Add(a, uint32(cO))) = an
	*(*int32)(unsafe.Add(a, uint32(cO+4))) = 1
	eC = 8
	h5 = *(*int32)(unsafe.Add(a, uint32(h+eC)))
	*(*int32)(unsafe.Add(a, uint32(cO+eC))) = h5
	eD = o + 2
	h6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(h6&7) < 3 {
		goto be
	}
	cP = b + eD*20
	*(*int32)(unsafe.Add(a, uint32(cP))) = an
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(cP+eE))) = 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cP+8))) = h7
	eF = o + 3
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h8&eE == 0 {
		goto bf
	}
	cQ = b + eF*20
	*(*int32)(unsafe.Add(a, uint32(cQ))) = an
	eG = 4
	*(*int32)(unsafe.Add(a, uint32(cQ+eG))) = 1
	h9 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cQ+8))) = h9
	eH = o + eG
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ia&7) < 5 {
		goto bg
	}
	eI = 20
	cR = b + eH*eI
	*(*int32)(unsafe.Add(a, uint32(cR))) = an
	*(*int32)(unsafe.Add(a, uint32(cR+4))) = 1
	ib = *(*int32)(unsafe.Add(a, uint32(h+eI)))
	*(*int32)(unsafe.Add(a, uint32(cR+8))) = ib
	eJ = o + 5
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	eK = 6
	if ic&eK != eK {
		goto bh
	}
	cS = b + eJ*20
	*(*int32)(unsafe.Add(a, uint32(cS))) = an
	*(*int32)(unsafe.Add(a, uint32(cS+4))) = 1
	id = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(cS+8))) = id
	eL = o + 6
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	eM = 7
	if ie&eM != eM {
		goto bi
	}
	cT = b + eL*20
	*(*int32)(unsafe.Add(a, uint32(cT))) = an
	*(*int32)(unsafe.Add(a, uint32(cT+4))) = 1
	ig = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(cT+8))) = ig
	eN = o + 7
	goto ak
bd:
	f = eB
	goto a
be:
	f = eD
	goto a
bf:
	f = eF
	goto a
bg:
	f = eH
	goto a
bh:
	f = eJ
	goto a
bi:
	f = eL
	goto a
al:
	m.G0 = i - -64
	eO = aH
	eP = a8
	eQ = a9
	eR = ba
	eS = bb
	eT = f
	goto m
x:
	m.StepsLeft = c
	return eU
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ug, uh, ui, uj, uk, K, ul, um, un, uo, up, uq, ur, us, ut int32
	var j, J, aQ, k5, k6, k7, k8, k9, la, uu, uv, uw, ux, uy, uz, uA int32
	var cV, uB, uC, a2, eT, lb, lc, eU, c, eV, H, f, uD, uE, uF, uG int32
	var ld, le, lf, eW, aR, eX, a3, lg, eY, lh, li, cW, cX, lj, lk, uH int32
	var cY, cZ, c0, uI, uJ, c1, c2, uK, ll, lm, uL, uM, uN, uO, uP, a4 int32
	var uQ, uR, uS, uT, a5, c3, ln, eZ, uU, uV, uW, uX, uY, uZ, u0, lo int32
	var u1, u2, aS, an, u3, lp, u4, u5, u6, u7, u8, u9, va, vb, vc, vd int32
	var ve, a6, vf, vg, vh, lq, vi, a7, vj, lr, vk, ls, e0, c4, c5, e1 int32
	var e2, vl, lt, vm, vn, vo, vp, vq, c6, vr, vs, vt, vu, e3, e4, c7 int32
	var lu, vv, vw, vx, vy, vz, vA, vB, lv, vC, vD, e5, e6, vE, lw, vF int32
	var vG, vH, vI, vJ, e7, vK, vL, vM, e8, e9, fa, vN, vO, vP, vQ, vR int32
	var vS, vT, vU, lx, vV, vW, vX, vY, vZ, v0, v1, v2, v3, fb, v4, v5 int32
	var v6, v7, v8, v9, wa, wb, wc, wd, we, c8, wf, wg, wh, ly, wi, lz int32
	var lA, i, fc, wj, h, fd, lB, fe, lC, ff, lD, fg, lE, fh, lF, fi int32
	var lG, fj, lH, fk, lI, fl, lJ, fm, lK, fn, lL, fo, lM, fp, lN, fq int32
	var lO, fr, lP, fs, e, ft, lQ, k, wk, a8, c9, lR, lS, lT, fu, a9 int32
	var wl, wm, fv, lU, fw, lV, lW, lX, lY, lZ, l3, l4, l5, l6, da, fx int32
	var ba, fy, ao, fz, l7, fA, db, fB, bb, fC, N, fD, dc, fE, l8, fF int32
	var wn, wo, l9, ma, mb, mc, md, me, fG, mf, fH, d, fI, mg, bc, l int32
	var wp, bd, dd, mh, mi, mj, fJ, be, wq, wr, fK, mk, fL, ml, mm, mn int32
	var mo, mp, mq, mr, ms, mt, de, fM, bf, fN, ap, fO, mu, fP, df, fQ int32
	var bg, fR, O, fS, dg, fT, mv, fU, ws, wt, mw, mx, my, mz, fV, mA int32
	var fW, mB, bh, n, wu, bi, dh, mC, mD, mE, fX, bj, wv, ww, fY, mF int32
	var fZ, mG, mH, mI, mJ, mK, mL, mM, mN, mO, di, f0, bk, f1, aq, f2 int32
	var mP, f3, dj, f4, bl, f5, P, f6, dk, f7, mQ, f8, wx, wy, mR, mS int32
	var mT, mU, f9, dl, ga, mV, o, wz, bm, dm, mW, mX, mY, gb, bn, wA int32
	var wB, gc, mZ, gd, m0, m1, m2, m3, m4, m5, m6, m7, m8, dn, ge, bo int32
	var gf, ar, gg, m9, gh, do, gi, bp, gj, Q, gk, dp, gl, na, gm, wC int32
	var wD, nb, nc, nd, ne, nf, ng, gn, nh, gp, gq, ni, p, wE, bq, dq int32
	var nj, nk, nl, gr, br, wF, wG, gs, nm, gt, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, dr, gu, bs, gv, as, gw, nw, gx, ds, gy, bt, gz, R int32
	var gA, dt, gB, nx, gC, wH, wI, ny, nz, nA, nB, nC, nD, gD, nE, gE int32
	var gF, nF, bu, q, wJ, bv, du, nG, nH, nI, gG, bw, wK, wL, gH, nJ int32
	var gI, nK, nL, nM, nN, nO, nP, nQ, nR, nS, dv, gJ, bx, gK, at, gL int32
	var nT, gM, dw, gN, by, gO, S, gP, dx, gQ, nU, gR, wM, wN, nV, nW int32
	var nX, nY, gS, nZ, n0, bz, bA, gT, r, wO, bB, dy, n1, n2, n3, gU int32
	var bC, wP, wQ, gV, n4, gW, n5, n6, n7, n8, n9, oa, ob, oc, od, dz int32
	var gX, bD, gY, au, gZ, oe, g0, dA, g1, bE, g2, T, g3, dB, g4, of int32
	var g5, wR, wS, og, oh, oi, oj, ok, g6, ol, g7, aT, g8, om, bF, s int32
	var wT, bG, dC, on, oo, op, g9, bH, wU, wV, ha, oq, hb, or, os, ot int32
	var ou, ov, ow, ox, oy, oz, dD, hc, bI, hd, av, he, oA, hf, dE, hg int32
	var bJ, hh, U, hi, dF, hj, oB, hk, wW, wX, oC, oD, oE, oF, hl, oG int32
	var hm, V, bK, hn, t, wY, bL, dG, oH, oI, oJ, ho, bM, wZ, w0, hp int32
	var oK, hq, oL, oM, oN, oO, oP, oQ, oR, oS, oT, dH, hr, bN, hs, aw int32
	var ht, oU, hu, dI, hv, bO, hw, W, hx, dJ, hy, oV, hz, w1, w2, oW int32
	var oX, oY, oZ, o0, hA, o1, bP, u, w3, bQ, dK, o2, o3, o4, hB, bR int32
	var w4, w5, hC, o5, hD, o6, o7, o8, o9, pa, pb, pc, pd, pe, dL, hE int32
	var bS, hF, ax, hG, pf, hH, dM, hI, bT, hJ, X, hK, dN, hL, pg, hM int32
	var w6, w7, ph, pi, pj, pk, hN, dO, hO, pl, v, w8, bU, dP, pm, pn int32
	var po, hP, bV, w9, xa, hQ, pp, hR, pq, pr, ps, pt, pu, pv, pw, px int32
	var py, dQ, hS, bW, hT, ay, hU, pz, hV, dR, hW, bX, hX, Y, hY, dS int32
	var hZ, pA, h0, xb, xc, pB, pC, pD, pE, pF, pG, h1, pH, h2, pI, pJ int32
	var h3, pK, bY, w, xd, bZ, dT, pL, pM, pN, h4, b0, xe, xf, h5, pO int32
	var h6, pP, pQ, pR, pS, pT, pU, pV, pW, pX, dU, h7, b1, h8, az, h9 int32
	var pY, ia, dV, ib, b2, ic, Z, id, dW, ie, pZ, ig, xg, xh, p0, p1 int32
	var p2, p3, ih, dX, ii, p4, x, xi, b3, dY, p5, p6, p7, ij, b4, xj int32
	var xk, ik, p8, il, p9, qa, qb, qc, qd, qe, qf, qg, qh, dZ, im, b5 int32
	var in, aA, io, qi, ip, d0, iq, b6, ir, aa, is, d1, it, qj, iu, xl int32
	var xm, qk, ql, qm, qn, qo, qp, iv, qq, iw, qr, xn, qs, ix, qt, b7 int32
	var y, xo, b8, d2, qu, qv, qw, iy, b9, xp, xq, iz, qx, iA, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, d3, iB, ca, iC, aB, iD, qH, iE, d4 int32
	var iF, cb, iG, ab, iH, d5, iI, qI, iJ, xr, xs, qJ, qK, qL, qM, iK int32
	var qN, iL, qO, iM, cc, qP, qQ, cd, aU, iN, z, xt, ce, d6, qR, qS int32
	var qT, iO, cf, xu, xv, iP, qU, iQ, qV, qW, qX, qY, qZ, q0, q1, q2 int32
	var q3, d7, iR, cg, iS, aC, iT, q4, iU, d8, iV, ch, iW, ac, iX, d9 int32
	var iY, q5, iZ, xw, xx, q6, q7, q8, q9, i0, ea, i1, ra, aD, eb, rb int32
	var aE, A, xy, ci, ec, rc, rd, re, i2, cj, xz, xA, i3, rf, i4, rg int32
	var rh, ri, rj, rk, rl, rm, rn, ro, ed, i5, ck, i6, aF, i7, rp, i8 int32
	var ee, i9, cl, ja, ad, jb, ef, jc, rq, jd, xB, xC, rr, rs, rt, ru int32
	var eg, eh, je, aV, xD, jf, cm, cn, B, xE, co, ei, rv, rw, rx, jg int32
	var cp, xF, xG, jh, ry, ji, rz, rA, rB, rC, rD, rE, rF, rG, rH, ej int32
	var jj, cq, jk, aG, jl, rI, jm, ek, jn, cr, jo, ae, jp, el, jq, rJ int32
	var jr, xH, xI, rK, rL, rM, rN, js, jt, rO, aW, xJ, rP, cs, aX, ju int32
	var C, xK, ct, em, rQ, rR, rS, jv, cu, xL, xM, jw, rT, jx, rU, rV int32
	var rW, rX, rY, rZ, r0, r1, r2, en, jy, cv, jz, aH, jA, r3, jB, eo int32
	var jC, cw, jD, af, jE, ep, jF, r4, jG, xN, xO, r5, r6, r7, r8, jH int32
	var eq, jI, r9, jJ, sa, aY, jK, cx, cy, D, xP, cz, er, sb, sc, sd int32
	var jL, cA, xQ, xR, jM, se, jN, sf, sg, sh, si, sj, sk, sl, sm, sn int32
	var es, jO, cB, jP, aI, jQ, so, jR, et, jS, cC, jT, ag, jU, eu, jV int32
	var sp, jW, xS, xT, sq, sr, ss, st, jX, jY, su, aJ, aZ, a0, ev, E int32
	var xU, cD, ew, sv, sw, sx, jZ, cE, xV, xW, j0, sy, j1, sz, sA, sB int32
	var sC, sD, sE, sF, sG, sH, ex, j2, cF, j3, aK, j4, sI, j5, ey, j6 int32
	var cG, j7, ah, j8, ez, j9, sJ, ka, xX, xY, sK, sL, sM, sN, kb, eA int32
	var cH, sO, cI, a1, kc, F, xZ, cJ, eB, sP, sQ, sR, kd, cK, x0, x1 int32
	var ke, sS, kf, sT, sU, sV, sW, sX, sY, sZ, s0, s1, eC, kg, cL, kh int32
	var aL, ki, s2, kj, eD, kk, cM, kl, ai, km, eE, kn, s3, ko, x2, x3 int32
	var s4, s5, s6, s7, kp, eF, kq, s8, kr, s9, aj, ks, cN, aM, G, x4 int32
	var cO, eG, ta, tb, tc, kt, cP, x5, x6, ku, td, kv, te, tf, tg, th int32
	var ti, tj, tk, tl, tm, eH, kw, cQ, kx, aN, ky, tn, kz, eI, kA, cR int32
	var kB, ak, kC, eJ, kD, to, kE, x7, x8, tp, tq, tr, ts, kF, cS, eK int32
	var al, aO, aP, tt, tu, tv, kG, eL, x9, tw, ya, yb, yc, yd, ye, eM int32
	var yf, yg, yh, yi, kH, kI, cT, tx, yj, yk, yl, ym, yn, yo, yp, ty int32
	var yq, yr, kJ, kK, ys, tz, yt, yu, yv, yw, yx, kL, yy, yz, yA, eN int32
	var kM, kN, yB, yC, yD, yE, yF, yG, yH, yI, tA, yJ, yK, tB, yL, yM int32
	var yN, yO, yP, yQ, yR, kO, yS, yT, yU, tC, yV, tD, yW, yX, yY, yZ int32
	var y0, y1, y2, eO, y3, y4, y5, tE, y6, tF, y7, kP, cU, eP, tG, y8 int32
	var kQ, tH, tI, y9, za, tJ, kR, zb, zc, zd, tK, ze, zf, tL, tM, eQ int32
	var zg, tN, zh, tO, tP, zi, zj, tQ, g, zk, kS, kT, kU, kV, kW, kX int32
	var kY, zl, zm, zn, zo, zp, zq, L, zr, zs, zt int32
	var tR, zu, kZ, zv, tS, I, zw, k0, eR, k1, zx, eS, zy, k2, tT, tU int64
	var zz, zA, zB, zC, tV, tW, tX, k3, zD, zE, zF, zG, tY, tZ, k4, t0 int64
	var t1, zH, zI, zJ, zK, t2, t3, zL, zM, zN, zO, t4, t5, t6, zP, zQ int64
	var zR, zS, t7, t8, t9, ua, zT, zU, zV, zW, ub, uc, zX, zY, zZ, z0 int64
	var ud, ue, uf int64
	_ = vV
	am = 0
	ug = m.G1
	if ug == 2 {
		goto z
	}
	j = l0
	J = l1
	aQ = l2
	k5 = am
	k6 = am
	k7 = am
	k8 = am
	k9 = am
	la = am
A:
	uu = m.G1
	if uu == 2 {
		goto B
	}
	cV = am
C:
	uB = m.G1
	if uB == 0 {
		goto D
	}
	c = k5
	eV = k6
	H = k7
	f = k9
E:
	uD = m.G1
	if uD == 0 {
		goto F
	}
	cY = eV
	cZ = k8
	c0 = la
G:
	uI = m.G1
	if uI == 0 {
		goto H
	}
	c1 = J
	c2 = cY
I:
	uK = m.G1
	ll = 0
	if base.B2i32(uK == ll)|base.B2i32(cV == ll) != 0 {
		goto J
	}
	a7 = c1
K:
	vj = m.G1
	if vj == 0 {
		goto L
	}
	c4 = a7
	c5 = c2
	e1 = cZ
	e2 = c0
M:
	vl = m.G1
	if base.B2i32(vl == 0)|base.B2i32(cV == 1) != 0 {
		goto N
	}
O:
	lz = c4
	lA = c5
	i = e1
	fc = e2
P:
	wj = m.G1
	if wj == 0 {
		goto Q
	}
	tu = j
	tv = lz
	kG = lA
	eL = H
R:
	x9 = m.G1
	if base.B2i32(x9 == 0)|base.B2i32(cV == 2) != 0 {
		goto S
	}
	tF = kG
T:
	y7 = m.G1
	if y7 == 0 {
		goto U
	}
	tQ = eL
V:
	g = tQ
a:
	zk = m.G1
	if zk == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	uh = m.G2
	ui = m.G2
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(uh))) = uj - 36
	uk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = *(*int32)(unsafe.Add(a, uint32(K)))
	um = *(*int32)(unsafe.Add(a, uint32(K)+8))
	un = *(*int32)(unsafe.Add(a, uint32(K)+12))
	uo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	up = *(*int32)(unsafe.Add(a, uint32(K)+20))
	uq = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ur = *(*int32)(unsafe.Add(a, uint32(K)+28))
	us = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ut = *(*int32)(unsafe.Add(a, uint32(K)+4))
	j = ul
	J = ut
	aQ = um
	k5 = un
	k6 = uo
	k7 = up
	k8 = uq
	k9 = ur
	la = us
	goto A
h:
	zl = m.G2
	zm = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zm))) = kY
	zn = m.G2
	zo = m.G2
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	*(*int32)(unsafe.Add(a, uint32(zn))) = zp + 4
	zq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(zq)))
	*(*int32)(unsafe.Add(a, uint32(L))) = kS
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = kT
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = kU
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = kV
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = kW
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = kX
	zr = m.G2
	zs = m.G2
	zt = *(*int32)(unsafe.Add(a, uint32(zs)))
	*(*int32)(unsafe.Add(a, uint32(zr))) = zt + 36
	m.StepsLeft = b
	return 0
B:
	uv = m.G2
	uw = m.G2
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	*(*int32)(unsafe.Add(a, uint32(uv))) = ux - 4
	uy = m.G2
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	cV = uA
	goto C
D:
	uC = m.G0
	a2 = uC - 272
	m.G0 = a2
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(a2)+48)) = eT
	tR = 0
	*(*int64)(unsafe.Add(a, uint32(a2)+40)) = tR
	*(*int64)(unsafe.Add(a, uint32(a2)+32)) = tR
	lb = 257
	m.StepsLeft = b - 1
	lc = Fn6036(m, j, eT, lb)
	a = m.M
	b = m.StepsLeft
	if lc != 0 {
		goto X
	}
	eU = lb
Y:
	c = a2
	eV = base.B2i32(256 < uint32(eU))
	H = eT
	f = eU
	goto E
X:
	eU = lc - j
	goto Y
F:
	if eV != 0 {
		g = H
		goto a
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uE != 36 {
		g = H
		goto a
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if uF != 53 {
		g = H
		goto a
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if uG != 36 {
		g = H
		goto a
	}
	ld = J + 3
	le = 16886959
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	if lf == 0 {
		goto Z
	}
	eW = J + 4
	aR = le
	eX = 6
	a3 = lf
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if a3 != lg {
		cW = aR
		cX = a3
		goto i
	}
	if lg == 0 {
		cW = aR
		cX = a3
		goto i
	}
	if eX == 0 {
		cW = aR
		cX = a3
		goto i
	}
	eY = 1
	lh = aR + eY
	li = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if li != 0 {
		eW = eW + eY
		aR = lh
		eX = eX - eY
		a3 = li
		goto aa
	}
	cW = lh
	cX = 0
i:
	lj = cW
	lk = cX
ab:
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(lj))))
	cY = lk - uH
	cZ = ld
	c0 = 5000
	goto G
Z:
	lj = le
	lk = 0
	goto ab
H:
	if cY != 0 {
		lz = J
		lA = cY
		i = cZ
		fc = c0
		goto P
	}
	uJ = int32(*(*int8)(unsafe.Add(a, uint32(J)+10)))
	if 9 < uint32(uJ-48) {
		g = H
		goto a
	}
	c1 = c + 168
	c2 = J + 10
	goto I
J:
	lm = 0
	uL = m.G1
	if uL == 2 {
		goto ac
	}
	a5 = c2
	c3 = c1
	ln = lm
	eZ = 10
	kZ = 0
ad:
	uU = m.G1
	if uU == 2 {
		goto ae
	}
	lo = lm
af:
	u1 = m.G1
	if u1 == 0 {
		goto ag
	}
	an = ln
ah:
	u3 = m.G1
	lp = 0
	if base.B2i32(u3 == lp)|base.B2i32(lo == lp) != 0 {
		goto ai
	}
	tS = kZ
aj:
	u5 = m.G1
	if u5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	vi = m.G1
	if vi == 1 {
		kS = j
		kT = c1
		kU = c2
		kV = H
		kW = cZ
		kX = c0
		kY = 0
		goto h
	}
	a7 = lq
	goto K
ac:
	uM = m.G2
	uN = m.G2
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO - 24
	uP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	uR = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	uS = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	zu = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	uT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = uQ
	c3 = uT
	ln = uS
	eZ = uR
	kZ = zu
	goto ad
al:
	u9 = m.G2
	va = *(*int32)(unsafe.Add(a, uint32(u9)))
	*(*int32)(unsafe.Add(a, uint32(va))) = 0
	vb = m.G2
	vc = m.G2
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = vd + 4
	ve = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = an
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = kZ
	vf = m.G2
	vg = m.G2
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	*(*int32)(unsafe.Add(a, uint32(vf))) = vh + 24
	lq = 0
	goto o
ae:
	uV = m.G2
	uW = m.G2
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	*(*int32)(unsafe.Add(a, uint32(uV))) = uX - 4
	uY = m.G2
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)))
	lo = u0
	goto af
ag:
	u2 = m.G0
	aS = u2 - 112
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+40)) = a5
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = -1
	m.StepsLeft = b - 1
	Fn5943(m, aS, 0)
	a = m.M
	b = m.StepsLeft
	an = aS
	goto ah
ai:
	m.StepsLeft = b - 1
	zv = Fn6032(m, an, eZ, 4294967295)
	a = m.M
	b = m.StepsLeft
	u4 = m.G1
	if u4 == 1 {
		goto al
	}
	tS = zv
	goto aj
ak:
	if c3 != 0 {
		goto am
	}
an:
	m.G0 = an + 112
	lq = base.I32_wrap_i64(tS)
	goto o
am:
	u6 = *(*int32)(unsafe.Add(a, uint32(an)+96))
	u7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	u8 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	*(*int32)(unsafe.Add(a, uint32(c3))) = u6 + (u7 - u8 + a5)
	goto an
L:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+168))
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(lr))))
	if vk != 36 {
		g = H
		goto a
	}
	ls = 1000
	if uint32(ls) <= uint32(a7) {
		goto ao
	}
	e0 = ls
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e0
	c4 = c + 16
	c5 = c + 32
	e1 = lr + 1
	e2 = e0
	goto M
ao:
	if 9999999 < uint32(a7) {
		g = H
		goto a
	}
	e0 = a7
	goto ap
N:
	lt = 0
	vm = m.G1
	if vm == 2 {
		goto aq
	}
	e3 = c5
	e4 = 16911656
	c7 = c4
	lu = lt
ar:
	vv = m.G1
	if vv == 2 {
		goto as
	}
	lv = lt
at:
	vC = m.G1
	if vC == 0 {
		goto au
	}
	e6 = lu
av:
	vE = m.G1
	lw = 0
	if base.B2i32(vE == lw)|base.B2i32(lv == lw) != 0 {
		goto aw
	}
ax:
	v8 = m.G1
	if v8 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ly = 1
	wi = m.G1
	if wi == ly {
		kS = j
		kT = c4
		kU = c5
		kV = H
		kW = e1
		kX = e2
		kY = ly
		goto h
	}
	goto O
aq:
	vn = m.G2
	vo = m.G2
	vp = *(*int32)(unsafe.Add(a, uint32(vo)))
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp - 16
	vq = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(vq)))
	vr = *(*int32)(unsafe.Add(a, uint32(c6)))
	vs = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	vt = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	e3 = vr
	e4 = vs
	c7 = vt
	lu = vu
	goto ar
az:
	v9 = m.G2
	wa = *(*int32)(unsafe.Add(a, uint32(v9)))
	*(*int32)(unsafe.Add(a, uint32(wa))) = 0
	wb = m.G2
	wc = m.G2
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	*(*int32)(unsafe.Add(a, uint32(wb))) = wd + 4
	we = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(we)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = e3
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = e6
	wf = m.G2
	wg = m.G2
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	*(*int32)(unsafe.Add(a, uint32(wf))) = wh + 16
	goto p
as:
	vw = m.G2
	vx = m.G2
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	*(*int32)(unsafe.Add(a, uint32(vw))) = vy - 4
	vz = m.G2
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)))
	lv = vB
	goto at
au:
	vD = m.G0
	e5 = vD - 16
	m.G0 = e5
	*(*int32)(unsafe.Add(a, uint32(e5)+12)) = c7
	e6 = e5
	goto av
aw:
	vF = m.G1
	if vF == 2 {
		goto aA
	}
	e8 = e3
	e9 = c7
	fa = e4
aB:
	vN = m.G1
	vO = m.G1
	if vO == 2 {
		goto aC
	}
	lx = 0
aD:
	if base.B2i32(vN == 0)|base.B2i32(lx == 0) != 0 {
		goto aE
	}
aF:
	vX = m.G1
	if vX == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	v7 = m.G1
	if v7 == 1 {
		goto az
	}
	goto ax
aA:
	vG = m.G2
	vH = m.G2
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = vI - 12
	vJ = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	vK = *(*int32)(unsafe.Add(a, uint32(e7)))
	vL = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	e8 = vK
	e9 = vM
	fa = vL
	goto aB
aG:
	vY = m.G2
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	*(*int32)(unsafe.Add(a, uint32(vZ))) = 0
	v0 = m.G2
	v1 = m.G2
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	*(*int32)(unsafe.Add(a, uint32(v0))) = v2 + 4
	v3 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(v3)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = e8
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(fb)+8)) = e9
	v4 = m.G2
	v5 = m.G2
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)))
	*(*int32)(unsafe.Add(a, uint32(v4))) = v6 + 12
	goto q
aC:
	vP = m.G2
	vQ = m.G2
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	*(*int32)(unsafe.Add(a, uint32(vP))) = vR - 4
	vS = m.G2
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	lx = vU
	goto aD
aE:
	m.StepsLeft = b - 1
	vV = Fn6024(m, e8, 2147483647, fa, e9)
	a = m.M
	b = m.StepsLeft
	vW = m.G1
	if vW == 1 {
		goto aG
	}
	goto aF
ay:
	m.G0 = e6 + 16
	goto p
Q:
	h = 0
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch fd {
	case 0:
		e = h
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aH
	case 10:
		g = h
		goto a
	default:
	}
	if fd == 36 {
		e = h
		goto b
	}
	if fd == 58 {
		g = h
		goto a
	}
aH:
	lB = 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch fe {
	case 0:
		e = lB
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aI
	case 10:
		g = h
		goto a
	default:
	}
	if fe == 36 {
		e = lB
		goto b
	}
	if fe == 58 {
		g = h
		goto a
	}
aI:
	lC = 2
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	switch ff {
	case 0:
		e = lC
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aJ
	case 10:
		g = h
		goto a
	default:
	}
	if ff == 36 {
		e = lC
		goto b
	}
	if ff == 58 {
		g = h
		goto a
	}
aJ:
	lD = 3
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	switch fg {
	case 0:
		e = lD
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aK
	case 10:
		g = h
		goto a
	default:
	}
	if fg == 36 {
		e = lD
		goto b
	}
	if fg == 58 {
		g = h
		goto a
	}
aK:
	lE = 4
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch fh {
	case 0:
		e = lE
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aL
	case 10:
		g = h
		goto a
	default:
	}
	if fh == 36 {
		e = lE
		goto b
	}
	if fh == 58 {
		g = h
		goto a
	}
aL:
	lF = 5
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	switch fi {
	case 0:
		e = lF
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aM
	case 10:
		g = h
		goto a
	default:
	}
	if fi == 36 {
		e = lF
		goto b
	}
	if fi == 58 {
		g = h
		goto a
	}
aM:
	lG = 6
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	switch fj {
	case 0:
		e = lG
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aN
	case 10:
		g = h
		goto a
	default:
	}
	if fj == 36 {
		e = lG
		goto b
	}
	if fj == 58 {
		g = h
		goto a
	}
aN:
	lH = 7
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	switch fk {
	case 0:
		e = lH
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aO
	case 10:
		g = h
		goto a
	default:
	}
	if fk == 36 {
		e = lH
		goto b
	}
	if fk == 58 {
		g = h
		goto a
	}
aO:
	lI = 8
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch fl {
	case 0:
		e = lI
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aP
	case 10:
		g = h
		goto a
	default:
	}
	if fl == 36 {
		e = lI
		goto b
	}
	if fl == 58 {
		g = h
		goto a
	}
aP:
	lJ = 9
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	switch fm {
	case 0:
		e = lJ
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aQ
	case 10:
		g = h
		goto a
	default:
	}
	if fm == 36 {
		e = lJ
		goto b
	}
	if fm == 58 {
		g = h
		goto a
	}
aQ:
	lK = 10
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	switch fn {
	case 0:
		e = lK
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aR
	case 10:
		g = h
		goto a
	default:
	}
	if fn == 36 {
		e = lK
		goto b
	}
	if fn == 58 {
		g = h
		goto a
	}
aR:
	lL = 11
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	switch fo {
	case 0:
		e = lL
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aS
	case 10:
		g = h
		goto a
	default:
	}
	if fo == 36 {
		e = lL
		goto b
	}
	if fo == 58 {
		g = h
		goto a
	}
aS:
	lM = 12
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	switch fp {
	case 0:
		e = lM
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aT
	case 10:
		g = h
		goto a
	default:
	}
	if fp == 36 {
		e = lM
		goto b
	}
	if fp == 58 {
		g = h
		goto a
	}
aT:
	lN = 13
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	switch fq {
	case 0:
		e = lN
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aU
	case 10:
		g = h
		goto a
	default:
	}
	if fq == 36 {
		e = lN
		goto b
	}
	if fq == 58 {
		g = h
		goto a
	}
aU:
	lO = 14
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	switch fr {
	case 0:
		e = lO
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aV
	case 10:
		g = h
		goto a
	default:
	}
	if fr == 36 {
		e = lO
		goto b
	}
	if fr == 58 {
		g = h
		goto a
	}
aV:
	lP = 15
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	switch fs {
	case 0:
		e = lP
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto aW
	case 10:
		g = h
		goto a
	default:
	}
	if fs == 36 {
		e = lP
		goto b
	}
	if fs == 58 {
		g = h
		goto a
	}
aW:
	e = 16
b:
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	I = base.I64_extend_i32_u(f)
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = I
	if 64 <= uint32(f) {
		goto aX
	}
	mf = j
	fH = f
	k0 = I
aY:
	d = c + 208
	if fH != 0 {
		goto aZ
	}
a0:
	eR = base.I64_extend_i32_u(e)
	k1 = eR + k0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k1
	fI = base.I32_wrap_i64(k0) & 63
	if fI != 0 {
		goto a1
	}
	fV = e
	mA = i
a2:
	if fV != 0 {
		goto a3
	}
a4:
	zx = *(*int64)(unsafe.Add(a, uint32(c)+168))
	eS = zx
r:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = eS + I
	fW = base.I32_wrap_i64(eS) & 63
	if fW != 0 {
		goto a5
	}
	f9 = j
	dl = f
a6:
	if 64 <= uint32(dl) {
		goto a7
	}
	nh = f9
	gp = dl
a8:
	if gp == 0 {
		goto j
	}
	base.MemoryCopy(m, d, nh, gp)
j:
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = I
	if 64 <= uint32(f) {
		goto a9
	}
	nE = j
	gE = f
	k2 = I
ba:
	if gE != 0 {
		goto bb
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k2 + eR
	gF = base.I32_wrap_i64(k2) & 63
	if gF != 0 {
		goto bd
	}
	gS = e
	nZ = i
be:
	if gS == 0 {
		goto k
	}
	base.MemoryCopy(m, d, nZ, gS)
k:
	if 33 <= uint32(f) {
		goto bf
	}
	aT = f
	tW = I
bg:
	tX = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = tX + tW
	g8 = base.I32_wrap_i64(tX) & 63
	if g8 != 0 {
		goto bh
	}
	hl = aT
	oG = c + 128
bi:
	if hl == 0 {
		goto l
	}
	base.MemoryCopy(m, d, oG, hl)
l:
	if f != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
bk:
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c+96)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	qs = xn + 16
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tZ = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = eR + tZ
	ix = base.I32_wrap_i64(tZ) & 63
	if ix != 0 {
		goto bm
	}
	iK = e
	qN = i
bn:
	if iK == 0 {
		goto m
	}
	base.MemoryCopy(m, d, qN, iK)
m:
	iL = qs - 1
	if iL != 0 {
		qs = iL
		goto bl
	}
	k4 = base.I64_extend_i32_u(f-32) + 32
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c - -64)
	a = m.M
	b = m.StepsLeft
	qO = base.B2i32(uint32(f) < 33)
	iM = iL
	cc = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	qP = cc & 1
	if qP != 0 {
		goto bp
	}
	zL = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(d))) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = zO
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 32
	aV = iM
e:
	xD = base.I32_rem_u_s(cc, int32(3))
	if xD == 0 {
		aW = aV
		goto f
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = eR + t4
	jf = base.I32_wrap_i64(t4) & 63
	if jf == 0 {
		goto bq
	}
	cm = jf + d
	cn = 64 - jf
	if uint32(e) < uint32(cn) {
		goto br
	}
	if cn != 0 {
		goto bs
	}
bt:
	B = c + 168
	xE = m.G0
	co = xE - 256
	m.G0 = co
	ei = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rv = *(*int32)(unsafe.Add(a, uint32(d+ei)))
	rw = 16711935
	*(*int32)(unsafe.Add(a, uint32(ei+co))) = base.I32_rotr(rv&rw, int32(8)) | base.I32_rotr(rv, int32(24))&rw
	rx = ei + 4
	if rx != 64 {
		ei = rx
		goto bu
	}
	jg = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = jg + co
	xF = *(*int32)(unsafe.Add(a, uint32(cp)))
	xG = *(*int32)(unsafe.Add(a, uint32(cp+36)))
	jh = *(*int32)(unsafe.Add(a, uint32(cp+56)))
	ry = 4
	ji = *(*int32)(unsafe.Add(a, uint32(cp+ry)))
	*(*int32)(unsafe.Add(a, uint32(cp - -64))) = xF + (xG + (base.I32_rotl(jh, int32(15)) ^ base.I32_rotl(jh, int32(13)) ^ int32(uint32(jh)>>10))) + (base.I32_rotl(ji, int32(25)) ^ base.I32_rotl(ji, int32(14)) ^ int32(uint32(ji)>>3))
	rz = jg + ry
	if rz != 192 {
		jg = rz
		goto bv
	}
	rA = *(*int32)(unsafe.Add(a, uint32(B)+36))
	rB = *(*int32)(unsafe.Add(a, uint32(B)+32))
	rC = *(*int32)(unsafe.Add(a, uint32(B)+28))
	rD = *(*int32)(unsafe.Add(a, uint32(B)+24))
	rE = *(*int32)(unsafe.Add(a, uint32(B)+20))
	rF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	rG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	rH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	jj = 0
	jk = rG
	jl = rD
	jm = rA
	jn = rF
	jo = rB
	jp = rH
	jq = rC
	jr = rE
	ej = jj
	cq = jk
	aG = jl
	rI = jm
	ek = jn
	cr = jo
	ae = jp
	el = jq
	rJ = jr
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = *(*int32)(unsafe.Add(a, uint32(ej+co)))
	xI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[123])))
	rK = xH + (xI + (rI + (base.I32_rotl(aG, int32(26)) ^ base.I32_rotl(aG, int32(21)) ^ base.I32_rotl(aG, int32(7))) + ((cr^el)&aG ^ cr)))
	rL = rK + (ek&(cq|ae) | ae&cq + (base.I32_rotl(ae, int32(30)) ^ base.I32_rotl(ae, int32(19)) ^ base.I32_rotl(ae, int32(10))))
	rM = rK + rJ
	rN = ej + 4
	if rN != 256 {
		jj = rN
		jk = ae
		jl = rM
		jm = cr
		jn = cq
		jo = el
		jp = rL
		jq = aG
		jr = ek
		ej = jj
		cq = jk
		aG = jl
		rI = jm
		ek = jn
		cr = jo
		ae = jp
		el = jq
		rJ = jr
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = cr + rA
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = el + rB
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = aG + rC
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = rM + rD
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ek + rE
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cq + rF
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ae + rG
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = rL + rH
	m.G0 = co + 256
	js = cm
	jt = e - cn
	rO = cn + (c - -64)
bx:
	if jt == 0 {
		aW = js
		goto f
	}
	base.MemoryCopy(m, d, rO, jt)
	aW = js
f:
	xJ = base.I32_rem_u_s(cc, int32(7))
	if xJ == 0 {
		aJ = aW
		goto g
	}
	if qO == 0 {
		goto by
	}
	sa = aW
	aY = f
	t8 = I
bz:
	t9 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t9 + t8
	jK = base.I32_wrap_i64(t9) & 63
	if jK != 0 {
		goto bA
	}
	jX = sa
	jY = aY
	su = c + 96
bB:
	if jY == 0 {
		aJ = jX
		goto g
	}
	base.MemoryCopy(m, d, su, jY)
	aJ = jX
g:
	if qP != 0 {
		goto bC
	}
	if qO == 0 {
		goto bD
	}
	s9 = aJ
	aj = f
	ue = I
bE:
	uf = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = uf + ue
	ks = base.I32_wrap_i64(uf) & 63
	if ks != 0 {
		goto bF
	}
	kF = s9
	cS = aj
	eK = c + 96
bG:
	if cS == 0 {
		al = kF
		aO = eK
		aP = cS
		goto c
	}
	base.MemoryCopy(m, d, eK, cS)
	al = kF
	aO = eK
	aP = cS
c:
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c+128)
	a = m.M
	b = m.StepsLeft
	tt = cc + 1
	if fc != tt {
		iM = al
		cc = tt
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	tu = al
	tv = aO
	kG = aP
	eL = -30
	goto R
aX:
	ft = j
	lQ = f
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c + 168
	wk = m.G0
	a8 = wk - 256
	m.G0 = a8
	c9 = 0
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ft+c9)))
	lS = 16711935
	*(*int32)(unsafe.Add(a, uint32(c9+a8))) = base.I32_rotr(lR&lS, int32(8)) | base.I32_rotr(lR, int32(24))&lS
	lT = c9 + 4
	if lT != 64 {
		c9 = lT
		goto bI
	}
	fu = 0
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = fu + a8
	wl = *(*int32)(unsafe.Add(a, uint32(a9)))
	wm = *(*int32)(unsafe.Add(a, uint32(a9+36)))
	fv = *(*int32)(unsafe.Add(a, uint32(a9+56)))
	lU = 4
	fw = *(*int32)(unsafe.Add(a, uint32(a9+lU)))
	*(*int32)(unsafe.Add(a, uint32(a9 - -64))) = wl + (wm + (base.I32_rotl(fv, int32(15)) ^ base.I32_rotl(fv, int32(13)) ^ int32(uint32(fv)>>10))) + (base.I32_rotl(fw, int32(25)) ^ base.I32_rotl(fw, int32(14)) ^ int32(uint32(fw)>>3))
	lV = fu + lU
	if lV != 192 {
		fu = lV
		goto bJ
	}
	lW = *(*int32)(unsafe.Add(a, uint32(k)+36))
	lX = *(*int32)(unsafe.Add(a, uint32(k)+32))
	lY = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	l4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fx = 0
	fy = l5
	fz = lZ
	fA = lW
	fB = l4
	fC = lX
	fD = l6
	fE = lY
	fF = l3
	da = fx
	ba = fy
	ao = fz
	l7 = fA
	db = fB
	bb = fC
	N = fD
	dc = fE
	l8 = fF
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = *(*int32)(unsafe.Add(a, uint32(da+a8)))
	wo = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[123])))
	l9 = wn + (wo + (l7 + (base.I32_rotl(ao, int32(26)) ^ base.I32_rotl(ao, int32(21)) ^ base.I32_rotl(ao, int32(7))) + ((bb^dc)&ao ^ bb)))
	ma = l9 + (db&(ba|N) | N&ba + (base.I32_rotl(N, int32(30)) ^ base.I32_rotl(N, int32(19)) ^ base.I32_rotl(N, int32(10))))
	mb = l9 + l8
	mc = da + 4
	if mc != 256 {
		fx = mc
		fy = N
		fz = mb
		fA = bb
		fB = ba
		fC = dc
		fD = ma
		fE = ao
		fF = db
		da = fx
		ba = fy
		ao = fz
		l7 = fA
		db = fB
		bb = fC
		N = fD
		dc = fE
		l8 = fF
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bb + lW
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dc + lX
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ao + lY
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = mb + lZ
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = db + l3
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ba + l4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N + l5
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ma + l6
	m.G0 = a8 + 256
	md = -64
	me = ft - md
	fG = lQ + md
	if 63 < uint32(fG) {
		ft = me
		lQ = fG
		goto bH
	}
	zw = *(*int64)(unsafe.Add(a, uint32(c)+168))
	mf = me
	fH = fG
	k0 = zw
	goto aY
aZ:
	base.MemoryCopy(m, d, mf, fH)
	goto a0
a1:
	mg = fI + d
	bc = 64 - fI
	if uint32(e) < uint32(bc) {
		goto bL
	}
	if bc != 0 {
		goto bM
	}
bN:
	l = c + 168
	wp = m.G0
	bd = wp - 256
	m.G0 = bd
	dd = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = *(*int32)(unsafe.Add(a, uint32(d+dd)))
	mi = 16711935
	*(*int32)(unsafe.Add(a, uint32(dd+bd))) = base.I32_rotr(mh&mi, int32(8)) | base.I32_rotr(mh, int32(24))&mi
	mj = dd + 4
	if mj != 64 {
		dd = mj
		goto bO
	}
	fJ = 0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = fJ + bd
	wq = *(*int32)(unsafe.Add(a, uint32(be)))
	wr = *(*int32)(unsafe.Add(a, uint32(be+36)))
	fK = *(*int32)(unsafe.Add(a, uint32(be+56)))
	mk = 4
	fL = *(*int32)(unsafe.Add(a, uint32(be+mk)))
	*(*int32)(unsafe.Add(a, uint32(be - -64))) = wq + (wr + (base.I32_rotl(fK, int32(15)) ^ base.I32_rotl(fK, int32(13)) ^ int32(uint32(fK)>>10))) + (base.I32_rotl(fL, int32(25)) ^ base.I32_rotl(fL, int32(14)) ^ int32(uint32(fL)>>3))
	ml = fJ + mk
	if ml != 192 {
		fJ = ml
		goto bP
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l)+36))
	mn = *(*int32)(unsafe.Add(a, uint32(l)+32))
	mo = *(*int32)(unsafe.Add(a, uint32(l)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mr = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(l)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fM = 0
	fN = ms
	fO = mp
	fP = mm
	fQ = mr
	fR = mn
	fS = mt
	fT = mo
	fU = mq
	de = fM
	bf = fN
	ap = fO
	mu = fP
	df = fQ
	bg = fR
	O = fS
	dg = fT
	mv = fU
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ws = *(*int32)(unsafe.Add(a, uint32(de+bd)))
	wt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[123])))
	mw = ws + (wt + (mu + (base.I32_rotl(ap, int32(26)) ^ base.I32_rotl(ap, int32(21)) ^ base.I32_rotl(ap, int32(7))) + ((bg^dg)&ap ^ bg)))
	mx = mw + (df&(bf|O) | O&bf + (base.I32_rotl(O, int32(30)) ^ base.I32_rotl(O, int32(19)) ^ base.I32_rotl(O, int32(10))))
	my = mw + mv
	mz = de + 4
	if mz != 256 {
		fM = mz
		fN = O
		fO = my
		fP = bg
		fQ = bf
		fR = dg
		fS = mx
		fT = ap
		fU = df
		de = fM
		bf = fN
		ap = fO
		mu = fP
		df = fQ
		bg = fR
		O = fS
		dg = fT
		mv = fU
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = bg + mm
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = dg + mn
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ap + mo
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = my + mp
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = df + mq
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bf + mr
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = O + ms
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = mx + mt
	m.G0 = bd + 256
	fV = e - bc
	mA = bc + i
	goto a2
bL:
	if e == 0 {
		eS = k1
		goto r
	}
	base.MemoryCopy(m, mg, i, e)
	eS = k1
	goto r
bM:
	base.MemoryCopy(m, mg, i, bc)
	goto bN
a3:
	base.MemoryCopy(m, d, mA, fV)
	goto a4
a5:
	mB = d + fW
	bh = 64 - fW
	if uint32(f) < uint32(bh) {
		goto bR
	}
	if bh != 0 {
		goto bS
	}
bT:
	n = c + 168
	wu = m.G0
	bi = wu - 256
	m.G0 = bi
	dh = 0
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d+dh)))
	mD = 16711935
	*(*int32)(unsafe.Add(a, uint32(dh+bi))) = base.I32_rotr(mC&mD, int32(8)) | base.I32_rotr(mC, int32(24))&mD
	mE = dh + 4
	if mE != 64 {
		dh = mE
		goto bU
	}
	fX = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = fX + bi
	wv = *(*int32)(unsafe.Add(a, uint32(bj)))
	ww = *(*int32)(unsafe.Add(a, uint32(bj+36)))
	fY = *(*int32)(unsafe.Add(a, uint32(bj+56)))
	mF = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(bj+mF)))
	*(*int32)(unsafe.Add(a, uint32(bj - -64))) = wv + (ww + (base.I32_rotl(fY, int32(15)) ^ base.I32_rotl(fY, int32(13)) ^ int32(uint32(fY)>>10))) + (base.I32_rotl(fZ, int32(25)) ^ base.I32_rotl(fZ, int32(14)) ^ int32(uint32(fZ)>>3))
	mG = fX + mF
	if mG != 192 {
		fX = mG
		goto bV
	}
	mH = *(*int32)(unsafe.Add(a, uint32(n)+36))
	mI = *(*int32)(unsafe.Add(a, uint32(n)+32))
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	mK = *(*int32)(unsafe.Add(a, uint32(n)+24))
	mL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	mN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f0 = 0
	f1 = mN
	f2 = mK
	f3 = mH
	f4 = mM
	f5 = mI
	f6 = mO
	f7 = mJ
	f8 = mL
	di = f0
	bk = f1
	aq = f2
	mP = f3
	dj = f4
	bl = f5
	P = f6
	dk = f7
	mQ = f8
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wx = *(*int32)(unsafe.Add(a, uint32(di+bi)))
	wy = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[123])))
	mR = wx + (wy + (mP + (base.I32_rotl(aq, int32(26)) ^ base.I32_rotl(aq, int32(21)) ^ base.I32_rotl(aq, int32(7))) + ((bl^dk)&aq ^ bl)))
	mS = mR + (dj&(bk|P) | P&bk + (base.I32_rotl(P, int32(30)) ^ base.I32_rotl(P, int32(19)) ^ base.I32_rotl(P, int32(10))))
	mT = mR + mQ
	mU = di + 4
	if mU != 256 {
		f0 = mU
		f1 = P
		f2 = mT
		f3 = bl
		f4 = bk
		f5 = dk
		f6 = mS
		f7 = aq
		f8 = dj
		di = f0
		bk = f1
		aq = f2
		mP = f3
		dj = f4
		bl = f5
		P = f6
		dk = f7
		mQ = f8
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bl + mH
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = dk + mI
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aq + mJ
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = mT + mK
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dj + mL
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bk + mM
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P + mN
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = mS + mO
	m.G0 = bi + 256
	f9 = j + bh
	dl = f - bh
	goto a6
bR:
	if f == 0 {
		goto j
	}
	base.MemoryCopy(m, mB, j, f)
	goto j
bS:
	base.MemoryCopy(m, mB, j, bh)
	goto bT
a7:
	ga = f9
	mV = dl
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = c + 168
	wz = m.G0
	bm = wz - 256
	m.G0 = bm
	dm = 0
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ga+dm)))
	mX = 16711935
	*(*int32)(unsafe.Add(a, uint32(dm+bm))) = base.I32_rotr(mW&mX, int32(8)) | base.I32_rotr(mW, int32(24))&mX
	mY = dm + 4
	if mY != 64 {
		dm = mY
		goto bY
	}
	gb = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = gb + bm
	wA = *(*int32)(unsafe.Add(a, uint32(bn)))
	wB = *(*int32)(unsafe.Add(a, uint32(bn+36)))
	gc = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	mZ = 4
	gd = *(*int32)(unsafe.Add(a, uint32(bn+mZ)))
	*(*int32)(unsafe.Add(a, uint32(bn - -64))) = wA + (wB + (base.I32_rotl(gc, int32(15)) ^ base.I32_rotl(gc, int32(13)) ^ int32(uint32(gc)>>10))) + (base.I32_rotl(gd, int32(25)) ^ base.I32_rotl(gd, int32(14)) ^ int32(uint32(gd)>>3))
	m0 = gb + mZ
	if m0 != 192 {
		gb = m0
		goto bZ
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	m2 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m4 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ge = 0
	gf = m7
	gg = m4
	gh = m1
	gi = m6
	gj = m2
	gk = m8
	gl = m3
	gm = m5
	dn = ge
	bo = gf
	ar = gg
	m9 = gh
	do = gi
	bp = gj
	Q = gk
	dp = gl
	na = gm
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = *(*int32)(unsafe.Add(a, uint32(dn+bm)))
	wD = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[123])))
	nb = wC + (wD + (m9 + (base.I32_rotl(ar, int32(26)) ^ base.I32_rotl(ar, int32(21)) ^ base.I32_rotl(ar, int32(7))) + ((bp^dp)&ar ^ bp)))
	nc = nb + (do&(bo|Q) | Q&bo + (base.I32_rotl(Q, int32(30)) ^ base.I32_rotl(Q, int32(19)) ^ base.I32_rotl(Q, int32(10))))
	nd = nb + na
	ne = dn + 4
	if ne != 256 {
		ge = ne
		gf = Q
		gg = nd
		gh = bp
		gi = bo
		gj = dp
		gk = nc
		gl = ar
		gm = do
		dn = ge
		bo = gf
		ar = gg
		m9 = gh
		do = gi
		bp = gj
		Q = gk
		dp = gl
		na = gm
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = bp + m1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = dp + m2
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ar + m3
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = nd + m4
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = do + m5
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bo + m6
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q + m7
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = nc + m8
	m.G0 = bm + 256
	nf = -64
	ng = ga - nf
	gn = mV + nf
	if 63 < uint32(gn) {
		ga = ng
		mV = gn
		goto bX
	}
	nh = ng
	gp = gn
	goto a8
a9:
	gq = j
	ni = f
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = c + 168
	wE = m.G0
	bq = wE - 256
	m.G0 = bq
	dq = 0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = *(*int32)(unsafe.Add(a, uint32(gq+dq)))
	nk = 16711935
	*(*int32)(unsafe.Add(a, uint32(dq+bq))) = base.I32_rotr(nj&nk, int32(8)) | base.I32_rotr(nj, int32(24))&nk
	nl = dq + 4
	if nl != 64 {
		dq = nl
		goto b2
	}
	gr = 0
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = gr + bq
	wF = *(*int32)(unsafe.Add(a, uint32(br)))
	wG = *(*int32)(unsafe.Add(a, uint32(br+36)))
	gs = *(*int32)(unsafe.Add(a, uint32(br+56)))
	nm = 4
	gt = *(*int32)(unsafe.Add(a, uint32(br+nm)))
	*(*int32)(unsafe.Add(a, uint32(br - -64))) = wF + (wG + (base.I32_rotl(gs, int32(15)) ^ base.I32_rotl(gs, int32(13)) ^ int32(uint32(gs)>>10))) + (base.I32_rotl(gt, int32(25)) ^ base.I32_rotl(gt, int32(14)) ^ int32(uint32(gt)>>3))
	nn = gr + nm
	if nn != 192 {
		gr = nn
		goto b3
	}
	no = *(*int32)(unsafe.Add(a, uint32(p)+36))
	np = *(*int32)(unsafe.Add(a, uint32(p)+32))
	nq = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nr = *(*int32)(unsafe.Add(a, uint32(p)+24))
	ns = *(*int32)(unsafe.Add(a, uint32(p)+20))
	nt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	nu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	nv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gu = 0
	gv = nu
	gw = nr
	gx = no
	gy = nt
	gz = np
	gA = nv
	gB = nq
	gC = ns
	dr = gu
	bs = gv
	as = gw
	nw = gx
	ds = gy
	bt = gz
	R = gA
	dt = gB
	nx = gC
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wH = *(*int32)(unsafe.Add(a, uint32(dr+bq)))
	wI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[123])))
	ny = wH + (wI + (nw + (base.I32_rotl(as, int32(26)) ^ base.I32_rotl(as, int32(21)) ^ base.I32_rotl(as, int32(7))) + ((bt^dt)&as ^ bt)))
	nz = ny + (ds&(bs|R) | R&bs + (base.I32_rotl(R, int32(30)) ^ base.I32_rotl(R, int32(19)) ^ base.I32_rotl(R, int32(10))))
	nA = ny + nx
	nB = dr + 4
	if nB != 256 {
		gu = nB
		gv = R
		gw = nA
		gx = bt
		gy = bs
		gz = dt
		gA = nz
		gB = as
		gC = ds
		dr = gu
		bs = gv
		as = gw
		nw = gx
		ds = gy
		bt = gz
		R = gA
		dt = gB
		nx = gC
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bt + no
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = dt + np
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = as + nq
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = nA + nr
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ds + ns
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bs + nt
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R + nu
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = nz + nv
	m.G0 = bq + 256
	nC = -64
	nD = gq - nC
	gD = ni + nC
	if 63 < uint32(gD) {
		gq = nD
		ni = gD
		goto b1
	}
	zy = *(*int64)(unsafe.Add(a, uint32(c)+168))
	nE = nD
	gE = gD
	k2 = zy
	goto ba
bb:
	base.MemoryCopy(m, d, nE, gE)
	goto bc
bd:
	nF = gF + d
	bu = 64 - gF
	if uint32(e) < uint32(bu) {
		goto b5
	}
	if bu != 0 {
		goto b6
	}
b7:
	q = c + 168
	wJ = m.G0
	bv = wJ - 256
	m.G0 = bv
	du = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d+du)))
	nH = 16711935
	*(*int32)(unsafe.Add(a, uint32(du+bv))) = base.I32_rotr(nG&nH, int32(8)) | base.I32_rotr(nG, int32(24))&nH
	nI = du + 4
	if nI != 64 {
		du = nI
		goto b8
	}
	gG = 0
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = gG + bv
	wK = *(*int32)(unsafe.Add(a, uint32(bw)))
	wL = *(*int32)(unsafe.Add(a, uint32(bw+36)))
	gH = *(*int32)(unsafe.Add(a, uint32(bw+56)))
	nJ = 4
	gI = *(*int32)(unsafe.Add(a, uint32(bw+nJ)))
	*(*int32)(unsafe.Add(a, uint32(bw - -64))) = wK + (wL + (base.I32_rotl(gH, int32(15)) ^ base.I32_rotl(gH, int32(13)) ^ int32(uint32(gH)>>10))) + (base.I32_rotl(gI, int32(25)) ^ base.I32_rotl(gI, int32(14)) ^ int32(uint32(gI)>>3))
	nK = gG + nJ
	if nK != 192 {
		gG = nK
		goto b9
	}
	nL = *(*int32)(unsafe.Add(a, uint32(q)+36))
	nM = *(*int32)(unsafe.Add(a, uint32(q)+32))
	nN = *(*int32)(unsafe.Add(a, uint32(q)+28))
	nO = *(*int32)(unsafe.Add(a, uint32(q)+24))
	nP = *(*int32)(unsafe.Add(a, uint32(q)+20))
	nQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	nR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	nS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gJ = 0
	gK = nR
	gL = nO
	gM = nL
	gN = nQ
	gO = nM
	gP = nS
	gQ = nN
	gR = nP
	dv = gJ
	bx = gK
	at = gL
	nT = gM
	dw = gN
	by = gO
	S = gP
	dx = gQ
	nU = gR
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wM = *(*int32)(unsafe.Add(a, uint32(dv+bv)))
	wN = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[123])))
	nV = wM + (wN + (nT + (base.I32_rotl(at, int32(26)) ^ base.I32_rotl(at, int32(21)) ^ base.I32_rotl(at, int32(7))) + ((by^dx)&at ^ by)))
	nW = nV + (dw&(bx|S) | S&bx + (base.I32_rotl(S, int32(30)) ^ base.I32_rotl(S, int32(19)) ^ base.I32_rotl(S, int32(10))))
	nX = nV + nU
	nY = dv + 4
	if nY != 256 {
		gJ = nY
		gK = S
		gL = nX
		gM = by
		gN = bx
		gO = dx
		gP = nW
		gQ = at
		gR = dw
		dv = gJ
		bx = gK
		at = gL
		nT = gM
		dw = gN
		by = gO
		S = gP
		dx = gQ
		nU = gR
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = by + nL
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = dx + nM
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = at + nN
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = nX + nO
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = dw + nP
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bx + nQ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S + nR
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = nW + nS
	m.G0 = bv + 256
	gS = e - bu
	nZ = bu + i
	goto be
b5:
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, nF, i, e)
	goto k
b6:
	base.MemoryCopy(m, nF, i, bu)
	goto b7
bf:
	n0 = f
	tT = base.I64_extend_i32_u(f-32) + 32
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tU = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = tU + 32
	bz = base.I32_wrap_i64(tU) & 63
	if bz == 0 {
		goto cc
	}
	bA = bz + d
	if uint32(bz) <= 31 {
		goto cd
	}
	gT = 64 - bz
	if gT != 0 {
		goto ce
	}
cf:
	r = c + 168
	wO = m.G0
	bB = wO - 256
	m.G0 = bB
	dy = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d+dy)))
	n2 = 16711935
	*(*int32)(unsafe.Add(a, uint32(dy+bB))) = base.I32_rotr(n1&n2, int32(8)) | base.I32_rotr(n1, int32(24))&n2
	n3 = dy + 4
	if n3 != 64 {
		dy = n3
		goto cg
	}
	gU = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = gU + bB
	wP = *(*int32)(unsafe.Add(a, uint32(bC)))
	wQ = *(*int32)(unsafe.Add(a, uint32(bC+36)))
	gV = *(*int32)(unsafe.Add(a, uint32(bC+56)))
	n4 = 4
	gW = *(*int32)(unsafe.Add(a, uint32(bC+n4)))
	*(*int32)(unsafe.Add(a, uint32(bC - -64))) = wP + (wQ + (base.I32_rotl(gV, int32(15)) ^ base.I32_rotl(gV, int32(13)) ^ int32(uint32(gV)>>10))) + (base.I32_rotl(gW, int32(25)) ^ base.I32_rotl(gW, int32(14)) ^ int32(uint32(gW)>>3))
	n5 = gU + n4
	if n5 != 192 {
		gU = n5
		goto ch
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	n7 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	n8 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	n9 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	oa = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ob = *(*int32)(unsafe.Add(a, uint32(r)+16))
	oc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	od = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gX = 0
	gY = oc
	gZ = n9
	g0 = n6
	g1 = ob
	g2 = n7
	g3 = od
	g4 = n8
	g5 = oa
	dz = gX
	bD = gY
	au = gZ
	oe = g0
	dA = g1
	bE = g2
	T = g3
	dB = g4
	of = g5
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wR = *(*int32)(unsafe.Add(a, uint32(dz+bB)))
	wS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[123])))
	og = wR + (wS + (oe + (base.I32_rotl(au, int32(26)) ^ base.I32_rotl(au, int32(21)) ^ base.I32_rotl(au, int32(7))) + ((bE^dB)&au ^ bE)))
	oh = og + (dA&(bD|T) | T&bD + (base.I32_rotl(T, int32(30)) ^ base.I32_rotl(T, int32(19)) ^ base.I32_rotl(T, int32(10))))
	oi = og + of
	oj = dz + 4
	if oj != 256 {
		gX = oj
		gY = T
		gZ = oi
		g0 = bE
		g1 = bD
		g2 = dB
		g3 = oh
		g4 = au
		g5 = dA
		dz = gX
		bD = gY
		au = gZ
		oe = g0
		dA = g1
		bE = g2
		T = g3
		dB = g4
		of = g5
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bE + n6
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = dB + n7
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = au + n8
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = oi + n9
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dA + oa
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bD + ob
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = T + oc
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = oh + od
	m.G0 = bB + 256
	ok = gT + (c + 128)
	g6 = bz - 32
cj:
	if g6 == 0 {
		goto s
	}
	base.MemoryCopy(m, d, ok, g6)
s:
	tV = tT - 32
	ol = 32
	g7 = n0 - ol
	if uint32(ol) < uint32(g7) {
		n0 = g7
		tT = tV
		goto cb
	}
	aT = g7
	tW = tV
	goto bg
cc:
	ok = c + 128
	g6 = 32
	goto cj
cd:
	zz = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(bA))) = zC
	goto s
ce:
	base.MemoryCopy(m, bA, c+128, gT)
	goto cf
bh:
	om = g8 + d
	bF = 64 - g8
	if uint32(aT) < uint32(bF) {
		goto ck
	}
	if bF != 0 {
		goto cl
	}
cm:
	s = c + 168
	wT = m.G0
	bG = wT - 256
	m.G0 = bG
	dC = 0
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	on = *(*int32)(unsafe.Add(a, uint32(d+dC)))
	oo = 16711935
	*(*int32)(unsafe.Add(a, uint32(dC+bG))) = base.I32_rotr(on&oo, int32(8)) | base.I32_rotr(on, int32(24))&oo
	op = dC + 4
	if op != 64 {
		dC = op
		goto cn
	}
	g9 = 0
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = g9 + bG
	wU = *(*int32)(unsafe.Add(a, uint32(bH)))
	wV = *(*int32)(unsafe.Add(a, uint32(bH+36)))
	ha = *(*int32)(unsafe.Add(a, uint32(bH+56)))
	oq = 4
	hb = *(*int32)(unsafe.Add(a, uint32(bH+oq)))
	*(*int32)(unsafe.Add(a, uint32(bH - -64))) = wU + (wV + (base.I32_rotl(ha, int32(15)) ^ base.I32_rotl(ha, int32(13)) ^ int32(uint32(ha)>>10))) + (base.I32_rotl(hb, int32(25)) ^ base.I32_rotl(hb, int32(14)) ^ int32(uint32(hb)>>3))
	or = g9 + oq
	if or != 192 {
		g9 = or
		goto co
	}
	os = *(*int32)(unsafe.Add(a, uint32(s)+36))
	ot = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ou = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ov = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ox = *(*int32)(unsafe.Add(a, uint32(s)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hc = 0
	hd = oy
	he = ov
	hf = os
	hg = ox
	hh = ot
	hi = oz
	hj = ou
	hk = ow
	dD = hc
	bI = hd
	av = he
	oA = hf
	dE = hg
	bJ = hh
	U = hi
	dF = hj
	oB = hk
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wW = *(*int32)(unsafe.Add(a, uint32(dD+bG)))
	wX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[123])))
	oC = wW + (wX + (oA + (base.I32_rotl(av, int32(26)) ^ base.I32_rotl(av, int32(21)) ^ base.I32_rotl(av, int32(7))) + ((bJ^dF)&av ^ bJ)))
	oD = oC + (dE&(bI|U) | U&bI + (base.I32_rotl(U, int32(30)) ^ base.I32_rotl(U, int32(19)) ^ base.I32_rotl(U, int32(10))))
	oE = oC + oB
	oF = dD + 4
	if oF != 256 {
		hc = oF
		hd = U
		he = oE
		hf = bJ
		hg = bI
		hh = dF
		hi = oD
		hj = av
		hk = dE
		dD = hc
		bI = hd
		av = he
		oA = hf
		dE = hg
		bJ = hh
		U = hi
		dF = hj
		oB = hk
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = bJ + os
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = dF + ot
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = av + ou
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = oE + ov
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dE + ow
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bI + ox
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = U + oy
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = oD + oz
	m.G0 = bG + 256
	hl = aT - bF
	oG = c + 128 + bF
	goto bi
ck:
	if aT == 0 {
		goto l
	}
	base.MemoryCopy(m, om, c+128, aT)
	goto l
cl:
	base.MemoryCopy(m, om, c+128, bF)
	goto cm
bj:
	hm = f
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	V = base.I32_wrap_i64(k3) & 63
	if hm&1 != 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k3 + I
	if V != 0 {
		goto cs
	}
	hN = j
	dO = f
ct:
	if 64 <= uint32(dO) {
		goto cu
	}
	pH = hN
	h2 = dO
cv:
	if h2 == 0 {
		goto d
	}
	base.MemoryCopy(m, d, pH, h2)
d:
	pI = int32(uint32(hm) >> 1)
	if pI != 0 {
		hm = pI
		goto cq
	}
	m.StepsLeft = b - 1
	Fn5961(m, c+168, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 0
	pJ = 0
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tY = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = I + tY
	h3 = base.I32_wrap_i64(tY) & 63
	if h3 != 0 {
		goto cx
	}
	ih = j
	dX = f
cy:
	if 64 <= uint32(dX) {
		goto cz
	}
	qq = ih
	iw = dX
cA:
	if iw == 0 {
		goto n
	}
	base.MemoryCopy(m, d, qq, iw)
n:
	qr = pJ + 1
	if qr != f {
		pJ = qr
		goto cw
	}
	goto bk
cr:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = k3 + 32
	if V == 0 {
		goto cB
	}
	bK = d + V
	if uint32(V) <= 31 {
		goto cC
	}
	hn = 64 - V
	if hn != 0 {
		goto cD
	}
cE:
	t = c + 168
	wY = m.G0
	bL = wY - 256
	m.G0 = bL
	dG = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d+dG)))
	oI = 16711935
	*(*int32)(unsafe.Add(a, uint32(dG+bL))) = base.I32_rotr(oH&oI, int32(8)) | base.I32_rotr(oH, int32(24))&oI
	oJ = dG + 4
	if oJ != 64 {
		dG = oJ
		goto cF
	}
	ho = 0
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = ho + bL
	wZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	w0 = *(*int32)(unsafe.Add(a, uint32(bM+36)))
	hp = *(*int32)(unsafe.Add(a, uint32(bM+56)))
	oK = 4
	hq = *(*int32)(unsafe.Add(a, uint32(bM+oK)))
	*(*int32)(unsafe.Add(a, uint32(bM - -64))) = wZ + (w0 + (base.I32_rotl(hp, int32(15)) ^ base.I32_rotl(hp, int32(13)) ^ int32(uint32(hp)>>10))) + (base.I32_rotl(hq, int32(25)) ^ base.I32_rotl(hq, int32(14)) ^ int32(uint32(hq)>>3))
	oL = ho + oK
	if oL != 192 {
		ho = oL
		goto cG
	}
	oM = *(*int32)(unsafe.Add(a, uint32(t)+36))
	oN = *(*int32)(unsafe.Add(a, uint32(t)+32))
	oO = *(*int32)(unsafe.Add(a, uint32(t)+28))
	oP = *(*int32)(unsafe.Add(a, uint32(t)+24))
	oQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hr = 0
	hs = oS
	ht = oP
	hu = oM
	hv = oR
	hw = oN
	hx = oT
	hy = oO
	hz = oQ
	dH = hr
	bN = hs
	aw = ht
	oU = hu
	dI = hv
	bO = hw
	W = hx
	dJ = hy
	oV = hz
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(dH+bL)))
	w2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[123])))
	oW = w1 + (w2 + (oU + (base.I32_rotl(aw, int32(26)) ^ base.I32_rotl(aw, int32(21)) ^ base.I32_rotl(aw, int32(7))) + ((bO^dJ)&aw ^ bO)))
	oX = oW + (dI&(bN|W) | W&bN + (base.I32_rotl(W, int32(30)) ^ base.I32_rotl(W, int32(19)) ^ base.I32_rotl(W, int32(10))))
	oY = oW + oV
	oZ = dH + 4
	if oZ != 256 {
		hr = oZ
		hs = W
		ht = oY
		hu = bO
		hv = bN
		hw = dJ
		hx = oX
		hy = aw
		hz = dI
		dH = hr
		bN = hs
		aw = ht
		oU = hu
		dI = hv
		bO = hw
		W = hx
		dJ = hy
		oV = hz
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = bO + oM
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dJ + oN
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aw + oO
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = oY + oP
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dI + oQ
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bN + oR
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = W + oS
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = oX + oT
	m.G0 = bL + 256
	o0 = c + 128 + hn
	hA = V - 32
cI:
	if hA == 0 {
		goto d
	}
	base.MemoryCopy(m, d, o0, hA)
	goto d
cB:
	o0 = c + 128
	hA = 32
	goto cI
cC:
	zD = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(bK)+24)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(bK))) = zG
	goto d
cD:
	base.MemoryCopy(m, bK, c+128, hn)
	goto cE
cs:
	o1 = d + V
	bP = 64 - V
	if uint32(f) < uint32(bP) {
		goto cJ
	}
	if bP != 0 {
		goto cK
	}
cL:
	u = c + 168
	w3 = m.G0
	bQ = w3 - 256
	m.G0 = bQ
	dK = 0
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d+dK)))
	o3 = 16711935
	*(*int32)(unsafe.Add(a, uint32(dK+bQ))) = base.I32_rotr(o2&o3, int32(8)) | base.I32_rotr(o2, int32(24))&o3
	o4 = dK + 4
	if o4 != 64 {
		dK = o4
		goto cM
	}
	hB = 0
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = hB + bQ
	w4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	w5 = *(*int32)(unsafe.Add(a, uint32(bR+36)))
	hC = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	o5 = 4
	hD = *(*int32)(unsafe.Add(a, uint32(bR+o5)))
	*(*int32)(unsafe.Add(a, uint32(bR - -64))) = w4 + (w5 + (base.I32_rotl(hC, int32(15)) ^ base.I32_rotl(hC, int32(13)) ^ int32(uint32(hC)>>10))) + (base.I32_rotl(hD, int32(25)) ^ base.I32_rotl(hD, int32(14)) ^ int32(uint32(hD)>>3))
	o6 = hB + o5
	if o6 != 192 {
		hB = o6
		goto cN
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(u)+36))
	o8 = *(*int32)(unsafe.Add(a, uint32(u)+32))
	o9 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	pa = *(*int32)(unsafe.Add(a, uint32(u)+24))
	pb = *(*int32)(unsafe.Add(a, uint32(u)+20))
	pc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	pd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hE = 0
	hF = pd
	hG = pa
	hH = o7
	hI = pc
	hJ = o8
	hK = pe
	hL = o9
	hM = pb
	dL = hE
	bS = hF
	ax = hG
	pf = hH
	dM = hI
	bT = hJ
	X = hK
	dN = hL
	pg = hM
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(dL+bQ)))
	w7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[123])))
	ph = w6 + (w7 + (pf + (base.I32_rotl(ax, int32(26)) ^ base.I32_rotl(ax, int32(21)) ^ base.I32_rotl(ax, int32(7))) + ((bT^dN)&ax ^ bT)))
	pi = ph + (dM&(bS|X) | X&bS + (base.I32_rotl(X, int32(30)) ^ base.I32_rotl(X, int32(19)) ^ base.I32_rotl(X, int32(10))))
	pj = ph + pg
	pk = dL + 4
	if pk != 256 {
		hE = pk
		hF = X
		hG = pj
		hH = bT
		hI = bS
		hJ = dN
		hK = pi
		hL = ax
		hM = dM
		dL = hE
		bS = hF
		ax = hG
		pf = hH
		dM = hI
		bT = hJ
		X = hK
		dN = hL
		pg = hM
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = bT + o7
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = dN + o8
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = ax + o9
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = pj + pa
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dM + pb
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bS + pc
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = X + pd
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pi + pe
	m.G0 = bQ + 256
	hN = j + bP
	dO = f - bP
	goto ct
cJ:
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, o1, j, f)
	goto d
cK:
	base.MemoryCopy(m, o1, j, bP)
	goto cL
cu:
	hO = hN
	pl = dO
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = c + 168
	w8 = m.G0
	bU = w8 - 256
	m.G0 = bU
	dP = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = *(*int32)(unsafe.Add(a, uint32(hO+dP)))
	pn = 16711935
	*(*int32)(unsafe.Add(a, uint32(dP+bU))) = base.I32_rotr(pm&pn, int32(8)) | base.I32_rotr(pm, int32(24))&pn
	po = dP + 4
	if po != 64 {
		dP = po
		goto cQ
	}
	hP = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = hP + bU
	w9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	xa = *(*int32)(unsafe.Add(a, uint32(bV+36)))
	hQ = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	pp = 4
	hR = *(*int32)(unsafe.Add(a, uint32(bV+pp)))
	*(*int32)(unsafe.Add(a, uint32(bV - -64))) = w9 + (xa + (base.I32_rotl(hQ, int32(15)) ^ base.I32_rotl(hQ, int32(13)) ^ int32(uint32(hQ)>>10))) + (base.I32_rotl(hR, int32(25)) ^ base.I32_rotl(hR, int32(14)) ^ int32(uint32(hR)>>3))
	pq = hP + pp
	if pq != 192 {
		hP = pq
		goto cR
	}
	pr = *(*int32)(unsafe.Add(a, uint32(v)+36))
	ps = *(*int32)(unsafe.Add(a, uint32(v)+32))
	pt = *(*int32)(unsafe.Add(a, uint32(v)+28))
	pu = *(*int32)(unsafe.Add(a, uint32(v)+24))
	pv = *(*int32)(unsafe.Add(a, uint32(v)+20))
	pw = *(*int32)(unsafe.Add(a, uint32(v)+16))
	px = *(*int32)(unsafe.Add(a, uint32(v)+12))
	py = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hS = 0
	hT = px
	hU = pu
	hV = pr
	hW = pw
	hX = ps
	hY = py
	hZ = pt
	h0 = pv
	dQ = hS
	bW = hT
	ay = hU
	pz = hV
	dR = hW
	bX = hX
	Y = hY
	dS = hZ
	pA = h0
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xb = *(*int32)(unsafe.Add(a, uint32(dQ+bU)))
	xc = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[123])))
	pB = xb + (xc + (pz + (base.I32_rotl(ay, int32(26)) ^ base.I32_rotl(ay, int32(21)) ^ base.I32_rotl(ay, int32(7))) + ((bX^dS)&ay ^ bX)))
	pC = pB + (dR&(bW|Y) | Y&bW + (base.I32_rotl(Y, int32(30)) ^ base.I32_rotl(Y, int32(19)) ^ base.I32_rotl(Y, int32(10))))
	pD = pB + pA
	pE = dQ + 4
	if pE != 256 {
		hS = pE
		hT = Y
		hU = pD
		hV = bX
		hW = bW
		hX = dS
		hY = pC
		hZ = ay
		h0 = dR
		dQ = hS
		bW = hT
		ay = hU
		pz = hV
		dR = hW
		bX = hX
		Y = hY
		dS = hZ
		pA = h0
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = bX + pr
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = dS + ps
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = ay + pt
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = pD + pu
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = dR + pv
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bW + pw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Y + px
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = pC + py
	m.G0 = bU + 256
	pF = -64
	pG = hO - pF
	h1 = pl + pF
	if 63 < uint32(h1) {
		hO = pG
		pl = h1
		goto cP
	}
	pH = pG
	h2 = h1
	goto cv
cx:
	pK = d + h3
	bY = 64 - h3
	if uint32(f) < uint32(bY) {
		goto cT
	}
	if bY != 0 {
		goto cU
	}
cV:
	w = c + 168
	xd = m.G0
	bZ = xd - 256
	m.G0 = bZ
	dT = 0
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d+dT)))
	pM = 16711935
	*(*int32)(unsafe.Add(a, uint32(dT+bZ))) = base.I32_rotr(pL&pM, int32(8)) | base.I32_rotr(pL, int32(24))&pM
	pN = dT + 4
	if pN != 64 {
		dT = pN
		goto cW
	}
	h4 = 0
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = h4 + bZ
	xe = *(*int32)(unsafe.Add(a, uint32(b0)))
	xf = *(*int32)(unsafe.Add(a, uint32(b0+36)))
	h5 = *(*int32)(unsafe.Add(a, uint32(b0+56)))
	pO = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(b0+pO)))
	*(*int32)(unsafe.Add(a, uint32(b0 - -64))) = xe + (xf + (base.I32_rotl(h5, int32(15)) ^ base.I32_rotl(h5, int32(13)) ^ int32(uint32(h5)>>10))) + (base.I32_rotl(h6, int32(25)) ^ base.I32_rotl(h6, int32(14)) ^ int32(uint32(h6)>>3))
	pP = h4 + pO
	if pP != 192 {
		h4 = pP
		goto cX
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(w)+36))
	pR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	pS = *(*int32)(unsafe.Add(a, uint32(w)+28))
	pT = *(*int32)(unsafe.Add(a, uint32(w)+24))
	pU = *(*int32)(unsafe.Add(a, uint32(w)+20))
	pV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	pX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	h7 = 0
	h8 = pW
	h9 = pT
	ia = pQ
	ib = pV
	ic = pR
	id = pX
	ie = pS
	ig = pU
	dU = h7
	b1 = h8
	az = h9
	pY = ia
	dV = ib
	b2 = ic
	Z = id
	dW = ie
	pZ = ig
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = *(*int32)(unsafe.Add(a, uint32(dU+bZ)))
	xh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[123])))
	p0 = xg + (xh + (pY + (base.I32_rotl(az, int32(26)) ^ base.I32_rotl(az, int32(21)) ^ base.I32_rotl(az, int32(7))) + ((b2^dW)&az ^ b2)))
	p1 = p0 + (dV&(b1|Z) | Z&b1 + (base.I32_rotl(Z, int32(30)) ^ base.I32_rotl(Z, int32(19)) ^ base.I32_rotl(Z, int32(10))))
	p2 = p0 + pZ
	p3 = dU + 4
	if p3 != 256 {
		h7 = p3
		h8 = Z
		h9 = p2
		ia = b2
		ib = b1
		ic = dW
		id = p1
		ie = az
		ig = dV
		dU = h7
		b1 = h8
		az = h9
		pY = ia
		dV = ib
		b2 = ic
		Z = id
		dW = ie
		pZ = ig
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = b2 + pQ
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = dW + pR
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = az + pS
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p2 + pT
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = dV + pU
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b1 + pV
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = Z + pW
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p1 + pX
	m.G0 = bZ + 256
	ih = j + bY
	dX = f - bY
	goto cy
cT:
	if f == 0 {
		goto n
	}
	base.MemoryCopy(m, pK, j, f)
	goto n
cU:
	base.MemoryCopy(m, pK, j, bY)
	goto cV
cz:
	ii = ih
	p4 = dX
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = c + 168
	xi = m.G0
	b3 = xi - 256
	m.G0 = b3
	dY = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ii+dY)))
	p6 = 16711935
	*(*int32)(unsafe.Add(a, uint32(dY+b3))) = base.I32_rotr(p5&p6, int32(8)) | base.I32_rotr(p5, int32(24))&p6
	p7 = dY + 4
	if p7 != 64 {
		dY = p7
		goto c0
	}
	ij = 0
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = ij + b3
	xj = *(*int32)(unsafe.Add(a, uint32(b4)))
	xk = *(*int32)(unsafe.Add(a, uint32(b4+36)))
	ik = *(*int32)(unsafe.Add(a, uint32(b4+56)))
	p8 = 4
	il = *(*int32)(unsafe.Add(a, uint32(b4+p8)))
	*(*int32)(unsafe.Add(a, uint32(b4 - -64))) = xj + (xk + (base.I32_rotl(ik, int32(15)) ^ base.I32_rotl(ik, int32(13)) ^ int32(uint32(ik)>>10))) + (base.I32_rotl(il, int32(25)) ^ base.I32_rotl(il, int32(14)) ^ int32(uint32(il)>>3))
	p9 = ij + p8
	if p9 != 192 {
		ij = p9
		goto c1
	}
	qa = *(*int32)(unsafe.Add(a, uint32(x)+36))
	qb = *(*int32)(unsafe.Add(a, uint32(x)+32))
	qc = *(*int32)(unsafe.Add(a, uint32(x)+28))
	qd = *(*int32)(unsafe.Add(a, uint32(x)+24))
	qe = *(*int32)(unsafe.Add(a, uint32(x)+20))
	qf = *(*int32)(unsafe.Add(a, uint32(x)+16))
	qg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	qh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	im = 0
	in = qg
	io = qd
	ip = qa
	iq = qf
	ir = qb
	is = qh
	it = qc
	iu = qe
	dZ = im
	b5 = in
	aA = io
	qi = ip
	d0 = iq
	b6 = ir
	aa = is
	d1 = it
	qj = iu
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xl = *(*int32)(unsafe.Add(a, uint32(dZ+b3)))
	xm = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[123])))
	qk = xl + (xm + (qi + (base.I32_rotl(aA, int32(26)) ^ base.I32_rotl(aA, int32(21)) ^ base.I32_rotl(aA, int32(7))) + ((b6^d1)&aA ^ b6)))
	ql = qk + (d0&(b5|aa) | aa&b5 + (base.I32_rotl(aa, int32(30)) ^ base.I32_rotl(aa, int32(19)) ^ base.I32_rotl(aa, int32(10))))
	qm = qk + qj
	qn = dZ + 4
	if qn != 256 {
		im = qn
		in = aa
		io = qm
		ip = b6
		iq = b5
		ir = d1
		is = ql
		it = aA
		iu = d0
		dZ = im
		b5 = in
		aA = io
		qi = ip
		d0 = iq
		b6 = ir
		aa = is
		d1 = it
		qj = iu
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = b6 + qa
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = d1 + qb
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aA + qc
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = qm + qd
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = d0 + qe
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = b5 + qf
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa + qg
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ql + qh
	m.G0 = b3 + 256
	qo = -64
	qp = ii - qo
	iv = p4 + qo
	if 63 < uint32(iv) {
		ii = qp
		p4 = iv
		goto cZ
	}
	qq = qp
	iw = iv
	goto cA
bm:
	qt = ix + d
	b7 = 64 - ix
	if uint32(e) < uint32(b7) {
		goto c3
	}
	if b7 != 0 {
		goto c4
	}
c5:
	y = c + 168
	xo = m.G0
	b8 = xo - 256
	m.G0 = b8
	d2 = 0
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qu = *(*int32)(unsafe.Add(a, uint32(d+d2)))
	qv = 16711935
	*(*int32)(unsafe.Add(a, uint32(d2+b8))) = base.I32_rotr(qu&qv, int32(8)) | base.I32_rotr(qu, int32(24))&qv
	qw = d2 + 4
	if qw != 64 {
		d2 = qw
		goto c6
	}
	iy = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = iy + b8
	xp = *(*int32)(unsafe.Add(a, uint32(b9)))
	xq = *(*int32)(unsafe.Add(a, uint32(b9+36)))
	iz = *(*int32)(unsafe.Add(a, uint32(b9+56)))
	qx = 4
	iA = *(*int32)(unsafe.Add(a, uint32(b9+qx)))
	*(*int32)(unsafe.Add(a, uint32(b9 - -64))) = xp + (xq + (base.I32_rotl(iz, int32(15)) ^ base.I32_rotl(iz, int32(13)) ^ int32(uint32(iz)>>10))) + (base.I32_rotl(iA, int32(25)) ^ base.I32_rotl(iA, int32(14)) ^ int32(uint32(iA)>>3))
	qy = iy + qx
	if qy != 192 {
		iy = qy
		goto c7
	}
	qz = *(*int32)(unsafe.Add(a, uint32(y)+36))
	qA = *(*int32)(unsafe.Add(a, uint32(y)+32))
	qB = *(*int32)(unsafe.Add(a, uint32(y)+28))
	qC = *(*int32)(unsafe.Add(a, uint32(y)+24))
	qD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	qE = *(*int32)(unsafe.Add(a, uint32(y)+16))
	qF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	qG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	iB = 0
	iC = qF
	iD = qC
	iE = qz
	iF = qE
	iG = qA
	iH = qG
	iI = qB
	iJ = qD
	d3 = iB
	ca = iC
	aB = iD
	qH = iE
	d4 = iF
	cb = iG
	ab = iH
	d5 = iI
	qI = iJ
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xr = *(*int32)(unsafe.Add(a, uint32(d3+b8)))
	xs = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[123])))
	qJ = xr + (xs + (qH + (base.I32_rotl(aB, int32(26)) ^ base.I32_rotl(aB, int32(21)) ^ base.I32_rotl(aB, int32(7))) + ((cb^d5)&aB ^ cb)))
	qK = qJ + (d4&(ca|ab) | ab&ca + (base.I32_rotl(ab, int32(30)) ^ base.I32_rotl(ab, int32(19)) ^ base.I32_rotl(ab, int32(10))))
	qL = qJ + qI
	qM = d3 + 4
	if qM != 256 {
		iB = qM
		iC = ab
		iD = qL
		iE = cb
		iF = ca
		iG = d5
		iH = qK
		iI = aB
		iJ = d4
		d3 = iB
		ca = iC
		aB = iD
		qH = iE
		d4 = iF
		cb = iG
		ab = iH
		d5 = iI
		qI = iJ
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = cb + qz
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = d5 + qA
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = aB + qB
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = qL + qC
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d4 + qD
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ca + qE
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ab + qF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = qK + qG
	m.G0 = b8 + 256
	iK = e - b7
	qN = b7 + i
	goto bn
c3:
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, qt, i, e)
	goto m
c4:
	base.MemoryCopy(m, qt, i, b7)
	goto c5
bp:
	if uint32(f) < 33 {
		goto c9
	}
	qQ = f
	t0 = k4
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t1 + 32
	cd = base.I32_wrap_i64(t1) & 63
	if cd == 0 {
		goto db
	}
	aU = cd + d
	if uint32(cd) <= 31 {
		goto dc
	}
	iN = 64 - cd
	if iN != 0 {
		goto dd
	}
de:
	z = c + 168
	xt = m.G0
	ce = xt - 256
	m.G0 = ce
	d6 = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int32)(unsafe.Add(a, uint32(d+d6)))
	qS = 16711935
	*(*int32)(unsafe.Add(a, uint32(d6+ce))) = base.I32_rotr(qR&qS, int32(8)) | base.I32_rotr(qR, int32(24))&qS
	qT = d6 + 4
	if qT != 64 {
		d6 = qT
		goto df
	}
	iO = 0
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = iO + ce
	xu = *(*int32)(unsafe.Add(a, uint32(cf)))
	xv = *(*int32)(unsafe.Add(a, uint32(cf+36)))
	iP = *(*int32)(unsafe.Add(a, uint32(cf+56)))
	qU = 4
	iQ = *(*int32)(unsafe.Add(a, uint32(cf+qU)))
	*(*int32)(unsafe.Add(a, uint32(cf - -64))) = xu + (xv + (base.I32_rotl(iP, int32(15)) ^ base.I32_rotl(iP, int32(13)) ^ int32(uint32(iP)>>10))) + (base.I32_rotl(iQ, int32(25)) ^ base.I32_rotl(iQ, int32(14)) ^ int32(uint32(iQ)>>3))
	qV = iO + qU
	if qV != 192 {
		iO = qV
		goto dg
	}
	qW = *(*int32)(unsafe.Add(a, uint32(z)+36))
	qX = *(*int32)(unsafe.Add(a, uint32(z)+32))
	qY = *(*int32)(unsafe.Add(a, uint32(z)+28))
	qZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	q0 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	q2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	q3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	iR = 0
	iS = q2
	iT = qZ
	iU = qW
	iV = q1
	iW = qX
	iX = q3
	iY = qY
	iZ = q0
	d7 = iR
	cg = iS
	aC = iT
	q4 = iU
	d8 = iV
	ch = iW
	ac = iX
	d9 = iY
	q5 = iZ
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xw = *(*int32)(unsafe.Add(a, uint32(d7+ce)))
	xx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[123])))
	q6 = xw + (xx + (q4 + (base.I32_rotl(aC, int32(26)) ^ base.I32_rotl(aC, int32(21)) ^ base.I32_rotl(aC, int32(7))) + ((ch^d9)&aC ^ ch)))
	q7 = q6 + (d8&(cg|ac) | ac&cg + (base.I32_rotl(ac, int32(30)) ^ base.I32_rotl(ac, int32(19)) ^ base.I32_rotl(ac, int32(10))))
	q8 = q6 + q5
	q9 = d7 + 4
	if q9 != 256 {
		iR = q9
		iS = ac
		iT = q8
		iU = ch
		iV = cg
		iW = d9
		iX = q7
		iY = aC
		iZ = d8
		d7 = iR
		cg = iS
		aC = iT
		q4 = iU
		d8 = iV
		ch = iW
		ac = iX
		d9 = iY
		q5 = iZ
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = ch + qW
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = d9 + qX
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = aC + qY
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q8 + qZ
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d8 + q0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cg + q1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ac + q2
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q7 + q3
	m.G0 = ce + 256
	i0 = cd - 32
	ea = iN + (c + 96)
di:
	if i0 == 0 {
		i1 = ea
		goto t
	}
	base.MemoryCopy(m, d, ea, i0)
	i1 = ea
t:
	t2 = t0 - 32
	ra = 32
	aD = qQ - ra
	if uint32(ra) < uint32(aD) {
		qQ = aD
		t0 = t2
		goto da
	}
	t3 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t3 + t2
	eb = base.I32_wrap_i64(t3) & 63
	if eb == 0 {
		eg = i1
		eh = aD
		je = c + 96
		goto u
	}
	rb = eb + d
	aE = 64 - eb
	if uint32(aD) < uint32(aE) {
		goto dj
	}
	if aE != 0 {
		goto dk
	}
dl:
	A = c + 168
	xy = m.G0
	ci = xy - 256
	m.G0 = ci
	ec = 0
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d+ec)))
	rd = 16711935
	*(*int32)(unsafe.Add(a, uint32(ec+ci))) = base.I32_rotr(rc&rd, int32(8)) | base.I32_rotr(rc, int32(24))&rd
	re = ec + 4
	if re != 64 {
		ec = re
		goto dm
	}
	i2 = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = i2 + ci
	xz = *(*int32)(unsafe.Add(a, uint32(cj)))
	xA = *(*int32)(unsafe.Add(a, uint32(cj+36)))
	i3 = *(*int32)(unsafe.Add(a, uint32(cj+56)))
	rf = 4
	i4 = *(*int32)(unsafe.Add(a, uint32(cj+rf)))
	*(*int32)(unsafe.Add(a, uint32(cj - -64))) = xz + (xA + (base.I32_rotl(i3, int32(15)) ^ base.I32_rotl(i3, int32(13)) ^ int32(uint32(i3)>>10))) + (base.I32_rotl(i4, int32(25)) ^ base.I32_rotl(i4, int32(14)) ^ int32(uint32(i4)>>3))
	rg = i2 + rf
	if rg != 192 {
		i2 = rg
		goto dn
	}
	rh = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ri = *(*int32)(unsafe.Add(a, uint32(A)+32))
	rj = *(*int32)(unsafe.Add(a, uint32(A)+28))
	rk = *(*int32)(unsafe.Add(a, uint32(A)+24))
	rl = *(*int32)(unsafe.Add(a, uint32(A)+20))
	rm = *(*int32)(unsafe.Add(a, uint32(A)+16))
	rn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ro = *(*int32)(unsafe.Add(a, uint32(A)+8))
	i5 = 0
	i6 = rn
	i7 = rk
	i8 = rh
	i9 = rm
	ja = ri
	jb = ro
	jc = rj
	jd = rl
	ed = i5
	ck = i6
	aF = i7
	rp = i8
	ee = i9
	cl = ja
	ad = jb
	ef = jc
	rq = jd
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xB = *(*int32)(unsafe.Add(a, uint32(ed+ci)))
	xC = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[123])))
	rr = xB + (xC + (rp + (base.I32_rotl(aF, int32(26)) ^ base.I32_rotl(aF, int32(21)) ^ base.I32_rotl(aF, int32(7))) + ((cl^ef)&aF ^ cl)))
	rs = rr + (ee&(ck|ad) | ad&ck + (base.I32_rotl(ad, int32(30)) ^ base.I32_rotl(ad, int32(19)) ^ base.I32_rotl(ad, int32(10))))
	rt = rr + rq
	ru = ed + 4
	if ru != 256 {
		i5 = ru
		i6 = ad
		i7 = rt
		i8 = cl
		i9 = ck
		ja = ef
		jb = rs
		jc = aF
		jd = ee
		ed = i5
		ck = i6
		aF = i7
		rp = i8
		ee = i9
		cl = ja
		ad = jb
		ef = jc
		rq = jd
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = cl + rh
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ef + ri
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = aF + rj
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = rt + rk
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ee + rl
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ck + rm
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ad + rn
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = rs + ro
	m.G0 = ci + 256
	eg = aE
	eh = eb + aD + -64
	je = c + 96 + aE
u:
	if eh == 0 {
		aV = eg
		goto e
	}
	base.MemoryCopy(m, d, je, eh)
	aV = eg
	goto e
c9:
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = I
	eg = iM
	eh = f
	je = c + 96
	goto u
db:
	i0 = 32
	ea = c + 96
	goto di
dc:
	zH = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(aU))) = zK
	i1 = aU
	goto t
dd:
	base.MemoryCopy(m, aU, c+96, iN)
	goto de
dj:
	if aD == 0 {
		aV = aE
		goto e
	}
	base.MemoryCopy(m, rb, c+96, aD)
	aV = aE
	goto e
dk:
	base.MemoryCopy(m, rb, c+96, aE)
	goto dl
bq:
	js = aV
	jt = e
	rO = c - -64
	goto bx
br:
	if e == 0 {
		aW = cm
		goto f
	}
	base.MemoryCopy(m, cm, c - -64, e)
	aW = cm
	goto f
bs:
	base.MemoryCopy(m, cm, c - -64, cn)
	goto bt
by:
	rP = f
	t5 = k4
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = t6 + 32
	cs = base.I32_wrap_i64(t6) & 63
	if cs == 0 {
		goto dq
	}
	aX = cs + d
	if uint32(cs) <= 31 {
		goto dr
	}
	ju = 64 - cs
	if ju != 0 {
		goto ds
	}
dt:
	C = c + 168
	xK = m.G0
	ct = xK - 256
	m.G0 = ct
	em = 0
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(d+em)))
	rR = 16711935
	*(*int32)(unsafe.Add(a, uint32(em+ct))) = base.I32_rotr(rQ&rR, int32(8)) | base.I32_rotr(rQ, int32(24))&rR
	rS = em + 4
	if rS != 64 {
		em = rS
		goto du
	}
	jv = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = jv + ct
	xL = *(*int32)(unsafe.Add(a, uint32(cu)))
	xM = *(*int32)(unsafe.Add(a, uint32(cu+36)))
	jw = *(*int32)(unsafe.Add(a, uint32(cu+56)))
	rT = 4
	jx = *(*int32)(unsafe.Add(a, uint32(cu+rT)))
	*(*int32)(unsafe.Add(a, uint32(cu - -64))) = xL + (xM + (base.I32_rotl(jw, int32(15)) ^ base.I32_rotl(jw, int32(13)) ^ int32(uint32(jw)>>10))) + (base.I32_rotl(jx, int32(25)) ^ base.I32_rotl(jx, int32(14)) ^ int32(uint32(jx)>>3))
	rU = jv + rT
	if rU != 192 {
		jv = rU
		goto dv
	}
	rV = *(*int32)(unsafe.Add(a, uint32(C)+36))
	rW = *(*int32)(unsafe.Add(a, uint32(C)+32))
	rX = *(*int32)(unsafe.Add(a, uint32(C)+28))
	rY = *(*int32)(unsafe.Add(a, uint32(C)+24))
	rZ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	r0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	r1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jy = 0
	jz = r1
	jA = rY
	jB = rV
	jC = r0
	jD = rW
	jE = r2
	jF = rX
	jG = rZ
	en = jy
	cv = jz
	aH = jA
	r3 = jB
	eo = jC
	cw = jD
	af = jE
	ep = jF
	r4 = jG
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = *(*int32)(unsafe.Add(a, uint32(en+ct)))
	xO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[123])))
	r5 = xN + (xO + (r3 + (base.I32_rotl(aH, int32(26)) ^ base.I32_rotl(aH, int32(21)) ^ base.I32_rotl(aH, int32(7))) + ((cw^ep)&aH ^ cw)))
	r6 = r5 + (eo&(cv|af) | af&cv + (base.I32_rotl(af, int32(30)) ^ base.I32_rotl(af, int32(19)) ^ base.I32_rotl(af, int32(10))))
	r7 = r5 + r4
	r8 = en + 4
	if r8 != 256 {
		jy = r8
		jz = af
		jA = r7
		jB = cw
		jC = cv
		jD = ep
		jE = r6
		jF = aH
		jG = eo
		en = jy
		cv = jz
		aH = jA
		r3 = jB
		eo = jC
		cw = jD
		af = jE
		ep = jF
		r4 = jG
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = cw + rV
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ep + rW
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = aH + rX
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = r7 + rY
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = eo + rZ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cv + r0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = af + r1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r6 + r2
	m.G0 = ct + 256
	jH = cs - 32
	eq = ju + (c + 96)
dx:
	if jH == 0 {
		jI = eq
		goto v
	}
	base.MemoryCopy(m, d, eq, jH)
	jI = eq
v:
	t7 = t5 - 32
	r9 = 32
	jJ = rP - r9
	if uint32(r9) < uint32(jJ) {
		rP = jJ
		t5 = t7
		goto dp
	}
	sa = jI
	aY = jJ
	t8 = t7
	goto bz
dq:
	jH = 32
	eq = c + 96
	goto dx
dr:
	zP = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(aX))) = zS
	jI = aX
	goto v
ds:
	base.MemoryCopy(m, aX, c+96, ju)
	goto dt
bA:
	cx = jK + d
	cy = 64 - jK
	if uint32(aY) < uint32(cy) {
		goto dy
	}
	if cy != 0 {
		goto dz
	}
dA:
	D = c + 168
	xP = m.G0
	cz = xP - 256
	m.G0 = cz
	er = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = *(*int32)(unsafe.Add(a, uint32(d+er)))
	sc = 16711935
	*(*int32)(unsafe.Add(a, uint32(er+cz))) = base.I32_rotr(sb&sc, int32(8)) | base.I32_rotr(sb, int32(24))&sc
	sd = er + 4
	if sd != 64 {
		er = sd
		goto dB
	}
	jL = 0
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = jL + cz
	xQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	xR = *(*int32)(unsafe.Add(a, uint32(cA+36)))
	jM = *(*int32)(unsafe.Add(a, uint32(cA+56)))
	se = 4
	jN = *(*int32)(unsafe.Add(a, uint32(cA+se)))
	*(*int32)(unsafe.Add(a, uint32(cA - -64))) = xQ + (xR + (base.I32_rotl(jM, int32(15)) ^ base.I32_rotl(jM, int32(13)) ^ int32(uint32(jM)>>10))) + (base.I32_rotl(jN, int32(25)) ^ base.I32_rotl(jN, int32(14)) ^ int32(uint32(jN)>>3))
	sf = jL + se
	if sf != 192 {
		jL = sf
		goto dC
	}
	sg = *(*int32)(unsafe.Add(a, uint32(D)+36))
	sh = *(*int32)(unsafe.Add(a, uint32(D)+32))
	si = *(*int32)(unsafe.Add(a, uint32(D)+28))
	sj = *(*int32)(unsafe.Add(a, uint32(D)+24))
	sk = *(*int32)(unsafe.Add(a, uint32(D)+20))
	sl = *(*int32)(unsafe.Add(a, uint32(D)+16))
	sm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	sn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jO = 0
	jP = sm
	jQ = sj
	jR = sg
	jS = sl
	jT = sh
	jU = sn
	jV = si
	jW = sk
	es = jO
	cB = jP
	aI = jQ
	so = jR
	et = jS
	cC = jT
	ag = jU
	eu = jV
	sp = jW
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xS = *(*int32)(unsafe.Add(a, uint32(es+cz)))
	xT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[123])))
	sq = xS + (xT + (so + (base.I32_rotl(aI, int32(26)) ^ base.I32_rotl(aI, int32(21)) ^ base.I32_rotl(aI, int32(7))) + ((cC^eu)&aI ^ cC)))
	sr = sq + (et&(cB|ag) | ag&cB + (base.I32_rotl(ag, int32(30)) ^ base.I32_rotl(ag, int32(19)) ^ base.I32_rotl(ag, int32(10))))
	ss = sq + sp
	st = es + 4
	if st != 256 {
		jO = st
		jP = ag
		jQ = ss
		jR = cC
		jS = cB
		jT = eu
		jU = sr
		jV = aI
		jW = et
		es = jO
		cB = jP
		aI = jQ
		so = jR
		et = jS
		cC = jT
		ag = jU
		eu = jV
		sp = jW
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = cC + sg
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = eu + sh
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = aI + si
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ss + sj
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = et + sk
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cB + sl
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag + sm
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = sr + sn
	m.G0 = cz + 256
	jX = cx
	jY = aY - cy
	su = cy + (c + 96)
	goto bB
dy:
	if aY == 0 {
		aJ = cx
		goto g
	}
	base.MemoryCopy(m, cx, c+96, aY)
	aJ = cx
	goto g
dz:
	base.MemoryCopy(m, cx, c+96, cy)
	goto dA
bC:
	ua = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = ua + 32
	aZ = base.I32_wrap_i64(ua) & 63
	if aZ == 0 {
		goto dE
	}
	a0 = aZ + d
	if uint32(aZ) <= 31 {
		goto dF
	}
	ev = 64 - aZ
	if ev != 0 {
		goto dG
	}
dH:
	E = c + 168
	xU = m.G0
	cD = xU - 256
	m.G0 = cD
	ew = 0
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sv = *(*int32)(unsafe.Add(a, uint32(d+ew)))
	sw = 16711935
	*(*int32)(unsafe.Add(a, uint32(ew+cD))) = base.I32_rotr(sv&sw, int32(8)) | base.I32_rotr(sv, int32(24))&sw
	sx = ew + 4
	if sx != 64 {
		ew = sx
		goto dI
	}
	jZ = 0
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = jZ + cD
	xV = *(*int32)(unsafe.Add(a, uint32(cE)))
	xW = *(*int32)(unsafe.Add(a, uint32(cE+36)))
	j0 = *(*int32)(unsafe.Add(a, uint32(cE+56)))
	sy = 4
	j1 = *(*int32)(unsafe.Add(a, uint32(cE+sy)))
	*(*int32)(unsafe.Add(a, uint32(cE - -64))) = xV + (xW + (base.I32_rotl(j0, int32(15)) ^ base.I32_rotl(j0, int32(13)) ^ int32(uint32(j0)>>10))) + (base.I32_rotl(j1, int32(25)) ^ base.I32_rotl(j1, int32(14)) ^ int32(uint32(j1)>>3))
	sz = jZ + sy
	if sz != 192 {
		jZ = sz
		goto dJ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(E)+36))
	sB = *(*int32)(unsafe.Add(a, uint32(E)+32))
	sC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	sD = *(*int32)(unsafe.Add(a, uint32(E)+24))
	sE = *(*int32)(unsafe.Add(a, uint32(E)+20))
	sF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	sH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	j2 = 0
	j3 = sG
	j4 = sD
	j5 = sA
	j6 = sF
	j7 = sB
	j8 = sH
	j9 = sC
	ka = sE
	ex = j2
	cF = j3
	aK = j4
	sI = j5
	ey = j6
	cG = j7
	ah = j8
	ez = j9
	sJ = ka
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = *(*int32)(unsafe.Add(a, uint32(ex+cD)))
	xY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[123])))
	sK = xX + (xY + (sI + (base.I32_rotl(aK, int32(26)) ^ base.I32_rotl(aK, int32(21)) ^ base.I32_rotl(aK, int32(7))) + ((cG^ez)&aK ^ cG)))
	sL = sK + (ey&(cF|ah) | ah&cF + (base.I32_rotl(ah, int32(30)) ^ base.I32_rotl(ah, int32(19)) ^ base.I32_rotl(ah, int32(10))))
	sM = sK + sJ
	sN = ex + 4
	if sN != 256 {
		j2 = sN
		j3 = ah
		j4 = sM
		j5 = cG
		j6 = cF
		j7 = ez
		j8 = sL
		j9 = aK
		ka = ey
		ex = j2
		cF = j3
		aK = j4
		sI = j5
		ey = j6
		cG = j7
		ah = j8
		ez = j9
		sJ = ka
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = cG + sA
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = ez + sB
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = aK + sC
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = sM + sD
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ey + sE
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cF + sF
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ah + sG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = sL + sH
	m.G0 = cD + 256
	kb = ev
	eA = c + 128 + ev
	cH = aZ - 32
dL:
	if cH == 0 {
		al = kb
		aO = cH
		aP = eA
		goto c
	}
	base.MemoryCopy(m, d, eA, cH)
	al = kb
	aO = cH
	aP = eA
	goto c
dE:
	kb = aJ
	eA = c + 128
	cH = 32
	goto dL
dF:
	zT = *(*int64)(unsafe.Add(a, uint32(c)+152))
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(a0))) = zW
	al = aJ
	aO = aZ
	aP = a0
	goto c
dG:
	base.MemoryCopy(m, a0, c+128, ev)
	goto dH
bD:
	sO = f
	ub = k4
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uc = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = uc + 32
	cI = base.I32_wrap_i64(uc) & 63
	if cI == 0 {
		goto dN
	}
	a1 = cI + d
	if uint32(cI) <= 31 {
		goto dO
	}
	kc = 64 - cI
	if kc != 0 {
		goto dP
	}
dQ:
	F = c + 168
	xZ = m.G0
	cJ = xZ - 256
	m.G0 = cJ
	eB = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(d+eB)))
	sQ = 16711935
	*(*int32)(unsafe.Add(a, uint32(eB+cJ))) = base.I32_rotr(sP&sQ, int32(8)) | base.I32_rotr(sP, int32(24))&sQ
	sR = eB + 4
	if sR != 64 {
		eB = sR
		goto dR
	}
	kd = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = kd + cJ
	x0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	x1 = *(*int32)(unsafe.Add(a, uint32(cK+36)))
	ke = *(*int32)(unsafe.Add(a, uint32(cK+56)))
	sS = 4
	kf = *(*int32)(unsafe.Add(a, uint32(cK+sS)))
	*(*int32)(unsafe.Add(a, uint32(cK - -64))) = x0 + (x1 + (base.I32_rotl(ke, int32(15)) ^ base.I32_rotl(ke, int32(13)) ^ int32(uint32(ke)>>10))) + (base.I32_rotl(kf, int32(25)) ^ base.I32_rotl(kf, int32(14)) ^ int32(uint32(kf)>>3))
	sT = kd + sS
	if sT != 192 {
		kd = sT
		goto dS
	}
	sU = *(*int32)(unsafe.Add(a, uint32(F)+36))
	sV = *(*int32)(unsafe.Add(a, uint32(F)+32))
	sW = *(*int32)(unsafe.Add(a, uint32(F)+28))
	sX = *(*int32)(unsafe.Add(a, uint32(F)+24))
	sY = *(*int32)(unsafe.Add(a, uint32(F)+20))
	sZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	s0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kg = 0
	kh = s0
	ki = sX
	kj = sU
	kk = sZ
	kl = sV
	km = s1
	kn = sW
	ko = sY
	eC = kg
	cL = kh
	aL = ki
	s2 = kj
	eD = kk
	cM = kl
	ai = km
	eE = kn
	s3 = ko
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(eC+cJ)))
	x3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[123])))
	s4 = x2 + (x3 + (s2 + (base.I32_rotl(aL, int32(26)) ^ base.I32_rotl(aL, int32(21)) ^ base.I32_rotl(aL, int32(7))) + ((cM^eE)&aL ^ cM)))
	s5 = s4 + (eD&(cL|ai) | ai&cL + (base.I32_rotl(ai, int32(30)) ^ base.I32_rotl(ai, int32(19)) ^ base.I32_rotl(ai, int32(10))))
	s6 = s4 + s3
	s7 = eC + 4
	if s7 != 256 {
		kg = s7
		kh = ai
		ki = s6
		kj = cM
		kk = cL
		kl = eE
		km = s5
		kn = aL
		ko = eD
		eC = kg
		cL = kh
		aL = ki
		s2 = kj
		eD = kk
		cM = kl
		ai = km
		eE = kn
		s3 = ko
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = cM + sU
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = eE + sV
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = aL + sW
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = s6 + sX
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = eD + sY
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cL + sZ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai + s0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s5 + s1
	m.G0 = cJ + 256
	kp = cI - 32
	eF = kc + (c + 96)
dU:
	if kp == 0 {
		kq = eF
		goto w
	}
	base.MemoryCopy(m, d, eF, kp)
	kq = eF
w:
	ud = ub - 32
	s8 = 32
	kr = sO - s8
	if uint32(s8) < uint32(kr) {
		sO = kr
		ub = ud
		goto dM
	}
	s9 = kq
	aj = kr
	ue = ud
	goto bE
dN:
	kp = 32
	eF = c + 96
	goto dU
dO:
	zX = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(a1))) = z0
	kq = a1
	goto w
dP:
	base.MemoryCopy(m, a1, c+96, kc)
	goto dQ
bF:
	cN = ks + d
	aM = 64 - ks
	if uint32(aj) < uint32(aM) {
		goto dV
	}
	if aM != 0 {
		goto dW
	}
dX:
	G = c + 168
	x4 = m.G0
	cO = x4 - 256
	m.G0 = cO
	eG = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ta = *(*int32)(unsafe.Add(a, uint32(d+eG)))
	tb = 16711935
	*(*int32)(unsafe.Add(a, uint32(eG+cO))) = base.I32_rotr(ta&tb, int32(8)) | base.I32_rotr(ta, int32(24))&tb
	tc = eG + 4
	if tc != 64 {
		eG = tc
		goto dY
	}
	kt = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = kt + cO
	x5 = *(*int32)(unsafe.Add(a, uint32(cP)))
	x6 = *(*int32)(unsafe.Add(a, uint32(cP+36)))
	ku = *(*int32)(unsafe.Add(a, uint32(cP+56)))
	td = 4
	kv = *(*int32)(unsafe.Add(a, uint32(cP+td)))
	*(*int32)(unsafe.Add(a, uint32(cP - -64))) = x5 + (x6 + (base.I32_rotl(ku, int32(15)) ^ base.I32_rotl(ku, int32(13)) ^ int32(uint32(ku)>>10))) + (base.I32_rotl(kv, int32(25)) ^ base.I32_rotl(kv, int32(14)) ^ int32(uint32(kv)>>3))
	te = kt + td
	if te != 192 {
		kt = te
		goto dZ
	}
	tf = *(*int32)(unsafe.Add(a, uint32(G)+36))
	tg = *(*int32)(unsafe.Add(a, uint32(G)+32))
	th = *(*int32)(unsafe.Add(a, uint32(G)+28))
	ti = *(*int32)(unsafe.Add(a, uint32(G)+24))
	tj = *(*int32)(unsafe.Add(a, uint32(G)+20))
	tk = *(*int32)(unsafe.Add(a, uint32(G)+16))
	tl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	tm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kw = 0
	kx = tl
	ky = ti
	kz = tf
	kA = tk
	kB = tg
	kC = tm
	kD = th
	kE = tj
	eH = kw
	cQ = kx
	aN = ky
	tn = kz
	eI = kA
	cR = kB
	ak = kC
	eJ = kD
	to = kE
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(eH+cO)))
	x8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[123])))
	tp = x7 + (x8 + (tn + (base.I32_rotl(aN, int32(26)) ^ base.I32_rotl(aN, int32(21)) ^ base.I32_rotl(aN, int32(7))) + ((cR^eJ)&aN ^ cR)))
	tq = tp + (eI&(cQ|ak) | ak&cQ + (base.I32_rotl(ak, int32(30)) ^ base.I32_rotl(ak, int32(19)) ^ base.I32_rotl(ak, int32(10))))
	tr = tp + to
	ts = eH + 4
	if ts != 256 {
		kw = ts
		kx = ak
		ky = tr
		kz = cR
		kA = cQ
		kB = eJ
		kC = tq
		kD = aN
		kE = eI
		eH = kw
		cQ = kx
		aN = ky
		tn = kz
		eI = kA
		cR = kB
		ak = kC
		eJ = kD
		to = kE
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = cR + tf
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = eJ + tg
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = aN + th
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = tr + ti
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = eI + tj
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cQ + tk
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak + tl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = tq + tm
	m.G0 = cO + 256
	kF = cN
	cS = aj - aM
	eK = aM + (c + 96)
	goto bG
dV:
	if aj == 0 {
		al = cN
		aO = aM
		aP = aj
		goto c
	}
	base.MemoryCopy(m, cN, c+96, aj)
	al = cN
	aO = aM
	aP = aj
	goto c
dW:
	base.MemoryCopy(m, cN, c+96, aM)
	goto dX
S:
	tw = 0
	ya = m.G1
	if ya == 2 {
		goto d1
	}
	kH = aQ
	kI = 16911678
	cT = c
	tx = tw
d2:
	yj = m.G1
	if yj == 2 {
		goto d3
	}
	ty = tw
d4:
	yq = m.G1
	if yq == 0 {
		goto d5
	}
	kK = tx
d6:
	ys = m.G1
	tz = 0
	if base.B2i32(ys == tz)|base.B2i32(ty == tz) != 0 {
		goto d7
	}
	tD = cT
d8:
	yW = m.G1
	if yW == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	y6 = m.G1
	if y6 == 1 {
		kS = tu
		kT = tv
		kU = kG
		kV = eL
		kW = i
		kX = fc
		kY = 2
		goto h
	}
	tF = tE
	goto T
d1:
	yb = m.G2
	yc = m.G2
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	*(*int32)(unsafe.Add(a, uint32(yb))) = yd - 16
	ye = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(ye)))
	yf = *(*int32)(unsafe.Add(a, uint32(eM)))
	yg = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	yh = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	yi = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	kH = yf
	kI = yg
	cT = yh
	tx = yi
	goto d2
ea:
	yX = m.G2
	yY = *(*int32)(unsafe.Add(a, uint32(yX)))
	*(*int32)(unsafe.Add(a, uint32(yY))) = 0
	yZ = m.G2
	y0 = m.G2
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)))
	*(*int32)(unsafe.Add(a, uint32(yZ))) = y1 + 4
	y2 = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(y2)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = kH
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = kI
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = kK
	y3 = m.G2
	y4 = m.G2
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	*(*int32)(unsafe.Add(a, uint32(y3))) = y5 + 16
	tE = 0
	goto x
d3:
	yk = m.G2
	yl = m.G2
	ym = *(*int32)(unsafe.Add(a, uint32(yl)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = ym - 4
	yn = m.G2
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	ty = yp
	goto d4
d5:
	yr = m.G0
	kJ = yr - 16
	m.G0 = kJ
	*(*int32)(unsafe.Add(a, uint32(kJ)+12)) = cT
	kK = kJ
	goto d6
d7:
	yt = m.G1
	if yt == 2 {
		goto eb
	}
	eN = kH
	kM = cT
	kN = kI
ec:
	yB = m.G1
	yC = m.G1
	if yC == 2 {
		goto ed
	}
	tA = 0
ee:
	if base.B2i32(yB == 0)|base.B2i32(tA == 0) != 0 {
		goto ef
	}
	tB = eN
eg:
	yL = m.G1
	if yL == 0 {
		tC = tB
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	yV = m.G1
	if yV == 1 {
		goto ea
	}
	tD = tC
	goto d8
eb:
	yu = m.G2
	yv = m.G2
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	*(*int32)(unsafe.Add(a, uint32(yu))) = yw - 12
	yx = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(yx)))
	yy = *(*int32)(unsafe.Add(a, uint32(kL)))
	yz = *(*int32)(unsafe.Add(a, uint32(kL)+4))
	yA = *(*int32)(unsafe.Add(a, uint32(kL)+8))
	eN = yy
	kM = yA
	kN = yz
	goto ec
eh:
	yM = m.G2
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	*(*int32)(unsafe.Add(a, uint32(yN))) = 0
	yO = m.G2
	yP = m.G2
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yQ + 4
	yR = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(yR)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = eN
	*(*int32)(unsafe.Add(a, uint32(kO)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(kO)+8)) = kM
	yS = m.G2
	yT = m.G2
	yU = *(*int32)(unsafe.Add(a, uint32(yT)))
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU + 12
	tC = 0
	goto y
ed:
	yD = m.G2
	yE = m.G2
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	*(*int32)(unsafe.Add(a, uint32(yD))) = yF - 4
	yG = m.G2
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = *(*int32)(unsafe.Add(a, uint32(yH)))
	tA = yI
	goto ee
ef:
	m.StepsLeft = b - 1
	yJ = Fn6024(m, eN, 2147483647, kN, kM)
	a = m.M
	b = m.StepsLeft
	yK = m.G1
	if yK == 1 {
		goto eh
	}
	tB = yJ
	goto eg
d9:
	m.G0 = kK + 16
	tE = tD
	goto x
U:
	kP = tF
	cU = eL
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = aQ + kP
	tG = 3
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[124]))))
	kQ = c + 128
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(y8+kQ))))
	tI = 2
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tH)>>(uint(tI)%32)))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eP+tG))) = uint8(y9)
	za = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[123]))))
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(za+kQ))))
	kR = 63
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(tJ&kR)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(zb)
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[126]))))
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(zc+kQ))))
	tK = zd << 8
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tK|tH<<16)>>12)&kR)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eP+tI))) = uint8(ze)
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tJ|tK)>>6)&kR)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eP+1))) = uint8(zf)
	tL = kP + 4
	tM = cU + tG
	if tM != 0 {
		kP = tL
		cU = tM
		goto ei
	}
	eQ = aQ + tL
	zg = 0
	*(*uint8)(unsafe.Add(a, uint32(eQ+3))) = uint8(zg)
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tN)>>4))+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eQ+2))) = uint8(zh)
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	tP = 63
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(tO&tP)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(zi)
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(tO|tN<<8)>>6)&tP)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(eQ+1))) = uint8(zj)
	tQ = aQ
	goto V
W:
	m.G0 = c + 272
	m.StepsLeft = b
	return g
}
