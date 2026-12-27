package p42

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p32"
	"math"
	"unsafe"
)

func Fn151(m *base.Module, l0 int32) int32 {
	return 36
}
func Fn206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, gw, gx, gy, gz, gA, E, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, f, Z, d, eR, bF, eS, ax, db, aZ, ay int32
	var az, a0, a1, a2, aA, gQ, gR, gS, gT, gU, gV, gW, g, gX, eT, eU int32
	var dc, e, gY, eV, gZ, g0, c, g1, g2, bG, g3, bH, g4, dd, g5, a3 int32
	var de, g6, df, a4, g7, dg, aB, eW, g8, eX, bI, dh, g9, bJ, ak, X int32
	var T, R, F, G, H, A, I, B, C, ha, hb, eY, hc, hd, eZ, e0 int32
	var e1, e2, di, dj, he, a5, hf, hg, hh, hi, hj, a6, hk, hl, hm, hn int32
	var ho, bK, a7, e3, e4, e5, hp, hq, hr, hs, ht, hu, hv, dk, hw, hx int32
	var e6, hy, hz, af, dl, hA, hB, hC, bL, dm, hD, e7, e8, hE, hF, dn int32
	var hG, hH, hI, do, dp, dq, hJ, dr, hK, hL, hM, e9, fa, fb, fc, hN int32
	var hO, hP, hQ, hR, hS, a8, hT, hU, hV, hW, hX, bM, hY, hZ, bN, h0 int32
	var h1, h2, bO, h3, h4, bP, h5, h6, h7, aC, fd, h8, bQ, h9, ia, ib int32
	var ic, fe, ag, id, ff, K, ds, ie, ig, fg, fh, fi, fj, aD, fk, fl int32
	var fm, fn, fo, ih, bR, a9, ii, fp, ij, ik, bS, il, fq, aE, aF, im int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, in, io, bT, ip int32
	var iq, ir, ba, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, is, it int32
	var iu, fr, fs, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, iv, iw, b5 int32
	var b6, ix, iy, iz, ft, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var iA, iB, b7, iC, iD, iE, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, iF, fu, d0, al, am, aG, aH, Y, aI, aJ, aK, aL, aM, aN int32
	var iG, iH, ck, iI, iJ, iK, cl, iL, iM, cm, iN, iO, iP, iQ, fv, fw int32
	var iR, fx, fy, d1, fz, fA, fB, bb, cn, fC, bc, co, bd, cp, cq, iS int32
	var iT, cr, cs, ct, be, cu, iU, iV, iW, cv, iX, fD, fE, fF, aa, z int32
	var U, bf, an, V, ao, ab, ac, O, P, iY, cw, iZ, cx, i0, cy, i1 int32
	var fG, i2, i3, d2, i4, d3, fH, i5, cz, cA, fI, fJ, fK, cB, bg, i6 int32
	var i7, cC, ap, i8, i9, ja, ah, jb, ai, cD, jc, jd, fL, fM, cE, d4 int32
	var aq, je, ad, jf, jg, jh, ar, bh, cF, bi, cG, cH, bj, cI, ji, d5 int32
	var d6, jj, jk, cJ, jl, fN, fO, d7, aO, as, d8, d9, at, ea, jm, cK int32
	var aP, aQ, aR, aS, aT, jn, jo, jp, cL, jq, jr, ae, js, jt, ju, au int32
	var bk, cM, jv, eb, ec, jw, jx, ed, jy, jz, jA, jB, fP, jC, fQ, fR int32
	var fS, fT, ee, cN, cO, cP, cQ, cR, cS, cT, jD, ef, jE, jF, fU, eg int32
	var fV, fW, av, fX, fY, fZ, f0, f1, f2, jG, cU, cV, jH, f3, jI, jJ int32
	var cW, jK, f4, bl, bm, jL, jM, jN, f5, cX, cY, bn, jO, f6, f7, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, jP, jQ, cZ, c0, jR, jS int32
	var jT, f8, f9, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, jU, jV int32
	var c1, c2, jW, jX, jY, c3, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, jZ, j0, c4, j1, j2, j3, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, j4, j5, eD, j6, j7, j8, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, j9, ka, kb, kc, kd, ke int32
	var J, kf, kg, kh int32
	var gn, ki, kj, aU, aV, gp, aw, aj, kk, W, bA, eE, eF, gq, L, S float64
	var eG, eH, eI, c5, c6, eJ, eK, eL, eM, bB, c7, gr, aW, aX, c8, c9 float64
	var gs, D, bC, kl, km, kn, gt, Q, aY, da, eN, eO, eP, eQ, bD, bE float64
	var gu, gv, x, y float64
	_ = hK
	N = 0
	gn = float64(0)
	gw = m.G1
	if gw == 2 {
		goto v
	}
	f = l0
	Z = l1
	d = l2
	eR = N
	bF = N
	eS = N
	ax = N
	db = N
	aZ = N
	ay = N
	az = N
	a0 = N
	a1 = N
	a2 = N
	aA = N
	aU = gn
	aV = gn
w:
	gQ = m.G1
	if gQ == 2 {
		goto x
	}
	g = N
y:
	gX = m.G1
	if gX == 0 {
		goto z
	}
	dc = eR
	e = eS
A:
	gY = m.G1
	eV = 0
	if base.B2i32(gY == eV)|base.B2i32(g == eV) != 0 {
		goto B
	}
	c = db
C:
	g1 = m.G1
	if g1 == 0 {
		goto D
	}
	bG = dc
E:
	g3 = m.G1
	if g3 == 0 {
		goto F
	}
	ak = Z
	X = bG
	T = bF
	R = ax
	F = aZ
	G = ay
	H = az
	A = a0
	I = a1
	B = a2
	C = aA
	aw = aU
	aj = aV
G:
	ha = m.G1
	if ha == 0 {
		goto H
	}
I:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
	W = aw
K:
	hd = m.G1
	if hd == 0 {
		goto L
	}
	dj = ak
	eF = aj
M:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
O:
	hX = m.G1
	if hX != 0 {
		goto P
	}
	gq = float64(2.299161e+06)
Q:
	bM = dj
	L = gq
	S = eF
d:
	hY = m.G1
	if hY == 0 {
		goto R
	}
	bN = bM
S:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	bO = bN
U:
	h3 = m.G1
	if h3 == 0 {
		goto V
	}
	bP = bO
W:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	aC = X
Y:
	fd = 1
	h8 = m.G1
	if h8 != 0 {
		goto Z
	}
	bQ = base.B2i32(aC&fd == 0)
aa:
	h9 = m.G1
	if bQ|h9 == 0 {
		ag = aC >> (uint(fd) % 32)
		goto ab
	}
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
	fe = bQ
ad:
	ag = fe
ab:
	id = m.G1
	if id == 0 {
		goto ae
	}
	K = aC
	ds = T
af:
	ie = m.G1
	if ie == 0 {
		goto ag
	}
	bR = ds
	a9 = R
ah:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
	bS = bR
aj:
	il = m.G1
	if bS != 0 {
		goto ak
	}
	fq = 1
al:
	if fq == 0 {
		b8 = f
		b9 = ag
		ca = K
		cb = bS
		cc = a9
		cd = F
		ce = G
		cf = H
		cg = A
		ch = I
		ci = B
		cj = C
		bB = L
		c7 = S
		goto e
	}
	aE = bS
	aF = a9
f:
	im = m.G1
	if im == 0 {
		goto am
	}
	du = ag
	dv = K
	dw = aE
	dx = aF
	dy = F
	dz = G
	dA = H
	dB = A
	dC = I
	dD = B
	dE = C
	eH = L
	eI = S
an:
	in = m.G1
	if in == 0 {
		goto ao
	}
	bT = f
ap:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
ar:
	ir = m.G1
	if ir == 0 {
		goto as
	}
	ba = bT
	bU = du
	bV = dv
	bW = dw
	bX = dx
	bY = dy
	bZ = dz
	b0 = dA
	b1 = dB
	b2 = dC
	b3 = dD
	b4 = dE
	c5 = eH
	c6 = eI
k:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(g == 8) != 0 {
		goto at
	}
au:
	iu = m.G1
	if iu == 0 {
		goto av
	}
	fr = ba
	fs = bU
	dF = bV
	dG = bW
	dH = bX
	dI = bY
	dJ = bZ
	dK = b0
	dL = b1
	dM = b2
	dN = b3
	dO = b4
	eJ = c5
	eK = c6
aw:
	iv = m.G1
	if iv == 0 {
		goto ax
	}
	b5 = fr
	b6 = fs
ay:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(g == 9) != 0 {
		goto az
	}
aA:
	iz = m.G1
	if iz == 0 {
		goto aB
	}
	ft = b5
	dP = b6
	dQ = dF
	dR = dG
	dS = dH
	dT = dI
	dU = dJ
	dV = dK
	dW = dL
	dX = dM
	dY = dN
	dZ = dO
	eL = eJ
	eM = eK
aC:
	iA = m.G1
	if iA == 0 {
		goto aD
	}
	b7 = ft
aE:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(g == 10) != 0 {
		goto aF
	}
aG:
	iE = m.G1
	if iE == 0 {
		goto aH
	}
	b8 = b7
	b9 = dP
	ca = dQ
	cb = dR
	cc = dS
	cd = dT
	ce = dU
	cf = dV
	cg = dW
	ch = dX
	ci = dY
	cj = dZ
	bB = eL
	c7 = eM
e:
	iF = m.G1
	if iF == 0 {
		goto aI
	}
	fu = ca
	gr = c7
aJ:
	d0 = b8
	al = b9
	am = fu
	aG = cb
	aH = cc
	Y = cd
	aI = ce
	aJ = cf
	aK = cg
	aL = ch
	aM = ci
	aN = cj
	aW = bB
	aX = gr
l:
	iG = m.G1
	if iG == 0 {
		goto aK
	}
	ck = d0
aL:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(g == 11) != 0 {
		goto aM
	}
	cl = ck
aN:
	iL = m.G1
	if iL == 0 {
		goto aO
	}
	cm = cl
aP:
	iN = m.G1
	if iN|cm != 0 {
		goto aQ
	}
	fw = Y >> 1
aR:
	iR = m.G1
	if iR == 0 {
		goto aS
	}
	fx = cm
	fy = aH
aT:
	d1 = fx
	fz = al
	fA = am
	fB = aG
	bb = fy
	cn = Y
	fC = aI
	bc = fw
	co = aK
	bd = aL
	cp = aM
	cq = aN
	c8 = aW
	c9 = aX
aU:
	iS = m.G1
	if iS == 0 {
		goto aV
	}
	cr = d1
	cs = fz
	ct = fA
	be = fB
	cu = fC
aW:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
	cv = cr
aY:
	iX = m.G1
	if iX == 0 {
		goto aZ
	}
	fE = cv
a0:
	fF = fE
	aa = cs
	z = ct
	U = be
	bf = bb
	an = cn
	V = cu
	ao = bc
	ab = co
	ac = bd
	O = cp
	P = cq
	gs = c8
	D = c9
a1:
	iY = m.G1
	if iY == 0 {
		goto a2
	}
	cw = fF
	bC = gs
a3:
	iZ = m.G1
	if iZ == 0 {
		goto a4
	}
	cx = cw
a5:
	i0 = m.G1
	if i0 == 0 {
		goto a6
	}
	cy = cx
a7:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(g == 14) != 0 {
		goto a8
	}
	d2 = cy
a9:
	i4 = m.G1
	if i4 == 0 {
		goto ba
	}
	fH = d2
bb:
	i5 = m.G1
	if i5 == 0 {
		goto bc
	}
	fJ = fH
	fK = bf
	gt = bC
bd:
	cB = fJ
	bg = fK
	Q = gt
g:
	i6 = m.G1
	if i6 == 0 {
		goto be
	}
	cC = cB
	ap = bg
bf:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 15) != 0 {
		goto bg
	}
bh:
	ja = m.G1
	if ja == 0 {
		goto bi
	}
	bh = cC
	cF = aa
	bi = U
	cG = ap
	cH = an
	bj = V
	cI = ao
bj:
	ji = m.G1
	if ji == 0 {
		goto bk
	}
	d6 = cG
bl:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(g == 16) != 0 {
		goto bm
	}
bn:
	cJ = d6
m:
	jl = m.G1
	if jl == 0 {
		goto bo
	}
	d7 = bh
	aO = cF
	as = bi
	d8 = cJ
	d9 = cH
	at = bj
	ea = cI
	aY = Q
n:
	jm = m.G1
	if jm == 0 {
		goto bp
	}
	cK = d7
	aP = d8
	aQ = d9
	aR = ea
	aS = ab
	aT = ac
bq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(g == 17) != 0 {
		goto br
	}
	cL = cK
bs:
	jq = m.G1
	if jq == 0 {
		goto bt
	}
	bk = cL
	cM = aO
bu:
	jv = m.G1
	if jv == 0 {
		goto bv
	}
	ec = cM
bw:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(g == 18) != 0 {
		goto bx
	}
by:
	ed = ec
o:
	jy = m.G1
	if jy == 0 {
		goto bz
	}
	fR = bk
	fS = ed
bA:
	fT = fR
	ee = fS
	cN = as
	cO = aP
	cP = aQ
	cQ = at
	cR = aR
	cS = aS
	cT = aT
	da = aY
bB:
	jD = m.G1
	if jD != 0 {
		goto bC
	}
	ef = base.B2i32(z == 0)
bD:
	jE = m.G1
	if jE == 0 {
		goto bE
	}
	cU = ef
	cV = ee
bF:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(g == 19) != 0 {
		goto bG
	}
	cW = cU
bH:
	jK = m.G1
	if cW != 0 {
		goto bI
	}
	f4 = 1
bJ:
	if f4 == 0 {
		cX = cW
		cY = cV
		bn = d
		goto h
	}
	bl = cW
	bm = cV
i:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(g == 20) != 0 {
		goto bK
	}
	f5 = d
bL:
	cX = bl
	cY = bm
	bn = f5
h:
	jO = m.G1
	if jO == 0 {
		goto bM
	}
	f6 = cX
	f7 = cY
	eh = bn
	ei = z
	ej = cN
	ek = cO
	el = cP
	em = cQ
	en = cR
	eo = cS
	ep = cT
	eq = O
	er = P
	eN = da
	eO = D
bN:
	jP = m.G1
	if jP == 0 {
		goto bO
	}
	cZ = f6
	c0 = f7
bP:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(g == 21) != 0 {
		goto bQ
	}
bR:
	jT = m.G1
	if jT == 0 {
		goto bS
	}
	f8 = cZ
	f9 = c0
	es = eh
	et = ei
	eu = ej
	ev = ek
	ew = el
	ex = em
	ey = en
	ez = eo
	eA = ep
	eB = eq
	eC = er
	eP = eN
	eQ = eO
bT:
	jU = m.G1
	if jU == 0 {
		goto bU
	}
	c1 = f8
	c2 = f9
bV:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 22) != 0 {
		goto bW
	}
bX:
	jY = m.G1
	if jY == 0 {
		goto bY
	}
	c3 = c1
	bo = c2
	bp = es
	bq = et
	br = eu
	bs = ev
	bt = ew
	bu = ex
	bv = ey
	bw = ez
	bx = eA
	by = eB
	bz = eC
	bD = eP
	bE = eQ
j:
	jZ = m.G1
	if jZ == 0 {
		goto bZ
	}
	c4 = c3
b0:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(g == 23) != 0 {
		goto b1
	}
b2:
	j3 = m.G1
	if j3 == 0 {
		goto b3
	}
	ga = c4
	gb = bo
	gc = bp
	gd = bq
	ge = br
	gf = bs
	gg = bt
	gh = bu
	gi = bv
	gj = bw
	gk = bx
	gl = by
	gm = bz
	gu = bD
	gv = bE
b4:
	j4 = m.G1
	if j4 == 0 {
		goto b5
	}
	eD = ga
b6:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 24) != 0 {
		goto b7
	}
b8:
	j8 = m.G1
	if j8 == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 76
	gA = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	gC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(E)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(E)+20))
	ki = *(*float64)(unsafe.Add(a, uint32(E)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(E)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(E)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+44))
	kj = *(*float64)(unsafe.Add(a, uint32(E)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(E)+56))
	gL = *(*int32)(unsafe.Add(a, uint32(E)+60))
	gM = *(*int32)(unsafe.Add(a, uint32(E)+64))
	gN = *(*int32)(unsafe.Add(a, uint32(E)+68))
	gO = *(*int32)(unsafe.Add(a, uint32(E)+72))
	gP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f = gB
	Z = gP
	d = gC
	eR = gD
	bF = gE
	eS = gF
	ax = gG
	db = gH
	aZ = gI
	ay = gJ
	az = gK
	a0 = gL
	a1 = gM
	a2 = gN
	aA = gO
	aU = ki
	aV = kj
	goto w
a:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = w
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = e
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = q
	*(*float64)(unsafe.Add(a, uint32(J)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = v
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 76
	m.StepsLeft = b
	return 0
x:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	g = gW
	goto y
z:
	eT = m.G0
	eU = eT - 112
	m.G0 = eU
	dc = eT
	e = eU
	goto A
B:
	m.StepsLeft = b - 1
	gZ = Fn2338(m, d, 17127700)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		h = f
		i = Z
		j = d
		k = dc
		l = bF
		n = ax
		o = db
		p = aZ
		q = ay
		r = az
		s = a0
		t = a1
		u = a2
		v = aA
		x = aU
		y = aV
		w = 0
		goto a
	}
	c = gZ
	goto C
D:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bG = g2 & 128
	goto E
F:
	if bG != 0 {
		du = Z
		dv = bG
		dw = bF
		dx = ax
		dy = aZ
		dz = ay
		dA = az
		dB = a0
		dC = a1
		dD = a2
		dE = aA
		eH = aU
		eI = aV
		goto an
	}
	bH = 0
	g4 = base.B2i32(f < bH)
	if f < bH {
		ba = f
		bU = Z
		bV = bH
		bW = g4
		bX = ax
		bY = aZ
		bZ = ay
		b0 = az
		b1 = a0
		b2 = a1
		b3 = a2
		b4 = aA
		c5 = aU
		c6 = aV
		goto k
	}
	dd = 2
	if f != 0 {
		goto ca
	}
	a3 = bH
	de = dd
cb:
	if uint32(f) <= uint32(a3) {
		df = dd
		a4 = a3
		goto cc
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a3<<2+Z)))
	df = g6
	a4 = a3 + 1
cc:
	if uint32(f) <= uint32(a4) {
		goto cd
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a4<<2+Z)))
	dg = g7
	aB = a4 + 1
ce:
	if uint32(f) <= uint32(aB) {
		goto cf
	}
	eW = aB << 2
	g8 = *(*int32)(unsafe.Add(a, uint32(eW+Z)))
	eX = eW
	bI = aB + 1
	dh = g8
cg:
	g9 = base.B2i32(f != bI)
	if f != bI {
		ba = f
		bU = g9
		bV = eX
		bW = bI
		bX = ax
		bY = df
		bZ = ay
		b0 = az
		b1 = dg
		b2 = de
		b3 = dh
		b4 = aA
		c5 = aU
		c6 = aV
		goto k
	}
	gp = float64(2.299161e+06)
	bJ = 1
	ak = bJ
	X = bJ
	T = -9423
	R = f
	F = df
	G = bJ
	H = f
	A = dg
	I = de
	B = dh
	C = f - bJ
	aw = gp
	aj = gp
	goto G
ca:
	g5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a3 = 1
	de = g5
	goto cb
cd:
	dg = 2
	aB = a4
	goto ce
cf:
	eX = aB
	bI = aB
	dh = dd
	goto cg
H:
	switch C {
	case 0:
		d1 = f
		fz = ak
		fA = X
		fB = T
		bb = R
		cn = F
		fC = G
		bc = H
		co = A
		bd = I
		cp = B
		cq = C
		c8 = aw
		c9 = aj
		goto aU
	case 1:
		d0 = f
		al = ak
		am = X
		aG = T
		aH = R
		Y = F
		aI = G
		aJ = H
		aK = A
		aL = I
		aM = B
		aN = C
		aW = aw
		aX = aj
		goto l
	case 2:
		bM = ak
		L = aw
		S = aj
		goto d
	case 3:
	default:
		fF = f
		aa = ak
		z = X
		U = T
		bf = R
		an = F
		V = G
		ao = H
		ab = A
		ac = I
		O = B
		P = C
		gs = aw
		D = aj
		goto a1
	}
	goto I
J:
	m.StepsLeft = b - 1
	kk = Fn4095(m, B)
	a = m.M
	b = m.StepsLeft
	eY = 1
	hc = m.G1
	if hc == eY {
		h = f
		i = ak
		j = d
		k = X
		l = T
		n = R
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = aw
		y = aj
		w = eY
		goto a
	}
	W = kk
	goto K
L:
	eZ = base.F64_ne(W, W)
	if eZ != 0 {
		di = eZ
		eE = aj
		goto p
	}
	bA = base.F64_abs(W)
	e0 = base.F64_eq(bA, math.Float64frombits(uint64(0x7ff0000000000000)))
	if e0 != 0 {
		bM = e0
		L = W
		S = bA
		goto d
	}
	e1 = base.F64_lt(W, float64(2.298874e+06))
	if e1 != 0 {
		di = e1
		eE = bA
		goto p
	}
	e2 = base.B2i32(base.F64_gt(W, float64(2.426355e+06)) == 0)
	if base.F64_gt(W, float64(2.426355e+06)) == 0 {
		bM = e2
		L = W
		S = bA
		goto d
	}
	di = e2
	eE = bA
p:
	dj = di
	eF = eE
	goto M
N:
	a5 = 0
	hf = m.G1
	if hf == 2 {
		goto ch
	}
	bK = 16868619
	a7 = a5
	e3 = a5
	e4 = a5
	e5 = a5
ci:
	hp = m.G1
	if hp == 2 {
		goto cj
	}
	dk = a5
ck:
	hw = m.G1
	if hw == 0 {
		goto cl
	}
	af = e3
	dl = e4
cm:
	hA = m.G1
	if hA == 0 {
		goto cn
	}
	bL = dl
	dm = e5
co:
	hD = m.G1
	e7 = 0
	if base.B2i32(hD == e7)|base.B2i32(dk == e7) != 0 {
		goto cp
	}
	dn = a7
cq:
	hG = m.G1
	if hG == 0 {
		goto cr
	}
	do = bK
	dp = dn
	dq = bL
cs:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(dk == 1) != 0 {
		goto ct
	}
q:
	hM = m.G1
	if hM == 0 {
		goto cu
	}
r:
	hW = m.G1
	if hW == 1 {
		h = f
		i = dj
		j = d
		k = X
		l = T
		n = R
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = W
		y = eF
		w = 2
		goto a
	}
	goto O
ch:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(a6)))
	hl = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	bK = hk
	a7 = ho
	e3 = hl
	e4 = hm
	e5 = hn
	goto ci
s:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = fc
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = e9
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = dm
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	goto r
cj:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	dk = hv
	goto ck
cl:
	hx = m.G0
	e6 = hx - 16
	m.G0 = e6
	m.StepsLeft = b - 1
	hy = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	af = e6
	dl = base.B2i32(hz&-3 == 0)
	goto cm
cn:
	if dl != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = a7
	m.StepsLeft = b - 1
	hB = Fn6351(m, af+8)
	a = m.M
	b = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bL = hB
	dm = hC
	goto co
cp:
	e8 = 0
	m.StepsLeft = b - 1
	hE = Fn2318(m, e8, bL, dm, bK, a7)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		e9 = bK
		fa = a7
		fb = bL
		fc = e8
		goto s
	}
	dn = hE
	goto cq
cr:
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dn
	hI = *(*int32)(unsafe.Add(a, _consts[2]))
	do = hH
	dp = hI
	dq = af + 12
	goto cs
ct:
	dr = 1
	m.StepsLeft = b - 1
	hK = Fn6250(m, do, dp, dr, dq)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == dr {
		e9 = do
		fa = dp
		fb = dq
		fc = dr
		goto s
	}
	goto q
cu:
	m.G0 = af + 16
	goto r
P:
	gq = W
	goto Q
R:
	hZ = *(*int32)(unsafe.Add(a, _consts[3]))
	bN = hZ
	goto S
T:
	m.StepsLeft = b - 1
	h1 = Fn4051(m, A, bN)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		h = f
		i = bN
		j = d
		k = X
		l = T
		n = R
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = L
		y = S
		w = 3
		goto a
	}
	bO = h1
	goto U
V:
	h4 = base.B2i32(bO&-3 == 0)
	if bO&-3 == 0 {
		fr = f
		fs = h4
		dF = X
		dG = T
		dH = R
		dI = F
		dJ = G
		dK = H
		dL = A
		dM = I
		dN = B
		dO = C
		eJ = L
		eK = S
		goto aw
	}
	bP = e + 108
	goto W
X:
	m.StepsLeft = b - 1
	h6 = Fn307(m, A, bP)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		h = f
		i = bP
		j = d
		k = X
		l = T
		n = R
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = L
		y = S
		w = 4
		goto a
	}
	aC = h6
	goto Y
Z:
	bQ = bP
	goto aa
ac:
	m.StepsLeft = b - 1
	ib = Fn3881(m, aC)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		h = f
		i = bQ
		j = d
		k = aC
		l = T
		n = R
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = L
		y = S
		w = 5
		goto a
	}
	fe = ib
	goto ad
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+108))
	K = ff
	ds = base.B2i32(ff == 0)
	goto af
ag:
	if ds != 0 {
		goto t
	}
	if K&3 != 0 {
		goto t
	}
	ig = *(*int32)(unsafe.Add(a, uint32(K)))
	aD = R
	fk = ig & 31
cv:
	fl = fk - 10
	switch fl {
	case 0:
		aE = fl
		aF = aD
		goto f
	default:
	case 5:
		goto cw
	case 11:
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 1
	ih = *(*int32)(unsafe.Add(a, _consts[4]))
	bR = ih
	a9 = e + 80
	goto ah
cw:
	fn = *(*int32)(unsafe.Add(a, uint32(K+8)))
	fo = base.B2i32(fn != 1)
	if fn != 1 {
		aE = fo
		aF = aD
		goto f
	}
	b8 = f
	b9 = ag
	ca = K
	cb = fo
	cc = aD
	cd = F
	ce = G
	cf = H
	cg = A
	ch = I
	ci = B
	cj = C
	bB = L
	c7 = S
	goto e
cx:
	fm = base.B2i32(uint32(K) < 2)
	if uint32(K) < 2 {
		b8 = f
		b9 = ag
		ca = K
		cb = fm
		cc = aD
		cd = F
		ce = G
		cf = H
		cg = A
		ch = I
		ci = B
		cj = C
		bB = L
		c7 = S
		goto e
	}
	aE = fm
	aF = aD
	goto f
t:
	fg = base.I32_rotl(K, int32(31))
	fh = base.B2i32(5 < uint32(fg))
	fi = 1
	if fi<<(uint(fg)%32)&43 != 0 {
		goto cz
	}
	fj = fi
cA:
	if fj == 0 {
		goto cy
	}
	aD = fh
	fk = K&1 | 20
	goto cv
cz:
	fj = fh
	goto cA
ai:
	fp = 1
	m.StepsLeft = b - 1
	ij = Fn6295(m, K, bR, fp, a9)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == fp {
		h = f
		i = ag
		j = d
		k = K
		l = bR
		n = a9
		o = c
		p = F
		q = G
		r = H
		s = A
		t = I
		u = B
		v = C
		x = L
		y = S
		w = 6
		goto a
	}
	bS = ij
	goto aj
ak:
	fq = il
	goto al
am:
	eG = *(*float64)(unsafe.Add(a, _consts[5]))
	dt = base.F64_lt(eG, base.F64_convert_i32_u(f))
	if dt != 0 {
		ft = dt
		dP = ag
		dQ = K
		dR = aE
		dS = aF
		dT = F
		dU = G
		dV = H
		dW = A
		dX = I
		dY = B
		dZ = C
		eL = eG
		eM = L
		goto aC
	}
	d0 = dt
	al = ag
	am = K
	aG = aE
	aH = aF
	Y = F
	aI = G
	aJ = H
	aK = A
	aL = I
	aM = B
	aN = C
	aW = eG
	aX = L
	goto l
ao:
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = io
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2311(m, bT, 16867735, 0)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		h = bT
		i = du
		j = d
		k = dv
		l = dw
		n = dx
		o = c
		p = dy
		q = dz
		r = dA
		s = dB
		t = dC
		u = dD
		v = dE
		x = eH
		y = eI
		w = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn6149(m, ba, 0, 4)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		h = ba
		i = bU
		j = d
		k = bV
		l = bW
		n = bX
		o = c
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = b3
		v = b4
		x = c5
		y = c6
		w = 8
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 16780252
	iw = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = iw
	b6 = e + 32
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2311(m, b5, 16925059, b6)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		h = b5
		i = b6
		j = d
		k = dF
		l = dG
		n = dH
		o = c
		p = dI
		q = dJ
		r = dK
		s = dL
		t = dM
		u = dN
		v = dO
		x = eJ
		y = eK
		w = 9
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	iB = *(*int32)(unsafe.Add(a, _consts[6]))
	b7 = iB
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2311(m, b7, 16823305, 0)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		h = b7
		i = dP
		j = d
		k = dQ
		l = dR
		n = dS
		o = c
		p = dT
		q = dU
		r = dV
		s = dW
		t = dX
		u = dY
		v = dZ
		x = eL
		y = eM
		w = 10
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	fu = 1
	gr = bB
	goto aJ
aK:
	iH = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = iH
	goto aL
aM:
	m.StepsLeft = b - 1
	iJ = Fn4051(m, Y, ck)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		h = ck
		i = al
		j = d
		k = am
		l = aG
		n = aH
		o = c
		p = Y
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = aN
		x = aW
		y = aX
		w = 11
		goto a
	}
	cl = iJ
	goto aN
aO:
	iM = base.B2i32(cl&-3 == 0)
	if cl&-3 == 0 {
		f6 = iM
		f7 = al
		eh = d
		ei = am
		ej = aG
		ek = aH
		el = Y
		em = aI
		en = aJ
		eo = aK
		ep = aL
		eq = aM
		er = aN
		eN = aW
		eO = aX
		goto bN
	}
	cm = base.B2i32(Y&1 == 0)
	goto aP
aQ:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(g == 12) != 0 {
		goto cB
	}
	fv = aJ
cC:
	fw = fv
	goto aR
cB:
	m.StepsLeft = b - 1
	iP = Fn3881(m, Y)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		h = cm
		i = al
		j = d
		k = am
		l = aG
		n = aH
		o = c
		p = Y
		q = aI
		r = aJ
		s = aK
		t = aL
		u = aM
		v = aN
		x = aW
		y = aX
		w = 12
		goto a
	}
	fv = iP
	goto cC
aS:
	fx = am
	fy = al
	goto aT
aV:
	iT = *(*int32)(unsafe.Add(a, _consts[3]))
	cr = iT
	cs = bc
	ct = d1
	be = bd
	cu = bb
	goto aW
aX:
	m.StepsLeft = b - 1
	iV = Fn4051(m, be, cr)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		h = cr
		i = cs
		j = d
		k = ct
		l = be
		n = bb
		o = c
		p = cn
		q = cu
		r = bc
		s = co
		t = bd
		u = cp
		v = cq
		x = c8
		y = c9
		w = 13
		goto a
	}
	cv = iV
	goto aY
aZ:
	fD = base.B2i32(cv&-3 == 0)
	if cv&-3 == 0 {
		f8 = fD
		f9 = cs
		es = d
		et = ct
		eu = be
		ev = bb
		ew = cn
		ex = cu
		ey = bc
		ez = co
		eA = bd
		eB = cp
		eC = cq
		eP = c8
		eQ = c9
		goto bT
	}
	fE = fD
	goto a0
a2:
	cw = base.F64_eq(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000)))
	bC = D
	goto a3
a4:
	if cw != 0 {
		cB = cw
		bg = bf
		Q = bC
		goto g
	}
	cx = U & 1
	goto a5
a6:
	if cx != 0 {
		fH = cx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	cy = e + 16
	goto a7
a8:
	fG = 1
	m.StepsLeft = b - 1
	i2 = Fn6295(m, U, 60, fG, cy)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == fG {
		h = cy
		i = aa
		j = d
		k = z
		l = U
		n = bf
		o = c
		p = an
		q = V
		r = ao
		s = ab
		t = ac
		u = O
		v = P
		x = bC
		y = D
		w = 14
		goto a
	}
	d2 = i2
	goto a9
ba:
	if d2 != 0 {
		goto cD
	}
	d3 = 18573040
cE:
	kl = *(*float64)(unsafe.Add(a, uint32(d3)))
	cB = d3
	bg = bf
	Q = kl
	goto g
cD:
	d3 = 18573032
	goto cE
bc:
	cz = U >> 1
	cA = base.B2i32(1581 < cz)
	if cA == 0 {
		goto cF
	}
	fI = base.B2i32(uint32(cz) < 1931)
	if uint32(cz) < 1931 {
		d7 = fI
		aO = aa
		as = U
		d8 = cA
		d9 = an
		at = V
		ea = ao
		aY = bC
		goto n
	}
	kn = *(*float64)(unsafe.Add(a, _consts[7]))
	fJ = fI
	fK = cA
	gt = kn
	goto bd
cF:
	km = *(*float64)(unsafe.Add(a, _consts[5]))
	cB = cz
	bg = cA
	Q = km
	goto g
be:
	i7 = base.B2i32(base.F64_lt(Q, float64(0)) == 0)
	if base.F64_lt(Q, float64(0)) == 0 {
		d7 = i7
		aO = aa
		as = U
		d8 = bg
		d9 = an
		at = V
		ea = ao
		aY = Q
		goto n
	}
	cC = e + 104
	ap = e + 100
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn304(m, U, float64(-1), cC, ap)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		h = cC
		i = aa
		j = d
		k = z
		l = U
		n = ap
		o = c
		p = an
		q = V
		r = ao
		s = ab
		t = ac
		u = O
		v = P
		x = Q
		y = D
		w = 15
		goto a
	}
	goto bh
bi:
	if aa < 0 {
		goto cG
	}
	ah = aa
cH:
	jb = base.B2i32(uint32(ah-13) < 4294967284)
	if uint32(ah-13) < 4294967284 {
		c3 = jb
		bo = ah
		bp = d
		bq = z
		br = U
		bs = ap
		bt = an
		bu = V
		bv = ao
		bw = ab
		bx = ac
		by = O
		bz = P
		bD = Q
		bE = D
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+100))
	cD = base.I32_rem_s(ai, int32(100))
	if ai&3 == 0 {
		goto cI
	}
cJ:
	if ai < 0 {
		goto cK
	}
	jd = base.I32_rem_u_s(ai, int32(400))
	fL = jd
cL:
	fM = base.B2i32(fL == 0)
cM:
	cE = *(*int32)(unsafe.Add(a, uint32(fM*52+ah<<2)+uint32(_consts[8])))
	d4 = base.B2i32(V < 0)
	if V < 0 {
		goto cN
	}
	aq = V
cO:
	if aq <= 0 {
		c3 = cE
		bo = ah
		bp = d
		bq = z
		br = ai
		bs = ap
		bt = cD
		bu = aq
		bv = d4
		bw = ab
		bx = ac
		by = O
		bz = P
		bD = Q
		bE = D
		goto j
	}
	je = base.B2i32(cE < aq)
	if cE < aq {
		c3 = je
		bo = ah
		bp = d
		bq = z
		br = ai
		bs = ap
		bt = cD
		bu = aq
		bv = d4
		bw = ab
		bx = ac
		by = O
		bz = P
		bD = Q
		bE = D
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		ar = ad
		goto b
	}
	if ad&3 != 0 {
		ar = ad
		goto b
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if jf&31 != 15 {
		ar = ad
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if jg != 3 {
		ar = ad
		goto b
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	ar = jh
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bh = ar
	cF = ah
	bi = ai
	cG = base.B2i32(ar == 0)
	cH = cD
	bj = aq
	cI = d4
	goto bj
cG:
	ah = aa + 13
	goto cH
cI:
	if cD != 0 {
		fM = 1
		goto cM
	}
	goto cJ
cK:
	jc = base.I32_rem_u_s(ai^-1, int32(400))
	fL = 399 - jc
	goto cL
cN:
	aq = V + cE + 1
	goto cO
bk:
	if cG != 0 {
		cJ = cG
		goto m
	}
	d5 = bh & 3
	if d5 != 0 {
		cJ = d5
		goto m
	}
	d6 = d5
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2721(m, d, bh)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		h = bh
		i = cF
		j = d
		k = z
		l = bi
		n = d6
		o = c
		p = cH
		q = bj
		r = cI
		s = ab
		t = ac
		u = O
		v = P
		x = Q
		y = D
		w = 16
		goto a
	}
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	fN = cF << 22
	fO = fN | bj<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fO
	fT = fO
	ee = fN
	cN = bi
	cO = cJ
	cP = cH
	cQ = bj
	cR = cI
	cS = ab
	cT = ac
	da = Q
	goto bB
bp:
	cK = e + 104
	aP = e + 100
	aQ = e + 88
	aR = e + 96
	aS = e + 84
	aT = e + 92
	goto bq
br:
	m.StepsLeft = b - 1
	jo = Fn305(m, as, aO, at, D, cK, aP, aR, aT, aQ, aS)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		h = cK
		i = aO
		j = d
		k = z
		l = as
		n = aP
		o = c
		p = aQ
		q = at
		r = aR
		s = aS
		t = aT
		u = O
		v = P
		x = aY
		y = D
		w = 17
		goto a
	}
	cL = jo
	goto bs
bt:
	jr = base.B2i32(cL == 0)
	if cL == 0 {
		ga = jr
		gb = aO
		gc = d
		gd = z
		ge = as
		gf = aP
		gg = aQ
		gh = at
		gi = aR
		gj = aS
		gk = aT
		gl = O
		gm = P
		gu = aY
		gv = D
		goto b4
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ae == 0 {
		au = ae
		goto c
	}
	if ae&3 != 0 {
		au = ae
		goto c
	}
	js = *(*int32)(unsafe.Add(a, uint32(ae)))
	if js&31 != 15 {
		au = ae
		goto c
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if jt != 3 {
		au = ae
		goto c
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	au = ju
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	bk = au
	cM = base.B2i32(au == 0)
	goto bu
bv:
	if cM != 0 {
		ed = cM
		goto o
	}
	eb = bk & 3
	if eb != 0 {
		ed = eb
		goto o
	}
	ec = eb
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2721(m, d, bk)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		h = bk
		i = ec
		j = d
		k = z
		l = as
		n = aP
		o = c
		p = aQ
		q = at
		r = aR
		s = aS
		t = aT
		u = O
		v = P
		x = aY
		y = D
		w = 18
		goto a
	}
	goto by
bz:
	jz = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jA
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(D)
	jB = *(*int32)(unsafe.Add(a, uint32(e)+96))
	fP = jB << 22
	jC = *(*int32)(unsafe.Add(a, uint32(e)+92))
	fQ = fP | jC<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fQ
	fR = fQ
	fS = fP
	goto bA
bC:
	ef = fT
	goto bD
bE:
	if ef != 0 {
		goto u
	}
	if z&3 != 0 {
		goto u
	}
	jF = *(*int32)(unsafe.Add(a, uint32(z)))
	av = ee
	fX = jF & 31
cP:
	fY = fX - 10
	switch fY {
	case 0:
		bl = fY
		bm = av
		goto i
	default:
		f2 = av
	case 5:
		goto cQ
	case 11:
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	jG = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = jG
	cV = f2
	goto bF
cQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	f1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		bl = f1
		bm = av
		goto i
	}
	cX = f1
	cY = av
	bn = d
	goto h
cR:
	fZ = base.B2i32(2 <= uint32(z))
	if 2 <= uint32(z) {
		bl = fZ
		bm = av
		goto i
	}
	cX = fZ
	cY = av
	bn = d
	goto h
u:
	fU = base.I32_rotl(z, int32(31))
	eg = base.B2i32(5 < uint32(fU))
	fV = 1
	if fV<<(uint(fU)%32)&43 != 0 {
		goto cT
	}
	fW = fV
cU:
	if fW == 0 {
		f2 = eg
		goto cS
	}
	av = eg
	fX = z&1 | 20
	goto cP
cT:
	fW = eg
	goto cU
bG:
	f3 = 1
	m.StepsLeft = b - 1
	jI = Fn6295(m, z, cU, f3, e)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == f3 {
		h = cU
		i = cV
		j = d
		k = z
		l = cN
		n = cO
		o = c
		p = cP
		q = cQ
		r = cR
		s = cS
		t = cT
		u = O
		v = P
		x = da
		y = D
		w = 19
		goto a
	}
	cW = jI
	goto bH
bI:
	f4 = jK
	goto bJ
bK:
	m.StepsLeft = b - 1
	jM = Fn239(m, d, z)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		h = bl
		i = bm
		j = d
		k = z
		l = cN
		n = cO
		o = c
		p = cP
		q = cQ
		r = cR
		s = cS
		t = cT
		u = O
		v = P
		x = da
		y = D
		w = 20
		goto a
	}
	f5 = jM
	goto bL
bM:
	m.G0 = e + 112
	m.StepsLeft = b
	return bn
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 16835355
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = jQ
	c0 = e + 48
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2311(m, cZ, 16925059, c0)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		h = cZ
		i = c0
		j = eh
		k = ei
		l = ej
		n = ek
		o = c
		p = el
		q = em
		r = en
		s = eo
		t = ep
		u = eq
		v = er
		x = eN
		y = eO
		w = 21
		goto a
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 16817073
	jV = *(*int32)(unsafe.Add(a, _consts[0]))
	c1 = jV
	c2 = e - -64
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2311(m, c1, 16925059, c2)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		h = c1
		i = c2
		j = es
		k = et
		l = eu
		n = ev
		o = c
		p = ew
		q = ex
		r = ey
		s = ez
		t = eA
		u = eB
		v = eC
		x = eP
		y = eQ
		w = 22
		goto a
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	j0 = *(*int32)(unsafe.Add(a, _consts[6]))
	c4 = j0
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn2311(m, c4, 16847285, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		h = c4
		i = bo
		j = bp
		k = bq
		l = br
		n = bs
		o = c
		p = bt
		q = bu
		r = bv
		s = bw
		t = bx
		u = by
		v = bz
		x = bD
		y = bE
		w = 23
		goto a
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	j5 = *(*int32)(unsafe.Add(a, _consts[6]))
	eD = j5
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn2311(m, eD, 16847285, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		h = eD
		i = gb
		j = gc
		k = gd
		l = ge
		n = gf
		o = c
		p = gg
		q = gh
		r = gi
		s = gj
		t = gk
		u = gl
		v = gm
		x = gu
		y = gv
		w = 24
		goto a
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, hi, hj, hk, hl, hm, A, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, ae, Q, R, G, z, eC, bF, V, ar, S int32
	var bG, eD, eE, T, af, hC, hD, hE, hF, hG, hH, hI, c, hJ, hK, bH int32
	var eF, c2, C, L, hL, eG, hM, hN, bI, hO, eH, c3, c4, hP, eI, hQ int32
	var hR, as, hS, eJ, eK, bJ, c5, hT, eL, hU, eM, hV, eN, W, eO, bK int32
	var hW, eP, c6, aV, hX, bL, hY, at, H, eQ, eR, aW, c7, eS, eT, hZ int32
	var h0, c8, eU, h1, bM, bN, ag, bO, eV, h2, h3, eW, eX, bP, bQ, aX int32
	var au, c9, aY, av, h4, aZ, a0, ah, eY, eZ, e0, e1, da, e2, X, e3 int32
	var h5, db, bR, e4, h6, dc, h7, dd, bS, de, e5, e6, bT, bU, a1, df int32
	var bV, bW, h8, dg, h9, ia, ib, ic, id, bX, ie, ig, ih, ii, bY, dh int32
	var e7, e8, ij, ik, il, im, in, io, ip, e9, iq, ir, is, di, dj, it int32
	var fa, iu, iv, fb, iw, ix, iy, iz, iA, iB, iC, bZ, iD, iE, iF, fc int32
	var iG, dk, iH, b0, b1, b2, b3, b4, b5, iI, fd, fe, ff, I, a2, U int32
	var a3, Y, aw, Z, ai, a4, iJ, fg, iK, iL, fh, iM, iN, dl, b6, dm int32
	var aj, dn, N, x, iO, fi, iP, a5, iQ, iR, fj, iS, iT, fk, fl, fm int32
	var fn, iU, a6, b7, b8, fo, iV, O, do, b9, iW, fp, a7, a8, dp, ca int32
	var fq, fr, fs, cb, iX, dq, ax, dr, cc, ft, iY, ds, iZ, dt, fu, fv int32
	var du, fw, fx, fy, fz, ak, ay, a9, ba, aa, ab, cd, al, dv, ac, i0 int32
	var dw, ce, cf, i1, fA, i2, i3, i4, i5, i6, cg, i7, i8, i9, ja, ch int32
	var dx, dy, dz, jb, jc, jd, je, jf, jg, jh, dA, ji, fB, fC, jj, jk int32
	var bb, jl, jm, jn, fD, jo, dB, jp, fE, fF, jq, jr, js, jt, ju, jv int32
	var ci, jw, jx, jy, fG, jz, fH, az, aA, aB, aC, jA, fI, jB, dC, jC int32
	var cj, jD, jE, jF, jG, jH, bc, jI, jJ, jK, jL, jM, ck, cl, bd, fJ int32
	var fK, jN, jO, jP, jQ, jR, jS, jT, dD, jU, jV, dE, fL, dF, dG, jW int32
	var fM, fN, jX, jY, be, jZ, dH, j0, j1, fO, j2, j3, j4, fP, fQ, fR int32
	var fS, j5, j6, j7, j8, j9, ka, bf, kb, kc, kd, fT, ke, aD, kf, dI int32
	var dJ, fU, fV, kg, kh, dK, cm, ki, fW, dL, dM, kj, kk, kl, aE, km int32
	var fX, fY, dN, bg, kn, ko, kp, cn, kq, kr, ks, fZ, y, co, ad, bh int32
	var P, t, u, s, D, v, w, kt, bi, ku, kv, cp, kw, f0, dO, dP int32
	var kx, ky, kz, aF, kA, f1, f2, dQ, bj, kB, kC, kD, cq, kE, kF, kG int32
	var f3, f4, dR, kH, cr, kI, f5, kJ, kK, cs, bk, kL, dS, ct, bl, kM int32
	var f6, f7, cu, kN, cv, dT, kO, f8, dU, dV, f9, ga, bm, am, cw, bn int32
	var an, kP, dW, cx, cy, kQ, gb, kR, kS, kT, kU, kV, cz, kW, kX, kY int32
	var kZ, cA, dX, dY, dZ, k0, k1, k2, k3, k4, k5, k6, d0, k7, gc, gd int32
	var k8, k9, bo, la, lb, lc, ge, ld, d1, le, gf, gg, lf, lg, lh, li int32
	var lj, lk, cB, ll, lm, ln, gh, lo, gi, aG, gj, aH, aI, lp, gk, gl int32
	var gm, lq, d2, aJ, lr, cC, ls, lt, lu, lv, lw, bp, lx, ly, lz, lA int32
	var lB, cD, cE, bq, gn, gp, lC, lD, lE, lF, lG, lH, lI, d3, lJ, lK int32
	var d4, gq, d5, d6, lL, gr, gs, lM, lN, br, lO, d7, lP, lQ, gt, lR int32
	var lS, lT, gu, gv, gw, gx, lU, lV, lW, lX, lY, lZ, bs, l5, l6, l7 int32
	var gy, l8, aK, l9, d8, d9, gz, gA, ma, mb, ea, cF, mc, gB, eb, ec int32
	var md, me, mf, aL, mg, gC, gD, ed, bt, mh, mi, mj, cG, mk, ml, mm int32
	var gE, cH, ao, ap, bu, J, K, E, mn, bv, mo, gF, mp, mq, cI, cJ int32
	var gG, cK, bw, mr, gH, gI, ee, cL, gJ, gK, ms, gL, gM, ef, gN, bx int32
	var aq, cM, eg, by, mt, gO, cN, cO, mu, gP, mv, mw, mx, my, mz, cP int32
	var mA, mB, mC, mD, cQ, eh, ei, ej, mE, mF, mG, mH, mI, mJ, mK, ek int32
	var mL, gQ, gR, mM, mN, bz, mO, mP, mQ, gS, mR, el, mS, gT, gU, mT int32
	var mU, mV, mW, mX, mY, cR, mZ, m0, m1, gV, m2, gW, aM, aN, aO, m3 int32
	var gX, m4, em, m5, cS, m6, m7, m8, m9, na, bA, nb, nc, nd, ne, nf int32
	var cT, cU, bB, gY, gZ, ng, nh, ni, nj, nk, nl, nm, en, nn, no, eo int32
	var g0, ep, eq, np, g1, g2, nq, nr, bC, ns, er, nt, nu, g3, nv, nw int32
	var nx, g4, g5, g6, g7, ny, nz, nA, nB, nC, nD, bD, nE, nF, nG, g8 int32
	var nH, aP, nI, es, et, g9, ha, nJ, nK, eu, cV, nL, hb, ev, ew, nM int32
	var nN, nO, aQ, nP, hc, hd, ex, bE, nQ, nR, nS, cW, nT, nU, nV, he int32
	var cX, aR, aS, aT, cY, nW, cZ, nX, nY, c0, nZ, hf, ey, ez, n0, n1 int32
	var n2, aU, n3, hg, hh, eA, c1, n4, n5, n6, eB, n7, n8, n9, oa, d int32
	var e, f, g, h, i, j, k, l, n, o, p, q, r, ob, oc, od int32
	var oe, of, og, B, oh, oi, oj int32
	_ = n8
	F = 0
	hi = m.G1
	if hi == 2 {
		goto G
	}
	ae = l0
	Q = l1
	R = l2
	G = l3
	z = l4
	eC = F
	bF = F
	V = F
	ar = F
	S = F
	bG = F
	eD = F
	eE = F
	T = F
	af = F
H:
	hC = m.G1
	if hC == 2 {
		goto I
	}
	c = F
J:
	hJ = m.G1
	if hJ == 0 {
		goto K
	}
	c2 = eC
	C = eD
	L = eE
L:
	hL = m.G1
	if hL == 0 {
		goto M
	}
	bI = c2
N:
	hO = m.G1
	if bI != 0 {
		goto O
	}
	eH = 1
P:
	if eH != 0 {
		goto Q
	}
	bJ = bI
	c5 = bF
R:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(c == 1) != 0 {
		goto S
	}
	eN = R
T:
	W = eN
	eO = bJ
	bK = c5
U:
	hW = m.G1
	if hW == 0 {
		goto V
	}
	c6 = eO
	aV = bG
W:
	hX = m.G1
	if hX == 0 {
		goto X
	}
	bP = Q
	bQ = W
	aX = G
	au = c6
	c9 = bK
	aY = ar
	av = aV
Y:
	h4 = m.G1
	if h4 == 0 {
		goto Z
	}
	bT = bP
	bU = bQ
	a1 = au
	df = c9
	bV = V
	bW = S
aa:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(c == 2) != 0 {
		goto ab
	}
	dk = df
ac:
	iH = m.G1
	if iH == 0 {
		goto ad
	}
	b0 = bT
	b1 = bU
	b2 = a1
	b3 = dk
	b4 = bV
	b5 = bW
c:
	iI = m.G1
	if iI == 0 {
		goto ae
	}
	fd = b0
	fe = aX
	ff = b3
af:
	I = fd
	a2 = b1
	U = fe
	a3 = b2
	Y = ff
	aw = b4
	Z = aY
	ai = b5
	a4 = av
b:
	iJ = m.G1
	if iJ == 0 {
		goto ag
	}
	aj = I
	dn = a2
	N = a3
	x = Y
ah:
	iO = m.G1
	if iO == 0 {
		goto ai
	}
	ak = aj
	ay = dn
	a9 = U
	ba = N
	aa = aw
	ab = Z
	cd = ai
	al = a4
	dv = T
	ac = af
aj:
	i0 = m.G1
	if i0 == 0 {
		goto ak
	}
	ce = cd
	cf = dv
al:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(c == 3) != 0 {
		goto am
	}
	fH = ba
an:
	az = fH
	aA = ce
	aB = L
	aC = cf
ao:
	jA = m.G1
	if jA == 0 {
		goto ap
	}
	dC = ay
aq:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(c == 4) != 0 {
		goto ar
	}
	aD = dC
as:
	kf = m.G1
	if kf == 0 {
		goto at
	}
	dK = a9
	cm = az
au:
	ki = m.G1
	if cm != 0 {
		goto av
	}
	fW = 1
aw:
	if fW != 0 {
		goto ax
	}
	dN = dK
	bg = cm
ay:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(c == 6) != 0 {
		goto az
	}
	cn = dN
aA:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(c == 7) != 0 {
		goto aB
	}
	fZ = aD
aC:
	y = ak
	co = fZ
	ad = cn
	bh = bg
	P = aa
	t = ab
	u = aA
	s = al
	D = aB
	v = aC
	w = ac
d:
	kt = m.G1
	if kt != 0 {
		goto aD
	}
	bi = base.B2i32(z == 0)
aE:
	ku = m.G1
	if ku == 0 {
		goto aF
	}
	cp = bh
aG:
	kw = m.G1
	if cp != 0 {
		goto aH
	}
	f0 = 1
aI:
	if f0 != 0 {
		goto aJ
	}
	dQ = bi
	bj = cp
aK:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(c == 9) != 0 {
		goto aL
	}
	cq = dQ
aM:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(c == 10) != 0 {
		goto aN
	}
	f3 = cq
aO:
	f4 = f3
	dR = bj
aP:
	kH = m.G1
	if kH != 0 {
		goto aQ
	}
	cr = base.B2i32(x == 2)
aR:
	kI = m.G1
	if kI == 0 {
		goto aS
	}
	bm = cr
	am = ad
	cw = z
	bn = dR
	an = P
aT:
	kP = m.G1
	if kP == 0 {
		goto aU
	}
	cx = cw
	cy = x
aV:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(c == 11) != 0 {
		goto aW
	}
	gi = bm
aX:
	aG = gi
	gj = cx
	aH = cy
	aI = D
aY:
	lp = m.G1
	if lp == 0 {
		goto aZ
	}
	d2 = am
	aJ = gj
a0:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(c == 12) != 0 {
		goto a1
	}
	aK = aG
a2:
	l9 = m.G1
	if l9 == 0 {
		goto a3
	}
	ea = d2
	cF = bn
a4:
	mc = m.G1
	if cF != 0 {
		goto a5
	}
	gB = 1
a6:
	if gB != 0 {
		goto a7
	}
	ed = ea
	bt = cF
a8:
	mh = m.G1
	if base.B2i32(mh == 0)|base.B2i32(c == 14) != 0 {
		goto a9
	}
	cG = ed
ba:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(c == 15) != 0 {
		goto bb
	}
	gE = aK
bc:
	cH = gE
	ao = cG
	ap = aJ
	bu = bt
	J = aH
	K = an
	E = aI
e:
	mn = m.G1
	if mn != 0 {
		goto bd
	}
	bv = base.B2i32(y == 2)
be:
	mo = m.G1
	if mo == 0 {
		goto bf
	}
	bx = y
	aq = bv
	cM = ao
	eg = ap
	by = bu
bg:
	mt = m.G1
	if mt == 0 {
		goto bh
	}
	cN = cM
	cO = eg
bi:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(c == 16) != 0 {
		goto bj
	}
	gW = bx
bk:
	aM = gW
	aN = cN
	aO = cO
bl:
	m3 = m.G1
	if m3 == 0 {
		goto bm
	}
	em = aq
bn:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(c == 17) != 0 {
		goto bo
	}
	aP = aM
bp:
	nI = m.G1
	if nI == 0 {
		goto bq
	}
	eu = em
	cV = by
br:
	nL = m.G1
	if cV != 0 {
		goto bs
	}
	hb = 1
bt:
	if hb != 0 {
		goto bu
	}
	ex = eu
	bE = cV
bv:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(c == 19) != 0 {
		goto bw
	}
	cW = ex
bx:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(c == 20) != 0 {
		goto by
	}
	he = aP
bz:
	cX = he
	aR = cW
	aS = aN
	aT = aO
	cY = bE
f:
	nW = m.G1
	if nW != 0 {
		goto bA
	}
	cZ = base.B2i32(s == 2)
bB:
	nX = m.G1
	if nX == 0 {
		goto bC
	}
	c0 = cY
bD:
	nZ = m.G1
	if c0 != 0 {
		goto bE
	}
	hf = 1
bF:
	if hf != 0 {
		goto bG
	}
	eA = cZ
	c1 = c0
bH:
	n4 = m.G1
	if base.B2i32(n4 == 0)|base.B2i32(c == 22) != 0 {
		goto bI
	}
	eB = eA
bJ:
	n7 = m.G1
	if base.B2i32(n7 == 0)|base.B2i32(c == 23) != 0 {
		goto bK
	}
h:
	oa = m.G1
	if oa == 0 {
		goto bL
	}
bM:
	m.StepsLeft = b
	return
G:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 60
	hm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(A)))
	ho = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hr = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(A)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+36))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+44))
	hy = *(*int32)(unsafe.Add(a, uint32(A)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(A)+52))
	hA = *(*int32)(unsafe.Add(a, uint32(A)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = hn
	Q = hB
	R = ho
	G = hp
	z = hq
	eC = hr
	bF = hs
	V = ht
	ar = hu
	S = hv
	bG = hw
	eD = hx
	eE = hy
	T = hz
	af = hA
	goto H
a:
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = r
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of + 4
	og = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = q
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj + 60
	m.StepsLeft = b
	return
I:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	c = hI
	goto J
K:
	hK = m.G0
	bH = hK - 16
	m.G0 = bH
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = eF
	c2 = base.B2i32(R == eF)
	C = bH
	L = bH
	goto L
M:
	if c2 != 0 {
		goto i
	}
	if R&3 != 0 {
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	hM = base.B2i32(eG&31 == 5)
	if eG&31 == 5 {
		W = R
		eO = hM
		bK = bF
		goto U
	}
i:
	hN = *(*int32)(unsafe.Add(a, _consts[9]))
	bI = hN
	goto N
O:
	eH = hO
	goto P
Q:
	c3 = bI
	c4 = bF
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = m.G1
	eI = 0
	if base.B2i32(hP == eI)|base.B2i32(c == eI) != 0 {
		goto bO
	}
	as = c3
bP:
	hS = m.G1
	if hS == 0 {
		goto bQ
	}
	eK = c4
bR:
	bJ = as
	c5 = eK
	goto R
bO:
	m.StepsLeft = b - 1
	hQ = Fn5582(m, 16802450, 4)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		d = Q
		e = R
		f = G
		g = z
		h = c3
		i = c4
		j = V
		k = ar
		l = S
		n = bG
		o = L
		p = T
		q = af
		r = 0
		goto a
	}
	as = hQ
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, _consts[9])) = as
	eJ = base.B2i32(as == 0)
	if as == 0 {
		c3 = as
		c4 = eJ
		goto bN
	}
	eK = eJ
	goto bR
S:
	eL = 0
	m.StepsLeft = b - 1
	hU = Fn6295(m, R, bJ, eL, eL)
	a = m.M
	b = m.StepsLeft
	eM = 1
	hV = m.G1
	if hV == eM {
		d = Q
		e = R
		f = G
		g = z
		h = bJ
		i = c5
		j = V
		k = ar
		l = S
		n = bG
		o = L
		p = T
		q = af
		r = eM
		goto a
	}
	eN = hU
	goto T
V:
	eP = 2
	c6 = base.B2i32(Q == eP)
	aV = eP
	goto W
X:
	if c6 == 0 {
		goto bS
	}
	bL = 2
	hY = base.B2i32(G == bL)
	if G == bL {
		I = W
		a2 = G
		U = bL
		a3 = hY
		Y = bL
		aw = V
		Z = ar
		ai = S
		a4 = aV
		goto b
	}
	at = W
	H = G
	eQ = ar
	eR = aV
bT:
	aW = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eS = base.B2i32(c7 <= aW)
	if eS == 0 {
		goto bU
	}
	if c7 <= 0 {
		goto bV
	}
	eT = H + 12
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hZ&32 != 0 {
		goto bW
	}
	c8 = eT
bX:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	h1 = base.B2i32(eU != 39)
	if eU != 39 {
		I = at
		a2 = h1
		U = aW
		a3 = c8
		Y = H
		aw = V
		Z = H
		ai = S
		a4 = at
		goto b
	}
	bM = aW
	bN = H
	ag = H
	bO = at
g:
	eV = ag + 12
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if h2&32 != 0 {
		goto bY
	}
	eW = eV
bZ:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bP = eX
	bQ = base.B2i32(eX <= 0)
	aX = bM
	au = eW
	c9 = bN
	aY = ag
	av = bO
	goto Y
bS:
	if W == 2 {
		goto b0
	}
	if G == 2 {
		at = Q
		H = W
		eQ = Q
		eR = W
		goto bT
	}
	bM = G
	bN = bK
	ag = Q
	bO = W
	goto g
b0:
	bM = G
	bN = bK
	ag = Q
	bO = aV
	goto g
bU:
	bM = aW
	bN = eS
	ag = H
	bO = at
	goto g
bV:
	I = at
	a2 = H
	U = aW
	a3 = c7
	Y = H
	aw = V
	Z = eQ
	ai = S
	a4 = eR
	goto b
bW:
	h0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	c8 = h0
	goto bX
bY:
	h3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = h3
	goto bZ
Z:
	if bQ != 0 {
		b0 = bP
		b1 = bQ
		b2 = au
		b3 = c9
		b4 = V
		b5 = S
		goto c
	}
	aZ = bP + au
	a0 = au
	ah = au
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	eZ = eY - 43
	switch eZ {
	case 0, 2:
		goto b2
	default:
	}
	if 245 < uint32((eY-58)&255) {
		X = ah
		goto j
	}
	e0 = 1
	e1 = a0 + e0
	da = ah + e0
	e2 = base.B2i32(uint32(aZ) <= uint32(da))
	if e2 == 0 {
		a0 = e1
		ah = da
		goto b1
	}
	b0 = e2
	b1 = e1
	b2 = da
	b3 = aZ
	b4 = eZ
	b5 = S
	goto c
j:
	e3 = 0
	h5 = base.B2i32(uint32(aZ) <= uint32(X))
	if uint32(aZ) <= uint32(X) {
		dd = e3
		bS = h5
		goto k
	}
	db = aZ - X
	bR = e3
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bR+X))))
	h6 = base.B2i32(9 < uint32((e4-48)&255))
	if 9 < uint32((e4-48)&255) {
		dd = bR
		bS = h6
		goto k
	}
	dc = bR + 1
	h7 = base.B2i32(db != dc)
	if db != dc {
		bR = dc
		goto b3
	}
	dd = db
	bS = h7
k:
	de = dd + X
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	e6 = base.B2i32(e5 == 0)
	if e5 == 0 {
		b0 = de
		b1 = a0
		b2 = ah
		b3 = e6
		b4 = X
		b5 = bS
		goto c
	}
	bT = de - a0
	bU = a0
	a1 = ah
	df = e6
	bV = X
	bW = bS
	goto aa
b2:
	X = ah + 1
	goto j
ab:
	dg = 0
	h9 = m.G1
	if h9 == 2 {
		goto b4
	}
	bY = a1
	dh = bT
	e7 = dg
	e8 = dg
b5:
	ij = m.G1
	if ij == 2 {
		goto b6
	}
	e9 = dg
b7:
	iq = m.G1
	if iq == 0 {
		goto b8
	}
	di = e7
	dj = e8
b9:
	it = m.G1
	fa = 0
	if base.B2i32(it == fa)|base.B2i32(e9 == fa) != 0 {
		goto ca
	}
	fb = bY
cb:
	iw = m.G1
	if iw == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iG = m.G1
	if iG == 1 {
		d = bT
		e = bU
		f = aX
		g = z
		h = a1
		i = df
		j = bV
		k = aY
		l = bW
		n = av
		o = L
		p = T
		q = af
		r = 2
		goto a
	}
	dk = fc
	goto ac
b4:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(bX)))
	ig = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = ie
	dh = ig
	e7 = ii
	e8 = ih
	goto b5
cd:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = di
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	fc = 0
	goto l
b6:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	e9 = ip
	goto b7
b8:
	ir = *(*int32)(unsafe.Add(a, _consts[10]))
	is = *(*int32)(unsafe.Add(a, _consts[11]))
	di = is
	dj = ir
	goto b9
ca:
	m.StepsLeft = b - 1
	iu = Fn5236(m, di, bY, dh, dj)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto cd
	}
	fb = iu
	goto cb
cc:
	fc = fb
	goto l
ad:
	I = av
	a2 = bU
	U = aX
	a3 = a1
	Y = dk
	aw = bV
	Z = aY
	ai = bW
	a4 = av
	goto b
ae:
	fd = av
	fe = aY
	ff = aX
	goto af
ag:
	if I == 2 {
		goto ce
	}
	fg = I + 12
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if iK&32 != 0 {
		goto cf
	}
	fh = fg
cg:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if iM == 39 {
		goto m
	}
	iN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 3 <= iN {
		goto m
	}
	dl = U
	b6 = Y
	dm = I
n:
	aj = dl
	dn = base.B2i32(b6 == 2)
	N = b6
	x = dm
	goto ah
ce:
	dl = U
	b6 = Y
	dm = 2
	goto n
m:
	dl = I
	b6 = U
	dm = Y
	goto n
cf:
	iL = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = iL
	goto cg
ai:
	if dn != 0 {
		fk = U
		fl = aw
		goto o
	}
	fi = N + 12
	iP = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = iP & 8192
	iQ = base.B2i32(a5 == 0)
	if a5 == 0 {
		goto ch
	}
	iR = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = iR
ci:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	if iS == 39 {
		goto cj
	}
	iT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if iT <= 2 {
		fk = iQ
		fl = a5
		goto o
	}
	a6 = aj
	b7 = N
	b8 = a5
p:
	fo = b7 + 12
	if b8 != 0 {
		goto ck
	}
	O = fo
cl:
	do = 2
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	iW = base.B2i32(b9 <= 0)
	if b9 <= 0 {
		y = a6
		co = iW
		ad = O
		bh = b9
		P = b8
		t = Z
		u = ai
		s = do
		D = L
		v = T
		w = af
		goto d
	}
	fp = 0
	a7 = O + b9
	a8 = fp
	dp = fp
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = a8 + O
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	switch fq - 43 {
	case 0, 2:
		goto cn
	default:
	}
	if 245 < uint32((fq-58)&255) {
		goto co
	}
	fr = 1
	fs = dp - fr
	cb = a8 + fr
	iX = base.B2i32(uint32(O+cb) < uint32(a7))
	if uint32(O+cb) < uint32(a7) {
		a8 = cb
		dp = fs
		goto cm
	}
	y = a6
	co = cb
	ad = O
	bh = iX
	P = fs
	t = Z
	u = a7
	s = do
	D = L
	v = T
	w = ca
	goto d
o:
	fm = 2
	fn = base.B2i32(aj != fm)
	if fn == 0 {
		goto cp
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aj)))
	a6 = N
	b7 = aj
	b8 = iU & 8192
	goto p
ch:
	fj = fi
	goto ci
cj:
	a6 = aj
	b7 = N
	b8 = a5
	goto p
cp:
	y = N
	co = fn
	ad = fk
	bh = N
	P = fl
	t = Z
	u = ai
	s = fm
	D = L
	v = T
	w = af
	goto d
ck:
	iV = *(*int32)(unsafe.Add(a, uint32(fo)))
	O = iV
	goto cl
q:
	if uint32(ax) < uint32(a7) {
		goto cq
	}
	du = ax
	fw = dq
	fx = T
cr:
	fy = du - O - a8
	fz = fy + 1
	ak = a6
	ay = fy
	a9 = O
	ba = fz
	aa = dp
	ab = du
	cd = base.B2i32(1023 < uint32(fz))
	al = fw
	dv = fx
	ac = ca
	goto aj
co:
	dq = do
	ax = ca
	goto q
cn:
	dq = 0
	ax = a8 + O + 1
	goto q
cq:
	dr = a7 - ax
	cc = 0
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(cc+ax))))
	iY = base.B2i32(9 < uint32((ft-48)&255))
	if 9 < uint32((ft-48)&255) {
		dt = cc
		fu = iY
		goto ct
	}
	ds = cc + 1
	iZ = base.B2i32(dr != ds)
	if dr != ds {
		cc = ds
		goto cs
	}
	dt = dr
	fu = iZ
ct:
	if uint32(dt) <= 2 {
		goto cu
	}
	fv = 0
cv:
	du = dt + ax
	fw = fv
	fx = fu
	goto cr
cu:
	fv = dq
	goto cv
ak:
	if cd != 0 {
		ce = C + 12
		cf = int32(uint32(ay+4) >> 2)
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	dw = L - (ba+15)&-16
	m.G0 = dw
	az = dw
	aA = cd
	aB = dw
	aC = dv
	goto ao
am:
	fA = 0
	i2 = m.G1
	if i2 == 2 {
		goto cw
	}
	ch = ce
	dx = ba
	dy = cf
	dz = fA
cx:
	jb = m.G1
	if jb == 2 {
		goto cy
	}
	dA = fA
cz:
	ji = m.G1
	fB = 0
	if base.B2i32(ji == fB)|base.B2i32(dA == fB) != 0 {
		goto cA
	}
	bb = dz
cB:
	jl = m.G1
	if jl == 0 {
		goto cC
	}
cD:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(dA == 1) != 0 {
		goto cE
	}
	dB = ch
cF:
	jp = m.G1
	if jp == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jz = m.G1
	if jz == 1 {
		d = ak
		e = ay
		f = a9
		g = z
		h = ba
		i = x
		j = aa
		k = ab
		l = ce
		n = al
		o = L
		p = cf
		q = ac
		r = 3
		goto a
	}
	fH = fG
	goto an
cw:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 16
	i6 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ch = i7
	dx = ja
	dy = i8
	dz = i9
	goto cx
s:
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = fF
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 4
	jv = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = fE
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 16
	fG = 0
	goto r
cy:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	dA = jh
	goto cz
cA:
	fC = 0
	m.StepsLeft = b - 1
	jj = Fn2659(m, fC, 32794, 20)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		fE = dz
		fF = fC
		goto s
	}
	bb = jj
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(ch))) = bb
	goto cD
cE:
	m.StepsLeft = b - 1
	jn = Fn2731(m, dx)
	a = m.M
	b = m.StepsLeft
	fD = 1
	jo = m.G1
	if jo == fD {
		fE = bb
		fF = fD
		goto s
	}
	dB = jn
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(bb+16))) = dy
	*(*int32)(unsafe.Add(a, uint32(bb+8))) = dB
	fG = dB
	goto r
ap:
	if ay != 0 {
		goto cH
	}
cI:
	fI = aa + (az + ab - a9)
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(fI))) = uint8(jB)
	dC = fI
	goto aq
cH:
	base.MemoryCopy(m, az, ac, ay)
	goto cI
ar:
	cj = 0
	jD = m.G1
	if jD == 2 {
		goto cJ
	}
	ck = az
	cl = 10
	bd = cj
	fJ = cj
	fK = cj
cK:
	jN = m.G1
	if jN == 2 {
		goto cL
	}
	dD = cj
cM:
	jU = m.G1
	if jU == 0 {
		goto cN
	}
	dF = fJ
	dG = fK
cO:
	jW = m.G1
	fM = 0
	if base.B2i32(jW == fM)|base.B2i32(dD == fM) != 0 {
		goto cP
	}
	be = cl
cQ:
	jZ = m.G1
	if jZ != 0 {
		goto cR
	}
	dH = base.B2i32(bd == 0)
cS:
	j0 = m.G1
	if j0 == 0 {
		goto cT
	}
cU:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(dD == 1) != 0 {
		goto cV
	}
cW:
	j3 = m.G1
	if j3 == 0 {
		goto cX
	}
t:
	j4 = m.G1
	if j4 == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ke = m.G1
	if ke == 1 {
		d = ak
		e = dC
		f = a9
		g = z
		h = az
		i = x
		j = aa
		k = ab
		l = aA
		n = al
		o = aB
		p = aC
		q = ac
		r = 4
		goto a
	}
	aD = fT
	goto as
cJ:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 20
	jH = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(bc)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ck = jI
	cl = jM
	bd = jJ
	fJ = jK
	fK = jL
	goto cK
v:
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = fS
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 4
	ka = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ck
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = fR
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = dG
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 20
	fT = 0
	goto u
cL:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 4
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dD = jT
	goto cM
cN:
	jV = m.G0
	dE = jV - 16
	m.G0 = dE
	if bd != 0 {
		goto cZ
	}
	fL = dE + 12
c0:
	dF = dE
	dG = fL
	goto cO
cZ:
	fL = 0
	goto c0
cP:
	fN = 0
	m.StepsLeft = b - 1
	jX = Fn1589(m, ck, -1, dG, fN, cl, 7)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		fQ = cl
		fR = bd
		fS = fN
		goto v
	}
	be = jX
	goto cQ
cR:
	dH = bd
	goto cS
cT:
	if dH != 0 {
		goto t
	}
	if be != 2 {
		goto t
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn2352(m, ck)
	a = m.M
	b = m.StepsLeft
	fO = 1
	j2 = m.G1
	if j2 == fO {
		fQ = be
		fR = dH
		fS = fO
		goto v
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.G0 = dF + 16
	if be == 2 {
		goto c1
	}
	fP = be
c2:
	fT = fP
	goto u
c1:
	fP = 1
	goto c2
at:
	dI = C + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	if dJ != 0 {
		goto c3
	}
c4:
	kh = *(*int32)(unsafe.Add(a, _consts[12]))
	dK = dI
	cm = kh
	goto au
c3:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(dJ+16))) = fU
	fV = dJ + 8
	kg = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fU
	m.StepsLeft = b - 1
	Fn2673(m, kg)
	a = m.M
	b = m.StepsLeft
	goto c4
av:
	fW = ki
	goto aw
ax:
	dL = dK
	dM = cm
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(c == 5) != 0 {
		goto c6
	}
	aE = dM
c7:
	km = m.G1
	if km == 0 {
		goto c8
	}
	fY = dL
c9:
	dN = fY
	bg = aE
	goto ay
c6:
	m.StepsLeft = b - 1
	kk = Fn5582(m, 16817073, 4)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		d = ak
		e = aD
		f = dL
		g = z
		h = dM
		i = x
		j = aa
		k = ab
		l = aA
		n = al
		o = aB
		p = aC
		q = ac
		r = 5
		goto a
	}
	aE = kk
	goto c7
c8:
	*(*int32)(unsafe.Add(a, _consts[12])) = aE
	fX = base.B2i32(aE == 0)
	if aE == 0 {
		dL = fX
		dM = aE
		goto c5
	}
	fY = fX
	goto c9
az:
	m.StepsLeft = b - 1
	ko = Fn5587(m, bg)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		d = ak
		e = aD
		f = dN
		g = z
		h = bg
		i = x
		j = aa
		k = ab
		l = aA
		n = al
		o = aB
		p = aC
		q = ac
		r = 6
		goto a
	}
	cn = ko
	goto aA
aB:
	m.StepsLeft = b - 1
	kr = Fn2883(m, ae, cn, aD)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		d = ak
		e = aD
		f = cn
		g = z
		h = bg
		i = x
		j = aa
		k = ab
		l = aA
		n = al
		o = aB
		p = aC
		q = ac
		r = 7
		goto a
	}
	fZ = kr
	goto aC
aD:
	bi = co
	goto aE
aF:
	if bi != 0 {
		f4 = bi
		dR = bh
		goto aP
	}
	kv = *(*int32)(unsafe.Add(a, _consts[13]))
	cp = kv
	goto aG
aH:
	f0 = kw
	goto aI
aJ:
	dO = bi
	dP = cp
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(c == 8) != 0 {
		goto db
	}
	aF = dP
dc:
	kA = m.G1
	if kA == 0 {
		goto dd
	}
	f2 = dO
de:
	dQ = f2
	bj = aF
	goto aK
db:
	m.StepsLeft = b - 1
	ky = Fn5582(m, 16875459, 3)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
		d = y
		e = dO
		f = ad
		g = z
		h = dP
		i = x
		j = P
		k = t
		l = u
		n = s
		o = D
		p = v
		q = w
		r = 8
		goto a
	}
	aF = ky
	goto dc
dd:
	*(*int32)(unsafe.Add(a, _consts[13])) = aF
	f1 = base.B2i32(aF == 0)
	if aF == 0 {
		dO = f1
		dP = aF
		goto da
	}
	f2 = f1
	goto de
aL:
	m.StepsLeft = b - 1
	kC = Fn5587(m, bj)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		d = y
		e = dQ
		f = ad
		g = z
		h = bj
		i = x
		j = P
		k = t
		l = u
		n = s
		o = D
		p = v
		q = w
		r = 9
		goto a
	}
	cq = kC
	goto aM
aN:
	m.StepsLeft = b - 1
	kF = Fn2883(m, ae, cq, 6)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		d = y
		e = cq
		f = ad
		g = z
		h = bj
		i = x
		j = P
		k = t
		l = u
		n = s
		o = D
		p = v
		q = w
		r = 10
		goto a
	}
	f3 = kF
	goto aO
aQ:
	cr = f4
	goto aR
aS:
	if cr != 0 {
		cH = cr
		ao = ad
		ap = z
		bu = dR
		J = x
		K = P
		E = D
		goto e
	}
	f5 = x + 12
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if kJ&32 != 0 {
		goto df
	}
	cs = f5
dg:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kL = base.B2i32(bk <= 0)
	if bk <= 0 {
		cH = bk
		ao = kL
		ap = z
		bu = cs
		J = x
		K = P
		E = D
		goto e
	}
	dS = bk + cs
	ct = bk
	bl = cs
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if 245 < uint32((kM-58)&255) {
		goto di
	}
	f6 = 1
	f7 = ct - f6
	cu = bl + f6
	kN = base.B2i32(uint32(cu) < uint32(dS))
	if uint32(cu) < uint32(dS) {
		ct = f7
		bl = cu
		goto dh
	}
	cH = f7
	ao = dS
	ap = kN
	bu = cu
	J = x
	K = P
	E = D
	goto e
df:
	kK = *(*int32)(unsafe.Add(a, uint32(f5)))
	cs = kK
	goto dg
di:
	cv = 0
	dT = ct
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(cv+bl))))
	if 9 < uint32((kO-48)&255) {
		dV = cv
		f9 = dT
		goto dk
	}
	f8 = 1
	dU = dT - f8
	if dU != 0 {
		cv = cv + f8
		dT = dU
		goto dj
	}
	dV = ct
	f9 = dU
dk:
	ga = dV + 1
	bm = ga
	am = dV
	cw = base.B2i32(1023 < uint32(ga))
	bn = bl
	an = f9
	goto aT
aU:
	if cw != 0 {
		cx = C + 12
		cy = int32(uint32(am+4) >> 2)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	dW = D - (bm+15)&-16
	m.G0 = dW
	aG = dW
	gj = cw
	aH = x
	aI = dW
	goto aY
aW:
	gb = 0
	kR = m.G1
	if kR == 2 {
		goto dl
	}
	cA = cx
	dX = bm
	dY = cy
	dZ = gb
dm:
	k0 = m.G1
	if k0 == 2 {
		goto dn
	}
	d0 = gb
do:
	k7 = m.G1
	gc = 0
	if base.B2i32(k7 == gc)|base.B2i32(d0 == gc) != 0 {
		goto dp
	}
	bo = dZ
dq:
	la = m.G1
	if la == 0 {
		goto dr
	}
ds:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(d0 == 1) != 0 {
		goto dt
	}
	d1 = cA
du:
	le = m.G1
	if le == 0 {
		goto dv
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	lo = m.G1
	if lo == 1 {
		d = y
		e = bm
		f = am
		g = cx
		h = bn
		i = cy
		j = an
		k = t
		l = u
		n = s
		o = D
		p = v
		q = w
		r = 11
		goto a
	}
	gi = gh
	goto aX
dl:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 16
	kV = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(cz)))
	kX = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = kW
	dX = kZ
	dY = kX
	dZ = kY
	goto dm
x:
	lf = m.G2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = gg
	lh = m.G2
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = lj + 4
	lk = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = gf
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + 16
	gh = 0
	goto w
dn:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	d0 = k6
	goto do
dp:
	gd = 0
	m.StepsLeft = b - 1
	k8 = Fn2659(m, gd, 32794, 20)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		gf = dZ
		gg = gd
		goto x
	}
	bo = k8
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(cA))) = bo
	goto ds
dt:
	m.StepsLeft = b - 1
	lc = Fn2731(m, dX)
	a = m.M
	b = m.StepsLeft
	ge = 1
	ld = m.G1
	if ld == ge {
		gf = bo
		gg = ge
		goto x
	}
	d1 = lc
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(bo+16))) = dY
	*(*int32)(unsafe.Add(a, uint32(bo+8))) = d1
	gh = d1
	goto w
aZ:
	gk = 0
	gl = base.B2i32(am == gk)
	if gl == gk {
		goto dw
	}
dx:
	gm = aG + am
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(lq)
	d2 = gm
	aJ = gl
	goto a0
dw:
	base.MemoryCopy(m, aG, bn, am)
	goto dx
a1:
	cC = 0
	ls = m.G1
	if ls == 2 {
		goto dy
	}
	cD = aG
	cE = 10
	bq = cC
	gn = cC
	gp = cC
dz:
	lC = m.G1
	if lC == 2 {
		goto dA
	}
	d3 = cC
dB:
	lJ = m.G1
	if lJ == 0 {
		goto dC
	}
	d5 = gn
	d6 = gp
dD:
	lL = m.G1
	gr = 0
	if base.B2i32(lL == gr)|base.B2i32(d3 == gr) != 0 {
		goto dE
	}
	br = cE
dF:
	lO = m.G1
	if lO != 0 {
		goto dG
	}
	d7 = base.B2i32(bq == 0)
dH:
	lP = m.G1
	if lP == 0 {
		goto dI
	}
dJ:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(d3 == 1) != 0 {
		goto dK
	}
dL:
	lS = m.G1
	if lS == 0 {
		goto dM
	}
y:
	lT = m.G1
	if lT == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l8 = m.G1
	if l8 == 1 {
		d = y
		e = aG
		f = d2
		g = aJ
		h = bn
		i = aH
		j = an
		k = t
		l = u
		n = s
		o = aI
		p = v
		q = w
		r = 12
		goto a
	}
	aK = gy
	goto a2
dy:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 20
	lw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(lw)))
	lx = *(*int32)(unsafe.Add(a, uint32(bp)))
	ly = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	lB = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cD = lx
	cE = lB
	bq = ly
	gn = lz
	gp = lA
	goto dz
A:
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lV))) = gx
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY + 4
	lZ = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cD
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = d5
	*(*int32)(unsafe.Add(a, uint32(bs)+16)) = d6
	l5 = m.G2
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l7 + 20
	gy = 0
	goto z
dA:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	d3 = lI
	goto dB
dC:
	lK = m.G0
	d4 = lK - 16
	m.G0 = d4
	if bq != 0 {
		goto dO
	}
	gq = d4 + 12
dP:
	d5 = d4
	d6 = gq
	goto dD
dO:
	gq = 0
	goto dP
dE:
	gs = 0
	m.StepsLeft = b - 1
	lM = Fn1589(m, cD, -1, d6, gs, cE, 7)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		gv = cE
		gw = bq
		gx = gs
		goto A
	}
	br = lM
	goto dF
dG:
	d7 = bq
	goto dH
dI:
	if d7 != 0 {
		goto y
	}
	if br != 2 {
		goto y
	}
	goto dJ
dK:
	m.StepsLeft = b - 1
	Fn2352(m, cD)
	a = m.M
	b = m.StepsLeft
	gt = 1
	lR = m.G1
	if lR == gt {
		gv = br
		gw = d7
		gx = gt
		goto A
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.G0 = d5 + 16
	if br == 2 {
		goto dQ
	}
	gu = br
dR:
	gy = gu
	goto z
dQ:
	gu = 1
	goto dR
a3:
	d8 = C + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	if d9 != 0 {
		goto dS
	}
dT:
	mb = *(*int32)(unsafe.Add(a, _consts[14]))
	ea = d8
	cF = mb
	goto a4
dS:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(d9+16))) = gz
	gA = d9 + 8
	ma = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gz
	m.StepsLeft = b - 1
	Fn2673(m, ma)
	a = m.M
	b = m.StepsLeft
	goto dT
a5:
	gB = mc
	goto a6
a7:
	eb = ea
	ec = cF
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(c == 13) != 0 {
		goto dV
	}
	aL = ec
dW:
	mg = m.G1
	if mg == 0 {
		goto dX
	}
	gD = eb
dY:
	ed = gD
	bt = aL
	goto a8
dV:
	m.StepsLeft = b - 1
	me = Fn5582(m, 16821677, 3)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		d = y
		e = aK
		f = eb
		g = aJ
		h = ec
		i = aH
		j = an
		k = t
		l = u
		n = s
		o = aI
		p = v
		q = w
		r = 13
		goto a
	}
	aL = me
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[14])) = aL
	gC = base.B2i32(aL == 0)
	if aL == 0 {
		eb = gC
		ec = aL
		goto dU
	}
	gD = gC
	goto dY
a9:
	m.StepsLeft = b - 1
	mi = Fn5587(m, bt)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		d = y
		e = aK
		f = ed
		g = aJ
		h = bt
		i = aH
		j = an
		k = t
		l = u
		n = s
		o = aI
		p = v
		q = w
		r = 14
		goto a
	}
	cG = mi
	goto ba
bb:
	m.StepsLeft = b - 1
	ml = Fn2883(m, ae, cG, aK)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		d = y
		e = aK
		f = cG
		g = aJ
		h = bt
		i = aH
		j = an
		k = t
		l = u
		n = s
		o = aI
		p = v
		q = w
		r = 15
		goto a
	}
	gE = ml
	goto bc
bd:
	bv = cH
	goto be
bf:
	if bv != 0 {
		cX = y
		aR = bv
		aS = ao
		aT = ap
		cY = bu
		goto f
	}
	gF = y + 12
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if mp&32 != 0 {
		goto dZ
	}
	cI = gF
d0:
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cJ <= 0 {
		cX = cJ
		aR = bv
		aS = ao
		aT = ap
		cY = cI
		goto f
	}
	gG = cJ + cI
	cK = cJ
	bw = cI
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if 245 < uint32((mr-58)&255) {
		goto d2
	}
	gH = 1
	gI = cK - gH
	ee = bw + gH
	if uint32(ee) < uint32(gG) {
		cK = gI
		bw = ee
		goto d1
	}
	cX = gI
	aR = gG
	aS = ao
	aT = ap
	cY = ee
	goto f
dZ:
	mq = *(*int32)(unsafe.Add(a, uint32(gF)))
	cI = mq
	goto d0
d2:
	cL = 0
	gJ = cK
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cL+bw))))
	ms = base.B2i32(9 < uint32((gK-48)&255))
	if 9 < uint32((gK-48)&255) {
		ef = cL
		goto d4
	}
	gL = 1
	gM = gJ - gL
	if gM != 0 {
		cL = cL + gL
		gJ = gM
		goto d3
	}
	ef = cK
d4:
	gN = ef + 1
	bx = gN
	aq = ef
	cM = base.B2i32(1023 < uint32(gN))
	eg = ms
	by = bw
	goto bg
bh:
	if cM != 0 {
		cN = C + 12
		cO = int32(uint32(aq+4) >> 2)
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	gO = E - (bx+15)&-16
	m.G0 = gO
	aM = gO
	aN = cM
	aO = eg
	goto bl
bj:
	gP = 0
	mv = m.G1
	if mv == 2 {
		goto d5
	}
	cQ = cN
	eh = bx
	ei = cO
	ej = gP
d6:
	mE = m.G1
	if mE == 2 {
		goto d7
	}
	ek = gP
d8:
	mL = m.G1
	gQ = 0
	if base.B2i32(mL == gQ)|base.B2i32(ek == gQ) != 0 {
		goto d9
	}
	bz = ej
ea:
	mO = m.G1
	if mO == 0 {
		goto eb
	}
ec:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(ek == 1) != 0 {
		goto ed
	}
	el = cQ
ee:
	mS = m.G1
	if mS == 0 {
		goto ef
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m2 = m.G1
	if m2 == 1 {
		d = bx
		e = aq
		f = cN
		g = cO
		h = by
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 16
		goto a
	}
	gW = gV
	goto bk
d5:
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my - 16
	mz = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(cP)))
	mB = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	mC = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = mA
	eh = mD
	ei = mB
	ej = mC
	goto d6
C:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gU
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = gT
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 16
	gV = 0
	goto B
d7:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 4
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	ek = mK
	goto d8
d9:
	gR = 0
	m.StepsLeft = b - 1
	mM = Fn2659(m, gR, 32794, 20)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		gT = ej
		gU = gR
		goto C
	}
	bz = mM
	goto ea
eb:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = bz
	goto ec
ed:
	m.StepsLeft = b - 1
	mQ = Fn2731(m, eh)
	a = m.M
	b = m.StepsLeft
	gS = 1
	mR = m.G1
	if mR == gS {
		gT = bz
		gU = gS
		goto C
	}
	el = mQ
	goto ee
ef:
	*(*int32)(unsafe.Add(a, uint32(bz+16))) = ei
	*(*int32)(unsafe.Add(a, uint32(bz+8))) = el
	gV = el
	goto B
bm:
	if aq != 0 {
		goto eg
	}
eh:
	gX = aM + aq
	m4 = 0
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(m4)
	em = gX
	goto bn
eg:
	base.MemoryCopy(m, aM, by, aq)
	goto eh
bo:
	cS = 0
	m6 = m.G1
	if m6 == 2 {
		goto ei
	}
	cT = aM
	cU = 10
	bB = cS
	gY = cS
	gZ = cS
ej:
	ng = m.G1
	if ng == 2 {
		goto ek
	}
	en = cS
el:
	nn = m.G1
	if nn == 0 {
		goto em
	}
	ep = gY
	eq = gZ
en:
	np = m.G1
	g1 = 0
	if base.B2i32(np == g1)|base.B2i32(en == g1) != 0 {
		goto eo
	}
	bC = cU
ep:
	ns = m.G1
	if ns != 0 {
		goto eq
	}
	er = base.B2i32(bB == 0)
er:
	nt = m.G1
	if nt == 0 {
		goto es
	}
et:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(en == 1) != 0 {
		goto eu
	}
ev:
	nw = m.G1
	if nw == 0 {
		goto ew
	}
D:
	nx = m.G1
	if nx == 0 {
		goto ex
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	nH = m.G1
	if nH == 1 {
		d = aM
		e = em
		f = aN
		g = aO
		h = by
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 17
		goto a
	}
	aP = g8
	goto bp
ei:
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 - 20
	na = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(na)))
	nb = *(*int32)(unsafe.Add(a, uint32(bA)))
	nc = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ne = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	nf = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cT = nb
	cU = nf
	bB = nc
	gY = nd
	gZ = ne
	goto ej
F:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = g7
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = cT
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = g6
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = ep
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = eq
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	g8 = 0
	goto E
ek:
	nh = m.G2
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = nj - 4
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	en = nm
	goto el
em:
	no = m.G0
	eo = no - 16
	m.G0 = eo
	if bB != 0 {
		goto ey
	}
	g0 = eo + 12
ez:
	ep = eo
	eq = g0
	goto en
ey:
	g0 = 0
	goto ez
eo:
	g2 = 0
	m.StepsLeft = b - 1
	nq = Fn1589(m, cT, -1, eq, g2, cU, 7)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		g5 = cU
		g6 = bB
		g7 = g2
		goto F
	}
	bC = nq
	goto ep
eq:
	er = bB
	goto er
es:
	if er != 0 {
		goto D
	}
	if bC != 2 {
		goto D
	}
	goto et
eu:
	m.StepsLeft = b - 1
	Fn2352(m, cT)
	a = m.M
	b = m.StepsLeft
	g3 = 1
	nv = m.G1
	if nv == g3 {
		g5 = bC
		g6 = er
		g7 = g3
		goto F
	}
	goto ev
ew:
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	m.G0 = ep + 16
	if bC == 2 {
		goto eA
	}
	g4 = bC
eB:
	g8 = g4
	goto E
eA:
	g4 = 1
	goto eB
bq:
	es = C + 12
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	if et != 0 {
		goto eC
	}
eD:
	nK = *(*int32)(unsafe.Add(a, _consts[15]))
	eu = es
	cV = nK
	goto br
eC:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(et+16))) = g9
	ha = et + 8
	nJ = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = g9
	m.StepsLeft = b - 1
	Fn2673(m, nJ)
	a = m.M
	b = m.StepsLeft
	goto eD
bs:
	hb = nL
	goto bt
bu:
	ev = eu
	ew = cV
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(c == 18) != 0 {
		goto eF
	}
	aQ = ew
eG:
	nP = m.G1
	if nP == 0 {
		goto eH
	}
	hd = ev
eI:
	ex = hd
	bE = aQ
	goto bv
eF:
	m.StepsLeft = b - 1
	nN = Fn5582(m, 16780213, 4)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		d = aP
		e = ev
		f = aN
		g = aO
		h = ew
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 18
		goto a
	}
	aQ = nN
	goto eG
eH:
	*(*int32)(unsafe.Add(a, _consts[15])) = aQ
	hc = base.B2i32(aQ == 0)
	if aQ == 0 {
		ev = hc
		ew = aQ
		goto eE
	}
	hd = hc
	goto eI
bw:
	m.StepsLeft = b - 1
	nR = Fn5587(m, bE)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == 1 {
		d = aP
		e = ex
		f = aN
		g = aO
		h = bE
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 19
		goto a
	}
	cW = nR
	goto bx
by:
	m.StepsLeft = b - 1
	nU = Fn2883(m, ae, cW, aP)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		d = aP
		e = cW
		f = aN
		g = aO
		h = bE
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 20
		goto a
	}
	he = nU
	goto bz
bA:
	cZ = cX
	goto bB
bC:
	if cZ != 0 {
		goto h
	}
	nY = *(*int32)(unsafe.Add(a, _consts[16]))
	c0 = nY
	goto bD
bE:
	hf = nZ
	goto bF
bG:
	ey = cZ
	ez = c0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(c == 21) != 0 {
		goto eK
	}
	aU = ez
eL:
	n3 = m.G1
	if n3 == 0 {
		goto eM
	}
	hh = ey
eN:
	eA = hh
	c1 = aU
	goto bH
eK:
	m.StepsLeft = b - 1
	n1 = Fn5582(m, 16818320, 5)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		d = ey
		e = aR
		f = aS
		g = aT
		h = ez
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 21
		goto a
	}
	aU = n1
	goto eL
eM:
	*(*int32)(unsafe.Add(a, _consts[16])) = aU
	hg = base.B2i32(aU == 0)
	if aU == 0 {
		ey = hg
		ez = aU
		goto eJ
	}
	hh = hg
	goto eN
bI:
	m.StepsLeft = b - 1
	n5 = Fn5587(m, c1)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		d = eA
		e = aR
		f = aS
		g = aT
		h = c1
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 22
		goto a
	}
	eB = n5
	goto bJ
bK:
	m.StepsLeft = b - 1
	n8 = Fn2883(m, ae, eB, s)
	a = m.M
	b = m.StepsLeft
	n9 = m.G1
	if n9 == 1 {
		d = eB
		e = aR
		f = aS
		g = aT
		h = c1
		i = J
		j = K
		k = t
		l = u
		n = s
		o = E
		p = v
		q = w
		r = 23
		goto a
	}
	goto h
bL:
	m.G0 = C + 16
	goto bM
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, lG, lH, lI, lJ, lK, l, lL, lM, lN, lO, lP, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9, p, e, df, c, f int32
	var dg, h0, dh, h1, a1, ab, a2, aM, a3, s, a4, eI, a5, a6, a7, ma int32
	var mb, mc, md, me, mf, mg, g, mh, h2, h3, di, h, mi, h4, eJ, mj int32
	var mk, ml, mm, mn, eK, mo, mp, mq, eL, eM, dj, mr, ms, mt, mu, mv int32
	var mw, mx, eN, my, mz, h5, mA, mB, dk, mC, h6, h7, mD, mE, dl, mF int32
	var mG, h8, mH, h9, mI, ia, ib, mJ, mK, mL, mM, mN, mO, eO, mP, mQ int32
	var mR, ic, mS, j, mT, dm, mU, eP, dn, eQ, eR, mV, i, eS, do, cc int32
	var mW, mX, mY, mZ, m0, m1, id, m2, m3, ie, ig, m4, m5, m6, m7, m8 int32
	var m9, na, ih, nb, ii, ij, eT, cd, eU, cl, ik, eV, il, im, dp, dq int32
	var in, io, nc, eW, nd, ip, eX, ne, eY, eZ, iq, ir, is, it, e0, ce int32
	var e1, cm, iu, e2, iv, iw, dr, ds, ix, iy, nf, iz, e3, ng, e4, e5 int32
	var iA, iB, iC, iD, iE, e6, cf, e7, cn, iF, e8, iG, iH, dt, du, iI int32
	var iJ, nh, iK, e9, ni, fa, fb, iL, iM, iN, dv, iO, iP, fc, cg, fd int32
	var co, iQ, fe, iR, iS, dw, dx, iT, iU, nj, iV, iW, ff, fg, iX, a8 int32
	var a9, fh, fi, nk, iY, iZ, nl, nm, cp, nn, no, np, fj, nq, nr, ns int32
	var nt, nu, nv, nw, i0, nx, ny, nz, i1, i2, nA, ch, nB, nC, cq, nD int32
	var i3, nE, i4, nF, nG, nH, nI, nJ, fk, nK, nL, nM, fl, fm, i5, nN int32
	var nO, nP, nQ, nR, nS, nT, dy, nU, nV, dz, dA, nW, nX, nY, dB, dC int32
	var nZ, i6, n0, n1, dD, n2, dE, n3, n4, n5, dF, dG, n6, fn, n7, n8 int32
	var fo, n9, ci, fp, oa, ob, i7, oc, od, oe, i8, cr, of, og, fq, i9 int32
	var dH, oh, ja, jb, oi, fr, fs, ft, oj, ok, ol, om, on, oo, fu, op int32
	var oq, or, jc, os, fv, ot, jd, ou, je, ov, jf, jg, jh, d, ji, t int32
	var ow, ox, dI, oy, dJ, oz, jj, dK, oA, fw, cj, jk, jl, jm, jn, fx int32
	var jo, jp, jq, fy, jr, js, oB, cs, jt, dL, oC, ju, oD, oE, oF, oG int32
	var oH, jv, oI, oJ, dM, jw, oK, oL, oM, oN, oO, oP, oQ, jx, oR, oS int32
	var fz, oT, jy, fA, oU, oV, jz, oW, oX, oY, oZ, o0, o1, o2, jA, o3 int32
	var o4, o5, jB, o6, q, o7, jC, o8, o9, k, jD, v, jE, ct, fB, jF int32
	var dN, jG, bM, ac, Y, w, fC, ad, u, ba, fD, aN, jH, bb, jI, fE int32
	var fF, fG, dO, jJ, jK, bN, fH, bO, aO, aP, jL, jM, bP, jN, pa, cu int32
	var aQ, jO, bQ, cv, fI, dP, jP, jQ, jR, jS, fJ, fK, fL, dQ, jT, pb int32
	var jU, bc, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, dR, fM, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, pc, j5, j6, cw, pd, j7, pe int32
	var pf, bR, pg, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var fN, kl, km, kn, ko, kp, kq, kr, ks, kt, ph, ku, kv, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, pi, d3, kw, kx, ky, kz, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, kA, gp, gq, gr, gs, gt, pj, ae, af int32
	var x, z, ag, gu, bS, bT, ah, y, gv, ai, d4, aj, ak, gw, al, am int32
	var an, ao, ap, pk, kB, kC, kD, kE, bd, kF, kG, kH, kI, kJ, gx, aq int32
	var aR, cx, pl, cy, cz, be, cA, gy, gz, gA, d5, d6, d7, d8, d9, gB int32
	var cB, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, pm int32
	var cC, cD, eo, bU, cE, cF, gC, ep, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, pn, eq, kK, bV, gD, gE, kL, kM, kN, aS, bW int32
	var gF, aT, bX, bf, bY, bZ, b0, bg, bh, bi, b1, b2, b3, aU, bj, b4 int32
	var b5, b6, b7, po, gG, pp, gH, pq, gI, kO, b8, Z, ar, as, A, b9 int32
	var at, au, B, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, pr int32
	var er, kP, gJ, es, ps, et, pt, pu, pv, pw, px, eu, py, pz, pA, pB int32
	var ev, gK, gL, gM, pC, pD, pE, pF, pG, pH, pI, gN, pJ, pK, ew, pL int32
	var kQ, kR, pM, pN, cT, pO, pP, pQ, pR, gO, gP, gQ, pS, pT, kS, pU int32
	var kT, pV, kU, kV, kW, kX, kY, pW, pX, pY, pZ, p0, p1, ex, p2, p3 int32
	var p4, kZ, p5, gR, p6, p7, ey, p8, p9, qa, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, aV, bz, bA, bB, bC, bD, qb int32
	var qc, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, qd, hd, k0, k1, k2, he, hf, hg, hh, hi int32
	var hj, ez, hk, hl, eA, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var qe, k3, qf, k4, ca, eB, eC, bE, bF, cU, bG, bH, r, aa, aW, bI int32
	var aX, bJ, aY, bK, aH, bL, aI, aZ, a0, qg, qh, k5, hx, eD, cb, qi int32
	var k6, qj, qk, aJ, ql, k7, eE, ck, qm, qn, qo, k8, qp, hy, hz, qq int32
	var qr, qs, k9, hA, cV, cW, cX, cY, aK, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, aL, da, db, dc, qt, qu, la, lb, lc, ld, hB, qv int32
	var qw, hC, hD, hE, hF, hG, eF, hH, hI, eG, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, qx, le, lf, lg, lh, li, eH, lj, lk, hV int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, qy, qz, hW, qA int32
	var hX, qB, qC, qD, qE, qF, lx, qG, qH, dd, ly, qI, qJ, qK, qL, qM int32
	var qN, qO, hY, qP, qQ, lz, de, lA, qR, qS, lB, qT, qU, qV, qW, hZ int32
	var qX, lC, qY, qZ, lD, lE, q0, q1, q2, q3, q4, q5, lF, q6, q7, q8 int32
	var q9, ra, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, rb, rc, rd, re, rf, rg, n, rh, ri int32
	var rj int32
	o = 0
	lG = m.G1
	if lG == 2 {
		goto N
	}
	p = l0
	e = l1
	df = l2
	c = l3
	f = l4
	dg = o
	h0 = o
	dh = o
	h1 = o
	a1 = o
	ab = o
	a2 = o
	aM = o
	a3 = o
	s = o
	a4 = o
	eI = o
	a5 = o
	a6 = o
	a7 = o
O:
	ma = m.G1
	if ma == 2 {
		goto P
	}
	g = o
Q:
	mh = m.G1
	if mh == 0 {
		goto R
	}
	di = h0
	h = h1
S:
	mi = m.G1
	h4 = 0
	if base.B2i32(mi == h4)|base.B2i32(g == h4) != 0 {
		goto T
	}
	j = eI
U:
	mT = m.G1
	if mT != 0 {
		goto V
	}
	dm = base.B2i32(e == 0)
W:
	mU = m.G1
	if mU == 0 {
		goto X
	}
	i = dm
	eS = dg
	do = di
	cc = dh
Y:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	ch = eS
aa:
	nB = m.G1
	if nB == 0 {
		goto ab
	}
	cq = do
ac:
	nD = m.G1
	if cq != 0 {
		goto ad
	}
	i3 = 1
ae:
	if i3 != 0 {
		goto af
	}
	jd = a5
ag:
	ou = m.G1
	if ou == 0 {
		goto ah
	}
	jf = i
	jg = cq
	jh = jd
ai:
	d = jf
	ji = jg
	t = jh
aj:
	ow = m.G1
	if ow == 0 {
		goto ak
	}
	dL = ji
al:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(g == 3) != 0 {
		goto am
	}
	q = a6
an:
	o7 = m.G1
	if o7 == 0 {
		goto ao
	}
	jV = ch
	jW = dL
	jX = cc
	jY = a1
	jZ = ab
	j0 = a2
	j1 = aM
	j2 = a3
	j3 = a4
	j4 = a7
ap:
	dR = d
	fM = jV
	dS = jW
	dT = jX
	dU = jY
	dV = jZ
	dW = j0
	dX = j1
	dY = j2
	dZ = j3
	d0 = t
	d1 = q
	d2 = j4
aq:
	pc = m.G1
	if pc == 0 {
		goto ar
	}
	cw = e
as:
	pd = m.G1
	if base.B2i32(pd == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	bR = fM
au:
	pg = m.G1
	if pg == 0 {
		goto av
	}
	ka = p
	kb = cw
	kc = dR
	kd = c
	ke = f
	kf = bR
	kg = dS
	kh = dT
	ki = h
	kj = dU
	kk = dV
	fN = dW
	kl = dX
	km = g
	kn = dY
	ko = s
	kp = dZ
	kq = j
	kr = d0
	ks = d1
	kt = d2
aw:
	ph = m.G1
	if ph != 0 {
		goto ax
	}
	ku = 0
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(ku)
	kv = ku
ay:
	fO = ka
	fP = kb
	fQ = kc
	fR = kd
	fS = ke
	fT = kf
	fU = kg
	fV = kh
	fW = ki
	fX = kj
	fY = kk
	fZ = fN
	f0 = kl
	f1 = km
	f2 = ko
	f3 = kp
	f4 = kq
	f5 = kr
	f6 = ks
	f7 = kt
	f8 = kv
n:
	pi = m.G1
	if pi == 0 {
		goto az
	}
	kw = fO
	kx = fY
	ky = fZ
	kz = f0
aA:
	f9 = kw
	ga = fP
	gb = fQ
	gc = fR
	gd = fS
	ge = fT
	gf = fU
	gg = fV
	gh = fW
	gi = fX
	gj = kx
	gk = ky
	gl = kz
	gm = f1
	gn = f8
	kA = f2
	gp = f3
	gq = f4
	gr = f5
	gs = f6
	gt = f7
aB:
	pj = m.G1
	if pj == 0 {
		goto aC
	}
	ae = f9
	af = ga
	x = gb
	z = gc
	ag = gd
	gu = ge
	bS = gf
	bT = gg
	ah = gh
	y = gi
	gv = gj
	ai = gk
	d4 = gl
	aj = gm
	ak = gn
	gw = kA
	al = gp
	am = gq
	an = gr
	ao = gs
	ap = gt
o:
	pk = m.G1
	if pk == 0 {
		goto aD
	}
	d5 = ae
	d6 = af
	d7 = x
	d8 = z
	d9 = ag
	gB = gu
	cB = bS
	ea = bT
	eb = ah
	ec = y
	ed = gv
	ee = ai
	ef = d4
	eg = aj
	eh = ak
	ei = gw
	ej = al
	ek = am
	el = an
	em = ao
	en = ap
p:
	pm = m.G1
	if pm == 0 {
		goto aE
	}
	cC = d5
	cD = d6
	eo = d7
	bU = d8
	cE = d9
	cF = gB
	gC = cB
	ep = ea
	cG = eb
	cH = ec
	cI = ed
	cJ = ee
	cK = ef
	cL = eg
	cM = eh
	cN = ei
	cO = ej
	cP = ek
	cQ = el
	cR = em
	cS = en
q:
	pn = m.G1
	if pn == 0 {
		goto aF
	}
	kL = eo
	kM = gC
	kN = ep
aG:
	aS = cC
	bW = cD
	gF = kL
	aT = bU
	bX = cE
	bf = cF
	bY = kM
	bZ = kN
	b0 = cG
	bg = cH
	bh = cI
	bi = cJ
	b1 = cK
	b2 = cL
	b3 = cM
	aU = cN
	bj = cO
	b4 = cP
	b5 = cQ
	b6 = cR
	b7 = cS
r:
	po = m.G1
	if po == 0 {
		goto aH
	}
	kO = gF
aI:
	b8 = aS
	Z = bW
	ar = kO
	as = aT
	A = bX
	b9 = bf
	at = bY
	au = bZ
	B = b0
	av = bg
	aw = bh
	ax = bi
	ay = b1
	az = b2
	aA = b3
	aB = aU
	aC = bj
	aD = b4
	aE = b5
	aF = b6
	aG = b7
c:
	pr = m.G1
	if pr == 0 {
		goto aJ
	}
	gJ = b8
	es = b9
aK:
	ps = m.G1
	if base.B2i32(ps == 0)|base.B2i32(az == 5) != 0 {
		goto aL
	}
	gR = gJ
aM:
	p6 = m.G1
	if p6 == 0 {
		goto aN
	}
	ey = gR
aO:
	p8 = m.G1
	if base.B2i32(p8 == 0)|base.B2i32(az == 6) != 0 {
		goto aP
	}
aQ:
	qa = m.G1
	if qa == 0 {
		goto aR
	}
	bk = ey
	bl = Z
	bm = ar
	bn = as
	bo = A
	bp = es
	bq = at
	br = au
	bs = B
	bt = av
	bu = aw
	bv = ax
	bw = ay
	bx = az
	by = aA
	aV = aB
	bz = aC
	bA = aD
	bB = aE
	bC = aF
	bD = aG
d:
	qb = m.G1
	if qb == 0 {
		goto aS
	}
	gS = bk
	gT = bl
	gU = bm
	gV = bn
	gW = bo
	gX = bp
	gY = bq
	gZ = br
	g0 = bs
	g1 = bt
	g2 = bu
	g3 = bv
	g4 = bw
	g5 = bx
	g6 = by
	g7 = aV
	g8 = bz
	g9 = bA
	ha = bB
	hb = bC
	hc = bD
s:
	qd = m.G1
	if qd == 0 {
		goto aT
	}
	k0 = gS
	k1 = g4
	k2 = g6
aU:
	he = k0
	hf = gT
	hg = gU
	hh = gV
	hi = gW
	hj = gX
	ez = gY
	hk = gZ
	hl = g0
	eA = g1
	hm = g2
	hn = g3
	ho = k1
	hp = g5
	hq = k2
	hr = g7
	hs = g8
	ht = g9
	hu = ha
	hv = hb
	hw = hc
t:
	qe = m.G1
	if qe == 0 {
		goto aV
	}
	k4 = hf
aW:
	ca = he
	eB = k4
	eC = hg
	bE = hh
	bF = hi
	cU = hj
	bG = ez
	bH = hk
	r = hl
	aa = eA
	aW = hm
	bI = hn
	aX = ho
	bJ = hp
	aY = hq
	bK = hr
	aH = hs
	bL = ht
	aI = hu
	aZ = hv
	a0 = hw
g:
	qg = m.G1
	if qg == 0 {
		goto aX
	}
	eD = eB
	cb = eC
aY:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(bJ == 7) != 0 {
		goto aZ
	}
	aJ = cU
a0:
	ql = m.G1
	if ql == 0 {
		goto a1
	}
	eE = ca
	ck = eD
a2:
	qm = m.G1
	if base.B2i32(qm == 0)|base.B2i32(bJ == 8) != 0 {
		goto a3
	}
	k8 = eE
a4:
	qp = m.G1
	if qp == 0 {
		goto a5
	}
	hz = k8
a6:
	qq = m.G1
	if base.B2i32(qq == 0)|base.B2i32(bJ == 9) != 0 {
		goto a7
	}
	k9 = hz
a8:
	hA = k9
	cV = ck
	cW = cb
	cX = bE
	cY = bF
	aK = aJ
	cZ = bG
	c0 = bH
	c1 = r
	c2 = aa
	c3 = aW
	c4 = bI
	c5 = aX
	c6 = bJ
	c7 = aY
	c8 = bK
	c9 = aH
	aL = bL
	da = aI
	db = aZ
	dc = a0
u:
	qt = m.G1
	if qt == 0 {
		goto a9
	}
	hB = hA
ba:
	qv = m.G1
	if base.B2i32(qv == 0)|base.B2i32(c6 == 10) != 0 {
		goto bb
	}
bc:
	hC = hB
	hD = cV
	hE = cW
	hF = cX
	hG = cY
	eF = aK
	hH = cZ
	hI = c0
	eG = c1
	hJ = c2
	hK = c3
	hL = c4
	hM = c5
	hN = c6
	hO = c7
	hP = c8
	hQ = c9
	hR = aL
	hS = da
	hT = db
	hU = dc
v:
	qx = m.G1
	if qx == 0 {
		goto bd
	}
	le = hC
	lf = hD
	lg = hE
	lh = hF
	li = hG
	eH = eF
	lj = hH
	lk = hI
	hV = eG
	ll = hJ
	lm = hK
	ln = hL
	lo = hM
	lp = hN
	lq = hO
	lr = hP
	ls = hQ
	lt = hR
	lu = hS
	lv = hT
	lw = hU
be:
	qy = m.G1
	if qy == 0 {
		goto bf
	}
	hW = le
bg:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(lp == 11) != 0 {
		goto bh
	}
bi:
	ra = m.G1
	if ra == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	lH = m.G2
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = lJ - 80
	lK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(lK)))
	lL = *(*int32)(unsafe.Add(a, uint32(l)))
	lM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	lP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	lQ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	lR = *(*int32)(unsafe.Add(a, uint32(l)+28))
	lS = *(*int32)(unsafe.Add(a, uint32(l)+32))
	lT = *(*int32)(unsafe.Add(a, uint32(l)+36))
	lU = *(*int32)(unsafe.Add(a, uint32(l)+40))
	lV = *(*int32)(unsafe.Add(a, uint32(l)+44))
	lW = *(*int32)(unsafe.Add(a, uint32(l)+48))
	lX = *(*int32)(unsafe.Add(a, uint32(l)+52))
	lY = *(*int32)(unsafe.Add(a, uint32(l)+56))
	lZ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	l5 = *(*int32)(unsafe.Add(a, uint32(l)+64))
	l6 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	l7 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	l8 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = lL
	e = l9
	df = lM
	c = lN
	f = lO
	dg = lP
	h0 = lQ
	dh = lR
	h1 = lS
	a1 = lU
	ab = lV
	a2 = lW
	aM = lT
	a3 = lX
	s = lY
	a4 = lZ
	eI = l5
	a5 = l6
	a6 = l7
	a7 = l8
	goto O
a:
	rb = m.G2
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	*(*int32)(unsafe.Add(a, uint32(rc))) = X
	rd = m.G2
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = rf + 4
	rg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = W
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 80
	m.StepsLeft = b
	return 0
P:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	g = mg
	goto Q
R:
	h2 = m.G0
	h3 = h2 - 48
	m.G0 = h3
	di = h2
	h = h3
	goto S
T:
	eJ = 0
	mj = m.G1
	if mj == 2 {
		goto bk
	}
	eL = df
	eM = eJ
	dj = 17139440
bl:
	mr = m.G1
	if mr == 2 {
		goto bm
	}
	eN = eJ
bn:
	my = m.G1
	if my == 0 {
		goto bo
	}
	h5 = eJ
bp:
	mA = m.G1
	if mA == 0 {
		goto bq
	}
	dk = eL
br:
	mC = m.G1
	h6 = 0
	if base.B2i32(mC == h6)|base.B2i32(eN == h6) != 0 {
		goto bs
	}
bt:
	mE = m.G1
	if mE == 0 {
		goto bu
	}
	dl = dk
bv:
	mF = m.G1
	if base.B2i32(mF == 0)|base.B2i32(eN == 1) != 0 {
		goto bw
	}
	h9 = dl
bx:
	mI = m.G1
	if mI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mS = m.G1
	if mS == 1 {
		C = p
		D = e
		E = df
		F = c
		G = f
		H = dg
		I = di
		J = dh
		K = h
		L = a1
		N = ab
		O = a2
		P = aM
		Q = a3
		R = s
		S = a4
		T = eI
		U = a5
		V = a6
		W = a7
		X = 0
		goto a
	}
	j = ic
	goto U
bk:
	mk = m.G2
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mk))) = mm - 12
	mn = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(mn)))
	mo = *(*int32)(unsafe.Add(a, uint32(eK)))
	mp = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	mq = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = mo
	eM = mp
	dj = mq
	goto bl
x:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = ib
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	mO = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ia
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(eO)+8)) = dj
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR + 12
	ic = 0
	goto w
bm:
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu - 4
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	eN = mx
	goto bn
bo:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(dj+32))))
	h5 = base.B2i32(mz&2 == 0)
	goto bp
bq:
	if h5 != 0 {
		dl = eL
		goto bv
	}
	mB = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = mB
	goto br
bs:
	h7 = 0
	m.StepsLeft = b - 1
	Fn2311(m, dk, 16876992, h7)
	a = m.M
	b = m.StepsLeft
	mD = m.G1
	if mD == 1 {
		ia = dk
		ib = h7
		goto x
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	mG = Fn2668(m, dl, 0, eM, dj, 20)
	a = m.M
	b = m.StepsLeft
	h8 = 1
	mH = m.G1
	if mH == h8 {
		ia = dl
		ib = h8
		goto x
	}
	h9 = mG
	goto bx
by:
	ic = h9
	goto w
V:
	dm = df
	goto W
X:
	if dm != 0 {
		dR = dm
		fM = dg
		dS = di
		dT = dh
		dU = a1
		dV = ab
		dW = a2
		dX = aM
		dY = a3
		dZ = a4
		d0 = a5
		d1 = a6
		d2 = a7
		goto aq
	}
	eP = e - 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = eP + 1
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	eR = eQ - 14
	if eQ == 32 {
		eP = dn
		goto y
	}
	mV = base.B2i32(4294967290 < uint32(eR))
	if 4294967290 < uint32(eR) {
		eP = dn
		goto y
	}
	i = dn
	eS = eQ
	do = mV
	cc = eR
	goto Y
Z:
	mX = m.G1
	if mX == 2 {
		goto bz
	}
	ie = o
	ig = o
bA:
	m4 = m.G1
	if m4 == 2 {
		goto bB
	}
	ih = o
bC:
	nb = m.G1
	if nb == 0 {
		goto bD
	}
	eW = ie
bE:
	nd = m.G1
	if nd == 0 {
		goto bF
	}
	fh = eW
	fi = ig
bG:
	nk = m.G1
	iY = 0
	if base.B2i32(nk == iY)|base.B2i32(ih == iY) != 0 {
		goto bH
	}
	cp = fh
bI:
	nn = m.G1
	if nn == 0 {
		goto bJ
	}
bK:
	fj = cp
z:
	nq = m.G1
	if nq == 0 {
		i1 = fj
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	i2 = 1
	nA = m.G1
	if nA == i2 {
		C = p
		D = e
		E = i
		F = c
		G = f
		H = eS
		I = do
		J = cc
		K = h
		L = a1
		N = ab
		O = a2
		P = aM
		Q = a3
		R = s
		S = a4
		T = j
		U = a5
		V = a6
		W = a7
		X = i2
		goto a
	}
	ch = i1
	goto aa
bz:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 8
	m1 = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(id)))
	m3 = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ie = m2
	ig = m3
	goto bA
bL:
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = 0
	nt = m.G2
	nu = m.G2
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = nv + 4
	nw = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = fh
	*(*int32)(unsafe.Add(a, uint32(i0)+4)) = fi
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 8
	i1 = 0
	goto A
bB:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	ih = na
	goto bC
bD:
	ii = 16777833
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ij == 0 {
		goto bM
	}
	eT = i + 1
	cd = ii
	eU = 7
	cl = ij
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if cl != ik {
		dp = cd
		dq = cl
		goto h
	}
	if ik == 0 {
		dp = cd
		dq = cl
		goto h
	}
	if eU == 0 {
		dp = cd
		dq = cl
		goto h
	}
	eV = 1
	il = cd + eV
	im = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if im != 0 {
		eT = eT + eV
		cd = il
		eU = eU - eV
		cl = im
		goto bN
	}
	dp = il
	dq = 0
h:
	in = dp
	io = dq
bO:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	eW = io - nc
	goto bE
bM:
	in = ii
	io = 0
	goto bO
bF:
	if eW != 0 {
		goto B
	}
	ip = 17139392
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ne = base.B2i32(eX == 0)
	if eX == 0 {
		a8 = ne
		a9 = ip
		goto b
	}
	eY = i + 9
	eZ = eX
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eZ&255 != 32 {
		goto bQ
	}
bR:
	iq = eY + 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if ir != 0 {
		eY = iq
		eZ = ir
		goto bP
	}
	a8 = iq
	a9 = ip
b:
	fh = a8
	fi = a9
	goto bG
B:
	is = 16777832
	it = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if it == 0 {
		goto bS
	}
	e0 = i + 1
	ce = is
	e1 = 8
	cm = it
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if cm != iu {
		dr = ce
		ds = cm
		goto i
	}
	if iu == 0 {
		dr = ce
		ds = cm
		goto i
	}
	if e1 == 0 {
		dr = ce
		ds = cm
		goto i
	}
	e2 = 1
	iv = ce + e2
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	if iw != 0 {
		e0 = e0 + e2
		ce = iv
		e1 = e1 - e2
		cm = iw
		goto bT
	}
	dr = iv
	ds = 0
i:
	ix = dr
	iy = ds
bU:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	if iy-nf != 0 {
		goto C
	}
	iz = 17139404
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	ng = base.B2i32(e3 == 0)
	if e3 == 0 {
		a8 = ng
		a9 = iz
		goto b
	}
	e4 = e3
	e5 = i + 10
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e4&255 != 32 {
		goto bW
	}
bX:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	iB = 0
	iC = base.B2i32(iA == iB)
	if iC == iB {
		e4 = iA
		e5 = e5 + 1
		goto bV
	}
	a8 = iC
	a9 = iz
	goto b
bQ:
	if uint32(base.I32_extend8_s(eZ)-14) < 4294967291 {
		goto B
	}
	goto bR
C:
	iD = 16777822
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iE == 0 {
		goto bY
	}
	e6 = i + 1
	cf = iD
	e7 = 8
	cn = iE
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cn != iF {
		dt = cf
		du = cn
		goto j
	}
	if iF == 0 {
		dt = cf
		du = cn
		goto j
	}
	if e7 == 0 {
		dt = cf
		du = cn
		goto j
	}
	e8 = 1
	iG = cf + e8
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	if iH != 0 {
		e6 = e6 + e8
		cf = iG
		e7 = e7 - e8
		cn = iH
		goto bZ
	}
	dt = iG
	du = 0
j:
	iI = dt
	iJ = du
b0:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	if iJ-nh != 0 {
		goto D
	}
	iK = 17139416
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	ni = base.B2i32(e9 == 0)
	if e9 == 0 {
		a8 = ni
		a9 = iK
		goto b
	}
	fa = e9
	fb = i + 10
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fa&255 != 32 {
		goto b2
	}
b3:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	iM = 0
	iN = base.B2i32(iL == iM)
	if iN == iM {
		fa = iL
		fb = fb + 1
		goto b1
	}
	a8 = iN
	a9 = iK
	goto b
bS:
	ix = is
	iy = 0
	goto bU
bW:
	if uint32(base.I32_extend8_s(e4)-14) < 4294967291 {
		goto C
	}
	goto bX
D:
	dv = 0
	iO = 16887773
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iP == 0 {
		goto b4
	}
	fc = i + 1
	cg = iO
	fd = 2
	co = iP
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if co != iQ {
		dw = cg
		dx = co
		goto k
	}
	if iQ == 0 {
		dw = cg
		dx = co
		goto k
	}
	if fd == 0 {
		dw = cg
		dx = co
		goto k
	}
	fe = 1
	iR = cg + fe
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if iS != 0 {
		fc = fc + fe
		cg = iR
		fd = fd - fe
		co = iS
		goto b5
	}
	dw = iR
	dx = 0
k:
	iT = dw
	iU = dx
b6:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	if iU-nj != 0 {
		fj = dv
		goto z
	}
	iV = 17139428
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if iW == 0 {
		a8 = dv
		a9 = iV
		goto b
	}
	ff = iW
	fg = i + 4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ff&255 != 32 {
		goto b8
	}
b9:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if iX != 0 {
		ff = iX
		fg = fg + 1
		goto b7
	}
	a8 = dv
	a9 = iV
	goto b
bY:
	iI = iD
	iJ = 0
	goto b0
b2:
	if uint32(base.I32_extend8_s(fa)-14) < 4294967291 {
		goto D
	}
	goto b3
b4:
	iT = iO
	iU = 0
	goto b6
b8:
	if uint32(base.I32_extend8_s(ff)-14) < 4294967291 {
		fj = dv
		goto z
	}
	goto b9
bH:
	iZ = 1
	m.StepsLeft = b - 1
	nl = Fn2663(m, iZ, 24)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == iZ {
		goto bL
	}
	cp = nl
	goto bI
bJ:
	*(*int64)(unsafe.Add(a, uint32(cp)+4)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(cp)+20)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	np = int32(*(*uint16)(unsafe.Add(a, uint32(no<<1)+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(cp)+16)) = uint16(np)
	goto bK
ab:
	if ch != 0 {
		hA = p
		cV = e
		cW = i
		cX = c
		cY = f
		aK = ch
		cZ = do
		c0 = cc
		c1 = h
		c2 = a1
		c3 = ab
		c4 = a2
		c5 = aM
		c6 = g
		c7 = a3
		c8 = s
		c9 = a4
		aL = j
		da = a5
		db = a6
		dc = a7
		goto u
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cq = base.B2i32(nC == 35)
	goto ac
ad:
	i3 = nD
	goto ae
af:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(g == 2) != 0 {
		goto ca
	}
	fv = a5
cb:
	ot = m.G1
	if ot == 0 {
		d = i
		ji = cq
		t = fv
		goto aj
	}
	jd = fv
	goto ag
ca:
	i4 = 0
	nF = m.G1
	if nF == 2 {
		goto cc
	}
	fl = p
	fm = 1
	i5 = i4
cd:
	nN = m.G1
	if nN == 2 {
		goto ce
	}
	dy = i4
cf:
	nU = m.G1
	if nU == 0 {
		goto cg
	}
	dz = fl
	dA = fm
ch:
	nW = m.G1
	if nW == 0 {
		goto ci
	}
	dB = dA
	dC = i5
cj:
	nZ = m.G1
	i6 = 0
	if base.B2i32(nZ == i6)|base.B2i32(dy == i6) != 0 {
		goto ck
	}
	dD = dB
cl:
	n2 = m.G1
	if n2 != 0 {
		goto cm
	}
	dE = base.B2i32(dD != 2)
cn:
	n3 = m.G1
	if n3 == 0 {
		goto co
	}
	dF = dD
	dG = dE
cp:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(dy == 1) != 0 {
		goto cq
	}
	fo = dF
cr:
	n9 = m.G1
	if n9 == 0 {
		dH = fo
		goto l
	}
	ci = fo
	fp = dG
cs:
	oa = m.G1
	ob = m.G1
	if ob != 0 {
		goto ct
	}
	i7 = base.B2i32(ci&1 == 0)
cu:
	if oa|i7 != 0 {
		goto cv
	}
	cr = ci >> 1
cw:
	of = m.G1
	if of == 0 {
		goto cx
	}
	i9 = cr
cy:
	dH = i9
l:
	oh = m.G1
	if oh != 0 {
		goto cz
	}
	ja = dz
cA:
	jb = ja
cB:
	oi = m.G1
	if oi == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	os = m.G1
	if os == 1 {
		C = p
		D = e
		E = i
		F = c
		G = f
		H = ch
		I = cq
		J = cc
		K = h
		L = a1
		N = ab
		O = a2
		P = aM
		Q = a3
		R = s
		S = a4
		T = j
		U = a5
		V = a6
		W = a7
		X = 2
		goto a
	}
	fv = jc
	goto cb
cc:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 12
	nJ = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(fk)))
	nL = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	nM = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = nK
	fm = nM
	i5 = nL
	goto cd
m:
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(ok))) = ft
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on + 4
	oo = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = dz
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = fs
	op = m.G2
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(op))) = or + 12
	jc = 0
	goto E
ce:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dy = nT
	goto cf
cg:
	nV = base.I32_div_u_s(fl+8, int32(9))
	dz = nV
	dA = base.B2i32(fm == 0)
	goto ch
ci:
	if dA != 0 {
		dH = dA
		goto l
	}
	m.StepsLeft = b - 1
	nX = Fn5672(m)
	a = m.M
	b = m.StepsLeft
	nY = *(*int32)(unsafe.Add(a, _consts[18]))
	dB = nX
	dC = nY
	goto cj
ck:
	m.StepsLeft = b - 1
	n0 = Fn5678(m, dB, dC)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		fr = dB
		fs = dC
		ft = 0
		goto m
	}
	dD = n0
	goto cl
cm:
	dE = dC
	goto cn
co:
	if dE != 0 {
		ci = dD
		fp = dE
		goto cs
	}
	m.StepsLeft = b - 1
	n4 = Fn5672(m)
	a = m.M
	b = m.StepsLeft
	n5 = *(*int32)(unsafe.Add(a, _consts[18]))
	dF = n4
	dG = n5
	goto cp
cq:
	fn = 1
	m.StepsLeft = b - 1
	n7 = Fn5679(m, dF, dG, fn)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == fn {
		fr = dF
		fs = dG
		ft = fn
		goto m
	}
	fo = n7
	goto cr
ct:
	i7 = fp
	goto cu
cv:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(dy == 2) != 0 {
		goto cD
	}
	i8 = ci
cE:
	cr = i8
	goto cw
cD:
	m.StepsLeft = b - 1
	od = Fn3904(m, ci)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		fr = ci
		fs = fp
		ft = 2
		goto m
	}
	i8 = od
	goto cE
cx:
	if cr == 0 {
		dH = cr
		goto l
	}
	og = base.I32_div_u_s(cr+8, int32(9))
	fq = og + 2
	if uint32(fq) < uint32(dz) {
		jb = fq
		goto cB
	}
	i9 = fq
	goto cy
cz:
	ja = dH
	goto cA
cC:
	jc = jb
	goto E
ah:
	je = p + 8
	ov = base.I32_div_u_s(je, int32(9))
	jf = i + 1
	jg = je
	jh = ov
	goto ai
ak:
	if d&3 == 0 {
		cj = d
		goto e
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ox == 0 {
		goto cF
	}
	dI = d + 1
	if dI&3 == 0 {
		cj = dI
		goto e
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if oy == 0 {
		cs = dI
		goto f
	}
	dJ = d + 2
	if dJ&3 == 0 {
		cj = dJ
		goto e
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if oz == 0 {
		cs = dJ
		goto f
	}
	jj = 3
	dK = d + jj
	if dK&jj == 0 {
		cj = dK
		goto e
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if oA == 0 {
		cs = dK
		goto f
	}
	fw = d + 4
	if fw&3 != 0 {
		cs = fw
		goto f
	}
	cj = fw
e:
	jk = cj - 5
	jl = cj - 4
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = 4
	jn = jk + jm
	fx = jl + jm
	jo = *(*int32)(unsafe.Add(a, uint32(fx)))
	jp = -2139062144
	if (16843008-jo|jo)&jp == jp {
		jk = jn
		jl = fx
		goto cG
	}
	jq = jn
	fy = fx
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = 1
	js = jq + jr
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if oB != 0 {
		jq = js
		fy = fy + jr
		goto cH
	}
	cs = js
f:
	jt = cs - d
cI:
	dL = jt + 1
	goto al
cF:
	jt = 0
	goto cI
am:
	ju = 0
	oD = m.G1
	if oD == 2 {
		goto cJ
	}
	dM = dL
	jw = ju
cK:
	oK = m.G1
	if oK == 2 {
		goto cL
	}
	jx = ju
cM:
	oR = m.G1
	if oR == 0 {
		goto cN
	}
	fz = jw
cO:
	oT = m.G1
	jy = 0
	if base.B2i32(oT == jy)|base.B2i32(jx == jy) != 0 {
		goto cP
	}
	jz = dM
cQ:
	oW = m.G1
	if oW == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	o6 = m.G1
	if o6 == 1 {
		C = p
		D = e
		E = d
		F = c
		G = f
		H = ch
		I = dL
		J = cc
		K = h
		L = a1
		N = ab
		O = a2
		P = aM
		Q = a3
		R = s
		S = a4
		T = j
		U = t
		V = a6
		W = a7
		X = 3
		goto a
	}
	q = jB
	goto an
cJ:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 8
	oH = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(jv)))
	oJ = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	dM = oI
	jw = oJ
	goto cK
cS:
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = fA
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 4
	o2 = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = dM
	*(*int32)(unsafe.Add(a, uint32(jA)+4)) = fz
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 8
	jB = 0
	goto F
cL:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 4
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	jx = oQ
	goto cM
cN:
	oS = *(*int32)(unsafe.Add(a, _consts[10]))
	fz = oS
	goto cO
cP:
	fA = 0
	m.StepsLeft = b - 1
	oU = Fn5236(m, fA, fA, dM, fz)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		goto cS
	}
	jz = oU
	goto cQ
cR:
	jB = jz
	goto F
ao:
	jC = q + 12
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if o8&32 != 0 {
		goto cT
	}
	k = jC
cU:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(jD)
	v = jD - 43
	jE = 0
	ct = base.B2i32(v&253 == jE)
	fB = k + ct
	jF = d + ct
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	*(*uint8)(unsafe.Add(a, uint32(fB))) = uint8(dN)
	if dN == jE {
		goto cV
	}
	bM = d + 1
	ac = dN
	Y = ct
	w = ct
	fC = ab
	ad = fB
	u = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.I32_extend8_s(ac)
	if c == 0 {
		goto cW
	}
	aN = fC
cX:
	if ac&255 == 95 {
		goto cY
	}
	if uint32(ba-58) < 4294967286 {
		goto cZ
	}
	fE = 1
	fF = Y + fE
	fG = k + fF
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(w+bM))))
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(dO)
	jJ = w + fE
	jK = u + fE
	if dO != 0 {
		ac = dO
		Y = fF
		w = jJ
		fC = aN
		ad = fG
		u = jK
		goto G
	}
	fO = p
	fP = e
	fQ = d
	fR = c
	fS = f
	fT = dO
	fU = fF
	fV = jJ
	fW = h
	fX = k
	fY = aN
	fZ = fG
	f0 = ba
	f1 = g
	f2 = s
	f3 = jK
	f4 = j
	f5 = t
	f6 = q
	f7 = v
	f8 = 0
	goto n
cT:
	o9 = *(*int32)(unsafe.Add(a, uint32(jC)))
	k = o9
	goto cU
cV:
	jG = 0
	fO = p
	fP = e
	fQ = d
	fR = c
	fS = f
	fT = dN
	fU = ct
	fV = jF
	fW = h
	fX = k
	fY = ab
	fZ = fB
	f0 = aM
	f1 = g
	f2 = s
	f3 = jG
	f4 = j
	f5 = t
	f6 = q
	f7 = v
	f8 = jG
	goto n
c0:
	if c != 0 {
		b8 = p
		Z = e
		ar = d
		as = c
		A = f
		b9 = jH
		at = Y
		au = w
		B = h
		av = k
		aw = aN
		ax = ad
		ay = ba
		az = g
		aA = bM
		aB = s
		aC = u
		aD = j
		aE = t
		aF = q
		aG = v
		goto c
	}
	jV = jH
	jW = Y
	jX = w
	jY = k
	jZ = aN
	j0 = ad
	j1 = ba
	j2 = bM
	j3 = u
	j4 = v
	goto ap
c1:
	bc = 0
	if c != 0 {
		b8 = bc
		Z = e
		ar = d
		as = c
		A = f
		b9 = bb
		at = Y
		au = w
		B = h
		av = k
		aw = bc
		ax = ad
		ay = bc
		az = g
		aA = bc
		aB = s
		aC = u
		aD = j
		aE = t
		aF = q
		aG = v
		goto c
	}
	he = bc
	hf = e
	hg = d
	hh = c
	hi = f
	hj = bb
	ez = Y
	hk = w
	hl = h
	eA = k
	hm = bc
	hn = ad
	ho = bc
	hp = g
	hq = bc
	hr = s
	hs = u
	ht = j
	hu = t
	hv = q
	hw = v
	goto t
cZ:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(ac)
	bN = 0
	if ac&255 != 46 {
		goto c2
	}
	bO = Y + 1
	aO = 0
	aP = bO
	jL = w
	jM = aN
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = aP + k
	jN = jL + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(jN+d))))
	cu = pa
	aQ = jN
	jO = jM
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(cu)
	bQ = cu & 255
	if bQ == 0 {
		goto c5
	}
	cv = base.I32_extend8_s(cu)
	if c != 0 {
		dP = jO
		goto H
	}
	fI = 0
	if bQ == 32 {
		bk = aO
		bl = e
		bm = d
		bn = c
		bo = f
		bp = cv
		bq = aP
		br = aQ
		bs = h
		bt = k
		bu = fI
		bv = bQ
		bw = bN
		bx = g
		by = bO
		aV = bP
		bz = u
		bA = j
		bB = t
		bC = q
		bD = v
		goto d
	}
	if uint32(cv-14) <= 4294967290 {
		dP = fI
		goto H
	}
	bk = aO
	bl = e
	bm = d
	bn = c
	bo = f
	bp = cv
	bq = aP
	br = aQ
	bs = h
	bt = k
	bu = fI
	bv = bQ
	bw = bN
	bx = g
	by = bO
	aV = bP
	bz = u
	bA = j
	bB = t
	bC = q
	bD = v
	goto d
cW:
	fD = 0
	if ac&255 == 32 {
		gS = p
		gT = e
		gU = d
		gV = c
		gW = f
		gX = ac
		gY = Y
		gZ = w
		g0 = h
		g1 = k
		g2 = fD
		g3 = ad
		g4 = ba
		g5 = g
		g6 = bM
		g7 = s
		g8 = u
		g9 = j
		ha = t
		hb = q
		hc = v
		goto s
	}
	if 4294967290 < uint32(ba-14) {
		gS = p
		gT = e
		gU = d
		gV = c
		gW = f
		gX = ac
		gY = Y
		gZ = w
		g0 = h
		g1 = k
		g2 = fD
		g3 = ad
		g4 = ba
		g5 = g
		g6 = bM
		g7 = s
		g8 = u
		g9 = j
		ha = t
		hb = q
		hc = v
		goto s
	}
	aN = fD
	goto cX
cY:
	jH = base.B2i32(u == 0)
	if u == 0 {
		goto c0
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(w+bM))))
	if bb == 0 {
		ka = p
		kb = e
		kc = d
		kd = c
		ke = f
		kf = bb
		kg = Y
		kh = w
		ki = h
		kj = k
		kk = aN
		fN = ad
		kl = ba
		km = g
		kn = bM
		ko = s
		kp = u
		kq = j
		kr = t
		ks = q
		kt = v
		goto aw
	}
	if bb == 32 {
		goto I
	}
	jI = base.I32_extend8_s(bb)
	if 4294967290 < uint32(jI-14) {
		goto I
	}
	if uint32(jI-58) < 4294967286 {
		goto c1
	}
I:
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bb)
	ac = bb
	w = w + 1
	fC = aN
	goto G
c2:
	fH = 0
	ae = fH
	af = e
	x = d
	z = c
	ag = f
	gu = ac
	bS = Y
	bT = w
	ah = h
	y = k
	gv = aN
	ai = fH
	d4 = bN
	aj = g
	ak = fH
	gw = s
	al = u
	am = j
	an = t
	ao = q
	ap = v
	goto o
c6:
	pb = base.B2i32(4294967286 <= uint32(cv-58))
	if 4294967286 <= uint32(cv-58) {
		goto c7
	}
	ae = aO
	af = e
	x = d
	z = c
	ag = f
	gu = pb
	bS = aP
	bT = aQ
	ah = h
	y = k
	gv = dP
	ai = 1
	d4 = bN
	aj = g
	ak = bO
	gw = bP
	al = u
	am = j
	an = t
	ao = q
	ap = v
	goto o
c8:
	dQ = 0
	jT = base.B2i32(c == dQ)
	if c == dQ {
		bk = aO
		bl = e
		bm = jT
		bn = c
		bo = f
		bp = fK
		bq = aP
		br = fL
		bs = h
		bt = k
		bu = dQ
		bv = bQ
		bw = bN
		bx = g
		by = bO
		aV = bP
		bz = u
		bA = j
		bB = t
		bC = q
		bD = v
		goto d
	}
	b8 = aO
	Z = e
	ar = jT
	as = c
	A = f
	b9 = fK
	at = aP
	au = fL
	B = h
	av = k
	aw = dQ
	ax = bQ
	ay = bN
	az = g
	aA = bO
	aB = bP
	aC = u
	aD = j
	aE = t
	aF = q
	aG = v
	goto c
c5:
	f9 = aO
	ga = e
	gb = d
	gc = c
	gd = f
	ge = cu
	gf = aP
	gg = aQ
	gh = h
	gi = k
	gj = 0
	gk = 1
	gl = bN
	gm = g
	gn = bO
	kA = bP
	gp = u
	gq = j
	gr = t
	gs = q
	gt = v
	goto aB
H:
	if bQ != 95 {
		goto c6
	}
	jP = 0
	jQ = base.B2i32(aO == jP)
	if jQ == jP {
		goto c9
	}
	fK = jQ
	fL = aQ
da:
	goto c8
c9:
	jR = 1
	jS = aQ + jR
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(d+aQ+jR))))
	if 4294967285 < uint32(fJ-58) {
		cu = fJ
		aQ = jS
		jO = dP
		goto c4
	}
	fK = fJ
	fL = jS
	goto da
c7:
	jU = 1
	aO = aO + jU
	aP = aP + jU
	jL = aQ
	jM = dP
	goto c3
ar:
	j5 = 1
	if uint32(p) <= uint32(j5) {
		goto db
	}
	j6 = p
dc:
	cw = j6<<2 + 20
	goto as
db:
	j6 = j5
	goto dc
at:
	j7 = 1
	m.StepsLeft = b - 1
	pe = Fn2663(m, j7, cw)
	a = m.M
	b = m.StepsLeft
	pf = m.G1
	if pf == j7 {
		C = p
		D = cw
		E = dR
		F = c
		G = f
		H = fM
		I = dS
		J = dT
		K = h
		L = dU
		N = dV
		O = dW
		P = dX
		Q = dY
		R = s
		S = dZ
		T = j
		U = d0
		V = d1
		W = d2
		X = 4
		goto a
	}
	bR = pe
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(bR)+20)) = 0
	j8 = base.I32_div_u_s(p+8, int32(9))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = j8
	j9 = 1
	*(*uint16)(unsafe.Add(a, uint32(bR)+16)) = uint16(j9)
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = j9
	hA = j8
	cV = cw
	cW = dR
	cX = c
	cY = f
	aK = bR
	cZ = dS
	c0 = dT
	c1 = h
	c2 = dU
	c3 = dV
	c4 = dW
	c5 = dX
	c6 = g
	c7 = dY
	c8 = s
	c9 = dZ
	aL = j
	da = d0
	db = d1
	dc = d2
	goto u
ax:
	kv = kn
	goto ay
az:
	d3 = 0
	kw = d3
	kx = d3
	ky = d3
	kz = d3
	goto aA
aC:
	d5 = f9
	d6 = ga
	d7 = gb
	d8 = gc
	d9 = gd
	gB = ge
	cB = gf
	ea = gg
	eb = gh
	ec = gi
	ed = gj
	ee = gk
	ef = gl
	eg = gm
	eh = gn
	ei = 0
	ej = gp
	ek = gq
	el = gr
	em = gs
	en = gt
	goto p
aD:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(x+bT))))
	*(*uint8)(unsafe.Add(a, uint32(y+bS))) = uint8(kB)
	kC = 0
	kD = kB - 68
	switch kD {
	case 0, 1, 32, 33:
	default:
		cC = ae
		cD = af
		eo = x
		bU = z
		cE = ag
		cF = bS
		gC = kD
		ep = bT
		cG = ah
		cH = y
		cI = kC
		cJ = ai
		cK = d4
		cL = aj
		cM = ak
		cN = kC
		cO = al
		cP = am
		cQ = an
		cR = ao
		cS = ap
		goto q
	}
	kE = 1
	bd = bS + kE
	kF = bT + kE
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF+x))))
	*(*uint8)(unsafe.Add(a, uint32(y+bd))) = uint8(kG)
	switch kG - 43 {
	case 0, 2:
		goto dd
	default:
		kI = kF
		kJ = bd
	}
de:
	gx = kI
	aq = kJ
	aR = 0
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = aq + y
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(x+gx))))
	cy = gx
	cz = pl
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cz)
	be = cz & 255
	if be == 0 {
		goto dh
	}
	cA = base.I32_extend8_s(cz)
	if z == 0 {
		goto di
	}
dj:
	if be != 95 {
		goto dk
	}
	if aR != 0 {
		goto dl
	}
	gz = cA
dm:
	if z != 0 {
		b8 = ae
		Z = af
		ar = x
		as = z
		A = ag
		b9 = gz
		at = aq
		au = be
		B = ah
		av = y
		aw = aR
		ax = ai
		ay = bd
		az = aj
		aA = ak
		aB = cx
		aC = al
		aD = am
		aE = an
		aF = ao
		aG = ap
		goto c
	}
	bk = ae
	bl = af
	bm = x
	bn = z
	bo = ag
	bp = gz
	bq = aq
	br = be
	bs = ah
	bt = y
	bu = aR
	bv = ai
	bw = bd
	bx = aj
	by = ak
	aV = cx
	bz = al
	bA = am
	bB = an
	bC = ao
	bD = ap
	goto d
dd:
	kH = 2
	kI = bT + kH
	kJ = bS + kH
	goto de
dk:
	if uint32(cA-58) < 4294967286 {
		goto dn
	}
	gA = 1
	gx = cy + gA
	aq = aq + gA
	aR = aR + gA
	goto df
dh:
	d5 = ae
	d6 = af
	d7 = x
	d8 = z
	d9 = ag
	gB = cz
	cB = aq
	ea = be
	eb = ah
	ec = y
	ed = aR
	ee = ai
	ef = bd
	eg = aj
	eh = ak
	ei = 1
	ej = al
	ek = am
	el = an
	em = ao
	en = ap
	goto p
di:
	if be == 32 {
		bk = ae
		bl = af
		bm = x
		bn = z
		bo = ag
		bp = cA
		bq = aq
		br = be
		bs = ah
		bt = y
		bu = aR
		bv = ai
		bw = bd
		bx = aj
		by = ak
		aV = cx
		bz = al
		bA = am
		bB = an
		bC = ao
		bD = ap
		goto d
	}
	if 4294967290 < uint32(cA-14) {
		bk = ae
		bl = af
		bm = x
		bn = z
		bo = ag
		bp = cA
		bq = aq
		br = be
		bs = ah
		bt = y
		bu = aR
		bv = ai
		bw = bd
		bx = aj
		by = ak
		aV = cx
		bz = al
		bA = am
		bB = an
		bC = ao
		bD = ap
		goto d
	}
	goto dj
dl:
	gy = int32(*(*int8)(unsafe.Add(a, uint32(cy+(x+1)))))
	if 4294967285 < uint32(gy-58) {
		cy = cy + 1
		cz = gy
		goto dg
	}
	gz = gy
	goto dm
dn:
	cC = ae
	cD = af
	eo = x
	bU = z
	cE = ag
	cF = aq
	gC = aq
	ep = cy
	cG = ah
	cH = y
	cI = aR
	cJ = ai
	cK = bd
	cL = aj
	cM = ak
	cN = 1
	cO = al
	cP = am
	cQ = an
	cR = ao
	cS = ap
	goto q
aE:
	aS = d5
	bW = d6
	gF = d7
	aT = d8
	bX = d9
	bf = cB
	bY = cB
	bZ = ea
	b0 = eb
	bg = ec
	bh = ed
	bi = ee
	b1 = ef
	b2 = eg
	b3 = eh
	aU = ei
	bj = ej
	b4 = ek
	b5 = el
	b6 = em
	b7 = en
	goto r
aF:
	eq = eo + ep
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kK = eq + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if bV == 32 {
		eq = kK
		goto J
	}
	gD = base.B2i32(4294967290 < uint32(base.I32_extend8_s(bV)-14))
	if 4294967290 < uint32(base.I32_extend8_s(bV)-14) {
		eq = kK
		goto J
	}
	gE = base.B2i32(bU == 0)
	if bU == 0 {
		aS = cC
		bW = cD
		gF = gE
		aT = bU
		bX = cE
		bf = cF
		bY = gD
		bZ = bV
		b0 = cG
		bg = cH
		bh = cI
		bi = cJ
		b1 = cK
		b2 = cL
		b3 = cM
		aU = cN
		bj = cO
		b4 = cP
		b5 = cQ
		b6 = cR
		b7 = cS
		goto r
	}
	if bV != 0 {
		b8 = cC
		Z = cD
		ar = gE
		as = bU
		A = cE
		b9 = cF
		at = gD
		au = bV
		B = cG
		av = cH
		aw = cI
		ax = cJ
		ay = cK
		az = cL
		aA = cM
		aB = cN
		aC = cO
		aD = cP
		aE = cQ
		aF = cR
		aG = cS
		goto c
	}
	kL = gE
	kM = gD
	kN = bV
	goto aG
aH:
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(bf+bg))) = uint8(gG)
	pp = base.B2i32(aT == gG)
	if aT == gG {
		ca = aS
		eB = bW
		eC = pp
		bE = aT
		bF = bX
		cU = bf
		bG = bY
		bH = bZ
		r = b0
		aa = bg
		aW = bh
		bI = bi
		aX = b1
		bJ = b2
		aY = b3
		bK = aU
		aH = bj
		bL = b4
		aI = b5
		aZ = b6
		a0 = b7
		goto g
	}
	gH = 0
	if base.B2i32(bi == gH)&base.B2i32(bj != gH) == gH {
		goto do
	}
dp:
	gI = base.B2i32(aU == 0)
	if aU == 0 {
		ca = aS
		eB = bW
		eC = gI
		bE = aT
		bF = bX
		cU = bf
		bG = bY
		bH = bZ
		r = b0
		aa = bg
		aW = bh
		bI = bi
		aX = b1
		bJ = b2
		aY = b3
		bK = aU
		aH = bj
		bL = b4
		aI = b5
		aZ = b6
		a0 = b7
		goto g
	}
	if bh != 0 {
		ca = aS
		eB = bW
		eC = gI
		bE = aT
		bF = bX
		cU = bf
		bG = bY
		bH = bZ
		r = b0
		aa = bg
		aW = bh
		bI = bi
		aX = b1
		bJ = b2
		aY = b3
		bK = aU
		aH = bj
		bL = b4
		aI = b5
		aZ = b6
		a0 = b7
		goto g
	}
	kO = gI
	goto aI
do:
	pq = base.B2i32(aS == 0)
	if aS == 0 {
		b8 = aS
		Z = bW
		ar = pq
		as = aT
		A = bX
		b9 = bf
		at = bY
		au = bZ
		B = b0
		av = bg
		aw = bh
		ax = bi
		ay = b1
		az = b2
		aA = b3
		aB = aU
		aC = bj
		aD = b4
		aE = b5
		aF = b6
		aG = b7
		goto c
	}
	goto dp
aJ:
	er = 0
	kP = base.B2i32(A == er)
	if A == er {
		hC = kP
		hD = Z
		hE = ar
		hF = as
		hG = A
		eF = er
		hH = at
		hI = au
		eG = B
		hJ = av
		hK = aw
		hL = ax
		hM = ay
		hN = az
		hO = aA
		hP = aB
		hQ = aC
		hR = aD
		hS = aE
		hT = aF
		hU = aG
		goto v
	}
	gJ = kP
	es = er
	goto aK
aL:
	et = 0
	pt = m.G1
	if pt == 2 {
		goto dq
	}
	ev = Z
	gK = et
	gL = et
	gM = et
dr:
	pC = m.G1
	if pC == 2 {
		goto ds
	}
	gN = et
dt:
	pJ = m.G1
	if pJ == 0 {
		goto du
	}
	ew = ev
dv:
	pL = m.G1
	kQ = 0
	if base.B2i32(pL == kQ)|base.B2i32(gN == kQ) != 0 {
		goto dw
	}
dx:
	pN = m.G1
	if pN == 0 {
		goto dy
	}
	cT = ew
dz:
	pO = m.G1
	if pO == 0 {
		goto dA
	}
	gO = gK
	gP = gL
	gQ = gM
dB:
	pS = m.G1
	if base.B2i32(pS == 0)|base.B2i32(gN == 1) != 0 {
		goto dC
	}
	kT = cT
dD:
	pV = m.G1
	if pV == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	p5 = m.G1
	if p5 == 1 {
		C = gJ
		D = Z
		E = ar
		F = as
		G = A
		H = es
		I = at
		J = au
		K = B
		L = av
		N = aw
		O = ax
		P = ay
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = 5
		goto a
	}
	gR = kZ
	goto aM
dq:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 16
	px = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(px)))
	py = *(*int32)(unsafe.Add(a, uint32(eu)))
	pz = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ev = py
	gK = pB
	gL = pz
	gM = pA
	goto dr
L:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = kY
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = kU
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = kW
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = kX
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = kV
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 16
	kZ = 0
	goto K
ds:
	pD = m.G2
	pE = m.G2
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	*(*int32)(unsafe.Add(a, uint32(pD))) = pF - 4
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	gN = pI
	goto dt
du:
	if ev != 0 {
		cT = ev
		goto dz
	}
	pK = *(*int32)(unsafe.Add(a, _consts[19]))
	ew = pK
	goto dv
dw:
	kR = 0
	m.StepsLeft = b - 1
	Fn2311(m, ew, 16826484, kR)
	a = m.M
	b = m.StepsLeft
	pM = m.G1
	if pM == 1 {
		kU = ew
		kV = gK
		kW = gL
		kX = gM
		kY = kR
		goto L
	}
	goto dx
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	pP = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	pQ = Fn7293(m, cT)
	a = m.M
	b = m.StepsLeft
	pR = *(*int32)(unsafe.Add(a, _consts[10]))
	gO = pQ
	gP = pR
	gQ = pP
	goto dB
dC:
	m.StepsLeft = b - 1
	pT = Fn5236(m, gQ, cT, gO, gP)
	a = m.M
	b = m.StepsLeft
	kS = 1
	pU = m.G1
	if pU == kS {
		kU = cT
		kV = gO
		kW = gP
		kX = gQ
		kY = kS
		goto L
	}
	kT = pT
	goto dD
dE:
	kZ = kT
	goto K
aN:
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	p7 = *(*int32)(unsafe.Add(a, _consts[19]))
	ey = p7
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2311(m, ey, 16932573, B)
	a = m.M
	b = m.StepsLeft
	p9 = m.G1
	if p9 == 1 {
		C = ey
		D = Z
		E = ar
		F = as
		G = A
		H = es
		I = at
		J = au
		K = B
		L = av
		N = aw
		O = ax
		P = ay
		Q = aA
		R = aB
		S = aC
		T = aD
		U = aE
		V = aF
		W = aG
		X = 6
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	qc = 0
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(qc)
	he = bk
	hf = bl
	hg = bm
	hh = bn
	hi = bo
	hj = bp
	ez = bq
	hk = br
	hl = bs
	eA = bt
	hm = bu
	hn = bv
	ho = bw
	hp = bx
	hq = by
	hr = aV
	hs = bz
	ht = bA
	hu = bB
	hv = bC
	hw = bD
	goto t
aT:
	hd = 0
	k0 = hd
	k1 = hd
	k2 = hd
	goto aU
aV:
	k3 = ez + eA
	qf = 0
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(qf)
	k4 = k3
	goto aW
aX:
	qh = base.I32_div_u_s(ca+aH+8, int32(9))
	k5 = qh + 1
	if uint32(k5) < uint32(aI) {
		goto dF
	}
	hx = k5
dG:
	eD = hx<<2 + 20
	cb = hx
	goto aY
dF:
	hx = aI
	goto dG
aZ:
	k6 = 1
	m.StepsLeft = b - 1
	qj = Fn2663(m, k6, eD)
	a = m.M
	b = m.StepsLeft
	qk = m.G1
	if qk == k6 {
		C = ca
		D = eD
		E = cb
		F = bE
		G = bF
		H = cU
		I = bG
		J = bH
		K = r
		L = aa
		N = aW
		O = bI
		P = aX
		Q = aY
		R = bK
		S = aH
		T = bL
		U = aI
		V = aZ
		W = a0
		X = 7
		goto a
	}
	aJ = qj
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cb
	if a0&253 != 0 {
		goto dH
	}
	k7 = -1
dI:
	*(*uint16)(unsafe.Add(a, uint32(aJ)+16)) = uint16(k7)
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = aW
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = aa + aX
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aa + aY
	eE = r + 16
	ck = r + 20
	goto a2
dH:
	k7 = 1
	goto dI
a3:
	m.StepsLeft = b - 1
	qn = Fn2456(m, 363, ck, eE)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		C = eE
		D = ck
		E = cb
		F = bE
		G = bF
		H = aJ
		I = bG
		J = bH
		K = r
		L = aa
		N = aW
		O = bI
		P = aX
		Q = aY
		R = bK
		S = aH
		T = bL
		U = aI
		V = aZ
		W = a0
		X = 8
		goto a
	}
	k8 = qn
	goto a4
a5:
	hy = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if hy != 0 {
		le = hy
		lf = ck
		lg = cb
		lh = bE
		li = bF
		eH = aJ
		lj = bG
		lk = bH
		hV = r
		ll = aa
		lm = aW
		ln = bI
		lo = aX
		lp = bJ
		lq = aY
		lr = bK
		ls = aH
		lt = bL
		lu = aI
		lv = aZ
		lw = a0
		goto be
	}
	hz = hy
	goto a6
a7:
	m.StepsLeft = b - 1
	qr = Fn5218(m, aZ, 0)
	a = m.M
	b = m.StepsLeft
	qs = m.G1
	if qs == 1 {
		C = hz
		D = ck
		E = cb
		F = bE
		G = bF
		H = aJ
		I = bG
		J = bH
		K = r
		L = aa
		N = aW
		O = bI
		P = aX
		Q = aY
		R = bK
		S = aH
		T = bL
		U = aI
		V = aZ
		W = a0
		X = 9
		goto a
	}
	k9 = qr
	goto a8
a9:
	qu = *(*int32)(unsafe.Add(a, uint32(aK)))
	la = base.B2i32(aL != qu)
	if la == 0 {
		goto dJ
	}
	ld = la
dK:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = aK
	hB = ld
	goto ba
dJ:
	lb = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	lc = base.B2i32(aK == lb)
	if aK == lb {
		hC = lc
		hD = cV
		hE = cW
		hF = cX
		hG = cY
		eF = aK
		hH = cZ
		hI = c0
		eG = c1
		hJ = c2
		hK = c3
		hL = c4
		hM = c5
		hN = c6
		hO = c7
		hP = c8
		hQ = c9
		hR = aL
		hS = da
		hT = db
		hU = dc
		goto v
	}
	ld = lc
	goto dK
bb:
	m.StepsLeft = b - 1
	Fn6011(m, aL)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		C = hB
		D = cV
		E = cW
		F = cX
		G = cY
		H = aK
		I = cZ
		J = c0
		K = c1
		L = c2
		N = c3
		O = c4
		P = c5
		Q = c7
		R = c8
		S = c9
		T = aL
		U = da
		V = db
		W = dc
		X = 10
		goto a
	}
	goto bc
bd:
	m.G0 = eG + 48
	m.StepsLeft = b
	return eF
bf:
	if eH != 0 {
		goto dL
	}
dM:
	qz = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	hW = qz
	goto bg
dL:
	m.StepsLeft = b - 1
	Fn2673(m, eH)
	a = m.M
	b = m.StepsLeft
	goto dM
bh:
	hX = 0
	qB = m.G1
	if qB == 2 {
		goto dN
	}
	dd = hW
	ly = hX
dO:
	qI = m.G1
	if qI == 2 {
		goto dP
	}
	hY = hX
dQ:
	qP = m.G1
	if qP == 0 {
		goto dR
	}
	de = ly
	lA = hX
dS:
	qR = m.G1
	if qR == 0 {
		goto dT
	}
dU:
	qS = m.G1
	lB = 0
	if base.B2i32(qS == lB)|base.B2i32(hY == lB) != 0 {
		goto dV
	}
dW:
	qU = m.G1
	if qU == 0 {
		goto dX
	}
dY:
	qV = m.G1
	if qV == 0 {
		goto dZ
	}
	hZ = de
d0:
	qX = m.G1
	if base.B2i32(qX == 0)|base.B2i32(hY == 1) != 0 {
		goto d1
	}
d2:
	qZ = m.G1
	if qZ == 0 {
		goto d3
	}
d4:
	q9 = m.G1
	if q9 == 1 {
		C = hW
		D = lf
		E = lg
		F = lh
		G = li
		H = eH
		I = lj
		J = lk
		K = hV
		L = ll
		N = lm
		O = ln
		P = lo
		Q = lq
		R = lr
		S = ls
		T = lt
		U = lu
		V = lv
		W = lw
		X = 11
		goto a
	}
	goto bi
dN:
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE - 8
	qF = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, uint32(lx)))
	qH = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	dd = qG
	ly = qH
	goto dO
M:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = lE
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = dd
	*(*int32)(unsafe.Add(a, uint32(lF)+4)) = lD
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 8
	goto d4
dP:
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL - 4
	qM = m.G2
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	hY = qO
	goto dQ
dR:
	qQ = m.G0
	lz = qQ - 16
	m.G0 = lz
	de = lz
	lA = base.B2i32(4294967287 < uint32(dd-9))
	goto dS
dT:
	if lA != 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn2330(m, 16873332, de)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
		lD = de
		lE = 0
		goto M
	}
	goto dW
dX:
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	qW = *(*int32)(unsafe.Add(a, _consts[20]))
	hZ = qW
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn2450(m, hZ, dd)
	a = m.M
	b = m.StepsLeft
	lC = 1
	qY = m.G1
	if qY == lC {
		lD = hZ
		lE = lC
		goto M
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn985(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bj, bk, bl, bm, bn, ap, bo, bp, aq, s, bq, br, bs, bt, bu int32
	var bv, bw, d, bx, by, bz, bA, bB, t, bC, ar, bD, bE, c, bF, as int32
	var bG, bH, bI, bJ, bK, L, bL, bM, bN, u, N, at, bO, bP, bQ, bR int32
	var bS, bT, bU, au, bV, bW, O, bX, av, aw, bY, bZ, ax, b0, b1, b2 int32
	var b3, b4, b5, b6, P, b7, b8, b9, ay, az, ca, v, cb, cc, cd, ce int32
	var n, cf, cg, ch, aA, ci, cj, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, ct, cu, cv, Q, cw, aB, cx, aC, cy, aD, cz, cA, cB, cC, R int32
	var cD, aE, cE, cF, aF, aG, cG, cH, cI, cJ, cK, aH, cL, cM, cN, cO int32
	var cP, cQ, cR, S, cS, cT, cU, cV, cW, T, cX, cY, cZ, o, aI, aJ int32
	var c0, c1, c2, c3, c4, c5, c6, U, c7, c8, c9, w, V, da, aK, db int32
	var dc, k, dd, de, df, aL, dg, dh, aM, aN, W, aO, di, aP, aQ, aR int32
	var aS, dj, dk, dl, dm, dn, do, X, dp, dq, dr, aT, ds, h, dt, du int32
	var dv, dw, dx, dy, dz, dA, x, dB, dC, dD, dE, y, p, Y, Z, dF int32
	var dG, dH, dI, dJ, dK, dL, z, dM, aU, dN, dO, A, dP, dQ, aV, dR int32
	var aa, dS, aW, dT, ab, ac, ad, dU, dV, dW, dX, dY, dZ, B, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, C, ea, eb, ec, ed, D, q, ae int32
	var af, ee, ef, eg, eh, ei, ej, ek, E, el, aX, em, en, F, eo, ep int32
	var aY, eq, ag, er, aZ, es, ah, ai, aj, et, eu, ev, ew, ex, ey, G int32
	var ez, eA, eB, eC, eD, eE, eF, a0, eG, eH, eI, eJ, eK, eL, a1, eM int32
	var eN, eO, eP, a2, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var a3, fi, fj, fk, fl, fm, fn, fo, fp, a4, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, a5, fG, fH, a6, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, a7, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, a8, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, H, gl, gm, gn, j, gp, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, I, gF, gG, gH int32
	var i, gI, a9, gJ, gK, gL, gM, gN, gO, gP, gQ, ba, gR, gS, gT, gU int32
	var gV, gW, ak, gX, gY, gZ, g0, g1, al, g2, g3, g4, r, bb, bc, g5 int32
	var g6, g7, g8, g9, ha, hb, bd, hc, hd, he, am, an, hf, be, hg, hh int32
	var bf, hi, hj, hk, hl, hm, hn, ho, ao, hp, hq, hr, bg, hs, J, ht int32
	var hu, hv, bh, hw, e, f, g, hx, hy, hz, hA, hB, hC, bi, hD, hE int32
	var hF int32
	K = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	aq = K
	s = K
n:
	bq = m.G1
	if bq == 2 {
		goto o
	}
	d = K
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	t = aq
r:
	bC = m.G1
	ar = 0
	if base.B2i32(bC == ar)|base.B2i32(d == ar) != 0 {
		goto s
	}
	c = t
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(d == 1) != 0 {
		goto u
	}
	v = s
v:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	n = v
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
D:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 5) != 0 {
		goto E
	}
	h = n
F:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
H:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 7) != 0 {
		goto I
	}
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 8) != 0 {
		goto K
	}
L:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(d == 9) != 0 {
		goto M
	}
N:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 10) != 0 {
		goto O
	}
P:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(d == 11) != 0 {
		goto Q
	}
R:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 12) != 0 {
		goto S
	}
T:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 13) != 0 {
		goto U
	}
V:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 14) != 0 {
		goto W
	}
X:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 15) != 0 {
		goto Y
	}
Z:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 16) != 0 {
		goto aa
	}
ab:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 17) != 0 {
		goto ac
	}
ad:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(d == 18) != 0 {
		goto ae
	}
af:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 19) != 0 {
		goto ag
	}
ah:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 20) != 0 {
		goto ai
	}
aj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(d == 21) != 0 {
		goto ak
	}
al:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 22) != 0 {
		goto am
	}
an:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(d == 23) != 0 {
		goto ao
	}
ap:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 24) != 0 {
		goto aq
	}
ar:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 25) != 0 {
		goto as
	}
at:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 26) != 0 {
		goto au
	}
av:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 27) != 0 {
		goto aw
	}
ax:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 28) != 0 {
		goto ay
	}
az:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 29) != 0 {
		goto aA
	}
aB:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(d == 30) != 0 {
		goto aC
	}
aD:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 31) != 0 {
		goto aE
	}
aF:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 32) != 0 {
		goto aG
	}
aH:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 33) != 0 {
		goto aI
	}
aJ:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 34) != 0 {
		goto aK
	}
aL:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 35) != 0 {
		goto aM
	}
aN:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(d == 36) != 0 {
		goto aO
	}
aP:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 37) != 0 {
		goto aQ
	}
aR:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 38) != 0 {
		goto aS
	}
aT:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(d == 39) != 0 {
		goto aU
	}
aV:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 40) != 0 {
		goto aW
	}
aX:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 41) != 0 {
		goto aY
	}
aZ:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(d == 42) != 0 {
		goto a0
	}
a1:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 43) != 0 {
		goto a2
	}
a3:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(d == 44) != 0 {
		goto a4
	}
a5:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 45) != 0 {
		goto a6
	}
a7:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 46) != 0 {
		goto a8
	}
a9:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 47) != 0 {
		goto ba
	}
bb:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 48) != 0 {
		goto bc
	}
bd:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 49) != 0 {
		goto be
	}
bf:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 50) != 0 {
		goto bg
	}
bh:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(d == 51) != 0 {
		goto bi
	}
bj:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(d == 52) != 0 {
		goto bk
	}
bl:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 53) != 0 {
		goto bm
	}
bn:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 54) != 0 {
		goto bo
	}
bp:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(d == 55) != 0 {
		goto bq
	}
br:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(d == 56) != 0 {
		goto bs
	}
bt:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 57) != 0 {
		goto bu
	}
bv:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 58) != 0 {
		goto bw
	}
bx:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(d == 59) != 0 {
		goto by
	}
bz:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 60) != 0 {
		goto bA
	}
bB:
	gj = m.G1
	if gj == 0 {
		goto bC
	}
	H = h
bD:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 61) != 0 {
		goto bE
	}
	j = H
bF:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 62) != 0 {
		goto bG
	}
bH:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 63) != 0 {
		goto bI
	}
bJ:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 64) != 0 {
		goto bK
	}
bL:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(d == 65) != 0 {
		goto bM
	}
bN:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(d == 66) != 0 {
		goto bO
	}
bP:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(d == 67) != 0 {
		goto bQ
	}
bR:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 68) != 0 {
		goto bS
	}
bT:
	gD = m.G1
	if gD == 0 {
		goto bU
	}
	I = j
bV:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 69) != 0 {
		goto bW
	}
	i = I
bX:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 70) != 0 {
		goto bY
	}
bZ:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 71) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(d == 72) != 0 {
		goto b2
	}
b3:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 73) != 0 {
		goto b4
	}
b5:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 74) != 0 {
		goto b6
	}
b7:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 75) != 0 {
		goto b8
	}
b9:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(d == 76) != 0 {
		goto ca
	}
cb:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 77) != 0 {
		goto cc
	}
	J = c
cd:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 78) != 0 {
		goto ce
	}
	bh = J
cf:
	hw = m.G1
	if hw == 0 {
		goto cg
	}
ch:
	m.StepsLeft = b
	return
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bo
	s = bp
	goto n
a:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = g
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = f
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	m.StepsLeft = b
	return
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	d = bw
	goto p
q:
	by = 1
	bz = *(*int32)(unsafe.Add(a, _consts[20]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	*(*uint8)(unsafe.Add(a, uint32(bA+152))) = uint8(by)
	bB = *(*int32)(unsafe.Add(a, _consts[21]))
	t = bB
	goto r
s:
	m.StepsLeft = b - 1
	bD = Fn1681(m, 16887207, t)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		e = t
		f = s
		g = 0
		goto a
	}
	c = bD
	goto t
u:
	as = 0
	bG = m.G1
	if bG == 2 {
		goto ci
	}
	u = 16908491
	N = 5
	at = as
cj:
	bO = m.G1
	if bO == 2 {
		goto ck
	}
	au = as
cl:
	bV = m.G1
	if bV == 0 {
		goto cm
	}
	O = at
cn:
	bX = m.G1
	av = 0
	if base.B2i32(bX == av)|base.B2i32(au == av) != 0 {
		goto co
	}
	ax = u
cp:
	b0 = m.G1
	if b0 == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	ca = m.G1
	if ca == az {
		e = c
		f = s
		g = az
		goto a
	}
	v = ay
	goto v
ci:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	u = bL
	N = bM
	at = bN
	goto cj
cr:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aw
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	ay = 0
	goto e
ck:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto cl
cm:
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	O = bW
	goto cn
co:
	aw = 0
	m.StepsLeft = b - 1
	bY = Fn5245(m, O, u, N, aw)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto cr
	}
	ax = bY
	goto cp
cq:
	ay = ax
	goto e
w:
	m.StepsLeft = b - 1
	Fn6109(m, c, 16888317, v)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		e = c
		f = v
		g = 2
		goto a
	}
	goto x
y:
	ce = *(*int32)(unsafe.Add(a, _consts[22]))
	n = ce
	goto z
A:
	m.StepsLeft = b - 1
	Fn1691(m, c, n)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		e = c
		f = n
		g = 3
		goto a
	}
	goto B
C:
	aA = 0
	ci = m.G1
	if ci == 2 {
		goto cs
	}
	l = c
ct:
	cp = m.G1
	if cp == 2 {
		goto cu
	}
	Q = aA
cv:
	cw = m.G1
	if cw != 0 {
		goto cw
	}
	aB = base.B2i32(l == 0)
cx:
	cx = m.G1
	if cx == 0 {
		goto cy
	}
cz:
	cy = m.G1
	aD = 0
	if base.B2i32(cy == aD)|base.B2i32(Q == aD) != 0 {
		goto cA
	}
cB:
	cA = m.G1
	if cA == 0 {
		goto cC
	}
cD:
	cB = m.G1
	if cB == 0 {
		goto cE
	}
	R = l
cF:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(Q == 1) != 0 {
		goto cG
	}
cH:
	cF = m.G1
	if cF == 0 {
		goto cI
	}
f:
	cQ = m.G1
	if cQ == 1 {
		e = c
		f = n
		g = 4
		goto a
	}
	goto D
cs:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	l = co
	goto ct
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aG
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + aH
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aF
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aH
	goto f
cu:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	Q = cv
	goto cv
cw:
	aB = aA
	goto cx
cy:
	if aB != 0 {
		goto b
	}
	if l&3 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if aC&31 != 2 {
		goto b
	}
	if aC&8192 != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l - -64))) = 639
	goto f
b:
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn2314(m, l, 2)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aF = l
		aG = 0
		goto g
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cC
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn2311(m, R, 16796915, 0)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cE = m.G1
	if cE == aE {
		aF = R
		aG = aE
		goto g
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	S = 0
	cS = m.G1
	if cS == 2 {
		goto cJ
	}
	o = 2147483647
	aI = S
	aJ = S
cK:
	c0 = m.G1
	if c0 == 2 {
		goto cL
	}
	U = S
cM:
	c7 = m.G1
	if c7 == 0 {
		goto cN
	}
	w = aI
	V = aJ
cO:
	da = m.G1
	aK = 0
	if base.B2i32(da == aK)|base.B2i32(U == aK) != 0 {
		goto cP
	}
	k = w
cQ:
	dd = m.G1
	if dd == 0 {
		goto cR
	}
cS:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(U == 1) != 0 {
		goto cT
	}
cU:
	dh = m.G1
	if dh == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ds = m.G1
	if ds == 1 {
		e = c
		f = n
		g = 5
		goto a
	}
	h = aT
	goto F
cJ:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	cY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = cX
	aI = cZ
	aJ = cY
	goto cK
i:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aS
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	aT = 0
	goto h
cL:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	U = c6
	goto cM
cN:
	c8 = *(*int32)(unsafe.Add(a, _consts[23]))
	c9 = *(*int32)(unsafe.Add(a, _consts[20]))
	w = c9
	V = c8
	goto cO
cP:
	m.StepsLeft = b - 1
	db = Fn2662(m, w, V, 10, 20)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aR = w
		aS = 0
		goto i
	}
	k = db
	goto cQ
cR:
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = de&-253953 | 57344
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn6011(m, k)
	a = m.M
	b = m.StepsLeft
	aL = 1
	dg = m.G1
	if dg == aL {
		aR = k
		aS = aL
		goto i
	}
	goto cU
cV:
	aM = o >> 31
	aN = aM ^ o - aM
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W&16384 != 0 {
		goto cW
	}
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aN
	aP = W
	aQ = 1
cX:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aQ
	if o < 0 {
		goto cY
	}
cZ:
	aT = k
	goto h
cW:
	aO = W&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	aP = aO
	aQ = aN
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(k))) = aP & -8193
	goto cZ
G:
	m.StepsLeft = b - 1
	Fn6109(m, c, 16890786, h)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		e = c
		f = h
		g = 6
		goto a
	}
	goto H
I:
	dw = m.G1
	if dw == 2 {
		goto c0
	}
	y = c
	p = 16782140
	Y = 640
	Z = -1
c1:
	dF = m.G1
	if dF == 2 {
		goto c2
	}
	z = 0
c3:
	dM = m.G1
	aU = 0
	if base.B2i32(dM == aU)|base.B2i32(z == aU) != 0 {
		goto c4
	}
	A = y
c5:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(z == 1) != 0 {
		goto c6
	}
	aa = p
c7:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(z == 2) != 0 {
		goto c8
	}
j:
	d3 = m.G1
	if d3 == 1 {
		e = c
		f = h
		g = 7
		goto a
	}
	goto J
c0:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = dB
	p = dC
	Y = dD
	Z = dE
	goto c1
c:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ad
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	goto j
c2:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	z = dL
	goto c3
c4:
	m.StepsLeft = b - 1
	dN = Fn1717(m, y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		ab = y
		ac = p
		ad = 0
		goto c
	}
	A = dN
	goto c5
c6:
	m.StepsLeft = b - 1
	dQ = Fn5583(m, p)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dR = m.G1
	if dR == aV {
		ab = A
		ac = p
		ad = aV
		goto c
	}
	aa = dQ
	goto c7
c8:
	aW = 1
	m.StepsLeft = b - 1
	Fn6218(m, A, aa, Y, Z, aW)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == aW {
		ab = A
		ac = aa
		ad = 2
		goto c
	}
	goto j
K:
	d5 = m.G1
	if d5 == 2 {
		goto c9
	}
	D = c
	q = 16827490
	ae = 641
	af = -1
da:
	ee = m.G1
	if ee == 2 {
		goto db
	}
	E = 0
dc:
	el = m.G1
	aX = 0
	if base.B2i32(el == aX)|base.B2i32(E == aX) != 0 {
		goto dd
	}
	F = D
de:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(E == 1) != 0 {
		goto df
	}
	ag = q
dg:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(E == 2) != 0 {
		goto dh
	}
k:
	eC = m.G1
	if eC == 1 {
		e = c
		f = h
		g = 8
		goto a
	}
	goto L
c9:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 16
	d9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	eb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = ea
	q = eb
	ae = ec
	af = ed
	goto da
d:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aj
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = af
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	goto k
db:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	E = ek
	goto dc
dd:
	m.StepsLeft = b - 1
	em = Fn1717(m, D)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		ah = D
		ai = q
		aj = 0
		goto d
	}
	F = em
	goto de
df:
	m.StepsLeft = b - 1
	ep = Fn5583(m, q)
	a = m.M
	b = m.StepsLeft
	aY = 1
	eq = m.G1
	if eq == aY {
		ah = F
		ai = q
		aj = aY
		goto d
	}
	ag = ep
	goto dg
dh:
	aZ = 1
	m.StepsLeft = b - 1
	Fn6218(m, F, ag, ae, af, aZ)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == aZ {
		ah = F
		ai = ag
		aj = 2
		goto d
	}
	goto k
M:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16842682, 642, -1)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		e = c
		f = h
		g = 9
		goto a
	}
	goto N
O:
	a0 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16778614, 643, a0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == a0 {
		e = c
		f = h
		g = 10
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16827436, 644, -1)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		e = c
		f = h
		g = 11
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16838801, 645, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		e = c
		f = h
		g = 12
		goto a
	}
	goto T
U:
	a1 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16904191, 646, a1)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == a1 {
		e = c
		f = h
		g = 13
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16820530, 647, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		e = c
		f = h
		g = 14
		goto a
	}
	goto X
Y:
	a2 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16903939, 648, a2)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == a2 {
		e = c
		f = h
		g = 15
		goto a
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16857543, 649, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		e = c
		f = h
		g = 16
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16848204, 650, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		e = c
		f = h
		g = 17
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16872619, 651, 0)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		e = c
		f = h
		g = 18
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16844830, 652, 0)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		e = c
		f = h
		g = 19
		goto a
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16902313, 653, 0)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		e = c
		f = h
		g = 20
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16902597, 654, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		e = c
		f = h
		g = 21
		goto a
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16901853, 655, 0)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		e = c
		f = h
		g = 22
		goto a
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16841054, 656, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		e = c
		f = h
		g = 23
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16901782, 656, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		e = c
		f = h
		g = 24
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16829348, 657, -1)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		e = c
		f = h
		g = 25
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16835865, 658, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		e = c
		f = h
		g = 26
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16874987, 659, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		e = c
		f = h
		g = 27
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16798517, 660, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		e = c
		f = h
		g = 28
		goto a
	}
	goto az
aA:
	a3 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16903898, 661, a3)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == a3 {
		e = c
		f = h
		g = 29
		goto a
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16863813, 662, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		e = c
		f = h
		g = 30
		goto a
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16832771, 663, -1)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		e = c
		f = h
		g = 31
		goto a
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16875010, 664, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = h
		g = 32
		goto a
	}
	goto aH
aI:
	a4 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16904316, 665, a4)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == a4 {
		e = c
		f = h
		g = 33
		goto a
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16829857, 660, 0)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		e = c
		f = h
		g = 34
		goto a
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16836885, 666, -1)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		e = c
		f = h
		g = 35
		goto a
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16850618, 666, -1)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		e = c
		f = h
		g = 36
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16844469, 667, 0)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		e = c
		f = h
		g = 37
		goto a
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16816992, 668, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		e = c
		f = h
		g = 38
		goto a
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16785906, 669, 0)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		e = c
		f = h
		g = 39
		goto a
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16874612, 670, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		e = c
		f = h
		g = 40
		goto a
	}
	goto aX
aY:
	a5 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16874610, 671, a5)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == a5 {
		e = c
		f = h
		g = 41
		goto a
	}
	goto aZ
a0:
	a6 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16844421, 672, a6)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == a6 {
		e = c
		f = h
		g = 42
		goto a
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16844423, 673, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		e = c
		f = h
		g = 43
		goto a
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16795659, 674, -1)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		e = c
		f = h
		g = 44
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16800921, 675, -1)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = h
		g = 45
		goto a
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16872682, 676, -1)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		e = c
		f = h
		g = 46
		goto a
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16872186, 677, -1)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		e = c
		f = h
		g = 47
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16844876, 678, -1)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = h
		g = 48
		goto a
	}
	goto bd
be:
	a7 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16874592, 679, a7)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == a7 {
		e = c
		f = h
		g = 49
		goto a
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16777459, 680, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = h
		g = 50
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16900660, 680, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		e = c
		f = h
		g = 51
		goto a
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16865624, 681, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		e = c
		f = h
		g = 52
		goto a
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16820537, 681, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = c
		f = h
		g = 53
		goto a
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16842191, 682, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		e = c
		f = h
		g = 54
		goto a
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16835509, 682, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		e = c
		f = h
		g = 55
		goto a
	}
	goto br
bs:
	a8 = 1
	m.StepsLeft = b - 1
	Fn1723(m, c, 16847334, 683, a8)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == a8 {
		e = c
		f = h
		g = 56
		goto a
	}
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16839451, 684, 0)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		e = c
		f = h
		g = 57
		goto a
	}
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16839469, 685, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		e = c
		f = h
		g = 58
		goto a
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16839366, 686, -1)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		e = c
		f = h
		g = 59
		goto a
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1723(m, c, 16828740, 687, 0)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		e = c
		f = h
		g = 60
		goto a
	}
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, _consts[24]))
	H = gk
	goto bD
bE:
	m.StepsLeft = b - 1
	gm = Fn1689(m, H, 16855705)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		e = c
		f = H
		g = 61
		goto a
	}
	j = gm
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16816972, 688, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = c
		f = j
		g = 62
		goto a
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16844431, 689, 0)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		e = c
		f = j
		g = 63
		goto a
	}
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16850555, 690, -1)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		e = c
		f = j
		g = 64
		goto a
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16872172, 691, -1)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		e = c
		f = j
		g = 65
		goto a
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16832202, 691, -1)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		e = c
		f = j
		g = 66
		goto a
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1723(m, j, 16832907, 692, -1)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		e = c
		f = j
		g = 67
		goto a
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1691(m, c, j)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		e = c
		f = j
		g = 68
		goto a
	}
	goto bT
bU:
	gE = *(*int32)(unsafe.Add(a, _consts[24]))
	I = gE
	goto bV
bW:
	m.StepsLeft = b - 1
	gG = Fn1689(m, I, 16854049)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		e = c
		f = I
		g = 69
		goto a
	}
	i = gG
	goto bX
bY:
	a9 = 1
	m.StepsLeft = b - 1
	Fn1723(m, i, 16904467, 693, a9)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == a9 {
		e = c
		f = i
		g = 70
		goto a
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1723(m, i, 16785900, 694, -1)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		e = c
		f = i
		g = 71
		goto a
	}
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1723(m, i, 16841008, 695, -1)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		e = c
		f = i
		g = 72
		goto a
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn1723(m, i, 16794516, 696, -1)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		e = c
		f = i
		g = 73
		goto a
	}
	goto b5
b6:
	ba = 1
	m.StepsLeft = b - 1
	Fn1723(m, i, 16844713, 697, ba)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == ba {
		e = c
		f = i
		g = 74
		goto a
	}
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1723(m, i, 16832889, 698, -1)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		e = c
		f = i
		g = 75
		goto a
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn1691(m, c, i)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		e = c
		f = i
		g = 76
		goto a
	}
	goto cb
cc:
	ak = 0
	gX = m.G1
	if gX == 2 {
		goto di
	}
	r = 16822116
	bb = ak
	bc = ak
dj:
	g5 = m.G1
	if g5 == 2 {
		goto dk
	}
	bd = ak
dl:
	hc = m.G1
	if hc == 0 {
		goto dm
	}
	am = bb
	an = bc
dn:
	hf = m.G1
	be = 0
	if base.B2i32(hf == be)|base.B2i32(bd == be) != 0 {
		goto do
	}
	bf = r
dp:
	hi = m.G1
	if hi == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hs = m.G1
	if hs == 1 {
		e = c
		f = i
		g = 77
		goto a
	}
	J = bg
	goto cd
di:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 12
	g1 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(al)))
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	r = g2
	bb = g4
	bc = g3
	goto dj
dr:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 12
	bg = 0
	goto l
dk:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	bd = hb
	goto dl
dm:
	m.StepsLeft = b - 1
	hd = Fn7293(m, r)
	a = m.M
	b = m.StepsLeft
	he = *(*int32)(unsafe.Add(a, _consts[25]))
	am = hd
	an = he
	goto dn
do:
	m.StepsLeft = b - 1
	hg = Fn5581(m, r, am, an)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto dr
	}
	bf = hg
	goto dp
dq:
	bg = bf
	goto l
ce:
	m.StepsLeft = b - 1
	hu = Fn5587(m, J)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		e = J
		f = i
		g = 78
		goto a
	}
	bh = hu
	goto cf
cg:
	*(*int32)(unsafe.Add(a, _consts[26])) = bh
	goto ch
}
func Fn1517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, iF, iG, iH, iI, iJ, d, iK, iL, iM, iN, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, f, aJ, X int32
	var cV, fv, aK, az, aA, fw, fx, cW, aB, bj, ae, af, ag, ah, ai, aj int32
	var ak, al, am, i6, i7, i8, i9, ja, jb, jc, an, jd, je, cX, aC, o int32
	var g, jf, fy, fz, jg, jh, aD, ji, jj, jk, jl, jm, fA, b2, W, jn int32
	var fB, fC, jo, b3, b4, jp, fD, jq, jr, js, jt, ju, b5, jv, jw, jx int32
	var jy, b6, cY, cZ, c0, jz, jA, jB, jC, jD, jE, jF, c1, jG, fE, fF int32
	var jH, jI, bk, jJ, jK, jL, fG, jM, c2, jN, fH, fI, jO, jP, jQ, jR int32
	var jS, jT, b7, jU, jV, jW, fJ, fK, jX, fL, fM, fN, as, jY, jZ, bl int32
	var j0, j1, fO, c3, j2, fP, fQ, c4, b8, c5, j3, c6, fR, c7, j4, b9 int32
	var aL, c8, bm, fS, fT, fU, fV, fW, c9, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, ca, cb, bn, bo, cc, f5, j5, j6, cd, j7, j8, j9, bp, ka, f6 int32
	var f7, f8, da, db, dc, dd, kb, f9, de, df, dg, dh, di, kc, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, kd, dj, gl, gm, gn, gp, gq int32
	var gr, ce, cf, dk, cg, ch, at, ke, kf, kg, gs, kh, gt, ki, gu, gv int32
	var aM, aN, gw, ci, gx, gy, kj, dl, dm, gz, gA, kk, cj, aO, aP, kl int32
	var km, kn, bq, ko, gB, dn, do, dp, kp, dq, dr, ds, dt, du, dv, dw int32
	var dx, kq, gC, kr, ks, kt, ku, kv, gD, kw, kx, dy, gE, ky, kz, kA int32
	var kB, kC, kD, kE, gF, kF, kG, ck, kH, dz, dA, kI, gG, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, gH, kR, kS, kT, kU, kV, gI, aQ, gJ, dB, dC int32
	var dD, aR, dE, aS, aT, aE, aF, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, kW, cl, dF, kX, gK, gL, gM, gN, dG, gO, dH, cm, gP, a4, gQ int32
	var kY, gR, dI, gS, gT, kZ, gU, cn, co, cp, k0, k1, k2, cq, br, cr int32
	var bs, k3, gV, k4, k5, k6, k7, k8, bt, k9, la, lb, lc, ld, dJ, dK int32
	var dL, dM, gW, le, lf, lg, lh, li, lj, lk, gX, ll, dN, gY, lm, gZ int32
	var g0, dO, dP, ln, g1, cs, g2, lo, lp, g3, lq, lr, ls, lt, lu, lv int32
	var lw, bu, lx, ly, lz, g4, lA, dQ, lB, ct, a5, bv, cu, g5, lC, bw int32
	var dR, g6, g7, dS, g8, g9, ha, hb, hc, dT, hd, cv, dU, dV, dW, dX int32
	var lD, lE, cw, lF, lG, lH, he, a6, dY, Q, dZ, d0, c, d1, R, d2 int32
	var i, p, k, q, l, d3, d4, d5, d6, d7, d8, d9, ea, eb, lI, hf int32
	var ec, hg, hh, n, r, S, T, U, V, hi, ed, cx, cy, cz, cA, cB int32
	var cC, cD, lJ, lK, cE, lL, lM, lN, j, lO, cF, lP, hj, hk, aG, hl int32
	var hm, hn, a7, ho, a8, hp, bx, lQ, cG, hq, lR, lS, ee, cH, ef, cI int32
	var hr, hs, lT, cJ, ht, hu, hv, hw, lU, hx, hy, eg, au, av, eh, lV int32
	var hz, lW, lX, by, lY, lZ, l3, hA, cK, l4, ei, ej, l5, l6, ek, l7 int32
	var el, hB, hC, hD, em, en, hE, hF, hG, eo, hH, hI, hJ, hK, hL, hM int32
	var ep, bz, aa, ab, Y, ac, Z, l8, cL, l9, a9, ma, hN, bA, mb, hO int32
	var cM, cN, eq, ao, ad, mc, md, me, hP, mf, ba, mg, hQ, bb, mh, mi int32
	var ap, mj, hR, bB, mk, hS, hT, hU, er, ml, hV, hW, hX, hY, mm, hZ int32
	var h0, es, aw, mn, h1, mo, mp, bC, mq, mr, ms, et, cO, cP, mt, eu int32
	var ev, mu, mv, ew, mw, ex, h2, h3, h4, h5, h6, aH, aq, ax, ar, ay int32
	var mx, my, h7, aI, bD, bc, bE, h8, h9, ia, ey, mz, bF, mA, ez, mB int32
	var mC, ib, ic, id, mD, ie, mE, mF, mG, mH, mI, bG, mJ, mK, mL, mM int32
	var mN, eA, eB, eC, eD, ig, mO, mP, mQ, mR, mS, mT, mU, ih, mV, eE int32
	var ii, mW, ij, ik, eF, eG, mX, il, cQ, im, mY, mZ, in, m0, m1, m2 int32
	var m3, m4, m5, m6, bH, m7, m8, m9, io, na, bd, nb, ip, eH, nc, nd int32
	var ne, eI, nf, iq, ir, eJ, eK, cR, eL, eM, be, eN, eO, eP, bf, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, ng, is, e3, it int32
	var iu, nh, iv, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, ni, nj, cS, nk, nl, nm, bI int32
	var bJ, bg, bK, bL, bh, bM, bN, bO, bi, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, nn, no, fq, np, nq, nr, fr, fs, cT, ns int32
	var iw, ft, ix, iy, nt, iz, iA, iB, nu, iC, iD, iE, nv, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, nw, nx, ny, nz, nA, nB, e, nC, nD, nE int32
	var cU, fu int64
	h = 0
	iF = m.G1
	if iF == 2 {
		goto o
	}
	f = l0
	aJ = l1
	X = l2
	cV = h
	fv = h
	aK = h
	az = h
	aA = h
	fw = h
	fx = h
	cW = h
	aB = h
	bj = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
p:
	i6 = m.G1
	if i6 == 2 {
		goto q
	}
	an = h
r:
	jd = m.G1
	if jd == 0 {
		goto s
	}
	aC = fv
	o = fw
	g = fx
t:
	jf = m.G1
	fy = 0
	if base.B2i32(jf == fy)|base.B2i32(an == fy) != 0 {
		goto u
	}
	aD = cW
v:
	ji = m.G1
	if ji == 0 {
		goto w
	}
	b2 = cV
	W = aD
x:
	jn = m.G1
	if jn == 0 {
		goto y
	}
	b3 = b2
	b4 = aC
z:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(an == 1) != 0 {
		goto A
	}
	fL = bj
B:
	fM = b3
	fN = b4
	as = fL
C:
	jY = m.G1
	if jY == 0 {
		goto D
	}
	c4 = fM
	b8 = fN
	c5 = aK
E:
	j3 = m.G1
	if j3 == 0 {
		goto F
	}
	f2 = c4
	f3 = b8
	f4 = c5
	ca = az
	cb = aA
G:
	bn = aJ
	bo = f2
	cc = f3
	f5 = f4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j5 = m.G1
	if j5 == 0 {
		goto I
	}
	cd = f5
J:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(an == 2) != 0 {
		goto K
	}
	bp = cd
L:
	ka = m.G1
	if ka == 0 {
		goto M
	}
	db = bn
	dc = bo
	dd = cc
N:
	kb = m.G1
	if kb == 0 {
		ge = db
		gf = dc
		gg = dd
		gh = bp
		gi = ca
		gj = cb
		gk = aB
		goto O
	}
	f9 = db
	de = dc
	df = dd
	dg = bp
	dh = ca
	di = cb
P:
	kc = m.G1
	if kc == 0 {
		goto Q
	}
	gc = f9
	gd = aB
R:
	ge = gc
	gf = de
	gg = df
	gh = dg
	gi = dh
	gj = di
	gk = gd
O:
	kd = m.G1
	if kd != 0 {
		goto S
	}
	dj = f<<2 + 4
	gl = 0
	gm = base.B2i32(dj == gl)
	if gm == gl {
		goto T
	}
U:
	gn = dj
	gp = gm
	gq = 1
V:
	gr = gn
	ce = gf
	cf = gp
	dk = gh
	cg = gi
	ch = gj
	at = gq
W:
	ke = m.G1
	if ke == 0 {
		goto X
	}
	gu = gr
	gv = cf
	aM = dk
Y:
	aN = gu
	gw = ce
	ci = gv
	gx = cg
	gy = ch
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = m.G1
	if kj == 0 {
		goto aa
	}
	cj = gw
	aO = gx
	aP = gy
ab:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(an == 3) != 0 {
		goto ac
	}
	bq = cj
ad:
	ko = m.G1
	if ko == 0 {
		goto ae
	}
	do = aN
	dp = ci
af:
	kp = m.G1
	if kp == 0 {
		a6 = f
		dY = do
		Q = X
		dZ = bq
		d0 = dp
		c = aM
		d1 = aO
		R = an
		d2 = aP
		i = o
		p = g
		k = W
		q = at
		l = as
		d3 = ae
		d4 = af
		d5 = ag
		d6 = ah
		d7 = ai
		d8 = aj
		d9 = ak
		ea = al
		eb = am
		goto f
	}
	dq = do
	dr = bq
	ds = dp
	dt = aM
	du = aO
	dv = aP
	dw = at
	dx = as
ag:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(an == 4) != 0 {
		goto ah
	}
ai:
	kV = m.G1
	if kV == 0 {
		goto aj
	}
	gI = dq
	aQ = X
	gJ = dr
	dB = ds
	dC = dt
	dD = du
	aR = an
	dE = dv
	aS = o
	aT = g
	aE = W
	aF = dw
	aU = dx
	aV = ae
	aW = af
	aX = ag
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = al
	a3 = am
ak:
	kW = m.G1
	if kW == 0 {
		goto al
	}
	cl = gI
	dF = gJ
am:
	kX = m.G1
	if kX == 0 {
		goto an
	}
	gL = dF
	gM = dB
	gN = dD
ao:
	dG = f
	gO = cl
	dH = gL
	cm = gM
	gP = dC
	a4 = gN
	gQ = dE
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = m.G1
	if kY == 0 {
		goto aq
	}
	cn = gO
	co = gP
	cp = gQ
ar:
	k0 = m.G1
	if k0 == 0 {
		goto as
	}
	cq = dG
	br = cn
	cr = dH
	bs = cm
at:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(aR == 5) != 0 {
		goto au
	}
	dQ = co
av:
	lB = m.G1
	if lB == 0 {
		eJ = cq
		eK = br
		cR = aQ
		eL = cr
		eM = bs
		be = dQ
		eN = a4
		eO = aR
		eP = cp
		bf = aS
		eQ = aT
		eR = aE
		eS = aF
		eT = aU
		eU = aV
		eV = aW
		eW = aX
		eX = aY
		eY = aZ
		eZ = a0
		e0 = a1
		e1 = a2
		e2 = a3
		goto g
	}
	ct = cq
	a5 = br
	bv = cr
	cu = bs
	g5 = dQ
aw:
	lC = m.G1
	if lC == 0 {
		goto ax
	}
	g8 = bv
	g9 = cu
	ha = g5
	hb = a4
	hc = cp
ay:
	dT = ct
	hd = a5
	cv = g8
	dU = g9
	dV = ha
	dW = hb
	dX = hc
az:
	lD = m.G1
	if lD == 0 {
		goto aA
	}
	cw = hd
aB:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(aR == 6) != 0 {
		goto aC
	}
	he = dV
aD:
	a6 = dT
	dY = cw
	Q = aQ
	dZ = cv
	d0 = dU
	c = he
	d1 = dW
	R = aR
	d2 = dX
	i = aS
	p = aT
	k = aE
	q = aF
	l = aU
	d3 = aV
	d4 = aW
	d5 = aX
	d6 = aY
	d7 = aZ
	d8 = a0
	d9 = a1
	ea = a2
	eb = a3
f:
	lI = m.G1
	if lI == 0 {
		goto aE
	}
	hh = dY
	n = d4
	r = d6
	S = d8
	T = d9
	U = ea
	V = eb
aF:
	hi = a6
	ed = hh
	cx = dZ
	cy = d0
	cz = d1
	cA = d2
	cB = d3
	cC = d5
	cD = d7
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = m.G1
	if lJ == 0 {
		goto aH
	}
	cE = hi
aI:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(R == 7) != 0 {
		goto aJ
	}
	j = ed
aK:
	lO = m.G1
	if lO != 0 {
		goto aL
	}
	cF = base.B2i32(q == 0)
aM:
	lP = m.G1
	if lP == 0 {
		goto aN
	}
	hj = cy
	hk = cA
	aG = cC
	hl = cD
aO:
	hm = cF
	hn = cx
	a7 = hj
	ho = cz
	a8 = hk
	hp = cB
	bx = hl
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lQ = m.G1
	if lQ == 0 {
		goto aQ
	}
	eg = hm
	au = hn
	av = ho
	eh = hp
aR:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(R == 8) != 0 {
		goto aS
	}
	by = eh
aT:
	lY = m.G1
	if lY == 0 {
		goto aU
	}
	cK = eg
aV:
	l4 = m.G1
	if l4 == 0 {
		goto aW
	}
	ej = cK
aX:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(R == 9) != 0 {
		goto aY
	}
aZ:
	ek = ej
h:
	l7 = m.G1
	if l7 == 0 {
		goto a0
	}
	hH = ek
	hI = au
	hJ = a7
	hK = a8
	hL = bx
a1:
	hM = hH
	ep = hI
	bz = hJ
	aa = av
	ab = hK
	Y = by
	ac = aG
	Z = hL
a2:
	l8 = m.G1
	if l8 != 0 {
		goto a3
	}
	cL = base.B2i32(c != 2)
a4:
	l9 = m.G1
	if l9 == 0 {
		goto a5
	}
	eq = cL
	ao = ep
	ad = bz
a6:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(R == 10) != 0 {
		goto a7
	}
	hP = eq
a8:
	mf = m.G1
	if mf == 0 {
		goto a9
	}
	hT = hP
	hU = ao
	er = ad
ba:
	ml = m.G1
	if ml == 0 {
		goto bb
	}
	es = hT
	aw = hU
bc:
	mn = m.G1
	if base.B2i32(mn == 0)|base.B2i32(R == 11) != 0 {
		goto bd
	}
	bC = aa
be:
	mq = m.G1
	if mq == 0 {
		goto bf
	}
	cO = es
	cP = er
bg:
	mt = m.G1
	if mt == 0 {
		goto bh
	}
	ev = cO
bi:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(R == 12) != 0 {
		goto bj
	}
bk:
	ew = ev
i:
	mw = m.G1
	if mw == 0 {
		goto bl
	}
	h5 = ew
	h6 = j
bm:
	aH = h5
	aq = h6
	ax = aw
	ar = cP
	ay = bC
b:
	mx = m.G1
	if mx == 0 {
		goto bn
	}
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(R == 13) != 0 {
		goto bo
	}
	bd = c
bp:
	nb = m.G1
	if nb == 0 {
		goto bq
	}
	eH = aH
br:
	nc = m.G1
	if base.B2i32(nc == 0)|base.B2i32(R == 14) != 0 {
		goto bs
	}
	eI = aq
bt:
	nf = m.G1
	if nf == 0 {
		goto bu
	}
	ir = eH
bv:
	eJ = ir
	eK = eI
	cR = Q
	eL = ax
	eM = ar
	be = bd
	eN = ay
	eO = R
	eP = ab
	bf = i
	eQ = p
	eR = k
	eS = q
	eT = l
	eU = Y
	eV = n
	eW = ac
	eX = r
	eY = Z
	eZ = S
	e0 = T
	e1 = U
	e2 = V
g:
	ng = m.G1
	if ng == 0 {
		goto bw
	}
	iv = eJ
	e4 = eK
	e5 = cR
	e6 = eL
	e7 = eM
	e8 = be
	e9 = eN
	fa = eO
	fb = eP
	fc = bf
	fd = eQ
	fe = eR
	ff = eS
	fg = eT
	fh = eU
	fi = eV
	fj = eW
	fk = eX
	fl = eY
	fm = eZ
	fn = e0
	fo = e1
	fp = e2
bx:
	ni = m.G1
	if ni == 0 {
		goto by
	}
	cS = iv
bz:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(fa == 15) != 0 {
		goto bA
	}
bB:
	nm = m.G1
	if nm == 0 {
		goto bC
	}
	bI = cS
	bJ = e4
	bg = e5
	bK = e6
	bL = e7
	bh = e8
	bM = e9
	bN = fa
	bO = fb
	bi = fc
	bP = fd
	bQ = fe
	bR = ff
	bS = fg
	bT = fh
	bU = fi
	bV = fj
	bW = fk
	bX = fl
	bY = fm
	bZ = fn
	b0 = fo
	b1 = fp
c:
	nn = m.G1
	if nn == 0 {
		goto bD
	}
	fq = bI
bE:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(bN == 16) != 0 {
		goto bF
	}
bG:
	nr = m.G1
	if nr == 0 {
		goto bH
	}
	fr = bg
	fs = bh
	cT = bi
j:
	ns = m.G1
	if ns == 0 {
		goto bI
	}
bJ:
	iz = fr
	iA = fs
	iB = cT
bK:
	nu = m.G1
	if nu != 0 {
		goto bL
	}
	iC = iz
bM:
	iD = iC
	iE = iB
bN:
	nv = m.G1
	if nv == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 88
	iJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(d)))
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	iW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+56))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = iK
	aJ = i5
	X = iL
	cV = iM
	fv = iN
	aK = iP
	az = iO
	aA = iQ
	fw = iR
	fx = iS
	cW = iT
	aB = iU
	bj = iV
	ae = iY
	af = iW
	ag = iX
	ah = iZ
	ai = i0
	aj = i1
	ak = i2
	al = i3
	am = i4
	goto p
a:
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = P
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 4
	nB = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = O
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 88
	m.StepsLeft = b
	return 0
q:
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 - 4
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	an = jc
	goto r
s:
	je = m.G0
	cX = je - 16
	m.G0 = cX
	aC = cX
	o = cX
	g = f + 1
	goto t
u:
	fz = 0
	m.StepsLeft = b - 1
	jg = Fn1386(m, fz, g)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		s = f
		t = aJ
		u = X
		v = cV
		w = aC
		x = aK
		y = az
		z = aA
		A = o
		B = g
		C = cW
		D = aB
		E = bj
		F = ae
		G = af
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		P = fz
		goto a
	}
	aD = jg
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 10
	jj = *(*int32)(unsafe.Add(a, _consts[27]))
	jk = *(*int32)(unsafe.Add(a, uint32(jj+552)))
	m.StepsLeft = b - 1
	Fn2723(m, jk, aD)
	a = m.M
	b = m.StepsLeft
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if jl&32 != 0 {
		goto bP
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	fA = jm
bQ:
	b2 = base.B2i32(255 < uint32(g))
	W = fA
	goto x
bP:
	fA = aD + 8
	goto bQ
y:
	if b2 == 0 {
		goto bR
	}
	jo = base.B2i32(1073741824 <= uint32(g))
	if 1073741824 <= uint32(g) {
		dq = aJ
		dr = b2
		ds = jo
		dt = aK
		du = az
		dv = aA
		dw = aB
		dx = bj
		goto ag
	}
	b3 = g << 2
	b4 = o + 8
	goto z
bR:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	fB = (g<<2 + 15) & -16
	fC = aC - fB
	m.G0 = fC
	fM = fB
	fN = aC
	as = fC
	goto C
A:
	fD = 0
	jq = m.G1
	if jq == 2 {
		goto bS
	}
	b6 = b4
	cY = b3
	cZ = g
	c0 = fD
bT:
	jz = m.G1
	if jz == 2 {
		goto bU
	}
	c1 = fD
bV:
	jG = m.G1
	fE = 0
	if base.B2i32(jG == fE)|base.B2i32(c1 == fE) != 0 {
		goto bW
	}
	bk = c0
bX:
	jJ = m.G1
	if jJ == 0 {
		goto bY
	}
bZ:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(c1 == 1) != 0 {
		goto b0
	}
	c2 = b6
b1:
	jN = m.G1
	if jN == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fK = 1
	jX = m.G1
	if jX == fK {
		s = f
		t = aJ
		u = X
		v = b3
		w = b4
		x = aK
		y = az
		z = aA
		A = o
		B = g
		C = W
		D = aB
		E = bj
		F = ae
		G = af
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		P = fK
		goto a
	}
	fL = fJ
	goto B
bS:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 16
	ju = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = *(*int32)(unsafe.Add(a, uint32(b5)))
	jw = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = jv
	cY = jy
	cZ = jw
	c0 = jx
	goto bT
l:
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = fI
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS + 4
	jT = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = fH
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 16
	fJ = 0
	goto k
bU:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	c1 = jF
	goto bV
bW:
	fF = 0
	m.StepsLeft = b - 1
	jH = Fn2659(m, fF, 32794, 20)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		fH = c0
		fI = fF
		goto l
	}
	bk = jH
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b6))) = bk
	goto bZ
b0:
	m.StepsLeft = b - 1
	jL = Fn2731(m, cY)
	a = m.M
	b = m.StepsLeft
	fG = 1
	jM = m.G1
	if jM == fG {
		fH = bk
		fI = fG
		goto l
	}
	c2 = jL
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(bk+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bk+8))) = c2
	fJ = c2
	goto k
D:
	jZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(jZ+4))) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if j0&8192 != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bl+8))) = g
	fP = bl
	fQ = aK
b4:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	c4 = fP
	b8 = base.B2i32(uint32(g) < 2)
	c5 = fQ
	goto E
b3:
	j1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = j1 & -4161537
	fO = g << 15
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = fO | j2
	fP = c3
	fQ = fO
	goto b4
F:
	if b8 != 0 {
		f9 = aJ
		de = c4
		df = b8
		dg = c5
		dh = az
		di = aA
		goto P
	}
	c6 = 7
	fR = f & c6
	c7 = 1
	j4 = base.B2i32(uint32(f-c7) < uint32(c6))
	if uint32(f-c7) < uint32(c6) {
		goto b5
	}
	b9 = f & -8
	aL = W
	c8 = 0
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aL+28))) = cU
	*(*int64)(unsafe.Add(a, uint32(aL+20))) = cU
	*(*int64)(unsafe.Add(a, uint32(aL+12))) = cU
	*(*int64)(unsafe.Add(a, uint32(aL+4))) = cU
	bm = c8 + 8
	fS = base.B2i32(b9 != bm)
	if b9 != bm {
		aL = aL + 32
		c8 = bm
		goto b6
	}
	if fR == 0 {
		fZ = fS
		f0 = bm
		f1 = b9
		goto b7
	}
	fT = fS
	fU = bm
	fV = b9
	fW = c8 + 9
b8:
	c9 = W + fW<<2
	fX = fR
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = 2
	fY = fX - 1
	if fY != 0 {
		c9 = c9 + 4
		fX = fY
		goto b9
	}
	fZ = fT
	f0 = fU
	f1 = fV
b7:
	f2 = W + 4
	f3 = f
	f4 = fZ
	ca = f0
	cb = f1
	goto G
b5:
	fT = j4
	fU = az
	fV = aA
	fW = c7
	goto b8
I:
	j6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cd = j6
	goto J
K:
	m.StepsLeft = b - 1
	j8 = Fn4071(m, cd, 7, 16780132, 3249)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		s = f
		t = bn
		u = X
		v = bo
		w = cc
		x = cd
		y = ca
		z = cb
		A = o
		B = g
		C = W
		D = aB
		E = as
		F = ae
		G = af
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		P = 2
		goto a
	}
	bp = j8
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	f6 = 4
	f7 = bn + f6
	f8 = bo + f6
	da = cc - 1
	if da != 0 {
		bn = f7
		bo = f8
		cc = da
		f5 = bp
		goto H
	}
	db = f7
	dc = f8
	dd = da
	goto N
Q:
	ga = 0
	gb = base.B2i32(2147483646 < uint32(f))
	if 2147483646 < uint32(f) {
		gr = gb
		ce = de
		cf = df
		dk = dg
		cg = dh
		ch = di
		at = ga
		goto W
	}
	gc = gb
	gd = ga
	goto R
S:
	gn = ge
	gp = gg
	gq = gk
	goto V
T:
	base.MemoryFill(m, as, int32(0), dj)
	goto U
X:
	kf = *(*int32)(unsafe.Add(a, _consts[20]))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+8)))
	m.StepsLeft = b - 1
	gs = Fn6142(m, kg)
	a = m.M
	b = m.StepsLeft
	kh = base.B2i32(base.B2i32(gs != 0) == 0)
	if base.B2i32(gs != 0) == 0 {
		gI = kh
		aQ = X
		gJ = ce
		dB = cf
		dC = dk
		dD = cg
		aR = an
		dE = ch
		aS = o
		aT = g
		aE = W
		aF = at
		aU = as
		aV = ae
		aW = af
		aX = ag
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = al
		a3 = am
		goto ak
	}
	gt = 2
	ki = base.B2i32(at == 0)
	if at == 0 {
		a6 = f
		dY = ki
		Q = X
		dZ = ce
		d0 = cf
		c = gt
		d1 = cg
		R = an
		d2 = ch
		i = o
		p = g
		k = W
		q = at
		l = as
		d3 = ae
		d4 = af
		d5 = ag
		d6 = ah
		d7 = ai
		d8 = aj
		d9 = ak
		ea = al
		eb = am
		goto f
	}
	gu = W
	gv = f + 1
	aM = gt
	goto Y
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dm&8192 == 0 {
		goto ca
	}
	if dm&4161536 == 0 {
		fr = X
		fs = aM
		cT = o
		goto j
	}
	gA = int32(uint32(dm)>>15) & 127
cb:
	kk = *(*int32)(unsafe.Add(a, _consts[28]))
	cj = dl
	aO = gA
	aP = kk
	goto ab
ca:
	gz = *(*int32)(unsafe.Add(a, uint32(dl+8)))
	if gz != 0 {
		gA = gz
		goto cb
	}
	fr = X
	fs = aM
	cT = o
	goto j
ac:
	m.StepsLeft = b - 1
	km = Fn1412(m, cj, aP, 0, aO)
	a = m.M
	b = m.StepsLeft
	kn = m.G1
	if kn == 1 {
		s = f
		t = aN
		u = X
		v = cj
		w = ci
		x = aM
		y = aO
		z = aP
		A = o
		B = g
		C = W
		D = at
		E = as
		F = ae
		G = af
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		P = 3
		goto a
	}
	bq = km
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bq
	gB = aN + 4
	dn = ci - 1
	if dn != 0 {
		aN = gB
		gw = bq
		ci = dn
		gx = aO
		gy = aP
		goto Z
	}
	do = gB
	dp = dn
	goto af
ah:
	gC = 0
	kr = m.G1
	if kr == 2 {
		goto cc
	}
	dy = g
	gE = gC
cd:
	ky = m.G1
	if ky == 2 {
		goto ce
	}
	gF = gC
cf:
	kF = m.G1
	if kF == 0 {
		goto cg
	}
	dz = dy
	dA = gE
ch:
	kI = m.G1
	gG = 0
	if base.B2i32(kI == gG)|base.B2i32(gF == gG) != 0 {
		goto ci
	}
cj:
	kK = m.G1
	if kK == 0 {
		goto ck
	}
cl:
	kU = m.G1
	if kU == 1 {
		s = f
		t = dq
		u = X
		v = dr
		w = ds
		x = dt
		y = du
		z = dv
		A = o
		B = g
		C = W
		D = dw
		E = dx
		F = ae
		G = af
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		N = al
		O = am
		P = 4
		goto a
	}
	goto ai
cc:
	ks = m.G2
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = ku - 8
	kv = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = *(*int32)(unsafe.Add(a, uint32(gD)))
	kx = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	dy = kw
	gE = kx
	goto cd
cm:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = 0
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + 4
	kQ = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = dz
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = dA
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 8
	goto cl
ce:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	gF = kE
	goto cf
cg:
	kG = m.G0
	ck = kG - 16
	m.G0 = ck
	*(*int32)(unsafe.Add(a, uint32(ck))) = dy
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 4
	kH = *(*int32)(unsafe.Add(a, _consts[19]))
	dz = kH
	dA = ck
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2311(m, dz, 16916280, dA)
	a = m.M
	b = m.StepsLeft
	kJ = m.G1
	if kJ == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cl = base.B2i32(aF == 0)
	dF = 1
	goto am
an:
	if cl != 0 {
		dT = f
		hd = cl
		cv = dF
		dU = dB
		dV = dC
		dW = dD
		dX = dE
		goto az
	}
	gK = 1
	gL = gK
	gM = aE
	gN = f + gK
	goto ao
aq:
	gR = *(*int32)(unsafe.Add(a, uint32(cm)))
	dI = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = 0
	gT = base.B2i32(dI&8192 == gS)
	if gT == gS {
		goto cn
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(gR+8)))
	gU = kZ
co:
	cn = gU
	co = gT
	cp = dI
	goto ar
cn:
	gU = int32(uint32(dI)>>15) & 127
	goto co
as:
	if cn != 0 {
		ct = dG
		a5 = cn
		bv = dH
		cu = cm
		g5 = co
		goto aw
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[28]))
	k2 = *(*int32)(unsafe.Add(a, _consts[20]))
	cq = 0
	br = k1
	cr = 1
	bs = k2
	goto at
au:
	gV = 0
	k4 = m.G1
	if k4 == 2 {
		goto cp
	}
	dJ = bs
	dK = br
	dL = 8199
	dM = 8
	gW = gV
cq:
	le = m.G1
	if le == 2 {
		goto cr
	}
	gX = gV
cs:
	ll = m.G1
	if ll == 0 {
		goto ct
	}
	dO = dJ
	dP = gW
cu:
	ln = m.G1
	g1 = 0
	if base.B2i32(ln == g1)|base.B2i32(gX == g1) != 0 {
		goto cv
	}
	g3 = dO
cw:
	lq = m.G1
	if lq == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	lA = m.G1
	if lA == 1 {
		s = cq
		t = br
		u = aQ
		v = cr
		w = bs
		x = co
		y = a4
		z = cp
		A = aS
		B = aT
		C = aE
		D = aF
		E = aU
		F = aV
		G = aW
		H = aX
		I = aY
		J = aZ
		K = a0
		L = a1
		N = a2
		O = a3
		P = 5
		goto a
	}
	dQ = g4
	goto av
cp:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 20
	k8 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	la = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	dJ = k9
	dK = la
	dL = lb
	dM = lc
	gW = ld
	goto cq
cy:
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = cs
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv + 4
	lw = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dO
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = dM
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = dP
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz + 20
	g4 = 0
	goto m
cr:
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh - 4
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	gX = lk
	goto cs
ct:
	dN = *(*int32)(unsafe.Add(a, uint32(dJ+28)))
	if dN != 0 {
		goto cz
	}
	gZ = dN
	g0 = 0
cA:
	dO = gZ
	dP = g0
	goto cu
cz:
	gY = dN + 12
	lm = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = gY
	g0 = lm
	goto cA
cv:
	cs = 0
	g2 = 1
	m.StepsLeft = b - 1
	lo = Fn2660(m, dP, dK, dL, cs, cs, cs, g2, dM)
	a = m.M
	b = m.StepsLeft
	lp = m.G1
	if lp == g2 {
		goto cy
	}
	g3 = lo
	goto cw
cx:
	g4 = g3
	goto m
ax:
	fu = base.I64_extend_i32_s(bv) * base.I64_extend_i32_s(a5)
	bw = base.I32_wrap_i64(fu) >> 31
	dR = base.B2i32(base.I32_wrap_i64(int64(uint64(fu)>>32)) != bw)
	if base.I32_wrap_i64(int64(uint64(fu)>>32)) != bw {
		iv = ct
		e4 = a5
		e5 = aQ
		e6 = bv
		e7 = cu
		e8 = dR
		e9 = a4
		fa = aR
		fb = bw
		fc = aS
		fd = aT
		fe = aE
		ff = aF
		fg = aU
		fh = aV
		fi = aW
		fj = aX
		fk = aY
		fl = aZ
		fm = a0
		fn = a1
		fo = a2
		fp = a3
		goto bx
	}
	g6 = cu + 4
	g7 = a5 * bv
	dS = a4 - 1
	if dS != 0 {
		dG = ct
		gO = a5
		dH = g7
		cm = g6
		gP = dR
		a4 = dS
		gQ = bw
		goto ap
	}
	g8 = g7
	g9 = g6
	ha = dR
	hb = dS
	hc = bw
	goto ay
aA:
	lE = *(*int32)(unsafe.Add(a, _consts[28]))
	cw = lE
	goto aB
aC:
	m.StepsLeft = b - 1
	lG = Fn1386(m, cw, cv)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		s = dT
		t = cw
		u = aQ
		v = cv
		w = dU
		x = dV
		y = dW
		z = dX
		A = aS
		B = aT
		C = aE
		D = aF
		E = aU
		F = aV
		G = aW
		H = aX
		I = aY
		J = aZ
		K = a0
		L = a1
		N = a2
		O = a3
		P = 6
		goto a
	}
	he = lG
	goto aD
aE:
	hf = 1
	ec = a6 << 2
	hg = ec + l
	hh = ec
	n = c + 8
	r = hg
	S = a6 - hf
	T = a6 + hf
	U = k + ec
	V = hg - 4
	goto aF
aH:
	lK = *(*int32)(unsafe.Add(a, _consts[28]))
	cE = lK
	goto aI
aJ:
	m.StepsLeft = b - 1
	lM = Fn1386(m, cE, p)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		s = cE
		t = ed
		u = Q
		v = cx
		w = cy
		x = c
		y = cz
		z = cA
		A = i
		B = p
		C = k
		D = q
		E = l
		F = cB
		G = n
		H = cC
		I = r
		J = cD
		K = S
		L = T
		N = U
		O = V
		P = 7
		goto a
	}
	j = lM
	goto aK
aL:
	cF = cE
	goto aM
aN:
	if cF != 0 {
		hM = cF
		ep = cx
		bz = cy
		aa = cz
		ab = cA
		Y = cB
		ac = cC
		Z = cD
		goto a2
	}
	hj = k
	hk = l
	aG = j + 8
	hl = T
	goto aO
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(a7)))
	hq = *(*int32)(unsafe.Add(a, uint32(cG)))
	if hq&8192 != 0 {
		goto cB
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cG+16)))
	lS = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	ee = lR
	cH = lS
cC:
	ef = 2
	if cH == 0 {
		cJ = ef
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cI < 0 {
		goto cD
	}
	if cH <= cI {
		cJ = ef
		goto d
	}
	hs = cI
cE:
	lT = *(*int32)(unsafe.Add(a, uint32(ee+hs<<2)))
	cJ = lT
d:
	ht = *(*int32)(unsafe.Add(a, uint32(j)))
	hu = 0
	hv = base.B2i32(ht&8192 == hu)
	if hv == hu {
		goto cF
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aG)))
	hx = hv
	hy = lU
cG:
	eg = hx
	au = cJ
	av = hy
	eh = ee
	goto aR
cB:
	ee = cG + 8
	cH = int32(uint32(hq)>>15) & 127
	goto cC
cD:
	hr = cI + cH
	if 0 <= hr {
		hs = hr
		goto cE
	}
	cJ = ef
	goto d
cF:
	hw = int32(uint32(ht) >> 15)
	hx = hw
	hy = hw & 127
	goto cG
aS:
	hz = 1
	m.StepsLeft = b - 1
	lW = Fn1401(m, j, hz)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == hz {
		s = eg
		t = j
		u = Q
		v = au
		w = a7
		x = c
		y = av
		z = a8
		A = i
		B = p
		C = k
		D = q
		E = l
		F = eh
		G = n
		H = aG
		I = r
		J = bx
		K = S
		L = T
		N = U
		O = V
		P = 8
		goto a
	}
	by = lW
	goto aT
aU:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if lZ&32 != 0 {
		goto cH
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hA = l3
cI:
	*(*int32)(unsafe.Add(a, uint32(hA+av<<2))) = au
	cK = base.B2i32(au == 0)
	goto aV
cH:
	hA = aG
	goto cI
aW:
	if cK != 0 {
		ek = cK
		goto h
	}
	ei = au & 3
	if ei != 0 {
		ek = ei
		goto h
	}
	ej = ei
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2721(m, by, au)
	a = m.M
	b = m.StepsLeft
	l6 = m.G1
	if l6 == 1 {
		s = ej
		t = j
		u = Q
		v = au
		w = a7
		x = c
		y = av
		z = a8
		A = i
		B = p
		C = k
		D = q
		E = l
		F = by
		G = n
		H = aG
		I = r
		J = bx
		K = S
		L = T
		N = U
		O = V
		P = 9
		goto a
	}
	goto aZ
a0:
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if el&8192 != 0 {
		goto cJ
	}
	hD = av + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hD
	em = hD
	en = el
cK:
	hE = 4
	hF = a7 + hE
	hG = a8 + hE
	eo = bx - 1
	if eo != 0 {
		hm = em
		hn = en
		a7 = hF
		ho = av
		a8 = hG
		hp = by
		bx = eo
		goto aP
	}
	hH = em
	hI = en
	hJ = hF
	hK = hG
	hL = eo
	goto a1
cJ:
	hB = av<<15 + 32768
	hC = el&-4161537 | hB
	*(*int32)(unsafe.Add(a, uint32(j))) = hC
	em = hC
	en = hB
	goto cK
a3:
	cL = hM
	goto a4
a5:
	if cL != 0 {
		hT = cL
		hU = ep
		er = bz
		goto ba
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ma = base.B2i32(a9 == 0)
	if a9 == 0 {
		cM = ma
		cN = bz
		goto e
	}
	hN = a9 & 3
	if hN != 0 {
		cM = hN
		cN = bz
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(a9)))
	mb = base.B2i32(bA&31 == 27)
	if bA&31 == 27 {
		cM = mb
		cN = bA
		goto e
	}
	hO = bA | 16777216
	*(*int32)(unsafe.Add(a, uint32(a9))) = hO
	cM = hO
	cN = bA
e:
	eq = cM
	ao = a9
	ad = cN
	goto a6
a7:
	m.StepsLeft = b - 1
	md = Fn6302(m, j)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		s = eq
		t = j
		u = Q
		v = ao
		w = ad
		x = c
		y = aa
		z = ab
		A = i
		B = p
		C = k
		D = q
		E = l
		F = Y
		G = n
		H = ac
		I = r
		J = Z
		K = S
		L = T
		N = U
		O = V
		P = 10
		goto a
	}
	hP = md
	goto a8
a9:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mg = base.B2i32(ba == 0)
	if ba == 0 {
		bI = mg
		bJ = ba
		bg = Q
		bK = ao
		bL = ad
		bh = c
		bM = aa
		bN = R
		bO = ab
		bi = i
		bP = p
		bQ = k
		bR = q
		bS = l
		bT = Y
		bU = n
		bV = ac
		bW = r
		bX = Z
		bY = S
		bZ = T
		b0 = U
		b1 = V
		goto c
	}
	hQ = ba & 3
	if hQ != 0 {
		bI = hQ
		bJ = ba
		bg = Q
		bK = ao
		bL = ad
		bh = c
		bM = aa
		bN = R
		bO = ab
		bi = i
		bP = p
		bQ = k
		bR = q
		bS = l
		bT = Y
		bU = n
		bV = ac
		bW = r
		bX = Z
		bY = S
		bZ = T
		b0 = U
		b1 = V
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	mh = base.B2i32(bb&31 == 27)
	if bb&31 == 27 {
		bI = mh
		bJ = bb
		bg = Q
		bK = ao
		bL = ad
		bh = c
		bM = aa
		bN = R
		bO = ab
		bi = i
		bP = p
		bQ = k
		bR = q
		bS = l
		bT = Y
		bU = n
		bV = ac
		bW = r
		bX = Z
		bY = S
		bZ = T
		b0 = U
		b1 = V
		goto c
	}
	mi = base.B2i32(bb&16777216 == 0)
	if bb&16777216 == 0 {
		bI = mi
		bJ = bb
		bg = Q
		bK = ao
		bL = ad
		bh = c
		bM = aa
		bN = R
		bO = ab
		bi = i
		bP = p
		bQ = k
		bR = q
		bS = l
		bT = Y
		bU = n
		bV = ac
		bW = r
		bX = Z
		bY = S
		bZ = T
		b0 = U
		b1 = V
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mj = base.B2i32(ap == 0)
	if ap == 0 {
		aH = mj
		aq = ap
		ax = ao
		ar = ad
		ay = aa
		goto b
	}
	hR = ap & 3
	if hR != 0 {
		aH = hR
		aq = ap
		ax = ao
		ar = ad
		ay = aa
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ap)))
	mk = base.B2i32(bB&31 == 27)
	if bB&31 == 27 {
		aH = mk
		aq = ap
		ax = bB
		ar = ad
		ay = aa
		goto b
	}
	hS = bB & -16777217
	*(*int32)(unsafe.Add(a, uint32(ap))) = hS
	aH = hS
	aq = ap
	ax = bB
	ar = ad
	ay = aa
	goto b
bb:
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	hW = 0
	hX = base.B2i32(hV&8192 == hW)
	if hX == hW {
		goto cL
	}
	mm = *(*int32)(unsafe.Add(a, uint32(n)))
	hZ = hX
	h0 = mm
cM:
	es = hZ
	aw = h0
	goto bc
cL:
	hY = int32(uint32(hV) >> 15)
	hZ = hY
	h0 = hY & 127
	goto cM
bd:
	h1 = 1
	m.StepsLeft = b - 1
	mo = Fn1401(m, c, h1)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == h1 {
		s = es
		t = j
		u = Q
		v = aw
		w = er
		x = c
		y = aa
		z = ab
		A = i
		B = p
		C = k
		D = q
		E = l
		F = Y
		G = n
		H = ac
		I = r
		J = Z
		K = S
		L = T
		N = U
		O = V
		P = 11
		goto a
	}
	bC = mo
	goto be
bf:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if mr&32 == 0 {
		goto cN
	}
	et = n
cO:
	*(*int32)(unsafe.Add(a, uint32(et+aw<<2))) = j
	cO = base.B2i32(j == 0)
	cP = et
	goto bg
cN:
	ms = *(*int32)(unsafe.Add(a, uint32(c+16)))
	et = ms
	goto cO
bh:
	if cO != 0 {
		ew = cO
		goto i
	}
	eu = j & 3
	if eu != 0 {
		ew = eu
		goto i
	}
	ev = eu
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2721(m, bC, j)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		s = ev
		t = j
		u = Q
		v = aw
		w = cP
		x = c
		y = bC
		z = ab
		A = i
		B = p
		C = k
		D = q
		E = l
		F = Y
		G = n
		H = ac
		I = r
		J = Z
		K = S
		L = T
		N = U
		O = V
		P = 12
		goto a
	}
	goto bk
bl:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if ex&8192 == 0 {
		h4 = aw + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = h4
		h5 = h4
		h6 = ex
		goto bm
	}
	h2 = aw<<15 + 32768
	h3 = ex&-4161537 | h2
	*(*int32)(unsafe.Add(a, uint32(c))) = h3
	aH = h3
	aq = h2
	ax = aw
	ar = cP
	ay = bC
	goto b
bn:
	my = *(*int32)(unsafe.Add(a, uint32(r)))
	h7 = my + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = h7
	aI = V
	bD = U
	bc = S
	bE = h7
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = 0
	ey = base.B2i32(h9&8192 == ia)
	if ey == ia {
		goto cQ
	}
	mz = *(*int32)(unsafe.Add(a, uint32(h8+8)))
	bF = mz
cR:
	mA = base.B2i32(bF != bE)
	if bF != bE {
		hi = mA
		ed = aI
		cx = bD
		cy = bc
		cz = bE
		cA = bF
		cB = Y
		cC = ey
		cD = Z
		goto aG
	}
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = ez
	mB = base.B2i32(bc < ez)
	if bc < ez {
		eJ = mB
		eK = aI
		cR = Q
		eL = bD
		eM = bc
		be = c
		eN = bE
		eO = R
		eP = bF
		bf = i
		eQ = p
		eR = k
		eS = q
		eT = l
		eU = Y
		eV = n
		eW = ey
		eX = r
		eY = Z
		eZ = S
		e0 = T
		e1 = U
		e2 = V
		goto g
	}
	mC = *(*int32)(unsafe.Add(a, uint32(aI)))
	ib = 1
	ic = mC + ib
	*(*int32)(unsafe.Add(a, uint32(aI))) = ic
	id = 4
	aI = aI - id
	bD = bD - id
	bc = bc - ib
	bE = ic
	goto cP
cQ:
	bF = int32(uint32(h9)>>15) & 127
	goto cR
bo:
	ie = 0
	mE = m.G1
	if mE == 2 {
		goto cS
	}
	eA = ar
	eB = aq
	eC = 7
	eD = 20
	ig = ie
cT:
	mO = m.G1
	if mO == 2 {
		goto cU
	}
	ih = ie
cV:
	mV = m.G1
	if mV == 0 {
		goto cW
	}
	eF = eA
	eG = ig
cX:
	mX = m.G1
	il = 0
	if base.B2i32(mX == il)|base.B2i32(ih == il) != 0 {
		goto cY
	}
	in = eF
cZ:
	m0 = m.G1
	if m0 == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	na = m.G1
	if na == 1 {
		s = aH
		t = aq
		u = Q
		v = ax
		w = ar
		x = c
		y = ay
		z = ab
		A = i
		B = p
		C = k
		D = q
		E = l
		F = Y
		G = n
		H = ac
		I = r
		J = Z
		K = S
		L = T
		N = U
		O = V
		P = 13
		goto a
	}
	bd = io
	goto bp
cS:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 20
	mI = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bG)))
	mK = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	eA = mJ
	eB = mK
	eC = mL
	eD = mM
	ig = mN
	goto cT
c1:
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m2))) = cQ
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 + 4
	m6 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eF
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = eG
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 20
	io = 0
	goto n
cU:
	mP = m.G2
	mQ = m.G2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = mR - 4
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	ih = mU
	goto cV
cW:
	eE = *(*int32)(unsafe.Add(a, uint32(eA+28)))
	if eE != 0 {
		goto c2
	}
	ij = eE
	ik = 0
c3:
	eF = ij
	eG = ik
	goto cX
c2:
	ii = eE + 12
	mW = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = ii
	ik = mW
	goto c3
cY:
	cQ = 0
	im = 1
	m.StepsLeft = b - 1
	mY = Fn2660(m, eG, eB, eC, cQ, cQ, cQ, im, eD)
	a = m.M
	b = m.StepsLeft
	mZ = m.G1
	if mZ == im {
		goto c1
	}
	in = mY
	goto cZ
c0:
	io = in
	goto n
bq:
	ip = bd + 12
	*(*int32)(unsafe.Add(a, uint32(ip))) = 0
	eH = ip
	goto br
bs:
	m.StepsLeft = b - 1
	nd = Fn2766(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		s = eH
		t = aq
		u = Q
		v = ax
		w = ar
		x = bd
		y = ay
		z = ab
		A = i
		B = p
		C = k
		D = q
		E = l
		F = Y
		G = n
		H = ac
		I = r
		J = Z
		K = S
		L = T
		N = U
		O = V
		P = 14
		goto a
	}
	eI = nd
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(bd+8))) = 0
	iq = bd + 16
	*(*int32)(unsafe.Add(a, uint32(iq))) = eI
	ir = iq
	goto bv
bw:
	is = bf + 8
	e3 = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(is))) = 0
	if e3 != 0 {
		goto c4
	}
c5:
	if be != 2 {
		iD = be
		iE = bf
		goto bN
	}
	iz = cR
	iA = be
	iB = bf
	goto bK
c4:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(e3+16))) = it
	iu = e3 + 8
	nh = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = it
	m.StepsLeft = b - 1
	Fn2673(m, nh)
	a = m.M
	b = m.StepsLeft
	goto c5
by:
	nj = *(*int32)(unsafe.Add(a, _consts[29]))
	cS = nj
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2311(m, cS, 16792296, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		s = cS
		t = e4
		u = e5
		v = e6
		w = e7
		x = e8
		y = e9
		z = fb
		A = fc
		B = fd
		C = fe
		D = ff
		E = fg
		F = fh
		G = fi
		H = fj
		I = fk
		J = fl
		K = fm
		L = fn
		N = fo
		O = fp
		P = 15
		goto a
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	no = *(*int32)(unsafe.Add(a, _consts[30]))
	fq = no
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn2311(m, fq, 16869351, 0)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		s = fq
		t = bJ
		u = bg
		v = bK
		w = bL
		x = bh
		y = bM
		z = bO
		A = bi
		B = bP
		C = bQ
		D = bR
		E = bS
		F = bT
		G = bU
		H = bV
		I = bW
		J = bX
		K = bY
		L = bZ
		N = b0
		O = b1
		P = 16
		goto a
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	iw = cT + 8
	ft = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	if ft != 0 {
		goto c6
	}
c7:
	goto bJ
c6:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(ft+16))) = ix
	iy = ft + 8
	nt = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = ix
	m.StepsLeft = b - 1
	Fn2673(m, nt)
	a = m.M
	b = m.StepsLeft
	goto c7
bL:
	iC = iA
	goto bM
bO:
	m.G0 = iE + 16
	m.StepsLeft = b
	return iD
}
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, gq, gr, gs, gt, gu, L, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, gJ, gK, Q, d, d6, d7, D, ak, R, E, d8 int32
	var S, F, N, K, G, al, H, gL, gM, gN, gO, gP, gQ, gR, e, gS int32
	var gT, d9, ea, a0, bh, W, gU, Z, gV, gW, eb, gX, ec, ed, ee, gY int32
	var bi, ch, ci, gZ, ef, eg, g0, g1, cj, eh, a1, g2, ei, ej, c, a2 int32
	var aN, g3, g4, ck, g5, g6, ek, g7, el, g8, em, en, g9, eo, ha, ep int32
	var hb, hc, cl, eq, er, es, a3, et, cm, aO, am, w, hd, eu, he, bj int32
	var hf, hg, hh, ac, hi, bk, hj, cn, co, hk, hl, hm, ev, hn, ew, ex int32
	var cp, T, ho, hp, ey, ez, hq, cq, cr, hr, hs, aP, aQ, ht, eA, hu int32
	var hv, cs, ct, cu, hw, hx, hy, eB, hz, bl, aa, hA, bm, hB, bn, hC int32
	var hD, hE, hF, hG, cv, hH, hI, hJ, av, cw, cx, hK, hL, hM, hN, hO int32
	var hP, hQ, cy, hR, eC, hS, hT, aw, hU, cz, hV, cA, eD, eE, eF, eG int32
	var eH, eI, eJ, bo, eK, hW, hX, eL, hY, eM, hZ, h0, eN, eO, eP, eQ int32
	var h1, h2, h3, h4, h5, h6, cB, h7, h8, h9, eR, ia, cC, ib, ic, bp int32
	var bq, id, ie, eS, ax, ig, ih, eT, aR, X, y, ii, eU, ij, ik, il int32
	var eV, im, B, in, eW, io, ip, iq, ir, is, it, iu, br, iv, iw, ix int32
	var iy, iz, iA, iB, iC, eX, eY, iD, iE, eZ, iF, iG, iH, iI, iJ, iK int32
	var e0, iL, iM, iN, iO, iP, e1, iQ, z, iR, iS, iT, e2, iU, cD, iV int32
	var e3, e4, e5, I, C, J, e6, cE, bs, ay, A, cF, bt, iW, iX, bu int32
	var iY, e7, iZ, i0, bv, bw, U, i1, e8, i2, i3, i4, i5, i6, a4, i7 int32
	var i8, i9, ja, jb, cG, cH, cI, cJ, e9, jc, jd, je, jf, jg, jh, ji int32
	var fa, jj, cK, fb, jk, fc, fd, cL, cM, jl, fe, bx, ff, jm, jn, fg int32
	var jo, jp, jq, jr, js, jt, ju, a5, jv, jw, jx, fh, jy, x, jz, fi int32
	var fj, fk, fl, aS, cN, V, jA, fm, jB, jC, jD, fn, fo, jE, cO, jF int32
	var jG, jH, Y, jI, fp, jJ, jK, jL, cP, cQ, jM, fq, jN, fr, cR, jO int32
	var jP, cS, jQ, fs, jR, by, a6, jS, jT, bz, jU, jV, jW, cT, jX, ft int32
	var jY, fu, aT, jZ, cU, j0, bA, fv, cV, cW, cX, cY, cZ, c0, j1, j2 int32
	var j3, fw, c1, bB, c2, c3, c4, j4, j5, fx, c5, az, c6, an, fy, a7 int32
	var j6, fz, fA, fB, fC, aU, aV, bC, j7, fD, j8, j9, ka, c7, fE, aW int32
	var bD, kb, fF, c8, fG, fH, fI, bE, a8, a9, kc, kd, ke, c9, kf, aX int32
	var ad, aA, ae, ao, ap, kg, kh, bF, ki, fJ, kj, kk, af, kl, fK, km int32
	var ba, bG, kn, fL, ko, fM, kp, kq, da, kr, bH, ks, db, dc, fN, fO int32
	var fP, fQ, fR, fS, fT, aq, ar, ag, as, at, kt, bb, fU, fV, fW, fX int32
	var fY, ah, ku, kv, fZ, dd, kw, kx, ky, bI, kz, kA, bc, kB, kC, kD int32
	var de, kE, f0, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, kF, kG, bJ, kH, kI, kJ, dt, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, kK, kL, bY, kM, kN, kO, f1, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, kP, kQ, bZ, kR, kS int32
	var kT, b0, b1, dI, b2, b3, b4, aY, b5, aZ, b6, b7, b8, b9, ca, cb int32
	var kU, f2, f3, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, kV, kW, kX, ab, aB, bd, be, aC, aD, aE, aF, ai, aG, aH int32
	var aj, aI, aJ, aK, kY, kZ, k0, f4, k1, bf, bg, k2, cc, k3, cd, k4 int32
	var k5, k6, k7, k8, dY, k9, la, lb, aL, dZ, d0, lc, ld, le, lf, lg int32
	var lh, li, d1, lj, f5, lk, ll, aM, lm, d2, ln, d3, f6, f7, f8, f9 int32
	var ga, gb, gc, ce, gd, lo, lp, ge, lq, gf, lr, ls, gg, gh, gi, gj int32
	var lt, lu, lv, lw, lx, ly, d4, lz, lA, lB, gk, lC, cf, lD, lE, cg int32
	var lF, lG, gl, gm, lH, lI, d5, lJ, f, g, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, lK, lL, lM, lN, lO, lP, O, lQ int32
	var lR, lS int32
	var gn, au, gp int64
	P = 0
	gq = m.G1
	if gq == 2 {
		goto w
	}
	Q = l0
	d = l1
	d6 = P
	d7 = P
	D = P
	ak = P
	R = P
	E = P
	d8 = P
	S = P
	F = P
	N = P
	K = P
	G = P
	al = P
	H = P
x:
	gL = m.G1
	if gL == 2 {
		goto y
	}
	e = P
z:
	gS = m.G1
	if gS == 0 {
		goto A
	}
	a0 = d6
	bh = d7
	W = d8
B:
	gU = m.G1
	if gU == 0 {
		goto C
	}
	bi = Q
	ch = a0
	ci = bh
D:
	gZ = m.G1
	ef = 0
	if base.B2i32(gZ == ef)|base.B2i32(e == ef) != 0 {
		goto E
	}
F:
	g1 = m.G1
	if g1 == 0 {
		goto G
	}
	cj = bi
	eh = ch
	a1 = ci
H:
	g2 = m.G1
	if g2 == 0 {
		goto I
	}
	ej = eh
J:
	c = cj
	a2 = ej
	aN = a1
d:
	g3 = m.G1
	if g3 == 0 {
		goto K
	}
	ck = a2
L:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	el = ck
N:
	g8 = m.G1
	if g8 == 0 {
		goto O
	}
	cm = el
	aO = aN
	am = ak
	w = al
P:
	hd = m.G1
	if hd == 0 {
		goto Q
	}
	bj = cm
R:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	ac = aO
T:
	hi = m.G1
	if hi == 0 {
		goto U
	}
	bk = bj
V:
	hj = m.G1
	if hj == 0 {
		goto W
	}
	co = bk
X:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 3) != 0 {
		goto Y
	}
Z:
	hm = m.G1
	if hm == 0 {
		goto aa
	}
	ew = co
	ex = ac
ab:
	cp = ew
	T = ex
g:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cr = cp
ad:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(e == 4) != 0 {
		goto ae
	}
af:
	aP = cr
	aQ = T
b:
	ht = m.G1
	if ht == 0 {
		goto ag
	}
	ct = aP
	cu = aQ
ah:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
aj:
	hy = m.G1
	if hy == 0 {
		goto ak
	}
	bl = ct
	aa = cu
al:
	hA = m.G1
	if hA == 0 {
		goto am
	}
	bm = bl
an:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
	cC = am
ap:
	ib = m.G1
	if ib == 0 {
		goto aq
	}
	bp = bm
	bq = cC
ar:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
at:
	eS = bp
	ax = bq
au:
	ig = m.G1
	if ig == 0 {
		goto av
	}
	aR = eS
	X = R
	y = S
aw:
	ii = m.G1
	if aR != 0 {
		goto ax
	}
	eU = 1
ay:
	if eU != 0 {
		goto az
	}
	B = d
aA:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	z = N
aC:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
	e2 = aR
aE:
	iU = m.G1
	if iU == 0 {
		goto aF
	}
	e4 = e2
	e5 = ax
	I = K
	C = G
	J = H
aG:
	e6 = e4
	cE = aa
	bs = D
	ay = e5
	A = X
	cF = E
	bt = F
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = m.G1
	if iW == 0 {
		goto aI
	}
	bu = e6
aJ:
	iY = m.G1
	if iY == 0 {
		goto aK
	}
	bv = bu
	bw = cE
	U = cF
aL:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	x = bw
aN:
	jz = m.G1
	if jz == 0 {
		goto aO
	}
	aS = bv
	cN = bs
	V = bt
aP:
	jA = m.G1
	if V != 0 {
		goto aQ
	}
	fm = 1
aR:
	if fm != 0 {
		goto aS
	}
aT:
	jD = m.G1
	if jD == 0 {
		goto aU
	}
	cO = cN
aV:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(e == 13) != 0 {
		goto aW
	}
	Y = ay
aX:
	jI = m.G1
	if jI == 0 {
		goto aY
	}
	cQ = cO
aZ:
	jM = m.G1
	if jM == 0 {
		goto a0
	}
	cR = aS
a1:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 14) != 0 {
		goto a2
	}
a3:
	cS = cR
h:
	jQ = m.G1
	if jQ == 0 {
		goto a4
	}
	by = cS
	a6 = cQ
a5:
	jS = m.G1
	if jS == 0 {
		goto a6
	}
	bz = by
a7:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 15) != 0 {
		goto a8
	}
	cT = bz
a9:
	jX = m.G1
	if jX == 0 {
		aX = cT
		ad = x
		aA = a6
		ae = Y
		ao = U
		ap = V
		goto c
	}
	ft = cT
ba:
	jY = m.G1
	if jY == 0 {
		goto bb
	}
	cV = ft
	cW = x
	cX = a6
	cY = Y
	cZ = U
	c0 = V
bc:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 16) != 0 {
		goto bd
	}
be:
	j3 = m.G1
	if j3 == 0 {
		goto bf
	}
	fw = cV
	c1 = cW
	bB = cX
	c2 = cY
	c3 = cZ
	c4 = c0
bg:
	j4 = m.G1
	if j4 == 0 {
		goto bh
	}
	fx = fw
bi:
	c5 = fx
	az = c1
	c6 = bB
	an = c2
	fy = c3
	a7 = c4
bj:
	j6 = m.G1
	if j6 == 0 {
		goto bk
	}
	aU = c5
	aV = c6
	bC = fy
bl:
	j7 = m.G1
	if a7 != 0 {
		goto bm
	}
	fD = 1
bn:
	if fD == 0 {
		bE = aU
		a8 = bC
		a9 = a7
		goto i
	}
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(e == 17) != 0 {
		goto bo
	}
bp:
	ka = m.G1
	if ka == 0 {
		goto bq
	}
	fG = aU
	fH = bC
	fI = a7
br:
	bE = fG
	a8 = fH
	a9 = fI
i:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(e == 18) != 0 {
		goto bs
	}
	c9 = bE
bt:
	kf = m.G1
	if kf == 0 {
		fT = c9
		aq = az
		ar = aV
		ag = an
		as = a8
		at = a9
		goto bu
	}
	aX = c9
	ad = az
	aA = aV
	ae = an
	ao = a8
	ap = a9
c:
	kg = m.G1
	if kg == 0 {
		goto bv
	}
	bF = aX
bw:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(e == 19) != 0 {
		goto bx
	}
	af = aA
by:
	kl = m.G1
	if kl == 0 {
		goto bz
	}
	ba = bF
	bG = ao
bA:
	kn = m.G1
	if ba != 0 {
		goto bB
	}
	fL = 1
bC:
	if fL != 0 {
		goto bD
	}
	bH = ba
bE:
	ks = m.G1
	if ks == 0 {
		goto bF
	}
	fQ = bH
	fR = bG
	fS = ap
bG:
	fT = fQ
	aq = ad
	ar = af
	ag = ae
	as = fR
	at = fS
bu:
	kt = m.G1
	if kt == 0 {
		goto bH
	}
	fY = fT
	ah = A
bI:
	ku = m.G1
	if ku == 0 {
		goto bJ
	}
	dd = fY
bK:
	kw = m.G1
	if base.B2i32(kw == 0)|base.B2i32(e == 21) != 0 {
		goto bL
	}
	bI = dd
bM:
	kz = m.G1
	if kz == 0 {
		goto bN
	}
	bc = ag
bO:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(e == 22) != 0 {
		goto bP
	}
	de = bI
bQ:
	kE = m.G1
	if kE == 0 {
		ab = c
		aB = B
		bd = de
		be = aq
		aC = ar
		aD = bc
		aE = ah
		aF = as
		ai = y
		aG = at
		aH = z
		aj = I
		aI = C
		aJ = w
		aK = J
		goto f
	}
	f0 = c
	df = B
	dg = de
	dh = aq
	di = ar
	dj = bc
	dk = ah
	dl = as
	dm = y
	dn = at
	do = z
	dp = I
	dq = C
	dr = w
	ds = J
bR:
	kF = m.G1
	if kF == 0 {
		goto bS
	}
	bJ = f0
bT:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 23) != 0 {
		goto bU
	}
bV:
	kJ = m.G1
	if kJ == 0 {
		goto bW
	}
	dt = bJ
	bK = df
	bL = dg
	bM = dh
	bN = di
	bO = dj
	bP = dk
	bQ = dl
	bR = dm
	bS = dn
	bT = do
	bU = dp
	bV = dq
	bW = dr
	bX = ds
j:
	kK = m.G1
	if kK == 0 {
		goto bX
	}
	bY = dt
bY:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(e == 24) != 0 {
		goto bZ
	}
b0:
	kO = m.G1
	if kO == 0 {
		goto b1
	}
	f1 = bY
	du = bK
	dv = bL
	dw = bM
	dx = bN
	dy = bO
	dz = bP
	dA = bQ
	dB = bR
	dC = bS
	dD = bT
	dE = bU
	dF = bV
	dG = bW
	dH = bX
b2:
	kP = m.G1
	if kP == 0 {
		goto b3
	}
	bZ = f1
b4:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(e == 25) != 0 {
		goto b5
	}
b6:
	kT = m.G1
	if kT == 0 {
		goto b7
	}
	b0 = bZ
	b1 = du
	dI = dv
	b2 = dw
	b3 = dx
	b4 = dy
	aY = dz
	b5 = dA
	aZ = dB
	b6 = dC
	b7 = dD
	b8 = dE
	b9 = dF
	ca = dG
	cb = dH
k:
	kU = m.G1
	if kU == 0 {
		goto b8
	}
	f3 = dI
b9:
	dJ = b0
	dK = b1
	dL = f3
	dM = b2
	dN = b3
	dO = b4
	dP = aY
	dQ = b5
	dR = aZ
	dS = b6
	dT = b7
	dU = b8
	dV = b9
	dW = ca
	dX = cb
ca:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(e == 26) != 0 {
		goto cb
	}
cc:
	kX = m.G1
	if kX == 0 {
		goto cd
	}
	ab = dJ
	aB = dK
	bd = dL
	be = dM
	aC = dN
	aD = dO
	aE = dP
	aF = dQ
	ai = dR
	aG = dS
	aH = dT
	aj = dU
	aI = dV
	aJ = dW
	aK = dX
f:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(e == 27) != 0 {
		goto ce
	}
cf:
	k0 = m.G1
	if k0 == 0 {
		goto cg
	}
	bf = bd
	bg = be
ch:
	k2 = m.G1
	if k2 == 0 {
		goto ci
	}
	cc = aB
cj:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 28) != 0 {
		goto ck
	}
	cf = bf
cl:
	lD = m.G1
	if lD == 0 {
		goto cm
	}
	cg = cc
cn:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(e == 29) != 0 {
		goto co
	}
cp:
	gl = cg
	gm = cf
cq:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(e == 30) != 0 {
		goto cr
	}
cs:
	d5 = ab
l:
	lJ = m.G1
	if lJ == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + -64
	gu = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(L)))
	gw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gz = *(*int32)(unsafe.Add(a, uint32(L)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(L)+24))
	gB = *(*int32)(unsafe.Add(a, uint32(L)+28))
	gC = *(*int32)(unsafe.Add(a, uint32(L)+32))
	gD = *(*int32)(unsafe.Add(a, uint32(L)+36))
	gE = *(*int32)(unsafe.Add(a, uint32(L)+40))
	gF = *(*int32)(unsafe.Add(a, uint32(L)+44))
	gG = *(*int32)(unsafe.Add(a, uint32(L)+48))
	gH = *(*int32)(unsafe.Add(a, uint32(L)+52))
	gI = *(*int32)(unsafe.Add(a, uint32(L)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(L)+60))
	gK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Q = gv
	d = gK
	d6 = gw
	d7 = gx
	D = gy
	ak = gz
	R = gA
	E = gB
	d8 = gC
	S = gD
	F = gE
	N = gF
	K = gG
	G = gH
	al = gI
	H = gJ
	goto x
a:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = v
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+60)) = u
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - -64
	m.StepsLeft = b
	return 0
y:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	e = gR
	goto z
A:
	gT = m.G0
	d9 = gT - 16
	m.G0 = d9
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	a0 = ea&31 - 2
	bh = ea
	W = d9
	goto B
C:
	switch a0 {
	case 0, 26:
	case 1:
		cj = Q
		eh = a0
		a1 = bh
		goto H
	default:
		c = Q
		a2 = a0
		aN = bh
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	gV = base.B2i32(Z == d)
	if Z == d {
		f1 = Q
		du = d
		dv = gV
		dw = Z
		dx = D
		dy = ak
		dz = R
		dA = E
		dB = S
		dC = F
		dD = N
		dE = K
		dF = G
		dG = al
		dH = H
		goto b2
	}
	gW = base.B2i32(Q == Z)
	if Q == Z {
		dt = Q
		bK = d
		bL = gW
		bM = Z
		bN = D
		bO = ak
		bP = R
		bQ = E
		bR = S
		bS = F
		bT = N
		bU = K
		bV = G
		bW = al
		bX = H
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if eb != 0 {
		dt = Q
		bK = d
		bL = eb
		bM = Z
		bN = D
		bO = ak
		bP = R
		bQ = E
		bR = S
		bS = F
		bT = N
		bU = K
		bV = G
		bW = al
		bX = H
		goto j
	}
	gX = base.B2i32(d == 0)
	if d == 0 {
		c = Q
		a2 = gX
		aN = Z
		goto d
	}
	ec = d & 3
	if ec != 0 {
		c = Q
		a2 = ec
		aN = Z
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	ee = base.B2i32(ed&8223 != 8194)
	if ed&8223 != 8194 {
		c = Q
		a2 = ee
		aN = Z
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = gY
	ch = ee
	ci = Z
	goto D
E:
	eg = 0
	m.StepsLeft = b - 1
	Fn2311(m, bi, 16796667, eg)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		f = bi
		g = d
		h = ch
		i = ci
		j = D
		k = ak
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = al
		u = H
		v = eg
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ei = base.B2i32(a1&8192 == 0)
	if a1&8192 == 0 {
		f0 = cj
		df = d
		dg = ei
		dh = a1
		di = D
		dj = ak
		dk = R
		dl = E
		dm = S
		dn = F
		do = N
		dp = K
		dq = G
		dr = al
		ds = H
		goto bR
	}
	ej = ei
	goto J
K:
	g4 = base.B2i32(c == d)
	if c == d {
		d5 = c
		goto l
	}
	ck = g4
	goto L
M:
	m.StepsLeft = b - 1
	g6 = Fn4046(m, c, d)
	a = m.M
	b = m.StepsLeft
	ek = 1
	g7 = m.G1
	if g7 == ek {
		f = c
		g = d
		h = ck
		i = aN
		j = D
		k = ak
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = al
		u = H
		v = ek
		goto a
	}
	el = g6
	goto N
O:
	em = 75
	en = c + em
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	eo = 2
	ha = g9 | eo
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(ha)
	ep = d + em
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	hc = hb | eo
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(hc)
	cl = 0
	eq = base.B2i32(c&3 != cl)
	er = eq | base.B2i32(c == cl)
	if er == cl {
		goto cu
	}
	switch c {
	case 0:
		a3 = 18598476
		goto e
	default:
	case 2:
		goto cv
	case 6:
		goto cw
	}
	if c&1 != 0 {
		goto cx
	}
	es = 18599684
cy:
	a3 = es
e:
	et = *(*int32)(unsafe.Add(a, uint32(a3)))
	cm = base.B2i32(et == 0)
	aO = et
	am = eq
	w = er
	goto P
cu:
	a3 = c + 4
	goto e
cw:
	a3 = 18598472
	goto e
cv:
	a3 = 18598468
	goto e
cx:
	es = 18598396
	goto cy
Q:
	if cm != 0 {
		goto m
	}
	if aO&3 != 0 {
		goto m
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aO)))
	he = base.B2i32(eu&8223 == 8194)
	if eu&8223 == 8194 {
		aP = he
		aQ = aO
		goto b
	}
m:
	bj = c + 4
	goto R
S:
	m.StepsLeft = b - 1
	hg = Fn1667(m, d, 10)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		f = c
		g = d
		h = bj
		i = aO
		j = D
		k = am
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 2
		goto a
	}
	ac = hg
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(bj))) = ac
	bk = base.B2i32(ac == 0)
	goto V
W:
	if bk != 0 {
		cp = bk
		T = ac
		goto g
	}
	cn = ac & 3
	if cn != 0 {
		cp = cn
		T = ac
		goto g
	}
	co = cn
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2721(m, c, ac)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = c
		g = d
		h = co
		i = ac
		j = D
		k = am
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 3
		goto a
	}
	goto Z
aa:
	ev = c + 4
	hn = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = ev
	ex = hn
	goto ab
ac:
	hp = base.B2i32(T == 0)
	if T == 0 {
		aP = hp
		aQ = T
		goto b
	}
	ey = T & 3
	if ey != 0 {
		aP = ey
		aQ = T
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	hq = base.B2i32(ez&8223 != 8194)
	if ez&8223 != 8194 {
		aP = hq
		aQ = T
		goto b
	}
	cq = T - -64
	*(*int32)(unsafe.Add(a, uint32(cq))) = c
	if w != 0 {
		aP = cq
		aQ = T
		goto b
	}
	cr = cq
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2721(m, T, c)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		f = c
		g = d
		h = cr
		i = T
		j = D
		k = am
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 4
		goto a
	}
	goto af
ag:
	eA = c - -64
	if d == 0 {
		goto n
	}
	if d&3 != 0 {
		goto n
	}
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if hu&8223 == 8194 {
		cs = 0
		goto cz
	}
n:
	hv = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	cs = hv
cz:
	*(*int32)(unsafe.Add(a, uint32(eA))) = cs
	ct = eA
	cu = cs
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1668(m, c, d)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		f = c
		g = d
		h = ct
		i = cu
		j = D
		k = am
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 5
		goto a
	}
	goto aj
ak:
	eB = d + 12
	hz = *(*int32)(unsafe.Add(a, uint32(eB)))
	bl = base.B2i32(hz == 0)
	aa = eB
	goto al
am:
	if bl != 0 {
		eS = bl
		ax = am
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d
	bm = c + 12
	goto an
ao:
	bn = 0
	hC = m.G1
	if hC == 2 {
		goto cA
	}
	av = bn
	cw = bn
	cx = bn
cB:
	hK = m.G1
	if hK == 2 {
		goto cC
	}
	cy = bn
cD:
	hR = m.G1
	eC = 0
	if base.B2i32(hR == eC)|base.B2i32(cy == eC) != 0 {
		goto cE
	}
	aw = cx
cF:
	hU = m.G1
	if hU == 0 {
		goto cG
	}
	cz = cw
cH:
	hV = m.G1
	if hV == 0 {
		goto cI
	}
	bo = av
	eK = cz
cJ:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(cy == 1) != 0 {
		goto cK
	}
	eM = bo
cL:
	hZ = m.G1
	if hZ == 0 {
		goto cM
	}
o:
	h0 = m.G1
	if h0 == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ia = m.G1
	if ia == 1 {
		f = c
		g = d
		h = bm
		i = aa
		j = D
		k = am
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 6
		goto a
	}
	cC = eR
	goto ap
cA:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 12
	hG = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(cv)))
	hI = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	av = hH
	cw = hI
	cx = hJ
	goto cB
q:
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = eQ
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 4
	h6 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eN
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eP
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 12
	eR = 0
	goto p
cC:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	cy = hQ
	goto cD
cE:
	m.StepsLeft = b - 1
	hS = Fn2731(m, 16)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		eN = av
		eO = cw
		eP = cx
		eQ = 0
		goto q
	}
	aw = hS
	goto cF
cG:
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = gn
	*(*int64)(unsafe.Add(a, uint32(aw))) = gn
	cz = base.B2i32(av <= 0)
	goto cH
cI:
	if cz != 0 {
		goto o
	}
	cA = 2
	eD = int32(uint32(av) >> 3)
	eE = eD | int32(uint32(int32(uint32(av)>>(uint(cA)%32))|av|eD)>>(uint(cA)%32))
	eF = 4
	eG = eE | int32(uint32(eE)>>(uint(eF)%32))
	eH = eG | int32(uint32(eG)>>8)
	eI = int32(uint32(eH) >> 16)
	eJ = (eH|eI)<<(uint(cA)%32) + eF
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	bo = eJ
	eK = eI
	goto cJ
cK:
	m.StepsLeft = b - 1
	hX = Fn2663(m, bo, 8)
	a = m.M
	b = m.StepsLeft
	eL = 1
	hY = m.G1
	if hY == eL {
		eN = bo
		eO = eK
		eP = aw
		eQ = eL
		goto q
	}
	eM = hX
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = eM
	goto o
cN:
	eR = aw
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cC
	ic = *(*int32)(unsafe.Add(a, uint32(aa)))
	bp = ic
	bq = W + 8
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5615(m, bp, 1125, bq)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		f = c
		g = d
		h = bp
		i = aa
		j = D
		k = bq
		l = R
		n = E
		o = S
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 7
		goto a
	}
	goto at
av:
	ih = *(*int32)(unsafe.Add(a, uint32(d+8)))
	eT = *(*int32)(unsafe.Add(a, uint32(d+56)))
	aR = base.B2i32(eT != d)
	X = ih
	y = eT
	goto aw
ax:
	eU = ii
	goto ay
az:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 8) != 0 {
		goto cO
	}
	eV = d
cP:
	im = m.G1
	if im == 0 {
		d5 = c
		goto l
	}
	B = eV
	goto aA
cO:
	m.StepsLeft = b - 1
	ik = Fn1662(m, c, X)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		f = c
		g = d
		h = aR
		i = aa
		j = D
		k = ax
		l = X
		n = E
		o = y
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 8
		goto a
	}
	eV = ik
	goto cP
aB:
	eW = 2
	io = m.G1
	if io == eW {
		goto cQ
	}
	br = eW
cR:
	iv = m.G1
	iw = m.G1
	if iw == 2 {
		goto cS
	}
	eX = 0
cT:
	if base.B2i32(iv == 0)|base.B2i32(eX == 0) != 0 {
		goto cU
	}
	eZ = br
cV:
	iF = m.G1
	if iF == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iQ = m.G1
	if iQ == 1 {
		f = c
		g = B
		h = aR
		i = aa
		j = D
		k = ax
		l = X
		n = E
		o = y
		p = F
		q = N
		r = K
		s = G
		t = w
		u = H
		v = 9
		goto a
	}
	z = e1
	goto aC
cQ:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	br = iu
	goto cR
cX:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = eY
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	e0 = 4
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + e0
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = br
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + e0
	e1 = 0
	goto r
cS:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 4
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	eX = iC
	goto cT
cU:
	eY = 0
	m.StepsLeft = b - 1
	iD = Fn1386(m, eY, br)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		goto cX
	}
	eZ = iD
	goto cV
cW:
	e1 = eZ
	goto r
aD:
	m.StepsLeft = b - 1
	iS = Fn1670(m, c)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		f = c
		g = B
		h = aR
		i = aa
		j = D
		k = ax
		l = X
		n = E
		o = y
		p = F
		q = z
		r = K
		s = G
		t = w
		u = H
		v = 10
		goto a
	}
	e2 = iS
	goto aE
aF:
	cD = *(*int32)(unsafe.Add(a, uint32(c+56)))
	iV = base.B2i32(X == 0)
	if X == 0 {
		b0 = c
		b1 = B
		dI = iV
		b2 = aa
		b3 = D
		b4 = ax
		aY = X
		b5 = E
		aZ = y
		b6 = F
		b7 = z
		b8 = cD
		b9 = G
		ca = w
		cb = H
		goto k
	}
	e3 = base.B2i32(X == y)
	if X == y {
		b0 = c
		b1 = B
		dI = e3
		b2 = aa
		b3 = D
		b4 = ax
		aY = X
		b5 = E
		aZ = y
		b6 = F
		b7 = z
		b8 = cD
		b9 = G
		ca = w
		cb = H
		goto k
	}
	e4 = e3
	e5 = c
	I = cD
	C = z + 8
	J = z + 4
	goto aG
aI:
	iX = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = base.B2i32(iX&31 != 28)
	goto aJ
aK:
	if bu != 0 {
		cV = bu
		cW = cE
		cX = bs
		cY = ay
		cZ = cF
		c0 = bt
		goto bc
	}
	e7 = A + 4
	iZ = *(*int32)(unsafe.Add(a, uint32(e7)))
	i0 = *(*int32)(unsafe.Add(a, _consts[20]))
	bv = i0
	bw = iZ
	U = e7
	goto aL
aM:
	e8 = 0
	i2 = m.G1
	if i2 == 2 {
		goto cY
	}
	cG = bv
	cH = bw
	cI = 28
	cJ = 80
	e9 = e8
cZ:
	jc = m.G1
	if jc == 2 {
		goto c0
	}
	fa = e8
c1:
	jj = m.G1
	if jj == 0 {
		goto c2
	}
	cL = cG
	cM = e9
c3:
	jl = m.G1
	fe = 0
	if base.B2i32(jl == fe)|base.B2i32(fa == fe) != 0 {
		goto c4
	}
	fg = cL
c5:
	jo = m.G1
	if jo == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	jy = m.G1
	if jy == 1 {
		f = c
		g = B
		h = bv
		i = bw
		j = bs
		k = ay
		l = A
		n = U
		o = y
		p = bt
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 11
		goto a
	}
	x = fh
	goto aN
cY:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 20
	i6 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	i8 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	cG = i7
	cH = i8
	cI = i9
	cJ = ja
	e9 = jb
	goto cZ
c7:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = bx
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = cL
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = cM
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	fh = 0
	goto s
c0:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	fa = ji
	goto c1
c2:
	cK = *(*int32)(unsafe.Add(a, uint32(cG+28)))
	if cK != 0 {
		goto c8
	}
	fc = cK
	fd = 0
c9:
	cL = fc
	cM = fd
	goto c3
c8:
	fb = cK + 12
	jk = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = fb
	fd = jk
	goto c9
c4:
	bx = 0
	ff = 1
	m.StepsLeft = b - 1
	jm = Fn2660(m, cM, cH, cI, bx, bx, bx, ff, cJ)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == ff {
		goto c7
	}
	fg = jm
	goto c5
c6:
	fh = fg
	goto s
aO:
	fi = x + 56
	au = 0
	*(*int64)(unsafe.Add(a, uint32(fi))) = au
	*(*int64)(unsafe.Add(a, uint32(x+72))) = au
	fj = x - -64
	*(*int64)(unsafe.Add(a, uint32(fj))) = au
	*(*int64)(unsafe.Add(a, uint32(x+48))) = au
	*(*int64)(unsafe.Add(a, uint32(x+40))) = au
	*(*int64)(unsafe.Add(a, uint32(x+32))) = au
	*(*int64)(unsafe.Add(a, uint32(x+24))) = au
	*(*int64)(unsafe.Add(a, uint32(x+16))) = au
	*(*int32)(unsafe.Add(a, uint32(fi))) = x
	fk = 0
	fl = base.B2i32(x == fk)
	aS = fj
	cN = fl
	V = fl | base.B2i32(x&3 != fk)
	goto aP
aQ:
	fm = jA
	goto aR
aS:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(e == 12) != 0 {
		goto da
	}
db:
	goto aT
da:
	m.StepsLeft = b - 1
	Fn2721(m, x, x)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		f = c
		g = B
		h = aS
		i = x
		j = cN
		k = ay
		l = A
		n = U
		o = y
		p = V
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 12
		goto a
	}
	goto db
aU:
	*(*int64)(unsafe.Add(a, uint32(x+60))) = 2
	fn = 12
	fo = x + fn
	jE = *(*int32)(unsafe.Add(a, uint32(A+fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jE
	cO = fo
	goto aV
aW:
	m.StepsLeft = b - 1
	jG = Fn1662(m, ay, x)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		f = c
		g = B
		h = aS
		i = x
		j = cO
		k = ay
		l = A
		n = U
		o = y
		p = V
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 13
		goto a
	}
	Y = jG
	goto aX
aY:
	fp = 20
	jJ = *(*int32)(unsafe.Add(a, uint32(A+fp)))
	*(*int32)(unsafe.Add(a, uint32(x+fp))) = jJ
	if A&3 == 0 {
		goto dc
	}
dd:
	jL = *(*int32)(unsafe.Add(a, uint32(A - -64)))
	cP = jL
de:
	*(*int32)(unsafe.Add(a, uint32(aS))) = cP
	cQ = cP
	goto aZ
dc:
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if jK&8223 == 8194 {
		cP = 0
		goto de
	}
	goto dd
a0:
	if w != 0 {
		cS = aS
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	jN = base.B2i32(fq&31 != 2)
	if fq&31 != 2 {
		cS = jN
		goto h
	}
	fr = x + 68
	*(*int32)(unsafe.Add(a, uint32(fr))) = c
	cR = fr
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2721(m, Y, c)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		f = c
		g = B
		h = cR
		i = x
		j = cQ
		k = Y
		l = A
		n = U
		o = y
		p = V
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 14
		goto a
	}
	goto a3
a4:
	fs = A + 56
	jR = *(*int32)(unsafe.Add(a, uint32(fs)))
	by = base.B2i32(A == jR)
	a6 = fs
	goto a5
a6:
	if by != 0 {
		ft = by
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = Y
	jT = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = jT
	bz = W + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	jV = Fn1402(m, z, bz, 2)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		f = c
		g = B
		h = bz
		i = x
		j = a6
		k = Y
		l = A
		n = U
		o = y
		p = V
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 15
		goto a
	}
	cT = jV
	goto a9
bb:
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	if fu&8192 == 0 {
		goto df
	}
	bA = int32(uint32(fu)>>15) & 127
	fv = base.B2i32(1 < uint32(bA))
	if 1 < uint32(bA) {
		fw = fv
		c1 = x
		bB = bA
		c2 = Y
		c3 = U
		c4 = V
		goto bg
	}
	aX = fv
	ad = x
	aA = bA
	ae = Y
	ao = U
	ap = V
	goto c
df:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	jZ = base.B2i32(aT <= 1)
	if aT <= 1 {
		aX = jZ
		ad = x
		aA = aT
		ae = Y
		ao = U
		ap = V
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(z+16)))
	j0 = *(*int32)(unsafe.Add(a, uint32(cU+aT<<2-4)))
	if A == j0 {
		c5 = cU
		az = x
		c6 = aT
		an = Y
		fy = U
		a7 = V
		goto bj
	}
	aX = cU
	ad = x
	aA = aT
	ae = Y
	ao = U
	ap = V
	goto c
bd:
	m.StepsLeft = b - 1
	Fn2330(m, 16825852, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		f = c
		g = B
		h = cV
		i = cW
		j = cX
		k = cY
		l = A
		n = cZ
		o = y
		p = c0
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 16
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	j5 = *(*int32)(unsafe.Add(a, uint32(J+bB<<2)))
	if A != j5 {
		aX = C
		ad = c1
		aA = bB
		ae = c2
		ao = c3
		ap = c4
		goto c
	}
	fx = C
	goto bi
bk:
	fz = 2
	fA = c6 - fz
	fB = *(*int32)(unsafe.Add(a, uint32(fA<<(uint(fz)%32)+c5)))
	fC = fB + 56
	*(*int32)(unsafe.Add(a, uint32(fC))) = an
	aU = fB
	aV = fA
	bC = fC
	goto bl
bm:
	fD = j7
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn2721(m, aU, an)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		f = c
		g = B
		h = aU
		i = az
		j = aV
		k = an
		l = A
		n = bC
		o = y
		p = a7
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 17
		goto a
	}
	goto bp
bq:
	c7 = *(*int32)(unsafe.Add(a, uint32(az)))
	fE = base.B2i32(aU != an) & base.B2i32(c7&31 != 27)
	if fE != 0 {
		goto dg
	}
	aW = c7
dh:
	bD = aW & 31
	if fE == 0 {
		goto di
	}
dj:
	fF = aW | 32768
	if bD != 27 {
		goto dk
	}
	c8 = aW
dl:
	*(*int32)(unsafe.Add(a, uint32(az))) = c8
	fG = c8
	fH = aW
	fI = fF
	goto br
dg:
	aW = c7 | 4096
	goto dh
di:
	kb = base.B2i32(bD == 27)
	if bD == 27 {
		bE = bD
		a8 = aW
		a9 = kb
		goto i
	}
	goto dj
dk:
	c8 = fF
	goto dl
bs:
	m.StepsLeft = b - 1
	kd = Fn1419(m, z, aV)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		f = c
		g = B
		h = bE
		i = az
		j = aV
		k = an
		l = A
		n = a8
		o = y
		p = a9
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 18
		goto a
	}
	c9 = kd
	goto bt
bv:
	kh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bF = kh
	goto bw
bx:
	fJ = 1
	m.StepsLeft = b - 1
	kj = Fn2663(m, fJ, 12)
	a = m.M
	b = m.StepsLeft
	kk = m.G1
	if kk == fJ {
		f = c
		g = B
		h = bF
		i = ad
		j = aA
		k = ae
		l = A
		n = ao
		o = y
		p = ap
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 19
		goto a
	}
	af = kj
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	fK = bF + 44
	km = *(*int32)(unsafe.Add(a, uint32(fK)))
	ba = km
	bG = fK
	goto bA
bB:
	fL = kn
	goto bC
bD:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 20) != 0 {
		goto dm
	}
	da = ba
dn:
	kr = m.G1
	if kr == 0 {
		goto do
	}
dp:
	bH = da
	goto bE
dm:
	fM = 1
	m.StepsLeft = b - 1
	kp = Fn2663(m, fM, 12)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == fM {
		f = c
		g = B
		h = ba
		i = ad
		j = af
		k = ae
		l = A
		n = bG
		o = y
		p = ap
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 20
		goto a
	}
	da = kp
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(bG))) = da
	goto dp
bF:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bH
	db = bH + 4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = dc
	fN = 0
	fO = base.B2i32(dc == fN)
	if fO == fN {
		goto dq
	}
dr:
	fP = ad + 52
	*(*int32)(unsafe.Add(a, uint32(fP))) = af
	*(*int32)(unsafe.Add(a, uint32(db))) = af
	fQ = fP
	fR = db
	fS = fO
	goto bG
dq:
	*(*int32)(unsafe.Add(a, uint32(dc+8))) = af
	goto dr
bH:
	bb = *(*int32)(unsafe.Add(a, uint32(A+8)))
	fU = 0
	fV = base.B2i32(bb == fU)
	if fV == fU {
		goto ds
	}
	fX = fV
dt:
	fY = fX
	ah = bb
	goto bI
ds:
	fW = base.B2i32(bb != y)
	if bb != y {
		e6 = fW
		cE = aq
		bs = ar
		ay = ag
		A = bb
		cF = as
		bt = at
		goto aH
	}
	fX = fW
	goto dt
bJ:
	kv = base.B2i32(ah != y)
	if ah != y {
		dJ = c
		dK = B
		dL = kv
		dM = aq
		dN = ar
		dO = ag
		dP = ah
		dQ = as
		dR = y
		dS = at
		dT = z
		dU = I
		dV = C
		dW = w
		dX = J
		goto ca
	}
	fZ = base.B2i32(ag == 0)
	if ag == 0 {
		ab = c
		aB = B
		bd = fZ
		be = aq
		aC = ar
		aD = ag
		aE = ah
		aF = as
		ai = y
		aG = at
		aH = z
		aj = I
		aI = C
		aJ = w
		aK = J
		goto f
	}
	dd = fZ
	goto bK
bL:
	m.StepsLeft = b - 1
	kx = Fn1662(m, ag, I)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		f = c
		g = B
		h = dd
		i = aq
		j = ar
		k = ag
		l = ah
		n = as
		o = y
		p = at
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 21
		goto a
	}
	bI = kx
	goto bM
bN:
	kA = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bc = kA
	goto bO
bP:
	m.StepsLeft = b - 1
	kC = Fn1662(m, bI, bc)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		f = c
		g = B
		h = bI
		i = aq
		j = ar
		k = bc
		l = ah
		n = as
		o = y
		p = at
		q = z
		r = I
		s = C
		t = w
		u = J
		v = 22
		goto a
	}
	de = kC
	goto bQ
bS:
	kG = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = kG
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2311(m, bJ, 16853044, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = bJ
		g = df
		h = dg
		i = dh
		j = di
		k = dj
		l = dk
		n = dl
		o = dm
		p = dn
		q = do
		r = dp
		s = dq
		t = dr
		u = ds
		v = 23
		goto a
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	kL = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = kL
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2311(m, bY, 16797035, 0)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		f = bY
		g = bK
		h = bL
		i = bM
		j = bN
		k = bO
		l = bP
		n = bQ
		o = bR
		p = bS
		q = bT
		r = bU
		s = bV
		t = bW
		u = bX
		v = 24
		goto a
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	kQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = kQ
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn2311(m, bZ, 16796503, 0)
	a = m.M
	b = m.StepsLeft
	kS = m.G1
	if kS == 1 {
		f = bZ
		g = du
		h = dv
		i = dw
		j = dx
		k = dy
		l = dz
		n = dA
		o = dB
		p = dC
		q = dD
		r = dE
		s = dF
		t = dG
		u = dH
		v = 25
		goto a
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	f2 = base.B2i32(aY == aZ)
	if aY == aZ {
		ab = b0
		aB = b1
		bd = f2
		be = b2
		aC = b3
		aD = b4
		aE = aY
		aF = b5
		ai = aZ
		aG = b6
		aH = b7
		aj = b8
		aI = b9
		aJ = ca
		aK = cb
		goto f
	}
	f3 = f2
	goto b9
cb:
	m.StepsLeft = b - 1
	Fn2330(m, 16825816, 0)
	a = m.M
	b = m.StepsLeft
	kW = m.G1
	if kW == 1 {
		f = dJ
		g = dK
		h = dL
		i = dM
		j = dN
		k = dO
		l = dP
		n = dQ
		o = dR
		p = dS
		q = dT
		r = dU
		s = dV
		t = dW
		u = dX
		v = 26
		goto a
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	m.StepsLeft = b - 1
	Fn1668(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
		f = ab
		g = aB
		h = bd
		i = be
		j = aC
		k = aD
		l = aE
		n = aF
		o = ai
		p = aG
		q = aH
		r = aj
		s = aI
		t = aJ
		u = aK
		v = 27
		goto a
	}
	goto cf
cg:
	f4 = ai + 12
	k1 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bf = base.B2i32(k1 == 0)
	bg = f4
	goto ch
ci:
	if bf != 0 {
		gl = aB
		gm = bf
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ab
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aB
	cc = aj + 12
	goto cj
ck:
	cd = 0
	k4 = m.G1
	if k4 == 2 {
		goto du
	}
	aL = cd
	dZ = cd
	d0 = cd
dv:
	lc = m.G1
	if lc == 2 {
		goto dw
	}
	d1 = cd
dx:
	lj = m.G1
	f5 = 0
	if base.B2i32(lj == f5)|base.B2i32(d1 == f5) != 0 {
		goto dy
	}
	aM = d0
dz:
	lm = m.G1
	if lm == 0 {
		goto dA
	}
	d2 = dZ
dB:
	ln = m.G1
	if ln == 0 {
		goto dC
	}
	ce = aL
	gd = d2
dD:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(d1 == 1) != 0 {
		goto dE
	}
	gf = ce
dF:
	lr = m.G1
	if lr == 0 {
		goto dG
	}
t:
	ls = m.G1
	if ls == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lC = m.G1
	if lC == 1 {
		f = ab
		g = cc
		h = bf
		i = bg
		j = aC
		k = aD
		l = aE
		n = aF
		o = ai
		p = aG
		q = aH
		r = aj
		s = aI
		t = aJ
		u = aK
		v = 28
		goto a
	}
	cf = gk
	goto cl
du:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 12
	k8 = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	la = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	aL = k9
	dZ = la
	d0 = lb
	goto dv
v:
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = gj
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx + 4
	ly = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = gg
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(d4)+8)) = gi
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 12
	gk = 0
	goto u
dw:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 4
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	d1 = li
	goto dx
dy:
	m.StepsLeft = b - 1
	lk = Fn2731(m, 16)
	a = m.M
	b = m.StepsLeft
	ll = m.G1
	if ll == 1 {
		gg = aL
		gh = dZ
		gi = d0
		gj = 0
		goto v
	}
	aM = lk
	goto dz
dA:
	gp = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = gp
	*(*int64)(unsafe.Add(a, uint32(aM))) = gp
	d2 = base.B2i32(aL <= 0)
	goto dB
dC:
	if d2 != 0 {
		goto t
	}
	d3 = 2
	f6 = int32(uint32(aL) >> 3)
	f7 = f6 | int32(uint32(int32(uint32(aL)>>(uint(d3)%32))|aL|f6)>>(uint(d3)%32))
	f8 = 4
	f9 = f7 | int32(uint32(f7)>>(uint(f8)%32))
	ga = f9 | int32(uint32(f9)>>8)
	gb = int32(uint32(ga) >> 16)
	gc = (ga|gb)<<(uint(d3)%32) + f8
	*(*int32)(unsafe.Add(a, uint32(aM))) = gc
	ce = gc
	gd = gb
	goto dD
dE:
	m.StepsLeft = b - 1
	lp = Fn2663(m, ce, 8)
	a = m.M
	b = m.StepsLeft
	ge = 1
	lq = m.G1
	if lq == ge {
		gg = ce
		gh = gd
		gi = aM
		gj = ge
		goto v
	}
	gf = lp
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = gf
	goto t
dH:
	gk = aM
	goto u
cm:
	*(*int32)(unsafe.Add(a, uint32(cc))) = cf
	lE = *(*int32)(unsafe.Add(a, uint32(bg)))
	cg = lE
	goto cn
co:
	m.StepsLeft = b - 1
	Fn5615(m, cg, 1125, W)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		f = ab
		g = cg
		h = cf
		i = bg
		j = aC
		k = aD
		l = aE
		n = aF
		o = ai
		p = aG
		q = aH
		r = aj
		s = aI
		t = aJ
		u = aK
		v = 29
		goto a
	}
	goto cp
cr:
	m.StepsLeft = b - 1
	Fn1663(m, ab)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		f = ab
		g = gl
		h = gm
		i = bg
		j = aC
		k = aD
		l = aE
		n = aF
		o = ai
		p = aG
		q = aH
		r = aj
		s = aI
		t = aJ
		u = aK
		v = 30
		goto a
	}
	goto cs
ct:
	m.G0 = W + 16
	m.StepsLeft = b
	return d5
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, hA, hB, hC, hD, hE, E, hF, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var o, p, eB, eC, t, F, x, eD, l, hO, hP, hQ, hR, hS, hT, hU int32
	var c, hV, hW, eE, eF, hX, hY, hZ, h0, cg, h1, eG, h2, ch, h3, eH int32
	var eI, av, G, aw, h4, h5, h6, eJ, eK, h7, h8, a8, h9, eL, ci, cj int32
	var ia, eM, ib, ic, ag, id, eN, eO, N, ck, ie, ig, ih, ii, ij, ik int32
	var eP, il, im, a9, cl, in, io, ip, iq, ir, is, it, iu, eQ, iv, iw int32
	var eR, ix, iy, iz, iA, iB, iC, iD, eS, iE, iF, iG, eT, eU, iH, ax int32
	var iI, iJ, ay, eV, iK, cm, iL, iM, iN, iO, iP, eW, iQ, iR, eX, eY int32
	var iS, iT, iU, iV, iW, iX, iY, cn, iZ, i0, i1, ba, bb, i2, eZ, i3 int32
	var i4, ab, i5, co, i6, i7, e0, i8, i9, ja, e1, e2, e3, jb, jc, jd int32
	var je, jf, jg, e4, jh, ji, jj, e5, jk, az, jl, e6, cp, jm, cq, jn int32
	var jo, jp, jq, jr, cr, js, jt, ju, O, cs, bc, jv, jw, jx, jy, jz int32
	var jA, jB, bd, jC, ct, jD, cu, e7, e8, e9, jE, jF, fa, jG, jH, fb int32
	var jI, jJ, jK, jL, jM, cv, jN, jO, jP, jQ, jR, jS, cw, jT, jU, jV int32
	var fc, jW, fd, fe, cx, v, jX, jY, be, jZ, ff, cy, cz, j0, j1, j2 int32
	var ah, j3, fg, fh, P, cA, j4, j5, j6, j7, j8, j9, fi, ka, kb, bf int32
	var cB, kc, kd, ke, kf, kg, kh, ki, kj, fj, kk, kl, fk, km, kn, ko int32
	var kp, kq, kr, ks, fl, kt, ku, kv, fm, kw, aA, kx, ky, aB, fn, kz int32
	var cC, kA, kB, kC, kD, kE, fo, kF, kG, fp, fq, kH, kI, kJ, kK, kL int32
	var kM, kN, cD, kO, kP, kQ, bg, bh, kR, fr, kS, kT, ac, kU, cE, kV int32
	var kW, fs, kX, kY, kZ, ft, fu, fv, k0, k1, k2, k3, k4, k5, fw, k6 int32
	var k7, k8, fx, k9, aC, la, fy, cF, lb, cG, lc, ld, le, lf, lg, cH int32
	var lh, li, lj, Q, cI, bi, lk, ll, lm, ln, lo, lp, lq, bj, lr, cJ int32
	var ls, cK, fz, fA, fB, lt, lu, fC, lv, lw, fD, lx, ly, lz, lA, lB int32
	var cL, lC, lD, lE, lF, lG, lH, cM, lI, lJ, lK, fE, lL, fF, bk, ai int32
	var B, lM, lN, lO, lP, lQ, lR, fG, lS, lT, bl, cN, lU, lV, lW, lX int32
	var lY, lZ, l2, l3, fH, l4, l5, fI, l6, l7, l8, l9, ma, mb, mc, fJ int32
	var md, me, mf, fK, mg, aj, mh, mi, bm, mj, fL, mk, bn, ml, mm, mn int32
	var mo, mp, cO, mq, mr, ms, fM, fN, cP, mt, mu, mv, mw, mx, my, mz int32
	var bo, mA, mB, mC, bp, bq, mD, fO, mE, mF, r, mG, fP, fQ, br, bs int32
	var mH, cQ, cR, mI, fR, mJ, cS, mK, cT, mL, mM, mN, fS, mO, cU, cV int32
	var cW, cX, mP, mQ, mR, mS, mT, mU, cY, mV, mW, mX, fT, mY, cZ, mZ int32
	var bt, m0, m1, m2, bu, ad, m3, m4, m5, aD, m6, bv, m7, m8, m9, na int32
	var nb, c0, nc, nd, ne, fU, fV, c1, nf, ng, nh, ni, nj, nk, nl, bw int32
	var nm, nn, no, bx, by, np, fW, nq, nr, s, ns, fX, fY, bz, bA, nt int32
	var c2, c3, nu, fZ, nv, c4, nw, c5, nx, ny, nz, f0, nA, c6, c7, c8 int32
	var c9, nB, nC, nD, nE, nF, nG, da, nH, nI, nJ, f1, nK, aE, nL, f2 int32
	var db, dc, dd, de, df, nM, nN, bB, nO, nP, nQ, f3, dg, dh, di, dj int32
	var dk, nR, nS, bC, nT, nU, nV, bD, bE, aF, aG, aH, aI, nW, nX, f4 int32
	var aJ, f5, aK, f6, f7, dl, dm, bF, nY, nZ, n0, ak, C, bG, D, al int32
	var am, n1, f8, bH, dn, do, n2, dp, n3, n4, n5, n6, n7, bI, n8, n9 int32
	var oa, ob, aL, bJ, dq, dr, oc, od, oe, of, og, oh, oi, ds, oj, ok int32
	var f9, ga, ol, om, R, on, gb, oo, aM, dt, op, gc, oq, du, or, os int32
	var dv, ot, dw, ou, gd, dx, ge, gf, gg, gh, ov, ow, ox, oy, oz, oA int32
	var bK, oB, oC, oD, oE, oF, dy, dz, oG, oH, H, bL, an, n, w, q int32
	var oI, oJ, oK, dA, gi, bM, oL, bN, dB, oM, gj, dC, dD, oN, oO, oP int32
	var ao, oQ, gk, gl, bO, bP, oR, dE, oS, oT, oU, oV, oW, dF, oX, oY int32
	var oZ, S, dG, bQ, o0, o1, o2, o3, o4, o5, o6, bR, o7, dH, o8, dI int32
	var gm, gn, gp, o9, pa, gq, pb, pc, gr, pd, pe, pf, pg, ph, dJ, pi int32
	var pj, pk, pl, pm, pn, dK, po, pp, pq, gs, pr, gt, ps, pt, bS, pu int32
	var gu, dL, dM, pv, pw, px, ap, py, gv, gw, aN, aO, pz, dN, pA, pB int32
	var pC, pD, pE, dO, pF, pG, pH, T, dP, bT, pI, pJ, pK, pL, pM, pN int32
	var pO, bU, pP, dQ, pQ, dR, gx, gy, gz, pR, pS, gA, pT, pU, gB, pV int32
	var pW, pX, pY, pZ, dS, p0, p1, p2, p3, p4, p5, dT, p6, p7, p8, gC int32
	var p9, dU, qa, qb, qc, dV, qd, aP, qe, qf, qg, qh, qi, qj, gD, qk int32
	var ql, bV, dW, qm, qn, qo, qp, qq, qr, qs, qt, gE, qu, qv, gF, qw int32
	var qx, qy, qz, qA, qB, qC, gG, qD, qE, qF, gH, qG, U, qH, bW, aQ int32
	var gI, gJ, qI, aR, qJ, qK, aS, dX, gK, bX, V, bY, qL, gL, gM, qM int32
	var qN, qO, bZ, b0, qP, qQ, qR, gN, aT, I, qS, qT, qU, y, qV, gO int32
	var dY, qW, qX, qY, gP, aU, aV, qZ, gQ, z, gR, J, gS, q0, gT, q1 int32
	var b1, ae, q2, q3, q4, u, q5, gU, b2, dZ, d0, q6, d1, q7, q8, q9 int32
	var ra, rb, b3, rc, rd, re, rf, aW, b4, d2, d3, rg, rh, ri, rj, rk int32
	var rl, rm, d4, rn, ro, gV, gW, rp, rq, W, rr, gX, rs, aX, d5, rt int32
	var gY, ru, d6, rv, rw, d7, rx, d8, ry, gZ, d9, g0, g1, g2, g3, rz int32
	var rA, rB, rC, rD, rE, b5, rF, rG, rH, rI, rJ, ea, eb, rK, rL, af int32
	var rM, rN, rO, rP, rQ, rR, aq, g4, g5, g6, g7, aY, aZ, a0, a1, rS int32
	var rT, rU, ec, ed, ee, a2, ef, b6, eg, rV, rW, rX, rY, rZ, r0, ar int32
	var r1, r2, r3, r4, r5, r6, g8, g9, K, ha, hb, b7, r7, r8, r9, sa int32
	var sb, sc, sd, as, se, sf, hc, hd, he, sg, eh, sh, hf, si, ei, sj int32
	var hg, hh, b8, b9, X, a3, sk, ej, hi, sl, ca, ek, sm, hj, hk, hl int32
	var sn, so, Y, sp, cb, sq, el, em, sr, hm, ss, en, st, su, at, sv int32
	var hn, sw, eo, sx, cc, sy, ho, sz, ep, sA, hp, eq, cd, er, sB, ce int32
	var sC, sD, hq, sE, es, et, eu, sF, sG, sH, hr, hs, ht, sI, hu, hv int32
	var sJ, sK, sL, sM, sN, ev, sO, sP, sQ, cf, ew, ex, sR, sS, sT, sU int32
	var sV, sW, sX, ey, sY, hw, sZ, s0, ez, s1, hx, s2, s3, hy, hz, s4 int32
	var s5, s6, s7, s8, s9, eA, ta, tb, tc, td, te, a4, a5, a6, a7, tf int32
	var tg, th, ti, tj, tk, au, tl, tm, tn, to, tp, d, e, f, g, h int32
	var i, j, k, tq, tr, ts, tt, tu, tv, L, tw, tx, ty int32
	var Z, aa, tz int64
	_, _, _ = i7, kW, rT
	A = 0
	hA = m.G1
	if hA == 2 {
		goto Y
	}
	o = l0
	p = l1
	eB = A
	eC = A
	t = A
	F = A
	x = A
	eD = A
	l = A
Z:
	hO = m.G1
	if hO == 2 {
		goto aa
	}
	c = A
ab:
	hV = m.G1
	if hV == 0 {
		goto ac
	}
	av = eB
	G = eC
	aw = eD
ad:
	h4 = m.G1
	if h4 == 0 {
		goto ae
	}
	a8 = av
af:
	h9 = m.G1
	if a8 != 0 {
		goto ag
	}
	eL = 1
ah:
	if eL != 0 {
		goto ai
	}
	N = a8
	ck = G
aj:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(c == 1) != 0 {
		goto ak
	}
	ax = F
al:
	iI = m.G1
	iJ = m.G1
	if iJ != 0 {
		goto am
	}
	ay = base.B2i32(ax != 2)
an:
	if ay != 0 {
		goto ao
	}
	eV = 1
ap:
	if eV != 0 {
		goto aq
	}
	fe = N
	cx = ay
	v = ax
ar:
	jX = m.G1
	if jX == 0 {
		goto as
	}
	be = fe
at:
	jZ = m.G1
	if be != 0 {
		goto au
	}
	ff = 1
av:
	if ff != 0 {
		goto aw
	}
	P = be
	cA = cx
ax:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(c == 5) != 0 {
		goto ay
	}
	aA = x
az:
	kx = m.G1
	ky = m.G1
	if ky != 0 {
		goto aA
	}
	aB = base.B2i32(aA != 2)
aB:
	if aB != 0 {
		goto aC
	}
	fn = 1
aD:
	if fn != 0 {
		goto aE
	}
	bk = P
	ai = aB
	B = aA
aF:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(c == 8) != 0 {
		goto aG
	}
	aj = t
aH:
	mh = m.G1
	if mh == 0 {
		goto aI
	}
	bm = bk
aJ:
	mj = m.G1
	if bm != 0 {
		goto aK
	}
	fL = 1
aL:
	if fL != 0 {
		goto aM
	}
	bt = aj
aN:
	m0 = m.G1
	if m0 == 0 {
		goto aO
	}
	bu = bm
	ad = ai
aP:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(c == 10) != 0 {
		goto aQ
	}
	aD = bu
aR:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(c == 11) != 0 {
		goto aS
	}
	aE = bt
aT:
	nL = m.G1
	if nL == 0 {
		goto aU
	}
	db = aD
	dc = ad
	dd = aE
	de = v
	df = B
aV:
	nM = m.G1
	if nM == 0 {
		goto aW
	}
	bB = o
aX:
	nO = m.G1
	if base.B2i32(nO == 0)|base.B2i32(c == 12) != 0 {
		goto aY
	}
aZ:
	nQ = m.G1
	if nQ == 0 {
		goto a0
	}
	f3 = bB
	dg = db
	dh = dc
	di = dd
	dj = de
	dk = df
a1:
	nR = m.G1
	if nR == 0 {
		goto a2
	}
	bC = f3
a3:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(c == 13) != 0 {
		goto a4
	}
a5:
	nV = m.G1
	if nV == 0 {
		goto a6
	}
	bD = bC
	bE = dg
	aF = dh
	aG = di
	aH = dj
	aI = dk
i:
	nW = m.G1
	if nW == 0 {
		goto a7
	}
	dm = bD
	bF = bE
a8:
	nY = m.G1
	if base.B2i32(nY == 0)|base.B2i32(c == 14) != 0 {
		goto a9
	}
ba:
	n0 = m.G1
	if n0 == 0 {
		goto bb
	}
	ak = dm
	C = bF
	bG = aF
	D = aG
	al = aH
	am = aI
y:
	n1 = m.G1
	if n1 == 0 {
		goto bc
	}
bd:
	n2 = m.G1
	if base.B2i32(n2 == 0)|base.B2i32(c == 15) != 0 {
		goto be
	}
bf:
	oF = m.G1
	if oF == 0 {
		goto bg
	}
	dz = bG
bh:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(c == 16) != 0 {
		goto bi
	}
bj:
	H = ak
	bL = C
	an = dz
	n = D
	w = al
	q = am
z:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(c == 17) != 0 {
		goto bk
	}
bl:
	oK = m.G1
	if oK == 0 {
		goto bm
	}
	bN = bL
	dB = an
bn:
	oM = m.G1
	if bN != 0 {
		goto bo
	}
	gj = 1
bp:
	if gj != 0 {
		goto bq
	}
	bO = bN
	bP = dB
br:
	oR = m.G1
	if base.B2i32(oR == 0)|base.B2i32(c == 19) != 0 {
		goto bs
	}
	gt = bO
bt:
	ps = m.G1
	if ps == 0 {
		goto bu
	}
	bS = gt
bv:
	pu = m.G1
	if bS != 0 {
		goto bw
	}
	gu = 1
bx:
	if gu != 0 {
		goto by
	}
	aN = bS
	aO = bP
bz:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(c == 21) != 0 {
		goto bA
	}
	dU = H
bB:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(c == 22) != 0 {
		goto bC
	}
	dV = dU
bD:
	qd = m.G1
	if qd != 0 {
		goto bE
	}
	aP = p
bF:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(c == 23) != 0 {
		goto bG
	}
	U = dV
bH:
	qH = m.G1
	if qH == 0 {
		goto bI
	}
	bX = U
	V = aP
	bY = aO
bJ:
	qL = m.G1
	if qL == 0 {
		goto bK
	}
	bZ = bX
	b0 = V
bL:
	qP = m.G1
	if base.B2i32(qP == 0)|base.B2i32(c == 24) != 0 {
		goto bM
	}
	gN = b0
bN:
	aT = bZ
	I = gN
j:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(c == 25) != 0 {
		goto bO
	}
	y = bY
bP:
	qV = m.G1
	if qV == 0 {
		goto bQ
	}
	dY = aT
bR:
	qW = m.G1
	if base.B2i32(qW == 0)|base.B2i32(c == 26) != 0 {
		goto bS
	}
bT:
	qY = m.G1
	if qY == 0 {
		goto bU
	}
	aU = dY
	aV = w
bV:
	qZ = m.G1
	if qZ == 0 {
		goto bW
	}
	gQ = aU
bX:
	z = gQ
	gR = I
	J = aV
	gS = l
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q0 = m.G1
	if q0 == 0 {
		goto bZ
	}
	b1 = gR
	ae = gS
b0:
	q2 = m.G1
	if base.B2i32(q2 == 0)|base.B2i32(c == 27) != 0 {
		goto b1
	}
	u = b1
b2:
	q5 = m.G1
	if q5 == 0 {
		goto b3
	}
b4:
	q6 = m.G1
	if base.B2i32(q6 == 0)|base.B2i32(c == 28) != 0 {
		goto b5
	}
b6:
	rJ = m.G1
	if rJ == 0 {
		goto b7
	}
	eb = ae
b8:
	rK = m.G1
	if base.B2i32(rK == 0)|base.B2i32(c == 29) != 0 {
		goto b9
	}
ca:
	af = eb
A:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(c == 30) != 0 {
		goto cb
	}
cc:
	rO = m.G1
	if rO == 0 {
		goto cd
	}
ce:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(c == 31) != 0 {
		goto cf
	}
cg:
	rR = m.G1
	if rR == 0 {
		goto ch
	}
	g5 = z
	g6 = u
	g7 = J
ci:
	aY = g5
	aZ = g6
	a0 = g7
	a1 = af
k:
	rS = m.G1
	if base.B2i32(rS == 0)|base.B2i32(c == 32) != 0 {
		goto cj
	}
ck:
	ec = aY
	ed = aZ
	ee = y
	a2 = n
	ef = a0
	b6 = q
	eg = a1
B:
	rV = m.G1
	if base.B2i32(rV == 0)|base.B2i32(c == 33) != 0 {
		goto cl
	}
cm:
	tp = m.G1
	if tp == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 36
	hE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	hG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(E)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+28))
	hM = *(*int32)(unsafe.Add(a, uint32(E)+32))
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = hF
	p = hN
	eB = hG
	eC = hH
	t = hI
	F = hJ
	x = hK
	eD = hL
	l = hM
	goto Z
a:
	tq = m.G2
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	*(*int32)(unsafe.Add(a, uint32(tr))) = k
	ts = m.G2
	tt = m.G2
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	*(*int32)(unsafe.Add(a, uint32(ts))) = tu + 4
	tv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = j
	tw = m.G2
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = ty + 36
	m.StepsLeft = b
	return 0
aa:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	c = hU
	goto ab
ac:
	hW = m.G0
	eE = 16
	eF = hW - eE
	m.G0 = eF
	hX = *(*int32)(unsafe.Add(a, _consts[20]))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+28)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY+24)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(h0+eE)))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if h1&2 == 0 {
		goto co
	}
	eH = cg
cp:
	eI = *(*int32)(unsafe.Add(a, uint32(eH-4)))
	av = eI
	G = base.B2i32(eI == 0)
	aw = eF
	goto ad
co:
	eG = cg
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eG-4)))
	ch = h2 & -4
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if h3&2 == 0 {
		eG = ch
		goto cq
	}
	eH = ch
	goto cp
ae:
	if G != 0 {
		db = av
		dc = G
		dd = t
		de = F
		df = x
		goto aV
	}
	h5 = base.B2i32(av&3 != 1)
	if av&3 != 1 {
		f3 = o
		dg = h5
		dh = G
		di = t
		dj = F
		dk = x
		goto a1
	}
	h6 = base.B2i32(p == 0)
	if p == 0 {
		bD = o
		bE = h6
		aF = G
		aG = t
		aH = F
		aI = x
		goto i
	}
	eJ = p & 3
	if eJ != 0 {
		bD = o
		bE = eJ
		aF = G
		aG = t
		aH = F
		aI = x
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	h7 = base.B2i32(eK&30 != 2)
	if eK&30 != 2 {
		bD = o
		bE = h7
		aF = G
		aG = t
		aH = F
		aI = x
		goto i
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[32]))
	a8 = h8
	goto af
ag:
	eL = h9
	goto ah
ai:
	ci = a8
	cj = G
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = m.G1
	eM = 0
	if base.B2i32(ia == eM)|base.B2i32(c == eM) != 0 {
		goto cs
	}
	ag = ci
ct:
	id = m.G1
	if id == 0 {
		goto cu
	}
	eO = cj
cv:
	N = ag
	ck = eO
	goto aj
cs:
	m.StepsLeft = b - 1
	ib = Fn5582(m, 16879064, 15)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		d = o
		e = ci
		f = cj
		g = t
		h = F
		i = x
		j = l
		k = 0
		goto a
	}
	ag = ib
	goto ct
cu:
	*(*int32)(unsafe.Add(a, _consts[32])) = ag
	eN = base.B2i32(ag == 0)
	if ag == 0 {
		ci = ag
		cj = eN
		goto cr
	}
	eO = eN
	goto cv
ak:
	ig = m.G1
	if ig == 2 {
		goto cw
	}
	a9 = o
	cl = N
cx:
	in = m.G1
	io = m.G1
	if io == 2 {
		goto cy
	}
	eQ = 0
cz:
	if base.B2i32(in == 0)|base.B2i32(eQ == 0) != 0 {
		goto cA
	}
	eR = a9
cB:
	ix = m.G1
	if ix == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eU = 1
	iH = m.G1
	if iH == eU {
		d = o
		e = N
		f = ck
		g = t
		h = F
		i = x
		j = l
		k = eU
		goto a
	}
	ax = eT
	goto al
cw:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 8
	ik = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(eP)))
	im = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	a9 = il
	cl = im
	goto cx
cD:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = 0
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = a9
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = cl
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 8
	eT = 0
	goto C
cy:
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	eQ = iu
	goto cz
cA:
	m.StepsLeft = b - 1
	iv = Fn6053(m, a9, cl, 2)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		goto cD
	}
	eR = iv
	goto cB
cC:
	eT = eR
	goto C
am:
	ay = ck
	goto an
ao:
	eV = iI
	goto ap
aq:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(c == 2) != 0 {
		goto cE
	}
	az = ax
cF:
	jl = m.G1
	if jl == 0 {
		goto cG
	}
	cp = ay
cH:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(c == 3) != 0 {
		goto cI
	}
	fd = N
cJ:
	fe = fd
	cx = cp
	v = az
	goto ar
cE:
	cm = 0
	iL = m.G1
	if iL == 2 {
		goto cK
	}
	eX = cm
	eY = cm
cL:
	iS = m.G1
	if iS == 2 {
		goto cM
	}
	cn = cm
cN:
	iZ = m.G1
	if iZ == 0 {
		goto cO
	}
	ba = eX
	bb = eY
cP:
	i2 = m.G1
	eZ = 0
	if base.B2i32(i2 == eZ)|base.B2i32(cn == eZ) != 0 {
		goto cQ
	}
	ab = ba
cR:
	i5 = m.G1
	if i5 == 0 {
		goto cS
	}
	co = bb
cT:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(cn == 1) != 0 {
		goto cU
	}
cV:
	i9 = m.G1
	if i9 == 0 {
		goto cW
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	jk = m.G1
	if jk == 1 {
		d = o
		e = N
		f = ay
		g = t
		h = ax
		i = x
		j = l
		k = 2
		goto a
	}
	az = e5
	goto cF
cK:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 8
	iP = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eW)))
	iR = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	eX = iQ
	eY = iR
	goto cL
E:
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = e3
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 4
	jg = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e1
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = e2
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 8
	e5 = 0
	goto D
cM:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	cn = iY
	goto cN
cO:
	i0 = *(*int32)(unsafe.Add(a, _consts[33]))
	i1 = *(*int32)(unsafe.Add(a, _consts[20]))
	ba = i1
	bb = i0
	goto cP
cQ:
	m.StepsLeft = b - 1
	i3 = Fn2662(m, ba, bb, 8, 48)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		e1 = ba
		e2 = bb
		e3 = 0
		goto E
	}
	ab = i3
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = 2
	co = ab + 12
	goto cT
cU:
	m.StepsLeft = b - 1
	i7 = Fn5172(m, co, 17839008, 0)
	a = m.M
	b = m.StepsLeft
	e0 = 1
	i8 = m.G1
	if i8 == e0 {
		e1 = ab
		e2 = co
		e3 = e0
		goto E
	}
	goto cV
cW:
	ja = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ja | 32768
	e5 = ab
	goto D
cG:
	e6 = az + 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	cp = e6
	goto cH
cI:
	cq = 0
	jn = m.G1
	if jn == 2 {
		goto cX
	}
	O = o
	cs = N
	bc = az
cY:
	jv = m.G1
	if jv == 2 {
		goto cZ
	}
	bd = cq
c0:
	jC = m.G1
	if jC != 0 {
		goto c1
	}
	ct = base.B2i32(O == 0)
c2:
	jD = m.G1
	if jD == 0 {
		goto c3
	}
	e8 = ct
	e9 = cq
c4:
	jE = m.G1
	if jE == 0 {
		goto c5
	}
c6:
	jF = m.G1
	fa = 0
	if base.B2i32(jF == fa)|base.B2i32(bd == fa) != 0 {
		goto c7
	}
l:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(bd == 1) != 0 {
		goto c8
	}
c9:
	jJ = m.G1
	if jJ == 0 {
		goto da
	}
c:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(bd == 2) != 0 {
		goto db
	}
dc:
	jM = m.G1
	if jM == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jW = m.G1
	if jW == 1 {
		d = o
		e = N
		f = cp
		g = t
		h = az
		i = x
		j = l
		k = 3
		goto a
	}
	fd = fc
	goto cJ
cX:
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq - 12
	jr = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	jt = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	O = js
	cs = jt
	bc = ju
	goto cY
m:
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = cv
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 4
	jS = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = O
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = bc
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 12
	fc = 0
	goto F
cZ:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 4
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	bd = jB
	goto c0
c1:
	ct = cq
	goto c2
c3:
	if ct != 0 {
		goto c
	}
	if O&3 != 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	e7 = cu & 31
	if e7 == 27 {
		goto c
	}
	if cu&2048 != 0 {
		goto c
	}
	e8 = cu
	e9 = base.B2i32(e7 != 5)
	goto c4
c5:
	if e9 != 0 {
		goto l
	}
	if e8&49152 == 0 {
		goto l
	}
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn5257(m, O)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		cv = 0
		goto m
	}
	goto l
c8:
	m.StepsLeft = b - 1
	Fn6063(m, O, cs, bc)
	a = m.M
	b = m.StepsLeft
	fb = 1
	jI = m.G1
	if jI == fb {
		cv = fb
		goto m
	}
	goto c9
da:
	fc = bc
	goto F
db:
	m.StepsLeft = b - 1
	Fn2415(m, O)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		cv = 2
		goto m
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jY = *(*int32)(unsafe.Add(a, _consts[34]))
	be = jY
	goto at
au:
	ff = jZ
	goto av
aw:
	cy = be
	cz = cx
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(c == 4) != 0 {
		goto df
	}
	ah = cy
dg:
	j3 = m.G1
	if j3 == 0 {
		goto dh
	}
	fh = cz
di:
	P = ah
	cA = fh
	goto ax
df:
	m.StepsLeft = b - 1
	j1 = Fn5582(m, 16879038, 25)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		d = o
		e = cy
		f = cz
		g = t
		h = v
		i = x
		j = l
		k = 4
		goto a
	}
	ah = j1
	goto dg
dh:
	*(*int32)(unsafe.Add(a, _consts[34])) = ah
	fg = base.B2i32(ah == 0)
	if ah == 0 {
		cy = ah
		cz = fg
		goto de
	}
	fh = fg
	goto di
ay:
	j5 = m.G1
	if j5 == 2 {
		goto dj
	}
	bf = o
	cB = P
dk:
	kc = m.G1
	kd = m.G1
	if kd == 2 {
		goto dl
	}
	fj = 0
dm:
	if base.B2i32(kc == 0)|base.B2i32(fj == 0) != 0 {
		goto dn
	}
	fk = bf
do:
	km = m.G1
	if km == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	kw = m.G1
	if kw == 1 {
		d = o
		e = P
		f = cA
		g = t
		h = v
		i = x
		j = l
		k = 5
		goto a
	}
	aA = fm
	goto az
dj:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 8
	j9 = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(fi)))
	kb = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	bf = ka
	cB = kb
	goto dk
dq:
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = 0
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 4
	ks = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bf
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = cB
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 8
	fm = 0
	goto G
dl:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	fj = kj
	goto dm
dn:
	m.StepsLeft = b - 1
	kk = Fn6053(m, bf, cB, 2)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		goto dq
	}
	fk = kk
	goto do
dp:
	fm = fk
	goto G
aA:
	aB = cA
	goto aB
aC:
	fn = kx
	goto aD
aE:
	kz = m.G1
	if base.B2i32(kz == 0)|base.B2i32(c == 6) != 0 {
		goto dr
	}
	aC = aA
ds:
	la = m.G1
	if la == 0 {
		goto dt
	}
	cF = aB
du:
	lb = m.G1
	if base.B2i32(lb == 0)|base.B2i32(c == 7) != 0 {
		goto dv
	}
	fF = P
dw:
	bk = fF
	ai = cF
	B = aC
	goto aF
dr:
	cC = 0
	kA = m.G1
	if kA == 2 {
		goto dx
	}
	fp = cC
	fq = cC
dy:
	kH = m.G1
	if kH == 2 {
		goto dz
	}
	cD = cC
dA:
	kO = m.G1
	if kO == 0 {
		goto dB
	}
	bg = fp
	bh = fq
dC:
	kR = m.G1
	fr = 0
	if base.B2i32(kR == fr)|base.B2i32(cD == fr) != 0 {
		goto dD
	}
	ac = bg
dE:
	kU = m.G1
	if kU == 0 {
		goto dF
	}
	cE = bh
dG:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(cD == 1) != 0 {
		goto dH
	}
dI:
	kY = m.G1
	if kY == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	k9 = m.G1
	if k9 == 1 {
		d = o
		e = P
		f = aB
		g = t
		h = v
		i = aA
		j = l
		k = 6
		goto a
	}
	aC = fx
	goto ds
dx:
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD - 8
	kE = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(kE)))
	kF = *(*int32)(unsafe.Add(a, uint32(fo)))
	kG = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = kF
	fq = kG
	goto dy
I:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = fv
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = ft
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = fu
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 8
	fx = 0
	goto H
dz:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	cD = kN
	goto dA
dB:
	kP = *(*int32)(unsafe.Add(a, _consts[33]))
	kQ = *(*int32)(unsafe.Add(a, _consts[20]))
	bg = kQ
	bh = kP
	goto dC
dD:
	m.StepsLeft = b - 1
	kS = Fn2662(m, bg, bh, 8, 48)
	a = m.M
	b = m.StepsLeft
	kT = m.G1
	if kT == 1 {
		ft = bg
		fu = bh
		fv = 0
		goto I
	}
	ac = kS
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = 2
	cE = ac + 12
	goto dG
dH:
	m.StepsLeft = b - 1
	kW = Fn5172(m, cE, 17839008, 0)
	a = m.M
	b = m.StepsLeft
	fs = 1
	kX = m.G1
	if kX == fs {
		ft = ac
		fu = cE
		fv = fs
		goto I
	}
	goto dI
dJ:
	kZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = kZ | 32768
	fx = ac
	goto H
dt:
	fy = aC + 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	cF = fy
	goto du
dv:
	cG = 0
	lc = m.G1
	if lc == 2 {
		goto dK
	}
	Q = o
	cI = P
	bi = aC
dL:
	lk = m.G1
	if lk == 2 {
		goto dM
	}
	bj = cG
dN:
	lr = m.G1
	if lr != 0 {
		goto dO
	}
	cJ = base.B2i32(Q == 0)
dP:
	ls = m.G1
	if ls == 0 {
		goto dQ
	}
	fA = cJ
	fB = cG
dR:
	lt = m.G1
	if lt == 0 {
		goto dS
	}
dT:
	lu = m.G1
	fC = 0
	if base.B2i32(lu == fC)|base.B2i32(bj == fC) != 0 {
		goto dU
	}
n:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(bj == 1) != 0 {
		goto dV
	}
dW:
	ly = m.G1
	if ly == 0 {
		goto dX
	}
d:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(bj == 2) != 0 {
		goto dY
	}
dZ:
	lB = m.G1
	if lB == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	lL = m.G1
	if lL == 1 {
		d = o
		e = P
		f = cF
		g = t
		h = v
		i = aC
		j = l
		k = 7
		goto a
	}
	fF = fE
	goto dw
dK:
	ld = m.G2
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(ld))) = lf - 12
	lg = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(cH)))
	li = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	Q = lh
	cI = li
	bi = lj
	goto dL
o:
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = cL
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG + 4
	lH = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = Q
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = bi
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 12
	fE = 0
	goto J
dM:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	bj = lq
	goto dN
dO:
	cJ = cG
	goto dP
dQ:
	if cJ != 0 {
		goto d
	}
	if Q&3 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	fz = cK & 31
	if fz == 27 {
		goto d
	}
	if cK&2048 != 0 {
		goto d
	}
	fA = cK
	fB = base.B2i32(fz != 5)
	goto dR
dS:
	if fB != 0 {
		goto n
	}
	if fA&49152 == 0 {
		goto n
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn5257(m, Q)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		cL = 0
		goto o
	}
	goto n
dV:
	m.StepsLeft = b - 1
	Fn6063(m, Q, cI, bi)
	a = m.M
	b = m.StepsLeft
	fD = 1
	lx = m.G1
	if lx == fD {
		cL = fD
		goto o
	}
	goto dW
dX:
	fE = bi
	goto J
dY:
	m.StepsLeft = b - 1
	Fn2415(m, Q)
	a = m.M
	b = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		cL = 2
		goto o
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	lN = m.G1
	if lN == 2 {
		goto d1
	}
	bl = v
	cN = p
d2:
	lU = m.G1
	lV = m.G1
	if lV == 2 {
		goto d3
	}
	fH = 0
d4:
	if base.B2i32(lU == 0)|base.B2i32(fH == 0) != 0 {
		goto d5
	}
	fI = bl
d6:
	l6 = m.G1
	if l6 == 0 {
		goto d7
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	mg = m.G1
	if mg == 1 {
		d = o
		e = bk
		f = ai
		g = t
		h = v
		i = B
		j = l
		k = 8
		goto a
	}
	aj = fK
	goto aH
d1:
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ - 8
	lR = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(lR)))
	lS = *(*int32)(unsafe.Add(a, uint32(fG)))
	lT = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	bl = lS
	cN = lT
	goto d2
d8:
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	l9 = m.G2
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = mb + 4
	mc = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bl
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = cN
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf + 8
	fK = 0
	goto K
d3:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	fH = l3
	goto d4
d5:
	m.StepsLeft = b - 1
	l4 = Fn2870(m, bl, cN, 2)
	a = m.M
	b = m.StepsLeft
	l5 = m.G1
	if l5 == 1 {
		goto d8
	}
	fI = l4
	goto d6
d7:
	fK = fI
	goto K
aI:
	if aj != 2 {
		ec = o
		ed = bk
		ee = ai
		a2 = aj
		ef = v
		b6 = B
		eg = l
		goto B
	}
	mi = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = base.B2i32(mi&31 == 3)
	goto aJ
aK:
	fL = mj
	goto aL
aM:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(c == 9) != 0 {
		goto d9
	}
	cZ = aj
ea:
	mZ = m.G1
	if mZ == 0 {
		goto eb
	}
	bt = cZ
	goto aN
d9:
	bn = 0
	ml = m.G1
	if ml == 2 {
		goto ec
	}
	fM = bn
	fN = bn
	cP = bn
ed:
	mt = m.G1
	if mt == 2 {
		goto ee
	}
	bo = bn
ef:
	mA = m.G1
	if mA == 0 {
		goto eg
	}
	bp = fM
	bq = fN
eh:
	mD = m.G1
	fO = 0
	if base.B2i32(mD == fO)|base.B2i32(bo == fO) != 0 {
		goto ei
	}
	r = bp
ej:
	mG = m.G1
	if mG == 0 {
		goto ek
	}
	br = bq
	bs = cP
el:
	mH = m.G1
	if mH == 0 {
		goto em
	}
	cR = br
en:
	mI = m.G1
	if base.B2i32(mI == 0)|base.B2i32(bo == 1) != 0 {
		goto eo
	}
ep:
	cS = cR
L:
	mK = m.G1
	if mK == 0 {
		goto eq
	}
	cT = cS
er:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(bo == 2) != 0 {
		goto es
	}
	fS = bs
et:
	mO = m.G1
	if mO == 0 {
		goto eu
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mY = m.G1
	if mY == 1 {
		d = o
		e = bm
		f = ai
		g = aj
		h = v
		i = B
		j = l
		k = 9
		goto a
	}
	cZ = fT
	goto ea
ec:
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo - 12
	mp = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(mp)))
	mq = *(*int32)(unsafe.Add(a, uint32(cO)))
	mr = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	fM = mq
	fN = mr
	cP = ms
	goto ed
p:
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = cX
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT + 4
	mU = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cU
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cW
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 12
	fT = 0
	goto M
ee:
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw - 4
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	bo = mz
	goto ef
eg:
	mB = *(*int32)(unsafe.Add(a, _consts[35]))
	mC = *(*int32)(unsafe.Add(a, _consts[20]))
	bp = mC
	bq = mB
	goto eh
ei:
	m.StepsLeft = b - 1
	mE = Fn2662(m, bp, bq, 3, 80)
	a = m.M
	b = m.StepsLeft
	mF = m.G1
	if mF == 1 {
		cU = bp
		cV = bq
		cW = cP
		cX = 0
		goto p
	}
	r = mE
	goto ej
ek:
	fP = r + 56
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(fP))) = Z
	*(*int64)(unsafe.Add(a, uint32(r+72))) = Z
	*(*int64)(unsafe.Add(a, uint32(r - -64))) = Z
	*(*int64)(unsafe.Add(a, uint32(r+48))) = Z
	*(*int64)(unsafe.Add(a, uint32(r+40))) = Z
	*(*int64)(unsafe.Add(a, uint32(r+32))) = Z
	*(*int64)(unsafe.Add(a, uint32(r+24))) = Z
	fQ = r + 16
	*(*int64)(unsafe.Add(a, uint32(fQ))) = Z
	*(*int32)(unsafe.Add(a, uint32(fP))) = r
	br = base.B2i32(r == 0)
	bs = fQ
	goto el
em:
	if br != 0 {
		cS = br
		goto L
	}
	cQ = r & 3
	if cQ != 0 {
		cS = cQ
		goto L
	}
	cR = cQ
	goto en
eo:
	m.StepsLeft = b - 1
	Fn2721(m, r, r)
	a = m.M
	b = m.StepsLeft
	fR = 1
	mJ = m.G1
	if mJ == fR {
		cU = r
		cV = cR
		cW = bs
		cX = fR
		goto p
	}
	goto ep
eq:
	*(*int64)(unsafe.Add(a, uint32(r+60))) = 2
	cT = r + 12
	goto er
es:
	m.StepsLeft = b - 1
	mM = Fn5609(m, 0)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		cU = r
		cV = cT
		cW = bs
		cX = 2
		goto p
	}
	fS = mM
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(cT))) = fS
	fT = r
	goto M
eb:
	ak = o
	C = p
	bG = ai
	D = cZ
	al = v
	am = B
	goto y
aO:
	m1 = *(*int32)(unsafe.Add(a, _consts[31]))
	m2 = *(*int32)(unsafe.Add(a, uint32(p+56)))
	bu = m2
	ad = m1
	goto aP
aQ:
	m.StepsLeft = b - 1
	m4 = Fn1690(m, bu, ad)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == 1 {
		d = o
		e = bu
		f = ad
		g = bt
		h = v
		i = B
		j = l
		k = 10
		goto a
	}
	aD = m4
	goto aR
aS:
	bv = 0
	m7 = m.G1
	if m7 == 2 {
		goto ev
	}
	fU = bv
	fV = bv
	c1 = bv
ew:
	nf = m.G1
	if nf == 2 {
		goto ex
	}
	bw = bv
ey:
	nm = m.G1
	if nm == 0 {
		goto ez
	}
	bx = fU
	by = fV
eA:
	np = m.G1
	fW = 0
	if base.B2i32(np == fW)|base.B2i32(bw == fW) != 0 {
		goto eB
	}
	s = bx
eC:
	ns = m.G1
	if ns == 0 {
		goto eD
	}
	bz = by
	bA = c1
eE:
	nt = m.G1
	if nt == 0 {
		goto eF
	}
	c3 = bz
eG:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(bw == 1) != 0 {
		goto eH
	}
eI:
	c4 = c3
N:
	nw = m.G1
	if nw == 0 {
		goto eJ
	}
	c5 = c4
eK:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(bw == 2) != 0 {
		goto eL
	}
	f0 = bA
eM:
	nA = m.G1
	if nA == 0 {
		goto eN
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nK = m.G1
	if nK == 1 {
		d = o
		e = aD
		f = ad
		g = bt
		h = v
		i = B
		j = l
		k = 11
		goto a
	}
	aE = f1
	goto aT
ev:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 12
	nb = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(c0)))
	nd = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	fU = nc
	fV = nd
	c1 = ne
	goto ew
q:
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = c9
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 4
	nG = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c6
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = c8
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 12
	f1 = 0
	goto O
ex:
	ng = m.G2
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ng))) = ni - 4
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	bw = nl
	goto ey
ez:
	nn = *(*int32)(unsafe.Add(a, _consts[35]))
	no = *(*int32)(unsafe.Add(a, _consts[20]))
	bx = no
	by = nn
	goto eA
eB:
	m.StepsLeft = b - 1
	nq = Fn2662(m, bx, by, 3, 80)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		c6 = bx
		c7 = by
		c8 = c1
		c9 = 0
		goto q
	}
	s = nq
	goto eC
eD:
	fX = s + 56
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(fX))) = aa
	*(*int64)(unsafe.Add(a, uint32(s+72))) = aa
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = aa
	*(*int64)(unsafe.Add(a, uint32(s+48))) = aa
	*(*int64)(unsafe.Add(a, uint32(s+40))) = aa
	*(*int64)(unsafe.Add(a, uint32(s+32))) = aa
	*(*int64)(unsafe.Add(a, uint32(s+24))) = aa
	fY = s + 16
	*(*int64)(unsafe.Add(a, uint32(fY))) = aa
	*(*int32)(unsafe.Add(a, uint32(fX))) = s
	bz = base.B2i32(s == 0)
	bA = fY
	goto eE
eF:
	if bz != 0 {
		c4 = bz
		goto N
	}
	c2 = s & 3
	if c2 != 0 {
		c4 = c2
		goto N
	}
	c3 = c2
	goto eG
eH:
	m.StepsLeft = b - 1
	Fn2721(m, s, s)
	a = m.M
	b = m.StepsLeft
	fZ = 1
	nv = m.G1
	if nv == fZ {
		c6 = s
		c7 = c3
		c8 = bA
		c9 = fZ
		goto q
	}
	goto eI
eJ:
	*(*int64)(unsafe.Add(a, uint32(s+60))) = 2
	c5 = s + 12
	goto eK
eL:
	m.StepsLeft = b - 1
	ny = Fn5609(m, 0)
	a = m.M
	b = m.StepsLeft
	nz = m.G1
	if nz == 1 {
		c6 = s
		c7 = c5
		c8 = bA
		c9 = 2
		goto q
	}
	f0 = ny
	goto eM
eN:
	*(*int32)(unsafe.Add(a, uint32(c5))) = f0
	f1 = s
	goto O
aU:
	if aD != 0 {
		ak = o
		C = aD
		bG = ad
		D = aE
		al = v
		am = B
		goto y
	}
	f2 = aE + 8
	*(*int32)(unsafe.Add(a, uint32(f2))) = 0
	H = o
	bL = f2
	an = ad
	n = aE
	w = v
	q = B
	goto z
aW:
	nN = *(*int32)(unsafe.Add(a, _consts[19]))
	bB = nN
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2311(m, bB, 16826544, 0)
	a = m.M
	b = m.StepsLeft
	nP = m.G1
	if nP == 1 {
		d = bB
		e = db
		f = dc
		g = dd
		h = de
		i = df
		j = l
		k = 12
		goto a
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	nS = *(*int32)(unsafe.Add(a, _consts[19]))
	bC = nS
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2311(m, bC, 16851024, 0)
	a = m.M
	b = m.StepsLeft
	nU = m.G1
	if nU == 1 {
		d = bC
		e = dg
		f = dh
		g = di
		h = dj
		i = dk
		j = l
		k = 13
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	nX = *(*int32)(unsafe.Add(a, _consts[0]))
	if p == 0 {
		goto P
	}
	if p&3 != 0 {
		goto P
	}
	aJ = p + 4
e:
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if f5 != 0 {
		goto eO
	}
eP:
	dl = 0
eQ:
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl
	dm = dl
	bF = nX
	goto a8
P:
	switch p {
	case 0:
		aJ = 18598476
		goto e
	default:
	case 2:
		goto eR
	case 6:
		goto eS
	}
	if p&1 != 0 {
		goto eT
	}
	f4 = 18599684
eU:
	aJ = f4
	goto e
eS:
	aJ = 18598472
	goto e
eR:
	aJ = 18598468
	goto e
eT:
	f4 = 18598396
	goto eU
eO:
	aK = f5
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(aK&3 == 0)&base.B2i32(f6&8223 == 8194) != 0 {
		goto eW
	}
	if f6&31 != 28 {
		dl = aK
		goto eQ
	}
eW:
	f7 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if f7 != 0 {
		aK = f7
		goto eV
	}
	goto eP
a9:
	m.StepsLeft = b - 1
	Fn2311(m, bF, 16922629, aw)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		d = dm
		e = bF
		f = aF
		g = aG
		h = aH
		i = aI
		j = l
		k = 14
		goto a
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	f8 = D + 48
	bH = *(*int32)(unsafe.Add(a, uint32(f8)))
	if bH != 0 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	goto bd
eX:
	dn = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	do = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	if do != 0 {
		goto eZ
	}
e0:
	if dn != 0 {
		goto e1
	}
e2:
	m.StepsLeft = b - 1
	Fn2673(m, bH)
	a = m.M
	b = m.StepsLeft
	goto eY
eZ:
	*(*int32)(unsafe.Add(a, uint32(do+4))) = dn
	goto e0
e1:
	*(*int32)(unsafe.Add(a, uint32(dn+8))) = do
	goto e2
be:
	dp = 0
	n3 = m.G1
	if n3 == 2 {
		goto e3
	}
	aL = C
	bJ = D
	dq = dp
	dr = dp
e4:
	oc = m.G1
	if oc == 2 {
		goto e5
	}
	ds = dp
e6:
	oj = m.G1
	if oj == 0 {
		goto e7
	}
e8:
	ok = m.G1
	f9 = 0
	if base.B2i32(ok == f9)|base.B2i32(ds == f9) != 0 {
		goto e9
	}
	R = dq
fa:
	on = m.G1
	if on == 0 {
		goto fb
	}
	aM = aL
	dt = dr
fc:
	op = m.G1
	if aM != 0 {
		goto fd
	}
	gc = 1
fe:
	if gc != 0 {
		goto ff
	}
	dw = aM
fg:
	ou = m.G1
	if ou == 0 {
		goto fh
	}
r:
	oE = m.G1
	if oE == 1 {
		d = ak
		e = C
		f = bG
		g = D
		h = al
		i = am
		j = l
		k = 15
		goto a
	}
	goto bf
e3:
	n4 = m.G2
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = n6 - 16
	n7 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(n7)))
	n8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	n9 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ob = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aL = n8
	bJ = ob
	dq = n9
	dr = oa
	goto e4
Q:
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = gh
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 4
	oA = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ge
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = gg
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 16
	goto r
e5:
	od = m.G2
	oe = m.G2
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(od))) = of - 4
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	ds = oi
	goto e6
e7:
	switch aL {
	case 0, 10:
		goto r
	default:
	}
	goto e8
e9:
	ga = 1
	m.StepsLeft = b - 1
	ol = Fn2663(m, ga, 12)
	a = m.M
	b = m.StepsLeft
	om = m.G1
	if om == ga {
		ge = aL
		gf = dq
		gg = dr
		gh = 0
		goto Q
	}
	R = ol
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	gb = aL + 44
	oo = *(*int32)(unsafe.Add(a, uint32(gb)))
	aM = oo
	dt = gb
	goto fc
fd:
	gc = op
	goto fe
ff:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(ds == 1) != 0 {
		goto fi
	}
	dv = aM
fj:
	ot = m.G1
	if ot == 0 {
		goto fk
	}
fl:
	dw = dv
	goto fg
fi:
	du = 1
	m.StepsLeft = b - 1
	or = Fn2663(m, du, 12)
	a = m.M
	b = m.StepsLeft
	os = m.G1
	if os == du {
		ge = aM
		gf = R
		gg = dt
		gh = du
		goto Q
	}
	dv = or
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv
	goto fl
fh:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dw
	gd = dw + 4
	dx = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dx
	if dx != 0 {
		goto fm
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(bJ+48))) = R
	*(*int32)(unsafe.Add(a, uint32(gd))) = R
	goto r
fm:
	*(*int32)(unsafe.Add(a, uint32(dx+8))) = R
	goto fn
bg:
	*(*int32)(unsafe.Add(a, uint32(D+8))) = C
	dy = C & 3
	if dy != 0 {
		H = ak
		bL = C
		an = dy
		n = D
		w = al
		q = am
		goto z
	}
	dz = dy
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2721(m, D, C)
	a = m.M
	b = m.StepsLeft
	oH = m.G1
	if oH == 1 {
		d = ak
		e = C
		f = dz
		g = D
		h = al
		i = am
		j = l
		k = 16
		goto a
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1663(m, n)
	a = m.M
	b = m.StepsLeft
	oJ = m.G1
	if oJ == 1 {
		d = H
		e = bL
		f = an
		g = n
		h = w
		i = q
		j = l
		k = 17
		goto a
	}
	goto bl
bm:
	if n == 0 {
		bM = an
		goto s
	}
	if n&3 != 0 {
		bM = an
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	gi = base.B2i32(dA&31 == 27)
	if dA&31 == 27 {
		bM = gi
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dA | 32768
	bM = gi
s:
	oL = *(*int32)(unsafe.Add(a, _consts[36]))
	bN = oL
	dB = bM
	goto bn
bo:
	gj = oM
	goto bp
bq:
	dC = bN
	dD = dB
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(c == 18) != 0 {
		goto fp
	}
	ao = dC
fq:
	oQ = m.G1
	if oQ == 0 {
		goto fr
	}
	gl = dD
fs:
	bO = ao
	bP = gl
	goto br
fp:
	m.StepsLeft = b - 1
	oO = Fn5582(m, 16879080, 17)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		d = H
		e = dC
		f = dD
		g = n
		h = w
		i = q
		j = l
		k = 18
		goto a
	}
	ao = oO
	goto fq
fr:
	*(*int32)(unsafe.Add(a, _consts[36])) = ao
	gk = base.B2i32(ao == 0)
	if ao == 0 {
		dC = ao
		dD = gk
		goto fo
	}
	gl = gk
	goto fs
bs:
	dE = 0
	oS = m.G1
	if oS == 2 {
		goto ft
	}
	S = n
	dG = bO
	bQ = p
fu:
	o0 = m.G1
	if o0 == 2 {
		goto fv
	}
	bR = dE
fw:
	o7 = m.G1
	if o7 != 0 {
		goto fx
	}
	dH = base.B2i32(S == 0)
fy:
	o8 = m.G1
	if o8 == 0 {
		goto fz
	}
	gn = dH
	gp = dE
fA:
	o9 = m.G1
	if o9 == 0 {
		goto fB
	}
fC:
	pa = m.G1
	gq = 0
	if base.B2i32(pa == gq)|base.B2i32(bR == gq) != 0 {
		goto fD
	}
t:
	pc = m.G1
	if base.B2i32(pc == 0)|base.B2i32(bR == 1) != 0 {
		goto fE
	}
fF:
	pe = m.G1
	if pe == 0 {
		goto fG
	}
f:
	pf = m.G1
	if base.B2i32(pf == 0)|base.B2i32(bR == 2) != 0 {
		goto fH
	}
fI:
	ph = m.G1
	if ph == 0 {
		goto fJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	pr = m.G1
	if pr == 1 {
		d = H
		e = bO
		f = bP
		g = n
		h = w
		i = q
		j = l
		k = 19
		goto a
	}
	gt = gs
	goto bt
ft:
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV - 12
	oW = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(oW)))
	oX = *(*int32)(unsafe.Add(a, uint32(dF)))
	oY = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	S = oX
	dG = oY
	bQ = oZ
	goto fu
u:
	pi = m.G2
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = dJ
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 4
	pn = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = S
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(dK)+8)) = bQ
	po = m.G2
	pp = m.G2
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(po))) = pq + 12
	gs = 0
	goto R
fv:
	o1 = m.G2
	o2 = m.G2
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = o3 - 4
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	bR = o6
	goto fw
fx:
	dH = dE
	goto fy
fz:
	if dH != 0 {
		goto f
	}
	if S&3 != 0 {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	gm = dI & 31
	if gm == 27 {
		goto f
	}
	if dI&2048 != 0 {
		goto f
	}
	gn = dI
	gp = base.B2i32(gm != 5)
	goto fA
fB:
	if gp != 0 {
		goto t
	}
	if gn&49152 == 0 {
		goto t
	}
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn5257(m, S)
	a = m.M
	b = m.StepsLeft
	pb = m.G1
	if pb == 1 {
		dJ = 0
		goto u
	}
	goto t
fE:
	m.StepsLeft = b - 1
	Fn6063(m, S, dG, bQ)
	a = m.M
	b = m.StepsLeft
	gr = 1
	pd = m.G1
	if pd == gr {
		dJ = gr
		goto u
	}
	goto fF
fG:
	gs = bQ
	goto R
fH:
	m.StepsLeft = b - 1
	Fn2415(m, S)
	a = m.M
	b = m.StepsLeft
	pg = m.G1
	if pg == 1 {
		dJ = 2
		goto u
	}
	goto fI
fJ:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	pt = *(*int32)(unsafe.Add(a, _consts[37]))
	bS = pt
	goto bv
bw:
	gu = pu
	goto bx
by:
	dL = bS
	dM = bP
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = m.G1
	if base.B2i32(pv == 0)|base.B2i32(c == 20) != 0 {
		goto fL
	}
	ap = dL
fM:
	py = m.G1
	if py == 0 {
		goto fN
	}
	gw = dM
fO:
	aN = ap
	aO = gw
	goto bz
fL:
	m.StepsLeft = b - 1
	pw = Fn5582(m, 16879023, 14)
	a = m.M
	b = m.StepsLeft
	px = m.G1
	if px == 1 {
		d = H
		e = dL
		f = dM
		g = n
		h = w
		i = q
		j = l
		k = 20
		goto a
	}
	ap = pw
	goto fM
fN:
	*(*int32)(unsafe.Add(a, _consts[37])) = ap
	gv = base.B2i32(ap == 0)
	if ap == 0 {
		dL = ap
		dM = gv
		goto fK
	}
	gw = gv
	goto fO
bA:
	dN = 0
	pA = m.G1
	if pA == 2 {
		goto fP
	}
	T = n
	dP = aN
	bT = H
fQ:
	pI = m.G1
	if pI == 2 {
		goto fR
	}
	bU = dN
fS:
	pP = m.G1
	if pP != 0 {
		goto fT
	}
	dQ = base.B2i32(T == 0)
fU:
	pQ = m.G1
	if pQ == 0 {
		goto fV
	}
	gy = dQ
	gz = dN
fW:
	pR = m.G1
	if pR == 0 {
		goto fX
	}
fY:
	pS = m.G1
	gA = 0
	if base.B2i32(pS == gA)|base.B2i32(bU == gA) != 0 {
		goto fZ
	}
v:
	pU = m.G1
	if base.B2i32(pU == 0)|base.B2i32(bU == 1) != 0 {
		goto f0
	}
f1:
	pW = m.G1
	if pW == 0 {
		goto f2
	}
g:
	pX = m.G1
	if base.B2i32(pX == 0)|base.B2i32(bU == 2) != 0 {
		goto f3
	}
f4:
	pZ = m.G1
	if pZ == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	p9 = m.G1
	if p9 == 1 {
		d = H
		e = aN
		f = aO
		g = n
		h = w
		i = q
		j = l
		k = 21
		goto a
	}
	dU = gC
	goto bB
fP:
	pB = m.G2
	pC = m.G2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = pD - 12
	pE = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(pE)))
	pF = *(*int32)(unsafe.Add(a, uint32(dO)))
	pG = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	T = pF
	dP = pG
	bT = pH
	goto fQ
w:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = dS
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = T
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = bT
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 12
	gC = 0
	goto S
fR:
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL - 4
	pM = m.G2
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	bU = pO
	goto fS
fT:
	dQ = dN
	goto fU
fV:
	if dQ != 0 {
		goto g
	}
	if T&3 != 0 {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	gx = dR & 31
	if gx == 27 {
		goto g
	}
	if dR&2048 != 0 {
		goto g
	}
	gy = dR
	gz = base.B2i32(gx != 5)
	goto fW
fX:
	if gz != 0 {
		goto v
	}
	if gy&49152 == 0 {
		goto v
	}
	goto fY
fZ:
	m.StepsLeft = b - 1
	Fn5257(m, T)
	a = m.M
	b = m.StepsLeft
	pT = m.G1
	if pT == 1 {
		dS = 0
		goto w
	}
	goto v
f0:
	m.StepsLeft = b - 1
	Fn6063(m, T, dP, bT)
	a = m.M
	b = m.StepsLeft
	gB = 1
	pV = m.G1
	if pV == gB {
		dS = gB
		goto w
	}
	goto f1
f2:
	gC = bT
	goto S
f3:
	m.StepsLeft = b - 1
	Fn2415(m, T)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == 1 {
		dS = 2
		goto w
	}
	goto f4
f5:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	m.StepsLeft = b - 1
	qb = Fn2883(m, w, p, n)
	a = m.M
	b = m.StepsLeft
	qc = m.G1
	if qc == 1 {
		d = dU
		e = aN
		f = aO
		g = n
		h = w
		i = q
		j = l
		k = 22
		goto a
	}
	dV = qb
	goto bD
bE:
	aP = aN
	goto bF
bG:
	qf = m.G1
	if qf == 2 {
		goto f6
	}
	bV = q
	dW = aP
f7:
	qm = m.G1
	qn = m.G1
	if qn == 2 {
		goto f8
	}
	gE = 0
f9:
	if base.B2i32(qm == 0)|base.B2i32(gE == 0) != 0 {
		goto ga
	}
	gF = bV
gb:
	qw = m.G1
	if qw == 0 {
		goto gc
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qG = m.G1
	if qG == 1 {
		d = dV
		e = aP
		f = aO
		g = n
		h = w
		i = q
		j = l
		k = 23
		goto a
	}
	U = gH
	goto bH
f6:
	qg = m.G2
	qh = m.G2
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	*(*int32)(unsafe.Add(a, uint32(qg))) = qi - 8
	qj = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(qj)))
	qk = *(*int32)(unsafe.Add(a, uint32(gD)))
	ql = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	bV = qk
	dW = ql
	goto f7
gd:
	qx = m.G2
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	qz = m.G2
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qB + 4
	qC = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(qC)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bV
	*(*int32)(unsafe.Add(a, uint32(gG)+4)) = dW
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 8
	gH = 0
	goto T
f8:
	qo = m.G2
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	*(*int32)(unsafe.Add(a, uint32(qo))) = qq - 4
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	gE = qt
	goto f9
ga:
	m.StepsLeft = b - 1
	qu = Fn2870(m, bV, dW, 2)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		goto gd
	}
	gF = qu
	goto gb
gc:
	gH = gF
	goto T
bI:
	bW = base.B2i32(U == 2)
	if bW == 0 {
		goto ge
	}
	dX = aP
	gK = bW
gf:
	bX = base.B2i32(dX == 0)
	V = dX
	bY = gK
	goto bJ
ge:
	if U == 0 {
		aS = bW
		goto h
	}
	if U&3 != 0 {
		aS = bW
		goto h
	}
	aQ = U
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gJ = base.B2i32(gI&31 != 28)
	if gI&31 != 28 {
		aS = gJ
		goto h
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if n == qI {
		ec = U
		ed = aQ
		ee = gJ
		a2 = n
		ef = w
		b6 = q
		eg = l
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	qJ = base.B2i32(aR == 0)
	if aR == 0 {
		aS = qJ
		goto h
	}
	qK = base.B2i32(aR&3 == 0)
	if aR&3 == 0 {
		aQ = aR
		goto gg
	}
	aS = qK
h:
	dX = U
	gK = aS
	goto gf
bK:
	if bX != 0 {
		aT = bX
		I = V
		goto j
	}
	gL = V & 3
	if gL != 0 {
		aT = gL
		I = V
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(V)))
	qM = base.B2i32(gM&31 != 3)
	if gM&31 != 3 {
		aT = qM
		I = V
		goto j
	}
	qN = *(*int32)(unsafe.Add(a, uint32(V+56)))
	qO = *(*int32)(unsafe.Add(a, _consts[31]))
	bZ = qN
	b0 = qO
	goto bL
bM:
	m.StepsLeft = b - 1
	qQ = Fn1690(m, bZ, b0)
	a = m.M
	b = m.StepsLeft
	qR = m.G1
	if qR == 1 {
		d = bZ
		e = b0
		f = bY
		g = n
		h = w
		i = q
		j = l
		k = 24
		goto a
	}
	gN = qQ
	goto bN
bO:
	m.StepsLeft = b - 1
	qT = Fn1690(m, n, I)
	a = m.M
	b = m.StepsLeft
	qU = m.G1
	if qU == 1 {
		d = aT
		e = I
		f = bY
		g = n
		h = w
		i = q
		j = l
		k = 25
		goto a
	}
	y = qT
	goto bP
bQ:
	gO = y + 60
	*(*int32)(unsafe.Add(a, uint32(gO))) = p
	dY = gO
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn2721(m, y, p)
	a = m.M
	b = m.StepsLeft
	qX = m.G1
	if qX == 1 {
		d = dY
		e = I
		f = y
		g = n
		h = w
		i = q
		j = l
		k = 26
		goto a
	}
	goto bT
bU:
	gP = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aU = base.B2i32(gP == 0)
	aV = gP
	goto bV
bW:
	if aU != 0 {
		aY = aU
		aZ = I
		a0 = aV
		a1 = l
		goto k
	}
	if p == aV {
		aY = aU
		aZ = I
		a0 = aV
		a1 = l
		goto k
	}
	gQ = y
	goto bX
bZ:
	gT = z + 8
	q1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	b1 = q1
	ae = gT
	goto b0
b1:
	m.StepsLeft = b - 1
	q3 = Fn1690(m, J, b1)
	a = m.M
	b = m.StepsLeft
	q4 = m.G1
	if q4 == 1 {
		d = z
		e = b1
		f = y
		g = n
		h = J
		i = q
		j = ae
		k = 27
		goto a
	}
	u = q3
	goto b2
b3:
	if u == 0 {
		goto gh
	}
	gU = z + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if b2 != 0 {
		goto gi
	}
gj:
	*(*int32)(unsafe.Add(a, uint32(gU))) = 0
	goto b4
gh:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = ae
	goto A
gi:
	dZ = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if d0 != 0 {
		goto gk
	}
gl:
	if dZ != 0 {
		goto gm
	}
gn:
	m.StepsLeft = b - 1
	Fn2673(m, b2)
	a = m.M
	b = m.StepsLeft
	goto gj
gk:
	*(*int32)(unsafe.Add(a, uint32(d0+4))) = dZ
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(dZ+8))) = d0
	goto gn
b5:
	d1 = 0
	q7 = m.G1
	if q7 == 2 {
		goto gp
	}
	aW = u
	b4 = z
	d2 = d1
	d3 = d1
gq:
	rg = m.G1
	if rg == 2 {
		goto gr
	}
	d4 = d1
gs:
	rn = m.G1
	if rn == 0 {
		goto gt
	}
gu:
	ro = m.G1
	gV = 0
	if base.B2i32(ro == gV)|base.B2i32(d4 == gV) != 0 {
		goto gv
	}
	W = d2
gw:
	rr = m.G1
	if rr == 0 {
		goto gx
	}
	aX = aW
	d5 = d3
gy:
	rt = m.G1
	if aX != 0 {
		goto gz
	}
	gY = 1
gA:
	if gY != 0 {
		goto gB
	}
	d8 = aX
gC:
	ry = m.G1
	if ry == 0 {
		goto gD
	}
x:
	rI = m.G1
	if rI == 1 {
		d = z
		e = u
		f = y
		g = n
		h = J
		i = q
		j = ae
		k = 28
		goto a
	}
	goto b6
gp:
	q8 = m.G2
	q9 = m.G2
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q8))) = ra - 16
	rb = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(rb)))
	rc = *(*int32)(unsafe.Add(a, uint32(b3)))
	rd = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	re = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	rf = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aW = rc
	b4 = rf
	d2 = rd
	d3 = re
	goto gq
U:
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(rA))) = g3
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD + 4
	rE = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = g0
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = g2
	rF = m.G2
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = rH + 16
	goto x
gr:
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj - 4
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	d4 = rm
	goto gs
gt:
	switch aW {
	case 0, 10:
		goto x
	default:
	}
	goto gu
gv:
	gW = 1
	m.StepsLeft = b - 1
	rp = Fn2663(m, gW, 12)
	a = m.M
	b = m.StepsLeft
	rq = m.G1
	if rq == gW {
		g0 = aW
		g1 = d2
		g2 = d3
		g3 = 0
		goto U
	}
	W = rp
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(W))) = b4
	gX = aW + 44
	rs = *(*int32)(unsafe.Add(a, uint32(gX)))
	aX = rs
	d5 = gX
	goto gy
gz:
	gY = rt
	goto gA
gB:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(d4 == 1) != 0 {
		goto gE
	}
	d7 = aX
gF:
	rx = m.G1
	if rx == 0 {
		goto gG
	}
gH:
	d8 = d7
	goto gC
gE:
	d6 = 1
	m.StepsLeft = b - 1
	rv = Fn2663(m, d6, 12)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == d6 {
		g0 = aX
		g1 = W
		g2 = d5
		g3 = d6
		goto U
	}
	d7 = rv
	goto gF
gG:
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7
	goto gH
gD:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = d8
	gZ = d8 + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d9
	if d9 != 0 {
		goto gI
	}
gJ:
	*(*int32)(unsafe.Add(a, uint32(b4+48))) = W
	*(*int32)(unsafe.Add(a, uint32(gZ))) = W
	goto x
gI:
	*(*int32)(unsafe.Add(a, uint32(d9+8))) = W
	goto gJ
b7:
	*(*int32)(unsafe.Add(a, uint32(ae))) = u
	ea = u & 3
	if ea != 0 {
		af = ea
		goto A
	}
	eb = ea
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2721(m, z, u)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		d = z
		e = u
		f = y
		g = n
		h = J
		i = q
		j = eb
		k = 29
		goto a
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1663(m, z)
	a = m.M
	b = m.StepsLeft
	rN = m.G1
	if rN == 1 {
		d = z
		e = u
		f = y
		g = n
		h = J
		i = q
		j = af
		k = 30
		goto a
	}
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(u+60))) = p
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2721(m, u, p)
	a = m.M
	b = m.StepsLeft
	rQ = m.G1
	if rQ == 1 {
		d = z
		e = u
		f = y
		g = n
		h = J
		i = q
		j = af
		k = 31
		goto a
	}
	goto cg
ch:
	aq = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aq == 0 {
		aY = z
		aZ = u
		a0 = aq
		a1 = af
		goto k
	}
	g4 = base.B2i32(p != aq)
	if p != aq {
		z = u
		gR = g4
		J = aq
		gS = af
		goto bY
	}
	g5 = u
	g6 = g4
	g7 = aq
	goto ci
cj:
	m.StepsLeft = b - 1
	rT = Fn2883(m, q, p, y)
	a = m.M
	b = m.StepsLeft
	rU = m.G1
	if rU == 1 {
		d = aY
		e = aZ
		f = y
		g = n
		h = a0
		i = q
		j = a1
		k = 32
		goto a
	}
	goto ck
cl:
	rW = m.G1
	if rW == 2 {
		goto gK
	}
	g8 = 0
	g9 = A
	K = b6
	ha = A
	hb = A
	b7 = a2
gL:
	r7 = m.G1
	if r7 == 2 {
		goto gM
	}
	as = A
gN:
	se = m.G1
	if se == 0 {
		goto gO
	}
	b8 = g8
	b9 = g9
	X = ha
	a3 = hb
gP:
	sk = m.G1
	if sk == 0 {
		goto gQ
	}
	ca = b8
	ek = b9
gR:
	sm = m.G1
	hj = 0
	if base.B2i32(sm == hj)|base.B2i32(as == hj) != 0 {
		goto gS
	}
	Y = ek
gT:
	sp = m.G1
	if sp == 0 {
		goto gU
	}
	cb = ca
gV:
	sq = m.G1
	if sq == 0 {
		goto gW
	}
	em = cb
gX:
	sr = m.G1
	if base.B2i32(sr == 0)|base.B2i32(as == 1) != 0 {
		goto gY
	}
gZ:
	en = em
V:
	st = m.G1
	if st == 0 {
		goto g0
	}
	cd = en
	er = K
g1:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(as == 2) != 0 {
		goto g2
	}
	hq = cd
g3:
	sE = m.G1
	if sE == 0 {
		goto g4
	}
	es = hq
	et = Y
	eu = er
g5:
	sF = m.G1
	if base.B2i32(sF == 0)|base.B2i32(as == 3) != 0 {
		goto g6
	}
g7:
	sH = m.G1
	if sH == 0 {
		goto g8
	}
	hr = es
	hs = et
	ht = eu
g9:
	sI = m.G1
	if base.B2i32(sI == 0)|base.B2i32(as == 4) != 0 {
		goto ha
	}
hb:
	te = m.G1
	if te == 0 {
		goto hc
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ - 24
	r0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	r2 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	r5 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	g8 = r6
	g9 = r2
	K = r5
	ha = r3
	hb = r4
	b7 = r1
	goto gL
W:
	to = m.G1
	if to == 1 {
		d = ec
		e = ed
		f = ee
		g = a2
		h = ef
		i = b6
		j = eg
		k = 33
		goto a
	}
	goto cm
b:
	tf = m.G2
	tg = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = a7
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 4
	tk = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(tk)))
	*(*int32)(unsafe.Add(a, uint32(au))) = b7
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = a3
	tl = m.G2
	tm = m.G2
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	*(*int32)(unsafe.Add(a, uint32(tl))) = tn + 24
	goto W
gM:
	r8 = m.G2
	r9 = m.G2
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r8))) = sa - 4
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	as = sd
	goto gN
gO:
	sf = m.G0
	hc = 16
	hd = sf - hc
	m.G0 = hd
	he = *(*int32)(unsafe.Add(a, _consts[20]))
	sg = *(*int32)(unsafe.Add(a, uint32(he+8)))
	eh = *(*int32)(unsafe.Add(a, uint32(sg+hc)))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if sh&2 == 0 {
		goto hd
	}
	hg = eh
he:
	hh = *(*int32)(unsafe.Add(a, uint32(hg-4)))
	b8 = hh
	b9 = base.B2i32(hh&3 != 1)
	X = hd
	a3 = he
	goto gP
hd:
	hf = eh
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	si = *(*int32)(unsafe.Add(a, uint32(hf-4)))
	ei = si & -4
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if sj&2 == 0 {
		hf = ei
		goto hf
	}
	hg = ei
	goto he
gQ:
	if b9 != 0 {
		es = b8
		et = b9
		eu = K
		goto g5
	}
	ej = b8 & -4
	hi = *(*int32)(unsafe.Add(a, uint32(ej)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = hi
	tz = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(X))) = tz
	sl = *(*int32)(unsafe.Add(a, uint32(ej+4)))
	ca = sl
	ek = hi
	goto gR
gS:
	hk = 1
	hl = 0
	m.StepsLeft = b - 1
	sn = Fn6320(m, a3, b7, ca, hk, hl)
	a = m.M
	b = m.StepsLeft
	so = m.G1
	if so == hk {
		a4 = ca
		a5 = ek
		a6 = K
		a7 = hl
		goto b
	}
	Y = sn
	goto gT
gU:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = K
	cb = base.B2i32(K == 0)
	goto gV
gW:
	if cb != 0 {
		en = cb
		goto V
	}
	el = K & 3
	if el != 0 {
		en = el
		goto V
	}
	em = el
	goto gX
gY:
	m.StepsLeft = b - 1
	Fn2721(m, Y, K)
	a = m.M
	b = m.StepsLeft
	hm = 1
	ss = m.G1
	if ss == hm {
		a4 = em
		a5 = Y
		a6 = K
		a7 = hm
		goto b
	}
	goto gZ
g0:
	su = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	at = *(*int32)(unsafe.Add(a, uint32(su+16)))
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if sv&2 == 0 {
		goto hg
	}
	cc = at
hh:
	*(*int32)(unsafe.Add(a, uint32(cc-4))) = X | 1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if sy&2 == 0 {
		goto hi
	}
	hp = at
hj:
	eq = *(*int32)(unsafe.Add(a, uint32(hp-4)))
	if eq == 0 {
		hr = eq
		hs = Y
		ht = cc
		goto g9
	}
	cd = eq
	er = cc
	goto g1
hg:
	hn = at
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sw = *(*int32)(unsafe.Add(a, uint32(hn-4)))
	eo = sw & -4
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if sx&2 == 0 {
		hn = eo
		goto hk
	}
	cc = eo
	goto hh
hi:
	ho = at
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ho-4)))
	ep = sz & -4
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if sA&2 == 0 {
		ho = ep
		goto hl
	}
	hp = ep
	goto hj
g2:
	ce = 0
	m.StepsLeft = b - 1
	sC = Fn6301(m, a3, cd, ce, X, ce, Y, ce, ce)
	a = m.M
	b = m.StepsLeft
	sD = m.G1
	if sD == 1 {
		a4 = cd
		a5 = Y
		a6 = er
		a7 = 2
		goto b
	}
	hq = sC
	goto g3
g4:
	m.G0 = X + 16
	goto W
g6:
	m.StepsLeft = b - 1
	Fn2330(m, 16869109, 0)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		a4 = es
		a5 = et
		a6 = eu
		a7 = 3
		goto b
	}
	goto g7
g8:
	base.Wasm_trap_unreachable()
	for {
	}
ha:
	hu = 2
	hv = 0
	sJ = m.G1
	if sJ == hu {
		goto hm
	}
	cf = 16826544
	ew = hu
	ex = hv
hn:
	sR = m.G1
	if sR == 2 {
		goto ho
	}
	ey = hv
hp:
	sY = m.G1
	hw = 0
	if base.B2i32(sY == hw)|base.B2i32(ey == hw) != 0 {
		goto hq
	}
	ez = cf
hr:
	s1 = m.G1
	if base.B2i32(s1 == 0)|base.B2i32(ey == 1) != 0 {
		goto hs
	}
ht:
	s3 = m.G1
	if s3 == 0 {
		goto hu
	}
hv:
	td = m.G1
	if td == 1 {
		a4 = hr
		a5 = hs
		a6 = ht
		a7 = 4
		goto b
	}
	goto hb
hm:
	sK = m.G2
	sL = m.G2
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM - 12
	sN = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(sN)))
	sO = *(*int32)(unsafe.Add(a, uint32(ev)))
	sP = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	cf = sO
	ew = sP
	ex = sQ
	goto hn
X:
	s4 = m.G2
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = hz
	s6 = m.G2
	s7 = m.G2
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s8 + 4
	s9 = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hy
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(eA)+8)) = ex
	ta = m.G2
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tc + 12
	goto hv
ho:
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU - 4
	sV = m.G2
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	ey = sX
	goto hp
hq:
	m.StepsLeft = b - 1
	sZ = Fn6376(m, cf, ew, ex)
	a = m.M
	b = m.StepsLeft
	s0 = m.G1
	if s0 == 1 {
		hy = cf
		hz = 0
		goto X
	}
	ez = sZ
	goto hr
hs:
	m.StepsLeft = b - 1
	Fn2434(m, ez)
	a = m.M
	b = m.StepsLeft
	hx = 1
	s2 = m.G1
	if s2 == hx {
		hy = ez
		hz = hx
		goto X
	}
	goto ht
hu:
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	m.G0 = aw + 16
	m.StepsLeft = b
	return a2
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ja, jb, jc, jd, je, L, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var aF, J, N, O, a3, eB, eC, a4, a5, jo, jp, jq, jr, js, jt, ju int32
	var P, jv, jw, eD, aG, F, jx, eE, jy, eF, eG, jz, jA, ci, jB, Q int32
	var jC, eH, jD, jE, jF, jG, jH, eI, jI, jJ, ad, eJ, jK, jL, jM, jN int32
	var jO, jP, jQ, eK, jR, jS, cj, jT, jU, ck, jV, eL, eM, jW, jX, eN int32
	var eO, jY, jZ, j0, j1, j2, j3, j4, eP, j5, j6, j7, eQ, eR, j8, R int32
	var j9, eS, ka, eT, kb, eU, a6, as, ae, kc, eV, eW, a7, kd, eX, ke int32
	var kf, kg, kh, ki, eY, kj, kk, a8, eZ, kl, km, kn, ko, kp, kq, kr int32
	var e0, ks, kt, a9, ba, ku, e1, kv, kw, e2, kx, ky, kz, kA, kB, kC int32
	var kD, e3, kE, kF, kG, e4, kH, bb, kI, kJ, kK, bc, kL, e5, e6, e7 int32
	var cl, at, au, kM, e8, kN, e9, aH, kO, kP, kQ, kR, kS, kT, z, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, af, fa, fb, fc int32
	var fd, fe, ff, fg, av, fh, cm, fi, fj, k7, k8, k9, la, lb, lc, ld int32
	var fk, le, fl, fm, fn, c, lf, fo, fp, bd, be, cn, lg, fq, co, fr int32
	var fs, ft, fu, bf, fv, fw, fx, fy, fz, fA, cp, fB, bg, A, bh, t int32
	var aI, Y, G, Z, bi, ag, lh, fC, li, x, cq, lj, cr, fD, lk, fE int32
	var fF, fG, ll, cs, ct, fH, aJ, fI, aK, fJ, fK, aL, fL, ah, cu, fM int32
	var cv, fN, fO, fP, cw, cx, fQ, cy, fR, bj, fS, aa, cz, fT, S, bk int32
	var lm, ln, fU, lo, lp, lq, fV, fW, lr, bl, ai, fX, cA, ls, cB, y int32
	var H, C, aw, lt, fY, lu, lv, fZ, bm, lw, bn, bo, aj, lx, f0, ly int32
	var lz, ak, lA, f1, lB, f2, f3, f4, aM, lC, ax, lD, cC, f5, f6, cD int32
	var f7, cE, lE, cF, f8, f9, cG, lF, ga, gb, lG, T, bp, lH, cH, lI int32
	var cI, cJ, lJ, gc, gd, cK, lK, cL, ge, gf, gg, gh, cM, gi, lL, gj int32
	var lM, gk, cN, gl, lN, lO, gm, cO, cP, lP, cQ, lQ, cR, lR, cS, lS int32
	var cT, ay, gn, gp, gq, gr, cU, gs, gt, gu, cV, gv, gw, lT, aN, cW int32
	var bq, cX, gx, br, lU, gy, gz, gA, gB, gC, gD, cY, gE, gF, aO, bs int32
	var cZ, gG, lV, lW, az, c0, gH, c1, gI, lX, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, lY, gJ, gK, gL, al, am, an, ao, ap, aq, ab, ar, lZ, da int32
	var db, gM, l4, bt, bu, l5, gN, dc, dd, l6, gO, K, l7, l8, l9, ma int32
	var mb, mc, md, B, me, mf, mg, de, df, dg, dh, gP, di, gQ, dj, dk int32
	var dl, gR, mh, ac, aA, f, g, bv, U, u, d, v, w, mi, mj, bw int32
	var mk, gS, ml, bx, mm, mn, mo, by, mp, gT, gU, dm, mq, mr, ms, dn int32
	var mt, do, bz, mu, mv, mw, bA, dp, mx, my, mz, mA, mB, mC, dq, mD int32
	var mE, mF, bB, dr, ds, mG, mH, mI, mJ, mK, mL, mM, dt, mN, gV, mO int32
	var mP, du, mQ, gW, mR, mS, gX, gY, mT, mU, mV, mW, mX, mY, dv, mZ int32
	var m0, m1, m2, m3, gZ, dw, e, m4, m5, bC, m6, bD, m7, g0, bE, m8 int32
	var dx, aB, g1, g2, g3, g4, dy, g5, g6, g7, dz, g8, g9, m9, aP, ha int32
	var aQ, na, aC, nb, nc, nd, ne, nf, bF, ng, nh, ni, nj, hb, hc, hd int32
	var he, nk, nl, nm, nn, no, np, nq, hf, nr, ns, dA, bG, hg, dB, dC int32
	var aR, dD, hh, nt, bH, nu, hi, nv, nw, dE, nx, hj, hk, hl, hm, hn int32
	var dF, ny, nz, nA, ho, nB, nC, nD, nE, nF, nG, bI, nH, nI, nJ, hp int32
	var nK, bJ, nL, hq, nM, nN, nO, nP, nQ, bK, nR, nS, nT, nU, bL, dG int32
	var dH, hr, nV, nW, nX, nY, nZ, n0, n1, hs, n2, n3, dI, n4, ht, n5 int32
	var n6, hu, n7, n8, n9, oa, ob, oc, od, bM, oe, of, og, hv, oh, aD int32
	var oi, dJ, oj, ok, hw, bN, D, ol, om, on, dK, oo, bO, op, oq, or int32
	var bP, bQ, os, ot, ou, ov, ow, ox, dL, oy, oz, oA, bR, dM, dN, oB int32
	var oC, oD, oE, oF, oG, oH, dO, oI, hx, oJ, oK, dP, oL, hy, oM, oN int32
	var hz, hA, oO, oP, oQ, oR, oS, oT, dQ, oU, oV, oW, oX, oY, I, hB int32
	var oZ, o0, aS, hC, o1, hD, o2, o3, o4, o5, o6, hE, o7, o8, bS, hF int32
	var o9, bT, pa, pb, pc, pd, pe, pf, pg, ph, hG, pi, pj, dR, pk, hH int32
	var pl, pm, dS, pn, po, pp, pq, pr, ps, hI, pt, pu, pv, hJ, pw, bU int32
	var px, hK, dT, py, pz, pA, aT, pB, hL, pC, hM, pD, pE, pF, pG, pH int32
	var dU, pI, pJ, pK, bV, dV, dW, pL, pM, pN, pO, pP, pQ, pR, pS, hN int32
	var hO, pT, pU, hP, pV, pW, pX, pY, pZ, p0, p1, dX, p2, p3, p4, hQ int32
	var p5, hR, bW, p6, p7, p8, p9, qa, qb, hS, qc, qd, aU, aV, qe, qf int32
	var qg, qh, qi, qj, qk, dY, ql, hT, qm, hU, hV, qn, qo, dZ, qp, bX int32
	var qq, qr, d0, qs, qt, hW, qu, hX, qv, hY, hZ, h0, qw, qx, qy, qz int32
	var qA, qB, h1, qC, qD, qE, d1, qF, h2, E, bY, qG, bZ, qH, qI, qJ int32
	var qK, qL, b0, qM, qN, qO, qP, V, h3, h4, d2, qQ, qR, qS, qT, qU int32
	var qV, qW, d3, qX, h5, b1, d4, qY, h6, h7, b2, d5, qZ, h8, d6, q0 int32
	var h9, q1, q2, d7, q3, ia, q4, q5, q6, q7, ib, b3, d8, d9, q8, q9 int32
	var ic, ra, ea, rb, rc, id, rd, ie, ig, ih, ii, re, rf, rg, rh, ri int32
	var rj, b4, rk, rl, rm, ij, rn, eb, ro, rp, b5, ik, rq, aE, rr, rs int32
	var rt, ru, rv, b6, rw, rx, ry, rz, il, im, in, io, rA, rB, rC, rD int32
	var rE, rF, rG, ip, rH, rI, ec, b7, iq, ed, ee, aW, ef, ir, rJ, b8 int32
	var rK, is, rL, rM, eg, rN, it, iu, iv, iw, ix, eh, rO, rP, rQ, iy int32
	var rR, rS, rT, rU, rV, rW, b9, rX, rY, rZ, iz, r0, ca, r1, r2, r3 int32
	var r4, r5, r6, iA, r7, r8, aX, aY, r9, sa, sb, sc, sd, se, sf, ei int32
	var sg, iB, sh, iC, iD, si, sj, ej, sk, cb, sl, sm, ek, sn, so, iE int32
	var sp, iF, sq, iG, iH, iI, sr, ss, st, su, sv, sw, iJ, sx, sy, sz int32
	var el, sA, em, sB, cc, sC, sD, sE, sF, sG, cd, sH, sI, sJ, sK, W int32
	var iK, iL, en, sL, sM, sN, sO, sP, sQ, sR, eo, sS, iM, ce, ep, sT int32
	var iN, iO, cf, eq, sU, iP, er, sV, iQ, sW, sX, es, sY, iR, sZ, s0 int32
	var s1, s2, iS, cg, et, eu, s3, s4, iT, s5, ev, s6, s7, iU, s8, iV int32
	var iW, iX, iY, s9, ta, tb, tc, td, te, ch, tf, tg, th, iZ, ti, ew int32
	var tj, tk, ex, tl, tm, tn, to, tp, tq, i0, tr, ts, aZ, a0, tt, tu int32
	var tv, tw, tx, ty, tz, ey, tA, i1, tB, i2, i3, tC, tD, i4, tE, ez int32
	var tF, tG, eA, tH, tI, i5, tJ, tK, i6, i7, i8, tL, tM, tN, tO, tP int32
	var tQ, i9, tR, tS, tT, tU, tV, a1, a2, tW, h, i, j, k, l, n int32
	var o, p, q, r, tX, tY, tZ, t0, t1, t2, X, t3, t4, t5 int32
	_ = tI
	s = 0
	ja = m.G1
	if ja == 2 {
		goto W
	}
	aF = l0
	J = l1
	N = l2
	O = l3
	a3 = s
	eB = s
	eC = s
	a4 = s
	a5 = s
X:
	jo = m.G1
	if jo == 2 {
		goto Y
	}
	P = s
Z:
	jv = m.G1
	if jv == 0 {
		goto aa
	}
	aG = eB
	F = eC
ab:
	jx = m.G1
	if aG != 0 {
		goto ac
	}
	eE = 1
ad:
	if eE != 0 {
		goto ae
	}
	Q = aF
af:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(P == 1) != 0 {
		goto ag
	}
	R = aG
ah:
	j9 = m.G1
	if j9 == 0 {
		goto ai
	}
	a6 = a3
	as = a4
	ae = a5
aj:
	kc = m.G1
	if kc == 0 {
		goto ak
	}
	a7 = a6
al:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(P == 2) != 0 {
		goto am
	}
	bb = R
an:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(P == 3) != 0 {
		goto ao
	}
	bc = bb
ap:
	kL = m.G1
	if kL == 0 {
		goto aq
	}
	e6 = a7
	e7 = as
ar:
	cl = e6
	at = bc
	au = e7
r:
	kM = m.G1
	if kM == 0 {
		goto as
	}
	aH = cl
at:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(P == 4) != 0 {
		goto au
	}
	ac = Q
	aA = J
	f = N
	g = O
	bv = aH
	U = at
	u = P
	d = F
	v = au
	w = ae
av:
	mi = m.G1
	if mi == 0 {
		goto aw
	}
	bw = bv
ax:
	mk = m.G1
	if mk == 0 {
		goto ay
	}
	bx = bw
az:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(u == 5) != 0 {
		goto aA
	}
	by = bx
aB:
	mp = m.G1
	if mp == 0 {
		goto aC
	}
	gU = by
aD:
	dm = gU
aE:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(u == 6) != 0 {
		goto aF
	}
	dn = ac
aG:
	mt = m.G1
	if mt == 0 {
		a1 = dn
		a2 = d
		goto f
	}
	do = dn
	bz = dm
s:
	mu = m.G1
	if mu == 0 {
		goto aH
	}
	bA = do
	dp = aA
aI:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(u == 7) != 0 {
		goto aJ
	}
aK:
	m3 = m.G1
	if m3 == 0 {
		goto aL
	}
	gZ = bA
	dw = dp
	e = bz
aM:
	m4 = m.G1
	if m4 == 0 {
		goto aN
	}
	aQ = gZ
aO:
	na = m.G1
	if base.B2i32(na == 0)|base.B2i32(u == 8) != 0 {
		goto aP
	}
	bJ = dw
aQ:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(u == 9) != 0 {
		goto aR
	}
	aD = aQ
aS:
	oi = m.G1
	if oi == 0 {
		goto aT
	}
	bN = bJ
	D = U
aU:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(u == 10) != 0 {
		goto aV
	}
	dK = bN
aW:
	oo = m.G1
	if oo != 0 {
		goto aX
	}
	bO = base.B2i32(0 <= dK)
aY:
	op = m.G1
	if op == 0 {
		goto aZ
	}
	bP = aD
	bQ = bO
a0:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(u == 11) != 0 {
		goto a1
	}
a2:
	oY = m.G1
	if oY == 0 {
		goto a3
	}
	I = bP
	hB = bQ
a4:
	oZ = m.G1
	o0 = m.G1
	if o0 != 0 {
		goto a5
	}
	aS = base.B2i32(f == 0)
a6:
	if aS != 0 {
		goto a7
	}
	hC = 1
a8:
	if hC == 0 {
		E = I
		bY = aS
		goto t
	}
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(u == 12) != 0 {
		goto a9
	}
	bU = aS
ba:
	px = m.G1
	if px == 0 {
		goto bb
	}
	dT = bU
bc:
	py = m.G1
	if base.B2i32(py == 0)|base.B2i32(u == 13) != 0 {
		goto bd
	}
	aT = dT
be:
	pB = m.G1
	if aT != 0 {
		goto bf
	}
	hL = 1
bg:
	if hL != 0 {
		goto bh
	}
	bW = I
bi:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(u == 15) != 0 {
		goto bj
	}
	h2 = aT
bk:
	E = bW
	bY = h2
t:
	qG = m.G1
	if base.B2i32(qG == 0)|base.B2i32(u == 16) != 0 {
		goto bl
	}
	eb = bY
bm:
	ro = m.G1
	rp = m.G1
	if rp != 0 {
		goto bn
	}
	b5 = base.B2i32(eb != 3145728)
bo:
	if b5 != 0 {
		goto bp
	}
	ik = 1
bq:
	if ik == 0 {
		goto k
	}
	rq = m.G1
	if base.B2i32(rq == 0)|base.B2i32(u == 17) != 0 {
		goto br
	}
	ca = b5
bs:
	r1 = m.G1
	if base.B2i32(r1 == 0)|base.B2i32(u == 18) != 0 {
		goto bt
	}
	em = ca
bu:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(u == 19) != 0 {
		goto bv
	}
	ew = em
bw:
	tj = m.G1
	if tj == 0 {
		goto bx
	}
	ex = ew
by:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(u == 20) != 0 {
		goto bz
	}
k:
	tV = m.G1
	if tV == 0 {
		goto bA
	}
bB:
	a1 = E
	a2 = d
f:
	tW = m.G1
	if tW == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 36
	je = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(L)))
	jg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(L)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	jk = *(*int32)(unsafe.Add(a, uint32(L)+24))
	jl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	jm = *(*int32)(unsafe.Add(a, uint32(L)+32))
	jn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aF = jf
	J = jn
	N = jg
	O = jh
	a3 = ji
	eB = jj
	eC = jk
	a4 = jl
	a5 = jm
	goto X
a:
	tX = m.G2
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = r
	tZ = m.G2
	t0 = m.G2
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	*(*int32)(unsafe.Add(a, uint32(tZ))) = t1 + 4
	t2 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(t2)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = q
	t3 = m.G2
	t4 = m.G2
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(t3))) = t5 + 36
	m.StepsLeft = b
	return 0
Y:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 4
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	P = ju
	goto Z
aa:
	jw = m.G0
	eD = jw - 160
	m.G0 = eD
	aG = base.B2i32(O != 1)
	F = eD
	goto ab
ac:
	eE = jx
	goto ad
ae:
	jy = m.G1
	eF = 0
	if base.B2i32(jy == eF)|base.B2i32(P == eF) != 0 {
		goto bD
	}
	ci = aF
bE:
	jB = m.G1
	if jB == 0 {
		a1 = ci
		a2 = F
		goto f
	}
	Q = ci
	goto af
bD:
	eG = 1
	m.StepsLeft = b - 1
	jz = Fn2518(m, aF, J, N, eG)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == eG {
		h = aF
		i = J
		j = N
		k = O
		l = a3
		n = aG
		o = F
		p = a4
		q = a5
		r = 0
		goto a
	}
	ci = jz
	goto bE
ag:
	eH = 0
	jD = m.G1
	if jD == 2 {
		goto bF
	}
	ad = J
	eJ = eH
bG:
	jK = m.G1
	if jK == 2 {
		goto bH
	}
	eK = eH
bI:
	jR = m.G1
	if jR == 0 {
		goto bJ
	}
	cj = eJ
bK:
	jT = m.G1
	if jT == 0 {
		goto bL
	}
	ck = cj
bM:
	jV = m.G1
	eL = 0
	if base.B2i32(jV == eL)|base.B2i32(eK == eL) != 0 {
		goto bN
	}
	eN = ad
bO:
	eO = eN
bP:
	jY = m.G1
	if jY == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	eR = 1
	j8 = m.G1
	if j8 == eR {
		h = Q
		i = J
		j = N
		k = O
		l = a3
		n = aG
		o = F
		p = a4
		q = a5
		r = eR
		goto a
	}
	R = eQ
	goto ah
bF:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 8
	jH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(eI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	ad = jI
	eJ = jJ
	goto bG
bR:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = 0
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ad
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = ck
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 8
	eQ = 0
	goto u
bH:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	eK = jQ
	goto bI
bJ:
	jS = *(*int32)(unsafe.Add(a, uint32(ad)))
	cj = base.B2i32(jS&51200 == 2048)
	goto bK
bL:
	if cj != 0 {
		eO = ad
		goto bP
	}
	m.StepsLeft = b - 1
	jU = Fn4032(m, ad)
	a = m.M
	b = m.StepsLeft
	ck = jU
	goto bM
bN:
	eM = 1
	m.StepsLeft = b - 1
	jW = Fn5223(m, ck, ad, eM)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == eM {
		goto bR
	}
	eN = jW
	goto bO
bQ:
	eQ = eO
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R
	eS = R + 12
	ka = *(*int32)(unsafe.Add(a, uint32(R)))
	eT = ka & 8192
	if eT != 0 {
		goto bS
	}
	eU = eS
bT:
	a6 = eU
	as = eT
	ae = base.B2i32(Q == 2)
	goto aj
bS:
	kb = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = kb
	goto bT
ak:
	if ae != 0 {
		cl = a6
		at = R
		au = as
		goto r
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	eW = base.B2i32(eV == 47)
	if eV == 47 {
		cl = eW
		at = R
		au = as
		goto r
	}
	a7 = eW
	goto al
am:
	eX = 0
	ke = m.G1
	if ke == 2 {
		goto bU
	}
	a8 = R
	eZ = eX
bV:
	kl = m.G1
	if kl == 2 {
		goto bW
	}
	e0 = eX
bX:
	ks = m.G1
	if ks == 0 {
		goto bY
	}
	ba = eZ
bZ:
	ku = m.G1
	e1 = 0
	if base.B2i32(ku == e1)|base.B2i32(e0 == e1) != 0 {
		goto b0
	}
	e2 = a8
b1:
	kx = m.G1
	if kx == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kH = m.G1
	if kH == 1 {
		h = Q
		i = J
		j = N
		k = O
		l = a7
		n = R
		o = F
		p = as
		q = ae
		r = 2
		goto a
	}
	bb = e4
	goto an
bU:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(eY)))
	kk = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	a8 = kj
	eZ = kk
	goto bV
b3:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = 0
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = a8
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = ba
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 8
	e4 = 0
	goto v
bW:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	e0 = kr
	goto bX
bY:
	kt = m.G0
	a9 = kt - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(a9))) = Q
	ba = a9
	goto bZ
b0:
	m.StepsLeft = b - 1
	kv = Fn1388(m, 2, ba)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		goto b3
	}
	e2 = kv
	goto b1
b2:
	m.G0 = ba + 16
	e4 = e2
	goto v
ao:
	m.StepsLeft = b - 1
	kJ = Fn2519(m, bb)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		h = Q
		i = J
		j = N
		k = O
		l = a7
		n = bb
		o = F
		p = as
		q = ae
		r = 3
		goto a
	}
	bc = kJ
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bc
	e5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	e6 = e5
	e7 = e5 & 8192
	goto ar
as:
	e8 = at + 12
	if au != 0 {
		goto b4
	}
	e9 = e8
b5:
	aH = e9
	goto at
b4:
	kN = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = kN
	goto b5
au:
	kP = m.G1
	if kP == 2 {
		goto b6
	}
	af = aH
	fa = s
	fb = s
	fc = s
	fd = s
	fe = s
	ff = s
	fg = s
	av = s
	fh = s
	cm = s
	fi = s
	fj = s
b7:
	k7 = m.G1
	if k7 == 2 {
		goto b8
	}
	fk = s
b9:
	le = m.G1
	if le == 0 {
		goto ca
	}
	fn = fb
	c = fc
cb:
	lf = m.G1
	if lf == 0 {
		goto cc
	}
	be = fn
	cn = fe
cd:
	lg = m.G1
	if lg == 0 {
		goto ce
	}
	fv = fa
	fw = be
	fx = fd
	fy = cn
	fz = ff
	fA = fg
	cp = fh
	fB = fi
cf:
	bg = af
	A = fv
	bh = fw
	t = fx
	aI = fy
	Y = fz
	G = fA
	Z = cm
	bi = fB
	ag = fj
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lh = m.G1
	if lh == 0 {
		goto cg
	}
	x = bg
	cq = bh
ch:
	lj = m.G1
	if lj == 0 {
		goto ci
	}
	S = cq
	bk = aI
cj:
	lm = m.G1
	if lm == 0 {
		goto ck
	}
	cB = x
	y = A
	H = bk
	C = Z
	aw = ag
cl:
	lt = m.G1
	if lt == 0 {
		goto cm
	}
	bo = cB
	aj = aw
cn:
	lx = m.G1
	f0 = 0
	if base.B2i32(lx == f0)|base.B2i32(fk == f0) != 0 {
		goto co
	}
	ak = bo
cp:
	lA = m.G1
	if lA == 0 {
		goto cq
	}
	f3 = ak
cr:
	f4 = f3
	aM = aj
cs:
	lC = m.G1
	if lC == 0 {
		goto ct
	}
	f9 = f4
	cG = aM
cu:
	lF = m.G1
	if lF == 0 {
		goto cv
	}
	T = f9
	bp = cG
cw:
	lH = m.G1
	if lH == 0 {
		goto cx
	}
	gf = T
	gg = y
	gh = H
	cM = C
	gi = bp
cy:
	lL = m.G1
	if lL == 0 {
		goto cz
	}
	c4 = gf
	c5 = gg
	c6 = t
	c7 = gh
	c8 = cM
	c9 = gi
w:
	lY = m.G1
	if lY == 0 {
		goto cA
	}
	gK = c6
	gL = Y
cB:
	al = c4
	am = c5
	an = gK
	ao = c7
	ap = gL
	aq = G
	ab = c8
	ar = c9
d:
	lZ = m.G1
	if lZ == 0 {
		goto cC
	}
	bt = al
	bu = ab
m:
	l5 = m.G1
	if l5 != 0 {
		goto cD
	}
	gN = 18760052
cE:
	dc = bt
	dd = gN
x:
	l6 = m.G1
	if l6 == 0 {
		goto cF
	}
	gO = dc
cG:
	K = gO
b:
	l7 = m.G1
	if l7 == 0 {
		goto cH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mh = m.G1
	if mh == 1 {
		h = de
		i = df
		j = dg
		k = dh
		l = gP
		n = di
		o = dj
		p = dk
		q = dl
		r = 4
		goto a
	}
	ac = de
	aA = df
	f = dg
	g = dh
	bv = gR
	U = di
	u = gQ
	d = dj
	v = dk
	w = dl
	goto av
b6:
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS - 52
	kT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = *(*int32)(unsafe.Add(a, uint32(z)))
	kV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	kZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	k1 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+36))
	k3 = *(*int32)(unsafe.Add(a, uint32(z)+40))
	k4 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	k5 = *(*int32)(unsafe.Add(a, uint32(z)+48))
	k6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	af = kU
	fa = kV
	fb = kW
	fc = kX
	fd = kY
	fe = kZ
	ff = k0
	fg = k1
	av = k6
	fh = k2
	cm = k3
	fi = k4
	fj = k5
	goto b7
cI:
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = 0
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 4
	md = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = cp
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = aj
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 52
	de = Q
	df = J
	dg = N
	dh = O
	gP = aH
	di = at
	gQ = P
	dj = F
	dk = au
	dl = ae
	gR = 0
	goto y
b8:
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la - 4
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	fk = ld
	goto b9
ca:
	fl = m.G0
	fm = fl - 8208
	m.G0 = fm
	fn = fl
	c = fm
	goto cb
cc:
	if af == 0 {
		goto cJ
	}
	fo = 4097
	m.StepsLeft = b - 1
	fp = Fn7283(m, af, 0, fo)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		goto cK
	}
	bd = fo
cL:
	if bd == 0 {
		goto cM
	}
	be = bd
	cn = base.B2i32(4096 <= uint32(bd))
	goto cd
cJ:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	K = 0
	goto b
cK:
	bd = fp - af
	goto cL
cM:
	*(*int32)(unsafe.Add(a, _consts[38])) = 44
	K = 0
	goto b
ce:
	if cn != 0 {
		bt = af
		bu = cm
		goto m
	}
	fq = 4096 - be
	co = be + 1
	fr = 0
	fs = base.B2i32(co == fr)
	if fs == fr {
		goto cN
	}
	fu = fs
cO:
	bf = 0
	fv = fq
	fw = co
	fx = bf
	fy = fu
	fz = bf
	fA = bf
	cp = c - 1
	fB = bf
	goto cf
cN:
	ft = fq + (c + 4096)
	base.MemoryCopy(m, ft, af, co)
	fu = ft
	goto cO
cg:
	fC = A + (c + 4096)
	li = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	x = fC
	cq = base.B2i32(li != 47)
	goto ch
ci:
	if cq == 0 {
		goto cP
	}
	if x&3 == 0 {
		ah = x
		goto e
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if fH == 0 {
		goto cQ
	}
	if fH != 47 {
		goto cR
	}
	cz = x
z:
	fT = cz - x
	S = fT
	bk = base.B2i32(Y|fT == 0)
	goto cj
cP:
	cr = 1
	fD = A + cr
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(fD+(c+4096)))))
	fE = 47
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(fE)
	if lk != fE {
		cs = x
		ct = cr
		goto A
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	fG = base.B2i32(fF == 47)
	if fF == 47 {
		cs = fG
		ct = cr
		goto A
	}
	ll = 47
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ll)
	cs = fG
	ct = 2
A:
	al = cs
	am = fD
	an = ct
	ao = aI
	ap = 0
	aq = 0
	ab = Z
	ar = ag
	goto d
c:
	cz = aa
	goto z
e:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	fM = -2139062144
	if (16843008-cu|cu)&fM != fM {
		cy = ah
		goto B
	}
	cv = ah
	fN = cu
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = fN ^ 791621423
	fP = -2139062144
	if (16843008-fO|fO)&fP != fP {
		cy = cv
		goto B
	}
	cw = cv + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	fQ = -2139062144
	if (16843008-cx|cx)&fQ == fQ {
		cv = cw
		fN = cx
		goto cS
	}
	cy = cw
B:
	fR = cy - 1
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = fR + 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if fS == 0 {
		aa = bj
		goto c
	}
	if fS != 47 {
		fR = bj
		goto cT
	}
	aa = bj
	goto c
cR:
	aJ = x + 1
	if aJ&3 == 0 {
		goto cU
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if fI == 0 {
		aa = aJ
		goto c
	}
	if fI == 47 {
		aa = aJ
		goto c
	}
	aK = x + 2
	if aK&3 == 0 {
		goto cV
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fJ == 0 {
		aa = aK
		goto c
	}
	if fJ == 47 {
		aa = aK
		goto c
	}
	fK = 3
	aL = x + fK
	if aL&fK == 0 {
		goto cW
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if fL == 0 {
		aa = aL
		goto c
	}
	if fL == 47 {
		aa = aL
		goto c
	}
	ah = x + 4
	goto e
cQ:
	cz = x
	goto z
cU:
	ah = aJ
	goto e
cV:
	ah = aK
	goto e
cW:
	ah = aL
	goto e
ck:
	if bk != 0 {
		gf = x
		gg = A
		gh = bk
		cM = Z
		gi = ag
		goto cy
	}
	ln = base.B2i32(S != 1)
	if S != 1 {
		goto cX
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	lo = base.B2i32(fU != 46)
	if fU == 46 {
		al = lo
		am = A + 1
		an = t
		ao = ln
		ap = Y
		aq = G
		ab = Z
		ar = ag
		goto d
	}
cX:
	if t == 0 {
		bl = A
		ai = S
		goto C
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c+t-1))))
	if lp == 47 {
		bl = A
		ai = S
		goto C
	}
	lq = base.B2i32(A == 0)
	if A == 0 {
		bt = lq
		bu = Z
		goto m
	}
	fV = 1
	fW = A - fV
	lr = 47
	*(*uint8)(unsafe.Add(a, uint32(fW+(c+4096)))) = uint8(lr)
	bl = fW
	ai = S + fV
C:
	fX = 18760052
	cA = ai + t
	if 4095 < uint32(cA) {
		dc = ai
		dd = fX
		goto x
	}
	if ai != 0 {
		goto cY
	}
cZ:
	ls = 0
	*(*uint8)(unsafe.Add(a, uint32(c+cA))) = uint8(ls)
	cB = base.B2i32(S != 2)
	y = ai + bl
	H = cA
	C = fX
	aw = 1
	goto cl
cY:
	base.MemoryCopy(m, c+t, c+4096+bl, ai)
	goto cZ
cm:
	if cB != 0 {
		bn = aw
		goto n
	}
	fY = y + (c + 4096)
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(fY-2))))
	if lu != 46 {
		bn = aw
		goto n
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fY-1))))
	if lv != 46 {
		bn = aw
		goto n
	}
	fZ = base.B2i32(uint32(G*3) < uint32(t))
	if fZ == 0 {
		goto c0
	}
	bm = 0
	lw = base.B2i32(Y == bm)
	if Y == bm {
		f4 = lw
		aM = bm
		goto cs
	}
	bn = bm
n:
	bo = c + 4096
	aj = bn
	goto cn
c0:
	al = fZ
	am = y
	an = H
	ao = H
	ap = Y
	aq = G + 1
	ab = C
	ar = aw
	goto d
co:
	m.StepsLeft = b - 1
	ly = Fn7176(m, c, bo, y)
	a = m.M
	b = m.StepsLeft
	lz = m.G1
	if lz == 1 {
		goto cI
	}
	ak = ly
	goto cp
cq:
	if ak == y {
		dc = ak
		dd = C
		goto x
	}
	if ak == 0 {
		goto c1
	}
	if 0 <= ak {
		T = ak
		bp = aj
		goto cw
	}
	f1 = 0
	lB = *(*int32)(unsafe.Add(a, _consts[38]))
	if lB != 28 {
		K = f1
		goto b
	}
	if aj != 0 {
		f9 = f1
		cG = aj
		goto cu
	}
	f2 = base.B2i32(t == 0)
	if t == 0 {
		c4 = f2
		c5 = y
		c6 = t
		c7 = H
		c8 = C
		c9 = aj
		goto w
	}
	f3 = f2
	goto cr
c1:
	*(*int32)(unsafe.Add(a, _consts[38])) = 44
	K = 0
	goto b
ct:
	ax = t
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(ax+cp))))
	if lD != 47 {
		goto c3
	}
	cD = 0
	f7 = base.B2i32(ax != 1)
	if f7 == cD {
		goto c4
	}
	cE = ax - 1
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if lE == 47 {
		goto c5
	}
	cF = cE
c6:
	if ax != 2 {
		goto c7
	}
	f8 = cF
c8:
	al = cE
	am = y
	an = f8
	ao = cF
	ap = cD
	aq = G
	ab = C
	ar = aM
	goto d
c3:
	cC = ax - 1
	f5 = 0
	f6 = base.B2i32(cC == f5)
	if f6 == f5 {
		ax = cC
		goto c2
	}
	c4 = f6
	c5 = y
	c6 = cC
	c7 = H
	c8 = C
	c9 = aM
	goto w
c4:
	al = f7
	am = y
	an = 1
	ao = H
	ap = cD
	aq = G
	ab = C
	ar = aM
	goto d
c5:
	cF = 2
	goto c6
c7:
	f8 = cE
	goto c8
cv:
	if S != 0 {
		goto c9
	}
	ga = t
da:
	gb = y + (c + 4096)
	lG = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	al = gb
	am = y
	an = ga
	ao = H
	ap = lG
	aq = G
	ab = C
	ar = cG
	goto d
c9:
	ga = H
	goto da
cx:
	cH = bi + 1
	if cH == 40 {
		goto db
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(T+c+4095))))
	if lI == 47 {
		goto dc
	}
	gc = H
	gd = y
dd:
	cK = gd - T
	lK = base.B2i32(T == 0)
	if T == 0 {
		bg = T
		A = cK
		bh = lK
		aI = gc
		Z = C
		bi = cH
		ag = bp
		goto l
	}
	cL = c + 4096
	ge = cK + cL
	base.MemoryCopy(m, ge, cL, T)
	bg = T
	A = cK
	bh = cL
	aI = ge
	Z = C
	bi = cH
	ag = bp
	goto l
db:
	*(*int32)(unsafe.Add(a, _consts[38])) = 32
	K = 0
	goto b
dc:
	cI = y
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = cI + 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+(c+4096)))))
	if lJ == 47 {
		cI = cJ
		goto de
	}
	gc = cJ
	gd = cJ - 1
	goto dd
cz:
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(gj)
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if lM == 47 {
		c1 = t
		goto D
	}
	gk = c + 4096
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	if gk == 0 {
		goto df
	}
	m.StepsLeft = b - 1
	lN = Fn7293(m, cN)
	a = m.M
	b = m.StepsLeft
	if 4097 < uint32(lN+1) {
		goto dg
	}
	m.StepsLeft = b - 1
	lO = Fn7289(m, gk, cN)
	a = m.M
	b = m.StepsLeft
	gm = lO
dh:
	cO = gm
E:
	if cO == 0 {
		K = gj
		goto b
	}
	cP = c + 4096
	if cP&3 == 0 {
		ay = cP
		goto g
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	if lP == 0 {
		goto di
	}
	cQ = c + 4097
	if cQ&3 == 0 {
		ay = cQ
		goto g
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if lQ == 0 {
		aN = cQ
		goto h
	}
	cR = c + 4098
	if cR&3 == 0 {
		ay = cR
		goto g
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	if lR == 0 {
		aN = cR
		goto h
	}
	cS = c + 4099
	if cS&3 == 0 {
		ay = cS
		goto g
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	if lS == 0 {
		aN = cS
		goto h
	}
	cT = c + 4100
	if cT&3 != 0 {
		aN = cT
		goto h
	}
	ay = cT
g:
	gn = ay - 5
	gp = ay - 4
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = 4
	gr = gn + gq
	cU = gp + gq
	gs = *(*int32)(unsafe.Add(a, uint32(cU)))
	gt = -2139062144
	if (16843008-gs|gs)&gt == gt {
		gn = gr
		gp = cU
		goto dj
	}
	gu = gr
	cV = cU
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = 1
	gw = gu + gv
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if lT != 0 {
		gu = gw
		cV = cV + gv
		goto dk
	}
	aN = gw
h:
	cW = aN - cP
dl:
	if G == 0 {
		goto dm
	}
	bq = cW
	cX = 0
	gx = G
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(bq) {
		goto do
	}
	gA = bq
dp:
	gB = gA
	gC = 0
dq:
	gD = cX + 2
	if uint32(gD) < uint32(t) {
		goto dr
	}
	cY = gD
ds:
	gE = gB + gC
	gF = gx - 1
	if gF != 0 {
		bq = gE
		cX = cY
		gx = gF
		goto dn
	}
	aO = gE
	bs = cY
dt:
	cZ = t - bs
	if bs == t {
		az = aO
		goto F
	}
	gG = aO + (c + 4096)
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(gG-1))))
	if lV == 47 {
		az = aO
		goto F
	}
	lW = 47
	*(*uint8)(unsafe.Add(a, uint32(gG))) = uint8(lW)
	az = aO + 1
F:
	c0 = cZ + az
	if uint32(c0-4095) < 4294963200 {
		bt = cZ
		bu = cM
		goto m
	}
	gH = cZ + 1
	if gH != 0 {
		goto du
	}
dv:
	if az == 0 {
		c1 = c0
		goto D
	}
	base.MemoryCopy(m, c, c+4096, az)
	c1 = c0
D:
	if av != 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	lX = Fn7293(m, c)
	a = m.M
	b = m.StepsLeft
	c2 = lX + 1
	m.StepsLeft = b - 1
	c3 = Fn7300(m, c2)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto G
	}
	if c2 == 0 {
		goto G
	}
	base.MemoryCopy(m, c3, c, c2)
G:
	K = c3
	goto b
df:
	m.StepsLeft = b - 1
	gl = Fn7291(m, cN)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		gm = gl
		goto dh
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	cO = 0
	goto E
dg:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
	cO = 0
	goto E
di:
	cW = 0
	goto dl
dm:
	aO = cW
	bs = 0
	goto dt
do:
	br = bq
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c+4095+br))))
	if lU == 47 {
		gB = br
		gC = -1
		goto dq
	}
	gy = 1
	gz = br - gy
	if uint32(gy) < uint32(gz) {
		br = gz
		goto dx
	}
	gA = 1
	goto dp
dr:
	cY = cX + 3
	goto ds
du:
	base.MemoryCopy(m, az+c, bs+c, gH)
	goto dv
dw:
	gI = c1 + 1
	if gI != 0 {
		base.MemoryCopy(m, av, c, gI)
		K = av
		goto b
	}
	K = av
	goto b
cA:
	gJ = 0
	gK = gJ
	gL = gJ
	goto cB
cC:
	da = am
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = da + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(da+(c+4096)))))
	l4 = base.B2i32(gM == 47)
	if gM == 47 {
		da = db
		goto dy
	}
	bg = l4
	A = db - 1
	bh = db
	t = an
	aI = ao
	Y = ap
	G = aq
	Z = ab
	ag = ar
	goto l
cD:
	gN = bu
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(dd))) = 37
	gO = 0
	goto cG
cH:
	m.G0 = c + 8208
	de = Q
	df = J
	dg = N
	dh = O
	gP = aH
	di = at
	gQ = P
	dj = F
	dk = au
	dl = ae
	gR = K
	goto y
aw:
	if bv != 0 {
		gZ = ac
		dw = aA
		e = bv
		goto aM
	}
	mj = *(*int32)(unsafe.Add(a, _consts[38]))
	bw = base.B2i32(mj == 54)
	goto ax
ay:
	if bw != 0 {
		dm = bw
		goto aE
	}
	gS = *(*int32)(unsafe.Add(a, _consts[38]))
	ml = base.B2i32(gS != 44)
	if gS != 44 {
		do = ac
		bz = ml
		goto s
	}
	bx = d + 8
	goto az
aA:
	m.StepsLeft = b - 1
	mn = Fn2504(m, U, bx)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		h = ac
		i = aA
		j = f
		k = g
		l = bx
		n = U
		o = d
		p = v
		q = w
		r = 5
		goto a
	}
	by = mn
	goto aB
aC:
	gT = base.B2i32(by < 0)
	if by < 0 {
		do = ac
		bz = gT
		goto s
	}
	gU = gT
	goto aD
aF:
	m.StepsLeft = b - 1
	mr = Fn2518(m, ac, aA, f, g)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		h = ac
		i = aA
		j = f
		k = g
		l = dm
		n = U
		o = d
		p = v
		q = w
		r = 6
		goto a
	}
	dn = mr
	goto aG
aH:
	mv = base.B2i32(g == 0)
	if g == 0 {
		a1 = 2
		a2 = d
		goto f
	}
	mw = *(*int32)(unsafe.Add(a, _consts[38]))
	bA = mw
	dp = mv
	goto aI
aJ:
	my = m.G1
	if my == 2 {
		goto dz
	}
	bB = 16831815
	dr = bA
	ds = U
dA:
	mG = m.G1
	if mG == 2 {
		goto dB
	}
	dt = 0
dC:
	mN = m.G1
	gV = 0
	if base.B2i32(mN == gV)|base.B2i32(dt == gV) != 0 {
		goto dD
	}
	du = bB
dE:
	mQ = m.G1
	if base.B2i32(mQ == 0)|base.B2i32(dt == 1) != 0 {
		goto dF
	}
dG:
	mS = m.G1
	if mS == 0 {
		goto dH
	}
dI:
	m2 = m.G1
	if m2 == 1 {
		h = bA
		i = dp
		j = f
		k = g
		l = bz
		n = U
		o = d
		p = v
		q = w
		r = 7
		goto a
	}
	goto aK
dz:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 12
	mC = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(dq)))
	mE = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	bB = mD
	dr = mE
	ds = mF
	goto dA
H:
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = gY
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX + 4
	mY = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = gX
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = ds
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + 12
	goto dI
dB:
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ - 4
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	dt = mM
	goto dC
dD:
	m.StepsLeft = b - 1
	mO = Fn2411(m, bB, dr, ds)
	a = m.M
	b = m.StepsLeft
	mP = m.G1
	if mP == 1 {
		gX = bB
		gY = 0
		goto H
	}
	du = mO
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn2434(m, du)
	a = m.M
	b = m.StepsLeft
	gW = 1
	mR = m.G1
	if mR == gW {
		gX = du
		gY = gW
		goto H
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if e&3 == 0 {
		aB = e
		goto i
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if m5 == 0 {
		goto dJ
	}
	bC = e + 1
	if bC&3 == 0 {
		aB = bC
		goto i
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if m6 == 0 {
		aP = bC
		goto j
	}
	bD = e + 2
	if bD&3 == 0 {
		aB = bD
		goto i
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if m7 == 0 {
		aP = bD
		goto j
	}
	g0 = 3
	bE = e + g0
	if bE&g0 == 0 {
		aB = bE
		goto i
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if m8 == 0 {
		aP = bE
		goto j
	}
	dx = e + 4
	if dx&3 != 0 {
		aP = dx
		goto j
	}
	aB = dx
i:
	g1 = aB - 5
	g2 = aB - 4
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = 4
	g4 = g1 + g3
	dy = g2 + g3
	g5 = *(*int32)(unsafe.Add(a, uint32(dy)))
	g6 = -2139062144
	if (16843008-g5|g5)&g6 == g6 {
		g1 = g4
		g2 = dy
		goto dK
	}
	g7 = g4
	dz = dy
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g8 = 1
	g9 = g7 + g8
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if m9 != 0 {
		g7 = g9
		dz = dz + g8
		goto dL
	}
	aP = g9
j:
	ha = aP - e
dM:
	aQ = ha
	goto aO
dJ:
	ha = 0
	goto dM
aP:
	aC = 0
	nb = m.G1
	if nb == 2 {
		goto dN
	}
	hb = aC
	hc = aC
	hd = aC
	he = aC
dO:
	nk = m.G1
	if nk == 2 {
		goto dP
	}
	hf = aC
dQ:
	nr = m.G1
	if nr == 0 {
		goto dR
	}
	dB = hb
	dC = hc
	aR = hd
	dD = he
	hh = aC
dS:
	nt = m.G1
	if nt == 0 {
		goto dT
	}
	bH = dB
dU:
	nu = m.G1
	hi = 0
	if base.B2i32(nu == hi)|base.B2i32(hf == hi) != 0 {
		goto dV
	}
	dE = bH
dW:
	nx = m.G1
	if nx == 0 {
		goto dX
	}
	hn = dE
dY:
	dF = hn
dZ:
	ny = m.G1
	if ny == 0 {
		goto d0
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	nK = m.G1
	if nK == 1 {
		h = aQ
		i = dw
		j = f
		k = g
		l = e
		n = U
		o = d
		p = v
		q = w
		r = 8
		goto a
	}
	bJ = hp
	goto aQ
dN:
	nc = m.G2
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = ne - 16
	nf = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(bF)))
	nh = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	nj = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	hb = ng
	hc = nj
	hd = nh
	he = ni
	goto dO
d1:
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = 0
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF + 4
	nG = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = dC
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ + 16
	hp = 0
	goto I
dP:
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn - 4
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	hf = nq
	goto dQ
dR:
	ns = m.G0
	dA = ns - 16
	m.G0 = dA
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = bG
	hg = *(*int32)(unsafe.Add(a, _consts[44]))
	dB = bG
	dC = hg
	aR = dA
	dD = bG
	hh = base.B2i32(hg == bG)
	goto dS
dT:
	if hh != 0 {
		dF = dB
		goto dZ
	}
	bH = aR + 12
	goto dU
dV:
	m.StepsLeft = b - 1
	nv = Fn5182(m, dC, 16828772, bH)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		goto d1
	}
	dE = nv
	goto dW
dX:
	hj = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	hk = 0
	if hk < hj {
		goto d2
	}
	hl = hk
d3:
	if dE != 0 {
		goto d4
	}
	hm = 0
d5:
	hn = hm
	goto dY
d2:
	hl = hj
	goto d3
d4:
	hm = hl & 16777215
	goto d5
d0:
	nz = *(*int32)(unsafe.Add(a, _consts[45]))
	if dF < nz {
		goto d6
	}
	ho = dD
d7:
	m.G0 = aR + 16
	hp = ho
	goto I
d6:
	nA = *(*int32)(unsafe.Add(a, uint32(dF*12)+uint32(_consts[46])))
	ho = nA
	goto d7
aR:
	hq = 0
	nM = m.G1
	if nM == 2 {
		goto d8
	}
	bL = e
	dG = aQ
	dH = bJ
	hr = hq
d9:
	nV = m.G1
	if nV == 2 {
		goto ea
	}
	hs = hq
eb:
	n2 = m.G1
	if n2 == 0 {
		goto ec
	}
	dI = hr
ed:
	n4 = m.G1
	ht = 0
	if base.B2i32(n4 == ht)|base.B2i32(hs == ht) != 0 {
		goto ee
	}
	hu = bL
ef:
	n7 = m.G1
	if n7 == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	oh = m.G1
	if oh == 1 {
		h = aQ
		i = bJ
		j = f
		k = g
		l = e
		n = U
		o = d
		p = v
		q = w
		r = 9
		goto a
	}
	aD = hv
	goto aS
d8:
	nN = m.G2
	nO = m.G2
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = nP - 16
	nQ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nR = *(*int32)(unsafe.Add(a, uint32(bK)))
	nS = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	nU = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = nR
	dG = nS
	dH = nT
	hr = nU
	goto d9
eh:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = 0
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = dI
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 16
	hv = 0
	goto J
ea:
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 4
	nZ = m.G2
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	hs = n1
	goto eb
ec:
	n3 = *(*int32)(unsafe.Add(a, _consts[11]))
	dI = n3
	goto ed
ee:
	m.StepsLeft = b - 1
	n5 = Fn5236(m, dI, bL, dG, dH)
	a = m.M
	b = m.StepsLeft
	n6 = m.G1
	if n6 == 1 {
		goto eh
	}
	hu = n5
	goto ef
eg:
	hv = hu
	goto J
aT:
	m.StepsLeft = b - 1
	Fn7301(m, e)
	a = m.M
	b = m.StepsLeft
	dJ = aD + 12
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if oj&32 != 0 {
		goto ei
	}
	hw = dJ
ej:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = hw
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 8
	bN = d + 152
	D = dJ
	goto aU
ei:
	ok = *(*int32)(unsafe.Add(a, uint32(dJ)))
	hw = ok
	goto ej
aV:
	m.StepsLeft = b - 1
	om = Fn5659(m, 1688, bN, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		h = aD
		i = bN
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 10
		goto a
	}
	dK = om
	goto aW
aX:
	bO = dK
	goto aY
aZ:
	if bO != 0 {
		I = aD
		hB = bO
		goto a4
	}
	if g == 0 {
		a1 = 2
		a2 = d
		goto f
	}
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	or = *(*int32)(unsafe.Add(a, _consts[38]))
	bP = or
	bQ = oq
	goto a0
a1:
	ot = m.G1
	if ot == 2 {
		goto ek
	}
	bR = 16831815
	dM = bP
	dN = bQ
el:
	oB = m.G1
	if oB == 2 {
		goto em
	}
	dO = 0
en:
	oI = m.G1
	hx = 0
	if base.B2i32(oI == hx)|base.B2i32(dO == hx) != 0 {
		goto eo
	}
	dP = bR
ep:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(dO == 1) != 0 {
		goto eq
	}
er:
	oN = m.G1
	if oN == 0 {
		goto es
	}
et:
	oX = m.G1
	if oX == 1 {
		h = bP
		i = bQ
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 11
		goto a
	}
	goto a2
ek:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 12
	ox = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(dL)))
	oz = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	bR = oy
	dM = oz
	dN = oA
	goto el
K:
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = hA
	oQ = m.G2
	oR = m.G2
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oQ))) = oS + 4
	oT = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hz
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = dN
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 12
	goto et
em:
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE - 4
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	dO = oH
	goto en
eo:
	m.StepsLeft = b - 1
	oJ = Fn2411(m, bR, dM, dN)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == 1 {
		hz = bR
		hA = 0
		goto K
	}
	dP = oJ
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn2434(m, dP)
	a = m.M
	b = m.StepsLeft
	hy = 1
	oM = m.G1
	if oM == hy {
		hz = dP
		hA = hy
		goto K
	}
	goto er
es:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	aS = hB
	goto a6
a7:
	hC = oZ
	goto a8
a9:
	hD = 0
	o2 = m.G1
	if o2 == 2 {
		goto eu
	}
	bS = I
	hF = hD
ev:
	o9 = m.G1
	if o9 != 0 {
		goto ew
	}
	bT = 0
ex:
	pa = m.G1
	pb = m.G1
	if pb == 2 {
		goto ey
	}
	hG = hD
ez:
	if base.B2i32(pa == 0)|base.B2i32(hG == 0) != 0 {
		goto eA
	}
	dR = bS
eB:
	pk = m.G1
	if pk == 0 {
		goto eC
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	pw = m.G1
	if pw == 1 {
		h = I
		i = aS
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 12
		goto a
	}
	bU = hJ
	goto ba
eD:
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(po))) = 0
	pp = m.G2
	pq = m.G2
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = pr + 4
	ps = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = bS
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = bT
	pt = m.G2
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pv + 8
	hJ = 0
	goto L
eu:
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 - 8
	o6 = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(hE)))
	o8 = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	bS = o7
	hF = o8
	goto ev
ew:
	bT = hF
	goto ex
ey:
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe - 4
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	hG = ph
	goto ez
eA:
	m.StepsLeft = b - 1
	pi = Fn1944(m, bS)
	a = m.M
	b = m.StepsLeft
	pj = m.G1
	if pj == 1 {
		goto eD
	}
	dR = pi
	goto eB
eC:
	if dR < 0 {
		dS = bT
		goto M
	}
	hH = dR & 16777215
	pl = *(*int32)(unsafe.Add(a, _consts[45]))
	if pl <= hH {
		dS = bT
		goto M
	}
	pm = *(*int32)(unsafe.Add(a, uint32(hH*12)+uint32(_consts[46])))
	dS = pm
M:
	hJ = dS
	goto L
bb:
	hK = base.B2i32(bU == f)
	if bU == f {
		E = I
		bY = hK
		goto t
	}
	dT = hK
	goto bc
bd:
	m.StepsLeft = b - 1
	pz = Fn5233(m, I)
	a = m.M
	b = m.StepsLeft
	pA = m.G1
	if pA == 1 {
		h = I
		i = dT
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 13
		goto a
	}
	aT = pz
	goto be
bf:
	hL = pB
	goto bg
bh:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(u == 14) != 0 {
		goto eE
	}
	hR = I
eF:
	bW = hR
	goto bi
eE:
	hM = 0
	pD = m.G1
	if pD == 2 {
		goto eG
	}
	bV = I
	dV = hM
	dW = f
eH:
	pL = m.G1
	pM = m.G1
	if pM == 2 {
		goto eI
	}
	hN = hM
eJ:
	if base.B2i32(pL == 0)|base.B2i32(hN == 0) != 0 {
		goto eK
	}
	hP = bV
eL:
	pV = m.G1
	if pV == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	p5 = m.G1
	if p5 == 1 {
		h = I
		i = aT
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 14
		goto a
	}
	hR = hQ
	goto eF
eG:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 12
	pH = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(pH)))
	pI = *(*int32)(unsafe.Add(a, uint32(dU)))
	pJ = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	bV = pI
	dV = pJ
	dW = pK
	goto eH
eN:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = hO
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bV
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(dX)+8)) = dW
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 12
	hQ = 0
	goto N
eI:
	pN = m.G2
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pP - 4
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	hN = pS
	goto eJ
eK:
	hO = 0
	m.StepsLeft = b - 1
	pT = Fn5249(m, bV, dV, dW, hO, 2)
	a = m.M
	b = m.StepsLeft
	pU = m.G1
	if pU == 1 {
		goto eN
	}
	hP = pT
	goto eL
eM:
	hQ = hP
	goto N
bj:
	p7 = m.G1
	if p7 == 2 {
		goto eO
	}
	aU = bW
	aV = f
eP:
	qe = m.G1
	if qe == 2 {
		goto eQ
	}
	dY = 0
eR:
	ql = m.G1
	if aV != 0 {
		goto eS
	}
	hT = 1
eT:
	if hT != 0 {
		goto eU
	}
	bX = aU
eV:
	qq = m.G1
	if qq == 0 {
		goto eW
	}
	d0 = aV
eX:
	qs = m.G1
	if base.B2i32(qs == 0)|base.B2i32(dY == 1) != 0 {
		goto eY
	}
	hX = bX
eZ:
	qv = m.G1
	if qv == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	qF = m.G1
	if qF == 1 {
		h = bW
		i = aT
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 15
		goto a
	}
	h2 = d1
	goto bk
eO:
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa - 8
	qb = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(qb)))
	qc = *(*int32)(unsafe.Add(a, uint32(hS)))
	qd = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	aU = qc
	aV = qd
	goto eP
O:
	qw = m.G2
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = h0
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 4
	qB = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = hY
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = hZ
	qC = m.G2
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = qE + 8
	d1 = 0
	goto o
eQ:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 4
	qi = m.G2
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	dY = qk
	goto eR
eS:
	hT = ql
	goto eT
eU:
	qm = m.G1
	hU = 0
	if base.B2i32(qm == hU)|base.B2i32(dY == hU) != 0 {
		goto e1
	}
	dZ = aU
e2:
	qp = m.G1
	if qp == 0 {
		goto e3
	}
	bX = dZ
	goto eV
e1:
	hV = 0
	m.StepsLeft = b - 1
	qn = Fn1971(m, aU, hV)
	a = m.M
	b = m.StepsLeft
	qo = m.G1
	if qo == 1 {
		hY = aU
		hZ = aV
		h0 = hV
		goto O
	}
	dZ = qn
	goto e2
e3:
	d1 = dZ
	goto o
eW:
	qr = *(*int32)(unsafe.Add(a, uint32(aV+68)))
	d0 = qr & 16777215
	goto eX
eY:
	m.StepsLeft = b - 1
	qt = Fn1971(m, bX, d0)
	a = m.M
	b = m.StepsLeft
	hW = 1
	qu = m.G1
	if qu == hW {
		hY = bX
		hZ = d0
		h0 = hW
		goto O
	}
	hX = qt
	goto eZ
e0:
	d1 = hX
	goto o
bl:
	bZ = 0
	qH = m.G1
	if qH == 2 {
		goto e4
	}
	V = E
	h3 = bZ
	h4 = bZ
	d2 = bZ
e5:
	qQ = m.G1
	if qQ == 2 {
		goto e6
	}
	d3 = bZ
e7:
	qX = m.G1
	if qX == 0 {
		goto e8
	}
	b1 = h3
	d4 = h4
e9:
	qY = m.G1
	if qY == 0 {
		goto fa
	}
	b2 = b1
	d5 = d4
fb:
	qZ = m.G1
	if b2 != 0 {
		goto fc
	}
	h8 = 1
fd:
	d6 = 0
	q0 = m.G1
	if base.B2i32(q0 == d6)|base.B2i32(d3 == d6) != 0 {
		goto fe
	}
	h9 = d6
ff:
	if h9 != 0 {
		goto fg
	}
	d7 = d5
fh:
	q3 = m.G1
	if q3 == 0 {
		goto fi
	}
	b3 = b2
	d8 = d7
	d9 = d2
fj:
	q8 = m.G1
	if base.B2i32(q8 == 0)|base.B2i32(d3 == 1) != 0 {
		goto fk
	}
	ea = b3
fl:
	rb = m.G1
	if rb == 0 {
		goto fm
	}
fn:
	id = ea
fo:
	rd = m.G1
	if rd == 0 {
		goto fp
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	rn = m.G1
	if rn == 1 {
		h = E
		i = bY
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 16
		goto a
	}
	eb = ij
	goto bm
e4:
	qI = m.G2
	qJ = m.G2
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK - 16
	qL = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(qL)))
	qM = *(*int32)(unsafe.Add(a, uint32(b0)))
	qN = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	V = qM
	h3 = qP
	h4 = qN
	d2 = qO
	goto e5
Q:
	re = m.G2
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = ii
	rg = m.G2
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = ri + 4
	rj = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = V
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = ig
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = ih
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 16
	ij = 0
	goto P
e6:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 4
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	d3 = qW
	goto e7
e8:
	h5 = *(*int32)(unsafe.Add(a, uint32(V)))
	b1 = h5 & 3145728
	d4 = h5
	goto e9
fa:
	if b1 != 0 {
		id = b1
		goto fo
	}
	h6 = 127
	h7 = int32(uint32(d4)>>22) & h6
	b2 = base.B2i32(h7 != h6)
	d5 = h7
	goto fb
fc:
	h8 = qZ
	goto fd
fe:
	h9 = h8
	goto ff
fg:
	m.StepsLeft = b - 1
	q1 = Fn1944(m, V)
	a = m.M
	b = m.StepsLeft
	q2 = m.G1
	if q2 == 1 {
		ie = b2
		ig = d5
		ih = d2
		ii = 0
		goto Q
	}
	d7 = q1
	goto fh
fi:
	ia = V + 12
	m.StepsLeft = b - 1
	q4 = Fn1951(m, d7)
	a = m.M
	b = m.StepsLeft
	q5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if q6&32 != 0 {
		goto fq
	}
	ib = ia
fr:
	b3 = ib
	d8 = q4
	d9 = q5
	goto fj
fq:
	q7 = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = q7
	goto fr
fk:
	m.StepsLeft = b - 1
	q9 = Fn5230(m, b3, d9, d8)
	a = m.M
	b = m.StepsLeft
	ic = 1
	ra = m.G1
	if ra == ic {
		ie = b3
		ig = d8
		ih = d9
		ii = ic
		goto Q
	}
	ea = q9
	goto fl
fm:
	rc = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ea | rc&-3145729
	goto fn
fp:
	ij = id
	goto P
bn:
	b5 = eb
	goto bo
bp:
	ik = ro
	goto bq
br:
	aE = 0
	rr = m.G1
	if rr == 2 {
		goto fs
	}
	il = aE
	im = aE
	in = aE
	io = aE
ft:
	rA = m.G1
	if rA == 2 {
		goto fu
	}
	ip = aE
fv:
	rH = m.G1
	if rH == 0 {
		goto fw
	}
	ed = il
	ee = im
	aW = in
	ef = io
	ir = aE
fx:
	rJ = m.G1
	if rJ == 0 {
		goto fy
	}
	b8 = ed
fz:
	rK = m.G1
	is = 0
	if base.B2i32(rK == is)|base.B2i32(ip == is) != 0 {
		goto fA
	}
	eg = b8
fB:
	rN = m.G1
	if rN == 0 {
		goto fC
	}
	ix = eg
fD:
	eh = ix
fE:
	rO = m.G1
	if rO == 0 {
		goto fF
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	r0 = m.G1
	if r0 == 1 {
		h = E
		i = b5
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 17
		goto a
	}
	ca = iz
	goto bs
fs:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 16
	rv = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(rv)))
	rw = *(*int32)(unsafe.Add(a, uint32(b6)))
	rx = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	il = rw
	im = rz
	in = rx
	io = ry
	goto ft
fG:
	rR = m.G2
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	*(*int32)(unsafe.Add(a, uint32(rS))) = 0
	rT = m.G2
	rU = m.G2
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = rV + 4
	rW = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = ee
	rX = m.G2
	rY = m.G2
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*int32)(unsafe.Add(a, uint32(rX))) = rZ + 16
	iz = 0
	goto R
fu:
	rB = m.G2
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = rD - 4
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	ip = rG
	goto fv
fw:
	rI = m.G0
	ec = rI - 16
	m.G0 = ec
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = b7
	iq = *(*int32)(unsafe.Add(a, _consts[44]))
	ed = b7
	ee = iq
	aW = ec
	ef = b7
	ir = base.B2i32(iq == b7)
	goto fx
fy:
	if ir != 0 {
		eh = ed
		goto fE
	}
	b8 = aW + 12
	goto fz
fA:
	m.StepsLeft = b - 1
	rL = Fn5182(m, ee, 16828772, b8)
	a = m.M
	b = m.StepsLeft
	rM = m.G1
	if rM == 1 {
		goto fG
	}
	eg = rL
	goto fB
fC:
	it = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	iu = 0
	if iu < it {
		goto fH
	}
	iv = iu
fI:
	if eg != 0 {
		goto fJ
	}
	iw = 0
fK:
	ix = iw
	goto fD
fH:
	iv = it
	goto fI
fJ:
	iw = iv & 16777215
	goto fK
fF:
	rP = *(*int32)(unsafe.Add(a, _consts[45]))
	if eh < rP {
		goto fL
	}
	iy = ef
fM:
	m.G0 = aW + 16
	iz = iy
	goto R
fL:
	rQ = *(*int32)(unsafe.Add(a, uint32(eh*12)+uint32(_consts[46])))
	iy = rQ
	goto fM
bt:
	r2 = m.G1
	if r2 == 2 {
		goto fN
	}
	aX = E
	aY = ca
fO:
	r9 = m.G1
	if r9 == 2 {
		goto fP
	}
	ei = 0
fQ:
	sg = m.G1
	if aY != 0 {
		goto fR
	}
	iB = 1
fS:
	if iB != 0 {
		goto fT
	}
	cb = aX
fU:
	sl = m.G1
	if sl == 0 {
		goto fV
	}
	ek = aY
fW:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(ei == 1) != 0 {
		goto fX
	}
	iF = cb
fY:
	sq = m.G1
	if sq == 0 {
		goto fZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	sA = m.G1
	if sA == 1 {
		h = E
		i = ca
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 18
		goto a
	}
	em = el
	goto bu
fN:
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 - 8
	r6 = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(r6)))
	r7 = *(*int32)(unsafe.Add(a, uint32(iA)))
	r8 = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	aX = r7
	aY = r8
	goto fO
S:
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = iI
	st = m.G2
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	*(*int32)(unsafe.Add(a, uint32(st))) = sv + 4
	sw = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(sw)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iG
	*(*int32)(unsafe.Add(a, uint32(iJ)+4)) = iH
	sx = m.G2
	sy = m.G2
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sz + 8
	el = 0
	goto p
fP:
	sa = m.G2
	sb = m.G2
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc - 4
	sd = m.G2
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	ei = sf
	goto fQ
fR:
	iB = sg
	goto fS
fT:
	sh = m.G1
	iC = 0
	if base.B2i32(sh == iC)|base.B2i32(ei == iC) != 0 {
		goto f0
	}
	ej = aX
f1:
	sk = m.G1
	if sk == 0 {
		goto f2
	}
	cb = ej
	goto fU
f0:
	iD = 0
	m.StepsLeft = b - 1
	si = Fn1971(m, aX, iD)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		iG = aX
		iH = aY
		iI = iD
		goto S
	}
	ej = si
	goto f1
f2:
	el = ej
	goto p
fV:
	sm = *(*int32)(unsafe.Add(a, uint32(aY+68)))
	ek = sm & 16777215
	goto fW
fX:
	m.StepsLeft = b - 1
	so = Fn1971(m, cb, ek)
	a = m.M
	b = m.StepsLeft
	iE = 1
	sp = m.G1
	if sp == iE {
		iG = cb
		iH = ek
		iI = iE
		goto S
	}
	iF = so
	goto fY
fZ:
	el = iF
	goto p
bv:
	cc = 0
	sC = m.G1
	if sC == 2 {
		goto f3
	}
	W = E
	iK = cc
	iL = cc
	en = cc
f4:
	sL = m.G1
	if sL == 2 {
		goto f5
	}
	eo = cc
f6:
	sS = m.G1
	if sS == 0 {
		goto f7
	}
	ce = iK
	ep = iL
f8:
	sT = m.G1
	if sT == 0 {
		goto f9
	}
	cf = ce
	eq = ep
ga:
	sU = m.G1
	if cf != 0 {
		goto gb
	}
	iP = 1
gc:
	er = 0
	sV = m.G1
	if base.B2i32(sV == er)|base.B2i32(eo == er) != 0 {
		goto gd
	}
	iQ = er
ge:
	if iQ != 0 {
		goto gf
	}
	es = eq
gg:
	sY = m.G1
	if sY == 0 {
		goto gh
	}
	cg = cf
	et = es
	eu = en
gi:
	s3 = m.G1
	if base.B2i32(s3 == 0)|base.B2i32(eo == 1) != 0 {
		goto gj
	}
	ev = cg
gk:
	s6 = m.G1
	if s6 == 0 {
		goto gl
	}
gm:
	iU = ev
gn:
	s8 = m.G1
	if s8 == 0 {
		goto gp
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ti = m.G1
	if ti == 1 {
		h = E
		i = em
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 19
		goto a
	}
	ew = iZ
	goto bw
f3:
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF - 16
	sG = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(sG)))
	sH = *(*int32)(unsafe.Add(a, uint32(cd)))
	sI = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	sJ = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	sK = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	W = sH
	iK = sK
	iL = sI
	en = sJ
	goto f4
U:
	s9 = m.G2
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(ta))) = iY
	tb = m.G2
	tc = m.G2
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = td + 4
	te = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = W
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = iX
	tf = m.G2
	tg = m.G2
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(tf))) = th + 16
	iZ = 0
	goto T
f5:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	eo = sR
	goto f6
f7:
	iM = *(*int32)(unsafe.Add(a, uint32(W)))
	ce = iM & 3145728
	ep = iM
	goto f8
f9:
	if ce != 0 {
		iU = ce
		goto gn
	}
	iN = 127
	iO = int32(uint32(ep)>>22) & iN
	cf = base.B2i32(iO != iN)
	eq = iO
	goto ga
gb:
	iP = sU
	goto gc
gd:
	iQ = iP
	goto ge
gf:
	m.StepsLeft = b - 1
	sW = Fn1944(m, W)
	a = m.M
	b = m.StepsLeft
	sX = m.G1
	if sX == 1 {
		iV = cf
		iW = eq
		iX = en
		iY = 0
		goto U
	}
	es = sW
	goto gg
gh:
	iR = W + 12
	m.StepsLeft = b - 1
	sZ = Fn1951(m, es)
	a = m.M
	b = m.StepsLeft
	s0 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if s1&32 != 0 {
		goto gq
	}
	iS = iR
gr:
	cg = iS
	et = sZ
	eu = s0
	goto gi
gq:
	s2 = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = s2
	goto gr
gj:
	m.StepsLeft = b - 1
	s4 = Fn5230(m, cg, eu, et)
	a = m.M
	b = m.StepsLeft
	iT = 1
	s5 = m.G1
	if s5 == iT {
		iV = cg
		iW = et
		iX = eu
		iY = iT
		goto U
	}
	ev = s4
	goto gk
gl:
	s7 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ev | s7&-3145729
	goto gm
gp:
	iZ = iU
	goto T
bx:
	if ew != 3145728 {
		goto k
	}
	tk = *(*int32)(unsafe.Add(a, _consts[10]))
	ex = tk
	goto by
bz:
	tm = m.G1
	if tm == 2 {
		goto gs
	}
	aZ = E
	a0 = ex
gt:
	tt = m.G1
	if tt == 2 {
		goto gu
	}
	ey = 0
gv:
	tA = m.G1
	if a0 != 0 {
		goto gw
	}
	i1 = 1
gx:
	if i1 != 0 {
		goto gy
	}
	ez = aZ
gz:
	tF = m.G1
	if tF == 0 {
		goto gA
	}
	eA = a0
gB:
	tH = m.G1
	if base.B2i32(tH == 0)|base.B2i32(ey == 1) != 0 {
		goto gC
	}
gD:
	tK = m.G1
	if tK == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	tU = m.G1
	if tU == 1 {
		h = E
		i = ex
		j = f
		k = g
		l = e
		n = D
		o = d
		p = v
		q = w
		r = 20
		goto a
	}
	goto k
gs:
	tn = m.G2
	to = m.G2
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	*(*int32)(unsafe.Add(a, uint32(tn))) = tp - 8
	tq = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(tq)))
	tr = *(*int32)(unsafe.Add(a, uint32(i0)))
	ts = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	aZ = tr
	a0 = ts
	goto gt
V:
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tM))) = i8
	tN = m.G2
	tO = m.G2
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tP + 4
	tQ = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(tQ)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = i6
	*(*int32)(unsafe.Add(a, uint32(i9)+4)) = i7
	tR = m.G2
	tS = m.G2
	tT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tR))) = tT + 8
	goto q
gu:
	tu = m.G2
	tv = m.G2
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = tw - 4
	tx = m.G2
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	ey = tz
	goto gv
gw:
	i1 = tA
	goto gx
gy:
	tB = m.G1
	i2 = 0
	if base.B2i32(tB == i2)|base.B2i32(ey == i2) != 0 {
		goto gE
	}
	i4 = aZ
gF:
	tE = m.G1
	if tE == 0 {
		goto q
	}
	ez = i4
	goto gz
gE:
	i3 = 0
	m.StepsLeft = b - 1
	tC = Fn1971(m, aZ, i3)
	a = m.M
	b = m.StepsLeft
	tD = m.G1
	if tD == 1 {
		i6 = aZ
		i7 = a0
		i8 = i3
		goto V
	}
	i4 = tC
	goto gF
gA:
	tG = *(*int32)(unsafe.Add(a, uint32(a0+68)))
	eA = tG & 16777215
	goto gB
gC:
	m.StepsLeft = b - 1
	tI = Fn1971(m, ez, eA)
	a = m.M
	b = m.StepsLeft
	i5 = 1
	tJ = m.G1
	if tJ == i5 {
		i6 = ez
		i7 = eA
		i8 = i5
		goto V
	}
	goto gD
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 4
	goto bB
bC:
	m.G0 = a2 + 160
	m.StepsLeft = b
	return a1
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dO, dP, dQ, dR, dS, D, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, c, C, az, T, f, ag, g, ck int32
	var ah, cl, ai, cm, aj, aA, aB, ak, cn, ea, eb, ec, ed, ee, ef, eg int32
	var l, eh, ei, co, cp, cq, N, al, j, a6, ej, ek, el, em, en, cr int32
	var eo, aC, a7, d, e, ep, cs, eq, er, i, es, et, eu, a8, a9, ct int32
	var cu, cv, ba, U, aD, aE, am, aF, ev, bb, cw, bc, aG, aH, ew, bd int32
	var ex, ey, O, ez, cx, cy, be, cz, cA, cB, aI, cC, cD, aJ, eA, cE int32
	var bf, P, cF, cG, cH, cI, eB, cJ, cK, cL, eC, eD, eE, eF, bg, bh int32
	var cM, cN, bi, V, aK, W, aL, n, eG, bj, cO, bk, aM, aN, eH, cP int32
	var eI, eJ, Q, eK, cQ, cR, bl, cS, cT, cU, aO, cV, aP, cW, eL, R int32
	var cX, bm, cY, cZ, c0, eM, c1, bn, bo, eN, eO, c2, h, an, ao, X int32
	var ap, eP, c3, eQ, eR, eS, eT, eU, aQ, eV, c4, eW, eX, aq, eY, bp int32
	var bq, c5, c6, c7, c8, br, bs, bt, bu, eZ, c9, e0, e1, Y, e2, bv int32
	var bw, k, aR, bx, e3, e4, e5, Z, e6, by, aS, bz, e7, da, e8, e9 int32
	var ar, fa, bA, bB, fb, db, bC, bD, bE, fc, dc, fd, fe, aa, ff, bF int32
	var aT, bG, fg, dd, fh, fi, ab, fj, bH, aU, bI, fk, de, fl, fm, S int32
	var fn, bJ, df, aV, aW, fo, dg, fp, dh, fq, fr, ac, fs, bK, aX, bL int32
	var ft, di, fu, fv, as, fw, bM, bN, fx, dj, bO, bP, aY, fy, dk, fz int32
	var fA, at, fB, dl, dm, dn, bQ, do, bR, fC, aZ, fD, dp, fE, fF, a0 int32
	var fG, dq, bS, fH, dr, ds, dt, du, F, dv, I, fI, fJ, K, G, fK int32
	var fL, a1, fM, fN, fO, au, fP, dw, fQ, fR, bT, fS, fT, dx, fU, a2 int32
	var fV, av, fW, dy, fX, fY, bU, fZ, dz, bV, f0, a3, f1, dA, f2, f3 int32
	var ad, f4, bW, bX, dB, bY, bZ, b0, f5, dC, f6, f7, dD, dE, aw, dF int32
	var ae, f8, b1, b2, af, b3, J, f9, dG, ga, gb, L, gc, dH, b4, dI int32
	var a4, gd, dJ, ge, dK, gf, gg, ax, gh, b5, dL, b6, b7, gi, dM, gj int32
	var gk, ay, gl, dN, b8, b9, ca, cb, cc, a5, cd, ce, cf, cg, ch, ci int32
	var cj, gm, gn, gp, gq, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, gr, gs, gt, gu, gv, gw, E, gx, gy, gz int32
	H = 0
	dO = m.G1
	if dO == 2 {
		goto c
	}
	c = l0
	C = l1
	az = l2
	T = l3
	f = l4
	ag = l5
	g = l6
	ck = H
	ah = H
	cl = H
	ai = H
	cm = H
	aj = H
	aA = H
	aB = H
	ak = H
	cn = H
d:
	ea = m.G1
	if ea == 2 {
		goto e
	}
	l = H
f:
	eh = m.G1
	if eh == 0 {
		goto g
	}
	N = ck
	al = cl
	j = cm
	a6 = cn
h:
	ej = m.G1
	if ej == 0 {
		goto i
	}
	aC = T
	a7 = al
	d = aA
	e = aB
j:
	ep = m.G1
	cs = 0
	if base.B2i32(ep == cs)|base.B2i32(l == cs) != 0 {
		goto k
	}
	i = ak
l:
	es = m.G1
	if es == 0 {
		goto m
	}
	ba = aC
	U = N
	aD = ah
	aE = a7
	am = ai
	aF = aj
n:
	ev = m.G1
	if ev == 0 {
		goto o
	}
	aG = ba
	aH = U
p:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	O = aG
r:
	ez = m.G1
	if ez == 0 {
		goto s
	}
	cz = aH
	cA = aE
	cB = aF
t:
	aI = O
	cC = cz
	cD = cA
	aJ = cB
u:
	eA = m.G1
	if eA == 0 {
		goto v
	}
	bi = aI
	V = cC
	aK = aD
	W = cD
	aL = am
	n = aJ
w:
	eG = m.G1
	if eG == 0 {
		goto x
	}
	aM = bi
	aN = V
y:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	Q = aM
A:
	eK = m.G1
	if eK == 0 {
		goto B
	}
	cS = aN
	cT = aK
	cU = W
C:
	aO = Q
	cV = cS
	aP = cT
	cW = cU
D:
	eL = m.G1
	if eL == 0 {
		goto E
	}
	h = aO
	an = cV
	ao = aP
	X = cW
	ap = aL
F:
	eP = m.G1
	if X != 0 {
		goto G
	}
	c3 = 1
H:
	if c3 != 0 {
		goto I
	}
J:
	eT = m.G1
	if eT == 0 {
		goto K
	}
	aQ = an
L:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	aq = aQ
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	c6 = ao
	c7 = X
	c8 = ap
P:
	br = aq
	bs = c6
	bt = c7
	bu = c8
Q:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(l == 5) != 0 {
		goto R
	}
	Y = bs
S:
	e2 = m.G1
	if e2 == 0 {
		goto T
	}
	k = br
	aR = bt
	bx = bu
U:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(l == 6) != 0 {
		goto V
	}
	Z = Y
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	aS = aR
	bz = bx
Y:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 7) != 0 {
		goto Z
	}
	ar = Z
aa:
	fa = m.G1
	if fa == 0 {
		goto ab
	}
	bC = ar
	bD = aS
	bE = bz
ac:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(l == 8) != 0 {
		goto ad
	}
	aa = bC
ae:
	ff = m.G1
	if ff == 0 {
		goto af
	}
	aT = bD
	bG = bE
ag:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(l == 9) != 0 {
		goto ah
	}
	ab = aa
ai:
	fj = m.G1
	if fj == 0 {
		goto aj
	}
	aU = aT
	bI = bG
ak:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(l == 10) != 0 {
		goto al
	}
	S = ab
am:
	fn = m.G1
	if fn == 0 {
		goto an
	}
	aV = aU
	aW = bI
ao:
	fo = m.G1
	if ag != 0 {
		goto ap
	}
	dg = 1
aq:
	if dg != 0 {
		goto ar
	}
	bQ = S
	do = aV
	bR = aW
as:
	fC = m.G1
	if fC == 0 {
		goto at
	}
	aZ = do
au:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(l == 14) != 0 {
		goto av
	}
	a0 = bQ
aw:
	fG = m.G1
	if fG == 0 {
		goto ax
	}
	ds = k
	dt = aZ
ay:
	du = ds
	F = a0
	dv = dt
	I = bR
az:
	fI = m.G1
	if fI == 0 {
		goto aA
	}
	K = du
	G = dv
aB:
	fK = m.G1
	if fK == 0 {
		goto aC
	}
	a1 = C
aD:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(l == 15) != 0 {
		goto aE
	}
	au = a1
aF:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(l == 16) != 0 {
		goto aG
	}
aH:
	fR = m.G1
	if fR == 0 {
		dx = au
		goto aI
	}
	bT = au
aJ:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(l == 17) != 0 {
		goto aK
	}
aL:
	dx = bT
aI:
	fU = m.G1
	if fU != 0 {
		goto aM
	}
	a2 = base.B2i32(ag == 0)
aN:
	fV = m.G1
	if fV == 0 {
		goto aO
	}
	av = a2
aP:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(l == 18) != 0 {
		goto aQ
	}
	bU = n
aR:
	fZ = m.G1
	if fZ == 0 {
		dE = av
		aw = g
		dF = K
		ae = bU
		goto aS
	}
	dz = av
	bV = bU
aT:
	f0 = m.G1
	if f0 == 0 {
		goto aU
	}
	a3 = dz
aV:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(l == 19) != 0 {
		goto aW
	}
	ad = K
aX:
	f4 = m.G1
	if f4 == 0 {
		goto aY
	}
	bY = a3
	bZ = g
	b0 = bV
aZ:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(l == 20) != 0 {
		goto a0
	}
	dD = b0
a1:
	dE = bY
	aw = bZ
	dF = ad
	ae = dD
aS:
	f8 = m.G1
	if f8 == 0 {
		goto a2
	}
	af = dE
	b3 = f
	J = dF
a3:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(l == 21) != 0 {
		goto a4
	}
	L = b3
a5:
	gc = m.G1
	if gc == 0 {
		goto a6
	}
	a4 = ae
a7:
	gd = m.G1
	if ag != 0 {
		goto a8
	}
	dJ = 1
a9:
	if dJ != 0 {
		goto ba
	}
	b6 = h
	b7 = L
bb:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(l == 23) != 0 {
		goto bc
	}
	ay = c
bd:
	gl = m.G1
	if gl == 0 {
		goto be
	}
	b8 = ay
	b9 = af
	ca = b6
	cb = b7
	cc = aw
	a5 = J
	cd = F
	ce = G
	cf = I
	cg = a4
	ch = d
	ci = e
	cj = i
b:
	gm = m.G1
	if gm == 0 {
		goto bf
	}
bg:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(l == 24) != 0 {
		goto bh
	}
bi:
	gq = m.G1
	if gq == 0 {
		goto bj
	}
	m.StepsLeft = b
	return
c:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 68
	dS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(D)))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+28))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+36))
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+40))
	d3 = *(*int32)(unsafe.Add(a, uint32(D)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+48))
	d5 = *(*int32)(unsafe.Add(a, uint32(D)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(D)+56))
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+60))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+64))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = dT
	C = d9
	az = dU
	T = dV
	f = dW
	ag = dX
	g = dY
	ck = dZ
	ah = d0
	cl = d1
	ai = d2
	cm = d3
	aj = d4
	aA = d5
	aB = d6
	ak = d7
	cn = d8
	goto d
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = B
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = a6
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 68
	m.StepsLeft = b
	return
e:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	l = eg
	goto f
g:
	ei = m.G0
	co = ei - 176
	m.G0 = co
	cp = *(*int32)(unsafe.Add(a, uint32(C+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+20)))
	N = cq
	al = base.B2i32(cq == 0)
	j = co
	a6 = cp
	goto h
i:
	if al != 0 {
		b8 = c
		b9 = C
		ca = T
		cb = f
		cc = g
		a5 = N
		cd = ah
		ce = al
		cf = ai
		cg = aj
		ch = aA
		ci = aB
		cj = ak
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g+44)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+324)))
	if uint32(el) < uint32(N) {
		b8 = c
		b9 = C
		ca = T
		cb = f
		cc = g
		a5 = N
		cd = ah
		ce = al
		cf = ai
		cg = aj
		ch = aA
		ci = aB
		cj = ak
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)+4))
	en = *(*int32)(unsafe.Add(a, uint32(T)))
	cr = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	eo = *(*int32)(unsafe.Add(a, uint32(cr+N<<2-4)))
	aC = eo
	a7 = cr
	d = em
	e = en
	goto j
k:
	m.StepsLeft = b - 1
	eq = Fn5587(m, aC)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		o = c
		p = C
		q = aC
		r = f
		s = g
		t = N
		u = ah
		v = a7
		w = ai
		x = aj
		y = d
		z = e
		A = ak
		B = 0
		goto a
	}
	i = eq
	goto l
m:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if et&4 != 0 {
		goto bk
	}
	a8 = 0
bl:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	ct = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	cu = ct + 36
	cv = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	ba = base.B2i32(uint32(cv) < uint32(cu))
	U = cv
	aD = a8
	aE = cu
	am = a9
	aF = ct
	goto n
bk:
	eu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a8 = eu
	goto bl
o:
	if ba == 0 {
		goto bm
	}
	if uint32(U) <= 35 {
		goto bn
	}
	bc = U
bo:
	aG = bc + 12
	aH = bc
	goto p
bm:
	aI = am
	cC = U
	cD = aE
	aJ = aF
	goto u
bn:
	bb = U
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = bb << 1
	if uint32(bb) < 18 {
		bb = cw
		goto bp
	}
	bc = cw
	goto bo
q:
	bd = 1
	m.StepsLeft = b - 1
	ex = Fn2766(m, aG, bd)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bd {
		o = c
		p = C
		q = aG
		r = f
		s = g
		t = aH
		u = aD
		v = aE
		w = am
		x = aF
		y = d
		z = e
		A = i
		B = bd
		goto a
	}
	O = ex
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(am))) = O
	*(*int32)(unsafe.Add(a, uint32(aD+32))) = O
	cx = O + 8
	*(*int32)(unsafe.Add(a, uint32(cx))) = aH
	cy = O + 4
	be = 0
	*(*int32)(unsafe.Add(a, uint32(cy))) = be
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	cz = cy
	cA = cx
	cB = be
	goto t
v:
	cE = 4
	*(*int32)(unsafe.Add(a, uint32(aI+cE))) = aJ + 36
	bf = 0
	P = aI + aJ
	*(*int32)(unsafe.Add(a, uint32(P+16))) = bf
	cF = 12
	cG = P + cF
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	cI = c + cF
	eB = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = eB + 56
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK + cH
	*(*int32)(unsafe.Add(a, uint32(P+40))) = bf
	*(*int64)(unsafe.Add(a, uint32(P+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(P+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(P+24))) = cK
	cL = P + 44
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	eD = eC & 240
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if eE&cE != 0 {
		goto bq
	}
	bg = bf
br:
	bh = *(*int32)(unsafe.Add(a, uint32(bg+32)))
	cM = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	bi = base.B2i32(uint32(cN) < uint32(cM+36))
	V = cN
	aK = cM
	W = bh
	aL = bg
	n = cG
	goto w
bq:
	eF = *(*int32)(unsafe.Add(a, uint32(cI)))
	bg = eF
	goto br
x:
	if bi == 0 {
		goto bs
	}
	if uint32(V) <= 35 {
		goto bt
	}
	bk = V
bu:
	aM = bk + 12
	aN = bk
	goto y
bs:
	aO = W
	cV = V
	aP = aK
	cW = W
	goto D
bt:
	bj = V
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = bj << 1
	if uint32(bj) < 18 {
		bj = cO
		goto bv
	}
	bk = cO
	goto bu
z:
	cP = 1
	m.StepsLeft = b - 1
	eI = Fn2766(m, aM, cP)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == cP {
		o = c
		p = C
		q = aM
		r = f
		s = g
		t = aN
		u = aK
		v = W
		w = aL
		x = n
		y = d
		z = e
		A = i
		B = 2
		goto a
	}
	Q = eI
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(W))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL+32))) = Q
	cQ = Q + 8
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN
	cR = Q + 4
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(cR))) = bl
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	cS = cR
	cT = bl
	cU = cQ
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(aO+4))) = aP + 36
	R = aO + aP
	cX = 16
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(R+cX))) = bm
	cY = 12
	cZ = R + cY
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c0
	eM = *(*int32)(unsafe.Add(a, uint32(c+cY)))
	c1 = eM + 56
	bn = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bn + c0
	bo = R + 44
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	eO = eN & 240
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(eO)
	*(*int32)(unsafe.Add(a, uint32(R+40))) = bm
	*(*int64)(unsafe.Add(a, uint32(R+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(R+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(R+24))) = bn
	c2 = *(*int32)(unsafe.Add(a, uint32(a6+cX)))
	h = cZ
	an = c2
	ao = bn
	X = base.B2i32(c2 == bm)
	ap = bo
	goto F
G:
	c3 = eP
	goto H
I:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(l == 3) != 0 {
		goto bw
	}
bx:
	eS = m.G1
	if eS == 0 {
		br = an
		bs = ao
		bt = X
		bu = ap
		goto Q
	}
	goto J
bw:
	m.StepsLeft = b - 1
	Fn3492(m, c, an, f, 0, g)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = an
		u = ao
		v = X
		w = ap
		x = n
		y = d
		z = e
		A = i
		B = 3
		goto a
	}
	goto bx
K:
	eU = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = eU
	aQ = j + 160
	goto L
M:
	c4 = 1
	m.StepsLeft = b - 1
	eW = Fn3468(m, c, e, d, 19, c4, aQ)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == c4 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = aQ
		u = ao
		v = X
		w = ap
		x = n
		y = d
		z = e
		A = i
		B = 4
		goto a
	}
	aq = eW
	goto N
O:
	bp = f + 12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = bq
	*(*int32)(unsafe.Add(a, uint32(bp))) = aq
	c5 = bq + 4
	*(*int32)(unsafe.Add(a, uint32(c5))) = aq
	c6 = bp
	c7 = c5
	c8 = bq
	goto P
R:
	c9 = 0
	m.StepsLeft = b - 1
	e0 = Fn3465(m, c, e, d, 40, c9, c9)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = br
		u = bs
		v = bt
		w = bu
		x = n
		y = d
		z = e
		A = i
		B = 5
		goto a
	}
	Y = e0
	goto S
T:
	bv = f + 12
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = bw
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y
	*(*int32)(unsafe.Add(a, uint32(bw+4))) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+152)) = 6
	*(*int32)(unsafe.Add(a, uint32(j)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+144)) = 35
	k = bv
	aR = j + 144
	bx = bw
	goto U
V:
	m.StepsLeft = b - 1
	e4 = Fn3468(m, c, e, d, 47, 3, aR)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = Y
		v = aR
		w = bx
		x = n
		y = d
		z = e
		A = i
		B = 6
		goto a
	}
	Z = e4
	goto W
X:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = by
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(by+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = n
	aS = j + 128
	bz = by
	goto Y
Z:
	da = 1
	m.StepsLeft = b - 1
	e8 = Fn3468(m, c, e, d, 73, da, aS)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == da {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = Z
		v = aS
		w = bz
		x = n
		y = d
		z = e
		A = i
		B = 7
		goto a
	}
	ar = e8
	goto aa
ab:
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = bA
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	*(*int32)(unsafe.Add(a, uint32(bA+4))) = ar
	bB = n + 28
	fb = *(*int32)(unsafe.Add(a, uint32(bB)))
	db = fb + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = db
	bC = bB
	bD = db
	bE = bA
	goto ac
ad:
	dc = 0
	m.StepsLeft = b - 1
	fd = Fn3465(m, c, e, d, 40, dc, dc)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = bC
		v = bD
		w = bE
		x = n
		y = d
		z = e
		A = i
		B = 8
		goto a
	}
	aa = fd
	goto ae
af:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = bF
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	*(*int32)(unsafe.Add(a, uint32(bF+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = 6
	aT = j + 112
	bG = bF
	goto ag
ah:
	dd = 1
	m.StepsLeft = b - 1
	fh = Fn3468(m, c, e, d, 19, dd, aT)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == dd {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = aa
		v = aT
		w = bG
		x = n
		y = d
		z = e
		A = i
		B = 9
		goto a
	}
	ab = fh
	goto ai
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = i
	aU = j + 96
	bI = bH
	goto ak
al:
	de = 1
	m.StepsLeft = b - 1
	fl = Fn3468(m, c, e, d, 13, de, aU)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == de {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = ab
		v = aU
		w = bI
		x = n
		y = d
		z = e
		A = i
		B = 10
		goto a
	}
	S = fl
	goto am
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	df = bJ + 4
	*(*int32)(unsafe.Add(a, uint32(df))) = S
	aV = df
	aW = bJ
	goto ao
ap:
	dg = fo
	goto aq
ar:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(l == 11) != 0 {
		goto by
	}
	ac = S
bz:
	fs = m.G1
	if fs == 0 {
		goto bA
	}
	aX = aV
	bL = aW
bB:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(l == 12) != 0 {
		goto bC
	}
	as = ac
bD:
	fw = m.G1
	if fw == 0 {
		goto bE
	}
	bO = as
	bP = aX
	aY = bL
bF:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(l == 13) != 0 {
		goto bG
	}
	at = bO
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	bQ = at
	do = bP
	bR = aY
	goto as
by:
	dh = 0
	m.StepsLeft = b - 1
	fq = Fn3465(m, c, e, d, 40, dh, dh)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = S
		v = aV
		w = aW
		x = n
		y = d
		z = e
		A = i
		B = 11
		goto a
	}
	ac = fq
	goto bz
bA:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	*(*int32)(unsafe.Add(a, uint32(bK+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = h
	aX = j + 80
	bL = bK
	goto bB
bC:
	di = 1
	m.StepsLeft = b - 1
	fu = Fn3468(m, c, e, d, 72, di, aX)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == di {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = ac
		v = aX
		w = bL
		x = n
		y = d
		z = e
		A = i
		B = 12
		goto a
	}
	as = fu
	goto bD
bE:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = bM
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = as
	bN = h + 28
	fx = *(*int32)(unsafe.Add(a, uint32(bN)))
	dj = fx + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = dj
	bO = bN
	bP = dj
	aY = bM
	goto bF
bG:
	dk = 0
	m.StepsLeft = b - 1
	fz = Fn3465(m, c, e, d, 39, dk, dk)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = bO
		v = bP
		w = aY
		x = n
		y = d
		z = e
		A = i
		B = 13
		goto a
	}
	at = fz
	goto bH
bI:
	dl = at + 8
	dm = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = dm + 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = at
	du = dn
	F = at
	dv = dl
	I = aY
	goto az
at:
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = h
	aZ = j - -64
	goto au
av:
	dp = 1
	m.StepsLeft = b - 1
	fE = Fn3468(m, c, e, d, 72, dp, aZ)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == dp {
		o = c
		p = C
		q = h
		r = f
		s = g
		t = k
		u = bQ
		v = aZ
		w = bR
		x = n
		y = d
		z = e
		A = i
		B = 14
		goto a
	}
	a0 = fE
	goto aw
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(a0+8))) = dq
	*(*int32)(unsafe.Add(a, uint32(dq+4))) = a0
	bS = h + 28
	fH = *(*int32)(unsafe.Add(a, uint32(bS)))
	dr = fH + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = dr
	ds = bS
	dt = dr
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(F+4))) = n
	*(*int32)(unsafe.Add(a, uint32(n+8))) = F
	*(*int32)(unsafe.Add(a, uint32(f+12))) = n
	fJ = *(*int32)(unsafe.Add(a, uint32(C+28)))
	K = fJ
	G = base.B2i32(az == 0)
	goto aB
aC:
	if G != 0 {
		bT = C
		goto aJ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(C+16)))
	a1 = fL
	goto aD
aE:
	m.StepsLeft = b - 1
	fN = Fn3630(m, a1, g)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = c
		p = a1
		q = h
		r = f
		s = g
		t = K
		u = F
		v = G
		w = I
		x = n
		y = d
		z = e
		A = i
		B = 15
		goto a
	}
	au = fN
	goto aF
aG:
	dw = 1
	m.StepsLeft = b - 1
	Fn3631(m, c, K, az, au, f, g, dw)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == dw {
		o = c
		p = au
		q = h
		r = f
		s = g
		t = K
		u = F
		v = G
		w = I
		x = n
		y = d
		z = e
		A = i
		B = 16
		goto a
	}
	goto aH
aK:
	m.StepsLeft = b - 1
	Fn3492(m, c, K, f, 0, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		o = c
		p = bT
		q = h
		r = f
		s = g
		t = K
		u = F
		v = G
		w = I
		x = n
		y = d
		z = e
		A = i
		B = 17
		goto a
	}
	goto aL
aM:
	a2 = dx
	goto aN
aO:
	if a2 != 0 {
		dz = a2
		bV = n
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 3
	av = j + 32
	goto aP
aQ:
	dy = 1
	m.StepsLeft = b - 1
	fX = Fn3468(m, c, e, d, 44, dy, av)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == dy {
		o = c
		p = av
		q = h
		r = f
		s = g
		t = K
		u = F
		v = G
		w = I
		x = n
		y = d
		z = e
		A = i
		B = 18
		goto a
	}
	bU = fX
	goto aR
aU:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 5
	a3 = j + 48
	goto aV
aW:
	dA = 1
	m.StepsLeft = b - 1
	f2 = Fn3468(m, c, e, d, 41, dA, a3)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == dA {
		o = c
		p = a3
		q = h
		r = f
		s = g
		t = K
		u = F
		v = G
		w = I
		x = bV
		y = d
		z = e
		A = i
		B = 19
		goto a
	}
	ad = f2
	goto aX
aY:
	bW = f + 12
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = bX
	*(*int32)(unsafe.Add(a, uint32(bW))) = ad
	dB = bX + 4
	*(*int32)(unsafe.Add(a, uint32(dB))) = ad
	bY = dB
	bZ = bX
	b0 = bW
	goto aZ
a0:
	dC = 0
	m.StepsLeft = b - 1
	f6 = Fn3465(m, c, e, d, 42, dC, dC)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		o = c
		p = bY
		q = h
		r = f
		s = bZ
		t = ad
		u = F
		v = G
		w = I
		x = b0
		y = d
		z = e
		A = i
		B = 20
		goto a
	}
	dD = f6
	goto a1
a2:
	b1 = f + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = b2
	*(*int32)(unsafe.Add(a, uint32(b1))) = ae
	*(*int32)(unsafe.Add(a, uint32(b2+4))) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	af = j + 16
	b3 = b2
	J = b1
	goto a3
a4:
	dG = 1
	m.StepsLeft = b - 1
	ga = Fn3468(m, c, e, d, 14, dG, af)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == dG {
		o = c
		p = af
		q = h
		r = b3
		s = aw
		t = J
		u = F
		v = G
		w = I
		x = ae
		y = d
		z = e
		A = i
		B = 21
		goto a
	}
	L = ga
	goto a5
a6:
	dH = 8
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(L+dH))) = b4
	dI = 4
	*(*int32)(unsafe.Add(a, uint32(b4+dI))) = L
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(h+dH))) = L
	*(*int32)(unsafe.Add(a, uint32(L+dI))) = h
	a4 = b4
	goto a7
a8:
	dJ = gd
	goto a9
ba:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(l == 22) != 0 {
		goto bJ
	}
	ax = h
bK:
	gh = m.G1
	if gh == 0 {
		goto bL
	}
	dL = L
bM:
	b6 = ax
	b7 = dL
	goto bb
bJ:
	dK = 0
	m.StepsLeft = b - 1
	gf = Fn3465(m, c, e, d, 42, dK, dK)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = c
		p = af
		q = h
		r = L
		s = aw
		t = J
		u = F
		v = G
		w = I
		x = a4
		y = d
		z = e
		A = i
		B = 22
		goto a
	}
	ax = gf
	goto bK
bL:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = b5
	*(*int32)(unsafe.Add(a, uint32(J))) = ax
	*(*int32)(unsafe.Add(a, uint32(b5+4))) = ax
	dL = b5
	goto bM
bc:
	dM = 0
	m.StepsLeft = b - 1
	gj = Fn3465(m, c, e, d, 39, dM, dM)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		o = c
		p = af
		q = b6
		r = b7
		s = aw
		t = J
		u = F
		v = G
		w = I
		x = a4
		y = d
		z = e
		A = i
		B = 23
		goto a
	}
	ay = gj
	goto bd
be:
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = dN
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	*(*int32)(unsafe.Add(a, uint32(dN+4))) = ay
	m.G0 = j + 176
	m.StepsLeft = b
	return
bf:
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2330(m, 16782897, j)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		o = b8
		p = b9
		q = ca
		r = cb
		s = cc
		t = a5
		u = cd
		v = ce
		w = cf
		x = cg
		y = ch
		z = ci
		A = cj
		B = 24
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, i1, i2, i3, i4, i5, Z, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var d, aa, q, eY, eZ, bE, bF, e0, bG, jf, jg, jh, ji, jj, jk, jl int32
	var k, jm, jn, e1, e2, jo, bH, bI, g, jp, jq, e3, e4, e5, dj, bJ int32
	var jr, e6, e7, js, jt, bK, ju, jv, e8, F, e9, jw, fa, fb, fc, ab int32
	var P, ac, e, jx, fd, jy, jz, fe, jA, jB, jC, dk, jD, aB, ff, fg int32
	var bL, dl, fh, fi, fj, fk, fl, fm, jE, fn, jF, bM, jG, jH, fo, jI int32
	var dm, jJ, jK, fp, fq, jL, fr, jM, N, jN, jO, jP, bN, jQ, jR, fs int32
	var ft, fu, dn, do, jS, fv, jT, jU, bO, jV, fw, jW, fx, fy, fz, A int32
	var jX, ad, ao, aC, jY, fA, jZ, fB, j0, fC, fD, dp, dq, ae, j1, dr int32
	var j2, j3, j4, j5, j6, bP, j7, j8, j9, ka, S, fE, fF, bQ, kb, kc int32
	var kd, ke, kf, kg, kh, fG, ki, fH, kj, bR, ds, kk, kl, fI, km, bS int32
	var kn, fJ, ko, kp, fK, kq, kr, fL, bT, fM, ks, dt, fN, kt, ku, fO int32
	var bU, kv, kw, kx, ky, kz, kA, kB, bV, kC, kD, kE, du, kF, ap, kG int32
	var kH, bW, kI, fP, kJ, bX, aD, kK, fQ, fR, bY, kL, dv, kM, kN, kO int32
	var kP, kQ, bZ, kR, kS, kT, kU, T, fS, fT, b0, kV, kW, kX, kY, kZ int32
	var k0, k1, fU, k2, fV, k3, b1, dw, k4, k5, fW, k6, b2, k7, fX, k8 int32
	var k9, fY, la, lb, fZ, b3, f0, lc, dx, f1, ld, le, f2, b4, lf, lg int32
	var lh, li, lj, lk, ll, b5, lm, ln, lo, dy, lp, dz, lq, b6, b7, lr int32
	var b8, ls, lt, lu, dA, lv, aj, aE, E, f3, lw, lx, aZ, f4, ly, aq int32
	var lz, lA, lB, lC, lD, ar, lE, lF, lG, lH, lI, lJ, lK, aF, f5, f6 int32
	var f7, f8, f9, ga, lL, lM, lN, lO, lP, lQ, lR, dB, lS, lT, gb, lU int32
	var gc, lV, gd, lW, b9, ca, a0, cb, dC, dD, lX, ge, lY, lZ, cc, l3 int32
	var dE, l4, l5, gf, dF, l6, gg, l7, l8, dG, l9, ma, mb, gh, gi, gj int32
	var gk, mc, md, me, mf, mg, mh, as, mi, mj, mk, ml, mm, mn, gl, at int32
	var cd, ce, mo, mp, mq, gm, dH, gn, gp, a1, a2, a3, cf, a4, mr, dI int32
	var ms, mt, mu, mv, mw, a5, mx, my, mz, mA, mB, cg, ch, ci, a6, gq int32
	var mC, mD, mE, mF, mG, mH, mI, dJ, mJ, mK, gr, mL, mM, aG, gs, mN int32
	var mO, gt, gu, mP, mQ, dK, mR, mS, mT, dL, dM, dN, mU, dO, mV, mW int32
	var mX, gv, gw, gx, gy, gz, mY, mZ, m0, m1, m2, m3, a7, m4, m5, m6 int32
	var m7, m8, cj, gA, ck, cl, cm, m9, na, gB, gC, gD, gE, gF, gG, gH int32
	var nb, C, ak, Y, gI, cn, aH, co, nc, nd, cp, ne, nf, gJ, gK, gL int32
	var dP, dQ, ng, gM, nh, ni, cq, nj, gN, nk, gO, gP, gQ, U, nl, af int32
	var au, cr, gR, nm, gS, nn, gT, gU, cs, gV, dR, ct, dS, gW, gX, a8 int32
	var dT, no, dU, gY, gZ, h, V, Q, a9, g0, cu, cv, np, nq, cw, nr int32
	var ns, g1, g2, g3, dV, cx, nt, g4, nu, nv, cy, nw, nx, g5, al, g6 int32
	var ny, g7, dW, G, O, aI, nz, ba, cz, g8, nA, g9, nB, ha, hb, nC int32
	var cA, nD, hc, hd, cB, nE, dX, nF, nG, nH, nI, nJ, cC, nK, nL, nM int32
	var nN, W, he, hf, cD, nO, nP, nQ, nR, nS, nT, nU, hg, nV, hh, nW int32
	var cE, dY, nX, nY, hi, nZ, cF, n0, hj, n1, n2, hk, n3, n4, hl, cG int32
	var hm, n5, dZ, hn, n6, n7, ho, cH, n8, n9, oa, ob, oc, od, oe, cI int32
	var of, og, oh, d0, oi, d1, oj, cJ, bb, ok, bc, ol, om, on, d2, oo int32
	var bd, hp, hq, be, op, hr, cK, cL, oq, av, or, os, ot, ou, ov, aw int32
	var ow, ox, oy, oz, oA, oB, oC, aJ, hs, ht, hu, hv, hw, hx, oD, oE int32
	var oF, oG, oH, oI, oJ, d3, oK, oL, hy, oM, hz, oN, hA, oO, cM, cN int32
	var bf, cO, d4, d5, oP, hB, oQ, oR, cP, oS, d6, oT, oU, hC, d7, oV int32
	var hD, oW, oX, d8, oY, oZ, o0, hE, hF, hG, hH, o1, o2, o3, o4, o5 int32
	var o6, ax, o7, o8, o9, pa, pb, am, bg, bh, D, I, pc, hI, ay, J int32
	var H, R, pd, pe, pf, K, L, pg, cQ, ph, bi, pi, d9, pj, pk, pl int32
	var pm, pn, bj, po, pp, pq, pr, ps, cR, cS, cT, bk, hJ, pt, pu, pv int32
	var pw, px, py, pz, ea, pA, pB, hK, pC, pD, aK, hL, pE, pF, hM, hN int32
	var pG, pH, eb, pI, pJ, pK, ec, ed, ee, pL, ef, pM, pN, pO, hO, hP int32
	var hQ, hR, hS, pP, pQ, pR, pS, pT, pU, bl, pV, pW, pX, pY, pZ, hT int32
	var p0, bm, p1, eg, p2, p3, p4, p5, p6, bn, p7, p8, p9, qa, qb, cU int32
	var cV, cW, bo, hU, qc, qd, qe, qf, qg, qh, qi, eh, qj, qk, hV, ql int32
	var qm, aL, hW, qn, qo, hX, hY, qp, qq, ei, qr, qs, qt, ej, ek, el int32
	var qu, em, qv, qw, qx, hZ, h0, h1, h2, h3, qy, qz, qA, qB, qC, qD int32
	var bp, qE, qF, qG, qH, qI, en, qJ, cX, qK, bq, qL, eo, qM, qN, qO int32
	var qP, qQ, br, qR, qS, qT, qU, qV, cY, cZ, c0, bs, h4, qW, qX, qY int32
	var qZ, q0, q1, q2, ep, q3, q4, h5, q5, q6, aM, h6, q7, q8, h7, h8 int32
	var q9, ra, eq, rb, rc, rd, er, es, et, re, eu, rf, rg, rh, h9, ia int32
	var ib, ic, id, ri, rj, rk, rl, rm, rn, bt, ro, rp, rq, rr, rs, ie int32
	var rt, bu, ru, ev, rv, rw, rx, ry, rz, bv, rA, rB, rC, rD, rE, c1 int32
	var c2, c3, bw, ig, rF, rG, rH, rI, rJ, rK, rL, ew, rM, rN, ih, rO int32
	var rP, aN, ii, rQ, rR, ij, ik, rS, rT, ex, rU, rV, rW, ey, ez, eA int32
	var rX, eB, rY, rZ, r0, il, im, in, io, ip, r1, r2, r3, r4, r5, r6 int32
	var bx, r7, r8, r9, sa, sb, eC, iq, eD, sc, ir, is, aO, aP, aQ, aR int32
	var aS, aT, az, aU, sd, c, l, f, n, o, i, p, j, se, eE, sf int32
	var it, c4, aA, aV, aW, sg, iu, iv, iw, by, bz, bA, c5, sh, si, c6 int32
	var sj, ix, sk, sl, iy, sm, sn, iz, so, iA, iB, iC, eF, eG, eH, sp int32
	var sq, sr, iD, iE, eI, eJ, eK, bB, ss, st, su, sv, eL, iF, eM, iG int32
	var eN, c7, bC, aX, c8, c9, da, sw, aY, sx, sy, sz, sA, sB, ag, sC int32
	var sD, sE, sF, sG, sH, sI, sJ, sK, X, bD, eO, db, eP, iH, iI, iJ int32
	var eQ, sL, sM, sN, sO, sP, sQ, sR, eR, sS, sT, iK, sU, sV, sW, iL int32
	var iM, sX, sY, dc, dd, eS, eT, sZ, iN, s0, s1, iO, s2, iP, s3, iQ int32
	var s4, s5, s6, de, eU, eV, eW, s7, s8, iR, s9, iS, ta, iT, iU, iV int32
	var iW, iX, tb, tc, td, te, tf, tg, ah, th, ti, tj, tk, tl, tm, df int32
	var tn, to, tp, dg, dh, di, tq, tr, iY, iZ, eX, ts, tt, tu, i0, B int32
	var tv, r, s, t, u, v, w, x, y, z, tw, tx, ty, tz, tA, tB int32
	var ai, tC, tD, tE int32
	_, _, _, _, _ = mV, pM, qv, rf, rY
	an = 0
	i1 = m.G1
	if i1 == 2 {
		goto V
	}
	d = l0
	aa = l1
	q = l2
	eY = an
	eZ = an
	bE = an
	bF = an
	e0 = an
	bG = an
W:
	jf = m.G1
	if jf == 2 {
		goto X
	}
	k = an
Y:
	jm = m.G1
	if jm == 0 {
		goto Z
	}
	bH = eY
	bI = eZ
	g = e0
aa:
	jp = m.G1
	if jp == 0 {
		goto ab
	}
	bJ = bI
ac:
	jr = m.G1
	e6 = 0
	if base.B2i32(jr == e6)|base.B2i32(k == e6) != 0 {
		goto ad
	}
	bK = bH
ae:
	ju = m.G1
	if ju == 0 {
		goto af
	}
	e8 = bK
ag:
	F = e8
	e9 = bJ
ah:
	jw = m.G1
	if jw == 0 {
		goto ai
	}
	ab = e9
	P = bE
	ac = bF
	e = bG
aj:
	jx = m.G1
	if jx == 0 {
		goto ak
	}
	bM = aa
al:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(k == 1) != 0 {
		goto am
	}
	dm = bM
an:
	jJ = m.G1
	if jJ == 0 {
		goto ao
	}
	fq = dm
ap:
	jL = m.G1
	if jL == 0 {
		goto aq
	}
	fr = fq
ar:
	jM = m.G1
	if jM == 0 {
		goto as
	}
	N = fr
at:
	jN = m.G1
	if jN == 0 {
		goto au
	}
	bN = F
av:
	jQ = m.G1
	if jQ == 0 {
		goto aw
	}
	do = bN
ax:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(k == 2) != 0 {
		goto ay
	}
	bO = do
az:
	jV = m.G1
	if jV == 0 {
		goto aA
	}
	fx = bO
	fy = P
aB:
	fz = fx
	A = fy
aC:
	jX = m.G1
	if jX == 0 {
		goto aD
	}
	dp = fz
	dq = ab
	ae = ac
aE:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(k == 3) != 0 {
		goto aF
	}
	ap = dp
aG:
	kG = m.G1
	if kG == 0 {
		goto aH
	}
	bW = dq
aI:
	kI = m.G1
	if kI == 0 {
		goto aJ
	}
	bX = ap
	aD = bW
aK:
	kK = m.G1
	if kK == 0 {
		goto aL
	}
	bY = bX
aM:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(k == 4) != 0 {
		goto aN
	}
	dz = N
aO:
	lq = m.G1
	if lq == 0 {
		c = d
		l = dz
		f = q
		n = bY
		o = aD
		i = A
		p = ae
		j = e
		goto a
	}
	b6 = dz
	b7 = bY
o:
	lr = m.G1
	if lr != 0 {
		goto aP
	}
	b8 = b6 | 2
aQ:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(k == 5) != 0 {
		goto aR
	}
	dA = d
aS:
	lv = m.G1
	if lv == 0 {
		goto aT
	}
	aj = dA
	aE = b8
	E = b7
	f3 = aD
aU:
	lw = m.G1
	lx = m.G1
	if lx != 0 {
		goto aV
	}
	aZ = base.B2i32(uint32(E) < 128)
aW:
	if aZ != 0 {
		goto aX
	}
	f4 = 1
aY:
	if f4 != 0 {
		goto aZ
	}
a0:
	mn = m.G1
	if mn == 0 {
		goto a1
	}
	cd = aZ
	ce = ae
a2:
	mo = m.G1
	if mo == 0 {
		goto a3
	}
	a1 = aj
	a2 = aE
	a3 = q
	cf = cd
	a4 = ce
a4:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(k == 7) != 0 {
		goto a5
	}
a6:
	m8 = m.G1
	if m8 == 0 {
		gD = a1
		gE = a2
		gF = a3
		gG = cf
		gH = a4
		goto a7
	}
	cj = a1
	gA = a2
	ck = a3
	cl = cf
	cm = a4
a8:
	m9 = m.G1
	if m9 == 0 {
		goto a9
	}
	gC = gA
ba:
	gD = cj
	gE = gC
	gF = ck
	gG = cl
	gH = cm
a7:
	nb = m.G1
	if nb == 0 {
		goto bb
	}
	C = gD
	ak = gE
	Y = gF
	gI = E
	cn = gG
	aH = A
	co = gH
bc:
	nc = m.G1
	if nc == 0 {
		goto bd
	}
	cp = gI
be:
	ne = m.G1
	if ne == 0 {
		goto bf
	}
	dQ = cp
bg:
	ng = m.G1
	if base.B2i32(ng == 0)|base.B2i32(k == 8) != 0 {
		goto bh
	}
	cq = dQ
bi:
	nj = m.G1
	if nj == 0 {
		goto bj
	}
	gO = cq
	gP = aH
bk:
	gQ = gO
	U = gP
bl:
	nl = m.G1
	if nl == 0 {
		goto bm
	}
	dR = C
	ct = ak
	dS = Y
	gW = gQ
	gX = cn
	a8 = U
	dT = co
bn:
	no = m.G1
	if no == 0 {
		goto bo
	}
	gY = gW
	gZ = gX
bp:
	h = dR
	V = ct
	Q = dS
	a9 = gY
	g0 = gZ
	cu = a8
	cv = dT
bq:
	np = m.G1
	if np == 0 {
		goto br
	}
	cw = g0
bs:
	nr = m.G1
	if nr == 0 {
		goto bt
	}
	cx = cw
bu:
	nt = m.G1
	if base.B2i32(nt == 0)|base.B2i32(k == 9) != 0 {
		goto bv
	}
	cy = a9
bw:
	nw = m.G1
	if nw == 0 {
		goto bx
	}
	g5 = cy
by:
	al = g5
	g6 = cx
bz:
	ny = m.G1
	if ny == 0 {
		goto bA
	}
	G = g6
	O = cu
	aI = cv
bB:
	nz = m.G1
	if nz == 0 {
		goto bC
	}
	cA = al
bD:
	nD = m.G1
	if nD == 0 {
		goto bE
	}
	cB = cA
bF:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(k == 10) != 0 {
		goto bG
	}
	d1 = V
bH:
	oj = m.G1
	if oj == 0 {
		c = h
		l = d1
		f = Q
		n = cB
		o = G
		i = O
		p = aI
		j = e
		goto a
	}
	cJ = d1
	bb = cB
p:
	ok = m.G1
	if ok != 0 {
		goto bI
	}
	bc = cJ | 1
bJ:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(k == 11) != 0 {
		goto bK
	}
	d2 = aI
bL:
	oo = m.G1
	if oo == 0 {
		aO = h
		aP = bc
		aQ = Q
		aR = bb
		aS = G
		aT = O
		az = d2
		aU = e
		goto d
	}
	bd = bc
	hp = bb
	hq = d2
	be = e
bM:
	op = m.G1
	if op == 0 {
		goto bN
	}
	cK = hp
	cL = hq
bO:
	oq = m.G1
	if base.B2i32(oq == 0)|base.B2i32(k == 12) != 0 {
		goto bP
	}
bQ:
	pb = m.G1
	if pb == 0 {
		c = h
		l = bd
		f = Q
		n = cK
		o = G
		i = O
		p = cL
		j = be
		goto a
	}
	am = bd
	bg = cK
	bh = G
	D = cL
	I = be
g:
	pc = m.G1
	if pc == 0 {
		goto bR
	}
	J = bg
	H = bh
	R = O
bS:
	pd = m.G1
	if pd == 0 {
		goto bT
	}
	K = h
	L = Q
bU:
	pg = m.G1
	if pg == 0 {
		goto bV
	}
	cQ = am
bW:
	ph = m.G1
	if ph == 0 {
		goto bX
	}
	bi = cQ
bY:
	pi = m.G1
	if base.B2i32(pi == 0)|base.B2i32(k == 13) != 0 {
		goto bZ
	}
b0:
	pZ = m.G1
	if pZ == 0 {
		aO = K
		aP = bi
		aQ = L
		aR = J
		aS = H
		aT = R
		az = D
		aU = I
		goto d
	}
	hT = bi
b1:
	p0 = m.G1
	if p0 == 0 {
		goto b2
	}
	bm = hT
b3:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(k == 14) != 0 {
		goto b4
	}
b5:
	qI = m.G1
	if qI == 0 {
		aO = K
		aP = bm
		aQ = L
		aR = J
		aS = H
		aT = R
		az = D
		aU = I
		goto d
	}
	en = bm
b6:
	qJ = m.G1
	if qJ != 0 {
		goto b7
	}
	cX = base.B2i32(en == 0)
b8:
	qK = m.G1
	if qK == 0 {
		goto b9
	}
	bq = cX
ca:
	qL = m.G1
	if base.B2i32(qL == 0)|base.B2i32(k == 15) != 0 {
		goto cb
	}
cc:
	rs = m.G1
	if rs == 0 {
		aO = K
		aP = bq
		aQ = L
		aR = J
		aS = H
		aT = R
		az = D
		aU = I
		goto d
	}
	ie = bq
cd:
	rt = m.G1
	if rt == 0 {
		goto ce
	}
	bu = ie
cf:
	ru = m.G1
	if base.B2i32(ru == 0)|base.B2i32(k == 16) != 0 {
		goto cg
	}
ch:
	sb = m.G1
	if sb == 0 {
		aO = K
		aP = bu
		aQ = L
		aR = J
		aS = H
		aT = R
		az = D
		aU = I
		goto d
	}
	eC = K
	iq = bu
	eD = L
ci:
	sc = m.G1
	if sc == 0 {
		goto cj
	}
	is = iq
ck:
	aO = eC
	aP = is
	aQ = eD
	aR = J
	aS = H
	aT = R
	az = D
	aU = I
d:
	sd = m.G1
	if sd == 0 {
		goto cl
	}
	c = aO
	l = aP
	f = aQ
	n = aR
	o = aS
	i = aT
	p = az
	j = aU
a:
	se = m.G1
	if se == 0 {
		goto cm
	}
	c4 = l
	aA = n
	aV = o
	aW = p
cn:
	sg = m.G1
	if sg == 0 {
		goto co
	}
	by = c4
	bz = f
	bA = i
	c5 = j
cp:
	sh = m.G1
	if sh == 0 {
		goto cq
	}
	c6 = c5
cr:
	sj = m.G1
	if base.B2i32(sj == 0)|base.B2i32(k == 17) != 0 {
		goto cs
	}
	iy = by
ct:
	sm = m.G1
	if sm == 0 {
		goto cu
	}
	iB = iy
	iC = bz
cv:
	eF = iB
	eG = iC
	eH = c6
cw:
	sp = m.G1
	if base.B2i32(sp == 0)|base.B2i32(k == 18) != 0 {
		goto cx
	}
cy:
	sr = m.G1
	if sr == 0 {
		goto cz
	}
	iE = eF
cA:
	eI = iE
	eJ = eG
	eK = bA
	bB = eH
cB:
	ss = m.G1
	if base.B2i32(ss == 0)|base.B2i32(k == 19) != 0 {
		goto cC
	}
cD:
	su = m.G1
	if su == 0 {
		goto cE
	}
	c7 = eI
	bC = eJ
	aX = aA
	c8 = aV
	c9 = eK
	da = aW
cF:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(k == 20) != 0 {
		goto cG
	}
cH:
	tl = m.G1
	if tl == 0 {
		goto cI
	}
	df = c7
cJ:
	tn = m.G1
	if tn == 0 {
		goto cK
	}
	dg = df
	dh = bC
	di = c8
cL:
	tq = m.G1
	if base.B2i32(tq == 0)|base.B2i32(k == 21) != 0 {
		goto cM
	}
cN:
	iY = dg
	iZ = dh
	eX = di
cO:
	ts = m.G1
	if base.B2i32(ts == 0)|base.B2i32(k == 22) != 0 {
		goto cP
	}
cQ:
	tu = m.G1
	if tu != 0 {
		goto cR
	}
	i0 = 0
cS:
	B = i0
c:
	tv = m.G1
	if tv == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 36
	i5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(i5)))
	i6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	i7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ja = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	jc = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	jd = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	je = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = i6
	aa = je
	q = i7
	eY = i8
	eZ = i9
	bE = ja
	bF = jb
	e0 = jc
	bG = jd
	goto W
b:
	tw = m.G2
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tx))) = z
	ty = m.G2
	tz = m.G2
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	*(*int32)(unsafe.Add(a, uint32(ty))) = tA + 4
	tB = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(tB)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = y
	tC = m.G2
	tD = m.G2
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE + 36
	m.StepsLeft = b
	return 0
X:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	k = jl
	goto Y
Z:
	jn = m.G0
	e1 = jn - 112
	m.G0 = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	jo = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bH = e2
	bI = base.B2i32(uint32(jo) <= uint32(e2))
	g = e1
	goto aa
ab:
	if bI != 0 {
		dj = bI
		goto q
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(d+208))))
	e3 = jq & 8
	if e3 != 0 {
		dj = e3
		goto q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	e5 = base.B2i32(uint32(e4) < 2)
	if uint32(e4) < 2 {
		F = bH
		e9 = e5
		goto ah
	}
	dj = e5
q:
	bJ = dj
	goto ac
ad:
	e7 = 1
	m.StepsLeft = b - 1
	js = Fn4317(m, d, e7)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == e7 {
		r = d
		s = aa
		t = q
		u = bH
		v = bJ
		w = bE
		x = bF
		y = bG
		z = 0
		goto b
	}
	bK = js
	goto ae
af:
	if bK != 0 {
		c = d
		l = aa
		f = q
		n = bK
		o = bJ
		i = bE
		p = bF
		j = bG
		goto a
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d+40)))
	e8 = jv
	goto ag
ai:
	fa = d + 40
	fb = F + 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ab = fc
	P = fb
	ac = fa
	e = fc - 13
	goto aj
ak:
	switch e {
	case 0:
		goto cU
	default:
		B = ab
		goto c
	case 35, 36, 37, 38, 39, 40, 41, 42:
		goto cV
	case 54:
		C = d
		ak = aa
		Y = q
		gI = F
		cn = ab
		aH = P
		co = ac
		goto bc
	case 64:
		N = aa
		goto at
	case 84:
		goto cW
	case 85:
		fq = aa
		goto ap
	case 86:
		dR = d
		ct = aa
		dS = q
		gW = F
		gX = ab
		a8 = P
		dT = ac
		goto bn
	case 88:
		goto cX
	case 89:
		goto cY
	case 97:
		goto r
	case 101:
		goto cZ
	case 102:
		fr = aa
		goto ar
	case 103:
		goto c0
	case 105:
		goto c1
	case 107:
	}
	bM = g + 96
	goto al
cV:
	*(*int32)(unsafe.Add(a, uint32(ac))) = F
	fe = d + 208
	jA = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = jA & -9
	jB = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if uint32(F) <= uint32(jB) {
		aB = F
		goto h
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jC != 10 {
		aB = F
		goto h
	}
	dk = F - 1
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if jD != 13 {
		aB = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+40))) = dk
	aB = dk
h:
	ff = 3
	fg = ff
	bL = aB
	dl = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if uint32((fh-56)&255) < 248 {
		fl = bL
		fm = dl
		goto c3
	}
	fi = (fh-48)&255 | dl<<3
	fj = 1
	fk = fg - fj
	if fk != 0 {
		fg = fk
		bL = bL + fj
		dl = fi
		goto c2
	}
	fl = aB + ff
	fm = fi
c3:
	*(*int32)(unsafe.Add(a, uint32(g+96))) = fl - aB
	jE = *(*int32)(unsafe.Add(a, uint32(g)+96))
	fn = d + 40
	jF = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = jE + jF
	B = fm
	goto c
cX:
	B = 27
	goto c
cW:
	B = 7
	goto c
c1:
	B = 11
	goto c
cY:
	B = 12
	goto c
cZ:
	B = 13
	goto c
c0:
	B = 9
	goto c
r:
	B = 10
	goto c
cU:
	fd = 13
	jy = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if uint32(jy) <= uint32(P) {
		B = fd
		goto c
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jz != 10 {
		B = fd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+40))) = F + 2
	goto r
am:
	m.StepsLeft = b - 1
	jH = Fn4338(m, d, bM)
	a = m.M
	b = m.StepsLeft
	fo = 1
	jI = m.G1
	if jI == fo {
		r = d
		s = bM
		t = q
		u = F
		v = ab
		w = P
		x = ac
		y = e
		z = fo
		goto b
	}
	dm = jH
	goto an
ao:
	jK = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if jK != 0 {
		goto c4
	}
	fp = 0
c5:
	B = fp
	goto c
c4:
	fp = dm
	goto c5
aq:
	B = 8
	goto c
as:
	B = 32
	goto c
au:
	jO = base.B2i32(1 < uint32(N))
	if 1 < uint32(N) {
		c = d
		l = N
		f = q
		n = jO
		o = ab
		i = P
		p = ac
		j = e
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bN = base.B2i32(uint32(jP) <= uint32(P))
	goto av
aw:
	if bN != 0 {
		dn = bN
		goto s
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(d+208))))
	fs = jR & 8
	if fs != 0 {
		dn = fs
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d+32)))
	fu = base.B2i32(uint32(ft) < 2)
	if uint32(ft) < 2 {
		fz = fu
		A = P
		goto aC
	}
	dn = fu
s:
	do = dn
	goto ax
ay:
	fv = 1
	m.StepsLeft = b - 1
	jT = Fn4317(m, d, fv)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == fv {
		r = d
		s = N
		t = q
		u = do
		v = ab
		w = P
		x = ac
		y = e
		z = 2
		goto b
	}
	bO = jT
	goto az
aA:
	if bO != 0 {
		c = d
		l = N
		f = q
		n = bO
		o = ab
		i = P
		p = ac
		j = e
		goto a
	}
	fw = d + 40
	jW = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = fw
	fy = jW
	goto aB
aD:
	ad = A + 1
	*(*int32)(unsafe.Add(a, uint32(d+40))) = ad
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aC = base.B2i32(ao == 45)
	if aC != 0 {
		dp = ao
		dq = ad
		ae = aC
		goto aE
	}
	jY = base.B2i32(ao != 13)
	if ao != 13 {
		c = d
		l = jY
		f = q
		n = ao
		o = ad
		i = A
		p = aC
		j = e
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d+44)))
	jZ = base.B2i32(uint32(fA) <= uint32(ad))
	if uint32(fA) <= uint32(ad) {
		c = d
		l = jZ
		f = q
		n = ao
		o = ad
		i = A
		p = aC
		j = e
		goto a
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	j0 = base.B2i32(fB != 10)
	if fB != 10 {
		c = d
		l = j0
		f = q
		n = ao
		o = ad
		i = A
		p = aC
		j = e
		goto a
	}
	fC = d + 40
	fD = A + 2
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD
	c = d
	l = fD
	f = q
	n = fC
	o = ad
	i = A
	p = aC
	j = e
	goto a
aF:
	dr = 0
	j2 = m.G1
	if j2 == 2 {
		goto c6
	}
	S = d
	fE = dr
	fF = dr
	bQ = 1
c7:
	kb = m.G1
	if kb == 2 {
		goto c8
	}
	fG = dr
c9:
	ki = m.G1
	if ki == 0 {
		goto da
	}
	bR = fE
	ds = fF
db:
	kk = m.G1
	if kk == 0 {
		goto dc
	}
	bS = ds
dd:
	kn = m.G1
	fJ = 0
	if base.B2i32(kn == fJ)|base.B2i32(fG == fJ) != 0 {
		goto de
	}
	fK = bQ
df:
	kq = m.G1
	if kq == 0 {
		goto dg
	}
	fL = bR
dh:
	bT = fL
	fM = bS
di:
	ks = m.G1
	if ks == 0 {
		goto dj
	}
	fO = fM
dk:
	bU = fO
i:
	kv = m.G1
	if kv == 0 {
		goto dl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	kF = m.G1
	if kF == 1 {
		r = d
		s = N
		t = q
		u = dp
		v = dq
		w = A
		x = ae
		y = e
		z = 3
		goto b
	}
	ap = du
	goto aG
c6:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 16
	j6 = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	j8 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	S = j7
	fE = ka
	fF = j9
	bQ = j8
	goto c7
dm:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = S
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = bR
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 16
	du = 0
	goto j
c8:
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke - 4
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	fG = kh
	goto c9
da:
	fH = *(*int32)(unsafe.Add(a, uint32(S+40)))
	kj = *(*int32)(unsafe.Add(a, uint32(S+44)))
	bR = fH
	ds = base.B2i32(uint32(kj) <= uint32(fH))
	goto db
dc:
	if ds != 0 {
		goto t
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(S+208))))
	if kl&8 != 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(S+32)))
	km = base.B2i32(uint32(fI) < 2)
	if uint32(fI) < 2 {
		bT = bR
		fM = km
		goto di
	}
t:
	bS = -1
	goto dd
de:
	m.StepsLeft = b - 1
	ko = Fn4317(m, S, bQ)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		goto dm
	}
	fK = ko
	goto df
dg:
	if fK != 0 {
		bU = bS
		goto i
	}
	kr = *(*int32)(unsafe.Add(a, uint32(S+40)))
	fL = kr
	goto dh
dj:
	dt = bT + 1
	*(*int32)(unsafe.Add(a, uint32(S+40))) = dt
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fN != 13 {
		bU = fN
		goto i
	}
	kt = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if uint32(kt) <= uint32(dt) {
		goto dn
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if ku != 10 {
		bU = 13
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S+40))) = bT + 2
	fO = 10
	goto dk
dn:
	du = 13
	goto j
dl:
	du = bU
	goto j
aH:
	kH = base.B2i32(ap == -1)
	if ap == -1 {
		c = d
		l = N
		f = q
		n = ap
		o = kH
		i = A
		p = ae
		j = e
		goto a
	}
	bW = base.B2i32(ap != 92)
	goto aI
aJ:
	if bW != 0 {
		aj = d
		aE = N
		E = ap
		f3 = bW
		goto aU
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d+40)))
	kJ = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bX = fP
	aD = base.B2i32(uint32(kJ) <= uint32(fP))
	goto aK
aL:
	if aD != 0 {
		b6 = N
		b7 = bX
		goto o
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fR = base.B2i32(fQ|32 != 117)
	if fQ|32 != 117 {
		b6 = N
		b7 = fR
		goto o
	}
	bY = fR
	goto aM
aN:
	dv = 0
	kM = m.G1
	if kM == 2 {
		goto do
	}
	T = d
	fS = dv
	fT = dv
	b0 = 1
dp:
	kV = m.G1
	if kV == 2 {
		goto dq
	}
	fU = dv
dr:
	k2 = m.G1
	if k2 == 0 {
		goto ds
	}
	b1 = fS
	dw = fT
dt:
	k4 = m.G1
	if k4 == 0 {
		goto du
	}
	b2 = dw
dv:
	k7 = m.G1
	fX = 0
	if base.B2i32(k7 == fX)|base.B2i32(fU == fX) != 0 {
		goto dw
	}
	fY = b0
dx:
	la = m.G1
	if la == 0 {
		goto dy
	}
	fZ = b1
dz:
	b3 = fZ
	f0 = b2
dA:
	lc = m.G1
	if lc == 0 {
		goto dB
	}
	f2 = f0
dC:
	b4 = f2
k:
	lf = m.G1
	if lf == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	lp = m.G1
	if lp == 1 {
		r = d
		s = N
		t = q
		u = bY
		v = aD
		w = A
		x = ae
		y = e
		z = 4
		goto b
	}
	dz = dy
	goto aO
do:
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP - 16
	kQ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	kS = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	T = kR
	fS = kU
	fT = kT
	b0 = kS
	goto dp
dE:
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = 0
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk + 4
	ll = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = T
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = b1
	lm = m.G2
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = lo + 16
	dy = 0
	goto l
dq:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	fU = k1
	goto dr
ds:
	fV = *(*int32)(unsafe.Add(a, uint32(T+40)))
	k3 = *(*int32)(unsafe.Add(a, uint32(T+44)))
	b1 = fV
	dw = base.B2i32(uint32(k3) <= uint32(fV))
	goto dt
du:
	if dw != 0 {
		goto u
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+208))))
	if k5&8 != 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(T+32)))
	k6 = base.B2i32(uint32(fW) < 2)
	if uint32(fW) < 2 {
		b3 = b1
		f0 = k6
		goto dA
	}
u:
	b2 = -1
	goto dv
dw:
	m.StepsLeft = b - 1
	k8 = Fn4317(m, T, b0)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		goto dE
	}
	fY = k8
	goto dx
dy:
	if fY != 0 {
		b4 = b2
		goto k
	}
	lb = *(*int32)(unsafe.Add(a, uint32(T+40)))
	fZ = lb
	goto dz
dB:
	dx = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(T+40))) = dx
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if f1 != 13 {
		b4 = f1
		goto k
	}
	ld = *(*int32)(unsafe.Add(a, uint32(T+44)))
	if uint32(ld) <= uint32(dx) {
		goto dF
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if le != 10 {
		b4 = 13
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(T+40))) = b3 + 2
	f2 = 10
	goto dC
dF:
	dy = 13
	goto l
dD:
	dy = b4
	goto l
aP:
	b8 = b6
	goto aQ
aR:
	m.StepsLeft = b - 1
	lt = Fn4332(m, d, b8, q)
	a = m.M
	b = m.StepsLeft
	lu = m.G1
	if lu == 1 {
		r = d
		s = b8
		t = q
		u = b7
		v = aD
		w = A
		x = ae
		y = e
		z = 5
		goto b
	}
	dA = lt
	goto aS
aT:
	B = dA | 128
	goto c
aV:
	aZ = f3
	goto aW
aX:
	f4 = lw
	goto aY
aZ:
	ly = m.G1
	if base.B2i32(ly == 0)|base.B2i32(k == 6) != 0 {
		goto dG
	}
dH:
	mm = m.G1
	if mm == 0 {
		c = aj
		l = aE
		f = q
		n = E
		o = aZ
		i = A
		p = ae
		j = e
		goto a
	}
	goto a0
dG:
	aq = 0
	lz = m.G1
	if lz == 2 {
		goto dI
	}
	aF = aj
	f5 = aq
	f6 = aq
	f7 = aq
	f8 = aq
	f9 = aq
	ga = aq
dJ:
	lL = m.G1
	if lL == 2 {
		goto dK
	}
	dB = aq
dL:
	lS = m.G1
	if lS == 0 {
		goto dM
	}
	b9 = f5
	ca = f6
	a0 = f7
	cb = f8
	dC = f9
	dD = ga
dN:
	lX = m.G1
	ge = 0
	if base.B2i32(lX == ge)|base.B2i32(dB == ge) != 0 {
		goto dO
	}
	cc = b9
dP:
	l3 = m.G1
	if l3 != 0 {
		goto dQ
	}
	dE = base.B2i32(0 < cc)
dR:
	l4 = m.G1
	if l4 == 0 {
		goto dS
	}
	dF = cb
dT:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(dB == 1) != 0 {
		goto dU
	}
dV:
	l8 = m.G1
	if l8 == 0 {
		goto v
	}
	dG = dF
dW:
	l9 = m.G1
	if l9 == 0 {
		goto dX
	}
v:
	mb = m.G1
	if mb == 0 {
		goto dY
	}
w:
	ml = m.G1
	if ml == 1 {
		r = aj
		s = aE
		t = q
		u = E
		v = aZ
		w = A
		x = ae
		y = e
		z = 6
		goto b
	}
	goto dH
dI:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 28
	lD = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(lD)))
	lE = *(*int32)(unsafe.Add(a, uint32(ar)))
	lF = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	lJ = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	lK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aF = lE
	f5 = lK
	f6 = lF
	f7 = lG
	f8 = lH
	f9 = lI
	ga = lJ
	goto dJ
x:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = gk
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aF
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = gh
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = gi
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = dD
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 28
	goto w
dK:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	dB = lR
	goto dL
dM:
	lT = m.G0
	gb = lT - 16
	m.G0 = gb
	lU = *(*int32)(unsafe.Add(a, uint32(aF+44)))
	gc = aF + 128
	lV = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = aF + 40
	lW = *(*int32)(unsafe.Add(a, uint32(gd)))
	b9 = lW - 1
	ca = lU
	a0 = gb
	cb = gd
	dC = gc
	dD = lV
	goto dN
dO:
	m.StepsLeft = b - 1
	lY = Fn1982(m, b9, ca, dD)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		gh = b9
		gi = ca
		gj = cb
		gk = 0
		goto x
	}
	cc = lY
	goto dP
dQ:
	dE = ca
	goto dR
dS:
	if dE != 0 {
		dG = cb
		goto dW
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	gf = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = gf
	dF = gf
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn4199(m, aF, 0, 16918318, a0)
	a = m.M
	b = m.StepsLeft
	gg = 1
	l7 = m.G1
	if l7 == gg {
		gh = cc
		gi = dE
		gj = dF
		gk = gg
		goto x
	}
	goto dV
dX:
	ma = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = cc + ma - 1
	goto v
dY:
	m.G0 = a0 + 16
	goto w
a1:
	switch E - 9 {
	case 0:
		goto dZ
	case 1:
		goto d0
	case 2:
		goto d1
	case 3:
		goto d2
	case 4:
		goto d3
	default:
		gl = 0
	case 23:
		goto d4
	}
d5:
	at = gl
e:
	cd = at
	ce = base.B2i32(at == 0)
	goto a2
d2:
	gl = 102
	goto d5
d3:
	at = 114
	goto e
d1:
	at = 118
	goto e
dZ:
	at = 116
	goto e
d0:
	at = 110
	goto e
d4:
	at = 115
	goto e
a3:
	if ce != 0 {
		cj = aj
		gA = aE
		ck = q
		cl = cd
		cm = ce
		goto a8
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aj+116)))
	mq = *(*int32)(unsafe.Add(a, uint32(aj+120)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cd
	gm = 16876026
	if E == 127 {
		goto d6
	}
	dH = 16875986
d7:
	if uint32(E) < 32 {
		goto d8
	}
	gn = dH
d9:
	if aE != 0 {
		goto ea
	}
	gp = 16876026
eb:
	a1 = mq
	a2 = g + 16
	a3 = gp
	cf = dH
	a4 = mp
	goto a4
d6:
	dH = gm
	goto d7
d8:
	gn = gm
	goto d9
ea:
	gp = gn
	goto eb
a5:
	dI = 0
	ms = m.G1
	if ms == 2 {
		goto ec
	}
	cg = a1
	ch = a4
	ci = a3
	a6 = a2
	gq = dI
ed:
	mC = m.G1
	if mC == 2 {
		goto ee
	}
	dJ = dI
ef:
	mJ = m.G1
	if mJ == 0 {
		goto eg
	}
	aG = gq
	gs = dI
eh:
	mN = m.G1
	if mN == 0 {
		goto ei
	}
ej:
	mO = m.G1
	gt = 0
	if base.B2i32(mO == gt)|base.B2i32(dJ == gt) != 0 {
		goto ek
	}
	dK = a6
el:
	mR = m.G1
	if mR == 0 {
		goto em
	}
	dL = cg
	dM = ch
	dN = ci
en:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(dJ == 1) != 0 {
		goto eo
	}
y:
	mX = m.G1
	if mX == 0 {
		goto ep
	}
z:
	m7 = m.G1
	if m7 == 1 {
		r = a1
		s = a2
		t = a3
		u = E
		v = cf
		w = A
		x = a4
		y = e
		z = 7
		goto b
	}
	goto a6
ec:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 20
	mw = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(a5)))
	my = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	mB = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	cg = mx
	ch = my
	ci = mz
	a6 = mA
	gq = mB
	goto ed
A:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = gz
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = aG
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 20
	goto z
ee:
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF - 4
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	dJ = mI
	goto ef
eg:
	mK = m.G0
	gr = mK - 16
	m.G0 = gr
	m.StepsLeft = b - 1
	mL = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	aG = gr
	gs = base.B2i32(mM == 2)
	goto eh
ei:
	if gs != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = a6
	goto ej
ek:
	gu = 0
	m.StepsLeft = b - 1
	mP = Fn2318(m, gu, cg, ch, ci, a6)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		gv = cg
		gw = ch
		gx = ci
		gy = a6
		gz = gu
		goto A
	}
	dK = mP
	goto el
em:
	mS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = dK
	mT = *(*int32)(unsafe.Add(a, _consts[2]))
	dL = mT
	dM = aG + 12
	dN = mS
	goto en
eo:
	dO = 1
	m.StepsLeft = b - 1
	mV = Fn6250(m, dN, dL, dO, dM)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == dO {
		gv = dL
		gw = dM
		gx = dN
		gy = dK
		gz = dO
		goto A
	}
	goto y
ep:
	m.G0 = aG + 16
	goto z
a9:
	na = base.B2i32(uint32(E) < 32)
	if uint32(E) < 32 {
		c = cj
		l = na
		f = ck
		n = E
		o = cl
		i = A
		p = cm
		j = e
		goto a
	}
	gB = base.B2i32(E == 127)
	if E == 127 {
		c = cj
		l = gB
		f = ck
		n = E
		o = cl
		i = A
		p = cm
		j = e
		goto a
	}
	gC = gB
	goto ba
bb:
	B = E | 128
	goto c
bd:
	nd = *(*int32)(unsafe.Add(a, uint32(C+44)))
	cp = base.B2i32(uint32(nd) <= uint32(aH))
	goto be
bf:
	if cp != 0 {
		dP = cp
		goto B
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(C+208))))
	gJ = nf & 8
	if gJ != 0 {
		dP = gJ
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C+32)))
	gL = base.B2i32(uint32(gK) < 2)
	if uint32(gK) < 2 {
		gQ = gL
		U = aH
		goto bl
	}
	dP = gL
B:
	dQ = dP
	goto bg
bh:
	gM = 1
	m.StepsLeft = b - 1
	nh = Fn4317(m, C, gM)
	a = m.M
	b = m.StepsLeft
	ni = m.G1
	if ni == gM {
		r = C
		s = ak
		t = Y
		u = dQ
		v = cn
		w = aH
		x = co
		y = e
		z = 8
		goto b
	}
	cq = nh
	goto bi
bj:
	if cq != 0 {
		c = C
		l = ak
		f = Y
		n = cq
		o = cn
		i = aH
		p = co
		j = e
		goto a
	}
	gN = C + 40
	nk = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = gN
	gP = nk
	goto bk
bm:
	af = U + 1
	*(*int32)(unsafe.Add(a, uint32(C+40))) = af
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cr = base.B2i32(au != 13)
	if cr == 0 {
		goto eq
	}
	cs = ak & 1
	if cs != 0 {
		c = C
		l = ak
		f = Y
		n = af
		o = au
		i = U
		p = cs
		j = e
		goto a
	}
	gV = base.B2i32(au == 45)
	if au == 45 {
		h = C
		V = ak
		Q = Y
		a9 = af
		g0 = gV
		cu = U
		cv = cs
		goto bq
	}
	c = C
	l = ak
	f = Y
	n = af
	o = gV
	i = U
	p = cs
	j = e
	goto a
eq:
	gR = *(*int32)(unsafe.Add(a, uint32(C+44)))
	nm = base.B2i32(uint32(gR) <= uint32(af))
	if uint32(gR) <= uint32(af) {
		c = C
		l = nm
		f = Y
		n = af
		o = au
		i = U
		p = cr
		j = e
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	nn = base.B2i32(gS != 10)
	if gS != 10 {
		c = C
		l = nn
		f = Y
		n = af
		o = au
		i = U
		p = cr
		j = e
		goto a
	}
	gT = C + 40
	gU = U + 2
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	c = C
	l = gU
	f = Y
	n = gT
	o = au
	i = U
	p = cr
	j = e
	goto a
bo:
	dU = ct & 1
	if dU != 0 {
		c = dR
		l = ct
		f = dS
		n = a8
		o = dU
		i = a8
		p = dT
		j = e
		goto a
	}
	gY = a8
	gZ = dU
	goto bp
br:
	nq = *(*int32)(unsafe.Add(a, uint32(h+44)))
	cw = base.B2i32(uint32(nq) <= uint32(a9))
	goto bs
bt:
	if cw != 0 {
		dV = cw
		goto C
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(h+208))))
	g1 = ns & 8
	if g1 != 0 {
		dV = g1
		goto C
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(h+32)))
	g3 = base.B2i32(uint32(g2) < 2)
	if uint32(g2) < 2 {
		al = a9
		g6 = g3
		goto bz
	}
	dV = g3
C:
	cx = dV
	goto bu
bv:
	g4 = 1
	m.StepsLeft = b - 1
	nu = Fn4317(m, h, g4)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == g4 {
		r = h
		s = V
		t = Q
		u = a9
		v = cx
		w = cu
		x = cv
		y = e
		z = 9
		goto b
	}
	cy = nu
	goto bw
bx:
	if cy != 0 {
		c = h
		l = V
		f = Q
		n = cy
		o = cx
		i = cu
		p = cv
		j = e
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(h+40)))
	g5 = nx
	goto by
bA:
	g7 = al + 1
	*(*int32)(unsafe.Add(a, uint32(h+40))) = g7
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dW != 63 {
		G = dW
		O = g7
		aI = base.B2i32(dW == 92)
		goto bB
	}
	B = 127
	goto c
bC:
	if aI != 0 {
		nC = *(*int32)(unsafe.Add(a, uint32(h+44)))
		cA = base.B2i32(uint32(nC) <= uint32(O))
		goto bD
	}
	ba = 13
	cz = base.B2i32(G != ba)
	if G != ba {
		bd = V
		hp = al
		hq = ba
		be = cz
		goto bM
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h+44)))
	nA = base.B2i32(uint32(g8) <= uint32(O))
	if uint32(g8) <= uint32(O) {
		am = V
		bg = al
		bh = nA
		D = ba
		I = cz
		goto g
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	nB = base.B2i32(g9 != 10)
	if g9 != 10 {
		am = V
		bg = al
		bh = nB
		D = ba
		I = cz
		goto g
	}
	ha = h + 40
	hb = al + 2
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb
	am = V
	bg = hb
	bh = ha
	D = 10
	I = cz
	goto g
bE:
	if cA != 0 {
		cJ = V
		bb = cA
		goto p
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	hd = base.B2i32(hc|32 != 117)
	if hc|32 != 117 {
		cJ = V
		bb = hd
		goto p
	}
	cB = hd
	goto bF
bG:
	dX = 0
	nF = m.G1
	if nF == 2 {
		goto er
	}
	W = h
	he = dX
	hf = dX
	cD = 1
es:
	nO = m.G1
	if nO == 2 {
		goto et
	}
	hg = dX
eu:
	nV = m.G1
	if nV == 0 {
		goto ev
	}
	cE = he
	dY = hf
ew:
	nX = m.G1
	if nX == 0 {
		goto ex
	}
	cF = dY
ey:
	n0 = m.G1
	hj = 0
	if base.B2i32(n0 == hj)|base.B2i32(hg == hj) != 0 {
		goto ez
	}
	hk = cD
eA:
	n3 = m.G1
	if n3 == 0 {
		goto eB
	}
	hl = cE
eC:
	cG = hl
	hm = cF
eD:
	n5 = m.G1
	if n5 == 0 {
		goto eE
	}
	ho = hm
eF:
	cH = ho
m:
	n8 = m.G1
	if n8 == 0 {
		goto eG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	oi = m.G1
	if oi == 1 {
		r = h
		s = V
		t = Q
		u = cB
		v = G
		w = O
		x = aI
		y = e
		z = 10
		goto b
	}
	d1 = d0
	goto bH
er:
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI - 16
	nJ = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nK = *(*int32)(unsafe.Add(a, uint32(cC)))
	nL = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	W = nK
	he = nN
	hf = nM
	cD = nL
	goto es
eH:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = 0
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = W
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cE
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 16
	d0 = 0
	goto n
et:
	nP = m.G2
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nP))) = nR - 4
	nS = m.G2
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	hg = nU
	goto eu
ev:
	hh = *(*int32)(unsafe.Add(a, uint32(W+40)))
	nW = *(*int32)(unsafe.Add(a, uint32(W+44)))
	cE = hh
	dY = base.B2i32(uint32(nW) <= uint32(hh))
	goto ew
ex:
	if dY != 0 {
		goto D
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(W+208))))
	if nY&8 != 0 {
		goto D
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W+32)))
	nZ = base.B2i32(uint32(hi) < 2)
	if uint32(hi) < 2 {
		cG = cE
		hm = nZ
		goto eD
	}
D:
	cF = -1
	goto ey
ez:
	m.StepsLeft = b - 1
	n1 = Fn4317(m, W, cD)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		goto eH
	}
	hk = n1
	goto eA
eB:
	if hk != 0 {
		cH = cF
		goto m
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(W+40)))
	hl = n4
	goto eC
eE:
	dZ = cG + 1
	*(*int32)(unsafe.Add(a, uint32(W+40))) = dZ
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if hn != 13 {
		cH = hn
		goto m
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(W+44)))
	if uint32(n6) <= uint32(dZ) {
		goto eI
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if n7 != 10 {
		cH = 13
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W+40))) = cG + 2
	ho = 10
	goto eF
eI:
	d0 = 13
	goto n
eG:
	d0 = cH
	goto n
bI:
	bc = cJ
	goto bJ
bK:
	m.StepsLeft = b - 1
	om = Fn4332(m, h, bc, Q)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		r = h
		s = bc
		t = Q
		u = bb
		v = G
		w = O
		x = aI
		y = e
		z = 11
		goto b
	}
	d2 = om
	goto bL
bN:
	hr = base.B2i32(0 <= base.I32_extend8_s(G))
	if 0 <= base.I32_extend8_s(G) {
		am = bd
		bg = hr
		bh = G
		D = G
		I = be
		goto g
	}
	cK = hr
	cL = G
	goto bO
bP:
	av = 0
	or = m.G1
	if or == 2 {
		goto eJ
	}
	aJ = h
	hs = av
	ht = av
	hu = av
	hv = av
	hw = av
	hx = av
eK:
	oD = m.G1
	if oD == 2 {
		goto eL
	}
	d3 = av
eM:
	oK = m.G1
	if oK == 0 {
		goto eN
	}
	cM = hs
	cN = ht
	bf = hu
	cO = hv
	d4 = hw
	d5 = hx
eO:
	oP = m.G1
	hB = 0
	if base.B2i32(oP == hB)|base.B2i32(d3 == hB) != 0 {
		goto eP
	}
	cP = cM
eQ:
	oS = m.G1
	if oS != 0 {
		goto eR
	}
	d6 = base.B2i32(0 < cP)
eS:
	oT = m.G1
	if oT == 0 {
		goto eT
	}
	d7 = cO
eU:
	oV = m.G1
	if base.B2i32(oV == 0)|base.B2i32(d3 == 1) != 0 {
		goto eV
	}
eW:
	oX = m.G1
	if oX == 0 {
		goto E
	}
	d8 = d7
eX:
	oY = m.G1
	if oY == 0 {
		goto eY
	}
E:
	o0 = m.G1
	if o0 == 0 {
		goto eZ
	}
F:
	pa = m.G1
	if pa == 1 {
		r = h
		s = bd
		t = Q
		u = cK
		v = G
		w = O
		x = cL
		y = be
		z = 12
		goto b
	}
	goto bQ
eJ:
	os = m.G2
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(os))) = ou - 28
	ov = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ov)))
	ow = *(*int32)(unsafe.Add(a, uint32(aw)))
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	oA = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	oB = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	oC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	aJ = ow
	hs = oC
	ht = ox
	hu = oy
	hv = oz
	hw = oA
	hx = oB
	goto eK
G:
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o2))) = hH
	o3 = m.G2
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o3))) = o5 + 4
	o6 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = hG
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = d4
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = d5
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 + 28
	goto F
eL:
	oE = m.G2
	oF = m.G2
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oG - 4
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	d3 = oJ
	goto eM
eN:
	oL = m.G0
	hy = oL - 16
	m.G0 = hy
	oM = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	hz = aJ + 128
	oN = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = aJ + 40
	oO = *(*int32)(unsafe.Add(a, uint32(hA)))
	cM = oO - 1
	cN = oM
	bf = hy
	cO = hA
	d4 = hz
	d5 = oN
	goto eO
eP:
	m.StepsLeft = b - 1
	oQ = Fn1982(m, cM, cN, d5)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		hE = cM
		hF = cN
		hG = cO
		hH = 0
		goto G
	}
	cP = oQ
	goto eQ
eR:
	d6 = cN
	goto eS
eT:
	if d6 != 0 {
		d8 = cO
		goto eX
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d4)))
	hC = *(*int32)(unsafe.Add(a, uint32(oU+4)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = hC
	d7 = hC
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn4199(m, aJ, 0, 16918318, bf)
	a = m.M
	b = m.StepsLeft
	hD = 1
	oW = m.G1
	if oW == hD {
		hE = cP
		hF = d6
		hG = d7
		hH = hD
		goto G
	}
	goto eW
eY:
	oZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = cP + oZ - 1
	goto E
eZ:
	m.G0 = bf + 16
	goto F
bR:
	switch D - 9 {
	case 0:
		goto e0
	case 1:
		goto e1
	case 2:
		goto e2
	case 3:
		goto e3
	case 4:
		goto e4
	default:
		hI = 0
	case 23:
		goto e5
	}
e6:
	ay = hI
f:
	J = base.B2i32(D != 127) & base.B2i32(31 < uint32(D))
	H = ay
	R = base.B2i32(ay == 0)
	goto bS
e3:
	hI = 102
	goto e6
e4:
	ay = 114
	goto f
e2:
	ay = 118
	goto f
e0:
	ay = 116
	goto f
e1:
	ay = 110
	goto f
e5:
	ay = 115
	goto f
bT:
	if R != 0 {
		eC = h
		iq = am
		eD = Q
		goto ci
	}
	pe = *(*int32)(unsafe.Add(a, uint32(h+116)))
	pf = *(*int32)(unsafe.Add(a, uint32(h+120)))
	K = pf
	L = pe
	goto bU
bV:
	if J != 0 {
		en = am
		goto b6
	}
	cQ = base.B2i32(am == 0)
	goto bW
bX:
	if cQ != 0 {
		hT = cQ
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = H
	bi = g + 80
	goto bY
bZ:
	d9 = 0
	pj = m.G1
	if pj == 2 {
		goto e7
	}
	cR = K
	cS = L
	cT = 16876026
	bk = bi
	hJ = d9
e8:
	pt = m.G1
	if pt == 2 {
		goto e9
	}
	ea = d9
fa:
	pA = m.G1
	if pA == 0 {
		goto fb
	}
	aK = hJ
	hL = d9
fc:
	pE = m.G1
	if pE == 0 {
		goto fd
	}
fe:
	pF = m.G1
	hM = 0
	if base.B2i32(pF == hM)|base.B2i32(ea == hM) != 0 {
		goto ff
	}
	eb = bk
fg:
	pI = m.G1
	if pI == 0 {
		goto fh
	}
	ec = cR
	ed = cS
	ee = cT
fi:
	pL = m.G1
	if base.B2i32(pL == 0)|base.B2i32(ea == 1) != 0 {
		goto fj
	}
H:
	pO = m.G1
	if pO == 0 {
		goto fk
	}
I:
	pY = m.G1
	if pY == 1 {
		r = K
		s = bi
		t = L
		u = J
		v = H
		w = R
		x = D
		y = I
		z = 13
		goto b
	}
	goto b0
e7:
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm - 20
	pn = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(pn)))
	po = *(*int32)(unsafe.Add(a, uint32(bj)))
	pp = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	cR = po
	cS = pp
	cT = pq
	bk = pr
	hJ = ps
	goto e8
J:
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = hS
	pR = m.G2
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = pT + 4
	pU = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(pU)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = hO
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = hQ
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = aK
	pV = m.G2
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pV))) = pX + 20
	goto I
e9:
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw - 4
	px = m.G2
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	ea = pz
	goto fa
fb:
	pB = m.G0
	hK = pB - 16
	m.G0 = hK
	m.StepsLeft = b - 1
	pC = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	aK = hK
	hL = base.B2i32(pD == 2)
	goto fc
fd:
	if hL != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bk
	goto fe
ff:
	hN = 0
	m.StepsLeft = b - 1
	pG = Fn2318(m, hN, cR, cS, cT, bk)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		hO = cR
		hP = cS
		hQ = cT
		hR = bk
		hS = hN
		goto J
	}
	eb = pG
	goto fg
fh:
	pJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eb
	pK = *(*int32)(unsafe.Add(a, _consts[2]))
	ec = pK
	ed = aK + 12
	ee = pJ
	goto fi
fj:
	ef = 1
	m.StepsLeft = b - 1
	pM = Fn6250(m, ee, ec, ef, ed)
	a = m.M
	b = m.StepsLeft
	pN = m.G1
	if pN == ef {
		hO = ec
		hP = ed
		hQ = ee
		hR = eb
		hS = ef
		goto J
	}
	goto H
fk:
	m.G0 = aK + 16
	goto I
b2:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = H
	bm = g - -64
	goto b3
b4:
	eg = 0
	p2 = m.G1
	if p2 == 2 {
		goto fl
	}
	cU = K
	cV = L
	cW = 16876169
	bo = bm
	hU = eg
fm:
	qc = m.G1
	if qc == 2 {
		goto fn
	}
	eh = eg
fo:
	qj = m.G1
	if qj == 0 {
		goto fp
	}
	aL = hU
	hW = eg
fq:
	qn = m.G1
	if qn == 0 {
		goto fr
	}
fs:
	qo = m.G1
	hX = 0
	if base.B2i32(qo == hX)|base.B2i32(eh == hX) != 0 {
		goto ft
	}
	ei = bo
fu:
	qr = m.G1
	if qr == 0 {
		goto fv
	}
	ej = cU
	ek = cV
	el = cW
fw:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(eh == 1) != 0 {
		goto fx
	}
K:
	qx = m.G1
	if qx == 0 {
		goto fy
	}
L:
	qH = m.G1
	if qH == 1 {
		r = K
		s = bm
		t = L
		u = J
		v = H
		w = R
		x = D
		y = I
		z = 14
		goto b
	}
	goto b5
fl:
	p3 = m.G2
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p3))) = p5 - 20
	p6 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(p6)))
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	qb = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cU = p7
	cV = p8
	cW = p9
	bo = qa
	hU = qb
	goto fm
M:
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = h3
	qA = m.G2
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = qC + 4
	qD = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = hZ
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = aL
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG + 20
	goto L
fn:
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf - 4
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	eh = qi
	goto fo
fp:
	qk = m.G0
	hV = qk - 16
	m.G0 = hV
	m.StepsLeft = b - 1
	ql = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	aL = hV
	hW = base.B2i32(qm == 2)
	goto fq
fr:
	if hW != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bo
	goto fs
ft:
	hY = 0
	m.StepsLeft = b - 1
	qp = Fn2318(m, hY, cU, cV, cW, bo)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		hZ = cU
		h0 = cV
		h1 = cW
		h2 = bo
		h3 = hY
		goto M
	}
	ei = qp
	goto fu
fv:
	qs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ei
	qt = *(*int32)(unsafe.Add(a, _consts[2]))
	ej = qt
	ek = aL + 12
	el = qs
	goto fw
fx:
	em = 1
	m.StepsLeft = b - 1
	qv = Fn6250(m, el, ej, em, ek)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == em {
		hZ = ej
		h0 = ek
		h1 = el
		h2 = ei
		h3 = em
		goto M
	}
	goto K
fy:
	m.G0 = aL + 16
	goto L
b7:
	cX = en
	goto b8
b9:
	if cX != 0 {
		ie = cX
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = H
	bq = g + 48
	goto ca
cb:
	eo = 0
	qM = m.G1
	if qM == 2 {
		goto fz
	}
	cY = K
	cZ = L
	c0 = 16876063
	bs = bq
	h4 = eo
fA:
	qW = m.G1
	if qW == 2 {
		goto fB
	}
	ep = eo
fC:
	q3 = m.G1
	if q3 == 0 {
		goto fD
	}
	aM = h4
	h6 = eo
fE:
	q7 = m.G1
	if q7 == 0 {
		goto fF
	}
fG:
	q8 = m.G1
	h7 = 0
	if base.B2i32(q8 == h7)|base.B2i32(ep == h7) != 0 {
		goto fH
	}
	eq = bs
fI:
	rb = m.G1
	if rb == 0 {
		goto fJ
	}
	er = cY
	es = cZ
	et = c0
fK:
	re = m.G1
	if base.B2i32(re == 0)|base.B2i32(ep == 1) != 0 {
		goto fL
	}
N:
	rh = m.G1
	if rh == 0 {
		goto fM
	}
O:
	rr = m.G1
	if rr == 1 {
		r = K
		s = bq
		t = L
		u = J
		v = H
		w = R
		x = D
		y = I
		z = 15
		goto b
	}
	goto cc
fz:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 20
	qQ = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = *(*int32)(unsafe.Add(a, uint32(br)))
	qS = *(*int32)(unsafe.Add(a, uint32(br)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(br)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(br)+12))
	qV = *(*int32)(unsafe.Add(a, uint32(br)+16))
	cY = qR
	cZ = qS
	c0 = qT
	bs = qU
	h4 = qV
	goto fA
P:
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = id
	rk = m.G2
	rl = m.G2
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rm + 4
	rn = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = h9
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ia
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ib
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ic
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = aM
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + 20
	goto O
fB:
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 4
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	ep = q2
	goto fC
fD:
	q4 = m.G0
	h5 = q4 - 16
	m.G0 = h5
	m.StepsLeft = b - 1
	q5 = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	aM = h5
	h6 = base.B2i32(q6 == 2)
	goto fE
fF:
	if h6 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bs
	goto fG
fH:
	h8 = 0
	m.StepsLeft = b - 1
	q9 = Fn2318(m, h8, cY, cZ, c0, bs)
	a = m.M
	b = m.StepsLeft
	ra = m.G1
	if ra == 1 {
		h9 = cY
		ia = cZ
		ib = c0
		ic = bs
		id = h8
		goto P
	}
	eq = q9
	goto fI
fJ:
	rc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = eq
	rd = *(*int32)(unsafe.Add(a, _consts[2]))
	er = rd
	es = aM + 12
	et = rc
	goto fK
fL:
	eu = 1
	m.StepsLeft = b - 1
	rf = Fn6250(m, et, er, eu, es)
	a = m.M
	b = m.StepsLeft
	rg = m.G1
	if rg == eu {
		h9 = er
		ia = es
		ib = et
		ic = eq
		id = eu
		goto P
	}
	goto N
fM:
	m.G0 = aM + 16
	goto O
ce:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H
	bu = g + 32
	goto cf
cg:
	ev = 0
	rv = m.G1
	if rv == 2 {
		goto fN
	}
	c1 = K
	c2 = L
	c3 = 16876103
	bw = bu
	ig = ev
fO:
	rF = m.G1
	if rF == 2 {
		goto fP
	}
	ew = ev
fQ:
	rM = m.G1
	if rM == 0 {
		goto fR
	}
	aN = ig
	ii = ev
fS:
	rQ = m.G1
	if rQ == 0 {
		goto fT
	}
fU:
	rR = m.G1
	ij = 0
	if base.B2i32(rR == ij)|base.B2i32(ew == ij) != 0 {
		goto fV
	}
	ex = bw
fW:
	rU = m.G1
	if rU == 0 {
		goto fX
	}
	ey = c1
	ez = c2
	eA = c3
fY:
	rX = m.G1
	if base.B2i32(rX == 0)|base.B2i32(ew == 1) != 0 {
		goto fZ
	}
Q:
	r0 = m.G1
	if r0 == 0 {
		goto f0
	}
R:
	sa = m.G1
	if sa == 1 {
		r = K
		s = bu
		t = L
		u = J
		v = H
		w = R
		x = D
		y = I
		z = 16
		goto b
	}
	goto ch
fN:
	rw = m.G2
	rx = m.G2
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = ry - 20
	rz = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(rz)))
	rA = *(*int32)(unsafe.Add(a, uint32(bv)))
	rB = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	rE = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	c1 = rA
	c2 = rB
	c3 = rC
	bw = rD
	ig = rE
	goto fO
S:
	r1 = m.G2
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = ip
	r3 = m.G2
	r4 = m.G2
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	*(*int32)(unsafe.Add(a, uint32(r3))) = r5 + 4
	r6 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = il
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = in
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = io
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = aN
	r7 = m.G2
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	*(*int32)(unsafe.Add(a, uint32(r7))) = r9 + 20
	goto R
fP:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	ew = rL
	goto fQ
fR:
	rN = m.G0
	ih = rN - 16
	m.G0 = ih
	m.StepsLeft = b - 1
	rO = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	aN = ih
	ii = base.B2i32(rP == 2)
	goto fS
fT:
	if ii != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bw
	goto fU
fV:
	ik = 0
	m.StepsLeft = b - 1
	rS = Fn2318(m, ik, c1, c2, c3, bw)
	a = m.M
	b = m.StepsLeft
	rT = m.G1
	if rT == 1 {
		il = c1
		im = c2
		in = c3
		io = bw
		ip = ik
		goto S
	}
	ex = rS
	goto fW
fX:
	rV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = ex
	rW = *(*int32)(unsafe.Add(a, _consts[2]))
	ey = rW
	ez = aN + 12
	eA = rV
	goto fY
fZ:
	eB = 1
	m.StepsLeft = b - 1
	rY = Fn6250(m, eA, ey, eB, ez)
	a = m.M
	b = m.StepsLeft
	rZ = m.G1
	if rZ == eB {
		il = ey
		im = ez
		in = eA
		io = ex
		ip = eB
		goto S
	}
	goto Q
f0:
	m.G0 = aN + 16
	goto R
cj:
	ir = base.B2i32(J == 0)
	if J == 0 {
		c = eC
		l = ir
		f = eD
		n = J
		o = H
		i = R
		p = D
		j = I
		goto a
	}
	is = ir
	goto ck
cl:
	B = az & 159
	goto c
cm:
	eE = c + 40
	sf = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = f
	it = *(*int32)(unsafe.Add(a, uint32(c+152)))
	c4 = base.B2i32(it == 0)
	aA = eE
	aV = sf - f
	aW = it
	goto cn
co:
	if c4 != 0 {
		eI = c4
		eJ = f
		eK = i
		bB = j
		goto cB
	}
	iu = c + 48
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = f - iv
	by = iv
	bz = iw
	bA = iu
	c5 = base.B2i32(iw <= 0)
	goto cp
cq:
	if c5 != 0 {
		eF = by
		eG = bz
		eH = c5
		goto cw
	}
	si = *(*int32)(unsafe.Add(a, uint32(c+128)))
	c6 = si
	goto cr
cs:
	ix = 0
	m.StepsLeft = b - 1
	sk = Fn4322(m, c, aW, by, bz, c6, ix, ix)
	a = m.M
	b = m.StepsLeft
	sl = m.G1
	if sl == 1 {
		r = c
		s = by
		t = bz
		u = aA
		v = aV
		w = bA
		x = aW
		y = c6
		z = 17
		goto b
	}
	iy = sk
	goto ct
cu:
	sn = *(*int32)(unsafe.Add(a, uint32(c+116)))
	*(*int32)(unsafe.Add(a, uint32(c+164))) = sn
	iz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	so = *(*int32)(unsafe.Add(a, uint32(c+36)))
	iA = iz - so
	*(*int32)(unsafe.Add(a, uint32(c+168))) = iA
	iB = iA
	iC = iz
	goto cv
cx:
	m.StepsLeft = b - 1
	Fn4163(m, c, 321, 8639)
	a = m.M
	b = m.StepsLeft
	sq = m.G1
	if sq == 1 {
		r = c
		s = eF
		t = eG
		u = aA
		v = aV
		w = bA
		x = aW
		y = eH
		z = 18
		goto b
	}
	goto cy
cz:
	iD = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD
	iE = iD
	goto cA
cC:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 8642)
	a = m.M
	b = m.StepsLeft
	st = m.G1
	if st == 1 {
		r = c
		s = eI
		t = eJ
		u = aA
		v = aV
		w = eK
		x = aW
		y = bB
		z = 19
		goto b
	}
	goto cD
cE:
	sv = *(*int32)(unsafe.Add(a, uint32(aA)))
	eL = aV + sv
	*(*int32)(unsafe.Add(a, uint32(aA))) = eL
	iF = c + 116
	eM = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = eM
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = eM
	iG = *(*int32)(unsafe.Add(a, uint32(c+48)))
	eN = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 16781368
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = eL - eN
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = iG - eN
	c7 = g + 96
	bC = iF
	aX = eM
	c8 = eN
	c9 = iG
	da = eL
	goto cF
cG:
	aY = 0
	sx = m.G1
	if sx == 2 {
		goto f1
	}
	X = c
	bD = c7
	eO = 16807276
	db = g
	eP = aY
	iH = aY
	iI = aY
	iJ = aY
	eQ = aY
f2:
	sL = m.G1
	if sL == 2 {
		goto f3
	}
	eR = aY
f4:
	sS = m.G1
	if sS == 0 {
		goto f5
	}
	dc = bD
	dd = iH
	eS = iI
	eT = iJ
f6:
	sZ = m.G1
	iN = 0
	if base.B2i32(sZ == iN)|base.B2i32(eR == iN) != 0 {
		goto f7
	}
	iO = dc
f8:
	s2 = m.G1
	if s2 == 0 {
		goto f9
	}
	de = X
	eU = iO
	eV = eP
	eW = eQ
ga:
	s7 = m.G1
	if base.B2i32(s7 == 0)|base.B2i32(eR == 1) != 0 {
		goto gb
	}
	iS = de
gc:
	ta = m.G1
	if ta == 0 {
		goto gd
	}
T:
	tk = m.G1
	if tk == 1 {
		r = c
		s = c7
		t = bC
		u = aX
		v = c8
		w = c9
		x = da
		y = bB
		z = 20
		goto b
	}
	goto cH
f1:
	sy = m.G2
	sz = m.G2
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	*(*int32)(unsafe.Add(a, uint32(sy))) = sA - 36
	sB = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(sB)))
	sC = *(*int32)(unsafe.Add(a, uint32(ag)))
	sD = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	sE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	sF = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	sG = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	sH = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	sI = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	sJ = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	sK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	X = sC
	bD = sK
	eO = sD
	db = sE
	eP = sF
	iH = sG
	iI = sH
	iJ = sI
	eQ = sJ
	goto f2
U:
	tb = m.G2
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = iX
	td = m.G2
	te = m.G2
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	*(*int32)(unsafe.Add(a, uint32(td))) = tf + 4
	tg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = iT
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = iU
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = iV
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = eS
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = eT
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = iW
	th = m.G2
	ti = m.G2
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	*(*int32)(unsafe.Add(a, uint32(th))) = tj + 36
	goto T
f3:
	sM = m.G2
	sN = m.G2
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	*(*int32)(unsafe.Add(a, uint32(sM))) = sO - 4
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	eR = sR
	goto f4
f5:
	sT = m.G0
	iK = sT - 16
	m.G0 = iK
	if bD != 0 {
		goto ge
	}
	sV = *(*int32)(unsafe.Add(a, uint32(X+40)))
	sW = *(*int32)(unsafe.Add(a, uint32(X+36)))
	iL = sV - sW
	iM = X + 116
gf:
	sX = *(*int32)(unsafe.Add(a, uint32(iM)))
	sY = *(*int32)(unsafe.Add(a, uint32(X+148)))
	dc = sY
	dd = iK
	eS = iL
	eT = sX
	goto f6
ge:
	sU = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	iL = sU
	iM = bD + 8
	goto gf
f7:
	m.StepsLeft = b - 1
	s0 = Fn3124(m, dc)
	a = m.M
	b = m.StepsLeft
	s1 = m.G1
	if s1 == 1 {
		iT = X
		iU = dc
		iV = eP
		iW = eQ
		iX = 0
		goto U
	}
	iO = s0
	goto f8
f9:
	iP = X + 208
	s3 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = s3 | 512
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = db
	iQ = X + 212
	s4 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	s5 = *(*int32)(unsafe.Add(a, uint32(X+124)))
	s6 = *(*int32)(unsafe.Add(a, uint32(X+128)))
	de = s6
	eU = iQ
	eV = s4
	eW = s5
	goto ga
gb:
	m.StepsLeft = b - 1
	s8 = Fn2310(m, eV, eW, eT, eS, de, eO, db)
	a = m.M
	b = m.StepsLeft
	iR = 1
	s9 = m.G1
	if s9 == iR {
		iT = de
		iU = eU
		iV = eV
		iW = eW
		iX = iR
		goto U
	}
	iS = s8
	goto gc
gd:
	*(*int32)(unsafe.Add(a, uint32(eU))) = iS
	m.G0 = dd + 16
	goto T
cI:
	tm = *(*int32)(unsafe.Add(a, uint32(bC)))
	df = base.B2i32(aX != tm)
	goto cJ
cK:
	if df != 0 {
		iY = df
		iZ = bC
		eX = c8
		goto cO
	}
	to = *(*int32)(unsafe.Add(a, uint32(c+212)))
	tp = *(*int32)(unsafe.Add(a, uint32(c+28)))
	dg = tp
	dh = g + 96
	di = to
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn4284(m, c, di, dh, aX, dg)
	a = m.M
	b = m.StepsLeft
	tr = m.G1
	if tr == 1 {
		r = c
		s = dg
		t = dh
		u = aX
		v = di
		w = c9
		x = da
		y = bB
		z = 21
		goto b
	}
	goto cN
cP:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 8236)
	a = m.M
	b = m.StepsLeft
	tt = m.G1
	if tt == 1 {
		r = c
		s = iY
		t = iZ
		u = aX
		v = eX
		w = c9
		x = da
		y = bB
		z = 22
		goto b
	}
	goto cQ
cR:
	i0 = eX
	goto cS
cT:
	m.G0 = g + 112
	m.StepsLeft = b
	return B
}
func Fn4339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, jh, ji, jj, jk, jl, t, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, c, al, U, A, fC, fD, fE, fF, fG, fH, fI, jx, jy, jz int32
	var jA, jB, jC, jD, g, jE, jF, bH, dr, aP, jG, bI, ds, fJ, bJ, dt int32
	var jH, fK, fL, fM, fN, du, dv, fO, jI, fP, fQ, fR, aQ, bK, d, B int32
	var V, f, bL, jJ, bM, fS, jK, aR, fT, fU, fV, fW, bN, W, dw, bO int32
	var jL, jM, dx, jN, fX, bP, X, am, an, ao, jO, fY, fZ, f0, aS, aT int32
	var aU, aV, jP, f1, jQ, f2, dy, jR, jS, f3, jT, jU, f4, jV, f5, f6 int32
	var f7, f8, f9, dz, dA, dB, jW, ga, jX, jY, gb, gc, dC, dD, dE, dF int32
	var ap, jZ, j0, j1, j2, dG, gd, dH, ge, dI, bQ, aW, Y, bR, aX, aq int32
	var aY, j3, ar, j4, j5, j6, j7, j8, F, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, u, aZ, dJ, bS, dK, gf, gg, gh, dL, ki, kj, kk, kl, km int32
	var kn, ko, dM, kp, kq, gi, kr, ks, kt, gj, gk, ku, kv, bT, bU, dN int32
	var dO, kw, gl, kx, ky, gm, kz, gn, kA, gp, kB, kC, kD, bV, dP, dQ int32
	var dR, kE, kF, gq, kG, gr, kH, gs, gt, gu, gv, gw, kI, kJ, kK, kL int32
	var kM, kN, G, kO, kP, kQ, kR, kS, kT, bW, kU, kV, kW, bX, bY, bZ int32
	var kX, kY, dS, dT, dU, kZ, k0, k1, dV, b0, gx, Z, dW, dX, a0, b1 int32
	var k2, k3, k4, dY, k5, gy, b2, aa, as, at, au, k6, gz, gA, gB, a1 int32
	var a2, a3, a4, k7, gC, k8, gD, k9, la, gE, lb, lc, gF, ld, gG, gH int32
	var gI, gJ, gK, dZ, d0, d1, le, lf, lg, gL, gM, d2, d3, d4, d5, av int32
	var lh, li, lj, lk, d6, gN, d7, gO, d8, b3, a5, ab, b4, a6, aw, a7 int32
	var ll, ax, lm, ln, lo, lp, lq, H, lr, ls, lt, lu, lv, lw, lx, ly int32
	var lz, v, a8, d9, b5, ea, gP, gQ, gR, eb, lA, lB, lC, lD, lE, lF int32
	var lG, ec, lH, lI, gS, lJ, lK, lL, gT, gU, lM, lN, b6, b7, ed, ee int32
	var lO, gV, lP, lQ, gW, lR, gX, lS, gY, lT, lU, lV, b8, ef, eg, eh int32
	var lW, lX, gZ, lY, g0, lZ, g1, g2, g3, g4, g5, l4, l5, l6, l7, l8 int32
	var l9, I, ma, mb, mc, md, me, mf, b9, mg, mh, mi, ca, cb, cc, mj int32
	var mk, ei, ej, ek, ml, mm, mn, cd, ce, cf, cg, ay, C, D, E, mo int32
	var az, mp, g6, mq, a9, ch, mr, g7, ci, g8, ms, cj, ck, cl, mt, el int32
	var mu, mv, mw, mx, my, ba, mz, mA, mB, mC, em, aA, aB, g9, mD, mE int32
	var mF, mG, mH, mI, mJ, bb, mK, mL, ha, ac, hb, mM, hc, hd, mN, mO int32
	var cm, mP, he, mQ, mR, bc, mS, mT, mU, bd, cn, mV, mW, hf, mX, be int32
	var mY, en, eo, ep, mZ, m0, m1, hg, hh, hi, m2, m3, m4, co, cp, cq int32
	var cr, m5, m6, m7, m8, m9, na, bf, nb, nc, nd, hj, ne, cs, nf, hk int32
	var ng, nh, aC, eq, bg, er, ni, ct, nj, nk, hl, cu, S, aD, nl, nm int32
	var hm, es, hn, ho, hp, et, nn, cv, eu, aE, cw, bh, cx, no, ad, np int32
	var nq, nr, ns, nt, J, nu, nv, nw, nx, ny, nz, nA, nB, nC, w, bi int32
	var ev, cy, ew, hq, hr, hs, ex, nD, nE, nF, nG, nH, nI, nJ, ey, nK int32
	var nL, ht, nM, nN, nO, hu, hv, nP, nQ, cz, cA, ez, eA, nR, hw, nS int32
	var nT, hx, nU, hy, nV, hz, nW, nX, nY, cB, eB, eC, eD, nZ, n0, hA int32
	var n1, hB, n2, hC, hD, hE, hF, hG, n3, n4, n5, n6, n7, n8, K, n9 int32
	var oa, ob, oc, od, oe, of, og, cC, cD, cE, oh, oi, oj, bj, ae, eE int32
	var cF, L, af, T, ok, bk, ol, om, on, aF, oo, op, bl, cG, oq, hH int32
	var cH, hI, or, bm, cI, cJ, os, eF, ot, ou, ov, ow, ox, bn, oy, oz int32
	var oA, oB, eG, aG, aH, hJ, oC, oD, oE, oF, oG, oH, oI, bo, oJ, oK int32
	var hK, ag, hL, oL, hM, hN, oM, oN, cK, oO, hO, oP, oQ, bp, oR, oS int32
	var oT, bq, cL, oU, oV, hP, oW, br, oX, eH, eI, eJ, oY, oZ, o0, hQ int32
	var hR, hS, o1, o2, o3, cM, cN, cO, cP, o4, o5, o6, o7, o8, o9, bs int32
	var pa, pb, pc, hT, pd, cQ, pe, hU, pf, hV, eK, hW, hX, hY, eL, cR int32
	var hZ, pg, eM, eN, eO, eP, ph, h0, h1, eQ, pi, h2, pj, cS, eR, cT int32
	var eS, cU, cV, pk, eT, pl, pm, pn, po, pp, bt, pq, pr, ps, pt, eU int32
	var aI, aJ, h3, pu, pv, pw, px, py, pz, pA, bu, pB, pC, h4, ah, h5 int32
	var pD, h6, h7, pE, pF, cW, pG, h8, pH, pI, bv, pJ, pK, pL, bw, cX int32
	var pM, pN, h9, pO, bx, pP, eV, eW, eX, pQ, pR, pS, ia, ib, ic, pT int32
	var pU, pV, cY, cZ, c0, c1, pW, pX, pY, pZ, p0, p1, by, p2, p3, p4 int32
	var id, p5, eY, p6, c2, ie, eZ, ig, e0, ih, c3, e1, e2, p7, ii, p8 int32
	var e3, ij, ik, il, im, in, io, ip, iq, p9, ir, qa, is, it, iu, iv int32
	var e4, c4, c5, bz, e5, c6, c7, qb, qc, c8, c9, qd, qe, qf, iw, qg int32
	var da, e6, e7, ai, db, dc, dd, e8, e9, qh, fa, qi, e, fb, de, N int32
	var aj, fc, fd, fe, ff, O, qj, qk, fg, ql, ix, df, ak, aK, aL, aM int32
	var qm, qn, iy, iz, iA, bA, bB, bC, iB, iC, qo, iD, qp, qq, iE, qr int32
	var qs, iF, qt, iG, iH, iI, iJ, iK, fh, fi, fj, qu, qv, qw, iL, iM int32
	var fk, bD, fl, fm, qx, qy, qz, qA, fn, iN, fo, iO, fp, dg, aN, dh int32
	var bE, di, bF, qB, aO, qC, qD, qE, qF, qG, P, qH, qI, qJ, qK, qL int32
	var qM, qN, qO, qP, x, bG, fq, dj, fr, iP, iQ, iR, fs, qQ, qR, qS int32
	var qT, qU, qV, qW, ft, qX, qY, iS, qZ, q0, q1, iT, iU, q2, q3, dk int32
	var dl, fu, fv, q4, iV, q5, q6, iW, q7, iX, q8, iY, q9, ra, rb, dm int32
	var fw, fx, fy, rc, rd, iZ, re, i0, rf, i1, i2, i3, i4, i5, rg, rh int32
	var ri, rj, rk, rl, Q, rm, rn, ro, rp, rq, rr, dn, rs, rt, ru, do int32
	var dp, dq, rv, rw, i6, i7, i8, rx, ry, rz, i9, rA, ja, y, rB, h int32
	var i, j, k, l, n, o, p, q, r, s, rC, rD, rE, rF, rG, rH int32
	var z, rI, rJ, rK int32
	var rL, jb, jc, fz, rM, jd, je, fA, rN, jf, jg, fB int64
	R = 0
	jh = m.G1
	if jh == 2 {
		goto w
	}
	c = l0
	al = l1
	U = l2
	A = l3
	fC = R
	fD = R
	fE = R
	fF = R
	fG = R
	fH = R
	fI = R
x:
	jx = m.G1
	if jx == 2 {
		goto y
	}
	g = R
z:
	jE = m.G1
	if jE == 0 {
		goto A
	}
	aQ = fC
	bK = fD
	d = fE
	B = fF
	V = fG
	f = fH
	bL = fI
B:
	jJ = m.G1
	if jJ == 0 {
		goto C
	}
	bN = A
	W = aQ
	dw = bK
	bO = bL
D:
	jL = m.G1
	if jL == 0 {
		goto E
	}
	bP = al
	X = bN
	am = dw
	an = B
	ao = V
F:
	jO = m.G1
	if jO == 0 {
		goto G
	}
	aS = bP
	aT = U
	aU = W
	aV = bO
H:
	jP = m.G1
	if aV != 0 {
		goto I
	}
	f1 = 1
J:
	if f1 != 0 {
		goto K
	}
	dz = aS
	dA = aU
	dB = an
L:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
N:
	jY = m.G1
	if jY == 0 {
		goto O
	}
	gc = dz
P:
	dC = gc
	dD = aT
	dE = dA
	dF = dB
	ap = aV
Q:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(g == 2) != 0 {
		goto R
	}
S:
	j1 = m.G1
	if j1 == 0 {
		goto T
	}
	bQ = dC
	aW = dD
	Y = X
	bR = dE
	aX = am
	aq = dF
	aY = ao
U:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(g == 3) != 0 {
		goto V
	}
W:
	kS = m.G1
	if kS == 0 {
		goto X
	}
	bW = bQ
Y:
	kU = m.G1
	if kU == 0 {
		goto Z
	}
	bX = bW
	bY = aW
	bZ = bR
aa:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	dS = bX
	dT = bY
	dU = bZ
ad:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(g == 5) != 0 {
		goto ae
	}
af:
	k1 = m.G1
	if k1 == 0 {
		y = f
		goto b
	}
	dV = dS
	b0 = dT
	gx = Y
	Z = dU
	dW = aX
	dX = aq
	a0 = aY
	b1 = ap
ag:
	k2 = m.G1
	if k2 == 0 {
		goto ah
	}
	b2 = dV
	aa = gx
	as = dW
	at = dX
	au = a0
ai:
	k6 = m.G1
	if k6 == 0 {
		goto aj
	}
	a1 = b2
	a2 = b0
	a3 = Z
	a4 = b1
ak:
	k7 = m.G1
	if a4 != 0 {
		goto al
	}
	gC = 1
am:
	if gC != 0 {
		goto an
	}
	dZ = a1
	d0 = a3
	d1 = at
ao:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	lg = m.G1
	if lg == 0 {
		goto ar
	}
	gM = dZ
as:
	d2 = gM
	d3 = a2
	d4 = d0
	d5 = d1
	av = a4
at:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	lj = m.G1
	if lj == 0 {
		goto aw
	}
	b3 = d2
	a5 = d3
	ab = aa
	b4 = d4
	a6 = as
	aw = d5
	a7 = au
ax:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(g == 9) != 0 {
		goto ay
	}
az:
	me = m.G1
	if me == 0 {
		goto aA
	}
	b9 = b3
aB:
	mg = m.G1
	if mg == 0 {
		goto aC
	}
	ca = b9
	cb = a5
	cc = b4
aD:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(g == 10) != 0 {
		goto aE
	}
aF:
	ei = ca
	ej = cb
	ek = cc
aG:
	ml = m.G1
	if base.B2i32(ml == 0)|base.B2i32(g == 11) != 0 {
		goto aH
	}
aI:
	mn = m.G1
	if mn == 0 {
		y = f
		goto b
	}
	cd = ei
	ce = ej
	cf = ab
	cg = ek
	ay = a6
	C = aw
	D = a7
	E = av
f:
	mo = m.G1
	if mo != 0 {
		goto aJ
	}
	az = base.B2i32(ce == 0)
aK:
	mp = m.G1
	if mp == 0 {
		goto aL
	}
	cj = cd
	ck = cf
	cl = cg
aM:
	mt = m.G1
	if base.B2i32(mt == 0)|base.B2i32(g == 12) != 0 {
		goto aN
	}
	cs = ay
aO:
	nf = m.G1
	if nf == 0 {
		goto aP
	}
	aC = cj
	eq = ck
	bg = cl
	er = cs
aQ:
	ni = m.G1
	if ni != 0 {
		goto aR
	}
	ct = base.B2i32(D < 128)
aS:
	nj = m.G1
	if nj == 0 {
		goto aT
	}
	cu = ct
	S = eq
	aD = er
aU:
	nl = m.G1
	if nl == 0 {
		goto aV
	}
	cv = aC
	eu = cu
	aE = bg
	cw = aD
	bh = C
	cx = D
aW:
	no = m.G1
	if base.B2i32(no == 0)|base.B2i32(g == 13) != 0 {
		goto aX
	}
aY:
	od = m.G1
	if od == 0 {
		goto aZ
	}
	cC = cv
	cD = eu
	cE = S
a0:
	oh = m.G1
	if base.B2i32(oh == 0)|base.B2i32(g == 14) != 0 {
		goto a1
	}
a2:
	oj = m.G1
	if oj == 0 {
		y = f
		goto b
	}
	bj = cC
	ae = cD
	eE = cE
	cF = aE
	L = cw
	af = bh
	T = cx
g:
	ok = m.G1
	if ok == 0 {
		goto a3
	}
	bk = eE
a4:
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(g == 15) != 0 {
		goto a5
	}
	aF = f
a6:
	oo = m.G1
	if oo == 0 {
		goto a7
	}
	bm = bj
	cI = bk
	cJ = cF
a8:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(g == 16) != 0 {
		goto a9
	}
	cQ = cI
ba:
	pe = m.G1
	if pe == 0 {
		goto bb
	}
	hV = bm
	eK = ae
	hW = cQ
	hX = cJ
	hY = L
	eL = af
	cR = T
	hZ = aF
bc:
	pg = m.G1
	if pg == 0 {
		goto bd
	}
	cS = c
	eR = hV
	cT = hW
	eS = hX
	cU = hY
	cV = hZ
be:
	pk = m.G1
	if base.B2i32(pk == 0)|base.B2i32(g == 17) != 0 {
		goto bf
	}
	eY = cS
bg:
	p6 = m.G1
	if p6 == 0 {
		goto bh
	}
	c2 = eY
	ie = eR
	eZ = eK
	ig = cT
	e0 = eS
	ih = cU
	c3 = eL
	e1 = cR
	e2 = cV
bi:
	p7 = m.G1
	if p7 == 0 {
		goto bj
	}
	e3 = c2
	ij = ie
	ik = eZ
	il = ig
	im = e0
	in = ih
	io = c3
	ip = e1
	iq = e2
bk:
	p9 = m.G1
	if p9 == 0 {
		goto bl
	}
	is = e3
	it = il
bm:
	iu = is
	iv = ij
	e4 = ik
	c4 = it
	c5 = im
	bz = in
	e5 = io
	c6 = ip
	c7 = iq
bn:
	qb = m.G1
	if qb == 0 {
		goto bo
	}
	c8 = iu
	c9 = iv
bp:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(g == 18) != 0 {
		goto bq
	}
	iw = c8
br:
	qg = m.G1
	if qg == 0 {
		goto bs
	}
	da = iw
	e6 = c9
	e7 = e4
	ai = c4
	db = c5
	dc = bz
	dd = e5
	e8 = c6
	e9 = c7
h:
	qh = m.G1
	if qh == 0 {
		goto bt
	}
	e = da
	fb = e6
	de = e7
	N = ai
	aj = db
	fc = dc
	fd = dd
	fe = e8
	ff = e9
	O = E
i:
	qj = m.G1
	if qj == 0 {
		goto bu
	}
	df = fb
	ak = fc
	aK = fd
	aL = fe
	aM = ff
bv:
	qm = m.G1
	qn = m.G1
	if qn != 0 {
		goto bw
	}
	if df != 0 {
		fk = df
		bD = de
		fl = aj
		fm = aK
		goto bx
	}
	iy = e + 48
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = aj - iz
	bA = iz
	bB = iy
	bC = iA
	iB = base.B2i32(iA <= 0)
by:
	if iB != 0 {
		goto bz
	}
	iC = 1
bA:
	if iC != 0 {
		goto bB
	}
	fh = bA
	fi = bC
	fj = aK
bC:
	qu = m.G1
	if base.B2i32(qu == 0)|base.B2i32(g == 20) != 0 {
		goto bD
	}
bE:
	qw = m.G1
	if qw == 0 {
		goto bF
	}
	iM = fh
bG:
	fk = iM
	bD = bB
	fl = fi
	fm = fj
bx:
	qx = m.G1
	if base.B2i32(qx == 0)|base.B2i32(g == 21) != 0 {
		goto bH
	}
bI:
	qz = m.G1
	if qz == 0 {
		goto bJ
	}
	dg = fk
	aN = fl
	dh = ak
	bE = fm
	di = aL
	bF = aM
bK:
	qB = m.G1
	if base.B2i32(qB == 0)|base.B2i32(g == 22) != 0 {
		goto bL
	}
bM:
	rq = m.G1
	if rq == 0 {
		goto bN
	}
	dn = dg
bO:
	rs = m.G1
	if rs == 0 {
		goto bP
	}
	do = dn
	dp = bD
	dq = bE
bQ:
	rv = m.G1
	if base.B2i32(rv == 0)|base.B2i32(g == 23) != 0 {
		goto bR
	}
bS:
	i6 = do
	i7 = dp
	i8 = dq
bT:
	rx = m.G1
	if base.B2i32(rx == 0)|base.B2i32(g == 24) != 0 {
		goto bU
	}
bV:
	rz = m.G1
	if rz == 0 {
		goto bW
	}
	ja = bF
bX:
	y = ja
b:
	rB = m.G1
	if rB == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 44
	jl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(t)))
	jn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(t)+24))
	js = *(*int32)(unsafe.Add(a, uint32(t)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(t)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(t)+40))
	jw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = jm
	al = jw
	U = jn
	A = jo
	fC = jp
	fD = jq
	fE = jr
	fF = js
	fG = jt
	fH = ju
	fI = jv
	goto x
a:
	rC = m.G2
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = s
	rE = m.G2
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rE))) = rG + 4
	rH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = r
	rI = m.G2
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	*(*int32)(unsafe.Add(a, uint32(rI))) = rK + 44
	m.StepsLeft = b
	return 0
y:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	g = jD
	goto z
A:
	jF = m.G0
	bH = jF - 80
	m.G0 = bH
	dr = c + 40
	aP = *(*int32)(unsafe.Add(a, uint32(dr)))
	if A != 0 {
		goto bZ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bI = jG - aP
b0:
	ds = 0
	if bI == ds {
		goto b1
	}
	fJ = bI
	bJ = aP
	dt = ds
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[47]))))
	if 15 < uint32(fK) {
		du = bJ
		dv = dt
		goto j
	}
	fL = 1
	fM = dt<<4 | fK
	fN = fJ - fL
	if fN != 0 {
		fJ = fN
		bJ = bJ + fL
		dt = fM
		goto b2
	}
	du = aP + bI
	dv = fM
j:
	*(*int32)(unsafe.Add(a, uint32(bH+60))) = du - aP
	fO = *(*int32)(unsafe.Add(a, uint32(bH)+60))
	jI = *(*int32)(unsafe.Add(a, uint32(dr)))
	fP = fO + jI
	*(*int32)(unsafe.Add(a, uint32(dr))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	fR = 0
	aQ = fP
	bK = fQ
	d = bH
	B = fO
	V = dv
	f = base.B2i32(A == fR)
	bL = base.B2i32(fQ == fR)
	goto B
bZ:
	bI = 4
	goto b0
b1:
	du = aP
	dv = ds
	goto j
C:
	if bL != 0 {
		aR = bL
		goto k
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if bM != 0 {
		aR = bM
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	jK = base.B2i32(fS == 7)
	if fS == 7 {
		cd = al
		ce = U
		cf = A
		cg = aQ
		ay = jK
		C = B
		D = V
		E = bM
		goto f
	}
	aR = bM
k:
	if A == 0 {
		goto b3
	}
	fU = base.B2i32(uint32(B) <= 3)
	if uint32(B) <= 3 {
		e = c
		fb = al
		de = U
		N = A
		aj = A
		fc = fU
		fd = B
		fe = V
		ff = f
		O = aR
		goto i
	}
	fV = A
	fW = fU
b4:
	bN = base.B2i32(V < 1114112)
	W = fV
	dw = fW
	bO = aR
	goto D
b3:
	fT = base.B2i32(4294967290 <= uint32(B-7))
	if 4294967290 <= uint32(B-7) {
		fV = aQ
		fW = fT
		goto b4
	}
	e = c
	fb = al
	de = U
	N = A
	aj = aQ
	fc = fT
	fd = B
	fe = V
	ff = f
	O = aR
	goto i
E:
	if bN != 0 {
		dV = al
		b0 = U
		gx = bN
		Z = W
		dW = dw
		dX = B
		a0 = V
		b1 = bO
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, _consts[48]))
	dx = c + 40
	jN = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = W
	fX = *(*int32)(unsafe.Add(a, uint32(c+152)))
	bP = base.B2i32(fX == 0)
	X = dx
	am = jN - W
	an = jM
	ao = fX
	goto F
G:
	if bP != 0 {
		dC = bP
		dD = U
		dE = W
		dF = an
		ap = bO
		goto Q
	}
	fY = c + 48
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = W - fZ
	aS = fZ
	aT = fY
	aU = f0
	aV = base.B2i32(f0 <= 0)
	goto H
I:
	f1 = jP
	goto J
K:
	jQ = m.G1
	f2 = 0
	if base.B2i32(jQ == f2)|base.B2i32(g == f2) != 0 {
		goto b5
	}
	f3 = aS
b6:
	jT = m.G1
	if jT == 0 {
		goto b7
	}
	f7 = f3
	f8 = aU
	f9 = an
b8:
	dz = f7
	dA = f8
	dB = f9
	goto L
b5:
	dy = 0
	m.StepsLeft = b - 1
	jR = Fn4322(m, c, ao, aS, aU, an, dy, dy)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		h = c
		i = aS
		j = aT
		k = X
		l = aU
		n = am
		o = an
		p = ao
		q = f
		r = aV
		s = dy
		goto a
	}
	f3 = jR
	goto b6
b7:
	jU = *(*int32)(unsafe.Add(a, uint32(c+116)))
	*(*int32)(unsafe.Add(a, uint32(c+164))) = jU
	f4 = c + 168
	jV = *(*int32)(unsafe.Add(a, uint32(c+40)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	f6 = jV - f5
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6
	f7 = f4
	f8 = f6
	f9 = f5
	goto b8
M:
	m.StepsLeft = b - 1
	Fn4163(m, c, 321, 8639)
	a = m.M
	b = m.StepsLeft
	ga = 1
	jX = m.G1
	if jX == ga {
		h = c
		i = dz
		j = aT
		k = X
		l = dA
		n = am
		o = dB
		p = ao
		q = f
		r = aV
		s = ga
		goto a
	}
	goto N
O:
	gb = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = gb
	gc = gb
	goto P
R:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 8642)
	a = m.M
	b = m.StepsLeft
	j0 = m.G1
	if j0 == 1 {
		h = c
		i = dC
		j = dD
		k = X
		l = dE
		n = am
		o = dF
		p = ao
		q = f
		r = ap
		s = 2
		goto a
	}
	goto S
T:
	j2 = *(*int32)(unsafe.Add(a, uint32(X)))
	dG = am + j2
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	gd = c + 116
	dH = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dH
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dH
	ge = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dI = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16922977
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dG - dI
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ge - dI
	bQ = d - -64
	aW = d + 16
	Y = dH
	bR = dI
	aX = dG
	aq = gd
	aY = ge
	goto U
V:
	ar = 0
	j4 = m.G1
	if j4 == 2 {
		goto b9
	}
	u = c
	aZ = bQ
	dJ = 16807276
	bS = aW
	dK = ar
	gf = ar
	gg = ar
	gh = ar
	dL = ar
ca:
	ki = m.G1
	if ki == 2 {
		goto cb
	}
	dM = ar
cc:
	kp = m.G1
	if kp == 0 {
		goto cd
	}
	bT = aZ
	bU = gf
	dN = gg
	dO = gh
ce:
	kw = m.G1
	gl = 0
	if base.B2i32(kw == gl)|base.B2i32(dM == gl) != 0 {
		goto cf
	}
	gm = bT
cg:
	kz = m.G1
	if kz == 0 {
		goto ch
	}
	bV = u
	dP = gm
	dQ = dK
	dR = dL
ci:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(dM == 1) != 0 {
		goto cj
	}
	gr = bV
ck:
	kH = m.G1
	if kH == 0 {
		goto cl
	}
l:
	kR = m.G1
	if kR == 1 {
		h = c
		i = bQ
		j = aW
		k = Y
		l = bR
		n = aX
		o = aq
		p = aY
		q = f
		r = ap
		s = 3
		goto a
	}
	goto W
b9:
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 - 36
	j8 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(j8)))
	j9 = *(*int32)(unsafe.Add(a, uint32(F)))
	ka = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(F)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ke = *(*int32)(unsafe.Add(a, uint32(F)+24))
	kf = *(*int32)(unsafe.Add(a, uint32(F)+28))
	kg = *(*int32)(unsafe.Add(a, uint32(F)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u = j9
	aZ = kh
	dJ = ka
	bS = kb
	dK = kc
	gf = kd
	gg = ke
	gh = kf
	dL = kg
	goto ca
m:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = gw
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = gs
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = dN
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = dO
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = gv
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 36
	goto l
cb:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 4
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	dM = ko
	goto cc
cd:
	kq = m.G0
	gi = kq - 16
	m.G0 = gi
	if aZ != 0 {
		goto cm
	}
	ks = *(*int32)(unsafe.Add(a, uint32(u+40)))
	kt = *(*int32)(unsafe.Add(a, uint32(u+36)))
	gj = ks - kt
	gk = u + 116
cn:
	ku = *(*int32)(unsafe.Add(a, uint32(gk)))
	kv = *(*int32)(unsafe.Add(a, uint32(u+148)))
	bT = kv
	bU = gi
	dN = gj
	dO = ku
	goto ce
cm:
	kr = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	gj = kr
	gk = aZ + 8
	goto cn
cf:
	m.StepsLeft = b - 1
	kx = Fn3124(m, bT)
	a = m.M
	b = m.StepsLeft
	ky = m.G1
	if ky == 1 {
		gs = u
		gt = bT
		gu = dK
		gv = dL
		gw = 0
		goto m
	}
	gm = kx
	goto cg
ch:
	gn = u + 208
	kA = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = kA | 512
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = bS
	gp = u + 212
	kB = *(*int32)(unsafe.Add(a, uint32(gp)))
	kC = *(*int32)(unsafe.Add(a, uint32(u+124)))
	kD = *(*int32)(unsafe.Add(a, uint32(u+128)))
	bV = kD
	dP = gp
	dQ = kB
	dR = kC
	goto ci
cj:
	m.StepsLeft = b - 1
	kF = Fn2310(m, dQ, dR, dO, dN, bV, dJ, bS)
	a = m.M
	b = m.StepsLeft
	gq = 1
	kG = m.G1
	if kG == gq {
		gs = bV
		gt = dP
		gu = dQ
		gv = dR
		gw = gq
		goto m
	}
	gr = kF
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(dP))) = gr
	m.G0 = bU + 16
	goto l
X:
	kT = *(*int32)(unsafe.Add(a, uint32(aq)))
	bW = base.B2i32(Y != kT)
	goto Y
Z:
	if bW != 0 {
		dS = bW
		dT = aW
		dU = bR
		goto ad
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	kW = *(*int32)(unsafe.Add(a, uint32(c+212)))
	bX = kW
	bY = d - -64
	bZ = kV
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4284(m, c, bX, bY, Y, bZ)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		h = c
		i = bX
		j = bY
		k = Y
		l = bZ
		n = aX
		o = aq
		p = aY
		q = f
		r = ap
		s = 4
		goto a
	}
	goto ac
ae:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 7969)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		h = c
		i = dS
		j = dT
		k = Y
		l = dU
		n = aX
		o = aq
		p = aY
		q = f
		r = ap
		s = 5
		goto a
	}
	goto af
ah:
	k3 = base.B2i32(a0&-2048 != 55296)
	if a0&-2048 != 55296 {
		cd = dV
		ce = b0
		cf = k3
		cg = Z
		ay = dW
		C = dX
		D = a0
		E = b1
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[48]))
	dY = c + 40
	k5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = Z
	gy = *(*int32)(unsafe.Add(a, uint32(c+152)))
	b2 = base.B2i32(gy == 0)
	aa = dY
	as = k5 - Z
	at = k4
	au = gy
	goto ai
aj:
	if b2 != 0 {
		d2 = b2
		d3 = b0
		d4 = Z
		d5 = at
		av = b1
		goto at
	}
	gz = c + 48
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = Z - gA
	a1 = gA
	a2 = gz
	a3 = gB
	a4 = base.B2i32(gB <= 0)
	goto ak
al:
	gC = k7
	goto am
an:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(g == 6) != 0 {
		goto co
	}
	gE = a1
cp:
	lb = m.G1
	if lb == 0 {
		goto cq
	}
	gI = gE
	gJ = a3
	gK = at
cr:
	dZ = gI
	d0 = gJ
	d1 = gK
	goto ao
co:
	gD = 0
	m.StepsLeft = b - 1
	k9 = Fn4322(m, c, au, a1, a3, at, gD, gD)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
		h = c
		i = a1
		j = a2
		k = aa
		l = a3
		n = as
		o = at
		p = au
		q = f
		r = a4
		s = 6
		goto a
	}
	gE = k9
	goto cp
cq:
	lc = *(*int32)(unsafe.Add(a, uint32(c+116)))
	*(*int32)(unsafe.Add(a, uint32(c+164))) = lc
	gF = c + 168
	ld = *(*int32)(unsafe.Add(a, uint32(c+40)))
	gG = *(*int32)(unsafe.Add(a, uint32(c+36)))
	gH = ld - gG
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH
	gI = gF
	gJ = gH
	gK = gG
	goto cr
ap:
	m.StepsLeft = b - 1
	Fn4163(m, c, 321, 8639)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		h = c
		i = dZ
		j = a2
		k = aa
		l = d0
		n = as
		o = d1
		p = au
		q = f
		r = a4
		s = 7
		goto a
	}
	goto aq
ar:
	gL = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = gL
	gM = gL
	goto as
au:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 8642)
	a = m.M
	b = m.StepsLeft
	li = m.G1
	if li == 1 {
		h = c
		i = d2
		j = d3
		k = aa
		l = d4
		n = as
		o = d5
		p = au
		q = f
		r = av
		s = 8
		goto a
	}
	goto av
aw:
	lk = *(*int32)(unsafe.Add(a, uint32(aa)))
	d6 = as + lk
	*(*int32)(unsafe.Add(a, uint32(aa))) = d6
	gN = c + 116
	d7 = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d7
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = d7
	gO = *(*int32)(unsafe.Add(a, uint32(c+48)))
	d8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 16785940
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d6 - d8
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = gO - d8
	b3 = d - -64
	a5 = d + 32
	ab = d7
	b4 = d8
	a6 = d6
	aw = gN
	a7 = gO
	goto ax
ay:
	ax = 0
	lm = m.G1
	if lm == 2 {
		goto cs
	}
	v = c
	a8 = b3
	d9 = 16807276
	b5 = a5
	ea = ax
	gP = ax
	gQ = ax
	gR = ax
	eb = ax
ct:
	lA = m.G1
	if lA == 2 {
		goto cu
	}
	ec = ax
cv:
	lH = m.G1
	if lH == 0 {
		goto cw
	}
	b6 = a8
	b7 = gP
	ed = gQ
	ee = gR
cx:
	lO = m.G1
	gV = 0
	if base.B2i32(lO == gV)|base.B2i32(ec == gV) != 0 {
		goto cy
	}
	gW = b6
cz:
	lR = m.G1
	if lR == 0 {
		goto cA
	}
	b8 = v
	ef = gW
	eg = ea
	eh = eb
cB:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(ec == 1) != 0 {
		goto cC
	}
	g0 = b8
cD:
	lZ = m.G1
	if lZ == 0 {
		goto cE
	}
n:
	md = m.G1
	if md == 1 {
		h = c
		i = b3
		j = a5
		k = ab
		l = b4
		n = a6
		o = aw
		p = a7
		q = f
		r = av
		s = 9
		goto a
	}
	goto az
cs:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 36
	lq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(lq)))
	lr = *(*int32)(unsafe.Add(a, uint32(H)))
	ls = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(H)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(H)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ly = *(*int32)(unsafe.Add(a, uint32(H)+32))
	lz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	v = lr
	a8 = lz
	d9 = ls
	b5 = lt
	ea = lu
	gP = lv
	gQ = lw
	gR = lx
	eb = ly
	goto ct
o:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = g5
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g2
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = g3
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = ed
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = ee
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = g4
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 36
	goto n
cu:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 4
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	ec = lG
	goto cv
cw:
	lI = m.G0
	gS = lI - 16
	m.G0 = gS
	if a8 != 0 {
		goto cF
	}
	lK = *(*int32)(unsafe.Add(a, uint32(v+40)))
	lL = *(*int32)(unsafe.Add(a, uint32(v+36)))
	gT = lK - lL
	gU = v + 116
cG:
	lM = *(*int32)(unsafe.Add(a, uint32(gU)))
	lN = *(*int32)(unsafe.Add(a, uint32(v+148)))
	b6 = lN
	b7 = gS
	ed = gT
	ee = lM
	goto cx
cF:
	lJ = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	gT = lJ
	gU = a8 + 8
	goto cG
cy:
	m.StepsLeft = b - 1
	lP = Fn3124(m, b6)
	a = m.M
	b = m.StepsLeft
	lQ = m.G1
	if lQ == 1 {
		g1 = v
		g2 = b6
		g3 = ea
		g4 = eb
		g5 = 0
		goto o
	}
	gW = lP
	goto cz
cA:
	gX = v + 208
	lS = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = lS | 512
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = b5
	gY = v + 212
	lT = *(*int32)(unsafe.Add(a, uint32(gY)))
	lU = *(*int32)(unsafe.Add(a, uint32(v+124)))
	lV = *(*int32)(unsafe.Add(a, uint32(v+128)))
	b8 = lV
	ef = gY
	eg = lT
	eh = lU
	goto cB
cC:
	m.StepsLeft = b - 1
	lX = Fn2310(m, eg, eh, ee, ed, b8, d9, b5)
	a = m.M
	b = m.StepsLeft
	gZ = 1
	lY = m.G1
	if lY == gZ {
		g1 = b8
		g2 = ef
		g3 = eg
		g4 = eh
		g5 = gZ
		goto o
	}
	g0 = lX
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(ef))) = g0
	m.G0 = b7 + 16
	goto n
aA:
	mf = *(*int32)(unsafe.Add(a, uint32(aw)))
	b9 = base.B2i32(ab != mf)
	goto aB
aC:
	if b9 != 0 {
		ei = b9
		ej = a5
		ek = b4
		goto aG
	}
	mh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	mi = *(*int32)(unsafe.Add(a, uint32(c+212)))
	ca = mi
	cb = d - -64
	cc = mh
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn4284(m, c, ca, cb, ab, cc)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		h = c
		i = ca
		j = cb
		k = ab
		l = cc
		n = a6
		o = aw
		p = a7
		q = f
		r = av
		s = 10
		goto a
	}
	goto aF
aH:
	m.StepsLeft = b - 1
	Fn4164(m, c, 321, 7975)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		h = c
		i = ei
		j = ej
		k = ab
		l = ek
		n = a6
		o = aw
		p = a7
		q = f
		r = av
		s = 11
		goto a
	}
	goto aI
aJ:
	az = ce
	goto aK
aL:
	if az != 0 {
		aC = cd
		eq = cf
		bg = cg
		er = ay
		goto aQ
	}
	g6 = c + 76
	mq = *(*int32)(unsafe.Add(a, uint32(g6)))
	a9 = C + mq
	*(*int32)(unsafe.Add(a, uint32(g6))) = a9
	ch = *(*int32)(unsafe.Add(a, uint32(c+80)))
	mr = base.B2i32(a9 < ch)
	if a9 < ch {
		c2 = c
		ie = mr
		eZ = az
		ig = ch
		e0 = a9
		ih = ay
		c3 = C
		e1 = D
		e2 = f
		goto bi
	}
	g7 = ch
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = g7 << 1
	if ci < a9 {
		g7 = ci
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = ci
	g8 = c + 96
	ms = *(*int32)(unsafe.Add(a, uint32(g8)))
	cj = ms
	ck = ci
	cl = g8
	goto aM
aN:
	el = 0
	mu = m.G1
	if mu == 2 {
		goto cI
	}
	em = cj
	aA = ck
	aB = 1
	g9 = el
	jb = 0
cJ:
	mD = m.G1
	if mD == 2 {
		goto cK
	}
	bb = el
cL:
	mK = m.G1
	if mK == 0 {
		goto cM
	}
	ac = g9
	hb = el
	fz = jb
cN:
	mM = m.G1
	if mM == 0 {
		goto cO
	}
	cm = em
cP:
	mP = m.G1
	he = 0
	if base.B2i32(mP == he)|base.B2i32(bb == he) != 0 {
		goto cQ
	}
cR:
	mR = m.G1
	if mR == 0 {
		goto cS
	}
	bc = cm
cT:
	mS = m.G1
	if mS == 0 {
		goto cU
	}
	bd = aA
	cn = aB
cV:
	mV = m.G1
	if base.B2i32(mV == 0)|base.B2i32(bb == 1) != 0 {
		goto cW
	}
	be = cn
cX:
	mY = m.G1
	if mY == 0 {
		goto cY
	}
	en = bc
	eo = bd
	ep = be
cZ:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(bb == 2) != 0 {
		goto c0
	}
c1:
	m1 = m.G1
	if m1 == 0 {
		goto c2
	}
	hg = en
	hh = eo
	hi = ep
c3:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(bb == 3) != 0 {
		goto c4
	}
c5:
	m4 = m.G1
	if m4 == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ne = m.G1
	if ne == 1 {
		h = c
		i = cj
		j = az
		k = ck
		l = cl
		n = ay
		o = C
		p = D
		q = f
		r = E
		s = 12
		goto a
	}
	cs = hj
	goto aO
cI:
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx - 24
	my = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(my)))
	mz = *(*int32)(unsafe.Add(a, uint32(ba)))
	mA = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	rL = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	mC = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	em = mz
	aA = mC
	aB = mA
	g9 = mB
	jb = rL
	goto cJ
c:
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m6))) = cr
	m7 = m.G2
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = m9 + 4
	na = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = co
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = fz
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 24
	hj = 0
	goto p
cK:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 4
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	bb = mJ
	goto cL
cM:
	mL = m.G0
	ha = mL - 16
	m.G0 = ha
	jc = base.I64_extend_i32_u(aA) * base.I64_extend_i32_u(aB)
	ac = ha
	hb = base.B2i32(int64(uint64(jc)>>32) == 0)
	fz = jc
	goto cN
cO:
	if hb != 0 {
		bc = em
		goto cT
	}
	hc = *(*int32)(unsafe.Add(a, _consts[19]))
	hd = *(*int32)(unsafe.Add(a, _consts[27]))
	if hd != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA
	cm = hc
	goto cP
c7:
	mN = *(*int32)(unsafe.Add(a, uint32(hd+552)))
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN+12))))
	if mO&32 != 0 {
		en = hc
		eo = aA
		ep = aB
		goto cZ
	}
	goto c8
cQ:
	m.StepsLeft = b - 1
	Fn2655(m, cm, 16782428, ac)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		co = cm
		cp = aA
		cq = aB
		cr = 0
		goto c
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	mT = *(*int32)(unsafe.Add(a, _consts[27]))
	mU = *(*int32)(unsafe.Add(a, uint32(mT+552)))
	bd = mU
	cn = base.I32_wrap_i64(fz)
	goto cV
cW:
	m.StepsLeft = b - 1
	mW = Fn2695(m, bd, bc, cn)
	a = m.M
	b = m.StepsLeft
	hf = 1
	mX = m.G1
	if mX == hf {
		co = bc
		cp = bd
		cq = cn
		cr = hf
		goto c
	}
	be = mW
	goto cX
cY:
	if be == 0 {
		hg = bc
		hh = bd
		hi = be
		goto c3
	}
	m.G0 = ac + 16
	hj = be
	goto p
c0:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	m0 = m.G1
	if m0 == 1 {
		co = en
		cp = eo
		cq = ep
		cr = 2
		goto c
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	m3 = m.G1
	if m3 == 1 {
		co = hg
		cp = hh
		cq = hi
		cr = 3
		goto c
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cs
	hk = c + 76
	ng = *(*int32)(unsafe.Add(a, uint32(hk)))
	nh = *(*int32)(unsafe.Add(a, uint32(d)+60))
	da = c
	e6 = hk
	e7 = az
	ai = nh
	db = ng
	dc = cs
	dd = C
	e8 = D
	e9 = f
	goto h
aR:
	ct = az
	goto aS
aT:
	if ct != 0 {
		hV = aC
		eK = ct
		hW = eq
		hX = bg
		hY = er
		eL = C
		cR = D
		hZ = f
		goto bc
	}
	nk = *(*int32)(unsafe.Add(a, _consts[48]))
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	cu = base.B2i32(hl == 0)
	S = hl
	aD = nk
	goto aU
aV:
	if cu != 0 {
		bj = aC
		ae = cu
		eE = S
		cF = bg
		L = aD
		af = C
		T = D
		goto g
	}
	nm = base.B2i32(S == aD)
	if S == aD {
		bj = aC
		ae = nm
		eE = S
		cF = bg
		L = aD
		af = C
		T = D
		goto g
	}
	hm = c + 116
	es = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = es
	hn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ho = 48
	hp = *(*int32)(unsafe.Add(a, uint32(c+ho)))
	et = *(*int32)(unsafe.Add(a, uint32(c+36)))
	nn = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = nn
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = es
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = hp - et
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = hn - et
	cv = d + ho
	eu = hp
	aE = es
	cw = et
	bh = hm
	cx = hn
	goto aW
aX:
	ad = 0
	np = m.G1
	if np == 2 {
		goto c9
	}
	w = c
	bi = ad
	ev = 16860533
	cy = cv
	ew = ad
	hq = ad
	hr = ad
	hs = ad
	ex = ad
da:
	nD = m.G1
	if nD == 2 {
		goto db
	}
	ey = ad
dc:
	nK = m.G1
	if nK == 0 {
		goto dd
	}
	cz = bi
	cA = hq
	ez = hr
	eA = hs
de:
	nR = m.G1
	hw = 0
	if base.B2i32(nR == hw)|base.B2i32(ey == hw) != 0 {
		goto df
	}
	hx = cz
dg:
	nU = m.G1
	if nU == 0 {
		goto dh
	}
	cB = w
	eB = hx
	eC = ew
	eD = ex
di:
	nZ = m.G1
	if base.B2i32(nZ == 0)|base.B2i32(ey == 1) != 0 {
		goto dj
	}
	hB = cB
dk:
	n2 = m.G1
	if n2 == 0 {
		goto dl
	}
q:
	oc = m.G1
	if oc == 1 {
		h = c
		i = cv
		j = eu
		k = S
		l = aE
		n = cw
		o = bh
		p = cx
		q = f
		r = E
		s = 13
		goto a
	}
	goto aY
c9:
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns - 36
	nt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(nt)))
	nu = *(*int32)(unsafe.Add(a, uint32(J)))
	nv = *(*int32)(unsafe.Add(a, uint32(J)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(J)+12))
	nx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ny = *(*int32)(unsafe.Add(a, uint32(J)+20))
	nz = *(*int32)(unsafe.Add(a, uint32(J)+24))
	nA = *(*int32)(unsafe.Add(a, uint32(J)+28))
	nB = *(*int32)(unsafe.Add(a, uint32(J)+32))
	nC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	w = nu
	bi = nC
	ev = nv
	cy = nw
	ew = nx
	hq = ny
	hr = nz
	hs = nA
	ex = nB
	goto da
r:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = hG
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = hE
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = ez
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = eA
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = hF
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 36
	goto q
db:
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG - 4
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	ey = nJ
	goto dc
dd:
	nL = m.G0
	ht = nL - 16
	m.G0 = ht
	if bi != 0 {
		goto dm
	}
	nN = *(*int32)(unsafe.Add(a, uint32(w+40)))
	nO = *(*int32)(unsafe.Add(a, uint32(w+36)))
	hu = nN - nO
	hv = w + 116
dn:
	nP = *(*int32)(unsafe.Add(a, uint32(hv)))
	nQ = *(*int32)(unsafe.Add(a, uint32(w+148)))
	cz = nQ
	cA = ht
	ez = hu
	eA = nP
	goto de
dm:
	nM = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	hu = nM
	hv = bi + 8
	goto dn
df:
	m.StepsLeft = b - 1
	nS = Fn3124(m, cz)
	a = m.M
	b = m.StepsLeft
	nT = m.G1
	if nT == 1 {
		hC = w
		hD = cz
		hE = ew
		hF = ex
		hG = 0
		goto r
	}
	hx = nS
	goto dg
dh:
	hy = w + 208
	nV = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = nV | 512
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = cy
	hz = w + 212
	nW = *(*int32)(unsafe.Add(a, uint32(hz)))
	nX = *(*int32)(unsafe.Add(a, uint32(w+124)))
	nY = *(*int32)(unsafe.Add(a, uint32(w+128)))
	cB = nY
	eB = hz
	eC = nW
	eD = nX
	goto di
dj:
	m.StepsLeft = b - 1
	n0 = Fn2310(m, eC, eD, eA, ez, cB, ev, cy)
	a = m.M
	b = m.StepsLeft
	hA = 1
	n1 = m.G1
	if n1 == hA {
		hC = cB
		hD = eB
		hE = eC
		hF = eD
		hG = hA
		goto r
	}
	hB = n0
	goto dk
dl:
	*(*int32)(unsafe.Add(a, uint32(eB))) = hB
	m.G0 = cA + 16
	goto q
aZ:
	oe = *(*int32)(unsafe.Add(a, uint32(bh)))
	if aE != oe {
		y = f
		goto b
	}
	of = *(*int32)(unsafe.Add(a, uint32(c+28)))
	og = *(*int32)(unsafe.Add(a, uint32(c+212)))
	cC = og
	cD = d - -64
	cE = of
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4284(m, c, cC, cD, aE, cE)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		h = c
		i = cC
		j = cD
		k = cE
		l = aE
		n = cw
		o = bh
		p = cx
		q = f
		r = E
		s = 14
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(bj))) = L
	bk = c + 76
	goto a4
a5:
	m.StepsLeft = b - 1
	om = Fn1985(m, T, L)
	a = m.M
	b = m.StepsLeft
	on = m.G1
	if on == 1 {
		h = c
		i = bj
		j = ae
		k = bk
		l = cF
		n = L
		o = af
		p = T
		q = f
		r = E
		s = 15
		goto a
	}
	aF = om
	goto a6
a7:
	op = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = aF + op
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	cG = *(*int32)(unsafe.Add(a, uint32(c+80)))
	oq = base.B2i32(bl < cG)
	if bl < cG {
		e3 = c
		ij = oq
		ik = ae
		il = cG
		im = bl
		in = L
		io = af
		ip = T
		iq = aF
		goto bk
	}
	hH = cG
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = hH << 1
	if cH < bl {
		hH = cH
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c+80))) = cH
	hI = c + 96
	or = *(*int32)(unsafe.Add(a, uint32(hI)))
	bm = or
	cI = cH
	cJ = hI
	goto a8
a9:
	eF = 0
	ot = m.G1
	if ot == 2 {
		goto dp
	}
	eG = bm
	aG = cI
	aH = 1
	hJ = eF
	jd = 0
dq:
	oC = m.G1
	if oC == 2 {
		goto dr
	}
	bo = eF
ds:
	oJ = m.G1
	if oJ == 0 {
		goto dt
	}
	ag = hJ
	hL = eF
	fA = jd
du:
	oL = m.G1
	if oL == 0 {
		goto dv
	}
	cK = eG
dw:
	oO = m.G1
	hO = 0
	if base.B2i32(oO == hO)|base.B2i32(bo == hO) != 0 {
		goto dx
	}
dy:
	oQ = m.G1
	if oQ == 0 {
		goto dz
	}
	bp = cK
dA:
	oR = m.G1
	if oR == 0 {
		goto dB
	}
	bq = aG
	cL = aH
dC:
	oU = m.G1
	if base.B2i32(oU == 0)|base.B2i32(bo == 1) != 0 {
		goto dD
	}
	br = cL
dE:
	oX = m.G1
	if oX == 0 {
		goto dF
	}
	eH = bp
	eI = bq
	eJ = br
dG:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(bo == 2) != 0 {
		goto dH
	}
dI:
	o0 = m.G1
	if o0 == 0 {
		goto dJ
	}
	hQ = eH
	hR = eI
	hS = eJ
dK:
	o1 = m.G1
	if base.B2i32(o1 == 0)|base.B2i32(bo == 3) != 0 {
		goto dL
	}
dM:
	o3 = m.G1
	if o3 == 0 {
		goto dN
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	pd = m.G1
	if pd == 1 {
		h = c
		i = bm
		j = ae
		k = cI
		l = cJ
		n = L
		o = af
		p = T
		q = aF
		r = E
		s = 16
		goto a
	}
	cQ = hT
	goto ba
dp:
	ou = m.G2
	ov = m.G2
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ow - 24
	ox = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(ox)))
	oy = *(*int32)(unsafe.Add(a, uint32(bn)))
	oz = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	rM = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	oB = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	eG = oy
	aG = oB
	aH = oz
	hJ = oA
	jd = rM
	goto dq
d:
	o4 = m.G2
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = cP
	o6 = m.G2
	o7 = m.G2
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o8 + 4
	o9 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(o9)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cM
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = ag
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = fA
	pa = m.G2
	pb = m.G2
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pa))) = pc + 24
	hT = 0
	goto s
dr:
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF - 4
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bo = oI
	goto ds
dt:
	oK = m.G0
	hK = oK - 16
	m.G0 = hK
	je = base.I64_extend_i32_u(aG) * base.I64_extend_i32_u(aH)
	ag = hK
	hL = base.B2i32(int64(uint64(je)>>32) == 0)
	fA = je
	goto du
dv:
	if hL != 0 {
		bp = eG
		goto dA
	}
	hM = *(*int32)(unsafe.Add(a, _consts[19]))
	hN = *(*int32)(unsafe.Add(a, _consts[27]))
	if hN != 0 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG
	cK = hM
	goto dw
dO:
	oM = *(*int32)(unsafe.Add(a, uint32(hN+552)))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(oM+12))))
	if oN&32 != 0 {
		eH = hM
		eI = aG
		eJ = aH
		goto dG
	}
	goto dP
dx:
	m.StepsLeft = b - 1
	Fn2655(m, cK, 16782428, ag)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		cM = cK
		cN = aG
		cO = aH
		cP = 0
		goto d
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	oS = *(*int32)(unsafe.Add(a, _consts[27]))
	oT = *(*int32)(unsafe.Add(a, uint32(oS+552)))
	bq = oT
	cL = base.I32_wrap_i64(fA)
	goto dC
dD:
	m.StepsLeft = b - 1
	oV = Fn2695(m, bq, bp, cL)
	a = m.M
	b = m.StepsLeft
	hP = 1
	oW = m.G1
	if oW == hP {
		cM = bp
		cN = bq
		cO = cL
		cP = hP
		goto d
	}
	br = oV
	goto dE
dF:
	if br == 0 {
		hQ = bp
		hR = bq
		hS = br
		goto dK
	}
	m.G0 = ag + 16
	hT = br
	goto s
dH:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	oZ = m.G1
	if oZ == 1 {
		cM = eH
		cN = eI
		cO = eJ
		cP = 2
		goto d
	}
	goto dI
dJ:
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	o2 = m.G1
	if o2 == 1 {
		cM = hQ
		cN = hR
		cO = hS
		cP = 3
		goto d
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cQ
	hU = c + 76
	pf = *(*int32)(unsafe.Add(a, uint32(hU)))
	iu = hU
	iv = bm
	e4 = ae
	c4 = cQ
	c5 = pf
	bz = L
	e5 = af
	c6 = T
	c7 = aF
	goto bn
bd:
	eM = 1
	eN = c + 76
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO + eM
	eP = c + 96
	ph = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*uint8)(unsafe.Add(a, uint32(eO+ph))) = uint8(cR)
	h0 = *(*int32)(unsafe.Add(a, uint32(eN)))
	h1 = c + 80
	eQ = *(*int32)(unsafe.Add(a, uint32(h1)))
	pi = base.B2i32(h0 < eQ)
	if h0 < eQ {
		y = eM
		goto b
	}
	h2 = eQ << 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	pj = *(*int32)(unsafe.Add(a, uint32(eP)))
	cS = pj
	eR = pi
	cT = h2
	eS = eO
	cU = eP
	cV = eM
	goto be
bf:
	eT = 0
	pl = m.G1
	if pl == 2 {
		goto dQ
	}
	eU = cS
	aI = cT
	aJ = 1
	h3 = eT
	jf = 0
dR:
	pu = m.G1
	if pu == 2 {
		goto dS
	}
	bu = eT
dT:
	pB = m.G1
	if pB == 0 {
		goto dU
	}
	ah = h3
	h5 = eT
	fB = jf
dV:
	pD = m.G1
	if pD == 0 {
		goto dW
	}
	cW = eU
dX:
	pG = m.G1
	h8 = 0
	if base.B2i32(pG == h8)|base.B2i32(bu == h8) != 0 {
		goto dY
	}
dZ:
	pI = m.G1
	if pI == 0 {
		goto d0
	}
	bv = cW
d1:
	pJ = m.G1
	if pJ == 0 {
		goto d2
	}
	bw = aI
	cX = aJ
d3:
	pM = m.G1
	if base.B2i32(pM == 0)|base.B2i32(bu == 1) != 0 {
		goto d4
	}
	bx = cX
d5:
	pP = m.G1
	if pP == 0 {
		goto d6
	}
	eV = bv
	eW = bw
	eX = bx
d7:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(bu == 2) != 0 {
		goto d8
	}
d9:
	pS = m.G1
	if pS == 0 {
		goto ea
	}
	ia = eV
	ib = eW
	ic = eX
eb:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(bu == 3) != 0 {
		goto ec
	}
ed:
	pV = m.G1
	if pV == 0 {
		goto ee
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	p5 = m.G1
	if p5 == 1 {
		h = cS
		i = eR
		j = eK
		k = cT
		l = eS
		n = cU
		o = eL
		p = cR
		q = cV
		r = E
		s = 17
		goto a
	}
	eY = id
	goto bg
dQ:
	pm = m.G2
	pn = m.G2
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	*(*int32)(unsafe.Add(a, uint32(pm))) = po - 24
	pp = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(pp)))
	pq = *(*int32)(unsafe.Add(a, uint32(bt)))
	pr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	ps = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	rN = *(*int64)(unsafe.Add(a, uint32(bt)+16))
	pt = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	eU = pq
	aI = pt
	aJ = pr
	h3 = ps
	jf = rN
	goto dR
e:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = c1
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(by))) = cY
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ah
	*(*int64)(unsafe.Add(a, uint32(by)+16)) = fB
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 24
	id = 0
	goto t
dS:
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px - 4
	py = m.G2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	bu = pA
	goto dT
dU:
	pC = m.G0
	h4 = pC - 16
	m.G0 = h4
	jg = base.I64_extend_i32_u(aI) * base.I64_extend_i32_u(aJ)
	ah = h4
	h5 = base.B2i32(int64(uint64(jg)>>32) == 0)
	fB = jg
	goto dV
dW:
	if h5 != 0 {
		bv = eU
		goto d1
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[19]))
	h7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if h7 != 0 {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI
	cW = h6
	goto dX
ef:
	pE = *(*int32)(unsafe.Add(a, uint32(h7+552)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(pE+12))))
	if pF&32 != 0 {
		eV = h6
		eW = aI
		eX = aJ
		goto d7
	}
	goto eg
dY:
	m.StepsLeft = b - 1
	Fn2655(m, cW, 16782428, ah)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		cY = cW
		cZ = aI
		c0 = aJ
		c1 = 0
		goto e
	}
	goto dZ
d0:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	pK = *(*int32)(unsafe.Add(a, _consts[27]))
	pL = *(*int32)(unsafe.Add(a, uint32(pK+552)))
	bw = pL
	cX = base.I32_wrap_i64(fB)
	goto d3
d4:
	m.StepsLeft = b - 1
	pN = Fn2695(m, bw, bv, cX)
	a = m.M
	b = m.StepsLeft
	h9 = 1
	pO = m.G1
	if pO == h9 {
		cY = bv
		cZ = bw
		c0 = cX
		c1 = h9
		goto e
	}
	bx = pN
	goto d5
d6:
	if bx == 0 {
		ia = bv
		ib = bw
		ic = bx
		goto eb
	}
	m.G0 = ah + 16
	id = bx
	goto t
d8:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	pR = m.G1
	if pR == 1 {
		cY = eV
		cZ = eW
		c0 = eX
		c1 = 2
		goto e
	}
	goto d9
ea:
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	pU = m.G1
	if pU == 1 {
		cY = ia
		cZ = ib
		c0 = ic
		c1 = 3
		goto e
	}
	goto ed
ee:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eY
	y = cV
	goto b
bj:
	ii = c2 + 96
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	da = c2
	e6 = ii
	e7 = eZ
	ai = c3
	db = e0
	dc = p8
	dd = c3
	e8 = e1
	e9 = e2
	goto h
bl:
	ir = e3 + 96
	qa = *(*int32)(unsafe.Add(a, uint32(ir)))
	is = ir
	it = qa
	goto bm
bo:
	qc = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c8 = c4 + (c5 - c7)
	c9 = qc
	goto bp
bq:
	m.StepsLeft = b - 1
	qe = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, c6, c8, bz)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
		h = c8
		i = c9
		j = e4
		k = c4
		l = c5
		n = bz
		o = e5
		p = c6
		q = c7
		r = E
		s = 18
		goto a
	}
	iw = qe
	goto br
bs:
	y = 1
	goto b
bt:
	fa = 1
	if ai == 0 {
		y = fa
		goto b
	}
	if ai == 0 {
		y = fa
		goto b
	}
	qi = *(*int32)(unsafe.Add(a, uint32(da+40)))
	base.MemoryCopy(m, dc+(db-dd), qi-ai, ai)
	y = fa
	goto b
bu:
	qk = *(*int32)(unsafe.Add(a, _consts[48]))
	fg = e + 40
	ql = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = aj
	ix = *(*int32)(unsafe.Add(a, uint32(e+152)))
	df = base.B2i32(ix == 0)
	ak = fg
	aK = qk
	aL = ix
	aM = ql - aj
	goto bv
bw:
	bA = df
	bB = de
	bC = aj
	iB = O
	goto by
bz:
	iC = qm
	goto bA
bB:
	qo = m.G1
	if base.B2i32(qo == 0)|base.B2i32(g == 19) != 0 {
		goto eh
	}
	iE = bA
ei:
	qr = m.G1
	if qr == 0 {
		goto ej
	}
	iI = iE
	iJ = bC
	iK = aK
ek:
	fh = iI
	fi = iJ
	fj = iK
	goto bC
eh:
	iD = 0
	m.StepsLeft = b - 1
	qp = Fn4322(m, e, aL, bA, bC, aK, iD, iD)
	a = m.M
	b = m.StepsLeft
	qq = m.G1
	if qq == 1 {
		h = e
		i = bA
		j = bB
		k = N
		l = bC
		n = ak
		o = aK
		p = aL
		q = aM
		r = O
		s = 19
		goto a
	}
	iE = qp
	goto ei
ej:
	qs = *(*int32)(unsafe.Add(a, uint32(e+116)))
	*(*int32)(unsafe.Add(a, uint32(e+164))) = qs
	iF = e + 168
	qt = *(*int32)(unsafe.Add(a, uint32(e+40)))
	iG = *(*int32)(unsafe.Add(a, uint32(e+36)))
	iH = qt - iG
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH
	iI = iF
	iJ = iH
	iK = iG
	goto ek
bD:
	m.StepsLeft = b - 1
	Fn4163(m, e, 321, 8639)
	a = m.M
	b = m.StepsLeft
	qv = m.G1
	if qv == 1 {
		h = e
		i = fh
		j = bB
		k = N
		l = fi
		n = ak
		o = fj
		p = aL
		q = aM
		r = O
		s = 20
		goto a
	}
	goto bE
bF:
	iL = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = iL
	iM = iL
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4164(m, e, 321, 8642)
	a = m.M
	b = m.StepsLeft
	qy = m.G1
	if qy == 1 {
		h = e
		i = fk
		j = bD
		k = N
		l = fl
		n = ak
		o = fm
		p = aL
		q = aM
		r = O
		s = 21
		goto a
	}
	goto bI
bJ:
	qA = *(*int32)(unsafe.Add(a, uint32(ak)))
	fn = aM + qA
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn
	iN = e + 116
	fo = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fo
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fo
	iO = *(*int32)(unsafe.Add(a, uint32(e+48)))
	fp = *(*int32)(unsafe.Add(a, uint32(e+36)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 16850278
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fn - fp
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = iO - fp
	dg = d - -64
	aN = fo
	dh = fp
	bE = iN
	di = iO
	bF = fn
	goto bK
bL:
	aO = 0
	qC = m.G1
	if qC == 2 {
		goto el
	}
	x = e
	bG = dg
	fq = 16807276
	dj = d
	fr = aO
	iP = aO
	iQ = aO
	iR = aO
	fs = aO
em:
	qQ = m.G1
	if qQ == 2 {
		goto en
	}
	ft = aO
eo:
	qX = m.G1
	if qX == 0 {
		goto ep
	}
	dk = bG
	dl = iP
	fu = iQ
	fv = iR
eq:
	q4 = m.G1
	iV = 0
	if base.B2i32(q4 == iV)|base.B2i32(ft == iV) != 0 {
		goto er
	}
	iW = dk
es:
	q7 = m.G1
	if q7 == 0 {
		goto et
	}
	dm = x
	fw = iW
	fx = fr
	fy = fs
eu:
	rc = m.G1
	if base.B2i32(rc == 0)|base.B2i32(ft == 1) != 0 {
		goto ev
	}
	i0 = dm
ew:
	rf = m.G1
	if rf == 0 {
		goto ex
	}
u:
	rp = m.G1
	if rp == 1 {
		h = e
		i = dg
		j = bD
		k = N
		l = aN
		n = dh
		o = bE
		p = di
		q = bF
		r = O
		s = 22
		goto a
	}
	goto bM
el:
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF - 36
	qG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(qG)))
	qH = *(*int32)(unsafe.Add(a, uint32(P)))
	qI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	qK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	qL = *(*int32)(unsafe.Add(a, uint32(P)+20))
	qM = *(*int32)(unsafe.Add(a, uint32(P)+24))
	qN = *(*int32)(unsafe.Add(a, uint32(P)+28))
	qO = *(*int32)(unsafe.Add(a, uint32(P)+32))
	qP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	x = qH
	bG = qP
	fq = qI
	dj = qJ
	fr = qK
	iP = qL
	iQ = qM
	iR = qN
	fs = qO
	goto em
v:
	rg = m.G2
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = i5
	ri = m.G2
	rj = m.G2
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk + 4
	rl = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = i1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = i2
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = i3
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = dl
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = fu
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = fv
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = i4
	rm = m.G2
	rn = m.G2
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = ro + 36
	goto u
en:
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT - 4
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	ft = qW
	goto eo
ep:
	qY = m.G0
	iS = qY - 16
	m.G0 = iS
	if bG != 0 {
		goto ey
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(x+40)))
	q1 = *(*int32)(unsafe.Add(a, uint32(x+36)))
	iT = q0 - q1
	iU = x + 116
ez:
	q2 = *(*int32)(unsafe.Add(a, uint32(iU)))
	q3 = *(*int32)(unsafe.Add(a, uint32(x+148)))
	dk = q3
	dl = iS
	fu = iT
	fv = q2
	goto eq
ey:
	qZ = *(*int32)(unsafe.Add(a, uint32(bG+12)))
	iT = qZ
	iU = bG + 8
	goto ez
er:
	m.StepsLeft = b - 1
	q5 = Fn3124(m, dk)
	a = m.M
	b = m.StepsLeft
	q6 = m.G1
	if q6 == 1 {
		i1 = x
		i2 = dk
		i3 = fr
		i4 = fs
		i5 = 0
		goto v
	}
	iW = q5
	goto es
et:
	iX = x + 208
	q8 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q8 | 512
	*(*int32)(unsafe.Add(a, uint32(dl)+12)) = dj
	iY = x + 212
	q9 = *(*int32)(unsafe.Add(a, uint32(iY)))
	ra = *(*int32)(unsafe.Add(a, uint32(x+124)))
	rb = *(*int32)(unsafe.Add(a, uint32(x+128)))
	dm = rb
	fw = iY
	fx = q9
	fy = ra
	goto eu
ev:
	m.StepsLeft = b - 1
	rd = Fn2310(m, fx, fy, fv, fu, dm, fq, dj)
	a = m.M
	b = m.StepsLeft
	iZ = 1
	re = m.G1
	if re == iZ {
		i1 = dm
		i2 = fw
		i3 = fx
		i4 = fy
		i5 = iZ
		goto v
	}
	i0 = rd
	goto ew
ex:
	*(*int32)(unsafe.Add(a, uint32(fw))) = i0
	m.G0 = dl + 16
	goto u
bN:
	rr = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = base.B2i32(aN != rr)
	goto bO
bP:
	if dn != 0 {
		i6 = dn
		i7 = bD
		i8 = bE
		goto bT
	}
	rt = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ru = *(*int32)(unsafe.Add(a, uint32(e+212)))
	do = ru
	dp = d - -64
	dq = rt
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn4284(m, e, do, dp, aN, dq)
	a = m.M
	b = m.StepsLeft
	rw = m.G1
	if rw == 1 {
		h = e
		i = do
		j = dp
		k = N
		l = aN
		n = dh
		o = dq
		p = di
		q = bF
		r = O
		s = 23
		goto a
	}
	goto bS
bU:
	m.StepsLeft = b - 1
	Fn4164(m, e, 321, 7963)
	a = m.M
	b = m.StepsLeft
	ry = m.G1
	if ry == 1 {
		h = e
		i = i6
		j = i7
		k = N
		l = aN
		n = dh
		o = i8
		p = di
		q = bF
		r = O
		s = 24
		goto a
	}
	goto bV
bW:
	i9 = 0
	rA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ja = base.B2i32(N == i9) & base.B2i32(rA != i9)
	goto bX
bY:
	m.G0 = d + 80
	m.StepsLeft = b
	return y
}
func Fn4769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, hq, hr, hs, ht, hu, G, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, er, es, cY, cZ, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, hI, hJ, hK, hL, hM, hN, hO, g, hP, hQ, eC, eD, eE, eF, r int32
	var eG, eH, eI, f, c0, e, c1, eJ, c2, eK, c3, aL, c4, w, c5, t int32
	var c6, u, c7, s, c8, I, c9, hR, bi, J, hS, bj, hT, eL, hU, bk int32
	var bl, hV, eM, eN, hW, hX, da, hY, aM, bm, hZ, h0, bn, h1, eO, db int32
	var dc, h2, h3, eP, h4, ao, h5, eQ, eR, dd, bo, h6, eS, h7, h8, eT int32
	var bp, v, h9, eU, ab, de, ia, df, ib, ic, eV, eW, eX, eY, dg, id int32
	var ie, ig, ah, ih, eZ, aN, ii, ij, ik, il, im, in, io, ip, ai, iq int32
	var ir, is, it, iu, iv, iw, e0, ix, e1, iy, dh, iz, e2, e3, iA, iB int32
	var iC, iD, iE, iF, iG, e4, iH, iI, iJ, iK, iL, di, iM, bq, iN, e5 int32
	var aO, aj, iO, br, iP, e6, iQ, iR, dj, iS, dk, e7, dl, bs, F, iT int32
	var bt, iU, e8, iV, iW, c, iX, bu, dm, iY, dn, e9, fa, iZ, bv, ac int32
	var i0, ap, fb, i1, fc, fd, fe, ff, i2, fg, fh, fi, aP, aQ, bw, do int32
	var i3, i4, i5, dp, i6, bx, aR, i7, by, i8, fj, i9, ja, fk, ad, x int32
	var jb, bz, jc, fl, dq, jd, je, fm, fn, fo, bA, jf, dr, jg, jh, ji int32
	var jj, jk, bB, jl, jm, jn, jo, aq, ak, fp, fq, jp, jq, jr, js, jt int32
	var ju, jv, aS, jw, jx, fr, K, bC, jy, fs, jz, ft, jA, jB, ds, jC int32
	var T, jD, aT, jE, jF, jG, jH, fu, jI, dt, jJ, aU, jK, bD, bE, jL int32
	var jM, jN, jO, jP, bF, jQ, fv, jR, jS, fw, du, jT, bG, bH, bI, bJ int32
	var jU, jV, jW, jX, jY, jZ, bK, j0, j1, j2, fx, j3, dv, j4, bL, ar int32
	var j5, bM, j6, fy, j7, j8, fz, bN, C, j9, dw, bO, ka, dx, fA, fB int32
	var kb, dy, X, kc, as, fC, kd, fD, fE, fF, fG, ke, fH, fI, fJ, aV int32
	var aW, dz, bP, kf, kg, kh, dA, ki, bQ, aX, kj, bR, kk, fK, kl, km int32
	var fL, y, ae, kn, bS, ko, fM, dB, kp, kq, fN, fO, fP, bT, kr, dC int32
	var ks, kt, ku, kv, kw, bU, kx, ky, kz, kA, at, al, fQ, fR, kB, kC int32
	var kD, kE, kF, kG, kH, aY, kI, kJ, fS, L, bV, kK, fT, kL, fU, kM int32
	var kN, dD, kO, U, kP, aZ, kQ, kR, kS, kT, fV, kU, dE, kV, a0, kW int32
	var bW, bX, kX, kY, kZ, k0, k1, bY, k2, fW, k3, k4, fX, dF, k5, bZ int32
	var b0, b1, b2, k6, k7, k8, k9, la, lb, b3, lc, ld, le, fY, lf, dG int32
	var lg, au, a1, lh, b4, li, fZ, lj, lk, f0, N, Y, b5, ll, f1, lm int32
	var a2, f2, ln, dH, lo, lp, lq, lr, ls, b6, lt, lu, lv, lw, av, b7 int32
	var f3, dI, lx, ly, lz, lA, lB, lC, lD, dJ, lE, f4, lF, b8, f5, lG int32
	var f6, lH, lI, dK, lJ, aw, lK, ax, dL, lL, lM, lN, lO, f7, lP, f8 int32
	var b9, lQ, f9, ga, gb, gc, lR, lS, lT, lU, lV, lW, ca, lX, lY, lZ int32
	var dM, l4, dN, l5, cb, l6, ay, l7, gd, l8, l9, a3, ma, dO, mb, mc int32
	var md, me, mf, cc, mg, mh, mi, mj, az, cd, ge, dP, mk, ml, mm, mn int32
	var mo, mp, mq, dQ, mr, gf, ms, ce, gg, mt, gh, mu, mv, dR, mw, aA int32
	var mx, aB, dS, my, mz, mA, mB, gi, mC, gj, cf, mD, gk, gl, gm, gn int32
	var mE, mF, mG, mH, mI, mJ, cg, mK, mL, mM, dT, mN, dU, mO, mP, gp int32
	var mQ, mR, gq, ch, dV, dW, a4, mS, dX, mT, mU, mV, mW, mX, ci, mY int32
	var mZ, m0, m1, aC, cj, gr, dY, m2, m3, m4, m5, m6, m7, m8, dZ, m9 int32
	var gs, na, ck, gt, nb, gu, nc, nd, d0, ne, aD, nf, aE, d1, ng, nh int32
	var ni, nj, gv, nk, gw, cl, nl, gx, gy, gz, gA, nm, nn, no, np, nq int32
	var nr, cm, ns, nt, nu, d2, nv, d3, nw, cn, co, B, d, O, D, E int32
	var P, nx, d4, cp, ny, gB, nz, gC, nA, d5, Z, nB, aF, gD, nC, gE int32
	var gF, gG, nD, nE, gH, gI, gJ, a5, a6, d6, cq, nF, nG, nH, d7, nI int32
	var cr, a7, nJ, cs, nK, gK, nL, nM, gL, z, af, nN, ct, nO, gM, d8 int32
	var nP, nQ, gN, gO, gP, cu, nR, d9, nS, nT, nU, nV, nW, cv, nX, nY int32
	var nZ, n0, aG, am, gQ, gR, n1, n2, n3, n4, n5, n6, n7, a8, n8, n9 int32
	var gS, Q, cw, oa, gT, ob, gU, oc, od, ea, oe, V, of, a9, og, oh int32
	var oi, oj, gV, ok, eb, ol, ba, om, cx, cy, on, oo, op, oq, or, cz int32
	var os, gW, ot, ou, gX, ec, ov, cA, cB, cC, cD, ow, ox, oy, oz, oA int32
	var oB, cE, oC, oD, oE, gY, oF, ed, oG, aH, cF, oH, cG, oI, gZ, oJ int32
	var oK, g0, bb, cH, oL, ee, cI, oM, g1, oN, g2, oO, ef, aa, oP, aI int32
	var g3, oQ, g4, g5, g6, oR, oS, g7, g8, g9, bc, bd, eg, cJ, oT, oU int32
	var oV, eh, oW, cK, be, oX, cL, oY, ha, oZ, o0, hb, A, ag, o1, ei int32
	var o2, ej, o3, o4, hc, hd, he, ek, o5, el, o6, o7, o8, o9, pa, cM int32
	var pb, pc, pd, pe, aJ, an, hf, hg, pf, pg, ph, pi, pj, pk, pl, bf int32
	var pm, pn, hh, R, cN, po, hi, pp, hj, pq, pr, em, ps, W, pt, bg int32
	var pu, pv, pw, px, hk, py, en, pz, bh, pA, cO, cP, pB, pC, pD, pE int32
	var pF, cQ, pG, hl, pH, pI, hm, eo, pJ, cR, cS, cT, cU, pK, pL, pM int32
	var pN, pO, pP, cV, pQ, pR, pS, hn, pT, ep, pU, aK, cW, pV, eq, pW int32
	var ho, pX, pY, hp, cX, pZ, h, i, j, k, l, n, o, p, q, p0 int32
	var p1, p2, p3, p4, p5, H, p6, p7, p8 int32
	S = 0
	hq = m.G1
	if hq == 2 {
		goto af
	}
	er = l0
	es = l1
	cY = l2
	cZ = l3
	et = S
	eu = S
	ev = S
	ew = S
	ex = S
	ey = S
	ez = S
	eA = S
	eB = S
ag:
	hI = m.G1
	if hI == 2 {
		goto ah
	}
	g = S
ai:
	hP = m.G1
	if hP == 0 {
		goto aj
	}
	eF = ew
	r = ex
	eG = ey
	eH = ez
	eI = eA
ak:
	c0 = er
	c1 = es
	c2 = et
	c3 = eu
	c4 = ev
	c5 = eF
	c6 = eG
	c7 = eH
	c8 = eI
	c9 = eB
	f = c0
	e = c1
	eJ = c2
	eK = c3
	aL = c4
	w = c5
	t = c6
	u = c7
	s = c8
	I = c9
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = m.G1
	if hR == 0 {
		goto am
	}
	bi = eJ
	J = eK
an:
	hS = m.G1
	if hS == 0 {
		goto ao
	}
	bj = bi
ap:
	hT = m.G1
	if hT == 0 {
		goto aq
	}
	bl = bj
ar:
	hV = m.G1
	eM = 0
	if base.B2i32(hV == eM)|base.B2i32(g == eM) != 0 {
		goto as
	}
	da = J
at:
	hY = m.G1
	if hY == 0 {
		bp = bl
		v = da
		goto o
	}
	aM = bl
	bm = da
p:
	hZ = m.G1
	if hZ == 0 {
		goto au
	}
	bn = bm
av:
	h1 = m.G1
	if bn != 0 {
		goto aw
	}
	eO = 1
ax:
	if eO != 0 {
		goto ay
	}
	dd = aM
	bo = bn
az:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 2) != 0 {
		goto aA
	}
	eT = bo
aB:
	bp = dd
	v = eT
o:
	h9 = m.G1
	if h9 == 0 {
		goto aC
	}
	ab = bp
	de = aL
aD:
	ia = m.G1
	if ia == 0 {
		goto aE
	}
	dg = de
aF:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(g == 3) != 0 {
		goto aG
	}
	ah = dg
aH:
	ih = m.G1
	if ih == 0 {
		goto aI
	}
	aN = I
aJ:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(g == 4) != 0 {
		goto aK
	}
	bq = ah
aL:
	iN = m.G1
	if iN == 0 {
		goto aM
	}
	aO = bq
	aj = aN
f:
	iO = m.G1
	if iO == 0 {
		goto aN
	}
	br = aO
aO:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(g == 5) != 0 {
		goto aP
	}
	dj = br
aQ:
	iS = m.G1
	if iS == 0 {
		goto aR
	}
	e7 = dj
aS:
	dl = ab
	bs = e7
	F = aj
T:
	iT = m.G1
	if iT == 0 {
		goto aT
	}
	bt = dl
aU:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(g == 6) != 0 {
		goto aV
	}
	c = v
aW:
	iX = m.G1
	if iX == 0 {
		goto aX
	}
	bu = bt
	dm = bs
aY:
	iY = m.G1
	if iY == 0 {
		goto aZ
	}
	bv = bu
	ac = dm
a0:
	i0 = m.G1
	if i0 == 0 {
		goto a1
	}
	bw = bv
	do = ac
a2:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(g == 7) != 0 {
		goto a3
	}
	dp = do
a4:
	i6 = m.G1
	if i6 == 0 {
		ad = bw
		x = dp
		goto b
	}
	bx = bw
	aR = dp
q:
	i7 = m.G1
	if i7 == 0 {
		goto a5
	}
	by = bx
a6:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(g == 8) != 0 {
		goto a7
	}
	fk = aR
a8:
	ad = by
	x = fk
b:
	jb = m.G1
	if jb != 0 {
		goto a9
	}
	bz = base.B2i32(w == 1)
ba:
	jc = m.G1
	if jc == 0 {
		goto bb
	}
	dq = bz
bc:
	jd = m.G1
	if jd|dq == 0 {
		goto bd
	}
	bA = dq
be:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(g == 9) != 0 {
		goto bf
	}
	dv = x
bg:
	j4 = m.G1
	if j4 == 0 {
		bN = bA
		C = dv
		goto r
	}
	bL = bA
	ar = dv
s:
	j5 = m.G1
	if j5 == 0 {
		goto bh
	}
	bM = bL
bi:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(g == 10) != 0 {
		goto bj
	}
	fz = ar
bk:
	bN = bM
	C = fz
r:
	j9 = m.G1
	if j9 == 0 {
		goto bl
	}
	dw = bN
	bO = w
bm:
	ka = m.G1
	if ka == 0 {
		goto bn
	}
	dy = dw
	X = bO
bo:
	kc = m.G1
	if kc == 0 {
		goto bp
	}
	dz = dy
	bP = X
bq:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(g == 11) != 0 {
		goto br
	}
	dA = dz
bs:
	ki = m.G1
	if ki == 0 {
		y = dA
		ae = bP
		goto c
	}
	bQ = dA
	aX = bP
t:
	kj = m.G1
	if kj == 0 {
		goto bt
	}
	bR = bQ
bu:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(g == 12) != 0 {
		goto bv
	}
	fL = bR
bw:
	y = fL
	ae = aX
c:
	kn = m.G1
	if kn != 0 {
		goto bx
	}
	bS = base.B2i32(s == 1)
by:
	ko = m.G1
	if ko == 0 {
		goto bz
	}
	dB = bS
bA:
	kp = m.G1
	if kp|dB == 0 {
		goto bB
	}
	bT = dB
bC:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(g == 13) != 0 {
		goto bD
	}
	dG = y
bE:
	lg = m.G1
	if lg == 0 {
		N = dG
		Y = bT
		b5 = s
		goto u
	}
	au = dG
	a1 = bT
v:
	lh = m.G1
	if lh == 0 {
		goto bF
	}
	b4 = s
bG:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(g == 14) != 0 {
		goto bH
	}
	f0 = au
bI:
	N = f0
	Y = a1
	b5 = b4
u:
	ll = m.G1
	f1 = 1
	lm = m.G1
	if lm != 0 {
		goto bJ
	}
	a2 = base.B2i32(c != f1)
bK:
	if a2 != 0 {
		goto bL
	}
	f2 = f1
bM:
	if f2 != 0 {
		goto bN
	}
	cb = F
bO:
	l6 = m.G1
	if l6 == 0 {
		goto bP
	}
	ay = a2
bQ:
	l7 = m.G1
	if base.B2i32(l7 == 0)|base.B2i32(g == 16) != 0 {
		goto bR
	}
	a3 = e
bS:
	ma = m.G1
	if base.B2i32(ma == 0)|base.B2i32(g == 17) != 0 {
		goto bT
	}
	dU = cb
bU:
	mO = m.G1
	if mO == 0 {
		goto bV
	}
bW:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(g == 18) != 0 {
		goto bX
	}
	gq = f
bY:
	ch = gq
	dV = a3
	dW = ay
	a4 = dU
bZ:
	mS = m.G1
	if base.B2i32(mS == 0)|base.B2i32(g == 19) != 0 {
		goto b0
	}
	d3 = dV
b1:
	nw = m.G1
	if nw == 0 {
		goto b2
	}
	cn = ch
	co = d3
	B = N
	d = c
	O = C
	D = Y
	E = dW
	P = a4
w:
	nx = m.G1
	if nx == 0 {
		goto b3
	}
	d4 = cn
	cp = co
b4:
	ny = m.G1
	if ny == 0 {
		goto b5
	}
	d5 = d4
	Z = cp
b6:
	nB = m.G1
	if nB == 0 {
		goto b7
	}
	d6 = d5
	cq = Z
b8:
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 20) != 0 {
		goto b9
	}
	d7 = d6
ca:
	nI = m.G1
	if nI == 0 {
		z = d7
		af = cq
		goto d
	}
	cr = d7
	a7 = cq
x:
	nJ = m.G1
	if nJ == 0 {
		goto cb
	}
	cs = cr
cc:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(g == 21) != 0 {
		goto cd
	}
	gL = cs
ce:
	z = gL
	af = a7
d:
	nN = m.G1
	if nN != 0 {
		goto cf
	}
	ct = base.B2i32(D == 1)
cg:
	nO = m.G1
	if nO == 0 {
		goto ch
	}
	d8 = ct
ci:
	nP = m.G1
	if nP|d8 == 0 {
		goto cj
	}
	cu = d8
ck:
	nR = m.G1
	if base.B2i32(nR == 0)|base.B2i32(g == 22) != 0 {
		goto cl
	}
	ed = z
cm:
	oG = m.G1
	if oG == 0 {
		bb = ed
		cH = cu
		goto y
	}
	aH = ed
	cF = cu
z:
	oH = m.G1
	if oH == 0 {
		goto cn
	}
	cG = cF
co:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(g == 23) != 0 {
		goto cp
	}
	g0 = aH
cq:
	bb = g0
	cH = cG
y:
	oL = m.G1
	if oL == 0 {
		goto cr
	}
	ee = bb
	cI = cH
cs:
	oM = m.G1
	if oM == 0 {
		goto ct
	}
	ef = ee
	aa = cI
cu:
	oP = m.G1
	if oP == 0 {
		goto cv
	}
	eg = ef
	cJ = aa
cw:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(g == 24) != 0 {
		goto cx
	}
	eh = eg
cy:
	oW = m.G1
	if oW == 0 {
		A = eh
		ag = cJ
		goto e
	}
	cK = eh
	be = cJ
A:
	oX = m.G1
	if oX == 0 {
		goto cz
	}
	cL = cK
cA:
	oY = m.G1
	if base.B2i32(oY == 0)|base.B2i32(g == 25) != 0 {
		goto cB
	}
	hb = cL
cC:
	A = hb
	ag = be
e:
	o1 = m.G1
	if o1 != 0 {
		goto cD
	}
	ei = base.B2i32(E == 1)
cE:
	o2 = m.G1
	if o2 == 0 {
		goto cF
	}
	ej = ei
cG:
	o3 = m.G1
	if o3|ej == 0 {
		goto cH
	}
	ek = ej
cI:
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(g == 26) != 0 {
		goto cJ
	}
	ep = A
cK:
	pU = m.G1
	if pU == 0 {
		cX = ep
		goto B
	}
	aK = ep
	cW = ek
C:
	pV = m.G1
	if pV == 0 {
		goto cL
	}
	eq = cW
cM:
	pW = m.G1
	if base.B2i32(pW == 0)|base.B2i32(g == 27) != 0 {
		goto cN
	}
	hp = aK
cO:
	cX = hp
B:
	pZ = m.G1
	if pZ == 0 {
		goto cP
	}
cQ:
	m.StepsLeft = b
	return
af:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 52
	hu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(G)))
	hw = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	hB = *(*int32)(unsafe.Add(a, uint32(G)+28))
	hC = *(*int32)(unsafe.Add(a, uint32(G)+32))
	hD = *(*int32)(unsafe.Add(a, uint32(G)+36))
	hE = *(*int32)(unsafe.Add(a, uint32(G)+40))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+44))
	hG = *(*int32)(unsafe.Add(a, uint32(G)+48))
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	er = hv
	es = hH
	cY = hw
	cZ = hx
	et = hy
	eu = hz
	ev = hA
	ew = hB
	ex = hC
	ey = hD
	ez = hE
	eA = hF
	eB = hG
	goto ag
a:
	p0 = m.G2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = q
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 4
	p5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = p
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 + 52
	m.StepsLeft = b
	return
ah:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	g = hO
	goto ai
aj:
	hQ = m.G0
	eC = hQ - 192
	m.G0 = eC
	eD = 1
	eE = 3
	eF = eD
	r = eC
	eG = eE
	eH = eD
	eI = eE
	goto ak
am:
	bi = f & 1
	J = f
	goto an
ao:
	if bi != 0 {
		bp = bi
		v = J
		goto o
	}
	bj = base.B2i32(J == 0)
	goto ap
aq:
	if bj != 0 {
		aM = bj
		bm = J
		goto p
	}
	eL = J & 2
	if eL != 0 {
		aM = eL
		bm = J
		goto p
	}
	hU = *(*int32)(unsafe.Add(a, uint32(J)))
	bk = hU&31 - 4
	switch bk {
	case 0:
	default:
		aM = bk
		bm = J
		goto p
	case 6:
		bp = bk
		v = J
		goto o
	}
	bl = bk
	goto ar
as:
	eN = 0
	m.StepsLeft = b - 1
	hW = Fn3894(m, f, eN)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		h = f
		i = e
		j = bl
		k = J
		l = aL
		n = w
		o = s
		p = I
		q = eN
		goto a
	}
	da = hW
	goto at
au:
	h0 = *(*int32)(unsafe.Add(a, _consts[49]))
	bn = h0
	goto av
aw:
	eO = h1
	goto ax
ay:
	db = aM
	dc = bn
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 1) != 0 {
		goto cS
	}
	ao = dc
cT:
	h5 = m.G1
	if h5 == 0 {
		goto cU
	}
	eR = db
cV:
	dd = eR
	bo = ao
	goto az
cS:
	m.StepsLeft = b - 1
	h3 = Fn5582(m, 16830531, 4)
	a = m.M
	b = m.StepsLeft
	eP = 1
	h4 = m.G1
	if h4 == eP {
		h = f
		i = e
		j = db
		k = dc
		l = aL
		n = w
		o = s
		p = I
		q = eP
		goto a
	}
	ao = h3
	goto cT
cU:
	*(*int32)(unsafe.Add(a, _consts[49])) = ao
	eQ = base.B2i32(ao == 0)
	if ao == 0 {
		db = eQ
		dc = ao
		goto cR
	}
	eR = eQ
	goto cV
aA:
	eS = 0
	m.StepsLeft = b - 1
	h7 = Fn6295(m, f, bo, eS, eS)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		h = f
		i = e
		j = dd
		k = bo
		l = aL
		n = w
		o = s
		p = I
		q = 2
		goto a
	}
	eT = h7
	goto aB
aC:
	eU = base.B2i32(v&1 == 0)
	ab = eU
	de = eU
	goto aD
aE:
	if de == 0 {
		goto cW
	}
	ic = base.B2i32(v == 0)
	if v == 0 {
		aO = ic
		aj = I
		goto f
	}
	eV = v & 2
	if eV != 0 {
		aO = eV
		aj = I
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	eX = base.B2i32(eW&31 != 10)
	if eW&31 != 10 {
		aO = eX
		aj = I
		goto f
	}
	eY = eX
cX:
	dg = eY
	goto aF
cW:
	df = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		eY = df
		goto cX
	}
	ib = base.B2i32(e <= v)
	if e <= v {
		dl = ib
		bs = df
		F = I
		goto T
	}
	cn = f
	co = e
	B = 0
	d = v
	O = df
	D = w
	E = s
	P = I
	goto w
aG:
	m.StepsLeft = b - 1
	ie = Fn3928(m, v, e)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = dg
		n = w
		o = s
		p = I
		q = 3
		goto a
	}
	ah = ie
	goto aH
aI:
	eZ = base.B2i32(ah == 2)
	if ah == 2 {
		aO = ah
		aj = eZ
		goto f
	}
	aN = eZ
	goto aJ
aK:
	ij = m.G1
	if ij == 2 {
		goto cY
	}
	ai = ah
cZ:
	iq = m.G1
	if iq == 2 {
		goto c0
	}
	e0 = 0
c1:
	ix = m.G1
	if ix == 0 {
		goto c2
	}
	dh = ai
c3:
	iz = m.G1
	e2 = 0
	if base.B2i32(iz == e2)|base.B2i32(e0 == e2) != 0 {
		goto c4
	}
c5:
	iB = m.G1
	if iB == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iM = m.G1
	if iM == 1 {
		h = f
		i = e
		j = ab
		k = v
		l = ah
		n = w
		o = s
		p = aN
		q = 4
		goto a
	}
	bq = di
	goto aL
cY:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	ai = ip
	goto cZ
c7:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = e3
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	e4 = 4
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + e4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dh
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + e4
	di = 0
	goto D
c0:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	e0 = iw
	goto c1
c2:
	if ai&1 != 0 {
		goto c8
	}
	if ai == 0 {
		goto E
	}
	if ai&2 != 0 {
		goto E
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e1&31 != 10 {
		goto E
	}
	di = base.B2i32(e1&8192 == 0)
	goto D
c8:
	di = int32(uint32(ai) >> 31)
	goto D
E:
	iy = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = iy
	goto c3
c4:
	e3 = 0
	m.StepsLeft = b - 1
	Fn2311(m, dh, 16815081, e3)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		goto c7
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	e5 = base.B2i32(bq == 0)
	if bq == 0 {
		dl = ab
		bs = e5
		F = aN
		goto T
	}
	cn = f
	co = e
	B = ab
	d = v
	O = e5
	D = w
	E = s
	P = aN
	goto w
aN:
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = e
	br = r + 176
	goto aO
aP:
	e6 = 1
	m.StepsLeft = b - 1
	iQ = Fn6295(m, v, 60, e6, br)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == e6 {
		h = f
		i = e
		j = ab
		k = v
		l = br
		n = w
		o = s
		p = aj
		q = 5
		goto a
	}
	dj = iQ
	goto aQ
aR:
	dk = dj & -3
	if dk != 0 {
		cn = f
		co = e
		B = ab
		d = v
		O = dk
		D = w
		E = s
		P = aj
		goto w
	}
	e7 = dk
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = 3
	bt = r + 96
	goto aU
aV:
	e8 = 1
	m.StepsLeft = b - 1
	iV = Fn6295(m, v, 45, e8, bt)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == e8 {
		h = f
		i = e
		j = bt
		k = v
		l = bs
		n = w
		o = s
		p = F
		q = 6
		goto a
	}
	c = iV
	goto aW
aX:
	bu = t - 1
	dm = c
	goto aY
aZ:
	switch bu {
	case 0:
		goto c9
	default:
	case 2:
		ad = bu
		x = dm
		goto b
	}
F:
	bv = c - 1
	ac = t
	goto a0
c9:
	dn = 1
	e9 = c & dn
	if e9 != 0 {
		ad = e9
		x = dn
		goto b
	}
	if c == 0 {
		goto F
	}
	if c&2 != 0 {
		goto F
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	iZ = base.B2i32(fa&31 == 10)
	if fa&31 == 10 {
		ad = iZ
		x = dn
		goto b
	}
	goto F
a1:
	switch bv {
	case 0:
		goto da
	default:
	case 2:
		ad = bv
		x = ac
		goto b
	}
	ff = c & 1
	if ff != 0 {
		aP = ff
		aQ = ac
		goto g
	}
	i2 = base.B2i32(c == 0)
	if c == 0 {
		bx = i2
		aR = ac
		goto q
	}
	fg = c & 2
	if fg != 0 {
		bx = fg
		aR = ac
		goto q
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	fi = base.B2i32(fh&31 != 10)
	if fh&31 != 10 {
		bx = fi
		aR = ac
		goto q
	}
	aP = fi
	aQ = ac
g:
	bw = aP
	do = aQ
	goto a2
da:
	ap = 1
	fb = t & ap
	if fb != 0 {
		ad = fb
		x = ap
		goto b
	}
	i1 = base.B2i32(t == 0)
	if t == 0 {
		aP = i1
		aQ = ap
		goto g
	}
	fc = t & 2
	if fc != 0 {
		aP = fc
		aQ = ap
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(t)))
	fe = base.B2i32(fd&31 != 10)
	if fd&31 != 10 {
		aP = fe
		aQ = ap
		goto g
	}
	ad = fe
	x = ap
	goto b
a3:
	m.StepsLeft = b - 1
	i4 = Fn3893(m, c, t)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		h = f
		i = e
		j = bw
		k = c
		l = do
		n = w
		o = s
		p = F
		q = 7
		goto a
	}
	dp = i4
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = t
	by = r + 80
	goto a6
a7:
	fj = 1
	m.StepsLeft = b - 1
	i9 = Fn6295(m, c, 42, fj, by)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == fj {
		h = f
		i = e
		j = by
		k = c
		l = aR
		n = w
		o = s
		p = F
		q = 8
		goto a
	}
	fk = i9
	goto a8
a9:
	bz = ad
	goto ba
bb:
	if bz != 0 {
		bN = bz
		C = x
		goto r
	}
	fl = base.B2i32(x != 1)
	if fl != 0 {
		dq = x & 1
		goto bc
	}
	bN = fl
	C = w
	goto r
bd:
	je = base.B2i32(x == 0)
	if x == 0 {
		bL = je
		ar = x
		goto s
	}
	fm = x & 2
	if fm != 0 {
		bL = fm
		ar = x
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x)))
	fo = base.B2i32(fn&31 != 10)
	if fn&31 != 10 {
		bL = fo
		ar = x
		goto s
	}
	bA = fo
	goto be
bf:
	dr = 0
	jg = m.G1
	if jg == 2 {
		goto db
	}
	aq = x
	ak = w
	fp = dr
	fq = dr
dc:
	jp = m.G1
	if jp == 2 {
		goto dd
	}
	aS = dr
de:
	jw = m.G1
	if jw == 0 {
		goto df
	}
	K = fp
	bC = fq
dg:
	jy = m.G1
	if bC != 0 {
		goto dh
	}
	fs = 1
di:
	if fs != 0 {
		goto dj
	}
	T = aq
dk:
	jD = m.G1
	if jD != 0 {
		goto dl
	}
	aT = base.B2i32(T == 0)
dm:
	jE = m.G1
	if jE == 0 {
		goto dn
	}
do:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(aS == 1) != 0 {
		goto dp
	}
	dt = T
dq:
	jJ = m.G1
	if jJ == 0 {
		du = dt
		goto U
	}
	aU = dt
G:
	jK = m.G1
	if jK == 0 {
		goto dr
	}
	bD = aU
	bE = ak
ds:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(aS == 2) != 0 {
		goto dt
	}
du:
	jN = m.G1
	if jN == 0 {
		goto dv
	}
	bF = bD
dw:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(aS == 3) != 0 {
		goto dx
	}
	fw = bF
dy:
	du = fw
U:
	jT = m.G1
	if jT == 0 {
		goto dz
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	j3 = m.G1
	if j3 == 1 {
		h = f
		i = e
		j = bA
		k = c
		l = x
		n = w
		o = s
		p = F
		q = 9
		goto a
	}
	dv = fx
	goto bg
db:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 16
	jk = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(bB)))
	jm = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aq = jl
	ak = jo
	fp = jm
	fq = jn
	goto dc
h:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = bJ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = bI
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	fx = 0
	goto V
dd:
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js - 4
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	aS = jv
	goto de
df:
	jx = m.G0
	fr = jx - 16
	m.G0 = fr
	K = fr
	bC = base.B2i32(aq&1 == 0)
	goto dg
dh:
	fs = jy
	goto di
dj:
	jz = m.G1
	ft = 0
	if base.B2i32(jz == ft)|base.B2i32(aS == ft) != 0 {
		goto dA
	}
	ds = aq
dB:
	jC = m.G1
	if jC == 0 {
		du = ds
		goto U
	}
	T = ds
	goto dk
dA:
	m.StepsLeft = b - 1
	jA = Fn3898(m, aq, ak)
	a = m.M
	b = m.StepsLeft
	jB = m.G1
	if jB == 1 {
		bG = aq
		bH = ak
		bI = bC
		bJ = 0
		goto h
	}
	ds = jA
	goto dB
dl:
	aT = bC
	goto dm
dn:
	if aT != 0 {
		aU = T
		goto G
	}
	if T&2 != 0 {
		aU = T
		goto G
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	if jF&31 != 10 {
		aU = T
		goto G
	}
	goto do
dp:
	m.StepsLeft = b - 1
	jH = Fn1616(m, T, ak)
	a = m.M
	b = m.StepsLeft
	fu = 1
	jI = m.G1
	if jI == fu {
		bG = T
		bH = ak
		bI = aT
		bJ = fu
		goto h
	}
	dt = jH
	goto dq
dr:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	bD = K + 12
	bE = K + 8
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn3863(m, bD, bE)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		bG = bD
		bH = bE
		bI = aT
		bJ = 2
		goto h
	}
	goto du
dv:
	jO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bF = jP
	goto dw
dx:
	fv = 1
	m.StepsLeft = b - 1
	jR = Fn6295(m, bF, 43, fv, K)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == fv {
		bG = bF
		bH = bE
		bI = aT
		bJ = 3
		goto h
	}
	fw = jR
	goto dy
dz:
	m.G0 = K + 16
	fx = du
	goto V
bh:
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = w
	bM = r - -64
	goto bi
bj:
	fy = 1
	m.StepsLeft = b - 1
	j7 = Fn6295(m, ar, 43, fy, bM)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == fy {
		h = f
		i = e
		j = bM
		k = c
		l = ar
		n = w
		o = s
		p = F
		q = 10
		goto a
	}
	fz = j7
	goto bk
bl:
	dw = c
	bO = u - 1
	goto bm
bn:
	switch bO {
	case 0:
		goto dC
	default:
	case 2:
		y = dw
		ae = bO
		goto c
	}
H:
	dy = u
	X = c - 1
	goto bo
dC:
	dx = 1
	fA = c & dx
	if fA != 0 {
		y = dx
		ae = fA
		goto c
	}
	if c == 0 {
		goto H
	}
	if c&2 != 0 {
		goto H
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	kb = base.B2i32(fB&31 == 10)
	if fB&31 == 10 {
		y = dx
		ae = kb
		goto c
	}
	goto H
bp:
	switch X {
	case 0:
		goto dD
	default:
	case 2:
		y = dy
		ae = X
		goto c
	}
	fG = c & 1
	if fG != 0 {
		aV = fG
		aW = X
		goto i
	}
	ke = base.B2i32(c == 0)
	if c == 0 {
		bQ = ke
		aX = X
		goto t
	}
	fH = c & 2
	if fH != 0 {
		bQ = fH
		aX = X
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	fJ = base.B2i32(fI&31 != 10)
	if fI&31 != 10 {
		bQ = fJ
		aX = X
		goto t
	}
	aV = fJ
	aW = X
i:
	dz = aV
	bP = aW
	goto bq
dD:
	as = 1
	fC = u & as
	if fC != 0 {
		y = as
		ae = fC
		goto c
	}
	kd = base.B2i32(u == 0)
	if u == 0 {
		aV = as
		aW = kd
		goto i
	}
	fD = u & 2
	if fD != 0 {
		aV = as
		aW = fD
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(u)))
	fF = base.B2i32(fE&31 != 10)
	if fE&31 != 10 {
		aV = as
		aW = fF
		goto i
	}
	y = as
	ae = fF
	goto c
br:
	m.StepsLeft = b - 1
	kg = Fn3893(m, c, u)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		h = f
		i = e
		j = dz
		k = c
		l = C
		n = bP
		o = s
		p = F
		q = 11
		goto a
	}
	dA = kg
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = u
	bR = r + 48
	goto bu
bv:
	fK = 1
	m.StepsLeft = b - 1
	kl = Fn6295(m, c, 42, fK, bR)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == fK {
		h = f
		i = e
		j = bR
		k = c
		l = C
		n = aX
		o = s
		p = F
		q = 12
		goto a
	}
	fL = kl
	goto bw
bx:
	bS = ae
	goto by
bz:
	if bS != 0 {
		N = y
		Y = bS
		b5 = s
		goto u
	}
	fM = base.B2i32(y != 1)
	if fM != 0 {
		dB = y & 1
		goto bA
	}
	N = s
	Y = fM
	b5 = s
	goto u
bB:
	kq = base.B2i32(y == 0)
	if y == 0 {
		au = y
		a1 = kq
		goto v
	}
	fN = y & 2
	if fN != 0 {
		au = y
		a1 = fN
		goto v
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	fP = base.B2i32(fO&31 != 10)
	if fO&31 != 10 {
		au = y
		a1 = fP
		goto v
	}
	bT = fP
	goto bC
bD:
	dC = 0
	ks = m.G1
	if ks == 2 {
		goto dE
	}
	at = y
	al = s
	fQ = dC
	fR = dC
dF:
	kB = m.G1
	if kB == 2 {
		goto dG
	}
	aY = dC
dH:
	kI = m.G1
	if kI == 0 {
		goto dI
	}
	L = fQ
	bV = fR
dJ:
	kK = m.G1
	if bV != 0 {
		goto dK
	}
	fT = 1
dL:
	if fT != 0 {
		goto dM
	}
	U = at
dN:
	kP = m.G1
	if kP != 0 {
		goto dO
	}
	aZ = base.B2i32(U == 0)
dP:
	kQ = m.G1
	if kQ == 0 {
		goto dQ
	}
dR:
	kS = m.G1
	if base.B2i32(kS == 0)|base.B2i32(aY == 1) != 0 {
		goto dS
	}
	dE = U
dT:
	kV = m.G1
	if kV == 0 {
		dF = dE
		goto W
	}
	a0 = dE
I:
	kW = m.G1
	if kW == 0 {
		goto dU
	}
	bW = a0
	bX = al
dV:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(aY == 2) != 0 {
		goto dW
	}
dX:
	kZ = m.G1
	if kZ == 0 {
		goto dY
	}
	bY = bW
dZ:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(aY == 3) != 0 {
		goto d0
	}
	fX = bY
d1:
	dF = fX
W:
	k5 = m.G1
	if k5 == 0 {
		goto d2
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	lf = m.G1
	if lf == 1 {
		h = f
		i = e
		j = y
		k = c
		l = C
		n = bT
		o = s
		p = F
		q = 13
		goto a
	}
	dG = fY
	goto bE
dE:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 16
	kw = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(kw)))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	ky = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	at = kx
	al = kA
	fQ = ky
	fR = kz
	goto dF
j:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = b2
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = b1
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 16
	fY = 0
	goto X
dG:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	aY = kH
	goto dH
dI:
	kJ = m.G0
	fS = kJ - 16
	m.G0 = fS
	L = fS
	bV = base.B2i32(at&1 == 0)
	goto dJ
dK:
	fT = kK
	goto dL
dM:
	kL = m.G1
	fU = 0
	if base.B2i32(kL == fU)|base.B2i32(aY == fU) != 0 {
		goto d3
	}
	dD = at
d4:
	kO = m.G1
	if kO == 0 {
		dF = dD
		goto W
	}
	U = dD
	goto dN
d3:
	m.StepsLeft = b - 1
	kM = Fn3898(m, at, al)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
		bZ = at
		b0 = al
		b1 = bV
		b2 = 0
		goto j
	}
	dD = kM
	goto d4
dO:
	aZ = bV
	goto dP
dQ:
	if aZ != 0 {
		a0 = U
		goto I
	}
	if U&2 != 0 {
		a0 = U
		goto I
	}
	kR = *(*int32)(unsafe.Add(a, uint32(U)))
	if kR&31 != 10 {
		a0 = U
		goto I
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kT = Fn1616(m, U, al)
	a = m.M
	b = m.StepsLeft
	fV = 1
	kU = m.G1
	if kU == fV {
		bZ = U
		b0 = al
		b1 = aZ
		b2 = fV
		goto j
	}
	dE = kT
	goto dT
dU:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	bW = L + 12
	bX = L + 8
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn3863(m, bW, bX)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		bZ = bW
		b0 = bX
		b1 = aZ
		b2 = 2
		goto j
	}
	goto dX
dY:
	k0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bY = k1
	goto dZ
d0:
	fW = 1
	m.StepsLeft = b - 1
	k3 = Fn6295(m, bY, 43, fW, L)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == fW {
		bZ = bY
		b0 = bX
		b1 = aZ
		b2 = 3
		goto j
	}
	fX = k3
	goto d1
d2:
	m.G0 = L + 16
	fY = dF
	goto X
bF:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = s
	b4 = r + 32
	goto bG
bH:
	fZ = 1
	m.StepsLeft = b - 1
	lj = Fn6295(m, au, 43, fZ, b4)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == fZ {
		h = f
		i = e
		j = au
		k = c
		l = C
		n = a1
		o = b4
		p = F
		q = 14
		goto a
	}
	f0 = lj
	goto bI
bJ:
	a2 = b5
	goto bK
bL:
	f2 = ll
	goto bM
bN:
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(g == 15) != 0 {
		goto d5
	}
	dN = F
d6:
	l5 = m.G1
	if l5 == 0 {
		ch = f
		dV = e
		dW = a2
		a4 = dN
		goto bZ
	}
	cb = dN
	goto bO
d5:
	dH = 0
	lo = m.G1
	if lo == 2 {
		goto d7
	}
	av = 3
	b7 = e
	f3 = dH
	dI = dH
d8:
	lx = m.G1
	if lx == 2 {
		goto d9
	}
	dJ = dH
ea:
	lE = m.G1
	f4 = 1
	lF = m.G1
	if lF != 0 {
		goto eb
	}
	b8 = base.B2i32(av&f4 == 0)
ec:
	if b8 != 0 {
		goto ed
	}
	f5 = f4
ee:
	if f5 != 0 {
		goto ef
	}
	aw = av
eg:
	lK = m.G1
	if lK == 0 {
		goto eh
	}
	ax = b8
	dL = dI
ei:
	lL = m.G1
	if lL == 0 {
		goto ej
	}
ek:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(dJ == 1) != 0 {
		goto el
	}
	f8 = ax
em:
	b9 = f8
J:
	lQ = m.G1
	if lQ == 0 {
		goto en
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	l4 = m.G1
	if l4 == 1 {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = a2
		p = F
		q = 15
		goto a
	}
	dN = dM
	goto d6
d7:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 16
	ls = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(b6)))
	lu = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	av = lt
	b7 = lw
	f3 = lu
	dI = lv
	goto d8
Y:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = gc
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 4
	lW = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = f9
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = gb
	lX = m.G2
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = lZ + 16
	dM = 0
	goto K
d9:
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA - 4
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	dJ = lD
	goto ea
eb:
	b8 = f3
	goto ec
ed:
	f5 = lE
	goto ee
ef:
	lG = m.G1
	f6 = 0
	if base.B2i32(lG == f6)|base.B2i32(dJ == f6) != 0 {
		goto eo
	}
	dK = av
ep:
	lJ = m.G1
	if lJ == 0 {
		goto eq
	}
	aw = dK
	goto eg
eo:
	m.StepsLeft = b - 1
	lH = Fn3892(m, av, b7, 47)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		f9 = av
		ga = b8
		gb = dI
		gc = 0
		goto Y
	}
	dK = lH
	goto ep
eq:
	dM = dK
	goto K
eh:
	ax = 2
	dL = base.B2i32(aw == 0)
	goto ei
ej:
	if dL != 0 {
		b9 = ax
		goto J
	}
	if aw&2 != 0 {
		b9 = ax
		goto J
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if lM&31 != 10 {
		b9 = ax
		goto J
	}
	goto ek
el:
	m.StepsLeft = b - 1
	lO = Fn1625(m, aw, b7)
	a = m.M
	b = m.StepsLeft
	f7 = 1
	lP = m.G1
	if lP == f7 {
		f9 = aw
		ga = ax
		gb = dL
		gc = f7
		goto Y
	}
	f8 = lO
	goto em
en:
	dM = b9
	goto K
bP:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c
	ay = r + 16
	goto bQ
bR:
	gd = 1
	m.StepsLeft = b - 1
	l8 = Fn6295(m, e, 45, gd, ay)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == gd {
		h = f
		i = e
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = cb
		q = 16
		goto a
	}
	a3 = l8
	goto bS
bT:
	dO = 0
	mb = m.G1
	if mb == 2 {
		goto er
	}
	az = 3
	cd = a3
	ge = dO
	dP = dO
es:
	mk = m.G1
	if mk == 2 {
		goto et
	}
	dQ = dO
eu:
	mr = m.G1
	gf = 1
	ms = m.G1
	if ms != 0 {
		goto ev
	}
	ce = base.B2i32(az&gf == 0)
ew:
	if ce != 0 {
		goto ex
	}
	gg = gf
ey:
	if gg != 0 {
		goto ez
	}
	aA = az
eA:
	mx = m.G1
	if mx == 0 {
		goto eB
	}
	aB = ce
	dS = dP
eC:
	my = m.G1
	if my == 0 {
		goto eD
	}
eE:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(dQ == 1) != 0 {
		goto eF
	}
	gj = aB
eG:
	cf = gj
L:
	mD = m.G1
	if mD == 0 {
		goto eH
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mN = m.G1
	if mN == 1 {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = cb
		q = 17
		goto a
	}
	dU = dT
	goto bU
er:
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me - 16
	mf = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = *(*int32)(unsafe.Add(a, uint32(cc)))
	mh = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	mj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	az = mg
	cd = mj
	ge = mh
	dP = mi
	goto es
Z:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = gn
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = gk
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = gl
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = gm
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 16
	dT = 0
	goto M
et:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	dQ = mq
	goto eu
ev:
	ce = ge
	goto ew
ex:
	gg = mr
	goto ey
ez:
	mt = m.G1
	gh = 0
	if base.B2i32(mt == gh)|base.B2i32(dQ == gh) != 0 {
		goto eI
	}
	dR = az
eJ:
	mw = m.G1
	if mw == 0 {
		goto eK
	}
	aA = dR
	goto eA
eI:
	m.StepsLeft = b - 1
	mu = Fn3892(m, az, cd, 47)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		gk = az
		gl = ce
		gm = dP
		gn = 0
		goto Z
	}
	dR = mu
	goto eJ
eK:
	dT = dR
	goto M
eB:
	aB = 2
	dS = base.B2i32(aA == 0)
	goto eC
eD:
	if dS != 0 {
		cf = aB
		goto L
	}
	if aA&2 != 0 {
		cf = aB
		goto L
	}
	mz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if mz&31 != 10 {
		cf = aB
		goto L
	}
	goto eE
eF:
	m.StepsLeft = b - 1
	mB = Fn1625(m, aA, cd)
	a = m.M
	b = m.StepsLeft
	gi = 1
	mC = m.G1
	if mC == gi {
		gk = aA
		gl = aB
		gm = dS
		gn = gi
		goto Z
	}
	gj = mB
	goto eG
eH:
	dT = cf
	goto M
bV:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto bW
bX:
	gp = 1
	m.StepsLeft = b - 1
	mQ = Fn6295(m, f, 45, gp, r)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == gp {
		h = f
		i = a3
		j = N
		k = c
		l = C
		n = Y
		o = ay
		p = dU
		q = 18
		goto a
	}
	gq = mQ
	goto bY
b0:
	dX = 0
	mT = m.G1
	if mT == 2 {
		goto eL
	}
	aC = 3
	cj = ch
	gr = dX
	dY = dX
eM:
	m2 = m.G1
	if m2 == 2 {
		goto eN
	}
	dZ = dX
eO:
	m9 = m.G1
	gs = 1
	na = m.G1
	if na != 0 {
		goto eP
	}
	ck = base.B2i32(aC&gs == 0)
eQ:
	if ck != 0 {
		goto eR
	}
	gt = gs
eS:
	if gt != 0 {
		goto eT
	}
	aD = aC
eU:
	nf = m.G1
	if nf == 0 {
		goto eV
	}
	aE = ck
	d1 = dY
eW:
	ng = m.G1
	if ng == 0 {
		goto eX
	}
eY:
	ni = m.G1
	if base.B2i32(ni == 0)|base.B2i32(dZ == 1) != 0 {
		goto eZ
	}
	gw = aE
e0:
	cl = gw
N:
	nl = m.G1
	if nl == 0 {
		goto e1
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	nv = m.G1
	if nv == 1 {
		h = ch
		i = dV
		j = N
		k = c
		l = C
		n = Y
		o = dW
		p = a4
		q = 19
		goto a
	}
	d3 = d2
	goto b1
eL:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 16
	mX = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, uint32(ci)))
	mZ = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	aC = mY
	cj = m1
	gr = mZ
	dY = m0
	goto eM
aa:
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nn))) = gA
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 4
	nr = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = gy
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = gz
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 16
	d2 = 0
	goto O
eN:
	m3 = m.G2
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m3))) = m5 - 4
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	dZ = m8
	goto eO
eP:
	ck = gr
	goto eQ
eR:
	gt = m9
	goto eS
eT:
	nb = m.G1
	gu = 0
	if base.B2i32(nb == gu)|base.B2i32(dZ == gu) != 0 {
		goto e2
	}
	d0 = aC
e3:
	ne = m.G1
	if ne == 0 {
		goto e4
	}
	aD = d0
	goto eU
e2:
	m.StepsLeft = b - 1
	nc = Fn3892(m, aC, cj, 47)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		gx = aC
		gy = ck
		gz = dY
		gA = 0
		goto aa
	}
	d0 = nc
	goto e3
e4:
	d2 = d0
	goto O
eV:
	aE = 2
	d1 = base.B2i32(aD == 0)
	goto eW
eX:
	if d1 != 0 {
		cl = aE
		goto N
	}
	if aD&2 != 0 {
		cl = aE
		goto N
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nh&31 != 10 {
		cl = aE
		goto N
	}
	goto eY
eZ:
	m.StepsLeft = b - 1
	nj = Fn1625(m, aD, cj)
	a = m.M
	b = m.StepsLeft
	gv = 1
	nk = m.G1
	if nk == gv {
		gx = aD
		gy = aE
		gz = d1
		gA = gv
		goto aa
	}
	gw = nj
	goto e0
e1:
	d2 = cl
	goto O
b2:
	c0 = a4
	c1 = d3
	c2 = N
	c3 = c
	c4 = C
	c5 = t
	c6 = C
	c7 = N
	c8 = u
	c9 = a4
	f = c0
	e = c1
	eJ = c2
	eK = c3
	aL = c4
	w = c5
	t = c6
	u = c7
	s = c8
	I = c9
	goto al
b3:
	d4 = d
	cp = t - 1
	goto b4
b5:
	switch cp {
	case 0:
		goto e5
	default:
	case 2:
		z = d4
		af = cp
		goto d
	}
P:
	d5 = t
	Z = d - 1
	goto b6
e5:
	gB = 1
	nz = base.B2i32(B == 0)
	if B == 0 {
		z = gB
		af = nz
		goto d
	}
	if d == 0 {
		goto P
	}
	if d&2 != 0 {
		goto P
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	nA = base.B2i32(gC&31 == 10)
	if gC&31 == 10 {
		z = gB
		af = nA
		goto d
	}
	goto P
b7:
	switch Z {
	case 0:
		goto e6
	default:
	case 2:
		z = d5
		af = Z
		goto d
	}
	nD = base.B2i32(B == 0)
	if B == 0 {
		a5 = nD
		a6 = Z
		goto k
	}
	nE = base.B2i32(d == 0)
	if d == 0 {
		cr = nE
		a7 = Z
		goto x
	}
	gH = d & 2
	if gH != 0 {
		cr = gH
		a7 = Z
		goto x
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	gJ = base.B2i32(gI&31 != 10)
	if gI&31 != 10 {
		cr = gJ
		a7 = Z
		goto x
	}
	a5 = gJ
	a6 = Z
k:
	d6 = a5
	cq = a6
	goto b8
e6:
	aF = 1
	gD = t & aF
	if gD != 0 {
		z = aF
		af = gD
		goto d
	}
	nC = base.B2i32(t == 0)
	if t == 0 {
		a5 = aF
		a6 = nC
		goto k
	}
	gE = t & 2
	if gE != 0 {
		a5 = aF
		a6 = gE
		goto k
	}
	gF = *(*int32)(unsafe.Add(a, uint32(t)))
	gG = base.B2i32(gF&31 != 10)
	if gF&31 != 10 {
		a5 = aF
		a6 = gG
		goto k
	}
	z = aF
	af = gG
	goto d
b9:
	m.StepsLeft = b - 1
	nG = Fn3893(m, d, t)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		h = d6
		i = cq
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 20
		goto a
	}
	d7 = nG
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(r)+160)) = t
	cs = r + 160
	goto cc
cd:
	gK = 1
	m.StepsLeft = b - 1
	nL = Fn6295(m, d, 42, gK, cs)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == gK {
		h = cs
		i = a7
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 21
		goto a
	}
	gL = nL
	goto ce
cf:
	ct = af
	goto cg
ch:
	if ct != 0 {
		bb = z
		cH = ct
		goto y
	}
	gM = base.B2i32(z != 1)
	if gM != 0 {
		d8 = z & 1
		goto ci
	}
	bb = D
	cH = gM
	goto y
cj:
	nQ = base.B2i32(z == 0)
	if z == 0 {
		aH = z
		cF = nQ
		goto z
	}
	gN = z & 2
	if gN != 0 {
		aH = z
		cF = gN
		goto z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(z)))
	gP = base.B2i32(gO&31 != 10)
	if gO&31 != 10 {
		aH = z
		cF = gP
		goto z
	}
	cu = gP
	goto ck
cl:
	d9 = 0
	nS = m.G1
	if nS == 2 {
		goto e7
	}
	aG = z
	am = D
	gQ = d9
	gR = d9
e8:
	n1 = m.G1
	if n1 == 2 {
		goto e9
	}
	a8 = d9
fa:
	n8 = m.G1
	if n8 == 0 {
		goto fb
	}
	Q = gQ
	cw = gR
fc:
	oa = m.G1
	if cw != 0 {
		goto fd
	}
	gT = 1
fe:
	if gT != 0 {
		goto ff
	}
	V = aG
fg:
	of = m.G1
	if of != 0 {
		goto fh
	}
	a9 = base.B2i32(V == 0)
fi:
	og = m.G1
	if og == 0 {
		goto fj
	}
fk:
	oi = m.G1
	if base.B2i32(oi == 0)|base.B2i32(a8 == 1) != 0 {
		goto fl
	}
	eb = V
fm:
	ol = m.G1
	if ol == 0 {
		ec = eb
		goto ab
	}
	ba = eb
Q:
	om = m.G1
	if om == 0 {
		goto fn
	}
	cx = ba
	cy = am
fo:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(a8 == 2) != 0 {
		goto fp
	}
fq:
	op = m.G1
	if op == 0 {
		goto fr
	}
	cz = cx
fs:
	os = m.G1
	if base.B2i32(os == 0)|base.B2i32(a8 == 3) != 0 {
		goto ft
	}
	gX = cz
fu:
	ec = gX
ab:
	ov = m.G1
	if ov == 0 {
		goto fv
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	oF = m.G1
	if oF == 1 {
		h = z
		i = cu
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 22
		goto a
	}
	ed = gY
	goto cm
e7:
	nT = m.G2
	nU = m.G2
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	*(*int32)(unsafe.Add(a, uint32(nT))) = nV - 16
	nW = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = *(*int32)(unsafe.Add(a, uint32(cv)))
	nY = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	aG = nX
	am = n0
	gQ = nY
	gR = nZ
	goto e8
l:
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = cD
	oy = m.G2
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = oA + 4
	oB = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cA
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = cC
	oC = m.G2
	oD = m.G2
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = oE + 16
	gY = 0
	goto ac
e9:
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 - 4
	n5 = m.G2
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	a8 = n7
	goto fa
fb:
	n9 = m.G0
	gS = n9 - 16
	m.G0 = gS
	Q = gS
	cw = base.B2i32(aG&1 == 0)
	goto fc
fd:
	gT = oa
	goto fe
ff:
	ob = m.G1
	gU = 0
	if base.B2i32(ob == gU)|base.B2i32(a8 == gU) != 0 {
		goto fw
	}
	ea = aG
fx:
	oe = m.G1
	if oe == 0 {
		ec = ea
		goto ab
	}
	V = ea
	goto fg
fw:
	m.StepsLeft = b - 1
	oc = Fn3898(m, aG, am)
	a = m.M
	b = m.StepsLeft
	od = m.G1
	if od == 1 {
		cA = aG
		cB = am
		cC = cw
		cD = 0
		goto l
	}
	ea = oc
	goto fx
fh:
	a9 = cw
	goto fi
fj:
	if a9 != 0 {
		ba = V
		goto Q
	}
	if V&2 != 0 {
		ba = V
		goto Q
	}
	oh = *(*int32)(unsafe.Add(a, uint32(V)))
	if oh&31 != 10 {
		ba = V
		goto Q
	}
	goto fk
fl:
	m.StepsLeft = b - 1
	oj = Fn1616(m, V, am)
	a = m.M
	b = m.StepsLeft
	gV = 1
	ok = m.G1
	if ok == gV {
		cA = V
		cB = am
		cC = a9
		cD = gV
		goto l
	}
	eb = oj
	goto fm
fn:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = am
	cx = Q + 12
	cy = Q + 8
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn3863(m, cx, cy)
	a = m.M
	b = m.StepsLeft
	oo = m.G1
	if oo == 1 {
		cA = cx
		cB = cy
		cC = a9
		cD = 2
		goto l
	}
	goto fq
fr:
	oq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = oq
	or = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cz = or
	goto fs
ft:
	gW = 1
	m.StepsLeft = b - 1
	ot = Fn6295(m, cz, 43, gW, Q)
	a = m.M
	b = m.StepsLeft
	ou = m.G1
	if ou == gW {
		cA = cz
		cB = cy
		cC = a9
		cD = 3
		goto l
	}
	gX = ot
	goto fu
fv:
	m.G0 = Q + 16
	gY = ec
	goto ac
cn:
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = D
	cG = r + 144
	goto co
cp:
	gZ = 1
	m.StepsLeft = b - 1
	oJ = Fn6295(m, aH, 43, gZ, cG)
	a = m.M
	b = m.StepsLeft
	oK = m.G1
	if oK == gZ {
		h = aH
		i = cG
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 23
		goto a
	}
	g0 = oJ
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(cY))) = bb
	ee = d
	cI = u - 1
	goto cs
ct:
	switch cI {
	case 0:
		goto fy
	default:
	case 2:
		A = ee
		ag = cI
		goto e
	}
R:
	ef = u
	aa = d - 1
	goto cu
fy:
	g1 = 1
	oN = base.B2i32(B == 0)
	if B == 0 {
		A = g1
		ag = oN
		goto e
	}
	if d == 0 {
		goto R
	}
	if d&2 != 0 {
		goto R
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	oO = base.B2i32(g2&31 == 10)
	if g2&31 == 10 {
		A = g1
		ag = oO
		goto e
	}
	goto R
cv:
	switch aa {
	case 0:
		goto fz
	default:
	case 2:
		A = ef
		ag = aa
		goto e
	}
	oR = base.B2i32(B == 0)
	if B == 0 {
		bc = oR
		bd = aa
		goto m
	}
	oS = base.B2i32(d == 0)
	if d == 0 {
		cK = oS
		be = aa
		goto A
	}
	g7 = d & 2
	if g7 != 0 {
		cK = g7
		be = aa
		goto A
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	g9 = base.B2i32(g8&31 != 10)
	if g8&31 != 10 {
		cK = g9
		be = aa
		goto A
	}
	bc = g9
	bd = aa
m:
	eg = bc
	cJ = bd
	goto cw
fz:
	aI = 1
	g3 = u & aI
	if g3 != 0 {
		A = aI
		ag = g3
		goto e
	}
	oQ = base.B2i32(u == 0)
	if u == 0 {
		bc = aI
		bd = oQ
		goto m
	}
	g4 = u & 2
	if g4 != 0 {
		bc = aI
		bd = g4
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	g6 = base.B2i32(g5&31 != 10)
	if g5&31 != 10 {
		bc = aI
		bd = g6
		goto m
	}
	A = aI
	ag = g6
	goto e
cx:
	m.StepsLeft = b - 1
	oU = Fn3893(m, d, u)
	a = m.M
	b = m.StepsLeft
	oV = m.G1
	if oV == 1 {
		h = eg
		i = cJ
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 24
		goto a
	}
	eh = oU
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(r)+128)) = u
	cL = r + 128
	goto cA
cB:
	ha = 1
	m.StepsLeft = b - 1
	oZ = Fn6295(m, d, 42, ha, cL)
	a = m.M
	b = m.StepsLeft
	o0 = m.G1
	if o0 == ha {
		h = cL
		i = be
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 25
		goto a
	}
	hb = oZ
	goto cC
cD:
	ei = ag
	goto cE
cF:
	if ei != 0 {
		cX = A
		goto B
	}
	if A != 1 {
		ej = A & 1
		goto cG
	}
	cX = E
	goto B
cH:
	o4 = base.B2i32(A == 0)
	if A == 0 {
		aK = A
		cW = o4
		goto C
	}
	hc = A & 2
	if hc != 0 {
		aK = A
		cW = hc
		goto C
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)))
	he = base.B2i32(hd&31 != 10)
	if hd&31 != 10 {
		aK = A
		cW = he
		goto C
	}
	ek = he
	goto cI
cJ:
	el = 0
	o6 = m.G1
	if o6 == 2 {
		goto fA
	}
	aJ = A
	an = E
	hf = el
	hg = el
fB:
	pf = m.G1
	if pf == 2 {
		goto fC
	}
	bf = el
fD:
	pm = m.G1
	if pm == 0 {
		goto fE
	}
	R = hf
	cN = hg
fF:
	po = m.G1
	if cN != 0 {
		goto fG
	}
	hi = 1
fH:
	if hi != 0 {
		goto fI
	}
	W = aJ
fJ:
	pt = m.G1
	if pt != 0 {
		goto fK
	}
	bg = base.B2i32(W == 0)
fL:
	pu = m.G1
	if pu == 0 {
		goto fM
	}
fN:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(bf == 1) != 0 {
		goto fO
	}
	en = W
fP:
	pz = m.G1
	if pz == 0 {
		eo = en
		goto ad
	}
	bh = en
S:
	pA = m.G1
	if pA == 0 {
		goto fQ
	}
	cO = bh
	cP = an
fR:
	pB = m.G1
	if base.B2i32(pB == 0)|base.B2i32(bf == 2) != 0 {
		goto fS
	}
fT:
	pD = m.G1
	if pD == 0 {
		goto fU
	}
	cQ = cO
fV:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(bf == 3) != 0 {
		goto fW
	}
	hm = cQ
fX:
	eo = hm
ad:
	pJ = m.G1
	if pJ == 0 {
		goto fY
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	pT = m.G1
	if pT == 1 {
		h = A
		i = ek
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 26
		goto a
	}
	ep = hn
	goto cK
fA:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 16
	pa = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(cM)))
	pc = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	pd = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	pe = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aJ = pb
	an = pe
	hf = pc
	hg = pd
	goto fB
n:
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = cU
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO + 4
	pP = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cR
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = cT
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 16
	hn = 0
	goto ae
fC:
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi - 4
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	bf = pl
	goto fD
fE:
	pn = m.G0
	hh = pn - 16
	m.G0 = hh
	R = hh
	cN = base.B2i32(aJ&1 == 0)
	goto fF
fG:
	hi = po
	goto fH
fI:
	pp = m.G1
	hj = 0
	if base.B2i32(pp == hj)|base.B2i32(bf == hj) != 0 {
		goto fZ
	}
	em = aJ
f0:
	ps = m.G1
	if ps == 0 {
		eo = em
		goto ad
	}
	W = em
	goto fJ
fZ:
	m.StepsLeft = b - 1
	pq = Fn3898(m, aJ, an)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		cR = aJ
		cS = an
		cT = cN
		cU = 0
		goto n
	}
	em = pq
	goto f0
fK:
	bg = cN
	goto fL
fM:
	if bg != 0 {
		bh = W
		goto S
	}
	if W&2 != 0 {
		bh = W
		goto S
	}
	pv = *(*int32)(unsafe.Add(a, uint32(W)))
	if pv&31 != 10 {
		bh = W
		goto S
	}
	goto fN
fO:
	m.StepsLeft = b - 1
	px = Fn1616(m, W, an)
	a = m.M
	b = m.StepsLeft
	hk = 1
	py = m.G1
	if py == hk {
		cR = W
		cS = an
		cT = bg
		cU = hk
		goto n
	}
	en = px
	goto fP
fQ:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = an
	cO = R + 12
	cP = R + 8
	goto fR
fS:
	m.StepsLeft = b - 1
	Fn3863(m, cO, cP)
	a = m.M
	b = m.StepsLeft
	pC = m.G1
	if pC == 1 {
		cR = cO
		cS = cP
		cT = bg
		cU = 2
		goto n
	}
	goto fT
fU:
	pE = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cQ = pF
	goto fV
fW:
	hl = 1
	m.StepsLeft = b - 1
	pH = Fn6295(m, cQ, 43, hl, R)
	a = m.M
	b = m.StepsLeft
	pI = m.G1
	if pI == hl {
		cR = cQ
		cS = cP
		cT = bg
		cU = 3
		goto n
	}
	hm = pH
	goto fX
fY:
	m.G0 = R + 16
	hn = eo
	goto ae
cL:
	*(*int32)(unsafe.Add(a, uint32(r)+112)) = E
	eq = r + 112
	goto cM
cN:
	ho = 1
	m.StepsLeft = b - 1
	pX = Fn6295(m, aK, 43, ho, eq)
	a = m.M
	b = m.StepsLeft
	pY = m.G1
	if pY == ho {
		h = aK
		i = eq
		j = B
		k = d
		l = O
		n = D
		o = E
		p = P
		q = 27
		goto a
	}
	hp = pX
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cX
	m.G0 = r + 192
	goto cQ
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ez, eA, eB, eC, eD, e, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, a7, g int32
	var a8, c, k, cz, aB, cA, a9, cB, cC, cD, cE, cF, aS, aC, cG, aD int32
	var aE, aT, cH, aF, ba, e1, e2, e3, e4, e5, e6, e7, j, e8, e9, cI int32
	var cJ, cK, aU, bL, bM, h, P, l, I, fa, fb, cL, cM, cN, cO, fc int32
	var bN, d, aG, bb, aV, fd, fe, ff, bc, fg, cP, fh, fi, cQ, fj, fk int32
	var cR, ac, aW, fl, fm, bd, fn, cS, fo, fp, cT, fq, cU, be, fr, fs int32
	var bf, aH, aX, ft, fu, fv, bO, fw, bP, bQ, bR, bg, L, bS, bT, F int32
	var fx, cV, ad, al, am, an, cW, bU, bV, aI, cX, ae, V, fy, fz, bW int32
	var Q, fA, fB, fC, bh, fD, fE, fF, cY, fG, fH, cZ, W, aY, fI, fJ int32
	var bi, fK, c0, fL, fM, fN, c1, bj, fO, bX, aJ, fP, fQ, c2, c3, fR int32
	var c4, c5, bY, bk, aK, fS, c6, fT, bl, fU, fV, fW, bm, fX, c7, c8 int32
	var c9, da, bZ, b0, b1, fY, db, dc, dd, de, df, b2, dg, dh, di, dj int32
	var dk, dl, dm, fZ, G, dn, bn, n, J, bo, ao, aL, af, K, ag, f0 int32
	var b3, f1, bp, do, b4, dp, dq, f2, bq, br, R, S, N, f3, f4, f5 int32
	var bs, f6, f7, f8, dr, f9, ga, ds, dt, aZ, ah, gb, gc, bt, gd, du int32
	var ge, gf, gg, dv, b5, gh, dw, gi, bu, aM, gj, gk, gl, b6, gm, bv int32
	var gn, gp, gq, ap, gr, dx, b7, dy, dz, gs, dA, b8, bw, ai, a0, gt int32
	var gu, gv, bx, gw, gx, gy, dB, gz, gA, dC, a1, aN, gB, gC, by, gD int32
	var dD, gE, gF, gG, dE, b9, gH, dF, gI, dG, dH, dI, dJ, dK, dL, dM int32
	var aq, ar, as, O, H, at, au, av, gJ, aw, X, ax, aO, dN, Y, dO int32
	var bz, bA, aP, Z, gK, dP, gL, ca, dQ, dR, dS, T, dT, dU, cb, cc int32
	var aj, U, gM, gN, cd, gO, gP, gQ, bB, gR, gS, gT, dV, gU, gV, dW int32
	var ak, a2, gW, gX, bC, gY, dX, gZ, g0, g1, dY, aQ, g2, g3, bD, g4 int32
	var g5, g6, ce, g7, dZ, d0, g8, cf, d1, bE, d2, d3, d4, d5, d6, d7 int32
	var d8, ay, cg, g9, d9, ea, eb, ec, ed, ha, ee, ch, ci, a3, bF, cj int32
	var ck, cl, aa, cm, az, hb, ef, cn, hc, hd, eg, bG, he, co, hf, eh int32
	var ei, hg, ej, hh, ek, el, a4, cp, hi, cq, cr, hj, hk, hl, em, hm int32
	var aA, aR, hn, a5, a6, ho, en, eo, hp, ep, bH, bI, hq, hr, hs, cs int32
	var eq, ct, er, es, et, ht, eu, cu, ev, hu, ew, hv, ex, cv, cw, hw int32
	var bJ, bK, hx, ey, cx, cy, hy, ab, hz, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, hA, hB, hC, hD, hE, hF int32
	var f, hG, hH, hI int32
	i = 0
	ez = m.G1
	if ez == 2 {
		goto m
	}
	a7 = l0
	g = l1
	a8 = l2
	c = l3
	k = l4
	cz = i
	aB = i
	cA = i
	a9 = i
	cB = i
	cC = i
	cD = i
	cE = i
	cF = i
	aS = i
	aC = i
	cG = i
	aD = i
	aE = i
	aT = i
	cH = i
	aF = i
	ba = i
n:
	e1 = m.G1
	if e1 == 2 {
		goto o
	}
	j = i
p:
	e8 = m.G1
	if e8 == 0 {
		goto q
	}
	bL = a7
	bM = cz
	h = cC
	P = cE
	l = cF
	I = cG
r:
	fa = m.G1
	if fa == 0 {
		goto s
	}
	bN = bL
	d = cA
	aG = cB
	bb = cD
	aV = cH
t:
	fd = m.G1
	if fd == 0 {
		goto u
	}
	bc = bN
v:
	fg = m.G1
	cP = 0
	if base.B2i32(fg == cP)|base.B2i32(j == cP) != 0 {
		goto w
	}
	cQ = bc
x:
	fj = m.G1
	if fj == 0 {
		goto y
	}
	cR = bb
z:
	ac = cQ
	aW = cR
A:
	fl = m.G1
	if fl == 0 {
		goto B
	}
	bd = bM
C:
	fn = m.G1
	if bd != 0 {
		goto D
	}
	cS = 1
E:
	if cS != 0 {
		goto F
	}
	be = aW
G:
	fr = m.G1
	if fr == 0 {
		goto H
	}
	bf = bd
	aH = a9
	aX = ba
I:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	bO = bf
K:
	fw = m.G1
	if fw == 0 {
		goto L
	}
	bg = bO
	L = be
	bS = aS
	bT = aT
	F = aX
M:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	cV = bS
	ad = aC
	al = aD
	am = aE
	an = aF
O:
	cW = ac
	bU = bg
	bV = aB
	aI = aH
	cX = aG
	ae = cV
	V = bT
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = m.G1
	if fy == 0 {
		goto Q
	}
	bW = cW
	Q = cX
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	bh = bW
T:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 3) != 0 {
		goto U
	}
	cY = bh
V:
	fG = m.G1
	if fG != 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	cZ = fH
X:
	W = cY
	aY = cZ
Y:
	fI = m.G1
	if fI == 0 {
		goto Z
	}
	bi = bU
aa:
	fK = m.G1
	if bi != 0 {
		goto ab
	}
	c0 = 1
ac:
	if c0 != 0 {
		goto ad
	}
	bj = aY
ae:
	fO = m.G1
	if fO == 0 {
		goto af
	}
	bY = bi
	bk = bj
	aK = aI
ag:
	fS = m.G1
	if fS == 0 {
		goto ah
	}
	bl = bY
ai:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(j == 5) != 0 {
		goto aj
	}
	bm = bk
ak:
	fX = m.G1
	if fX != 0 {
		goto al
	}
	if bm != 0 {
		goto am
	}
	c7 = -215
an:
	c8 = c7
	c9 = base.B2i32(bm != 0)
ao:
	da = bl
	bZ = bm
	b0 = c8
	b1 = c9
ap:
	fY = m.G1
	if fY == 0 {
		goto aq
	}
	dc = da
ar:
	dd = W
	de = dc
	df = bZ
	b2 = aK
	dg = Q
	dh = b0
	di = ad
	dj = al
	dk = am
	dl = b1
	dm = an
as:
	fZ = m.G1
	if fZ == 0 {
		goto at
	}
au:
	G = dd
	dn = de
	bn = df
	n = b2
	J = dg
	bo = dh
	ao = di
	aL = dj
	af = dk
	K = dl
	ag = dm
av:
	f0 = m.G1
	if f0 != 0 {
		goto aw
	}
	b3 = base.B2i32(bo == 0)
ax:
	f1 = m.G1
	if f1 == 0 {
		goto ay
	}
	bq = b3
	br = bn
	R = P
	S = bo
	N = aL
az:
	f3 = m.G1
	if f3 == 0 {
		goto aA
	}
	bs = bq
aB:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(j == 6) != 0 {
		goto aC
	}
	dr = ao
aD:
	f9 = m.G1
	if f9 == 0 {
		goto aE
	}
	ds = br
aF:
	dt = bs
	aZ = ds
	ah = dr
aG:
	gb = m.G1
	if gb == 0 {
		goto aH
	}
	bt = dt
aI:
	gd = m.G1
	if bt != 0 {
		goto aJ
	}
	du = 1
aK:
	if du != 0 {
		goto aL
	}
	b5 = aZ
aM:
	gh = m.G1
	if gh == 0 {
		goto aN
	}
	bu = bt
	aM = b5
aO:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 8) != 0 {
		goto aP
	}
	b6 = bu
aQ:
	gm = m.G1
	if gm == 0 {
		goto aR
	}
	bv = b6
aS:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(j == 9) != 0 {
		goto aT
	}
	ap = aM
aU:
	gr = m.G1
	if gr == 0 {
		goto aV
	}
	b8 = G
	bw = bv
	ai = n
	a0 = ah
aW:
	gt = m.G1
	if gt == 0 {
		goto aX
	}
	bx = b8
aY:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(j == 10) != 0 {
		goto aZ
	}
	dB = ap
a0:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	dC = bx
a2:
	a1 = dC
	aN = dB
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	by = bw
a5:
	gD = m.G1
	if by != 0 {
		goto a6
	}
	dD = 1
a7:
	if dD != 0 {
		goto a8
	}
	b9 = a1
a9:
	gH = m.G1
	if gH == 0 {
		goto ba
	}
	dI = b9
	dJ = by
	dK = ai
	dL = R
	dM = S
bb:
	aq = dI
	ar = dJ
	as = aN
	O = dK
	H = dL
	at = dM
	au = a0
	av = N
c:
	gJ = m.G1
	if gJ == 0 {
		goto bc
	}
	aw = au
	X = av
	ax = af
	aO = ag
bd:
	dN = aq
	Y = ar
	dO = as
	bz = J
	bA = h
	aP = L
	Z = at
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = m.G1
	if gK == 0 {
		goto bf
	}
	dS = dN
	T = dO
	dT = bA
bg:
	dU = dS
	cb = Y
	cc = bz
	aj = dT
	U = aP
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = m.G1
	if gM == 0 {
		goto bi
	}
	cd = dU
bj:
	gO = m.G1
	if gO == 0 {
		goto bk
	}
	bB = cd
bl:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(j == 12) != 0 {
		goto bm
	}
	dV = bB
bn:
	gU = m.G1
	if gU != 0 {
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aw)))
	dW = gV
bp:
	ak = dV
	a2 = dW
bq:
	gW = m.G1
	if gW == 0 {
		goto br
	}
	bC = cb
bs:
	gY = m.G1
	if bC != 0 {
		goto bt
	}
	dX = 1
bu:
	if dX != 0 {
		goto bv
	}
	aQ = a2
bw:
	g2 = m.G1
	if g2 == 0 {
		goto bx
	}
	bD = bC
by:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 14) != 0 {
		goto bz
	}
	ce = bD
bA:
	g7 = m.G1
	if g7 == 0 {
		goto bB
	}
	d7 = ak
	d8 = ce
	ay = aj
	cg = U
bC:
	g9 = m.G1
	if g9 == 0 {
		goto bD
	}
	eb = d7
	ec = d8
	ed = Z
bE:
	ha = m.G1
	if ha != 0 {
		goto bF
	}
	ee = ay * F
bG:
	ch = c
	ci = ec
	a3 = T
	bF = O
	cj = aQ
	ck = ay
	cl = cg
	aa = H
	cm = ed
	az = ee
g:
	hb = m.G1
	if hb == 0 {
		goto bH
	}
	cn = ch
bI:
	hc = m.G1
	if hc == 0 {
		goto bJ
	}
	a4 = az
	cp = cn
bK:
	hi = m.G1
	if hi == 0 {
		goto bL
	}
	cq = cp
	cr = ci
bM:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(j == 15) != 0 {
		goto bN
	}
	em = a4
bO:
	hm = m.G1
	if hm == 0 {
		goto bP
	}
	a5 = em
	a6 = X
d:
	ho = m.G1
	if ho == 0 {
		goto bQ
	}
	en = a5
	eo = a6
bR:
	hp = m.G1
	if hp != 0 {
		goto bS
	}
	ep = en + 16
bT:
	bH = eo
	bI = ep
bU:
	hq = m.G1
	if hq == 0 {
		goto bV
	}
	ex = aa
bW:
	cv = g
	cw = ex
h:
	hw = m.G1
	if hw == 0 {
		goto bX
	}
	bJ = cv
	bK = cw
f:
	hx = m.G1
	if hx != 0 {
		goto bY
	}
	ey = -200
bZ:
	cx = bJ
	cy = ey
i:
	hy = m.G1
	if hy == 0 {
		goto b0
	}
b1:
	ab = cy
b:
	hz = m.G1
	if hz == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 92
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
	eR = *(*int32)(unsafe.Add(a, uint32(e)+56))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+60))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+64))
	eU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eV = *(*int32)(unsafe.Add(a, uint32(e)+72))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+76))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+80))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+88))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = eE
	g = e0
	a8 = eF
	c = eG
	k = eH
	cz = eI
	aB = eK
	cA = eJ
	a9 = eL
	cB = eN
	cC = eM
	cD = eO
	cE = eP
	cF = eQ
	aS = eR
	aC = eS
	cG = eT
	aD = eU
	aE = eV
	aT = eW
	cH = eX
	aF = eY
	ba = eZ
	goto n
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = D
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 92
	m.StepsLeft = b
	return 0
o:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	j = e7
	goto p
q:
	e9 = m.G0
	cI = e9 - 16
	m.G0 = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	cK = a7 - 39
	switch cK {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto b5
	case 21:
		aU = 62
		goto e
	default:
	}
	if a7 == 123 {
		goto b6
	}
b5:
	aU = 0
e:
	bL = base.B2i32(uint32(c) <= uint32(cJ))
	bM = cK
	h = aU
	P = -214
	l = cI
	I = cJ
	goto r
b6:
	aU = 125
	goto e
b4:
	aU = 41
	goto e
b3:
	aU = 39
	goto e
s:
	if bL != 0 {
		cx = g
		cy = P
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cL = 1
	cM = 8
	cN = *(*int32)(unsafe.Add(a, uint32(k+cM)))
	cO = cN + cM
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	bN = base.B2i32(fc != cL)
	d = cN
	aG = cO
	bb = cL
	aV = fb
	goto t
u:
	if bN != 0 {
		ff = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bc = ff
		goto v
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ac = fe
	aW = bb
	goto A
w:
	m.StepsLeft = b - 1
	fh = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		o = bc
		p = c
		q = bM
		r = aB
		s = a9
		t = aG
		u = h
		v = bb
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = 0
		goto a
	}
	cQ = fh
	goto x
y:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	cR = fk
	goto z
B:
	fm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bd = base.B2i32(aW == fm)
	goto C
D:
	cS = fn
	goto E
F:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 1) != 0 {
		goto b7
	}
	cU = aW
b8:
	be = cU
	goto G
b7:
	m.StepsLeft = b - 1
	fp = Fn4948(m, I, c, d)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fq = m.G1
	if fq == cT {
		o = ac
		p = c
		q = bd
		r = aB
		s = a9
		t = aG
		u = h
		v = aW
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = ba
		E = cT
		goto a
	}
	cU = fp
	goto b8
H:
	if ac == h {
		cx = g
		cy = P
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bf = fs
	aH = be + I
	aX = 1
	goto I
J:
	m.StepsLeft = b - 1
	fu = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, ac, 4, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = ac
		p = c
		q = bf
		r = aB
		s = aH
		t = aG
		u = h
		v = be
		w = P
		x = aS
		y = aC
		z = aD
		A = aE
		B = aT
		C = aF
		D = aX
		E = 2
		goto a
	}
	bO = fu
	goto K
L:
	if bO != 0 {
		goto b9
	}
	if ac != 45 {
		bP = 0
		bQ = aX
		bR = I
		goto j
	}
	bP = 2
	bQ = -1
	bR = aH
j:
	bg = base.B2i32(uint32(aH) < uint32(c))
	L = bR
	bS = 0
	bT = bP
	F = bQ
	goto M
b9:
	bP = 1
	bQ = aX
	bR = I
	goto j
N:
	if bg != 0 {
		cV = 0
		ad = d + 8
		al = d + 12
		am = d + 48
		an = d + 20
		goto O
	}
	dd = ac
	de = bg
	df = aB
	b2 = aH
	dg = c
	dh = bS
	di = aC
	dj = aD
	dk = aE
	dl = bT
	dm = aF
	goto as
Q:
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	bW = base.B2i32(fz != 1)
	Q = aI
	goto R
S:
	if bW != 0 {
		fC = *(*int32)(unsafe.Add(a, uint32(an)))
		bh = fC
		goto T
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	W = fB
	aY = 1
	goto Y
U:
	m.StepsLeft = b - 1
	fE = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = bh
		p = c
		q = bU
		r = bV
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 3
		goto a
	}
	cY = fE
	goto V
W:
	cZ = bV
	goto X
Z:
	fJ = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = base.B2i32(aY == fJ)
	goto aa
ab:
	c0 = fK
	goto ac
ad:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 4) != 0 {
		goto ca
	}
	c1 = aY
cb:
	bj = c1
	goto ae
ca:
	m.StepsLeft = b - 1
	fM = Fn4948(m, Q, c, d)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		o = W
		p = c
		q = bi
		r = aY
		s = aI
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 4
		goto a
	}
	c1 = fM
	goto cb
af:
	bX = bj + Q
	if W == h {
		goto cc
	}
	aJ = W - 41
	fP = base.B2i32(4 < uint32(aJ))
	if 4 < uint32(aJ) {
		c5 = fP
		goto k
	}
	fQ = base.B2i32(int32(1)<<(uint(aJ)%32)&21 == 0)
	if int32(1)<<(uint(aJ)%32)&21 == 0 {
		c5 = fQ
		goto k
	}
	c2 = W
	c3 = aJ
cd:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bX
	fR = base.B2i32(V == 2)
	if V == 2 {
		goto ce
	}
	c4 = ae
cf:
	G = c2
	dn = fR
	bn = c3
	n = bX
	J = Q
	bo = c4
	ao = ad
	aL = al
	af = am
	K = V
	ag = an
	goto av
k:
	bY = c5
	bk = aJ
	aK = bX
	goto ag
cc:
	c2 = h
	c3 = bj
	goto cd
ce:
	c4 = -215
	goto cf
ah:
	c6 = 0
	if V == c6 {
		da = bY
		bZ = bk
		b0 = ae
		b1 = c6
		goto ap
	}
	fT = *(*int32)(unsafe.Add(a, uint32(am)))
	bl = fT
	goto ai
aj:
	m.StepsLeft = b - 1
	fV = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, W, 4, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		o = W
		p = c
		q = bl
		r = bk
		s = aK
		t = Q
		u = h
		v = L
		w = P
		x = ae
		y = ad
		z = al
		A = am
		B = V
		C = an
		D = F
		E = 5
		goto a
	}
	bm = fV
	goto ak
al:
	c8 = ae
	c9 = V
	goto ao
am:
	c7 = ae
	goto an
aq:
	db = base.B2i32(uint32(aK) < uint32(c))
	if uint32(aK) < uint32(c) {
		cW = W
		bU = db
		bV = bZ
		aI = aK
		cX = Q
		ae = b0
		V = b1
		goto P
	}
	dc = db
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b2
	goto au
aw:
	b3 = dn
	goto ax
ay:
	if b3 == 0 {
		goto cg
	}
	bp = 0
	if G == h {
		goto ch
	}
	do = -215
	b4 = G - 43
	switch b4 {
	case 0, 2:
		goto ci
	default:
		aq = G
		ar = c
		as = b4
		O = n
		H = bp
		at = do
		au = ao
		av = aL
		goto c
	}
cg:
	aq = G
	ar = J
	as = bn
	O = n
	H = 0
	at = bo
	au = ao
	av = aL
	goto c
ch:
	aq = G
	ar = J
	as = bn
	O = n
	H = bp
	at = 0
	au = ao
	av = aL
	goto c
ci:
	if !(uint32(c) <= uint32(n)) {
		dp = 1
		dq = d + 8
		f2 = *(*int32)(unsafe.Add(a, uint32(dq)))
		bq = base.B2i32(f2 != dp)
		br = dp
		R = bp
		S = do
		N = dq
		goto az
	}
	aq = G
	ar = J
	as = b4
	O = n
	H = bp
	at = -216
	au = ao
	av = aL
	goto c
aA:
	if bq != 0 {
		f5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bs = f5
		goto aB
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dt = bq
	aZ = br
	ah = f4
	goto aG
aC:
	m.StepsLeft = b - 1
	f7 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		o = G
		p = c
		q = bs
		r = br
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ao
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 6
		goto a
	}
	dr = f7
	goto aD
aE:
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	ds = ga
	goto aF
aH:
	gc = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bt = base.B2i32(aZ == gc)
	goto aI
aJ:
	du = gd
	goto aK
aL:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(j == 7) != 0 {
		goto cj
	}
	dv = aZ
ck:
	b5 = dv
	goto aM
cj:
	m.StepsLeft = b - 1
	gf = Fn4948(m, n, c, d)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = G
		p = c
		q = bt
		r = aZ
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 7
		goto a
	}
	dv = gf
	goto ck
aN:
	dw = b5 + n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dw
	gi = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bu = gi
	aM = dw
	goto aO
aP:
	m.StepsLeft = b - 1
	gk = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, ah, 4, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		o = G
		p = c
		q = bu
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 8
		goto a
	}
	b6 = gk
	goto aQ
aR:
	if b6 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
		bv = l + 8
		goto aS
	}
	aq = G
	ar = c
	as = aM
	O = aM
	H = R
	at = S
	au = ah
	av = N
	goto c
aT:
	m.StepsLeft = b - 1
	gp = Fn5009(m, bv, c, d)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		o = G
		p = c
		q = bv
		r = aM
		s = n
		t = J
		u = h
		v = L
		w = R
		x = S
		y = ah
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 9
		goto a
	}
	ap = gp
	goto aU
aV:
	if ap < 0 {
		bJ = g
		bK = R
		goto f
	}
	if G == 45 {
		goto cl
	}
	dx = ap
cm:
	*(*int32)(unsafe.Add(a, uint32(g+36))) = dx
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dy = base.B2i32(uint32(b7) < uint32(c))
	if dy == 0 {
		goto cn
	}
	dz = d + 8
	gs = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = 1
	b8 = dA
	bw = base.B2i32(gs != dA)
	ai = b7
	a0 = dz
	goto aW
cl:
	dx = 0 - ap
	goto cm
cn:
	aq = dy
	ar = c
	as = ap
	O = b7
	H = 1
	at = S
	au = ah
	av = N
	goto c
aX:
	if bw != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(d+20)))
		bx = gv
		goto aY
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a1 = b8
	aN = gu
	goto a3
aZ:
	m.StepsLeft = b - 1
	gx = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		o = bx
		p = c
		q = bw
		r = ap
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 10
		goto a
	}
	dB = gx
	goto a0
a1:
	gA = *(*int32)(unsafe.Add(a, uint32(a0)))
	dC = gA
	goto a2
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	by = base.B2i32(gC == a1)
	goto a5
a6:
	dD = gD
	goto a7
a8:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(j == 11) != 0 {
		goto co
	}
	dE = a1
cp:
	b9 = dE
	goto a9
co:
	m.StepsLeft = b - 1
	gF = Fn4948(m, ai, c, d)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		o = a1
		p = c
		q = by
		r = aN
		s = ai
		t = J
		u = h
		v = L
		w = R
		x = S
		y = a0
		z = N
		A = af
		B = K
		C = ag
		D = F
		E = 11
		goto a
	}
	dE = gF
	goto cp
ba:
	dF = b9 + ai
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF
	gI = base.B2i32(aN == h)
	if aN == h {
		goto cq
	}
	dG = -215
cr:
	if aN == h {
		goto cs
	}
	dH = c
ct:
	dI = gI
	dJ = dH
	dK = dF
	dL = 1
	dM = dG
	goto bb
cq:
	dG = 0
	goto cr
cs:
	dH = J
	goto ct
bc:
	aw = d + 8
	X = d + 12
	ax = d + 48
	aO = d + 20
	goto bd
bf:
	if Z != 0 {
		goto cu
	}
	dP = 0
	if K == dP {
		ch = c
		ci = Y
		a3 = Y
		bF = O
		cj = bz
		ck = bA
		cl = aP
		aa = H
		cm = Z
		az = dP
		goto g
	}
	gL = base.B2i32(uint32(aP) < uint32(Y))
	if uint32(aP) < uint32(Y) {
		goto cv
	}
	ca = c
	dQ = -215
cw:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = ca
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	dR = 0
	ch = ca
	ci = Y
	a3 = dR
	bF = I
	cj = bz
	ck = bA
	cl = aP
	aa = dQ
	cm = Z
	az = dR
	goto g
cv:
	dS = gL
	T = Y
	dT = 0
	goto bg
cu:
	ca = Y
	dQ = Z
	goto cw
bi:
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cd = base.B2i32(gN != 1)
	goto bj
bk:
	if cd != 0 {
		gQ = *(*int32)(unsafe.Add(a, uint32(aO)))
		bB = gQ
		goto bl
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ak = gP
	a2 = 1
	goto bq
bm:
	m.StepsLeft = b - 1
	gS = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		o = bB
		p = c
		q = cb
		r = T
		s = O
		t = cc
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 12
		goto a
	}
	dV = gS
	goto bn
bo:
	dW = cc
	goto bp
br:
	gX = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = base.B2i32(a2 == gX)
	goto bs
bt:
	dX = gY
	goto bu
bv:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(j == 13) != 0 {
		goto cx
	}
	dY = a2
cy:
	aQ = dY
	goto bw
cx:
	m.StepsLeft = b - 1
	g0 = Fn4948(m, U, T, d)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		o = ak
		p = c
		q = bC
		r = T
		s = O
		t = a2
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 13
		goto a
	}
	dY = g0
	goto cy
bx:
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bD = g3
	goto by
bz:
	m.StepsLeft = b - 1
	g5 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, ak, 4, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		o = ak
		p = c
		q = bD
		r = T
		s = O
		t = aQ
		u = aj
		v = U
		w = H
		x = Z
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 14
		goto a
	}
	ce = g5
	goto bA
bB:
	dZ = 0
	d0 = base.B2i32(ce == dZ)
	if d0 == dZ {
		goto cz
	}
	d3 = ak
	d4 = d0
	d5 = aj
	d6 = U
cA:
	d7 = d3
	d8 = d4
	ay = d5
	cg = d6
	goto bC
cz:
	g8 = base.I32_div_u_s(-2147483601-ak, int32(10))
	if uint32(g8) < uint32(aj) {
		bJ = g
		bK = H
		goto f
	}
	cf = aj * 10
	d1 = cf + ak - 48
	bE = aQ + U
	d2 = base.B2i32(uint32(bE) < uint32(T))
	if uint32(bE) < uint32(T) {
		dU = d2
		cb = cf
		cc = aQ
		aj = d1
		U = bE
		goto bh
	}
	d3 = d2
	d4 = cf
	d5 = d1
	d6 = bE
	goto cA
bD:
	if ay < 0 {
		bJ = g
		bK = H
		goto f
	}
	d9 = -215
	ea = base.B2i32(ay == 0)
	if ay == 0 {
		dN = ea
		Y = c
		dO = T
		bz = aQ
		bA = ay
		aP = cg
		Z = d9
		goto be
	}
	eb = ea
	ec = c
	ed = d9
	goto bE
bF:
	ee = eb
	goto bG
bH:
	if aa == 1 {
		goto cB
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = ef
	if aa < ef {
		ab = aa
		goto b
	}
cC:
	cn = base.B2i32(az == 0)
	goto bI
cB:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 1
	goto cC
bJ:
	if cn != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(k+48)))
		ek = *(*int32)(unsafe.Add(a, uint32(hh+68)))
		el = 0
		*(*int32)(unsafe.Add(a, uint32(l)+4)) = el
		a4 = ek
		cp = base.B2i32(ek == el)
		goto bK
	}
	if 0 <= az {
		bG = az
		goto l
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k+60)))
	eg = hd + az + 1
	if 0 < eg {
		bG = eg
		goto l
	}
	ab = -208
	goto b
l:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if he&32 != 0 {
		goto cD
	}
	ej = aa
cE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int32)(unsafe.Add(a, uint32(g+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bG
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	cv = g
	cw = ej
	goto h
cD:
	co = -208
	hf = *(*int32)(unsafe.Add(a, uint32(k+60)))
	if hf < bG {
		ab = co
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if eh != 0 {
		goto cF
	}
	ei = k + 72
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(bG<<2+ei)))
	if hg == 0 {
		ab = co
		goto b
	}
	ej = co
	goto cE
cF:
	ei = eh
	goto cG
bL:
	if cp != 0 {
		a5 = a4
		a6 = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	cq = l + 4
	cr = l + 8
	goto bM
bN:
	m.StepsLeft = b - 1
	hk = Fn5182(m, a4, cr, cq)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		o = a4
		p = cq
		q = cr
		r = a3
		s = bF
		t = cj
		u = ck
		v = cl
		w = aa
		x = cm
		y = aw
		z = X
		A = ax
		B = K
		C = aO
		D = F
		E = 15
		goto a
	}
	em = hk
	goto bO
bP:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aA == 0 {
		a5 = aA
		a6 = X
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	switch aR {
	case 0:
		a5 = aA
		a6 = aR
		goto d
	case 1:
		en = aA
		eo = aR
		goto bR
	default:
	}
	if aR <= 0 {
		a5 = aA
		a6 = aR
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	bH = aR
	bI = hn
	goto bU
bQ:
	*(*int32)(unsafe.Add(a, uint32(k+44))) = a3
	*(*int32)(unsafe.Add(a, uint32(k+40))) = I
	ab = -217
	goto b
bS:
	ep = ax
	goto bT
bV:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	if hr&32 != 0 {
		goto cH
	}
	cu = aa
cI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ev
	if bH != ev {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = 1
	ew = g + 20
	hv = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = hv
	cv = ew
	cw = cu
	goto h
cH:
	hs = *(*int32)(unsafe.Add(a, uint32(k+60)))
	cs = bI
	eq = bH
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = -208
	er = *(*int32)(unsafe.Add(a, uint32(cs)))
	if hs < er {
		ab = ct
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(k+104)))
	if es != 0 {
		goto cM
	}
	et = k + 72
cN:
	ht = *(*int32)(unsafe.Add(a, uint32(er<<2+et)))
	if ht == 0 {
		ab = ct
		goto b
	}
	eu = eq - 1
	if eu != 0 {
		cs = cs + 4
		eq = eu
		goto cL
	}
	cu = ct
	goto cI
cM:
	et = es
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = bI
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bH
	ex = cu
	goto bW
cJ:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aV+9))))
	if hu&8 == 0 {
		goto cO
	}
	goto cK
bX:
	*(*int32)(unsafe.Add(a, uint32(a8))) = bF
	ab = 0
	goto b
bY:
	ey = bK
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(cx+32))) = 0
	goto b1
b2:
	m.G0 = l + 16
	m.StepsLeft = b
	return ab
}
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, j2, j3, j4, j5, j6, l, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, aP, bL, c, dC, hy, dD, al, hz, am, an, hA, dE, kj int32
	var kk, kl, km, kn, ko, kp, i, kq, kr, hB, hC, bM, aQ, d, ks, hD int32
	var kt, bN, bO, bP, bQ, ku, hE, kv, kw, dF, kx, e, f, dG, hF, ky int32
	var hG, bR, V, W, kz, hH, kA, hI, aR, hJ, hK, aS, kB, hL, aT, hM int32
	var hN, aU, kC, dH, aV, hO, hP, aW, kD, hQ, hR, o, p, Q, kE, bS int32
	var dI, kF, hS, hT, hU, hV, dJ, dK, bT, ao, ap, bU, hW, kG, hX, hY int32
	var bV, dL, aX, G, bW, kH, hZ, dM, bX, dN, bY, h0, h1, h2, dO, dP int32
	var aY, kI, dQ, h3, dR, bZ, dS, h4, dT, kJ, b0, dU, aZ, a0, h5, kK int32
	var b1, X, dV, dW, h6, kL, a1, h7, h8, h9, dX, dY, dZ, d0, d1, d2 int32
	var kM, b2, b3, d3, b4, d4, d5, d6, d7, kN, kO, ia, kP, d8, kQ, H int32
	var N, a2, h, aq, ar, as, at, kR, ib, ic, d9, ea, eb, ec, kS, id int32
	var ed, b5, ee, a3, ef, eg, ie, ig, ih, ii, eh, ei, a4, kT, ej, ij int32
	var ek, b6, el, b7, em, kU, b8, ik, en, a5, a6, il, kV, b9, Y, eo int32
	var im, ep, ca, kW, a7, in, io, ip, eq, er, es, et, eu, ev, ew, kX int32
	var cb, cc, ex, cd, ey, ez, eA, eB, eC, eD, kY, kZ, k0, eE, k1, R int32
	var Z, eF, I, ce, cf, cg, ch, ci, cj, k2, ck, k3, eG, eH, eI, eJ int32
	var k4, iq, eK, cl, eL, a8, eM, eN, ir, is, it, iu, eO, eP, a9, k5 int32
	var eQ, iv, eR, cm, eS, cn, eT, k6, co, iw, eU, ba, bb, ix, k7, cp int32
	var aa, eV, iy, eW, cq, k8, bc, iz, iA, iB, eX, eY, eZ, e0, e1, e2 int32
	var e3, k9, cr, cs, e4, ct, e5, e6, e7, e8, e9, fa, la, lb, lc, fb int32
	var ld, S, ab, fc, q, fd, cu, cv, cw, cx, fe, le, ff, lf, iC, fg int32
	var cy, fh, bd, fi, fj, iD, iE, iF, iG, fk, fl, be, lg, fm, iH, fn int32
	var cz, fo, cA, fp, lh, cB, iI, fq, bf, bg, iJ, li, cC, ac, fr, iK int32
	var fs, cD, lj, bh, iL, iM, iN, ft, fu, fv, fw, fx, fy, fz, lk, cE int32
	var cF, fA, cG, fB, fC, fD, fE, fF, fG, ll, lm, ln, fH, lo, bi, bj int32
	var cH, J, cI, bk, bl, bm, bn, cJ, lp, iO, iP, iQ, iR, iS, au, bo int32
	var iT, iU, ad, iV, iW, iX, iY, fI, lq, fJ, fK, fL, fM, lr, cK, fN int32
	var cL, fO, bp, iZ, i0, fP, fQ, cM, fR, i1, fS, bq, fT, ls, i2, br int32
	var fU, bs, bt, lt, cN, ae, fV, i3, av, lu, cO, i4, i5, fW, fX, fY int32
	var fZ, f0, f1, lv, cP, cQ, f2, cR, f3, f4, f5, f6, lw, lx, ly, f7 int32
	var lz, f8, f9, ga, gb, gc, gd, ge, gf, lA, i6, af, aw, i7, O, gg int32
	var gh, gi, gj, gk, gl, lB, cS, lC, cT, gm, cU, gn, bu, i8, i9, ja int32
	var jb, gp, gq, cV, gr, jc, gs, bv, gt, jd, gu, lD, cW, gv, bw, bx int32
	var je, cX, ag, gw, jf, by, cY, cZ, jg, jh, gx, gy, gz, gA, gB, gC int32
	var gD, lE, c0, c1, gE, c2, gF, gG, gH, gI, gJ, lF, lG, lH, gK, lI int32
	var c3, c4, c5, bz, c6, c7, c8, c9, da, lJ, ji, ah, ax, j, ay, db int32
	var g, az, aA, aB, aC, P, r, K, lK, lL, lM, gL, dc, gM, jj, dd int32
	var jk, jl, jm, gN, jn, gO, jo, gP, lN, gQ, de, jp, jq, jr, js, gR int32
	var df, dg, gS, jt, ju, jv, jw, jx, gT, dh, di, lO, lP, dj, dk, dl int32
	var lQ, lR, lS, gU, lT, ai, aD, gV, lU, jy, dm, gW, dn, gX, bA, jz int32
	var jA, jB, gY, gZ, do, g0, jC, g1, bB, jD, g2, lV, jE, dp, g3, g4 int32
	var bC, bD, dq, aj, g5, jF, bE, dr, jG, jH, g6, g7, g8, g9, ha, hb int32
	var lW, ds, dt, hc, du, hd, he, hf, hg, lX, lY, lZ, hh, l3, aE, ak int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, k, aO, l4, dv, l5, dw, l6 int32
	var l7, l8, l9, ma, bF, mb, mc, md, me, mf, dx, bG, jI, jJ, jK, mg int32
	var mh, mi, mj, mk, ml, mm, hi, mn, mo, jL, mp, mq, T, hj, mr, ms int32
	var mt, dy, hk, mu, jM, jN, mv, mw, hl, mx, my, mz, hm, hn, ho, mA int32
	var hp, mB, mC, mD, jO, jP, jQ, jR, mE, mF, mG, mH, mI, mJ, bH, mK int32
	var mL, mM, mN, mO, mP, dz, mQ, mR, mS, mT, mU, bI, mV, mW, mX, mY int32
	var mZ, dA, bJ, jS, jT, jU, m0, m1, m2, m3, m4, m5, m6, hq, m7, m8 int32
	var jV, m9, na, U, hr, nb, nc, nd, dB, hs, ne, jW, jX, nf, ng, ht int32
	var nh, ni, nj, hu, hv, hw, nk, hx, nl, nm, nn, jY, jZ, j0, j1, no int32
	var np, nq, nr, ns, nt, bK, nu, nv, nw, nx, L, ny, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, nz, nA, nB, nC, nD, nE, n int32
	var nF, nG, nH int32
	_, _ = mB, nl
	F = 0
	j2 = m.G1
	if j2 == 2 {
		goto N
	}
	aP = l0
	bL = l1
	c = l2
	dC = F
	hy = F
	dD = F
	al = F
	hz = F
	am = F
	an = F
	hA = F
	dE = F
O:
	kj = m.G1
	if kj == 2 {
		goto P
	}
	i = F
Q:
	kq = m.G1
	if kq == 0 {
		goto R
	}
	bM = hy
	aQ = hz
	d = hA
S:
	ks = m.G1
	if ks == 0 {
		goto T
	}
	bN = aP
	bO = bL
	bP = dC
	bQ = bM
U:
	ku = m.G1
	hE = 0
	if base.B2i32(ku == hE)|base.B2i32(i == hE) != 0 {
		goto V
	}
	dF = bN
W:
	kx = m.G1
	if kx == 0 {
		goto X
	}
	e = dF
	f = bO
	dG = bP
	hF = bQ
Y:
	ky = m.G1
	if ky == 0 {
		goto Z
	}
	bR = hF
	V = dD
	W = dE
aa:
	kz = m.G1
	if kz == 0 {
		goto ab
	}
	aX = dG
	G = bR
	bW = aQ
ac:
	kH = m.G1
	if kH == 0 {
		goto ad
	}
	b2 = e
	b3 = f
	d3 = aX
	b4 = G
	d4 = al
	d5 = bW
	d6 = am
	d7 = an
ae:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	d8 = b2
ag:
	kQ = m.G1
	if kQ == 0 {
		goto ah
	}
	H = d8
	N = b3
	a2 = d3
	h = b4
	aq = d4
	ar = d5
	as = d6
	at = d7
f:
	kR = m.G1
	if kR == 0 {
		goto ai
	}
	ic = a2
	d9 = aq
	ea = ar
	eb = as
	ec = at
aj:
	kS = m.G1
	if kS == 0 {
		goto ak
	}
	cb = H
	cc = N
	ex = ic
	cd = h
	ey = V
	ez = d9
	eA = ea
	eB = eb
	eC = ec
	eD = W
al:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(i == 2) != 0 {
		goto am
	}
	eE = cb
an:
	k1 = m.G1
	if k1 == 0 {
		goto ao
	}
	R = eE
	Z = cc
	eF = ex
	I = cd
	ce = ey
	cf = ez
	cg = eA
	ch = eB
	ci = eC
	cj = eD
l:
	k2 = m.G1
	if k2 != 0 {
		goto ap
	}
	ck = base.B2i32(6 < I)
aq:
	k3 = m.G1
	if k3 == 0 {
		goto ar
	}
	eG = cf
	eH = cg
	eI = ch
	eJ = ci
as:
	k4 = m.G1
	if k4 == 0 {
		goto at
	}
	cr = R
	cs = Z
	e4 = ck
	ct = I
	e5 = ce
	e6 = eG
	e7 = eH
	e8 = eI
	e9 = eJ
	fa = cj
au:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(i == 3) != 0 {
		goto av
	}
	fb = cr
aw:
	ld = m.G1
	if ld == 0 {
		goto ax
	}
	S = fb
	ab = cs
	fc = e4
	q = ct
	fd = e5
	cu = e6
	cv = e7
	cw = e8
	cx = e9
	fe = fa
m:
	le = m.G1
	if le == 0 {
		goto ay
	}
	cE = S
	cF = ab
	fA = fc
	cG = q
	fB = fd
	fC = cu
	fD = cv
	fE = cw
	fF = cx
	fG = fe
az:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(i == 4) != 0 {
		goto aA
	}
	fH = cE
aB:
	lo = m.G1
	if lo == 0 {
		goto aC
	}
	bi = fH
	bj = cF
	cH = fA
	J = cG
	cI = fB
	bk = fC
	bl = fD
	bm = fE
	bn = fF
	cJ = fG
g:
	lp = m.G1
	if lp == 0 {
		goto aD
	}
	iQ = cH
	iR = cI
	iS = cJ
aE:
	au = bi
	bo = bj
	iT = iQ
	iU = J
	ad = iR
	iV = bk
	iW = bl
	iX = bm
	iY = bn
	fI = iS
aF:
	lq = m.G1
	if lq == 0 {
		goto aG
	}
	fJ = iV
	fK = iW
	fL = iX
	fM = iY
aH:
	lr = m.G1
	if lr == 0 {
		goto aI
	}
	cP = au
	cQ = bo
	f2 = iT
	cR = iU
	f3 = fJ
	f4 = fK
	f5 = fL
	f6 = fM
aJ:
	lw = m.G1
	if base.B2i32(lw == 0)|base.B2i32(i == 5) != 0 {
		goto aK
	}
	f7 = cP
aL:
	lz = m.G1
	if lz == 0 {
		goto aM
	}
	f8 = f7
	f9 = cQ
	ga = f2
	gb = cR
	gc = f3
	gd = f4
	ge = f5
	gf = f6
n:
	lA = m.G1
	if lA != 0 {
		goto aN
	}
	i6 = ad
aO:
	af = f8
	aw = f9
	i7 = ga
	O = i6
	gg = ad
	gh = gc
	gi = gd
	gj = ge
	gk = gf
	gl = fI
aP:
	lB = m.G1
	if lB != 0 {
		goto aQ
	}
	cS = base.B2i32(7 < O)
aR:
	lC = m.G1
	if lC == 0 {
		goto aS
	}
	c0 = af
	c1 = aw
	gE = cS
	c2 = O
	gF = gg
	gG = gh
	gH = gi
	gI = gj
	gJ = gk
aT:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(i == 6) != 0 {
		goto aU
	}
	gK = c0
aV:
	lI = m.G1
	if lI == 0 {
		goto aW
	}
	c3 = gK
	c4 = c1
	c5 = gE
	bz = c2
	c6 = gF
	c7 = gG
	c8 = gH
	c9 = gI
	da = gJ
h:
	lJ = m.G1
	if lJ != 0 {
		goto aX
	}
	ji = bz
aY:
	ah = c3
	ax = c4
	j = c
	ay = c5
	db = bz
	g = ji
	az = c7
	aA = c8
	aB = c9
	aC = da
	P = i
	r = d
	K = gl
i:
	lK = m.G1
	if lK == 0 {
		goto aZ
	}
	di = db
a0:
	lO = m.G1
	if lO == 0 {
		goto a1
	}
	dj = ah
	dk = ax
	dl = di
a2:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(P == 7) != 0 {
		goto a3
	}
	gU = dj
a4:
	lT = m.G1
	if lT == 0 {
		goto a5
	}
	ai = gU
	aD = dk
	gV = dl
a6:
	lU = m.G1
	if lU == 0 {
		goto a7
	}
	ds = ai
	dt = aD
	hc = ay
	du = gV
	hd = az
	he = aA
	hf = aB
	hg = aC
a8:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(P == 8) != 0 {
		goto a9
	}
	hh = ds
ba:
	l3 = m.G1
	if l3 == 0 {
		goto bb
	}
	aE = hh
	ak = dt
	aF = j
	aG = hc
	aH = du
	aI = g
	aJ = hd
	aK = he
	aL = hf
	aM = hg
	aN = P
	k = r
	aO = K
e:
	l4 = m.G1
	if l4 == 0 {
		goto bc
	}
	dv = aE
bd:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(aN == 9) != 0 {
		goto be
	}
bf:
	mO = m.G1
	if mO == 0 {
		goto bg
	}
bh:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(aN == 10) != 0 {
		goto bi
	}
bj:
	L = k
b:
	ny = m.G1
	if ny == 0 {
		goto bk
	}
bl:
	m.StepsLeft = b
	return
N:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 48
	j6 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = *(*int32)(unsafe.Add(a, uint32(l)))
	j8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	kc = *(*int32)(unsafe.Add(a, uint32(l)+24))
	kd = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ke = *(*int32)(unsafe.Add(a, uint32(l)+32))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+36))
	kg = *(*int32)(unsafe.Add(a, uint32(l)+40))
	kh = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ki = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = j7
	bL = ki
	c = j8
	dC = j9
	hy = ka
	dD = kb
	al = kc
	hz = kd
	am = kf
	an = ke
	hA = kg
	dE = kh
	goto O
a:
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = E
	nB = m.G2
	nC = m.G2
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = nD + 4
	nE = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = D
	nF = m.G2
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = nH + 48
	m.StepsLeft = b
	return
P:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	i = kp
	goto Q
R:
	kr = m.G0
	hB = kr - 32
	m.G0 = hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bM = hC - 43
	aQ = hC
	d = hB
	goto S
T:
	switch bM {
	case 0, 2:
	default:
		e = aP
		f = bL
		dG = dC
		hF = bM
		goto Y
	}
	hD = 1
	kt = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = aP + hD
	bO = bL - hD
	bP = base.B2i32(aQ == 43)
	bQ = kt
	goto U
V:
	m.StepsLeft = b - 1
	kv = Fn5071(m, bN, bO, bQ, bP)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		s = bN
		t = bO
		u = c
		v = bP
		w = bQ
		x = dD
		y = al
		z = aQ
		A = am
		B = an
		C = d
		D = dE
		E = 0
		goto a
	}
	dF = kv
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	L = d
	goto b
Z:
	hG = 0
	bR = base.B2i32(f <= hG)
	V = hG
	W = 1
	goto aa
ab:
	if bR != 0 {
		ah = e
		ax = f
		j = c
		ay = dG
		db = bR
		g = V
		az = al
		aA = aQ
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	hH = 0
	if e&3 == hH {
		goto o
	}
	if f == 0 {
		goto o
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if kA == 43 {
		goto bm
	}
	hI = 1
	aR = f - hI
	hJ = 0
	hK = base.B2i32(aR != hJ)
	aS = e + hI
	if aS&3 == hJ {
		o = aS
		p = aR
		Q = hK
		goto c
	}
	if aR == 0 {
		o = aS
		p = aR
		Q = hK
		goto c
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if kB == 43 {
		ao = aS
		ap = aR
		goto d
	}
	hL = 2
	aT = f - hL
	hM = 0
	hN = base.B2i32(aT != hM)
	aU = e + hL
	if aU&3 == hM {
		o = aU
		p = aT
		Q = hN
		goto c
	}
	if aT == 0 {
		o = aU
		p = aT
		Q = hN
		goto c
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if kC == 43 {
		ao = aU
		ap = aT
		goto d
	}
	dH = 3
	aV = f - dH
	hO = 0
	hP = base.B2i32(aV != hO)
	aW = e + dH
	if aW&dH == hO {
		o = aW
		p = aV
		Q = hP
		goto c
	}
	if aV == 0 {
		o = aW
		p = aV
		Q = hP
		goto c
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if kD == 43 {
		ao = aW
		ap = aV
		goto d
	}
	hQ = 4
	hR = f - hQ
	o = e + hQ
	p = hR
	Q = base.B2i32(hR != 0)
c:
	if Q == 0 {
		goto p
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kE == 43 {
		dK = o
		bT = p
		goto q
	}
	if uint32(p) < 4 {
		dK = o
		bT = p
		goto q
	}
	bS = o
	dI = p
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bS)))
	hS = kF ^ 724249387
	hT = -2139062144
	if (16843008-hS|hS)&hT != hT {
		ao = bS
		ap = dI
		goto d
	}
	hU = 4
	hV = bS + hU
	dJ = dI - hU
	if 3 < uint32(dJ) {
		bS = hV
		dI = dJ
		goto bn
	}
	dK = hV
	bT = dJ
q:
	if bT == 0 {
		goto p
	}
	ao = dK
	ap = bT
d:
	bU = ao
	hW = ap
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if 43 == kG {
		goto bp
	}
	hX = 1
	hY = hW - hX
	if hY != 0 {
		bU = bU + hX
		hW = hY
		goto bo
	}
p:
	bV = 0
bq:
	if bV != 0 {
		goto br
	}
	dL = f
bs:
	aX = base.B2i32(8 < dL)
	G = dL
	bW = bV
	goto ac
o:
	o = e
	p = f
	Q = base.B2i32(f != hH)
	goto c
bm:
	ao = e
	ap = f
	goto d
bp:
	bV = bU
	goto bq
br:
	dL = bV - e
	goto bs
ad:
	if aX != 0 {
		H = e
		N = f
		a2 = aX
		h = G
		aq = al
		ar = bW
		as = am
		at = an
		goto f
	}
	if G == 0 {
		ah = e
		ax = f
		j = c
		ay = aX
		db = G
		g = V
		az = al
		aA = bW
		aB = am
		aC = an
		P = i
		r = d
		K = W
		goto i
	}
	hZ = 118
	dM = 16915288
	bX = e
	dN = G
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	if uint32(bY-91) < 4294967270 {
		goto bu
	}
	h0 = bY | 32
bv:
	h1 = base.B2i32(base.I32_extend8_s(hZ) != h0)
	if h1 == 0 {
		goto bw
	}
	b0 = bY
	dU = dM
	aZ = bX
	a0 = dN
bx:
	h5 = base.B2i32(b0 == 95)
	if h5 == 0 {
		goto by
	}
bz:
	b1 = dU
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = b1 + 1
	dV = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	if 4294967269 < uint32(dV&-33-91) {
		b1 = X
		goto r
	}
	if 4294967285 < uint32(dV-58) {
		b1 = X
		goto r
	}
	dW = dV & 255
	h6 = base.B2i32(dW == 95)
	if h6 == 0 {
		goto bA
	}
bB:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	h7 = base.B2i32(a1 == 0)
	if a1 == 0 {
		dY = h7
		dZ = a1
		d0 = X
		d1 = aZ
		d2 = a0
		goto s
	}
	h8 = 1
	h9 = aZ + h8
	dX = a0 - h8
	if dX != 0 {
		hZ = a1
		dM = X
		bX = h9
		dN = dX
		goto bt
	}
	dY = h7
	dZ = a1
	d0 = X
	d1 = h9
	d2 = dX
s:
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = e + G
	b3 = f - G
	d3 = dY
	b4 = kM | 16
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	goto ae
bu:
	h0 = bY
	goto bv
bw:
	h2 = h1
	dO = dM
	dP = bX
	aY = dN
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = base.B2i32(aY == 1)
	if aY == 1 {
		dY = kI
		dZ = h2
		d0 = dO
		d1 = dP
		d2 = aY
		goto s
	}
	dQ = 1
	h3 = aY - dQ
	dR = dP + dQ
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(dR))))
	dS = dO + dQ
	h4 = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	if uint32(bZ-91) < 4294967270 {
		goto bD
	}
	dT = bZ | 32
bE:
	kJ = base.B2i32(h4 == dT)
	if h4 == dT {
		h2 = kJ
		dO = dS
		dP = dR
		aY = h3
		goto bC
	}
	b0 = bZ
	dU = dS
	aZ = dR
	a0 = h3
	goto bx
bD:
	dT = bZ
	goto bE
by:
	kK = base.B2i32(b0&255 != 45)
	if b0&255 != 45 {
		H = e
		N = f
		a2 = kK
		h = G
		aq = h5
		ar = dU
		as = aZ
		at = a0
		goto f
	}
	goto bz
bA:
	kL = base.B2i32(dW != 45)
	if dW != 45 {
		H = e
		N = f
		a2 = kL
		h = G
		aq = h6
		ar = X
		as = aZ
		at = a0
		goto f
	}
	goto bB
af:
	m.StepsLeft = b - 1
	kO = Fn5072(m, b2, b3, b4)
	a = m.M
	b = m.StepsLeft
	ia = 1
	kP = m.G1
	if kP == ia {
		s = b2
		t = b3
		u = c
		v = d3
		w = b4
		x = V
		y = d4
		z = d5
		A = d6
		B = d7
		C = d
		D = W
		E = ia
		goto a
	}
	d8 = kO
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	L = d
	goto b
ai:
	if 10 < h {
		aE = H
		ak = N
		aF = c
		aG = a2
		aH = h
		aI = V
		aJ = aq
		aK = ar
		aL = as
		aM = at
		aN = i
		k = d
		aO = W
		goto e
	}
	ib = base.B2i32(h == 0)
	if h == 0 {
		ah = H
		ax = N
		j = c
		ay = ib
		db = h
		g = V
		az = aq
		aA = ar
		aB = as
		aC = at
		P = i
		r = d
		K = W
		goto i
	}
	ic = ib
	d9 = 99
	ea = 16915264
	eb = H
	ec = h
	goto aj
ak:
	id = d9
	ed = ea
	b5 = eb
	ee = ec
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	ef = base.I32_extend8_s(id)
	eg = base.B2i32(uint32(a3-91) < 4294967270)
	if uint32(a3-91) < 4294967270 {
		goto bG
	}
	ie = a3 | 32
bH:
	ig = base.B2i32(ef != ie)
	if ig == 0 {
		goto bI
	}
	b8 = a3
	ik = ef
	en = ed
	a5 = b5
	a6 = ee
bJ:
	il = base.B2i32(b8 == 95)
	if il == 0 {
		goto bK
	}
bL:
	b9 = en
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = b9 + 1
	eo = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	im = eo - 58
	if 4294967269 < uint32(eo&-33-91) {
		b9 = Y
		goto t
	}
	if 4294967285 < uint32(im) {
		b9 = Y
		goto t
	}
	ep = eo & 255
	ca = base.B2i32(ep == 95)
	if ca == 0 {
		goto bM
	}
bN:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	in = base.B2i32(a7 == 0)
	if a7 == 0 {
		er = in
		es = ca
		et = a7
		eu = Y
		ev = a5
		ew = a6
		goto u
	}
	io = 1
	ip = a5 + io
	eq = a6 - io
	if eq != 0 {
		id = a7
		ed = Y
		b5 = ip
		ee = eq
		goto bF
	}
	er = in
	es = ca
	et = a7
	eu = Y
	ev = ip
	ew = eq
u:
	kX = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = H + h
	cc = N - h
	ex = er
	cd = kX | 32
	ey = es
	ez = et
	eA = eu
	eB = ev
	eC = ew
	eD = eg
	goto al
bG:
	ie = a3
	goto bH
bI:
	ih = ig
	ii = ef
	eh = ed
	ei = b5
	a4 = ee
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = base.B2i32(a4 == 1)
	if a4 == 1 {
		er = kT
		es = ih
		et = ii
		eu = eh
		ev = ei
		ew = a4
		goto u
	}
	ej = 1
	ij = a4 - ej
	ek = ei + ej
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	el = eh + ej
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(el))))
	if uint32(b6-91) < 4294967270 {
		goto bP
	}
	em = b6 | 32
bQ:
	kU = base.B2i32(b7 == em)
	if b7 == em {
		ih = kU
		ii = b7
		eh = el
		ei = ek
		a4 = ij
		goto bO
	}
	b8 = b6
	ik = b7
	en = el
	a5 = ek
	a6 = ij
	goto bJ
bP:
	em = b6
	goto bQ
bK:
	kV = base.B2i32(b8&255 != 45)
	if b8&255 != 45 {
		R = H
		Z = N
		eF = kV
		I = h
		ce = il
		cf = ik
		cg = en
		ch = a5
		ci = a6
		cj = eg
		goto l
	}
	goto bL
bM:
	kW = base.B2i32(ep != 45)
	if ep != 45 {
		R = H
		Z = N
		eF = kW
		I = h
		ce = ca
		cf = im
		cg = Y
		ch = a5
		ci = a6
		cj = eg
		goto l
	}
	goto bN
am:
	m.StepsLeft = b - 1
	kZ = Fn5072(m, cb, cc, cd)
	a = m.M
	b = m.StepsLeft
	k0 = m.G1
	if k0 == 1 {
		s = cb
		t = cc
		u = c
		v = ex
		w = cd
		x = ey
		y = ez
		z = eA
		A = eB
		B = eC
		C = d
		D = eD
		E = 2
		goto a
	}
	eE = kZ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	L = d
	goto b
ap:
	ck = eF
	goto aq
ar:
	if ck != 0 {
		bi = R
		bj = Z
		cH = ck
		J = I
		cI = ce
		bk = cf
		bl = cg
		bm = ch
		bn = ci
		cJ = cj
		goto g
	}
	eG = 117
	eH = 16915306
	eI = R
	eJ = I
	goto as
at:
	iq = eG
	eK = eH
	cl = eI
	eL = eJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	eM = base.I32_extend8_s(iq)
	eN = base.B2i32(uint32(a8-91) < 4294967270)
	if uint32(a8-91) < 4294967270 {
		goto bS
	}
	ir = a8 | 32
bT:
	is = base.B2i32(eM != ir)
	if is == 0 {
		goto bU
	}
	co = a8
	iw = eM
	eU = eK
	ba = cl
	bb = eL
bV:
	ix = base.B2i32(co == 95)
	if ix == 0 {
		goto bW
	}
bX:
	cp = eU
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = cp + 1
	eV = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	iy = eV - 58
	if 4294967269 < uint32(eV&-33-91) {
		cp = aa
		goto v
	}
	if 4294967285 < uint32(iy) {
		cp = aa
		goto v
	}
	eW = eV & 255
	cq = base.B2i32(eW == 95)
	if cq == 0 {
		goto bY
	}
bZ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	iz = base.B2i32(bc == 0)
	if bc == 0 {
		eY = iz
		eZ = cq
		e0 = bc
		e1 = aa
		e2 = ba
		e3 = bb
		goto w
	}
	iA = 1
	iB = ba + iA
	eX = bb - iA
	if eX != 0 {
		iq = bc
		eK = aa
		cl = iB
		eL = eX
		goto bR
	}
	eY = iz
	eZ = cq
	e0 = bc
	e1 = aa
	e2 = iB
	e3 = eX
w:
	k9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = R + I
	cs = Z - I
	e4 = eY
	ct = k9 | 64
	e5 = eZ
	e6 = e0
	e7 = e1
	e8 = e2
	e9 = e3
	fa = eN
	goto au
bS:
	ir = a8
	goto bT
bU:
	it = is
	iu = eM
	eO = eK
	eP = cl
	a9 = eL
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = base.B2i32(a9 == 1)
	if a9 == 1 {
		eY = k5
		eZ = it
		e0 = iu
		e1 = eO
		e2 = eP
		e3 = a9
		goto w
	}
	eQ = 1
	iv = a9 - eQ
	eR = eP + eQ
	cm = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	eS = eO + eQ
	cn = int32(*(*int8)(unsafe.Add(a, uint32(eS))))
	if uint32(cm-91) < 4294967270 {
		goto b1
	}
	eT = cm | 32
b2:
	k6 = base.B2i32(cn == eT)
	if cn == eT {
		it = k6
		iu = cn
		eO = eS
		eP = eR
		a9 = iv
		goto b0
	}
	co = cm
	iw = cn
	eU = eS
	ba = eR
	bb = iv
	goto bV
b1:
	eT = cm
	goto b2
bW:
	k7 = base.B2i32(co&255 != 45)
	if co&255 != 45 {
		S = R
		ab = Z
		fc = k7
		q = I
		fd = ix
		cu = iw
		cv = eU
		cw = ba
		cx = bb
		fe = eN
		goto m
	}
	goto bX
bY:
	k8 = base.B2i32(eW != 45)
	if eW != 45 {
		S = R
		ab = Z
		fc = k8
		q = I
		fd = cq
		cu = iy
		cv = aa
		cw = ba
		cx = bb
		fe = eN
		goto m
	}
	goto bZ
av:
	m.StepsLeft = b - 1
	lb = Fn5072(m, cr, cs, ct)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		s = cr
		t = cs
		u = c
		v = e4
		w = ct
		x = e5
		y = e6
		z = e7
		A = e8
		B = e9
		C = d
		D = fa
		E = 3
		goto a
	}
	fb = lb
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	L = d
	goto b
ay:
	ff = 6
	lf = base.B2i32(q == ff)
	if q == ff {
		au = S
		bo = ab
		iT = lf
		iU = q
		ad = ff
		iV = cu
		iW = cv
		iX = cw
		iY = cx
		fI = 1
		goto aF
	}
	iC = 104
	fg = 16915282
	cy = S
	fh = q
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	fi = base.I32_extend8_s(iC)
	fj = base.B2i32(uint32(bd-91) < 4294967270)
	if uint32(bd-91) < 4294967270 {
		goto b4
	}
	iD = bd | 32
b5:
	iE = base.B2i32(fi != iD)
	if iE == 0 {
		goto b6
	}
	cB = bd
	iI = fi
	fq = fg
	bf = cy
	bg = fh
b7:
	iJ = base.B2i32(cB == 95)
	if iJ == 0 {
		goto b8
	}
b9:
	cC = fq
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = cC + 1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	iK = fr - 58
	if 4294967269 < uint32(fr&-33-91) {
		cC = ac
		goto x
	}
	if 4294967285 < uint32(iK) {
		cC = ac
		goto x
	}
	fs = fr & 255
	cD = base.B2i32(fs == 95)
	if cD == 0 {
		goto ca
	}
cb:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	iL = base.B2i32(bh == 0)
	if bh == 0 {
		fu = iL
		fv = cD
		fw = bh
		fx = ac
		fy = bf
		fz = bg
		goto y
	}
	iM = 1
	iN = bf + iM
	ft = bg - iM
	if ft != 0 {
		iC = bh
		fg = ac
		cy = iN
		fh = ft
		goto b3
	}
	fu = iL
	fv = cD
	fw = bh
	fx = ac
	fy = iN
	fz = ft
y:
	lk = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = S + q
	cF = ab - q
	fA = fu
	cG = lk | 128
	fB = fv
	fC = fw
	fD = fx
	fE = fy
	fF = fz
	fG = fj
	goto az
b4:
	iD = bd
	goto b5
b6:
	iF = iE
	iG = fi
	fk = fg
	fl = cy
	be = fh
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = base.B2i32(be == 1)
	if be == 1 {
		fu = lg
		fv = iF
		fw = iG
		fx = fk
		fy = fl
		fz = be
		goto y
	}
	fm = 1
	iH = be - fm
	fn = fl + fm
	cz = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	fo = fk + fm
	cA = int32(*(*int8)(unsafe.Add(a, uint32(fo))))
	if uint32(cz-91) < 4294967270 {
		goto cd
	}
	fp = cz | 32
ce:
	lh = base.B2i32(cA == fp)
	if cA == fp {
		iF = lh
		iG = cA
		fk = fo
		fl = fn
		be = iH
		goto cc
	}
	cB = cz
	iI = cA
	fq = fo
	bf = fn
	bg = iH
	goto b7
cd:
	fp = cz
	goto ce
b8:
	li = base.B2i32(cB&255 != 45)
	if cB&255 != 45 {
		bi = S
		bj = ab
		cH = li
		J = q
		cI = iJ
		bk = iI
		bl = fq
		bm = bf
		bn = bg
		cJ = fj
		goto g
	}
	goto b9
ca:
	lj = base.B2i32(fs != 45)
	if fs != 45 {
		bi = S
		bj = ab
		cH = lj
		J = q
		cI = cD
		bk = iK
		bl = ac
		bm = bf
		bn = bg
		cJ = fj
		goto g
	}
	goto cb
aA:
	m.StepsLeft = b - 1
	lm = Fn5072(m, cE, cF, cG)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		s = cE
		t = cF
		u = c
		v = fA
		w = cG
		x = fB
		y = fC
		z = fD
		A = fE
		B = fF
		C = d
		D = fG
		E = 4
		goto a
	}
	fH = lm
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	L = d
	goto b
aD:
	iO = base.B2i32(J < 7)
	iP = base.B2i32(8 < J)
	if 8 < J {
		af = bi
		aw = bj
		i7 = iP
		O = J
		gg = J
		gh = bk
		gi = bl
		gj = bm
		gk = bn
		gl = iO
		goto aP
	}
	iQ = iP
	iR = J
	iS = iO
	goto aE
aG:
	fJ = 121
	fK = 16915297
	fL = au
	fM = ad
	goto aH
aI:
	cK = fJ
	fN = fK
	cL = fL
	fO = fM
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	if uint32(bp-91) < 4294967270 {
		goto cg
	}
	iZ = bp | 32
ch:
	if base.I32_extend8_s(cK) == iZ {
		goto ci
	}
	br = bp
	fU = fN
	bs = cL
	bt = fO
cj:
	if br != 95 {
		goto ck
	}
cl:
	cN = fU
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = cN + 1
	fV = int32(*(*int8)(unsafe.Add(a, uint32(cN))))
	i3 = fV - 58
	if 4294967269 < uint32(fV&-33-91) {
		cN = ae
		goto z
	}
	if 4294967285 < uint32(i3) {
		cN = ae
		goto z
	}
	av = fV & 255
	if av != 95 {
		goto cm
	}
cn:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cO == 0 {
		fX = av
		fY = cO
		fZ = ae
		f0 = bs
		f1 = bt
		goto A
	}
	i4 = 1
	i5 = bs + i4
	fW = bt - i4
	if fW != 0 {
		cK = cO
		fN = ae
		cL = i5
		fO = fW
		goto cf
	}
	fX = av
	fY = cO
	fZ = ae
	f0 = i5
	f1 = fW
A:
	lv = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = au + ad
	cQ = bo - ad
	f2 = fX
	cR = lv | 256
	f3 = fY
	f4 = fZ
	f5 = f0
	f6 = f1
	goto aJ
cg:
	iZ = bp
	goto ch
ci:
	i0 = bp
	fP = fN
	fQ = cL
	cM = fO
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 1 {
		fX = i0
		fY = cK
		fZ = fP
		f0 = fQ
		f1 = cM
		goto A
	}
	fR = 1
	i1 = cM - fR
	fS = fQ + fR
	bq = int32(*(*int8)(unsafe.Add(a, uint32(fS))))
	fT = fP + fR
	ls = int32(*(*int8)(unsafe.Add(a, uint32(fT))))
	if uint32(bq-91) < 4294967270 {
		goto cp
	}
	i2 = bq | 32
cq:
	if ls == i2 {
		i0 = bq
		fP = fT
		fQ = fS
		cM = i1
		goto co
	}
	br = bq
	fU = fT
	bs = fS
	bt = i1
	goto cj
cp:
	i2 = bq
	goto cq
ck:
	lt = base.B2i32(br&255 != 45)
	if br&255 != 45 {
		f8 = au
		f9 = bo
		ga = br
		gb = lt
		gc = cK
		gd = fU
		ge = bs
		gf = bt
		goto n
	}
	goto cl
cm:
	lu = base.B2i32(av != 45)
	if av != 45 {
		f8 = au
		f9 = bo
		ga = av
		gb = lu
		gc = i3
		gd = ae
		ge = bs
		gf = bt
		goto n
	}
	goto cn
aK:
	m.StepsLeft = b - 1
	lx = Fn5072(m, cP, cQ, cR)
	a = m.M
	b = m.StepsLeft
	ly = m.G1
	if ly == 1 {
		s = cP
		t = cQ
		u = c
		v = f2
		w = cR
		x = ad
		y = f3
		z = f4
		A = f5
		B = f6
		C = d
		D = fI
		E = 5
		goto a
	}
	f7 = lx
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	L = d
	goto b
aN:
	i6 = gb
	goto aO
aQ:
	cS = i7
	goto aR
aS:
	if cS != 0 {
		c3 = af
		c4 = aw
		c5 = cS
		bz = O
		c6 = gg
		c7 = gh
		c8 = gi
		c9 = gj
		da = gk
		goto h
	}
	cT = 115
	gm = 16915256
	cU = af
	gn = O
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*int8)(unsafe.Add(a, uint32(cU))))
	if uint32(bu-91) < 4294967270 {
		goto cs
	}
	i8 = bu | 32
ct:
	i9 = base.B2i32(base.I32_extend8_s(cT) != i8)
	if i9 == 0 {
		goto cu
	}
	cW = bu
	gv = gm
	bw = cU
	bx = gn
cv:
	je = base.B2i32(cW == 95)
	if base.B2i32(je == 0)&base.B2i32(cW&255 != 45) != 0 {
		c3 = af
		c4 = aw
		c5 = cW
		bz = O
		c6 = je
		c7 = cT
		c8 = gv
		c9 = bw
		da = bx
		goto h
	}
	cX = gv
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = cX + 1
	gw = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	jf = gw - 58
	if 4294967269 < uint32(gw&-33-91) {
		cX = ag
		goto B
	}
	if 4294967285 < uint32(jf) {
		cX = ag
		goto B
	}
	by = gw & 255
	cY = base.B2i32(by == 95)
	if base.B2i32(cY == 0)&base.B2i32(by != 45) != 0 {
		c3 = af
		c4 = aw
		c5 = by
		bz = O
		c6 = cY
		c7 = jf
		c8 = ag
		c9 = bw
		da = bx
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cZ == 0 {
		gy = by
		gz = cY
		gA = cZ
		gB = ag
		gC = bw
		gD = bx
		goto C
	}
	jg = 1
	jh = bw + jg
	gx = bx - jg
	if gx != 0 {
		cT = cZ
		gm = ag
		cU = jh
		gn = gx
		goto cr
	}
	gy = by
	gz = cY
	gA = cZ
	gB = ag
	gC = jh
	gD = gx
C:
	lE = *(*int32)(unsafe.Add(a, uint32(c)))
	c0 = af + O
	c1 = aw - O
	gE = gy
	c2 = lE | 512
	gF = gz
	gG = gA
	gH = gB
	gI = gC
	gJ = gD
	goto aT
cs:
	i8 = bu
	goto ct
cu:
	ja = bu
	jb = i9
	gp = gm
	gq = cU
	cV = gn
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == 1 {
		gy = ja
		gz = jb
		gA = cT
		gB = gp
		gC = gq
		gD = cV
		goto C
	}
	gr = 1
	jc = cV - gr
	gs = gq + gr
	bv = int32(*(*int8)(unsafe.Add(a, uint32(gs))))
	gt = gp + gr
	jd = int32(*(*int8)(unsafe.Add(a, uint32(gt))))
	if uint32(bv-91) < 4294967270 {
		goto cx
	}
	gu = bv | 32
cy:
	lD = base.B2i32(jd == gu)
	if jd == gu {
		ja = bv
		jb = lD
		gp = gt
		gq = gs
		cV = jc
		goto cw
	}
	cW = bv
	gv = gt
	bw = gs
	bx = jc
	goto cv
cx:
	gu = bv
	goto cy
aU:
	m.StepsLeft = b - 1
	lG = Fn5072(m, c0, c1, c2)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		s = c0
		t = c1
		u = c
		v = gE
		w = c2
		x = gF
		y = gG
		z = gH
		A = gI
		B = gJ
		C = d
		D = gl
		E = 6
		goto a
	}
	gK = lG
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = gK
	L = d
	goto b
aX:
	ji = c6
	goto aY
aZ:
	lL = 16915313
	if g == 0 {
		goto cz
	}
	lM = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	gL = lL
	dc = ah
	gM = g
	jj = lM
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	if uint32(dd-91) < 4294967270 {
		goto cB
	}
	jk = dd | 32
cC:
	if base.I32_extend8_s(jj) == jk {
		goto cD
	}
	jq = gL
	jr = dc
	js = gM
	gR = dd
cE:
	if gR == 95 {
		goto D
	}
	if gR&255 == 45 {
		goto D
	}
	dh = 0
j:
	di = base.B2i32(dh == 0)
	goto a0
cz:
	dh = 0
	goto j
cF:
	dh = gT
	goto j
k:
	goto cF
cB:
	jk = dd
	goto cC
cD:
	jl = gL
	jm = dc
	gN = gM
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = 1
	if gN == jn {
		gT = jn
		goto k
	}
	gO = 1
	jo = gN - gO
	gP = jl + gO
	lN = int32(*(*int8)(unsafe.Add(a, uint32(gP))))
	gQ = jm + gO
	de = int32(*(*int8)(unsafe.Add(a, uint32(gQ))))
	if uint32(de-91) < 4294967270 {
		goto cH
	}
	jp = de | 32
cI:
	if lN == jp {
		jl = gP
		jm = gQ
		gN = jo
		goto cG
	}
	jq = gP
	jr = gQ
	js = jo
	gR = de
	goto cE
cH:
	jp = de
	goto cI
D:
	df = jq
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = df + 1
	gS = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	if 4294967269 < uint32(gS&-33-91) {
		df = dg
		goto E
	}
	if 4294967285 < uint32(gS-58) {
		df = dg
		goto E
	}
	jt = gS & 255
	if jt == 95 {
		goto cJ
	}
	if jt != 45 {
		dh = 0
		goto j
	}
cJ:
	ju = 1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if jv == 0 {
		gT = ju
		goto k
	}
	jw = 1
	jx = js - jw
	if jx != 0 {
		gL = dg
		dc = jr + jw
		gM = jx
		jj = jv
		goto cA
	}
	gT = ju
	goto k
a1:
	if di != 0 {
		ai = ah
		aD = ax
		gV = di
		goto a6
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)))
	dj = ah + g
	dk = ax - g
	dl = lP | 1024
	goto a2
a3:
	m.StepsLeft = b - 1
	lR = Fn5072(m, dj, dk, dl)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		s = dj
		t = dk
		u = j
		v = ay
		w = dl
		x = g
		y = az
		z = aA
		A = aB
		B = aC
		C = r
		D = K
		E = 7
		goto a
	}
	gU = lR
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(j))) = gU
	L = r
	goto b
a7:
	jy = 0
	if base.B2i32(g == jy)|base.B2i32(K == jy) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = ay
		aH = gV
		aI = g
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = P
		k = r
		aO = K
		goto e
	}
	dm = 105
	gW = 16915275
	dn = ai
	gX = g
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	jz = bA | 32
	if uint32(bA-91) < 4294967270 {
		goto cL
	}
	jA = jz
cM:
	if base.I32_extend8_s(dm) == jA {
		goto cN
	}
	dp = bA
	g3 = jz
	g4 = gW
	bC = dn
	bD = gX
cO:
	if base.B2i32(dp != 95)&base.B2i32(dp&255 != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = dp
		aH = g3
		aI = g
		aJ = dm
		aK = g4
		aL = bC
		aM = bD
		aN = P
		k = r
		aO = K
		goto e
	}
	dq = g4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = dq + 1
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	jF = g5 - 58
	if 4294967269 < uint32(g5&-33-91) {
		dq = aj
		goto F
	}
	if 4294967285 < uint32(jF) {
		dq = aj
		goto F
	}
	bE = g5 & 255
	if base.B2i32(bE != 95)&base.B2i32(bE != 45) != 0 {
		aE = ai
		ak = aD
		aF = j
		aG = bE
		aH = g3
		aI = g
		aJ = jF
		aK = aj
		aL = bC
		aM = bD
		aN = P
		k = r
		aO = K
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dr == 0 {
		g7 = bE
		g8 = dr
		g9 = aj
		ha = bC
		hb = bD
		goto G
	}
	jG = 1
	jH = bC + jG
	g6 = bD - jG
	if g6 != 0 {
		dm = dr
		gW = aj
		dn = jH
		gX = g6
		goto cK
	}
	g7 = bE
	g8 = dr
	g9 = aj
	ha = jH
	hb = g6
G:
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	ds = ai + g
	dt = aD - g
	hc = g7
	du = lW | 2048
	hd = g8
	he = g9
	hf = ha
	hg = hb
	goto a8
cL:
	jA = bA
	goto cM
cN:
	jB = bA
	gY = gW
	gZ = dn
	do = gX
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == 1 {
		g7 = jB
		g8 = dm
		g9 = gY
		ha = gZ
		hb = do
		goto G
	}
	g0 = 1
	jC = do - g0
	g1 = gZ + g0
	bB = int32(*(*int8)(unsafe.Add(a, uint32(g1))))
	jD = bB | 32
	g2 = gY + g0
	lV = int32(*(*int8)(unsafe.Add(a, uint32(g2))))
	if uint32(bB-91) < 4294967270 {
		goto cQ
	}
	jE = jD
cR:
	if lV == jE {
		jB = bB
		gY = g2
		gZ = g1
		do = jC
		goto cP
	}
	dp = bB
	g3 = jD
	g4 = g2
	bC = g1
	bD = jC
	goto cO
cQ:
	jE = bB
	goto cR
a9:
	m.StepsLeft = b - 1
	lY = Fn5072(m, ds, dt, du)
	a = m.M
	b = m.StepsLeft
	lZ = m.G1
	if lZ == 1 {
		s = ds
		t = dt
		u = j
		v = hc
		w = du
		x = g
		y = hd
		z = he
		A = hf
		B = hg
		C = r
		D = K
		E = 8
		goto a
	}
	hh = lY
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(j))) = hh
	L = r
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	dv = k + 16
	goto bd
be:
	dw = 0
	l6 = m.G1
	if l6 == 2 {
		goto cS
	}
	dx = 16915379
	bG = dv
	jI = dw
	jJ = dw
	jK = dw
cT:
	mg = m.G1
	if mg == 2 {
		goto cU
	}
	hi = dw
cV:
	mn = m.G1
	if mn == 0 {
		goto cW
	}
	T = jI
	hj = jJ
cX:
	mr = m.G1
	if mr == 0 {
		goto cY
	}
	dy = hj
	hk = jK
cZ:
	mu = m.G1
	jM = 0
	if base.B2i32(mu == jM)|base.B2i32(hi == jM) != 0 {
		goto c0
	}
	hl = bG
c1:
	mx = m.G1
	if mx == 0 {
		goto c2
	}
	hm = dx
	hn = hl
	ho = dy
c3:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(hi == 1) != 0 {
		goto c4
	}
H:
	mD = m.G1
	if mD == 0 {
		goto c5
	}
I:
	mN = m.G1
	if mN == 1 {
		s = dv
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 9
		goto a
	}
	goto bf
cS:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 20
	ma = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ma)))
	mb = *(*int32)(unsafe.Add(a, uint32(bF)))
	mc = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	md = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	me = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dx = mb
	bG = mf
	jI = mc
	jJ = md
	jK = me
	goto cT
J:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = jR
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = jO
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = jQ
	*(*int32)(unsafe.Add(a, uint32(bH)+16)) = hk
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 20
	goto I
cU:
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj - 4
	mk = m.G2
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	hi = mm
	goto cV
cW:
	mo = m.G0
	jL = mo - 16
	m.G0 = jL
	m.StepsLeft = b - 1
	mp = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	T = jL
	hj = base.B2i32(mq == 2)
	goto cX
cY:
	if hj != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bG
	m.StepsLeft = b - 1
	ms = Fn6351(m, T+8)
	a = m.M
	b = m.StepsLeft
	mt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dy = ms
	hk = mt
	goto cZ
c0:
	jN = 0
	m.StepsLeft = b - 1
	mv = Fn2318(m, jN, dy, hk, dx, bG)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		jO = dx
		jP = bG
		jQ = dy
		jR = jN
		goto J
	}
	hl = mv
	goto c1
c2:
	my = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = hl
	mz = *(*int32)(unsafe.Add(a, _consts[2]))
	hm = my
	hn = mz
	ho = T + 12
	goto c3
c4:
	hp = 1
	m.StepsLeft = b - 1
	mB = Fn6250(m, hm, hn, hp, ho)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == hp {
		jO = hm
		jP = hn
		jQ = ho
		jR = hp
		goto J
	}
	goto H
c5:
	m.G0 = T + 16
	goto I
bg:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17933776
	*(*int32)(unsafe.Add(a, uint32(k))) = 66
	goto bh
bi:
	dz = 0
	mQ = m.G1
	if mQ == 2 {
		goto c6
	}
	dA = 16914007
	bJ = k
	jS = dz
	jT = dz
	jU = dz
c7:
	m0 = m.G1
	if m0 == 2 {
		goto c8
	}
	hq = dz
c9:
	m7 = m.G1
	if m7 == 0 {
		goto da
	}
	U = jS
	hr = jT
db:
	nb = m.G1
	if nb == 0 {
		goto dc
	}
	dB = hr
	hs = jU
dd:
	ne = m.G1
	jW = 0
	if base.B2i32(ne == jW)|base.B2i32(hq == jW) != 0 {
		goto de
	}
	ht = bJ
df:
	nh = m.G1
	if nh == 0 {
		goto dg
	}
	hu = dA
	hv = ht
	hw = dB
dh:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(hq == 1) != 0 {
		goto di
	}
K:
	nn = m.G1
	if nn == 0 {
		goto dj
	}
L:
	nx = m.G1
	if nx == 1 {
		s = dv
		t = ak
		u = aF
		v = aG
		w = aH
		x = aI
		y = aJ
		z = aK
		A = aL
		B = aM
		C = k
		D = aO
		E = 10
		goto a
	}
	goto bj
c6:
	mR = m.G2
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mT - 20
	mU = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = *(*int32)(unsafe.Add(a, uint32(bI)))
	mW = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	mX = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	mZ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	dA = mV
	bJ = mZ
	jS = mW
	jT = mX
	jU = mY
	goto c7
M:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = j1
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = jY
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = jZ
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = j0
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = hs
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 20
	goto L
c8:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	hq = m6
	goto c9
da:
	m8 = m.G0
	jV = m8 - 16
	m.G0 = jV
	m.StepsLeft = b - 1
	m9 = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	U = jV
	hr = base.B2i32(na == 2)
	goto db
dc:
	if hr != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bJ
	m.StepsLeft = b - 1
	nc = Fn6351(m, U+8)
	a = m.M
	b = m.StepsLeft
	nd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = nc
	hs = nd
	goto dd
de:
	jX = 0
	m.StepsLeft = b - 1
	nf = Fn2318(m, jX, dB, hs, dA, bJ)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		jY = dA
		jZ = bJ
		j0 = dB
		j1 = jX
		goto M
	}
	ht = nf
	goto df
dg:
	ni = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ht
	nj = *(*int32)(unsafe.Add(a, _consts[2]))
	hu = ni
	hv = nj
	hw = U + 12
	goto dh
di:
	hx = 1
	m.StepsLeft = b - 1
	nl = Fn6250(m, hu, hv, hx, hw)
	a = m.M
	b = m.StepsLeft
	nm = m.G1
	if nm == hx {
		jY = hu
		jZ = hv
		j0 = hw
		j1 = hx
		goto M
	}
	goto K
dj:
	m.G0 = U + 16
	goto L
bk:
	m.G0 = L + 32
	goto bl
}
func Fn5422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e7, e8, e9, fa, fb, I, fc, fd, fe, ff, fg, x, s, cl, cm int32
	var a8, fh, fi, fj, fk, fl, fm, fn, j, fo, fp, aq, f, ar, fq, cn int32
	var co, cp, a9, ba, fr, cq, fs, ft, bb, fu, y, cr, fv, fw, cs, ct int32
	var as, at, fx, cu, fy, fz, cv, fA, cw, t, fB, bc, cx, fC, fD, au int32
	var fE, bd, av, fF, fG, cy, cz, aw, C, fH, cA, fI, fJ, fK, cB, ax int32
	var fL, be, cC, fM, fN, J, cD, fO, ay, bf, fP, az, fQ, fR, fS, fT int32
	var fU, bg, fV, fW, fX, K, cE, cF, fY, fZ, f0, f1, f2, f3, f4, L int32
	var f5, f6, cG, cH, z, cI, N, f7, f8, f9, cJ, ga, gb, bh, gc, aA int32
	var gd, O, ge, gf, cK, gg, aB, gh, cL, gi, aC, gj, gk, gl, bi, gm int32
	var bj, gn, gp, gq, aD, aE, aF, gr, gs, gt, gu, gv, gw, bk, gx, gy int32
	var gz, cM, gA, u, gB, bl, cN, gC, cO, P, gD, A, cP, gE, cQ, gF int32
	var cR, gG, cS, bm, Q, aG, aH, gH, gI, gJ, gK, gL, gM, aI, gN, gO int32
	var gP, gQ, i, g, B, cT, gR, gS, gT, gU, gV, gW, gX, bn, gY, gZ int32
	var bo, g0, bp, bq, R, S, cU, cV, g1, cW, br, cX, T, g2, g3, cY int32
	var g4, c, bs, cZ, g5, D, g6, c0, l, g7, g8, bt, U, bu, bv, g9 int32
	var d, V, W, c1, c2, c3, c4, ha, c5, X, hb, c6, c7, c8, c9, da int32
	var hc, db, Y, hd, dc, dd, de, df, dg, he, dh, Z, hf, di, dj, dk int32
	var dl, hg, dm, hh, bw, dn, do, dp, hi, dq, aa, bx, hj, e, ab, ac int32
	var dr, ds, dt, du, hk, dv, ad, hl, dw, dx, dy, dz, dA, hm, dB, ae int32
	var hn, dC, dD, dE, dF, dG, ho, dH, af, hp, dI, dJ, dK, dL, hq, dM int32
	var hr, by, dN, dO, dP, hs, dQ, ht, bz, bA, dR, hu, hv, dS, bB, dT int32
	var dU, bC, bD, dV, hw, hx, dW, bE, dX, dY, dZ, d0, d1, hy, bF, hz int32
	var d2, hA, hB, hC, hD, hE, ag, hF, hG, hH, hI, hJ, aJ, aK, d3, bG int32
	var d4, hK, hL, hM, hN, hO, hP, hQ, bH, hR, hS, d5, aL, E, hT, d6 int32
	var hU, hV, aM, hW, hX, d7, hY, d8, hZ, bI, bJ, d9, h0, h1, ea, bK int32
	var eb, ec, ed, bL, ee, ef, h2, h3, h4, h5, h6, h7, ah, h8, h9, ia int32
	var eg, ib, bM, ic, ai, bN, id, ie, bO, ig, ih, ii, ij, ik, aj, il int32
	var im, in, io, ip, aN, aO, eh, ei, bP, iq, ir, is, it, iu, iv, iw int32
	var bQ, ix, iy, ej, F, aP, iz, ek, iA, iB, aQ, iC, iD, el, iE, em int32
	var iF, bR, bS, en, iG, iH, eo, bT, ep, eq, er, bU, es, et, iI, iJ int32
	var iK, iL, iM, iN, ak, iO, iP, iQ, eu, ev, iR, bV, iS, v, iT, iU int32
	var bW, bX, ew, iV, ex, bY, bZ, b0, aR, ey, b1, b2, b3, aS, ez, aT int32
	var aU, iW, eA, eB, eC, eD, eE, iX, iY, iZ, i0, i1, i2, aV, i3, i4 int32
	var i5, G, i6, h, i7, i8, i9, aW, ja, aX, jb, eF, aY, jc, b4, H int32
	var eG, eH, eI, eJ, b5, eK, eL, eM, b6, eN, eO, jd, al, eP, je, aZ int32
	var a0, a1, jf, jg, jh, b7, ji, eQ, b8, eR, eS, jj, b9, ca, cb, cc int32
	var jk, jl, jm, a2, jn, jo, jp, eT, cd, ce, cf, jq, jr, js, a3, a4 int32
	var jt, ju, jv, a5, am, an, ao, jw, jx, a6, jy, jz, jA, eU, eV, eW int32
	var eX, jB, jC, eY, cg, eZ, e0, jD, ch, jE, jF, jG, jH, jI, jJ, e1 int32
	var jK, jL, a7, ci, jM, jN, jO, jP, jQ, jR, jS, cj, jT, e2, jU, jV int32
	var ck, jW, e3, jX, jY, e4, e5, jZ, j0, j1, j2, j3, j4, e6, j5, j6 int32
	var j7, j8, j9, n, o, p, q, r, ka, kb, kc, kd, ke, kf, ap, kg int32
	var kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, w, ks, kt, ku, kv, kw, kx int64
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH int64
	_ = iV
	k = 0
	e7 = m.G1
	if e7 == 2 {
		goto A
	}
	x = l0
	s = l1
	cl = k
	cm = k
	a8 = k
B:
	fh = m.G1
	if fh == 2 {
		goto C
	}
	j = k
D:
	fo = m.G1
	if fo == 0 {
		goto E
	}
	f = cl
	ar = cm
F:
	fq = m.G1
	if fq == 0 {
		goto G
	}
	ba = ar
H:
	fr = m.G1
	cq = 0
	if base.B2i32(fr == cq)|base.B2i32(j == cq) != 0 {
		goto I
	}
	bb = s
J:
	fu = m.G1
	if fu == 0 {
		goto K
	}
L:
	y = bb
	cr = ba
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	as = cr
	at = a8
O:
	fx = m.G1
	if as != 0 {
		goto P
	}
	cu = 1
Q:
	if cu != 0 {
		goto R
	}
	t = at
S:
	fB = m.G1
	if fB == 0 {
		goto T
	}
	bd = x
	av = as
U:
	fF = m.G1
	if fF == 0 {
		goto V
	}
	aw = bd
	C = av
W:
	fH = m.G1
	if C != 0 {
		goto X
	}
	cA = 1
Y:
	if cA != 0 {
		goto Z
	}
	ax = aw
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	ay = ax
	bf = y
ac:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(j == 3) != 0 {
		goto ad
	}
	u = t
ae:
	gB = m.G1
	if gB == 0 {
		goto af
	}
	Q = ay
	aG = bf
	aH = C
ag:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(j == 4) != 0 {
		goto ah
	}
	h = aG
ai:
	i7 = m.G1
	if i7 == 0 {
		goto aj
	}
	aZ = Q
	a0 = aH
	a1 = u
ak:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(j == 5) != 0 {
		goto al
	}
	b7 = h
am:
	ji = m.G1
	if ji == 0 {
		goto an
	}
	b9 = aZ
	ca = b7
	cb = a0
	cc = a1
ao:
	jk = m.G1
	if jk == 0 {
		goto ap
	}
	a2 = b9
aq:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(j == 6) != 0 {
		goto ar
	}
as:
	jp = m.G1
	if jp == 0 {
		goto at
	}
	eT = a2
	cd = ca
	ce = cb
	cf = cc
au:
	jq = m.G1
	if jq == 0 {
		goto av
	}
	a3 = eT
	a4 = cd
aw:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(j == 7) != 0 {
		goto ax
	}
ay:
	jv = m.G1
	if jv == 0 {
		goto az
	}
	a5 = a3
	am = a4
	an = ce
	ao = cf
g:
	jw = m.G1
	if jw == 0 {
		goto aA
	}
	a6 = a5
aB:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(j == 8) != 0 {
		goto aC
	}
aD:
	jA = m.G1
	if jA == 0 {
		goto aE
	}
	eU = a6
	eV = am
	eW = an
	eX = ao
aF:
	jB = m.G1
	if jB == 0 {
		goto aG
	}
	ch = eV
aH:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(j == 9) != 0 {
		goto aI
	}
aJ:
	j9 = m.G1
	if j9 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(I)))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	x = fc
	s = fg
	cl = fd
	cm = fe
	a8 = ff
	goto B
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = r
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = n
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = q
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 20
	m.StepsLeft = b
	return 0
C:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	j = fn
	goto D
E:
	fp = m.G0
	aq = fp - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = x
	f = aq
	ar = base.B2i32(s == 0)
	goto F
G:
	if ar != 0 {
		a9 = ar
		goto j
	}
	cn = s & 3
	if cn != 0 {
		a9 = cn
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	cp = base.B2i32(co&31 == 5)
	if co&31 == 5 {
		y = s
		cr = cp
		goto M
	}
	a9 = cp
j:
	ba = a9
	goto H
I:
	m.StepsLeft = b - 1
	fs = Fn4071(m, s, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		n = x
		o = s
		p = ba
		q = a8
		r = 0
		goto a
	}
	bb = fs
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bb
	goto L
N:
	fw = *(*int32)(unsafe.Add(a, uint32(x)))
	cs = 127
	ct = int32(uint32(fw)>>22) & cs
	as = base.B2i32(ct != cs)
	at = ct
	goto O
P:
	cu = fx
	goto Q
R:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(j == 1) != 0 {
		goto aL
	}
	cw = at
aM:
	t = cw
	goto S
aL:
	m.StepsLeft = b - 1
	fz = Fn1944(m, x)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fA = m.G1
	if fA == cv {
		n = x
		o = y
		p = as
		q = at
		r = cv
		goto a
	}
	cw = fz
	goto aM
T:
	bc = 0
	if t < bc {
		au = bc
		goto k
	}
	cx = t & 16777215
	fC = *(*int32)(unsafe.Add(a, _consts[45]))
	if fC <= cx {
		au = bc
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(cx*12)+uint32(_consts[46])))
	au = fD
k:
	fE = *(*int32)(unsafe.Add(a, uint32(au+12)))
	bd = au
	av = base.B2i32(2 <= fE)
	goto U
V:
	if av != 0 {
		b9 = bd
		ca = y
		cb = av
		cc = t
		goto ao
	}
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = 127
	cz = int32(uint32(fG)>>22) & cy
	aw = cz
	C = base.B2i32(cz != cy)
	goto W
X:
	cA = fH
	goto Y
Z:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(j == 2) != 0 {
		goto aN
	}
	cB = aw
aO:
	ax = cB
	goto aa
aN:
	m.StepsLeft = b - 1
	fJ = Fn1944(m, y)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		n = aw
		o = y
		p = C
		q = t
		r = 2
		goto a
	}
	cB = fJ
	goto aO
ab:
	be = 0
	if ax < be {
		J = be
		goto l
	}
	cC = ax & 16777215
	fM = *(*int32)(unsafe.Add(a, _consts[45]))
	if fM <= cC {
		J = be
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cC*12)+uint32(_consts[46])))
	J = fN
l:
	cD = *(*int32)(unsafe.Add(a, uint32(J+12)))
	fO = base.B2i32(2 <= cD)
	if 2 <= cD {
		eT = fO
		cd = J
		ce = C
		cf = t
		goto au
	}
	ay = f + 28
	bf = J
	goto ac
ad:
	az = 0
	fQ = m.G1
	if fQ == 2 {
		goto aP
	}
	K = ay
	cE = az
	cF = az
aQ:
	fY = m.G1
	if fY == 2 {
		goto aR
	}
	L = az
aS:
	f5 = m.G1
	if f5 == 0 {
		goto aT
	}
	z = cE
	cI = az
	N = cF
aU:
	f7 = m.G1
	if f7 == 0 {
		goto aV
	}
aW:
	f9 = m.G1
	cJ = 0
	if base.B2i32(f9 == cJ)|base.B2i32(L == cJ) != 0 {
		goto aX
	}
	bh = z
aY:
	gc = m.G1
	if gc == 0 {
		goto aZ
	}
a0:
	aA = bh
a1:
	gd = m.G1
	if gd != 0 {
		goto a2
	}
	O = N + 12
a3:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(L == 1) != 0 {
		goto a4
	}
	aB = aA
a5:
	gh = m.G1
	if gh == 0 {
		goto a6
	}
	aC = aB
a7:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(L == 2) != 0 {
		goto a8
	}
a9:
	gl = m.G1
	if gl == 0 {
		goto ba
	}
	bi = aC
bb:
	gm = m.G1
	if gm == 0 {
		goto bc
	}
	bj = bi
bd:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(L == 3) != 0 {
		goto be
	}
bf:
	gq = m.G1
	if gq == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gA = m.G1
	if gA == 1 {
		n = ay
		o = bf
		p = C
		q = t
		r = 3
		goto a
	}
	u = cM
	goto ae
aP:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)))
	fW = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	K = fV
	cE = fW
	cF = fX
	goto aQ
d:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aF
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aD
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = N
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	cM = 0
	goto m
aR:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	L = f4
	goto aS
aT:
	f6 = m.G0
	cG = f6 - 16
	m.G0 = cG
	cH = *(*int32)(unsafe.Add(a, uint32(K)))
	z = cH
	cI = base.B2i32(cH == 0)
	N = cG
	goto aU
aV:
	if cI != 0 {
		goto n
	}
	if z&3 != 0 {
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if f8&31 == 5 {
		aA = z
		goto a1
	}
n:
	goto aW
aX:
	m.StepsLeft = b - 1
	ga = Fn4071(m, z, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		aD = K
		aE = z
		aF = 0
		goto d
	}
	bh = ga
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	goto a0
a2:
	O = K
	goto a3
a4:
	m.StepsLeft = b - 1
	gf = Fn5298(m, aA, O)
	a = m.M
	b = m.StepsLeft
	cK = 1
	gg = m.G1
	if gg == cK {
		aD = O
		aE = aA
		aF = cK
		goto d
	}
	aB = gf
	goto a5
a6:
	if aB != 0 {
		bi = aB
		goto bb
	}
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	gi = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if gi != 0 {
		bj = cL
		goto bd
	}
	aC = cL
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2311(m, aC, 16844527, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		aD = O
		aE = aC
		aF = 2
		goto d
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.G0 = N + 16
	cM = bi
	goto m
be:
	m.StepsLeft = b - 1
	Fn2311(m, bj, 16817025, 0)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		aD = O
		aE = bj
		aF = 3
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cN = bl + 12
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	cO = 0
	P = base.B2i32(gC&32 == cO)
	if P == cO {
		goto bh
	}
	A = cN
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	gE = base.B2i32(cP < 2)
	if cP < 2 {
		a5 = gE
		am = A
		an = P
		ao = u
		goto g
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	gF = base.B2i32(cQ == 0)
	if cQ == 0 {
		a5 = gF
		am = A
		an = P
		ao = u
		goto g
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	gG = base.B2i32(cR == 0)
	if cR == 0 {
		a5 = gG
		am = A
		an = P
		ao = u
		goto g
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cS
	bm = f - 272
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm))) = cS
	Q = bm
	aG = A
	aH = P
	goto ag
bh:
	gD = *(*int32)(unsafe.Add(a, uint32(cN)))
	A = gD
	goto bi
ah:
	gI = m.G1
	if gI == 2 {
		goto bj
	}
	i = u
	g = aG
	B = Q
	cT = k
bk:
	gR = m.G1
	if gR == 2 {
		goto bl
	}
	bn = k
bm:
	gY = m.G1
	if gY == 0 {
		goto bn
	}
	bo = cT
bo:
	g0 = m.G1
	if g0 == 0 {
		goto bp
	}
	cX = k
	T = bo
bq:
	g2 = m.G1
	if g2 == 0 {
		goto br
	}
	bF = T
bs:
	hz = m.G1
	d2 = 0
	if base.B2i32(hz == d2)|base.B2i32(bn == d2) != 0 {
		goto bt
	}
	bM = i
bu:
	ic = m.G1
	if ic == 0 {
		G = bM
		goto c
	}
	ai = bM
	bN = bF
bv:
	id = m.G1
	if base.B2i32(id == 0)&base.B2i32(bN != 36) != 0 {
		v = ai
		goto b
	}
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(bn == 1) != 0 {
		goto bw
	}
	bV = ai
bx:
	iS = m.G1
	if iS == 0 {
		G = bV
		goto c
	}
	v = bV
b:
	iT = m.G1
	if iT == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i6 = m.G1
	if i6 == 1 {
		n = Q
		o = aG
		p = aH
		q = u
		r = 4
		goto a
	}
	h = G
	goto ai
bj:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aI)))
	gO = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	i = gN
	g = gO
	B = gP
	cT = gQ
	goto bk
o:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = eE
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = eC
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = eD
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 16
	G = 0
	goto c
bl:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bn = gX
	goto bm
bn:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bo = base.B2i32(gZ != 36)
	goto bo
bp:
	if bo != 0 {
		v = i
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bp == 0 {
		v = i
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bq == 0 {
		v = i
		goto b
	}
	if bp != 49 {
		goto p
	}
	if bq != 36 {
		goto p
	}
	R = m.G0
	S = R + -64
	m.G0 = S
	cU = 16915470
	m.StepsLeft = b - 1
	cV = Fn7197(m, i, g, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g1 = Fn7197(m, 18539728, 18539746, S)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		br = cU
		goto q
	}
	if S != g1 {
		br = cU
		goto q
	}
	kj = *(*int64)(unsafe.Add(a, uint32(S)))
	kk = *(*int64)(unsafe.Add(a, uint32(R+-56)))
	kl = *(*int64)(unsafe.Add(a, uint32(R+-48)))
	km = *(*int64)(unsafe.Add(a, uint32(R+-40)))
	kn = *(*int64)(unsafe.Add(a, uint32(R+-37)))
	if kj^3487021285679313188|(kk^7449887514463253041)|(kl^6227182413403472952|(km^7960493104308712499))|(kn^13874112201641287) == 0 {
		goto bz
	}
	cW = 16915470
bA:
	br = cW
q:
	m.G0 = S - -64
	G = br
	goto c
p:
	cX = bp - 50
	T = bq
	goto bq
bz:
	cW = cV
	goto bA
br:
	switch cX {
	case 0:
		goto bB
	default:
		v = i
		goto b
	case 3:
	case 4:
		ai = i
		bN = T
		goto bv
	}
	hy = base.B2i32(T != 36)
	if T != 36 {
		v = i
		goto b
	}
	bF = hy
	goto bs
bB:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if g3 != 36 {
		v = i
		goto b
	}
	cY = 0
	g4 = m.G0
	c = g4 - 416
	m.G0 = c
	m.StepsLeft = b - 1
	bs = Fn7200(m, i, g, B, 16)
	a = m.M
	b = m.StepsLeft
	ko = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+342)) = ko
	kp = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = kp
	kq = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = kq
	kr = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = kr
	if bs != 0 {
		goto bC
	}
	D = 18539840
bD:
	w = 6148914691236517205
	*(*int64)(unsafe.Add(a, uint32(c)+404)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+398)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+390)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+382)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+374)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+366)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+358)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+350)) = w
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(g6)
	c0 = c + 350
	m.StepsLeft = b - 1
	l = Fn7200(m, 16777216, c+320, c0, 1)
	a = m.M
	b = m.StepsLeft
	if l != c0 {
		bt = cY
		goto r
	}
	ks = *(*int64)(unsafe.Add(a, uint32(l)))
	kt = *(*int64)(unsafe.Add(a, uint32(c)+320))
	ku = *(*int64)(unsafe.Add(a, uint32(l+8)))
	kv = *(*int64)(unsafe.Add(a, uint32(c+328)))
	kw = *(*int64)(unsafe.Add(a, uint32(l+16)))
	kx = *(*int64)(unsafe.Add(a, uint32(c+336)))
	ky = *(*int64)(unsafe.Add(a, uint32(l+21)))
	kz = *(*int64)(unsafe.Add(a, uint32(c+341)))
	if ks^kt|(ku^kv)|(kw^kx|(ky^kz)) != 0 {
		bt = cY
		goto r
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(l+61))))
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(D+32))))
	kA = *(*int64)(unsafe.Add(a, uint32(l)+29))
	kB = *(*int64)(unsafe.Add(a, uint32(D)))
	kC = *(*int64)(unsafe.Add(a, uint32(l+37)))
	kD = *(*int64)(unsafe.Add(a, uint32(D+8)))
	kE = *(*int64)(unsafe.Add(a, uint32(l+45)))
	kF = *(*int64)(unsafe.Add(a, uint32(D+16)))
	kG = *(*int64)(unsafe.Add(a, uint32(l+53)))
	kH = *(*int64)(unsafe.Add(a, uint32(D+24)))
	bt = base.B2i32(base.I64_extend_i32_u(g7^g8)&65535|(kA^kB|(kC^kD)|(kE^kF|(kG^kH))) == 0)
r:
	U = 16907145
	bu = c + 160
	bv = 0
	g9 = m.G0
	d = g9 - 16
	V = U
	W = bv
	c1 = bv
	c2 = bv
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c3
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c4
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	c5 = c3 << 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c5
	if ha != 0 {
		goto bF
	}
	X = U
bG:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c6 = c5 | hb
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c6
	c7 = 8
	c8 = c4 << (uint(c7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c8
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	da = c8 | c9
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = da
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	db = c6 << (uint(c7) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	if hc != 0 {
		goto bH
	}
	Y = U
bI:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dc = db | hd
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dc
	dd = 8
	de = da << (uint(dd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	df = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	dg = de | df
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dg
	he = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	dh = dc << (uint(dd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dh
	if he != 0 {
		goto bJ
	}
	Z = U
bK:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	di = dh | hf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = di
	dj = dg << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dj
	dk = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	dl = dj | dk
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dm = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c+240+W))) = dm
	hh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(bu+W))) = dm ^ hh
	bw = di ^ dl | c1
	if hg != 0 {
		goto bL
	}
	dn = U
bM:
	do = (dk|(c9|df))&128 | c2
	dp = W + 4
	if dp != 72 {
		V = dn
		W = dp
		c1 = bw
		c2 = do
		goto bE
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bu)))
	dq = 65536
	*(*int32)(unsafe.Add(a, uint32(bu))) = hi ^ (dq-(bw&65535|int32(uint32(bw)>>16)))&(dq&(do<<9))
	aa = 16907145
	bx = 0
	hj = m.G0
	e = hj - 16
	ab = aa
	ac = bx
	dr = bx
	ds = bx
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dt
	du = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = du
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	dv = dt << 8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dv
	if hk != 0 {
		goto bO
	}
	ad = aa
bP:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	dw = dv | hl
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dw
	dx = 8
	dy = du << (uint(dx) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dy
	dz = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	dA = dy | dz
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dA
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	dB = dw << (uint(dx) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dB
	if hm != 0 {
		goto bQ
	}
	ae = aa
bR:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dC = dB | hn
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dC
	dD = 8
	dE = dA << (uint(dD) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dE
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	dG = dE | dF
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dG
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dH = dC << (uint(dD) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dH
	if ho != 0 {
		goto bS
	}
	af = aa
bT:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	dI = dH | hp
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dI
	dJ = dG << 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dJ
	dK = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	dL = dJ | dK
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dL
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	dM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(c+80+ac))) = dM
	hr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = dM ^ hr
	by = dI ^ dL | dr
	if hq != 0 {
		goto bU
	}
	dN = aa
bV:
	dO = (dK|(dz|dF))&128 | ds
	dP = ac + 4
	if dP != 72 {
		ab = dN
		ac = dP
		dr = by
		ds = dO
		goto bN
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hs ^ (65536-(by&65535|int32(uint32(by)>>16)))&(131072&(dO<<9))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = dQ ^ 65536
	if bt == 0 {
		goto h
	}
	if dQ != -610444868 {
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if ht != 859059456 {
		goto h
	}
	bz = c + 240
	bA = c + 80
	dR = 72
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dS = hu - hv
	if dS != 0 {
		dU = dS
		goto bX
	}
	bB = 1
	dT = dR - bB
	if dT != 0 {
		bz = bz + bB
		bA = bA + bB
		dR = dT
		goto bW
	}
	dU = 0
bX:
	if dU == 0 {
		goto bY
	}
h:
	d1 = 16915470
bZ:
	m.G0 = c + 416
	G = d1
	goto c
bC:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+322)) = uint8(cZ)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[56]))))
	D = g5&1*34 + 18539840
	goto bD
bF:
	X = V + 1
	goto bG
bH:
	Y = X + 1
	goto bI
bJ:
	Z = Y + 1
	goto bK
bL:
	dn = Z + 1
	goto bM
bO:
	ad = ab + 1
	goto bP
bQ:
	ae = ad + 1
	goto bR
bS:
	af = ae + 1
	goto bT
bU:
	dN = af + 1
	goto bV
bY:
	bC = c + 160
	bD = c
	dV = 72
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dW = hw - hx
	if dW != 0 {
		dY = dW
		goto b1
	}
	bE = 1
	dX = dV - bE
	if dX != 0 {
		bC = bC + bE
		bD = bD + bE
		dV = dX
		goto b0
	}
	dY = 0
b1:
	if dY != 0 {
		goto b2
	}
	dZ = bs
b3:
	if bs != 0 {
		goto b4
	}
	d0 = 16915470
b5:
	d1 = d0
	goto bZ
b2:
	dZ = 16915470
	goto b3
b4:
	d0 = dZ
	goto b5
bt:
	hA = m.G1
	if hA == 2 {
		goto b6
	}
	aJ = g
	aK = B
	d3 = k
	bG = i
	d4 = k
b7:
	hK = m.G1
	if hK == 2 {
		goto b8
	}
	bH = k
b9:
	hR = m.G1
	if hR == 0 {
		goto ca
	}
	aL = d3
	E = d4
cb:
	hT = m.G1
	d6 = 0
	if base.B2i32(hT == d6)|base.B2i32(bH == d6) != 0 {
		goto cc
	}
	aM = aK
cd:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(bH == 1) != 0 {
		goto ce
	}
	d8 = aJ
cf:
	hZ = m.G1
	if hZ == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		eC = i
		eD = bF
		eE = 0
		goto o
	}
	bM = eg
	goto bu
b6:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 20
	hE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(ag)))
	hG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aJ = hJ
	aK = hG
	d3 = hI
	bG = hF
	d4 = hH
	goto b7
t:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = ef
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aL
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 20
	eg = 0
	goto s
b8:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 4
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	bH = hQ
	goto b9
ca:
	hS = m.G0
	d5 = hS - 128
	m.G0 = d5
	aL = 16915470
	E = d5
	goto cb
cc:
	m.StepsLeft = b - 1
	hU = Fn7206(m, bG, aJ, aK)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		ee = aK
		ef = 0
		goto t
	}
	aM = hU
	goto cd
ce:
	m.StepsLeft = b - 1
	hX = Fn7206(m, 18551088, 18551120, E)
	a = m.M
	b = m.StepsLeft
	d7 = 1
	hY = m.G1
	if hY == d7 {
		ee = aM
		ef = d7
		goto t
	}
	d8 = hX
	goto cf
cg:
	if aM == 0 {
		bL = aL
		goto u
	}
	if d8 != E {
		bL = aL
		goto u
	}
	bI = E
	bJ = 18551152
	d9 = 73
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	ea = h0 - h1
	if ea != 0 {
		ec = ea
		goto ci
	}
	bK = 1
	eb = d9 - bK
	if eb != 0 {
		bI = bI + bK
		bJ = bJ + bK
		d9 = eb
		goto ch
	}
	ec = 0
ci:
	if ec != 0 {
		goto cj
	}
	ed = aM
ck:
	bL = ed
u:
	m.G0 = E + 128
	eg = bL
	goto s
cj:
	ed = 16915470
	goto ck
bw:
	bO = 0
	ig = m.G1
	if ig == 2 {
		goto cl
	}
	aN = g
	aO = B
	eh = bO
	ei = bO
	bP = ai
cm:
	iq = m.G1
	if iq == 2 {
		goto cn
	}
	bQ = bO
co:
	ix = m.G1
	if ix == 0 {
		goto cp
	}
	F = eh
	aP = ei
cq:
	iz = m.G1
	ek = 0
	if base.B2i32(iz == ek)|base.B2i32(bQ == ek) != 0 {
		goto cr
	}
	aQ = aO
cs:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(bQ == 1) != 0 {
		goto ct
	}
	em = aN
cu:
	iF = m.G1
	if iF == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ev = 1
	iR = m.G1
	if iR == ev {
		eC = ai
		eD = bN
		eE = ev
		goto o
	}
	bV = eu
	goto bx
cl:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 20
	ik = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(aj)))
	im = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	aN = ip
	aO = im
	eh = in
	ei = io
	bP = il
	goto cm
w:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = et
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	iN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = es
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aP
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 20
	eu = 0
	goto v
cn:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bQ = iw
	goto co
cp:
	iy = m.G0
	ej = iy - 128
	m.G0 = ej
	F = ej
	aP = 16915470
	goto cq
cr:
	m.StepsLeft = b - 1
	iA = Fn7209(m, bP, aN, aO)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		es = aO
		et = 0
		goto w
	}
	aQ = iA
	goto cs
ct:
	m.StepsLeft = b - 1
	iD = Fn7209(m, 18551600, 18551632, F)
	a = m.M
	b = m.StepsLeft
	el = 1
	iE = m.G1
	if iE == el {
		es = aQ
		et = el
		goto w
	}
	em = iD
	goto cu
cv:
	if aQ == 0 {
		bU = aP
		goto x
	}
	if em != F {
		bU = aP
		goto x
	}
	bR = F
	bS = 18551664
	en = 116
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	eo = iG - iH
	if eo != 0 {
		eq = eo
		goto cx
	}
	bT = 1
	ep = en - bT
	if ep != 0 {
		bR = bR + bT
		bS = bS + bT
		en = ep
		goto cw
	}
	eq = 0
cx:
	if eq != 0 {
		goto cy
	}
	er = aQ
cz:
	bU = er
x:
	m.G0 = F + 128
	eu = bU
	goto v
cy:
	er = 16915470
	goto cz
by:
	iU = m.G0
	bW = iU - 32
	m.G0 = bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	ew = Fn7205(m, v, g, B)
	a = m.M
	b = m.StepsLeft
	iV = base.B2i32(bX == 95)
	if bX == 95 {
		goto cA
	}
	ex = 16780340
cB:
	m.StepsLeft = b - 1
	bY = Fn7205(m, 16784588, ex, bW)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto y
	}
	if bX == 95 {
		goto cC
	}
	bZ = 16900583
cD:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aR == 0 {
		aT = b0
		aU = aR
		goto i
	}
	if b0 != aR {
		aT = b0
		aU = aR
		goto i
	}
	ey = 1
	b1 = bY + ey
	b2 = bZ + ey
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if aS == 0 {
		aT = b3
		aU = aS
		goto i
	}
	ez = 1
	if b3 == aS {
		b1 = b1 + ez
		b2 = b2 + ez
		goto cE
	}
	aT = b3
	aU = aS
i:
	if ew == 0 {
		goto y
	}
	if aU-aT == 0 {
		eB = ew
		goto cF
	}
y:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if iW == 42 {
		goto cG
	}
	eA = 16915470
cH:
	eB = eA
cF:
	m.G0 = bW + 32
	G = eB
	goto c
cA:
	ex = 16777346
	goto cB
cC:
	bZ = 16881712
	goto cD
cG:
	eA = 16781611
	goto cH
aj:
	if h == 0 {
		eU = Q
		eV = h
		eW = aH
		eX = u
		goto aF
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[11]))
	if h&3 == 0 {
		H = h
		goto e
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i9 == 0 {
		goto cI
	}
	aW = h + 1
	if aW&3 == 0 {
		H = aW
		goto e
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ja == 0 {
		al = aW
		goto f
	}
	aX = h + 2
	if aX&3 == 0 {
		H = aX
		goto e
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jb == 0 {
		al = aX
		goto f
	}
	eF = 3
	aY = h + eF
	if aY&eF == 0 {
		H = aY
		goto e
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if jc == 0 {
		al = aY
		goto f
	}
	b4 = h + 4
	if b4&3 != 0 {
		al = b4
		goto f
	}
	H = b4
e:
	eG = H - 5
	eH = H - 4
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = 4
	eJ = eG + eI
	b5 = eH + eI
	eK = *(*int32)(unsafe.Add(a, uint32(b5)))
	eL = -2139062144
	if (16843008-eK|eK)&eL == eL {
		eG = eJ
		eH = b5
		goto cJ
	}
	eM = eJ
	b6 = b5
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = 1
	eO = eM + eN
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if jd != 0 {
		eM = eO
		b6 = b6 + eN
		goto cK
	}
	al = eO
f:
	eP = al - h
cL:
	je = *(*int32)(unsafe.Add(a, _consts[10]))
	aZ = je
	a0 = eP
	a1 = i8
	goto ak
cI:
	eP = 0
	goto cL
al:
	m.StepsLeft = b - 1
	jg = Fn5236(m, a1, h, a0, aZ)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		n = aZ
		o = h
		p = a0
		q = a1
		r = 5
		goto a
	}
	b7 = jg
	goto am
an:
	eQ = f + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	if b8 != 0 {
		goto cM
	}
cN:
	m.G0 = f + 32
	m.StepsLeft = b
	return b7
cM:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b8+16))) = eR
	eS = b8 + 8
	jj = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eR
	m.StepsLeft = b - 1
	Fn2673(m, jj)
	a = m.M
	b = m.StepsLeft
	goto cN
ap:
	jl = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = jl
	jm = *(*int32)(unsafe.Add(a, _consts[19]))
	a2 = jm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2311(m, a2, 16805631, f)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		n = a2
		o = ca
		p = cb
		q = cc
		r = 6
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	jr = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = jr
	js = *(*int32)(unsafe.Add(a, _consts[19]))
	a3 = f + 16
	a4 = js
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2311(m, a4, 16805631, a3)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		n = a3
		o = a4
		p = ce
		q = cf
		r = 7
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	jx = *(*int32)(unsafe.Add(a, _consts[19]))
	a6 = jx
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2311(m, a6, 16918168, 0)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		n = a6
		o = am
		p = an
		q = ao
		r = 8
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	jC = *(*int32)(unsafe.Add(a, _consts[38]))
	eY = f + 20
	cg = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	if cg != 0 {
		goto cO
	}
cP:
	ch = jC
	goto aH
cO:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(cg+16))) = eZ
	e0 = cg + 8
	jD = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ
	m.StepsLeft = b - 1
	Fn2673(m, jD)
	a = m.M
	b = m.StepsLeft
	goto cP
aI:
	jF = m.G1
	if jF == 2 {
		goto cQ
	}
	a7 = ch
	ci = 16785482
cR:
	jM = m.G1
	if jM == 2 {
		goto cS
	}
	cj = 0
cT:
	jT = m.G1
	e2 = 0
	if base.B2i32(jT == e2)|base.B2i32(cj == e2) != 0 {
		goto cU
	}
	ck = a7
cV:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(cj == 1) != 0 {
		goto cW
	}
cX:
	jY = m.G1
	if jY == 0 {
		goto cY
	}
cZ:
	j8 = m.G1
	if j8 == 1 {
		n = eU
		o = ch
		p = eW
		q = eX
		r = 9
		goto a
	}
	goto aJ
cQ:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 8
	jJ = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(e1)))
	jL = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	a7 = jK
	ci = jL
	goto cR
z:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = e5
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e4
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = ci
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 8
	goto cZ
cS:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	cj = jS
	goto cT
cU:
	m.StepsLeft = b - 1
	jU = Fn2404(m, a7, ci)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		e4 = a7
		e5 = 0
		goto z
	}
	ck = jU
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn2434(m, ck)
	a = m.M
	b = m.StepsLeft
	e3 = 1
	jX = m.G1
	if jX == e3 {
		e4 = ck
		e5 = e3
		goto z
	}
	goto cX
cY:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, di, dj, dk, dl, dm, g, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, f, ak, O, s, b6, b7, U, al int32
	var S, P, X, b8, t, u, ax, j, v, dE, dF, dG, dH, dI, dJ, dK int32
	var o, dL, dM, b9, bt, k, dN, bu, bv, dO, ca, bw, bx, by, dP, cb int32
	var cc, dQ, dR, cd, ce, cf, dS, cg, ch, Y, dT, dU, ci, cj, ay, az int32
	var dV, ck, dW, dX, cl, dY, cm, aA, dZ, bz, cn, d0, d1, aB, d2, aC int32
	var ah, l, d3, d4, d5, d6, co, p, d7, bA, d8, cp, cq, aD, Z, d9 int32
	var cr, cs, ct, bB, bC, ea, eb, ec, bD, ed, bE, aE, ee, ef, eg, aa int32
	var eh, aF, cu, ei, ej, cv, ek, aG, ab, ai, el, em, en, ac, eo, ep int32
	var am, eq, er, es, an, et, cw, cx, cy, e, q, c, bF, bG, d, T int32
	var eu, ev, ew, ad, ex, aH, ey, cz, cA, ez, ao, aI, eA, eB, eC, bH int32
	var eD, V, bI, bJ, eE, bK, cB, eF, aJ, eG, aK, n, h, aL, ap, W int32
	var eH, cC, N, bL, eI, aM, eJ, eK, eL, cD, aq, eM, cE, bM, bN, cF int32
	var aN, aO, bO, eN, aP, eO, eP, eQ, cG, cH, ar, eR, bP, aQ, bQ, cI int32
	var cJ, cK, cL, cM, cN, as, bR, Q, R, aj, eS, eT, eU, bS, eV, bT int32
	var bU, bV, aR, eW, aS, aT, ae, eX, eY, eZ, af, e0, at, e1, e2, au int32
	var bW, cO, cP, bX, aU, cQ, e3, aV, cR, e4, e5, cS, aW, bY, cT, cU int32
	var bZ, aX, aY, e6, av, b0, e7, aZ, b1, e8, cV, e9, fa, aw, ag, a0 int32
	var b2, cW, cX, cY, fb, cZ, c0, c1, c2, c3, c4, c5, c6, c7, b3, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, fc, b4, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, fd, fe, be, ff, fg, fh, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, fi, fj, b5, fk int32
	var fl, fm, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, fn, fo, fp, fq, fr, fs, i, ft, fu, fv int32
	r = 0
	di = m.G1
	if di == 2 {
		goto o
	}
	f = l0
	ak = l1
	O = l2
	s = l3
	b6 = r
	b7 = r
	U = r
	al = r
	S = r
	P = r
	X = r
	b8 = r
	t = r
	u = r
	ax = r
	j = r
	v = r
p:
	dE = m.G1
	if dE == 2 {
		goto q
	}
	o = r
r:
	dL = m.G1
	if dL == 0 {
		goto s
	}
	bt = b7
	k = b8
t:
	dN = m.G1
	if dN|bt == 0 {
		goto u
	}
	bw = ak
	bx = b6
	by = bt
v:
	dP = m.G1
	cb = 0
	if base.B2i32(dP == cb)|base.B2i32(o == cb) != 0 {
		goto w
	}
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	cd = bw
	ce = bx
	cf = by
z:
	dS = m.G1
	if dS == 0 {
		goto A
	}
B:
	cg = cd
	ch = ce
	Y = cf
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	ay = cg
	az = ch
E:
	dV = m.G1
	if az != 0 {
		goto F
	}
	ck = 1
G:
	if ck != 0 {
		goto H
	}
	aA = ay
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	aC = aA
	ah = az
	l = ax
K:
	d3 = m.G1
	if d3|aC != 0 {
		goto L
	}
	p = Y >> 1
M:
	d7 = m.G1
	if d7 != 0 {
		goto N
	}
	bA = base.B2i32(f == 2)
O:
	d8 = m.G1
	if d8 == 0 {
		goto P
	}
	aD = bA
	Z = Y
Q:
	d9 = m.G1
	if d9 == 0 {
		goto R
	}
	bC = aD
S:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(o == 3) != 0 {
		goto T
	}
	bD = Z
U:
	ed = m.G1
	if ed == 0 {
		goto V
	}
W:
	bE = bC
	aE = bD
X:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(o == 4) != 0 {
		goto Y
	}
	aa = ah
Z:
	eh = m.G1
	if eh == 0 {
		goto aa
	}
	aG = bE
	ab = aE
	ai = X
ab:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(o == 5) != 0 {
		goto ac
	}
	ac = aG
ad:
	eo = m.G1
	if eo == 0 {
		goto ae
	}
	am = U
af:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(o == 6) != 0 {
		goto ag
	}
	an = S
ah:
	et = m.G1
	if et != 0 {
		goto ai
	}
	if ab == 0 {
		b4 = f
		a1 = ac
		a2 = s
		a3 = aa
		a4 = ab
		a5 = am
		a6 = p
		a7 = an
		a8 = P
		a9 = ai
		ba = t
		bb = u
		bc = j
		bd = v
		goto c
	}
	cw = base.B2i32(ac == 0)
	if ac == 0 {
		b4 = f
		a1 = ac
		a2 = s
		a3 = aa
		a4 = ab
		a5 = cw
		a6 = p
		a7 = an
		a8 = P
		a9 = ai
		ba = t
		bb = u
		bc = j
		bd = v
		goto c
	}
	cx = cw
	cy = an ^ 1
aj:
	e = ac
	q = aa
	c = ab
	bF = cx
	bG = an
	d = ai
	T = cy
ak:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(o == 7) != 0 {
		goto al
	}
	ad = bG
am:
	ex = m.G1
	if ex != 0 {
		goto an
	}
	aH = base.B2i32(p < 0)
ao:
	ey = m.G1
	if ey == 0 {
		goto ap
	}
	ao = f
	aI = aH
aq:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(o == 8) != 0 {
		goto ar
	}
	bH = s
as:
	eD = m.G1
	if eD == 0 {
		c6 = ao
		c7 = e
		b3 = bH
		c8 = q
		c9 = c
		da = aI
		db = p
		dc = ad
		dd = T
		de = t
		df = u
		dg = j
		dh = v
		goto at
	}
	V = ao
	bI = bH
	bJ = aI
au:
	eE = m.G1
	if eE == 0 {
		goto av
	}
	aK = bI
	n = p
	h = ad
	aL = t
	ap = u
	W = v
aw:
	eH = m.G1
	if eH == 0 {
		goto ax
	}
	N = aK
	bL = bJ
ay:
	eI = m.G1
	if eI == 0 {
		goto az
	}
	aM = bL
aA:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(o == 9) != 0 {
		goto aB
	}
	cD = aM
aC:
	aq = cD
aD:
	eM = m.G1
	if eM == 0 {
		goto aE
	}
	aN = aq
	aO = aL
	bO = j
aF:
	eN = m.G1
	if eN == 0 {
		goto aG
	}
	aP = bO
aH:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(o == 10) != 0 {
		goto aI
	}
	cG = T
aJ:
	cH = aP
	ar = cG
aK:
	eR = m.G1
	if eR == 0 {
		goto aL
	}
	cI = N
	cJ = aN
	cK = ar
	cL = aO
	cM = ap
aM:
	cN = cI
	as = cJ
	bR = cK
	Q = cL
	R = cM
	aj = cH
aN:
	eS = m.G1
	if eS == 0 {
		goto aO
	}
	aS = cN
	aT = as
	ae = bR
aP:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(o == 11) != 0 {
		goto aQ
	}
	af = aS
aR:
	e0 = m.G1
	if e0 == 0 {
		goto aS
	}
	cZ = V
	c0 = e
	c1 = q
	c2 = c
	c3 = aT
	c4 = n
	c5 = h
aT:
	c6 = cZ
	c7 = c0
	b3 = af
	c8 = c1
	c9 = c2
	da = c3
	db = c4
	dc = c5
	dd = ae
	de = Q
	df = R
	dg = aj
	dh = W
at:
	fc = m.G1
	if fc == 0 {
		goto aU
	}
	b4 = c6
	a1 = c7
	a2 = b3
	a3 = c8
	a4 = c9
	a5 = da
	a6 = db
	a7 = dc
	a8 = dd
	a9 = d
	ba = de
	bb = df
	bc = dg
	bd = dh
c:
	fd = m.G1
	if fd == 0 {
		goto aV
	}
	be = b4
aW:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(o == 12) != 0 {
		goto aX
	}
aY:
	fh = m.G1
	if fh == 0 {
		goto aZ
	}
	bf = be
	bg = a1
	bh = a2
	bi = a3
	bj = a4
	bk = a5
	bl = a6
	bm = a7
	bn = a8
	bo = a9
	bp = ba
	bq = bb
	br = bc
	bs = bd
b:
	fi = m.G1
	if fi == 0 {
		goto a0
	}
	b5 = bf
a1:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(o == 13) != 0 {
		goto a2
	}
a3:
	fm = m.G1
	if fm == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 68
	dm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	du = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(g)+48))
	dz = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dA = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+60))
	dC = *(*int32)(unsafe.Add(a, uint32(g)+64))
	dD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = dn
	ak = dD
	O = do
	s = dp
	b6 = dq
	b7 = dr
	U = ds
	al = dt
	S = du
	P = dv
	X = dw
	b8 = dx
	t = dy
	u = dz
	ax = dA
	j = dB
	v = dC
	goto p
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = L
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = K
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 68
	m.StepsLeft = b
	return 0
q:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	o = dK
	goto r
s:
	dM = m.G0
	b9 = dM - 16
	m.G0 = b9
	bt = base.B2i32(f <= 0)
	k = b9
	goto t
u:
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	bv = base.B2i32(f == 1)
	if f == 1 {
		cd = ak
		ce = bv
		cf = bu
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dO
	ca = base.B2i32(f == 2)
	if f == 2 {
		cg = ca
		ch = bv
		Y = bu
		goto C
	}
	bw = ca
	bx = bv
	by = bu
	goto v
w:
	cc = 1
	m.StepsLeft = b - 1
	Fn6149(m, f, cc, 2)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == cc {
		w = f
		x = bw
		y = s
		z = bx
		A = by
		B = U
		C = al
		D = S
		E = P
		F = X
		G = t
		H = u
		I = ax
		J = j
		K = v
		L = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 2
	goto B
D:
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	ci = 127
	cj = int32(uint32(dU)>>22) & ci
	ay = cj
	az = base.B2i32(cj != ci)
	goto E
F:
	ck = dV
	goto G
H:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(o == 1) != 0 {
		goto a5
	}
	cm = ay
a6:
	aA = cm
	goto I
a5:
	m.StepsLeft = b - 1
	dX = Fn1944(m, O)
	a = m.M
	b = m.StepsLeft
	cl = 1
	dY = m.G1
	if dY == cl {
		w = f
		x = ay
		y = s
		z = az
		A = Y
		B = U
		C = al
		D = S
		E = P
		F = X
		G = t
		H = u
		I = ax
		J = j
		K = v
		L = cl
		goto a
	}
	cm = dX
	goto a6
J:
	bz = 0
	if aA < bz {
		aB = bz
		goto d
	}
	cn = aA & 16777215
	d0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if d0 <= cn {
		aB = bz
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(cn*12)+uint32(_consts[46])))
	aB = d1
d:
	d2 = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = base.B2i32(Y&1 == 0)
	ah = aB
	l = d2
	goto K
L:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(o == 2) != 0 {
		goto a7
	}
	co = al
a8:
	p = co
	goto M
a7:
	m.StepsLeft = b - 1
	d5 = Fn3881(m, Y)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		w = f
		x = aC
		y = s
		z = ah
		A = Y
		B = U
		C = al
		D = S
		E = P
		F = X
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 2
		goto a
	}
	co = d5
	goto a8
N:
	bA = aC
	goto O
P:
	if bA != 0 {
		cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
		aD = base.B2i32(cq == 0)
		Z = cq
		goto Q
	}
	cp = 1
	e = cp
	q = ah
	c = cp
	bF = U
	bG = S
	d = 16940039
	T = 0
	goto ak
R:
	if aD != 0 {
		bB = aD
		goto e
	}
	cr = Z & 3
	if cr != 0 {
		bB = cr
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	ct = base.B2i32(cs&31 == 5)
	if cs&31 == 5 {
		bE = ct
		aE = Z
		goto X
	}
	bB = ct
e:
	bC = bB
	goto S
T:
	m.StepsLeft = b - 1
	eb = Fn4071(m, Z, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		w = f
		x = bC
		y = s
		z = ah
		A = Z
		B = U
		C = p
		D = S
		E = P
		F = X
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 3
		goto a
	}
	bD = eb
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bD
	goto W
Y:
	m.StepsLeft = b - 1
	ef = Fn1976(m, O, aE)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		w = f
		x = bE
		y = s
		z = ah
		A = aE
		B = U
		C = p
		D = S
		E = P
		F = X
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 4
		goto a
	}
	aa = ef
	goto Z
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = aF + 12
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if ei&32 != 0 {
		goto a9
	}
	cv = cu
ba:
	ek = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	aG = aF
	ab = ek
	ai = cv
	goto ab
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = ej
	goto ba
ac:
	m.StepsLeft = b - 1
	em = Fn5284(m, aG, aa)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		w = f
		x = aG
		y = s
		z = aa
		A = ab
		B = U
		C = p
		D = S
		E = P
		F = ai
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 5
		goto a
	}
	ac = em
	goto ad
ae:
	ep = *(*int32)(unsafe.Add(a, uint32(k)+8))
	am = ep
	goto af
ag:
	m.StepsLeft = b - 1
	er = Fn5285(m, am)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		w = f
		x = ac
		y = s
		z = aa
		A = ab
		B = am
		C = p
		D = S
		E = P
		F = ai
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 6
		goto a
	}
	an = er
	goto ah
ai:
	cx = am
	cy = P
	goto aj
al:
	m.StepsLeft = b - 1
	ev = Fn5284(m, O, q)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		w = f
		x = e
		y = s
		z = q
		A = c
		B = bF
		C = p
		D = bG
		E = T
		F = d
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 7
		goto a
	}
	ad = ev
	goto am
an:
	aH = bF
	goto ao
ap:
	if aH == 0 {
		goto bb
	}
	cA = aH
bc:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = ez
	aI = cA
	goto aq
bb:
	cz = base.B2i32(ad < p)
	if ad < p {
		V = f
		bI = s
		bJ = cz
		goto au
	}
	cA = cz
	goto bc
ar:
	m.StepsLeft = b - 1
	eB = Fn5250(m, ao, O)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		w = ao
		x = e
		y = s
		z = q
		A = c
		B = aI
		C = p
		D = ad
		E = T
		F = d
		G = t
		H = u
		I = l
		J = j
		K = v
		L = 8
		goto a
	}
	bH = eB
	goto as
av:
	bK = p - ad
	cB = 0
	switch bI - 108 {
	case 0:
		aJ = cB
		goto f
	default:
	case 6:
		goto bd
	}
	eF = base.I32_div_s(bK, int32(2))
	aJ = eF
f:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	aK = base.B2i32(c < 2)
	n = aJ
	h = bK - aJ
	aL = cB
	ap = 0
	W = eG
	goto aw
bd:
	aJ = bK
	goto f
ax:
	if aK != 0 {
		cN = aK
		as = bJ
		bR = T
		Q = aL
		R = ap
		aj = j
		goto aN
	}
	cC = base.I32_rem_s(n, e)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cC
	N = c + d
	bL = cC
	goto ay
az:
	if T == 0 {
		aq = bL + d
		goto aD
	}
	aM = k + 12
	goto aA
aB:
	m.StepsLeft = b - 1
	eK = Fn5302(m, d, N, aM, q)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		w = V
		x = e
		y = N
		z = q
		A = c
		B = aM
		C = n
		D = h
		E = T
		F = d
		G = aL
		H = ap
		I = l
		J = j
		K = W
		L = 9
		goto a
	}
	cD = eK
	goto aC
aE:
	cE = base.I32_rem_s(h, e)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cE
	if uint32(N) < uint32(aq) {
		goto be
	}
	bM = aq
bf:
	if aq != 0 {
		goto bg
	}
	bN = 0
bh:
	if bN != 0 {
		goto bi
	}
	cF = N
bj:
	aN = cF
	aO = cE
	bO = bM
	goto aF
be:
	bM = N
	goto bf
bg:
	bN = bM
	goto bh
bi:
	cF = bN
	goto bj
aG:
	if T == 0 {
		cH = bO
		ar = d + aO
		goto aK
	}
	aP = k + 12
	goto aH
aI:
	m.StepsLeft = b - 1
	eP = Fn5302(m, d, N, aP, q)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		w = V
		x = e
		y = N
		z = q
		A = c
		B = aN
		C = n
		D = h
		E = T
		F = d
		G = aO
		H = ap
		I = l
		J = aP
		K = W
		L = 10
		goto a
	}
	cG = eP
	goto aJ
aL:
	if uint32(N) < uint32(ar) {
		goto bk
	}
	bP = ar
bl:
	if ar != 0 {
		goto bm
	}
	aQ = 0
bn:
	if aQ != 0 {
		goto bo
	}
	bQ = N
bp:
	cI = bQ
	cJ = bP
	cK = aQ
	cL = aN - d
	cM = bQ - d
	goto aM
bk:
	bP = N
	goto bl
bm:
	aQ = bP
	goto bn
bo:
	bQ = aQ
	goto bp
aO:
	eT = base.I32_div_s(n, e)
	eU = base.I32_div_s(h, e)
	bS = eT + eU
	eV = base.I32_div_s(int32(2147483647), c)
	if eV <= bS {
		bf = V
		bg = e
		bh = bS
		bi = q
		bj = c
		bk = as
		bl = n
		bm = h
		bn = bR
		bo = d
		bp = Q
		bq = R
		br = aj
		bs = W
		goto b
	}
	bT = bS * c
	bU = Q + R
	if bU^2147483647 <= bT {
		bf = V
		bg = e
		bh = bT
		bi = q
		bj = c
		bk = as
		bl = n
		bm = h
		bn = bU
		bo = d
		bp = Q
		bq = R
		br = aj
		bs = W
		goto b
	}
	bV = bT + bU
	aR = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aR^2147483647 <= bV {
		bf = V
		bg = e
		bh = bV
		bi = q
		bj = c
		bk = as
		bl = n
		bm = h
		bn = aR
		bo = d
		bp = Q
		bq = R
		br = aj
		bs = W
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = bV + aR
	aT = eW
	ae = aR
	goto aP
aQ:
	m.StepsLeft = b - 1
	eY = Fn5236(m, aT, 0, aS, q)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		w = V
		x = e
		y = aS
		z = q
		A = c
		B = aT
		C = n
		D = h
		E = ae
		F = d
		G = Q
		H = R
		I = l
		J = aj
		K = W
		L = 11
		goto a
	}
	af = eY
	goto aR
aS:
	at = af + 12
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if e1&32 != 0 {
		goto bq
	}
	au = at
br:
	if 2 <= c {
		goto bs
	}
	if n != 0 {
		goto bt
	}
bu:
	aV = au + n
g:
	cR = O + 12
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if e4&32 != 0 {
		goto bv
	}
	cS = cR
bw:
	if ae == 0 {
		goto h
	}
	if ae == 0 {
		goto h
	}
	base.MemoryCopy(m, aV, cS, ae)
h:
	aW = aV + ae
	if 2 <= c {
		goto bx
	}
	if h != 0 {
		goto by
	}
bz:
	av = aW + h
	b0 = h
i:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(e7)
	if l < 2 {
		goto j
	}
	if l == 0 {
		goto j
	}
	base.MemoryFill(m, av, int32(0), l)
j:
	aZ = W & 3145728
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b1&8192 != 0 {
		goto bA
	}
	cV = at
bB:
	*(*int32)(unsafe.Add(a, uint32(af+8))) = av - cV
	if V != 2 {
		goto bC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	aw = fa & 3145728
	if aZ == 1048576 {
		ag = aw
		goto k
	}
	if aZ != 2097152 {
		a0 = 0
		b2 = aw
		goto l
	}
	if aw == 1048576 {
		a0 = 2097152
		b2 = aw
		goto l
	}
	ag = aw
k:
	if ag == 3145728 {
		cW = ag
		cX = ag
		goto bD
	}
	a0 = ag
	b2 = ag
l:
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 | b1&-3145729
	cW = a0
	cX = b2
bD:
	cY = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cY
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = fb
	c0 = aZ
	c1 = cW
	c2 = cX
	c3 = at
	c4 = b1
	c5 = b0
	goto aT
bq:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	au = e2
	goto br
bs:
	if e <= n {
		goto bE
	}
	aU = au
	cQ = n
bF:
	if cQ <= 0 {
		aV = aU
		goto g
	}
	if Q == 0 {
		goto m
	}
	if Q == 0 {
		goto m
	}
	base.MemoryCopy(m, aU, d, Q)
m:
	aV = aU + Q
	goto g
bE:
	bW = au
	cO = n
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto bH
	}
bI:
	cP = bW + c
	bX = cO - e
	if e <= bX {
		bW = cP
		cO = bX
		goto bG
	}
	aU = cP
	cQ = bX
	goto bF
bH:
	base.MemoryCopy(m, bW, d, c)
	goto bI
bt:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	base.MemoryFill(m, au, e3, n)
	goto bu
bv:
	e5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = e5
	goto bw
bx:
	if e <= h {
		goto bJ
	}
	aX = aW
	aY = h
bK:
	if aY <= 0 {
		av = aX
		b0 = aY
		goto i
	}
	if R == 0 {
		goto n
	}
	if R == 0 {
		goto n
	}
	base.MemoryCopy(m, aX, d, R)
n:
	av = aX + R
	b0 = aY
	goto i
bJ:
	bY = aW
	cT = h
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto bM
	}
bN:
	cU = bY + c
	bZ = cT - e
	if e <= bZ {
		bY = cU
		cT = bZ
		goto bL
	}
	aX = cU
	aY = bZ
	goto bK
bM:
	base.MemoryCopy(m, bY, d, c)
	goto bN
by:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	base.MemoryFill(m, aW, e6, h)
	goto bz
bA:
	e8 = *(*int32)(unsafe.Add(a, uint32(at)))
	cV = e8
	goto bB
bC:
	ag = aZ
	goto k
aU:
	m.G0 = k + 16
	m.StepsLeft = b
	return b3
aV:
	fe = *(*int32)(unsafe.Add(a, _consts[19]))
	be = fe
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2311(m, be, 16840276, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		w = be
		x = a1
		y = a2
		z = a3
		A = a4
		B = a5
		C = a6
		D = a7
		E = a8
		F = a9
		G = ba
		H = bb
		I = l
		J = bc
		K = bd
		L = 12
		goto a
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	fj = *(*int32)(unsafe.Add(a, _consts[19]))
	b5 = fj
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2311(m, b5, 16840494, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		w = b5
		x = bg
		y = bh
		z = bi
		A = bj
		B = bk
		C = bl
		D = bm
		E = bn
		F = bo
		G = bp
		H = bq
		I = l
		J = br
		K = bs
		L = 13
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, gZ, g0, g1, g2, g3, K, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, a6, ah, I int32
	var bI, d7, aj, T, ak, d8, az, al, Y, U, am, aG, V, aH, a7, aa int32
	var W, X, ab, hq, hr, hs, ht, hu, hv, hw, d, hx, hy, d9, aA, ac int32
	var hz, hA, hB, hC, ea, eb, hD, hE, ec, hF, hG, ed, bJ, hH, ee, hI int32
	var hJ, bK, hK, cM, hL, hM, hN, hO, hP, aU, hQ, hR, hS, hT, hU, hV int32
	var bL, cN, cO, cP, cQ, ef, hW, hX, hY, hZ, h0, h1, h2, eg, h3, h4 int32
	var cR, h5, eh, h6, h7, ei, h8, h9, ia, ib, ic, id, ie, aV, ig, ih int32
	var ii, ej, ek, ij, cS, ik, el, bM, il, em, bN, aI, im, in, io, ip int32
	var iq, ir, is, it, bO, iu, iv, iw, ix, iy, iz, iA, iB, en, iC, iD int32
	var eo, iE, iF, iG, iH, iI, iJ, ep, iK, iL, iM, iN, iO, eq, iP, aJ int32
	var iQ, er, aW, iR, es, et, eu, cT, bP, bQ, iS, iT, iU, bR, iV, bS int32
	var cU, cV, cW, iW, ev, iX, iY, bT, bU, bV, bW, bX, iZ, ew, ex, a8 int32
	var e, C, A, i0, i1, a9, i2, i3, i4, c, i5, i6, i7, ap, i8, bY int32
	var i9, ey, ja, bZ, cX, jb, jc, jd, cY, je, ez, eA, jf, eB, eC, eD int32
	var jg, jh, aK, aX, aq, ba, bb, ar, ji, eE, jj, eF, jk, jl, jm, jn int32
	var jo, bc, jp, jq, jr, js, jt, cZ, c0, c1, c2, eG, ju, jv, jw, jx int32
	var jy, jz, jA, eH, jB, c3, eI, jC, eJ, eK, c4, c5, jD, eL, b0, eM int32
	var jE, jF, eN, jG, jH, jI, jJ, jK, jL, jM, bd, jN, jO, jP, eO, jQ int32
	var c6, jR, c7, jS, eP, jT, jU, jV, jW, jX, be, jY, jZ, j0, j1, j2 int32
	var c8, c9, da, db, eQ, j3, j4, j5, j6, j7, j8, j9, eR, ka, dc, eS int32
	var kb, eT, eU, dd, de, kc, eV, b1, eW, kd, ke, eX, kf, kg, kh, ki int32
	var kj, kk, kl, bf, km, kn, ko, eY, kp, bg, kq, eZ, b2, b3, df, kr int32
	var e0, ks, kt, b4, ku, kv, e1, e2, D, e3, kw, dg, e4, kx, e5, ky int32
	var e6, e7, b5, bh, E, F, G, kz, e8, kA, kB, kC, e9, bi, kD, dh int32
	var fa, kE, kF, di, B, kG, kH, kI, kJ, kK, kL, fb, kM, kN, bj, bk int32
	var kO, kP, kQ, kR, kS, kT, kU, dj, kV, fc, kW, fd, fe, kX, kY, dk int32
	var kZ, b6, k0, k1, dl, k2, k3, ff, k4, fg, k5, fh, fi, fj, k6, k7 int32
	var k8, k9, la, lb, fk, lc, ld, le, dm, lf, fl, lg, lh, li, fm, fn int32
	var lj, dn, fo, fp, fq, fr, fs, J, L, do, dp, ft, fu, aL, Q, fv int32
	var O, lk, bl, ll, aM, lm, ln, lo, lp, fw, lq, lr, dq, ls, fx, lt int32
	var dr, lu, lv, fy, b7, lw, fz, fA, ds, lx, ly, b8, S, H, lz, dt int32
	var lA, lB, lC, lD, lE, aN, aO, bm, lF, fB, lG, b9, lH, lI, lJ, lK int32
	var lL, du, lM, lN, lO, as, fC, fD, lP, lQ, lR, lS, lT, lU, lV, dv int32
	var lW, fE, aY, bn, lX, lY, ca, dw, cb, fF, lZ, cc, l4, l5, l6, cd int32
	var ce, cf, l7, fG, l8, l9, fH, bo, aZ, bp, ma, fI, fJ, fK, mb, mc int32
	var dx, md, fL, me, mf, fM, fN, fO, fP, mg, mh, mi, mj, mk, ml, dy int32
	var mm, mn, mo, fQ, mp, cg, mq, fR, ch, mr, fS, bq, dz, ms, mt, dA int32
	var fT, fU, fV, fW, at, au, ci, dB, br, mu, mv, mw, Z, mx, my, fX int32
	var fY, mz, dC, dD, mA, fZ, mB, mC, an, mD, mE, f0, f1, f2, cj, ck int32
	var cl, cm, f3, mF, mG, mH, ai, ad, dE, cn, aB, mI, a0, mJ, mK, mL int32
	var a1, mM, mN, mO, mP, mQ, ae, mR, mS, f4, f5, mT, dF, dG, mU, f6 int32
	var mV, mW, av, mX, mY, f7, f8, f9, ga, aP, aQ, aC, aR, aS, mZ, dH int32
	var m0, m1, m2, m3, m4, dI, m5, m6, m7, aw, gb, gc, m8, m9, na, nb int32
	var nc, nd, ne, dJ, nf, ng, gd, ge, bs, nh, co, a2, ni, gf, nj, nk int32
	var dK, nl, nm, nn, gg, no, gh, np, gi, gj, nq, nr, ns, nt, nu, nv int32
	var dL, nw, nx, ny, gk, nz, gl, aD, aE, bt, ao, bu, nA, gm, nB, nC int32
	var gn, cp, bv, nD, gp, nE, gq, nF, cq, dM, nG, nH, nI, dN, cr, nJ int32
	var nK, cs, nL, nM, nN, bw, bx, dO, by, ct, nO, nP, gr, nQ, gs, gt int32
	var gu, gv, dP, gw, gx, nR, gy, gz, bz, bA, dQ, a3, cu, nS, cv, nT int32
	var nU, nV, bB, nW, nX, gA, dR, dS, dT, dU, dV, nY, nZ, gB, gC, aF int32
	var R, cw, aT, bC, af, n0, cx, n1, n2, gD, cy, cz, n3, gE, n4, n5 int32
	var gF, dW, ax, n6, n7, n8, ag, n9, cA, oa, cB, ob, oc, dX, cC, dY int32
	var cD, od, oe, of, og, oh, oi, dZ, oj, ok, ol, cE, d0, d1, om, on int32
	var oo, op, oq, or, os, ot, gG, ou, ov, gH, ow, ox, oy, oz, oA, oB int32
	var oC, d2, oD, oE, oF, gI, oG, bD, oH, oI, oJ, gJ, oK, gK, cF, cG int32
	var oL, gL, oM, oN, oO, gM, ay, cH, gN, oP, oQ, oR, gO, gP, gQ, gR int32
	var d3, cI, oS, oT, oU, bE, oV, gS, gT, a4, d4, bF, a5, oW, gU, cJ int32
	var bG, oX, oY, gV, cK, cL, oZ, gW, o0, o1, d5, d6, o2, gX, o3, o4 int32
	var o5, o6, o7, o8, gY, bH, o9, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, pa, pb, pc, pd, pe int32
	var pf, N, pg, ph, pi int32
	_, _, _ = oM, o0, o3
	P = 0
	gZ = m.G1
	if gZ == 2 {
		goto G
	}
	a6 = l0
	ah = l1
	I = l2
	bI = l3
	d7 = P
	aj = P
	T = P
	ak = P
	d8 = P
	az = P
	al = P
	Y = P
	U = P
	am = P
	aG = P
	V = P
	aH = P
	a7 = P
	aa = P
	W = P
	X = P
	ab = P
H:
	hq = m.G1
	if hq == 2 {
		goto I
	}
	d = P
J:
	hx = m.G1
	if hx == 0 {
		goto K
	}
	aA = d7
	ac = d8
L:
	hz = m.G1
	if hz == 0 {
		goto M
	}
	bJ = a6
N:
	hH = m.G1
	ee = 0
	if base.B2i32(hH == ee)|base.B2i32(d == ee) != 0 {
		goto O
	}
	bK = bJ
P:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
	cS = aA
R:
	ik = m.G1
	if ik == 0 {
		bH = cS
		goto c
	}
	el = bK
	bM = cS
S:
	il = m.G1
	if il == 0 {
		goto T
	}
	bN = el
	aI = a7
U:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 2) != 0 {
		goto V
	}
	aJ = aH
W:
	iQ = m.G1
	if iQ == 0 {
		goto X
	}
	bP = bN
	bQ = bM
Y:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(d == 3) != 0 {
		goto Z
	}
	bR = bP
aa:
	iV = m.G1
	if iV == 0 {
		goto ab
	}
	bS = bR
	cU = bQ
	cV = aJ
	cW = aI
ac:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
ae:
	iY = m.G1
	if iY == 0 {
		goto af
	}
	bT = bS
	bU = cU
	bV = aG
	bW = cV
	bX = cW
g:
	iZ = m.G1
	if iZ != 0 {
		goto ag
	}
	ew = 2
ah:
	ex = bT
	a8 = bU
	e = bV
	C = ew
	A = bX
ai:
	i0 = m.G1
	if i0 == 0 {
		goto aj
	}
	a9 = ex
ak:
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	c = az
am:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	ap = ah
ao:
	i8 = m.G1
	if i8 != 0 {
		goto ap
	}
	bY = base.B2i32(0 <= ap)
aq:
	i9 = m.G1
	if i9 == 0 {
		goto ar
	}
	bZ = bY
	cX = a8
as:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(d == 7) != 0 {
		goto at
	}
	cY = cX
au:
	je = m.G1
	if je == 0 {
		bH = cY
		goto c
	}
	ez = bZ
	eA = cY
av:
	jf = m.G1
	if jf == 0 {
		goto aw
	}
	aK = ez
	aX = eA
	aq = aj
	ba = ak
	bb = al
	ar = am
ax:
	ji = m.G1
	if aX != 0 {
		goto ay
	}
	eE = 1
az:
	if eE != 0 {
		goto aA
	}
	c7 = ba
aB:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
	bg = c7
aD:
	kq = m.G1
	if kq == 0 {
		goto aE
	}
	b2 = aK
	b3 = aX
	df = bb
aF:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	b4 = b2
aH:
	ku = m.G1
	if ku == 0 {
		goto aI
	}
aJ:
	e1 = b4
	e2 = b3
	D = bg
	e3 = df
aK:
	kw = m.G1
	if kw == 0 {
		goto aL
	}
	b5 = e1
	bh = e2
	E = e3
	F = aa
	G = ab
aM:
	kz = m.G1
	if bh != 0 {
		goto aN
	}
	e8 = 1
aO:
	if e8 != 0 {
		goto aP
	}
	bi = b5
aQ:
	kD = m.G1
	if kD == 0 {
		goto aR
	}
	B = Y
aS:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(d == 12) != 0 {
		goto aT
	}
	fl = bi
aU:
	lg = m.G1
	if lg == 0 {
		goto aV
	}
	fp = fl
	fq = bh
	fr = U
	fs = V
	J = W
	L = X
aW:
	do = fp
	dp = ap
	ft = fq
	fu = aq
	aL = T
	Q = fr
	fv = ar
	O = fs
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = m.G1
	if lk == 0 {
		goto aY
	}
	S = fu
	H = fv
aZ:
	lz = m.G1
	if lz == 0 {
		goto a0
	}
	aN = do
	aO = dp
	bm = ft
a1:
	lF = m.G1
	if bm != 0 {
		goto a2
	}
	fB = 1
a3:
	if fB != 0 {
		goto a4
	}
	ch = bm
a5:
	mr = m.G1
	if mr == 0 {
		goto a6
	}
	fS = aN
	bq = aO
	dz = ch
a7:
	ms = m.G1
	if ms == 0 {
		goto a8
	}
	fU = fS
	fV = dz
	fW = S
a9:
	at = fU
	au = bq
	ci = fV
	dB = fW
	br = aL
ba:
	mu = m.G1
	if base.B2i32(mu == 0)|base.B2i32(d == 14) != 0 {
		goto bb
	}
	Z = ci
bc:
	mx = m.G1
	if mx == 0 {
		goto bd
	}
	dD = dB
be:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(d == 15) != 0 {
		goto bf
	}
	an = dD
bg:
	mD = m.G1
	if mD == 0 {
		goto bh
	}
	cj = at
	ck = au
	cl = Z
	cm = an
	f3 = br
bi:
	mF = m.G1
	if mF == 0 {
		goto bj
	}
	ai = cj
	ad = ck
	dE = cl
	cn = cm
	aB = f3
n:
	mI = m.G1
	if mI != 0 {
		goto bk
	}
	a0 = ai - ad
bl:
	mJ = m.G1
	if base.B2i32(mJ == 0)|base.B2i32(d == 16) != 0 {
		goto bm
	}
	a1 = cn
bn:
	mM = m.G1
	if base.B2i32(mM == 0)|base.B2i32(d == 17) != 0 {
		goto bo
	}
bp:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 18) != 0 {
		goto bq
	}
	ae = a0
br:
	mR = m.G1
	if mR == 0 {
		goto bs
	}
	dG = a1
bt:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 19) != 0 {
		goto bu
	}
	av = dG
bv:
	mX = m.G1
	if mX == 0 {
		goto bw
	}
	ga = aB
bx:
	aP = ai
	aQ = ad
	aC = ae
	aR = av
	aS = ga
b:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(d == 20) != 0 {
		goto by
	}
	gl = aR
bz:
	aD = aP
	aE = aQ
	bt = aC
	ao = gl
	bu = aS
d:
	nA = m.G1
	if nA == 0 {
		goto bA
	}
	cp = bt
	bv = bu
bB:
	nD = m.G1
	if nD == 0 {
		goto bC
	}
	cq = aD
	dM = cp
bD:
	nG = m.G1
	if base.B2i32(nG == 0)|base.B2i32(d == 21) != 0 {
		goto bE
	}
bF:
	nI = m.G1
	if nI == 0 {
		goto bG
	}
	dN = cq
	cr = dM
o:
	nJ = m.G1
	if nJ == 0 {
		goto bH
	}
	cs = dN
bI:
	nL = m.G1
	if base.B2i32(nL == 0)|base.B2i32(d == 22) != 0 {
		goto bJ
	}
bK:
	nN = m.G1
	if nN == 0 {
		goto bL
	}
	bw = cs
	bx = aE
	dO = cr
	by = ao
	ct = bv
p:
	nO = m.G1
	if nO == 0 {
		goto bM
	}
	gs = dO
	gt = ct
bN:
	gu = bw
	gv = bx
	dP = gs
	gw = by
	gx = gt
bO:
	nR = m.G1
	if nR != 0 {
		goto bP
	}
	if dP&31 == 5 {
		goto bQ
	}
	gy = c
bR:
	gz = gy
bS:
	bz = gu
	bA = gv
	dQ = gw
	a3 = gx
	cu = gz
bT:
	nS = m.G1
	if nS != 0 {
		goto bU
	}
	cv = dQ + 16
bV:
	nT = m.G1
	if base.B2i32(nT == 0)|base.B2i32(d == 23) != 0 {
		goto bW
	}
	bB = cv
bX:
	nW = m.G1
	if nW == 0 {
		goto bY
	}
	dR = bz
	dS = bA
	dT = cu
	dU = bB
	dV = a3
q:
	nY = m.G1
	if nY == 0 {
		goto bZ
	}
	gB = dU
	gC = O
b0:
	aF = dR
	R = dS
	cw = dT
	aT = gB
	bC = dV
	af = gC
h:
	n0 = m.G1
	if n0 != 0 {
		goto b1
	}
	cx = base.B2i32(R == H)
b2:
	n1 = m.G1
	if n1 == 0 {
		goto b3
	}
	cy = cx
	cz = bC
b4:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 24) != 0 {
		goto b5
	}
	gF = cy
b6:
	dW = gF
	ax = cz
b7:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(d == 25) != 0 {
		goto b8
	}
	ag = dW
b9:
	n9 = m.G1
	if n9 != 0 {
		goto ca
	}
	cA = base.B2i32(aF != R)
cb:
	oa = m.G1
	if oa == 0 {
		goto cc
	}
	cC = aF
	dY = cA
	cD = Q
cd:
	od = m.G1
	if base.B2i32(od == 0)|base.B2i32(d == 26) != 0 {
		goto ce
	}
	bD = cC
cf:
	oH = m.G1
	if oH == 0 {
		goto cg
	}
	cF = dY
	cG = cD
ch:
	oL = m.G1
	if base.B2i32(oL == 0)|base.B2i32(d == 27) != 0 {
		goto ci
	}
cj:
	oO = m.G1
	if oO != 0 {
		goto ck
	}
	gM = bD + R
cl:
	ay = gM
	cH = cF
	gN = cG
cm:
	oP = m.G1
	if oP == 0 {
		goto cn
	}
	d3 = R
	cI = gN
co:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(d == 28) != 0 {
		goto cp
	}
	bE = d3
cq:
	oV = m.G1
	if oV == 0 {
		goto cr
	}
	gT = cH
cs:
	a4 = ay
	d4 = bE
	bF = gT
	a5 = cI
r:
	oW = m.G1
	if oW == 0 {
		goto ct
	}
	cJ = d4
	bG = E
cu:
	oX = m.G1
	if oX == 0 {
		goto cv
	}
	cK = a4
	cL = cJ
cw:
	oZ = m.G1
	if base.B2i32(oZ == 0)|base.B2i32(d == 29) != 0 {
		goto cx
	}
cy:
	d5 = cK
	d6 = cL
cz:
	o2 = m.G1
	if base.B2i32(o2 == 0)|base.B2i32(d == 30) != 0 {
		goto cA
	}
cB:
	o5 = m.G1
	if o5|bI == 0 {
		bH = ag
		goto c
	}
	o6 = m.G1
	if base.B2i32(o6 == 0)|base.B2i32(d == 31) != 0 {
		goto cC
	}
cD:
	o8 = m.G1
	if o8 != 0 {
		goto cE
	}
	gY = I
cF:
	bH = gY
c:
	o9 = m.G1
	if o9 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 88
	g3 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ha = *(*int32)(unsafe.Add(a, uint32(K)+28))
	hb = *(*int32)(unsafe.Add(a, uint32(K)+32))
	hc = *(*int32)(unsafe.Add(a, uint32(K)+36))
	hd = *(*int32)(unsafe.Add(a, uint32(K)+40))
	he = *(*int32)(unsafe.Add(a, uint32(K)+44))
	hf = *(*int32)(unsafe.Add(a, uint32(K)+48))
	hg = *(*int32)(unsafe.Add(a, uint32(K)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(K)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(K)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(K)+64))
	hk = *(*int32)(unsafe.Add(a, uint32(K)+68))
	hl = *(*int32)(unsafe.Add(a, uint32(K)+72))
	hm = *(*int32)(unsafe.Add(a, uint32(K)+76))
	hn = *(*int32)(unsafe.Add(a, uint32(K)+80))
	ho = *(*int32)(unsafe.Add(a, uint32(K)+84))
	hp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a6 = g4
	ah = hp
	I = g5
	bI = g6
	d7 = g7
	aj = g8
	T = g9
	ak = hc
	d8 = ha
	az = hb
	al = hd
	Y = he
	U = hf
	am = hg
	aG = hh
	V = hi
	aH = hk
	a7 = hj
	aa = hl
	W = hm
	X = hn
	ab = ho
	goto H
a:
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = z
	pc = m.G2
	pd = m.G2
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	*(*int32)(unsafe.Add(a, uint32(pc))) = pe + 4
	pf = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(N)+84)) = y
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 88
	m.StepsLeft = b
	return 0
I:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 4
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	d = hw
	goto J
K:
	hy = m.G0
	d9 = hy - 16
	m.G0 = d9
	aA = a6 - 1
	ac = d9
	goto L
M:
	switch aA {
	case 0:
	case 1:
		el = a6
		bM = aA
		goto S
	default:
		bS = a6
		cU = aA
		cV = aH
		cW = a7
		goto ac
	}
	hA = *(*int32)(unsafe.Add(a, _consts[20]))
	hB = *(*int32)(unsafe.Add(a, uint32(hA+8)))
	m.StepsLeft = b - 1
	hC = Fn6142(m, hB)
	a = m.M
	b = m.StepsLeft
	ea = 0
	eb = base.B2i32(base.B2i32(hC != 0) == ea)
	if eb == ea {
		goto cH
	}
	hD = *(*int32)(unsafe.Add(a, _consts[20]))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+8)))
	m.StepsLeft = b - 1
	ec = Fn6153(m, hE)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto cI
	}
	ed = 0
cJ:
	bJ = ed
	goto N
cH:
	bT = eb
	bU = aA
	bV = 0
	bW = aH
	bX = 1
	goto g
cI:
	hF = *(*int32)(unsafe.Add(a, uint32(ec+8)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+20)))
	ed = hG
	goto cJ
O:
	m.StepsLeft = b - 1
	hI = Fn5587(m, bJ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		f = bJ
		g = ah
		h = aA
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = aG
		s = V
		t = aH
		u = a7
		v = aa
		w = W
		x = X
		y = ab
		z = 0
		goto a
	}
	bK = hI
	goto P
Q:
	cM = 0
	hL = m.G1
	if hL == 2 {
		goto cK
	}
	bL = I
	cN = bK
	cO = 1
	cP = ah
	cQ = cM
	ef = cM
cL:
	hW = m.G1
	if hW == 2 {
		goto cM
	}
	eg = cM
cN:
	h3 = m.G1
	if h3 == 0 {
		goto cO
	}
	cR = ef
cP:
	h5 = m.G1
	eh = 0
	if base.B2i32(h5 == eh)|base.B2i32(eg == eh) != 0 {
		goto cQ
	}
	ei = bL
cR:
	h8 = m.G1
	if h8 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ek = 1
	ij = m.G1
	if ij == ek {
		f = bK
		g = ah
		h = aA
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = aG
		s = V
		t = aH
		u = a7
		v = aa
		w = W
		x = X
		y = ab
		z = ek
		goto a
	}
	cS = ej
	goto R
cK:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 24
	hP = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	hR = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	bL = hQ
	cN = hR
	cO = hS
	cP = hT
	cQ = hU
	ef = hV
	goto cL
cT:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = 0
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bL
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aV)+20)) = cR
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 24
	ej = 0
	goto s
cM:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	eg = h2
	goto cN
cO:
	m.StepsLeft = b - 1
	h4 = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	cR = h4
	goto cP
cQ:
	m.StepsLeft = b - 1
	h6 = Fn2166(m, bL, cN, cO, cP, cQ, cR)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		goto cT
	}
	ei = h6
	goto cR
cS:
	ej = ei
	goto s
T:
	em = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = em
	bN = em
	aI = 0
	goto U
V:
	in = m.G1
	if in == 2 {
		goto cU
	}
	bO = bN
cV:
	iu = m.G1
	iv = m.G1
	if iv == 2 {
		goto cW
	}
	en = 0
cX:
	if base.B2i32(iu == 0)|base.B2i32(en == 0) != 0 {
		goto cY
	}
	eo = bO
cZ:
	iE = m.G1
	if iE == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iP = m.G1
	if iP == 1 {
		f = bN
		g = ah
		h = bM
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = aG
		s = V
		t = aH
		u = aI
		v = aa
		w = W
		x = X
		y = ab
		z = 2
		goto a
	}
	aJ = eq
	goto W
cU:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	bO = it
	goto cV
c1:
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = 0
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	ep = 4
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + ep
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bO
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + ep
	eq = 0
	goto t
cW:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	en = iB
	goto cX
cY:
	m.StepsLeft = b - 1
	iC = Fn4073(m, bO, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		goto c1
	}
	eo = iC
	goto cZ
c0:
	eq = eo
	goto t
X:
	er = base.B2i32(aJ == 2)
	if er == 0 {
		goto c2
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iR = base.B2i32(aW == 0)
	if aW == 0 {
		cT = iR
		goto i
	}
	es = aW & 3
	if es != 0 {
		cT = es
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	eu = base.B2i32(et&31 != 5)
	if et&31 != 5 {
		cT = eu
		goto i
	}
	bT = aW
	bU = eu
	bV = 1
	bW = aJ
	bX = aI
	goto g
c2:
	ex = er
	a8 = bM
	e = 0
	C = aJ
	A = aI
	goto ai
i:
	bP = aW
	bQ = cT
	goto Y
Z:
	m.StepsLeft = b - 1
	iT = Fn4071(m, bP, 5, 16838830, 3265)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		f = bP
		g = ah
		h = bQ
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = aG
		s = V
		t = aJ
		u = aI
		v = aa
		w = W
		x = X
		y = ab
		z = 3
		goto a
	}
	bR = iT
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bR
	bT = bR
	bU = bQ
	bV = 1
	bW = aJ
	bX = aI
	goto g
ad:
	ev = 1
	m.StepsLeft = b - 1
	Fn6149(m, bS, ev, 2)
	a = m.M
	b = m.StepsLeft
	iX = m.G1
	if iX == ev {
		f = bS
		g = ah
		h = cU
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = aG
		s = V
		t = cV
		u = cW
		v = aa
		w = W
		x = X
		y = ab
		z = 4
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ew = bW
	goto ah
aj:
	i1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = i1
	goto ak
al:
	m.StepsLeft = b - 1
	i3 = Fn5505(m, a9)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		f = a9
		g = ah
		h = a8
		i = aj
		j = T
		k = ak
		l = az
		n = al
		o = Y
		p = U
		q = am
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 5
		goto a
	}
	c = i3
	goto am
an:
	m.StepsLeft = b - 1
	i6 = Fn5507(m, c, I, 0, -1)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = a9
		g = ah
		h = a8
		i = aj
		j = T
		k = ak
		l = c
		n = al
		o = Y
		p = U
		q = am
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 6
		goto a
	}
	ap = i6
	goto ao
ap:
	bY = a9
	goto aq
ar:
	if bY != 0 {
		ez = bY
		eA = a8
		goto av
	}
	ey = 2
	if bI != 0 {
		bH = ey
		goto c
	}
	ja = *(*int32)(unsafe.Add(a, _consts[11]))
	bZ = ja
	cX = ey
	goto as
at:
	m.StepsLeft = b - 1
	jc = Fn5250(m, bZ, I)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == 1 {
		f = bZ
		g = ap
		h = cX
		i = aj
		j = T
		k = ak
		l = c
		n = al
		o = Y
		p = U
		q = am
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 7
		goto a
	}
	cY = jc
	goto au
aw:
	eB = *(*int32)(unsafe.Add(a, uint32(I+8)))
	eC = eB + 43
	eD = base.B2i32(uint32(eC) < 321)
	jg = *(*int32)(unsafe.Add(a, _consts[20]))
	jh = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = eB
	aX = base.B2i32(eD == 0)
	aq = jg
	ba = eC
	bb = eD
	ar = jh
	goto ax
ay:
	eE = ji
	goto az
aA:
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(d == 8) != 0 {
		goto c3
	}
	c6 = ba
c4:
	jR = m.G1
	if jR == 0 {
		e1 = aK
		e2 = aX
		D = c6
		e3 = bb
		goto aK
	}
	c7 = c6
	goto aB
c3:
	eF = 0
	jk = m.G1
	if jk == 2 {
		goto c5
	}
	cZ = aq
	c0 = ar
	c1 = 5
	c2 = ba
	eG = eF
c6:
	ju = m.G1
	if ju == 2 {
		goto c7
	}
	eH = eF
c8:
	jB = m.G1
	if jB == 0 {
		goto c9
	}
	c4 = cZ
	c5 = eG
da:
	jD = m.G1
	eL = 0
	if base.B2i32(jD == eL)|base.B2i32(eH == eL) != 0 {
		goto db
	}
	eN = c4
dc:
	jG = m.G1
	if jG == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jQ = m.G1
	if jQ == 1 {
		f = aK
		g = ap
		h = aX
		i = aq
		j = T
		k = ba
		l = c
		n = bb
		o = Y
		p = U
		q = ar
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 8
		goto a
	}
	c6 = eO
	goto c4
c5:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 20
	jo = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(bc)))
	jq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	js = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cZ = jp
	c0 = jq
	c1 = jr
	c2 = js
	eG = jt
	goto c6
de:
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = b0
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + 4
	jM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c4
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = c5
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP + 20
	eO = 0
	goto u
c7:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	eH = jA
	goto c8
c9:
	c3 = *(*int32)(unsafe.Add(a, uint32(cZ+28)))
	if c3 != 0 {
		goto df
	}
	eJ = c3
	eK = 0
dg:
	c4 = eJ
	c5 = eK
	goto da
df:
	eI = c3 + 12
	jC = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = eI
	eK = jC
	goto dg
db:
	b0 = 0
	eM = 1
	m.StepsLeft = b - 1
	jE = Fn2660(m, c5, c0, c1, b0, b0, b0, eM, c2)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == eM {
		goto de
	}
	eN = jE
	goto dc
dd:
	eO = eN
	goto u
aC:
	eP = 0
	jT = m.G1
	if jT == 2 {
		goto dh
	}
	c8 = aq
	c9 = ar
	da = 8197
	db = 20
	eQ = eP
di:
	j3 = m.G1
	if j3 == 2 {
		goto dj
	}
	eR = eP
dk:
	ka = m.G1
	if ka == 0 {
		goto dl
	}
	dd = c8
	de = eQ
dm:
	kc = m.G1
	eV = 0
	if base.B2i32(kc == eV)|base.B2i32(eR == eV) != 0 {
		goto dn
	}
	eX = dd
do:
	kf = m.G1
	if kf == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kp = m.G1
	if kp == 1 {
		f = aK
		g = ap
		h = aX
		i = aq
		j = T
		k = c7
		l = c
		n = bb
		o = Y
		p = U
		q = ar
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 9
		goto a
	}
	bg = eY
	goto aD
dh:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 20
	jX = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(jX)))
	jY = *(*int32)(unsafe.Add(a, uint32(be)))
	jZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	c8 = jY
	c9 = jZ
	da = j0
	db = j1
	eQ = j2
	goto di
dq:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = b1
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = de
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	eY = 0
	goto v
dj:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eR = j9
	goto dk
dl:
	dc = *(*int32)(unsafe.Add(a, uint32(c8+28)))
	if dc != 0 {
		goto dr
	}
	eT = dc
	eU = 0
ds:
	dd = eT
	de = eU
	goto dm
dr:
	eS = dc + 12
	kb = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = eS
	eU = kb
	goto ds
dn:
	b1 = 0
	eW = 1
	m.StepsLeft = b - 1
	kd = Fn2660(m, de, c9, da, b1, b1, b1, eW, db)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == eW {
		goto dq
	}
	eX = kd
	goto do
dp:
	eY = eX
	goto v
aE:
	eZ = aK + 30
	*(*int32)(unsafe.Add(a, uint32(bg+16))) = eZ
	b2 = aK + 31
	b3 = bg + 12
	df = eZ
	goto aF
aG:
	e0 = 1
	m.StepsLeft = b - 1
	ks = Fn2766(m, b2, e0)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == e0 {
		f = b2
		g = ap
		h = b3
		i = aq
		j = T
		k = bg
		l = c
		n = df
		o = Y
		p = U
		q = ar
		r = e
		s = V
		t = C
		u = A
		v = aa
		w = W
		x = X
		y = ab
		z = 10
		goto a
	}
	b4 = ks
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(kv)
	goto aJ
aL:
	dg = I + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e4&8192 != 0 {
		goto dt
	}
	e5 = dg
du:
	ky = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e6 = 127
	e7 = int32(uint32(e4)>>22) & e6
	b5 = e7
	bh = base.B2i32(e7 != e6)
	E = dg
	F = e5
	G = ky
	goto aM
dt:
	kx = *(*int32)(unsafe.Add(a, uint32(dg)))
	e5 = kx
	goto du
aN:
	e8 = kz
	goto aO
aP:
	kA = m.G1
	if base.B2i32(kA == 0)|base.B2i32(d == 11) != 0 {
		goto dv
	}
	e9 = b5
dw:
	bi = e9
	goto aQ
dv:
	m.StepsLeft = b - 1
	kB = Fn1944(m, I)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		f = b5
		g = ap
		h = bh
		i = aq
		j = T
		k = D
		l = c
		n = E
		o = Y
		p = U
		q = ar
		r = e
		s = V
		t = C
		u = A
		v = F
		w = W
		x = X
		y = G
		z = 11
		goto a
	}
	e9 = kB
	goto dw
aR:
	dh = 0
	if bi < dh {
		di = dh
		goto w
	}
	fa = bi & 16777215
	kE = *(*int32)(unsafe.Add(a, _consts[45]))
	if kE <= fa {
		di = dh
		goto w
	}
	kF = *(*int32)(unsafe.Add(a, uint32(fa*12)+uint32(_consts[46])))
	di = kF
w:
	B = di
	goto aS
aT:
	kH = m.G1
	if kH == 2 {
		goto dx
	}
	bj = D
	bk = B
dy:
	kO = m.G1
	if kO == 2 {
		goto dz
	}
	dj = 0
dA:
	kV = m.G1
	if bk != 0 {
		goto dB
	}
	fc = 1
dC:
	if fc != 0 {
		goto dD
	}
	b6 = bj
dE:
	k0 = m.G1
	if k0 == 0 {
		goto dF
	}
	dl = bk
dG:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(dj == 1) != 0 {
		goto dH
	}
	fg = b6
dI:
	k5 = m.G1
	if k5 == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	lf = m.G1
	if lf == 1 {
		f = bi
		g = ap
		h = bh
		i = aq
		j = T
		k = D
		l = c
		n = E
		o = B
		p = U
		q = ar
		r = e
		s = V
		t = C
		u = A
		v = F
		w = W
		x = X
		y = G
		z = 12
		goto a
	}
	fl = dm
	goto aU
dx:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 8
	kL = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(kL)))
	kM = *(*int32)(unsafe.Add(a, uint32(fb)))
	kN = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	bj = kM
	bk = kN
	goto dy
x:
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = fj
	k8 = m.G2
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = la + 4
	lb = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fh
	*(*int32)(unsafe.Add(a, uint32(fk)+4)) = fi
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 8
	dm = 0
	goto j
dz:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 4
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	dj = kU
	goto dA
dB:
	fc = kV
	goto dC
dD:
	kW = m.G1
	fd = 0
	if base.B2i32(kW == fd)|base.B2i32(dj == fd) != 0 {
		goto dK
	}
	dk = bj
dL:
	kZ = m.G1
	if kZ == 0 {
		goto dM
	}
	b6 = dk
	goto dE
dK:
	fe = 0
	m.StepsLeft = b - 1
	kX = Fn1971(m, bj, fe)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		fh = bj
		fi = bk
		fj = fe
		goto x
	}
	dk = kX
	goto dL
dM:
	dm = dk
	goto j
dF:
	k1 = *(*int32)(unsafe.Add(a, uint32(bk+68)))
	dl = k1 & 16777215
	goto dG
dH:
	m.StepsLeft = b - 1
	k3 = Fn1971(m, b6, dl)
	a = m.M
	b = m.StepsLeft
	ff = 1
	k4 = m.G1
	if k4 == ff {
		fh = b6
		fi = dl
		fj = ff
		goto x
	}
	fg = k3
	goto dI
dJ:
	dm = fg
	goto j
aV:
	lh = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if lh == 1 {
		goto dN
	}
	fn = 2097152
dO:
	lj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = fn | lj&-3145729
	dn = 0
	fo = base.B2i32(c&3 != dn)
	fp = dn
	fq = fo
	fr = F
	fs = -1
	J = I + 8
	L = fo | base.B2i32(c == dn)
	goto aW
dN:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(B+71))))
	if li&1 != 0 {
		goto dP
	}
	fm = 1048576
dQ:
	fn = fm
	goto dO
dP:
	fm = 2097152
	goto dQ
aY:
	bl = *(*int32)(unsafe.Add(a, _consts[20]))
	ll = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	aM = ll
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if lm != 0 {
		goto dS
	}
dT:
	lo = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	if lp&2147418113 == 1717960705 {
		goto dU
	}
	fw = aM + 28
	lq = *(*int32)(unsafe.Add(a, uint32(bl)))
	lr = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if uint32(fw) < uint32(lq+lr<<2) {
		aM = fw
		goto dR
	}
y:
	fz = bl + 52
dV:
	fA = 2
	ds = *(*int32)(unsafe.Add(a, uint32(fz)))
	if ds == 0 {
		b8 = fA
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ds)))
	if lx&61440 != 8192 {
		b8 = fA
		goto z
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	b8 = ly
z:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b8
	S = b8
	H = do
	goto aZ
k:
	lw = *(*int32)(unsafe.Add(a, uint32(bl+48)))
	if lw == b7 {
		goto y
	}
	fz = b7 - 8
	goto dV
dU:
	lv = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	fy = *(*int32)(unsafe.Add(a, uint32(lv+4)))
	if fy == 0 {
		goto y
	}
	b7 = fy
	goto k
dW:
	dq = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if ls&2 != 0 {
		b7 = dq
		goto k
	}
	fx = dq
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int32)(unsafe.Add(a, uint32(fx-4)))
	dr = lt & -4
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if lu&2 == 0 {
		fx = dr
		goto dX
	}
	b7 = dr
	goto k
dS:
	ln = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if ln != 0 {
		goto dW
	}
	goto dT
a0:
	if L == 0 {
		goto dY
	}
dZ:
	lB = *(*int32)(unsafe.Add(a, uint32(S+24)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = *(*int32)(unsafe.Add(a, uint32(S+28)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	aN = lE
	aO = lC
	bm = base.B2i32(A == 0)
	goto a1
dY:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	lA = base.B2i32(dt&31 == 5)
	if dt&31 == 5 {
		fS = lA
		bq = dp
		dz = dt
		goto a7
	}
	goto dZ
a2:
	fB = lF
	goto a3
a4:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(d == 13) != 0 {
		goto d0
	}
	cg = bm
d1:
	mq = m.G1
	if mq == 0 {
		goto d2
	}
	ch = cg
	goto a5
d0:
	b9 = 0
	lH = m.G1
	if lH == 2 {
		goto d3
	}
	as = b9
	fC = b9
	fD = b9
d4:
	lP = m.G1
	if lP == 2 {
		goto d5
	}
	dv = b9
d6:
	lW = m.G1
	if lW == 0 {
		goto d7
	}
	aY = fC
	bn = fD
d8:
	lX = m.G1
	if lX == 0 {
		goto d9
	}
	cd = as
	ce = aY
	cf = bn
ea:
	l7 = m.G1
	fG = 0
	if base.B2i32(l7 == fG)|base.B2i32(dv == fG) != 0 {
		goto eb
	}
	fH = ce
ec:
	bo = cd
	aZ = fH
	bp = cf
e:
	ma = m.G1
	if ma == 0 {
		goto ed
	}
	fI = bo
	fJ = aZ
	fK = bp
ee:
	mb = m.G1
	if mb == 0 {
		goto ef
	}
	dx = fI
eg:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(dv == 1) != 0 {
		goto eh
	}
ei:
	mf = m.G1
	if mf == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mp = m.G1
	if mp == 1 {
		f = aN
		g = aO
		h = bm
		i = S
		j = aL
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 13
		goto a
	}
	cg = fQ
	goto d1
d3:
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK - 12
	lL = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(lL)))
	lM = *(*int32)(unsafe.Add(a, uint32(du)))
	lN = *(*int32)(unsafe.Add(a, uint32(du)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(du)+8))
	as = lM
	fC = lO
	fD = lN
	goto d4
B:
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = fP
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 4
	ml = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fM
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = fO
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = fN
	mm = m.G2
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = mo + 12
	fQ = 0
	goto A
d5:
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS - 4
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	dv = lV
	goto d6
d7:
	fE = 2
	aY = fE
	bn = base.B2i32(S == fE)
	goto d8
d9:
	if bn != 0 {
		bo = as
		aZ = aY
		bp = bn
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if lY == 0 {
		fI = as
		fJ = aY
		fK = bn
		goto ee
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S+20)))
	if ca <= as {
		bo = as
		aZ = aY
		bp = ca
		goto e
	}
	if as < 0 {
		goto ek
	}
	cb = as
el:
	fF = 2
	lZ = *(*int32)(unsafe.Add(a, uint32(S+24)))
	cc = *(*int32)(unsafe.Add(a, uint32(lZ+cb<<(uint(fF)%32))))
	if cc == -1 {
		bo = cb
		aZ = fF
		bp = cc
		goto e
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	l5 = *(*int32)(unsafe.Add(a, uint32(S+28)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5+cb<<2)))
	cd = l6 - cc
	ce = l4
	cf = cc
	goto ea
ek:
	dw = as + ca
	if dw <= 0 {
		bo = dw
		aZ = aY
		bp = ca
		goto e
	}
	cb = dw
	goto el
eb:
	m.StepsLeft = b - 1
	l8 = Fn5304(m, ce, cf, cd)
	a = m.M
	b = m.StepsLeft
	l9 = m.G1
	if l9 == 1 {
		fM = cd
		fN = ce
		fO = cf
		fP = 0
		goto B
	}
	fH = l8
	goto ec
ed:
	fQ = aZ
	goto A
ef:
	mc = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = mc
	goto eg
eh:
	m.StepsLeft = b - 1
	Fn2311(m, dx, 16876968, 0)
	a = m.M
	b = m.StepsLeft
	fL = 1
	me = m.G1
	if me == fL {
		fM = dx
		fN = fJ
		fO = fK
		fP = fL
		goto B
	}
	goto ei
ej:
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	fR = base.B2i32(e == 0)
	if e == 0 {
		at = aN
		au = aO
		ci = cg
		dB = S
		br = fR
		goto ba
	}
	bw = aN
	bx = aO
	dO = cg
	by = S
	ct = fR
	goto p
a6:
	if e != 0 {
		bw = aN
		bx = aO
		dO = ch
		by = S
		ct = aL
		goto p
	}
	ai = aN
	ad = aO
	dE = ch
	cn = S
	aB = aL
	goto n
a8:
	mt = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dA = bq + mt
	if e != 0 {
		cj = dA
		ck = bq
		cl = dz
		cm = S
		f3 = aL
		goto bi
	}
	fT = base.B2i32(A == 0)
	if A == 0 {
		ai = dA
		ad = bq
		dE = c
		cn = fT
		aB = aL
		goto n
	}
	fU = dA
	fV = c
	fW = fT
	goto a9
bb:
	m.StepsLeft = b - 1
	mv = Fn6302(m, ci)
	a = m.M
	b = m.StepsLeft
	mw = m.G1
	if mw == 1 {
		f = at
		g = au
		h = ci
		i = dB
		j = br
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 14
		goto a
	}
	Z = mv
	goto bc
bd:
	my = base.B2i32(Z == 0)
	if Z == 0 {
		dC = my
		goto l
	}
	fX = Z & 3
	if fX != 0 {
		dC = fX
		goto l
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Z)))
	mz = base.B2i32(fY&31 != 5)
	if fY&31 != 5 {
		dC = mz
		goto l
	}
	aD = at
	aE = au
	bt = Z
	ao = Z
	bu = br
	goto d
l:
	dD = dC
	goto be
bf:
	fZ = 0
	m.StepsLeft = b - 1
	mB = Fn6295(m, Z, 3361, fZ, fZ)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == 1 {
		f = at
		g = au
		h = Z
		i = dD
		j = br
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 15
		goto a
	}
	an = mB
	goto bg
bh:
	mE = base.B2i32(an == 0)
	if an == 0 {
		aP = at
		aQ = au
		aC = Z
		aR = an
		aS = mE
		goto b
	}
	f0 = an & 3
	if f0 != 0 {
		aP = at
		aQ = au
		aC = Z
		aR = an
		aS = f0
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	f2 = base.B2i32(f1&31 != 5)
	if f1&31 != 5 {
		aP = at
		aQ = au
		aC = Z
		aR = an
		aS = f2
		goto b
	}
	aD = at
	aE = au
	bt = Z
	ao = an
	bu = f2
	goto d
bj:
	mG = base.B2i32(O == 0)
	if O == 0 {
		dR = cj
		dS = ck
		dT = cl
		dU = cm
		dV = mG
		goto q
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gu = cj
	gv = ck
	dP = cl
	gw = cm
	gx = mH
	goto bO
bk:
	a0 = dE
	goto bl
bm:
	m.StepsLeft = b - 1
	mK = Fn5305(m, I, ad, a0)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		f = ai
		g = ad
		h = a0
		i = cn
		j = aB
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 16
		goto a
	}
	a1 = mK
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn5291(m, a1, I)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		f = ai
		g = ad
		h = a0
		i = a1
		j = aB
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 17
		goto a
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	mP = Fn2869(m, C, a1)
	a = m.M
	b = m.StepsLeft
	mQ = m.G1
	if mQ == 1 {
		f = ai
		g = ad
		h = a0
		i = a1
		j = aB
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 18
		goto a
	}
	ae = mP
	goto br
bs:
	mS = base.B2i32(ae == 0)
	if ae == 0 {
		dF = mS
		goto m
	}
	f4 = ae & 3
	if f4 != 0 {
		dF = f4
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	mT = base.B2i32(f5&31 != 5)
	if f5&31 != 5 {
		dF = mT
		goto m
	}
	aD = ai
	aE = ad
	bt = ae
	ao = ae
	bu = aB
	goto d
m:
	dG = dF
	goto bt
bu:
	f6 = 0
	m.StepsLeft = b - 1
	mV = Fn6295(m, ae, 3361, f6, f6)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		f = ai
		g = ad
		h = ae
		i = dG
		j = aB
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 19
		goto a
	}
	av = mV
	goto bv
bw:
	mY = base.B2i32(av == 0)
	if av == 0 {
		aP = ai
		aQ = ad
		aC = ae
		aR = av
		aS = mY
		goto b
	}
	f7 = av & 3
	if f7 != 0 {
		aP = ai
		aQ = ad
		aC = ae
		aR = av
		aS = f7
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	f9 = base.B2i32(f8&31 == 5)
	if f8&31 == 5 {
		aD = ai
		aE = ad
		bt = ae
		ao = av
		bu = f9
		goto d
	}
	ga = f9
	goto bx
by:
	dH = 0
	m0 = m.G1
	if m0 == 2 {
		goto em
	}
	aw = aC
	gb = dH
	gc = dH
en:
	m8 = m.G1
	if m8 == 2 {
		goto eo
	}
	dJ = dH
ep:
	nf = m.G1
	if nf == 0 {
		goto eq
	}
	co = gb
	a2 = gc
er:
	ni = m.G1
	gf = 0
	if base.B2i32(ni == gf)|base.B2i32(dJ == gf) != 0 {
		goto es
	}
	dK = co
et:
	nl = m.G1
	if nl == 0 {
		goto eu
	}
ev:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(dJ == 1) != 0 {
		goto ew
	}
	gh = aw
ex:
	np = m.G1
	if np == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	nz = m.G1
	if nz == 1 {
		f = aP
		g = aQ
		h = aC
		i = aR
		j = aS
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 20
		goto a
	}
	gl = gk
	goto bz
em:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 12
	m4 = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, uint32(dI)))
	m6 = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	aw = m5
	gb = m7
	gc = m6
	goto en
D:
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = gj
	ns = m.G2
	nt = m.G2
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	*(*int32)(unsafe.Add(a, uint32(ns))) = nu + 4
	nv = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = aw
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(dL)+8)) = a2
	nw = m.G2
	nx = m.G2
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = ny + 12
	gk = 0
	goto C
eo:
	m9 = m.G2
	na = m.G2
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	*(*int32)(unsafe.Add(a, uint32(m9))) = nb - 4
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	dJ = ne
	goto ep
eq:
	ng = m.G0
	gd = ng - 16
	m.G0 = gd
	if aw == 0 {
		goto E
	}
	if aw&3 != 0 {
		goto E
	}
	bs = aw + 4
f:
	nh = *(*int32)(unsafe.Add(a, uint32(bs)))
	co = nh
	a2 = gd
	goto er
E:
	switch aw {
	case 0:
		bs = 18598476
		goto f
	default:
	case 2:
		goto ez
	case 6:
		goto eA
	}
	if aw&1 != 0 {
		goto eB
	}
	ge = 18599684
eC:
	bs = ge
	goto f
eA:
	bs = 18598472
	goto f
ez:
	bs = 18598468
	goto f
eB:
	ge = 18598396
	goto eC
es:
	m.StepsLeft = b - 1
	nj = Fn6022(m, co)
	a = m.M
	b = m.StepsLeft
	nk = m.G1
	if nk == 1 {
		gi = co
		gj = 0
		goto D
	}
	dK = nj
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(a2))) = dK
	goto ev
ew:
	m.StepsLeft = b - 1
	nn = Fn5170(m, 16902891, a2)
	a = m.M
	b = m.StepsLeft
	gg = 1
	no = m.G1
	if no == gg {
		gi = dK
		gj = gg
		goto D
	}
	gh = nn
	goto ex
ey:
	m.G0 = a2 + 16
	gk = gh
	goto C
bA:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	nB = base.B2i32(gm&32 == 0)
	if gm&32 == 0 {
		goto eD
	}
	nC = *(*int32)(unsafe.Add(a, uint32(E)))
	gn = nC
eE:
	cp = base.B2i32(gn != F)
	bv = nB
	goto bB
eD:
	gn = E
	goto eE
bC:
	if cp != 0 {
		dN = aD
		cr = cp
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(J)))
	nE = base.B2i32(G != gp)
	if G != gp {
		dN = aD
		cr = nE
		goto o
	}
	gq = base.B2i32(ao != D)
	if ao != D {
		aF = aD
		R = aE
		cw = gq
		aT = ao
		bC = bv
		af = O
		goto h
	}
	nF = *(*int32)(unsafe.Add(a, _consts[30]))
	cq = nF
	dM = gq
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn2311(m, cq, 16794090, 0)
	a = m.M
	b = m.StepsLeft
	nH = m.G1
	if nH == 1 {
		f = cq
		g = aE
		h = dM
		i = ao
		j = bv
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 21
		goto a
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	nK = *(*int32)(unsafe.Add(a, _consts[30]))
	cs = nK
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2311(m, cs, 16870522, 0)
	a = m.M
	b = m.StepsLeft
	nM = m.G1
	if nM == 1 {
		f = cs
		g = aE
		h = cr
		i = ao
		j = bv
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 22
		goto a
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	nP = base.B2i32(O == 0)
	if O == 0 {
		dR = bw
		dS = bx
		dT = nP
		dU = by
		dV = ct
		goto q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if L != 0 {
		bz = bw
		bA = bx
		dQ = by
		a3 = gr
		cu = c
		goto bT
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = nQ
	gt = gr
	goto bN
bP:
	gz = dP
	goto bS
bQ:
	gy = 2
	goto bR
bU:
	cv = dQ
	goto bV
bW:
	m.StepsLeft = b - 1
	nU = Fn4835(m, a3, I, cv, cu)
	a = m.M
	b = m.StepsLeft
	nV = m.G1
	if nV == 1 {
		f = bz
		g = bA
		h = cu
		i = cv
		j = a3
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = O
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 23
		goto a
	}
	bB = nU
	goto bX
bY:
	nX = base.B2i32(0 <= O)
	if 0 <= O {
		aF = bz
		R = bA
		cw = nX
		aT = bB
		bC = a3
		af = O
		goto h
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aF = bz
	R = bA
	cw = gA
	aT = bB
	bC = a3
	af = base.B2i32(bB != gA)
	goto h
bZ:
	nZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gB = nZ
	gC = 0
	goto b0
b1:
	cx = cw
	goto b2
b3:
	if cx != 0 {
		dW = cx
		ax = bC
		goto b7
	}
	if B == 0 {
		goto eF
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(B+68)))
	gD = n2 & 16777215
eG:
	cy = R - H
	cz = gD
	goto b4
eF:
	gD = 0
	goto eG
b5:
	gE = 0
	m.StepsLeft = b - 1
	n4 = Fn5316(m, D, Q, cy, cz, gE, gE)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		f = aF
		g = R
		h = cy
		i = aT
		j = cz
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 24
		goto a
	}
	gF = n4
	goto b6
b8:
	m.StepsLeft = b - 1
	n7 = Fn5318(m, D, aT)
	a = m.M
	b = m.StepsLeft
	n8 = m.G1
	if n8 == 1 {
		f = aF
		g = R
		h = dW
		i = aT
		j = ax
		k = D
		l = c
		n = E
		o = B
		p = Q
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 25
		goto a
	}
	ag = n7
	goto b9
ca:
	cA = aT
	goto cb
cc:
	if cA != 0 {
		ay = aF
		cH = cA
		gN = Q
		goto cm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if cB <= R {
		goto eH
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if ob&32 != 0 {
		goto eI
	}
	dX = E
eJ:
	cC = dX + cB
	dY = cB
	cD = dX + R
	goto cd
eH:
	a4 = R
	d4 = R
	bF = cB
	a5 = Q
	goto r
eI:
	oc = *(*int32)(unsafe.Add(a, uint32(E)))
	dX = oc
	goto eJ
ce:
	oe = m.G1
	if oe == 2 {
		goto eK
	}
	cE = cD
	d0 = cC
	d1 = B
eL:
	om = m.G1
	on = m.G1
	if on == 2 {
		goto eM
	}
	gG = 0
eN:
	if base.B2i32(om == 0)|base.B2i32(gG == 0) != 0 {
		goto eO
	}
	gH = cE
eP:
	ow = m.G1
	if ow == 0 {
		goto eQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	oG = m.G1
	if oG == 1 {
		f = cC
		g = R
		h = ag
		i = dY
		j = ax
		k = D
		l = c
		n = E
		o = B
		p = cD
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 26
		goto a
	}
	bD = gI
	goto cf
eK:
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh - 12
	oi = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(oi)))
	oj = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ok = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	cE = oj
	d0 = ok
	d1 = ol
	goto eL
eR:
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = 0
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 4
	oC = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = cE
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(d2)+8)) = d1
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + 12
	gI = 0
	goto F
eM:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	gG = ot
	goto eN
eO:
	m.StepsLeft = b - 1
	ou = Fn4948(m, cE, d0, d1)
	a = m.M
	b = m.StepsLeft
	ov = m.G1
	if ov == 1 {
		goto eR
	}
	gH = ou
	goto eP
eQ:
	gI = gH
	goto F
cg:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if oI&32 != 0 {
		goto eS
	}
	gJ = E
eT:
	if B == 0 {
		goto eU
	}
	oK = *(*int32)(unsafe.Add(a, uint32(B+68)))
	gK = oK & 16777215
eV:
	cF = gJ + R
	cG = gK
	goto ch
eS:
	oJ = *(*int32)(unsafe.Add(a, uint32(E)))
	gJ = oJ
	goto eT
eU:
	gK = 0
	goto eV
ci:
	gL = 0
	m.StepsLeft = b - 1
	oM = Fn5316(m, ag, cF, bD, cG, gL, gL)
	a = m.M
	b = m.StepsLeft
	oN = m.G1
	if oN == 1 {
		f = bD
		g = R
		h = ag
		i = cF
		j = ax
		k = D
		l = c
		n = E
		o = B
		p = cG
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 27
		goto a
	}
	goto cj
ck:
	gM = bD
	goto cl
cn:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if oQ&32 != 0 {
		goto eW
	}
	gO = E
eX:
	gP = gO + ay
	gQ = *(*int32)(unsafe.Add(a, uint32(J)))
	gR = base.B2i32(gQ < ay)
	if gQ < ay {
		a4 = ay
		d4 = gR
		bF = cH
		a5 = gP
		goto r
	}
	d3 = gR
	cI = gP
	goto co
eW:
	oR = *(*int32)(unsafe.Add(a, uint32(E)))
	gO = oR
	goto eX
cp:
	m.StepsLeft = b - 1
	oT = Fn5507(m, c, I, ay, af)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == 1 {
		f = ay
		g = d3
		h = ag
		i = cH
		j = ax
		k = D
		l = c
		n = E
		o = B
		p = cI
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 28
		goto a
	}
	bE = oT
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ac + 8
	gS = base.B2i32(0 <= bE)
	if 0 <= bE {
		do = ay
		dp = bE
		ft = ag
		fu = gS
		aL = ax
		Q = cI
		fv = H
		O = af
		goto aX
	}
	gT = gS
	goto cs
ct:
	gU = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cJ = gU
	bG = base.B2i32(gU <= a4)
	goto cu
cv:
	if bG != 0 {
		d5 = a4
		d6 = cJ
		goto cz
	}
	if B == 0 {
		goto eY
	}
	oY = *(*int32)(unsafe.Add(a, uint32(B+68)))
	gV = oY & 16777215
eZ:
	cK = cJ - a4
	cL = gV
	goto cw
eY:
	gV = 0
	goto eZ
cx:
	gW = 0
	m.StepsLeft = b - 1
	o0 = Fn5316(m, ag, a5, cK, cL, gW, gW)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		f = cK
		g = cL
		h = ag
		i = bF
		j = ax
		k = D
		l = c
		n = bG
		o = B
		p = a5
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 29
		goto a
	}
	goto cy
cA:
	gX = 1
	m.StepsLeft = b - 1
	o3 = Fn5507(m, c, I, H, gX)
	a = m.M
	b = m.StepsLeft
	o4 = m.G1
	if o4 == gX {
		f = d5
		g = d6
		h = ag
		i = bF
		j = ax
		k = D
		l = c
		n = bG
		o = B
		p = a5
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 30
		goto a
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn5273(m, I, ag)
	a = m.M
	b = m.StepsLeft
	o7 = m.G1
	if o7 == 1 {
		f = d5
		g = d6
		h = ag
		i = bF
		j = ax
		k = D
		l = c
		n = bG
		o = B
		p = a5
		q = H
		r = e
		s = af
		t = C
		u = A
		v = F
		w = J
		x = L
		y = G
		z = 31
		goto a
	}
	goto cD
cE:
	gY = ag
	goto cF
cG:
	m.G0 = ac + 16
	m.StepsLeft = b
	return bH
}
func Fn5896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, e9, fa, fb, fc, fd, C, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var c, d, g, dv, dw, dx, z, dy, dz, fn, fo, fp, fq, fr, fs, ft int32
	var i, fu, fv, dA, b6, dB, fw, bc, G, H, bd, e, fx, fy, be, fz int32
	var dC, b7, b8, fA, dD, fB, fC, Y, fD, dE, dF, bf, at, fE, fF, dG int32
	var fG, b9, fH, bg, fI, dH, fJ, bh, fK, dI, ca, cb, fL, fM, fN, Z int32
	var fO, dJ, dK, bi, bj, fP, fQ, fR, bk, fS, dL, dM, dN, dO, cc, dP int32
	var dQ, fT, au, dR, cd, fU, bl, av, fV, ce, dS, dT, dU, cf, bm, cg int32
	var ch, fW, fX, fY, S, fZ, f0, ci, dV, aw, f1, f2, bn, bo, bp, ax int32
	var bq, f3, dW, f4, f5, f6, f7, f8, ay, f9, ga, gb, gc, gd, br, cj int32
	var ck, cl, cm, ge, gf, gg, gh, gi, gj, gk, gl, dX, dY, gm, gn, dZ int32
	var gp, gq, gr, gs, gt, gu, gv, az, gw, gx, gy, d0, gz, aA, gA, d1 int32
	var d2, L, v, x, D, h, gB, gC, gD, gE, d3, aB, bs, aC, aa, gF int32
	var d4, cn, gG, aD, gH, gI, gJ, gK, gL, aE, gM, gN, gO, gP, gQ, A int32
	var d5, d6, co, cp, gR, gS, gT, gU, gV, gW, gX, bt, gY, d7, bu, bv int32
	var gZ, d8, g0, d9, g1, g2, E, g3, bw, cq, bx, by, g4, ea, eb, bz int32
	var bA, g5, ec, g6, g7, ed, g8, ee, cr, g9, ha, ef, hb, eg, eh, cs int32
	var ct, hc, hd, he, hf, ei, T, hg, cu, cv, cw, cx, cy, hh, hi, hj int32
	var hk, hl, hm, aF, hn, ho, hp, hq, bB, hr, hs, ht, f, hu, hv, aG int32
	var hw, ej, hx, hy, hz, ek, U, bC, hA, hB, cz, cA, hC, hD, bD, hE int32
	var el, em, bE, bF, hF, en, cB, hG, eo, hH, ep, hI, eq, aH, bG, hJ int32
	var cC, cD, hK, hL, cE, hM, er, aI, bH, hN, cF, cG, hO, hP, cH, hQ int32
	var es, aJ, bI, hR, cI, cJ, hS, hT, cK, hU, et, aK, bJ, hV, cL, cM int32
	var hW, hX, cN, hY, cO, hZ, eu, cP, aL, h0, h1, h2, bK, h3, ev, h4 int32
	var h5, h6, aM, h7, h8, h9, bL, bM, I, ia, ew, ib, ic, id, ie, ig int32
	var aN, ih, ii, ij, ik, il, bN, cQ, cR, cS, cT, im, in, io, ip, iq int32
	var ir, is, it, ex, ey, iu, iv, ez, iw, ix, iy, iz, iA, iB, iC, aO int32
	var iD, iE, iF, eA, iG, V, iH, eB, ab, iI, iJ, iK, bO, iL, eC, cU int32
	var iM, eD, bP, bQ, bR, iN, eE, eF, cV, cW, J, K, iO, iP, iQ, eG int32
	var W, bS, iR, iS, cX, cY, iT, iU, bT, iV, iW, iX, eH, eI, bU, N int32
	var iY, eJ, cZ, iZ, eK, i0, eL, i1, eM, aP, bV, i2, c0, c1, i3, i4 int32
	var c2, i5, eN, aQ, bW, i6, c3, c4, i7, i8, c5, i9, eO, aR, bX, ja int32
	var c6, c7, jb, jc, c8, jd, eP, aS, bY, je, c9, da, jf, jg, db, jh int32
	var eQ, ji, jj, O, eR, eS, B, X, jk, eT, jl, dc, eU, ac, ad, jm int32
	var jn, jo, jp, jq, jr, eV, bZ, P, js, jt, dd, de, ju, jv, aT, jw int32
	var jx, jy, eW, jz, aU, ae, aV, aW, aX, aY, aZ, jA, eX, jB, jC, jD int32
	var jE, jF, eY, jG, jH, df, eZ, jI, jJ, jK, jL, jM, jN, jO, e0, jP int32
	var jQ, dg, jR, dh, di, jS, e1, jT, jU, jV, jW, jX, jY, jZ, j0, e2 int32
	var j1, j2, j3, j4, j5, af, ag, ah, ai, aj, ak, al, j6, j7, j8, dj int32
	var dk, e3, dl, dm, dn, do, j9, ka, e4, a0, e5, a1, e6, e7, dp, dq int32
	var b0, kb, kc, kd, Q, a2, a3, a4, a5, a6, a7, a8, am, ke, kf, kg int32
	var e8, b1, an, kh, ki, kj, kk, kl, km, b2, b3, kn, j, k, l, n int32
	var o, p, q, r, s, t, ko, kp, kq, kr, ks, kt, F, ku, kv, kw int32
	var kx, w, ky, ao, kz, kA, dr, y, b4, ds, kB, ap, kC, kD, dt, aq int64
	var a9, kE, ar, ba, as, du, b5, kF, bb, u int64
	_ = kl
	R = 0
	e9 = m.G1
	if e9 == 2 {
		goto D
	}
	c = l0
	d = l1
	g = l2
	dv = R
	dw = R
	dx = R
	z = R
	dy = R
	dz = R
	w = 0
E:
	fn = m.G1
	if fn == 2 {
		goto F
	}
	i = R
G:
	fu = m.G1
	if fu == 0 {
		goto H
	}
	bc = dv
	G = dw
	H = dx
	bd = dy
	e = dz
I:
	fx = m.G1
	if fx == 0 {
		goto J
	}
	be = bc
K:
	fz = m.G1
	if be != 0 {
		goto L
	}
	dC = 1
M:
	if dC != 0 {
		goto N
	}
	bf = be
	at = bd
O:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	b9 = bf
Q:
	fH = m.G1
	if fH != 0 {
		goto R
	}
	bg = base.B2i32(g != b9)
S:
	fI = m.G1
	if fI == 0 {
		goto T
	}
	bh = bg
U:
	fK = m.G1
	if bh != 0 {
		goto V
	}
	dI = 1
W:
	if dI != 0 {
		goto X
	}
	bi = bh
	bj = at
Y:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
	bk = bi
aa:
	fS = m.G1
	if fS == 0 {
		goto ab
	}
	dN = bk
	dO = G
ac:
	cc = dN
	dP = dO
	dQ = bj
ad:
	fT = m.G1
	if fT == 0 {
		goto ae
	}
	au = cc
	dR = dP
	cd = dQ
af:
	fU = m.G1
	if fU == 0 {
		goto ag
	}
	cf = au
	bm = dR
	cg = H
	ch = cd
ah:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 4) != 0 {
		goto ai
	}
	S = cf
aj:
	fZ = m.G1
	if fZ == 0 {
		goto ak
	}
	bn = S
	bo = bm
	bp = cg
	ax = z
	bq = ch
al:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 5) != 0 {
		goto am
	}
	aA = bo
an:
	gA = m.G1
	if gA == 0 {
		goto ao
	}
	d2 = bn
ap:
	L = d2
	v = aA
	x = bp
	D = ax
	h = bq
b:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(i == 6) != 0 {
		goto aq
	}
ar:
	gD = m.G1
	if gD == 0 {
		goto as
	}
	aC = L
	aa = D
at:
	gF = m.G1
	if gF == 0 {
		goto au
	}
	cn = aC
av:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(i == 7) != 0 {
		goto aw
	}
ax:
	bB = cn
n:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(i == 8) != 0 {
		goto ay
	}
	f = bB
az:
	hu = m.G1
	if hu == 0 {
		goto aA
	}
	aG = aa
aB:
	hw = m.G1
	if aG != 0 {
		goto aC
	}
	ej = 1
aD:
	if ej == 0 {
		bP = v
		bQ = x
		bR = aG
		b4 = w
		goto o
	}
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(i == 9) != 0 {
		goto aE
	}
	ao = w
aF:
	hz = m.G1
	if hz == 0 {
		goto aG
	}
	U = x
	bC = aG
aH:
	hA = m.G1
	if hA == 0 {
		goto aI
	}
	cA = bC
aJ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(i == 10) != 0 {
		goto aK
	}
aL:
	bD = cA
h:
	hE = m.G1
	if hE == 0 {
		goto aM
	}
	bE = U
	bF = bD
aN:
	hF = m.G1
	if hF == 0 {
		goto aO
	}
	cB = bE
aP:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(i == 11) != 0 {
		goto aQ
	}
aR:
	ep = cB
aS:
	hI = m.G1
	if hI == 0 {
		goto aT
	}
	aH = ep
	bG = bF
	y = ao
aU:
	hJ = m.G1
	if hJ == 0 {
		goto aV
	}
	cD = bG
aW:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 12) != 0 {
		goto aX
	}
aY:
	cE = cD
p:
	hM = m.G1
	if hM == 0 {
		goto aZ
	}
	aI = aH
	bH = cE
a0:
	hN = m.G1
	if hN == 0 {
		goto a1
	}
	cG = bH
a2:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(i == 13) != 0 {
		goto a3
	}
a4:
	cH = cG
q:
	hQ = m.G1
	if hQ == 0 {
		goto a5
	}
	aJ = aI
	bI = cH
a6:
	hR = m.G1
	if hR == 0 {
		goto a7
	}
	cJ = bI
a8:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(i == 14) != 0 {
		goto a9
	}
ba:
	cK = cJ
r:
	hU = m.G1
	if hU == 0 {
		goto bb
	}
	aK = aJ
	bJ = cK
bc:
	hV = m.G1
	if hV == 0 {
		goto bd
	}
	cM = bJ
be:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(i == 15) != 0 {
		goto bf
	}
bg:
	cN = cM
s:
	hY = m.G1
	if hY == 0 {
		goto bh
	}
	cP = aK
	aL = cN
bi:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(i == 16) != 0 {
		goto bj
	}
	bK = cP
bk:
	h3 = m.G1
	if bK != 0 {
		goto bl
	}
	ev = 1
bm:
	if ev == 0 {
		b2 = c
		b3 = e
		goto i
	}
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(i == 17) != 0 {
		goto bn
	}
	aM = bK
bo:
	h7 = m.G1
	if h7 == 0 {
		goto bp
	}
	bL = v
	bM = aM
	I = aL
bq:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(i == 18) != 0 {
		goto br
	}
	V = bL
bs:
	iH = m.G1
	if iH == 0 {
		goto bt
	}
	ab = bM
bu:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(i == 19) != 0 {
		goto bv
	}
	bO = V
bw:
	iL = m.G1
	if iL == 0 {
		goto bx
	}
	bP = bO
	bQ = ab
	bR = I
	b4 = y
o:
	iN = m.G1
	if iN == 0 {
		goto by
	}
	eF = g
bz:
	cV = eF
	cW = bP
	J = bQ
	K = bR
	ds = b4
bA:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(i == 20) != 0 {
		goto bB
	}
	ap = ds
bC:
	iQ = m.G1
	if iQ == 0 {
		goto bD
	}
	W = cV
	bS = cW
bE:
	iR = m.G1
	if iR == 0 {
		goto bF
	}
	cY = bS
bG:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(i == 21) != 0 {
		goto bH
	}
bI:
	bT = cY
j:
	iV = m.G1
	if iV == 0 {
		goto bJ
	}
	bU = W
	N = bT
bK:
	iY = m.G1
	if iY == 0 {
		goto bL
	}
	cZ = bU
bM:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(i == 22) != 0 {
		goto bN
	}
bO:
	eL = cZ
bP:
	i1 = m.G1
	if i1 == 0 {
		goto bQ
	}
	aP = d
	bV = eL
	aq = ap
bR:
	i2 = m.G1
	if i2 == 0 {
		goto bS
	}
	c1 = bV
bT:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(i == 23) != 0 {
		goto bU
	}
bV:
	c2 = c1
t:
	i5 = m.G1
	if i5 == 0 {
		goto bW
	}
	aQ = aP
	bW = c2
bX:
	i6 = m.G1
	if i6 == 0 {
		goto bY
	}
	c4 = bW
bZ:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(i == 24) != 0 {
		goto b0
	}
b1:
	c5 = c4
u:
	i9 = m.G1
	if i9 == 0 {
		goto b2
	}
	aR = aQ
	bX = c5
b3:
	ja = m.G1
	if ja == 0 {
		goto b4
	}
	c7 = bX
b5:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(i == 25) != 0 {
		goto b6
	}
b7:
	c8 = c7
v:
	jd = m.G1
	if jd == 0 {
		goto b8
	}
	aS = aR
	bY = c8
b9:
	je = m.G1
	if je == 0 {
		goto ca
	}
	da = bY
cb:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(i == 26) != 0 {
		goto cc
	}
cd:
	db = da
w:
	jh = m.G1
	if jh == 0 {
		goto ce
	}
	O = aS
	eR = db
	eS = N
	B = J
	X = K
	a9 = aq
cf:
	jk = m.G1
	if jk == 0 {
		goto cg
	}
	ac = eR
	ad = eS
ch:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(i == 27) != 0 {
		goto ci
	}
cj:
	jo = m.G1
	if jo == 0 {
		goto ck
	}
cl:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(i == 28) != 0 {
		goto cm
	}
	ar = a9
cn:
	jr = m.G1
	if jr == 0 {
		goto co
	}
	bZ = O
	P = f
cp:
	js = m.G1
	if js == 0 {
		goto cq
	}
	de = bZ
cr:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(i == 29) != 0 {
		goto cs
	}
ct:
	aT = de
k:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(i == 30) != 0 {
		goto cu
	}
	eW = aT
cv:
	jz = m.G1
	if jz == 0 {
		b2 = c
		b3 = e
		goto i
	}
	aU = eW
	ae = ac
	aV = P
	aW = ad
	aX = B
	aY = X
	aZ = h
	ba = ar
l:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(i == 31) != 0 {
		goto cw
	}
cx:
	j5 = m.G1
	if j5 == 0 {
		goto cy
	}
	af = aU
	ag = ae
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	as = ba
d:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(i == 32) != 0 {
		goto cz
	}
cA:
	j8 = m.G1
	if j8 == 0 {
		goto cB
	}
	dj = af
	dk = ag
	e3 = ah
	dl = ai
	dm = aj
	dn = ak
	do = al
	du = as
cC:
	j9 = m.G1
	if j9 == 0 {
		goto cD
	}
	dq = c
	b0 = e3
cE:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(i == 33) != 0 {
		goto cF
	}
cG:
	kd = m.G1
	if kd == 0 {
		goto cH
	}
	Q = dq
	a2 = dj
	a3 = dk
	a4 = b0
	a5 = dl
	a6 = dm
	a7 = dn
	a8 = do
	am = e
	b5 = du
x:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(i == 34) != 0 {
		goto cI
	}
	bb = b5
cJ:
	kg = m.G1
	if kg == 0 {
		goto cK
	}
	b1 = a2
	an = a4
cL:
	kh = m.G1
	if kh == 0 {
		goto cM
	}
cN:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(i == 35) != 0 {
		goto cO
	}
e:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(i == 36) != 0 {
		goto cP
	}
cQ:
	b2 = Q
	b3 = am
i:
	kn = m.G1
	if kn == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 44
	fd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	ff = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(C)+24))
	kx = *(*int64)(unsafe.Add(a, uint32(C)+28))
	fk = *(*int32)(unsafe.Add(a, uint32(C)+36))
	fl = *(*int32)(unsafe.Add(a, uint32(C)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = fe
	d = fm
	g = ff
	dv = fg
	dw = fh
	dx = fj
	z = fi
	dy = fk
	dz = fl
	w = kx
	goto E
a:
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = t
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks + 4
	kt = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = s
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw + 44
	m.StepsLeft = b
	return 0
F:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	i = ft
	goto G
H:
	fv = m.G0
	dA = fv - 16
	m.G0 = dA
	b6 = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b6
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	fw = dB | 1536
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(fw)
	bc = base.B2i32(g != b6)
	G = dB
	H = b6
	bd = 0
	e = dA
	goto I
J:
	if bc != 0 {
		fy = *(*int32)(unsafe.Add(a, _consts[57]))
		be = fy
		goto K
	}
	L = bc
	v = 2
	x = H
	D = z
	h = bd
	goto b
L:
	dC = fz
	goto M
N:
	b7 = be
	b8 = bd
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = m.G1
	dD = 0
	if base.B2i32(fA == dD)|base.B2i32(i == dD) != 0 {
		goto cT
	}
	Y = b7
cU:
	fD = m.G1
	if fD == 0 {
		goto cV
	}
	dF = b8
cW:
	bf = Y
	at = dF
	goto O
cT:
	m.StepsLeft = b - 1
	fB = Fn5582(m, 16784966, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		j = c
		k = d
		l = g
		n = b7
		o = G
		p = H
		q = z
		r = b8
		s = e
		u = w
		t = 0
		goto a
	}
	Y = fB
	goto cU
cV:
	*(*int32)(unsafe.Add(a, _consts[57])) = Y
	dE = base.B2i32(Y == 0)
	if Y == 0 {
		b7 = Y
		b8 = dE
		goto cS
	}
	dF = dE
	goto cW
P:
	m.StepsLeft = b - 1
	fF = Fn5587(m, bf)
	a = m.M
	b = m.StepsLeft
	dG = 1
	fG = m.G1
	if fG == dG {
		j = c
		k = d
		l = g
		n = bf
		o = G
		p = H
		q = z
		r = at
		s = e
		u = w
		t = dG
		goto a
	}
	b9 = fF
	goto Q
R:
	bg = b9
	goto S
T:
	if bg != 0 {
		fJ = *(*int32)(unsafe.Add(a, _consts[58]))
		bh = fJ
		goto U
	}
	dH = G&63999 | 512
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(dH)
	cc = bg
	dP = dH
	dQ = at
	goto ad
V:
	dI = fK
	goto W
X:
	ca = bh
	cb = at
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(i == 2) != 0 {
		goto cY
	}
	Z = ca
cZ:
	fO = m.G1
	if fO == 0 {
		goto c0
	}
	dK = cb
c1:
	bi = Z
	bj = dK
	goto Y
cY:
	m.StepsLeft = b - 1
	fM = Fn5582(m, 16862698, 3)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		j = c
		k = d
		l = g
		n = ca
		o = G
		p = H
		q = z
		r = cb
		s = e
		u = w
		t = 2
		goto a
	}
	Z = fM
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, _consts[58])) = Z
	dJ = base.B2i32(Z == 0)
	if Z == 0 {
		ca = Z
		cb = dJ
		goto cX
	}
	dK = dJ
	goto c1
Z:
	m.StepsLeft = b - 1
	fQ = Fn5587(m, bi)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		j = c
		k = d
		l = g
		n = bi
		o = G
		p = H
		q = z
		r = bj
		s = e
		u = w
		t = 3
		goto a
	}
	bk = fQ
	goto aa
ab:
	dL = base.B2i32(g != bk)
	if g != bk {
		au = dL
		dR = G
		cd = bj
		goto af
	}
	dM = G & 63999
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(dM)
	dN = dL
	dO = dM
	goto ac
ae:
	L = cc
	v = 2
	x = H
	D = z
	h = 0
	goto b
ag:
	if g&1 != 0 {
		dS = au
		dT = H
		dU = cd
		goto c2
	}
	bl = 2
	av = 0
	if g == av {
		goto c3
	}
	if g&2 != 0 {
		goto c4
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = fV&31 - 5
	switch ce {
	case 0, 5:
		dS = ce
		dT = bl
		dU = av
	default:
		L = ce
		v = g
		x = bl
		D = z
		h = av
		goto b
	}
c2:
	cf = dS
	bm = 2
	cg = dT
	ch = dU
	goto ah
c3:
	L = au
	v = g
	x = bl
	D = z
	h = av
	goto b
c4:
	L = au
	v = g
	x = bl
	D = z
	h = av
	goto b
ai:
	m.StepsLeft = b - 1
	fX = Fn5803(m, g)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = c
		k = d
		l = g
		n = cf
		o = bm
		p = cg
		q = z
		r = ch
		s = e
		u = w
		t = 4
		goto a
	}
	S = fX
	goto aj
ak:
	if S != 2 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	if c == 0 {
		goto y
	}
	if c&3 != 0 {
		goto y
	}
	aw = c + 4
f:
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	f2 = *(*int32)(unsafe.Add(a, _consts[59]))
	bn = f2
	bo = f1
	bp = 2
	ax = e + 8
	bq = 0
	goto al
c5:
	f0 = base.B2i32(S == 10)
	if S == 10 {
		goto c6
	}
	ci = S
c7:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ci
	L = S
	v = bm
	x = ci
	D = z
	h = f0
	goto b
c6:
	ci = 1
	goto c7
y:
	switch c {
	case 0:
		aw = 18598476
		goto f
	default:
	case 2:
		goto c8
	case 6:
		goto c9
	}
	if c&1 != 0 {
		goto da
	}
	dV = 18599684
db:
	aw = dV
	goto f
c9:
	aw = 18598472
	goto f
c8:
	aw = 18598468
	goto f
da:
	dV = 18598396
	goto db
am:
	dW = 2
	f4 = m.G1
	if f4 == dW {
		goto dc
	}
	br = bo
	cj = bn
	ck = 1
	cl = ax
	cm = dW
dd:
	ge = m.G1
	gf = m.G1
	if gf == 2 {
		goto de
	}
	dX = 0
df:
	if base.B2i32(ge == 0)|base.B2i32(dX == 0) != 0 {
		goto dg
	}
	dZ = br
dh:
	gp = m.G1
	if gp == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gz = m.G1
	if gz == 1 {
		j = c
		k = d
		l = g
		n = bn
		o = bo
		p = bp
		q = ax
		r = bq
		s = e
		u = w
		t = 5
		goto a
	}
	aA = d0
	goto an
dc:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 20
	f8 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	ga = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	br = f9
	cj = ga
	ck = gb
	cl = gc
	cm = gd
	goto dd
dj:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = dY
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 4
	gv = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(az))) = br
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = cm
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 20
	d0 = 0
	goto z
de:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	dX = gl
	goto df
dg:
	dY = 0
	m.StepsLeft = b - 1
	gm = Fn6174(m, br, cj, ck, cl, cm, dY)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		goto dj
	}
	dZ = gm
	goto dh
di:
	d0 = dZ
	goto z
ao:
	d1 = base.B2i32(aA == 2)
	if aA == 2 {
		aU = d
		ae = g
		aV = d1
		aW = aA
		aX = bp
		aY = ax
		aZ = bq
		ba = w
		goto l
	}
	d2 = d1
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5909(m, d)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		j = c
		k = d
		l = g
		n = L
		o = v
		p = x
		q = D
		r = h
		s = e
		u = w
		t = 6
		goto a
	}
	goto ar
as:
	gE = base.B2i32(c == 0)
	if c == 0 {
		af = d
		ag = g
		ah = gE
		ai = v
		aj = x
		ak = D
		al = h
		as = w
		goto d
	}
	d3 = c & 3
	if d3 != 0 {
		af = d
		ag = g
		ah = d3
		ai = v
		aj = x
		ak = D
		al = h
		as = w
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = aB & 31
	if bs == 27 {
		af = d
		ag = g
		ah = aB
		ai = v
		aj = x
		ak = bs
		al = h
		as = w
		goto d
	}
	if aB&2048 != 0 {
		af = d
		ag = g
		ah = aB
		ai = v
		aj = x
		ak = bs
		al = h
		as = w
		goto d
	}
	aC = aB
	aa = base.B2i32(bs != 5)
	goto at
au:
	if aa != 0 {
		bB = aC
		goto n
	}
	d4 = base.B2i32(aC&49152 == 0)
	if aC&49152 == 0 {
		bB = d4
		goto n
	}
	cn = d4
	goto av
aw:
	aD = 0
	gH = m.G1
	if gH == 2 {
		goto dk
	}
	A = c
	d5 = aD
	d6 = aD
	co = aD
	cp = aD
dl:
	gR = m.G1
	if gR == 2 {
		goto dm
	}
	bt = aD
dn:
	gY = m.G1
	if gY == 0 {
		goto do
	}
	bu = d5
	bv = d6
dp:
	gZ = m.G1
	if bv != 0 {
		goto dq
	}
	d8 = 1
dr:
	if d8 == 0 {
		T = bu
		goto c
	}
	g0 = m.G1
	d9 = 0
	if base.B2i32(g0 == d9)|base.B2i32(bt == d9) != 0 {
		goto ds
	}
dt:
	g2 = m.G1
	if g2 == 0 {
		goto du
	}
	bw = bu
	cq = bv
	bx = co
	by = cp
dv:
	g4 = m.G1
	if g4 == 0 {
		goto dw
	}
	bz = bw
	bA = cq
dx:
	g5 = m.G1
	if bA != 0 {
		goto dy
	}
	ec = 1
dz:
	if ec != 0 {
		goto dA
	}
	cr = bz
dB:
	g9 = m.G1
	if g9 == 0 {
		goto dC
	}
	eg = cr
	eh = bA
dD:
	cs = eg
	ct = eh
dE:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bt == 2) != 0 {
		goto dF
	}
dG:
	he = m.G1
	if he == 0 {
		goto dH
	}
	ei = cs
dI:
	T = ei
c:
	hg = m.G1
	if hg == 0 {
		goto dJ
	}
A:
	hq = m.G1
	if hq == 1 {
		j = c
		k = d
		l = g
		n = cn
		o = v
		p = x
		q = aa
		r = h
		s = e
		u = w
		t = 7
		goto a
	}
	goto ax
dk:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 20
	gL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(aE)))
	gN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	A = gM
	d5 = gQ
	d6 = gN
	co = gP
	cp = gO
	goto dl
m:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = cy
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = A
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cw
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 20
	goto A
dm:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bt = gX
	goto dn
do:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	bu = d7
	bv = base.B2i32(d7&1074321408 == 0)
	goto dp
dq:
	d8 = gZ
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn5221(m, A)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		cu = bu
		cv = bv
		cw = co
		cx = cp
		cy = 0
		goto m
	}
	goto dt
du:
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if E&8192 == 0 {
		T = E
		goto c
	}
	if E&1073745920 == 0 {
		T = E
		goto c
	}
	if A == 0 {
		T = E
		goto c
	}
	if A&3 != 0 {
		T = E
		goto c
	}
	if E&31 == 27 {
		T = E
		goto c
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bw = E
	cq = 1
	bx = base.B2i32(uint32(E&532676608) < 12582912)
	by = g3
	goto dv
dw:
	if bx != 0 {
		cs = bw
		ct = cq
		goto dE
	}
	ea = 127
	eb = int32(uint32(bw)>>22) & ea
	bz = eb
	bA = base.B2i32(eb != ea)
	goto dx
dy:
	ec = g5
	goto dz
dA:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bt == 1) != 0 {
		goto dK
	}
	ee = bz
dL:
	cr = ee
	goto dB
dK:
	m.StepsLeft = b - 1
	g7 = Fn1944(m, A)
	a = m.M
	b = m.StepsLeft
	ed = 1
	g8 = m.G1
	if g8 == ed {
		cu = bz
		cv = bA
		cw = bx
		cx = by
		cy = ed
		goto m
	}
	ee = g7
	goto dL
dC:
	m.StepsLeft = b - 1
	ha = Fn1951(m, cr)
	a = m.M
	b = m.StepsLeft
	ef = ha + 12
	hb = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = ef
	eh = hb
	goto dD
dF:
	m.StepsLeft = b - 1
	Fn5213(m, A, by, 0, ct)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		cu = cs
		cv = ct
		cw = bx
		cx = by
		cy = 2
		goto m
	}
	goto dG
dH:
	hf = *(*int32)(unsafe.Add(a, uint32(A)))
	ei = hf
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(A))) = T & -3145729
	goto A
ay:
	m.StepsLeft = b - 1
	hs = Fn2338(m, c, 17937184)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = c
		k = d
		l = g
		n = bB
		o = v
		p = x
		q = aa
		r = h
		s = e
		u = w
		t = 8
		goto a
	}
	f = hs
	goto az
aA:
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(f+28))))
	if hv&14336 != 6144 {
		dj = d
		dk = g
		e3 = f
		dl = v
		dm = x
		dn = aa
		do = h
		du = w
		goto cC
	}
	aG = base.B2i32(v == 2)
	goto aB
aC:
	ej = hw
	goto aD
aE:
	m.StepsLeft = b - 1
	ky = Fn5875(m, d)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = x
		q = aG
		r = h
		s = e
		u = w
		t = 9
		goto a
	}
	ao = ky
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(f))) = ao
	ek = base.I32_wrap_i64(ao)
	U = ek
	bC = ek & 1
	goto aH
aI:
	if bC != 0 {
		bD = bC
		goto h
	}
	hB = base.B2i32(U == 0)
	if U == 0 {
		bD = hB
		goto h
	}
	cz = U & 2
	if cz != 0 {
		bD = cz
		goto h
	}
	cA = cz
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2721(m, c, U)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = U
		q = cA
		r = h
		s = e
		u = ao
		t = 10
		goto a
	}
	goto aL
aM:
	el = *(*int32)(unsafe.Add(a, uint32(d)+16))
	em = 6291456
	bE = el
	bF = base.B2i32(el&em != em)
	goto aN
aO:
	if bF != 0 {
		ep = bE
		goto aS
	}
	en = bE & -8126465
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = en
	cB = en
	goto aP
aQ:
	eo = 1
	m.StepsLeft = b - 1
	Fn5908(m, d, eo)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == eo {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = cB
		q = bF
		r = h
		s = e
		u = ao
		t = 11
		goto a
	}
	goto aR
aT:
	kz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = kA
	dr = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = dr
	eq = base.I32_wrap_i64(dr)
	aH = eq
	bG = base.B2i32(eq == 0)
	y = dr
	goto aU
aV:
	if bG != 0 {
		cE = bG
		goto p
	}
	cC = aH & 3
	if cC != 0 {
		cE = cC
		goto p
	}
	cD = cC
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2721(m, c, aH)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = aH
		q = cD
		r = h
		s = e
		u = y
		t = 12
		goto a
	}
	goto aY
aZ:
	er = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aI = er
	bH = base.B2i32(er == 0)
	goto a0
a1:
	if bH != 0 {
		cH = bH
		goto q
	}
	cF = aI & 3
	if cF != 0 {
		cH = cF
		goto q
	}
	cG = cF
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn2721(m, c, aI)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = aI
		q = cG
		r = h
		s = e
		u = y
		t = 13
		goto a
	}
	goto a4
a5:
	es = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aJ = es
	bI = base.B2i32(es == 0)
	goto a6
a7:
	if bI != 0 {
		cK = bI
		goto r
	}
	cI = aJ & 3
	if cI != 0 {
		cK = cI
		goto r
	}
	cJ = cI
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2721(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = aJ
		q = cJ
		r = h
		s = e
		u = y
		t = 14
		goto a
	}
	goto ba
bb:
	et = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aK = et
	bJ = base.B2i32(et == 0)
	goto bc
bd:
	if bJ != 0 {
		cN = bJ
		goto s
	}
	cL = aK & 3
	if cL != 0 {
		cN = cL
		goto s
	}
	cM = cL
	goto be
bf:
	m.StepsLeft = b - 1
	Fn2721(m, c, aK)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = aK
		q = cM
		r = h
		s = e
		u = y
		t = 15
		goto a
	}
	goto bg
bh:
	cO = f + 28
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	eu = hZ&34815 | 16384
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(eu)
	cP = cO
	aL = eu
	goto bi
bj:
	m.StepsLeft = b - 1
	h1 = Fn5802(m, v, c)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = cP
		q = aL
		r = h
		s = e
		u = y
		t = 16
		goto a
	}
	bK = h1
	goto bk
bl:
	ev = h3
	goto bm
bn:
	m.StepsLeft = b - 1
	h5 = Fn5803(m, v)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		j = c
		k = d
		l = g
		n = f
		o = v
		p = bK
		q = aL
		r = h
		s = e
		u = y
		t = 17
		goto a
	}
	aM = h5
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	if aM != 2 {
		bP = v
		bQ = aM
		bR = aL
		b4 = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	h8 = *(*int32)(unsafe.Add(a, _consts[59]))
	h9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bL = h9
	bM = h8
	I = e + 12
	goto bq
br:
	ew = 2
	ib = m.G1
	if ib == ew {
		goto dM
	}
	bN = bL
	cQ = bM
	cR = 1
	cS = I
	cT = ew
dN:
	im = m.G1
	in = m.G1
	if in == 2 {
		goto dO
	}
	ex = 0
dP:
	if base.B2i32(im == 0)|base.B2i32(ex == 0) != 0 {
		goto dQ
	}
	ez = bN
dR:
	iw = m.G1
	if iw == 0 {
		goto dS
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	iG = m.G1
	if iG == 1 {
		j = c
		k = d
		l = g
		n = f
		o = bL
		p = bM
		q = I
		r = h
		s = e
		u = y
		t = 18
		goto a
	}
	V = eA
	goto bs
dM:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 20
	ig = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	ii = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	il = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	bN = ih
	cQ = ii
	cR = ij
	cS = ik
	cT = il
	goto dN
dT:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = ey
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = cT
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 20
	eA = 0
	goto B
dO:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	ex = it
	goto dP
dQ:
	ey = 0
	m.StepsLeft = b - 1
	iu = Fn6174(m, bN, cQ, cR, cS, cT, ey)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto dT
	}
	ez = iu
	goto dR
dS:
	eA = ez
	goto B
bt:
	eB = base.B2i32(V == 2)
	if V == 2 {
		aU = d
		ae = g
		aV = f
		aW = V
		aX = eB
		aY = I
		aZ = h
		ba = y
		goto l
	}
	ab = eB
	goto bu
bv:
	m.StepsLeft = b - 1
	iJ = Fn5802(m, V, c)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		j = c
		k = d
		l = g
		n = f
		o = V
		p = ab
		q = I
		r = h
		s = e
		u = y
		t = 19
		goto a
	}
	bO = iJ
	goto bw
bx:
	eC = base.B2i32(bO == 0)
	if bO == 0 {
		aU = d
		ae = g
		aV = f
		aW = eC
		aX = ab
		aY = I
		aZ = h
		ba = y
		goto l
	}
	if h != 0 {
		cV = g
		cW = eC
		J = ab
		K = I
		ds = y
		goto bA
	}
	cU = f + 28
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	eD = iM & 34815
	*(*uint16)(unsafe.Add(a, uint32(cU))) = uint16(eD)
	Q = c
	a2 = d
	a3 = cU
	a4 = f
	a5 = eD
	a6 = ab
	a7 = I
	a8 = h
	am = e
	b5 = y
	goto x
by:
	eE = base.B2i32(h == 0)
	if h == 0 {
		O = d
		eR = eE
		eS = bP
		B = bQ
		X = bR
		a9 = b4
		goto cf
	}
	eF = eE
	goto bz
bB:
	m.StepsLeft = b - 1
	kB = Fn5875(m, d)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		j = c
		k = d
		l = cV
		n = f
		o = cW
		p = J
		q = K
		r = h
		s = e
		u = ds
		t = 20
		goto a
	}
	ap = kB
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	eG = base.I32_wrap_i64(ap)
	W = eG
	bS = eG & 1
	goto bE
bF:
	if bS != 0 {
		bT = bS
		goto j
	}
	iS = base.B2i32(W == 0)
	if W == 0 {
		bT = iS
		goto j
	}
	cX = W & 2
	if cX != 0 {
		bT = cX
		goto j
	}
	cY = cX
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2721(m, c, W)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		j = c
		k = d
		l = W
		n = f
		o = cY
		p = J
		q = K
		r = h
		s = e
		u = ap
		t = 21
		goto a
	}
	goto bI
bJ:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	iX = iW & 63999
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(iX)
	eH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eI = 6291456
	bU = eH
	N = base.B2i32(eH&eI != eI)
	goto bK
bL:
	if N != 0 {
		eL = bU
		goto bP
	}
	eJ = bU & -8126465
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eJ
	cZ = eJ
	goto bM
bN:
	eK = 1
	m.StepsLeft = b - 1
	Fn5908(m, d, eK)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == eK {
		j = c
		k = d
		l = cZ
		n = f
		o = N
		p = J
		q = K
		r = h
		s = e
		u = ap
		t = 22
		goto a
	}
	goto bO
bQ:
	kC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = kD
	dt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = dt
	eM = base.I32_wrap_i64(dt)
	aP = eM
	bV = base.B2i32(eM == 0)
	aq = dt
	goto bR
bS:
	if bV != 0 {
		c2 = bV
		goto t
	}
	c0 = aP & 3
	if c0 != 0 {
		c2 = c0
		goto t
	}
	c1 = c0
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn2721(m, c, aP)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		j = c
		k = aP
		l = c1
		n = f
		o = N
		p = J
		q = K
		r = h
		s = e
		u = aq
		t = 23
		goto a
	}
	goto bV
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aQ = eN
	bW = base.B2i32(eN == 0)
	goto bX
bY:
	if bW != 0 {
		c5 = bW
		goto u
	}
	c3 = aQ & 3
	if c3 != 0 {
		c5 = c3
		goto u
	}
	c4 = c3
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2721(m, c, aQ)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		j = c
		k = aQ
		l = c4
		n = f
		o = N
		p = J
		q = K
		r = h
		s = e
		u = aq
		t = 24
		goto a
	}
	goto b1
b2:
	eO = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aR = eO
	bX = base.B2i32(eO == 0)
	goto b3
b4:
	if bX != 0 {
		c8 = bX
		goto v
	}
	c6 = aR & 3
	if c6 != 0 {
		c8 = c6
		goto v
	}
	c7 = c6
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2721(m, c, aR)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		j = c
		k = aR
		l = c7
		n = f
		o = N
		p = J
		q = K
		r = h
		s = e
		u = aq
		t = 25
		goto a
	}
	goto b7
b8:
	eP = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aS = eP
	bY = base.B2i32(eP == 0)
	goto b9
ca:
	if bY != 0 {
		db = bY
		goto w
	}
	c9 = aS & 3
	if c9 != 0 {
		db = c9
		goto w
	}
	da = c9
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn2721(m, c, aS)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		j = c
		k = aS
		l = da
		n = f
		o = N
		p = J
		q = K
		r = h
		s = e
		u = aq
		t = 26
		goto a
	}
	goto cd
ce:
	eQ = f + 28
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	jj = ji&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(eQ))) = uint16(jj)
	b2 = c
	b3 = e
	goto i
cg:
	eT = f + 28
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	dc = jl & 34815
	*(*uint16)(unsafe.Add(a, uint32(eT))) = uint16(dc)
	eU = base.B2i32(B == 2)
	if B == 2 {
		Q = c
		a2 = O
		a3 = eU
		a4 = f
		a5 = dc
		a6 = B
		a7 = X
		a8 = h
		am = e
		b5 = a9
		goto x
	}
	ac = eU
	ad = dc
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn5906(m, O, B, -1)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		j = c
		k = O
		l = ac
		n = f
		o = ad
		p = B
		q = X
		r = h
		s = e
		u = a9
		t = 27
		goto a
	}
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 2
	goto cl
cm:
	m.StepsLeft = b - 1
	kE = Fn5875(m, O)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		j = c
		k = O
		l = ac
		n = f
		o = ad
		p = B
		q = X
		r = h
		s = e
		u = a9
		t = 28
		goto a
	}
	ar = kE
	goto cn
co:
	*(*int64)(unsafe.Add(a, uint32(f))) = ar
	eV = base.I32_wrap_i64(ar)
	bZ = eV & 1
	P = eV
	goto cp
cq:
	if bZ != 0 {
		aT = bZ
		goto k
	}
	jt = base.B2i32(P == 0)
	if P == 0 {
		aT = jt
		goto k
	}
	dd = P & 2
	if dd != 0 {
		aT = dd
		goto k
	}
	de = dd
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn2721(m, c, P)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		j = c
		k = de
		l = ac
		n = P
		o = ad
		p = B
		q = X
		r = h
		s = e
		u = ar
		t = 29
		goto a
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	jx = Fn5806(m, c, B)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		j = c
		k = aT
		l = ac
		n = P
		o = ad
		p = B
		q = X
		r = h
		s = e
		u = ar
		t = 30
		goto a
	}
	eW = jx
	goto cv
cw:
	eX = 0
	jB = m.G1
	if jB == 2 {
		goto dU
	}
	df = ae
	eZ = eX
dV:
	jI = m.G1
	if jI == 2 {
		goto dW
	}
	e0 = eX
dX:
	jP = m.G1
	if jP == 0 {
		goto dY
	}
	dh = df
	di = eZ
dZ:
	jS = m.G1
	e1 = 0
	if base.B2i32(jS == e1)|base.B2i32(e0 == e1) != 0 {
		goto d0
	}
d1:
	jU = m.G1
	if jU == 0 {
		goto d2
	}
d3:
	j4 = m.G1
	if j4 == 1 {
		j = c
		k = aU
		l = ae
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = e
		u = ba
		t = 31
		goto a
	}
	goto cx
dU:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 8
	jF = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(jF)))
	jG = *(*int32)(unsafe.Add(a, uint32(eY)))
	jH = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	df = jG
	eZ = jH
	goto dV
d4:
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = 0
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 4
	j0 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = dh
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = di
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 8
	goto d3
dW:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	e0 = jO
	goto dX
dY:
	jQ = m.G0
	dg = jQ - 16
	m.G0 = dg
	*(*int32)(unsafe.Add(a, uint32(dg))) = df
	jR = *(*int32)(unsafe.Add(a, _consts[19]))
	dh = jR
	di = dg
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn2311(m, dh, 16941756, di)
	a = m.M
	b = m.StepsLeft
	jT = m.G1
	if jT == 1 {
		goto d4
	}
	goto d1
d2:
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	Fn2415(m, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		j = c
		k = af
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		r = al
		s = e
		u = as
		t = 32
		goto a
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	ka = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == 0 {
		goto C
	}
	if c&3 != 0 {
		goto C
	}
	a0 = c + 4
g:
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if e5 != 0 {
		goto d5
	}
d6:
	dp = 0
d7:
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	dq = dp
	b0 = ka
	goto cE
C:
	switch c {
	case 0:
		a0 = 18598476
		goto g
	default:
	case 2:
		goto d8
	case 6:
		goto d9
	}
	if c&1 != 0 {
		goto ea
	}
	e4 = 18599684
eb:
	a0 = e4
	goto g
d9:
	a0 = 18598472
	goto g
d8:
	a0 = 18598468
	goto g
ea:
	e4 = 18598396
	goto eb
d5:
	a1 = e5
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if base.B2i32(a1&3 == 0)&base.B2i32(e6&8223 == 8194) != 0 {
		goto ed
	}
	if e6&31 != 28 {
		dp = a1
		goto d7
	}
ed:
	e7 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	if e7 != 0 {
		a1 = e7
		goto ec
	}
	goto d6
cF:
	m.StepsLeft = b - 1
	Fn2311(m, b0, 16941581, e)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		j = dq
		k = dj
		l = dk
		n = b0
		o = dl
		p = dm
		q = dn
		r = do
		s = e
		u = du
		t = 33
		goto a
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	kF = Fn5876(m, a2)
	a = m.M
	b = m.StepsLeft
	kf = m.G1
	if kf == 1 {
		j = Q
		k = a2
		l = a3
		n = a4
		o = a5
		p = a6
		q = a7
		r = a8
		s = am
		u = b5
		t = 34
		goto a
	}
	bb = kF
	goto cJ
cK:
	*(*int64)(unsafe.Add(a, uint32(a4))) = bb
	e8 = base.I32_wrap_i64(bb)
	b1 = e8 & 1
	an = e8
	goto cL
cM:
	if b1 != 0 {
		goto e
	}
	if an == 0 {
		goto e
	}
	if an&2 != 0 {
		goto e
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	Fn2721(m, Q, an)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		j = Q
		k = b1
		l = a3
		n = an
		o = a5
		p = a6
		q = a7
		r = a8
		s = am
		u = bb
		t = 35
		goto a
	}
	goto e
cP:
	m.StepsLeft = b - 1
	kl = Fn5820(m, Q)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		j = Q
		k = b1
		l = a3
		n = an
		o = a5
		p = a6
		q = a7
		r = a8
		s = am
		u = bb
		t = 36
		goto a
	}
	goto cQ
cR:
	m.G0 = b3 + 16
	m.StepsLeft = b
	return b2
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, gT, gU, gV, gW, gX, c, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, hs, ht, e, aA, cj, aB, ck, O, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, hu, hv, hw, hx, hy, hz, hA, p, hB int32
	var hC, P, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, g, j int32
	var l, s, D, Q, K, T, am, an, ao, ap, aC, aD, aE, bh, bi, bj int32
	var bk, cl, cm, cn, co, aF, aG, aH, aI, aJ, E, q, hD, hE, U, hF int32
	var hG, el, aK, bl, bm, aL, cp, hH, em, en, eo, hI, cq, hJ, ep, cr int32
	var cs, bn, ct, cu, L, hK, eq, er, cv, es, hL, et, eu, hM, cw, ev int32
	var hN, aM, ew, ex, cx, cy, V, hO, bo, hP, aN, aq, ar, hQ, hR, ey int32
	var cz, cA, hS, ez, cB, cC, cD, cE, cF, cG, eA, hT, hU, hV, bp, eB int32
	var eC, cH, cI, cJ, cK, cL, hW, bq, aO, cM, t, F, G, H, hX, br int32
	var eD, hY, bs, aP, hZ, eE, h0, h1, aQ, h2, eF, eG, cN, as, bt, h3 int32
	var bu, h4, bv, h5, bw, at, h6, h7, eH, h8, aR, h9, eI, eJ, cO, bx int32
	var by, ia, eK, eL, eM, cP, bz, aS, ib, aT, ic, id, ie, cQ, ig, eN int32
	var eO, cR, eP, cS, ih, bA, ii, ij, ik, aU, il, eQ, eR, aV, r, W int32
	var X, Y, Z, aa, im, in, io, ip, iq, aW, eS, eT, eU, eV, ir, is int32
	var eW, eX, eY, eZ, e0, N, h, I, J, u, k, i, it, iu, bB, iv int32
	var e1, cT, cU, iw, ix, iy, e2, cV, cW, iz, iA, iB, bC, iC, cX, bD int32
	var bE, bF, iD, iE, iF, bG, iG, e3, iH, iI, iJ, iK, iL, e4, iM, iN int32
	var bH, e5, iO, cY, iP, iQ, iR, iS, iT, iU, iV, iW, e6, iX, iY, cZ int32
	var iZ, e7, e8, e9, i0, i1, fa, i2, i3, i4, i5, i6, i7, fb, i8, i9 int32
	var ja, fc, jb, fd, jc, c0, c1, aX, aY, fe, ff, fg, fh, c2, c3, fi int32
	var bI, fj, fk, fl, fm, fn, fo, c4, c5, c6, jd, fp, fq, bJ, aZ, a0 int32
	var bK, je, jf, jg, bL, jh, fr, fs, ft, c7, c8, c9, ji, fu, fv, fw int32
	var bM, bN, a1, jj, jk, a2, jl, fx, da, db, jm, jn, jo, fy, dc, dd int32
	var jp, jq, jr, bO, js, de, bP, bQ, bR, jt, ju, jv, bS, jw, fz, jx int32
	var jy, jz, jA, jB, fA, jC, jD, bT, fB, jE, df, jF, jG, jH, jI, jJ int32
	var jK, jL, jM, fC, jN, jO, dg, jP, fD, fE, fF, jQ, jR, fG, jS, jT int32
	var jU, jV, jW, jX, fH, jY, jZ, j0, fI, j1, fJ, j2, dh, di, a3, a4 int32
	var fK, fL, fM, fN, dj, dk, fO, bU, fP, fQ, fR, fS, fT, fU, dl, dm int32
	var dn, j3, fV, fW, bV, au, av, a5, j4, j5, j6, bW, j7, fX, fY, fZ int32
	var f0, f1, j8, j9, ka, f2, do, dp, a6, a7, f3, f4, f5, f6, dq, dr int32
	var f7, f8, a8, a9, bX, ba, kb, bb, bc, kc, kd, ke, ab, kf, kg, kh int32
	var f9, ki, ga, gb, ac, ds, n, R, kj, bY, kk, gc, gd, ge, aw, ad int32
	var gf, gg, kl, gh, gi, gj, bZ, dt, km, du, kn, ko, kp, kq, kr, ax int32
	var ks, kt, ku, kv, kw, kx, ae, b0, dv, b1, gk, gl, ky, kz, kA, kB int32
	var kC, kD, kE, gm, kF, kG, gn, b2, o, kH, gp, gq, kI, gr, dw, dx int32
	var dy, kJ, gs, kK, kL, dz, kM, kN, kO, dA, kP, kQ, kR, kS, kT, kU int32
	var kV, ay, kW, kX, kY, gt, kZ, gu, k0, b3, k1, b4, k2, b5, k3, b6 int32
	var k4, dB, az, gv, gw, gx, gy, dC, gz, gA, gB, dD, gC, gD, k5, bd int32
	var gE, b7, af, k6, k7, k8, b8, k9, la, b9, gF, ca, gG, cb, cc, cd int32
	var ce, lb, gH, gI, be, gJ, dE, gK, gL, dF, gM, ag, ah, ai, aj, ak int32
	var al, lc, cf, cg, ch, S, bf, ci, ld, gN, gO, bg, gP, dG, gQ, gR int32
	var dH, gS, v, w, x, y, z, A, B, C, le, lf, lg, lh, li, lj int32
	var d, lk, ll, lm int32
	var dI, ln, lo int64
	f = 0
	gT = m.G1
	if gT == 2 {
		goto y
	}
	e = l0
	aA = l1
	cj = l2
	aB = l3
	ck = l4
	O = l5
	dJ = f
	dK = f
	dL = f
	dM = f
	dN = f
	dO = f
	dP = f
	dQ = f
	dR = f
	dS = f
	dT = f
	dU = f
	dV = f
	dW = f
	dX = f
	dY = f
	dZ = f
	d0 = f
	d1 = f
	d2 = f
	d3 = f
	d4 = f
	d5 = f
	d6 = f
	d7 = f
	d8 = f
z:
	hu = m.G1
	if hu == 2 {
		goto A
	}
	p = f
B:
	hB = m.G1
	if hB == 0 {
		goto C
	}
	ei = cj
	ej = ck
	ek = dJ
	g = dK
	j = dL
	l = dM
	s = dO
	D = dP
	Q = dR
	K = dS
	T = dT
	am = dU
	an = dV
	ao = dW
	ap = dX
	aC = dY
	aD = dZ
	aE = d0
	bh = d1
	bi = d2
	bj = d3
	bk = d4
	cl = d5
	cm = d6
	cn = d7
	co = d8
D:
	aF = aA
	aG = ei
	aH = aB
	aI = ej
	aJ = ek
	E = dN
	q = dQ
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = m.G1
	if hD == 0 {
		goto E
	}
	U = aH
F:
	hF = m.G1
	if hF == 0 {
		goto G
	}
	bq = aF
	aO = aG
	cM = U
	t = aI
	F = aJ
	G = E
	H = q
H:
	hX = m.G1
	if hX == 0 {
		goto I
	}
	bs = bq
	aP = cM
J:
	hZ = m.G1
	eE = 0
	if base.B2i32(hZ == eE)|base.B2i32(p == eE) != 0 {
		goto K
	}
	aQ = aO
L:
	h2 = m.G1
	if h2 == 0 {
		goto M
	}
	eG = bs
N:
	cN = eG
	as = aQ
	bt = aP
k:
	h3 = m.G1
	if h3 != 0 {
		goto O
	}
	bu = t | base.B2i32(T == 0)
P:
	h4 = m.G1
	if h4 == 0 {
		goto Q
	}
	bw = bu
	at = bt
R:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(p == 1) != 0 {
		goto S
	}
	aR = as
T:
	h9 = m.G1
	if h9 == 0 {
		goto U
	}
	cO = bw
	bx = aR
	by = at
V:
	ia = m.G1
	if ia == 0 {
		goto W
	}
	eM = cO
X:
	cP = eM
	bz = bx
	aS = by
l:
	ib = m.G1
	if ib != 0 {
		goto Y
	}
	aT = g + 48
Z:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(p == 2) != 0 {
		goto aa
	}
	cQ = bz
ab:
	ig = m.G1
	if ig == 0 {
		aV = aT
		r = cQ
		W = aS
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eN = aT
	eO = cQ
	cR = aS
ac:
	eP = eN
	cS = eO
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = m.G1
	if ih != 0 {
		goto ae
	}
	bA = g + 48
af:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(p == 3) != 0 {
		goto ag
	}
	aU = cS
ah:
	il = m.G1
	if il == 0 {
		goto ai
	}
	eR = bA
aj:
	aV = eR
	r = aU
	W = cR
	X = t
	Y = F
	Z = G
	aa = H
e:
	im = m.G1
	if im == 0 {
		goto ak
	}
	eY = aV
	eZ = W
	e0 = X
al:
	N = eY
	h = r
	I = eZ
	J = e0
	u = Y
	k = Z
	i = aa
b:
	it = m.G1
	if it == 0 {
		goto am
	}
	bB = N
an:
	iv = m.G1
	if iv == 0 {
		goto ao
	}
	cT = bB
	cU = I
ap:
	iw = m.G1
	if iw == 0 {
		goto aq
	}
	cX = cT
	bD = cU
	bE = J
	bF = u
ar:
	iD = m.G1
	if iD == 0 {
		goto as
	}
	bG = cX
at:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(p == 4) != 0 {
		goto au
	}
	fd = bG
av:
	jc = m.G1
	if jc != 0 {
		goto aw
	}
	c0 = bD
	c1 = 16906637
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if aY != 0 {
		goto ay
	}
	fe = 0
az:
	if fe == 0 {
		goto aA
	}
	fh = 1
	if uint32((aX-65)&255) < 26 {
		goto aB
	}
	c2 = aX
aC:
	if uint32((aY-65)&255) < 26 {
		goto aD
	}
	c3 = aY
aE:
	if c2 == c3&255 {
		c0 = c0 + fh
		c1 = c1 + fh
		goto ax
	}
	if base.I32_extend8_s(c3) < base.I32_extend8_s(c2) {
		goto aF
	}
	fi = -1
aG:
	bI = fi
aH:
	if bI != 0 {
		goto aI
	}
	fj = 16777226
aJ:
	if bI != 0 {
		goto aK
	}
	fk = 16906637
aL:
	if bI != 0 {
		goto aM
	}
	fl = 3
aN:
	fm = fk
	fn = fj
	fo = fl
aO:
	c4 = fm
	c5 = fn
	c6 = fo
aP:
	jd = m.G1
	if jd == 0 {
		goto aQ
	}
	fq = bF
aR:
	bJ = c4
	aZ = c5
	a0 = c6
	bK = fq
aS:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(p == 5) != 0 {
		goto aT
	}
	bL = bJ
aU:
	jh = m.G1
	if jh == 0 {
		goto aV
	}
	fs = bL
aW:
	ft = fs
	c7 = aZ
	c8 = a0
	c9 = bK
aX:
	ji = m.G1
	if ji == 0 {
		goto aY
	}
	fv = ft
aZ:
	fw = fv
	bM = c7
	bN = c8
	a1 = c9
a0:
	jj = m.G1
	if jj == 0 {
		goto a1
	}
	a2 = fw
a2:
	jl = m.G1
	if jl == 0 {
		goto a3
	}
	da = a2
	db = bM
a4:
	jm = m.G1
	if jm == 0 {
		goto a5
	}
	de = da
	bP = db
	bQ = bN
	bR = a1
a6:
	jt = m.G1
	if jt == 0 {
		goto a7
	}
	bS = de
a8:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(p == 6) != 0 {
		goto a9
	}
	fJ = bS
ba:
	j2 = m.G1
	if j2 != 0 {
		goto bb
	}
	dh = bP
	di = 16906637
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if a4 != 0 {
		goto bd
	}
	fK = 0
be:
	if fK == 0 {
		goto bf
	}
	fN = 1
	if uint32((a3-65)&255) < 26 {
		goto bg
	}
	dj = a3
bh:
	if uint32((a4-65)&255) < 26 {
		goto bi
	}
	dk = a4
bj:
	if dj == dk&255 {
		dh = dh + fN
		di = di + fN
		goto bc
	}
	if base.I32_extend8_s(dk) < base.I32_extend8_s(dj) {
		goto bk
	}
	fO = -1
bl:
	bU = fO
bm:
	if bU != 0 {
		goto bn
	}
	fP = 16777226
bo:
	if bU != 0 {
		goto bp
	}
	fQ = 16906637
bq:
	if bU != 0 {
		goto br
	}
	fR = 3
bs:
	fS = fQ
	fT = fP
	fU = fR
bt:
	dl = fS
	dm = fT
	dn = fU
bu:
	j3 = m.G1
	if j3 == 0 {
		goto bv
	}
	fW = bR
bw:
	bV = dl
	au = dm
	av = dn
	a5 = fW
bx:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(p == 7) != 0 {
		goto by
	}
	bW = bV
bz:
	j7 = m.G1
	if j7 == 0 {
		goto bA
	}
	fY = bW
	fZ = au
	f0 = av
	f1 = a5
bB:
	j8 = m.G1
	if j8 == 0 {
		goto bC
	}
	a8 = fY
	a9 = fZ
	bX = f0
	ba = f1
bD:
	kb = m.G1
	if kb == 0 {
		goto bE
	}
	bb = bX
	bc = k
bF:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(p == 8) != 0 {
		goto bG
	}
	ab = ba
bH:
	kf = m.G1
	if kf == 0 {
		goto bI
	}
	ga = a8
	gb = bc
bJ:
	ac = ga
	ds = bb
	n = ab
	R = gb
bK:
	kj = m.G1
	if kj != 0 {
		goto bL
	}
	bY = ac & 3
bM:
	kk = m.G1
	if kk == 0 {
		goto bN
	}
	gd = bY
	ge = ds
bO:
	aw = ac
	ad = gd
	gf = ge
	gg = i
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = m.G1
	if kl == 0 {
		goto bQ
	}
	bZ = gf
	dt = gg
bR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(p == 9) != 0 {
		goto bS
	}
	gu = bZ
bT:
	k0 = m.G1
	if k0 == 0 {
		goto bU
	}
	b7 = gu
	af = dt
bV:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(p == 10) != 0 {
		goto bW
	}
	b8 = b7
bX:
	k9 = m.G1
	if k9 == 0 {
		goto bY
	}
	cb = aw
	cc = ad
	cd = b8
	ce = af
m:
	lb = m.G1
	if lb == 0 {
		goto bZ
	}
b0:
	ag = cb
	ah = cc
	ai = cd
	aj = n
	ak = R
	al = ce
c:
	lc = m.G1
	if lc == 0 {
		goto b1
	}
	cf = ag
	cg = ah
	ch = ai
	S = aj
	bf = ak
	ci = al
n:
	ld = m.G1
	if ld == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 128
	gX = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+52))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+64))
	he = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+84))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+96))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+120))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = gY
	aA = ht
	cj = gZ
	aB = g0
	ck = g1
	O = g2
	dJ = g3
	dK = g4
	dL = g5
	dM = g6
	dN = g7
	dO = g8
	dP = g9
	dQ = ha
	dR = hb
	dS = hc
	dT = hd
	dU = he
	dV = hf
	dW = hg
	dX = hh
	dY = hi
	dZ = hj
	d0 = hk
	d1 = hl
	d2 = hm
	d3 = hn
	d4 = ho
	d5 = hp
	d6 = hq
	d7 = hr
	d8 = hs
	goto z
a:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = C
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bj
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = cl
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = cn
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = co
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 128
	m.StepsLeft = b
	return 0
A:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	p = hA
	goto B
C:
	hC = m.G0
	P = hC - 1072
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 1
	d9 = 262144
	ea = P + 15
	if aB != 0 {
		goto b3
	}
	eb = ea
b4:
	ec = P + 15
	if aA != 0 {
		goto b5
	}
	ed = ec
b6:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = P + 15
	if aB != 0 {
		goto b7
	}
	ee = P + 8
b8:
	ef = P + 8
	if aA != 0 {
		goto b9
	}
	eg = ef
ca:
	if O&131072 != 0 {
		goto cb
	}
	eh = 4
cc:
	ei = ef
	ej = ec
	ek = ea
	g = P
	j = ee
	l = eb
	s = e + 68
	D = eg
	Q = e + 32
	K = ed
	T = O & d9
	am = e + 56
	an = e + 44
	ao = e + 16
	ap = e + 20
	aC = e + 28
	aD = e + 36
	aE = e + 84
	bh = e + 76
	bi = e + 88
	bj = e - -64
	bk = e + 48
	cl = eh
	cm = O | d9
	cn = O&-393217 | 131072
	co = e + 72
	goto D
b3:
	eb = ck
	goto b4
b5:
	ed = cj
	goto b6
b7:
	ee = aB
	goto b8
b9:
	eg = aA
	goto ca
cb:
	eh = 3
	goto cc
E:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dI
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(s))) = dI
	hE = *(*int32)(unsafe.Add(a, uint32(am)))
	U = hE
	goto F
G:
	if U == 0 {
		goto cd
	}
	ex = 1
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	cy = cx + U*24
	V = *(*int32)(unsafe.Add(a, uint32(cy-16)))
	hO = base.B2i32(V == 0)
	if V == 0 {
		cH = cy
		cI = U
		cJ = ex
		cK = hO
		cL = q
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(cy-12)))
	hP = base.B2i32(bo == V)
	if bo == V {
		cH = bo
		cI = U
		cJ = ex
		cK = hP
		cL = q
		goto h
	}
	aN = bo - V
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = l - aq
	if aN <= ar {
		goto ce
	}
	if l != aq {
		goto cf
	}
	ey = U
	cz = cx
cg:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	cA = cz + ey*24 - 16
	hS = *(*int32)(unsafe.Add(a, uint32(cA)))
	ez = ar + hS
	*(*int32)(unsafe.Add(a, uint32(cA))) = ez
	cB = ez
	cC = cA
	cD = aN
	cE = cz
	cF = ar
	cG = aq
o:
	eA = 2
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	N = cB
	h = eA
	I = cC
	J = cD
	u = cE
	k = cF
	i = cG
	goto b
h:
	hW = *(*int32)(unsafe.Add(a, uint32(aC)))
	bq = base.B2i32(hW == 0)
	aO = cH
	cM = cI
	t = cJ
	F = cx
	G = cK
	H = cL
	goto H
ce:
	if aN != 0 {
		goto ch
	}
ci:
	hT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + hT
	hU = *(*int32)(unsafe.Add(a, uint32(an)))
	hV = *(*int32)(unsafe.Add(a, uint32(am)))
	bp = hU + hV*24
	eB = *(*int32)(unsafe.Add(a, uint32(bp-20)))
	*(*int32)(unsafe.Add(a, uint32(bp-12))) = eB
	eC = bp - 16
	*(*int32)(unsafe.Add(a, uint32(eC))) = eB
	cH = eC
	cI = bp
	cJ = 0
	cK = ar
	cL = aq
	goto h
cd:
	hG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if hG == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(aD)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if el == aK {
		goto p
	}
	bl = el - aK
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = l - bm
	cp = base.B2i32(bl <= aL)
	if cp == 0 {
		goto cj
	}
	en = 0
	eo = base.B2i32(bl == en)
	if eo == en {
		goto ck
	}
cl:
	hI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = hI + bl
	cq = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	hJ = base.B2i32(T == 0)
	if T != 0 {
		ep = 5
		*(*int32)(unsafe.Add(a, uint32(s))) = ep
		N = hJ
		h = ep
		I = cq
		J = eo
		u = cp
		k = E
		i = q
		goto b
	}
p:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = l - cr
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	ct = K - bn
	cu = base.B2i32(cs < ct)
	if cs < ct {
		goto cm
	}
	L = ct
cn:
	if T == 0 {
		goto q
	}
	hK = base.B2i32(L == 0)
	if L == 0 {
		goto q
	}
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + eq
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + eq
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(er)
	es = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	N = cv
	h = es
	I = er
	J = hK
	u = cu
	k = E
	i = q
	goto b
cj:
	if bm == l {
		goto r
	}
	if aL == 0 {
		goto r
	}
	base.MemoryCopy(m, bm, aK, aL)
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	hH = *(*int32)(unsafe.Add(a, uint32(Q)))
	em = aL + hH
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	cB = em
	cC = aK
	cD = aL
	cE = cp
	cF = E
	cG = q
	goto o
ck:
	base.MemoryCopy(m, bm, aK, bl)
	goto cl
cm:
	L = cs
	goto cn
q:
	hL = base.B2i32(L == 0)
	if L == 0 {
		goto co
	}
	et = 0
	eu = base.B2i32(L == et)
	if eu == et {
		goto cp
	}
cq:
	hM = *(*int32)(unsafe.Add(a, uint32(j)))
	cw = eu
	ev = hM
cr:
	*(*int32)(unsafe.Add(a, uint32(j))) = ev + L
	hN = *(*int32)(unsafe.Add(a, uint32(D)))
	aM = L + hN
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	ew = base.B2i32(aM != K)
	if aM != K {
		cB = ew
		cC = aM
		cD = cw
		cE = cu
		cF = E
		cG = q
		goto o
	}
	aV = ew
	r = cl
	W = aM
	X = cw
	Y = cu
	Z = E
	aa = q
	goto e
co:
	cw = hL
	ev = cr
	goto cr
cp:
	base.MemoryCopy(m, cr, bn, L)
	goto cq
cf:
	if ar != 0 {
		goto cs
	}
ct:
	hQ = *(*int32)(unsafe.Add(a, uint32(an)))
	hR = *(*int32)(unsafe.Add(a, uint32(am)))
	ey = hR
	cz = hQ
	goto cg
cs:
	base.MemoryCopy(m, aq, V, ar)
	goto ct
ch:
	base.MemoryCopy(m, aq, V, aN)
	goto ci
I:
	if bq != 0 {
		cN = bq
		as = aO
		bt = cM
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	hY = base.B2i32(br == eD)
	if br == eD {
		cN = hY
		as = aO
		bt = br
		goto k
	}
	bs = g + 48
	aP = br
	goto J
K:
	m.StepsLeft = b - 1
	h0 = Fn5927(m, e, Q, aP, j, l, cn, bs)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		v = bs
		w = aO
		x = aP
		y = t
		z = F
		A = G
		B = H
		C = 0
		goto a
	}
	aQ = h0
	goto L
M:
	eF = base.B2i32(aQ != 3)
	if aQ != 3 {
		aV = eF
		r = aQ
		W = aP
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eG = eF
	goto N
O:
	bu = cN
	goto P
Q:
	if bu != 0 {
		cO = bu
		bx = as
		by = bt
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	h5 = base.B2i32(K == bv)
	if K == bv {
		cP = h5
		bz = as
		aS = bv
		goto l
	}
	bw = g + 48
	at = bv
	goto R
S:
	m.StepsLeft = b - 1
	h7 = Fn5927(m, e, D, at, j, l, O, bw)
	a = m.M
	b = m.StepsLeft
	eH = 1
	h8 = m.G1
	if h8 == eH {
		v = bw
		w = as
		x = at
		y = t
		z = F
		A = G
		B = H
		C = eH
		goto a
	}
	aR = h7
	goto T
U:
	eI = base.B2i32(aR != 3)
	if aR != 3 {
		aV = eI
		r = aR
		W = at
		X = t
		Y = F
		Z = G
		aa = H
		goto e
	}
	eJ = 5
	*(*int32)(unsafe.Add(a, uint32(s))) = eJ
	N = eI
	h = eJ
	I = at
	J = t
	u = F
	k = G
	i = H
	goto b
W:
	if T != 0 {
		cP = cO
		bz = bx
		aS = by
		goto l
	}
	eK = *(*int32)(unsafe.Add(a, uint32(am)))
	eL = base.B2i32(eK != 1)
	if eK != 1 {
		eN = eL
		eO = bx
		cR = by
		goto ac
	}
	eM = eL
	goto X
Y:
	aT = cP
	goto Z
aa:
	m.StepsLeft = b - 1
	id = Fn5927(m, e, D, K, j, l, O, aT)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		v = aT
		w = bz
		x = aS
		y = t
		z = F
		A = G
		B = H
		C = 2
		goto a
	}
	cQ = id
	goto ab
ae:
	bA = eP
	goto af
ag:
	m.StepsLeft = b - 1
	ij = Fn5927(m, e, D, K, j, l, cm, bA)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		v = bA
		w = cS
		x = cR
		y = t
		z = F
		A = G
		B = H
		C = 3
		goto a
	}
	aU = ij
	goto ah
ai:
	eQ = base.B2i32(aU == 5)
	if aU == 5 {
		eP = eQ
		cS = aU
		goto ad
	}
	eR = eQ
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	in = base.B2i32(6 < uint32(r))
	if 6 < uint32(r) {
		N = in
		h = r
		I = W
		J = X
		u = Y
		k = Z
		i = aa
		goto b
	}
	io = base.B2i32(int32(1)<<(uint(r)%32)&67 == 0)
	if int32(1)<<(uint(r)%32)&67 == 0 {
		N = io
		h = r
		I = W
		J = X
		u = Y
		k = Z
		i = aa
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(an)))
	iq = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(ip+iq*24)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	eS = *(*int32)(unsafe.Add(a, uint32(aW)))
	ln = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = ln
	eT = 36
	eU = aW + eT
	eV = *(*int32)(unsafe.Add(a, uint32(eS+eT)))
	ir = base.B2i32(eV < 9)
	if eV < 9 {
		goto cu
	}
	is = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = is
cv:
	*(*int32)(unsafe.Add(a, uint32(aE))) = eW
	eX = aW + 28
	lo = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = lo
	eY = eX
	eZ = aW
	e0 = ir
	goto al
cu:
	eW = eU
	goto cv
am:
	switch h {
	case 0, 6:
	case 1:
		fw = N
		bM = I
		bN = J
		a1 = u
		goto a0
	default:
		ag = N
		ah = I
		ai = J
		aj = u
		ak = k
		al = i
		goto c
	}
	iu = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = base.B2i32(iu&15 != 2)
	goto an
ao:
	if bB != 0 {
		ft = bB
		c7 = I
		c8 = J
		c9 = u
		goto aX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	cT = base.B2i32(e1 == 0)
	cU = e1
	goto ap
aq:
	if cT == 0 {
		goto cw
	}
	e2 = 16957783
	cV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cV == 0 {
		bC = e2
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	iz = *(*int32)(unsafe.Add(a, uint32(cW+44)))
	if iz == 2 {
		goto cx
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cW+4)))
	bC = iB
s:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	cX = e2
	bD = bC
	bE = cV
	bF = iC
	goto ar
cw:
	ix = *(*int32)(unsafe.Add(a, uint32(e+24)))
	iy = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = ix
	aZ = cU
	a0 = iy
	bK = u
	goto aS
cx:
	iA = *(*int32)(unsafe.Add(a, uint32(cW)))
	bC = iA
	goto s
as:
	if bF != 0 {
		iE = *(*int32)(unsafe.Add(a, uint32(bE)))
		iF = *(*int32)(unsafe.Add(a, uint32(iE+4)))
		bG = iF
		goto at
	}
	c4 = cX
	c5 = 16902676
	c6 = 1
	goto aP
au:
	e3 = 0
	iH = m.G1
	if iH == 2 {
		goto cy
	}
	bH = bG
	e5 = e3
cz:
	iO = m.G1
	if iO != 0 {
		goto cA
	}
	cY = 0
cB:
	iP = m.G1
	iQ = m.G1
	if iQ == 2 {
		goto cC
	}
	e6 = e3
cD:
	if base.B2i32(iP == 0)|base.B2i32(e6 == 0) != 0 {
		goto cE
	}
	cZ = bH
cF:
	iZ = m.G1
	if iZ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jb = m.G1
	if jb == 1 {
		v = bG
		w = h
		x = bD
		y = bE
		z = bF
		A = k
		B = i
		C = 4
		goto a
	}
	fd = fc
	goto av
cH:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bH
	*(*int32)(unsafe.Add(a, uint32(fb)+4)) = cY
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 8
	fc = 0
	goto t
cy:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 8
	iL = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(e4)))
	iN = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	bH = iM
	e5 = iN
	goto cz
cA:
	cY = e5
	goto cB
cC:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	e6 = iW
	goto cD
cE:
	m.StepsLeft = b - 1
	iX = Fn1945(m, bH)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		goto cH
	}
	cZ = iX
	goto cF
cG:
	e7 = 0
	if e7 < cZ {
		goto cI
	}
	e8 = e7
cJ:
	e9 = e8 & 16777215
	i0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if e9 < i0 {
		goto cK
	}
	fa = cY
cL:
	fc = fa
	goto t
cI:
	e8 = cZ
	goto cJ
cK:
	i1 = *(*int32)(unsafe.Add(a, uint32(e9*12)+uint32(_consts[46])))
	fa = i1
	goto cL
aw:
	fm = fd
	fn = bD
	fo = bE
	goto aO
ay:
	fe = aX
	goto az
aA:
	if aY&255 != 0 {
		goto cM
	}
	ff = 0
cN:
	if aX != 0 {
		goto cO
	}
	fg = ff
cP:
	bI = fg
	goto aH
cM:
	ff = -1
	goto cN
cO:
	fg = 1
	goto cP
aB:
	c2 = aX | 32
	goto aC
aD:
	c3 = aY | 32
	goto aE
aF:
	fi = 1
	goto aG
aI:
	fj = 16902676
	goto aJ
aK:
	fk = 16890710
	goto aL
aM:
	fl = 1
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	fp = e + 24
	*(*int32)(unsafe.Add(a, uint32(fp))) = c4
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	fq = fp
	goto aR
aT:
	m.StepsLeft = b - 1
	jf = Fn5928(m, e, aZ, a0, bJ)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		v = bJ
		w = h
		x = aZ
		y = a0
		z = bK
		A = k
		B = i
		C = 5
		goto a
	}
	bL = jf
	goto aU
aV:
	fr = base.B2i32(bL != -1)
	if bL != -1 {
		aF = fr
		aG = h
		aH = aZ
		aI = a0
		aJ = bK
		E = k
		q = i
		goto d
	}
	fs = fr
	goto aW
aY:
	fu = base.B2i32(h != 1)
	if h != 1 {
		ag = fu
		ah = c7
		ai = c8
		aj = c9
		ak = k
		al = i
		goto c
	}
	fv = fu
	goto aZ
a1:
	jk = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = jk&240 - 32
	goto a2
a3:
	switch a2 {
	case 0:
	default:
		ag = a2
		ah = bM
		ai = bN
		aj = a1
		ak = k
		al = i
		goto c
	case 16:
		fY = a2
		fZ = bM
		f0 = bN
		f1 = a1
		goto bB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ao)))
	da = base.B2i32(fx == 0)
	db = fx
	goto a4
a5:
	if da == 0 {
		goto cQ
	}
	fy = 16957783
	dc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dc == 0 {
		bO = fy
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	jp = *(*int32)(unsafe.Add(a, uint32(dd+44)))
	if jp == 2 {
		goto cR
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dd+4)))
	bO = jr
u:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	de = fy
	bP = bO
	bQ = dc
	bR = js
	goto a6
cQ:
	jn = *(*int32)(unsafe.Add(a, uint32(e+24)))
	jo = *(*int32)(unsafe.Add(a, uint32(ap)))
	bV = jn
	au = db
	av = jo
	a5 = a1
	goto bx
cR:
	jq = *(*int32)(unsafe.Add(a, uint32(dd)))
	bO = jq
	goto u
a7:
	if bR != 0 {
		ju = *(*int32)(unsafe.Add(a, uint32(bQ)))
		jv = *(*int32)(unsafe.Add(a, uint32(ju+4)))
		bS = jv
		goto a8
	}
	dl = de
	dm = 16902676
	dn = 1
	goto bu
a9:
	fz = 0
	jx = m.G1
	if jx == 2 {
		goto cS
	}
	bT = bS
	fB = fz
cT:
	jE = m.G1
	if jE != 0 {
		goto cU
	}
	df = 0
cV:
	jF = m.G1
	jG = m.G1
	if jG == 2 {
		goto cW
	}
	fC = fz
cX:
	if base.B2i32(jF == 0)|base.B2i32(fC == 0) != 0 {
		goto cY
	}
	dg = bT
cZ:
	jP = m.G1
	if jP == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j1 = m.G1
	if j1 == 1 {
		v = bS
		w = h
		x = bP
		y = bQ
		z = bR
		A = k
		B = i
		C = 6
		goto a
	}
	fJ = fI
	goto ba
c1:
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = 0
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW + 4
	jX = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bT
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = df
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 8
	fI = 0
	goto v
cS:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 8
	jB = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(jB)))
	jC = *(*int32)(unsafe.Add(a, uint32(fA)))
	jD = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	bT = jC
	fB = jD
	goto cT
cU:
	df = fB
	goto cV
cW:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	fC = jM
	goto cX
cY:
	m.StepsLeft = b - 1
	jN = Fn1945(m, bT)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		goto c1
	}
	dg = jN
	goto cZ
c0:
	fD = 0
	if fD < dg {
		goto c2
	}
	fE = fD
c3:
	fF = fE & 16777215
	jQ = *(*int32)(unsafe.Add(a, _consts[45]))
	if fF < jQ {
		goto c4
	}
	fG = df
c5:
	fI = fG
	goto v
c2:
	fE = dg
	goto c3
c4:
	jR = *(*int32)(unsafe.Add(a, uint32(fF*12)+uint32(_consts[46])))
	fG = jR
	goto c5
bb:
	fS = fJ
	fT = bP
	fU = bQ
	goto bt
bd:
	fK = a3
	goto be
bf:
	if a4&255 != 0 {
		goto c6
	}
	fL = 0
c7:
	if a3 != 0 {
		goto c8
	}
	fM = fL
c9:
	bU = fM
	goto bm
c6:
	fL = -1
	goto c7
c8:
	fM = 1
	goto c9
bg:
	dj = a3 | 32
	goto bh
bi:
	dk = a4 | 32
	goto bj
bk:
	fO = 1
	goto bl
bn:
	fP = 16902676
	goto bo
bp:
	fQ = 16890710
	goto bq
br:
	fR = 1
	goto bs
bv:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	fV = e + 24
	*(*int32)(unsafe.Add(a, uint32(fV))) = dl
	*(*int32)(unsafe.Add(a, uint32(ap))) = dn
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	fW = fV
	goto bw
by:
	m.StepsLeft = b - 1
	j5 = Fn5928(m, e, au, av, bV)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		v = bV
		w = h
		x = au
		y = av
		z = a5
		A = k
		B = i
		C = 7
		goto a
	}
	bW = j5
	goto bz
bA:
	fX = base.B2i32(bW != -1)
	if bW != -1 {
		aF = fX
		aG = h
		aH = au
		aI = av
		aJ = a5
		E = k
		q = i
		goto d
	}
	ag = fX
	ah = au
	ai = av
	aj = a5
	ak = k
	al = i
	goto c
bC:
	j9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	ka = *(*int32)(unsafe.Add(a, uint32(aE)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	do = f2
	dp = 16898347
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if a7 != 0 {
		goto db
	}
	f3 = 0
dc:
	if f3 == 0 {
		goto dd
	}
	f6 = 1
	if uint32((a6-65)&255) < 26 {
		goto de
	}
	dq = a6
df:
	if uint32((a7-65)&255) < 26 {
		goto dg
	}
	dr = a7
dh:
	if dq == dr&255 {
		do = do + f6
		dp = dp + f6
		goto da
	}
	if base.I32_extend8_s(dr) < base.I32_extend8_s(dq) {
		goto di
	}
	f7 = -1
dj:
	f8 = f7
dk:
	a8 = j9
	a9 = f2
	bX = f8
	ba = ka
	goto bD
db:
	f3 = a6
	goto dc
dd:
	if a7&255 != 0 {
		goto dl
	}
	f4 = 0
dm:
	if a6 != 0 {
		goto dn
	}
	f5 = f4
do:
	f8 = f5
	goto dk
dl:
	f4 = -1
	goto dm
dn:
	f5 = 1
	goto do
de:
	dq = a6 | 32
	goto df
dg:
	dr = a7 | 32
	goto dh
di:
	f7 = 1
	goto dj
bE:
	if bX != 0 {
		bb = g + 48
		bc = g + 44
		goto bF
	}
	ac = a8
	ds = bX
	n = ba
	R = 1
	goto bK
bG:
	m.StepsLeft = b - 1
	kd = Fn5929(m, a9, 16898347, ba, a8, bb, 1024, bc)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		v = a8
		w = h
		x = a9
		y = bb
		z = ba
		A = bc
		B = i
		C = 8
		goto a
	}
	ab = kd
	goto bH
bI:
	kg = base.B2i32(ab == 0)
	if ab == 0 {
		ag = kg
		ah = a9
		ai = bb
		aj = ab
		ak = bc
		al = i
		goto c
	}
	if g+48 == ab {
		goto dp
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aE)))
	f9 = base.B2i32(ab == kh)
dq:
	ki = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ga = ki
	gb = f9
	goto bJ
dp:
	f9 = 1
	goto dq
bL:
	bY = a9
	goto bM
bN:
	if bY != 0 {
		cb = ac
		cc = bY
		cd = ds
		ce = i
		goto m
	}
	gc = base.B2i32(uint32(ac) < 4)
	if uint32(ac) < 4 {
		cf = ac
		cg = n
		ch = gc
		S = n
		bf = R
		ci = i
		goto n
	}
	gd = n
	ge = gc
	goto bO
bQ:
	gh = *(*int32)(unsafe.Add(a, uint32(ad)))
	gi = 16711935
	gj = base.I32_rotr(gh&gi, int32(8))
	*(*int32)(unsafe.Add(a, uint32(g))) = gj | base.I32_rotr(gh, int32(24))&gi
	bZ = g + 16
	dt = gj
	goto bR
bS:
	du = 0
	kn = m.G1
	if kn == 2 {
		goto dr
	}
	ae = bZ
	b0 = 16
	dv = 16904479
	b1 = g
	gk = du
	gl = du
ds:
	ky = m.G1
	if ky == 2 {
		goto dt
	}
	gm = du
du:
	kF = m.G1
	if kF == 0 {
		goto dv
	}
	b2 = gk
	o = gl
dw:
	kH = m.G1
	if kH == 0 {
		goto dx
	}
	dx = b0
	dy = b2
dy:
	kJ = m.G1
	gs = 0
	if base.B2i32(kJ == gs)|base.B2i32(gm == gs) != 0 {
		goto dz
	}
	dz = dy
dA:
	kM = m.G1
	if kM == 0 {
		goto dB
	}
dC:
	dA = dz
w:
	kP = m.G1
	if kP == 0 {
		goto dD
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kZ = m.G1
	if kZ == 1 {
		v = aw
		w = h
		x = ad
		y = bZ
		z = n
		A = R
		B = dt
		C = 9
		goto a
	}
	gu = gt
	goto bT
dr:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 24
	kr = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(ax)))
	kt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	ae = ks
	b0 = kt
	dv = ku
	b1 = kv
	gk = kx
	gl = kw
	goto ds
dE:
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = 0
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + 4
	kV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ae
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = dy
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 24
	gt = 0
	goto x
dt:
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB - 4
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	gm = kE
	goto du
dv:
	kG = m.G0
	gn = kG - 32
	m.G0 = gn
	b2 = base.B2i32(ae == 0)
	o = gn
	goto dw
dx:
	if b2 == 0 {
		goto dF
	}
	gq = b2
dG:
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	kI = 520
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(kI)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 3215
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = gr
	if ae != 0 {
		goto dH
	}
	dw = gr
dI:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dw
	dx = o + 4
	dy = gq
	goto dy
dF:
	gp = -1
	if b0 <= 0 {
		dA = gp
		goto w
	}
	gq = gp
	goto dG
dH:
	dw = b0 - 1
	goto dI
dz:
	m.StepsLeft = b - 1
	kK = Fn5164(m, dx, dv, b1)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		goto dE
	}
	dz = kK
	goto dA
dB:
	if ae == 0 {
		dA = dz
		goto w
	}
	kN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(kN))) = uint8(kO)
	goto dC
dD:
	m.G0 = o + 32
	gt = dA
	goto x
bU:
	b3 = g + 16
	if b3&3 == 0 {
		az = b3
		goto f
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if k1 == 0 {
		goto dJ
	}
	b4 = g + 17
	if b4&3 == 0 {
		az = b4
		goto f
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if k2 == 0 {
		bd = b4
		goto g
	}
	b5 = g + 18
	if b5&3 == 0 {
		az = b5
		goto f
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if k3 == 0 {
		bd = b5
		goto g
	}
	b6 = g + 19
	if b6&3 == 0 {
		az = b6
		goto f
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if k4 == 0 {
		bd = b6
		goto g
	}
	dB = g + 20
	if dB&3 != 0 {
		bd = dB
		goto g
	}
	az = dB
f:
	gv = az - 5
	gw = az - 4
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = 4
	gy = gv + gx
	dC = gw + gx
	gz = *(*int32)(unsafe.Add(a, uint32(dC)))
	gA = -2139062144
	if (16843008-gz|gz)&gA == gA {
		gv = gy
		gw = dC
		goto dK
	}
	gB = gy
	dD = dC
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = 1
	gD = gB + gC
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if k5 != 0 {
		gB = gD
		dD = dD + gC
		goto dL
	}
	bd = gD
g:
	gE = bd - b3
dM:
	b7 = g + 16
	af = gE
	goto bV
dJ:
	gE = 0
	goto dM
bW:
	m.StepsLeft = b - 1
	k7 = Fn5928(m, e, b7, af, 16890710)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		v = aw
		w = h
		x = ad
		y = b7
		z = n
		A = R
		B = af
		C = 10
		goto a
	}
	b8 = k7
	goto bX
bY:
	la = base.B2i32(b8 == -1)
	if b8 == -1 {
		cb = aw
		cc = ad
		cd = la
		ce = af
		goto m
	}
	b9 = 4
	gF = ad + b9
	ca = aw - b9
	gG = base.B2i32(uint32(ca) < uint32(b9))
	if uint32(ca) < uint32(b9) {
		cf = ca
		cg = gF
		ch = gG
		S = n
		bf = R
		ci = af
		goto n
	}
	aw = ca
	ad = gF
	gf = gG
	gg = af
	goto bP
bZ:
	if R != 0 {
		ag = cb
		ah = cc
		ai = cd
		aj = n
		ak = R
		al = ce
		goto c
	}
	if n == 0 {
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, _consts[27]))
	if gH != 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	Fn7301(m, n)
	a = m.M
	b = m.StepsLeft
i:
	goto b0
dN:
	gI = *(*int32)(unsafe.Add(a, uint32(gH+552)))
	m.StepsLeft = b - 1
	be = Fn7305(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, n)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto i
	}
	gJ = gI + 4
	dE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if uint32(dE) < uint32(be) {
		goto dO
	}
	gK = be
dP:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = dE - gK
	gL = gI + 632
	dF = *(*int32)(unsafe.Add(a, uint32(gL)))
	if uint32(dF) < uint32(be) {
		goto dQ
	}
	gM = be
dR:
	*(*int32)(unsafe.Add(a, uint32(gL))) = dF - gM
	goto i
dO:
	gK = dE
	goto dP
dQ:
	gM = dF
	goto dR
b1:
	m.G0 = g + 1072
	m.StepsLeft = b
	return h
b2:
	if bf != 0 {
		aF = cf
		aG = h
		aH = cg
		aI = ch
		aJ = S
		E = bf
		q = ci
		goto d
	}
	if S == 0 {
		goto j
	}
	gN = *(*int32)(unsafe.Add(a, _consts[27]))
	if gN != 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	Fn7301(m, S)
	a = m.M
	b = m.StepsLeft
j:
	aF = cf
	aG = h
	aH = cg
	aI = ch
	aJ = S
	E = bf
	q = ci
	goto d
dS:
	gO = *(*int32)(unsafe.Add(a, uint32(gN+552)))
	m.StepsLeft = b - 1
	bg = Fn7305(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7301(m, S)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto j
	}
	gP = gO + 4
	dG = *(*int32)(unsafe.Add(a, uint32(gP)))
	if uint32(dG) < uint32(bg) {
		goto dT
	}
	gQ = bg
dU:
	*(*int32)(unsafe.Add(a, uint32(gP))) = dG - gQ
	gR = gO + 632
	dH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if uint32(dH) < uint32(bg) {
		goto dV
	}
	gS = bg
dW:
	*(*int32)(unsafe.Add(a, uint32(gR))) = dH - gS
	goto j
dT:
	gQ = dG
	goto dU
dV:
	gS = dH
	goto dW
}
func Fn6889(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, hO, hP, hQ, hR, hS, K, hT, hU, hV, hW, hX, hY, hZ, h0, c int32
	var d4, d5, d6, d7, d8, a6, w, h1, h2, h3, h4, h5, h6, h7, f, h8 int32
	var h9, d9, ia, ea, eb, j, cm, cn, k, d, ib, ic, ec, y, a7, id int32
	var ed, ie, ig, z, g, ih, co, a8, ii, ij, ee, ef, ik, a9, L, cp int32
	var cq, il, ba, im, cr, eg, aI, eh, ei, ej, in, ek, el, bb, em, io int32
	var en, eo, ep, ao, bc, az, ip, eq, er, N, bd, be, iq, es, cs, ir int32
	var is, it, iu, iv, iw, ix, ct, iy, et, O, eu, iz, ev, iA, iB, iC int32
	var ew, iD, iE, iF, ex, iG, iH, ey, iI, iJ, iK, iL, iM, ez, iN, eA int32
	var eB, eC, cu, cv, iO, cw, iP, eD, eE, ap, eF, bf, bg, iQ, iR, iS int32
	var eG, cx, iT, bh, aJ, aK, iU, cy, iV, iW, iX, iY, iZ, i0, i1, cz int32
	var i2, eH, P, eI, i3, i4, i5, i6, eJ, i7, i8, i9, eK, ja, jb, eL int32
	var jc, jd, je, jf, jg, eM, eN, jh, cA, ji, cB, eO, eP, bi, bj, jj int32
	var cC, bk, jk, jl, eQ, jm, bl, Q, cD, cE, jn, bm, eR, jo, cF, eS int32
	var aL, eT, eU, jp, eV, eW, bn, eX, jq, eY, eZ, e0, aq, bo, aA, jr int32
	var e1, e2, R, bp, bq, js, cG, jt, ju, jv, jw, jx, jy, jz, cH, jA int32
	var e3, S, e4, jB, e5, jC, jD, jE, e6, jF, jG, jH, e7, jI, jJ, e8 int32
	var jK, jL, jM, jN, jO, e9, jP, fa, fb, fc, cI, cJ, jQ, cK, jR, fd int32
	var fe, ar, ff, cL, cM, jS, jT, jU, fg, cN, jV, br, bs, bt, jW, cO int32
	var jX, jY, jZ, j0, j1, j2, j3, cP, j4, fh, T, fi, j5, j6, j7, j8 int32
	var fj, j9, ka, kb, fk, kc, kd, fl, ke, kf, kg, kh, ki, fm, kj, fn int32
	var fo, cQ, cR, cS, cT, kk, fp, kl, cU, fq, fr, bu, bv, km, cV, bw int32
	var kn, ko, fs, kp, bx, U, cW, cX, kq, by, kr, cY, ft, aM, fu, fv int32
	var fw, ks, fx, fy, bz, fz, kt, fA, fB, fC, as, bA, aB, ku, fD, fE int32
	var V, bB, bC, kv, cZ, kw, kx, ky, kz, kA, kB, kC, c0, kD, fF, W int32
	var fG, kE, fH, kF, kG, kH, fI, kI, kJ, kK, fJ, kL, kM, fK, kN, kO int32
	var kP, kQ, kR, fL, kS, fM, fN, fO, c1, c2, kT, c3, kU, fP, fQ, at int32
	var fR, c4, c5, kV, kW, kX, fS, c6, kY, bD, bE, bF, kZ, c7, k0, k1 int32
	var k2, k3, k4, k5, k6, c8, k7, fT, X, fU, k8, k9, la, lb, fV, lc int32
	var ld, le, fW, lf, lg, fX, lh, li, lj, lk, ll, fY, lm, fZ, f0, c9 int32
	var da, db, dc, ln, f1, lo, au, av, f2, f3, dd, aw, bG, bH, de, lp int32
	var bI, df, f4, aN, f5, f6, f7, lq, f8, f9, bJ, ga, lr, gb, gc, gd int32
	var aC, bK, aD, ls, ge, gf, Y, bL, bM, lt, dg, lu, lv, lw, lx, ly int32
	var lz, lA, dh, lB, gg, Z, gh, lC, gi, lD, lE, lF, gj, lG, lH, lI int32
	var gk, lJ, lK, gl, lL, lM, lN, lO, lP, gm, lQ, gn, gp, di, dj, lR int32
	var lS, dk, lT, gq, l, dl, gr, gs, bN, aa, aO, aP, bO, lU, dm, bP int32
	var lV, lW, gt, lX, lY, bQ, ab, dn, do, lZ, bR, gu, l1, dp, gv, aQ int32
	var gw, gx, l2, gy, gz, bS, gA, l3, gB, gC, gD, ax, bT, aE, l4, gE int32
	var gF, ac, bU, bV, l5, dq, l6, l7, l8, l9, ma, mb, mc, dr, md, gG int32
	var ad, gH, me, gI, mf, mg, mh, gJ, mi, mj, mk, gK, ml, mm, gL, mn int32
	var mo, mp, mq, mr, gM, ms, gN, gO, gP, ds, dt, mt, du, mu, gQ, gR int32
	var ay, gS, dv, dw, mv, mw, mx, gT, dx, my, bW, bX, bY, mz, dy, mA int32
	var mB, mC, mD, mE, mF, mG, dz, mH, gU, ae, gV, mI, mJ, mK, mL, gW int32
	var mM, mN, mO, gX, mP, mQ, gY, mR, mS, mT, mU, mV, gZ, mW, g0, g1 int32
	var dA, dB, dC, dD, mX, g2, mY, aR, g3, bZ, b0, b1, aS, b2, dE, b3 int32
	var mZ, aT, m0, m1, m2, dF, m3, aU, g4, b4, b5, b6, aV, b7, dG, b8 int32
	var m4, aW, m5, m6, m7, dH, m8, af, ag, dI, dJ, b9, H, aX, ca, aY int32
	var m9, cb, dK, g5, aZ, g6, g7, g8, na, g9, ha, cc, hb, nb, hc, hd int32
	var he, aF, cd, aG, nc, hf, hg, ah, ce, cf, nd, dL, ne, nf, ng, nh int32
	var ni, nj, nk, dM, nl, hh, ai, hi, nm, hj, nn, no, np, hk, nq, nr int32
	var ns, hl, nt, nu, hm, nv, nw, nx, ny, nz, hn, nA, ho, hp, dN, dO int32
	var nB, dP, nC, cg, dQ, nD, nE, nF, hq, e, A, B, C, D, i, E int32
	var x, F, nG, hr, hs, aH, a0, dR, nH, nI, ht, nJ, hu, hv, hw, hx int32
	var dS, nK, dT, ch, dU, ci, nL, hy, dV, cj, ck, dW, dX, hz, nM, dY int32
	var nN, nO, nP, nQ, nR, nS, nT, dZ, nU, hA, aj, hB, nV, nW, nX, nY int32
	var hC, nZ, n0, n1, hD, n2, n3, hE, n4, n5, n6, n7, n8, hF, n9, hG int32
	var oa, ob, hH, h, cl, oc, d0, ak, od, a1, hI, oe, of, al, og, oh int32
	var a2, hJ, oi, oj, hK, hL, d1, d2, d3, hM, G, I, am, a3, hN, a4 int32
	var a5, ok, n, o, p, q, r, s, t, u, v, ol, om, on, oo, op int32
	var oq, an, or, os, ot int32
	J = 0
	hO = m.G1
	if hO == 2 {
		goto Y
	}
	c = l0
	d4 = J
	d5 = J
	d6 = J
	d7 = J
	d8 = J
	a6 = J
	w = J
Z:
	h1 = m.G1
	if h1 == 2 {
		goto aa
	}
	f = J
ab:
	h8 = m.G1
	if h8 == 0 {
		goto ac
	}
	j = d4
	cm = d5
	cn = d6
	k = d7
	d = d8
ad:
	ib = m.G1
	if ib == 0 {
		goto ae
	}
	y = cm
	a7 = cn
af:
	id = m.G1
	if id == 0 {
		goto ag
	}
	z = a7
	g = a6
ah:
	ih = m.G1
	if ih == 0 {
		goto ai
	}
	a9 = j
	L = y
	cp = z
	cq = k
aj:
	il = m.G1
	if il == 0 {
		goto ak
	}
	ao = a9
	bc = cp
	az = cq
al:
	ip = m.G1
	if ip == 0 {
		goto am
	}
	N = L
	bd = bc
	be = w
an:
	iq = m.G1
	es = 0
	if base.B2i32(iq == es)|base.B2i32(f == es) != 0 {
		goto ao
	}
	eA = ao
ap:
	eB = eA
	eC = N
	cu = bd
	cv = be
aq:
	iO = m.G1
	if iO == 0 {
		goto ar
	}
	eE = eB
	ap = eC
	eF = cu
	bf = az
	bg = cv
as:
	iQ = m.G1
	if iQ == 0 {
		goto at
	}
	bh = eE
	aJ = ap
	aK = eF
au:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(f == 1) != 0 {
		goto av
	}
	cA = bh
aw:
	ji = m.G1
	if ji == 0 {
		e = c
		A = cA
		B = aJ
		C = aK
		D = bf
		i = d
		E = f
		x = g
		F = bg
		goto b
	}
	cB = cA
	eO = aJ
	eP = aK
	bi = bf
	bj = bg
ax:
	jj = m.G1
	if jj == 0 {
		goto ay
	}
	bl = cB
	Q = eO
	cD = eP
	cE = bi
az:
	jn = m.G1
	if jn == 0 {
		goto aA
	}
	aq = bl
	bo = cD
	aA = cE
aB:
	jr = m.G1
	if jr == 0 {
		goto aC
	}
	R = Q
	bp = bo
	bq = bj
aD:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(f == 2) != 0 {
		goto aE
	}
	fa = aq
aF:
	fb = fa
	fc = R
	cI = bp
	cJ = bq
aG:
	jQ = m.G1
	if jQ == 0 {
		goto aH
	}
	fe = fb
	ar = fc
	ff = cI
	cL = aA
	cM = cJ
aI:
	jS = m.G1
	if jS == 0 {
		goto aJ
	}
	br = fe
	bs = ar
	bt = ff
aK:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(f == 3) != 0 {
		goto aL
	}
	fn = br
aM:
	fo = fn
	cQ = bs
	cR = bt
	cS = cL
	cT = cM
aN:
	kk = m.G1
	if kk == 0 {
		goto aO
	}
	cU = fo
	fq = cQ
	fr = cR
	bu = cS
	bv = cT
aP:
	km = m.G1
	if km == 0 {
		goto aQ
	}
	bx = cU
	U = fq
	cW = fr
	cX = bu
aR:
	kq = m.G1
	if kq == 0 {
		goto aS
	}
	as = bx
	bA = cW
	aB = cX
aT:
	ku = m.G1
	if ku == 0 {
		goto aU
	}
	V = U
	bB = bA
	bC = bv
aV:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	fM = as
aX:
	fN = fM
	fO = V
	c1 = bB
	c2 = bC
aY:
	kT = m.G1
	if kT == 0 {
		goto aZ
	}
	fQ = fN
	at = fO
	fR = c1
	c4 = aB
	c5 = c2
a0:
	kV = m.G1
	if kV == 0 {
		goto a1
	}
	bD = fQ
	bE = at
	bF = fR
a2:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(f == 5) != 0 {
		goto a3
	}
	fZ = bD
a4:
	f0 = fZ
	c9 = bE
	da = bF
	db = c4
	dc = c5
a5:
	ln = m.G1
	if ln == 0 {
		goto a6
	}
	au = c
	av = f0
	f2 = c9
	f3 = da
	dd = db
	aw = d
	bG = f
	bH = g
	de = dc
a7:
	lp = m.G1
	if lp == 0 {
		goto a8
	}
	aC = f2
	bK = f3
	aD = dd
a9:
	ls = m.G1
	if ls == 0 {
		goto ba
	}
	Y = av
	bL = bK
	bM = de
bb:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(bG == 6) != 0 {
		goto bc
	}
	gn = Y
bd:
	gp = gn
	di = bL
	dj = bM
be:
	lR = m.G1
	if lR == 0 {
		goto bf
	}
	l = au
	dl = gp
	gr = aC
	gs = di
	bN = aD
	aa = aw
	aO = bG
	aP = bH
	bO = dj
bg:
	lU = m.G1
	if lU == 0 {
		goto bh
	}
	bQ = dl
	ab = gr
	dn = gs
	do = bN
bi:
	lZ = m.G1
	if lZ == 0 {
		goto bj
	}
	ax = bQ
	bT = dn
	aE = do
bk:
	l4 = m.G1
	if l4 == 0 {
		goto bl
	}
	ac = ab
	bU = bT
	bV = bO
bm:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(aO == 7) != 0 {
		goto bn
	}
	gN = ax
bo:
	gO = gN
	gP = ac
	ds = bU
	dt = bV
bp:
	mt = m.G1
	if mt == 0 {
		goto bq
	}
	gR = gO
	ay = gP
	gS = ds
	dv = aE
	dw = dt
br:
	mv = m.G1
	if mv == 0 {
		goto bs
	}
	bW = gR
	bX = ay
	bY = gS
bt:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(aO == 8) != 0 {
		goto bu
	}
	g0 = bW
bv:
	g1 = g0
	dA = bX
	dB = bY
	dC = dv
	dD = dw
bw:
	mX = m.G1
	if mX == 0 {
		goto bx
	}
	aR = l
	g3 = g1
	bZ = dA
	b0 = dB
	b1 = dC
	aS = aa
	b2 = aO
	dE = aP
	b3 = dD
by:
	mZ = m.G1
	if mZ != 0 {
		goto bz
	}
	aT = aS + 11
bA:
	m0 = m.G1
	if base.B2i32(m0 == 0)|base.B2i32(b2 == 9) != 0 {
		goto bB
	}
	dF = dE
bC:
	m3 = m.G1
	if m3 == 0 {
		e = aR
		A = aT
		B = bZ
		C = b0
		D = b1
		i = aS
		E = b2
		x = dF
		F = b3
		goto b
	}
	aU = aR
	g4 = aT
	b4 = bZ
	b5 = b0
	b6 = b1
	aV = aS
	b7 = b2
	dG = dF
	b8 = b3
bD:
	m4 = m.G1
	if m4 != 0 {
		goto bE
	}
	aW = aV + 11
bF:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(b7 == 10) != 0 {
		goto bG
	}
	dH = dG
bH:
	m8 = m.G1
	if m8 == 0 {
		e = aU
		A = aW
		B = b4
		C = b5
		D = b6
		i = aV
		E = b7
		x = dH
		F = b8
		goto b
	}
	af = aU
	ag = aW
	dI = b4
	dJ = b5
	b9 = b6
	H = aV
	aX = b7
	ca = dH
	aY = b8
h:
	m9 = m.G1
	if m9 == 0 {
		goto bI
	}
	aF = dI
	cd = dJ
	aG = b9
bJ:
	nc = m.G1
	if nc == 0 {
		goto bK
	}
	ah = ag
	ce = cd
	cf = ca
bL:
	nd = m.G1
	if base.B2i32(nd == 0)|base.B2i32(aX == 11) != 0 {
		goto bM
	}
	ho = ah
bN:
	hp = ho
	dN = ce
	dO = cf
bO:
	nB = m.G1
	if nB == 0 {
		goto bP
	}
	cg = hp
	dQ = aF
bQ:
	nD = m.G1
	if base.B2i32(nD == 0)|base.B2i32(aX == 12) != 0 {
		goto bR
	}
	hq = dO
bS:
	e = af
	A = cg
	B = dQ
	C = dN
	D = aG
	i = H
	E = aX
	x = hq
	F = aY
b:
	nG = m.G1
	if nG == 0 {
		goto bT
	}
	aH = A
	a0 = B
	dR = C
bU:
	nH = m.G1
	if nH == 0 {
		goto bV
	}
	cj = aH
	ck = a0
	dW = dR
	dX = D
	hz = F
bW:
	nM = m.G1
	if base.B2i32(nM == 0)|base.B2i32(E == 13) != 0 {
		goto bX
	}
	hG = cj
bY:
	oa = m.G1
	if oa == 0 {
		goto bZ
	}
	hH = hG
b0:
	h = hH
	cl = ck
e:
	oc = m.G1
	if oc == 0 {
		goto b1
	}
	hN = cl
b2:
	a4 = hN
	a5 = i
d:
	ok = m.G1
	if ok == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 32
	hS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(K)))
	hU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(K)+24))
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	h0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = hT
	d4 = h0
	d5 = hU
	d6 = hV
	d7 = hW
	d8 = hX
	a6 = hZ
	w = hY
	goto Z
a:
	ol = m.G2
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(om))) = v
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op + 4
	oq = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(oq)))
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = t
	or = m.G2
	os = m.G2
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(or))) = ot + 32
	m.StepsLeft = b
	return 0
aa:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	f = h7
	goto ab
ac:
	h9 = m.G0
	d9 = h9 - 16
	m.G0 = d9
	ia = 8
	*(*uint16)(unsafe.Add(a, uint32(c+348))) = uint16(ia)
	ea = *(*int32)(unsafe.Add(a, uint32(c+208)))
	eb = *(*int32)(unsafe.Add(a, uint32(c+184)))
	j = ea
	cm = 68
	cn = base.B2i32(uint32(eb) <= uint32(ea))
	k = eb
	d = d9
	goto ad
ae:
	if cn != 0 {
		a4 = cm
		a5 = d
		goto d
	}
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(ic)
	ec = j - 1
	y = ec
	a7 = base.B2i32(uint32(k) <= uint32(ec))
	goto af
ag:
	if a7 != 0 {
		af = c
		ag = j
		dI = y
		dJ = a7
		b9 = k
		H = d
		aX = f
		ca = a6
		aY = w
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ie = base.B2i32(ed != 48)
	if ed != 48 {
		af = c
		ag = j
		dI = y
		dJ = ie
		b9 = k
		H = d
		aX = f
		ca = a6
		aY = w
		goto h
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	z = ig - 46
	g = 68
	goto ah
ai:
	switch z {
	case 0:
		aR = c
		g3 = j
		bZ = y
		b0 = z
		b1 = k
		aS = d
		b2 = f
		dE = g
		b3 = w
		goto by
	default:
		e = c
		A = j
		B = y
		C = z
		D = k
		i = d
		E = f
		x = g
		F = w
		goto b
	case 2, 3, 4, 5, 6, 7, 8, 9, 49:
		au = c
		av = j
		f2 = y
		f3 = z
		dd = k
		aw = d
		bG = f
		bH = g
		de = w
		goto a7
	case 20, 52:
		cB = j
		eO = y
		eP = z
		bi = k
		bj = w
		goto ax
	case 22, 54:
	case 23, 55:
		aU = c
		g4 = j
		b4 = y
		b5 = z
		b6 = k
		aV = d
		b7 = f
		dG = g
		b8 = w
		goto bD
	case 33, 65:
		cU = j
		fq = y
		fr = z
		bu = k
		bv = w
		goto aP
	case 42, 74:
		l = c
		dl = j
		gr = y
		gs = z
		bN = k
		aa = d
		aO = f
		aP = g
		bO = w
		goto bg
	}
	co = c + 208
	a8 = j + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = a8
	ii = base.B2i32(uint32(k) <= uint32(a8))
	if uint32(k) <= uint32(a8) {
		goto b4
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ee = ij
b5:
	ef = 255
	ik = *(*int32)(unsafe.Add(a, uint32(co)))
	a9 = base.B2i32(base.B2i32(uint32((ee&ef-48)&ef) < 10) == 0)
	L = ik
	cp = co
	cq = ii
	goto aj
b4:
	ee = 0
	goto b5
ak:
	if a9 != 0 {
		eE = a9
		ap = L
		eF = cp
		bf = cq
		bg = w
		goto as
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ba
	im = *(*int32)(unsafe.Add(a, uint32(c+184)))
	cr = im - L
	eg = d + 12
	if ba < cr {
		goto b6
	}
b7:
	en = 0
b8:
	eo = en
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = ep
	bc = base.B2i32(ep == 0)
	az = eo
	goto al
i:
	em = L + bb - 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if io != 95 {
		en = bb
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = em
	eo = bb
	goto b9
b6:
	aI = ba
	eh = ba
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = L + aI
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[60]))))
	if in&32 == 0 {
		goto cb
	}
	ek = base.B2i32(ej == 95)
	if ek&eh != 0 {
		goto cc
	}
cd:
	el = aI + 1
	if cr != el {
		aI = el
		eh = ek
		goto ca
	}
	bb = cr
	goto i
cb:
	if aI != 0 {
		bb = aI
		goto i
	}
	goto b7
cc:
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei
	goto cd
am:
	if bc != 0 {
		eB = ao
		eC = L
		cu = bc
		cv = w
		goto aq
	}
	eq = 1
	if L+az-eq == ao {
		goto ce
	}
	er = 159
cf:
	N = er
	bd = c + 264
	be = ao + eq
	goto an
ce:
	er = 160
	goto cf
ao:
	cs = 0
	ir = m.G1
	if ir == 2 {
		goto cg
	}
	ct = cs
ch:
	iy = m.G1
	if iy == 0 {
		goto ci
	}
	O = cs
	eu = cs
cj:
	iz = m.G1
	if iz == 0 {
		goto ck
	}
cl:
	iC = m.G1
	ew = 0
	if base.B2i32(iC == ew)|base.B2i32(ct == ew) != 0 {
		goto cm
	}
cn:
	iE = m.G1
	if iE == 0 {
		goto co
	}
j:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(ct == 1) != 0 {
		goto cp
	}
cq:
	iH = m.G1
	if iH == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iN = m.G1
	if iN == 1 {
		n = c
		o = ao
		p = N
		q = bd
		r = az
		s = d
		t = g
		u = be
		v = 0
		goto a
	}
	eA = ez
	goto ap
l:
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = ey
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 4
	ez = 0
	goto k
cg:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 4
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	ct = ix
	goto ch
ci:
	m.StepsLeft = b - 1
	et = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	O = et
	eu = base.B2i32(et == 0)
	goto cj
ck:
	if eu == 0 {
		goto cs
	}
ct:
	ez = base.B2i32(O != 0)
	goto k
cs:
	if 322 <= uint32(N) {
		goto cl
	}
	if N == 96 {
		goto j
	}
	if N == 6 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ao
	ev = N << 3
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(O)+21)) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = iB
	m.StepsLeft = b - 1
	Fn6835(m, bd, O)
	a = m.M
	b = m.StepsLeft
	goto ct
cm:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		ey = 0
		goto l
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	ex = 1
	iG = m.G1
	if iG == ex {
		ey = ex
		goto l
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cw = c + 208
	iP = *(*int32)(unsafe.Add(a, uint32(cw)))
	eD = az + iP
	*(*int32)(unsafe.Add(a, uint32(cw))) = eD
	e = c
	A = eD
	B = cw
	C = cu
	D = az
	i = d
	E = f
	x = g
	F = cv
	goto b
at:
	iR = *(*int32)(unsafe.Add(a, uint32(c+184)))
	if uint32(iR) <= uint32(ap) {
		cx = ap
		goto m
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if iS != 95 {
		cx = ap
		goto m
	}
	eG = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c+208))) = eG
	cx = eG
m:
	iT = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bh = c + 264
	aJ = cx
	aK = iT
	goto au
av:
	cy = 0
	iV = m.G1
	if iV == 2 {
		goto cu
	}
	cz = cy
cv:
	i2 = m.G1
	if i2 == 0 {
		goto cw
	}
	P = cy
	eI = cy
cx:
	i3 = m.G1
	if i3 == 0 {
		goto cy
	}
	i6 = m.G1
	eJ = 0
	if base.B2i32(i6 == eJ)|base.B2i32(cz == eJ) != 0 {
		goto cz
	}
cA:
	i8 = m.G1
	if i8 == 0 {
		goto cB
	}
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(cz == 1) != 0 {
		goto cC
	}
cD:
	jb = m.G1
	if jb == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eN = 1
	jh = m.G1
	if jh == eN {
		n = c
		o = bh
		p = aJ
		q = aK
		r = bf
		s = d
		t = g
		u = bg
		v = eN
		goto a
	}
	cA = eM
	goto aw
o:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = eL
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	eM = 0
	goto n
cu:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	cz = i1
	goto cv
cw:
	m.StepsLeft = b - 1
	eH = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	P = eH
	eI = base.B2i32(eH == 0)
	goto cx
cy:
	if eI == 0 {
		goto cF
	}
cG:
	eM = base.B2i32(P != 0)
	goto n
cF:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 155
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aK
	i4 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(P)+21)) = uint8(i4)
	i5 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = i5
	m.StepsLeft = b - 1
	Fn6835(m, bh, P)
	a = m.M
	b = m.StepsLeft
	goto cG
cz:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		eL = 0
		goto o
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	eK = 1
	ja = m.G1
	if ja == eK {
		eL = eK
		goto o
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cC = c + 208
	bk = cB + 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = bk
	jk = base.B2i32(uint32(bi) <= uint32(bk))
	if uint32(bi) <= uint32(bk) {
		goto cH
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	eQ = jl
cI:
	jm = *(*int32)(unsafe.Add(a, uint32(cC)))
	bl = base.B2i32(base.B2i32(eQ&254 == 48) == 0)
	Q = jm
	cD = cC
	cE = jk
	goto az
cH:
	eQ = 0
	goto cI
aA:
	if bl != 0 {
		fe = bl
		ar = Q
		ff = cD
		cL = cE
		cM = bj
		goto aI
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bm
	eR = d + 12
	jo = *(*int32)(unsafe.Add(a, uint32(c+184)))
	cF = jo - Q
	if bm < cF {
		goto cJ
	}
cK:
	eY = 0
cL:
	eZ = eY
cM:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = e0
	bo = base.B2i32(e0 == 0)
	aA = eZ
	goto aB
p:
	eX = Q + bn - 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if jq != 95 {
		eY = bn
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = eX
	eZ = bn
	goto cM
cJ:
	eS = bm
	aL = bm
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = Q + aL
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[60]))))
	if jp&2 == 0 {
		goto cO
	}
	eV = base.B2i32(eU == 95)
	if eV&eS != 0 {
		goto cP
	}
cQ:
	eW = aL + 1
	if cF != eW {
		eS = eV
		aL = eW
		goto cN
	}
	bn = cF
	goto p
cO:
	if aL != 0 {
		bn = aL
		goto p
	}
	goto cK
cP:
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT
	goto cQ
aC:
	if bo != 0 {
		fb = aq
		fc = Q
		cI = bo
		cJ = bj
		goto aG
	}
	e1 = 1
	if Q+aA-e1 == aq {
		goto cR
	}
	e2 = 159
cS:
	R = e2
	bp = c + 264
	bq = aq + e1
	goto aD
cR:
	e2 = 160
	goto cS
aE:
	cG = 0
	jt = m.G1
	if jt == 2 {
		goto cT
	}
	cH = cG
cU:
	jA = m.G1
	if jA == 0 {
		goto cV
	}
	S = cG
	e4 = cG
cW:
	jB = m.G1
	if jB == 0 {
		goto cX
	}
cY:
	jE = m.G1
	e6 = 0
	if base.B2i32(jE == e6)|base.B2i32(cH == e6) != 0 {
		goto cZ
	}
c0:
	jG = m.G1
	if jG == 0 {
		goto c1
	}
q:
	jH = m.G1
	if base.B2i32(jH == 0)|base.B2i32(cH == 1) != 0 {
		goto c2
	}
c3:
	jJ = m.G1
	if jJ == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jP = m.G1
	if jP == 1 {
		n = c
		o = aq
		p = R
		q = bp
		r = aA
		s = d
		t = g
		u = bq
		v = 2
		goto a
	}
	fa = e9
	goto aF
s:
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = e8
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + 4
	e9 = 0
	goto r
cT:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	cH = jz
	goto cU
cV:
	m.StepsLeft = b - 1
	e3 = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	S = e3
	e4 = base.B2i32(e3 == 0)
	goto cW
cX:
	if e4 == 0 {
		goto c5
	}
c6:
	e9 = base.B2i32(S != 0)
	goto r
c5:
	if 322 <= uint32(R) {
		goto cY
	}
	if R == 96 {
		goto q
	}
	if R == 6 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aq
	e5 = R << 3
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(S)+21)) = uint8(jC)
	jD = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = jD
	m.StepsLeft = b - 1
	Fn6835(m, bp, S)
	a = m.M
	b = m.StepsLeft
	goto c6
cZ:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		e8 = 0
		goto s
	}
	goto c0
c1:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	jI = m.G1
	if jI == e7 {
		e8 = e7
		goto s
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cK = c + 208
	jR = *(*int32)(unsafe.Add(a, uint32(cK)))
	fd = aA + jR
	*(*int32)(unsafe.Add(a, uint32(cK))) = fd
	fo = fd
	cQ = cK
	cR = cI
	cS = aA
	cT = cJ
	goto aN
aJ:
	jT = *(*int32)(unsafe.Add(a, uint32(c+184)))
	if uint32(jT) <= uint32(ar) {
		cN = ar
		goto t
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if jU != 95 {
		cN = ar
		goto t
	}
	fg = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c+208))) = fg
	cN = fg
t:
	jV = *(*int32)(unsafe.Add(a, uint32(c+204)))
	br = c + 264
	bs = cN
	bt = jV
	goto aK
aL:
	cO = 0
	jX = m.G1
	if jX == 2 {
		goto c7
	}
	cP = cO
c8:
	j4 = m.G1
	if j4 == 0 {
		goto c9
	}
	T = cO
	fi = cO
da:
	j5 = m.G1
	if j5 == 0 {
		goto db
	}
	j8 = m.G1
	fj = 0
	if base.B2i32(j8 == fj)|base.B2i32(cP == fj) != 0 {
		goto dc
	}
dd:
	ka = m.G1
	if ka == 0 {
		goto de
	}
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(cP == 1) != 0 {
		goto df
	}
dg:
	kd = m.G1
	if kd == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kj = m.G1
	if kj == 1 {
		n = c
		o = br
		p = bs
		q = bt
		r = cL
		s = d
		t = g
		u = cM
		v = 3
		goto a
	}
	fn = fm
	goto aM
v:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = fl
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 4
	fm = 0
	goto u
c7:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	cP = j3
	goto c8
c9:
	m.StepsLeft = b - 1
	fh = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	T = fh
	fi = base.B2i32(fh == 0)
	goto da
db:
	if fi == 0 {
		goto di
	}
dj:
	fm = base.B2i32(T != 0)
	goto u
di:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 154
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bt
	j6 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(T)+21)) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j7
	m.StepsLeft = b - 1
	Fn6835(m, br, T)
	a = m.M
	b = m.StepsLeft
	goto dj
dc:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		fl = 0
		goto v
	}
	goto dd
de:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	fk = 1
	kc = m.G1
	if kc == fk {
		fl = fk
		goto v
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fp = c + 348
	kl = 4
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(kl)
	e = c
	A = fp
	B = cQ
	C = cR
	D = cS
	i = d
	E = f
	x = g
	F = cT
	goto b
aQ:
	cV = c + 208
	bw = cU + 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = bw
	kn = base.B2i32(uint32(bu) <= uint32(bw))
	if uint32(bu) <= uint32(bw) {
		goto dk
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	fs = ko
dl:
	kp = *(*int32)(unsafe.Add(a, uint32(cV)))
	bx = base.B2i32(base.B2i32(fs&255&248 == 48) == 0)
	U = kp
	cW = cV
	cX = kn
	goto aR
dk:
	fs = 0
	goto dl
aS:
	if bx != 0 {
		fQ = bx
		at = U
		fR = cW
		c4 = cX
		c5 = bv
		goto a0
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = by
	kr = *(*int32)(unsafe.Add(a, uint32(c+184)))
	cY = kr - U
	ft = d + 12
	if by < cY {
		goto dm
	}
dn:
	fA = 0
do:
	fB = fA
dp:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = fC
	bA = base.B2i32(fC == 0)
	aB = fB
	goto aT
w:
	fz = U + bz - 1
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if kt != 95 {
		fA = bz
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = fz
	fB = bz
	goto dp
dm:
	aM = by
	fu = by
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = U + aM
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[60]))))
	if ks&8 == 0 {
		goto dr
	}
	fx = base.B2i32(fw == 95)
	if fx&fu != 0 {
		goto ds
	}
dt:
	fy = aM + 1
	if cY != fy {
		aM = fy
		fu = fx
		goto dq
	}
	bz = cY
	goto w
dr:
	if aM != 0 {
		bz = aM
		goto w
	}
	goto dn
ds:
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv
	goto dt
aU:
	if bA != 0 {
		fN = as
		fO = U
		c1 = bA
		c2 = bv
		goto aY
	}
	fD = 1
	if U+aB-fD == as {
		goto du
	}
	fE = 159
dv:
	V = fE
	bB = c + 264
	bC = as + fD
	goto aV
du:
	fE = 160
	goto dv
aW:
	cZ = 0
	kw = m.G1
	if kw == 2 {
		goto dw
	}
	c0 = cZ
dx:
	kD = m.G1
	if kD == 0 {
		goto dy
	}
	W = cZ
	fG = cZ
dz:
	kE = m.G1
	if kE == 0 {
		goto dA
	}
dB:
	kH = m.G1
	fI = 0
	if base.B2i32(kH == fI)|base.B2i32(c0 == fI) != 0 {
		goto dC
	}
dD:
	kJ = m.G1
	if kJ == 0 {
		goto dE
	}
x:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(c0 == 1) != 0 {
		goto dF
	}
dG:
	kM = m.G1
	if kM == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	kS = m.G1
	if kS == 1 {
		n = c
		o = as
		p = V
		q = bB
		r = aB
		s = d
		t = g
		u = bC
		v = 4
		goto a
	}
	fM = fL
	goto aX
z:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = fK
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	fL = 0
	goto y
dw:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	c0 = kC
	goto dx
dy:
	m.StepsLeft = b - 1
	fF = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	W = fF
	fG = base.B2i32(fF == 0)
	goto dz
dA:
	if fG == 0 {
		goto dI
	}
dJ:
	fL = base.B2i32(W != 0)
	goto y
dI:
	if 322 <= uint32(V) {
		goto dB
	}
	if V == 96 {
		goto x
	}
	if V == 6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = as
	fH = V << 3
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(W)+21)) = uint8(kF)
	kG = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = kG
	m.StepsLeft = b - 1
	Fn6835(m, bB, W)
	a = m.M
	b = m.StepsLeft
	goto dJ
dC:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		fK = 0
		goto z
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	fJ = 1
	kL = m.G1
	if kL == fJ {
		fK = fJ
		goto z
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	c3 = c + 208
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	fP = aB + kU
	*(*int32)(unsafe.Add(a, uint32(c3))) = fP
	f0 = fP
	c9 = c3
	da = c1
	db = aB
	dc = c2
	goto a5
a1:
	kW = *(*int32)(unsafe.Add(a, uint32(c+184)))
	if uint32(kW) <= uint32(at) {
		c6 = at
		goto A
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if kX != 95 {
		c6 = at
		goto A
	}
	fS = at + 1
	*(*int32)(unsafe.Add(a, uint32(c+208))) = fS
	c6 = fS
A:
	kY = *(*int32)(unsafe.Add(a, uint32(c+204)))
	bD = c + 264
	bE = c6
	bF = kY
	goto a2
a3:
	c7 = 0
	k0 = m.G1
	if k0 == 2 {
		goto dK
	}
	c8 = c7
dL:
	k7 = m.G1
	if k7 == 0 {
		goto dM
	}
	X = c7
	fU = c7
dN:
	k8 = m.G1
	if k8 == 0 {
		goto dO
	}
	lb = m.G1
	fV = 0
	if base.B2i32(lb == fV)|base.B2i32(c8 == fV) != 0 {
		goto dP
	}
dQ:
	ld = m.G1
	if ld == 0 {
		goto dR
	}
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(c8 == 1) != 0 {
		goto dS
	}
dT:
	lg = m.G1
	if lg == 0 {
		goto dU
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lm = m.G1
	if lm == 1 {
		n = c
		o = bD
		p = bE
		q = bF
		r = c4
		s = d
		t = g
		u = c5
		v = 5
		goto a
	}
	fZ = fY
	goto a4
C:
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(li))) = fX
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 4
	fY = 0
	goto B
dK:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	c8 = k6
	goto dL
dM:
	m.StepsLeft = b - 1
	fT = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	X = fT
	fU = base.B2i32(fT == 0)
	goto dN
dO:
	if fU == 0 {
		goto dV
	}
dW:
	fY = base.B2i32(X != 0)
	goto B
dV:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 158
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bF
	k9 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(X)+21)) = uint8(k9)
	la = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = la
	m.StepsLeft = b - 1
	Fn6835(m, bD, X)
	a = m.M
	b = m.StepsLeft
	goto dW
dP:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		fX = 0
		goto C
	}
	goto dQ
dR:
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	fW = 1
	lf = m.G1
	if lf == fW {
		fX = fW
		goto C
	}
	goto dT
dU:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	f1 = c + 348
	lo = 16
	*(*uint16)(unsafe.Add(a, uint32(f1))) = uint16(lo)
	e = c
	A = f1
	B = c9
	C = da
	D = db
	i = d
	E = f
	x = g
	F = dc
	goto b
a8:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bI
	df = dd - av
	f4 = aw + 12
	if bI < df {
		goto dX
	}
dY:
	gb = 0
dZ:
	gc = gb
d0:
	gd = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	aC = gd
	bK = base.B2i32(gd == 0)
	aD = gc
	goto a9
D:
	ga = av + bJ - 1
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if lr != 95 {
		gb = bJ
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = ga
	gc = bJ
	goto d0
dX:
	aN = bI
	f5 = bI
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = av + aN
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[60]))))
	if lq&8 == 0 {
		goto d2
	}
	f8 = base.B2i32(f7 == 95)
	if f8&f5 != 0 {
		goto d3
	}
d4:
	f9 = aN + 1
	if df != f9 {
		aN = f9
		f5 = f8
		goto d1
	}
	bJ = df
	goto D
d2:
	if aN != 0 {
		bJ = aN
		goto D
	}
	goto dY
d3:
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6
	goto d4
ba:
	if bK != 0 {
		gp = av
		di = bK
		dj = de
		goto be
	}
	ge = 1
	if aC == av+aD-ge {
		goto d5
	}
	gf = 159
d6:
	Y = gf
	bL = au + 264
	bM = aC + ge
	goto bb
d5:
	gf = 160
	goto d6
bc:
	dg = 0
	lu = m.G1
	if lu == 2 {
		goto d7
	}
	dh = dg
d8:
	lB = m.G1
	if lB == 0 {
		goto d9
	}
	Z = dg
	gh = dg
ea:
	lC = m.G1
	if lC == 0 {
		goto eb
	}
ec:
	lF = m.G1
	gj = 0
	if base.B2i32(lF == gj)|base.B2i32(dh == gj) != 0 {
		goto ed
	}
ee:
	lH = m.G1
	if lH == 0 {
		goto ef
	}
E:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(dh == 1) != 0 {
		goto eg
	}
eh:
	lK = m.G1
	if lK == 0 {
		goto ei
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	lQ = m.G1
	if lQ == 1 {
		n = au
		o = Y
		p = aC
		q = bL
		r = aD
		s = aw
		t = bH
		u = bM
		v = 6
		goto a
	}
	gn = gm
	goto bd
G:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = gl
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + 4
	gm = 0
	goto F
d7:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	dh = lA
	goto d8
d9:
	m.StepsLeft = b - 1
	gg = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	Z = gg
	gh = base.B2i32(gg == 0)
	goto ea
eb:
	if gh == 0 {
		goto ej
	}
ek:
	gm = base.B2i32(Z != 0)
	goto F
ej:
	if 322 <= uint32(Y) {
		goto ec
	}
	if Y == 96 {
		goto E
	}
	if Y == 6 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aC
	gi = Y << 3
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+21)) = uint8(lD)
	lE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = lE
	m.StepsLeft = b - 1
	Fn6835(m, bL, Z)
	a = m.M
	b = m.StepsLeft
	goto ek
ed:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		gl = 0
		goto G
	}
	goto ee
ef:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	gk = 1
	lJ = m.G1
	if lJ == gk {
		gl = gk
		goto G
	}
	goto eh
ei:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	lS = 16
	*(*uint16)(unsafe.Add(a, uint32(au+348))) = uint16(lS)
	dk = au + 208
	lT = *(*int32)(unsafe.Add(a, uint32(dk)))
	gq = aD + lT
	*(*int32)(unsafe.Add(a, uint32(dk))) = gq
	e = au
	A = gq
	B = dk
	C = di
	D = aD
	i = aw
	E = bG
	x = bH
	F = dj
	goto b
bh:
	dm = l + 208
	bP = dl + 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = bP
	lV = base.B2i32(uint32(bN) <= uint32(bP))
	if uint32(bN) <= uint32(bP) {
		goto el
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	gt = lW
em:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(gt&255)+uint32(_consts[60]))))
	lY = *(*int32)(unsafe.Add(a, uint32(dm)))
	bQ = base.B2i32(int32(uint32(lX&64)>>6) == 0)
	ab = lY
	dn = dm
	do = lV
	goto bi
el:
	gt = 0
	goto em
bj:
	if bQ != 0 {
		gR = bQ
		ay = ab
		gS = dn
		dv = do
		dw = bO
		goto br
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bR
	gu = aa + 12
	l1 = *(*int32)(unsafe.Add(a, uint32(l+184)))
	dp = l1 - ab
	if bR < dp {
		goto en
	}
eo:
	gB = 0
ep:
	gC = gB
eq:
	gD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ax = gD
	bT = base.B2i32(gD == 0)
	aE = gC
	goto bk
H:
	gA = ab + bS - 1
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if l3 != 95 {
		gB = bS
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = gA
	gC = bS
	goto eq
en:
	gv = bR
	aQ = bR
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = ab + aQ
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	l2 = int32(*(*int8)(unsafe.Add(a, uint32(gx)+uint32(_consts[60]))))
	if 0 <= l2 {
		goto es
	}
	gy = base.B2i32(gx == 95)
	if gy&gv != 0 {
		goto et
	}
eu:
	gz = aQ + 1
	if dp != gz {
		gv = gy
		aQ = gz
		goto er
	}
	bS = dp
	goto H
es:
	if aQ != 0 {
		bS = aQ
		goto H
	}
	goto eo
et:
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw
	goto eu
bl:
	if bT != 0 {
		gO = ax
		gP = ab
		ds = bT
		dt = bO
		goto bp
	}
	gE = 1
	if ab+aE-gE == ax {
		goto ev
	}
	gF = 159
ew:
	ac = gF
	bU = l + 264
	bV = ax + gE
	goto bm
ev:
	gF = 160
	goto ew
bn:
	dq = 0
	l6 = m.G1
	if l6 == 2 {
		goto ex
	}
	dr = dq
ey:
	md = m.G1
	if md == 0 {
		goto ez
	}
	ad = dq
	gH = dq
eA:
	me = m.G1
	if me == 0 {
		goto eB
	}
eC:
	mh = m.G1
	gJ = 0
	if base.B2i32(mh == gJ)|base.B2i32(dr == gJ) != 0 {
		goto eD
	}
eE:
	mj = m.G1
	if mj == 0 {
		goto eF
	}
I:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(dr == 1) != 0 {
		goto eG
	}
eH:
	mm = m.G1
	if mm == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ms = m.G1
	if ms == 1 {
		n = l
		o = ax
		p = ac
		q = bU
		r = aE
		s = aa
		t = aP
		u = bV
		v = 7
		goto a
	}
	gN = gM
	goto bo
K:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = gL
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	gM = 0
	goto J
ex:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	dr = mc
	goto ey
ez:
	m.StepsLeft = b - 1
	gG = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ad = gG
	gH = base.B2i32(gG == 0)
	goto eA
eB:
	if gH == 0 {
		goto eJ
	}
eK:
	gM = base.B2i32(ad != 0)
	goto J
eJ:
	if 322 <= uint32(ac) {
		goto eC
	}
	if ac == 96 {
		goto I
	}
	if ac == 6 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ax
	gI = ac << 3
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(ad)+21)) = uint8(mf)
	mg = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = mg
	m.StepsLeft = b - 1
	Fn6835(m, bU, ad)
	a = m.M
	b = m.StepsLeft
	goto eK
eD:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		gL = 0
		goto K
	}
	goto eE
eF:
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	gK = 1
	ml = m.G1
	if ml == gK {
		gL = gK
		goto K
	}
	goto eH
eI:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	du = l + 208
	mu = *(*int32)(unsafe.Add(a, uint32(du)))
	gQ = aE + mu
	*(*int32)(unsafe.Add(a, uint32(du))) = gQ
	g1 = gQ
	dA = du
	dB = ds
	dC = aE
	dD = dt
	goto bw
bs:
	mw = *(*int32)(unsafe.Add(a, uint32(l+184)))
	if uint32(mw) <= uint32(ay) {
		dx = ay
		goto L
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if mx != 95 {
		dx = ay
		goto L
	}
	gT = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l+208))) = gT
	dx = gT
L:
	my = *(*int32)(unsafe.Add(a, uint32(l+204)))
	bW = l + 264
	bX = dx
	bY = my
	goto bt
bu:
	dy = 0
	mA = m.G1
	if mA == 2 {
		goto eL
	}
	dz = dy
eM:
	mH = m.G1
	if mH == 0 {
		goto eN
	}
	ae = dy
	gV = dy
eO:
	mI = m.G1
	if mI == 0 {
		goto eP
	}
	mL = m.G1
	gW = 0
	if base.B2i32(mL == gW)|base.B2i32(dz == gW) != 0 {
		goto eQ
	}
eR:
	mN = m.G1
	if mN == 0 {
		goto eS
	}
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(dz == 1) != 0 {
		goto eT
	}
eU:
	mQ = m.G1
	if mQ == 0 {
		goto eV
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	mW = m.G1
	if mW == 1 {
		n = l
		o = bW
		p = bX
		q = bY
		r = dv
		s = aa
		t = aP
		u = dw
		v = 8
		goto a
	}
	g0 = gZ
	goto bv
N:
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = gY
	mT = m.G2
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mV + 4
	gZ = 0
	goto M
eL:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 4
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	dz = mG
	goto eM
eN:
	m.StepsLeft = b - 1
	gU = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ae = gU
	gV = base.B2i32(gU == 0)
	goto eO
eP:
	if gV == 0 {
		goto eW
	}
eX:
	gZ = base.B2i32(ae != 0)
	goto M
eW:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 157
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bY
	mJ = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+21)) = uint8(mJ)
	mK = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = mK
	m.StepsLeft = b - 1
	Fn6835(m, bW, ae)
	a = m.M
	b = m.StepsLeft
	goto eX
eQ:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		gY = 0
		goto N
	}
	goto eR
eS:
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	gX = 1
	mP = m.G1
	if mP == gX {
		gY = gX
		goto N
	}
	goto eU
eV:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	g2 = l + 348
	mY = 32
	*(*uint16)(unsafe.Add(a, uint32(g2))) = uint16(mY)
	e = l
	A = g2
	B = dA
	C = dB
	D = dC
	i = aa
	E = aO
	x = aP
	F = dD
	goto b
bz:
	aT = g3
	goto bA
bB:
	m.StepsLeft = b - 1
	m1 = Fn6902(m, aR, aT)
	a = m.M
	b = m.StepsLeft
	m2 = m.G1
	if m2 == 1 {
		n = aR
		o = aT
		p = bZ
		q = b0
		r = b1
		s = aS
		t = dE
		u = b3
		v = 9
		goto a
	}
	dF = m1
	goto bC
bE:
	aW = g4
	goto bF
bG:
	m.StepsLeft = b - 1
	m6 = Fn6902(m, aU, aW)
	a = m.M
	b = m.StepsLeft
	m7 = m.G1
	if m7 == 1 {
		n = aU
		o = aW
		p = b4
		q = b5
		r = b6
		s = aV
		t = dG
		u = b8
		v = 10
		goto a
	}
	dH = m6
	goto bH
bI:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cb
	dK = b9 - ag
	g5 = H + 12
	if cb < dK {
		goto eY
	}
eZ:
	hc = 0
e0:
	hd = hc
e1:
	he = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aF = he
	cd = base.B2i32(he == 0)
	aG = hd
	goto bJ
O:
	hb = ag + cc - 1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	if nb != 95 {
		hc = cc
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = hb
	hd = cc
	goto e1
eY:
	aZ = cb
	g6 = cb
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = ag + aZ
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+uint32(_consts[60]))))
	if na&32 == 0 {
		goto e3
	}
	g9 = base.B2i32(g8 == 95)
	if g9&g6 != 0 {
		goto e4
	}
e5:
	ha = aZ + 1
	if dK != ha {
		aZ = ha
		g6 = g9
		goto e2
	}
	cc = dK
	goto O
e3:
	if aZ != 0 {
		cc = aZ
		goto O
	}
	goto eZ
e4:
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7
	goto e5
bK:
	if cd != 0 {
		hp = ag
		dN = cd
		dO = ca
		goto bO
	}
	hf = 1
	if aF == ag+aG-hf {
		goto e6
	}
	hg = 159
e7:
	ah = hg
	ce = af + 264
	cf = aF + hf
	goto bL
e6:
	hg = 160
	goto e7
bM:
	dL = 0
	ne = m.G1
	if ne == 2 {
		goto e8
	}
	dM = dL
e9:
	nl = m.G1
	if nl == 0 {
		goto fa
	}
	ai = dL
	hi = dL
fb:
	nm = m.G1
	if nm == 0 {
		goto fc
	}
fd:
	np = m.G1
	hk = 0
	if base.B2i32(np == hk)|base.B2i32(dM == hk) != 0 {
		goto fe
	}
ff:
	nr = m.G1
	if nr == 0 {
		goto fg
	}
P:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(dM == 1) != 0 {
		goto fh
	}
fi:
	nu = m.G1
	if nu == 0 {
		goto fj
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	nA = m.G1
	if nA == 1 {
		n = af
		o = ah
		p = aF
		q = ce
		r = aG
		s = H
		t = cf
		u = aY
		v = 11
		goto a
	}
	ho = hn
	goto bN
R:
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nw))) = hm
	nx = m.G2
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nx))) = nz + 4
	hn = 0
	goto Q
e8:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	dM = nk
	goto e9
fa:
	m.StepsLeft = b - 1
	hh = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ai = hh
	hi = base.B2i32(hh == 0)
	goto fb
fc:
	if hi == 0 {
		goto fk
	}
fl:
	hn = base.B2i32(ai != 0)
	goto Q
fk:
	if 322 <= uint32(ah) {
		goto fd
	}
	if ah == 96 {
		goto P
	}
	if ah == 6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aF
	hj = ah << 3
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(ai)+21)) = uint8(nn)
	no = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = no
	m.StepsLeft = b - 1
	Fn6835(m, ce, ai)
	a = m.M
	b = m.StepsLeft
	goto fl
fe:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		hm = 0
		goto R
	}
	goto ff
fg:
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hl = 1
	nt = m.G1
	if nt == hl {
		hm = hl
		goto R
	}
	goto fi
fj:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	dP = af + 208
	nC = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aG + nC
	cg = H + 11
	dQ = dP
	goto bQ
bR:
	m.StepsLeft = b - 1
	nE = Fn6902(m, af, cg)
	a = m.M
	b = m.StepsLeft
	nF = m.G1
	if nF == 1 {
		n = af
		o = cg
		p = dQ
		q = dN
		r = aG
		s = H
		t = dO
		u = aY
		v = 12
		goto a
	}
	hq = nE
	goto bS
bT:
	hr = *(*int32)(unsafe.Add(a, uint32(e+208)))
	hs = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aH = hr
	a0 = hs
	dR = base.B2i32(uint32(hs) <= uint32(hr))
	goto bU
bV:
	if dR != 0 {
		h = aH
		cl = a0
		goto e
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if nI != 46 {
		h = aH
		cl = a0
		goto e
	}
	ht = aH + 1
	if uint32(ht) < uint32(a0) {
		goto fm
	}
	hu = 0
fn:
	hv = 255
	hw = base.B2i32(uint32((hu&hv-48)&hv) < 10)
	hx = e + 208
	dS = *(*int32)(unsafe.Add(a, uint32(hx)))
	if hw == 0 {
		h = dS
		cl = hw
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(e+184)))
	dT = dS + 2
	ch = nK - dT
	dU = 0
	if ch <= dU {
		dV = dU
		goto S
	}
	ci = dU
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(dT+ci))))
	if uint32((nL-58)&255) < 246 {
		dV = ci
		goto S
	}
	hy = ci + 1
	if ch != hy {
		ci = hy
		goto fo
	}
	dV = ch
S:
	cj = dS
	ck = dV + dT
	dW = e + 264
	dX = hx
	hz = ch
	goto bW
fm:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	hu = nJ
	goto fn
bX:
	dY = 0
	nN = m.G1
	if nN == 2 {
		goto fp
	}
	dZ = dY
fq:
	nU = m.G1
	if nU == 0 {
		goto fr
	}
	aj = dY
	hB = dY
fs:
	nV = m.G1
	if nV == 0 {
		goto ft
	}
	nY = m.G1
	hC = 0
	if base.B2i32(nY == hC)|base.B2i32(dZ == hC) != 0 {
		goto fu
	}
fv:
	n0 = m.G1
	if n0 == 0 {
		goto fw
	}
	n1 = m.G1
	if base.B2i32(n1 == 0)|base.B2i32(dZ == 1) != 0 {
		goto fx
	}
fy:
	n3 = m.G1
	if n3 == 0 {
		goto fz
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	n9 = m.G1
	if n9 == 1 {
		n = e
		o = cj
		p = ck
		q = dW
		r = dX
		s = i
		t = x
		u = hz
		v = 13
		goto a
	}
	hG = hF
	goto bY
U:
	n4 = m.G2
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = hE
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 4
	hF = 0
	goto T
fp:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	dZ = nT
	goto fq
fr:
	m.StepsLeft = b - 1
	hA = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aj = hA
	hB = base.B2i32(hA == 0)
	goto fs
ft:
	if hB == 0 {
		goto fA
	}
fB:
	hF = base.B2i32(aj != 0)
	goto T
fA:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 156
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = cj
	nW = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+21)) = uint8(nW)
	nX = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = nX
	m.StepsLeft = b - 1
	Fn6835(m, dW, aj)
	a = m.M
	b = m.StepsLeft
	goto fB
fu:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	nZ = m.G1
	if nZ == 1 {
		hE = 0
		goto U
	}
	goto fv
fw:
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hD = 1
	n2 = m.G1
	if n2 == hD {
		hE = hD
		goto U
	}
	goto fy
fz:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	ob = *(*int32)(unsafe.Add(a, uint32(dX)))
	hH = ob
	goto b0
b1:
	d0 = 68
	if x == d0 {
		goto fC
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+184)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if og != 0 {
		goto f
	}
	if uint32(al) <= uint32(h) {
		goto f
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if oh != 114 {
		goto f
	}
	a2 = h + 1
	*(*int32)(unsafe.Add(a, uint32(e+208))) = a2
	hJ = 56
	if uint32(al) <= uint32(a2) {
		G = hJ
		I = a2
		am = al
		goto c
	}
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if oi != 105 {
		G = hJ
		I = a2
		am = al
		goto c
	}
	d1 = 57
	d2 = al
	d3 = 2
V:
	hM = d3 + h
	*(*int32)(unsafe.Add(a, uint32(e+208))) = hM
	G = d1
	I = hM
	am = d2
c:
	if uint32(am) <= uint32(I) {
		a4 = G
		a5 = i
		goto d
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if a3 == 0 {
		a4 = G
		a5 = i
		goto d
	}
	if a3 < 0 {
		goto g
	}
	if uint32((a3-97)&255) < 26 {
		goto g
	}
	if a3 == 95 {
		goto g
	}
	if 25 < uint32((a3-65)&255) {
		a4 = G
		a5 = i
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e+208))) = h
	hN = x
	goto b2
W:
	G = x
	I = h
	am = al
	goto c
X:
	d1 = hL
	d2 = hK
	d3 = 1
	goto V
fC:
	ak = *(*int32)(unsafe.Add(a, uint32(e+184)))
	if uint32(ak) <= uint32(h) {
		goto fD
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if od == 114 {
		goto fE
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if of != 105 {
		goto fF
	}
	hK = ak
	hL = 69
	goto X
fD:
	G = d0
	I = h
	am = ak
	goto c
fE:
	a1 = h + 1
	*(*int32)(unsafe.Add(a, uint32(e+208))) = a1
	hI = 70
	if uint32(ak) <= uint32(a1) {
		G = hI
		I = a1
		am = ak
		goto c
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if oe != 105 {
		G = hI
		I = a1
		am = ak
		goto c
	}
	d1 = 71
	d2 = ak
	d3 = 2
	goto V
fF:
	G = d0
	I = h
	am = ak
	goto c
f:
	if uint32(al) <= uint32(h) {
		goto W
	}
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if oj != 105 {
		goto W
	}
	hK = al
	hL = 55
	goto X
b3:
	m.G0 = a5 + 16
	m.StepsLeft = b
	return a4
}
func Fn7022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, iq, ir, is, it, iu, s, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, aK, eP, eQ int32
	var eR, ct, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, iR, iS, iT, iU, iV, iW, iX, e9, iY, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, d, g, aL, as, aN, Z int32
	var ar, aV, T, at, au, av, aw, ax, ay, az, aA, aB, aC, U, aD, aE int32
	var aF, iZ, bD, bj, i0, fo, bE, bk, i1, bF, i2, ad, ak, ai, al, am int32
	var an, cu, bl, aO, ao, aP, bb, bc, cv, bd, aW, aQ, cw, i3, fp, i4 int32
	var i5, i6, i7, i8, bm, af, ap, i9, fq, ja, fr, jb, jc, jd, je, cx int32
	var jf, jg, jh, ji, jj, jk, jl, cy, jm, fs, aR, ft, jn, jo, jp, jq int32
	var fu, jr, js, jt, fv, ju, jv, fw, jw, jx, jy, jz, jA, fx, jB, fy int32
	var jC, fz, bn, jD, jE, bG, jF, jG, jH, jI, jJ, jK, cz, jL, jM, jN int32
	var bH, cA, cB, jO, jP, jQ, jR, jS, jT, jU, jV, fA, fB, jW, jX, fC int32
	var jY, jZ, j0, j1, j2, j3, j4, cC, j5, j6, j7, fD, j8, aa, j9, fE int32
	var cD, bI, ka, cE, fF, fG, fH, be, fI, fJ, aG, bo, bJ, fK, fL, bK int32
	var kb, cF, cG, fM, kc, bL, kd, cH, bM, cI, cJ, bN, fN, fO, fP, fQ int32
	var bp, bO, bP, aX, aY, aZ, ke, cK, kf, bQ, bR, bS, bT, bU, kg, kh int32
	var bV, bW, cL, cM, cN, cO, cP, cQ, ki, kj, fR, fS, cR, a0, a1, aS int32
	var a2, a3, kk, fT, kl, bf, bX, km, kn, fU, ko, cS, cT, fV, kp, fW int32
	var bq, br, kq, fX, kr, cU, ks, kt, ku, kv, kw, kx, ky, cV, kz, fY int32
	var aT, fZ, kA, kB, kC, kD, f0, kE, kF, kG, f1, kH, kI, f2, kJ, kK int32
	var kL, kM, kN, f3, kO, cW, kP, f4, kQ, f5, f6, cX, kR, cY, f7, kS int32
	var cZ, kT, f8, c0, f9, ga, gb, c1, bY, bZ, kU, b0, kV, kW, kX, a4 int32
	var kY, c2, ac, kZ, k0, k1, k2, gc, k3, k4, gd, ge, c3, c4, c5, k5 int32
	var gf, gg, gh, gi, gj, gk, gl, c6, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, k6, gC, gD, gE, c7, gF, gG, gH, gI int32
	var gJ, c8, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var k7, gY, gZ, c9, da, db, dc, dd, de, bs, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, k8, k9, b1, b2, la, g0, lb, lc int32
	var ld, le, lf, b3, lg, lh, li, lj, dt, du, bt, g1, lk, ll, lm, ln int32
	var lo, lp, lq, g2, lr, ls, dv, dw, lt, g3, lu, lv, g4, lw, lx, ly int32
	var lz, lA, lB, lC, b4, lD, lE, lF, g5, lG, g6, lH, b5, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, lI, lJ, c, i, g7, h, a5, W, j, e, f, a6, g8 int32
	var k, l, n, aH, o, aI, p, g9, t, V, X, Y, lK, lL, lM, lN int32
	var a7, q, r, lO, lP, ha, lQ, lR, lS, dT, lT, dU, lU, lV, lW, bu int32
	var lX, dV, aj, lY, lZ, l5, dW, hb, hc, b6, hd, l6, l7, l8, aJ, aM int32
	var l9, ma, mb, mc, md, a8, me, he, b7, a9, mf, hf, mg, mh, mi, mj int32
	var hg, dX, mk, ml, bv, hh, mm, mn, mo, mp, mq, bg, mr, dY, ms, mt int32
	var mu, mv, mw, mx, my, dZ, mz, hi, aU, hj, mA, mB, mC, mD, hk, mE int32
	var mF, mG, hl, mH, mI, hm, mJ, mK, mL, mM, mN, hn, mO, ho, mP, hp int32
	var d0, mQ, d1, ae, mR, bw, hq, bh, hr, mS, d2, ag, mT, hs, mU, ht int32
	var mV, hu, hv, d3, b8, bx, mW, mX, mY, b9, ca, mZ, d4, m0, m1, m2 int32
	var m3, m4, m5, m6, d5, m7, hw, ba, hx, m8, hy, m9, na, nb, hz, nc int32
	var nd, ne, hA, nf, ng, hB, nh, ni, nj, nk, nl, nm, nn, bi, hC, d6 int32
	var aq, no, np, by, hD, nq, d7, ah, nr, hE, ns, hF, nt, d8, d9, ea int32
	var eb, ec, nu, hG, nv, cb, cc, nw, hH, nx, ny, nz, nA, nB, cd, nC int32
	var nD, nE, nF, ed, ee, bz, hI, nG, nH, nI, nJ, nK, nL, nM, hJ, nN int32
	var nO, ef, eg, nP, hK, nQ, nR, hL, nS, nT, nU, nV, nW, nX, nY, ce int32
	var nZ, n0, n1, hM, n2, hN, n3, hO, hP, eh, ei, ej, ek, el, n4, n5 int32
	var cf, cg, n6, hQ, n7, n8, n9, oa, ob, ch, oc, od, oe, of, em, en int32
	var bA, hR, og, oh, oi, oj, ok, ol, om, hS, on, oo, eo, ep, op, hT int32
	var oq, or, hU, os, ot, ou, ov, ow, ox, oy, ci, oz, oA, oB, hV, oC int32
	var hW, oD, hX, hY, eq, er, es, et, eu, oE, oF, cj, ck, oG, hZ, oH int32
	var oI, oJ, oK, oL, cl, oM, oN, oO, oP, ev, ew, bB, h0, oQ, oR, oS int32
	var oT, oU, oV, oW, h1, oX, oY, ex, ey, oZ, h2, o0, o1, h3, o2, o3 int32
	var o4, o5, o6, o7, o8, cm, o9, pa, pb, h4, pc, h5, pd, h6, ez, eA int32
	var eB, eC, eD, eE, pe, pf, cn, pg, h7, ph, pi, pj, pk, pl, co, pm int32
	var pn, po, pp, eF, eG, bC, h8, pq, pr, ps, pt, pu, pv, pw, h9, px int32
	var py, eH, eI, pz, ia, pA, pB, ib, pC, pD, pE, pF, pG, pH, pI, cp int32
	var pJ, pK, pL, ic, pM, id, pN, ie, ig, ih, ii, ij, ik, il, pO, pP int32
	var eJ, eK, pQ, im, pR, pS, pT, pU, pV, cq, pW, pX, pY, pZ, eL, eM int32
	var cr, in, p0, p1, p2, p3, p4, p5, p6, io, p7, p8, eN, eO, p9, ip int32
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, cs, qj, qk, ql, qm, qn, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, qo, qp, qq, qr, qs, qt, S, qu, qv, qw int32
	var qx int64
	_ = qa
	ab = 0
	iq = m.G1
	if iq == 2 {
		goto C
	}
	aK = l0
	eP = l1
	eQ = l2
	eR = l3
	ct = l4
	eS = ab
	eT = ab
	eU = ab
	eV = ab
	eW = ab
	eX = ab
	eY = ab
	eZ = ab
	e0 = ab
	e1 = ab
	e2 = ab
	e3 = ab
	e4 = ab
	e5 = ab
	e6 = ab
	e7 = ab
	e8 = ab
D:
	iR = m.G1
	if iR == 2 {
		goto E
	}
	e9 = ab
F:
	iY = m.G1
	if iY == 0 {
		goto G
	}
	fd = ct
	fe = eS
	ff = eT
	fg = eU
	fh = eX
	fi = eY
	fj = eZ
	fk = e1
	fl = e3
	fm = e5
	fn = e6
H:
	d = aK
	g = eP
	aL = eQ
	as = eR
	aN = fd
	Z = e9
	ar = fe
	aV = ff
	T = fg
	at = eV
	au = eW
	av = fh
	aw = fi
	ax = fj
	ay = e0
	az = fk
	aA = e2
	aB = fl
	aC = e4
	U = fm
	aD = fn
	aE = e7
	aF = e8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = m.G1
	if iZ == 0 {
		goto I
	}
	bD = aL
	bj = aV
J:
	i0 = m.G1
	if i0 == 0 {
		goto K
	}
	bE = bD
	bk = aN
L:
	i1 = m.G1
	if i1 == 0 {
		goto M
	}
	bF = bE
N:
	i2 = m.G1
	if i2 == 0 {
		goto O
	}
	ad = as
	ak = ay
	ai = az
	al = aA
	am = aE
	an = aF
P:
	cu = bF
	bl = bk
	aO = ar
	ao = bj
	aP = at
	bb = au
	bc = av
	cv = aw
	bd = ax
	aW = aB
	aQ = aC
	cw = aD
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = m.G1
	fp = 0
	if base.B2i32(i3 == fp)|base.B2i32(Z == fp) != 0 {
		goto R
	}
S:
	i5 = m.G1
	if i5 == 0 {
		goto T
	}
	bm = cu
	af = cv
	ap = cw
U:
	i9 = m.G1
	if bm != 0 {
		goto V
	}
	fq = 1
W:
	if fq != 0 {
		goto X
	}
Y:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(Z == 2) != 0 {
		goto Z
	}
	fy = bm
aa:
	jC = m.G1
	if jC != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 163
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	fz = af
ac:
	bn = fz
ad:
	jD = m.G1
	if jD == 0 {
		goto ae
	}
	bG = bl
af:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(Z == 3) != 0 {
		goto ag
	}
	aa = bb
ah:
	j9 = m.G1
	if j9 == 0 {
		goto ai
	}
	cD = bn
	bI = bc
aj:
	ka = m.G1
	if ka == 0 {
		goto ak
	}
	bV = cD
	bW = bG
	cL = aO
	cM = aP
	cN = bI
	cO = bd
	cP = aW
	cQ = aQ
al:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(Z == 4) != 0 {
		goto am
	}
an:
	fR = bV
	fS = bW
	cR = cL
	a0 = cM
	a1 = cN
	aS = cO
	a2 = cP
	a3 = cQ
ao:
	kk = m.G1
	if kk == 0 {
		goto ap
	}
	bf = fR
	bX = fS
aq:
	km = m.G1
	if km == 0 {
		goto ar
	}
	bq = bX
	br = cR
as:
	kq = m.G1
	if bq != 0 {
		goto at
	}
	fX = 1
au:
	if fX != 0 {
		goto av
	}
	f4 = bf
aw:
	kQ = m.G1
	if kQ == 0 {
		goto ax
	}
	gb = f4
ay:
	c1 = gb
	bY = bq
	bZ = br
k:
	kU = m.G1
	if kU == 0 {
		goto az
	}
	b0 = c1
aA:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(Z == 6) != 0 {
		goto aB
	}
	a4 = bZ
aC:
	kY = m.G1
	if kY == 0 {
		goto aD
	}
	c3 = b0
	c4 = bY
	c5 = ao
aE:
	k5 = m.G1
	if k5 == 0 {
		gD = d
		gE = g
		c7 = c3
		gF = ad
		gG = c4
		gH = Z
		gI = a4
		gJ = c5
		c8 = T
		gK = a0
		gL = aa
		gM = a1
		gN = af
		gO = aS
		gP = ak
		gQ = ai
		gR = al
		gS = a2
		gT = a3
		gU = U
		gV = ap
		gW = am
		gX = an
		goto aF
	}
	gf = d
	gg = g
	gh = c3
	gi = ad
	gj = c4
	gk = Z
	gl = a4
	c6 = c5
	gm = T
	gn = a0
	gp = aa
	gq = a1
	gr = af
	gs = aS
	gt = ak
	gu = ai
	gv = al
	gw = a2
	gx = a3
	gy = U
	gz = ap
	gA = am
	gB = an
aG:
	k6 = m.G1
	if k6 != 0 {
		goto aH
	}
	gC = c6
aI:
	gD = gf
	gE = gg
	c7 = gC
	gF = gi
	gG = gj
	gH = gk
	gI = gl
	gJ = c6
	c8 = gm
	gK = gn
	gL = gp
	gM = gq
	gN = gr
	gO = gs
	gP = gt
	gQ = gu
	gR = gv
	gS = gw
	gT = gx
	gU = gy
	gV = gz
	gW = gA
	gX = gB
aF:
	k7 = m.G1
	if k7 == 0 {
		goto aJ
	}
	gY = gD
	gZ = gE
	c9 = c7
	da = gF
	db = gG
	dc = gH
	dd = gI
	de = gJ
	bs = c8
	df = gK
	dg = gL
	dh = gM
	di = gN
	dj = gO
	dk = gP
	dl = gQ
	dm = gR
	dn = gS
	do = gT
	dp = gU
	dq = gV
	dr = gW
	ds = gX
aK:
	k8 = m.G1
	if k8 == 0 {
		goto aL
	}
	b1 = gY
	b2 = gZ
aM:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(dc == 7) != 0 {
		goto aN
	}
	g6 = b1
aO:
	lH = m.G1
	if lH == 0 {
		goto aP
	}
	b5 = g6
	dx = b2
	dy = c9
	dz = da
	dA = db
	dB = dc
	dC = dd
	dD = de
	dE = bs
	dF = df
	dG = dg
	dH = dh
	dI = di
	dJ = dj
	dK = dk
	dL = dl
	dM = dm
	dN = dn
	dO = do
	dP = dp
	dQ = dq
	dR = dr
	dS = ds
aQ:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(dB == 8) != 0 {
		goto aR
	}
aS:
	c = b5
	i = dx
	g7 = dy
	h = dz
	a5 = dA
	W = dB
	j = dC
	e = dD
	f = dE
	a6 = dF
	g8 = dG
	k = dH
	l = dI
	n = dJ
	aH = dK
	o = dL
	aI = dM
	p = dN
	g9 = dO
	t = dP
	V = dQ
	X = dR
	Y = dS
aT:
	lK = m.G1
	if lK == 0 {
		goto aU
	}
	a7 = g7
	q = g8
	r = g9
aV:
	lO = m.G1
	if lO == 0 {
		goto aW
	}
aX:
	lP = m.G1
	if e != 0 {
		goto aY
	}
	ha = 1
aZ:
	if ha != 0 {
		goto a0
	}
	dU = a7
a1:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(W == 10) != 0 {
		goto a2
	}
	bu = a5
a3:
	lX = m.G1
	if lX == 0 {
		goto a4
	}
	b6 = dU
	hd = bu
a5:
	l6 = m.G1
	if l6 == 0 {
		goto a6
	}
	aJ = hd
	aM = a6
a7:
	l9 = m.G1
	if base.B2i32(l9 == 0)|base.B2i32(W == 11) != 0 {
		goto a8
	}
a9:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(W == 12) != 0 {
		goto ba
	}
	a8 = aH
bb:
	me = m.G1
	if me == 0 {
		goto bc
	}
	b7 = b6
	a9 = aI
bd:
	mf = m.G1
	if a9 != 0 {
		goto be
	}
	hf = 1
bf:
	if hf != 0 {
		goto bg
	}
	dX = b7
bh:
	mk = m.G1
	ml = m.G1
	if ml != 0 {
		goto bi
	}
	bv = base.B2i32(dX != 15)
bj:
	if bv != 0 {
		goto bk
	}
	hh = 1
bl:
	if hh != 0 {
		goto bm
	}
bn:
	mp = m.G1
	if mp == 0 {
		goto bo
	}
	bg = bv
bp:
	mr = m.G1
	if base.B2i32(mr == 0)|base.B2i32(W == 15) != 0 {
		goto bq
	}
	ho = a9
br:
	mP = m.G1
	if mP == 0 {
		goto bs
	}
bt:
	hp = bg
	d0 = ho
bu:
	mQ = m.G1
	if mQ == 0 {
		goto bv
	}
	hu = hp
	hv = aJ
	d3 = aM
	b8 = a8
	bx = d0
bw:
	mW = m.G1
	if mW == 0 {
		goto bx
	}
	b9 = hu
	ca = hv
by:
	mZ = m.G1
	if base.B2i32(mZ == 0)|base.B2i32(W == 16) != 0 {
		goto bz
	}
bA:
	nn = m.G1
	if nn == 0 {
		goto bB
	}
	d8 = b9
	d9 = ca
	ea = d3
	eb = b8
	ec = bx
bC:
	nu = m.G1
	if nu == 0 {
		goto bD
	}
	cb = c
	cc = i
bE:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(W == 17) != 0 {
		goto bF
	}
	hN = cb
bG:
	n3 = m.G1
	if n3 == 0 {
		goto bH
	}
	hO = hN
	hP = cc
	eh = d8
	ei = d9
	ej = ea
	ek = eb
	el = ec
bI:
	n4 = m.G1
	if n4 == 0 {
		goto bJ
	}
	cf = hO
	cg = hP
bK:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(W == 18) != 0 {
		goto bL
	}
	hW = cf
bM:
	oD = m.G1
	if oD == 0 {
		goto bN
	}
	hX = hW
	hY = cg
	eq = eh
	er = ei
	es = ej
	et = ek
	eu = el
bO:
	oE = m.G1
	if oE == 0 {
		goto bP
	}
	cj = hX
	ck = hY
bQ:
	oG = m.G1
	if base.B2i32(oG == 0)|base.B2i32(W == 19) != 0 {
		goto bR
	}
	h5 = cj
bS:
	pd = m.G1
	if pd == 0 {
		goto bT
	}
	h6 = h5
	ez = ck
	eA = eq
	eB = er
	eC = es
	eD = et
	eE = eu
bU:
	pe = m.G1
	if pe == 0 {
		goto bV
	}
	cn = h6
bW:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(W == 20) != 0 {
		goto bX
	}
	id = cn
bY:
	pN = m.G1
	if pN == 0 {
		goto bZ
	}
	ie = id
	ig = ez
	ih = eA
	ii = eB
	ij = eC
	ik = eD
	il = eE
b0:
	pO = m.G1
	if pO == 0 {
		goto b1
	}
	eJ = ie
	eK = ig
b2:
	pQ = m.G1
	if base.B2i32(pQ == 0)|base.B2i32(W == 21) != 0 {
		goto b3
	}
b4:
	qn = m.G1
	if qn == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 88
	iu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(s)))
	iw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(s)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(s)+20))
	iA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	iB = *(*int32)(unsafe.Add(a, uint32(s)+28))
	iC = *(*int32)(unsafe.Add(a, uint32(s)+32))
	iD = *(*int32)(unsafe.Add(a, uint32(s)+36))
	iE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	iF = *(*int32)(unsafe.Add(a, uint32(s)+44))
	iG = *(*int32)(unsafe.Add(a, uint32(s)+48))
	iH = *(*int32)(unsafe.Add(a, uint32(s)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(s)+56))
	iJ = *(*int32)(unsafe.Add(a, uint32(s)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(s)+64))
	iL = *(*int32)(unsafe.Add(a, uint32(s)+68))
	iM = *(*int32)(unsafe.Add(a, uint32(s)+72))
	iN = *(*int32)(unsafe.Add(a, uint32(s)+76))
	iO = *(*int32)(unsafe.Add(a, uint32(s)+80))
	iP = *(*int32)(unsafe.Add(a, uint32(s)+84))
	iQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = iv
	eP = iQ
	eQ = iw
	eR = ix
	ct = iy
	eS = iB
	eT = iz
	eU = iA
	eV = iC
	eW = iD
	eX = iE
	eY = iF
	eZ = iG
	e0 = iI
	e1 = iH
	e2 = iJ
	e3 = iK
	e4 = iL
	e5 = iM
	e6 = iN
	e7 = iO
	e8 = iP
	goto D
a:
	qo = m.G2
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = R
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs + 4
	qt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(qt)))
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(S)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(S)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(S)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(S)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(S)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = Q
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 88
	m.StepsLeft = b
	return 0
E:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	e9 = iX
	goto F
G:
	fa = m.G0
	fb = fa - 96
	m.G0 = fb
	fc = ct + 1
	fd = fc
	fe = aK + 200
	ff = fa
	fg = fb
	fh = aK + 192
	fi = aK + 208
	fj = fc & 65535
	fk = aK + 204
	fl = aK + 196
	fm = aK + 264
	fn = aK + 188
	goto H
I:
	bD = base.B2i32(aL == 0)
	bj = aL
	goto J
K:
	if bD != 0 {
		c = d
		i = g
		g7 = bD
		h = as
		a5 = aN
		W = Z
		j = ar
		e = bj
		f = T
		a6 = at
		g8 = au
		k = av
		l = aw
		n = ax
		aH = ay
		o = az
		aI = aA
		p = aB
		g9 = aC
		t = U
		V = aD
		X = aE
		Y = aF
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = fo
	bk = base.B2i32(fo == 132)
	goto L
M:
	if bk != 0 {
		b5 = d
		dx = g
		dy = bE
		dz = as
		dA = bk
		dB = Z
		dC = ar
		dD = bj
		dE = T
		dF = at
		dG = au
		dH = av
		dI = aw
		dJ = ax
		dK = ay
		dL = az
		dM = aA
		dN = aB
		dO = aC
		dP = U
		dQ = aD
		dR = aE
		dS = aF
		goto aQ
	}
	bF = base.B2i32(bE != 52)
	goto N
O:
	if bF != 0 {
		gf = d
		gg = g
		gh = bF
		gi = as
		gj = bk
		gk = Z
		gl = ar
		c6 = bj
		gm = T
		gn = at
		gp = au
		gq = av
		gr = aw
		gs = ax
		gt = ay
		gu = az
		gv = aA
		gw = aB
		gx = aC
		gy = U
		gz = aD
		gA = aE
		gB = aF
		goto aG
	}
	ad = d + 192
	ak = d + 200
	ai = d + 196
	al = d + 316
	am = d + 276
	an = d + 188
	goto P
R:
	m.StepsLeft = b - 1
	Fn6873(m, d)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		u = d
		v = g
		w = cu
		x = ad
		y = bl
		z = aO
		A = ao
		B = T
		C = aP
		D = bb
		E = bc
		F = cv
		G = bd
		H = ak
		I = ai
		J = al
		K = aW
		L = aQ
		N = U
		O = cw
		P = am
		Q = an
		R = 0
		goto a
	}
	goto S
T:
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	i7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	bm = base.B2i32(i8 != 65)
	af = i6
	ap = i7
	goto U
V:
	fq = i9
	goto W
X:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(Z == 1) != 0 {
		goto b6
	}
b7:
	jc = m.G1
	if jc == 0 {
		goto b8
	}
	goto Y
b6:
	m.StepsLeft = b - 1
	Fn6873(m, d)
	a = m.M
	b = m.StepsLeft
	fr = 1
	jb = m.G1
	if jb == fr {
		u = d
		v = g
		w = bm
		x = ad
		y = bl
		z = aO
		A = ao
		B = T
		C = aP
		D = bb
		E = bc
		F = af
		G = bd
		H = ak
		I = ai
		J = al
		K = aW
		L = aQ
		N = U
		O = ap
		P = am
		Q = an
		R = fr
		goto a
	}
	goto b7
b8:
	jd = *(*int32)(unsafe.Add(a, uint32(ad)))
	bn = jd
	goto ad
Z:
	cx = 0
	jf = m.G1
	if jf == 2 {
		goto b9
	}
	cy = cx
ca:
	jm = m.G1
	if jm == 0 {
		goto cb
	}
	aR = cx
	ft = cx
cc:
	jn = m.G1
	if jn == 0 {
		goto cd
	}
	jq = m.G1
	fu = 0
	if base.B2i32(jq == fu)|base.B2i32(cy == fu) != 0 {
		goto ce
	}
cf:
	js = m.G1
	if js == 0 {
		goto cg
	}
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(cy == 1) != 0 {
		goto ch
	}
ci:
	jv = m.G1
	if jv == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jB = m.G1
	if jB == 1 {
		u = d
		v = g
		w = bm
		x = ad
		y = bl
		z = aO
		A = ao
		B = T
		C = aP
		D = bb
		E = bc
		F = af
		G = bd
		H = ak
		I = ai
		J = al
		K = aW
		L = aQ
		N = U
		O = ap
		P = am
		Q = an
		R = 2
		goto a
	}
	fy = fx
	goto aa
m:
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = fw
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 4
	fx = 0
	goto l
b9:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	cy = jl
	goto ca
cb:
	m.StepsLeft = b - 1
	fs = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aR = fs
	ft = base.B2i32(fs == 0)
	goto cc
cd:
	if ft == 0 {
		goto ck
	}
cl:
	fx = base.B2i32(aR != 0)
	goto l
ck:
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 237
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = af
	jo = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(aR)+21)) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = jp
	m.StepsLeft = b - 1
	Fn6835(m, U, aR)
	a = m.M
	b = m.StepsLeft
	goto cl
ce:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		fw = 0
		goto m
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	fv = 1
	ju = m.G1
	if ju == fv {
		fw = fv
		goto m
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fz = fy
	goto ac
ae:
	jE = *(*int32)(unsafe.Add(a, uint32(ai)))
	bG = jE - bn
	goto af
ag:
	jG = m.G1
	if jG == 2 {
		goto cm
	}
	bH = al
	cA = bn
	cB = bG
cn:
	jO = m.G1
	jP = m.G1
	if jP == 2 {
		goto co
	}
	fA = 0
cp:
	if base.B2i32(jO == 0)|base.B2i32(fA == 0) != 0 {
		goto cq
	}
	fC = bH
cr:
	jY = m.G1
	if jY == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j8 = m.G1
	if j8 == 1 {
		u = d
		v = g
		w = bn
		x = ad
		y = bG
		z = aO
		A = ao
		B = T
		C = aP
		D = bb
		E = bc
		F = af
		G = bd
		H = ak
		I = ai
		J = al
		K = aW
		L = aQ
		N = U
		O = ap
		P = am
		Q = an
		R = 3
		goto a
	}
	aa = fD
	goto ah
cm:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 12
	jK = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(jK)))
	jL = *(*int32)(unsafe.Add(a, uint32(cz)))
	jM = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	bH = jL
	cA = jM
	cB = jN
	goto cn
ct:
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = fB
	j1 = m.G2
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j3 + 4
	j4 = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = bH
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cB
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 12
	fD = 0
	goto n
co:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	fA = jV
	goto cp
cq:
	fB = 0
	m.StepsLeft = b - 1
	jW = Fn6815(m, bH, cA, cB, fB)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		goto ct
	}
	fC = jW
	goto cr
cs:
	fD = fC
	goto n
ai:
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	cD = base.B2i32(fE == 0)
	bI = fE
	goto aj
ak:
	if cD != 0 {
		bQ = aO
		bR = aP
		bS = bI
		bT = aW
		bU = aQ
		goto d
	}
	cE = 16
	fF = 73244475
	fG = (aa ^ int32(uint32(aa)>>(uint(cE)%32))) * fF
	fH = (fG ^ int32(uint32(fG)>>(uint(cE)%32))) * fF
	be = fH ^ int32(uint32(fH)>>(uint(cE)%32))
	fI = aO
	fJ = aP
	aG = bI
	bo = 0
	bJ = aQ
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = 8
	fL = *(*int32)(unsafe.Add(a, uint32(aG+fK)))
	if uint32(fL) <= uint32(fK) {
		goto cv
	}
	cH = fL - 1
	bM = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cI = be
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = cI & cH
	bN = *(*int32)(unsafe.Add(a, uint32(cJ*24+bM)))
	if bN == 0 {
		aX = cJ
		aY = bM
		aZ = bN
		goto c
	}
	fN = base.B2i32(aa == bN)
	if aa == bN {
		fQ = cH
		bp = cJ
		bO = bM
		bP = fN
		goto o
	}
	fO = cI + 1
	fP = (be ^ fO) & cH
	if fP != 0 {
		cI = fO
		goto cw
	}
	aX = fP
	aY = bM
	aZ = fN
c:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aG+30))))
	if ke != 0 {
		bQ = aX
		bR = aY
		bS = aG
		bT = be
		bU = aZ
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cK != 0 {
		fI = aX
		fJ = aY
		aG = cK
		bo = bo + 1
		bJ = aZ
		goto cu
	}
	bQ = aX
	bR = aY
	bS = cK
	bT = be
	bU = aZ
d:
	kg = *(*int32)(unsafe.Add(a, uint32(ai)))
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	bV = kh
	bW = kg
	cL = bQ
	cM = bR
	cN = bS
	cO = 0
	cP = bT
	cQ = bU
	goto al
cx:
	kf = base.B2i32(bo != -1)
	if bo != -1 {
		fR = kf
		fS = fQ
		cR = bp
		a0 = bO
		a1 = aG
		aS = bo
		a2 = be
		a3 = bP
		goto ao
	}
	bQ = bp
	bR = bO
	bS = aG
	bT = be
	bU = bP
	goto d
o:
	if bp != -1 {
		goto cx
	}
	aX = bp
	aY = bO
	aZ = bP
	goto c
cv:
	bK = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if bK == 0 {
		aX = fI
		aY = fJ
		aZ = bJ
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cF = kb
	cG = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cF)))
	kc = base.B2i32(aa == fM)
	if aa == fM {
		fQ = bK
		bp = cG
		bO = kc
		bP = bJ
		goto o
	}
	bL = cG + 1
	kd = base.B2i32(bL != bK)
	if bL != bK {
		cF = cF + 24
		cG = bL
		goto cy
	}
	aX = bL
	aY = kd
	aZ = bJ
	goto c
am:
	m.StepsLeft = b - 1
	Fn6865(m, d, aa, bV, bW, 0)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		u = d
		v = g
		w = bV
		x = ad
		y = bW
		z = cL
		A = ao
		B = T
		C = cM
		D = aa
		E = cN
		F = af
		G = cO
		H = ak
		I = ai
		J = al
		K = cP
		L = cQ
		N = U
		O = ap
		P = am
		Q = an
		R = 4
		goto a
	}
	goto an
ap:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	bf = fT
	bX = base.B2i32(kl == 95)
	goto aq
ar:
	if bX != 0 {
		c1 = bf
		bY = bX
		bZ = cR
		goto k
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ai)))
	fU = *(*int32)(unsafe.Add(a, uint32(g)))
	if fU == 0 {
		goto cz
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cS = ko
	cT = fU - 1
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cS)))
	kp = base.B2i32(fV == aa)
	if fV == aa {
		goto cB
	}
	if cT != 0 {
		cS = cS + 4
		cT = cT - 1
		goto cA
	}
cB:
	fW = kp
cC:
	bq = base.B2i32(fW == 0)
	br = kn
	goto as
cz:
	fW = 0
	goto cC
at:
	fX = kq
	goto au
av:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(Z == 5) != 0 {
		goto cD
	}
	cW = bf
cE:
	kP = m.G1
	if kP == 0 {
		c1 = cW
		bY = bq
		bZ = br
		goto k
	}
	f4 = cW
	goto aw
cD:
	cU = 0
	ks = m.G1
	if ks == 2 {
		goto cF
	}
	cV = cU
cG:
	kz = m.G1
	if kz == 0 {
		goto cH
	}
	aT = cU
	fZ = cU
cI:
	kA = m.G1
	if kA == 0 {
		goto cJ
	}
	kD = m.G1
	f0 = 0
	if base.B2i32(kD == f0)|base.B2i32(cV == f0) != 0 {
		goto cK
	}
cL:
	kF = m.G1
	if kF == 0 {
		goto cM
	}
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(cV == 1) != 0 {
		goto cN
	}
cO:
	kI = m.G1
	if kI == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kO = m.G1
	if kO == 1 {
		u = d
		v = g
		w = bf
		x = ad
		y = bq
		z = br
		A = ao
		B = T
		C = a0
		D = aa
		E = a1
		F = af
		G = aS
		H = ak
		I = ai
		J = al
		K = a2
		L = a3
		N = U
		O = ap
		P = am
		Q = an
		R = 5
		goto a
	}
	cW = f3
	goto cE
q:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = f2
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	f3 = 0
	goto p
cF:
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv - 4
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	cV = ky
	goto cG
cH:
	m.StepsLeft = b - 1
	fY = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aT = fY
	fZ = base.B2i32(fY == 0)
	goto cI
cJ:
	if fZ == 0 {
		goto cQ
	}
cR:
	f3 = base.B2i32(aT != 0)
	goto p
cQ:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 219
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bf
	kB = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(aT)+21)) = uint8(kB)
	kC = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = kC
	m.StepsLeft = b - 1
	Fn6835(m, U, aT)
	a = m.M
	b = m.StepsLeft
	goto cR
cK:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		f2 = 0
		goto q
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	f1 = 1
	kH = m.G1
	if kH == f1 {
		f2 = f1
		goto q
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	f6 = g + 4
	cX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if uint32(f5) < uint32(cX) {
		goto cS
	}
	if cX != 0 {
		goto cT
	}
	cY = 8
cU:
	*(*int32)(unsafe.Add(a, uint32(f6))) = cY
	f7 = g + 8
	kS = *(*int32)(unsafe.Add(a, uint32(f7)))
	m.StepsLeft = b - 1
	cZ = Fn7303(m, kS, cY<<2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f7))) = cZ
	if cZ == 0 {
		goto cV
	}
	kT = *(*int32)(unsafe.Add(a, uint32(g)))
	f8 = cZ
	c0 = kT
cW:
	f9 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0 + f9
	*(*int32)(unsafe.Add(a, uint32(f8+c0<<2))) = aa
	ga = f9
cX:
	gb = ga
	goto ay
cS:
	kR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	f8 = kR
	c0 = f5
	goto cW
cT:
	cY = cX << 1
	goto cU
cV:
	ga = 0
	goto cX
az:
	qx = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(T)+88)) = qx
	b0 = T + 88
	goto aA
aB:
	m.StepsLeft = b - 1
	kW = Fn7028(m, d, b0, aa, aS)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		u = d
		v = g
		w = b0
		x = ad
		y = bY
		z = bZ
		A = ao
		B = T
		C = a0
		D = aa
		E = a1
		F = af
		G = aS
		H = ak
		I = ai
		J = al
		K = a2
		L = a3
		N = U
		O = ap
		P = am
		Q = an
		R = 6
		goto a
	}
	a4 = kW
	goto aC
aD:
	c2 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	m.StepsLeft = b - 1
	ac = Fn7300(m, c2)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto e
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac-4))))
	if kZ&3 == 0 {
		goto e
	}
	if c2 == 0 {
		goto e
	}
	base.MemoryFill(m, ac, int32(0), c2)
e:
	k0 = base.B2i32(ac == 0)
	if ac == 0 {
		gY = d
		gZ = g
		c9 = ac
		da = ad
		db = k0
		dc = Z
		dd = a4
		de = ao
		bs = T
		df = a0
		dg = aa
		dh = a1
		di = af
		dj = aS
		dk = ak
		dl = ai
		dm = al
		dn = a2
		do = a3
		dp = U
		dq = ap
		dr = am
		ds = an
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = ao
	k1 = 23
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(k1)
	k2 = *(*int32)(unsafe.Add(a, uint32(d)))
	gc = k2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gc
	k3 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = k4
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(ak)))
	ge = base.B2i32(gd == 52)
	if gd == 52 {
		cu = ac
		bl = ge
		aO = a4
		ao = ac
		aP = a0
		bb = aa
		bc = a1
		cv = af
		bd = aS
		aW = a2
		aQ = a3
		cw = ap
		goto Q
	}
	c3 = ac
	c4 = ge
	c5 = ac
	goto aE
aH:
	gC = gh
	goto aI
aJ:
	m.G0 = c8 + 96
	m.StepsLeft = b
	return c7
aL:
	*(*int32)(unsafe.Add(a, uint32(bs)+80)) = 32
	k9 = *(*int32)(unsafe.Add(a, _consts[77]))
	b1 = k9
	b2 = bs + 80
	goto aM
aN:
	g0 = 0
	lb = m.G1
	if lb == 2 {
		goto cY
	}
	dt = b1
	du = 16944681
	bt = b2
	g1 = g0
cZ:
	lk = m.G1
	if lk == 2 {
		goto c0
	}
	g2 = g0
c1:
	lr = m.G1
	if lr == 0 {
		goto c2
	}
	dw = g1
c3:
	lt = m.G1
	g3 = 0
	if base.B2i32(lt == g3)|base.B2i32(g2 == g3) != 0 {
		goto c4
	}
	g4 = bt
c5:
	lw = m.G1
	if lw == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	lG = m.G1
	if lG == 1 {
		u = b1
		v = b2
		w = c9
		x = da
		y = db
		z = dd
		A = de
		B = bs
		C = df
		D = dg
		E = dh
		F = di
		G = dj
		H = dk
		I = dl
		J = dm
		K = dn
		L = do
		N = dp
		O = dq
		P = dr
		Q = ds
		R = 7
		goto a
	}
	g6 = g5
	goto aO
cY:
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le - 16
	lf = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(lf)))
	lg = *(*int32)(unsafe.Add(a, uint32(b3)))
	lh = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	li = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	dt = lg
	du = lh
	bt = li
	g1 = lj
	goto cZ
c7:
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = 0
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB + 4
	lC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dt
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = dw
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF + 16
	g5 = 0
	goto r
c0:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 4
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	g2 = lq
	goto c1
c2:
	ls = m.G0
	dv = ls - 16
	m.G0 = dv
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = bt
	dw = dv
	goto c3
c4:
	m.StepsLeft = b - 1
	lu = Fn7123(m, dt, du, bt)
	a = m.M
	b = m.StepsLeft
	lv = m.G1
	if lv == 1 {
		goto c7
	}
	g4 = lu
	goto c5
c6:
	m.G0 = dw + 16
	g5 = g4
	goto r
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn6873(m, b5)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		u = b5
		v = dx
		w = dy
		x = dz
		y = dA
		z = dC
		A = dD
		B = dE
		C = dF
		D = dG
		E = dH
		F = dI
		G = dJ
		H = dK
		I = dL
		J = dM
		K = dN
		L = dO
		N = dP
		O = dQ
		P = dR
		Q = dS
		R = 8
		goto a
	}
	goto aS
aU:
	lL = *(*int32)(unsafe.Add(a, uint32(p)))
	lM = *(*int32)(unsafe.Add(a, uint32(k)))
	lN = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = lN - 22
	q = lL
	r = lM
	goto aV
aW:
	switch a7 {
	case 0, 5, 7, 11, 13, 18, 32, 33, 34, 35, 42, 43, 46, 47, 48, 49, 61, 67, 74, 76, 85, 86, 87, 99, 105, 106, 107, 108, 109, 117, 125, 128, 131, 132, 133, 135:
	default:
		hu = a7
		hv = a5
		d3 = a6
		b8 = aH
		bx = aI
		goto bw
	case 101, 102:
		b6 = a7
		hd = a5
		goto a5
	}
	goto aX
aY:
	ha = lP
	goto aZ
a0:
	lQ = m.G1
	if base.B2i32(lQ == 0)|base.B2i32(W == 9) != 0 {
		goto c8
	}
	dT = a7
c9:
	lT = m.G1
	if lT == 0 {
		d = c
		g = i
		aL = dT
		as = h
		aN = a5
		Z = W
		ar = j
		aV = e
		T = f
		at = a6
		au = q
		av = k
		aw = l
		ax = n
		ay = aH
		az = o
		aA = aI
		aB = p
		aC = r
		U = t
		aD = V
		aE = X
		aF = Y
		goto b
	}
	dU = dT
	goto a1
c8:
	m.StepsLeft = b - 1
	lR = Fn7021(m, c, i, h, n)
	a = m.M
	b = m.StepsLeft
	lS = m.G1
	if lS == 1 {
		u = c
		v = i
		w = a7
		x = h
		y = a5
		z = j
		A = e
		B = f
		C = a6
		D = q
		E = k
		F = l
		G = n
		H = aH
		I = o
		J = aI
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 9
		goto a
	}
	dT = lR
	goto c9
a2:
	m.StepsLeft = b - 1
	lV = Fn7021(m, c, i, 227, n)
	a = m.M
	b = m.StepsLeft
	lW = m.G1
	if lW == 1 {
		u = c
		v = i
		w = dU
		x = h
		y = a5
		z = j
		A = e
		B = f
		C = a6
		D = q
		E = k
		F = l
		G = n
		H = aH
		I = o
		J = aI
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 10
		goto a
	}
	bu = lV
	goto a3
a4:
	dV = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	m.StepsLeft = b - 1
	aj = Fn7300(m, dV)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto f
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aj-4))))
	if lY&3 == 0 {
		goto f
	}
	if dV == 0 {
		goto f
	}
	base.MemoryFill(m, aj, int32(0), dV)
f:
	if aj == 0 {
		d8 = aj
		d9 = bu
		ea = a6
		eb = aH
		ec = aI
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = e
	lZ = 3
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(lZ)
	l5 = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = l5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	hb = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	hc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(aj)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = hb
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = dW
	d = c
	g = i
	aL = aj
	as = h
	aN = hb
	Z = W
	ar = j
	aV = hc
	T = f
	at = dW
	au = q
	av = k
	aw = l
	ax = n
	ay = aH
	az = o
	aA = aI
	aB = p
	aC = r
	U = t
	aD = V
	aE = X
	aF = Y
	goto b
a6:
	l7 = *(*int32)(unsafe.Add(a, uint32(l)))
	l8 = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = l8
	aM = l7
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		u = c
		v = i
		w = b6
		x = h
		y = aJ
		z = j
		A = e
		B = f
		C = aM
		D = q
		E = k
		F = l
		G = n
		H = aH
		I = o
		J = aI
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 11
		goto a
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	mc = Fn6974(m, c, i, 0, 225, n)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		u = c
		v = i
		w = b6
		x = h
		y = aJ
		z = j
		A = e
		B = f
		C = aM
		D = q
		E = k
		F = l
		G = n
		H = aH
		I = o
		J = aI
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 12
		goto a
	}
	a8 = mc
	goto bb
bc:
	he = *(*int32)(unsafe.Add(a, uint32(j)))
	b7 = he
	a9 = base.B2i32(he != 14)
	goto bd
be:
	hf = mf
	goto bf
bg:
	mg = m.G1
	if base.B2i32(mg == 0)|base.B2i32(W == 13) != 0 {
		goto da
	}
db:
	mi = m.G1
	if mi != 0 {
		goto dc
	}
	mj = *(*int32)(unsafe.Add(a, uint32(j)))
	hg = mj
dd:
	dX = hg
	goto bh
da:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	mh = m.G1
	if mh == 1 {
		u = c
		v = i
		w = b7
		x = h
		y = aJ
		z = j
		A = e
		B = f
		C = aM
		D = q
		E = k
		F = l
		G = n
		H = a8
		I = o
		J = a9
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 13
		goto a
	}
	goto db
dc:
	hg = b7
	goto dd
bi:
	bv = dX
	goto bj
bk:
	hh = mk
	goto bl
bm:
	mm = m.G1
	if base.B2i32(mm == 0)|base.B2i32(W == 14) != 0 {
		goto de
	}
df:
	mo = m.G1
	if mo == 0 {
		hp = bv
		d0 = a9
		goto bu
	}
	goto bn
de:
	m.StepsLeft = b - 1
	Fn6873(m, c)
	a = m.M
	b = m.StepsLeft
	mn = m.G1
	if mn == 1 {
		u = c
		v = i
		w = bv
		x = h
		y = aJ
		z = j
		A = e
		B = f
		C = aM
		D = q
		E = k
		F = l
		G = n
		H = a8
		I = o
		J = a9
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 14
		goto a
	}
	goto df
bo:
	mq = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = mq
	goto bp
bq:
	dY = 0
	ms = m.G1
	if ms == 2 {
		goto dg
	}
	dZ = dY
dh:
	mz = m.G1
	if mz == 0 {
		goto di
	}
	aU = dY
	hj = dY
dj:
	mA = m.G1
	if mA == 0 {
		goto dk
	}
	mD = m.G1
	hk = 0
	if base.B2i32(mD == hk)|base.B2i32(dZ == hk) != 0 {
		goto dl
	}
dm:
	mF = m.G1
	if mF == 0 {
		goto dn
	}
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(dZ == 1) != 0 {
		goto do
	}
dp:
	mI = m.G1
	if mI == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	mO = m.G1
	if mO == 1 {
		u = c
		v = i
		w = bg
		x = h
		y = aJ
		z = j
		A = e
		B = f
		C = aM
		D = q
		E = k
		F = l
		G = n
		H = a8
		I = o
		J = a9
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 15
		goto a
	}
	ho = hn
	goto br
t:
	mJ = m.G2
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = hm
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 4
	hn = 0
	goto s
dg:
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv - 4
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	dZ = my
	goto dh
di:
	m.StepsLeft = b - 1
	hi = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	aU = hi
	hj = base.B2i32(hi == 0)
	goto dj
dk:
	if hj == 0 {
		goto dr
	}
ds:
	hn = base.B2i32(aU != 0)
	goto s
dr:
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 242
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bg
	mB = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+21)) = uint8(mB)
	mC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = mC
	m.StepsLeft = b - 1
	Fn6835(m, t, aU)
	a = m.M
	b = m.StepsLeft
	goto ds
dl:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	mE = m.G1
	if mE == 1 {
		hm = 0
		goto t
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
do:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hl = 1
	mH = m.G1
	if mH == hl {
		hm = hl
		goto t
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(V))) = 163
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	goto bt
bv:
	d1 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(36)))
	m.StepsLeft = b - 1
	ae = Fn7300(m, d1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto g
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(ae-4))))
	if mR&3 == 0 {
		goto g
	}
	if d1 == 0 {
		goto g
	}
	base.MemoryFill(m, ae, int32(0), d1)
g:
	if ae == 0 {
		hO = c
		hP = i
		eh = ae
		ei = aJ
		ej = aM
		ek = a8
		el = d0
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ae))) = 116
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	hq = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hq
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = bh
	hr = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = hr
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = hq
	mS = base.B2i32(e == 0)
	if e == 0 {
		d = c
		g = i
		aL = ae
		as = h
		aN = mS
		Z = W
		ar = j
		aV = e
		T = f
		at = bh
		au = q
		av = k
		aw = l
		ax = n
		ay = bw
		az = o
		aA = hr
		aB = p
		aC = r
		U = t
		aD = V
		aE = X
		aF = Y
		goto b
	}
	d2 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	m.StepsLeft = b - 1
	ag = Fn7300(m, d2)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto h
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ag-4))))
	if mT&3 == 0 {
		goto h
	}
	if d2 == 0 {
		goto h
	}
	base.MemoryFill(m, ag, int32(0), d2)
h:
	hs = base.B2i32(ag == 0)
	if ag == 0 {
		hX = c
		hY = i
		eq = ae
		er = ag
		es = bh
		et = bw
		eu = hs
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = e
	mU = 3
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(mU)
	ht = bw + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = ht
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ht
	mV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = mV
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = q
	d = c
	g = i
	aL = ag
	as = h
	aN = ag
	Z = W
	ar = j
	aV = e
	T = f
	at = bh
	au = q
	av = k
	aw = l
	ax = n
	ay = bw
	az = o
	aA = hs
	aB = p
	aC = r
	U = t
	aD = V
	aE = X
	aF = Y
	goto b
bx:
	mX = *(*int32)(unsafe.Add(a, uint32(l)))
	mY = *(*int32)(unsafe.Add(a, uint32(o)))
	b9 = mY
	ca = mX
	goto by
bz:
	d4 = 0
	m0 = m.G1
	if m0 == 2 {
		goto dt
	}
	d5 = d4
du:
	m7 = m.G1
	if m7 == 0 {
		goto dv
	}
	ba = d4
	hx = d4
dw:
	m8 = m.G1
	if m8 == 0 {
		goto dx
	}
dy:
	nb = m.G1
	hz = 0
	if base.B2i32(nb == hz)|base.B2i32(d5 == hz) != 0 {
		goto dz
	}
dA:
	nd = m.G1
	if nd == 0 {
		goto dB
	}
u:
	ne = m.G1
	if base.B2i32(ne == 0)|base.B2i32(d5 == 1) != 0 {
		goto dC
	}
dD:
	ng = m.G1
	if ng == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	nm = m.G1
	if nm == 1 {
		u = c
		v = i
		w = b9
		x = h
		y = ca
		z = j
		A = e
		B = f
		C = d3
		D = q
		E = k
		F = l
		G = n
		H = b8
		I = o
		J = bx
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 16
		goto a
	}
	goto bA
w:
	nh = m.G2
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = hB
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 4
	goto v
dt:
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 - 4
	m4 = m.G2
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	d5 = m6
	goto du
dv:
	m.StepsLeft = b - 1
	hw = Fn7302(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ba = hw
	hx = base.B2i32(hw == 0)
	goto dw
dx:
	if hx == 0 {
		goto dF
	}
dG:
	goto v
dF:
	if 322 <= uint32(h) {
		goto dy
	}
	if h == 96 {
		goto u
	}
	if h == 6 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = b9
	hy = h << 3
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[61]))))
	*(*uint8)(unsafe.Add(a, uint32(ba)+21)) = uint8(m9)
	na = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = na
	m.StepsLeft = b - 1
	Fn6835(m, t, ba)
	a = m.M
	b = m.StepsLeft
	goto dG
dz:
	m.StepsLeft = b - 1
	Fn7188(m, 16881197, 16875924, 755, 16857062)
	a = m.M
	b = m.StepsLeft
	nc = m.G1
	if nc == 1 {
		hB = 0
		goto w
	}
	goto dA
dB:
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	m.StepsLeft = b - 1
	Fn7188(m, 16857076, 16875924, 758, 16857062)
	a = m.M
	b = m.StepsLeft
	hA = 1
	nf = m.G1
	if nf == hA {
		hB = hA
		goto w
	}
	goto dD
dE:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	hC = *(*int32)(unsafe.Add(a, uint32(o)))
	d6 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	aq = Fn7300(m, d6)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto i
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(aq-4))))
	if no&3 == 0 {
		goto i
	}
	if d6 == 0 {
		goto i
	}
	base.MemoryFill(m, aq, int32(0), d6)
i:
	if aq == 0 {
		h6 = c
		ez = i
		eA = aq
		eB = hC
		eC = bi
		eD = b8
		eE = bx
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = hC
	np = 103
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(np)
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	hD = by + 1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = hD
	*(*int32)(unsafe.Add(a, uint32(c))) = hD
	nq = base.B2i32(e == 0)
	if e == 0 {
		d = c
		g = i
		aL = aq
		as = h
		aN = nq
		Z = W
		ar = j
		aV = e
		T = f
		at = bi
		au = q
		av = k
		aw = l
		ax = n
		ay = by
		az = o
		aA = bx
		aB = p
		aC = r
		U = t
		aD = V
		aE = X
		aF = Y
		goto b
	}
	d7 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(32)))
	m.StepsLeft = b - 1
	ah = Fn7300(m, d7)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto j
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(ah-4))))
	if nr&3 == 0 {
		goto j
	}
	if d7 == 0 {
		goto j
	}
	base.MemoryFill(m, ah, int32(0), d7)
j:
	hE = base.B2i32(ah == 0)
	if ah == 0 {
		ie = c
		ig = i
		ih = aq
		ii = ah
		ij = bi
		ik = by
		il = hE
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = e
	ns = 3
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(ns)
	hF = by + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = hF
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = hF
	nt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = nt
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+28)) = q
	d = c
	g = i
	aL = ah
	as = h
	aN = ah
	Z = W
	ar = j
	aV = e
	T = f
	at = bi
	au = q
	av = k
	aw = l
	ax = n
	ay = by
	az = o
	aA = hE
	aB = p
	aC = r
	U = t
	aD = V
	aE = X
	aF = Y
	goto b
bD:
	hG = 32
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = hG
	nv = *(*int32)(unsafe.Add(a, _consts[77]))
	cb = nv
	cc = f + hG
	goto bE
bF:
	hH = 0
	nx = m.G1
	if nx == 2 {
		goto dH
	}
	ed = cb
	ee = 16944681
	bz = cc
	hI = hH
dI:
	nG = m.G1
	if nG == 2 {
		goto dJ
	}
	hJ = hH
dK:
	nN = m.G1
	if nN == 0 {
		goto dL
	}
	eg = hI
dM:
	nP = m.G1
	hK = 0
	if base.B2i32(nP == hK)|base.B2i32(hJ == hK) != 0 {
		goto dN
	}
	hL = bz
dO:
	nS = m.G1
	if nS == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	n2 = m.G1
	if n2 == 1 {
		u = cb
		v = cc
		w = d8
		x = h
		y = d9
		z = j
		A = e
		B = f
		C = ea
		D = q
		E = k
		F = l
		G = n
		H = eb
		I = o
		J = ec
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 17
		goto a
	}
	hN = hM
	goto bG
dH:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(cd)))
	nD = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ed = nC
	ee = nD
	bz = nE
	hI = nF
	goto dI
dQ:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ed
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = eg
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 16
	hM = 0
	goto x
dJ:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	hJ = nM
	goto dK
dL:
	nO = m.G0
	ef = nO - 16
	m.G0 = ef
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = bz
	eg = ef
	goto dM
dN:
	m.StepsLeft = b - 1
	nQ = Fn7123(m, ed, ee, bz)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		goto dQ
	}
	hL = nQ
	goto dO
dP:
	m.G0 = eg + 16
	hM = hL
	goto x
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 36
	n5 = *(*int32)(unsafe.Add(a, _consts[77]))
	cf = n5
	cg = f + 48
	goto bK
bL:
	hQ = 0
	n7 = m.G1
	if n7 == 2 {
		goto dR
	}
	em = cf
	en = 16944681
	bA = cg
	hR = hQ
dS:
	og = m.G1
	if og == 2 {
		goto dT
	}
	hS = hQ
dU:
	on = m.G1
	if on == 0 {
		goto dV
	}
	ep = hR
dW:
	op = m.G1
	hT = 0
	if base.B2i32(op == hT)|base.B2i32(hS == hT) != 0 {
		goto dX
	}
	hU = bA
dY:
	os = m.G1
	if os == 0 {
		goto dZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	oC = m.G1
	if oC == 1 {
		u = cf
		v = cg
		w = eh
		x = h
		y = ei
		z = j
		A = e
		B = f
		C = ej
		D = q
		E = k
		F = l
		G = n
		H = ek
		I = o
		J = el
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 18
		goto a
	}
	hW = hV
	goto bM
dR:
	n8 = m.G2
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(n8))) = oa - 16
	ob = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ob)))
	oc = *(*int32)(unsafe.Add(a, uint32(ch)))
	od = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	of = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	em = oc
	en = od
	bA = oe
	hR = of
	goto dS
d0:
	ot = m.G2
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = 0
	ov = m.G2
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = ox + 4
	oy = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = em
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = ep
	oz = m.G2
	oA = m.G2
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	*(*int32)(unsafe.Add(a, uint32(oz))) = oB + 16
	hV = 0
	goto y
dT:
	oh = m.G2
	oi = m.G2
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = oj - 4
	ok = m.G2
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	hS = om
	goto dU
dV:
	oo = m.G0
	eo = oo - 16
	m.G0 = eo
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = bA
	ep = eo
	goto dW
dX:
	m.StepsLeft = b - 1
	oq = Fn7123(m, em, en, bA)
	a = m.M
	b = m.StepsLeft
	or = m.G1
	if or == 1 {
		goto d0
	}
	hU = oq
	goto dY
dZ:
	m.G0 = ep + 16
	hV = hU
	goto y
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 32
	oF = *(*int32)(unsafe.Add(a, _consts[77]))
	cj = oF
	ck = f - -64
	goto bQ
bR:
	hZ = 0
	oH = m.G1
	if oH == 2 {
		goto d1
	}
	ev = cj
	ew = 16944681
	bB = ck
	h0 = hZ
d2:
	oQ = m.G1
	if oQ == 2 {
		goto d3
	}
	h1 = hZ
d4:
	oX = m.G1
	if oX == 0 {
		goto d5
	}
	ey = h0
d6:
	oZ = m.G1
	h2 = 0
	if base.B2i32(oZ == h2)|base.B2i32(h1 == h2) != 0 {
		goto d7
	}
	h3 = bB
d8:
	o2 = m.G1
	if o2 == 0 {
		goto d9
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	pc = m.G1
	if pc == 1 {
		u = cj
		v = ck
		w = eq
		x = h
		y = er
		z = j
		A = e
		B = f
		C = es
		D = q
		E = k
		F = l
		G = n
		H = et
		I = o
		J = eu
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 19
		goto a
	}
	h5 = h4
	goto bS
d1:
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK - 16
	oL = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = *(*int32)(unsafe.Add(a, uint32(cl)))
	oN = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	ev = oM
	ew = oN
	bB = oO
	h0 = oP
	goto d2
ea:
	o3 = m.G2
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o4))) = 0
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 + 4
	o8 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ev
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = ey
	o9 = m.G2
	pa = m.G2
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	*(*int32)(unsafe.Add(a, uint32(o9))) = pb + 16
	h4 = 0
	goto z
d3:
	oR = m.G2
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oT - 4
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	h1 = oW
	goto d4
d5:
	oY = m.G0
	ex = oY - 16
	m.G0 = ex
	*(*int32)(unsafe.Add(a, uint32(ex)+12)) = bB
	ey = ex
	goto d6
d7:
	m.StepsLeft = b - 1
	o0 = Fn7123(m, ev, ew, bB)
	a = m.M
	b = m.StepsLeft
	o1 = m.G1
	if o1 == 1 {
		goto ea
	}
	h3 = o0
	goto d8
d9:
	m.G0 = ey + 16
	h4 = h3
	goto z
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(f))) = 16
	pf = *(*int32)(unsafe.Add(a, _consts[77]))
	cn = pf
	goto bW
bX:
	h7 = 0
	ph = m.G1
	if ph == 2 {
		goto eb
	}
	eF = cn
	eG = 16944681
	bC = f
	h8 = h7
ec:
	pq = m.G1
	if pq == 2 {
		goto ed
	}
	h9 = h7
ee:
	px = m.G1
	if px == 0 {
		goto ef
	}
	eI = h8
eg:
	pz = m.G1
	ia = 0
	if base.B2i32(pz == ia)|base.B2i32(h9 == ia) != 0 {
		goto eh
	}
	ib = bC
ei:
	pC = m.G1
	if pC == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pM = m.G1
	if pM == 1 {
		u = cn
		v = ez
		w = eA
		x = h
		y = eB
		z = j
		A = e
		B = f
		C = eC
		D = q
		E = k
		F = l
		G = n
		H = eD
		I = o
		J = eE
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 20
		goto a
	}
	id = ic
	goto bY
eb:
	pi = m.G2
	pj = m.G2
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pi))) = pk - 16
	pl = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(pl)))
	pm = *(*int32)(unsafe.Add(a, uint32(co)))
	pn = *(*int32)(unsafe.Add(a, uint32(co)+4))
	po = *(*int32)(unsafe.Add(a, uint32(co)+8))
	pp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	eF = pm
	eG = pn
	bC = po
	h8 = pp
	goto ec
ek:
	pD = m.G2
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = 0
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH + 4
	pI = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = eF
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = eI
	pJ = m.G2
	pK = m.G2
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = pL + 16
	ic = 0
	goto A
ed:
	pr = m.G2
	ps = m.G2
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	*(*int32)(unsafe.Add(a, uint32(pr))) = pt - 4
	pu = m.G2
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	h9 = pw
	goto ee
ef:
	py = m.G0
	eH = py - 16
	m.G0 = eH
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = bC
	eI = eH
	goto eg
eh:
	m.StepsLeft = b - 1
	pA = Fn7123(m, eF, eG, bC)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		goto ek
	}
	ib = pA
	goto ei
ej:
	m.G0 = eI + 16
	ic = ib
	goto A
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 32
	pP = *(*int32)(unsafe.Add(a, _consts[77]))
	eJ = pP
	eK = f + 16
	goto b2
b3:
	im = 0
	pR = m.G1
	if pR == 2 {
		goto el
	}
	eL = eJ
	eM = 16944681
	cr = eK
	in = im
em:
	p0 = m.G1
	if p0 == 2 {
		goto en
	}
	io = im
eo:
	p7 = m.G1
	if p7 == 0 {
		goto ep
	}
	eO = in
eq:
	p9 = m.G1
	ip = 0
	if base.B2i32(p9 == ip)|base.B2i32(io == ip) != 0 {
		goto er
	}
es:
	qc = m.G1
	if qc == 0 {
		goto et
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qm = m.G1
	if qm == 1 {
		u = eJ
		v = eK
		w = ih
		x = h
		y = ii
		z = j
		A = e
		B = f
		C = ij
		D = q
		E = k
		F = l
		G = n
		H = ik
		I = o
		J = il
		K = p
		L = r
		N = t
		O = V
		P = X
		Q = Y
		R = 21
		goto a
	}
	goto b4
el:
	pS = m.G2
	pT = m.G2
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(pS))) = pU - 16
	pV = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(pV)))
	pW = *(*int32)(unsafe.Add(a, uint32(cq)))
	pX = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	eL = pW
	eM = pX
	cr = pY
	in = pZ
	goto em
eu:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = 0
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eL
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = eO
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 16
	goto B
en:
	p1 = m.G2
	p2 = m.G2
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	*(*int32)(unsafe.Add(a, uint32(p1))) = p3 - 4
	p4 = m.G2
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	io = p6
	goto eo
ep:
	p8 = m.G0
	eN = p8 - 16
	m.G0 = eN
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = cr
	eO = eN
	goto eq
er:
	m.StepsLeft = b - 1
	qa = Fn7123(m, eL, eM, cr)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		goto eu
	}
	goto es
et:
	m.G0 = eO + 16
	goto B
b5:
	base.Wasm_trap_unreachable()
	for {
	}
}
