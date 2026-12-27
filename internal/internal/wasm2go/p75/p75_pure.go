package p75

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p65"
	"math"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cw, cx, cy, cz, cA, g, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, y, U, V, bm, bn, W, z, A, B, G, cL, cM, cN, cO, cP int32
	var cQ, cR, h, cS, cT, bo, L, e, cU, cV, bp, bq, aF, ag, ah, cW int32
	var X, br, aG, aH, aI, cX, bs, cY, cZ, bt, N, c0, bu, c1, aJ, bv int32
	var c, ai, aj, c2, bw, c3, ak, c4, c5, c6, c7, c8, al, c9, da, db int32
	var d, bx, by, dc, dd, de, df, dg, dh, di, bz, dj, dk, bA, bB, am int32
	var bC, C, dl, dm, dn, aK, bD, bE, Y, bF, bG, aL, bH, bI, do, bJ int32
	var bK, aM, dp, bL, dq, dr, bM, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, an, dE, dF, dG, bN, dH, dI, dJ, bO, O, dK, dL, ao int32
	var k, dM, bP, aN, bQ, dN, aO, aP, H, P, f, dO, dP, dQ, aQ, bR int32
	var dR, l, bS, dS, bT, bU, bV, bW, dT, dU, aR, aS, dV, bX, bY, bZ int32
	var b0, dW, dX, aT, b1, b2, b3, b4, b5, dY, b6, b7, aU, aV, aW, aX int32
	var aY, dZ, d0, d1, d2, b8, D, aZ, a0, a1, a2, a3, d3, b9, ca, d4 int32
	var a4, Z, a5, ap, E, d5, d6, a6, cb, d7, Q, cc, a7, a8, cd, ce int32
	var cf, d8, aa, ab, a9, ac, d9, ea, eb, ec, cg, ch, ci, cj, ba, bb int32
	var ed, ee, R, I, bc, J, K, ef, S, eg, aq, eh, ei, ej, ek, el int32
	var ar, em, en, eo, ck, cl, cm, ep, eq, er, es, et, eu, ev, bd, ew int32
	var ex, be, cn, ey, as, at, bf, ez, co, eA, eB, F, eC, bg, eD, eE int32
	var eF, cp, eG, eH, cq, cr, cs, eI, eJ, eK, eL, eM, eN, au, eO, eP int32
	var eQ, ct, eR, bh, eS, cu, av, bi, eT, eU, eV, ad, eW, eX, eY, aw int32
	var ax, ay, az, aA, aB, aC, aD, eZ, e0, e1, n, o, p, q, r, s int32
	var t, u, v, e2, e3, e4, e5, e6, e7, i, e8, e9, fa int32
	var fb, w, fc, bj, fd, cv, fe, ae, bk, af, T, ff, bl, aE, x float64
	var fg float32
	j = 0
	cw = m.G1
	if cw == 2 {
		goto j
	}
	y = l0
	U = j
	V = j
	bm = j
	bn = j
	W = j
	z = j
	A = j
	B = j
	G = j
	w = float64(0)
k:
	cL = m.G1
	if cL == 2 {
		goto l
	}
	h = j
m:
	cS = m.G1
	if cS == 0 {
		goto n
	}
	L = bm
	e = bn
o:
	cU = m.G1
	if cU == 0 {
		goto p
	}
	aF = U
	ag = V
	ah = L
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	aH = aF
	aI = W
s:
	cX = m.G1
	bs = 0
	if base.B2i32(cX == bs)|base.B2i32(h == bs) != 0 {
		goto t
	}
u:
	cZ = m.G1
	if cZ == 0 {
		goto v
	}
	bt = aH
	N = aI
w:
	c0 = m.G1
	if c0 == 0 {
		goto x
	}
	c = bt
	ai = ag
	aj = ah
y:
	c2 = m.G1
	if aj != 0 {
		goto z
	}
	bw = 1
A:
	if bw != 0 {
		goto B
	}
	O = ai
C:
	dK = m.G1
	if dK == 0 {
		goto D
	}
	ao = aj
	k = G
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	aO = O
	aP = ao
	H = z
	P = A
	f = B
G:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
	ae = w
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = aO
	aV = aP
	aW = H
	aX = P
	aY = f
	bk = ae
K:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	b8 = aU
O:
	D = b8
	aZ = aV
	a0 = N
	a1 = aW
	a2 = aX
	a3 = aY
	af = bk
d:
	d3 = m.G1
	if d3 == 0 {
		goto P
	}
	a4 = aZ
	Z = a0
	a5 = a1
	ap = a2
	E = a3
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	aa = D
	ab = a4
	a9 = Z
	ac = a5
S:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	eb = m.G1
	if eb == 0 {
		goto V
	}
	ba = a9
	bb = ap
W:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	R = aa
	I = ab
	bc = ba
	J = ac
	K = bb
e:
	ef = m.G1
	if ef == 0 {
		goto Z
	}
	S = bc
	T = af
aa:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
	bh = c
ac:
	eS = m.G1
	if eS == 0 {
		goto ad
	}
	bi = bh
ae:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
	ad = bi
ag:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	eY = m.G1
	if eY == 0 {
		goto aj
	}
	aw = ad
	ax = R
	ay = I
	az = S
	aA = J
	aB = K
	aC = E
	aD = k
	aE = T
c:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 48
	cA = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fb = *(*float64)(unsafe.Add(a, uint32(g)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = cB
	U = cK
	V = cC
	bm = cD
	bn = cE
	W = cF
	z = cG
	A = cH
	B = cI
	G = cJ
	w = fb
	goto k
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = v
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = t
	*(*float64)(unsafe.Add(a, uint32(i)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 48
	m.StepsLeft = b
	return 0
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h = cR
	goto m
n:
	cT = m.G0
	bo = cT - 32
	m.G0 = bo
	L = base.B2i32(y == 0)
	e = bo
	goto o
p:
	if L != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	if y&3 != 0 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if cV&31 != 12 {
		aw = U
		ax = V
		ay = L
		az = W
		aA = z
		aB = A
		aC = B
		aD = G
		aE = w
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bq = bp & -2
	aF = bq
	ag = bp
	ah = bq
	goto q
r:
	X = aF
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = base.B2i32(X == 17161812)
	if X == 17161812 {
		bt = X
		N = br
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X)+52))
	if aG != 0 {
		X = aG
		goto an
	}
	aH = aG
	aI = br
	goto s
t:
	m.StepsLeft = b - 1
	Fn2295(m, ah, 17161812)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		n = aH
		o = ag
		p = ah
		q = aI
		r = z
		s = A
		t = B
		u = G
		x = w
		v = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = y + 20
	if ag&1 == 0 {
		goto ao
	}
	aJ = bu
ap:
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c = aJ
	ai = bv
	aj = base.B2i32(bv&128 == 0)
	goto y
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aJ = c1
	goto ap
z:
	bw = c2
	goto A
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 1) != 0 {
		goto aq
	}
ar:
	dI = m.G1
	if dI != 0 {
		goto as
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dJ
at:
	O = bO
	goto C
aq:
	ak = 0
	c4 = m.G1
	if c4 == 2 {
		goto au
	}
	d = c
	bx = ak
	by = ak
	bj = float64(0)
av:
	dc = m.G1
	if dc == 2 {
		goto aw
	}
	bz = ak
ax:
	dj = m.G1
	if dj == 0 {
		goto ay
	}
	am = bx
	bC = ak
	C = by
az:
	dl = m.G1
	if dl == 0 {
		goto aA
	}
	aM = am
aB:
	dp = m.G1
	bL = 0
	if base.B2i32(dp == bL)|base.B2i32(bz == bL) != 0 {
		goto aC
	}
	cv = bj
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
f:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
g:
	bN = 1
	dH = m.G1
	if dH == bN {
		n = c
		o = ai
		p = aj
		q = N
		r = z
		s = A
		t = B
		u = G
		x = w
		v = bN
		goto a
	}
	goto ar
au:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)))
	da = *(*int32)(unsafe.Add(a, uint32(al)+4))
	db = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fc = *(*float64)(unsafe.Add(a, uint32(al)+12))
	d = c9
	bx = da
	by = db
	bj = fc
	goto av
aG:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(an))) = d
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bj
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	goto g
aw:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bz = di
	goto ax
ay:
	dk = m.G0
	bA = dk - 16
	m.G0 = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	am = bB
	bC = bB & 4
	C = bA
	goto az
aA:
	if bC != 0 {
		goto f
	}
	if am&2 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am | 2
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = 63
	bE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Y = aK&bD - bE + int32(uint32(aK)>>12)&31*3600 + int32(uint32(aK)>>6)&bD*60
	bF = 86400
	if 86399 < uint32(Y) {
		goto aI
	}
	bG = Y
aJ:
	if Y < 0 {
		goto aK
	}
	aL = bG
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL
	bH = aL
	bI = bE
aM:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = bH + bI
	if bJ < 0 {
		goto aN
	}
	bK = base.B2i32(86399 < uint32(bJ))
aO:
	aM = do + bK
	goto aB
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bH = dn
	bI = dm
	goto aM
aI:
	bG = Y - bF
	goto aJ
aK:
	aL = Y + bF
	goto aL
aN:
	bK = -1
	goto aO
aC:
	m.StepsLeft = b - 1
	fd = Fn360(m, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aG
	}
	cv = fd
	goto aD
aE:
	bM = 4
	m.StepsLeft = b - 1
	Fn361(m, aM, cv, C+12, C+8, C+bM)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dt | bM
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = du&131071 | dv<<22 | dw<<17
	goto f
aF:
	m.G0 = C + 16
	goto g
as:
	bO = ai
	goto at
D:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = O & 128
	k = dL
	goto E
F:
	if ao != 0 {
		aU = O
		aV = ao
		aW = z
		aX = A
		aY = B
		bk = w
		goto K
	}
	bP = O & 1
	if bP != 0 {
		D = O
		aZ = bP
		a0 = N
		a1 = z
		a2 = A
		a3 = B
		af = w
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = int32(uint32(aN) >> 17)
	dN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = aN
	aP = bQ
	H = bQ & 31
	P = dN
	f = int32(uint32(aN)>>22) & 15
	goto G
H:
	m.StepsLeft = b - 1
	fe = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		n = c
		o = aO
		p = aP
		q = N
		r = H
		s = P
		t = f
		u = k
		x = w
		v = 2
		goto a
	}
	ae = fe
	goto I
J:
	aQ = e + 28
	bR = e + 24
	dR = base.B2i32(f < 3)
	l = P - dR
	if base.F64_eq(ae, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aP
	}
	if f < 3 {
		goto aQ
	}
	aS = f
aR:
	dV = base.I32_div_s(aS*979-2919, int32(32))
	bX = l * 1461
	bY = 2
	if l < 0 {
		goto aS
	}
	bZ = int32(uint32(bX) >> (uint(bY) % 32))
aT:
	if l < 0 {
		goto aU
	}
	dX = base.I32_div_u_s(l, int32(100))
	aT = dX
aV:
	b1 = H + dV + bZ - aT + aT>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(b1), ae) != 0 {
		goto aW
	}
	b4 = b1
	b5 = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(bR))) = b5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b4
aY:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = b6 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	D = b7
	aZ = b6
	a0 = aQ
	a1 = H
	a2 = P
	a3 = f
	af = ae
	goto d
aP:
	if f < 3 {
		goto aZ
	}
	bS = f
a0:
	dS = base.I32_div_s(bS*979-2919, int32(32))
	bT = l * 1461
	bU = 2
	if l < 0 {
		goto a1
	}
	bV = int32(uint32(bT) >> (uint(bU) % 32))
a2:
	if l < 0 {
		goto a3
	}
	dU = base.I32_div_u_s(l, int32(100))
	aR = dU
a4:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = H + dS + bV - aR + aR>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(bR))) = 1
	goto aY
aZ:
	bS = f + 12
	goto a0
a1:
	bV = bT >> (uint(bU) % 32)
	goto a2
a3:
	bW = -1
	dT = base.I32_div_u_s(l^bW, int32(100))
	aR = dT ^ bW
	goto a4
aQ:
	aS = f + 12
	goto aR
aS:
	bZ = bX >> (uint(bY) % 32)
	goto aT
aU:
	b0 = -1
	dW = base.I32_div_u_s(l^b0, int32(100))
	aT = dW ^ b0
	goto aV
aW:
	b2 = 0
	if f < 3 {
		goto a5
	}
	b3 = b2
a6:
	b4 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(P+b3+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aS+1), float64(30.6001)))), base.F64_convert_i32_s(H)), float64(-1524)))
	b5 = b2
	goto aX
a5:
	b3 = -1
	goto a6
L:
	m.StepsLeft = b - 1
	Fn365(m, c)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		n = c
		o = aU
		p = aV
		q = N
		r = aW
		s = aX
		t = aY
		u = k
		x = bk
		v = 3
		goto a
	}
	goto M
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = d2
	goto O
P:
	b9 = 1
	ca = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = ca
	Z = base.B2i32(D&128 == ca)
	a5 = b9
	ap = b9
	E = d4
	goto Q
R:
	if Z != 0 {
		R = D
		I = a4
		bc = Z
		J = a5
		K = ap
		goto e
	}
	if D&2 != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D | 2
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = 63
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = a6&cb - d7 + int32(uint32(a6)>>12)&31*3600 + int32(uint32(a6)>>6)&cb*60
	cc = 86400
	if 86399 < uint32(Q) {
		goto a8
	}
	a7 = Q
a9:
	if Q < 0 {
		goto ba
	}
	a8 = a7
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a8
	cd = Q
	ce = a8
	cf = a7
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = cd
	ab = ce
	a9 = cf
	ac = d8
	goto S
a7:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = D
	ce = d6
	cf = Z
	goto bc
a8:
	a7 = Q - cc
	goto a9
ba:
	a8 = Q + cc
	goto bb
T:
	m.StepsLeft = b - 1
	Fn365(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = c
		o = aa
		p = ab
		q = a9
		r = ac
		s = ap
		t = E
		u = k
		x = af
		v = 4
		goto a
	}
	goto U
V:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = 1
	ch = ec<<(uint(cg)%32) | cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cj = base.B2i32(ci&128 == 0)
	if ci&128 == 0 {
		R = aa
		I = ab
		bc = cj
		J = ac
		K = ch
		goto e
	}
	ba = cj
	bb = ch
	goto W
X:
	m.StepsLeft = b - 1
	Fn365(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		n = c
		o = aa
		p = ab
		q = ba
		r = ac
		s = bb
		t = E
		u = k
		x = af
		v = 5
		goto a
	}
	goto Y
Z:
	fg = *(*float32)(unsafe.Add(a, uint32(c)+12))
	S = e + 20
	T = base.F64_promote_f32(fg)
	goto aa
ab:
	aq = 0
	eh = m.G1
	if eh == 2 {
		goto bd
	}
	bl = T
	ck = aq
	cl = aq
	cm = aq
be:
	ep = m.G1
	if ep == 2 {
		goto bf
	}
	bd = aq
bg:
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	as = ck
	at = cl
	bf = cm
bi:
	ez = m.G1
	co = 0
	if base.B2i32(ez == co)|base.B2i32(bd == co) != 0 {
		goto bj
	}
	F = as
bk:
	eC = m.G1
	if eC == 0 {
		goto bl
	}
	bg = at
bm:
	eD = m.G1
	if eD == 0 {
		goto bn
	}
bo:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bd == 1) != 0 {
		goto bp
	}
b:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eR = m.G1
	if eR == 1 {
		n = c
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 6
		goto a
	}
	bh = ct
	goto ac
bd:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 20
	el = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(el)))
	ff = *(*float64)(unsafe.Add(a, uint32(ar)))
	em = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bl = ff
	ck = eo
	cl = em
	cm = en
	goto be
i:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cs
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*float64)(unsafe.Add(a, uint32(au))) = bl
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = bf
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	ct = 0
	goto h
bf:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bd = ev
	goto bg
bh:
	ex = m.G0
	be = ex - 16
	m.G0 = be
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cn
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	as = cn
	at = ey
	bf = be
	goto bi
bj:
	m.StepsLeft = b - 1
	eA = Fn2738(m, as, at, 4, 20)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		cq = as
		cr = at
		cs = 0
		goto i
	}
	F = eA
	goto bk
bl:
	*(*float64)(unsafe.Add(a, uint32(F+12))) = bl
	bg = base.B2i32(F == 0)
	goto bm
bn:
	if bg != 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if eE&8 != 0 {
		goto b
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn6705(m, F)
	a = m.M
	b = m.StepsLeft
	cp = 1
	eG = m.G1
	if eG == cp {
		cq = F
		cr = bg
		cs = cp
		goto i
	}
	goto b
bq:
	m.G0 = bf + 16
	ct = F
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(S))) = bh
	cu = e + 16
	*(*int32)(unsafe.Add(a, uint32(cu))) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	av = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E<<(uint(av)%32) | av
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bi = cu
	goto ae
af:
	m.StepsLeft = b - 1
	eU = Fn1341(m, 6, e)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		n = bi
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 7
		goto a
	}
	ad = eU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn6783(m, ad, y)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		n = ad
		o = R
		p = I
		q = S
		r = J
		s = K
		t = E
		u = k
		x = T
		v = 8
		goto a
	}
	goto ai
aj:
	m.G0 = e + 32
	m.StepsLeft = b
	return ad
ak:
	m.StepsLeft = b - 1
	Fn2296(m, y, 16854445)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		n = aw
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = aC
		u = aD
		x = aE
		v = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn337(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var q, ay, X, az, I, aA, s, z, w, ba, bb, bc, bd, be, bf, bg int32
	var d, bh, aB, aC, bi, L, A, E, bj, aD, bk, aE, bl, bm, aj, bn int32
	var Y, bo, aF, bp, aG, bq, x, br, bs, N, bt, aH, bu, bv, bw, ak int32
	var bx, Z, by, aI, bz, bA, B, bB, bC, O, bD, aJ, bE, aK, bF, bG int32
	var al, bH, P, bI, aL, bJ, bK, C, bL, aa, Q, bM, bN, bO, bP, bQ int32
	var bR, ab, e, F, bS, am, bT, bU, bV, bW, bX, R, bY, bZ, b0, b1 int32
	var b2, an, ao, ac, aM, aN, b3, b4, b5, b6, b7, b8, b9, aO, ca, cb int32
	var ap, aP, cc, cd, ce, aq, ar, cf, aQ, cg, ch, aR, ci, cj, ck, cl int32
	var cm, cn, co, S, cp, cq, cr, aS, cs, c, ct, as, cu, cv, at, cw int32
	var cx, cy, G, T, t, D, J, cz, cA, cB, cC, aT, U, K, cD, cE int32
	var aU, aV, au, V, W, cF, ad, av, aw, cG, cH, cI, ax, cJ, cK, ae int32
	var cL, cM, cN, af, ag, ah, ai, cO, cP, cQ, f, g, h, i, j, k int32
	var l, n, o, cR, cS, cT, cU, cV, cW, u, cX, cY, cZ int32
	var c0, y, c1, H, p float64
	v = 0
	aW = m.G1
	if aW == 2 {
		goto f
	}
	q = l0
	ay = v
	X = v
	az = v
	I = v
	aA = v
	s = v
	z = v
	w = v
	y = float64(0)
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	d = v
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	L = ay
	A = az
	E = aA
k:
	bj = m.G1
	if L != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	Y = L
o:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	x = X
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	N = Y
s:
	bt = m.G1
	if N != 0 {
		goto t
	}
	aH = 1
u:
	if aH != 0 {
		goto v
	}
	Z = N
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(d == 3) != 0 {
		goto x
	}
	B = I
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	O = Z
A:
	bD = m.G1
	if O != 0 {
		goto B
	}
	aJ = 1
C:
	if aJ != 0 {
		goto D
	}
	P = O
E:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(d == 5) != 0 {
		goto F
	}
	C = z
G:
	bL = m.G1
	if bL == 0 {
		goto H
	}
	aa = q
	Q = A
I:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 6) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	ab = aa
	e = P
	F = w
	H = y
M:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 7) != 0 {
		goto N
	}
	c = ab
O:
	ct = m.G1
	if ct == 0 {
		goto P
	}
	T = e
	t = x
	D = Q
	J = s
Q:
	cz = m.G1
	if cz == 0 {
		goto R
	}
S:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	U = T
	K = B
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	au = U
	V = t
	W = K
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
	aw = au
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	cI = m.G1
	if cI == 0 {
		goto ac
	}
	ax = aw
ad:
	cJ = m.G1
	if cJ|V&1 == 0 {
		goto ae
	}
	ae = D
af:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 10) != 0 {
		goto ag
	}
ah:
	cN = m.G1
	if cN == 0 {
		goto ai
	}
	af = ax
	ag = V
	ah = ae
	ai = W
d:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(d == 11) != 0 {
		goto aj
	}
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 44
	a0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+28))
	c0 = *(*float64)(unsafe.Add(a, uint32(r)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q = a1
	ay = a9
	X = a2
	az = a3
	I = a4
	aA = a5
	s = a6
	z = a7
	w = a8
	y = c0
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = o
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = n
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = b
	return 0
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto i
j:
	aB = m.G0
	aC = aB - 16
	m.G0 = aC
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	L = bi
	A = aB
	E = aC
	goto k
l:
	aD = bj
	goto m
n:
	bk = m.G1
	aE = 0
	if base.B2i32(bk == aE)|base.B2i32(d == aE) != 0 {
		goto am
	}
	aj = L
an:
	bn = m.G1
	if bn == 0 {
		goto ao
	}
ap:
	Y = aj
	goto o
am:
	m.StepsLeft = b - 1
	bl = Fn6212(m, 16820936, 4)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		f = q
		g = L
		h = X
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 0
		goto a
	}
	aj = bl
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[2])) = aj
	goto ap
p:
	aF = 0
	m.StepsLeft = b - 1
	bp = Fn6899(m, q, Y, aF, aF)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bq = m.G1
	if bq == aG {
		f = q
		g = Y
		h = X
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = aG
		goto a
	}
	x = bp
	goto q
r:
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	N = bs
	goto s
t:
	aH = bt
	goto u
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 2) != 0 {
		goto aq
	}
	ak = N
ar:
	bx = m.G1
	if bx == 0 {
		goto as
	}
at:
	Z = ak
	goto w
aq:
	m.StepsLeft = b - 1
	bv = Fn6212(m, 16826108, 3)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		f = q
		g = N
		h = x
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 2
		goto a
	}
	ak = bv
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[3])) = ak
	goto at
x:
	aI = 0
	m.StepsLeft = b - 1
	bz = Fn6899(m, q, Z, aI, aI)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		f = q
		g = Z
		h = x
		i = A
		j = I
		k = s
		l = z
		n = w
		p = y
		o = 3
		goto a
	}
	B = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	O = bC
	goto A
B:
	aJ = bD
	goto C
D:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto au
	}
	al = O
av:
	bH = m.G1
	if bH == 0 {
		goto aw
	}
ax:
	P = al
	goto E
au:
	aK = 4
	m.StepsLeft = b - 1
	bF = Fn6212(m, 16780987, aK)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = q
		g = O
		h = x
		i = A
		j = B
		k = s
		l = z
		n = w
		p = y
		o = aK
		goto a
	}
	al = bF
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[4])) = al
	goto ax
F:
	aL = 0
	m.StepsLeft = b - 1
	bJ = Fn6899(m, q, P, aL, aL)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		f = q
		g = P
		h = x
		i = A
		j = B
		k = s
		l = z
		n = w
		p = y
		o = 5
		goto a
	}
	C = bJ
	goto G
H:
	aa = E + 8
	Q = E + 12
	goto I
J:
	m.StepsLeft = b - 1
	Fn344(m, x, float64(-1), Q, aa)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = aa
		g = P
		h = x
		i = Q
		j = B
		k = s
		l = C
		n = w
		p = y
		o = 6
		goto a
	}
	goto K
L:
	c1 = *(*float64)(unsafe.Add(a, _consts[5]))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = bR
	e = bQ
	F = bP
	H = c1
	goto M
N:
	am = 0
	bT = m.G1
	if bT == 2 {
		goto ay
	}
	an = ab
	ao = 36
	ac = 17161812
	aM = am
	aN = am
az:
	b3 = m.G1
	if b3 == 2 {
		goto aA
	}
	aO = am
aB:
	ca = m.G1
	if ca == 0 {
		goto aC
	}
	aq = aM
	ar = aN
aD:
	cf = m.G1
	aQ = 0
	if base.B2i32(cf == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aE
	}
	aR = ac
aF:
	ci = m.G1
	if ci == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cs = m.G1
	if cs == 1 {
		f = ab
		g = e
		h = x
		i = Q
		j = B
		k = s
		l = C
		n = F
		p = H
		o = 7
		goto a
	}
	c = aS
	goto O
ay:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	an = bY
	ao = bZ
	ac = b0
	aM = b2
	aN = b1
	goto az
aH:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(S))) = an
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aq
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aS = 0
	goto e
aA:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aO = b9
	goto aB
aC:
	cb = m.G0
	ap = cb - 16
	m.G0 = ap
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aP
	cc = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	aq = ce
	ar = ap
	goto aD
aE:
	m.StepsLeft = b - 1
	cg = Fn2750(m, aq, an, ao, ac)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aH
	}
	aR = cg
	goto aF
aG:
	m.G0 = ar + 16
	aS = aR
	goto e
P:
	as = c + 20
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cu&1 == 0 {
		goto aI
	}
	at = as
aJ:
	if e == 0 {
		G = e
		goto b
	}
	if e&3 != 0 {
		G = e
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if cw&31 != 15 {
		G = e
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cx != 3 {
		G = e
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e+12)))
	G = cy
b:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = G
	T = G
	t = at
	D = as
	J = base.B2i32(G == 0)
	goto Q
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cv
	goto aJ
R:
	if J != 0 {
		goto c
	}
	if T&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2743(m, c, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		f = c
		g = T
		h = t
		i = D
		j = B
		k = J
		l = C
		n = F
		p = H
		o = 8
		goto a
	}
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(t))) = 4
	*(*float32)(unsafe.Add(a, uint32(t)+12)) = base.F32_demote_f64(H)
	aT = C << 16 & -131072
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aT | B<<21&-4194304
	U = aT
	K = base.B2i32(c == 0)
	goto V
W:
	if K != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	if c&3 != 0 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&31 != 12 {
		af = U
		ag = t
		ah = D
		ai = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = aU & -2
	au = aV
	V = aU
	W = aV
	goto X
Y:
	ad = au
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 17161812 {
		ax = ad
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if av != 0 {
		ad = av
		goto aK
	}
	aw = av
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2295(m, W, 17161812)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = aw
		h = V
		i = D
		j = W
		k = J
		l = C
		n = F
		p = H
		o = 9
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = cK
	goto af
ag:
	m.StepsLeft = b - 1
	Fn349(m, ae, float64(2.299161e+06))
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = c
		g = ax
		h = V
		i = ae
		j = W
		k = J
		l = C
		n = F
		p = H
		o = 10
		goto a
	}
	goto ah
ai:
	m.G0 = E + 16
	m.StepsLeft = b
	return c
aj:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16854445)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = af
		h = ag
		i = ah
		j = ai
		k = J
		l = C
		n = F
		p = H
		o = 11
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn342(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, be, bf, bg, bh, bi, w, bj, bk, bl, bm, bn, bo, f, aP, E int32
	var F, G, r, bp, bq, br, bs, bt, bu, bv, g, bw, x, bx, by, aQ int32
	var aR, ad, ar, H, bz, I, aS, as, at, au, bA, aT, bB, bC, aU, av int32
	var bD, aV, bE, aw, bF, bG, ae, af, d, bH, ax, bI, bJ, bK, bL, bM int32
	var J, bN, bO, bP, bQ, bR, ay, az, ag, aW, aX, bS, bT, bU, bV, bW int32
	var bX, bY, aY, bZ, b0, aA, aZ, b1, b2, b3, aB, aC, b4, a0, b5, b6 int32
	var a1, b7, b8, b9, ca, cb, cc, cd, K, ce, cf, cg, a2, a3, ch, c int32
	var ci, a4, h, ah, y, s, cj, ck, t, cl, a5, a6, aD, L, N, cm int32
	var ai, aE, aF, cn, co, cp, a7, cq, a8, cr, O, aj, aG, cs, ct, cu int32
	var aH, cv, i, a9, P, z, cw, cx, u, cy, ba, bb, aI, ak, A, cz int32
	var al, aJ, aK, cA, cB, cC, bc, cD, cE, aL, aM, e, Q, R, cF, cG int32
	var cH, cI, cJ, cK, cL, bd, aN, cM, cN, cO, aO, cP, cQ, B, S, T int32
	var U, V, W, cR, cS, cT, X, Y, Z, C, aa, ab, cU, cV, cW, am int32
	var an, ao, ac, ap, aq, cX, cY, cZ, j, k, l, n, o, p, q, c0 int32
	var c1, c2, c3, c4, c5, D, c6, c7, c8 int32
	var c9, da, db int64
	var dc float32
	v = 0
	be = m.G1
	if be == 2 {
		goto g
	}
	f = l0
	aP = v
	E = v
	F = v
	G = v
	r = v
h:
	bp = m.G1
	if bp == 2 {
		goto i
	}
	g = v
j:
	bw = m.G1
	if bw != 0 {
		goto k
	}
	x = base.B2i32(f == 0)
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ad = x
	ar = E
	H = F
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	at = ar
	au = G
p:
	bA = m.G1
	aT = 0
	if base.B2i32(bA == aT)|base.B2i32(g == aT) != 0 {
		goto q
	}
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aU = at
	av = au
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	ae = f
	af = ad
	d = aU
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	c = H
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	h = ae
	ah = af
	y = av
	s = r
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	aD = ah
	L = y
	N = s
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	aF = aD
D:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	a7 = aF
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aj = h
	aG = a7
J:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aH = aG
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	i = aj
	a9 = aH
	P = L
	z = N
N:
	cw = m.G1
	if cw == 0 {
		goto O
	}
	aI = a9
	ak = P
	A = z
P:
	cz = m.G1
	if cz == 0 {
		goto Q
	}
	aK = aI
R:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	bc = aK
V:
	cD = m.G1
	if cD == 0 {
		goto W
	}
	e = i
	Q = bc
	R = ak
X:
	cF = m.G1
	if cF == 0 {
		goto Y
	}
Z:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
b:
	cI = m.G1
	if cI == 0 {
		goto ab
	}
	aN = Q
ac:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	aO = aN
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
	B = e
	S = aO
	T = d
	U = c
	V = R
	W = A
c:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	X = B
	Y = S
	Z = T
	C = U
	aa = V
	ab = W
d:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	am = X
	an = Y
	ao = Z
	ac = C
	ap = aa
	aq = ab
e:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 9) != 0 {
		goto am
	}
an:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = bj
	aP = bo
	E = bk
	F = bl
	G = bm
	r = bn
	goto h
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = q
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	m.StepsLeft = b
	return 0
i:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
	goto j
k:
	x = aP
	goto l
m:
	if x != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	if f&3 != 0 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if by&31 != 12 {
		B = f
		S = x
		T = E
		U = F
		V = G
		W = r
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = aQ & -2
	ad = aR
	ar = aR
	H = aQ
	goto n
o:
	I = ar
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = base.B2i32(I == 17161812)
	if I == 17161812 {
		aU = I
		av = aS
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if as != 0 {
		I = as
		goto ap
	}
	at = as
	au = aS
	goto p
q:
	m.StepsLeft = b - 1
	Fn2295(m, ad, 17161812)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = f
		k = ad
		l = at
		n = H
		o = au
		p = r
		q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aV = f + 20
	if H&1 == 0 {
		goto aq
	}
	aw = aV
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = bG
	af = bF
	d = aw
	goto v
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aV)))
	aw = bE
	goto ar
w:
	ax = 0
	bI = m.G1
	if bI == 2 {
		goto as
	}
	ay = ae
	az = 36
	ag = 17161812
	aW = ax
	aX = ax
at:
	bS = m.G1
	if bS == 2 {
		goto au
	}
	aY = ax
av:
	bZ = m.G1
	if bZ == 0 {
		goto aw
	}
	aB = aW
	aC = aX
ax:
	b4 = m.G1
	a0 = 0
	if base.B2i32(b4 == a0)|base.B2i32(aY == a0) != 0 {
		goto ay
	}
	a1 = ag
az:
	b7 = m.G1
	if b7 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	ch = m.G1
	if ch == a3 {
		j = ae
		k = af
		l = d
		n = H
		o = av
		p = r
		q = a3
		goto a
	}
	c = a2
	goto x
as:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 20
	bM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ay = bN
	az = bO
	ag = bP
	aW = bR
	aX = bQ
	goto at
aB:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aB
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 20
	a2 = 0
	goto f
au:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aY = bY
	goto av
aw:
	b0 = m.G0
	aA = b0 - 16
	m.G0 = aA
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aZ
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+328)))
	aB = b3
	aC = aA
	goto ax
ay:
	m.StepsLeft = b - 1
	b5 = Fn2750(m, aB, ay, az, ag)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto aB
	}
	a1 = b5
	goto az
aA:
	m.G0 = aC + 16
	a2 = a1
	goto f
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = c + 20
	ah = af & 128
	y = a4
	s = a4 & 1
	goto z
A:
	if ah != 0 {
		i = h
		a9 = ah
		P = y
		z = s
		goto N
	}
	if s == 0 {
		goto aC
	}
	t = h
aD:
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(t))) = 1
	if c == 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	if c&3 != 0 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 != 12 {
		X = h
		Y = t
		Z = d
		C = c
		aa = y
		ab = s
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = a5 & -2
	aD = a6
	L = a6
	N = a5
	goto B
aC:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ck
	goto aD
C:
	ai = aD
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 17161812 {
		a7 = ai
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aE != 0 {
		ai = aE
		goto aE
	}
	aF = aE
	goto D
E:
	m.StepsLeft = b - 1
	Fn2295(m, L, 17161812)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = h
		k = aF
		l = d
		n = c
		o = L
		p = N
		q = 2
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a8 = N & 1
	if a8 == 0 {
		goto aF
	}
	O = h
aG:
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(O))) = db
	aj = O
	aG = a8
	goto J
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	O = cr
	goto aG
K:
	m.StepsLeft = b - 1
	ct = Fn356(m, d)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = aj
		k = aG
		l = d
		n = c
		o = L
		p = N
		q = 3
		goto a
	}
	aH = ct
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aH
	m.StepsLeft = b
	return c
O:
	if z == 0 {
		goto aH
	}
	u = i
aI:
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 5335732447000657921
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	if c == 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	if c&3 != 0 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy&31 != 12 {
		am = i
		an = u
		ao = d
		ac = c
		ap = P
		aq = z
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = ba & -2
	aI = bb
	ak = bb
	A = ba
	goto P
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	u = cx
	goto aI
Q:
	al = aI
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17161812 {
		bc = al
		goto V
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aJ != 0 {
		al = aJ
		goto aJ
	}
	aK = aJ
	goto R
S:
	m.StepsLeft = b - 1
	Fn2295(m, ak, 17161812)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = i
		k = aK
		l = d
		n = c
		o = ak
		p = A
		q = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if A&1 == 0 {
		goto aK
	}
	aL = i
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aM
	e = aL
	Q = aM
	R = base.B2i32(aM == 0)
	goto X
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = cE
	goto aL
Y:
	if R != 0 {
		goto b
	}
	if Q&3 != 0 {
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2743(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		j = e
		k = Q
		l = d
		n = c
		o = R
		p = A
		q = 5
		goto a
	}
	goto b
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cJ
	dc = *(*float32)(unsafe.Add(a, uint32(d)+12))
	*(*float32)(unsafe.Add(a, uint32(e)+12)) = dc
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cL & 66977792
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	aN = bd
	goto ac
ad:
	m.StepsLeft = b - 1
	cN = Fn356(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = e
		k = aN
		l = d
		n = c
		o = R
		p = A
		q = 6
		goto a
	}
	aO = cN
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ & -139
	m.StepsLeft = b
	return c
ag:
	m.StepsLeft = b - 1
	Fn2296(m, B, 16854445)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = B
		k = S
		l = T
		n = U
		o = V
		p = W
		q = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn2296(m, C, 16854445)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = X
		k = Y
		l = Z
		n = C
		o = aa
		p = ab
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn2296(m, ac, 16854445)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		j = am
		k = an
		l = ao
		n = ac
		o = ap
		p = aq
		q = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, by, bz, bA, bB, bC, u, bD, bE, bF, bG, bH, bI, bJ, l, p int32
	var n, aD, D, E, F, bK, bL, bM, bN, bO, bP, bQ, d, bR, y, bS int32
	var bT, aE, aF, L, ak, G, bU, H, aG, al, am, an, bV, aH, bW, bX int32
	var aI, z, bY, aJ, bZ, aK, N, c, b0, ao, O, aL, aM, ap, aq, b1 int32
	var ar, b2, b3, as, q, b4, b5, b6, s, P, b7, aN, b8, b9, t, ca int32
	var cb, Q, cc, aO, cd, ce, o, cf, cg, r, ch, aP, ci, cj, v, ck int32
	var cl, aQ, cm, cn, co, aR, R, cp, cq, cr, cs, ct, cu, aS, cv, cw int32
	var S, T, cx, cy, cz, cA, cB, cC, cD, aT, cE, aU, cF, aV, cG, cH int32
	var cI, aW, cJ, cK, cL, cM, cN, cO, aX, cP, cQ, cR, cS, cT, U, cU int32
	var cV, cW, cX, aY, I, cY, cZ, c0, c1, c2, c3, aZ, c4, c5, V, W int32
	var c6, c7, c8, c9, da, db, dc, a0, dd, a1, de, a2, df, dg, dh, a3 int32
	var a4, di, dj, dk, dl, dm, dn, a5, do, dp, dq, dr, ds, X, dt, du int32
	var dv, dw, dx, dy, a6, dz, dA, Y, at, dB, dC, dD, dE, dF, dG, dH int32
	var a7, dI, a8, dJ, a9, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ba, dT int32
	var dU, dV, dW, bb, Z, aa, ab, J, dX, dY, K, dZ, d0, d1, d2, d3 int32
	var d4, au, d5, d6, d7, ac, av, aw, d8, d9, ea, eb, ec, ed, ee, ax int32
	var ef, bc, eg, eh, ei, bd, ej, ek, be, el, em, en, eo, ep, eq, ay int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, ad, eD, eE, bf int32
	var bg, eF, eG, bh, bi, eH, eI, eJ, eK, eL, eM, eN, bj, eO, eP, eQ int32
	var eR, eS, eT, eU, bk, eV, eW, A, az, eX, bl, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, bm, e6, e7, e8, e9, fa, fb, fc, fd, bn, fe, ff, fg int32
	var fh, fi, fj, fk, bo, fl, fm, fn, fo, fp, fq, fr, bp, fs, ft, B int32
	var aA, fu, bq, fv, fw, fx, fy, fz, fA, fB, fC, br, fD, fE, fF, fG int32
	var fH, bs, fI, fJ, fK, bt, fL, fM, fN, fO, fP, fQ, fR, bu, fS, fT int32
	var fU, fV, fW, fX, fY, bv, fZ, f0, C, aB, f1, bw, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, bx, ga, gb, gc, gd, ge, gf, gg, aC, gh, gi, gj int32
	var gk, gl, gm, gn, ae, af, ag, ah, ai, aj, gp, gq, gr, e, f, g int32
	var h, i, j, k, gs, gt, gu, gv, gw, gx, w, gy, gz, gA int32
	_, _, _, _ = ei, eY, fv, f2
	x = 0
	by = m.G1
	if by == 2 {
		goto j
	}
	l = l0
	p = l1
	n = l2
	aD = x
	D = x
	E = x
	F = x
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	d = x
m:
	bR = m.G1
	if bR != 0 {
		goto n
	}
	y = base.B2i32(n == 0)
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	L = y
	ak = D
	G = F
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	am = ak
	an = E
s:
	bV = m.G1
	aH = 0
	if base.B2i32(bV == aH)|base.B2i32(d == aH) != 0 {
		goto t
	}
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aI = am
	z = an
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	N = L
	c = aI
y:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	ap = N
	aq = G
A:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	as = ap
	q = aq
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	s = l
	P = p
G:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	t = P
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	Q = as
K:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	o = Q
M:
	cf = m.G1
	if cf == 0 {
		goto N
	}
	r = z
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	v = s
Q:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto R
	}
	aQ = base.B2i32(t&1 == 0)
S:
	if ck|aQ != 0 {
		goto T
	}
	R = t >> 1
U:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	cT = m.G1
	if cT != 0 {
		goto X
	}
	U = base.B2i32(o&1 == 0)
Y:
	cU = m.G1
	if U|cU != 0 {
		goto Z
	}
	I = o >> 1
aa:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 8) != 0 {
		goto ab
	}
ac:
	ds = m.G1
	if ds != 0 {
		goto ad
	}
	X = base.B2i32(v == 6)
ae:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 9) != 0 {
		goto af
	}
ag:
	bb = X
	Z = I
	aa = o
	ab = r
	J = q
ah:
	dX = m.G1
	if dX == 0 {
		goto ai
	}
	K = bb
aj:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
al:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
an:
	gn = m.G1
	if gn == 0 {
		goto ao
	}
	ae = K
	af = Z
	ag = aa
	ah = c
	ai = ab
	aj = J
b:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 12) != 0 {
		goto ap
	}
aq:
	gr = m.G1
	if gr == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bD
	p = bJ
	n = bE
	aD = bF
	D = bG
	E = bH
	F = bI
	goto k
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = k
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = j
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 28
	m.StepsLeft = b
	return 0
l:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	d = bQ
	goto m
n:
	y = aD
	goto o
p:
	if y != 0 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	if n&3 != 0 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT&31 != 12 {
		ae = l
		af = p
		ag = y
		ah = D
		ai = E
		aj = F
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aF = aE & -2
	L = aF
	ak = aF
	G = aE
	goto q
r:
	H = ak
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(H == 17178776)
	if H == 17178776 {
		aI = H
		z = aG
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if al != 0 {
		H = al
		goto as
	}
	am = al
	an = aG
	goto s
t:
	m.StepsLeft = b - 1
	Fn2295(m, L, 17178776)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		e = l
		f = p
		g = L
		h = am
		i = an
		j = G
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aJ = n + 20
	if G&1 == 0 {
		goto at
	}
	aK = aJ
au:
	N = base.B2i32(l <= 0)
	c = aK
	goto y
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bZ
	goto au
z:
	if N != 0 {
		aL = N
		aM = G
		goto av
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	O = l - 1
	switch O {
	case 0:
		bb = l
		Z = p
		aa = O
		ab = z
		J = ao
		goto ah
	case 1:
		as = O
		q = ao
		goto E
	default:
		aL = O
		aM = ao
	}
av:
	ap = aL
	aq = aM
	goto A
B:
	ar = 1
	m.StepsLeft = b - 1
	Fn6875(m, l, ar, 2)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == ar {
		e = l
		f = p
		g = ap
		h = c
		i = z
		j = aq
		k = ar
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	s = b5
	P = b6
	goto G
H:
	aN = 0
	m.StepsLeft = b - 1
	b8 = Fn6899(m, s, P, aN, aN)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		e = s
		f = P
		g = as
		h = c
		i = z
		j = q
		k = 2
		goto a
	}
	t = b8
	goto I
J:
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = cb
	goto K
L:
	aO = 0
	m.StepsLeft = b - 1
	cd = Fn6899(m, s, Q, aO, aO)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		e = s
		f = t
		g = Q
		h = c
		i = z
		j = q
		k = 3
		goto a
	}
	o = cd
	goto M
N:
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	r = cg
	goto O
P:
	aP = 0
	m.StepsLeft = b - 1
	ci = Fn6899(m, s, r, aP, aP)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		e = s
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 4
		goto a
	}
	v = ci
	goto Q
R:
	aQ = r
	goto S
T:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 5) != 0 {
		goto aw
	}
	aR = t
ax:
	R = aR
	goto U
aw:
	m.StepsLeft = b - 1
	cn = Fn4175(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = v
		f = t
		g = o
		h = c
		i = r
		j = q
		k = 5
		goto a
	}
	aR = cn
	goto ax
V:
	cq = m.G1
	if cq == 2 {
		goto ay
	}
	S = c
	T = R
az:
	cx = m.G1
	if cx == 2 {
		goto aA
	}
	aT = 0
aB:
	cE = m.G1
	if S != 0 {
		goto aC
	}
	aU = 1
aD:
	if aU != 0 {
		goto aE
	}
aF:
	cI = m.G1
	if cI == 0 {
		goto aG
	}
d:
	cS = m.G1
	if cS == 1 {
		e = v
		f = R
		g = o
		h = c
		i = r
		j = q
		k = 6
		goto a
	}
	goto W
ay:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	S = cv
	T = cw
	goto az
aH:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = S
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = T
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	goto d
aA:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aT = cD
	goto aB
aC:
	aU = cE
	goto aD
aE:
	cF = m.G1
	aV = 0
	if base.B2i32(cF == aV)|base.B2i32(aT == aV) != 0 {
		goto aI
	}
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
	goto aF
aI:
	m.StepsLeft = b - 1
	Fn8019(m, 16815988, 16885279, 550, 16841181)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aH
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if T < 0 {
		goto aL
	}
	aW = T
aM:
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = aW
	goto d
aL:
	aW = -1
	goto aM
X:
	U = R
	goto Y
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 7) != 0 {
		goto aN
	}
	aY = U
aO:
	I = aY
	goto aa
aN:
	m.StepsLeft = b - 1
	cW = Fn4175(m, o)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		e = v
		f = U
		g = o
		h = c
		i = r
		j = q
		k = 7
		goto a
	}
	aY = cW
	goto aO
ab:
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	V = c
	W = I
aQ:
	c6 = m.G1
	if c6 == 2 {
		goto aR
	}
	a0 = 0
aS:
	dd = m.G1
	if V != 0 {
		goto aT
	}
	a1 = 1
aU:
	if a1 != 0 {
		goto aV
	}
aW:
	dh = m.G1
	if dh == 0 {
		goto aX
	}
e:
	dr = m.G1
	if dr == 1 {
		e = v
		f = I
		g = o
		h = c
		i = r
		j = q
		k = 8
		goto a
	}
	goto ac
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	V = c4
	W = c5
	goto aQ
aY:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = W
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	goto e
aR:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a0 = dc
	goto aS
aT:
	a1 = dd
	goto aU
aV:
	de = m.G1
	a2 = 0
	if base.B2i32(de == a2)|base.B2i32(a0 == a2) != 0 {
		goto aZ
	}
a0:
	dg = m.G1
	if dg == 0 {
		goto a1
	}
	goto aW
aZ:
	m.StepsLeft = b - 1
	Fn8019(m, 16815988, 16885279, 538, 16790793)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aY
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	a3 = 2
	if 8 <= uint32(W-a3) {
		goto a2
	}
	a4 = W
a3:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = a4
	goto e
a2:
	a4 = a3
	goto a3
ad:
	X = v
	goto ae
af:
	du = m.G1
	if du == 2 {
		goto a4
	}
	Y = c
	at = X
a5:
	dB = m.G1
	if dB == 2 {
		goto a6
	}
	a7 = 0
a7:
	dI = m.G1
	if Y != 0 {
		goto a8
	}
	a8 = 1
a9:
	if a8 != 0 {
		goto ba
	}
bb:
	dM = m.G1
	if dM == 0 {
		goto bc
	}
f:
	dW = m.G1
	if dW == 1 {
		e = X
		f = I
		g = o
		h = c
		i = r
		j = q
		k = 9
		goto a
	}
	goto ag
a4:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 8
	dy = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(a6)))
	dA = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	Y = dz
	at = dA
	goto a5
bd:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = at
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	goto f
a6:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a7 = dH
	goto a7
a8:
	a8 = dI
	goto a9
ba:
	dJ = m.G1
	a9 = 0
	if base.B2i32(dJ == a9)|base.B2i32(a7 == a9) != 0 {
		goto be
	}
bf:
	dL = m.G1
	if dL == 0 {
		goto bg
	}
	goto bb
be:
	m.StepsLeft = b - 1
	Fn8019(m, 16815988, 16885279, 526, 16837518)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto bd
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = base.B2i32(at != 0)
	goto f
ai:
	dY = *(*int32)(unsafe.Add(a, _consts[10]))
	K = dY
	goto aj
ak:
	d0 = m.G1
	if d0 == 2 {
		goto bh
	}
	ac = n
	av = K
	aw = J
bi:
	d8 = m.G1
	if d8 == 2 {
		goto bj
	}
	ax = 0
bk:
	ef = m.G1
	bc = 0
	if base.B2i32(ef == bc)|base.B2i32(ax == bc) != 0 {
		goto bl
	}
bm:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(ax == 1) != 0 {
		goto bn
	}
bo:
	ek = m.G1
	if ek == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eu = m.G1
	if eu == 1 {
		e = K
		f = Z
		g = aa
		h = c
		i = ab
		j = J
		k = 10
		goto a
	}
	goto al
bh:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 12
	d4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	d6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ac = d5
	av = d6
	aw = d7
	goto bi
h:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = be
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	goto g
bj:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ax = ee
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn6772(m, ac)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		be = 0
		goto h
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	ei = Fn6775(m, ac, av, aw)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ej = m.G1
	if ej == bd {
		be = bd
		goto h
	}
	goto bo
am:
	ew = m.G1
	if ew == 2 {
		goto bp
	}
	ad = x
bq:
	eD = m.G1
	eE = m.G1
	if eE != 0 {
		goto br
	}
	bf = c
bs:
	bg = 0
	if eD|base.B2i32(bf == bg) == bg {
		goto bt
	}
	eG = m.G1
	bh = 0
	if base.B2i32(eG == bh)|base.B2i32(ad == bh) != 0 {
		goto bu
	}
bv:
	fc = m.G1
	if fc == 0 {
		goto bw
	}
bx:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ad == 1) != 0 {
		goto by
	}
bz:
	fJ = m.G1
	if fJ == 0 {
		goto bA
	}
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(ad == 2) != 0 {
		goto bB
	}
bC:
	gg = m.G1
	if gg == 0 {
		goto bD
	}
i:
	gm = m.G1
	if gm == 1 {
		e = K
		f = Z
		g = aa
		h = c
		i = ab
		j = J
		k = 11
		goto a
	}
	goto an
c:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aC
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	goto i
bp:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ad = eC
	goto bq
br:
	bf = 1
	goto bs
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eF != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 465
	goto i
bu:
	bi = 0
	eH = m.G1
	if eH == 2 {
		goto bE
	}
	bj = bi
bF:
	eO = m.G1
	if eO == 2 {
		goto bG
	}
	bk = bi
bH:
	eV = m.G1
	if eV == 0 {
		goto bI
	}
	az = bj
bJ:
	eX = m.G1
	bl = 0
	if base.B2i32(eX == bl)|base.B2i32(bk == bl) != 0 {
		goto bK
	}
bL:
	e0 = m.G1
	if e0 == 0 {
		goto bM
	}
bN:
	fb = m.G1
	if fb == 1 {
		aC = 0
		goto c
	}
	goto bv
bE:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bj = eN
	goto bF
bO:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + bm
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = az
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + bm
	goto bN
bG:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bk = eU
	goto bH
bI:
	eW = m.G0
	A = eW - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 498
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16784353
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(A))) = 16815988
	az = A
	goto bJ
bK:
	m.StepsLeft = b - 1
	eY = Fn8087(m, 18620688, 16972695, az)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bO
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	bn = 0
	fe = m.G1
	if fe == 2 {
		goto bP
	}
	bo = bn
bQ:
	fl = m.G1
	if fl == 2 {
		goto bR
	}
	bp = bn
bS:
	fs = m.G1
	if fs == 0 {
		goto bT
	}
	aA = bo
bU:
	fu = m.G1
	bq = 0
	if base.B2i32(fu == bq)|base.B2i32(bp == bq) != 0 {
		goto bV
	}
bW:
	fx = m.G1
	if fx == 0 {
		goto bX
	}
bY:
	bs = 1
	fI = m.G1
	if fI == bs {
		aC = bs
		goto c
	}
	goto bz
bP:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bo = fk
	goto bQ
bZ:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + br
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = aA
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + br
	goto bY
bR:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bp = fr
	goto bS
bT:
	ft = m.G0
	B = ft - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 499
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 16784353
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(B))) = 16818287
	aA = B
	goto bU
bV:
	m.StepsLeft = b - 1
	fv = Fn8087(m, 18620688, 16972695, aA)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bZ
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	bt = 0
	fL = m.G1
	if fL == 2 {
		goto b0
	}
	bu = bt
b1:
	fS = m.G1
	if fS == 2 {
		goto b2
	}
	bv = bt
b3:
	fZ = m.G1
	if fZ == 0 {
		goto b4
	}
	aB = bu
b5:
	f1 = m.G1
	bw = 0
	if base.B2i32(f1 == bw)|base.B2i32(bv == bw) != 0 {
		goto b6
	}
b7:
	f4 = m.G1
	if f4 == 0 {
		goto b8
	}
b9:
	gf = m.G1
	if gf == 1 {
		aC = 2
		goto c
	}
	goto bC
b0:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	bu = fR
	goto b1
ca:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + bx
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = aB
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + bx
	goto b9
b2:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	bv = fY
	goto b3
b4:
	f0 = m.G0
	C = f0 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 500
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 16784353
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 16885279
	*(*int32)(unsafe.Add(a, uint32(C))) = 16818337
	aB = C
	goto b5
b6:
	m.StepsLeft = b - 1
	f2 = Fn8087(m, 18620688, 16972695, aB)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		goto ca
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b
	return n
ap:
	m.StepsLeft = b - 1
	Fn2296(m, n, 16815982)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		e = ae
		f = af
		g = ag
		h = ah
		i = ai
		j = aj
		k = 12
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, am, an, ao, ap, aq, w, ar, as, at, au, av, f, z, g, l int32
	var N, aw, ax, ay, az, aA, aB, aC, j, aD, aE, A, aF, S, aG, aH int32
	var h, aI, T, U, aJ, aK, b, aL, aM, n, aN, V, aO, W, aP, aQ int32
	var B, C, aR, aS, X, aT, d, aU, Y, Z, aV, aW, aX, D, aa, aY int32
	var aZ, E, a0, a1, a2, F, a3, k, ab, ac, a4, a5, a6, G, o, a7 int32
	var a8, a9, e, ba, ad, ae, bb, bc, af, O, bd, be, bf, H, bg, bh int32
	var x, I, ag, bi, P, bj, J, bk, bl, bm, K, bn, u, v, Q, bo int32
	var bp, L, bq, br, bs, i, bt, ah, bu, bv, p, q, r, s, t, bw int32
	var bx, by, bz, bA, bB, y, bC, bD, bE int32
	var ai, bF, bG, aj, bH, bI, bJ, bK, ak, bL, bM, bN, bO, al, bP, bQ int64
	R = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	f = l0
	z = l1
	g = l2
	l = l3
	N = R
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	j = R
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	A = z
h:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(j == S) != 0 {
		goto i
	}
	h = A
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	b = h
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	n = N
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	B = l
	C = n
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = B
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	D = d
	aa = C
t:
	aY = m.G1
	if aY == 0 {
		goto u
	}
	E = aa
v:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	F = f
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	k = F
	ab = D
	ac = E
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	G = ab
	o = ac
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = G
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	O = o
F:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	H = k
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	x = H
	I = e
	ag = O
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	J = ag
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	K = x
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	u = K
	v = I
	Q = J
b:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	L = Q
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = L
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = ar
	z = av
	g = as
	l = at
	N = au
	goto d
a:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = t
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aC
	goto f
g:
	if z != 0 {
		b = z
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+204))
	A = aE
	goto h
i:
	m.StepsLeft = c - 1
	aG = Fn4142(m, A, 43, 36)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = f
		q = A
		r = l
		s = N
		t = 0
		goto a
	}
	h = aG
	goto j
k:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = ai
	*(*int64)(unsafe.Add(a, uint32(h+12))) = ai
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 11008
	bF = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bG
	T = *(*int32)(unsafe.Add(a, uint32(f)+208))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = T + U
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ&32767 | aK<<15
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = c
	return h
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(uint32(aM)>>8)&127 - 43
	goto n
o:
	switch n {
	case 0:
	default:
		u = f
		v = l
		Q = n
		goto b
	case 33:
		x = f
		I = l
		ag = n
		goto J
	case 34:
		k = f
		ab = l
		ac = n
		goto z
	case 36:
		D = l
		aa = n
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if V != 0 {
		goto U
	}
	W = b
V:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+204))
	B = aQ
	C = W
	goto p
U:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+28))
	W = aO
	goto V
q:
	m.StepsLeft = c - 1
	aS = Fn4142(m, B, 43, 36)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		p = f
		q = b
		r = B
		s = C
		t = X
		goto a
	}
	d = aS
	goto r
s:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(d+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	bH = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bI
	Y = *(*int32)(unsafe.Add(a, uint32(f)+208))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = Y + Z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&32767 | aV<<15
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aX)+28)) = d
	bJ = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bJ
	m.StepsLeft = c
	return b
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = aZ
	goto v
w:
	m.StepsLeft = c - 1
	a1 = Fn754(m, f, E, g, D)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		p = f
		q = b
		r = D
		s = E
		t = 2
		goto a
	}
	F = a1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	bK = *(*int64)(unsafe.Add(a, uint32(F)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bK
	m.StepsLeft = c
	return b
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	G = a6
	o = a5
	goto B
C:
	m.StepsLeft = c - 1
	a8 = Fn4142(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		p = k
		q = b
		r = G
		s = o
		t = 3
		goto a
	}
	e = a8
	goto D
E:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ak
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	bL = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bM
	ad = *(*int32)(unsafe.Add(a, uint32(k)+208))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = bb&32767 | bc<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	O = af
	goto F
G:
	m.StepsLeft = c - 1
	be = Fn740(m, k, e, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = k
		q = b
		r = e
		s = O
		t = 4
		goto a
	}
	H = be
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	bN = *(*int64)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bN
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(P)))
	if bj&32512 != 11008 {
		u = x
		v = I
		Q = P
		goto b
	}
	J = P
	goto L
M:
	m.StepsLeft = c - 1
	bl = Fn740(m, x, J, g)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = x
		q = b
		r = I
		s = J
		t = 5
		goto a
	}
	K = bl
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	bO = *(*int64)(unsafe.Add(a, uint32(K)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bO
	m.StepsLeft = c
	return b
P:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+204))
	L = bp
	goto Q
R:
	m.StepsLeft = c - 1
	br = Fn4142(m, L, 77, 32)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		p = u
		q = b
		r = v
		s = L
		t = 6
		goto a
	}
	i = br
	goto S
T:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = al
	*(*int64)(unsafe.Add(a, uint32(i+12))) = al
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	bP = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b
	ah = *(*int32)(unsafe.Add(a, uint32(u)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+208)) = ah + 1
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bu&32767 | bv<<15
	m.StepsLeft = c
	return i
}
func Fn968(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cN, cO, cP, cQ, cR, G, cS, cT, cU, cV, cW, cX, d, e, bA int32
	var aP, aQ, aR, cY, cZ, c0, c1, c2, c3, c4, f, c5, c6, aS, c, c7 int32
	var bB, bC, c8, c9, da, db, dc, bD, dd, de, g, bE, df, dg, dh, di int32
	var dj, dk, dl, H, dm, W, dn, aT, X, do, bF, aU, dp, bG, dq, dr int32
	var ds, bH, dt, x, du, dv, dw, bI, dx, Y, dy, dz, dA, aV, dB, dC int32
	var at, dD, dE, dF, aW, aX, dG, dH, aY, dI, dJ, dK, Z, aa, ab, dL int32
	var dM, dN, dO, dP, dQ, bJ, dR, dS, dT, bK, dU, t, dV, bL, v, au int32
	var dW, aZ, dX, bM, i, dY, bN, dZ, d0, d1, u, d2, bO, d3, d4, d5 int32
	var d6, d7, a0, d8, d9, ea, r, ac, ad, eb, ec, ed, ee, ef, eg, eh int32
	var I, ei, a1, ej, ek, bP, bQ, bR, a2, el, bS, em, en, eo, bT, ep int32
	var J, eq, er, av, es, et, bU, bV, eu, K, ev, ew, ex, bW, ey, ez int32
	var aw, eA, eB, eC, ax, eD, eE, a3, eF, eG, eH, ae, af, eI, eJ, eK int32
	var eL, eM, eN, a4, eO, eP, eQ, eR, eS, eT, a5, eU, eV, bX, bY, eW int32
	var ay, eX, bZ, eY, eZ, L, b0, e0, N, e1, e2, e3, e4, b1, a6, e5 int32
	var az, e6, a7, e7, e8, e9, fa, fb, aA, fc, fd, fe, ff, aB, a8, b2 int32
	var b3, fg, fh, fi, fj, fk, fl, fm, b4, fn, fo, fp, a9, ba, fq, b5 int32
	var fr, fs, b6, ft, fu, fv, fw, fx, fy, fz, aC, fA, fB, fC, b7, fD int32
	var aD, fE, aE, ag, fF, aF, fG, bb, fH, fI, fJ, fK, fL, b8, fM, fN int32
	var aG, b9, fO, fP, fQ, fR, fS, fT, fU, ca, fV, cb, y, cc, fW, fX int32
	var fY, cd, fZ, f0, bc, f1, ce, f2, f3, f4, f5, f6, f7, f8, cf, f9 int32
	var ga, gb, cg, gc, ch, bd, aH, gd, ci, ge, gf, gg, gh, gi, cj, gj int32
	var gk, h, ck, gl, gm, gn, gp, gq, gr, gs, O, gt, ah, gu, be, ai int32
	var gv, cl, bf, gw, cm, gx, gy, gz, cn, gA, z, gB, gC, gD, co, gE int32
	var aj, gF, gG, gH, bg, gI, gJ, aI, gK, gL, gM, bh, bi, gN, gO, bj int32
	var gP, gQ, gR, ak, al, am, gS, gT, gU, gV, gW, gX, cp, gY, gZ, g0 int32
	var cq, g1, j, g2, A, bk, cr, cs, P, Q, an, g3, g4, g5, g6, g7 int32
	var ct, g8, g9, ha, hb, hc, bl, hd, he, hf, s, ao, ap, hg, hh, hi int32
	var hj, hk, hl, hm, R, hn, bm, ho, hp, cu, cv, cw, bn, hq, cx, hr int32
	var hs, ht, cy, hu, S, hv, hw, aJ, hx, hy, cz, cA, hz, T, hA, hB int32
	var hC, cB, hD, hE, aK, hF, hG, hH, aL, hI, hJ, bo, hK, hL, hM, aq int32
	var ar, hN, hO, hP, hQ, hR, hS, bp, hT, hU, hV, hW, hX, as, w, bq int32
	var hY, cC, cD, cE, hZ, br, bs, bt, bu, aM, aN, h0, h1, h2, cF, h3 int32
	var cG, B, C, D, E, F, h4, cH, bv, bw, bx, by, h5, h6, aO, h7 int32
	var h8, h9, cI, cJ, cK, cL, cM, ia, ib, bz, ic, id, ie, k, l, n int32
	var o, p, q, ig, ih, ii, ij, ik, il, U, im, in, io int32
	var ip, iq int64
	V = 0
	cN = m.G1
	if cN == 2 {
		goto z
	}
	d = l0
	e = l1
	bA = V
	aP = V
	aQ = V
	aR = V
A:
	cY = m.G1
	if cY == 2 {
		goto B
	}
	f = V
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	c = bA
E:
	c7 = m.G1
	bB = 0
	if base.B2i32(c7 == bB)|base.B2i32(f == bB) != 0 {
		goto F
	}
	t = aP
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	v = aQ
	au = aR
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	i = au
K:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto L
	}
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	u = v
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 2) != 0 {
		goto P
	}
Q:
	eS = m.G1
	if eS == 0 {
		goto R
	}
	a5 = t
S:
	eU = m.G1
	if eU == 0 {
		goto T
	}
	ay = a5
U:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	L = e
W:
	b0 = 1
	e0 = m.G1
	if e0 != 0 {
		goto X
	}
	N = base.B2i32(L&b0 == 0)
Y:
	e1 = m.G1
	if N|e1 == 0 {
		a6 = L >> (uint(b0) % 32)
		goto Z
	}
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	b1 = L
ab:
	a6 = b1
Z:
	e5 = m.G1
	if e5 == 0 {
		goto ac
	}
	az = a6
ad:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 5) != 0 {
		goto ae
	}
	aD = az
af:
	fE = m.G1
	if fE == 0 {
		goto ag
	}
	aE = aD
	ag = N
g:
	fF = m.G1
	if fF != 0 {
		goto ah
	}
	aF = c + 44
ai:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	ch = aF
ak:
	bd = ch
	aH = ag
al:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	j = u
an:
	g2 = m.G1
	if g2 == 0 {
		goto ao
	}
	P = bd
	Q = aH
	an = i
ap:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	g5 = m.G1
	if g5 == 0 {
		goto as
	}
at:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	hX = m.G1
	if hX == 0 {
		goto aw
	}
	bt = d
	bu = P
	aM = Q
	aN = an
ax:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	h2 = m.G1
	if h2 == 0 {
		goto aA
	}
	cG = bt
aB:
	B = cG
	C = bu
	D = aM
	E = j
	F = aN
b:
	h4 = m.G1
	if h4 == 0 {
		goto aC
	}
	cH = B
	bv = C
	bw = D
	bx = E
	by = F
aD:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	aO = cH
aF:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(f == 11) != 0 {
		goto aG
	}
aH:
	h9 = m.G1
	if h9 == 0 {
		goto aI
	}
	cI = aO
	cJ = bv
	cK = bw
	cL = bx
	cM = by
aJ:
	ia = m.G1
	if ia == 0 {
		goto aK
	}
	bz = cI
aL:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(f == 12) != 0 {
		goto aM
	}
aN:
	ie = m.G1
	if ie == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = cS
	e = cX
	bA = cT
	aP = cU
	aQ = cV
	aR = cW
	goto A
a:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = q
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = p
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 24
	m.StepsLeft = b
	return 0
B:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto C
D:
	c6 = m.G0
	aS = c6 + -64
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+44)) = e
	c = aS
	goto E
F:
	bC = 0
	c8 = m.G1
	if c8 == 2 {
		goto aP
	}
	g = d
	bE = bC
aQ:
	df = m.G1
	if df == 2 {
		goto aR
	}
	H = bC
aS:
	dm = m.G1
	if dm != 0 {
		goto aT
	}
	W = base.B2i32(g == 0)
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	X = W
aW:
	do = m.G1
	if X != 0 {
		goto aX
	}
	bF = 1
aY:
	aU = 0
	dp = m.G1
	if base.B2i32(dp == aU)|base.B2i32(H == aU) != 0 {
		goto aZ
	}
	bG = aU
a0:
	if bG != 0 {
		goto a1
	}
a2:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(H == 1) != 0 {
		goto a3
	}
	x = X
a4:
	du = m.G1
	if du == 0 {
		goto a5
	}
	Y = x
h:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(H == 2) != 0 {
		goto a6
	}
a7:
	dA = m.G1
	if dA == 0 {
		goto a8
	}
	aV = Y
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	at = g
bb:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(H == 3) != 0 {
		goto bc
	}
bd:
	dF = m.G1
	if dF == 0 {
		goto be
	}
	aW = at
	aX = aV
n:
	dG = m.G1
	if dG == 0 {
		goto bf
	}
	aY = aW
bg:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(H == 4) != 0 {
		goto bh
	}
bi:
	dK = m.G1
	if dK == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = m.G1
	if dU == 1 {
		k = d
		l = e
		n = aP
		o = aQ
		p = aR
		q = 0
		goto a
	}
	t = bK
	goto G
aP:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	de = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	g = dd
	bE = de
	goto aQ
c:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = ab
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Z
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aa
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 8
	bK = 0
	goto o
aR:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	H = dl
	goto aS
aT:
	W = bE
	goto aU
aV:
	if W != 0 {
		Y = W
		goto h
	}
	if g&3 != 0 {
		Y = W
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT&2048 != 0 {
		Y = aT
		goto h
	}
	X = base.B2i32(aT&16415 != 16389)
	goto aW
aX:
	bF = do
	goto aY
aZ:
	bG = bF
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5838(m, g)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		Z = g
		aa = X
		ab = 0
		goto c
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	ds = Fn2297(m, g, 17277756)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dt = m.G1
	if dt == bH {
		Z = g
		aa = X
		ab = bH
		goto c
	}
	x = ds
	goto a4
a5:
	if x == 0 {
		aV = x
		goto a9
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if dv&1 == 0 {
		aW = g
		aX = x
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+16)))
	dx = base.B2i32(bI&1 == 0)
	if bI&1 == 0 {
		aW = dx
		aX = x
		goto n
	}
	bK = x
	goto o
a6:
	m.StepsLeft = b - 1
	Fn2379(m, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		Z = g
		aa = Y
		ab = 2
		goto c
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	at = dC
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn2269(m, at, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		Z = at
		aa = aV
		ab = 3
		goto c
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dH = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = dH
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2269(m, aY, 16846575, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		Z = aY
		aa = aX
		ab = 4
		goto c
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	v = bL
	au = base.B2i32(bL == 2)
	goto I
J:
	if au != 0 {
		B = d
		C = e
		D = t
		E = v
		F = au
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if aZ&2048 != 0 {
		cH = d
		bv = e
		bw = t
		bx = v
		by = aZ
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	dX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dX
	bM = int32(uint32(aZ)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bM)
	i = bM
	goto K
L:
	m.StepsLeft = b - 1
	Fn5838(m, v)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dZ = m.G1
	if dZ == bN {
		k = d
		l = e
		n = t
		o = v
		p = i
		q = bN
		goto a
	}
	goto M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d1
	ip = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ip
	u = c + 32
	goto O
P:
	bO = 0
	d3 = m.G1
	if d3 == 2 {
		goto bk
	}
	r = d
	ac = t
	ad = u
bl:
	eb = m.G1
	if eb == 2 {
		goto bm
	}
	I = bO
bn:
	ei = m.G1
	if ei != 0 {
		goto bo
	}
	a1 = base.B2i32(r == 0)
bp:
	ej = m.G1
	ek = m.G1
	if ek != 0 {
		goto bq
	}
	if a1 != 0 {
		K = r
		goto i
	}
	if r&3 != 0 {
		K = r
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if bP&2048 != 0 {
		K = r
		goto i
	}
	bQ = base.B2i32(bP&16415 != 16389)
br:
	if bQ != 0 {
		goto bs
	}
	bR = 1
bt:
	a2 = 0
	el = m.G1
	if base.B2i32(el == a2)|base.B2i32(I == a2) != 0 {
		goto bu
	}
	bS = a2
bv:
	if bS != 0 {
		goto bw
	}
bx:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(I == 1) != 0 {
		goto by
	}
	J = r
bz:
	eq = m.G1
	if eq == 0 {
		goto bA
	}
	K = J
i:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(I == 2) != 0 {
		goto bB
	}
bC:
	ex = m.G1
	if ex == 0 {
		goto bD
	}
	bW = K
bE:
	ey = m.G1
	if ey == 0 {
		goto bF
	}
	aw = bW
bG:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(I == 3) != 0 {
		goto bH
	}
bI:
	eC = m.G1
	if eC == 0 {
		goto bJ
	}
	ax = aw
j:
	eD = m.G1
	if eD == 0 {
		goto bK
	}
	a3 = ax
bL:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(I == 4) != 0 {
		goto bM
	}
bN:
	eH = m.G1
	if eH == 0 {
		goto bO
	}
p:
	eR = m.G1
	if eR == 1 {
		k = d
		l = e
		n = t
		o = u
		p = i
		q = 2
		goto a
	}
	goto Q
bk:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	r = d8
	ac = d9
	ad = ea
	goto bl
d:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = af
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ae
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = ad
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 12
	goto p
bm:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	I = eh
	goto bn
bo:
	a1 = bO
	goto bp
bq:
	bQ = a1
	goto br
bs:
	bR = ej
	goto bt
bu:
	bS = bR
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5838(m, r)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		ae = r
		af = 0
		goto d
	}
	goto bx
by:
	m.StepsLeft = b - 1
	eo = Fn2297(m, r, 17277756)
	a = m.M
	b = m.StepsLeft
	bT = 1
	ep = m.G1
	if ep == bT {
		ae = r
		af = bT
		goto d
	}
	J = eo
	goto bz
bA:
	if J == 0 {
		bW = J
		goto bE
	}
	er = base.B2i32(J != ac)
	if J != ac {
		ax = er
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av == 2 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if es != av {
		ax = av
		goto j
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if et != 1 {
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eu = base.B2i32(bU != bV)
	if bU != bV {
		ax = eu
		goto j
	}
q:
	goto p
bB:
	m.StepsLeft = b - 1
	Fn2379(m, K)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		ae = K
		af = 2
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ez = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = ez
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ae = aw
		af = 3
		goto d
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	eE = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = eE
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn2269(m, a3, 16879665, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		ae = a3
		af = 4
		goto d
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if eT == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	if e == 2 {
		B = d
		C = e
		D = t
		E = u
		F = i
		goto b
	}
	a5 = e & 1
	goto S
T:
	if a5 == 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 511
	ay = c + 16
	goto U
bP:
	eV = base.B2i32(e == 0)
	if e == 0 {
		aE = e
		ag = eV
		goto g
	}
	bX = e & 2
	if bX != 0 {
		aE = e
		ag = bX
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	eW = base.B2i32(bY&31 != 10)
	if bY&31 != 10 {
		aE = e
		ag = eW
		goto g
	}
	goto bQ
V:
	bZ = 1
	m.StepsLeft = b - 1
	eY = Fn6899(m, e, 38, bZ, ay)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bZ {
		k = d
		l = e
		n = ay
		o = u
		p = i
		q = 3
		goto a
	}
	L = eY
	goto W
X:
	N = ay
	goto Y
aa:
	m.StepsLeft = b - 1
	e3 = Fn4175(m, L)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		k = d
		l = L
		n = N
		o = u
		p = i
		q = 4
		goto a
	}
	b1 = e3
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(a6)
	az = c + 48
	goto ad
ae:
	a7 = 0
	e7 = m.G1
	if e7 == 2 {
		goto bR
	}
	aB = az
	a8 = 1
	b2 = a7
	b3 = a7
bS:
	fg = m.G1
	if fg == 2 {
		goto bT
	}
	b4 = a7
bU:
	fn = m.G1
	if fn == 0 {
		goto bV
	}
	a9 = b2
	ba = b3
bW:
	fq = m.G1
	b5 = 0
	if base.B2i32(fq == b5)|base.B2i32(b4 == b5) != 0 {
		goto bX
	}
	b6 = aB
bY:
	ft = m.G1
	if ft == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fD = m.G1
	if fD == 1 {
		k = d
		l = az
		n = N
		o = u
		p = i
		q = 5
		goto a
	}
	aD = b7
	goto af
bR:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(aA)))
	fd = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = fc
	a8 = fd
	b2 = ff
	b3 = fe
	goto bS
b0:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = a9
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 16
	b7 = 0
	goto r
bT:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	b4 = fm
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, _consts[12]))
	fp = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = fp
	ba = fo
	goto bW
bX:
	m.StepsLeft = b - 1
	fr = Fn5801(m, a9, aB, a8, ba)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto b0
	}
	b6 = fr
	goto bY
bZ:
	b7 = b6
	goto r
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aD
	bd = aD
	aH = N
	goto al
ah:
	aF = aE
	goto ai
aj:
	bb = 0
	fH = m.G1
	if fH == 2 {
		goto b1
	}
	aG = aF
	b9 = bb
b2:
	fO = m.G1
	if fO == 2 {
		goto b3
	}
	ca = bb
b4:
	fV = m.G1
	if fV == 0 {
		goto b5
	}
	y = b9
	cc = bb
b6:
	fW = m.G1
	if fW == 0 {
		goto b7
	}
b8:
	fY = m.G1
	cd = 0
	if base.B2i32(fY == cd)|base.B2i32(ca == cd) != 0 {
		goto b9
	}
	bc = y
ca:
	f1 = m.G1
	if f1 == 0 {
		goto cb
	}
cc:
	ce = bc
cd:
	f2 = m.G1
	if f2 == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gc = m.G1
	if gc == 1 {
		k = d
		l = aF
		n = ag
		o = u
		p = i
		q = 6
		goto a
	}
	ch = cg
	goto ak
b1:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 8
	fL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(b8)))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aG = fM
	b9 = fN
	goto b2
cf:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = y
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 8
	cg = 0
	goto s
b3:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto b4
b5:
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = cb
	cc = base.B2i32(cb == 0)
	goto b6
b7:
	if cc != 0 {
		goto t
	}
	if y&3 != 0 {
		goto t
	}
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	if fX&31 == 5 {
		ce = y
		goto cd
	}
t:
	goto b8
b9:
	m.StepsLeft = b - 1
	fZ = Fn4368(m, y, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto cf
	}
	bc = fZ
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bc
	goto cc
ce:
	cg = ce
	goto s
am:
	ci = 0
	ge = m.G1
	if ge == 2 {
		goto cg
	}
	h = d
	ck = ci
ch:
	gl = m.G1
	if gl == 2 {
		goto ci
	}
	O = ci
cj:
	gt = m.G1
	if gt != 0 {
		goto ck
	}
	ah = base.B2i32(h == 0)
cl:
	gu = m.G1
	if gu == 0 {
		goto cm
	}
	ai = ah
cn:
	gv = m.G1
	if ai != 0 {
		goto co
	}
	cl = 1
cp:
	bf = 0
	gw = m.G1
	if base.B2i32(gw == bf)|base.B2i32(O == bf) != 0 {
		goto cq
	}
	cm = bf
cr:
	if cm != 0 {
		goto cs
	}
ct:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(O == 1) != 0 {
		goto cu
	}
	z = ai
cv:
	gB = m.G1
	if gB == 0 {
		goto cw
	}
	aj = z
k:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(O == 2) != 0 {
		goto cx
	}
cy:
	gH = m.G1
	if gH == 0 {
		goto cz
	}
	bg = aj
cA:
	gI = m.G1
	if gI == 0 {
		goto cB
	}
	aI = h
cC:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(O == 3) != 0 {
		goto cD
	}
cE:
	gM = m.G1
	if gM == 0 {
		goto cF
	}
	bh = aI
	bi = bg
u:
	gN = m.G1
	if gN == 0 {
		goto cG
	}
	bj = bh
cH:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(O == 4) != 0 {
		goto cI
	}
cJ:
	gR = m.G1
	if gR == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	g1 = m.G1
	if g1 == 1 {
		k = d
		l = bd
		n = aH
		o = u
		p = i
		q = 7
		goto a
	}
	j = cq
	goto an
cg:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	h = gj
	ck = gk
	goto ch
e:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = am
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ak
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = al
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 8
	cq = 0
	goto v
ci:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	O = gs
	goto cj
ck:
	ah = ck
	goto cl
cm:
	if ah != 0 {
		aj = ah
		goto k
	}
	if h&3 != 0 {
		aj = ah
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be&2048 != 0 {
		aj = be
		goto k
	}
	ai = base.B2i32(be&16415 != 16389)
	goto cn
co:
	cl = gv
	goto cp
cq:
	cm = cl
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn5838(m, h)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		ak = h
		al = ai
		am = 0
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	gz = Fn2297(m, h, 17277756)
	a = m.M
	b = m.StepsLeft
	cn = 1
	gA = m.G1
	if gA == cn {
		ak = h
		al = ai
		am = cn
		goto e
	}
	z = gz
	goto cv
cw:
	if z == 0 {
		bg = z
		goto cA
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gC&1 == 0 {
		bh = h
		bi = z
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+16)))
	gE = base.B2i32(co&1 == 0)
	if co&1 == 0 {
		bh = gE
		bi = z
		goto u
	}
	cq = z
	goto v
cx:
	m.StepsLeft = b - 1
	Fn2379(m, h)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ak = h
		al = aj
		am = 2
		goto e
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	gJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = gJ
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn2269(m, aI, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ak = aI
		al = bg
		am = 3
		goto e
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	gO = *(*int32)(unsafe.Add(a, _consts[11]))
	bj = gO
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn2269(m, bj, 16846575, 0)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		ak = bj
		al = bi
		am = 4
		goto e
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 2 {
		B = d
		C = A
		D = aH
		E = j
		F = i
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if bk&2048 != 0 {
		cI = d
		cJ = A
		cK = bk
		cL = j
		cM = i
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	cr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cr
	cs = int32(uint32(bk)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(cs)
	P = A
	Q = cs
	an = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5838(m, P)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 8
		goto a
	}
	goto ar
as:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g6
	iq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = iq
	goto at
au:
	ct = 0
	g8 = m.G1
	if g8 == 2 {
		goto cL
	}
	s = d
	ao = j
	ap = c
cM:
	hg = m.G1
	if hg == 2 {
		goto cN
	}
	R = ct
cO:
	hn = m.G1
	if hn != 0 {
		goto cP
	}
	bm = base.B2i32(s == 0)
cQ:
	ho = m.G1
	hp = m.G1
	if hp != 0 {
		goto cR
	}
	if bm != 0 {
		T = s
		goto l
	}
	if s&3 != 0 {
		T = s
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if cu&2048 != 0 {
		T = s
		goto l
	}
	cv = base.B2i32(cu&16415 != 16389)
cS:
	if cv != 0 {
		goto cT
	}
	cw = 1
cU:
	bn = 0
	hq = m.G1
	if base.B2i32(hq == bn)|base.B2i32(R == bn) != 0 {
		goto cV
	}
	cx = bn
cW:
	if cx != 0 {
		goto cX
	}
cY:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(R == 1) != 0 {
		goto cZ
	}
	S = s
c0:
	hv = m.G1
	if hv == 0 {
		goto c1
	}
	T = S
l:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(R == 2) != 0 {
		goto c2
	}
c3:
	hC = m.G1
	if hC == 0 {
		goto c4
	}
	cB = T
c5:
	hD = m.G1
	if hD == 0 {
		goto c6
	}
	aK = cB
c7:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(R == 3) != 0 {
		goto c8
	}
c9:
	hH = m.G1
	if hH == 0 {
		goto da
	}
	aL = aK
m:
	hI = m.G1
	if hI == 0 {
		goto db
	}
	bo = aL
dc:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(R == 4) != 0 {
		goto dd
	}
de:
	hM = m.G1
	if hM == 0 {
		goto df
	}
w:
	hW = m.G1
	if hW == 1 {
		k = d
		l = P
		n = Q
		o = j
		p = an
		q = 9
		goto a
	}
	goto av
cL:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(bl)))
	he = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	s = hd
	ao = he
	ap = hf
	goto cM
f:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ar
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aq
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ap
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	goto w
cN:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	R = hm
	goto cO
cP:
	bm = ct
	goto cQ
cR:
	cv = bm
	goto cS
cT:
	cw = ho
	goto cU
cV:
	cx = cw
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn5838(m, s)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		aq = s
		ar = 0
		goto f
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	ht = Fn2297(m, s, 17277756)
	a = m.M
	b = m.StepsLeft
	cy = 1
	hu = m.G1
	if hu == cy {
		aq = s
		ar = cy
		goto f
	}
	S = ht
	goto c0
c1:
	if S == 0 {
		cB = S
		goto c5
	}
	hw = base.B2i32(S != ao)
	if S != ao {
		aL = hw
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aJ == 2 {
		goto x
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hx != aJ {
		aL = aJ
		goto m
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if hy != 1 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hz = base.B2i32(cz != cA)
	if cz != cA {
		aL = hz
		goto m
	}
x:
	goto w
c2:
	m.StepsLeft = b - 1
	Fn2379(m, T)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		aq = T
		ar = 2
		goto f
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	hE = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = hE
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn2269(m, aK, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		aq = aK
		ar = 3
		goto f
	}
	goto c9
da:
	base.Wasm_trap_unreachable()
	for {
	}
db:
	hJ = *(*int32)(unsafe.Add(a, _consts[11]))
	bo = hJ
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn2269(m, bo, 16879665, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		aq = bo
		ar = 4
		goto f
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if as == 2 {
		B = as
		C = P
		D = Q
		E = j
		F = an
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bq <= 0 {
		B = as
		C = w
		D = Q
		E = j
		F = bq
		goto b
	}
	hY = base.B2i32(as == w)
	if as == w {
		br = hY
		bs = 0
		goto y
	}
	cC = w + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	cE = base.B2i32(cD&32 == 0)
	if cD&32 == 0 {
		br = cE
		bs = cC
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = cE
	bs = hZ
y:
	bt = br
	bu = w
	aM = bs
	aN = bq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn996(m, j, aM, aN)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		k = bt
		l = bu
		n = aM
		o = j
		p = aN
		q = 10
		goto a
	}
	goto az
aA:
	cF = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	h3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = h3
	goto aB
aC:
	m.G0 = c - -64
	m.StepsLeft = b
	return 2
aE:
	h6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = h6
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2269(m, aO, 16844772, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		k = aO
		l = bv
		n = bw
		o = bx
		p = by
		q = 11
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ib = *(*int32)(unsafe.Add(a, _consts[11]))
	bz = ib
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2269(m, bz, 16844772, 0)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		k = bz
		l = cJ
		n = cK
		o = cL
		p = cM
		q = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1152(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var v, e1, bb, e2, ap, aq, e3, bc, bd, e4, e5, V, e6, e7, J, be int32
	var e8, bf, j, bg, bh, bi, W, bj, bk, bl, bm, bn, bo, w, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var e9, bH, bI, bJ, bK, X, bL, bM, bN, bO, bP, bQ, x, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, Y, b8 int32
	var l, Z, b9, c, fa, g, fb, fc, fd, ca, B, C, cb, fe, ar, as int32
	var cc, cd, ce, at, cf, cg, ch, ci, cj, au, i, ff, ck, fg, cl, fh int32
	var cm, fi, cn, fj, co, fk, cp, fl, cq, fm, cr, fn, cs, fo, ct, fp int32
	var cu, fq, cv, fr, cw, fs, cx, ft, cy, fu, av, cz, cA, cB, aa, ab int32
	var cC, aw, D, cD, cE, cF, cG, h, cH, cI, cJ, fv, cK, fw, cL, fx int32
	var cM, fy, cN, fz, cO, fA, cP, fB, cQ, fC, cR, fD, cS, fE, cT, fF int32
	var cU, fG, cV, fH, cW, fI, cX, fJ, cY, cZ, fK, ac, ax, c0, c1, ad int32
	var ay, K, az, aA, c2, c3, c4, aB, c5, c6, c7, aC, c8, c9, fL, aD int32
	var da, db, dc, dd, aE, aF, de, E, df, dg, fM, dh, fN, di, fO, dj int32
	var fP, aG, dk, dl, dm, L, aH, dn, fQ, do, dp, aI, dq, dr, ds, aJ int32
	var dt, du, fR, aK, dv, dw, dx, dy, aL, aM, dz, F, dA, dB, fS, dC int32
	var fT, dD, fU, dE, fV, aN, dF, dG, dH, aO, aP, dI, fW, fX, dJ, dK int32
	var dL, aQ, fY, p, ae, fZ, f0, aR, dM, dN, dO, f1, aS, f2, aT, dP int32
	var dQ, f3, f4, aU, dR, dS, dT, f5, f6, dU, G, y, H, aV, dV, dW int32
	var z, dX, dY, dZ, d0, d1, f7, af, N, k, f8, O, f9, P, ga, Q int32
	var R, gb, d2, gc, ag, gd, ge, gf, gg, d3, gh, ah, gi, gj, gk, gl int32
	var d4, gm, ai, gn, gp, gq, gr, d5, gs, aj, gt, gu, gv, gw, d6, d7 int32
	var d8, d9, A, ea, eb, ec, ed, gx, gy, gz, gA, gB, ee, d, e, f int32
	var gC, ef, gD, eg, gE, eh, gF, ei, gG, ej, gH, ek, gI, el, gJ, em int32
	var gK, en, gL, eo, gM, ep, gN, eq, gO, er, gP, es, gQ, et, gR, eu int32
	var gS, ev, gT, ew, gU, ex, gV, aW, aX, ak, aY, n, ey, gW, r, q int32
	var gX, o, ez, gY, gZ, eA, g0, g1, eB, g2, g3, eC, g4, g5, eD, g6 int32
	var g7, eE, g8, g9, eF, eG, ha, hb, eH, eI, aZ, al, s, t, hc, hd int32
	var a0, he, eJ, hf, a1, hg, hh, a2, hi, hj, a3, hk, hl, a4, hm, hn int32
	var a5, ho, hp, u, eK, hq, hr, hs, eL, S, a6, eM, ht, eN, eO, eP int32
	var hu, eQ, eR, eS, eT, a7, T, hv, hw, am, hx, hy, a8, eU, hz, a9 int32
	var hA, hB, ba, I, hC, hD, U, eV, eW, an, hE, eX, eY, eZ, ao, hF int32
	var hG, e0 int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bb = e1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aq = e2 - (bb + ap)
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(v-262+e3) <= uint32(ap) {
		goto p
	}
	Y = aq
	b8 = ap
q:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Z == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(Z) < uint32(Y) {
		goto r
	}
	c = Y
s:
	if Y != 0 {
		goto t
	}
	eL = b9
u:
	S = c + eL
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = S
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if uint32(a6+S) < 3 {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eN = ht - a6
	eO = eM + eN
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eP
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(eO+1))))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eS = int32(int64(hu)^int64(eP<<(uint(eQ)%32))) & eR
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eS
	eT = eS
	a7 = a6
	T = eN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 == 0 {
		goto e
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = 1
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(T+(eM+2)))))
	a8 = int32(int64(hy)^int64(eT<<(uint(eQ)%32))) & eR
	eU = hx + a8<<(uint(am)%32)
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	*(*uint16)(unsafe.Add(a, uint32(hv+hw&T<<(uint(am)%32)))) = uint16(hz)
	a9 = a7 - am
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a8
	*(*uint16)(unsafe.Add(a, uint32(eU))) = uint16(T)
	if 2 < uint32(a9+S) {
		eT = a8
		a7 = a9
		T = T + am
		goto v
	}
e:
	if 261 < uint32(S) {
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	if hB != 0 {
		bb = S
		goto o
	}
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if uint32(ba) <= uint32(I) {
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = hC + hD
	if uint32(I) < uint32(U) {
		goto w
	}
	eX = U + 258
	if uint32(eX) <= uint32(I) {
		goto f
	}
	eY = eX - I
	eZ = ba - I
	if uint32(eY) < uint32(eZ) {
		goto x
	}
	ao = eZ
y:
	if ao != 0 {
		goto z
	}
A:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	e0 = hG + ao
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15]))) = e0
f:
	m.StepsLeft = b
	return
p:
	bc = v - aq
	if bc != 0 {
		goto C
	}
D:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e4 - v
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = e5 - v
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e6 - v
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if uint32(V) < uint32(e7) {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	be = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bf = e8 + J<<(uint(be)%32)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bg = J & 3
	if bg != 0 {
		goto G
	}
	bn = bf
	bo = J
H:
	if 3 <= uint32(J-be) {
		goto I
	}
J:
	bG = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bH = e9 + j<<(uint(bG)%32)
	bI = j & 3
	if bI == 0 {
		goto K
	}
	bJ = bI
	bK = bH
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bK - 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bM = bL - j
	if uint32(bM) <= uint32(bL) {
		goto M
	}
	bN = 0
N:
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bN)
	bO = bJ - 1
	if bO != 0 {
		bJ = bO
		bK = X
		goto L
	}
	bP = X
	bQ = j & -4
O:
	if 3 <= uint32(j-bG) {
		goto P
	}
Q:
	Y = aq + v
	b8 = V
	goto q
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, bd, bd+v, bc)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))) = V
	goto F
G:
	bh = bg
	bi = bf
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bi - 2
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	bk = bj - j
	if uint32(bk) <= uint32(bj) {
		goto S
	}
	bl = 0
T:
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bl)
	bm = bh - 1
	if bm != 0 {
		bh = bm
		bi = W
		goto R
	}
	bn = W
	bo = J & -4
	goto H
S:
	bl = bk
	goto T
I:
	w = bn - 8
	bp = bo
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	br = bq - j
	if uint32(br) <= uint32(bq) {
		goto V
	}
	bs = 0
W:
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bs)
	bt = w + 6
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	bv = bu - j
	if uint32(bv) <= uint32(bu) {
		goto X
	}
	bw = 0
Y:
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(bw)
	bx = w + 4
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	bz = by - j
	if uint32(bz) <= uint32(by) {
		goto Z
	}
	bA = 0
aa:
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(bA)
	bB = w + 2
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	bD = bC - j
	if uint32(bD) <= uint32(bC) {
		goto ab
	}
	bE = 0
ac:
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(bE)
	bF = bp - 4
	if bF != 0 {
		w = w - 8
		bp = bF
		goto U
	}
	goto J
V:
	bs = br
	goto W
X:
	bw = bv
	goto Y
Z:
	bA = bz
	goto aa
ab:
	bE = bD
	goto ac
K:
	bP = bH
	bQ = j
	goto O
M:
	bN = bM
	goto N
P:
	x = bP - 8
	bR = bQ
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bT = bS - j
	if uint32(bT) <= uint32(bS) {
		goto ae
	}
	bU = 0
af:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bU)
	bV = x + 6
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bX = bW - j
	if uint32(bX) <= uint32(bW) {
		goto ag
	}
	bY = 0
ah:
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(bY)
	bZ = x + 4
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	b1 = b0 - j
	if uint32(b1) <= uint32(b0) {
		goto ai
	}
	b2 = 0
aj:
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(b2)
	b3 = x + 2
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	b5 = b4 - j
	if uint32(b5) <= uint32(b4) {
		goto ak
	}
	b6 = 0
al:
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(b6)
	b7 = bR - 4
	if b7 != 0 {
		x = x - 8
		bR = b7
		goto ad
	}
	goto Q
ae:
	bU = bT
	goto af
ag:
	bY = bX
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	b6 = b5
	goto al
r:
	c = Z
	goto s
t:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = fa + b8 + b9
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Z - c
	if c != 0 {
		goto am
	}
an:
	fc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+24))
	switch fd - 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
g:
	hq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = hq + c
	hr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = hr + c
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	eL = hs
	goto u
am:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, g, fb, c)
	goto an
ap:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+48))
	p = 0
	if g == p {
		goto aq
	}
	ae = fY ^ -1
	if 23 <= uint32(c) {
		goto ar
	}
	aW = ae
	aX = g
	ak = c
as:
	if 8 <= uint32(ak) {
		goto at
	}
	al = aW
	s = aX
	t = ak
au:
	if t == 0 {
		u = al
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	hd = *(*int32)(unsafe.Add(a, uint32((hc^al)&255<<2)+uint32(_consts[16])))
	a0 = hd ^ int32(uint32(al)>>8)
	if t == 1 {
		u = a0
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	eJ = 2
	hf = *(*int32)(unsafe.Add(a, uint32((he^a0)&255<<(uint(eJ)%32))+uint32(_consts[16])))
	a1 = hf ^ int32(uint32(a0)>>8)
	if t == eJ {
		u = a1
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	hh = *(*int32)(unsafe.Add(a, uint32((hg^a1)&255<<2)+uint32(_consts[16])))
	a2 = hh ^ int32(uint32(a1)>>8)
	if t == 3 {
		u = a2
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	hj = *(*int32)(unsafe.Add(a, uint32((hi^a2)&255<<2)+uint32(_consts[16])))
	a3 = hj ^ int32(uint32(a2)>>8)
	if t == 4 {
		u = a3
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	hl = *(*int32)(unsafe.Add(a, uint32((hk^a3)&255<<2)+uint32(_consts[16])))
	a4 = hl ^ int32(uint32(a3)>>8)
	if t == 5 {
		u = a4
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	hn = *(*int32)(unsafe.Add(a, uint32((hm^a4)&255<<2)+uint32(_consts[16])))
	a5 = hn ^ int32(uint32(a4)>>8)
	if t == 6 {
		u = a5
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	hp = *(*int32)(unsafe.Add(a, uint32((ho^a5)&255<<2)+uint32(_consts[16])))
	u = hp ^ int32(uint32(a5)>>8)
a:
	eK = u ^ -1
av:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = eK
	goto g
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+48))
	B = ca & 65535
	C = int32(uint32(ca) >> 16)
	cb = 1
	if c == cb {
		goto aw
	}
	if g != 0 {
		goto ax
	}
	dL = cb
ay:
	aQ = dL
h:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aQ
	goto g
aw:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ar = B + fe
	if 65520 < uint32(ar) {
		goto az
	}
	as = ar
aA:
	cc = as + C
	cd = cc << 16
	if 65520 < uint32(cc) {
		goto aB
	}
	ce = cd
aC:
	aQ = ce | as
	goto h
az:
	as = ar - 65521
	goto aA
aB:
	ce = cd + 983040
	goto aC
ax:
	if 16 <= uint32(c) {
		goto aD
	}
	if c == 0 {
		L = B
		aH = C
		goto i
	}
	c3 = c & 3
	if c3 == 0 {
		goto aE
	}
	c4 = c
	aB = g
	c5 = B
	c6 = C
	c7 = c3
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	c8 = aB + aC
	c9 = c4 - aC
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = c5 + fL
	da = aD + c6
	db = c7 - aC
	if db != 0 {
		c4 = c9
		aB = c8
		c5 = aD
		c6 = da
		c7 = db
		goto aF
	}
	dc = c9
	dd = c8
	aE = aD
	aF = da
aG:
	if uint32(c) < 4 {
		L = aE
		aH = aF
		goto i
	}
	de = dc
	E = dd
	df = aE
	dg = aF
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dh = df + fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	di = dh + fN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	dj = di + fO
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	aG = dj + fP
	dk = aG + (dj + (di + (dg + dh)))
	dl = 4
	dm = de - dl
	if dm != 0 {
		de = dm
		E = E + dl
		df = aG
		dg = dk
		goto aH
	}
	L = aG
	aH = dk
i:
	dn = 65521
	fQ = base.I32_rem_u_s(aH, dn)
	if 65520 < uint32(L) {
		goto aI
	}
	do = L
aJ:
	aQ = fQ<<16 | do
	goto h
j:
	dL = dK<<16 | dJ
	goto ay
c:
	dI = 65521
	fW = base.I32_rem_u_s(aP, dI)
	fX = base.I32_rem_u_s(aO, dI)
	dJ = fX
	dK = fW
	goto j
k:
	if uint32(K) < 4 {
		aO = aL
		aP = aM
		goto c
	}
	dz = dx
	F = dy
	dA = aL
	dB = aM
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	dC = dA + fS
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dD = dC + fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	dE = dD + fU
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	aN = dE + fV
	dF = aN + (dE + (dD + (dB + dC)))
	dG = 4
	dH = dz - dG
	if dH != 0 {
		dz = dH
		F = F + dG
		dA = aN
		dB = dF
		goto aK
	}
	aO = aN
	aP = dF
	goto c
aL:
	dp = K
	aI = ay
	dq = az
	dr = aA
	ds = c2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 1
	dt = aI + aJ
	du = dp - aJ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aK = dq + fR
	dv = aK + dr
	dw = ds - aJ
	if dw != 0 {
		dp = du
		aI = dt
		dq = aK
		dr = dv
		ds = dw
		goto aM
	}
	dx = du
	dy = dt
	aL = aK
	aM = dv
	goto k
aD:
	if 5552 <= uint32(c) {
		goto aN
	}
	cD = g
	cE = c
	cF = B
	cG = C
aO:
	h = cD
	cH = cE
	cI = cF
	cJ = cG
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cK = cI + fv
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	cL = cK + fw
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	cM = cL + fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	cN = cM + fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	cO = cN + fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	cP = cO + fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	cQ = cP + fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	cR = cQ + fC
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	cS = cR + fD
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	cT = cS + fE
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	cU = cT + fF
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	cV = cU + fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	cW = cV + fH
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	cX = cW + fI
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	cY = cX + fJ
	cZ = 15
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(h+cZ))))
	ac = cY + fK
	ax = cK + cJ + cL + cM + cN + cO + cP + cQ + cR + cS + cT + cU + cV + cW + cX + cY + ac
	c0 = 16
	c1 = h + c0
	ad = cH - c0
	if uint32(cZ) < uint32(ad) {
		h = c1
		cH = ad
		cI = ac
		cJ = ax
		goto aP
	}
	if ad == 0 {
		aO = ac
		aP = ax
		goto c
	}
	ay = c1
	K = ad
	az = ac
	aA = ax
aQ:
	c2 = K & 3
	if c2 != 0 {
		goto aL
	}
	dx = K
	dy = ay
	aL = az
	aM = aA
	goto k
aN:
	at = g
	cf = c
	cg = B
	ch = C
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = cg
	cj = ch
	au = 0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = at + au
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ck = ci + ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cl = ck + fg
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cm = cl + fh
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cn = cm + fi
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	co = cn + fj
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cp = co + fk
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cq = cp + fl
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	cr = cq + fm
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	cs = cr + fn
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	ct = cs + fo
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	cu = ct + fp
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	cv = cu + fq
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	cw = cv + fr
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	cx = cw + fs
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	cy = cx + ft
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	av = cy + fu
	cz = ck + cj + cl + cm + cn + co + cp + cq + cr + cs + ct + cu + cv + cw + cx + cy + av
	cA = au + 16
	if cA != 5552 {
		ci = av
		cj = cz
		au = cA
		goto aS
	}
	cB = 65521
	aa = base.I32_rem_u_s(cz, cB)
	ab = base.I32_rem_u_s(av, cB)
	cC = 5552
	aw = at + cC
	D = cf - cC
	if 5551 < uint32(D) {
		at = aw
		cf = D
		cg = ab
		ch = aa
		goto aR
	}
	if D == 0 {
		dJ = ab
		dK = aa
		goto j
	}
	if uint32(D) < 16 {
		ay = aw
		K = D
		az = ab
		aA = aa
		goto aQ
	}
	cD = aw
	cE = D
	cF = ab
	cG = aa
	goto aO
aE:
	dc = c
	dd = g
	aE = B
	aF = C
	goto aG
aI:
	do = L - dn
	goto aJ
aq:
	eK = 0
	goto av
ar:
	if g&3 == 0 {
		G = ae
		y = g
		H = c
		goto b
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f0 = *(*int32)(unsafe.Add(a, uint32((fZ^ae)&255<<2)+uint32(_consts[16])))
	aR = f0 ^ int32(uint32(ae)>>8)
	dM = 1
	dN = g + dM
	dO = c - dM
	if dO == 0 {
		goto l
	}
	if dN&3 == 0 {
		goto l
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aS = 2
	f2 = *(*int32)(unsafe.Add(a, uint32((f1^aR)&255<<(uint(aS)%32))+uint32(_consts[16])))
	aT = f2 ^ int32(uint32(aR)>>8)
	dP = g + aS
	dQ = c - aS
	if dQ == 0 {
		goto m
	}
	if dP&3 == 0 {
		goto m
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	f4 = *(*int32)(unsafe.Add(a, uint32((f3^aT)&255<<2)+uint32(_consts[16])))
	aU = f4 ^ int32(uint32(aT)>>8)
	dR = 3
	dS = g + dR
	dT = c - dR
	if dT == 0 {
		goto n
	}
	if dS&3 == 0 {
		goto n
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	f6 = *(*int32)(unsafe.Add(a, uint32((f5^aU)&255<<2)+uint32(_consts[16])))
	dU = 4
	G = f6 ^ int32(uint32(aU)>>8)
	y = g + dU
	H = c - dU
b:
	aV = base.I32_div_u_s(H, int32(20))
	dV = aV - 1
	if dV == 0 {
		goto aT
	}
	dW = G
	z = y
	dX = p
	dY = p
	dZ = p
	d0 = p
	d1 = dV
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	af = f7 ^ dW
	N = 22
	k = 1020
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(N)%32))&k)+uint32(_consts[17])))
	O = 14
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(O)%32))&k)+uint32(_consts[18])))
	P = 6
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(P)%32))&k)+uint32(_consts[19])))
	Q = 255
	R = 2
	gb = *(*int32)(unsafe.Add(a, uint32(af&Q<<(uint(R)%32))+uint32(_consts[20])))
	d2 = f8 ^ (f9 ^ (ga ^ gb))
	gc = *(*int32)(unsafe.Add(a, uint32(z+16)))
	ag = gc ^ d0
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(N)%32))&k)+uint32(_consts[17])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(O)%32))&k)+uint32(_consts[18])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(P)%32))&k)+uint32(_consts[19])))
	gg = *(*int32)(unsafe.Add(a, uint32(ag&Q<<(uint(R)%32))+uint32(_consts[20])))
	d3 = gd ^ (ge ^ (gf ^ gg))
	gh = *(*int32)(unsafe.Add(a, uint32(z+12)))
	ah = gh ^ dZ
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(N)%32))&k)+uint32(_consts[17])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(O)%32))&k)+uint32(_consts[18])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(P)%32))&k)+uint32(_consts[19])))
	gl = *(*int32)(unsafe.Add(a, uint32(ah&Q<<(uint(R)%32))+uint32(_consts[20])))
	d4 = gi ^ (gj ^ (gk ^ gl))
	gm = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ai = gm ^ dX
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(N)%32))&k)+uint32(_consts[17])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(O)%32))&k)+uint32(_consts[18])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(P)%32))&k)+uint32(_consts[19])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai&Q<<(uint(R)%32))+uint32(_consts[20])))
	d5 = gn ^ (gp ^ (gq ^ gr))
	gs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	aj = gs ^ dY
	gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(N)%32))&k)+uint32(_consts[17])))
	gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(O)%32))&k)+uint32(_consts[18])))
	gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(P)%32))&k)+uint32(_consts[19])))
	gw = *(*int32)(unsafe.Add(a, uint32(aj&Q<<(uint(R)%32))+uint32(_consts[20])))
	d6 = gt ^ (gu ^ (gv ^ gw))
	d7 = d1 - 1
	if d7 != 0 {
		dW = d2
		z = z + 20
		dX = d5
		dY = d6
		dZ = d4
		d0 = d3
		d1 = d7
		goto aU
	}
	d8 = 20
	d9 = d2
	A = y + aV*d8 - d8
	ea = d5
	eb = d6
	ec = d4
	ed = d3
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(A)))
	ee = gB ^ d9
	d = 8
	e = 255
	f = 2
	gC = *(*int32)(unsafe.Add(a, uint32(ee&e<<(uint(f)%32))+uint32(_consts[16])))
	ef = int32(uint32(ee)>>(uint(d)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(ef&e<<(uint(f)%32))+uint32(_consts[16])))
	eg = int32(uint32(ef)>>(uint(d)%32)) ^ gD
	gE = *(*int32)(unsafe.Add(a, uint32(eg&e<<(uint(f)%32))+uint32(_consts[16])))
	eh = int32(uint32(eg)>>(uint(d)%32)) ^ gE
	gF = *(*int32)(unsafe.Add(a, uint32(eh&e<<(uint(f)%32))+uint32(_consts[16])))
	ei = gA ^ (gF ^ eb) ^ int32(uint32(eh)>>(uint(d)%32))
	gG = *(*int32)(unsafe.Add(a, uint32(ei&e<<(uint(f)%32))+uint32(_consts[16])))
	ej = int32(uint32(ei)>>(uint(d)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(ej&e<<(uint(f)%32))+uint32(_consts[16])))
	ek = int32(uint32(ej)>>(uint(d)%32)) ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(ek&e<<(uint(f)%32))+uint32(_consts[16])))
	el = int32(uint32(ek)>>(uint(d)%32)) ^ gI
	gJ = *(*int32)(unsafe.Add(a, uint32(el&e<<(uint(f)%32))+uint32(_consts[16])))
	em = gz ^ (gJ ^ ea) ^ int32(uint32(el)>>(uint(d)%32))
	gK = *(*int32)(unsafe.Add(a, uint32(em&e<<(uint(f)%32))+uint32(_consts[16])))
	en = int32(uint32(em)>>(uint(d)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(en&e<<(uint(f)%32))+uint32(_consts[16])))
	eo = int32(uint32(en)>>(uint(d)%32)) ^ gL
	gM = *(*int32)(unsafe.Add(a, uint32(eo&e<<(uint(f)%32))+uint32(_consts[16])))
	ep = int32(uint32(eo)>>(uint(d)%32)) ^ gM
	gN = *(*int32)(unsafe.Add(a, uint32(ep&e<<(uint(f)%32))+uint32(_consts[16])))
	eq = gy ^ (gN ^ ec) ^ int32(uint32(ep)>>(uint(d)%32))
	gO = *(*int32)(unsafe.Add(a, uint32(eq&e<<(uint(f)%32))+uint32(_consts[16])))
	er = int32(uint32(eq)>>(uint(d)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(er&e<<(uint(f)%32))+uint32(_consts[16])))
	es = int32(uint32(er)>>(uint(d)%32)) ^ gP
	gQ = *(*int32)(unsafe.Add(a, uint32(es&e<<(uint(f)%32))+uint32(_consts[16])))
	et = int32(uint32(es)>>(uint(d)%32)) ^ gQ
	gR = *(*int32)(unsafe.Add(a, uint32(et&e<<(uint(f)%32))+uint32(_consts[16])))
	eu = gx ^ (gR ^ ed) ^ int32(uint32(et)>>(uint(d)%32))
	gS = *(*int32)(unsafe.Add(a, uint32(eu&e<<(uint(f)%32))+uint32(_consts[16])))
	ev = int32(uint32(eu)>>(uint(d)%32)) ^ gS
	gT = *(*int32)(unsafe.Add(a, uint32(ev&e<<(uint(f)%32))+uint32(_consts[16])))
	ew = int32(uint32(ev)>>(uint(d)%32)) ^ gT
	gU = *(*int32)(unsafe.Add(a, uint32(ew&e<<(uint(f)%32))+uint32(_consts[16])))
	ex = int32(uint32(ew)>>(uint(d)%32)) ^ gU
	gV = *(*int32)(unsafe.Add(a, uint32(ex&e<<(uint(f)%32))+uint32(_consts[16])))
	aW = int32(uint32(ex)>>(uint(d)%32)) ^ gV
	aX = A + 20
	ak = H + aV*-20
	goto as
l:
	G = aR
	y = dN
	H = dO
	goto b
m:
	G = aT
	y = dP
	H = dQ
	goto b
n:
	G = aU
	y = dS
	H = dT
	goto b
aT:
	d9 = G
	A = y
	ea = p
	eb = p
	ec = p
	ed = p
	goto aV
at:
	aY = aW
	n = aX
	ey = ak
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = 255
	q = 2
	gX = *(*int32)(unsafe.Add(a, uint32((gW^aY)&r<<(uint(q)%32))+uint32(_consts[16])))
	o = 8
	ez = gX ^ int32(uint32(aY)>>(uint(o)%32))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	gZ = *(*int32)(unsafe.Add(a, uint32((gY^ez)&r<<(uint(q)%32))+uint32(_consts[16])))
	eA = int32(uint32(ez)>>(uint(o)%32)) ^ gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	g1 = *(*int32)(unsafe.Add(a, uint32((g0^eA)&r<<(uint(q)%32))+uint32(_consts[16])))
	eB = int32(uint32(eA)>>(uint(o)%32)) ^ g1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	g3 = *(*int32)(unsafe.Add(a, uint32((g2^eB)&r<<(uint(q)%32))+uint32(_consts[16])))
	eC = int32(uint32(eB)>>(uint(o)%32)) ^ g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	g5 = *(*int32)(unsafe.Add(a, uint32((g4^eC)&r<<(uint(q)%32))+uint32(_consts[16])))
	eD = int32(uint32(eC)>>(uint(o)%32)) ^ g5
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	g7 = *(*int32)(unsafe.Add(a, uint32((g6^eD)&r<<(uint(q)%32))+uint32(_consts[16])))
	eE = int32(uint32(eD)>>(uint(o)%32)) ^ g7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	g9 = *(*int32)(unsafe.Add(a, uint32((g8^eE)&r<<(uint(q)%32))+uint32(_consts[16])))
	eF = int32(uint32(eE)>>(uint(o)%32)) ^ g9
	eG = 7
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(n+eG))))
	hb = *(*int32)(unsafe.Add(a, uint32((ha^eF)&r<<(uint(q)%32))+uint32(_consts[16])))
	eH = int32(uint32(eF)>>(uint(o)%32)) ^ hb
	eI = n + o
	aZ = ey - o
	if uint32(eG) < uint32(aZ) {
		aY = eH
		n = eI
		ey = aZ
		goto aW
	}
	al = eH
	s = eI
	t = aZ
	goto au
w:
	eV = 258
	eW = ba - U
	if uint32(eV) <= uint32(eW) {
		goto aX
	}
	an = eW
aY:
	if an != 0 {
		goto aZ
	}
a0:
	e0 = U + an
	goto B
aX:
	an = eV
	goto aY
aZ:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hE+U, int32(0), an)
	goto a0
x:
	ao = eY
	goto y
z:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryFill(m, hF+I, int32(0), ao)
	goto A
}
func Fn1358(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, bt, bu, bv, bw, bx, k, by, bz, bA, bB, bC, bD, b, d, z int32
	var aw, ax, g, bE, bF, bG, bH, bI, bJ, bK, f, bL, bM, ay, e, I int32
	var bN, l, bO, J, K, L, bP, az, bQ, aA, bR, bS, bT, aB, n, bU int32
	var o, bV, aC, bW, bX, bY, aD, aE, ad, aF, aG, aH, ae, af, aI, p int32
	var aJ, aK, aL, aM, ag, aN, aO, aP, N, O, P, bZ, b0, aQ, b1, b2 int32
	var j, q, aR, b3, h, b4, b5, b6, ah, aS, ai, aT, aU, aV, aj, ak int32
	var aW, r, aX, aY, aZ, a0, al, a1, a2, a3, a4, a5, a6, s, t, i int32
	var b7, a7, b8, am, Q, an, b9, a8, A, B, C, ca, cb, cc, ao, a9 int32
	var ba, cd, bb, bc, R, u, ap, ce, aq, bd, S, ar, cf, be, bf, bg int32
	var v, D, E, w, F, G, H, cg, bh, bi, as, bj, bk, bl, bm, ch int32
	var bn, ci, cj, ck, cl, cm, bo, cn, co, at, bp, cp, cq, cr, cs, ct int32
	var cu, cv, bq, cw, cx, T, cy, au, av, cz, br, cA, cB, cC, cD, cE int32
	var cF, cG, cH, bs, cI, cJ, cK, cL, cM, U, V, W, X, Y, Z, aa int32
	var cN, cO, cP, cQ, cR, cS, x, cT, cU, cV int32
	var ab, ac int64
	_ = b0
	y = 0
	bt = m.G1
	if bt == 2 {
		goto e
	}
	b = l0
	d = l1
	z = y
	aw = y
	ax = y
	g = y
f:
	bE = m.G1
	if bE == 2 {
		goto g
	}
	f = y
h:
	bL = m.G1
	if bL == 0 {
		goto i
	}
	e = aw
	I = ax
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	l = I
l:
	bO = m.G1
	if bO == 0 {
		goto m
	}
	K = z
	L = l
n:
	bP = m.G1
	if L != 0 {
		goto o
	}
	az = 1
p:
	if az != 0 {
		goto q
	}
	n = K
r:
	bU = m.G1
	if bU != 0 {
		goto s
	}
	o = n & 4096
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	N = n
	O = o
	P = g
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	b2 = m.G1
	if b2 == 0 {
		s = N
		t = O
		i = P
		goto a
	}
	j = N
	q = O
	aR = P
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	a4 = j
	a5 = q
	a6 = aR
A:
	s = a4
	t = a5
	i = a6
a:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	A = s
	B = t
	C = i
d:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	ao = A
	a9 = B
	ba = C
F:
	cd = m.G1
	if cd != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bb = b + 12
	bc = int32(uint32(ao)>>15) & 127
H:
	R = a9
	u = bb
	ap = bc
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	bf = d
	bg = ap
K:
	v = b
	D = bf
	E = bg
	w = e
	F = R
	G = u
	H = f
b:
	cg = m.G1
	if cg == 0 {
		goto L
	}
	bh = v
	bi = D
	as = E
	bj = w
	bk = F
	bl = G
	bm = H
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(bm == 3) != 0 {
		goto N
	}
O:
	cM = m.G1
	if cM == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b = by
	d = bz
	z = bA
	aw = bD
	ax = bB
	g = bC
	goto f
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aa
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = X
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	m.StepsLeft = c
	return 0
g:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto h
i:
	bM = m.G0
	ay = bM - 16
	m.G0 = ay
	e = ay
	I = base.B2i32(d <= 0)
	goto j
k:
	if I != 0 {
		v = b
		D = d
		E = z
		w = e
		F = I
		G = g
		H = f
		goto b
	}
	l = base.B2i32(b == 0)
	goto l
m:
	if l != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	if b&3 != 0 {
		A = z
		B = l
		C = g
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J&2048 != 0 {
		A = J
		B = l
		C = g
		goto d
	}
	K = J
	L = base.B2i32(J&16415 != 16389)
	goto n
o:
	az = bP
	goto p
q:
	bQ = m.G1
	aA = 0
	if base.B2i32(bQ == aA)|base.B2i32(f == aA) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS != 0 {
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = bT
T:
	n = aB
	goto r
Q:
	m.StepsLeft = c - 1
	Fn5838(m, b)
	a = m.M
	c = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		U = b
		V = d
		W = K
		X = e
		Y = L
		Z = g
		aa = 0
		goto c
	}
	goto R
S:
	aB = K
	goto T
s:
	o = L
	goto t
u:
	if o != 0 {
		j = n
		q = o
		aR = g
		goto y
	}
	if n&8192 != 0 {
		ao = n
		a9 = o
		ba = g
		goto F
	}
	aC = b + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bW < 16 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aE = d & 7
	if aE == 0 {
		goto V
	}
	ad = aD
	aF = aE
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aG = ad + 4
	aH = aF - 1
	if aH != 0 {
		ad = aG
		aF = aH
		goto W
	}
	ae = aG
	af = d & -8
X:
	aI = base.B2i32(uint32(d) < 8)
	if aI == 0 {
		goto Y
	}
	aN = ae
	aO = af
	aP = aI
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	N = aN
	O = aO
	P = aP
	goto v
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	bX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	R = o
	u = bX
	ap = bY
	goto I
V:
	ae = aD
	af = d
	goto X
Y:
	p = ae
	aJ = af
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+24))) = ab
	*(*int64)(unsafe.Add(a, uint32(p+16))) = ab
	aK = 8
	aL = p + aK
	*(*int64)(unsafe.Add(a, uint32(aL))) = ab
	aM = p + 32
	ag = aJ - aK
	if ag != 0 {
		p = aM
		aJ = ag
		goto aa
	}
	aN = aM
	aO = ag
	aP = aL
	goto Z
w:
	m.StepsLeft = c - 1
	b0 = Fn1359(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	b1 = m.G1
	if b1 == aQ {
		U = b
		V = d
		W = N
		X = e
		Y = O
		Z = P
		aa = aQ
		goto c
	}
	goto x
z:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h == 0 {
		s = j
		t = q
		i = h
		goto a
	}
	if h&3 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b4&8 != 0 {
		s = j
		t = q
		i = h
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if b5 != 1 {
		s = j
		t = q
		i = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if j&8192 != 0 {
		goto ab
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ah = b6
ac:
	aS = d & 7
	if aS == 0 {
		goto ad
	}
	ai = ah
	aT = aS
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 2
	aU = ai + 4
	aV = aT - 1
	if aV != 0 {
		ai = aU
		aT = aV
		goto ae
	}
	aj = aU
	ak = d & -8
af:
	aW = base.B2i32(uint32(d) < 8)
	if aW == 0 {
		goto ag
	}
	a1 = aj
	a2 = ak
	a3 = aW
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	a4 = a1
	a5 = a2
	a6 = a3
	goto A
ab:
	ah = b + 12
	goto ac
ad:
	aj = ah
	ak = d
	goto af
ag:
	r = aj
	aX = ak
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 8589934594
	*(*int64)(unsafe.Add(a, uint32(r))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+24))) = ac
	*(*int64)(unsafe.Add(a, uint32(r+16))) = ac
	aY = 8
	aZ = r + aY
	*(*int64)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = r + 32
	al = aX - aY
	if al != 0 {
		r = a0
		aX = al
		goto ai
	}
	a1 = a0
	a2 = al
	a3 = aZ
	goto ah
B:
	a7 = b + 20
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	am = b8 + d<<2
	*(*int32)(unsafe.Add(a, uint32(a7))) = am
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q&8192 == 0 {
		an = b + 12
		b9 = *(*int32)(unsafe.Add(a, uint32(an)))
		a8 = b9 - d
		*(*int32)(unsafe.Add(a, uint32(an))) = a8
		v = b
		D = a8
		E = an
		w = e
		F = am
		G = i
		H = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Q&4161536 - d<<15 | Q&-4161537
	v = b
	D = d
	E = Q
	w = e
	F = am
	G = i
	H = f
	goto b
C:
	m.StepsLeft = c - 1
	Fn2379(m, b)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		U = b
		V = d
		W = A
		X = e
		Y = B
		Z = C
		aa = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bb = ba
	bc = ao
	goto H
J:
	aq = ap - d
	if 1073741824 <= uint32(aq) {
		bh = b
		bi = d
		as = aq
		bj = e
		bk = R
		bl = u
		bm = f
		goto M
	}
	bd = aq << 2
	if bd != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S&8192 != 0 {
		goto al
	}
	ar = b + 12
	cf = *(*int32)(unsafe.Add(a, uint32(ar)))
	be = cf - d
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	bf = be
	bg = ar
	goto K
aj:
	base.MemoryCopy(m, u, u+d<<2, bd)
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = S&4161536 - d<<15 | S&-4161537
	v = b
	D = d
	E = S
	w = e
	F = R
	G = u
	H = f
	goto b
L:
	m.G0 = w + 16
	m.StepsLeft = c
	return v
N:
	bn = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	at = 4
	bp = bn
an:
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	bq = bn
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	au = at
	av = bp
ar:
	cz = m.G1
	br = 0
	if base.B2i32(cz == br)|base.B2i32(bq == br) != 0 {
		goto as
	}
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
av:
	cL = m.G1
	if cL == 1 {
		U = bh
		V = bi
		W = as
		X = bj
		Y = bk
		Z = bl
		aa = 3
		goto c
	}
	goto O
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 8
	cm = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(bo)))
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	at = cn
	bp = co
	goto an
aw:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = av
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	goto av
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	bq = cv
	goto ap
aq:
	cx = m.G0
	T = cx - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T))) = at
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	cy = *(*int32)(unsafe.Add(a, _consts[21]))
	au = cy
	av = T
	goto ar
as:
	m.StepsLeft = c - 1
	Fn2269(m, au, 16928276, av)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1359(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, b, ax, ay, az, W, aA, aB, aC, X, Y, bK, bL, bM, bN, bO int32
	var bP, bQ, t, bR, bS, aD, aE, Z, h, l, bT, bU, aF, aG, bV, aa int32
	var aH, aI, bW, bX, bY, aJ, aK, bZ, y, aL, aM, b0, aN, aO, z, ab int32
	var ac, i, j, b1, aP, A, b2, b3, b4, b5, b6, o, b7, b8, b9, ca int32
	var cb, cc, ad, B, C, D, aQ, aR, cd, ce, cf, cg, ch, ci, cj, ae int32
	var ck, cl, af, aS, cm, cn, co, E, F, ag, cp, aT, aU, cq, cr, k int32
	var cs, ct, aV, G, H, ah, cu, aW, aX, aY, cv, aZ, a0, a1, a2, cw int32
	var a3, cx, cy, a4, a5, a6, a7, cz, cA, cB, cC, cD, cE, p, cF, cG int32
	var cH, a8, cI, c, cJ, ai, a9, ba, bb, bc, cK, cL, u, q, aj, v int32
	var w, cM, I, cN, cO, bd, cP, r, cQ, cR, cS, be, x, cT, cU, cV int32
	var cW, bf, bg, cX, bh, cY, bi, bj, cZ, ak, bk, al, J, c0, am, bl int32
	var K, an, bm, bn, ao, ap, aq, ar, s, bo, bp, bq, as, L, N, at int32
	var c1, au, c2, br, av, aw, c3, bs, bt, bu, c4, c5, n, c6, O, P int32
	var Q, R, S, T, U, c7, c8, c9, da, db, dc, g, dd, de, df int32
	var V int64
	e = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	b = l0
	ax = e
	ay = e
	az = e
	W = e
	aA = e
	aB = e
	aC = e
	X = e
	Y = e
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	t = e
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	Z = ax
	h = ay
	l = aA
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	z = Z
	ab = h
	ac = az
	i = aB
	j = aC
o:
	b1 = m.G1
	aP = 0
	if base.B2i32(b1 == aP)|base.B2i32(t == aP) != 0 {
		goto p
	}
	c = z
q:
	cJ = m.G1
	if cJ == 0 {
		goto r
	}
	u = ab
	q = ac
	aj = W
	v = X
	w = Y
s:
	cM = m.G1
	if cM == 0 {
		goto t
	}
	I = aj
u:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	r = u
w:
	cQ = m.G1
	if cQ == 0 {
		goto x
	}
	x = I
y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	bf = r
	bg = x
C:
	cX = m.G1
	if cX == 0 {
		goto D
	}
E:
	bi = bf
	bj = bg
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	bs = bi
	bt = q
	bu = bj
H:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(t == 3) != 0 {
		goto I
	}
J:
	n = c
a:
	c6 = m.G1
	if c6 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 40
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bA
	ax = bJ
	ay = bB
	az = bC
	W = bD
	aA = bE
	aB = bF
	aC = bG
	X = bH
	Y = bI
	goto i
b:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = U
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 40
	m.StepsLeft = d
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	t = bQ
	goto k
l:
	bS = m.G0
	aD = bS - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = base.B2i32(aE&4096 == 0)
	h = aE
	l = aD
	goto m
n:
	if Z == 0 {
		goto L
	}
	if h&16777216 != 0 {
		goto M
	}
	if b == 0 {
		goto N
	}
	aF = b & 3
	if aF|h&2048 != 0 {
		goto O
	}
	if h&8192 != 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = h
	aL = aF
	aM = bZ
Q:
	if y&8192 != 0 {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = b0
S:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	z = aO
	ab = y
	ac = aL
	i = aM
	j = aN
	goto o
L:
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = bU
	goto a
M:
	n = b
	goto a
N:
	n = b
	goto a
O:
	n = b
	goto a
P:
	if h&31 == 26 {
		goto T
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aa = bV
U:
	aH = 66584576
	aI = base.B2i32(aa&aH == aH)
	if aI == 0 {
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW+16))))
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = bX - 12
	aK = bY
W:
	y = aK
	aL = aI
	aM = int32(uint32(aJ) >> 2)
	goto Q
T:
	if h&131072 != 0 {
		goto X
	}
	aG = 1610612736
Y:
	aa = aG
	goto U
X:
	aG = 1879048193
	goto Y
V:
	aJ = int32(uint32(aa)>>17) & 508
	aK = h
	goto W
R:
	aN = int32(uint32(y)>>15) & 127
	goto S
p:
	A = 0
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	ad = z
	B = A
	C = 7
	D = 24
	aQ = A
	aR = A
aa:
	cd = m.G1
	if cd == 2 {
		goto ab
	}
	ae = A
ac:
	ck = m.G1
	if ck == 0 {
		goto ad
	}
	E = ad
	F = aQ
	ag = aR
ae:
	cp = m.G1
	aT = 0
	if base.B2i32(cp == aT)|base.B2i32(ae == aT) != 0 {
		goto af
	}
	k = E
ag:
	cs = m.G1
	ct = m.G1
	if ct != 0 {
		goto ah
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if k&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G & -131078
	aX = G
	aY = aV
ai:
	cv = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aZ = aX
	a0 = aY
	a1 = base.B2i32(cv&64 == 0)
aj:
	if a1 != 0 {
		goto ak
	}
	a2 = 1
al:
	if a2 != 0 {
		goto am
	}
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		O = z
		P = ab
		Q = ac
		R = W
		S = X
		T = Y
		U = 0
		goto b
	}
	c = a8
	goto q
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ad = b7
	B = cc
	C = b8
	D = b9
	aQ = ca
	aR = cb
	goto aa
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a7
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ag
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	a8 = 0
	goto d
ab:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ae = cj
	goto ac
ad:
	cl = m.G0
	af = cl - 16
	m.G0 = af
	aS = 12
	cm = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+aS)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	E = co
	F = af
	ag = af + aS
	goto ae
af:
	aU = 1
	m.StepsLeft = d - 1
	cq = Fn2736(m, E, B, C, aU, D, ag)
	a = m.M
	d = m.StepsLeft
	cr = m.G1
	if cr == aU {
		a4 = E
		a5 = C
		a6 = D
		a7 = 0
		goto e
	}
	k = cq
	goto ag
ah:
	aZ = C
	a0 = D
	a1 = B
	goto aj
c:
	H = int32(uint32(aV-12) >> 2)
	ah = 127
	cu = base.B2i32(uint32(H) < uint32(ah))
	if uint32(H) < uint32(ah) {
		goto ap
	}
	aW = ah
aq:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = aW<<19 | 1610612736
	aX = cu
	aY = H
	goto ai
ap:
	aW = H
	goto aq
ak:
	a2 = cs
	goto al
am:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = d - 1
	Fn2737(m, k)
	a = m.M
	d = m.StepsLeft
	a3 = 1
	cx = m.G1
	if cx == a3 {
		a4 = k
		a5 = aZ
		a6 = a0
		a7 = a3
		goto e
	}
	goto as
ao:
	m.G0 = F + 16
	a8 = k
	goto d
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ai
	a9 = c + 12
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	ba = c & 3
	bb = base.B2i32(ba == ai)
	bc = bb & base.B2i32(c != ai)
	if bc != 0 {
		goto at
	}
au:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	u = base.B2i32(cL&32 == 0)
	q = a9
	aj = bb
	v = ba
	w = bc
	goto s
at:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cK | 16777216
	goto au
t:
	if u != 0 {
		bf = u
		bg = aj
		goto C
	}
	I = c + 20
	goto u
v:
	m.StepsLeft = d - 1
	cO = Fn2812(m, i, 4)
	a = m.M
	d = m.StepsLeft
	bd = 1
	cP = m.G1
	if cP == bd {
		O = c
		P = u
		Q = q
		R = I
		S = v
		T = w
		U = bd
		goto b
	}
	r = cO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cR&32 != 0 {
		goto av
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	be = cS
aw:
	x = be
	goto y
av:
	be = b + 12
	goto aw
z:
	m.StepsLeft = d - 1
	Fn1343(m, c, 0, j, x, c)
	a = m.M
	d = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		O = c
		P = r
		Q = q
		R = x
		S = v
		T = w
		U = 2
		goto b
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW & -4169729
	bi = r
	bj = x
	goto F
D:
	bh = 20
	cY = *(*int32)(unsafe.Add(a, uint32(b+bh)))
	*(*int32)(unsafe.Add(a, uint32(c+bh))) = cY
	goto E
G:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&8192 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	al = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	J = i - j
	if al&8192 == 0 {
		goto az
	}
	am = q
aA:
	if J == 0 {
		L = al
		N = am
		at = J
		goto f
	}
	bl = am + j<<2
	K = J & 7
	if K != 0 {
		goto aB
	}
	ap = bl
	aq = K
	ar = J
aC:
	if 4294967288 < uint32(j-i) {
		L = ap
		N = aq
		at = ar
		goto f
	}
	s = ap
	bo = ar
aD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	*(*int64)(unsafe.Add(a, uint32(s+24))) = V
	*(*int64)(unsafe.Add(a, uint32(s+16))) = V
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(s+bp))) = V
	bq = s + 32
	as = bo - bp
	if as != 0 {
		s = bq
		bo = as
		goto aD
	}
	L = bq
	N = aq
	at = as
f:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	if w == 0 {
		av = L
		aw = N
		goto g
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c1&8 != 0 {
		av = L
		aw = N
		goto g
	}
	au = c + 16
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	br = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	av = au
	aw = br
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3 | 4096
	if c == 0 {
		n = c
		goto a
	}
	if v != 0 {
		n = c
		goto a
	}
	bs = av
	bt = aw
	bu = at
	goto H
ax:
	bk = ak&-4161537 | i<<15
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	al = bk
	goto ay
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	am = c0
	goto aA
aB:
	an = bl
	bm = K
aE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 2
	bn = an + 4
	ao = bm - 1
	if ao != 0 {
		an = bn
		bm = ao
		goto aE
	}
	ap = bn
	aq = ao
	ar = i - j - K
	goto aC
I:
	m.StepsLeft = d - 1
	Fn2743(m, b, c)
	a = m.M
	d = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		O = c
		P = bs
		Q = bt
		R = bu
		S = v
		T = w
		U = 3
		goto b
	}
	goto J
K:
	m.G0 = l + 16
	m.StepsLeft = d
	return n
}
func Fn1853(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cf, cg, ch, ci, cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, c, C, bg, an, ao, D, ap, aq, E, bh, ar, cv, cw, cx int32
	var cy, cz, cA, cB, o, cC, bi, bj, bk, k, cD, cE, i, cF, F, bl int32
	var cG, cH, bm, G, as, bn, bo, cI, j, cJ, p, H, q, bp, r, at int32
	var au, av, aw, ax, I, ay, az, aA, J, cK, aB, aC, bq, br, bs, bt int32
	var aD, aE, aF, cL, bu, cM, cN, bv, bw, bx, by, bz, cO, bA, bB, s int32
	var aG, K, t, L, u, v, cP, bC, cQ, aH, aI, N, cR, bD, cS, cT int32
	var bE, bF, aJ, w, O, P, aK, bG, Q, aL, x, cU, bH, cV, aM, aN int32
	var y, aO, z, bI, l, A, aP, bJ, aQ, bK, bL, bM, g, bN, bO, bP int32
	var bQ, bR, cW, R, cX, S, cY, bS, T, cZ, aR, n, bT, bU, bV, bW int32
	var aS, bX, bY, bZ, aT, b0, b1, c0, B, b2, aU, aV, aW, U, V, aX int32
	var h, W, X, aY, aZ, c1, a0, b3, Y, b4, b5, a1, b6, Z, c2, b7 int32
	var c3, a2, a3, a4, b8, a5, a6, c4, aa, a7, a8, c5, c6, a9, ab, ba int32
	var c7, bb, bc, b9, ca, c8, bd, be, cb, cc, c9, bf, cd, ce, da, db int32
	var dc, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, dd, de, df, dg int32
	var dh, di, e, dj, dk, dl int32
	f = 0
	cf = m.G1
	if cf == 2 {
		goto l
	}
	c = l0
	C = l1
	bg = f
	an = f
	ao = f
	D = f
	ap = f
	aq = f
	E = f
	bh = f
	ar = f
m:
	cv = m.G1
	if cv == 2 {
		goto n
	}
	o = f
o:
	cC = m.G1
	if cC == 0 {
		goto p
	}
	bk = bg
	k = bh
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	aD = C
	aE = bk
	aF = ar
s:
	cL = m.G1
	bu = 0
	if base.B2i32(cL == bu)|base.B2i32(o == bu) != 0 {
		goto t
	}
u:
	cN = m.G1
	if cN == 0 {
		goto v
	}
	bv = aD
	bw = aE
	bx = ap
	by = aq
	bz = aF
w:
	cO = m.G1
	if cO != 0 {
		goto x
	}
	bA = c
	bB = 1
y:
	s = bA
	aG = an
	K = D
	t = bx
	L = by
	u = bz
	v = bB
f:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	aH = aG
	aI = ao
	N = E
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(o == 1) != 0 {
		goto B
	}
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	bE = v
	bF = K
E:
	aJ = bE
	w = s
	O = aH
	P = aI
	aK = bF
	bG = t
	Q = L
	aL = N
	x = u
F:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	U = c
	V = aJ
	aX = w
	h = O
	W = aK
	X = bG
	aY = Q
	aZ = aL
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	aa = U
	a7 = V
	a8 = aX
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
L:
	a9 = aa
	ab = a7
	ba = a8
g:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	bf = a9
	cd = ab
	ce = ba
N:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 3) != 0 {
		goto O
	}
a:
	dc = m.G1
	if dc == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
l:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 44
	cj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c = ck
	C = cl
	bg = cm
	an = cn
	ao = cu
	D = co
	ap = cp
	aq = cq
	E = cr
	bh = cs
	ar = ct
	goto m
b:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = am
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ag
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 44
	m.StepsLeft = b
	return
n:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	o = cB
	goto o
p:
	bi = m.G0
	bj = bi - 16
	m.G0 = bj
	bk = bi
	k = bj
	goto q
r:
	if C == 0 {
		goto R
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C+68)))
	i = cE & 16777215
	cF = base.B2i32(255 < uint32(i))
	if 255 < uint32(i) {
		bs = cF
		bt = ar
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if bl&8192 != 0 {
		goto S
	}
	cG = *(*int32)(unsafe.Add(a, uint32(F+20)))
	cH = *(*int32)(unsafe.Add(a, uint32(F+12)))
	bm = cG
	G = cH
T:
	as = 2
	if G == 0 {
		j = as
		goto e
	}
	if i < 0 {
		goto U
	}
	if G <= i {
		j = as
		goto e
	}
	bo = i
V:
	cI = *(*int32)(unsafe.Add(a, uint32(bm+bo<<2)))
	j = cI
e:
	cJ = base.B2i32(j == 2)
	if j == 2 {
		bs = cJ
		bt = j
		goto h
	}
	p = j
W:
	H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 4294967285 < uint32(H-58) {
		goto a
	}
	q = H - 65
	bp = base.B2i32(25 < uint32(q))
	if bp == 0 {
		goto X
	}
	J = 0
	cK = base.B2i32(H == J)
	if H == J {
		bv = cK
		bw = bp
		bx = q
		by = J
		bz = p
		goto w
	}
	aB = 0
	aC = c
	bq = J
Y:
	br = base.B2i32(aB != 0)
	aJ = aB
	w = aC
	O = aC - c
	P = 1
	aK = base.B2i32(uint32(q) < 26) & br
	bG = br
	Q = bq
	aL = E
	x = p
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	aD = i
	aE = bs
	aF = bt
	goto s
R:
	p = 2
	goto W
S:
	bm = F + 12
	G = int32(uint32(bl)>>15) & 127
	goto T
U:
	bn = G + i
	if 0 <= bn {
		bo = bn
		goto V
	}
	j = as
	goto e
X:
	r = 1
	at = c + r
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au == 0 {
		s = at
		aG = au
		K = D
		t = q
		L = r
		u = p
		v = r
		goto f
	}
	av = 0
	aw = at
	ax = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = base.I32_extend8_s(ax)
	if ax&255 == 95 {
		goto i
	}
	if uint32(I&-33-65) < 26 {
		goto i
	}
	if 9 < uint32(I-48) {
		aB = av
		aC = aw
		bq = r
		goto Y
	}
i:
	if 4294967270 <= uint32(I-123) {
		goto aa
	}
	ay = av
ab:
	az = aw + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aA != 0 {
		av = ay
		aw = az
		ax = aA
		goto Z
	}
	s = az
	aG = aA
	K = I
	t = q
	L = r
	u = p
	v = base.B2i32(ay == 0)
	goto f
aa:
	ay = 1
	goto ab
t:
	m.StepsLeft = b - 1
	Fn2289(m, 16792301, k)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		ac = c
		ad = aD
		ae = aE
		af = an
		ag = ao
		ah = D
		ai = ap
		aj = aq
		ak = E
		al = aF
		am = 0
		goto b
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bA = bw
	bB = bv
	goto y
z:
	bC = s - c
	if 63 < bC {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aH = bC
	aI = 0
	N = cQ
	goto A
B:
	m.StepsLeft = b - 1
	Fn6832(m, N, c, u)
	a = m.M
	b = m.StepsLeft
	bD = 1
	cS = m.G1
	if cS == bD {
		ac = c
		ad = v
		ae = s
		af = aH
		ag = aI
		ah = K
		ai = t
		aj = L
		ak = N
		al = u
		am = bD
		goto b
	}
	goto C
D:
	if v != 0 {
		goto a
	}
	bE = 1
	bF = base.B2i32(uint32(t) < 26)
	goto E
G:
	if 63 < uint32(O) {
		goto a
	}
	if aK != 0 {
		goto ac
	}
	bH = w + 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aM = aJ
	aN = cV
	y = bH
	aO = Q
	z = bH - c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.I32_extend8_s(aN)
	if 4294967270 <= uint32(bI-91) {
		goto ad
	}
	l = aO
ae:
	if 4294967270 <= uint32(bI-123) {
		goto af
	}
	A = aM
ag:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aP == 0 {
		bL = z
		goto ah
	}
	bJ = 1
	aQ = z + bJ
	bK = y + bJ
	if A == 0 {
		aM = A
		aN = aP
		y = bK
		aO = l
		z = aQ
		goto j
	}
	if l == 0 {
		aM = A
		aN = aP
		y = bK
		aO = l
		z = aQ
		goto j
	}
	bL = aQ
ah:
	bM = 0
	g = y
	bN = z
	bO = base.B2i32(A == bM)
	bP = l
	bQ = bL
	bR = base.B2i32(l == bM)
ai:
	if g&3 == 0 {
		n = g
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cW == 0 {
		goto aj
	}
	R = g + 1
	if R&3 == 0 {
		n = R
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cX == 0 {
		B = R
		goto d
	}
	S = g + 2
	if S&3 == 0 {
		n = S
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cY == 0 {
		B = S
		goto d
	}
	bS = 3
	T = g + bS
	if T&bS == 0 {
		n = T
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cZ == 0 {
		B = T
		goto d
	}
	aR = g + 4
	if aR&3 != 0 {
		B = aR
		goto d
	}
	n = aR
c:
	bT = n - 5
	bU = n - 4
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 4
	bW = bT + bV
	aS = bU + bV
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bY = -2139062144
	if (16843008-bX|bX)&bY == bY {
		bT = bW
		bU = aS
		goto ak
	}
	bZ = bW
	aT = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	b1 = bZ + b0
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if c0 != 0 {
		bZ = b1
		aT = aT + b0
		goto al
	}
	B = b1
d:
	b2 = B - g
am:
	aU = b2 + bN
	if 63 < uint32(aU) {
		goto a
	}
	aV = k - (aU+16)&-16
	m.G0 = aV
	aW = aU + 1
	if aW != 0 {
		goto an
	}
ao:
	U = base.B2i32(P == 0)
	V = aW
	aX = g
	h = aV
	W = bR
	X = bO
	aY = bP
	aZ = bQ
	goto H
ac:
	g = w
	bN = O
	bO = 0
	bP = Q
	bQ = aL
	bR = 0
	goto ai
ad:
	l = 1
	goto ae
af:
	A = 1
	goto ag
aj:
	b2 = 0
	goto am
an:
	base.MemoryCopy(m, aV, c, aW)
	goto ao
I:
	if U != 0 {
		a9 = U
		ab = V
		ba = aX
		goto g
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 4294967270 <= uint32(a0-123) {
		goto ap
	}
	Y = a0
aq:
	b4 = 0
	b5 = base.B2i32(Y&255 == b4)
	if b5 == b4 {
		goto ar
	}
	b8 = b5
	a5 = V
	a6 = Y
as:
	if W != 0 {
		a9 = b8
		ab = a5
		ba = a6
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[24]))
	aa = c4
	a7 = a5
	a8 = a6
	goto J
ap:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b3)
	Y = b3
	goto aq
ar:
	a1 = h
	b6 = Y
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.I32_extend8_s(b6)
	c2 = base.B2i32(4294967269 < uint32(Z&-33-91))
	if 4294967269 < uint32(Z&-33-91) {
		a2 = c2
		goto k
	}
	b7 = base.B2i32(4294967285 < uint32(Z-58))
	if 4294967285 < uint32(Z-58) {
		a2 = b7
		goto k
	}
	c3 = 95
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(c3)
	a2 = b7
k:
	a3 = a1 + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 != 0 {
		a1 = a3
		b6 = a4
		goto at
	}
	b8 = a2
	a5 = a3
	a6 = a4
	goto as
K:
	m.StepsLeft = b - 1
	Fn6832(m, aa, h, x)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		ac = aa
		ad = a7
		ae = a8
		af = h
		ag = P
		ah = W
		ai = X
		aj = aY
		ak = aZ
		al = x
		am = 2
		goto b
	}
	goto L
M:
	if X != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bb != 0 {
		goto au
	}
	cb = ab
	cc = bb
av:
	c9 = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = c9
	cd = cb
	ce = cc
	goto N
au:
	bc = h
	b9 = bb
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = base.I32_extend8_s(b9)
	if 4294967270 <= uint32(ca-123) {
		goto ax
	}
ay:
	bd = bc + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be != 0 {
		bc = bd
		b9 = be
		goto aw
	}
	cb = bd
	cc = be
	goto av
ax:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(c8)
	goto ay
O:
	m.StepsLeft = b - 1
	Fn6832(m, bf, h, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		ac = bf
		ad = cd
		ae = ce
		af = h
		ag = P
		ah = W
		ai = X
		aj = aY
		ak = aZ
		al = x
		am = 3
		goto b
	}
	goto a
P:
	m.G0 = k + 16
	goto Q
}
func Fn2128(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bg, bh, bi, bj, bk, y, bl, bm, bn, bo, bp, bq, c, d, aH int32
	var u, v, w, br, bs, bt, bu, bv, bw, bx, e, by, bz, D, aI, bA int32
	var aJ, bB, bC, E, bD, bE, aK, aL, aM, aN, F, ai, q, bF, G, bG int32
	var aO, aj, ak, al, bH, aP, bI, bJ, t, aQ, bK, aR, bL, p, x, bM int32
	var bN, aS, aT, am, H, r, f, s, bO, W, an, ao, bP, bQ, bR, aU int32
	var bS, aV, bT, I, g, X, bU, ap, aq, bV, bW, ar, bX, aW, bY, aX int32
	var as, Y, J, bZ, at, au, b0, b1, av, b2, aY, aZ, aw, Z, K, b3 int32
	var ax, ay, b4, b5, az, b6, a0, aA, aa, L, b7, b8, b9, ca, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, cb, z, N, O, P, Q, cc, cd, ce, ab int32
	var ac, ad, ae, af, cf, cg, ag, ch, ci, cj, a9, aB, aC, aD, aE, aF int32
	var ck, cl, ah, cm, cn, co, A, R, S, T, U, V, cp, cq, cr, ba int32
	var bb, bc, bd, be, bf, cs, ct, aG, cu, cv, cw, h, i, j, k, l int32
	var n, o, cx, cy, cz, cA, cB, cC, B, cD, cE, cF int32
	var cG int64
	C = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	c = l0
	d = l1
	aH = C
	u = C
	v = C
	w = C
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	e = C
l:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto m
	}
	D = base.B2i32(c == d)
n:
	if D != 0 {
		goto o
	}
	aI = 1
p:
	if aI != 0 {
		goto q
	}
	a4 = d
	a5 = D
	a6 = u
	a7 = v
	a8 = w
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	z = a4
	N = a5
	O = a6
	P = a7
	Q = a8
b:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 7) != 0 {
		goto t
	}
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	ab = z
	ac = N
	ad = O
	ae = P
	af = Q
e:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	ag = c
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 8) != 0 {
		goto y
	}
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	a9 = ag
	aB = ab
	aC = ac
	aD = ad
	aE = ae
	aF = af
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	ah = a9
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 9) != 0 {
		goto E
	}
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	A = ah
	R = aB
	S = aC
	T = aD
	U = aE
	V = aF
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 10) != 0 {
		goto H
	}
I:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	ba = A
	bb = R
	bc = S
	bd = T
	be = U
	bf = V
K:
	cs = m.G1
	if cs == 0 {
		goto L
	}
	aG = ba
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 11) != 0 {
		goto N
	}
O:
	cw = m.G1
	if cw == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = bl
	d = bq
	aH = bm
	u = bn
	v = bo
	w = bp
	goto j
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = o
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	e = bx
	goto l
m:
	D = aH
	goto n
o:
	aI = by
	goto p
q:
	bA = m.G1
	aJ = 0
	if base.B2i32(bA == aJ)|base.B2i32(e == aJ) != 0 {
		goto Q
	}
	E = D
R:
	bD = m.G1
	if bD == 0 {
		goto S
	}
	aN = E
	F = u
	ai = v
	q = w
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	ak = aN
	al = ai
V:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
X:
	bJ = m.G1
	if bJ == 0 {
		goto Y
	}
	t = ak
	aQ = al
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	am = d
	H = t
	r = F
	f = aQ
	s = q
ab:
	bO = m.G1
	if bO == 0 {
		goto ac
	}
	ao = am
ad:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto ae
	}
af:
	bR = m.G1
	if bR == 0 {
		goto ag
	}
	aU = ao
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	g = aU
	X = H
aj:
	bU = m.G1
	if bU == 0 {
		goto ak
	}
	aq = X
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	ar = aq
f:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
	Y = ar
	J = r
ap:
	bZ = m.G1
	if bZ == 0 {
		goto aq
	}
	au = Y
ar:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 4) != 0 {
		goto as
	}
at:
	av = au
g:
	b2 = m.G1
	if b2 == 0 {
		goto au
	}
	Z = av
	K = J
av:
	b3 = m.G1
	if b3 == 0 {
		goto aw
	}
	ay = Z
ax:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 5) != 0 {
		goto ay
	}
az:
	az = ay
h:
	b6 = m.G1
	if b6 == 0 {
		goto aA
	}
	aa = az
	L = K
aB:
	b7 = m.G1
	if b7 == 0 {
		goto aC
	}
aD:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
d:
	ca = m.G1
	if ca == 0 {
		goto aF
	}
	a3 = g
aG:
	a4 = a3
	a5 = aa
	a6 = L
	a7 = f
	a8 = s
	goto r
Q:
	m.StepsLeft = b - 1
	bB = Fn4344(m, c, d)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = c
		i = d
		j = D
		k = u
		l = v
		n = w
		o = 0
		goto a
	}
	E = bB
	goto R
S:
	if d == 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	if d&3 != 0 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE&31 != 12 {
		z = d
		N = E
		O = u
		P = v
		Q = w
		goto b
	}
	aK = d + 16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = aL & -2
	aN = aK
	F = aL
	ai = aM
	q = aM
	goto T
U:
	G = ai
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = base.B2i32(G == 17886768)
	if G == 17886768 {
		t = bG
		aQ = G
		goto Z
	}
	aO = G + 52
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aj != 0 {
		G = aj
		goto aH
	}
	ak = aO
	al = aj
	goto V
W:
	m.StepsLeft = b - 1
	Fn2295(m, q, 17886768)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bI = m.G1
	if bI == aP {
		h = c
		i = d
		j = ak
		k = F
		l = al
		n = q
		o = aP
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aR = d + 20
	if F&1 == 0 {
		goto aI
	}
	p = aR
aJ:
	if p == 0 {
		ab = d
		ac = t
		ad = F
		ae = p
		af = q
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x == 10 {
		ab = d
		ac = t
		ad = x
		ae = p
		af = q
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bM != 0 {
		a9 = c
		aB = d
		aC = t
		aD = x
		aE = p
		aF = q
		goto B
	}
	if c == 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	if c&3 != 0 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if bN&31 != 12 {
		A = c
		R = d
		S = t
		T = x
		U = p
		V = q
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aT = aS & -2
	am = aT
	H = aT
	r = x
	f = p
	s = aS
	goto ab
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	p = bL
	goto aJ
ac:
	W = am
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17886768 {
		aU = W
		goto ah
	}
	an = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if an != 0 {
		W = an
		goto aK
	}
	ao = an
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2295(m, H, 17886768)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = c
		i = ao
		j = H
		k = r
		l = f
		n = s
		o = 2
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aV = c + 20
	if s&1 == 0 {
		goto aL
	}
	I = aV
aM:
	if I == 0 {
		ba = c
		bb = I
		bc = H
		bd = r
		be = f
		bf = s
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	g = I
	X = base.B2i32(r == 0)
	goto aj
aL:
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	I = bT
	goto aM
ak:
	if X != 0 {
		ar = X
		goto f
	}
	ap = r & 3
	if ap != 0 {
		ar = ap
		goto f
	}
	aq = ap
	goto al
am:
	m.StepsLeft = b - 1
	Fn2743(m, c, r)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = c
		i = g
		j = aq
		k = r
		l = f
		n = s
		o = 3
		goto a
	}
	goto an
ao:
	aW = 4
	bY = *(*int32)(unsafe.Add(a, uint32(f+aW)))
	*(*int32)(unsafe.Add(a, uint32(g+aW))) = bY
	aX = 8
	as = *(*int32)(unsafe.Add(a, uint32(f+aX)))
	*(*int32)(unsafe.Add(a, uint32(g+aX))) = as
	Y = base.B2i32(as == 0)
	J = as
	goto ap
aq:
	if Y != 0 {
		av = Y
		goto g
	}
	at = J & 3
	if at != 0 {
		av = at
		goto g
	}
	au = at
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2743(m, c, J)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		h = c
		i = g
		j = au
		k = J
		l = f
		n = s
		o = 4
		goto a
	}
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 42949672970
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aY
	aZ = 32
	aw = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	*(*int32)(unsafe.Add(a, uint32(g+aZ))) = aw
	Z = base.B2i32(aw == aY)
	K = aw
	goto av
aw:
	if Z != 0 {
		az = Z
		goto h
	}
	ax = K & 3
	if ax != 0 {
		az = ax
		goto h
	}
	ay = ax
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2743(m, c, K)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = g
		j = ay
		k = K
		l = f
		n = s
		o = 5
		goto a
	}
	goto az
aA:
	a0 = 36
	aA = *(*int32)(unsafe.Add(a, uint32(f+a0)))
	*(*int32)(unsafe.Add(a, uint32(g+a0))) = aA
	aa = base.B2i32(aA == 0)
	L = aA
	goto aB
aC:
	if aa != 0 {
		goto d
	}
	if L&3 != 0 {
		goto d
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2743(m, c, L)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = c
		i = g
		j = aa
		k = L
		l = f
		n = s
		o = 6
		goto a
	}
	goto d
aF:
	a1 = 40
	a2 = f + a1
	cG = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(g+a1))) = cG
	a3 = a2
	goto aG
s:
	m.StepsLeft = b
	return c
t:
	m.StepsLeft = b - 1
	Fn2296(m, z, 16813714)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		h = c
		i = z
		j = N
		k = O
		l = P
		n = Q
		o = 7
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cg = *(*int32)(unsafe.Add(a, _consts[21]))
	ag = cg
	goto x
y:
	m.StepsLeft = b - 1
	Fn2269(m, ag, 16813677, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = ag
		i = ab
		j = ac
		k = ad
		l = ae
		n = af
		o = 8
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cl = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = cl
	goto D
E:
	m.StepsLeft = b - 1
	Fn2269(m, ah, 16784101, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = ah
		i = aB
		j = aC
		k = aD
		l = aE
		n = aF
		o = 9
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn2296(m, A, 16813714)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		h = A
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ct = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = ct
	goto M
N:
	m.StepsLeft = b - 1
	Fn2269(m, aG, 16813702, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = aG
		i = bb
		j = bc
		k = bd
		l = be
		n = bf
		o = 11
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, f, Z, H, am, aO, an, o, k, g, h, i, bG, bH, bI int32
	var bJ, bK, bL, bM, n, bN, bO, aP, ao, aQ, bP, bQ, aa, bR, bS, ap int32
	var aR, bT, aS, bU, bV, ab, bW, aT, bX, aU, aq, aV, bY, bZ, aW, ac int32
	var ad, ae, b0, aX, b1, b2, ar, b3, c, I, aY, J, b4, p, b5, b6 int32
	var aZ, a0, as, K, q, b7, L, a1, at, au, av, b8, a2, b9, ca, a3 int32
	var af, cb, a4, cc, r, N, a5, ag, aw, s, ax, t, cd, a6, ce, cf int32
	var cg, ch, ci, cj, ck, a7, cl, cm, cn, co, cp, cq, cr, a8, cs, ct int32
	var ah, cu, a9, ba, cv, cw, bb, cx, cy, cz, cA, cB, cC, bc, cD, cE int32
	var cF, cG, cH, bd, cI, ai, cJ, be, O, aj, l, bf, P, cK, bg, cL int32
	var cM, bh, cN, ak, cO, bi, cP, cQ, cR, cS, cT, u, cU, cV, cW, cX int32
	var cY, cZ, Q, bj, ay, az, aA, aB, c0, c1, c2, c3, c4, c5, c6, bk int32
	var c7, c8, aC, bl, aD, c9, bm, bn, da, db, bo, dc, dd, de, df, dg int32
	var dh, di, v, dj, dk, dl, bp, dm, aE, dn, R, S, T, U, V, W int32
	var X, Y, do, dp, dq, aF, aG, aH, aI, aJ, aK, aL, aM, dr, ds, aN int32
	var dt, du, dv, al, dw, w, x, y, z, A, B, C, D, E, F, G int32
	var dx, dy, dz, dA, dB, dC, e, dD, dE, dF int32
	j = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	f = l0
	Z = l1
	H = l2
	am = j
	aO = j
	an = j
	o = j
	k = j
	g = j
	h = j
	i = j
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	n = j
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	aa = aO
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	ac = am
	ad = aa
	ae = an
n:
	b0 = m.G1
	aX = 0
	if base.B2i32(b0 == aX)|base.B2i32(n == aX) != 0 {
		goto o
	}
	ar = H
p:
	b3 = m.G1
	if b3 == 0 {
		al = ar
		goto b
	}
	c = ar
	I = ac
	aY = ad
	J = ae
q:
	b4 = m.G1
	if b4 != 0 {
		goto r
	}
	p = base.B2i32(c == 0)
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	as = I
	K = p
	q = o
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	au = as
	av = J
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	a3 = au
	af = av
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ag = a3
	aw = K
	s = af
	ax = q
	t = k
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ai = h
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	be = ag
	O = g
	aj = i
G:
	l = be
	bf = aw
	P = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto I
	}
	ak = bf
J:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
	aE = ak
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	R = l
	S = aE
	T = s
	U = P
	V = t
	W = O
	X = ai
	Y = aj
c:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	aF = R
	aG = S
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
d:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aN = f
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(n == 5) != 0 {
		goto S
	}
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	al = c
b:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 44
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bv
	Z = bF
	H = bw
	am = bx
	aO = by
	an = bz
	o = bA
	k = bB
	g = bC
	h = bE
	i = bD
	goto h
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = G
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 44
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto j
k:
	bO = m.G0
	aP = 16
	ao = bO - aP
	m.G0 = ao
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn6862(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + aP
	aa = base.B2i32(bQ != 0)
	goto l
m:
	if aa != 0 {
		c = H
		I = am
		aY = aa
		J = an
		goto q
	}
	bS = m.G0
	ap = bS - 16
	m.G0 = ap
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aR
	bT = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	aS = Fn6879(m, bT)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto W
	}
	ab = 0
X:
	m.G0 = ap + 16
	if ab&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bW = Fn6218(m, ab)
	a = m.M
	b = m.StepsLeft
	aT = bW
Z:
	bX = m.G0
	aU = 16
	aq = bX - aU
	m.G0 = aq
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	bZ = Fn6861(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + aU
	if 0 < f {
		goto aa
	}
	aW = 1431
ab:
	ac = aT
	ad = aW
	ae = bZ
	goto n
W:
	bU = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	ab = bV
	goto X
Y:
	aT = ab<<8 | 14
	goto Z
aa:
	aW = 1430
	goto ab
o:
	m.StepsLeft = b - 1
	b1 = Fn2118(m, H, ac, f, Z, ad, ae)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		w = f
		x = H
		y = ac
		z = ad
		A = ae
		B = o
		C = k
		D = g
		E = h
		F = i
		G = 0
		goto a
	}
	ar = b1
	goto p
r:
	p = aY
	goto s
t:
	if p != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	if c&3 != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 12 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	as = a0
	K = a0
	q = aZ
	goto u
v:
	L = as
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.B2i32(L == 17887508)
	if L == 17887508 {
		a3 = L
		af = a1
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if at != 0 {
		L = at
		goto ac
	}
	au = at
	av = a1
	goto w
x:
	m.StepsLeft = b - 1
	Fn2295(m, K, 17887508)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	b9 = m.G1
	if b9 == a2 {
		w = f
		x = c
		y = au
		z = K
		A = av
		B = q
		C = k
		D = g
		E = h
		F = i
		G = a2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = c + 20
	if q&1 == 0 {
		goto ad
	}
	r = a4
ae:
	if r == 0 {
		aF = r
		aG = K
		aH = af
		aI = q
		aJ = k
		aK = g
		aL = h
		aM = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(N == 10)
	if N == 10 {
		aF = r
		aG = a5
		aH = af
		aI = q
		aJ = N
		aK = g
		aL = h
		aM = i
		goto d
	}
	ag = r
	aw = a5
	s = N + 12
	ax = 0
	t = N
	goto C
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(a4)))
	r = cc
	goto ae
D:
	a6 = 0
	ce = m.G1
	if ce == 2 {
		goto af
	}
	a7 = a6
ag:
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	a8 = a6
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	ah = a7
ak:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(a8 == a9) != 0 {
		goto al
	}
	bb = ah
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		w = f
		x = c
		y = ag
		z = aw
		A = s
		B = ax
		C = t
		D = g
		E = h
		F = i
		G = 2
		goto a
	}
	ai = bd
	goto E
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a7 = ck
	goto ag
ao:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ba
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + bc
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + bc
	bd = 0
	goto e
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = cr
	goto ai
aj:
	ct = *(*int32)(unsafe.Add(a, _consts[27]))
	ah = ct
	goto ak
al:
	ba = 0
	m.StepsLeft = b - 1
	cv = Fn4690(m, ah, ba)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ao
	}
	bb = cv
	goto am
an:
	bd = bb
	goto e
F:
	be = 0
	O = ag + 4
	aj = t + 20
	goto G
I:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if bg&8192 == 0 {
		goto ap
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(l) {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	bh = s
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(bh+P)))
	ak = cN
	goto J
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL <= l {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = cM
	goto aq
K:
	bi = 0
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	Q = ai
	bj = bi
	ay = ak
	az = f
	aA = Z
	aB = 3169
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	bk = bi
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	aD = bj
aw:
	c9 = m.G1
	bm = 0
	if base.B2i32(c9 == bm)|base.B2i32(bk == bm) != 0 {
		goto ax
	}
	bo = Q
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
		w = f
		x = c
		y = l
		z = ak
		A = s
		B = P
		C = t
		D = O
		E = ai
		F = aj
		G = 3
		goto a
	}
	aE = bp
	goto L
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Q = cY
	bj = cZ
	ay = cU
	az = cW
	aA = cX
	aB = cV
	goto as
aA:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bp = 0
	goto f
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bk = c6
	goto au
av:
	c8 = m.G0
	aC = c8 - 16
	m.G0 = aC
	if Q != 2 {
		goto aB
	}
aC:
	aD = aC
	goto aw
aB:
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl+80))) = Q
	goto aC
ax:
	bn = 0
	m.StepsLeft = b - 1
	da = Fn6923(m, ay, aB, az, aA, bn)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aA
	}
	bo = da
	goto ay
az:
	m.G0 = aD + 16
	bp = bo
	goto f
M:
	l = l + 1
	bf = aE
	P = P + 4
	goto H
N:
	m.StepsLeft = b - 1
	Fn2296(m, c, 16831056)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		w = f
		x = c
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		G = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ds = *(*int32)(unsafe.Add(a, _consts[21]))
	aN = ds
	goto R
S:
	m.StepsLeft = b - 1
	Fn2269(m, aN, 16831024, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = aN
		x = c
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = aK
		E = aL
		F = aM
		G = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b
	return al
}
func Fn2412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, D, p, aA, aB int32
	var aC, bF, bG, bH, bI, bJ, bK, bL, f, bM, bN, v, aD, s, c, d int32
	var bO, aE, bP, bQ, E, bR, aF, bS, bT, F, bU, G, bV, bW, bX, bY int32
	var bZ, H, b0, b1, b2, b3, ab, I, J, aG, b4, b5, b6, b7, b8, b9 int32
	var ca, ac, cb, cc, aH, w, cd, aI, ce, cf, ad, cg, ae, ch, af, ci int32
	var cj, aJ, ck, aK, aL, cl, cm, cn, co, cp, cq, K, cr, cs, ct, aM int32
	var aN, cu, ag, cv, L, cw, cx, cy, aO, e, cz, aP, N, t, cA, aQ int32
	var cB, cC, aR, O, ah, cD, cE, aS, cF, cG, ai, P, cH, aT, x, aU int32
	var aV, o, cI, aW, aX, cJ, cK, Q, cL, cM, cN, R, cO, aj, y, aY int32
	var aZ, g, ak, cP, al, cQ, a0, cR, cS, S, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, c0, T, am, c1, c2, c3, c4, c5, c6, c7, c8, a2, c9, da int32
	var a3, db, dc, dd, de, df, dg, dh, a4, di, dj, dk, a5, dl, z, dm int32
	var a6, a7, a8, a9, dn, do, ba, q, U, dp, bb, bc, bd, A, r, dq int32
	var V, dr, be, bf, bg, an, ao, ds, dt, du, bh, W, bi, dv, dw, X int32
	var dx, dy, dz, dA, dB, dC, ap, dD, dE, dF, Y, aq, ar, dG, dH, dI int32
	var dJ, dK, dL, dM, as, dN, bj, dO, dP, dQ, bk, dR, dS, bl, dT, dU int32
	var dV, dW, dX, dY, at, dZ, d0, d1, d2, au, bm, bn, d3, bo, av, aw int32
	var d4, d5, Z, d6, d7, d8, bp, ax, ay, d9, ea, aa, eb, ec, ed, bq int32
	var br, bs, bt, bu, ee, ef, az, eg, eh, ei, h, i, j, k, l, n int32
	var ej, ek, el, em, en, eo, B, ep, eq, er int32
	_ = dQ
	C = 0
	bv = m.G1
	if bv == 2 {
		goto n
	}
	D = l0
	p = l1
	aA = C
	aB = C
	aC = C
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	f = C
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	s = aA
	c = aB
	d = aC
s:
	bO = m.G1
	aE = 0
	if base.B2i32(bO == aE)|base.B2i32(f == aE) != 0 {
		goto t
	}
	E = D
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	F = E
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	ag = F
y:
	cv = m.G1
	if cv == 0 {
		e = ag
		goto z
	}
	L = ag
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aO = L
C:
	e = aO
z:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	N = p
	t = s
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	Q = N
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	R = Q
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	aY = R
	aZ = t
K:
	g = aY
	ak = aZ
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto M
	}
	al = ak
N:
	cQ = m.G1
	if cQ == 0 {
		goto O
	}
	S = al
P:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	z = g
R:
	dm = m.G1
	if dm == 0 {
		goto S
	}
	a7 = S
T:
	a8 = z
	a9 = a7
U:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	ba = a8
W:
	q = ba
	U = a9
c:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	bc = q
	bd = U
Y:
	A = bc
	r = bd
b:
	dq = m.G1
	if dq != 0 {
		goto Z
	}
	V = base.B2i32(e == 0)
aa:
	dr = m.G1
	if dr == 0 {
		goto ab
	}
	ao = V
ac:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
	bh = e
ae:
	W = bh
	bi = ao
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	X = bi
ah:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	au = W
	bm = X
	bn = r
ak:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	bo = au
	av = bm
	aw = bn
am:
	d4 = m.G1
	if d4 == 0 {
		goto an
	}
	Z = bo
ao:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
aq:
	d8 = m.G1
	if d8 == 0 {
		goto ar
	}
	bp = Z
	ax = av
	ay = aw
as:
	d9 = m.G1
	if d9 == 0 {
		goto at
	}
	aa = bp
au:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 8) != 0 {
		goto av
	}
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	bq = aa
	br = ax
	bs = ay
	bt = c
	bu = d
ay:
	ee = m.G1
	if ee == 0 {
		goto az
	}
	az = bq
aA:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 20
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	D = bA
	p = bE
	aA = bB
	aB = bC
	aC = bD
	goto o
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = n
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 20
	m.StepsLeft = b
	return 0
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto q
r:
	bN = m.G0
	v = bN - 16
	m.G0 = v
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 10
	s = v + 8
	c = v
	d = aD
	goto s
t:
	m.StepsLeft = b - 1
	bP = Fn2413(m, D, p, s)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = D
		i = p
		j = s
		k = c
		l = d
		n = 0
		goto a
	}
	E = bP
	goto u
v:
	if E != 0 {
		L = E
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = base.B2i32(aF != 10)
	if aF != 10 {
		bo = bS
		av = p
		aw = s
		goto am
	}
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	F = bT
	goto w
x:
	G = 0
	bV = m.G1
	if bV == 2 {
		goto aE
	}
	ab = F
	I = G
	J = G
	aG = G
aF:
	b4 = m.G1
	if b4 == 2 {
		goto aG
	}
	ac = G
aH:
	cb = m.G1
	if cb == 0 {
		goto aI
	}
	w = aG
aJ:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(ac == aI) != 0 {
		goto aK
	}
	ad = I
aL:
	cg = m.G1
	if cg == 0 {
		goto aM
	}
	ae = ad
aN:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ac == 1) != 0 {
		goto aO
	}
	aJ = J
aP:
	ck = m.G1
	if ck == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cu = m.G1
	if cu == aN {
		h = F
		i = p
		j = s
		k = c
		l = d
		n = aN
		goto a
	}
	ag = aM
	goto y
aE:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = b0
	I = b3
	J = b1
	aG = b2
	goto aF
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = w
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aM = 0
	goto f
aG:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ac = ca
	goto aH
aI:
	cc = m.G0
	aH = cc - 16
	m.G0 = aH
	w = aH
	goto aJ
aK:
	m.StepsLeft = b - 1
	ce = Fn5817(m, I, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aK = I
		aL = 0
		goto g
	}
	ad = ce
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ad
	ae = w + 12
	goto aN
aO:
	af = 1
	m.StepsLeft = b - 1
	ci = Fn4361(m, af, ae, ab)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == af {
		aK = ae
		aL = af
		goto g
	}
	aJ = ci
	goto aP
aQ:
	m.G0 = w + 16
	aM = aJ
	goto f
B:
	m.StepsLeft = b - 1
	cx = Fn2414(m, L, p)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = L
		i = p
		j = s
		k = c
		l = d
		n = 2
		goto a
	}
	aO = cx
	goto C
D:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = aP - 2
	t = aP
	goto E
F:
	switch N {
	case 0:
		A = N
		r = t
		goto b
	default:
	case 8:
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = cK
	goto G
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aR = cB + cC<<2
	if uint32(aQ) < uint32(aR) {
		goto aS
	}
aT:
	x = 0
d:
	if x != 0 {
		goto aU
	}
	aU = d + 76
aV:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == e {
		goto aW
	}
	o = aV
aX:
	cI = base.B2i32(o == 0)
	if o == 0 {
		q = o
		U = cI
		goto c
	}
	aW = o & 3
	if aW != 0 {
		q = o
		U = aW
		goto c
	}
	aX = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if cJ&31 != 26 {
		q = o
		U = aX
		goto c
	}
	A = o
	r = aX
	goto b
aS:
	O = aQ
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cD&128 != 0 {
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aS = 4
	cF = *(*int32)(unsafe.Add(a, uint32(cE+aS)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+84))))
	switch cG&31 - aS {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
e:
	aT = O + 28
	if uint32(aT) < uint32(aR) {
		O = aT
		goto aY
	}
	goto aT
a0:
	ai = ah - 12
	P = *(*int32)(unsafe.Add(a, uint32(ai)))
	if P == 0 {
		goto h
	}
	if P&3 != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if cH&31 == 26 {
		goto e
	}
	x = ai
	goto d
aZ:
	x = ah - 12
	goto d
h:
	if P&1 == 0 {
		x = ai
		goto d
	}
	goto e
aU:
	aU = x
	goto aV
aW:
	o = 2
	goto aX
H:
	m.StepsLeft = b - 1
	cM = Fn4349(m, t, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = e
		i = Q
		j = t
		k = c
		l = d
		n = 3
		goto a
	}
	R = cM
	goto I
J:
	if R == 0 {
		bp = e
		ax = R
		ay = t
		goto as
	}
	aj = 2
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == e {
		A = y
		r = aj
		goto b
	}
	if y == 2 {
		A = y
		r = aj
		goto b
	}
	aY = y
	aZ = aj
	goto K
M:
	if e == g {
		bq = e
		br = g
		bs = ak
		bt = c
		bu = d
		goto ay
	}
	al = base.B2i32(g == 0)
	goto N
O:
	if al != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	cR = base.B2i32(a0&31 == 26)
	if a0&31 == 26 {
		a8 = g
		a9 = cR
		goto U
	}
i:
	cS = *(*int32)(unsafe.Add(a, _consts[30]))
	S = cS
	goto P
Q:
	cU = m.G1
	if cU == 2 {
		goto a1
	}
	T = g
	am = S
a2:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto a3
	}
	a2 = 0
a4:
	if base.B2i32(c1 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a5
	}
	a3 = T
a6:
	db = m.G1
	if db == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		h = e
		i = g
		j = S
		k = c
		l = d
		n = 4
		goto a
	}
	z = a5
	goto R
a1:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	T = cZ
	am = c0
	goto a2
a8:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = T
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a5 = 0
	goto j
a3:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a2 = c8
	goto a4
a5:
	m.StepsLeft = b - 1
	c9 = Fn6759(m, T, am, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto a8
	}
	a3 = c9
	goto a6
a7:
	a5 = a3
	goto j
S:
	a6 = base.B2i32(z != 2)
	if z != 2 {
		g = z
		ak = a6
		goto L
	}
	a7 = a6
	goto T
V:
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = do
	goto W
X:
	bb = base.B2i32(q == 10)
	if q == 10 {
		au = e
		bm = bb
		bn = q
		goto ak
	}
	bc = bb
	bd = q
	goto Y
Z:
	V = A
	goto aa
ab:
	if V != 0 {
		an = V
		goto k
	}
	be = e & 3
	if be != 0 {
		an = be
		goto k
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bg = base.B2i32(bf&8 == 0)
	if bf&8 == 0 {
		W = e
		bi = bg
		goto af
	}
	an = bg
k:
	ao = an
	goto ac
ad:
	m.StepsLeft = b - 1
	dt = Fn4341(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		h = e
		i = ao
		j = r
		k = c
		l = d
		n = 5
		goto a
	}
	bh = dt
	goto ae
ag:
	dw = *(*int32)(unsafe.Add(a, _consts[30]))
	X = dw
	goto ah
ai:
	dy = m.G1
	if dy == 2 {
		goto a9
	}
	Y = W
	aq = X
	ar = r
ba:
	dG = m.G1
	if dG == 2 {
		goto bb
	}
	as = 0
bc:
	dN = m.G1
	bj = 0
	if base.B2i32(dN == bj)|base.B2i32(as == bj) != 0 {
		goto bd
	}
be:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(as == 1) != 0 {
		goto bf
	}
bg:
	dS = m.G1
	if dS == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d2 = m.G1
	if d2 == 1 {
		h = W
		i = X
		j = r
		k = c
		l = d
		n = 6
		goto a
	}
	goto aj
a9:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 12
	dC = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Y = dD
	aq = dE
	ar = dF
	goto ba
m:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bl
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(at))) = Y
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ar
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto l
bb:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	as = dM
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6772(m, Y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bl = 0
		goto m
	}
	goto be
bf:
	m.StepsLeft = b - 1
	dQ = Fn6775(m, Y, aq, ar)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dR = m.G1
	if dR == bk {
		bl = bk
		goto m
	}
	goto bg
al:
	m.G0 = c + 16
	m.StepsLeft = b
	return au
an:
	d5 = *(*int32)(unsafe.Add(a, _consts[21]))
	Z = d5
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16796789, 0)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = Z
		i = av
		j = aw
		k = c
		l = d
		n = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ea = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = ea
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16876564, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		h = aa
		i = ax
		j = ay
		k = c
		l = d
		n = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ef = *(*int32)(unsafe.Add(a, _consts[21]))
	az = ef
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2269(m, az, 16802911, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		h = az
		i = br
		j = bs
		k = bt
		l = bu
		n = 9
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2485(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cy, cz, cA, cB, cC, A, cD, cE, cF, cG, cH, cI, cJ, c, bp int32
	var Y, u, bq, v, w, cK, cL, cM, cN, cO, cP, cQ, f, cR, cS, br int32
	var Z, d, cT, bs, aA, aB, I, aa, cU, bt, aC, cV, bu, cW, cX, ab int32
	var cY, cZ, c0, c1, c2, ac, c3, c4, c5, c6, x, F, J, bv, c7, c8 int32
	var c9, da, db, dc, dd, aD, de, G, df, dg, bw, bx, by, ad, ae, dh int32
	var aE, bz, di, bA, dj, dk, dl, bB, dm, bC, af, ag, dn, do, aF, dp int32
	var bD, dq, dr, bE, bF, bG, bH, ds, dt, du, dv, dw, dx, ah, dy, dz int32
	var dA, bI, bJ, dB, q, dC, bK, dD, dE, bL, aG, bM, dF, bN, aH, aI int32
	var aJ, g, h, aK, s, dG, dH, aL, ai, dI, dJ, dK, bO, dL, aM, bP int32
	var aN, bQ, aj, aO, ak, aP, dM, dN, dO, H, K, L, N, O, P, dP int32
	var dQ, dR, aQ, aR, aS, aT, aU, aV, dS, bR, dT, dU, dV, dW, dX, dY int32
	var dZ, bS, d0, d1, d2, d3, d4, d5, d6, bT, d7, d8, aW, d9, bU, bV int32
	var ea, eb, ec, ed, ee, ef, eg, bW, eh, ei, ej, ek, el, em, en, aX int32
	var al, Q, am, aY, aZ, eo, an, ep, a0, R, eq, a1, bX, er, es, a2 int32
	var bY, et, eu, a3, bZ, ev, ew, b0, ao, ex, a4, a5, ap, a6, ey, ez int32
	var eA, t, e, y, S, T, U, eB, b1, b2, eC, a7, b3, eD, b4, eE int32
	var eF, b5, eG, eH, eI, b6, a8, b7, eJ, b8, b9, V, eK, ca, aq, r int32
	var B, C, eL, ar, eM, a9, ba, eN, eO, W, eP, eQ, as, eR, cb, cc int32
	var eS, bb, eT, eU, eV, eW, eX, bc, eY, eZ, e0, X, cd, ce, e1, e2 int32
	var e3, e4, e5, e6, e7, cf, e8, cg, e9, at, au, fa, ch, bd, fb, fc int32
	var D, fd, be, ci, fe, cj, ck, ff, fg, fh, fi, fj, fk, bf, fl, fm int32
	var fn, cl, fo, cm, cn, bg, fp, bh, bi, bj, fq, fr, av, fs, ft, fu int32
	var bk, co, aw, fv, fw, ax, ay, fx, fy, fz, cp, cq, cr, fA, fB, bl int32
	var fC, fD, fE, fF, fG, fH, cs, fI, fJ, az, bm, fK, fL, fM, fN, fO int32
	var fP, fQ, bn, fR, ct, fS, fT, bo, fU, cu, fV, fW, cv, cw, fX, fY int32
	var fZ, f0, f1, f2, cx, f3, f4, f5, f6, f7, i, j, k, l, n, o int32
	var p, f8, f9, ga, gb, gc, gd, E, ge, gf, gg int32
	z = 0
	cy = m.G1
	if cy == 2 {
		goto l
	}
	c = l0
	bp = z
	Y = z
	u = z
	bq = z
	v = z
	w = z
m:
	cK = m.G1
	if cK == 2 {
		goto n
	}
	f = z
o:
	cR = m.G1
	if cR == 0 {
		goto p
	}
	Z = bp
	d = bq
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	I = Z
	aa = Y
s:
	cU = m.G1
	if I != 0 {
		goto t
	}
	bt = 1
u:
	aC = 0
	cV = m.G1
	if base.B2i32(cV == aC)|base.B2i32(f == aC) != 0 {
		goto v
	}
	bu = aC
w:
	if bu != 0 {
		goto x
	}
y:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	q = aa
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	g = I
	h = u
	aK = v
	s = w
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	ai = aK
E:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dK = m.G1
	if dK == 0 {
		t = c
		e = g
		y = q
		S = h
		T = ai
		U = s
		goto b
	}
	bO = ai
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	aj = c
	aO = q
	ak = h
	aP = bO
J:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	dO = m.G1
	if dO == 0 {
		goto M
	}
	H = aj
	K = g
	L = aO
	N = ak
	O = aP
	P = s
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	aQ = H
	aR = K
	aS = L
	aT = N
	aU = O
	aV = P
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	en = m.G1
	if en == 0 {
		goto T
	}
	aX = aQ
	al = aR
	Q = aS
	am = aT
	aY = aU
	aZ = aV
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	ap = aX
	a6 = Q
W:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	eA = m.G1
	if eA == 0 {
		goto Z
	}
	t = ap
	e = al
	y = a6
	S = am
	T = aY
	U = aZ
b:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aq = y
	r = S
	B = T
	C = U
ab:
	eL = m.G1
	if eL == 0 {
		goto ac
	}
	ar = aq
ad:
	eM = m.G1
	if eM == 0 {
		goto ae
	}
	ba = ar
af:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	W = ba
e:
	eP = m.G1
	if eP == 0 {
		goto ai
	}
	as = t
aj:
	eR = m.G1
	if eR|as == 0 {
		goto ak
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 8) != 0 {
		goto al
	}
	cm = e
am:
	cn = as
	bg = cm
an:
	fp = m.G1
	if fp == 0 {
		goto ao
	}
	bh = cn
	bi = bg
	bj = W
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	av = bh
ar:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(f == 9) != 0 {
		goto as
	}
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bk = av
	co = bi
	aw = bj
av:
	fv = m.G1
	if fv == 0 {
		goto aw
	}
	ax = bk
	ay = co
ax:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto ay
	}
az:
	fz = m.G1
	if fz == 0 {
		goto aA
	}
	cp = ax
	cq = ay
	cr = aw
aB:
	fA = m.G1
	if fA == 0 {
		goto aC
	}
	bl = cp
aD:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 11) != 0 {
		goto aE
	}
aF:
	f7 = m.G1
	if f7 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 28
	cC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	cE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = cD
	bp = cI
	Y = cJ
	u = cE
	bq = cF
	v = cG
	w = cH
	goto m
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = p
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 28
	m.StepsLeft = b
	return 0
n:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	f = cQ
	goto o
p:
	cS = m.G0
	br = cS + -64
	m.G0 = br
	Z = base.B2i32(c == 0)
	d = br
	goto q
r:
	if Z != 0 {
		H = c
		K = Z
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	bs = c & 3
	if bs != 0 {
		H = c
		K = bs
		L = Y
		N = u
		O = v
		P = w
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = aA & 2048
	if aB != 0 {
		H = c
		K = aA
		L = aB
		N = u
		O = v
		P = w
		goto c
	}
	I = base.B2i32(aA&16415 != 16389)
	aa = aB
	goto s
t:
	bt = cU
	goto u
v:
	bu = bt
	goto w
x:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = 0
		goto a
	}
	goto y
z:
	ab = 0
	cY = m.G1
	if cY == 2 {
		goto aH
	}
	x = c
	F = 17888592
	J = ab
	bv = ab
aI:
	c7 = m.G1
	if c7 == 2 {
		goto aJ
	}
	aD = ab
aK:
	de = m.G1
	if de != 0 {
		goto aL
	}
	G = base.B2i32(x == 0)
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	by = ab
	ad = J
	ae = G
aO:
	dh = m.G1
	if dh == 0 {
		goto aP
	}
aQ:
	di = m.G1
	bA = 0
	if base.B2i32(di == bA)|base.B2i32(aD == bA) != 0 {
		goto aR
	}
aS:
	dk = m.G1
	if dk == 0 {
		goto aT
	}
aU:
	dl = m.G1
	if dl == 0 {
		goto aV
	}
	af = ad
	ag = ae
d:
	dn = m.G1
	if dn == 0 {
		goto aW
	}
	aF = F
aX:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aD == 1) != 0 {
		goto aY
	}
aZ:
	dr = m.G1
	if dr == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = 1
	dB = m.G1
	if dB == bJ {
		i = c
		j = I
		k = aa
		l = u
		n = v
		o = w
		p = bJ
		goto a
	}
	q = bI
	goto A
aH:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	x = c3
	F = c4
	J = c6
	bv = c5
	goto aI
g:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bH
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bF
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	bI = 0
	goto f
aJ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aD = dd
	goto aK
aL:
	G = bv
	goto aM
aN:
	if G != 0 {
		af = J
		ag = G
		goto d
	}
	if x&3 != 0 {
		af = J
		ag = G
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if dg&31 != 12 {
		af = J
		ag = G
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x+16)))
	bx = bw & -2
	by = bx
	ad = bw
	ae = bx
	goto aO
aP:
	aE = by
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == aE {
		goto aU
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if bz != 0 {
		aE = bz
		goto a1
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2295(m, ae, F)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		bE = F
		bF = ad
		bG = ae
		bH = 0
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bB = x + 20
	if ad&1 != 0 {
		goto a2
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dm
a3:
	bI = bC
	goto f
a2:
	bC = bB
	goto a3
aW:
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	aF = do
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2296(m, x, aF)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dq = m.G1
	if dq == bD {
		bE = aF
		bF = af
		bG = ag
		bH = bD
		goto g
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	dD = base.B2i32(bK == 0)
	if bK == 0 {
		aQ = c
		aR = dD
		aS = q
		aT = u
		aU = v
		aV = w
		goto Q
	}
	dE = m.G0
	bL = 16
	aG = dE - bL
	m.G0 = aG
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bM
	dF = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	m.G0 = aG + bL
	aH = q + 8
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		goto a4
	}
	aJ = bN
a5:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	g = aI
	h = bN
	aK = aH
	s = aJ
	goto C
a4:
	aJ = aI
	goto a5
D:
	if g != 0 {
		bO = aK
		goto H
	}
	dH = base.B2i32(h == 0)
	if h == 0 {
		t = c
		e = g
		y = q
		S = h
		T = dH
		U = s
		goto b
	}
	aL = h & 3
	if aL != 0 {
		t = c
		e = g
		y = q
		S = h
		T = aL
		U = s
		goto b
	}
	ai = aL
	goto E
F:
	m.StepsLeft = b - 1
	Fn2743(m, c, h)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = c
		j = g
		k = q
		l = h
		n = ai
		o = s
		p = 2
		goto a
	}
	goto G
I:
	aM = base.B2i32(g == h)
	if g == h {
		t = c
		e = g
		y = q
		S = h
		T = aM
		U = s
		goto b
	}
	bP = q + 16
	aN = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[11]))
	if aN != 0 {
		aX = c
		al = g
		Q = aN
		am = bQ
		aY = aM
		aZ = s
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = d + 32
	aO = aN
	ak = bQ
	aP = aM
	goto J
K:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16955981, aj)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aj
		j = g
		k = aO
		l = ak
		n = aP
		o = s
		p = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2379(m, H)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = K
		k = L
		l = N
		n = O
		o = P
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bR = 0
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	bS = bR
a7:
	d0 = m.G1
	if d0 == 2 {
		goto a8
	}
	bT = bR
a9:
	d7 = m.G1
	if d7 == 0 {
		goto ba
	}
	aW = bS
bb:
	d9 = m.G1
	bU = 0
	if base.B2i32(d9 == bU)|base.B2i32(bT == bU) != 0 {
		goto bc
	}
bd:
	eb = m.G1
	if eb == 0 {
		goto be
	}
bf:
	em = m.G1
	if em == 1 {
		i = aQ
		j = aR
		k = aS
		l = aT
		n = aU
		o = aV
		p = 5
		goto a
	}
	goto S
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bS = dZ
	goto a7
bg:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bV
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bW
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aW
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bW
	goto bf
a8:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bT = d6
	goto a9
ba:
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = d8
	goto bb
bc:
	bV = 0
	m.StepsLeft = b - 1
	Fn2269(m, aW, 16778446, bV)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	an = 0
	ep = m.G0
	a0 = ep - 16
	if 174 < uint32(Q) {
		goto bh
	}
	R = Q
bi:
	if R == 0 {
		a4 = an
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(eq) <= uint32(R) {
		a4 = an
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	bX = a1 + 20
	er = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if er&1 == 0 {
		goto bj
	}
	a2 = bX
bk:
	bY = int32(uint32(R) >> 9)
	et = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(et) <= uint32(bY) {
		ao = an
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(eu+bY<<2)))
	if a3 == 0 {
		ao = an
		goto i
	}
	bZ = a3 + 20
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if ev&1 != 0 {
		goto bl
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = ew
bm:
	ao = b0 + R&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a0 + 12
	if ao == 0 {
		goto bn
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	a4 = ex
h:
	a5 = a4
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	ap = d + 48
	a6 = a5
	goto W
bh:
	R = int32(uint32(Q) >> 4)
	goto bi
bj:
	es = *(*int32)(unsafe.Add(a, uint32(bX)))
	a2 = es
	goto bk
bl:
	b0 = bZ
	goto bm
bn:
	a5 = 0
	goto bo
X:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16956129, ap)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = ap
		j = al
		k = a6
		l = am
		n = aY
		o = aZ
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b1 = 16
	b2 = y + b1
	eC = m.G0
	a7 = eC - b1
	m.G0 = a7
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b3
	eD = *(*int32)(unsafe.Add(a, uint32(b3+8)))
	m.StepsLeft = b - 1
	b4 = Fn6879(m, eD)
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto bp
	}
	b5 = 0
bq:
	m.G0 = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(b2))) = b5
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G0
	b6 = 16
	a8 = eI - b6
	m.G0 = a8
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = b7
	eJ = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	m.G0 = a8 + b6
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b9 = y + 8
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	eK = base.B2i32(b8 == V)
	if b8 == V {
		goto br
	}
	ca = V
bs:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	aq = V
	r = eH
	B = base.B2i32(V == 0)
	C = eK
	goto ab
bp:
	eE = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+32)))
	b5 = eF
	goto bq
br:
	ca = e
	goto bs
ac:
	if B != 0 {
		bh = t
		bi = e
		bj = aq
		goto ap
	}
	if C == 0 {
		bk = t
		co = e
		aw = aq
		goto av
	}
	ar = base.B2i32(e == 0)
	goto ad
ae:
	if ar != 0 {
		W = ar
		goto e
	}
	a9 = e & 3
	if a9 != 0 {
		W = a9
		goto e
	}
	ba = a9
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2743(m, t, e)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = t
		j = e
		k = ba
		l = r
		n = B
		o = C
		p = 7
		goto a
	}
	goto ah
ai:
	eQ = base.B2i32(r == -1)
	if r == -1 {
		cp = eQ
		cq = e
		cr = W
		goto aB
	}
	as = base.B2i32(r+1073741824 < 0)
	goto aj
ak:
	cb = 1
	cc = r << (uint(cb) % 32)
	cn = cc
	bg = cc | cb
	goto an
al:
	bb = 0
	eT = m.G1
	if eT == 2 {
		goto bt
	}
	X = r
	cd = bb
	ce = bb
bu:
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	cf = bb
bw:
	e8 = m.G1
	if e8 == 0 {
		goto bx
	}
	at = cd
	au = ce
by:
	fa = m.G1
	ch = 0
	if base.B2i32(fa == ch)|base.B2i32(cf == ch) != 0 {
		goto bz
	}
	D = at
bA:
	fd = m.G1
	if fd == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fo = m.G1
	if fo == 1 {
		i = as
		j = e
		k = W
		l = r
		n = B
		o = C
		p = 8
		goto a
	}
	cm = cl
	goto am
bt:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(bc)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	X = eY
	cd = eZ
	ce = e0
	goto bu
bC:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = au
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	cl = 0
	goto j
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cf = e7
	goto bw
bx:
	cg = X >> 31
	e9 = *(*int32)(unsafe.Add(a, _consts[33]))
	at = e9
	au = cg ^ X - cg
	goto by
bz:
	bd = 1
	m.StepsLeft = b - 1
	fb = Fn1529(m, at, bd, bd)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == bd {
		goto bC
	}
	D = fb
	goto bA
bB:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if be&16384 != 0 {
		goto bD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = au
	cj = be
	ck = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = ck
	if X < 0 {
		goto bF
	}
bG:
	cl = D
	goto j
bD:
	ci = be&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = ci
	cj = ci
	ck = au
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(D))) = cj & -8193
	goto bG
ao:
	m.G0 = d - -64
	m.StepsLeft = b
	return bg
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	fr = *(*int32)(unsafe.Add(a, _consts[11]))
	av = fr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16854915, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		i = av
		j = bi
		k = bj
		l = r
		n = B
		o = C
		p = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	fw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = fw
	ay = d + 16
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16956013, ay)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = ax
		j = ay
		k = aw
		l = r
		n = B
		o = C
		p = 10
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	fB = *(*int32)(unsafe.Add(a, _consts[34]))
	bl = fB
	goto aD
aE:
	fD = m.G1
	if fD == 2 {
		goto bH
	}
	az = bl
	bm = 16874751
bI:
	fK = m.G1
	if fK == 2 {
		goto bJ
	}
	bn = 0
bK:
	fR = m.G1
	ct = 0
	if base.B2i32(fR == ct)|base.B2i32(bn == ct) != 0 {
		goto bL
	}
	bo = az
bM:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(bn == 1) != 0 {
		goto bN
	}
bO:
	fW = m.G1
	if fW == 0 {
		goto bP
	}
bQ:
	f6 = m.G1
	if f6 == 1 {
		i = bl
		j = cq
		k = cr
		l = r
		n = B
		o = C
		p = 11
		goto a
	}
	goto aF
bH:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(cs)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	az = fI
	bm = fJ
	goto bI
k:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = cw
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cv
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bm
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 8
	goto bQ
bJ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	bn = fQ
	goto bK
bL:
	m.StepsLeft = b - 1
	fS = Fn2368(m, az, bm)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cv = az
		cw = 0
		goto k
	}
	bo = fS
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2398(m, bo)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fV = m.G1
	if fV == cu {
		cv = bo
		cw = cu
		goto k
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cT, cU, cV, cW, cX, d, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, I, ab, ac, bw, bx, aQ, ad, aR, aS, ae, af, c9, da, db int32
	var dc, dd, de, df, n, dg, dh, by, J, c, di, bz, K, dj, dk, dl int32
	var dm, dn, do, dp, o, dq, dr, ds, dt, du, dv, dw, dx, bA, dy, dz int32
	var bB, aT, dA, aU, bC, aV, aW, dB, bD, dC, bE, L, dD, dE, dF, dG int32
	var dH, bF, dI, dJ, dK, dL, dM, aX, dN, e, dO, aY, dP, bG, dQ, ag int32
	var aZ, ah, dR, a0, dS, dT, dU, dV, dW, N, dX, dY, dZ, d0, O, ai int32
	var a1, bH, d1, d2, d3, d4, d5, d6, d7, bI, d8, d9, s, p, ea, bJ int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, P, em, en, eo, bK int32
	var bL, ep, bM, eq, Q, er, bN, bO, bP, bQ, aj, ak, al, bR, bS, bT int32
	var q, t, R, h, S, f, bU, r, bV, es, bW, l, am, et, bX, an int32
	var u, eu, ev, bY, bZ, b0, b1, ew, a2, ex, b2, ey, ao, a3, ap, ez int32
	var b3, eA, eB, eC, eD, eE, aq, eF, eG, eH, eI, a4, a5, T, b4, eJ int32
	var eK, eL, eM, eN, eO, eP, b5, eQ, eR, a6, a7, eS, b6, eT, eU, b7 int32
	var eV, eW, eX, eY, eZ, e0, e1, ar, e2, e3, e4, b8, e5, b9, e6, U int32
	var as, ca, e7, at, e8, cb, cc, au, V, av, e9, cd, ce, fa, cf, cg int32
	var ch, ci, fb, a8, fc, fd, aw, ax, ay, a9, fe, cj, ff, fg, fh, fi int32
	var fj, az, fk, fl, fm, fn, ba, bb, W, ck, fo, fp, fq, fr, fs, ft int32
	var fu, cl, fv, fw, bc, bd, fx, cm, fy, fz, cn, fA, fB, fC, fD, fE int32
	var fF, fG, aA, fH, fI, fJ, co, fK, cp, fL, cq, cr, cs, ct, fM, cu int32
	var v, w, cv, i, cw, aB, fN, fO, cx, cy, cz, cA, fP, be, fQ, X int32
	var aC, fR, cB, aD, bf, fS, fT, fU, aE, aF, fV, cC, fW, fX, fY, fZ int32
	var f0, aG, f1, f2, f3, f4, bg, bh, Y, cD, f5, f6, f7, f8, f9, ga int32
	var gb, cE, gc, gd, bi, bj, ge, cF, gf, gg, cG, gh, gi, gj, gk, gl int32
	var gm, gn, aH, gp, gq, gr, cH, gs, cI, cJ, cK, gt, aI, Z, aJ, gu int32
	var gv, gw, aK, aL, aM, gx, cL, gy, gz, gA, gB, gC, aN, gD, gE, gF int32
	var gG, bk, bl, aa, cM, gH, gI, gJ, gK, gL, gM, gN, cN, gO, gP, bm int32
	var bn, gQ, cO, gR, gS, cP, gT, gU, gV, gW, gX, gY, gZ, aO, g0, g1 int32
	var g2, cQ, g3, cR, g4, bo, bp, bq, aP, br, bs, bt, bu, g5, j, g6 int32
	var x, y, z, A, B, C, D, E, F, G, H, g7, g8, g9, ha, hb int32
	var hc, g, hd, he, hf int32
	var hg, bv, hh, cS int64
	k = 0
	cT = m.G1
	if cT == 2 {
		goto p
	}
	I = l0
	ab = l1
	ac = l2
	bw = k
	bx = k
	aQ = k
	ad = k
	aR = k
	aS = k
	ae = k
	af = k
q:
	c9 = m.G1
	if c9 == 2 {
		goto r
	}
	n = k
s:
	dg = m.G1
	if dg == 0 {
		goto t
	}
	J = bw
	c = bx
u:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(n == bz) != 0 {
		goto v
	}
	e = aS
w:
	dO = m.G1
	if dO != 0 {
		goto x
	}
	aY = base.B2i32(e == 0)
y:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	ag = J
	aZ = aY
	ah = aR
A:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	bM = aZ
C:
	eq = m.G1
	if eq == 0 {
		goto D
	}
	bR = ag
	bS = ad
	bT = ah
	q = ae
E:
	t = I
	R = ab
	h = ac
	S = bR
	f = bM
	bU = bS
	r = bT
	bV = af
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if es == 0 {
		goto G
	}
	l = bU
	am = bV
H:
	et = m.G1
	if et == 0 {
		goto I
	}
	an = S
	u = am
J:
	eu = m.G1
	if eu == 0 {
		goto K
	}
	ao = t
	a3 = R
	ap = an
L:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	b9 = ao
N:
	e6 = m.G1
	if e6 == 0 {
		j = ap
		goto a
	}
	U = b9
	as = a3
	ca = ap
O:
	e7 = m.G1
	if e7 != 0 {
		goto P
	}
	at = base.B2i32(r == 0)
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	au = at
	V = l
	av = r
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	aw = U
	ax = as
	ay = au
	a9 = V
U:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
	cp = aw
W:
	fL = m.G1
	if fL == 0 {
		j = ay
		goto a
	}
	cq = cp
	cr = ax
	cs = ay
	ct = a9
X:
	fM = m.G1
	if fM != 0 {
		goto Y
	}
	cu = f * q
Z:
	v = cq
	w = cr
	cv = cs
	i = cu
	cw = ct
	aB = av
aa:
	fN = m.G1
	if fN == 0 {
		goto ab
	}
	X = cv
	aC = cw
ac:
	fR = m.G1
	if fR == 0 {
		goto ad
	}
	aD = h
	bf = aC
ae:
	fS = m.G1
	if fS == 0 {
		goto af
	}
	aE = v
	aF = aD
ag:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(n == 4) != 0 {
		goto ah
	}
	cI = aE
ai:
	cJ = cI
	cK = aF
aj:
	gt = m.G1
	if gt == 0 {
		goto ak
	}
	aI = cJ
	Z = cK
	aJ = bf
f:
	gu = m.G1
	if gu == 0 {
		goto al
	}
	aK = aI
	aL = w
	aM = X
am:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
	cR = aK
ao:
	g4 = m.G1
	if g4 == 0 {
		j = aM
		goto a
	}
	bo = cR
	bp = aL
	bq = Z
	aP = aM
	br = i
	bs = aJ
	bt = aB
	bu = u
g:
	g5 = m.G1
	if g5 == 0 {
		goto ap
	}
	j = aP
a:
	g6 = m.G1
	if g6 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 44
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = cY
	ab = c8
	ac = cZ
	bw = c0
	bx = c1
	aQ = c2
	ad = c3
	aR = c4
	aS = c5
	ae = c6
	af = c7
	goto q
b:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = H
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 44
	m.StepsLeft = b
	return 0
r:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	n = df
	goto s
t:
	dh = m.G0
	by = dh - 80
	m.G0 = by
	J = 0
	c = by
	goto u
v:
	K = 0
	dj = m.G1
	if dj == 2 {
		goto ar
	}
	o = I
as:
	dq = m.G1
	dr = m.G1
	if dr == 2 {
		goto at
	}
	bA = K
au:
	if base.B2i32(dq == 0)|base.B2i32(bA == 0) != 0 {
		goto av
	}
aw:
	dz = m.G1
	if dz == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		x = I
		y = ab
		z = ac
		A = J
		B = aQ
		C = ad
		D = aR
		E = aS
		F = ae
		G = af
		H = 0
		goto b
	}
	e = aX
	goto w
ar:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	o = dp
	goto as
ay:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bF
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = o
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bF
	aX = 0
	goto d
at:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bA = dx
	goto au
av:
	m.StepsLeft = b - 1
	Fn7998(m)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto ay
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	bB = Fn8114(m, o, 61)
	a = m.M
	b = m.StepsLeft
	if o == bB {
		goto az
	}
	aT = bB - o
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aT+o))))
	if dA != 0 {
		L = K
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	if aU == 0 {
		L = K
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bC == 0 {
		L = K
		goto c
	}
	aV = bC
	aW = aU + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dB = Fn8122(m, o, aV, aT)
	a = m.M
	b = m.StepsLeft
	if dB == 0 {
		goto aB
	}
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bE != 0 {
		aV = bE
		aW = aW + 4
		goto aA
	}
	L = K
c:
	aX = L
	goto d
az:
	aX = 0
	goto d
aD:
	L = bD + 1
	goto c
aB:
	bD = aV + aT
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dC == 61 {
		goto aD
	}
	goto aC
x:
	aY = aQ
	goto y
z:
	if aY != 0 {
		j = J
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dQ = base.B2i32(bG == 0)
	if bG == 0 {
		j = J
		goto a
	}
	ag = c + 76
	aZ = dQ
	ah = 0
	goto A
B:
	a0 = 0
	dS = m.G1
	if dS == 2 {
		goto aE
	}
	O = e
	ai = ag
	a1 = a0
	bH = a0
	bv = 0
aF:
	d1 = m.G1
	if d1 == 2 {
		goto aG
	}
	bI = a0
aH:
	d8 = m.G1
	if d8 == 0 {
		goto aI
	}
	p = bH
aJ:
	ea = m.G1
	bJ = 0
	if base.B2i32(ea == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aK
	}
	cS = bv
aL:
	ec = m.G1
	if ec == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = 1
	ep = m.G1
	if ep == bL {
		x = I
		y = ab
		z = ac
		A = ag
		B = aZ
		C = ad
		D = ah
		E = e
		F = ae
		G = af
		H = bL
		goto b
	}
	bM = bK
	goto C
aE:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	dY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hg = *(*int64)(unsafe.Add(a, uint32(N)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = dX
	ai = d0
	a1 = dY
	bH = dZ
	bv = hg
	goto aF
aN:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = bv
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bK = 0
	goto h
aG:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bI = d7
	goto aH
aI:
	d9 = m.G0
	s = d9 - 112
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = -1
	m.StepsLeft = b - 1
	Fn8021(m, s)
	a = m.M
	b = m.StepsLeft
	p = s
	goto aJ
aK:
	m.StepsLeft = b - 1
	hh = Fn8106(m, p, a1, 2147483648)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aN
	}
	cS = hh
	goto aL
aM:
	if ai != 0 {
		goto aO
	}
aP:
	m.G0 = p + 112
	bK = base.I32_wrap_i64(cS)
	goto h
aO:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+96))
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ed + (ee - ef + O)
	goto aP
D:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bN = er - 71
	switch bN {
	case 0, 32:
		goto aQ
	default:
		aj = Q
		ak = ah
		al = 0
	case 4, 36:
		goto aR
	case 6, 38:
		goto aS
	}
e:
	bR = aj
	bS = bN
	bT = ak
	q = al
	goto E
aQ:
	bQ = 1
	aj = Q + bQ
	ak = bQ
	al = 1073741824
	goto e
aS:
	bP = 1
	aj = Q + bP
	ak = bP
	al = 1048576
	goto e
aR:
	bO = 1
	aj = Q + bO
	ak = bO
	al = 1024
	goto e
G:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	l = bW
	am = base.B2i32(uint32(bW-9) < 5)
	goto H
I:
	if am != 0 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = am
		goto g
	}
	bX = base.B2i32(l == 32)
	if l == 32 {
		bo = t
		bp = R
		bq = h
		aP = S
		br = f
		bs = l
		bt = r
		bu = bX
		goto g
	}
	an = base.B2i32(l == 0)
	u = bX
	goto J
K:
	if an != 0 {
		U = t
		as = R
		ca = an
		goto O
	}
	ev = m.G0
	bY = *(*int32)(unsafe.Add(a, _consts[36]))
	if bY != 0 {
		a2 = bY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ev-16)+12)) = bZ
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	if b1 == b0 {
		a2 = b0
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b1+12)))
	a2 = ew
i:
	ex = *(*int32)(unsafe.Add(a, uint32(a2+312)))
	b2 = ex & -3
	if b2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(c))) = t
		ey = *(*int32)(unsafe.Add(a, _consts[37]))
		ao = ey
		a3 = b2
		ap = 0
		goto L
	}
	j = 0
	goto a
M:
	b3 = 0
	eA = m.G1
	if eA == 2 {
		goto aT
	}
	a4 = ao
	a5 = 16961526
	T = c
	b4 = b3
aU:
	eJ = m.G1
	if eJ == 2 {
		goto aV
	}
	b5 = b3
aW:
	eQ = m.G1
	if eQ == 0 {
		goto aX
	}
	a7 = b4
aY:
	eS = m.G1
	b6 = 0
	if base.B2i32(eS == b6)|base.B2i32(b5 == b6) != 0 {
		goto aZ
	}
	b7 = T
a0:
	eV = m.G1
	if eV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e5 = m.G1
	if e5 == 1 {
		x = ao
		y = a3
		z = h
		A = ap
		B = f
		C = l
		D = r
		E = e
		F = q
		G = u
		H = 2
		goto b
	}
	b9 = b8
	goto N
aT:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 16
	eE = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aq)))
	eG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	a4 = eF
	a5 = eG
	T = eH
	b4 = eI
	goto aU
a2:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a7
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 16
	b8 = 0
	goto j
aV:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b5 = eP
	goto aW
aX:
	eR = m.G0
	a6 = eR - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = T
	a7 = a6
	goto aY
aZ:
	m.StepsLeft = b - 1
	eT = Fn7947(m, a4, a5, T)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a2
	}
	b7 = eT
	goto a0
a1:
	m.G0 = a7 + 16
	b8 = b7
	goto j
P:
	at = ca
	goto Q
R:
	if at != 0 {
		v = U
		w = as
		cv = at
		i = f
		cw = l
		aB = r
		goto aa
	}
	cb = 0
	cc = int32(base.Ui32(int32(2147483647)) >> (uint(base.I32_ctz(q)) % 32))
	au = cb
	V = cc
	av = base.B2i32(f < cb-cc)
	goto S
T:
	if av == 0 {
		goto a3
	}
	ce = V
a4:
	fa = m.G0
	cf = *(*int32)(unsafe.Add(a, _consts[36]))
	if cf != 0 {
		a8 = cf
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fa-16)+12)) = cg
	ch = 0
	ci = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	if ci == ch {
		a8 = ch
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	a8 = fb
k:
	fc = *(*int32)(unsafe.Add(a, uint32(a8+312)))
	if fc&-3 == 0 {
		j = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	fd = *(*int32)(unsafe.Add(a, _consts[37]))
	aw = fd
	ax = c + 16
	ay = 0
	a9 = ce
	goto U
a3:
	cd = base.B2i32(f <= V)
	if f <= V {
		cq = U
		cr = as
		cs = au
		ct = cd
		goto X
	}
	ce = cd
	goto a4
V:
	cj = 0
	ff = m.G1
	if ff == 2 {
		goto a5
	}
	ba = aw
	bb = 16960460
	W = ax
	ck = cj
a6:
	fo = m.G1
	if fo == 2 {
		goto a7
	}
	cl = cj
a8:
	fv = m.G1
	if fv == 0 {
		goto a9
	}
	bd = ck
ba:
	fx = m.G1
	cm = 0
	if base.B2i32(fx == cm)|base.B2i32(cl == cm) != 0 {
		goto bb
	}
	cn = W
bc:
	fA = m.G1
	if fA == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fK = m.G1
	if fK == 1 {
		x = aw
		y = ax
		z = h
		A = ay
		B = f
		C = a9
		D = av
		E = e
		F = q
		G = u
		H = 3
		goto b
	}
	cp = co
	goto W
a5:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ba = fk
	bb = fl
	W = fm
	ck = fn
	goto a6
be:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 16
	co = 0
	goto l
a7:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cl = fu
	goto a8
a9:
	fw = m.G0
	bc = fw - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = W
	bd = bc
	goto ba
bb:
	m.StepsLeft = b - 1
	fy = Fn7947(m, ba, bb, W)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto be
	}
	cn = fy
	goto bc
bd:
	m.G0 = bd + 16
	co = cn
	goto l
Y:
	cu = f
	goto Z
ab:
	fO = m.G0
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	if cx != 0 {
		be = cx
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(fO-16)+12)) = cy
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(cy+28)))
	if cA == cz {
		be = cz
		goto m
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	be = fP
m:
	fQ = *(*int32)(unsafe.Add(a, uint32(be+312)))
	X = fQ & -3
	aC = base.B2i32(i <= 0)
	goto ac
ad:
	if aC != 0 {
		aI = v
		Z = h
		aJ = aC
		goto f
	}
	cB = base.B2i32(uint32(i) <= uint32(h))
	if uint32(i) <= uint32(h) {
		aI = v
		Z = h
		aJ = cB
		goto f
	}
	aD = base.B2i32(X == 0)
	bf = cB
	goto ae
af:
	if aD != 0 {
		cJ = v
		cK = aD
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	fU = *(*int32)(unsafe.Add(a, _consts[37]))
	aE = fU
	aF = c + 32
	goto ag
ah:
	cC = 0
	fW = m.G1
	if fW == 2 {
		goto bf
	}
	bg = aE
	bh = 16971355
	Y = aF
	cD = cC
bg:
	f5 = m.G1
	if f5 == 2 {
		goto bh
	}
	cE = cC
bi:
	gc = m.G1
	if gc == 0 {
		goto bj
	}
	bj = cD
bk:
	ge = m.G1
	cF = 0
	if base.B2i32(ge == cF)|base.B2i32(cE == cF) != 0 {
		goto bl
	}
	cG = Y
bm:
	gh = m.G1
	if gh == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gs = m.G1
	if gs == 1 {
		x = aE
		y = w
		z = aF
		A = X
		B = i
		C = bf
		D = aB
		E = e
		F = q
		G = u
		H = 4
		goto b
	}
	cI = cH
	goto ai
bf:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bg = f1
	bh = f2
	Y = f3
	cD = f4
	goto bg
bo:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bg
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bj
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	cH = 0
	goto n
bh:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cE = gb
	goto bi
bj:
	gd = m.G0
	bi = gd - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = Y
	bj = bi
	goto bk
bl:
	m.StepsLeft = b - 1
	gf = Fn7947(m, bg, bh, Y)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bo
	}
	cG = gf
	goto bm
bn:
	m.G0 = bj + 16
	cH = cG
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	j = 1
	goto a
al:
	if X != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
		*(*int32)(unsafe.Add(a, uint32(c)+56)) = gv
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = aI
		gw = *(*int32)(unsafe.Add(a, _consts[37]))
		aK = gw
		aL = c + 48
		aM = 0
		goto am
	}
	j = 0
	goto a
an:
	cL = 0
	gy = m.G1
	if gy == 2 {
		goto bp
	}
	bk = aK
	bl = 16969780
	aa = aL
	cM = cL
bq:
	gH = m.G1
	if gH == 2 {
		goto br
	}
	cN = cL
bs:
	gO = m.G1
	if gO == 0 {
		goto bt
	}
	bn = cM
bu:
	gQ = m.G1
	cO = 0
	if base.B2i32(gQ == cO)|base.B2i32(cN == cO) != 0 {
		goto bv
	}
	cP = aa
bw:
	gT = m.G1
	if gT == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g3 = m.G1
	if g3 == 1 {
		x = aK
		y = aL
		z = Z
		A = aM
		B = i
		C = aJ
		D = aB
		E = e
		F = q
		G = u
		H = 5
		goto b
	}
	cR = cQ
	goto ao
bp:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 16
	gC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	gE = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bk = gD
	bl = gE
	aa = gF
	cM = gG
	goto bq
by:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bn
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	cQ = 0
	goto o
br:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cN = gN
	goto bs
bt:
	gP = m.G0
	bm = gP - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = aa
	bn = bm
	goto bu
bv:
	m.StepsLeft = b - 1
	gR = Fn7947(m, bk, bl, aa)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto by
	}
	cP = gR
	goto bw
bx:
	m.G0 = bn + 16
	cQ = cP
	goto o
ap:
	t = bo
	R = bp
	h = bq
	S = aP + 1
	f = br
	bU = bs
	r = bt
	bV = bu
	goto F
aq:
	m.G0 = c + 80
	m.StepsLeft = b
	return j
}
func Fn2951(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bA, bB, bC, bD, bE, v, bF, bG, bH, bI, c, az, aA, w, bJ int32
	var bK, bL, bM, bN, bO, bP, e, bQ, bR, aB, bS, r, d, bT, aC, bU int32
	var aD, bV, bW, bX, N, bY, aE, O, P, bZ, aF, b0, b1, aG, l, s int32
	var b2, b3, b4, aH, b5, b6, b7, b8, b9, x, ca, cb, cc, cd, y, Q int32
	var R, S, ce, cf, cg, ch, ci, cj, ck, cl, aI, aJ, cm, cn, aK, co int32
	var cp, cq, cr, cs, ct, cu, z, cv, cw, cx, aL, cy, A, cz, aM, T int32
	var cA, aN, U, cB, f, aO, aP, V, cC, W, aQ, X, aR, cD, B, cE int32
	var Y, cF, cG, Z, cH, C, aS, o, cI, cJ, cK, cL, cM, aT, aU, aV int32
	var cN, D, k, cO, aW, cP, cQ, cR, cS, cT, cU, cV, aX, cW, cX, cY int32
	var cZ, c0, c1, c2, aY, c3, aZ, aa, c4, a0, a1, c5, c6, c7, c8, c9 int32
	var da, a2, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var ab, dp, a3, dq, dr, a4, ds, a5, dt, du, dv, dw, dx, dy, dz, dA int32
	var E, dB, dC, dD, dE, dF, dG, F, dH, dI, dJ, dK, G, ac, ad, ae int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, a6, a7, dT, dU, a8, dV, dW, dX int32
	var dY, dZ, d0, d1, H, d2, d3, d4, a9, d5, ba, d6, d7, n, d8, d9 int32
	var ea, eb, ec, ed, I, ee, ef, eg, eh, af, ag, ah, ai, ei, ej, ek int32
	var el, em, en, eo, ep, bb, bc, eq, er, es, et, eu, ev, ew, ex, ey int32
	var J, ez, eA, eB, eC, eD, eE, K, eF, eG, eH, eI, eJ, aj, eK, eL int32
	var eM, bd, ak, be, eN, eO, eP, eQ, eR, eS, eT, bf, eU, eV, bg, bh int32
	var al, p, bi, eW, am, eX, bj, eY, eZ, e0, e1, e2, e3, e4, e5, an int32
	var e6, e7, e8, e9, fa, fb, fc, fd, bk, fe, ff, fg, fh, fi, ao, fj int32
	var fk, fl, ap, bl, aq, fm, fn, fo, fp, fq, fr, fs, bm, ft, bn, ar int32
	var fu, bo, fv, fw, fx, fy, fz, fA, fB, as, fC, fD, fE, fF, fG, at int32
	var fH, bp, bq, br, bs, bt, fI, q, bu, fJ, fK, bv, fL, bw, fM, fN int32
	var bx, fO, fP, by, bz, fQ, fR, au, fS, fT, fU, g, h, i, j, fV int32
	var fW, fX, fY, fZ, f0, L, f1, f2, f3 int32
	var av, aw, ax, ay, t int64
	_ = eq
	u = 0
	bA = m.G1
	if bA == 2 {
		goto q
	}
	c = l0
	az = u
	aA = u
	w = u
r:
	bJ = m.G1
	if bJ == 2 {
		goto s
	}
	e = u
t:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	r = az
	d = aA
v:
	bT = m.G1
	if r != 0 {
		goto w
	}
	aC = 1
x:
	if aC != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	O = r
	P = w
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	l = O
	s = P
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
H:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	A = l
J:
	cz = m.G1
	if A != 0 {
		goto K
	}
	aM = 1
L:
	if aM == 0 {
		by = A
		bz = s
		goto M
	}
	T = A
e:
	cA = m.G1
	if cA == 0 {
		goto N
	}
	D = T
	k = s
O:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
Q:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	dz = m.G1
	if dz == 0 {
		goto T
	}
	E = D
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	ba = E
W:
	d6 = m.G1
	if d6 == 0 {
		goto X
	}
	n = ba
Y:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
ac:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	fc = m.G1
	if fc == 0 {
		goto ah
	}
ai:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
ak:
	fG = m.G1
	if fG == 0 {
		goto al
	}
	bq = n
	br = k
am:
	bs = bq
	bt = br
an:
	fI = m.G1
	if fI == 0 {
		goto ao
	}
	by = bs
	bz = bt
M:
	fQ = m.G1
	if fQ == 0 {
		goto ap
	}
	au = c
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	fU = m.G1
	if fU == 0 {
		goto at
	}
	m.StepsLeft = b
	return
q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bF
	az = bI
	aA = bG
	w = bH
	goto r
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = j
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = g
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	m.StepsLeft = b
	return
s:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	e = bP
	goto t
u:
	bR = m.G0
	aB = bR - 32
	m.G0 = aB
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	r = base.B2i32(bS != 1)
	d = aB
	goto v
w:
	aC = bT
	goto x
y:
	bU = m.G1
	aD = 0
	if base.B2i32(bU == aD)|base.B2i32(e == aD) != 0 {
		goto au
	}
av:
	bW = m.G1
	if bW == 0 {
		bs = r
		bt = w
		goto an
	}
	goto z
au:
	m.StepsLeft = b - 1
	Fn2960(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = c
		h = r
		i = w
		j = 0
		goto a
	}
	goto av
A:
	N = c + 16
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aE = bY | 1024
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aE)
	O = N
	P = aE
	goto B
C:
	m.StepsLeft = b - 1
	Fn2960(m, c)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b0 = m.G1
	if b0 == aF {
		g = c
		h = O
		i = P
		j = aF
		goto a
	}
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, uint32(c+556)))
	l = aG
	s = base.B2i32(aG == 0)
	goto F
G:
	if s != 0 {
		T = l
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b3 == 0 {
		T = l
		goto e
	}
	goto H
I:
	aH = 0
	b5 = m.G1
	if b5 == 2 {
		goto aw
	}
	y = l
	Q = 1799
	R = 1800
	S = aH
ax:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto ay
	}
	aI = aH
az:
	if base.B2i32(ce == 0)|base.B2i32(aI == 0) != 0 {
		goto aA
	}
	aK = y
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		g = c
		h = l
		i = s
		j = 2
		goto a
	}
	A = aL
	goto J
aw:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = ca
	Q = cb
	R = cc
	S = cd
	goto ax
aD:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aL = 0
	goto f
ay:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aI = cl
	goto az
aA:
	aJ = 1
	m.StepsLeft = b - 1
	cm = Fn5753(m, y, Q, R, S, aJ)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aJ {
		goto aD
	}
	aK = cm
	goto aB
aC:
	aL = aK
	goto f
K:
	aM = cz
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	U = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if U != 0 {
		goto aE
	}
	f = 0
aF:
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2805(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, f+552)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, f+716)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+228)))
	if aO != 0 {
		goto aG
	}
aH:
	aP = *(*int32)(unsafe.Add(a, uint32(f+232)))
	if aP != 0 {
		goto aI
	}
aJ:
	V = 0
	cC = m.G0
	W = cC - 16
	m.G0 = W
	aQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aQ == V {
		goto aK
	}
	B = aQ
aL:
	if B != 0 {
		goto aM
	}
aN:
	Y = B
h:
	m.StepsLeft = b - 1
	cF = Fn2724(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = cF
aO:
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	C = f + 260
	aS = 65
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(C)))
	if o == 0 {
		goto b
	}
	if o&3 != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI&31 != 30 {
		goto b
	}
	if cH&1 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+36)))
	if cK == Z {
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if cL&128 == 0 {
		aT = o
		goto aQ
	}
i:
	cM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aT = cM
aQ:
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
b:
	aU = aS - 1
	if aU != 0 {
		C = C + 4
		aS = aU
		goto aP
	}
	m.G0 = W + 16
	aV = f + 560
	cN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cN == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2805(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, f+564)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2805(m, f+568)
	a = m.M
	b = m.StepsLeft
g:
	D = f
	k = U
	goto O
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(U+16)))
	f = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1631(m, aO)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1631(m, aP)
	a = m.M
	b = m.StepsLeft
	goto aJ
aR:
	cG = *(*int32)(unsafe.Add(a, uint32(B+328)))
	Z = cG
	goto aO
aK:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aR == 0 {
		Y = V
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	B = cD
	goto aL
aM:
	cE = *(*int32)(unsafe.Add(a, _consts[40]))
	if cE == 0 {
		goto aR
	}
	goto aN
P:
	aW = 0
	cP = m.G1
	if cP == 2 {
		goto aS
	}
	aX = aW
aT:
	cW = m.G1
	if cW == 2 {
		goto aU
	}
	aY = aW
aV:
	c3 = m.G1
	if c3 == 0 {
		goto aW
	}
	aa = aX
aX:
	c4 = m.G1
	a0 = 0
	if base.B2i32(c4 == a0)|base.B2i32(aY == a0) != 0 {
		goto aY
	}
c:
	dg = m.G1
	if dg == 1 {
		g = c
		h = D
		i = k
		j = 3
		goto a
	}
	goto Q
aS:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aX = cV
	goto aT
aZ:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = a1
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aa
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a2
	goto c
aU:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aY = c2
	goto aV
aW:
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if aZ == 0 {
		goto c
	}
	aa = aZ
	goto aX
aY:
	a1 = 0
	m.StepsLeft = b - 1
	Fn6252(m, aa, 3908, a1)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aZ
	}
	goto c
R:
	di = m.G1
	if di == 2 {
		goto a0
	}
	ab = 0
a1:
	dp = m.G1
	a3 = 0
	if base.B2i32(dp == a3)|base.B2i32(ab == a3) != 0 {
		goto a2
	}
a3:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ab == 1) != 0 {
		goto a4
	}
j:
	dy = m.G1
	if dy == 1 {
		g = c
		h = D
		i = k
		j = 4
		goto a
	}
	goto S
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = a5
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	goto j
a0:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ab = do
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2795(m, 18618320)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a5 = 0
		goto k
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2795(m, 18618324)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	ds = m.G1
	if ds == a4 {
		a5 = a4
		goto k
	}
	goto j
T:
	dA = *(*int32)(unsafe.Add(a, _consts[42]))
	av = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1801
	*(*int32)(unsafe.Add(a, uint32(d))) = 1802
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	E = dA + 628
	goto U
V:
	dC = m.G1
	if dC == 2 {
		goto a5
	}
	G = E
	ac = 1803
	ad = 1804
	ae = d
a6:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto a7
	}
	a6 = 0
a8:
	if base.B2i32(dL == 0)|base.B2i32(a6 == 0) != 0 {
		goto a9
	}
	a8 = G
ba:
	dV = m.G1
	if dV == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d5 = m.G1
	if d5 == 1 {
		g = c
		h = E
		i = k
		j = 5
		goto a
	}
	ba = a9
	goto W
a5:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = dH
	ac = dI
	ad = dJ
	ae = dK
	goto a6
bc:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ae
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	a9 = 0
	goto l
a7:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	a6 = dS
	goto a8
a9:
	a7 = 1
	m.StepsLeft = b - 1
	dT = Fn5753(m, G, ac, ad, ae, a7)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == a7 {
		goto bc
	}
	a8 = dT
	goto ba
bb:
	a9 = a8
	goto l
X:
	d7 = *(*int32)(unsafe.Add(a, _consts[42]))
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1801
	*(*int32)(unsafe.Add(a, uint32(d))) = 1802
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	n = d7 + 668
	goto Y
Z:
	d9 = m.G1
	if d9 == 2 {
		goto bd
	}
	af = n
	ag = 1803
	ah = 1804
	ai = d
be:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	bb = 0
bg:
	if base.B2i32(ei == 0)|base.B2i32(bb == 0) != 0 {
		goto bh
	}
bi:
	es = m.G1
	if es == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eC = m.G1
	if eC == 1 {
		g = c
		h = n
		i = k
		j = 6
		goto a
	}
	goto aa
bd:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	af = ee
	ag = ef
	ah = eg
	ai = eh
	goto be
bj:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 16
	goto m
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bb = ep
	goto bg
bh:
	bc = 1
	m.StepsLeft = b - 1
	eq = Fn5753(m, af, ag, ah, ai, bc)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bc {
		goto bj
	}
	goto bi
ab:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1801
	*(*int32)(unsafe.Add(a, uint32(d))) = 1802
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ax
	goto ac
ad:
	K = 0
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	bd = K
	ak = 1805
	be = K
bl:
	eN = m.G1
	if eN == 2 {
		goto bm
	}
	bf = K
bn:
	eU = m.G1
	if eU == 0 {
		goto bo
	}
	al = bd
	p = be
	bi = K
bp:
	eW = m.G1
	if eW == 0 {
		goto bq
	}
	am = ak
br:
	eX = m.G1
	bj = 0
	if base.B2i32(eX == bj)|base.B2i32(bf == bj) != 0 {
		goto bs
	}
n:
	eZ = m.G1
	if eZ == 0 {
		goto bt
	}
o:
	e9 = m.G1
	if e9 == 1 {
		g = c
		h = n
		i = k
		j = 7
		goto a
	}
	goto ae
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bd = eM
	ak = eK
	be = eL
	goto bl
bu:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = al
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto o
bm:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bf = eT
	goto bn
bo:
	eV = m.G0
	bg = eV - 16
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, _consts[43]))
	al = bh
	p = bg
	bi = base.B2i32(bh == 0)
	goto bp
bq:
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ak
	am = p + 8
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5789(m, al, 3632, am)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto bu
	}
	goto n
bt:
	m.G0 = p + 16
	goto o
af:
	m.StepsLeft = b - 1
	Fn2966(m)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = c
		h = n
		i = k
		j = 8
		goto a
	}
	goto ag
ah:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1801
	*(*int32)(unsafe.Add(a, uint32(d))) = 1802
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	goto ai
aj:
	bk = 0
	fe = m.G1
	if fe == 2 {
		goto bv
	}
	ap = d
	bl = bk
	aq = 1806
bw:
	fm = m.G1
	if fm == 2 {
		goto bx
	}
	bm = bk
by:
	ft = m.G1
	if ft == 0 {
		goto bz
	}
	ar = bl
bA:
	fu = m.G1
	bo = 0
	if base.B2i32(fu == bo)|base.B2i32(bm == bo) != 0 {
		goto bB
	}
d:
	fF = m.G1
	if fF == 1 {
		g = c
		h = n
		i = k
		j = 9
		goto a
	}
	goto ak
bv:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = fk
	bl = fl
	aq = fj
	goto bw
bC:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = 0
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 12
	goto d
bx:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bm = fs
	goto by
bz:
	bn = *(*int32)(unsafe.Add(a, _consts[44]))
	if bn == 0 {
		goto d
	}
	ar = bn
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5789(m, ar, aq, ap)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto bC
	}
	goto d
al:
	at = c + 16
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	bp = fH & 64511
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(bp)
	bq = at
	br = bp
	goto am
ao:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c+92))) = t
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c+76))) = q
	*(*int64)(unsafe.Add(a, uint32(c+180))) = t
	*(*int32)(unsafe.Add(a, uint32(c+164))) = q
	*(*int64)(unsafe.Add(a, uint32(c+268))) = t
	*(*int32)(unsafe.Add(a, uint32(c+252))) = q
	*(*int64)(unsafe.Add(a, uint32(c+356))) = t
	*(*int32)(unsafe.Add(a, uint32(c+340))) = q
	*(*int64)(unsafe.Add(a, uint32(c+444))) = t
	*(*int32)(unsafe.Add(a, uint32(c+428))) = q
	bu = c + 632
	fJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = fJ + 1
	fK = *(*int32)(unsafe.Add(a, uint32(c+560)))
	if fK == q {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+572)))
	if bv == 0 {
		goto p
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c+1312)))
	bw = bv + 100
	fM = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = fL - fM
p:
	fN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if fN == 0 {
		goto bD
	}
bE:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bD:
	bx = c + 16
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	fP = fO & 65279
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(fP)
	goto bE
ap:
	fR = *(*int32)(unsafe.Add(a, _consts[28]))
	au = fR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2269(m, au, 16828531, 0)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = au
		h = by
		i = bz
		j = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cd, ce, cf, cg, ch, v, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var C, u, K, bt, bu, av, aw, g, h, cr, cs, ct, cu, cv, cw, cx int32
	var e, cy, cz, bv, X, c, cA, Y, w, x, cB, bw, cC, cD, d, cE int32
	var Z, cF, bx, cG, ax, y, cH, cI, cJ, cK, cL, cM, cN, cO, D, cP int32
	var cQ, cR, cS, cT, cU, cV, by, cW, bz, cX, ay, cY, bA, bB, cZ, c0 int32
	var c1, c2, c3, c4, c5, bC, c6, c7, c8, c9, da, az, bD, db, aa, dc int32
	var ab, dd, de, df, dg, dh, di, dj, dk, dl, ac, dm, dn, do, dp, dq int32
	var dr, ds, dt, bE, bF, du, dv, bG, dw, dx, dy, dz, dA, dB, bH, dC int32
	var dD, dE, dF, dG, bI, dH, bJ, A, dI, dJ, bK, bL, bM, i, dK, dL int32
	var dM, f, t, ad, L, dN, dO, dP, E, dQ, N, dR, O, F, G, H int32
	var dS, dT, dU, aA, dV, ae, dW, aB, bN, bO, bP, af, P, ag, ah, dX int32
	var Q, dY, dZ, d0, d1, d2, R, d3, d4, d5, d6, d7, ai, bQ, bR, bS int32
	var bT, d8, d9, ea, eb, ec, ed, ee, aj, ef, eg, bU, bV, bW, aC, eh int32
	var ei, S, T, U, ak, ej, bX, al, ek, bY, el, em, V, en, bZ, I int32
	var b0, eo, b1, am, ep, eq, b2, er, J, es, aD, et, b3, eu, ev, aE int32
	var ew, ex, b4, ey, aF, aG, aH, aI, ez, eA, eB, eC, eD, eE, W, eF int32
	var eG, eH, b5, eI, an, eJ, b6, eK, eL, b7, aJ, aK, ao, aL, eM, ap int32
	var aM, aN, aO, aP, aQ, aR, aS, eN, eO, eP, b8, aT, aU, aV, aW, aX int32
	var aY, aZ, eQ, eR, aq, eS, eT, eU, b9, a0, a1, a2, a3, a4, a5, a6 int32
	var eV, eW, ar, eX, eY, eZ, ca, cb, a7, a8, a9, ba, bb, bc, e0, e1 int32
	var as, at, e2, e3, e4, cc, bd, be, bf, bg, bh, bi, bj, e5, e6, au int32
	var e7, e8, e9, bk, bl, bm, bn, bo, bp, bq, br, fa, fb, bs, fc, fd int32
	var fe, j, k, l, n, o, p, q, r, s, ff, fg, fh, fi, fj, fk int32
	var z, fl, fm, fn int32
	B = 0
	cd = m.G1
	if cd == 2 {
		goto i
	}
	C = l0
	u = l1
	K = l2
	bt = B
	bu = B
	av = B
	aw = B
	g = B
	h = B
j:
	cr = m.G1
	if cr == 2 {
		goto k
	}
	e = B
l:
	cy = m.G1
	if cy == 0 {
		goto m
	}
	X = bt
	c = bu
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	Y = X
	w = av
	x = aw
p:
	cB = m.G1
	bw = 0
	if base.B2i32(cB == bw)|base.B2i32(e == bw) != 0 {
		goto q
	}
	d = K
r:
	cE = m.G1
	if cE != 0 {
		goto s
	}
	Z = base.B2i32(C != 3)
t:
	cF = m.G1
	if cF == 0 {
		goto u
	}
	ax = Z
	y = Y
v:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	aa = ax
x:
	dc = m.G1
	if dc == 0 {
		goto y
	}
	ab = aa
z:
	dd = m.G1
	if dd|ab != 0 {
		goto A
	}
	A = y >> 1
B:
	dI = m.G1
	if dI == 0 {
		goto C
	}
	bL = ab
D:
	bM = bL
	i = A
E:
	dK = m.G1
	if dK == 0 {
		goto F
	}
	f = bM
	t = u
	ad = w
	L = x
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	E = ad
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	O = E
	F = L
	G = g
	H = h
K:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	aA = d
M:
	dV = m.G1
	if dV != 0 {
		goto N
	}
	ae = base.B2i32(aA == 0)
O:
	dW = m.G1
	if dW == 0 {
		goto P
	}
	af = f
	P = ae
	ag = O
	ah = G
Q:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	an = af
S:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	b7 = ag
U:
	aJ = an
	aK = P
	ao = b7
	aL = ah
e:
	eM = m.G1
	if eM == 0 {
		goto V
	}
	ap = aJ
	aM = t
	aN = aK
	aO = i
	aP = ao
	aQ = F
	aR = aL
	aS = H
W:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
Y:
	eP = m.G1
	if eP == 0 {
		goto Z
	}
	b8 = ap
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
aa:
	eQ = m.G1
	if eQ == 0 {
		goto ab
	}
	aq = b8
ac:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
ae:
	eU = m.G1
	if eU == 0 {
		goto af
	}
	b9 = aq
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
ag:
	eV = m.G1
	if eV == 0 {
		goto ah
	}
	ar = b9
ai:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 9) != 0 {
		goto aj
	}
ak:
	eZ = m.G1
	if eZ == 0 {
		goto al
	}
	ca = ar
	cb = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
am:
	e0 = m.G1
	if e0 == 0 {
		goto an
	}
	as = ca
	at = cb
ao:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 10) != 0 {
		goto ap
	}
aq:
	e4 = m.G1
	if e4 == 0 {
		goto ar
	}
	cc = as
	bd = at
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bj = bc
as:
	e5 = m.G1
	if e5 == 0 {
		goto at
	}
	au = cc
au:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 11) != 0 {
		goto av
	}
aw:
	e9 = m.G1
	if e9 == 0 {
		goto ax
	}
	bk = au
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
	br = bj
f:
	fa = m.G1
	if fa == 0 {
		goto ay
	}
	bs = bk
az:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
aB:
	fe = m.G1
	if fe == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 36
	ch = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(v)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+24))
	co = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	C = ci
	u = cq
	K = cj
	bt = ck
	bu = cl
	av = cm
	aw = cn
	g = co
	h = cp
	goto j
a:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = s
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 36
	m.StepsLeft = b
	return 0
k:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	e = cx
	goto l
m:
	cz = m.G0
	bv = cz - 48
	m.G0 = bv
	X = base.B2i32(4 <= uint32(C))
	c = bv
	goto n
o:
	if X != 0 {
		ap = C
		aM = u
		aN = K
		aO = X
		aP = av
		aQ = aw
		aR = g
		aS = h
		goto W
	}
	Y = 16
	w = c + 36
	x = c + 32
	goto p
q:
	m.StepsLeft = b - 1
	cC = Fn3669(m, K, C, u, w, x)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = C
		k = u
		l = K
		n = Y
		o = w
		p = x
		q = g
		r = h
		s = 0
		goto a
	}
	d = cC
	goto r
s:
	Z = C
	goto t
u:
	if Z != 0 {
		bM = Z
		i = Y
		goto E
	}
	bx = u + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bx)))
	ax = bx
	y = cG
	goto v
w:
	cI = m.G1
	if cI == 2 {
		goto aD
	}
	D = y
aE:
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	by = 0
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	ay = D
aI:
	cY = m.G1
	bA = 0
	if base.B2i32(cY == bA)|base.B2i32(by == bA) != 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = 1
	db = m.G1
	if db == bD {
		j = ax
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = bD
		goto a
	}
	aa = az
	goto x
aD:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	D = cO
	goto aE
aM:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bB
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + bC
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ay
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + bC
	az = 0
	goto b
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	by = cV
	goto aG
aH:
	if D&1 != 0 {
		goto aN
	}
	if D == 0 {
		goto c
	}
	if D&2 != 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if bz&31 != 10 {
		goto c
	}
	az = base.B2i32(bz&8192 == 0)
	goto b
aN:
	az = int32(uint32(D) >> 31)
	goto b
c:
	cX = *(*int32)(unsafe.Add(a, _consts[26]))
	ay = cX
	goto aI
aJ:
	bB = 0
	m.StepsLeft = b - 1
	Fn2269(m, ay, 16818956, bB)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aM
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if aa != 0 {
		b8 = aa
		aT = u
		aU = d
		aV = y
		aW = w
		aX = x
		aY = g
		aZ = h
		goto aa
	}
	ab = base.B2i32(y&1 == 0)
	goto z
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 2) != 0 {
		goto aO
	}
	bJ = y
aP:
	A = bJ
	goto B
aO:
	df = m.G1
	if df == 2 {
		goto aQ
	}
	ac = y
aR:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aS
	}
	bE = 0
aT:
	if base.B2i32(dm == 0)|base.B2i32(bE == 0) != 0 {
		goto aU
	}
	bG = ac
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		j = ab
		k = u
		l = d
		n = y
		o = w
		p = x
		q = g
		r = h
		s = 2
		goto a
	}
	bJ = bI
	goto aP
aQ:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ac = dl
	goto aR
aX:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bF
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bH
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ac
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bH
	bI = 0
	goto g
aS:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bE = dt
	goto aT
aU:
	bF = 0
	m.StepsLeft = b - 1
	du = Fn4200(m, ac, bF)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aX
	}
	bG = du
	goto aV
aW:
	bI = bG
	goto g
C:
	dJ = base.B2i32(A == 0)
	if A == 0 {
		b9 = dJ
		a0 = u
		a1 = d
		a2 = A
		a3 = w
		a4 = x
		a5 = g
		a6 = h
		goto ag
	}
	bK = base.B2i32(1025 <= uint32(A))
	if 1025 <= uint32(A) {
		ca = bK
		cb = u
		a7 = d
		a8 = A
		a9 = w
		ba = x
		bb = g
		bc = h
		goto am
	}
	bL = bK
	goto D
F:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = dM
	t = dL
	ad = c + 44
	L = c + 40
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn3598(m, d, ad, L)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = f
		k = t
		l = d
		n = i
		o = ad
		p = L
		q = g
		r = h
		s = 3
		goto a
	}
	E = dO
	goto I
J:
	if E == 0 {
		cc = f
		bd = t
		be = d
		bf = i
		bg = E
		bh = L
		bi = g
		bj = h
		goto as
	}
	N = f + t
	if uint32(N) < uint32(t) {
		bk = f
		bl = t
		bm = d
		bn = i
		bo = E
		bp = N
		bq = g
		br = h
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(dR) < uint32(N) {
		bk = f
		bl = t
		bm = d
		bn = i
		bo = E
		bp = N
		bq = g
		br = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	O = 2
	F = N
	G = c + 44
	H = c + 40
	goto K
L:
	m.StepsLeft = b - 1
	dT = Fn3598(m, d, G, H)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = f
		k = t
		l = d
		n = i
		o = O
		p = F
		q = G
		r = H
		s = 4
		goto a
	}
	aA = dT
	goto M
N:
	ae = aA
	goto O
P:
	if ae != 0 {
		aJ = f
		aK = ae
		ao = O
		aL = G
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aB == 0 {
		aJ = f
		aK = aB
		ao = O
		aL = G
		goto e
	}
	bN = base.I32_div_u_s(f, i)
	bO = base.B2i32(i*bN != f)
	bP = (bN + bO) * (i*3 + 13)
	af = bP + (f - base.B2i32(f != 0))
	P = aB
	ag = bP
	ah = bO
	goto Q
R:
	Q = 0
	dY = m.G1
	if dY == 2 {
		goto aY
	}
	ai = af
	bQ = Q
	bR = Q
	bS = Q
	bT = Q
aZ:
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	aj = Q
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	S = bQ
	T = bR
	U = bS
	ak = bT
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	al = ai
a5:
	ek = m.G1
	bY = 0
	if base.B2i32(ek == bY)|base.B2i32(aj == bY) != 0 {
		goto a6
	}
	V = S
a7:
	en = m.G1
	if en == 0 {
		goto a8
	}
	I = al
	b0 = V
a9:
	eo = m.G1
	if eo == 0 {
		goto ba
	}
	am = b0
bb:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aj == 1) != 0 {
		goto bc
	}
	J = am
bd:
	es = m.G1
	if es == 0 {
		goto be
	}
	aD = T
bf:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aj == 2) != 0 {
		goto bg
	}
	aE = I
bh:
	ew = m.G1
	if ew == 0 {
		goto bi
	}
bj:
	b4 = J
bk:
	ey = m.G1
	if ey == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eI = m.G1
	if eI == 1 {
		j = af
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 5
		goto a
	}
	an = b5
	goto S
aY:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ai = d3
	bQ = d7
	bR = d4
	bS = d5
	bT = d6
	goto aZ
d:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aI
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ak
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	b5 = 0
	goto h
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aj = ee
	goto a1
a2:
	eg = m.G0
	bU = eg - 16
	m.G0 = bU
	bV = ai + 17
	bW = 24
	if uint32(bW) < uint32(bV) {
		goto bm
	}
	aC = bW
bn:
	m.StepsLeft = b - 1
	eh = Fn2854(m, aC)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, _consts[13]))
	S = base.B2i32(eh == 0)
	T = aC
	U = bU
	ak = ei
	goto a3
bm:
	aC = bV
	goto bn
a4:
	if S != 0 {
		I = ai
		b0 = S
		goto a9
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bX
	al = bX
	goto a5
a6:
	m.StepsLeft = b - 1
	el = Fn2738(m, al, ak, 5, T)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		aF = al
		aG = S
		aH = T
		aI = 0
		goto d
	}
	V = el
	goto a7
a8:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(V+16))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(V+12))) = bZ
	b4 = V
	goto bk
ba:
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b1
	am = b1
	goto bb
bc:
	m.StepsLeft = b - 1
	eq = Fn2738(m, am, ak, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	er = m.G1
	if er == b2 {
		aF = I
		aG = am
		aH = T
		aI = b2
		goto d
	}
	J = eq
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(J+20))) = I
	*(*int64)(unsafe.Add(a, uint32(J+12))) = 0
	aD = J + 16
	goto bf
bg:
	b3 = 1
	m.StepsLeft = b - 1
	eu = Fn2890(m, I, b3)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == b3 {
		aF = I
		aG = J
		aH = aD
		aI = 2
		goto d
	}
	aE = eu
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ex)
	goto bj
bl:
	m.G0 = U + 16
	b5 = b4
	goto h
T:
	b6 = 1
	m.StepsLeft = b - 1
	eK = Fn3602(m, an, i, P, F, t, b6)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == b6 {
		j = an
		k = t
		l = P
		n = i
		o = ag
		p = F
		q = ah
		r = H
		s = 6
		goto a
	}
	b7 = eK
	goto U
V:
	m.G0 = c + 48
	m.StepsLeft = b
	return ao
X:
	m.StepsLeft = b - 1
	Fn6875(m, ap, 0, 3)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		j = ap
		k = aM
		l = aN
		n = aO
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eR = *(*int32)(unsafe.Add(a, _consts[21]))
	aq = eR
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2269(m, aq, 16947713, 0)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		j = aq
		k = aT
		l = aU
		n = aV
		o = aW
		p = aX
		q = aY
		r = aZ
		s = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	eW = *(*int32)(unsafe.Add(a, _consts[21]))
	ar = eW
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2269(m, ar, 16946244, c)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		j = ar
		k = a0
		l = a1
		n = a2
		o = a3
		p = a4
		q = a5
		r = a6
		s = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1024
	e1 = *(*int32)(unsafe.Add(a, _consts[21]))
	as = e1
	at = c + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2269(m, as, 16946217, at)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		j = as
		k = at
		l = a7
		n = a8
		o = a9
		p = ba
		q = bb
		r = bc
		s = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	e6 = *(*int32)(unsafe.Add(a, _consts[45]))
	au = e6
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, au, 16948370, 0)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		j = au
		k = bd
		l = be
		n = bf
		o = bg
		p = bh
		q = bi
		r = bj
		s = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	fb = *(*int32)(unsafe.Add(a, _consts[21]))
	bs = fb
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2269(m, bs, 16947453, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		j = bs
		k = bl
		l = bm
		n = bn
		o = bo
		p = bp
		q = bq
		r = br
		s = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var d, p, q, r, g, c, X, Y, Z, bd, be, bf, bg, bh, bi, bj int32
	var s, bk, bl, t, aa, bm, bn, ab, ac, C, ad, ae, af, bo, bp, ag int32
	var bq, br, D, ah, u, h, bs, ai, aj, ak, al, bt, E, bu, F, G int32
	var am, an, H, v, I, w, bv, ao, bw, bx, i, by, ap, aq, ar, as int32
	var at, bz, bA, au, bB, bC, x, av, aw, bD, bE, J, ax, ay, az, bF int32
	var aA, aB, aC, aD, aE, aF, j, y, k, l, n, bG, bH, aG, bI, bJ int32
	var bK, aH, K, bL, aI, aJ, aK, L, bM, N, bN, O, aL, aM, aN, bO int32
	var bP, z, bQ, bR, A, aO, aP, aQ, aR, bS, bT, aS, aT, aU, P, bU int32
	var bV, bW, Q, aV, aW, aX, bX, bY, bZ, R, S, T, U, V, W, b0 int32
	var b1, b2, b3, b4, b5, f, b6, b7, b8 int32
	var B, aY int64
	o = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	d = l0
	p = l1
	q = l2
	r = l3
	g = l4
	c = l5
	X = o
	Y = o
	Z = o
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	s = o
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	v = X
	I = Y
	w = Z
l:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(s == ao) != 0 {
		goto m
	}
	i = v
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	j = p
	y = q
	k = r
	l = i
	n = I
p:
	bG = m.G1
	if bG == 0 {
		goto q
	}
r:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
t:
	bJ = m.G1
	if bJ == 0 {
		goto u
	}
v:
	bK = m.G1
	if bK != 0 {
		goto w
	}
	aH = 2
x:
	K = aH
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	aJ = j
A:
	aK = aJ
	L = K
B:
	bM = m.G1
	if bM != 0 {
		goto C
	}
	N = base.B2i32(c <= 0)
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	Q = N
	aV = k
	aW = l
	aX = L
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
b:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a4
	p = bc
	q = a5
	r = a6
	g = a7
	c = a8
	X = a9
	Y = ba
	Z = bb
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = W
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 36
	m.StepsLeft = b
	return
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	s = bj
	goto j
k:
	bl = m.G0
	t = bl - 16
	m.G0 = t
	if c == 0 {
		u = d
		goto c
	}
	if c&1 != 0 {
		goto J
	}
	ac = c
	C = d
K:
	if c == 1 {
		u = C
		goto c
	}
	ad = ac
	ae = C
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	bo = *(*int32)(unsafe.Add(a, uint32(ae+af)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+104)))
	ag = *(*int32)(unsafe.Add(a, uint32(bp+af)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ag+86))))
	if bq&32 != 0 {
		goto M
	}
	D = 0
N:
	ah = ad - 2
	if ah != 0 {
		ad = ah
		ae = D
		goto L
	}
	u = D
c:
	h = *(*int32)(unsafe.Add(a, uint32(u+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+86))))
	if bs&32 != 0 {
		goto O
	}
P:
	B = *(*int64)(unsafe.Add(a, uint32(h+16)))
	aj = base.I32_wrap_i64(B)
	aY = B & 1
	if aY == 0 {
		goto Q
	}
	ak = h + 17
R:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bt = base.B2i32(al&64 == 0)
	if al&64 == 0 {
		G = bt
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto S
	}
	if B&16384 == 0 {
		F = 0
		goto e
	}
	F = base.I32_wrap_i64(int64(uint64(B)>>40))&255 - 1
e:
	if E-F == g {
		am = E
		an = 31
		goto T
	}
	G = E
d:
	am = G
	an = 29
T:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(t))) = g<<(uint(H)%32) + 5
	v = an
	I = am
	w = t
	goto l
J:
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86))))
	if bm&32 != 0 {
		goto U
	}
	ab = 0
V:
	ac = c - 1
	C = ab
	goto K
U:
	bn = *(*int32)(unsafe.Add(a, uint32(aa+104)))
	ab = bn
	goto V
M:
	br = *(*int32)(unsafe.Add(a, uint32(ag+104)))
	D = br
	goto N
O:
	ai = *(*int32)(unsafe.Add(a, uint32(h+108)))
	if u != ai {
		G = ai
		goto d
	}
	goto P
Q:
	ak = aj
	goto R
S:
	bu = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	F = bu
	goto e
m:
	m.StepsLeft = b - 1
	bw = Fn3691(m, d, q, r, v, 2, w)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		R = p
		S = q
		T = r
		U = v
		V = I
		W = 0
		goto a
	}
	i = bw
	goto n
o:
	ap = p + 12
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = i
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = i
	if c <= 0 {
		J = d
		goto f
	}
	if c != 1 {
		goto W
	}
	aw = d
X:
	bD = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+104)))
	J = bE
f:
	ax = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ay = ax - -64
	az = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if 20 <= uint32(az+3) {
		goto Y
	}
	aA = ay
Z:
	aB = 1
	aC = az - g
	aD = aA + int32(uint32(aC)>>2)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = aC << (uint(aB) % 32) & 6
	j = int32(uint32(aE)>>(uint(aF)%32)) & 3
	y = aE
	k = aD
	l = aF
	n = aB
	goto p
W:
	ar = c & 2147483646
	as = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	bz = *(*int32)(unsafe.Add(a, uint32(as+at)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+104)))
	au = *(*int32)(unsafe.Add(a, uint32(bA+at)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(au+86))))
	if bB&32 != 0 {
		goto ab
	}
	x = 0
ac:
	av = ar - 2
	if av != 0 {
		ar = av
		as = x
		goto aa
	}
	if c&1 == 0 {
		J = x
		goto f
	}
	aw = x
	goto X
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(au+104)))
	x = bC
	goto ac
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bF
	goto Z
q:
	switch j - 1 {
	case 0:
		goto v
	case 1:
		aK = j
		L = n
		goto B
	case 2:
	default:
		K = n
		goto y
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn2289(m, 16863227, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bI = m.G1
	if bI == aG {
		R = j
		S = y
		T = k
		U = l
		V = n
		W = aG
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aH = n
	goto x
z:
	aI = int32(int64(int32(int64(int32(3)<<(uint(l)%32))^int64(int32(-1)))&y) | int64(K<<(uint(l)%32)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aI)
	aJ = aI
	goto A
C:
	N = aK
	goto D
E:
	if N != 0 {
		goto b
	}
	if c != 1 {
		goto ad
	}
	aP = k
	aQ = d
	aR = L
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+104)))
	aS = aP
	aT = bT
	aU = aR
af:
	P = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(P+24)))
	bV = *(*int32)(unsafe.Add(a, uint32(P+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bU+(bV-g)<<2)))
	Q = bW
	aV = aS
	aW = P
	aX = aU
	goto F
ad:
	O = c & 1
	aL = c & 2147483646
	aM = d
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 4
	bO = *(*int32)(unsafe.Add(a, uint32(aM+aN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+104)))
	z = *(*int32)(unsafe.Add(a, uint32(bP+aN)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+86))))
	if bQ&32 != 0 {
		goto ah
	}
	A = 0
ai:
	aO = aL - 2
	if aO != 0 {
		aL = aO
		aM = A
		goto ag
	}
	if O == 0 {
		aS = O
		aT = A
		aU = z
		goto af
	}
	aP = O
	aQ = A
	aR = z
	goto ae
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(z+104)))
	A = bR
	goto ai
G:
	m.StepsLeft = b - 1
	Fn3701(m, d, c, Q)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		R = Q
		S = y
		T = aV
		U = aW
		V = aX
		W = 2
		goto a
	}
	goto b
H:
	m.G0 = w + 16
	goto I
}
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aS, aT, aU, aV, aW, j, aX, aY, aZ, a0, a1, a2, w, g, P int32
	var Q, x, y, a3, a4, a5, a6, a7, a8, a9, R, ba, z, S, T, A int32
	var U, p, bb, q, bc, V, bd, k, r, c, d, be, B, W, bf, C int32
	var D, bg, X, bh, s, Y, Z, aa, bi, t, ab, ac, bj, ad, bk, ae int32
	var E, af, bl, ag, bm, ah, bn, bo, bp, ai, aj, F, ak, bq, al, br int32
	var bs, bt, bu, bv, am, bw, bx, e, f, an, ao, ap, u, G, by, aq int32
	var ar, bz, bA, bB, bC, bD, as, bE, bF, H, at, bG, bH, bI, bJ, bK int32
	var bL, bM, au, bN, bO, v, bP, I, J, bQ, av, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aw, bZ, b0, b1, b2, b3, ax, ay, az, aA, b4, aB, aC int32
	var aD, aE, aF, b5, h, b6, aG, aH, b7, K, L, b8, b9, N, aI, ca int32
	var aJ, aK, aL, O, cb, aM, cc, aN, aO, aP, o, aQ, aR, l, cd, ce int32
	var cf, cg, ch, ci, cj, n, ck, cl, cm int32
	i = 0
	aS = m.G1
	if aS == 2 {
		goto e
	}
	w = l0
	g = l2
	P = i
	Q = i
	x = i
	y = i
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	R = i
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	A = P
	U = Q
	p = i
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	u = A
	G = U
l:
	by = m.G1
	aq = 0
	if base.B2i32(by == aq)|base.B2i32(R == aq) != 0 {
		goto m
	}
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	ax = u
	ay = G
	az = x
	aA = y
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	aC = ay
	aD = aA
r:
	aE = aC
	aF = aD
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	aR = aF
u:
	l = aR
b:
	cd = m.G1
	if cd == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 24
	aW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = aX
	g = a2
	P = aY
	Q = aZ
	x = a0
	y = a1
	goto f
w:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	R = a9
	goto h
i:
	if g != 0 {
		z = l1 + 4
		S = *(*int32)(unsafe.Add(a, uint32(z)))
		T = S + 1
		*(*int32)(unsafe.Add(a, uint32(z))) = T
		A = T
		U = S
		p = z
		goto j
	}
	m.StepsLeft = b
	return 0
k:
	if A == 0 {
		goto x
	}
y:
	k = 0
	r = g
	c = g
	d = k
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		l = k
		goto b
	default:
		e = c
		f = d
	}
a:
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		r = e
		c = an
		d = f
		goto z
	}
	ao = e
	ap = f
C:
	if ap != 0 {
		l = k
		goto b
	}
	aE = ao
	aF = k
	goto s
D:
	u = q
	G = bc
	goto l
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = base.B2i32(1073741824 <= uint32(q))
	if 1073741824 <= uint32(q) {
		goto D
	}
	V = q << 2
	if V != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 1
	goto y
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	base.MemoryFill(m, bd, int32(0), V)
	goto F
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if F&8 != 0 {
		l = k
		goto b
	}
	ak = 12
	bq = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	al = bq << 2
	br = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	bs = *(*int32)(unsafe.Add(a, uint32(al+br)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs == bt {
		goto G
	}
	am = 0
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bw <= am {
		goto I
	}
	if d != 0 {
		goto J
	}
	bx = base.B2i32(F&32 == 0)
	if F&32 == 0 {
		ax = r
		ay = bx
		az = c
		aA = k
		goto p
	}
	e = r
	f = c
	goto a
B:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B == 10 {
		goto K
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[46]))))
	if W == 0 {
		goto L
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[47]))))
	C = bf + 17895264
	D = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bg == 79 {
		goto N
	}
	X = D + 4
	if X != W<<2 {
		C = C + 1
		D = X
		goto M
	}
	e = c
	f = d
	goto a
K:
	ao = c
	ap = d
	goto C
L:
	e = c
	f = d
	goto a
N:
	bh = *(*int32)(unsafe.Add(a, uint32(c+24)))
	s = *(*int32)(unsafe.Add(a, uint32(D+bh)))
	if s == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = 12
	aa = s + Z
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = bi << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	ac = t + ab
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if Y == bj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(t+ae))) = 0
	E = ae
	af = 1
Q:
	*(*int32)(unsafe.Add(a, uint32(t+E))) = af
	if s != d {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ag = 0
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	ah = bm << 2
	bn = *(*int32)(unsafe.Add(a, uint32(ab+ah)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if bn == bo {
		goto S
	}
	ai = ag
T:
	if ai < bl {
		goto U
	}
	aj = ag
V:
	e = c
	f = aj
	goto a
O:
	e = c
	f = d
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+ad)))
	E = ad
	af = bk + 1
	goto Q
R:
	e = c
	f = d
	goto a
S:
	bp = *(*int32)(unsafe.Add(a, uint32(ah+E)))
	ai = bp
	goto T
U:
	aj = d
	goto V
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(al+bu)))
	am = bv
	goto H
I:
	e = r
	f = d
	goto a
J:
	m.StepsLeft = b
	return 0
m:
	ar = 0
	bz = m.G1
	if bz == 2 {
		goto W
	}
	H = 4
	at = ar
X:
	bG = m.G1
	if bG == 2 {
		goto Y
	}
	au = ar
Z:
	bN = m.G1
	if bN == 0 {
		goto aa
	}
	I = H
	J = at
ab:
	bQ = m.G1
	av = 0
	if base.B2i32(bQ == av)|base.B2i32(au == av) != 0 {
		goto ac
	}
ad:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 1 {
		goto w
	}
	goto n
W:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	bF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	H = bE
	at = bF
	goto X
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = I
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto af
Y:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	au = bM
	goto Z
aa:
	bO = m.G0
	v = bO - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	I = bP
	J = v
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2269(m, I, 16928276, J)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aB = 0
	if g == az {
		l = aB
		goto b
	}
	aC = ax
	aD = aB
	goto r
t:
	h = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6 != 2 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[46]))))
	if aH == 0 {
		goto d
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[47]))))
	K = b7 + 17895264
	L = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch b8 - 67 {
	case 0:
		goto aj
	default:
	case 12:
		goto ak
	}
c:
	aN = L + 4
	if aH<<2 != aN {
		K = K + 1
		L = aN
		goto ai
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = 4
	o = *(*int32)(unsafe.Add(a, uint32(h+aP)))
	*(*int32)(unsafe.Add(a, uint32(aO+aP))) = o
	if o != 0 {
		goto al
	}
am:
	aQ = 1
	if h == aE {
		l = aQ
		goto b
	}
	if o != 0 {
		h = o
		goto ah
	}
	aR = aQ
	goto u
aj:
	cb = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aM = cb + 96
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cc - 1
	goto c
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	N = *(*int32)(unsafe.Add(a, uint32(L+b9)))
	aI = N + 28
	ca = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	aL = 4
	O = *(*int32)(unsafe.Add(a, uint32(N+aL)))
	*(*int32)(unsafe.Add(a, uint32(aK+aL))) = O
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = aK
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aO
	goto am
v:
	m.StepsLeft = b
	return l
}
func Fn3794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, f, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, e, i, l, H, I, J, ar, as, z, K, bh, bi, bj, bk, bl int32
	var bm, bn, j, bo, bp, at, bq, A, c, br, au, bs, av, L, bt, bu int32
	var bv, bw, bx, ab, by, bz, bA, B, aw, ax, bB, bC, bD, bE, bF, bG int32
	var bH, ac, bI, bJ, ay, az, aA, ad, C, bK, bL, aB, bM, bN, bO, N int32
	var bP, bQ, aC, bR, aD, bS, aE, aF, bT, bU, bV, bW, bX, bY, ae, bZ int32
	var b0, b1, aG, b2, O, b3, aH, b4, b5, P, af, Q, b6, ag, b7, b8 int32
	var D, b9, aI, aJ, d, E, F, aK, ca, cb, cc, cd, ah, ai, R, k int32
	var ce, cf, cg, g, ch, ci, aL, aM, aN, cj, ck, aO, cl, S, y, cm int32
	var cn, co, cp, aj, cq, cr, aP, cs, ct, T, U, V, cu, aQ, cv, cw int32
	var n, cx, aR, aS, ak, cy, aT, cz, cA, W, X, al, cB, aU, cC, cD int32
	var o, cE, Y, aV, Z, cF, cG, aa, am, an, cH, aW, cI, cJ, G, cK int32
	var aX, aY, aZ, ao, a0, ap, cL, aq, cM, p, q, r, s, t, u, v int32
	var w, cN, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var a1 int64
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	e = l0
	i = l1
	l = l2
	H = l3
	I = l4
	J = x
	ar = x
	as = x
	z = x
	K = x
f:
	bh = m.G1
	if bh == 2 {
		goto g
	}
	j = x
h:
	bo = m.G1
	if bo == 0 {
		goto i
	}
	A = ar
	c = as
j:
	br = m.G1
	if A != 0 {
		goto k
	}
	au = 1
l:
	if au != 0 {
		goto m
	}
	d = l
	E = H
	F = I
	aK = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ai = aK
	R = A
	k = K
p:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	g = ai
r:
	ch = m.G1
	if ch == 0 {
		goto s
	}
	S = R
	y = z
t:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	aj = E
x:
	cq = m.G1
	if cq == 0 {
		goto y
	}
	T = aj
	U = F
	V = S
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
	n = g
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	W = T
	X = U
	al = V
D:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	o = n
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	aa = d
	am = W
	an = X
H:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 6) != 0 {
		goto I
	}
	G = e
J:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	a0 = aa
L:
	ap = a0
M:
	cL = m.G1
	if cL == 0 {
		goto N
	}
b:
	cM = m.G1
	if cM == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	be = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = a7
	i = bg
	l = a8
	H = a9
	I = ba
	J = bb
	ar = bc
	as = bd
	z = be
	K = bf
	goto f
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = w
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 40
	m.StepsLeft = b
	return
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	j = bn
	goto h
i:
	bp = m.G0
	at = bp - 16
	m.G0 = at
	bq = *(*int32)(unsafe.Add(a, uint32(l+24)))
	A = bq
	c = at
	goto j
k:
	au = br
	goto l
m:
	bs = m.G1
	av = 0
	if base.B2i32(bs == av)|base.B2i32(j == av) != 0 {
		goto Q
	}
	O = J
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	P = l
	af = H
	Q = I
T:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto U
	}
	D = P
V:
	b9 = m.G1
	if b9 == 0 {
		goto W
	}
	d = D
	E = af
	F = Q
	aK = O
	goto n
Q:
	L = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	B = 1
	aw = L
	ax = L
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ac = L
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	aA = L
	ad = aw
	C = ax
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
ae:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ac == aB) != 0 {
		goto af
	}
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	N = B
ak:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
	aD = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b2 = m.G1
	if b2 == 1 {
		p = l
		q = H
		r = I
		s = J
		t = A
		u = z
		v = K
		w = 0
		goto a
	}
	O = aG
	goto R
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	bz = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	B = by
	aw = bA
	ax = bz
	goto Y
d:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aF
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	aG = 0
	goto c
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ac = bH
	goto aa
ab:
	bJ = m.G0
	ay = bJ - 16
	m.G0 = ay
	az = B - 1
	aA = base.B2i32(uint32(az) < 14)
	ad = az
	C = ay
	goto ac
ad:
	if aA != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2289(m, 16882550, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aE = B
		aF = 0
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	N = ad*18 + 17896240
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn5812(m, N)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bR = m.G1
	if bR == aC {
		aE = N
		aF = aC
		goto d
	}
	aD = bQ
	goto am
an:
	m.G0 = C + 16
	aG = aD
	goto c
S:
	aH = l + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = b5 >> 15
	af = aH
	Q = b4
	goto T
U:
	ag = 1
	m.StepsLeft = b - 1
	b7 = Fn3691(m, e, P, Q, 7, ag, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ag {
		p = P
		q = af
		r = Q
		s = O
		t = A
		u = z
		v = K
		w = ag
		goto a
	}
	D = b7
	goto V
W:
	aI = i + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aJ+4))) = D
	goto b
o:
	cb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cc&16 != 0 {
		goto ao
	}
	ah = 0
ap:
	ai = ah
	R = ah + 44
	k = cb
	goto p
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cd
	goto ap
q:
	m.StepsLeft = b - 1
	cf = Fn3692(m, R, 36)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		p = d
		q = E
		r = F
		s = ai
		t = R
		u = z
		v = k
		w = 2
		goto a
	}
	g = cf
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aL = ci + 68
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM + 1
	aN = g + 32
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ck = cj & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ck)
	aO = 24
	a1 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g+aO))) = a1
	*(*int64)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	S = cl
	y = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	Fn3809(m, e, i, S, y, E, F)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		p = d
		q = E
		r = F
		s = g
		t = S
		u = y
		v = k
		w = 3
		goto a
	}
	goto v
w:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = cp
	goto x
y:
	if aj != 0 {
		aP = d + 20
		cs = *(*int32)(unsafe.Add(a, uint32(aP)))
		ct = *(*int32)(unsafe.Add(a, uint32(d)))
		T = ct >> 15
		U = aP
		V = cs
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ap = cr
	goto M
A:
	aQ = 0
	m.StepsLeft = b - 1
	cv = Fn3688(m, e, T, V, 14, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		p = d
		q = T
		r = U
		s = g
		t = V
		u = y
		v = k
		w = 4
		goto a
	}
	n = cv
	goto B
C:
	aR = 4
	aS = n + aR
	ak = k + aR
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cy
	*(*int32)(unsafe.Add(a, uint32(ak))) = n
	*(*int32)(unsafe.Add(a, uint32(n+8))) = k
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		goto aq
	}
ar:
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	W = cA >> 15
	X = cz
	al = ak
	goto D
aq:
	*(*int32)(unsafe.Add(a, uint32(aT+8))) = n
	goto ar
E:
	aU = 0
	m.StepsLeft = b - 1
	cC = Fn3688(m, e, W, X, 57, aU, aU)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		p = d
		q = W
		r = X
		s = n
		t = al
		u = y
		v = k
		w = 5
		goto a
	}
	o = cC
	goto F
G:
	Y = i + 12
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aV
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(aV+4))) = o
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z != 0 {
		goto as
	}
at:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = cG
	am = cF >> 15
	an = Y
	goto H
as:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = Z
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = o
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	goto at
I:
	aW = 0
	m.StepsLeft = b - 1
	cI = Fn3688(m, e, am, aa, 9, aW, aW)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = aa
		q = am
		r = an
		s = o
		t = al
		u = y
		v = k
		w = 6
		goto a
	}
	G = cI
	goto J
K:
	aX = 8
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(G+aX))) = aY
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(aY+aZ))) = G
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+aX))) = G
	*(*int32)(unsafe.Add(a, uint32(G+aZ))) = ao
	a0 = ao
	goto L
N:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aq
	goto b
O:
	m.G0 = c + 16
	goto P
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, e, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, d, h, c, F, v, aa, ao, ap, aq, ar, as, bk, bl, bm int32
	var bn, bo, bp, bq, i, br, bs, at, au, bt, ab, w, f, bu, bv, bw int32
	var G, H, I, bx, av, ac, by, bz, y, bA, ad, aw, bB, J, j, bC int32
	var bD, ax, ay, bE, az, bF, aA, aB, ae, K, bG, aC, bH, aD, bI, x int32
	var bJ, aE, af, aF, L, N, bK, bL, bM, O, bN, bO, aG, aH, aI, aJ int32
	var bP, bQ, aK, bR, P, z, A, B, bS, Q, bT, aL, bU, bV, C, bW int32
	var ag, aM, bX, bY, R, S, s, T, bZ, aN, b0, b1, t, b2, ah, D int32
	var U, b3, b4, b5, aO, V, W, ai, b6, X, b7, aP, b8, b9, E, ca int32
	var aj, ak, aQ, aR, aS, aT, aU, aV, aW, aX, cb, aY, cc, Y, al, aZ int32
	var am, cd, a0, ce, cf, Z, cg, a1, a2, a3, ch, an, ci, k, l, n int32
	var o, p, q, r, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto c
	}
	d = l0
	h = l1
	c = l2
	F = l3
	v = l4
	aa = l5
	ao = u
	ap = u
	aq = u
	ar = u
	as = u
d:
	bk = m.G1
	if bk == 2 {
		goto e
	}
	i = u
f:
	br = m.G1
	if br == 0 {
		goto g
	}
	ab = ao
	w = aq
	f = ar
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	G = ab
	H = ap
	I = as
j:
	bx = m.G1
	av = 0
	if base.B2i32(bx == av)|base.B2i32(i == av) != 0 {
		goto k
	}
	y = G
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	J = y
	j = I
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	ae = J
	K = H
p:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	x = K
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	L = ae
	N = x
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	O = L
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	aG = O
x:
	aH = aG
	aI = N
	aJ = w
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	P = v
	z = aH
	A = aI
	B = aJ
A:
	bS = m.G1
	if bS == 0 {
		goto B
	}
	Q = P
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	C = z
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	R = Q
	S = C
	s = A
	T = B
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	t = S
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	D = R
	U = T
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	b5 = m.G1
	if b5 == 0 {
		aU = D
		aV = t
		aW = s
		aX = U
		goto N
	}
	aO = D
	V = t
	W = s
	ai = U
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	X = aO
Q:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 6) != 0 {
		goto R
	}
	E = W
S:
	ca = m.G1
	if ca == 0 {
		goto T
	}
	aR = X
	aS = V
	aT = ai
U:
	aU = aR
	aV = aS
	aW = E
	aX = aT
N:
	cb = m.G1
	if cb == 0 {
		goto V
	}
	Y = c
	al = aU
	aZ = aV
	am = aW
W:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 7) != 0 {
		goto X
	}
	Z = Y
Y:
	cg = m.G1
	if cg == 0 {
		goto Z
	}
aa:
	an = am
b:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	be = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a9
	h = bj
	c = ba
	F = bb
	v = bc
	aa = bd
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = r
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = q
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 44
	m.StepsLeft = b
	return 0
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto f
g:
	bs = m.G0
	at = bs + -64
	m.G0 = at
	au = c + 24
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	ab = bt
	w = au
	f = at
	goto h
i:
	if ab != 0 {
		bv = *(*int32)(unsafe.Add(a, uint32(c+20)))
		bw = *(*int32)(unsafe.Add(a, uint32(c)))
		G = bw >> 15
		H = 0
		I = bv
		goto j
	}
	an = 1
	goto b
k:
	ac = 0
	m.StepsLeft = b - 1
	by = Fn3688(m, d, G, I, 18, ac, ac)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		k = c
		l = v
		n = G
		o = H
		p = w
		q = I
		r = ac
		goto a
	}
	y = by
	goto l
m:
	ad = h + 12
	aw = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aw
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = y
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	J = bB
	j = ad
	goto n
o:
	if J != 0 {
		L = J
		N = H
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ax = bD - -64
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		goto ac
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	az = bE + 36
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = az
	aB = bF
ad:
	ae = aA
	K = aB
	goto p
ac:
	aA = ax
	aB = ay
	goto ad
q:
	aC = 0
	m.StepsLeft = b - 1
	bH = Fn3688(m, d, K, -1, 14, aC, aC)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bI = m.G1
	if bI == aD {
		k = c
		l = v
		n = ae
		o = K
		p = w
		q = j
		r = aD
		goto a
	}
	x = bH
	goto r
s:
	aE = h + 12
	af = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = af
	*(*int32)(unsafe.Add(a, uint32(aE))) = x
	aF = af + 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aH = aF
	aI = x
	aJ = af
	goto y
u:
	m.StepsLeft = b - 1
	bL = Fn3695(m, d, h, L, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		k = c
		l = v
		n = L
		o = N
		p = w
		q = j
		r = 2
		goto a
	}
	O = bL
	goto v
w:
	bO = base.B2i32(O == 0)
	if O == 0 {
		an = N
		goto b
	}
	aG = bO
	goto x
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = c + 20
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = base.B2i32(v == 0)
	z = bR
	A = bQ >> 15
	B = aK
	goto A
B:
	if P != 0 {
		aO = P
		V = z
		W = A
		ai = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 5
	Q = f + 32
	goto C
D:
	aL = 1
	m.StepsLeft = b - 1
	bU = Fn3691(m, d, A, z, 56, aL, Q)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aL {
		k = c
		l = Q
		n = z
		o = A
		p = B
		q = j
		r = 3
		goto a
	}
	C = bU
	goto E
F:
	ag = h + 12
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = C
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 5
	R = bY >> 15
	S = bX
	s = ag
	T = f + 16
	goto G
H:
	aN = 1
	m.StepsLeft = b - 1
	b0 = Fn3691(m, d, R, S, 64, aN, T)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aN {
		k = c
		l = R
		n = S
		o = s
		p = T
		q = j
		r = 4
		goto a
	}
	t = b0
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = t
	D = aa + 3
	U = ah
	goto K
L:
	m.StepsLeft = b - 1
	Fn3827(m, d, h, c, D)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		k = c
		l = D
		n = t
		o = s
		p = U
		q = j
		r = 5
		goto a
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 5
	X = f + 48
	goto Q
R:
	aP = 1
	m.StepsLeft = b - 1
	b8 = Fn3691(m, d, W, V, 64, aP, X)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aP {
		k = c
		l = X
		n = V
		o = W
		p = ai
		q = j
		r = 6
		goto a
	}
	E = b8
	goto S
T:
	aj = h + 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(aj))) = E
	aQ = ak + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	aR = aQ
	aS = aj
	aT = ak
	goto U
V:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	Y = cc
	al = aY >> 15
	aZ = aY
	am = 1
	goto W
X:
	a0 = 1
	m.StepsLeft = b - 1
	ce = Fn3691(m, d, al, Y, 15, a0, f)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == a0 {
		k = Y
		l = al
		n = aZ
		o = am
		p = aX
		q = j
		r = 7
		goto a
	}
	Z = ce
	goto Y
Z:
	a1 = h + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(Z+8))) = a2
	*(*int32)(unsafe.Add(a, uint32(a1))) = Z
	*(*int32)(unsafe.Add(a, uint32(a2+4))) = Z
	a3 = F + 28
	ch = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ch + 1
	goto aa
ab:
	m.G0 = f - -64
	m.StepsLeft = b
	return an
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cy, cz, cA, cB, cC, i, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var d, e, l, be, bf, bg, H, C, x, cM, cN, cO, cP, cQ, cR, cS int32
	var j, cT, bh, bi, bj, bk, I, y, J, ay, bl, cU, K, W, cV, az int32
	var cW, bm, bn, X, aA, aB, bo, bp, bq, cX, br, bs, aC, bt, bu, bv int32
	var bw, bx, aD, aE, aF, aG, aH, cY, L, N, c, O, P, cZ, by, c0 int32
	var bz, c1, c2, c3, c4, c5, c6, c7, Y, c8, c9, da, db, dc, dd, de int32
	var df, bA, bB, dg, dh, bC, di, dj, dk, dl, dm, dn, bD, do, dp, dq int32
	var dr, ds, bE, dt, aI, du, aJ, dv, bF, dw, dx, dy, dz, dA, bG, dB int32
	var dC, Z, bH, dD, dE, dF, dG, dH, dI, dJ, bI, dK, dL, aK, dM, bJ int32
	var dN, dO, bK, dP, dQ, dR, dS, dT, dU, dV, bL, dW, dX, dY, bM, bN int32
	var dZ, bO, g, d0, aa, d1, bP, z, A, bQ, B, bR, d2, Q, bS, bT int32
	var R, S, ab, d3, ac, bU, bV, bW, bX, bY, aL, aM, bZ, b0, b1, b2 int32
	var b3, aN, b4, b5, d4, b6, b7, b8, b9, ca, cb, cc, D, T, aO, d5 int32
	var d6, d7, ad, d8, d9, ea, eb, ae, cd, ce, cf, af, ag, ah, ai, aj int32
	var ec, ed, U, ee, cg, ef, E, eg, eh, ei, ej, ek, F, el, em, en int32
	var eo, ep, eq, f, ch, ci, ak, aP, al, er, es, et, eu, ev, ew, ex int32
	var aQ, ey, aR, ez, cj, ck, am, aS, eA, aT, aU, aV, cl, eB, V, an int32
	var ao, ap, aq, eC, cm, eD, eE, aW, eF, aX, aY, aZ, a0, a1, eG, eH int32
	var cn, eI, co, ar, eJ, cp, cq, cr, cs, ct, cu, eK, eL, eM, eN, eO int32
	var eP, G, eQ, eR, eS, cv, eT, a2, eU, eV, eW, cw, cx, eX, a3, as int32
	var at, au, av, aw, eY, eZ, ax, e0, e1, e2, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, e3, e4, bd, e5, e6, e7, n, o, p, q, r, s, t int32
	var u, v, w, e8, e9, fa, fb, fc, fd, k, fe, ff, fg int32
	_ = d9
	h = 0
	cy = m.G1
	if cy == 2 {
		goto k
	}
	d = l0
	e = l1
	l = l2
	be = h
	bf = h
	bg = h
	H = h
	C = h
	x = h
l:
	cM = m.G1
	if cM == 2 {
		goto m
	}
	j = h
n:
	cT = m.G1
	if cT == 0 {
		goto o
	}
	I = h
	y = be
	J = bf
	ay = bg
	bl = h
p:
	cU = m.G1
	if cU == 0 {
		goto q
	}
	L = l
	N = y
	c = J
	O = ay
	P = H
r:
	cZ = m.G1
	if L != 0 {
		goto s
	}
	by = 1
t:
	if by != 0 {
		goto u
	}
	aJ = C
v:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	bO = aJ
x:
	g = bO
y:
	d0 = m.G1
	if d0 != 0 {
		goto z
	}
	aa = base.B2i32(c <= 0)
A:
	d1 = m.G1
	if d1 == 0 {
		goto B
	}
	bP = aa
	z = x
C:
	A = bP
	bQ = N
	B = O
	bR = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	D = bQ
	T = B
	aO = bR
F:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	ad = aO
H:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	ce = A
	cf = ad
L:
	af = ce
	ag = D
	ah = T
	ai = cf
	aj = z
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	U = d
O:
	ee = m.G1
	if U != 0 {
		goto P
	}
	cg = 1
Q:
	if cg != 0 {
		goto R
	}
	cx = U
S:
	eX = m.G1
	if eX == 0 {
		goto T
	}
	a3 = cx
	as = af
	at = ag
	au = ah
	av = ai
	aw = aj
c:
	eY = m.G1
	if eY == 0 {
		goto U
	}
	ax = a3
V:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	e2 = m.G1
	if e2 == 0 {
		goto Y
	}
	a4 = ax
	a5 = e
	a6 = as
	a7 = at
	a8 = c
	a9 = au
	ba = av
	bb = g
	bc = aw
d:
	e3 = m.G1
	if e3 == 0 {
		goto Z
	}
	bd = a4
aa:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	e7 = m.G1
	if e7 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 36
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = cD
	e = cL
	l = cE
	be = cF
	bf = cG
	bg = cH
	H = cI
	C = cJ
	x = cK
	goto l
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = w
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = v
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 36
	m.StepsLeft = b
	return 0
m:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto n
o:
	bh = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = bi + l
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	I = bk
	y = bh
	J = bj
	ay = bk & 1
	bl = bi
	goto p
q:
	if ay == 0 {
		goto ae
	}
	az = l + 1
	cW = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(cW) < uint32(az) {
		a4 = d
		a5 = e
		a6 = l
		a7 = y
		a8 = J
		a9 = az
		ba = H
		bb = C
		bc = x
		goto d
	}
	aE = y
	aF = int32(uint32(I) >> 1)
	aG = az
	aH = H
e:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	L = base.B2i32(0 <= cY)
	N = aE
	c = aF
	O = aG
	P = aH
	goto r
af:
	bm = K - 1
	bn = 3
	X = bm & bn
	if uint32(K-2) < uint32(bn) {
		goto ag
	}
	aA = 0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA + 4
	if bm&-4 != aB {
		aA = aB
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aB+J-3)))
	bp = 16711935
	bq = base.I32_rotr(bo&bp, int32(8)) | base.I32_rotr(bo, int32(24))&bp
	cX = base.B2i32(X == 0)
	if X == 0 {
		aE = X
		aF = bq
		aG = W
		aH = cX
		goto e
	}
	br = bq
	bs = aA + 5
ai:
	aC = bl + (bs + l)
	bt = X
	bu = br
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bw = bv | bu<<8
	bx = 1
	aD = bt - bx
	if aD != 0 {
		aC = aC + bx
		bt = aD
		bu = bw
		goto aj
	}
	aE = aD
	aF = bw
	aG = W
	aH = bv
	goto e
ae:
	if I != 0 {
		goto ak
	}
	K = 9
al:
	W = K + l
	cV = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(W) <= uint32(cV) {
		goto af
	}
	a4 = d
	a5 = e
	a6 = l
	a7 = y
	a8 = J
	a9 = W
	ba = H
	bb = C
	bc = x
	goto d
ak:
	K = base.I32_ctz(I) + 1
	goto al
ag:
	br = int32(uint32(I) >> (uint(K) % 32))
	bs = 1
	goto ai
s:
	by = cZ
	goto t
u:
	c0 = m.G1
	bz = 0
	if base.B2i32(c0 == bz)|base.B2i32(j == bz) != 0 {
		goto am
	}
	aI = C
an:
	du = m.G1
	if du == 0 {
		g = aI
		goto y
	}
	aJ = aI
	goto v
am:
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	Y = c
ap:
	c8 = m.G1
	c9 = m.G1
	if c9 == 2 {
		goto aq
	}
	bA = 0
ar:
	if base.B2i32(c8 == 0)|base.B2i32(bA == 0) != 0 {
		goto as
	}
	bC = Y
at:
	di = m.G1
	if di == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = C
		v = x
		w = 0
		goto a
	}
	aI = bE
	goto an
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	Y = c7
	goto ap
av:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bB
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bD
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = Y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bD
	bE = 0
	goto f
aq:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bA = df
	goto ar
as:
	bB = 0
	m.StepsLeft = b - 1
	dg = Fn1339(m, bB, Y)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto av
	}
	bC = dg
	goto at
au:
	bE = bC
	goto f
w:
	bF = 0
	dw = m.G1
	if dw == 2 {
		goto aw
	}
	Z = c
	bH = bF
ax:
	dD = m.G1
	if dD == 2 {
		goto ay
	}
	bI = bF
az:
	dK = m.G1
	if dK == 0 {
		goto aA
	}
	aK = bH
aB:
	dM = m.G1
	bJ = 0
	if base.B2i32(dM == bJ)|base.B2i32(bI == bJ) != 0 {
		goto aC
	}
	bK = Z
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bN = 1
	dZ = m.G1
	if dZ == bN {
		n = d
		o = e
		p = L
		q = N
		r = c
		s = O
		t = P
		u = aJ
		v = x
		w = bN
		goto a
	}
	bO = bM
	goto x
aw:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	dC = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Z = dB
	bH = dC
	goto ax
aF:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	bM = 0
	goto g
ay:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bI = dJ
	goto az
aA:
	dL = *(*int32)(unsafe.Add(a, _consts[48]))
	aK = dL
	goto aB
aC:
	m.StepsLeft = b - 1
	dN = Fn1339(m, aK, Z)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aF
	}
	bK = dN
	goto aD
aE:
	bM = bK
	goto g
z:
	aa = L
	goto A
B:
	if aa != 0 {
		af = aa
		ag = N
		ah = O
		ai = P
		aj = x
		goto M
	}
	bP = 0
	z = d - -64
	goto C
E:
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = bS + B
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if R&1 == 0 {
		goto aG
	}
	ac = B + 1
	bU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bV = base.B2i32(uint32(bU) < uint32(ac))
	if uint32(bU) < uint32(ac) {
		a3 = d
		as = A
		at = Q
		au = ac
		av = bV
		aw = z
		goto c
	}
	ca = int32(uint32(R) >> 1)
	cb = ac
	cc = bV
aH:
	D = ca
	T = cb
	aO = cc
	goto F
aI:
	bW = S - 1
	bX = 3
	bY = bW & bX
	if uint32(S-2) < uint32(bX) {
		goto aJ
	}
	aL = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL + 4
	if aM != bW&-4 {
		aL = aM
		goto aK
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM+bT-3)))
	b0 = 16711935
	b1 = base.I32_rotr(bZ&b0, int32(8)) | base.I32_rotr(bZ, int32(24))&b0
	if bY == 0 {
		b9 = b1
		goto aL
	}
	b2 = b1
	b3 = aL + 5
aM:
	aN = bS + (b3 + B)
	b4 = b2
	b5 = bY
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	b6 = d4 | b4<<8
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		aN = aN + b7
		b4 = b6
		b5 = b8
		goto aN
	}
	b9 = b6
aL:
	ca = b9
	cb = ab
	cc = ab
	goto aH
aG:
	if R != 0 {
		goto aO
	}
	S = 9
aP:
	ab = S + B
	d3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(ab) <= uint32(d3) {
		goto aI
	}
	a3 = d
	as = A
	at = Q
	au = B
	av = ab
	aw = z
	goto c
aO:
	S = base.I32_ctz(R) + 1
	goto aP
aJ:
	b2 = int32(uint32(R) >> (uint(S) % 32))
	b3 = 1
	goto aM
G:
	m.StepsLeft = b - 1
	d6 = Fn3709(m, d, D)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = aO
		u = g
		v = z
		w = 2
		goto a
	}
	ad = d6
	goto H
I:
	m.StepsLeft = b - 1
	d9 = Fn1353(m, g, ad)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		n = d
		o = e
		p = A
		q = D
		r = c
		s = T
		t = ad
		u = g
		v = z
		w = 3
		goto a
	}
	goto J
K:
	ae = A + 1
	cd = base.B2i32(c != ae)
	if c != ae {
		A = ae
		bQ = D
		B = T
		bR = cd
		goto D
	}
	ce = ae
	cf = cd
	goto L
N:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = base.B2i32(ed&64 == 0)
	goto O
P:
	cg = ee
	goto Q
R:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 4) != 0 {
		goto aQ
	}
	a2 = U
aR:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 5) != 0 {
		goto aS
	}
	cw = a2
aT:
	cx = cw
	goto S
aQ:
	E = 0
	eg = m.G1
	if eg == 2 {
		goto aU
	}
	f = g
	ch = E
	ci = E
	ak = E
	aP = E
	al = E
aV:
	er = m.G1
	if er == 2 {
		goto aW
	}
	aQ = E
aX:
	ey = m.G1
	if ey != 0 {
		goto aY
	}
	aR = base.B2i32(f == 0)
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	am = aR
	aS = ci
a1:
	eA = m.G1
	if eA == 0 {
		goto a2
	}
	V = am
	an = aS
	ao = ak
	ap = aP
	aq = al
a3:
	eC = m.G1
	cm = 0
	if base.B2i32(eC == cm)|base.B2i32(aQ == cm) != 0 {
		goto a4
	}
	aW = an
a5:
	eF = m.G1
	if eF == 0 {
		goto a6
	}
a7:
	aX = V
	aY = aW
	aZ = ao
	a0 = ap
	a1 = aq
h:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aQ == 1) != 0 {
		goto a8
	}
	co = f
a9:
	ar = co
b:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		n = U
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 4
		goto a
	}
	a2 = cv
	goto aR
aU:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 24
	ek = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	em = *(*int32)(unsafe.Add(a, uint32(F)+4))
	en = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f = el
	ch = em
	ci = eq
	ak = en
	aP = eo
	al = ep
	goto aV
j:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = cu
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = ct
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	cv = 0
	goto i
aW:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aQ = ex
	goto aX
aY:
	aR = ch
	goto aZ
a0:
	if aR != 0 {
		ar = f
		goto b
	}
	if f&3 != 0 {
		ar = f
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = cj & 2048
	if ck != 0 {
		ar = f
		goto b
	}
	am = cj & 16789504
	aS = ck
	goto a1
a2:
	if am != 0 {
		aX = am
		aY = aS
		aZ = ak
		a0 = aP
		a1 = al
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aU = f + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= aT {
		aX = aT
		aY = aV
		aZ = ak
		a0 = aU
		a1 = al
		goto h
	}
	cl = f + 20
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	V = aT
	an = aV
	ao = eB
	ap = aU
	aq = cl
	goto a3
a4:
	m.StepsLeft = b - 1
	eD = Fn2886(m, ao, V, 4, an)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		cp = V
		cq = an
		cr = ao
		cs = ap
		ct = aq
		cu = 0
		goto j
	}
	aW = eD
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ap))) = V
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	goto a7
a8:
	m.StepsLeft = b - 1
	eH = Fn4351(m, f)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eI = m.G1
	if eI == cn {
		cp = aX
		cq = aY
		cr = aZ
		cs = a0
		ct = a1
		cu = cn
		goto j
	}
	co = eH
	goto a9
ba:
	cv = ar
	goto i
aS:
	m.StepsLeft = b - 1
	eV = Fn4933(m, g)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		n = a2
		o = e
		p = af
		q = ag
		r = c
		s = ah
		t = ai
		u = g
		v = aj
		w = 5
		goto a
	}
	cw = eV
	goto aT
T:
	m.StepsLeft = b
	return g
U:
	eZ = *(*int32)(unsafe.Add(a, _consts[28]))
	ax = eZ
	goto V
W:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16869179, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		n = ax
		o = e
		p = as
		q = at
		r = c
		s = au
		t = av
		u = g
		v = aw
		w = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	e4 = *(*int32)(unsafe.Add(a, _consts[28]))
	bd = e4
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2269(m, bd, 16869179, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		n = bd
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = bb
		v = bc
		w = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3959(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b3, b4, b5, b6, b7, d, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, f, x, a6, a7, a8, a9, ba, ao, aL int32
	var y, i, j, k, l, n, o, co, cp, cq, cr, cs, ct, cu, s, cv int32
	var cw, av, bb, cx, t, p, aw, h, z, cy, bc, cz, cA, ax, cB, aM int32
	var q, aN, bd, be, A, ay, aO, bf, cC, bg, cD, az, aA, bh, bi, bj int32
	var bk, cE, bl, cF, aP, bm, bn, aQ, cG, bo, bp, bq, br, aB, B, r int32
	var ap, aC, C, cH, bs, aD, aq, aE, cI, cJ, bt, cK, aR, cL, bu, cM int32
	var cN, cO, cP, cQ, cR, cS, D, cT, cU, cV, cW, cX, cY, cZ, bv, c0 int32
	var c1, bw, aF, c2, bx, c3, c4, by, bz, aS, c5, bA, c6, c7, c8, c9 int32
	var da, db, bB, dc, dd, de, df, dg, dh, di, dj, bC, E, aG, aH, dk int32
	var bD, dl, bE, aI, dm, bF, bG, ar, F, G, H, I, J, aT, g, aU int32
	var aV, aW, aX, aY, dn, do, dp, dq, dr, bH, bI, bJ, ds, as, bK, dt int32
	var bL, bM, bN, aZ, bO, bP, a0, bQ, bR, du, bS, a1, dv, a2, bT, dw int32
	var bU, dx, dy, at, u, au, aJ, K, L, dz, dA, dB, aK, dC, bV, a3 int32
	var bW, bX, dD, bY, dE, bZ, a4, dF, dG, dH, v, N, O, P, Q, R int32
	var w, S, T, U, V, W, X, Y, dI, a5, dJ, b0, b1, b2, dK, dL int32
	var dM, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var dN, dO, dP, dQ, dR, dS, e, dT, dU, dV int32
	var dW, dX, dY int64
	c = 0
	b3 = m.G1
	if b3 == 2 {
		goto g
	}
	f = l0
	x = l1
	a6 = c
	a7 = c
	a8 = c
	a9 = c
	ba = c
	ao = c
	aL = c
	y = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
h:
	co = m.G1
	if co == 2 {
		goto i
	}
	s = c
j:
	cv = m.G1
	if cv == 0 {
		goto k
	}
	t = a6
	p = a7
	aw = a8
	h = a9
	z = ba
l:
	cy = m.G1
	bc = 0
	if base.B2i32(cy == bc)|base.B2i32(s == bc) != 0 {
		goto m
	}
	ax = aw
n:
	cB = m.G1
	if cB == 0 {
		goto o
	}
	aB = t
	B = ax
	r = z
	ap = ao
	aC = aL
	C = y
p:
	cH = m.G1
	if cH == 0 {
		goto q
	}
	aD = aB
	aq = p
	aE = ap
r:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	aR = aD
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
v:
	di = m.G1
	if di == 0 {
		goto w
	}
	bC = aR
x:
	E = bC
	aG = aq
	aH = aE
c:
	dk = m.G1
	if dk == 0 {
		goto y
	}
	bF = E
	bG = aG
	ar = aC
	F = C
	G = i
	H = j
	I = k
	J = l
z:
	aT = bF
	g = bG
	aU = B
	aV = r
	aW = aH
	aX = n
	aY = o
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = m.G1
	if dn == 0 {
		goto B
	}
	at = aT
	u = aU
	au = aV
	aJ = aW
	K = aX
	L = aY
C:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(s == 3) != 0 {
		goto D
	}
	aK = aJ
E:
	dC = m.G1
	if aK != 0 {
		goto F
	}
	bV = 1
G:
	if bV == 0 {
		goto H
	}
	dE = m.G1
	if dE == 0 {
		goto I
	}
	a4 = f
J:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 4) != 0 {
		goto K
	}
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	v = a4
	N = at
	O = g
	P = u
	Q = au
	R = aK
	w = ar
	S = F
	T = G
	U = H
	V = I
	W = J
	X = K
	Y = L
b:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	b1 = N
	b2 = O
O:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(s == 5) != 0 {
		goto P
	}
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
g:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + -64
	b7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = b8
	x = cn
	a6 = ca
	a7 = b9
	a8 = cb
	a9 = cc
	ba = cd
	ao = ce
	aL = cf
	y = cg
	i = ch
	j = ci
	k = cj
	l = ck
	n = cl
	o = cm
	goto h
a:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = an
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = am
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - -64
	m.StepsLeft = b
	return
i:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	s = cu
	goto j
k:
	cw = m.G0
	av = cw - 16
	m.G0 = av
	bb = *(*int32)(unsafe.Add(a, uint32(x+8)))
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = f
	t = cx
	p = bb
	aw = bb + 36
	h = av
	z = av + 12
	goto l
m:
	m.StepsLeft = b - 1
	cz = Fn5738(m, aw, f, z)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		Z = f
		aa = t
		ab = p
		ac = aw
		ad = z
		ae = ao
		af = aL
		ag = y
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 0
		goto a
	}
	ax = cz
	goto n
o:
	if ax == 0 {
		goto T
	}
	aM = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == aM {
		v = f
		N = t
		O = p
		P = q
		Q = z
		R = ao
		w = aM
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	aN = q + 4
	bd = *(*int32)(unsafe.Add(a, uint32(aN)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if be != 0 {
		goto U
	}
	bi = c
	bj = c
V:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bi
	if bj == 0 {
		v = f
		N = t
		O = p
		P = q
		Q = aN
		R = bd
		w = aM
		S = y
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bk = f + 8
	cE = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cE - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	cF = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = 0
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if bm == aP {
		br = aP
		goto W
	}
	bn = aP
	aQ = bm
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bo = 1
	bp = int32(uint32(cG^-1)>>(uint(bo)%32))&bo + bn
	bq = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	if bq != 0 {
		bn = bp
		aQ = bq
		goto X
	}
	br = bp
W:
	aB = f
	B = q
	r = cF
	ap = bd
	aC = bl
	C = br
	goto p
T:
	v = f
	N = t
	O = p
	P = ax
	Q = z
	R = ao
	w = 0
	S = y
	T = i
	U = j
	V = k
	W = l
	X = n
	Y = o
	goto b
U:
	A = be
	ay = c
	aO = c
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	cC = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if t == cC {
		goto Z
	}
	if bf&2 != 0 {
		az = ay
		aA = aO
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+4)))
	az = cD | ay
	aA = aO
d:
	bh = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if bh != 0 {
		A = bh
		ay = az
		aO = aA
		goto Y
	}
	bi = az
	bj = aA
	goto V
Z:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(q+16))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(A))) = bf | 2
	az = ay
	aA = bg
	goto d
q:
	if r != 0 {
		E = aB
		aG = p
		aH = ap
		goto c
	}
	bs = base.B2i32(ap == 0)
	if ap == 0 {
		E = aB
		aG = p
		aH = bs
		goto c
	}
	aD = p + 36
	aq = h + 8
	aE = bs
	goto r
s:
	m.StepsLeft = b - 1
	cJ = Fn5749(m, aD, aq, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cK = m.G1
	if cK == bt {
		Z = f
		aa = aD
		ab = aq
		ac = B
		ad = r
		ae = aE
		af = aC
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = bt
		goto a
	}
	aR = cJ
	goto t
u:
	bu = 0
	cM = m.G1
	if cM == 2 {
		goto aa
	}
	D = B
ab:
	cT = m.G1
	if cT == 2 {
		goto ac
	}
	bv = bu
ad:
	c0 = m.G1
	c1 = m.G1
	if c1 != 0 {
		goto ae
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if bw != 0 {
		goto af
	}
ag:
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(D+16))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	by = c4
ah:
	if by != 0 {
		goto ai
	}
	bz = 1
aj:
	aS = 0
	c5 = m.G1
	if base.B2i32(c5 == aS)|base.B2i32(bv == aS) != 0 {
		goto ak
	}
	bA = aS
al:
	if bA != 0 {
		goto am
	}
e:
	dh = m.G1
	if dh == 1 {
		Z = f
		aa = aR
		ab = aq
		ac = B
		ad = r
		ae = aE
		af = aC
		ag = C
		ah = i
		ai = j
		aj = k
		ak = l
		al = n
		am = o
		an = 2
		goto a
	}
	goto v
aa:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	D = cS
	goto ab
an:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + bB
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = D
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + bB
	goto e
ac:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	bv = cZ
	goto ad
ae:
	by = bu
	goto ah
af:
	aF = bw
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 | 2
	bx = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if bx != 0 {
		aF = bx
		goto ao
	}
	goto ag
ai:
	bz = c0
	goto aj
ak:
	bA = bz
	goto al
am:
	m.StepsLeft = b - 1
	Fn7367(m, D)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto an
	}
	goto e
w:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = dj
	goto x
y:
	bD = 1
	dl = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if C != dl {
		v = f
		N = E
		O = aG
		P = B
		Q = r
		R = aH
		w = bD
		S = C
		T = i
		U = j
		V = k
		W = l
		X = n
		Y = o
		goto b
	}
	bE = E + 4
	aI = *(*int32)(unsafe.Add(a, uint32(bE)))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	bF = bE
	bG = 0
	ar = bD
	F = aI + 86
	G = r | r<<5&768
	H = dm
	I = aI + 88
	J = aI + 80
	goto z
B:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if do&128 == 0 {
		goto ap
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+24)))
	bH = dr
aq:
	if uint32(bH) <= uint32(g) {
		v = f
		N = aT
		O = g
		P = aU
		Q = aV
		R = aW
		w = ar
		S = F
		T = G
		U = H
		V = I
		W = J
		X = aX
		Y = aY
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = 0
	ds = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ds+60)))
	bK = *(*int32)(unsafe.Add(a, uint32(as)))
	switch bK {
	case 0:
		a2 = bJ
		goto f
	case 1:
		goto ar
	default:
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bL = as + (dt+bK<<3+15)&-8
	if g <= 53 {
		goto as
	}
	aZ = g - 54
	bO = bL + int32(uint32(aZ)>>9)*80
	bP = bO + 48
	a0 = int32(uint32(aZ)>>6) & 7
	if a0 != 0 {
		goto at
	}
	bR = 0
au:
	dY = *(*int64)(unsafe.Add(a, uint32(bP+a0<<3+16)))
	du = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = base.I32_wrap_i64(base.I64_popcnt(dY<<(uint(base.I64_extend_i32_u(aZ^-1))%64))) + (du + bR)
av:
	a1 = as + bS<<3
aw:
	if a1 == 0 {
		a2 = bJ
		goto f
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(a1+4))))
	a2 = dv
f:
	bT = 12
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bI+bT))))
	bU = H + g<<2
	dx = *(*int32)(unsafe.Add(a, uint32(bU)))
	dy = *(*int32)(unsafe.Add(a, _consts[49]))
	at = a2
	u = bU
	au = dw
	aJ = dy
	K = dx
	L = h + bT
	goto C
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	bH = dp & 8191
	goto aq
ar:
	a1 = as + 8
	goto aw
as:
	bM = 9
	bN = base.I32_div_s(g, bM)
	dW = *(*int64)(unsafe.Add(a, uint32(bL+bN<<3)))
	bS = base.I32_wrap_i64(int64(uint64(dW)>>(uint(base.I64_extend_i32_u((g-bN*bM)*7))%64))) & 127
	goto av
at:
	dX = *(*int64)(unsafe.Add(a, uint32(bO+56)))
	bQ = 9
	bR = base.I32_wrap_i64(int64(uint64(dX)>>(uint(base.I64_extend_i32_u(a0*bQ-bQ))%64))) & 511
	goto au
D:
	m.StepsLeft = b - 1
	dA = Fn5738(m, aJ, K, L)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		Z = f
		aa = at
		ab = g
		ac = u
		ad = au
		ae = aJ
		af = ar
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 3
		goto a
	}
	aK = dA
	goto E
F:
	bV = dC
	goto G
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = au | G
	if bW&at != 0 {
		goto ax
	}
	bX = 8
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(a3+bX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	bY = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	aT = bY
	g = g + bY
	aU = u
	aV = bW
	aW = a3
	aX = K
	aY = L
	goto A
ax:
	bX = 12
	goto ay
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	a4 = bZ
	goto J
K:
	m.StepsLeft = b - 1
	Fn2289(m, 16823603, h)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		Z = a4
		aa = at
		ab = g
		ac = u
		ad = au
		ae = aK
		af = ar
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a5 = x + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	b0 = w + dJ
	*(*int32)(unsafe.Add(a, uint32(a5))) = b0
	b1 = b0
	b2 = a5
	goto O
P:
	m.StepsLeft = b - 1
	Fn3958(m, v, 2419, x)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		Z = v
		aa = b1
		ab = b2
		ac = P
		ad = Q
		ae = R
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		ak = W
		al = X
		am = Y
		an = 5
		goto a
	}
	goto Q
R:
	m.G0 = h + 16
	goto S
}
func Fn3968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bG, bH, bI, bJ, bK, ab, bL, bM, bN, y, ac, aM, bO, bP, bQ int32
	var bR, bS, bT, bU, L, bV, aN, aO, N, bW, bX, bY, aP, ad, G, bZ int32
	var aQ, b0, b1, O, b2, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, aR, aS, c, z, aT, A, w, B, ae, ch, ci, cj int32
	var ck, cl, cm, cn, g, co, cp, aU, aV, cq, H, x, C, cr, cs, ct int32
	var af, aW, ag, cu, ah, aX, ai, aj, cv, aY, P, cw, cx, cy, cz, cA int32
	var I, cB, cC, cD, cE, cF, ak, al, Q, aZ, a0, cG, cH, cI, cJ, cK int32
	var cL, cM, a1, cN, cO, am, a2, cP, cQ, cR, an, ao, cS, a3, cT, cU int32
	var a4, cV, cW, cX, cY, cZ, c0, c1, J, c2, c3, c4, a5, c5, j, c6 int32
	var a6, c7, a7, c8, K, a8, a9, d, ap, h, k, c9, R, da, db, dc int32
	var dd, de, aq, df, dg, dh, S, ar, ba, di, dj, dk, dl, dm, dn, do int32
	var bb, dp, dq, as, dr, bc, bd, ds, dt, be, du, dv, dw, dx, dy, dz int32
	var dA, at, dB, dC, dD, bf, bg, dE, e, dF, v, dG, dH, dI, dJ, au int32
	var dK, dL, dM, dN, dO, bh, dP, dQ, av, aw, dR, dS, dT, dU, dV, dW int32
	var dX, ax, dY, bi, dZ, d0, ay, d1, d2, bj, d3, D, d4, bk, bl, d5 int32
	var d6, d7, d8, d9, ea, bm, eb, ec, ed, bn, ee, E, ef, eg, eh, ei int32
	var ej, az, ek, el, em, en, eo, bo, ep, eq, aA, aB, er, es, et, eu int32
	var ev, ew, ex, aC, ey, bp, ez, eA, aD, eB, eC, bq, eD, F, eE, br int32
	var bs, eF, eG, eH, eI, eJ, eK, bt, eL, eM, eN, bu, eO, T, eP, eQ int32
	var eR, eS, aE, eT, U, V, W, X, Y, Z, eU, eV, aa, eW, eX, eY int32
	var bv, bw, bx, by, bz, bA, bB, eZ, e0, aF, e1, e2, e3, l, n, o int32
	var p, q, r, s, t, e4, e5, e6, e7, e8, e9, u, fa, fb, fc, bC int32
	var bD, fd, aG, fe, aH, bE, ff, bF, fg, fh, aI, aJ, aK, fi, fj, fk int32
	var fl, fm, fn, aL, fo, fp, fq int32
	_ = eg
	f = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	y = l0
	ac = l2
	aM = f
m:
	bO = m.G1
	if bO == 2 {
		goto n
	}
	L = f
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	aO = f
	N = aM
q:
	bW = m.G1
	if bW == 0 {
		goto r
	}
	ad = y
	G = N
s:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(L == aQ) != 0 {
		goto t
	}
	O = ad
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 1) != 0 {
		goto v
	}
	aG = O
w:
	fe = m.G1
	if fe == 0 {
		goto x
	}
	aH = aG
	bE = G
y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(L == 2) != 0 {
		goto z
	}
A:
	fh = m.G1
	if fh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	bM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	y = bL
	ac = bM
	aM = bN
	goto m
b:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = aK
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aJ
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 12
	m.StepsLeft = b
	return 0
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	L = bU
	goto o
p:
	aN = 2
	aO = base.B2i32(uint32(aN) <= uint32(y))
	N = aN
	goto q
r:
	if aO != 0 {
		aH = y
		bE = N
		goto y
	}
	bX = base.B2i32(y == 0)
	if y == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = bY
D:
	ad = bX
	G = aP
	goto s
C:
	aP = N
	goto D
t:
	m.StepsLeft = b - 1
	b0 = Fn3937(m, ac)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aI = ad
		aJ = G
		aK = 0
		goto b
	}
	O = b0
	goto u
v:
	b3 = m.G1
	if b3 == 2 {
		goto E
	}
	aR = 0
	aS = f
	c = O
	z = f
	aT = f
	A = f
	w = f
	B = f
	ae = G
F:
	ch = m.G1
	if ch == 2 {
		goto G
	}
	g = f
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	H = aR
	x = aS
	C = aT
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ai = H
	aj = x
L:
	cv = m.G1
	aY = 0
	if base.B2i32(cv == aY)|base.B2i32(g == aY) != 0 {
		goto M
	}
	j = ai
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	d = aj
	ap = z
	h = A
	k = B
P:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	e = ap
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	v = w
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 2) != 0 {
		goto W
	}
c:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	E = j
Y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	ei = m.G1
	if ei == 0 {
		goto ab
	}
ac:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	T = E
ae:
	eP = m.G1
	if eP == 0 {
		goto af
	}
ag:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	aE = d
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	U = T
	V = aE
	W = e
	X = h
	Y = v
	Z = k
d:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	aa = c
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	bv = U
	bw = V
	bx = aa
	by = W
	bz = X
	bA = Y
	bB = Z
ap:
	eZ = m.G1
	if eZ == 0 {
		goto aq
	}
	aF = bx
ar:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
at:
	e3 = m.G1
	if e3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bD = 1
	fd = m.G1
	if fd == bD {
		aI = O
		aJ = G
		aK = bD
		goto b
	}
	aG = bC
	goto w
E:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 36
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = cg
	aS = b9
	c = b8
	z = cb
	aT = ca
	A = cc
	w = cd
	B = ce
	ae = cf
	goto F
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 36
	bC = 0
	goto e
G:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	g = cn
	goto H
I:
	cp = m.G0
	aU = cp - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aV+86))))
	H = base.B2i32(cq&32 == 0)
	x = aV
	C = aU
	goto J
K:
	if H == 0 {
		goto av
	}
aw:
	af = *(*int32)(unsafe.Add(a, uint32(x+80)))
	aW = 0
	ag = base.B2i32(af == aW)
	if ag == aW {
		goto ax
	}
	aX = af
ay:
	ai = ag
	aj = aX
	goto L
av:
	cs = *(*int32)(unsafe.Add(a, uint32(x+104)))
	if cs != 0 {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x+108)))
	if ct != c {
		U = H
		V = x
		W = z
		X = A
		Y = w
		Z = B
		goto d
	}
	goto aw
ax:
	cu = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ah = cu & -3
	if ah != 0 {
		bv = ag
		bw = ah
		bx = c
		by = z
		bz = A
		bA = w
		bB = B
		goto ap
	}
	aX = ah
	goto ay
M:
	P = 0
	cw = m.G1
	if cw == 2 {
		goto az
	}
	ak = P
	al = 16
	Q = 17890368
	aZ = P
	a0 = P
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	a1 = P
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	an = aZ
	ao = a0
aE:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(a1 == a3) != 0 {
		goto aF
	}
	a4 = Q
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c5 = m.G1
	if c5 == 1 {
		l = ai
		n = aj
		o = c
		p = z
		q = A
		r = w
		s = B
		t = 0
		goto a
	}
	j = a5
	goto N
az:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ak = cB
	al = cC
	Q = cD
	aZ = cF
	a0 = cE
	goto aA
aI:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = an
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a5 = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a1 = cM
	goto aC
aD:
	cO = m.G0
	am = cO - 16
	m.G0 = am
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a2
	cP = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+328)))
	an = cR
	ao = am
	goto aE
aF:
	m.StepsLeft = b - 1
	cT = Fn2750(m, an, ak, al, Q)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aI
	}
	a4 = cT
	goto aG
aH:
	m.G0 = ao + 16
	a5 = a4
	goto f
O:
	a6 = j + 20
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	a7 = c7 & 1
	if a7 == 0 {
		goto aJ
	}
	K = a6
aK:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	a9 = K + 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	d = K
	ap = a7
	h = K + 4
	k = a9
	goto P
aJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	K = c8
	goto aK
Q:
	R = 0
	da = m.G1
	if da == 2 {
		goto aL
	}
	S = R
	ar = R
	ba = R
aM:
	di = m.G1
	if di == 2 {
		goto aN
	}
	bb = R
aO:
	dp = m.G1
	if dp == 0 {
		goto aP
	}
	as = ba
aQ:
	dr = m.G1
	bc = 0
	if base.B2i32(dr == bc)|base.B2i32(bb == bc) != 0 {
		goto aR
	}
	be = S
aS:
	du = m.G1
	if du == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dE = m.G1
	if dE == bg {
		l = j
		n = d
		o = c
		p = ap
		q = h
		r = w
		s = k
		t = bg
		goto a
	}
	e = bf
	goto R
aL:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	S = df
	ar = dg
	ba = dh
	goto aM
aU:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bf = 0
	goto g
aN:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto aO
aP:
	dq = *(*int32)(unsafe.Add(a, _consts[13]))
	as = dq
	goto aQ
aR:
	bd = 0
	m.StepsLeft = b - 1
	ds = Fn5826(m, as, S, ar, bd)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aU
	}
	be = ds
	goto aS
aT:
	bf = be
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	v = base.B2i32(e == 0)
	goto T
U:
	if v != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2743(m, j, e)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 2
		goto a
	}
	goto c
X:
	au = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	av = au
	aw = au
aW:
	dR = m.G1
	if dR == 2 {
		goto aX
	}
	ax = au
aY:
	dY = m.G1
	bi = 0
	if base.B2i32(dY == bi)|base.B2i32(ax == bi) != 0 {
		goto aZ
	}
	ay = aw
a0:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ax == 1) != 0 {
		goto a1
	}
	D = av
a2:
	d4 = m.G1
	if d4 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ee = m.G1
	if ee == 1 {
		l = j
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 3
		goto a
	}
	E = bn
	goto Y
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bh)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	av = dP
	aw = dQ
	goto aW
i:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bl
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bn = 0
	goto h
aX:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ax = dX
	goto aY
aZ:
	m.StepsLeft = b - 1
	dZ = Fn2867(m, 48)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bk = aw
		bl = 0
		goto i
	}
	ay = dZ
	goto a0
a1:
	m.StepsLeft = b - 1
	d2 = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	bj = 1
	d3 = m.G1
	if d3 == bj {
		bk = ay
		bl = bj
		goto i
	}
	D = d2
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ay
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 18003472
	*(*int64)(unsafe.Add(a, uint32(D))) = 770
	bn = D
	goto h
Z:
	m.StepsLeft = b - 1
	eg = Fn5741(m, E, 2, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 4
		goto a
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	goto ac
ad:
	az = 0
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	aA = az
	aB = az
a5:
	er = m.G1
	if er == 2 {
		goto a6
	}
	aC = az
a7:
	ey = m.G1
	bp = 0
	if base.B2i32(ey == bp)|base.B2i32(aC == bp) != 0 {
		goto a8
	}
	aD = aB
a9:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(aC == 1) != 0 {
		goto ba
	}
	F = aA
bb:
	eE = m.G1
	if eE == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eO = m.G1
	if eO == 1 {
		l = E
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 5
		goto a
	}
	T = bu
	goto ae
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bo)))
	eq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aA = ep
	aB = eq
	goto a5
k:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bs
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aA
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = br
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bu = 0
	goto j
a6:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aC = ex
	goto a7
a8:
	m.StepsLeft = b - 1
	ez = Fn2867(m, 48)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		br = aB
		bs = 0
		goto k
	}
	aD = ez
	goto a9
ba:
	m.StepsLeft = b - 1
	eC = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eD = m.G1
	if eD == bq {
		br = aD
		bs = bq
		goto k
	}
	F = eC
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aD
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 18003472
	*(*int64)(unsafe.Add(a, uint32(F))) = 770
	bu = F
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	goto ag
ah:
	m.StepsLeft = b - 1
	eR = Fn3706(m, d, c, ae)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		l = T
		n = d
		o = c
		p = e
		q = h
		r = v
		s = k
		t = 6
		goto a
	}
	aE = eR
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	bC = aE
	goto e
ak:
	eV = *(*int32)(unsafe.Add(a, _consts[28]))
	aa = eV
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 16821042, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		l = U
		n = V
		o = aa
		p = W
		q = X
		r = Y
		s = Z
		t = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e0 = *(*int32)(unsafe.Add(a, _consts[28]))
	aF = e0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2269(m, aF, 16865009, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		l = bv
		n = bw
		o = aF
		p = by
		q = bz
		r = bA
		s = bB
		t = 8
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return aG
z:
	bF = 1
	m.StepsLeft = b - 1
	Fn6875(m, aH, 0, bF)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == bF {
		aI = aH
		aJ = bE
		aK = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, hQ, hR, hS, hT, hU, e, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, h7, h8, h9, ia, ib, aK, aL, q, dk, bI, bJ, dl, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, ic, id, ie, ig, ih, ii, ij int32
	var u, ik, dm, bU, d, bV, il, dn, bW, im, in, io, ip, iq, bX, ir int32
	var is, it, aM, do, dp, iu, iv, iw, ix, iy, iz, iA, dq, iB, dr, aN int32
	var z, iC, ds, bY, bZ, b0, iD, dt, iE, iF, aO, iG, iH, du, dv, dw int32
	var iI, dx, iJ, dy, iK, iL, iM, iN, iO, iP, b1, iQ, iR, iS, dz, iT int32
	var c, iU, iV, dA, ak, aP, dB, dC, b2, iW, aQ, dD, dE, b3, aR, b4 int32
	var b5, b6, aS, dF, aT, aU, al, dG, aV, dH, dI, dJ, dK, o, r, p int32
	var s, t, k, g, l, dL, h, i, am, an, ao, iX, aW, iY, dM, iZ int32
	var i0, A, Y, dN, v, dO, aX, dP, dQ, b7, b8, dR, aY, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, b9, i1, d7, i2 int32
	var d8, i3, d9, ap, ca, ea, cb, aZ, a0, a1, eb, ec, ed, ee, ef, cc int32
	var cd, ce, cf, a2, eg, eh, ei, cg, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ch, Z, a3, B, ci, ex, i4, aq, i5, ey int32
	var i6, ez, i7, eA, cj, eB, aa, ar, a4, eC, i8, eD, i9, eE, ja, eF int32
	var ck, eG, eH, eI, eJ, eK, jb, a5, n, as, C, jc, jd, eL, je, eM int32
	var jf, jg, ab, eN, w, eO, a6, eP, eQ, cl, cm, eR, a7, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, cn, jh, e7, ji int32
	var e8, jj, e9, at, co, fa, cp, a8, a9, ba, fb, fc, fd, fe, ff, cq int32
	var cr, cs, ct, bb, fg, fh, fi, cu, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, cv, ac, bc, D, cw, fx, jk, au, jl, fy int32
	var jm, fz, jn, fA, cx, fB, ad, av, bd, fC, jo, fD, jp, fE, jq, fF int32
	var cy, fG, fH, fI, fJ, fK, jr, fL, be, aw, ax, js, jt, ju, cz, jv int32
	var cA, ay, az, aA, jw, jx, ae, fM, x, fN, bf, fO, fP, cB, cC, fQ int32
	var bg, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var cD, jy, f6, jz, f7, jA, f8, aB, cE, f9, cF, bh, bi, bj, ga, gb int32
	var gc, gd, ge, cG, cH, cI, cJ, bk, gf, gg, gh, cK, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, cL, af, bl, E, cM, gx int32
	var jB, aC, jC, gy, jD, gz, jE, gA, cN, gB, ag, aD, bm, gC, jF, gD int32
	var jG, gE, jH, gF, cO, gG, gH, gI, gJ, gK, gL, jI, bn, aE, aF, aG int32
	var jJ, jK, jL, gM, jM, bo, jN, F, ah, gN, y, gO, bp, gP, gQ, cP int32
	var cQ, gR, bq, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, cR, jO, g7, jP, g8, jQ, g9, aH, cS, ha, cT, br, bs, bt int32
	var hb, hc, hd, he, hf, cU, cV, cW, cX, bu, hg, hh, hi, cY, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, cZ, ai, bv, G int32
	var c0, hx, jR, aI, jS, hy, jT, hz, jU, hA, c1, hB, aj, aJ, bw, hC int32
	var jV, hD, jW, hE, jX, hF, c2, hG, hH, hI, hJ, hK, jY, hL, bx, by int32
	var bz, jZ, j0, j1, hM, hN, hO, hP, j2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, j3, j4, j5, db, dc, dd, de, df, dg, dh, di, j6, j7, j8, bA int32
	var bB, bC, bD, bE, bF, bG, bH, j9, dj, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, ka, kb, kc, kd, ke, kf, f int32
	var kg, kh, ki int32
	_, _, _, _ = i4, jk, jB, jR
	j = 0
	hQ = m.G1
	if hQ == 2 {
		goto P
	}
	aK = l0
	aL = l1
	q = l2
	dk = j
	bI = j
	bJ = j
	dl = j
	bK = j
	bL = j
	bM = j
	bN = j
	bO = j
	bP = j
	bQ = j
	bR = j
	bS = j
	bT = j
Q:
	ic = m.G1
	if ic == 2 {
		goto R
	}
	u = j
S:
	ik = m.G1
	if ik == 0 {
		goto T
	}
	d = dk
	bV = dl
U:
	il = m.G1
	dn = 0
	if base.B2i32(il == dn)|base.B2i32(u == dn) != 0 {
		goto V
	}
	c = bK
W:
	iU = m.G1
	if iU == 0 {
		goto X
	}
	dI = aL
	dJ = bJ
	dK = bV
	o = bL
	r = bN
	p = bP
	s = bQ
	t = bR
	k = bT
Y:
	g = aK
	l = dI
	dL = bI
	h = dJ
	i = dK
	am = bM
	an = bO
	ao = bS
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = m.G1
	if iX != 0 {
		goto aa
	}
	aW = base.B2i32(uint32(l) < uint32(c))
ab:
	iY = m.G1
	if iY == 0 {
		goto ac
	}
	a5 = aW
	n = am
	as = an
	C = ao
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(u == 1) != 0 {
		goto ae
	}
	eM = a5
af:
	jf = m.G1
	if jf == 0 {
		goto ag
	}
	be = eM
	aw = n
	ax = as
ah:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(u == 2) != 0 {
		goto ai
	}
	cz = be
aj:
	jv = m.G1
	if jv == 0 {
		bA = g
		bB = l
		bC = cz
		bD = h
		bE = i
		bF = aw
		bG = ax
		bH = C
		goto b
	}
	cA = cz
	ay = aw
	az = ax
	aA = C
ak:
	jw = m.G1
	if jw == 0 {
		goto al
	}
	bn = l
	aE = cA
	aF = h
	aG = i
am:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(u == 3) != 0 {
		goto an
	}
	gM = bn
ao:
	jM = m.G1
	if jM != 0 {
		goto ap
	}
	bo = base.B2i32(o == 0)
aq:
	jN = m.G1
	if jN == 0 {
		goto ar
	}
	bx = g
	by = bo
	bz = aF
as:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(u == 4) != 0 {
		goto at
	}
	hM = bx
au:
	hN = hM
	hO = by
	hP = bz
av:
	j2 = m.G1
	if j2 == 0 {
		goto aw
	}
	c3 = hN
	c4 = hO
	c5 = aE
	c6 = hP
	c7 = aG
	c8 = ay
	c9 = az
	da = aA
ax:
	j3 = m.G1
	if base.B2i32(j3 == 0)|base.B2i32(u == 5) != 0 {
		goto ay
	}
az:
	j5 = m.G1
	if j5 == 0 {
		goto aA
	}
	db = c3
	dc = c4
	dd = c5
	de = c6
	df = c7
	dg = c8
	dh = c9
	di = da
aB:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(u == 6) != 0 {
		goto aC
	}
aD:
	j8 = m.G1
	if j8 == 0 {
		goto aE
	}
	bA = db
	bB = dc
	bC = dd
	bD = de
	bE = df
	bF = dg
	bG = dh
	bH = di
b:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	m.StepsLeft = b
	return
P:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 68
	hU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = hV
	aL = ib
	q = hW
	dk = hX
	bI = hY
	bJ = hZ
	dl = h0
	bK = h1
	bL = h2
	bM = h3
	bN = h4
	bO = h5
	bP = h6
	bQ = h7
	bR = h8
	bS = h9
	bT = ia
	goto Q
a:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = X
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = W
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 68
	m.StepsLeft = b
	return
R:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	u = ij
	goto S
T:
	dm = m.G0
	bU = dm - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	d = bU
	bV = dm
	goto U
V:
	bW = 0
	im = m.G1
	if im == 2 {
		goto aG
	}
	aM = d
	do = bW
	dp = bW
aH:
	iu = m.G1
	if iu == 2 {
		goto aI
	}
	dq = bW
aJ:
	iB = m.G1
	if iB == 0 {
		goto aK
	}
	aN = do
	z = dp
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	b0 = aN
aN:
	iD = m.G1
	dt = 0
	if base.B2i32(iD == dt)|base.B2i32(dq == dt) != 0 {
		goto aO
	}
	aO = z
aP:
	iG = m.G1
	if iG == 0 {
		goto aQ
	}
	du = b0
aR:
	dv = du
	dw = aO
aS:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	iT = m.G1
	if iT == 1 {
		H = aK
		I = aL
		J = bI
		K = bJ
		L = bV
		N = bK
		O = bL
		P = bM
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = 0
		goto a
	}
	c = dz
	goto W
aG:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bX)))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	aM = ir
	do = it
	dp = is
	goto aH
aU:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = 0
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aM
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = b0
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 12
	dz = 0
	goto h
aI:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	dq = iA
	goto aJ
aK:
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(dr == 0)
	z = dr
	goto aL
aM:
	if aN != 0 {
		bZ = aN
		goto i
	}
	ds = z & 3
	if ds != 0 {
		bZ = ds
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if bY&31 == 5 {
		dv = bY
		dw = z
		goto aS
	}
	bZ = bY
i:
	b0 = bZ
	goto aN
aO:
	m.StepsLeft = b - 1
	iE = Fn4368(m, z, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		goto aU
	}
	aO = iE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	iH = *(*int32)(unsafe.Add(a, uint32(aO)))
	du = iH
	goto aR
aT:
	dx = dw + 16
	if dv&8192 != 0 {
		goto aV
	}
	dy = dx
aW:
	dz = dy
	goto h
aV:
	iJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = iJ
	goto aW
X:
	iV = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = *(*int32)(unsafe.Add(a, uint32(iV+12)))
	ak = dA + c
	if uint32(c) < uint32(ak) {
		goto aX
	}
	b2 = ak
aY:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	aQ = b2
	dD = iW
aZ:
	dE = 0
	if dD&255 == 46 {
		goto a0
	}
	al = dE
	dG = dE
a1:
	if al != 0 {
		goto a2
	}
	aV = ak
a3:
	dH = 1
	dI = aV - dH
	dJ = ak - aV
	dK = al - aV
	o = al
	r = dG
	p = q & dH
	s = d + 13
	t = aK + 48
	k = dA
	goto Y
aX:
	aP = ak
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dB&254 == 46 {
		aQ = aP
		dD = dB
		goto aZ
	}
	dC = aP - 1
	if uint32(c) < uint32(dC) {
		aP = dC
		goto a4
	}
	b2 = c
	goto aY
a0:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR == 0 {
		aT = b3
		aU = aR
		goto c
	}
	if b3 != aR {
		aT = b3
		aU = aR
		goto c
	}
	b4 = aQ + 1
	b5 = 16886103
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if aS == 0 {
		aT = b6
		aU = aS
		goto c
	}
	dF = 1
	if b6 == aS {
		b4 = b4 + dF
		b5 = b5 + dF
		goto a5
	}
	aT = b6
	aU = aS
c:
	al = aQ
	dG = base.B2i32(aU-aT == 0)
	goto a1
a2:
	aV = al
	goto a3
aa:
	aW = dL
	goto ab
ac:
	if aW != 0 {
		cA = aW
		ay = am
		az = an
		aA = ao
		goto ak
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	iZ = base.B2i32(dM != 47)
	if dM != 47 {
		bA = g
		bB = l
		bC = iZ
		bD = h
		bE = i
		bF = am
		bG = an
		bH = ao
		goto b
	}
	i0 = base.B2i32(p == 0)
	if p == 0 {
		c3 = g
		c4 = l
		c5 = i0
		c6 = h
		c7 = i
		c8 = am
		c9 = an
		da = ao
		goto ax
	}
	A = l + 1
	Y = -22609762
	dN = 0
	if uint32(h) < 4 {
		goto a6
	}
	v = A & 3
	switch v - 1 {
	case 0:
		goto a7
	case 1:
		d7 = dN
		goto j
	case 2:
		d8 = dN
		goto k
	default:
	}
	dO = 4
	aX = h - dO
	if aX&dO != 0 {
		goto a8
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	dQ = int32(uint32(dP*-862048943)>>15) | dP*1520566272 ^ Y
	b7 = l + 5
	b8 = int32(uint32(dQ*461845907)>>21) | dQ*967612416
	dR = aX
a9:
	if uint32(aX) < 4 {
		aa = b7
		ar = b8
		a4 = aX
		goto d
	}
	aY = b7
	dS = b8
	dT = dR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dV = -862048943
	dW = 15
	dX = 1520566272
	dY = *(*int32)(unsafe.Add(a, uint32(aY)))
	dZ = int32(uint32(dY*dV)>>(uint(dW)%32)) | dY*dX ^ dS
	d0 = 461845907
	d1 = 21
	d2 = 967612416
	d3 = int32(uint32(dU*dV)>>(uint(dW)%32)) | dU*dX ^ (int32(uint32(dZ*d0)>>(uint(d1)%32)) | dZ*d2)
	d4 = int32(uint32(d3*d0)>>(uint(d1)%32)) | d3*d2
	d5 = 8
	d6 = aY + d5
	b9 = dT - d5
	if 3 < uint32(b9) {
		aY = d6
		dS = d4
		dT = b9
		goto ba
	}
	aa = d6
	ar = d4
	a4 = b9
d:
	eC = 0
	switch a4 - 1 {
	case 0:
		eE = eC
		goto l
	case 1:
		eD = eC
		goto m
	case 2:
		goto bb
	default:
		eG = ar
	}
bc:
	eH = h ^ eG
	eI = 16
	eJ = (int32(uint32(eH)>>(uint(eI)%32)) ^ eH) * -2048144789
	eK = (int32(uint32(eJ)>>13) ^ eJ) * -1028477387
	jb = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	a5 = int32(uint32(eK)>>(uint(eI)%32)) ^ eK
	n = A
	as = jb
	C = d + 4
	goto ad
n:
	eG = (eF ^ ck - base.I32_rotl(ck, int32(7))) * 461845907
	goto bc
a6:
	aa = A
	ar = Y
	a4 = h
	goto d
k:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	d9 = 3
	ap = v << (uint(d9) % 32)
	ca = (d8 | i3) << (uint(ap) % 32)
	ea = 4
	cb = ea - v
	aZ = cb << (uint(d9) % 32)
	a0 = A + cb
	a1 = h - cb
	if uint32(a1) < uint32(ea) {
		Z = a0
		a3 = Y
		B = a1
		ci = ca
		goto o
	}
	eb = h + v
	if eb&4 == 0 {
		goto bd
	}
	cc = a0
	cd = Y
	ce = a1
	cf = ca
be:
	if eb&-4 == 8 {
		Z = cc
		a3 = cd
		B = ce
		ci = cf
		goto o
	}
	a2 = cc
	eg = cd
	eh = ce
	ei = cf
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	ej = *(*int32)(unsafe.Add(a, uint32(a2)))
	ek = int32(int64(cg<<(uint(aZ)%32)) | int64(int32(uint32(ej)>>(uint(ap)%32))))
	el = -862048943
	em = 15
	en = 1520566272
	eo = int32(int64(int32(uint32(ei)>>(uint(ap)%32))) | int64(ej<<(uint(aZ)%32)))
	ep = int32(uint32(eo*el)>>(uint(em)%32)) | eo*en ^ eg
	eq = 461845907
	er = 21
	es = 967612416
	et = int32(uint32(ek*el)>>(uint(em)%32)) | ek*en ^ (int32(uint32(ep*eq)>>(uint(er)%32)) | ep*es)
	eu = int32(uint32(et*eq)>>(uint(er)%32)) | et*es
	ev = 8
	ew = a2 + ev
	ch = eh - ev
	if 3 < uint32(ch) {
		a2 = ew
		eg = eu
		eh = ch
		ei = cg
		goto bf
	}
	Z = ew
	a3 = eu
	B = ch
	ci = cg
o:
	ex = 0
	i4 = base.B2i32(uint32(B) < uint32(v))
	if uint32(B) < uint32(v) {
		goto bg
	}
	aq = v
bh:
	switch aq - 1 {
	case 0:
		ez = ex
		goto p
	case 1:
		ey = ex
		goto q
	case 2:
		goto bi
	default:
		eA = aq
	}
bj:
	cj = int32(int64(eA<<(uint(aZ)%32)) | int64(int32(uint32(ci)>>(uint(ap)%32))))
	if uint32(B) < uint32(v) {
		eF = a3
		ck = cj
		goto n
	}
	eB = cj*1520566272 | int32(uint32(cj*-862048943)>>15) ^ a3
	aa = Z + aq
	ar = int32(uint32(eB*461845907)>>21) | eB*967612416
	a4 = B - aq
	goto d
j:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	d8 = i2<<8 | d7
	goto k
a7:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	d7 = i1 << 16
	goto j
a8:
	b7 = A
	b8 = Y
	dR = h
	goto a9
bd:
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	ed = int32(int64(int32(uint32(ca)>>(uint(ap)%32))) | int64(ec<<(uint(aZ)%32)))
	ee = int32(uint32(ed*-862048943)>>15) | ed*1520566272 ^ Y
	ef = 4
	cc = a0 + ef
	cd = int32(uint32(ee*461845907)>>21) | ee*967612416
	ce = a1 - ef
	cf = ec
	goto be
bg:
	aq = B
	goto bh
p:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	eA = ez | i7
	goto bj
q:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	ez = i6<<8 | ey
	goto p
bi:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	ey = i5 << 16
	goto q
l:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eF = ar
	ck = eE | ja
	goto n
m:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	eE = i9<<8 | eD
	goto l
bb:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+2))))
	eD = i8 << 16
	goto m
ae:
	m.StepsLeft = b - 1
	jd = Fn5751(m, as, a5, 2485, C)
	a = m.M
	b = m.StepsLeft
	eL = 1
	je = m.G1
	if je == eL {
		H = g
		I = l
		J = a5
		K = h
		L = i
		N = c
		O = o
		P = n
		Q = r
		R = as
		S = p
		T = s
		U = t
		V = C
		W = k
		X = eL
		goto a
	}
	eM = jd
	goto af
ag:
	jg = base.B2i32(o == 0)
	if o == 0 {
		bA = g
		bB = l
		bC = jg
		bD = h
		bE = i
		bF = n
		bG = as
		bH = C
		goto b
	}
	ab = -22609762
	eN = 0
	if uint32(i) < 4 {
		goto bk
	}
	w = n & 3
	switch w - 1 {
	case 0:
		goto bl
	case 1:
		e7 = eN
		goto r
	case 2:
		e8 = eN
		goto s
	default:
	}
	eO = 4
	a6 = i - eO
	if a6&eO != 0 {
		goto bm
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	eQ = int32(uint32(eP*-862048943)>>15) | eP*1520566272 ^ ab
	cl = n + 4
	cm = int32(uint32(eQ*461845907)>>21) | eQ*967612416
	eR = a6
bn:
	if uint32(a6) < 4 {
		ad = cl
		av = cm
		bd = a6
		goto e
	}
	a7 = cl
	eS = cm
	eT = eR
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	eV = -862048943
	eW = 15
	eX = 1520566272
	eY = *(*int32)(unsafe.Add(a, uint32(a7)))
	eZ = int32(uint32(eY*eV)>>(uint(eW)%32)) | eY*eX ^ eS
	e0 = 461845907
	e1 = 21
	e2 = 967612416
	e3 = int32(uint32(eU*eV)>>(uint(eW)%32)) | eU*eX ^ (int32(uint32(eZ*e0)>>(uint(e1)%32)) | eZ*e2)
	e4 = int32(uint32(e3*e0)>>(uint(e1)%32)) | e3*e2
	e5 = 8
	e6 = a7 + e5
	cn = eT - e5
	if 3 < uint32(cn) {
		a7 = e6
		eS = e4
		eT = cn
		goto bo
	}
	ad = e6
	av = e4
	bd = cn
e:
	fC = 0
	switch bd - 1 {
	case 0:
		fE = fC
		goto t
	case 1:
		fD = fC
		goto u
	case 2:
		goto bp
	default:
		fG = av
	}
bq:
	fH = i ^ fG
	fI = 16
	fJ = (int32(uint32(fH)>>(uint(fI)%32)) ^ fH) * -2048144789
	fK = (int32(uint32(fJ)>>13) ^ fJ) * -1028477387
	jr = *(*int32)(unsafe.Add(a, uint32(t)))
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fL)
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	be = int32(uint32(fK)>>(uint(fI)%32)) ^ fK
	aw = d + 4
	ax = jr
	goto ah
v:
	fG = (fF ^ cy - base.I32_rotl(cy, int32(7))) * 461845907
	goto bq
bk:
	ad = n
	av = ab
	bd = i
	goto e
s:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e9 = 3
	at = w << (uint(e9) % 32)
	co = (e8 | jj) << (uint(at) % 32)
	fa = 4
	cp = fa - w
	a8 = cp << (uint(e9) % 32)
	a9 = n + cp
	ba = i - cp
	if uint32(ba) < uint32(fa) {
		ac = a9
		bc = ab
		D = ba
		cw = co
		goto w
	}
	fb = i + w
	if fb&4 == 0 {
		goto br
	}
	cq = a9
	cr = ab
	cs = ba
	ct = co
bs:
	if fb&-4 == 8 {
		ac = cq
		bc = cr
		D = cs
		cw = ct
		goto w
	}
	bb = cq
	fg = cr
	fh = cs
	fi = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = int32(int64(cu<<(uint(a8)%32)) | int64(int32(uint32(fj)>>(uint(at)%32))))
	fl = -862048943
	fm = 15
	fn = 1520566272
	fo = int32(int64(int32(uint32(fi)>>(uint(at)%32))) | int64(fj<<(uint(a8)%32)))
	fp = int32(uint32(fo*fl)>>(uint(fm)%32)) | fo*fn ^ fg
	fq = 461845907
	fr = 21
	fs = 967612416
	ft = int32(uint32(fk*fl)>>(uint(fm)%32)) | fk*fn ^ (int32(uint32(fp*fq)>>(uint(fr)%32)) | fp*fs)
	fu = int32(uint32(ft*fq)>>(uint(fr)%32)) | ft*fs
	fv = 8
	fw = bb + fv
	cv = fh - fv
	if 3 < uint32(cv) {
		bb = fw
		fg = fu
		fh = cv
		fi = cu
		goto bt
	}
	ac = fw
	bc = fu
	D = cv
	cw = cu
w:
	fx = 0
	jk = base.B2i32(uint32(D) < uint32(w))
	if uint32(D) < uint32(w) {
		goto bu
	}
	au = w
bv:
	switch au - 1 {
	case 0:
		fz = fx
		goto x
	case 1:
		fy = fx
		goto y
	case 2:
		goto bw
	default:
		fA = au
	}
bx:
	cx = int32(int64(fA<<(uint(a8)%32)) | int64(int32(uint32(cw)>>(uint(at)%32))))
	if uint32(D) < uint32(w) {
		fF = bc
		cy = cx
		goto v
	}
	fB = cx*1520566272 | int32(uint32(cx*-862048943)>>15) ^ bc
	ad = ac + au
	av = int32(uint32(fB*461845907)>>21) | fB*967612416
	bd = D - au
	goto e
r:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	e8 = ji<<8 | e7
	goto s
bl:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	e7 = jh << 16
	goto r
bm:
	cl = n
	cm = ab
	eR = i
	goto bn
br:
	fc = *(*int32)(unsafe.Add(a, uint32(a9)))
	fd = int32(int64(int32(uint32(co)>>(uint(at)%32))) | int64(fc<<(uint(a8)%32)))
	fe = int32(uint32(fd*-862048943)>>15) | fd*1520566272 ^ ab
	ff = 4
	cq = a9 + ff
	cr = int32(uint32(fe*461845907)>>21) | fe*967612416
	cs = ba - ff
	ct = fc
	goto bs
bu:
	au = D
	goto bv
x:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	fA = fz | jn
	goto bx
y:
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	fz = jm<<8 | fy
	goto x
bw:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	fy = jl << 16
	goto y
t:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fF = av
	cy = fE | jq
	goto v
u:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	fE = jp<<8 | fD
	goto t
bp:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(ad+2))))
	fD = jo << 16
	goto u
ai:
	m.StepsLeft = b - 1
	jt = Fn5751(m, ax, be, 2485, aw)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		H = g
		I = l
		J = be
		K = h
		L = i
		N = c
		O = o
		P = aw
		Q = r
		R = ax
		S = p
		T = s
		U = t
		V = C
		W = k
		X = 2
		goto a
	}
	cz = jt
	goto aj
al:
	jx = base.B2i32(p == 0)
	if p == 0 {
		db = g
		dc = jx
		dd = cA
		de = h
		df = i
		dg = ay
		dh = az
		di = aA
		goto aB
	}
	ae = -22609762
	fM = 0
	if uint32(k) < 4 {
		goto by
	}
	x = c & 3
	switch x - 1 {
	case 0:
		goto bz
	case 1:
		f6 = fM
		goto z
	case 2:
		f7 = fM
		goto A
	default:
	}
	fN = 4
	bf = k - fN
	if bf&fN != 0 {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	fP = int32(uint32(fO*-862048943)>>15) | fO*1520566272 ^ ae
	cB = c + 4
	cC = int32(uint32(fP*461845907)>>21) | fP*967612416
	fQ = bf
bB:
	if uint32(bf) < 4 {
		ag = cB
		aD = cC
		bm = bf
		goto f
	}
	bg = cB
	fR = cC
	fS = fQ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	fU = -862048943
	fV = 15
	fW = 1520566272
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	fY = int32(uint32(fX*fU)>>(uint(fV)%32)) | fX*fW ^ fR
	fZ = 461845907
	f0 = 21
	f1 = 967612416
	f2 = int32(uint32(fT*fU)>>(uint(fV)%32)) | fT*fW ^ (int32(uint32(fY*fZ)>>(uint(f0)%32)) | fY*f1)
	f3 = int32(uint32(f2*fZ)>>(uint(f0)%32)) | f2*f1
	f4 = 8
	f5 = bg + f4
	cD = fS - f4
	if 3 < uint32(cD) {
		bg = f5
		fR = f3
		fS = cD
		goto bC
	}
	ag = f5
	aD = f3
	bm = cD
f:
	gC = 0
	switch bm - 1 {
	case 0:
		gE = gC
		goto B
	case 1:
		gD = gC
		goto C
	case 2:
		goto bD
	default:
		gG = aD
	}
bE:
	gH = k ^ gG
	gI = 16
	gJ = (int32(uint32(gH)>>(uint(gI)%32)) ^ gH) * -2048144789
	gK = (int32(uint32(gJ)>>13) ^ gJ) * -1028477387
	gL = g + 48
	jI = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	bn = int32(uint32(gK)>>(uint(gI)%32)) ^ gK
	aE = d + 4
	aF = jI
	aG = gL
	goto am
D:
	gG = (gF ^ cO - base.I32_rotl(cO, int32(7))) * 461845907
	goto bE
by:
	ag = c
	aD = ae
	bm = k
	goto f
A:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f8 = 3
	aB = x << (uint(f8) % 32)
	cE = (f7 | jA) << (uint(aB) % 32)
	f9 = 4
	cF = f9 - x
	bh = cF << (uint(f8) % 32)
	bi = c + cF
	bj = k - cF
	if uint32(bj) < uint32(f9) {
		af = bi
		bl = ae
		E = bj
		cM = cE
		goto E
	}
	ga = k + x
	if ga&4 == 0 {
		goto bF
	}
	cG = bi
	cH = ae
	cI = bj
	cJ = cE
bG:
	if ga&-4 == 8 {
		af = cG
		bl = cH
		E = cI
		cM = cJ
		goto E
	}
	bk = cG
	gf = cH
	gg = cI
	gh = cJ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	gj = int32(int64(cK<<(uint(bh)%32)) | int64(int32(uint32(gi)>>(uint(aB)%32))))
	gk = -862048943
	gl = 15
	gm = 1520566272
	gn = int32(int64(int32(uint32(gh)>>(uint(aB)%32))) | int64(gi<<(uint(bh)%32)))
	gp = int32(uint32(gn*gk)>>(uint(gl)%32)) | gn*gm ^ gf
	gq = 461845907
	gr = 21
	gs = 967612416
	gt = int32(uint32(gj*gk)>>(uint(gl)%32)) | gj*gm ^ (int32(uint32(gp*gq)>>(uint(gr)%32)) | gp*gs)
	gu = int32(uint32(gt*gq)>>(uint(gr)%32)) | gt*gs
	gv = 8
	gw = bk + gv
	cL = gg - gv
	if 3 < uint32(cL) {
		bk = gw
		gf = gu
		gg = cL
		gh = cK
		goto bH
	}
	af = gw
	bl = gu
	E = cL
	cM = cK
E:
	gx = 0
	jB = base.B2i32(uint32(E) < uint32(x))
	if uint32(E) < uint32(x) {
		goto bI
	}
	aC = x
bJ:
	switch aC - 1 {
	case 0:
		gz = gx
		goto F
	case 1:
		gy = gx
		goto G
	case 2:
		goto bK
	default:
		gA = aC
	}
bL:
	cN = int32(int64(gA<<(uint(bh)%32)) | int64(int32(uint32(cM)>>(uint(aB)%32))))
	if uint32(E) < uint32(x) {
		gF = bl
		cO = cN
		goto D
	}
	gB = cN*1520566272 | int32(uint32(cN*-862048943)>>15) ^ bl
	ag = af + aC
	aD = int32(uint32(gB*461845907)>>21) | gB*967612416
	bm = E - aC
	goto f
z:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	f7 = jz<<8 | f6
	goto A
bz:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	f6 = jy << 16
	goto z
bA:
	cB = c
	cC = ae
	fQ = k
	goto bB
bF:
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = int32(int64(int32(uint32(cE)>>(uint(aB)%32))) | int64(gb<<(uint(bh)%32)))
	gd = int32(uint32(gc*-862048943)>>15) | gc*1520566272 ^ ae
	ge = 4
	cG = bi + ge
	cH = int32(uint32(gd*461845907)>>21) | gd*967612416
	cI = bj - ge
	cJ = gb
	goto bG
bI:
	aC = E
	goto bJ
F:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	gA = gz | jE
	goto bL
G:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	gz = jD<<8 | gy
	goto F
bK:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(af+2))))
	gy = jC << 16
	goto G
B:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	gF = aD
	cO = gE | jH
	goto D
C:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	gE = jG<<8 | gD
	goto B
bD:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ag+2))))
	gD = jF << 16
	goto C
an:
	m.StepsLeft = b - 1
	jK = Fn5751(m, aF, bn, 2485, aE)
	a = m.M
	b = m.StepsLeft
	jL = m.G1
	if jL == 1 {
		H = g
		I = bn
		J = aE
		K = aF
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 3
		goto a
	}
	gM = jK
	goto ao
ap:
	bo = gM
	goto aq
ar:
	if bo != 0 {
		hN = g
		hO = bo
		hP = aF
		goto av
	}
	F = o - c
	ah = -22609762
	gN = 0
	if uint32(F) < 4 {
		goto bM
	}
	y = c & 3
	switch y - 1 {
	case 0:
		goto bN
	case 1:
		g7 = gN
		goto H
	case 2:
		g8 = gN
		goto I
	default:
	}
	gO = 4
	bp = F - gO
	if bp&gO != 0 {
		goto bO
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)))
	gQ = int32(uint32(gP*-862048943)>>15) | gP*1520566272 ^ ah
	cP = c + 4
	cQ = int32(uint32(gQ*461845907)>>21) | gQ*967612416
	gR = bp
bP:
	if uint32(bp) < 4 {
		aj = cP
		aJ = cQ
		bw = bp
		goto g
	}
	bq = cP
	gS = cQ
	gT = gR
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	gV = -862048943
	gW = 15
	gX = 1520566272
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	gZ = int32(uint32(gY*gV)>>(uint(gW)%32)) | gY*gX ^ gS
	g0 = 461845907
	g1 = 21
	g2 = 967612416
	g3 = int32(uint32(gU*gV)>>(uint(gW)%32)) | gU*gX ^ (int32(uint32(gZ*g0)>>(uint(g1)%32)) | gZ*g2)
	g4 = int32(uint32(g3*g0)>>(uint(g1)%32)) | g3*g2
	g5 = 8
	g6 = bq + g5
	cR = gT - g5
	if 3 < uint32(cR) {
		bq = g6
		gS = g4
		gT = cR
		goto bQ
	}
	aj = g6
	aJ = g4
	bw = cR
g:
	hC = 0
	switch bw - 1 {
	case 0:
		hE = hC
		goto J
	case 1:
		hD = hC
		goto K
	case 2:
		goto bR
	default:
		hG = aJ
	}
bS:
	hH = F ^ hG
	hI = 16
	hJ = (int32(uint32(hH)>>(uint(hI)%32)) ^ hH) * -2048144789
	hK = (int32(uint32(hJ)>>13) ^ hJ) * -1028477387
	jY = *(*int32)(unsafe.Add(a, uint32(aG)))
	hL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(hL)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(hL)
	bx = d + 4
	by = int32(uint32(hK)>>(uint(hI)%32)) ^ hK
	bz = jY
	goto as
L:
	hG = (hF ^ c2 - base.I32_rotl(c2, int32(7))) * 461845907
	goto bS
bM:
	aj = c
	aJ = ah
	bw = F
	goto g
I:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g9 = 3
	aH = y << (uint(g9) % 32)
	cS = (g8 | jQ) << (uint(aH) % 32)
	ha = 4
	cT = ha - y
	br = cT << (uint(g9) % 32)
	bs = c + cT
	bt = F - cT
	if uint32(bt) < uint32(ha) {
		ai = bs
		bv = ah
		G = bt
		c0 = cS
		goto M
	}
	hb = F + y
	if hb&4 == 0 {
		goto bT
	}
	cU = bs
	cV = ah
	cW = bt
	cX = cS
bU:
	if hb&-4 == 8 {
		ai = cU
		bv = cV
		G = cW
		c0 = cX
		goto M
	}
	bu = cU
	hg = cV
	hh = cW
	hi = cX
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(bu)))
	hk = int32(int64(cY<<(uint(br)%32)) | int64(int32(uint32(hj)>>(uint(aH)%32))))
	hl = -862048943
	hm = 15
	hn = 1520566272
	ho = int32(int64(int32(uint32(hi)>>(uint(aH)%32))) | int64(hj<<(uint(br)%32)))
	hp = int32(uint32(ho*hl)>>(uint(hm)%32)) | ho*hn ^ hg
	hq = 461845907
	hr = 21
	hs = 967612416
	ht = int32(uint32(hk*hl)>>(uint(hm)%32)) | hk*hn ^ (int32(uint32(hp*hq)>>(uint(hr)%32)) | hp*hs)
	hu = int32(uint32(ht*hq)>>(uint(hr)%32)) | ht*hs
	hv = 8
	hw = bu + hv
	cZ = hh - hv
	if 3 < uint32(cZ) {
		bu = hw
		hg = hu
		hh = cZ
		hi = cY
		goto bV
	}
	ai = hw
	bv = hu
	G = cZ
	c0 = cY
M:
	hx = 0
	jR = base.B2i32(uint32(G) < uint32(y))
	if uint32(G) < uint32(y) {
		goto bW
	}
	aI = y
bX:
	switch aI - 1 {
	case 0:
		hz = hx
		goto N
	case 1:
		hy = hx
		goto O
	case 2:
		goto bY
	default:
		hA = aI
	}
bZ:
	c1 = int32(int64(hA<<(uint(br)%32)) | int64(int32(uint32(c0)>>(uint(aH)%32))))
	if uint32(G) < uint32(y) {
		hF = bv
		c2 = c1
		goto L
	}
	hB = c1*1520566272 | int32(uint32(c1*-862048943)>>15) ^ bv
	aj = ai + aI
	aJ = int32(uint32(hB*461845907)>>21) | hB*967612416
	bw = G - aI
	goto g
H:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	g8 = jP<<8 | g7
	goto I
bN:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	g7 = jO << 16
	goto H
bO:
	cP = c
	cQ = ah
	gR = F
	goto bP
bT:
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	hd = int32(int64(int32(uint32(cS)>>(uint(aH)%32))) | int64(hc<<(uint(br)%32)))
	he = int32(uint32(hd*-862048943)>>15) | hd*1520566272 ^ ah
	hf = 4
	cU = bs + hf
	cV = int32(uint32(he*461845907)>>21) | he*967612416
	cW = bt - hf
	cX = hc
	goto bU
bW:
	aI = G
	goto bX
N:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	hA = hz | jU
	goto bZ
O:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	hz = jT<<8 | hy
	goto N
bY:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ai+2))))
	hy = jS << 16
	goto O
J:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	hF = aJ
	c2 = hE | jX
	goto L
K:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	hE = jW<<8 | hD
	goto J
bR:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	hD = jV << 16
	goto K
at:
	m.StepsLeft = b - 1
	j0 = Fn5751(m, bz, by, 2485, bx)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		H = bx
		I = by
		J = aE
		K = bz
		L = aG
		N = c
		O = o
		P = ay
		Q = r
		R = az
		S = p
		T = s
		U = t
		V = aA
		W = k
		X = 4
		goto a
	}
	hM = j0
	goto au
aw:
	m.G0 = d + 16
	m.StepsLeft = b
	return
ay:
	m.StepsLeft = b - 1
	Fn2272(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		H = c3
		I = c4
		J = c5
		K = c6
		L = c7
		N = c
		O = o
		P = c8
		Q = r
		R = c9
		S = p
		T = s
		U = t
		V = da
		W = k
		X = 5
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn2272(m, q, 21)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		H = db
		I = dc
		J = dd
		K = de
		L = df
		N = c
		O = o
		P = dg
		Q = r
		R = dh
		S = p
		T = s
		U = t
		V = di
		W = k
		X = 6
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dj = 1
	g = bA
	l = bB - dj
	dL = bC
	h = bD + dj
	i = bE + dj
	am = bF
	an = bG
	ao = bH
	goto Z
}
func Fn4273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bu, bv, bw, bx, by, Q, bz, bA, bB, bC, f, c, aJ, s, bD int32
	var bE, bF, bG, bH, bI, bJ, n, bK, R, bL, S, bM, t, bN, aK, bO int32
	var bP, o, bQ, aL, aM, aj, bR, bS, aN, bT, ak, bU, u, aO, v, bV int32
	var T, bW, aP, aQ, aR, al, am, bX, bY, bZ, an, b0, ao, U, b1, V int32
	var b2, ap, b3, b4, b5, b6, b7, aq, b8, b9, ca, w, aS, aT, cb, cc int32
	var cd, ce, cf, cg, ch, aU, ci, aV, cj, W, X, ck, aW, ar, cl, cm int32
	var i, cn, as, aX, co, aY, aZ, cp, cq, cr, cs, ct, cu, at, cv, cw int32
	var cx, a0, cy, au, cz, x, a1, a2, cA, Y, cB, a3, av, aw, a4, cC int32
	var cD, cE, cF, cG, cH, y, cI, cJ, cK, cL, cM, p, a5, g, a6, ax int32
	var cN, cO, cP, cQ, cR, cS, cT, q, cU, cV, a7, Z, z, cW, a8, a9 int32
	var cX, aa, A, j, cY, ba, ay, cZ, c0, d, c1, az, bb, c2, bc, bd int32
	var c3, be, e, bf, B, c4, bg, c5, c6, C, c7, bh, c8, c9, bi, da int32
	var aA, db, ab, dc, bj, dd, de, df, dg, dh, ac, di, dj, dk, dl, aB int32
	var aC, aD, bk, dm, dn, do, dp, dq, dr, ds, aE, dt, du, r, ad, ae int32
	var k, dv, bl, dw, dx, dy, dz, aF, dA, aG, dB, dC, bm, dD, bn, bo int32
	var dE, dF, dG, dH, dI, dJ, af, dK, dL, dM, bp, dN, aH, dO, l, ag int32
	var D, dP, ah, dQ, dR, dS, dT, aI, dU, dV, dW, bq, br, dX, E, F int32
	var G, H, I, dY, dZ, d0, d1, d2, d3, J, d4, d5, d6, bs, d7, bt int32
	var K, d8, L, N, O, P, d9, ea, eb, ec, ed, ee, ai, ef, eg, eh int32
	h = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	f = l0
	c = l1
	aJ = h
	s = h
l:
	bD = m.G1
	if bD == 2 {
		goto m
	}
	n = h
n:
	bK = m.G1
	if bK != 0 {
		goto o
	}
	R = base.B2i32(f&1 == 0)
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	S = R
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	t = S
t:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(n == aK) != 0 {
		goto u
	}
	o = s
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	aj = f
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	ak = aj
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	u = ak
	aO = t
	v = o
B:
	bV = m.G1
	if bV != 0 {
		goto C
	}
	T = base.B2i32(c == 0)
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	am = T
F:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	an = u
H:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	ao = an
	U = am
J:
	b1 = m.G1
	if b1 != 0 {
		goto K
	}
	V = ao >> 1
L:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	au = V
N:
	cz = m.G1
	if cz == 0 {
		av = au
		aw = U
		a4 = v
		goto O
	}
	x = au
	a1 = U
	a2 = v
P:
	cA = m.G1
	if cA == 0 {
		goto Q
	}
	a3 = a1
R:
	av = x
	aw = a3
	a4 = a2
O:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	bt = aw
T:
	K = bt
c:
	d8 = m.G1
	if d8 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f = bz
	c = bC
	aJ = bA
	s = bB
	goto l
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = P
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = O
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 16
	m.StepsLeft = b
	return 0
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	n = bJ
	goto n
o:
	R = aJ
	goto p
q:
	if R != 0 {
		x = f
		a1 = R
		a2 = s
		goto P
	}
	S = base.B2i32(c&1 == 0)
	goto r
s:
	if S != 0 {
		u = f
		aO = S
		v = s
		goto B
	}
	t = 1
	goto t
u:
	m.StepsLeft = b - 1
	bO = Fn4191(m, f, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		L = f
		N = t
		O = s
		P = 0
		goto a
	}
	o = bO
	goto v
w:
	if o == 1 {
		K = t
		goto c
	}
	aL = 0
	aM = base.B2i32(f^c < aL)
	if aM != aL {
		aj = aM
		goto x
	}
	m.StepsLeft = b
	return o
y:
	m.StepsLeft = b - 1
	bS = Fn4193(m, o, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bT = m.G1
	if bT == aN {
		L = aj
		N = t
		O = o
		P = aN
		goto a
	}
	ak = bS
	goto z
A:
	m.StepsLeft = b
	return ak
C:
	T = aO
	goto D
E:
	if T != 0 {
		al = T
		goto e
	}
	aP = c & 2
	if aP != 0 {
		al = aP
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&31 == 10)
	if aQ&31 == 10 {
		ao = u
		U = aR
		goto J
	}
	al = aR
e:
	am = al
	goto F
G:
	m.StepsLeft = b - 1
	bY = Fn4248(m, u, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		L = u
		N = am
		O = v
		P = 2
		goto a
	}
	an = bY
	goto H
I:
	m.StepsLeft = b
	return an
K:
	V = ao
	goto L
M:
	ap = 0
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	w = V
	aS = ap
	aT = ap
W:
	cb = m.G1
	if cb == 2 {
		goto X
	}
	aU = ap
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	W = aS
	X = aT
aa:
	ck = m.G1
	aW = 0
	if base.B2i32(ck == aW)|base.B2i32(aU == aW) != 0 {
		goto ab
	}
	i = W
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cy = m.G1
	if cy == 1 {
		L = V
		N = U
		O = v
		P = 3
		goto a
	}
	au = a0
	goto N
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	w = b8
	aS = b9
	aT = ca
	goto W
ae:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = X
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	a0 = 0
	goto f
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aU = ch
	goto Y
Z:
	aV = w >> 31
	cj = *(*int32)(unsafe.Add(a, _consts[33]))
	W = cj
	X = aV ^ w - aV
	goto aa
ab:
	ar = 1
	m.StepsLeft = b - 1
	cl = Fn1529(m, W, ar, ar)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == ar {
		goto ae
	}
	i = cl
	goto ac
ad:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if as&16384 != 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(co))) = X
	aY = as
	aZ = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aZ
	if w < 0 {
		goto ah
	}
ai:
	a0 = i
	goto f
af:
	aX = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	aY = aX
	aZ = X
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = aY & -8193
	goto ai
Q:
	Y = 2
	if x == 0 {
		K = Y
		goto c
	}
	if x&2 != 0 {
		K = Y
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if cB&31 != 10 {
		K = Y
		goto c
	}
	a3 = Y
	goto R
S:
	cD = m.G1
	if cD == 2 {
		goto aj
	}
	p = c
	a5 = h
	g = av
	a6 = h
	ax = h
ak:
	cN = m.G1
	if cN == 2 {
		goto al
	}
	q = h
am:
	cU = m.G1
	if cU == 0 {
		goto an
	}
	Z = a5
	z = a6
ao:
	cW = m.G1
	if cW == 0 {
		goto ap
	}
	aa = p
	A = Z
	j = ax
aq:
	cY = m.G1
	ba = 0
	if base.B2i32(cY == ba)|base.B2i32(q == ba) != 0 {
		goto ar
	}
	d = aa
as:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	e = d
	bf = A
	B = j
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	C = bf
aw:
	c7 = m.G1
	if C != 0 {
		goto ax
	}
	bh = 1
ay:
	if bh != 0 {
		goto az
	}
	ab = C
aA:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(q == 2) != 0 {
		goto aB
	}
	aH = e
aC:
	dO = m.G1
	if dO == 0 {
		br = aH
		goto aD
	}
	l = aH
	ag = ab
	D = B
d:
	dP = m.G1
	if dP != 0 {
		goto aE
	}
	ah = z + 12
aF:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 3) != 0 {
		goto aG
	}
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	aI = g
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 4) != 0 {
		goto aK
	}
	bq = l
aL:
	br = bq
aD:
	dX = m.G1
	if dX == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d7 = m.G1
	if d7 == 1 {
		L = av
		N = aw
		O = a4
		P = 4
		goto a
	}
	bt = bs
	goto T
aj:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = cM
	a5 = cJ
	g = cI
	a6 = cK
	ax = cL
	goto ak
b:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = I
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bs = 0
	goto g
al:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	q = cT
	goto am
an:
	cV = m.G0
	a7 = cV - 16
	m.G0 = a7
	Z = base.B2i32(p&1 == 0)
	z = a7
	goto ao
ap:
	if Z != 0 {
		e = p
		bf = Z
		B = ax
		goto au
	}
	a8 = p >> 1
	a9 = p >> 31
	cX = *(*int32)(unsafe.Add(a, _consts[33]))
	aa = cX
	A = a8 ^ a9 - a9
	j = a8
	goto aq
ar:
	ay = 1
	m.StepsLeft = b - 1
	cZ = Fn1529(m, aa, ay, ay)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == ay {
		E = aa
		F = A
		G = g
		H = j
		I = 0
		goto b
	}
	d = cZ
	goto as
at:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&16384 != 0 {
		goto aN
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = A
	bc = az
	bd = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = bd
	c3 = base.B2i32(0 <= j)
	if 0 <= j {
		l = d
		ag = c3
		D = j
		goto d
	}
	be = bc & -8193
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	l = d
	ag = be
	D = j
	goto d
aN:
	bb = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bc = bb
	bd = A
	goto aO
av:
	if e == 0 {
		goto h
	}
	if e&2 != 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	c5 = base.B2i32(bg&31 == 10)
	if bg&31 == 10 {
		l = e
		ag = c5
		D = B
		goto d
	}
h:
	c6 = *(*int32)(unsafe.Add(a, _consts[51]))
	C = c6
	goto aw
ax:
	bh = c7
	goto ay
az:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 1) != 0 {
		goto aP
	}
	aA = C
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
aS:
	ab = aA
	goto aA
aP:
	m.StepsLeft = b - 1
	c9 = Fn6212(m, 16819218, 9)
	a = m.M
	b = m.StepsLeft
	bi = 1
	da = m.G1
	if da == bi {
		E = e
		F = C
		G = g
		H = B
		I = bi
		goto b
	}
	aA = c9
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[51])) = aA
	goto aS
aB:
	bj = 0
	dd = m.G1
	if dd == 2 {
		goto aT
	}
	aB = g
	aC = e
	aD = ab
	bk = bj
aU:
	dm = m.G1
	if dm == 2 {
		goto aV
	}
	aE = bj
aW:
	dt = m.G1
	if dt == 0 {
		goto aX
	}
	ad = aB
	ae = aC
	k = bk
aY:
	dv = m.G1
	bl = 0
	if base.B2i32(dv == bl)|base.B2i32(aE == bl) != 0 {
		goto aZ
	}
a0:
	dx = m.G1
	if dx == 0 {
		goto a1
	}
	aF = ad
a2:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aE == 1) != 0 {
		goto a3
	}
	bm = ae
a4:
	dD = m.G1
	if dD == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		E = e
		F = ab
		G = g
		H = B
		I = 2
		goto b
	}
	aH = bp
	goto aC
aT:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	dj = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aB = di
	aC = dj
	aD = dk
	bk = dl
	goto aU
j:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bo
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bn
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = k
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bp = 0
	goto i
aV:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aE = ds
	goto aW
aX:
	du = m.G0
	r = du - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aB
	ad = r + 12
	ae = r + 8
	k = r
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn4157(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bn = ad
		bo = 0
		goto j
	}
	goto a0
a1:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aF = dz
	goto a2
a3:
	aG = 1
	m.StepsLeft = b - 1
	dB = Fn6899(m, aF, aD, aG, k)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == aG {
		bn = aF
		bo = aG
		goto j
	}
	bm = dB
	goto a4
a5:
	m.G0 = k + 16
	bp = bm
	goto i
aE:
	ah = ag
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1598(m, g, l, 0, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		E = l
		F = ah
		G = g
		H = D
		I = 3
		goto b
	}
	goto aH
aI:
	dT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aI = dT
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn1544(m, aI)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		E = l
		F = ah
		G = aI
		H = D
		I = 4
		goto b
	}
	bq = dV
	goto aL
aM:
	m.G0 = z + 16
	bs = br
	goto g
U:
	m.StepsLeft = b
	return K
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, cJ, cK, cL, cM, cN, f, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, d, v, N, ay, bf, az, aA, aB, aC, bg, aD, cZ, c0, c1 int32
	var c2, c3, c4, c5, e, c6, c7, bh, aE, w, c8, bi, bj, c9, da, db int32
	var dc, dd, aF, de, df, dg, O, aG, bk, dh, di, dj, dk, dl, dm, dn int32
	var bl, do, dp, aH, dq, bm, bn, dr, ds, bo, dt, du, dv, dw, dx, dy int32
	var dz, aI, dA, dB, dC, bp, dD, c, dE, bq, br, bs, P, bt, bu, bv int32
	var bw, dF, bx, by, r, x, Q, C, bz, dG, y, dH, E, dI, bA, dJ int32
	var aJ, dK, dL, bB, aK, dM, bC, dN, dO, dP, dQ, dR, aL, dS, dT, dU int32
	var aM, F, aN, dV, dW, dX, dY, dZ, d0, d1, aO, d2, d3, R, d4, bD int32
	var bE, d5, d6, S, d7, d8, aP, d9, ea, bF, eb, bG, ec, bH, bI, bJ int32
	var ed, ee, ef, eg, eh, ei, aQ, ej, ek, el, bK, em, bL, en, bM, bN int32
	var bO, z, aR, eo, bP, bQ, bR, T, bS, U, V, W, X, ep, bT, aS int32
	var eq, er, es, bU, Y, Z, aa, ab, ac, s, et, bV, eu, ev, bW, ew int32
	var bX, bY, bZ, b0, b1, ad, b2, b3, b4, ex, b5, b6, ae, t, A, b7 int32
	var D, ey, B, ez, G, eA, b8, eB, b9, eC, eD, ca, aT, eE, cb, eF int32
	var eG, eH, eI, eJ, aU, eK, eL, eM, aV, H, aW, eN, eO, eP, eQ, eR int32
	var eS, eT, aX, eU, eV, af, eW, cc, cd, eX, eY, ag, eZ, e0, aY, e1 int32
	var e2, ce, e3, cf, e4, cg, ch, ci, e5, e6, e7, e8, e9, fa, aZ, fb int32
	var fc, fd, cj, fe, ck, ff, cl, cm, cn, I, fg, co, cp, cq, ah, cr int32
	var ai, aj, ak, al, fh, cs, a0, fi, fj, fk, ct, am, an, ao, J, K int32
	var fl, fm, cu, fn, fo, fp, fq, fr, ap, fs, ft, fu, fv, a1, a2, L int32
	var cv, fw, fx, fy, fz, fA, fB, fC, cw, fD, fE, a3, a4, fF, cx, fG int32
	var fH, cy, fI, fJ, fK, fL, fM, fN, fO, aq, fP, fQ, fR, cz, fS, cA int32
	var fT, fU, a5, ar, as, at, fV, cB, fW, au, fX, cC, fY, fZ, cD, a6 int32
	var f0, a7, f1, f2, f3, a8, f4, a9, f5, f6, f7, f8, f9, av, ga, gb int32
	var gc, gd, ba, bb, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm int32
	var aw, gn, bc, bd, be, gp, cH, cI, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, ax, gz, gA, gB, gC, gD, g, h, i, j, k, l, n, o, p int32
	var gE, gF, gG, gH, gI, gJ, q, gK, gL, gM int32
	_ = gq
	u = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	d = l0
	v = l1
	N = l2
	ay = l3
	bf = u
	az = u
	aA = u
	aB = u
	aC = u
	bg = u
	aD = u
n:
	cZ = m.G1
	if cZ == 2 {
		goto o
	}
	e = u
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	aE = bf
	w = bg
r:
	c8 = m.G1
	bi = 0
	if base.B2i32(c8 == bi)|base.B2i32(e == bi) != 0 {
		goto s
	}
	c = aB
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	br = az
	bs = aA
v:
	P = aE
	bt = br
	bu = bs
	bv = aC
	bw = aD
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bx = P
	by = bv
y:
	r = bx
	x = bt
	Q = bu
	C = by
	bz = bw
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG != 0 {
		goto A
	}
	y = base.B2i32(v&x == 0)
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
	E = Q
D:
	dI = m.G1
	if E != 0 {
		goto E
	}
	bA = 1
F:
	if bA != 0 {
		goto G
	}
	aK = E
H:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bL = C
J:
	en = m.G1
	if en == 0 {
		goto K
	}
	z = aK
	aR = bL
L:
	eo = m.G1
	if eo == 0 {
		goto M
	}
	U = r
	V = x
	W = aR
	X = y
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aS = v
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	bU = aS
R:
	Y = bU
	Z = U
	aa = V
	ab = z
	ac = W
	s = X
c:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	bW = Y
T:
	ew = m.G1
	if ew == 0 {
		goto U
	}
	bY = bW
	bZ = Z
	b0 = aa
V:
	b1 = bY
	ad = bZ
	b2 = b0
	b3 = ab
	b4 = ac
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ad
	b6 = b4
Y:
	ae = b1
	t = b5
	A = b2
	b7 = b3
	D = b6
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey != 0 {
		goto aa
	}
	B = base.B2i32(N&A == 0)
ab:
	ez = m.G1
	if ez == 0 {
		goto ac
	}
	G = ae
ad:
	eA = m.G1
	if G != 0 {
		goto ae
	}
	b8 = 1
af:
	if b8 != 0 {
		goto ag
	}
	aT = G
ah:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	ck = aT
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	I = ck
al:
	fg = m.G1
	if fg == 0 {
		goto am
	}
	ai = t
	aj = A
	ak = B
	al = D
an:
	fh = m.G1
	if fh == 0 {
		goto ao
	}
	a0 = I
ap:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	ct = a0
ar:
	am = ct
	an = ai
	ao = aj
	J = ak
	K = al
d:
	fl = m.G1
	if fl == 0 {
		goto as
	}
at:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(e == 8) != 0 {
		goto au
	}
	cA = am
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	ar = cA
	as = an
	at = ao
ax:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	au = ar
az:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	cD = au
aB:
	a6 = cD
e:
	f0 = m.G1
	if f0 != 0 {
		goto aC
	}
	a7 = base.B2i32(c == 2)
aD:
	f1 = m.G1
	if f1 == 0 {
		goto aE
	}
	a8 = d
aF:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
b:
	gD = m.G1
	if gD == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = cO
	v = cY
	N = cP
	ay = cQ
	bf = cR
	az = cS
	aA = cU
	aB = cT
	aC = cV
	bg = cW
	aD = cX
	goto n
a:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = p
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = o
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 44
	m.StepsLeft = b
	return 0
o:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	e = c5
	goto p
q:
	c7 = m.G0
	bh = c7 - 16
	m.G0 = bh
	aE = 0
	w = bh
	goto r
s:
	bj = 0
	c9 = m.G1
	if c9 == 2 {
		goto aI
	}
	O = 16954767
	aG = 11
	bk = bj
aJ:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	bl = bj
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	aH = bk
aN:
	dq = m.G1
	bm = 0
	if base.B2i32(dq == bm)|base.B2i32(bl == bm) != 0 {
		goto aO
	}
	bo = O
aP:
	dt = m.G1
	if dt == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		g = d
		h = v
		i = aE
		j = az
		k = aA
		l = aB
		n = aC
		o = aD
		p = 0
		goto a
	}
	c = bp
	goto t
aI:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aF)))
	df = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	O = de
	aG = df
	bk = dg
	goto aJ
aR:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bn
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = O
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bp = 0
	goto f
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bl = dn
	goto aL
aM:
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = dp
	goto aN
aO:
	bn = 0
	m.StepsLeft = b - 1
	dr = Fn5826(m, aH, O, aG, bn)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aR
	}
	bo = dr
	goto aP
aQ:
	bp = bo
	goto f
u:
	bq = 1
	br = bq
	bs = bq
	goto v
x:
	bx = P + 1
	by = P<<3 + 17994112
	goto y
A:
	y = bz
	goto B
C:
	if y != 0 {
		z = Q
		aR = C
		goto L
	}
	E = Q & 1
	goto D
E:
	bA = dI
	goto F
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 1) != 0 {
		goto aS
	}
	bB = E
aT:
	aK = bB
	goto H
aS:
	aJ = 1
	m.StepsLeft = b - 1
	dK = Fn5839(m, c, 16777336, aJ)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == aJ {
		g = d
		h = v
		i = r
		j = x
		k = E
		l = c
		n = C
		o = y
		p = aJ
		goto a
	}
	bB = dK
	goto aT
I:
	bC = 0
	dN = m.G1
	if dN == 2 {
		goto aU
	}
	aM = c
	F = C
	aN = bC
aV:
	dV = m.G1
	if dV == 2 {
		goto aW
	}
	aO = bC
aX:
	d2 = m.G1
	if d2 == 0 {
		goto aY
	}
	R = aM
aZ:
	d4 = m.G1
	bD = 0
	if base.B2i32(d4 == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 0 {
		goto a2
	}
	S = R
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
	aP = aN
a5:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aO == 1) != 0 {
		goto a6
	}
	bG = S
a7:
	ec = m.G1
	if ec == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		g = d
		h = v
		i = r
		j = x
		k = aK
		l = c
		n = C
		o = y
		p = 2
		goto a
	}
	bL = bK
	goto J
aU:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aL)))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = dS
	F = dT
	aN = dU
	goto aV
h:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bJ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bI
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bK = 0
	goto g
aW:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aO = d1
	goto aX
aY:
	if F != 0 {
		S = aM
		goto a3
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[21]))
	R = d3
	goto aZ
a0:
	bE = 0
	m.StepsLeft = b - 1
	Fn2269(m, R, 16831490, bE)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bH = R
		bI = aN
		bJ = bE
		goto h
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	d8 = Fn8120(m, F)
	a = m.M
	b = m.StepsLeft
	aP = d8
	goto a5
a6:
	m.StepsLeft = b - 1
	ea = Fn5839(m, S, F, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eb = m.G1
	if eb == bF {
		bH = S
		bI = aP
		bJ = bF
		goto h
	}
	bG = ea
	goto a7
a8:
	bK = bG
	goto g
K:
	bM = x << 1
	bN = 0
	bO = base.B2i32(r != 13)
	if r != 13 {
		P = r
		bt = bM
		bu = bN
		bv = bO
		bw = y
		goto w
	}
	Y = v
	Z = r
	aa = bM
	ab = bN
	ac = bO
	s = y
	goto c
M:
	bP = aR + 8
	bQ = 1
	bR = x << (uint(bQ) % 32)
	T = r + bQ
	bS = base.B2i32(T != 14)
	if T != 14 {
		r = T
		x = bR
		Q = z
		C = bP
		bz = bS
		goto z
	}
	U = T
	V = bR
	W = bP
	X = bS
	goto N
O:
	bT = base.B2i32(z&1 == 0)
	if z&1 == 0 {
		Y = bT
		Z = U
		aa = V
		ab = z
		ac = W
		s = X
		goto c
	}
	aS = bT
	goto P
Q:
	m.StepsLeft = b - 1
	er = Fn5839(m, c, 17994100, 4)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		g = d
		h = aS
		i = U
		j = V
		k = z
		l = c
		n = W
		o = X
		p = 3
		goto a
	}
	bU = er
	goto R
S:
	bV = 4
	m.StepsLeft = b - 1
	eu = Fn5839(m, c, 16949767, bV)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = d
		h = Y
		i = Z
		j = aa
		k = ab
		l = c
		n = ac
		o = s
		p = bV
		goto a
	}
	bW = eu
	goto T
U:
	bX = 1
	bY = bX
	bZ = 0
	b0 = bX
	goto V
X:
	b5 = ad + 1
	b6 = ad<<3 + 17994112
	goto Y
aa:
	B = b7
	goto ab
ac:
	if B != 0 {
		I = ae
		goto al
	}
	G = ae & 1
	goto ad
ae:
	b8 = eA
	goto af
ag:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 5) != 0 {
		goto a9
	}
	ca = G
ba:
	aT = ca
	goto ah
a9:
	b9 = 1
	m.StepsLeft = b - 1
	eC = Fn5839(m, c, 16777336, b9)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == b9 {
		g = d
		h = G
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 5
		goto a
	}
	ca = eC
	goto ba
ai:
	cb = 0
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aV = c
	H = D
	aW = cb
bc:
	eN = m.G1
	if eN == 2 {
		goto bd
	}
	aX = cb
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	af = aV
bg:
	eW = m.G1
	cc = 0
	if base.B2i32(eW == cc)|base.B2i32(aX == cc) != 0 {
		goto bh
	}
bi:
	eY = m.G1
	if eY == 0 {
		goto bj
	}
	ag = af
bk:
	eZ = m.G1
	if eZ == 0 {
		goto bl
	}
	aY = aW
bm:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
	cf = ag
bo:
	e4 = m.G1
	if e4 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fe = m.G1
	if fe == 1 {
		g = d
		h = aT
		i = t
		j = A
		k = B
		l = c
		n = D
		o = s
		p = 6
		goto a
	}
	ck = cj
	goto aj
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aU)))
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = eK
	H = eL
	aW = eM
	goto bc
j:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ci
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cg
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = ch
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	cj = 0
	goto i
bd:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aX = eT
	goto be
bf:
	if H != 0 {
		ag = aV
		goto bk
	}
	eV = *(*int32)(unsafe.Add(a, _consts[21]))
	af = eV
	goto bg
bh:
	cd = 0
	m.StepsLeft = b - 1
	Fn2269(m, af, 16831490, cd)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		cg = af
		ch = aW
		ci = cd
		goto j
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	e0 = Fn8120(m, H)
	a = m.M
	b = m.StepsLeft
	aY = e0
	goto bm
bn:
	m.StepsLeft = b - 1
	e2 = Fn5839(m, ag, H, aY)
	a = m.M
	b = m.StepsLeft
	ce = 1
	e3 = m.G1
	if e3 == ce {
		cg = ag
		ch = aY
		ci = ce
		goto j
	}
	cf = e2
	goto bo
bp:
	cj = cf
	goto i
ak:
	cl = A << 1
	cm = 0
	cn = base.B2i32(t != 13)
	if t != 13 {
		b1 = cm
		ad = t
		b2 = cl
		b3 = B
		b4 = cn
		goto W
	}
	am = cm
	an = t
	ao = cl
	J = B
	K = cn
	goto d
am:
	co = D + 8
	cp = 1
	cq = A << (uint(cp) % 32)
	ah = t + cp
	cr = base.B2i32(ah != 14)
	if ah != 14 {
		ae = I
		t = ah
		A = cq
		b7 = cr
		D = co
		goto Z
	}
	ai = ah
	aj = cq
	ak = cr
	al = co
	goto an
ao:
	cs = base.B2i32(I&1 == 0)
	if I&1 == 0 {
		am = cs
		an = ai
		ao = aj
		J = ak
		K = al
		goto d
	}
	a0 = cs
	goto ap
aq:
	m.StepsLeft = b - 1
	fj = Fn5839(m, c, 17994100, 4)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		g = d
		h = a0
		i = ai
		j = aj
		k = ak
		l = c
		n = al
		o = s
		p = 7
		goto a
	}
	ct = fj
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	goto at
au:
	cu = 0
	fn = m.G1
	if fn == 2 {
		goto bq
	}
	a1 = c
	a2 = 16967201
	L = w
	cv = cu
br:
	fw = m.G1
	if fw == 2 {
		goto bs
	}
	cw = cu
bt:
	fD = m.G1
	if fD == 0 {
		goto bu
	}
	a4 = cv
bv:
	fF = m.G1
	cx = 0
	if base.B2i32(fF == cx)|base.B2i32(cw == cx) != 0 {
		goto bw
	}
	cy = L
bx:
	fI = m.G1
	if fI == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fS = m.G1
	if fS == 1 {
		g = d
		h = am
		i = an
		j = ao
		k = J
		l = c
		n = K
		o = s
		p = 8
		goto a
	}
	cA = cz
	goto av
bq:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	ft = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	a1 = fs
	a2 = ft
	L = fu
	cv = fv
	goto br
bz:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a4
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	cz = 0
	goto k
bs:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cw = fC
	goto bt
bu:
	fE = m.G0
	a3 = fE - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = L
	a4 = a3
	goto bv
bw:
	m.StepsLeft = b - 1
	fG = Fn5714(m, a1, a2, L)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bz
	}
	cy = fG
	goto bx
by:
	m.G0 = a4 + 16
	cz = cy
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+176)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a5
	ar = base.B2i32(a5 == 2)
	as = fU
	at = a5
	goto ax
ay:
	if ar != 0 {
		a6 = ar
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at+12)))
	fW = base.B2i32(cB == 0)
	if cB == 0 {
		a6 = fW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d+176))) = 2
	au = w + 12
	goto az
aA:
	cC = 1
	m.StepsLeft = b - 1
	fY = Fn3353(m, cC, au, as)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cC {
		g = d
		h = au
		i = as
		j = at
		k = J
		l = c
		n = K
		o = s
		p = 9
		goto a
	}
	cD = fY
	goto aB
aC:
	a7 = a6
	goto aD
aE:
	if a7 != 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f2 == 0 {
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d+180)))
	a8 = f3
	goto aF
aG:
	a9 = 0
	f5 = m.G1
	if f5 == 2 {
		goto bA
	}
	ba = a8
	bb = c
	cE = a9
	cF = a9
bB:
	ge = m.G1
	if ge == 2 {
		goto bC
	}
	cG = a9
bD:
	gl = m.G1
	if gl == 0 {
		goto bE
	}
	bc = bb
	bd = cE
	be = cF
bF:
	gp = m.G1
	cH = 0
	if base.B2i32(gp == cH)|base.B2i32(cG == cH) != 0 {
		goto bG
	}
bH:
	gs = m.G1
	if gs == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gC = m.G1
	if gC == 1 {
		g = a8
		h = a7
		i = as
		j = at
		k = J
		l = c
		n = K
		o = s
		p = 10
		goto a
	}
	goto b
bA:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ba = ga
	bb = gb
	cE = gd
	cF = gc
	goto bB
bJ:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bd
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 16
	goto l
bC:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bD
bE:
	gm = m.G0
	aw = gm - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bb
	gn = *(*int32)(unsafe.Add(a, _consts[52]))
	bc = gn
	bd = aw + 12
	be = aw
	goto bF
bG:
	cI = 1
	m.StepsLeft = b - 1
	gq = Fn6986(m, ba, bc, cI, bd)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == cI {
		goto bJ
	}
	goto bH
bI:
	m.G0 = be + 16
	goto l
aH:
	m.G0 = w + 16
	m.StepsLeft = b
	return N
}
func Fn4642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, b, e, s, O, aS, ag, ah, ai, aT, aj, ak, cg, ch, ci int32
	var cj, ck, cl, cm, o, cn, co, aU, cp, P, i, cq, aV, al, aW, aX int32
	var cr, am, aY, aZ, an, ao, ap, aq, ar, as, at, cs, a0, ct, a1, a2 int32
	var au, a3, t, av, Q, cu, aw, cv, a4, a5, p, R, q, cw, a6, a7 int32
	var cx, cy, a8, cz, ax, a9, ba, bb, cA, bc, bd, be, bf, ay, u, G int32
	var H, cB, bg, bh, az, cC, bi, cD, cE, S, bj, bk, bl, T, bm, cF int32
	var bn, cG, U, I, aA, J, K, cH, V, cI, bo, cJ, cK, h, cL, aB int32
	var cM, cN, W, cO, bp, bq, cP, cQ, cR, br, cS, bs, bt, bu, v, bv int32
	var r, bw, aC, aD, cT, bx, w, X, cU, by, cV, n, cW, cX, cY, cZ int32
	var c0, j, c1, c2, c3, c4, c5, c6, c7, c8, c9, f, L, aE, Y, aF int32
	var bz, bA, bB, aG, da, db, dc, dd, de, df, dg, aH, dh, di, bC, dj int32
	var dk, dl, bD, bE, dm, dn, Z, aa, aI, aJ, do, bF, dp, dq, bG, dr int32
	var bH, ds, dt, bI, du, dv, dw, ab, aK, aL, aM, dx, dy, bJ, dz, bK int32
	var dA, bL, bM, bN, bO, bP, dB, dC, dD, dE, dF, dG, k, dH, dI, dJ int32
	var dK, dL, dM, bQ, dN, bR, N, ac, ad, x, dO, dP, dQ, dR, dS, dT int32
	var aN, dU, dV, dW, ae, aO, aP, dX, dY, dZ, d0, d1, d2, d3, d4, bS int32
	var bT, d5, d6, bU, d7, d8, d9, ea, eb, ec, ed, aQ, ee, ef, eg, bV int32
	var eh, af, ei, bW, bX, bY, aR, bZ, ej, ek, el, em, en, eo, y, z int32
	var A, B, C, D, E, F, ep, eq, er, es, et, eu, g, ev, ew, ex int32
	l = 0
	b0 = m.G1
	if b0 == 2 {
		goto h
	}
	b = l0
	e = l1
	s = l2
	O = l3
	aS = l
	ag = l
	ah = l
	ai = l
	aT = l
	aj = l
	ak = l
i:
	cg = m.G1
	if cg == 2 {
		goto j
	}
	o = l
k:
	cn = m.G1
	if cn == 0 {
		goto l
	}
	P = aS
	i = aT
m:
	cq = m.G1
	if cq == 0 {
		goto n
	}
	an = O
	ao = P
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
o:
	cs = m.G1
	a0 = 0
	if base.B2i32(cs == a0)|base.B2i32(o == a0) != 0 {
		goto p
	}
q:
	a1 = an
	a2 = ao
	au = ap
	a3 = aq
	t = ar
	av = as
	Q = at
r:
	cu = m.G1
	if cu != 0 {
		goto s
	}
	aw = base.B2i32(uint32(s) <= uint32(e))
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	p = aw
	R = a2
	q = a3
v:
	cw = m.G1
	if cw == 0 {
		goto w
	}
	ay = R
	u = au
	G = av
	H = Q
x:
	cB = m.G1
	if cB|ay == 0 {
		goto y
	}
	az = ay
z:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	bk = p
	bl = az
D:
	T = bk
	bm = bl
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	U = T
	I = bm
	aA = u
	J = G
	K = H
b:
	cH = m.G1
	if cH != 0 {
		goto G
	}
	V = 0
H:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	h = U
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(o == 3) != 0 {
		goto K
	}
	W = I
L:
	cO = m.G1
	if cO == 0 {
		goto M
	}
	bt = W
	bu = q
N:
	v = h
	bv = bt
	r = V
	bw = bu
	aC = J
	aD = K
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	w = bv
	X = bw
Q:
	cU = m.G1
	if X != 0 {
		goto R
	}
	by = 1
S:
	if by != 0 {
		goto T
	}
U:
	dM = m.G1
	if dM == 0 {
		goto V
	}
	N = X
	ac = t
	ad = aC
	x = aD
W:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(o == 5) != 0 {
		goto X
	}
	af = ac
Y:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
c:
	el = m.G1
	if el == 0 {
		goto aa
	}
d:
	eo = m.G1
	if eo == 0 {
		goto ab
	}
ac:
	m.StepsLeft = c
	return
h:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = b5
	e = cf
	s = b6
	O = b7
	aS = b8
	ag = b9
	ah = ca
	ai = ce
	aT = cb
	aj = cd
	ak = cc
	goto i
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = F
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 44
	m.StepsLeft = c
	return
j:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	o = cm
	goto k
l:
	co = m.G0
	aU = co - 32
	m.G0 = aU
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	P = base.B2i32(cp&1 == 0)
	i = aU
	goto m
n:
	if P != 0 {
		a1 = O
		a2 = P
		au = ag
		a3 = ah
		t = ai
		av = aj
		Q = ak
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+36)))
	al = *(*int32)(unsafe.Add(a, uint32(b+48)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+144)))
	aX = i + 16
	cr = *(*int32)(unsafe.Add(a, uint32(b+44)))
	am = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aY = cr - am
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am - al
	aZ = al - aV
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	an = aZ
	ao = aV
	ap = al
	aq = aW
	ar = aY
	as = am
	at = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn4478(m, b, 16972558, i)
	a = m.M
	c = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		y = an
		z = ao
		A = ap
		B = aq
		C = ar
		D = as
		E = at
		F = 0
		goto a
	}
	goto q
s:
	aw = a1
	goto t
u:
	if aw != 0 {
		goto d
	}
	a4 = b + 184
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	p = a5
	R = base.B2i32(a5 == 0)
	q = a4
	goto v
w:
	if R != 0 {
		U = p
		I = R
		aA = au
		J = av
		K = Q
		goto b
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a7 <= a6 {
		goto ad
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cy+a7-1))))
	cz = base.B2i32(a8 == 10)
	ax = *(*int32)(unsafe.Add(a, uint32(b+196)))
	a9 = cz + ax
	if a8 == 10 {
		bc = a9
		bd = a6
		be = ax
		goto ae
	}
	ba = a9
	bb = ax
af:
	cA = *(*int32)(unsafe.Add(a, uint32(b+200)))
	bc = ba
	bd = cA
	be = bb
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(b+144)))
	ay = base.B2i32(bf != bc)
	u = bd
	G = bf
	H = be
	goto x
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(b+196)))
	ba = cx
	bb = Q
	goto af
y:
	bg = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bh = base.B2i32(u == e-bg)
	if u == e-bg {
		T = p
		bm = bh
		goto E
	}
	az = bh
	goto z
A:
	m.StepsLeft = c - 1
	Fn4480(m, b, 321, 7944)
	a = m.M
	c = m.StepsLeft
	bi = 1
	cD = m.G1
	if cD == bi {
		y = p
		z = az
		A = u
		B = q
		C = t
		D = G
		E = H
		F = bi
		goto a
	}
	goto B
C:
	S = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bj = base.B2i32(S == 0)
	if S == 0 {
		U = S
		I = bj
		aA = u
		J = G
		K = H
		goto b
	}
	bk = S
	bl = bj
	goto D
F:
	bn = T + 8
	cG = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = T
	bv = bn
	r = cG
	bw = q
	aC = G
	aD = H
	goto O
G:
	V = aA
	goto H
I:
	bo = 1
	m.StepsLeft = c - 1
	cJ = Fn2751(m, bo, 16)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == bo {
		y = U
		z = I
		A = V
		B = q
		C = t
		D = J
		E = K
		F = 2
		goto a
	}
	h = cJ
	goto J
K:
	aB = 1
	m.StepsLeft = c - 1
	cM = Fn2751(m, aB, aB)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == aB {
		y = h
		z = I
		A = V
		B = q
		C = t
		D = J
		E = K
		F = 3
		goto a
	}
	W = cM
	goto L
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	bq = *(*int32)(unsafe.Add(a, uint32(b+156)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bq != cP {
		goto ag
	}
ah:
	cR = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+188))) = cR
	br = b + 192
	cS = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bs = e - cS
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = br
	bu = bs
	goto N
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if cQ != 1 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bq
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto aj
P:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	bx = s - e
	w = bx
	X = base.B2i32(r <= bx^2147483647)
	goto Q
R:
	by = cU
	goto S
T:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(o == 4) != 0 {
		goto ak
	}
al:
	dL = m.G1
	if dL == 0 {
		goto c
	}
	goto U
ak:
	n = 0
	cW = m.G1
	if cW == 2 {
		goto am
	}
	f = b
	L = n
	aE = 16846775
	Y = n
	aF = n
	bz = n
	bA = n
	bB = n
	aG = n
an:
	da = m.G1
	if da == 2 {
		goto ao
	}
	aH = n
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Z = L
	aa = bz
	aI = bA
	aJ = bB
ar:
	do = m.G1
	bF = 0
	if base.B2i32(do == bF)|base.B2i32(aH == bF) != 0 {
		goto as
	}
	bG = Z
at:
	dr = m.G1
	if dr == 0 {
		goto au
	}
	ab = f
	aK = bG
	aL = aF
	aM = aG
av:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aH == 1) != 0 {
		goto aw
	}
	bK = ab
ax:
	dA = m.G1
	if dA == 0 {
		goto ay
	}
e:
	dK = m.G1
	if dK == 1 {
		y = v
		z = w
		A = r
		B = X
		C = t
		D = aC
		E = aD
		F = 4
		goto a
	}
	goto al
am:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 36
	c0 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = c1
	L = c9
	aE = c2
	Y = c3
	aF = c4
	bz = c5
	bA = c6
	bB = c7
	aG = c8
	goto an
f:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bP
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bO
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 36
	goto e
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aH = dg
	goto ap
aq:
	di = m.G0
	bC = di - 16
	m.G0 = bC
	if L != 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dl = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bD = dk - dl
	bE = f + 144
aA:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = *(*int32)(unsafe.Add(a, uint32(f+180)))
	Z = dn
	aa = bC
	aI = bD
	aJ = dm
	goto ar
az:
	dj = *(*int32)(unsafe.Add(a, uint32(L+12)))
	bD = dj
	bE = L + 8
	goto aA
as:
	m.StepsLeft = c - 1
	dp = Fn3306(m, Z)
	a = m.M
	c = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bL = f
		bM = Z
		bN = aF
		bO = aG
		bP = 0
		goto f
	}
	bG = dp
	goto at
au:
	bH = f + 240
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	dt = ds | 4096
	*(*uint16)(unsafe.Add(a, uint32(bH))) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	bI = f + 260
	du = *(*int32)(unsafe.Add(a, uint32(bI)))
	dv = *(*int32)(unsafe.Add(a, uint32(f+152)))
	dw = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ab = dw
	aK = bI
	aL = du
	aM = dv
	goto av
aw:
	m.StepsLeft = c - 1
	dy = Fn2268(m, aL, aM, aJ, aI, ab, aE, Y)
	a = m.M
	c = m.StepsLeft
	bJ = 1
	dz = m.G1
	if dz == bJ {
		bL = ab
		bM = aK
		bN = aL
		bO = aM
		bP = bJ
		goto f
	}
	bK = dy
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK
	m.G0 = aa + 16
	goto e
V:
	bQ = v + 12
	dN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = w + r
	N = bR
	ac = bR + 1
	ad = bQ
	x = dN
	goto W
X:
	dP = m.G1
	if dP == 2 {
		goto aB
	}
	ae = x
	aO = ac
	aP = 1
aC:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto aD
	}
	bS = 0
aE:
	if base.B2i32(dX == 0)|base.B2i32(bS == 0) != 0 {
		goto aF
	}
	bU = ae
aG:
	d7 = m.G1
	if d7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eh = m.G1
	if eh == 1 {
		y = v
		z = w
		A = r
		B = N
		C = ac
		D = ad
		E = x
		F = 5
		goto a
	}
	af = bV
	goto Y
aB:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 12
	dT = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	dV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	ae = dU
	aO = dV
	aP = dW
	goto aC
aI:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bT
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bV = 0
	goto g
aD:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bS = d4
	goto aE
aF:
	bT = 0
	m.StepsLeft = c - 1
	d5 = Fn2886(m, ae, aO, aP, bT)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aI
	}
	bU = d5
	goto aG
aH:
	bV = bU
	goto g
Z:
	bW = v + 8
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	if w != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(bW))) = N
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(N+ej))) = uint8(ek)
	goto c
aJ:
	bX = -1
	if uint32(r+x) < uint32(e) {
		goto aL
	}
	bY = e - x
aM:
	if uint32(e) < uint32(x) {
		goto aN
	}
	aR = bY
aO:
	if aR == -1 {
		goto aP
	}
	bZ = af + aR
aQ:
	base.MemoryCopy(m, r+af, bZ, w)
	goto aK
aL:
	bY = bX
	goto aM
aN:
	aR = bX
	goto aO
aP:
	bZ = e
	goto aQ
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	em = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = em
	en = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(b+200))) = s - en
	goto d
ab:
	m.G0 = i + 32
	goto ac
}
func Fn4940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ck, cl, cm, cn, co, y, cp, cq, cr, cs, c, a1, a2, a3, ct int32
	var cu, cv, cw, cx, cy, cz, i, cA, a4, v, h, R, cB, a5, z, cC int32
	var S, a6, a7, d, l, cD, a8, cE, a9, cF, cG, ba, cH, cI, cJ, T int32
	var cK, cL, cM, cN, cO, U, cP, cQ, cR, e, V, bb, cS, cT, cU, cV int32
	var cW, cX, cY, W, cZ, c0, c1, c2, A, c3, X, bc, c4, B, Y, Z int32
	var n, c5, bd, c6, c7, aa, c8, c9, be, da, ab, ac, bf, bg, bh, ad int32
	var ae, db, dc, bi, dd, bj, bk, bl, de, df, dg, dh, di, dj, af, dk int32
	var dl, dm, dn, do, dp, dq, ag, ah, dr, w, ds, ai, bm, aj, bn, dt int32
	var C, du, ak, dv, dw, bo, bp, dx, dy, dz, D, bq, dA, al, dB, br int32
	var bs, bt, bu, dC, am, dD, an, bv, bw, dE, bx, ao, by, dF, dG, dH int32
	var dI, dJ, bz, dK, ap, E, bA, bB, dL, dM, dN, F, aq, bC, dO, bD int32
	var dP, x, ar, dQ, dR, dS, dT, dU, dV, as, dW, dX, dY, G, bE, bF int32
	var dZ, d0, d1, d2, d3, d4, d5, at, d6, d7, bG, au, d8, av, d9, bH int32
	var bI, bJ, bK, ea, aw, eb, o, H, ec, I, ed, bL, ee, ef, eg, eh int32
	var ei, ax, ej, ek, el, ay, az, aA, em, en, eo, ep, eq, er, es, et int32
	var bM, bN, eu, ev, ew, ex, ey, ez, eA, aB, eB, eC, eD, eE, eF, bO int32
	var eG, aC, eH, aD, eI, eJ, eK, eL, eM, J, eN, eO, eP, eQ, j, aE int32
	var aF, bP, eR, eS, eT, eU, eV, eW, eX, aG, eY, eZ, bQ, bR, p, e0 int32
	var aH, bS, aI, bT, e1, K, e2, aJ, e3, e4, bU, e5, e6, e7, e8, bV int32
	var bW, e9, fa, fb, fc, fd, bX, fe, ff, bY, fg, fh, fi, fj, fk, fl int32
	var L, fm, fn, fo, bZ, fp, fq, fr, b0, b1, fs, ft, fu, fv, fw, fx int32
	var aK, fy, fz, fA, b2, fB, aL, fC, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var q, fL, fM, fN, fO, fP, fQ, fR, N, fS, fT, fU, b3, b4, fV, b5 int32
	var fW, fX, fY, aM, fZ, f0, f1, f2, f3, aN, f4, f5, f6, f, aO, b6 int32
	var f7, f8, f9, ga, gb, gc, gd, aP, ge, gf, gg, gh, O, gi, aQ, b7 int32
	var gj, P, aR, aS, r, gk, b8, gl, gm, aT, gn, gp, b9, gq, aU, aV int32
	var ca, cb, cc, aW, aX, gr, gs, cd, gt, ce, cf, cg, gu, gv, gw, gx int32
	var gy, gz, aY, gA, gB, gC, ch, gD, gE, gF, gG, aZ, gH, gI, gJ, gK int32
	var gL, ci, gM, gN, gO, gP, gQ, gR, a0, gS, cj, g, gT, s, t, u int32
	var gU, gV, gW, gX, gY, gZ, Q, g0, g1, g2 int32
	_, _ = dc, gs
	k = 0
	ck = m.G1
	if ck == 2 {
		goto E
	}
	c = l0
	a1 = l1
	a2 = k
	a3 = k
F:
	ct = m.G1
	if ct == 2 {
		goto G
	}
	i = k
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	v = a1
	h = a2
	R = a3
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	z = R
L:
	cC = m.G1
	if cC == 0 {
		goto M
	}
	d = v
	l = h
N:
	cD = m.G1
	if d != 0 {
		goto O
	}
	a8 = 1
P:
	if a8 != 0 {
		goto Q
	}
R:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 2) != 0 {
		goto S
	}
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		a0 = d
		goto k
	}
	ag = d
	ah = l
l:
	dr = m.G1
	if dr == 0 {
		goto W
	}
	x = ag
	ar = ah
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	aL = ar
Z:
	fC = m.G1
	if fC|aL == 0 {
		g = x
		goto a
	}
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
ab:
	a0 = x
k:
	gS = m.G1
	if gS != 0 {
		goto ac
	}
	cj = 1
ad:
	g = cj
a:
	gT = m.G1
	if gT == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cp
	a1 = cs
	a2 = cq
	a3 = cr
	goto F
b:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = u
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 16
	m.StepsLeft = b
	return 0
G:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	i = cz
	goto H
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 1
	h = a4
	R = a4 & 256
	goto J
K:
	if R != 0 {
		g = v
		goto a
	}
	a5 = 0
	z = base.B2i32(c == a5) | base.B2i32(c&3 != a5)
	goto L
M:
	if z != 0 {
		ag = v
		ah = h
		goto l
	}
	if h&127007 == 53274 {
		g = v
		goto a
	}
	S = h & 31
	if S != 28 {
		goto af
	}
	a7 = h
ag:
	d = base.B2i32(S != 7)
	l = a7
	goto N
af:
	a6 = base.B2i32(h&30 != 2)
	if h&30 != 2 {
		ag = S
		ah = a6
		goto l
	}
	a7 = a6
	goto ag
O:
	a8 = cD
	goto P
Q:
	cE = m.G1
	a9 = 0
	if base.B2i32(cE == a9)|base.B2i32(i == a9) != 0 {
		goto ah
	}
ai:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
ak:
	cI = m.G1
	if cI == 0 {
		a0 = d
		goto k
	}
	goto R
ah:
	m.StepsLeft = b - 1
	Fn1334(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		s = d
		t = l
		u = 0
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4905(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cH = m.G1
	if cH == ba {
		s = d
		t = l
		u = ba
		goto b
	}
	goto ak
S:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto al
	}
	e = c
	V = T
	bb = T
am:
	cS = m.G1
	if cS == 2 {
		goto an
	}
	W = T
ao:
	cZ = m.G1
	if cZ == 0 {
		goto ap
	}
	A = bb
aq:
	c3 = m.G1
	if c3 == 0 {
		goto ar
	}
	Z = V
	n = A
as:
	c5 = m.G1
	bd = 0
	if base.B2i32(c5 == bd)|base.B2i32(W == bd) != 0 {
		goto at
	}
	aa = Z
au:
	c8 = m.G1
	if c8 == 0 {
		goto av
	}
	bg = aa
	bh = n
aw:
	ad = bg
	ae = bh
m:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
c:
	dn = m.G1
	if dn == 1 {
		s = d
		t = l
		u = 2
		goto b
	}
	goto T
al:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	e = cP
	V = cR
	bb = cQ
	goto am
n:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bl
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bj
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	goto c
an:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	W = cY
	goto ao
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c0&31 != 1 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[36]))
	if c1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c2 = Fn2766(m, e)
	a = m.M
	b = m.StepsLeft
	A = base.B2i32(c2 == 0)
	goto aq
ar:
	if A != 0 {
		ad = V
		ae = A
		goto m
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X&31 != 26 {
		goto e
	}
	if X&127002 == 53274 {
		goto e
	}
	if X&131072 != 0 {
		goto ay
	}
	bc = 1610612736
az:
	B = bc
aA:
	Y = B & 335544320
	if Y != 0 {
		ad = Y
		ae = B
		goto m
	}
	Z = Y
	n = B
	goto as
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = c4
	goto aA
ay:
	bc = 1879048193
	goto az
at:
	m.StepsLeft = b - 1
	c6 = Fn5674(m, n)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bj = Z
		bk = n
		bl = 0
		goto n
	}
	aa = c6
	goto au
av:
	if aa&67108864 != 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[53]))
	be = c9 + n&524287*20
	da = int32(*(*uint8)(unsafe.Add(a, uint32(be+16))))
	ab = int32(uint32(n)>>19) & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(be+17))))
	if uint32(ac) < uint32(ab) {
		goto aB
	}
	bf = ac
aC:
	if uint32(bf) <= uint32(da) {
		goto c
	}
	bg = ac
	bh = ab
	goto aw
aB:
	bf = ab
	goto aC
ax:
	m.StepsLeft = b - 1
	dc = Fn2756(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dd = m.G1
	if dd == bi {
		bj = ad
		bk = ae
		bl = bi
		goto n
	}
	goto c
U:
	m.StepsLeft = b - 1
	Fn4905(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		s = d
		t = l
		u = 3
		goto b
	}
	goto V
W:
	w = 0
	ds = m.G0
	ai = ds - 16
	m.G0 = ai
	if c == w {
		D = w
		goto g
	}
	if c&3 != 0 {
		D = w
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	if bm == 0 {
		goto aD
	}
	C = bm
aE:
	if C != 0 {
		goto aF
	}
aG:
	ak = C
o:
	m.StepsLeft = b - 1
	dv = Fn2724(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = dv
aH:
	bp = 0
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if dx == bp {
		D = bp
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+36)))
	D = base.B2i32(bo != dz)
g:
	m.G0 = ai + 16
	if D != 0 {
		goto aI
	}
aJ:
	E = 2
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA&2048 == 0 {
		g = E
		goto a
	}
	bB = 1
	if c == 0 {
		F = bB
		goto h
	}
	if c&3 != 0 {
		F = bB
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	switch dL&31 - 11 {
	case 0:
		F = 0
		goto h
	case 1:
		goto aK
	default:
	}
	F = 1
h:
	aq = F
aL:
	if z|aq != 0 {
		goto aM
	}
	if bA&31 != 12 {
		g = E
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(dO&-2+60))))
	dP = base.B2i32(bD&128 == 0)
	if bD&128 == 0 {
		g = E
		goto a
	}
	x = E
	ar = dP
	goto X
aN:
	dw = *(*int32)(unsafe.Add(a, uint32(C+328)))
	bo = dw
	goto aH
aD:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = w
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if bn == 0 {
		ak = w
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	C = dt
	goto aE
aF:
	du = *(*int32)(unsafe.Add(a, _consts[40]))
	if du == 0 {
		goto aN
	}
	goto aG
aI:
	bq = 2
	dA = m.G0
	al = dA - 16
	m.G0 = al
	dB = *(*int32)(unsafe.Add(a, _consts[42]))
	br = *(*int32)(unsafe.Add(a, _consts[36]))
	if br != 0 {
		am = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	if bu == bt {
		am = bt
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	am = dC
p:
	dD = *(*int32)(unsafe.Add(a, uint32(dB+44)))
	m.G0 = al + 16
	if base.B2i32(dD == am) == 0 {
		g = bq
		goto a
	}
	an = 0
	bv = *(*int32)(unsafe.Add(a, _consts[42]))
	bw = bv + 584
	dE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dE == an {
		ap = an
		goto q
	}
	bx = 0
	ao = bx
	by = bx
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if dF == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bv+580)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+ao)))
	dI = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+36)))
	if dH == dJ {
		goto r
	}
	bz = by + 1
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bz) < uint32(dK) {
		ao = ao + 12
		by = bz
		goto aO
	}
	ap = an
q:
	if ap == 0 {
		g = bq
		goto a
	}
	goto aJ
aP:
	ap = 1
	goto q
r:
	goto aP
aK:
	dM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM&-2+60)))
	aq = int32(uint32(dN)>>8) & 1
	goto aL
aM:
	if aq != 0 {
		goto aQ
	}
	bC = 2
aR:
	m.StepsLeft = b
	return bC
aQ:
	bC = 0
	goto aR
Y:
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	G = c
	bE = k
	bF = k
aT:
	dZ = m.G1
	if dZ == 2 {
		goto aU
	}
	at = k
aV:
	d6 = m.G1
	if d6 == 0 {
		goto aW
	}
	o = bE
	H = bF
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	I = H
aZ:
	ed = m.G1
	bL = 0
	if base.B2i32(ed == bL)|base.B2i32(at == bL) != 0 {
		goto a0
	}
a1:
	eF = m.G1
	if eF == 0 {
		goto s
	}
	bO = I
a2:
	eG = m.G1
	if eG != 0 {
		goto a3
	}
	aC = o + 12
a4:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(at == 1) != 0 {
		goto a5
	}
s:
	fq = m.G1
	if fq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fB = m.G1
	if fB == 1 {
		s = x
		t = ar
		u = 4
		goto b
	}
	aL = b2
	goto Z
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	dX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(as)+8))
	G = dW
	bE = dY
	bF = dX
	goto aT
u:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = b1
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = o
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	b2 = 0
	goto t
aU:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	at = d5
	goto aV
aW:
	d7 = m.G0
	bG = 16
	au = d7 - bG
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 0
	d8 = m.G0
	av = d8 - bG
	m.G0 = av
	d9 = *(*int32)(unsafe.Add(a, _consts[42]))
	bH = *(*int32)(unsafe.Add(a, _consts[36]))
	if bH != 0 {
		aw = bH
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		aw = bJ
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aw = ea
v:
	eb = *(*int32)(unsafe.Add(a, uint32(d9+44)))
	m.G0 = av + 16
	o = au
	H = base.B2i32(base.B2i32(eb == aw) == 0)
	goto aX
aY:
	if H != 0 {
		bO = H
		goto a2
	}
	I = o + 12
	goto aZ
a0:
	ee = m.G1
	if ee == 2 {
		goto a7
	}
	ay = G
	az = 2972
	aA = I
a8:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto a9
	}
	bM = 0
ba:
	if base.B2i32(em == 0)|base.B2i32(bM == 0) != 0 {
		goto bb
	}
w:
	eE = m.G1
	if eE == 1 {
		b0 = I
		b1 = 0
		goto u
	}
	goto a1
a7:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ej
	az = ek
	aA = el
	goto a8
bc:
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
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto w
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bM = et
	goto ba
bb:
	bN = 1
	m.StepsLeft = b - 1
	Fn2866(m, ay, az, aA, bN)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bN {
		goto bc
	}
	goto w
a3:
	aC = bO
	goto a4
a5:
	aD = 0
	eI = m.G1
	if eI == 2 {
		goto bd
	}
	j = G
	aE = 2972
	aF = aC
	bP = aD
be:
	eR = m.G1
	if eR == 2 {
		goto bf
	}
	aG = aD
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	bR = aD
	p = bP
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
bk:
	e8 = m.G1
	bV = 0
	if base.B2i32(e8 == bV)|base.B2i32(aG == bV) != 0 {
		goto bl
	}
bm:
	fa = m.G1
	if fa == 0 {
		goto bn
	}
bo:
	fb = m.G1
	if fb == 0 {
		goto bp
	}
bq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aG == 1) != 0 {
		goto br
	}
bs:
	ff = m.G1
	if ff == 0 {
		goto bt
	}
x:
	bZ = 1
	fp = m.G1
	if fp == bZ {
		b0 = aC
		b1 = bZ
		goto u
	}
	goto s
bd:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(J)))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = eN
	aE = eQ
	aF = eO
	bP = eP
	goto be
y:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bY
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = p
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	goto x
bf:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aG = eX
	goto bg
bh:
	eZ = m.G0
	bQ = eZ - 16
	m.G0 = bQ
	bR = base.B2i32(j == 0)
	p = bQ
	goto bi
bj:
	if bR != 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	aH = 0
	bS = *(*int32)(unsafe.Add(a, _consts[36]))
	if bS == aH {
		goto bu
	}
	K = bS
bv:
	if K != 0 {
		goto bw
	}
bx:
	aJ = K
z:
	m.StepsLeft = b - 1
	e3 = Fn2724(m, aJ)
	a = m.M
	b = m.StepsLeft
	bU = e3
by:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if e5 == 0 {
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+36)))
	if bU != e7 {
		goto bo
	}
i:
	goto bk
bz:
	e4 = *(*int32)(unsafe.Add(a, uint32(K+328)))
	bU = e4
	goto by
bu:
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aI
	if aI == 0 {
		aJ = aH
		goto z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	if bT == 0 {
		aJ = aH
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	K = e1
	goto bv
bw:
	e2 = *(*int32)(unsafe.Add(a, _consts[40]))
	if e2 == 0 {
		goto bz
	}
	goto bx
bl:
	bW = 1
	m.StepsLeft = b - 1
	Fn2866(m, j, aE, aF, bW)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bW {
		bY = 0
		goto y
	}
	goto bm
bn:
	m.G0 = p + 16
	goto x
bp:
	m.StepsLeft = b - 1
	fc = Fn2870(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2289(m, 16811473, p)
	a = m.M
	b = m.StepsLeft
	bX = 1
	fe = m.G1
	if fe == bX {
		bY = bX
		goto y
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	fr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.G0 = o + 16
	b2 = base.B2i32(fr == 0)
	goto t
aa:
	fE = m.G1
	if fE == 2 {
		goto bA
	}
	q = c
bB:
	fL = m.G1
	if fL == 2 {
		goto bC
	}
	N = 0
bD:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto bE
	}
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = base.B2i32(fU&31 != 7)
bF:
	if b3 != 0 {
		goto bG
	}
	b4 = 1
bH:
	if b4 != 0 {
		goto bI
	}
bJ:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(N == 1) != 0 {
		goto bK
	}
A:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(N == 2) != 0 {
		goto bL
	}
bM:
	gG = m.G1
	if gG == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	q = fK
	goto bB
B:
	gR = m.G1
	if gR == 1 {
		s = x
		t = aL
		u = 5
		goto b
	}
	goto ab
j:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = aZ
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + ci
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = q
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + ci
	goto B
bC:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	N = fR
	goto bD
bE:
	b3 = 0
	goto bF
bG:
	b4 = fS
	goto bH
bI:
	fV = m.G1
	b5 = 0
	if base.B2i32(fV == b5)|base.B2i32(N == b5) != 0 {
		goto bN
	}
bO:
	fX = m.G1
	if fX == 0 {
		goto A
	}
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn1334(m, q)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		aZ = 0
		goto j
	}
	goto bO
bK:
	aM = 0
	fZ = m.G1
	if fZ == 2 {
		goto bP
	}
	f = q
	aO = aM
	b6 = aM
bQ:
	f7 = m.G1
	if f7 == 2 {
		goto bR
	}
	aP = aM
bS:
	ge = m.G1
	if ge == 0 {
		goto bT
	}
	O = b6
bU:
	gi = m.G1
	if gi == 0 {
		goto bV
	}
	aS = aO
	r = O
bW:
	gk = m.G1
	b8 = 0
	if base.B2i32(gk == b8)|base.B2i32(aP == b8) != 0 {
		goto bX
	}
	aT = aS
bY:
	gn = m.G1
	if gn == 0 {
		goto bZ
	}
	cb = aT
	cc = r
b0:
	aW = cb
	aX = cc
C:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aP == 1) != 0 {
		goto b1
	}
d:
	ch = 1
	gD = m.G1
	if gD == ch {
		aZ = ch
		goto j
	}
	goto A
bP:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 12
	f3 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f = f4
	aO = f6
	b6 = f5
	goto bQ
D:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = cg
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = f
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ce
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	goto d
bR:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	aP = gd
	goto bS
bT:
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if gf&31 != 1 {
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, _consts[36]))
	if gg != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	gh = Fn2766(m, f)
	a = m.M
	b = m.StepsLeft
	O = base.B2i32(gh == 0)
	goto bU
bV:
	if O != 0 {
		aW = aO
		aX = O
		goto C
	}
	if f == 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 26 {
		goto f
	}
	if aQ&127002 == 53274 {
		goto f
	}
	if aQ&131072 != 0 {
		goto b2
	}
	b7 = 1610612736
b3:
	P = b7
b4:
	aR = P & 335544320
	if aR != 0 {
		aW = aR
		aX = P
		goto C
	}
	aS = aR
	r = P
	goto bW
f:
	gj = *(*int32)(unsafe.Add(a, uint32(f+8)))
	P = gj
	goto b4
b2:
	b7 = 1879048193
	goto b3
bX:
	m.StepsLeft = b - 1
	gl = Fn5674(m, r)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ce = aS
		cf = r
		cg = 0
		goto D
	}
	aT = gl
	goto bY
bZ:
	if aT&67108864 != 0 {
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, _consts[53]))
	b9 = gp + r&524287*20
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b9+16))))
	aU = int32(uint32(r)>>19) & 255
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b9+17))))
	if uint32(aV) < uint32(aU) {
		goto b5
	}
	ca = aV
b6:
	if uint32(ca) <= uint32(gq) {
		goto d
	}
	cb = aV
	cc = aU
	goto b0
b5:
	ca = aU
	goto b6
b1:
	m.StepsLeft = b - 1
	gs = Fn2756(m, f)
	a = m.M
	b = m.StepsLeft
	cd = 1
	gt = m.G1
	if gt == cd {
		ce = aW
		cf = aX
		cg = cd
		goto D
	}
	goto d
bL:
	m.StepsLeft = b - 1
	Fn4905(m, q)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		aZ = 2
		goto j
	}
	goto bM
ac:
	cj = a0
	goto ad
ae:
	m.StepsLeft = b
	return g
}
func Fn4981(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cK, cL, cM, cN, cO, i, cP, cQ, cR, cS, cT, cU, cV, t, bc int32
	var bd, be, az, bf, w, cW, cX, cY, cZ, c0, c1, c2, g, c3, c4, aA int32
	var c5, bg, bh, bi, O, c6, P, aB, c7, e, Q, c, x, d, c8, c9 int32
	var R, da, db, y, dc, bj, dd, de, aC, df, bk, bl, dg, bm, bn, S int32
	var T, U, dh, di, V, dj, dk, bo, dl, aD, dm, bp, bq, dn, br, do int32
	var bs, aE, W, bt, dp, bu, u, dq, dr, ds, f, dt, bv, du, bw, aF int32
	var bx, dv, dw, by, dx, aG, aH, bz, X, aI, Y, dy, bA, dz, Z, aa int32
	var dA, ab, dB, dC, dD, dE, dF, z, dG, dH, dI, dJ, dK, ac, ad, bB int32
	var bC, bD, dL, dM, dN, dO, dP, dQ, dR, A, dS, bE, dT, bF, bG, dU int32
	var dV, aJ, bH, dW, ae, v, aK, aL, dX, bI, dY, dZ, aM, d0, d1, af int32
	var bJ, aN, d2, d3, bK, d4, B, d5, d6, d7, d8, bL, d9, ea, ag, eb int32
	var ec, ed, ah, ee, bM, bN, ef, bO, bP, eg, ai, aj, eh, ei, ej, ek int32
	var el, em, C, en, eo, ep, bQ, eq, aO, er, bR, bS, es, ak, bT, bU int32
	var et, al, eu, bV, ev, ew, ex, ey, ez, D, eA, eB, am, bW, eC, eD int32
	var eE, eF, eG, eH, eI, aP, eJ, eK, j, bX, eL, aQ, E, eM, bY, eN int32
	var eO, eP, eQ, bZ, eR, eS, b0, eT, eU, eV, eW, eX, eY, F, eZ, e0 int32
	var e1, e2, e3, b1, b2, b3, e4, b4, b5, e5, b6, an, G, aR, b7, b8 int32
	var e6, H, ao, ap, aS, aT, e7, aU, aV, aq, ar, e8, e9, fa, aW, aX int32
	var fb, b9, ca, cb, aY, cc, fc, cd, fd, aZ, fe, ff, ce, fg, fh, fi int32
	var fj, fk, I, fl, fm, as, cf, fn, fo, fp, fq, fr, fs, ft, a0, fu int32
	var fv, k, cg, fw, a1, J, fx, ch, fy, fz, fA, fB, ci, fC, fD, cj int32
	var fE, fF, fG, fH, fI, fJ, K, fK, fL, fM, fN, fO, fP, fQ, fR, l int32
	var n, o, p, q, r, fS, fT, fU, fV, fW, fX, s, fY, fZ, f0 int32
	var ck, cl, a2, f1, f2, f3, cm, a3, cn, f4, at, f5, f6, f7, L, au int64
	var f8, av, a4, co, cp, a5, cq, f9, cr, ga, cs, a6, ct, cu, cv, cw int64
	var cx, cy, a7, gb, gc, gd, cz, a8, cA, ge, aw, gf, gg, gh, N, ax int64
	var gi, ay, a9, cB, cC, ba, cD, gj, cE, gk, cF, bb, cG, cH, cI, cJ int64
	_, _ = eQ, fB
	h = 0
	cK = m.G1
	if cK == 2 {
		goto l
	}
	t = l0
	bc = h
	bd = h
	be = h
	az = h
	bf = h
	w = h
m:
	cW = m.G1
	if cW == 2 {
		goto n
	}
	g = h
o:
	c3 = m.G1
	if c3 == 0 {
		goto p
	}
	e = bc
	Q = bd
	c = be
	x = az
	d = bf
q:
	c8 = m.G1
	if c8 == 0 {
		goto r
	}
	R = Q
s:
	da = m.G1
	if da == 0 {
		goto t
	}
	y = R
u:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(g == bj) != 0 {
		goto v
	}
	aC = x
w:
	df = m.G1
	if df == 0 {
		aE = y
		W = aC
		bt = w
		goto x
	}
	bk = y
	bl = aC
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	S = bk
	T = bl
	U = w
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	V = S
C:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aD = T
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
G:
	bp = V
	bq = aD
H:
	dn = m.G1
	if dn == 0 {
		goto I
	}
	bs = bp
J:
	aE = bs
	W = bq
	bt = U
x:
	dp = m.G1
	if dp == 0 {
		goto K
	}
	u = bt
L:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	f = e
N:
	dt = m.G1
	if dt == 0 {
		goto O
	}
	X = f
	aI = aE
	Y = W
P:
	dy = m.G1
	if dy == 0 {
		goto Q
	}
	Z = X
	aa = aI
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aO = aa
T:
	er = m.G1
	if er == 0 {
		goto U
	}
	ak = Z
	bT = aO
V:
	bU = bT
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = m.G1
	if et == 0 {
		goto X
	}
	al = bU
Y:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	e3 = m.G1
	if e3 == 0 {
		goto ab
	}
	b3 = al
ac:
	e4 = m.G1
	if e4 == 0 {
		goto b
	}
	b4 = ak
	b5 = b3
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	H = b4
	ao = b5
	ap = Y
	aS = d
	aT = u
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	aq = aS
	ar = aT
ah:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	fa = m.G1
	if fa == 0 {
		goto ak
	}
al:
	aW = aq
	aX = ar
d:
	fb = m.G1
	if fb == 0 {
		goto am
	}
	b9 = H
	ca = ao
	cb = ap
	aY = aW
	cc = aX
an:
	fc = m.G1
	if fc == 0 {
		goto ao
	}
	aZ = b9
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto ap
	}
aq:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
as:
	fO = m.G1
	if fO == 0 {
		goto at
	}
b:
	fQ = m.G1
	if fQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 28
	cO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	t = cP
	bc = cQ
	bd = cR
	be = cS
	az = cV
	bf = cT
	w = cU
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = r
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = q
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g = c2
	goto o
p:
	c4 = m.G0
	aA = c4 - 48
	m.G0 = aA
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	if bg != 0 {
		P = bg
		aB = az
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = bh
	bi = 0
	O = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	if O == bi {
		P = bi
		aB = O
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = c6
	aB = O
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(P+84)))
	e = P
	Q = base.B2i32(c7 == 0)
	c = aA
	x = aB
	d = c5
	goto q
r:
	if Q != 0 {
		b9 = e
		ca = Q
		cb = x
		aY = d
		cc = w
		goto an
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+96))))
	R = base.B2i32(c9 != 1)
	goto s
t:
	if R != 0 {
		bk = R
		bl = x
		goto y
	}
	db = *(*int32)(unsafe.Add(a, _consts[54]))
	y = db
	goto u
v:
	m.StepsLeft = b - 1
	dd = Fn4904(m, y, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = e
		n = y
		o = x
		p = d
		q = w
		r = 0
		goto a
	}
	aC = dd
	goto w
z:
	bm = e + 92
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	S = bn & -3
	T = bn
	U = bm
	goto A
B:
	if S != 0 {
		bp = S
		bq = T
		goto H
	}
	di = *(*int32)(unsafe.Add(a, _consts[54]))
	V = di
	goto C
D:
	m.StepsLeft = b - 1
	dk = Fn4904(m, V, e)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dl = m.G1
	if dl == bo {
		l = e
		n = V
		o = T
		p = d
		q = U
		r = bo
		goto a
	}
	aD = dk
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(U))) = aD
	goto G
I:
	br = e + 96
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(do)
	bs = br
	goto J
K:
	bu = t + 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = W
	u = bu
	goto L
M:
	m.StepsLeft = b - 1
	dr = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = e
		n = aE
		o = W
		p = d
		q = u
		r = 2
		goto a
	}
	f = dr
	goto N
O:
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(du)
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	bw = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(d+40))) = f
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = aF + 20
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	if dv&bv != 0 {
		goto av
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dw
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(by+4)))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = dx
	aG = d + 60
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		goto ax
	}
	bz = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	X = aH
	aI = aG
	Y = aF
	goto P
av:
	by = bx
	goto aw
ax:
	bz = aH
	goto ay
Q:
	if X != 0 {
		b4 = X
		b5 = aI
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bA
	dz = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Z = bA
	aa = dz
	goto R
S:
	ab = 0
	dB = m.G1
	if dB == 2 {
		goto az
	}
	ac = Z
	ad = aa
	bB = ab
	bC = ab
	bD = ab
aA:
	dL = m.G1
	if dL == 2 {
		goto aB
	}
	A = ab
aC:
	dS = m.G1
	if dS == 0 {
		goto aD
	}
	ae = ad
	v = bB
	aK = bC
	aL = bD
aE:
	dX = m.G1
	bI = 0
	if base.B2i32(dX == bI)|base.B2i32(A == bI) != 0 {
		goto aF
	}
	aM = ae
aG:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto aH
	}
	af = base.B2i32(aM == 0)
aI:
	if af != 0 {
		goto aJ
	}
	bJ = 1
aK:
	if bJ != 0 {
		goto aL
	}
	bN = af
aM:
	ef = m.G1
	if ef != 0 {
		goto aN
	}
	bO = 10
aO:
	bP = bO
aP:
	eg = m.G1
	if eg == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eq = m.G1
	if eq == 1 {
		l = Z
		n = aa
		o = Y
		p = d
		q = u
		r = 3
		goto a
	}
	aO = bQ
	goto T
az:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	dH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = dG
	ad = dK
	bB = dH
	bC = dI
	bD = dJ
	goto aA
c:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = aj
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bQ = 0
	goto g
aB:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	A = dR
	goto aC
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if bE != 0 {
		goto aR
	}
	bF = 0
aS:
	bG = ad + 20
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if dU&1 == 0 {
		goto aT
	}
	aJ = bG
aU:
	bH = aJ + 4
	dW = *(*int32)(unsafe.Add(a, uint32(bH)))
	ae = dW
	v = bF
	aK = aJ
	aL = bH
	goto aE
aR:
	dT = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = dT
	goto aS
aT:
	dV = *(*int32)(unsafe.Add(a, uint32(bG)))
	aJ = dV
	goto aU
aF:
	m.StepsLeft = b - 1
	dY = Fn5036(m, v, ae)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		ai = ae
		aj = 0
		goto c
	}
	aM = dY
	goto aG
aH:
	af = aM
	goto aI
aJ:
	bJ = d0
	goto aK
aL:
	aN = af
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(A == 1) != 0 {
		goto aW
	}
	B = aN
aX:
	d5 = m.G1
	if base.B2i32(d5 == 0)&base.B2i32(B != 10) != 0 {
		bP = B
		goto aP
	}
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(A == 2) != 0 {
		goto aY
	}
	bL = B
aZ:
	d9 = m.G1
	if d9 == 0 {
		goto a0
	}
	ag = bL
a1:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(A == 3) != 0 {
		goto a2
	}
	ah = ag
a3:
	ee = m.G1
	if ah != 0 {
		goto a4
	}
	bM = 1
a5:
	if bM == 0 {
		aN = ah
		goto aV
	}
	bN = ah
	goto aM
aW:
	m.StepsLeft = b - 1
	d3 = Fn4910(m, v, aK)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d4 = m.G1
	if d4 == bK {
		ai = aN
		aj = bK
		goto c
	}
	B = d3
	goto aX
aY:
	m.StepsLeft = b - 1
	d7 = Fn4911(m, ac, v, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		ai = B
		aj = 2
		goto c
	}
	bL = d7
	goto aZ
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = ea
	goto a1
a2:
	m.StepsLeft = b - 1
	ec = Fn5036(m, v, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		ai = ag
		aj = 3
		goto c
	}
	ah = ec
	goto a3
a4:
	bM = ee
	goto a5
aN:
	bO = bN
	goto aO
aQ:
	bQ = bP
	goto g
U:
	if aO != 10 {
		goto b
	}
	bR = d + 60
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	es = base.B2i32(bS != 2)
	if bS != 2 {
		goto b
	}
	ak = bR
	bT = es
	goto V
X:
	ck = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ck
	al = c + 16
	goto Y
Z:
	bV = 0
	a2 = 0
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	am = al
	bW = bV
	cm = a2
	a3 = a2
	cn = a2
a7:
	eC = m.G1
	if eC == 2 {
		goto a8
	}
	aP = bV
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	aQ = am
	E = bW
	L = cm
	au = cn
bb:
	eM = m.G1
	bY = 0
	if base.B2i32(eM == bY)|base.B2i32(aP == bY) != 0 {
		goto bc
	}
	av = a3
bd:
	eO = m.G1
	if eO == 0 {
		goto be
	}
	a6 = L
	ct = au
bf:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aP == 1) != 0 {
		goto bg
	}
bh:
	eS = m.G1
	if eS == 0 {
		goto bi
	}
h:
	e2 = m.G1
	if e2 == 1 {
		l = ak
		n = al
		o = Y
		p = d
		q = u
		r = 4
		goto a
	}
	goto aa
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 32
	ez = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	eB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	f3 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	am = eA
	bW = eB
	cm = f1
	a3 = f3
	cn = f2
	goto a7
i:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = b0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cv
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	goto h
a8:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aP = eI
	goto a9
ba:
	eK = m.G0
	j = eK - 48
	m.G0 = j
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bX
	f4 = *(*int64)(unsafe.Add(a, uint32(am)))
	at = 0
	m.StepsLeft = b - 1
	Fn8140(m, j+16, f4, at, 1000000000, at)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.StepsLeft = b - 1
	Fn8140(m, j, f5, at, 1000, at)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int64)(unsafe.Add(a, uint32(j)))
	f7 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(bX+28)))
	aQ = eL
	E = j
	L = f7
	au = f6
	goto bb
bc:
	m.StepsLeft = b - 1
	f8 = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		cu = L
		cv = a3
		cw = au
		b0 = 0
		goto i
	}
	av = f8
	goto bd
be:
	a4 = L + au
	if uint64(a4) < uint64(L) {
		goto bj
	}
	co = a4
bk:
	cp = av + co
	a5 = -1
	if uint64(cp) < uint64(av) {
		goto bl
	}
	cq = cp
bm:
	f9 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if f9 != 0 {
		goto bn
	}
	cr = cq
bo:
	ga = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if ga != 0 {
		goto bp
	}
	cs = cr
bq:
	a6 = cs
	ct = a4
	goto bf
bj:
	co = -1
	goto bk
bl:
	cq = a5
	goto bm
bn:
	cr = a5
	goto bo
bp:
	cs = a5
	goto bq
bg:
	m.StepsLeft = b - 1
	eQ = Fn6359(m, aQ, a6, 2)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eR = m.G1
	if eR == bZ {
		cu = a6
		cv = av
		cw = ct
		b0 = bZ
		goto i
	}
	goto bh
bi:
	m.G0 = E + 48
	goto h
ab:
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b2 = base.B2i32(b1 == 2)
	if b1 == 2 {
		bU = b2
		goto W
	}
	b3 = b2
	goto ac
ae:
	b6 = d + 40
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	G = an + 12
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	b7 = an + 16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aR+4))) = b8
	*(*int32)(unsafe.Add(a, uint32(b8))) = aR
	*(*int32)(unsafe.Add(a, uint32(b7))) = G
	*(*int32)(unsafe.Add(a, uint32(G))) = G
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(an+21))))
	H = an
	ao = base.B2i32(e6 != 1)
	ap = b6
	aS = G
	aT = aR
	goto af
ag:
	if ao != 0 {
		aW = aS
		aX = aT
		goto d
	}
	aU = H + 8
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		aW = aU
		aX = aV
		goto d
	}
	aq = aU
	ar = aV
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4903(m, ar)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		l = H
		n = ao
		o = ap
		p = aq
		q = ar
		r = 5
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto al
am:
	m.StepsLeft = b - 1
	Fn2888(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto b
ao:
	cd = aY + 60
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fd != 0 {
		goto b
	}
	aZ = cd
	goto e
ap:
	cx = 100
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cx
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cy
	*(*int64)(unsafe.Add(a, uint32(c))) = cy
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cx
	goto aq
ar:
	ce = 0
	a7 = 0
	fg = m.G1
	if fg == 2 {
		goto br
	}
	as = c
	cf = ce
	cz = a7
	a8 = a7
	cA = a7
bs:
	fn = m.G1
	if fn == 2 {
		goto bt
	}
	a0 = ce
bu:
	fu = m.G1
	if fu == 0 {
		goto bv
	}
	a1 = as
	J = cf
	N = cz
	ax = cA
bw:
	fx = m.G1
	ch = 0
	if base.B2i32(fx == ch)|base.B2i32(a0 == ch) != 0 {
		goto bx
	}
	ay = a8
by:
	fz = m.G1
	if fz == 0 {
		goto bz
	}
	bb = N
	cG = ax
bA:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a0 == 1) != 0 {
		goto bB
	}
bC:
	fD = m.G1
	if fD == 0 {
		goto bD
	}
j:
	fN = m.G1
	if fN == 1 {
		l = aZ
		n = ca
		o = cb
		p = aY
		q = cc
		r = 6
		goto a
	}
	goto as
br:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	fm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gb = *(*int64)(unsafe.Add(a, uint32(I)+8))
	gc = *(*int64)(unsafe.Add(a, uint32(I)+16))
	gd = *(*int64)(unsafe.Add(a, uint32(I)+24))
	as = fl
	cf = fm
	cz = gb
	a8 = gd
	cA = gc
	goto bs
k:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = cj
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = cI
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 32
	goto j
bt:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	a0 = ft
	goto bu
bv:
	fv = m.G0
	k = fv - 48
	m.G0 = k
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = cg
	ge = *(*int64)(unsafe.Add(a, uint32(as)))
	aw = 0
	m.StepsLeft = b - 1
	Fn8140(m, k+16, ge, aw, 1000000000, aw)
	a = m.M
	b = m.StepsLeft
	gf = *(*int64)(unsafe.Add(a, uint32(as)+8))
	m.StepsLeft = b - 1
	Fn8140(m, k, gf, aw, 1000, aw)
	a = m.M
	b = m.StepsLeft
	gg = *(*int64)(unsafe.Add(a, uint32(k)))
	gh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	a1 = fw
	J = k
	N = gh
	ax = gg
	goto bw
bx:
	m.StepsLeft = b - 1
	gi = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		cH = N
		cI = a8
		cJ = ax
		cj = 0
		goto k
	}
	ay = gi
	goto by
bz:
	a9 = N + ax
	if uint64(a9) < uint64(N) {
		goto bE
	}
	cB = a9
bF:
	cC = ay + cB
	ba = -1
	if uint64(cC) < uint64(ay) {
		goto bG
	}
	cD = cC
bH:
	gj = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if gj != 0 {
		goto bI
	}
	cE = cD
bJ:
	gk = *(*int64)(unsafe.Add(a, uint32(J)+24))
	if gk != 0 {
		goto bK
	}
	cF = cE
bL:
	bb = cF
	cG = a9
	goto bA
bE:
	cB = -1
	goto bF
bG:
	cD = ba
	goto bH
bI:
	cE = ba
	goto bJ
bK:
	cF = ba
	goto bL
bB:
	m.StepsLeft = b - 1
	fB = Fn6359(m, a1, bb, 2)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fC = m.G1
	if fC == ci {
		cH = bb
		cI = ay
		cJ = cG
		cj = ci
		goto k
	}
	goto bC
bD:
	m.G0 = J + 48
	goto j
at:
	fP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fP == 0 {
		goto e
	}
	goto b
au:
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(t+8))) = uint8(fR)
	m.G0 = c + 48
	m.StepsLeft = b
	return 2
}
func Fn5025(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cG, cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, cQ, cR, c, ao int32
	var ba, ap, aq, v, h, cS, i, cT, cU, cV, cW, cX, cY, cZ, f, c0 int32
	var bb, ar, c1, c2, c3, c4, c5, L, c6, c7, c8, c9, as, at, N, bc int32
	var da, db, dc, dd, de, df, dg, bd, dh, di, z, au, av, dj, be, aw int32
	var dk, dl, bf, dm, dn, do, dp, dq, dr, ds, O, dt, du, dv, bg, dw int32
	var bh, dx, bi, bj, A, B, j, dy, bk, dz, ax, dA, dB, dC, dD, dE int32
	var P, dF, dG, dH, dI, ay, az, Q, bl, dJ, dK, dL, dM, dN, dO, dP int32
	var bm, dQ, dR, C, aA, aB, dS, bn, aC, dT, dU, bo, dV, dW, dX, dY int32
	var dZ, d0, d1, R, d2, d3, d4, bp, bq, d5, br, d6, S, d7, d8, bs int32
	var bt, bu, d9, aD, bv, bw, ea, T, aE, eb, bx, ec, ed, ee, ef, eg int32
	var eh, ei, w, ej, ek, el, em, en, eo, ep, by, eq, er, bz, U, es int32
	var bA, et, eu, bB, bC, aF, ev, bD, ew, ex, ey, ez, eA, eB, bE, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, bF, eL, bG, bH, eM, aG, eN, eO int32
	var bI, V, D, E, eP, aH, aI, eQ, eR, eS, bJ, bK, aJ, eT, bL, W int32
	var d, eU, bM, aK, X, eV, bN, g, bO, bP, bQ, bR, eW, aL, bS, aM int32
	var aN, eX, x, F, Y, aO, aP, eY, aQ, Z, bT, aR, aa, ab, eZ, e0 int32
	var e1, ac, ad, ae, e2, bU, bV, bW, bX, bY, bZ, b0, e3, b1, b2, G int32
	var af, ag, e4, e5, b3, b4, H, I, b5, b6, e6, aS, e7, e8, e9, fa int32
	var fb, ah, fc, fd, fe, ff, aT, aU, ai, b7, fg, fh, fi, fj, fk, fl int32
	var fm, b8, fn, fo, J, aV, aW, fp, b9, aX, fq, fr, ca, fs, ft, fu int32
	var fv, fw, fx, fy, aj, fz, fA, fB, cb, fC, cc, fD, ak, fE, fF, cd int32
	var ce, fG, cf, fH, fI, cg, ch, fJ, fK, aY, al, fL, fM, e, fN, aZ int32
	var fO, fP, fQ, fR, fS, fT, fU, ci, fV, fW, fX, fY, fZ, f0, f1, a0 int32
	var f2, cj, am, ck, f3, a1, cl, a2, f4, cm, y, cn, f5, a3, co, f6 int32
	var f7, K, cp, cq, cr, f8, cs, a4, f9, ct, cu, ga, gb, a5, gc, cv int32
	var gd, ge, cw, cx, gf, gg, gh, gi, gj, cy, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, a6, gu, gv, gw, gx, a7, gy, a8, cz, an, cA, gz, cB int32
	var cC, gA, gB, gC, cD, gD, a9, cE, gE, gF, k, l, n, o, p, q int32
	var r, gG, gH, gI, gJ, gK, gL, u, gM, gN, gO int32
	var cF int64
	s = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	c = l0
	ao = s
	ba = s
	ap = s
	aq = s
	v = s
	h = s
n:
	cS = m.G1
	if cS != 0 {
		goto o
	}
	i = c + 36
p:
	cT = m.G1
	if cT == 2 {
		goto q
	}
	f = s
r:
	c0 = m.G1
	bb = 0
	if base.B2i32(c0 == bb)|base.B2i32(f == bb) != 0 {
		goto s
	}
	bh = ao
t:
	dx = m.G1
	if dx == 0 {
		goto u
	}
	A = bh
	B = ap
	j = aq
v:
	dy = m.G1
	if B != 0 {
		goto w
	}
	bk = 1
x:
	if bk != 0 {
		goto y
	}
	bt = A
	bu = B
z:
	d9 = m.G1
	if d9 == 0 {
		goto A
	}
	T = bt
	aE = bu
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	eI = m.G1
	if eI == 0 {
		goto E
	}
	V = T
	D = i
	E = aE
F:
	eP = m.G1
	if eP == 0 {
		goto G
	}
	aI = V
H:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
J:
	eS = m.G1
	if eS == 0 {
		goto K
	}
	bK = aI
L:
	aJ = bK
b:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	W = aJ
	d = v
N:
	eU = m.G1
	if eU == 0 {
		goto O
	}
	aK = W
	X = D
P:
	eV = m.G1
	if X != 0 {
		goto Q
	}
	bN = 1
R:
	if bN != 0 {
		goto S
	}
	bW = aK
	bX = X
	bY = E
	bZ = j
	b0 = h
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
V:
	b1 = bW
	b2 = bX
	G = bY
	af = bZ
	ag = b0
W:
	e4 = m.G1
	e5 = m.G1
	if e5 != 0 {
		goto X
	}
	b3 = c + 84
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	H = b4
	I = b3
	b5 = base.B2i32(b4 == 0)
Y:
	if b5 != 0 {
		goto Z
	}
	b6 = 1
aa:
	if b6 != 0 {
		goto ab
	}
	ce = H
ac:
	fG = m.G1
	if fG == 0 {
		goto ad
	}
	aY = ce
	al = I
ae:
	fL = m.G1
	if fL == 0 {
		goto af
	}
	e = aY
ag:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	gr = m.G1
	if gr == 0 {
		goto aj
	}
	a6 = e
ak:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	gw = m.G1
	if gw == 0 {
		goto c
	}
an:
	gx = m.G1
	if gx == 0 {
		goto ao
	}
c:
	gC = m.G1
	if gC == 0 {
		goto ap
	}
aq:
	m.StepsLeft = b
	return
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 28
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cL
	ao = cR
	ba = cM
	ap = cN
	aq = cO
	v = cP
	h = cQ
	goto n
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = r
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 28
	m.StepsLeft = b
	return
o:
	i = ba
	goto p
q:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	f = cZ
	goto r
s:
	ar = 0
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	as = i
	at = 3002
	N = ar
	bc = ar
as:
	da = m.G1
	if da == 2 {
		goto at
	}
	bd = ar
au:
	dh = m.G1
	if dh == 0 {
		goto av
	}
	au = at
	av = bc
aw:
	dj = m.G1
	be = 0
	if base.B2i32(dj == be)|base.B2i32(bd == be) != 0 {
		goto ax
	}
	bf = N
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dw = m.G1
	if dw == 1 {
		k = ao
		l = i
		n = ap
		o = aq
		p = v
		q = h
		r = 0
		goto a
	}
	bh = bg
	goto t
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	as = c6
	at = c7
	N = c8
	bc = c9
	goto as
aA:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aw
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 16
	bg = 0
	goto d
at:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bd = dg
	goto au
av:
	di = m.G0
	z = di - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	au = z + 8
	av = z
	goto aw
ax:
	aw = 0
	m.StepsLeft = b - 1
	dk = Fn5753(m, as, 3410, aw, au, aw)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aA
	}
	bf = dk
	goto ay
az:
	m.G0 = av + 16
	bg = bf
	goto d
u:
	bi = c + 288
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = bi
	B = base.B2i32(bj == 0)
	j = bj
	goto v
w:
	bk = dy
	goto x
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	br = B
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	bs = A
aE:
	bt = bs
	bu = br
	goto z
aB:
	ax = 0
	dA = m.G1
	if dA == 2 {
		goto aF
	}
	ay = j
	az = 3001
	Q = ax
	bl = ax
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bm = ax
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	aA = az
	aB = bl
aK:
	dS = m.G1
	bn = 0
	if base.B2i32(dS == bn)|base.B2i32(bm == bn) != 0 {
		goto aL
	}
	bo = Q
aM:
	dV = m.G1
	if dV == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bq = 1
	d5 = m.G1
	if d5 == bq {
		k = A
		l = i
		n = B
		o = j
		p = v
		q = h
		r = bq
		goto a
	}
	br = bp
	goto aC
aF:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ay = dF
	az = dG
	Q = dH
	bl = dI
	goto aG
aO:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = aC
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ay
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bp = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bm = dP
	goto aI
aJ:
	dR = m.G0
	C = dR - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = az
	aA = C + 8
	aB = C
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	dT = Fn5753(m, ay, 3410, aC, aA, aC)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aO
	}
	bo = dT
	goto aM
aN:
	m.G0 = aB + 16
	bp = bo
	goto e
aD:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	d7 = *(*int32)(unsafe.Add(a, uint32(S+20)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if !(5 <= uint32(d8)) {
	}
	m.StepsLeft = b - 1
	Fn2888(m, d7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, S)
	a = m.M
	b = m.StepsLeft
	bs = S
	goto aE
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c+292)))
	bv = 0
	bw = base.B2i32(aD == bv)
	if bw == bv {
		goto aP
	}
aQ:
	T = c + 16
	aE = bw
	goto B
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	m.StepsLeft = b - 1
	Fn2816(m, ea)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2816(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aQ
C:
	bx = 0
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	w = T
aS:
	ej = m.G1
	if ej == 2 {
		goto aT
	}
	by = bx
aU:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if bz != 0 {
		goto aW
	}
aX:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(w+16))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bB = eu
aY:
	if bB != 0 {
		goto aZ
	}
	bC = 1
a0:
	aF = 0
	ev = m.G1
	if base.B2i32(ev == aF)|base.B2i32(by == aF) != 0 {
		goto a1
	}
	bD = aF
a2:
	if bD != 0 {
		goto a3
	}
f:
	eH = m.G1
	if eH == 1 {
		k = T
		l = i
		n = aE
		o = j
		p = v
		q = h
		r = 2
		goto a
	}
	goto D
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	w = ei
	goto aS
a4:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + bE
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = w
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bE
	goto f
aT:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	by = ep
	goto aU
aV:
	bB = bx
	goto aY
aW:
	U = bz
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = es | 2
	bA = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if bA != 0 {
		U = bA
		goto a5
	}
	goto aX
aZ:
	bC = eq
	goto a0
a1:
	bD = bC
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn7367(m, w)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto a4
	}
	goto f
E:
	eJ = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if !(5 <= uint32(eK)) {
	}
	m.StepsLeft = b - 1
	Fn2888(m, eJ)
	a = m.M
	b = m.StepsLeft
	bF = c + 324
	eL = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = 0
	bH = base.B2i32(eL == bG)
	if bH == bG {
		goto a6
	}
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(c+328)))
	V = base.B2i32(bI == 0)
	D = bI
	E = bH
	goto F
a6:
	eM = m.G0
	aG = eM - 16
	m.G0 = aG
	eN = *(*int32)(unsafe.Add(a, _consts[36]))
	if eN == 0 {
		goto a8
	}
a9:
	m.G0 = aG + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	goto a7
a8:
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eO
	goto a9
G:
	if V != 0 {
		aJ = V
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if aH != 0 {
		aJ = aH
		goto b
	}
	aI = aH
	goto H
I:
	m.StepsLeft = b - 1
	Fn2836(m, D)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		k = aI
		l = D
		n = E
		o = j
		p = v
		q = h
		r = 3
		goto a
	}
	goto J
K:
	bJ = c + 328
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = bJ
	goto L
M:
	bL = *(*int32)(unsafe.Add(a, uint32(c+68)))
	W = base.B2i32(bL == 0)
	d = bL
	goto N
O:
	if W != 0 {
		b1 = W
		b2 = D
		G = E
		af = j
		ag = h
		goto W
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = bM
	X = base.B2i32(d == bM)
	goto P
Q:
	bN = eV
	goto R
S:
	g = aK
	bO = X
	bP = E
	bQ = j
	bR = h
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = m.G1
	if eW == 0 {
		goto bb
	}
	x = g
	F = bO
	Y = bP
	aO = bQ
	aP = bR
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	aR = Y
	aa = aO
	ab = aP
be:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(f == 4) != 0 {
		goto bf
	}
bg:
	e1 = m.G1
	if e1 == 0 {
		goto bh
	}
bi:
	ac = aR
	ad = aa
	ae = ab
g:
	e2 = m.G1
	if e2 == 0 {
		goto bj
	}
	bV = F
bk:
	bW = x
	bX = bV
	bY = ac
	bZ = ad
	b0 = ae
	goto T
bb:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	bS = 4
	aM = g + bS
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+bS))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	x = aL
	F = g
	Y = base.B2i32(eX != 1)
	aO = aM
	aP = aN
	goto bc
bd:
	if Y != 0 {
		ac = Y
		ad = aO
		ae = aP
		goto g
	}
	aQ = F - 4
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bT = base.B2i32(Z == 0)
	if Z == 0 {
		ac = bT
		ad = aQ
		ae = Z
		goto g
	}
	aR = bT
	aa = aQ
	ab = Z
	goto be
bf:
	m.StepsLeft = b - 1
	Fn4903(m, ab)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		k = x
		l = F
		n = aR
		o = aa
		p = d
		q = ab
		r = 4
		goto a
	}
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn2888(m, F-12)
	a = m.M
	b = m.StepsLeft
	bU = base.B2i32(x != d)
	if x != d {
		g = x
		bO = bU
		bP = ac
		bQ = ad
		bR = ae
		goto ba
	}
	bV = bU
	goto bk
U:
	m.StepsLeft = b - 1
	Fn2888(m, d)
	a = m.M
	b = m.StepsLeft
	goto V
X:
	H = b1
	I = b2
	b5 = G
	goto Y
Z:
	b6 = e4
	goto aa
ab:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 5) != 0 {
		goto bl
	}
	cc = H
bm:
	fD = m.G1
	if fD == 0 {
		goto bn
	}
	cd = cc
bo:
	ce = cd
	goto ac
bl:
	aS = 0
	e7 = m.G1
	if e7 == 2 {
		goto bp
	}
	aT = H
	aU = 3003
	ai = aS
	b7 = aS
bq:
	fg = m.G1
	if fg == 2 {
		goto br
	}
	b8 = aS
bs:
	fn = m.G1
	if fn == 0 {
		goto bt
	}
	aV = aU
	aW = b7
bu:
	fp = m.G1
	b9 = 0
	if base.B2i32(fp == b9)|base.B2i32(b8 == b9) != 0 {
		goto bv
	}
	ca = ai
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fC = m.G1
	if fC == 1 {
		k = H
		l = I
		n = G
		o = af
		p = d
		q = ag
		r = 5
		goto a
	}
	cc = cb
	goto bm
bp:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	fd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aT = fc
	aU = fd
	ai = fe
	b7 = ff
	goto bq
by:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = aX
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aW
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	cb = 0
	goto h
br:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	b8 = fm
	goto bs
bt:
	fo = m.G0
	J = fo - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aU
	aV = J + 8
	aW = J
	goto bu
bv:
	aX = 0
	m.StepsLeft = b - 1
	fq = Fn5753(m, aT, 3410, aX, aV, aX)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto by
	}
	ca = fq
	goto bw
bx:
	m.G0 = aW + 16
	cb = ca
	goto h
bn:
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	fE = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if !(5 <= uint32(fF)) {
	}
	m.StepsLeft = b - 1
	Fn2888(m, fE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	cd = ak
	goto bo
ad:
	cf = c + 276
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if fH == 1 {
		goto bz
	}
bA:
	fJ = *(*int32)(unsafe.Add(a, _consts[42]))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	aY = fK
	al = fJ
	goto ae
bz:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(fI)
	cg = *(*int32)(unsafe.Add(a, uint32(c+272)))
	ch = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	*(*int32)(unsafe.Add(a, uint32(ch+4))) = cg
	goto bA
af:
	if aY != 0 {
		goto an
	}
	fM = *(*int32)(unsafe.Add(a, uint32(al+32)))
	e = fM
	goto ag
ah:
	aZ = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	ci = aZ
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	a0 = aZ
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	am = ci
	ck = aZ
bG:
	f3 = m.G1
	if f3 == 0 {
		goto bH
	}
	a4 = am
bI:
	f9 = m.G1
	ct = 0
	if base.B2i32(f9 == ct)|base.B2i32(a0 == ct) != 0 {
		goto bJ
	}
bK:
	gb = m.G1
	if gb == 0 {
		goto bL
	}
	a5 = a4
bM:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(a0 == 1) != 0 {
		goto bN
	}
bO:
	ge = m.G1
	if ge == 0 {
		goto bP
	}
i:
	gq = m.G1
	if gq == 1 {
		k = e
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 6
		goto a
	}
	goto ai
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ci = fU
	goto bC
j:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = cx
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + cy
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cw
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + cy
	goto i
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	a0 = f1
	goto bE
bF:
	cj = *(*int32)(unsafe.Add(a, uint32(c+132)))
	am = cj
	ck = base.B2i32(cj == 0)
	goto bG
bH:
	if ck == 0 {
		goto bQ
	}
bR:
	goto i
bS:
	a4 = y
	goto bI
bQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(e+136)))
	cl = *(*int32)(unsafe.Add(a, uint32(e+132)))
	a2 = cl + am
	if uint32(a2) <= uint32(a1) {
		goto bT
	}
	if a1 != 0 {
		goto bU
	}
	cm = 64
bV:
	y = cm
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < uint32(a2) {
		y = y << 1
		goto bW
	}
	cn = e + 128
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.StepsLeft = b - 1
	a3 = Fn8130(m, f5, y<<2)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = y
	*(*int32)(unsafe.Add(a, uint32(cn))) = a3
	co = 132
	f6 = *(*int32)(unsafe.Add(a, uint32(c+co)))
	f7 = *(*int32)(unsafe.Add(a, uint32(e+co)))
	K = f6
	cp = a3
	cq = f7
bX:
	if 1073741824 <= uint32(K) {
		a5 = K
		goto bM
	}
	if K == 0 {
		goto k
	}
	cr = K << 2
	if cr == 0 {
		goto k
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, cq<<2+cp, f8, cr)
k:
	cs = 132
	*(*int32)(unsafe.Add(a, uint32(e+cs))) = a2
	*(*int32)(unsafe.Add(a, uint32(c+cs))) = 0
	goto bR
bT:
	f4 = *(*int32)(unsafe.Add(a, uint32(e+128)))
	K = am
	cp = f4
	cq = cl
	goto bX
bU:
	cm = a1
	goto bV
bJ:
	cu = 0
	m.StepsLeft = b - 1
	Fn2289(m, 16778654, cu)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		cw = a4
		cx = cu
		goto j
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.StepsLeft = b - 1
	Fn2821(m, 4, a5)
	a = m.M
	b = m.StepsLeft
	cv = 1
	gd = m.G1
	if gd == cv {
		cw = a5
		cx = cv
		goto j
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	gs = *(*int32)(unsafe.Add(a, _consts[42]))
	gt = *(*int32)(unsafe.Add(a, uint32(gs+32)))
	a6 = gt
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4899(m, a6, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		k = a6
		l = al
		n = G
		o = af
		p = d
		q = ag
		r = 7
		goto a
	}
	goto am
ao:
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(c+152))))
	if gy == 1 {
		goto bY
	}
bZ:
	goto c
bY:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+600)))
	if a8 == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a7+596)))
	an = cz
	cA = a8
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an)))
	if c != gz {
		goto b1
	}
	cC = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(a7+600))) = cC
	gA = *(*int32)(unsafe.Add(a, uint32(cz+cC<<2)))
	*(*int32)(unsafe.Add(a, uint32(an))) = gA
l:
	gB = 0
	*(*uint8)(unsafe.Add(a, uint32(c+152))) = uint8(gB)
	goto bZ
b1:
	cB = cA - 1
	if cB != 0 {
		an = an + 4
		cA = cB
		goto b0
	}
	goto l
ap:
	cD = c + 128
	gD = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.StepsLeft = b - 1
	Fn8128(m, gD)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c+136))) = a9
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(cD))) = cF
	cE = c + 140
	gE = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.StepsLeft = b - 1
	Fn8128(m, gE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+148))) = a9
	*(*int64)(unsafe.Add(a, uint32(cE))) = cF
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c+321))))
	if gF == a9 {
		goto b2
	}
b3:
	goto aq
b2:
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	goto b3
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, by, bz, bA, bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, x, c, v, A, ac, ad, ae, G, af, ag, H, bO, bP, bQ int32
	var bR, bS, bT, bU, h, bV, aD, aE, bW, bX, bY, bZ, b0, aF, b1, b2 int32
	var I, aG, b3, ah, b4, b5, b6, b7, b8, b9, ca, cb, aH, cc, cd, ai int32
	var ce, aI, cf, cg, aj, ch, ci, cj, ck, cl, cm, aJ, cn, co, cp, aK int32
	var cq, d, cr, J, ak, cs, K, ct, aL, L, B, al, cu, aM, cv, N int32
	var cw, cx, cy, cz, cA, O, cB, cC, cD, cE, i, aN, aO, am, cF, cG int32
	var cH, cI, cJ, cK, cL, an, cM, cN, aP, aQ, P, ao, cO, aR, ap, cP int32
	var aS, cQ, cR, aq, cS, aT, cT, cU, cV, cW, aU, Q, ar, as, cX, cY int32
	var aV, cZ, at, c0, c1, aW, aX, aY, aZ, c2, c3, c4, c5, c6, c7, R int32
	var c8, c9, da, a0, a1, db, a2, C, dc, dd, S, T, g, de, a3, df int32
	var dg, dh, a4, j, k, l, di, dj, dk, U, dl, a5, dm, a6, dn, do int32
	var dp, dq, dr, a7, ds, dt, V, a8, du, au, dv, dw, dx, dy, dz, dA int32
	var dB, dC, a9, dD, dE, av, dF, ba, dG, dH, aw, dI, dJ, dK, dL, dM int32
	var dN, bb, dO, dP, dQ, bc, dR, y, dS, dT, bd, be, dU, bf, dV, dW int32
	var dX, dY, dZ, bg, d0, d1, D, bh, d2, d3, d4, d5, d6, d7, d8, bi int32
	var d9, ea, ax, eb, bj, ec, ed, bk, ee, ef, eg, eh, ei, ej, ek, bl int32
	var el, em, en, bm, eo, W, ep, eq, er, es, et, eu, bn, ev, ew, E int32
	var F, ex, ey, ez, eA, eB, eC, eD, ay, eE, bo, eF, bp, bq, eG, eH int32
	var az, eI, X, eJ, eK, aA, eL, eM, br, eN, bs, eO, bt, bu, bv, eP int32
	var eQ, eR, eS, eT, eU, bw, eV, eW, eX, aB, eY, bx, Y, eZ, Z, e0 int32
	var e1, e2, z, e3, aa, aC, e4, e5, ab, e6, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	w = 0
	by = m.G1
	if by == 2 {
		goto m
	}
	x = l0
	c = l1
	v = l2
	A = l3
	ac = l4
	ad = l5
	ae = w
	G = w
	af = w
	ag = w
	H = w
n:
	bO = m.G1
	if bO == 2 {
		goto o
	}
	h = w
p:
	bV = m.G1
	aD = 0
	if base.B2i32(bV == aD)|base.B2i32(h == aD) != 0 {
		goto q
	}
	d = ag
r:
	cr = m.G1
	if cr == 0 {
		goto s
	}
	J = ae
	ak = af
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	L = J
	B = G
	al = ak
v:
	cu = m.G1
	if B != 0 {
		goto w
	}
	aM = 1
x:
	if aM != 0 {
		goto y
	}
	C = B
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	S = L
	T = C
	g = al
b:
	de = m.G1
	if de == 0 {
		goto B
	}
	j = S
	k = T
	l = H
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	U = v
E:
	dl = m.G1
	if U != 0 {
		goto F
	}
	a5 = 1
G:
	if a5 == 0 {
		ab = k
		goto c
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	y = U
I:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto J
	}
	bd = base.B2i32(y == d)
K:
	if bd != 0 {
		goto L
	}
	be = 1
M:
	if be != 0 {
		goto N
	}
	Y = c
O:
	eZ = m.G1
	if eZ != 0 {
		goto P
	}
	Z = x + 12
Q:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 6) != 0 {
		goto R
	}
	z = Y
S:
	e3 = m.G1
	if e3 == 0 {
		goto T
	}
	aC = k
U:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 7) != 0 {
		goto V
	}
W:
	ab = aC
c:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 44
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = bD
	c = bN
	v = bE
	A = bF
	ac = bG
	ad = bH
	ae = bI
	G = bJ
	af = bK
	ag = bL
	H = bM
	goto n
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 44
	m.StepsLeft = b
	return 0
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	h = bU
	goto p
q:
	aE = 0
	bW = m.G1
	if bW == 2 {
		goto Y
	}
	I = c
	aG = aE
Z:
	b3 = m.G1
	if b3 != 0 {
		goto aa
	}
	ah = 0
ab:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto ac
	}
	aH = aE
ad:
	if base.B2i32(b4 == 0)|base.B2i32(aH == 0) != 0 {
		goto ae
	}
	ai = I
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cq = m.G1
	if cq == 1 {
		n = c
		o = v
		p = ae
		q = G
		r = af
		s = ag
		t = H
		u = 0
		goto a
	}
	d = aK
	goto r
ah:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ah
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 8
	aK = 0
	goto e
Y:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	I = b1
	aG = b2
	goto Z
aa:
	ah = aG
	goto ab
ac:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aH = cb
	goto ad
ae:
	m.StepsLeft = b - 1
	cc = Fn1843(m, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ah
	}
	ai = cc
	goto af
ag:
	if ai < 0 {
		aj = ah
		goto f
	}
	aI = ai & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[55]))
	if cf <= aI {
		aj = 0
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[56])))
	aj = cg
f:
	aK = aj
	goto e
s:
	J = base.B2i32(v&32 == 0)
	ak = d
	goto t
u:
	if J != 0 {
		S = J
		T = G
		g = ak
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	ct = base.B2i32(d == K)
	if d == K {
		S = K
		T = ct
		g = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	L = K
	B = aL & 3145728
	al = aL
	goto v
w:
	aM = cu
	goto x
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto ai
	}
	a2 = B
aj:
	C = a2
	goto z
ai:
	N = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	i = c
	aN = N
	aO = N
	am = N
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	an = N
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	P = aN
	ao = aO
ap:
	cO = m.G1
	if P != 0 {
		goto aq
	}
	aR = 1
ar:
	ap = 0
	cP = m.G1
	if base.B2i32(cP == ap)|base.B2i32(an == ap) != 0 {
		goto as
	}
	aS = ap
at:
	if aS != 0 {
		goto au
	}
	aq = ao
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	Q = P
	ar = aq
	as = am
ax:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	at = Q
az:
	c0 = m.G1
	if c0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	db = m.G1
	if db == a1 {
		n = c
		o = v
		p = L
		q = B
		r = al
		s = d
		t = H
		u = a1
		goto a
	}
	a2 = a0
	goto aj
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(O)))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	i = cB
	aN = cE
	aO = cC
	am = cD
	goto al
h:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aZ
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aY
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a0 = 0
	goto g
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	an = cL
	goto an
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = 127
	aQ = int32(uint32(cN)>>22) & aP
	P = base.B2i32(aQ != aP)
	ao = aQ
	goto ap
aq:
	aR = cO
	goto ar
as:
	aS = aR
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn1843(m, i)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aW = P
		aX = ao
		aY = am
		aZ = 0
		goto h
	}
	aq = cQ
	goto av
aw:
	aT = i + 16
	m.StepsLeft = b - 1
	cT = Fn1850(m, aq)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cV&32 != 0 {
		goto aB
	}
	aU = aT
aC:
	Q = aU
	ar = cT
	as = cU
	goto ax
aB:
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cW
	goto aC
ay:
	m.StepsLeft = b - 1
	cY = Fn5814(m, Q, as, ar)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cZ = m.G1
	if cZ == aV {
		aW = Q
		aX = ar
		aY = as
		aZ = aV
		goto h
	}
	at = cY
	goto az
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c1&-3145729 | at
	a0 = at
	goto g
A:
	dd = base.B2i32(C == 1048576)
	if C == 1048576 {
		S = dd
		T = C
		g = L
		goto b
	}
	base.MemoryCopy(m, A, int32(16786546), int32(70))
	m.StepsLeft = b
	return -1
B:
	a3 = c + 16
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dg&32 != 0 {
		goto aD
	}
	a4 = a3
aE:
	j = a4
	k = -1
	l = df
	goto C
aD:
	dh = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = dh
	goto aE
D:
	m.StepsLeft = b - 1
	dj = Fn5247(m, x, j, l, g, v, A, ac, ad)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		n = c
		o = v
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 2
		goto a
	}
	U = dj
	goto E
F:
	a5 = dl
	goto G
H:
	a6 = 0
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	V = x
	a8 = a6
aG:
	du = m.G1
	if du != 0 {
		goto aH
	}
	au = 0
aI:
	dv = m.G1
	dw = m.G1
	if dw == 2 {
		goto aJ
	}
	a9 = a6
aK:
	if base.B2i32(dv == 0)|base.B2i32(a9 == 0) != 0 {
		goto aL
	}
	av = V
aM:
	dF = m.G1
	if dF == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		n = c
		o = U
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 3
		goto a
	}
	y = bc
	goto I
aO:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = V
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = au
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bc = 0
	goto i
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a7)))
	dt = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	V = ds
	a8 = dt
	goto aG
aH:
	au = a8
	goto aI
aJ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = dC
	goto aK
aL:
	m.StepsLeft = b - 1
	dD = Fn1843(m, V)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aO
	}
	av = dD
	goto aM
aN:
	if av < 0 {
		aw = au
		goto j
	}
	ba = av & 16777215
	dG = *(*int32)(unsafe.Add(a, _consts[55]))
	if dG <= ba {
		aw = 0
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[56])))
	aw = dH
j:
	bc = aw
	goto i
J:
	bd = A
	goto K
L:
	be = dS
	goto M
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 4) != 0 {
		goto aP
	}
	W = c
aQ:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bx = W
aS:
	Y = bx
	goto O
aP:
	bf = 0
	dV = m.G1
	if dV == 2 {
		goto aT
	}
	D = c
	bh = bf
aU:
	d2 = m.G1
	if d2 == 2 {
		goto aV
	}
	bi = bf
aW:
	d9 = m.G1
	if d9 == 0 {
		goto aX
	}
	ax = bh
aY:
	eb = m.G1
	bj = 0
	if base.B2i32(eb == bj)|base.B2i32(bi == bj) != 0 {
		goto aZ
	}
	bk = D
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		n = c
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 4
		goto a
	}
	W = bm
	goto aQ
aT:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 8
	dZ = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	D = d0
	bh = d1
	goto aU
a2:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = D
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	bm = 0
	goto k
aV:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bi = d8
	goto aW
aX:
	m.StepsLeft = b - 1
	ea = Fn4331(m, D)
	a = m.M
	b = m.StepsLeft
	ax = ea
	goto aY
aZ:
	m.StepsLeft = b - 1
	ec = Fn5831(m, ax, D)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto a2
	}
	bk = ec
	goto a0
a1:
	bm = bk
	goto k
aR:
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	E = W
	F = y
a4:
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	ay = 0
a6:
	eE = m.G1
	if F != 0 {
		goto a7
	}
	bo = 1
a8:
	if bo != 0 {
		goto a9
	}
	X = E
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	aA = F
bc:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ay == 1) != 0 {
		goto bd
	}
	bs = X
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = m.G1
	if eY == 1 {
		n = W
		o = y
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 5
		goto a
	}
	bx = aB
	goto aS
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(bn)))
	ew = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	E = ev
	F = ew
	goto a4
l:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bv
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bt
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	aB = 0
	goto d
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ay = eD
	goto a6
a7:
	bo = eE
	goto a8
a9:
	eF = m.G1
	bp = 0
	if base.B2i32(eF == bp)|base.B2i32(ay == bp) != 0 {
		goto bg
	}
	az = E
bh:
	eI = m.G1
	if eI == 0 {
		goto bi
	}
	X = az
	goto ba
bg:
	bq = 0
	m.StepsLeft = b - 1
	eG = Fn1872(m, E, bq)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bt = E
		bu = F
		bv = bq
		goto l
	}
	az = eG
	goto bh
bi:
	aB = az
	goto d
bb:
	eK = *(*int32)(unsafe.Add(a, uint32(F+68)))
	aA = eK & 16777215
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn1872(m, X, aA)
	a = m.M
	b = m.StepsLeft
	br = 1
	eN = m.G1
	if eN == br {
		bt = X
		bu = aA
		bv = br
		goto l
	}
	bs = eM
	goto be
bf:
	aB = bs
	goto d
P:
	Z = y
	goto Q
R:
	m.StepsLeft = b - 1
	e1 = Fn5800(m, Y)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		n = Y
		o = Z
		p = j
		q = k
		r = g
		s = d
		t = l
		u = 6
		goto a
	}
	z = e1
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = z
	aa = 0
	if z == aa {
		ab = aa
		goto c
	}
	if z&3 != 0 {
		ab = aa
		goto c
	}
	aC = aa
	goto U
V:
	m.StepsLeft = b - 1
	Fn2743(m, x, z)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		n = z
		o = Z
		p = j
		q = aC
		r = g
		s = d
		t = l
		u = 7
		goto a
	}
	goto W
X:
	m.StepsLeft = b
	return ab
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, bG, bH, bI, bJ, bK, H, bL, bM, bN, bO, bP, u, w, c, a6 int32
	var Q, bQ, bR, bS, bT, bU, bV, bW, k, bX, bY, I, bZ, b0, x, R int32
	var b1, au, av, a7, a8, a9, S, T, D, b2, E, y, J, aw, z, b3 int32
	var ba, ax, b4, ay, b5, az, bb, b6, bc, b7, U, V, aA, aB, W, b8 int32
	var bd, b9, ca, cb, cc, cd, aC, ce, cf, cg, X, aD, Y, ch, ci, cj int32
	var ck, cl, cm, cn, aE, co, be, cp, cq, Z, cr, bf, cs, ct, bg, bh int32
	var cu, cv, cw, cx, cy, cz, aF, cA, cB, cC, bi, cD, aG, cE, aH, aI int32
	var d, A, B, cF, cG, bj, cH, f, cI, aa, cJ, F, cK, K, cL, bk int32
	var aJ, cM, ab, bl, cN, bm, aK, bn, cO, bo, cP, ac, aL, ad, aM, ae int32
	var cQ, cR, cS, cT, cU, cV, aN, cW, cX, cY, af, aO, ag, cZ, c0, c1 int32
	var c2, c3, c4, c5, aP, c6, bp, c7, c8, ah, c9, bq, da, db, br, bs int32
	var dc, dd, de, df, dg, dh, aQ, di, dj, dk, bt, dl, aR, dm, aS, aT int32
	var ai, aj, aU, dn, do, dp, aV, dq, C, bu, l, G, L, dr, ak, ds int32
	var dt, du, dv, bv, v, dw, al, dx, dy, dz, dA, bw, n, dB, aW, N int32
	var aX, aY, aZ, dC, bx, am, an, a0, dD, dE, dF, by, e, g, h, i int32
	var j, dG, bz, a1, a2, a3, a4, dH, dI, ao, dJ, dK, dL, O, ap, aq int32
	var ar, as, dM, bA, dN, dO, bB, bC, bD, bE, bF, dP, dQ, a5, dR, dS int32
	var dT, o, p, q, r, s, t, dU, dV, dW, dX, dY, dZ, P, d0, d1 int32
	var d2 int32
	at = 0
	bG = m.G1
	if bG == 2 {
		goto h
	}
	u = l0
	w = l1
	c = l2
	a6 = at
	Q = at
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	k = at
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	I = a6
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	x = I
	R = Q
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	S = u
	T = w
	D = R
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	U = S
	V = T
	aA = c
	aB = x
	W = D
s:
	b8 = m.G1
	bd = 0
	if base.B2i32(b8 == bd)|base.B2i32(k == bd) != 0 {
		goto t
	}
	aG = U
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	aH = aG
	aI = V
	d = aA
	A = aB
	B = W
w:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	f = aI
y:
	cI = m.G1
	if cI != 0 {
		goto z
	}
	aa = base.B2i32(f < 0)
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	ac = aa
	aL = f
	ad = d
	aM = A
	ae = B
C:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aR = ac
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	aS = aR
	aT = aL
	ai = ad
	aj = aM
	aU = ae
G:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	aV = aS
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
	C = aV
	bu = aT
	l = ai
	G = aj
	L = aU
K:
	dr = m.G1
	if dr != 0 {
		goto L
	}
	ak = base.B2i32(G&1 == 0)
M:
	ds = m.G1
	if ak|ds != 0 {
		goto N
	}
	v = G >> 1
O:
	dw = m.G1
	if dw != 0 {
		goto P
	}
	al = base.B2i32(C&1 == 0)
Q:
	dx = m.G1
	if al|dx != 0 {
		goto R
	}
	n = C >> 1
S:
	dB = m.G1
	if dB == 0 {
		goto T
	}
	am = C
	an = v
	a0 = L
U:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 6) != 0 {
		goto V
	}
	by = am
W:
	e = by
	g = n
	h = l
	i = an
	j = a0
a:
	dG = m.G1
	if dG == 0 {
		goto X
	}
	bz = e
	a1 = g
	a2 = h
	a3 = i
	a4 = j
Y:
	dH = m.G1
	if dH == 0 {
		goto Z
	}
	ao = bz
aa:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(k == 7) != 0 {
		goto ab
	}
ac:
	dL = m.G1
	if dL == 0 {
		goto ad
	}
	O = ao
	ap = a1
	aq = a2
	ar = a3
	as = a4
c:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 8) != 0 {
		goto ae
	}
af:
	dO = m.G1
	if dO == 0 {
		goto ag
	}
	bB = O
	bC = ap
	bD = aq
	bE = ar
	bF = as
ah:
	dP = m.G1
	if dP == 0 {
		goto ai
	}
	a5 = bB
aj:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 9) != 0 {
		goto ak
	}
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	bM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	u = bL
	w = bP
	c = bM
	a6 = bN
	Q = bO
	goto i
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = t
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = s
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	m.StepsLeft = b
	return 0
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	k = bW
	goto k
l:
	bY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = base.B2i32(bY == 0)
	goto m
n:
	if I != 0 {
		bz = u
		a1 = w
		a2 = c
		a3 = I
		a4 = Q
		goto Y
	}
	if u <= 0 {
		O = u
		ap = w
		aq = c
		ar = I
		as = Q
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	x = b0
	R = base.B2i32(u == 1)
	goto o
p:
	if R == 0 {
		goto an
	}
	a8 = w
	a9 = R
ao:
	S = base.B2i32(x&1 == 0)
	T = a8
	D = a9
	goto q
an:
	au = base.B2i32(u != 2)
	if u != 2 {
		O = u
		ap = w
		aq = c
		ar = x
		as = au
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a7 = base.B2i32(av != 2)
	if av != 2 {
		C = av
		bu = a7
		l = c
		G = x
		L = au
		goto K
	}
	a8 = a7
	a9 = au
	goto ao
r:
	if S != 0 {
		aH = S
		aI = T
		d = c
		A = x
		B = D
		goto w
	}
	E = 2
	if c == E {
		e = E
		g = T
		h = c
		i = x
		j = D
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	J = x >> 1
	if y <= J {
		e = E
		g = y
		h = c
		i = J
		j = D
		goto a
	}
	if J < 0 {
		goto ap
	}
	z = J
aq:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 == 0 {
		goto ar
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(b4+z<<2)))
	if ay == -1 {
		e = E
		g = y
		h = c
		i = z
		j = ay
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	az = ay
	bb = b5
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = z << 2
	b7 = *(*int32)(unsafe.Add(a, uint32(bc+bb)))
	U = b7 - az
	V = b6
	aA = bc
	aB = z
	W = az
	goto s
ap:
	aw = y + J
	if aw <= 0 {
		e = E
		g = y
		h = c
		i = aw
		j = D
		goto a
	}
	z = aw
	goto aq
ar:
	ba = c + 36
	ax = *(*int32)(unsafe.Add(a, uint32(ba+z<<2)))
	if ax == -1 {
		e = E
		g = y
		h = c
		i = z
		j = ax
		goto a
	}
	az = ax
	bb = ba + y<<2
	goto as
t:
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	X = V
	aD = W
	Y = U
au:
	ch = m.G1
	if ch == 2 {
		goto av
	}
	aE = 0
aw:
	co = m.G1
	be = 0
	if base.B2i32(co == be)|base.B2i32(aE == be) != 0 {
		goto ax
	}
	Z = Y
ay:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aE == 1) != 0 {
		goto az
	}
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		o = U
		p = V
		q = aA
		r = aB
		s = W
		t = 0
		goto b
	}
	aG = bi
	goto u
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 12
	cd = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	X = ce
	aD = cf
	Y = cg
	goto au
e:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = bh
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = X
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = bg
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	bi = 0
	goto d
av:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aE = cn
	goto aw
ax:
	m.StepsLeft = b - 1
	cp = Fn5896(m, X, aD, Y)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		bg = Y
		bh = 0
		goto e
	}
	Z = cp
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5882(m, Z, X)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cs = m.G1
	if cs == bf {
		bg = Z
		bh = bf
		goto e
	}
	goto aA
aB:
	bi = Z
	goto d
v:
	m.StepsLeft = b
	return aG
x:
	m.StepsLeft = b - 1
	cG = Fn5324(m, d, A)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cH = m.G1
	if cH == bj {
		o = aH
		p = aI
		q = d
		r = A
		s = B
		t = bj
		goto b
	}
	f = cG
	goto y
z:
	aa = aH
	goto A
B:
	if aa != 0 {
		aS = aa
		aT = f
		ai = d
		aj = A
		aU = B
		goto G
	}
	F = 2
	if d == F {
		e = F
		g = f
		h = d
		i = A
		j = B
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cK == 0 {
		bB = F
		bC = f
		bD = d
		bE = A
		bF = B
		goto ah
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if K <= f {
		e = F
		g = f
		h = d
		i = K
		j = B
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cL&32 == 0 {
		goto aC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ab = *(*int32)(unsafe.Add(a, uint32(cM+f<<2)))
	bl = base.B2i32(ab == -1)
	if ab == -1 {
		e = F
		g = f
		h = d
		i = bl
		j = ab
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+48)))
	bm = bl
	aK = ab
	bn = cN
aD:
	cO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bo = f << 2
	cP = *(*int32)(unsafe.Add(a, uint32(bo+bn)))
	ac = cP - aK
	aL = bo
	ad = cO
	aM = bm
	ae = aK
	goto C
aC:
	bk = d + 36
	aJ = *(*int32)(unsafe.Add(a, uint32(bk+f<<2)))
	if aJ == -1 {
		e = F
		g = f
		h = d
		i = K
		j = aJ
		goto a
	}
	bm = K
	aK = aJ
	bn = bk + K<<2
	goto aD
D:
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	af = ad
	aO = ae
	ag = ac
aF:
	cZ = m.G1
	if cZ == 2 {
		goto aG
	}
	aP = 0
aH:
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(aP == bp) != 0 {
		goto aI
	}
	ah = ag
aJ:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aP == 1) != 0 {
		goto aK
	}
aL:
	db = m.G1
	if db == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		o = ac
		p = aL
		q = ad
		r = aM
		s = ae
		t = 2
		goto b
	}
	aR = bt
	goto E
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aN)))
	cX = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	af = cW
	aO = cX
	ag = cY
	goto aF
g:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = bs
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = af
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = br
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	bt = 0
	goto f
aG:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aP = c5
	goto aH
aI:
	m.StepsLeft = b - 1
	c7 = Fn5896(m, af, aO, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		br = ag
		bs = 0
		goto g
	}
	ah = c7
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5882(m, ah, af)
	a = m.M
	b = m.StepsLeft
	bq = 1
	da = m.G1
	if da == bq {
		br = ah
		bs = bq
		goto g
	}
	goto aL
aM:
	bt = ah
	goto f
F:
	m.StepsLeft = b
	return aR
H:
	m.StepsLeft = b - 1
	do = Fn5325(m, ai, aj, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = aS
		p = aT
		q = ai
		r = aj
		s = aU
		t = 3
		goto b
	}
	aV = do
	goto I
J:
	m.StepsLeft = b
	return aV
L:
	ak = bu
	goto M
N:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(k == 4) != 0 {
		goto aN
	}
	bv = G
aO:
	v = bv
	goto O
aN:
	m.StepsLeft = b - 1
	du = Fn4175(m, G)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = C
		p = ak
		q = l
		r = G
		s = L
		t = 4
		goto b
	}
	bv = du
	goto aO
P:
	al = ak
	goto Q
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(k == 5) != 0 {
		goto aP
	}
	bw = al
aQ:
	n = bw
	goto S
aP:
	m.StepsLeft = b - 1
	dz = Fn4175(m, C)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = C
		p = al
		q = l
		r = v
		s = L
		t = 5
		goto b
	}
	bw = dz
	goto aQ
T:
	aW = 2
	if n < 0 {
		e = aW
		g = n
		h = l
		i = v
		j = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if v < 0 {
		goto aR
	}
	if N < v {
		e = aW
		g = n
		h = l
		i = v
		j = N
		goto a
	}
	aY = v
aS:
	aZ = N - aY
	dC = base.B2i32(n < aZ)
	if n < aZ {
		goto aT
	}
	bx = aZ
aU:
	am = bx
	an = aY
	a0 = dC
	goto U
aR:
	aX = v + N
	if 0 <= aX {
		aY = aX
		goto aS
	}
	e = aW
	g = n
	h = l
	i = aX
	j = N
	goto a
aT:
	bx = n
	goto aU
V:
	m.StepsLeft = b - 1
	dE = Fn5326(m, l, an, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		o = am
		p = n
		q = l
		r = an
		s = a0
		t = 6
		goto b
	}
	by = dE
	goto W
X:
	m.StepsLeft = b
	return e
Z:
	dI = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = dI
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		o = ao
		p = a1
		q = a2
		r = a3
		s = a4
		t = 7
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bA = 1
	m.StepsLeft = b - 1
	Fn6875(m, O, bA, 2)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bA {
		o = O
		p = ap
		q = aq
		r = ar
		s = as
		t = 8
		goto b
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dQ = *(*int32)(unsafe.Add(a, _consts[26]))
	a5 = dQ
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2269(m, a5, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		o = a5
		p = bC
		q = bD
		r = bE
		s = bF
		t = 9
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5625(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bD, bE, bF, bG, bH, x, bI, bJ, bK, bL, bM, c, n, aP, G int32
	var d, bN, bO, bP, bQ, bR, bS, bT, e, bU, q, bV, H, I, o, bW int32
	var aQ, af, bX, aR, bY, bZ, b0, J, b1, b2, aS, b3, ag, b4, b5, r int32
	var aT, b6, b7, b8, ah, b9, l, ca, cb, cc, K, cd, ai, ce, cf, cg int32
	var ch, ci, L, cj, ck, cl, cm, aj, N, aU, aV, cn, co, cp, cq, cr int32
	var cs, ct, aW, cu, cv, ak, aX, al, am, cw, aY, aZ, cx, cy, a0, cz int32
	var cA, cB, cC, cD, cE, cF, O, cG, cH, cI, a1, cJ, y, cK, a2, cL int32
	var an, cM, cN, cO, cP, cQ, P, cR, cS, cT, cU, ao, Q, a3, a4, cV int32
	var cW, cX, cY, cZ, c0, c1, a5, c2, c3, ap, a6, aq, ar, c4, a7, a8 int32
	var c5, c6, a9, c7, c8, c9, da, db, dc, dd, R, de, df, dg, ba, dh int32
	var S, di, bb, bc, as, dj, T, z, U, dk, bd, dl, dm, dn, do, be int32
	var V, dp, bf, bg, W, at, A, dq, X, au, av, dr, ds, dt, bh, du int32
	var bi, bj, dv, p, aw, dw, bk, dx, bl, bm, dy, dz, ax, ay, dA, dB int32
	var bn, bo, Y, Z, dC, bp, B, s, dD, bq, br, az, C, D, dE, aa int32
	var aA, aB, dF, dG, dH, bs, dI, bt, dJ, bu, ab, dK, dL, bv, bw, bx int32
	var dM, t, u, v, w, dN, dO, dP, aC, aD, aE, aF, dQ, dR, ac, dS int32
	var dT, dU, by, aG, aH, aI, aJ, dV, dW, ad, dX, dY, dZ, ae, aK, aL int32
	var aM, aN, d0, d1, d2, aO, bz, bA, bB, bC, d3, d4, d5, f, g, h int32
	var i, j, k, d6, d7, d8, d9, ea, eb, E, ec, ed, ee int32
	F = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	n = l1
	aP = F
	G = F
	d = F
g:
	bN = m.G1
	if bN == 2 {
		goto h
	}
	e = F
i:
	bU = m.G1
	if bU != 0 {
		goto j
	}
	q = base.B2i32(c == 0)
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	I = q
	o = G
m:
	bW = m.G1
	if I != 0 {
		goto n
	}
	aQ = 1
o:
	af = 0
	bX = m.G1
	if base.B2i32(bX == af)|base.B2i32(e == af) != 0 {
		goto p
	}
	aR = af
q:
	if aR != 0 {
		goto r
	}
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	J = I
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ag = J
w:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto x
	}
	r = base.B2i32(ag == 0)
y:
	if r != 0 {
		goto z
	}
	aT = 1
A:
	if aT != 0 {
		goto B
	}
	l = n
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	K = r
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
	y = K
G:
	cK = m.G1
	if y != 0 {
		goto H
	}
	a2 = 1
I:
	if a2 != 0 {
		goto J
	}
	as = y
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
	z = as
	U = o
M:
	dk = m.G1
	if z != 0 {
		goto N
	}
	bd = 1
O:
	if bd != 0 {
		goto P
	}
	V = U
Q:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	W = z
	at = V
	A = d
S:
	dq = m.G1
	if dq == 0 {
		goto T
	}
	av = at
U:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dt = m.G1
	if dt == 0 {
		goto X
	}
	bh = av
Y:
	du = m.G1
	if du == 0 {
		goto Z
	}
	ax = W
	ay = bh
aa:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	bn = l
	bo = ax
	Y = ay
	Z = A
ad:
	dC = m.G1
	if dC == 0 {
		goto ae
	}
	B = bn
	s = bo
af:
	dD = m.G1
	if dD == 0 {
		goto ag
	}
	az = B
	C = Y
	D = Z
ah:
	dE = m.G1
	if dE == 0 {
		goto ai
	}
	aB = az
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	dH = m.G1
	if dH == 0 {
		goto am
	}
	bs = aB
an:
	dI = m.G1
	if dI == 0 {
		goto ao
	}
	ab = bs
ap:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 9) != 0 {
		goto aq
	}
ar:
	bv = ab
	bw = C
	bx = D
as:
	dM = m.G1
	if dM == 0 {
		goto at
	}
	t = bv
	u = s
	v = bw
	w = bx
b:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 10) != 0 {
		goto au
	}
av:
	dP = m.G1
	if dP == 0 {
		goto aw
	}
	aC = t
	aD = u
	aE = v
	aF = w
ax:
	dQ = m.G1
	if dQ == 0 {
		goto ay
	}
	ac = c
az:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	dU = m.G1
	if dU == 0 {
		goto aC
	}
	by = ac
	aG = aC
	aH = aD
	aI = aE
	aJ = aF
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	ad = by
aF:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 12) != 0 {
		goto aG
	}
aH:
	dZ = m.G1
	if dZ == 0 {
		goto aI
	}
	ae = ad
	aK = aG
	aL = aH
	aM = aI
	aN = aJ
aJ:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 13) != 0 {
		goto aK
	}
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
	aO = ae
	bz = aK
	bA = aL
	bB = aM
	bC = aN
aN:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 14) != 0 {
		goto aO
	}
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bI
	n = bM
	aP = bJ
	G = bK
	d = bL
	goto g
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = k
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	m.StepsLeft = b
	return 0
h:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto i
j:
	q = aP
	goto k
l:
	if q != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	if c&3 != 0 {
		t = n
		u = q
		v = G
		w = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&2048 != 0 {
		t = n
		u = q
		v = H
		w = d
		goto b
	}
	I = base.B2i32(H&16415 != 16389)
	o = H
	goto m
n:
	aQ = bW
	goto o
p:
	aR = aQ
	goto q
r:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = c
		g = n
		h = I
		i = o
		j = d
		k = 0
		goto a
	}
	goto s
t:
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	J = b0
	goto u
v:
	m.StepsLeft = b - 1
	b2 = Fn4349(m, n, J)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b3 = m.G1
	if b3 == aS {
		f = c
		g = n
		h = J
		i = o
		j = d
		k = aS
		goto a
	}
	ag = b2
	goto w
x:
	r = ag
	goto y
z:
	aT = b4
	goto A
B:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 2) != 0 {
		goto aR
	}
	ah = n
aS:
	b9 = m.G1
	if b9 == 0 {
		bn = ah
		bo = r
		Y = o
		Z = d
		goto ad
	}
	l = ah
	goto C
aR:
	m.StepsLeft = b - 1
	b7 = Fn5595(m, c, n)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		f = c
		g = n
		h = r
		i = o
		j = d
		k = 2
		goto a
	}
	ah = b7
	goto aS
D:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554432 <= uint32(cb) {
		aC = l
		aD = r
		aE = o
		aF = d
		goto ax
	}
	cc = *(*int32)(unsafe.Add(a, _consts[58]))
	K = cc
	goto E
F:
	ai = 0
	ce = m.G1
	if ce == 2 {
		goto aT
	}
	aj = l
	N = K
	aU = ai
	aV = ai
aU:
	cn = m.G1
	if cn == 2 {
		goto aV
	}
	aW = ai
aW:
	cu = m.G1
	if cu == 0 {
		goto aX
	}
	al = aU
	am = aV
aY:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aZ
	}
	a0 = N
a0:
	cz = m.G1
	if cz == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = l
		h = K
		i = o
		j = d
		k = 3
		goto a
	}
	y = a1
	goto G
aT:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = cj
	N = ck
	aU = cm
	aV = cl
	goto aU
a2:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto d
aV:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto aW
aX:
	cv = m.G0
	ak = cv - 16
	m.G0 = ak
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aX
	al = aX
	am = ak
	goto aY
aZ:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn6909(m, al, aj, N, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto a2
	}
	a0 = cx
	goto a0
a1:
	m.G0 = am + 16
	a1 = a0
	goto d
H:
	a2 = cK
	goto I
J:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 4) != 0 {
		goto a3
	}
	S = y
a4:
	di = m.G1
	if di == 0 {
		goto a5
	}
	bc = S
a6:
	as = bc
	goto K
a3:
	an = 0
	cM = m.G1
	if cM == 2 {
		goto a7
	}
	ao = l
	Q = 3169
	a3 = an
	a4 = an
a8:
	cV = m.G1
	if cV == 2 {
		goto a9
	}
	a5 = an
ba:
	c2 = m.G1
	if c2 == 0 {
		goto bb
	}
	aq = a3
	ar = a4
bc:
	c4 = m.G1
	a7 = 0
	if base.B2i32(c4 == a7)|base.B2i32(a5 == a7) != 0 {
		goto bd
	}
	a9 = Q
be:
	c7 = m.G1
	if c7 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dh = m.G1
	if dh == 1 {
		f = c
		g = l
		h = y
		i = o
		j = d
		k = 4
		goto a
	}
	S = ba
	goto a4
a7:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = cR
	Q = cS
	a3 = cU
	a4 = cT
	goto a8
bg:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a8
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	ba = 0
	goto e
a9:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a5 = c1
	goto ba
bb:
	c3 = m.G0
	ap = c3 - 16
	m.G0 = ap
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a6
	aq = a6
	ar = ap
	goto bc
bd:
	a8 = 0
	m.StepsLeft = b - 1
	c5 = Fn6909(m, aq, ao, Q, a8)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto bg
	}
	a9 = c5
	goto be
bf:
	m.G0 = ar + 16
	ba = a9
	goto e
a5:
	bb = base.B2i32(S == 0)
	if S == 0 {
		by = c
		aG = l
		aH = bb
		aI = o
		aJ = d
		goto aD
	}
	bc = bb
	goto a6
L:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T&2048 != 0 {
		t = l
		u = as
		v = T
		w = d
		goto b
	}
	z = base.B2i32(T&16415 != 16389)
	U = T
	goto M
N:
	bd = dk
	goto O
P:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto bh
	}
bi:
	dn = m.G1
	if dn != 0 {
		goto bj
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	be = do
bk:
	V = be
	goto Q
bh:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		f = c
		g = l
		h = z
		i = U
		j = d
		k = 5
		goto a
	}
	goto bi
bj:
	be = U
	goto bk
R:
	if V&31 != 12 {
		ae = c
		aK = l
		aL = z
		aM = V
		aN = d
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	W = bg
	at = bg
	A = bf
	goto S
T:
	X = at
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18001916 {
		bh = X
		goto Y
	}
	au = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if au != 0 {
		X = au
		goto bl
	}
	av = au
	goto U
V:
	m.StepsLeft = b - 1
	Fn2295(m, W, 18001916)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		f = c
		g = l
		h = W
		i = av
		j = A
		k = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bi = c + 20
	bj = A & 1
	if bj == 0 {
		goto bm
	}
	p = bi
bn:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(aw) < 5 {
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p+20)))
	bk = int32(int64(dw) + int64(int32(8)<<(uint(aw)%32)))
	if bk == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[59])))
	bl = dx << 2
	if bl == 0 {
		goto c
	}
	base.MemoryFill(m, bk, int32(0), bl)
c:
	bm = p + 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dz = dy + 1
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(dz)
	ax = bj
	ay = p
	goto aa
bm:
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	p = dv
	goto bn
ab:
	m.StepsLeft = b - 1
	Fn5642(m, c, l)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		f = c
		g = l
		h = ax
		i = ay
		j = A
		k = 7
		goto a
	}
	goto ac
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bp
	s = base.B2i32(33554431 < uint32(bp))
	goto af
ag:
	if s != 0 {
		bv = B
		bw = Y
		bx = Z
		goto as
	}
	if B&31 != 12 {
		aO = c
		bz = B
		bA = s
		bB = Y
		bC = Z
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = bq & -2
	az = br
	C = bq
	D = br
	goto ah
ai:
	aa = az
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 18001916 {
		bs = aa
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aA != 0 {
		aa = aA
		goto bo
	}
	aB = aA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2295(m, D, 18001916)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		f = c
		g = aB
		h = s
		i = C
		j = D
		k = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bt = c + 20
	if C&1 != 0 {
		goto bp
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dJ
bq:
	ab = bu
	goto ap
bp:
	bu = bt
	goto bq
aq:
	m.StepsLeft = b - 1
	Fn5781(m, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		f = c
		g = ab
		h = s
		i = C
		j = D
		k = 9
		goto a
	}
	goto ar
at:
	m.StepsLeft = b
	return c
au:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		f = c
		g = t
		h = u
		i = v
		j = w
		k = 10
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dR = *(*int32)(unsafe.Add(a, _consts[28]))
	ac = dR
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2269(m, ac, 16828308, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = ac
		g = aC
		h = aD
		i = aE
		j = aF
		k = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dW = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = dW
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2269(m, ad, 16861899, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		f = ad
		g = aG
		h = aH
		i = aI
		j = aJ
		k = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn2296(m, ae, 16793422)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = ae
		g = aK
		h = aL
		i = aM
		j = aN
		k = 13
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn2296(m, aO, 16793422)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		f = aO
		g = bz
		h = bA
		i = bB
		j = bC
		k = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, db, dc, dd, de, df, j, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, C, k, o, ad, bL, bM, I, bN, J, K, dq, dr, ds, dt, du int32
	var dv, dw, p, dx, dy, bO, bP, c, aU, g, dz, dA, bQ, dB, L, dC int32
	var aV, dD, dE, bR, ae, dF, aW, bS, dG, dH, aX, bT, dI, dJ, aY, bU int32
	var dK, dL, bV, af, dM, aZ, a0, bW, dN, a1, a2, dO, bX, bY, dP, dQ int32
	var dR, dS, dT, dU, dV, q, dW, dX, dY, dZ, d0, d1, d2, bZ, d3, b0 int32
	var d4, d5, d6, b1, d7, d8, b2, b3, d9, ea, eb, ec, ed, ee, b4, ef int32
	var eg, eh, ei, ej, b5, ek, N, el, b6, b7, a3, b8, em, e, ag, en int32
	var a4, eo, ep, eq, er, es, a5, et, eu, ev, ah, b9, a6, ew, ex, ey int32
	var ez, eA, eB, eC, ai, eD, eE, ca, O, eF, cb, eG, eH, P, eI, aj int32
	var eJ, ak, eK, eL, eM, al, eN, cc, eO, eP, am, eQ, eR, eS, a7, eT int32
	var eU, eV, a8, a9, ba, eW, eX, eY, eZ, e0, e1, bb, e2, e3, e4, cd int32
	var e5, e6, ce, an, e7, e8, f, cf, d, e9, cg, Q, ch, ci, R, fa int32
	var cj, S, ck, cl, T, fb, bc, U, cm, cn, V, fc, co, cp, h, i int32
	var r, fd, ao, bd, fe, cq, cr, cs, ct, be, bf, ap, F, G, aq, cu int32
	var ff, cv, cw, bg, bh, fg, fh, H, ar, as, cx, fi, cy, fj, cz, cA int32
	var D, W, fk, at, fl, X, bi, bj, cB, fm, fn, cC, bk, cD, cE, fo int32
	var au, fp, av, aw, ax, bl, cF, l, Y, ay, fq, Z, fr, cG, cH, cI int32
	var cJ, az, bm, aA, bn, fs, ft, fu, fv, fw, fx, bo, fy, fz, fA, aB int32
	var bp, aC, fB, fC, fD, fE, fF, fG, fH, bq, fI, cK, fJ, fK, aD, fL int32
	var cL, fM, fN, cM, cN, fO, fP, fQ, fR, fS, fT, br, fU, fV, fW, cO int32
	var fX, cP, cQ, cR, bs, aE, aF, fY, fZ, aG, aH, f0, f1, f2, cS, bt int32
	var aI, aa, aJ, aK, aL, aM, f3, f4, ab, f5, aN, f6, f7, f8, f9, ga int32
	var aO, gb, gc, gd, ge, E, cT, cU, cV, gf, gg, gh, gi, gj, gk, gl int32
	var cW, gm, gn, bu, cX, ac, gp, gq, bv, aP, bw, bx, gr, cY, gs, gt int32
	var aQ, gu, cZ, gv, gw, by, gx, gy, gz, gA, gB, gC, aR, gD, gE, gF int32
	var c0, gG, bz, gH, aS, gI, gJ, gK, c1, bA, bB, bC, bD, bE, bF, bG int32
	var gL, gM, aT, gN, gO, gP, c2, c3, c4, bH, bI, c5, c6, bJ, gQ, gR int32
	var bK, gS, gT, gU, c7, c8, gV, c9, da, s, t, u, v, w, x, y int32
	var z, A, gW, gX, gY, gZ, g0, g1, n, g2, g3, g4 int32
	_ = fr
	B = 0
	db = m.G1
	if db == 2 {
		goto y
	}
	C = l0
	k = l1
	o = l2
	ad = l3
	bL = B
	bM = B
	I = B
	bN = B
	J = B
	K = B
z:
	dq = m.G1
	if dq == 2 {
		goto A
	}
	p = B
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	c = bL
	aU = bM
	g = bN
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	a2 = aU
F:
	dO = m.G1
	bX = 0
	if base.B2i32(dO == bX)|base.B2i32(p == bX) != 0 {
		goto G
	}
	N = a2
H:
	el = m.G1
	if el == 0 {
		goto I
	}
	b7 = K
J:
	a3 = N
	b8 = b7
K:
	em = m.G1
	if em == 0 {
		goto L
	}
M:
	e = a3
	ag = b8
N:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 1) != 0 {
		goto O
	}
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	ax = C
	bl = k
	cF = c
	l = I
	Y = J
	ay = ag
R:
	fq = m.G1
	if fq == 0 {
		goto S
	}
	az = ax
	bm = bl
	aA = o
	bn = cF
T:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(p == 2) != 0 {
		goto U
	}
	cP = e
V:
	cQ = az
	cR = bm
	bs = aA
	aE = bn
	aF = cP
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	aG = cQ
	aH = cR
Y:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	f2 = m.G1
	if f2 == 0 {
		goto ab
	}
	cS = aG
	bt = aH
	aI = bs
	aa = aE
	aJ = aF
	aK = l
	aL = Y
	aM = ay
ac:
	f3 = m.G1
	if f3 == 0 {
		goto ad
	}
	ab = cS
ae:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
	bz = bt
ag:
	gH = m.G1
	if gH == 0 {
		goto ah
	}
	aS = bz
ai:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(p == 5) != 0 {
		goto aj
	}
ak:
	gK = m.G1
	if gK == 0 {
		goto al
	}
	c1 = ab
	bA = aS
	bB = aI
	bC = aa
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
am:
	gL = m.G1
	if gL == 0 {
		goto an
	}
	aT = c1
ao:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(p == 6) != 0 {
		goto ap
	}
aq:
	gP = m.G1
	if gP == 0 {
		goto ar
	}
	c2 = aT
	c3 = bA
	c4 = bB
	bH = bC
	bI = bD
	c5 = bE
	c6 = bF
	bJ = bG
as:
	gQ = m.G1
	if gQ == 0 {
		goto at
	}
	bK = c2
au:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(p == 7) != 0 {
		goto av
	}
aw:
	gU = m.G1
	if gU == 0 {
		goto ax
	}
	c7 = bH
	c8 = bJ
ay:
	gV = m.G1
	if gV == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 40
	df = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	do = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = dg
	k = dp
	o = dh
	ad = di
	bL = dj
	bM = dk
	I = dl
	bN = dm
	J = dn
	K = do
	goto z
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = A
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = z
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 40
	m.StepsLeft = b
	return 0
A:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	p = dw
	goto B
C:
	dy = m.G0
	bO = dy - 48
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	c = bP
	aU = base.B2i32(bP&255 == 14)
	g = bO
	goto D
E:
	if aU == 0 {
		goto aA
	}
aB:
	L = 0
	dC = m.G0
	aV = dC - 16
	if c == L {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD&31 != 20 {
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = dE
i:
	a3 = a0
	b8 = K
	goto K
f:
	a2 = a1
	goto F
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	dN = base.B2i32(bW&31 != 5)
	if bW&31 != 5 {
		a1 = dN
		goto f
	}
	e = c
	ag = K
	goto N
aA:
	dA = base.B2i32(c == 0)
	if c == 0 {
		a1 = dA
		goto f
	}
	bQ = c & 3
	if bQ != 0 {
		a1 = bQ
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if dB&31 != 20 {
		goto aC
	}
	goto aB
e:
	if 44799 < uint32(c) {
		goto aD
	}
	bR = 8
aE:
	ae = int32(uint32(c) >> (uint(bR) % 32))
	if ae == 0 {
		aZ = L
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(dF) <= uint32(ae) {
		aZ = L
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	bS = aW + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aW+16))))
	if dG&1 == 0 {
		goto aF
	}
	aX = bS
aG:
	bT = int32(uint32(ae) >> 9)
	dI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(dI) <= uint32(bT) {
		af = L
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(dJ+bT<<2)))
	if aY == 0 {
		af = L
		goto k
	}
	bU = aY + 20
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aY+16))))
	if dK&1 != 0 {
		goto aH
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = dL
aI:
	af = bV + ae&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aV + 12
	if af == 0 {
		goto aJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af+4)))
	aZ = dM
j:
	a0 = aZ
	goto i
aD:
	bR = 12
	goto aE
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(bS)))
	aX = dH
	goto aG
aH:
	bV = bU
	goto aI
aJ:
	a0 = 0
	goto i
G:
	bY = 0
	dP = m.G1
	if dP == 2 {
		goto aK
	}
	q = c
aL:
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bZ = bY
aN:
	d3 = m.G1
	if d3 != 0 {
		goto aO
	}
	b0 = base.B2i32(q == 0)
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	b1 = 0
	if base.B2i32(d6 == b1)|base.B2i32(bZ == b1) != 0 {
		goto aS
	}
	b2 = q
aT:
	b3 = b2
aU:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ek = m.G1
	if ek == 1 {
		s = C
		t = k
		u = o
		v = c
		w = a2
		x = I
		y = J
		z = K
		A = 0
		goto a
	}
	N = b5
	goto H
aK:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	q = dV
	goto aL
aW:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + b4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + b4
	b5 = 0
	goto l
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bZ = d2
	goto aN
aO:
	b0 = bY
	goto aP
aQ:
	if b0 != 0 {
		goto m
	}
	if q&3 != 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if d5&31 == 5 {
		b3 = q
		goto aU
	}
m:
	goto aR
aS:
	m.StepsLeft = b - 1
	d7 = Fn4370(m, q, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aW
	}
	b2 = d7
	goto aT
aV:
	b5 = b3
	goto l
I:
	b6 = base.B2i32(N == 2)
	if N == 2 {
		cS = C
		bt = k
		aI = o
		aa = c
		aJ = N
		aK = I
		aL = J
		aM = b6
		goto ac
	}
	b7 = b6
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	goto M
O:
	a4 = 0
	eo = m.G1
	if eo == 2 {
		goto aX
	}
	ah = e
	b9 = a4
	a6 = a4
aY:
	ew = m.G1
	if ew == 2 {
		goto aZ
	}
	ai = a4
a0:
	eD = m.G1
	if eD == 0 {
		goto a1
	}
	O = b9
a2:
	eF = m.G1
	cb = 0
	if base.B2i32(eF == cb)|base.B2i32(ai == cb) != 0 {
		goto a3
	}
	P = ah
a4:
	eI = m.G1
	if eI != 0 {
		goto a5
	}
	aj = base.B2i32(P == -1)
a6:
	eJ = m.G1
	if eJ == 0 {
		goto a7
	}
	al = P
a8:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(ai == 1) != 0 {
		goto a9
	}
ba:
	eP = m.G1
	if eP == 0 {
		goto bb
	}
	am = al
n:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	a7 = am
bd:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(ai == 2) != 0 {
		goto be
	}
bf:
	eV = m.G1
	if eV == 0 {
		goto bg
	}
o:
	cd = 1
	e5 = m.G1
	if e5 == cd {
		s = C
		t = k
		u = o
		v = c
		w = e
		x = I
		y = J
		z = ag
		A = cd
		goto a
	}
	goto P
aX:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 12
	es = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	eu = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ah = et
	b9 = ev
	a6 = eu
	goto aY
g:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = ba
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a9
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto o
aZ:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ai = eC
	goto a0
a1:
	eE = m.G0
	ca = eE - 16
	m.G0 = ca
	O = ca
	goto a2
a3:
	m.StepsLeft = b - 1
	eG = Fn1843(m, ah)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		a8 = ah
		a9 = a6
		ba = 0
		goto g
	}
	P = eG
	goto a4
a5:
	aj = a6
	goto a6
a7:
	if aj != 0 {
		eM = *(*int32)(unsafe.Add(a, _consts[26]))
		al = eM
		goto a8
	}
	if 3 <= uint32(P) {
		goto bh
	}
bi:
	m.G0 = O + 16
	goto o
bh:
	m.StepsLeft = b - 1
	ak = Fn1850(m, P)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if eK != 1 {
		am = ak
		goto n
	}
	m.StepsLeft = b - 1
	eL = Fn1840(m, ak)
	a = m.M
	b = m.StepsLeft
	if eL != 0 {
		am = ak
		goto n
	}
	goto bi
a9:
	m.StepsLeft = b - 1
	Fn2269(m, al, 16794853, 0)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eO = m.G1
	if eO == cc {
		a8 = al
		a9 = aj
		ba = cc
		goto g
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(am+4)))
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	eS = *(*int32)(unsafe.Add(a, _consts[60]))
	a7 = eS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2269(m, a7, 16808292, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		a8 = a7
		a9 = aj
		ba = 2
		goto g
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ce = e + 16
	an = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if e7&32 != 0 {
		goto bj
	}
	f = ce
bk:
	cf = 0
	d = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f&3 == cf {
		goto p
	}
	if d == 0 {
		goto p
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e9 == 0 {
		goto bl
	}
	cg = 1
	Q = d - cg
	ch = 0
	ci = base.B2i32(Q != ch)
	R = f + cg
	if R&3 == ch {
		h = R
		i = Q
		r = ci
		goto b
	}
	if Q == 0 {
		h = R
		i = Q
		r = ci
		goto b
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if fa == 0 {
		F = R
		G = Q
		goto c
	}
	cj = 2
	S = d - cj
	ck = 0
	cl = base.B2i32(S != ck)
	T = f + cj
	if T&3 == ck {
		h = T
		i = S
		r = cl
		goto b
	}
	if S == 0 {
		h = T
		i = S
		r = cl
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fb == 0 {
		F = T
		G = S
		goto c
	}
	bc = 3
	U = d - bc
	cm = 0
	cn = base.B2i32(U != cm)
	V = f + bc
	if V&bc == cm {
		h = V
		i = U
		r = cn
		goto b
	}
	if U == 0 {
		h = V
		i = U
		r = cn
		goto b
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if fc == 0 {
		F = V
		G = U
		goto c
	}
	co = 4
	cp = d - co
	h = f + co
	i = cp
	r = base.B2i32(cp != 0)
b:
	if r == 0 {
		goto q
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if fd == 0 {
		bf = h
		ap = i
		goto r
	}
	if uint32(i) < 4 {
		bf = h
		ap = i
		goto r
	}
	ao = h
	bd = i
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	cq = fe ^ 0
	cr = -2139062144
	if (16843008-cq|cq)&cr != cr {
		F = ao
		G = bd
		goto c
	}
	cs = 4
	ct = ao + cs
	be = bd - cs
	if 3 < uint32(be) {
		ao = ct
		bd = be
		goto bm
	}
	bf = ct
	ap = be
r:
	if ap == 0 {
		goto q
	}
	F = bf
	G = ap
c:
	aq = F
	cu = G
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 0 == ff {
		goto bo
	}
	cv = 1
	cw = cu - cv
	if cw != 0 {
		aq = aq + cv
		cu = cw
		goto bn
	}
q:
	bg = 0
bp:
	if bg != 0 {
		c1 = bg
		bA = k
		bB = o
		bC = c
		bD = e
		bE = an
		bF = d
		bG = ag
		goto am
	}
	bh = 1
	if d <= 0 {
		H = an
		ar = bh
		goto s
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fg != 45 {
		H = an
		ar = bh
		goto s
	}
	fh = base.B2i32(k == 0)
	if k == 0 {
		c2 = fh
		c3 = k
		c4 = o
		bH = c
		bI = e
		c5 = an
		c6 = d
		bJ = bh
		goto as
	}
	H = 1
	ar = 0
s:
	as = H + 3
	if as <= d {
		goto bq
	}
	cA = k
	D = H
br:
	if d <= D {
		av = cA
		aw = as
		goto h
	}
	if ad != 0 {
		goto bs
	}
bt:
	W = d - D
	fk = base.B2i32(7 < W)
	if 7 < W {
		av = fk
		aw = as
		goto h
	}
	at = (o^1)*12 + 18002736
	fl = base.B2i32(18003144 <= uint32(at))
	if 18003144 <= uint32(at) {
		av = fl
		aw = at
		goto h
	}
	X = at
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto bv
	}
bw:
	cE = 0
bx:
	if cE == 0 {
		goto by
	}
bz:
	au = X + 12
	fp = base.B2i32(uint32(au) < 18003144)
	if uint32(au) < 18003144 {
		X = au
		goto bu
	}
	av = fp
	aw = au
h:
	ax = base.B2i32(D != 3)
	bl = av
	cF = aw
	l = D
	Y = d
	ay = ar
	goto R
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = e8
	goto bk
p:
	h = f
	i = d
	r = base.B2i32(d != cf)
	goto b
bl:
	F = f
	G = d
	goto c
bo:
	bg = aq
	goto bp
bq:
	cx = f + H
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	cy = fi ^ 18771
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cx+2))))
	if (cy|(fj^71))&65535 != 0 {
		goto bA
	}
	cz = as
bB:
	cA = cy
	D = cz
	goto br
bA:
	cz = H
	goto bB
bs:
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
	goto bt
bv:
	bi = X
	bj = f + D
	cB = W
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cC = fm - fn
	if cC != 0 {
		cE = cC
		goto bx
	}
	bk = 1
	cD = cB - bk
	if cD != 0 {
		bi = bi + bk
		bj = bj + bk
		cB = cD
		goto bC
	}
	goto bw
by:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if fo == 0 {
		c7 = X
		c8 = ar
		goto ay
	}
	goto bz
S:
	if ax == 0 {
		goto bD
	}
	Z = 3
	fr = base.B2i32(Z < l)
	if Z < l {
		goto bE
	}
	cG = Z
bF:
	if Z < l {
		goto bG
	}
	cH = l
bH:
	cI = 0 - l
	if Z < l {
		goto bI
	}
	cJ = cI
bJ:
	az = Y + cJ
	bm = cI
	aA = cH
	bn = cG
	goto T
bD:
	cQ = ax
	cR = bl
	bs = o
	aE = 0
	aF = e
	goto W
bE:
	cG = 0
	goto bF
bG:
	cH = 1
	goto bH
bI:
	cJ = -1
	goto bJ
U:
	ft = m.G1
	if ft == 2 {
		goto bK
	}
	aB = e
	bp = aA
	aC = az
bL:
	fB = m.G1
	if fB == 2 {
		goto bM
	}
	bq = 0
bN:
	fI = m.G1
	cK = 0
	if base.B2i32(fI == cK)|base.B2i32(bq == cK) != 0 {
		goto bO
	}
	aD = aC
bP:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(bq == 1) != 0 {
		goto bQ
	}
bR:
	fN = m.G1
	if fN == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fX = m.G1
	if fX == 1 {
		s = az
		t = bm
		u = aA
		v = bn
		w = e
		x = l
		y = Y
		z = ay
		A = 2
		goto a
	}
	cP = cO
	goto V
bK:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	fz = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	aB = fy
	bp = fz
	aC = fA
	goto bL
u:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = cN
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aB
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cM
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cO = 0
	goto t
bM:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	bq = fH
	goto bN
bO:
	m.StepsLeft = b - 1
	fJ = Fn5896(m, aB, bp, aC)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cM = aC
		cN = 0
		goto u
	}
	aD = fJ
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5882(m, aD, aB)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fM = m.G1
	if fM == cL {
		cM = aD
		cN = cL
		goto u
	}
	goto bR
bS:
	cO = aD
	goto t
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18003144
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF
	fZ = *(*int32)(unsafe.Add(a, _consts[21]))
	aG = g + 16
	aH = fZ
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2269(m, aH, 16943599, aG)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		s = aG
		t = aH
		u = bs
		v = aE
		w = aF
		x = l
		y = Y
		z = ay
		A = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	f4 = *(*int32)(unsafe.Add(a, _consts[21]))
	ab = f4
	goto ae
af:
	aN = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	E = aa
	cT = aN
	cU = aN
	cV = aN
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	cW = aN
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bv = E
	aP = cT
	bw = cU
	bx = cV
bY:
	gr = m.G1
	cY = 0
	if base.B2i32(gr == cY)|base.B2i32(cW == cY) != 0 {
		goto bZ
	}
	aQ = aP
b0:
	gu = m.G1
	if gu == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gG = m.G1
	if gG == 1 {
		s = ab
		t = bt
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 4
		goto a
	}
	bz = c0
	goto ag
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aO)))
	gc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	E = gb
	cT = gc
	cU = ge
	cV = gd
	goto bU
b2:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bv
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bw
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	c0 = 0
	goto v
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cW = gl
	goto bW
bX:
	gn = m.G0
	bu = gn - 16
	m.G0 = bu
	if E == 0 {
		goto w
	}
	if E&3 != 0 {
		goto w
	}
	ac = E + 4
d:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	gq = Fn4330(m, gp)
	a = m.M
	b = m.StepsLeft
	bv = 0
	aP = gq
	bw = bu + 15
	bx = bu
	goto bY
w:
	switch E {
	case 0:
		ac = 18650180
		goto d
	default:
	case 2:
		goto b3
	case 6:
		goto b4
	}
	if E&1 != 0 {
		goto b5
	}
	cX = 18651740
b6:
	ac = cX
	goto d
b4:
	ac = 18650176
	goto d
b3:
	ac = 18650172
	goto d
b5:
	cX = 18650108
	goto b6
bZ:
	m.StepsLeft = b - 1
	gs = Fn6704(m, aP, bw, 3896)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto b2
	}
	aQ = gs
	goto b0
b1:
	if aQ == 2 {
		by = bv
		goto x
	}
	cZ = aQ + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+1)))
	if gv&32 == 0 {
		by = cZ
		goto x
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	by = gw
x:
	m.G0 = bx + 16
	c0 = by
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bz
	aS = g + 32
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16806807, aS)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = ab
		t = aS
		u = aI
		v = aa
		w = aJ
		x = aK
		y = aL
		z = aM
		A = 5
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	gM = *(*int32)(unsafe.Add(a, _consts[21]))
	aT = gM
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2269(m, aT, 16851269, 0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		s = aT
		t = bA
		u = bB
		v = bC
		w = bD
		x = bE
		y = bF
		z = bG
		A = 6
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	gR = *(*int32)(unsafe.Add(a, _consts[21]))
	bK = gR
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, bK, 16958862, g)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		s = bK
		t = c3
		u = c4
		v = bH
		w = bI
		x = c5
		y = c6
		z = bJ
		A = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(c7+8)))
	m.G0 = g + 48
	if c8 != 0 {
		goto b7
	}
	da = 0 - c9
b8:
	m.StepsLeft = b
	return da
b7:
	da = c9
	goto b8
}
func Fn6013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bJ, bK, bL, bM, bN, u, bO, bP, bQ, bR, bS, bT, G, x, d int32
	var aK, y, aL, bU, bV, bW, bX, bY, bZ, b0, i, b1, aM, aN, H, f int32
	var b2, aO, b3, b4, g, b5, b6, z, b7, b8, b9, ca, cb, A, cc, cd int32
	var ce, cf, cg, e, aP, aQ, am, an, ch, ci, cj, ck, cl, cm, cn, I int32
	var co, aR, J, K, cp, aS, cq, aT, cr, cs, j, ct, L, ao, N, O int32
	var cu, aU, aV, P, Q, cv, aW, cw, cx, aX, cy, aY, ap, cz, cA, aZ int32
	var cB, a0, a1, aq, ar, cC, cD, cE, cF, a2, n, cG, a3, as, at, au int32
	var av, aw, cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, a4, cQ, cR, cS int32
	var a5, a6, R, C, cT, a7, cU, cV, cW, a8, S, cX, a9, ba, cY, cZ int32
	var T, c0, U, c, c1, c2, V, W, c3, X, c4, c5, bb, ax, k, c6 int32
	var c7, c8, bc, c9, bd, da, db, dc, o, dd, D, be, bf, de, h, Y int32
	var df, bg, bh, bi, Z, bj, ay, dg, az, bk, bl, bm, aA, aB, bn, bo int32
	var bp, l, bq, dh, br, bs, bt, di, bu, bv, bw, dj, bx, by, aC, dk int32
	var aD, aE, aa, ab, ac, ad, dl, dm, bz, bA, ae, v, dn, E, do, dp int32
	var dq, bB, dr, af, ds, dt, du, ag, dv, dw, ah, ai, aj, ak, dx, dy int32
	var bC, bD, bE, bF, aF, al, aG, aH, dz, bG, bH, bI, aI, dA, dB, dC int32
	var aJ, dD, dE, dF, p, q, r, s, t, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	F = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	G = l0
	x = l1
	d = l2
	aK = F
	y = F
	aL = F
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	i = F
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	H = aK
	f = aL
p:
	b2 = m.G1
	aO = 0
	if base.B2i32(b2 == aO)|base.B2i32(i == aO) != 0 {
		goto q
	}
	g = G
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
t:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	cR = m.G1
	if cR == 0 {
		goto w
	}
	R = x
	C = H
x:
	cT = m.G1
	if C != 0 {
		goto y
	}
	a7 = 1
z:
	if a7 != 0 {
		goto A
	}
	S = R
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	U = S
	c = y
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	V = U
	W = C
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	ax = V
	k = W
H:
	c6 = m.G1
	if c6 == 0 {
		goto I
	}
	ae = g
	v = ax
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	E = ae
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 3) != 0 {
		goto M
	}
N:
	dq = m.G1
	if dq == 0 {
		ah = E
		ai = v
		aj = k
		ak = c
		goto c
	}
	bB = E
O:
	dr = m.G1
	if dr != 0 {
		goto P
	}
	af = f + 12
Q:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
	ag = af
S:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	ah = ag
	ai = v
	aj = k
	ak = c
c:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	bE = ah
	bF = ai
W:
	aF = bE
	al = bF
	aG = aj
	aH = ak
f:
	dz = m.G1
	if dz == 0 {
		goto X
	}
	bG = aF
	bH = al
	bI = aG
	aI = aH
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	aJ = bG
aa:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 6) != 0 {
		goto ab
	}
ac:
	dF = m.G1
	if dF == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = bO
	x = bT
	d = bP
	aK = bQ
	y = bR
	aL = bS
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = t
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = f
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	m.StepsLeft = b
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	i = b0
	goto n
o:
	aM = m.G0
	aN = aM - 16
	m.G0 = aN
	H = aM
	f = aN
	goto p
q:
	m.StepsLeft = b - 1
	b3 = Fn6104(m, G, x, 40960)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		p = G
		q = x
		r = H
		s = y
		t = 0
		goto a
	}
	g = b3
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	goto t
u:
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	e = d
	aP = z
	aQ = z
	am = z
	an = z
af:
	ch = m.G1
	if ch == 2 {
		goto ag
	}
	I = z
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	J = aP
	K = aQ
aj:
	cp = m.G1
	if K != 0 {
		goto ak
	}
	aS = 1
al:
	if aS == 0 {
		n = J
		goto b
	}
	cq = m.G1
	aT = 0
	if base.B2i32(cq == aT)|base.B2i32(I == aT) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
	L = J
	ao = K
	N = am
	O = an
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	P = L
	Q = ao
ar:
	cv = m.G1
	if Q != 0 {
		goto as
	}
	aW = 1
at:
	if aW != 0 {
		goto au
	}
	ap = P
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	a0 = ap
	a1 = Q
ax:
	aq = a0
	ar = a1
ay:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(I == 2) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	a2 = aq
aC:
	n = a2
b:
	cG = m.G1
	a3 = 3145728
	if base.B2i32(cG == 0)&base.B2i32(n&a3 == a3) != 0 {
		goto aD
	}
g:
	a4 = 1
	cQ = m.G1
	if cQ == a4 {
		p = g
		q = x
		r = H
		s = y
		t = a4
		goto a
	}
	goto v
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 20
	cb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = cc
	aP = cg
	aQ = cd
	am = cf
	an = ce
	goto af
d:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aw
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = au
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto g
ag:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = cn
	goto ah
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aR
	K = base.B2i32(aR&1074288640 == 0)
	goto aj
ak:
	aS = cp
	goto al
am:
	m.StepsLeft = b - 1
	Fn5805(m, e)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		as = J
		at = K
		au = am
		av = an
		aw = 0
		goto d
	}
	goto an
ao:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j&8192 == 0 {
		n = j
		goto b
	}
	if e == 0 {
		n = j
		goto b
	}
	if e&3 != 0 {
		n = j
		goto b
	}
	if j&1073745920 == 0 {
		n = j
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = j
	ao = 1
	N = base.B2i32(uint32(j&532676608) < 12582912)
	O = ct
	goto ap
aq:
	if N != 0 {
		aq = L
		ar = ao
		goto ay
	}
	aU = 127
	aV = int32(uint32(L)>>22) & aU
	P = aV
	Q = base.B2i32(aV != aU)
	goto ar
as:
	aW = cv
	goto at
au:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(I == 1) != 0 {
		goto aE
	}
	aY = P
aF:
	ap = aY
	goto av
aE:
	m.StepsLeft = b - 1
	cx = Fn1843(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cy = m.G1
	if cy == aX {
		as = P
		at = Q
		au = N
		av = O
		aw = aX
		goto d
	}
	aY = cx
	goto aF
aw:
	m.StepsLeft = b - 1
	cA = Fn1850(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = cA + 12
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = aZ
	a1 = cB
	goto ax
az:
	m.StepsLeft = b - 1
	Fn5795(m, e, O, 0, ar)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		as = aq
		at = ar
		au = N
		av = O
		aw = 2
		goto d
	}
	goto aA
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = cF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -3145729
	goto g
w:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = 127
	a6 = int32(uint32(cS)>>22) & a5
	R = a6
	C = base.B2i32(a6 != a5)
	goto x
y:
	a7 = cT
	goto z
A:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 2) != 0 {
		goto aG
	}
	a8 = R
aH:
	S = a8
	goto B
aG:
	m.StepsLeft = b - 1
	cV = Fn1843(m, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		p = g
		q = R
		r = C
		s = y
		t = 2
		goto a
	}
	a8 = cV
	goto aH
C:
	a9 = 0
	if S < a9 {
		T = a9
		goto h
	}
	ba = S & 16777215
	cY = *(*int32)(unsafe.Add(a, _consts[55]))
	if cY <= ba {
		T = 0
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[56])))
	T = cZ
h:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+71))))
	U = c0 & 1
	c = T
	goto D
E:
	if U != 0 {
		bG = g
		bH = U
		bI = C
		aI = c
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = 2
	W = base.B2i32(c2 == 0)
	goto F
G:
	if W != 0 {
		aF = g
		al = V
		aG = W
		aH = c
		goto f
	}
	X = d + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c4&32 != 0 {
		goto aI
	}
	bb = X
aJ:
	if bb == 0 {
		aF = g
		al = V
		aG = X
		aH = c
		goto f
	}
	ax = base.B2i32(uint32(g) < 4194304)
	k = X
	goto H
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	bb = c5
	goto aJ
I:
	if ax == 0 {
		goto aK
	}
aL:
	bc = g & 1048576
	if bc != 0 {
		bA = bc
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c9&3145728 == 1048576 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	da = base.B2i32(c != bd)
	if c != bd {
		bA = da
		goto i
	}
e:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if db&32 != 0 {
		goto aM
	}
	o = k
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = o + dd
	if uint32(D) <= uint32(o) {
		goto aO
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bf = (be - 97) & 255
	if uint32(bf) <= 25 {
		goto aP
	}
aQ:
	h = o + 1
	Y = base.B2i32(uint32(bf) < 26)
aR:
	df = base.B2i32(uint32(D) <= uint32(h))
	if uint32(D) <= uint32(h) {
		aa = Y
		ab = df
		ac = h
		ad = c
		goto j
	}
	bg = D - h
	bh = bg & 3
	if bh == 0 {
		goto aS
	}
	bi = Y
	Z = h
	bj = bh
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((ay-65)&255) <= 25 {
		goto aU
	}
	az = bi
aV:
	bk = 1
	bl = Z + bk
	bm = bj - bk
	if bm != 0 {
		bi = az
		Z = bl
		bj = bm
		goto aT
	}
	aA = az
	aB = bl
	bn = ay
aW:
	if 4294967292 < uint32(h-D) {
		aa = aA
		ab = aB
		ac = h
		ad = bn
		goto j
	}
	bo = h + bg
	bp = aA
	l = aB
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((bq-65)&255) <= 25 {
		goto aY
	}
	br = bp
aZ:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if uint32((bs-65)&255) <= 25 {
		goto a0
	}
	bu = br
a1:
	bv = l + 2
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if uint32((bw-65)&255) <= 25 {
		goto a2
	}
	bx = bu
a3:
	by = l + 3
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((aC-65)&255) <= 25 {
		goto a4
	}
	aD = bx
a5:
	aE = l + 4
	if bo != aE {
		bp = aD
		l = aE
		goto aX
	}
	aa = aD
	ab = aE
	ac = bo
	ad = aC
j:
	dl = base.B2i32(aa&1 == 0)
	if aa&1 == 0 {
		ah = dl
		ai = ab
		aj = ac
		ak = ad
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bz = dm | 262144
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	ah = bz
	ai = ab
	aj = ac
	ak = ad
	goto c
i:
	ae = base.B2i32(uint32(g) < 4194304)
	v = bA
	goto J
aK:
	c7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c == c7 {
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c8 == 1 {
		goto e
	}
	goto aL
aM:
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	o = dc
	goto aN
aO:
	h = o
	Y = 0
	goto aR
aP:
	de = be - 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(de)
	goto aQ
aS:
	aA = Y
	aB = h
	bn = c
	goto aW
aU:
	dg = ay | 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(dg)
	az = 1
	goto aV
aY:
	dh = bq | 32
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dh)
	br = 1
	goto aZ
a0:
	bt = 1
	di = bs | 32
	*(*uint8)(unsafe.Add(a, uint32(l+bt))) = uint8(di)
	bu = bt
	goto a1
a2:
	dj = bw | 32
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(dj)
	bx = 1
	goto a3
a4:
	dk = aC | 32
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(dk)
	aD = 1
	goto a5
K:
	if ae != 0 {
		bB = ae
		goto O
	}
	E = f + 12
	goto L
M:
	m.StepsLeft = b - 1
	Fn6105(m, d, d, E, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = E
		q = v
		r = k
		s = c
		t = 3
		goto a
	}
	goto N
P:
	af = bB
	goto Q
R:
	m.StepsLeft = b - 1
	dt = Fn6106(m, d, af, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		p = af
		q = v
		r = k
		s = c
		t = 4
		goto a
	}
	ag = dt
	goto S
T:
	m.StepsLeft = b - 1
	Fn5858(m, d, ag)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		p = ag
		q = v
		r = k
		s = c
		t = 5
		goto a
	}
	goto U
V:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	bC = dy & 4
	if bC != 0 {
		goto a6
	}
	bD = 2
a7:
	bE = bC
	bF = bD
	goto W
a6:
	bD = d
	goto a7
X:
	m.G0 = f + 16
	m.StepsLeft = b
	return al
Z:
	dB = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dB
	dC = *(*int32)(unsafe.Add(a, _consts[60]))
	aJ = dC
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2269(m, aJ, 16807730, f)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = aJ
		q = bH
		r = bI
		s = aI
		t = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, br, bs, bt, bu, bv, f, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, s, af, P, J, aE, Q, R, K, S, L, bG, bH, bI, bJ, bK int32
	var bL, bM, r, bN, bO, T, bP, bQ, U, bR, aF, bS, bT, ag, bU, c int32
	var aG, bV, bW, aH, aI, V, W, bX, aJ, bY, bZ, aK, b0, aL, N, b1 int32
	var aM, aN, b2, b3, ah, aO, b4, b5, O, X, Y, Z, g, b6, b7, b8 int32
	var h, b9, aP, ca, aQ, aR, aS, cb, cc, aT, ai, l, aj, t, n, u int32
	var cd, aU, v, ak, d, ce, cf, cg, al, ch, aV, aW, aX, aY, am, aZ int32
	var an, ao, ci, a0, a1, a2, a3, i, j, a4, cj, a5, a6, ck, a7, a8 int32
	var cl, a9, ba, cm, cn, co, cp, cq, bb, bc, bd, ap, aq, aa, cr, be int32
	var ab, ac, w, ar, cs, ct, cu, cv, cw, cx, as, cy, cz, cA, ad, at int32
	var au, cB, cC, cD, cE, cF, cG, cH, cI, bf, cJ, cK, bg, cL, cM, cN int32
	var cO, cP, cQ, cR, av, cS, cT, cU, bh, cV, o, cW, aw, ax, bi, bj int32
	var cX, bk, ay, bl, az, cY, cZ, c0, bm, aA, bn, aB, x, aC, ae, c1 int32
	var c2, c3, p, c4, c5, aD, bo, bp, bq, q, c6, c7, c8, y, z, A int32
	var B, C, D, E, F, G, H, I, c9, da, db, dc, dd, de, k, df int32
	var dg, dh int32
	e = 0
	br = m.G1
	if br == 2 {
		goto g
	}
	s = l0
	af = e
	P = e
	J = e
	aE = e
	Q = e
	R = e
	K = e
	S = e
	L = e
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	r = e
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	T = aE
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	U = T
n:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(r == aF) != 0 {
		goto o
	}
	ag = s
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	c = ag
	aG = U
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	V = af
	W = aG
t:
	bX = m.G1
	if W != 0 {
		goto u
	}
	aJ = 1
v:
	if aJ != 0 {
		goto w
	}
	N = V
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	O = P
	X = W
	Y = Q
	Z = R
	g = S
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	h = K
B:
	b9 = m.G1
	if b9 == 0 {
		goto C
	}
	ai = N
	l = O
	aj = J
	t = X
	n = Z
	u = L
D:
	cd = m.G1
	if cd == 0 {
		goto E
	}
	v = ai
	ak = aj
	d = Y
F:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
	al = ak
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	ap = al
	aq = t
	aa = n
J:
	cr = m.G1
	if cr == 0 {
		goto K
	}
	ab = aq
L:
	ac = v
	w = l
	ar = ap
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(r == 4) != 0 {
		goto N
	}
	o = ar
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bi = ac
	bj = w
Q:
	cX = m.G1
	if cX == 0 {
		q = ab
		goto a
	}
	bk = bi
	ay = bj
	bl = o
	az = ab
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	bn = az
T:
	aB = bk
	x = ay
	aC = bl
	ae = bn
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 5) != 0 {
		goto V
	}
	p = aC
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	bq = ae
Y:
	q = bq
a:
	c6 = m.G1
	if c6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 40
	bv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = bw
	af = by
	P = bx
	J = bz
	aE = bF
	Q = bA
	R = bB
	K = bC
	S = bD
	L = bE
	goto h
b:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = I
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = H
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 40
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = bM
	goto j
k:
	bO = *(*int32)(unsafe.Add(a, uint32(s+12)))
	T = base.B2i32(1 < bO)
	goto l
m:
	if T != 0 {
		c = s
		aG = T
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[13]))
	U = bQ
	goto n
o:
	m.StepsLeft = b - 1
	bS = Fn5831(m, U, s)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = s
		z = af
		A = P
		B = J
		C = U
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = 0
		goto b
	}
	ag = bS
	goto p
q:
	m.StepsLeft = b
	return ag
s:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 127
	aI = int32(uint32(bW)>>22) & aH
	V = aI
	W = base.B2i32(aI != aH)
	goto t
u:
	aJ = bX
	goto v
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 1) != 0 {
		goto aa
	}
	aL = V
ab:
	N = aL
	goto x
aa:
	m.StepsLeft = b - 1
	bZ = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b0 = m.G1
	if b0 == aK {
		y = c
		z = V
		A = P
		B = J
		C = W
		D = Q
		E = R
		F = K
		G = S
		H = L
		I = aK
		goto b
	}
	aL = bZ
	goto ab
y:
	aM = 0
	if N < aM {
		ah = aM
		goto c
	}
	aN = N & 16777215
	b2 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b2 <= aN {
		ah = 0
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN<<4)+uint32(_consts[56])))
	ah = b3
c:
	aO = c + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
	O = c + 16
	X = b5
	Y = aO
	Z = b4
	g = ah
	goto z
A:
	m.StepsLeft = b - 1
	b7 = Fn5801(m, X, 0, Z, g)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		y = c
		z = N
		A = O
		B = J
		C = X
		D = Y
		E = Z
		F = K
		G = g
		H = L
		I = 2
		goto b
	}
	h = b7
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if aP&8192 != 0 {
		goto ac
	}
	aQ = O
ad:
	aR = h + 16
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto ae
	}
	aT = aR
af:
	ai = aT
	l = aQ
	aj = base.B2i32(2 <= aS)
	t = aS
	n = aP & 3145728
	u = h + 12
	goto D
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	aQ = ca
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = cc
	goto af
E:
	if aj != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(u)))
		v = ai + aU
		ak = aU
		d = l + t
		goto F
	}
	q = n
	goto a
G:
	m.StepsLeft = b - 1
	cf = Fn5876(m, c)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		y = c
		z = v
		A = l
		B = ak
		C = t
		D = d
		E = n
		F = h
		G = g
		H = u
		I = 3
		goto b
	}
	al = cf
	goto H
I:
	aV = 0
	aW = base.B2i32(al == aV)
	if aW != aV {
		bd = 2097152
		ap = aW
		aq = bd
		aa = base.B2i32(n != bd)
		goto J
	}
	if uint32(d) <= uint32(l) {
		goto ag
	}
	aX = t & 7
	if aX != 0 {
		goto ah
	}
	a2 = v
	a3 = l
ai:
	if uint32(t) < 8 {
		goto aj
	}
	i = a2 - 8
	j = a3
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 7
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i+a4))) = uint8(cj)
	a5 = 6
	a6 = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j+a6))))
	*(*uint8)(unsafe.Add(a, uint32(i+a5))) = uint8(ck)
	a7 = 5
	a8 = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j+a8))))
	*(*uint8)(unsafe.Add(a, uint32(i+a7))) = uint8(cl)
	a9 = 4
	ba = 3
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j+ba))))
	*(*uint8)(unsafe.Add(a, uint32(i+a9))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9))))
	*(*uint8)(unsafe.Add(a, uint32(i+ba))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j+a7))))
	*(*uint8)(unsafe.Add(a, uint32(i+a8))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(j+a5))))
	*(*uint8)(unsafe.Add(a, uint32(i+a6))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cq)
	bb = 8
	bc = j + bb
	if d != bc {
		i = i - bb
		j = bc
		goto ak
	}
	q = n
	goto a
ag:
	q = n
	goto a
ah:
	aY = v
	am = l
	aZ = aX
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = aY - an
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ci)
	a0 = am + an
	a1 = aZ - an
	if a1 != 0 {
		aY = ao
		am = a0
		aZ = a1
		goto al
	}
	a2 = ao
	a3 = a0
	goto ai
aj:
	q = n
	goto a
K:
	if aa != 0 {
		bk = v
		ay = l
		bl = ap
		az = aq
		goto R
	}
	be = 2097152
	if uint32(d) <= uint32(l) {
		q = be
		goto a
	}
	ab = be
	goto L
N:
	ct = m.G1
	if ct == 2 {
		goto am
	}
	ad = w
	at = d
	au = g
an:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(cB == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bg = ad
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		y = c
		z = ac
		A = w
		B = ar
		C = ab
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 4
		goto b
	}
	o = bh
	goto O
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ad = cy
	at = cz
	au = cA
	goto an
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ad
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	bh = 0
	goto d
ao:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bf = cI
	goto ap
aq:
	m.StepsLeft = b - 1
	cJ = Fn5377(m, ad, at, au)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	bg = cJ
	goto ar
as:
	bh = bg
	goto d
P:
	aw = ac - o
	if o == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, aw, w, o)
e:
	ax = w + o
	if uint32(ax) < uint32(d) {
		ac = aw
		w = ax
		ar = o
		goto M
	}
	bi = aw
	bj = ax
	goto Q
S:
	cZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cZ == 1 {
		goto au
	}
	aA = az
av:
	if uint32(d) <= uint32(ay) {
		q = aA
		goto a
	}
	bn = aA
	goto T
au:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if c0&1 != 0 {
		goto aw
	}
	bm = 1048576
ax:
	aA = bm
	goto av
aw:
	bm = 2097152
	goto ax
V:
	m.StepsLeft = b - 1
	c2 = Fn1883(m, x, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		y = c
		z = aB
		A = x
		B = aC
		C = ae
		D = d
		E = aa
		F = h
		G = g
		H = u
		I = 5
		goto b
	}
	p = c2
	goto W
X:
	if p <= 1 {
		goto ay
	}
az:
	aD = 0
aA:
	bo = aB - p
	if p == 0 {
		goto f
	}
	if p == 0 {
		goto f
	}
	base.MemoryCopy(m, bo, x, p)
f:
	bp = x + p
	if uint32(bp) < uint32(d) {
		aB = bo
		x = bp
		aC = p
		ae = aD
		goto U
	}
	bq = aD
	goto Y
ay:
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 0 <= c5 {
		aD = ae
		goto aA
	}
	goto az
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q | c8&-3145729
	m.StepsLeft = b
	return h
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bL, bM, bN, bO, bP, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, G, H, A, I, a1, as, Y, a2, J, Z, aa, b1, b2, b3 int32
	var b4, b5, b6, b7, k, b8, b9, a3, c, K, ca, ab, ac, cb, a4, L int32
	var ad, cc, cd, a5, ce, cf, a6, N, cg, at, ch, a7, a8, a9, ba, au int32
	var d, ci, av, cj, ck, ae, bb, bc, af, e, g, f, i, cl, bd, be int32
	var bf, bg, O, x, P, bh, cm, B, cn, bi, ag, co, aw, cp, cq, ah int32
	var cr, cs, ct, ax, cu, bj, cv, bk, ay, y, cw, cx, bl, ai, bm, z int32
	var az, C, cy, bn, bo, bp, aj, ak, cz, bq, cA, cB, aA, cC, br, al int32
	var aB, am, cD, bs, aC, bt, Q, aD, cE, bu, bv, aE, aF, bw, aG, cF int32
	var aH, bx, by, bz, R, bA, S, D, cG, T, cH, bB, an, cI, bC, cJ int32
	var cK, bD, bE, E, cL, bF, ao, cM, bG, cN, cO, ap, cP, U, cQ, bH int32
	var cR, cS, aI, cT, aq, cU, bI, cV, cW, bJ, V, W, F, X, cX, ar int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, cY, bK, cZ, c0, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, c1, c2, a0, c3, c4, c5, n, o, p, q, r int32
	var s, t, u, v, w, c6, c7, c8, c9, da, db, j, dc, dd, de int32
	l = 0
	bL = m.G1
	if bL == 2 {
		goto d
	}
	G = l0
	H = l1
	A = l2
	I = l
	a1 = l
	as = l
	Y = l
	a2 = l
	J = l
	Z = l
	aa = l
e:
	b1 = m.G1
	if b1 == 2 {
		goto f
	}
	k = l
g:
	b8 = m.G1
	if b8 == 0 {
		goto h
	}
	c = a1
	K = a2
i:
	ca = m.G1
	if ca == 0 {
		goto j
	}
	ab = G
	ac = as
k:
	cb = m.G1
	if cb == 0 {
		goto l
	}
	L = ab
	ad = H
m:
	cc = m.G1
	if cc|ad == 0 {
		N = L >> 1
		goto n
	}
	cd = m.G1
	a5 = 0
	if base.B2i32(cd == a5)|base.B2i32(k == a5) != 0 {
		goto o
	}
	a6 = L
p:
	N = a6
n:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	a8 = ad
	a9 = ac
r:
	ba = N
	au = a8
	d = a9
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	af = ba
	e = Y
	g = K
	f = Z
	i = aa
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	be = af
	bf = au
	bg = I
w:
	O = be
	x = bf
	P = bg
	bh = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm != 0 {
		goto y
	}
	B = base.B2i32(uint32(O) < 1073741569)
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	ag = O
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 1) != 0 {
		goto C
	}
	ah = P
D:
	cr = m.G1
	if cr == 0 {
		goto E
	}
	bk = ag
F:
	ay = bk
	y = ah
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	z = ay
	az = x
	C = B
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	aj = z
	ak = az
K:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(k == 2) != 0 {
		goto L
	}
	aA = y
M:
	cC = m.G1
	if cC == 0 {
		V = aj
		W = ak
		F = aA
		X = C
		goto b
	}
	br = aj
	al = ak
	aB = aA
	am = C
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	aC = br
	bt = al
	Q = aB
	aD = am
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	bv = bt
R:
	aE = aC
	aF = bv
	bw = Q
	aG = aD
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
	R = aE
	bA = aF
	S = bw
	D = aG
U:
	cG = m.G1
	if cG != 0 {
		goto V
	}
	T = base.B2i32(R == 0)
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	an = R
Y:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	bD = S
aa:
	bE = an
	E = bD
ab:
	cL = m.G1
	if cL == 0 {
		goto ac
	}
	ao = bE
ad:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
	ap = ao
af:
	cP = m.G1
	if cP == 0 {
		goto ag
	}
	U = T
ah:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 5) != 0 {
		goto ai
	}
	aI = ap
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	aq = aI
al:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 6) != 0 {
		goto am
	}
	bJ = E
an:
	V = aq
	W = U
	F = bJ
	X = D
b:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	ar = V
	aJ = W
	aK = F
	aL = d
	aM = e
	aN = g
	aO = X
	aP = f
	aQ = i
ap:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(k == 7) != 0 {
		goto aq
	}
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	aR = ar
	aS = aJ
	aT = aK
	aU = aL
	aV = aM
	aW = aN
	aX = aO
	aY = aP
	aZ = aQ
c:
	c1 = m.G1
	if c1 == 0 {
		goto at
	}
	a0 = aR
au:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 8) != 0 {
		goto av
	}
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 44
	bP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bQ
	H = b0
	A = bR
	I = bT
	a1 = bS
	as = bU
	Y = bV
	a2 = bW
	J = bX
	Z = bY
	aa = bZ
	goto e
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = w
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
	m.StepsLeft = b
	return 0
f:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	k = b7
	goto g
h:
	b9 = m.G0
	a3 = b9 - 96
	m.G0 = a3
	c = a3
	K = base.B2i32(2 <= uint32(G))
	goto i
j:
	if K != 0 {
		ar = G
		aJ = H
		aK = I
		aL = as
		aM = Y
		aN = K
		aO = J
		aP = Z
		aQ = aa
		goto ap
	}
	ab = base.B2i32(G == 0)
	ac = 16
	goto k
l:
	if ab != 0 {
		ba = ab
		au = H
		d = ac
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	L = a4
	ad = base.B2i32(a4&1 == 0)
	goto m
o:
	m.StepsLeft = b - 1
	ce = Fn4175(m, L)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = L
		o = ad
		p = I
		q = ac
		r = Y
		s = K
		t = J
		u = Z
		v = aa
		w = 0
		goto a
	}
	a6 = ce
	goto p
q:
	at = 0
	ch = base.B2i32(at < N)
	if at < N {
		goto ay
	}
	a7 = at
az:
	a8 = ch
	a9 = a7
	goto r
ay:
	a7 = N
	goto az
t:
	av = A + 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cj&32 != 0 {
		goto aA
	}
	ae = av
aB:
	bb = A + 12
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = base.B2i32(uint32(bc+ae) <= uint32(ae))
	e = ae
	g = av
	f = bc
	i = bb
	goto u
aA:
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	ae = ck
	goto aB
v:
	if af != 0 {
		br = af
		al = au
		aB = I
		am = J
		goto N
	}
	bd = 0
	be = bd
	bf = bd
	bg = 1
	goto w
y:
	B = bh
	goto z
A:
	if B != 0 {
		ay = O
		y = P
		goto G
	}
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O<<(uint(bi)%32) | bi
	ag = c + 80
	goto B
C:
	aw = 1
	m.StepsLeft = b - 1
	cp = Fn6899(m, P, 43, aw, ag)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aw {
		n = ag
		o = x
		p = P
		q = d
		r = e
		s = g
		t = B
		u = f
		v = i
		w = aw
		goto a
	}
	ah = cp
	goto D
E:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if cs&32 != 0 {
		goto aC
	}
	ax = g
aD:
	cu = base.B2i32(ax != e)
	if ax != e {
		aR = cu
		aS = x
		aT = ah
		aU = d
		aV = e
		aW = g
		aX = B
		aY = f
		aZ = i
		goto c
	}
	bj = 0
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if f != cv {
		aR = bj
		aS = x
		aT = ah
		aU = d
		aV = e
		aW = g
		aX = B
		aY = f
		aZ = i
		goto c
	}
	bk = bj
	goto F
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = ct
	goto aD
H:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(x+e))))
	bl = cx + ay
	ai = x + 1
	bm = base.B2i32(f != ai)
	if f != ai {
		O = bl
		x = ai
		P = y
		bh = bm
		goto x
	}
	z = bl
	az = ai
	C = bm
	goto I
J:
	if d != 0 {
		aC = z
		bt = az
		Q = y
		aD = C
		goto P
	}
	bn = base.B2i32(z == 0)
	if z == 0 {
		V = z
		W = bn
		F = y
		X = C
		goto b
	}
	bo = 1
	bp = z<<(uint(bo)%32) | bo
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	aj = bp
	ak = bn
	goto K
L:
	bq = 1
	m.StepsLeft = b - 1
	cA = Fn6899(m, y, 43, bq, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == bq {
		n = aj
		o = ak
		p = y
		q = d
		r = e
		s = g
		t = C
		u = f
		v = i
		w = 2
		goto a
	}
	aA = cA
	goto M
O:
	bs = 0
	if d != 0 {
		aE = bs
		aF = al
		bw = aB
		aG = am
		goto S
	}
	V = bs
	W = al
	F = 1
	X = am
	goto b
Q:
	bu = base.B2i32(Q != 1)
	if Q != 1 {
		R = aC
		bA = bu
		S = Q
		D = aD
		goto U
	}
	bv = bu
	goto R
T:
	aH = -1
	if 32 <= uint32(d) {
		goto aE
	}
	bx = int32(int64(aH<<(uint(d)%32)) ^ int64(aH))
aF:
	by = 1
	bz = bx & aE << (uint(by) % 32)
	V = bz
	W = aF
	F = bz | by
	X = aG
	goto b
aE:
	bx = aH
	goto aF
V:
	T = bA
	goto W
X:
	if T != 0 {
		bE = R
		E = S
		goto ab
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R<<(uint(bB)%32) | bB
	an = c - -64
	goto Y
Z:
	bC = 1
	m.StepsLeft = b - 1
	cJ = Fn6899(m, S, 43, bC, an)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == bC {
		n = an
		o = T
		p = S
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 3
		goto a
	}
	bD = cJ
	goto aa
ac:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d<<(uint(bF)%32) | bF
	ao = c + 48
	goto ad
ae:
	bG = 1
	m.StepsLeft = b - 1
	cN = Fn6899(m, 3, 136, bG, ao)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == bG {
		n = ao
		o = T
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 4
		goto a
	}
	ap = cN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3
	U = c + 32
	goto ah
ai:
	bH = 1
	m.StepsLeft = b - 1
	cR = Fn6899(m, ap, 45, bH, U)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bH {
		n = ap
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 5
		goto a
	}
	aI = cR
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	aq = c + 16
	goto al
am:
	bI = 1
	m.StepsLeft = b - 1
	cV = Fn6899(m, E, 38, bI, aq)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == bI {
		n = aq
		o = U
		p = E
		q = d
		r = e
		s = g
		t = D
		u = f
		v = i
		w = 6
		goto a
	}
	bJ = cV
	goto an
ao:
	m.G0 = c + 96
	m.StepsLeft = b
	return F
aq:
	bK = 1
	m.StepsLeft = b - 1
	Fn6875(m, ar, 0, bK)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bK {
		n = ar
		o = aJ
		p = aK
		q = aL
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = 7
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	c2 = *(*int32)(unsafe.Add(a, _consts[28]))
	a0 = c2
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, a0, 16879649, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		n = a0
		o = aS
		p = aT
		q = aU
		r = aV
		s = aW
		t = aX
		u = aY
		v = aZ
		w = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6202(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cH, cI, cJ, cK, cL, G, cM, cN, cO, cP, d, bF, bG, H, cQ int32
	var cR, cS, cT, cU, cV, cW, f, cX, cY, bH, I, c, cZ, J, c0, aN int32
	var p, c1, aO, bI, c2, c3, aP, bJ, c4, c5, aQ, bK, c6, c7, bL, K int32
	var c8, aR, bM, L, c9, bN, bO, da, db, dc, dd, de, N, df, dg, dh int32
	var di, O, P, Q, bP, dj, dk, dl, dm, dn, do, dp, R, dq, dr, aS int32
	var q, ds, bQ, dt, du, aT, dv, dw, dx, S, T, dy, dz, bR, dA, aU int32
	var dB, dC, dD, aV, aW, aX, dE, dF, dG, dH, dI, dJ, U, dK, dL, dM int32
	var dN, dO, bS, dP, bT, V, e, dQ, W, dR, aY, r, dS, aZ, bU, dT int32
	var dU, a0, bV, dV, dW, a1, bW, dX, dY, bX, X, dZ, a2, Y, Z, a3 int32
	var d0, bY, bZ, d1, d2, d3, d4, d5, aa, d6, d7, d8, d9, ab, ac, ad int32
	var b0, ea, eb, ec, ed, ee, ef, eg, ae, eh, ei, a4, s, ej, b1, ek int32
	var el, a5, em, en, af, ag, eo, ep, b2, eq, a6, er, es, et, a7, a8 int32
	var a9, eu, ev, ew, ex, ey, ez, ah, eA, eB, eC, b3, eD, eE, l, ba int32
	var eF, b4, eG, bb, b5, eH, eI, ai, b6, b7, eJ, eK, t, b8, eL, eM int32
	var b9, bc, aj, bd, u, eN, ca, eO, eP, eQ, eR, eS, cb, eT, eU, v int32
	var cc, eV, eW, eX, eY, eZ, e0, e1, cd, e2, e3, be, e4, ce, e5, e6 int32
	var cf, e7, e8, e9, fa, fb, fc, fd, cg, fe, ff, fg, ch, fh, k, fi int32
	var ci, fj, fk, bf, fl, fm, fn, bg, fo, ak, fp, fq, al, fr, fs, ft int32
	var fu, fv, fw, cj, fx, fy, w, x, fz, fA, fB, fC, fD, fE, fF, bh int32
	var fG, ck, fH, cl, cm, fI, fJ, bi, fK, am, fL, fM, bj, fN, fO, cn int32
	var fP, co, fQ, cp, cq, cr, fR, fS, fT, fU, fV, fW, cs, fX, fY, fZ int32
	var bk, f0, ct, bl, f1, an, f2, f3, f4, y, f5, ao, f6, ap, cu, bm int32
	var bn, f7, f8, f9, n, aq, ga, cv, cw, cx, ar, bo, gb, gc, gd, cy int32
	var bp, bq, as, ge, at, br, bs, gf, au, gg, cz, gh, gi, gj, gk, gl int32
	var av, gm, gn, gp, gq, aw, ax, ay, cA, gr, gs, gt, gu, gv, gw, gx int32
	var az, gy, gz, bt, z, gA, cB, gB, gC, bu, gD, gE, gF, aA, aB, gG int32
	var gH, cC, gI, bv, gJ, gK, gL, bw, bx, by, gM, gN, gO, gP, gQ, gR int32
	var aC, gS, gT, gU, gV, gW, A, B, C, gX, gY, gZ, o, aD, D, g0 int32
	var g1, cD, g2, g3, g4, g5, g6, aE, g7, g8, g9, ha, aF, aG, aH, cE int32
	var hb, hc, hd, he, hf, hg, hh, aI, hi, hj, bz, E, hk, cF, hl, hm int32
	var bA, hn, ho, hp, aJ, aK, hq, hr, cG, hs, bB, ht, hu, hv, bC, bD int32
	var bE, hw, hx, hy, hz, hA, hB, aL, hC, hD, hE, hF, hG, g, h, i int32
	var j, hH, hI, hJ, hK, hL, hM, aM, hN, hO, hP int32
	F = 0
	cH = m.G1
	if cH == 2 {
		goto q
	}
	d = l0
	bF = F
	bG = F
	H = F
r:
	cQ = m.G1
	if cQ == 2 {
		goto s
	}
	f = F
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	I = bF
	c = bG
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	L = I
x:
	c9 = m.G1
	bN = 0
	if base.B2i32(c9 == bN)|base.B2i32(f == bN) != 0 {
		goto y
	}
z:
	dO = m.G1
	if dO == 0 {
		goto A
	}
	bS = L
B:
	dP = m.G1
	if dP == 0 {
		goto C
	}
	V = bS
	e = H
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
	Z = d
	a3 = V
F:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	l = Z
	ba = a3
J:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	u = ba
L:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	k = l
N:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	bf = u
P:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	bg = bf
R:
	fo = m.G1
	if fo != 0 {
		goto S
	}
	ak = base.B2i32(bg == 0)
T:
	fp = m.G1
	if fp == 0 {
		goto U
	}
	al = ak
V:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	ct = al
X:
	bl = ct
Y:
	f1 = m.G1
	if f1 == 0 {
		goto Z
	}
	an = k
aa:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	y = an
ac:
	f5 = m.G1
	if f5 != 0 {
		goto ad
	}
	ao = base.B2i32(y&1 == 0)
ae:
	f6 = m.G1
	if f6 == 0 {
		goto af
	}
	bm = y
	bn = ao
ag:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	f9 = m.G1
	if f9 == 0 {
		goto aj
	}
	n = bm
	aq = bn
ak:
	ga = m.G1
	if ga == 0 {
		goto al
	}
	cx = aq
am:
	ar = n
	bo = cx
an:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 8) != 0 {
		goto ao
	}
	cy = bo
ap:
	bp = ar
	bq = e
	as = cy
i:
	ge = m.G1
	if ge == 0 {
		goto aq
	}
	at = bp
	br = as
	bs = bq
ar:
	gf = m.G1
	if gf == 0 {
		goto as
	}
	au = br
at:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(f == 9) != 0 {
		goto au
	}
av:
	gW = m.G1
	if gW == 0 {
		goto aw
	}
	A = at
	B = au
	C = bs
b:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	gZ = m.G1
	if gZ == 0 {
		goto az
	}
	o = A
	aD = B
	D = C
c:
	g0 = m.G1
	if g0 == 0 {
		goto aA
	}
aB:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	hG = m.G1
	if hG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = cM
	bF = cP
	bG = cN
	H = cO
	goto r
a:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = j
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = i
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 16
	m.StepsLeft = b
	return 0
s:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	f = cW
	goto t
u:
	cY = m.G0
	bH = cY + -64
	m.G0 = bH
	I = base.B2i32(174 < uint32(d))
	c = bH
	goto v
w:
	if I != 0 {
		bS = I
		goto B
	}
	if uint32((d+111)&255) < 2 {
		bp = d
		bq = H
		as = 146
		goto i
	}
	J = 0
	c0 = m.G0
	aN = c0 - 16
	if 174 < uint32(d) {
		goto aF
	}
	p = d
aG:
	if p == 0 {
		aR = J
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(c1) <= uint32(p) {
		aR = J
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	bI = aO + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if c2&1 == 0 {
		goto aH
	}
	aP = bI
aI:
	bJ = int32(uint32(p) >> 9)
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(c4) <= uint32(bJ) {
		K = J
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c5+bJ<<2)))
	if aQ == 0 {
		K = J
		goto k
	}
	bK = aQ + 20
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if c6&1 != 0 {
		goto aJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = c7
aK:
	K = bL + p&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aN + 12
	if K == 0 {
		goto aL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	aR = c8
j:
	bM = aR
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	L = c + 48
	goto x
aF:
	p = int32(uint32(d) >> 4)
	goto aG
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	aP = c3
	goto aI
aJ:
	bL = bK
	goto aK
aL:
	bM = 0
	goto aM
y:
	bO = 0
	da = m.G1
	if da == 2 {
		goto aN
	}
	O = d
	P = 16792655
	Q = L
	bP = bO
aO:
	dj = m.G1
	if dj == 2 {
		goto aP
	}
	R = bO
aQ:
	dq = m.G1
	if dq == 0 {
		goto aR
	}
	q = bP
aS:
	ds = m.G1
	bQ = 0
	if base.B2i32(ds == bQ)|base.B2i32(R == bQ) != 0 {
		goto aT
	}
	aT = P
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	S = O
	T = aT
aW:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(R == 1) != 0 {
		goto aX
	}
	aU = S
aY:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(R == 2) != 0 {
		goto aZ
	}
a0:
	dD = m.G1
	if dD == 0 {
		goto a1
	}
a2:
	dN = m.G1
	if dN == 1 {
		g = d
		h = L
		i = H
		j = 0
		goto a
	}
	goto z
aN:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	dg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = df
	P = di
	Q = dg
	bP = dh
	goto aO
d:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aX
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = q
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto a2
aP:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	R = dp
	goto aQ
aR:
	dr = m.G0
	aS = dr - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = Q
	q = aS
	goto aS
aT:
	m.StepsLeft = b - 1
	dt = Fn5722(m, P, Q)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aV = O
		aW = P
		aX = 0
		goto d
	}
	aT = dt
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	m.StepsLeft = b - 1
	dw = Fn2286(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dw
	dx = *(*int32)(unsafe.Add(a, _consts[62]))
	S = q + 8
	T = dx
	goto aW
aX:
	m.StepsLeft = b - 1
	dz = Fn4361(m, 2, S, T)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dA = m.G1
	if dA == bR {
		aV = S
		aW = T
		aX = bR
		goto d
	}
	aU = dz
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2398(m, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		aV = aU
		aW = T
		aX = 2
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bT = d & 14
	V = int32(1) << (uint(bT) % 32) & 21573
	e = bT
	goto D
E:
	if V != 0 {
		l = d
		ba = V
		goto J
	}
	if e == 8 {
		bp = d
		bq = e
		as = d
		goto i
	}
	W = 0
	dR = m.G0
	aY = dR - 16
	if 174 < uint32(d) {
		goto a3
	}
	r = d
a4:
	if r == 0 {
		a2 = W
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(dS) <= uint32(r) {
		a2 = W
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = aZ
	bU = aZ + 20
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	if dT&1 == 0 {
		goto a5
	}
	a0 = bU
a6:
	bV = int32(uint32(r) >> 9)
	dV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(dV) <= uint32(bV) {
		X = W
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dW+bV<<2)))
	if a1 == 0 {
		X = W
		goto m
	}
	bW = a1 + 20
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+16))))
	if dX&1 != 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = dY
a8:
	X = bX + r&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aY + 12
	if X == 0 {
		goto a9
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	a2 = dZ
l:
	Y = a2
ba:
	if Y != 0 {
		at = d
		br = Y
		bs = e
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	Z = c + 16
	a3 = Y
	goto F
a3:
	r = int32(uint32(d) >> 4)
	goto a4
a5:
	dU = *(*int32)(unsafe.Add(a, uint32(bU)))
	a0 = dU
	goto a6
a7:
	bX = bW
	goto a8
a9:
	Y = 0
	goto ba
G:
	bY = 2
	bZ = 0
	d1 = m.G1
	if d1 == bY {
		goto bb
	}
	ab = bY
	ac = 16792516
	ad = Z
	b0 = bZ
bc:
	ea = m.G1
	if ea == 2 {
		goto bd
	}
	ae = bZ
be:
	eh = m.G1
	if eh == 0 {
		goto bf
	}
	s = b0
bg:
	ej = m.G1
	b1 = 0
	if base.B2i32(ej == b1)|base.B2i32(ae == b1) != 0 {
		goto bh
	}
	a5 = ac
bi:
	em = m.G1
	if em == 0 {
		goto bj
	}
	af = ab
	ag = a5
bk:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(ae == 1) != 0 {
		goto bl
	}
	a6 = af
bm:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(ae == 2) != 0 {
		goto bn
	}
bo:
	et = m.G1
	if et == 0 {
		goto bp
	}
bq:
	b3 = 1
	eD = m.G1
	if eD == b3 {
		g = Z
		h = a3
		i = e
		j = b3
		goto a
	}
	goto H
bb:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = d6
	ac = d9
	ad = d7
	b0 = d8
	goto bc
e:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = a9
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = s
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	goto bq
bd:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	ae = eg
	goto be
bf:
	ei = m.G0
	a4 = ei - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ad
	s = a4
	goto bg
bh:
	m.StepsLeft = b - 1
	ek = Fn5722(m, ac, ad)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		a7 = ab
		a8 = ac
		a9 = 0
		goto e
	}
	a5 = ek
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	en = *(*int32)(unsafe.Add(a, _consts[62]))
	af = s + 8
	ag = en
	goto bk
bl:
	m.StepsLeft = b - 1
	ep = Fn4361(m, 2, af, ag)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	eq = m.G1
	if eq == b2 {
		a7 = af
		a8 = ag
		a9 = b2
		goto e
	}
	a6 = ep
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2398(m, a6)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		a7 = a6
		a8 = ag
		a9 = 2
		goto e
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b4 = int32(uint32(l) >> 4)
	eG = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(eG) <= uint32(b4) {
		o = l
		aD = ba
		D = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bb
	b5 = bb + 20
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if eH&1 == 0 {
		goto br
	}
	ai = b5
bs:
	b6 = 0
	b7 = int32(uint32(l) >> 13)
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eJ) <= uint32(b7) {
		bc = ai
		aj = b6
		goto n
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	t = *(*int32)(unsafe.Add(a, uint32(eK+b7<<2)))
	if t == 0 {
		bc = t
		aj = b6
		goto n
	}
	b8 = t + 20
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	if eL&1 != 0 {
		goto bt
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = eM
bu:
	bc = t
	aj = b9 + b4&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 56
	if aj == 0 {
		o = l
		aD = bc
		D = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if bd == 0 {
		o = l
		aD = bd
		D = e
		goto c
	}
	u = bd
	goto L
br:
	eI = *(*int32)(unsafe.Add(a, uint32(b5)))
	ai = eI
	goto bs
bt:
	b9 = b8
	goto bu
M:
	ca = 0
	eO = m.G1
	if eO == 2 {
		goto bv
	}
	v = u
	cc = ca
bw:
	eV = m.G1
	if eV == 2 {
		goto bx
	}
	cd = ca
by:
	e2 = m.G1
	if e2 == 0 {
		goto bz
	}
	be = cc
bA:
	e4 = m.G1
	ce = 0
	if base.B2i32(e4 == ce)|base.B2i32(cd == ce) != 0 {
		goto bB
	}
	cf = v
bC:
	e7 = m.G1
	if e7 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fh = m.G1
	if fh == 1 {
		g = l
		h = u
		i = e
		j = 2
		goto a
	}
	k = ch
	goto N
bv:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(cb)))
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	v = eT
	cc = eU
	goto bw
bE:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = be
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	ch = 0
	goto o
bx:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cd = e1
	goto by
bz:
	m.StepsLeft = b - 1
	e3 = Fn4331(m, v)
	a = m.M
	b = m.StepsLeft
	be = e3
	goto bA
bB:
	m.StepsLeft = b - 1
	e5 = Fn5831(m, be, v)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bE
	}
	cf = e5
	goto bC
bD:
	ch = cf
	goto o
O:
	ci = 1
	m.StepsLeft = b - 1
	fj = Fn5839(m, k, 16914298, ci)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == ci {
		g = k
		h = u
		i = e
		j = 3
		goto a
	}
	bf = fj
	goto P
Q:
	m.StepsLeft = b - 1
	fm = Fn6204(m, k, 0)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		g = k
		h = bf
		i = e
		j = 4
		goto a
	}
	bg = fm
	goto R
S:
	ak = bg
	goto T
U:
	if ak != 0 {
		bl = ak
		goto Y
	}
	fq = *(*int32)(unsafe.Add(a, _consts[63]))
	al = fq
	goto V
W:
	fs = m.G1
	if fs == 2 {
		goto bF
	}
	w = k
	x = al
bG:
	fz = m.G1
	if fz == 2 {
		goto bH
	}
	bh = 0
bI:
	fG = m.G1
	if x != 0 {
		goto bJ
	}
	ck = 1
bK:
	if ck != 0 {
		goto bL
	}
	am = w
bM:
	fL = m.G1
	if fL == 0 {
		goto bN
	}
	bj = x
bO:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(bh == 1) != 0 {
		goto bP
	}
	co = am
bQ:
	fQ = m.G1
	if fQ == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f0 = m.G1
	if f0 == 1 {
		g = k
		h = al
		i = e
		j = 5
		goto a
	}
	ct = bk
	goto X
bF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 8
	fw = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(cj)))
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	w = fx
	x = fy
	goto bG
p:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cr
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cp
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = cq
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 8
	bk = 0
	goto f
bH:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bh = fF
	goto bI
bJ:
	ck = fG
	goto bK
bL:
	fH = m.G1
	cl = 0
	if base.B2i32(fH == cl)|base.B2i32(bh == cl) != 0 {
		goto bS
	}
	bi = w
bT:
	fK = m.G1
	if fK == 0 {
		goto bU
	}
	am = bi
	goto bM
bS:
	cm = 0
	m.StepsLeft = b - 1
	fI = Fn1872(m, w, cm)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		cp = w
		cq = x
		cr = cm
		goto p
	}
	bi = fI
	goto bT
bU:
	bk = bi
	goto f
bN:
	fM = *(*int32)(unsafe.Add(a, uint32(x+68)))
	bj = fM & 16777215
	goto bO
bP:
	m.StepsLeft = b - 1
	fO = Fn1872(m, am, bj)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fP = m.G1
	if fP == cn {
		cp = am
		cq = bj
		cr = cn
		goto p
	}
	co = fO
	goto bQ
bR:
	bk = co
	goto f
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	an = c + 56 | 1
	goto aa
ab:
	m.StepsLeft = b - 1
	f3 = Fn5787(m, 18618320, an, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		g = an
		h = bl
		i = e
		j = 6
		goto a
	}
	y = f3
	goto ac
ad:
	ao = bl
	goto ae
af:
	if ao != 0 {
		n = y
		aq = ao
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y&-2)))
	cu = base.B2i32(ap&255 == 14)
	if ap&255 == 14 {
		ar = ap
		bo = cu
		goto an
	}
	bm = ap
	bn = cu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		g = bm
		h = bn
		i = e
		j = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if n == 0 {
		A = n
		B = aq
		C = e
		goto b
	}
	if n&2 != 0 {
		A = n
		B = aq
		C = e
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	cw = base.B2i32(cv&31 != 20)
	if cv&31 != 20 {
		A = n
		B = cw
		C = e
		goto b
	}
	cx = cw
	goto am
ao:
	m.StepsLeft = b - 1
	gc = Fn6205(m, ar)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = ar
		h = bo
		i = e
		j = 8
		goto a
	}
	cy = gc
	goto ap
aq:
	m.G0 = c - -64
	m.StepsLeft = b
	return as
as:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 4
	au = c + 32
	goto at
au:
	cz = 0
	gh = m.G1
	if gh == 2 {
		goto bV
	}
	aw = at
	ax = 16792611
	ay = au
	cA = cz
bW:
	gr = m.G1
	if gr == 2 {
		goto bX
	}
	az = cz
bY:
	gy = m.G1
	if gy == 0 {
		goto bZ
	}
	z = cA
b0:
	gA = m.G1
	cB = 0
	if base.B2i32(gA == cB)|base.B2i32(az == cB) != 0 {
		goto b1
	}
	bu = ax
b2:
	gD = m.G1
	if gD == 0 {
		goto b3
	}
	aA = aw
	aB = bu
b4:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(az == 1) != 0 {
		goto b5
	}
	bv = aA
b6:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(az == 2) != 0 {
		goto b7
	}
b8:
	gL = m.G1
	if gL == 0 {
		goto b9
	}
ca:
	gV = m.G1
	if gV == 1 {
		g = at
		h = au
		i = bs
		j = 9
		goto a
	}
	goto av
bV:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	gn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aw = gm
	ax = gq
	ay = gn
	cA = gp
	goto bW
g:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = by
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	goto ca
bX:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	az = gx
	goto bY
bZ:
	gz = m.G0
	bt = gz - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = ay
	z = bt
	goto b0
b1:
	m.StepsLeft = b - 1
	gB = Fn5722(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bw = aw
		bx = ax
		by = 0
		goto g
	}
	bu = gB
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bu
	m.StepsLeft = b - 1
	gE = Fn2286(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = gE
	gF = *(*int32)(unsafe.Add(a, _consts[62]))
	aA = z + 8
	aB = gF
	goto b4
b5:
	m.StepsLeft = b - 1
	gH = Fn4361(m, 2, aA, aB)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gI = m.G1
	if gI == cC {
		bw = aA
		bx = aB
		by = cC
		goto g
	}
	bv = gH
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn2398(m, bv)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		bw = bv
		bx = aB
		by = 2
		goto g
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn2289(m, 16832960, 0)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		g = A
		h = B
		i = C
		j = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D<<3 + 18004736
	goto aB
aC:
	cD = 0
	g2 = m.G1
	if g2 == 2 {
		goto cb
	}
	aF = o
	aG = 16792569
	aH = c
	cE = cD
cc:
	hb = m.G1
	if hb == 2 {
		goto cd
	}
	aI = cD
ce:
	hi = m.G1
	if hi == 0 {
		goto cf
	}
	E = cE
cg:
	hk = m.G1
	cF = 0
	if base.B2i32(hk == cF)|base.B2i32(aI == cF) != 0 {
		goto ch
	}
	bA = aG
ci:
	hn = m.G1
	if hn == 0 {
		goto cj
	}
	aJ = aF
	aK = bA
ck:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(aI == 1) != 0 {
		goto cl
	}
	bB = aJ
cm:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(aI == 2) != 0 {
		goto cn
	}
co:
	hv = m.G1
	if hv == 0 {
		goto cp
	}
cq:
	hF = m.G1
	if hF == 1 {
		g = o
		h = aD
		i = D
		j = 11
		goto a
	}
	goto aD
cb:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 16
	g6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = g7
	aG = ha
	aH = g8
	cE = g9
	goto cc
h:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bE
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bC
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = E
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 16
	goto cq
cd:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	aI = hh
	goto ce
cf:
	hj = m.G0
	bz = hj - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = aH
	E = bz
	goto cg
ch:
	m.StepsLeft = b - 1
	hl = Fn5722(m, aG, aH)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		bC = aF
		bD = aG
		bE = 0
		goto h
	}
	bA = hl
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bA
	m.StepsLeft = b - 1
	ho = Fn2286(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ho
	hp = *(*int32)(unsafe.Add(a, _consts[62]))
	aJ = E + 8
	aK = hp
	goto ck
cl:
	m.StepsLeft = b - 1
	hr = Fn4361(m, 2, aJ, aK)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hs = m.G1
	if hs == cG {
		bC = aJ
		bD = aK
		bE = cG
		goto h
	}
	bB = hr
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn2398(m, bB)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		bC = bB
		bD = aK
		bE = 2
		goto h
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bb, bc, bd, be, bf, s, bg, bh, bi, bj, bk, bl, bm, aD, d int32
	var q, w, x, y, g, bn, bo, bp, bq, br, bs, bt, f, bu, L, bv int32
	var aE, aF, bw, aG, aH, Z, N, O, bx, z, aI, aa, ab, ac, by, aJ int32
	var bz, bA, aK, A, bB, aL, bC, r, bD, aM, aN, aO, aP, P, c, B int32
	var bE, ad, ae, af, Q, bF, bG, aQ, bH, ag, bI, ah, R, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, S, bR, bS, bT, bU, bV, bW, bX, bY, aR, bZ int32
	var b0, aS, b1, b2, b3, b4, b5, b6, aT, b7, b8, b9, ca, cb, aU, cc int32
	var e, cd, aV, ce, T, C, ai, aj, ak, D, h, u, cf, cg, ch, E int32
	var ci, cj, ck, U, V, al, aW, am, an, ao, cl, cm, cn, F, G, H int32
	var I, J, K, co, cp, cq, aX, ap, aq, ar, as, at, cr, cs, W, ct int32
	var cu, cv, aY, au, av, aw, ax, ay, cw, cx, X, cy, cz, cA, aZ, a0 int32
	var a1, az, a2, a3, cB, a4, cC, cD, cE, cF, cG, a5, cH, cI, aA, a6 int32
	var cJ, cK, cL, cM, cN, cO, cP, a7, cQ, cR, Y, cS, aB, aC, cT, a8 int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, a9, c2, c3, c4, c5, c6, i, j int32
	var k, l, n, o, p, c7, c8, c9, da, db, dc, t, dd, de, df int32
	var ba, dg int64
	v = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	aD = l0
	d = l1
	q = l2
	w = v
	x = v
	y = v
	g = v
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	f = v
h:
	bu = m.G1
	if bu != 0 {
		goto i
	}
	L = base.B2i32(d == 0)
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	Z = L
	N = w
	O = x
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ab = Z
	ac = y
n:
	by = m.G1
	aJ = 0
	if base.B2i32(by == aJ)|base.B2i32(f == aJ) != 0 {
		goto o
	}
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aK = ab
	A = ac
r:
	bB = m.G1
	if bB == 0 {
		goto s
	}
	P = aK
	c = N
	B = O
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	af = P
	Q = q
v:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ag = af
x:
	bI = m.G1
	if bI == 0 {
		goto y
	}
	ah = ag
	R = Q
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	e = A
B:
	cd = m.G1
	if cd == 0 {
		goto C
	}
	ak = ah
	D = R
	h = B
	u = g
D:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	E = ak
F:
	ci = m.G1
	if ci == 0 {
		goto G
	}
	am = E
	an = D
	ao = e
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	F = am
	G = an
	H = c
	I = h
	J = ao
	K = u
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	aX = F
	ap = G
	aq = H
	ar = I
	as = J
	at = K
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	W = aX
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	aY = W
	au = ap
	av = aq
	aw = ar
	ax = as
	ay = at
U:
	cw = m.G1
	if cw == 0 {
		goto V
	}
	X = aY
W:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aZ = X
	a0 = au
	a1 = av
	az = aw
	a2 = ax
	a3 = ay
aa:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 28
	bf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = bg
	d = bm
	q = bh
	w = bi
	x = bj
	y = bk
	g = bl
	goto f
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = p
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto h
i:
	L = aD
	goto j
k:
	if L != 0 {
		F = L
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aE = d & 3
	if aE != 0 {
		F = aE
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = base.B2i32(aF&31 != 12)
	if aF&31 != 12 {
		F = bw
		G = q
		H = w
		I = x
		J = y
		K = g
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	Z = aH
	N = aH
	O = aG
	goto l
m:
	z = Z
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(z == 18005952)
	if z == 18005952 {
		aK = z
		A = aI
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if aa != 0 {
		z = aa
		goto ae
	}
	ab = aa
	ac = aI
	goto n
o:
	m.StepsLeft = b - 1
	Fn2295(m, N, 18005952)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		i = ab
		j = q
		k = N
		l = O
		n = ac
		o = g
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aL = d + 20
	if O&1 == 0 {
		goto af
	}
	r = aL
ag:
	bD = *(*int32)(unsafe.Add(a, _consts[42]))
	ba = *(*int64)(unsafe.Add(a, uint32(bD+192)))
	aM = r + 8
	dg = *(*int64)(unsafe.Add(a, uint32(aM)))
	aN = base.B2i32(ba == dg)
	if aN == 0 {
		goto ah
	}
	aP = aN
ai:
	P = base.B2i32(q != 2)
	c = r
	B = aP
	goto t
af:
	bC = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = bC
	goto ag
ah:
	aO = r + 4
	*(*int32)(unsafe.Add(a, uint32(aO))) = r
	*(*int64)(unsafe.Add(a, uint32(aM))) = ba
	*(*int32)(unsafe.Add(a, uint32(r+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = r
	aP = aO
	goto ai
u:
	if P != 0 {
		ah = P
		R = q
		goto z
	}
	ad = c + 28
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		aX = ae
		ap = ad
		aq = c
		ar = B
		as = A
		at = g
		goto O
	}
	af = ae
	Q = ad
	goto v
w:
	m.StepsLeft = b - 1
	bG = Fn2812(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bH = m.G1
	if bH == aQ {
		i = af
		j = Q
		k = c
		l = B
		n = A
		o = g
		p = aQ
		goto a
	}
	ag = bG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag
	m.StepsLeft = b
	return d
A:
	bK = m.G1
	if bK == 2 {
		goto aj
	}
	S = R
ak:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto al
	}
	aR = 0
am:
	if base.B2i32(bR == 0)|base.B2i32(aR == 0) != 0 {
		goto an
	}
	aS = S
ao:
	b1 = m.G1
	if b1 == 0 {
		aU = aS
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cc = m.G1
	if cc == 1 {
		i = ah
		j = R
		k = c
		l = B
		n = A
		o = g
		p = 2
		goto a
	}
	e = aU
	goto B
aj:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	S = bQ
	goto ak
ap:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aT
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = S
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aT
	aU = 0
	goto c
al:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aR = bY
	goto am
an:
	m.StepsLeft = b - 1
	bZ = Fn4368(m, S, 7, 16780906, 3457)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ap
	}
	aS = bZ
	goto ao
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&8192 != 0 {
		goto aq
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+12)))
	T = ce
ar:
	C = 8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < T {
		C = C << 1
		goto as
	}
	ai = c + 28
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		aY = aj
		au = C
		av = c
		aw = T
		ax = e
		ay = ai
		goto U
	}
	ak = aj
	D = C
	h = T
	u = ai
	goto D
aq:
	T = int32(uint32(aV)>>15) & 127
	goto ar
E:
	m.StepsLeft = b - 1
	cg = Fn2812(m, D, 4)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		i = ak
		j = D
		k = c
		l = h
		n = e
		o = u
		p = 3
		goto a
	}
	E = cg
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = D
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cj&32 != 0 {
		goto at
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e+20)))
	U = ck
au:
	if 1073741824 <= uint32(h) {
		aZ = E
		a0 = U
		a1 = c
		az = h
		a2 = e
		a3 = u
		goto aa
	}
	if h == 0 {
		al = e
		goto d
	}
	V = h << 2
	if V == 0 {
		al = V
		goto d
	}
	base.MemoryCopy(m, E, U, V)
	al = V
d:
	aW = c + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = h
	am = aW
	an = U
	ao = al
	goto H
at:
	U = e + 12
	goto au
I:
	m.StepsLeft = b - 1
	Fn2819(m, d)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		i = am
		j = an
		k = c
		l = h
		n = ao
		o = u
		p = 4
		goto a
	}
	goto J
K:
	m.StepsLeft = b
	return d
L:
	m.StepsLeft = b - 1
	Fn2296(m, d, 16850902)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		i = F
		j = G
		k = H
		l = I
		n = J
		o = K
		p = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	W = cs
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2269(m, W, 16869911, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		i = W
		j = ap
		k = aq
		l = ar
		n = as
		o = at
		p = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cx = *(*int32)(unsafe.Add(a, _consts[28]))
	X = cx
	goto W
X:
	m.StepsLeft = b - 1
	Fn2269(m, X, 16869911, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = X
		j = au
		k = av
		l = aw
		n = ax
		o = ay
		p = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	a4 = 0
	cC = m.G1
	if cC == 2 {
		goto av
	}
	aA = 4
	a6 = a4
aw:
	cJ = m.G1
	if cJ == 2 {
		goto ax
	}
	a7 = a4
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	aB = aA
	aC = a6
aA:
	cT = m.G1
	a8 = 0
	if base.B2i32(cT == a8)|base.B2i32(a7 == a8) != 0 {
		goto aB
	}
aC:
	cV = m.G1
	if cV == 0 {
		goto aD
	}
aE:
	c5 = m.G1
	if c5 == 1 {
		i = aZ
		j = a0
		k = a1
		l = az
		n = a2
		o = a3
		p = 8
		goto a
	}
	goto ac
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 8
	cG = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(a5)))
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	aA = cH
	a6 = cI
	goto aw
aF:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = aC
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	goto aE
ax:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a7 = cP
	goto ay
az:
	cR = m.G0
	Y = cR - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = az
	cS = *(*int32)(unsafe.Add(a, _consts[21]))
	aB = cS
	aC = Y
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2269(m, aB, 16928276, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c3, c4, c5, c6, c7, d, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, i, g, j, G, h, bF, bG, az, u, l, n, o, dk int32
	var dl, dm, dn, do, dp, dq, A, dr, ds, bH, dt, c, p, du, aA, dv int32
	var bI, dw, aX, bJ, aY, aB, dx, bK, aC, dy, dz, dA, dB, dC, af, dD int32
	var dE, dF, dG, dH, H, aD, bL, bM, bN, dI, dJ, dK, dL, dM, dN, dO int32
	var aZ, dP, dQ, B, bO, ag, aE, aF, dR, bP, dS, dT, ah, dU, a0, dV int32
	var a1, aG, dW, dX, bQ, aH, bR, dY, a2, dZ, d0, a3, d1, bS, bT, bU int32
	var d2, bV, bW, bX, d3, d4, d5, d6, d7, d8, ai, d9, ea, eb, bY, ec int32
	var a4, ed, a5, bZ, aI, C, ee, aJ, ef, aK, eg, aL, b0, a6, eh, b1 int32
	var ei, ej, ek, el, em, a7, en, eo, e, b2, ep, eq, er, es, et, eu int32
	var ev, I, ew, a8, ex, ey, b3, b4, a9, ez, b5, eA, eB, b6, eC, eD int32
	var J, eE, eF, b7, eG, eH, eI, eJ, eK, eL, eM, eN, eO, b8, eP, eQ int32
	var b9, eR, aj, ak, eS, eT, eU, eV, eW, eX, ba, eY, eZ, e0, ca, e1 int32
	var e2, cb, cc, aM, aN, e3, e4, e5, e6, cd, ce, bb, e7, cf, e8, aO int32
	var v, e9, cg, w, q, D, x, y, z, bc, fa, fb, fc, ch, fd, ci int32
	var cj, fe, ck, ff, bd, be, fg, bf, fh, fi, fj, fk, fl, K, fm, fn int32
	var fo, fp, fq, fr, bg, bh, bi, aP, cl, cm, fs, ft, fu, fv, fw, fx int32
	var fy, cn, fz, fA, bj, co, bk, bl, fB, cp, fC, fD, cq, fE, fF, fG int32
	var fH, fI, fJ, fK, L, fL, fM, fN, cr, fO, aQ, fP, cs, fQ, fR, fS int32
	var ct, cu, cv, fT, bm, cw, fU, aR, cx, cy, cz, bn, aS, bo, bp, bq int32
	var br, bs, fV, fW, bt, bu, cA, fX, bv, cB, fY, fZ, cC, cD, cE, cF int32
	var cG, cH, cI, al, am, an, ao, N, ap, aq, ar, as, f0, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, f1, f2, bw, f3, f4, f5, O, P, Q, R int32
	var S, T, U, V, W, X, f6, f7, f8, f9, ga, gb, f, gc, gd, ge int32
	var cS, gf, gg, Y, r, aT, cT, cU, cV, E, gh, bx, aU, cW, cX, cY int64
	var s, by, Z, gi, at, aV, bz, bA, au, av, cZ, c0, aa, ab int64
	var gj, k, gk, F, gl, gm, bB, bC, gn, bD, bE, c1, gp, aw, ac, ax float64
	var aW, ad, ay, c2, ae float64
	t = 0
	cS = 0
	c3 = m.G1
	if c3 == 2 {
		goto l
	}
	i = l0
	g = l1
	j = l2
	G = l3
	h = l4
	bF = t
	bG = t
	az = t
	u = t
	l = t
	n = t
	o = t
	Y = cS
	r = cS
	k = float64(0)
m:
	dk = m.G1
	if dk == 2 {
		goto n
	}
	A = t
o:
	dr = m.G1
	if dr == 0 {
		goto p
	}
	c = bF
	p = bG
q:
	du = m.G1
	if du == 0 {
		goto r
	}
	aY = G
	aB = az
s:
	dx = m.G1
	bK = 0
	if base.B2i32(dx == bK)|base.B2i32(A == bK) != 0 {
		goto t
	}
	a4 = aY
u:
	ed = m.G1
	if ed == 0 {
		goto v
	}
	bZ = a4
w:
	aI = bZ
	C = aB
f:
	ee = m.G1
	if ee == 0 {
		goto x
	}
	aJ = aI
	aT = Y
y:
	ef = m.G1
	if ef == 0 {
		goto z
	}
	aK = aJ
A:
	eg = m.G1
	if eg|aK == 0 {
		goto B
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(A == 1) != 0 {
		goto C
	}
	ax = k
D:
	e2 = m.G1
	if e2 != 0 {
		goto E
	}
	if base.F64_le(ax, float64(0)) != 0 {
		goto F
	}
	cT = base.I64_trunc_sat_f64_u(base.F64_mul(ax, float64(1e+09)))
G:
	cb = base.F64_ge(ax, float64(9.223372036854776e+18))
	if cb != 0 {
		goto H
	}
	cU = cT
I:
	cc = cb
	cV = cU
J:
	aM = cc
	aN = p
	aW = ax
	E = cV
g:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
	bx = r
L:
	e5 = m.G1
	if e5 == 0 {
		goto M
	}
	cd = aM
	cX = E
	cY = bx
N:
	ce = cd
	bb = aN
	s = cX
	by = cY
	ad = aW
O:
	e7 = m.G1
	if e7 == 0 {
		goto P
	}
	aO = ce
	v = u
Q:
	e9 = m.G1
	if e9 == 0 {
		goto R
	}
	w = i
	q = bb
	D = C
	x = l
	y = n
	z = o
S:
	bc = aO
	Z = by
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = m.G1
	if fa == 0 {
		goto U
	}
	be = bc
V:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(A == 3) != 0 {
		goto W
	}
	aQ = be
X:
	fP = m.G1
	cs = 0
	if base.B2i32(fP == cs)&z == cs {
		goto Y
	}
	cv = aQ
	aV = Z
Z:
	fT = m.G1
	if fT == 0 {
		goto aa
	}
	cw = cv
	bz = aV
ab:
	fU = m.G1
	if fU == 0 {
		goto ac
	}
	cy = w
	cz = cw
ad:
	bn = cy
	aS = cz
	bo = q
	bp = D
	bq = x
	br = y
	bs = z
	bA = bz
h:
	fV = m.G1
	if fV == 0 {
		goto ae
	}
	cE = bn
	cF = g
	cG = aS
	cH = bo
	cI = bp
af:
	al = cE
	am = cF
	an = cG
	ao = cH
	N = cI
	ap = v
	aq = bq
	ar = br
	as = bs
	au = s
	av = bA
	ay = ad
d:
	f0 = m.G1
	if f0 == 0 {
		goto ag
	}
	cJ = al
	cK = am
	cL = an
	cM = ao
	cN = N
	cO = ap
	cP = aq
	cQ = ar
	cR = as
	cZ = au
	c0 = av
	c2 = ay
ah:
	f1 = m.G1
	if f1 == 0 {
		goto ai
	}
	bw = cJ
aj:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(A == 5) != 0 {
		goto ak
	}
al:
	f5 = m.G1
	if f5 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 72
	c7 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gf = *(*int64)(unsafe.Add(a, uint32(d)+28))
	gg = *(*int64)(unsafe.Add(a, uint32(d)+36))
	de = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gj = *(*float64)(unsafe.Add(a, uint32(d)+48))
	df = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+64))
	di = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = c8
	g = dj
	j = c9
	G = da
	h = db
	bF = dc
	bG = dd
	az = de
	u = df
	l = dg
	n = dh
	o = di
	Y = gf
	r = gg
	k = gj
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = X
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = S
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = W
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 72
	m.StepsLeft = b
	return 0
n:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	A = dq
	goto o
p:
	ds = m.G0
	bH = ds - 48
	m.G0 = bH
	dt = *(*int32)(unsafe.Add(a, uint32(j+20)))
	c = bH
	p = dt
	goto q
r:
	if p != 0 {
		aI = G
		C = az
		goto f
	}
	if G&-3 != 0 {
		cJ = i
		cK = g
		cL = G
		cM = p
		cN = az
		cO = u
		cP = l
		cQ = n
		cR = o
		cZ = Y
		c0 = r
		c2 = k
		goto ah
	}
	aA = 2
	if h == 1 {
		al = i
		am = g
		an = G
		ao = p
		N = aA
		ap = u
		aq = l
		ar = n
		as = o
		au = Y
		av = r
		ay = k
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	bI = dv & 32
	if bI == 0 {
		goto an
	}
	bJ = bI
ao:
	aY = bJ
	aB = aA
	goto s
an:
	dw = base.B2i32(h == 0)
	if h == 0 {
		aI = dw
		C = aA
		goto f
	}
	aX = h & 3
	if aX != 0 {
		aI = aX
		C = aA
		goto f
	}
	bJ = aX
	goto ao
t:
	aC = 0
	dy = m.G1
	if dy == 2 {
		goto ap
	}
	H = 1
	aD = h
	bL = aC
	bM = aC
	bN = aC
aq:
	dI = m.G1
	if dI == 2 {
		goto ar
	}
	aZ = aC
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	ag = bL
	aE = bM
	aF = bN
au:
	dR = m.G1
	bP = 0
	if base.B2i32(dR == bP)|base.B2i32(aZ == bP) != 0 {
		goto av
	}
	ah = aE
aw:
	dU = m.G1
	if dU != 0 {
		goto ax
	}
	a0 = base.B2i32(ah == 0)
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	bR = ah
aA:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aZ == 1) != 0 {
		goto aB
	}
	a3 = H
aC:
	d1 = m.G1
	if d1 != 0 {
		goto aD
	}
	if a3&-3 != 0 {
		goto aE
	}
	bS = 0
aF:
	bT = bS
aG:
	bU = bT
aH:
	d2 = m.G1
	if d2 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		O = i
		P = g
		Q = aY
		R = p
		S = aB
		T = u
		U = l
		V = n
		W = o
		aa = Y
		ab = r
		ae = k
		X = 0
		goto a
	}
	a4 = bY
	goto u
ap:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 20
	dC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	dE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	H = dD
	aD = dH
	bL = dE
	bM = dF
	bN = dG
	goto aq
j:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bX
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	bY = 0
	goto i
ar:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aZ = dO
	goto as
at:
	dQ = m.G0
	B = dQ - 32
	m.G0 = B
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = bO
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 303130
	ag = B
	aE = bO
	aF = B + 8
	goto au
av:
	m.StepsLeft = b - 1
	dS = Fn6898(m, aE, H, 140, aF)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bV = aE
		bW = aF
		bX = 0
		goto j
	}
	ah = dS
	goto aw
ax:
	a0 = aF
	goto ay
az:
	if a0 != 0 {
		aH = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if a1 == 0 {
		aH = a1
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dW&15 != 1 {
		aH = aG
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if dX != 2658 {
		aH = aG
		goto e
	}
	if H == aD {
		goto aJ
	}
	bQ = 0
aK:
	bU = bQ
	goto aH
e:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	bR = aH
	goto aA
aJ:
	bQ = 6
	goto aK
aB:
	a2 = 1
	m.StepsLeft = b - 1
	dZ = Fn6899(m, H, 140, a2, ag)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == a2 {
		bV = bR
		bW = a0
		bX = a2
		goto j
	}
	a3 = dZ
	goto aC
aD:
	bT = a3
	goto aG
aE:
	bS = 6
	goto aF
aI:
	m.G0 = ag + 32
	bY = bU
	goto i
v:
	a5 = a4 & -3
	if a5 != 0 {
		al = i
		am = g
		an = a5
		ao = p
		N = aB
		ap = u
		aq = l
		ar = n
		as = o
		au = Y
		av = r
		ay = k
		goto d
	}
	bZ = a5
	goto w
x:
	aJ = base.B2i32(h == 2)
	aT = 0
	goto y
z:
	if aJ != 0 {
		ce = aJ
		bb = p
		s = aT
		by = r
		ad = k
		goto O
	}
	aK = base.B2i32(h&1 == 0)
	goto A
B:
	aL = h >> 1
	b0 = 0
	a6 = base.B2i32(b0 < aL)
	if a6 == b0 {
		aM = aL
		aN = a6
		aW = k
		E = 0
		goto g
	}
	aM = aL
	aN = a6
	aW = k
	E = base.I64_extend_i32_u(aL) * 1000000000
	goto g
C:
	b1 = 0
	ei = m.G1
	if ei == 2 {
		goto aL
	}
	e = h
	b2 = b1
	F = float64(0)
aM:
	ep = m.G1
	if ep == 2 {
		goto aN
	}
	I = b1
aO:
	ew = m.G1
	if ew != 0 {
		goto aP
	}
	a8 = base.B2i32(e == 0)
aQ:
	ex = m.G1
	if ex == 0 {
		goto aR
	}
	a9 = a8
aS:
	ez = m.G1
	b5 = 0
	if base.B2i32(ez == b5)|base.B2i32(I == b5) != 0 {
		goto aT
	}
aU:
	eB = m.G1
	if eB == 0 {
		goto aV
	}
	b6 = a9
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	J = b6
aY:
	eE = m.G1
	if eE == 0 {
		goto aZ
	}
a0:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(I == 1) != 0 {
		goto a1
	}
	bB = F
a2:
	eH = m.G1
	if eH == 0 {
		goto a3
	}
	bC = bB
a4:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(I == 2) != 0 {
		goto a5
	}
	bD = bC
a6:
	eK = m.G1
	if eK == 0 {
		goto a7
	}
	bE = bD
a8:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(I == 3) != 0 {
		goto a9
	}
ba:
	eN = m.G1
	if eN == 0 {
		goto bb
	}
	c1 = bE
bc:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(I == 4) != 0 {
		goto bd
	}
	b9 = e
be:
	eR = m.G1
	if eR == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ca = 1
	e1 = m.G1
	if e1 == ca {
		O = i
		P = g
		Q = aK
		R = p
		S = C
		T = u
		U = l
		V = n
		W = o
		aa = aT
		ab = r
		ae = k
		X = ca
		goto a
	}
	ax = ac
	goto D
aL:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	gk = *(*float64)(unsafe.Add(a, uint32(a7)+8))
	e = en
	b2 = eo
	F = gk
	goto aM
c:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ak
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = e
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = aj
	*(*float64)(unsafe.Add(a, uint32(ba)+8)) = aw
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	ac = float64(0)
	goto b
aN:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	I = ev
	goto aO
aP:
	a8 = b2
	goto aQ
aR:
	if a8 == 0 {
		goto bg
	}
bh:
	b3 = 0
	b4 = base.B2i32(e&1 == b3)
	if b4 == b3 {
		goto bi
	}
	a9 = b4
	goto aS
bg:
	ey = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		b6 = ey
		goto aW
	}
	goto bh
bi:
	ac = base.F64_convert_i32_s(e >> 1)
	goto b
aT:
	m.StepsLeft = b - 1
	Fn2312(m, e, 16795536)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		aj = a9
		aw = F
		ak = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	eD = *(*int32)(unsafe.Add(a, uint32(e)))
	J = eD&31 - 4
	goto aY
aZ:
	switch J {
	case 0:
		goto bj
	case 1:
		bE = F
		goto a8
	default:
		c1 = F
		goto bc
	case 6:
	case 11:
		bC = F
		goto a4
	}
	goto a0
bj:
	gl = *(*float64)(unsafe.Add(a, uint32(e+12)))
	ac = gl
	goto b
a1:
	m.StepsLeft = b - 1
	gm = Fn1575(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eG = m.G1
	if eG == b7 {
		aj = J
		aw = F
		ak = b7
		goto c
	}
	bB = gm
	goto a2
a3:
	ac = bB
	goto b
a5:
	m.StepsLeft = b - 1
	gn = Fn4389(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aj = J
		aw = bC
		ak = 2
		goto c
	}
	bD = gn
	goto a6
a7:
	ac = bD
	goto b
a9:
	m.StepsLeft = b - 1
	Fn2312(m, e, 16795536)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		aj = J
		aw = bE
		ak = 3
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b8 = 4
	m.StepsLeft = b - 1
	eP = Fn4368(m, e, b8, 16795536, 3505)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		aj = J
		aw = c1
		ak = b8
		goto c
	}
	b9 = eP
	goto be
bf:
	gp = *(*float64)(unsafe.Add(a, uint32(b9+12)))
	ac = gp
	goto b
E:
	cc = aK
	cV = aT
	goto J
F:
	cT = 0
	goto G
H:
	cU = -1
	goto I
K:
	m.StepsLeft = b - 1
	gh = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		O = i
		P = g
		Q = aM
		R = aN
		S = C
		T = u
		U = l
		V = n
		W = o
		aa = E
		ab = r
		ae = aW
		X = 2
		goto a
	}
	bx = gh
	goto L
M:
	aU = E + bx
	e6 = base.B2i32(uint64(aU) < uint64(E))
	if uint64(aU) < uint64(E) {
		goto bk
	}
	cW = aU
bl:
	cd = e6
	cX = cW
	cY = aU
	goto N
bk:
	cW = -1
	goto bl
P:
	cf = j + 20
	e8 = *(*int32)(unsafe.Add(a, uint32(cf)))
	aO = e8
	v = cf
	goto Q
R:
	if aO != 0 {
		bn = i
		aS = aO
		bo = bb
		bp = C
		bq = l
		br = n
		bs = o
		bA = by
		goto h
	}
	cg = 2
	w = j + 4
	q = c + 12
	D = cg
	x = i + 28
	y = i + 24
	z = base.B2i32(h == cg)
	goto S
U:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if fb&2 != 0 {
		al = w
		am = g
		an = bc
		ao = q
		N = D
		ap = v
		aq = x
		ar = y
		as = z
		au = s
		av = Z
		ay = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	fc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fc
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[65]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cj
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ck = fe + 32
	ff = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ff + 1
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci
	if int32(uint32(fd)>>3)&1 != 0 {
		goto bm
	}
	bd = ch
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	be = bd
	goto V
bm:
	bd = cj
	goto bn
W:
	bf = 0
	fh = m.G1
	if fh == 2 {
		goto bo
	}
	bg = 3661
	bh = c
	bi = 3662
	aP = c
	cl = bf
	cm = bf
bp:
	fs = m.G1
	if fs == 2 {
		goto bq
	}
	cn = bf
br:
	fz = m.G1
	if fz == 0 {
		goto bs
	}
	bk = cl
	bl = cm
bt:
	fB = m.G1
	cp = 0
	if base.B2i32(fB == cp)|base.B2i32(cn == cp) != 0 {
		goto bu
	}
	cq = aP
bv:
	fE = m.G1
	if fE == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fO = m.G1
	if fO == 1 {
		O = w
		P = g
		Q = be
		R = q
		S = D
		T = v
		U = x
		V = y
		W = z
		aa = s
		ab = Z
		ae = ad
		X = 3
		goto a
	}
	aQ = cr
	goto X
bo:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 24
	fl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	fn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bg = fm
	bh = fn
	bi = fo
	aP = fp
	cl = fr
	cm = fq
	goto bp
bx:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bk
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 24
	cr = 0
	goto k
bq:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cn = fy
	goto br
bs:
	fA = m.G0
	bj = fA - 16
	m.G0 = bj
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = co
	bk = co
	bl = bj
	goto bt
bu:
	m.StepsLeft = b - 1
	fC = Fn2425(m, bk, bg, bh, bi, aP)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		goto bx
	}
	cq = fC
	goto bv
bw:
	m.G0 = bl + 16
	cr = cq
	goto k
Y:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(A == 4) != 0 {
		goto by
	}
	at = Z
bz:
	fS = m.G1
	if fS == 0 {
		goto bA
	}
	cu = aQ
bB:
	cv = cu
	aV = at
	goto Z
by:
	m.StepsLeft = b - 1
	gi = Fn6326(m)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		O = w
		P = g
		Q = aQ
		R = q
		S = D
		T = v
		U = x
		V = y
		W = z
		aa = s
		ab = Z
		ae = ad
		X = 4
		goto a
	}
	at = gi
	goto bz
bA:
	ct = base.B2i32(uint64(s) <= uint64(at))
	if uint64(s) <= uint64(at) {
		cw = ct
		bz = at
		goto ab
	}
	cu = ct
	goto bB
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if bm == 0 {
		bc = bm
		Z = aV
		goto T
	}
	bn = w
	aS = bm
	bo = q
	bp = D
	bq = x
	br = y
	bs = z
	bA = aV
	goto h
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cx = base.B2i32(aR == 0)
	if aR == 0 {
		al = cx
		am = g
		an = aR
		ao = q
		N = D
		ap = v
		aq = x
		ar = y
		as = z
		au = s
		av = bz
		ay = ad
		goto d
	}
	cy = cx
	cz = aR
	goto ad
ae:
	fW = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bt = j + 24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	cA = fW + bu<<2
	fX = *(*int32)(unsafe.Add(a, uint32(cA)))
	bv = aS - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto bC
	}
	cC = cA
	cD = 0
bD:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cD
	cE = cC
	cF = bt
	cG = bv
	cH = bu
	cI = fX
	goto af
bC:
	cB = bu + 1
	fY = *(*int32)(unsafe.Add(a, uint32(j+16)))
	fZ = base.I32_rem_s(cB, fY)
	cC = cB
	cD = fZ
	goto bD
ag:
	m.G0 = c + 48
	m.StepsLeft = b
	return N
ai:
	f2 = *(*int32)(unsafe.Add(a, _consts[66]))
	bw = f2
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2269(m, bw, 16777599, 0)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		O = bw
		P = cK
		Q = cL
		R = cM
		S = cN
		T = cO
		U = cP
		V = cQ
		W = cR
		aa = cZ
		ab = c0
		ae = c2
		X = 5
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, b8, b9, ca, cb, cc, c, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, k, i, a2, at, au, av, aw, a3, a4, a5, a6, S, cp int32
	var cq, cr, cs, ct, cu, cv, j, cw, a7, a8, a9, ax, ba, cx, T, ay int32
	var az, aA, aB, cy, y, U, bb, bc, bd, aC, cz, be, aD, cA, aE, bf int32
	var cB, cC, aF, cD, bg, bh, bi, D, aG, z, A, f, cE, bj, bk, cF int32
	var cG, B, cH, bl, bm, cI, cJ, cK, V, W, cL, X, cM, cN, cO, cP int32
	var cQ, Y, cR, cS, cT, cU, Z, bn, bo, aH, cV, cW, cX, cY, cZ, c0 int32
	var c1, aI, c2, c3, bp, c4, aa, E, c5, bq, aJ, c6, c7, ab, c8, aK int32
	var c9, da, ac, db, aL, dc, dd, br, bs, de, bt, bu, bv, df, dg, dh int32
	var di, dj, dk, ad, dl, dm, dn, bw, bx, do, by, F, G, H, I, J int32
	var dp, l, n, o, aM, ae, af, ag, dq, dr, ah, ds, bz, bA, aN, dt int32
	var bB, K, L, N, O, du, dv, dw, bC, dx, dy, bD, dz, dA, aO, dB int32
	var bE, aP, aQ, aR, aS, dC, bF, dD, dE, bG, bH, bI, bJ, bK, dF, bL int32
	var bM, bN, aT, dG, bO, g, aU, ai, h, dH, dI, dJ, bP, bQ, dK, dL int32
	var aV, dM, bR, bS, bT, aW, C, dN, bU, dO, dP, P, dQ, dR, dS, bV int32
	var dT, dU, aj, ak, dV, al, dW, dX, dY, dZ, d0, am, d1, d2, d3, d4 int32
	var an, bW, bX, aX, d5, d6, d7, d8, d9, ea, eb, aY, ec, ed, bY, ee int32
	var ao, Q, ef, bZ, aZ, eg, eh, ap, ei, a0, ej, ek, aq, el, a1, em int32
	var en, b0, b1, eo, b2, b3, b4, ep, eq, er, es, et, eu, ar, ev, ew int32
	var ex, b5, ey, b6, as, p, R, ez, eA, eB, b7, eC, eD, q, r, s int32
	var t, u, v, w, x, eE, eF, eG, eH, eI, eJ, d, eK, eL, eM int32
	e = 0
	b8 = m.G1
	if b8 == 2 {
		goto j
	}
	k = l0
	i = l1
	a2 = e
	at = e
	au = e
	av = e
	aw = e
	a3 = e
	a4 = e
	a5 = e
	a6 = e
	S = e
k:
	cp = m.G1
	if cp == 2 {
		goto l
	}
	j = e
m:
	cw = m.G1
	if cw == 0 {
		goto n
	}
	T = a2
	ay = a3
	az = a4
	aA = a5
	aB = a6
o:
	cy = m.G1
	if cy == 0 {
		goto p
	}
	D = T
	aG = at
	z = au
	A = av
	f = aw
q:
	cE = m.G1
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(j == bj) != 0 {
		goto r
	}
	B = aG
s:
	cH = m.G1
	if cH == 0 {
		goto t
	}
	W = D
u:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	by = W
w:
	F = by
	G = B
	H = z
	I = A
	J = f
b:
	dp = m.G1
	if dp == 0 {
		goto x
	}
	l = H
	n = J
	o = S
y:
	aM = i
	ae = F
	af = G
	ag = I
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto z
	}
	ah = aM
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	K = ah
	L = ae
	N = af
	O = ag
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	bD = L
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aP = K
	aQ = bD
	aR = N
	aS = O
I:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	bG = aP
K:
	bH = bG
	bI = aQ
	bJ = aR
	bK = aS
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	g = bH
	aU = bI
	ai = bJ
	h = bK
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aW = aU
	C = ai
P:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	P = aW
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	ak = g
T:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
	b6 = ak
V:
	as = b6
	p = P
	R = C
c:
	ez = m.G1
	if ez == 0 {
		goto W
	}
d:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
j:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 48
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cd
	i = co
	a2 = ce
	at = cf
	au = cg
	av = ch
	aw = ci
	a3 = cj
	a4 = ck
	a5 = cl
	a6 = cm
	S = cn
	goto k
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = x
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 48
	m.StepsLeft = b
	return
l:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = cv
	goto m
n:
	a7 = 1
	a8 = i & a7
	a9 = a8 + a7
	ax = k + 160
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cx = a9 | ba&252
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(cx)
	T = base.B2i32(7 < uint32(i))
	ay = ax
	az = ba
	aA = a8
	aB = a9
	goto o
p:
	if T != 0 {
		F = T
		G = at
		H = au
		I = av
		J = aw
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+24)))
	U = *(*int32)(unsafe.Add(a, uint32(y+28)))
	bb = *(*int32)(unsafe.Add(a, uint32(U+180)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 0
	aC = base.B2i32(bc&8192 == bd)
	if aC == bd {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	be = cz
aa:
	if be == 0 {
		goto ab
	}
	bf = U + 160
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	cC = cB & 127
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(cC)
	aF = y + 16
	cD = *(*int32)(unsafe.Add(a, uint32(aF)))
	bg = cD | 2
	*(*int32)(unsafe.Add(a, uint32(aF))) = bg
	bh = aF
	bi = bg
ac:
	D = y
	aG = bh
	z = bi
	A = aC
	f = U
	goto q
Z:
	be = int32(uint32(bc)>>15) & 127
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aE = aD & (cA ^ -1)
	if aE != 0 {
		bh = aE
		bi = aD
		goto ac
	}
	F = y
	G = aE
	H = aD
	I = aC
	J = U
	goto b
r:
	bk = 1
	m.StepsLeft = b - 1
	cF = Fn6286(m, f, bk)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == bk {
		q = i
		r = D
		s = aG
		t = z
		u = A
		v = f
		w = S
		x = 0
		goto a
	}
	B = cF
	goto s
t:
	if B == 0 {
		goto ad
	}
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(f+248)))
	if cJ != 0 {
		goto af
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f+244)))
	V = cK
ag:
	if V == 2 {
		F = V
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	W = V
	goto u
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bm = *(*int32)(unsafe.Add(a, uint32(D+20)))
	cI = base.B2i32(bl&(bm^-1)&10 == 0)
	if bl&(bm^-1)&10 == 0 {
		F = cI
		G = B
		H = z
		I = A
		J = f
		goto b
	}
	goto ae
af:
	V = 2
	goto ag
v:
	X = 0
	cM = m.G1
	if cM == 2 {
		goto ah
	}
	Z = W
	bn = X
	bo = X
	aH = X
ai:
	cV = m.G1
	if cV == 2 {
		goto aj
	}
	aI = X
ak:
	c2 = m.G1
	if c2 == 0 {
		goto al
	}
	aa = bn
	E = bo
am:
	c5 = m.G1
	bq = 0
	if base.B2i32(c5 == bq)|base.B2i32(aI == bq) != 0 {
		goto an
	}
	ab = aa
ao:
	c8 = m.G1
	if c8 != 0 {
		goto ap
	}
	aK = base.B2i32(ab != 10)
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	ac = ab
as:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aI == 1) != 0 {
		goto at
	}
	br = ac
au:
	bs = br
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = 1
	do = m.G1
	if do == bx {
		q = i
		r = W
		s = B
		t = z
		u = A
		v = f
		w = S
		x = bx
		goto a
	}
	by = bw
	goto w
ah:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	cS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = cR
	bn = cU
	bo = cS
	aH = cT
	goto ai
g:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bv
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bu
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bw = 0
	goto f
aj:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aI = c1
	goto ak
al:
	c3 = m.G0
	bp = c3 - 16
	m.G0 = bp
	c4 = *(*int32)(unsafe.Add(a, _consts[67]))
	aa = c4
	E = bp
	goto am
an:
	aJ = 0
	m.StepsLeft = b - 1
	c6 = Fn7036(m, Z, aa, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		bt = aa
		bu = aH
		bv = aJ
		goto g
	}
	ab = c6
	goto ao
ap:
	aK = aH
	goto aq
ar:
	if aK != 0 {
		bs = ab
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	da = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = da
	goto as
at:
	aL = 1
	m.StepsLeft = b - 1
	dc = Fn6899(m, Z, ac, aL, E)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aL {
		bt = ac
		bu = aK
		bv = aL
		goto g
	}
	br = dc
	goto au
aw:
	m.G0 = E + 16
	bw = bs
	goto f
x:
	l = i & 4
	n = i & 2
	o = k + 24
	goto y
z:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aB != dr&3 {
		goto d
	}
	ah = base.B2i32(aA == 0)
	goto A
B:
	if ah != 0 {
		aP = ah
		aQ = ae
		aR = af
		aS = ag
		goto I
	}
	bz = k + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aN = bA + 176
	dt = *(*int32)(unsafe.Add(a, uint32(aN)))
	bB = dt + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB
	K = bz
	L = bA
	N = aN
	O = bB
	goto C
D:
	m.StepsLeft = b - 1
	Fn6295(m, L)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 2
		goto a
	}
	goto E
F:
	bC = 0
	m.StepsLeft = b - 1
	dx = Fn7965(m, bC, bC)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		q = K
		r = L
		s = N
		t = l
		u = O
		v = n
		w = o
		x = 3
		goto a
	}
	bD = dx
	goto G
H:
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	aO = dA + 176
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	bE = dB - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE
	bH = aO
	bI = bE
	bJ = N
	bK = O
	goto L
J:
	bF = 0
	m.StepsLeft = b - 1
	dD = Fn7965(m, bF, bF)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		q = aP
		r = aQ
		s = aR
		t = l
		u = aS
		v = n
		w = o
		x = 4
		goto a
	}
	bG = dD
	goto K
M:
	if l != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+180)))
	aT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if aT&8192 != 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bO = dG
ay:
	g = bL
	aU = bO
	ai = aT
	h = bM
	goto N
ax:
	bO = int32(uint32(aT)>>15) & 127
	goto ay
O:
	if aU == 0 {
		goto az
	}
	bQ = h + 160
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	dL = dK & 127
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(dL)
	aV = g + 16
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	bR = dM | 2
	*(*int32)(unsafe.Add(a, uint32(aV))) = bR
	bS = aV
	bT = bR
aA:
	aW = bS
	C = bT
	goto P
az:
	dI = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bP = dI & (dJ ^ -1)
	if bP != 0 {
		bS = bP
		bT = ai
		goto aA
	}
	as = g
	p = 0
	R = ai
	goto c
Q:
	bU = 1
	m.StepsLeft = b - 1
	dO = Fn6286(m, h, bU)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bU {
		q = g
		r = aW
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 5
		goto a
	}
	P = dO
	goto R
S:
	if P != 0 {
		goto aB
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dS = *(*int32)(unsafe.Add(a, uint32(g+20)))
	bV = dR & (dS ^ -1) & 10
	if bV == 0 {
		as = bV
		p = 0
		R = C
		goto c
	}
aB:
	dT = *(*int32)(unsafe.Add(a, uint32(h+248)))
	if dT != 0 {
		goto aC
	}
	dU = *(*int32)(unsafe.Add(a, uint32(h+244)))
	aj = dU
aD:
	if aj == 2 {
		as = aj
		p = P
		R = C
		goto c
	}
	ak = aj
	goto T
aC:
	aj = 2
	goto aD
U:
	al = 0
	dW = m.G1
	if dW == 2 {
		goto aE
	}
	an = ak
	bW = al
	bX = al
	aX = al
aF:
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	aY = al
aH:
	ec = m.G1
	if ec == 0 {
		goto aI
	}
	ao = bW
	Q = bX
aJ:
	ef = m.G1
	bZ = 0
	if base.B2i32(ef == bZ)|base.B2i32(aY == bZ) != 0 {
		goto aK
	}
	ap = ao
aL:
	ei = m.G1
	if ei != 0 {
		goto aM
	}
	a0 = base.B2i32(ap != 10)
aN:
	ej = m.G1
	if ej == 0 {
		goto aO
	}
	aq = ap
aP:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(aY == 1) != 0 {
		goto aQ
	}
	b0 = aq
aR:
	b1 = b0
aS:
	eo = m.G1
	if eo == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ey = m.G1
	if ey == 1 {
		q = ak
		r = P
		s = C
		t = l
		u = h
		v = n
		w = o
		x = 6
		goto a
	}
	b6 = b5
	goto V
aE:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = d1
	bW = d4
	bX = d2
	aX = d3
	goto aF
i:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b4
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b3
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
	b5 = 0
	goto h
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aY = eb
	goto aH
aI:
	ed = m.G0
	bY = ed - 16
	m.G0 = bY
	ee = *(*int32)(unsafe.Add(a, _consts[67]))
	ao = ee
	Q = bY
	goto aJ
aK:
	aZ = 0
	m.StepsLeft = b - 1
	eg = Fn7036(m, an, ao, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		b2 = ao
		b3 = aX
		b4 = aZ
		goto i
	}
	ap = eg
	goto aL
aM:
	a0 = aX
	goto aN
aO:
	if a0 != 0 {
		b1 = ap
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	ek = *(*int32)(unsafe.Add(a, _consts[68]))
	aq = ek
	goto aP
aQ:
	a1 = 1
	m.StepsLeft = b - 1
	em = Fn6899(m, an, aq, a1, Q)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == a1 {
		b2 = aq
		b3 = a0
		b4 = a1
		goto i
	}
	b0 = em
	goto aR
aT:
	m.G0 = Q + 16
	b5 = b1
	goto h
W:
	if n != 0 {
		aM = as
		ae = p
		af = R
		ag = h
		goto e
	}
	eA = base.B2i32(p == 0)
	if p == 0 {
		aM = eA
		ae = p
		af = R
		ag = h
		goto e
	}
	goto d
X:
	b7 = k + 160
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	eD = eC&252 | az&3
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eD)
	goto Y
}
func Fn6587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, dn, do, dp, dq, dr, J, ds, dt, du, dv, dw, g, i, bZ, b0 int32
	var Z, dx, dy, dz, dA, dB, dC, dD, h, dE, dF, bj, an, c, dG, b1 int32
	var b2, dH, ao, dI, b3, ap, dJ, dK, dL, dM, dN, K, dO, dP, dQ, dR int32
	var dS, dT, bk, L, aq, b4, ar, as, dU, dV, dW, dX, dY, dZ, d0, aa int32
	var d1, d2, at, au, E, d3, b5, d4, d5, b6, d6, d7, av, d8, b7, d9 int32
	var ea, bl, b8, eb, ec, b9, ca, ed, aw, ax, ay, ee, ef, eg, ab, eh int32
	var bm, ei, ej, az, ek, el, em, aA, en, cb, aB, aC, aD, aE, aF, eo int32
	var ep, eq, er, es, et, N, eu, ev, ew, cc, ex, aG, ey, O, ac, ez int32
	var eA, cd, eB, aH, eC, aI, j, eD, eE, eF, ce, k, bn, eG, eH, cf int32
	var eI, eJ, d, cg, ch, eK, ci, cj, ck, e, bo, eL, bp, eM, eN, eO int32
	var eP, eQ, bq, eR, eS, eT, aJ, P, cl, eU, eV, eW, eX, eY, eZ, e0 int32
	var cm, e1, e2, cn, Q, e3, co, e4, e5, z, e6, cp, cq, e7, e8, br int32
	var cr, aK, bs, ad, bt, cs, ct, e9, bu, fa, cu, bv, fb, fc, fd, fe int32
	var ff, fg, bw, fh, fi, fj, cv, fk, aL, fl, fm, aM, fn, ae, fo, fp int32
	var fq, fr, fs, t, ft, fu, fv, fw, fx, fy, fz, fA, fB, af, bx, by int32
	var bz, bA, bB, cw, bC, bD, fC, fD, fE, fF, fG, fH, fI, bE, fJ, fK int32
	var bF, A, fL, cx, fM, fN, bG, fO, cy, cz, F, cA, bH, bI, bJ, fP int32
	var fQ, bK, bL, bM, aN, bN, bO, fR, fS, cB, fT, cC, fU, cD, cE, cF int32
	var cG, fV, fW, fX, fY, fZ, f0, u, f1, f2, f3, cH, f4, R, f5, cI int32
	var f6, cJ, l, v, f7, ag, ah, f8, aO, S, f9, ga, gb, aP, gc, cK int32
	var cL, cM, aQ, gd, cN, ge, gf, gg, gh, gi, bP, gj, cO, gk, gl, gm int32
	var gn, gp, gq, gr, cP, gs, cQ, gt, aR, gu, cR, cS, gv, gw, w, gx int32
	var cT, cU, cV, gy, cW, gz, gA, gB, gC, gD, gE, gF, bQ, gG, gH, gI int32
	var bR, gJ, bS, gK, cX, cY, gL, cZ, aS, G, T, gM, c0, x, aT, gN int32
	var c1, c2, c3, bT, gO, aU, gP, gQ, gR, gS, gT, U, gU, gV, gW, gX int32
	var gY, gZ, bU, V, aV, c4, aW, aX, g0, g1, g2, g3, g4, g5, g6, ai int32
	var g7, g8, aY, aZ, H, g9, c5, ha, hb, c6, hc, hd, a0, he, c7, hf int32
	var hg, bV, c8, hh, hi, c9, da, hj, a1, a2, a3, hk, hl, hm, aj, hn int32
	var bW, ho, hp, a4, hq, hr, hs, a5, ht, db, a6, a7, a8, a9, ba, hu int32
	var hv, hw, hx, hy, hz, W, hA, hB, hC, dc, hD, dd, B, bb, hE, bc int32
	var hF, hG, hH, hI, de, bd, hJ, bX, hK, hL, be, hM, hN, hO, df, hP int32
	var n, o, p, q, r, hQ, hR, hS, hT, hU, hV, X, hW, hX, hY int32
	var hZ, f, ak, bf, dg, bg, dh, y, di, C, dj, dk, bh, bi, al, h0 int64
	var h1, I, dl, dm, D, bY, Y, s int64
	am = 0
	dn = m.G1
	if dn == 2 {
		goto t
	}
	g = l0
	i = l1
	bZ = am
	b0 = am
	Z = am
	f = 0
u:
	dx = m.G1
	if dx == 2 {
		goto v
	}
	h = am
w:
	dE = m.G1
	if dE == 0 {
		goto x
	}
	an = bZ
	c = b0
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	ao = an
A:
	dI = m.G1
	b3 = 0
	if base.B2i32(dI == b3)|base.B2i32(h == b3) != 0 {
		goto B
	}
	aG = g
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	O = aG
	ac = ao
f:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aH = O
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
	aI = ac
	j = Z
H:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	k = aH
	bn = aI
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	e = k
	bo = bn
N:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	aL = bo
P:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	aM = aL
	ak = f
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	R = aM
T:
	f5 = m.G1
	if f5 == 0 {
		goto U
	}
	l = e
	v = R
	y = ak
b:
	f7 = m.G1
	if f7 != 0 {
		goto V
	}
	di = base.I64_extend_i32_u(l)
W:
	ag = l
	ah = v
	C = di
c:
	f8 = m.G1
	if f8 == 0 {
		goto X
	}
	aO = ag
	S = ah
Y:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
aa:
	gb = m.G1
	if gb == 0 {
		goto ab
	}
	aP = aO
	bh = C
ac:
	gc = m.G1
	if gc == 0 {
		goto ad
	}
	aQ = aP
	al = bh
ae:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
	bS = S
ag:
	gK = m.G1
	if gK == 0 {
		aS = aQ
		G = bS
		T = j
		Y = al
		goto g
	}
	cX = aQ
	cY = bS
	bY = al
ah:
	gL = m.G1
	if gL != 0 {
		goto ai
	}
	cZ = base.I32_wrap_i64(bY)
aj:
	aS = cX
	G = cZ
	T = j
	Y = bY
g:
	gM = m.G1
	if gM == 0 {
		goto ak
	}
	x = aS
	aT = i
al:
	gN = m.G1
	if gN == 0 {
		goto am
	}
	bT = aT
an:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	dd = x
ap:
	B = dd
	bb = bT
h:
	hE = m.G1
	if hE != 0 {
		goto aq
	}
	bc = base.B2i32(B&1 == 0)
ar:
	hF = m.G1
	if bc|hF != 0 {
		goto as
	}
	bd = B >> 1
at:
	hJ = m.G1
	if hJ != 0 {
		goto au
	}
	bX = base.B2i32(uint32(bd) < 64)
av:
	hK = m.G1
	if hK == 0 {
		goto aw
	}
	be = bd
ax:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(h == 9) != 0 {
		goto ay
	}
az:
	hO = m.G1
	if hO == 0 {
		goto aA
	}
	df = be
aB:
	hP = m.G1
	if hP == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 28
	dr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hZ = *(*int64)(unsafe.Add(a, uint32(J)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = ds
	i = dw
	bZ = dt
	b0 = du
	Z = dv
	f = hZ
	goto u
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = r
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = q
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 28
	m.StepsLeft = b
	return 0
v:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	h = dD
	goto w
x:
	dF = m.G0
	bj = dF - 48
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+28)) = g
	an = base.B2i32(g == 0)
	c = bj
	goto y
z:
	if an != 0 {
		O = g
		ac = an
		goto f
	}
	b1 = g & 3
	if b1 != 0 {
		O = g
		ac = b1
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	dH = base.B2i32(b2&31 != 5)
	if b2&31 != 5 {
		O = g
		ac = dH
		goto f
	}
	ao = 1
	goto A
B:
	ap = 0
	dJ = m.G1
	if dJ == 2 {
		goto aD
	}
	bk = g
	L = 10
	aq = 1
	b4 = ap
	ar = ap
	as = ap
aE:
	dU = m.G1
	if dU == 2 {
		goto aF
	}
	aa = ap
aG:
	d1 = m.G1
	if d1 == 0 {
		goto aH
	}
	au = bk
	E = b4
aI:
	d3 = m.G1
	b5 = 0
	if base.B2i32(d3 == b5)|base.B2i32(aa == b5) != 0 {
		goto aJ
	}
	b6 = au
aK:
	d6 = m.G1
	if d6 == 0 {
		goto aL
	}
	av = b6
aM:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aa == 1) != 0 {
		goto aN
	}
aO:
	ea = m.G1
	if ea == 0 {
		goto aP
	}
	aw = av
	ax = ar
	ay = as
aQ:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aa == 2) != 0 {
		goto aR
	}
	ab = aw
aS:
	eh = m.G1
	if eh != 0 {
		goto aT
	}
	bm = base.B2i32(aq == 0)
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	az = ab
aW:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aa == 3) != 0 {
		goto aX
	}
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	aA = az
k:
	en = m.G1
	if en == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ex = m.G1
	if ex == 1 {
		n = g
		o = i
		p = ao
		q = Z
		s = f
		r = 0
		goto a
	}
	aG = cc
	goto C
aD:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	dP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bk = dO
	L = dT
	aq = dP
	b4 = dQ
	ar = dR
	as = dS
	goto aE
d:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = aF
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aE
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 24
	cc = 0
	goto l
aF:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aa = d0
	goto aG
aH:
	d2 = m.G0
	at = d2 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	au = at + 12
	E = at
	goto aI
aJ:
	m.StepsLeft = b - 1
	d4 = Fn5880(m, au)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aB = au
		aC = L
		aD = ar
		aE = as
		aF = 0
		goto d
	}
	b6 = d4
	goto aK
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = d7
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5884(m, av)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	d9 = m.G1
	if d9 == b7 {
		aB = av
		aC = L
		aD = ar
		aE = as
		aF = b7
		goto d
	}
	goto aO
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b8 = bl + 16
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	if eb&32 != 0 {
		goto a1
	}
	b9 = b8
a2:
	if aq != 0 {
		goto a3
	}
	ca = E + 8
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	aw = ed
	ax = b9
	ay = ca
	goto aQ
a1:
	ec = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = ec
	goto a2
a3:
	ca = 0
	goto a4
aR:
	m.StepsLeft = b - 1
	ef = Fn1558(m, ax, aw, ay, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aB = aw
		aC = L
		aD = ax
		aE = ay
		aF = 2
		goto d
	}
	ab = ef
	goto aS
aT:
	bm = L
	goto aU
aV:
	if bm != 0 {
		aA = ab
		goto k
	}
	if ab != 2 {
		aA = ab
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(E)+12))
	az = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1563(m, az)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aB = az
		aC = bm
		aD = ax
		aE = ay
		aF = 3
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	m.G0 = E + 16
	if aA == 2 {
		goto a5
	}
	cb = aA
a6:
	cc = cb
	goto l
a5:
	cb = 1
	goto a6
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	aS = aG
	G = ao
	T = Z
	Y = f
	goto g
E:
	m.StepsLeft = b - 1
	eA = Fn6500(m, O)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eB = m.G1
	if eB == cd {
		n = O
		o = i
		p = ac
		q = Z
		s = f
		r = cd
		goto a
	}
	aH = eA
	goto F
G:
	aI = c + 28
	j = c + 24
	goto H
I:
	m.StepsLeft = b - 1
	Fn6574(m, aH, 3, aI, j)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		n = aH
		o = i
		p = aI
		q = j
		s = f
		r = 2
		goto a
	}
	goto J
K:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = ce
	bn = base.B2i32(ce == 0)
	goto L
M:
	if bn != 0 {
		d = k
		goto i
	}
	if k&3 != 0 {
		d = k
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if eH&31 != 15 {
		d = k
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k+16)))
	eI = base.B2i32(cf != 3)
	if cf != 3 {
		l = k
		v = eI
		y = f
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = eJ
i:
	cg = 0
	ch = base.B2i32(d&1 == cg)
	if ch == cg {
		goto a7
	}
	eK = base.B2i32(d == 0)
	if d == 0 {
		l = d
		v = eK
		y = f
		goto b
	}
	ci = d & 2
	if ci != 0 {
		l = d
		v = ci
		y = f
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = base.B2i32(cj&31 != 10)
	if cj&31 != 10 {
		l = d
		v = ck
		y = f
		goto b
	}
	e = d
	bo = ck
	goto N
a7:
	ag = d
	ah = ch
	C = base.I64_extend_i32_s(d)
	goto c
O:
	bp = 0
	eM = m.G1
	if eM == 2 {
		goto a8
	}
	aJ = e
	P = bp
	cl = bp
a9:
	eU = m.G1
	if eU == 2 {
		goto ba
	}
	cm = bp
bb:
	e1 = m.G1
	if e1 == 0 {
		goto bc
	}
	Q = cl
bd:
	e3 = m.G1
	co = 0
	if base.B2i32(e3 == co)|base.B2i32(cm == co) != 0 {
		goto be
	}
	z = aJ
bf:
	e6 = m.G1
	if e6 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fk = m.G1
	if fk == 1 {
		n = e
		o = i
		p = bo
		q = j
		s = f
		r = 3
		goto a
	}
	aL = cv
	goto P
a8:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	eS = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aJ = eR
	P = eT
	cl = eS
	goto a9
bh:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aJ
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Q
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	cv = 0
	goto m
ba:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cm = e0
	goto bb
bc:
	e2 = m.G0
	cn = e2 - 16
	m.G0 = cn
	Q = cn
	goto bd
be:
	m.StepsLeft = b - 1
	e4 = Fn4372(m, aJ)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bh
	}
	z = e4
	goto bf
bg:
	if z&1 != 0 {
		goto bi
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if cq&16384 == 0 {
		goto bj
	}
	br = z + 12
	cr = int32(uint32(cq)>>15) & 511
bk:
	aK = br
	bs = cr<<2 + br
bl:
	ad = bs
	bt = aK - bs
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(aK) {
		goto bn
	}
	cs = 4
	ct = ad - cs
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e9 == 0 {
		ad = ct
		bt = bt + cs
		goto bm
	}
bn:
	if ad == aK {
		goto bo
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	cu = base.I32_clz(fa)
	if P != 0 {
		goto bp
	}
bq:
	bv = 0 - (bt + int32(uint32(cu)>>3))
n:
	m.G0 = Q + 16
	cv = bv
	goto m
bi:
	cp = z >> 31
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = z>>1 ^ cp - cp
	aK = Q + 12
	bs = Q + 16
	goto bl
bj:
	e7 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	e8 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	br = e7
	cr = e8
	goto bk
bo:
	bu = 0
	if P == bu {
		bv = bu
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	bv = bu
	goto n
bp:
	*(*int32)(unsafe.Add(a, uint32(P))) = cu & 7
	goto bq
Q:
	fm = base.B2i32(8 < uint32(aL))
	if 8 < uint32(aL) {
		l = e
		v = fm
		y = f
		goto b
	}
	aM = c + 40
	ak = 1
	goto R
S:
	ae = 0
	fo = m.G1
	if fo == 2 {
		goto br
	}
	af = e
	bx = aM
	by = 1
	bz = 8
	bA = ae
	bB = 64
	cw = ae
	bC = ae
	bD = ae
bs:
	fC = m.G1
	if fC == 2 {
		goto bt
	}
	bE = ae
bu:
	fJ = m.G1
	if fJ == 0 {
		goto bv
	}
	A = cw
bw:
	fL = m.G1
	cx = 0
	if base.B2i32(fL == cx)|base.B2i32(bE == cx) != 0 {
		goto bx
	}
	bG = af
by:
	fO = m.G1
	if fO == 0 {
		goto bz
	}
	aN = bG
	bN = bC
	bO = bD
bA:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bE == 1) != 0 {
		goto bB
	}
	cC = aN
bC:
	fU = m.G1
	if fU == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f4 = m.G1
	if f4 == 1 {
		n = e
		o = i
		p = aM
		q = j
		s = ak
		r = 4
		goto a
	}
	R = cH
	goto T
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 36
	fs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	fu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(t)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = ft
	bx = fB
	by = fu
	bz = fv
	bA = fw
	bB = fx
	cw = fy
	bC = fz
	bD = fA
	goto bs
p:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cG
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = cE
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cF
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 36
	cH = 0
	goto o
bt:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bE = fI
	goto bu
bv:
	fK = m.G0
	bF = fK - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = af
	A = bF
	goto bw
bx:
	m.StepsLeft = b - 1
	fM = Fn4372(m, af)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cD = af
		cE = bC
		cF = bD
		cG = 0
		goto p
	}
	bG = fM
	goto by
bz:
	cy = A + 12
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = bG
	cz = 1
	F = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if F&cz != 0 {
		goto bE
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if bI&8192 != 0 {
		goto bF
	}
	bJ = -1
bG:
	if bI&16384 == 0 {
		goto bH
	}
	bK = int32(uint32(bI)>>15) & 511
	bL = bJ
	bM = F + 12
q:
	aN = bM
	bN = bK
	bO = bL
	goto bA
bE:
	cA = 1
	bH = F >> 31
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = F>>(uint(cA)%32) ^ bH - bH
	bK = cz
	bL = bH | cA
	bM = A + 8
	goto q
bF:
	bJ = 1
	goto bG
bH:
	fP = *(*int32)(unsafe.Add(a, uint32(F+12)))
	fQ = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bK = fP
	bL = bJ
	bM = fQ
	goto q
bB:
	m.StepsLeft = b - 1
	fS = Fn1549(m, bO, aN, bN, bx, by, bz, bA, bB)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fT = m.G1
	if fT == cB {
		cD = aN
		cE = bN
		cF = bO
		cG = cB
		goto p
	}
	cC = fS
	goto bC
bD:
	m.G0 = A + 16
	cH = cC
	goto o
U:
	switch R + 1 {
	case 0:
		goto bI
	case 1:
		ag = e
		ah = R
		C = ak
		goto c
	default:
	}
	f6 = base.B2i32(R != 1)
	if R != 1 {
		l = e
		v = f6
		y = ak
		goto b
	}
	bg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cJ = base.B2i32(4611686018427387903 < uint64(bg))
	if 4611686018427387903 < uint64(bg) {
		l = e
		v = cJ
		y = bg
		goto b
	}
	dh = 1
	ag = e
	ah = cJ
	C = bg<<(uint(dh)%64) | dh
	goto c
bI:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	cI = base.B2i32(4611686018427387904 < uint64(bf))
	if 4611686018427387904 < uint64(bf) {
		l = e
		v = cI
		y = bf
		goto b
	}
	dg = 1
	ag = e
	ah = cI
	C = dg - bf<<(uint(dg)%64)
	goto c
V:
	di = y
	goto W
X:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	dj = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c))) = dj
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dj
	aO = c + 16
	S = c + 8
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6485(m, aO, S, c)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		n = aO
		o = i
		p = S
		q = j
		s = C
		r = 5
		goto a
	}
	goto aa
ab:
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aP = base.B2i32(dk&1 == 0)
	bh = dk
	goto ac
ad:
	if aP != 0 {
		cX = aP
		cY = S
		bY = bh
		goto ah
	}
	bi = bh >> 1
	cK = base.B2i32(2147483647 < uint64(bi+1073741824))
	if cK != 0 {
		aQ = cK
		al = bi
		goto ae
	}
	cL = 1
	cM = base.I32_wrap_i64(bi) << (uint(cL) % 32)
	aS = cM
	G = cM | cL
	T = j
	Y = bi
	goto g
af:
	cN = 0
	ge = m.G1
	if ge == 2 {
		goto bJ
	}
	I = al
	cO = cN
	dl = 0
bK:
	gk = m.G1
	if gk == 2 {
		goto bL
	}
	cP = cN
bM:
	gs = m.G1
	if gs == 0 {
		goto bN
	}
	aR = cO
	D = dl
bO:
	gu = m.G1
	cR = 0
	if base.B2i32(gu == cR)|base.B2i32(cP == cR) != 0 {
		goto bP
	}
	w = aR
bQ:
	gx = m.G1
	if gx == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gJ = m.G1
	if gJ == 1 {
		n = aQ
		o = i
		p = S
		q = j
		s = al
		r = 6
		goto a
	}
	bS = bR
	goto ag
bJ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(gi)))
	h0 = *(*int64)(unsafe.Add(a, uint32(bP)))
	h1 = *(*int64)(unsafe.Add(a, uint32(bP)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	I = h0
	cO = gj
	dl = h1
	goto bK
bS:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = 0
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = I
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(bQ)+12)) = D
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 20
	bR = 0
	goto j
bL:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cP = gr
	goto bM
bN:
	if !(uint64(I+1073741824) <= 2147483647) {
		dm = I >> 63
		gt = *(*int32)(unsafe.Add(a, _consts[33]))
		aR = gt
		D = dm ^ I - dm
		goto bO
	}
	cQ = 1
	bR = base.I32_wrap_i64(I)<<(uint(cQ)%32) | cQ
	goto j
bP:
	cS = 1
	m.StepsLeft = b - 1
	gv = Fn1529(m, aR, 2, cS)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == cS {
		goto bS
	}
	w = gv
	goto bQ
bR:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if cT&16384 != 0 {
		goto bT
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int64)(unsafe.Add(a, uint32(gy))) = D
	if 4294967296 <= uint64(D) {
		goto bU
	}
	cW = base.B2i32(base.I32_wrap_i64(D) != 0)
bV:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = cW
bW:
	if I < 0 {
		goto bX
	}
bY:
	bR = w
	goto j
bT:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = D
	if base.I32_wrap_i64(D) != 0 {
		goto bZ
	}
	cU = 0
b0:
	if 4294967296 <= uint64(D) {
		goto b1
	}
	cV = cU
b2:
	*(*int32)(unsafe.Add(a, uint32(w))) = cT&-16744449 | cV
	goto bW
bZ:
	cU = 32768
	goto b0
b1:
	cV = 65536
	goto b2
bU:
	cW = 2
	goto bV
bX:
	gz = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = gz & -8193
	goto bY
ai:
	cZ = cY
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = c0
	aT = base.B2i32(c0 == 0)
	goto al
am:
	if aT != 0 {
		B = x
		bb = aT
		goto h
	}
	c1 = x & 3
	if c1 != 0 {
		B = x
		bb = c1
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	c3 = base.B2i32(c2&31 != 5)
	if c2&31 != 5 {
		B = x
		bb = c3
		goto h
	}
	bT = c3
	goto an
ao:
	aU = 0
	gP = m.G1
	if gP == 2 {
		goto b3
	}
	bU = x
	V = 10
	aV = 1
	c4 = aU
	aW = aU
	aX = aU
b4:
	g0 = m.G1
	if g0 == 2 {
		goto b5
	}
	ai = aU
b6:
	g7 = m.G1
	if g7 == 0 {
		goto b7
	}
	aZ = bU
	H = c4
b8:
	g9 = m.G1
	c5 = 0
	if base.B2i32(g9 == c5)|base.B2i32(ai == c5) != 0 {
		goto b9
	}
	c6 = aZ
ca:
	hc = m.G1
	if hc == 0 {
		goto cb
	}
	a0 = c6
cc:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(ai == 1) != 0 {
		goto cd
	}
ce:
	hg = m.G1
	if hg == 0 {
		goto cf
	}
	a1 = a0
	a2 = aW
	a3 = aX
cg:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(ai == 2) != 0 {
		goto ch
	}
	aj = a1
ci:
	hn = m.G1
	if hn != 0 {
		goto cj
	}
	bW = base.B2i32(aV == 0)
ck:
	ho = m.G1
	if ho == 0 {
		goto cl
	}
	a4 = aj
cm:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(ai == 3) != 0 {
		goto cn
	}
co:
	hs = m.G1
	if hs == 0 {
		goto cp
	}
	a5 = a4
r:
	ht = m.G1
	if ht == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hD = m.G1
	if hD == 1 {
		n = x
		o = bT
		p = G
		q = T
		s = Y
		r = 7
		goto a
	}
	dd = dc
	goto ap
b3:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 24
	gT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(U)))
	gV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(U)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bU = gU
	V = gZ
	aV = gV
	c4 = gW
	aW = gX
	aX = gY
	goto b4
e:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = ba
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = a6
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = a9
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 24
	dc = 0
	goto s
b5:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	ai = g6
	goto b6
b7:
	g8 = m.G0
	aY = g8 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bU
	aZ = aY + 12
	H = aY
	goto b8
b9:
	m.StepsLeft = b - 1
	ha = Fn5880(m, aZ)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		a6 = aZ
		a7 = V
		a8 = aW
		a9 = aX
		ba = 0
		goto e
	}
	c6 = ha
	goto ca
cb:
	hd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a0 = hd
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5884(m, a0)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hf = m.G1
	if hf == c7 {
		a6 = a0
		a7 = V
		a8 = aW
		a9 = aX
		ba = c7
		goto e
	}
	goto ce
cf:
	bV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c8 = bV + 16
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	if hh&32 != 0 {
		goto cr
	}
	c9 = c8
cs:
	if aV != 0 {
		goto ct
	}
	da = H + 8
cu:
	hj = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	a1 = hj
	a2 = c9
	a3 = da
	goto cg
cr:
	hi = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = hi
	goto cs
ct:
	da = 0
	goto cu
ch:
	m.StepsLeft = b - 1
	hl = Fn1558(m, a2, a1, a3, 0, V, 7)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		a6 = a1
		a7 = V
		a8 = a2
		a9 = a3
		ba = 2
		goto e
	}
	aj = hl
	goto ci
cj:
	bW = V
	goto ck
cl:
	if bW != 0 {
		a5 = aj
		goto r
	}
	if aj != 2 {
		a5 = aj
		goto r
	}
	hp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a4 = hp
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1563(m, a4)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		a6 = a4
		a7 = bW
		a8 = a2
		a9 = a3
		ba = 3
		goto e
	}
	goto co
cp:
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.G0 = H + 16
	if a5 == 2 {
		goto cv
	}
	db = a5
cw:
	dc = db
	goto s
cv:
	db = 1
	goto cw
aq:
	bc = bb
	goto ar
as:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 8) != 0 {
		goto cx
	}
	de = B
cy:
	bd = de
	goto at
cx:
	m.StepsLeft = b - 1
	hH = Fn4175(m, B)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		n = B
		o = bc
		p = G
		q = T
		s = Y
		r = 8
		goto a
	}
	de = hH
	goto cy
au:
	bX = bc
	goto av
aw:
	if bX != 0 {
		df = bd
		goto aB
	}
	hL = *(*int32)(unsafe.Add(a, _consts[21]))
	be = hL
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2269(m, be, 16864343, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		n = be
		o = bX
		p = G
		q = T
		s = Y
		r = 9
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.G0 = c + 48
	m.StepsLeft = b
	return df
}
func Fn6738(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, da, db, dc, dd, de, r, df, dg, dh, di, dj, dk, dl, s, E int32
	var bS, bT, a4, bU, p, dm, dn, do, dp, dq, dr, ds, e, dt, du, bV int32
	var c, ab, ac, dv, dw, a5, dx, a6, F, bW, ad, a7, d, G, x, dy int32
	var bX, dz, dA, q, dB, bY, a8, dC, H, dD, dE, dF, dG, dH, I, dI int32
	var dJ, dK, dL, dM, ae, bZ, a9, b0, ba, dN, dO, dP, dQ, dR, dS, dT int32
	var bb, dU, dV, b1, dW, af, t, dX, ag, dY, b2, dZ, b3, d0, d1, d2 int32
	var d3, b4, b5, ah, bc, bd, d4, d5, d6, ai, d7, b6, d8, b7, d9, ea int32
	var eb, b8, b9, ca, cb, ec, ed, ee, ef, eg, eh, J, ei, ej, ek, cc int32
	var cd, el, u, em, en, K, be, aj, eo, ce, cf, cg, L, N, O, ch int32
	var ak, ep, eq, P, er, ci, Q, cj, ck, cl, cm, cn, al, co, cp, cq int32
	var cr, cs, ct, am, bf, bg, bh, es, cu, et, eu, bi, ev, bj, bk, bl int32
	var an, ew, bm, cv, ex, R, ao, ap, aq, ar, as, ey, cw, ez, eA, cx int32
	var bn, at, au, av, aw, eB, eC, y, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ax, eL, eM, eN, eO, eP, eQ, eR, eS, cy, eT, eU, cz, eV, eW, eX int32
	var eY, eZ, e0, cA, e1, e2, e3, e4, e5, cB, e6, ay, e7, e8, cC, e9 int32
	var fa, fb, fc, fd, az, fe, ff, fg, fh, aA, aB, aC, cD, fi, fj, fk int32
	var fl, fm, fn, fo, aD, fp, fq, bo, S, fr, cE, fs, ft, bp, fu, fv int32
	var aE, aF, fw, fx, cF, fy, bq, fz, fA, fB, br, bs, bt, fC, fD, fE int32
	var fF, fG, fH, aG, fI, fJ, fK, fL, fM, z, bu, aH, aI, aJ, aK, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, aL, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var cG, f3, f4, cH, f5, f6, f7, f8, f9, ga, cI, gb, gc, gd, ge, gf int32
	var cJ, gg, bv, gh, aM, gi, cK, gj, gk, gl, gm, gn, aN, gp, gq, gr int32
	var gs, aO, aP, aQ, cL, gt, gu, gv, gw, gx, gy, gz, aR, gA, gB, bw int32
	var T, gC, cM, gD, gE, bx, gF, gG, gH, aS, aT, gI, gJ, cN, gK, by int32
	var gL, gM, gN, bz, bA, bB, gO, gP, gQ, gR, gS, gT, aU, gU, gV, gW int32
	var gX, gY, aV, bC, f, bD, aW, bE, bF, gZ, A, g0, g1, g2, g3, g4 int32
	var U, g5, g6, g7, g8, g9, cO, cP, cQ, bG, aX, ha, hb, hc, hd, he int32
	var hf, hg, aY, hh, hi, cR, hj, hk, V, aZ, a0, hl, cS, hm, cT, hn int32
	var ho, bH, hp, a1, hq, cU, a2, hr, hs, cV, ht, W, hu, cW, cX, bI int32
	var bJ, hv, hw, hx, cY, hy, cZ, hz, bK, bL, bM, bN, hA, hB, hC, hD int32
	var hE, hF, X, hG, hH, hI, c0, hJ, B, hK, hL, bO, c1, Y, c2, c3 int32
	var hM, hN, hO, Z, a3, hP, hQ, hR, c4, hS, hT, c5, hU, bP, bQ, aa int32
	var c6, c7, hV, hW, bR, c8, c9, hX, C, D, hY, g, h, i, j, k int32
	var l, n, o, hZ, h0, h1, h2, h3, h4, v, h5, h6, h7 int32
	w = 0
	da = m.G1
	if da == 2 {
		goto n
	}
	s = l0
	E = l1
	bS = w
	bT = w
	a4 = w
	bU = w
	p = w
o:
	dm = m.G1
	if dm == 2 {
		goto p
	}
	e = w
q:
	dt = m.G1
	if dt == 0 {
		goto r
	}
	c = bS
	ab = bT
	ac = bU
s:
	dv = m.G1
	if dv == 0 {
		goto t
	}
	ad = s
	a7 = E
	d = ab
	G = a4
	x = ac
u:
	dy = m.G1
	bX = 0
	if base.B2i32(dy == bX)|base.B2i32(e == bX) != 0 {
		goto v
	}
	q = ad
w:
	dB = m.G1
	if dB == 0 {
		goto x
	}
	a8 = a7
y:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	u = G
A:
	em = m.G1
	if em == 0 {
		goto B
	}
	ce = q
	cf = a8
	cg = x
	L = p
C:
	N = ce
	O = cf
	ch = u
	ak = cg
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = m.G1
	if ep == 0 {
		goto E
	}
	P = ch
F:
	er = m.G1
	if er == 0 {
		goto G
	}
	am = N
	bf = O
	bg = P
	bh = ak
H:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bi = bh
J:
	ev = m.G1
	if ev == 0 {
		C = c
		D = bi
		goto b
	}
	bj = am
	bk = bf
	bl = bg
	an = bi
K:
	ew = m.G1
	if ew == 0 {
		goto L
	}
	cv = bk
M:
	ex = m.G1
	if ex == 0 {
		C = c
		D = an
		goto b
	}
	R = bj
	ao = cv
	ap = d
	aq = bl
	ar = an
	as = L
f:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
O:
	eA = m.G1
	if eA == 0 {
		goto P
	}
	cx = R
	bn = ao
	at = ap
	au = aq
	av = ar
	aw = as
Q:
	eB = m.G1
	if eB == 0 {
		goto R
	}
	y = cx
S:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	ay = bn
U:
	e7 = m.G1
	if e7 == 0 {
		goto V
	}
W:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	fM = m.G1
	if fM == 0 {
		goto Z
	}
	z = y
	bu = ay
	aH = at
	aI = au
	aJ = av
	aK = aw
aa:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
	bv = bu
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	aM = bv
ae:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	gY = m.G1
	if gY == 0 {
		goto ah
	}
	aV = z
	bC = aM
	f = c
	bD = aH
	aW = aI
	bE = aJ
	bF = aK
ai:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	B = bE
ak:
	hK = m.G1
	hL = m.G1
	if hL != 0 {
		goto al
	}
	bO = base.B2i32(aV == 0)
am:
	if bO != 0 {
		goto an
	}
	c1 = 1
ao:
	if c1 != 0 {
		goto ap
	}
aq:
	hT = m.G1
	if hT == 0 {
		goto ar
	}
as:
	C = f
	D = B
b:
	hY = m.G1
	if hY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 28
	de = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	dg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = df
	E = dl
	bS = dg
	bT = dh
	a4 = di
	bU = dj
	p = dk
	goto o
a:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = o
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 28
	m.StepsLeft = b
	return 0
p:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto q
r:
	du = m.G0
	bV = du + -64
	m.G0 = bV
	c = bV
	ab = base.B2i32(s <= 0)
	ac = 1
	goto s
t:
	if ab != 0 {
		R = s
		ao = E
		ap = ab
		aq = a4
		ar = ac
		as = p
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dw
	a5 = base.B2i32(s == 1)
	if a5 == 0 {
		goto au
	}
	a6 = 2
	F = ac
av:
	bW = base.B2i32(F == 0)
	if F == 0 {
		R = s
		ao = bW
		ap = a6
		aq = a5
		ar = F
		as = p
		goto f
	}
	ad = c + 44
	a7 = bW
	d = a6
	G = a5
	x = F
	goto u
au:
	dx = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a6 = dx
	F = base.B2i32(s == 2)
	goto av
v:
	m.StepsLeft = b - 1
	dz = Fn6230(m, ad)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		g = ad
		h = a7
		i = c
		j = d
		k = G
		l = x
		n = p
		o = 0
		goto a
	}
	q = dz
	goto w
x:
	bY = base.B2i32(q == 0)
	if q == 0 {
		cx = q
		bn = bY
		at = d
		au = G
		av = x
		aw = p
		goto Q
	}
	a8 = bY
	goto y
z:
	H = 0
	dD = m.G1
	if dD == 2 {
		goto aw
	}
	ae = q
	bZ = H
	a9 = H
	b0 = H
	ba = H
ax:
	dN = m.G1
	if dN == 2 {
		goto ay
	}
	bb = H
az:
	dU = m.G1
	if dU == 0 {
		goto aA
	}
	af = bZ
	t = b0
aB:
	dX = m.G1
	if dX == 0 {
		goto aC
	}
	ag = af
aD:
	dY = m.G1
	b2 = 0
	if base.B2i32(dY == b2)|base.B2i32(bb == b2) != 0 {
		goto aE
	}
aF:
	b3 = ag
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	ah = b3
	bc = a9
	bd = ba
aI:
	d4 = m.G1
	if d4 == 0 {
		goto aJ
	}
	b6 = bd
aK:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(bb == 1) != 0 {
		goto aL
	}
aM:
	ea = m.G1
	if ea == 0 {
		goto aN
	}
g:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = 1
	el = m.G1
	if el == cd {
		g = q
		h = a8
		i = c
		j = d
		k = G
		l = x
		n = p
		o = cd
		goto a
	}
	u = cc
	goto A
aw:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ae = dI
	bZ = dJ
	a9 = dM
	b0 = dK
	ba = dL
	goto ax
i:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = cb
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ae
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b9
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	cc = 0
	goto h
ay:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bb = dT
	goto az
aA:
	dV = m.G0
	b1 = dV - 16
	m.G0 = b1
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	af = dW
	t = b1
	goto aB
aC:
	if af != 0 {
		b3 = af
		goto aG
	}
	ag = t + 8
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7357(m, ag)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		b8 = ag
		b9 = a9
		ca = ba
		cb = 0
		goto i
	}
	goto aF
aH:
	d1 = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	d2 = Fn6247(m, d1, ae, t+12)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, _consts[36]))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d2 != 0 {
		goto aP
	}
	b5 = 0
aQ:
	ah = b5
	bc = b4
	bd = d3
	goto aI
aP:
	b5 = b4
	goto aQ
aJ:
	if bd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d5 = Fn4913(m)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		ai = 0
		goto j
	}
	if ah == 0 {
		ai = 1
		goto j
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc+8))))
	ai = d6 ^ 1
j:
	d7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if d7 == 0 {
		goto aR
	}
aS:
	if ai&1 == 0 {
		goto g
	}
	b6 = ai
	goto aK
aR:
	m.StepsLeft = b - 1
	Fn7360(m, t+8)
	a = m.M
	b = m.StepsLeft
	goto aS
aL:
	m.StepsLeft = b - 1
	Fn6718(m, ae)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	d9 = m.G1
	if d9 == b7 {
		b8 = ah
		b9 = bc
		ca = b6
		cb = b7
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = t + 16
	cc = ah
	goto h
B:
	en = base.B2i32(u == 0)
	if u == 0 {
		z = q
		bu = en
		aH = d
		aI = u
		aJ = x
		aK = p
		goto aa
	}
	K = 2
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = *(*int32)(unsafe.Add(a, uint32(be+28)))
	eo = base.B2i32(d == K)
	if d == K {
		aV = aj
		bC = eo
		f = c
		bD = d
		aW = u
		bE = K
		bF = be
		goto ai
	}
	if aj == 0 {
		C = c
		D = K
		goto b
	}
	ce = aj
	cf = aj
	cg = K
	L = be
	goto C
E:
	eq = *(*int32)(unsafe.Add(a, uint32(O+8)))
	P = base.B2i32(d != eq)
	goto F
G:
	if P != 0 {
		bj = N
		bk = O
		bl = P
		an = ak
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	ci = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ci == 0 {
		goto aT
	}
	cr = ci
	cs = P
	ct = ak
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	am = c + 32
	bf = cr
	bg = cs
	bh = ct
	goto H
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	Q = N
	cj = c + 60
	ck = c + 48
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cl == 0 {
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cm
	m.StepsLeft = b - 1
	Fn2888(m, Q)
	a = m.M
	b = m.StepsLeft
	cn = cm
	al = ck
aX:
	co = al + 12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp != 0 {
		Q = cp
		cj = co
		ck = al
		goto aV
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = cq
	cr = cq
	cs = cn
	ct = al
	goto aU
aW:
	cn = cl
	al = Q
	goto aX
I:
	cu = 1
	m.StepsLeft = b - 1
	et = Fn1341(m, cu, am)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == cu {
		g = am
		h = bf
		i = c
		j = d
		k = bg
		l = bh
		n = L
		o = 2
		goto a
	}
	bi = et
	goto J
L:
	bm = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	if bm != 0 {
		N = bj
		O = bm
		ch = bl
		ak = an
		goto D
	}
	cv = bm
	goto M
N:
	cw = 1
	m.StepsLeft = b - 1
	Fn6875(m, R, cw, 2)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == cw {
		g = R
		h = ao
		i = c
		j = ap
		k = aq
		l = ar
		n = as
		o = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = eC
	goto S
T:
	eE = m.G1
	if eE == 2 {
		goto aY
	}
	ax = y
aZ:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto a0
	}
	cy = 0
a1:
	if base.B2i32(eL == 0)|base.B2i32(cy == 0) != 0 {
		goto a2
	}
	cz = ax
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e6 = m.G1
	if e6 == 1 {
		g = y
		h = bn
		i = c
		j = at
		k = au
		l = av
		n = aw
		o = 4
		goto a
	}
	ay = cB
	goto U
aY:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ax = eK
	goto aZ
a5:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + cA
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = ax
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + cA
	cB = 0
	goto k
a0:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cy = eS
	goto a1
a2:
	m.StepsLeft = b - 1
	eT = Fn5947(m, ax)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a5
	}
	cz = eT
	goto a3
a4:
	cB = cz
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	goto W
X:
	cC = 0
	e9 = m.G1
	if e9 == 2 {
		goto a6
	}
	aA = y
	aB = 16956958
	aC = c
	cD = cC
a7:
	fi = m.G1
	if fi == 2 {
		goto a8
	}
	aD = cC
a9:
	fp = m.G1
	if fp == 0 {
		goto ba
	}
	S = cD
bb:
	fr = m.G1
	cE = 0
	if base.B2i32(fr == cE)|base.B2i32(aD == cE) != 0 {
		goto bc
	}
	bp = aB
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	aE = aA
	aF = bp
bf:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aD == 1) != 0 {
		goto bg
	}
	bq = aE
bh:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aD == 2) != 0 {
		goto bi
	}
bj:
	fB = m.G1
	if fB == 0 {
		goto bk
	}
bl:
	fL = m.G1
	if fL == 1 {
		g = y
		h = ay
		i = c
		j = at
		k = au
		l = av
		n = aw
		o = 5
		goto a
	}
	goto Y
a6:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(az)))
	ff = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(az)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = fe
	aB = fh
	aC = ff
	cD = fg
	goto a7
c:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = bt
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = br
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = S
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	goto bl
a8:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aD = fo
	goto a9
ba:
	fq = m.G0
	bo = fq - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = aC
	S = bo
	goto bb
bc:
	m.StepsLeft = b - 1
	fs = Fn5722(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		br = aA
		bs = aB
		bt = 0
		goto c
	}
	bp = fs
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	fv = *(*int32)(unsafe.Add(a, _consts[62]))
	aE = S + 8
	aF = fv
	goto bf
bg:
	m.StepsLeft = b - 1
	fx = Fn4361(m, 2, aE, aF)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fy = m.G1
	if fy == cF {
		br = aE
		bs = aF
		bt = cF
		goto c
	}
	bq = fx
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn2398(m, bq)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		br = bq
		bs = aF
		bt = 2
		goto c
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fO = m.G1
	if fO == 2 {
		goto bm
	}
	aL = z
bn:
	fV = m.G1
	fW = m.G1
	if fW == 2 {
		goto bo
	}
	cG = 0
bp:
	if base.B2i32(fV == 0)|base.B2i32(cG == 0) != 0 {
		goto bq
	}
	cH = aL
br:
	f5 = m.G1
	if f5 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gg = m.G1
	if gg == 1 {
		g = z
		h = bu
		i = c
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 6
		goto a
	}
	bv = cJ
	goto ac
bm:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aL = fU
	goto bn
bt:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = 0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + cI
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aL
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + cI
	cJ = 0
	goto l
bo:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cG = f2
	goto bp
bq:
	m.StepsLeft = b - 1
	f3 = Fn5948(m, aL)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		goto bt
	}
	cH = f3
	goto br
bs:
	cJ = cH
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bv
	aM = c + 16
	goto ae
af:
	cK = 0
	gj = m.G1
	if gj == 2 {
		goto bu
	}
	aO = z
	aP = 16956958
	aQ = aM
	cL = cK
bv:
	gt = m.G1
	if gt == 2 {
		goto bw
	}
	aR = cK
bx:
	gA = m.G1
	if gA == 0 {
		goto by
	}
	T = cL
bz:
	gC = m.G1
	cM = 0
	if base.B2i32(gC == cM)|base.B2i32(aR == cM) != 0 {
		goto bA
	}
	bx = aP
bB:
	gF = m.G1
	if gF == 0 {
		goto bC
	}
	aS = aO
	aT = bx
bD:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aR == 1) != 0 {
		goto bE
	}
	by = aS
bF:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aR == 2) != 0 {
		goto bG
	}
bH:
	gN = m.G1
	if gN == 0 {
		goto bI
	}
bJ:
	gX = m.G1
	if gX == 1 {
		g = z
		h = aM
		i = c
		j = aH
		k = aI
		l = aJ
		n = aK
		o = 7
		goto a
	}
	goto ag
bu:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aN)))
	gq = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = gp
	aP = gs
	aQ = gq
	cL = gr
	goto bv
d:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = bB
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = T
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	goto bJ
bw:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	aR = gz
	goto bx
by:
	gB = m.G0
	bw = gB - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aQ
	T = bw
	goto bz
bA:
	m.StepsLeft = b - 1
	gD = Fn5722(m, aP, aQ)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		bz = aO
		bA = aP
		bB = 0
		goto d
	}
	bx = gD
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bx
	m.StepsLeft = b - 1
	gG = Fn2286(m, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = gG
	gH = *(*int32)(unsafe.Add(a, _consts[62]))
	aS = T + 8
	aT = gH
	goto bD
bE:
	m.StepsLeft = b - 1
	gJ = Fn4361(m, 2, aS, aT)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gK = m.G1
	if gK == cN {
		bz = aS
		bA = aT
		bB = cN
		goto d
	}
	by = gJ
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn2398(m, by)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		bz = by
		bA = aT
		bB = 2
		goto d
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	A = 0
	g0 = m.G1
	if g0 == 2 {
		goto bK
	}
	cO = A
	cP = A
	cQ = A
	bG = A
	aX = A
bL:
	ha = m.G1
	if ha == 2 {
		goto bM
	}
	aY = A
bN:
	hh = m.G1
	if hh == 0 {
		goto bO
	}
	V = cO
	aZ = cP
	a0 = cQ
bP:
	hl = m.G1
	if aZ != 0 {
		goto bQ
	}
	cS = 1
bR:
	if cS != 0 {
		goto bS
	}
	a1 = V
bT:
	hq = m.G1
	if hq == 0 {
		goto bU
	}
	a2 = aZ
bV:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aY == 1) != 0 {
		goto bW
	}
	W = a1
bX:
	hu = m.G1
	if hu == 0 {
		goto bY
	}
	bI = a2
	bJ = aX
bZ:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(aY == 2) != 0 {
		goto b0
	}
	cY = bG
b1:
	hy = m.G1
	if hy == 0 {
		goto b2
	}
b3:
	cZ = W
b4:
	hz = m.G1
	if hz == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hJ = m.G1
	if hJ == 1 {
		g = aV
		h = bC
		i = f
		j = bD
		k = aW
		l = bE
		n = bF
		o = 8
		goto a
	}
	B = c0
	goto ak
bK:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 20
	g4 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cO = g5
	cP = g6
	cQ = g7
	bG = g9
	aX = g8
	goto bL
e:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = bN
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bG
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	c0 = 0
	goto m
bM:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aY = hg
	goto bN
bO:
	hi = m.G0
	cR = hi - 16
	m.G0 = cR
	hj = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	hk = Fn2854(m, 24)
	a = m.M
	b = m.StepsLeft
	V = hj
	aZ = base.B2i32(hk == 0)
	a0 = cR
	goto bP
bQ:
	cS = hl
	goto bR
bS:
	hm = m.G1
	cT = 0
	if base.B2i32(hm == cT)|base.B2i32(aY == cT) != 0 {
		goto b6
	}
	bH = V
b7:
	hp = m.G1
	if hp == 0 {
		cZ = bH
		goto b4
	}
	a1 = bH
	goto bT
b6:
	m.StepsLeft = b - 1
	hn = Fn2739(m, V, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		bK = V
		bL = aZ
		bM = aX
		bN = 0
		goto e
	}
	bH = hn
	goto b7
bU:
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cU
	a2 = cU
	goto bV
bW:
	m.StepsLeft = b - 1
	hs = Fn2738(m, a2, a1, 7, 24)
	a = m.M
	b = m.StepsLeft
	cV = 1
	ht = m.G1
	if ht == cV {
		bK = a1
		bL = a2
		bM = aX
		bN = cV
		goto e
	}
	W = hs
	goto bX
bY:
	cW = W + 20
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = W + 12
	*(*int64)(unsafe.Add(a, uint32(cX))) = 0
	bI = cW
	bJ = cX
	goto bZ
b0:
	m.StepsLeft = b - 1
	hw = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		bK = W
		bL = bI
		bM = bJ
		bN = 2
		goto e
	}
	cY = hw
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = cY
	goto b3
b5:
	m.G0 = a0 + 16
	c0 = cZ
	goto m
al:
	bO = bC
	goto am
an:
	c1 = hK
	goto ao
ap:
	Y = aV
	c2 = bO
	c3 = bD
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = m.G1
	if hM == 0 {
		goto b9
	}
	Z = c2
	a3 = c3
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(e == 9) != 0 {
		goto cb
	}
	c4 = a3
cc:
	hS = m.G1
	if hS == 0 {
		goto cd
	}
ce:
	goto aq
b9:
	hN = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	hO = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = hO
	a3 = hN
	goto ca
cb:
	m.StepsLeft = b - 1
	hQ = Fn1353(m, B, a3)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		g = Y
		h = Z
		i = f
		j = a3
		k = aW
		l = B
		n = bF
		o = 9
		goto a
	}
	c4 = hQ
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	if Z != 0 {
		Y = Z
		c2 = Z
		c3 = c4
		goto b8
	}
	goto ce
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	hU = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	if hU != 0 {
		C = f
		D = B
		goto b
	}
	bP = c5 + 28
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bQ
	if bQ == 0 {
		goto cf
	}
	aa = bQ
	c6 = f + 60
	c7 = f + 48
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hV == 0 {
		goto ch
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = hW
	m.StepsLeft = b - 1
	Fn2888(m, aa)
	a = m.M
	b = m.StepsLeft
	bR = c7
ci:
	c8 = bR + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if c9 != 0 {
		aa = c9
		c6 = c8
		c7 = bR
		goto cg
	}
	hX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(bP))) = hX
	goto as
cf:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	C = f
	D = B
	goto b
ch:
	bR = aa
	goto ci
at:
	m.G0 = C - -64
	m.StepsLeft = b
	return D
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, s, bK, bL, bM, bN, bO, bP, c, i, d int32
	var aB, aC, v, bQ, bR, bS, bT, bU, bV, bW, D, bX, bY, aD, W, e int32
	var bZ, b0, E, b1, aE, b2, X, Y, aF, aG, aH, b3, aI, aJ, b4, Z int32
	var aK, aL, b5, b6, aM, aN, F, aa, b7, aO, b8, b9, g, ca, ab, aP int32
	var cb, ac, ad, G, cc, aQ, H, I, cd, ce, aR, cf, ae, cg, ch, aS int32
	var af, ag, ci, j, J, w, K, aT, cj, aU, aV, x, aW, aX, aY, ck int32
	var aZ, a0, a1, a2, ah, cl, a3, a4, a5, a6, a7, cm, cn, a8, co, k int32
	var cp, cq, L, ai, aj, cr, cs, ct, cu, cv, cw, l, cx, cy, cz, cA int32
	var cB, cC, cD, a9, ba, ak, n, y, al, N, cE, cF, cG, cH, cI, cJ int32
	var cK, O, cL, bb, bc, am, h, cM, bd, cN, cO, o, cP, an, be, cQ int32
	var ao, ap, P, cR, Q, z, cS, cT, bf, cU, R, cV, aq, S, cW, t int32
	var T, A, U, bg, cX, bh, bi, B, bj, bk, bl, cY, bm, bn, bo, bp int32
	var ar, cZ, bq, br, bs, bt, bu, c0, c1, bv, c2, p, c3, bw, bx, by int32
	var c4, c5, bz, C, bA, c6, c7, c8, c9, bB, V, da, as, at, au, av int32
	var db, dc, dd, de, df, dg, q, dh, di, dj, bC, dk, bD, r, dl, aw int32
	var ax, ay, az, dm, dn, do, dp, dq, dr, u, ds, dt, du int32
	var aA, bE int64
	f = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	c = l0
	i = l1
	d = l2
	aB = f
	aC = f
	v = f
q:
	bQ = m.G1
	if bQ == 2 {
		goto r
	}
	D = f
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	W = aB
	e = aC
u:
	bZ = m.G1
	if bZ == 0 {
		goto v
	}
	E = W
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	aa = E
y:
	b7 = m.G1
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(D == aO) != 0 {
		goto z
	}
	g = c
A:
	ca = m.G1
	if ca == 0 {
		goto B
	}
	ad = aa
	G = v
C:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	H = g
	I = ad
E:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(D == 1) != 0 {
		goto F
	}
	ae = H
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	af = ae
	ag = I
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	L = af
	ai = ag
	aj = G
j:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	bD = d
L:
	r = bD
a:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bK
	i = bP
	d = bL
	aB = bM
	aC = bN
	v = bO
	goto q
d:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = az
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ay
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
r:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	D = bW
	goto s
t:
	bY = m.G0
	aD = bY - 16
	m.G0 = aD
	W = base.B2i32(c == 0)
	e = aD
	goto u
v:
	if W != 0 {
		r = d
		goto a
	}
	if c&3 != 0 {
		r = d
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	E = base.B2i32(b0&30 != 2)
	goto w
x:
	if E != 0 {
		F = E
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if aA == 0 {
		goto N
	}
	b4 = m.G0
	Z = b4 - 16
	m.G0 = Z
	aK = *(*int32)(unsafe.Add(a, _consts[36]))
	if aK != 0 {
		goto O
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	b5 = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	aM = b6
P:
	bE = *(*int64)(unsafe.Add(a, uint32(aM+8)))
	m.G0 = Z + 16
	aN = base.B2i32(base.B2i32(aA == bE) == 0)
	if base.B2i32(aA == bE) == 0 {
		L = c
		ai = aN
		aj = v
		goto j
	}
	F = aN
e:
	aa = F
	goto y
N:
	aE = *(*int32)(unsafe.Add(a, _consts[36]))
	if aE != 0 {
		F = aE
		goto e
	}
	b2 = m.G0
	X = 16
	Y = b2 - X
	m.G0 = Y
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG+X)))
	aI = *(*int32)(unsafe.Add(a, uint32(b3+32)))
	m.G0 = Y + X
	aJ = base.B2i32(aI == aH)
	if aI == aH {
		F = aJ
		goto e
	}
	L = c
	ai = aJ
	aj = v
	goto j
O:
	aM = aK
	goto P
z:
	m.StepsLeft = b - 1
	b8 = Fn6752(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aw = c
		ax = aa
		ay = v
		az = 0
		goto d
	}
	g = b8
	goto A
B:
	if g == 0 {
		r = d
		goto a
	}
	if g&3 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&31 != 26 {
		goto f
	}
	if ab&127002 == 53274 {
		goto f
	}
	if ab&131072 != 0 {
		goto Q
	}
	aP = 1610612736
R:
	ac = aP
S:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	ad = ac
	G = base.B2i32(ac&67108864 == 0)
	goto C
f:
	cb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ac = cb
	goto S
Q:
	aP = 1879048193
	goto R
D:
	if G != 0 {
		af = g
		ag = ad
		goto I
	}
	aQ = 12
	H = g + aQ
	I = e + aQ
	goto E
F:
	m.StepsLeft = b - 1
	ce = Fn5738(m, H, i, I)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cf = m.G1
	if cf == aR {
		aw = H
		ax = I
		ay = G
		az = aR
		goto d
	}
	ae = ce
	goto G
H:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != 0 {
		goto T
	}
	aS = d
U:
	r = aS
	goto a
T:
	aS = ch
	goto U
J:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(j)
	if 174 < uint32(i) {
		goto V
	}
	J = i
W:
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	K = w + ag&524287*20
	aT = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if aT == 0 {
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if uint32(cj) < 10 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[69]))
	aV = aU + aT<<4 - 16
	if aV == 0 {
		k = j
		goto b
	}
	x = aV
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if J != aW {
		goto Y
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x+4)))
	a6 = w + ck&524287*20
Z:
	a7 = 20
	cm = base.I32_div_s(a6-w, a7)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w+cm&524287*a7+16))))
	a8 = 1
	co = cn - a8
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(co)
	k = a8
b:
	if k == 0 {
		r = d
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<2+af+12)))
	r = cq
	goto a
V:
	J = int32(uint32(i) >> 4)
	goto W
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if a1 == 524287 {
		k = j
		goto b
	}
	a2 = a1
	ah = K
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if cl == J {
		a6 = ah
		goto Z
	}
	a3 = 524287
	a4 = w + a2&a3*20
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	if a5 != a3 {
		a2 = a5
		ah = a4
		goto aa
	}
	k = j
	goto b
ab:
	k = j
	goto b
l:
	a0 = aU + aZ<<4 - 16
	if a0 != 0 {
		x = a0
		goto X
	}
	goto ab
Y:
	if uint32(J) < uint32(aW) {
		goto ac
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if aY != 0 {
		aZ = aY
		goto l
	}
	k = j
	goto b
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if aX == 0 {
		k = j
		goto b
	}
	aZ = aX
	goto l
K:
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a9 = 0
	ba = f
	ak = f
	n = i
	y = d
	al = f
	N = L
ae:
	cE = m.G1
	if cE == 2 {
		goto af
	}
	O = f
ag:
	cL = m.G1
	if cL == 0 {
		goto ah
	}
	am = a9
	h = ba
ai:
	cM = m.G1
	bd = 0
	if base.B2i32(cM == bd)|base.B2i32(O == bd) != 0 {
		goto aj
	}
	o = am
ak:
	cP = m.G1
	if cP == 0 {
		goto al
	}
	ap = ak
	P = al
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	Q = o
	z = ap
ao:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(O == 1) != 0 {
		goto ap
	}
	R = Q
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	aq = R
	S = z
as:
	cW = m.G1
	if cW == 0 {
		goto at
	}
	bx = aq
	by = S
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	bz = bx
aw:
	C = bz
	bA = by
ax:
	c6 = m.G1
	if base.B2i32(c6 == 0)&base.B2i32(C != 18) != 0 {
		V = C
		goto g
	}
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(O == 2) != 0 {
		goto ay
	}
	bB = C
az:
	V = bB
g:
	da = m.G1
	if da == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dk = m.G1
	if dk == 1 {
		aw = L
		ax = ai
		ay = aj
		az = 2
		goto d
	}
	bD = bC
	goto L
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 28
	cw = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a9 = cD
	ba = cz
	ak = cA
	n = cC
	y = cy
	al = cB
	N = cx
	goto ae
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = av
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = au
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 28
	bC = 0
	goto m
af:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	O = cK
	goto ag
ah:
	bb = m.G0
	bc = bb - 16
	m.G0 = bc
	am = bb
	h = bc
	goto ai
aj:
	m.StepsLeft = b - 1
	cN = Fn6753(m, N)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		as = am
		at = ak
		au = al
		av = 0
		goto h
	}
	o = cN
	goto ak
al:
	if o&3 != 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an&31 != 26 {
		goto i
	}
	if an&127002 == 53274 {
		goto i
	}
	if an&131072 != 0 {
		goto aB
	}
	be = 1610612736
aC:
	ao = be
aD:
	ap = ao
	P = base.B2i32(ao&67108864 == 0)
	goto am
i:
	cQ = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ao = cQ
	goto aD
aB:
	be = 1879048193
	goto aC
an:
	if P != 0 {
		aq = o
		S = ap
		goto as
	}
	Q = o + 12
	z = h + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	cT = Fn5738(m, Q, n, z)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cU = m.G1
	if cU == bf {
		as = Q
		at = z
		au = P
		av = bf
		goto h
	}
	R = cT
	goto aq
ar:
	if R != 0 {
		bx = R
		by = z
		goto au
	}
	V = y
	goto g
at:
	t = 0
	if 174 < uint32(n) {
		goto aE
	}
	T = n
aF:
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	U = A + S&524287*20
	bg = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if bg == 0 {
		goto n
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if uint32(cX) < 10 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, _consts[69]))
	bi = bh + bg<<4 - 16
	if bi == 0 {
		p = t
		goto c
	}
	B = bi
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if T != bj {
		goto aH
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bt = A + cY&524287*20
aI:
	bu = 20
	c0 = base.I32_div_s(bt-A, bu)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+c0&524287*bu+16))))
	bv = 1
	c2 = c1 - bv
	*(*uint8)(unsafe.Add(a, uint32(h+15))) = uint8(c2)
	p = bv
c:
	if p != 0 {
		goto aJ
	}
	V = y
	goto g
aE:
	T = int32(uint32(n) >> 4)
	goto aF
n:
	bo = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if bo == 524287 {
		p = t
		goto c
	}
	bp = bo
	ar = U
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if cZ == T {
		bt = ar
		goto aI
	}
	bq = 524287
	br = A + bp&bq*20
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	if bs != bq {
		bp = bs
		ar = br
		goto aK
	}
	p = t
	goto c
aL:
	p = t
	goto c
o:
	bn = bh + bm<<4 - 16
	if bn != 0 {
		B = bn
		goto aG
	}
	goto aL
aH:
	if uint32(T) < uint32(bj) {
		goto aM
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bl != 0 {
		bm = bl
		goto o
	}
	p = t
	goto c
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bk == 0 {
		p = t
		goto c
	}
	bm = bk
	goto o
aJ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	bw = *(*int32)(unsafe.Add(a, uint32(aq+c3<<2+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bw
	C = bw
	bA = S
	goto ax
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = c5
	goto aw
ay:
	m.StepsLeft = b - 1
	c8 = Fn6760(m, N, n, y)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		as = C
		at = bA
		au = P
		av = 2
		goto h
	}
	bB = c8
	goto az
aA:
	m.G0 = h + 16
	bC = V
	goto m
M:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
}
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, bs, bt, bu, bv, bw, j, bx, by, bz, bA, bB, bC, bD, bE, e int32
	var b, I, ay, P, az, k, g, bF, bG, bH, bI, bJ, bK, bL, p, bM int32
	var bN, aA, Q, l, bO, aB, R, aC, aj, S, bP, aD, ak, bQ, aE, al int32
	var bR, bS, bT, bU, bV, aF, bW, bX, aG, aH, bY, bZ, b0, b1, b2, b3 int32
	var b4, aI, b5, b6, aJ, b7, T, U, b8, b9, aK, V, ca, aL, cb, cc int32
	var aM, am, cd, ce, cf, cg, ch, ci, cj, aN, ck, cl, cm, aO, cn, i int32
	var co, cp, cq, cr, aP, u, W, cs, an, ct, X, J, K, cu, cv, aQ int32
	var cw, Y, cx, aR, cy, aS, aT, v, Z, aa, ab, cz, aU, aV, aW, aX int32
	var ac, w, x, ad, cA, aY, cB, n, cC, aZ, a0, cD, a1, a2, a3, a4 int32
	var d, q, r, s, h, cE, a5, a6, cF, L, ao, a7, cG, cH, cI, cJ int32
	var y, z, cK, cL, cM, ap, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, f, a8, a9, cZ, c0, ba, c1, aq, N, c2, c3, ae, c4, c5 int32
	var O, c6, bb, c7, c8, c9, da, db, dc, dd, de, af, df, dg, dh, di int32
	var dj, dk, dl, dm, bc, bd, dn, do, be, dp, dq, dr, ds, dt, du, bf int32
	var dv, dw, dx, dy, dz, bg, dA, ar, dB, ag, dC, dD, dE, bh, dF, as int32
	var bi, dG, at, dH, dI, dJ, dK, dL, au, dM, dN, dO, ah, bj, bk, dP int32
	var dQ, dR, dS, dT, dU, dV, av, dW, dX, bl, bm, dY, ai, A, dZ, bn int32
	var d0, d1, aw, d2, d3, d4, d5, bo, d6, d7, bp, bq, d8, d9, ea, eb int32
	var ec, ed, ax, ee, ef, eg, eh, ei, ej, br, ek, el, em, B, C, D int32
	var E, F, G, H, en, eo, ep, eq, er, es, o, et, eu, ev int32
	t = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	e = l0
	b = l1
	I = l2
	ay = t
	P = t
	az = t
	k = t
	g = t
o:
	bF = m.G1
	if bF == 2 {
		goto p
	}
	p = t
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Q = ay
	l = az
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aj = Q
	S = P
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	ak = aj
w:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(p == aE) != 0 {
		goto x
	}
	i = S
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	u = ak
	W = k
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	X = i
	J = W
	K = g
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto D
	}
	Y = X
E:
	cx = m.G1
	if cx == 0 {
		goto F
	}
	aS = u
	aT = Y
G:
	v = aS
	Z = aT
	aa = J
	ab = K
f:
	cz = m.G1
	if cz != 0 {
		goto H
	}
	aU = b + 16
	if v != 0 {
		goto I
	}
	aV = aU
J:
	aW = aU
	aX = aV
K:
	ac = aW
	w = aa
	x = ab
	ad = aX
g:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	a2 = b
	a3 = ad
	a4 = ac
M:
	d = a2
	q = a3
	r = a4
	s = w
	h = x
b:
	cE = m.G1
	if cE == 0 {
		goto N
	}
	L = q
	ao = r
	a7 = s
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	y = ao
	z = a7
Q:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(p == 2) != 0 {
		goto R
	}
	ap = L
S:
	cN = m.G1
	if cN == 0 {
		goto T
	}
	aq = d
	N = ap
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	ae = aq
W:
	c4 = m.G1
	if c4 == 0 {
		goto X
	}
	O = ae
Y:
	c6 = m.G1
	if O != 0 {
		goto Z
	}
	bb = 1
aa:
	if bb != 0 {
		goto ab
	}
	ag = O
ac:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(p == 4) != 0 {
		goto ad
	}
	bh = e
ae:
	dF = m.G1
	if dF == 0 {
		goto e
	}
	as = bh
	bi = ag
af:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(p == 5) != 0 {
		goto ag
	}
e:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
d:
	em = m.G1
	if em == 0 {
		goto ai
	}
aj:
	m.StepsLeft = c
	return
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 32
	bw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bx
	b = bE
	I = by
	ay = bz
	P = bA
	az = bB
	k = bC
	g = bD
	goto o
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = H
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = G
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 32
	m.StepsLeft = c
	return
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	p = bL
	goto q
r:
	bN = m.G0
	aA = bN - 16
	m.G0 = aA
	Q = base.B2i32(b == 0)
	l = aA
	goto s
t:
	if Q != 0 {
		d = b
		q = Q
		r = P
		s = k
		h = g
		goto b
	}
	aB = b & 3
	if aB != 0 {
		d = b
		q = aB
		r = P
		s = k
		h = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = base.B2i32(R&31 != 28)
	if R&31 != 28 {
		d = b
		q = R
		r = aC
		s = k
		h = g
		goto b
	}
	aj = base.B2i32(R&65536 == 0)
	S = aC
	goto u
v:
	if aj == 0 {
		goto ak
	}
al:
	ac = S
	w = k
	x = g
	ad = b + 16
	goto g
am:
	ak = aD
	goto w
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if aD != 0 {
		goto am
	}
	goto al
x:
	al = 0
	bR = m.G1
	if bR == 2 {
		goto an
	}
	aG = al
	aH = al
ao:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	aI = al
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	T = aG
	U = aH
as:
	b8 = m.G1
	if b8 == 0 {
		goto at
	}
	V = T
au:
	ca = m.G1
	aL = 0
	if base.B2i32(ca == aL)|base.B2i32(aI == aL) != 0 {
		goto av
	}
	aM = V
aw:
	am = aM
h:
	cd = m.G1
	if cd == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cn = m.G1
	if cn == 1 {
		B = e
		C = b
		D = ak
		E = S
		F = k
		G = g
		H = 0
		goto c
	}
	i = aO
	goto y
an:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = bW
	aH = bX
	goto ao
ay:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aO = 0
	goto i
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aI = b4
	goto aq
ar:
	b6 = m.G0
	aJ = b6 - 16
	m.G0 = aJ
	b7 = *(*int32)(unsafe.Add(a, _consts[70]))
	T = b7
	U = aJ
	goto as
at:
	if T == 0 {
		goto az
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[71]))
	if b9 == 0 {
		am = T
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aK
	V = aK
	goto au
az:
	am = 18634480
	goto h
av:
	m.StepsLeft = c - 1
	cb = Fn7137(m, V)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ay
	}
	aM = cb
	goto aw
ax:
	m.G0 = U + 16
	aO = am
	goto i
z:
	if i == 0 {
		goto j
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if cp != 0 {
		goto j
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if cq == 0 {
		ac = i
		w = k
		x = g
		ad = b + 16
		goto g
	}
j:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aP = 0
	u = aP
	W = base.B2i32(cr&1 == aP)
	goto A
B:
	if W != 0 {
		v = u
		Z = i
		aa = W
		ab = g
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if an == 0 {
		v = u
		Z = i
		aa = an
		ab = g
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	X = ct
	J = an
	K = l + 8
	goto C
D:
	m.StepsLeft = c - 1
	cv = Fn5738(m, J, X, K)
	a = m.M
	c = m.StepsLeft
	aQ = 1
	cw = m.G1
	if cw == aQ {
		B = e
		C = b
		D = u
		E = X
		F = J
		G = K
		H = aQ
		goto c
	}
	Y = cv
	goto E
F:
	aR = base.B2i32(Y == 0)
	if Y == 0 {
		v = u
		Z = aR
		aa = J
		ab = K
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = cy
	aT = aR
	goto G
H:
	aW = Z
	aX = v
	goto K
I:
	aV = v
	goto J
L:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad+78))))
	cB = base.B2i32(aY&4 == 0)
	if aY&4 == 0 {
		d = b
		q = cB
		r = ac
		s = w
		h = x
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		d = b
		q = n
		r = cC
		s = w
		h = x
		goto b
	}
	aZ = n & 3
	if aZ != 0 {
		d = b
		q = n
		r = aZ
		s = w
		h = x
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = base.B2i32(a0&31 == 2)
	if a0&31 == 2 {
		goto aA
	}
	a1 = b
aB:
	a2 = a1
	a3 = n
	a4 = cD
	goto M
aA:
	a1 = n
	goto aB
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+32)))
	cF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = a5
	ao = base.B2i32(a6 != cF)
	a7 = a6
	goto O
P:
	if ao != 0 {
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cH&16 == 0 {
		goto aC
	}
aD:
	cJ = *(*int32)(unsafe.Add(a, _consts[72]))
	y = cJ
	z = l + 4
	goto Q
aC:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if (cI&15-1)&-9 != 0 {
		goto d
	}
	goto aD
R:
	m.StepsLeft = c - 1
	cL = Fn5738(m, y, L, z)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		B = e
		C = d
		D = L
		E = y
		F = z
		G = h
		H = 2
		goto c
	}
	ap = cL
	goto S
T:
	if ap == 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, _consts[33]))
	if d == cO {
		f = 8193
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == cP {
		f = 8194
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if d == cQ {
		f = 8196
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[48]))
	if d == cR {
		f = 8200
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[73]))
	if d == cS {
		f = 8208
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, _consts[74]))
	if d == cT {
		f = 8256
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[75]))
	if d == cU {
		f = 8448
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == cV {
		f = 8704
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, _consts[77]))
	if d == cW {
		f = 9216
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, _consts[78]))
	if d == cX {
		f = 10240
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[27]))
	if cY != d {
		goto d
	}
	f = 12288
a:
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a8 != 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	ba = c0
aF:
	c1 = *(*int32)(unsafe.Add(a, uint32(ba+312)))
	aq = base.B2i32(c1 == 2)
	N = f
	goto U
aE:
	ba = a8
	goto aF
V:
	if aq != 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[79]))
	if base.B2i32(int32(uint32(c3)>>3)&1 == 0) == 0 {
		goto e
	}
	ae = base.B2i32(I == 0)
	goto W
X:
	if ae != 0 {
		as = e
		bi = ae
		goto af
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	O = c5
	goto Y
Z:
	bb = c6
	goto aa
ab:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(p == 3) != 0 {
		goto aG
	}
	ar = O
aH:
	dB = m.G1
	if dB == 0 {
		goto aI
	}
aJ:
	ag = ar
	goto ac
aG:
	c8 = m.G1
	if c8 == 2 {
		goto aK
	}
	af = 1
aL:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aM
	}
	bc = 0
aN:
	if base.B2i32(df == 0)|base.B2i32(bc == 0) != 0 {
		goto aO
	}
	be = af
aP:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dA = m.G1
	if dA == 1 {
		B = e
		C = O
		D = N
		E = y
		F = z
		G = h
		H = 3
		goto c
	}
	ar = bg
	goto aH
aK:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	af = de
	goto aL
aR:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bd
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bf
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = af
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bf
	bg = 0
	goto k
aM:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bc = dm
	goto aN
aO:
	bd = 0
	m.StepsLeft = c - 1
	dn = Fn1339(m, bd, af)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aR
	}
	be = dn
	goto aP
aQ:
	bg = be
	goto k
aI:
	*(*int32)(unsafe.Add(a, uint32(I))) = ar
	goto aJ
ad:
	m.StepsLeft = c - 1
	dD = Fn1353(m, ag, e)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		B = e
		C = ag
		D = N
		E = y
		F = z
		G = h
		H = 4
		goto c
	}
	bh = dD
	goto ae
ag:
	at = 0
	dH = m.G1
	if dH == 2 {
		goto aS
	}
	ah = as
	bj = at
	bk = at
aT:
	dP = m.G1
	if dP == 2 {
		goto aU
	}
	av = at
aV:
	dW = m.G1
	if dW == 0 {
		goto aW
	}
	ai = bj
	A = bk
aX:
	dZ = m.G1
	bn = 0
	if base.B2i32(dZ == bn)|base.B2i32(av == bn) != 0 {
		goto aY
	}
	aw = ai
aZ:
	d2 = m.G1
	if d2 == 0 {
		goto a0
	}
a1:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(av == 1) != 0 {
		goto a2
	}
a3:
	d7 = m.G1
	if d7 == 0 {
		goto a4
	}
l:
	eh = m.G1
	if eh == 1 {
		B = as
		C = bi
		D = N
		E = y
		F = z
		G = h
		H = 5
		goto c
	}
	goto e
aS:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 12
	dL = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ah = dM
	bj = dO
	bk = dN
	goto aT
m:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ah
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bp
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto l
aU:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	av = dV
	goto aV
aW:
	dX = m.G0
	bl = 16
	bm = dX - bl
	m.G0 = bm
	dY = *(*int32)(unsafe.Add(a, uint32(ah+bl)))
	ai = dY
	A = bm
	goto aX
aY:
	m.StepsLeft = c - 1
	d0 = Fn6713(m, ai)
	a = m.M
	c = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		bp = ai
		bq = 0
		goto m
	}
	aw = d0
	goto aZ
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	m.StepsLeft = c - 1
	d4 = Fn6220(m, d3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	goto a1
a2:
	m.StepsLeft = c - 1
	Fn2280(m, 3, 16800850, A)
	a = m.M
	c = m.StepsLeft
	bo = 1
	d6 = m.G1
	if d6 == bo {
		bp = aw
		bq = bo
		goto m
	}
	goto a3
a4:
	m.G0 = A + 16
	goto l
ah:
	ej = *(*int32)(unsafe.Add(a, uint32(l)+4))
	br = ej << 1
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[80]))))
	el = N | ek
	*(*uint16)(unsafe.Add(a, uint32(br)+uint32(_consts[80]))) = uint16(el)
	goto d
ai:
	m.G0 = l + 16
	goto aj
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bX, bY, bZ, b0, b1, w, b2, b3, b4, b5, b6, b7, b8, b9, e int32
	var x, d, aU, aV, ay, aW, az, ca, cb, cc, cd, ce, cf, cg, f, ch int32
	var ci, aX, Y, r, Z, cj, ck, cl, L, aA, cm, H, aY, cn, aB, aC int32
	var aa, ab, aD, s, N, c, co, aZ, aE, cp, cq, cr, cs, ct, a0, cu int32
	var cv, ac, a1, cw, cx, cy, cz, cA, cB, cC, a2, cD, a3, D, a4, cE int32
	var cF, cG, a5, cH, cI, aF, cJ, a6, cK, cL, cM, cN, cO, cP, cQ, a7 int32
	var cR, cS, cT, a8, cU, a9, cV, ad, I, cW, ae, cX, aG, cY, cZ, c0 int32
	var c1, c2, ba, c3, c4, af, bb, c5, c6, c7, c8, c9, da, db, bc, dc int32
	var bd, E, be, dd, de, df, bf, dg, dh, aH, di, bg, dj, dk, dl, dm int32
	var dn, do, dp, bh, dq, dr, ds, bi, bj, dt, O, du, dv, bk, aI, aJ int32
	var dw, dx, dy, bl, ag, ah, u, dz, bm, bn, dA, P, y, t, dB, bo int32
	var dC, dD, dE, aK, dF, bp, dG, bq, g, dH, ai, dI, dJ, dK, dL, dM int32
	var aj, dN, dO, dP, dQ, z, J, Q, br, dR, dS, dT, dU, dV, dW, dX int32
	var aL, dY, K, dZ, d0, bs, bt, bu, ak, al, d1, aM, bv, d2, bw, d3 int32
	var d4, d5, bx, d6, by, am, an, d7, d8, aN, d9, bz, ea, eb, bA, bB int32
	var bC, bD, ec, ed, ee, ef, eg, eh, ao, ei, ej, ek, bE, el, h, em int32
	var en, eo, v, ep, bF, aO, eq, er, es, et, eu, ap, ev, ew, aq, A int32
	var ex, ey, ez, B, eA, aP, F, R, eB, eC, eD, eE, bG, bH, S, ar int32
	var eF, eG, T, U, V, W, eH, eI, eJ, bI, aQ, bJ, bK, bL, bM, bN int32
	var eK, X, as, at, au, av, aw, ax, eL, bO, eM, eN, aR, bP, bQ, bR int32
	var bS, bT, bU, eO, eP, aS, eQ, eR, eS, eT, eU, eV, eW, eX, aT, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, bV, e6, e7, e8, e9, fa, fb, fc, bW int32
	var fd, fe, ff, fg, fh, fi, fj, i, j, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, C, fq, fr, fs int32
	G = 0
	bX = m.G1
	if bX == 2 {
		goto m
	}
	e = l0
	x = l1
	d = l2
	aU = G
	aV = G
	ay = G
	aW = G
	az = G
n:
	ca = m.G1
	if ca == 2 {
		goto o
	}
	f = G
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	Y = aU
	r = aV
	Z = aW
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	ab = x
	aD = Y
	s = ay
	N = Z
	c = az
t:
	co = m.G1
	aZ = 0
	if base.B2i32(co == aZ)|base.B2i32(f == aZ) != 0 {
		goto u
	}
	a9 = ab
v:
	cV = m.G1
	if cV == 0 {
		goto w
	}
	ad = a9
	I = aD
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	ae = ad
z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	O = ae
B:
	du = m.G1
	if du == 0 {
		goto C
	}
	aJ = e
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	bl = I
F:
	ag = aJ
	ah = O
	u = bl
b:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	P = ag
	y = ah
	t = N
H:
	dB = m.G1
	if P != 0 {
		goto I
	}
	bo = 1
J:
	if bo != 0 {
		goto K
	}
	bp = P
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	g = bp
N:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	h = s
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	v = u
R:
	ep = m.G1
	if ep == 0 {
		goto S
	}
	aO = y
T:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	ap = aO
X:
	ev = m.G1
	if ev == 0 {
		goto Y
	}
	aq = ap
	A = t
Z:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	B = aq
ab:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	F = d
	R = v
ad:
	eB = m.G1
	if eB == 0 {
		goto ae
	}
af:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
c:
	eE = m.G1
	if eE == 0 {
		goto ah
	}
	ar = R
ai:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	T = B
	U = F
	V = ar
	W = A
d:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 10) != 0 {
		goto al
	}
	bI = g
am:
	aQ = bI
	bJ = T
	bK = U
	bL = V
	bM = h
	bN = W
an:
	eK = m.G1
	if eK == 0 {
		goto ao
	}
	X = aQ
	as = bJ
	at = bK
	au = bL
	av = bM
	aw = bN
	ax = c
f:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
aq:
	eN = m.G1
	if eN == 0 {
		goto ar
	}
	aR = X
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	bU = ax
as:
	eO = m.G1
	if eO == 0 {
		goto at
	}
	aS = aR
au:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 12) != 0 {
		goto av
	}
aw:
	fj = m.G1
	if fj == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 32
	b1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = b2
	x = b9
	d = b3
	aU = b4
	aV = b5
	ay = b7
	aW = b6
	az = b8
	goto n
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 32
	m.StepsLeft = b
	return 0
o:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	f = cg
	goto p
q:
	ci = m.G0
	aX = ci - 16
	m.G0 = aX
	Y = 1
	r = aX
	Z = base.B2i32(e <= 0)
	goto r
s:
	if Z != 0 {
		X = e
		as = x
		at = d
		au = Y
		av = ay
		aw = Z
		ax = az
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ck
	if e != 1 {
		goto ay
	}
	L = Y
	aA = 2
az:
	if uint32(e) <= uint32(L) {
		goto aA
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L<<2+x)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cm
	H = L + 1
aB:
	if uint32(e) <= uint32(H) {
		goto aC
	}
	aY = H << 2
	cn = *(*int32)(unsafe.Add(a, uint32(aY+x)))
	aB = aY
	aC = cn
	aa = H + 1
aD:
	if e != aa {
		X = e
		as = x
		at = d
		au = aB
		av = aC
		aw = aa
		ax = aA
		goto f
	}
	ab = r + 8
	aD = aB
	s = aC
	N = aa
	c = aA
	goto t
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	L = 2
	aA = cl
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	H = L
	goto aB
aC:
	aB = H
	aC = 2
	aa = H
	goto aD
u:
	aE = 0
	cp = m.G1
	if cp == 2 {
		goto aE
	}
	ac = ab
	a1 = aE
aF:
	cw = m.G1
	if cw == 2 {
		goto aG
	}
	a2 = aE
aH:
	cD = m.G1
	if cD == 0 {
		goto aI
	}
	D = a1
	a4 = aE
aJ:
	cE = m.G1
	if cE == 0 {
		goto aK
	}
aL:
	cG = m.G1
	a5 = 0
	if base.B2i32(cG == a5)|base.B2i32(a2 == a5) != 0 {
		goto aM
	}
	aF = D
aN:
	cJ = m.G1
	if cJ == 0 {
		goto aO
	}
aP:
	a6 = aF
aQ:
	cK = m.G1
	if cK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = m.G1
	if cU == 1 {
		i = e
		j = ab
		k = d
		l = aD
		n = s
		o = N
		p = c
		q = 0
		goto a
	}
	a9 = a8
	goto v
aE:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ac = cu
	a1 = cv
	goto aF
aS:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ac
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = D
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	a8 = 0
	goto g
aG:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a2 = cC
	goto aH
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	D = a3
	a4 = base.B2i32(a3 == 0)
	goto aJ
aK:
	if a4 != 0 {
		goto h
	}
	if D&3 != 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if cF&31 == 5 {
		a6 = D
		goto aQ
	}
h:
	goto aL
aM:
	m.StepsLeft = b - 1
	cH = Fn4368(m, D, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aS
	}
	aF = cH
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF
	goto aP
aR:
	a8 = a6
	goto g
w:
	ad = base.B2i32(uint32(e) < 3)
	I = 1
	goto x
y:
	if ad != 0 {
		ag = e
		ah = ad
		u = I
		goto b
	}
	ae = r + 4
	goto z
A:
	aG = 0
	cY = m.G1
	if cY == 2 {
		goto aT
	}
	af = ae
	bb = aG
aU:
	c5 = m.G1
	if c5 == 2 {
		goto aV
	}
	bc = aG
aW:
	dc = m.G1
	if dc == 0 {
		goto aX
	}
	E = bb
	be = aG
aY:
	dd = m.G1
	if dd == 0 {
		goto aZ
	}
a0:
	df = m.G1
	bf = 0
	if base.B2i32(df == bf)|base.B2i32(bc == bf) != 0 {
		goto a1
	}
	aH = E
a2:
	di = m.G1
	if di == 0 {
		goto a3
	}
a4:
	bg = aH
a5:
	dj = m.G1
	if dj == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dt = m.G1
	if dt == bj {
		i = e
		j = ae
		k = d
		l = I
		n = s
		o = N
		p = c
		q = bj
		goto a
	}
	O = bi
	goto B
aT:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 8
	c2 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	af = c3
	bb = c4
	goto aU
a7:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = af
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = E
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	bi = 0
	goto i
aV:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bc = db
	goto aW
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	E = bd
	be = base.B2i32(bd == 0)
	goto aY
aZ:
	if be != 0 {
		goto j
	}
	if E&3 != 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if de&31 == 5 {
		bg = E
		goto a5
	}
j:
	goto a0
a1:
	m.StepsLeft = b - 1
	dg = Fn4368(m, E, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto a7
	}
	aH = dg
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(af))) = aH
	goto a4
a6:
	bi = bg
	goto i
C:
	dv = base.B2i32(e == 3)
	if e == 3 {
		ag = dv
		ah = O
		u = I
		goto b
	}
	bk = 0
	aI = base.B2i32(s&1 == bk)
	if aI != bk {
		aJ = aI
		goto D
	}
	ag = aI
	ah = O
	u = s >> 1
	goto b
E:
	m.StepsLeft = b - 1
	dx = Fn4175(m, s)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		i = aJ
		j = O
		k = d
		l = I
		n = s
		o = N
		p = c
		q = 2
		goto a
	}
	bl = dx
	goto F
G:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bm == 2 {
		goto a8
	}
	bn = bm
a9:
	dA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = base.B2i32(c != 2)
	y = bn
	t = dA
	goto H
a8:
	bn = 10
	goto a9
I:
	bo = dB
	goto J
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 3) != 0 {
		goto ba
	}
	aK = P
bb:
	dF = m.G1
	if dF == 0 {
		aQ = aK
		bJ = y
		bK = d
		bL = u
		bM = s
		bN = t
		goto an
	}
	bp = aK
	goto L
ba:
	m.StepsLeft = b - 1
	dD = Fn7063(m, d, t, 0, y, u)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = P
		j = y
		k = d
		l = u
		n = s
		o = t
		p = c
		q = 3
		goto a
	}
	aK = dD
	goto bb
M:
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bq
	g = bq
	goto N
O:
	ai = 0
	dI = m.G1
	if dI == 2 {
		goto bc
	}
	z = c
	J = 17995296
	Q = ai
	br = ai
bd:
	dR = m.G1
	if dR == 2 {
		goto be
	}
	aL = ai
bf:
	dY = m.G1
	if dY != 0 {
		goto bg
	}
	K = base.B2i32(z == 0)
bh:
	dZ = m.G1
	if dZ == 0 {
		goto bi
	}
	bu = ai
	ak = Q
	al = K
bj:
	d1 = m.G1
	if d1 == 0 {
		goto bk
	}
bl:
	d2 = m.G1
	bw = 0
	if base.B2i32(d2 == bw)|base.B2i32(aL == bw) != 0 {
		goto bm
	}
bn:
	d4 = m.G1
	if d4 == 0 {
		goto bo
	}
bp:
	d5 = m.G1
	if d5 == 0 {
		goto bq
	}
	am = ak
	an = al
e:
	d7 = m.G1
	if d7 == 0 {
		goto br
	}
	aN = J
bs:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aL == 1) != 0 {
		goto bt
	}
bu:
	eb = m.G1
	if eb == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	el = m.G1
	if el == 1 {
		i = g
		j = y
		k = d
		l = u
		n = s
		o = t
		p = c
		q = 4
		goto a
	}
	h = bE
	goto P
bc:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 16
	dM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aj)))
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	z = dN
	J = dO
	Q = dQ
	br = dP
	goto bd
l:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bD
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = z
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bB
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bE = 0
	goto k
be:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aL = dX
	goto bf
bg:
	K = br
	goto bh
bi:
	if K != 0 {
		am = Q
		an = K
		goto e
	}
	if z&3 != 0 {
		am = Q
		an = K
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d0&31 != 12 {
		am = Q
		an = K
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bt = bs & -2
	bu = bt
	ak = bs
	al = bt
	goto bj
bk:
	aM = bu
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == aM {
		goto bp
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aM+52)))
	if bv != 0 {
		aM = bv
		goto bw
	}
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2295(m, al, J)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = J
		bB = ak
		bC = al
		bD = 0
		goto l
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	bx = z + 20
	if ak&1 != 0 {
		goto bx
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = d6
by:
	bE = by
	goto k
bx:
	by = bx
	goto by
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	aN = d8
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2296(m, z, aN)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ea = m.G1
	if ea == bz {
		bA = aN
		bB = am
		bC = an
		bD = bz
		goto l
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	en = Fn7064(m, t, y, u, h)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = g
		j = y
		k = d
		l = u
		n = h
		o = t
		p = c
		q = 5
		goto a
	}
	v = en
	goto R
S:
	bF = base.B2i32(v == 0)
	if v == 0 {
		aR = g
		bP = bF
		bQ = d
		bR = v
		bS = h
		bT = t
		bU = c
		goto as
	}
	aO = bF
	goto T
U:
	m.StepsLeft = b - 1
	Fn7065(m, g, v, 0, h)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		i = g
		j = aO
		k = d
		l = v
		n = h
		o = t
		p = c
		q = 6
		goto a
	}
	goto V
W:
	et = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+8)))
	ap = base.B2i32(eu == 0)
	goto X
Y:
	if ap != 0 {
		T = ap
		U = d
		V = v
		W = t
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = ew
	A = h + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	ey = Fn7066(m, g, aq, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = g
		j = aq
		k = d
		l = v
		n = h
		o = A
		p = c
		q = 7
		goto a
	}
	B = ey
	goto ab
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	F = base.B2i32(aP == 0)
	R = aP
	goto ad
ae:
	if F != 0 {
		goto c
	}
	if R&3 != 0 {
		goto c
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2743(m, c, R)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = g
		j = B
		k = F
		l = R
		n = h
		o = A
		p = c
		q = 8
		goto a
	}
	goto c
ah:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(B+bG)))
	*(*int32)(unsafe.Add(a, uint32(h+bG))) = bH
	S = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if S == 0 {
		T = B
		U = F
		V = S
		W = A
		goto d
	}
	if S&3 != 0 {
		T = B
		U = F
		V = S
		W = A
		goto d
	}
	ar = S
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2743(m, c, ar)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = g
		j = B
		k = F
		l = ar
		n = h
		o = A
		p = c
		q = 9
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	eI = Fn6915(m, g)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		i = g
		j = T
		k = U
		l = V
		n = h
		o = W
		p = c
		q = 10
		goto a
	}
	bI = eI
	goto am
ao:
	m.G0 = r + 16
	m.StepsLeft = b
	return aQ
ap:
	bO = 1
	m.StepsLeft = b - 1
	Fn6875(m, X, bO, 4)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bO {
		i = X
		j = as
		k = at
		l = au
		n = av
		o = aw
		p = ax
		q = 11
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eP = *(*int32)(unsafe.Add(a, uint32(aR+76)))
	aS = eP
	goto au
av:
	eR = m.G1
	if eR == 2 {
		goto bz
	}
	aT = aS
bA:
	eY = m.G1
	eZ = m.G1
	if eZ == 2 {
		goto bB
	}
	bV = 0
bC:
	if base.B2i32(eY == 0)|base.B2i32(bV == 0) != 0 {
		goto bD
	}
bE:
	e7 = m.G1
	if e7 == 0 {
		goto bF
	}
bG:
	fi = m.G1
	if fi == 1 {
		i = aS
		j = bP
		k = bQ
		l = bR
		n = bS
		o = bT
		p = bU
		q = 12
		goto a
	}
	goto aw
bz:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = eX
	goto bA
bH:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bW
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bW
	goto bG
bB:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	bV = e5
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2410(m, aT, 6, 10)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bH
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3, c, h, o int32
	var G, p, H, a4, a5, a6, a7, a8, a9, ba, q, bb, V, I, bc, bd int32
	var be, bf, bg, W, bh, bi, X, Y, bj, bk, bl, bm, bn, bo, bp, Z int32
	var bq, br, aa, bs, t, u, bt, bu, ab, v, bv, ac, bw, bx, ad, J int32
	var by, bz, bA, bB, bC, bD, bE, ae, bF, bG, bH, af, bI, r, bJ, K int32
	var L, bK, bL, bM, bN, bO, bP, ag, bQ, bR, i, N, bS, bT, bU, bV int32
	var bW, bX, bY, O, bZ, ah, ai, b0, b1, b, b2, b3, aj, b4, b5, w int32
	var ak, al, g, P, am, b6, an, b7, b8, ao, ap, aq, b9, ca, cb, cc int32
	var cd, ce, ar, cf, cg, ch, as, ci, cj, at, Q, ck, au, R, x, l int32
	var cl, cm, cn, e, co, y, f, av, S, T, aw, ax, ay, az, aA, aB int32
	var aC, cp, z, cq, aD, cr, A, aE, s, aF, cs, ct, cu, cv, cw, cx int32
	var aG, aH, aI, cy, aJ, cz, cA, cB, cC, cD, cE, cF, aK, cG, cH, cI int32
	var cJ, cK, cL, cM, aL, cN, cO, aM, aN, U, cP, aO, aP, cQ, cR, cS int32
	var cT, cU, cV, cW, aQ, cX, cY, cZ, c0, c1, c2, c3, B, C, D, E int32
	var F, c4, c5, c6, c7, c8, c9, n, da, db, dc int32
	var aR, aS, dd int64
	j = 0
	aT = m.G1
	if aT == 2 {
		goto f
	}
	c = l0
	h = l1
	o = l2
	G = j
	p = j
	H = j
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	q = j
i:
	bb = m.G1
	V = 0
	if base.B2i32(bb == V)|base.B2i32(q == V) != 0 {
		goto j
	}
	r = H
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	L = G
m:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
o:
	cj = m.G1
	if cj == 0 {
		goto p
	}
	Q = L
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	R = h
	x = Q
	l = p
s:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
	e = R
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	az = x
w:
	aA = e
	aB = az
	aC = l
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	aG = aA
	aH = aB
	aI = aC
z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(q == 3) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	m.StepsLeft = d
	return
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aY
	h = a3
	o = aZ
	G = a0
	p = a1
	H = a2
	goto g
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = F
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = E
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = d
	return
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	q = ba
	goto i
j:
	I = 0
	bc = m.G1
	if bc == 2 {
		goto D
	}
	X = I
	Y = I
E:
	bj = m.G1
	if bj == 2 {
		goto F
	}
	Z = I
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	t = X
	u = Y
I:
	bt = m.G1
	if bt == 0 {
		goto J
	}
	v = t
K:
	bv = m.G1
	ac = 0
	if base.B2i32(bv == ac)|base.B2i32(Z == ac) != 0 {
		goto L
	}
	ad = v
M:
	J = ad
b:
	by = m.G1
	if by == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = m.G1
	if bI == 1 {
		B = h
		C = G
		D = p
		E = H
		F = 0
		goto a
	}
	r = af
	goto k
D:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	bi = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = bh
	Y = bi
	goto E
O:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = u
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	af = 0
	goto c
F:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Z = bp
	goto G
H:
	br = m.G0
	aa = br - 16
	m.G0 = aa
	bs = *(*int32)(unsafe.Add(a, _consts[70]))
	t = bs
	u = aa
	goto I
J:
	if t == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, _consts[71]))
	if bu == 0 {
		J = t
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	v = ab
	goto K
P:
	J = 18634480
	goto b
L:
	m.StepsLeft = d - 1
	bw = Fn7137(m, v)
	a = m.M
	d = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto O
	}
	ad = bw
	goto M
N:
	m.G0 = u + 16
	af = J
	goto c
l:
	K = c + 212
	*(*int32)(unsafe.Add(a, uint32(c+216))) = K
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	L = c + 188
	goto m
n:
	bL = m.G1
	if bL == 2 {
		goto Q
	}
	i = c
	N = j
R:
	bS = m.G1
	if bS == 2 {
		goto S
	}
	O = j
T:
	bZ = m.G1
	ah = 0
	if base.B2i32(bZ == ah)|base.B2i32(O == ah) != 0 {
		goto U
	}
	b = N
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	am = i
X:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(O == 1) != 0 {
		goto Y
	}
Z:
	b8 = m.G1
	if b8 == 0 {
		goto aa
	}
d:
	as = 1
	ci = m.G1
	if ci == as {
		B = h
		C = L
		D = p
		E = r
		F = as
		goto a
	}
	goto o
Q:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = bQ
	N = bR
	goto R
e:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aq
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	goto d
S:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	O = bY
	goto T
U:
	ai = 1
	m.StepsLeft = d - 1
	b0 = Fn2751(m, ai, 114992)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == ai {
		ao = i
		ap = N
		aq = 0
		goto e
	}
	b = b0
	goto V
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aj = b3 + 280
	aR = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	b5 = b4&228 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = w
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = b + 114940
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b + 49404
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = w
	*(*int32)(unsafe.Add(a, uint32(i+240))) = b
	ak = b + 48
	*(*int32)(unsafe.Add(a, uint32(i+24))) = ak
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = uint8(al)
	m.StepsLeft = d - 1
	g = Fn8129(m, al, 12)
	a = m.M
	d = m.StepsLeft
	if g == 0 {
		am = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	P = *(*int32)(unsafe.Add(a, _consts[88]))
	if P != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, _consts[88])) = g
	*(*int32)(unsafe.Add(a, uint32(g+8))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = g
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(P+4))) = g
	goto ac
Y:
	m.StepsLeft = d - 1
	Fn2728(m)
	a = m.M
	d = m.StepsLeft
	an = 1
	b7 = m.G1
	if b7 == an {
		ao = am
		ap = b
		aq = an
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	at = c + 244
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967298
	Q = at
	goto q
r:
	if h != 0 {
		aA = h
		aB = Q
		aC = p
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	R = o + 4840
	x = au
	l = int32(uint32(au) >> 2)
	goto s
t:
	m.StepsLeft = d - 1
	cm = Fn2812(m, l, 4)
	a = m.M
	d = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		B = R
		C = x
		D = l
		E = r
		F = 2
		goto a
	}
	e = cm
	goto u
v:
	y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	f = x&-4 + e
	*(*int32)(unsafe.Add(a, uint32(y+8))) = f
	*(*int32)(unsafe.Add(a, uint32(y+4))) = l
	av = 28
	S = f - av
	if uint32(S) <= uint32(e+av) {
		aG = e
		aH = f
		aI = l
		goto z
	}
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = aS
	T = 8
	aw = e + T
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2040070307
	*(*int64)(unsafe.Add(a, uint32(f-T))) = aS
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(f-ay))) = aw
	*(*int32)(unsafe.Add(a, uint32(f-20))) = ax
	*(*int32)(unsafe.Add(a, uint32(f-24))) = e + ay
	*(*int32)(unsafe.Add(a, uint32(f-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(y+T))) = S
	az = f
	goto w
y:
	z = c + 160
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aD = 252
	cr = cq & aD
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cr)
	A = 2
	*(*int32)(unsafe.Add(a, uint32(c+aD))) = A
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c+156))) = aE
	*(*int32)(unsafe.Add(a, uint32(c+144))) = A
	*(*int32)(unsafe.Add(a, uint32(c+176))) = 10
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(s+76))) = A
	*(*int32)(unsafe.Add(a, uint32(s+68))) = aE
	*(*int32)(unsafe.Add(a, uint32(s+60))) = A
	*(*int64)(unsafe.Add(a, uint32(s+52))) = 8589934594
	aF = 8
	cs = *(*int32)(unsafe.Add(a, uint32(r+aF)))
	*(*int32)(unsafe.Add(a, uint32(c+152))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dd = *(*int64)(unsafe.Add(a, uint32(ct+aF)))
	*(*int64)(unsafe.Add(a, uint32(s+40))) = dd
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(o+200))))
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(c+260))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cx = cw&191 | cu<<4&64
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cx)
	m.StepsLeft = d
	return
A:
	aJ = 0
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	aK = aJ
ae:
	cG = m.G1
	if cG == 2 {
		goto af
	}
	aL = aJ
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	U = aK
ai:
	cP = m.G1
	aO = 0
	if base.B2i32(cP == aO)|base.B2i32(aL == aO) != 0 {
		goto aj
	}
ak:
	cR = m.G1
	if cR == 0 {
		goto al
	}
am:
	c2 = m.G1
	if c2 == 1 {
		B = aG
		C = aH
		D = aI
		E = r
		F = 3
		goto a
	}
	goto B
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aK = cF
	goto ae
an:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aQ
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = U
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aQ
	goto am
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aL = cM
	goto ag
ah:
	cO = m.G0
	aM = cO - 16
	m.G0 = aM
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	U = aN
	goto ai
aj:
	aP = 1
	m.StepsLeft = d - 1
	Fn6871(m, U, aP)
	a = m.M
	d = m.StepsLeft
	cQ = m.G1
	if cQ == aP {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, cx, cy, cz, cA, cB, q, cC, cD, cE, cF, cG, cH, cI, cJ, av int32
	var V, aw, ax, H, r, bo, x, cK, cL, cM, cN, cO, cP, cQ, d, cR int32
	var cS, I, W, v, cT, bp, X, cU, cV, cW, cX, cY, J, cZ, c0, c1 int32
	var c2, c3, ay, Y, bq, az, br, c4, c5, c6, c7, c8, c9, da, aA, db int32
	var bs, aB, aC, aD, dc, bt, dd, de, C, df, bu, dg, dh, bv, aE, di int32
	var bw, dj, dk, bx, by, bz, dl, dm, dn, do, dp, dq, K, dr, ds, dt int32
	var bA, du, s, dv, Z, dw, L, dx, bB, dy, aF, dz, dA, aG, dB, aH int32
	var dC, dD, bC, dE, dF, dG, dH, dI, aa, dJ, dK, dL, dM, aI, aJ, N int32
	var bD, dN, dO, dP, dQ, dR, dS, dT, bE, dU, dV, aK, aL, dW, bF, dX int32
	var dY, bG, dZ, d0, d1, d2, d3, d4, d5, ab, d6, d7, d8, bH, d9, bI int32
	var ac, ea, bJ, eb, ec, bK, ed, ee, ad, ef, bL, eg, eh, ei, ej, ek int32
	var aM, el, em, en, aN, aO, bM, eo, ep, eq, er, es, et, eu, aP, ev int32
	var ew, O, ex, ae, af, ey, bN, ez, eA, bO, eB, ag, eC, aQ, eD, eE int32
	var bP, eF, bQ, bR, eG, eH, eI, eJ, eK, eL, aR, eM, eN, eO, bS, eP int32
	var o, eQ, aS, bT, eR, bU, eS, ah, D, e, E, eT, ai, eU, eV, eW int32
	var bV, bW, P, aT, aU, bX, F, y, aV, aW, eX, eY, eZ, e0, e1, e2 int32
	var bY, e3, e4, aj, aX, e5, e6, e7, e8, e9, fa, fb, fc, bZ, fd, fe int32
	var b0, ff, fg, fh, fi, fj, fk, fl, b1, fm, fn, fo, b2, fp, c, fq int32
	var fr, ak, fs, ft, fu, b3, fv, b4, al, fw, fx, fy, aY, fz, b5, fA int32
	var fB, b6, z, G, aZ, fC, b7, fD, fE, b8, fF, a0, am, fG, a1, Q int32
	var fH, a2, b9, fI, fJ, a3, ca, fK, fL, a4, cb, fM, fN, cc, an, fO int32
	var a5, cd, ao, fP, a6, fQ, fR, fS, fT, fU, a7, fV, fW, fX, a8, w int32
	var ce, fY, fZ, f0, f1, f2, f3, f4, a9, f5, f6, ba, cf, ap, f7, f8 int32
	var f9, cg, ga, gb, bb, gc, aq, gd, ge, ch, gf, ci, gg, cj, ck, gh int32
	var gi, gj, gk, gl, gm, bc, gn, gp, gq, cl, gr, bd, gs, cm, gt, gu int32
	var be, gv, cn, bf, co, cp, gw, bg, gx, gy, cq, gz, gA, cr, R, S int32
	var T, U, gB, gC, gD, gE, gF, gG, ar, gH, gI, gJ, gK, as, bh, bi int32
	var bj, gL, gM, gN, gO, gP, gQ, gR, bk, gS, cs, gT, gU, bl, gV, ct int32
	var gW, gX, cu, cv, gY, gZ, g0, g1, g2, g3, at, g4, g5, g6, g7, g8 int32
	var f, g, h, i, j, k, g9, ha, hb, hc, hd, he, t, hf, hg, hh int32
	var cw, hi, hj, A, B, bm, bn, p, u, l, n int64
	au = 0
	cw = 0
	cx = m.G1
	if cx == 2 {
		goto p
	}
	av = l0
	V = l1
	aw = l2
	ax = l3
	H = l4
	r = l5
	bo = au
	x = au
	A = cw
	B = cw
q:
	cK = m.G1
	if cK == 2 {
		goto r
	}
	d = au
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	W = ax
	v = bo
u:
	cT = m.G1
	bp = 0
	if base.B2i32(cT == bp)|base.B2i32(d == bp) != 0 {
		goto v
	}
	s = W
w:
	dv = m.G1
	if dv != 0 {
		goto x
	}
	Z = base.B2i32(H == r)
y:
	dw = m.G1
	if dw == 0 {
		goto z
	}
	L = Z
A:
	dx = m.G1
	if L != 0 {
		goto B
	}
	bB = 1
C:
	if bB != 0 {
		goto D
	}
	aH = L
E:
	dC = m.G1
	if dC == 0 {
		goto F
	}
G:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
	bI = aH
I:
	ac = bI
c:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	bK = ac
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ad = bK
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	o = r
O:
	eQ = m.G1
	if eQ == 0 {
		goto P
	}
	ah = s
	D = ad
	e = v
	E = x
	p = A
	u = B
Q:
	eT = m.G1
	if eT == 0 {
		goto R
	}
	F = ah
	y = D
	aV = e
	aW = E
S:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	c = aV
U:
	fq = m.G1
	if fq == 0 {
		goto V
	}
	ak = aW
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
	b3 = ak
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	al = b3
aa:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aY = al
ac:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 8) != 0 {
		goto ad
	}
	b6 = aY
ae:
	z = F
	G = y
	aZ = b6
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
	b8 = aZ
ah:
	fF = m.G1
	if fF == 0 {
		goto ai
	}
	ao = b8
aj:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(d == 10) != 0 {
		goto ak
	}
	bd = ao
al:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 11) != 0 {
		goto am
	}
	be = bd
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	co = z
	cp = G
ap:
	gw = m.G1
	if gw == 0 {
		goto aq
	}
	cr = co
ar:
	R = cr
	S = cp
	T = c
	U = be
b:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(d == 12) != 0 {
		goto as
	}
at:
	g8 = m.G1
	if g8 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
p:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 48
	cB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	cD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+28))
	hi = *(*int64)(unsafe.Add(a, uint32(q)+32))
	hj = *(*int64)(unsafe.Add(a, uint32(q)+40))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = cC
	V = cJ
	aw = cD
	ax = cE
	H = cF
	r = cG
	bo = cH
	x = cI
	A = hi
	B = hj
	goto q
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = k
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = n
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 48
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	d = cQ
	goto s
t:
	cS = m.G0
	I = cS - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = H
	W = I + 16
	v = I
	goto u
v:
	X = 0
	cU = m.G1
	if cU == 2 {
		goto av
	}
	ay = 16882711
	Y = W
	bq = X
	az = X
	br = X
aw:
	c4 = m.G1
	if c4 == 2 {
		goto ax
	}
	aA = X
ay:
	db = m.G1
	if db == 0 {
		goto az
	}
	aC = bq
	aD = br
aA:
	dc = m.G1
	bt = 0
	if base.B2i32(dc == bt)|base.B2i32(aA == bt) != 0 {
		goto aB
	}
	C = aC
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	aE = az
aE:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(aA == 1) != 0 {
		goto aF
	}
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	du = m.G1
	if du == 1 {
		f = W
		g = H
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 0
		goto a
	}
	s = bA
	goto w
av:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 20
	cY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ay = cZ
	Y = c3
	bq = c0
	az = c1
	br = c2
	goto aw
e:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bz
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aD
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	bA = 0
	goto d
ax:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aA = da
	goto ay
az:
	bs = m.G0
	aB = bs - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y
	aC = bs
	aD = aB
	goto aA
aB:
	m.StepsLeft = b - 1
	dd = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bx = aC
		by = az
		bz = 0
		goto e
	}
	C = dd
	goto aC
aD:
	bu = C + 16
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if dg&32 != 0 {
		goto aI
	}
	bv = bu
aJ:
	aE = bv
	goto aE
aI:
	dh = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dh
	goto aJ
aF:
	m.StepsLeft = b - 1
	Fn5719(m, C, aE, ay, Y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dj = m.G1
	if dj == bw {
		bx = C
		by = aE
		bz = bw
		goto e
	}
	goto aG
aH:
	m.G0 = aD + 16
	bA = C
	goto d
x:
	Z = H
	goto y
z:
	if Z != 0 {
		ac = Z
		goto c
	}
	L = base.B2i32(r != -1)
	goto A
B:
	bB = dx
	goto C
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(d == 1) != 0 {
		goto aK
	}
	aG = L
aL:
	dB = m.G1
	if dB == 0 {
		ac = aG
		goto c
	}
	aH = aG
	goto E
aK:
	aF = 1
	m.StepsLeft = b - 1
	dz = Fn5839(m, s, 16927353, aF)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == aF {
		f = s
		g = L
		h = r
		i = v
		j = x
		l = A
		n = B
		k = aF
		goto a
	}
	aG = dz
	goto aL
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	goto G
H:
	bC = 0
	dE = m.G1
	if dE == 2 {
		goto aM
	}
	aI = s
	aJ = 16882164
	N = v
	bD = bC
aN:
	dN = m.G1
	if dN == 2 {
		goto aO
	}
	bE = bC
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aL = bD
aR:
	dW = m.G1
	bF = 0
	if base.B2i32(dW == bF)|base.B2i32(bE == bF) != 0 {
		goto aS
	}
	bG = N
aT:
	dZ = m.G1
	if dZ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d9 = m.G1
	if d9 == 1 {
		f = s
		g = aH
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 2
		goto a
	}
	bI = bH
	goto I
aM:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aI = dJ
	aJ = dK
	N = dL
	bD = dM
	goto aN
aV:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	bH = 0
	goto f
aO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bE = dT
	goto aP
aQ:
	dV = m.G0
	aK = dV - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = N
	aL = aK
	goto aR
aS:
	m.StepsLeft = b - 1
	dX = Fn5714(m, aI, aJ, N)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aV
	}
	bG = dX
	goto aT
aU:
	m.G0 = aL + 16
	bH = bG
	goto f
J:
	bJ = 1
	m.StepsLeft = b - 1
	eb = Fn5839(m, s, 16941362, bJ)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == bJ {
		f = s
		g = ac
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 3
		goto a
	}
	bK = eb
	goto K
L:
	ee = *(*int32)(unsafe.Add(a, _consts[21]))
	ad = ee
	goto M
N:
	bL = 0
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	aN = ad
	aO = s
	bM = bL
aX:
	eo = m.G1
	if eo == 2 {
		goto aY
	}
	aP = bL
aZ:
	ev = m.G1
	if ev == 0 {
		goto a0
	}
	ae = aO
	af = bM
a1:
	ey = m.G1
	bN = 0
	if base.B2i32(ey == bN)|base.B2i32(aP == bN) != 0 {
		goto a2
	}
	bO = ae
a3:
	eB = m.G1
	if eB != 0 {
		goto a4
	}
	ag = af + 8
a5:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(aP == 1) != 0 {
		goto a6
	}
	bP = ag
a7:
	eF = m.G1
	if eF == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eP = m.G1
	if eP == 1 {
		f = s
		g = ad
		h = r
		i = v
		j = x
		l = A
		n = B
		k = 4
		goto a
	}
	o = bS
	goto O
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	em = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	en = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = el
	aO = en
	bM = em
	goto aX
h:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bR
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aN
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = af
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	bS = 0
	goto g
aY:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aP = eu
	goto aZ
a0:
	ew = m.G0
	O = ew - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aO
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ex
	ae = O + 8
	af = O
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn5880(m, ae)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		bQ = ae
		bR = 0
		goto h
	}
	bO = ez
	goto a3
a4:
	ag = bO
	goto a5
a6:
	aQ = 1
	m.StepsLeft = b - 1
	eD = Fn4361(m, aQ, ag, aN)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == aQ {
		bQ = ag
		bR = aQ
		goto h
	}
	bP = eD
	goto a7
a8:
	m.G0 = af + 16
	bS = bP
	goto g
P:
	aS = *(*int32)(unsafe.Add(a, uint32(V+4)))
	bm = *(*int64)(unsafe.Add(a, uint32(aS+16)))
	bT = base.I32_wrap_i64(bm)
	bn = bm & 1
	eR = base.B2i32(bn == 0)
	if bn == 0 {
		goto a9
	}
	bU = aS + 17
ba:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ah = aS
	D = base.B2i32(eS&16 == 0)
	e = bT
	E = eR
	p = bm
	u = bn
	goto Q
a9:
	bU = bT
	goto ba
R:
	if D != 0 {
		R = ah
		S = D
		T = e
		U = E
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+24)))
	if u == 0 {
		goto bb
	}
	bW = 2
	P = int32(uint32(e)>>1) & 127
	aT = E
	aU = int32(uint32(e)>>22)&1020 + ai + base.I32_wrap_i64(int64(uint64(p)>>56))<<(uint(bW)%32) + base.I32_wrap_i64(int64(uint64(p)>>32))&255<<(uint(bW)%32) + int32(uint32(e)>>8)&4
bc:
	bX = base.B2i32(P <= 0)
	if P <= 0 {
		R = aU
		S = P
		T = bX
		U = aT
		goto b
	}
	F = aU
	y = P
	aV = bX
	aW = aT
	goto S
bb:
	if e == -24 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if eU&48 == 0 {
		R = ai
		S = D
		T = e
		U = E
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e+28)))
	eW = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	P = eV
	aT = bV
	aU = (eW-bV)<<2 + ai
	goto bc
T:
	eY = m.G1
	if eY == 2 {
		goto bd
	}
	aj = o
	aX = 3601
be:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bf
	}
	bZ = 0
bg:
	if base.B2i32(e5 == 0)|base.B2i32(bZ == 0) != 0 {
		goto bh
	}
	b0 = aj
bi:
	ff = m.G1
	if ff == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fp = m.G1
	if fp == 1 {
		f = F
		g = y
		h = o
		i = aV
		j = aW
		l = p
		n = u
		k = 5
		goto a
	}
	c = b2
	goto U
bd:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 8
	e2 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aj = e3
	aX = e4
	goto be
bk:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aj
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aX
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 8
	b2 = 0
	goto i
bf:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bZ = fc
	goto bg
bh:
	m.StepsLeft = b - 1
	fd = Fn6759(m, aj, aX, 2)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bk
	}
	b0 = fd
	goto bi
bj:
	b2 = b0
	goto i
V:
	fr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ak = fr - 1
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn5802(m, c, ak)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		f = F
		g = y
		h = o
		i = c
		j = ak
		l = p
		n = u
		k = 6
		goto a
	}
	b3 = ft
	goto Y
Z:
	if y == 1 {
		goto bl
	}
	b4 = 19
bm:
	al = b4
	goto aa
bl:
	b4 = 18
	goto bm
ab:
	m.StepsLeft = b - 1
	fx = Fn5839(m, c, 18010176, al)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		f = F
		g = y
		h = o
		i = c
		j = al
		l = p
		n = u
		k = 7
		goto a
	}
	aY = fx
	goto ac
ad:
	b5 = 1
	m.StepsLeft = b - 1
	fA = Fn5839(m, c, 16916452, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == b5 {
		f = F
		g = y
		h = o
		i = c
		j = aY
		l = p
		n = u
		k = 8
		goto a
	}
	b6 = fA
	goto ae
ag:
	b7 = 1
	m.StepsLeft = b - 1
	fD = Fn5839(m, c, 16955133, b7)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == b7 {
		f = z
		g = G
		h = o
		i = c
		j = aZ
		l = p
		n = u
		k = 9
		goto a
	}
	b8 = fD
	goto ah
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	am = 0
	fG = m.G0
	a1 = fG - 16
	if 174 < uint32(a0) {
		goto bn
	}
	Q = a0
bo:
	if Q == 0 {
		a5 = am
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(fH) <= uint32(Q) {
		a5 = am
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a2
	b9 = a2 + 20
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a2+16))))
	if fI&1 == 0 {
		goto bp
	}
	a3 = b9
bq:
	ca = int32(uint32(Q) >> 9)
	fK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(fK) <= uint32(ca) {
		an = am
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(fL+ca<<2)))
	if a4 == 0 {
		an = am
		goto k
	}
	cb = a4 + 20
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a4+16))))
	if fM&1 != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = fN
bs:
	an = cc + Q&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a1 + 12
	if an == 0 {
		goto bt
	}
	fO = *(*int32)(unsafe.Add(a, uint32(an+4)))
	a5 = fO
j:
	cd = a5
bu:
	ao = cd
	goto aj
bn:
	Q = int32(uint32(a0) >> 4)
	goto bo
bp:
	fJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	a3 = fJ
	goto bq
br:
	cc = cb
	goto bs
bt:
	cd = 0
	goto bu
ak:
	a6 = 0
	fQ = m.G1
	if fQ == 2 {
		goto bv
	}
	a8 = c
	w = ao
	ce = a6
bw:
	fY = m.G1
	if fY == 2 {
		goto bx
	}
	a9 = a6
by:
	f5 = m.G1
	if f5 == 0 {
		goto bz
	}
	cf = a6
	ap = ce
bA:
	f7 = m.G1
	if f7 == 0 {
		goto bB
	}
bC:
	f9 = m.G1
	cg = 0
	if base.B2i32(f9 == cg)|base.B2i32(a9 == cg) != 0 {
		goto bD
	}
	bb = w
bE:
	gc = m.G1
	if gc == 0 {
		goto bF
	}
bG:
	aq = bb
bH:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a9 == 1) != 0 {
		goto bI
	}
	ci = aq
bJ:
	gg = m.G1
	if gg == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gr = m.G1
	if gr == 1 {
		f = z
		g = G
		h = o
		i = c
		j = ao
		l = p
		n = u
		k = 10
		goto a
	}
	bd = cl
	goto al
bv:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 12
	fU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a7)))
	fW = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = fV
	w = fW
	ce = fX
	goto bw
m:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = ck
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = ap
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 12
	cl = 0
	goto l
bx:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a9 = f4
	goto by
bz:
	f6 = m.G0
	ba = f6 - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = w
	cf = base.B2i32(w == 0)
	ap = ba
	goto bA
bB:
	if cf != 0 {
		goto n
	}
	if w&3 != 0 {
		goto n
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if f8&31 == 5 {
		aq = w
		goto bH
	}
n:
	goto bC
bD:
	m.StepsLeft = b - 1
	ga = Fn4368(m, w, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		cj = w
		ck = 0
		goto m
	}
	bb = ga
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bb
	goto bG
bI:
	m.StepsLeft = b - 1
	ge = Fn5907(m, a8, aq)
	a = m.M
	b = m.StepsLeft
	ch = 1
	gf = m.G1
	if gf == ch {
		cj = aq
		ck = ch
		goto m
	}
	ci = ge
	goto bJ
bK:
	m.G0 = ap + 16
	cl = ci
	goto l
am:
	cm = 1
	m.StepsLeft = b - 1
	gt = Fn5839(m, c, 16927317, cm)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == cm {
		f = z
		g = G
		h = o
		i = c
		j = bd
		l = p
		n = u
		k = 11
		goto a
	}
	be = gt
	goto an
ao:
	cn = z + 4
	bf = G - 1
	if bf != 0 {
		z = cn
		G = bf
		aZ = be
		goto af
	}
	co = cn
	cp = bf
	goto ap
aq:
	bg = c + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gx&32 != 0 {
		goto bL
	}
	cq = bg
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	gA = 41
	*(*uint8)(unsafe.Add(a, uint32(cq+gz-1))) = uint8(gA)
	cr = bg
	goto ar
bL:
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	cq = gy
	goto bM
as:
	gC = m.G1
	if gC == 2 {
		goto bN
	}
	as = av
	bh = V
	bi = aw
	bj = o
bO:
	gL = m.G1
	if gL == 2 {
		goto bP
	}
	bk = 0
bQ:
	gS = m.G1
	cs = 0
	if base.B2i32(gS == cs)|base.B2i32(bk == cs) != 0 {
		goto bR
	}
	bl = as
bS:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bk == 1) != 0 {
		goto bT
	}
bU:
	gX = m.G1
	if gX == 0 {
		goto bV
	}
bW:
	g7 = m.G1
	if g7 == 1 {
		f = R
		g = S
		h = o
		i = T
		j = U
		l = p
		n = u
		k = 12
		goto a
	}
	goto at
bN:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 16
	gG = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(ar)))
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = gH
	bh = gI
	bi = gJ
	bj = gK
	goto bO
o:
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cv
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 4
	g3 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cu
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bj
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 16
	goto bW
bP:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bk = gR
	goto bQ
bR:
	m.StepsLeft = b - 1
	gT = Fn7219(m, as, bh, bi, bj)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		cu = as
		cv = 0
		goto o
	}
	bl = gT
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2398(m, bl)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gW = m.G1
	if gW == ct {
		cu = bl
		cv = ct
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cH, cI, cJ, cK, cL, e, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, c, ay, az, aA, i, bq, br, aB, aC, aD, V, cX, cY, cZ int32
	var c0, c1, c2, c3, l, c4, c5, W, bs, c6, I, bt, c7, aE, aF, aG int32
	var X, d, aH, Y, c8, bu, Z, c9, da, db, dc, dd, aa, de, df, dg int32
	var dh, ab, aI, aJ, aK, di, dj, dk, dl, dm, dn, do, aL, dp, dq, ac int32
	var dr, bv, bw, ds, dt, J, du, dv, dw, dx, aM, aN, aO, dy, dz, bx int32
	var dA, by, dB, bz, bA, bB, bC, bD, dC, dD, dE, dF, dG, dH, ad, dI int32
	var dJ, dK, bE, dL, n, dM, K, bF, dN, dO, bG, ae, dP, dQ, bH, bI int32
	var s, j, dR, bJ, bK, dS, t, bL, dT, bM, dU, bN, L, u, v, dV int32
	var bO, dW, dX, dY, dZ, d0, d1, d2, d3, aP, d4, d5, d6, d7, d8, d9 int32
	var ea, bP, eb, ec, aQ, bQ, af, ed, bR, ee, ef, bS, eg, eh, ei, ej int32
	var ek, el, bT, em, en, eo, ep, eq, aR, bU, er, aS, es, ag, et, ah int32
	var eu, ev, ew, ex, ey, aT, ez, eA, eB, N, bV, bW, eC, eD, eE, eF int32
	var eG, eH, eI, aU, eJ, eK, eL, ai, aV, eM, aj, eN, eO, eP, w, x int32
	var O, bX, eQ, eR, eS, bY, P, bZ, eT, ak, eU, b0, eV, eW, aW, eX int32
	var b1, aX, eY, eZ, b2, e0, b3, Q, e1, e2, b4, aY, e3, e4, b5, al int32
	var e5, b6, b7, b8, e6, e7, e8, e9, fa, fb, aZ, fc, fd, fe, b9, ff int32
	var ca, o, R, S, p, fg, cb, cc, fh, a0, fi, a1, a2, fj, fk, a3 int32
	var fl, cd, am, fm, a4, fn, an, fo, fp, fq, ce, T, fr, fs, cf, ft int32
	var ao, fu, cg, ch, fv, a5, fw, fx, fy, fz, fA, a6, fB, fC, fD, U int32
	var ci, cj, fE, fF, fG, fH, fI, fJ, fK, ck, fL, cl, fM, ap, aq, fN int32
	var cm, a7, fO, fP, q, fQ, a8, cn, fR, co, cp, fS, fT, fU, fV, fW int32
	var fX, a9, fY, fZ, f0, cq, f1, cr, cs, ba, f2, ar, f3, as, at, y int32
	var f4, bb, f5, f6, r, ct, cu, bc, bd, f7, au, f8, f9, ga, gb, gc int32
	var be, gd, ge, gf, cv, cw, cx, gg, gh, gi, gj, gk, gl, gm, cy, gn int32
	var gp, bf, bg, gq, av, bh, bi, gr, cz, gs, gt, cA, gu, gv, gw, gx int32
	var gy, gz, gA, bj, gB, gC, gD, cB, gE, bk, gF, g, h, gG, bl, cC int32
	var cD, gH, cE, gI, gJ, gK, gL, gM, aw, gN, gO, gP, gQ, bm, bn, bo int32
	var bp, gR, gS, gT, gU, gV, gW, gX, gY, cF, cG, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, ax, g8, g9, ha, hb, hc, z, A, B, C, D, E int32
	var F, G, H, hd, he, hf, hg, hh, hi, f, hj, hk, hl int32
	_ = gZ
	k = 0
	cH = m.G1
	if cH == 2 {
		goto u
	}
	c = l0
	ay = l1
	az = l2
	aA = l3
	i = l4
	bq = k
	br = k
	aB = k
	aC = k
	aD = k
	V = k
v:
	cX = m.G1
	if cX == 2 {
		goto w
	}
	l = k
x:
	c4 = m.G1
	if c4 == 0 {
		goto y
	}
	X = aA
	d = bq
	aH = br
	Y = aC
z:
	c8 = m.G1
	bu = 0
	if base.B2i32(c8 == bu)|base.B2i32(l == bu) != 0 {
		goto A
	}
	n = aD
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	s = X
	j = aH
D:
	dR = m.G1
	if dR == 0 {
		goto E
	}
	L = aB
	u = Y
	v = V
F:
	dV = m.G1
	bO = 0
	if v&base.B2i32(dV == bO) == bO {
		goto G
	}
	ag = s
H:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ca = ag
J:
	o = L
	R = u
	S = v
	p = ca
g:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	ao = i
L:
	fu = m.G1
	if fu|ao == 0 {
		goto M
	}
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	cr = ao
O:
	cs = p
	ba = cr
P:
	f2 = m.G1
	if f2 == 0 {
		goto Q
	}
	at = cs
	y = ba
R:
	f4 = m.G1
	if f4 == 0 {
		goto S
	}
	bc = c
	bd = y
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bk = bc
V:
	gF = m.G1
	if gF == 0 {
		goto W
	}
X:
	g = bk
	h = bd
a:
	gG = m.G1
	if gG == 0 {
		goto Y
	}
	cD = h
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(l == 5) != 0 {
		goto aa
	}
ab:
	hc = m.G1
	if hc == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
u:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 44
	cL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cM
	ay = cW
	az = cN
	aA = cO
	i = cP
	bq = cQ
	br = cR
	aB = cS
	aC = cT
	aD = cU
	V = cV
	goto v
b:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = H
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 44
	m.StepsLeft = b
	return
w:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	l = c3
	goto x
y:
	c5 = m.G0
	W = c5 - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = aA
	bs = 16825233
	c6 = base.B2i32(base.I32_popcnt(c) != 1)
	if base.I32_popcnt(c) != 1 {
		aE = bs
		aF = c6
		aG = aC
		goto h
	}
	I = base.I32_ctz(c)
	bt = base.B2i32(16 < uint32(I))
	if 16 < uint32(I) {
		aE = bs
		aF = I
		aG = bt
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[91])))
	aE = c7
	aF = I
	aG = bt
h:
	X = aE
	d = W
	aH = aF
	Y = aG
	goto z
A:
	Z = 0
	c9 = m.G1
	if c9 == 2 {
		goto ae
	}
	ab = X
	aI = Z
	aJ = Z
	aK = Z
af:
	di = m.G1
	if di == 2 {
		goto ag
	}
	aL = Z
ah:
	dp = m.G1
	if dp == 0 {
		goto ai
	}
	ac = ab
aj:
	dr = m.G1
	bv = 0
	if base.B2i32(dr == bv)|base.B2i32(aL == bv) != 0 {
		goto ak
	}
al:
	dt = m.G1
	if dt == 0 {
		goto am
	}
	J = ac
an:
	du = m.G1
	if du == 0 {
		goto ao
	}
	aM = aI
	aN = aJ
	aO = aK
ap:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aL == 1) != 0 {
		goto aq
	}
	by = J
ar:
	dB = m.G1
	if dB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		z = c
		A = X
		B = i
		C = aH
		D = aB
		E = Y
		F = aD
		G = V
		H = 0
		goto b
	}
	n = bE
	goto B
ae:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = de
	aI = dh
	aJ = df
	aK = dg
	goto af
j:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bD
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bA
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 16
	bE = 0
	goto i
ag:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aL = do
	goto ah
ai:
	if ab != 0 {
		J = ab
		goto an
	}
	dq = *(*int32)(unsafe.Add(a, _consts[21]))
	ac = dq
	goto aj
ak:
	bw = 0
	m.StepsLeft = b - 1
	Fn2269(m, ac, 16831490, bw)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bz = ac
		bA = aI
		bB = aJ
		bC = aK
		bD = bw
		goto j
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dv = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	dw = Fn8120(m, J)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = dw
	aN = dx
	aO = dv
	goto ap
aq:
	m.StepsLeft = b - 1
	dz = Fn5801(m, aO, J, aM, aN)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dA = m.G1
	if dA == bx {
		bz = J
		bA = aM
		bB = aN
		bC = aO
		bD = bx
		goto j
	}
	by = dz
	goto ar
as:
	bE = by
	goto i
C:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	bF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	dO = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bG = dN + dO<<2
	if uint32(bF) < uint32(bG) {
		goto at
	}
au:
	bI = 0
av:
	s = bI
	j = K
	goto D
at:
	ae = bF
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ&128 == 0 {
		goto ax
	}
	bH = ae + 28
	if uint32(bH) < uint32(bG) {
		ae = bH
		goto aw
	}
	goto au
ax:
	bI = ae
	goto av
E:
	if s == 0 {
		goto ay
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dS = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	t = *(*int32)(unsafe.Add(a, uint32(dS+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == bJ {
		goto k
	}
	if t&3 != 0 {
		goto k
	}
	if bL&31 == 5 {
		bN = t
		goto az
	}
k:
	if bL&8192 != 0 {
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bM = dT
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dU
az:
	L = bN
	u = bK
	v = base.B2i32(c&266 == bJ)
	goto F
ay:
	o = 2
	R = Y
	S = V
	p = 0
	goto g
aA:
	bM = t + 12
	goto aB
G:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 1) != 0 {
		goto aC
	}
	aS = s
aD:
	es = m.G1
	if es == 0 {
		o = L
		R = u
		S = v
		p = aS >> 1
		goto g
	}
	ag = aS
	goto H
aC:
	dX = m.G1
	if dX == 2 {
		goto aE
	}
	aP = u
aF:
	d4 = m.G1
	if d4 == 2 {
		goto aG
	}
	bP = 0
aH:
	eb = m.G1
	if eb == 0 {
		goto aI
	}
	af = aP
aJ:
	ed = m.G1
	bR = 0
	if base.B2i32(ed == bR)|base.B2i32(bP == bR) != 0 {
		goto aK
	}
	bS = af
aL:
	eg = m.G1
	if eg == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = 1
	er = m.G1
	if er == bU {
		z = c
		A = s
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = bU
		goto b
	}
	aS = aR
	goto aD
aE:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	aP = d3
	goto aF
aN:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = 0
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bT
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = af
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bT
	aR = 0
	goto d
aG:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bP = ea
	goto aH
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ec+36)))
	if !(0 <= aQ+1073741824) {
		af = aQ
		goto aJ
	}
	bQ = 1
	aR = aQ<<(uint(bQ)%32) | bQ
	goto d
aK:
	m.StepsLeft = b - 1
	ee = Fn1546(m, af)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto aN
	}
	bS = ee
	goto aL
aM:
	aR = bS
	goto d
I:
	ah = 0
	eu = m.G1
	if eu == 2 {
		goto aO
	}
	N = ag
	bV = ah
	bW = ah
aP:
	eC = m.G1
	if eC == 2 {
		goto aQ
	}
	aU = ah
aR:
	eJ = m.G1
	if eJ == 0 {
		goto aS
	}
	ai = bV
	aV = bW
aT:
	eM = m.G1
	if eM == 0 {
		goto aU
	}
	w = N
	x = ai
	O = aV
	bX = ah
aV:
	eQ = m.G1
	if eQ == 0 {
		goto aW
	}
	P = x
	bZ = bX
aX:
	eT = m.G1
	if eT == 0 {
		goto aY
	}
	ak = w
aZ:
	eU = m.G1
	b0 = 0
	if base.B2i32(eU == b0)|base.B2i32(aU == b0) != 0 {
		goto a0
	}
	aW = P
a1:
	eX = m.G1
	if eX == 0 {
		Q = aW
		goto l
	}
	b1 = ak
	aX = aW
a2:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aU == 1) != 0 {
		goto a3
	}
	b3 = aX
a4:
	Q = b3
l:
	e1 = m.G1
	if e1 == 0 {
		goto a5
	}
	b4 = Q
a6:
	aY = b4
a7:
	e3 = m.G1
	if e3 == 0 {
		goto a8
	}
	b5 = aY
a9:
	al = b5
e:
	e5 = m.G1
	if e5 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		z = c
		A = ag
		B = i
		C = j
		D = L
		E = u
		F = n
		G = v
		H = 2
		goto b
	}
	ca = b9
	goto J
aO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 12
	ey = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	eA = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	N = ez
	bV = eA
	bW = eB
	goto aP
n:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b8
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b6
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = O
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b9 = 0
	goto m
aQ:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aU = eI
	goto aR
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(N+16)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	ai = 0
	aV = eL & 128
	goto aT
aU:
	if aV != 0 {
		al = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(N+8)))
	eN = base.B2i32(aj == 0)
	if aj == 0 {
		al = ai
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	w = eP
	x = eO
	O = aj
	bX = eN
	goto aV
aW:
	if w != 0 {
		bY = *(*int32)(unsafe.Add(a, uint32(x)))
		P = bY
		bZ = base.B2i32(bY == w)
		goto aX
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(x+84))))
	if eR&31 == 0 {
		aY = x
		goto a7
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x+36)))
	Q = eS
	goto l
aY:
	if bZ != 0 {
		b1 = w
		aX = P
		goto a2
	}
	ak = (w - P) >> 2
	goto aZ
a0:
	m.StepsLeft = b - 1
	eV = Fn3949(m, O, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		b6 = ak
		b7 = P
		b8 = 0
		goto n
	}
	aW = eV
	goto a1
a3:
	m.StepsLeft = b - 1
	eZ = Fn3948(m, O, 0)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	e0 = m.G1
	if e0 == b2 {
		b6 = b1
		b7 = aX
		b8 = b2
		goto n
	}
	b3 = eZ
	goto a4
a5:
	if Q != 0 {
		al = Q
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b4 = e2
	goto a6
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	b5 = e4
	goto a9
ba:
	b9 = al
	goto m
K:
	if i == 0 {
		goto bb
	}
	T = i
bc:
	if T&3 != 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if fr&31 != 28 {
		goto o
	}
	cf = 4
bd:
	ft = *(*int32)(unsafe.Add(a, uint32(cf+T)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	ao = base.B2i32(p+1073741824 < 0)
	goto L
bb:
	cb = d + 28
	cc = d + 24
	fh = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fh+16)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fi&2 == 0 {
		goto be
	}
	cd = a0
bf:
	am = *(*int32)(unsafe.Add(a, uint32(cd-8)))
	if am == 0 {
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	switch int32(uint32(fm)>>12)&31 - 2 {
	case 0:
		goto bg
	default:
	case 4:
		an = am
		goto f
	}
c:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ce == 0 {
		goto p
	}
	T = ce
	goto bc
f:
	if cb != 0 {
		goto bh
	}
bi:
	if cc == 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an+16)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = fq
	goto c
be:
	a1 = a0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1-8)))
	if a2 != 0 {
		goto bk
	}
bl:
	fk = *(*int32)(unsafe.Add(a, uint32(a1-4)))
	a3 = fk & -4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fl&2 == 0 {
		a1 = a3
		goto bj
	}
	cd = a3
	goto bf
bk:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fj&126976 == 24576 {
		an = a2
		goto f
	}
	goto bl
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if a4 == 0 {
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fn&126976 != 24576 {
		goto c
	}
	an = a4
	goto f
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(an+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+32)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = fp
	goto bi
o:
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if fs&8223 != 8194 {
		goto p
	}
	cf = 68
	goto bd
M:
	cg = 1
	ch = p << (uint(cg) % 32)
	cs = ch
	ba = ch | cg
	goto P
N:
	a5 = 0
	fw = m.G1
	if fw == 2 {
		goto bm
	}
	U = p
	ci = a5
	cj = a5
bn:
	fE = m.G1
	if fE == 2 {
		goto bo
	}
	ck = a5
bp:
	fL = m.G1
	if fL == 0 {
		goto bq
	}
	ap = ci
	aq = cj
br:
	fN = m.G1
	cm = 0
	if base.B2i32(fN == cm)|base.B2i32(ck == cm) != 0 {
		goto bs
	}
	q = ap
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f1 = m.G1
	if f1 == 1 {
		z = c
		A = p
		B = ao
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 3
		goto b
	}
	cr = cq
	goto O
bm:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(a6)))
	fC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	U = fB
	ci = fC
	cj = fD
	goto bn
bv:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = U
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = aq
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cq = 0
	goto q
bo:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	ck = fK
	goto bp
bq:
	cl = U >> 31
	fM = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = fM
	aq = cl ^ U - cl
	goto br
bs:
	a7 = 1
	m.StepsLeft = b - 1
	fO = Fn1529(m, ap, a7, a7)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == a7 {
		goto bv
	}
	q = fO
	goto bt
bu:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8&16384 != 0 {
		goto bw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = aq
	co = a8
	cp = 1
bx:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cp
	if U < 0 {
		goto by
	}
bz:
	cq = q
	goto q
bw:
	cn = a8&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	co = cn
	cp = aq
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(q))) = co & -8193
	goto bz
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ar == 0 {
		as = 2
		goto r
	}
	if ar&1 != 0 {
		as = ar<<8 | 14
		goto r
	}
	m.StepsLeft = b - 1
	f3 = Fn6218(m, ar)
	a = m.M
	b = m.StepsLeft
	as = f3
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	at = base.B2i32(c == 64)
	y = as
	goto R
S:
	if at != 0 {
		g = c
		h = y
		goto a
	}
	if c == 32 {
		g = c
		h = y
		goto a
	}
	if az == 0 {
		g = c
		h = y
		goto a
	}
	if o == 2 {
		g = c
		h = y
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bb+16)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if f6&128 != 0 {
		g = c
		h = bb
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if r == 0 {
		g = c
		h = r
		goto a
	}
	if r&3 != 0 {
		g = c
		h = r
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = base.B2i32(ct&127007 != 28698)
	if ct&127007 != 28698 {
		g = cu
		h = r
		goto a
	}
	bc = cu
	bd = r
	goto T
U:
	au = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	cv = au
	cw = au
	cx = au
bB:
	gg = m.G1
	if gg == 2 {
		goto bC
	}
	cy = au
bD:
	gn = m.G1
	if gn == 0 {
		goto bE
	}
	av = cv
	bh = cw
	bi = cx
bF:
	gr = m.G1
	cz = 0
	if base.B2i32(gr == cz)|base.B2i32(cy == cz) != 0 {
		goto bG
	}
	cA = av
bH:
	gu = m.G1
	if gu == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gE = m.G1
	if gE == 1 {
		z = bc
		A = at
		B = bd
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 4
		goto b
	}
	bk = cB
	goto V
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 12
	gc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(be)))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cv = gf
	cw = gd
	cx = ge
	goto bB
bJ:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 12
	cB = 0
	goto s
bC:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cy = gm
	goto bD
bE:
	gp = m.G0
	bf = gp - 16
	m.G0 = bf
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	gq = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	av = bg
	bh = bf
	bi = gq
	goto bF
bG:
	m.StepsLeft = b - 1
	gs = Fn7111(m, av, bi)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto bJ
	}
	cA = gs
	goto bH
bI:
	m.G0 = bh + 16
	cB = cA
	goto s
W:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bk
	goto X
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bl != 0 {
		goto bK
	}
	cC = 2
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cC
	cD = bl
	goto Z
bK:
	cC = bl
	goto bL
aa:
	cE = 2
	gI = m.G1
	if gI == cE {
		goto bM
	}
	bm = ay
	bn = 6
	bo = d
	bp = cE
bN:
	gR = m.G1
	gS = m.G1
	if gS == 2 {
		goto bO
	}
	cF = 0
bP:
	if base.B2i32(gR == 0)|base.B2i32(cF == 0) != 0 {
		goto bQ
	}
bR:
	g1 = m.G1
	if g1 == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hb = m.G1
	if hb == 1 {
		z = g
		A = at
		B = cD
		C = j
		D = o
		E = R
		F = n
		G = S
		H = 5
		goto b
	}
	goto ab
bM:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 16
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = *(*int32)(unsafe.Add(a, uint32(aw)))
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bm = gN
	bn = gO
	bo = gP
	bp = gQ
	goto bN
bS:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = cG
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bp
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 16
	goto t
bO:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cF = gY
	goto bP
bQ:
	cG = 0
	m.StepsLeft = b - 1
	gZ = Fn4695(m, bm, bn, bo, bp, cG)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		goto bS
	}
	goto bR
ac:
	m.G0 = d + 32
	goto ad
}
func Fn7698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, g, h, D, aT, aU, ac, ad, ae, af, ag, b1, b2, b3, b4, b5 int32
	var b6, b7, r, b8, b9, aV, ca, E, d, cb, aW, cc, aX, ah, aY, s int32
	var ai, aj, ak, al, cd, aZ, t, a0, a1, l, a2, u, v, w, F, a3 int32
	var i, am, G, ce, a4, cf, an, a5, H, x, a6, ao, a7, cg, a8, ap int32
	var a9, y, I, z, A, B, ch, ba, ci, cj, aq, ar, as, C, at, ck int32
	var J, cl, bb, cm, bc, au, K, av, aw, ax, cn, co, cp, cq, cr, cs int32
	var ct, n, cu, cv, cw, cx, cy, cz, L, bd, ay, az, aA, aB, cA, cB int32
	var cC, cD, cE, cF, cG, be, cH, bf, j, bg, cI, cJ, aC, bh, bi, N int32
	var cK, bj, cL, cM, bk, k, cN, cO, cP, cQ, cR, cS, cT, cU, o, cV int32
	var cW, cX, bl, bm, cY, aD, cZ, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var c0, bn, c1, c2, c3, c4, c5, c6, c7, bo, c8, c9, da, db, dc, dd int32
	var de, bp, df, dg, p, aN, dh, bq, di, dj, dk, dl, dm, dn, do, dp int32
	var br, dq, dr, ds, dt, du, dv, dw, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, dx, bB, dy, dz, dA, dB, dC, dD, dE, bC, dF, dG, dH, dI, dJ int32
	var dK, dL, bD, dM, dN, q, aO, dO, bE, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, bF, dX, dY, dZ, d0, d1, d2, d3, O, P, Q, R, S, T, U int32
	var V, W, X, d4, d5, d6, d7, d8, d9, f, ea, eb, ec int32
	var ed, Y, bG, aP, ee, bH, aQ, ef, bI, bJ, bK, Z, aa, aR, eg, eh int64
	var aS, bL, ab int64
	_, _ = di, dP
	c = 0
	bM = m.G1
	if bM == 2 {
		goto d
	}
	g = l0
	h = l1
	D = c
	aT = c
	aU = c
	ac = c
	ad = c
	ae = c
	af = c
	ag = c
	Y = 0
e:
	b1 = m.G1
	if b1 == 2 {
		goto f
	}
	r = c
g:
	b8 = m.G1
	if b8 == 0 {
		goto h
	}
	E = aT
	d = aU
i:
	cb = m.G1
	if cb == 0 {
		goto j
	}
	aZ = h
	t = D
	a0 = E
	a1 = ac
	l = ad
	a2 = ae
	u = af
	v = ag
	bG = Y
k:
	w = g
	F = aZ
	a3 = c
	i = a0
	am = a1
	G = a2
	aP = bG
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto m
	}
	a4 = a3
	aQ = aP
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	y = w
	I = F
	z = i
	A = am
	B = G
	Z = aQ
p:
	ch = m.G1
	ba = 0
	if base.B2i32(ch == ba)|base.B2i32(r == ba) != 0 {
		goto q
	}
r:
	cj = m.G1
	if cj == 0 {
		au = y
		K = I
		av = z
		aw = A
		ax = B
		aR = Z
		goto s
	}
	aq = y
	ar = I
	as = z
	C = A
	at = B
	aa = Z
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	bb = ar
v:
	cm = m.G1
	if cm != 0 {
		goto w
	}
	bc = base.I32_wrap_i64(aa)
x:
	au = aq
	K = bc
	av = as
	aw = C
	ax = at
	aR = aa
s:
	cn = m.G1
	if cn == 0 {
		goto y
	}
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	aD = K
B:
	cZ = m.G1
	if cZ == 0 {
		goto C
	}
	aE = au
	aF = aD
	aG = t
	aH = av
	aI = aw
	aJ = l
	aK = ax
	aL = u
	aM = v
	aS = aR
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto E
	}
F:
	dw = m.G1
	if dw == 0 {
		goto G
	}
	bs = aE
	bt = aF
	bu = aG
	bv = aH
	bw = aI
	bx = aJ
	by = aK
	bz = aL
	bA = aM
	bL = aS
H:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if d3 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 48
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g = bR
	h = bS
	D = b0
	aT = bT
	aU = bU
	ac = bV
	ad = bW
	ae = bX
	af = bY
	ag = bZ
	Y = ed
	goto e
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = X
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 48
	m.StepsLeft = b
	return 0
f:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	r = b7
	goto g
h:
	b9 = m.G0
	aV = b9 - 32
	m.G0 = aV
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	E = base.B2i32(ca != 128)
	d = aV
	goto i
j:
	if E != 0 {
		aE = g
		aF = h
		aG = D
		aH = E
		aI = ac
		aJ = ad
		aK = ae
		aL = af
		aM = ag
		aS = Y
		goto D
	}
	aW = g + 28
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 1
	ah = cc + aX
	*(*int32)(unsafe.Add(a, uint32(aW))) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ai = aY - s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s - aj
	ak = s + aX
	al = aY - ak
	if al <= 0 {
		bs = g
		bt = h
		bu = D
		bv = s
		bw = ai
		bx = al
		by = aj
		bz = ah
		bA = ak
		bL = Y
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = 1
	t = cd
	a0 = s
	a1 = ai
	l = al
	a2 = aj
	u = ah
	v = ak
	bG = 0
	goto k
m:
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(F+i))))
	bH = ee + aP*10 - 48
	a4 = base.B2i32(uint64(bH) < 1073741824)
	aQ = bH
	goto n
o:
	if a4 != 0 {
		aq = w
		ar = F
		as = i
		C = am
		at = G
		aa = aQ
		goto t
	}
	an = 0
	a5 = l + 1
	H = i
	x = a5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < 8 {
		goto M
	}
	a6 = 8
	ef = *(*int64)(unsafe.Add(a, uint32(H)))
	bI = ef ^ base.I64_extend_i32_u(an)*72340172838076673
	bJ = -9187201950435737472
	if (72340172838076672-bI|bI)&bJ == bJ {
		H = H + a6
		x = x - a6
		goto L
	}
N:
	ao = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ao + H
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cg == an {
		ap = a7
		goto P
	}
	a8 = ao + 1
	if x != a8 {
		ao = a8
		goto O
	}
Q:
	ap = 0
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	if ap != 0 {
		goto R
	}
	a9 = a5
S:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a9
	bK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bK
	y = w + 264
	I = an
	z = w + 4
	A = v - G
	B = d + 8
	Z = bK
	goto p
M:
	if x == 0 {
		goto Q
	}
	goto N
R:
	a9 = ap - i
	goto S
q:
	m.StepsLeft = b - 1
	Fn7501(m, z, y, A, l, 321, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		O = y
		P = I
		Q = t
		R = z
		S = A
		T = l
		U = B
		V = u
		W = v
		ab = Z
		X = 0
		goto a
	}
	goto r
u:
	J = ar + 1
	cl = base.B2i32(C != J)
	if C != J {
		w = aq
		F = J
		a3 = cl
		i = as
		am = C
		G = at
		aP = aa
		goto l
	}
	bb = J
	goto v
w:
	bc = bb
	goto x
y:
	eg = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eg
	goto z
A:
	cp = m.G1
	if cp == 2 {
		goto T
	}
	L = t
	bd = c
	ay = u
	az = d
	aA = K
	aB = c
U:
	cA = m.G1
	if cA == 2 {
		goto V
	}
	be = c
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	j = bd
	bg = c
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
aa:
	cK = m.G1
	bj = 0
	if base.B2i32(cK == bj)|base.B2i32(be == bj) != 0 {
		goto ab
	}
	bk = j
ac:
	k = bk
ad:
	cN = m.G1
	if cN == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = 1
	cY = m.G1
	if cY == bm {
		O = au
		P = K
		Q = t
		R = av
		S = aw
		T = l
		U = ax
		V = u
		W = v
		ab = aR
		X = bm
		goto a
	}
	aD = bl
	goto B
T:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = cu
	bd = cy
	ay = cz
	az = cw
	aA = cx
	aB = cv
	goto U
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = j
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 24
	bl = 0
	goto b
V:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	be = cG
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	j = bf
	bg = base.B2i32(bf == 0)
	goto Y
Z:
	if bg != 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bh = cJ - aC
	bi = j + aC
	N = (-12 - bi) & 3
	if uint32(bh) < uint32(N) {
		goto c
	}
	if !(uint32(bh-N) < 20) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = N + aC + 20
		k = N + (bi + 12)
		goto ad
	}
c:
	goto aa
ab:
	m.StepsLeft = b - 1
	cL = Fn7452(m, L, 20, 4)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto af
	}
	bk = cL
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aB)
	cO = 112
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cO)
	eh = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eh
	bl = k
	goto b
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return aD
E:
	bn = 0
	c1 = m.G1
	if c1 == 2 {
		goto ag
	}
	bo = bn
ah:
	c8 = m.G1
	if c8 == 2 {
		goto ai
	}
	bp = bn
aj:
	df = m.G1
	if df == 0 {
		goto ak
	}
	aN = bo
al:
	dh = m.G1
	bq = 0
	if base.B2i32(dh == bq)|base.B2i32(bp == bq) != 0 {
		goto am
	}
an:
	dk = m.G1
	if dk == 0 {
		goto ao
	}
ap:
	dv = m.G1
	if dv == 1 {
		O = aE
		P = aF
		Q = aG
		R = aH
		S = aI
		T = aJ
		U = aK
		V = aL
		W = aM
		ab = aS
		X = 2
		goto a
	}
	goto F
ag:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bo = c7
	goto ah
aq:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + br
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aN
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + br
	goto ap
ai:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bp = de
	goto aj
ak:
	dg = m.G0
	p = dg - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5891
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16853926
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(p))) = 16907817
	aN = p
	goto al
am:
	m.StepsLeft = b - 1
	di = Fn8087(m, 18620688, 16972695, aN)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bB = 0
	dy = m.G1
	if dy == 2 {
		goto ar
	}
	bC = bB
as:
	dF = m.G1
	if dF == 2 {
		goto at
	}
	bD = bB
au:
	dM = m.G1
	if dM == 0 {
		goto av
	}
	aO = bC
aw:
	dO = m.G1
	bE = 0
	if base.B2i32(dO == bE)|base.B2i32(bD == bE) != 0 {
		goto ax
	}
ay:
	dR = m.G1
	if dR == 0 {
		goto az
	}
aA:
	d2 = m.G1
	if d2 == 1 {
		O = bs
		P = bt
		Q = bu
		R = bv
		S = bw
		T = bx
		U = by
		V = bz
		W = bA
		ab = bL
		X = 3
		goto a
	}
	goto J
ar:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bC = dE
	goto as
aB:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bF
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aO
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bF
	goto aA
at:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bD = dL
	goto au
av:
	dN = m.G0
	q = dN - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5859
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16819442
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(q))) = 16920575
	aO = q
	goto aw
ax:
	m.StepsLeft = b - 1
	dP = Fn8087(m, 18620688, 16972695, aO)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bt, bu, bv, bw, bx, i, by, bz, bA, bB, bC, bD, bE, bF, g int32
	var p, F, ax, Y, ay, az, Z, bG, bH, bI, bJ, bK, bL, bM, aa, bN int32
	var bO, v, aA, c, G, H, bP, aB, bQ, bR, bS, bT, ab, I, aC, J int32
	var w, aD, ac, aE, bU, aF, aG, K, aH, L, bV, bW, bX, N, ad, O int32
	var P, bY, Q, ae, aI, af, x, ag, ah, aJ, aK, ai, bZ, b0, b1, b2 int32
	var b3, b4, j, b5, b6, b7, b8, b9, ca, cb, aj, h, q, y, aL, o int32
	var ak, cc, cd, ce, cf, cg, ch, ci, r, cj, ck, aM, d, aN, cl, aO int32
	var aP, R, S, al, aQ, cm, am, cn, aR, aS, T, U, co, aT, cp, cq int32
	var aU, k, V, cr, cs, s, aV, aW, W, an, ao, ct, cu, aX, cv, aY int32
	var ap, e, cw, cx, cy, cz, cA, cB, cC, cD, cE, aZ, cF, a0, a1, cG int32
	var cH, cI, a2, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aq, ar, as, cS int32
	var a3, cT, cU, cV, cW, cX, cY, cZ, a4, c0, c1, c2, c3, c4, c5, c6 int32
	var a5, c7, c8, t, at, c9, a6, da, db, dc, dd, de, df, dg, dh, a7 int32
	var di, dj, dk, dl, dm, dn, do, a8, a9, ba, dp, bb, dq, dr, ds, dt int32
	var du, dv, dw, bc, dx, dy, dz, dA, dB, dC, dD, bd, dE, dF, u, au int32
	var dG, be, dH, dI, dJ, dK, dL, dM, dN, dO, bf, dP, dQ, dR, dS, dT int32
	var dU, dV, z, A, B, C, dW, dX, dY, dZ, d0, d1, l, d2, d3, d4 int32
	var bg, d5, d6, d7, bh, bi, bj, bk, bl, bm, bn, bo, d8, d9, ea, eb int32
	var ec, ed, n, ee, ef, eg int32
	var eh, bp, bq, ei, ej, X, br, av, ek, D, aw, bs, E int64
	_, _, _ = bY, da, dH
	f = 0
	bt = m.G1
	if bt == 2 {
		goto f
	}
	g = l0
	p = l1
	F = l2
	ax = f
	Y = f
	ay = f
	az = f
	Z = f
g:
	bG = m.G1
	if bG == 2 {
		goto h
	}
	aa = f
i:
	bN = m.G1
	if bN == 0 {
		goto j
	}
	c = ax
	G = ay
	H = az
k:
	bP = m.G1
	aB = 0
	if base.B2i32(bP == aB)|base.B2i32(aa == aB) != 0 {
		goto l
	}
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	af = g
	x = p
	ag = F
	ah = Y
	aJ = G
	aK = H
	ai = Z
o:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(aa == 1) != 0 {
		goto p
	}
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return
f:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 32
	bx = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	g = by
	p = bz
	F = bA
	ax = bB
	Y = bF
	ay = bD
	az = bC
	Z = bE
	goto g
c:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bo
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bl
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bk
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 32
	m.StepsLeft = b
	return
h:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aa = bM
	goto i
j:
	bO = m.G0
	v = bO - 32
	m.G0 = v
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	c = v
	G = aA
	H = v + 16
	goto k
l:
	m.StepsLeft = b - 1
	Fn7855(m, H, g, p)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		bh = g
		bi = p
		bj = F
		bk = Y
		bl = G
		bm = H
		bn = Z
		bo = 0
		goto c
	}
	goto m
n:
	bS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if I != 0 {
		goto t
	}
	K = G
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if K != 0 {
		goto v
	}
	aH = I
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	L = *(*int32)(unsafe.Add(a, uint32(F+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(g+452)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+380)))
	bX = *(*int32)(unsafe.Add(a, uint32(g+388)))
	N = 0
	ad = bW - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(ad-N)>>1) + N
	P = *(*int32)(unsafe.Add(a, uint32(bX+O<<2)))
	if P == L {
		aI = O
		goto y
	}
	bY = base.B2i32(uint32(P) < uint32(L))
	if uint32(P) < uint32(L) {
		goto z
	}
	Q = N
A:
	if uint32(P) < uint32(L) {
		goto B
	}
	ae = O - 1
C:
	if uint32(Q) <= uint32(ae) {
		N = Q
		ad = ae
		goto x
	}
	aI = Q - 1
y:
	ei = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ei
	af = g + 264
	x = bV + aI
	ag = g + 4
	ah = bT
	aJ = K
	aK = I
	ai = bS
	goto o
t:
	aC = 0
	J = ab
	w = I
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(w) < 8 {
		goto E
	}
	aD = 8
	eh = *(*int64)(unsafe.Add(a, uint32(J)))
	bp = eh ^ base.I64_extend_i32_u(aC)*72340172838076673
	bq = -9187201950435737472
	if (72340172838076672-bp|bp)&bq == bq {
		J = J + aD
		w = w - aD
		goto D
	}
F:
	ac = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = ac + J
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bU == aC {
		aG = aE
		goto H
	}
	aF = ac + 1
	if w != aF {
		ac = aF
		goto G
	}
I:
	aG = 0
H:
	K = aG
	goto u
E:
	if w == 0 {
		goto I
	}
	goto F
v:
	aH = K - ab
	goto w
z:
	Q = O + 1
	goto A
B:
	ae = ad
	goto C
p:
	b0 = m.G1
	if b0 == 2 {
		goto J
	}
	aj = ai
	h = ag
	q = 313
	y = c
	aL = f
	o = af
	ak = ah
	X = 0
K:
	cc = m.G1
	if cc == 2 {
		goto L
	}
	r = f
M:
	cj = m.G1
	if cj == 0 {
		goto N
	}
	d = aL
	aN = f
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	T = q
	U = y
	av = X
Q:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(r == aT) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	k = T
	V = U
	D = av
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	ao = V
W:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(r == 1) != 0 {
		goto X
	}
	aY = h
Y:
	ap = ao
	e = aY
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
ab:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
ad:
	cR = m.G1
	if cR == 0 {
		goto ae
	}
	aq = e
	ar = k
	as = ap
	aw = D
af:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 3) != 0 {
		goto ag
	}
ah:
	do = m.G1
	if do == 0 {
		goto ai
	}
	a8 = aq
	a9 = ar
	ba = as
	bs = aw
aj:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(r == 4) != 0 {
		goto ak
	}
al:
	dV = m.G1
	if dV == 0 {
		goto am
	}
d:
	bg = 1
	d5 = m.G1
	if d5 == bg {
		bh = af
		bi = x
		bj = ag
		bk = ah
		bl = aJ
		bm = aK
		bn = ai
		bo = bg
		goto c
	}
	goto q
J:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 36
	b4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ej = *(*int64)(unsafe.Add(a, uint32(j)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = cb
	h = b5
	q = b7
	y = b8
	aL = b9
	o = ca
	ak = b6
	X = ej
	goto K
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = E
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 36
	goto d
L:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	r = ci
	goto M
N:
	ck = m.G0
	aM = ck - 48
	m.G0 = aM
	d = aM
	aN = base.B2i32(331 <= uint32(q))
	goto O
P:
	if aN != 0 {
		aq = h
		ar = q
		as = y
		aw = X
		goto af
	}
	if q != 313 {
		a8 = h
		a9 = q
		ba = y
		bs = X
		goto aj
	}
	br = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = br
	aO = d + 37
	aP = x >> 31
	R = x ^ aP - aP
	S = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 10
	aQ = base.I32_div_u_s(R, al)
	cm = R - aQ*al | 48
	*(*uint8)(unsafe.Add(a, uint32(aO-S&255+al))) = uint8(cm)
	am = S + 1
	if 9 < uint32(R) {
		R = aQ
		S = am
		goto an
	}
	if x < 0 {
		goto ao
	}
	aR = am
ap:
	aS = aR & 255
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d - aS + 48
	T = d + 8
	U = d + 16
	av = br
	goto Q
ao:
	cn = 45
	*(*uint8)(unsafe.Add(a, uint32(aO-am&255+10))) = uint8(cn)
	aR = S + 2
	goto ap
R:
	m.StepsLeft = b - 1
	Fn7499(m, T, h, 18016796, U, 2)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		z = h
		A = T
		B = U
		E = av
		C = 0
		goto a
	}
	goto S
T:
	ek = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	k = aU
	V = base.B2i32(aU == 0)
	D = ek
	goto U
V:
	if V != 0 {
		an = V
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	s = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aV = cs - s
	aW = k + s
	W = (-12 - aW) & 3
	if uint32(aV) < uint32(W) {
		an = s
		goto b
	}
	if uint32(aV-W) < 24 {
		an = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = W + s + 24
	ap = s
	e = W + (aW + 12)
	goto Z
b:
	ao = an
	goto W
X:
	m.StepsLeft = b - 1
	cu = Fn7452(m, h, 24, 4)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cv = m.G1
	if cv == aX {
		z = h
		A = k
		B = ao
		E = D
		C = aX
		goto a
	}
	aY = cu
	goto Y
aa:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 313
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ab
ac:
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	aZ = 0
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
at:
	cI = m.G1
	a2 = 0
	if base.B2i32(cI == a2)|base.B2i32(aZ == a2) != 0 {
		goto au
	}
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
e:
	cQ = m.G1
	if cQ == 1 {
		z = e
		A = k
		B = ap
		E = D
		C = 2
		goto a
	}
	goto ad
ax:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	goto e
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aZ = cE
	goto ar
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a0 == -1 {
		goto at
	}
	a1 = o + 4
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cG == 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = e
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = e
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(a1))) = e
	goto az
au:
	m.StepsLeft = b - 1
	Fn7451(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ax
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.G0 = d + 48
	goto d
ag:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aA
	}
	a4 = a3
aB:
	c0 = m.G1
	if c0 == 2 {
		goto aC
	}
	a5 = a3
aD:
	c7 = m.G1
	if c7 == 0 {
		goto aE
	}
	at = a4
aF:
	c9 = m.G1
	a6 = 0
	if base.B2i32(c9 == a6)|base.B2i32(a5 == a6) != 0 {
		goto aG
	}
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
aJ:
	dn = m.G1
	if dn == 1 {
		z = aq
		A = ar
		B = as
		E = aw
		C = 3
		goto a
	}
	goto ah
aA:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a4 = cZ
	goto aB
aK:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a7
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a7
	goto aJ
aC:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a5 = c6
	goto aD
aE:
	c8 = m.G0
	t = c8 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16826799
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16885367
	*(*int32)(unsafe.Add(a, uint32(t))) = 16919593
	at = t
	goto aF
aG:
	m.StepsLeft = b - 1
	da = Fn8087(m, 18620688, 16972695, at)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bb = 0
	dq = m.G1
	if dq == 2 {
		goto aL
	}
	bc = bb
aM:
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	bd = bb
aO:
	dE = m.G1
	if dE == 0 {
		goto aP
	}
	au = bc
aQ:
	dG = m.G1
	be = 0
	if base.B2i32(dG == be)|base.B2i32(bd == be) != 0 {
		goto aR
	}
aS:
	dJ = m.G1
	if dJ == 0 {
		goto aT
	}
aU:
	dU = m.G1
	if dU == 1 {
		z = a8
		A = a9
		B = ba
		E = bs
		C = 4
		goto a
	}
	goto al
aL:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	bc = dw
	goto aM
aV:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bf
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = au
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bf
	goto aU
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bd = dD
	goto aO
aP:
	dF = m.G0
	u = dF - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16826799
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16885367
	*(*int32)(unsafe.Add(a, uint32(u))) = 16855825
	au = u
	goto aQ
aR:
	m.StepsLeft = b - 1
	dH = Fn8087(m, 18620688, 16972695, au)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn2888(m, d7)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto s
}
func Fn7777(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, e, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, c, x, aP, aQ, y, z, A, B, C, D, bZ, b0, b1, b2, b3 int32
	var b4, b5, k, b6, b7, aR, b8, b, l, b9, ca, aS, aj, cb, cc, ak int32
	var cd, al, ce, aT, cf, cg, aU, aV, ch, aW, aX, ci, aY, aZ, a0, cj int32
	var a1, ck, a2, a3, cl, N, O, P, H, Q, I, J, K, cm, a4, am int32
	var cn, co, cp, cq, cr, i, cs, ct, cu, cv, cw, cx, cy, cz, cA, R int32
	var an, ao, ap, aq, ar, as, at, a5, cB, cC, cD, cE, cF, cG, cH, a6 int32
	var cI, a7, n, a8, cJ, cK, au, a9, ba, S, cL, bb, cM, cN, bc, f int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, j, cW, cX, cY, bd, cZ, E, c0 int32
	var c1, c2, T, F, U, c3, be, c4, c5, c6, c7, c8, av, c9, da, db int32
	var V, L, W, dc, dd, de, df, dg, dh, di, bf, dj, dk, bg, dl, bh int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, aw, dv, dw, dx, dy, dz, bi int32
	var dA, bj, bk, bl, dB, ax, ay, bm, bn, bo, bp, bq, az, br, dC, dD int32
	var aA, aB, aC, aD, aE, aF, aG, aH, dE, X, dF, dG, dH, aI, dI, bs int32
	var bt, bu, bv, bw, aJ, aK, aL, dJ, bx, by, dK, dL, Y, Z, aa, ab int32
	var ac, dM, dN, dO, dP, dQ, ad, dR, ae, dS, dT, dU, dV, dW, aM, dX int32
	var dY, dZ, af, bz, bA, d0, d1, d2, d3, d4, d5, d6, bB, d7, d8, G int32
	var bC, d9, bD, ea, ag, aN, ah, eb, bE, bF, ec, ed, bG, ee, ef, eg int32
	var eh, ei, ej, ek, aO, el, em, en, bH, eo, bI, ai, ep, o, p, q int32
	var r, s, t, u, v, w, eq, er, es, et, eu, ev, g, ew, ex, ey int32
	var bJ, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int64
	_ = cj
	h = 0
	bK = m.G1
	if bK == 2 {
		goto h
	}
	c = l0
	x = l1
	aP = h
	aQ = h
	y = h
	z = h
	A = h
	B = h
	C = h
	D = h
i:
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	k = h
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	b = aP
	l = aQ
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
o:
	ca = m.G1
	aS = 0
	if base.B2i32(ca == aS)|base.B2i32(k == aS) != 0 {
		goto p
	}
	ak = x
q:
	cd = m.G1
	if cd == 0 {
		ai = ak
		goto b
	}
	al = ak
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	N = al
	O = l
	P = y
	H = z
	Q = A
	I = B
	J = C
	K = D
v:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	E = N
x:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	T = O
	F = P
	U = Q
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	aA = E
	aB = T
	aC = F
	aD = H
	aE = U
	aF = I
	aG = J
	aH = K
D:
	dE = m.G1
	if dE != 0 {
		goto E
	}
	X = (aA + 1) & 65535
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
	aI = X
H:
	dI = m.G1
	if dI == 0 {
		ai = aI
		goto b
	}
	bs = aI
	bt = aB
	bu = aC
	bv = aD
	bw = aE
	aJ = aF
	aK = aG
	aL = aH
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	ac = bw
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto L
	}
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	ad = Y
O:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(k == 6) != 0 {
		goto P
	}
	bI = ad
Q:
	ai = bI
b:
	ep = m.G1
	if ep == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 40
	bO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bP
	x = bY
	aP = bQ
	aQ = bR
	y = bS
	z = bT
	A = bU
	B = bV
	C = bW
	D = bX
	goto i
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = w
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = v
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 40
	m.StepsLeft = d
	return 0
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	k = b5
	goto k
l:
	b7 = m.G0
	aR = b7 - 80
	m.G0 = aR
	b8 = *(*int32)(unsafe.Add(a, uint32(c+196)))
	b = aR
	l = b8 - 6
	goto m
n:
	switch l {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 39, 63, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 87, 88, 89, 90, 91, 92, 94, 95, 96, 97, 98, 99, 100, 102, 104, 106, 107, 108, 109, 118:
		al = x
		goto r
	default:
		bs = x
		bt = l
		bu = y
		bv = z
		bw = A
		aJ = B
		aK = C
		aL = D
		goto I
	case 12, 14, 19, 21, 22, 23, 29, 30, 32, 49, 50, 52, 58, 59, 60, 113, 114, 115, 116, 119, 126, 136, 141, 143, 145, 151, 152, 156, 157, 158, 159, 160:
	case 150:
		aA = x
		aB = l
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		aH = D
		goto D
	}
	goto o
p:
	aj = 0
	m.StepsLeft = d - 1
	cb = Fn7786(m, c, aj, aj)
	a = m.M
	d = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		o = x
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aj
		goto a
	}
	ak = cb
	goto q
s:
	m.StepsLeft = d - 1
	Fn7641(m, c)
	a = m.M
	d = m.StepsLeft
	aT = 1
	cf = m.G1
	if cf == aT {
		o = al
		p = l
		q = y
		r = z
		s = A
		t = B
		u = C
		v = D
		w = aT
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 18027464
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	aV = c + 28
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = ch + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	aX = c + 192
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = c + 188
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = ci - aZ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	cj = base.B2i32(c == -184)
	if c == -184 {
		goto S
	}
	a1 = a0
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ck = *(*int32)(unsafe.Add(a, uint32(c+172)))
	a2 = aZ - ck
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	if c == -184 {
		goto U
	}
	a3 = a2
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	N = aW
	O = aX
	P = cl
	H = b + 32
	Q = aY
	I = b + 24
	J = b + 16
	K = b + 8
	goto v
S:
	a1 = aU
	goto T
U:
	a3 = 0
	goto V
w:
	a4 = 2
	am = 0
	cn = m.G1
	if cn == a4 {
		goto W
	}
	R = P
	an = N
	ao = a4
	ap = H
	aq = I
	ar = J
	as = K
	at = b
	a5 = am
X:
	cB = m.G1
	if cB == 2 {
		goto Y
	}
	a6 = am
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	n = a5
	a8 = am
ab:
	cJ = m.G1
	if cJ == 0 {
		goto ac
	}
ad:
	cL = m.G1
	bb = 0
	if base.B2i32(cL == bb)|base.B2i32(a6 == bb) != 0 {
		goto ae
	}
	bc = n
af:
	f = bc
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		o = N
		p = O
		q = P
		r = H
		s = Q
		t = I
		u = J
		v = K
		w = 2
		goto a
	}
	E = bd
	goto x
W:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = cs
	an = cA
	ao = ct
	ap = cu
	aq = cv
	ar = cw
	as = cx
	at = cy
	a5 = cz
	goto X
ai:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = n
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 36
	bd = 0
	goto c
Y:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	a6 = cH
	goto Z
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	n = a7
	a8 = base.B2i32(a7 == 0)
	goto ab
ac:
	if a8 != 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	au = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a9 = cK - au
	ba = n + au
	S = (-12 - ba) & 3
	if uint32(a9) < uint32(S) {
		goto d
	}
	if !(uint32(a9-S) < 48) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = S + au + 48
		f = S + (ba + 12)
		goto ag
	}
d:
	goto ad
ae:
	m.StepsLeft = d - 1
	cM = Fn7452(m, R, 48, 4)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto ai
	}
	bc = cM
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ao)
	cP = 144
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cP)
	eE = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eI
	bd = f
	goto c
y:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	T = c2
	F = E + 40
	U = c1
	goto z
A:
	be = 0
	c4 = m.G1
	if c4 == 2 {
		goto aj
	}
	V = F
	L = U
	W = T
ak:
	dc = m.G1
	if dc == 2 {
		goto al
	}
	bf = be
am:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto an
	}
	bg = base.B2i32(uint32(L) <= uint32(W))
ao:
	if base.B2i32(dj == 0)&bg == 0 {
		goto ap
	}
aq:
	do = m.G1
	if do == 0 {
		goto ar
	}
e:
	dy = m.G1
	if dy == 1 {
		o = E
		p = T
		q = F
		r = H
		s = U
		t = I
		u = J
		v = K
		w = 3
		goto a
	}
	goto B
aj:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	da = *(*int32)(unsafe.Add(a, uint32(av)+4))
	db = *(*int32)(unsafe.Add(a, uint32(av)+8))
	V = c9
	L = da
	W = db
	goto ak
as:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = V
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = W
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	goto e
al:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	bf = di
	goto am
an:
	bg = be
	goto ao
ap:
	dl = m.G1
	bh = 0
	if base.B2i32(dl == bh)|base.B2i32(bf == bh) != 0 {
		goto at
	}
au:
	dn = m.G1
	if dn == 0 {
		goto av
	}
	goto aq
at:
	m.StepsLeft = d - 1
	Fn8019(m, 16872810, 16884960, 10, 16791611)
	a = m.M
	d = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto as
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(V))) = L
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = W - L
	goto e
C:
	bi = *(*int32)(unsafe.Add(a, uint32(c+456)))
	if bi != 0 {
		goto aw
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if bl == bk {
		goto ax
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	ax = dB
	ay = bl - 1
ay:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bn = 0
	if bm < bn {
		goto az
	}
	bo = 1
	if ay != 0 {
		ax = ax + bo
		ay = ay - bo
		goto ay
	}
az:
	bp = base.B2i32(bn <= bm)
aA:
	if bp != 0 {
		goto aB
	}
	bq = bk
aC:
	az = bq
f:
	br = E + 2
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	dD = az | dC
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(dD)
	ai = E
	goto b
aw:
	if bi == 18019280 {
		az = 4
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+336)))
	if dA == 18019292 {
		goto aD
	}
	bj = 0
aE:
	az = bj
	goto f
aD:
	bj = 8
	goto aE
ax:
	bp = 1
	goto aA
aB:
	bq = 16
	goto aC
E:
	X = aA
	goto F
G:
	m.StepsLeft = d - 1
	dG = Fn7720(m, c, 0, X)
	a = m.M
	d = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = X
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = aG
		v = aH
		w = 4
		goto a
	}
	aI = dG
	goto H
J:
	bx = *(*int32)(unsafe.Add(a, uint32(c+200)))
	by = c + 172
	dK = *(*int32)(unsafe.Add(a, uint32(by)))
	dL = *(*int32)(unsafe.Add(a, uint32(c+204)))
	Y = dL - bx
	Z = by
	aa = c + 4
	ab = bx - dK
	ac = c + 276
	goto K
L:
	m.StepsLeft = d - 1
	Fn7497(m, aa, ac, ab, Y, 283)
	a = m.M
	d = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Y
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 5
		goto a
	}
	goto M
N:
	dP = *(*int32)(unsafe.Add(a, uint32(c+192)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	ad = dP - dQ
	goto O
P:
	ae = 0
	dS = m.G1
	if dS == 2 {
		goto aF
	}
	af = c
	bz = ae
	bA = ae
aG:
	d0 = m.G1
	if d0 == 2 {
		goto aH
	}
	bB = ae
aI:
	d7 = m.G1
	if d7 == 0 {
		goto aJ
	}
	ag = af
	aN = bz
	ah = bA
aK:
	eb = m.G1
	bE = 0
	if base.B2i32(eb == bE)|base.B2i32(bB == bE) != 0 {
		goto aL
	}
	bG = ag
aM:
	ee = m.G1
	if ee == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eo = m.G1
	if eo == 1 {
		o = ad
		p = Z
		q = aa
		r = ab
		s = ac
		t = aJ
		u = aK
		v = aL
		w = 6
		goto a
	}
	bI = bH
	goto Q
aF:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aM)))
	dY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	af = dX
	bz = dZ
	bA = dY
	goto aG
aO:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bF
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aN
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bH = 0
	goto g
aH:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bB = d6
	goto aI
aJ:
	d8 = m.G0
	G = d8 - 16
	m.G0 = G
	bC = af + 28
	d9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ad
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	eJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = eJ
	ag = ea
	aN = bD
	ah = G
	goto aK
aL:
	bF = 0
	m.StepsLeft = d - 1
	ec = Fn7540(m, ag, aN, ah, bF)
	a = m.M
	d = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aO
	}
	bG = ec
	goto aM
aN:
	m.G0 = ah + 16
	bH = bG
	goto g
R:
	m.G0 = b + 80
	m.StepsLeft = d
	return ai
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ck, cl, cm, cn, co, d, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, c, Z, az, aA, aB, aa, a1, aC, a2, a3, O int32
	var aD, G, H, cD, cE, cF, cG, cH, cI, cJ, h, cK, cL, a4, a5, cM int32
	var A, u, B, cN, a6, a7, cO, cP, cQ, cR, cS, ab, cT, cU, cV, cW int32
	var ac, aE, aF, a8, cX, cY, cZ, c0, c1, c2, c3, a9, c4, c5, aG, c6 int32
	var ba, c7, c8, bb, c9, da, db, dc, dd, de, df, ad, dg, dh, di, bc int32
	var dj, f, dk, ae, g, dl, dm, af, dn, bd, do, dp, dq, dr, ds, be int32
	var dt, du, ag, bf, dv, dw, dx, dy, dz, dA, dB, bg, dC, dD, aH, dE int32
	var bh, dF, dG, bi, dH, dI, dJ, dK, dL, dM, dN, bj, dO, dP, dQ, bk int32
	var bl, dR, x, dS, dT, ah, dU, bm, bn, bo, P, I, bp, Q, bq, dV int32
	var dW, br, R, J, bs, dX, dY, bt, dZ, d0, d1, d2, d3, bu, d4, d5 int32
	var ai, bv, d6, d7, d8, d9, ea, eb, ec, bw, ed, ee, aj, ef, bx, aI int32
	var eg, eh, K, ei, by, ej, bz, ek, el, em, en, eo, ep, bA, eq, er int32
	var es, bB, et, bC, ak, eu, ev, ew, bD, ex, bE, al, bF, bG, bH, bI int32
	var bJ, aJ, am, an, ao, ap, ey, ez, eA, aK, eB, bK, bL, aL, aM, aN int32
	var aO, eC, eD, eE, aq, ar, eF, aP, eG, eH, eI, eJ, eK, as, eL, eM int32
	var eN, eO, at, aQ, bM, bN, eP, eQ, eR, eS, eT, eU, eV, bO, eW, eX int32
	var eY, aR, aS, eZ, bP, e0, e1, bQ, e2, e3, e4, e5, e6, e7, e8, au int32
	var e9, fa, fb, bR, fc, bS, bT, aT, bU, y, C, D, fd, fe, ff, S int32
	var z, fg, bV, fh, fi, fj, aU, fk, L, fl, bW, T, U, bX, fm, fn int32
	var aV, fo, fp, fq, fr, fs, aW, ft, fu, fv, V, bY, bZ, fw, fx, fy int32
	var fz, fA, fB, fC, b0, fD, b1, fE, av, aw, fF, b2, aX, fG, fH, E int32
	var fI, aY, b3, fJ, b4, b5, fK, fL, fM, fN, fO, fP, aZ, fQ, fR, fS int32
	var b6, fT, b7, N, fU, a0, ax, b8, b9, ca, cb, ay, fV, cc, cd, fW int32
	var fX, fY, ce, cf, W, fZ, cg, X, f0, f1, f2, Y, f3, f4, ch, ci int32
	var f5, f6, f7, f8, f9, ga, gb, i, j, k, l, n, o, p, q, r int32
	var s, gc, gd, ge, gf, gg, gh, e, gi, gj, gk int32
	var gl, v, cj, F, t int64
	_, _ = f6, f9
	w = 0
	ck = m.G1
	if ck == 2 {
		goto g
	}
	c = l0
	Z = l1
	az = l2
	aA = l3
	aB = l4
	aa = l5
	a1 = w
	aC = w
	a2 = w
	a3 = w
	O = w
	aD = w
	G = w
	H = w
	v = 0
h:
	cD = m.G1
	if cD == 2 {
		goto i
	}
	h = w
j:
	cK = m.G1
	if cK == 0 {
		goto k
	}
	A = a1
	u = a2
	B = a3
l:
	cN = m.G1
	a6 = 0
	if base.B2i32(cN == a6)|base.B2i32(h == a6) != 0 {
		goto m
	}
	f = aD
n:
	dk = m.G1
	if dk == 0 {
		goto o
	}
	ae = Z
	g = aC
p:
	dl = m.G1
	if dl == 0 {
		goto q
	}
	af = ae
r:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	x = O
t:
	dS = m.G1
	if dS == 0 {
		goto u
	}
	ah = af
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	bn = ah
	bo = B
	P = H
x:
	I = bn
	bp = A
	Q = bo
	bq = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = m.G1
	if dV == 0 {
		goto z
	}
	R = bp
	J = bq
A:
	bs = 1
	dX = m.G1
	if dX|J == 0 {
		ak = R<<(uint(bs)%32) | bs
		goto B
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	bC = R
D:
	ak = bC
B:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	bD = ak
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	bH = I
	bI = bD
	bJ = Q
H:
	aJ = bH
	am = bI
	an = bJ
	ao = J
	ap = P
I:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	aK = aJ
K:
	eB = m.G1
	if eB == 0 {
		bT = aK
		aT = am
		bU = an
		y = x
		C = ao
		D = ap
		goto L
	}
	bK = aK
	bL = am
	aL = an
	aM = x
	aN = ao
	aO = ap
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	aq = bK
	ar = bL
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	bS = aM
Q:
	bT = aq
	aT = ar
	bU = aL
	y = bS
	C = aN
	D = aO
L:
	fd = m.G1
	if fd == 0 {
		goto R
	}
	S = bT
	z = bU
S:
	fg = m.G1
	if S != 0 {
		goto T
	}
	bV = 1
U:
	if bV != 0 {
		goto V
	}
	L = S
W:
	fl = m.G1
	if fl == 0 {
		goto X
	}
	T = aT
	U = g
Y:
	bX = 1
	fm = m.G1
	if fm|U == 0 {
		N = T<<(uint(bX)%32) | bX
		goto Z
	}
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
	b7 = T
ab:
	N = b7
Z:
	fU = m.G1
	if fU == 0 {
		goto ac
	}
	ay = c
	F = v
ad:
	fV = m.G1
	if fV|ay == 0 {
		goto ae
	}
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(h == 8) != 0 {
		goto af
	}
	ce = U
ag:
	cf = ay
	W = ce
ah:
	fZ = m.G1
	if fZ == 0 {
		goto ai
	}
	X = cf
aj:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
	Y = L
al:
	f3 = m.G1
	f4 = m.G1
	if f4 != 0 {
		goto am
	}
	ch = base.B2i32(aa == 0)
an:
	if ch != 0 {
		goto ao
	}
	ci = 1
ap:
	if ci != 0 {
		goto aq
	}
ar:
	gb = m.G1
	if gb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + -64
	co = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	gl = *(*int64)(unsafe.Add(a, uint32(d)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cp
	Z = cC
	az = cq
	aA = cr
	aB = cs
	aa = ct
	a1 = cu
	aC = cv
	a2 = cw
	a3 = cx
	O = cy
	aD = cz
	G = cB
	H = cA
	v = gl
	goto h
a:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = s
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = q
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - -64
	m.StepsLeft = b
	return 0
i:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	h = cJ
	goto j
k:
	cL = m.G0
	a4 = cL - 32
	m.G0 = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c+172)))
	cM = *(*int32)(unsafe.Add(a, uint32(c+176)))
	A = cM - a5
	u = a4
	B = a5
	goto l
m:
	a7 = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ac = B
	aE = A
	aF = Z
	a8 = a7
au:
	cX = m.G1
	if cX == 2 {
		goto av
	}
	a9 = a7
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	aG = a8
ay:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(a9 == ba) != 0 {
		goto az
	}
	bb = ac
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		i = c
		j = Z
		k = A
		l = aC
		n = B
		o = O
		p = aD
		q = G
		r = H
		t = v
		s = 0
		goto a
	}
	f = bc
	goto n
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = cT
	aE = cU
	aF = cV
	a8 = cW
	goto au
aC:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	bc = 0
	goto b
av:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a9 = c3
	goto aw
ax:
	c5 = *(*int32)(unsafe.Add(a, _consts[13]))
	aG = c5
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn5801(m, aG, ac, aE, aF)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aC
	}
	bb = c7
	goto aA
aB:
	bc = bb
	goto b
o:
	ae = base.B2i32(aa == 0)
	g = c + 380
	goto p
q:
	if ae != 0 {
		bK = ae
		bL = A
		aL = B
		aM = O
		aN = G
		aO = H
		goto M
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	af = dm
	goto r
s:
	bd = 0
	do = m.G1
	if do == 2 {
		goto aD
	}
	ag = af
	bf = bd
aE:
	dv = m.G1
	if dv == 2 {
		goto aF
	}
	bg = bd
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	aH = bf
aI:
	dE = m.G1
	bh = 0
	if base.B2i32(dE == bh)|base.B2i32(bg == bh) != 0 {
		goto aJ
	}
	bi = ag
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = 1
	dR = m.G1
	if dR == bl {
		i = c
		j = af
		k = A
		l = g
		n = B
		o = O
		p = f
		q = G
		r = H
		t = v
		s = bl
		goto a
	}
	x = bk
	goto t
aD:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	du = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ag = dt
	bf = du
	goto aE
aM:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = aH
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bk = 0
	goto c
aF:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bg = dB
	goto aG
aH:
	dD = *(*int32)(unsafe.Add(a, _consts[48]))
	aH = dD
	goto aI
aJ:
	m.StepsLeft = b - 1
	dF = Fn1339(m, aH, ag)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aM
	}
	bi = dF
	goto aK
aL:
	bk = bi
	goto c
u:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = base.B2i32(dT == 0)
	goto v
w:
	if ah != 0 {
		aJ = ah
		am = A
		an = B
		ao = G
		ap = H
		goto I
	}
	bm = 0
	bn = bm
	bo = bm
	P = g + 8
	goto x
z:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	br = *(*int32)(unsafe.Add(a, uint32(dW+I)))
	R = br
	J = base.B2i32(1073741823 < uint32(br))
	goto A
C:
	bt = 0
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	ai = R
	bv = bt
aO:
	d6 = m.G1
	if d6 == 2 {
		goto aP
	}
	bw = bt
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	aj = bv
aS:
	ef = m.G1
	bx = 0
	if base.B2i32(ef == bx)|base.B2i32(bw == bx) != 0 {
		goto aT
	}
	K = aj
aU:
	ei = m.G1
	if ei == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	et = m.G1
	if et == 1 {
		i = c
		j = I
		k = R
		l = g
		n = Q
		o = x
		p = f
		q = J
		r = P
		t = v
		s = 2
		goto a
	}
	bC = bB
	goto D
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ai = d4
	bv = d5
	goto aO
aW:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ai
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aj
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	bB = 0
	goto d
aP:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bw = ec
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = ee
	goto aS
aT:
	aI = 1
	m.StepsLeft = b - 1
	eg = Fn1529(m, aj, aI, aI)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == aI {
		goto aW
	}
	K = eg
	goto aU
aV:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if by&16384 != 0 {
		goto aX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ai
	bz = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = bz
	bB = K
	goto d
aX:
	*(*int32)(unsafe.Add(a, uint32(K))) = by&-16744449 | 32768
	bz = ai
	goto aY
E:
	m.StepsLeft = b - 1
	ev = Fn1353(m, x, ak)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		i = c
		j = I
		k = ak
		l = g
		n = Q
		o = x
		p = f
		q = J
		r = P
		t = v
		s = 3
		goto a
	}
	bD = ev
	goto F
G:
	bE = I + 4
	al = Q + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = base.B2i32(uint32(al) < uint32(bF))
	if uint32(al) < uint32(bF) {
		I = bE
		bp = bG
		Q = al
		bq = J
		goto y
	}
	bH = bE
	bI = bG
	bJ = al
	goto H
J:
	m.StepsLeft = b - 1
	ez = Fn4351(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = c
		j = aJ
		k = am
		l = g
		n = an
		o = x
		p = f
		q = ao
		r = ap
		t = v
		s = 4
		goto a
	}
	aK = ez
	goto K
N:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = eE
	ar = eD << 2
	goto O
P:
	aP = 0
	eG = m.G1
	if eG == 2 {
		goto aZ
	}
	at = aq
	aQ = ar
	bM = aP
	bN = aP
a0:
	eP = m.G1
	if eP == 2 {
		goto a1
	}
	bO = aP
a2:
	eW = m.G1
	if eW == 0 {
		goto a3
	}
	aR = bM
	aS = bN
a4:
	eZ = m.G1
	bP = 0
	if base.B2i32(eZ == bP)|base.B2i32(bO == bP) != 0 {
		goto a5
	}
	bQ = at
a6:
	e2 = m.G1
	if e2 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		i = c
		j = aq
		k = ar
		l = g
		n = aL
		o = aM
		p = f
		q = aN
		r = aO
		t = v
		s = 5
		goto a
	}
	bS = bR
	goto Q
aZ:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(as)))
	eM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eL
	aQ = eM
	bM = eO
	bN = eN
	goto a0
a8:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aR
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bR = 0
	goto e
a1:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bO = eV
	goto a2
a3:
	eX = *(*int32)(unsafe.Add(a, _consts[12]))
	eY = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = eY
	aS = eX
	goto a4
a5:
	m.StepsLeft = b - 1
	e0 = Fn5801(m, aR, at, aQ, aS)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto a8
	}
	bQ = e0
	goto a6
a7:
	bR = bQ
	goto e
R:
	fe = *(*int32)(unsafe.Add(a, _consts[92]))
	ff = *(*int32)(unsafe.Add(a, _consts[93]))
	S = ff
	z = fe
	goto S
T:
	bV = fg
	goto U
V:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 6) != 0 {
		goto a9
	}
	aU = S
ba:
	fk = m.G1
	if fk == 0 {
		goto bb
	}
bc:
	L = aU
	goto W
a9:
	m.StepsLeft = b - 1
	fi = Fn6212(m, 16815535, 3)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		i = c
		j = S
		k = aT
		l = g
		n = z
		o = y
		p = f
		q = C
		r = D
		t = v
		s = 6
		goto a
	}
	aU = fi
	goto ba
bb:
	*(*int32)(unsafe.Add(a, _consts[93])) = aU
	goto bc
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+452)))
	T = bW
	U = base.B2i32(bW+1073741824 < 0)
	goto Y
aa:
	aV = 0
	fo = m.G1
	if fo == 2 {
		goto bd
	}
	V = T
	bY = aV
	bZ = aV
be:
	fw = m.G1
	if fw == 2 {
		goto bf
	}
	b0 = aV
bg:
	fD = m.G1
	if fD == 0 {
		goto bh
	}
	av = bY
	aw = bZ
bi:
	fF = m.G1
	b2 = 0
	if base.B2i32(fF == b2)|base.B2i32(b0 == b2) != 0 {
		goto bj
	}
	E = av
bk:
	fI = m.G1
	if fI == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fT = m.G1
	if fT == 1 {
		i = c
		j = L
		k = T
		l = U
		n = z
		o = y
		p = f
		q = C
		r = D
		t = v
		s = 7
		goto a
	}
	b7 = b6
	goto ab
bd:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aW)))
	fu = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	V = ft
	bY = fu
	bZ = fv
	goto be
bm:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = V
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aw
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	b6 = 0
	goto f
bf:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	b0 = fC
	goto bg
bh:
	b1 = V >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[33]))
	av = fE
	aw = b1 ^ V - b1
	goto bi
bj:
	aX = 1
	m.StepsLeft = b - 1
	fG = Fn1529(m, av, aX, aX)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == aX {
		goto bm
	}
	E = fG
	goto bk
bl:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if aY&16384 != 0 {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aw
	b4 = aY
	b5 = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = b5
	if V < 0 {
		goto bp
	}
bq:
	b6 = E
	goto f
bn:
	b3 = aY&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	b4 = b3
	b5 = aw
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(E))) = b4 & -8193
	goto bq
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if a0 != ax {
		goto br
	}
	ca = ax
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	m.StepsLeft = b - 1
	cj = Fn7862(m, cb, ca-cb)
	a = m.M
	b = m.StepsLeft
	ay = base.B2i32(1073741823 < uint64(cj))
	F = cj
	goto ad
br:
	m.StepsLeft = b - 1
	b8 = Fn7592(m, a0, 10, ax-a0)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto bt
	}
	b9 = ax
bu:
	ca = b9
	goto bs
bt:
	b9 = b8 + 1
	goto bu
ae:
	cc = 1
	cd = base.I32_wrap_i64(F) << (uint(cc) % 32)
	cf = cd
	W = cd | cc
	goto ah
af:
	m.StepsLeft = b - 1
	fX = Fn1565(m, F)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		i = ay
		j = L
		k = N
		l = U
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 8
		goto a
	}
	ce = fX
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(u+24))) = W
	*(*int32)(unsafe.Add(a, uint32(u+20))) = aB
	cg = u + 16
	*(*int32)(unsafe.Add(a, uint32(cg))) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	X = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	f1 = Fn6899(m, z, L, 7, u)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = X
		j = L
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 9
		goto a
	}
	Y = f1
	goto al
am:
	ch = X
	goto an
ao:
	ci = f3
	goto ap
aq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 10) != 0 {
		goto bv
	}
bw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 11) != 0 {
		goto bx
	}
by:
	goto ar
bv:
	m.StepsLeft = b - 1
	f6 = Fn4351(m, f)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 10
		goto a
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	f9 = Fn4351(m, Y)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		i = X
		j = Y
		k = N
		l = W
		n = z
		o = y
		p = f
		q = C
		r = D
		t = F
		s = 11
		goto a
	}
	goto by
as:
	m.G0 = u + 32
	m.StepsLeft = b
	return Y
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c3, c4, c5, c6, c7, E, c8, c9, da, db, dc, dd, de, p, q int32
	var g, bE, aT, bF, aU, df, dg, dh, di, dj, dk, dl, i, dm, dn, bG int32
	var af, F, do, dp, dq, bH, aV, bI, dr, ds, ag, X, r, dt, bJ, du int32
	var bK, aW, dv, dw, dx, dy, dz, bL, dA, dB, O, bM, dC, dD, dE, dF int32
	var dG, dH, dI, aX, dJ, bN, ah, bO, dK, ai, dL, bP, dM, dN, aY, dO int32
	var Y, bQ, dP, dQ, aZ, dR, dS, bR, dT, bS, dU, bT, bU, bV, dV, dW int32
	var dX, dY, dZ, d0, bW, d1, d2, d3, a0, d4, aj, d5, bX, P, h, d6 int32
	var bY, bZ, f, ak, a1, d7, b0, b1, d8, a2, b2, a3, d9, b3, Z, al int32
	var ea, b4, a4, eb, b5, a5, a6, a7, am, ec, b6, ed, ee, e, j, c int32
	var b7, ef, eg, G, eh, b8, ei, ej, b9, ek, ca, el, a8, a9, d, em int32
	var ba, en, eo, ep, eq, er, bb, es, et, eu, an, cb, cc, ev, ew, ex int32
	var ey, ez, eA, eB, cd, eC, ce, ao, H, eD, cf, bc, bd, be, eE, cg int32
	var eF, eG, ap, eH, eI, ch, ci, cj, eJ, ck, eK, cl, eL, eM, eN, eO int32
	var eP, eQ, bf, eR, eS, eT, cm, eU, I, eV, eW, bg, eX, Q, eY, R int32
	var eZ, cn, e0, co, bh, e1, aq, S, e2, e3, e4, cp, bi, bj, e5, cq int32
	var bk, e6, e7, ar, as, at, au, e8, bl, e9, fa, fb, fc, fd, av, fe int32
	var ff, fg, fh, bm, aa, cr, cs, fi, fj, fk, fl, fm, fn, fo, bn, fp int32
	var fq, ct, fr, ab, bo, fs, cu, ft, fu, bp, fv, aw, fw, bq, fx, fy int32
	var cv, fz, cw, cx, fA, fB, fC, fD, fE, fF, ax, fG, fH, fI, cy, fJ int32
	var ay, fK, fL, fM, fN, fO, fP, fQ, fR, br, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, cz, f0, f1, f2, f3, f4, f5, f6, cA, f7, f8, f9, ga, gb int32
	var gc, gd, J, bs, K, bt, az, L, ge, cB, T, gf, cC, bu, gg, aA int32
	var U, gh, cD, cE, cF, aB, aC, aD, aE, aF, aG, gi, cG, cH, cI, s int32
	var k, t, u, v, l, gj, w, bv, n, ac, aH, aI, gk, aJ, gl, cJ int32
	var gm, gn, gp, gq, gr, cK, gs, gt, aK, cL, gu, bw, gv, gw, gx, gy int32
	var gz, gA, gB, gC, cM, gD, gE, bx, gF, cN, gG, gH, by, gI, gJ, gK int32
	var gL, gM, gN, cO, gO, gP, gQ, cP, gR, bz, gS, o, gT, aL, gU, aM int32
	var gV, cQ, aN, gW, bA, V, cR, cS, cT, cU, bB, cV, cW, cX, bC, cY int32
	var cZ, gX, ad, c0, c1, gY, gZ, c2, g0, ae, aO, aP, aQ, aR, aS, g1 int32
	var bD, g2, g3, x, y, z, A, B, C, D, g4, g5, g6, g7, g8, g9 int32
	var N, ha, hb, hc int32
	W = 0
	c3 = m.G1
	if c3 == 2 {
		goto u
	}
	p = l0
	q = l1
	g = l2
	bE = W
	aT = W
	bF = W
	aU = W
v:
	df = m.G1
	if df == 2 {
		goto w
	}
	i = W
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	af = bE
	F = bF
z:
	do = m.G1
	if do == 0 {
		goto A
	}
	ag = af
	X = aT
	r = aU
B:
	dt = m.G1
	if X != 0 {
		goto C
	}
	bJ = 1
D:
	if bJ == 0 {
		P = p
		h = ag
		goto j
	}
	du = m.G1
	bK = 0
	if base.B2i32(du == bK)|base.B2i32(i == bK) != 0 {
		goto E
	}
	aj = ag
F:
	d5 = m.G1
	if d5 == 0 {
		goto G
	}
	P = p
	h = aj
j:
	d6 = m.G1
	if d6 == 0 {
		goto H
	}
	f = P
	ak = q
	a1 = X
I:
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	a6 = f
	a7 = ak
	am = g
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 1) != 0 {
		goto L
	}
M:
	ee = m.G1
	if ee == 0 {
		goto N
	}
	e = a6
	j = a7
	c = am
	b7 = a1
O:
	ef = m.G1
	if ef == 0 {
		goto P
	}
	G = b7
Q:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
	b9 = h
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	a9 = b9
	d = r
U:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 3) != 0 {
		goto V
	}
	I = a9
W:
	eV = m.G1
	if eV == 0 {
		goto X
	}
	ar = e
	as = j
	at = I
	au = G
Y:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	ay = ar
aa:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	gd = m.G1
	if gd == 0 {
		goto ad
	}
	J = ay
	bs = as
	K = c
	bt = at
	az = au
	L = d
k:
	ge = m.G1
	if ge == 0 {
		goto ae
	}
	cD = bs
	cE = bt
	cF = az
af:
	aB = J
	aC = cD
	aD = K
	aE = cE
	aF = cF
	aG = L
f:
	gi = m.G1
	if gi == 0 {
		goto ag
	}
	cH = aC
	cI = aE
ah:
	s = aB
	k = cH
	t = aD
	u = cI
	v = aF
	l = aG
b:
	gj = m.G1
	if gj == 0 {
		goto ai
	}
aj:
	w = s
	bv = k
	n = t
	ac = u
	aH = v
	aI = l
l:
	gk = m.G1
	if gk == 0 {
		goto ak
	}
	aJ = bv
al:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(i == 6) != 0 {
		goto am
	}
	bz = ac
an:
	gS = m.G1
	if gS == 0 {
		goto ao
	}
	ae = w
	aO = aJ
	aP = n
	aQ = bz
	aR = aH
	aS = aI
g:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 7) != 0 {
		goto ap
	}
aq:
	g3 = m.G1
	if g3 == 0 {
		goto ar
	}
	m.StepsLeft = b
	return
u:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 28
	c7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	da = *(*int32)(unsafe.Add(a, uint32(E)+12))
	db = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+24))
	de = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = c8
	q = de
	g = c9
	bE = da
	aT = db
	bF = dc
	aU = dd
	goto v
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = D
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(N))) = x
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = C
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return
w:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	i = dl
	goto x
y:
	dn = m.G0
	bG = dn - 16
	m.G0 = bG
	af = base.B2i32(p <= 0)
	F = bG
	goto z
A:
	if af != 0 {
		ae = p
		aO = q
		aP = g
		aQ = af
		aR = aT
		aS = aU
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(p<<2+q-4)))
	dq = m.G0
	bH = 16
	aV = dq - bH
	m.G0 = aV
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bI
	dr = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	ds = Fn6861(m, dr)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bH
	ag = 2
	X = base.B2i32(ds == 0)
	r = dp
	goto B
C:
	bJ = dt
	goto D
E:
	aW = 0
	dv = m.G1
	if dv == 2 {
		goto as
	}
	O = r
	bM = aW
at:
	dC = m.G1
	if dC == 2 {
		goto au
	}
	aX = aW
av:
	dJ = m.G1
	if dJ == 0 {
		goto aw
	}
	ah = bM
	bO = aW
ax:
	dK = m.G1
	if dK == 0 {
		goto ay
	}
	ai = ah
az:
	dL = m.G1
	bP = 0
	if base.B2i32(dL == bP)|base.B2i32(aX == bP) != 0 {
		goto aA
	}
	aY = O
aB:
	dO = m.G1
	if dO == 0 {
		goto aC
	}
	Y = aY
	bQ = ai
aD:
	dP = m.G1
	if dP == 0 {
		goto aE
	}
	aZ = bQ
aF:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aX == 1) != 0 {
		goto aG
	}
	bS = Y
aH:
	dU = m.G1
	if dU == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		x = p
		y = q
		z = g
		A = ag
		B = X
		C = r
		D = 0
		goto a
	}
	aj = a0
	goto F
as:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 8
	dz = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bL)))
	dB = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	O = dA
	bM = dB
	goto at
m:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bV
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bT
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	a0 = 0
	goto h
au:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aX = dI
	goto av
aw:
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	ah = bN
	bO = bN & 32768
	goto ax
ay:
	if bO != 0 {
		Y = O
		bQ = ah
		goto aD
	}
	ai = int32(uint32(ah)>>16) & 15
	goto az
aA:
	m.StepsLeft = b - 1
	dM = Fn3019(m, O, ai)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bT = O
		bU = ai
		bV = 0
		goto m
	}
	aY = dM
	goto aB
aC:
	a0 = aY
	goto h
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aZ = dQ
	goto aF
aG:
	m.StepsLeft = b - 1
	dS = Fn3019(m, Y, aZ)
	a = m.M
	b = m.StepsLeft
	bR = 1
	dT = m.G1
	if dT == bR {
		bT = Y
		bU = aZ
		bV = bR
		goto m
	}
	bS = dS
	goto aH
aI:
	a0 = bS
	goto h
G:
	bX = p - 1
	if bX != 0 {
		P = bX
		h = aj
		goto j
	}
	ae = 0
	aO = q
	aP = g
	aQ = aj
	aR = X
	aS = r
	goto g
H:
	bY = base.B2i32(P != 1)
	if P != 1 {
		ae = P
		aO = q
		aP = g
		aQ = h
		aR = bY
		aS = r
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	f = bZ
	ak = base.B2i32(bZ == 0)
	a1 = bY
	goto I
J:
	if ak != 0 {
		a3 = ak
		goto i
	}
	b0 = f & 3
	if b0 != 0 {
		a3 = b0
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	d8 = base.B2i32(b1&31 != 5)
	if b1&31 != 5 {
		a3 = d8
		goto i
	}
	a2 = g + 24
	*(*int32)(unsafe.Add(a, uint32(a2))) = 10
	b2 = base.B2i32(h != 2)
	if h != 2 {
		e = f
		j = a2
		c = g
		b7 = b2
		goto O
	}
	J = f
	bs = a2
	K = g
	bt = h
	az = b2
	L = g + 20
	goto k
i:
	d9 = *(*int32)(unsafe.Add(a, _consts[26]))
	if f == 0 {
		goto n
	}
	if f&3 != 0 {
		goto n
	}
	Z = f + 4
c:
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if al == 0 {
		goto aJ
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ea&8220 != 0 {
		goto aK
	}
	b5 = al
aL:
	a5 = b5
aM:
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	a6 = a5
	a7 = a3
	am = d9
	goto K
n:
	switch f {
	case 0:
		Z = 18650180
		goto c
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if f&1 != 0 {
		goto aP
	}
	b3 = 18651740
aQ:
	Z = b3
	goto c
aO:
	Z = 18650176
	goto c
aN:
	Z = 18650172
	goto c
aP:
	b3 = 18650108
	goto aQ
aJ:
	a5 = 0
	goto aM
aK:
	b4 = al
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if eb&8220 != 0 {
		b4 = a4
		goto aR
	}
	b5 = a4
	goto aL
L:
	m.StepsLeft = b - 1
	Fn2269(m, am, 16934299, F)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	ed = m.G1
	if ed == b6 {
		x = a6
		y = a7
		z = am
		A = h
		B = a1
		C = r
		D = b6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eg = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eg
	G = F + 12
	goto Q
R:
	b8 = 1
	m.StepsLeft = b - 1
	ei = Fn1752(m, h, G, b8, j)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == b8 {
		x = e
		y = j
		z = c
		A = h
		B = G
		C = r
		D = 2
		goto a
	}
	b9 = ei
	goto S
T:
	ca = c + 20
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = el - 2
	switch a8 {
	case 0, 8:
		J = e
		bs = j
		K = c
		bt = a8
		az = G
		L = ca
		goto k
	default:
	}
	a9 = a8
	d = ca
	goto U
V:
	ba = 0
	en = m.G1
	if en == 2 {
		goto aS
	}
	an = j
	cb = ba
	cc = ba
aT:
	ev = m.G1
	if ev == 2 {
		goto aU
	}
	cd = ba
aV:
	eC = m.G1
	if eC == 0 {
		goto aW
	}
	ao = cb
	H = cc
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	be = ao
aZ:
	eE = m.G1
	cg = 0
	if base.B2i32(eE == cg)|base.B2i32(cd == cg) != 0 {
		goto a0
	}
	ap = H
a1:
	eH = m.G1
	if eH == 0 {
		goto a2
	}
	ch = be
a3:
	ci = ch
	cj = ap
a4:
	eJ = m.G1
	if eJ == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eU = m.G1
	if eU == 1 {
		x = e
		y = j
		z = c
		A = a9
		B = G
		C = d
		D = 3
		goto a
	}
	I = cm
	goto W
aS:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	et = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	an = es
	cb = eu
	cc = et
	goto aT
a6:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = an
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	cm = 0
	goto o
aU:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	cd = eB
	goto aV
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(ce == 0)
	H = ce
	goto aX
aY:
	if ao != 0 {
		bd = ao
		goto p
	}
	cf = H & 3
	if cf != 0 {
		bd = cf
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if bc&31 == 5 {
		ci = bc
		cj = H
		goto a4
	}
	bd = bc
p:
	be = bd
	goto aZ
a0:
	m.StepsLeft = b - 1
	eF = Fn4368(m, H, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a6
	}
	ap = eF
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(an))) = ap
	eI = *(*int32)(unsafe.Add(a, uint32(ap)))
	ch = eI
	goto a3
a5:
	ck = cj + 16
	if ci&8192 != 0 {
		goto a7
	}
	cl = ck
a8:
	cm = cl
	goto o
a7:
	eK = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = eK
	goto a8
X:
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(eW+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	eX = base.B2i32(bg != 7)
	if bg != 7 {
		w = e
		bv = eX
		n = c
		ac = I
		aH = G
		aI = d
		goto l
	}
	Q = 3
	eY = *(*int32)(unsafe.Add(a, uint32(I)))
	R = I + Q
	eZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if eY^1918985582|(eZ^1953719666) == 0 {
		goto a9
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)))
	cp = e3 ^ 1920103779 | (e4 ^ 1953391986)
	if cp != 0 {
		w = e
		bv = cp
		n = c
		ac = I
		aH = R
		aI = d
		goto l
	}
	bi = 18009524
	bj = 3
	e5 = m.G0
	cq = 16
	bk = e5 - cq
	m.G0 = bk
	m.StepsLeft = b - 1
	e6 = Fn7578(m, bi, bj, bk+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bk + cq
	if e6 != 0 {
		s = e
		k = bj
		t = c
		u = bi
		v = R
		l = d
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[95]))
	ar = e7
	as = bj
	at = bi
	au = R
	goto Y
a9:
	cn = 18009524
	e0 = m.G0
	co = 16
	bh = e0 - co
	m.G0 = bh
	m.StepsLeft = b - 1
	e1 = Fn7578(m, cn, 3, bh+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + co
	if e1 != 0 {
		s = e
		k = Q
		t = c
		u = cn
		v = R
		l = d
		goto b
	}
	aq = 16918705
	S = int32(*(*int8)(unsafe.Add(a, _consts[96])))
	if S < 51 {
		s = e
		k = Q
		t = c
		u = aq
		v = S
		l = d
		goto b
	}
	if S != 51 {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	e2 = int32(*(*int8)(unsafe.Add(a, _consts[97])))
	if 51 <= e2 {
		aB = e
		aC = Q
		aD = c
		aE = aq
		aF = S
		aG = d
		goto f
	}
	s = e
	k = Q
	t = c
	u = aq
	v = S
	l = d
	goto b
Z:
	bl = 0
	e9 = m.G1
	if e9 == 2 {
		goto ba
	}
	bm = ar
	aa = 18009524
	cr = bl
	cs = bl
bb:
	fi = m.G1
	if fi == 2 {
		goto bc
	}
	bn = bl
bd:
	fp = m.G1
	if fp == 0 {
		goto be
	}
	ab = cr
	bo = cs
bf:
	fs = m.G1
	cu = 0
	if base.B2i32(fs == cu)|base.B2i32(bn == cu) != 0 {
		goto bg
	}
	bp = aa
bh:
	fv = m.G1
	if fv == 0 {
		goto bi
	}
	aw = bp
bj:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bn == 1) != 0 {
		goto bk
	}
	cv = aw
bl:
	fz = m.G1
	if fz == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fJ = m.G1
	if fJ == 1 {
		x = ar
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 4
		goto a
	}
	ay = cy
	goto aa
ba:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(av)))
	ff = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(av)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	bm = fe
	aa = fh
	cr = ff
	cs = fg
	goto bb
r:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cx
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bm
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bo
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cy = 0
	goto q
bc:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	bn = fo
	goto bd
be:
	fq = m.G0
	ct = fq - 16
	m.G0 = ct
	m.StepsLeft = b - 1
	fr = Fn8120(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = ct
	bo = fr
	goto bf
bg:
	m.StepsLeft = b - 1
	ft = Fn5817(m, aa, bo)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cw = aa
		cx = 0
		goto r
	}
	bp = ft
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bp
	aw = ab + 12
	goto bj
bk:
	bq = 1
	m.StepsLeft = b - 1
	fx = Fn4361(m, bq, aw, bm)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == bq {
		cw = aw
		cx = bq
		goto r
	}
	cv = fx
	goto bl
bm:
	m.G0 = ab + 16
	cy = cv
	goto q
ab:
	fL = m.G1
	if fL == 2 {
		goto bn
	}
	br = ay
bo:
	fS = m.G1
	fT = m.G1
	if fT == 2 {
		goto bp
	}
	cz = 0
bq:
	if base.B2i32(fS == 0)|base.B2i32(cz == 0) != 0 {
		goto br
	}
bs:
	f1 = m.G1
	if f1 == 0 {
		goto bt
	}
bu:
	gc = m.G1
	if gc == 1 {
		x = ay
		y = as
		z = c
		A = at
		B = au
		C = d
		D = 5
		goto a
	}
	goto ac
bn:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	br = fR
	goto bo
bv:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cA
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = br
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cA
	goto bu
bp:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cz = fZ
	goto bq
br:
	m.StepsLeft = b - 1
	Fn2410(m, br, 6, 10)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cB = 18009524
	T = 3
	gf = m.G0
	cC = 16
	bu = gf - cC
	m.G0 = bu
	m.StepsLeft = b - 1
	gg = Fn7578(m, cB, T, bu+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bu + cC
	if gg != 0 {
		s = J
		k = T
		t = K
		u = cB
		v = az
		l = L
		goto b
	}
	aA = 16918705
	U = int32(*(*int8)(unsafe.Add(a, _consts[96])))
	if U < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	if U != 51 {
		aB = J
		aC = T
		aD = K
		aE = aA
		aF = U
		aG = L
		goto f
	}
	gh = int32(*(*int8)(unsafe.Add(a, _consts[97])))
	if gh < 51 {
		s = J
		k = T
		t = K
		u = aA
		v = U
		l = L
		goto b
	}
	cD = T
	cE = aA
	cF = U
	goto af
ag:
	cG = 0
	cH = cG
	cI = cG
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(n+16))) = ac
	aJ = n + 8
	goto al
am:
	cJ = 0
	gm = m.G1
	if gm == 2 {
		goto bw
	}
	aK = w
	cL = cJ
bx:
	gu = m.G1
	if gu != 0 {
		goto by
	}
	bw = 0
bz:
	gv = m.G1
	gw = m.G1
	if gw == 2 {
		goto bA
	}
	cM = cJ
bB:
	if base.B2i32(gv == 0)|base.B2i32(cM == 0) != 0 {
		goto bC
	}
	bx = aK
bD:
	gF = m.G1
	if gF == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gR = m.G1
	if gR == 1 {
		x = w
		y = aJ
		z = n
		A = ac
		B = aH
		C = aI
		D = 6
		goto a
	}
	bz = cP
	goto an
bF:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aK
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = bw
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	cP = 0
	goto s
bw:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 8
	gr = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(gr)))
	gs = *(*int32)(unsafe.Add(a, uint32(cK)))
	gt = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	aK = gs
	cL = gt
	goto bx
by:
	bw = cL
	goto bz
bA:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cM = gC
	goto bB
bC:
	m.StepsLeft = b - 1
	gD = Fn1843(m, aK)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		goto bF
	}
	bx = gD
	goto bD
bE:
	if bx < 0 {
		by = bw
		goto t
	}
	cN = bx & 16777215
	gG = *(*int32)(unsafe.Add(a, _consts[55]))
	if gG <= cN {
		by = 0
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(cN<<4)+uint32(_consts[56])))
	by = gH
t:
	cP = by
	goto s
ao:
	o = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o
	if o&3 == 0 {
		V = o
		goto d
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gT == 0 {
		goto bG
	}
	aL = o + 1
	if aL&3 == 0 {
		V = aL
		goto d
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gU == 0 {
		ad = aL
		goto e
	}
	aM = o + 2
	if aM&3 == 0 {
		V = aM
		goto d
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gV == 0 {
		ad = aM
		goto e
	}
	cQ = 3
	aN = o + cQ
	if aN&cQ == 0 {
		V = aN
		goto d
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gW == 0 {
		ad = aN
		goto e
	}
	bA = o + 4
	if bA&3 != 0 {
		ad = bA
		goto e
	}
	V = bA
d:
	cR = V - 5
	cS = V - 4
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = 4
	cU = cR + cT
	bB = cS + cT
	cV = *(*int32)(unsafe.Add(a, uint32(bB)))
	cW = -2139062144
	if (16843008-cV|cV)&cW == cW {
		cR = cU
		cS = bB
		goto bH
	}
	cX = cU
	bC = bB
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 1
	cZ = cX + cY
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gX != 0 {
		cX = cZ
		bC = bC + cY
		goto bI
	}
	ad = cZ
e:
	c0 = ad - o
bJ:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = c0
	c1 = w + 16
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if gY&32 != 0 {
		goto bK
	}
	c2 = c1
bL:
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	g0 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = g0
	m.G0 = F + 16
	m.StepsLeft = b
	return
bG:
	c0 = 0
	goto bJ
bK:
	gZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = gZ
	goto bL
ap:
	bD = 1
	m.StepsLeft = b - 1
	Fn6875(m, ae, bD, bD)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == bD {
		x = ae
		y = aO
		z = aP
		A = aQ
		B = aR
		C = aS
		D = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
