package p70

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p60"
	"math"
	"unsafe"
)

func Fn272(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dI, dJ, dK, dL, dM, y, dN, dO, dP, dQ, dR, dS, j, P, bs int32
	var Q, bt, u, dT, dU, dV, dW, dX, dY, dZ, i, d0, d1, bu, I, d int32
	var d2, d3, bv, bw, aC, ac, R, d4, ad, aD, aE, d5, bx, d6, d7, aF int32
	var d8, by, bz, d9, bA, b, aG, ea, eb, bB, ec, D, ed, bC, S, v int32
	var ee, bD, ef, aH, eg, aI, z, eh, ei, ej, bE, bF, bG, bH, aJ, bI int32
	var bJ, bK, bL, bM, bN, bO, aK, ek, el, bP, bQ, bR, em, bS, en, eo int32
	var ep, bT, eq, bU, aL, aM, er, ae, es, et, eu, ev, ew, af, ex, ey int32
	var ez, e, bV, bW, eA, eB, eC, eD, eE, eF, eG, bX, eH, eI, bY, bZ int32
	var ag, b0, w, eJ, eK, eL, aN, b1, b2, T, b3, b4, aO, b5, b6, eM int32
	var b7, b8, aP, eN, b9, eO, eP, ca, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, ah, e2, e3, e4, e5, aQ, U, V, e6, E, aR, cb int32
	var e7, e8, cc, cd, W, ai, aj, e9, aS, fa, aT, A, fb, fc, fd, ce int32
	var cf, cg, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, fe, ff, cp, cq int32
	var cr, fg, cs, fh, fi, ct, fj, cu, fk, cv, aW, aX, fl, ak, fm, fn int32
	var fo, fp, fq, al, fr, fs, ft, f, cw, cx, fu, fv, fw, fx, fy, fz int32
	var fA, cy, fB, fC, cz, cA, am, cB, x, fD, fE, fF, aY, cC, cD, X int32
	var cE, cF, aZ, cG, cH, fG, cI, cJ, a0, fH, cK, fI, fJ, cL, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, an, fW, fX, fY, fZ, f0 int32
	var f1, cM, a1, a2, J, F, f2, f3, g, K, f4, cN, f5, f6, f7, f8 int32
	var f9, ga, gb, cO, gc, gd, a3, a4, a5, cP, cQ, ge, gf, a6, a7, ao int32
	var cR, cS, a8, ap, gg, B, aq, ar, cT, cU, gh, gi, gj, gk, gl, gm int32
	var cV, cW, cX, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, gn, gp, c6 int32
	var c7, c8, gq, c9, gr, da, db, bb, bc, bd, be, as, gs, Y, at, au int32
	var av, aw, gt, gu, gv, k, l, n, o, p, q, gw, gx, gy, gz, gA int32
	var gB, C, gC, gD, gE int32
	var dc, gF, gG, h, r, gH, L, ax, dd, de, df, dg, dh, di, bf, dj float64
	var dk, bg, gI, bh, gJ, dl, Z, aa, gK, N, ay, dm, dn, do, dp, dq float64
	var dr, bi, ds, dt, bj, gL, bk, gM, du, G, gN, bl, bm, gO, dv, O float64
	var gP, bn, bo, gQ, dw, ab, az, dx, dy, dz, dA, dB, dC, bp, dD, dE float64
	var bq, br, aA, aB, s, t float64
	var dF, dG, dH int64
	H = 0
	dc = float64(0)
	dI = m.G1
	if dI == 2 {
		goto n
	}
	j = l0
	P = H
	bs = H
	Q = H
	bt = H
	u = H
	h = dc
	r = dc
o:
	dT = m.G1
	if dT == 2 {
		goto p
	}
	i = H
q:
	d0 = m.G1
	if d0 == 0 {
		goto r
	}
	I = bs
	d = bt
s:
	d2 = m.G1
	if d2 == 0 {
		goto t
	}
	aC = P
	ac = I
	R = Q
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	aE = aC
w:
	d5 = m.G1
	bx = 0
	if base.B2i32(d5 == bx)|base.B2i32(i == bx) != 0 {
		goto x
	}
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	aF = aE
A:
	d8 = m.G1
	if d8 == 0 {
		goto B
	}
	b = j
	aG = ac
C:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	D = aF
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	S = aG
	v = R
G:
	ee = m.G1
	if D != 0 {
		goto H
	}
	bD = 1
I:
	if bD != 0 {
		goto J
	}
	W = D
	ai = S
	aj = u
	aa = r
K:
	e9 = m.G1
	if e9 == 0 {
		goto L
	}
	aT = ai
	A = aj
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	N = aa
O:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	aW = aT
	aX = A
	bj = N
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	f0 = m.G1
	if f0 == 0 {
		goto T
	}
	cM = v
U:
	a1 = W
	a2 = aW
	J = cM
	F = aX
	G = bj
c:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
	g = a1
	K = a2
W:
	f4 = m.G1
	if K != 0 {
		goto X
	}
	cN = 1
Y:
	if cN != 0 {
		goto Z
	}
	bm = h
aa:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	dv = bm
ac:
	O = dv
ad:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto ae
	}
	if base.F64_eq(O, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto af
	}
	if g < 0 {
		goto ag
	}
	gf = base.I32_div_u_s(g, int32(100))
	a6 = gf
ah:
	a7 = 2
	ao = g * 1461
	if g < 0 {
		goto ai
	}
	cR = int32(uint32(ao) >> (uint(a7) % 32))
aj:
	cS = a6>>(uint(a7)%32) + (cR - a6) + 1721120
	if base.F64_gt(O, base.F64_convert_i32_s(cS)) == 0 {
		a8 = ao
		ap = cS
		goto d
	}
	a8 = ao
	ap = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(g+4716), float64(365.25))), float64(122)), float64(1)), float64(-1524)))
d:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = ap - 1
	aq = a8
	ar = ap
	cT = gg & 128
ak:
	if cT != 0 {
		goto al
	}
	cU = 1
am:
	if cU != 0 {
		goto an
	}
	bo = O
ao:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	dw = bo
aq:
	ab = dw
ar:
	gm = m.G1
	if gm != 0 {
		goto as
	}
	cV = d + 12
	cW = d + 8
	cX = d + 4
	az = base.F64_convert_i32_s(B)
	if uint32(B-538000001) < 3392967295 {
		goto e
	}
	if base.B2i32(base.F64_le(ab, az) == 0)&base.F64_ne(ab, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	cY = B << 2
	a9 = cY - 6884477
	if a9 < 0 {
		goto at
	}
	c2 = 146097
	c3 = base.I32_div_u_s(a9, c2)
	c4 = a9 - c3*c2
	c5 = c3
au:
	dH = base.I64_extend_i32_u(c4|3) * 2939745
	ba = base.I32_wrap_i64(dH)
	gn = base.B2i32(3598247879 < uint32(ba))
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_wrap_i64(int64(uint64(dH)>>32)) + c5*100 + gn
	gp = base.I32_div_u_s(ba, int32(11758980))
	c6 = gp*2141 + 197913
	c7 = int32(uint32(c6) >> 16)
	if 3598247879 < uint32(ba) {
		goto av
	}
	c8 = c7
aw:
	*(*int32)(unsafe.Add(a, uint32(cW))) = c8
	gq = base.I32_div_u_s(c6&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gq + 1
ax:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gr == 29 {
		goto ay
	}
	da = 0
az:
	db = da
aA:
	bb = B
	bc = aq
	bd = ar
	be = F
	bq = ab
	br = G
	as = db
f:
	gs = m.G1
	if gs == 0 {
		goto aB
	}
	Y = as
	at = bb
	au = bc
	av = bd
	aw = be
	aA = bq
	aB = br
b:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
aD:
	gv = m.G1
	if gv == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gF = *(*float64)(unsafe.Add(a, uint32(y)+32))
	gG = *(*float64)(unsafe.Add(a, uint32(y)+20))
	j = dN
	P = dO
	bs = dP
	Q = dQ
	bt = dR
	u = dS
	h = gG
	r = gF
	goto o
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = q
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(C)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = t
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 40
	m.StepsLeft = c
	return 0
p:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	i = dZ
	goto q
r:
	d1 = m.G0
	bu = d1 - 16
	m.G0 = bu
	I = base.B2i32(j == 0)
	d = bu
	goto s
t:
	if I != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	if j&3 != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d3&31 != 12 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bw = bv & -2
	aC = bw
	ac = bw
	R = bv
	goto u
v:
	ad = aC
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ad == 17161812 {
		aF = ad
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aD != 0 {
		ad = aD
		goto aF
	}
	aE = aD
	goto w
x:
	m.StepsLeft = c - 1
	Fn2295(m, ac, 17161812)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = j
		l = aE
		n = ac
		o = R
		p = u
		s = h
		t = r
		q = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = j + 20
	bz = R & 1
	if bz != 0 {
		goto aG
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d9
aH:
	b = bA
	aG = bz
	goto C
aG:
	bA = by
	goto aH
D:
	m.StepsLeft = c - 1
	eb = Fn364(m, b)
	a = m.M
	c = m.StepsLeft
	bB = 1
	ec = m.G1
	if ec == bB {
		k = b
		l = aF
		n = aG
		o = R
		p = u
		s = h
		t = r
		q = bB
		goto a
	}
	D = eb
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bC & 128
	v = bC
	goto G
H:
	bD = ee
	goto I
J:
	ef = m.G1
	if ef == 0 {
		goto aI
	}
	aI = S
	z = u
aJ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto aK
	}
	L = r
aL:
	ej = m.G1
	if ej == 0 {
		goto aM
	}
	aL = aI
	aM = z
	bg = L
aN:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto aO
	}
aP:
	aQ = D
	U = aL
	V = aM
	Z = bg
g:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	W = aQ
	ai = U
	aj = V
	aa = Z
	goto K
aI:
	if S != 0 {
		aL = S
		aM = u
		bg = r
		goto aN
	}
	aH = v & 4
	if aH != 0 {
		aQ = D
		U = aH
		V = u
		Z = r
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = aH
	z = eg
	goto aJ
aK:
	m.StepsLeft = c - 1
	gH = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = b
		l = D
		n = aI
		o = v
		p = z
		s = h
		t = r
		q = 2
		goto a
	}
	L = gH
	goto aL
aM:
	bE = d + 12
	bF = d + 8
	bG = d + 4
	ax = base.F64_convert_i32_s(z)
	if uint32(z-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(L, ax) == 0)&base.F64_ne(L, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	bH = z << 2
	aJ = bH - 6884477
	if aJ < 0 {
		goto aR
	}
	bL = 146097
	bM = base.I32_div_u_s(aJ, bL)
	bN = aJ - bM*bL
	bO = bM
aS:
	dF = base.I64_extend_i32_u(bN|3) * 2939745
	aK = base.I32_wrap_i64(dF)
	ek = base.B2i32(3598247879 < uint32(aK))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_wrap_i64(int64(uint64(dF)>>32)) + bO*100 + ek
	el = base.I32_div_u_s(aK, int32(11758980))
	bP = el*2141 + 197913
	bQ = int32(uint32(bP) >> 16)
	if 3598247879 < uint32(aK) {
		goto aT
	}
	bR = bQ
aU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bR
	em = base.I32_div_u_s(bP&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
aV:
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eo | 4
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = ep << 17
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = bT | eq<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	aQ = bT
	U = bU
	V = z
	Z = L
	goto g
h:
	if base.F64_gt(L, ax) != 0 {
		goto aW
	}
	dd = base.F64_floor(base.F64_div(base.F64_add(ax, float64(-1.86721625e+06)), float64(36524.25)))
	de = base.F64_sub(base.F64_add(dd, base.F64_convert_i32_s(z+1)), base.F64_floor(base.F64_mul(dd, float64(0.25))))
aX:
	df = base.F64_add(de, float64(1524))
	dg = float64(365.25)
	dh = base.F64_floor(base.F64_div(base.F64_add(df, float64(-122.1)), dg))
	di = base.F64_sub(df, base.F64_floor(base.F64_mul(dh, dg)))
	bf = base.F64_floor(base.F64_div(di, float64(30.6001)))
	bS = base.F64_le(bf, float64(13))
	if bS != 0 {
		goto aY
	}
	dj = float64(-4715)
aZ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_add(dh, dj))
	if bS != 0 {
		goto a0
	}
	dk = float64(-13)
a1:
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.I32_trunc_sat_f64_s(base.F64_add(bf, dk))
	*(*int32)(unsafe.Add(a, uint32(bG))) = base.I32_trunc_sat_f64_s(base.F64_sub(di, base.F64_floor(base.F64_mul(bf, float64(30.6001)))))
	goto aV
aR:
	bI = 6884476 - bH
	bJ = 146097
	bK = base.I32_div_u_s(bI, bJ)
	bN = bK*bJ - bI + 146096
	bO = bK ^ -1
	goto aS
aT:
	bR = bQ - 12
	goto aU
aW:
	de = ax
	goto aX
aY:
	dj = float64(-4716)
	goto aZ
a0:
	dk = float64(-1)
	goto a1
aO:
	ae = 0
	es = m.G1
	if es == 2 {
		goto a2
	}
	e = b
	bV = ae
	bW = ae
	bh = float64(0)
a3:
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bX = ae
a5:
	eH = m.G1
	if eH == 0 {
		goto a6
	}
	ag = bV
	b0 = ae
	w = bW
a7:
	eJ = m.G1
	if eJ == 0 {
		goto a8
	}
	aP = ag
a9:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(bX == b9) != 0 {
		goto ba
	}
	dl = bh
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
i:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = b
		l = D
		n = aL
		o = v
		p = aM
		s = h
		t = bg
		q = 3
		goto a
	}
	goto aP
a2:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	ey = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gI = *(*float64)(unsafe.Add(a, uint32(af)+12))
	e = ex
	bV = ey
	bW = ez
	bh = gI
	goto a3
be:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(ah)+12)) = bh
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	goto j
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bX = eG
	goto a5
a6:
	eI = m.G0
	bY = eI - 16
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bZ
	b0 = bZ & 4
	w = bY
	goto a7
a8:
	if b0 != 0 {
		goto i
	}
	if ag&2 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag | 2
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = 63
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = aN&b1 - b2 + int32(uint32(aN)>>12)&31*3600 + int32(uint32(aN)>>6)&b1*60
	b3 = 86400
	if 86399 < uint32(T) {
		goto bg
	}
	b4 = T
bh:
	if T < 0 {
		goto bi
	}
	aO = b4
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	b5 = aO
	b6 = b2
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = b5 + b6
	if b7 < 0 {
		goto bl
	}
	b8 = base.B2i32(86399 < uint32(b7))
bm:
	aP = eM + b8
	goto a9
bf:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = eL
	b6 = eK
	goto bk
bg:
	b4 = T - b3
	goto bh
bi:
	aO = T + b3
	goto bj
bl:
	b8 = -1
	goto bm
ba:
	m.StepsLeft = c - 1
	gJ = Fn360(m, e)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto be
	}
	dl = gJ
	goto bb
bc:
	ca = 4
	m.StepsLeft = c - 1
	Fn361(m, aP, dl, w+12, w+8, w+ca)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eR | ca
	eS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eS&131071 | eT<<22 | eU<<17
	goto i
bd:
	m.G0 = w + 16
	goto j
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = base.I32_rem_s(E, int32(100))
	if E&3 == 0 {
		goto bn
	}
bo:
	cb = 0
	if E < cb {
		goto bp
	}
	e8 = base.I32_rem_u_s(E, int32(400))
	cc = e8
bq:
	if cc != 0 {
		goto br
	}
	cd = 6
bs:
	bb = E
	bc = U
	bd = aR
	be = V
	bq = h
	br = Z
	as = cd
	goto f
bn:
	if aR != 0 {
		bb = E
		bc = U
		bd = aR
		be = V
		bq = h
		br = Z
		as = 6
		goto f
	}
	goto bo
bp:
	e7 = base.I32_rem_u_s(E^-1, int32(400))
	cc = 399 - e7
	goto bq
br:
	cd = cb
	goto bs
L:
	if ai != 0 {
		aW = ai
		aX = aj
		bj = aa
		goto Q
	}
	aS = v & 4
	if aS != 0 {
		a1 = W
		a2 = aS
		J = v
		F = aj
		G = aa
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = aS
	A = fa
	goto M
N:
	m.StepsLeft = c - 1
	gK = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = b
		l = W
		n = aT
		o = v
		p = A
		s = h
		t = aa
		q = 4
		goto a
	}
	N = gK
	goto O
P:
	ce = d + 12
	cf = d + 8
	cg = d + 4
	ay = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(N, ay) == 0)&base.F64_ne(N, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	ch = A << 2
	aU = ch - 6884477
	if aU < 0 {
		goto bt
	}
	cl = 146097
	cm = base.I32_div_u_s(aU, cl)
	cn = aU - cm*cl
	co = cm
bu:
	dG = base.I64_extend_i32_u(cn|3) * 2939745
	aV = base.I32_wrap_i64(dG)
	fe = base.B2i32(3598247879 < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_wrap_i64(int64(uint64(dG)>>32)) + co*100 + fe
	ff = base.I32_div_u_s(aV, int32(11758980))
	cp = ff*2141 + 197913
	cq = int32(uint32(cp) >> 16)
	if 3598247879 < uint32(aV) {
		goto bv
	}
	cr = cq
bw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = cr
	fg = base.I32_div_u_s(cp&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fg + 1
bx:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fi | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = fj << 17
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = cu | fk<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	a1 = cu
	a2 = cv
	J = ct
	F = A
	G = N
	goto c
k:
	if base.F64_gt(N, ay) != 0 {
		goto by
	}
	dm = base.F64_floor(base.F64_div(base.F64_add(ay, float64(-1.86721625e+06)), float64(36524.25)))
	dn = base.F64_sub(base.F64_add(dm, base.F64_convert_i32_s(A+1)), base.F64_floor(base.F64_mul(dm, float64(0.25))))
bz:
	do = base.F64_add(dn, float64(1524))
	dp = float64(365.25)
	dq = base.F64_floor(base.F64_div(base.F64_add(do, float64(-122.1)), dp))
	dr = base.F64_sub(do, base.F64_floor(base.F64_mul(dq, dp)))
	bi = base.F64_floor(base.F64_div(dr, float64(30.6001)))
	cs = base.F64_le(bi, float64(13))
	if cs != 0 {
		goto bA
	}
	ds = float64(-4715)
bB:
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_add(dq, ds))
	if cs != 0 {
		goto bC
	}
	dt = float64(-13)
bD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = base.I32_trunc_sat_f64_s(base.F64_add(bi, dt))
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.I32_trunc_sat_f64_s(base.F64_sub(dr, base.F64_floor(base.F64_mul(bi, float64(30.6001)))))
	goto bx
bt:
	ci = 6884476 - ch
	cj = 146097
	ck = base.I32_div_u_s(ci, cj)
	cn = ck*cj - ci + 146096
	co = ck ^ -1
	goto bu
bv:
	cr = cq - 12
	goto bw
by:
	dn = ay
	goto bz
bA:
	ds = float64(-4716)
	goto bB
bC:
	dt = float64(-1)
	goto bD
R:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bE
	}
	f = b
	cw = ak
	cx = ak
	bk = float64(0)
bF:
	fu = m.G1
	if fu == 2 {
		goto bG
	}
	cy = ak
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	am = cw
	cB = ak
	x = cx
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	a0 = am
bL:
	fH = m.G1
	cK = 0
	if base.B2i32(fH == cK)|base.B2i32(cy == cK) != 0 {
		goto bM
	}
	du = bk
bN:
	fJ = m.G1
	if fJ == 0 {
		goto bO
	}
l:
	fP = m.G1
	if fP == 0 {
		goto bP
	}
m:
	fZ = m.G1
	if fZ == 1 {
		k = b
		l = W
		n = aW
		o = v
		p = aX
		s = h
		t = bj
		q = 5
		goto a
	}
	goto S
bE:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gL = *(*float64)(unsafe.Add(a, uint32(al)+12))
	f = fr
	cw = fs
	cx = ft
	bk = gL
	goto bF
bQ:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bk
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	goto m
bG:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cy = fA
	goto bH
bI:
	fC = m.G0
	cz = fC - 16
	m.G0 = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cA
	cB = cA & 4
	x = cz
	goto bJ
bK:
	if cB != 0 {
		goto l
	}
	if am&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am | 2
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = 63
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	X = aY&cC - cD + int32(uint32(aY)>>12)&31*3600 + int32(uint32(aY)>>6)&cC*60
	cE = 86400
	if 86399 < uint32(X) {
		goto bS
	}
	cF = X
bT:
	if X < 0 {
		goto bU
	}
	aZ = cF
bV:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aZ
	cG = aZ
	cH = cD
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = cG + cH
	if cI < 0 {
		goto bX
	}
	cJ = base.B2i32(86399 < uint32(cI))
bY:
	a0 = fG + cJ
	goto bL
bR:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cG = fF
	cH = fE
	goto bW
bS:
	cF = X - cE
	goto bT
bU:
	aZ = X + cE
	goto bV
bX:
	cJ = -1
	goto bY
bM:
	m.StepsLeft = c - 1
	gM = Fn360(m, f)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bQ
	}
	du = gM
	goto bN
bO:
	cL = 4
	m.StepsLeft = c - 1
	Fn361(m, a0, du, x+12, x+8, x+cL)
	a = m.M
	c = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fL | cL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fM&131071 | fN<<22 | fO<<17
	goto l
bP:
	m.G0 = x + 16
	goto m
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = f1
	goto U
V:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = f3
	K = J & 128
	goto W
X:
	cN = f4
	goto Y
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 6) != 0 {
		goto bZ
	}
	bl = h
b0:
	f7 = m.G1
	if f7 == 0 {
		O = bl
		goto ad
	}
	bm = bl
	goto aa
bZ:
	m.StepsLeft = c - 1
	gN = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = h
		t = G
		q = 6
		goto a
	}
	bl = gN
	goto b0
ab:
	m.StepsLeft = c - 1
	gO = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = bm
		t = G
		q = 7
		goto a
	}
	dv = gO
	goto ac
ae:
	B = g
	aq = K
	ar = J
	cT = K
	goto ak
af:
	if g < 0 {
		goto b1
	}
	gd = base.I32_div_u_s(g, int32(100))
	a3 = gd
b2:
	a4 = 2
	a5 = g * 1461
	if g < 0 {
		goto b3
	}
	cP = int32(uint32(a5) >> (uint(a4) % 32))
b4:
	a8 = a5
	ap = a3>>(uint(a4)%32) + (cP - a3) + 1721120
	goto d
b1:
	cO = -1
	gc = base.I32_div_u_s(g^cO, int32(100))
	a3 = gc ^ cO
	goto b2
b3:
	cP = a5 >> (uint(a4) % 32)
	goto b4
ag:
	cQ = -1
	ge = base.I32_div_u_s(g^cQ, int32(100))
	a6 = ge ^ cQ
	goto ah
ai:
	cR = ao >> (uint(a7) % 32)
	goto aj
al:
	cU = ga
	goto am
an:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 8) != 0 {
		goto b5
	}
	bn = O
b6:
	gj = m.G1
	if gj == 0 {
		ab = bn
		goto ar
	}
	bo = bn
	goto ao
b5:
	m.StepsLeft = c - 1
	gP = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = O
		t = G
		q = 8
		goto a
	}
	bn = gP
	goto b6
ap:
	m.StepsLeft = c - 1
	gQ = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = bo
		t = G
		q = 9
		goto a
	}
	dw = gQ
	goto aq
as:
	db = b
	goto aA
e:
	if base.F64_gt(ab, az) != 0 {
		goto b7
	}
	dx = base.F64_floor(base.F64_div(base.F64_add(az, float64(-1.86721625e+06)), float64(36524.25)))
	dy = base.F64_sub(base.F64_add(dx, base.F64_convert_i32_s(B+1)), base.F64_floor(base.F64_mul(dx, float64(0.25))))
b8:
	dz = base.F64_add(dy, float64(1524))
	dA = float64(365.25)
	dB = base.F64_floor(base.F64_div(base.F64_add(dz, float64(-122.1)), dA))
	dC = base.F64_sub(dz, base.F64_floor(base.F64_mul(dB, dA)))
	bp = base.F64_floor(base.F64_div(dC, float64(30.6001)))
	c9 = base.F64_le(bp, float64(13))
	if c9 != 0 {
		goto b9
	}
	dD = float64(-4715)
ca:
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_trunc_sat_f64_s(base.F64_add(dB, dD))
	if c9 != 0 {
		goto cb
	}
	dE = float64(-13)
cc:
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.I32_trunc_sat_f64_s(base.F64_add(bp, dE))
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.I32_trunc_sat_f64_s(base.F64_sub(dC, base.F64_floor(base.F64_mul(bp, float64(30.6001)))))
	goto ax
at:
	cZ = 6884476 - cY
	c0 = 146097
	c1 = base.I32_div_u_s(cZ, c0)
	c4 = c1*c0 - cZ + 146096
	c5 = c1 ^ -1
	goto au
av:
	c8 = c7 - 12
	goto aw
b7:
	dy = az
	goto b8
b9:
	dD = float64(-4716)
	goto ca
cb:
	dE = float64(-1)
	goto cc
ay:
	da = 6
	goto az
aB:
	m.G0 = d + 16
	m.StepsLeft = c
	return as
aC:
	m.StepsLeft = c - 1
	Fn2296(m, Y, 16854445)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = Y
		l = at
		n = au
		o = av
		p = aw
		s = aA
		t = aB
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm, bn, b, c, J int32
	var aw, u, ax, bo, bp, bq, br, bs, bt, bu, o, bv, bw, ay, bx, j int32
	var p, f, by, az, bz, aA, bA, aB, bB, bC, q, bD, K, bE, bF, aC int32
	var aD, v, bG, aE, bH, w, L, N, aF, bI, O, aG, P, aH, Q, bJ int32
	var bK, r, bL, bM, aI, bN, bO, R, bP, x, aJ, bQ, aK, aL, bR, aM int32
	var S, y, bS, aN, T, z, A, bT, bU, aO, bV, B, bW, U, V, W int32
	var bX, X, Y, bY, h, C, Z, bZ, aP, aa, b0, aQ, ab, g, ac, b1 int32
	var b2, b3, ad, b4, aR, aS, ae, af, b5, aT, aU, b6, ag, ah, b7, D int32
	var E, ai, aV, b8, aj, aW, ak, aX, al, b9, ca, s, cb, cc, aY, cd int32
	var ce, am, cf, an, aZ, ao, cg, ap, ch, ci, aq, cj, a0, ar, ck, a1 int32
	var as, cl, at, a2, a3, k, a4, cm, cn, a5, co, cp, a6, cq, cr, a7 int32
	var a8, cs, ct, au, a9, cu, cv, av, cw, ba, e, cx, F, G, H, I int32
	var cy, cz, cA, cB, cC, cD, l, cE, cF, cG int32
	var cH, cI, bb, bc, n, cJ, cK, cL, cM int64
	t = 0
	bd = m.G1
	if bd == 2 {
		goto g
	}
	b = l0
	c = l1
	J = l2
	aw = t
	u = t
	ax = t
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	o = t
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	j = J
	p = aw
	f = ax
l:
	by = m.G1
	if j != 0 {
		goto m
	}
	az = 1
n:
	if az != 0 {
		goto o
	}
	S = j
	y = p
p:
	bS = m.G1
	if y != 0 {
		goto q
	}
	aN = 1
r:
	if aN == 0 {
		U = S
		V = y
		W = u
		goto c
	}
	T = S
	z = y
	A = u
s:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto t
	}
	B = T
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	U = B
	V = z
	W = A
c:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	h = U
	C = V
	Z = W
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	ab = h
	g = C
	ac = Z
z:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ad = ab
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	ae = ad
	af = ac
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	ag = ae
	ah = af
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	ao = ag
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aq = g
J:
	cj = m.G1
	if cj == 0 {
		e = aq
		goto a
	}
	a0 = ao
	ar = aq
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	a1 = a0
	as = ar
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	k = a1
	a4 = as
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	au = k
	a9 = a4
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
S:
	e = a9
a:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bi
	c = bn
	J = bj
	aw = bk
	u = bl
	ax = bm
	goto h
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = d
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	o = bu
	goto j
k:
	bw = m.G0
	ay = bw - 48
	m.G0 = ay
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = base.B2i32(J == 0)
	p = bx
	f = ay
	goto l
m:
	az = by
	goto n
o:
	bz = m.G1
	if p != 0 {
		goto U
	}
	aA = 1
V:
	if aA == 0 {
		K = j
		goto d
	}
	bA = m.G1
	aB = 0
	if base.B2i32(bA == aB)|base.B2i32(o == aB) != 0 {
		goto W
	}
	q = j
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	K = q
d:
	bE = m.G1
	if bE != 0 {
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = bF
aa:
	aD = K
	v = aC
ab:
	bG = m.G1
	if bG == 0 {
		goto ac
	}
	S = aD
	y = v
	goto p
U:
	aA = bz
	goto V
W:
	m.StepsLeft = d - 1
	bB = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		F = j
		G = p
		H = u
		I = 0
		goto b
	}
	q = bB
	goto X
Y:
	if q != 0 {
		K = q
		goto d
	}
	aD = q
	v = 0
	goto ab
Z:
	aC = p
	goto aa
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aE == bH {
		goto ad
	}
	x = aE
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aJ
	cH = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = aK + 40
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = base.B2i32(bR == 2)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	T = aM
	z = aL
	A = aJ
	goto s
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = 0
	goto a
ad:
	w = b + 208
	L = b + 216
	N = b + 212
	aF = 0
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = bI - O
	if 1073741822 < aG {
		R = aF
		goto e
	}
	P = 1
	aH = aG << (uint(P) % 32)
	if uint32(aH) <= uint32(P) {
		goto ag
	}
	Q = aH
ah:
	if O != 0 {
		goto ai
	}
	m.StepsLeft = d - 1
	bK = Fn8127(m, Q)
	a = m.M
	d = m.StepsLeft
	r = bK
aj:
	if r == 0 {
		R = aF
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(L))) = r + (bL - bM)
	aI = 1
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(N))) = r + (bN-bO)<<(uint(aI)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	R = aI
e:
	if R == 0 {
		goto af
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	x = bP
	goto ae
ag:
	Q = P
	goto ah
ai:
	m.StepsLeft = d - 1
	bJ = Fn8130(m, O, Q)
	a = m.M
	d = m.StepsLeft
	r = bJ
	goto aj
q:
	aN = bS
	goto r
t:
	m.StepsLeft = d - 1
	bU = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	aO = 1
	bV = m.G1
	if bV == aO {
		F = T
		G = z
		H = A
		I = aO
		goto b
	}
	B = bU
	goto u
v:
	if B != 0 {
		U = B
		V = z
		W = A
		goto c
	}
	e = 0
	goto a
w:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Y == X {
		e = X
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	h = Y
	C = X
	Z = bY - 9
	goto x
y:
	switch Z {
	case 0:
		k = h
		a4 = C
		goto O
	default:
		au = h
		a9 = C
		goto Q
	case 7:
	}
	cI = *(*int64)(unsafe.Add(a, uint32(h)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h + 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	ab = aQ
	g = aa
	ac = aP
	goto z
A:
	m.StepsLeft = d - 1
	b2 = Fn893(m, b)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		F = ab
		G = g
		H = ac
		I = 2
		goto b
	}
	ad = b2
	goto B
C:
	if ad == 0 {
		e = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR == 0 {
		e = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = aS
	af = base.B2i32(17 < uint32(aS))
	goto D
E:
	if af == 0 {
		goto ak
	}
al:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ag = aU
	ah = base.B2i32(aU != b6)
	goto F
ak:
	aT = int32(1) << (uint(ae) % 32) & 197120
	if aT != 0 {
		a1 = aT
		as = g
		goto M
	}
	goto al
G:
	if ah == 0 {
		goto am
	}
	an = ag
an:
	*(*int32)(unsafe.Add(a, uint32(an))) = 13
	aZ = an + 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	ao = aZ
	goto H
am:
	D = b + 192
	E = b + 200
	ai = b + 196
	aV = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	aW = b8 - aj
	if 1073741822 < aW {
		am = aV
		goto f
	}
	ak = 1
	aX = aW << (uint(ak) % 32)
	if uint32(aX) <= uint32(ak) {
		goto ao
	}
	al = aX
ap:
	if aj != 0 {
		goto aq
	}
	m.StepsLeft = d - 1
	ca = Fn8127(m, al)
	a = m.M
	d = m.StepsLeft
	s = ca
ar:
	if s == 0 {
		am = aV
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s + (cb - cc)
	aY = 1
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = s + (cd-ce)<<(uint(aY)%32)
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	am = aY
f:
	if am == 0 {
		a0 = E
		ar = g
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	an = cf
	goto an
ao:
	al = ak
	goto ap
aq:
	m.StepsLeft = d - 1
	b9 = Fn8130(m, aj, al)
	a = m.M
	d = m.StepsLeft
	s = b9
	goto ar
I:
	ap = 1
	m.StepsLeft = d - 1
	ch = Fn632(m, b, c, ap, ap)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == ap {
		F = ao
		G = g
		H = ah
		I = 3
		goto b
	}
	aq = ch
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = ar
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 13
	m.StepsLeft = d - 1
	at = Fn8127(m, 1)
	a = m.M
	d = m.StepsLeft
	if at != 0 {
		a2 = 0
		*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(a2)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		bb = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bb
		a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = bb
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
		bc = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bc
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
		e = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e = as
	goto a
P:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a5 = cn - 4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co - 12
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	cq = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cJ
	cr = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cK = *(*int64)(unsafe.Add(a, uint32(k)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7 + 40
	a8 = 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs + a8
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = base.B2i32(ct == 2)
	e = a8
	goto a
R:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+216))
	av = cv - 12
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = av
	cw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+24))
	cL = *(*int64)(unsafe.Add(a, uint32(au)+16))
	cM = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16845364
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16780187
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ba
	goto S
T:
	m.G0 = f + 48
	m.StepsLeft = d
	return e
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS, aT, aU, aV, b int32
	var k, f, z, ac, P, Q, E, aW, aX, aY, aZ, a0, a1, a2, l, a3 int32
	var a4, F, a5, ad, a6, a7, e, a8, ae, a9, af, ba, bb, G, R, bc int32
	var bd, ag, be, g, bf, ah, ai, bg, aj, ak, bh, bi, H, S, bj, bk int32
	var bl, h, bm, al, bn, bo, am, T, bp, bq, br, x, bs, bt, I, bu int32
	var bv, bw, i, bx, an, by, bz, bA, J, bB, bC, bD, c, bE, ao, ap int32
	var bF, bG, bH, bI, D, bJ, aq, bK, bL, bM, U, bN, V, bO, bP, K int32
	var bQ, bR, bS, j, bT, ar, bU, bV, as, at, au, L, bW, bX, av, W int32
	var bY, bZ, b0, X, b1, b2, b3, N, b4, o, p, q, r, s, t, b5 int32
	var b6, b7, b8, b9, ca, u, cb, cc, cd int32
	var aw, ce, cf, Y, y, ax, cg, ay, Z, az, ch, aA, aa, aB, ci, aC int64
	var O, aD, cj, aE, ab, aF, ck, cl, aG, aH, A, B, aI, cm, cn, co int64
	var v, w int64
	C = 0
	aw = 0
	aJ = m.G1
	if aJ == 2 {
		goto b
	}
	b = l0
	k = l1
	f = l2
	z = l3
	ac = C
	P = C
	Q = C
	E = C
	Y = aw
	y = aw
c:
	aW = m.G1
	if aW == 2 {
		goto d
	}
	l = C
e:
	a3 = m.G1
	if a3 == 0 {
		goto f
	}
	F = ac
g:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(l == ad) != 0 {
		goto h
	}
	e = Q
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	G = F
	R = P
	Z = Y
k:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	g = G
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	H = R
	S = E
	aa = Z
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	h = H
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	T = S
	O = aa
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = T
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	I = g
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	i = h
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	J = I
	ab = O
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	c = J
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	D = i
	A = ab
	B = y
E:
	bJ = m.G1
	if D != 0 {
		goto F
	}
	aq = 1
G:
	if aq != 0 {
		goto H
	}
	V = D
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	K = k
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 7) != 0 {
		goto L
	}
	j = V
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	at = K
O:
	au = at
	L = j
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	W = au
R:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 8) != 0 {
		goto S
	}
	X = W
T:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 9) != 0 {
		goto U
	}
	N = b
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 48
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = *(*int64)(unsafe.Add(a, uint32(n)+32))
	cf = *(*int64)(unsafe.Add(a, uint32(n)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aO
	k = aV
	f = aP
	z = aQ
	ac = aR
	P = aS
	Q = aT
	E = aU
	Y = ce
	y = cf
	goto c
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = t
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = d
	return 0
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	l = a2
	goto e
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	F = a4
	goto g
h:
	m.StepsLeft = d - 1
	a6 = Fn4142(m, F, 48, 28)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = k
		p = F
		q = P
		r = Q
		s = E
		v = Y
		w = y
		t = 0
		goto a
	}
	e = a6
	goto i
j:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ax
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12288
	cg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cg
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 42
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = a9 << 15
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | ba&32767
	bb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = bb
	R = af
	Z = ay
	goto k
l:
	m.StepsLeft = d - 1
	bd = Fn4142(m, G, 43, 36)
	a = m.M
	d = m.StepsLeft
	ag = 1
	be = m.G1
	if be == ag {
		o = k
		p = G
		q = R
		r = e
		s = E
		v = Z
		w = y
		t = ag
		goto a
	}
	g = bd
	goto m
n:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = az
	*(*int64)(unsafe.Add(a, uint32(g+12))) = az
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ch
	aA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aA
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah + ai
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	ak = bg << 15
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak | bh&32767
	bi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = bi
	S = ak
	aa = aA
	goto o
p:
	m.StepsLeft = d - 1
	bk = Fn4142(m, H, 48, 28)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = k
		p = g
		q = H
		r = e
		s = S
		v = aa
		w = y
		t = 2
		goto a
	}
	h = bk
	goto q
r:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aB
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12288
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ci
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 134
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	am = bn&32767 | bo<<15
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	T = am
	O = aC
	goto s
t:
	m.StepsLeft = d - 1
	bq = Fn740(m, b, g, h)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = k
		p = g
		q = h
		r = e
		s = T
		v = O
		w = y
		t = 3
		goto a
	}
	x = bq
	goto u
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I = bt
	goto w
x:
	m.StepsLeft = d - 1
	bv = Fn4142(m, I, 48, 28)
	a = m.M
	d = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = k
		p = I
		q = h
		r = e
		s = x
		v = O
		w = y
		t = 4
		goto a
	}
	i = bv
	goto y
z:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aD
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cj
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 38
	an = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an + 1
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = by&32767 | bz<<15
	bA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = bA
	ab = aE
	goto A
B:
	m.StepsLeft = d - 1
	bC = Fn4142(m, J, 79, 52)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		o = k
		p = J
		q = i
		r = e
		s = x
		v = ab
		w = y
		t = 5
		goto a
	}
	c = bC
	goto C
D:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aF
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	ck = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cl
	ao = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG&32767 | bF<<15
	aH = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aH
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bI = bH & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bI)
	D = base.B2i32(k == ap)
	A = aG
	B = aH
	goto E
F:
	aq = bJ
	goto G
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
	U = D
Y:
	bN = m.G1
	if bN == 0 {
		au = k
		L = U
		goto P
	}
	V = U
	goto I
X:
	m.StepsLeft = d - 1
	bL = Fn815(m, b, k, e, z)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = k
		p = c
		q = D
		r = e
		s = x
		v = A
		w = B
		t = 6
		goto a
	}
	U = bL
	goto Y
J:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = bP
	goto K
L:
	m.StepsLeft = d - 1
	bR = Fn4142(m, K, 78, 44)
	a = m.M
	d = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		o = K
		p = c
		q = V
		r = e
		s = x
		v = A
		w = B
		t = 7
		goto a
	}
	j = bR
	goto M
N:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 19968
	cm = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	ar = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bU&32767 | bV<<15
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = B
	at = as
	goto O
Q:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	av = bX | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(av)
	W = av
	goto R
S:
	m.StepsLeft = d - 1
	bZ = Fn753(m, b, x, f)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = W
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 8
		goto a
	}
	X = bZ
	goto T
U:
	m.StepsLeft = d - 1
	b2 = Fn754(m, b, L, X, z)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = X
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 9
		goto a
	}
	N = b2
	goto V
W:
	if N != 0 {
		goto Z
	}
aa:
	m.StepsLeft = d
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	co = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = co
	goto aa
}
func Fn999(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, da, db, dc, dd, de, E, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var h, bX, aB, aC, aD, bY, aE, aF, aG, do, dp, dq, dr, ds, dt, du int32
	var o, dv, dw, bZ, aH, C, dx, bp, b0, bq, N, b1, T, O, l, I int32
	var dy, aI, U, aJ, dz, b2, br, dA, b3, dB, dC, aK, dD, dE, dF, dG int32
	var dH, aL, dI, dJ, dK, dL, J, V, al, b4, dM, dN, dO, dP, dQ, dR int32
	var dS, bs, dT, W, dU, dV, b5, b6, b7, aM, aN, dW, bt, b8, dX, b9 int32
	var dY, dZ, d0, ca, d1, cb, aO, aP, d2, d3, bu, d4, cc, d5, d6, cd int32
	var ce, cf, cg, d7, d8, d9, ea, eb, ec, aQ, ed, ee, ef, ch, ci, eg int32
	var am, eh, cj, aR, k, p, ei, ck, ej, ek, aS, aT, el, cl, r, F int32
	var n, g, em, en, cm, cn, bv, co, cp, aU, aV, aW, eo, ep, eq, bw int32
	var er, P, Q, X, Y, es, an, et, cq, bx, cr, cs, aX, aY, ao, aZ int32
	var eu, by, ct, cu, a0, a1, a2, ev, ew, ex, bz, ey, G, R, K, S int32
	var ez, eA, cv, cw, a3, ap, eB, a4, bA, a5, a6, a7, eC, eD, eE, bB int32
	var eF, aq, ar, as, a8, eG, bC, eH, eI, eJ, cx, i, j, c, e, d int32
	var f, eK, bD, bE, at, au, eL, cy, eM, eN, eO, a9, eP, eQ, eR, eS int32
	var eT, ba, eU, eV, eW, eX, L, Z, av, cz, eY, eZ, e0, e1, e2, e3 int32
	var e4, bF, e5, aa, e6, e7, cA, cB, cC, bb, bc, e8, bG, cD, e9, cE int32
	var fa, fb, fc, cF, fd, cG, bd, be, fe, ff, bH, fg, cH, fh, fi, cI int32
	var cJ, cK, cL, fj, fk, fl, fm, fn, fo, bf, fp, fq, fr, cM, fs, q int32
	var ft, cN, cO, cP, fu, cQ, cR, fv, fw, bg, fx, aw, fy, fz, fA, bh int32
	var bi, fB, fC, fD, cS, fE, fF, bj, fG, cT, fH, fI, fJ, fK, fL, bI int32
	var fM, fN, fO, B, ax, ay, fP, fQ, fR, fS, fT, fU, fV, ab, fW, bJ int32
	var fX, fY, cU, cV, cW, bK, fZ, cX, f0, f1, f2, cY, f3, ac, f4, f5 int32
	var bk, f6, f7, cZ, c0, f8, ad, f9, ga, gb, c1, gc, gd, bl, ge, gf int32
	var gg, bm, gh, gi, bL, gj, gk, gl, az, aA, gm, gn, gp, gq, gr, gs int32
	var bM, gt, gu, gv, gw, bn, bN, bO, gx, ae, af, ag, ah, ai, aj, ak int32
	var gy, gz, gA, bP, bQ, bR, bS, bT, bU, bV, gB, gC, bo, gD, gE, gF int32
	var c2, c3, c4, c5, c6, c7, c8, c9, gG, gH, bW, gI, gJ, gK, s, t int32
	var u, v, w, x, y, z, A, gL, gM, gN, gO, gP, gQ, H, gR, gS int32
	var gT int32
	var gU int64
	D = 0
	da = m.G1
	if da == 2 {
		goto r
	}
	h = l0
	bX = D
	aB = D
	aC = D
	aD = D
	bY = D
	aE = D
	aF = D
	aG = D
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	o = D
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	aH = bX
	C = bY
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	b0 = aH
y:
	bq = b0
	N = aB
	b1 = aC
	T = aD
	O = aE
	l = aF
	I = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto A
	}
	U = bq
	aJ = b1
B:
	dz = m.G1
	if U != 0 {
		goto C
	}
	b2 = 1
D:
	br = 0
	dA = m.G1
	if base.B2i32(dA == br)|base.B2i32(o == br) != 0 {
		goto E
	}
	b3 = br
F:
	if b3 != 0 {
		goto G
	}
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	am = aJ
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	aR = U
	k = am
	p = T
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	r = aR
	F = N
	n = O
	g = I
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	aU = r
	aV = F
	aW = l
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 2) != 0 {
		goto Q
	}
	bw = p
R:
	er = m.G1
	if er == 0 {
		i = aU
		j = aV
		c = bw
		e = n
		d = aW
		f = g
		goto a
	}
	P = aU
	Q = aV
	X = bw
	Y = aW
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	aX = P
	aY = Q
	ao = X
	aZ = Y
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	a0 = aX
	a1 = aY
	a2 = aZ
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bz = ao
Y:
	ey = m.G1
	if ey == 0 {
		i = a0
		j = a1
		c = bz
		e = n
		d = a2
		f = g
		goto a
	}
	G = a0
	R = a1
	K = bz
	S = a2
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	a3 = R
	ap = n
ab:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	a5 = G
	a6 = a3
	a7 = S
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(o == 4) != 0 {
		goto ae
	}
	bB = K
af:
	eF = m.G1
	if eF == 0 {
		i = a5
		j = a6
		c = bB
		e = ap
		d = a7
		f = g
		goto a
	}
	aq = a5
	ar = a6
	as = bB
	a8 = a7
e:
	eG = m.G1
	if eG != 0 {
		goto ag
	}
	bC = 2
ah:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(o == 5) != 0 {
		goto ai
	}
	cx = as
aj:
	i = aq
	j = ar
	c = cx
	e = ap
	d = bC
	f = g
a:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = i
	au = j
al:
	eL = m.G1
	if at != 0 {
		goto am
	}
	cy = 1
an:
	if cy != 0 {
		goto ao
	}
ap:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(o == 7) != 0 {
		goto aq
	}
	q = at
ar:
	ft = m.G1
	if ft == 0 {
		goto as
	}
	cP = au
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bh = cP
	bi = e
av:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 8) != 0 {
		goto aw
	}
	cS = k
ax:
	fE = m.G1
	if fE == 0 {
		goto ay
	}
	bj = cS
az:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 9) != 0 {
		goto aA
	}
aB:
	bn = bh
	bN = bj
	bO = bi
j:
	gx = m.G1
	if gx == 0 {
		goto aC
	}
	ae = q
	af = bn
	ag = bN
	ah = c
	ai = bO
	aj = d
	ak = f
d:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	gA = m.G1
	if gA == 0 {
		goto aF
	}
	bP = ae
	bQ = af
	bR = ag
	bS = ah
	bT = ai
	bU = aj
	bV = ak
aG:
	gB = m.G1
	if gB == 0 {
		goto aH
	}
	bo = h
aI:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(o == 11) != 0 {
		goto aJ
	}
aK:
	gF = m.G1
	if gF == 0 {
		goto aL
	}
	c2 = bo
	c3 = bP
	c4 = bQ
	c5 = bR
	c6 = bS
	c7 = bT
	c8 = bU
	c9 = bV
aM:
	gG = m.G1
	if gG == 0 {
		goto aN
	}
	bW = c2
aO:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(o == 12) != 0 {
		goto aP
	}
aQ:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 36
	de = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h = df
	bX = dg
	aB = dh
	aC = di
	aD = dn
	bY = dj
	aE = dk
	aF = dl
	aG = dm
	goto s
b:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = A
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = z
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 36
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	o = du
	goto u
v:
	dw = m.G0
	bZ = dw - 32
	m.G0 = bZ
	aH = base.B2i32(h == 0)
	C = bZ
	goto w
x:
	if aH != 0 {
		ae = aH
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	bp = h & 3
	if bp != 0 {
		ae = bp
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	b0 = bp
	goto y
A:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&2048 != 0 {
		ae = bq
		af = N
		ag = aI
		ah = T
		ai = O
		aj = l
		ak = I
		goto d
	}
	U = base.B2i32(aI&16415 != 16389)
	aJ = aI
	goto B
C:
	b2 = dz
	goto D
E:
	b3 = b2
	goto F
G:
	m.StepsLeft = b - 1
	Fn5838(m, h)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = 0
		goto b
	}
	goto H
I:
	aK = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	J = h
	V = 17277756
	al = aK
	b4 = aK
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bs = aK
aV:
	dT = m.G1
	if dT != 0 {
		goto aW
	}
	W = base.B2i32(J == 0)
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	b7 = aK
	aM = al
	aN = W
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	dX = m.G1
	b9 = 0
	if base.B2i32(dX == b9)|base.B2i32(bs == b9) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aO = aM
	aP = aN
f:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	bu = V
a8:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(bs == 1) != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ci = 1
	eg = m.G1
	if eg == ci {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = ci
		goto b
	}
	am = ch
	goto J
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = dI
	V = dJ
	al = dL
	b4 = dK
	goto aT
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = cg
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ce
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	ch = 0
	goto k
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bs = dS
	goto aV
aW:
	W = b4
	goto aX
aY:
	if W != 0 {
		aO = al
		aP = W
		goto f
	}
	if J&3 != 0 {
		aO = al
		aP = W
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV&31 != 12 {
		aO = al
		aP = W
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	b6 = b5 & -2
	b7 = b6
	aM = b5
	aN = b6
	goto aZ
a0:
	bt = b7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bt {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if b8 != 0 {
		bt = b8
		goto bc
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2295(m, aN, V)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = V
		ce = aM
		cf = aN
		cg = 0
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ca = J + 20
	if aM&1 != 0 {
		goto bd
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = d1
be:
	ch = cb
	goto k
bd:
	cb = ca
	goto be
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	bu = d3
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2296(m, J, bu)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d5 = m.G1
	if d5 == cc {
		cd = bu
		ce = aO
		cf = aP
		cg = cc
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if am == 0 {
		bP = U
		bQ = N
		bR = am
		bS = T
		bT = O
		bU = l
		bV = I
		goto aG
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = base.B2i32(cj == 2)
	k = cj
	p = 0
	goto L
M:
	if aR != 0 {
		i = aR
		j = N
		c = p
		e = O
		d = l
		f = I
		goto a
	}
	ck = k + 16
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ej&32 != 0 {
		goto bf
	}
	aS = ck
bg:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	el = base.B2i32(aT <= 0)
	if aT <= 0 {
		i = aS
		j = aT
		c = p
		e = el
		d = l
		f = I
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	r = aS
	F = aT
	n = cl
	g = cl - 239
	goto N
bf:
	ek = *(*int32)(unsafe.Add(a, uint32(ck)))
	aS = ek
	goto bg
O:
	switch g {
	case 0:
		P = r
		Q = F
		X = p
		Y = l
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	case 15:
		aX = r
		aY = F
		ao = p
		aZ = l
		goto U
	case 16:
		G = r
		R = F
		K = p
		S = l
		goto Z
	default:
	}
	if n != 0 {
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	en = base.B2i32(uint32(F) < 4)
	if uint32(F) < 4 {
		i = r
		j = en
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cm != 0 {
		i = r
		j = cm
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bv = base.B2i32(cn != 254)
	if cn != 254 {
		i = r
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	cp = base.B2i32(co != 255)
	if co != 255 {
		i = cp
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	aU = cp
	aV = bv
	aW = 4
	goto P
Q:
	m.StepsLeft = b - 1
	ep = Fn1844(m, 16907969)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = h
		t = aU
		u = aV
		v = k
		w = p
		x = n
		y = aW
		z = g
		A = 2
		goto b
	}
	bw = ep
	goto R
T:
	an = base.B2i32(Q == 1)
	if Q == 1 {
		i = P
		j = Q
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	et = base.B2i32(uint32(Q) < 3)
	if uint32(Q) < 3 {
		i = P
		j = et
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	bx = base.B2i32(cq != 187)
	if cq != 187 {
		i = P
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	cs = base.B2i32(cr != 191)
	if cr != 191 {
		i = cs
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	i = cs
	j = bx
	c = 1
	e = an
	d = 3
	f = g
	goto a
V:
	by = base.B2i32(aY == 1)
	if aY == 1 {
		i = aX
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cu = base.B2i32(ct != 255)
	if ct != 255 {
		i = cu
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	a0 = cu
	a1 = by
	a2 = 2
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn1844(m, 16907952)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = h
		t = a0
		u = a1
		v = k
		w = ao
		x = n
		y = a2
		z = g
		A = 3
		goto b
	}
	bz = ew
	goto Y
aa:
	eA = base.B2i32(R == 1)
	if R == 1 {
		i = G
		j = R
		c = K
		e = eA
		d = S
		f = g
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cw = base.B2i32(cv != 254)
	if cv != 254 {
		i = G
		j = R
		c = K
		e = cw
		d = S
		f = g
		goto a
	}
	a3 = base.B2i32(uint32(R) < 4)
	ap = cw
	goto ab
ac:
	if a3 != 0 {
		aq = G
		ar = a3
		as = K
		a8 = S
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if a4 != 0 {
		aq = G
		ar = a4
		as = K
		a8 = S
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if bA != 0 {
		aq = bA
		ar = a4
		as = K
		a8 = S
		goto e
	}
	a5 = bA
	a6 = a4
	a7 = 4
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn1844(m, 16903519)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		s = h
		t = a5
		u = a6
		v = k
		w = K
		x = ap
		y = a7
		z = g
		A = 4
		goto b
	}
	bB = eD
	goto af
ag:
	bC = a8
	goto ah
ai:
	m.StepsLeft = b - 1
	eI = Fn1844(m, 16903502)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		s = h
		t = aq
		u = ar
		v = k
		w = as
		x = ap
		y = bC
		z = g
		A = 5
		goto b
	}
	cx = eI
	goto aj
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = bD & 2048
	if bE != 0 {
		ae = bD
		af = bE
		ag = k
		ah = c
		ai = e
		aj = d
		ak = f
		goto d
	}
	at = base.B2i32(bD&16415 != 16389)
	au = bE
	goto al
am:
	cy = eL
	goto an
ao:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 6) != 0 {
		goto bh
	}
bi:
	goto ap
bh:
	m.StepsLeft = b - 1
	Fn5838(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 6
		goto b
	}
	goto bi
aq:
	a9 = 0
	eP = m.G1
	if eP == 2 {
		goto bj
	}
	L = h
	Z = 17277756
	av = a9
	cz = a9
bk:
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	bF = a9
bm:
	e5 = m.G1
	if e5 != 0 {
		goto bn
	}
	aa = base.B2i32(L == 0)
bo:
	e6 = m.G1
	if e6 == 0 {
		goto bp
	}
	cC = a9
	bb = av
	bc = aa
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
bs:
	e9 = m.G1
	cE = 0
	if base.B2i32(e9 == cE)|base.B2i32(bF == cE) != 0 {
		goto bt
	}
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bd = bb
	be = bc
g:
	fe = m.G1
	if fe == 0 {
		goto by
	}
	bH = Z
bz:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
bB:
	fi = m.G1
	if fi == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 7
		goto b
	}
	q = cM
	goto ar
bj:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	eV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	L = eU
	Z = eV
	av = eX
	cz = eW
	goto bk
n:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cL
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cJ
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cM = 0
	goto m
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bF = e4
	goto bm
bn:
	aa = cz
	goto bo
bp:
	if aa != 0 {
		bd = av
		be = aa
		goto g
	}
	if L&3 != 0 {
		bd = av
		be = aa
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7&31 != 12 {
		bd = av
		be = aa
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L+16)))
	cB = cA & -2
	cC = cB
	bb = cA
	bc = cB
	goto bq
br:
	bG = cC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bG {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	if cD != 0 {
		bG = cD
		goto bD
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2295(m, bc, Z)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cI = Z
		cJ = bb
		cK = bc
		cL = 0
		goto n
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cF = L + 20
	if bb&1 != 0 {
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fd
bF:
	cM = cG
	goto m
bE:
	cG = cF
	goto bF
by:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = ff
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2296(m, L, bH)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fh = m.G1
	if fh == cH {
		cI = bH
		cJ = bd
		cK = be
		cL = cH
		goto n
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if q == 0 {
		c2 = h
		c3 = q
		c4 = au
		c5 = k
		c6 = c
		c7 = e
		c8 = d
		c9 = f
		goto aM
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(k != cN)
	if k != cN {
		bq = q
		N = cO
		b1 = k
		T = c
		O = e
		l = d
		I = f
		goto z
	}
	cP = cO
	goto at
au:
	if c == 0 {
		goto bG
	}
	cQ = 0
	if c < cQ {
		bg = cQ
		goto o
	}
	cR = c & 16777215
	fv = *(*int32)(unsafe.Add(a, _consts[2]))
	if fv <= cR {
		bg = 0
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[3])))
	bg = fw
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fx&2 == 0 {
		bn = bg
		bN = k
		bO = e
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	if aw != 2 {
		goto bH
	}
bI:
	bh = bg
	bi = aw
	goto av
bG:
	bn = 0
	bN = k
	bO = e
	goto j
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aw)))
	fA = int32(uint32(fz)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(fA)
	goto bI
aw:
	m.StepsLeft = b - 1
	fC = Fn1872(m, k, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		s = h
		t = q
		u = bh
		v = k
		w = c
		x = bi
		y = d
		z = f
		A = 8
		goto b
	}
	cS = fC
	goto ax
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fF
	gU = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gU
	bj = C + 8
	goto az
aA:
	cT = 0
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	B = h
	ax = q
	ay = bj
bK:
	fP = m.G1
	if fP == 2 {
		goto bL
	}
	ab = cT
bM:
	fW = m.G1
	if fW != 0 {
		goto bN
	}
	bJ = base.B2i32(B == 0)
bO:
	fX = m.G1
	fY = m.G1
	if fY != 0 {
		goto bP
	}
	if bJ != 0 {
		ad = B
		goto h
	}
	if B&3 != 0 {
		ad = B
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if cU&2048 != 0 {
		ad = B
		goto h
	}
	cV = base.B2i32(cU&16415 != 16389)
bQ:
	if cV != 0 {
		goto bR
	}
	cW = 1
bS:
	bK = 0
	fZ = m.G1
	if base.B2i32(fZ == bK)|base.B2i32(ab == bK) != 0 {
		goto bT
	}
	cX = bK
bU:
	if cX != 0 {
		goto bV
	}
bW:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ab == 1) != 0 {
		goto bX
	}
	ac = B
bY:
	f4 = m.G1
	if f4 == 0 {
		goto bZ
	}
	ad = ac
h:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ab == 2) != 0 {
		goto b0
	}
b1:
	gb = m.G1
	if gb == 0 {
		goto b2
	}
	c1 = ad
b3:
	gc = m.G1
	if gc == 0 {
		goto b4
	}
	bl = c1
b5:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(ab == 3) != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
	bm = bl
i:
	gh = m.G1
	if gh == 0 {
		goto b9
	}
	bL = bm
ca:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ab == 4) != 0 {
		goto cb
	}
cc:
	gl = m.G1
	if gl == 0 {
		goto cd
	}
p:
	gw = m.G1
	if gw == 1 {
		s = h
		t = q
		u = bh
		v = bj
		w = c
		x = bi
		y = d
		z = f
		A = 9
		goto b
	}
	goto aB
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI)))
	fN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	B = fM
	ax = fN
	ay = fO
	goto bK
c:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aA
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ay
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto p
bL:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ab = fV
	goto bM
bN:
	bJ = cT
	goto bO
bP:
	cV = bJ
	goto bQ
bR:
	cW = fX
	goto bS
bT:
	cX = cW
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5838(m, B)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		az = B
		aA = 0
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	f2 = Fn2297(m, B, 17277756)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f3 = m.G1
	if f3 == cY {
		az = B
		aA = cY
		goto c
	}
	ac = f2
	goto bY
bZ:
	if ac == 0 {
		c1 = ac
		goto b3
	}
	f5 = base.B2i32(ac != ax)
	if ac != ax {
		bm = f5
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk == 2 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f6 != bk {
		bm = bk
		goto i
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if f7 != 1 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f8 = base.B2i32(cZ != c0)
	if cZ != c0 {
		bm = f8
		goto i
	}
q:
	goto p
b0:
	m.StepsLeft = b - 1
	Fn2379(m, ad)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		az = ad
		aA = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gd = *(*int32)(unsafe.Add(a, _consts[4]))
	bl = gd
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2269(m, bl, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		az = bl
		aA = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gi = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = gi
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2269(m, bL, 16879665, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		az = bL
		aA = 4
		goto c
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn
	m.G0 = C + 32
	m.StepsLeft = b
	return q
aD:
	m.StepsLeft = b - 1
	Fn2379(m, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		s = h
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = 10
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gC = *(*int32)(unsafe.Add(a, _consts[4]))
	bo = gC
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2269(m, bo, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		s = bo
		t = bP
		u = bQ
		v = bR
		w = bS
		x = bT
		y = bU
		z = bV
		A = 11
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gH = *(*int32)(unsafe.Add(a, _consts[4]))
	bW = gH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2269(m, bW, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = bW
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = 12
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1278(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dU, dV, dW, dX, dY, I, dZ, d0, d1, d2, d3, c, bR, bS, v int32
	var bT, d4, d5, d6, d7, d8, d9, ea, d, eb, ec, bU, bV, al, am, w int32
	var ed, bW, ee, bX, J, ef, eg, eh, ei, ej, K, ek, el, em, en, eo int32
	var an, bY, bZ, b0, b1, ep, eq, er, es, et, eu, ev, ao, ew, ex, b2 int32
	var b3, b4, aV, ey, ez, L, N, O, ap, eA, b5, aq, eB, b6, eC, eD int32
	var P, eE, b7, x, b8, eF, b9, ar, eG, eH, ca, eI, y, eJ, aW, eK int32
	var cb, eL, eM, aX, eN, eO, cc, eP, aY, aZ, a0, a1, eQ, eR, eS, eT int32
	var eU, eV, Q, eW, eX, eY, cd, eZ, o, e0, ce, e1, e2, cf, a2, e3 int32
	var e4, as, e5, e6, cg, a3, ch, e7, ci, a4, e8, at, p, e9, fa, fb int32
	var a5, cj, fc, au, l, fd, fe, av, ff, ck, fg, fh, fi, fj, fk, cl int32
	var fl, fm, r, z, fn, fo, fp, fq, fr, fs, ft, cm, fu, cn, fv, fw int32
	var co, fx, fy, fz, fA, fB, fC, fD, fE, cp, fF, fG, fH, cq, cr, fI int32
	var cs, fJ, fK, ct, cu, aw, fL, s, fM, fN, fO, cv, fP, fQ, ax, fR int32
	var fS, ay, fT, fU, fV, fW, az, fX, fY, fZ, aA, cw, cx, cy, a6, a7 int32
	var f0, R, f1, f2, f3, f4, f5, S, f6, f7, f8, f9, ga, aB, cz, cA int32
	var cB, cC, gb, gc, gd, ge, gf, gg, gh, aC, gi, gj, cD, cE, cF, a8 int32
	var gk, gl, T, U, V, aD, gm, cG, aE, gn, cH, gp, gq, W, gr, cI int32
	var A, cJ, gs, cK, aF, gt, gu, cL, gv, B, gw, a9, gx, cM, gy, gz int32
	var ba, gA, gB, cN, gC, bb, bc, bd, be, gD, gE, gF, gG, gH, gI, X int32
	var gJ, gK, gL, cO, gM, k, gN, cP, gO, cQ, cR, gP, bf, cS, Y, gQ int32
	var cT, cU, bg, gR, gS, gT, bh, cV, gU, cW, cX, gV, bi, gW, cY, cZ int32
	var c0, c1, bj, aG, bk, aH, gX, bl, gY, aI, bm, gZ, bn, g0, g1, g2 int32
	var g3, g4, c2, g5, g6, Z, c3, g7, g8, g9, ha, hb, hc, hd, bo, he int32
	var hf, c4, aa, c5, hg, hh, c6, hi, hj, hk, hl, bp, hm, c7, hn, ho int32
	var c8, c9, hp, hq, hr, hs, ht, hu, da, hv, hw, hx, hy, hz, C, bq int32
	var br, bs, hA, ab, hB, hC, hD, hE, hF, ac, hG, hH, hI, hJ, hK, aJ int32
	var db, dc, dd, de, hL, hM, hN, hO, hP, hQ, hR, aK, hS, hT, df, dg int32
	var dh, bt, hU, hV, ad, ae, af, aL, hW, di, aM, hX, dj, hY, hZ, ag int32
	var h0, dk, D, dl, h1, dm, aN, h2, h3, dn, h4, E, h5, bu, h6, do int32
	var h7, h8, bv, h9, ia, dp, ib, bw, bx, by, bz, ic, id, ie, ig, ih int32
	var ii, ah, ij, ik, il, dq, im, q, in, dr, io, ip, ds, t, bA, aO int32
	var dt, iq, bB, du, ir, ai, bC, is, it, iu, bD, dv, iv, iw, dw, ix int32
	var u, aP, n, aQ, iy, aR, iz, iA, iB, iC, iD, bE, iE, iF, iG, j int32
	var dx, dy, iH, iI, iJ, iK, iL, iM, iN, dz, iO, dA, aS, bF, dB, iP int32
	var dC, dD, bG, aT, iQ, dE, bH, iR, dF, iS, iT, bI, iU, iV, iW, iX int32
	var dG, dH, F, bJ, iY, dI, iZ, bK, dJ, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, bL, i9, ja, jb, aj, jc, bM, jd, dK, bN, bO, je, bP, bQ int32
	var jf, dL, G, dM, jg, jh, ji, jj, dN, dO, dP, dQ, aU, dR, jk, dS int32
	var jl, jm, dT, jn, jo, e, f, g, h, i, jp, jq, jr, js, jt, ju int32
	var ak, jv, jw, jx int32
	H = 0
	dU = m.G1
	if dU == 2 {
		goto s
	}
	c = l0
	bR = H
	bS = H
	v = H
	bT = H
t:
	d4 = m.G1
	if d4 == 2 {
		goto u
	}
	d = H
v:
	eb = m.G1
	if eb == 0 {
		goto w
	}
	al = bR
	am = bS
	w = bT
x:
	ed = m.G1
	if al != 0 {
		goto y
	}
	bW = 1
z:
	if bW != 0 {
		goto A
	}
	a2 = am
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	as = al
D:
	e5 = m.G1
	if e5 == 0 {
		goto E
	}
	at = as
	p = a2
F:
	e9 = m.G1
	if e9 == 0 {
		goto G
	}
	au = at
	l = v
H:
	fd = m.G1
	if fd == 0 {
		goto I
	}
	av = au
J:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	cs = p
L:
	fJ = m.G1
	if fJ == 0 {
		goto M
	}
	ct = cs
N:
	cu = av
	aw = ct
O:
	fL = m.G1
	if fL != 0 {
		goto P
	}
	s = w + 12
Q:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	cv = aw
S:
	fP = m.G1
	if fP == 0 {
		goto T
	}
	ax = cv
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
	ay = ax
W:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 3) != 0 {
		goto X
	}
Y:
	fV = m.G1
	if fV == 0 {
		goto Z
	}
	az = ay
aa:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 4) != 0 {
		goto ab
	}
ac:
	fZ = m.G1
	if fZ == 0 {
		goto ad
	}
	cx = s
	cy = az
ae:
	a6 = cx
	a7 = cy
af:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto ag
	}
	k = a7
ah:
	gN = m.G1
	if gN == 0 {
		goto ai
	}
	cS = a6
	Y = k
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	bg = cS
al:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 6) != 0 {
		goto am
	}
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	cZ = bg
	c0 = Y
	c1 = l
ap:
	bj = c
	aG = cZ
	bk = c0
	aH = c1
i:
	gX = m.G1
	if gX == 0 {
		goto aq
	}
	aI = bj
	bm = bk
ar:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
at:
	hz = m.G1
	if hz == 0 {
		goto au
	}
	C = aI
	bq = aG
	br = bm
	bs = aH
av:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(d == 8) != 0 {
		goto aw
	}
	q = br
ax:
	in = m.G1
	if in == 0 {
		goto ay
	}
	t = C
	bA = bq
	aO = q
	dt = bs
az:
	iq = m.G1
	if iq == 0 {
		goto aA
	}
	ai = bA
	bC = dt
aB:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	iu = m.G1
	if iu == 0 {
		goto aE
	}
	u = t
	aP = ai
	n = aO
	aQ = bC
j:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	bM = aQ
aG:
	jd = m.G1
	if jd == 0 {
		goto aH
	}
	bN = aP
	bO = bM
aI:
	je = m.G1
	if je == 0 {
		goto aJ
	}
	G = bN
	dM = bO
aK:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	ji = m.G1
	if ji != 0 {
		goto aN
	}
	jj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dN = 16384
	if dN <= G {
		goto aO
	}
	dO = G
aP:
	dP = jj
	dQ = dO
aQ:
	aU = dP
	dR = dQ
aR:
	jk = m.G1
	if jk == 0 {
		goto aS
	}
b:
	jo = m.G1
	if jo == 0 {
		goto aT
	}
aU:
	m.StepsLeft = b
	return
s:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = dZ
	bR = d0
	bS = d3
	v = d1
	bT = d2
	goto t
a:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = i
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = w
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 20
	m.StepsLeft = b
	return
u:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	d = ea
	goto v
w:
	ec = m.G0
	bU = ec - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = base.B2i32(bV != 2)
	am = bV
	w = bU
	goto x
y:
	bW = ed
	goto z
A:
	ee = m.G1
	bX = 0
	if base.B2i32(ee == bX)|base.B2i32(d == bX) != 0 {
		goto aV
	}
	o = am
aW:
	e0 = m.G1
	if e0 == 0 {
		goto aX
	}
	a2 = o
	goto B
aV:
	J = 0
	ef = m.G1
	if ef == 2 {
		goto aY
	}
	an = 1024
	bY = J
	bZ = J
	b0 = J
	b1 = J
aZ:
	ep = m.G1
	if ep == 2 {
		goto a0
	}
	ao = J
a1:
	ew = m.G1
	if ew == 0 {
		goto a2
	}
	L = bY
	N = bZ
	O = b0
	ap = b1
a3:
	eA = m.G1
	if eA == 0 {
		goto a4
	}
	aq = an
a5:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(ao == b6) != 0 {
		goto a6
	}
	P = L
a7:
	eE = m.G1
	if eE == 0 {
		goto a8
	}
	x = aq
	b8 = P
a9:
	eF = m.G1
	if eF == 0 {
		goto ba
	}
	ar = b8
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(ao == 1) != 0 {
		goto bc
	}
	y = ar
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	aW = N
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ao == 2) != 0 {
		goto bg
	}
	aX = x
bh:
	eN = m.G1
	if eN == 0 {
		goto bi
	}
bj:
	cc = y
bk:
	eP = m.G1
	if eP == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = m.G1
	if eZ == 1 {
		e = c
		f = al
		g = am
		h = v
		i = 0
		goto a
	}
	o = cd
	goto aW
aY:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	el = *(*int32)(unsafe.Add(a, uint32(K)+8))
	em = *(*int32)(unsafe.Add(a, uint32(K)+12))
	en = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = ek
	bY = eo
	bZ = el
	b0 = em
	b1 = en
	goto aZ
f:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a1
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ap
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	cd = 0
	goto k
a0:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ao = ev
	goto a1
a2:
	ex = m.G0
	b2 = ex - 16
	m.G0 = b2
	b3 = an + 17
	b4 = 24
	if uint32(b4) < uint32(b3) {
		goto bm
	}
	aV = b4
bn:
	m.StepsLeft = b - 1
	ey = Fn2854(m, aV)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, _consts[5]))
	L = base.B2i32(ey == 0)
	N = aV
	O = b2
	ap = ez
	goto a3
bm:
	aV = b3
	goto bn
a4:
	if L != 0 {
		x = an
		b8 = L
		goto a9
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b5
	aq = b5
	goto a5
a6:
	m.StepsLeft = b - 1
	eC = Fn2738(m, aq, ap, 5, N)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = aq
		aZ = L
		a0 = N
		a1 = 0
		goto f
	}
	P = eC
	goto a7
a8:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(P+16))) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(P+12))) = b7
	cc = P
	goto bk
ba:
	b9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b9
	ar = b9
	goto bb
bc:
	m.StepsLeft = b - 1
	eH = Fn2738(m, ar, ap, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eI = m.G1
	if eI == ca {
		aY = x
		aZ = ar
		a0 = N
		a1 = ca
		goto f
	}
	y = eH
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aW = y + 16
	goto bf
bg:
	cb = 1
	m.StepsLeft = b - 1
	eL = Fn2890(m, x, cb)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == cb {
		aY = x
		aZ = y
		a0 = aW
		a1 = 2
		goto f
	}
	aX = eL
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(eO)
	goto bj
bl:
	m.G0 = O + 16
	cd = cc
	goto k
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	ce = o + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if e1&32 != 0 {
		goto bo
	}
	cf = ce
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
	if o == 0 {
		goto l
	}
	if o&3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
l:
	goto b
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = e2
	goto bp
C:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	as = e4 & 16
	goto D
E:
	if as != 0 {
		u = c
		aP = as
		n = a2
		aQ = v
		goto j
	}
	e6 = m.G0
	cg = 16
	a3 = e6 - cg
	m.G0 = a3
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = ch
	e7 = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	ci = Fn6862(m, e7)
	a = m.M
	b = m.StepsLeft
	m.G0 = a3 + cg
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e8 = base.B2i32(base.B2i32(ci != 0) == 0)
	if base.B2i32(ci != 0) == 0 {
		u = c
		aP = e8
		n = a4
		aQ = v
		goto j
	}
	at = base.B2i32(a4 == 2)
	p = a4
	goto F
G:
	if at != 0 {
		C = c
		bq = at
		br = p
		bs = v
		goto av
	}
	fa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = fa - fb
	cj = base.B2i32(a5 < 16384)
	if a5 < 16384 {
		t = c
		bA = a5
		aO = p
		dt = cj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	au = fc & 32
	l = cj
	goto H
I:
	if au != 0 {
		cu = au
		aw = p
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, _consts[5]))
	av = fe
	goto J
K:
	ck = 0
	fg = m.G1
	if fg == 2 {
		goto bq
	}
	r = p
	z = av
br:
	fn = m.G1
	if fn == 2 {
		goto bs
	}
	cm = ck
bt:
	fu = m.G1
	if fu != 0 {
		goto bu
	}
	cn = base.B2i32(r == 0)
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
bx:
	fw = m.G1
	co = 0
	if base.B2i32(fw == co)|base.B2i32(cm == co) != 0 {
		goto by
	}
c:
	fy = m.G1
	if fy == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cr = 1
	fI = m.G1
	if fI == cr {
		e = c
		f = av
		g = p
		h = l
		i = cr
		goto a
	}
	cs = cq
	goto L
bq:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(cl)))
	fm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	r = fl
	z = fm
	goto br
bA:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = r
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = z
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 8
	cq = 0
	goto m
bs:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cm = ft
	goto bt
bu:
	cn = ck
	goto bv
bw:
	if cn != 0 {
		goto c
	}
	if r&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = z
	if z == 0 {
		goto c
	}
	if z&3 != 0 {
		goto c
	}
	goto bx
by:
	m.StepsLeft = b - 1
	Fn2743(m, r, z)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bA
	}
	goto c
bz:
	cq = r
	goto m
M:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = fK
	goto N
P:
	s = cu
	goto Q
R:
	m.StepsLeft = b - 1
	fN = Fn2424(m, 368, aw, s)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = c
		f = s
		g = aw
		h = l
		i = 2
		goto a
	}
	cv = fN
	goto S
T:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = fQ & 32
	goto U
V:
	if ax != 0 {
		fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ay = fS
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	a6 = s
	a7 = ax
	goto af
X:
	m.StepsLeft = b - 1
	Fn5838(m, ay)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = c
		f = s
		g = ay
		h = l
		i = 3
		goto a
	}
	goto Y
Z:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = fW
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5835(m, az, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		e = c
		f = s
		g = az
		h = l
		i = 4
		goto a
	}
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = base.B2i32(aA != 2)
	if aA != 2 {
		cS = cw
		Y = aA
		goto aj
	}
	cx = cw
	cy = aA
	goto ae
ag:
	R = 0
	f1 = m.G1
	if f1 == 2 {
		goto bB
	}
	aB = 16384
	cz = R
	cA = R
	cB = R
	cC = R
bC:
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aC = R
bE:
	gi = m.G1
	if gi == 0 {
		goto bF
	}
	T = cz
	U = cA
	V = cB
	aD = cC
bG:
	gm = m.G1
	if gm == 0 {
		goto bH
	}
	aE = aB
bI:
	gn = m.G1
	cH = 0
	if base.B2i32(gn == cH)|base.B2i32(aC == cH) != 0 {
		goto bJ
	}
	W = T
bK:
	gr = m.G1
	if gr == 0 {
		goto bL
	}
	A = aE
	cJ = W
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aF = cJ
bO:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aC == 1) != 0 {
		goto bP
	}
	B = aF
bQ:
	gw = m.G1
	if gw == 0 {
		goto bR
	}
	a9 = U
bS:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aC == 2) != 0 {
		goto bT
	}
	ba = A
bU:
	gA = m.G1
	if gA == 0 {
		goto bV
	}
bW:
	cN = B
bX:
	gC = m.G1
	if gC == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		e = c
		f = a6
		g = a7
		h = l
		i = 5
		goto a
	}
	k = cO
	goto ah
bB:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 20
	f5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aB = f6
	cz = ga
	cA = f7
	cB = f8
	cC = f9
	goto bC
g:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = be
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aD
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 20
	cO = 0
	goto n
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	aC = gh
	goto bE
bF:
	gj = m.G0
	cD = gj - 16
	m.G0 = cD
	cE = aB + 17
	cF = 24
	if uint32(cF) < uint32(cE) {
		goto bZ
	}
	a8 = cF
b0:
	m.StepsLeft = b - 1
	gk = Fn2854(m, a8)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, _consts[5]))
	T = base.B2i32(gk == 0)
	U = a8
	V = cD
	aD = gl
	goto bG
bZ:
	a8 = cE
	goto b0
bH:
	if T != 0 {
		A = aB
		cJ = T
		goto bM
	}
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cG
	aE = cG
	goto bI
bJ:
	m.StepsLeft = b - 1
	gp = Fn2738(m, aE, aD, 5, U)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bb = aE
		bc = T
		bd = U
		be = 0
		goto g
	}
	W = gp
	goto bK
bL:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(W+16))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cI
	cN = W
	goto bX
bN:
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cK
	aF = cK
	goto bO
bP:
	m.StepsLeft = b - 1
	gu = Fn2738(m, aF, aD, 8197, 24)
	a = m.M
	b = m.StepsLeft
	cL = 1
	gv = m.G1
	if gv == cL {
		bb = A
		bc = aF
		bd = U
		be = cL
		goto g
	}
	B = gu
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(B+20))) = A
	*(*int64)(unsafe.Add(a, uint32(B+12))) = 0
	a9 = B + 16
	goto bS
bT:
	cM = 1
	m.StepsLeft = b - 1
	gy = Fn2890(m, A, cM)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == cM {
		bb = A
		bc = B
		bd = a9
		be = 2
		goto g
	}
	ba = gy
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gB)
	goto bW
bY:
	m.G0 = V + 16
	cO = cN
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	cP = k + 16
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cQ = 0
	cR = base.B2i32(gO&32 == cQ)
	if cR == cQ {
		goto b1
	}
	bf = cP
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	if k == 0 {
		goto o
	}
	if k&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 0
o:
	bj = k
	aG = bf
	bk = k
	aH = cR
	goto i
b1:
	gP = *(*int32)(unsafe.Add(a, uint32(cP)))
	bf = gP
	goto b2
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cU = base.B2i32(cT == 16384)
	if cT == 16384 {
		bj = c
		aG = cU
		bk = Y
		aH = l
		goto i
	}
	bg = cU
	goto al
am:
	m.StepsLeft = b - 1
	Fn5883(m, Y, 16384)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		e = c
		f = bg
		g = Y
		h = l
		i = 6
		goto a
	}
	goto an
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = bh + 16
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	cW = 0
	cX = base.B2i32(gU&32 == cW)
	if cX == cW {
		goto b3
	}
	bi = cV
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16384
	gW = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	cY = bi + gW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	cZ = bi
	c0 = cY
	c1 = cX
	goto ap
b3:
	gV = *(*int32)(unsafe.Add(a, uint32(cV)))
	bi = gV
	goto b4
aq:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gY = base.B2i32(bl == 0)
	if bl == 0 {
		goto b
	}
	aI = bl
	bm = gY
	goto ar
as:
	bn = 0
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	Z = aI
	c3 = bn
b6:
	g7 = m.G1
	if g7 == 2 {
		goto b7
	}
	bo = bn
b8:
	he = m.G1
	if he == 0 {
		goto b9
	}
	aa = c3
	c5 = bn
ca:
	hg = m.G1
	if hg == 0 {
		goto cb
	}
cc:
	hh = m.G1
	c6 = 0
	if base.B2i32(hh == c6)|base.B2i32(bo == c6) != 0 {
		goto cd
	}
ce:
	hj = m.G1
	if hj == 0 {
		goto cf
	}
cg:
	hk = m.G1
	if hk == 0 {
		goto ch
	}
	bp = aa
ci:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(bo == 1) != 0 {
		goto cj
	}
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
cm:
	hy = m.G1
	if hy == 1 {
		e = aI
		f = aG
		g = bm
		h = aH
		i = 7
		goto a
	}
	goto at
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	Z = g5
	c3 = g6
	goto b6
p:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = c9
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(da))) = Z
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = c8
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 8
	goto cm
b7:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	bo = hd
	goto b8
b9:
	hf = m.G0
	c4 = hf - 16
	m.G0 = c4
	aa = c4
	c5 = base.B2i32(4294967287 < uint32(Z-9))
	goto ca
cb:
	if c5 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn2289(m, 16882316, aa)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		c8 = aa
		c9 = 0
		goto p
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	hl = Fn2403(m)
	a = m.M
	b = m.StepsLeft
	bp = hl
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn2418(m, bp, Z)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hn = m.G1
	if hn == c7 {
		c8 = bp
		c9 = c7
		goto p
	}
	goto ck
cl:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ab = 0
	hB = m.G1
	if hB == 2 {
		goto cn
	}
	aJ = 16384
	db = ab
	dc = ab
	dd = ab
	de = ab
co:
	hL = m.G1
	if hL == 2 {
		goto cp
	}
	aK = ab
cq:
	hS = m.G1
	if hS == 0 {
		goto cr
	}
	ad = db
	ae = dc
	af = dd
	aL = de
cs:
	hW = m.G1
	if hW == 0 {
		goto ct
	}
	aM = aJ
cu:
	hX = m.G1
	dj = 0
	if base.B2i32(hX == dj)|base.B2i32(aK == dj) != 0 {
		goto cv
	}
	ag = ad
cw:
	h0 = m.G1
	if h0 == 0 {
		goto cx
	}
	D = aM
	dl = ag
cy:
	h1 = m.G1
	if h1 == 0 {
		goto cz
	}
	aN = dl
cA:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aK == 1) != 0 {
		goto cB
	}
	E = aN
cC:
	h5 = m.G1
	if h5 == 0 {
		goto cD
	}
	bu = ae
cE:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aK == 2) != 0 {
		goto cF
	}
	bv = D
cG:
	h9 = m.G1
	if h9 == 0 {
		goto cH
	}
cI:
	dp = E
cJ:
	ib = m.G1
	if ib == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	im = m.G1
	if im == 1 {
		e = C
		f = bq
		g = br
		h = bs
		i = 8
		goto a
	}
	q = dq
	goto ax
cn:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 20
	hF = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(ac)))
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aJ = hG
	db = hK
	dc = hH
	dd = hI
	de = hJ
	goto co
h:
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(id))) = bz
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih + 4
	ii = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = aL
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 20
	dq = 0
	goto q
cp:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aK = hR
	goto cq
cr:
	hT = m.G0
	df = hT - 16
	m.G0 = df
	dg = aJ + 17
	dh = 24
	if uint32(dh) < uint32(dg) {
		goto cL
	}
	bt = dh
cM:
	m.StepsLeft = b - 1
	hU = Fn2854(m, bt)
	a = m.M
	b = m.StepsLeft
	hV = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = base.B2i32(hU == 0)
	ae = bt
	af = df
	aL = hV
	goto cs
cL:
	bt = dg
	goto cM
ct:
	if ad != 0 {
		D = aJ
		dl = ad
		goto cy
	}
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = di
	aM = di
	goto cu
cv:
	m.StepsLeft = b - 1
	hY = Fn2738(m, aM, aL, 5, ae)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		bw = aM
		bx = ad
		by = ae
		bz = 0
		goto h
	}
	ag = hY
	goto cw
cx:
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+16))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = dk
	dp = ag
	goto cJ
cz:
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = dm
	aN = dm
	goto cA
cB:
	m.StepsLeft = b - 1
	h3 = Fn2738(m, aN, aL, 8197, 24)
	a = m.M
	b = m.StepsLeft
	dn = 1
	h4 = m.G1
	if h4 == dn {
		bw = D
		bx = aN
		by = ae
		bz = dn
		goto h
	}
	E = h3
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(E+20))) = D
	*(*int64)(unsafe.Add(a, uint32(E+12))) = 0
	bu = E + 16
	goto cE
cF:
	do = 1
	m.StepsLeft = b - 1
	h7 = Fn2890(m, D, do)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == do {
		bw = D
		bx = E
		by = bu
		bz = 2
		goto h
	}
	bv = h7
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ia)
	goto cI
cK:
	m.G0 = af + 16
	dq = dp
	goto q
ay:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	dr = q + 16
	io = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if io&32 != 0 {
		goto cN
	}
	ds = dr
cO:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = 16384
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = ds
	if q == 0 {
		goto r
	}
	if q&3 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 0
r:
	goto b
cN:
	ip = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = ip
	goto cO
aA:
	bB = 16384 - bA
	du = *(*int32)(unsafe.Add(a, uint32(t)+36))
	ir = base.B2i32(bB == du)
	if bB == du {
		goto b
	}
	ai = bB
	bC = ir
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5883(m, aO, ai)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		e = t
		f = ai
		g = aO
		h = bC
		i = 9
		goto a
	}
	goto aD
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = bD + 16
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if iv&32 != 0 {
		goto cP
	}
	dw = dv
cQ:
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ai
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = dw + ix
	goto b
cP:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iw
	goto cQ
aF:
	aR = 0
	iz = m.G1
	if iz == 2 {
		goto cR
	}
	j = n
	dx = aR
	dy = aR
cS:
	iH = m.G1
	if iH == 2 {
		goto cT
	}
	dz = aR
cU:
	iO = m.G1
	if iO == 0 {
		goto cV
	}
	aS = dx
	bF = dy
	dB = aR
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	bG = aS
	aT = bF
cY:
	iQ = m.G1
	if aT != 0 {
		goto cZ
	}
	dE = 1
c0:
	bH = 0
	iR = m.G1
	if base.B2i32(iR == bH)|base.B2i32(dz == bH) != 0 {
		goto c1
	}
	dF = bH
c2:
	if dF != 0 {
		goto c3
	}
	bI = bG
c4:
	iU = m.G1
	if iU == 0 {
		goto c5
	}
	dG = bI
	dH = aT
c6:
	F = dG
	bJ = dH
c7:
	iY = m.G1
	if iY == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	jc = m.G1
	if jc == 1 {
		e = u
		f = aP
		g = n
		h = aQ
		i = 10
		goto a
	}
	bM = aj
	goto aG
cR:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	j = iE
	dx = iF
	dy = iG
	goto cS
c9:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + 4
	i8 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = j
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = aT
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 12
	aj = 0
	goto d
cT:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	dz = iN
	goto cU
cV:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = dA
	bF = -17
	dB = base.B2i32(uint32(dA&532676608) < 12582912)
	goto cW
cX:
	if dB != 0 {
		F = aS
		bJ = bF
		goto c7
	}
	dC = 127
	dD = int32(uint32(aS)>>22) & dC
	bG = dD
	aT = base.B2i32(dD != dC)
	goto cY
cZ:
	dE = iQ
	goto c0
c1:
	dF = dE
	goto c2
c3:
	m.StepsLeft = b - 1
	iS = Fn1843(m, j)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		goto c9
	}
	bI = iS
	goto c4
c5:
	m.StepsLeft = b - 1
	iV = Fn1850(m, bI)
	a = m.M
	b = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	iX = *(*int32)(unsafe.Add(a, uint32(j)))
	dG = iX
	dH = -16 - iW
	goto c6
c8:
	if F&8192 == 0 {
		goto da
	}
	if F&1073745920 != 0 {
		goto db
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aj = i2
	goto d
da:
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	if F&31 != 26 {
		goto e
	}
	if F&118810 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto dc
	}
	dI = 1610612736
dd:
	bK = dI
de:
	dJ = 66584576
	if bK&dJ != dJ {
		goto df
	}
	m.StepsLeft = b - 1
	i0 = Fn2734(m, j)
	a = m.M
	b = m.StepsLeft
	aj = i0 + bJ
	goto d
e:
	iZ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bK = iZ
	goto de
dc:
	dI = 1879048193
	goto dd
df:
	aj = bJ + (int32(uint32(bK)>>17)&508 + 12)
	goto d
db:
	i1 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aj = i1
	goto d
aH:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = dK
	bO = base.B2i32(uint32(bM-dK) <= 16383)
	goto aI
aJ:
	if bO == 0 {
		aU = n
		dR = 16384
		goto aR
	}
	bP = base.I32_div_s(bN, int32(2))
	bQ = 2048
	jf = base.B2i32(bQ < bP)
	if bQ < bP {
		goto dg
	}
	dL = bQ
dh:
	G = dL
	dM = jf
	goto aK
dg:
	dL = bP
	goto dh
aL:
	m.StepsLeft = b - 1
	Fn5883(m, n, G)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		e = u
		f = G
		g = n
		h = dM
		i = 11
		goto a
	}
	goto aM
aN:
	dP = n
	dQ = G
	goto aQ
aO:
	dO = dN
	goto aP
aS:
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = dR
	dS = aU + 16
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if jl&32 != 0 {
		goto di
	}
	dT = dS
dj:
	jn = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = dT + jn
	goto b
di:
	jm = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = jm
	goto dj
aT:
	m.G0 = w + 16
	goto aU
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, a0, a1, a2, a3, a4, j, a5, a6, a7, a8, a9, ba, bb, t, f int32
	var u, ao, ap, aq, ar, bc, bd, be, bf, bg, bh, bi, h, bj, bk, as int32
	var K, bl, at, g, i, e, A, bm, L, bn, B, N, bo, au, bp, bq int32
	var O, P, br, av, b, d, bs, x, bt, aw, bu, ax, bv, bw, bx, by int32
	var k, ay, bz, Q, az, bA, bB, bC, aA, aB, bD, bE, R, S, l, C int32
	var bF, aC, bG, T, aD, bH, bI, aE, bJ, bK, U, aF, aG, V, W, bL int32
	var aH, D, X, bM, bN, bO, bP, aI, E, Y, bQ, aJ, y, bR, aK, aL int32
	var aM, Z, aN, aO, aP, aQ, aR, aS, aT, aa, v, aU, aV, ab, ac, bS int32
	var z, aW, aX, ad, bT, aY, F, ae, bU, af, ag, bV, bW, ah, bX, aZ int32
	var ai, aj, ak, bY, bZ, G, H, b0, b1, b2, I, al, am, an, b3, b4 int32
	var b5, n, o, p, q, r, b6, b7, b8, b9, ca, cb, s, cc, cd, ce int32
	var J int64
	w = 0
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	t = l0
	f = l1
	u = l2
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	h = w
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	g = ao
	i = ap
	e = aq
	A = ar
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	B = t
	N = A
o:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(h == au) != 0 {
		goto p
	}
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	O = B
	P = N
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	av = P
u:
	b = O
	d = av
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	x = f
x:
	bt = m.G1
	if x != 0 {
		goto y
	}
	aw = 1
z:
	if aw != 0 {
		goto A
	}
B:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	l = x
	C = g
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	D = l
	X = C
H:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	aI = D
L:
	E = aI
	Y = X
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	F = E
	ae = Y
O:
	bU = m.G1
	if bU == 0 {
		goto P
	}
	ag = F
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	ah = ag
b:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	aZ = b
	ai = ah
	aj = ae
	ak = d
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	G = aZ
	H = ai
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 == 0 {
		goto Z
	}
	I = G
	al = H
	am = aj
	an = ak
c:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	m.StepsLeft = c
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 28
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+24))
	t = a5
	f = a6
	u = a7
	ao = a8
	ap = bb
	aq = a9
	ar = ba
	goto i
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = r
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = i
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = c
	return
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	h = bi
	goto k
l:
	bk = m.G0
	as = bk - 32
	m.G0 = as
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K&8192 != 0 {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	at = bl
ae:
	g = K
	i = at
	e = as
	A = base.B2i32(0 <= f)
	goto m
ad:
	at = int32(uint32(K)>>15) & 127
	goto ae
n:
	if A != 0 {
		O = t
		P = A
		goto s
	}
	L = f + i
	if 0 <= L {
		b = t
		d = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0 - i
	bn = *(*int32)(unsafe.Add(a, _consts[7]))
	B = bn
	N = L
	goto o
p:
	m.StepsLeft = c - 1
	Fn2269(m, B, 16874020, e)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = B
		o = f
		p = g
		q = N
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if 536870911 <= uint32(f) {
		aZ = O
		ai = f
		aj = g
		ak = P
		goto U
	}
	av = f
	goto u
w:
	if b == 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	if g&2048|b&3 != 0 {
		I = b
		al = f
		am = g
		an = d
		goto c
	}
	x = base.B2i32(g&16415 != 16389)
	goto x
y:
	aw = bt
	goto z
A:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 1) != 0 {
		goto af
	}
ag:
	goto B
af:
	m.StepsLeft = c - 1
	Fn5838(m, b)
	a = m.M
	c = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		n = b
		o = x
		p = g
		q = d
		r = ax
		goto a
	}
	goto ag
C:
	m.StepsLeft = c - 1
	Fn1334(m, b)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		n = b
		o = x
		p = g
		q = d
		r = 2
		goto a
	}
	goto D
E:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 != 0 {
		goto ah
	}
	if k&16777216 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	R = k
	S = bE
d:
	l = R
	C = base.B2i32(d < S)
	goto F
ah:
	if k&31 == 26 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bz
ak:
	az = 66584576
	if Q&az != az {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+16))))
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = bC
	aB = bB - 12
am:
	R = aA
	S = int32(uint32(aB) >> 2)
	goto d
aj:
	if k&131072 != 0 {
		goto an
	}
	ay = 1610612736
ao:
	Q = ay
	goto ak
an:
	ay = 1879048193
	goto ao
al:
	aA = k
	aB = int32(uint32(Q)>>17) & 508
	goto am
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = k
	S = bD
	goto d
G:
	if C != 0 {
		E = l
		Y = C
		goto M
	}
	if l&8192 != 0 {
		goto ap
	}
	if l&16777216 != 0 {
		goto aq
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	U = bK
e:
	aF = base.I32_div_s(U, int32(2))
	aG = 16
	if aG < aF {
		goto ar
	}
	V = aG
as:
	W = 536870911 - d
	bL = base.I32_div_s(W, int32(2))
	if V < W {
		goto at
	}
	aH = bL
au:
	D = d + aH
	X = W
	goto H
ap:
	if l&31 == 26 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+8)))
	T = bG
aw:
	aD = 66584576
	if T&aD != aD {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(bH+16))))
	aE = bI - 12
ay:
	U = int32(uint32(aE) >> 2)
	goto e
av:
	if l&131072 != 0 {
		goto az
	}
	aC = 1610612736
aA:
	T = aC
	goto aw
az:
	aC = 1879048193
	goto aA
ax:
	aE = int32(uint32(T)>>17) & 508
	goto ay
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = bJ
	goto e
ar:
	V = aF
	goto as
at:
	aH = V
	goto au
I:
	m.StepsLeft = c - 1
	Fn1352(m, b, D)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = b
		o = D
		p = X
		q = d
		r = 3
		goto a
	}
	goto J
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = bP
	goto L
N:
	if i < d {
		goto aB
	}
	z = E
	aW = Y
aC:
	if d < i {
		ad = z
		goto f
	}
	if z&8192 != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d + 1
	ad = z
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	if ad&8192 != 0 {
		goto aE
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aY = bT
aF:
	*(*int32)(unsafe.Add(a, uint32(aY+d<<2))) = u
	F = base.B2i32(u == 0)
	ae = aW
	goto O
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	aJ = d - i
	y = aJ + 1
	if E&8192 != 0 {
		goto aG
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aK = bR
aH:
	if y == 0 {
		ac = y
		goto g
	}
	aL = i<<2 + aK
	aM = y & 7
	if aM != 0 {
		goto aI
	}
	aT = aL
	aa = y
aJ:
	if uint32(aJ) < 7 {
		ac = aa
		goto g
	}
	v = aT
	aU = aa
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = J
	*(*int64)(unsafe.Add(a, uint32(v+24))) = J
	*(*int64)(unsafe.Add(a, uint32(v+16))) = J
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(v+aV))) = J
	ab = aU - aV
	if ab != 0 {
		v = v + 32
		aU = ab
		goto aK
	}
	ac = ab
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	z = bS
	aW = ac
	goto aC
aG:
	aK = b + 12
	goto aH
aI:
	Z = aL
	aN = y
	aO = aM
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aP = Z + 4
	aQ = 1
	aR = aN - aQ
	aS = aO - aQ
	if aS != 0 {
		Z = aP
		aN = aR
		aO = aS
		goto aL
	}
	aT = aP
	aa = aR
	goto aJ
aD:
	aX = d<<15 + 32768 | z&-4161537
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	ad = aX
	goto f
aE:
	aY = b + 12
	goto aF
P:
	if F != 0 {
		ah = F
		goto b
	}
	af = u & 3
	if af != 0 {
		ah = af
		goto b
	}
	ag = af
	goto Q
R:
	m.StepsLeft = c - 1
	Fn2743(m, b, u)
	a = m.M
	c = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		n = b
		o = ag
		p = ae
		q = d
		r = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 28
	m.G0 = e + 32
	m.StepsLeft = c
	return
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	G = bZ
	H = e + 16
	goto W
X:
	m.StepsLeft = c - 1
	Fn2269(m, G, 16846978, H)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		n = G
		o = H
		p = aj
		q = ak
		r = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = c - 1
	Fn2379(m, I)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		n = I
		o = al
		p = am
		q = an
		r = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, df, dg, dh, di, dj, n, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, du, dv, c, E, as, p, q, bk, bl, bm, bn, bo, bp, bq, dw int32
	var dx, dy, dz, dA, dB, dC, e, dD, br, bs, bt, k, bu, S, at, F int32
	var bv, bw, l, T, dE, au, dF, bx, U, G, dG, V, dH, by, av, dI int32
	var bz, dJ, dK, bA, dL, dM, bB, aw, W, dN, dO, bC, bD, X, d, dP int32
	var bE, dQ, H, dR, dS, dT, bF, dU, bG, dV, bH, bI, Y, dW, dX, dY int32
	var dZ, d0, d1, bJ, d2, d3, ax, Z, d4, d5, d6, d7, d8, d9, ea, ay int32
	var eb, bK, ec, ed, az, ee, ef, bL, eg, bM, bN, eh, ei, ej, ek, el int32
	var em, bO, en, eo, ep, eq, er, bP, es, bQ, aA, et, bR, eu, ev, ew int32
	var ex, ey, aa, ez, eA, eB, eC, ab, aB, aC, bS, eD, eE, eF, eG, eH int32
	var eI, eJ, bT, eK, eL, aD, eM, bU, aE, eN, eO, bV, eP, eQ, eR, eS int32
	var eT, eU, eV, ac, eW, eX, eY, bW, eZ, aF, e0, ad, e1, bX, e2, e3 int32
	var e4, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, fe, ff, bY, fg, bZ int32
	var fh, fi, fj, b0, fk, fl, b1, b2, fm, fn, fo, fp, fq, fr, b3, fs int32
	var ft, fu, fv, fw, b4, fx, I, fy, b5, aG, fz, b6, fA, fB, fC, fD int32
	var fE, fF, fG, w, fH, fI, fJ, fK, fL, fM, fN, b7, fO, b8, fP, fQ int32
	var fR, b9, fS, fT, ca, cb, fU, fV, fW, fX, fY, fZ, cc, f0, f1, f2 int32
	var f3, f4, cd, f5, P, f6, ce, cf, x, J, f7, f8, f9, cg, ga, ch int32
	var ci, ae, gb, gc, gd, ge, gf, gg, cj, gh, gi, aH, af, gj, gk, gl int32
	var gm, gn, gp, gq, aI, gr, ck, gs, gt, aJ, gu, gv, cl, gw, cm, cn int32
	var gx, gy, gz, gA, gB, gC, co, gD, gE, gF, gG, gH, cp, K, cq, gI int32
	var cr, cs, ct, cu, aK, ag, aL, gJ, aM, gK, gL, gM, gN, gO, L, gP int32
	var gQ, gR, gS, gT, gU, ah, ai, aN, aj, aO, cv, gV, Q, gW, gX, gY int32
	var gZ, g0, g1, g2, aP, g3, cw, aQ, g4, g5, r, g6, g7, cx, R, g8 int32
	var aR, aS, cy, g9, aT, cz, ha, cA, hb, hc, cB, cC, cD, cE, hd, he int32
	var hf, hg, hh, hi, N, hj, hk, hl, cF, hm, cG, s, y, cH, hn, ak int32
	var ho, cI, al, hp, cJ, hq, hr, hs, ht, hu, am, hv, hw, hx, hy, an int32
	var aU, aV, cK, hz, hA, hB, hC, hD, hE, hF, cL, hG, hH, aW, hI, cM int32
	var aX, hJ, hK, cN, hL, hM, hN, hO, hP, hQ, hR, ao, hS, hT, hU, cO int32
	var hV, aY, hW, ap, O, hX, aZ, hY, hZ, h0, h1, h2, a0, h3, h4, h5 int32
	var t, cP, a1, h6, h7, h8, h9, ia, ib, ic, a2, id, ie, cQ, cR, ig int32
	var a3, a4, ih, cS, a5, ii, ij, z, ik, a6, il, im, in, io, cT, ip int32
	var cU, cV, iq, cW, cX, cY, ir, is, it, iu, iv, iw, a7, ix, iy, iz int32
	var a8, iA, A, iB, iC, iD, cZ, iE, c0, c1, a9, iF, iG, iH, iI, iJ int32
	var iK, c2, iL, iM, ba, aq, iN, iO, iP, iQ, iR, iS, iT, bb, iU, c3 int32
	var iV, iW, bc, iX, iY, c4, iZ, c5, c6, i0, i1, i2, i3, i4, i5, c7 int32
	var i6, i7, i8, i9, bd, be, bf, ja, B, C, D, jb, c8, c9, da, jc int32
	var bg, bh, bi, jd, je, ar, jf, jg, jh, db, dc, dd, de, ji, jj, bj int32
	var jk, jl, jm, f, g, h, i, j, jn, jo, jp, jq, jr, js, o, jt int32
	var ju, jv int32
	_, _, _ = ef, gv, iY
	u = 0
	df = m.G1
	if df == 2 {
		goto z
	}
	c = l0
	E = l1
	as = l2
	p = l3
	q = l4
	bk = u
	bl = u
	bm = u
	bn = u
	bo = u
	bp = u
	bq = u
A:
	dw = m.G1
	if dw == 2 {
		goto B
	}
	e = u
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	bt = bk
	k = bm
	bu = bo
	S = bp
	at = bq
E:
	F = as
	bv = bt
	bw = bl
	l = bn
	T = bu
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto G
	}
	U = bv
	G = bw
H:
	dG = m.G1
	if dG == 0 {
		goto I
	}
	V = U
J:
	dH = m.G1
	if dH == 0 {
		goto K
	}
	av = V
L:
	dI = m.G1
	bz = 0
	if base.B2i32(dI == bz)|base.B2i32(e == bz) != 0 {
		goto M
	}
	bA = av
N:
	dL = m.G1
	if dL == 0 {
		goto O
	}
	bB = G
P:
	aw = bA
	W = bB
e:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	X = aw
	d = W
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	H = X
T:
	dR = m.G1
	if dR == 0 {
		goto U
	}
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	bG = H
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	Y = bG
Z:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
ab:
	er = m.G1
	if er == 0 {
		bd = Y
		be = d
		bf = l
		goto f
	}
	bP = Y
ac:
	es = m.G1
	if es == 0 {
		goto ad
	}
	aA = bP
ae:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 3) != 0 {
		goto af
	}
	aF = aA
ag:
	e0 = m.G1
	if e0 == 0 {
		B = aF
		C = d
		D = l
		goto b
	}
	ad = aF
g:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	I = ad
ai:
	fy = m.G1
	if fy == 0 {
		goto aj
	}
	aG = I
ak:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto al
	}
	P = aG
am:
	f6 = m.G1
	if f6 == 0 {
		goto an
	}
	cf = l
ao:
	x = P
	J = cf
ap:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	cg = d
ar:
	ga = m.G1
	if ga == 0 {
		goto as
	}
	ae = cg
at:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
av:
	gH = m.G1
	if gH == 0 {
		bd = x
		be = ae
		bf = J
		goto f
	}
	cp = x
	K = ae
	cq = J
aw:
	gI = m.G1
	if gI == 0 {
		goto ax
	}
	ct = cp
	cu = cq
ay:
	aK = ct
	ag = K
	aL = cu
az:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 8) != 0 {
		goto aA
	}
	cG = aK
aB:
	s = cG
	y = ag
	cH = aL
aC:
	hn = m.G1
	if hn != 0 {
		goto aD
	}
	ak = base.B2i32(s == 2)
aE:
	ho = m.G1
	if ho == 0 {
		goto aF
	}
	al = ak
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	aY = s
aI:
	hW = m.G1
	if hW == 0 {
		B = aY
		C = y
		D = al
		goto b
	}
	ap = aY
	O = al
aJ:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto aK
	}
	A = y
aL:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(e == 11) != 0 {
		goto aM
	}
	cZ = ap
aN:
	iE = m.G1
	if iE == 0 {
		goto aO
	}
	a9 = cZ
aP:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	bd = a9
	be = A
	bf = O
f:
	ja = m.G1
	if ja == 0 {
		goto aS
	}
aT:
	B = bd
	C = be
	D = bf
b:
	jb = m.G1
	if jb == 0 {
		goto aU
	}
	c8 = B
	c9 = C
	da = D
aV:
	jc = m.G1
	if jc == 0 {
		goto aW
	}
	bg = c8
	bh = c9
	bi = da
aX:
	jd = m.G1
	if jd == 0 {
		goto aY
	}
	ar = c
aZ:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
a1:
	jh = m.G1
	if jh == 0 {
		goto a2
	}
	db = ar
	dc = bg
	dd = bh
	de = bi
a3:
	ji = m.G1
	if ji == 0 {
		goto a4
	}
	bj = db
a5:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 14) != 0 {
		goto a6
	}
a7:
	jm = m.G1
	if jm == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
z:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 48
	dj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	do = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(n)+40))
	du = *(*int32)(unsafe.Add(a, uint32(n)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = dk
	E = dv
	as = dl
	p = dm
	q = dn
	bk = do
	bl = dp
	bm = dq
	bn = dr
	bo = ds
	bp = dt
	bq = du
	goto A
a:
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = j
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 4
	js = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = at
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 48
	m.StepsLeft = b
	return
B:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	e = dC
	goto C
D:
	br = m.G0
	bs = br - 16
	m.G0 = bs
	bt = br
	k = bs
	bu = as << 2
	S = c + 12
	at = c + 20
	goto E
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&8192 != 0 {
		goto a9
	}
	dF = *(*int32)(unsafe.Add(a, uint32(S)))
	bx = dF
ba:
	U = base.B2i32(bx <= F)
	G = au
	goto H
a9:
	bx = int32(uint32(au)>>15) & 127
	goto ba
I:
	if U != 0 {
		c8 = U
		c9 = G
		da = l
		goto aV
	}
	V = base.B2i32(E == 2)
	goto J
K:
	if V != 0 {
		aw = V
		W = G
		goto e
	}
	by = base.B2i32(F <= 0)
	if F <= 0 {
		aw = by
		W = G
		goto e
	}
	av = by
	goto L
M:
	m.StepsLeft = b - 1
	dJ = Fn5907(m, p, E)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = c
		g = av
		h = G
		i = l
		j = 0
		goto a
	}
	bA = dJ
	goto N
O:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = dM
	goto P
Q:
	if W&8192 != 0 {
		goto bb
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	bC = dO
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(bC+T)))
	X = base.B2i32(bD == 0)
	d = bD
	goto R
bb:
	bC = S
	goto bc
S:
	if X != 0 {
		ad = X
		goto g
	}
	bE = d & 3
	if bE != 0 {
		ad = bE
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)))
	H = dQ&31 - 5
	goto T
U:
	switch H {
	case 0:
	default:
		aG = H
		goto ak
	case 2:
		bP = H
		goto ac
	}
	goto V
W:
	m.StepsLeft = b - 1
	dT = Fn5907(m, p, d)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dU = m.G1
	if dU == bF {
		f = c
		g = H
		h = d
		i = l
		j = bF
		goto a
	}
	bG = dT
	goto X
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		B = bI
		C = d
		D = l
		goto b
	}
	Y = bI
	goto Z
aa:
	dX = m.G1
	if dX == 2 {
		goto bd
	}
	ax = p
	Z = d
be:
	d4 = m.G1
	if d4 == 2 {
		goto bf
	}
	ay = 0
bg:
	eb = m.G1
	bK = 0
	if base.B2i32(eb == bK)|base.B2i32(ay == bK) != 0 {
		goto bh
	}
	az = Z
bi:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ay == 1) != 0 {
		goto bj
	}
h:
	eq = m.G1
	if eq == 1 {
		f = c
		g = Y
		h = d
		i = l
		j = 2
		goto a
	}
	goto ab
bd:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ax = d2
	Z = d3
	goto be
i:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bN
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ax
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	goto h
bf:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto bg
bh:
	m.StepsLeft = b - 1
	ec = Fn1843(m, Z)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bM = Z
		bN = 0
		goto i
	}
	az = ec
	goto bi
bj:
	m.StepsLeft = b - 1
	ef = Fn1872(m, ax, az)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eg = m.G1
	if eg == bL {
		bM = az
		bN = bL
		goto i
	}
	goto h
ad:
	bQ = base.B2i32(c == d)
	if c == d {
		bg = bQ
		bh = d
		bi = l
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	aA = bQ
	goto ae
af:
	bR = 0
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	ab = 890
	aB = d
	aC = k
	bS = bR
bl:
	eD = m.G1
	if eD == 2 {
		goto bm
	}
	bT = bR
bn:
	eK = m.G1
	if eK == 0 {
		goto bo
	}
	aD = bS
bp:
	eM = m.G1
	bU = 0
	if base.B2i32(eM == bU)|base.B2i32(bT == bU) != 0 {
		goto bq
	}
	bV = ab
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = aA
		h = d
		i = l
		j = 3
		goto a
	}
	aF = bW
	goto ag
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	eA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ez
	aB = eA
	aC = eB
	bS = eC
	goto bl
bt:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aE
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bW = 0
	goto j
bm:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bT = eJ
	goto bn
bo:
	m.StepsLeft = b - 1
	eL = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	aD = eL
	goto bp
bq:
	aE = 0
	m.StepsLeft = b - 1
	eN = Fn6400(m, ab, aB, aE, aC, aE, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bt
	}
	bV = eN
	goto br
bs:
	bW = bV
	goto j
ah:
	bX = 0
	e2 = m.G1
	if e2 == 2 {
		goto bu
	}
	v = d
bv:
	e9 = m.G1
	if e9 == 2 {
		goto bw
	}
	bY = bX
bx:
	fg = m.G1
	if fg != 0 {
		goto by
	}
	bZ = base.B2i32(v == 0)
bz:
	fh = m.G1
	if fh == 0 {
		goto bA
	}
bB:
	fj = m.G1
	b0 = 0
	if base.B2i32(fj == b0)|base.B2i32(bY == b0) != 0 {
		goto bC
	}
	b1 = v
bD:
	b2 = b1
bE:
	fm = m.G1
	if fm == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		f = c
		g = ad
		h = d
		i = l
		j = 4
		goto a
	}
	I = b4
	goto ai
bu:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	v = e8
	goto bv
bG:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + b3
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = v
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + b3
	b4 = 0
	goto k
bw:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bx
by:
	bZ = bX
	goto bz
bA:
	if bZ != 0 {
		goto l
	}
	if v&3 != 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if fi&31 == 5 {
		b2 = v
		goto bE
	}
l:
	goto bB
bC:
	m.StepsLeft = b - 1
	fk = Fn4370(m, v, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bG
	}
	b1 = fk
	goto bD
bF:
	b4 = b2
	goto k
aj:
	b5 = base.B2i32(I != 2)
	if I != 2 {
		x = I
		J = b5
		goto ap
	}
	aK = I
	ag = d
	aL = b5
	goto az
al:
	b6 = 0
	fA = m.G1
	if fA == 2 {
		goto bH
	}
	w = d
bI:
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	b7 = b6
bK:
	fO = m.G1
	if fO != 0 {
		goto bL
	}
	b8 = base.B2i32(w == 0)
bM:
	fP = m.G1
	if fP == 0 {
		goto bN
	}
bO:
	fR = m.G1
	b9 = 0
	if base.B2i32(fR == b9)|base.B2i32(b7 == b9) != 0 {
		goto bP
	}
	ca = w
bQ:
	cb = ca
bR:
	fU = m.G1
	if fU == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		f = c
		g = aG
		h = d
		i = l
		j = 5
		goto a
	}
	P = cd
	goto am
bH:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	w = fG
	goto bI
bT:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cc = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + cc
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = w
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + cc
	cd = 0
	goto m
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	b7 = fN
	goto bK
bL:
	b8 = b6
	goto bM
bN:
	if b8 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if fQ&31 == 5 {
		cb = w
		goto bR
	}
n:
	goto bO
bP:
	m.StepsLeft = b - 1
	fS = Fn4370(m, w, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bT
	}
	ca = fS
	goto bQ
bS:
	cd = cb
	goto m
an:
	ce = base.B2i32(P == 2)
	if P == 2 {
		cp = P
		K = d
		cq = ce
		goto aw
	}
	cf = ce
	goto ao
aq:
	m.StepsLeft = b - 1
	f8 = Fn5907(m, p, x)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = c
		g = x
		h = d
		i = J
		j = 6
		goto a
	}
	cg = f8
	goto ar
as:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		B = x
		C = ci
		D = J
		goto b
	}
	ae = ci
	goto at
au:
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	aH = p
	af = x
bV:
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aI = 0
bX:
	gr = m.G1
	ck = 0
	if base.B2i32(gr == ck)|base.B2i32(aI == ck) != 0 {
		goto bY
	}
	aJ = af
bZ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aI == 1) != 0 {
		goto b0
	}
o:
	gG = m.G1
	if gG == 1 {
		f = c
		g = x
		h = ae
		i = J
		j = 7
		goto a
	}
	goto av
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	gi = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	aH = gh
	af = gi
	goto bV
p:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = cn
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aH
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cm
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 8
	goto o
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	aI = gq
	goto bX
bY:
	m.StepsLeft = b - 1
	gs = Fn1843(m, af)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		cm = af
		cn = 0
		goto p
	}
	aJ = gs
	goto bZ
b0:
	m.StepsLeft = b - 1
	gv = Fn1872(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	cl = 1
	gw = m.G1
	if gw == cl {
		cm = aJ
		cn = cl
		goto p
	}
	goto o
ax:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = base.B2i32(cr&31 == 7)
	if cr&31 == 7 {
		s = K
		y = K
		cH = cs
		goto aC
	}
	ct = K
	cu = cs
	goto ay
aA:
	aM = 0
	gK = m.G1
	if gK == 2 {
		goto b1
	}
	ah = ag
	ai = 7
	aN = 16780906
	aj = 3361
	aO = aM
	cv = aM
b2:
	gV = m.G1
	if gV != 0 {
		goto b3
	}
	Q = 2
b4:
	gW = m.G1
	if gW == 2 {
		goto b5
	}
	aP = aM
b6:
	g3 = m.G1
	cw = 0
	if base.B2i32(g3 == cw)|base.B2i32(aP == cw) != 0 {
		goto b7
	}
	r = aO
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aT = ai
	cz = Q
ca:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(aP == 1) != 0 {
		goto cb
	}
cc:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		f = c
		g = aK
		h = ag
		i = aL
		j = 8
		goto a
	}
	cG = cF
	goto aB
r:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = cE
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cC
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	cF = 0
	goto q
b1:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(L)))
	gQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(L)+20))
	ah = gP
	ai = gQ
	aN = gR
	aj = gS
	aO = gT
	cv = gU
	goto b2
b3:
	Q = cv
	goto b4
b5:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aP = g2
	goto b6
b7:
	aQ = 0
	m.StepsLeft = b - 1
	g4 = Fn7036(m, ah, aj, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		cB = ai
		cC = Q
		cD = aO
		cE = aQ
		goto r
	}
	r = g4
	goto b8
b9:
	switch r - 2 {
	case 0, 8:
		cy = Q
		goto ce
	default:
	}
	if r == 0 {
		goto s
	}
	if r&3 != 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = Q
	aS = g7 & 31
t:
	if aS != ai {
		goto cf
	}
	cy = r
ce:
	cF = cy
	goto q
cf:
	m.StepsLeft = b - 1
	g9 = Fn6220(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = g9
	cz = aR
	goto ca
s:
	cx = 1
	R = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(R) <= 5)&(int32(base.Ui32(int32(43))>>(uint(R)%32))&cx) == 0 {
		aR = R
		aS = r&cx | 20
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[8])))
	aR = R
	aS = g8
	goto t
cb:
	m.StepsLeft = b - 1
	Fn2316(m, ah, aN, aT, r)
	a = m.M
	b = m.StepsLeft
	cA = 1
	hb = m.G1
	if hb == cA {
		cB = aT
		cC = cz
		cD = r
		cE = cA
		goto r
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ak = cH
	goto aE
aF:
	if ak != 0 {
		ap = s
		O = ak
		goto aJ
	}
	cI = base.B2i32(c == s)
	if c == s {
		db = c
		dc = s
		dd = y
		de = cI
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	al = cI
	goto aG
aH:
	cJ = 0
	hq = m.G1
	if hq == 2 {
		goto cg
	}
	an = 890
	aU = y
	aV = k
	cK = cJ
ch:
	hz = m.G1
	if hz == 2 {
		goto ci
	}
	cL = cJ
cj:
	hG = m.G1
	if hG == 0 {
		goto ck
	}
	aW = cK
cl:
	hI = m.G1
	cM = 0
	if base.B2i32(hI == cM)|base.B2i32(cL == cM) != 0 {
		goto cm
	}
	cN = an
cn:
	hL = m.G1
	if hL == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		f = c
		g = s
		h = y
		i = al
		j = 9
		goto a
	}
	aY = cO
	goto aI
cg:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(am)))
	hw = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = hv
	aU = hw
	aV = hx
	cK = hy
	goto ch
cp:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aX
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aW
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 16
	cO = 0
	goto u
ci:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	cL = hF
	goto cj
ck:
	m.StepsLeft = b - 1
	hH = Fn2429(m)
	a = m.M
	b = m.StepsLeft
	aW = hH
	goto cl
cm:
	aX = 0
	m.StepsLeft = b - 1
	hJ = Fn6400(m, an, aU, aX, aV, aX, aW)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		goto cp
	}
	cN = hJ
	goto cn
co:
	cO = cN
	goto u
aK:
	aZ = 0
	hY = m.G1
	if hY == 2 {
		goto cq
	}
	t = y
	cP = aZ
	a1 = aZ
cr:
	h6 = m.G1
	if h6 == 2 {
		goto cs
	}
	a2 = aZ
ct:
	id = m.G1
	if id == 0 {
		goto cu
	}
	a4 = cP
cv:
	ih = m.G1
	cS = 0
	if base.B2i32(ih == cS)|base.B2i32(a2 == cS) != 0 {
		goto cw
	}
	z = a4
cx:
	ik = m.G1
	if ik != 0 {
		goto cy
	}
	a6 = base.B2i32(z == 0)
cz:
	il = m.G1
	if il == 0 {
		goto cA
	}
cB:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(a2 == 1) != 0 {
		goto cC
	}
	cU = z
cD:
	cV = cU
cE:
	iq = m.G1
	if iq == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iA = m.G1
	if iA == 1 {
		f = c
		g = ap
		h = y
		i = O
		j = 10
		goto a
	}
	A = a8
	goto aL
cq:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	h4 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	t = h3
	cP = h5
	a1 = h4
	goto cr
v:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = cY
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = t
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cX
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	a8 = 0
	goto c
cs:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	a2 = ic
	goto ct
cu:
	ie = base.B2i32(t == 0)
	if t == 0 {
		a3 = ie
		goto d
	}
	cQ = t & 3
	if cQ != 0 {
		a3 = cQ
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	ig = base.B2i32(cR&31 != 5)
	if cR&31 != 5 {
		a3 = ig
		goto d
	}
	a8 = t
	goto c
d:
	a4 = a3
	goto cv
cw:
	a5 = 0
	m.StepsLeft = b - 1
	ii = Fn6899(m, t, 3473, a5, a5)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cW = a4
		cX = a1
		cY = a5
		goto v
	}
	z = ii
	goto cx
cy:
	a6 = a1
	goto cz
cA:
	if a6 != 0 {
		goto w
	}
	if z&3 != 0 {
		goto w
	}
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if im&31 == 5 {
		cV = z
		goto cE
	}
w:
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn4346(m, t)
	a = m.M
	b = m.StepsLeft
	cT = 1
	ip = m.G1
	if ip == cT {
		cW = z
		cX = a6
		cY = cT
		goto v
	}
	cU = io
	goto cD
cF:
	a8 = cV
	goto c
aM:
	m.StepsLeft = b - 1
	iC = Fn5907(m, p, A)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		f = c
		g = ap
		h = A
		i = O
		j = 11
		goto a
	}
	cZ = iC
	goto aN
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = base.B2i32(c0 == 0)
	if c0 == 0 {
		B = c1
		C = A
		D = O
		goto b
	}
	a9 = c1
	goto aP
aQ:
	iG = m.G1
	if iG == 2 {
		goto cG
	}
	ba = p
	aq = A
cH:
	iN = m.G1
	if iN == 2 {
		goto cI
	}
	bb = 0
cJ:
	iU = m.G1
	c3 = 0
	if base.B2i32(iU == c3)|base.B2i32(bb == c3) != 0 {
		goto cK
	}
	bc = aq
cL:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(bb == 1) != 0 {
		goto cM
	}
x:
	i9 = m.G1
	if i9 == 1 {
		f = c
		g = a9
		h = A
		i = O
		j = 12
		goto a
	}
	goto aR
cG:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 8
	iK = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(c2)))
	iM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ba = iL
	aq = iM
	goto cH
y:
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = c6
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 4
	i5 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ba
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = c5
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 8
	goto x
cI:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bb = iT
	goto cJ
cK:
	m.StepsLeft = b - 1
	iV = Fn1843(m, aq)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		c5 = aq
		c6 = 0
		goto y
	}
	bc = iV
	goto cL
cM:
	m.StepsLeft = b - 1
	iY = Fn1872(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iZ = m.G1
	if iZ == c4 {
		c5 = bc
		c6 = c4
		goto y
	}
	goto x
aS:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto aT
aU:
	F = F + 1
	bv = B
	bw = C
	l = D
	T = T + 4
	goto F
aW:
	m.G0 = k + 16
	m.StepsLeft = b
	return
aY:
	je = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = je
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn2269(m, ar, 16830734, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		f = ar
		g = bg
		h = bh
		i = bi
		j = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	jj = *(*int32)(unsafe.Add(a, _consts[9]))
	bj = jj
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn2269(m, bj, 16830734, 0)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		f = bj
		g = dc
		h = dd
		i = de
		j = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, dp, dq, dr, ds, dt, k, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, c, g, h, bQ, bR, aN, aO, bS, bT, bU, dE, dF, dG, dH, dI int32
	var dJ, dK, i, dL, dM, bV, aP, dN, bW, ai, aQ, O, D, aR, dO, aS int32
	var bX, dP, bY, aT, bZ, dQ, b0, b1, aj, aU, ak, P, dR, b2, aV, dS int32
	var dT, dU, dV, dW, b3, dX, dY, E, b4, dZ, d0, d1, d2, d3, d4, d5 int32
	var aW, d6, b5, al, b6, d7, am, d8, b7, d9, ea, aX, eb, Q, b8, ec int32
	var ed, aY, ee, ef, b9, eg, ca, eh, cb, cc, cd, ei, ej, ek, el, em int32
	var en, ce, eo, ep, eq, aZ, er, an, es, cf, cg, a0, a1, a2, et, ch int32
	var ci, ao, a3, a4, a5, eu, ev, cj, ck, cl, ap, F, e, d, R, ew int32
	var cm, ex, cn, a6, co, ey, ez, S, j, eA, eB, a7, cp, eC, cq, eD int32
	var eE, aq, cr, cs, ct, eF, cu, cv, ar, T, eG, a8, eH, eI, eJ, eK int32
	var eL, G, eM, eN, eO, eP, eQ, eR, as, a9, ba, bb, bc, cw, eS, eT int32
	var eU, eV, eW, eX, eY, cx, eZ, e0, bd, e1, cy, e2, e3, cz, e4, e5 int32
	var e6, e7, e8, e9, fa, H, fb, fc, fd, cA, cB, fe, be, ff, at, I int32
	var au, fg, cC, bf, fh, U, fi, fj, fk, fl, fm, V, fn, fo, fp, fq int32
	var fr, W, J, cD, cE, bg, fs, ft, fu, fv, fw, fx, fy, av, fz, fA int32
	var cF, fB, fC, bh, y, fD, aw, fE, cG, fF, fG, ax, fH, fI, ay, fJ int32
	var fK, cH, fL, bi, fM, fN, fO, bj, bk, bl, fP, cI, fQ, fR, fS, bm int32
	var bn, bo, bp, bq, fT, fU, fV, fW, fX, fY, X, fZ, f0, f1, f2, br int32
	var bs, bt, z, f3, cJ, K, B, az, f4, f5, Y, f6, cK, f7, f8, f9 int32
	var bu, ga, cL, gb, aA, gc, cM, gd, ge, cN, gf, Z, cO, aB, bv, aa int32
	var gg, gh, gi, gj, cP, ab, gk, cQ, gl, aC, aD, gm, aE, aF, gn, cR int32
	var cS, cT, cU, L, bw, aG, gp, gq, gr, cV, v, A, f, bx, cW, gs int32
	var gt, cX, gu, ac, w, gv, cY, gw, gx, gy, by, gz, bz, bA, gA, gB int32
	var gC, aH, gD, cZ, c0, c1, gE, c2, c3, bB, gF, bC, gG, gH, gI, gJ int32
	var gK, bD, gL, gM, gN, ad, c4, c5, gO, gP, gQ, gR, gS, gT, gU, c6 int32
	var gV, c7, gW, aI, aJ, gX, c8, bE, gY, gZ, C, g0, bF, c9, g1, da int32
	var db, g2, g3, g4, g5, g6, g7, bG, g8, g9, ha, dc, hb, bH, hc, bI int32
	var hd, aK, he, bJ, dd, aL, de, df, dg, dh, di, dj, dk, dl, dm, hf int32
	var dn, ae, N, af, ag, ah, hg, bK, bL, aM, bM, bN, bO, bP, hh, do int32
	var hi, hj, l, n, o, p, q, r, s, t, hk, hl, hm, hn, ho, hp int32
	var u, hq, hr, hs int32
	_ = fQ
	x = 0
	dp = m.G1
	if dp == 2 {
		goto p
	}
	c = l0
	g = l1
	h = l2
	bQ = x
	bR = x
	aN = x
	aO = x
	bS = x
	bT = x
	bU = x
q:
	dE = m.G1
	if dE == 2 {
		goto r
	}
	i = x
s:
	dL = m.G1
	if dL == 0 {
		goto t
	}
	ai = bQ
	aQ = bR
	O = bS
	D = bT
	aR = bU
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	aj = ai
	aU = aQ
	ak = aN
	P = aO
w:
	dR = m.G1
	b2 = 0
	if base.B2i32(dR == b2)|base.B2i32(i == b2) != 0 {
		goto x
	}
	an = aU
y:
	es = m.G1
	if es == 0 {
		goto z
	}
	cg = aj
	a0 = an
	a1 = ak
	a2 = P
A:
	et = m.G1
	if et == 0 {
		goto B
	}
	ao = cg
	a3 = a0
	a4 = a1
	a5 = a2
e:
	eu = m.G1
	if eu != 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = ev
	ck = 0
	cl = base.B2i32(ao == 1)
D:
	ap = ao
	F = a3
	e = cj
	d = ck
	R = cl
f:
	ew = m.G1
	if ew == 0 {
		goto E
	}
	S = ap
	j = R
F:
	eA = m.G1
	if eA == 0 {
		goto G
	}
	ar = S
	T = F
H:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 1) != 0 {
		goto I
	}
	be = g
J:
	ff = m.G1
	if ff == 0 {
		ae = c
		N = be
		af = ar
		ag = T
		ah = j
		goto b
	}
	at = be
	I = ar
	au = T
K:
	fg = m.G1
	if fg == 0 {
		goto L
	}
	bf = c
M:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	br = bf
	bs = at
	bt = I
	z = au
g:
	f3 = m.G1
	if f3 == 0 {
		goto P
	}
	K = br
	B = bs
	az = bt
Q:
	f4 = m.G1
	if f4 == 0 {
		goto R
	}
	Y = az
S:
	f6 = m.G1
	if Y != 0 {
		goto T
	}
	cK = 1
U:
	if cK != 0 {
		goto V
	}
	cL = Y
W:
	gb = m.G1
	if gb != 0 {
		goto X
	}
	aA = O + 12
Y:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	cN = aA
aa:
	gf = m.G1
	if gf == 0 {
		goto ab
	}
	aB = K
	bv = cN
	aa = z
ac:
	gg = m.G1
	if gg|aB == 0 {
		ab = aa >> 1
		goto ad
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 5) != 0 {
		goto ae
	}
	cP = aB
af:
	ab = cP
ad:
	gk = m.G1
	if gk == 0 {
		goto ag
	}
	cS = ab
	cT = bv
	cU = aa
ah:
	L = cS
	bw = cT
	aG = cU
h:
	gp = m.G1
	if gp == 0 {
		goto ai
	}
	cV = B
	v = bw
	A = j
aj:
	f = L
	bx = cV
	cW = aG
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = m.G1
	if gs == 0 {
		goto al
	}
	ac = bx
	w = cW
am:
	gv = m.G1
	if ac != 0 {
		goto an
	}
	cY = 1
ao:
	if cY != 0 {
		goto ap
	}
	bA = ac
aq:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(i == 7) != 0 {
		goto ar
	}
	aH = bA
as:
	gD = m.G1
	if gD == 0 {
		goto at
	}
	c0 = aH
au:
	c1 = c0
av:
	gE = m.G1
	if gE == 0 {
		goto aw
	}
	bB = c1
ax:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(i == 8) != 0 {
		goto ay
	}
	bH = bB
az:
	hc = m.G1
	if hc == 0 {
		ae = f
		N = bH
		af = v
		ag = w
		ah = A
		goto b
	}
	bI = bH
i:
	hd = m.G1
	if hd == 0 {
		goto aA
	}
	df = f
	dg = bI
	dh = w
aB:
	di = df
	dj = dg
	dk = v
	dl = dh
	dm = A
aC:
	hf = m.G1
	if hf != 0 {
		goto aD
	}
	dn = 2
aE:
	ae = di
	N = dn
	af = dk
	ag = dl
	ah = dm
b:
	hg = m.G1
	if hg == 0 {
		goto aF
	}
	bK = ae
	bL = N
	aM = af
	bM = ag
	bN = ah
	bO = e
	bP = d
j:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(i == 9) != 0 {
		goto aG
	}
aH:
	hj = m.G1
	if hj == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 40
	dt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = du
	g = dD
	h = dv
	bQ = dw
	bR = dx
	aN = dy
	aO = dz
	bS = dA
	bT = dB
	bU = dC
	goto q
a:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = t
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = aR
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 40
	m.StepsLeft = b
	return 0
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	i = dK
	goto s
t:
	dM = m.G0
	bV = dM - 16
	m.G0 = bV
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if aP&8192 != 0 {
		goto aJ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bW = dN
aK:
	ai = base.B2i32(c <= 0)
	aQ = aP
	O = bV
	D = 1
	aR = bW
	goto u
aJ:
	bW = int32(uint32(aP)>>15) & 127
	goto aK
v:
	if ai != 0 {
		cg = ai
		a0 = aQ
		a1 = aN
		a2 = aO
		goto A
	}
	aS = 2
	bX = *(*int32)(unsafe.Add(a, uint32(c<<(uint(aS)%32)+g-4)))
	dP = m.G0
	bY = 16
	aT = dP - bY
	m.G0 = aT
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bZ
	dQ = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn6861(m, dQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aT + bY
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		ao = c
		a3 = aS
		a4 = b1
		a5 = bX
		goto e
	}
	aj = c
	aU = aS
	ak = b1
	P = bX
	goto w
x:
	aV = 0
	dS = m.G1
	if dS == 2 {
		goto aL
	}
	E = P
	b4 = aV
aM:
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	aW = aV
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	al = b4
	b6 = aV
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	am = al
aS:
	d8 = m.G1
	b7 = 0
	if base.B2i32(d8 == b7)|base.B2i32(aW == b7) != 0 {
		goto aT
	}
	aX = E
aU:
	eb = m.G1
	if eb == 0 {
		goto aV
	}
	Q = aX
	b8 = am
aW:
	ec = m.G1
	if ec == 0 {
		goto aX
	}
	aY = b8
aY:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aW == 1) != 0 {
		goto aZ
	}
	ca = Q
a0:
	eh = m.G1
	if eh == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	er = m.G1
	if er == 1 {
		l = c
		n = g
		o = aj
		p = aU
		q = ak
		r = P
		s = D
		t = 0
		goto a
	}
	an = aZ
	goto y
aL:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 8
	dW = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(b3)))
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	E = dX
	b4 = dY
	goto aM
k:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = cd
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cb
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = cc
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 8
	aZ = 0
	goto c
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aW = d5
	goto aO
aP:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	al = b5
	b6 = b5 & 32768
	goto aQ
aR:
	if b6 != 0 {
		Q = E
		b8 = al
		goto aW
	}
	am = int32(uint32(al)>>16) & 15
	goto aS
aT:
	m.StepsLeft = b - 1
	d9 = Fn3019(m, E, am)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		cb = E
		cc = am
		cd = 0
		goto k
	}
	aX = d9
	goto aU
aV:
	aZ = aX
	goto c
aX:
	ed = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	aY = ed
	goto aY
aZ:
	m.StepsLeft = b - 1
	ef = Fn3019(m, Q, aY)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eg = m.G1
	if eg == b9 {
		cb = Q
		cc = aY
		cd = b9
		goto k
	}
	ca = ef
	goto a0
a1:
	aZ = ca
	goto c
z:
	cf = aj - 1
	if cf != 0 {
		ao = cf
		a3 = an
		a4 = ak
		a5 = P
		goto e
	}
	ap = 0
	F = an
	e = 2
	d = D
	R = 1
	goto f
B:
	ch = 0
	if !(c < ch) {
		ci = 2
		ap = ch
		F = ci
		e = ci
		d = D
		R = 1
		goto f
	}
	bK = c
	bL = g
	aM = c
	bM = a0
	bN = a1
	bO = a2
	bP = D
	goto j
C:
	cj = a5
	ck = D
	cl = a4
	goto D
E:
	if R == 0 {
		bK = c
		bL = g
		aM = ap
		bM = F
		bN = R
		bO = e
		bP = d
		goto j
	}
	cm = 0
	ex = m.G0
	cn = 16
	a6 = ex - cn
	m.G0 = a6
	co = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = co
	ey = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	ez = Fn6862(m, ey)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + cn
	S = base.B2i32(ez != cm)
	j = base.B2i32(d == cm)
	goto F
G:
	if j != 0 {
		at = g
		I = S
		au = F
		goto K
	}
	if S != 0 {
		br = c
		bs = g
		bt = S
		z = F
		goto g
	}
	eB = m.G0
	a7 = eB - 16
	m.G0 = a7
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cp
	eC = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	m.StepsLeft = b - 1
	cq = Fn6879(m, eC)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		goto a2
	}
	aq = 0
a3:
	m.G0 = a7 + 16
	cr = 0
	cs = base.B2i32(aq&1 == cr)
	if cs == cr {
		goto a4
	}
	m.StepsLeft = b - 1
	eF = Fn6218(m, aq)
	a = m.M
	b = m.StepsLeft
	cu = cs
	cv = eF
a5:
	ar = cu
	T = cv
	goto H
a2:
	eD = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+32)))
	aq = eE
	goto a3
a4:
	ct = aq << 8
	cu = ct
	cv = ct | 14
	goto a5
I:
	a8 = 0
	eH = m.G1
	if eH == 2 {
		goto a6
	}
	as = h
	a9 = T
	ba = c
	bb = g
	bc = a8
	cw = a8
a7:
	eS = m.G1
	if eS == 2 {
		goto a8
	}
	cx = a8
a9:
	eZ = m.G1
	if eZ == 0 {
		goto ba
	}
	bd = cw
bb:
	e1 = m.G1
	cy = 0
	if base.B2i32(e1 == cy)|base.B2i32(cx == cy) != 0 {
		goto bc
	}
	cz = as
bd:
	e4 = m.G1
	if e4 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cB = 1
	fe = m.G1
	if fe == cB {
		l = c
		n = g
		o = ar
		p = T
		q = j
		r = e
		s = d
		t = cB
		goto a
	}
	be = cA
	goto J
a6:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 24
	eL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(G)))
	eN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(G)+20))
	as = eM
	a9 = eN
	ba = eO
	bb = eP
	bc = eQ
	cw = eR
	goto a7
bf:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bd
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	cA = 0
	goto l
a8:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cx = eY
	goto a9
ba:
	m.StepsLeft = b - 1
	e0 = Fn2420(m)
	a = m.M
	b = m.StepsLeft
	bd = e0
	goto bb
bc:
	m.StepsLeft = b - 1
	e2 = Fn2118(m, as, a9, ba, bb, bc, bd)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bf
	}
	cz = e2
	goto bd
be:
	cA = cz
	goto l
L:
	cC = base.B2i32(I == 0)
	if I == 0 {
		br = cC
		bs = at
		bt = I
		z = au
		goto g
	}
	bf = cC
	goto M
N:
	U = 0
	fi = m.G1
	if fi == 2 {
		goto bg
	}
	W = 16877429
	J = U
	cD = U
	cE = U
	bg = U
bh:
	fs = m.G1
	if fs == 2 {
		goto bi
	}
	av = U
bj:
	fz = m.G1
	if fz == 0 {
		goto bk
	}
	bh = cD
	y = cE
bl:
	fD = m.G1
	if fD == 0 {
		goto bm
	}
	aw = bh
bn:
	fE = m.G1
	cG = 0
	if base.B2i32(fE == cG)|base.B2i32(av == cG) != 0 {
		goto bo
	}
	ax = aw
bp:
	fH = m.G1
	if fH == 0 {
		goto bq
	}
	ay = bg
br:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(av == 1) != 0 {
		goto bs
	}
	bi = J
bt:
	fM = m.G1
	if fM == 0 {
		goto bu
	}
	bj = W
	bk = bi
	bl = ax
bv:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(av == 2) != 0 {
		goto bw
	}
m:
	fS = m.G1
	if fS == 0 {
		goto bx
	}
n:
	f2 = m.G1
	if f2 == 1 {
		l = bf
		n = at
		o = I
		p = au
		q = j
		r = e
		s = d
		t = 2
		goto a
	}
	goto O
bg:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 20
	fm = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(V)))
	fo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(V)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = fn
	J = fr
	cD = fo
	cE = fp
	bg = fq
	goto bh
d:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bq
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bm
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bp
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	goto n
bi:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	av = fy
	goto bj
bk:
	fA = m.G0
	cF = fA - 16
	m.G0 = cF
	m.StepsLeft = b - 1
	fB = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bh = base.B2i32(fC == 2)
	y = cF
	goto bl
bm:
	if bh != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = J
	aw = y + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	fF = Fn7102(m, aw)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bm = W
		bn = J
		bo = aw
		bp = bg
		bq = 0
		goto d
	}
	ax = fF
	goto bp
bq:
	fI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ay = fI
	goto br
bs:
	m.StepsLeft = b - 1
	fK = Fn2276(m, 0, ax, ay, W, J)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fL = m.G1
	if fL == cH {
		bm = W
		bn = J
		bo = ax
		bp = ay
		bq = cH
		goto d
	}
	bi = fK
	goto bt
bu:
	fN = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	fO = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = fN
	bk = fO
	bl = y + 12
	goto bv
bw:
	cI = 1
	m.StepsLeft = b - 1
	fQ = Fn6986(m, bj, bk, cI, bl)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cI {
		bm = bj
		bn = bk
		bo = bl
		bp = ay
		bq = 2
		goto d
	}
	goto m
bx:
	m.G0 = y + 16
	goto n
P:
	cJ = 2
	K = aR - 1
	B = cJ
	az = base.B2i32(z == cJ)
	goto Q
R:
	if az != 0 {
		L = K
		bw = az
		aG = z
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = f5
	goto S
T:
	cK = f6
	goto U
V:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 3) != 0 {
		goto by
	}
	bu = Y
bz:
	ga = m.G1
	if ga == 0 {
		goto bA
	}
bB:
	cL = bu
	goto W
by:
	m.StepsLeft = b - 1
	f8 = Fn6212(m, 16792768, 6)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		l = K
		n = B
		o = Y
		p = z
		q = j
		r = e
		s = d
		t = 3
		goto a
	}
	bu = f8
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[12])) = bu
	goto bB
X:
	aA = cL
	goto Y
Z:
	cM = 1
	m.StepsLeft = b - 1
	gd = Fn1752(m, z, 18625200, cM, aA)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cM {
		l = K
		n = B
		o = aA
		p = z
		q = j
		r = e
		s = d
		t = 4
		goto a
	}
	cN = gd
	goto aa
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = base.B2i32(Z == 10)
	if Z == 10 {
		L = K
		bw = cO
		aG = Z
		goto h
	}
	aB = base.B2i32(Z&1 == 0)
	bv = cO
	aa = Z
	goto ac
ae:
	m.StepsLeft = b - 1
	gi = Fn4175(m, aa)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		l = aB
		n = B
		o = bv
		p = aa
		q = j
		r = e
		s = d
		t = 5
		goto a
	}
	cP = gi
	goto af
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ&8192 != 0 {
		goto bC
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aC = gl
bD:
	if ab < 0 {
		goto bE
	}
	aE = ab
bF:
	aF = aC - 1
	gn = base.B2i32(aE < aF)
	if aE < aF {
		goto bG
	}
	cR = aF
bH:
	cS = cR
	cT = gn
	cU = aF
	goto ah
bC:
	aC = int32(uint32(cQ)>>15) & 127
	goto bD
bE:
	aD = ab + aC
	gm = base.B2i32(aD < 0)
	if aD < 0 {
		di = aD
		dj = B
		dk = gm
		dl = aC
		dm = j
		goto aC
	}
	aE = aD
	goto bF
bG:
	cR = aE
	goto bH
ai:
	gq = base.B2i32(L < 0)
	if L < 0 {
		ae = L
		N = B
		af = gq
		ag = aG
		ah = j
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	cV = gr
	v = h + 12
	A = h + 20
	goto aj
al:
	if bx&8192 != 0 {
		goto bI
	}
	gt = *(*int32)(unsafe.Add(a, uint32(A)))
	cX = gt
bJ:
	gu = *(*int32)(unsafe.Add(a, uint32(cX+f<<2)))
	ac = base.B2i32(d == 0)
	w = gu
	goto am
bI:
	cX = v
	goto bJ
an:
	cY = gv
	goto ao
ap:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(i == 6) != 0 {
		goto bK
	}
	by = ac
bL:
	gz = m.G1
	if gz == 0 {
		goto bM
	}
	bA = by
	goto aq
bK:
	m.StepsLeft = b - 1
	gx = Fn7050(m, w)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		l = f
		n = ac
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 6
		goto a
	}
	by = gx
	goto bL
bM:
	bz = by & -3
	if bz != 0 {
		c1 = bz
		goto av
	}
	bI = bz
	goto i
ar:
	m.StepsLeft = b - 1
	gB = Fn1399(m, w, e)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		l = f
		n = bA
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 7
		goto a
	}
	aH = gB
	goto as
at:
	cZ = base.B2i32(aH == 0)
	if aH == 0 {
		bI = cZ
		goto i
	}
	c0 = cZ
	goto au
aw:
	c2 = base.B2i32(1073741823 < uint32(f))
	if c2 != 0 {
		bB = c2
		goto ax
	}
	c3 = 1
	ae = f
	N = f<<(uint(c3)%32) | c3
	af = v
	ag = w
	ah = A
	goto b
ay:
	bC = 0
	gG = m.G1
	if gG == 2 {
		goto bN
	}
	ad = f
	c4 = bC
	c5 = bC
bO:
	gO = m.G1
	if gO == 2 {
		goto bP
	}
	c6 = bC
bQ:
	gV = m.G1
	if gV == 0 {
		goto bR
	}
	aI = c4
	aJ = c5
bS:
	gX = m.G1
	c8 = 0
	if base.B2i32(gX == c8)|base.B2i32(c6 == c8) != 0 {
		goto bT
	}
	C = aI
bU:
	g0 = m.G1
	if g0 == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hb = m.G1
	if hb == 1 {
		l = f
		n = bB
		o = v
		p = w
		q = A
		r = e
		s = d
		t = 8
		goto a
	}
	bH = dc
	goto az
bN:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	gM = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ad = gL
	c4 = gM
	c5 = gN
	goto bO
bW:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = 0
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ad
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aJ
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 12
	dc = 0
	goto o
bP:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	c6 = gU
	goto bQ
bR:
	c7 = ad >> 31
	gW = *(*int32)(unsafe.Add(a, _consts[13]))
	aI = gW
	aJ = c7 ^ ad - c7
	goto bS
bT:
	bE = 1
	m.StepsLeft = b - 1
	gY = Fn1529(m, aI, bE, bE)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == bE {
		goto bW
	}
	C = gY
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if bF&16384 != 0 {
		goto bX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = aJ
	da = bF
	db = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = db
	if ad < 0 {
		goto bZ
	}
b0:
	dc = C
	goto o
bX:
	c9 = bF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	da = c9
	db = aJ
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(C))) = da & -8193
	goto b0
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK&8192 != 0 {
		goto b1
	}
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = he
b2:
	if f < bJ {
		goto b3
	}
	dd = bJ
b4:
	aL = dd - 1
	de = base.B2i32(0 <= aL)
	if 0 <= aL {
		f = aL
		bx = aK
		cW = de
		goto ak
	}
	df = aL
	dg = aK
	dh = de
	goto aB
b1:
	bJ = int32(uint32(aK)>>15) & 127
	goto b2
b3:
	dd = f
	goto b4
aD:
	dn = dj
	goto aE
aF:
	m.G0 = O + 16
	m.StepsLeft = b
	return N
aG:
	do = 1
	m.StepsLeft = b - 1
	Fn6875(m, aM, 0, do)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == do {
		l = bK
		n = bL
		o = aM
		p = bM
		q = bN
		r = bO
		s = bP
		t = 9
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, h, a4, a5, T, ae, af, ag, ah, ai, a6 int32
	var a7, aj, ak, al, am, cb, cc, cd, ce, cf, cg, ch, o, ci, cj, a8 int32
	var a9, aD, U, O, ck, V, cl, ba, aE, bb, cm, an, ao, cn, bc, bd int32
	var co, cp, l, cq, cr, be, cs, bf, bg, aF, ap, ct, bh, bi, cu, cv int32
	var bj, W, aG, aH, i, cw, bk, bl, bm, bn, p, t, j, bo, bp, X int32
	var Y, bq, aI, g, br, q, r, cx, bs, aJ, cy, aq, cz, cA, bt, bu int32
	var cB, bv, bw, ar, aK, aL, s, cC, cD, cE, f, cF, bx, as, P, n int32
	var cG, cH, by, cI, at, k, cJ, cK, cL, J, cM, bz, Q, bA, cN, cO int32
	var au, cP, cQ, cR, av, cS, cT, cU, aw, bB, aM, aN, cV, aO, bC, Z int32
	var K, cW, cX, aa, ax, cY, ay, aP, aQ, cZ, c0, c1, az, aR, aS, L int32
	var R, c2, bD, bE, bF, bG, ab, ac, N, bH, S, bI, c3, bJ, c4, c5 int32
	var bK, c6, aT, bL, c7, c8, bM, c9, aU, aA, ad, da, db, dc, bN, aV int32
	var bO, bP, bQ, aW, aX, aB, aY, aZ, a0, a1, a2, dd, a3, de, aC, df int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	c = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	h = l0
	a4 = c
	a5 = c
	T = c
	ae = c
	af = c
	ag = c
	ah = c
	ai = c
	a6 = c
	a7 = c
	aj = c
	ak = c
	al = c
	am = c
k:
	cb = m.G1
	if cb == 2 {
		goto l
	}
	o = c
m:
	ci = m.G1
	if ci == 0 {
		goto n
	}
	aD = a4
	U = a5
	O = a6
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	an = aD
	ao = a7
q:
	cn = m.G1
	bc = 0
	if base.B2i32(cn == bc)|base.B2i32(o == bc) != 0 {
		goto r
	}
	l = T
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	aF = h
	ap = an
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	W = aF
	aG = ap
	aH = l
	i = ao
c:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	bl = aH
	bm = ae
	bn = ah
	p = aj
	t = am
z:
	j = W
	bo = aG
	bp = U
	X = bl
	Y = bm
	bq = af
	aI = ag
	g = bn
	br = ai
	q = ak
	r = al
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto B
	}
	ar = bo
	aK = bp
	aL = bq
	s = br
C:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 2) != 0 {
		goto D
	}
	f = aI
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	as = ar
	P = aK
	n = aL
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	at = as
	k = Y
I:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	J = X
K:
	cM = m.G1
	if cM == 0 {
		goto L
	}
	bz = at
M:
	Q = bz
	bA = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto O
	}
	au = bA
P:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(o == 4) != 0 {
		goto Q
	}
	av = au
R:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(o == 5) != 0 {
		goto S
	}
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	aM = Q
	aN = av
V:
	cV = m.G1
	if cV == 0 {
		az = j
		aR = aM
		aS = aN
		L = J
		R = k
		goto d
	}
	aO = aM
	bC = aN
	Z = J
	K = k
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	ay = j
	aP = aO
	aQ = bC
Y:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(o == 6) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	az = ay
	aR = aP
	aS = aQ
	L = Z
	R = K
d:
	c2 = m.G1
	if c2 == 0 {
		goto ac
	}
	bF = aR
	bG = n
	ab = q
	ac = r
ad:
	N = bF
	bH = aS
	S = bG
	bI = s
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if c3 == 0 {
		goto af
	}
	aA = bH
	ad = bI
ag:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 7) != 0 {
		goto ah
	}
ai:
	dc = m.G1
	if dc == 0 {
		goto aj
	}
	bP = aA
	bQ = S
ak:
	aW = az
	aX = bP
	aB = L
	aY = R
	aZ = bQ
	a0 = ad
	a1 = ab
	a2 = ac
e:
	dd = m.G1
	if dd == 0 {
		goto al
	}
am:
	aC = aB
b:
	df = m.G1
	if df == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 60
	bV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = bW
	a4 = bX
	a5 = bY
	T = ca
	ae = bZ
	af = b0
	ag = b1
	ah = b2
	ai = b3
	a6 = b4
	a7 = b5
	aj = b6
	ak = b7
	al = b8
	am = b9
	goto k
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = I
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = H
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 60
	m.StepsLeft = b
	return 0
l:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	o = ch
	goto m
n:
	cj = m.G0
	a8 = cj - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = a9
	U = a9 & 8192
	O = a8
	goto o
p:
	if U == 0 {
		goto ao
	}
	ba = int32(uint32(aD) >> 15)
	aE = ba & 127
	if aE != 0 {
		W = h
		aG = ba
		aH = T
		i = aE
		goto c
	}
	bb = aE
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[14]))
	an = cm
	ao = bb
	goto q
ao:
	V = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if V == 0 {
		bb = V
		goto ap
	}
	cl = base.B2i32(0 < V)
	if 0 < V {
		W = h
		aG = cl
		aH = T
		i = V
		goto c
	}
	aC = 0
	goto b
r:
	bd = 0
	m.StepsLeft = b - 1
	co = Fn1339(m, an, bd)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		u = h
		v = an
		w = U
		x = T
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bd
		goto a
	}
	l = co
	goto s
t:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cr&32 != 0 {
		goto aq
	}
	be = h + 20
	cs = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = cs
ar:
	aF = bf
	ap = bg
	goto u
aq:
	bf = h
	bg = h + 12
	goto ar
v:
	bh = 0
	m.StepsLeft = b - 1
	Fn1343(m, l, bh, bh, ap, l)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cu = m.G1
	if cu == bi {
		u = aF
		v = ap
		w = U
		x = l
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = ao
		E = aj
		F = ak
		G = al
		H = am
		I = bi
		goto a
	}
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if bj&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		aC = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bj & -4161537
	aC = l
	goto b
y:
	bk = 0
	bl = bk
	bm = -1
	bn = bk
	p = W + 12
	t = W + 20
	goto z
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = bs & 8192
	if aJ != 0 {
		goto as
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = cy
at:
	cz = base.B2i32(aq <= g)
	if aq <= g {
		goto au
	}
	if aJ != 0 {
		goto av
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	bt = cA
aw:
	bu = g << 2
	cB = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	bv = bu
	bw = cB
ax:
	ar = bw
	aK = bv
	aL = aq
	s = aJ
	goto C
as:
	aq = int32(uint32(bs)>>15) & 127
	goto at
au:
	bv = cz
	bw = 2
	goto ax
av:
	bt = p
	goto aw
D:
	m.StepsLeft = b - 1
	cD = Fn4368(m, ar, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		u = j
		v = ar
		w = aK
		x = X
		y = Y
		z = aL
		A = aI
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 2
		goto a
	}
	f = cD
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bx & 8192
	P = base.B2i32(0 <= Y)
	n = bx
	goto G
H:
	if P != 0 {
		aO = as
		bC = P
		Z = X
		K = Y
		goto W
	}
	if as != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	by = cH
az:
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	at = cI
	k = by
	goto I
ay:
	by = int32(uint32(n)>>15) & 127
	goto az
J:
	m.StepsLeft = b - 1
	cK = Fn1339(m, at, k)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		u = j
		v = at
		w = P
		x = X
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 3
		goto a
	}
	J = cK
	goto K
L:
	if k <= 0 {
		aW = j
		aX = P
		aB = J
		aY = k
		aZ = n
		a0 = s
		a1 = q
		a2 = r
		goto e
	}
	bz = 0
	goto M
O:
	cO = *(*int32)(unsafe.Add(a, _consts[14]))
	au = cO
	goto P
Q:
	m.StepsLeft = b - 1
	cQ = Fn1339(m, au, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		u = j
		v = Q
		w = au
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 4
		goto a
	}
	av = cQ
	goto R
S:
	m.StepsLeft = b - 1
	Fn1351(m, J, Q, av)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		u = j
		v = Q
		w = av
		x = J
		y = k
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 5
		goto a
	}
	goto T
U:
	aw = Q + 1
	bB = base.B2i32(k != aw)
	if k != aw {
		Q = aw
		bA = bB
		goto N
	}
	aM = aw
	aN = bB
	goto V
X:
	if aO != 0 {
		goto aA
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aa = cX
aB:
	ax = base.B2i32(K != aa)
	if ax == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = K
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	ay = cY
	aP = aa
	aQ = ax
	goto Y
aA:
	aa = int32(uint32(n)>>15) & 127
	goto aB
aC:
	if K != 0 {
		az = j
		aR = aa
		aS = ax
		L = Z
		R = K
		goto d
	}
	aW = j
	aX = ax
	aB = Z
	aY = 0
	aZ = n
	a0 = s
	a1 = q
	a2 = r
	goto e
Z:
	m.StepsLeft = b - 1
	Fn2269(m, ay, 16936619, O)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		u = ay
		v = aP
		w = aQ
		x = Z
		y = K
		z = n
		A = f
		B = g
		C = s
		D = i
		E = p
		F = q
		G = r
		H = t
		I = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bD = 12
	bE = 0
	bF = bE
	bG = bE
	ab = f + bD
	ac = L + bD
	goto ad
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if bJ&8192 == 0 {
		goto aD
	}
	if uint32(N) < uint32(int32(uint32(bJ)>>15)&127) {
		bK = ac
		goto f
	}
	aT = 2
g:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&8192 == 0 {
		goto aE
	}
	if uint32(N) < uint32(int32(uint32(bL)>>15)&127) {
		bM = ab
		goto h
	}
	aU = 2
i:
	aA = aU
	ad = aT
	goto ag
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(bK+S)))
	aT = c6
	goto g
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	bK = c5
	goto f
aD:
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N < c4 {
		goto aF
	}
	aT = 2
	goto g
h:
	c9 = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	aU = c9
	goto i
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bM = c8
	goto h
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if N < c7 {
		goto aG
	}
	aU = 2
	goto i
ah:
	m.StepsLeft = b - 1
	Fn1351(m, ad, g, aA)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = az
		v = N
		w = aA
		x = L
		y = R
		z = S
		A = f
		B = g
		C = ad
		D = i
		E = p
		F = ab
		G = ac
		H = t
		I = 7
		goto a
	}
	goto ai
aj:
	bN = S + 4
	aV = N + 1
	bO = base.B2i32(R != aV)
	if R != aV {
		N = aV
		bH = bO
		S = bN
		bI = ad
		goto ae
	}
	bP = bO
	bQ = bN
	goto ak
al:
	a3 = g + 1
	de = base.B2i32(a3 != i)
	if a3 != i {
		j = aW
		bo = de
		bp = aX
		X = aB
		Y = aY
		bq = aZ
		aI = f
		g = a3
		br = a0
		q = a1
		r = a2
		goto A
	}
	goto am
an:
	m.G0 = O + 16
	m.StepsLeft = b
	return aC
}
func Fn1710(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cY, cZ, c0, c1, c2, l, c3, c4, c5, c6, c7, c8, c9, da, e int32
	var x, bx, ab, O, B, by, C, db, dc, dd, de, df, dg, dh, g, di int32
	var dj, bz, dk, ac, f, dl, a1, bA, a2, dm, bB, a3, dn, do, dp, dq int32
	var dr, bC, ds, dt, bD, bE, du, dv, dw, dx, dy, dz, dA, bF, dB, dC int32
	var bG, dD, ad, ae, dE, dF, bH, af, dG, bI, dH, dI, bJ, a4, dJ, dK int32
	var dL, dM, dN, dO, dP, bK, dQ, dR, dS, bL, dT, h, dU, dV, bM, bN int32
	var dW, ag, D, dX, ah, dY, dZ, ai, P, Q, d0, d1, bO, d2, aj, d3 int32
	var bP, d4, bQ, bR, ak, al, E, am, bS, d5, bT, a5, R, an, y, ao int32
	var d6, bU, d7, d, ap, d8, a6, bV, a7, d9, a8, ea, eb, ec, ed, ee int32
	var bW, ef, eg, bX, bY, eh, ei, ej, ek, el, em, en, bZ, eo, ep, b0 int32
	var eq, aq, ar, er, es, b1, as, et, b2, eu, ev, b3, a9, ew, ex, ey int32
	var ez, eA, eB, eC, b4, eD, eE, eF, b5, eG, i, eH, eI, b6, b7, eJ int32
	var at, F, eK, au, eL, eM, av, S, T, eN, eO, eP, aw, eQ, b8, eR int32
	var b9, ca, ax, ay, G, az, eS, cb, cc, cd, ce, ba, bb, bc, bd, aA int32
	var eT, cf, aB, be, eU, bf, eV, cg, z, ch, c, aC, bg, U, A, eW int32
	var eX, bh, eY, bi, ci, cj, bj, H, eZ, bk, e0, e1, e2, e3, e4, ck int32
	var e5, e6, cl, cm, e7, e8, e9, fa, fb, fc, fd, cn, fe, ff, co, fg int32
	var aD, aE, fh, fi, cp, aF, fj, cq, fk, fl, cr, bl, fm, fn, fo, fp int32
	var fq, fr, fs, cs, ft, fu, fv, ct, fw, j, fx, fy, fz, fA, cu, I int32
	var aG, fB, aH, fC, fD, aI, V, W, fE, fF, fG, aJ, fH, cv, fI, cw int32
	var cx, J, aK, aL, aM, fJ, cy, cz, cA, cB, bm, X, aN, aO, fK, cC int32
	var cD, fL, Y, aP, fM, bn, bo, cE, cF, bp, K, fN, bq, fO, fP, fQ int32
	var fR, fS, cG, fT, fU, cH, cI, fV, fW, fX, fY, fZ, f0, f1, cJ, f2 int32
	var f3, cK, f4, aQ, aR, f5, f6, cL, aS, f7, cM, f8, f9, cN, br, ga int32
	var gb, gc, gd, ge, gf, gg, cO, gh, gi, gj, cP, gk, k, gl, gm, cQ int32
	var gn, cR, L, aT, gp, aU, gq, gr, aV, Z, aa, gs, gt, gu, aW, gv int32
	var cS, gw, cT, cU, N, aX, aY, aZ, cV, gx, cW, bs, bt, bu, bv, bw int32
	var gy, cX, a0, gz, n, o, p, q, r, s, t, u, gA, gB, gC, gD int32
	var gE, gF, v, gG, gH, gI int32
	w = 0
	cY = m.G1
	if cY == 2 {
		goto w
	}
	e = l0
	x = l1
	bx = w
	ab = w
	O = w
	B = w
	by = w
	C = w
x:
	db = m.G1
	if db == 2 {
		goto y
	}
	g = w
z:
	di = m.G1
	if di == 0 {
		goto A
	}
	ac = bx
	f = by
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	a2 = ac
D:
	dm = m.G1
	bB = 0
	if base.B2i32(dm == bB)|base.B2i32(g == bB) != 0 {
		goto E
	}
	h = a2
F:
	dU = m.G1
	if dU == 0 {
		goto G
	}
	ag = ab
	D = O
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	ai = h
	P = ag
	Q = B
J:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	aj = ai
L:
	d3 = m.G1
	if d3 == 0 {
		goto M
	}
	bQ = aj
	bR = D
N:
	ak = bQ
	al = P
	E = bR
	am = Q
b:
	if E != 0 {
		goto O
	}
	bS = e + 16
P:
	d5 = m.G1
	if d5 != 0 {
		goto Q
	}
	bT = bS
R:
	a5 = ak
	R = al
	an = E
	y = am
	ao = bT
g:
	d6 = m.G1
	if d6 == 0 {
		goto S
	}
	d = ao
	ap = a5
T:
	d8 = m.G1
	if d8 == 0 {
		goto U
	}
	a7 = ap
V:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
	i = a7
X:
	eH = m.G1
	if eH == 0 {
		goto Y
	}
	at = R
	F = an
Z:
	eK = m.G1
	if eK == 0 {
		goto aa
	}
	av = i
	S = at
	T = y
ab:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 3) != 0 {
		goto ac
	}
	aw = av
ad:
	eQ = m.G1
	if eQ == 0 {
		goto ae
	}
	b9 = aw
	ca = F
af:
	ax = b9
	ay = S
	G = ca
	az = T
c:
	eS = m.G1
	if eS != 0 {
		goto ag
	}
	cb = d + 16
	if G != 0 {
		goto ah
	}
	cc = cb
ai:
	cd = cb
	ce = cc
aj:
	ba = cd
	bb = ax
	bc = ay
	bd = az
	aA = ce
h:
	eT = m.G1
	if eT == 0 {
		goto ak
	}
	aB = ba
	be = bb
al:
	eU = m.G1
	if eU == 0 {
		goto am
	}
	cg = be
	z = aA
an:
	ch = aB
	c = x
	aC = cg
	bg = bc
	U = bd
	A = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	bh = ch
aq:
	eY = m.G1
	if eY == 0 {
		goto ar
	}
	bj = bh
	H = bg
as:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	j = aC
au:
	fx = m.G1
	if fx == 0 {
		goto av
	}
	I = bj
	aG = U
aw:
	fB = m.G1
	if fB == 0 {
		goto ax
	}
	aI = j
	V = H
	W = aG
ay:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto az
	}
	aJ = aI
aA:
	fH = m.G1
	if fH == 0 {
		goto aB
	}
	cw = I
	cx = aJ
aC:
	J = cw
	aK = cx
	aL = V
	aM = W
d:
	fJ = m.G1
	if fJ != 0 {
		goto aD
	}
	cy = c + 16
	if J != 0 {
		goto aE
	}
	cz = cy
aF:
	cA = cy
	cB = cz
aG:
	bm = cA
	X = aL
	aN = aM
	aO = cB
i:
	fK = m.G1
	if fK == 0 {
		goto aH
	}
	Y = aO
	aP = bm
aI:
	fM = m.G1
	if fM == 0 {
		goto aJ
	}
	bp = aP
	K = aN
aK:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto aL
	}
	k = X
aM:
	gl = m.G1
	if gl == 0 {
		goto aN
	}
	L = bp
	aT = A
aO:
	gp = m.G1
	if gp == 0 {
		goto aP
	}
	aV = k
	Z = K
	aa = aT
aQ:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 7) != 0 {
		goto aR
	}
	aW = aV
aS:
	gv = m.G1
	if gv == 0 {
		goto aT
	}
	cT = L
	cU = aW
aU:
	N = cT
	aX = cU
	aY = Z
	aZ = aa
e:
	if N != 0 {
		goto aV
	}
	cV = c + 16
aW:
	gx = m.G1
	if gx != 0 {
		goto aX
	}
	cW = cV
aY:
	bs = N
	bt = aX
	bu = aY
	bv = aZ
	bw = cW
j:
	gy = m.G1
	if gy == 0 {
		goto aZ
	}
a0:
	a0 = Y
f:
	gz = m.G1
	if gz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 32
	c2 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = c3
	x = da
	bx = c4
	ab = c5
	O = c6
	B = c7
	by = c8
	C = c9
	goto x
a:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = u
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 32
	m.StepsLeft = b
	return 0
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	g = dh
	goto z
A:
	dj = m.G0
	bz = dj - 16
	m.G0 = bz
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ac = base.B2i32(dk&1 == 0)
	f = bz
	goto B
C:
	if ac == 0 {
		goto a2
	}
	bA = ac
a3:
	a5 = bA
	R = ab
	an = O
	y = B
	ao = e + 16
	goto g
a4:
	a2 = a1
	goto D
a2:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if a1 != 0 {
		goto a4
	}
	bA = a1
	goto a3
E:
	a3 = 0
	dn = m.G1
	if dn == 2 {
		goto a5
	}
	bD = a3
	bE = a3
a6:
	du = m.G1
	if du == 2 {
		goto a7
	}
	bF = a3
a8:
	dB = m.G1
	if dB == 0 {
		goto a9
	}
	ad = bD
	ae = bE
ba:
	dE = m.G1
	if dE == 0 {
		goto bb
	}
	af = ad
bc:
	dG = m.G1
	bI = 0
	if base.B2i32(dG == bI)|base.B2i32(bF == bI) != 0 {
		goto bd
	}
	bJ = af
be:
	a4 = bJ
k:
	dJ = m.G1
	if dJ == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dT = m.G1
	if dT == 1 {
		n = e
		o = x
		p = a2
		q = ab
		r = O
		s = B
		t = C
		u = 0
		goto a
	}
	h = bL
	goto F
a5:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = ds
	bE = dt
	goto a6
bg:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = af
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ae
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 8
	bL = 0
	goto l
a7:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bF = dA
	goto a8
a9:
	dC = m.G0
	bG = dC - 16
	m.G0 = bG
	dD = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = dD
	ae = bG
	goto ba
bb:
	if ad == 0 {
		goto bh
	}
	dF = *(*int32)(unsafe.Add(a, _consts[16]))
	if dF == 0 {
		a4 = ad
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bH
	af = bH
	goto bc
bh:
	a4 = 18634480
	goto k
bd:
	m.StepsLeft = b - 1
	dH = Fn7137(m, af)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto bg
	}
	bJ = dH
	goto be
bf:
	m.G0 = ae + 16
	bL = a4
	goto l
G:
	if h == 0 {
		goto m
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(h+72))))
	if dV != 0 {
		goto m
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(h+73))))
	if bM == 0 {
		a5 = h
		R = bM
		an = O
		y = B
		ao = e + 16
		goto g
	}
m:
	bN = 0
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ag = base.B2i32(dW&1 == bN)
	D = bN
	goto H
I:
	if ag != 0 {
		ak = h
		al = ag
		E = D
		am = B
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+96)))
	dY = base.B2i32(ah == 0)
	if ah == 0 {
		ak = h
		al = ah
		E = D
		am = dY
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = dZ
	P = ah
	Q = f + 12
	goto J
K:
	m.StepsLeft = b - 1
	d1 = Fn5738(m, P, ai, Q)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d2 = m.G1
	if d2 == bO {
		n = e
		o = x
		p = ai
		q = P
		r = D
		s = Q
		t = C
		u = bO
		goto a
	}
	aj = d1
	goto L
M:
	bP = base.B2i32(aj == 0)
	if aj == 0 {
		ak = bP
		al = P
		E = D
		am = Q
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = bP
	bR = d4
	goto N
O:
	bS = E
	goto P
Q:
	bT = e
	goto R
S:
	bU = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	d = bU
	ap = base.B2i32(d7&1 == 0)
	goto T
U:
	if ap == 0 {
		goto bi
	}
	bV = ap
bj:
	ba = d
	bb = bV
	bc = R
	bd = y
	aA = d + 16
	goto h
bk:
	a7 = a6
	goto V
bi:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if a6 != 0 {
		goto bk
	}
	bV = a6
	goto bj
W:
	a8 = 0
	ea = m.G1
	if ea == 2 {
		goto bl
	}
	bX = a8
	bY = a8
bm:
	eh = m.G1
	if eh == 2 {
		goto bn
	}
	bZ = a8
bo:
	eo = m.G1
	if eo == 0 {
		goto bp
	}
	aq = bX
	ar = bY
bq:
	er = m.G1
	if er == 0 {
		goto br
	}
	as = aq
bs:
	et = m.G1
	b2 = 0
	if base.B2i32(et == b2)|base.B2i32(bZ == b2) != 0 {
		goto bt
	}
	b3 = as
bu:
	a9 = b3
n:
	ew = m.G1
	if ew == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eG = m.G1
	if eG == 1 {
		n = d
		o = x
		p = a7
		q = R
		r = an
		s = y
		t = C
		u = 2
		goto a
	}
	i = b5
	goto X
bl:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 8
	ee = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bW)))
	eg = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = ef
	bY = eg
	goto bm
bw:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = as
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ar
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 8
	b5 = 0
	goto o
bn:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bZ = en
	goto bo
bp:
	ep = m.G0
	b0 = ep - 16
	m.G0 = b0
	eq = *(*int32)(unsafe.Add(a, _consts[15]))
	aq = eq
	ar = b0
	goto bq
br:
	if aq == 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, _consts[16]))
	if es == 0 {
		a9 = aq
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b1
	as = b1
	goto bs
bx:
	a9 = 18634480
	goto n
bt:
	m.StepsLeft = b - 1
	eu = Fn7137(m, as)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bw
	}
	b3 = eu
	goto bu
bv:
	m.G0 = ar + 16
	b5 = a9
	goto o
Y:
	if i == 0 {
		goto p
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if eI != 0 {
		goto p
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if b6 == 0 {
		ba = d
		bb = i
		bc = b6
		bd = y
		aA = d + 16
		goto h
	}
p:
	b7 = 0
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = base.B2i32(eJ&1 == b7)
	F = b7
	goto Z
aa:
	if at != 0 {
		ax = i
		ay = at
		G = F
		az = y
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+96)))
	eL = base.B2i32(au == 0)
	if au == 0 {
		ax = i
		ay = au
		G = F
		az = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	av = eM
	S = au
	T = f + 12
	goto ab
ac:
	m.StepsLeft = b - 1
	eO = Fn5738(m, S, av, T)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		n = d
		o = x
		p = av
		q = S
		r = F
		s = T
		t = C
		u = 3
		goto a
	}
	aw = eO
	goto ad
ae:
	b8 = base.B2i32(aw == 0)
	if aw == 0 {
		ax = b8
		ay = S
		G = F
		az = T
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = b8
	ca = eR
	goto af
ag:
	cd = d
	ce = G
	goto aj
ah:
	cc = G
	goto ai
ak:
	cf = 0
	aB = cf
	be = base.B2i32(x == cf)
	goto al
am:
	if be != 0 {
		a0 = aB
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	eV = base.B2i32(bf == 0)
	if bf == 0 {
		a0 = aB
		goto f
	}
	cg = eV
	z = bf
	goto an
ap:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bh = base.B2i32(eX&1 == 0)
	goto aq
ar:
	if bh == 0 {
		goto by
	}
	cj = bg
bz:
	bm = aC
	X = cj
	aN = U
	aO = c + 16
	goto i
bA:
	bj = ci
	H = bi
	goto as
by:
	bi = c + 96
	ci = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ci != 0 {
		goto bA
	}
	cj = bi
	goto bz
at:
	bk = 0
	e0 = m.G1
	if e0 == 2 {
		goto bB
	}
	cl = bk
	cm = bk
bC:
	e7 = m.G1
	if e7 == 2 {
		goto bD
	}
	cn = bk
bE:
	fe = m.G1
	if fe == 0 {
		goto bF
	}
	aD = cl
	aE = cm
bG:
	fh = m.G1
	if fh == 0 {
		goto bH
	}
	aF = aD
bI:
	fj = m.G1
	cq = 0
	if base.B2i32(fj == cq)|base.B2i32(cn == cq) != 0 {
		goto bJ
	}
	cr = aF
bK:
	bl = cr
q:
	fm = m.G1
	if fm == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fw = m.G1
	if fw == 1 {
		n = bj
		o = c
		p = aC
		q = H
		r = z
		s = U
		t = A
		u = 4
		goto a
	}
	j = ct
	goto au
bB:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = e5
	cm = e6
	goto bC
bM:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aF
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = aE
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 8
	ct = 0
	goto r
bD:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	cn = fd
	goto bE
bF:
	ff = m.G0
	co = ff - 16
	m.G0 = co
	fg = *(*int32)(unsafe.Add(a, _consts[15]))
	aD = fg
	aE = co
	goto bG
bH:
	if aD == 0 {
		goto bN
	}
	fi = *(*int32)(unsafe.Add(a, _consts[16]))
	if fi == 0 {
		bl = aD
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cp
	aF = cp
	goto bI
bN:
	bl = 18634480
	goto q
bJ:
	m.StepsLeft = b - 1
	fk = Fn7137(m, aF)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bM
	}
	cr = fk
	goto bK
bL:
	m.G0 = aE + 16
	ct = bl
	goto r
av:
	if j == 0 {
		goto s
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if fy != 0 {
		goto s
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if fz == 0 {
		bm = j
		X = H
		aN = U
		aO = c + 16
		goto i
	}
s:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cu = 0
	I = cu
	aG = base.B2i32(fA&1 == cu)
	goto aw
ax:
	if aG != 0 {
		J = I
		aK = j
		aL = H
		aM = aG
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	fC = base.B2i32(aH == 0)
	if aH == 0 {
		J = I
		aK = j
		aL = aH
		aM = fC
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = fD
	V = aH
	W = f + 12
	goto ay
az:
	m.StepsLeft = b - 1
	fF = Fn5738(m, V, aI, W)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = I
		o = c
		p = aI
		q = V
		r = z
		s = W
		t = A
		u = 5
		goto a
	}
	aJ = fF
	goto aA
aB:
	cv = base.B2i32(aJ == 0)
	if aJ == 0 {
		J = I
		aK = cv
		aL = V
		aM = W
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cw = fI
	cx = cv
	goto aC
aD:
	cA = aK
	cB = J
	goto aG
aE:
	cz = J
	goto aF
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(aO+16)))
	cD = base.B2i32(z == cC)
	if z == cC {
		a0 = cD
		goto f
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Y = cD
	aP = base.B2i32(fL&1 == 0)
	goto aI
aJ:
	if aP == 0 {
		goto bO
	}
	cE = aP
	cF = aN
bP:
	bs = cE
	bt = X
	bu = cF
	bv = A
	bw = c + 16
	goto j
bQ:
	bp = bo
	K = bn
	goto aK
bO:
	bn = c + 96
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != 0 {
		goto bQ
	}
	cE = bo
	cF = bn
	goto bP
aL:
	bq = 0
	fO = m.G1
	if fO == 2 {
		goto bR
	}
	cH = bq
	cI = bq
bS:
	fV = m.G1
	if fV == 2 {
		goto bT
	}
	cJ = bq
bU:
	f2 = m.G1
	if f2 == 0 {
		goto bV
	}
	aQ = cH
	aR = cI
bW:
	f5 = m.G1
	if f5 == 0 {
		goto bX
	}
	aS = aQ
bY:
	f7 = m.G1
	cM = 0
	if base.B2i32(f7 == cM)|base.B2i32(cJ == cM) != 0 {
		goto bZ
	}
	cN = aS
b0:
	br = cN
t:
	ga = m.G1
	if ga == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gk = m.G1
	if gk == 1 {
		n = Y
		o = c
		p = bp
		q = X
		r = z
		s = K
		t = A
		u = 6
		goto a
	}
	k = cP
	goto aM
bR:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	fU = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = fT
	cI = fU
	goto bS
b2:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aS
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = aR
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cP = 0
	goto u
bT:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cJ = f1
	goto bU
bV:
	f3 = m.G0
	cK = f3 - 16
	m.G0 = cK
	f4 = *(*int32)(unsafe.Add(a, _consts[15]))
	aQ = f4
	aR = cK
	goto bW
bX:
	if aQ == 0 {
		goto b3
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[16]))
	if f6 == 0 {
		br = aQ
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cL
	aS = cL
	goto bY
b3:
	br = 18634480
	goto t
bZ:
	m.StepsLeft = b - 1
	f8 = Fn7137(m, aS)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		goto b2
	}
	cN = f8
	goto b0
b1:
	m.G0 = aR + 16
	cP = br
	goto u
aN:
	if k == 0 {
		goto v
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if gm != 0 {
		goto v
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if cQ == 0 {
		bs = cQ
		bt = k
		bu = K
		bv = A
		bw = c + 16
		goto j
	}
v:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cR = 0
	L = cR
	aT = base.B2i32(gn&1 == cR)
	goto aO
aP:
	if aT != 0 {
		N = L
		aX = k
		aY = K
		aZ = aT
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	gq = base.B2i32(aU == 0)
	if aU == 0 {
		N = L
		aX = k
		aY = aU
		aZ = gq
		goto e
	}
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = gr
	Z = aU
	aa = f + 12
	goto aQ
aR:
	m.StepsLeft = b - 1
	gt = Fn5738(m, Z, aV, aa)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		n = Y
		o = c
		p = L
		q = aV
		r = z
		s = Z
		t = aa
		u = 7
		goto a
	}
	aW = gt
	goto aS
aT:
	cS = base.B2i32(aW == 0)
	if aW == 0 {
		N = L
		aX = cS
		aY = Z
		aZ = aa
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = gw
	cU = cS
	goto aU
aV:
	cV = N
	goto aW
aX:
	cW = c
	goto aY
aZ:
	cX = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if cX != 0 {
		ch = Y
		c = cX
		aC = bs
		bg = bt
		U = bu
		A = bv
		goto ao
	}
	goto a0
a1:
	m.G0 = f + 16
	m.StepsLeft = b
	return a0
}
func Fn1926(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, f, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, cB int32
	var cC, cD, cE, cF, cG, cH, F, cI, cJ, a1, a2, a3, a4, cK, V, a5 int32
	var k, r, cL, cM, w, a6, a7, W, cN, X, a8, Y, a9, cO, G, cP int32
	var Z, cQ, cR, ba, cS, bb, cT, bc, bd, cU, aa, be, bf, bg, bh, bi int32
	var bj, g, l, n, bk, bl, ab, ac, ad, ae, bm, bn, af, bo, ag, o int32
	var p, bp, bq, br, cV, bs, cW, bt, bu, H, bv, ah, bw, bx, I, h int32
	var by, s, ai, aj, cX, bz, bA, bB, t, bC, q, bD, v, x, cY, cZ int32
	var J, j, c0, bE, c1, c2, y, c3, c4, c5, ak, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, z, al, am, K, L, bN, c6, bO, c7, c8, c9, da, db int32
	var bP, dc, dd, an, bQ, de, df, dg, dh, di, dj, dk, bR, dl, dm, N int32
	var bS, bT, bU, dn, ao, ap, do, bV, dp, dq, dr, ds, dt, du, dv, dw int32
	var bW, dx, dy, dz, bX, dA, dB, aq, O, i, P, A, u, dC, dD, ar int32
	var Q, bY, R, B, dE, S, dF, T, C, D, E, as, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, dG, U, dH, dI, b9, dJ, at, au, dK, av int32
	var ca, aw, cb, dL, dM, dN, dO, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, dP, dQ, dR, dS, dT, dU, e, dV, dW, dX int32
	_ = dM
	c = 0
	cc = m.G1
	if cc == 2 {
		goto f
	}
	f = l0
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	aN = c
	aO = c
	aP = c
	aQ = c
	aR = c
	aS = c
	aT = c
	aU = c
	aV = c
	aW = c
	aX = c
	aY = c
	aZ = c
	a0 = c
g:
	cB = m.G1
	if cB == 2 {
		goto h
	}
	F = c
i:
	cI = m.G1
	if cI == 0 {
		goto j
	}
	V = aI
	a5 = aL
	k = aO
	r = aW
k:
	cL = m.G1
	if cL == 0 {
		goto l
	}
	bh = V
	bi = aJ
	bj = a5
	g = aM
	l = aP
	n = aQ
	bk = aR
	bl = aS
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
m:
	bm = bh
	bn = bi
	af = aK
	bo = bj
	ag = aN
	o = bk
	p = bl
	bp = aT
	bq = aU
	br = aV
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto o
	}
	I = bm
	h = bn
	by = bo
	s = bp
	ai = bq
	aj = br
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	bz = I
	bA = by
	bB = ai
r:
	t = bz
	bC = af
	q = bA
	bD = ag
	v = bB
	x = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto t
	}
	J = bC
	j = bD
u:
	c0 = m.G1
	bE = 0
	if base.B2i32(c0 == bE)|base.B2i32(F == bE) != 0 {
		goto v
	}
	y = J
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
y:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(F == 1) != 0 {
		goto z
	}
A:
	dB = m.G1
	if dB == 0 {
		goto B
	}
	aq = t
	O = y
	i = q
	P = j
	A = v
	u = x
c:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	b4 = aq
	b5 = h
	b6 = O
	b7 = P
	b8 = s
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	av = f
	ca = b4
	aw = b5
	cb = l
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(F == 2) != 0 {
		goto G
	}
d:
	dO = m.G1
	if dO == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 80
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
	cz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ch
	aI = cA
	aJ = ci
	aK = cj
	aL = ck
	aM = cl
	aN = cm
	aO = cn
	aP = co
	aQ = cp
	aR = cq
	aS = cr
	aT = cs
	aU = ct
	aV = cu
	aW = cv
	aX = cw
	aY = cx
	aZ = cy
	a0 = cz
	goto g
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aH
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 80
	m.StepsLeft = b
	return
h:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	F = cH
	goto i
j:
	cJ = m.G0
	a1 = 16
	a2 = cJ - a1
	m.G0 = a2
	a3 = f + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	cK = *(*int32)(unsafe.Add(a, uint32(f+a1)))
	V = base.B2i32(cK <= a4)
	a5 = a3
	k = a2
	r = a4
	goto k
l:
	if V != 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = a6 & 2048
	if a7 != 0 {
		goto J
	}
	W = 0
	cN = m.G0
	X = cN - 16
	m.G0 = X
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a8 == W {
		goto K
	}
	G = a8
L:
	if G != 0 {
		goto M
	}
N:
	Z = G
e:
	m.StepsLeft = b - 1
	cQ = Fn2724(m, Z)
	a = m.M
	b = m.StepsLeft
	ba = cQ
O:
	m.StepsLeft = b - 1
	Fn2818(m, ba, w)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + 16
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	bb = cS
P:
	if bb&8192 != 0 {
		goto Q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bc = cT
R:
	bd = f + 28
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aa = cU & 2
	if aa != 0 {
		goto S
	}
	be = 4
T:
	bf = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bg = 1
	bh = bf
	bi = aa
	bj = a7
	g = be
	l = bc
	n = int32(uint32(aa) >> (uint(bg) % 32))
	bk = bf - bg
	bl = 0
	ab = cM
	ac = bd
	ad = f + 20
	ae = f + 24
	goto m
J:
	bb = a6
	goto P
U:
	cR = *(*int32)(unsafe.Add(a, uint32(G+328)))
	ba = cR
	goto O
K:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	if Y == 0 {
		Z = W
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	if a9 == 0 {
		Z = W
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	G = cO
	goto L
M:
	cP = *(*int32)(unsafe.Add(a, _consts[18]))
	if cP == 0 {
		goto U
	}
	goto N
Q:
	bc = w + 12
	goto R
S:
	be = 8
	goto T
o:
	bs = 2
	cW = base.I32_div_s(o-p, bs)
	bt = l + (p+cW)<<(uint(n)%32)<<(uint(bs)%32)
	bu = 0
	H = base.B2i32(g == bu)
	if H == bu {
		goto V
	}
W:
	bv = o << (uint(n) % 32) << 2
	ah = l + bv
	if H == 0 {
		goto X
	}
Y:
	if H == 0 {
		goto Z
	}
aa:
	bw = 1
	bx = o - bw
	I = base.B2i32(p <= bx)
	h = H
	by = bv
	s = ah
	ai = bw
	aj = bx
	goto p
V:
	base.MemoryCopy(m, k+8, bt, g)
	goto W
X:
	base.MemoryCopy(m, bt, ah, g)
	goto Y
Z:
	base.MemoryCopy(m, ah, k+8, g)
	goto aa
q:
	if I != 0 {
		bz = p
		bA = p
		bB = 1
		goto r
	}
	aq = I
	O = af
	i = p
	P = ag
	A = ai
	u = aj
	goto c
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = cZ
	j = l + t<<(uint(n)%32)<<2
	goto u
v:
	m.StepsLeft = b - 1
	c1 = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, j, s, f)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = f
		ay = t
		az = h
		aA = J
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = 0
		goto a
	}
	y = c1
	goto w
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ab != c4 {
		goto y
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c5&1 != 0 {
		goto ab
	}
	ak = y
ac:
	if ak == 0 {
		goto ad
	}
	if ak < 0 {
		goto ae
	}
	bL = q
	bM = j
af:
	z = t + 1
	al = bL
	am = bM
	K = v
ag:
	L = o - K
	bN = base.B2i32(L < z)
	if L < z {
		aq = z
		O = bN
		i = al
		P = am
		A = K
		u = L
		goto c
	}
	t = z
	bC = bN
	q = al
	bD = am
	v = K
	x = L
	goto s
ab:
	ak = 0 - y
	goto ac
ad:
	if h == 0 {
		goto ah
	}
ai:
	bF = l + x<<(uint(n)%32)<<2
	if h == 0 {
		goto aj
	}
ak:
	if h == 0 {
		goto al
	}
	bH = j
am:
	z = t
	al = q
	am = bH
	K = v + 1
	goto ag
ah:
	base.MemoryCopy(m, k+8, j, g)
	goto ai
aj:
	base.MemoryCopy(m, j, bF, g)
	goto ak
al:
	bG = k + 8
	base.MemoryCopy(m, bF, bG, g)
	bH = bG
	goto am
ae:
	if h == 0 {
		goto an
	}
ao:
	bI = l + q<<(uint(n)%32)<<2
	if h == 0 {
		goto ap
	}
aq:
	if h == 0 {
		goto ar
	}
	bK = j
as:
	bL = q + 1
	bM = bK
	goto af
an:
	base.MemoryCopy(m, k+8, j, g)
	goto ao
ap:
	base.MemoryCopy(m, j, bI, g)
	goto aq
ar:
	bJ = k + 8
	base.MemoryCopy(m, bI, bJ, g)
	bK = bJ
	goto as
z:
	bO = 0
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	an = f
	bQ = bO
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	bR = bO
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	ao = an
	ap = bQ
ay:
	do = m.G1
	bV = 0
	if base.B2i32(do == bV)|base.B2i32(bR == bV) != 0 {
		goto az
	}
aA:
	dq = m.G1
	if dq == 0 {
		goto aB
	}
aC:
	bX = 1
	dA = m.G1
	if dA == bX {
		ax = f
		ay = t
		az = h
		aA = y
		aB = q
		aC = j
		aD = l
		aE = s
		aF = v
		aG = x
		aH = bX
		goto a
	}
	goto A
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bP)))
	dd = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	an = dc
	bQ = dd
	goto au
aD:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = ap
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 8
	goto aC
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bR = dk
	goto aw
ax:
	dm = m.G0
	N = dm - 16
	m.G0 = N
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(an+28))))
	if bS&1 != 0 {
		goto aE
	}
	bT = 16830755
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bS&2 != 0 {
		goto aG
	}
	bU = 16974672
aH:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bU
	dn = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = dn
	ap = N
	goto ay
aE:
	bT = 16782313
	goto aF
aG:
	bU = 16780650
	goto aH
az:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16878432, ap)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if o <= u {
		T = O
		C = P
		D = s
		goto b
	}
	dD = base.B2i32(o <= i)
	if o <= i {
		T = i
		C = dD
		D = s
		goto b
	}
	ar = o
	Q = i
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = l + Q<<(uint(n)%32)<<2
	if h == 0 {
		goto aJ
	}
aK:
	R = ar<<(uint(n)%32)<<2 + l
	if h == 0 {
		goto aL
	}
aM:
	if h == 0 {
		goto aN
	}
aO:
	B = ar - 1
	dE = base.B2i32(B <= u)
	if B <= u {
		T = Q
		C = dE
		D = R
		goto b
	}
	S = Q + 1
	dF = base.B2i32(S < B)
	if S < B {
		ar = B
		Q = S
		goto aI
	}
	T = S
	C = dF
	D = R
b:
	E = i + A
	as = base.B2i32(r < i)
	if as == 0 {
		goto aP
	}
	b0 = T
aQ:
	b1 = i - 1
	if r < i {
		goto aR
	}
	b2 = o
aS:
	if r < i {
		goto aT
	}
	b3 = E
aU:
	bm = E
	bn = as
	af = b0
	bo = b1
	ag = C
	o = b2
	p = b3
	bp = D
	bq = A
	br = u
	goto n
aJ:
	base.MemoryCopy(m, k+8, bY, g)
	goto aK
aL:
	base.MemoryCopy(m, bY, R, g)
	goto aM
aN:
	base.MemoryCopy(m, R, k+8, g)
	goto aO
aV:
	b4 = E
	b5 = as
	b6 = bZ
	b7 = C
	b8 = D
	goto D
aP:
	bZ = base.B2i32(r <= E)
	if r <= E {
		goto aV
	}
	b0 = bZ
	goto aQ
aR:
	b2 = b1
	goto aS
aT:
	b3 = p
	goto aU
E:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if dH&32 != 0 {
		goto aW
	}
	dI = *(*int32)(unsafe.Add(a, uint32(U+20)))
	b9 = dI
aX:
	dJ = *(*int32)(unsafe.Add(a, uint32(b9+i<<(uint(n)%32)<<2)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = dJ
	at = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = at
	au = f + 20
	dK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = dK + 1
	av = at << (uint(n) % 32)
	ca = at
	aw = U
	cb = au
	goto F
aW:
	b9 = U + 12
	goto aX
G:
	m.StepsLeft = b - 1
	dM = Fn1373(m, aw, av)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ax = av
		ay = ca
		az = aw
		aA = b6
		aB = i
		aC = b7
		aD = cb
		aE = b8
		aF = A
		aG = u
		aH = 2
		goto a
	}
	goto d
H:
	m.G0 = k + 16
	goto I
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, bp, d, aS int32
	var aT, aL, J, ah, K, bq, br, bs, bt, bu, bv, bw, e, bx, by, aU int32
	var x, ai, c, bz, aV, aW, bA, aj, y, bB, bC, V, bD, aX, bE, bF int32
	var L, bG, bH, bI, ak, al, bJ, aY, bK, bL, W, o, z, p, bM, bN int32
	var am, bO, an, aZ, ao, aM, bP, bQ, aN, aO, bR, a0, A, ap, bS, a1 int32
	var a2, bT, aq, B, bU, bV, X, bW, bX, bY, N, bZ, b0, b1, ar, as int32
	var b2, b3, b4, at, q, O, r, b5, a3, C, au, b6, a4, a5, b7, av int32
	var D, b8, b9, Y, ca, cb, cc, P, cd, ce, cf, aw, ax, cg, ch, ci int32
	var ay, s, Q, t, cj, a6, E, az, ck, a7, a8, cl, aA, F, cm, cn int32
	var Z, co, cp, cq, R, cr, cs, ct, aB, aC, cu, cv, cw, aD, u, S int32
	var v, cx, a9, G, aE, cy, ba, bb, cz, aF, H, cA, cB, aa, cC, cD int32
	var cE, T, cF, cG, cH, aG, aH, cI, cJ, cK, aI, ab, ac, ad, cL, bc int32
	var U, aP, cM, bd, cN, aJ, ae, cO, cP, aK, cQ, cR, cS, af, cT, cU int32
	var cV, aQ, aR, cW, cX, cY, f, g, h, i, j, k, l, n, cZ, c0 int32
	var c1, c2, c3, c4, I, c5, c6, c7 int32
	ag = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	aS = l1
	aT = l2
	aL = l3
	J = ag
	ah = ag
	K = ag
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	e = ag
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	x = aS
	ai = aT
	c = aL
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	aj = ai
	y = ah
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	V = aj
r:
	bD = m.G1
	aX = 0
	if base.B2i32(bD == aX)|base.B2i32(e == aX) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		W = V
		o = J
		z = y
		p = K
		goto b
	}
	L = V
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	ak = J
	al = K
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
A:
	W = L
	o = ak
	z = y
	p = al
b:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	am = x
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	ao = am
	aM = W
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
G:
	aN = ao
	aO = aM
h:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	A = aN
	ap = aO
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	aq = ap
	B = z
K:
	bU = m.G1
	if bU == 0 {
		goto L
	}
	X = aq
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		at = X
		q = o
		O = B
		r = p
		goto c
	}
	N = X
P:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	ar = o
	as = p
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	b4 = m.G1
	if b4 == 0 {
		goto U
	}
V:
	at = N
	q = ar
	O = B
	r = as
c:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	C = A
	au = at
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	av = au
	D = O
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
	Y = av
ab:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	cc = m.G1
	if cc == 0 {
		ay = Y
		s = q
		Q = D
		t = r
		goto d
	}
	P = Y
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	aw = q
	ax = r
ag:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
ak:
	ay = P
	s = aw
	Q = D
	t = ax
d:
	cj = m.G1
	if cj == 0 {
		goto al
	}
	E = C
	az = ay
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	aA = az
	F = Q
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	Z = aA
aq:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 7) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		aD = Z
		u = s
		S = F
		v = t
		goto e
	}
	R = Z
at:
	cr = m.G1
	if cr == 0 {
		goto au
	}
	aB = s
	aC = t
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	aD = R
	u = aB
	S = F
	v = aC
e:
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	G = E
	aE = aD
aB:
	cy = m.G1
	if cy == 0 {
		goto aC
	}
	aF = aE
	H = S
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aa = aF
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 9) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		aI = aa
		ab = u
		ac = H
		ad = v
		goto f
	}
	T = aa
aI:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	aG = u
	aH = v
aK:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
aM:
	cK = m.G1
	if cK == 0 {
		goto aN
	}
aO:
	aI = T
	ab = aG
	ac = H
	ad = aH
f:
	cL = m.G1
	if cL == 0 {
		goto aP
	}
	U = d
	aP = G
aQ:
	cM = m.G1
	if cM == 0 {
		goto aR
	}
	aJ = aP
	ae = aI
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	aK = aJ
aU:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 11) != 0 {
		goto aV
	}
aW:
	cS = m.G1
	if cS == 0 {
		goto aX
	}
	af = aK
aY:
	cT = m.G1
	if cT == 0 {
		goto aZ
	}
	aQ = c
	aR = ac
a0:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 12) != 0 {
		goto a1
	}
a2:
	cY = m.G1
	if cY == 0 {
		goto a3
	}
g:
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+24))
	d = bj
	aS = bk
	aT = bl
	aL = bm
	J = bp
	ah = bn
	K = bo
	goto j
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = n
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = j
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 28
	m.StepsLeft = b
	return
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	e = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = aU
	ai = base.B2i32(aU == 0)
	c = by
	goto n
o:
	if ai != 0 {
		W = ai
		o = J
		z = ah
		p = K
		goto b
	}
	aV = x & 3
	if aV != 0 {
		W = aV
		o = J
		z = ah
		p = K
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aj = bA
	y = aW
	goto p
q:
	if aj != 0 {
		L = aj
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	V = bC
	goto r
s:
	m.StepsLeft = b - 1
	Fn2787(m, V, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = d
		g = x
		h = V
		i = c
		j = J
		k = y
		l = K
		n = 0
		goto a
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = bI
	al = bH
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, x, ak)
	a = m.M
	b = m.StepsLeft
	aY = 1
	bK = m.G1
	if bK == aY {
		f = d
		g = x
		h = L
		i = c
		j = ak
		k = y
		l = al
		n = aY
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	goto A
B:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+78))))
	am = base.B2i32(bN&12 != 4)
	goto C
D:
	if am != 0 {
		aN = am
		aO = W
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = base.B2i32(an == 0)
	if an == 0 {
		aN = an
		aO = aZ
		goto h
	}
	ao = an
	aM = aZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn6252(m, ao, 1813, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = d
		g = ao
		h = aM
		i = c
		j = o
		k = z
		l = p
		n = 2
		goto a
	}
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	A = a0
	ap = base.B2i32(a0 == 0)
	goto I
J:
	if ap != 0 {
		at = ap
		q = o
		O = z
		r = p
		goto c
	}
	a1 = A & 3
	if a1 != 0 {
		at = a1
		q = o
		O = z
		r = p
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(a2)))
	aq = bT
	B = a2
	goto K
L:
	if aq != 0 {
		N = aq
		goto P
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	X = bV
	goto M
N:
	m.StepsLeft = b - 1
	Fn2787(m, X, A)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = d
		g = A
		h = X
		i = c
		j = o
		k = B
		l = p
		n = 3
		goto a
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = b1
	as = b0
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32))(m, A, ar)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = d
		g = A
		h = N
		i = c
		j = ar
		k = B
		l = as
		n = 4
		goto a
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	goto V
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	C = a3
	au = base.B2i32(a3 == 0)
	goto X
Y:
	if au != 0 {
		ay = au
		s = q
		Q = O
		t = r
		goto d
	}
	a4 = C & 3
	if a4 != 0 {
		ay = a4
		s = q
		Q = O
		t = r
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	av = b7
	D = a5
	goto Z
aa:
	if av != 0 {
		P = av
		goto ae
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = b9
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2787(m, Y, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		f = d
		g = C
		h = Y
		i = c
		j = q
		k = D
		l = r
		n = 5
		goto a
	}
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(P+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = cf
	ax = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32, int32))(m, C, aw)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		f = d
		g = C
		h = P
		i = c
		j = aw
		k = D
		l = ax
		n = 6
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(D))) = P
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	E = a6
	az = base.B2i32(a6 == 0)
	goto am
an:
	if az != 0 {
		aD = az
		u = s
		S = Q
		v = t
		goto e
	}
	a7 = E & 3
	if a7 != 0 {
		aD = a7
		u = s
		S = Q
		v = t
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	aA = cl
	F = a8
	goto ao
ap:
	if aA != 0 {
		R = aA
		goto at
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = cn
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2787(m, Z, E)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = d
		g = E
		h = Z
		i = c
		j = s
		k = F
		l = t
		n = 7
		goto a
	}
	goto as
au:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ct
	aC = cs
	goto av
aw:
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32))(m, E, aB)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = d
		g = E
		h = R
		i = c
		j = aB
		k = F
		l = aC
		n = 8
		goto a
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	goto az
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	G = a9
	aE = base.B2i32(a9 == 0)
	goto aB
aC:
	if aE != 0 {
		aI = aE
		ab = u
		ac = S
		ad = v
		goto f
	}
	ba = G & 3
	if ba != 0 {
		aI = ba
		ab = u
		ac = S
		ad = v
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	aF = cz
	H = bb
	goto aD
aE:
	if aF != 0 {
		T = aF
		goto aI
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2787(m, aa, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		f = d
		g = G
		h = aa
		i = c
		j = u
		k = H
		l = v
		n = 9
		goto a
	}
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = cH
	aH = cG
	goto aK
aL:
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, G, aG)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		f = d
		g = G
		h = T
		i = c
		j = aG
		k = H
		l = aH
		n = 10
		goto a
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = T
	goto aO
aP:
	bc = *(*int32)(unsafe.Add(a, uint32(d+40)))
	U = bc
	aP = base.B2i32(bc == 0)
	goto aQ
aR:
	if aP != 0 {
		goto g
	}
	if U&3 != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	aJ = cN
	ae = bd
	goto aS
aT:
	if aJ != 0 {
		af = aJ
		goto aY
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2787(m, aK, U)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = U
		g = aK
		h = ae
		i = c
		j = ab
		k = ac
		l = ad
		n = 11
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b
	return
aZ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(af+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	aQ = cV
	aR = cU
	goto a0
a1:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, U, aQ)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		f = U
		g = af
		h = ae
		i = aQ
		j = ab
		k = aR
		l = ad
		n = 12
		goto a
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	goto g
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cL, cM, cN, cO, cP, f, cQ, cR, cS, cT, cU, cV, cW, c, h int32
	var aE, W, bm, aF, bn, cX, cY, cZ, c0, c1, c2, c3, q, c4, c5, bo int32
	var bp, c6, X, d, c7, bq, c8, aG, Y, c9, br, Z, bs, bt, bu, da int32
	var bv, bw, aH, aa, aI, u, r, i, bx, db, by, aJ, dc, aK, dd, bz int32
	var aL, bA, de, ab, df, aM, dg, dh, bB, di, ac, ad, aN, dj, bC, bD int32
	var dk, dl, dm, dn, do, ae, dp, dq, dr, ds, aO, af, ag, bE, dt, du int32
	var dv, dw, dx, dy, dz, ah, dA, dB, j, dC, v, ai, dD, bF, dE, bG int32
	var dF, dG, bH, dH, aP, dI, dJ, w, dK, aQ, dL, dM, bI, dN, dO, aR int32
	var dP, dQ, dR, dS, aS, aT, aU, dT, dU, dV, dW, dX, dY, aj, dZ, d0 int32
	var d1, d2, d3, x, ak, d4, al, k, y, bJ, bK, l, d5, bL, z, aV int32
	var d6, bM, d7, A, d8, bN, aW, d9, aX, ea, bO, aY, bP, eb, am, ec int32
	var aZ, ed, ee, bQ, ef, bR, an, ao, eg, bS, eh, ei, ej, ek, el, ap int32
	var em, en, eo, ep, a0, aq, ar, bT, eq, er, es, et, eu, ev, ew, as int32
	var ex, ey, n, ez, B, at, eA, bU, eB, bV, eC, eD, bW, eE, a1, eF int32
	var eG, C, eH, a2, eI, eJ, bX, eK, eL, a3, eM, eN, eO, eP, a4, a5 int32
	var a6, eQ, eR, eS, eT, eU, eV, au, eW, eX, eY, bY, eZ, e0, a7, bZ int32
	var e1, b0, b1, b2, b3, D, a8, a9, b4, av, e2, b5, ba, e3, b6, aw int32
	var b7, b8, ax, ay, E, az, aA, e4, s, bb, bc, bd, b9, e5, ca, t int32
	var be, bf, e6, aB, bg, bh, bi, e7, e8, e9, fa, cb, e, cc, cd, ce int32
	var cf, fb, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, fc, cs int32
	var fd, ct, cu, cv, fe, cw, ff, cx, cy, cz, F, G, H, I, J, fg int32
	var fh, fi, cA, cB, cC, cD, cE, fj, fk, fl, K, L, N, O, P, Q int32
	var fm, fn, fo, fp, fq, fr, g, fs, ft, fu int32
	var fv, R, cF, o, bj, cG, S, bk, aC, bl, fw, T, fx, aD, cH, cI int64
	var cJ, U, cK, V int64
	var fy, fz, fA float64
	_, _ = dQ, eN
	p = 0
	cL = m.G1
	if cL == 2 {
		goto i
	}
	c = l0
	h = l1
	aE = l2
	W = p
	bm = p
	aF = p
	bn = p
	R = 0
j:
	cX = m.G1
	if cX == 2 {
		goto k
	}
	q = p
l:
	c4 = m.G1
	if c4 == 0 {
		goto m
	}
	X = bm
	d = bn
n:
	c7 = m.G1
	if c7 == 0 {
		goto o
	}
	aG = X
	Y = aF
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	u = W
	r = aG
	i = Y
	bx = p
	o = R
r:
	db = m.G1
	if db == 0 {
		goto s
	}
	ad = c
	aN = h
t:
	dj = m.G1
	bC = 0
	if base.B2i32(dj == bC)|base.B2i32(q == bC) != 0 {
		goto u
	}
v:
	d3 = m.G1
	if d3 == 0 {
		goto w
	}
	x = ad
	ak = aN
x:
	d4 = m.G1
	if d4 == 0 {
		goto y
	}
	k = x
	y = ak
	bJ = u
	bK = r
	l = i
	bj = o
z:
	d5 = m.G1
	if d5 == 0 {
		goto A
	}
	z = bJ
	aV = bK
B:
	d6 = m.G1
	if d6 == 0 {
		goto C
	}
	A = aV
	S = bj
D:
	d8 = m.G1
	if d8 == 0 {
		goto E
	}
	an = k
	ao = y
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
H:
	e0 = m.G1
	if e0 == 0 {
		goto I
	}
	a7 = an
	bZ = ao
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
	b2 = z
	b3 = A
L:
	D = a7
	a8 = bZ
	a9 = b2
	b4 = b3
	av = l
	bk = S
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	b7 = b4
	b8 = av
O:
	ax = D
	ay = a8
	E = a9
	az = b7
	aA = b8
	aC = bk
f:
	e4 = m.G1
	if e4|E == 0 {
		cA = ax
		cB = ay
		cC = E
		cD = az
		cE = aA
		cK = aC
		goto P
	}
	s = ax
	bb = ay
	bc = E
	bd = az
	b9 = aA
	bl = aC
Q:
	e5 = m.G1
	if e5 == 0 {
		goto R
	}
	aB = bb
	bg = bc
	bh = bd
	bi = b9
S:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
	T = bl
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	cb = bh
	cI = T
W:
	e = s
	cc = aB
	cd = bg
	ce = cb
	cf = bi
	cJ = cI
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	F = e
	G = cc
	H = cd
	I = ce
	J = cf
	U = cJ
b:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	cA = F
	cB = G
	cC = H
	cD = I
	cE = J
	cK = U
P:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 4) != 0 {
		goto ac
	}
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
i:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 36
	cP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cQ
	h = cW
	aE = cR
	W = cS
	bm = cT
	aF = cU
	bn = cV
	R = fv
	goto j
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = Q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = V
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 36
	m.StepsLeft = b
	return
k:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto l
m:
	c5 = m.G0
	bo = c5 - 32
	m.G0 = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c+768))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+564))) = h
	c6 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	X = base.B2i32(c6 == bp)
	d = bo
	goto n
o:
	if X != 0 {
		e = c
		cc = h
		cd = W
		ce = X
		cf = aF
		cJ = R
		goto X
	}
	bq = c + 588
	c8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aG = bq
	Y = c8
	goto p
q:
	if Y != 0 {
		k = c
		y = h
		bJ = W
		bK = aG
		l = Y
		bj = R
		goto z
	}
	br = c + 584
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c+576))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = c + 568
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		goto af
	}
	bv = 100
	*(*int32)(unsafe.Add(a, uint32(c+580))) = bv
	m.StepsLeft = b - 1
	bw = Fn8127(m, 10400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	aH = bw
	aa = bv
ag:
	if uint32(Z) < uint32(aa) {
		ax = c
		ay = h
		E = aH
		az = Z
		aA = aa
		aC = R
		goto f
	}
	aI = aa + 1000
	*(*int32)(unsafe.Add(a, uint32(c+580))) = aI
	cF = base.I64_extend_i32_u(aI) * 104
	u = aH
	r = Z
	i = aI
	bx = base.B2i32(int64(uint64(cF)>>32) == 0)
	o = cF
	goto r
af:
	da = *(*int32)(unsafe.Add(a, uint32(c+580)))
	aH = bu
	aa = da
	goto ag
s:
	if bx != 0 {
		x = c
		ak = h
		goto x
	}
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = 0
	dc = m.G0
	aK = dc - 16
	m.G0 = aK
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	if dd != 0 {
		goto ah
	}
	ac = aJ
ai:
	m.G0 = aK + 16
	if ac != 0 {
		F = by
		G = ac
		H = u
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	ad = by
	aN = ac
	goto t
ah:
	bz = *(*int32)(unsafe.Add(a, _consts[17]))
	if bz == 0 {
		goto aj
	}
	ab = bz
ak:
	if ab != 0 {
		goto al
	}
am:
	aM = ab
g:
	m.StepsLeft = b - 1
	dg = Fn2724(m, aM)
	a = m.M
	b = m.StepsLeft
	bB = dg
an:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bB+16))))
	ac = int32(uint32(di)>>6) & 1
	goto ai
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	bB = dh
	goto an
aj:
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aL
	if aL == 0 {
		aM = aJ
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bA == 0 {
		aM = aJ
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ab = de
	goto ak
al:
	df = *(*int32)(unsafe.Add(a, _consts[18]))
	if df == 0 {
		goto ao
	}
	goto am
u:
	bD = 0
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	aO = ad
	af = 16783235
	ag = d
	bE = bD
aq:
	dt = m.G1
	if dt == 2 {
		goto ar
	}
	ah = bD
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	v = aO
	ai = bE
au:
	dD = m.G1
	if v != 0 {
		goto av
	}
	bF = 1
aw:
	if bF != 0 {
		goto ax
	}
	aP = v
ay:
	dI = m.G1
	if dI == 0 {
		goto az
	}
	w = ag
aA:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ah == 1) != 0 {
		goto aB
	}
	bI = aP
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
	aR = bI
aE:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ah == 2) != 0 {
		goto aF
	}
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
aI:
	d2 = m.G1
	if d2 == 1 {
		K = ad
		L = aN
		N = u
		O = r
		P = i
		V = o
		Q = 0
		goto a
	}
	goto v
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aO = dp
	af = ds
	ag = dq
	bE = dr
	goto aq
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aU
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	goto aI
ar:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ah = dz
	goto as
at:
	dB = m.G0
	j = dB - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.StepsLeft = b - 1
	dC = Fn6463(m)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(dC == 0)
	ai = j
	goto au
av:
	bF = dD
	goto aw
ax:
	dE = m.G1
	bG = 0
	if base.B2i32(dE == bG)|base.B2i32(ah == bG) != 0 {
		goto aJ
	}
	bH = v
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	aP = bH
	goto ay
aJ:
	m.StepsLeft = b - 1
	dF = Fn6378(m, 1773, ai)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aS = v
		aT = ag
		aU = 0
		goto c
	}
	bH = dF
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dJ = *(*int32)(unsafe.Add(a, _consts[27]))
	w = dJ
	goto aA
aB:
	aQ = 1
	m.StepsLeft = b - 1
	dL = Fn8092(m, 16949721, 8, aQ, w)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == aQ {
		aS = aP
		aT = w
		aU = aQ
		goto c
	}
	bI = dL
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aR = dO
	goto aE
aF:
	m.StepsLeft = b - 1
	dQ = Fn7947(m, w, af, aR)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aS = aR
		aT = w
		aU = 2
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	al = Fn8130(m, u, base.I32_wrap_i64(o))
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		F = x
		G = ak
		H = al
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x+568))) = al
	s = x
	bb = ak
	bc = al
	bd = r
	b9 = i
	bl = o
	goto Q
A:
	bL = *(*int32)(unsafe.Add(a, uint32(k+568)))
	z = bL
	aV = base.B2i32(bL == 0)
	goto B
C:
	if aV != 0 {
		*(*int32)(unsafe.Add(a, uint32(k+580))) = l
		cG = base.I64_extend_i32_u(l) * 104
		A = base.B2i32(int64(uint64(cG)>>32) == 0)
		S = cG
		goto D
	}
	bM = k + 580
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	D = k
	a8 = y
	a9 = z
	b4 = bM
	av = d7
	bk = bj
	goto M
E:
	if A != 0 {
		a7 = k
		bZ = y
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = 0
	d9 = m.G0
	aX = d9 - 16
	m.G0 = aX
	ea = *(*int32)(unsafe.Add(a, _consts[26]))
	if ea != 0 {
		goto aM
	}
	bR = aW
aN:
	m.G0 = aX + 16
	if bR != 0 {
		F = bN
		G = y
		H = z
		I = A
		J = l
		U = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 104
	an = bN
	ao = d + 16
	goto F
aM:
	bO = *(*int32)(unsafe.Add(a, _consts[17]))
	if bO == 0 {
		goto aO
	}
	am = bO
aP:
	if am != 0 {
		goto aQ
	}
aR:
	aZ = am
h:
	m.StepsLeft = b - 1
	ed = Fn2724(m, aZ)
	a = m.M
	b = m.StepsLeft
	bQ = ed
aS:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	bR = int32(uint32(ef)>>6) & 1
	goto aN
aT:
	ee = *(*int32)(unsafe.Add(a, uint32(am+328)))
	bQ = ee
	goto aS
aO:
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aY
	if aY == 0 {
		aZ = aW
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if bP == 0 {
		aZ = aW
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	am = eb
	goto aP
aQ:
	ec = *(*int32)(unsafe.Add(a, _consts[18]))
	if ec == 0 {
		goto aT
	}
	goto aR
G:
	bS = 0
	eh = m.G1
	if eh == 2 {
		goto aU
	}
	a0 = an
	aq = 16783235
	ar = ao
	bT = bS
aV:
	eq = m.G1
	if eq == 2 {
		goto aW
	}
	as = bS
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	B = a0
	at = bT
aZ:
	eA = m.G1
	if B != 0 {
		goto a0
	}
	bU = 1
a1:
	if bU != 0 {
		goto a2
	}
	a1 = B
a3:
	eF = m.G1
	if eF == 0 {
		goto a4
	}
	C = ar
a5:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(as == 1) != 0 {
		goto a6
	}
	bX = a1
a7:
	eK = m.G1
	if eK == 0 {
		goto a8
	}
	a3 = bX
a9:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(as == 2) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
bd:
	bY = 1
	eZ = m.G1
	if eZ == bY {
		K = an
		L = ao
		N = z
		O = A
		P = l
		V = S
		Q = bY
		goto a
	}
	goto H
aU:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	en = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = em
	aq = ep
	ar = en
	bT = eo
	goto aV
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a6
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	goto bd
aW:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	as = ew
	goto aX
aY:
	ey = m.G0
	n = ey - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.StepsLeft = b - 1
	ez = Fn6463(m)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(ez == 0)
	at = n
	goto aZ
a0:
	bU = eA
	goto a1
a2:
	eB = m.G1
	bV = 0
	if base.B2i32(eB == bV)|base.B2i32(as == bV) != 0 {
		goto be
	}
	bW = B
bf:
	eE = m.G1
	if eE == 0 {
		goto bg
	}
	a1 = bW
	goto a3
be:
	m.StepsLeft = b - 1
	eC = Fn6378(m, 1773, at)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = B
		a5 = ar
		a6 = 0
		goto d
	}
	bW = eC
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	eG = *(*int32)(unsafe.Add(a, _consts[27]))
	C = eG
	goto a5
a6:
	a2 = 1
	m.StepsLeft = b - 1
	eI = Fn8092(m, 16949721, 8, a2, C)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == a2 {
		a4 = a1
		a5 = C
		a6 = a2
		goto d
	}
	bX = eI
	goto a7
a8:
	eL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = eL
	goto a9
ba:
	m.StepsLeft = b - 1
	eN = Fn7947(m, C, aq, a3)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		a4 = a3
		a5 = C
		a6 = 2
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b0 = a7 + 568
	m.StepsLeft = b - 1
	b1 = Fn8127(m, base.I32_wrap_i64(S))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	b2 = b1
	b3 = b0
	goto L
N:
	b5 = D + 576
	ba = *(*int32)(unsafe.Add(a, uint32(b5)))
	e3 = base.I32_rem_u_s(ba+1, av)
	*(*int32)(unsafe.Add(a, uint32(b5))) = e3
	b6 = D + 584
	aw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(av) <= uint32(aw) {
		ax = D
		ay = a8
		E = a9
		az = ba
		aA = aw
		aC = bk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw + 1
	b7 = ba
	b8 = aw
	goto O
R:
	ca = 104
	t = bc + bd*ca
	*(*int32)(unsafe.Add(a, uint32(s+572))) = t
	base.MemoryFill(m, t, int32(0), ca)
	be = s + 592
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(t+4))) = bf
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t))) = e6<<12 | bb
	aB = t + 32
	bg = t
	bh = bf
	bi = be
	goto S
T:
	m.StepsLeft = b - 1
	fw = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		K = s
		L = aB
		N = bg
		O = bh
		P = bi
		V = bl
		Q = 2
		goto a
	}
	T = fw
	goto U
V:
	fx = *(*int64)(unsafe.Add(a, uint32(s+608)))
	aD = T - fx
	fa = base.B2i32(uint64(T) < uint64(aD))
	if uint64(T) < uint64(aD) {
		goto bh
	}
	cH = aD
bi:
	*(*int64)(unsafe.Add(a, uint32(aB))) = cH
	cb = fa
	cI = aD
	goto W
bh:
	cH = 0
	goto bi
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ch = e + 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(ci) < uint32(cg) {
		goto bj
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(ci), float64(0.98)))
	cn = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(cm) < uint32(cn) {
		goto bk
	}
	co = cm
bl:
	cp = co
bm:
	*(*int32)(unsafe.Add(a, uint32(ch))) = cp
	if aE == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e+564))))
	if fe&32 != 0 {
		goto e
	}
	cw = e + 812
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	fA = *(*float64)(unsafe.Add(a, _consts[24]))
	cx = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(ff), base.F64_add(base.F64_div(base.F64_add(fA, float64(-1)), float64(10)), float64(1))))
	cy = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(cx) < uint32(cy) {
		goto bo
	}
	cz = cx
bp:
	*(*int32)(unsafe.Add(a, uint32(cw))) = cz
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bj:
	cj = *(*int32)(unsafe.Add(a, _consts[20]))
	fy = *(*float64)(unsafe.Add(a, _consts[21]))
	ck = base.I32_trunc_sat_f64_u(base.F64_mul(fy, base.F64_convert_i32_u(cg)))
	if uint32(cj) < uint32(ck) {
		goto bq
	}
	cl = ck
br:
	cp = cl
	goto bm
bq:
	cl = cj
	goto br
bk:
	co = cn
	goto bl
bn:
	cq = e + 812
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	fc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(fc) <= uint32(cr) {
		goto e
	}
	cs = e + 784
	fd = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fd | 32
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	fz = *(*float64)(unsafe.Add(a, _consts[24]))
	cu = base.I32_trunc_sat_f64_u(base.F64_mul(fz, base.F64_convert_i32_u(cr)))
	if uint32(ct) < uint32(cu) {
		goto bs
	}
	cv = cu
bt:
	*(*int32)(unsafe.Add(a, uint32(cq))) = cv
	goto e
bs:
	cv = ct
	goto bt
bo:
	cz = cy
	goto bp
Z:
	m.StepsLeft = b - 1
	Fn2728(m)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		K = F
		L = G
		N = H
		O = I
		P = J
		V = U
		Q = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2289(m, 16798214, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		K = cA
		L = cB
		N = cC
		O = cD
		P = cE
		V = cK
		Q = 4
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3437(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, cC, cD, cE, cF, cG, D, cH, cI, cJ, cK, cL, cM, d, bB, z int32
	var ah, v, bC, cN, cO, cP, cQ, cR, cS, cT, e, cU, cV, bD, E, A int32
	var cW, ai, P, aT, cX, bE, aU, cY, bF, cZ, c0, aj, bG, ak, p, w int32
	var c1, bH, c2, aV, n, c3, c4, bI, c5, al, c6, c7, am, c8, bJ, an int32
	var aW, Q, B, c9, da, db, R, dc, ao, dd, de, bK, aX, bL, df, dg int32
	var S, ap, dh, T, di, dj, dk, dl, dm, F, dn, do, dp, dq, dr, ds int32
	var aq, ar, as, bM, aY, bN, dt, du, dv, dw, dx, dy, dz, aZ, dA, dB int32
	var bO, at, au, dC, bP, dD, dE, U, dF, dG, bQ, bR, dH, dI, bS, dJ int32
	var av, dK, bT, dL, bU, dM, bV, dN, bW, a0, dO, bX, bY, dP, dQ, dR int32
	var dS, dT, dU, G, dV, dW, dX, bZ, dY, a1, dZ, l, a2, c, d0, a3 int32
	var b0, aw, o, d1, a4, ax, V, a5, d2, b1, d3, d4, d5, a6, W, b2 int32
	var b3, d6, b4, d7, H, X, I, d8, b5, d9, ea, eb, ec, ed, a7, ee int32
	var ef, eg, ay, a8, az, eh, ei, ej, ek, el, em, en, a9, eo, b6, ep int32
	var eq, er, b7, es, et, b8, eu, ev, ew, ex, ey, ez, ba, eA, eB, eC int32
	var b9, eD, aA, eE, eF, eG, eH, J, bb, x, y, eI, ca, cb, Y, eJ int32
	var eK, eL, Z, eM, aB, eN, eO, cc, bc, cd, eP, eQ, aC, aD, eR, aa int32
	var eS, eT, eU, eV, eW, K, eX, eY, eZ, e0, e1, e2, aE, aF, aG, ce int32
	var bd, cf, e3, e4, e5, e6, e7, e8, e9, be, fa, fb, cg, ch, aH, fc int32
	var ci, fd, fe, ab, ff, fg, cj, ck, fh, fi, cl, fj, aI, fk, fl, fm int32
	var fn, cm, fo, fp, cn, co, fq, fr, fs, ft, fu, fv, L, fw, fx, fy int32
	var fz, fA, q, r, s, t, u, fB, N, ac, ad, ae, af, fC, fD, fE int32
	var cp, bf, bg, bh, bi, fF, fG, aJ, fH, fI, fJ, cq, bj, bk, bl, aK int32
	var fK, fL, aL, fM, fN, fO, fP, fQ, fR, bm, fS, fT, fU, aM, bn, bo int32
	var fV, fW, fX, fY, fZ, f0, f1, bp, f2, cr, f3, f4, bq, f5, cs, f6 int32
	var f7, ct, cu, f8, f9, ga, gb, gc, gd, br, ge, gf, gg, gh, gi, cv int32
	var bs, bt, bu, bv, gj, gk, aN, gl, gm, gn, aO, aP, ag, aQ, aR, gp int32
	var gq, gr, cw, bw, bx, by, bz, gs, gt, aS, gu, gv, gw, cx, cy, cz int32
	var cA, cB, gx, gy, bA, gz, gA, gB, f, g, h, i, j, k, gC, gD int32
	var gE, gF, gG, gH, O, gI, gJ, gK int32
	_ = er
	C = 0
	cC = m.G1
	if cC == 2 {
		goto o
	}
	d = l0
	bB = C
	z = C
	ah = C
	v = C
	bC = C
p:
	cN = m.G1
	if cN == 2 {
		goto q
	}
	e = C
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	E = bB
	A = bC
t:
	cW = m.G1
	if cW == 0 {
		goto u
	}
	P = E
	aT = ah
v:
	cX = m.G1
	if P != 0 {
		goto w
	}
	bE = 1
x:
	aU = 0
	cY = m.G1
	if base.B2i32(cY == aU)|base.B2i32(e == aU) != 0 {
		goto y
	}
	bF = aU
z:
	if bF != 0 {
		goto A
	}
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	ak = P
	p = z
	w = aT
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	aV = ak
	n = v
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	al = aV
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	am = al
J:
	c8 = m.G1
	if c8 == 0 {
		goto K
	}
	Q = am
	B = w
L:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 2) != 0 {
		goto M
	}
	R = d
N:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	S = R
	ap = Q
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	a1 = ap
R:
	dZ = m.G1
	if dZ == 0 {
		goto S
	}
	l = S
	a2 = a1
	c = B
T:
	d0 = m.G1
	if d0 == 0 {
		goto U
	}
	aw = a2
	o = p
V:
	d1 = m.G1
	if d1 == 0 {
		goto W
	}
	V = aw
	a5 = n
X:
	d2 = m.G1
	if V != 0 {
		goto Y
	}
	b1 = 1
Z:
	if b1 != 0 {
		goto aa
	}
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	H = V
	X = o
	I = a5
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	aA = l
af:
	eE = m.G1
	if eE == 0 {
		goto ag
	}
ah:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	eH = m.G1
	if eH == 0 {
		q = aA
		r = H
		s = X
		t = c
		u = I
		goto b
	}
	J = aA
	bb = H
	x = X
	y = I
e:
	eI = m.G1
	if eI == 0 {
		goto ak
	}
	Y = bb
al:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	Z = J
an:
	eM = m.G1
	if eM == 0 {
		goto ao
	}
	aC = Z
	aD = Y
ap:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	fA = m.G1
	if fA == 0 {
		goto as
	}
at:
	q = aC
	r = aD
	s = x
	t = c
	u = y
b:
	fB = m.G1
	if fB == 0 {
		goto au
	}
	N = q
	ac = r
	ad = s
	ae = t
	af = u
c:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 9) != 0 {
		goto av
	}
aw:
	fE = m.G1
	if fE == 0 {
		goto ax
	}
	cp = N
	bf = ac
	bg = ad
	bh = ae
	bi = af
ay:
	fF = m.G1
	if fF == 0 {
		goto az
	}
	aJ = cp
aA:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	fJ = m.G1
	if fJ == 0 {
		goto aD
	}
	cq = aJ
	bj = bf
	bk = bg
	bl = bh
	aK = bi
aE:
	fK = m.G1
	if fK == 0 {
		goto aF
	}
	aL = cq
aG:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
aI:
	gi = m.G1
	if gi == 0 {
		goto aJ
	}
	cv = aL
	bs = bj
	bt = bk
	bu = bl
	bv = aK
aK:
	gj = m.G1
	if gj == 0 {
		goto aL
	}
	aN = cv
aM:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
aO:
	gn = m.G1
	if gn == 0 {
		goto aP
	}
	aO = aN
	aP = bs
	ag = bt
	aQ = bu
	aR = bv
f:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gr = m.G1
	if gr == 0 {
		goto aS
	}
	cw = aO
	bw = aP
	bx = ag
	by = aQ
	bz = aR
aT:
	gs = m.G1
	if gs == 0 {
		goto aU
	}
	aS = cw
aV:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
aX:
	gw = m.G1
	if gw == 0 {
		goto aY
	}
	cx = aS
	cy = bw
	cz = bx
	cA = by
	cB = bz
aZ:
	gx = m.G1
	if gx == 0 {
		goto a0
	}
	bA = cx
a1:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 15) != 0 {
		goto a2
	}
a3:
	gB = m.G1
	if gB == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 24
	cG = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = cH
	bB = cM
	z = cI
	ah = cJ
	v = cK
	bC = cL
	goto p
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = k
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 24
	m.StepsLeft = b
	return 0
q:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	e = cT
	goto r
s:
	cV = m.G0
	bD = cV - 144
	m.G0 = bD
	E = base.B2i32(d == 0)
	A = bD
	goto t
u:
	if E != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	if d&3 != 0 {
		N = d
		ac = E
		ad = z
		ae = ah
		af = v
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&2048 != 0 {
		N = d
		ac = E
		ad = z
		ae = ai
		af = v
		goto c
	}
	P = base.B2i32(ai&16415 != 16389)
	aT = ai
	goto v
w:
	bE = cX
	goto x
y:
	bF = bE
	goto z
A:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = d
		g = P
		h = z
		i = aT
		j = v
		k = 0
		goto a
	}
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		cp = d
		bf = P
		bg = z
		bh = aj
		bi = v
		goto ay
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	ak = base.B2i32(bG < 0)
	p = bG
	w = aj
	goto D
E:
	if ak != 0 {
		q = d
		r = ak
		s = p
		t = w
		u = v
		goto b
	}
	bH = w + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	aV = bH
	n = c2
	goto F
G:
	m.StepsLeft = b - 1
	c4 = Fn7962(m, p, A)
	a = m.M
	b = m.StepsLeft
	bI = 1
	c5 = m.G1
	if c5 == bI {
		f = d
		g = aV
		h = p
		i = w
		j = n
		k = bI
		goto a
	}
	al = c4
	goto H
I:
	if al < 0 {
		cq = d
		bj = al
		bk = p
		bl = w
		aK = n
		goto aE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	am = base.B2i32(c7&61440 != 49152)
	goto J
K:
	if am != 0 {
		l = d
		a2 = am
		c = w
		goto T
	}
	bJ = w + 12
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an & -2
	aW = an & 2
	if aW != 0 {
		q = d
		r = aW
		s = p
		t = an
		u = n
		goto b
	}
	Q = aW
	B = an
	goto L
M:
	m.StepsLeft = b - 1
	da = Fn3331(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		f = d
		g = Q
		h = p
		i = B
		j = n
		k = 2
		goto a
	}
	R = da
	goto N
O:
	if R == 0 {
		q = R
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	ao = R + 16
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dd == 0 {
		q = ao
		r = Q
		s = p
		t = B
		u = n
		goto b
	}
	de = m.G0
	bK = 16
	aX = de - bK
	m.G0 = aX
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bL
	df = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	*(*int32)(unsafe.Add(a, uint32(df+144))) = 2
	m.G0 = aX + bK
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	S = ao
	ap = dg
	goto P
Q:
	T = 0
	di = m.G1
	if di == 2 {
		goto a5
	}
	aq = ap
	ar = A
	as = T
	bM = T
	aY = T
	bN = T
a6:
	dt = m.G1
	if dt == 2 {
		goto a7
	}
	aZ = T
a8:
	dA = m.G1
	if dA == 0 {
		goto a9
	}
	at = bM
	au = bN
ba:
	dC = m.G1
	bP = 0
	if base.B2i32(dC == bP)|base.B2i32(aZ == bP) != 0 {
		goto bb
	}
	U = as
bc:
	dF = m.G1
	dG = m.G1
	if dG != 0 {
		goto bd
	}
	bQ = base.B2i32(U == 2)
be:
	if bQ != 0 {
		goto bf
	}
	bR = 1
bg:
	if bR == 0 {
		a0 = at
		goto g
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aZ == 1) != 0 {
		goto bh
	}
	av = aY
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	bW = at
bk:
	a0 = bW
g:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dY = m.G1
	if dY == 1 {
		f = S
		g = ap
		h = p
		i = B
		j = n
		k = 3
		goto a
	}
	a1 = bZ
	goto R
a5:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 24
	dm = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	do = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = dn
	ar = ds
	as = do
	bM = dp
	aY = dr
	bN = dq
	goto a6
i:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bY
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aY
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	bZ = 0
	goto h
a7:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aZ = dz
	goto a8
a9:
	dB = m.G0
	bO = dB - 16
	m.G0 = bO
	at = 0
	au = bO
	goto ba
bb:
	m.StepsLeft = b - 1
	dD = Fn4808(m, aq, as)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bX = as
		bY = 0
		goto i
	}
	U = dD
	goto bc
bd:
	bQ = aq
	goto be
bf:
	bR = dF
	goto bg
bh:
	m.StepsLeft = b - 1
	dI = Fn2297(m, U, 17995564)
	a = m.M
	b = m.StepsLeft
	bS = 1
	dJ = m.G1
	if dJ == bS {
		bX = U
		bY = bS
		goto i
	}
	av = dI
	goto bi
bj:
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if ar != 0 {
		goto bm
	}
bn:
	bU = -1
	if bT == bU {
		goto bo
	}
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bV
	dN = *(*int32)(unsafe.Add(a, uint32(bV+28)))
	*(*int32)(unsafe.Add(a, uint32(dN+144))) = U
	bW = bT
	goto bk
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(av+4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL
	goto bn
bo:
	dM = *(*int32)(unsafe.Add(a, uint32(av+8)))
	*(*int32)(unsafe.Add(a, _consts[29])) = dM
	a0 = bU
	goto g
bl:
	m.G0 = au + 16
	bZ = a0
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	q = S
	r = a1
	s = p
	t = B
	u = n
	goto b
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a3 == 0 {
		cv = l
		bs = a2
		bt = a3
		bu = c
		bv = n
		goto aK
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a3 - -64)))
	aw = base.B2i32(b0 == 0)
	o = b0
	goto V
W:
	if aw != 0 {
		J = l
		bb = aw
		x = o
		y = n
		goto e
	}
	a4 = base.B2i32(l == o)
	if l == o {
		J = l
		bb = a4
		x = o
		y = n
		goto e
	}
	if o&3 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = n
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if ax&2048 != 0 {
		aO = l
		aP = a4
		ag = o
		aQ = c
		aR = ax
		goto f
	}
	V = base.B2i32(ax&16415 != 16389)
	a5 = ax
	goto X
Y:
	b1 = d2
	goto Z
aa:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 4) != 0 {
		goto bp
	}
bq:
	goto ab
bp:
	m.StepsLeft = b - 1
	Fn5838(m, o)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = l
		g = V
		h = o
		i = c
		j = a5
		k = 4
		goto a
	}
	goto bq
ac:
	a6 = o + 12
	W = *(*int32)(unsafe.Add(a, uint32(a6)))
	if W == 0 {
		cw = l
		bw = V
		bx = W
		by = c
		bz = a6
		goto aT
	}
	b2 = 16
	b3 = c + b2
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(W+b2))) = d6
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = b4
	*(*int32)(unsafe.Add(a, uint32(l+12))) = W
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	d7 = *(*int32)(unsafe.Add(a, _consts[30]))
	H = d7
	X = W
	I = a6
	goto ad
ae:
	b5 = 2
	d9 = m.G1
	if d9 == b5 {
		goto br
	}
	ay = l
	a8 = H
	az = b5
bs:
	eh = m.G1
	if eh == 2 {
		goto bt
	}
	a9 = 0
bu:
	eo = m.G1
	b6 = 0
	if base.B2i32(eo == b6)|base.B2i32(a9 == b6) != 0 {
		goto bv
	}
bw:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(a9 == 1) != 0 {
		goto bx
	}
by:
	et = m.G1
	if et == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eD = m.G1
	if eD == 1 {
		f = l
		g = H
		h = X
		i = c
		j = I
		k = 5
		goto a
	}
	aA = b9
	goto af
br:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 12
	ed = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(a7)))
	ef = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ay = ee
	a8 = ef
	az = eg
	goto bs
k:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b8
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = az
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	b9 = 0
	goto j
bt:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	a9 = en
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6772(m, ay)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		b8 = 0
		goto k
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	er = Fn6775(m, ay, a8, az)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	es = m.G1
	if es == b7 {
		b8 = b7
		goto k
	}
	goto by
bz:
	b9 = az
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3329(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = aA
		g = H
		h = X
		i = c
		j = I
		k = 6
		goto a
	}
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cb = base.B2i32(ca&34 == 2)
	if ca&34 == 2 {
		cx = J
		cy = cb
		cz = x
		cA = c
		cB = y
		goto aZ
	}
	Y = cb
	goto al
am:
	m.StepsLeft = b - 1
	eK = Fn3331(m, J)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = J
		g = Y
		h = x
		i = c
		j = y
		k = 7
		goto a
	}
	Z = eK
	goto an
ao:
	if Z == 0 {
		q = Z
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	aB = Z + 16
	eN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eN == 0 {
		q = aB
		r = Y
		s = x
		t = c
		u = y
		goto b
	}
	eO = m.G0
	cc = 16
	bc = eO - cc
	m.G0 = bc
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cd
	eP = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	*(*int32)(unsafe.Add(a, uint32(eP+144))) = 2
	m.G0 = bc + cc
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = aB
	aD = eQ
	goto ap
aq:
	aa = 0
	eS = m.G1
	if eS == 2 {
		goto bA
	}
	aE = aD
	aF = A
	aG = aa
	ce = aa
	bd = aa
	cf = aa
bB:
	e3 = m.G1
	if e3 == 2 {
		goto bC
	}
	be = aa
bD:
	fa = m.G1
	if fa == 0 {
		goto bE
	}
	ch = ce
	aH = cf
bF:
	fc = m.G1
	ci = 0
	if base.B2i32(fc == ci)|base.B2i32(be == ci) != 0 {
		goto bG
	}
	ab = aG
bH:
	ff = m.G1
	fg = m.G1
	if fg != 0 {
		goto bI
	}
	cj = base.B2i32(ab == 2)
bJ:
	if cj != 0 {
		goto bK
	}
	ck = 1
bL:
	if ck == 0 {
		goto d
	}
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(be == 1) != 0 {
		goto bM
	}
	aI = bd
bN:
	fk = m.G1
	if fk == 0 {
		goto bO
	}
d:
	fp = m.G1
	if fp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fz = m.G1
	if fz == 1 {
		f = aC
		g = aD
		h = x
		i = c
		j = y
		k = 8
		goto a
	}
	goto ar
bA:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aE = eX
	aF = e2
	aG = eY
	ce = eZ
	bd = e1
	cf = e0
	goto bB
m:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = co
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bd
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	goto l
bC:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	be = e9
	goto bD
bE:
	fb = m.G0
	cg = fb - 16
	m.G0 = cg
	ch = 0
	aH = cg
	goto bF
bG:
	m.StepsLeft = b - 1
	fd = Fn4808(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		cn = aG
		co = 0
		goto m
	}
	ab = fd
	goto bH
bI:
	cj = aE
	goto bJ
bK:
	ck = ff
	goto bL
bM:
	m.StepsLeft = b - 1
	fi = Fn2297(m, ab, 17995564)
	a = m.M
	b = m.StepsLeft
	cl = 1
	fj = m.G1
	if fj == cl {
		cn = ab
		co = cl
		goto m
	}
	aI = fi
	goto bN
bO:
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aF != 0 {
		goto bQ
	}
bR:
	if fl == -1 {
		goto bS
	}
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cm
	fo = *(*int32)(unsafe.Add(a, uint32(cm+28)))
	*(*int32)(unsafe.Add(a, uint32(fo+144))) = ab
	goto d
bQ:
	fm = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	goto bR
bS:
	fn = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	*(*int32)(unsafe.Add(a, _consts[29])) = fn
	goto d
bP:
	m.G0 = aH + 16
	goto l
as:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	goto at
au:
	m.G0 = A + 144
	m.StepsLeft = b
	return 2
av:
	m.StepsLeft = b - 1
	Fn2379(m, N)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		f = N
		g = ac
		h = ad
		i = ae
		j = af
		k = 9
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	fG = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = fG
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		f = aJ
		g = bf
		h = bg
		i = bh
		j = bi
		k = 10
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	fL = *(*int32)(unsafe.Add(a, _consts[29]))
	aL = fL
	goto aG
aH:
	fN = m.G1
	if fN == 2 {
		goto bT
	}
	aM = 16793426
	bn = aL
	bo = aK
bU:
	fV = m.G1
	if fV == 2 {
		goto bV
	}
	bp = 0
bW:
	f2 = m.G1
	cr = 0
	if base.B2i32(f2 == cr)|base.B2i32(bp == cr) != 0 {
		goto bX
	}
	bq = aM
bY:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bp == 1) != 0 {
		goto bZ
	}
b0:
	f7 = m.G1
	if f7 == 0 {
		goto b1
	}
b2:
	gh = m.G1
	if gh == 1 {
		f = aL
		g = bj
		h = bk
		i = bl
		j = aK
		k = 11
		goto a
	}
	goto aI
bT:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bm)))
	fT = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aM = fS
	bn = fT
	bo = fU
	goto bU
n:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cu
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ct
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	goto b2
bV:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	bp = f1
	goto bW
bX:
	m.StepsLeft = b - 1
	f3 = Fn2375(m, aM, bn, bo)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		ct = aM
		cu = 0
		goto n
	}
	bq = f3
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn2398(m, bq)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f6 = m.G1
	if f6 == cs {
		ct = bq
		cu = cs
		goto n
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gk = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = gk
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2269(m, aN, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		f = aN
		g = bs
		h = bt
		i = bu
		j = bv
		k = 12
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn2379(m, ag)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		f = aO
		g = aP
		h = ag
		i = aQ
		j = aR
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gt = *(*int32)(unsafe.Add(a, _consts[4]))
	aS = gt
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2269(m, aS, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = aS
		g = bw
		h = bx
		i = by
		j = bz
		k = 14
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	gy = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = gy
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2269(m, bA, 16846598, 0)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		f = bA
		g = cy
		h = cz
		i = cA
		j = cB
		k = 15
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dc, dd, de, df, dg, z, dh, di, dj, dk, dl, dm, dn, A, F int32
	var c, bT, bU, aR, bV, do, dp, dq, dr, ds, dt, du, f, dv, dw, bW int32
	var ag, ah, t, dx, dy, aS, L, bX, bY, N, ai, d, aT, O, dz, dA int32
	var bZ, dB, dC, b0, g, dD, aU, dE, aV, aj, b1, aW, P, aX, dF, b2 int32
	var dG, dH, dI, dJ, dK, dL, dM, w, dN, dO, dP, dQ, dR, dS, dT, b3 int32
	var dU, b4, dV, dW, dX, b5, dY, dZ, b6, b7, d0, d1, d2, d3, d4, d5 int32
	var b8, d6, d7, d8, d9, ea, b9, ca, eb, h, ec, ed, Q, cb, ee, ef int32
	var eg, aY, eh, cc, ei, ak, ej, ek, cd, x, aZ, a0, el, em, en, ce int32
	var y, a1, eo, R, ep, eq, er, es, cf, et, eu, cg, al, ch, ci, cj int32
	var am, an, S, ev, ao, ew, ex, ey, ez, eA, ap, eB, eC, eD, eE, B int32
	var ck, cl, cm, eF, eG, eH, eI, eJ, eK, eL, aq, eM, a2, ar, T, a3 int32
	var eN, cn, co, a4, as, eO, cp, a5, eP, cq, eQ, eR, a6, eS, eT, cr int32
	var eU, cs, ct, cu, at, eV, eW, U, eX, eY, cv, eZ, a7, e0, a8, e1 int32
	var e2, a9, ba, bb, bc, e3, e4, e5, e6, e7, e8, au, e9, fa, fb, fc int32
	var fd, cw, fe, ff, bd, cx, fg, cy, cz, e, C, i, s, fh, be, V int32
	var fi, cA, fj, fk, fl, G, av, bf, D, aw, fm, cB, fn, W, fo, fp int32
	var fq, bg, fr, cC, bh, fs, ax, ft, bi, fu, fv, fw, fx, fy, ay, fz int32
	var fA, fB, fC, j, bj, bk, cD, fD, fE, fF, fG, fH, fI, fJ, X, fK int32
	var Y, fL, fM, az, aA, cE, cF, fN, cG, fO, fP, fQ, cH, H, fR, fS int32
	var fT, cI, fU, bl, fV, I, Z, fW, fX, fY, cJ, cK, fZ, f0, bm, f1 int32
	var f2, f3, aB, aC, aD, f4, f5, f6, f7, f8, f9, aE, ga, gb, gc, cL int32
	var gd, cM, bn, aF, ge, gf, gg, gh, gi, gj, bo, gk, gl, gm, u, v int32
	var bp, gn, gp, gq, gr, gs, gt, gu, aG, cN, gv, cO, gw, gx, cP, bq int32
	var cQ, gy, cR, gz, br, cS, cT, gA, aH, cU, cV, bs, bt, gB, cW, gC int32
	var gD, bu, gE, cX, cY, aI, gF, gG, gH, aJ, aK, gI, cZ, gJ, gK, c0 int32
	var c1, c2, gL, gM, bv, gN, gO, gP, bw, bx, by, bz, gQ, gR, gS, gT int32
	var gU, gV, bA, gW, gX, gY, bB, gZ, bC, g0, aa, aL, aM, aN, aO, aP int32
	var g1, c3, g2, g3, ab, ac, J, ad, ae, af, g4, g5, g6, c4, bD, bE int32
	var bF, bG, bH, g7, g8, aQ, g9, ha, hb, bI, bJ, bK, bL, bM, bN, hc int32
	var bO, hd, he, hf, hg, hh, c5, hi, hj, c6, c7, hk, hl, hm, hn, ho int32
	var hp, hq, c8, hr, hs, bP, c9, bQ, bR, ht, da, hu, hv, hw, hx, hy int32
	var hz, hA, hB, db, hC, hD, hE, hF, hG, hH, bS, hI, hJ, hK, k, l int32
	var n, o, p, q, r, hL, hM, hN, hO, hP, hQ, E, hR, hS, hT int32
	_ = eq
	K = 0
	dc = m.G1
	if dc == 2 {
		goto r
	}
	A = l0
	F = l1
	c = l2
	bT = K
	bU = K
	aR = K
	bV = K
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	f = K
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	ag = bT
	ah = bU
	t = bV
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	N = A
	ai = F
	d = ag
	aT = ah
	O = aR
y:
	dz = m.G1
	if dz|ai == 0 {
		g = N >> 1
		goto z
	}
	dA = m.G1
	bZ = 0
	if base.B2i32(dA == bZ)|base.B2i32(f == bZ) != 0 {
		goto A
	}
	b0 = ai
B:
	g = b0
z:
	dD = m.G1
	if dD != 0 {
		goto C
	}
	aU = d & -3
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	aW = aU
	P = aT
	aX = O
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	h = aW
H:
	ec = m.G1
	ed = m.G1
	if ed != 0 {
		goto I
	}
	Q = base.B2i32(h != 2)
J:
	if Q != 0 {
		goto K
	}
	cb = 1
L:
	if cb != 0 {
		goto M
	}
	cc = P
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	x = d
	aZ = cc
	a0 = Q
P:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	y = aZ
	a1 = a0
T:
	eo = m.G1
	if eo == 0 {
		goto U
	}
	R = a1
V:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
X:
	es = m.G1
	if es == 0 {
		goto Y
	}
	ci = x
	cj = y
Z:
	am = ci
	an = cj
	S = R
k:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 5) != 0 {
		goto aa
	}
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	cy = am
	cz = an
ad:
	e = h
	C = cy
	i = cz
	s = S
b:
	fh = m.G1
	if fh == 0 {
		goto ae
	}
	V = C
af:
	fi = m.G1
	if V != 0 {
		goto ag
	}
	cA = 1
ah:
	if cA != 0 {
		goto ai
	}
aj:
	fl = m.G1
	if fl == 0 {
		goto ak
	}
	bf = g
	D = c
	aw = V
al:
	fm = m.G1
	if fm == 0 {
		goto am
	}
	W = bf
an:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	bg = aw
ap:
	fr = m.G1
	if fr == 0 {
		bn = W
		aF = bg
		goto aq
	}
	cC = W
	bh = bg
ar:
	fs = m.G1
	if fs != 0 {
		goto as
	}
	ax = t + 20
at:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 8) != 0 {
		goto au
	}
	cM = bh
av:
	bn = ax
	aF = cM
aq:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
	bC = e
ax:
	g0 = m.G1
	if g0 == 0 {
		goto ay
	}
	aa = bC
	aL = bn
	aM = D
	aN = aF
	aO = i
	aP = s
l:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto az
	}
aA:
	g3 = m.G1
	if g3 == 0 {
		goto aB
	}
	ab = aa
	ac = aL
	J = aM
	ad = aN
	ae = aO
	af = aP
d:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	g6 = m.G1
	if g6 == 0 {
		goto aE
	}
	c4 = ab
	bD = ac
	bE = J
	bF = ad
	bG = ae
	bH = af
aF:
	g7 = m.G1
	if g7 == 0 {
		goto aG
	}
	aQ = c4
aH:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	hb = m.G1
	if hb == 0 {
		goto aK
	}
	bI = aQ
	bJ = bD
	bK = bE
	bL = bF
	bM = bG
	bN = bH
aL:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
aN:
	hG = m.G1
	if hG == 0 {
		goto aO
	}
	bS = bI
aP:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(f == 14) != 0 {
		goto aQ
	}
aR:
	hK = m.G1
	if hK == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 28
	dg = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	di = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = dh
	F = dn
	c = di
	bT = dj
	bU = dk
	aR = dl
	bV = dm
	goto s
a:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = r
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = t
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 28
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	f = du
	goto u
v:
	dw = m.G0
	bW = dw - 32
	m.G0 = bW
	ag = base.B2i32(A <= 0)
	ah = 1
	t = bW
	goto w
x:
	if ag != 0 {
		aa = A
		aL = F
		aM = c
		aN = ag
		aO = ah
		aP = aR
		goto l
	}
	if A != 1 {
		goto aT
	}
	aS = 2
	L = ah
aU:
	bX = base.B2i32(L == 0)
	if L == 0 {
		aa = A
		aL = F
		aM = c
		aN = aS
		aO = L
		aP = bX
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	N = bY
	ai = base.B2i32(bY&1 == 0)
	d = aS
	aT = L
	O = bX
	goto y
aT:
	dy = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aS = dy
	L = base.B2i32(A == 2)
	goto aU
A:
	m.StepsLeft = b - 1
	dB = Fn4175(m, N)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		k = N
		l = ai
		n = c
		o = d
		p = aT
		q = O
		r = 0
		goto a
	}
	b0 = dB
	goto B
C:
	aU = N
	goto D
E:
	if aU == 0 {
		goto aV
	}
	aV = 1
	if d&aV != 0 {
		goto aW
	}
	aj = 6
	b1 = base.B2i32(d == aj)
	if d == aj {
		e = aj
		C = d
		i = aV
		s = b1
		goto b
	}
	aW = aj
	P = aV
	aX = b1
	goto F
aV:
	e = d
	C = d
	i = 0
	s = O
	goto b
aW:
	e = d
	C = d
	i = d >> 1
	s = O
	goto b
G:
	b2 = 0
	dG = m.G1
	if dG == 2 {
		goto aX
	}
	w = d
aY:
	dN = m.G1
	if dN == 2 {
		goto aZ
	}
	b3 = b2
a0:
	dU = m.G1
	if dU != 0 {
		goto a1
	}
	b4 = base.B2i32(w == 0)
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
a4:
	dX = m.G1
	b5 = 0
	if base.B2i32(dX == b5)|base.B2i32(b3 == b5) != 0 {
		goto a5
	}
	b6 = w
a6:
	b7 = b6
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ca = 1
	eb = m.G1
	if eb == ca {
		k = aW
		l = g
		n = c
		o = d
		p = P
		q = aX
		r = ca
		goto a
	}
	h = b9
	goto H
aX:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	w = dM
	goto aY
a9:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + b8
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = w
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + b8
	b9 = 0
	goto m
aZ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	b3 = dT
	goto a0
a1:
	b4 = b2
	goto a2
a3:
	if b4 != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if dW&31 == 5 {
		b7 = w
		goto a7
	}
n:
	goto a4
a5:
	m.StepsLeft = b - 1
	dY = Fn4370(m, w, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a9
	}
	b6 = dY
	goto a6
a8:
	b9 = b7
	goto m
I:
	Q = aX
	goto J
K:
	cb = ec
	goto L
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 2) != 0 {
		goto ba
	}
	aY = P
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
	cc = aY
	goto N
ba:
	m.StepsLeft = b - 1
	ef = Fn4175(m, d)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = h
		l = g
		n = c
		o = d
		p = P
		q = Q
		r = 2
		goto a
	}
	aY = ef
	goto bb
bc:
	e = d
	C = d
	i = aY
	s = Q
	goto b
O:
	ak = g - 1
	ej = base.B2i32(3 < uint32(ak))
	if 3 < uint32(ak) {
		goto bd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[31])))
	cd = ek
be:
	x = cd
	aZ = ak
	a0 = ej
	goto P
bd:
	cd = 256
	goto be
Q:
	m.StepsLeft = b - 1
	Fn5838(m, h)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		k = h
		l = g
		n = c
		o = x
		p = aZ
		q = a0
		r = 3
		goto a
	}
	goto R
S:
	ce = *(*int32)(unsafe.Add(a, uint32(h+12)))
	y = ce
	a1 = base.B2i32(ce <= x)
	goto T
U:
	if a1 != 0 {
		R = x + 1
		goto V
	}
	am = x
	an = y
	S = y
	goto k
W:
	m.StepsLeft = b - 1
	eq = Fn5802(m, h, R)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		k = h
		l = g
		n = c
		o = x
		p = y
		q = R
		r = 4
		goto a
	}
	goto X
Y:
	cf = h + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if et&32 != 0 {
		goto bf
	}
	cg = cf
bg:
	al = x - y
	if al == 0 {
		am = al
		an = y
		S = R
		goto k
	}
	ch = cg + y
	base.MemoryFill(m, ch, int32(0), al)
	ci = al
	cj = ch
	goto Z
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eu
	goto bg
aa:
	ao = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	B = h
	ck = ao
	cl = ao
	cm = ao
bi:
	eF = m.G1
	if eF == 2 {
		goto bj
	}
	aq = ao
bk:
	eM = m.G1
	if eM == 0 {
		goto bl
	}
	ar = ck
	T = cl
	a3 = cm
bm:
	eN = m.G1
	if eN == 0 {
		goto bn
	}
	a4 = ar
	as = a3
bo:
	eO = m.G1
	if as != 0 {
		goto bp
	}
	cp = 1
bq:
	a5 = 0
	eP = m.G1
	if base.B2i32(eP == a5)|base.B2i32(aq == a5) != 0 {
		goto br
	}
	cq = a5
bs:
	if cq != 0 {
		goto bt
	}
	a6 = a4
bu:
	eS = m.G1
	if eS == 0 {
		goto bv
	}
	cs = a6
	ct = as
bw:
	cu = cs
	at = ct
bx:
	eV = m.G1
	if eV == 0 {
		goto by
	}
	U = cu
bz:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aq == 1) != 0 {
		goto bA
	}
	a7 = T
bB:
	e0 = m.G1
	if e0 != 0 {
		goto bC
	}
	a8 = a7 - U
bD:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aq == 2) != 0 {
		goto bE
	}
e:
	fc = m.G1
	if fc == 1 {
		k = h
		l = g
		n = c
		o = am
		p = an
		q = S
		r = 5
		goto a
	}
	goto ab
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	B = eB
	ck = eE
	cl = eC
	cm = eD
	goto bi
f:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bc
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bb
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	goto e
bj:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aq = eL
	goto bk
bl:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2&8192 != 0 {
		goto e
	}
	ar = a2
	T = base.B2i32(uint32(a2&532676608) < 12582912)
	a3 = 1
	goto bm
bn:
	if T != 0 {
		cu = ar
		at = a3
		goto bx
	}
	cn = 127
	co = int32(uint32(ar)>>22) & cn
	a4 = co
	as = base.B2i32(co != cn)
	goto bo
bp:
	cp = eO
	goto bq
br:
	cq = cp
	goto bs
bt:
	m.StepsLeft = b - 1
	eQ = Fn1843(m, B)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		a9 = a4
		ba = T
		bb = as
		bc = 0
		goto f
	}
	a6 = eQ
	goto bu
bv:
	m.StepsLeft = b - 1
	eT = Fn1850(m, a6)
	a = m.M
	b = m.StepsLeft
	cr = eT + 12
	eU = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = cr
	ct = eU
	goto bw
by:
	eW = *(*int32)(unsafe.Add(a, uint32(B+12)))
	U = eW
	goto bz
bA:
	m.StepsLeft = b - 1
	eY = Fn5797(m, B)
	a = m.M
	b = m.StepsLeft
	cv = 1
	eZ = m.G1
	if eZ == cv {
		a9 = U
		ba = T
		bb = at
		bc = cv
		goto f
	}
	a7 = eY
	goto bB
bC:
	a8 = a7
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5795(m, B, U, a8, at)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		a9 = U
		ba = a8
		bb = at
		bc = 2
		goto f
	}
	goto e
ac:
	cw = h + 16
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fe&32 != 0 {
		goto bF
	}
	bd = cw
bG:
	cx = bd + S - 1
	fg = 17
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(fg)
	cy = cx
	cz = bd
	goto ad
bF:
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	bd = ff
	goto bG
ae:
	if c == 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	if c&3 != 0 {
		ab = e
		ac = g
		J = c
		ad = C
		ae = i
		af = s
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&2048 != 0 {
		ab = e
		ac = g
		J = c
		ad = be
		ae = i
		af = s
		goto d
	}
	V = base.B2i32(be&16415 != 16389)
	goto af
ag:
	cA = fi
	goto ah
ai:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto bH
	}
bI:
	goto aj
bH:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = e
		l = g
		n = c
		o = V
		p = i
		q = s
		r = 6
		goto a
	}
	goto bI
ak:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G == 0 {
		c4 = e
		bD = g
		bE = G
		bF = V
		bG = i
		bH = s
		goto aF
	}
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 0 {
		bI = e
		bJ = g
		bK = G
		bL = av
		bM = i
		bN = s
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 2262
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = t + 8
	bf = base.B2i32(e == 0)
	D = G
	aw = av
	goto al
am:
	if bf != 0 {
		goto o
	}
	if e&3 != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	fn = base.B2i32(cB&31 == 5)
	if cB&31 == 5 {
		cC = fn
		bh = aw
		goto ar
	}
o:
	W = t + 8
	goto an
ao:
	m.StepsLeft = b - 1
	fp = Fn6375(m, D, 2262, W, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		k = e
		l = W
		n = D
		o = aw
		p = i
		q = s
		r = 7
		goto a
	}
	bg = fp
	goto ap
as:
	ax = cC
	goto at
au:
	bi = 0
	fu = m.G1
	if fu == 2 {
		goto bJ
	}
	j = e
	bj = 2261
	bk = ax
	cD = bi
bK:
	fD = m.G1
	if fD == 2 {
		goto bL
	}
	X = bi
bM:
	fK = m.G1
	if fK != 0 {
		goto bN
	}
	Y = base.B2i32(j == 0)
bO:
	fL = m.G1
	fM = m.G1
	if fM != 0 {
		goto bP
	}
	if Y != 0 {
		I = j
		Z = Y
		goto g
	}
	if j&3 != 0 {
		I = j
		Z = Y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if az&2048 != 0 {
		I = j
		Z = az
		goto g
	}
	aA = az
	cE = base.B2i32(az&16415 != 16389)
bQ:
	if cE != 0 {
		goto bR
	}
	cF = 1
bS:
	if cF != 0 {
		goto bT
	}
	H = aA
bU:
	fR = m.G1
	if fR == 0 {
		goto bV
	}
bW:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(X == 1) != 0 {
		goto bX
	}
	bl = j
bY:
	fV = m.G1
	if fV == 0 {
		goto bZ
	}
	I = bl
	Z = H
g:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(X == 2) != 0 {
		goto b0
	}
b1:
	fY = m.G1
	if fY == 0 {
		goto b2
	}
	cJ = I
	cK = Z
b3:
	fZ = m.G1
	if fZ == 0 {
		goto b4
	}
	bm = cJ
b5:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(X == 3) != 0 {
		goto b6
	}
b7:
	f3 = m.G1
	if f3 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gd = m.G1
	if gd == 1 {
		k = e
		l = ax
		n = D
		o = bh
		p = i
		q = s
		r = 8
		goto a
	}
	cM = cL
	goto av
bJ:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 16
	fy = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(ay)))
	fA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	j = fz
	bj = fA
	bk = fB
	cD = fC
	goto bK
c:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = aD
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aC
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cL = 0
	goto p
bL:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	X = fJ
	goto bM
bN:
	Y = cD
	goto bO
bP:
	aA = Y
	cE = bi
	goto bQ
bR:
	cF = fL
	goto bS
bT:
	fN = m.G1
	cG = 0
	if base.B2i32(fN == cG)|base.B2i32(X == cG) != 0 {
		goto b9
	}
ca:
	fP = m.G1
	if fP != 0 {
		goto cb
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = fQ
cc:
	H = cH
	goto bU
b9:
	m.StepsLeft = b - 1
	Fn5838(m, j)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		aB = j
		aC = aA
		aD = 0
		goto c
	}
	goto ca
cb:
	cH = aA
	goto cc
bV:
	if H&524288 != 0 {
		cJ = j
		cK = H
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H | 524288
	goto bW
bX:
	m.StepsLeft = b - 1
	fT = Fn2426(m, bj, bk, 2255, j)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fU = m.G1
	if fU == cI {
		aB = j
		aC = H
		aD = cI
		goto c
	}
	bl = fT
	goto bY
bZ:
	cL = bl
	goto p
b0:
	m.StepsLeft = b - 1
	Fn2379(m, I)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aB = I
		aC = Z
		aD = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	f0 = *(*int32)(unsafe.Add(a, _consts[19]))
	bm = f0
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2269(m, bm, 16845132, 0)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		aB = bm
		aC = cK
		aD = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gf = m.G1
	if gf == 2 {
		goto cd
	}
	u = aF
	v = e
	bp = D
ce:
	gn = m.G1
	if gn == 2 {
		goto cf
	}
	aG = 0
cg:
	cN = 0
	gv = m.G1
	if gv != 0 {
		goto ch
	}
	cO = base.B2i32(u < cN)
ci:
	gw = m.G1
	if gw == 0 {
		goto cj
	}
	bs = v
	bt = bp
ck:
	gB = m.G1
	cW = 0
	if base.B2i32(gB == cW)|base.B2i32(aG == cW) != 0 {
		goto cl
	}
	bu = u
cm:
	gE = m.G1
	if gE == 0 {
		goto cn
	}
	cX = bu
	cY = bs
	aI = bt
co:
	gF = m.G1
	if gF == 0 {
		goto cp
	}
	aJ = cX
	aK = cY
cq:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aG == 1) != 0 {
		goto cr
	}
cs:
	gK = m.G1
	if gK == 0 {
		goto ct
	}
	c0 = aJ
	c1 = aK
	c2 = aI
cu:
	gL = m.G1
	if gL == 0 {
		goto cv
	}
	bv = c0
cw:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(aG == 2) != 0 {
		goto cx
	}
cy:
	gP = m.G1
	if gP == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gZ = m.G1
	if gZ == 1 {
		k = e
		l = bn
		n = D
		o = aF
		p = i
		q = s
		r = 9
		goto a
	}
	bC = bB
	goto ax
cd:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 12
	gj = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)))
	gl = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	u = gk
	v = gl
	bp = gm
	goto ce
i:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = bz
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bw
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = by
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 12
	bB = 0
	goto h
cf:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	aG = gu
	goto cg
ch:
	cO = cN
	goto ci
cj:
	if cO != 0 {
		cX = u
		cY = v
		aI = bp
		goto co
	}
	gx = base.B2i32(v == 0)
	if v == 0 {
		aH = gx
		goto j
	}
	cP = v & 3
	if cP != 0 {
		aH = cP
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq&31 != 5 {
		aH = bq
		goto j
	}
	cQ = v + 16
	if bq&8192 != 0 {
		goto cA
	}
	cR = cQ
cB:
	gz = *(*int32)(unsafe.Add(a, uint32(v+12)))
	br = cR + gz - 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	cT = base.B2i32(cS != 17)
	if cS != 17 {
		c0 = u
		c1 = br
		c2 = cT
		goto cu
	}
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(gA)
	aH = cT
j:
	cU = base.B2i32(1073741823 < uint32(u))
	if cU == 0 {
		goto cC
	}
	bs = cU
	bt = aH
	goto ck
cA:
	gy = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = gy
	goto cB
cC:
	cV = 1
	bB = u<<(uint(cV)%32) | cV
	goto h
cl:
	m.StepsLeft = b - 1
	gC = Fn1546(m, u)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		bw = u
		bx = bs
		by = bt
		bz = 0
		goto i
	}
	bu = gC
	goto cm
cn:
	bB = bu
	goto h
cp:
	gG = *(*int32)(unsafe.Add(a, uint32(aI+24)))
	gH = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = gH
	aK = gG
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn2374(m, 16843019, aJ, aK)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gJ = m.G1
	if gJ == cZ {
		bw = aJ
		bx = aK
		by = aI
		bz = cZ
		goto i
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	gM = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = gM
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn2269(m, bv, 16844864, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bw = bv
		bx = c1
		by = c2
		bz = 2
		goto i
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.G0 = t + 32
	m.StepsLeft = b
	return bC
az:
	c3 = 1
	m.StepsLeft = b - 1
	Fn6875(m, aa, c3, 2)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == c3 {
		k = aa
		l = aL
		n = aM
		o = aN
		p = aO
		q = aP
		r = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn2379(m, J)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		k = ab
		l = ac
		n = J
		o = ad
		p = ae
		q = af
		r = 11
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	g8 = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = g8
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2269(m, aQ, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		k = aQ
		l = bD
		n = bE
		o = bF
		p = bG
		q = bH
		r = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bO = 0
	hd = m.G1
	if hd == 2 {
		goto cD
	}
	c6 = bO
	c7 = bO
cE:
	hk = m.G1
	if hk == 2 {
		goto cF
	}
	c8 = bO
cG:
	hr = m.G1
	if hr == 0 {
		goto cH
	}
	bQ = c6
	bR = c7
cI:
	ht = m.G1
	da = 0
	if base.B2i32(ht == da)|base.B2i32(c8 == da) != 0 {
		goto cJ
	}
cK:
	hv = m.G1
	if hv == 0 {
		goto cL
	}
q:
	hF = m.G1
	if hF == 1 {
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 13
		goto a
	}
	goto aN
cD:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 8
	hh = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(c5)))
	hj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = hj
	c7 = hi
	goto cE
cM:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bR
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = bQ
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	goto q
cF:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	c8 = hq
	goto cG
cH:
	hs = m.G0
	bP = hs - 16
	m.G0 = bP
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = c9
	bQ = c9
	bR = bP
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn6360(m, bQ)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		goto cM
	}
	goto cK
cL:
	m.G0 = bR + 16
	goto q
aO:
	hH = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = hH
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2269(m, bS, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		k = bS
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 14
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 17890288)
	if R == 17890288 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, F, 17890288)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 17890288)
	if W == 17890288 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, am, 17890288)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn3598(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn3598(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn3593(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17890288 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2295(m, as, 17890288)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR & cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK & cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN & cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn2296(m, L, 16819091)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2296(m, N, 16819091)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[33]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn2296(m, ay, 16819091)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 17890288)
	if R == 17890288 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, F, 17890288)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 17890288)
	if W == 17890288 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, am, 17890288)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn3598(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn3598(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn3593(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17890288 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2295(m, as, 17890288)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR | cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK | cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN | cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn2296(m, L, 16819091)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2296(m, N, 16819091)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[33]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn2296(m, ay, 16819091)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bI, bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var s, e, bf, bg, O, P, d, Q, g, bW, bX, bY, bZ, b0, b1, b2 int32
	var f, b3, b4, bh, H, c, b5, b6, bi, bj, az, E, F, b7, R, bk int32
	var aA, aB, aC, b8, bl, b9, ca, S, T, cb, bm, cc, U, cd, bn, bo int32
	var V, aD, z, am, ce, W, bp, aE, aF, aG, cf, bq, cg, ch, br, w int32
	var ci, bs, cj, bt, G, X, t, ck, cl, cm, an, cn, co, cp, ao, I int32
	var u, cq, cr, cs, ap, ct, cu, aq, cv, cw, bu, cx, bv, J, A, B int32
	var v, cy, cz, cA, x, cB, cC, bw, bx, aH, ar, as, cD, at, aI, aJ int32
	var cE, cF, cG, by, cH, bz, cI, bA, bB, bC, K, bD, cJ, cK, bE, cL int32
	var cM, aK, cN, cO, cP, cQ, aL, au, cR, cS, cT, cU, L, Y, Z, aa int32
	var ab, ac, ad, ae, cV, cW, cX, af, N, ag, ah, ai, aj, ak, al, cY int32
	var cZ, c0, bF, aM, aN, aO, aP, aQ, aR, aS, c1, c2, av, c3, c4, c5 int32
	var bG, aT, aU, aV, aW, aX, aY, aZ, c6, c7, aw, c8, c9, da, bH, a0 int32
	var a1, a2, a3, a4, a5, a6, db, dc, ax, dd, de, df, a7, a8, a9, ba int32
	var bb, bc, ay, bd, be, dg, dh, di, h, i, j, k, l, n, o, p int32
	var q, r, dj, dk, dl, dm, dn, do, C, dp, dq, dr int32
	D = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	s = l0
	e = l1
	bf = D
	bg = D
	O = D
	P = D
	d = D
	Q = D
	g = D
g:
	bW = m.G1
	if bW == 2 {
		goto h
	}
	f = D
i:
	b3 = m.G1
	if b3 == 0 {
		goto j
	}
	H = bf
	c = bg
k:
	b5 = m.G1
	if b5 == 0 {
		goto l
	}
	az = H
	E = O
	F = P
m:
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	aB = az
	aC = Q
o:
	b8 = m.G1
	bl = 0
	if base.B2i32(b8 == bl)|base.B2i32(f == bl) != 0 {
		goto p
	}
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	S = aB
	T = aC
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
	V = s
	aD = S
	z = E
	am = F
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	aF = aD
	aG = T
w:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	br = aF
	w = aG
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	G = e
	X = br
	t = am
C:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	an = V
E:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	ao = an
	I = X
	u = g
G:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ap = ao
I:
	ct = m.G1
	if ct == 0 {
		goto J
	}
	J = ap
	A = G
	B = I
	v = z
K:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	x = d
M:
	cB = m.G1
	if cB == 0 {
		goto N
	}
	aH = J
	ar = t
	as = w
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	aJ = aH
Q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
	by = aJ
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	L = by
	Y = A
	Z = B
	aa = v
	ab = ar
	ac = x
	ad = as
	ae = u
b:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cX = m.G1
	if cX == 0 {
		goto Y
	}
	af = L
	N = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
c:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 7) != 0 {
		goto Z
	}
aa:
	c0 = m.G1
	if c0 == 0 {
		goto ab
	}
	bF = af
	aM = N
	aN = ag
	aO = ah
	aP = ai
	aQ = aj
	aR = ak
	aS = al
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	av = bF
ae:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	c5 = m.G1
	if c5 == 0 {
		goto ah
	}
	bG = av
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aw = bG
ak:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	da = m.G1
	if da == 0 {
		goto an
	}
	bH = aw
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	ax = bH
aq:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	a7 = ax
	a8 = a0
	a9 = a1
	ba = c
	bb = a2
	bc = a3
	ay = a4
	bd = a5
	be = a6
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto au
	}
av:
	di = m.G1
	if di == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 36
	bM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = bN
	e = bV
	bf = bO
	bg = bP
	O = bQ
	P = bR
	d = bT
	Q = bS
	g = bU
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = r
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return 0
h:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	f = b2
	goto i
j:
	b4 = m.G0
	bh = b4 - 16
	m.G0 = bh
	H = base.B2i32(s == 0)
	c = bh
	goto k
l:
	if H != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	if s&3 != 0 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b6&31 != 12 {
		L = s
		Y = e
		Z = H
		aa = O
		ab = P
		ac = d
		ad = Q
		ae = g
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bj = bi & -2
	az = bj
	E = bi
	F = bj
	goto m
n:
	R = az
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(R == 17890288)
	if R == 17890288 {
		S = R
		T = bk
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if aA != 0 {
		R = aA
		goto ax
	}
	aB = aA
	aC = bk
	goto o
p:
	m.StepsLeft = b - 1
	Fn2295(m, F, 17890288)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = s
		i = e
		j = aB
		k = c
		l = E
		n = F
		o = d
		p = aC
		q = g
		r = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = s + 20
	if E&1 == 0 {
		goto ay
	}
	U = bm
az:
	if e == 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	if e&3 != 0 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd&31 != 12 {
		af = U
		N = e
		ag = S
		ah = E
		ai = F
		aj = d
		ak = T
		al = g
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bo = bn & -2
	V = U
	aD = bo
	z = bn
	am = bo
	goto u
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	U = cc
	goto az
v:
	W = aD
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(W == 17890288)
	if W == 17890288 {
		br = W
		w = bp
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aE != 0 {
		W = aE
		goto aA
	}
	aF = aE
	aG = bp
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, am, 17890288)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cg = m.G1
	if cg == bq {
		h = V
		i = e
		j = aF
		k = c
		l = z
		n = am
		o = d
		p = aG
		q = g
		r = bq
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bs = e + 20
	if z&1 == 0 {
		goto aB
	}
	bt = bs
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	G = bt
	X = c + 12
	t = c + 8
	goto C
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = cj
	goto aC
D:
	m.StepsLeft = b - 1
	cl = Fn3598(m, V, X, t)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = V
		i = G
		j = X
		k = c
		l = z
		n = t
		o = d
		p = w
		q = g
		r = 2
		goto a
	}
	an = cl
	goto E
F:
	co = base.B2i32(an == 0)
	if an == 0 {
		bF = co
		aM = G
		aN = X
		aO = z
		aP = t
		aQ = d
		aR = w
		aS = g
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ao = c + 12
	I = c + 4
	u = cp
	goto G
H:
	m.StepsLeft = b - 1
	cr = Fn3598(m, G, ao, I)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = ao
		i = G
		j = I
		k = c
		l = z
		n = t
		o = d
		p = w
		q = u
		r = 3
		goto a
	}
	ap = cr
	goto I
J:
	cu = base.B2i32(ap == 0)
	if ap == 0 {
		bG = cu
		aT = G
		aU = I
		aV = z
		aW = t
		aX = d
		aY = w
		aZ = u
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = base.B2i32(aq == 0)
	if aq == 0 {
		bH = cv
		a0 = aq
		a1 = I
		a2 = z
		a3 = t
		a4 = d
		a5 = w
		a6 = u
		goto ao
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bu) < uint32(cx) {
		goto aD
	}
	bv = 4
aE:
	J = bv
	A = aq
	B = cw
	v = bu
	goto K
aD:
	bv = 2
	goto aE
L:
	m.StepsLeft = b - 1
	cz = Fn3593(m, 0, v, J)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		h = J
		i = A
		j = B
		k = c
		l = v
		n = t
		o = d
		p = w
		q = u
		r = 4
		goto a
	}
	x = cz
	goto M
N:
	if x&3 != 0 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if cC&31 != 12 {
		a7 = J
		a8 = A
		a9 = B
		ba = c
		bb = v
		bc = t
		ay = x
		bd = w
		be = u
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	aH = bx
	ar = bw
	as = bx
	goto O
P:
	at = aH
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 17890288 {
		by = at
		goto U
	}
	aI = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aI != 0 {
		at = aI
		goto aF
	}
	aJ = aI
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2295(m, as, 17890288)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		h = aJ
		i = A
		j = B
		k = c
		l = v
		n = ar
		o = x
		p = as
		q = u
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bz = x + 20
	if ar&1 == 0 {
		goto aG
	}
	bA = bz
aH:
	if v == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 0
	if v != 1 {
		goto aI
	}
	au = bC
aJ:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(au+u))))
	cS = base.I32_rem_u_s(au, A)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(B+cS))))
	cU = cR ^ cT
	*(*uint8)(unsafe.Add(a, uint32(au+bB))) = uint8(cU)
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = cI
	goto aH
aI:
	K = bC
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = K + bB
	cJ = base.I32_rem_u_s(K, A)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+B))))
	bE = K + u
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cM = cK ^ cL
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cM)
	aK = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+aK))))
	cO = base.I32_rem_u_s(K+aK, A)
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(cO+B))))
	cQ = cN ^ cP
	*(*uint8)(unsafe.Add(a, uint32(bD+aK))) = uint8(cQ)
	aL = K + 2
	if v&-2 != aL {
		K = aL
		goto aK
	}
	if v&1 == 0 {
		goto e
	}
	au = aL
	goto aJ
W:
	m.StepsLeft = b - 1
	Fn2296(m, L, 16819091)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		h = L
		i = Y
		j = Z
		k = c
		l = aa
		n = ab
		o = ac
		p = ad
		q = ae
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn2296(m, N, 16819091)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = af
		i = N
		j = ag
		k = c
		l = ah
		n = ai
		o = aj
		p = ak
		q = al
		r = 7
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c2 = *(*int32)(unsafe.Add(a, _consts[33]))
	av = c2
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		h = av
		i = aM
		j = aN
		k = c
		l = aO
		n = aP
		o = aQ
		p = aR
		q = aS
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c7 = *(*int32)(unsafe.Add(a, _consts[33]))
	aw = c7
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		h = aw
		i = aT
		j = aU
		k = c
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	ax = dc
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		h = ax
		i = a0
		j = a1
		k = c
		l = a2
		n = a3
		o = a4
		p = a5
		q = a6
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn2296(m, ay, 16819091)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = a7
		i = a8
		j = a9
		k = ba
		l = bb
		n = bc
		o = ay
		p = bd
		q = be
		r = 11
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn3607(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17890288 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, H, 17890288)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn3598(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn3598(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2296(m, J, 16819091)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17890288 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2295(m, aJ, 17890288)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn3598(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn3598(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn3598(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ & dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC & dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG & dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn2296(m, G, 16819091)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[34]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2269(m, an, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16946722, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, ap, 16947979, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16948275, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[33]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, a9, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn3607(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17890288 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, H, 17890288)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn3598(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn3598(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2296(m, J, 16819091)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17890288 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2295(m, aJ, 17890288)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn3598(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn3598(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn3598(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ | dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC | dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG | dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn2296(m, G, 16819091)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[34]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2269(m, an, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16946722, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, ap, 16947979, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16948275, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[33]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, a9, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn3607(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17890288 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, H, 17890288)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn3598(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn3598(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2296(m, J, 16819091)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17890288 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn2295(m, aJ, 17890288)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn3598(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn3598(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn3598(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ ^ dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC ^ dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG ^ dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn2296(m, G, 16819091)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[34]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2269(m, an, 16947155, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[34]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16946722, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[35]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, ap, 16947979, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[33]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16948275, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[33]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2269(m, a9, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bI, bJ, bK, bL, bM, w, bN, bO, bP, bQ, bR, bS, bT, bU, f int32
	var d, c, t, g, a0, a1, a2, bV, bW, bX, bY, bZ, b0, b1, h, b2 int32
	var b3, a3, a4, b4, i, e, D, a5, b5, b6, a6, b7, a7, a8, a9, aB int32
	var b8, ba, b9, ca, K, cb, cc, bb, cd, Z, ce, bc, cf, cg, ch, ci int32
	var cj, aa, ck, cl, cm, cn, aC, aD, ab, bd, co, cp, cq, cr, cs, ct int32
	var cu, aE, cv, cw, ac, cx, be, cy, cz, ad, bf, cA, aF, cB, bg, cC int32
	var cD, bh, bi, bj, cE, cF, cG, cH, cI, cJ, ae, cK, cL, cM, bk, cN int32
	var r, cO, cP, cQ, af, cR, cS, cT, bl, cU, cV, cW, ag, E, ah, ai int32
	var cX, bm, cY, cZ, L, c0, bn, bo, aG, bp, aH, aI, aJ, c1, c2, c3 int32
	var F, N, aj, O, G, aK, c4, c5, bq, c6, c7, br, T, ak, c8, bs int32
	var c9, da, H, db, bt, bu, u, x, v, y, z, A, dc, dd, de, al int32
	var df, I, P, B, Q, J, R, dg, dh, di, dj, am, dk, dl, U, an int32
	var V, ao, ap, aq, dm, dn, do, ar, dp, dq, aL, aM, as, aN, aO, aP int32
	var dr, ds, W, at, aQ, au, aR, av, dt, du, bv, bw, dv, bx, dw, by int32
	var bz, aS, aw, dx, bA, dy, dz, X, dA, bB, aT, bC, bD, bE, ax, Y int32
	var aU, ay, aV, aW, dB, dC, dD, aX, az, aY, aZ, dE, bF, dF, dG, aA int32
	var dH, bG, bH, s, dI, j, k, l, n, o, p, q, dJ, dK, dL, dM int32
	var dN, dO, C, dP, dQ, dR int32
	S = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	f = l0
	d = l1
	c = l2
	t = l3
	g = l4
	a0 = S
	a1 = S
	a2 = S
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = S
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	i = a0
	e = a1
	D = a2
	a5 = S
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	aB = t
p:
	b8 = m.G1
	ba = 0
	if base.B2i32(b8 == ba)|base.B2i32(h == ba) != 0 {
		goto q
	}
	K = aB
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	Z = i
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	r = Z
v:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 3) != 0 {
		goto w
	}
	af = K
x:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 4) != 0 {
		goto y
	}
	bl = af
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	ag = c
	E = bl
	ah = g
	ai = e
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	L = ag
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aH = d
	aI = ah
	aJ = ai
F:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		s = E
		goto b
	}
	F = aH
	N = L
	aj = E
	O = aI
	G = r
	aK = aJ
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	T = aj
	ak = aK
K:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 7) != 0 {
		goto L
	}
	H = ak
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	u = F
	x = N
	v = T
	y = O
	z = G
	A = H
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 8) != 0 {
		goto O
	}
	al = A
P:
	df = m.G1
	if df == 0 {
		goto Q
	}
	I = u
	P = x
	B = v
	Q = y
	J = z
	R = al
d:
	dg = m.G1
	if dg|J == 0 {
		aL = I
		aM = P
		as = B
		aN = Q
		aO = J
		aP = R
		goto R
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(h == 9) != 0 {
		goto S
	}
	am = J
T:
	dk = m.G1
	if dk == 0 {
		goto U
	}
	U = I
	an = P
	V = B
	ao = Q
	ap = am
	aq = R
V:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 10) != 0 {
		goto W
	}
	ar = ap
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	aL = U
	aM = an
	as = V
	aN = ao
	aO = ar
	aP = aq
R:
	dr = m.G1
	if dr == 0 {
		goto Z
	}
	W = aL
	at = aM
	aQ = as
	au = aN
	aR = aO
	av = aP
e:
	dt = m.G1
	if dt == 0 {
		goto aa
	}
	aS = aQ
	aw = aR
ab:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(h == 11) != 0 {
		goto ac
	}
	X = aw
ad:
	dA = m.G1
	if dA == 0 {
		goto ae
	}
	bD = aS
	bE = av
af:
	ax = W
	Y = at
	aU = bD
	ay = au
	aV = X
	aW = bE
f:
	dB = m.G1
	if dB == 0 {
		goto ag
	}
	az = Y
	aY = aU
	aZ = aV
ah:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 12) != 0 {
		goto ai
	}
	aA = az
aj:
	dH = m.G1
	if dH == 0 {
		goto ak
	}
al:
	s = aY
b:
	dI = m.G1
	if dI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 32
	bM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bN
	d = bU
	c = bO
	t = bP
	g = bQ
	a0 = bR
	a1 = bS
	a2 = bT
	goto j
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = q
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = D
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 32
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto l
m:
	b3 = m.G0
	a3 = b3 - 32
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = b4
	e = a4
	D = a3
	a5 = base.B2i32(a4 == 0)
	goto n
o:
	if a5 != 0 {
		F = d
		N = c
		aj = t
		O = g
		G = i
		aK = e
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	a6 = int32(uint32(b6)>>8) & 127
	switch a6 - 95 {
	case 0, 14:
		goto an
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a6 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
an:
	if i == 0 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = int32(uint32(b7)>>8) & 127
	switch a7 - 95 {
	case 0, 14:
		goto ao
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	default:
	}
	if a7 != 59 {
		u = d
		x = c
		v = t
		y = g
		z = i
		A = e
		goto c
	}
ao:
	a8 = 0
	a9 = base.B2i32(t == a8)
	if a9 != a8 {
		aB = a9
		goto p
	}
	s = 1
	goto b
q:
	m.StepsLeft = b - 1
	b9 = Fn3818(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = c
		l = aB
		n = g
		o = i
		p = e
		q = 0
		goto a
	}
	K = b9
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn3818(m, i)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cd = m.G1
	if cd == bb {
		j = d
		k = c
		l = K
		n = g
		o = i
		p = e
		q = bb
		goto a
	}
	Z = cc
	goto t
u:
	bc = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aC = K
	aD = Z
	ab = g
	bd = bc
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	aE = bc
as:
	cv = m.G1
	if cv == 0 {
		goto at
	}
	ac = bd
au:
	cx = m.G1
	be = 0
	if base.B2i32(cx == be)|base.B2i32(aE == be) != 0 {
		goto av
	}
	ad = ac
aw:
	if ab != 0 {
		goto ax
	}
	bf = 0
ay:
	cA = m.G1
	if cA != 0 {
		goto az
	}
	aF = bf
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aE == 1) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		j = d
		k = c
		l = K
		n = g
		o = Z
		p = e
		q = 2
		goto a
	}
	r = bk
	goto v
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aC = ck
	aD = cn
	ab = cl
	bd = cm
	goto aq
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = bj
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bi
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bk = 0
	goto g
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aE = cu
	goto as
at:
	cw = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn4342(m, ac)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		bh = ab
		bi = ac
		bj = 0
		goto h
	}
	ad = cy
	goto aw
ax:
	bf = 6
	goto ay
az:
	aF = ab
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5091(m, ad, aC, aD, aF)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cC = m.G1
	if cC == bg {
		bh = aF
		bi = ad
		bj = bg
		goto h
	}
	goto aC
aD:
	bk = ad
	goto g
w:
	m.StepsLeft = b - 1
	cP = Fn4351(m, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = d
		k = c
		l = K
		n = g
		o = r
		p = e
		q = 3
		goto a
	}
	af = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn4933(m, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		j = d
		k = c
		l = af
		n = g
		o = r
		p = e
		q = 4
		goto a
	}
	bl = cS
	goto z
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	ag = cW >> 15
	E = 1
	ah = D + 16
	ai = cV
	goto B
C:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn3691(m, f, ag, ai, 7, bm, ah)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		j = d
		k = ag
		l = E
		n = ah
		o = r
		p = ai
		q = 5
		goto a
	}
	L = cY
	goto D
E:
	bn = L + 8
	bo = d + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aG
	*(*int32)(unsafe.Add(a, uint32(bo))) = L
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = L
	if r == 0 {
		s = E
		goto b
	}
	bp = r & 3
	if bp != 0 {
		s = E
		goto b
	}
	aH = bp
	aI = bn
	aJ = aG
	goto F
G:
	m.StepsLeft = b - 1
	Fn2743(m, f, r)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = aH
		k = L
		l = E
		n = aI
		o = r
		p = aJ
		q = 6
		goto a
	}
	goto H
J:
	if aj != 0 {
		I = F
		P = N
		B = aj
		Q = O
		J = G
		R = aK
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(c5 - -64)))
	if bq == 0 {
		goto aE
	}
	br = bq
aF:
	T = 0
	ak = br
	goto K
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+36)))
	br = c7
	goto aF
L:
	bs = 0
	m.StepsLeft = b - 1
	c9 = Fn3688(m, f, ak, -1, 14, bs, bs)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = F
		k = N
		l = T
		n = O
		o = G
		p = ak
		q = 7
		goto a
	}
	H = c9
	goto M
N:
	bt = F + 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = bu
	*(*int32)(unsafe.Add(a, uint32(bt))) = H
	*(*int32)(unsafe.Add(a, uint32(bu+4))) = H
	if G != 0 {
		U = F
		an = N
		V = T
		ao = O
		ap = G
		aq = H
		goto V
	}
	W = F
	at = N
	aQ = T
	au = O
	aR = G
	av = H
	goto e
O:
	m.StepsLeft = b - 1
	dd = Fn3695(m, f, u, A, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = u
		k = x
		l = v
		n = y
		o = z
		p = A
		q = 8
		goto a
	}
	al = dd
	goto P
Q:
	if al != 0 {
		I = u
		P = x
		B = v
		Q = y
		J = z
		R = al
		goto d
	}
	s = 0
	goto b
S:
	m.StepsLeft = b - 1
	di = Fn3695(m, f, I, J, B)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = I
		k = P
		l = B
		n = Q
		o = J
		p = R
		q = 9
		goto a
	}
	am = di
	goto T
U:
	if am == 0 {
		goto aG
	}
	dl = base.B2i32(B == 0)
	if B == 0 {
		ax = I
		Y = P
		aU = dl
		ay = Q
		aV = am
		aW = R
		goto f
	}
	s = 1
	goto b
aG:
	s = 0
	goto b
W:
	m.StepsLeft = b - 1
	dn = Fn3695(m, f, U, ap, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = U
		k = an
		l = V
		n = ao
		o = ap
		p = aq
		q = 10
		goto a
	}
	ar = dn
	goto X
Y:
	dq = base.B2i32(ar == 0)
	if ar == 0 {
		s = V
		goto b
	}
	ax = U
	Y = an
	aU = V
	ay = ao
	aV = dq
	aW = aq
	goto f
Z:
	ds = base.B2i32(as == 0)
	if as == 0 {
		W = aL
		at = aM
		aQ = ds
		au = aN
		aR = aO
		av = aP
		goto e
	}
	s = 1
	goto b
aa:
	du = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bv = du - -64
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto aH
	}
	by = bv
	bz = bw
aI:
	aS = by
	aw = bz
	goto ab
aH:
	dv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = dv + 36
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = bx
	bz = dw
	goto aI
ac:
	bA = 0
	m.StepsLeft = b - 1
	dy = Fn3688(m, f, aw, -1, 14, bA, bA)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		j = W
		k = at
		l = aS
		n = au
		o = aw
		p = av
		q = 11
		goto a
	}
	X = dy
	goto ad
ae:
	bB = W + 12
	aT = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(X+8))) = aT
	*(*int32)(unsafe.Add(a, uint32(bB))) = X
	bC = aT + 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = X
	bD = bC
	bE = aT
	goto af
ag:
	dC = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ay<<(uint(aX)%32) | aX
	az = dD >> 15
	aY = aX
	aZ = dC
	goto ah
ai:
	bF = 1
	m.StepsLeft = b - 1
	dF = Fn3691(m, f, az, aZ, 55, bF, D)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bF {
		j = ax
		k = az
		l = aY
		n = ay
		o = aZ
		p = aW
		q = 12
		goto a
	}
	aA = dF
	goto aj
ak:
	bG = ax + 12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA
	*(*int32)(unsafe.Add(a, uint32(bH+4))) = aA
	goto al
am:
	m.G0 = D + 32
	m.StepsLeft = b
	return s
}
func Fn3957(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, by, bz, bA, bB, bC, c, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, h, i, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, bY, bZ, b0, b1, b2, b3, b4, j, b5, b6, aP, aQ, aR, b7, b8 int32
	var aS, b9, aT, I, ca, aU, aV, g, aW, B, V, J, K, W, X, Y int32
	var Z, aa, ab, ac, aX, f, ad, ae, af, ag, C, cb, cc, cd, ce, cf int32
	var aY, L, cg, ch, D, aZ, ci, a0, a1, a2, ah, a3, a4, ai, a5, a6 int32
	var cj, a7, aj, ck, a8, cl, cm, N, E, F, y, G, cn, a9, co, cp int32
	var O, cq, ba, P, bb, ak, bc, al, cr, bd, be, bf, bg, am, k, l int32
	var n, o, cs, Q, ct, z, R, cu, cv, bh, cw, an, cx, S, cy, cz int32
	var cA, bi, cB, cC, H, cD, T, cE, cF, cG, ao, U, cH, cI, cJ, ap int32
	var cK, bj, bk, bl, bm, bn, cL, aq, cM, bo, ar, as, cN, cO, cP, bp int32
	var bq, at, br, bs, bt, cQ, cR, cS, cT, cU, p, q, r, s, t, u int32
	var v, cV, cW, cX, cY, cZ, c0, d, c1, c2, c3 int32
	var c4, bu, au, bv, c5, c6, c7, c8, av, A, bw, w, bx, x int64
	_ = cF
	e = 0
	by = m.G1
	if by == 2 {
		goto c
	}
	h = l0
	i = l1
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
	bu = 0
d:
	bY = m.G1
	if bY == 2 {
		goto e
	}
	j = e
f:
	b5 = m.G1
	if b5 == 0 {
		goto g
	}
	aV = ax
	g = aB
	aW = aD
	B = aE
	V = aF
	J = aG
	K = aH
	W = aI
	X = aJ
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aO
h:
	aX = aw
	f = aV
	ad = ay
	ae = az
	af = aA
	ag = aC
	C = aW
	au = bu
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto j
	}
	L = aX
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	N = L
	E = ad
	F = ae
	y = af
	G = ag
	A = au
m:
	cn = m.G1
	a9 = 0
	if base.B2i32(cn == a9)|base.B2i32(j == a9) != 0 {
		goto n
	}
	O = N
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	am = O
	k = E
	l = F
	n = y
	o = G
	w = A
q:
	cs = m.G1
	if cs != 0 {
		goto r
	}
	Q = base.B2i32(C <= 0)
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	z = am
	R = Q
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	an = R
w:
	cx = m.G1
	if cx != 0 {
		goto x
	}
	S = base.B2i32(an == 0)
y:
	cy = m.G1
	if S|cy == 0 {
		goto z
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	T = z
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ao = T
	U = H
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	bk = ao
	bl = U
K:
	bm = bk
	bn = bl
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	ar = bm
	as = bn
N:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cP = m.G1
	if cP == 0 {
		goto Q
	}
	bp = ar
	bq = as
	at = k
	br = l
	bs = n
	bt = o
	bx = w
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 92
	bC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bD
	i = bX
	aw = bE
	ax = bF
	ay = bG
	az = bH
	aA = bI
	aB = bJ
	aC = bK
	aD = bL
	aE = bM
	aF = bN
	aG = bO
	aH = bP
	aI = bQ
	aJ = bR
	aK = bS
	aL = bT
	aM = bU
	aN = bV
	aO = bW
	bu = c4
	goto d
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = v
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ac
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 92
	m.StepsLeft = b
	return
e:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto f
g:
	b6 = m.G0
	aP = 16
	aQ = b6 - aP
	m.G0 = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aS = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(i+aS)))
	aT = h + aS
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = 0
	aV = aU
	g = aQ
	aW = aU
	B = b8
	V = I
	J = aR
	K = b7
	W = aR & -2
	X = b9
	Y = aT
	Z = ca
	aa = I + 86
	ab = I + 88
	ac = h + 12
	goto h
j:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cc&128 == 0 {
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V+80)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+24)))
	aY = cf
Y:
	L = base.B2i32(uint32(aY) <= uint32(f))
	goto k
X:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	aY = cd & 8191
	goto Y
l:
	if L != 0 {
		am = L
		k = ad
		l = ae
		n = af
		o = ag
		w = au
		goto q
	}
	bv = 0
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	D = *(*int32)(unsafe.Add(a, uint32(ch+60)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	switch aZ {
	case 0:
		av = bv
		goto b
	case 1:
		goto Z
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a0 = (ci+aZ<<3+15)&-8 + D
	if f <= 53 {
		goto aa
	}
	ah = f - 54
	a3 = int32(uint32(ah)>>9)*80 + a0
	a4 = a3 + 48
	ai = int32(uint32(ah)>>6) & 7
	if ai != 0 {
		goto ab
	}
	a6 = 0
ac:
	c7 = *(*int64)(unsafe.Add(a, uint32(ai<<3+a4+16)))
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = base.I32_wrap_i64(base.I64_popcnt(c7<<(uint(base.I64_extend_i32_u(ah^-1))%64))) + (cj + a6)
ad:
	aj = a7<<3 + D
ae:
	if aj == 0 {
		av = bv
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(aj)))
	av = c8
b:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a8 = Z + f<<2
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	cm = *(*int32)(unsafe.Add(a, _consts[37]))
	N = cm
	E = a8
	F = ck
	y = cl
	G = g + 8
	A = av
	goto m
Z:
	aj = D + 8
	goto ae
aa:
	a1 = 9
	a2 = base.I32_div_s(f, a1)
	c5 = *(*int64)(unsafe.Add(a, uint32(a2<<3+a0)))
	a7 = base.I32_wrap_i64(int64(uint64(c5)>>(uint(base.I64_extend_i32_u((f-a2*a1)*7))%64))) & 127
	goto ad
ab:
	c6 = *(*int64)(unsafe.Add(a, uint32(a3+56)))
	a5 = 9
	a6 = base.I32_wrap_i64(int64(uint64(c6)>>(uint(base.I64_extend_i32_u(ai*a5-a5))%64))) & 511
	goto ac
n:
	m.StepsLeft = b - 1
	co = Fn5738(m, N, y, G)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = N
		q = f
		r = E
		s = F
		t = y
		u = G
		x = A
		v = 0
		goto a
	}
	O = co
	goto o
p:
	if O == 0 {
		bp = O
		bq = f
		at = E
		br = F
		bs = y
		bt = G
		bx = A
		goto R
	}
	if B == base.I32_wrap_i64(A) {
		goto af
	}
	ba = W
ag:
	if B != 0 {
		goto ah
	}
	P = J
ai:
	bb = 12
	bw = int64(uint64(A) >> 32)
	ak = base.I32_wrap_i64(bw)
	if (F|P)&ak&65535 != 0 {
		goto aj
	}
	bc = 8
ak:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if cr == y {
		goto al
	}
	bd = bc
am:
	be = *(*int32)(unsafe.Add(a, uint32(al+bd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	bf = base.B2i32(ak&P&65535 != 0)
	bg = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aX = bg
	f = f + bg
	ad = bf
	ae = ak
	af = be
	ag = P
	C = C + bf
	au = bw
	goto i
af:
	ba = J
	goto ag
ah:
	P = ba
	goto ai
aj:
	bc = bb
	goto ak
al:
	bd = bb
	goto am
r:
	Q = f
	goto s
t:
	if Q != 0 {
		bm = am
		bn = Q
		goto L
	}
	z = g + 12
	R = K + 36
	goto u
v:
	m.StepsLeft = b - 1
	cv = Fn5738(m, R, h, z)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cw = m.G1
	if cw == bh {
		p = z
		q = R
		r = k
		s = l
		t = n
		u = o
		x = w
		v = bh
		goto a
	}
	an = cv
	goto w
x:
	S = an
	goto y
z:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = z
	U = cz
	goto G
A:
	bi = 1
	m.StepsLeft = b - 1
	cB = Fn2751(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == bi {
		p = z
		q = S
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 2
		goto a
	}
	H = cB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1
	T = K + 36
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn5741(m, T, h, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = T
		q = H
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 3
		goto a
	}
	goto F
H:
	m.StepsLeft = b - 1
	Fn7380(m, U, X, B)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = ao
		q = U
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 4
		goto a
	}
	goto I
J:
	ap = h + 8
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bj = cK + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	bk = bj
	bl = ap
	goto K
M:
	aq = i + 12
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bo = C + cM
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	ar = bo
	as = aq
	goto N
O:
	m.StepsLeft = b - 1
	Fn3958(m, h, 2418, i)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = ar
		q = as
		r = k
		s = l
		t = n
		u = o
		x = w
		v = 5
		goto a
	}
	goto P
Q:
	m.G0 = g + 16
	m.StepsLeft = b
	return
S:
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	goto T
U:
	m.StepsLeft = b - 1
	Fn2289(m, 16823603, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = bp
		q = bq
		r = at
		s = br
		t = bs
		u = bt
		x = bx
		v = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dZ, d0, d1, d2, d3, P, d4, d5, d6, d7, c, s, bd, ce, d8 int32
	var d9, ea, eb, ec, ed, ee, d, ef, k, eg, eh, cf, be, bf, Q, bg int32
	var ei, cg, ej, ek, bh, el, ap, ch, em, ci, R, bi, en, eo, cj, ep int32
	var bj, eq, bk, bl, er, es, et, bm, eu, aq, ck, ev, cl, ar, bn, ew int32
	var ex, ey, bo, ez, cm, cn, co, S, eA, as, eB, cp, cq, T, cr, eC int32
	var bp, eD, cs, ct, at, cu, cv, cw, au, bq, br, bs, eE, bt, eF, eG int32
	var eH, eI, eJ, bu, eK, eL, eM, U, cx, cy, eN, eO, eP, eQ, eR, eS int32
	var eT, cz, eU, cA, eV, av, aw, eW, cB, bv, eX, eY, w, eZ, bw, cC int32
	var e0, cD, cE, e1, e2, e3, e4, e5, e6, bx, e7, e8, e9, cF, fa, by int32
	var fb, D, cG, E, cH, fc, bz, bA, cI, cJ, bB, cK, cL, bC, V, ax int32
	var fd, bD, fe, ff, fg, fh, fi, bE, fj, fk, fl, W, cM, cN, fm, fn int32
	var fo, fp, fq, fr, fs, cO, ft, cP, fu, ay, az, fv, cQ, bF, fw, fx int32
	var x, fy, bG, cR, fz, cS, cT, fA, fB, fC, fD, fE, fF, bH, fG, fH int32
	var fI, cU, fJ, bI, fK, aA, X, Y, Z, fL, fM, aB, fN, fO, fP, F int32
	var bJ, G, aC, fQ, aD, fR, aE, cV, cW, cX, fS, aF, bK, bL, fT, fU int32
	var fV, aa, cY, bM, fW, cZ, bN, bO, bP, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, aG, f5, f6, f7, f8, f9, ga, gb, bQ, gc, c0, gd, ge, H, gf int32
	var gg, gh, gi, c1, gj, c2, gk, c3, c4, gl, gm, gn, gp, gq, c5, gr int32
	var gs, gt, gu, gv, c6, gw, c7, ab, bR, I, ac, gx, aH, gy, bS, gz int32
	var gA, gB, gC, gD, aI, gE, gF, gG, gH, J, y, c8, c9, gI, gJ, gK int32
	var gL, gM, gN, gO, ad, gP, gQ, da, n, aJ, gR, db, gS, dc, gT, gU int32
	var bT, gV, p, gW, ae, gX, gY, gZ, g0, dd, g1, bU, g2, af, g3, aK int32
	var aL, g4, g5, g6, g7, g8, aM, g9, de, ha, hb, df, bV, hc, aN, aO int32
	var aP, aQ, hd, he, hf, hg, hh, hi, aR, hj, hk, hl, dg, hm, aS, hn int32
	var bW, ho, hp, hq, hr, hs, aT, ht, hu, hv, hw, K, z, dh, di, hx int32
	var hy, hz, hA, hB, hC, hD, ag, hE, hF, dj, o, aU, hG, dk, hH, dl int32
	var hI, hJ, bX, hK, q, hL, ah, hM, hN, hO, hP, dm, hQ, bY, hR, ai int32
	var hS, aV, aW, hT, hU, hV, hW, hX, aX, hY, dn, hZ, h0, do, bZ, h1 int32
	var aY, aZ, a0, a1, h2, h3, h4, h5, h6, h7, a2, h8, h9, ia, dp, ib int32
	var dq, l, t, r, b0, ic, dr, id, aj, ds, ie, ig, ih, b1, ii, dt int32
	var ij, a3, ik, b2, il, im, in, io, ip, iq, du, ir, is, a4, b3, it int32
	var iu, iv, iw, ix, iy, iz, iA, dv, iB, iC, dw, iD, iE, iF, iG, iH int32
	var iI, iJ, dx, iK, iL, iM, dy, iN, dz, u, iO, iP, iQ, L, iR, a5 int32
	var iS, dA, dB, dC, dD, dE, b4, a6, iT, b5, iU, iV, iW, iX, iY, b6 int32
	var iZ, i0, i1, ak, dF, dG, i2, i3, i4, i5, i6, i7, i8, dH, i9, dI int32
	var ja, a7, a8, jb, dJ, b7, jc, jd, A, je, b8, dK, jf, dL, dM, jg int32
	var jh, ji, jj, jk, jl, b9, jm, jn, jo, dN, jp, ca, jq, dO, a9, jr int32
	var js, jt, ju, jv, jw, jx, jy, ba, jz, jA, jB, jC, jD, jE, jF, cb int32
	var jG, dP, jH, jI, N, jJ, jK, jL, jM, dQ, jN, dR, jO, dS, dT, jP int32
	var jQ, jR, jS, jT, dU, jU, jV, jW, jX, jY, dV, jZ, dW, cc, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, al, j7, j8, j9 int32
	var ka, v, dX, bb, cd, dY, am, B, an, O, ao, C, j float64
	_ = eC
	bc = 0
	dZ = m.G1
	if dZ == 2 {
		goto x
	}
	c = l0
	s = l1
	bd = bc
	ce = bc
	v = float64(0)
y:
	d8 = m.G1
	if d8 == 2 {
		goto z
	}
	d = bc
A:
	ef = m.G1
	if ef != 0 {
		goto B
	}
	k = c & 1
C:
	eg = m.G1
	if eg == 0 {
		goto D
	}
	Q = s
	bg = bd
E:
	ei = m.G1
	cg = 0
	if base.B2i32(ei == cg)|base.B2i32(d == cg) != 0 {
		goto F
	}
	bh = bg
G:
	el = m.G1
	if el == 0 {
		F = c
		bJ = Q
		G = bh
		aC = k
		O = v
		goto h
	}
	ap = Q
	ch = bh
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	R = ap
	bi = ch
	bb = v
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bj = bi
L:
	eq = m.G1
	if eq == 0 {
		co = R
		S = bj
		B = bb
		goto M
	}
	bk = R
	bl = bj
	cd = bb
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bm = bl
P:
	eu = m.G1
	if eu != 0 {
		goto Q
	}
	dY = base.F64_convert_i32_s(bm)
R:
	aq = bk
	ck = bm
	am = dY
S:
	ev = m.G1
	if ev == 0 {
		goto T
	}
	ar = aq
	bn = ck
U:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	bo = bn
W:
	ez = m.G1
	if ez == 0 {
		goto X
	}
	cn = ar
Y:
	co = cn
	S = bo
	B = am
M:
	eA = m.G1
	if eA != 0 {
		goto Z
	}
	as = base.B2i32(S&1 == 0)
aa:
	eB = m.G1
	if eB == 0 {
		goto ab
	}
	au = c
	bq = as
	br = S
	bs = k
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	by = au
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	D = by
	cG = bq
	E = br
	cH = bs
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
	bC = D
	V = cG
	ax = cH
ai:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bI = bC
ak:
	fK = m.G1
	if fK == 0 {
		ab = bI
		bR = V
		I = E
		ac = ax
		ao = B
		goto i
	}
	aA = bI
	X = V
	Y = E
	Z = ax
	an = B
e:
	fL = m.G1
	if fL == 0 {
		goto al
	}
	aB = aA
am:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fP = m.G1
	if fP == 0 {
		goto ap
	}
	F = aB
	bJ = X
	G = Y
	aC = Z
	O = an
h:
	fQ = m.G1
	if fQ != 0 {
		goto aq
	}
	aD = F & 2
ar:
	fR = m.G1
	if fR == 0 {
		goto as
	}
	aF = F
	bK = aD
	bL = aC
at:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fV = m.G1
	if fV == 0 {
		goto aw
	}
	aa = aF
	cY = bK
	bM = bL
ax:
	fW = m.G1
	if fW == 0 {
		goto ay
	}
	bO = cY
	bP = bM
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	c7 = aa
aB:
	ab = c7
	bR = bO
	I = G
	ac = bP
	ao = O
i:
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aH = 1
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aS = ab
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	dq = aS
aH:
	l = dq
	t = aH
	r = I
	b0 = ac
	C = ao
j:
	ic = m.G1
	dr = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	aj = base.B2i32(l&dr == 0)
aJ:
	if aj != 0 {
		goto aK
	}
	ds = dr
aL:
	if ds != 0 {
		goto aM
	}
	dt = aj
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b2 = dt
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dz = b2
aR:
	u = dz
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	L = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	a5 = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b4 = a5
	a6 = L
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ca = b4
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dO = ca
	a9 = a6
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dW = a9
a3:
	cc = dW
k:
	j0 = m.G1
	if j0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 24
	d3 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(P)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = d4
	s = d7
	bd = d5
	ce = d6
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(al)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
	m.StepsLeft = b
	return 0
z:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	d = ee
	goto A
B:
	k = ce
	goto C
D:
	if k != 0 {
		ap = s
		ch = bd
		goto H
	}
	eh = base.B2i32(c == 0)
	if c == 0 {
		aA = c
		X = s
		Y = eh
		Z = k
		an = v
		goto e
	}
	cf = c & 2
	if cf != 0 {
		aA = c
		X = s
		Y = cf
		Z = k
		an = v
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be&31 != 10 {
		aA = c
		X = s
		Y = be
		Z = k
		an = v
		goto e
	}
	bf = be & 8192
	if bf != 0 {
		bk = s
		bl = bf
		cd = v
		goto N
	}
	Q = 0 - s
	bg = bf
	goto E
F:
	m.StepsLeft = b - 1
	ej = Fn4183(m, 10, Q)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		e = c
		f = Q
		g = bg
		h = k
		j = v
		i = 0
		goto a
	}
	bh = ej
	goto G
I:
	dX = float64(4)
	ci = base.B2i32(0 <= c)
	if 0 <= c {
		aq = ap
		ck = ci
		am = dX
		goto S
	}
	R = 0 - ap
	bi = ci
	bb = dX
	goto J
K:
	m.StepsLeft = b - 1
	eo = Fn4183(m, 10, R)
	a = m.M
	b = m.StepsLeft
	cj = 1
	ep = m.G1
	if ep == cj {
		e = c
		f = R
		g = bi
		h = k
		j = bb
		i = cj
		goto a
	}
	bj = eo
	goto L
O:
	m.StepsLeft = b - 1
	es = Fn1616(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		e = c
		f = bk
		g = bl
		h = k
		j = cd
		i = 2
		goto a
	}
	bm = es
	goto P
Q:
	dY = cd
	goto R
T:
	cl = 1
	if base.F64_lt(am, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cc = cl
		goto k
	}
	ar = 0 - aq
	bn = cl
	goto U
V:
	m.StepsLeft = b - 1
	ex = Fn4183(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		e = c
		f = ar
		g = bn
		h = k
		j = am
		i = 3
		goto a
	}
	bo = ex
	goto W
X:
	cm = base.B2i32(k == 0)
	if k == 0 {
		F = c
		bJ = cm
		G = bo
		aC = k
		O = am
		goto h
	}
	cn = cm
	goto Y
Z:
	as = co
	goto aa
ab:
	if as != 0 {
		D = c
		cG = as
		E = S
		cH = k
		goto ag
	}
	cp = 1
	cq = S >> (uint(cp) % 32)
	T = c >> (uint(cp) % 32)
	cr = cq + (T ^ -1)
	eC = base.B2i32(T < 0)
	if T < 0 {
		goto a5
	}
	bp = T
a6:
	eD = base.I32_rem_s(bp, cq)
	cs = bp - eD
	ct = 0 - cs
	if T < 0 {
		goto a7
	}
	at = cs
a8:
	cu = 0
	cv = base.B2i32(at+1073741824 < cu)
	if cv == cu {
		goto a9
	}
	au = at
	bq = cv
	br = ct
	bs = cr
	goto ac
a5:
	bp = cr
	goto a6
a7:
	at = ct
	goto a8
a9:
	cw = 1
	m.StepsLeft = b
	return at<<(uint(cw)%32) | cw
ad:
	bt = 0
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	U = au
	cx = bt
	cy = bt
bb:
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	cz = bt
bd:
	eU = m.G1
	if eU == 0 {
		goto be
	}
	av = cx
	aw = cy
bf:
	eW = m.G1
	cB = 0
	if base.B2i32(eW == cB)|base.B2i32(cz == cB) != 0 {
		goto bg
	}
	w = av
bh:
	eZ = m.G1
	if eZ == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		e = au
		f = bq
		g = br
		h = bs
		j = B
		i = 4
		goto a
	}
	by = cF
	goto ae
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bu)))
	eL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	U = eK
	cx = eL
	cy = eM
	goto bb
bj:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = U
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aw
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	cF = 0
	goto l
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cz = eT
	goto bd
be:
	cA = U >> 31
	eV = *(*int32)(unsafe.Add(a, _consts[13]))
	av = eV
	aw = cA ^ U - cA
	goto bf
bg:
	bv = 1
	m.StepsLeft = b - 1
	eX = Fn1529(m, av, bv, bv)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == bv {
		goto bj
	}
	w = eX
	goto bh
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw&16384 != 0 {
		goto bk
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aw
	cD = bw
	cE = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = cE
	if U < 0 {
		goto bm
	}
bn:
	cF = w
	goto l
bk:
	cC = bw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	cD = cC
	cE = aw
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(w))) = cD & -8193
	goto bn
af:
	m.StepsLeft = b
	return by
ah:
	bz = 0
	bA = base.B2i32(bz <= D)
	if bz <= D {
		l = D
		t = bz
		r = E
		b0 = bA
		C = B
		goto j
	}
	cI = 0
	cJ = D >> 1
	bB = cI - cJ
	cK = base.B2i32(cJ == -1073741824)
	if cK != cI {
		bC = cK
		V = bB
		ax = bA
		goto ai
	}
	cL = 1
	ab = bB<<(uint(cL)%32) | cL
	bR = bB
	I = E
	ac = bA
	ao = B
	goto i
aj:
	bD = 0
	fe = m.G1
	if fe == 2 {
		goto bo
	}
	W = V
	cM = bD
	cN = bD
bp:
	fm = m.G1
	if fm == 2 {
		goto bq
	}
	cO = bD
br:
	ft = m.G1
	if ft == 0 {
		goto bs
	}
	ay = cM
	az = cN
bt:
	fv = m.G1
	cQ = 0
	if base.B2i32(fv == cQ)|base.B2i32(cO == cQ) != 0 {
		goto bu
	}
	x = ay
bv:
	fy = m.G1
	if fy == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fJ = m.G1
	if fJ == 1 {
		e = bC
		f = V
		g = E
		h = ax
		j = B
		i = 5
		goto a
	}
	bI = cU
	goto ak
bo:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bE)))
	fk = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	W = fj
	cM = fk
	cN = fl
	goto bp
bx:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = az
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	cU = 0
	goto m
bq:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	cO = fs
	goto br
bs:
	cP = W >> 31
	fu = *(*int32)(unsafe.Add(a, _consts[13]))
	ay = fu
	az = cP ^ W - cP
	goto bt
bu:
	bF = 1
	m.StepsLeft = b - 1
	fw = Fn1529(m, ay, bF, bF)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bF {
		goto bx
	}
	x = fw
	goto bv
bw:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if bG&16384 != 0 {
		goto by
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = az
	cS = bG
	cT = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cT
	if W < 0 {
		goto bA
	}
bB:
	cU = x
	goto m
by:
	cR = bG&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	cS = cR
	cT = az
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(x))) = cS & -8193
	goto bB
al:
	fM = *(*int32)(unsafe.Add(a, _consts[38]))
	aB = fM
	goto am
an:
	m.StepsLeft = b - 1
	Fn2269(m, aB, 16818956, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		e = aB
		f = X
		g = Y
		h = Z
		j = an
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aD = bJ
	goto ar
as:
	if aD == 0 {
		goto bC
	}
	cW = aD
	cX = aC
bD:
	fS = *(*int32)(unsafe.Add(a, _consts[38]))
	aF = fS
	bK = cW
	bL = cX
	goto at
bC:
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	cV = base.B2i32(aE&31 == 10)
	if aE&31 == 10 {
		aa = F
		cY = cV
		bM = aE
		goto ax
	}
	cW = cV
	cX = aE
	goto bD
au:
	m.StepsLeft = b - 1
	Fn2269(m, aF, 16818956, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		e = aF
		f = bK
		g = G
		h = bL
		j = O
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	cZ = 0
	bN = bM & 8192
	if bN != 0 {
		l = aa
		t = cZ
		r = G
		b0 = bN
		C = O
		goto j
	}
	bO = cZ
	bP = bN
	goto az
aA:
	fY = m.G1
	if fY == 2 {
		goto bE
	}
	aG = aa
bF:
	f5 = m.G1
	if f5 == 2 {
		goto bG
	}
	bQ = 0
bH:
	gc = m.G1
	c0 = 0
	if base.B2i32(gc == c0)|base.B2i32(bQ == c0) != 0 {
		goto bI
	}
	H = aG
bJ:
	gf = m.G1
	if gf == 0 {
		goto bK
	}
bL:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bQ == 1) != 0 {
		goto bM
	}
	c2 = H
bN:
	gk = m.G1
	if gk == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
		e = aa
		f = bO
		g = G
		h = bP
		j = O
		i = 8
		goto a
	}
	c7 = c6
	goto aB
bE:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	aG = f4
	goto bF
o:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = c4
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + c5
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = c3
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + c5
	c6 = 0
	goto n
bG:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bQ = gb
	goto bH
bI:
	m.StepsLeft = b - 1
	gd = Fn1541(m, aG)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		c3 = aG
		c4 = 0
		goto o
	}
	H = gd
	goto bJ
bK:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = gg ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gi = Fn1544(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gj = m.G1
	if gj == c1 {
		c3 = H
		c4 = c1
		goto o
	}
	c2 = gi
	goto bN
bO:
	c6 = c2
	goto n
aC:
	aH = bR
	goto aD
aE:
	bS = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	J = ab
	y = I
	c8 = bS
	c9 = bS
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ad = bS
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c8
	aJ = c9
bU:
	gR = m.G1
	if aJ != 0 {
		goto bV
	}
	db = 1
bW:
	if db != 0 {
		goto bX
	}
	p = J
bY:
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ae = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ad == 1) != 0 {
		goto b3
	}
	bU = p
b4:
	g2 = m.G1
	if g2 == 0 {
		bV = bU
		goto p
	}
	af = bU
f:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aK = af
	aL = y
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ad == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aM = aK
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ad == 3) != 0 {
		goto cb
	}
	df = aM
cc:
	bV = df
p:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		e = ab
		f = aH
		g = I
		h = ac
		j = ao
		i = 9
		goto a
	}
	aS = dg
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	gF = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = gE
	y = gH
	c8 = gF
	c9 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aQ
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	dg = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ad = gO
	goto bS
bT:
	gQ = m.G0
	da = gQ - 16
	m.G0 = da
	n = da
	aJ = base.B2i32(J&1 == 0)
	goto bU
bV:
	db = gR
	goto bW
bX:
	gS = m.G1
	dc = 0
	if base.B2i32(gS == dc)|base.B2i32(ad == dc) != 0 {
		goto ce
	}
	bT = J
cf:
	gV = m.G1
	if gV == 0 {
		bV = bT
		goto p
	}
	p = bT
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn4192(m, J, y)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aN = J
		aO = y
		aP = aJ
		aQ = 0
		goto c
	}
	bT = gT
	goto cf
bZ:
	ae = aJ
	goto b0
b1:
	if ae != 0 {
		af = p
		goto f
	}
	if p&2 != 0 {
		af = p
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		af = p
		goto f
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn1584(m, p, y)
	a = m.M
	b = m.StepsLeft
	dd = 1
	g1 = m.G1
	if g1 == dd {
		aN = p
		aO = y
		aP = ae
		aQ = dd
		goto c
	}
	bU = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	aK = n + 12
	aL = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4157(m, aK, aL)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aN = aK
		aO = aL
		aP = ae
		aQ = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aM = g8
	goto ca
cb:
	de = 1
	m.StepsLeft = b - 1
	ha = Fn6899(m, aM, 43, de, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == de {
		aN = aM
		aO = aL
		aP = ae
		aQ = 3
		goto c
	}
	df = ha
	goto cc
cd:
	m.G0 = n + 16
	dg = bV
	goto q
aG:
	bW = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	K = aS
	z = 3
	dh = bW
	di = bW
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	ag = bW
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = dh
	aU = di
cl:
	hG = m.G1
	if aU != 0 {
		goto cm
	}
	dk = 1
cn:
	if dk != 0 {
		goto co
	}
	q = K
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ah = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(ag == 1) != 0 {
		goto cu
	}
	bY = q
cv:
	hR = m.G1
	if hR == 0 {
		bZ = bY
		goto r
	}
	ai = bY
g:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aV = ai
	aW = z
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(ag == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	aX = aV
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(ag == 3) != 0 {
		goto cC
	}
	do = aX
cD:
	bZ = do
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = aS
		f = aH
		g = I
		h = ac
		j = ao
		i = 10
		goto a
	}
	dq = dp
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	hu = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = ht
	z = hw
	dh = hu
	di = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a1
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aY
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a0
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dp = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	ag = hD
	goto cj
ck:
	hF = m.G0
	dj = hF - 16
	m.G0 = dj
	o = dj
	aU = base.B2i32(K&1 == 0)
	goto cl
cm:
	dk = hG
	goto cn
co:
	hH = m.G1
	dl = 0
	if base.B2i32(hH == dl)|base.B2i32(ag == dl) != 0 {
		goto cF
	}
	bX = K
cG:
	hK = m.G1
	if hK == 0 {
		bZ = bX
		goto r
	}
	q = bX
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn4193(m, K, z)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		aY = K
		aZ = z
		a0 = aU
		a1 = 0
		goto d
	}
	bX = hI
	goto cG
cq:
	ah = aU
	goto cr
cs:
	if ah != 0 {
		ai = q
		goto g
	}
	if q&2 != 0 {
		ai = q
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ai = q
		goto g
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn1589(m, q, z)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hQ = m.G1
	if hQ == dm {
		aY = q
		aZ = z
		a0 = ah
		a1 = dm
		goto d
	}
	bY = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	aV = o + 12
	aW = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4157(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		aY = aV
		aZ = aW
		a0 = ah
		a1 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = hX
	goto cB
cC:
	dn = 1
	m.StepsLeft = b - 1
	hZ = Fn6899(m, aX, 45, dn, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dn {
		aY = aX
		aZ = aW
		a0 = ah
		a1 = 3
		goto d
	}
	do = hZ
	goto cD
cE:
	m.G0 = o + 16
	dp = bZ
	goto s
aI:
	aj = b0
	goto aJ
aK:
	ds = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b1 = aj
cI:
	ii = m.G1
	if ii == 0 {
		u = b1
		goto b
	}
	dt = b1
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn4186(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = t
		g = r
		h = aj
		j = C
		i = 11
		goto a
	}
	b1 = ig
	goto cI
aO:
	a3 = 2
	if l == 0 {
		u = a3
		goto b
	}
	if l&2 != 0 {
		u = a3
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a3
		goto b
	}
	b2 = a3
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a4 = l
	b3 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dv = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dv == 0) != 0 {
		goto cN
	}
	dw = a4
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = t
		g = r
		h = b2
		j = C
		i = 12
		goto a
	}
	dz = dy
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(du)))
	is = *(*int32)(unsafe.Add(a, uint32(du)+4))
	a4 = ir
	b3 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = a4
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = b3
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dy = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dv = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn1594(m, a4, b3, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	dw = iB
	goto cO
cP:
	dy = dw
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn4187(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = t
		g = r
		h = u
		j = C
		i = 13
		goto a
	}
	L = iP
	goto aT
aU:
	if t == 0 {
		cc = L
		goto k
	}
	a5 = base.B2i32(L&1 == 0)
	goto aV
aW:
	if a5 != 0 {
		dO = a5
		a9 = L
		goto a1
	}
	dA = 0
	dB = L >> 1
	dC = dA - dB
	dD = base.B2i32(dB == -1073741824)
	if dD != dA {
		b4 = dD
		a6 = dC
		goto aX
	}
	dE = 1
	m.StepsLeft = b
	return dC<<(uint(dE)%32) | dE
aY:
	b5 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	ak = a6
	dF = b5
	dG = b5
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dH = b5
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	a7 = dF
	a8 = dG
cW:
	jb = m.G1
	dJ = 0
	if base.B2i32(jb == dJ)|base.B2i32(dH == dJ) != 0 {
		goto cX
	}
	A = a7
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b4
		f = t
		g = a6
		h = u
		j = C
		i = 14
		goto a
	}
	ca = dN
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ak = iZ
	dF = i0
	dG = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ak
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = a8
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dN = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dH = i8
	goto cU
cV:
	dI = ak >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[13]))
	a7 = ja
	a8 = dI ^ ak - dI
	goto cW
cX:
	b7 = 1
	m.StepsLeft = b - 1
	jc = Fn1529(m, a7, b7, b7)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == b7 {
		goto c0
	}
	A = jc
	goto cY
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b8&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = a8
	dL = b8
	dM = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = dM
	if ak < 0 {
		goto c3
	}
c4:
	dN = A
	goto u
c1:
	dK = b8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	dL = dK
	dM = a8
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(A))) = dL & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ca
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	ba = a9
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cb = 0
c8:
	jG = m.G1
	dP = 0
	if base.B2i32(jG == dP)|base.B2i32(cb == dP) != 0 {
		goto c9
	}
	N = ba
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cb == 1) != 0 {
		goto dd
	}
	dR = N
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dO
		f = t
		g = a9
		h = u
		j = C
		i = 15
		goto a
	}
	dW = dV
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	ba = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dT
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dU = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dU
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dS
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dU
	dV = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cb = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn1541(m, ba)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dS = ba
		dT = 0
		goto w
	}
	N = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn1544(m, N)
	a = m.M
	b = m.StepsLeft
	dQ = 1
	jN = m.G1
	if jN == dQ {
		dS = N
		dT = dQ
		goto w
	}
	dR = jM
	goto de
df:
	dV = dR
	goto v
a4:
	m.StepsLeft = b
	return cc
}
func Fn4188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dP, dQ, dR, dS, dT, D, dU, dV, dW, dX, dY, an, ao, bT, bU int32
	var S, dZ, d0, d1, d2, d3, d4, d5, g, d6, d7, bV, T, k, d8, bW int32
	var d9, ap, aq, ea, bX, a9, eb, ec, ed, ee, ef, E, eg, eh, ei, ej int32
	var ek, el, ba, ar, as, at, bY, bZ, em, en, eo, ep, eq, er, es, bb int32
	var et, eu, bc, b0, ev, ew, ex, au, av, bd, ey, b1, b2, ez, eA, l int32
	var eB, eC, b3, aw, ax, be, eD, b4, b5, b6, eE, b7, b8, b9, ca, eF int32
	var cb, eG, eH, cc, cd, ce, cf, eI, eJ, eK, eL, eM, eN, F, eO, eP int32
	var eQ, cg, eR, e, eS, eT, ch, bf, eU, ci, eV, eW, G, h, eX, ay int32
	var eY, U, cj, bg, eZ, az, e0, ck, H, y, e1, e2, bh, cl, cm, e3 int32
	var aA, aB, aC, e4, bi, e5, e6, e7, e8, e9, I, fa, fb, fc, fd, fe int32
	var ff, bj, aD, aE, aF, cn, co, fg, fh, fi, fj, fk, fl, fm, bk, fn int32
	var fo, bl, cp, fp, fq, fr, aG, aH, bm, fs, cq, cr, ft, fu, n, fv int32
	var fw, cs, aI, aJ, bn, fx, ct, cu, cv, fy, cw, cx, cy, cz, fz, cA int32
	var fA, fB, cB, cC, cD, cE, fC, fD, fE, fF, fG, fH, J, fI, fJ, fK int32
	var cF, fL, f, fM, cG, fN, K, o, bo, fO, fP, aK, cH, fQ, fR, fS int32
	var fT, fU, fV, bp, fW, fX, fY, aL, z, bq, fZ, f0, f1, f2, f3, f4 int32
	var f5, V, f6, cI, f7, f8, W, f9, ga, cJ, gb, br, gc, gd, ge, gf int32
	var gg, bs, gh, gi, gj, X, cK, cL, gk, gl, gm, gn, gp, gq, gr, cM int32
	var gs, cN, gt, aM, aN, gu, cO, bt, gv, gw, A, gx, bu, cP, gy, cQ int32
	var cR, gz, gA, gB, gC, gD, gE, bv, gF, gG, gH, cS, cT, gI, cU, cV int32
	var aO, gJ, gK, gL, aP, gM, bw, gN, gO, gP, gQ, gR, Y, gS, gT, gU int32
	var p, cW, cX, gV, gW, gX, gY, gZ, g0, g1, L, g2, cY, bx, q, g3 int32
	var g4, cZ, c0, g5, i, g6, N, Z, g7, c1, g8, g9, ha, aa, hb, c2 int32
	var hc, hd, he, hf, hg, by, hh, ab, ac, hi, hj, hk, hl, hm, c3, hn int32
	var ad, ae, af, ho, hp, hq, hr, hs, ht, ag, hu, hv, hw, bz, hx, c4 int32
	var hy, aQ, aR, aS, hz, hA, hB, hC, hD, hE, bA, hF, hG, hH, c5, hI int32
	var bB, hJ, c6, hK, c7, hL, aT, aU, hM, bC, hN, hO, hP, hQ, hR, O int32
	var hS, hT, hU, hV, hW, hX, bD, aV, aW, aX, c8, c9, hY, hZ, h0, h1 int32
	var h2, h3, h4, bE, h5, h6, bF, da, h7, h8, h9, aY, aZ, bG, ia, db int32
	var dc, ib, ic, r, id, ie, dd, a0, a1, bH, ig, de, df, dg, ih, dh int32
	var di, dj, dk, ii, dl, ij, ik, dm, dn, do, dp, il, im, in, io, ip int32
	var iq, P, ir, is, it, dq, iu, j, iv, iw, dr, ds, ah, bI, bJ, ix int32
	var iy, iz, dt, ai, bK, bL, iA, a2, iB, iC, du, dv, bM, iD, dw, iE int32
	var iF, iG, iH, iI, dx, iJ, bN, iK, iL, iM, iN, iO, iP, iQ, bO, iR int32
	var dy, iS, iT, a3, iU, iV, dz, iW, dA, iX, dB, dC, iY, iZ, i0, i1 int32
	var i2, i3, dD, i4, i5, i6, dE, i7, dF, aj, i8, dG, i9, ja, jb, dH int32
	var c, jc, s, t, u, v, w, jd, je, jf, jg, jh, ji, Q, jj, jk int32
	var jl int32
	var jm, dI, dJ, d, jn, dK, jo, jp, ak, R, jq, a4, jr, a5, a6, a7 float64
	var a8, js, bP, al, am, dL, dM, dN, bQ, bR, dO, B, jt, bS, x float64
	_ = jn
	C = 0
	dP = m.G1
	if dP == 2 {
		goto x
	}
	an = l0
	ao = l1
	bT = C
	bU = C
	S = C
	dI = float64(0)
y:
	dZ = m.G1
	if dZ == 2 {
		goto z
	}
	g = C
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	T = bT
	k = bU
	d = dI
C:
	d8 = m.G1
	if d8 == 0 {
		goto D
	}
	ap = an
	aq = ao
E:
	ea = m.G1
	bX = 0
	if base.B2i32(ea == bX)|base.B2i32(g == bX) != 0 {
		goto F
	}
	e = ap
G:
	eS = m.G1
	if eS == 0 {
		goto H
	}
	bf = aq
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	eW = m.G1
	if eW == 0 {
		c = e
		goto a
	}
	G = e
	h = bf
L:
	eX = m.G1
	if eX != 0 {
		goto M
	}
	ay = base.B2i32(h <= 0)
N:
	eY = m.G1
	if eY == 0 {
		goto O
	}
	H = ay
	y = S
P:
	e1 = m.G1
	if e1 == 0 {
		goto Q
	}
	aA = G
	aB = h
	aC = H
R:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	f = aA
T:
	fM = m.G1
	if fM == 0 {
		goto U
	}
	K = f
	o = aB
	bo = aC
k:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto V
	}
	aK = base.B2i32(uint32(o) < 15)
W:
	if aK != 0 {
		goto X
	}
	cH = 1
Y:
	if cH != 0 {
		goto Z
	}
	c6 = K
aa:
	hK = m.G1
	if hK == 0 {
		goto ab
	}
	aT = c6
	aU = aK
ac:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	j = aT
ae:
	iv = m.G1
	if iv == 0 {
		goto af
	}
	ds = o
	dN = d
ag:
	ah = j
	bI = ds
	bJ = aU
	bQ = dN
ah:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	iz = m.G1
	if iz == 0 {
		c = ah
		goto a
	}
	dt = ah
	ai = bI
	bK = bJ
	bL = y
	bR = bQ
ak:
	iA = m.G1
	if iA == 0 {
		goto al
	}
	a2 = dt
	B = bR
am:
	iB = m.G1
	if iB == 0 {
		goto an
	}
	bM = a2
ao:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	dF = bM
aq:
	aj = dF
ar:
	i8 = m.G1
	dG = 0
	if base.B2i32(i8 == dG)&base.B2i32(dG <= ai) != 0 {
		c = aj
		goto a
	}
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	dH = aj
at:
	c = dH
a:
	jc = m.G1
	if jc == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 28
	dT = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	jm = *(*float64)(unsafe.Add(a, uint32(D)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	an = dU
	ao = dY
	bT = dV
	bU = dW
	S = dX
	dI = jm
	goto y
b:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = w
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(Q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = v
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 28
	m.StepsLeft = b
	return 0
z:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	g = d5
	goto A
B:
	d7 = m.G0
	bV = d7 - 16
	m.G0 = bV
	dJ = *(*float64)(unsafe.Add(a, uint32(an+12)))
	T = base.F64_ne(dJ, float64(0))
	k = bV
	d = dJ
	goto C
D:
	if T != 0 {
		G = an
		h = ao
		goto L
	}
	if ao <= 0 {
		c = 1
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bW
	d9 = *(*int32)(unsafe.Add(a, _consts[39]))
	ap = bW
	aq = d9
	goto E
F:
	a9 = 0
	eb = m.G1
	if eb == 2 {
		goto av
	}
	ba = ap
	ar = aq
	as = 4
	at = 20
	bY = a9
	bZ = a9
aw:
	em = m.G1
	if em == 2 {
		goto ax
	}
	bb = a9
ay:
	et = m.G1
	if et == 0 {
		goto az
	}
	au = ba
	av = bY
	bd = bZ
aA:
	ey = m.G1
	b1 = 0
	if base.B2i32(ey == b1)|base.B2i32(bb == b1) != 0 {
		goto aB
	}
	l = au
aC:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if l&3 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if aw&31 != 26 {
		goto f
	}
	if aw&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw & -131078
	b5 = aw
	b6 = b3
aE:
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	b7 = b5
	b8 = b6
	b9 = base.B2i32(eE&64 == 0)
aF:
	if b9 != 0 {
		goto aG
	}
	ca = 1
aH:
	if ca != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eR = m.G1
	if eR == 1 {
		s = ap
		t = aq
		u = T
		v = S
		x = d
		w = 0
		goto b
	}
	e = cg
	goto G
av:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 24
	ef = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(E)))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(E)+20))
	el = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ba = eg
	ar = el
	as = eh
	at = ei
	bY = ej
	bZ = ek
	goto aw
m:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cf
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cc
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bd
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	cg = 0
	goto l
ax:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bb = es
	goto ay
az:
	eu = m.G0
	bc = eu - 16
	m.G0 = bc
	b0 = 12
	ev = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+b0)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	au = ex
	av = bc
	bd = bc + b0
	goto aA
aB:
	b2 = 1
	m.StepsLeft = b - 1
	ez = Fn2736(m, au, ar, as, b2, at, bd)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b2 {
		cc = au
		cd = as
		ce = at
		cf = 0
		goto m
	}
	l = ez
	goto aC
aD:
	b7 = as
	b8 = at
	b9 = ar
	goto aF
f:
	ax = int32(uint32(b3-12) >> 2)
	be = 127
	eD = base.B2i32(uint32(ax) < uint32(be))
	if uint32(ax) < uint32(be) {
		goto aL
	}
	b4 = be
aM:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = b4<<19 | 1610612736
	b5 = eD
	b6 = ax
	goto aE
aL:
	b4 = ax
	goto aM
aG:
	ca = eB
	goto aH
aI:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bb == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn2737(m, l)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		cc = l
		cd = b7
		ce = b8
		cf = cb
		goto m
	}
	goto aO
aK:
	m.G0 = av + 16
	cg = l
	goto l
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = d
	if e == 0 {
		c = e
		goto a
	}
	if e&3 != 0 {
		c = e
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ch = eT & 8
	if ch != 0 {
		c = e
		goto a
	}
	bf = ch
	goto I
J:
	m.StepsLeft = b - 1
	Fn6705(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eV = m.G1
	if eV == ci {
		s = e
		t = bf
		u = T
		v = S
		x = d
		w = ci
		goto b
	}
	goto K
M:
	ay = T
	goto N
O:
	if ay != 0 {
		dt = G
		ai = h
		bK = ay
		bL = S
		bR = d
		goto ak
	}
	U = k + 8
	cj = 2047
	bg = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & cj
	if bg != cj {
		goto aP
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < az {
		goto aQ
	}
	e0 = base.I32_div_u_s(0-az, int32(3))
	ck = e0 ^ -1
aR:
	if 17-ck <= h {
		c = G
		goto a
	}
	H = az
	y = base.B2i32(base.F64_lt(d, float64(0)) == 0)
	goto P
aP:
	if bg != 0 {
		*(*int32)(unsafe.Add(a, uint32(U))) = bg - 1022
		goto g
	}
	if base.F64_eq(d, float64(0)) == 0 {
		m.StepsLeft = b - 1
		jn = Fn8059(m, base.F64_mul(d, float64(1.8446744073709552e+19)), U)
		a = m.M
		b = m.StepsLeft
		eZ = *(*int32)(unsafe.Add(a, uint32(U)))
		*(*int32)(unsafe.Add(a, uint32(U))) = eZ + -64
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	goto g
aQ:
	ck = int32(uint32(az) >> 2)
	goto aR
Q:
	if y != 0 {
		K = G
		o = h
		bo = H
		goto k
	}
	if 0 < H {
		goto aS
	}
	bh = int32(uint32(0-H) >> 2)
aT:
	cl = base.B2i32(bh <= h)
	if bh <= h {
		K = G
		o = h
		bo = cl
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cm
	e3 = *(*int32)(unsafe.Add(a, _consts[39]))
	aA = cm
	aB = e3
	aC = cl
	goto R
aS:
	e2 = base.I32_div_u_s(H, int32(3))
	bh = e2 ^ -1
	goto aT
S:
	bi = 0
	e5 = m.G1
	if e5 == 2 {
		goto aU
	}
	bj = aA
	aD = aB
	aE = 4
	aF = 20
	cn = bi
	co = bi
aV:
	fg = m.G1
	if fg == 2 {
		goto aW
	}
	bk = bi
aX:
	fn = m.G1
	if fn == 0 {
		goto aY
	}
	aG = bj
	aH = cn
	bm = co
aZ:
	fs = m.G1
	cq = 0
	if base.B2i32(fs == cq)|base.B2i32(bk == cq) != 0 {
		goto a0
	}
	n = aG
a1:
	fv = m.G1
	fw = m.G1
	if fw != 0 {
		goto a2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if n&3 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&31 != 26 {
		goto h
	}
	if aI&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aI & -131078
	cu = aI
	cv = cs
a3:
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	cw = cu
	cx = cv
	cy = base.B2i32(fy&64 == 0)
a4:
	if cy != 0 {
		goto a5
	}
	cz = 1
a6:
	if cz != 0 {
		goto a7
	}
a8:
	fB = m.G1
	if fB == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		s = aA
		t = aB
		u = aC
		v = y
		x = d
		w = 2
		goto b
	}
	f = cF
	goto T
aU:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 24
	e9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	fb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bj = fa
	aD = ff
	aE = fb
	aF = fc
	cn = fd
	co = fe
	goto aV
o:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cE
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = bm
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	cF = 0
	goto n
aW:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bk = fm
	goto aX
aY:
	fo = m.G0
	bl = fo - 16
	m.G0 = bl
	cp = 12
	fp = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+cp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+328)))
	aG = fr
	aH = bl
	bm = bl + cp
	goto aZ
a0:
	cr = 1
	m.StepsLeft = b - 1
	ft = Fn2736(m, aG, aD, aE, cr, aF, bm)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == cr {
		cB = aG
		cC = aE
		cD = aF
		cE = 0
		goto o
	}
	n = ft
	goto a1
a2:
	cw = aE
	cx = aF
	cy = aD
	goto a4
h:
	aJ = int32(uint32(cs-12) >> 2)
	bn = 127
	fx = base.B2i32(uint32(aJ) < uint32(bn))
	if uint32(aJ) < uint32(bn) {
		goto ba
	}
	ct = bn
bb:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ct<<19 | 1610612736
	cu = fx
	cv = aJ
	goto a3
ba:
	ct = aJ
	goto bb
a5:
	cz = fv
	goto a6
a7:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(bk == 1) != 0 {
		goto bc
	}
bd:
	goto a8
bc:
	m.StepsLeft = b - 1
	Fn2737(m, n)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fA = m.G1
	if fA == cA {
		cB = n
		cC = cw
		cD = cx
		cE = cA
		goto o
	}
	goto bd
a9:
	m.G0 = aH + 16
	cF = n
	goto n
U:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		c = f
		goto a
	}
	if f&3 != 0 {
		c = f
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fN = base.B2i32(cG&8 == 0)
	if cG&8 == 0 {
		ah = f
		bI = fN
		bJ = aC
		bQ = d
		goto ah
	}
	c = f
	goto a
V:
	aK = bo
	goto W
X:
	cH = fO
	goto Y
Z:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bB = K
bf:
	hJ = m.G1
	if hJ == 0 {
		c = bB
		goto a
	}
	c6 = bB
	goto aa
be:
	fR = m.G1
	if fR == 2 {
		goto bg
	}
	aL = K
	z = o
	bq = C
bh:
	fZ = m.G1
	if fZ == 2 {
		goto bi
	}
	V = C
bj:
	f6 = m.G1
	cI = 0
	if base.B2i32(f6 == cI)|base.B2i32(V == cI) != 0 {
		goto bk
	}
	W = aL
bl:
	f9 = m.G1
	ga = m.G1
	if ga != 0 {
		goto bm
	}
	cJ = base.B2i32(z+1073741824 < 0)
bn:
	if f9|cJ != 0 {
		goto bo
	}
	cV = 1
	aO = z<<(uint(cV)%32) | cV
bp:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(V == 2) != 0 {
		goto bq
	}
	aP = W
br:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(V == 3) != 0 {
		goto bs
	}
	c4 = aP
bt:
	hy = m.G1
	if hy == 0 {
		c5 = c4
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hI = m.G1
	if hI == 1 {
		s = K
		t = o
		u = aK
		v = y
		x = d
		w = 3
		goto b
	}
	bB = c5
	goto bf
bg:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bp)))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aL = fW
	z = fY
	bq = fX
	goto bh
e:
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = aS
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 4
	hE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bq
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 12
	c5 = 0
	goto p
bi:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	V = f5
	goto bj
bk:
	m.StepsLeft = b - 1
	f7 = Fn5163(m, aL)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		aQ = aL
		aR = z
		aS = 0
		goto e
	}
	W = f7
	goto bl
bm:
	cJ = bq
	goto bn
bo:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(V == 1) != 0 {
		goto bu
	}
	cU = z
bv:
	aO = cU
	goto bp
bu:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bw
	}
	X = z
	cK = br
	cL = br
bx:
	gk = m.G1
	if gk == 2 {
		goto by
	}
	cM = br
bz:
	gs = m.G1
	if gs == 0 {
		goto bA
	}
	aM = cK
	aN = cL
bB:
	gu = m.G1
	cO = 0
	if base.B2i32(gu == cO)|base.B2i32(cM == cO) != 0 {
		goto bC
	}
	A = aM
bD:
	gx = m.G1
	if gx == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cT = 1
	gI = m.G1
	if gI == cT {
		aQ = W
		aR = z
		aS = cT
		goto e
	}
	cU = cS
	goto bv
bw:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 12
	gg = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(bs)))
	gi = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	X = gh
	cK = gi
	cL = gj
	goto bx
bF:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = X
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aN
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 12
	cS = 0
	goto q
by:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cM = gr
	goto bz
bA:
	cN = X >> 31
	gt = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = gt
	aN = cN ^ X - cN
	goto bB
bC:
	bt = 1
	m.StepsLeft = b - 1
	gv = Fn1529(m, aM, bt, bt)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == bt {
		goto bF
	}
	A = gv
	goto bD
bE:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if bu&16384 != 0 {
		goto bG
	}
	gy = *(*int32)(unsafe.Add(a, uint32(A+16)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aN
	cQ = bu
	cR = 1
bH:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = cR
	if X < 0 {
		goto bI
	}
bJ:
	cS = A
	goto q
bG:
	cP = bu&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	cQ = cP
	cR = aN
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ & -8193
	goto bJ
bq:
	m.StepsLeft = b - 1
	gK = Fn5162(m, W, aO, 3123)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aQ = W
		aR = aO
		aS = 2
		goto e
	}
	aP = gK
	goto br
bs:
	bw = 0
	dK = float64(0)
	gN = m.G1
	if gN == 2 {
		goto bK
	}
	p = aP
	cW = bw
	cX = bw
	ak = dK
	R = dK
bL:
	gV = m.G1
	if gV == 2 {
		goto bM
	}
	L = bw
bN:
	g2 = m.G1
	if g2 == 0 {
		goto bO
	}
	bx = cW
	q = cX
bP:
	g3 = m.G1
	if g3 == 0 {
		goto bQ
	}
	Z = bx
bR:
	g7 = m.G1
	c1 = 0
	if base.B2i32(g7 == c1)|base.B2i32(L == c1) != 0 {
		goto bS
	}
	a4 = ak
bT:
	g9 = m.G1
	if g9 == 0 {
		goto bU
	}
	aa = p
bV:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(L == 1) != 0 {
		goto bW
	}
	a5 = R
bX:
	hd = m.G1
	if hd != 0 {
		goto bY
	}
	a6 = base.F64_div(a4, a5)
bZ:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(L == 2) != 0 {
		goto b0
	}
	by = aa
b1:
	hh = m.G1
	if hh == 0 {
		goto b2
	}
	ab = by
	ac = Z
	a7 = a6
	a8 = a5
r:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(L == 3) != 0 {
		goto b3
	}
	bP = a7
b4:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(L == 4) != 0 {
		goto b5
	}
	c3 = ab
b6:
	hn = m.G1
	if hn == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		aQ = aP
		aR = aO
		aS = 3
		goto e
	}
	c4 = bz
	goto bt
bK:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 28
	gR = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(Y)))
	gT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	jo = *(*float64)(unsafe.Add(a, uint32(Y)+20))
	jp = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	p = gS
	cW = gT
	cX = gU
	ak = jp
	R = jo
	goto bL
c:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = af
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*float64)(unsafe.Add(a, uint32(ag)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(ag)+20)) = am
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 28
	bz = 0
	goto i
bM:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	L = g1
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bx = cY & 1
	q = cY
	goto bP
bQ:
	if bx == 0 {
		goto b8
	}
b9:
	i = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if i&1 != 0 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	if i == 0 {
		N = i
		goto d
	}
	if i&2 != 0 {
		N = i
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if g6&31 == 10 {
		ab = p
		ac = i
		a7 = ak
		a8 = R
		goto r
	}
	N = i
d:
	Z = N
	goto bR
b8:
	g4 = base.B2i32(q == 0)
	if q == 0 {
		N = g4
		goto d
	}
	cZ = q & 2
	if cZ != 0 {
		N = cZ
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	g5 = base.B2i32(c0&31 != 10)
	if c0&31 != 10 {
		N = g5
		goto d
	}
	goto b9
bS:
	m.StepsLeft = b - 1
	jq = Fn4392(m, q)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		ad = p
		ae = Z
		al = ak
		am = R
		af = 0
		goto c
	}
	a4 = jq
	goto bT
bU:
	ha = *(*int32)(unsafe.Add(a, uint32(p+16)))
	aa = ha
	goto bV
bW:
	m.StepsLeft = b - 1
	jr = Fn4392(m, aa)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hc = m.G1
	if hc == c2 {
		ad = aa
		ae = Z
		al = a4
		am = R
		af = c2
		goto c
	}
	a5 = jr
	goto bX
bY:
	a6 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	hf = Fn4162(m, a6)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		ad = aa
		ae = Z
		al = a6
		am = a5
		af = 2
		goto c
	}
	by = hf
	goto b1
b2:
	bz = by
	goto i
b3:
	m.StepsLeft = b - 1
	js = Fn4216(m, q, ac)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		ad = ab
		ae = ac
		al = a7
		am = a8
		af = 3
		goto c
	}
	bP = js
	goto b4
b5:
	m.StepsLeft = b - 1
	hl = Fn4162(m, bP)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ad = ab
		ae = ac
		al = bP
		am = a8
		af = 4
		goto c
	}
	c3 = hl
	goto b6
b7:
	bz = c3
	goto i
ab:
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c7
	hL = *(*int32)(unsafe.Add(a, _consts[39]))
	aT = c7
	aU = hL
	goto ac
ad:
	bC = 0
	hN = m.G1
	if hN == 2 {
		goto ca
	}
	bD = aT
	aV = aU
	aW = 4
	aX = 20
	c8 = bC
	c9 = bC
cb:
	hY = m.G1
	if hY == 2 {
		goto cc
	}
	bE = bC
cd:
	h5 = m.G1
	if h5 == 0 {
		goto ce
	}
	aY = bD
	aZ = c8
	bG = c9
cf:
	ia = m.G1
	db = 0
	if base.B2i32(ia == db)|base.B2i32(bE == db) != 0 {
		goto cg
	}
	r = aY
ch:
	id = m.G1
	ie = m.G1
	if ie != 0 {
		goto ci
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if r&3 != 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a0&31 != 26 {
		goto j
	}
	if a0&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 & -131078
	df = a0
	dg = dd
cj:
	ih = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	dh = df
	di = dg
	dj = base.B2i32(ih&64 == 0)
ck:
	if dj != 0 {
		goto cl
	}
	dk = 1
cm:
	if dk != 0 {
		goto cn
	}
co:
	ik = m.G1
	if ik == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iu = m.G1
	if iu == 1 {
		s = aT
		t = o
		u = aU
		v = y
		x = d
		w = 4
		goto b
	}
	j = dq
	goto ae
ca:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 24
	hR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(O)))
	hT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(O)+16))
	hW = *(*int32)(unsafe.Add(a, uint32(O)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bD = hS
	aV = hX
	aW = hT
	aX = hU
	c8 = hV
	c9 = hW
	goto cb
t:
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(im))) = dp
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 4
	iq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dm
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bG
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 24
	dq = 0
	goto s
cc:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	bE = h4
	goto cd
ce:
	h6 = m.G0
	bF = h6 - 16
	m.G0 = bF
	da = 12
	h7 = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+da)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8+328)))
	aY = h9
	aZ = bF
	bG = bF + da
	goto cf
cg:
	dc = 1
	m.StepsLeft = b - 1
	ib = Fn2736(m, aY, aV, aW, dc, aX, bG)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == dc {
		dm = aY
		dn = aW
		do = aX
		dp = 0
		goto t
	}
	r = ib
	goto ch
ci:
	dh = aW
	di = aX
	dj = aV
	goto ck
j:
	a1 = int32(uint32(dd-12) >> 2)
	bH = 127
	ig = base.B2i32(uint32(a1) < uint32(bH))
	if uint32(a1) < uint32(bH) {
		goto cq
	}
	de = bH
cr:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = de<<19 | 1610612736
	df = ig
	dg = a1
	goto cj
cq:
	de = a1
	goto cr
cl:
	dk = id
	goto cm
cn:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(bE == 1) != 0 {
		goto cs
	}
ct:
	goto co
cs:
	m.StepsLeft = b - 1
	Fn2737(m, r)
	a = m.M
	b = m.StepsLeft
	dl = 1
	ij = m.G1
	if ij == dl {
		dm = r
		dn = dh
		do = di
		dp = dl
		goto t
	}
	goto ct
cp:
	m.G0 = aZ + 16
	dq = r
	goto s
af:
	m.StepsLeft = b - 1
	dL = Fn8069(m, float64(10), base.F64_convert_i32_u(o))
	a = m.M
	b = m.StepsLeft
	dM = base.F64_div(base.F64_ceil(base.F64_mul(dL, d)), dL)
	*(*float64)(unsafe.Add(a, uint32(j+12))) = dM
	if j == 0 {
		c = j
		goto a
	}
	if j&3 != 0 {
		c = j
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	dr = iw & 8
	if dr != 0 {
		c = j
		goto a
	}
	ds = dr
	dN = dM
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn6705(m, ah)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		s = ah
		t = bI
		u = bJ
		v = y
		x = bQ
		w = 5
		goto b
	}
	goto aj
al:
	dO = base.F64_ceil(bR)
	a2 = base.B2i32(base.F64_lt(dO, float64(1.073741824e+09)) == 0)
	B = dO
	goto am
an:
	if a2 != 0 {
		dv = a2
		goto u
	}
	iC = base.B2i32(base.F64_ge(B, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(B, float64(-1.073741824e+09)) == 0 {
		dv = iC
		goto u
	}
	du = 1
	aj = base.I32_trunc_sat_f64_s(B)<<(uint(du)%32) | du
	goto ar
u:
	bM = dv
	goto ao
ap:
	dw = 0
	iE = m.G1
	if iE == 2 {
		goto cu
	}
	bS = B
	bN = dw
cv:
	iK = m.G1
	if iK == 2 {
		goto cw
	}
	bO = dw
cx:
	iR = m.G1
	dy = 0
	if base.B2i32(iR == dy)|base.B2i32(bO == dy) != 0 {
		goto cy
	}
	a3 = bN
cz:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(bO == 1) != 0 {
		goto cA
	}
	dA = a3
cB:
	iX = m.G1
	if iX == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i7 = m.G1
	if i7 == 1 {
		s = bM
		t = ai
		u = bK
		v = bL
		x = B
		w = 6
		goto b
	}
	dF = dE
	goto aq
cu:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 12
	iI = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(iI)))
	jt = *(*float64)(unsafe.Add(a, uint32(dx)))
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	bS = jt
	bN = iJ
	goto cv
w:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dC
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*float64)(unsafe.Add(a, uint32(dD))) = bS
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dB
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	dE = 0
	goto v
cw:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	bO = iQ
	goto cx
cy:
	m.StepsLeft = b - 1
	iS = Fn1574(m, bS)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		dB = bN
		dC = 0
		goto w
	}
	a3 = iS
	goto cz
cA:
	m.StepsLeft = b - 1
	iV = Fn1544(m, a3)
	a = m.M
	b = m.StepsLeft
	dz = 1
	iW = m.G1
	if iW == dz {
		dB = a3
		dC = dz
		goto w
	}
	dA = iV
	goto cB
cC:
	dE = dA
	goto v
as:
	m.StepsLeft = b - 1
	ja = Fn4189(m, aj, ai)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		s = aj
		t = ai
		u = bK
		v = bL
		x = B
		w = 7
		goto b
	}
	dH = ja
	goto at
au:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn4189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, dX, dY, dZ, d0, d1, Q, d2, d3, d4, d5, c, t, bi, ci, d6 int32
	var d7, d8, d9, ea, eb, ec, d, ed, k, ee, ef, cj, ao, ck, R, bj int32
	var eg, cl, eh, ei, bk, ej, ap, cm, ek, cn, S, bl, el, em, co, en int32
	var bm, eo, bn, bo, ep, eq, er, bp, es, aq, cp, et, cq, ar, bq, eu int32
	var ev, ew, br, ex, cr, cs, ct, T, ey, as, ez, at, bs, U, cu, cv int32
	var eA, bt, eB, bu, au, cw, cx, cy, av, bv, bw, bx, eC, by, eD, eE int32
	var eF, eG, eH, bz, eI, eJ, eK, V, cz, cA, eL, eM, eN, eO, eP, eQ int32
	var eR, cB, eS, cC, eT, aw, ax, eU, cD, bA, eV, eW, x, eX, bB, cE int32
	var eY, cF, cG, eZ, e0, e1, e2, e3, e4, bC, e5, e6, e7, cH, e8, bD int32
	var e9, F, cI, G, bE, fa, fb, bF, cJ, cK, bG, cL, cM, bH, W, ay int32
	var fc, bI, fd, fe, ff, fg, fh, bJ, fi, fj, fk, X, cN, cO, fl, fm int32
	var fn, fo, fp, fq, fr, cP, fs, cQ, ft, az, aA, fu, cR, bK, fv, fw int32
	var y, fx, bL, cS, fy, cT, cU, fz, fA, fB, fC, fD, fE, bM, fF, fG int32
	var fH, cV, fI, bN, fJ, aB, Y, Z, aa, fK, fL, aC, fM, fN, fO, H int32
	var bO, z, aD, fP, aE, fQ, aF, cW, cX, cY, fR, aG, bP, bQ, fS, fT int32
	var fU, ab, bR, bS, fV, bT, aH, aI, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var aJ, f4, f5, f6, f7, f8, f9, ga, bU, gb, cZ, gc, gd, I, ge, gf int32
	var gg, gh, c0, gi, c1, gj, c2, c3, gk, gl, gm, gn, gp, c4, gq, gr int32
	var gs, gt, gu, c5, gv, bV, gw, J, aK, K, bW, gx, aL, gy, bX, gz int32
	var gA, gB, gC, gD, aM, gE, gF, gG, gH, L, A, c6, c7, gI, gJ, gK int32
	var gL, gM, gN, gO, ac, gP, gQ, c8, n, aN, gR, c9, gS, da, gT, gU int32
	var bY, gV, p, gW, ad, gX, gY, gZ, g0, db, g1, bZ, g2, ae, g3, aO int32
	var aP, g4, g5, g6, g7, g8, aQ, g9, dc, ha, hb, dd, b0, hc, aR, aS int32
	var aT, aU, hd, he, hf, hg, hh, hi, aV, hj, hk, hl, de, hm, aW, hn int32
	var b1, ho, hp, hq, hr, hs, aX, ht, hu, hv, hw, N, B, df, dg, hx int32
	var hy, hz, hA, hB, hC, hD, af, hE, hF, dh, o, aY, hG, di, hH, dj int32
	var hI, hJ, b2, hK, q, hL, ag, hM, hN, hO, hP, dk, hQ, b3, hR, ah int32
	var hS, aZ, a0, hT, hU, hV, hW, hX, a1, hY, dl, hZ, h0, dm, b4, h1 int32
	var a2, a3, a4, a5, h2, h3, h4, h5, h6, h7, a6, h8, h9, ia, dn, ib int32
	var do, l, a7, r, s, ic, dp, id, ai, dq, ie, ig, ih, b5, ii, dr int32
	var ij, a8, ik, b6, il, im, in, io, ip, iq, ds, ir, is, a9, b7, it int32
	var iu, iv, iw, ix, iy, iz, iA, dt, iB, iC, du, iD, iE, iF, iG, iH int32
	var iI, iJ, dv, iK, iL, iM, dw, iN, dx, u, iO, iP, iQ, O, iR, ba int32
	var iS, dy, dz, dA, dB, dC, b8, bb, iT, b9, iU, iV, iW, iX, iY, ca int32
	var iZ, i0, i1, aj, dD, dE, i2, i3, i4, i5, i6, i7, i8, dF, i9, dG int32
	var ja, bc, bd, jb, dH, cb, jc, jd, C, je, cc, dI, jf, dJ, dK, jg int32
	var jh, ji, jj, jk, jl, cd, jm, jn, jo, dL, jp, ce, jq, dM, be, jr int32
	var js, jt, ju, jv, jw, jx, jy, bf, jz, jA, jB, jC, jD, jE, jF, cf int32
	var jG, dN, jH, jI, P, jJ, jK, jL, jM, dO, jN, dP, jO, dQ, dR, jP int32
	var jQ, jR, jS, jT, dS, jU, jV, jW, jX, jY, dT, jZ, dU, cg, j0, e int32
	var f, g, h, i, j1, j2, j3, j4, j5, j6, ak, j7, j8, j9 int32
	var ka, v, dV, bg, ch, dW, al, D, am, E, an, w, j float64
	_ = eA
	bh = 0
	dX = m.G1
	if dX == 2 {
		goto x
	}
	c = l0
	t = l1
	bi = bh
	ci = bh
	v = float64(0)
y:
	d6 = m.G1
	if d6 == 2 {
		goto z
	}
	d = bh
A:
	ed = m.G1
	if ed != 0 {
		goto B
	}
	k = c & 1
C:
	ee = m.G1
	if ee == 0 {
		goto D
	}
	R = t
	bj = bi
E:
	eg = m.G1
	cl = 0
	if base.B2i32(eg == cl)|base.B2i32(d == cl) != 0 {
		goto F
	}
	bk = bj
G:
	ej = m.G1
	if ej == 0 {
		H = c
		bO = R
		z = bk
		aD = k
		E = v
		goto i
	}
	ap = R
	cm = bk
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	S = ap
	bl = cm
	bg = v
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 1) != 0 {
		goto K
	}
	bm = bl
L:
	eo = m.G1
	if eo == 0 {
		ct = S
		T = bm
		D = bg
		goto M
	}
	bn = S
	bo = bm
	ch = bg
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	bp = bo
P:
	es = m.G1
	if es != 0 {
		goto Q
	}
	dW = base.F64_convert_i32_s(bp)
R:
	aq = bn
	cp = bp
	al = dW
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	ar = aq
	bq = cp
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	br = bq
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	cs = ar
Y:
	ct = cs
	T = br
	D = al
M:
	ey = m.G1
	if ey != 0 {
		goto Z
	}
	as = base.B2i32(T&1 == 0)
aa:
	ez = m.G1
	if ez == 0 {
		goto ab
	}
	av = c
	bv = as
	bw = T
	bx = k
ac:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(d == 4) != 0 {
		goto ad
	}
	bD = av
ae:
	e9 = m.G1
	if e9 == 0 {
		goto af
	}
	F = bD
	cI = bv
	G = bw
	bE = bx
ag:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	bH = F
	W = cI
	ay = bE
ai:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto aj
	}
	bN = bH
ak:
	fJ = m.G1
	if fJ == 0 {
		l = bN
		a7 = W
		r = G
		s = ay
		w = D
		goto e
	}
	aB = bN
	Y = W
	Z = G
	aa = ay
	am = D
f:
	fK = m.G1
	if fK == 0 {
		goto al
	}
	aC = aB
am:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
ao:
	fO = m.G1
	if fO == 0 {
		goto ap
	}
	H = aC
	bO = Y
	z = Z
	aD = aa
	E = am
i:
	fP = m.G1
	if fP != 0 {
		goto aq
	}
	aE = H & 2
ar:
	fQ = m.G1
	if fQ == 0 {
		goto as
	}
	aG = H
	bP = aE
	bQ = aD
at:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 7) != 0 {
		goto au
	}
av:
	fU = m.G1
	if fU == 0 {
		goto aw
	}
	ab = aG
	bR = bP
	bS = bQ
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	aH = bR
	aI = bS
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 8) != 0 {
		goto aA
	}
	bV = ab
aB:
	gw = m.G1
	if gw == 0 {
		l = bV
		a7 = aH
		r = z
		s = aI
		w = E
		goto e
	}
	J = bV
	aK = aH
	K = z
	bW = aI
	an = E
j:
	gx = m.G1
	if gx != 0 {
		goto aC
	}
	aL = 0
aD:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	aW = aK
aF:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 10) != 0 {
		goto aG
	}
	do = J
aH:
	l = do
	a7 = aW
	r = K
	s = aL
	w = an
e:
	ic = m.G1
	dp = 1
	id = m.G1
	if id != 0 {
		goto aI
	}
	ai = base.B2i32(l&dp == 0)
aJ:
	if ai != 0 {
		goto aK
	}
	dq = dp
aL:
	if dq != 0 {
		goto aM
	}
	dr = ai
aN:
	ij = m.G1
	if ij == 0 {
		goto aO
	}
	b6 = dr
aP:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 12) != 0 {
		goto aQ
	}
	dx = b6
aR:
	u = dx
b:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(d == 13) != 0 {
		goto aS
	}
	O = r
aT:
	iR = m.G1
	if iR == 0 {
		goto aU
	}
	ba = l
aV:
	iS = m.G1
	if iS == 0 {
		goto aW
	}
	b8 = ba
	bb = O
aX:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(d == 14) != 0 {
		goto aY
	}
	ce = b8
aZ:
	jq = m.G1
	if jq == 0 {
		goto a0
	}
	dM = ce
	be = bb
a1:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
	dU = be
a3:
	cg = dU
k:
	j0 = m.G1
	if j0 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ka = *(*float64)(unsafe.Add(a, uint32(Q)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = d2
	t = d5
	bi = d3
	ci = d4
	v = ka
	goto y
a:
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = i
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 4
	j6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = h
	*(*float64)(unsafe.Add(a, uint32(ak)+16)) = j
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 + 24
	m.StepsLeft = b
	return 0
z:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	d = ec
	goto A
B:
	k = ci
	goto C
D:
	if k != 0 {
		ap = t
		cm = bi
		goto H
	}
	ef = base.B2i32(c == 0)
	if c == 0 {
		aB = c
		Y = t
		Z = ef
		aa = k
		am = v
		goto f
	}
	cj = c & 2
	if cj != 0 {
		aB = c
		Y = t
		Z = cj
		aa = k
		am = v
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 != 10 {
		aB = c
		Y = t
		Z = ao
		aa = k
		am = v
		goto f
	}
	ck = base.B2i32(ao&8192 == 0)
	if ao&8192 == 0 {
		bn = t
		bo = ck
		ch = v
		goto N
	}
	R = 0 - t
	bj = ck
	goto E
F:
	m.StepsLeft = b - 1
	eh = Fn4183(m, 10, R)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = R
		g = bj
		h = k
		j = v
		i = 0
		goto a
	}
	bk = eh
	goto G
I:
	dV = float64(4)
	cn = base.B2i32(c < 2)
	if c < 2 {
		aq = ap
		cp = cn
		al = dV
		goto S
	}
	S = 0 - ap
	bl = cn
	bg = dV
	goto J
K:
	m.StepsLeft = b - 1
	em = Fn4183(m, 10, S)
	a = m.M
	b = m.StepsLeft
	co = 1
	en = m.G1
	if en == co {
		e = c
		f = S
		g = bl
		h = k
		j = bg
		i = co
		goto a
	}
	bm = em
	goto L
O:
	m.StepsLeft = b - 1
	eq = Fn1616(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		e = c
		f = bn
		g = bo
		h = k
		j = ch
		i = 2
		goto a
	}
	bp = eq
	goto P
Q:
	dW = ch
	goto R
T:
	cq = 1
	if base.F64_lt(al, base.F64_add(base.F64_mul(base.F64_convert_i32_s(aq), float64(-0.415241)), float64(-0.125))) != 0 {
		cg = cq
		goto k
	}
	ar = 0 - aq
	bq = cq
	goto U
V:
	m.StepsLeft = b - 1
	ev = Fn4183(m, 10, ar)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = c
		f = ar
		g = bq
		h = k
		j = al
		i = 3
		goto a
	}
	br = ev
	goto W
X:
	cr = base.B2i32(k == 0)
	if k == 0 {
		H = c
		bO = cr
		z = br
		aD = k
		E = al
		goto i
	}
	cs = cr
	goto Y
Z:
	as = ct
	goto aa
ab:
	if as != 0 {
		F = c
		cI = as
		G = T
		bE = k
		goto ag
	}
	at = 0
	bs = 1
	U = c >> (uint(bs) % 32)
	cu = T >> (uint(bs) % 32)
	cv = cu + U - bs
	eA = base.B2i32(U < at)
	if U < at {
		goto a5
	}
	bt = cv
a6:
	eB = base.I32_rem_s(bt, cu)
	bu = bt - eB
	if U < at {
		goto a7
	}
	au = bu
a8:
	cw = 0
	cx = base.B2i32(au+1073741824 < cw)
	if cx == cw {
		goto a9
	}
	av = au
	bv = cx
	bw = bu
	bx = cv
	goto ac
a5:
	bt = at - U
	goto a6
a7:
	au = 0 - bu
	goto a8
a9:
	cy = 1
	m.StepsLeft = b
	return au<<(uint(cy)%32) | cy
ad:
	by = 0
	eD = m.G1
	if eD == 2 {
		goto ba
	}
	V = av
	cz = by
	cA = by
bb:
	eL = m.G1
	if eL == 2 {
		goto bc
	}
	cB = by
bd:
	eS = m.G1
	if eS == 0 {
		goto be
	}
	aw = cz
	ax = cA
bf:
	eU = m.G1
	cD = 0
	if base.B2i32(eU == cD)|base.B2i32(cB == cD) != 0 {
		goto bg
	}
	x = aw
bh:
	eX = m.G1
	if eX == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
		e = av
		f = bv
		g = bw
		h = bx
		j = D
		i = 4
		goto a
	}
	bD = cH
	goto ae
ba:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bz)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	V = eI
	cz = eJ
	cA = eK
	goto bb
bj:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = V
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = ax
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	cH = 0
	goto l
bc:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	cB = eR
	goto bd
be:
	cC = V >> 31
	eT = *(*int32)(unsafe.Add(a, _consts[13]))
	aw = eT
	ax = cC ^ V - cC
	goto bf
bg:
	bA = 1
	m.StepsLeft = b - 1
	eV = Fn1529(m, aw, bA, bA)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bA {
		goto bj
	}
	x = eV
	goto bh
bi:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB&16384 != 0 {
		goto bk
	}
	eY = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = ax
	cF = bB
	cG = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = cG
	if V < 0 {
		goto bm
	}
bn:
	cH = x
	goto l
bk:
	cE = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	cF = cE
	cG = ax
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(x))) = cF & -8193
	goto bn
af:
	m.StepsLeft = b
	return bD
ah:
	fb = base.B2i32(0 <= F)
	if 0 <= F {
		J = F
		aK = fb
		K = G
		bW = bE
		an = D
		goto j
	}
	bF = 1
	cJ = 0
	cK = F >> (uint(bF) % 32)
	bG = cJ - cK
	cL = base.B2i32(cK == -1073741824)
	if cL != cJ {
		bH = cL
		W = bG
		ay = bF
		goto ai
	}
	cM = 1
	l = bG<<(uint(cM)%32) | cM
	a7 = bG
	r = G
	s = bF
	w = D
	goto e
aj:
	bI = 0
	fd = m.G1
	if fd == 2 {
		goto bo
	}
	X = W
	cN = bI
	cO = bI
bp:
	fl = m.G1
	if fl == 2 {
		goto bq
	}
	cP = bI
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	az = cN
	aA = cO
bt:
	fu = m.G1
	cR = 0
	if base.B2i32(fu == cR)|base.B2i32(cP == cR) != 0 {
		goto bu
	}
	y = az
bv:
	fx = m.G1
	if fx == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fI = m.G1
	if fI == 1 {
		e = bH
		f = W
		g = G
		h = ay
		j = D
		i = 5
		goto a
	}
	bN = cV
	goto ak
bo:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	X = fi
	cN = fj
	cO = fk
	goto bp
bx:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	cV = 0
	goto m
bq:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cP = fr
	goto br
bs:
	cQ = X >> 31
	ft = *(*int32)(unsafe.Add(a, _consts[13]))
	az = ft
	aA = cQ ^ X - cQ
	goto bt
bu:
	bK = 1
	m.StepsLeft = b - 1
	fv = Fn1529(m, az, bK, bK)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bK {
		goto bx
	}
	y = fv
	goto bv
bw:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if bL&16384 != 0 {
		goto by
	}
	fy = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = aA
	cT = bL
	cU = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cU
	if X < 0 {
		goto bA
	}
bB:
	cV = y
	goto m
by:
	cS = bL&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	cT = cS
	cU = aA
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = cT & -8193
	goto bB
al:
	fL = *(*int32)(unsafe.Add(a, _consts[38]))
	aC = fL
	goto am
an:
	m.StepsLeft = b - 1
	Fn2269(m, aC, 16818956, 0)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		e = aC
		f = Y
		g = Z
		h = aa
		j = am
		i = 6
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aE = bO
	goto ar
as:
	if aE == 0 {
		goto bC
	}
	cX = aE
	cY = aD
bD:
	fR = *(*int32)(unsafe.Add(a, _consts[38]))
	aG = fR
	bP = cX
	bQ = cY
	goto at
bC:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	cW = base.B2i32(aF&31 == 10)
	if aF&31 == 10 {
		ab = H
		bR = aF
		bS = cW
		goto ax
	}
	cX = aF
	cY = cW
	goto bD
au:
	m.StepsLeft = b - 1
	Fn2269(m, aG, 16818956, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		e = aG
		f = bP
		g = z
		h = bQ
		j = E
		i = 7
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bT = bR & 8192
	if bT != 0 {
		J = ab
		aK = bT
		K = z
		bW = bS
		an = E
		goto j
	}
	aH = bT
	aI = 1
	goto az
aA:
	fX = m.G1
	if fX == 2 {
		goto bE
	}
	aJ = ab
bF:
	f4 = m.G1
	if f4 == 2 {
		goto bG
	}
	bU = 0
bH:
	gb = m.G1
	cZ = 0
	if base.B2i32(gb == cZ)|base.B2i32(bU == cZ) != 0 {
		goto bI
	}
	I = aJ
bJ:
	ge = m.G1
	if ge == 0 {
		goto bK
	}
bL:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bU == 1) != 0 {
		goto bM
	}
	c1 = I
bN:
	gj = m.G1
	if gj == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gv = m.G1
	if gv == 1 {
		e = ab
		f = aH
		g = z
		h = aI
		j = E
		i = 8
		goto a
	}
	bV = c5
	goto aB
bE:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	aJ = f3
	goto bF
o:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = c3
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	c4 = 4
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = c2
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + c4
	c5 = 0
	goto n
bG:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bU = ga
	goto bH
bI:
	m.StepsLeft = b - 1
	gc = Fn1541(m, aJ)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		c2 = aJ
		c3 = 0
		goto o
	}
	I = gc
	goto bJ
bK:
	gf = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = gf ^ 8192
	goto bL
bM:
	m.StepsLeft = b - 1
	gh = Fn1544(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gi = m.G1
	if gi == c0 {
		c2 = I
		c3 = c0
		goto o
	}
	c1 = gh
	goto bN
bO:
	c5 = c1
	goto n
aC:
	aL = bW
	goto aD
aE:
	bX = 0
	gz = m.G1
	if gz == 2 {
		goto bP
	}
	L = K
	A = 3
	c6 = bX
	c7 = bX
bQ:
	gI = m.G1
	if gI == 2 {
		goto bR
	}
	ac = bX
bS:
	gP = m.G1
	if gP == 0 {
		goto bT
	}
	n = c6
	aN = c7
bU:
	gR = m.G1
	if aN != 0 {
		goto bV
	}
	c9 = 1
bW:
	if c9 != 0 {
		goto bX
	}
	p = L
bY:
	gW = m.G1
	if gW != 0 {
		goto bZ
	}
	ad = base.B2i32(p == 0)
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
b2:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(ac == 1) != 0 {
		goto b3
	}
	bZ = p
b4:
	g2 = m.G1
	if g2 == 0 {
		b0 = bZ
		goto p
	}
	ae = bZ
g:
	g3 = m.G1
	if g3 == 0 {
		goto b5
	}
	aO = ae
	aP = A
b6:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(ac == 2) != 0 {
		goto b7
	}
b8:
	g6 = m.G1
	if g6 == 0 {
		goto b9
	}
	aQ = aO
ca:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(ac == 3) != 0 {
		goto cb
	}
	dd = aQ
cc:
	b0 = dd
p:
	hc = m.G1
	if hc == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hm = m.G1
	if hm == 1 {
		e = J
		f = aK
		g = K
		h = aL
		j = an
		i = 9
		goto a
	}
	aW = de
	goto aF
bP:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	gF = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = gE
	A = gH
	c6 = gF
	c7 = gG
	goto bQ
c:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aU
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aT
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 16
	de = 0
	goto q
bR:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	ac = gO
	goto bS
bT:
	gQ = m.G0
	c8 = gQ - 16
	m.G0 = c8
	n = c8
	aN = base.B2i32(L&1 == 0)
	goto bU
bV:
	c9 = gR
	goto bW
bX:
	gS = m.G1
	da = 0
	if base.B2i32(gS == da)|base.B2i32(ac == da) != 0 {
		goto ce
	}
	bY = L
cf:
	gV = m.G1
	if gV == 0 {
		b0 = bY
		goto p
	}
	p = bY
	goto bY
ce:
	m.StepsLeft = b - 1
	gT = Fn4193(m, L, A)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		aR = L
		aS = A
		aT = aN
		aU = 0
		goto c
	}
	bY = gT
	goto cf
bZ:
	ad = aN
	goto b0
b1:
	if ad != 0 {
		ae = p
		goto g
	}
	if p&2 != 0 {
		ae = p
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(p)))
	if gY&31 != 10 {
		ae = p
		goto g
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	g0 = Fn1589(m, p, A)
	a = m.M
	b = m.StepsLeft
	db = 1
	g1 = m.G1
	if g1 == db {
		aR = p
		aS = A
		aT = ad
		aU = db
		goto c
	}
	bZ = g0
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	aO = n + 12
	aP = n + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn4157(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		aR = aO
		aS = aP
		aT = ad
		aU = 2
		goto c
	}
	goto b8
b9:
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = g8
	goto ca
cb:
	dc = 1
	m.StepsLeft = b - 1
	ha = Fn6899(m, aQ, 45, dc, n)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dc {
		aR = aQ
		aS = aP
		aT = ad
		aU = 3
		goto c
	}
	dd = ha
	goto cc
cd:
	m.G0 = n + 16
	de = b0
	goto q
aG:
	b1 = 0
	ho = m.G1
	if ho == 2 {
		goto cg
	}
	N = J
	B = aW
	df = b1
	dg = b1
ch:
	hx = m.G1
	if hx == 2 {
		goto ci
	}
	af = b1
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	o = df
	aY = dg
cl:
	hG = m.G1
	if aY != 0 {
		goto cm
	}
	di = 1
cn:
	if di != 0 {
		goto co
	}
	q = N
cp:
	hL = m.G1
	if hL != 0 {
		goto cq
	}
	ag = base.B2i32(q == 0)
cr:
	hM = m.G1
	if hM == 0 {
		goto cs
	}
ct:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(af == 1) != 0 {
		goto cu
	}
	b3 = q
cv:
	hR = m.G1
	if hR == 0 {
		b4 = b3
		goto r
	}
	ah = b3
h:
	hS = m.G1
	if hS == 0 {
		goto cw
	}
	aZ = ah
	a0 = B
cx:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(af == 2) != 0 {
		goto cy
	}
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	a1 = aZ
cB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(af == 3) != 0 {
		goto cC
	}
	dm = a1
cD:
	b4 = dm
r:
	h1 = m.G1
	if h1 == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ib = m.G1
	if ib == 1 {
		e = J
		f = aW
		g = K
		h = aL
		j = an
		i = 10
		goto a
	}
	do = dn
	goto aH
cg:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 16
	hs = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	hu = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	N = ht
	B = hw
	df = hu
	dg = hv
	goto ch
d:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = a5
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a4
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	dn = 0
	goto s
ci:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	af = hD
	goto cj
ck:
	hF = m.G0
	dh = hF - 16
	m.G0 = dh
	o = dh
	aY = base.B2i32(N&1 == 0)
	goto cl
cm:
	di = hG
	goto cn
co:
	hH = m.G1
	dj = 0
	if base.B2i32(hH == dj)|base.B2i32(af == dj) != 0 {
		goto cF
	}
	b2 = N
cG:
	hK = m.G1
	if hK == 0 {
		b4 = b2
		goto r
	}
	q = b2
	goto cp
cF:
	m.StepsLeft = b - 1
	hI = Fn4192(m, N, B)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		a2 = N
		a3 = B
		a4 = aY
		a5 = 0
		goto d
	}
	b2 = hI
	goto cG
cq:
	ag = aY
	goto cr
cs:
	if ag != 0 {
		ah = q
		goto h
	}
	if q&2 != 0 {
		ah = q
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)))
	if hN&31 != 10 {
		ah = q
		goto h
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn1584(m, q, B)
	a = m.M
	b = m.StepsLeft
	dk = 1
	hQ = m.G1
	if hQ == dk {
		a2 = q
		a3 = B
		a4 = ag
		a5 = dk
		goto d
	}
	b3 = hP
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	aZ = o + 12
	a0 = o + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4157(m, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		a2 = aZ
		a3 = a0
		a4 = ag
		a5 = 2
		goto d
	}
	goto cz
cA:
	hW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = hX
	goto cB
cC:
	dl = 1
	m.StepsLeft = b - 1
	hZ = Fn6899(m, a1, 43, dl, o)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == dl {
		a2 = a1
		a3 = a0
		a4 = ag
		a5 = 3
		goto d
	}
	dm = hZ
	goto cD
cE:
	m.G0 = o + 16
	dn = b4
	goto s
aI:
	ai = a7
	goto aJ
aK:
	dq = ic
	goto aL
aM:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(d == 11) != 0 {
		goto cH
	}
	b5 = ai
cI:
	ii = m.G1
	if ii == 0 {
		u = b5
		goto b
	}
	dr = b5
	goto aN
cH:
	m.StepsLeft = b - 1
	ig = Fn4186(m, l, r, 47)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		e = l
		f = ai
		g = r
		h = s
		j = w
		i = 11
		goto a
	}
	b5 = ig
	goto cI
aO:
	a8 = 2
	if l == 0 {
		u = a8
		goto b
	}
	if l&2 != 0 {
		u = a8
		goto b
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)))
	if ik&31 != 10 {
		u = a8
		goto b
	}
	b6 = a8
	goto aP
aQ:
	im = m.G1
	if im == 2 {
		goto cJ
	}
	a9 = l
	b7 = r
cK:
	it = m.G1
	iu = m.G1
	if iu == 2 {
		goto cL
	}
	dt = 0
cM:
	if base.B2i32(it == 0)|base.B2i32(dt == 0) != 0 {
		goto cN
	}
	du = a9
cO:
	iD = m.G1
	if iD == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iN = m.G1
	if iN == 1 {
		e = l
		f = b6
		g = r
		h = s
		j = w
		i = 12
		goto a
	}
	dx = dw
	goto aR
cJ:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 8
	iq = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(ds)))
	is = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	a9 = ir
	b7 = is
	goto cK
cQ:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = 0
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = a9
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = b7
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 8
	dw = 0
	goto t
cL:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dt = iA
	goto cM
cN:
	m.StepsLeft = b - 1
	iB = Fn1594(m, a9, b7, 47)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		goto cQ
	}
	du = iB
	goto cO
cP:
	dw = du
	goto t
aS:
	m.StepsLeft = b - 1
	iP = Fn4187(m, u, r)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		e = l
		f = u
		g = r
		h = s
		j = w
		i = 13
		goto a
	}
	O = iP
	goto aT
aU:
	if s == 0 {
		cg = O
		goto k
	}
	ba = base.B2i32(O&1 == 0)
	goto aV
aW:
	if ba != 0 {
		dM = ba
		be = O
		goto a1
	}
	dy = 0
	dz = O >> 1
	dA = dy - dz
	dB = base.B2i32(dz == -1073741824)
	if dB != dy {
		b8 = dB
		bb = dA
		goto aX
	}
	dC = 1
	m.StepsLeft = b
	return dA<<(uint(dC)%32) | dC
aY:
	b9 = 0
	iU = m.G1
	if iU == 2 {
		goto cR
	}
	aj = bb
	dD = b9
	dE = b9
cS:
	i2 = m.G1
	if i2 == 2 {
		goto cT
	}
	dF = b9
cU:
	i9 = m.G1
	if i9 == 0 {
		goto cV
	}
	bc = dD
	bd = dE
cW:
	jb = m.G1
	dH = 0
	if base.B2i32(jb == dH)|base.B2i32(dF == dH) != 0 {
		goto cX
	}
	C = bc
cY:
	je = m.G1
	if je == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		e = b8
		f = u
		g = bb
		h = s
		j = w
		i = 14
		goto a
	}
	ce = dL
	goto aZ
cR:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 12
	iY = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	i0 = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	aj = iZ
	dD = i0
	dE = i1
	goto cS
c0:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = 0
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aj
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = bd
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	dL = 0
	goto u
cT:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	dF = i8
	goto cU
cV:
	dG = aj >> 31
	ja = *(*int32)(unsafe.Add(a, _consts[13]))
	bc = ja
	bd = dG ^ aj - dG
	goto cW
cX:
	cb = 1
	m.StepsLeft = b - 1
	jc = Fn1529(m, bc, cb, cb)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == cb {
		goto c0
	}
	C = jc
	goto cY
cZ:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if cc&16384 != 0 {
		goto c1
	}
	jf = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = bd
	dJ = cc
	dK = 1
c2:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dK
	if aj < 0 {
		goto c3
	}
c4:
	dL = C
	goto u
c1:
	dI = cc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	dJ = dI
	dK = bd
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ & -8193
	goto c4
a0:
	m.StepsLeft = b
	return ce
a2:
	js = m.G1
	if js == 2 {
		goto c5
	}
	bf = be
c6:
	jz = m.G1
	if jz == 2 {
		goto c7
	}
	cf = 0
c8:
	jG = m.G1
	dN = 0
	if base.B2i32(jG == dN)|base.B2i32(cf == dN) != 0 {
		goto c9
	}
	P = bf
da:
	jJ = m.G1
	if jJ == 0 {
		goto db
	}
dc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(cf == 1) != 0 {
		goto dd
	}
	dP = P
de:
	jO = m.G1
	if jO == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jZ = m.G1
	if jZ == 1 {
		e = dM
		f = u
		g = be
		h = s
		j = w
		i = 15
		goto a
	}
	dU = dT
	goto a3
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	bf = jy
	goto c6
w:
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = dR
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT + dS
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = dQ
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + dS
	dT = 0
	goto v
c7:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	cf = jF
	goto c8
c9:
	m.StepsLeft = b - 1
	jH = Fn1541(m, bf)
	a = m.M
	b = m.StepsLeft
	jI = m.G1
	if jI == 1 {
		dQ = bf
		dR = 0
		goto w
	}
	P = jH
	goto da
db:
	jK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = jK ^ 8192
	goto dc
dd:
	m.StepsLeft = b - 1
	jM = Fn1544(m, P)
	a = m.M
	b = m.StepsLeft
	dO = 1
	jN = m.G1
	if jN == dO {
		dQ = P
		dR = dO
		goto w
	}
	dP = jM
	goto de
df:
	dT = dP
	goto v
a4:
	m.StepsLeft = b
	return cg
}
func Fn4222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a6, d9, ea, eb, ec, ed, L, ee, ef, eg, eh, C, z, b0, b1, ei int32
	var ej, ek, el, em, en, eo, f, ep, eq, b2, am, d, er, V, es, b3 int32
	var b4, W, p, an, et, b5, ao, eu, b6, a7, ev, ew, ex, ey, ez, a8 int32
	var eA, eB, eC, X, b7, b8, eD, eE, eF, eG, eH, eI, eJ, b9, eK, ca int32
	var eL, ap, aq, eM, cb, a9, eN, eO, D, eP, ba, cc, eQ, cd, ce, eR int32
	var eS, eT, eU, eV, eW, bb, eX, eY, eZ, cf, e0, Y, e1, cg, e2, e3 int32
	var e4, e5, e6, ch, e7, e8, ar, ci, e9, fa, fb, fc, fd, fe, ff, cj int32
	var fg, fh, as, at, fi, ck, fj, fk, cl, fl, fm, fn, fo, fp, fq, fr int32
	var cm, fs, ft, fu, cn, co, fv, bc, fw, Z, bd, fx, au, aa, be, av int32
	var aw, ab, ac, bf, fy, cp, fz, fA, fB, fC, fD, cq, fE, fF, ax, cr int32
	var fG, fH, fI, fJ, fK, fL, fM, cs, fN, fO, ay, az, fP, ct, fQ, fR int32
	var cu, fS, fT, fU, fV, fW, fX, fY, cv, fZ, f0, f1, cw, f2, bg, f3 int32
	var E, h, cx, f4, aA, f5, cy, f6, F, f7, aB, f8, bh, f9, ga, gb int32
	var gc, gd, bi, ge, gf, gg, ad, cz, cA, gh, gi, gj, gk, gl, gm, gn int32
	var cB, gp, cC, gq, aC, aD, gr, cD, bj, gs, gt, G, gu, bk, cE, gv int32
	var cF, cG, gw, gx, gy, gz, gA, gB, bl, gC, gD, gE, cH, gF, ae, gG int32
	var gH, gI, bm, gJ, aE, H, gK, bn, cI, cJ, bo, cK, cL, cM, cN, bp int32
	var aF, cO, cP, cQ, bq, aG, cR, cS, br, cT, cU, aH, cV, cW, cX, cY int32
	var aI, bs, gL, gM, cZ, c0, bt, gN, c1, gO, gP, gQ, gR, gS, c2, gT int32
	var bu, gU, gV, gW, gX, gY, gZ, g0, bv, g1, c3, g2, g3, aJ, g4, g5 int32
	var c4, g6, c5, g7, c6, c7, g8, g9, ha, hb, hc, hd, c8, he, hf, hg int32
	var c9, hh, da, bw, hi, db, hj, aK, aL, hk, bx, hl, hm, hn, ho, hp int32
	var N, hq, hr, hs, ht, hu, hv, by, aM, aN, aO, dc, dd, hw, hx, hy int32
	var hz, hA, hB, hC, bz, hD, hE, bA, de, hF, hG, hH, aP, aQ, bB, hI int32
	var df, dg, hJ, hK, A, hL, hM, dh, aR, aS, bC, hN, di, dj, dk, hO int32
	var dl, dm, dn, do, hP, dp, hQ, hR, dq, dr, ds, dt, hS, hT, hU, hV int32
	var hW, hX, O, hY, hZ, h0, du, h1, r, h2, aT, h3, dv, h4, bD, bE int32
	var h5, h6, aU, h7, h8, af, ag, h9, dw, ia, ib, ic, id, ie, dx, ig int32
	var ih, aV, dy, ii, ij, ik, il, im, in, io, dz, ip, iq, aW, aX, ir int32
	var dA, is, it, dB, iu, iv, iw, ix, iy, iz, iA, dC, iB, iC, iD, dD int32
	var iE, bF, iF, ah, ai, P, iG, aY, Q, iH, iI, iJ, iK, iL, aj, iM int32
	var dE, iN, iO, bG, iP, s, I, dF, iQ, aZ, iR, bH, iS, iT, iU, dG int32
	var u, v, t, iV, bI, bJ, bK, iW, dH, iX, iY, iZ, i0, i1, i2, i3 int32
	var dI, i4, i5, i6, i7, i8, i9, ja, dJ, jb, jc, bL, jd, dK, dL, je int32
	var jf, jg, jh, ji, jj, jk, dM, jl, jm, jn, jo, jp, jq, jr, i, j int32
	var k, l, js, jt, ju, jv, jw, jx, R, jy, jz, jA int32
	var dN, jB, jC, c, e, g, w, dO, dP, ak, dQ, a0, a1, a2, a3, dR float64
	var a4, dS, dT, bM, dU, dV, bN, dW, q, B, jD, bO, J, K, S, T float64
	var x, y, bP, bQ, n, o float64
	var al, bR, U, dX, dY, dZ, d0, bS, d1, d2, d3, bT, bU, bV, d4, d5 int64
	var bW, bX, a5, bY, d6, bZ, d7, d8 int64
	a6 = 0
	dN = float64(0)
	d9 = m.G1
	if d9 == 2 {
		goto x
	}
	C = l0
	z = l1
	b0 = a6
	b1 = a6
	c = dN
	e = dN
y:
	ei = m.G1
	if ei == 2 {
		goto z
	}
	f = a6
A:
	ep = m.G1
	if ep == 0 {
		goto B
	}
	am = b0
	d = b1
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	V = am
E:
	es = m.G1
	if es == 0 {
		goto F
	}
	W = C
	p = z
	an = V
G:
	et = m.G1
	if et == 0 {
		goto H
	}
	ao = an
I:
	eu = m.G1
	b6 = 0
	if base.B2i32(eu == b6)|base.B2i32(f == b6) != 0 {
		goto J
	}
	Y = W
K:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
	bc = ao
M:
	fw = m.G1
	if fw == 0 {
		u = Y
		v = p
		t = bc
		x = c
		y = e
		goto b
	}
	Z = Y
	bd = bc
g:
	fx = m.G1
	if fx == 0 {
		goto N
	}
	ab = Z
	ac = p
	bf = bd
O:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
	bg = bf
Q:
	f3 = m.G1
	if f3 == 0 {
		u = ab
		v = ac
		t = bg
		x = c
		y = e
		goto b
	}
	E = ab
	h = ac
	cx = bg
R:
	f4 = m.G1
	if f4 != 0 {
		goto S
	}
	aA = base.B2i32(h == 0)
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	F = aA
V:
	f7 = m.G1
	if f7 == 0 {
		goto W
	}
	aB = E
X:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 3) != 0 {
		goto Y
	}
	ae = aB
Z:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	bm = F
ab:
	gJ = m.G1
	if gJ == 0 {
		u = ae
		v = h
		t = bm
		x = c
		y = e
		goto b
	}
	aE = ae
	H = bm
ac:
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aI = aE
	bs = h
	q = c
	B = e
ae:
	gL = m.G1
	if gL == 0 {
		goto af
	}
	bt = aI
ag:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(f == 5) != 0 {
		goto ah
	}
	da = bt
ai:
	bw = da
aj:
	hi = m.G1
	if hi == 0 {
		goto ak
	}
	aK = bw
	aL = bs
al:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(f == 6) != 0 {
		goto am
	}
	r = aK
an:
	h2 = m.G1
	if h2 == 0 {
		goto ao
	}
	aT = aL
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bE = aT
ar:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	aU = bE
d:
	h7 = m.G1
	if h7 == 0 {
		goto au
	}
	af = r
	ag = aU
av:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(f == 8) != 0 {
		goto aw
	}
	bF = H
ax:
	iF = m.G1
	if iF == 0 {
		u = af
		v = ag
		t = bF
		x = q
		y = B
		goto b
	}
	ah = af
	ai = ag
	P = bF
	J = q
	K = B
e:
	iG = m.G1
	if iG == 0 {
		goto ay
	}
	aY = ah
	Q = ai
az:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	iJ = m.G1
	if iJ == 0 {
		goto aC
	}
	aj = aY
aD:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(f == 10) != 0 {
		goto aE
	}
	bG = P
aF:
	iP = m.G1
	if iP == 0 {
		u = aj
		v = Q
		t = bG
		x = J
		y = K
		goto b
	}
	s = aj
	I = Q
	dF = bG
	S = J
	T = K
aG:
	iQ = m.G1
	if iQ == 0 {
		goto aH
	}
	bH = dF
aI:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
	dG = bH
aK:
	u = s
	v = I
	t = dG
	x = S
	y = T
b:
	iV = m.G1
	if iV == 0 {
		goto aL
	}
	bI = u
	bJ = v
	bK = t
	bP = x
	bQ = y
h:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	jr = m.G1
	if jr == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 32
	ed = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jB = *(*float64)(unsafe.Add(a, uint32(L)+16))
	jC = *(*float64)(unsafe.Add(a, uint32(L)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	C = ee
	z = eh
	b0 = ef
	b1 = eg
	c = jB
	e = jC
	goto y
a:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = l
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(R)+16)) = n
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = o
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 32
	m.StepsLeft = b
	return 0
z:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	f = eo
	goto A
B:
	eq = m.G0
	b2 = eq - 16
	m.G0 = b2
	am = base.B2i32(C&1 == 0)
	d = b2
	goto C
D:
	if am != 0 {
		s = C
		I = z
		dF = am
		S = c
		T = e
		goto aG
	}
	V = base.B2i32(z&1 == 0)
	goto E
F:
	if V != 0 {
		E = C
		h = z
		cx = V
		goto R
	}
	if z == 1 {
		bI = C
		bJ = z
		bK = V
		bP = c
		bQ = e
		goto h
	}
	b3 = 1
	b4 = C >> (uint(b3) % 32)
	W = b4
	p = z >> (uint(b3) % 32)
	an = base.B2i32(b4 != -1073741824)
	goto G
H:
	if an != 0 {
		Z = W
		bd = an
		goto g
	}
	b5 = base.B2i32(p != -1)
	if p != -1 {
		Z = W
		bd = b5
		goto g
	}
	ao = b5
	goto I
J:
	a7 = 0
	ev = m.G1
	if ev == 2 {
		goto aP
	}
	X = 1073741824
	b7 = a7
	b8 = a7
aQ:
	eD = m.G1
	if eD == 2 {
		goto aR
	}
	b9 = a7
aS:
	eK = m.G1
	if eK == 0 {
		goto aT
	}
	ap = b7
	aq = b8
aU:
	eM = m.G1
	cb = 0
	if base.B2i32(eM == cb)|base.B2i32(b9 == cb) != 0 {
		goto aV
	}
	D = ap
aW:
	eP = m.G1
	if eP == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		i = W
		j = p
		k = ao
		n = c
		o = e
		l = 0
		goto a
	}
	Y = cf
	goto K
aP:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(a8)))
	eB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	X = eA
	b7 = eB
	b8 = eC
	goto aQ
aY:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aq
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 12
	cf = 0
	goto i
aR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	b9 = eJ
	goto aS
aT:
	ca = X >> 31
	eL = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = eL
	aq = ca ^ X - ca
	goto aU
aV:
	a9 = 1
	m.StepsLeft = b - 1
	eN = Fn1529(m, ap, a9, a9)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == a9 {
		goto aY
	}
	D = eN
	goto aW
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if ba&16384 != 0 {
		goto aZ
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aq
	cd = ba
	ce = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ce
	if X < 0 {
		goto a1
	}
a2:
	cf = D
	goto i
aZ:
	cc = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	cd = cc
	ce = aq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(D))) = cd & -8193
	goto a2
L:
	cg = 0
	e2 = m.G1
	if e2 == 2 {
		goto a3
	}
	ar = 1
	ci = cg
a4:
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	cj = cg
a6:
	fg = m.G1
	if fg == 0 {
		goto a7
	}
	at = ci
a8:
	fi = m.G1
	ck = 0
	if base.B2i32(fi == ck)|base.B2i32(cj == ck) != 0 {
		goto a9
	}
	cl = ar
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	co = 1
	fv = m.G1
	if fv == co {
		i = Y
		j = p
		k = ao
		n = c
		o = e
		l = co
		goto a
	}
	bc = cn
	goto M
a3:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 8
	e6 = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e8 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = e7
	ci = e8
	goto a4
bc:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = at
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 8
	cn = 0
	goto j
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cj = ff
	goto a6
a7:
	fh = m.G0
	as = fh - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	at = as
	goto a8
a9:
	m.StepsLeft = b - 1
	fj = Fn1341(m, 2, at)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bc
	}
	cl = fj
	goto ba
bb:
	m.G0 = at + 16
	cn = cl
	goto j
N:
	au = base.I32_div_s(Z, p)
	aa = Z - au*p
	if 0 < p {
		goto bd
	}
	if aa <= 0 {
		be = aa
		av = au
		goto k
	}
be:
	be = aa + p
	av = au - 1
k:
	aw = 1
	ab = be<<(uint(aw)%32) | aw
	ac = av<<(uint(aw)%32) | aw
	bf = av
	goto O
bd:
	if aa < 0 {
		goto be
	}
	be = aa
	av = au
	goto k
P:
	cp = 0
	fz = m.G1
	if fz == 2 {
		goto bf
	}
	ax = ab
	cr = cp
bg:
	fG = m.G1
	if fG == 2 {
		goto bh
	}
	cs = cp
bi:
	fN = m.G1
	if fN == 0 {
		goto bj
	}
	az = cr
bk:
	fP = m.G1
	ct = 0
	if base.B2i32(fP == ct)|base.B2i32(cs == ct) != 0 {
		goto bl
	}
	cu = ax
bm:
	fS = m.G1
	if fS == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f2 = m.G1
	if f2 == 1 {
		i = ab
		j = ac
		k = bf
		n = c
		o = e
		l = 2
		goto a
	}
	bg = cw
	goto Q
bf:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 8
	fD = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(cq)))
	fF = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	ax = fE
	cr = fF
	goto bg
bo:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ax
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = az
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	cw = 0
	goto l
bh:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cs = fM
	goto bi
bj:
	fO = m.G0
	ay = fO - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	az = ay
	goto bk
bl:
	m.StepsLeft = b - 1
	fQ = Fn1341(m, 2, az)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bo
	}
	cu = fQ
	goto bm
bn:
	m.G0 = az + 16
	cw = cu
	goto l
S:
	aA = cx
	goto T
U:
	if aA != 0 {
		ah = E
		ai = h
		P = aA
		J = c
		K = e
		goto e
	}
	cy = h & 2
	if cy != 0 {
		ah = E
		ai = h
		P = cy
		J = c
		K = e
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = f6&31 - 4
	goto V
W:
	switch F {
	case 0:
		aE = E
		H = F
		goto ac
	default:
		ah = E
		ai = h
		P = F
		J = c
		K = e
		goto e
	case 6:
	}
	aB = E >> 1
	goto X
Y:
	bh = 0
	f9 = m.G1
	if f9 == 2 {
		goto bp
	}
	ad = aB
	cz = bh
	cA = bh
bq:
	gh = m.G1
	if gh == 2 {
		goto br
	}
	cB = bh
bs:
	gp = m.G1
	if gp == 0 {
		goto bt
	}
	aC = cz
	aD = cA
bu:
	gr = m.G1
	cD = 0
	if base.B2i32(gr == cD)|base.B2i32(cB == cD) != 0 {
		goto bv
	}
	G = aC
bw:
	gu = m.G1
	if gu == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gF = m.G1
	if gF == 1 {
		i = aB
		j = h
		k = F
		n = c
		o = e
		l = 3
		goto a
	}
	ae = cH
	goto Z
bp:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 12
	gd = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	gf = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ad = ge
	cz = gf
	cA = gg
	goto bq
by:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aD
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	cH = 0
	goto m
br:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	cB = gn
	goto bs
bt:
	cC = ad >> 31
	gq = *(*int32)(unsafe.Add(a, _consts[13]))
	aC = gq
	aD = cC ^ ad - cC
	goto bu
bv:
	bj = 1
	m.StepsLeft = b - 1
	gs = Fn1529(m, aC, bj, bj)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == bj {
		goto by
	}
	G = gs
	goto bw
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if bk&16384 != 0 {
		goto bz
	}
	gv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = aD
	cF = bk
	cG = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = cG
	if ad < 0 {
		goto bB
	}
bC:
	cH = G
	goto m
bz:
	cE = bk&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	cF = cE
	cG = aD
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(G))) = cF & -8193
	goto bC
aa:
	m.StepsLeft = b - 1
	gH = Fn1599(m, ae, h)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = ae
		j = h
		k = F
		n = c
		o = e
		l = 4
		goto a
	}
	bm = gH
	goto ab
ad:
	g = *(*float64)(unsafe.Add(a, uint32(h+12)))
	bn = base.F64_eq(g, g)
	if bn == 0 {
		goto bD
	}
	if base.F64_eq(g, float64(0)) != 0 {
		bI = aE
		bJ = bn
		bK = H
		bP = c
		bQ = g
		goto h
	}
	cI = aE >> 1
	w = base.F64_convert_i32_s(cI)
	al = base.I64_reinterpret_f64(g)
	bR = al << 1
	if bR == 0 {
		goto n
	}
	if base.F64_ne(g, g) != 0 {
		goto n
	}
	U = base.I64_reinterpret_f64(w)
	cJ = 2047
	bo = base.I32_wrap_i64(int64(uint64(U)>>52)) & cJ
	if bo != cJ {
		goto bE
	}
n:
	dO = base.F64_mul(w, g)
	ak = base.F64_div(dO, dO)
c:
	cV = base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000)))
	if cV != 0 {
		goto bF
	}
	dQ = w
bG:
	if cI != 0 {
		goto bH
	}
	a0 = w
bI:
	a1 = base.F64_div(base.F64_sub(w, a0), g)
	d8 = base.I64_reinterpret_f64(a1)
	cW = base.I32_wrap_i64(int64(uint64(d8)>>52)) & 2047
	if uint32(cW) <= 1074 {
		goto bJ
	}
	dT = a1
bK:
	bM = dT
bL:
	cX = base.F64_lt(base.F64_mul(g, a0), float64(0))
	if cX != 0 {
		goto bM
	}
	dU = bM
bN:
	if cX != 0 {
		goto bO
	}
	dV = math.Float64frombits(uint64(0x8000000000000000))
bP:
	cY = cV
	bN = dU
	dW = base.F64_add(a0, dV)
bQ:
	aI = base.B2i32(base.F64_lt(bN, float64(1.073741824e+09)) == 0)
	bs = cY
	q = bN
	B = dW
	goto ae
bD:
	cY = bn
	bN = g
	dW = g
	goto bQ
bE:
	dX = U << 1
	if uint64(dX) <= uint64(bR) {
		goto bR
	}
	cK = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if bo == 0 {
		goto bS
	}
	aF = bo
	bS = U&4503599627370495 | 4503599627370496
bT:
	if cK == 0 {
		goto bU
	}
	aG = cK
	bT = al&4503599627370495 | 4503599627370496
bV:
	if aG < aF {
		goto bW
	}
	bW = bS
	br = aF
bX:
	bX = bW - bT
	if bX < 0 {
		a5 = bW
		goto o
	}
	if bX != 0 {
		a5 = bX
		goto o
	}
	ak = base.F64_mul(w, float64(0))
	goto c
bR:
	if bR == dX {
		goto bY
	}
	dP = w
bZ:
	ak = dP
	goto c
bY:
	dP = base.F64_mul(w, float64(0))
	goto bZ
bS:
	cL = 0
	dY = U << 12
	if 0 <= dY {
		goto b0
	}
	bp = cL
b1:
	aF = bp
	bS = U << (uint(base.I64_extend_i32_u(1-bp)) % 64)
	goto bT
b0:
	dZ = dY
	cM = cL
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = cM - 1
	d0 = dZ << 1
	if 0 <= d0 {
		dZ = d0
		cM = cN
		goto b2
	}
	bp = cN
	goto b1
bU:
	cO = 0
	d1 = al << 12
	if 0 <= d1 {
		goto b3
	}
	bq = cO
b4:
	aG = bq
	bT = al << (uint(base.I64_extend_i32_u(1-bq)) % 64)
	goto bV
b3:
	d2 = d1
	cP = cO
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = cP - 1
	d3 = d2 << 1
	if 0 <= d3 {
		d2 = d3
		cP = cQ
		goto b5
	}
	bq = cQ
	goto b4
bW:
	bU = bS
	cR = aF
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = bU - bT
	if bV < 0 {
		d4 = bU
		goto p
	}
	if bV != 0 {
		d4 = bV
		goto p
	}
	ak = base.F64_mul(w, float64(0))
	goto c
b7:
	bW = d5
	br = aG
	goto bX
p:
	d5 = d4 << 1
	cS = cR - 1
	if aG < cS {
		bU = d5
		cR = cS
		goto b6
	}
	goto b7
o:
	if uint64(a5) <= 4503599627370495 {
		goto b8
	}
	bZ = a5
	aH = br
b9:
	if 0 < aH {
		goto ca
	}
	d7 = int64(uint64(bZ) >> (uint(base.I64_extend_i32_u(1-aH)) % 64))
cb:
	ak = base.F64_reinterpret_i64(d7 | U&int64(-9223372036854775807-1))
	goto c
b8:
	bY = a5
	cT = br
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = cT - 1
	d6 = bY << 1
	if uint64(bY) < 2251799813685248 {
		bY = d6
		cT = cU
		goto cc
	}
	bZ = d6
	aH = cU
	goto b9
ca:
	d7 = bZ - 4503599627370496 | base.I64_extend_i32_u(aH)<<52
	goto cb
bF:
	dQ = ak
	goto bG
bH:
	a0 = dQ
	goto bI
bJ:
	if uint32(cW) <= 1021 {
		goto cd
	}
	a2 = base.F64_abs(a1)
	a3 = base.F64_sub(base.F64_add(base.F64_add(a2, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a2)
	if base.F64_gt(a3, float64(0.5)) != 0 {
		goto ce
	}
	dR = base.F64_add(a2, a3)
	if base.F64_le(a3, float64(-0.5)) == 0 {
		a4 = dR
		goto q
	}
	a4 = base.F64_add(dR, float64(1))
q:
	if d8 < 0 {
		goto cf
	}
	dS = a4
cg:
	dT = dS
	goto bK
cd:
	bM = base.F64_mul(a1, float64(0))
	goto bL
ce:
	a4 = base.F64_add(base.F64_add(a2, a3), float64(-1))
	goto q
cf:
	dS = base.F64_neg(a4)
	goto cg
bM:
	dU = base.F64_add(bM, float64(-1))
	goto bN
bO:
	dV = g
	goto bP
af:
	if aI != 0 {
		c0 = aI
		goto r
	}
	gM = base.B2i32(base.F64_ge(q, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(q, float64(-1.073741824e+09)) == 0 {
		c0 = gM
		goto r
	}
	cZ = 1
	bw = base.I32_trunc_sat_f64_s(q)<<(uint(cZ)%32) | cZ
	goto aj
r:
	bt = c0
	goto ag
ah:
	c1 = 0
	gO = m.G1
	if gO == 2 {
		goto ch
	}
	bO = q
	bu = c1
ci:
	gU = m.G1
	if gU == 2 {
		goto cj
	}
	bv = c1
ck:
	g1 = m.G1
	c3 = 0
	if base.B2i32(g1 == c3)|base.B2i32(bv == c3) != 0 {
		goto cl
	}
	aJ = bu
cm:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bv == 1) != 0 {
		goto cn
	}
	c5 = aJ
co:
	g7 = m.G1
	if g7 == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hh = m.G1
	if hh == 1 {
		i = bt
		j = bs
		k = H
		n = q
		o = B
		l = 5
		goto a
	}
	da = c9
	goto ai
ch:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 12
	gS = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(gS)))
	jD = *(*float64)(unsafe.Add(a, uint32(c2)))
	gT = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bO = jD
	bu = gT
	goto ci
t:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = c7
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*float64)(unsafe.Add(a, uint32(c8))) = bO
	*(*int32)(unsafe.Add(a, uint32(c8)+8)) = c6
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 12
	c9 = 0
	goto s
cj:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bv = g0
	goto ck
cl:
	m.StepsLeft = b - 1
	g2 = Fn1574(m, bO)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		c6 = bu
		c7 = 0
		goto t
	}
	aJ = g2
	goto cm
cn:
	m.StepsLeft = b - 1
	g5 = Fn1544(m, aJ)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	g6 = m.G1
	if g6 == c4 {
		c6 = aJ
		c7 = c4
		goto t
	}
	c5 = g5
	goto co
cp:
	c9 = c5
	goto s
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	db = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = db
	hj = *(*int32)(unsafe.Add(a, _consts[39]))
	aK = db
	aL = hj
	goto al
am:
	bx = 0
	hl = m.G1
	if hl == 2 {
		goto cq
	}
	by = aK
	aM = aL
	aN = 4
	aO = 20
	dc = bx
	dd = bx
cr:
	hw = m.G1
	if hw == 2 {
		goto cs
	}
	bz = bx
ct:
	hD = m.G1
	if hD == 0 {
		goto cu
	}
	aP = by
	aQ = dc
	bB = dd
cv:
	hI = m.G1
	df = 0
	if base.B2i32(hI == df)|base.B2i32(bz == df) != 0 {
		goto cw
	}
	A = aP
cx:
	hL = m.G1
	hM = m.G1
	if hM != 0 {
		goto cy
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if A&3 != 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR&31 != 26 {
		goto f
	}
	if aR&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR & -131078
	dj = aR
	dk = dh
cz:
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	dl = dj
	dm = dk
	dn = base.B2i32(hO&64 == 0)
cA:
	if dn != 0 {
		goto cB
	}
	do = 1
cC:
	if do != 0 {
		goto cD
	}
cE:
	hR = m.G1
	if hR == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h1 = m.G1
	if h1 == 1 {
		i = aK
		j = aL
		k = H
		n = q
		o = B
		l = 6
		goto a
	}
	r = du
	goto an
cq:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 24
	hp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(N)))
	hr = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+20))
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	by = hq
	aM = hv
	aN = hr
	aO = hs
	dc = ht
	dd = hu
	goto cr
v:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = dt
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bB
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	du = 0
	goto u
cs:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	bz = hC
	goto ct
cu:
	hE = m.G0
	bA = hE - 16
	m.G0 = bA
	de = 12
	hF = *(*int32)(unsafe.Add(a, uint32(by+28)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+de)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG+328)))
	aP = hH
	aQ = bA
	bB = bA + de
	goto cv
cw:
	dg = 1
	m.StepsLeft = b - 1
	hJ = Fn2736(m, aP, aM, aN, dg, aO, bB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dg {
		dq = aP
		dr = aN
		ds = aO
		dt = 0
		goto v
	}
	A = hJ
	goto cx
cy:
	dl = aN
	dm = aO
	dn = aM
	goto cA
f:
	aS = int32(uint32(dh-12) >> 2)
	bC = 127
	hN = base.B2i32(uint32(aS) < uint32(bC))
	if uint32(aS) < uint32(bC) {
		goto cG
	}
	di = bC
cH:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = di<<19 | 1610612736
	dj = hN
	dk = aS
	goto cz
cG:
	di = aS
	goto cH
cB:
	do = hL
	goto cC
cD:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(bz == 1) != 0 {
		goto cI
	}
cJ:
	goto cE
cI:
	m.StepsLeft = b - 1
	Fn2737(m, A)
	a = m.M
	b = m.StepsLeft
	dp = 1
	hQ = m.G1
	if hQ == dp {
		dq = A
		dr = dl
		ds = dm
		dt = dp
		goto v
	}
	goto cJ
cF:
	m.G0 = aQ + 16
	du = A
	goto u
ao:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = B
	aT = base.B2i32(r == 0)
	goto ap
aq:
	if aT != 0 {
		aU = aT
		goto d
	}
	dv = r & 3
	if dv != 0 {
		aU = dv
		goto d
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bD = h4 & 8
	if bD != 0 {
		aU = bD
		goto d
	}
	bE = bD
	goto ar
as:
	m.StepsLeft = b - 1
	Fn6705(m, r)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		i = r
		j = bE
		k = H
		n = q
		o = B
		l = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = h8
	ag = r
	goto av
aw:
	dw = 0
	ia = m.G1
	if ia == 2 {
		goto cK
	}
	aV = ag
	dy = dw
cL:
	ii = m.G1
	if ii == 2 {
		goto cM
	}
	dz = dw
cN:
	ip = m.G1
	if ip == 0 {
		goto cO
	}
	aX = dy
cP:
	ir = m.G1
	dA = 0
	if base.B2i32(ir == dA)|base.B2i32(dz == dA) != 0 {
		goto cQ
	}
	dB = aV
cR:
	iu = m.G1
	if iu == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iE = m.G1
	if iE == 1 {
		i = af
		j = ag
		k = H
		n = q
		o = B
		l = 8
		goto a
	}
	bF = dD
	goto ax
cK:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 8
	ie = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(dx)))
	ih = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	aV = ig
	dy = ih
	goto cL
cT:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = 0
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aV
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = aX
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 8
	dD = 0
	goto w
cM:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dz = io
	goto cN
cO:
	iq = m.G0
	aW = iq - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	aX = aW
	goto cP
cQ:
	m.StepsLeft = b - 1
	is = Fn1341(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cT
	}
	dB = is
	goto cR
cS:
	m.G0 = aX + 16
	dD = dB
	goto w
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	aY = d + 12
	Q = d + 8
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4157(m, aY, Q)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		i = aY
		j = Q
		k = P
		n = J
		o = K
		l = 9
		goto a
	}
	goto aB
aC:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = iL
	goto aD
aE:
	dE = 1
	m.StepsLeft = b - 1
	iN = Fn6899(m, aj, 3713, dE, d)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == dE {
		i = aj
		j = Q
		k = P
		n = J
		o = K
		l = 10
		goto a
	}
	bG = iN
	goto aF
aH:
	aZ = 2
	if s == 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	if s&2 != 0 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(s)))
	if iR&31 != 10 {
		u = s
		v = I
		t = aZ
		x = S
		y = T
		goto b
	}
	bH = aZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	iT = Fn1599(m, s, I)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		i = s
		j = I
		k = bH
		n = S
		o = T
		l = 11
		goto a
	}
	dG = iT
	goto aK
aL:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
aM:
	dH = 0
	iX = m.G1
	if iX == 2 {
		goto cU
	}
	dI = dH
cV:
	i4 = m.G1
	if i4 == 2 {
		goto cW
	}
	dJ = dH
cX:
	jb = m.G1
	if jb == 0 {
		goto cY
	}
	bL = dI
cZ:
	jd = m.G1
	dK = 0
	if base.B2i32(jd == dK)|base.B2i32(dJ == dK) != 0 {
		goto c0
	}
c1:
	jf = m.G1
	if jf == 0 {
		goto c2
	}
c3:
	jq = m.G1
	if jq == 1 {
		i = bI
		j = bJ
		k = bK
		n = bP
		o = bQ
		l = 12
		goto a
	}
	goto aN
cU:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dI = i3
	goto cV
c4:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = dL
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + dM
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + dM
	goto c3
cW:
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 4
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	dJ = ja
	goto cX
cY:
	jc = *(*int32)(unsafe.Add(a, _consts[41]))
	bL = jc
	goto cZ
c0:
	dL = 0
	m.StepsLeft = b - 1
	Fn2269(m, bL, 16920358, dL)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cy, cz, cA, cB, cC, w, cD, cE, cF, cG, cH, cI, cJ, cK, ab int32
	var ac, P, bA, bB, d, h, e, cL, cM, cN, cO, cP, cQ, cR, g, cS int32
	var cT, bC, ad, f, cU, Q, bD, cV, ae, af, aK, aL, cW, bE, cX, cY int32
	var x, y, s, ag, cZ, bF, bG, aM, c0, aN, c1, c2, c3, c4, c5, aO int32
	var c6, c7, c8, ah, F, bH, c9, da, db, dc, dd, de, df, bI, dg, dh int32
	var bJ, G, di, bK, dj, dk, z, dl, bL, bM, dm, dn, aP, bN, ai, aQ int32
	var R, aR, bO, bP, do, aS, dp, bQ, aT, dq, dr, ds, dt, du, dv, aU int32
	var dw, dx, dy, bR, bS, dz, aj, dA, bT, aV, dB, bU, dC, dD, dE, dF int32
	var dG, bV, dH, dI, S, aW, dJ, dK, dL, dM, dN, dO, dP, aX, dQ, bW int32
	var dR, dS, T, dT, dU, bX, dV, aY, dW, bY, dX, dY, bZ, b0, b1, dZ int32
	var d0, d1, d2, d3, d4, b2, d5, d6, d7, b3, d8, b4, U, A, c, t int32
	var d9, ak, ea, aZ, b5, b6, eb, ec, a0, al, ed, am, ee, ef, eg, b7 int32
	var eh, ei, V, ej, a1, ek, el, em, en, eo, an, ep, eq, er, es, ao int32
	var a2, b8, b9, et, eu, ev, ew, ex, ey, ez, ca, eA, eB, eC, a3, a4 int32
	var eD, cb, eE, eF, cc, eG, eH, eI, eJ, eK, eL, eM, ap, eN, eO, eP int32
	var cd, eQ, a5, eR, aq, a6, eS, ce, eT, eU, cf, W, eV, eW, ar, eX int32
	var eY, eZ, as, e0, e1, cg, B, at, e2, e3, e4, r, e5, X, e6, e7 int32
	var e8, au, av, e9, fa, fb, u, ch, fc, ci, a7, fd, a8, fe, ff, fg int32
	var fh, fi, aw, fj, fk, fl, fm, ax, a9, ba, cj, fn, fo, fp, fq, fr int32
	var fs, ft, ck, fu, fv, bb, fw, cl, fx, fy, cm, fz, fA, fB, fC, fD int32
	var fE, fF, ay, fG, fH, fI, cn, fJ, v, fK, bc, fL, fM, fN, co, Y int32
	var az, D, fO, fP, fQ, cp, fR, fS, fT, bd, fU, aA, H, fV, fW, fX int32
	var Z, fY, fZ, f0, aB, aC, f1, f2, f3, cq, be, bf, bg, bh, bi, f4 int32
	var aD, f5, bj, f6, f7, f8, f9, ga, aE, gb, gc, gd, ge, aF, bk, cr int32
	var cs, gf, gg, gh, gi, gj, gk, gl, ct, gm, gn, gp, bl, bm, gq, cu int32
	var gr, gs, cv, gt, gu, gv, gw, gx, gy, gz, aG, gA, gB, gC, cw, gD int32
	var cx, bn, aH, bo, bp, bq, br, gE, aa, I, J, K, L, N, O, gF int32
	var gG, aI, gH, gI, gJ, bs, bt, aJ, bu, bv, bw, bx, gK, gL, by, bz int32
	var gM, gN, gO, i, j, k, l, n, o, p, q, gP, gQ, gR, gS, gT int32
	var gU, C, gV, gW, gX int32
	E = 0
	cy = m.G1
	if cy == 2 {
		goto n
	}
	ab = l0
	ac = l1
	P = l2
	bA = E
	bB = E
	d = E
	h = E
	e = E
o:
	cL = m.G1
	if cL == 2 {
		goto p
	}
	g = E
q:
	cS = m.G1
	if cS == 0 {
		goto r
	}
	ad = bA
	f = bB
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ae = ab
	af = ac
	aK = P
	aL = ad
u:
	cW = m.G1
	bE = 0
	if base.B2i32(cW == bE)|base.B2i32(g == bE) != 0 {
		goto v
	}
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	x = ae
	y = af
	s = aK
	ag = aL
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	aM = ag
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aj = aM
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	aV = aj
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	b4 = s
G:
	U = x
	A = y
	c = b4
	t = aV
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	ak = U
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	am = ak
L:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	b7 = am
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	V = b7
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	a5 = A
T:
	eR = m.G1
	if eR == 0 {
		bn = V
		aH = a5
		bo = t
		bp = d
		bq = h
		br = e
		goto c
	}
	aq = V
	a6 = a5
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	cf = aq
	W = a6
Y:
	eV = m.G1
	if eV == 0 {
		goto Z
	}
	ar = cf
aa:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	as = ar
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	cg = as
ae:
	B = cg
	at = W
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	r = h
ag:
	e5 = m.G1
	if e5 != 0 {
		goto ah
	}
	X = r + 401
ai:
	e6 = m.G1
	if e6 == 0 {
		goto aj
	}
	au = B
	av = X
ak:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	fb = m.G1
	if fb == 0 {
		goto an
	}
	u = au
	ch = av
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	a7 = ch
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	v = a7
as:
	fK = m.G1
	if fK == 0 {
		goto at
	}
	Y = t
	az = d
	D = e
au:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	cp = az
aw:
	fR = m.G1
	if fR == 0 {
		goto ax
	}
	aA = Y
	H = cp
ay:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 11) != 0 {
		goto az
	}
	Z = aA
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	aB = u
	aC = v
aC:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 12) != 0 {
		goto aD
	}
aE:
	f3 = m.G1
	if f3 == 0 {
		goto aF
	}
	cq = aB
	be = aC
	bf = Z
	bg = H
	bh = r
	bi = D
aG:
	f4 = m.G1
	if f4 != 0 {
		goto aH
	}
	aD = f + 79
aI:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 13) != 0 {
		goto aJ
	}
	cx = be
aK:
	bn = aD
	aH = cx
	bo = bf
	bp = bg
	bq = bh
	br = bi
c:
	gE = m.G1
	if gE == 0 {
		goto aL
	}
	aa = bn
	I = aH
	J = c
	K = bo
	L = bp
	N = bq
	O = br
b:
	gF = m.G1
	if gF == 0 {
		goto aM
	}
	aI = aa
aN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 14) != 0 {
		goto aO
	}
aP:
	gJ = m.G1
	if gJ == 0 {
		goto aQ
	}
	bs = aI
	bt = I
	aJ = J
	bu = K
	bv = L
	bw = N
	bx = O
e:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	by = bs
	bz = bt
aS:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
aU:
	gO = m.G1
	if gO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cD
	ac = cK
	P = cE
	bA = cG
	bB = cF
	d = cH
	h = cI
	e = cJ
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 32
	m.StepsLeft = b
	return 0
p:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto q
r:
	cT = m.G0
	bC = cT - 80
	m.G0 = bC
	ad = base.B2i32(P&1 == 0)
	f = bC
	goto s
t:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto y
	}
	Q = P >> 1
	bD = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bD
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	cV = *(*int32)(unsafe.Add(a, _consts[42]))
	ae = cV
	af = f - -64
	aK = Q
	aL = bD
	goto u
v:
	m.StepsLeft = b - 1
	Fn2269(m, ae, 16864228, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = ae
		j = af
		k = aK
		l = aL
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = base.B2i32(bF&8223 != 8202)
	if bF&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bG
		L = d
		N = h
		O = e
		goto b
	}
	aM = bG
	goto A
B:
	aN = 0
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	ah = s
	F = aN
	bH = aN
aX:
	c9 = m.G1
	if c9 == 2 {
		goto aY
	}
	bI = aN
aZ:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	G = bH
a1:
	di = m.G1
	bK = 0
	if base.B2i32(di == bK)|base.B2i32(bI == bK) != 0 {
		goto a2
	}
	z = ah
a3:
	dl = m.G1
	if dl == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	dz = m.G1
	if dz == bS {
		i = x
		j = y
		k = s
		l = aM
		n = d
		o = h
		p = e
		q = bS
		goto a
	}
	aj = bR
	goto C
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ah = c6
	F = c8
	bH = c7
	goto aX
a5:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bR = 0
	goto f
aY:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bI = df
	goto aZ
a0:
	dh = m.G0
	bJ = dh - 16
	m.G0 = bJ
	G = bJ
	goto a1
a2:
	m.StepsLeft = b - 1
	dj = Fn4372(m, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a5
	}
	z = dj
	goto a3
a4:
	if z&1 != 0 {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if bM&16384 == 0 {
		goto a7
	}
	aP = z + 12
	bN = int32(uint32(bM)>>15) & 511
a8:
	ai = aP
	aQ = bN<<2 + aP
a9:
	R = aQ
	aR = ai - aQ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bb
	}
	bO = 4
	bP = R - bO
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if do == 0 {
		R = bP
		aR = aR + bO
		goto ba
	}
bb:
	if R == ai {
		goto bc
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bQ = base.I32_clz(dp)
	if F != 0 {
		goto bd
	}
be:
	aT = 0 - (aR + int32(uint32(bQ)>>3))
g:
	m.G0 = G + 16
	bR = aT
	goto f
a6:
	bL = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bL - bL
	ai = G + 12
	aQ = G + 16
	goto a9
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aP = dm
	bN = dn
	goto a8
bc:
	aS = 0
	if F == aS {
		aT = aS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aT = aS
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ & 7
	goto be
D:
	bT = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = bT
		L = d
		N = h
		O = e
		goto b
	}
	aV = bT
	goto E
F:
	bU = 0
	dC = m.G1
	if dC == 2 {
		goto bf
	}
	S = s
	aW = bU
bg:
	dJ = m.G1
	if dJ == 2 {
		goto bh
	}
	aX = bU
bi:
	dQ = m.G1
	bW = 0
	if base.B2i32(dQ == bW)|base.B2i32(aX == bW) != 0 {
		goto bj
	}
	T = aW
bk:
	dT = m.G1
	if dT == 0 {
		goto bl
	}
	aY = S
bm:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	dY = m.G1
	if dY == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = m.G1
	if d8 == 1 {
		i = x
		j = y
		k = s
		l = aV
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	b4 = b3
	goto G
bf:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	S = dH
	aW = dI
	goto bg
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b1
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	b3 = 0
	goto h
bh:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aX = dP
	goto bi
bj:
	m.StepsLeft = b - 1
	dR = Fn1571(m, S, 16843584)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bZ = S
		b0 = aW
		b1 = 0
		goto i
	}
	T = dR
	goto bk
bl:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dU&32 != 0 {
		goto bq
	}
	if 2147483648 < uint32(T) {
		goto br
	}
	bX = 0 - T
bs:
	b3 = bX
	goto h
br:
	dV = *(*int32)(unsafe.Add(a, _consts[42]))
	aY = dV
	goto bm
bq:
	bX = T
	goto bs
bn:
	m.StepsLeft = b - 1
	Fn2269(m, aY, 16843561, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dX = m.G1
	if dX == bY {
		bZ = aY
		b0 = T
		b1 = bY
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch U {
	case 0:
	case 1:
		cf = U
		W = A
		goto Y
	default:
		aq = U
		a6 = A
		goto U
	}
	ak = base.B2i32(uint32(c) < 256)
	goto J
K:
	if ak != 0 {
		b7 = ak
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[43]))
	if aZ != 0 {
		al = aZ
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[44]))
	if b5 < 0 {
		al = aZ
		goto j
	}
	b6 = b5 & 16777215
	eb = *(*int32)(unsafe.Add(a, _consts[2]))
	if b6 < eb {
		goto bt
	}
	a0 = 0
bu:
	*(*int32)(unsafe.Add(a, _consts[43])) = a0
	al = a0
j:
	if al != 0 {
		B = al
		at = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ed = *(*int32)(unsafe.Add(a, _consts[42]))
	am = ed
	goto L
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[3])))
	a0 = ec
	goto bu
M:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16864182, f)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	ei = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cq = ei
		be = A
		bf = t
		bg = d
		bh = h
		bi = e
		goto aG
	}
	V = f + 79
	goto R
S:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto bv
	}
	ao = V
	a2 = 1
	b8 = a1
	b9 = a1
bw:
	et = m.G1
	if et == 2 {
		goto bx
	}
	ca = a1
by:
	eA = m.G1
	if eA == 0 {
		goto bz
	}
	a3 = b8
	a4 = b9
bA:
	eD = m.G1
	cb = 0
	if base.B2i32(eD == cb)|base.B2i32(ca == cb) != 0 {
		goto bB
	}
	cc = ao
bC:
	eG = m.G1
	if eG == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a5 = cd
	goto T
bv:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(an)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = ep
	a2 = eq
	b8 = es
	b9 = er
	goto bw
bE:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cd = 0
	goto k
bx:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ca = ez
	goto by
bz:
	eB = *(*int32)(unsafe.Add(a, _consts[45]))
	eC = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = eC
	a4 = eB
	goto bA
bB:
	m.StepsLeft = b - 1
	eE = Fn5801(m, a3, ao, a2, a4)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bE
	}
	cc = eE
	goto bC
bD:
	cd = cc
	goto k
V:
	ce = 1
	m.StepsLeft = b - 1
	Fn6875(m, aq, 0, ce)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == ce {
		i = aq
		j = a6
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = eW
	goto aa
ab:
	m.StepsLeft = b - 1
	eY = Fn1847(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		i = ar
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	as = eY
	goto ac
ad:
	if as != 0 {
		B = as
		at = W
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[46]))
	cg = e1
	goto ae
af:
	m.StepsLeft = b - 1
	e3 = Fn1887(m, c, B)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		i = B
		j = at
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = e3
	goto ag
ah:
	X = at
	goto ai
aj:
	switch X {
	case 0:
		bs = B
		bt = X
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	case 1:
	default:
		u = B
		ch = X
		goto ao
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e7
	e8 = *(*int32)(unsafe.Add(a, _consts[42]))
	au = e8
	av = f + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2269(m, au, 16806576, av)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = au
		j = av
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ci = base.B2i32(r == 0)
	if r == 0 {
		bs = u
		bt = ci
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	}
	a7 = ci
	goto aq
ar:
	a8 = 0
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	ax = a8
	a9 = r
	ba = u
	cj = a8
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	ck = a8
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	bb = cj
bK:
	fw = m.G1
	cl = 0
	if base.B2i32(fw == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cm = ax
bM:
	fz = m.G1
	if fz == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		i = u
		j = a7
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cn
	goto as
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aw)))
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fj
	a9 = fk
	ba = fl
	cj = fm
	goto bG
bO:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bb
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cn = 0
	goto l
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ck = ft
	goto bI
bJ:
	fv = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = fv
	goto bK
bL:
	m.StepsLeft = b - 1
	fx = Fn5801(m, bb, ax, a9, ba)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bO
	}
	cm = fx
	goto bM
bN:
	cn = cm
	goto l
at:
	bc = v + 16
	fL = *(*int32)(unsafe.Add(a, uint32(u+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fM&32 != 0 {
		goto bP
	}
	co = bc
bQ:
	Y = bc
	az = co
	D = fL
	goto au
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	co = fN
	goto bQ
av:
	m.StepsLeft = b - 1
	fP = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, az, u)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = az
		o = r
		p = D
		q = 10
		goto a
	}
	cp = fP
	goto aw
ax:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fS&32 != 0 {
		goto bR
	}
	bd = Y
bS:
	fU = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = bd
	H = fU + bd
	goto ay
bR:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bd = fT
	goto bS
az:
	m.StepsLeft = b - 1
	fW = Fn1884(m, aA, H, u)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = u
		j = v
		k = c
		l = aA
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = fW
	goto aA
aB:
	if Z == r {
		bn = u
		aH = v
		bo = Z
		bp = H
		bq = r
		br = D
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, _consts[42]))
	aB = f0
	aC = f + 16
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2269(m, aB, 16806576, aC)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = aB
		j = aC
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aD = cq
	goto aI
aJ:
	bj = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	aF = aD
	bk = 1
	cr = bj
	cs = bj
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	ct = bj
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bl = cr
	bm = cs
bY:
	gq = m.G1
	cu = 0
	if base.B2i32(gq == cu)|base.B2i32(ct == cu) != 0 {
		goto bZ
	}
	cv = aF
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		i = aD
		j = be
		k = c
		l = bf
		n = bg
		o = bh
		p = bi
		q = 13
		goto a
	}
	cx = cw
	goto aK
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	gc = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = gb
	bk = gc
	cr = ge
	cs = gd
	goto bU
b2:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bl
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cw = 0
	goto m
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ct = gl
	goto bW
bX:
	gn = *(*int32)(unsafe.Add(a, _consts[46]))
	gp = *(*int32)(unsafe.Add(a, _consts[5]))
	bl = gp
	bm = gn
	goto bY
bZ:
	m.StepsLeft = b - 1
	gr = Fn5801(m, bl, aF, bk, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto b2
	}
	cv = gr
	goto b0
b1:
	cw = cv
	goto m
aL:
	m.G0 = f + 80
	m.StepsLeft = b
	return aH
aM:
	gG = *(*int32)(unsafe.Add(a, _consts[42]))
	aI = gG
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2269(m, aI, 16864203, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aI
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	gL = *(*int32)(unsafe.Add(a, _consts[42]))
	by = gL
	bz = f + 48
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2269(m, by, 16864182, bz)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = by
		j = bz
		k = aJ
		l = bu
		n = bv
		o = bw
		p = bx
		q = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4332(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cz, cA, cB, cC, cD, j, cE, cF, cG, cH, cI, cJ, cK, cL, c int32
	var e, aB, X, aC, aD, aE, aF, cM, cN, cO, cP, cQ, cR, cS, i, cT int32
	var bh, cU, cV, aG, cW, bi, bj, C, bk, aH, cX, bl, bm, bn, bo, bp int32
	var D, bq, aI, cY, br, bs, k, aJ, E, aK, f, h, cZ, aL, c0, c1 int32
	var c2, c3, c4, Y, c5, c6, c7, c8, g, w, bt, bu, c9, da, db, dc int32
	var dd, de, df, bv, dg, aM, dh, bw, aN, di, bx, by, bz, Z, aO, dj int32
	var bA, dk, dl, aP, dm, dn, do, bB, dp, bC, bD, dq, dr, ds, dt, du int32
	var dv, dw, aa, dx, dy, dz, L, bE, dA, d, dB, dC, N, bF, dD, aQ int32
	var dE, dF, dG, dH, dI, ab, dJ, dK, dL, dM, x, y, bG, bH, dN, dO int32
	var dP, dQ, dR, dS, dT, aR, dU, bI, dV, aS, bJ, dW, bK, dX, bL, bM int32
	var bN, ac, aT, aU, dY, bO, dZ, d0, ad, d1, aV, d2, d3, bP, bQ, d4 int32
	var d5, d6, d7, d8, d9, ae, ea, eb, ec, bR, ed, af, ee, ag, ef, eg int32
	var eh, ei, ej, ah, ek, el, em, en, z, ai, bS, bT, eo, ep, eq, er int32
	var es, et, eu, F, ev, ew, bU, ex, bV, aW, bW, O, ey, bX, ez, aj int32
	var eA, ak, eB, bY, eC, aX, eD, eE, bZ, eF, al, eG, eH, eI, eJ, aY int32
	var eK, eL, eM, aZ, eN, eO, eP, P, Q, eQ, eR, eS, eT, eU, eV, am int32
	var eW, eX, eY, eZ, e0, G, e1, b0, e2, e3, b1, b2, e4, e5, b3, b4 int32
	var b5, b6, b7, b8, a0, b9, A, R, S, H, e6, ca, e7, T, e8, e9 int32
	var fa, fb, fc, I, fd, fe, ff, fg, fh, fi, a1, an, a2, cb, cc, cd int32
	var fj, fk, fl, fm, fn, fo, fp, ce, fq, fr, a3, fs, ft, cf, cg, ao int32
	var a4, a5, a6, a7, fu, ch, ci, fv, fw, cj, fx, fy, fz, fA, fB, fC int32
	var fD, J, fE, fF, fG, ck, fH, ap, fI, aq, fJ, fK, fL, fM, fN, ar int32
	var fO, fP, fQ, fR, B, as, cl, cm, fS, fT, fU, fV, fW, fX, fY, K int32
	var fZ, f0, cn, f1, co, a8, cp, U, f2, cq, f3, at, f4, au, f5, cr int32
	var f6, a9, f7, f8, cs, f9, av, ga, gb, gc, gd, ba, ge, gf, gg, bb int32
	var gh, gi, gj, V, W, gk, gl, gm, gn, gp, gq, aw, gr, gs, gt, gu int32
	var gv, bc, bd, ax, gw, ct, gx, cu, cv, ay, be, gy, gz, gA, az, cw int32
	var gB, cx, bf, gC, bg, gD, gE, gF, aA, cy, gG, l, n, o, p, q int32
	var r, s, t, gH, gI, gJ, gK, gL, gM, u, gN, gO, gP int32
	v = 0
	cz = m.G1
	if cz == 2 {
		goto x
	}
	c = l0
	e = l1
	aB = v
	X = v
	aC = v
	aD = v
	aE = v
	aF = v
y:
	cM = m.G1
	if cM == 2 {
		goto z
	}
	i = v
A:
	cT = m.G1
	bh = 0
	if base.B2i32(cT == bh)|base.B2i32(i == bh) != 0 {
		goto B
	}
	aG = aB
C:
	cW = m.G1
	if cW == 0 {
		goto D
	}
	k = aG
	aJ = X
	E = aC
	aK = aD
	f = aE
	h = aF
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	d = aJ
G:
	dB = m.G1
	dC = m.G1
	if dC != 0 {
		goto H
	}
	N = base.B2i32(d&67108864 == 0)
I:
	if N != 0 {
		goto J
	}
	bF = 1
K:
	if bF != 0 {
		goto L
	}
	G = e
M:
	e1 = m.G1
	if e1 == 0 {
		goto N
	}
	A = G
	R = k
	S = E
	H = N
O:
	e6 = m.G1
	if R != 0 {
		goto P
	}
	ca = 1
Q:
	if ca != 0 {
		goto R
	}
	cx = R
	bf = H
S:
	gC = m.G1
	if gC != 0 {
		goto T
	}
	bg = bf + 12
U:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(i == 7) != 0 {
		goto V
	}
W:
	gF = m.G1
	if gF == 0 {
		goto X
	}
m:
	m.StepsLeft = b
	return
x:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 32
	cD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cE
	e = cL
	aB = cF
	X = cG
	aC = cH
	aD = cI
	aE = cJ
	aF = cK
	goto y
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = t
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 32
	m.StepsLeft = b
	return
z:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	i = cS
	goto A
B:
	m.StepsLeft = b - 1
	cU = Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = e
		n = aB
		o = X
		p = aC
		q = aD
		r = aE
		s = aF
		t = 0
		goto a
	}
	aG = cU
	goto C
D:
	if aG == 0 {
		goto m
	}
	bi = 0
	bj = base.B2i32(e == bi) | base.B2i32(e&3 != bi)
	if bj != 0 {
		aH = X
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&31 != 26 {
		aH = C
		goto e
	}
	if C&127002 == 53274 {
		aH = C
		goto e
	}
	if C&131072 != 0 {
		goto Y
	}
	bk = 1610612736
Z:
	bl = C
	bm = bk
aa:
	bn = 0
	bo = base.B2i32(c&3 != bn)
	bp = bo | base.B2i32(c == bn)
	if bp != 0 {
		aI = bl
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&31 != 26 {
		aI = D
		goto f
	}
	if D&127002 == 53274 {
		aI = D
		goto f
	}
	if D&131072 != 0 {
		goto ab
	}
	bq = 1610612736
ac:
	br = D
	bs = bq
ad:
	k = bs
	aJ = br
	E = bj
	aK = bo
	f = bp
	h = bm
	goto E
e:
	cX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bl = aH
	bm = cX
	goto aa
Y:
	bk = 1879048193
	goto Z
f:
	cY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	br = aI
	bs = cY
	goto ad
ab:
	bq = 1879048193
	goto ac
F:
	aL = 0
	c0 = m.G1
	if c0 == 2 {
		goto ae
	}
	g = k
	w = h
	bt = aL
	bu = aL
af:
	c9 = m.G1
	if c9 == 2 {
		goto ag
	}
	bv = aL
ah:
	dg = m.G1
	if dg != 0 {
		goto ai
	}
	aM = g & 67108864
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	aN = aM
al:
	di = m.G1
	if di == 0 {
		goto am
	}
	Z = aN
	aO = bu
an:
	dj = m.G1
	bA = 0
	if base.B2i32(dj == bA)|base.B2i32(bv == bA) != 0 {
		goto ao
	}
	aP = Z
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
ar:
	dp = m.G1
	if dp == 0 {
		goto as
	}
	bC = g
at:
	bD = bC
au:
	dq = m.G1
	if dq == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = 1
	dA = m.G1
	if dA == bE {
		l = e
		n = k
		o = aJ
		p = E
		q = aK
		r = f
		s = h
		t = bE
		goto a
	}
	d = L
	goto G
ae:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g = c5
	w = c6
	bt = c7
	bu = c8
	goto af
aw:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aO
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	L = 0
	goto b
ag:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bv = df
	goto ah
ai:
	aM = bt
	goto aj
ak:
	if aM != 0 {
		bD = g
		goto au
	}
	if w&67108864 == 0 {
		aN = base.B2i32(w&268435456 == 0)
		goto al
	}
	if g&268435456 != 0 {
		goto ax
	}
	bw = 67108864
ay:
	L = g&1677197312 | bw
	goto b
ax:
	bw = 335544321
	goto ay
am:
	if aN != 0 {
		goto ar
	}
	bx = *(*int32)(unsafe.Add(a, _consts[47]))
	by = 524287
	bz = 20
	Z = w&by*bz + bx
	aO = bx + g&by*bz
	goto an
ao:
	m.StepsLeft = b - 1
	dk = Fn5684(m, aO, Z)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aw
	}
	aP = dk
	goto ap
aq:
	if aP != 0 {
		goto az
	}
	if g&268435456 != 0 {
		goto aA
	}
	bB = 67108864
aB:
	L = (g|w)&1677197312 | bB
	goto b
az:
	dn = *(*int32)(unsafe.Add(a, _consts[47]))
	do = base.I32_div_s(aP-dn, int32(20))
	L = do | g&1677197312
	goto b
aA:
	bB = 335544321
	goto aB
as:
	bC = g&2079850496 | w&524287
	goto at
av:
	L = bD
	goto b
H:
	N = aK
	goto I
J:
	bF = dB
	goto K
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 2) != 0 {
		goto aC
	}
	af = e
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
aF:
	e0 = m.G1
	if e0 == 0 {
		goto aG
	}
	G = af
	goto M
aC:
	aQ = 0
	dE = m.G1
	if dE == 2 {
		goto aH
	}
	x = c
	y = e
	bG = aQ
	bH = aQ
aI:
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	aR = aQ
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	aT = bG
	aU = bH
aM:
	dY = m.G1
	bO = 0
	if base.B2i32(dY == bO)|base.B2i32(aR == bO) != 0 {
		goto aN
	}
	ad = x
aO:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aR == 1) != 0 {
		goto aP
	}
aQ:
	d3 = m.G1
	if d3 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ed = m.G1
	if ed == 1 {
		l = e
		n = k
		o = d
		p = E
		q = N
		r = f
		s = h
		t = 2
		goto a
	}
	af = bR
	goto aD
aH:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = dJ
	y = dM
	bG = dK
	bH = dL
	goto aI
o:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = bQ
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aU
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 16
	bR = 0
	goto n
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aR = dT
	goto aK
aL:
	bI = 0
	if y != 0 {
		goto aS
	}
	bL = bI
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if bM&256 == 0 {
		ac = bI
		goto g
	}
	bN = 1
	if x == 0 {
		ac = bN
		goto g
	}
	if x&3 != 0 {
		ac = bN
		goto g
	}
	ac = base.B2i32(bM&30 != 2)
g:
	aT = bL
	aU = ac
	goto aM
aS:
	dV = *(*int32)(unsafe.Add(a, _consts[47]))
	if y&3 != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if aS&31 != 26 {
		goto h
	}
	if aS&127002 == 53274 {
		goto h
	}
	if aS&131072 != 0 {
		goto aU
	}
	bJ = 1610612736
aV:
	bK = bJ
aW:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dV+bK&524287*20+16))))
	bL = dX
	goto aT
h:
	dW = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bK = dW
	goto aW
aU:
	bJ = 1879048193
	goto aV
aN:
	m.StepsLeft = b - 1
	dZ = Fn3231(m, x, 67108864, aT, aU)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bP = x
		bQ = 0
		goto o
	}
	ad = dZ
	goto aO
aP:
	aV = 1
	m.StepsLeft = b - 1
	Fn6767(m, y, 3920, ad, aV)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == aV {
		bP = ad
		bQ = aV
		goto o
	}
	goto aQ
aR:
	bR = ad
	goto n
aE:
	ag = 0
	ef = m.G1
	if ef == 2 {
		goto aX
	}
	z = c
	ai = af
	bS = ag
	bT = ag
aY:
	eo = m.G1
	if eo == 2 {
		goto aZ
	}
	F = ag
a0:
	ev = m.G1
	if ev == 0 {
		goto a1
	}
	aW = bS
	bW = ag
	O = bT
a2:
	ey = m.G1
	if ey == 0 {
		goto a3
	}
	aj = aW
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	ak = aj
a6:
	eB = m.G1
	bY = 0
	if base.B2i32(eB == bY)|base.B2i32(F == bY) != 0 {
		goto a7
	}
a8:
	aX = ak
a9:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(F == 1) != 0 {
		goto ba
	}
	al = aX
bb:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(F == 2) != 0 {
		goto bc
	}
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	aY = al
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(F == 3) != 0 {
		goto bg
	}
	aZ = aY
bh:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(F == 4) != 0 {
		goto bi
	}
i:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
p:
	eZ = m.G1
	if eZ == 1 {
		l = af
		n = k
		o = d
		p = E
		q = N
		r = f
		s = h
		t = 3
		goto a
	}
	goto aF
aX:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(ah)))
	el = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	en = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = ek
	ai = el
	bS = em
	bT = en
	goto aY
c:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = Q
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = O
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	goto p
aZ:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	F = eu
	goto a0
a1:
	ew = m.G0
	bU = ew - 16
	m.G0 = bU
	ex = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = ex & 31
	aW = bV
	bW = base.B2i32(12 < uint32(bV))
	O = bU
	goto a2
a3:
	if bW == 0 {
		goto bk
	}
bl:
	ez = *(*int32)(unsafe.Add(a, _consts[17]))
	aj = ez
	goto a4
bk:
	bX = int32(1) << (uint(aW) % 32) & 4622
	if bX != 0 {
		aY = bX
		goto bf
	}
	goto bl
a5:
	if aj != 0 {
		aX = aj
		goto a9
	}
	ak = O + 12
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn7357(m, ak)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		P = ak
		Q = 0
		goto c
	}
	goto a8
ba:
	m.StepsLeft = b - 1
	eE = Fn6752(m, z)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eF = m.G1
	if eF == bZ {
		P = aX
		Q = bZ
		goto c
	}
	al = eE
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn6757(m, z, ai, al)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		P = al
		Q = 2
		goto c
	}
	goto bd
be:
	eJ = *(*int32)(unsafe.Add(a, _consts[17]))
	if eJ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7360(m, O+12)
	a = m.M
	b = m.StepsLeft
	goto i
bg:
	m.StepsLeft = b - 1
	eL = Fn6752(m, z)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		P = aY
		Q = 3
		goto c
	}
	aZ = eL
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn6757(m, z, ai, aZ)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		P = aZ
		Q = 4
		goto c
	}
	goto i
bj:
	m.G0 = O + 16
	goto p
aG:
	m.StepsLeft = b
	return
N:
	if E != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if b0&31 != 26 {
		goto q
	}
	if b0&127002 != 53274 {
		goto bm
	}
q:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(G+11))))
	if e2&96 == 0 {
		b1 = G
		goto bn
	}
bm:
	e3 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	b1 = e3
bn:
	if f != 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&31 != 26 {
		goto r
	}
	if b2&127002 != 53274 {
		goto s
	}
r:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if e4&96 != 0 {
		goto s
	}
	b3 = c
bo:
	b4 = int32(uint32(k)>>19) & 127
	b5 = *(*int32)(unsafe.Add(a, _consts[47]))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+k&524287*20+17))))
	if uint32(b6) < uint32(b4) {
		goto bp
	}
	b7 = b6
bq:
	b8 = int32(uint32(d)>>19) & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+d&524287*20+17))))
	if uint32(a0) < uint32(b8) {
		goto br
	}
	b9 = a0
bs:
	A = b1 + 12
	R = base.B2i32(uint32(b9) <= uint32(b7))
	S = a0
	H = b3
	goto O
s:
	e5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = e5
	goto bo
bp:
	b7 = b4
	goto bq
br:
	b9 = b8
	goto bs
P:
	ca = e6
	goto Q
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(i == 4) != 0 {
		goto bt
	}
	ap = R
bu:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(i == 5) != 0 {
		goto bv
	}
bw:
	gv = m.G1
	if gv == 0 {
		goto bx
	}
	ay = ap
	be = H
by:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(i == 6) != 0 {
		goto bz
	}
bA:
	gA = m.G1
	if gA == 0 {
		goto bB
	}
	cx = ay
	bf = be
	goto S
bt:
	T = 0
	e8 = m.G1
	if e8 == 2 {
		goto bC
	}
	a1 = c
	an = d
	a2 = T
	cb = T
	cc = T
	cd = T
bD:
	fj = m.G1
	if fj == 2 {
		goto bE
	}
	ce = T
bF:
	fq = m.G1
	if fq == 0 {
		goto bG
	}
	ao = an
	a4 = a2
	a5 = cb
	a6 = cc
	a7 = cd
bH:
	fu = m.G1
	ch = 0
	if base.B2i32(fu == ch)|base.B2i32(ce == ch) != 0 {
		goto bI
	}
	cj = ao
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fH = m.G1
	if fH == 1 {
		l = A
		n = R
		o = d
		p = S
		q = H
		r = f
		s = h
		t = 4
		goto a
	}
	ap = ck
	goto bu
bC:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 24
	fc = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	fe = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+20))
	a1 = fd
	an = fe
	a2 = ff
	cb = fi
	cc = fg
	cd = fh
	goto bD
bL:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = a5
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 24
	ck = 0
	goto t
bE:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ce = fp
	goto bF
bG:
	fr = m.G0
	a3 = fr - 16
	m.G0 = a3
	fs = *(*int32)(unsafe.Add(a, _consts[47]))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+an&524287*20+17))))
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cf
	if a2 != 0 {
		goto bM
	}
	cg = 53274
bN:
	ao = an & -1610612737
	a4 = cg
	a5 = cf
	a6 = a3
	a7 = ft<<2 + 12
	goto bH
bM:
	cg = 53530
	goto bN
bI:
	ci = 1
	m.StepsLeft = b - 1
	fv = Fn2735(m, a5, a1, a4, ao, ci, a7)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == ci {
		goto bL
	}
	cj = fv
	goto bJ
bK:
	m.G0 = a6 + 16
	ck = cj
	goto t
bv:
	aq = 0
	fJ = m.G1
	if fJ == 2 {
		goto bO
	}
	B = c
	as = ap
	cl = aq
	cm = aq
bP:
	fS = m.G1
	if fS == 2 {
		goto bQ
	}
	K = aq
bR:
	fZ = m.G1
	if fZ == 0 {
		goto bS
	}
	a8 = cl
	cp = aq
	U = cm
bT:
	f2 = m.G1
	if f2 == 0 {
		goto bU
	}
	at = a8
bV:
	f4 = m.G1
	if f4 == 0 {
		goto bW
	}
	au = at
bX:
	f5 = m.G1
	cr = 0
	if base.B2i32(f5 == cr)|base.B2i32(K == cr) != 0 {
		goto bY
	}
bZ:
	a9 = au
b0:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(K == 1) != 0 {
		goto b1
	}
	av = a9
b2:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(K == 2) != 0 {
		goto b3
	}
b4:
	gc = m.G1
	if gc == 0 {
		goto b5
	}
	ba = av
b6:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(K == 3) != 0 {
		goto b7
	}
	bb = ba
b8:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(K == 4) != 0 {
		goto b9
	}
j:
	gj = m.G1
	if gj == 0 {
		goto ca
	}
u:
	gu = m.G1
	if gu == 1 {
		l = A
		n = ap
		o = d
		p = S
		q = H
		r = f
		s = h
		t = 5
		goto a
	}
	goto bw
bO:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 16
	fN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	B = fO
	as = fP
	cl = fQ
	cm = fR
	goto bP
d:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = W
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = B
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = U
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 16
	goto u
bQ:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	K = fY
	goto bR
bS:
	f0 = m.G0
	cn = f0 - 16
	m.G0 = cn
	f1 = *(*int32)(unsafe.Add(a, uint32(B)))
	co = f1 & 31
	a8 = co
	cp = base.B2i32(12 < uint32(co))
	U = cn
	goto bT
bU:
	if cp == 0 {
		goto cb
	}
cc:
	f3 = *(*int32)(unsafe.Add(a, _consts[17]))
	at = f3
	goto bV
cb:
	cq = int32(1) << (uint(a8) % 32) & 4622
	if cq != 0 {
		ba = cq
		goto b6
	}
	goto cc
bW:
	if at != 0 {
		a9 = at
		goto b0
	}
	au = U + 12
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn7357(m, au)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		V = au
		W = 0
		goto d
	}
	goto bZ
b1:
	m.StepsLeft = b - 1
	f8 = Fn6752(m, B)
	a = m.M
	b = m.StepsLeft
	cs = 1
	f9 = m.G1
	if f9 == cs {
		V = a9
		W = cs
		goto d
	}
	av = f8
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn6757(m, B, as, av)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		V = av
		W = 2
		goto d
	}
	goto b4
b5:
	gd = *(*int32)(unsafe.Add(a, _consts[17]))
	if gd != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7360(m, U+12)
	a = m.M
	b = m.StepsLeft
	goto j
b7:
	m.StepsLeft = b - 1
	gf = Fn6752(m, B)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		V = ba
		W = 3
		goto d
	}
	bb = gf
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6757(m, B, as, bb)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		V = bb
		W = 4
		goto d
	}
	goto j
ca:
	m.G0 = U + 16
	goto u
bx:
	if f != 0 {
		ax = H
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = base.B2i32(bc&31 != 26)
	if bc&31 != 26 {
		ax = bd
		goto v
	}
	if bc&127002 != 53274 {
		ct = bd
		goto w
	}
	ax = bd
v:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if gw&96 != 0 {
		ct = ax
		goto w
	}
	cu = ax
	cv = c
cd:
	ay = cv + 12
	be = cu
	goto by
w:
	gx = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = ct
	cv = gx
	goto cd
bz:
	m.StepsLeft = b - 1
	Fn5685(m, c, ay, d, A, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		l = A
		n = ay
		o = d
		p = S
		q = be
		r = f
		s = h
		t = 6
		goto a
	}
	goto bA
bB:
	if f != 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 26 {
		goto k
	}
	if az&127002 == 53274 {
		goto k
	}
	if d&268435456 != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az & -131078
	m.StepsLeft = b
	return
k:
	cw = c + 8
	gB = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = d&-1744306177 | gB&66584576 | 1073741824
	m.StepsLeft = b
	return
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = az | 131072
	m.StepsLeft = b
	return
T:
	bg = cx
	goto U
V:
	m.StepsLeft = b - 1
	Fn5685(m, c, bg, d, A, h)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		l = A
		n = bg
		o = d
		p = S
		q = bf
		r = f
		s = h
		t = 7
		goto a
	}
	goto W
X:
	if f != 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 26 {
		goto l
	}
	if aA&127002 == 53274 {
		goto l
	}
	if d&268435456 != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA & -131078
	m.StepsLeft = b
	return
l:
	cy = c + 8
	gG = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = gG&1677197312 | d&-1744306177
	goto m
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = aA | 131072
	m.StepsLeft = b
	return
}
func Fn4484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var d, f, ap, aq, W, ar, E, F, as, bg, bh, bi, bj, bk, bl, bm int32
	var e, bn, bo, at, bp, au, bq, av, aw, ax, ay, br, X, az, bs, Y int32
	var t, o, Z, bt, aA, bu, bv, c, bw, aB, aa, bx, by, aC, bz, q int32
	var bA, bB, bC, bD, ab, bE, aD, aE, bF, K, p, bG, L, bH, bI, N int32
	var bJ, bK, bL, bM, r, bN, bO, bP, bQ, u, bR, bS, O, bT, P, bU int32
	var bV, aF, bW, z, bX, A, bY, ac, G, bZ, b0, b1, ad, ae, aG, af int32
	var ag, ah, Q, ai, B, b2, b3, b4, v, b5, b6, aH, b7, b8, aj, b9 int32
	var ak, aI, aJ, al, ca, cb, H, C, D, cc, aK, R, y, cd, aL, ce int32
	var am, aM, S, T, cf, cg, ch, aN, ci, aO, aP, cj, U, an, aQ, aR int32
	var ao, I, J, ck, cl, aS, cm, aT, V, aU, aV, cn, co, cp, aW, aX int32
	var aY, cq, cr, cs, g, h, i, j, k, l, n, ct, cu, cv, cw, cx int32
	var cy, w, cz, cA, cB int32
	var aZ, a0, a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	d = l0
	f = l1
	ap = x
	aq = x
	W = x
	ar = x
	E = x
	F = x
	as = x
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	e = x
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	Y = ap
	t = aq
	o = ar
	Z = as
l:
	bt = m.G1
	aA = 0
	if base.B2i32(bt == aA)|base.B2i32(e == aA) != 0 {
		goto m
	}
	c = W
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	aa = Y
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	q = aa
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
t:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	ab = F
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	K = E
	p = ab
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	L = K
z:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	N = L
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
E:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	r = q
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
I:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	u = N
K:
	bR = m.G1
	if bR == 0 {
		goto L
	}
	O = t
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	P = O
O:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	aF = P
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	z = aF
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	Q = f
	ai = r
	B = z
V:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	v = ai
X:
	b5 = m.G1
	if b5 == 0 {
		goto Y
	}
Z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	aj = Q
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	al = aj
ad:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	H = al
	C = v
	D = B
b:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	R = H
	y = C
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
	S = R
	T = D
aj:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	aO = S
	aP = T
an:
	cj = m.G1
	if cj == 0 {
		goto ao
	}
	aQ = aO
	aR = aP
ap:
	ao = aQ
	I = y
	J = aR
d:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto aq
	}
	aS = d + 88
	cm = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cm << 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	V = aT
	aU = base.B2i32(I&256 == 0)
ar:
	if aU != 0 {
		goto as
	}
	aV = 1
at:
	if aV != 0 {
		goto au
	}
av:
	cp = m.G1
	if cp == 0 {
		goto aw
	}
	aW = V
	aX = I
	aY = J
ax:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 12) != 0 {
		goto ay
	}
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 36
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = a7
	f = bf
	ap = a8
	aq = a9
	W = ba
	ar = bb
	E = bc
	F = bd
	as = be
	goto h
a:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = n
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 36
	m.StepsLeft = b
	return
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	e = bm
	goto j
k:
	bo = m.G0
	at = bo - 48
	m.G0 = at
	if f != 0 {
		goto aB
	}
	au = 0
aC:
	bq = m.G0
	av = *(*int32)(unsafe.Add(a, _consts[17]))
	if av != 0 {
		X = av
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bq-16)+12)) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	if ay == ax {
		X = ax
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	X = br
e:
	az = X + 312
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	Y = az
	t = au
	o = at
	Z = bs
	goto l
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(d+236)))
	au = base.B2i32(bp != 0)
	goto aC
m:
	m.StepsLeft = b - 1
	bu = Fn2867(m, 32)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = f
		h = Y
		i = t
		j = W
		k = E
		l = F
		n = 0
		goto a
	}
	c = bu
	goto n
o:
	aB = *(*int32)(unsafe.Add(a, uint32(d+128)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	aa = aB
	goto p
q:
	m.StepsLeft = b - 1
	by = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bz = m.G1
	if bz == aC {
		g = f
		h = aa
		i = t
		j = c
		k = E
		l = F
		n = aC
		goto a
	}
	q = by
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 34359738368
	goto t
u:
	m.StepsLeft = b - 1
	bC = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		g = f
		h = q
		i = t
		j = c
		k = E
		l = F
		n = 2
		goto a
	}
	ab = bC
	goto v
w:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	aE = d + 241
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	K = base.B2i32(bF&1 == aD)
	p = aE
	goto x
y:
	if K != 0 {
		N = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 15421
	L = o + 32
	goto z
A:
	m.StepsLeft = b - 1
	Fn4478(m, d, 16962539, L)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		g = f
		h = q
		i = t
		j = c
		k = L
		l = p
		n = 3
		goto a
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto E
F:
	m.StepsLeft = b - 1
	bL = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = f
		h = q
		i = t
		j = c
		k = N
		l = p
		n = 4
		goto a
	}
	r = bL
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 34359738368
	goto I
J:
	m.StepsLeft = b - 1
	bP = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		g = f
		h = r
		i = t
		j = c
		k = N
		l = p
		n = 5
		goto a
	}
	u = bP
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = base.B2i32(bS&1 == 0)
	goto M
N:
	if O != 0 {
		aF = O
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 15422
	P = o + 16
	goto O
P:
	m.StepsLeft = b - 1
	Fn4478(m, d, 16962539, P)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = f
		h = r
		i = P
		j = c
		k = u
		l = p
		n = 6
		goto a
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	z = Z & -3
	goto T
U:
	if f == 0 {
		goto aD
	}
	A = 0
	bY = *(*int32)(unsafe.Add(a, uint32(d+236)))
	ac = base.B2i32(bY == A) & base.B2i32(z != A)
	G = *(*int32)(unsafe.Add(a, uint32(d+148)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bZ != 45 {
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if b0 != 101 {
		goto f
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a0
	ad = base.B2i32(b1 != 0)
	ae = ad & ac
	if ae != 0 {
		af = ae
		ag = A
		ah = ad
		goto c
	}
	H = ae
	C = A
	D = ad
	goto b
c:
	Q = af
	ai = ag
	B = ah
	goto V
aD:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ
	if z != 0 {
		af = f
		ag = r
		ah = z
		goto c
	}
	H = f
	C = 0
	D = z
	goto b
f:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	aG = base.B2i32(ac == 0)
	if ac == 0 {
		H = aG
		C = A
		D = G
		goto b
	}
	af = aG
	ag = A
	ah = G
	goto c
W:
	m.StepsLeft = b - 1
	b3 = Fn2867(m, 16)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = Q
		h = ai
		i = B
		j = c
		k = u
		l = p
		n = 7
		goto a
	}
	v = b3
	goto X
Y:
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = 34359738368
	goto Z
aa:
	aH = 8
	m.StepsLeft = b - 1
	b7 = Fn2812(m, aH, 4)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = Q
		h = v
		i = B
		j = c
		k = u
		l = p
		n = aH
		goto a
	}
	aj = b7
	goto ab
ac:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d+241))))
	aJ = base.B2i32(aI&1 == ak)
	if aI&1 == ak {
		H = aJ
		C = v
		D = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = 15431
	al = aJ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4478(m, d, 16962539, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		g = al
		h = v
		i = B
		j = c
		k = u
		l = p
		n = 9
		goto a
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(d+240))))
	R = aK & 16384
	y = aK
	goto ah
ai:
	if R != 0 {
		aO = R
		aP = D
		goto an
	}
	aL = d + 92
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	am = ce << 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = am
	aM = base.B2i32(y&256 == 0)
	if y&256 == 0 {
		ao = am
		I = y
		J = aM
		goto d
	}
	S = am
	T = aM
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4479(m, d, S, 16933992, 694)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = S
		h = y
		i = T
		j = c
		k = u
		l = p
		n = 10
		goto a
	}
	goto al
am:
	aN = d + 240
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	ao = aN
	I = ci
	J = T
	goto d
ao:
	U = d + 96
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if an != 0 {
		aW = U
		aX = y
		aY = an
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = 1
	aQ = U
	aR = an
	goto ap
aq:
	V = ao
	aU = J
	goto ar
as:
	aV = ck
	goto at
au:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 11) != 0 {
		goto aE
	}
aF:
	goto av
aE:
	m.StepsLeft = b - 1
	Fn4479(m, d, V, 16934011, 15437)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = V
		h = I
		i = J
		j = c
		k = u
		l = p
		n = 11
		goto a
	}
	goto aF
aw:
	*(*int32)(unsafe.Add(a, uint32(d+128))) = c
	m.G0 = o + 48
	m.StepsLeft = b
	return
ay:
	m.StepsLeft = b - 1
	Fn2289(m, 16832651, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = aW
		h = aX
		i = aY
		j = c
		k = u
		l = p
		n = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, h, E int32
	var f, l, X, n, o, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, F int32
	var bo, ak, bp, bq, g, br, al, am, an, ao, ap, aq, bs, bt, b, bu int32
	var bv, p, bw, ar, as, bx, at, au, by, av, bz, G, H, Y, I, bA int32
	var bB, aw, bC, d, bD, Z, ax, ay, az, aA, aB, aC, aD, bE, aE, bF int32
	var bG, J, aF, aG, aa, bH, aH, bI, K, L, bJ, bK, bL, N, bM, aI int32
	var A, aJ, aK, ab, aL, bN, aM, bO, bP, O, y, B, bQ, bR, bS, e int32
	var bT, aN, aO, aP, aQ, ac, aR, bU, bV, aS, ad, ae, bW, bX, bY, P int32
	var bZ, aT, b0, C, Q, aU, R, aV, b1, af, ag, b2, S, T, b3, b4 int32
	var b5, U, b6, aW, V, z, ah, ai, aj, b7, b8, W, b9, ca, cb, i int32
	var cc, aX, aY, cd, ce, q, r, s, t, u, v, w, cf, cg, ch, ci int32
	var cj, ck, x, cl, cm, cn int32
	var aZ, co, cp, a0, cq, cr, cs, ct, a1, cu, cv, cw, cx, a2, cy, cz int64
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	h = l0
	E = l1
	f = l2
	l = l3
	X = D
	n = D
	o = D
d:
	bf = m.G1
	if bf == 2 {
		goto e
	}
	j = D
f:
	bm = m.G1
	if bm == 0 {
		goto g
	}
	F = E
h:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(j == ak) != 0 {
		goto i
	}
	g = F
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	b = g
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	p = X
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	G = l
	H = p
	Y = n
	I = o
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = G
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	J = d
	aF = H
	aG = Y
	aa = I
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	K = aF
	L = aG
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = f
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	A = N
	aJ = J
	aK = K
	ab = L
	aL = aa
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	O = aJ
	y = aK
	B = aL
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = O
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ad = y
	ae = ab
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	P = A
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	C = P
	Q = e
	aU = ad
	R = ae
	aV = B
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	S = aU
	T = aV
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	U = C
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	V = U
	z = Q
	ah = S
	ai = R
	aj = T
b:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	W = ah
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = W
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = a8
	E = be
	f = a9
	l = ba
	X = bb
	n = bc
	o = bd
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = c
	return 0
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto f
g:
	if E != 0 {
		b = E
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+204)))
	F = bn
	goto h
i:
	m.StepsLeft = c - 1
	bp = Fn4142(m, F, 43, 36)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		q = F
		r = f
		s = l
		t = X
		u = n
		v = o
		w = 0
		goto a
	}
	g = bp
	goto j
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	al = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+al)))
	*(*int64)(unsafe.Add(a, uint32(g+al))) = co
	am = 4
	an = f + am
	cp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g+am))) = cp
	ao = h + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + aq
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ap
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bs&32767 | bt<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	m.StepsLeft = c
	return g
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(bv)>>8)&127 - 43
	goto n
o:
	switch p {
	case 0:
	default:
		V = f
		z = l
		ah = p
		ai = n
		aj = o
		goto b
	case 33:
		C = f
		Q = l
		aU = p
		R = n
		aV = o
		goto J
	case 34:
		A = f
		aJ = l
		aK = p
		ab = n
		aL = o
		goto z
	case 36:
		J = l
		aF = p
		aG = n
		aa = o
		goto t
	}
	ar = b + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto U
	}
	at = b
V:
	au = b + 28
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bz = *(*int32)(unsafe.Add(a, uint32(h+204)))
	G = bz
	H = at
	Y = av
	I = ar
	goto p
U:
	bx = *(*int32)(unsafe.Add(a, uint32(as+28)))
	at = bx
	goto V
q:
	m.StepsLeft = c - 1
	bB = Fn4142(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bC = m.G1
	if bC == aw {
		q = b
		r = f
		s = G
		t = H
		u = Y
		v = I
		w = aw
		goto a
	}
	d = bB
	goto r
s:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	Z = 12
	ax = f + Z
	cq = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = cq
	ay = 4
	az = f + ay
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = cr
	aA = h + 208
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + aC
	aD = 32
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 28
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(H+aD))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF&32767 | bE<<15
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG+aE))) = d
	cs = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cs
	m.StepsLeft = c
	return b
u:
	aH = b + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aH
	L = bI
	goto v
w:
	m.StepsLeft = c - 1
	bK = Fn4550(m, h, L, f, J)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = b
		r = f
		s = J
		t = K
		u = L
		v = aa
		w = 2
		goto a
	}
	N = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aI = 12
	ct = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	*(*int64)(unsafe.Add(a, uint32(b+aI))) = ct
	m.StepsLeft = c
	return b
A:
	aM = b + 28
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = *(*int32)(unsafe.Add(a, uint32(h+204)))
	O = bP
	y = bO
	B = aM
	goto B
C:
	m.StepsLeft = c - 1
	bR = Fn4142(m, O, 43, 36)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = b
		r = A
		s = O
		t = y
		u = ab
		v = B
		w = 3
		goto a
	}
	e = bR
	goto D
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+12))) = a1
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	aN = 12
	cu = *(*int64)(unsafe.Add(a, uint32(y+aN)))
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = cu
	aO = 4
	aP = y + aO
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(e+aO))) = cv
	aQ = h + 208
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ac + aR
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ac
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&32767 | bV<<15
	aS = e + 28
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	ad = aS
	ae = ac
	goto F
G:
	m.StepsLeft = c - 1
	bX = Fn4537(m, h, e, A)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = A
		s = e
		t = ad
		u = ae
		v = B
		w = 4
		goto a
	}
	P = bX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	aT = 12
	cw = *(*int64)(unsafe.Add(a, uint32(P+aT)))
	*(*int64)(unsafe.Add(a, uint32(b+aT))) = cw
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	af = b + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2&32512 != 11008 {
		V = C
		z = Q
		ah = af
		ai = R
		aj = ag
		goto b
	}
	S = af
	T = ag
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn4537(m, h, T, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		q = b
		r = C
		s = Q
		t = S
		u = R
		v = T
		w = 5
		goto a
	}
	U = b4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	aW = 12
	cx = *(*int64)(unsafe.Add(a, uint32(U+aW)))
	*(*int64)(unsafe.Add(a, uint32(b+aW))) = cx
	m.StepsLeft = c
	return b
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+204)))
	W = b8
	goto Q
R:
	m.StepsLeft = c - 1
	ca = Fn4142(m, W, 77, 32)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = b
		r = V
		s = z
		t = W
		u = ai
		v = aj
		w = 6
		goto a
	}
	i = ca
	goto S
T:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = a2
	*(*int64)(unsafe.Add(a, uint32(i+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	cy = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = b
	aX = h + 208
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cd&32767 | ce<<15
	m.StepsLeft = c
	return i
}
func Fn5013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cN, cO, cP, cQ, cR, o, cS, cT, cU, cV, cW, cX, ai, G, bj int32
	var bk, bl, bm, cY, cZ, c0, c1, c2, c3, c4, d, c5, c6, bn, bo, c7 int32
	var aj, bp, H, bq, br, ak, al, I, J, c, j, l, c8, bs, bt, c9 int32
	var t, K, da, bu, am, db, bv, L, dc, dd, de, df, dg, an, dh, di int32
	var dj, ao, ap, bw, dk, dl, dm, dn, do, dp, dq, aq, dr, ds, bx, N int32
	var dt, by, p, du, dv, dw, dx, dy, u, dz, dA, dB, dC, dD, ar, bz int32
	var as, bA, at, dE, dF, dG, dH, dI, dJ, dK, bB, dL, dM, au, bC, bD int32
	var av, v, bE, dN, aw, ax, ay, dO, az, bF, O, bG, dP, bH, aA, bI int32
	var dQ, bJ, bK, w, aB, aC, aD, dR, bL, dS, dT, dU, dV, bM, bN, dW int32
	var dX, dY, bO, dZ, d0, d1, d2, d3, d4, d5, d6, x, d7, d8, d9, ea int32
	var eb, P, ec, ed, aE, aF, ee, ef, aG, eg, eh, bP, ei, ej, bQ, bR int32
	var bS, ek, el, em, en, eo, ep, aH, eq, er, es, et, eu, bT, bU, aI int32
	var ev, bV, bW, bX, bY, aJ, ew, bZ, b0, aK, y, b1, ex, aL, aM, aN int32
	var e, z, k, ey, aO, ez, eA, eB, eC, eD, eE, eF, b2, eG, eH, eI int32
	var eJ, eK, eL, eM, aP, eN, b3, Q, b4, eO, aQ, b5, aR, eP, b6, q int32
	var b7, eQ, aS, b8, eR, eS, A, b9, ca, cb, eT, cc, aT, eU, cd, ce int32
	var eV, eW, aU, eX, cf, eY, eZ, cg, ch, e0, e1, e2, e3, e4, ci, e5 int32
	var e6, e7, e8, e9, cj, fa, fb, ck, cl, cm, fc, aV, R, fd, fe, ff int32
	var S, fg, fh, fi, fj, fk, cn, co, B, C, cp, cq, fl, aW, fm, fn int32
	var fo, fp, fq, T, fr, fs, ft, fu, aX, aY, U, cr, fv, fw, fx, fy int32
	var fz, fA, fB, cs, fC, fD, D, aZ, a0, fE, ct, a1, fF, fG, cu, fH int32
	var fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw, fS, W, fT int32
	var fU, cx, cy, cz, fV, a2, fW, a3, cA, cB, cC, fX, cD, a4, a5, fY int32
	var fZ, X, f0, f1, f2, cE, a6, a7, f3, f4, Y, f5, f6, f7, cF, a8 int32
	var a9, f8, f9, Z, ga, gb, gc, ba, aa, bb, gd, bc, ge, gf, gg, gh int32
	var gi, ab, gj, gk, gl, gm, bd, be, cG, bf, gn, gp, gq, gr, gs, gt int32
	var gu, E, gv, gw, ac, gx, cH, gy, gz, n, gA, gB, F, gC, cI, gD int32
	var gE, cJ, gF, bg, gG, ad, gH, gI, gJ, gK, gL, gM, ae, af, ag, gN int32
	var gO, gP, gQ, gR, gS, ah, gT, gU, gV, cK, gW, bh, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, bi, g5, g6, g7, g8, g9, ha, hb, hc, cL, hd, he int32
	var hf, hg, hh, hi, hj, cM, hk, hl, hm, hn, ho, hp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, r, hx, hy, hz int32
	_, _, _ = dS, eh, gI
	s = 0
	cN = m.G1
	if cN == 2 {
		goto p
	}
	ai = l0
	G = l1
	bj = s
	bk = s
	bl = s
	bm = s
q:
	cY = m.G1
	if cY == 2 {
		goto r
	}
	d = s
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	I = ai
	J = bj
	c = bk
	j = bl
	l = bm
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	t = I
	K = J
w:
	da = m.G1
	if K != 0 {
		goto x
	}
	bu = 1
y:
	if bu != 0 {
		goto z
	}
	bY = t
	aJ = K
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	e = bY
	z = aJ
	k = l
C:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	R = e
G:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	ff = m.G1
	if ff != 0 {
		goto J
	}
	S = c + 328
K:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fk
	cn = c + 288
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	B = cn
	C = co
	cp = base.B2i32(co == 0)
O:
	if cp != 0 {
		goto P
	}
	cq = 1
Q:
	if cq != 0 {
		goto R
	}
	cy = B
	cz = C
S:
	fV = m.G1
	if fV == 0 {
		goto T
	}
	cD = cy
	a4 = cz
	a5 = k
U:
	fY = m.G1
	if fY == 0 {
		goto V
	}
	X = cD
W:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
Y:
	f2 = m.G1
	if f2 == 0 {
		goto Z
	}
	cE = X
	a6 = a4
	a7 = a5
aa:
	f3 = m.G1
	if f3 == 0 {
		goto ab
	}
	Y = cE
ac:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	f7 = m.G1
	if f7 == 0 {
		goto af
	}
	cF = Y
	a8 = a6
	a9 = a7
ag:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	Z = cF
ai:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	gc = m.G1
	if gc == 0 {
		goto al
	}
	ba = Z
	aa = a8
	bb = a9
am:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bh = ba
ao:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	hq = m.G1
	if hq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = cS
	G = cX
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	goto q
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = i
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	m.StepsLeft = b
	return 0
r:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	d = c4
	goto s
t:
	c6 = m.G0
	bn = c6 - 16
	m.G0 = bn
	bo = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if bo != 0 {
		goto as
	}
	aj = 0
at:
	bp = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = bp + 116
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if bq == 0 {
		goto au
	}
	al = bq
av:
	I = base.B2i32(aj != al)
	J = al
	c = bp
	j = bn
	l = H
	goto u
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aj = c7
	goto at
au:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if br != 0 {
		goto aw
	}
	ak = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	al = ak
	goto av
aw:
	ak = br
	goto ax
v:
	if I != 0 {
		cD = I
		a4 = J
		a5 = l
		goto U
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	if bs != 0 {
		cE = bs
		a6 = J
		a7 = l
		goto aa
	}
	bt = c + 264
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	t = bt
	K = base.B2i32(c9 == 3)
	goto w
x:
	bu = da
	goto y
z:
	am = K
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	bv = 0
	if base.B2i32(db == bv)|base.B2i32(d == bv) != 0 {
		goto az
	}
aA:
	eu = m.G1
	if eu == 0 {
		goto aB
	}
	aI = am
aC:
	ev = m.G1
	if ev == 0 {
		goto aD
	}
	bX = t
aE:
	bY = bX
	aJ = aI
	goto A
az:
	L = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	ao = L
	ap = L
	bw = L
aG:
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	aq = L
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	N = bw
aK:
	dt = m.G1
	by = 0
	if base.B2i32(dt == by)|base.B2i32(aq == by) != 0 {
		goto aL
	}
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	aE = ao
	aF = ap
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
	aG = aF
aQ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aq == 1) != 0 {
		goto aR
	}
d:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
e:
	et = m.G1
	if et == 1 {
		f = t
		g = am
		h = l
		i = 0
		goto a
	}
	goto aA
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = dj
	ap = dh
	bw = di
	goto aG
f:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bS
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bR
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	goto e
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = dq
	goto aI
aJ:
	ds = m.G0
	bx = ds - 16
	m.G0 = bx
	N = bx
	goto aK
aL:
	p = 0
	du = m.G1
	if du == 2 {
		goto aT
	}
	ar = p
	bz = p
	as = p
	bA = p
	at = p
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bB = p
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	az = bz
	bF = as
	O = bA
	bG = at
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	w = ar
	aB = az
	aC = bF
	aD = bG
a0:
	dR = m.G1
	bL = 0
	if base.B2i32(dR == bL)|base.B2i32(bB == bL) != 0 {
		goto a1
	}
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
b:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
g:
	ea = m.G1
	if ea == 1 {
		bQ = ao
		bR = ap
		bS = 0
		goto f
	}
	goto aM
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ar = dz
	bz = dA
	as = dD
	bA = dB
	at = dC
	goto aU
a5:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto g
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bB = dK
	goto aW
aX:
	dM = m.G0
	au = dM - 16
	m.G0 = au
	bC = *(*int32)(unsafe.Add(a, _consts[17]))
	if bC != 0 {
		aw = bC
		ax = as
		ay = at
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bD
	av = 0
	v = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	bE = base.B2i32(v == av)
	if v == av {
		aw = av
		ax = v
		ay = bE
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = dN
	ax = v
	ay = bE
h:
	m.StepsLeft = b - 1
	dO = Fn4914(m, aw)
	a = m.M
	b = m.StepsLeft
	az = base.B2i32(dO == 1)
	bF = ax
	O = au
	bG = ay
	goto aY
aZ:
	if az != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bH
	aA = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bI = aA + 164
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(dQ) < uint32(ar) {
		goto b
	}
	bJ = aA + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[48]))) = 0
	w = bJ
	aB = aA
	aC = bI
	aD = bK + 112
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn7932(m, aD)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a5
	}
	goto a2
a3:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn6364(m, dV+104)
	a = m.M
	b = m.StepsLeft
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bN+228))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bN+244)))
	if dX == bM {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = dY + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ | 4
	goto b
a4:
	m.G0 = O + 16
	goto g
aN:
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = P
	ec = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aE = base.B2i32((ec^-1)&ed == 0)
	aF = P
	goto aO
aP:
	if aE != 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = ef
	goto aQ
aR:
	m.StepsLeft = b - 1
	eh = Fn6286(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ei = m.G1
	if ei == bP {
		bQ = aE
		bR = aG
		bS = bP
		goto f
	}
	goto d
aS:
	m.G0 = N + 16
	goto e
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = base.B2i32(bT != 3)
	if bT != 3 {
		am = bU
		goto ay
	}
	aI = bU
	goto aC
aD:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	bW = base.B2i32(bV == 1)
	if bV == 1 {
		cF = bW
		a8 = aI
		a9 = l
		goto ag
	}
	bX = bW
	goto aE
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if bZ != 0 {
		aL = bZ
		aM = aJ
		aN = l
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b0
	aK = 0
	y = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	b1 = base.B2i32(y == aK)
	if y == aK {
		aL = aK
		aM = y
		aN = b1
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aL = ex
	aM = y
	aN = b1
i:
	e = aL
	z = aM
	k = aN
	goto C
D:
	aO = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	b2 = aO
a7:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	aP = aO
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	Q = b2
	b4 = aO
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	aT = Q
bd:
	eU = m.G1
	cd = 0
	if base.B2i32(eU == cd)|base.B2i32(aP == cd) != 0 {
		goto be
	}
bf:
	eW = m.G1
	if eW == 0 {
		goto bg
	}
	aU = aT
bh:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
j:
	cj = 1
	fa = m.G1
	if fa == cj {
		f = e
		g = z
		h = k
		i = cj
		goto a
	}
	goto E
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b2 = eF
	goto a7
k:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ch
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + ci
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cg
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + ci
	goto j
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aP = eM
	goto a9
ba:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+132)))
	Q = b3
	b4 = base.B2i32(b3 == 0)
	goto bb
bc:
	if b4 == 0 {
		goto bl
	}
bm:
	goto j
bn:
	aT = q
	goto bd
bl:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+136)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e+132)))
	aR = b5 + Q
	if uint32(aR) <= uint32(aQ) {
		goto bo
	}
	if aQ != 0 {
		goto bp
	}
	b6 = 64
bq:
	q = b6
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(aR) {
		q = q << 1
		goto br
	}
	b7 = e + 128
	eQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	aS = Fn8130(m, eQ, q<<2)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = q
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	b8 = 132
	eR = *(*int32)(unsafe.Add(a, uint32(c+b8)))
	eS = *(*int32)(unsafe.Add(a, uint32(e+b8)))
	A = eR
	b9 = aS
	ca = eS
bs:
	if 1073741824 <= uint32(A) {
		aU = A
		goto bh
	}
	if A == 0 {
		goto l
	}
	cb = A << 2
	if cb == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, ca<<2+b9, eT, cb)
l:
	cc = 132
	*(*int32)(unsafe.Add(a, uint32(e+cc))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+cc))) = 0
	goto bm
bo:
	eP = *(*int32)(unsafe.Add(a, uint32(e+128)))
	A = Q
	b9 = eP
	ca = b5
	goto bs
bp:
	b6 = aQ
	goto bq
be:
	ce = 0
	m.StepsLeft = b - 1
	Fn2289(m, 16778654, ce)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cg = aT
		ch = ce
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn2821(m, 4, aU)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eY = m.G1
	if eY == cf {
		cg = aU
		ch = cf
		goto k
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ck = *(*int32)(unsafe.Add(a, _consts[17]))
	if ck != 0 {
		aV = ck
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	if cm == 0 {
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	aV = fc
m:
	R = aV
	goto G
bt:
	aV = 0
	goto m
H:
	m.StepsLeft = b - 1
	Fn4899(m, R, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = R
		g = z
		h = k
		i = 2
		goto a
	}
	goto I
J:
	S = R
	goto K
L:
	m.StepsLeft = b - 1
	Fn2841(m, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = S
		g = z
		h = k
		i = 3
		goto a
	}
	goto M
N:
	B = S
	C = z
	cp = k
	goto O
P:
	cq = fi
	goto Q
R:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 4) != 0 {
		goto bu
	}
	cw = C
bv:
	fS = m.G1
	if fS == 0 {
		goto bw
	}
	cx = B
bx:
	cy = cx
	cz = cw
	goto S
bu:
	aW = 0
	fm = m.G1
	if fm == 2 {
		goto by
	}
	aX = C
	aY = 3001
	U = aW
	cr = aW
bz:
	fv = m.G1
	if fv == 2 {
		goto bA
	}
	cs = aW
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	aZ = aY
	a0 = cr
bD:
	fE = m.G1
	ct = 0
	if base.B2i32(fE == ct)|base.B2i32(cs == ct) != 0 {
		goto bE
	}
	cu = U
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fR = m.G1
	if fR == 1 {
		f = B
		g = C
		h = k
		i = 4
		goto a
	}
	cw = cv
	goto bv
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	fs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aX = fr
	aY = fs
	U = ft
	cr = fu
	goto bz
bH:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = a1
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	cv = 0
	goto n
bA:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cs = fB
	goto bB
bC:
	fD = m.G0
	D = fD - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aY
	aZ = D + 8
	a0 = D
	goto bD
bE:
	a1 = 0
	m.StepsLeft = b - 1
	fF = Fn5753(m, aX, 3410, a1, aZ, a1)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bH
	}
	cu = fF
	goto bF
bG:
	m.G0 = a0 + 16
	cv = cu
	goto n
bw:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	fT = *(*int32)(unsafe.Add(a, uint32(W+20)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if !(5 <= uint32(fU)) {
	}
	m.StepsLeft = b - 1
	Fn2888(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, W)
	a = m.M
	b = m.StepsLeft
	cx = W
	goto bx
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if a2 != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(c+288))) = 0
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(a3)
	cA = c + 120
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	fX = base.B2i32(cC == a3)
	if cC == a3 {
		ba = fX
		aa = cB
		bb = k
		goto am
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return cB
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	m.StepsLeft = b - 1
	Fn2816(m, fW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2816(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bJ
V:
	fZ = *(*int32)(unsafe.Add(a, _consts[49]))
	X = fZ
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, X, 16850840, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = X
		g = a4
		h = a5
		i = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	f4 = *(*int32)(unsafe.Add(a, _consts[49]))
	Y = f4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2269(m, Y, 16832695, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		f = Y
		g = a6
		h = a7
		i = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	f9 = *(*int32)(unsafe.Add(a, _consts[49]))
	Z = f9
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16832695, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = Z
		g = a8
		h = a9
		i = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bc = 0
	ge = m.G1
	if ge == 2 {
		goto bK
	}
	bd = aa
	be = G
	cG = bc
	bf = bc
bL:
	gn = m.G1
	if gn == 2 {
		goto bM
	}
	E = bc
bN:
	gv = m.G1
	if gv == 0 {
		goto bO
	}
	ac = cG
bP:
	gx = m.G1
	cH = 0
	if base.B2i32(gx == cH)|base.B2i32(E == cH) != 0 {
		goto bQ
	}
	n = bf
bR:
	gA = m.G1
	if gA == 0 {
		goto bS
	}
	F = ac
bT:
	gC = m.G1
	if F != 0 {
		goto bU
	}
	cI = 1
bV:
	if cI != 0 {
		goto bW
	}
	ad = F
bX:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(E == 2) != 0 {
		goto bY
	}
bZ:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(E == 3) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if gM == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gW = m.G1
	if gW == 1 {
		f = ba
		g = aa
		h = bb
		i = 8
		goto a
	}
	bh = cK
	goto ao
bK:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bd = gj
	be = gm
	cG = gk
	bf = gl
	goto bL
c:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ag
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cK = 0
	goto o
bM:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	E = gu
	goto bN
bO:
	gw = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = gw
	goto bP
bQ:
	m.StepsLeft = b - 1
	gy = Fn2298(m, ac, 16923199, 24)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		ae = ac
		af = bf
		ag = 0
		goto c
	}
	n = gy
	goto bR
bS:
	gB = *(*int32)(unsafe.Add(a, _consts[51]))
	F = gB
	goto bT
bU:
	cI = gC
	goto bV
bW:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(E == 1) != 0 {
		goto b3
	}
	bg = F
b4:
	gG = m.G1
	if gG == 0 {
		goto b5
	}
b6:
	ad = bg
	goto bX
b3:
	m.StepsLeft = b - 1
	gE = Fn6212(m, 16810839, 7)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gF = m.G1
	if gF == cJ {
		ae = F
		af = n
		ag = cJ
		goto c
	}
	bg = gE
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[51])) = bg
	goto b6
bY:
	m.StepsLeft = b - 1
	gI = Fn6774(m, n, ad, be)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		ae = ad
		af = n
		ag = 2
		goto c
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2409(m, 0, n, bd)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ae = ad
		af = n
		ag = 3
		goto c
	}
	goto b1
b2:
	cK = n
	goto o
ap:
	gY = m.G1
	if gY == 2 {
		goto b7
	}
	bi = bh
b8:
	g5 = m.G1
	g6 = m.G1
	if g6 == 2 {
		goto b9
	}
	cL = 0
ca:
	if base.B2i32(g5 == 0)|base.B2i32(cL == 0) != 0 {
		goto cb
	}
cc:
	he = m.G1
	if he == 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 1 {
		f = bh
		g = aa
		h = bb
		i = 9
		goto a
	}
	goto aq
b7:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bi = g4
	goto b8
cf:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + cM
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bi
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cM
	goto ce
b9:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	cL = hc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2410(m, bi, 6, 10)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c8 = Fn5462(m, f, l, au, -1, bu)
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
	dg = Fn5462(m, f, l, aw, -1, aR)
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
	n = Fn8127(m, 12)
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
	bz = Fn8127(m, ax)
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
	ds = Fn5462(m, f, l, X, E, bP)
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
	j = Fn8127(m, 12)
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
	bX = Fn8127(m, aD)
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
	dG = Fn5462(m, f, l, aa, ak, cf)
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
	dL = Fn5462(m, f, l, aL, -1, co)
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
	dT = Fn5462(m, f, l, ac, ad, cs)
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
	d1 = Fn5462(m, f, l, bn, -1, cG)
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
func Fn5800(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bt, bu, bv, bw, bx, F, by, bz, bA, bB, bC, bD, c, aN, G int32
	var O, B, aO, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aP, P, Q int32
	var bN, Y, u, Z, bO, aQ, bP, aa, v, bQ, bR, R, S, bS, aR, bT int32
	var aS, bU, bV, ab, w, x, bW, aT, bX, bY, f, bZ, b0, b1, b2, b3 int32
	var b4, aU, b5, b6, ay, ac, b7, b8, b9, ca, cb, cc, cd, az, ce, aV int32
	var cf, cg, aA, ch, ci, aW, cj, aX, aY, ck, cl, cm, cn, co, cp, aZ int32
	var cq, cr, cs, a0, ct, cu, cv, a1, cw, a2, ad, T, cx, cy, cz, cA int32
	var cB, cC, cD, cE, H, cF, cG, cH, cI, cJ, cK, cL, a3, cM, cN, cO int32
	var a4, cP, cQ, cR, cS, cT, cU, a5, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, ae, c7, c8, c9, da, C, aB, U, a6, db, dc, dd int32
	var de, df, dg, dh, aC, di, dj, af, dk, ag, ah, dl, ai, dm, a7, dn int32
	var do, aD, dp, a8, a9, dq, aE, dr, ds, ba, dt, bb, du, bc, bd, be int32
	var dv, dw, dx, dy, dz, dA, aj, dB, dC, dD, bf, dE, aF, dF, ak, al int32
	var V, aG, am, dG, aH, an, aI, bg, aJ, dH, aK, bh, D, y, bi, bj int32
	var I, dI, E, z, dJ, dK, dL, dM, dN, bk, d, ao, bl, A, p, dO int32
	var J, dP, dQ, ap, dR, dS, dT, bm, dU, dV, bn, aL, dW, bo, aq, dX int32
	var ar, dY, dZ, d0, aM, d1, bp, K, d2, as, d3, d4, d5, L, d6, bq int32
	var d7, d8, d9, W, ea, eb, at, ec, br, ed, ee, ef, bs, o, q, r int32
	var s, t, eg, X, au, av, aw, ax, eh, ei, ej, g, h, i, j, k int32
	var l, ek, el, em, en, eo, ep, N, eq, er, es int32
	_ = ci
	n = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	c = l0
	aN = n
	G = n
	O = n
	B = n
	aO = n
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	e = n
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	P = aN
	Q = aO
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	u = P
	Z = O
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	aa = G
	v = Z
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	R = aa
	S = B
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	ab = u
	w = R
	x = S
v:
	bW = m.G1
	aT = 0
	if base.B2i32(bW == aT)|base.B2i32(e == aT) != 0 {
		goto w
	}
	f = ab
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	ad = c
	T = v
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aF = ad
F:
	dF = m.G1
	if dF == 0 {
		o = aF
		q = f
		r = w
		s = T
		t = x
		goto b
	}
	ak = aF
	al = f
	V = w
	aG = T
	am = x
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	aH = ak
	an = al
	aI = V
	bg = aG
	aJ = am
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	bh = bg
K:
	D = aH
	y = an
	bi = aI
	bj = bh
	I = aJ
L:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	E = bi
	z = bj
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	dM = m.G1
	if dM == 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
S:
	dN = m.G1
	if dN != 0 {
		goto T
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	bk = 0
U:
	d = D
	ao = y
	bl = E
	A = I
	p = bk
V:
	dO = m.G1
	if dO != 0 {
		goto W
	}
	J = ao & 1073760256
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	ap = ao
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bm = ap
ab:
	dU = m.G1
	if dU == 0 {
		goto ac
	}
	bn = bm
ad:
	aL = bn
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	aq = aL
ag:
	dX = m.G1
	if dX == 0 {
		goto ah
	}
	ar = aq
ai:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = J
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
am:
	bp = ar
	K = aM
an:
	d2 = m.G1
	if d2 != 0 {
		goto ao
	}
	as = Q + 14
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	L = as
ar:
	d6 = m.G1
	if p != 0 {
		goto as
	}
	bq = 1
at:
	if bq == 0 {
		goto au
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	W = L
aw:
	ea = m.G1
	if ea == 0 {
		goto ax
	}
	at = d
ay:
	ec = m.G1
	if at != 0 {
		goto az
	}
	br = 1
aA:
	if br != 0 {
		goto aB
	}
aC:
	ef = m.G1
	if ef != 0 {
		goto aD
	}
	bs = W
aE:
	o = bs
	q = W
	r = K
	s = p
	t = A
b:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = o
	au = q
	av = r
	aw = s
	ax = t
d:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	ej = m.G1
	if ej == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = by
	aN = bD
	G = bz
	O = bA
	B = bB
	aO = bC
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = Q
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
	m.StepsLeft = b
	return 0
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	e = bK
	goto l
m:
	bM = m.G0
	aP = bM - 16
	m.G0 = aP
	P = base.B2i32(c == 0)
	Q = aP
	goto n
o:
	if P != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	if c&3 != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 5 {
		X = c
		au = Y
		av = G
		aw = O
		ax = B
		goto d
	}
	u = Y
	Z = Y & 536870912
	goto p
q:
	if Z != 0 {
		o = c
		q = u
		r = G
		s = Z
		t = B
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = base.B2i32(aQ != bP)
	v = aQ
	goto r
s:
	if aa != 0 {
		aH = c
		an = u
		aI = aa
		bg = v
		aJ = B
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bR & 67633150
	S = base.B2i32(u&256 == 0)
	goto t
u:
	if S != 0 {
		ak = c
		al = u
		V = R
		aG = v
		am = S
		goto G
	}
	if R != 0 {
		o = c
		q = u
		r = R
		s = v
		t = S
		goto b
	}
	aR = c + 16
	if u&8192 != 0 {
		goto aJ
	}
	aS = aR
aK:
	bU = *(*int32)(unsafe.Add(a, _consts[46]))
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = bV
	w = aS
	x = bU
	goto v
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bT
	goto aK
w:
	m.StepsLeft = b - 1
	bX = Fn5801(m, v, w, ab, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = c
		h = ab
		i = w
		j = v
		k = x
		l = 0
		goto a
	}
	f = bX
	goto x
y:
	b0 = m.G1
	if b0 == 2 {
		goto aL
	}
	ay = f
	ac = c
aM:
	b7 = m.G1
	if b7 == 2 {
		goto aN
	}
	az = 0
aO:
	ce = m.G1
	aV = 0
	if base.B2i32(ce == aV)|base.B2i32(az == aV) != 0 {
		goto aP
	}
	aA = ac
aQ:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(az == 1) != 0 {
		goto aR
	}
e:
	a0 = 1
	ct = m.G1
	if ct == a0 {
		g = c
		h = f
		i = w
		j = v
		k = x
		l = a0
		goto a
	}
	goto z
aL:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ay = b5
	ac = b6
	goto aM
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aY
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ay
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	goto e
aN:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto aO
aP:
	m.StepsLeft = b - 1
	cf = Fn1843(m, ac)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aX = ac
		aY = 0
		goto f
	}
	aA = cf
	goto aQ
aR:
	m.StepsLeft = b - 1
	ci = Fn1872(m, ay, aA)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cj = m.G1
	if cj == aW {
		aX = aA
		aY = aW
		goto f
	}
	goto e
A:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = cv & -3145729
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = a1 | cw&3145728
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ad = a2
	T = a1
	goto B
C:
	cy = m.G1
	if cy == 2 {
		goto aS
	}
	H = f
aT:
	cF = m.G1
	if cF == 2 {
		goto aU
	}
	a3 = 0
aV:
	cM = m.G1
	if cM == 0 {
		goto aW
	}
aX:
	cO = m.G1
	a4 = 0
	if base.B2i32(cO == a4)|base.B2i32(a3 == a4) != 0 {
		goto aY
	}
c:
	c0 = m.G1
	if c0 == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 2
		goto a
	}
	goto D
aS:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = cE
	goto aT
aZ:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a5
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = H
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + a5
	goto c
aU:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a3 = cL
	goto aV
aW:
	if H == 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cN&8 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6705(m, H)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aZ
	}
	goto c
E:
	c2 = m.G1
	if c2 == 2 {
		goto a0
	}
	C = f
	aB = n
	U = n
	a6 = n
a1:
	db = m.G1
	if db == 2 {
		goto a2
	}
	aC = n
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	ag = aB
	ah = a6
a5:
	dl = m.G1
	if dl == 0 {
		goto a6
	}
	ai = ag
a7:
	dm = m.G1
	a7 = 0
	if base.B2i32(dm == a7)|base.B2i32(aC == a7) != 0 {
		goto a8
	}
	aD = U
a9:
	dp = m.G1
	if dp == 0 {
		goto ba
	}
bb:
	a8 = ai
	a9 = aD
bc:
	dq = m.G1
	if dq != 0 {
		goto bd
	}
	aE = ah + 14
be:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto bf
	}
	bb = C
bg:
	du = m.G1
	if du == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 3
		goto a
	}
	aF = bf
	goto F
a0:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	C = c7
	aB = c9
	U = da
	a6 = c8
	goto a1
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bf = 0
	goto g
a2:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto a3
a4:
	dj = m.G0
	af = dj - 16
	m.G0 = af
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(af)+14)) = uint8(aB)
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = base.B2i32(0 <= dk)
	ah = af
	goto a5
a6:
	if ag != 0 {
		a8 = ag
		a9 = U
		goto bc
	}
	ai = C + 20
	goto a7
a8:
	m.StepsLeft = b - 1
	dn = Fn5803(m, C)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bc = ai
		bd = U
		be = 0
		goto h
	}
	aD = dn
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	goto bb
bd:
	aE = a8
	goto be
bf:
	m.StepsLeft = b - 1
	ds = Fn5787(m, 18651696, C, aE)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dt = m.G1
	if dt == ba {
		bc = aE
		bd = a9
		be = ba
		goto h
	}
	bb = ds
	goto bg
bh:
	m.G0 = ah + 16
	bf = bb
	goto g
H:
	if V != 0 {
		D = ak
		y = al
		bi = V
		bj = aG
		I = am
		goto L
	}
	d = ak
	ao = al
	bl = V
	A = am
	p = 1
	goto V
J:
	aK = an & 256
	if aK != 0 {
		o = aH
		q = an
		r = aI
		s = aK
		t = aJ
		goto b
	}
	bh = aK
	goto K
M:
	E = y & 8192
	z = y & 2048
	goto N
O:
	if E != 0 {
		goto S
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6705(m, D)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = D
		h = y
		i = E
		j = z
		k = I
		l = 4
		goto a
	}
	goto R
T:
	bk = z
	goto U
W:
	J = bl
	goto X
Y:
	if J != 0 {
		aL = ao
		goto ae
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = Fn5802(m, d, ap)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = d
		h = ap
		i = J
		j = p
		k = A
		l = 5
		goto a
	}
	bm = dS
	goto ab
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = dV
	goto ad
af:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(bo)
	aq = base.B2i32(bo <= aL)
	goto ag
ah:
	if aq != 0 {
		bp = aq
		K = J
		goto an
	}
	ar = d + 20
	goto ai
aj:
	m.StepsLeft = b - 1
	dZ = Fn5803(m, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = d
		h = ar
		i = J
		j = p
		k = A
		l = 6
		goto a
	}
	aM = dZ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM
	goto am
ao:
	as = bp
	goto ap
aq:
	m.StepsLeft = b - 1
	d4 = Fn5787(m, 18651696, d, as)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = d
		h = as
		i = K
		j = p
		k = A
		l = 7
		goto a
	}
	L = d4
	goto ar
as:
	bq = d6
	goto at
au:
	o = L
	q = L
	r = K
	s = p
	t = A
	goto b
av:
	m.StepsLeft = b - 1
	d8 = Fn5804(m, d, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = L
		i = K
		j = p
		k = A
		l = 8
		goto a
	}
	W = d8
	goto aw
ax:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	at = eb & 8
	goto ay
az:
	br = ec
	goto aA
aB:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 9) != 0 {
		goto bi
	}
bj:
	goto aC
bi:
	m.StepsLeft = b - 1
	Fn6705(m, W)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = at
		h = W
		i = K
		j = p
		k = A
		l = 9
		goto a
	}
	goto bj
aD:
	bs = at
	goto aE
aF:
	m.G0 = Q + 16
	m.StepsLeft = b
	return o
aG:
	m.StepsLeft = b - 1
	Fn2272(m, X, 5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = X
		h = au
		i = av
		j = aw
		k = ax
		l = 10
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bn, bo, bp, bq, br, v, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, b, K, aa, aM, S, r, s, L, aN, t, u, bD, bE, bF int32
	var bG, bH, bI, bJ, f, bK, bL, aO, T, U, bM, bN, aP, bO, bP, aQ int32
	var e, bQ, bR, aR, bS, ab, bT, bU, bV, N, aS, bW, O, bX, bY, bZ int32
	var b0, aT, d, b1, b2, V, b3, aU, b4, at, b5, b6, b7, b8, b9, ca int32
	var cb, A, cc, cd, ce, cf, cg, ch, ci, ac, cj, aV, au, aW, ck, cl int32
	var aX, cm, cn, aY, co, cp, cq, av, cr, cs, ct, cu, cv, aZ, cw, cx int32
	var cy, cz, cA, cB, cC, x, cD, cE, a0, cF, cG, ad, W, aw, X, cH int32
	var a1, a2, ae, af, cI, a3, cJ, cK, cL, a4, ag, cM, a5, a6, cN, cO int32
	var ax, a7, cP, a8, a9, ay, ah, cQ, cR, P, Q, C, D, cS, ba, B int32
	var Y, cT, cU, bb, bc, ai, aj, ak, cV, bd, cW, cX, cY, be, al, cZ int32
	var bf, bg, bh, bi, c0, c1, az, am, bj, bk, G, E, an, y, H, I int32
	var c2, c3, ao, aA, c4, c5, c6, aB, c7, bl, J, aC, aD, c8, F, c9 int32
	var da, db, R, dc, dd, de, ap, df, dg, dh, di, aq, dj, dk, bm, dl int32
	var Z, aE, aF, ar, aG, aH, aI, dm, dn, as, do, dp, dq, aJ, aK, aL int32
	var dr, ds, g, h, i, j, k, l, n, o, p, q, dt, du, dv, dw int32
	var dx, dy, w, dz, dA, dB int32
	z = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	b = l0
	K = l1
	aa = l2
	aM = z
	S = z
	r = z
	s = z
	L = z
	aN = z
	t = z
	u = z
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	f = z
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	T = aM
	U = aN
p:
	bM = m.G1
	if bM|T != 0 {
		goto q
	}
	e = K >> 1
r:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	ab = T
t:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	N = ab
v:
	aS = 1
	bW = m.G1
	if bW != 0 {
		goto w
	}
	O = base.B2i32(N&aS == 0)
x:
	bX = m.G1
	if O|bX == 0 {
		d = N >> (uint(aS) % 32)
		goto y
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aT = L
A:
	d = aT
y:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	V = N
C:
	b3 = m.G1
	if V != 0 {
		goto D
	}
	aU = 1
E:
	if aU == 0 {
		P = V
		Q = O
		C = r
		D = s
		goto c
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	ad = V
	W = O
	aw = r
	X = s
I:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	ae = ad
	af = aw
K:
	cI = m.G1
	if af != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
	ag = ae
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	a8 = ag
	a9 = af
Q:
	ay = a8
	ah = a9
R:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	P = ay
	Q = W
	C = ah
	D = X
c:
	cS = m.G1
	if cS == 0 {
		goto U
	}
	B = P
	Y = Q
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	ai = Y
	aj = C
	ak = D
X:
	cV = m.G1
	if ak != 0 {
		goto Y
	}
	bd = 1
Z:
	if bd != 0 {
		goto aa
	}
	al = aj
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	G = e
	E = ai
	an = al
	y = ak
	H = t
	I = u
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ao = B
	aA = an
af:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	aB = G
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	J = aB
	aC = ao
	aD = aA
aj:
	c8 = m.G1
	if c8 != 0 {
		goto ak
	}
	F = aC + E
al:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 9) != 0 {
		goto am
	}
	R = aD
an:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	ap = E
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
ar:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
	aq = J
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Z = aq
	aE = F
	aF = ap
	ar = R
	aG = y
	aH = H
	aI = I
g:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	as = b
aw:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	aJ = as
	aK = Z
	aL = ar
h:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
b:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 44
	br = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+24))
	by = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = bs
	K = bC
	aa = bt
	aM = bu
	S = bv
	r = bw
	s = bx
	L = by
	aN = bz
	t = bA
	u = bB
	goto l
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = q
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = p
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 44
	m.StepsLeft = c
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto n
o:
	bL = m.G0
	aO = bL - 16
	m.G0 = aO
	T = base.B2i32(K&1 == 0)
	U = aO
	goto p
q:
	bN = m.G1
	aP = 0
	if base.B2i32(bN == aP)|base.B2i32(f == aP) != 0 {
		goto aC
	}
	aQ = K
aD:
	e = aQ
	goto r
aC:
	m.StepsLeft = c - 1
	bO = Fn4175(m, K)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		g = b
		h = K
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 0
		goto a
	}
	aQ = bO
	goto aD
s:
	m.StepsLeft = c - 1
	bR = Fn4372(m, aa)
	a = m.M
	c = m.StepsLeft
	aR = 1
	bS = m.G1
	if bS == aR {
		g = b
		h = e
		i = T
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = aR
		goto a
	}
	ab = bR
	goto t
u:
	m.StepsLeft = c - 1
	bU = Fn4234(m, ab, 511)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = b
		h = e
		i = ab
		j = S
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 2
		goto a
	}
	N = bU
	goto v
w:
	O = S
	goto x
z:
	m.StepsLeft = c - 1
	bZ = Fn4175(m, N)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = b
		h = e
		i = N
		j = O
		k = r
		l = s
		n = L
		o = t
		p = u
		q = 3
		goto a
	}
	aT = bZ
	goto A
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	V = base.B2i32(b2&1074288640 == 0)
	goto C
D:
	aU = b3
	goto E
F:
	at = 0
	b5 = m.G1
	if b5 == 2 {
		goto aE
	}
	A = b
aF:
	cc = m.G1
	if cc == 2 {
		goto aG
	}
	ac = at
aH:
	cj = m.G1
	if cj == 0 {
		goto aI
	}
	au = at
	aW = at
aJ:
	ck = m.G1
	if ck == 0 {
		goto aK
	}
aL:
	cl = m.G1
	aX = 0
	if base.B2i32(cl == aX)|base.B2i32(ac == aX) != 0 {
		goto aM
	}
d:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(ac == 1) != 0 {
		goto aN
	}
aO:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ac == 2) != 0 {
		goto aP
	}
e:
	cB = m.G1
	if cB == 1 {
		g = b
		h = e
		i = V
		j = O
		k = r
		l = s
		n = d
		o = t
		p = u
		q = 4
		goto a
	}
	goto G
aE:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	A = cb
	goto aF
f:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = av
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aZ
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = A
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aZ
	goto e
aG:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ac = ci
	goto aH
aI:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV&542720 == 0 {
		goto e
	}
	au = aV
	aW = base.B2i32(A == 0)
	goto aJ
aK:
	if aW != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	if au&16415 != 16389 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = au & -16411
	goto aL
aM:
	m.StepsLeft = c - 1
	Fn2381(m, A)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		av = 0
		goto f
	}
	goto d
aN:
	m.StepsLeft = c - 1
	Fn5870(m, A)
	a = m.M
	c = m.StepsLeft
	aY = 1
	co = m.G1
	if co == aY {
		av = aY
		goto f
	}
	goto aO
aP:
	m.StepsLeft = c - 1
	Fn5871(m, A)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = 2
		goto f
	}
	goto e
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = base.B2i32(x&8192 == 0)
	if x&8192 == 0 {
		P = x
		Q = cD
		C = r
		D = s
		goto c
	}
	cE = base.B2i32(b == 0)
	if b == 0 {
		P = x
		Q = cE
		C = r
		D = s
		goto c
	}
	a0 = b & 3
	if a0 != 0 {
		P = x
		Q = a0
		C = r
		D = s
		goto c
	}
	cF = base.B2i32(x&1073745920 == 0)
	if x&1073745920 == 0 {
		P = x
		Q = cF
		C = r
		D = s
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ad = x
	W = cG
	aw = 1
	X = base.B2i32(uint32(x&532676608) < 12582912)
	goto I
J:
	if X != 0 {
		ay = ad
		ah = aw
		goto R
	}
	a1 = 127
	a2 = int32(uint32(ad)>>22) & a1
	ae = a2
	af = base.B2i32(a2 != a1)
	goto K
L:
	a3 = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	a4 = ae
aR:
	ag = a4
	goto O
aQ:
	m.StepsLeft = c - 1
	cK = Fn1843(m, b)
	a = m.M
	c = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = b
		h = e
		i = ae
		j = W
		k = af
		l = X
		n = d
		o = t
		p = u
		q = 5
		goto a
	}
	a4 = cK
	goto aR
P:
	a5 = 0
	if ag < a5 {
		ax = a5
		goto i
	}
	a6 = ag & 16777215
	cN = *(*int32)(unsafe.Add(a, _consts[2]))
	if cN <= a6 {
		ax = 0
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[3])))
	ax = cO
i:
	a7 = ax + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto Q
S:
	m.StepsLeft = c - 1
	Fn5795(m, b, W, 0, ah)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = b
		h = e
		i = ay
		j = W
		k = ah
		l = X
		n = d
		o = t
		p = u
		q = 6
		goto a
	}
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = ba
	Y = base.B2i32(e < 0-ba)
	goto V
W:
	if Y != 0 {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	if B <= e {
		Z = e
		aE = B
		aF = Y
		ar = C
		aG = D
		aH = t
		aI = u
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = 127
	bc = int32(uint32(cU)>>22) & bb
	ai = e >> 31 & B
	aj = bc
	ak = base.B2i32(bc != bb)
	goto X
Y:
	bd = cV
	goto Z
aa:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto aS
	}
	be = aj
aT:
	al = be
	goto ab
aS:
	m.StepsLeft = c - 1
	cX = Fn1843(m, b)
	a = m.M
	c = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = b
		h = e
		i = B
		j = ai
		k = aj
		l = ak
		n = d
		o = t
		p = u
		q = 7
		goto a
	}
	be = cX
	goto aT
ac:
	bf = e + ai
	bg = b + 16
	bh = 0
	if al < bh {
		az = bh
		goto j
	}
	bi = al & 16777215
	c0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if c0 <= bi {
		az = 0
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[3])))
	az = c1
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am&8192 != 0 {
		bj = am & 3145728
		bk = *(*int32)(unsafe.Add(a, uint32(bg)))
		G = bk + bf
		E = bk
		an = am
		y = az
		H = bj
		I = base.B2i32(bj == 2097152)
		goto ad
	}
	aJ = b
	aK = bf + bg
	aL = am
	goto h
ae:
	if I != 0 {
		J = G
		aC = B
		aD = an
		goto aj
	}
	if H != 1048576 {
		aJ = b
		aK = G
		aL = an
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(d)
	c3 = base.B2i32(d&128 == 0)
	if d&128 == 0 {
		goto b
	}
	ao = B + E
	aA = c3
	goto af
ag:
	m.StepsLeft = c - 1
	c5 = Fn1884(m, G, ao, y)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = b
		h = G
		i = ao
		j = E
		k = aA
		l = y
		n = d
		o = H
		p = I
		q = 8
		goto a
	}
	aB = c5
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aB <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b))) = bl&-3145729 | 2097152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bl | 3145728
	goto b
ak:
	F = aC
	goto al
am:
	m.StepsLeft = c - 1
	da = Fn5384(m, y, E, J, F)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = b
		h = J
		i = F
		j = E
		k = aD
		l = y
		n = d
		o = H
		p = I
		q = 9
		goto a
	}
	R = da
	goto an
ao:
	m.StepsLeft = c - 1
	dd = Fn1884(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = b
		h = J
		i = F
		j = E
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 10
		goto a
	}
	ap = dd
	goto ap
aq:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d)
	goto ar
as:
	m.StepsLeft = c - 1
	dh = Fn1884(m, R, F, y)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = b
		h = J
		i = F
		j = ap
		k = R
		l = y
		n = d
		o = H
		p = I
		q = 11
		goto a
	}
	aq = dh
	goto at
au:
	if aq <= 0 {
		goto aU
	}
	if d&128 != 0 {
		goto aV
	}
	bm = 0
aW:
	if bm != 0 {
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dl & -3145729
	goto b
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk | 3145728
	goto b
aV:
	bm = base.B2i32(aq == ap)
	goto aW
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	dn = *(*int32)(unsafe.Add(a, _consts[7]))
	as = dn
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2269(m, as, 16844579, U)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = as
		h = Z
		i = aE
		j = aF
		k = ar
		l = aG
		n = d
		o = aH
		p = aI
		q = 12
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL & -3145729
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(d)
	goto b
aB:
	m.G0 = U + 16
	m.StepsLeft = c
	return aa
}
func Fn6106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cU, cV, cW, cX, cY, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, o, aK, d, bI, W, aq, bJ, O, H, I, J, K int32
	var L, dc, dd, de, df, dg, dh, di, i, dj, dk, bK, dl, p, c, dm int32
	var dn, X, do, bL, dp, dq, aL, dr, Y, ar, ds, bM, dt, bN, bO, du int32
	var aM, aN, P, dv, Q, dw, dx, dy, dz, dA, Z, dB, dC, dD, dE, dF int32
	var aO, aP, aa, bP, bQ, dG, dH, dI, dJ, dK, dL, dM, aQ, dN, dO, aR int32
	var bR, dP, aS, bS, as, dQ, dR, at, dS, bT, bU, dT, dU, aT, dV, dW int32
	var dX, dY, aU, dZ, d0, bV, d1, bW, d2, bX, bY, bZ, d3, d4, d5, d6 int32
	var d7, d8, ab, d9, ea, eb, b0, b1, ec, ac, ed, b2, au, f, aV, ee int32
	var b3, b4, b5, j, b6, R, N, aW, E, b7, av, aX, aY, ef, b8, b9 int32
	var aZ, aw, ad, a0, eg, eh, ei, F, ej, ca, cb, ek, cc, ax, ay, G int32
	var k, l, el, em, en, n, eo, ae, ep, eq, a1, cd, a2, a3, a4, ce int32
	var cf, az, a5, a6, er, es, et, S, aA, a7, eu, cg, ch, aB, ci, T int32
	var af, U, ag, ev, ew, ah, ai, ex, ey, ez, a8, eA, eB, a9, aj, aC int32
	var ak, aD, V, al, aE, am, an, ao, eC, eD, aF, eE, eF, eG, ap, eH int32
	var cj, eI, eJ, ba, bb, bc, aG, bd, be, aH, eK, ck, cl, bf, cm, cn int32
	var co, cp, cq, bg, bh, bi, bj, bk, bl, bm, aI, bn, bo, bp, eL, bq int32
	var cr, br, bs, cs, ct, eM, cu, cv, cw, cx, cy, cz, bt, cA, cB, cC int32
	var cD, cE, cF, eN, cG, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, eO, eP, aJ, eQ, eR, eS, bH, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, eT, eU, eV, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, eW, eX, eY, eZ, e0, e1, g, e2, e3 int32
	var e4 int32
	h = 0
	cU = m.G1
	if cU == 2 {
		goto f
	}
	o = l0
	aK = l1
	d = l2
	bI = h
	W = h
	aq = h
	bJ = h
	O = h
	H = h
	I = h
	J = h
	K = h
	L = h
g:
	dc = m.G1
	if dc == 2 {
		goto h
	}
	i = h
i:
	dj = m.G1
	if dj == 0 {
		goto j
	}
	p = bI
	c = bJ
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	X = aK
m:
	do = m.G1
	bL = 0
	if base.B2i32(do == bL)|base.B2i32(i == bL) != 0 {
		goto n
	}
	aL = aq
o:
	dr = m.G1
	if dr == 0 {
		cw = o
		cx = X
		cy = p
		cz = W
		bt = aL
		cA = O
		cB = H
		cC = I
		cD = J
		cE = K
		cF = L
		goto p
	}
	Y = X
	ar = aL
q:
	ds = m.G1
	if ds == 0 {
		goto r
	}
	aN = o
	P = W
s:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	ac = aN
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	au = p
	f = ar
	aV = O
w:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	b3 = au
	b4 = aV
	b5 = I
	j = J
y:
	b6 = ac
	R = Y
	N = b3
	aW = P
	E = b4
	b7 = H
	av = b5
	aX = K
	aY = L
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = m.G1
	if ef == 0 {
		goto A
	}
	aw = b6
	ad = aW
	a0 = b7
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	F = aw
D:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ax = ad
	ay = a0
	G = av
	k = aX
	l = aY
F:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	n = ax
H:
	eo = m.G1
	if eo != 0 {
		goto I
	}
	ae = base.B2i32(n < 0)
J:
	ep = m.G1
	if ep == 0 {
		goto K
	}
	az = F
	a5 = R
	a6 = N
L:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	S = az
	aA = a5
	a7 = a6
P:
	eu = m.G1
	if eu == 0 {
		goto Q
	}
	T = a7
	af = n
	U = E
	ag = ae
R:
	ev = m.G1
	if ev == 0 {
		goto S
	}
	ah = S
	ai = aA
T:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	a8 = f
V:
	eA = m.G1
	if eA == 0 {
		goto W
	}
	a9 = ah
	aj = ai
	aC = T
	ak = af
	aD = a8
	V = U
	al = ag
	aE = G
	am = j
	an = k
	ao = l
b:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	aF = a9
Y:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
	ap = aD
aa:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
	cm = aF
	cn = aC
	co = ak
	cp = V
	cq = aE
ac:
	bg = cm
	bh = aj
	bi = cn
	bj = co
	bk = ap
	bl = cp
	bm = al
	aI = cq
	bn = am
	bo = an
	bp = ao
c:
	eL = m.G1
	if eL == 0 {
		goto ad
	}
	cu = bg
	cv = bi
ae:
	cw = cu
	cx = bh
	cy = cv
	cz = bj
	bt = bk
	cA = bl
	cB = bm
	cC = aI
	cD = bn
	cE = bo
	cF = bp
p:
	eN = m.G1
	if eN == 0 {
		goto af
	}
	cG = cw
	bu = cx
	bv = d
	bw = cy
	bx = cz
	by = bt
	bz = c
	bA = cA
	bB = i
	bC = cB
	bD = cC
	bE = cD
	bF = cE
	bG = cF
ag:
	eO = m.G1
	if eO == 0 {
		goto ah
	}
	aJ = cG
ai:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bB == 7) != 0 {
		goto aj
	}
ak:
	eS = m.G1
	if eS == 0 {
		goto al
	}
	bH = aJ
	cH = bu
	cI = bv
	cJ = bw
	cK = bx
	cL = by
	cM = bz
	cN = bA
	cO = bB
	cP = bC
	cQ = bD
	cR = bE
	cS = bF
	cT = bG
am:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(cO == 8) != 0 {
		goto an
	}
ao:
	eV = m.G1
	if eV == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 52
	cY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	da = *(*int32)(unsafe.Add(a, uint32(e)+48))
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = cZ
	aK = db
	d = c0
	bI = c1
	W = c2
	aq = c4
	bJ = c3
	O = c5
	H = c6
	I = c7
	J = c8
	K = c9
	L = da
	goto g
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = D
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = C
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 52
	m.StepsLeft = b
	return 0
h:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	i = di
	goto i
j:
	dk = m.G0
	bK = dk - 16
	m.G0 = bK
	dl = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = dl
	c = bK
	goto k
l:
	if p != 0 {
		Y = aK
		ar = aq
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, _consts[5]))
	X = dn
	goto m
n:
	m.StepsLeft = b - 1
	dp = Fn5831(m, X, o)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		q = o
		r = X
		s = d
		t = p
		u = W
		v = aq
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = 0
		goto a
	}
	aL = dp
	goto o
r:
	if 2147483628 <= p {
		cG = o
		bu = Y
		bv = d
		bw = p
		bx = W
		by = ar
		bz = c
		bA = O
		bB = i
		bC = H
		bD = I
		bE = J
		bF = K
		bG = L
		goto ag
	}
	bM = o + 16
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bN = 0
	bO = base.B2i32(dt&32 == bN)
	if bO == bN {
		goto aq
	}
	aM = bM
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM
	aN = bO
	P = aM
	goto s
aq:
	du = *(*int32)(unsafe.Add(a, uint32(bM)))
	aM = du
	goto ar
t:
	Q = 0
	dw = m.G1
	if dw == 2 {
		goto as
	}
	aO = Q
	aP = Q
	aa = 18004452
	bP = Q
	bQ = Q
at:
	dG = m.G1
	if dG == 2 {
		goto au
	}
	aQ = Q
av:
	dN = m.G1
	if dN == 0 {
		goto aw
	}
	aS = bP
	bS = Q
	as = bQ
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	at = aO
az:
	dS = m.G1
	bT = 0
	if base.B2i32(dS == bT)|base.B2i32(aQ == bT) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	aT = at
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aU = as
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aQ == 1) != 0 {
		goto aG
	}
	bW = aa
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = 1
	ec = m.G1
	if ec == b1 {
		q = aN
		r = Y
		s = d
		t = p
		u = P
		v = ar
		w = c
		x = O
		y = H
		z = I
		A = J
		B = K
		C = L
		D = b1
		goto a
	}
	ac = b0
	goto u
as:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 20
	dA = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aO = dB
	aP = dC
	aa = dD
	bP = dF
	bQ = dE
	goto at
e:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bZ
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aS
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	b0 = 0
	goto d
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aQ = dM
	goto av
aw:
	dO = m.G0
	aR = dO - 16
	m.G0 = aR
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aa+60))))
	aS = aR
	bS = base.B2i32(dP&2 == 0)
	as = bR
	goto ax
ay:
	if bS != 0 {
		aT = aO
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, _consts[38]))
	at = dR
	goto az
aA:
	bU = 0
	m.StepsLeft = b - 1
	Fn2269(m, at, 16886377, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bX = at
		bY = as
		bZ = bU
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+328)))
	aU = dY
	goto aF
aG:
	m.StepsLeft = b - 1
	d0 = Fn2747(m, aU, aT, 0, aP, aa, 24)
	a = m.M
	b = m.StepsLeft
	bV = 1
	d1 = m.G1
	if d1 == bV {
		bX = aT
		bY = aU
		bZ = bV
		goto e
	}
	bW = d0
	goto aH
aI:
	m.G0 = aS + 16
	b0 = bW
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	b2 = p + P
	au = base.B2i32(uint32(b2) <= uint32(P))
	f = b2
	aV = 0
	goto w
x:
	if au != 0 {
		a9 = ac
		aj = Y
		aC = au
		ak = P
		aD = f
		V = aV
		al = H
		aE = I
		am = J
		an = K
		ao = L
		goto b
	}
	b3 = 1
	b4 = 0
	b5 = ac + 20
	j = d - -64
	goto y
A:
	b8 = f - aW
	b9 = base.I32_div_u_s(int32(2147483627), N)
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	aZ = N*b8 + 20
aK:
	aw = aZ + 12
	ad = aZ
	a0 = b9
	goto B
aJ:
	aZ = 2147483647
	goto aK
C:
	m.StepsLeft = b - 1
	eh = Fn2867(m, aw)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = aw
		r = R
		s = d
		t = N
		u = ad
		v = f
		w = c
		x = E
		y = a0
		z = av
		A = j
		B = aX
		C = aY
		D = 2
		goto a
	}
	F = eh
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	ca = F + 8
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = 12
	ek = *(*int32)(unsafe.Add(a, uint32(j)))
	cc = F + cb
	ax = cc + ad
	ay = cc
	G = ca
	k = c + cb
	l = ek
	goto F
G:
	m.StepsLeft = b - 1
	em = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, R, k, f, ay, ax, d)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		q = F
		r = R
		s = d
		t = N
		u = ax
		v = f
		w = c
		x = E
		y = ay
		z = G
		A = j
		B = k
		C = l
		D = 3
		goto a
	}
	n = em
	goto H
I:
	ae = ay
	goto J
K:
	if base.B2i32(ae == 0)&base.B2i32(n <= E^2147483647) != 0 {
		S = F
		aA = R
		a7 = N
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = eq + 20
	cd = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	if cd != 0 {
		goto aL
	}
	a4 = a1
aM:
	ce = *(*int32)(unsafe.Add(a, _consts[9]))
	cf = base.B2i32(n < 0)
	if n < 0 {
		bH = ce
		cH = cf
		cI = d
		cJ = a4
		cK = n
		cL = f
		cM = c
		cN = E
		cO = i
		cP = ae
		cQ = G
		cR = j
		cS = k
		cT = l
		goto am
	}
	az = ce
	a5 = cf
	a6 = a4
	goto L
aL:
	a2 = cd
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	m.StepsLeft = b - 1
	Fn2888(m, a2)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		a2 = a3
		goto aN
	}
	a4 = a3
	goto aM
M:
	m.StepsLeft = b - 1
	Fn2269(m, az, 16846915, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		q = az
		r = a5
		s = d
		t = a6
		u = n
		v = f
		w = c
		x = E
		y = ae
		z = G
		A = j
		B = k
		C = l
		D = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = n
	cg = a7 + 1
	ch = n + E
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ci = base.B2i32(uint32(aB) < uint32(f))
	if uint32(aB) < uint32(f) {
		b6 = S
		R = aA
		N = cg
		aW = aB
		E = ch
		b7 = ci
		av = G
		aX = k
		aY = l
		goto z
	}
	T = cg
	af = aB
	U = ch
	ag = ci
	goto R
S:
	if T != 2 {
		a9 = S
		aj = aA
		aC = T
		ak = af
		aD = f
		V = U
		al = ag
		aE = G
		am = j
		an = k
		ao = l
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = S + 12
	ai = ew
	goto T
U:
	m.StepsLeft = b - 1
	ey = Fn5801(m, ai, ah, U, d)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		q = ah
		r = ai
		s = d
		t = T
		u = af
		v = f
		w = c
		x = U
		y = ag
		z = G
		A = j
		B = k
		C = l
		D = 5
		goto a
	}
	a8 = ey
	goto V
W:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = ah
	bh = ai
	bi = T
	bj = af
	bk = a8
	bl = U
	bm = ag
	aI = eB
	bn = j
	bo = k
	bp = l
	goto c
X:
	eD = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = eD
	goto Y
Z:
	m.StepsLeft = b - 1
	eF = Fn5801(m, aF, 0, V, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = aF
		r = aj
		s = d
		t = aC
		u = ak
		v = aD
		w = c
		x = V
		y = al
		z = aE
		A = am
		B = an
		C = ao
		D = 6
		goto a
	}
	ap = eF
	goto aa
ab:
	cj = ap + 16
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if eI&32 != 0 {
		goto aO
	}
	ba = cj
aP:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+20)))
	if bc == 0 {
		bg = bc
		bh = aj
		bi = ba
		bj = ak
		bk = ap
		bl = V
		bm = al
		aI = bb
		bn = am
		bo = an
		bp = ao
		goto c
	}
	aG = bc
	bd = ba
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = aG + 4
	aH = *(*int32)(unsafe.Add(a, uint32(be)))
	if aH != 0 {
		goto aR
	}
	ck = 0
aS:
	cl = ck + bd
	bf = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if bf != 0 {
		aG = bf
		bd = cl
		goto aQ
	}
	cm = bf
	cn = cl
	co = aH
	cp = be
	cq = bb
	goto ac
aO:
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ba = eJ
	goto aP
aR:
	if aH != 0 {
		goto aT
	}
aU:
	eK = *(*int32)(unsafe.Add(a, uint32(be)))
	ck = eK
	goto aS
aT:
	base.MemoryCopy(m, bd, aG+12, aH)
	goto aU
ad:
	bq = aI + 20
	cr = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	if cr != 0 {
		goto aV
	}
	cs = bq
aW:
	ct = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ct
	eM = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = eM
	cv = cs
	goto ae
aV:
	br = cr
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	Fn2888(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		br = bs
		goto aX
	}
	cs = bs
	goto aW
af:
	m.G0 = c + 16
	m.StepsLeft = b
	return bt
ah:
	eP = *(*int32)(unsafe.Add(a, _consts[9]))
	aJ = eP
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16846915, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		q = aJ
		r = bu
		s = bv
		t = bw
		u = bx
		v = by
		w = bz
		x = bA
		y = bC
		z = bD
		A = bE
		B = bF
		C = bG
		D = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2269(m, bH, 16874373, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		q = bH
		r = cH
		s = cI
		t = cJ
		u = cK
		v = cL
		w = cM
		x = cN
		y = cP
		z = cQ
		A = cR
		B = cS
		C = cT
		D = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c5, c6, c7, c8, c9, k, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, d, g, c, bw, bx, aE, by, V, u, h, i, dl, dm, dn int32
	var do, dp, dq, dr, p, ds, dt, bz, bA, ah, aF, du, bB, a3, dv, bC int32
	var bD, W, l, e, dw, aG, aH, aI, dx, bE, dy, bF, dz, dA, dB, bG int32
	var q, dC, ai, dD, Q, a4, bH, a5, bI, bJ, bK, bL, bM, X, bN, bO int32
	var bP, R, a6, bQ, a7, bR, bS, bT, bU, bV, Y, bW, bX, bY, bZ, dE int32
	var a8, f, dF, S, b0, dG, dH, b1, a9, dI, b2, aJ, dJ, aK, dK, b3 int32
	var aj, Z, b4, dL, dM, K, dN, ba, dO, L, dP, b5, b6, b7, aL, aM int32
	var bb, bc, bd, dQ, b8, b9, dR, dS, ak, r, s, dT, dU, N, dV, ca int32
	var cb, dW, dX, cc, be, cd, dY, ce, cf, dZ, cg, ch, T, aN, bf, U int32
	var d0, d1, aO, ci, bg, cj, ck, cl, cm, cn, aa, co, cp, cq, d2, aP int32
	var O, bh, d3, d4, d5, aQ, cr, d6, bi, ab, ac, d7, cs, d8, d9, ea int32
	var eb, ec, ct, ed, ee, al, cu, ef, eg, eh, ei, ej, ek, el, cv, em int32
	var en, bj, eo, cw, ep, eq, cx, er, es, et, eu, ev, ew, ex, cy, ey int32
	var ez, eA, cz, eB, aR, eC, eD, eE, aS, eF, eG, eH, eI, j, n, P int32
	var v, w, x, eJ, aT, eK, cA, cB, aU, aV, cC, ad, cD, aW, eL, bk int32
	var eM, eN, cE, aX, ae, eO, bl, bm, eP, eQ, aY, eR, cF, bn, cG, cH int32
	var bo, bp, bq, br, bs, bt, eS, eT, eU, cI, cJ, af, cK, bu, cL, cM int32
	var cN, cO, cP, ag, cQ, cR, cS, cT, am, an, ao, ap, aq, ar, as, at int32
	var au, eV, av, aw, ax, ay, az, aA, aB, aC, aD, eW, eX, eY, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, eZ, e0, bv, e1, e2, e3, y int32
	var z, A, B, C, D, E, F, G, H, I, J, e4, e5, e6, e7, e8 int32
	var e9, o, fa, fb, fc int32
	var aZ, a0, a1, a2 int64
	t = 0
	c5 = m.G1
	if c5 == 2 {
		goto p
	}
	d = l0
	g = l1
	c = l2
	bw = t
	bx = t
	aE = t
	by = t
	V = t
	u = t
	h = t
	i = t
q:
	dl = m.G1
	if dl == 2 {
		goto r
	}
	p = t
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	W = bw
	l = bx
	e = by
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	aH = W
	aI = aE
w:
	dx = m.G1
	if aH != 0 {
		goto x
	}
	bE = 1
y:
	if bE != 0 {
		goto z
	}
	q = aI
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	ai = q & 1040384
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	a8 = ai
	f = V
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	bb = a8
	bc = l
	bd = u
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	ak = bb
	r = bc
	s = bd
c:
	dT = m.G1
	if dT == 0 {
		goto K
	}
	cg = ak
	ch = q
L:
	T = cg
	aN = r
	bf = ch
	U = s
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	aP = d
	O = g
	bh = bf
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	bi = aP
	ab = aN
	ac = bh
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	aR = bi
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(p == 4) != 0 {
		goto V
	}
	aS = aR
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
Y:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 5) != 0 {
		goto Z
	}
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	j = aS
	n = O
	P = T
	v = ab
	w = ac
	x = U
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
	aT = P
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	cA = v
	cB = x
	aU = h
	aV = i
af:
	cC = aT
	ad = cA
	cD = w
	aW = cB
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	aX = cC
	ae = cD
ai:
	eO = m.G1
	if eO == 0 {
		goto aj
	}
	bm = aX
ak:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(p == 6) != 0 {
		goto al
	}
am:
	aY = bm
h:
	eR = m.G1
	if eR == 0 {
		goto an
	}
	cG = ad
	cH = aW
ao:
	bo = aY
	bp = cG
	bq = ae
	br = cH
	bs = aU
	bt = aV
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	cT = j
ar:
	am = cT
	an = n
	ao = bo
	ap = bp
	aq = bq
	ar = f
	as = br
	at = bs
	au = bt
d:
	eV = m.G1
	if eV == 0 {
		goto as
	}
	av = am
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
	aD = au
f:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(p == 7) != 0 {
		goto at
	}
au:
	eY = m.G1
	if eY == 0 {
		goto av
	}
	cU = av
	cV = aw
	cW = c
	cX = ax
	cY = ay
	cZ = az
	c0 = e
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
aw:
	eZ = m.G1
	if eZ == 0 {
		goto ax
	}
	bv = cU
ay:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(p == 8) != 0 {
		goto az
	}
aA:
	e3 = m.G1
	if e3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 44
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	de = *(*int32)(unsafe.Add(a, uint32(k)+20))
	df = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+32))
	di = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = da
	g = dk
	c = db
	bw = dc
	bx = dd
	aE = de
	by = df
	V = dg
	u = dh
	h = di
	i = dj
	goto q
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = J
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = I
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 44
	m.StepsLeft = b
	return 0
r:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	p = dr
	goto s
t:
	dt = m.G0
	bz = dt - 32
	m.G0 = bz
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ah = c + 4
e:
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aF == 0 {
		goto aC
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if du&8220 != 0 {
		goto aD
	}
	bC = aF
aE:
	bD = bC
aF:
	W = base.B2i32(c == 0)
	l = bD
	e = bz
	goto u
i:
	switch c {
	case 0:
		ah = 18650180
		goto e
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if c&1 != 0 {
		goto aI
	}
	bA = 18651740
aJ:
	ah = bA
	goto e
aH:
	ah = 18650176
	goto e
aG:
	ah = 18650172
	goto e
aI:
	bA = 18650108
	goto aJ
aC:
	bD = 0
	goto aF
aD:
	bB = aF
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dv&8220 != 0 {
		bB = a3
		goto aK
	}
	bC = a3
	goto aE
v:
	if W != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	if c&3 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&2048 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aG
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aH = base.B2i32(aG&16415 != 16389)
	aI = aG
	goto w
x:
	bE = dx
	goto y
z:
	dy = m.G1
	bF = 0
	if base.B2i32(dy == bF)|base.B2i32(p == bF) != 0 {
		goto aL
	}
aM:
	dA = m.G1
	if dA != 0 {
		goto aN
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = dB
aO:
	q = bG
	goto A
aL:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		y = d
		z = g
		A = c
		B = aH
		C = l
		D = aI
		E = e
		F = V
		G = u
		H = h
		I = i
		J = 0
		goto a
	}
	goto aM
aN:
	bG = aI
	goto aO
B:
	ai = aH
	goto C
D:
	if ai == 0 {
		goto aP
	}
	R = int32(uint32(q)>>13) & 127
	if d != 0 {
		bZ = R
		goto j
	}
	a6 = c + 16
	if R == 0 {
		goto k
	}
	bQ = R & 7
	if bQ == 0 {
		goto aQ
	}
	a7 = a6
	bR = bQ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	bS = a7 + 4
	bT = bR - 1
	if bT != 0 {
		a7 = bS
		bR = bT
		goto aR
	}
	bU = bS
	bV = R & -8
aS:
	if uint32(R) < 8 {
		goto k
	}
	Y = bU
	bW = bV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(Y))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+24))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = a0
	bX = 8
	*(*int64)(unsafe.Add(a, uint32(Y+bX))) = a0
	bY = bW - bX
	if bY != 0 {
		Y = Y + 32
		bW = bY
		goto aT
	}
k:
	am = a6
	an = g
	ao = ai
	ap = l
	aq = q
	ar = R
	as = u
	at = h
	au = i
	goto d
j:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l+94))))
	a8 = dE & 32
	f = bZ
	goto E
aP:
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d != 0 {
		bZ = Q
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Q == 0 {
		goto l
	}
	bH = Q & 7
	if bH == 0 {
		goto aU
	}
	a5 = a4
	bI = bH
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 2
	bJ = a5 + 4
	bK = bI - 1
	if bK != 0 {
		a5 = bJ
		bI = bK
		goto aV
	}
	bL = bJ
	bM = Q & -8
aW:
	if uint32(Q) < 8 {
		goto l
	}
	X = bL
	bN = bM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 8589934594
	*(*int64)(unsafe.Add(a, uint32(X))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+24))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+16))) = aZ
	bO = 8
	*(*int64)(unsafe.Add(a, uint32(X+bO))) = aZ
	bP = bN - bO
	if bP != 0 {
		X = X + 32
		bN = bP
		goto aX
	}
l:
	am = a4
	an = g
	ao = ai
	ap = l
	aq = q
	ar = Q
	as = u
	at = h
	au = i
	goto d
aU:
	bL = a4
	bM = Q
	goto aW
aQ:
	bU = a6
	bV = R
	goto aS
F:
	if a8 == 0 {
		goto aY
	}
	aK = l
aZ:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if dK&1 != 0 {
		goto a0
	}
	b3 = 96
a1:
	aj = *(*int32)(unsafe.Add(a, uint32(aK+b3)))
	Z = base.B2i32(aj == 2)
	if aj == 2 {
		ak = aj
		r = aK
		s = Z
		goto c
	}
	b4 = aj + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if dL&1 == 0 {
		goto a2
	}
	K = b4
a3:
	dN = base.B2i32(K == 0)
	if K == 0 {
		ak = dN
		r = K
		s = Z
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K+8)))
	switch ba {
	case 0:
		j = d
		n = g
		P = ba
		v = K
		w = q
		x = Z
		goto b
	default:
	case 2:
		ak = ba
		r = K
		s = Z
		goto c
	}
	dO = base.B2i32(1 < d)
	if 1 < d {
		aL = dO
		aM = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = base.B2i32(L == 0)
	if L == 0 {
		aL = dP
		aM = L
		goto g
	}
	b5 = L & 3
	if b5 != 0 {
		aL = b5
		aM = L
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	b7 = base.B2i32(b6&31 == 8)
	if b6&31 == 8 {
		T = b7
		aN = L
		bf = q
		U = Z
		goto M
	}
	aL = b7
	aM = L
g:
	bb = aL
	bc = aM
	bd = Z
	goto G
aY:
	S = l
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	dG = base.B2i32(b0&8223 != 8194)
	if b0&8223 != 8194 {
		ak = dG
		r = S
		s = u
		goto c
	}
	if S == 0 {
		goto a5
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dH&8220 != 0 {
		goto a6
	}
	b2 = S
a7:
	aJ = b2
a8:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+94))))
	if dJ&32 == 0 {
		S = aJ
		goto a4
	}
	aK = aJ
	goto aZ
a5:
	aJ = 0
	goto a8
a6:
	b1 = S
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if dI&8220 != 0 {
		b1 = a9
		goto a9
	}
	b2 = a9
	goto a7
a0:
	b3 = 104
	goto a1
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(b4)))
	K = dM
	goto a3
H:
	b8 = 0
	m.StepsLeft = b - 1
	Fn6875(m, d, b8, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dR = m.G1
	if dR == b9 {
		y = d
		z = g
		A = c
		B = bb
		C = bc
		D = q
		E = e
		F = f
		G = bd
		H = h
		I = i
		J = b9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dU = base.B2i32(1 < d)
	if 1 < d {
		j = d
		n = g
		P = dU
		v = r
		w = q
		x = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = base.B2i32(N == 0)
	if N == 0 {
		j = d
		n = g
		P = dV
		v = r
		w = N
		x = s
		goto b
	}
	ca = N & 3
	if ca != 0 {
		j = d
		n = g
		P = ca
		v = r
		w = N
		x = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	dW = base.B2i32(cb&31 != 8)
	if cb&31 != 8 {
		j = d
		n = g
		P = dW
		v = r
		w = N
		x = s
		goto b
	}
	dX = m.G0
	cc = 16
	be = dX - cc
	m.G0 = be
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cd
	dY = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	m.StepsLeft = b - 1
	ce = Fn6861(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + cc
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		j = d
		n = g
		P = cf
		v = r
		w = N
		x = s
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = cf
	ch = dZ
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	if bf&1040384 != 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aO = d1
bb:
	if f == 0 {
		goto m
	}
	ci = f & 7
	if ci == 0 {
		goto bc
	}
	bg = aO
	cj = ci
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	ck = bg + 4
	cl = cj - 1
	if cl != 0 {
		bg = ck
		cj = cl
		goto bd
	}
	cm = ck
	cn = f & -8
be:
	if uint32(f) < 8 {
		goto m
	}
	aa = cm
	co = cn
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aa))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+24))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = a1
	cp = 8
	*(*int64)(unsafe.Add(a, uint32(aa+cp))) = a1
	cq = co - cp
	if cq != 0 {
		aa = aa + 32
		co = cq
		goto bf
	}
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = d2
	O = e + 16
	bh = aO
	goto O
ba:
	aO = c + 16
	goto bb
bc:
	cm = aO
	cn = f
	goto be
P:
	m.StepsLeft = b - 1
	Fn3008(m, aP, 3598, O)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		y = aP
		z = O
		A = c
		B = T
		C = aN
		D = bh
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 2
		goto a
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = base.B2i32(aQ == 0)
	if aQ == 0 {
		am = cr
		an = O
		ao = T
		ap = aN
		aq = aQ
		ar = f
		as = U
		at = h
		au = i
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = cr
	ab = d6
	ac = aQ
	goto S
T:
	cs = 0
	d8 = m.G1
	if d8 == 2 {
		goto bg
	}
	al = 16955097
	cu = cs
bh:
	ef = m.G1
	if ef == 2 {
		goto bi
	}
	cv = cs
bj:
	em = m.G1
	if em == 0 {
		goto bk
	}
	bj = cu
bl:
	eo = m.G1
	cw = 0
	if base.B2i32(eo == cw)|base.B2i32(cv == cw) != 0 {
		goto bm
	}
	cx = al
bn:
	er = m.G1
	if er == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eB = m.G1
	if eB == 1 {
		y = bi
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 3
		goto a
	}
	aR = cz
	goto U
bg:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ct)))
	ee = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	al = ed
	cu = ee
	goto bh
bp:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = al
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bj
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	cz = 0
	goto n
bi:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cv = el
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn8120(m, al)
	a = m.M
	b = m.StepsLeft
	bj = en
	goto bl
bm:
	m.StepsLeft = b - 1
	ep = Fn5825(m, al, bj)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bp
	}
	cx = ep
	goto bn
bo:
	cz = cx
	goto n
V:
	m.StepsLeft = b - 1
	eD = Fn1383(m, ac, aR)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		y = aR
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 4
		goto a
	}
	aS = eD
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16957518, e)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		y = aS
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if f < j {
		cU = j
		cV = n
		cW = c
		cX = P
		cY = v
		cZ = w
		c0 = e
		c1 = f
		c2 = x
		c3 = h
		c4 = i
		goto aw
	}
	aT = base.B2i32(j <= 0)
	goto ad
ae:
	if aT != 0 {
		bo = aT
		bp = v
		bq = w
		br = x
		bs = h
		bt = i
		goto ap
	}
	cA = 0
	cB = j
	aU = c + 16
	aV = c + 20
	goto af
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(n+ad)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eM&4064 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = eN
br:
	*(*int32)(unsafe.Add(a, uint32(cE+ad))) = bk
	aX = base.B2i32(bk == 0)
	ae = bk
	goto ai
bq:
	cE = aU
	goto br
aj:
	if aX != 0 {
		aY = aX
		goto h
	}
	bl = ae & 3
	if bl != 0 {
		aY = bl
		goto h
	}
	bm = bl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2743(m, c, ae)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		y = j
		z = n
		A = c
		B = bm
		C = ad
		D = ae
		E = e
		F = f
		G = aW
		H = aU
		I = aV
		J = 6
		goto a
	}
	goto am
an:
	cF = ad + 4
	bn = aW - 1
	if bn != 0 {
		cC = aY
		ad = cF
		cD = ae
		aW = bn
		goto ag
	}
	cG = cF
	cH = bn
	goto ao
aq:
	if f <= j {
		am = j
		an = n
		ao = bo
		ap = bp
		aq = bq
		ar = f
		as = br
		at = bs
		au = bt
		goto d
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eT&4064 != 0 {
		goto bs
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cI = eU
bt:
	cJ = cI + j<<2
	af = f - j
	if af == 0 {
		goto o
	}
	cK = af & 7
	if cK == 0 {
		goto bu
	}
	bu = cJ
	cL = cK
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = 2
	cM = bu + 4
	cN = cL - 1
	if cN != 0 {
		bu = cM
		cL = cN
		goto bv
	}
	cO = cM
	cP = af & -8
bw:
	if uint32(af) < 8 {
		goto o
	}
	ag = cO
	cQ = cP
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ag))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+24))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = a2
	cR = 8
	*(*int64)(unsafe.Add(a, uint32(ag+cR))) = a2
	cS = cQ - cR
	if cS != 0 {
		ag = ag + 32
		cQ = cS
		goto bx
	}
o:
	cT = af
	goto ar
bs:
	cI = c + 16
	goto bt
bu:
	cO = cJ
	cP = af
	goto bw
as:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
at:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		y = av
		z = aw
		A = c
		B = ax
		C = ay
		D = az
		E = e
		F = aA
		G = aB
		H = aC
		I = aD
		J = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e0 = *(*int32)(unsafe.Add(a, _consts[9]))
	bv = e0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2269(m, bv, 16800454, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		y = bv
		z = cV
		A = cW
		B = cX
		C = cY
		D = cZ
		E = c0
		F = c1
		G = c2
		H = c3
		I = c4
		J = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, by, bz, bA, bB, bC, V, bD, bE, bF, bG, D, W, x, aI, bH int32
	var bI, bJ, bK, bL, bM, bN, aJ, bO, aK, bP, aL, X, bQ, aM, bR, bS int32
	var bT, bU, bV, f, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aN, Y, Z, aO, aa, au, d, aP, E, y, ab, F, av, b9, ca int32
	var cb, cc, cd, ce, cf, i, cg, ch, aQ, ci, ac, k, ad, cj, aR, ck int32
	var cl, c, cm, ae, cn, g, aS, aT, aU, G, e, co, aV, aW, aw, w int32
	var z, cp, af, cq, cr, aX, cs, ag, ct, cu, cv, ax, cw, ah, cx, H int32
	var I, cy, aY, cz, cA, ay, cB, ai, cC, az, cD, aA, aB, A, aj, ak int32
	var J, cE, B, aC, cF, cG, cH, al, cI, cJ, cK, aZ, cL, am, a0, a1 int32
	var a2, cM, a3, a4, a5, a6, a7, C, a8, aD, v, cN, cO, K, a9, cP int32
	var L, ba, an, ao, ap, cQ, cR, cS, aE, cT, aF, bb, N, O, cU, bc int32
	var P, Q, cV, cW, cX, cY, bd, R, cZ, c0, c1, aq, c2, c3, c4, ar int32
	var S, T, U, c5, as, be, bf, bg, bh, bi, bj, bk, bl, bm, c6, bn int32
	var bo, bp, aG, bq, br, c7, c8, aH, c9, da, db, l, n, o, p, q int32
	var r, s, t, u, dc, dd, de, df, dg, dh, h, di, dj, dk, bs, bt int32
	var bu, bv, bw, dl, bx, dm, dn, do, dp, dq, dr, ds, at, dt, du, dv int32
	_ = c3
	j = 0
	by = m.G1
	if by == 2 {
		goto d
	}
	D = l0
	W = l1
	x = l2
	aI = j
e:
	bH = m.G1
	if bH == 2 {
		goto f
	}
	aJ = j
g:
	bO = m.G1
	if bO == 0 {
		goto h
	}
	X = aI
i:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(aJ == aM) != 0 {
		goto j
	}
	bx = D
k:
	dm = m.G1
	if dm == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	D = bD
	W = bE
	x = bF
	aI = bG
	goto e
m:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bv
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	m.StepsLeft = b
	return 0
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aJ = bN
	goto g
h:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if aK&1040384 != 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aL = bP
o:
	X = aL
	goto i
n:
	aL = int32(uint32(aK)>>13) & 127
	goto o
j:
	bR = m.G1
	if bR == 2 {
		goto p
	}
	aN = j
	Y = j
	Z = j
	aO = j
	aa = j
	au = j
	d = x
	aP = j
	E = X
	y = D
	ab = j
	F = 3629
	av = W
q:
	b9 = m.G1
	if b9 == 2 {
		goto r
	}
	i = j
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	ac = aN
	k = aO
	ad = aP
u:
	cj = m.G1
	aR = 0
	if base.B2i32(cj == aR)|base.B2i32(i == aR) != 0 {
		goto v
	}
	c = au
w:
	cm = m.G1
	if cm != 0 {
		goto x
	}
	ae = base.B2i32(y <= 0)
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	g = ab
A:
	aS = ae
	aT = Y
	aU = Z
	G = aa
	e = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = m.G1
	if co == 0 {
		goto C
	}
	aw = aS
	w = aT
	z = aU
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	af = aw
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	ag = af
H:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
	ax = ag
J:
	cw = m.G1
	if cw == 0 {
		ar = ax
		S = w
		T = z
		U = G
		goto b
	}
	ah = ax
K:
	cx = m.G1
	if cx == 0 {
		goto L
	}
	H = z
	I = G
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ay = w
O:
	cB = m.G1
	if cB != 0 {
		goto P
	}
	ai = base.B2i32(ay == 0)
Q:
	cC = m.G1
	if cC == 0 {
		goto R
	}
	A = ah
	aj = ai
	ak = H
	J = I
S:
	cE = m.G1
	if cE|ak == 0 {
		goto T
	}
	B = aj
	aC = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	al = aC
W:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(i == 5) != 0 {
		goto X
	}
	aZ = al
Y:
	cL = m.G1
	if cL == 0 {
		goto Z
	}
	a1 = B
	a2 = aZ
aa:
	cM = m.G1
	if cM == 0 {
		goto ab
	}
	a5 = a1
	a6 = a2
	a7 = J
ac:
	C = A
	a8 = a5
	aD = a6
	v = a7
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	an = C
	ao = a8
	ap = aD
af:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aE = an
ah:
	cT = m.G1
	if cT == 0 {
		ar = aE
		S = ao
		T = ap
		U = v
		goto b
	}
	aF = aE
	bb = ao
	N = ap
	O = v
ai:
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	P = aF
	Q = bb
ak:
	cV = m.G1
	if cV|P == 0 {
		R = Q >> 1
		goto al
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 7) != 0 {
		goto am
	}
	bd = Q
an:
	R = bd
al:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	aq = P
ap:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 9) != 0 {
		goto aq
	}
ar:
	ar = aq
	S = R
	T = N
	U = O
b:
	c5 = m.G1
	if c5 == 0 {
		goto as
	}
	bf = ar
	bg = e
at:
	bh = bf
	bi = S
	bj = T
	bk = U
	bl = bg
	bm = g
au:
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	bn = bh
	bo = bi
	bp = bj
	aG = bk
	bq = bl
	br = bm
aw:
	c7 = m.G1
	if c7 == 0 {
		goto ax
	}
	aH = d
ay:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 10) != 0 {
		goto az
	}
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dl = m.G1
	if dl == 1 {
		goto m
	}
	bx = bw
	goto k
p:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 52
	bV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = b8
	Y = b0
	Z = b1
	aO = b2
	aa = b3
	au = b4
	d = bW
	aP = b5
	E = b7
	y = bX
	ab = b6
	F = bZ
	av = bY
	goto q
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = t
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 52
	bs = D
	bt = W
	bu = x
	bv = X
	bw = 0
	goto c
r:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	i = cf
	goto s
t:
	ch = m.G0
	aQ = ch - 16
	m.G0 = aQ
	ci = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = ci
	k = aQ
	ad = 0
	goto u
v:
	m.StepsLeft = b - 1
	ck = Fn1339(m, ac, y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		l = ac
		n = Y
		o = Z
		p = aa
		q = au
		r = d
		s = ad
		t = ab
		u = 0
		goto a
	}
	c = ck
	goto w
x:
	ae = ac
	goto y
z:
	if ae != 0 {
		bh = ae
		bi = Y
		bj = Z
		bk = aa
		bl = ad
		bm = ab
		goto au
	}
	g = c + 12
	goto A
C:
	aV = e<<2 + av
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = aV
	w = aW
	z = base.B2i32(aW&1 == 0)
	goto D
E:
	if z != 0 {
		ah = aw
		goto K
	}
	af = w >> 1
	goto F
G:
	m.StepsLeft = b - 1
	cr = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, af)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cs = m.G1
	if cs == aX {
		l = af
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = aX
		goto a
	}
	ag = cr
	goto H
I:
	m.StepsLeft = b - 1
	cu = Fn1353(m, c, ag)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = w
		o = z
		p = G
		q = c
		r = d
		s = e
		t = g
		u = 2
		goto a
	}
	ax = cu
	goto J
L:
	H = k + 8
	I = k + 12
	goto M
N:
	aY = 1
	m.StepsLeft = b - 1
	cz = Fn5094(m, w, I, H, E, aY)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aY {
		l = ah
		n = w
		o = H
		p = I
		q = c
		r = d
		s = e
		t = g
		u = 3
		goto a
	}
	ay = cz
	goto O
P:
	ai = ay
	goto Q
R:
	if ai != 0 {
		aF = ah
		bb = ai
		N = H
		O = I
		goto ai
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = az + cD
	if E < aA {
		goto aC
	}
	aB = aA
aD:
	A = aB
	aj = az
	ak = base.B2i32(az < aB)
	J = aA
	goto S
aC:
	aB = E
	goto aD
T:
	C = aj
	a8 = aj
	aD = ak
	v = J
	goto ad
V:
	m.StepsLeft = b - 1
	cG = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		l = A
		n = B
		o = aC
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 4
		goto a
	}
	al = cG
	goto W
X:
	m.StepsLeft = b - 1
	cJ = Fn1353(m, c, al)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		l = A
		n = B
		o = al
		p = J
		q = c
		r = d
		s = e
		t = g
		u = 5
		goto a
	}
	aZ = cJ
	goto Y
Z:
	am = B + 1
	a0 = base.B2i32(am != A)
	if am != A {
		B = am
		aC = a0
		goto U
	}
	a1 = am
	a2 = a0
	goto aa
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = a3
	a6 = a4
	a7 = a3 + a4
	goto ac
ae:
	cO = base.B2i32(v <= C)
	if v <= C {
		ar = C
		S = cO
		T = aD
		U = v
		goto b
	}
	K = v - C
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9&8192 != 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	L = cP
aF:
	ba = base.B2i32(536870911-L < K)
	if 536870911-L < K {
		bn = L
		bo = K
		bp = ba
		aG = v
		bq = e
		br = g
		goto aw
	}
	an = L + K
	ao = K
	ap = ba
	goto af
aE:
	L = int32(uint32(a9)>>15) & 127
	goto aF
ag:
	m.StepsLeft = b - 1
	cR = Fn1373(m, c, an)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		l = an
		n = ao
		o = ap
		p = v
		q = c
		r = d
		s = e
		t = g
		u = 6
		goto a
	}
	aE = cR
	goto ah
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = base.B2i32(bc&1 == 0)
	Q = bc
	goto ak
am:
	m.StepsLeft = b - 1
	cX = Fn4175(m, Q)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		l = P
		n = Q
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 7
		goto a
	}
	bd = cX
	goto an
ao:
	m.StepsLeft = b - 1
	c0 = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		l = P
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 8
		goto a
	}
	aq = c0
	goto ap
aq:
	m.StepsLeft = b - 1
	c3 = Fn1353(m, c, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		l = aq
		n = R
		o = N
		p = O
		q = c
		r = d
		s = e
		t = g
		u = 9
		goto a
	}
	goto ar
as:
	as = e + 1
	be = base.B2i32(as != y)
	if as != y {
		aS = be
		aT = S
		aU = T
		G = U
		e = as
		goto B
	}
	bf = be
	bg = as
	goto at
av:
	m.G0 = k + 16
	bs = D
	bt = W
	bu = x
	bv = X
	bw = c
	goto c
ax:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG - 1
	c8 = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = c8
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2269(m, aH, 16846978, k)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		l = bn
		n = bo
		o = bp
		p = aG
		q = c
		r = aH
		s = bq
		t = br
		u = 10
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return bx
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dq, dr, ds, dt, du, x, dv, dw, dx, dy, dz, dA, dB, dC, y int32
	var f, c, b6, b7, V, b8, t, dD, dE, dF, dG, dH, dI, dJ, h, dK int32
	var dL, a7, W, e, g, dM, am, an, ao, dN, b9, dO, ca, dP, dQ, dR int32
	var cb, i, dS, dT, cc, d, dU, dV, a8, ap, dW, cd, dX, dY, C, dZ int32
	var X, ce, cf, cg, a9, z, d0, ba, d1, ch, aq, d2, I, d3, d4, d5 int32
	var d6, d7, D, d8, d9, ea, eb, ec, ed, ee, bb, Y, bc, ci, cj, ar int32
	var as, ef, eg, eh, ei, ej, ek, el, at, em, en, ck, au, av, eo, ep int32
	var aw, eq, cl, cm, er, es, Z, et, cn, ax, eu, co, ev, cp, ew, J int32
	var ex, cq, ey, cr, bd, be, ez, eA, eB, bf, eC, bg, bh, bi, bj, bk int32
	var eD, eE, eF, eG, eH, eI, E, eJ, eK, eL, cs, eM, ct, eN, eO, cu int32
	var ay, bl, eP, cv, cw, u, az, bm, eQ, eR, aA, cx, bn, cy, cz, cA int32
	var cB, cC, K, cD, cE, cF, eS, aB, L, A, eT, eU, eV, eW, aC, eX int32
	var cG, eY, eZ, e0, e1, aD, e2, cH, aa, aE, e3, cI, bo, e4, cJ, aF int32
	var e5, bp, e6, bq, e7, br, cK, e8, cL, bs, cM, e9, fa, bt, fb, bu int32
	var cN, fc, v, aG, fd, cO, fe, ff, fg, fh, fi, cP, fj, fk, aH, cQ int32
	var fl, fm, fn, fo, fp, fq, fr, cR, fs, ft, bv, fu, cS, fv, fw, cT int32
	var fx, fy, fz, fA, fB, fC, fD, cU, fE, fF, fG, cV, fH, F, fI, aI int32
	var fJ, cW, aJ, aK, ab, cX, ac, aL, fK, fL, aM, fM, fN, fO, cY, fP int32
	var aN, fQ, fR, fS, cZ, bw, fT, c0, c1, c2, bx, c3, c4, c5, by, aO int32
	var aP, aQ, aR, aS, fU, fV, fW, aT, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var bz, f5, f6, f7, f8, f9, ga, gb, gc, c6, gd, ge, gf, gg, gh, gi int32
	var gj, c7, gk, gl, gm, gn, gp, gq, gr, c8, bA, bB, bC, ad, bD, bE int32
	var bF, gs, bG, gt, c9, da, db, gu, bH, dc, bI, bJ, bK, bL, aU, bM int32
	var bN, bO, gv, ae, af, N, ag, ah, ai, aj, ak, gw, gx, gy, dd, aV int32
	var w, aW, aX, aY, aZ, a0, gz, de, al, a1, gA, df, bP, gB, dg, a2 int32
	var gC, bQ, gD, bR, gE, bS, dh, gF, di, bT, dj, gG, gH, bU, gI, bV int32
	var dk, a3, gJ, gK, gL, a4, gM, gN, gO, gP, gQ, gR, gS, gT, bW, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, dl, g2, g3, g4, g5, g6, g7, g8, dm int32
	var g9, ha, hb, hc, hd, he, hf, G, O, P, Q, R, S, T, U, hg int32
	var dn, hh, hi, a5, bX, bY, bZ, b0, b1, b2, b3, hj, hk, hl, b4, hm int32
	var hn, ho, hp, hq, hr, hs, ht, b5, hu, hv, hw, hx, hy, hz, hA, hB int32
	var do, hC, hD, hE, hF, hG, hH, hI, dp, hJ, hK, hL, hM, hN, hO, hP int32
	var j, k, l, n, o, p, q, r, s, hQ, hR, hS, hT, hU, hV, B int32
	var hW, hX, hY int32
	var a6 int64
	H = 0
	dq = m.G1
	if dq == 2 {
		goto q
	}
	y = l0
	f = l1
	c = l2
	b6 = H
	b7 = H
	V = H
	b8 = H
	t = H
r:
	dD = m.G1
	if dD == 2 {
		goto s
	}
	h = H
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	W = b6
	e = b7
	g = b8
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	an = W
	ao = V
x:
	dN = m.G1
	if ao != 0 {
		goto y
	}
	b9 = 1
z:
	if b9 != 0 {
		goto A
	}
	i = an
B:
	dS = m.G1
	if dS == 0 {
		goto C
	}
	d = ao
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	ap = y
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	dY = m.G1
	if dY == 0 {
		bI = ap
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	C = ap
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	a9 = C
	z = t
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	ba = a9
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	aq = ba
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	ct = aq
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	cu = i
S:
	ay = ct
	bl = cu
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	cw = g
V:
	u = ay
	az = bl
	bm = cw
h:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	aB = f
	L = az
	A = bm
X:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	aC = aB
ab:
	eX = m.G1
	if aC != 0 {
		goto ac
	}
	cG = 1
ad:
	if cG != 0 {
		goto ae
	}
af:
	e0 = m.G1
	if e0 == 0 {
		goto ag
	}
	aD = aC
ah:
	e2 = m.G1
	if e2 == 0 {
		goto ai
	}
	v = aD
	aG = c
aj:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 5) != 0 {
		goto ak
	}
	F = L
al:
	fI = m.G1
	if fI != 0 {
		goto am
	}
	aI = base.B2i32(d <= 0)
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	cW = e
	aJ = A
	aK = z
ap:
	ab = u
	cX = aI
	ac = cW
	aL = d
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto ar
	}
	aM = cX
as:
	fM = m.G1
	if fM == 0 {
		goto at
	}
	aN = aM
au:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	cZ = aN
aw:
	bw = cZ
ax:
	fT = m.G1
	if fT == 0 {
		goto ay
	}
	c3 = ab
	c4 = ac
	c5 = aL
az:
	by = c3
	aO = bw
	aP = c4
	aQ = c5
	aR = aJ
	aS = aK
aA:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	aT = by
aC:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	gr = m.G1
	if gr == 0 {
		goto aF
	}
	c8 = aT
	bA = v
	bB = aO
	bC = F
	ad = aP
	bD = aQ
	bE = aR
	bF = aS
aG:
	gs = m.G1
	if gs == 0 {
		goto aH
	}
	dc = c8
aI:
	bI = dc
	bJ = bA
	bK = bB
	bL = bC
	aU = ad
	bM = bD
	bN = bE
	bO = bF
g:
	gv = m.G1
	if gv == 0 {
		goto aJ
	}
	ae = bI
	af = bJ
	N = bK
	ag = bL
	ah = aU
	ai = bM
	aj = bN
	ak = bO
e:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	gy = m.G1
	if gy == 0 {
		goto aM
	}
	dd = ae
	aV = af
	w = N
	aW = ag
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
aN:
	gz = m.G1
	if gz == 0 {
		goto aO
	}
	a3 = dd
aP:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 10) != 0 {
		goto aQ
	}
	a4 = a3
aR:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	hf = m.G1
	if hf == 0 {
		goto aU
	}
	G = a4
	O = aV
	P = w
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
b:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
aW:
	hi = m.G1
	if hi == 0 {
		goto aX
	}
	a5 = G
	bX = O
	bY = P
	bZ = Q
	b0 = R
	b1 = S
	b2 = T
	b3 = U
aY:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 13) != 0 {
		goto aZ
	}
	b4 = a5
a0:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 14) != 0 {
		goto a1
	}
a2:
	hP = m.G1
	if hP == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 32
	du = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dv
	f = dC
	c = dw
	b6 = dx
	b7 = dy
	V = dz
	b8 = dA
	t = dB
	goto r
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = s
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 32
	m.StepsLeft = b
	return 0
s:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	h = dJ
	goto t
u:
	dL = m.G0
	a7 = dL - 32
	m.G0 = a7
	W = base.B2i32(c == 0)
	e = a7
	g = a7
	goto v
w:
	if W != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	if c&3 != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&2048 != 0 {
		ae = y
		af = f
		N = c
		ag = am
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	an = am
	ao = base.B2i32(am&16415 != 16389)
	goto x
y:
	b9 = dN
	goto z
A:
	dO = m.G1
	ca = 0
	if base.B2i32(dO == ca)|base.B2i32(h == ca) != 0 {
		goto a4
	}
a5:
	dQ = m.G1
	if dQ != 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = dR
a7:
	i = cb
	goto B
a4:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = y
		k = f
		l = c
		n = an
		o = e
		p = ao
		q = g
		r = t
		s = 0
		goto a
	}
	goto a5
a6:
	cb = an
	goto a7
C:
	if i&1040384 != 0 {
		goto a8
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cc = dT
a9:
	d = cc
	goto D
a8:
	cc = int32(uint32(i)>>13) & 127
	goto a9
E:
	if y != 0 {
		C = y
		goto I
	}
	dV = base.B2i32(0 < d)
	if 0 < d {
		dd = dV
		aV = f
		w = c
		aW = i
		aX = e
		aY = d
		aZ = g
		a0 = t
		goto aN
	}
	a8 = i & 2048
	if a8 != 0 {
		bI = a8
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	ap = a8
	goto F
G:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	dX = m.G1
	if dX == cd {
		j = ap
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = t
		s = cd
		goto a
	}
	goto H
J:
	if 1 < C {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = t
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	if X&3 != 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	cf = base.B2i32(ce&31 != 8)
	if ce&31 != 8 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = cf
		goto b
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	a9 = base.B2i32(cg < d)
	z = cf
	goto K
L:
	if a9 != 0 {
		ba = base.B2i32(1023 < uint32(d))
		goto M
	}
	u = 0
	az = i
	bm = g
	goto h
N:
	if ba != 0 {
		aq = e + 28
		goto O
	}
	ch = g - (d+15)&-16
	m.G0 = ch
	ay = ch
	bl = i
	goto T
P:
	I = 0
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	bb = aq
	Y = d
	bc = I
	ci = I
	cj = I
	ar = I
	as = I
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	at = I
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	au = ci
	av = cj
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	aw = bb
bh:
	eq = m.G1
	cl = 0
	if base.B2i32(eq == cl)|base.B2i32(at == cl) != 0 {
		goto bi
	}
bj:
	es = m.G1
	if es == 0 {
		goto bk
	}
	Z = aw
bl:
	et = m.G1
	if et == 0 {
		goto bm
	}
	ax = au
bn:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(at == 1) != 0 {
		goto bo
	}
	J = ax
bp:
	ex = m.G1
	if ex == 0 {
		goto bq
	}
	bd = ar
	be = as
br:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(at == 2) != 0 {
		goto bs
	}
	bf = Z
bt:
	eC = m.G1
	if eC == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		j = aq
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = z
		s = 2
		goto a
	}
	ct = cs
	goto Q
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 28
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = d8
	Y = ee
	bc = d9
	ci = ea
	cj = eb
	ar = ec
	as = ed
	goto bb
f:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bk
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bj
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	cs = 0
	goto i
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	at = el
	goto bd
be:
	en = m.G0
	ck = en - 16
	m.G0 = ck
	au = base.B2i32(0 <= Y)
	av = ck
	goto bf
bg:
	if au != 0 {
		Z = bb
		goto bl
	}
	ep = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = ep
	goto bh
bi:
	cm = 0
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16934528, cm)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		bg = aw
		bh = au
		bi = ar
		bj = as
		bk = cm
		goto f
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cn
	ax = cn
	goto bn
bo:
	co = 0
	m.StepsLeft = b - 1
	ev = Fn2735(m, ax, co, 32794, 1610612736, co, 16)
	a = m.M
	b = m.StepsLeft
	cp = 1
	ew = m.G1
	if ew == cp {
		bg = Z
		bh = ax
		bi = ar
		bj = as
		bk = cp
		goto f
	}
	J = ev
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2745(m)
	a = m.M
	b = m.StepsLeft
	cq = J + 12
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(ey)
	cr = J + 4
	*(*int64)(unsafe.Add(a, uint32(cr))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = J
	bd = cq
	be = cr
	goto br
bs:
	m.StepsLeft = b - 1
	eA = Fn2867(m, Y)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bg = Z
		bh = J
		bi = bd
		bj = be
		bk = 2
		goto f
	}
	bf = eA
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(bc)
	m.G0 = av + 16
	cs = bf
	goto i
R:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = eO
	goto S
U:
	cv = base.B2i32(d == 0)
	if d == 0 {
		u = ay
		az = bl
		bm = cv
		goto h
	}
	base.MemoryFill(m, ay, int32(0), d)
	cw = cv
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if az&1040384 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = eR
bw:
	if d == 0 {
		goto j
	}
	cx = d & 7
	if cx == 0 {
		goto bx
	}
	bn = aA
	cy = cx
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	cz = bn + 4
	cA = cy - 1
	if cA != 0 {
		bn = cz
		cy = cA
		goto by
	}
	cB = cz
	cC = d & -8
bz:
	if uint32(d) < 8 {
		goto j
	}
	K = cB
	cD = cC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(K))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+24))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+16))) = a6
	cE = 8
	*(*int64)(unsafe.Add(a, uint32(K+cE))) = a6
	cF = cD - cE
	if cF != 0 {
		K = K + 32
		cD = cF
		goto bA
	}
j:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = eS
	L = aA
	A = e + 12
	goto X
bv:
	aA = c + 16
	goto bw
bx:
	cB = aA
	cC = d
	goto bz
Y:
	m.StepsLeft = b - 1
	Fn3008(m, aB, 3630, A)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = u
		k = aB
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 3
		goto a
	}
	goto Z
aa:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = eW & 8
	goto ab
ac:
	cG = eX
	goto ad
ae:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 4) != 0 {
		goto bB
	}
bC:
	goto af
bB:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = u
		k = aC
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 4
		goto a
	}
	goto bC
ag:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = base.B2i32(e1 <= 0)
	goto ah
ai:
	if aD != 0 {
		c8 = u
		bA = aD
		bB = c
		bC = L
		ad = e
		bD = d
		bE = A
		bF = z
		goto aG
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	aa = c + 4
c:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto bD
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if e3&8220 != 0 {
		goto bE
	}
	cJ = aE
bF:
	aF = cJ
bG:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+94))))
	if e5&32 == 0 {
		goto bH
	}
	br = aF
bI:
	cK = 2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	if e8&1 != 0 {
		goto bJ
	}
	cL = 96
bK:
	bs = *(*int32)(unsafe.Add(a, uint32(br+cL)))
	if bs == 2 {
		bu = cK
		goto l
	}
	cM = bs + 20
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+16))))
	if e9&1 == 0 {
		goto bL
	}
	bt = cM
bM:
	if bt == 0 {
		bu = cK
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = fb
l:
	cN = bu
bN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = cN
	aG = fc
	goto aj
k:
	switch c {
	case 0:
		aa = 18650180
		goto c
	default:
	case 2:
		goto bO
	case 6:
		goto bP
	}
	if c&1 != 0 {
		goto bQ
	}
	cH = 18651740
bR:
	aa = cH
	goto c
bP:
	aa = 18650176
	goto c
bO:
	aa = 18650172
	goto c
bQ:
	cH = 18650108
	goto bR
bD:
	aF = 0
	goto bG
bE:
	cI = aE
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(cI+20)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if e4&8220 != 0 {
		cI = bo
		goto bS
	}
	cJ = bo
	goto bF
bH:
	bp = aF
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if e6&8223 != 8194 {
		goto bU
	}
	m.StepsLeft = b - 1
	bq = Fn4330(m, bp)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+94))))
	if e7&32 == 0 {
		bp = bq
		goto bT
	}
	br = bq
	goto bI
bU:
	cN = 2
	goto bN
bJ:
	cL = 104
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(cM)))
	bt = fa
	goto bM
ak:
	cO = 0
	fe = m.G1
	if fe == 2 {
		goto bV
	}
	aH = aG
	cQ = cO
bW:
	fl = m.G1
	if fl == 2 {
		goto bX
	}
	cR = cO
bY:
	fs = m.G1
	if fs == 0 {
		goto bZ
	}
	bv = cQ
b0:
	fu = m.G1
	cS = 0
	if base.B2i32(fu == cS)|base.B2i32(cR == cS) != 0 {
		goto b1
	}
	cT = aH
b2:
	fx = m.G1
	if fx == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fH = m.G1
	if fH == 1 {
		j = u
		k = v
		l = aG
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 5
		goto a
	}
	F = cV
	goto al
bV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(cP)))
	fk = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aH = fj
	cQ = fk
	goto bW
b4:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aH
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bv
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	cV = 0
	goto m
bX:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cR = fr
	goto bY
bZ:
	ft = *(*int32)(unsafe.Add(a, _consts[14]))
	bv = ft
	goto b0
b1:
	m.StepsLeft = b - 1
	fv = Fn1339(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto b4
	}
	cT = fv
	goto b2
b3:
	cV = cT
	goto m
am:
	aI = aG
	goto an
ao:
	if aI != 0 {
		by = u
		aO = aI
		aP = e
		aQ = d
		aR = A
		aS = z
		goto aA
	}
	cW = 0
	aJ = v + 12
	aK = v + 20
	goto ap
ar:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aM = fL
	goto as
at:
	if aM != 0 {
		bw = aM
		goto ax
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fN&32 != 0 {
		goto b5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aK)))
	cY = fO
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(cY+ac)))
	aN = fP
	goto au
b5:
	cY = aJ
	goto b6
av:
	m.StepsLeft = b - 1
	fR = Fn1353(m, F, aN)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = ab
		k = v
		l = aN
		n = F
		o = ac
		p = aL
		q = aJ
		r = aK
		s = 6
		goto a
	}
	cZ = fR
	goto aw
ay:
	c0 = ac + 4
	c1 = 1
	c2 = ab + c1
	bx = aL - c1
	if bx != 0 {
		ab = c2
		cX = bw
		ac = c0
		aL = bx
		goto aq
	}
	c3 = c2
	c4 = c0
	c5 = bx
	goto az
aB:
	m.StepsLeft = b - 1
	fV = Fn1751(m, 16843857, F)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		j = by
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	aT = fV
	goto aC
aD:
	fY = m.G1
	if fY == 2 {
		goto b7
	}
	bz = aT
b8:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto b9
	}
	c6 = 0
ca:
	if base.B2i32(f5 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cb
	}
cc:
	ge = m.G1
	if ge == 0 {
		goto cd
	}
ce:
	gq = m.G1
	if gq == 1 {
		j = aT
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 8
		goto a
	}
	goto aE
b7:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	bz = f4
	goto b8
cf:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + c7
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bz
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c7
	goto ce
b9:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	c6 = gc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2410(m, bz, 6, 10)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bG = ad + 28
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gt == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = da
	if c9 == da {
		goto n
	}
	db = c9 + 4
	gu = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(db))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, gu)
	a = m.M
	b = m.StepsLeft
n:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bH != 0 {
		a5 = bH
		bX = bA
		bY = bB
		bZ = bC
		b0 = ad
		b1 = bD
		b2 = bE
		b3 = bF
		goto aY
	}
	dc = bH
	goto aI
aJ:
	m.G0 = aU + 32
	m.StepsLeft = b
	return 2
aK:
	m.StepsLeft = b - 1
	Fn2379(m, N)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		j = ae
		k = af
		l = N
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if w == 0 {
		goto o
	}
	if w&3 != 0 {
		goto o
	}
	al = w + 4
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto cg
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gA&8220 != 0 {
		goto ch
	}
	dg = a1
ci:
	a2 = dg
cj:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(a2+94))))
	if gC&32 == 0 {
		goto ck
	}
	bS = a2
cl:
	dh = 2
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	if gF&1 != 0 {
		goto cm
	}
	di = 96
cn:
	bT = *(*int32)(unsafe.Add(a, uint32(bS+di)))
	if bT == 2 {
		bV = dh
		goto p
	}
	dj = bT + 20
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bT+16))))
	if gG&1 == 0 {
		goto co
	}
	bU = dj
cp:
	if bU == 0 {
		bV = dh
		goto p
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = gI
p:
	dk = bV
cq:
	a3 = dk
	goto aP
o:
	switch w {
	case 0:
		al = 18650180
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if w&1 != 0 {
		goto ct
	}
	de = 18651740
cu:
	al = de
	goto d
cs:
	al = 18650176
	goto d
cr:
	al = 18650172
	goto d
ct:
	de = 18650108
	goto cu
cg:
	a2 = 0
	goto cj
ch:
	df = a1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(df+20)))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if gB&8220 != 0 {
		df = bP
		goto cv
	}
	dg = bP
	goto ci
ck:
	bQ = a2
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if gD&8223 != 8194 {
		goto cx
	}
	m.StepsLeft = b - 1
	bR = Fn4330(m, bQ)
	a = m.M
	b = m.StepsLeft
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bR+94))))
	if gE&32 == 0 {
		bQ = bR
		goto cw
	}
	bS = bR
	goto cl
cx:
	dk = 2
	goto cq
cm:
	di = 104
	goto cn
co:
	gH = *(*int32)(unsafe.Add(a, uint32(dj)))
	bU = gH
	goto cp
aQ:
	m.StepsLeft = b - 1
	gK = Fn1751(m, 16843857, a3)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		j = a3
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 10
		goto a
	}
	a4 = gK
	goto aR
aS:
	gN = m.G1
	if gN == 2 {
		goto cy
	}
	bW = a4
cz:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto cA
	}
	dl = 0
cB:
	if base.B2i32(gU == 0)|base.B2i32(dl == 0) != 0 {
		goto cC
	}
cD:
	g3 = m.G1
	if g3 == 0 {
		goto cE
	}
cF:
	he = m.G1
	if he == 1 {
		j = a4
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 11
		goto a
	}
	goto aT
cy:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bW = gT
	goto cz
cG:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + dm
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bW
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + dm
	goto cF
cA:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dl = g1
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn2410(m, bW, 6, 10)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto cG
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dn = 0
	m.StepsLeft = b - 1
	Fn6875(m, G, dn, dn)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 12
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	hk = Fn1751(m, 16825233, a5)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = a5
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 13
		goto a
	}
	b4 = hk
	goto a0
a1:
	hn = m.G1
	if hn == 2 {
		goto cH
	}
	b5 = b4
cI:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto cJ
	}
	do = 0
cK:
	if base.B2i32(hu == 0)|base.B2i32(do == 0) != 0 {
		goto cL
	}
cM:
	hD = m.G1
	if hD == 0 {
		goto cN
	}
cO:
	hO = m.G1
	if hO == 1 {
		j = b4
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 14
		goto a
	}
	goto a2
cH:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	b5 = ht
	goto cI
cP:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	dp = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + dp
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = b5
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + dp
	goto cO
cJ:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	do = hB
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn2410(m, b5, 6, 10)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bE, bF, bG, bH, bI, u, bJ, bK, bL, bM, bN, d, n, o, p int32
	var aX, bO, bP, bQ, bR, bS, bT, bU, e, bV, bW, aY, b, ai, bX, aZ int32
	var a0, a1, bY, G, a2, aj, H, q, bZ, I, b0, a3, a4, b1, b2, b3 int32
	var b4, b5, J, b6, b7, b8, b9, ak, al, K, a5, ca, cb, cc, cd, ce int32
	var cf, cg, a6, ch, ci, v, am, an, cj, a7, ao, ck, cl, a8, cm, cn int32
	var co, cp, cq, cr, cs, L, ct, cu, cv, a9, cw, ba, cx, w, cy, N int32
	var cz, cA, bb, cB, bc, cC, l, ap, aq, cD, ar, cE, cF, as, bd, be int32
	var at, O, r, cG, P, cH, bf, cI, cJ, cK, cL, cM, au, cN, cO, cP int32
	var x, av, bg, cQ, cR, cS, cT, cU, cV, cW, aw, cX, cY, s, ax, ay int32
	var cZ, bh, c0, c1, az, c2, aA, c3, c4, aB, c5, bi, c6, c7, c8, bj int32
	var bk, c9, da, db, dc, dd, de, aC, df, dg, dh, di, dj, y, dk, Q int32
	var dl, dm, dn, bl, do, R, S, T, dp, dq, dr, j, ds, aD, aE, bm int32
	var dt, aF, z, U, t, du, V, dv, bn, dw, dx, dy, dz, dA, W, dB int32
	var dC, dD, dE, aG, aH, X, bo, dF, dG, dH, dI, dJ, dK, dL, bp, dM int32
	var dN, A, aI, aJ, dO, bq, aK, dP, dQ, br, dR, dS, dT, dU, dV, dW int32
	var dX, Y, dY, dZ, d0, bs, d1, bt, d2, aL, aM, d3, Z, d4, d5, d6 int32
	var bu, d7, aa, ab, ac, d8, d9, ea, k, eb, aN, aO, bv, ec, aP, B int32
	var ad, C, ed, ae, ee, bw, ef, eg, eh, ei, ej, af, ek, el, em, en int32
	var aQ, aR, ag, bx, eo, ep, eq, er, es, et, eu, by, ev, ew, D, aS int32
	var aT, ex, bz, aU, ey, ez, bA, eA, eB, eC, eD, eE, eF, eG, ah, eH int32
	var eI, eJ, bB, eK, bC, eL, aV, bD, eM, aW, eN, eO, eP, eQ, f, g int32
	var h, i, eR, eS, eT, eU, eV, eW, E, eX, eY, eZ int32
	_ = eO
	F = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = l0
	n = l1
	o = l2
	p = l3
	aX = F
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	e = F
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	b = aX
	ai = F
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	a0 = F
	a1 = ai
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	aj = d
	H = n
	q = p
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	I = aj
u:
	b0 = m.G1
	a3 = 0
	if base.B2i32(b0 == a3)|base.B2i32(e == a3) != 0 {
		goto v
	}
	ba = I
w:
	cx = m.G1
	if cx == 0 {
		goto a
	}
	w = ba
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	N = H
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = w
B:
	cC = m.G1
	if cC == 0 {
		goto a
	}
	l = bc
	ap = N
	aq = q
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	at = l
	O = ap
	r = aq
E:
	cG = m.G1
	if cG == 0 {
		goto F
	}
	P = at
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	dj = m.G1
	if dj == 0 {
		goto a
	}
	y = P
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	Q = O
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bl = y
N:
	do = m.G1
	if do == 0 {
		goto a
	}
	R = bl
	S = Q
	T = r
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	j = R
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	z = j
	U = S
	t = T
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	V = U
U:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bt = z
W:
	d2 = m.G1
	if d2 == 0 {
		goto a
	}
	aL = bt
	aM = V
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
	Z = aL
Z:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	bu = Z
ab:
	d7 = m.G1
	if d7 == 0 {
		goto a
	}
	aa = bu
	ab = aM
	ac = t
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	k = aa
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
	B = k
	ad = ab
	C = ac
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	ae = ad
ai:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	bC = B
ak:
	eL = m.G1
	if eL == 0 {
		goto a
	}
	aV = bC
	bD = ae
al:
	eM = m.G1
	if eM == 0 {
		goto am
	}
	aW = aV
an:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
a:
	eQ = m.G1
	if eQ == 0 {
		goto ap
	}
aq:
	m.StepsLeft = c
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bJ
	n = bK
	o = bL
	p = bM
	aX = bN
	goto k
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = i
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = c
	return
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto m
n:
	bW = m.G0
	aY = bW - 32
	m.G0 = aY
	b = aY
	ai = base.B2i32(d == 0)
	goto o
p:
	if ai != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = aZ&31 - 1
	a1 = aZ
	goto q
r:
	switch a0 {
	case 0:
		l = d
		ap = n
		aq = p
		goto C
	case 1, 2:
		R = d
		S = n
		T = p
		goto O
	default:
		aa = d
		ab = n
		ac = p
		goto ac
	case 25:
	}
	if a1&127007 != 53274 {
		goto a
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = a2
	H = base.B2i32(a2&67108864 == G)
	q = d + 12
	goto s
t:
	if H != 0 {
		w = aj
		goto x
	}
	I = b + 4
	goto u
v:
	a4 = 0
	b1 = m.G1
	if b1 == 2 {
		goto ar
	}
	ak = q
	al = 3922
	K = I
	a5 = a4
as:
	ca = m.G1
	if ca == 2 {
		goto at
	}
	a6 = a4
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	am = al
	an = a5
aw:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a8 = K
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cw = m.G1
	if cw == 1 {
		f = I
		g = H
		h = q
		i = 0
		goto b
	}
	ba = a9
	goto w
ar:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = b6
	al = b7
	K = b8
	a5 = b9
	goto as
aA:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ao
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a9 = 0
	goto e
at:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	a6 = cg
	goto au
av:
	ci = m.G0
	v = ci - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	am = v + 8
	an = v
	goto aw
ax:
	ao = 0
	m.StepsLeft = c - 1
	ck = Fn5753(m, ak, 3410, ao, am, ao)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aA
	}
	a8 = ck
	goto ay
az:
	m.G0 = an + 16
	a9 = a8
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	N = b + 4
	goto z
A:
	m.StepsLeft = c - 1
	cA = Fn5686(m, w, 3923, N)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cB = m.G1
	if cB == bb {
		f = w
		g = N
		h = q
		i = bb
		goto b
	}
	bc = cA
	goto B
D:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	if cE&96 != 0 {
		goto aB
	}
	as = l
aC:
	if as != 0 {
		goto aD
	}
	bd = 0
aE:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = be
	O = base.B2i32(be&67108864 == 0)
	r = bd
	goto E
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(l+12)))
	as = cF
	goto aC
aD:
	bd = as + 12
	goto aE
F:
	if O != 0 {
		y = at
		goto J
	}
	P = b + 4
	goto G
H:
	bf = 0
	cI = m.G1
	if cI == 2 {
		goto aF
	}
	x = r
	av = 3922
	bg = bf
aG:
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aw = bf
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	ax = av
	ay = bg
aK:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(aw == bh) != 0 {
		goto aL
	}
	az = x
aM:
	c2 = m.G1
	if c2 != 0 {
		goto aN
	}
	aA = base.B2i32(az == 0)
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aB = aA
aQ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	c7 = m.G1
	if c7 == 0 {
		goto aT
	}
aU:
	c8 = m.G1
	if c8 == 0 {
		goto aV
	}
f:
	di = m.G1
	if di == 1 {
		f = P
		g = O
		h = r
		i = 2
		goto b
	}
	goto I
aF:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	x = cN
	av = cO
	bg = cP
	goto aG
g:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bk
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto f
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aw = cW
	goto aI
aJ:
	cY = m.G0
	s = cY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	ax = s + 4
	ay = s
	goto aK
aL:
	m.StepsLeft = c - 1
	c0 = Fn5756(m, x, 1868, ax)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bj = x
		bk = 0
		goto g
	}
	az = c0
	goto aM
aN:
	aA = az
	goto aO
aP:
	if aA != 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[19]))
	aB = c4
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn2269(m, aB, 16828531, 0)
	a = m.M
	c = m.StepsLeft
	bi = 1
	c6 = m.G1
	if c6 == bi {
		bj = aB
		bk = bi
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = ay + 16
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	dm = Fn5686(m, y, 3923, Q)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = y
		g = Q
		h = r
		i = 3
		goto b
	}
	bl = dm
	goto N
P:
	m.StepsLeft = c - 1
	dq = Fn6752(m, R)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = R
		g = S
		h = T
		i = 4
		goto b
	}
	j = dq
	goto Q
R:
	if j == 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 26 {
		goto c
	}
	if aE&127002 == 53274 {
		goto c
	}
	if aE&131072 != 0 {
		goto aW
	}
	bm = 1610612736
aX:
	aF = bm
aY:
	z = j + 12
	U = base.B2i32(aF&67108864 == 0)
	t = aF
	goto S
c:
	dt = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aF = dt
	goto aY
aW:
	bm = 1879048193
	goto aX
T:
	if U != 0 {
		aL = z
		aM = U
		goto X
	}
	V = b + 4
	goto U
V:
	bn = 0
	dw = m.G1
	if dw == 2 {
		goto aZ
	}
	aG = z
	aH = 3922
	X = V
	bo = bn
a0:
	dF = m.G1
	if dF == 2 {
		goto a1
	}
	bp = bn
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	aI = aH
	aJ = bo
a4:
	dO = m.G1
	bq = 0
	if base.B2i32(dO == bq)|base.B2i32(bp == bq) != 0 {
		goto a5
	}
	br = X
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		f = z
		g = V
		h = t
		i = 5
		goto b
	}
	bt = bs
	goto W
aZ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aG = dB
	aH = dC
	X = dD
	bo = dE
	goto a0
a8:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aK
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto h
a1:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bp = dL
	goto a2
a3:
	dN = m.G0
	A = dN - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	aI = A + 8
	aJ = A
	goto a4
a5:
	aK = 0
	m.StepsLeft = c - 1
	dP = Fn5753(m, aG, 3410, aK, aI, aK)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a8
	}
	br = dP
	goto a6
a7:
	m.G0 = aJ + 16
	bs = br
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Z = b + 4
	goto Z
aa:
	m.StepsLeft = c - 1
	d5 = Fn5686(m, t, 3923, Z)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		f = Z
		g = aM
		h = t
		i = 6
		goto b
	}
	bu = d5
	goto ab
ad:
	m.StepsLeft = c - 1
	d9 = Fn6752(m, aa)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		f = aa
		g = ab
		h = ac
		i = 7
		goto b
	}
	k = d9
	goto ae
af:
	if k == 0 {
		goto a
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&31 != 26 {
		goto d
	}
	if aO&127002 == 53274 {
		goto d
	}
	if aO&131072 != 0 {
		goto a9
	}
	bv = 1610612736
ba:
	aP = bv
bb:
	B = k + 12
	ad = base.B2i32(aP&67108864 == 0)
	C = aP
	goto ag
d:
	ec = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = ec
	goto bb
a9:
	bv = 1879048193
	goto ba
ah:
	if ad != 0 {
		aV = B
		bD = ad
		goto al
	}
	ae = b + 4
	goto ai
aj:
	bw = 0
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	aQ = B
	aR = 3922
	ag = ae
	bx = bw
bd:
	eo = m.G1
	if eo == 2 {
		goto be
	}
	by = bw
bf:
	ev = m.G1
	if ev == 0 {
		goto bg
	}
	aS = aR
	aT = bx
bh:
	ex = m.G1
	bz = 0
	if base.B2i32(ex == bz)|base.B2i32(by == bz) != 0 {
		goto bi
	}
	bA = ag
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eK = m.G1
	if eK == 1 {
		f = B
		g = ae
		h = C
		i = 8
		goto b
	}
	bC = bB
	goto ak
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	em = *(*int32)(unsafe.Add(a, uint32(af)+8))
	en = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aQ = ek
	aR = el
	ag = em
	bx = en
	goto bd
bl:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aU
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bB = 0
	goto i
be:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	by = eu
	goto bf
bg:
	ew = m.G0
	D = ew - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	aS = D + 8
	aT = D
	goto bh
bi:
	aU = 0
	m.StepsLeft = c - 1
	ey = Fn5753(m, aQ, 3410, aU, aS, aU)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bl
	}
	bA = ey
	goto bj
bk:
	m.G0 = aT + 16
	bB = bA
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = b + 4
	goto an
ao:
	m.StepsLeft = c - 1
	eO = Fn5686(m, C, 3923, aW)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = aW
		g = bD
		h = C
		i = 9
		goto b
	}
	goto a
ap:
	m.G0 = b + 32
	goto aq
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, d, j, k, a3, a4, a5, ap, aq, ar, as, at int32
	var au, a6, av, cd, ce, cf, cg, ch, ci, cj, t, ck, cl, aw, a7, a8 int32
	var a9, cm, N, O, x, ax, cn, ba, co, cp, P, cq, bb, cr, ay, cs int32
	var az, bc, bd, be, bf, bg, aA, ct, bh, bi, cu, Q, cv, aB, l, q int32
	var e, r, R, S, T, h, i, n, o, cw, bj, cx, bk, cy, bl, U int32
	var bm, bn, cz, cA, bo, p, u, aC, cB, bp, cC, cD, bq, aD, V, aE int32
	var cE, br, cF, cG, y, aF, aG, aH, cH, cI, bs, cJ, bt, aI, W, aJ int32
	var aK, cK, cL, cM, bu, bv, bw, bx, X, cN, Y, by, s, bz, aL, Z int32
	var aa, bA, v, cO, cP, cQ, cR, aM, bB, bC, w, bD, bE, aN, bF, bG int32
	var bH, aO, bI, aP, bJ, bK, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cS, cT, ab, cU, cV, cW, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, cX, bL, cY, cZ, c0, c1, c2, c3, c4, bM, c5, c6, c7, c8 int32
	var c9, da, db, bN, dc, dd, bO, bP, a0, de, bQ, bR, df, dg, dh, di int32
	var dj, dk, dl, bS, dm, dn, do, dp, dq, dr, ds, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, dt, du, dv, dw, dx, dy, f, dz int32
	var dA, dB int32
	var dC, dD, a1, bT, a2, ao int64
	g = 0
	bU = m.G1
	if bU == 2 {
		goto d
	}
	d = l0
	j = l1
	k = l2
	a3 = g
	a4 = g
	a5 = g
	ap = g
	aq = g
	ar = g
	as = g
	at = g
	au = g
	a6 = g
	av = g
e:
	cd = m.G1
	if cd == 2 {
		goto f
	}
	t = g
g:
	ck = m.G1
	if ck == 0 {
		goto h
	}
	N = a3
	O = a4
	x = a5
	ax = a6
i:
	cn = m.G1
	if cn == 0 {
		goto j
	}
	l = N
	q = O
	e = x
	r = ap
	R = aq
	S = ar
	T = g
	h = as
	i = at
	n = au
	o = av
	bT = 0
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	p = q
	u = R
	aC = S
m:
	cB = m.G1
	bp = 0
	if base.B2i32(cB == bp)|base.B2i32(t == bp) != 0 {
		goto n
	}
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	V = r
	aE = aC
q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	y = p
	aF = V
	aG = u
	aH = aE
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
w:
	aI = y
	W = aF
	aJ = aG
	aK = aH
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	bu = aK
z:
	bv = aI
	bw = W
	bx = aJ
	X = bu
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	aQ = l
	aR = bv
	aS = e
	aT = bw
	aU = bx
	aV = X
	aW = h
	aX = i
	aY = n
	aZ = o
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	ab = d
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ac = ab
	ad = j
	ae = aQ
	af = aR
	ag = aS
	ah = aT
	ai = aU
	aj = aV
	ak = aW
	al = aX
	am = aY
	an = aZ
b:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 4) != 0 {
		goto I
	}
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 56
	bY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bZ
	j = cc
	k = b0
	a3 = b1
	a4 = b2
	a5 = b3
	ap = b4
	aq = b5
	ar = b8
	as = b6
	at = b7
	au = b9
	a6 = ca
	av = cb
	goto e
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = K
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 56
	m.StepsLeft = b
	return 0
f:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	t = cj
	goto g
h:
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aw = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cl+aw)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aw)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+aw)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	N = a8
	O = cm & 1
	x = a9
	ax = a7
	goto i
j:
	if O == 0 {
		goto L
	}
M:
	ba = x + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if co&1 == 0 {
		goto N
	}
	P = ba
O:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cq == 3 {
		goto P
	}
	az = P
Q:
	bc = 16
	bd = *(*int32)(unsafe.Add(a, uint32(k+bc)))
	be = 4
	bf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+be)))
	a1 = *(*int64)(unsafe.Add(a, uint32(bg+bc)))
	aA = base.I32_wrap_i64(a1)
	if aA&1 == 0 {
		goto R
	}
	bh = base.I32_wrap_i64(int64(uint64(a1)>>40)) & 255
S:
	bi = *(*int32)(unsafe.Add(a, uint32(j+be)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(cu)))
	if Q&1 != 0 {
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aB = cv
U:
	l = az
	q = bg
	e = bi - bd<<2
	r = Q
	R = base.B2i32(aB&16 == 0)
	S = aB
	T = aA
	h = bf
	i = bh
	n = bd
	o = bi
	bT = a1
	goto k
L:
	dC = *(*int64)(unsafe.Add(a, uint32(N+16)))
	dD = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if dC != dD {
		aQ = N
		aR = O
		aS = x
		aT = ap
		aU = aq
		aV = ar
		aW = as
		aX = at
		aY = au
		aZ = av
		goto C
	}
	goto M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	P = cp
	goto O
P:
	bb = P
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cs == 3 {
		bb = ay
		goto V
	}
	az = ay
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bh = ct
	goto S
T:
	aB = int32(uint32(Q) >> 4)
	goto U
l:
	if R != 0 {
		y = q
		aF = r
		aG = R
		aH = S
		goto u
	}
	bj = 8
	cx = *(*int32)(unsafe.Add(a, uint32(q+bj)))
	bk = 2
	cy = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bl = 28
	U = *(*int32)(unsafe.Add(a, uint32(d+bj)))
	if uint32(U-bl) <= uint32(cx<<(uint(bk)%32)+e+cy<<(uint(bk)%32)+bl) {
		ac = d
		ad = j
		ae = l
		af = q
		ag = e
		ah = r
		ai = U
		aj = S
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	a2 = bT & 1
	bm = base.B2i32(a2 == 0)
	if a2 == 0 {
		goto W
	}
	bn = q + 17
X:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cz&24958 != 0 {
		aI = q
		W = r
		aJ = U
		aK = bm
		goto x
	}
	if base.I32_wrap_i64(a2) == 0 {
		goto Y
	}
	bo = int32(uint32(T) >> 24)
Z:
	p = bo
	u = U
	aC = bm
	goto m
W:
	bn = T
	goto X
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bo = cA
	goto Z
n:
	m.StepsLeft = b - 1
	Fn7180(m, u, k, r, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = r
		F = u
		G = aC
		H = h
		I = i
		J = n
		K = o
		L = 0
		goto a
	}
	goto o
p:
	bq = 0
	aD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aD == p {
		bv = p
		bw = aD
		bx = u
		X = bq
		goto A
	}
	V = aD
	aE = bq
	goto q
r:
	m.StepsLeft = b - 1
	Fn7210(m, d, h, 0, V, p, p)
	a = m.M
	b = m.StepsLeft
	br = 1
	cF = m.G1
	if cF == br {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = V
		F = u
		G = aE
		H = h
		I = i
		J = n
		K = o
		L = br
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cI = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bs = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bt = 28
	if uint32(j-bt) <= uint32(e+cI<<(uint(bs)%32)+cJ<<(uint(bs)%32)+bt) {
		ac = d
		ad = j
		ae = l
		af = y
		ag = e
		ah = aF
		ai = aG
		aj = aH
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	goto w
y:
	m.StepsLeft = b - 1
	cL = Fn7214(m, d, h, k, W, e, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		z = d
		A = j
		B = l
		C = aI
		D = e
		E = W
		F = aJ
		G = aK
		H = h
		I = i
		J = n
		K = o
		L = 2
		goto a
	}
	bu = cL
	goto z
B:
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(j+Y))) = e - Y
	by = 8
	s = *(*int32)(unsafe.Add(a, uint32(d+by)))
	bz = 28
	aL = s - bz
	Z = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+by)))
	bA = 2
	v = e + aa<<(uint(bA)%32)
	cO = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
	if uint32(aL) <= uint32(v+cO<<(uint(bA)%32)+bz) {
		ac = d
		ad = s
		ae = l
		af = Z
		ag = e
		ah = v
		ai = aa
		aj = X
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = aa - i
	if aM <= 0 {
		goto c
	}
	bB = aM & 7
	if uint32(i-aa) <= 4294967288 {
		goto aa
	}
	bF = 0
ab:
	bG = 2
	bH = bB
	aO = o + (i<<2 + bF<<(uint(bG)%32) - n<<(uint(bG)%32))
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 2
	bI = bH - 1
	if bI != 0 {
		bH = bI
		aO = aO + 4
		goto ac
	}
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	aP = 8
	bJ = v + aP
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 572653889
	*(*int32)(unsafe.Add(a, uint32(v+4))) = cP | 1
	*(*int64)(unsafe.Add(a, uint32(s-aP))) = 0
	bK = 12
	*(*int32)(unsafe.Add(a, uint32(s-bK))) = bJ
	*(*int32)(unsafe.Add(a, uint32(s-20))) = h
	*(*int32)(unsafe.Add(a, uint32(s-24))) = v + bK
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + X<<2
	*(*int32)(unsafe.Add(a, uint32(s-16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = aL
	m.StepsLeft = b
	return 10
aa:
	bC = 0
	w = e + i<<2
	bD = bC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+24))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+16))) = ao
	bE = 8
	*(*int64)(unsafe.Add(a, uint32(w+bE))) = ao
	aN = bD - bE
	if aN != bC-aM&2147483640 {
		w = w + 32
		bD = aN
		goto ad
	}
	if bB == 0 {
		goto c
	}
	bF = 0 - aN
	goto ab
D:
	cT = *(*int32)(unsafe.Add(a, _consts[19]))
	ab = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16810934, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		z = ab
		A = j
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		G = aV
		H = aW
		I = aX
		J = aY
		K = aZ
		L = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bL = 0
	cY = m.G1
	if cY == 2 {
		goto ae
	}
	bM = bL
af:
	c5 = m.G1
	if c5 == 2 {
		goto ag
	}
	bN = bL
ah:
	dc = m.G1
	if dc == 0 {
		goto ai
	}
	a0 = bM
aj:
	de = m.G1
	bQ = 0
	if base.B2i32(de == bQ)|base.B2i32(bN == bQ) != 0 {
		goto ak
	}
al:
	dg = m.G1
	if dg == 0 {
		goto am
	}
an:
	dr = m.G1
	if dr == 1 {
		z = ac
		A = ad
		B = ae
		C = af
		D = ag
		E = ah
		F = ai
		G = aj
		H = ak
		I = al
		J = am
		K = an
		L = 4
		goto a
	}
	goto J
ae:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bM = c4
	goto af
ao:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bS
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bS
	goto an
ag:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = db
	goto ah
ai:
	dd = m.G0
	bO = dd - 16
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	a0 = bP
	goto aj
ak:
	bR = 1
	m.StepsLeft = b - 1
	Fn6871(m, a0, bR)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bR {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, c, j, q, k, ad, F, aR, aS int32
	var aT, aU, aV, aW, aX, aY, ae, aZ, a0, cc, cd, ce, cf, cg, ch, ci int32
	var l, cj, ck, a1, cl, a2, af, cm, a3, cn, co, a4, a5, cp, a6, cq int32
	var cr, a7, cs, L, b, N, h, ag, n, ah, G, H, ai, aj, ct, cu int32
	var cv, ak, a8, cw, O, P, al, am, cx, a9, ba, cy, bb, bc, bd, be int32
	var cz, bf, an, bg, bh, bi, o, r, i, p, Q, cA, bj, R, S, bk int32
	var bl, T, bm, ao, bn, cB, cC, U, s, ap, I, cD, cE, bo, cF, t int32
	var cG, cH, aq, ar, as, cI, bp, bq, cJ, V, W, J, at, cK, cL, X int32
	var cM, cN, cO, br, bs, cP, cQ, bt, cR, Y, Z, cS, cT, bu, cU, au int32
	var bv, aa, av, aw, ab, ax, cV, cW, bw, bx, by, bz, bA, cX, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, cY, bB, cZ, c0, c1, c2, c3, c4, c5 int32
	var bC, c6, c7, c8, c9, da, db, dc, bD, dd, de, bE, bF, aH, df, bG int32
	var bH, dg, dh, di, dj, dk, dl, dm, bI, dn, do, dp, dq, dr, ds, dt int32
	var aI, aJ, K, ac, aK, aL, aM, aN, aO, du, dv, dw, bJ, aP, bK, bL int32
	var bM, aQ, bN, bO, bP, dx, dy, dz, dA, u, v, w, x, y, z, A int32
	var B, C, D, E, dB, dC, dD, dE, dF, dG, f, dH, dI, dJ int32
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto b
	}
	c = l0
	j = l1
	q = l2
	k = l3
	ad = l4
	F = l5
	aR = g
	aS = g
	aT = g
	aU = g
	aV = g
	aW = g
	aX = g
	aY = g
	ae = g
	aZ = g
	a0 = g
c:
	cc = m.G1
	if cc == 2 {
		goto d
	}
	l = g
e:
	cj = m.G1
	if cj == 0 {
		goto f
	}
	L = q
	b = aR
	N = aS
	h = aT
	ag = aU
	n = aV
	ah = aW
	G = aX
	H = aY
	ai = aZ
	aj = a0
g:
	ct = m.G1
	if ct == 0 {
		goto h
	}
	O = L
	P = N
	al = ag
	am = ah
i:
	cx = m.G1
	a9 = 0
	if base.B2i32(cx == a9)|base.B2i32(l == a9) != 0 {
		goto j
	}
k:
	bb = O
	bc = P
	bd = al
	be = am
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	o = bb
	r = bc
	i = bd
	p = be
	Q = ae
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	U = o
	s = F
	ap = r
	I = Q
p:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	t = U
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	V = j
	W = k
	J = ap
	at = h
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	X = V
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	br = X
x:
	bs = br
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	Y = bs
	Z = at
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	aa = c
	av = Y
	aw = W
	ab = Z
	ax = i
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bw = aa
	bx = av
	by = aw
	bz = ab
	bA = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	ay = bw
	az = bx
	aA = t
	aB = by
	aC = s
	aD = J
	aE = bz
	aF = bA
	aG = I
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	aI = ay
	aJ = az
	K = aA
	ac = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	bJ = aI
	aP = aJ
	bK = K
	bL = ac
	bM = aK
	aQ = aL
	bN = aM
	bO = aN
	bP = aO
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 6) != 0 {
		goto S
	}
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 68
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bV
	j = cb
	q = bW
	k = bX
	ad = bY
	F = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = b3
	aV = b4
	aW = b5
	aX = b6
	aY = b7
	ae = b8
	aZ = b9
	a0 = ca
	goto c
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 68
	m.StepsLeft = d
	return 0
d:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto e
f:
	ck = m.G0
	a1 = ck + -64
	m.G0 = a1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if cl == 1 {
		goto V
	}
	a2 = 1431634051
W:
	af = 8
	cm = *(*int32)(unsafe.Add(a, uint32(q+af)))
	a3 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(q+a3)))
	co = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(co+af)))
	a5 = a4 + af
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cr+a3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a7+20))))
	L = a7
	b = a1
	N = base.B2i32(cs&32 == 0)
	h = cp
	ag = a5
	n = cq
	ah = a6
	G = a4
	H = cn
	ai = a2
	aj = cm
	goto g
V:
	a2 = 1431635075
	goto W
h:
	if N != 0 {
		bb = L
		bc = N
		bd = ag
		be = ah
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if n&1 != 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ak = cv
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	O = L + 16
	P = b + 20
	al = ak
	am = a8
	goto i
X:
	ak = int32(uint32(n) >> 17)
	goto Y
j:
	ba = 0
	m.StepsLeft = d - 1
	Fn7372(m, P, O, ba)
	a = m.M
	d = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		u = c
		v = j
		w = O
		x = k
		y = F
		z = P
		A = h
		B = al
		C = am
		D = ae
		E = ba
		goto a
	}
	goto k
m:
	bf = c + 8
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 28
	bh = an - bg
	bi = *(*int32)(unsafe.Add(a, uint32(an+4)))
	o = an
	r = bi
	i = bh
	p = bf
	Q = base.B2i32(uint32(bh) <= uint32(bi+bg))
	goto n
o:
	if Q != 0 {
		ay = c
		az = j
		aA = o
		aB = k
		aC = F
		aD = r
		aE = h
		aF = i
		aG = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bj = 8
	R = r + bj
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(o-bj))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bk = 12
	*(*int32)(unsafe.Add(a, uint32(o-bk))) = R
	*(*int32)(unsafe.Add(a, uint32(o-20))) = S
	*(*int32)(unsafe.Add(a, uint32(o-24))) = r + bk
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(o-bl))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	T = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	bm = base.B2i32(T < S)
	if bm == S {
		goto Z
	}
	bn = bm
aa:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	cB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = cC
	s = cB
	ap = bn
	I = R
	goto p
Z:
	ao = base.B2i32(uint32(T) < uint32(k)) | base.B2i32(k < T)
	if ao != 0 {
		aI = c
		aJ = j
		K = T
		ac = k
		aK = F
		aL = ao
		aM = h
		aN = i
		aO = R
		goto L
	}
	bn = ao
	goto aa
q:
	m.StepsLeft = d - 1
	cE = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, k, ad, U)
	a = m.M
	d = m.StepsLeft
	bo = 1
	cF = m.G1
	if cF == bo {
		u = c
		v = j
		w = U
		x = k
		y = s
		z = ap
		A = h
		B = i
		C = p
		D = I
		E = bo
		goto a
	}
	t = cE
	goto r
s:
	cH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = cH + 28
	if j != aq {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = bp ^ -1
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = base.B2i32(bq&cJ == 0)
	W = bq
	J = aq
	at = bp
	goto t
ab:
	ar = c + 84
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as&2 == 0 {
		bJ = c
		aP = j
		bK = t
		bL = as
		bM = s
		aQ = aq
		bN = ar
		bO = i
		bP = I
		goto P
	}
	cI = as & 253
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cI)
	goto ac
u:
	if V != 0 {
		bs = V
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	X = cL
	goto v
w:
	m.StepsLeft = d - 1
	cN = Fn6286(m, X, 0)
	a = m.M
	d = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		u = c
		v = X
		w = t
		x = W
		y = s
		z = J
		A = at
		B = i
		C = p
		D = I
		E = 2
		goto a
	}
	br = cN
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = J
	cQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bt+20))))
	Y = base.B2i32(cR&64 == 0)
	Z = bt
	goto A
B:
	if Y != 0 {
		bw = c
		bx = Y
		by = W
		bz = Z
		bA = i
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(cT+32)))
	if n&1 != 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n+8)))
	au = cU
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = b + 20
	av = bv
	aw = bu
	ab = Z + 16
	ax = au
	goto C
ad:
	au = int32(uint32(n) >> 17)
	goto ae
D:
	m.StepsLeft = d - 1
	Fn7372(m, aa, ab, 0)
	a = m.M
	d = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = aa
		v = av
		w = t
		x = aw
		y = s
		z = J
		A = ab
		B = ax
		C = p
		D = I
		E = 3
		goto a
	}
	goto E
G:
	m.G0 = b - -64
	m.StepsLeft = d
	return t
I:
	bB = 0
	cZ = m.G1
	if cZ == 2 {
		goto af
	}
	bC = bB
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bD = bB
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aH = bC
ak:
	df = m.G1
	bG = 0
	if base.B2i32(df == bG)|base.B2i32(bD == bG) != 0 {
		goto al
	}
am:
	dh = m.G1
	if dh == 0 {
		goto an
	}
ao:
	ds = m.G1
	if ds == 1 {
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = aE
		B = aF
		C = p
		D = aG
		E = 4
		goto a
	}
	goto J
af:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bC = c5
	goto ag
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bI
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aH
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bI
	goto ao
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bD = dc
	goto ai
aj:
	de = m.G0
	bE = de - 16
	m.G0 = bE
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bF
	aH = bF
	goto ak
al:
	bH = 1
	m.StepsLeft = d - 1
	Fn6871(m, aH, bH)
	a = m.M
	d = m.StepsLeft
	dg = m.G1
	if dg == bH {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = d - 1
	Fn6875(m, ac, K, K)
	a = m.M
	d = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		u = aI
		v = aJ
		w = K
		x = ac
		y = aK
		z = aL
		A = aM
		B = aN
		C = p
		D = aO
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	goto R
S:
	m.StepsLeft = d - 1
	Fn2289(m, 16932694, b)
	a = m.M
	d = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		u = bJ
		v = aP
		w = bK
		x = bL
		y = bM
		z = aQ
		A = bN
		B = bO
		C = p
		D = bP
		E = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	p := m.StepsLeft
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	a := m.M
	var g, ar, as, at, au, av, k, aw, ax, ay, az, aA, aB, aC, l, b int32
	var d, I, J, K, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, e int32
	var O, aM, P, aN, Q, aO, aP, aQ, aR, aS, aT, v, q, R, aU, S int32
	var aV, T, aW, U, V, r, W, f, X, aX, Y, Z, w, aY, aZ, c int32
	var aa, a0, ab, ac, a1, a2, ad, a3, ae, af, x, y, z, s, A, a4 int32
	var ag, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, bh, B int32
	var ah, C, D, E, t, F, G, bi, bj, bk, bl, bm, bn, bo, ai, bp int32
	var aj, n, ak, bq, br, H, al, am, u, bs, an, bt, bu, ao, h, bv int32
	var bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, ap, bG, aq, bH, bI int32
	var bJ, bK, bL, bM, bN, o, bO, bP, bQ int32
	var bR, bS, bT, bU int64
	g = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	l = l0
	b = l1
	d = l3
	I = g
	J = g
	K = g
	L = g
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	N = g
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = l
	y = I
	z = J
	s = K
	A = L
m:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(N == ag) != 0 {
		goto n
	}
	aq = b
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = aw
	b = ax
	d = ay
	I = az
	J = aC
	K = aB
	L = aA
	goto i
q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
	m.StepsLeft = p
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto k
l:
	aL = m.G0
	e = aL - 32
	m.G0 = e
	if d != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = aS + aT
c:
	q = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch R - 54 {
	case 0, 12, 30, 46, 69:
		c = q
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	case 33:
		goto x
	case 88:
		goto y
	default:
	}
	switch R - 6 {
	case 0, 2:
		c = q
		goto a
	default:
	}
u:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	r = aU
b:
	W = r & 2
z:
	f = 0
	if d == f {
		c = f
		goto a
	}
	if W == 0 {
		c = f
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch X - 54 {
	case 0, 12, 30, 46, 69:
		c = f
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto A
	case 31:
		goto B
	case 32:
		goto C
	case 33:
		goto D
	default:
	}
	switch X - 6 {
	case 0, 2:
		c = f
		goto a
	default:
	}
A:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	w = aX
d:
	if w&2 != 0 {
		goto e
	}
	c = f
a:
	aa = l + 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v - ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l2 != 0 {
		goto E
	}
	ae = 0
	af = g
F:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bS
	x = e + 8
	y = ab
	z = a1
	s = e
	A = c
	goto m
r:
	O = 8
	aM = *(*int32)(unsafe.Add(a, uint32(d+O)))
	P = 12
	aN = *(*int32)(unsafe.Add(a, uint32(d+P)))
	Q = aM + aN
	aO = *(*int32)(unsafe.Add(a, uint32(b+O)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+P)))
	if uint32(aO+aP) < uint32(Q) {
		v = Q
		goto c
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l+172)))
	v = aQ - aR
	goto c
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if V&8192 != 0 {
		c = q
		goto a
	}
	r = V
	goto b
x:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if U&4 == 0 {
		r = U
		goto b
	}
	c = q
	goto a
w:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	W = aW & 16
	goto z
y:
	S = b + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = aV | 18
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	r = T
	goto b
e:
	c = 2
	goto a
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aY&16 == 0 {
		c = f
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+477))))
	if aZ != 1 {
		c = f
		goto a
	}
	goto e
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Z&8192 != 0 {
		c = f
		goto a
	}
	w = Z
	goto d
D:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Y&4 == 0 {
		w = Y
		goto d
	}
	c = f
	goto a
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l+172)))
	ae = a2 - ad
	af = ad - a3
	goto F
n:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	B = s
	ah = g
	C = x
	D = b
	E = d
	t = z
	F = y
	G = A
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	ai = g
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	n = ah
	ak = g
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(ai == an) != 0 {
		goto O
	}
	ao = n
P:
	h = ao
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G1
	if bG == 1 {
		goto q
	}
	aq = ap
	goto o
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	B = bh
	ah = bf
	C = bc
	D = bd
	E = be
	t = ba
	F = bg
	G = bb
	goto H
S:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 32
	ap = 0
	goto f
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = bo
	goto J
K:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aj
	ak = base.B2i32(aj == 0)
	goto L
M:
	if ak != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = *(*int32)(unsafe.Add(a, uint32(n+8)))
	al = br - H
	am = n + H
	u = (-12 - am) & 3
	if uint32(al) < uint32(u) {
		goto g
	}
	if !(uint32(al-u) < 32) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = u + H + 32
		h = u + (am + 12)
		goto Q
	}
g:
	goto N
O:
	m.StepsLeft = p - 1
	bt = Fn7452(m, t, 32, 4)
	a = m.M
	p = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto S
	}
	ao = bt
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(G)
	bw = 8
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bw)
	bT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bU
	ap = h
	goto f
p:
	m.G0 = s + 32
	m.StepsLeft = p
	return aq
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, g, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, F, d, z, e, I, K, aF, aG, aH, aI, aJ, aK int32
	var T, br, bs, bt, bu, bv, bw, bx, j, by, bz, ax, bA, aL, aM, aN int32
	var c, U, L, N, n, O, bB, aO, bC, bD, bE, h, bF, bG, bH, V int32
	var W, X, Y, bI, aP, bJ, P, G, H, y, bK, bL, bM, Z, bN, bO int32
	var aa, bP, Q, aQ, bQ, aR, bR, bS, ab, ac, ad, ae, bT, bU, af, D int32
	var k, l, bV, aS, bW, bX, aT, bY, ag, bZ, b0, b1, aU, b2, ah, A int32
	var b3, E, ay, ai, b4, b5, b6, aj, b7, b8, b9, ca, B, ak, cb, cc int32
	var cd, ce, aV, aW, aX, aY, al, cf, cg, ch, aZ, a0, a1, az, R, S int32
	var ci, am, cj, a2, ck, cl, an, cm, ao, ap, cn, a3, co, cp, aq, J int32
	var ar, as, at, au, av, cq, aA, aB, cr, cs, ct, cu, cv, cw, o, p int32
	var q, r, s, t, u, v, w, cx, cy, cz, cA, cB, cC, i, cD, cE int32
	var cF int32
	var cG, f, a4, aC, cH, aw, a5, aD, a6, a7, aE, a8, x int64
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	F = l0
	d = l1
	z = l2
	e = l3
	I = l4
	K = l5
	aF = C
	aG = C
	aH = C
	aI = C
	aJ = C
	aK = C
	T = C
	f = 0
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	j = C
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	c = aF
	U = aG
	L = aH
	N = aI
	n = aJ
	O = aK
k:
	bB = m.G1
	aO = 0
	if base.B2i32(bB == aO)|base.B2i32(j == aO) != 0 {
		goto l
	}
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	h = U
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	V = L
	W = N
	X = O
	Y = T
q:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	P = V
	G = W
	H = X
	y = Y
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM != 0 {
		goto w
	}
	Z = base.B2i32(z != 2)
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	aa = Z
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	ab = aa
	ac = P
	ad = G
	ae = H
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	af = ab
	D = ac
	k = ad
	l = ae
b:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	ag = af
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
	ah = ag
	A = h
J:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	E = D
L:
	ay = ah
	ai = n
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 != 0 {
		goto P
	}
	aj = c + 16
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	b9 = m.G1
	if b9 == 0 {
		goto T
	}
	B = aj
	ak = ai
U:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 7) != 0 {
		goto V
	}
W:
	cd = m.G1
	if cd == 0 {
		goto X
	}
	al = ak
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	ch = m.G1
	if ch == 0 {
		goto ab
	}
	a1 = B
ac:
	az = a1
	R = E
	S = al
e:
	ci = m.G1
	if ci != 0 {
		goto ad
	}
	am = c + 24
ae:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 9) != 0 {
		goto af
	}
	an = am
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
	ao = an
	ap = e
	aC = f
ai:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(j == 10) != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	aq = ao
	J = ap
	ar = A
	as = R
	at = k
	au = S
	av = l
	aw = aC
c:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aA = aq
	aB = ar
	aD = aw
an:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 11) != 0 {
		goto ao
	}
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aD
ar:
	aE = a7
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	a8 = aE
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
d:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	m.StepsLeft = b
	return
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 60
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cG = *(*int64)(unsafe.Add(a, uint32(g)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = be
	d = bq
	z = bf
	e = bg
	I = bh
	K = bi
	aF = bj
	aG = bk
	aH = bl
	aI = bm
	aJ = bn
	aK = bo
	T = bp
	f = cG
	goto g
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = w
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = v
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 60
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	j = bx
	goto i
j:
	bz = m.G0
	ax = bz - 48
	m.G0 = ax
	if z != 2 {
		goto ay
	}
	aL = 1
az:
	if z == 18 {
		goto aA
	}
	aM = base.B2i32(uint32(z) < 6)
aB:
	aN = K + 1
	c = ax
	U = ax + 40
	L = aL
	N = I&4 | aM
	n = aN
	O = aN & 65535
	goto k
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aL = base.B2i32(bA != 165)
	goto az
aA:
	aM = I & 1
	goto aB
l:
	m.StepsLeft = b - 1
	Fn7796(m, U, d, e, N, 94, O)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = z
		p = e
		q = U
		r = L
		s = N
		t = n
		u = O
		v = T
		x = f
		w = 0
		goto a
	}
	goto m
n:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bE
	goto o
p:
	if L != 0 {
		P = L
		G = N
		H = O
		y = T
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	V = d + 4
	W = d + 276
	X = bG
	Y = bH
	goto q
r:
	m.StepsLeft = b - 1
	Fn7497(m, V, W, X, Y, 288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bJ = m.G1
	if bJ == aP {
		o = z
		p = e
		q = h
		r = V
		s = W
		t = n
		u = X
		v = Y
		x = f
		w = aP
		goto a
	}
	goto s
u:
	m.StepsLeft = b - 1
	Fn7808(m, d, h)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		o = z
		p = e
		q = h
		r = P
		s = G
		t = n
		u = H
		v = y
		x = f
		w = 2
		goto a
	}
	goto v
w:
	Z = z
	goto x
y:
	if Z != 0 {
		aq = Z
		J = e
		ar = h
		as = P
		at = G
		au = n
		av = H
		aw = f
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	aa = base.B2i32(bO != 3)
	goto z
A:
	if aa != 0 {
		af = aa
		D = P
		k = G
		l = H
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aQ = base.B2i32(6 < uint32(Q))
	if 6 < uint32(Q) {
		af = Q
		D = aQ
		k = G
		l = H
		goto b
	}
	bQ = base.B2i32(int32(1)<<(uint(Q)%32)&88 == 0)
	if int32(1)<<(uint(Q)%32)&88 == 0 {
		af = bQ
		D = aQ
		k = G
		l = H
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+200)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bS = *(*int32)(unsafe.Add(a, uint32(d+204)))
	ab = bS - aR
	ac = d + 4
	ad = d + 276
	ae = aR - bR
	goto B
C:
	m.StepsLeft = b - 1
	Fn7497(m, ac, ad, ae, ab, 146)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		o = ab
		p = e
		q = h
		r = ac
		s = ad
		t = n
		u = ae
		v = y
		x = f
		w = 3
		goto a
	}
	goto D
E:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bW = base.B2i32(aS == 4)
	if aS == 4 {
		aq = bW
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bX != 140 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ag = c + 24
	goto F
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bY = base.B2i32(aT != 3)
	if aT != 3 {
		aq = bY
		J = e
		ar = h
		as = D
		at = k
		au = n
		av = l
		aw = f
		goto c
	}
	goto aD
G:
	m.StepsLeft = b - 1
	Fn7759(m, d, ag, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		o = ag
		p = e
		q = h
		r = D
		s = k
		t = n
		u = l
		v = y
		x = f
		w = 4
		goto a
	}
	goto H
I:
	aU = d + 196
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	ah = base.B2i32(b2 != 3)
	A = aU
	goto J
K:
	if ah != 0 {
		az = ah
		R = D
		S = n
		goto e
	}
	E = n & 65535
	goto L
N:
	m.StepsLeft = b - 1
	Fn7641(m, d)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		o = ay
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 5
		goto a
	}
	goto O
P:
	aj = ay
	goto Q
R:
	m.StepsLeft = b - 1
	Fn7796(m, aj, d, e, 0, 25, E)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = aj
		p = e
		q = A
		r = E
		s = k
		t = ai
		u = l
		v = y
		x = f
		w = 6
		goto a
	}
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ca
	ak = c + 24
	goto U
V:
	m.StepsLeft = b - 1
	Fn7759(m, d, ak, B)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = ak
		u = l
		v = y
		x = f
		w = 7
		goto a
	}
	goto W
X:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	aV = base.B2i32(ce != 51)
	if aV == 0 {
		goto aE
	}
	aY = aV
aF:
	al = aY
	goto Y
aE:
	aW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	aX = base.B2i32(aW == 0)
	if aW == 0 {
		az = B
		R = E
		S = aX
		goto e
	}
	aY = aX
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn7808(m, d, B)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = B
		p = e
		q = A
		r = E
		s = k
		t = al
		u = l
		v = y
		x = f
		w = 8
		goto a
	}
	goto aa
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = base.B2i32(aZ == 3)
	if aZ == 3 {
		ay = a0
		ai = al
		goto M
	}
	a1 = a0
	goto ac
ad:
	am = az
	goto ae
af:
	a2 = 0
	m.StepsLeft = b - 1
	ck = Fn7760(m, d, a2, am, a2)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = am
		p = e
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = f
		w = 9
		goto a
	}
	an = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	if e == 17 {
		a4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = a4
		ao = c + 24
		ap = c + 8
		aC = a4
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	goto d
aj:
	a3 = 1
	m.StepsLeft = b - 1
	Fn7733(m, ao, d, ap, a3, I, K)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == a3 {
		o = ao
		p = ap
		q = A
		r = R
		s = k
		t = S
		u = l
		v = y
		x = aC
		w = 10
		goto a
	}
	goto ak
al:
	cH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = cH
	goto as
am:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = a5
	aA = c + 24
	aB = base.B2i32(J == 17)
	aD = a5
	goto an
ao:
	m.StepsLeft = b - 1
	Fn7733(m, aA, d, c, aB, I, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		o = aA
		p = J
		q = aB
		r = as
		s = at
		t = au
		u = av
		v = y
		x = aD
		w = 11
		goto a
	}
	goto ap
aq:
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if J != 17 {
		a8 = a6
		goto au
	}
	a7 = a6
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 9
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aE)
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(F))) = a8
	goto d
aw:
	m.G0 = c + 48
	goto ax
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b0, b1, b2, b3, b4, e, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, d, h, l, f, C, bf, aM, aN, ab, ac int32
	var G, H, I, J, K, ck, cl, cm, cn, co, cp, cq, n, cr, cs, bg int32
	var b, ct, bh, bi, cu, cv, L, cw, ad, cx, cy, cz, ae, af, ag, ah int32
	var cA, bj, cB, aO, aP, ai, aj, cC, bk, cD, cE, N, cF, ak, cG, cH int32
	var cI, al, am, an, ao, cJ, cK, bl, bm, bn, bo, cL, cM, aQ, cN, bp int32
	var cO, bq, ap, aq, U, ar, as, at, au, O, P, Q, cP, cQ, cR, k int32
	var cS, aR, br, cT, aS, cU, bs, bt, cV, bu, cW, cX, cY, aT, bv, cZ int32
	var bw, c0, bx, c1, by, aU, c2, c3, bz, c4, c5, V, W, av, aw, R int32
	var X, Y, ax, c6, aV, c7, c8, c9, da, db, ay, dc, dd, de, df, az int32
	var aA, aW, bA, dg, dh, di, dj, dk, dl, dm, bB, dn, bC, D, bD, do int32
	var dp, aX, bE, bF, aB, dq, bG, bH, dr, ds, bI, aY, dt, du, dv, dw int32
	var dx, dy, dz, aC, dA, dB, dC, dD, dE, bJ, aD, aE, aF, dF, aZ, dG int32
	var dH, dI, dJ, dK, S, dL, dM, dN, dO, dP, dQ, aG, a0, a1, a2, a3 int32
	var bK, dR, dS, dT, dU, dV, dW, dX, bL, dY, bM, E, bN, dZ, d0, a4 int32
	var bO, bP, aH, d1, bQ, d2, d3, bR, F, d4, d5, d6, d7, d8, d9, ea int32
	var eb, T, ec, ed, ee, bS, ef, a5, eg, bT, bU, eh, ei, Z, a6, aa int32
	var a7, ej, ek, el, a8, aI, a9, ba, em, en, eo, ep, eq, er, aJ, es int32
	var et, eu, ev, aK, bb, bc, bd, ew, ex, ey, ez, eA, eB, eC, eD, bV int32
	var bW, eE, eF, bX, eG, eH, eI, eJ, eK, eL, eM, aL, eN, eO, eP, bY int32
	var eQ, be, eR, bZ, eS, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, eT, eU, eV, eW, eX, eY, g, eZ, e0, e1 int32
	var i, e2, e3, e4, e5 int64
	j = 0
	b0 = m.G1
	if b0 == 2 {
		goto g
	}
	d = l0
	h = l1
	l = l2
	f = l3
	C = l4
	bf = j
	aM = j
	aN = j
	ab = j
	ac = j
	G = j
	H = j
	I = j
	J = j
	K = j
h:
	ck = m.G1
	if ck == 2 {
		goto i
	}
	n = j
j:
	cr = m.G1
	if cr == 0 {
		goto k
	}
	b = bf
l:
	ct = m.G1
	bh = 0
	if base.B2i32(ct == bh)|base.B2i32(n == bh) != 0 {
		goto m
	}
	L = aM
n:
	cw = m.G1
	if cw != 0 {
		goto o
	}
	ad = base.B2i32(L == 0)
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	ae = L
	af = ad
	ag = ab
	ah = ac
r:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
t:
	aO = ae
	aP = af
	ai = ag
	aj = ah
u:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
	N = aO
w:
	cF = m.G1
	if cF != 0 {
		goto x
	}
	ak = base.B2i32(N == 0)
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	al = N
	am = ak
	an = ai
	ao = aj
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 3) != 0 {
		goto B
	}
C:
	bl = al
	bm = am
	bn = an
	bo = ao
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	ap = C
	aq = bl
	U = bm
	ar = bn
	as = bo
	at = G
	au = H
	O = I
	P = J
	Q = K
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
	k = aq
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	V = h
	W = l
	av = ap
	aw = U
	R = ar
	X = as
	Y = at
	ax = au
J:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(n == 5) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE == 0 {
		goto M
	}
	aD = f
	aE = av
	aF = aw
N:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 6) != 0 {
		goto O
	}
	a5 = V
P:
	eg = m.G1
	if eg == 0 {
		goto Q
	}
	Z = a5
	a6 = W
	aa = aD
	a7 = aE
R:
	ej = m.G1
	if ej == 0 {
		goto S
	}
	a8 = a7
	aI = aF
	a9 = R
	ba = X
T:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(n == 7) != 0 {
		goto U
	}
	be = aI
V:
	eR = m.G1
	if eR == 0 {
		goto W
	}
X:
	bZ = be
Y:
	eS = m.G1
	if eS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 60
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = b5
	h = cj
	l = b6
	f = b7
	C = b8
	bf = b9
	aM = ca
	aN = cb
	ab = cc
	ac = cd
	G = ce
	H = cf
	I = cg
	J = ch
	K = ci
	goto h
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = B
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = A
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 60
	m.StepsLeft = c
	return 0
i:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	n = cq
	goto j
k:
	cs = m.G0
	bg = cs - 112
	m.G0 = bg
	b = bg
	goto l
m:
	bi = 1
	m.StepsLeft = c - 1
	cu = Fn7732(m, d, h, bi)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == bi {
		o = h
		p = l
		q = f
		r = C
		s = aM
		t = aN
		u = ab
		v = ac
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 0
		goto a
	}
	L = cu
	goto n
o:
	ad = aN
	goto p
q:
	if ad != 0 {
		aO = L
		aP = ad
		ai = ab
		aj = ac
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cz = *(*int32)(unsafe.Add(a, uint32(L+12)))
	ae = cz
	af = d + 4
	ag = d + 276
	ah = cy
	goto r
s:
	m.StepsLeft = c - 1
	Fn7497(m, af, ag, ah, ae, 295)
	a = m.M
	c = m.StepsLeft
	bj = 1
	cB = m.G1
	if cB == bj {
		o = h
		p = l
		q = f
		r = C
		s = ae
		t = af
		u = ag
		v = ah
		w = G
		x = H
		y = I
		z = J
		A = K
		B = bj
		goto a
	}
	goto t
v:
	bk = 1
	m.StepsLeft = c - 1
	cD = Fn7732(m, d, f, bk)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == bk {
		o = h
		p = l
		q = f
		r = C
		s = aO
		t = aP
		u = ai
		v = aj
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 2
		goto a
	}
	N = cD
	goto w
x:
	ak = aP
	goto y
z:
	if ak != 0 {
		bl = N
		bm = ak
		bn = ai
		bo = aj
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(N+12)))
	al = cI
	am = d + 4
	an = d + 276
	ao = cH
	goto A
B:
	m.StepsLeft = c - 1
	Fn7497(m, am, an, ao, al, 295)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		o = h
		p = l
		q = f
		r = C
		s = al
		t = am
		u = an
		v = ao
		w = G
		x = H
		y = I
		z = J
		A = K
		B = 3
		goto a
	}
	goto C
E:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aQ = d + 28
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bp = cN + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	if cM == 134 {
		goto aa
	}
	bq = 0
ab:
	ap = bq | C
	aq = b + 56
	U = aQ
	ar = bp
	as = cO
	at = b + 48
	au = b + 40
	O = b + 32
	P = b + 24
	Q = b + 16
	goto F
aa:
	bq = 32
	goto ab
G:
	m.StepsLeft = c - 1
	cQ = Fn7537(m, as, ar, ap, aq, at, au, O, P, Q)
	a = m.M
	c = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		o = h
		p = l
		q = f
		r = ap
		s = aq
		t = U
		u = ar
		v = as
		w = at
		x = au
		y = O
		z = P
		A = Q
		B = 4
		goto a
	}
	k = cQ
	goto H
I:
	aR = 8
	br = h + aR
	cT = *(*int32)(unsafe.Add(a, uint32(br)))
	aS = f + aR
	cU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cT) < uint32(cU) {
		goto ac
	}
	bs = f
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	*(*int32)(unsafe.Add(a, uint32(k+aR))) = bt
	*(*int32)(unsafe.Add(a, uint32(k+16))) = h
	cV = *(*int32)(unsafe.Add(a, uint32(br)))
	bu = 12
	cW = *(*int32)(unsafe.Add(a, uint32(h+bu)))
	cX = *(*int32)(unsafe.Add(a, uint32(f+bu)))
	cY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(cX+cY) < uint32(cV+cW) {
		goto ae
	}
	aT = f
af:
	bv = 12
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+bv)))
	bw = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(aT+bw)))
	bx = l + bw
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = l + 4
	aU = *(*int32)(unsafe.Add(a, uint32(by)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int64)(unsafe.Add(a, uint32(k+32))) = base.I64_extend_i32_u(c1-aU)<<32 | base.I64_extend_i32_u(aU-c2)
	*(*int32)(unsafe.Add(a, uint32(k+bv))) = cZ + (c0 - bt)
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	bz = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	V = bz
	W = by
	av = aS
	aw = c5
	R = c4
	X = b + 104
	Y = bx
	ax = aU
	goto J
ac:
	bs = h
	goto ad
ae:
	aT = h
	goto af
K:
	aV = 0
	c7 = m.G1
	if c7 == 2 {
		goto ag
	}
	az = X
	aA = R
	aW = f
	bA = aV
ah:
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	bB = aV
aj:
	dn = m.G1
	if dn == 0 {
		goto ak
	}
	D = bA
	bD = aV
al:
	do = m.G1
	if do == 0 {
		goto am
	}
an:
	dq = m.G1
	bG = 0
	if base.B2i32(dq == bG)|base.B2i32(bB == bG) != 0 {
		goto ao
	}
	bI = D
ap:
	aY = bI
aq:
	dt = m.G1
	if dt == 0 {
		goto ar
	}
b:
	dD = m.G1
	if dD == 1 {
		o = V
		p = W
		q = f
		r = av
		s = k
		t = aw
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 5
		goto a
	}
	goto L
ag:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ay)))
	dd = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = dc
	aA = df
	aW = dd
	bA = de
	goto ah
as:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = D
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto b
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bB = dm
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	D = bC
	bD = base.B2i32(bC == 0)
	goto al
am:
	if bD != 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bE = dp - aX
	bF = D + aX
	aB = (-12 - bF) & 3
	if uint32(bE) < uint32(aB) {
		goto c
	}
	if !(uint32(bE-aB) < 4) {
		*(*int32)(unsafe.Add(a, uint32(D+8))) = aB + aX + 4
		aY = aB + (bF + 12)
		goto aq
	}
c:
	goto an
ao:
	bH = 4
	m.StepsLeft = c - 1
	dr = Fn7452(m, aA, bH, bH)
	a = m.M
	c = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto as
	}
	bI = dr
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aW
	goto b
M:
	e2 = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	if aw == 140 {
		goto at
	}
	bJ = 0
au:
	aD = k + 48
	aE = bJ
	aF = b + 8
	goto N
at:
	bJ = 32
	goto au
O:
	aZ = 0
	dG = m.G1
	if dG == 2 {
		goto av
	}
	aG = R
	a0 = V
	a1 = aE
	a2 = aF
	a3 = b
	bK = aZ
aw:
	dR = m.G1
	if dR == 2 {
		goto ax
	}
	bL = aZ
ay:
	dY = m.G1
	if dY == 0 {
		goto az
	}
	E = bK
	bN = aZ
aA:
	dZ = m.G1
	if dZ == 0 {
		goto aB
	}
aC:
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(bL == bQ) != 0 {
		goto aD
	}
	bR = E
aE:
	F = bR
aF:
	d4 = m.G1
	if d4 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ef = m.G1
	if ef == 1 {
		o = V
		p = W
		q = aD
		r = aE
		s = k
		t = aF
		u = R
		v = X
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 6
		goto a
	}
	a5 = bS
	goto P
av:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 24
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aG = dL
	a0 = dQ
	a1 = dM
	a2 = dN
	a3 = dO
	bK = dP
	goto aw
aH:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = E
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	bS = 0
	goto d
ax:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bL = dX
	goto ay
az:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	E = bM
	bN = base.B2i32(bM == 0)
	goto aA
aB:
	if bN != 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bO = d0 - a4
	bP = E + a4
	aH = (-12 - bP) & 3
	if uint32(bO) < uint32(aH) {
		goto e
	}
	if !(uint32(bO-aH) < 24) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = aH + a4 + 24
		F = aH + (bP + 12)
		goto aF
	}
e:
	goto aC
aD:
	m.StepsLeft = c - 1
	d2 = Fn7452(m, aG, 24, 4)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aH
	}
	bR = d2
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a0
	*(*uint16)(unsafe.Add(a, uint32(F)+2)) = uint16(a1)
	d5 = 5
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(d5)
	e4 = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = e5
	bS = F
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(aD))) = a5
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	bU = d + 32
	eh = *(*int32)(unsafe.Add(a, uint32(bU)))
	ei = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ei
	a6 = bU
	aa = bT
	a7 = base.B2i32(bT != eh)
	goto R
S:
	if a7 != 0 {
		goto aI
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if ek == Z {
		el = *(*int32)(unsafe.Add(a, uint32(d+40)))
		bZ = el
		goto Y
	}
aI:
	a8 = d + 40
	aI = d + 4
	a9 = d + 364
	ba = Z - aa
	goto T
U:
	en = m.G1
	if en == 2 {
		goto aJ
	}
	aK = aI
	bb = a9
	bc = aa
	bd = ba
aK:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aL
	}
	bV = 0
aM:
	if base.B2i32(ew == 0)|base.B2i32(bV == 0) != 0 {
		goto aN
	}
	bX = aK
aO:
	eG = m.G1
	if eG == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		o = Z
		p = a6
		q = aa
		r = a8
		s = k
		t = aI
		u = a9
		v = ba
		w = Y
		x = ax
		y = O
		z = P
		A = Q
		B = 7
		goto a
	}
	be = bY
	goto V
aJ:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aJ)))
	et = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = es
	bb = et
	bc = eu
	bd = ev
	goto aK
aQ:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bW
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bd
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bY = 0
	goto f
aL:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bV = eD
	goto aM
aN:
	bW = 0
	m.StepsLeft = c - 1
	eE = Fn7491(m, aK, bb, bc, bd, bW)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aQ
	}
	bX = eE
	goto aO
aP:
	bY = bX
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(a8))) = be
	*(*int32)(unsafe.Add(a, uint32(d+36))) = Z
	*(*int32)(unsafe.Add(a, uint32(a6))) = aa
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(k+28))) = bZ
	m.G0 = b + 112
	m.StepsLeft = c
	return k
}
func Fn7749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, b, o, l, h, aM, af, aN, w, x, r, p, s, bH int32
	var bI, bJ, bK, bL, bM, bN, t, bO, aO, aP, c, ag, bP, aQ, aR, bQ int32
	var bR, q, bS, y, bT, bU, bV, z, A, B, C, bW, aS, bX, aT, aU int32
	var ah, D, bY, bZ, ai, u, b0, E, F, aj, b1, b2, b3, G, H, v int32
	var I, J, K, L, b4, b5, b6, b7, b8, b9, N, ca, cb, cc, cd, O int32
	var ak, al, am, ce, cf, cg, ch, ci, cj, ck, cl, aV, aW, cm, cn, aX int32
	var co, cp, cq, cr, cs, ct, cu, P, cv, cw, cx, aY, cy, an, cz, Q int32
	var ao, ap, aq, ar, as, at, cA, aZ, cB, a0, cC, a1, au, a2, a3, a4 int32
	var av, a5, a6, a7, a8, a9, aw, ax, ay, az, ba, cD, aA, R, aB, bb int32
	var bc, bd, be, aC, bf, aD, cE, cF, cG, cH, cI, cJ, j, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aE, bg, aF, S, aG, aH, aI, aJ, aK, cT int32
	var cU, cV, cW, cX, cY, cZ, bh, c0, bi, n, bj, c1, c2, aL, bk, bl int32
	var T, c3, bm, c4, c5, bn, i, c6, c7, c8, c9, da, db, dc, dd, k int32
	var de, df, dg, bo, dh, bp, di, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, dj, dk, dl, dm, dn, do, g, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx int64
	d = 0
	bq = m.G1
	if bq == 2 {
		goto f
	}
	b = l0
	o = l1
	l = l2
	h = l3
	aM = d
	af = d
	aN = d
	w = d
	x = d
	r = d
	p = d
	s = d
g:
	bH = m.G1
	if bH == 2 {
		goto h
	}
	t = d
i:
	bO = m.G1
	if bO == 0 {
		goto j
	}
	c = aM
	ag = aN
k:
	bP = m.G1
	aQ = 0
	if base.B2i32(bP == aQ)|base.B2i32(t == aQ) != 0 {
		goto l
	}
	q = af
m:
	bS = m.G1
	if bS != 0 {
		goto n
	}
	y = base.B2i32(q == 0)
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	z = q
	A = y
	B = w
	C = x
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	aT = z
	aU = A
	ah = B
	D = C
t:
	bY = m.G1
	if bY == 0 {
		goto u
	}
	ai = aT
	u = aU
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	G = ai
	H = u
	v = ah
	I = D
	J = r
	K = p
	L = s
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	an = G
z:
	cz = m.G1
	if cz == 0 {
		goto A
	}
B:
	Q = an
	ao = H
	ap = v
	aq = I
	ar = J
	as = K
	at = L
b:
	cA = m.G1
	if cA == 0 {
		goto C
	}
	R = b
	aB = l
	bb = h
	bc = ao
	bd = ap
	be = aq
	aC = ar
	bf = as
	aD = at
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
	bp = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bv
	o = bG
	l = bw
	h = bx
	aM = by
	af = bA
	aN = bz
	w = bB
	x = bC
	r = bD
	p = bE
	s = bF
	goto g
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ae
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ad
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 48
	m.StepsLeft = e
	return 0
h:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	t = bN
	goto i
j:
	aO = m.G0
	aP = aO - 48
	m.G0 = aP
	c = aP
	ag = aO
	goto k
l:
	aR = 1
	m.StepsLeft = e - 1
	bQ = Fn7732(m, b, o, aR)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == aR {
		U = b
		V = l
		W = h
		X = af
		Y = ag
		Z = w
		aa = x
		ab = r
		ac = p
		ad = s
		ae = 0
		goto a
	}
	q = bQ
	goto m
n:
	y = ag
	goto o
p:
	if y != 0 {
		aT = q
		aU = y
		ah = w
		D = x
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = bV
	A = b + 4
	B = bU
	C = b + 276
	goto q
r:
	m.StepsLeft = e - 1
	Fn7497(m, A, C, B, z, 295)
	a = m.M
	e = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		U = b
		V = l
		W = h
		X = z
		Y = A
		Z = B
		aa = C
		ab = r
		ac = p
		ad = s
		ae = aS
		goto a
	}
	goto s
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = 0
	u = base.B2i32(bZ != 45)
	goto v
w:
	if u != 0 {
		Q = ai
		ao = u
		ap = ah
		aq = D
		ar = r
		as = p
		at = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aj = b + 32
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if F != b1 {
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if E == b2 {
		b3 = *(*int32)(unsafe.Add(a, uint32(b+40)))
		Q = b3
		ao = u
		ap = F
		aq = D
		ar = E
		as = p
		at = aj
		goto b
	}
H:
	G = b + 364
	H = b + 40
	v = F
	I = b + 4
	J = E
	K = E - F
	L = aj
	goto x
y:
	b5 = m.G1
	if b5 == 2 {
		goto I
	}
	O = I
	ak = G
	al = v
	am = K
J:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto K
	}
	aV = 0
L:
	if base.B2i32(ce == 0)|base.B2i32(aV == 0) != 0 {
		goto M
	}
	aX = O
N:
	co = m.G1
	if co == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cy = m.G1
	if cy == 1 {
		U = b
		V = l
		W = h
		X = G
		Y = H
		Z = v
		aa = I
		ab = J
		ac = K
		ad = L
		ae = 2
		goto a
	}
	an = aY
	goto z
I:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ca
	ak = cb
	al = cc
	am = cd
	goto J
P:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = am
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aY = 0
	goto c
K:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aV = cl
	goto L
M:
	aW = 0
	m.StepsLeft = e - 1
	cm = Fn7491(m, O, ak, al, am, aW)
	a = m.M
	e = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto P
	}
	aX = cm
	goto N
O:
	aY = aX
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	*(*int32)(unsafe.Add(a, uint32(b+36))) = J
	*(*int32)(unsafe.Add(a, uint32(L))) = v
	goto B
C:
	aZ = b + 28
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cB + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	av = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o+a5)))
	a8 = av
	a9 = a6 - (a7 + av)
	aw = a4 - av
	ax = a4
	ay = a7
	az = a6
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ba = 8
	cD = *(*int32)(unsafe.Add(a, uint32(l+ba)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cD - ax
	aA = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az - aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA - a8
	ds = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = du
	R = c + 16
	aB = c + ba
	bb = aA
	bc = aw
	bd = ax
	be = ay
	aC = a0
	bf = az
	aD = cC
	goto D
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+172)))
	a3 = au - a2
	a8 = a2
	a9 = a1 - au
	aw = a3
	ax = au
	ay = a3
	az = a1
	goto R
E:
	cF = m.G1
	if cF == 2 {
		goto S
	}
	aE = c
	bg = d
	aF = aB
	S = aD
	aG = aC
	aH = R
	aI = o
	aJ = Q
	aK = d
T:
	cT = m.G1
	if cT == 2 {
		goto U
	}
	bh = d
V:
	c0 = m.G1
	if c0 == 0 {
		goto W
	}
	n = bg
	bj = d
X:
	c1 = m.G1
	if c1 == 0 {
		goto Y
	}
Z:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(bh == bm) != 0 {
		goto aa
	}
	bn = n
ab:
	i = bn
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dh = m.G1
	if dh == 1 {
		U = R
		V = aB
		W = bb
		X = Q
		Y = bc
		Z = bd
		aa = be
		ab = aC
		ac = bf
		ad = aD
		ae = 3
		goto a
	}
	bp = bo
	goto F
S:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 36
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aE = cS
	bg = cQ
	aF = cP
	S = cK
	aG = cR
	aH = cM
	aI = cN
	aJ = cO
	aK = cL
	goto T
ae:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = n
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	bo = 0
	goto d
U:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bh = cZ
	goto V
W:
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	n = bi
	bj = base.B2i32(bi == 0)
	goto X
Y:
	if bj != 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bk = c2 - aL
	bl = n + aL
	T = (-12 - bl) & 3
	if uint32(bk) < uint32(T) {
		goto e
	}
	if !(uint32(bk-T) < 40) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = T + aL + 40
		i = T + (bl + 12)
		goto ac
	}
e:
	goto Z
aa:
	m.StepsLeft = e - 1
	c4 = Fn7452(m, S, 40, 4)
	a = m.M
	e = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto ae
	}
	bn = c4
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aG
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aK)
	c7 = 37
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(c7)
	dv = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dx
	bo = i
	goto d
G:
	m.G0 = c + 48
	m.StepsLeft = e
	return bp
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, du, dv, dw, dx, dy, z, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, R, S, bJ, bK, G, H, w, x, a4, h, I, y int32
	var a5, dM, dN, dO, dP, dQ, dR, dS, g, dT, dU, bL, d, al, dV, bM int32
	var dW, dX, bN, a6, bO, dY, dZ, ac, am, E, d0, bP, d1, bQ, a7, d2 int32
	var d3, d4, d5, d6, bR, d7, d8, W, bS, d9, ea, eb, ec, ed, ee, ef int32
	var a8, eg, bT, an, bU, eh, ao, ei, bV, ej, ek, a9, el, ad, bW, em int32
	var en, ba, eo, ep, bX, eq, bY, er, bZ, b0, b1, es, et, eu, ev, ew int32
	var ex, b2, ey, ez, eA, bb, eB, ap, eC, b3, T, L, eD, b4, eE, X int32
	var aq, eF, b5, eG, eH, eI, eJ, eK, eL, eM, bc, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, b6, b7, eV, eW, ar, eX, eY, eZ, e0, e1, e2, b8, e3 int32
	var e4, e5, e6, e7, b9, ca, e8, c, e9, cb, as, fa, fb, fc, fd, fe int32
	var at, ff, fg, fh, fi, O, ae, cc, cd, fj, fk, fl, fm, fn, fo, fp int32
	var bd, fq, fr, ce, fs, cf, ft, cg, au, J, ch, fu, af, fv, ci, fw int32
	var fx, be, fy, fz, cj, bf, fA, ck, cl, fB, fC, bg, fD, cm, fE, fF int32
	var cn, co, cp, cq, fG, fH, fI, fJ, fK, fL, av, fM, fN, fO, cr, fP int32
	var aw, fQ, fR, bh, fS, fT, fU, fV, fW, ag, fX, fY, fZ, f0, f1, bi int32
	var bj, bk, bl, bm, f2, f3, f4, f5, f6, f7, f8, bn, f9, cs, ga, gb int32
	var K, gc, gd, ge, ct, gf, cu, gg, gh, cv, cw, gi, gj, gk, gl, gm int32
	var gn, ah, gp, gq, gr, cx, gs, e, gt, ai, gu, cy, gv, gw, gx, gy int32
	var gz, gA, gB, bo, gC, gD, gE, gF, gG, gH, gI, gJ, cz, cA, gK, gL int32
	var cB, gM, gN, gO, gP, gQ, gR, cC, gS, gT, gU, gV, gW, cD, gX, f int32
	var gY, gZ, g0, A, g1, g2, Y, ax, U, g3, g4, g5, cE, ay, B, g6 int32
	var g7, g8, g9, ha, az, hb, cF, hc, hd, he, hf, hg, cG, hh, hi, aA int32
	var cH, hj, bp, hk, hl, hm, hn, ho, hp, hq, hr, cI, hs, ht, bq, hu int32
	var cJ, cK, cL, hv, hw, cM, hx, hy, hz, hA, hB, hC, cN, hD, hE, hF int32
	var cO, hG, C, hH, hI, hJ, aB, hK, cP, hL, hM, hN, hO, hP, cQ, hQ int32
	var hR, aC, cR, hS, hT, hU, hV, hW, hX, hY, cS, hZ, h0, br, h1, cT int32
	var h2, h3, cU, h4, h5, h6, h7, h8, h9, ia, cV, ib, ic, id, cW, ie int32
	var N, ig, bs, cX, cY, cZ, ih, c0, aD, Z, aE, bt, ii, c1, ij, ik int32
	var il, im, in, c2, io, ip, aF, c3, iq, ir, is, it, iu, iv, iw, c4 int32
	var ix, iy, bu, iz, c5, iA, iB, c6, iC, iD, iE, iF, iG, iH, iI, c7 int32
	var iJ, iK, iL, c8, iM, P, c9, iN, aG, iO, da, iP, iQ, iR, iS, iT int32
	var db, iU, iV, aH, dc, iW, iX, iY, iZ, i0, i1, i2, dd, i3, i4, bv int32
	var i5, de, i6, i7, df, i8, i9, ja, jb, jc, jd, je, dg, jf, jg, jh int32
	var dh, ji, V, jj, jk, jl, aI, aJ, jm, jn, jo, Q, jp, jq, jr, aK int32
	var aL, js, jt, ju, jv, jw, aa, ab, jx, jy, jz, jA, jB, aM, aN, jC int32
	var jD, jE, aO, jF, jG, jH, jI, aP, aQ, aR, jJ, jK, jL, di, bw, bx int32
	var by, bz, bA, bB, bC, aj, jM, jN, jO, jP, aS, dj, bD, dk, dl, bE int32
	var dm, dn, do, jQ, bF, dp, jR, jS, dq, jT, jU, dr, jV, bG, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, bH, j4, j5, j6, j7, j8, j9, ka, kb, ds int32
	var kc, kd, ke, kf, kg, kh, ki, dt, kj, kk, kl, km, kn, ko, kp, ak int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, kq, bI, kr, ks, i int32
	var j, k, l, n, o, p, q, r, s, t, u, v, kt, ku, kv, kw int32
	var kx, ky, D, kz, kA, kB int32
	F = 0
	du = m.G1
	if du == 2 {
		goto s
	}
	R = l0
	S = l1
	bJ = l2
	bK = F
	G = F
	H = F
	w = F
	x = F
	a4 = F
	h = F
	I = F
	y = F
	a5 = F
t:
	dM = m.G1
	if dM == 2 {
		goto u
	}
	g = F
v:
	dT = m.G1
	if dT == 0 {
		goto w
	}
	d = bJ
	al = bK
x:
	dV = m.G1
	if dV == 0 {
		goto y
	}
	ac = al
	am = a4
	E = a5
z:
	d0 = m.G1
	if ac != 0 {
		goto A
	}
	bP = 1
B:
	if bP == 0 {
		T = R
		L = am
		goto d
	}
	d1 = m.G1
	bQ = 0
	if base.B2i32(d1 == bQ)|base.B2i32(g == bQ) != 0 {
		goto C
	}
	ap = am
D:
	eC = m.G1
	if eC == 0 {
		goto E
	}
	T = R
	L = ap
d:
	eD = m.G1
	if eD == 0 {
		goto F
	}
	X = S
	aq = ac
G:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	c = T
I:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	aw = aq
K:
	fQ = m.G1
	if fQ == 0 {
		goto L
	}
M:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	e = X
O:
	gt = m.G1
	if gt != 0 {
		goto P
	}
	ai = d + 24
Q:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	f = L
S:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	A = I
U:
	g1 = m.G1
	if g1 == 0 {
		goto V
	}
	Y = ai
	ax = G
	U = H
W:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	g5 = m.G1
	if g5 == 0 {
		goto Z
	}
	ay = ax
	B = E
aa:
	g6 = m.G1
	if g6 == 0 {
		goto ab
	}
	az = ay
ac:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(g == 7) != 0 {
		goto ad
	}
	C = y
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	aB = az
ag:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(g == 8) != 0 {
		goto ah
	}
	N = U
ai:
	ig = m.G1
	if ig == 0 {
		goto aj
	}
	aD = Y
	Z = aB
	aE = w
	bt = x
ak:
	ii = m.G1
	if base.B2i32(ii == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
	P = bt
am:
	if Z != 0 {
		goto an
	}
	c9 = 0
ao:
	iN = m.G1
	if iN != 0 {
		goto ap
	}
	aG = c9
aq:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
	V = Z
as:
	jj = m.G1
	if jj == 0 {
		goto at
	}
	aI = aG
	aJ = aE
au:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(g == 11) != 0 {
		goto av
	}
	Q = aI
aw:
	jp = m.G1
	if jp == 0 {
		goto ax
	}
	aK = aJ
	aL = h
ay:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 12) != 0 {
		goto az
	}
aA:
	ju = m.G1
	if ju == 0 {
		goto aB
	}
	aa = aK
	ab = aL
aC:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(g == 13) != 0 {
		goto aD
	}
aE:
	jz = m.G1
	if jz == 0 {
		goto aF
	}
	aM = V
	aN = N
aG:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(g == 14) != 0 {
		goto aH
	}
	aO = aN
aI:
	jF = m.G1
	if jF == 0 {
		goto aJ
	}
	aP = aM
	aQ = P
	aR = A
aK:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(g == 15) != 0 {
		goto aL
	}
	di = Q
aM:
	bw = aP
	bx = aO
	by = aa
	bz = aQ
	bA = ab
	bB = aR
	bC = C
	aj = di
aN:
	jM = m.G1
	if jM == 0 {
		goto aO
	}
	bG = c
aP:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(g == 16) != 0 {
		goto aQ
	}
aR:
	kp = m.G1
	if kp == 0 {
		goto aS
	}
	ak = bG
	aT = e
	aU = aj
	aV = bw
	aW = bx
	aX = by
	aY = bz
	aZ = f
	a0 = bA
	a1 = bB
	a2 = bC
	a3 = B
b:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(g == 17) != 0 {
		goto aT
	}
aU:
	ks = m.G1
	if ks == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 52
	dy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+44))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+48))
	dL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = dz
	S = dL
	bJ = dA
	bK = dB
	G = dC
	H = dD
	w = dE
	x = dF
	a4 = dG
	h = dH
	I = dI
	y = dK
	a5 = dJ
	goto t
a:
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = v
	kv = m.G2
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = kx + 4
	ky = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 52
	m.StepsLeft = b
	return 0
u:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	g = dS
	goto v
w:
	dU = m.G0
	bL = dU - 32
	m.G0 = bL
	d = bL
	al = base.B2i32(R <= 0)
	goto x
y:
	if al != 0 {
		ak = R
		aT = S
		aU = al
		aV = G
		aW = H
		aX = w
		aY = x
		aZ = a4
		a0 = h
		a1 = I
		a2 = y
		a3 = a5
		goto b
	}
	bM = 2
	dW = *(*int32)(unsafe.Add(a, uint32(R<<(uint(bM)%32)+S-4)))
	dX = m.G0
	bN = 16
	a6 = dX - bN
	m.G0 = a6
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = bO
	dY = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	m.StepsLeft = b - 1
	dZ = Fn6861(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + bN
	ac = base.B2i32(dZ == 0)
	am = bM
	E = dW
	goto z
A:
	bP = d0
	goto B
C:
	a7 = 0
	d2 = m.G1
	if d2 == 2 {
		goto aW
	}
	W = E
	bS = a7
aX:
	d9 = m.G1
	if d9 == 2 {
		goto aY
	}
	a8 = a7
aZ:
	eg = m.G1
	if eg == 0 {
		goto a0
	}
	an = bS
	bU = a7
a1:
	eh = m.G1
	if eh == 0 {
		goto a2
	}
	ao = an
a3:
	ei = m.G1
	bV = 0
	if base.B2i32(ei == bV)|base.B2i32(a8 == bV) != 0 {
		goto a4
	}
	a9 = W
a5:
	el = m.G1
	if el == 0 {
		goto a6
	}
	ad = a9
	bW = ao
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
	ba = bW
a9:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(a8 == 1) != 0 {
		goto ba
	}
	bY = ad
bb:
	er = m.G1
	if er == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eB = m.G1
	if eB == 1 {
		i = R
		j = S
		k = ac
		l = G
		n = H
		o = w
		p = x
		q = am
		r = h
		s = I
		t = y
		u = E
		v = 0
		goto a
	}
	ap = bb
	goto D
aW:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 8
	d6 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	W = d7
	bS = d8
	goto aX
e:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = b1
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	bb = 0
	goto c
aY:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	a8 = ef
	goto aZ
a0:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	an = bT
	bU = bT & 32768
	goto a1
a2:
	if bU != 0 {
		ad = W
		bW = an
		goto a7
	}
	ao = int32(uint32(an)>>16) & 15
	goto a3
a4:
	m.StepsLeft = b - 1
	ej = Fn3019(m, W, ao)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bZ = W
		b0 = ao
		b1 = 0
		goto e
	}
	a9 = ej
	goto a5
a6:
	bb = a9
	goto c
a8:
	en = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	ba = en
	goto a9
ba:
	m.StepsLeft = b - 1
	ep = Fn3019(m, ad, ba)
	a = m.M
	b = m.StepsLeft
	bX = 1
	eq = m.G1
	if eq == bX {
		bZ = ad
		b0 = ba
		b1 = bX
		goto e
	}
	bY = ep
	goto bb
bc:
	bb = bY
	goto c
E:
	b3 = R - 1
	if b3 != 0 {
		T = b3
		L = ap
		goto d
	}
	ak = 0
	aT = S
	aU = ac
	aV = G
	aW = H
	aX = w
	aY = x
	aZ = ap
	a0 = h
	a1 = I
	a2 = y
	a3 = E
	goto b
F:
	b4 = base.B2i32(T != 1)
	if T != 1 {
		ak = T
		aT = S
		aU = b4
		aV = G
		aW = H
		aX = w
		aY = x
		aZ = L
		a0 = h
		a1 = I
		a2 = y
		a3 = E
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	X = eE
	aq = b4
	goto G
H:
	b5 = 0
	eG = m.G1
	if eG == 2 {
		goto bd
	}
	bc = b5
be:
	eN = m.G1
	eO = m.G1
	if eO == 2 {
		goto bf
	}
	b6 = b5
bg:
	if base.B2i32(eN == 0)|base.B2i32(b6 == 0) != 0 {
		goto bh
	}
	ar = bc
bi:
	eX = m.G1
	if eX == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = 1
	e8 = m.G1
	if e8 == ca {
		i = T
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = ca
		goto a
	}
	c = b9
	goto I
bd:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bc = eM
	goto be
bk:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b8 = 4
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + b8
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bc
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + b8
	b9 = 0
	goto f
bf:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b6 = eU
	goto bg
bh:
	b7 = 1
	m.StepsLeft = b - 1
	eV = Fn2751(m, b7, 52)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == b7 {
		goto bk
	}
	ar = eV
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 1
	b9 = ar
	goto f
J:
	cb = 2
	as = 0
	fa = m.G1
	if fa == cb {
		goto bl
	}
	O = c
	ae = cb
	cc = as
	cd = as
bm:
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	bd = as
bo:
	fq = m.G1
	if fq == 0 {
		goto bp
	}
	au = cc
	J = cd
	ch = as
bq:
	fu = m.G1
	if fu == 0 {
		goto br
	}
	af = ae
bs:
	fv = m.G1
	ci = 0
	if base.B2i32(fv == ci)|base.B2i32(bd == ci) != 0 {
		goto bt
	}
	be = au
bu:
	fy = m.G1
	if fy == 0 {
		goto bv
	}
bw:
	cj = af
	bf = be
bx:
	fA = m.G1
	if fA == 0 {
		goto by
	}
	ck = cj
	cl = bf
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	bg = O
bB:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bd == 1) != 0 {
		goto bC
	}
bD:
	fF = m.G1
	if fF == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fP = m.G1
	if fP == 1 {
		i = c
		j = X
		k = aq
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 2
		goto a
	}
	aw = cr
	goto K
bl:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(at)+12))
	O = ff
	ae = fg
	cc = fi
	cd = fh
	goto bm
h:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cq
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cp
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	cr = 0
	goto g
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bd = fp
	goto bo
bp:
	fr = m.G0
	ce = fr - 16
	m.G0 = ce
	m.StepsLeft = b - 1
	Fn7575(m, O, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fs = Fn7579(m, O, 18009524, 3)
	a = m.M
	b = m.StepsLeft
	if fs != 0 {
		goto i
	}
	cf = int32(*(*int8)(unsafe.Add(a, _consts[52])))
	if 51 <= cf {
		goto bF
	}
bG:
	m.StepsLeft = b - 1
	Fn7581(m, O)
	a = m.M
	b = m.StepsLeft
i:
	cg = 2
	au = cg
	J = ce
	ch = base.B2i32(ae != cg)
	goto bq
j:
	m.StepsLeft = b - 1
	Fn7582(m, O)
	a = m.M
	b = m.StepsLeft
	goto i
bF:
	if cf != 51 {
		goto j
	}
	ft = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if 50 < ft {
		goto j
	}
	goto bG
br:
	if base.B2i32(ch == 0)&base.B2i32(L == 2) != 0 {
		cj = ae
		bf = au
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	af = J + 4
	goto bs
bt:
	m.StepsLeft = b - 1
	fw = Fn2424(m, 4287, af, J)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		cn = O
		co = af
		cp = au
		cq = 0
		goto h
	}
	be = fw
	goto bu
bv:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if fz != 0 {
		ck = af
		cl = be
		goto bz
	}
	goto bw
by:
	m.G0 = J + 16
	cr = bf
	goto g
bA:
	m.StepsLeft = b - 1
	Fn7570(m, O)
	a = m.M
	b = m.StepsLeft
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	bg = fC
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn2417(m, bg)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fE = m.G1
	if fE == cm {
		cn = bg
		co = ck
		cp = cl
		cq = cm
		goto h
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aw
	goto M
N:
	bh = 0
	fS = m.G1
	if fS == 2 {
		goto bH
	}
	bi = X
	bj = 4282
	bk = 4283
	bl = bh
	bm = bh
bI:
	f2 = m.G1
	if f2 == 2 {
		goto bJ
	}
	bn = bh
bK:
	f9 = m.G1
	cs = 0
	if base.B2i32(f9 == cs)|base.B2i32(bn == cs) != 0 {
		goto bL
	}
	K = bl
bM:
	gc = m.G1
	if gc == 0 {
		goto bN
	}
bO:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(bn == 1) != 0 {
		goto bP
	}
	cu = bm
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gs = m.G1
	if gs == 1 {
		i = c
		j = X
		k = aw
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 3
		goto a
	}
	e = cx
	goto O
bH:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 20
	fW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bi = fX
	bj = f1
	bk = fY
	bl = fZ
	bm = f0
	goto bI
l:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = cw
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cv
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bm
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 20
	cx = 0
	goto k
bJ:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	bn = f8
	goto bK
bL:
	m.StepsLeft = b - 1
	ga = Fn2867(m, 32)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		cv = bl
		cw = 0
		goto l
	}
	K = ga
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto bO
bP:
	m.StepsLeft = b - 1
	ge = Fn7457(m)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gf = m.G1
	if gf == ct {
		cv = K
		cw = ct
		goto l
	}
	cu = ge
	goto bQ
bR:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cu
	cx = K
	goto k
P:
	ai = aw
	goto Q
R:
	cy = 0
	gv = m.G1
	if gv == 2 {
		goto bS
	}
	bo = cy
bT:
	gC = m.G1
	gD = m.G1
	if gD == 2 {
		goto bU
	}
	cz = cy
bV:
	if base.B2i32(gC == 0)|base.B2i32(cz == 0) != 0 {
		goto bW
	}
	cB = bo
bX:
	gM = m.G1
	if gM == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gX = m.G1
	if gX == 1 {
		i = c
		j = e
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = L
		r = h
		s = I
		t = y
		u = E
		v = 4
		goto a
	}
	f = cD
	goto S
bS:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	bo = gB
	goto bT
bZ:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	cC = 4
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + cC
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = bo
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + cC
	cD = 0
	goto m
bU:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cz = gJ
	goto bV
bW:
	cA = 1
	m.StepsLeft = b - 1
	gK = Fn2751(m, cA, 12)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == cA {
		goto bZ
	}
	cB = gK
	goto bX
bY:
	cD = cB
	goto m
T:
	m.StepsLeft = b - 1
	gZ = Fn7648(m, ai, f, e, c)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		i = c
		j = e
		k = ai
		l = G
		n = H
		o = w
		p = x
		q = f
		r = h
		s = I
		t = y
		u = E
		v = 5
		goto a
	}
	A = gZ
	goto U
V:
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Y = 0
	ax = d + 16
	U = g2
	goto W
X:
	m.StepsLeft = b - 1
	Fn7892(m, ax, U, c, 0)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = c
		j = e
		k = Y
		l = ax
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = E
		v = 6
		goto a
	}
	goto Y
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = base.B2i32(cE == 0)
	B = cE
	goto aa
ab:
	if ay != 0 {
		g8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
		g9 = *(*int32)(unsafe.Add(a, uint32(g8+336)))
		ha = *(*int32)(unsafe.Add(a, uint32(g9)))
		az = ha
		goto ac
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = ay
	bx = U
	by = w
	bz = x
	bA = h
	bB = A
	bC = y
	aj = g7
	goto aN
ad:
	cF = 0
	hc = m.G1
	if hc == 2 {
		goto b0
	}
	aA = az
	cH = cF
b1:
	hj = m.G1
	if hj != 0 {
		goto b2
	}
	bp = 0
b3:
	hk = m.G1
	hl = m.G1
	if hl == 2 {
		goto b4
	}
	cI = cF
b5:
	if base.B2i32(hk == 0)|base.B2i32(cI == 0) != 0 {
		goto b6
	}
	bq = aA
b7:
	hu = m.G1
	if hu == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hG = m.G1
	if hG == 1 {
		i = c
		j = e
		k = Y
		l = az
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = y
		u = B
		v = 7
		goto a
	}
	C = cO
	goto ae
b9:
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 4
	hC = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aA
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bp
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 8
	cO = 0
	goto n
b0:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 8
	hg = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(cG)))
	hi = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	aA = hh
	cH = hi
	goto b1
b2:
	bp = cH
	goto b3
b4:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cI = hr
	goto b5
b6:
	m.StepsLeft = b - 1
	hs = Fn1844(m, aA)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		goto b9
	}
	bq = hs
	goto b7
b8:
	cJ = 0
	if cJ < bq {
		goto ca
	}
	cK = cJ
cb:
	cL = cK & 16777215
	hv = *(*int32)(unsafe.Add(a, _consts[2]))
	if cL < hv {
		goto cc
	}
	cM = bp
cd:
	cO = cM
	goto n
ca:
	cK = bq
	goto cb
cc:
	hw = *(*int32)(unsafe.Add(a, uint32(cL<<4)+uint32(_consts[3])))
	cM = hw
	goto cd
af:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI+216)))
	aB = hJ
	goto ag
ah:
	cP = 0
	hL = m.G1
	if hL == 2 {
		goto ce
	}
	aC = aB
	cR = cP
cf:
	hS = m.G1
	if hS == 2 {
		goto cg
	}
	cS = cP
ch:
	hZ = m.G1
	if hZ == 0 {
		goto ci
	}
	br = cR
cj:
	h1 = m.G1
	cT = 0
	if base.B2i32(h1 == cT)|base.B2i32(cS == cT) != 0 {
		goto ck
	}
	cU = aC
cl:
	h4 = m.G1
	if h4 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ie = m.G1
	if ie == 1 {
		i = c
		j = e
		k = Y
		l = aB
		n = U
		o = w
		p = x
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 8
		goto a
	}
	N = cW
	goto ai
ce:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 8
	hP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	aC = hQ
	cR = hR
	goto cf
cn:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = 0
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aC
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = br
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 8
	cW = 0
	goto o
cg:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	cS = hY
	goto ch
ci:
	h0 = *(*int32)(unsafe.Add(a, _consts[14]))
	br = h0
	goto cj
ck:
	m.StepsLeft = b - 1
	h2 = Fn1339(m, br, aC)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		goto cn
	}
	cU = h2
	goto cl
cm:
	cW = cU
	goto o
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(bs+240)))
	cY = 0
	cZ = base.B2i32(cX == cY)
	if cZ == cY {
		goto co
	}
	c0 = Y
cp:
	aD = c0
	Z = cX
	aE = cZ
	bt = bs
	goto ak
co:
	ih = *(*int32)(unsafe.Add(a, uint32(bs+216)))
	c0 = ih
	goto cp
al:
	c1 = 0
	ij = m.G1
	if ij == 2 {
		goto cq
	}
	aF = aD
	c3 = c1
cr:
	iq = m.G1
	if iq == 2 {
		goto cs
	}
	c4 = c1
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	bu = c3
cv:
	iz = m.G1
	c5 = 0
	if base.B2i32(iz == c5)|base.B2i32(c4 == c5) != 0 {
		goto cw
	}
	c6 = aF
cx:
	iC = m.G1
	if iC == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iM = m.G1
	if iM == 1 {
		i = c
		j = e
		k = aD
		l = Z
		n = N
		o = aE
		p = bt
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 9
		goto a
	}
	P = c8
	goto am
cq:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 8
	in = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(in)))
	io = *(*int32)(unsafe.Add(a, uint32(c2)))
	ip = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aF = io
	c3 = ip
	goto cr
cz:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aF
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bu
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 8
	c8 = 0
	goto p
cs:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	c4 = iw
	goto ct
cu:
	iy = *(*int32)(unsafe.Add(a, _consts[14]))
	bu = iy
	goto cv
cw:
	m.StepsLeft = b - 1
	iA = Fn1339(m, bu, aF)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cz
	}
	c6 = iA
	goto cx
cy:
	c8 = c6
	goto p
an:
	c9 = Z + 1
	goto ao
ap:
	aG = aD
	goto aq
ar:
	da = 0
	iP = m.G1
	if iP == 2 {
		goto cA
	}
	aH = aG
	dc = da
cB:
	iW = m.G1
	if iW == 2 {
		goto cC
	}
	dd = da
cD:
	i3 = m.G1
	if i3 == 0 {
		goto cE
	}
	bv = dc
cF:
	i5 = m.G1
	de = 0
	if base.B2i32(i5 == de)|base.B2i32(dd == de) != 0 {
		goto cG
	}
	df = aH
cH:
	i8 = m.G1
	if i8 == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ji = m.G1
	if ji == 1 {
		i = c
		j = e
		k = aG
		l = Z
		n = N
		o = aE
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 10
		goto a
	}
	V = dh
	goto as
cA:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 8
	iT = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(db)))
	iV = *(*int32)(unsafe.Add(a, uint32(db)+4))
	aH = iU
	dc = iV
	goto cB
cJ:
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = 0
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 4
	je = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = bv
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 8
	dh = 0
	goto q
cC:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	dd = i2
	goto cD
cE:
	i4 = *(*int32)(unsafe.Add(a, _consts[14]))
	bv = i4
	goto cF
cG:
	m.StepsLeft = b - 1
	i6 = Fn1339(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		goto cJ
	}
	df = i6
	goto cH
cI:
	dh = df
	goto q
at:
	jk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aI = jk
	aJ = jl
	goto au
av:
	m.StepsLeft = b - 1
	jn = Fn7863(m, aI, C, N, P, V, aJ)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		i = c
		j = e
		k = aI
		l = V
		n = N
		o = aJ
		p = P
		q = f
		r = h
		s = A
		t = C
		u = B
		v = 11
		goto a
	}
	Q = jn
	goto aw
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aK = jq
	aL = jr
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7896(m, aK, N, Q, aL)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		i = c
		j = e
		k = Q
		l = V
		n = N
		o = aK
		p = P
		q = f
		r = aL
		s = A
		t = C
		u = B
		v = 12
		goto a
	}
	goto aA
aB:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aa = jv
	ab = jw
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn7897(m, aa, N, P, V, ab)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == 1 {
		i = c
		j = e
		k = Q
		l = V
		n = N
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 13
		goto a
	}
	goto aE
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aM = jA
	aN = jB
	goto aG
aH:
	m.StepsLeft = b - 1
	jD = Fn7864(m, aM, A, C, Q, aN)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = c
		j = e
		k = Q
		l = aM
		n = aN
		o = aa
		p = P
		q = f
		r = ab
		s = A
		t = C
		u = B
		v = 14
		goto a
	}
	aO = jD
	goto aI
aJ:
	jG = *(*int32)(unsafe.Add(a, _consts[54]))
	jH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c+50))))
	aP = jG
	aQ = jH
	aR = jI
	goto aK
aL:
	m.StepsLeft = b - 1
	jK = Fn7898(m, aP, aQ, aO, C, Q, aR)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		i = c
		j = e
		k = Q
		l = aP
		n = aO
		o = aa
		p = aQ
		q = f
		r = ab
		s = aR
		t = C
		u = B
		v = 15
		goto a
	}
	di = jK
	goto aM
aO:
	jN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	switch jN - 2 {
	case 0:
		goto cK
	default:
	case 2:
		goto cL
	}
r:
	m.StepsLeft = b - 1
	Fn2888(m, e)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn7474(m, aS+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7454(m, aS+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7454(m, aS+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, aS)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if dj != 0 {
		goto cM
	}
cN:
	dl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dl != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn2888(m, f)
	a = m.M
	b = m.StepsLeft
	dn = 0
	do = c + 32
	jQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if jQ != 0 {
		goto cQ
	}
cR:
	jU = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn2888(m, jU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	dr = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	jV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if B == 0 {
		goto cS
	}
	bG = jV
	goto aP
cL:
	jP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b - 1
	Fn7475(m, jP)
	a = m.M
	b = m.StepsLeft
	goto r
cK:
	jO = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2888(m, jO)
	a = m.M
	b = m.StepsLeft
	goto r
cM:
	bD = dj
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2888(m, bD)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		bD = dk
		goto cT
	}
	goto cN
cO:
	bE = dl
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	Fn2888(m, bE)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		bE = dm
		goto cU
	}
	goto cP
cQ:
	bF = dn
	dp = dn
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c+36)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR+bF+4)))
	m.StepsLeft = b - 1
	Fn2888(m, jS)
	a = m.M
	b = m.StepsLeft
	dq = dp + 1
	jT = *(*int32)(unsafe.Add(a, uint32(do)))
	if uint32(dq) < uint32(jT) {
		bF = bF + 12
		dp = dq
		goto cV
	}
	goto cR
cS:
	m.G0 = d + 32
	m.StepsLeft = b
	return aj
aQ:
	jX = m.G1
	if jX == 2 {
		goto cW
	}
	bH = aj
cX:
	j4 = m.G1
	j5 = m.G1
	if j5 == 2 {
		goto cY
	}
	ds = 0
cZ:
	if base.B2i32(j4 == 0)|base.B2i32(ds == 0) != 0 {
		goto c0
	}
c1:
	kd = m.G1
	if kd == 0 {
		goto c2
	}
c3:
	ko = m.G1
	if ko == 1 {
		i = bG
		j = e
		k = aj
		l = bw
		n = bx
		o = by
		p = bz
		q = f
		r = bA
		s = bB
		t = bC
		u = B
		v = 16
		goto a
	}
	goto aR
cW:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	bH = j3
	goto cX
c4:
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = 0
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	dt = 4
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + dt
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = bH
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + dt
	goto c3
cY:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	ds = kb
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn2410(m, bH, 6, 10)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bI = 1
	m.StepsLeft = b - 1
	Fn6875(m, ak, bI, bI)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == bI {
		i = ak
		j = aT
		k = aU
		l = aV
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = 17
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
