package p67

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p57"
	"math"
	"unsafe"
)

func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bl, bm, bn, bo, bp, k, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, d, C, aV, Q, R, aW, S, ax, e, f, bA, bB, bC, bD, bE int32
	var bF, bG, o, bH, bI, aX, H, p, bJ, bK, ay, aY, bL, bM, bN, bO int32
	var j, T, U, g, c, h, bP, aZ, bQ, bR, az, bS, V, bT, bU, W int32
	var X, bV, bW, a0, bX, Y, bY, bZ, Z, aa, b0, b1, b2, ab, b3, a1 int32
	var ac, ad, F, b4, b5, b6, b7, a2, E, b8, a3, I, ae, b9, ca, cb int32
	var cc, a4, G, cd, ce, cf, af, cg, a5, a6, a7, aA, aB, ch, J, ci int32
	var cj, ck, cl, cm, K, cn, co, cp, cq, cr, ag, L, a8, a9, ba, cs int32
	var ct, cu, cv, cw, cx, cy, aC, cz, cA, bb, cB, cC, D, aD, cD, cE int32
	var cF, ah, aE, cG, bc, bd, cH, cI, aF, cJ, cK, cL, aG, aH, aI, cM int32
	var aJ, cN, cO, cP, be, bf, bg, bh, cQ, cR, cS, cT, cU, cV, N, cW int32
	var cX, cY, cZ, c0, aK, c1, ai, aj, ak, al, am, an, c2, c3, c4, aL int32
	var bi, c5, bj, ao, O, ap, aq, ar, as, at, au, c6, av, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, c7, c8, c9, q, r, s, t, u, v, w, x int32
	var y, z, da, db, dc, dd, de, df, l, dg, dh, di int32
	var dj, i, dk, n, bk, P, aw, aU, A float64
	_ = cN
	B = 0
	bl = m.G1
	if bl == 2 {
		goto i
	}
	d = l0
	C = l1
	aV = l2
	Q = B
	R = B
	aW = B
	S = B
	ax = B
	e = B
	f = B
	i = float64(0)
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	o = B
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	H = aV
	p = aW
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	j = C
	T = H
	U = Q
	g = R
	c = S
	h = ax
p:
	bP = m.G1
	aZ = 0
	if base.B2i32(bP == aZ)|base.B2i32(o == aZ) != 0 {
		goto q
	}
	az = U
r:
	bS = m.G1
	if bS != 0 {
		goto s
	}
	V = base.B2i32(az&-3 == 0)
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	W = T
	X = V
v:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	Y = X
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
	Z = W
	aa = Y
z:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	ab = aa
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	ac = d
	ad = Z
	F = ab
D:
	b4 = m.G1
	if b4|ad != 0 {
		goto E
	}
	E = g >> 1
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	I = ac
	ae = g
H:
	b9 = m.G1
	if b9|ae != 0 {
		goto I
	}
	G = c >> 1
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 5) != 0 {
		goto K
	}
	n = i
L:
	cf = m.G1
	if cf != 0 {
		goto M
	}
	af = base.F64_ne(n, n)
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	aB = af
P:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(o == 6) != 0 {
		goto Q
	}
R:
	c0 = m.G1
	if c0 != 0 {
		goto S
	}
	bk = float64(0)
T:
	aK = aB
	P = bk
c:
	c1 = m.G1
	if c1 == 0 {
		goto U
	}
	ai = aK
	aj = F
	ak = c
	al = h
	am = e
	an = f
V:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(o == 7) != 0 {
		goto W
	}
	aL = ai
X:
	if aL != 0 {
		goto Y
	}
	bi = 0
Z:
	c5 = m.G1
	if c5 != 0 {
		goto aa
	}
	bj = bi
ab:
	ao = aL
	O = bj
	ap = aj
	aq = G
	ar = ak
	as = al
	at = am
	au = an
	aw = P
b:
	c6 = m.G1
	if c6 == 0 {
		goto ac
	}
	av = ao
	aM = j
	aN = O
	aO = ap
	aP = aq
	aQ = ar
	aR = as
	aS = at
	aT = au
	aU = aw
d:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(o == 8) != 0 {
		goto ad
	}
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 48
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dj = *(*float64)(unsafe.Add(a, uint32(k)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(k)+40))
	by = *(*int32)(unsafe.Add(a, uint32(k)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = bq
	C = bz
	aV = br
	Q = bs
	R = bt
	aW = bu
	S = bv
	ax = bw
	e = bx
	f = by
	i = dj
	goto j
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = z
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = y
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 48
	m.StepsLeft = b
	return 0
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	o = bG
	goto l
m:
	bI = m.G0
	aX = bI - 32
	m.G0 = aX
	H = base.B2i32(d < 3)
	p = aX
	goto n
o:
	if H != 0 {
		av = d
		aM = C
		aN = H
		aO = Q
		aP = R
		aQ = S
		aR = ax
		aS = e
		aT = f
		aU = i
		goto d
	}
	if d == 3 {
		goto ag
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ay = bK
	aY = base.B2i32(d == 4)
ah:
	if aY == 0 {
		av = d
		aM = C
		aN = H
		aO = Q
		aP = R
		aQ = S
		aR = ay
		aS = e
		aT = f
		aU = i
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	j = bO
	T = 0
	U = bN
	g = bM
	c = bL
	h = ay
	goto p
ag:
	ay = 2
	aY = 1
	goto ah
q:
	m.StepsLeft = b - 1
	bQ = Fn4051(m, j, U)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		q = d
		r = j
		s = T
		t = U
		u = g
		v = c
		w = h
		x = e
		y = f
		A = i
		z = 0
		goto a
	}
	az = bQ
	goto r
s:
	V = az
	goto t
u:
	if V != 0 {
		ao = d
		O = T
		ap = V
		aq = g
		ar = c
		as = h
		at = e
		au = f
		aw = i
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	W = 0
	X = bU
	goto v
w:
	m.StepsLeft = b - 1
	bW = Fn4051(m, g, X)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bX = m.G1
	if bX == a0 {
		q = d
		r = j
		s = W
		t = X
		u = g
		v = c
		w = h
		x = e
		y = f
		A = i
		z = a0
		goto a
	}
	Y = bW
	goto x
y:
	if Y&-3 == 0 {
		ao = d
		O = W
		ap = Y
		aq = g
		ar = c
		as = h
		at = e
		au = f
		aw = i
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = 0
	aa = bZ
	goto z
A:
	m.StepsLeft = b - 1
	b1 = Fn4051(m, c, aa)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = d
		r = j
		s = Z
		t = aa
		u = g
		v = c
		w = h
		x = e
		y = f
		A = i
		z = 2
		goto a
	}
	ab = b1
	goto B
C:
	a1 = base.B2i32(ab&-3 == 0)
	if ab&-3 == 0 {
		ao = d
		O = Z
		ap = a1
		aq = g
		ar = c
		as = h
		at = e
		au = f
		aw = i
		goto b
	}
	ac = base.B2i32(d == 3)
	ad = base.B2i32(g&1 == 0)
	F = a1
	goto D
E:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 3) != 0 {
		goto ai
	}
	a2 = ad
aj:
	E = a2
	goto F
ai:
	m.StepsLeft = b - 1
	b6 = Fn3881(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = ac
		r = j
		s = ad
		t = F
		u = g
		v = c
		w = h
		x = e
		y = f
		A = i
		z = 3
		goto a
	}
	a2 = b6
	goto aj
G:
	if ac != 0 {
		goto ak
	}
	a3 = h
al:
	I = a3
	ae = base.B2i32(c&1 == 0)
	goto H
ak:
	a3 = 4598323
	goto al
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(o == 4) != 0 {
		goto am
	}
	a4 = ae
an:
	G = a4
	goto J
am:
	m.StepsLeft = b - 1
	cb = Fn3881(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = I
		r = j
		s = E
		t = F
		u = ae
		v = c
		w = h
		x = e
		y = f
		A = i
		z = 4
		goto a
	}
	a4 = cb
	goto an
K:
	m.StepsLeft = b - 1
	dk = Fn4095(m, I)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = I
		r = j
		s = E
		t = F
		u = G
		v = c
		w = h
		x = e
		y = f
		A = i
		z = 5
		goto a
	}
	n = dk
	goto L
M:
	af = I
	goto N
O:
	if af != 0 {
		aA = af
		goto e
	}
	a5 = base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
	if a5 != 0 {
		aK = a5
		P = n
		goto c
	}
	a6 = base.F64_lt(n, float64(2.298874e+06))
	if a6 != 0 {
		aA = a6
		goto e
	}
	a7 = base.B2i32(base.F64_gt(n, float64(2.426355e+06)) == 0)
	if base.F64_gt(n, float64(2.426355e+06)) == 0 {
		aK = a7
		P = n
		goto c
	}
	aA = a7
e:
	aB = aA
	goto P
Q:
	J = 0
	ci = m.G1
	if ci == 2 {
		goto ao
	}
	ag = 16868619
	L = J
	a8 = J
	a9 = J
	ba = J
ap:
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	aC = J
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
	D = a8
	aD = a9
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	ah = aD
	aE = ba
av:
	cG = m.G1
	bc = 0
	if base.B2i32(cG == bc)|base.B2i32(aC == bc) != 0 {
		goto aw
	}
	aF = L
ax:
	cJ = m.G1
	if cJ == 0 {
		goto ay
	}
	aG = ag
	aH = aF
	aI = ah
az:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(aC == 1) != 0 {
		goto aA
	}
f:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
g:
	cZ = m.G1
	if cZ == 1 {
		q = aB
		r = j
		s = E
		t = F
		u = G
		v = c
		w = h
		x = e
		y = f
		A = n
		z = 6
		goto a
	}
	goto R
ao:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 20
	cm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	co = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ag = cn
	L = cr
	a8 = co
	a9 = cp
	ba = cq
	goto ap
h:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bh
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aE
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	goto g
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aC = cy
	goto ar
as:
	cA = m.G0
	bb = cA - 16
	m.G0 = bb
	m.StepsLeft = b - 1
	cB = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	D = bb
	aD = base.B2i32(cC&-3 == 0)
	goto at
au:
	if aD != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = L
	m.StepsLeft = b - 1
	cE = Fn6351(m, D+8)
	a = m.M
	b = m.StepsLeft
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ah = cE
	aE = cF
	goto av
aw:
	bd = 0
	m.StepsLeft = b - 1
	cH = Fn2318(m, bd, ah, aE, ag, L)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		be = ag
		bf = L
		bg = ah
		bh = bd
		goto h
	}
	aF = cH
	goto ax
ay:
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aF
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = cK
	aH = cL
	aI = D + 12
	goto az
aA:
	aJ = 1
	m.StepsLeft = b - 1
	cN = Fn6250(m, aG, aH, aJ, aI)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aJ {
		be = aG
		bf = aH
		bg = aI
		bh = aJ
		goto h
	}
	goto f
aB:
	m.G0 = D + 16
	goto g
S:
	bk = n
	goto T
U:
	ai = p + 28
	aj = p + 16
	ak = p + 24
	al = p + 20
	am = p + 12
	an = p + 8
	goto V
W:
	m.StepsLeft = b - 1
	c3 = Fn306(m, j, E, G, P, ai, ak, al, aj, am, an)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		q = ai
		r = j
		s = E
		t = aj
		u = G
		v = ak
		w = al
		x = am
		y = an
		A = P
		z = 7
		goto a
	}
	aL = c3
	goto X
Y:
	bi = 6
	goto Z
aa:
	bj = E
	goto ab
ac:
	m.G0 = p + 32
	m.StepsLeft = b
	return O
ad:
	m.StepsLeft = b - 1
	Fn6149(m, av, 3, 4)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		q = av
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = aR
		x = aS
		y = aT
		A = aU
		z = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, a9, ba, bb, bc, bd, q, be, bf, bg, bh, bi, bj, n, o, p int32
	var ax, af, ay, bk, bl, bm, bn, bo, bp, bq, f, br, bs, az, J, r int32
	var bt, aA, aB, bu, aC, bv, bw, bx, aD, ag, e, by, bz, bA, aE, bB int32
	var bC, aF, K, bD, aG, bE, bF, B, bG, ah, bH, bI, bJ, bK, bL, s int32
	var bM, bN, bO, bP, bQ, bR, L, ai, aj, ak, al, aH, bS, bT, bU, bV int32
	var bW, bX, bY, aI, bZ, b0, am, b1, aJ, b2, b3, aK, b4, b5, b6, b7 int32
	var b8, b9, ca, t, cb, cc, cd, aL, aM, ce, an, cf, d, c, cg, aN int32
	var ao, ch, aO, aP, aQ, ci, N, O, cj, ck, cl, cm, cn, co, P, cp int32
	var cq, cr, cs, Q, ap, aq, ar, ct, cu, cv, cw, cx, cy, cz, cA, aR int32
	var aS, cB, cC, aT, cD, cE, cF, cG, cH, cI, cJ, R, cK, cL, cM, aU int32
	var cN, S, cO, cP, T, cQ, cR, cS, aV, aW, C, cT, cU, u, aX, cV int32
	var cW, cX, U, cY, cZ, aY, v, as, c0, c1, c2, V, c3, c4, c5, w int32
	var c6, c7, c8, W, c9, aZ, at, da, X, D, db, a0, au, dc, dd, de int32
	var Y, df, dg, a1, x, av, dh, di, dj, Z, dk, dl, dm, E, dn, do int32
	var dp, aa, dq, a2, a3, F, G, y, H, dr, I, ab, ac, ad, ae, ds int32
	var a4, dt, du, a5, a6, aw, a7, a8, dv, dw, dx, dy, g, h, i, j int32
	var k, l, dz, dA, dB, dC, dD, dE, z, dF, dG, dH int32
	_ = dw
	A = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	n = l0
	o = l1
	p = l2
	ax = A
	af = A
	ay = A
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	f = A
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	J = ax
	r = ay
m:
	bt = m.G1
	if bt == 0 {
		goto n
	}
	aD = A
	ag = J
	e = af
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	K = ag
q:
	bD = m.G1
	aG = 0
	if base.B2i32(bD == aG)|base.B2i32(f == aG) != 0 {
		goto r
	}
	B = K
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	an = p
u:
	cf = m.G1
	if cf == 0 {
		F = n
		G = o
		y = an
		H = B
		goto b
	}
	d = an
	c = B
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	ao = n
x:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	N = ao
	O = o
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	S = N
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	T = O
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	aV = S
F:
	aW = T
	C = aV
G:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto H
	}
	u = base.B2i32(0 <= C)
I:
	if u != 0 {
		goto J
	}
	aX = 1
K:
	if aX != 0 {
		goto L
	}
	X = C
	D = u
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	au = X
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 8) != 0 {
		goto P
	}
	Y = au
Q:
	df = m.G1
	if df == 0 {
		goto R
	}
	a1 = Y
S:
	x = a1
	av = D
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 9) != 0 {
		goto U
	}
	Z = av
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 10) != 0 {
		goto W
	}
	E = x
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 11) != 0 {
		goto Y
	}
	aa = Z
Z:
	dq = m.G1
	if dq == 0 {
		goto aa
	}
	a3 = aa
ab:
	F = E
	G = a3
	y = d
	H = c
b:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	I = F
	ab = G
	ac = y
	ad = H
	ae = e
c:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 12) != 0 {
		goto ad
	}
ae:
	du = m.G1
	if du == 0 {
		goto af
	}
	a5 = I
	a6 = ab
	aw = ac
	a7 = ad
	a8 = ae
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 13) != 0 {
		goto ag
	}
e:
	dy = m.G1
	if dy == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	n = be
	o = bf
	p = bg
	ax = bh
	af = bj
	ay = bi
	goto i
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = l
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = k
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	f = bq
	goto k
l:
	bs = m.G0
	az = bs - 16
	m.G0 = az
	J = base.B2i32(n <= 0)
	r = az
	goto m
n:
	if J != 0 {
		I = n
		ab = o
		ac = p
		ad = J
		ae = af
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = 3
	if n != 1 {
		goto ah
	}
	aC = aB
ai:
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	m.StepsLeft = b - 1
	bx = Fn6142(m, bw)
	a = m.M
	b = m.StepsLeft
	aD = base.B2i32(bx != 0)
	ag = aC
	e = aA
	goto o
ah:
	if n != 2 {
		I = n
		ab = o
		ac = p
		ad = aB
		ae = aA
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = bu
	goto ai
p:
	if aD != 0 {
		d = p
		c = ag
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	aE = Fn6153(m, bA)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto aj
	}
	aF = 0
ak:
	K = aF
	goto q
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	aF = bC
	goto ak
r:
	m.StepsLeft = b - 1
	bE = Fn5587(m, K)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = n
		h = o
		i = p
		j = K
		k = e
		l = 0
		goto a
	}
	B = bE
	goto s
t:
	ah = 0
	bH = m.G1
	if bH == 2 {
		goto al
	}
	L = p
	ai = B
	aj = n
	ak = o
	al = ah
	aH = ah
am:
	bS = m.G1
	if bS == 2 {
		goto an
	}
	aI = ah
ao:
	bZ = m.G1
	if bZ == 0 {
		goto ap
	}
	am = aH
aq:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ar
	}
	aK = L
as:
	b4 = m.G1
	if b4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = 1
	ce = m.G1
	if ce == aM {
		g = n
		h = o
		i = p
		j = B
		k = e
		l = aM
		goto a
	}
	an = aL
	goto u
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	L = bM
	ai = bN
	aj = bO
	ak = bP
	al = bQ
	aH = bR
	goto am
au:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = am
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aL = 0
	goto f
an:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aI = bY
	goto ao
ap:
	m.StepsLeft = b - 1
	b0 = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	am = b0
	goto aq
ar:
	m.StepsLeft = b - 1
	b2 = Fn2166(m, L, ai, aj, ak, al, am)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto au
	}
	aK = b2
	goto as
at:
	aL = aK
	goto f
w:
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aN
	ao = base.B2i32(c&aN == 0)
	goto x
y:
	if ao != 0 {
		ci = *(*int32)(unsafe.Add(a, _consts[4]))
		N = ci
		O = r + 12
		goto z
	}
	aO = c >> 1
	aP = 0
	aQ = base.B2i32(aP < aO)
	aW = aQ
	C = aQ - base.B2i32(aO < aP)
	goto G
A:
	ck = m.G1
	if ck == 2 {
		goto av
	}
	Q = c
	ap = N
	aq = 1
	ar = O
aw:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto ax
	}
	aR = 0
ay:
	if base.B2i32(ct == 0)|base.B2i32(aR == 0) != 0 {
		goto az
	}
	aT = Q
aA:
	cD = m.G1
	if cD == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cN = m.G1
	if cN == 1 {
		g = N
		h = O
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	S = aU
	goto B
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = cp
	ap = cq
	aq = cr
	ar = cs
	goto aw
aC:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ar
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	aU = 0
	goto g
ax:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aR = cA
	goto ay
az:
	aS = 1
	m.StepsLeft = b - 1
	cB = Fn6194(m, Q, ap, aq, ar, aS)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aS {
		goto aC
	}
	aT = cB
	goto aA
aB:
	aU = aT
	goto g
C:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	T = cP
	goto D
E:
	m.StepsLeft = b - 1
	cR = Fn1571(m, S, c, T)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = S
		h = T
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	aV = cR
	goto F
H:
	u = aW
	goto I
J:
	aX = cT
	goto K
L:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 4) != 0 {
		goto aD
	}
	U = C
aE:
	cY = m.G1
	if cY == 0 {
		goto aF
	}
	aY = U
aG:
	v = aY
	as = u
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto aI
	}
	V = as
aJ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 6) != 0 {
		goto aK
	}
	w = v
aL:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 7) != 0 {
		goto aM
	}
	W = V
aN:
	c9 = m.G1
	if c9 == 0 {
		goto aO
	}
	at = W
aP:
	da = m.G1
	if da == 0 {
		F = w
		G = at
		y = d
		H = c
		goto b
	}
	X = w
	D = at
	goto M
aD:
	m.StepsLeft = b - 1
	cW = Fn253(m, d, e)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = C
		h = u
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = cW
	goto aE
aF:
	cZ = base.B2i32(U < 0)
	if U < 0 {
		F = cZ
		G = u
		y = d
		H = c
		goto b
	}
	aY = d
	goto aG
aI:
	m.StepsLeft = b - 1
	c1 = Fn6302(m, v)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = v
		h = as
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = c1
	goto aJ
aK:
	m.StepsLeft = b - 1
	c4 = Fn239(m, v, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		g = v
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	w = c4
	goto aL
aM:
	m.StepsLeft = b - 1
	c7 = Fn253(m, w, e)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = w
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = c7
	goto aN
aO:
	aZ = base.B2i32(0 <= W)
	if 0 <= W {
		v = w
		as = aZ
		goto aH
	}
	at = aZ
	goto aP
N:
	a0 = base.B2i32(X == 0)
	if X == 0 {
		a5 = a0
		a6 = D
		aw = d
		a7 = c
		a8 = e
		goto d
	}
	au = a0
	goto O
P:
	m.StepsLeft = b - 1
	dd = Fn253(m, d, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = au
		h = D
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	Y = dd
	goto Q
R:
	dg = base.B2i32(1 < Y)
	if 1 < Y {
		F = dg
		G = D
		y = d
		H = c
		goto b
	}
	a1 = d
	goto S
U:
	m.StepsLeft = b - 1
	di = Fn6302(m, x)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = x
		h = av
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = di
	goto V
W:
	m.StepsLeft = b - 1
	dl = Fn239(m, x, c)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = x
		h = Z
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	E = dl
	goto X
Y:
	m.StepsLeft = b - 1
	do = Fn253(m, E, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = E
		h = Z
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	aa = do
	goto Z
aa:
	a2 = base.B2i32(aa < 2)
	if aa < 2 {
		x = E
		av = a2
		goto T
	}
	a3 = a2
	goto ab
ac:
	m.G0 = r + 16
	m.StepsLeft = b
	return y
ad:
	a4 = 1
	m.StepsLeft = b - 1
	Fn6149(m, I, a4, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == a4 {
		g = I
		h = ab
		i = ac
		j = ad
		k = ae
		l = 12
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	dw = Fn6302(m, aw)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		g = a5
		h = a6
		i = aw
		j = a7
		k = a8
		l = 13
		goto a
	}
	goto e
	goto e
}
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bd, be, bf, bg, bh, f, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, k, o, q, l, r, s, p, w, x, ay, az, bt, bu, bv int32
	var bw, bx, by, bz, t, bA, bB, aA, K, j, bC, L, bD, N, bE, aB int32
	var aC, bF, bG, ak, bH, al, aD, bI, y, aE, O, bJ, aF, aG, g, bK int32
	var aH, bL, c, aI, P, bM, am, aJ, bN, bO, aK, bP, bQ, an, aL, Q int32
	var bR, ao, aM, bS, bT, aN, aO, ap, bU, bV, bW, bX, R, bY, aP, S int32
	var bZ, aQ, b0, b1, aR, aq, e, b2, b3, ar, aS, u, as, aT, b4, aU int32
	var b5, T, U, b6, aV, b7, b8, V, b9, ca, aW, aX, cb, cc, aY, W int32
	var z, cd, ce, X, Y, cf, cg, ch, A, Z, aa, at, ci, cj, ck, ab int32
	var cl, d, aZ, ac, cm, au, a0, cn, co, a1, cp, cq, av, a2, ad, cr int32
	var aw, a3, cs, ct, a4, a5, ax, cu, cv, cw, cx, ae, a6, a7, cy, af int32
	var ag, cz, a8, ah, cA, B, C, D, E, F, cB, cC, cD, cE, cF, cG int32
	var h, cH, cI, cJ int32
	var cK, cL, i, a9, G, cM, cN, cO, ba, v, H, bb, ai, bc, n, I float64
	var J float64
	aj = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	k = l0
	o = l1
	q = l2
	i = l3
	l = l4
	r = l5
	s = l6
	p = l7
	w = l8
	x = l9
	ay = aj
	az = aj
	a9 = float64(0)
j:
	bt = m.G1
	if bt == 2 {
		goto k
	}
	t = aj
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	K = ay
	j = az
	G = a9
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	L = K
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	N = L
r:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(t == aB) != 0 {
		goto s
	}
	ak = N
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	aD = ak
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	aE = aD
	ba = G
x:
	O = aE
	v = ba
b:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	aG = O
z:
	g = aG
	H = v
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	S = o
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(t == 1) != 0 {
		goto D
	}
E:
	b1 = m.G1
	if b1 == 0 {
		goto F
	}
	aq = S
	e = l
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	T = aq
	U = p
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(t == 2) != 0 {
		goto J
	}
	V = T
K:
	b9 = m.G1
	if b9 == 0 {
		goto L
	}
	aW = V
	aX = U
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	aY = aW
O:
	W = aY
	z = aX
c:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	X = W
	ai = i
	Y = e
Q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
S:
	ch = m.G1
	if ch == 0 {
		ah = Y
		goto d
	}
	A = X
	bc = ai
	Z = Y
	aa = z
	at = g
	n = H
T:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(t == 4) != 0 {
		goto U
	}
V:
	ck = m.G1
	if ck == 0 {
		goto W
	}
	a6 = Z
	a7 = at
X:
	cy = m.G1
	if cy == 0 {
		goto Y
	}
	af = a6
	ag = a7
e:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	a8 = af
aa:
	ah = a8
d:
	cA = m.G1
	if cA == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 60
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = *(*float64)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+44))
	br = *(*int32)(unsafe.Add(a, uint32(f)+48))
	cL = *(*float64)(unsafe.Add(a, uint32(f)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = bi
	o = bs
	q = bj
	i = cK
	l = bk
	r = bl
	s = bm
	p = bn
	w = bo
	x = bp
	ay = bq
	az = br
	a9 = cL
	goto j
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = F
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = j
	*(*float64)(unsafe.Add(a, uint32(h)+52)) = J
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 60
	m.StepsLeft = b
	return 0
k:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	t = bz
	goto l
m:
	bB = m.G0
	aA = bB - 32
	m.G0 = aA
	K = base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000)))
	j = aA
	G = i
	goto n
o:
	if K != 0 {
		O = K
		v = G
		goto b
	}
	L = k & 1
	goto p
q:
	if L != 0 {
		aD = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	N = j + 16
	goto r
s:
	aC = 1
	m.StepsLeft = b - 1
	bF = Fn6295(m, k, 60, aC, N)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == aC {
		B = o
		I = i
		C = l
		D = p
		E = N
		J = G
		F = 0
		goto a
	}
	ak = bF
	goto t
u:
	if ak != 0 {
		goto ac
	}
	al = 18573040
ad:
	cM = *(*float64)(unsafe.Add(a, uint32(al)))
	O = al
	v = cM
	goto b
ac:
	al = 18573032
	goto ad
w:
	y = k >> 1
	if y <= 1581 {
		goto ae
	}
	if uint32(y) < 1931 {
		g = y
		H = G
		goto A
	}
	cO = *(*float64)(unsafe.Add(a, _consts[5]))
	aE = y
	ba = cO
	goto x
ae:
	cN = *(*float64)(unsafe.Add(a, _consts[6]))
	O = y
	v = cN
	goto b
y:
	aF = base.F64_ne(v, float64(0))
	if aF != 0 {
		A = o
		bc = i
		Z = l
		aa = p
		at = aF
		n = v
		goto T
	}
	aG = k >> 1
	goto z
B:
	aH = j + 28
	bL = m.G0
	c = bL - 32
	m.G0 = c
	if o < 0 {
		goto af
	}
	an = o
ag:
	aL = int32(uint32(q)>>28)&8 + q
	Q = 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bR = Fn342(m, g, 1, Q, i, c+28, c+24, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto ai
	}
aj:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = ao + 3
	if ao <= -4 {
		goto ak
	}
	bT = base.I32_rem_u_s(aM, int32(7))
	aN = bT
al:
	aO = aM + (aL + an*7) - aN - 8
	*(*int32)(unsafe.Add(a, uint32(aH))) = aO
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = base.B2i32(base.F64_gt(i, base.F64_convert_i32_s(aO)) == ap)
	bU = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	Fn322(m, bU, i, c+12, s, p)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != bV {
		R = ap
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if an != bW {
		R = ap
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	R = base.B2i32(aL == bX)
f:
	m.G0 = c + 32
	if R == 0 {
		a6 = l
		a7 = g
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aP = 1
	S = bY<<(uint(aP)%32) | aP
	goto C
af:
	aI = 1
	P = aI
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bM = Fn342(m, g+aI, 1, P, i, c+28, c+24, c+20, c+16)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto an
	}
ao:
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = am + 3
	if am <= -4 {
		goto ap
	}
	bO = base.I32_rem_u_s(aJ, int32(7))
	aK = bO
aq:
	m.StepsLeft = b - 1
	Fn322(m, aJ+o*7-aK, i, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bP != g {
		R = 0
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = bQ
	goto ag
an:
	if P != 30 {
		P = P + 1
		goto am
	}
	goto ao
ap:
	bN = base.I32_rem_u_s(-4-am, int32(7))
	aK = 6 - bN
	goto aq
ai:
	if Q != 30 {
		Q = Q + 1
		goto ah
	}
	goto aj
ak:
	bS = base.I32_rem_u_s(-4-ao, int32(7))
	aN = 6 - bS
	goto al
D:
	m.StepsLeft = b - 1
	Fn308(m, S, l, w)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b0 = m.G1
	if b0 == aQ {
		B = S
		I = i
		C = l
		D = p
		E = g
		J = H
		F = aQ
		goto a
	}
	goto E
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = base.B2i32(aR == 0)
	e = aR
	goto G
H:
	if aq != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	u = b3 & 31
ar:
	as = u - 10
	switch as {
	case 0:
		W = as
		z = u
		goto c
	default:
		aU = u
	case 5:
		goto as
	case 11:
		aW = as
		aX = u
		goto M
	}
at:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	T = b5
	U = aU
	goto I
as:
	aT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	b4 = base.B2i32(aT == 1)
	if aT == 1 {
		af = e
		ag = g
		goto e
	}
	W = b4
	z = u
	goto c
h:
	ar = base.I32_rotl(e, int32(31))
	if int32(1)<<(uint(ar)%32)&43 != 0 {
		goto au
	}
	aS = 0
av:
	if aS != 0 {
		aU = ar
		goto at
	}
	u = e&1 | 20
	goto ar
au:
	aS = base.B2i32(uint32(ar) <= 5)
	goto av
J:
	aV = 1
	m.StepsLeft = b - 1
	b7 = Fn6295(m, e, T, aV, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aV {
		B = T
		I = i
		C = e
		D = U
		E = g
		J = H
		F = 2
		goto a
	}
	V = b7
	goto K
L:
	ca = base.B2i32(V == 0)
	if V == 0 {
		W = ca
		z = U
		goto c
	}
	af = e
	ag = g
	goto e
N:
	cc = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		af = e
		ag = g
		goto e
	}
	aY = cc
	goto O
P:
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if ce != 0 {
		goto aw
	}
	bb = float64(1)
ax:
	X = j + 24
	ai = bb
	Y = 1
	goto Q
aw:
	bb = float64(-1)
	goto ax
R:
	m.StepsLeft = b - 1
	Fn304(m, k, ai, X, r)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		B = X
		I = ai
		C = Y
		D = z
		E = g
		J = H
		F = 3
		goto a
	}
	goto S
U:
	m.StepsLeft = b - 1
	Fn304(m, k, n, Z, r)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		B = A
		I = bc
		C = Z
		D = aa
		E = at
		J = n
		F = 4
		goto a
	}
	goto V
W:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = m.G0
	d = cl - 32
	m.G0 = d
	if A < 0 {
		goto ay
	}
	av = A
az:
	a2 = int32(uint32(q)>>28)&8 + q
	ad = 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cr = Fn342(m, ab, 1, ad, n, d+28, d+24, d+20, d+16)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto aB
	}
aC:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = aw + 3
	if aw <= -4 {
		goto aD
	}
	ct = base.I32_rem_u_s(a3, int32(7))
	a4 = ct
aE:
	a5 = a3 + (a2 + av*7) - a4 - 8
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = base.B2i32(base.F64_gt(n, base.F64_convert_i32_s(a5)) == ax)
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn322(m, cu, n, d+12, s, aa)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != cv {
		ae = ax
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if av != cw {
		ae = ax
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	ae = base.B2i32(a2 == cx)
g:
	m.G0 = d + 32
	ah = ae
	goto d
ay:
	aZ = 1
	ac = aZ
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cm = Fn342(m, ab+aZ, 1, ac, n, d+28, d+24, d+20, d+16)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto aG
	}
aH:
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = au + 3
	if au <= -4 {
		goto aI
	}
	co = base.I32_rem_u_s(a0, int32(7))
	a1 = co
aJ:
	m.StepsLeft = b - 1
	Fn322(m, a0+A*7-a1, n, d+12, d+8, d+4)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp != ab {
		ae = 0
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = cq
	goto az
aG:
	if ac != 30 {
		ac = ac + 1
		goto aF
	}
	goto aH
aI:
	cn = base.I32_rem_u_s(-4-au, int32(7))
	a1 = 6 - cn
	goto aJ
aB:
	if ad != 30 {
		ad = ad + 1
		goto aA
	}
	goto aC
aD:
	cs = base.I32_rem_u_s(-4-aw, int32(7))
	a4 = 6 - cs
	goto aE
Y:
	ah = 0
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	a8 = 1
	goto aa
ab:
	m.G0 = j + 32
	m.StepsLeft = b
	return ah
}
func Fn318(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, av, aw, ax, ay, az, g, aA, aB, aC, aD, aE, b, R, F, S int32
	var T, aF, aG, aH, aI, aJ, aK, aL, e, aM, aN, U, V, x, y, f int32
	var aO, W, aP, X, aQ, aR, aS, Y, t, aT, aU, h, d, aV, Z, aW int32
	var u, aX, aa, aY, aZ, a0, ab, ac, ad, G, a1, a2, H, I, a3, a4 int32
	var i, z, a5, a6, J, ae, A, af, a7, a8, B, a9, ag, ba, bb, C int32
	var bc, ah, bd, v, be, bf, bg, K, bh, D, bi, bj, bk, bl, E, ai int32
	var bm, aj, ak, bn, j, k, l, n, o, bo, bp, bq, br, bs, bt, p int32
	var bu, bv, bw int32
	var bx, q, by, L, N, al, am, an, ao, ap, aq, O, ar, as, at, P float64
	var w, au, Q, r float64
	s = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	b = l0
	R = s
	F = s
	S = s
	T = s
	q = float64(0)
g:
	aF = m.G1
	if aF == 2 {
		goto h
	}
	e = s
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	x = R
	y = S
	f = T
k:
	aO = m.G1
	if y != 0 {
		goto l
	}
	W = 1
m:
	if W != 0 {
		goto n
	}
	t = x
o:
	aT = m.G1
	if aT == 0 {
		goto p
	}
	h = F
	d = y
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	u = t
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	L = q
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	G = u
	P = L
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	H = G
	I = h
	w = P
d:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	i = H
	z = I
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	B = z
C:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	C = B
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	ah = C
G:
	bd = m.G1
	if base.B2i32(bd == 0)&base.B2i32(uint32(d) < 2) != 0 {
		E = b
		goto b
	}
	v = ah
c:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	K = b
I:
	bh = m.G1
	if bh == 0 {
		goto J
	}
	D = K
	Q = w
K:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	bk = m.G1
	if bk == 0 {
		goto N
	}
	E = D
b:
	ai = 1
	bm = m.G1
	if bm != 0 {
		goto O
	}
	aj = i<<(uint(ai)%32) | ai
P:
	ak = aj
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*float64)(unsafe.Add(a, uint32(g)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = aA
	R = aB
	F = aE
	S = aC
	T = aD
	q = bx
	goto g
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = o
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = f
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 28
	m.StepsLeft = c
	return 0
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	e = aL
	goto i
j:
	aN = m.G0
	U = aN - 16
	m.G0 = U
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	x = V
	y = base.B2i32(V&128 == 0)
	f = U
	goto k
l:
	W = aO
	goto m
n:
	aP = m.G1
	X = 0
	if base.B2i32(aP == X)|base.B2i32(e == X) != 0 {
		goto S
	}
T:
	aR = m.G1
	if aR != 0 {
		goto U
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = aS
V:
	t = Y
	goto o
S:
	m.StepsLeft = c - 1
	Fn315(m, b)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		j = b
		k = x
		l = F
		n = y
		r = q
		o = 0
		goto a
	}
	goto T
U:
	Y = x
	goto V
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = t & 128
	d = aU
	goto q
r:
	if h != 0 {
		G = t
		P = q
		goto w
	}
	Z = t & 4
	if Z != 0 {
		H = Z
		I = h
		w = q
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = aW
	goto s
t:
	m.StepsLeft = c - 1
	by = Fn320(m, b)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aY = m.G1
	if aY == aa {
		j = b
		k = u
		l = h
		n = d
		r = q
		o = aa
		goto a
	}
	L = by
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 | 4
	N = base.F64_convert_i32_s(u)
	if base.F64_lt(N, L) != 0 {
		goto W
	}
	al = base.F64_floor(base.F64_div(base.F64_add(N, float64(-1.86721625e+06)), float64(36524.25)))
	am = base.F64_sub(base.F64_add(al, base.F64_convert_i32_s(u+1)), base.F64_floor(base.F64_mul(al, float64(0.25))))
X:
	an = base.F64_add(am, float64(1524))
	ao = float64(365.25)
	ap = base.F64_floor(base.F64_div(base.F64_add(an, float64(-122.1)), ao))
	aq = base.F64_sub(an, base.F64_floor(base.F64_mul(ap, ao)))
	O = base.F64_floor(base.F64_div(aq, float64(30.6001)))
	ab = base.F64_le(O, float64(13))
	if ab != 0 {
		goto Y
	}
	ar = float64(-4715)
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_trunc_sat_f64_s(base.F64_add(ap, ar))
	as = base.F64_sub(aq, base.F64_floor(base.F64_mul(O, float64(30.6001))))
	ac = base.I32_trunc_sat_f64_s(as) << 17
	if ab != 0 {
		goto aa
	}
	at = float64(-13)
ab:
	ad = ac | base.I32_trunc_sat_f64_s(base.F64_add(O, at))<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	H = ad
	I = ac
	w = as
	goto d
W:
	am = N
	goto X
Y:
	ar = float64(-4716)
	goto Z
aa:
	at = float64(-1)
	goto ab
x:
	m.StepsLeft = c - 1
	Fn315(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = b
		k = G
		l = h
		n = d
		r = P
		o = 2
		goto a
	}
	goto y
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = a4
	z = base.B2i32(d == 0)
	goto A
B:
	if z != 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	af = a6 & 31
ac:
	switch af - 10 {
	case 0:
		v = A
		goto c
	default:
	case 5:
		goto ad
	case 11:
		ah = A
		goto G
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	B = a8
	goto C
ad:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a7 == 1 {
		E = b
		goto b
	}
	v = A
	goto c
e:
	J = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(J)%32)&43 != 0 {
		goto af
	}
	ae = 0
ag:
	if ae != 0 {
		goto ae
	}
	A = J
	af = d&1 | 20
	goto ac
af:
	ae = base.B2i32(uint32(J) <= 5)
	goto ag
D:
	ag = 1
	m.StepsLeft = c - 1
	ba = Fn6295(m, d, B, ag, f)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == ag {
		j = b
		k = i
		l = B
		n = d
		r = w
		o = 3
		goto a
	}
	C = ba
	goto E
F:
	if C == 0 {
		v = C
		goto c
	}
	E = b
	goto b
H:
	m.StepsLeft = c - 1
	bf = Fn323(m, b)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		j = b
		k = i
		l = v
		n = d
		r = w
		o = 4
		goto a
	}
	K = bf
	goto I
J:
	if K != 0 {
		goto ah
	}
	au = float64(-1)
ai:
	D = f + 12
	Q = au
	goto K
ah:
	au = float64(1)
	goto ai
L:
	m.StepsLeft = c - 1
	Fn352(m, d, i, Q, D)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = D
		k = i
		l = v
		n = d
		r = Q
		o = 5
		goto a
	}
	goto M
N:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = bl
	goto Q
O:
	aj = E
	goto P
R:
	m.G0 = f + 16
	m.StepsLeft = c
	return ak
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bC, bD, bE, bF, bG, s, bH, bI, bJ, bK, bL, bM, bN, l, D int32
	var E, aK, F, aL, c, bO, bP, bQ, bR, bS, bT, bU, d, bV, bW, aM int32
	var ag, e, bX, bY, ah, bZ, aN, ai, aj, b0, aO, aP, b1, b2, aQ, aR int32
	var b3, ak, G, b4, al, b5, b6, b7, b8, b9, aS, ca, cb, aT, aU, cc int32
	var cd, ce, cf, cg, ch, ci, aV, cj, ck, cl, P, am, cm, aW, cn, co int32
	var an, cp, cq, cr, cs, ct, cu, cv, aX, cw, cx, cy, aY, aZ, cz, n int32
	var cA, cB, Q, cC, cD, cE, q, cF, cG, R, cH, cI, cJ, cK, cL, cM int32
	var a0, cN, cO, S, ao, cP, cQ, cR, cS, cT, cU, cV, cW, a1, cX, cY int32
	var a2, cZ, c0, c1, c2, c3, c4, c5, a3, c6, c7, c8, a4, c9, o, da int32
	var H, db, a5, a6, ap, dc, dd, de, a7, df, a8, dg, dh, di, dj, dk int32
	var T, I, t, J, dl, U, dm, a9, dn, do, dp, dq, dr, y, ds, dt int32
	var du, dv, dw, dx, aq, V, K, ar, as, ba, dy, dz, dA, dB, dC, dD int32
	var dE, at, dF, dG, u, bb, W, au, X, dH, bc, av, dI, bd, be, dJ int32
	var dK, aw, dL, dM, ax, ay, dN, dO, bf, dP, bg, dQ, bh, bi, bj, bk int32
	var dR, dS, dT, dU, dV, dW, z, dX, dY, dZ, bl, d0, az, d1, bm, L int32
	var d2, Y, d3, aA, d4, d5, d6, d7, d8, v, d9, ea, eb, ec, ed, ee int32
	var ef, Z, aB, aC, aD, aE, bn, bo, eg, eh, ei, ej, ek, el, em, bp int32
	var en, bq, eo, ep, br, aF, aG, aH, eq, bs, er, es, bt, et, eu, ev int32
	var ew, ex, ey, ez, w, eA, eB, eC, bu, eD, aa, eE, bv, eF, eG, p int32
	var eH, bw, A, r, B, bx, eI, by, eJ, eK, bz, bA, aI, eL, bB, eM int32
	var eN, N, eO, eP, eQ, ab, ac, ad, O, ae, eR, eS, aJ, eT, eU, eV int32
	var af, eW, f, g, h, i, j, k, eX, eY, eZ, e0, e1, e2, x, e3 int32
	var e4, e5 int32
	C = 0
	bC = m.G1
	if bC == 2 {
		goto i
	}
	l = l0
	D = l1
	E = l2
	aK = C
	F = C
	aL = C
	c = C
j:
	bO = m.G1
	if bO == 2 {
		goto k
	}
	d = C
l:
	bV = m.G1
	if bV == 0 {
		goto m
	}
	ag = aK
	e = aL
n:
	bX = m.G1
	if bX|ag == 0 {
		goto o
	}
	ai = D
	aj = ag
p:
	b0 = m.G1
	aO = 0
	if base.B2i32(b0 == aO)|base.B2i32(d == aO) != 0 {
		goto q
	}
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	aQ = ai
	aR = aj
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
v:
	ak = aQ
	G = aR
w:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	n = ak
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	Q = l
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	q = F
C:
	cF = m.G1
	if cF == 0 {
		goto D
	}
	R = Q
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	o = R
G:
	da = m.G1
	if da != 0 {
		goto H
	}
	H = base.B2i32(o == 0)
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	ap = H
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
	a7 = o
M:
	df = m.G1
	if df == 0 {
		goto N
	}
	T = a7
	I = n
	t = ap
	J = q
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	U = T
Q:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
	az = J
S:
	d1 = m.G1
	if d1 == 0 {
		af = az
		goto b
	}
	bm = U
	L = az
T:
	d2 = m.G1
	if d2 != 0 {
		goto U
	}
	Y = e + 4
V:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
	aa = Y
X:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	p = L
Z:
	eH = m.G1
	if eH == 0 {
		goto aa
	}
	bw = aa
	A = c
ab:
	r = bw
	B = I
	bx = t
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = m.G1
	if eI == 0 {
		goto ad
	}
	aI = bx
ae:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(d == 8) != 0 {
		goto af
	}
	N = aI
ag:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(d == 9) != 0 {
		goto ah
	}
ai:
	eQ = m.G1
	if eQ == 0 {
		goto aj
	}
	ab = r
	ac = B
	ad = N
	O = p
	ae = A
c:
	eR = m.G1
	if eR == 0 {
		goto ak
	}
	aJ = ab
al:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 10) != 0 {
		goto am
	}
an:
	eV = m.G1
	if eV == 0 {
		goto ao
	}
	af = O
b:
	eW = m.G1
	if eW == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l = bH
	D = bN
	E = bI
	aK = bJ
	F = bK
	aL = bL
	c = bM
	goto j
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = k
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = j
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 28
	m.StepsLeft = b
	return 0
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	d = bU
	goto l
m:
	bW = m.G0
	aM = bW - 16
	m.G0 = aM
	ag = base.B2i32(l <= 0)
	e = aM
	goto n
o:
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	ah = base.B2i32(l == 1)
	if l == 1 {
		aQ = D
		aR = ah
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	aN = base.B2i32(l == 2)
	if l == 2 {
		ak = aN
		G = ah
		goto w
	}
	ai = aN
	aj = ah
	goto p
q:
	aP = 1
	m.StepsLeft = b - 1
	Fn6149(m, l, aP, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aP {
		f = l
		g = ai
		h = aj
		i = F
		j = c
		k = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto v
x:
	al = 0
	b5 = m.G1
	if b5 == 2 {
		goto aq
	}
	aT = al
	aU = al
ar:
	cc = m.G1
	if cc == 2 {
		goto as
	}
	aV = al
at:
	cj = m.G1
	if cj == 0 {
		goto au
	}
	P = aT
	am = aU
av:
	cm = m.G1
	aW = 0
	if base.B2i32(cm == aW)|base.B2i32(aV == aW) != 0 {
		goto aw
	}
	an = P
ax:
	cp = m.G1
	if cp == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cz = m.G1
	if cz == aZ {
		f = l
		g = ak
		h = G
		i = F
		j = c
		k = aZ
		goto a
	}
	n = aY
	goto y
aq:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	cb = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = ca
	aU = cb
	goto ar
az:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = P
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = am
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 8
	aY = 0
	goto d
as:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aV = ci
	goto at
au:
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	P = cl
	am = ck
	goto av
aw:
	m.StepsLeft = b - 1
	cn = Fn2662(m, P, am, 8, 48)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto az
	}
	an = cn
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(an+8))) = 2
	aY = an
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	cB = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = cB
	goto A
B:
	m.StepsLeft = b - 1
	cD = Fn5587(m, Q)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		f = Q
		g = n
		h = G
		i = F
		j = c
		k = 2
		goto a
	}
	q = cD
	goto C
D:
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	R = cG
	goto E
F:
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	S = E
	ao = R
aB:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto aC
	}
	a1 = 0
aD:
	if base.B2i32(cP == 0)|base.B2i32(a1 == 0) != 0 {
		goto aE
	}
	a2 = S
aF:
	cZ = m.G1
	if cZ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = m.G1
	if c9 == 1 {
		f = R
		g = n
		h = G
		i = q
		j = c
		k = 3
		goto a
	}
	o = a4
	goto G
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	S = cN
	ao = cO
	goto aB
aH:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ao
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a4 = 0
	goto e
aC:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a1 = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	cX = Fn6053(m, S, ao, 2)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aH
	}
	a2 = cX
	goto aF
aG:
	a4 = a2
	goto e
H:
	H = G
	goto I
J:
	if H != 0 {
		ab = o
		ac = n
		ad = H
		O = q
		ae = c
		goto c
	}
	if o&3 != 0 {
		ab = o
		ac = n
		ad = H
		O = q
		ae = c
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = base.B2i32(a5&31 != 5)
	if a5&31 != 5 {
		ab = o
		ac = n
		ad = a6
		O = q
		ae = c
		goto c
	}
	ap = a6
	goto K
L:
	m.StepsLeft = b - 1
	dd = Fn2883(m, n, q, o)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		f = o
		g = n
		h = ap
		i = q
		j = c
		k = 4
		goto a
	}
	a7 = dd
	goto M
N:
	a8 = 0
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+8)))
	m.StepsLeft = b - 1
	di = Fn6142(m, dh)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, _consts[11]))
	dk = *(*int32)(unsafe.Add(a, _consts[12]))
	T = base.B2i32(base.B2i32(di != a8) == 0)
	I = a8
	t = dk
	J = dj
	goto O
P:
	if T != 0 {
		bm = T
		L = J
		goto T
	}
	U = e + 4
	goto Q
R:
	a9 = 0
	dn = m.G1
	if dn == 2 {
		goto aI
	}
	aq = t
	V = J
	K = 534
	ar = E
	as = 1
	ba = a9
aJ:
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	at = a9
aL:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
	W = aq
	au = as
	X = ba
aN:
	dH = m.G1
	if W != 0 {
		goto aO
	}
	bc = 1
aP:
	av = 0
	dI = m.G1
	if base.B2i32(dI == av)|base.B2i32(at == av) != 0 {
		goto aQ
	}
	bd = av
aR:
	if bd != 0 {
		goto aS
	}
	aw = au
aT:
	dL = m.G1
	if dL == 0 {
		goto aU
	}
	ax = W
	ay = V
aV:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
	bg = K
aX:
	dQ = m.G1
	if dQ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		f = U
		g = I
		h = t
		i = J
		j = c
		k = 5
		goto a
	}
	az = bl
	goto S
aI:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	du = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aq = ds
	V = dt
	K = du
	ar = dv
	as = dw
	ba = dx
	goto aJ
g:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bk
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = X
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	bl = 0
	goto f
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	at = dE
	goto aL
aM:
	dG = m.G0
	u = dG - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aq
	bb = 0
	W = base.B2i32(K == bb)
	au = bb
	X = u
	goto aN
aO:
	bc = dH
	goto aP
aQ:
	bd = bc
	goto aR
aS:
	be = 0
	m.StepsLeft = b - 1
	dJ = Fn4356(m, K, ar, be, -1)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bh = W
		bi = V
		bj = au
		bk = be
		goto g
	}
	aw = dJ
	goto aT
aU:
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = X + 12
	ay = dM
	goto aV
aW:
	m.StepsLeft = b - 1
	dO = Fn6306(m, 3737, ax, aw, ay)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dP = m.G1
	if dP == bf {
		bh = ax
		bi = ay
		bj = aw
		bk = bf
		goto g
	}
	bg = dO
	goto aX
aY:
	m.G0 = X + 32
	bl = bg
	goto f
U:
	Y = bm
	goto V
W:
	aA = 0
	d4 = m.G1
	if d4 == 2 {
		goto aZ
	}
	Z = t
	aB = L
	aC = 3
	aD = Y
	aE = 1
	bn = aA
	bo = aA
a0:
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	bp = aA
a2:
	en = m.G1
	if en == 0 {
		goto a3
	}
	aF = aE
	aG = bn
	aH = bo
a4:
	eq = m.G1
	bs = 0
	if base.B2i32(eq == bs)|base.B2i32(bp == bs) != 0 {
		goto a5
	}
	bt = Z
a6:
	et = m.G1
	if et == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eD = m.G1
	if eD == 1 {
		f = Y
		g = I
		h = t
		i = L
		j = c
		k = 6
		goto a
	}
	aa = bu
	goto X
aZ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 28
	d8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+24))
	Z = d9
	aB = ea
	aC = eb
	aD = ec
	aE = ed
	bn = ef
	bo = ee
	goto a0
a8:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aG
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 28
	bu = 0
	goto h
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bp = em
	goto a2
a3:
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	eo = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	if aE != 0 {
		goto a9
	}
	br = 1
ba:
	aF = br
	aG = ep
	aH = bq
	goto a4
a9:
	br = 4
	goto ba
a5:
	m.StepsLeft = b - 1
	er = Fn6293(m, aH, Z, aB, aC, aD, aF, aG)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		goto a8
	}
	bt = er
	goto a6
a7:
	bu = bt
	goto h
Y:
	bv = 7
	m.StepsLeft = b - 1
	eF = Fn4067(m, aa, bv, 16780132, 16778588)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		f = aa
		g = I
		h = t
		i = L
		j = c
		k = bv
		goto a
	}
	p = eF
	goto Z
aa:
	bw = 0
	A = p + 8
	goto ab
ad:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if by&8192 == 0 {
		goto bb
	}
	if uint32(int32(uint32(by)>>15)&127) <= uint32(r) {
		af = p
		goto b
	}
	bz = A
bc:
	bA = *(*int32)(unsafe.Add(a, uint32(B+bz)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	aI = bA
	goto ae
bb:
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if eJ <= r {
		af = p
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bz = eK
	goto bc
af:
	bB = 1
	m.StepsLeft = b - 1
	eM = Fn6295(m, E, 43, bB, e)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == bB {
		f = r
		g = B
		h = aI
		i = p
		j = A
		k = 8
		goto a
	}
	N = eM
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1398(m, p, r, N)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = r
		g = B
		h = N
		i = p
		j = A
		k = 9
		goto a
	}
	goto ai
aj:
	r = r + 1
	B = B + 4
	bx = N
	goto ac
ak:
	eS = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = eS
	goto al
am:
	m.StepsLeft = b - 1
	Fn2311(m, aJ, 16835791, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = aJ
		g = ac
		h = ad
		i = O
		j = ae
		k = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.G0 = e + 16
	m.StepsLeft = b
	return af
}
func Fn861(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, bq, b int32
	var n, aC, aD, aE, aF, o, g, br, bs, bt, bu, bv, bw, bx, v, by int32
	var bz, aG, aa, p, bA, aH, ab, D, ac, bB, aI, w, bC, bD, ad, E int32
	var t, aJ, x, bE, bF, F, aK, aL, bG, bH, ae, af, aM, aN, aO, bI int32
	var aP, bJ, y, e, bK, aQ, bL, aR, aS, G, bM, H, bN, bO, ag, bP int32
	var bQ, bR, ah, ai, aj, ak, bS, h, I, al, z, u, am, bT, aT, aU int32
	var bU, bV, bW, bX, bY, J, bZ, b0, b1, b2, K, an, ao, aV, b3, b4 int32
	var b5, b6, b7, b8, b9, aW, ca, cb, ap, cc, aX, cd, ce, aY, cf, cg int32
	var ch, ci, cj, ck, cl, L, cm, cn, co, aZ, cp, aq, cq, cr, cs, N int32
	var A, B, ct, ar, cu, cv, a0, cw, cx, cy, a1, a2, q, r, s, d int32
	var i, j, cz, a3, a4, cA, cB, cC, a5, cD, cE, a6, as, at, au, cF int32
	var C, O, P, av, cG, a7, cH, cI, cJ, cK, cL, Q, cM, cN, cO, cP int32
	var R, aw, ax, a8, cQ, cR, cS, cT, cU, cV, cW, a9, cX, cY, ay, cZ int32
	var ba, c0, c1, bb, c2, c3, c4, c5, c6, c7, c8, S, c9, da, db, bc int32
	var dc, az, dd, de, df, aA, aB, dg, bd, dh, di, dj, dk, dl, dm, T int32
	var U, V, W, X, Y, Z, dn, do, dp, dq, dr, ds, k, dt, du, dv int32
	_ = dh
	l = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	b = l0
	n = l1
	aC = l
	aD = l
	aE = l
	aF = l
	o = l
	g = l
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	v = l
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	aa = aC
	p = aF
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	ab = aa
	D = aD
	ac = aE
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	h = n
	I = ab
	al = D
	z = ac
	u = o
	am = g
r:
	bT = m.G1
	aT = 0
	if base.B2i32(bT == aT)|base.B2i32(v == aT) != 0 {
		goto s
	}
	aq = I
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
	N = aq
	A = al
	B = am
v:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	a0 = N
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	a2 = a0
z:
	q = h
	r = a2
	s = A
	d = z
	i = u
	j = B
a:
	cz = m.G1
	if cz == 0 {
		goto A
	}
	C = q
	O = r
	P = s
	av = d
B:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(v == 2) != 0 {
		goto C
	}
	az = av
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	aA = O
	aB = az
F:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(v == 3) != 0 {
		goto G
	}
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
b:
	dm = m.G1
	if dm == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bj
	n = bq
	aC = bk
	aD = bl
	aE = bm
	aF = bn
	o = bo
	g = bp
	goto j
c:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = Z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Y
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 32
	m.StepsLeft = c
	return
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	v = bx
	goto l
m:
	bz = m.G0
	aG = bz - 32
	m.G0 = aG
	aa = base.B2i32(n == 0)
	p = aG
	goto n
o:
	if aa != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = aH
	D = base.B2i32(aH&32512 == 20224)
	ac = 0
	goto p
q:
	if D != 0 {
		goto L
	}
	ad = n
	E = ab
	t = ac
M:
	aJ = base.B2i32(E&32512 != 19456)
	if E&32512 != 19456 {
		goto N
	}
	x = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	bE = base.B2i32(x == 0)
	if x == 0 {
		q = x
		r = bE
		s = aJ
		d = t
		i = o
		j = g
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	F = x
	aK = bF
O:
	if aK&32512 != 19712 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)+28))
	y = aJ
	e = bH
d:
	bK = base.B2i32(e == 0)
	if e == 0 {
		q = bK
		r = e
		s = y
		d = t
		i = o
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = base.B2i32(aQ&32512 != 11520)
	if aQ&32512 != 11520 {
		q = bL
		r = e
		s = y
		d = t
		i = o
		j = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aR != 0 {
		q = aR
		r = e
		s = y
		d = t
		i = o
		j = g
		goto a
	}
	aS = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G != bM {
		goto Q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = base.B2i32(H != G)
	if H != G {
		ah = aS
		ai = bN
		aj = 0
		ak = H
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + bP
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag + bR
	ah = bQ
	ai = ag
	aj = bO
	ak = H
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	h = ah
	I = bS
	al = ai
	z = t
	u = aj
	am = ak
	goto r
L:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+28))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = base.B2i32(w == 0)
	if w == 0 {
		q = w
		r = bC
		s = D
		d = aI
		i = o
		j = g
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = w
	E = bD
	t = aI
	goto M
R:
	ae = F
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	aM = 0
	aN = base.B2i32(af == aM)
	if aN == aM {
		goto T
	}
	aP = aN
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	y = aP
	e = bJ
	goto d
N:
	F = ad
	aK = E
	goto O
P:
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	bG = base.B2i32(aL&32512 != 11008)
	if aL&32512 != 11008 {
		y = bG
		e = 0
		goto d
	}
	goto R
T:
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	bI = base.B2i32(aO&32512 == 11008)
	if aO&32512 == 11008 {
		ae = af
		goto S
	}
	aP = bI
	goto U
Q:
	ah = aS
	ai = G
	aj = 0
	ak = g
	goto e
s:
	aU = 0
	bU = m.G1
	if bU == 2 {
		goto V
	}
	K = 16787396
	an = 37
	ao = I
	aV = aU
W:
	b3 = m.G1
	if b3 == 2 {
		goto X
	}
	aW = aU
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	ap = aV
aa:
	cc = m.G1
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(aW == aX) != 0 {
		goto ab
	}
	aY = K
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cp = m.G1
	if cp == 1 {
		T = h
		U = I
		V = al
		W = z
		X = u
		Y = am
		Z = 0
		goto c
	}
	aq = aZ
	goto t
V:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bZ
	an = b0
	ao = b1
	aV = b2
	goto W
ae:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aZ = 0
	goto f
X:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aW = b9
	goto Y
Z:
	cb = *(*int32)(unsafe.Add(a, _consts[14]))
	ap = cb
	goto aa
ab:
	m.StepsLeft = c - 1
	cd = Fn5236(m, ap, K, an, ao)
	a = m.M
	c = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ae
	}
	aY = cd
	goto ac
ad:
	aZ = aY
	goto f
u:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aq
	cs = *(*int32)(unsafe.Add(a, _consts[15]))
	N = cs
	A = cr
	B = p + 16
	goto v
w:
	ar = 1
	m.StepsLeft = c - 1
	cu = Fn6295(m, A, N, ar, B)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == ar {
		T = h
		U = N
		V = A
		W = z
		X = u
		Y = B
		Z = ar
		goto c
	}
	a0 = cu
	goto x
y:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+208)))
	cy = cx | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(cy)
	a1 = base.B2i32(h == 0)
	if h == 0 {
		q = h
		r = a1
		s = A
		d = z
		i = u
		j = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	a2 = a1
	goto z
A:
	if d == 0 {
		goto b
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a4 != cA {
		goto af
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cB != a4 {
		as = a3
		at = 0
		au = d
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6 + a5
	as = cE
	at = cC
	au = a6
g:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = as
	O = cF
	P = at
	av = au
	goto B
af:
	as = a3
	at = 0
	au = d
	goto g
C:
	a7 = 0
	cH = m.G1
	if cH == 2 {
		goto ag
	}
	R = 16787360
	aw = 35
	ax = O
	a8 = a7
ah:
	cQ = m.G1
	if cQ == 2 {
		goto ai
	}
	a9 = a7
aj:
	cX = m.G1
	if cX == 0 {
		goto ak
	}
	ay = a8
al:
	cZ = m.G1
	ba = 0
	if base.B2i32(cZ == ba)|base.B2i32(a9 == ba) != 0 {
		goto am
	}
	bb = R
an:
	c2 = m.G1
	if c2 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dc = m.G1
	if dc == 1 {
		T = C
		U = O
		V = P
		W = av
		X = i
		Y = j
		Z = 2
		goto c
	}
	az = bc
	goto D
ag:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cM
	aw = cN
	ax = cO
	a8 = cP
	goto ah
ap:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ay
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	bc = 0
	goto h
ai:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a9 = cW
	goto aj
ak:
	cY = *(*int32)(unsafe.Add(a, _consts[14]))
	ay = cY
	goto al
am:
	m.StepsLeft = c - 1
	c0 = Fn5236(m, ay, R, aw, ax)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto ap
	}
	bb = c0
	goto an
ao:
	bc = bb
	goto h
E:
	de = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	df = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = de
	aB = df
	goto F
G:
	bd = 1
	m.StepsLeft = c - 1
	dh = Fn6295(m, aA, aB, bd, p)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == bd {
		T = C
		U = aA
		V = P
		W = aB
		X = i
		Y = j
		Z = 3
		goto c
	}
	goto H
I:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+208)))
	dl = dk | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(dl)
	if C == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	goto b
J:
	m.G0 = p + 32
	goto K
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, co, cp, cq, cr, cs, g, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, e, c, d, br, bs, bt, bu, aN, i, j, cD, cE, cF, cG, cH int32
	var cI, cJ, k, cK, cL, bv, aO, l, f, cM, bw, L, ao, cN, s, ap int32
	var cO, bx, cP, cQ, U, N, O, cR, by, cS, bz, cT, cU, aP, cV, aQ int32
	var cW, cX, bA, cY, t, cZ, c0, c1, n, c2, P, c3, bB, bC, bD, bE int32
	var aq, G, H, c4, c5, bF, c6, bG, V, aR, c7, aS, c8, c9, da, db int32
	var dc, W, dd, de, df, dg, dh, X, ar, Y, bH, aT, di, dj, dk, dl int32
	var dm, dn, do, as, dp, dq, aU, Z, dr, bI, ds, dt, at, du, dv, dw int32
	var au, av, dx, bJ, aV, dy, dz, bK, dA, aa, dB, aW, dC, dD, bL, dE int32
	var dF, dG, dH, dI, aX, aY, aZ, a0, dJ, dK, dL, dM, dN, dO, ab, dP int32
	var dQ, dR, dS, dT, bM, a1, I, dU, bN, bO, dV, dW, aw, dX, bP, a2 int32
	var dY, dZ, d0, d1, d2, ac, d3, d4, d5, d6, a3, Q, R, bQ, d7, d8 int32
	var d9, ea, eb, ec, ed, ad, ee, ef, bR, J, bS, eg, bT, bU, eh, ei int32
	var ax, ej, bV, ek, el, ae, em, en, eo, af, ay, ep, eq, bW, er, ag int32
	var es, a4, a5, a6, et, eu, ev, bX, bY, bZ, ew, ex, ey, az, aA, aB int32
	var aC, ez, eA, eB, eC, eD, eE, ah, eF, eG, eH, b0, eI, a7, eJ, a8 int32
	var eK, b1, b2, b3, b4, eL, b5, a9, aD, eM, b6, b7, ba, eN, aE, bb int32
	var eO, b8, bc, eP, eQ, eR, eS, eT, ai, eU, eV, eW, eX, bd, S, T int32
	var b9, eY, eZ, e0, e1, e2, e3, e4, aj, e5, e6, ca, K, cb, e7, cc int32
	var cd, e8, e9, aF, fa, ce, fb, fc, ak, fd, fe, ff, al, aG, fg, fh int32
	var cf, fi, am, fj, be, bf, bg, fk, fl, fm, cg, ch, ci, fn, fo, fp int32
	var aH, aI, aJ, aK, fq, fr, fs, ft, fu, fv, an, fw, fx, fy, cj, fz int32
	var bh, fA, bi, bj, fB, bk, fC, o, p, u, v, q, w, fD, fE, fF int32
	var aL, fG, fH, fI, fJ, bl, bm, bn, bo, fK, fL, fM, fN, fO, aM, fP int32
	var x, y, z, A, B, C, D, E, F, fQ, fR, fS, fT, fU, fV, h int32
	var fW, fX, fY int32
	var fZ, ck, cl, bp, f0, cm, cn, bq int64
	_, _ = dE, fL
	r = 0
	co = m.G1
	if co == 2 {
		goto m
	}
	e = l0
	c = l1
	d = l2
	br = r
	bs = r
	bt = r
	bu = r
	aN = r
	i = r
	j = r
n:
	cD = m.G1
	if cD == 2 {
		goto o
	}
	k = r
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	aO = br
	l = bt
	f = bu
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	L = aO
	ao = bs
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	U = L
	N = ao
	O = aN
v:
	cR = m.G1
	if U != 0 {
		goto w
	}
	by = 1
x:
	if by != 0 {
		goto y
	}
	aQ = U
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	t = aQ
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	n = N
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	bD = t
	bE = O
F:
	aq = bD
	G = n
	H = bE
e:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	V = aq
	aR = f
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
J:
	dT = m.G1
	if dT == 0 {
		goto K
	}
	a1 = e
	I = aR
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	aw = a1
N:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	a7 = aw
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
R:
	a8 = a7
h:
	eK = m.G1
	if eK == 0 {
		goto S
	}
	b3 = a8
T:
	b4 = b3
U:
	eL = m.G1
	if eL == 0 {
		goto V
	}
	a9 = b4
	aD = c
W:
	eM = m.G1
	if eM == 0 {
		goto X
	}
	aE = a9
	bb = I
Y:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(k == 5) != 0 {
		goto Z
	}
	bh = aE
aa:
	fA = m.G1
	if fA == 0 {
		goto ab
	}
ac:
	bi = bh
	bj = bb
i:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	o = bi
	p = aD
	u = V
	v = G
	q = bj
	w = H
b:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(k == 6) != 0 {
		goto ae
	}
	aL = u
af:
	fG = m.G1
	if fG == 0 {
		goto ag
	}
	bl = v
	bm = w
	bn = i
	bo = j
ah:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(k == 7) != 0 {
		goto ai
	}
aj:
	fN = m.G1
	if fN == 0 {
		goto ak
	}
al:
	aM = q
f:
	fP = m.G1
	if fP == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 40
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ct
	c = cC
	d = cu
	br = cv
	bs = cw
	bt = cx
	bu = cy
	aN = cz
	i = cA
	j = cB
	goto n
a:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = F
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 40
	m.StepsLeft = b
	return 0
o:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	k = cJ
	goto p
q:
	cL = m.G0
	bv = cL - 16
	m.G0 = bv
	aO = base.B2i32(d == 0)
	l = bv
	f = 1
	goto r
s:
	if aO != 0 {
		aM = f
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = bw
	ao = base.B2i32(bw == 0)
	goto t
u:
	if ao != 0 {
		aq = L
		G = ao
		H = aN
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = base.B2i32(s == 0)
	if s == 0 {
		aq = L
		G = s
		H = ap
		goto e
	}
	cO = base.B2i32(L == s)
	if L == s {
		o = e
		p = c
		u = cO
		v = s
		q = f
		w = ap
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cP = base.B2i32(bx == 0)
	if bx == 0 {
		o = e
		p = c
		u = cP
		v = s
		q = f
		w = ap
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = cQ
	N = s
	O = ap
	goto v
w:
	by = cR
	goto x
y:
	cS = m.G1
	bz = 0
	if base.B2i32(cS == bz)|base.B2i32(k == bz) != 0 {
		goto an
	}
	aP = U
ao:
	cV = m.G1
	if cV == 0 {
		o = e
		p = c
		u = aP
		v = N
		q = f
		w = O
		goto b
	}
	aQ = aP
	goto z
an:
	m.StepsLeft = b - 1
	cT = Fn879(m, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		x = e
		y = c
		z = U
		A = N
		B = f
		C = O
		D = i
		E = j
		F = 0
		goto a
	}
	aP = cT
	goto ao
A:
	m.StepsLeft = b - 1
	cX = Fn879(m, c)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cY = m.G1
	if cY == bA {
		x = e
		y = c
		z = aQ
		A = N
		B = f
		C = O
		D = i
		E = j
		F = bA
		goto a
	}
	t = cX
	goto B
C:
	m.StepsLeft = b - 1
	c0 = Fn879(m, d)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = e
		y = c
		z = t
		A = N
		B = f
		C = O
		D = i
		E = j
		F = 2
		goto a
	}
	n = c0
	goto D
E:
	P = base.B2i32(t == n)
	if P == 0 {
		goto ap
	}
	bC = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		u = bC
		v = n
		q = f
		w = P
		goto b
	}
	bD = bC
	bE = P
	goto F
ap:
	c3 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		u = c3
		v = n
		q = f
		w = P
		goto b
	}
	bB = base.B2i32(n != 1)
	if n != 1 {
		aq = bB
		G = n
		H = P
		goto e
	}
	o = e
	p = c
	u = bB
	v = n
	q = f
	w = P
	goto b
G:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	V = bG
	aR = bF
	goto H
I:
	aS = 0
	c8 = m.G1
	if c8 == 2 {
		goto aq
	}
	X = e
	ar = 16918981
	Y = l
	bH = aS
	aT = aS
ar:
	di = m.G1
	if di == 2 {
		goto as
	}
	as = aS
at:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	Z = bH
av:
	dr = m.G1
	bI = 0
	if base.B2i32(dr == bI)|base.B2i32(as == bI) != 0 {
		goto aw
	}
	at = ar
ax:
	du = m.G1
	if du == 0 {
		goto ay
	}
	au = Y
	av = aT
az:
	dx = m.G1
	if au != 0 {
		goto aA
	}
	bJ = 1
aB:
	if bJ != 0 {
		goto aC
	}
	aW = au
aD:
	dC = m.G1
	if dC == 0 {
		goto aE
	}
aF:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(as == 2) != 0 {
		goto aG
	}
aH:
	dG = m.G1
	if dG == 0 {
		goto aI
	}
j:
	dS = m.G1
	if dS == 1 {
		x = e
		y = c
		z = V
		A = G
		B = aR
		C = H
		D = i
		E = j
		F = 3
		goto a
	}
	goto J
aq:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 20
	dc = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	de = *(*int32)(unsafe.Add(a, uint32(W)+8))
	df = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(W)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = dd
	ar = dh
	Y = de
	bH = df
	aT = dg
	goto ar
g:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = a0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = aZ
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	goto j
as:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	as = do
	goto at
au:
	dq = m.G0
	aU = dq - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = Y
	Z = aU
	goto av
aw:
	m.StepsLeft = b - 1
	ds = Fn5169(m, ar, Y)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aX = ar
		aY = Y
		aZ = aT
		a0 = 0
		goto g
	}
	at = ds
	goto ax
ay:
	dv = *(*int32)(unsafe.Add(a, uint32(X)+212))
	dw = *(*int32)(unsafe.Add(a, _consts[16]))
	au = dw
	av = dv
	goto az
aA:
	bJ = dx
	goto aB
aC:
	aV = au
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(as == 1) != 0 {
		goto aK
	}
	aa = aV
aL:
	dB = m.G1
	if dB == 0 {
		goto aM
	}
aN:
	aW = aa
	goto aD
aK:
	m.StepsLeft = b - 1
	dz = Fn5582(m, 16810645, 13)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dA = m.G1
	if dA == bK {
		aX = at
		aY = aV
		aZ = av
		a0 = bK
		goto g
	}
	aa = dz
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[16])) = aa
	if aa == 0 {
		aV = aa
		goto aJ
	}
	goto aN
aE:
	*(*int32)(unsafe.Add(a, uint32(Z))) = at
	goto aF
aG:
	bL = 1
	m.StepsLeft = b - 1
	dE = Fn6295(m, av, aW, bL, Z)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == bL {
		aX = at
		aY = aW
		aZ = av
		a0 = 2
		goto g
	}
	goto aH
aI:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(X)+208)))
	dI = dH | 512
	*(*uint16)(unsafe.Add(a, uint32(X)+208)) = uint16(dI)
	m.G0 = Z + 16
	goto j
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = base.B2i32(bM <= 0)
	I = bM
	goto L
M:
	if a1 == 0 {
		goto aO
	}
	dV = base.B2i32(0 <= I)
	if 0 <= I {
		b4 = dV
		goto U
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = dW
	goto N
aO:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = base.B2i32(bN == 1)
	if bN == 1 {
		a8 = bO
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	a8 = bO
	goto h
O:
	bP = 1
	a2 = 0
	dY = m.G1
	if dY == 2 {
		goto aP
	}
	a3 = aw
	Q = bP
	R = bP
	bQ = a2
	ck = 0
aQ:
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	ad = a2
aS:
	ee = m.G1
	if ee == 0 {
		goto aT
	}
	J = bQ
	bS = a2
	bp = ck
aU:
	eg = m.G1
	if eg == 0 {
		goto aV
	}
	ax = a3
aW:
	ej = m.G1
	bV = 0
	if base.B2i32(ej == bV)|base.B2i32(ad == bV) != 0 {
		goto aX
	}
aY:
	el = m.G1
	if el == 0 {
		goto aZ
	}
	ae = ax
a0:
	em = m.G1
	if em == 0 {
		goto a1
	}
	af = Q
	ay = R
a2:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(ad == 1) != 0 {
		goto a3
	}
	ag = ay
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	a4 = ae
	a5 = af
	a6 = ag
a6:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(ad == 2) != 0 {
		goto a7
	}
a8:
	ev = m.G1
	if ev == 0 {
		goto a9
	}
	bX = a4
	bY = a5
	bZ = a6
ba:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(ad == 3) != 0 {
		goto bb
	}
bc:
	ey = m.G1
	if ey == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		x = aw
		y = c
		z = V
		A = G
		B = I
		C = H
		D = i
		E = j
		F = 4
		goto a
	}
	a7 = b0
	goto P
aP:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 24
	d2 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fZ = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a3 = d3
	Q = d6
	R = d4
	bQ = d5
	ck = fZ
	goto aQ
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aC
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = J
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = bp
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	b0 = 0
	goto k
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ad = ed
	goto aS
aT:
	ef = m.G0
	bR = ef - 16
	m.G0 = bR
	cl = base.I64_extend_i32_u(Q) * base.I64_extend_i32_u(R)
	J = bR
	bS = base.B2i32(int64(uint64(cl)>>32) == 0)
	bp = cl
	goto aU
aV:
	if bS != 0 {
		ae = a3
		goto a0
	}
	bT = *(*int32)(unsafe.Add(a, _consts[17]))
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	if bU != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	ax = bT
	goto aW
be:
	eh = *(*int32)(unsafe.Add(a, uint32(bU+552)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+12))))
	if ei&32 != 0 {
		a4 = bT
		a5 = Q
		a6 = R
		goto a6
	}
	goto bf
aX:
	m.StepsLeft = b - 1
	Fn2655(m, ax, 16782428, J)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		az = ax
		aA = Q
		aB = R
		aC = 0
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	en = *(*int32)(unsafe.Add(a, _consts[18]))
	eo = *(*int32)(unsafe.Add(a, uint32(en+552)))
	af = eo
	ay = base.I32_wrap_i64(bp)
	goto a2
a3:
	m.StepsLeft = b - 1
	eq = Fn2695(m, af, ae, ay)
	a = m.M
	b = m.StepsLeft
	bW = 1
	er = m.G1
	if er == bW {
		az = ae
		aA = af
		aB = ay
		aC = bW
		goto c
	}
	ag = eq
	goto a4
a5:
	if ag == 0 {
		bX = ae
		bY = af
		bZ = ag
		goto ba
	}
	m.G0 = J + 16
	b0 = ag
	goto k
a7:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		az = a4
		aA = a5
		aB = a6
		aC = 2
		goto c
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		az = bX
		aA = bY
		aB = bZ
		aC = 3
		goto c
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	goto R
S:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b1)
	b3 = b2
	goto T
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = base.B2i32(b5 <= 0)
	aD = b5
	goto W
X:
	if a9 == 0 {
		goto bg
	}
	ba = 0
	if ba <= aD {
		aM = ba
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = eN
	bb = ba
	goto Y
bg:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = base.B2i32(b6 == 1)
	if b6 == 1 {
		bi = b7
		bj = I
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bi = b7
	bj = I
	goto i
Z:
	b8 = 1
	bc = 0
	eP = m.G1
	if eP == 2 {
		goto bh
	}
	bd = aE
	S = b8
	T = b8
	b9 = bc
	cm = 0
bi:
	eY = m.G1
	if eY == 2 {
		goto bj
	}
	aj = bc
bk:
	e5 = m.G1
	if e5 == 0 {
		goto bl
	}
	K = b9
	cb = bc
	bq = cm
bm:
	e7 = m.G1
	if e7 == 0 {
		goto bn
	}
	aF = bd
bo:
	fa = m.G1
	ce = 0
	if base.B2i32(fa == ce)|base.B2i32(aj == ce) != 0 {
		goto bp
	}
bq:
	fc = m.G1
	if fc == 0 {
		goto br
	}
	ak = aF
bs:
	fd = m.G1
	if fd == 0 {
		goto bt
	}
	al = S
	aG = T
bu:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aj == 1) != 0 {
		goto bv
	}
	am = aG
bw:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
	be = ak
	bf = al
	bg = am
by:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aj == 2) != 0 {
		goto bz
	}
bA:
	fm = m.G1
	if fm == 0 {
		goto bB
	}
	cg = be
	ch = bf
	ci = bg
bC:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aj == 3) != 0 {
		goto bD
	}
bE:
	fp = m.G1
	if fp == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fz = m.G1
	if fz == 1 {
		x = aE
		y = aD
		z = V
		A = G
		B = bb
		C = H
		D = i
		E = j
		F = 5
		goto a
	}
	bh = cj
	goto aa
bh:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 24
	eT = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)))
	eV = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	f0 = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bd = eU
	S = eX
	T = eV
	b9 = eW
	cm = f0
	goto bi
d:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = aK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aH
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = K
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = bq
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 24
	cj = 0
	goto l
bj:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	aj = e4
	goto bk
bl:
	e6 = m.G0
	ca = e6 - 16
	m.G0 = ca
	cn = base.I64_extend_i32_u(S) * base.I64_extend_i32_u(T)
	K = ca
	cb = base.B2i32(int64(uint64(cn)>>32) == 0)
	bq = cn
	goto bm
bn:
	if cb != 0 {
		ak = bd
		goto bs
	}
	cc = *(*int32)(unsafe.Add(a, _consts[17]))
	cd = *(*int32)(unsafe.Add(a, _consts[18]))
	if cd != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(K))) = S
	aF = cc
	goto bo
bG:
	e8 = *(*int32)(unsafe.Add(a, uint32(cd+552)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+12))))
	if e9&32 != 0 {
		be = cc
		bf = S
		bg = T
		goto by
	}
	goto bH
bp:
	m.StepsLeft = b - 1
	Fn2655(m, aF, 16782428, K)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		aH = aF
		aI = S
		aJ = T
		aK = 0
		goto d
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	fe = *(*int32)(unsafe.Add(a, _consts[18]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+552)))
	al = ff
	aG = base.I32_wrap_i64(bq)
	goto bu
bv:
	m.StepsLeft = b - 1
	fh = Fn2695(m, al, ak, aG)
	a = m.M
	b = m.StepsLeft
	cf = 1
	fi = m.G1
	if fi == cf {
		aH = ak
		aI = al
		aJ = aG
		aK = cf
		goto d
	}
	am = fh
	goto bw
bx:
	if am == 0 {
		cg = ak
		ch = al
		ci = am
		goto bC
	}
	m.G0 = K + 16
	cj = am
	goto l
bz:
	m.StepsLeft = b - 1
	Fn2656(m)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		aH = be
		aI = bf
		aJ = bg
		aK = 2
		goto d
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.StepsLeft = b - 1
	Fn2653(m)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		aH = cg
		aI = ch
		aJ = ci
		aK = 3
		goto d
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	goto ac
ad:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(bk)
	aM = bk
	goto f
ae:
	m.StepsLeft = b - 1
	fE = Fn879(m, d)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		x = o
		y = p
		z = u
		A = v
		B = q
		C = w
		D = i
		E = j
		F = 6
		goto a
	}
	aL = fE
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aL
	fH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = fJ
	bm = fH
	bn = fI
	bo = l + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	fL = Fn880(m, o, p, bl, bm, bn, aL, bo)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		x = o
		y = p
		z = aL
		A = bl
		B = q
		C = bm
		D = bn
		E = bo
		F = 7
		goto a
	}
	goto aj
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	goto al
am:
	m.G0 = l + 16
	m.StepsLeft = b
	return aM
}
func Fn913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bN, bO, bP, bQ, bR, l, bS, bT, bU, bV, d, e, aH, aI, bW int32
	var bX, bY, bZ, b0, b1, b2, n, b3, b4, aJ, J, g, b5, b6, aK, aL int32
	var K, b7, f, aM, b8, aN, b9, ca, cb, cc, aO, aP, L, o, aQ, N int32
	var O, P, p, aR, q, r, aS, aT, cd, Q, ce, cf, cg, ch, ci, cj int32
	var aU, aV, R, s, aW, S, T, U, t, aX, u, v, w, ck, cl, cm int32
	var cn, co, cp, cq, cr, aY, aZ, V, x, a0, W, X, Y, y, a1, z int32
	var A, a2, Z, aa, ab, cs, ct, cu, cv, cw, ac, ad, a3, cx, cy, a4 int32
	var ae, a5, a6, a7, af, ag, ah, cz, cA, cB, cC, cD, ai, aj, a8, cE int32
	var cF, a9, ak, ba, bb, al, cG, cH, am, an, ao, cI, cJ, cK, cL, cM int32
	var ap, aq, bc, cN, cO, bd, ar, be, bf, cP, cQ, bg, as, at, au, cR int32
	var cS, cT, cU, cV, av, aw, bh, cW, cX, bi, ax, bj, bk, cY, cZ, c0 int32
	var bl, ay, c1, c2, c3, c4, c5, bm, c6, c7, bn, bo, c8, c9, da, db int32
	var dc, dd, de, bp, df, dg, bq, dh, br, B, h, di, dj, bs, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, bt, dt, du, dv, bu, dw, i, dx, az int32
	var dy, dz, dA, dB, dC, bv, dD, dE, bw, bx, dF, dG, dH, dI, dJ, dK int32
	var dL, by, dM, dN, bz, dO, bA, C, j, dP, dQ, bB, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, bC, d0, d1, d2, bD, bE, d3, D, d4, d5, d6 int32
	var d7, bF, bG, bH, d8, bI, bJ, aA, E, bK, aB, aC, aD, F, bL, G int32
	var H, bM, c, d9, aE, aF, aG, ea, eb, ec, ed, ee, ef, I, eg, eh int32
	var ei int32
	k = 0
	bN = m.G1
	if bN == 2 {
		goto i
	}
	d = l0
	e = l1
	aH = k
	aI = k
j:
	bW = m.G1
	if bW == 2 {
		goto k
	}
	n = k
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	J = aH
	g = aI
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	f = J
	aM = k
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
r:
	c0 = m.G1
	bl = 0
	if base.B2i32(c0 == bl)|base.B2i32(n == bl) != 0 {
		goto s
	}
	i = e
t:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	D = d
v:
	d4 = m.G1
	if d4 == 0 {
		goto w
	}
x:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(n == 2) != 0 {
		goto y
	}
z:
	d7 = m.G1
	if d7 == 0 {
		goto A
	}
	bF = D
	bG = i
	bH = f
B:
	d8 = m.G1
	if d8 == 0 {
		goto C
	}
	bM = bH
D:
	c = bM
a:
	d9 = m.G1
	if d9 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = bS
	e = bT
	aH = bU
	aI = bV
	goto j
b:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aG
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	m.StepsLeft = b
	return 0
k:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	n = b2
	goto l
m:
	b4 = m.G0
	aJ = b4 - 16
	m.G0 = aJ
	J = base.B2i32(d != e)
	g = aJ
	goto n
o:
	if J == 0 {
		goto F
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = 8
	aL = 127
	K = int32(uint32(b6)>>(uint(aK)%32)) & aL
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if K != int32(uint32(b7)>>(uint(aK)%32))&aL {
		goto G
	}
	f = K
	aM = K - 59
	goto p
F:
	c = 0
	goto a
G:
	c = -1
	goto a
q:
	switch aM {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	default:
	case 9:
		goto M
	case 42:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 52:
		goto Q
	}
	goto r
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = base.B2i32(cY != cZ)
	goto a
P:
	bg = 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if at != cR {
		c = bg
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if cS != cT {
		c = bg
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if at != 0 {
		goto R
	}
S:
	bk = 0
T:
	c = base.B2i32(bk != 0)
	goto a
O:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = base.B2i32(cP != cQ)
	goto a
M:
	al = 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cG != cH {
		c = al
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if an != cI {
		c = al
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if cJ != cK {
		c = al
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if an != 0 {
		goto U
	}
V:
	bf = 0
W:
	c = base.B2i32(bf != 0)
	goto a
N:
	a7 = 1
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ag != cz {
		c = a7
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if cA != cB {
		c = a7
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ag != 0 {
		goto X
	}
Y:
	bb = 0
Z:
	c = base.B2i32(bb != 0)
	goto a
L:
	a2 = 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aa != cs {
		c = a2
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ct != cu {
		c = a2
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aa != 0 {
		goto aa
	}
ab:
	a6 = 0
ac:
	c = base.B2i32(a6 != 0)
	goto a
K:
	w = 1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ck != cl {
		c = w
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cm != cn {
		c = w
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if co != cp {
		c = w
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cq != cr {
		c = w
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if x == 0 {
		z = V
		A = x
		goto c
	}
	if V != x {
		z = V
		A = x
		goto c
	}
	a0 = 1
	W = aY + a0
	X = aZ + a0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if y == 0 {
		z = Y
		A = y
		goto c
	}
	a1 = 1
	if Y == y {
		W = W + a1
		X = X + a1
		goto ad
	}
	z = Y
	A = y
c:
	c = base.B2i32(A-z != 0)
	goto a
J:
	Q = 1
	ce = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ce != cf {
		c = Q
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cg != ch {
		c = Q
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ci != cj {
		c = Q
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if s == 0 {
		u = R
		v = s
		goto d
	}
	if R != s {
		u = R
		v = s
		goto d
	}
	aW = 1
	S = aU + aW
	T = aV + aW
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		u = U
		v = t
		goto d
	}
	aX = 1
	if U == t {
		S = S + aX
		T = T + aX
		goto ae
	}
	u = U
	v = t
d:
	c = base.B2i32(v-u != 0)
	goto a
I:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cd = base.B2i32(aS == aT)
	if aS == aT {
		bF = d
		bG = e
		bH = cd
		goto B
	}
	c = 1
	goto a
H:
	aN = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b9 != ca {
		c = aN
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cb != cc {
		c = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if o == 0 {
		q = L
		r = o
		goto e
	}
	if L != o {
		q = L
		r = o
		goto e
	}
	aQ = 1
	N = aO + aQ
	O = aP + aQ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if p == 0 {
		q = P
		r = p
		goto e
	}
	aR = 1
	if P == p {
		N = N + aR
		O = O + aR
		goto af
	}
	q = P
	r = p
e:
	c = base.B2i32(r-q != 0)
	goto a
aa:
	ac = cv
	ad = cw
	a3 = aa
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a4 = cx - cy
	if a4 != 0 {
		a6 = a4
		goto ac
	}
	ae = 1
	a5 = a3 - ae
	if a5 != 0 {
		ac = ac + ae
		ad = ad + ae
		a3 = a5
		goto ag
	}
	goto ab
X:
	ai = cC
	aj = cD
	a8 = ag
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a9 = cE - cF
	if a9 != 0 {
		bb = a9
		goto Z
	}
	ak = 1
	ba = a8 - ak
	if ba != 0 {
		ai = ai + ak
		aj = aj + ak
		a8 = ba
		goto ah
	}
	goto Y
U:
	ap = cL
	aq = cM
	bc = an
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bd = cN - cO
	if bd != 0 {
		bf = bd
		goto W
	}
	ar = 1
	be = bc - ar
	if be != 0 {
		ap = ap + ar
		aq = aq + ar
		bc = be
		goto ai
	}
	goto V
R:
	av = cU
	aw = cV
	bh = at
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bi = cW - cX
	if bi != 0 {
		bk = bi
		goto T
	}
	ax = 1
	bj = bh - ax
	if bj != 0 {
		av = av + ax
		aw = aw + ax
		bh = bj
		goto aj
	}
	goto S
s:
	ay = 0
	c1 = m.G1
	if c1 == 2 {
		goto ak
	}
	bn = ay
	bo = ay
al:
	c8 = m.G1
	if c8 == 2 {
		goto am
	}
	bp = ay
an:
	df = m.G1
	if df == 0 {
		goto ao
	}
	B = bn
	h = bo
ap:
	di = m.G1
	if di == 0 {
		goto aq
	}
ar:
	dj = m.G1
	bs = 0
	if base.B2i32(dj == bs)|base.B2i32(bp == bs) != 0 {
		goto as
	}
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
av:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		aE = d
		aF = e
		aG = 0
		goto b
	}
	i = bu
	goto t
ak:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bn = c7
	bo = c6
	goto al
ax:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = h
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = B
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	bu = 0
	goto g
am:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bp = de
	goto an
ao:
	dg = m.G0
	bq = dg - 16
	m.G0 = bq
	if uint32(f) <= 111 {
		goto ay
	}
	br = 0
az:
	B = br
	h = bq
	goto ap
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[19])))
	br = dh
	goto az
aq:
	if B != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2330(m, 16874491, h)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto ax
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.G0 = h + 16
	bu = B
	goto g
u:
	az = 0
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	bw = az
	bx = az
aB:
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	by = az
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	C = bw
	j = bx
aF:
	dP = m.G1
	if dP == 0 {
		goto aG
	}
aH:
	dQ = m.G1
	bB = 0
	if base.B2i32(dQ == bB)|base.B2i32(by == bB) != 0 {
		goto aI
	}
aJ:
	dS = m.G1
	if dS == 0 {
		goto aK
	}
aL:
	dT = m.G1
	if dT == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = 1
	d3 = m.G1
	if d3 == bE {
		aE = d
		aF = i
		aG = bE
		goto b
	}
	D = bD
	goto v
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bv)))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = dE
	bx = dD
	goto aB
aN:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = j
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = C
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	bD = 0
	goto h
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	by = dL
	goto aD
aE:
	dN = m.G0
	bz = dN - 16
	m.G0 = bz
	if uint32(f) <= 111 {
		goto aO
	}
	bA = 0
aP:
	C = bA
	j = bz
	goto aF
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[19])))
	bA = dO
	goto aP
aG:
	if C != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2330(m, 16874491, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aN
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.G0 = j + 16
	bD = C
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	goto x
y:
	m.StepsLeft = b - 1
	Fn2330(m, 16807211, g)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aE = D
		aF = i
		aG = 2
		goto b
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bI = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if E == 0 {
		G = aA
		H = E
		goto f
	}
	if aA != E {
		G = aA
		H = E
		goto f
	}
	bK = 1
	aB = bI + bK
	aC = bJ + bK
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if F == 0 {
		G = aD
		H = F
		goto f
	}
	bL = 1
	if aD == F {
		aB = aB + bL
		aC = aC + bL
		goto aQ
	}
	G = aD
	H = F
f:
	bM = base.B2i32(H-G != 0)
	goto D
E:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
}
func Fn945(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, b, aG, aH, o, h, s, d, Z, aa, ab, ac, aI, E, u, p int32
	var aJ, F, ad, G, aK, aL, i, aM, aN, aO, aP, aQ, aR, aS, aT, j int32
	var v, H, I, ae, aU, aV, aW, af, ag, ah, aX, ai, aY, e, aZ, a0 int32
	var aj, ak, J, al, a1, a2, am, a3, a4, K, t, L, w, N, an, x int32
	var ao, y, O, P, ap, Q, aq, z, ar, R, S, as, T, at, A, a5 int32
	var a6, f, au, a7, k, q, B, U, C, r, a8, V, av, W, a9, ba int32
	var l, bb, bc, bd, be, bf, bg, bh, bi, n, D, X, Y, aw, bj, bk int32
	var bl, ax, ay, az, bm, aA, bn, g, bo, aB int32
	var aC, aD, bp, bq, br, bs, bt, bu, bv, aE, bw, bx, by, bz, bA, bB int64
	aF = m.G0
	b = aF - 80
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aH < 0 {
		goto d
	}
	o = l0 + 144
	h = l0 + 136
	s = l0 + 140
	d = l0 + 148
	Z = l0 + 112
	aa = b + 52
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == aI {
		goto j
	}
	e = ac
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e + 40
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bs
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aj = a0 - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ak
	if 0 <= ak {
		goto i
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	al = J - 24
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J-20)))
	if a2 == 0 {
		goto e
	}
	am = J - 12
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16779350
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16930128
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4
f:
	aB = 0
l:
	m.G0 = b + 80
	m.StepsLeft = c
	return aB
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != aJ {
		j = E
		v = p
		H = u
		goto g
	}
	if E != u {
		j = E
		v = p
		H = u
		goto g
	}
	F = 1
	ad = (u - p) << (uint(F) % 32)
	if uint32(ad) <= uint32(F) {
		goto n
	}
	G = ad
o:
	if p != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aL = Fn7300(m, G)
	a = m.M
	c = m.StepsLeft
	i = aL
q:
	if i == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i + (aM - aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + (aO - aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (aQ-aR)<<1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aS
	v = i
	H = aT
g:
	if j == H {
		goto s
	}
t:
	ai = 1
u:
	if ai == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aY
	goto k
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aK = Fn7303(m, p, G)
	a = m.M
	c = m.StepsLeft
	i = aK
	goto q
r:
	ai = 0
	goto u
s:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == I {
		goto v
	}
	ae = j - I
	if ae != 0 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	af = aV
	ag = aU
	ah = aW
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - af + ag
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	goto t
v:
	af = j
	ag = v
	ah = j
	goto y
w:
	base.MemoryCopy(m, v, I, ae)
	goto x
e:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	t = 1
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + t
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + t
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if K <= base.I32_extend8_s(x) {
		y = t
		goto a
	}
	if x&224 == 192 {
		y = 2
		goto a
	}
	if x&240 == 224 {
		y = 3
		goto a
	}
	if x&248 == 240 {
		goto z
	}
	ao = 0
A:
	y = ao
a:
	O = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + O
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + O
	P = an + y
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - O
	ap = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= ap {
		z = t
		goto b
	}
	Q = ap & 255
	if Q&224 == 192 {
		z = 2
		goto b
	}
	if Q&240 == 224 {
		z = 3
		goto b
	}
	if Q&248 == 240 {
		goto B
	}
	aq = 0
C:
	z = aq
b:
	ar = l0 + 112
	R = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + R
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + R
	S = P + z
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - R
	as = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= as {
		A = 1
		goto c
	}
	T = as & 255
	if T&224 == 192 {
		A = 2
		goto c
	}
	if T&240 == 224 {
		A = 3
		goto c
	}
	if T&248 == 240 {
		goto D
	}
	at = 0
E:
	A = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + S
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	bw = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bx
	f = l0 + 148
	au = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if au == a7 {
		goto F
	}
	g = au
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bB
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bo
	aB = 1
	goto l
z:
	ao = 4
	goto A
B:
	aq = 4
	goto C
D:
	at = 4
	goto E
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
F:
	k = l0 + 136
	q = l0 + 144
	B = l0 + 140
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != a8 {
		n = U
		D = r
		X = C
		goto h
	}
	if U != C {
		n = U
		D = r
		X = C
		goto h
	}
	V = 1
	av = (C - r) << (uint(V) % 32)
	if uint32(av) <= uint32(V) {
		goto I
	}
	W = av
J:
	if r != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	ba = Fn7300(m, W)
	a = m.M
	c = m.StepsLeft
	l = ba
L:
	if l == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l + (bb - bc)
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + (bd - be)
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l + (bf-bg)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bh
	D = l
	X = bi
h:
	if n == X {
		goto N
	}
O:
	aA = 1
P:
	if aA == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	g = bn
	goto G
I:
	W = V
	goto J
K:
	m.StepsLeft = c - 1
	a9 = Fn7303(m, r, W)
	a = m.M
	c = m.StepsLeft
	l = a9
	goto L
M:
	aA = 0
	goto P
N:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if n == Y {
		goto Q
	}
	aw = n - Y
	if aw != 0 {
		goto R
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = bk
	ay = bj
	az = bl
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = az - ax + ay
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	goto O
Q:
	ax = n
	ay = D
	az = n
	goto T
R:
	base.MemoryCopy(m, D, Y, aw)
	goto S
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a0, a1, a2, a3, a4, s, a5, a6, a7, a8, a9, ba, bb, bc, q int32
	var r, x, au, af, av, C, D, bd, be, bf, bg, bh, bi, bj, e, bk int32
	var aw, ax, ag, p, bl, ay, bm, bn, c, bo, E, bp, bq, br, bs, bt int32
	var F, y, f, bu, az, bv, bw, aA, bx, G, by, aB, v, d, bz, aC int32
	var bA, g, H, w, bB, bC, bD, I, bE, bF, aD, ah, bG, bH, bI, J int32
	var bJ, K, L, bK, bL, bM, aE, aF, N, bN, bO, O, bP, P, bQ, bR int32
	var bS, bT, bU, bV, aG, bW, bX, Q, ai, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, aH, aI, b6, b7, aJ, b8, b9, ca, cb, cc, cd, ce, aK, cf, cg int32
	var ch, aL, ci, z, cj, ck, cl, cm, cn, co, R, S, T, cp, cq, cr int32
	var aj, cs, aM, aN, aO, U, V, W, ct, cu, A, cv, aP, cw, cx, cy int32
	var cz, cA, ak, cB, cC, cD, X, al, aQ, cE, cF, cG, cH, cI, cJ, cK int32
	var aR, cL, cM, am, cN, aS, aT, cO, cP, aU, cQ, cR, cS, cT, cU, cV int32
	var cW, an, cX, cY, cZ, aV, c0, ao, c1, Y, c2, aW, ap, c3, c4, c5 int32
	var aX, aY, c6, aZ, Z, aq, ar, as, c7, c8, aa, c9, da, db, B, ab int32
	var ac, ad, ae, dc, at, dd, de, h, i, j, k, l, n, o, df, dg int32
	var dh, di, dj, dk, t, dl, dm, dn int32
	u = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	q = l0
	r = l1
	x = l2
	au = u
	af = u
	av = u
	C = u
	D = u
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	e = u
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	ag = au
	p = av
k:
	bl = m.G1
	ay = 0
	if base.B2i32(bl == ay)|base.B2i32(e == ay) != 0 {
		goto l
	}
	c = ag
m:
	bo = m.G1
	if bo != 0 {
		goto n
	}
	E = base.B2i32(q <= 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	F = E
	y = C
	f = D
q:
	bu = m.G1
	if f != 0 {
		goto r
	}
	az = 1
s:
	if az == 0 {
		v = q
		d = F
		goto c
	}
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	G = F
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	v = q
	d = G
c:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	g = v
	H = r
	w = y
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	I = H
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	ah = I
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	J = ah
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	K = J
	L = w
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aE = K
J:
	aF = aE
	N = L
K:
	bN = m.G1
	if bN == 0 {
		goto L
	}
	O = aF
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	P = O
O:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	z = d
Q:
	cj = m.G1
	if cj == 0 {
		goto R
	}
	R = P
	S = N
	T = f
S:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	aj = R
U:
	cs = m.G1
	if cs == 0 {
		goto V
	}
	aN = aj
W:
	aO = aN
	U = z
	V = S
	W = T
X:
	ct = m.G1
	if ct == 0 {
		goto Y
	}
	A = aO
Z:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	ao = g
ab:
	c1 = m.G1
	if c1 != 0 {
		goto ac
	}
	Y = base.B2i32(ao == 0)
ad:
	c2 = m.G1
	if c2 == 0 {
		goto ae
	}
	ap = Y
af:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
	aX = ap
ah:
	aY = aX
ai:
	c6 = m.G1
	if c6 == 0 {
		goto aj
	}
	aZ = aY
	Z = A
	aq = U
	ar = V
	as = W
ak:
	c7 = m.G1
	if c7 == 0 {
		goto al
	}
	aa = aZ
am:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	db = m.G1
	if db == 0 {
		goto ap
	}
	B = aa
	ab = Z
	ac = aq
	ad = ar
	ae = as
b:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 10) != 0 {
		goto aq
	}
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 32
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	q = a5
	r = bc
	x = a6
	au = a7
	af = a8
	av = a9
	C = ba
	D = bb
	goto g
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = n
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 32
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	e = bj
	goto i
j:
	aw = m.G0
	ax = aw - 16
	m.G0 = ax
	ag = aw
	p = ax
	goto k
l:
	m.StepsLeft = b - 1
	bm = Fn2338(m, x, 17835988)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		h = q
		i = r
		j = ag
		k = af
		l = C
		n = D
		o = 0
		goto a
	}
	c = bm
	goto m
n:
	E = af
	goto o
p:
	if E != 0 {
		B = q
		ab = r
		ac = E
		ad = C
		ae = D
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q<<2+r-4)))
	br = *(*int32)(unsafe.Add(a, _consts[3]))
	bs = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	bt = Fn6141(m, bs)
	a = m.M
	b = m.StepsLeft
	F = 2
	y = bq
	f = base.B2i32(bt == 0)
	goto q
r:
	az = bu
	goto s
t:
	m.StepsLeft = b - 1
	bw = Fn2856(m, y)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bx = m.G1
	if bx == aA {
		h = q
		i = r
		j = c
		k = F
		l = y
		n = f
		o = aA
		goto a
	}
	G = bw
	goto u
v:
	aB = q - 1
	if aB != 0 {
		v = aB
		d = G
		goto c
	}
	B = 0
	ab = r
	ac = G
	ad = y
	ae = f
	goto b
w:
	aC = base.B2i32(v != 1)
	if v != 1 {
		B = v
		ab = r
		ac = d
		ad = aC
		ae = f
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	g = bA
	H = c + 16
	w = aC
	goto x
y:
	m.StepsLeft = b - 1
	bC = Fn1210(m, H, -15)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		h = g
		i = H
		j = c
		k = d
		l = w
		n = f
		o = 2
		goto a
	}
	I = bC
	goto z
A:
	if I != 0 {
		aZ = g
		Z = I
		aq = d
		ar = w
		as = f
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = bF | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	ah = aD
	goto B
C:
	m.StepsLeft = b - 1
	Fn1343(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = g
		i = ah
		j = c
		k = d
		l = w
		n = f
		o = 3
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	J = base.B2i32(d == 2)
	goto F
G:
	if J != 0 {
		aF = J
		N = w
		goto K
	}
	K = c + 124
	L = c + 128
	goto H
I:
	m.StepsLeft = b - 1
	bL = Fn3152(m, d, K, L, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = g
		i = K
		j = c
		k = d
		l = L
		n = f
		o = 4
		goto a
	}
	aE = bL
	goto J
L:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	O = base.B2i32(bO == 0)
	goto M
N:
	if O != 0 {
		aO = O
		U = d
		V = N
		W = f
		goto X
	}
	P = p + 12
	goto O
P:
	bR = m.G1
	if bR == 2 {
		goto at
	}
	Q = d
	ai = P
au:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto av
	}
	aH = 0
aw:
	if base.B2i32(bY == 0)|base.B2i32(aH == 0) != 0 {
		goto ax
	}
	aJ = Q
ay:
	b8 = m.G1
	if b8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ci = m.G1
	if ci == 1 {
		h = g
		i = P
		j = c
		k = d
		l = N
		n = f
		o = 5
		goto a
	}
	z = aL
	goto Q
at:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Q = bW
	ai = bX
	goto au
aA:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aI
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ai
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aL = 0
	goto d
av:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aH = b5
	goto aw
ax:
	aI = 0
	m.StepsLeft = b - 1
	b6 = Fn5939(m, Q, ai, aI)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aA
	}
	aJ = b6
	goto ay
az:
	aL = aJ
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = z
	ck = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+128))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	R = co
	S = cl
	T = cm
	goto S
T:
	m.StepsLeft = b - 1
	cq = Fn5941(m, R, S, z, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = g
		i = R
		j = c
		k = z
		l = S
		n = T
		o = 6
		goto a
	}
	aj = cq
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aj
	aM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aM
	aN = aM
	goto W
Y:
	cu = *(*int32)(unsafe.Add(a, _consts[20]))
	A = cu
	goto Z
aa:
	aP = 0
	cw = m.G1
	if cw == 2 {
		goto aB
	}
	X = g
	al = A
	aQ = aP
aC:
	cE = m.G1
	if cE == 2 {
		goto aD
	}
	aR = aP
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	am = aQ
aG:
	cN = m.G1
	aS = 0
	if base.B2i32(cN == aS)|base.B2i32(aR == aS) != 0 {
		goto aH
	}
	aU = X
aI:
	cQ = m.G1
	if cQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = m.G1
	if c0 == 1 {
		h = g
		i = A
		j = c
		k = U
		l = V
		n = W
		o = 7
		goto a
	}
	ao = aV
	goto ab
aB:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	X = cB
	al = cC
	aQ = cD
	goto aC
aK:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aT
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(an))) = X
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	aV = 0
	goto e
aD:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aR = cK
	goto aE
aF:
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	am = cM
	goto aG
aH:
	aT = 0
	m.StepsLeft = b - 1
	cO = Fn6172(m, am, X, al, aT)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aK
	}
	aU = cO
	goto aI
aJ:
	aV = aU
	goto e
ac:
	Y = ao
	goto ad
ae:
	if Y != 0 {
		aY = Y
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	ap = aW
	goto af
ag:
	m.StepsLeft = b - 1
	c4 = Fn2454(m, 951, x, 0, 2, p)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = ap
		i = A
		j = c
		k = U
		l = V
		n = W
		o = 8
		goto a
	}
	aX = c4
	goto ah
aj:
	m.G0 = p + 16
	m.StepsLeft = b
	return x
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aa = c8
	goto am
an:
	m.StepsLeft = b - 1
	Fn1316(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = aa
		i = Z
		j = c
		k = aq
		l = ar
		n = as
		o = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	at = 1
	m.StepsLeft = b - 1
	Fn6149(m, B, at, at)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == at {
		h = B
		i = ab
		j = c
		k = ac
		l = ad
		n = ae
		o = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1316(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, dh, di, dj, dk, dl, av, dm, dn, do, h, C, bB, dp, dq, dr int32
	var ds, dt, du, dv, d, dw, dx, bC, bD, dy, bE, c, bF, j, dz, dA int32
	var D, dB, bG, aw, dC, dD, dE, dF, dG, E, dH, dI, dJ, dK, ax, k int32
	var bH, bI, dL, dM, dN, dO, dP, dQ, dR, ay, dS, dT, bJ, dU, l, az int32
	var dV, bK, dW, dX, aA, dY, F, dZ, aB, d0, d1, bL, d2, bM, bN, d3 int32
	var d4, d5, d6, d7, d8, G, d9, ea, eb, bO, ec, H, ed, ee, ef, eg int32
	var eh, ei, ej, ek, aC, el, em, en, eo, ep, eq, er, es, bP, et, eu int32
	var ev, ew, ex, ey, ez, bQ, eA, eB, eC, eD, eE, bR, eF, eG, bS, eH int32
	var eI, I, eJ, aD, eK, eL, eM, eN, eO, J, eP, eQ, eR, eS, aE, n int32
	var bT, bU, eT, eU, eV, eW, eX, eY, eZ, aF, e0, e1, bV, e2, o, aG int32
	var e3, bW, e4, e5, aH, e6, K, e7, aI, e8, e9, bX, fa, bY, bZ, fb int32
	var fc, fd, fe, ff, fg, L, fh, fi, fj, b0, fk, N, fl, fm, fn, fo int32
	var fp, fq, fr, fs, aJ, ft, fu, fv, fw, fx, fy, fz, fA, b1, fB, fC int32
	var fD, fE, fF, fG, fH, b2, fI, fJ, fK, fL, fM, fN, fO, b3, fP, fQ int32
	var O, fR, aK, fS, fT, fU, fV, fW, P, fX, fY, fZ, f0, aL, p, b4 int32
	var b5, f1, f2, f3, f4, f5, f6, f7, aM, f8, f9, b6, ga, q, aN, gb int32
	var b7, gc, gd, aO, ge, Q, gf, aP, gg, gh, b8, gi, b9, ca, gj, gk int32
	var gl, gm, gn, gp, R, gq, gr, gs, cb, gt, S, gu, gv, gw, gx, gy int32
	var gz, gA, gB, aQ, gC, gD, gE, gF, gG, gH, gI, gJ, cc, gK, gL, gM int32
	var gN, gO, gP, gQ, cd, gR, gS, gT, gU, gV, gW, gX, ce, gY, gZ, T int32
	var g0, aR, g1, g2, g3, g4, g5, U, g6, g7, g8, g9, aS, r, cf, cg int32
	var ha, hb, hc, hd, he, hf, hg, aT, hh, hi, ch, hj, s, aU, hk, ci int32
	var hl, hm, aV, hn, V, ho, aW, hp, hq, cj, hr, ck, cl, hs, ht, hu int32
	var hv, hw, hx, W, hy, hz, hA, cm, hB, X, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, aX, hK, hL, hM, hN, hO, hP, hQ, hR, cn, hS, hT, hU, hV int32
	var hW, hX, hY, co, hZ, h0, h1, h2, h3, h4, h5, cp, h6, h7, Y, h8 int32
	var aY, h9, ia, ib, ic, id, Z, ie, ig, ih, ii, aZ, t, cq, cr, ij int32
	var ik, il, im, in, io, ip, a0, iq, ir, cs, is, u, a1, it, ct, iu int32
	var iv, a2, iw, aa, ix, a3, iy, iz, cu, iA, cv, cw, iB, iC, iD, iE int32
	var iF, iG, ab, iH, iI, iJ, cx, iK, ac, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, a4, iT, iU, iV, iW, iX, iY, iZ, i0, cy, i1, i2, i3, i4, i5 int32
	var i6, i7, cz, i8, i9, ja, jb, jc, jd, je, cA, jf, jg, ad, jh, a5 int32
	var ji, jj, jk, jl, jm, ae, jn, jo, jp, jq, a6, v, cB, cC, jr, js int32
	var jt, ju, jv, jw, jx, a7, jy, jz, cD, jA, w, a8, jB, cE, jC, jD int32
	var a9, jE, af, jF, ba, jG, jH, cF, jI, cG, cH, jJ, jK, jL, jM, jN int32
	var jO, ag, jP, jQ, jR, cI, jS, ah, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var bb, j1, j2, j3, j4, j5, j6, j7, j8, cJ, j9, ka, kb, kc, kd, ke int32
	var kf, cK, kg, kh, ki, kj, kk, kl, km, cL, kn, ko, ai, kp, bc, kq int32
	var kr, ks, kt, ku, aj, kv, kw, kx, ky, bd, x, cM, cN, kz, kA, kB int32
	var kC, kD, kE, kF, be, kG, kH, cO, kI, y, bf, kJ, cP, kK, kL, bg int32
	var kM, ak, kN, bh, kO, kP, cQ, kQ, cR, cS, kR, kS, kT, kU, kV, kW int32
	var al, kX, kY, kZ, cT, k0, am, k1, k2, k3, k4, k5, k6, k7, k8, bi int32
	var k9, la, lb, lc, ld, le, lf, lg, cU, lh, li, lj, lk, ll, lm, ln int32
	var cV, lo, lp, lq, lr, ls, lt, lu, bj, lv, lw, lx, bk, ly, lz, z int32
	var lA, an, lB, lC, lD, lE, lF, A, lG, lH, lI, lJ, lK, bl, ao, cW int32
	var bm, cX, lL, lM, lN, lO, lP, lQ, lR, bn, lS, cY, bo, bp, bq, lT int32
	var cZ, lU, lV, i, lW, c0, lX, lY, c1, br, lZ, c2, l2, l3, c3, c4 int32
	var c5, l4, l5, l6, l7, l8, l9, B, ma, mb, mc, c6, md, ap, me, c7 int32
	var mf, mg, mh, mi, mj, bs, mk, ml, mm, bt, bu, c8, mn, mo, mp, mq int32
	var mr, ms, mt, bv, mu, mv, aq, ar, as, mw, c9, mx, my, da, mz, at int32
	var mA, bw, mB, mC, db, mD, dc, dd, mE, mF, mG, mH, mI, mJ, bx, mK int32
	var mL, mM, de, mN, by, mO, mP, mQ, mR, mS, mT, mU, mV, bz, mW, mX int32
	var mY, mZ, m0, m1, m2, m3, df, m4, m5, m6, m7, m8, m9, na, dg, nb int32
	var nc, nd, ne, nf, ng, nh, e, f, g, ni, nj, nk, nl, nm, nn, bA int32
	var no, np, nq int32
	au = 0
	dh = m.G1
	if dh == 2 {
		goto t
	}
	h = l0
	C = l1
	bB = au
u:
	dp = m.G1
	if dp == 2 {
		goto v
	}
	d = au
w:
	dw = m.G1
	if dw == 0 {
		goto x
	}
	c = C
	bF = au
	j = bB
y:
	dz = m.G1
	if dz == 0 {
		goto z
	}
	D = h
A:
	dB = m.G1
	bG = 0
	if base.B2i32(dB == bG)|base.B2i32(d == bG) != 0 {
		goto B
	}
	H = D
C:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	eG = m.G1
	if eG == 0 {
		goto F
	}
	bS = H
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	I = bS
I:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	N = I
K:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	fO = m.G1
	if fO == 0 {
		goto N
	}
	b3 = N
O:
	fP = m.G1
	if fP == 0 {
		goto P
	}
	O = b3
Q:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
	S = O
S:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
U:
	gX = m.G1
	if gX == 0 {
		goto V
	}
	ce = S
W:
	gY = m.G1
	if gY == 0 {
		goto X
	}
	T = ce
Y:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	X = T
aa:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	h5 = m.G1
	if h5 == 0 {
		goto ad
	}
	cp = X
ae:
	h6 = m.G1
	if h6 == 0 {
		goto af
	}
	Y = cp
ag:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
	ac = Y
ai:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 9) != 0 {
		goto aj
	}
ak:
	je = m.G1
	if je == 0 {
		goto al
	}
	cA = ac
am:
	jf = m.G1
	if jf == 0 {
		goto an
	}
	ad = cA
ao:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 10) != 0 {
		goto ap
	}
	ah = ad
aq:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 11) != 0 {
		goto ar
	}
as:
	km = m.G1
	if km == 0 {
		goto at
	}
	cL = ah
au:
	kn = m.G1
	if kn == 0 {
		goto av
	}
	ai = cL
aw:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 12) != 0 {
		goto ax
	}
	am = ai
ay:
	k1 = m.G1
	if base.B2i32(k1 == 0)|base.B2i32(d == 13) != 0 {
		goto az
	}
aA:
	lu = m.G1
	if lu == 0 {
		goto aB
	}
	bj = am
aC:
	lv = m.G1
	if base.B2i32(lv == 0)|base.B2i32(d == 14) != 0 {
		goto aD
	}
aE:
	lx = m.G1
	if lx == 0 {
		goto aF
	}
	bk = bj
aG:
	ly = m.G1
	if ly == 0 {
		goto aH
	}
	z = bk
aI:
	lA = m.G1
	if base.B2i32(lA == 0)|base.B2i32(d == 15) != 0 {
		goto aJ
	}
	ap = c
aK:
	me = m.G1
	if base.B2i32(me == 0)|base.B2i32(d == 16) != 0 {
		goto aL
	}
	by = z
aM:
	mO = m.G1
	if base.B2i32(mO == 0)|base.B2i32(d == 17) != 0 {
		goto aN
	}
aO:
	nh = m.G1
	if nh == 0 {
		goto aP
	}
	m.StepsLeft = b
	return
t:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	do = *(*int32)(unsafe.Add(a, uint32(av)+8))
	h = dm
	C = dn
	bB = do
	goto u
a:
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = g
	nk = m.G2
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nm + 4
	nn = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = e
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = j
	no = m.G2
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(no))) = nq + 12
	m.StepsLeft = b
	return
v:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	d = dv
	goto w
x:
	dx = m.G0
	bC = dx - 16
	m.G0 = bC
	if C != 0 {
		goto aQ
	}
	if uint32(h-3) < 4294967287 {
		goto aR
	}
	bD = 2 - h
aS:
	dy = *(*int32)(unsafe.Add(a, uint32(bD<<2)+uint32(_consts[22])))
	bE = dy
aT:
	c = bE
	bF = h + 6
	j = bC
	goto y
aQ:
	bE = C
	goto aT
aR:
	bD = 9
	goto aS
z:
	switch bF {
	case 0:
		cA = h
		goto am
	case 1:
		cp = h
		goto ae
	case 2:
		cL = h
		goto au
	case 3:
		ce = h
		goto W
	case 4:
		b3 = h
		goto O
	case 5:
		bj = h
		goto aC
	default:
		bk = h
		goto aG
	case 7:
	case 8:
		bS = h
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, _consts[24]))
	D = dA
	goto A
B:
	aw = 0
	dC = m.G1
	if dC == 2 {
		goto aU
	}
	ax = D
	k = c
	bH = aw
	bI = aw
aV:
	dL = m.G1
	if dL == 2 {
		goto aW
	}
	ay = aw
aX:
	dS = m.G1
	if dS == 0 {
		goto aY
	}
	l = bH
	az = bI
aZ:
	dV = m.G1
	bK = 0
	if base.B2i32(dV == bK)|base.B2i32(ay == bK) != 0 {
		goto a0
	}
	aA = k
a1:
	dY = m.G1
	if dY == 0 {
		goto a2
	}
	F = aA
a3:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ay == 1) != 0 {
		goto a4
	}
	bL = F
a5:
	d2 = m.G1
	if d2 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ec = m.G1
	if ec == 1 {
		e = D
		f = c
		g = 0
		goto a
	}
	H = bO
	goto C
aU:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ax = dH
	k = dK
	bH = dI
	bI = dJ
	goto aV
c:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bN
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = az
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bO = 0
	goto b
aW:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ay = dR
	goto aX
aY:
	dT = m.G0
	bJ = dT - 16
	m.G0 = bJ
	m.StepsLeft = b - 1
	dU = Fn7293(m, k)
	a = m.M
	b = m.StepsLeft
	l = bJ
	az = dU
	goto aZ
a0:
	m.StepsLeft = b - 1
	dW = Fn5235(m, k, az)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bM = k
		bN = 0
		goto c
	}
	aA = dW
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aA
	F = l + 12
	goto a3
a4:
	aB = 1
	m.StepsLeft = b - 1
	d0 = Fn4062(m, aB, F, ax)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == aB {
		bM = F
		bN = aB
		goto c
	}
	bL = d0
	goto a5
a6:
	m.G0 = l + 16
	bO = bL
	goto b
D:
	ee = m.G1
	if ee == 2 {
		goto a7
	}
	aC = H
a8:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto a9
	}
	bP = 0
ba:
	if base.B2i32(el == 0)|base.B2i32(bP == 0) != 0 {
		goto bb
	}
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
be:
	bR = 1
	eF = m.G1
	if eF == bR {
		e = H
		f = c
		g = bR
		goto a
	}
	goto E
a7:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aC = ek
	goto a8
bf:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + bQ
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = aC
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + bQ
	goto be
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bP = es
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2445(m, aC, 6, 10)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	eI = *(*int32)(unsafe.Add(a, _consts[25]))
	I = eI
	goto I
J:
	aD = 0
	eK = m.G1
	if eK == 2 {
		goto bg
	}
	aE = I
	n = c
	bT = aD
	bU = aD
bh:
	eT = m.G1
	if eT == 2 {
		goto bi
	}
	aF = aD
bj:
	e0 = m.G1
	if e0 == 0 {
		goto bk
	}
	o = bT
	aG = bU
bl:
	e3 = m.G1
	bW = 0
	if base.B2i32(e3 == bW)|base.B2i32(aF == bW) != 0 {
		goto bm
	}
	aH = n
bn:
	e6 = m.G1
	if e6 == 0 {
		goto bo
	}
	K = aH
bp:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aF == 1) != 0 {
		goto bq
	}
	bX = K
br:
	fa = m.G1
	if fa == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fk = m.G1
	if fk == 1 {
		e = I
		f = c
		g = 2
		goto a
	}
	N = b0
	goto K
bg:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aE = eP
	n = eS
	bT = eQ
	bU = eR
	goto bh
e:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bZ
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aG
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	b0 = 0
	goto d
bi:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aF = eZ
	goto bj
bk:
	e1 = m.G0
	bV = e1 - 16
	m.G0 = bV
	m.StepsLeft = b - 1
	e2 = Fn7293(m, n)
	a = m.M
	b = m.StepsLeft
	o = bV
	aG = e2
	goto bl
bm:
	m.StepsLeft = b - 1
	e4 = Fn5235(m, n, aG)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bY = n
		bZ = 0
		goto e
	}
	aH = e4
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aH
	K = o + 12
	goto bp
bq:
	aI = 1
	m.StepsLeft = b - 1
	e8 = Fn4062(m, aI, K, aE)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == aI {
		bY = K
		bZ = aI
		goto e
	}
	bX = e8
	goto br
bs:
	m.G0 = o + 16
	b0 = bX
	goto d
L:
	fm = m.G1
	if fm == 2 {
		goto bt
	}
	aJ = N
bu:
	ft = m.G1
	fu = m.G1
	if fu == 2 {
		goto bv
	}
	b1 = 0
bw:
	if base.B2i32(ft == 0)|base.B2i32(b1 == 0) != 0 {
		goto bx
	}
by:
	fC = m.G1
	if fC == 0 {
		goto bz
	}
bA:
	fN = m.G1
	if fN == 1 {
		e = N
		f = c
		g = 3
		goto a
	}
	goto M
bt:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	aJ = fs
	goto bu
bB:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	b2 = 4
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + b2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = aJ
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + b2
	goto bA
bv:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	b1 = fA
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2445(m, aJ, 6, 10)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bB
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fQ = *(*int32)(unsafe.Add(a, _consts[26]))
	O = fQ
	goto Q
R:
	aK = 0
	fS = m.G1
	if fS == 2 {
		goto bC
	}
	aL = O
	p = c
	b4 = aK
	b5 = aK
bD:
	f1 = m.G1
	if f1 == 2 {
		goto bE
	}
	aM = aK
bF:
	f8 = m.G1
	if f8 == 0 {
		goto bG
	}
	q = b4
	aN = b5
bH:
	gb = m.G1
	b7 = 0
	if base.B2i32(gb == b7)|base.B2i32(aM == b7) != 0 {
		goto bI
	}
	aO = p
bJ:
	ge = m.G1
	if ge == 0 {
		goto bK
	}
	Q = aO
bL:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(aM == 1) != 0 {
		goto bM
	}
	b8 = Q
bN:
	gi = m.G1
	if gi == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gt = m.G1
	if gt == 1 {
		e = O
		f = c
		g = 4
		goto a
	}
	S = cb
	goto S
bC:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 16
	fW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	fY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aL = fX
	p = f0
	b4 = fY
	b5 = fZ
	goto bD
g:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = ca
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aN
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 16
	cb = 0
	goto f
bE:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	aM = f7
	goto bF
bG:
	f9 = m.G0
	b6 = f9 - 16
	m.G0 = b6
	m.StepsLeft = b - 1
	ga = Fn7293(m, p)
	a = m.M
	b = m.StepsLeft
	q = b6
	aN = ga
	goto bH
bI:
	m.StepsLeft = b - 1
	gc = Fn5235(m, p, aN)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		b9 = p
		ca = 0
		goto g
	}
	aO = gc
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aO
	Q = q + 12
	goto bL
bM:
	aP = 1
	m.StepsLeft = b - 1
	gg = Fn4062(m, aP, Q, aL)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == aP {
		b9 = Q
		ca = aP
		goto g
	}
	b8 = gg
	goto bN
bO:
	m.G0 = q + 16
	cb = b8
	goto f
T:
	gv = m.G1
	if gv == 2 {
		goto bP
	}
	aQ = S
bQ:
	gC = m.G1
	gD = m.G1
	if gD == 2 {
		goto bR
	}
	cc = 0
bS:
	if base.B2i32(gC == 0)|base.B2i32(cc == 0) != 0 {
		goto bT
	}
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
bW:
	gW = m.G1
	if gW == 1 {
		e = S
		f = c
		g = 5
		goto a
	}
	goto U
bP:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	aQ = gB
	goto bQ
bX:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cd
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = aQ
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + cd
	goto bW
bR:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cc = gJ
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn2445(m, aQ, 6, 10)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		goto bX
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gZ = *(*int32)(unsafe.Add(a, _consts[27]))
	T = gZ
	goto Y
Z:
	aR = 0
	g1 = m.G1
	if g1 == 2 {
		goto bY
	}
	aS = T
	r = c
	cf = aR
	cg = aR
bZ:
	ha = m.G1
	if ha == 2 {
		goto b0
	}
	aT = aR
b1:
	hh = m.G1
	if hh == 0 {
		goto b2
	}
	s = cf
	aU = cg
b3:
	hk = m.G1
	ci = 0
	if base.B2i32(hk == ci)|base.B2i32(aT == ci) != 0 {
		goto b4
	}
	aV = r
b5:
	hn = m.G1
	if hn == 0 {
		goto b6
	}
	V = aV
b7:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aT == 1) != 0 {
		goto b8
	}
	cj = V
b9:
	hr = m.G1
	if hr == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hB = m.G1
	if hB == 1 {
		e = T
		f = c
		g = 6
		goto a
	}
	X = cm
	goto aa
bY:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 16
	g5 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(U)))
	g7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aS = g6
	r = g9
	cf = g7
	cg = g8
	goto bZ
i:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = cl
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 16
	cm = 0
	goto h
b0:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	aT = hg
	goto b1
b2:
	hi = m.G0
	ch = hi - 16
	m.G0 = ch
	m.StepsLeft = b - 1
	hj = Fn7293(m, r)
	a = m.M
	b = m.StepsLeft
	s = ch
	aU = hj
	goto b3
b4:
	m.StepsLeft = b - 1
	hl = Fn5235(m, r, aU)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ck = r
		cl = 0
		goto i
	}
	aV = hl
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aV
	V = s + 12
	goto b7
b8:
	aW = 1
	m.StepsLeft = b - 1
	hp = Fn4062(m, aW, V, aS)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == aW {
		ck = V
		cl = aW
		goto i
	}
	cj = hp
	goto b9
ca:
	m.G0 = s + 16
	cm = cj
	goto h
ab:
	hD = m.G1
	if hD == 2 {
		goto cb
	}
	aX = X
cc:
	hK = m.G1
	hL = m.G1
	if hL == 2 {
		goto cd
	}
	cn = 0
ce:
	if base.B2i32(hK == 0)|base.B2i32(cn == 0) != 0 {
		goto cf
	}
cg:
	hT = m.G1
	if hT == 0 {
		goto ch
	}
ci:
	h4 = m.G1
	if h4 == 1 {
		e = X
		f = c
		g = 7
		goto a
	}
	goto ac
cb:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	aX = hJ
	goto cc
cj:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = 0
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + co
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = aX
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + co
	goto ci
cd:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	cn = hR
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2445(m, aX, 6, 10)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		goto cj
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	h7 = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = h7
	goto ag
ah:
	aY = 0
	h9 = m.G1
	if h9 == 2 {
		goto ck
	}
	aZ = Y
	t = c
	cq = aY
	cr = aY
cl:
	ij = m.G1
	if ij == 2 {
		goto cm
	}
	a0 = aY
cn:
	iq = m.G1
	if iq == 0 {
		goto co
	}
	u = cq
	a1 = cr
cp:
	it = m.G1
	ct = 0
	if base.B2i32(it == ct)|base.B2i32(a0 == ct) != 0 {
		goto cq
	}
	a2 = t
cr:
	iw = m.G1
	if iw == 0 {
		goto cs
	}
	aa = a2
ct:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(a0 == 1) != 0 {
		goto cu
	}
	cu = aa
cv:
	iA = m.G1
	if iA == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	iK = m.G1
	if iK == 1 {
		e = Y
		f = c
		g = 8
		goto a
	}
	ac = cx
	goto ai
ck:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(Z)))
	ig = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aZ = ie
	t = ii
	cq = ig
	cr = ih
	goto cl
k:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = cw
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a1
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 16
	cx = 0
	goto j
cm:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	a0 = ip
	goto cn
co:
	ir = m.G0
	cs = ir - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	is = Fn7293(m, t)
	a = m.M
	b = m.StepsLeft
	u = cs
	a1 = is
	goto cp
cq:
	m.StepsLeft = b - 1
	iu = Fn5235(m, t, a1)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		cv = t
		cw = 0
		goto k
	}
	a2 = iu
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a2
	aa = u + 12
	goto ct
cu:
	a3 = 1
	m.StepsLeft = b - 1
	iy = Fn4062(m, a3, aa, aZ)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == a3 {
		cv = aa
		cw = a3
		goto k
	}
	cu = iy
	goto cv
cw:
	m.G0 = u + 16
	cx = cu
	goto j
aj:
	iM = m.G1
	if iM == 2 {
		goto cx
	}
	a4 = ac
cy:
	iT = m.G1
	iU = m.G1
	if iU == 2 {
		goto cz
	}
	cy = 0
cA:
	if base.B2i32(iT == 0)|base.B2i32(cy == 0) != 0 {
		goto cB
	}
cC:
	i2 = m.G1
	if i2 == 0 {
		goto cD
	}
cE:
	jd = m.G1
	if jd == 1 {
		e = ac
		f = c
		g = 9
		goto a
	}
	goto ak
cx:
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP - 4
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	a4 = iS
	goto cy
cF:
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = 0
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	cz = 4
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 + cz
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = a4
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + cz
	goto cE
cz:
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX - 4
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	cy = i0
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn2445(m, a4, 6, 10)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		goto cF
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	jg = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = jg
	goto ao
ap:
	a5 = 0
	ji = m.G1
	if ji == 2 {
		goto cG
	}
	a6 = ad
	v = c
	cB = a5
	cC = a5
cH:
	jr = m.G1
	if jr == 2 {
		goto cI
	}
	a7 = a5
cJ:
	jy = m.G1
	if jy == 0 {
		goto cK
	}
	w = cB
	a8 = cC
cL:
	jB = m.G1
	cE = 0
	if base.B2i32(jB == cE)|base.B2i32(a7 == cE) != 0 {
		goto cM
	}
	a9 = v
cN:
	jE = m.G1
	if jE == 0 {
		goto cO
	}
	af = a9
cP:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(a7 == 1) != 0 {
		goto cQ
	}
	cF = af
cR:
	jI = m.G1
	if jI == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	jS = m.G1
	if jS == 1 {
		e = ad
		f = c
		g = 10
		goto a
	}
	ah = cI
	goto aq
cG:
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl - 16
	jm = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jm)))
	jn = *(*int32)(unsafe.Add(a, uint32(ae)))
	jo = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	a6 = jn
	v = jq
	cB = jo
	cC = jp
	goto cH
m:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = cH
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a8
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 16
	cI = 0
	goto l
cI:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	a7 = jx
	goto cJ
cK:
	jz = m.G0
	cD = jz - 16
	m.G0 = cD
	m.StepsLeft = b - 1
	jA = Fn7293(m, v)
	a = m.M
	b = m.StepsLeft
	w = cD
	a8 = jA
	goto cL
cM:
	m.StepsLeft = b - 1
	jC = Fn5235(m, v, a8)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		cG = v
		cH = 0
		goto m
	}
	a9 = jC
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a9
	af = w + 12
	goto cP
cQ:
	ba = 1
	m.StepsLeft = b - 1
	jG = Fn4062(m, ba, af, a6)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == ba {
		cG = af
		cH = ba
		goto m
	}
	cF = jG
	goto cR
cS:
	m.G0 = w + 16
	cI = cF
	goto l
ar:
	jU = m.G1
	if jU == 2 {
		goto cT
	}
	bb = ah
cU:
	j1 = m.G1
	j2 = m.G1
	if j2 == 2 {
		goto cV
	}
	cJ = 0
cW:
	if base.B2i32(j1 == 0)|base.B2i32(cJ == 0) != 0 {
		goto cX
	}
cY:
	ka = m.G1
	if ka == 0 {
		goto cZ
	}
c0:
	kl = m.G1
	if kl == 1 {
		e = ah
		f = c
		g = 11
		goto a
	}
	goto as
cT:
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 4
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	bb = j0
	goto cU
c1:
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = 0
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	cK = 4
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + cK
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = bb
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + cK
	goto c0
cV:
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 - 4
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	cJ = j8
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn2445(m, bb, 6, 10)
	a = m.M
	b = m.StepsLeft
	j9 = m.G1
	if j9 == 1 {
		goto c1
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ko = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = ko
	goto aw
ax:
	bc = 0
	kq = m.G1
	if kq == 2 {
		goto c2
	}
	bd = ai
	x = c
	cM = bc
	cN = bc
c3:
	kz = m.G1
	if kz == 2 {
		goto c4
	}
	be = bc
c5:
	kG = m.G1
	if kG == 0 {
		goto c6
	}
	y = cM
	bf = cN
c7:
	kJ = m.G1
	cP = 0
	if base.B2i32(kJ == cP)|base.B2i32(be == cP) != 0 {
		goto c8
	}
	bg = x
c9:
	kM = m.G1
	if kM == 0 {
		goto da
	}
	ak = bg
db:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(be == 1) != 0 {
		goto dc
	}
	cQ = ak
dd:
	kQ = m.G1
	if kQ == 0 {
		goto de
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k0 = m.G1
	if k0 == 1 {
		e = ai
		f = c
		g = 12
		goto a
	}
	am = cT
	goto ay
c2:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 16
	ku = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ku)))
	kv = *(*int32)(unsafe.Add(a, uint32(aj)))
	kw = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bd = kv
	x = ky
	cM = kw
	cN = kx
	goto c3
o:
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = cS
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 4
	kW = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bd
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bf
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 16
	cT = 0
	goto n
c4:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 4
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	be = kF
	goto c5
c6:
	kH = m.G0
	cO = kH - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	kI = Fn7293(m, x)
	a = m.M
	b = m.StepsLeft
	y = cO
	bf = kI
	goto c7
c8:
	m.StepsLeft = b - 1
	kK = Fn5235(m, x, bf)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		cR = x
		cS = 0
		goto o
	}
	bg = kK
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bg
	ak = y + 12
	goto db
dc:
	bh = 1
	m.StepsLeft = b - 1
	kO = Fn4062(m, bh, ak, bd)
	a = m.M
	b = m.StepsLeft
	kP = m.G1
	if kP == bh {
		cR = ak
		cS = bh
		goto o
	}
	cQ = kO
	goto dd
de:
	m.G0 = y + 16
	cT = cQ
	goto n
az:
	k2 = m.G1
	if k2 == 2 {
		goto df
	}
	bi = am
dg:
	k9 = m.G1
	la = m.G1
	if la == 2 {
		goto dh
	}
	cU = 0
di:
	if base.B2i32(k9 == 0)|base.B2i32(cU == 0) != 0 {
		goto dj
	}
dk:
	li = m.G1
	if li == 0 {
		goto dl
	}
dm:
	lt = m.G1
	if lt == 1 {
		e = am
		f = c
		g = 13
		goto a
	}
	goto aA
df:
	k3 = m.G2
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k5 - 4
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	bi = k8
	goto dg
dn:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = 0
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + cV
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = bi
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + cV
	goto dm
dh:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	cU = lg
	goto di
dj:
	m.StepsLeft = b - 1
	Fn2445(m, bi, 6, 10)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == 1 {
		goto dn
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn2409(m, c)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		e = bj
		f = c
		g = 14
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	lz = *(*int32)(unsafe.Add(a, _consts[30]))
	z = lz
	goto aI
aJ:
	an = 0
	lB = m.G1
	if lB == 2 {
		goto do
	}
	bl = 16806716
	ao = j
	cW = an
	bm = an
	cX = an
dp:
	lL = m.G1
	if lL == 2 {
		goto dq
	}
	bn = an
dr:
	lS = m.G1
	if lS == 0 {
		goto ds
	}
	bp = cW
	bq = cX
dt:
	lT = m.G1
	cZ = 0
	if base.B2i32(lT == cZ)|base.B2i32(bn == cZ) != 0 {
		goto du
	}
	i = bp
dv:
	lW = m.G1
	if lW == 0 {
		goto dw
	}
	br = bm
dx:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(bn == 1) != 0 {
		goto dy
	}
dz:
	l3 = m.G1
	if l3 == 0 {
		goto dA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	md = m.G1
	if md == 1 {
		e = z
		f = c
		g = 15
		goto a
	}
	ap = c6
	goto aK
do:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 20
	lF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(lF)))
	lG = *(*int32)(unsafe.Add(a, uint32(A)))
	lH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	lK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = lG
	ao = lK
	cW = lH
	bm = lI
	cX = lJ
	goto dp
q:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = c5
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bq
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 20
	c6 = 0
	goto p
dq:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	bn = lR
	goto dr
ds:
	cY = m.G0
	bo = cY - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ao
	bp = cY
	bq = bo
	goto dt
du:
	m.StepsLeft = b - 1
	lU = Fn5254(m, 120)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		c3 = bp
		c4 = bm
		c5 = 0
		goto q
	}
	i = lU
	goto dv
dw:
	c0 = i + 12
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if lX&32 != 0 {
		goto dB
	}
	c1 = c0
dC:
	br = c1
	goto dx
dB:
	lY = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = lY
	goto dC
dy:
	m.StepsLeft = b - 1
	Fn5161(m, i, br, bl, ao)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	l2 = m.G1
	if l2 == c2 {
		c3 = i
		c4 = br
		c5 = c2
		goto q
	}
	goto dz
dA:
	m.G0 = bq + 16
	c6 = i
	goto p
aL:
	c7 = 0
	mf = m.G1
	if mf == 2 {
		goto dD
	}
	bt = z
	bu = ap
	c8 = c7
dE:
	mn = m.G1
	if mn == 2 {
		goto dF
	}
	bv = c7
dG:
	mu = m.G1
	if mu == 0 {
		goto dH
	}
	ar = bu
	as = c8
dI:
	mw = m.G1
	c9 = 0
	if base.B2i32(mw == c9)|base.B2i32(bv == c9) != 0 {
		goto dJ
	}
	da = ar
dK:
	mz = m.G1
	if mz != 0 {
		goto dL
	}
	at = as + 12
dM:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(bv == 1) != 0 {
		goto dN
	}
	db = at
dO:
	mD = m.G1
	if mD == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	mN = m.G1
	if mN == 1 {
		e = z
		f = ap
		g = 16
		goto a
	}
	by = de
	goto aM
dD:
	mg = m.G2
	mh = m.G2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = mi - 12
	mj = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(mj)))
	mk = *(*int32)(unsafe.Add(a, uint32(bs)))
	ml = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = mk
	bu = mm
	c8 = ml
	goto dE
s:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = dd
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = as
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 12
	de = 0
	goto r
dF:
	mo = m.G2
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mq - 4
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	bv = mt
	goto dG
dH:
	mv = m.G0
	aq = mv - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bu
	ar = aq + 12
	as = aq
	goto dI
dJ:
	m.StepsLeft = b - 1
	mx = Fn5289(m, ar)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		dc = ar
		dd = 0
		goto s
	}
	da = mx
	goto dK
dL:
	at = da
	goto dM
dN:
	bw = 1
	m.StepsLeft = b - 1
	mB = Fn4062(m, bw, at, bt)
	a = m.M
	b = m.StepsLeft
	mC = m.G1
	if mC == bw {
		dc = at
		dd = bw
		goto s
	}
	db = mB
	goto dO
dP:
	m.G0 = as + 16
	de = db
	goto r
aN:
	mP = m.G1
	if mP == 2 {
		goto dQ
	}
	bz = by
dR:
	mW = m.G1
	mX = m.G1
	if mX == 2 {
		goto dS
	}
	df = 0
dT:
	if base.B2i32(mW == 0)|base.B2i32(df == 0) != 0 {
		goto dU
	}
dV:
	m5 = m.G1
	if m5 == 0 {
		goto dW
	}
dX:
	ng = m.G1
	if ng == 1 {
		e = by
		f = ap
		g = 17
		goto a
	}
	goto aO
dQ:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 4
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	bz = mV
	goto dR
dY:
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m7))) = 0
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	dg = 4
	*(*int32)(unsafe.Add(a, uint32(m8))) = na + dg
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(nc))) = bz
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf + dg
	goto dX
dS:
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 - 4
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	df = m3
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn2445(m, bz, 6, 10)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		goto dY
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bI, bJ, bK, bL, bM, g, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, D, S, h, H, aC, l, e, f, E, F, bX, bY, bZ, b0, b1 int32
	var b2, b3, n, b4, b5, I, aD, b6, T, aE, aF, U, af, b7, aG, b8 int32
	var b9, aH, ag, o, ca, cb, aI, cc, aJ, i, V, cd, ce, aK, cf, c int32
	var cg, W, ch, ci, cj, ah, aL, ck, cl, X, aM, Y, p, d, r, s int32
	var cm, aN, cn, ai, co, cp, cq, cr, cs, aO, ct, cu, q, aP, cv, cw int32
	var cx, cy, cz, cA, cB, aQ, cC, cD, aR, cE, aS, aj, cF, cG, aT, cH int32
	var aU, cI, cJ, aV, cK, cL, aW, cM, cN, cO, cP, aX, aY, cQ, aZ, a0 int32
	var cR, a1, a2, cS, cT, cU, cV, cW, cX, cY, cZ, a3, c0, c1, c2, c3 int32
	var c4, c5, c6, J, Z, c7, c8, c9, ak, a4, a5, a6, a7, a8, K, L int32
	var aa, a9, da, al, G, ab, db, am, an, dc, dd, ac, de, ba, bb, bc int32
	var ao, bd, be, bf, N, O, P, Q, R, df, dg, bg, bh, bi, bj, bk int32
	var bl, bm, bn, dh, ap, bo, bp, bq, di, br, dj, bs, ad, aq, ar, as int32
	var at, au, av, aw, ax, dk, bt, dl, dm, bu, bv, bw, ay, bx, by, bz int32
	var bA, bB, dn, bC, do, dp, dq, dr, ds, bD, dt, du, az, bE, dv, dw int32
	var dx, dy, dz, dA, dB, bF, dC, dD, ae, dE, aA, aB, dF, bG, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, bH, dO, dP, dQ, dR, dS, t, u, v, w int32
	var x, y, z, A, B, C, dT, dU, dV, dW, dX, dY, j, dZ, d0, d1 int32
	k = 0
	bI = m.G1
	if bI == 2 {
		goto f
	}
	D = l0
	S = l1
	h = l2
	H = k
	aC = k
	l = k
	e = k
	f = k
	E = k
	F = k
g:
	bX = m.G1
	if bX == 2 {
		goto h
	}
	n = k
i:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto j
	}
	I = base.B2i32(2 <= uint32(D))
k:
	if I != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	ad = D
	aq = S
	ar = H
	as = I
	at = l
	au = e
	av = f
	aw = E
	ax = F
o:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(n == 5) != 0 {
		goto p
	}
q:
	dm = m.G1
	if dm == 0 {
		goto r
	}
	bu = ad
	bv = aq
	bw = ar
	ay = as
	bx = at
	by = au
	bz = av
	bA = aw
	bB = ax
s:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(n == 6) != 0 {
		goto t
	}
u:
	dS = m.G1
	if dS == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = bN
	S = bW
	h = bO
	H = bP
	aC = bQ
	l = bR
	e = bS
	f = bT
	E = bU
	F = bV
	goto g
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = C
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = B
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 40
	m.StepsLeft = b
	return 0
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	n = b3
	goto i
j:
	I = aC
	goto k
l:
	aD = b4
	goto m
n:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	U = D
	af = S
x:
	b7 = m.G1
	aG = 0
	if base.B2i32(b7 == aG)|base.B2i32(n == aG) != 0 {
		goto y
	}
	aH = af
z:
	ag = U
	o = aH
d:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	i = ag
	V = I
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 1) != 0 {
		goto C
	}
	c = H
D:
	cg = m.G1
	if cg != 0 {
		goto E
	}
	W = base.B2i32(i <= 0)
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	Y = i
	p = o
	d = W
	r = E
	s = F
H:
	cm = m.G1
	if Y != 0 {
		goto I
	}
	aN = 1
J:
	if aN != 0 {
		goto K
	}
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	a5 = Y
	a6 = l
	a7 = e
N:
	a8 = a5
	K = p
	L = a6
	aa = a7
	a9 = f
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto P
	}
	G = a8
	ab = a9
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	an = ab
S:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(n == 3) != 0 {
		goto T
	}
U:
	ac = an
e:
	de = m.G1
	if de == 0 {
		goto V
	}
	bd = K
	be = L
	bf = aa
W:
	N = G
	O = bd
	P = be
	Q = bf
	R = ac
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(n == 4) != 0 {
		goto X
	}
Y:
	bg = N
	bh = O
	bi = d
	bj = P
	bk = Q
	bl = R
	bm = r
	bn = s
Z:
	dh = m.G1
	if dh == 0 {
		goto aa
	}
	ad = bg
	aq = bh
	ar = c
	as = bi
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	goto o
w:
	if D == 0 {
		ag = D
		o = 1
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aE = 0
	aF = base.B2i32(T&1 == aE)
	if aF != aE {
		U = T
		af = aF
		goto x
	}
	ag = T
	o = T >> 1
	goto d
y:
	m.StepsLeft = b - 1
	b8 = Fn3881(m, U)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		t = U
		u = af
		v = H
		w = I
		x = l
		y = e
		z = f
		A = E
		B = F
		C = 0
		goto a
	}
	aH = b8
	goto z
A:
	cb = *(*int32)(unsafe.Add(a, _consts[31]))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 != 0 {
		goto ab
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cc
ac:
	i = aJ
	V = cb
	goto B
ab:
	aJ = int32(uint32(aI)>>15) & 127
	goto ac
C:
	m.StepsLeft = b - 1
	ce = Fn1386(m, V, i)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cf = m.G1
	if cf == aK {
		t = i
		u = o
		v = H
		w = V
		x = l
		y = e
		z = f
		A = E
		B = F
		C = aK
		goto a
	}
	c = ce
	goto D
E:
	W = V
	goto F
G:
	if W != 0 {
		bg = i
		bh = o
		bi = W
		bj = l
		bk = e
		bl = f
		bm = E
		bn = F
		goto Z
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if ci&32 != 0 {
		goto ad
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ah = cj
ae:
	if o < 0 {
		goto af
	}
	cl = base.I32_rem_u_s(o, i)
	X = cl
ag:
	aM = i - X
	Y = base.B2i32(aM < 33)
	p = ah + X<<2
	d = aM
	r = X
	s = ah
	goto H
ad:
	ah = h + 8
	goto ae
af:
	aL = -1
	ck = base.I32_rem_u_s(o^aL, i)
	X = ck ^ aL + i
	goto ag
I:
	aN = cm
	goto J
K:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 2) != 0 {
		goto ah
	}
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	goto L
ah:
	ai = 0
	co = m.G1
	if co == 2 {
		goto ak
	}
	q = c
	aP = ai
al:
	cv = m.G1
	if cv == 2 {
		goto am
	}
	aQ = ai
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	aS = ai
	aj = aP
ap:
	cF = m.G1
	if cF == 0 {
		goto aq
	}
ar:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(aQ == aW) != 0 {
		goto as
	}
at:
	cN = m.G1
	if cN == 0 {
		goto b
	}
au:
	cO = m.G1
	if cO == 0 {
		goto av
	}
b:
	c3 = m.G1
	if c3 == 1 {
		t = Y
		u = p
		v = c
		w = d
		x = l
		y = e
		z = f
		A = r
		B = s
		C = 2
		goto a
	}
	goto ai
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	cu = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	q = ct
	aP = cu
	goto al
aw:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = q
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aj
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	goto b
am:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aQ = cB
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, _consts[18]))
	aR = *(*int32)(unsafe.Add(a, uint32(cD+552)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR+13))))
	aS = base.B2i32(cE&8 == 0)
	aj = aR
	goto ap
aq:
	if aS != 0 {
		goto au
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q&-65536)))
	aT = q & 65535
	cH = base.I32_div_u_s(aT, int32(640))
	aU = cG + cH<<2
	cI = *(*int32)(unsafe.Add(a, uint32(aU+456)))
	cJ = base.I32_div_u_s(aT, int32(20))
	aV = int32(1) << (uint(cJ) % 32)
	if cI&aV == 0 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aU+1280)))
	if cK&aV != 0 {
		goto b
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2725(m, aj, q)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aw
	}
	goto at
av:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if cP&32 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q&-65536)))
	aY = q & 65535
	cQ = base.I32_div_u_s(aY, int32(640))
	aZ = aX + cQ<<2 + 1692
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cR = base.I32_div_u_s(aY, int32(20))
	a1 = int32(1) << (uint(cR) % 32)
	if a0&a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = int32(int64(a1) | int64(a0))
	a2 = aX + 12
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cT = cS | 2
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(cT)
	goto b
aj:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c5&32 != 0 {
		goto ax
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	J = c6
ay:
	if 1073741824 <= uint32(d) {
		bu = J
		bv = p
		bw = c
		ay = d
		bx = l
		by = e
		bz = f
		bA = r
		bB = s
		goto s
	}
	Z = d << 2
	if Z == 0 {
		N = J
		O = p
		P = Z
		Q = e
		R = f
		goto c
	}
	base.MemoryCopy(m, J, p, Z)
	N = J
	O = p
	P = Z
	Q = e
	R = f
	goto c
ax:
	J = c + 8
	goto ay
M:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c8&32 != 0 {
		goto az
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = c9
aA:
	a4 = base.B2i32(d <= 0)
	if d <= 0 {
		N = a4
		O = p
		P = ak
		Q = e
		R = f
		goto c
	}
	a5 = a4
	a6 = ak
	a7 = d
	goto N
az:
	ak = c + 8
	goto aA
P:
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	G = al
	ab = base.B2i32(al == 0)
	goto Q
R:
	if ab != 0 {
		ac = ab
		goto e
	}
	am = G & 3
	if am != 0 {
		ac = am
		goto e
	}
	an = am
	goto S
T:
	m.StepsLeft = b - 1
	Fn2721(m, c, G)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		t = G
		u = K
		v = c
		w = d
		x = L
		y = aa
		z = an
		A = r
		B = s
		C = 3
		goto a
	}
	goto U
V:
	ba = 4
	bb = L + ba
	bc = K + ba
	ao = aa - 1
	if ao != 0 {
		a8 = G
		K = bc
		L = bb
		aa = ao
		a9 = ac
		goto O
	}
	bd = bc
	be = bb
	bf = ao
	goto W
X:
	m.StepsLeft = b - 1
	Fn1390(m, c, d, r, s)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		t = N
		u = O
		v = c
		w = d
		x = P
		y = Q
		z = R
		A = r
		B = s
		C = 4
		goto a
	}
	goto Y
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = 8192
	bp = ap & bo
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&bo != 0 {
		goto aB
	}
	if bp != 0 {
		goto aC
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bs = dj
aD:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bs
	m.StepsLeft = b
	return c
aB:
	if bp != 0 {
		goto aE
	}
	di = *(*int32)(unsafe.Add(a, uint32(h+8)))
	br = di
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = bq&-4161537 | br<<15
	m.StepsLeft = b
	return c
aE:
	br = int32(uint32(ap)>>15) & 127
	goto aF
aC:
	bs = int32(uint32(ap)>>15) & 127
	goto aD
p:
	bt = 1
	m.StepsLeft = b - 1
	Fn6149(m, ad, 0, bt)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == bt {
		t = ad
		u = aq
		v = ar
		w = as
		x = at
		y = au
		z = av
		A = aw
		B = ax
		C = 5
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bC = 0
	do = m.G1
	if do == 2 {
		goto aG
	}
	az = 4
	bE = bC
aH:
	dv = m.G1
	if dv == 2 {
		goto aI
	}
	bF = bC
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	aA = az
	aB = bE
aL:
	dF = m.G1
	bG = 0
	if base.B2i32(dF == bG)|base.B2i32(bF == bG) != 0 {
		goto aM
	}
aN:
	dH = m.G1
	if dH == 0 {
		goto aO
	}
aP:
	dR = m.G1
	if dR == 1 {
		t = bu
		u = bv
		v = bw
		w = ay
		x = bx
		y = by
		z = bz
		A = bA
		B = bB
		C = 6
		goto a
	}
	goto u
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bD)))
	du = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	az = dt
	bE = du
	goto aH
aQ:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aA
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aB
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	goto aP
aI:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bF = dB
	goto aJ
aK:
	dD = m.G0
	ae = dD - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = az
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ay
	dE = *(*int32)(unsafe.Add(a, _consts[17]))
	aA = dE
	aB = ae
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2311(m, aA, 16916280, aB)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aQ
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1487(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ba, bb, bc, bd, be, e, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, h, N, ax, D, E, F, O, G, H, I, J, bq, br, bs int32
	var bt, bu, bv, bw, l, bx, by, bz, bA, P, bB, bC, bD, ay, bE, bF int32
	var az, Q, bG, aA, bH, bI, R, bJ, S, bK, bL, bM, bN, bO, p, bP int32
	var bQ, bR, bS, bT, bU, T, ae, af, ag, ah, aB, bV, bW, bX, bY, bZ int32
	var b0, b1, aC, b2, b3, ai, b4, aD, b5, b6, aE, b7, b8, b9, ca, cb int32
	var cc, cd, q, ce, cf, cg, aF, aG, ch, aj, ci, aH, ak, cj, aI, ck int32
	var aJ, cl, U, i, V, cm, cn, co, c, cp, aK, aL, aM, n, r, aN int32
	var aO, al, g, o, K, cq, W, cr, cs, ct, aP, aQ, cu, X, Y, Z int32
	var cv, cw, cx, am, cy, aa, cz, aR, aS, cA, an, ao, cB, aT, cC, ab int32
	var aU, aV, aW, aX, cD, aY, aZ, j, k, ap, cE, a0, cF, cG, L, cH int32
	var cI, cJ, a1, ac, cK, aq, ar, cL, cM, as, cN, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, at, au, av, aw, cO, ad, cP, s, t, u, v, w, x int32
	var y, z, A, B, C, cQ, cR, cS, cT, cU, cV, f, cW, cX, cY int32
	d = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	h = l0
	N = d
	ax = d
	D = d
	E = d
	F = d
	O = d
	G = d
	H = d
	I = d
	J = d
h:
	bq = m.G1
	if bq == 2 {
		goto i
	}
	l = d
j:
	bx = m.G1
	if bx == 0 {
		goto k
	}
	P = ax
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	Q = P
n:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(l == aA) != 0 {
		goto o
	}
	R = Q
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	aj = E
r:
	ci = m.G1
	if ci == 0 {
		ad = aj
		goto b
	}
	aH = R
	ak = aj
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	U = N
	i = aH
	V = O
u:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
	c = ak
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	aL = V
	aM = G
	n = H
	r = I
y:
	aN = U
	aO = D
	al = F
	g = aL
	o = aM
	K = J
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = m.G1
	if cq == 0 {
		goto A
	}
	X = aN
	Y = aO
	Z = al
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto C
	}
	am = X
D:
	cy = m.G1
	if cy != 0 {
		goto E
	}
	aa = base.B2i32(am&-3 == 0)
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	j = aa
	k = Y
	ap = Z
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
	L = K
J:
	cH = m.G1
	if cH == 0 {
		goto K
	}
	ac = ap
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	ar = ac
N:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(l == 5) != 0 {
		goto O
	}
P:
	as = ar
d:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	a8 = j
	a9 = as
R:
	at = a8
	au = k
	av = a9
	aw = L
e:
	cO = m.G1
	if cO == 0 {
		goto S
	}
	ad = c
b:
	cP = m.G1
	if cP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 44
	be = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = bf
	N = bo
	ax = bp
	D = bh
	E = bj
	F = bg
	O = bi
	G = bk
	H = bl
	I = bm
	J = bn
	goto h
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = C
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 44
	m.StepsLeft = b
	return 0
i:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	l = bw
	goto j
k:
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	bA = Fn6142(m, bz)
	a = m.M
	b = m.StepsLeft
	P = base.B2i32(bA != 0)
	goto l
m:
	if P != 0 {
		aH = P
		ak = E
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	m.StepsLeft = b - 1
	ay = Fn6153(m, bD)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto U
	}
	az = 0
V:
	Q = az
	goto n
U:
	bE = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+20)))
	az = bF
	goto V
o:
	m.StepsLeft = b - 1
	bH = Fn5587(m, Q)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		s = N
		t = Q
		u = D
		v = E
		w = F
		x = O
		y = G
		z = H
		A = I
		B = J
		C = 0
		goto a
	}
	R = bH
	goto p
q:
	S = 0
	bK = m.G1
	if bK == 2 {
		goto W
	}
	T = h
	ae = R
	af = S
	ag = S
	ah = 982
	aB = S
X:
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	aC = S
Z:
	b2 = m.G1
	if b2 == 0 {
		goto aa
	}
	ai = aB
ab:
	b4 = m.G1
	aD = 0
	if base.B2i32(b4 == aD)|base.B2i32(aC == aD) != 0 {
		goto ac
	}
	aE = T
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ch = m.G1
	if ch == aG {
		s = N
		t = R
		u = D
		v = E
		w = F
		x = O
		y = G
		z = H
		A = I
		B = J
		C = aG
		goto a
	}
	aj = aF
	goto r
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	T = bP
	ae = bQ
	af = bR
	ag = bS
	ah = bT
	aB = bU
	goto X
af:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ai
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	aF = 0
	goto f
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aC = b1
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn2452(m)
	a = m.M
	b = m.StepsLeft
	ai = b3
	goto ab
ac:
	m.StepsLeft = b - 1
	b5 = Fn2166(m, T, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto af
	}
	aE = b5
	goto ad
ae:
	aF = aE
	goto f
t:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 != 0 {
		goto ag
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = ck
ah:
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	U = cl
	i = h + 8
	V = aJ
	goto u
ag:
	aJ = int32(uint32(aI)>>15) & 127
	goto ah
v:
	m.StepsLeft = b - 1
	cn = Fn1386(m, U, V)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		s = U
		t = i
		u = D
		v = ak
		w = F
		x = V
		y = G
		z = H
		A = I
		B = J
		C = 2
		goto a
	}
	c = cn
	goto w
x:
	aK = 0
	aL = aK
	aM = aK
	n = c + 8
	r = h + 16
	goto y
A:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&8192 == 0 {
		goto ai
	}
	ct = base.B2i32(int32(uint32(W)>>15)&127 <= g)
	if int32(uint32(W)>>15)&127 <= g {
		ad = c
		goto b
	}
	aP = i
	aQ = ct
aj:
	cu = *(*int32)(unsafe.Add(a, uint32(aP+o)))
	X = cu
	Y = W
	Z = aQ
	goto B
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if cr <= g {
		ad = c
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = cs
	aQ = al
	goto aj
C:
	m.StepsLeft = b - 1
	cw = Fn6302(m, X)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		s = X
		t = i
		u = Y
		v = c
		w = Z
		x = g
		y = o
		z = n
		A = r
		B = K
		C = 3
		goto a
	}
	am = cw
	goto D
E:
	aa = am
	goto F
G:
	if aa != 0 {
		at = aa
		au = Y
		av = Z
		aw = K
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = aR & 8192
	if aS != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	an = cA
al:
	ao = 2
	if an == 0 {
		ab = ao
		goto c
	}
	if g < 0 {
		ab = ao
		goto c
	}
	if an <= g {
		ab = ao
		goto c
	}
	if aS != 0 {
		goto am
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = cB
an:
	cC = *(*int32)(unsafe.Add(a, uint32(aT+o)))
	ab = cC
c:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = 0
	aW = base.B2i32(aU&8192 == aV)
	if aW == aV {
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = aW
	aZ = cD
ap:
	j = ab
	k = aZ
	ap = aY
	goto H
ak:
	an = int32(uint32(aR)>>15) & 127
	goto al
am:
	aT = i
	goto an
ao:
	aX = int32(uint32(aU) >> 15)
	aY = aX
	aZ = aX & 127
	goto ap
I:
	a0 = 1
	m.StepsLeft = b - 1
	cF = Fn1401(m, c, a0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == a0 {
		s = j
		t = i
		u = k
		v = c
		w = ap
		x = g
		y = o
		z = n
		A = r
		B = K
		C = 4
		goto a
	}
	L = cF
	goto J
K:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cI&32 != 0 {
		goto aq
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a1 = cJ
ar:
	*(*int32)(unsafe.Add(a, uint32(a1+k<<2))) = j
	ac = base.B2i32(j == 0)
	goto L
aq:
	a1 = n
	goto ar
M:
	if ac != 0 {
		as = ac
		goto d
	}
	aq = j & 3
	if aq != 0 {
		as = aq
		goto d
	}
	ar = aq
	goto N
O:
	m.StepsLeft = b - 1
	Fn2721(m, L, j)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		s = j
		t = i
		u = k
		v = c
		w = ar
		x = g
		y = o
		z = n
		A = r
		B = L
		C = 5
		goto a
	}
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = 0
	a4 = base.B2i32(a2&8192 == a3)
	if a4 != a3 {
		a7 = k + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = a7
		a8 = a7
		a9 = a4
		goto R
	}
	a5 = a2 & -4161537
	a6 = a5 | (k<<15 + 32768)
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	at = a6
	au = k
	av = a5
	aw = L
	goto e
S:
	aN = at
	aO = au
	al = av
	g = g + 1
	o = o + 4
	K = aw
	goto z
T:
	m.StepsLeft = b
	return ad
}
func Fn1505(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cN, cO, cP, cQ, cR, h, cS, cT, cU, cV, cW, cX, cY, cZ, x int32
	var bu, bv, aQ, aR, L, N, O, c0, c1, c2, c3, c4, c5, c6, f, c7 int32
	var bw, c8, aS, aa, aT, c9, bx, da, by, db, dc, aU, dd, i, de, df int32
	var dg, dh, bz, bA, ab, aV, ac, ad, di, bB, bC, bD, bE, dj, bF, bG int32
	var aW, ae, aX, aY, dk, af, dl, dm, dn, do, dp, ag, dq, dr, ds, dt int32
	var P, bH, bI, bJ, du, dv, dw, dx, dy, dz, dA, aZ, dB, dC, bK, dD int32
	var ah, ai, a0, dE, bL, dF, dG, y, dH, a1, dI, a2, dJ, dK, bM, dL int32
	var dM, dN, dO, bN, bO, bP, dP, dQ, dR, dS, dT, dU, aj, dV, dW, dX int32
	var bQ, bR, dY, j, dZ, bS, bT, bU, bV, k, B, C, bW, c, z, bX int32
	var d0, bY, a3, D, d1, bZ, d2, d3, b0, b1, b2, a4, a5, d4, d5, d6 int32
	var a6, d7, E, ak, al, d8, d9, F, ea, eb, ec, Q, ed, b3, ee, ef int32
	var eg, eh, ei, am, ej, ek, el, em, d, an, a7, b4, en, eo, ep, eq int32
	var er, es, et, R, eu, ev, ao, ew, ap, S, ex, aq, ey, b5, ez, eA int32
	var T, eB, eC, eD, b6, eE, b7, a8, eF, eG, eH, a9, eI, ar, eJ, eK int32
	var eL, b8, b9, eM, as, at, au, eN, eO, eP, eQ, eR, eS, av, eT, eU int32
	var eV, ca, eW, ba, eX, G, bb, cb, bc, cc, bd, be, bf, eY, cd, ce int32
	var cf, cg, eZ, ch, ci, bg, aw, bh, bi, e0, ax, e1, e2, e3, e4, e5 int32
	var ay, e6, e7, e8, e9, U, cj, ck, cl, fa, fb, fc, fd, fe, ff, fg int32
	var bj, fh, fi, cm, fj, az, aA, bk, fk, cn, fl, fm, A, fn, bl, fo int32
	var bm, fp, fq, co, fr, fs, ft, fu, cp, cq, cr, fv, fw, fx, fy, fz int32
	var fA, aB, fB, fC, fD, cs, fE, H, fF, ct, cu, cv, cw, I, aC, J int32
	var cx, l, V, cy, fG, cz, bn, K, fH, cA, fI, fJ, cB, cC, cD, bo int32
	var bp, fK, fL, fM, bq, fN, aD, aE, aF, fO, fP, W, fQ, cE, fR, fS int32
	var fT, fU, fV, aG, fW, fX, fY, fZ, e, aH, br, cF, f0, f1, f2, f3 int32
	var f4, f5, f6, X, f7, f8, aI, f9, aJ, Y, ga, aK, gb, cG, gc, gd int32
	var Z, ge, gf, gg, cH, gh, cI, bs, gi, gj, gk, bt, gl, aL, gm, gn int32
	var gp, cJ, cK, gq, aM, aN, aO, gr, gs, gt, gu, gv, gw, aP, gx, gy int32
	var gz, cL, gA, cM, gB, n, o, p, q, r, s, t, u, v, gC, gD int32
	var gE, gF, gG, gH, w, gI, gJ, gK int32
	_, _ = dK, fq
	g = 0
	cN = m.G1
	if cN == 2 {
		goto n
	}
	x = l0
	bu = g
	bv = g
	aQ = g
	aR = g
	L = g
	N = g
	O = g
o:
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	f = g
q:
	c7 = m.G1
	if c7 == 0 {
		goto r
	}
	aa = bu
	aT = bv
s:
	c9 = m.G1
	if aa != 0 {
		goto t
	}
	bx = 1
u:
	if bx != 0 {
		goto v
	}
	i = x
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	ab = aa
	aV = aT
	ac = aQ
	ad = aR
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	aW = ab
	ae = aV
	aX = ac
	aY = ad
A:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	j = L
C:
	dZ = m.G1
	if dZ == 0 {
		goto D
	}
	bU = aW
	bV = ae
	k = aY
	B = O
E:
	C = i
	bW = bU
	c = bV
	z = aX
	bX = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = m.G1
	if d0 == 0 {
		goto G
	}
	a3 = bW
	D = bX
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	a4 = a3
	a5 = D
J:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto K
	}
	a6 = C
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
	E = a6
	ak = a4
	al = a5
d:
	d8 = m.G1
	if d8 == 0 {
		goto N
	}
	F = ak
O:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	Q = al
Q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	ba = F
S:
	eX = m.G1
	if eX == 0 {
		goto T
	}
	G = E
	bb = ba
	cb = c
	bc = z
	cc = k
	bd = j
	be = Q
	bf = B
U:
	eY = m.G1
	if eY == 0 {
		goto V
	}
	bg = bb
	aw = cb
	bh = bc
	bi = cc
W:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	H = bd
Y:
	fF = m.G1
	if fF == 0 {
		goto Z
	}
	cv = bg
	cw = aw
	I = bi
	aC = bf
aa:
	J = G
	cx = cv
	l = cw
	V = bh
	cy = be
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = m.G1
	if fG == 0 {
		goto ac
	}
	bn = cx
	K = cy
ad:
	fH = m.G1
	if fH == 0 {
		goto ae
	}
	bo = bn
	bp = K
af:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	bq = J
ah:
	fN = m.G1
	if fN == 0 {
		goto ai
	}
	aD = bq
	aE = bo
	aF = bp
e:
	fO = m.G1
	if fO == 0 {
		goto aj
	}
	W = aE
ak:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
	cM = W
am:
	gB = m.G1
	if gB == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 32
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = cS
	bu = cZ
	bv = cT
	aQ = cU
	aR = cV
	L = cW
	N = cX
	O = cY
	goto o
a:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = v
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 32
	m.StepsLeft = b
	return 0
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	f = c6
	goto q
r:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if bw&8192 != 0 {
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	aS = c8
ap:
	aa = base.B2i32(1 < aS)
	aT = aS
	goto s
ao:
	aS = int32(uint32(bw)>>15) & 127
	goto ap
t:
	bx = c9
	goto u
v:
	da = m.G1
	by = 0
	if base.B2i32(da == by)|base.B2i32(f == by) != 0 {
		goto aq
	}
	aU = x
ar:
	dd = m.G1
	if dd == 0 {
		goto as
	}
	i = aU
	goto w
aq:
	m.StepsLeft = b - 1
	db = Fn1422(m, x)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		n = x
		o = aa
		p = aT
		q = aQ
		r = aR
		s = L
		t = N
		u = O
		v = 0
		goto a
	}
	aU = db
	goto ar
as:
	m.StepsLeft = b
	return aU
x:
	df = *(*int32)(unsafe.Add(a, _consts[3]))
	dg = *(*int32)(unsafe.Add(a, uint32(df+8)))
	m.StepsLeft = b - 1
	dh = Fn6142(m, dg)
	a = m.M
	b = m.StepsLeft
	bz = base.B2i32(dh != 0)
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = bA
	aV = bz
	ac = bA & 8192
	ad = base.B2i32(bz == 0)
	goto y
z:
	if ad != 0 {
		G = i
		bb = ab
		cb = aV
		bc = ac
		cc = ad
		bd = L
		be = N
		bf = O
		goto U
	}
	bB = 0
	bC = base.B2i32(ac == bB)
	if bC == bB {
		goto at
	}
	bE = i + 8
	dj = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = bE
	bG = dj
au:
	aW = bF
	ae = bG
	aX = 0
	aY = bC
	goto A
at:
	bD = int32(uint32(ab) >> 15)
	bF = bD
	bG = bD & 127
	goto au
B:
	af = 0
	dl = m.G1
	if dl == 2 {
		goto av
	}
	P = ae
	bH = af
	bI = af
	bJ = af
aw:
	du = m.G1
	if du == 2 {
		goto ax
	}
	aZ = af
ay:
	dB = m.G1
	if dB == 0 {
		goto az
	}
	ah = bH
	ai = bI
	a0 = bJ
aA:
	dE = m.G1
	bL = 0
	if base.B2i32(dE == bL)|base.B2i32(aZ == bL) != 0 {
		goto aB
	}
	y = ah
aC:
	dH = m.G1
	if dH == 0 {
		goto aD
	}
	a1 = ai
aE:
	dI = m.G1
	if dI == 0 {
		goto aF
	}
	a2 = a1
aG:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aZ == 1) != 0 {
		goto aH
	}
aI:
	dM = m.G1
	if dM == 0 {
		goto aJ
	}
f:
	dO = m.G1
	if dO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = 1
	dY = m.G1
	if dY == bR {
		n = i
		o = aW
		p = ae
		q = aX
		r = aY
		s = L
		t = N
		u = O
		v = bR
		goto a
	}
	j = bQ
	goto C
av:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 16
	dp = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	dr = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	P = dq
	bH = dt
	bI = dr
	bJ = ds
	goto aw
h:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bP
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = P
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bQ = 0
	goto g
ax:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aZ = dA
	goto ay
az:
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	if 4 < uint32(P) {
		goto aL
	}
	bK = 48
aM:
	dD = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = dD
	ai = dC
	a0 = bK
	goto aA
aL:
	bK = 44
	goto aM
aB:
	m.StepsLeft = b - 1
	dF = Fn2662(m, ah, ai, 8, a0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bN = ah
		bO = ai
		bP = 0
		goto h
	}
	y = dF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = 2
	a1 = base.B2i32(uint32(P) < 5)
	goto aE
aF:
	if a1 != 0 {
		goto f
	}
	a2 = y + 12
	goto aG
aH:
	m.StepsLeft = b - 1
	dK = Fn5172(m, a2, 17839016, P)
	a = m.M
	b = m.StepsLeft
	bM = 1
	dL = m.G1
	if dL == bM {
		bN = y
		bO = a2
		bP = bM
		goto h
	}
	goto aI
aJ:
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dN | 32768
	goto f
aK:
	bQ = y
	goto g
D:
	bS = j + 4
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = bS
	bV = bT
	k = i + 8
	B = i + 16
	goto E
G:
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = bY & 8192
	D = bY
	goto H
I:
	if a3 == 0 {
		goto aN
	}
	b0 = base.B2i32(uint32(c) < uint32(int32(uint32(D)>>15)&127))
	if uint32(c) < uint32(int32(uint32(D)>>15)&127) {
		E = C
		ak = k
		al = b0
		goto d
	}
	b1 = k
	b2 = b0
aO:
	a4 = b1
	a5 = b2
	goto J
aN:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	d2 = base.B2i32(bZ <= c)
	if bZ <= c {
		b1 = d2
		b2 = D
		goto aO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	E = C
	ak = d3
	al = D
	goto d
K:
	m.StepsLeft = b - 1
	d5 = Fn2895(m, j)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		n = C
		o = a4
		p = c
		q = z
		r = k
		s = j
		t = a5
		u = B
		v = 2
		goto a
	}
	a6 = d5
	goto L
M:
	m.StepsLeft = b
	return a6
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(ak+z)))
	F = d9
	goto O
P:
	m.StepsLeft = b - 1
	eb = Fn6302(m, F)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		n = E
		o = F
		p = c
		q = z
		r = k
		s = j
		t = al
		u = B
		v = 3
		goto a
	}
	Q = eb
	goto Q
R:
	b3 = 0
	ee = m.G1
	if ee == 2 {
		goto aP
	}
	d = j
	an = Q
	a7 = F
	b4 = b3
aQ:
	en = m.G1
	if en == 2 {
		goto aR
	}
	R = b3
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	ap = a7
	S = b4
aU:
	ex = m.G1
	if ex == 0 {
		goto aV
	}
	aq = ap
aW:
	ey = m.G1
	b5 = 0
	if base.B2i32(ey == b5)|base.B2i32(R == b5) != 0 {
		goto aX
	}
	T = aq
aY:
	eB = m.G1
	if base.B2i32(eB == 0)&base.B2i32(T != -1) != 0 {
		b9 = T
		goto aZ
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(R == 1) != 0 {
		goto a0
	}
	b7 = T
a1:
	a8 = b7
a2:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(R == 2) != 0 {
		goto a3
	}
	a9 = d
a4:
	eI = m.G1
	if eI != 0 {
		goto a5
	}
	ar = S + 8
a6:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(R == 3) != 0 {
		goto a7
	}
	b8 = ar
a8:
	b9 = b8
aZ:
	eM = m.G1
	if eM == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		n = E
		o = F
		p = c
		q = z
		r = k
		s = j
		t = Q
		u = B
		v = 4
		goto a
	}
	ba = ca
	goto S
aP:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	ek = *(*int32)(unsafe.Add(a, uint32(am)+8))
	el = *(*int32)(unsafe.Add(a, uint32(am)+12))
	em = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = ej
	an = em
	a7 = ek
	b4 = el
	goto aQ
b:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = au
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = S
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	ca = 0
	goto i
aR:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	R = et
	goto aS
aT:
	ev = m.G0
	ao = ev - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ap = ew & 128
	S = ao
	goto aU
aV:
	if ap != 0 {
		a8 = ap
		goto a2
	}
	aq = S + 8
	goto aW
aX:
	m.StepsLeft = b - 1
	ez = Fn2862(m, d, an, 1909, aq)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		as = d
		at = aq
		au = 0
		goto b
	}
	T = ez
	goto aY
a0:
	m.StepsLeft = b - 1
	eD = Fn2860(m, d)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	eE = m.G1
	if eE == b6 {
		as = d
		at = T
		au = b6
		goto b
	}
	b7 = eD
	goto a1
a3:
	m.StepsLeft = b - 1
	eG = Fn2860(m, d)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		as = d
		at = a8
		au = 2
		goto b
	}
	a9 = eG
	goto a4
a5:
	ar = a8
	goto a6
a7:
	m.StepsLeft = b - 1
	eK = Fn5194(m, a9, an, 1909, ar)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		as = a9
		at = ar
		au = 3
		goto b
	}
	b8 = eK
	goto a8
a9:
	m.G0 = S + 16
	ca = b9
	goto i
T:
	C = E
	bW = ba
	c = c + 1
	z = z + 4
	bX = Q
	goto F
V:
	cd = 0
	ce = base.B2i32(bc == cd)
	if ce == cd {
		goto ba
	}
	cg = G + 8
	eZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = cg
	ci = eZ
bb:
	bg = ch
	aw = ci
	bh = 0
	bi = ce
	goto W
ba:
	cf = int32(uint32(bb) >> 15)
	ch = cf
	ci = cf & 127
	goto bb
X:
	ax = 0
	e1 = m.G1
	if e1 == 2 {
		goto bc
	}
	U = aw
	cj = ax
	ck = ax
	cl = ax
bd:
	fa = m.G1
	if fa == 2 {
		goto be
	}
	bj = ax
bf:
	fh = m.G1
	if fh == 0 {
		goto bg
	}
	az = cj
	aA = ck
	bk = cl
bh:
	fk = m.G1
	cn = 0
	if base.B2i32(fk == cn)|base.B2i32(bj == cn) != 0 {
		goto bi
	}
	A = az
bj:
	fn = m.G1
	if fn == 0 {
		goto bk
	}
	bl = aA
bl:
	fo = m.G1
	if fo == 0 {
		goto bm
	}
	bm = bl
bn:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(bj == 1) != 0 {
		goto bo
	}
bp:
	fs = m.G1
	if fs == 0 {
		goto bq
	}
j:
	fu = m.G1
	if fu == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fE = m.G1
	if fE == 1 {
		n = G
		o = bg
		p = aw
		q = bh
		r = bi
		s = bd
		t = be
		u = bf
		v = 5
		goto a
	}
	H = cs
	goto Y
bc:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 16
	e5 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	U = e6
	cj = e9
	ck = e7
	cl = e8
	goto bd
l:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cr
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = U
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bk
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 16
	cs = 0
	goto k
be:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bj = fg
	goto bf
bg:
	fi = *(*int32)(unsafe.Add(a, _consts[8]))
	if 4 < uint32(U) {
		goto bs
	}
	cm = 48
bt:
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	az = fj
	aA = fi
	bk = cm
	goto bh
bs:
	cm = 44
	goto bt
bi:
	m.StepsLeft = b - 1
	fl = Fn2662(m, az, aA, 8, bk)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		cp = az
		cq = aA
		cr = 0
		goto l
	}
	A = fl
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 2
	bl = base.B2i32(uint32(U) < 5)
	goto bl
bm:
	if bl != 0 {
		goto j
	}
	bm = A + 12
	goto bn
bo:
	m.StepsLeft = b - 1
	fq = Fn5172(m, bm, 17839016, U)
	a = m.M
	b = m.StepsLeft
	co = 1
	fr = m.G1
	if fr == co {
		cp = A
		cq = bm
		cr = co
		goto l
	}
	goto bp
bq:
	ft = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ft | 32768
	goto j
br:
	cs = A
	goto k
Z:
	ct = H + 4
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = ct
	cw = cu
	I = G + 8
	aC = G + 16
	goto aa
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	bn = cz & 8192
	K = cz
	goto ad
ae:
	if bn == 0 {
		goto bu
	}
	cB = base.B2i32(uint32(l) < uint32(int32(uint32(K)>>15)&127))
	if uint32(l) < uint32(int32(uint32(K)>>15)&127) {
		aD = J
		aE = I
		aF = cB
		goto e
	}
	cC = I
	cD = cB
bv:
	bo = cC
	bp = cD
	goto af
bu:
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	fI = base.B2i32(cA <= l)
	if cA <= l {
		cC = fI
		cD = K
		goto bv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = J
	aE = fJ
	aF = K
	goto e
ag:
	m.StepsLeft = b - 1
	fL = Fn2895(m, H)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		n = J
		o = bo
		p = l
		q = V
		r = I
		s = H
		t = bp
		u = aC
		v = 6
		goto a
	}
	bq = fL
	goto ah
ai:
	m.StepsLeft = b
	return bq
aj:
	fP = *(*int32)(unsafe.Add(a, uint32(aE+V)))
	W = fP
	goto ak
al:
	cE = 0
	fR = m.G1
	if fR == 2 {
		goto bw
	}
	e = H
	aH = W
	br = W
	cF = cE
bx:
	f0 = m.G1
	if f0 == 2 {
		goto by
	}
	X = cE
bz:
	f7 = m.G1
	if f7 == 0 {
		goto bA
	}
	aJ = br
	Y = cF
bB:
	ga = m.G1
	if ga == 0 {
		goto bC
	}
	aK = aJ
bD:
	gb = m.G1
	cG = 0
	if base.B2i32(gb == cG)|base.B2i32(X == cG) != 0 {
		goto bE
	}
	Z = aK
bF:
	ge = m.G1
	if base.B2i32(ge == 0)&base.B2i32(Z != -1) != 0 {
		cK = Z
		goto bG
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(X == 1) != 0 {
		goto bH
	}
	cI = Z
bI:
	bs = cI
bJ:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(X == 2) != 0 {
		goto bK
	}
	bt = e
bL:
	gl = m.G1
	if gl != 0 {
		goto bM
	}
	aL = Y + 8
bN:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(X == 3) != 0 {
		goto bO
	}
	cJ = aL
bP:
	cK = cJ
bG:
	gq = m.G1
	if gq == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gA = m.G1
	if gA == 1 {
		n = aD
		o = W
		p = l
		q = V
		r = I
		s = H
		t = aF
		u = aC
		v = 7
		goto a
	}
	cM = cL
	goto am
bw:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 16
	fV = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(aG)))
	fX = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	e = fW
	aH = fZ
	br = fX
	cF = fY
	goto bx
c:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = aO
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aM
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = Y
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 16
	cL = 0
	goto m
by:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	X = f6
	goto bz
bA:
	f8 = m.G0
	aI = f8 - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = e
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aJ = f9 & 128
	Y = aI
	goto bB
bC:
	if aJ != 0 {
		bs = aJ
		goto bJ
	}
	aK = Y + 8
	goto bD
bE:
	m.StepsLeft = b - 1
	gc = Fn2862(m, e, aH, 1909, aK)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		aM = e
		aN = aK
		aO = 0
		goto c
	}
	Z = gc
	goto bF
bH:
	m.StepsLeft = b - 1
	gg = Fn2860(m, e)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gh = m.G1
	if gh == cH {
		aM = e
		aN = Z
		aO = cH
		goto c
	}
	cI = gg
	goto bI
bK:
	m.StepsLeft = b - 1
	gj = Fn2860(m, e)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		aM = e
		aN = bs
		aO = 2
		goto c
	}
	bt = gj
	goto bL
bM:
	aL = bs
	goto bN
bO:
	m.StepsLeft = b - 1
	gn = Fn5194(m, bt, aH, 1909, aL)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		aM = bt
		aN = aL
		aO = 3
		goto c
	}
	cJ = gn
	goto bP
bQ:
	m.G0 = Y + 16
	cL = cK
	goto m
an:
	J = aD
	cx = cM
	l = l + 1
	V = V + 4
	cy = aF
	goto ab
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bs, bt, bu, bv, bw, d, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, k, l, c, aK, aL, aM, q, r, aN, s, bH, bI, bJ, bK, bL int32
	var bM, bN, t, bO, bP, aO, X, bQ, aP, C, Y, n, u, bR, D, bS int32
	var bT, bU, Z, bV, E, aa, ab, bW, aQ, ac, bX, aR, v, bY, bZ, b0 int32
	var b1, b2, w, b3, b4, b5, b6, b7, F, x, aS, aT, aU, b8, b9, ca int32
	var cb, cc, cd, ce, ad, cf, cg, aV, ch, ci, g, ae, cj, ck, cl, G int32
	var af, cm, aW, aX, cn, co, ag, cp, cq, cr, ah, ai, aj, cs, ak, ct int32
	var cu, cv, aY, aZ, a0, a1, cw, cx, cy, cz, cA, cB, y, cC, cD, cE int32
	var cF, cG, al, a2, a3, a4, z, H, A, a5, h, o, a6, cH, a7, cI int32
	var cJ, a8, cK, a9, am, B, cL, an, cM, cN, ao, cO, ap, I, aq, ar int32
	var as, at, au, av, cP, ba, cQ, cR, bb, aw, ax, ay, bc, bd, be, cS int32
	var az, cT, aA, bf, J, bg, bh, aB, K, bi, i, p, bj, cU, aC, cV int32
	var cW, bk, cX, L, aD, cY, cZ, c0, bl, c1, aE, aF, aG, c2, c3, bm int32
	var aH, aI, bn, c4, bo, c5, bp, aJ, bq, N, c6, br, j, c7, O, P int32
	var Q, R, S, T, U, V, W, c8, c9, da, db, dc, dd, e, de, df int32
	var dg int32
	_ = ct
	f = 0
	bs = m.G1
	if bs == 2 {
		goto g
	}
	k = l0
	l = l1
	c = l2
	aK = f
	aL = f
	aM = f
	q = f
	r = f
	aN = f
	s = f
h:
	bH = m.G1
	if bH == 2 {
		goto i
	}
	t = f
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
	C = aK
	Y = aL
	n = aM
	u = aN
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	E = k
	aa = C
	ab = Y
n:
	bW = m.G1
	if E != 0 {
		goto o
	}
	aQ = 1
p:
	ac = 0
	bX = m.G1
	if base.B2i32(bX == ac)|base.B2i32(t == ac) != 0 {
		goto q
	}
	aR = ac
r:
	if aR != 0 {
		goto s
	}
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	a2 = E
	a3 = ab
	a4 = n
	z = r
	H = s
v:
	A = a2
	a5 = aa
	h = a3
	o = a4
	a6 = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto x
	}
	am = a5
	B = a6
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	ao = am
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
	I = A
	aq = ao
	ar = h
	as = o
	at = B
	au = z
	av = H
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	cR = m.G1
	if cR == 0 {
		goto F
	}
	bb = I
	aw = aq
	ax = ar
	ay = as
	bc = at
	bd = au
	be = av
G:
	cS = m.G1
	if cS != 0 {
		goto H
	}
	az = base.B2i32(aw == 0)
I:
	cT = m.G1
	if cT == 0 {
		goto J
	}
	bf = az
	J = l
	bg = ax
	bh = ay
	aB = bd
K:
	K = bf
	bi = aw
	i = bg
	p = bh
	bj = bc
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if cU == 0 {
		goto M
	}
	L = bi
	aD = bj
N:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(t == 3) != 0 {
		goto O
	}
	bl = L
P:
	c1 = m.G1
	if c1 == 0 {
		goto Q
	}
	aF = i
	aG = p
R:
	c2 = m.G1
	if c2 == 0 {
		goto S
	}
	N = aF
c:
	c6 = m.G1
	if c6 != 0 {
		goto T
	}
	br = 0
U:
	j = br
a:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 40
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bx
	l = bG
	c = by
	aK = bz
	aL = bA
	aM = bB
	q = bC
	r = bD
	aN = bE
	s = bF
	goto h
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = W
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 40
	m.StepsLeft = b
	return 0
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	t = bN
	goto j
k:
	bP = m.G0
	aO = bP - 16
	m.G0 = aO
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&8192 != 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aP = bQ
X:
	C = base.B2i32(2 <= uint32(k))
	Y = X
	n = aP
	u = aO
	goto l
W:
	aP = int32(uint32(X)>>15) & 127
	goto X
m:
	if C != 0 {
		I = k
		aq = C
		ar = Y
		as = n
		at = q
		au = r
		av = s
		goto C
	}
	D = 0
	if n == D {
		j = D
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	m.StepsLeft = b - 1
	bU = Fn6142(m, bT)
	a = m.M
	b = m.StepsLeft
	Z = base.B2i32(bU != 0)
	bV = base.B2i32(k == 0)
	if k == 0 {
		bb = bV
		aw = Z
		ax = D
		ay = n
		bc = q
		bd = r
		be = s
		goto G
	}
	E = base.B2i32(Z == 0)
	aa = Z
	ab = D
	goto n
o:
	aQ = bW
	goto p
q:
	aR = aQ
	goto r
s:
	v = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	F = 16868331
	x = v
	aS = v
	aT = v
	aU = v
Z:
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	ad = v
ab:
	cf = m.G1
	if cf == 0 {
		goto ac
	}
	g = aS
	ae = aT
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
	G = ae
	af = aU
af:
	cm = m.G1
	aW = 0
	if base.B2i32(cm == aW)|base.B2i32(ad == aW) != 0 {
		goto ag
	}
	ag = x
ah:
	cp = m.G1
	if cp == 0 {
		goto ai
	}
	ah = F
	ai = ag
	aj = G
aj:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto ak
	}
d:
	cv = m.G1
	if cv == 0 {
		goto al
	}
e:
	cF = m.G1
	if cF == 1 {
		O = E
		P = l
		Q = aa
		R = ab
		S = n
		T = q
		U = r
		V = s
		W = 0
		goto b
	}
	goto t
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	F = b3
	x = b7
	aS = b4
	aT = b5
	aU = b6
	goto Z
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a1
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	goto e
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ad = ce
	goto ab
ac:
	cg = m.G0
	aV = cg - 16
	m.G0 = aV
	m.StepsLeft = b - 1
	ch = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	g = aV
	ae = base.B2i32(ci == 2)
	goto ad
ae:
	if ae != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	m.StepsLeft = b - 1
	ck = Fn6351(m, g+8)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = ck
	af = cl
	goto af
ag:
	aX = 0
	m.StepsLeft = b - 1
	cn = Fn2318(m, aX, G, af, F, x)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = F
		aZ = x
		a0 = G
		a1 = aX
		goto f
	}
	ag = cn
	goto ah
ai:
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = cq
	ai = cr
	aj = g + 12
	goto aj
ak:
	ak = 1
	m.StepsLeft = b - 1
	ct = Fn6250(m, ah, ai, ak, aj)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == ak {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		goto f
	}
	goto d
al:
	m.G0 = g + 16
	goto e
u:
	al = 0
	a2 = al
	a3 = al
	a4 = al
	z = c + 8
	H = c + 16
	goto v
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&8192 == 0 {
		goto am
	}
	if uint32(int32(uint32(a7)>>15)&127) <= uint32(o) {
		j = h
		goto a
	}
	a8 = z
an:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(A+a8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = a9
	am = a9
	B = cK
	goto y
am:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if cI <= o {
		j = h
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = cJ
	goto an
z:
	an = 1
	m.StepsLeft = b - 1
	cM = Fn6295(m, B, 141, an, u)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == an {
		O = A
		P = l
		Q = am
		R = h
		S = o
		T = B
		U = z
		V = H
		W = an
		goto b
	}
	ao = cM
	goto A
B:
	if ao&-3 == 0 {
		goto ao
	}
	if h != 0 {
		N = h
		goto c
	}
	ap = 6
ap:
	A = A + 4
	a5 = ap
	h = ap
	o = o + 1
	a6 = B
	goto w
ao:
	ap = h
	goto ap
D:
	ba = 1
	m.StepsLeft = b - 1
	Fn6149(m, I, 0, ba)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == ba {
		O = I
		P = l
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	az = bb
	goto I
J:
	if az != 0 {
		aF = ax
		aG = ay
		goto R
	}
	aA = 0
	bf = aA
	J = c + 8
	bg = aA
	bh = aA
	aB = c + 16
	goto K
M:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 == 0 {
		goto aq
	}
	if uint32(int32(uint32(aC)>>15)&127) <= uint32(p) {
		j = i
		goto a
	}
	bk = J
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(K+bk)))
	L = cX
	aD = aC
	goto N
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if cV <= p {
		j = i
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aB)))
	bk = cW
	goto ar
O:
	m.StepsLeft = b - 1
	cZ = Fn6302(m, L)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		O = K
		P = J
		Q = L
		R = i
		S = p
		T = aD
		U = aB
		V = be
		W = 3
		goto b
	}
	bl = cZ
	goto P
Q:
	if bl&-3 == 0 {
		goto as
	}
	if i != 0 {
		N = i
		goto c
	}
	aE = 6
at:
	K = K + 4
	bi = aE
	i = aE
	p = p + 1
	bj = aD
	goto L
as:
	aE = i
	goto at
S:
	if aG <= 0 {
		j = aF
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = 0
	aH = bm
	aI = bm
	bn = aG
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c3&8192 != 0 {
		goto av
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bo = c4
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(bo+aH)))
	if c5&-3 == 0 {
		goto ax
	}
	bp = 6
	if aI != 0 {
		N = bp
		goto c
	}
	aJ = bp
ay:
	bq = bn - 1
	if bq != 0 {
		aH = aH + 4
		aI = aJ
		bn = bq
		goto au
	}
	j = aJ
	goto a
av:
	bo = c + 8
	goto aw
ax:
	aJ = aI
	goto ay
T:
	br = N
	goto U
V:
	m.G0 = u + 16
	m.StepsLeft = b
	return j
}
func Fn1605(m *base.Module, l0 float64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a5, a6, a7, a8, a9, h, ba, bb, bc, bd, Y, n, x, o, be int32
	var bf, bg, bh, bi, bj, bk, i, bl, y, bm, G, bn, Z, bo, z, bp int32
	var aa, ab, bq, br, ac, bs, ad, ae, af, ag, ah, c, ai, bt, bu, bv int32
	var A, f, bw, aj, bx, by, bz, bA, bB, p, bC, bD, bE, bF, bG, H int32
	var I, J, K, ak, bH, bI, bJ, bK, bL, bM, bN, al, bO, L, am, bP int32
	var an, ao, N, O, bQ, ap, B, aq, bR, bS, ar, bT, bU, bV, bW, bX int32
	var bY, bZ, q, b0, b1, b2, as, at, b3, d, b4, b5, au, av, C, aw int32
	var b6, ax, b7, b8, b9, P, ca, Q, cb, cc, cd, ce, cf, R, ay, az int32
	var S, aA, aB, aC, aD, aE, T, j, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, cg, ch, aQ, U, V, ci, cj, ck, r, s, t, u, v int32
	var cl, cm, cn, co, cp, cq, k, cr, cs, ct int32
	var cu, cv, e, aR, aS, D, E, W, aT, X, aU, g, aV, aW, aX, aY float64
	var aZ, F, a0, a1, a2, a3, a4, w float64
	l = 0
	a5 = m.G1
	if a5 == 2 {
		goto d
	}
	e = l0
	Y = l
	n = l
	x = l
	o = l
	aR = float64(0)
e:
	be = m.G1
	if be == 2 {
		goto f
	}
	i = l
g:
	bl = m.G1
	if bl == 0 {
		goto h
	}
	y = Y
	D = aR
i:
	bm = m.G1
	if bm == 0 {
		goto j
	}
	G = y
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	z = G
m:
	bp = m.G1
	aa = 0
	if base.B2i32(bp == aa)|base.B2i32(i == aa) != 0 {
		goto n
	}
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	ac = z
	W = D
q:
	bs = m.G1
	if bs == 0 {
		goto r
	}
	ag = ac
	ah = n
	aU = W
s:
	c = ag
	ai = ah
	g = aU
t:
	bt = m.G1
	if bt == 0 {
		goto u
	}
	A = ai
	f = x
v:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	d = o
x:
	b4 = m.G1
	if b4 != 0 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_ge(e, float64(0)) != 0 {
		goto z
	}
	au = 0
A:
	av = b5&-8193 | au
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	C = av
	aw = base.B2i32(3 < uint32(c))
B:
	b6 = m.G1
	if aw|b6 == 0 {
		goto C
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	P = C
E:
	ca = m.G1
	if ca == 0 {
		goto F
	}
G:
	Q = P
H:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
	aM = c
	aN = Q
	aO = f
	aP = d
	a4 = g
L:
	cg = m.G1
	if cg == 0 {
		goto M
	}
	U = aM
	V = aN
N:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a9)))
	cu = *(*float64)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = cu
	Y = ba
	n = bd
	x = bb
	o = bc
	aR = cv
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*float64)(unsafe.Add(a, uint32(k))) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	m.StepsLeft = b
	return 0
f:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto g
h:
	aS = base.F64_abs(e)
	y = base.F64_eq(aS, math.Float64frombits(uint64(0x7ff0000000000000)))
	D = aS
	goto i
j:
	if y != 0 {
		aM = y
		aN = n
		aO = x
		aP = o
		a4 = D
		goto L
	}
	G = base.F64_ne(e, e)
	goto k
l:
	if G != 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[32]))
		z = bo
		goto m
	}
	if base.F64_lt(e, float64(0)) != 0 {
		goto R
	}
	E = e
S:
	Z = base.F64_ge(E, float64(1))
	if Z != 0 {
		ac = Z
		W = E
		goto q
	}
	c = 0
	ai = n
	g = E
	goto t
R:
	E = base.F64_neg(e)
	goto S
n:
	ab = 0
	m.StepsLeft = b - 1
	Fn2311(m, z, 16887773, ab)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		r = z
		s = n
		t = x
		u = o
		w = D
		v = ab
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ad = 0
	aT = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad + 1
	X = base.F64_mul(aT, float64(2.3283064365386963e-10))
	af = base.F64_ge(X, float64(1))
	if af != 0 {
		ad = ae
		aT = X
		goto T
	}
	ag = ae
	ah = af
	aU = X
	goto s
u:
	bu = *(*int32)(unsafe.Add(a, _consts[33]))
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	A = bv
	f = bu
	goto v
w:
	aj = 0
	bx = m.G1
	if bx == 2 {
		goto U
	}
	H = A
	I = f
	J = 10
	K = 20
	ak = aj
V:
	bH = m.G1
	if bH == 2 {
		goto W
	}
	al = aj
X:
	bO = m.G1
	if bO == 0 {
		goto Y
	}
	N = H
	O = ak
Z:
	bQ = m.G1
	ap = 0
	if base.B2i32(bQ == ap)|base.B2i32(al == ap) != 0 {
		goto aa
	}
	ar = N
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = 1
	b3 = m.G1
	if b3 == at {
		r = c
		s = A
		t = f
		u = o
		w = g
		v = at
		goto a
	}
	d = as
	goto x
U:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = bC
	I = bD
	J = bE
	K = bF
	ak = bG
	goto V
ad:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = B
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	as = 0
	goto b
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	al = bN
	goto X
Y:
	L = *(*int32)(unsafe.Add(a, uint32(H+28)))
	if L != 0 {
		goto ae
	}
	an = L
	ao = 0
af:
	N = an
	O = ao
	goto Z
ae:
	am = L + 12
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	an = am
	ao = bP
	goto af
aa:
	B = 0
	aq = 1
	m.StepsLeft = b - 1
	bR = Fn2660(m, O, I, J, B, B, B, aq, K)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aq {
		goto ad
	}
	ar = bR
	goto ab
ac:
	as = ar
	goto b
y:
	C = A
	aw = f
	goto B
z:
	au = 8192
	goto A
C:
	ax = C&-245761 | c<<15 | 16384
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	Q = ax
	goto H
D:
	m.StepsLeft = b - 1
	b8 = Fn2766(m, c, 4)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		r = c
		s = C
		t = f
		u = d
		w = g
		v = 2
		goto a
	}
	P = b8
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	goto G
I:
	m.StepsLeft = b - 1
	Fn6011(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = c
		s = Q
		t = f
		u = d
		w = g
		v = 3
		goto a
	}
	goto J
K:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ce&64 != 0 {
		goto ag
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	R = cf
ah:
	if c == 0 {
		goto c
	}
	ay = c & 3
	if ay == 0 {
		goto ai
	}
	az = c
	S = R + c<<2 - 4
	aA = ay
	aV = g
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = base.F64_mul(aV, float64(4.294967296e+09))
	aB = base.I32_trunc_sat_f64_u(aW)
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	aX = base.F64_sub(aW, base.F64_convert_i32_u(aB))
	aC = 1
	aD = az - aC
	aE = aA - aC
	if aE != 0 {
		az = aD
		S = S - 4
		aA = aE
		aV = aX
		goto aj
	}
	T = aD
	aY = aX
ak:
	if uint32(c) < 4 {
		goto c
	}
	j = R + T<<2 - 16
	aF = T
	aZ = aY
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = float64(4.294967296e+09)
	a0 = base.F64_mul(aZ, F)
	aG = base.I32_trunc_sat_f64_u(a0)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aG
	a1 = base.F64_mul(base.F64_sub(a0, base.F64_convert_i32_u(aG)), F)
	aH = base.I32_trunc_sat_f64_u(a1)
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aH
	aI = 4
	a2 = base.F64_mul(base.F64_sub(a1, base.F64_convert_i32_u(aH)), F)
	aJ = base.I32_trunc_sat_f64_u(a2)
	*(*int32)(unsafe.Add(a, uint32(j+aI))) = aJ
	a3 = base.F64_mul(base.F64_sub(a2, base.F64_convert_i32_u(aJ)), F)
	aK = base.I32_trunc_sat_f64_u(a3)
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	aL = aF - aI
	if aL != 0 {
		j = j - 16
		aF = aL
		aZ = base.F64_sub(a3, base.F64_convert_i32_u(aK))
		goto al
	}
c:
	m.StepsLeft = b
	return d
ag:
	R = d + 8
	goto ah
ai:
	T = c
	aY = g
	goto ak
M:
	ch = *(*int32)(unsafe.Add(a, _consts[32]))
	if base.F64_lt(e, float64(0)) != 0 {
		goto am
	}
	aQ = 16777833
an:
	U = ch
	V = aQ
	goto N
am:
	aQ = 16777822
	goto an
O:
	m.StepsLeft = b - 1
	Fn2311(m, U, V, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = U
		s = V
		t = aO
		u = aP
		w = a4
		v = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, be, e, n int32
	var r, as, at, au, av, bf, bg, bh, bi, bj, bk, bl, u, bm, bn, aw int32
	var ax, J, s, c, bo, v, w, ay, K, bp, az, L, aA, aB, N, aC int32
	var x, O, aD, aE, P, Q, R, S, T, U, bq, aF, V, br, bs, bt int32
	var bu, bv, W, bw, bx, by, d, aG, aH, bz, bA, bB, bC, bD, bE, bF int32
	var X, bG, bH, bI, aI, bJ, Y, Z, bK, aJ, bL, bM, f, bN, bO, bP int32
	var bQ, aK, bR, bS, aL, aM, bT, bU, bV, bW, bX, bY, aa, bZ, b0, b1 int32
	var y, b2, ab, b3, aN, aO, k, aP, ac, ad, ae, b4, b5, af, ag, g int32
	var o, aQ, b6, aR, z, h, b7, aS, A, aT, p, aU, aV, aW, aX, B int32
	var t, C, D, b8, aY, b9, E, ah, ca, aZ, cb, cc, F, G, cd, ce int32
	var cf, a0, H, ai, cg, a1, aj, ak, I, ch, ci, cj, a2, i, ck, al int32
	var am, an, ao, ap, aq, ar, cl, cm, cn, co, cp, cq, l, cr, cs, ct int32
	var cu int64
	q = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	e = l0
	n = l1
	r = l2
	as = q
	at = q
	au = q
	av = q
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	u = q
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	J = as
	s = at
	c = au
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	S = J
	T = s
	U = av
s:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(u == aF) != 0 {
		goto t
	}
	ab = S
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	B = r
	t = ab
	C = T
	D = U
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	E = e
	ah = t
y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	F = E
	G = ah
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	H = F
	ai = G
h:
	cg = m.G1
	if cg == 0 {
		goto E
	}
	aj = n
	ak = B
	I = ai
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
	a2 = I
H:
	i = a2
a:
	ck = m.G1
	if ck == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+24))
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = a8
	n = be
	r = a9
	as = ba
	at = bb
	au = bc
	av = bd
	goto m
c:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ar
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aq
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	m.StepsLeft = b
	return 0
n:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	u = bl
	goto o
p:
	bn = m.G0
	aw = bn - 16
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ax & 16384
	s = ax
	c = aw
	goto q
r:
	if J == 0 {
		goto J
	}
	w = 1
	ay = s & 229376
	if ay == 0 {
		i = w
		goto a
	}
	K = e + 8
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != 0 {
		P = w
		Q = s
		R = K
		goto d
	}
	if ay == 32768 {
		i = w
		goto a
	}
	az = int32(uint32(s)>>15) & 7
	if az == 0 {
		i = w
		goto a
	}
	N = az
	aC = K
K:
	x = aC + N<<2 - 4
	O = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if aD != 0 {
		P = x
		Q = O
		R = aD
		goto d
	}
	aE = O - 1
	if aE != 0 {
		x = x - 4
		O = aE
		goto L
	}
	i = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	S = P
	T = Q
	U = R
	goto s
M:
	L = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA != 0 {
		P = aA
		Q = v
		R = L
		goto d
	}
	aB = 1
	if v == aB {
		i = aB
		goto a
	}
	N = v
	aC = L
	goto K
J:
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v != 0 {
		goto M
	}
	i = 1
	goto a
t:
	V = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	d = r
	aG = V
	aH = V
O:
	bz = m.G1
	if bz == 2 {
		goto P
	}
	X = V
Q:
	bG = m.G1
	if bG == 0 {
		goto R
	}
	Y = aG
	Z = aH
S:
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(X == aJ) != 0 {
		goto T
	}
	f = Y
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
W:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(X == 1) != 0 {
		goto X
	}
Y:
	bS = m.G1
	if bS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		al = e
		am = n
		an = r
		ao = S
		ap = T
		aq = U
		ar = 0
		goto c
	}
	ab = y
	goto u
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d = bw
	aG = by
	aH = bx
	goto O
i:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aM
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	y = 0
	goto b
P:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	X = bF
	goto Q
R:
	if d&1 != 0 {
		goto aa
	}
	if d == 0 {
		goto e
	}
	if d&2 != 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&31 != 10 {
		goto e
	}
	y = d
	goto b
aa:
	y = d
	goto b
e:
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = bI + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	Y = aI
	Z = bJ
	goto S
T:
	m.StepsLeft = b - 1
	bL = Fn4069(m, d, 16815153, 3233, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aL = Y
		aM = 0
		goto i
	}
	f = bL
	goto U
V:
	if f&1 == 0 {
		goto ab
	}
ac:
	bP = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(bP+8))) = Z
	y = f
	goto b
f:
	goto W
ab:
	if f == 0 {
		goto f
	}
	if f&2 != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO&31 != 10 {
		goto f
	}
	goto ac
X:
	m.StepsLeft = b - 1
	Fn4070(m, d, 16815153, 16786030, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bR = m.G1
	if bR == aK {
		aL = f
		aM = aK
		goto i
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN))) = ab
	aO = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k&aO != 0 {
		goto ad
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad&8192 != 0 {
		goto ae
	}
	ae = -1
af:
	if ad&16384 == 0 {
		goto ag
	}
	af = int32(uint32(ad)>>15) & 7
	ag = ae
	g = k + 8
j:
	o = af << 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(g+o) {
		goto ai
	}
aj:
	aR = 0
	if o == aR {
		goto ak
	}
	if o != 0 {
		goto al
	}
	z = 0
am:
	h = o
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+g-1))))
	if b7 != 0 {
		goto ao
	}
	aS = h - 1
	if aS != 0 {
		h = aS
		goto an
	}
	A = 0
k:
	aT = 8 - A
	if aT == 0 {
		p = z
		goto g
	}
	base.MemoryFill(m, A+c, int32(0), aT)
	p = z
g:
	aU = 31
	aV = p >> (uint(aU) % 32)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = int32(uint32(p) >> (uint(aU) % 32))
	B = aX
	t = base.B2i32(1 < uint32(aV^p-aV)) | base.B2i32(7 < uint32(aW))
	C = aW
	D = base.B2i32(aX == n)
	goto w
ad:
	aP = 1
	ac = k >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k>>(uint(aP)%32) ^ ac - ac
	af = aO
	ag = ac | aP
	g = c + 8
	goto j
ae:
	ae = 1
	goto af
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	af = b4
	ag = ae
	g = b5
	goto j
ai:
	aQ = o - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(g+aQ)))
	if b6 == 0 {
		o = aQ
		goto ah
	}
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	p = aR
	goto g
al:
	z = ag
	goto am
ap:
	cu = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	p = z << 1
	goto g
ao:
	if 8 < uint32(h) {
		goto ap
	}
	if h == 0 {
		A = h
		goto k
	}
	base.MemoryCopy(m, c, g, h)
	A = h
	goto k
x:
	if D != 0 {
		F = e
		G = t
		goto C
	}
	aY = base.B2i32(t == 0)
	if t == 0 {
		H = e
		ai = aY
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[34]))
	E = b9
	ah = aY
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, E, 16840596, 0)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cb = m.G1
	if cb == aZ {
		al = E
		am = n
		an = B
		ao = ah
		ap = C
		aq = D
		ar = aZ
		goto c
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ce = base.B2i32(G == 0)
	if G == 0 {
		H = F
		ai = ce
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cf&32 != 0 {
		goto aq
	}
	a0 = -1
ar:
	i = a0
	goto a
aq:
	a0 = 1
	goto ar
E:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = n ^ B
	ak = C<<27 | int32(uint32(a1)>>5)
	I = a1 & 31
	goto F
G:
	m.StepsLeft = b - 1
	ci = Fn1634(m, H, aj, ak, I)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		al = H
		am = aj
		an = ak
		ao = I
		ap = C
		aq = D
		ar = 2
		goto c
	}
	a2 = ci
	goto H
I:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
}
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, H, p, c, q, r, ak, al, am, I, J, s, an, g, K, t int32
	var ao, ap, aq, L, ar, N, O, P, d, u, v, as, at, au, Q, R int32
	var w, av, h, S, e, aw, ax, T, ay, x, U, y, az, V, aA, W int32
	var X, aB, z, Y, Z, f, A, B, aC, aD, aE, aa, ab, C, aF, i int32
	var ac, D, aG, aH, aI, ad, aJ, ae, af, ag, E, j, F, aK, aL, aM int32
	var ah, ai, G, aN, k, aO, aj, aP, l, n int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p != 46 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 46
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar + L
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P-58)&255) < 246 {
		l = N
		goto a
	}
	d = P
	u = O
	v = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((d-58)&255) <= 245 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d)
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	R = 0
o:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = av
	u = w
	v = R
	goto m
b:
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - 1
	n = o
	goto b
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = aP
	goto a
d:
	if e&223 != 69 {
		D = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + T
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = ay + T
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch y - 43 {
	case 0, 2:
		goto p
	default:
		z = y
		Y = U
		Z = x
	}
q:
	if uint32((z-58)&255) < 246 {
		l = Z
		goto a
	}
	f = z
	A = Y
	B = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((f-58)&255) <= 245 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = aE
	ab = 0
t:
	C = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = aF
	A = C
	B = ab
	goto r
k:
	if uint32((p-58)&255) < 246 {
		n = o
		goto b
	}
	c = p
	q = H
	r = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((c-58)&255) <= 245 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = am
	J = 0
w:
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c = an
	q = s
	r = J
	goto u
f:
	if t&255 != 46 {
		e = t
		goto d
	}
	goto l
g:
	g = q - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 95 {
		g = g - 1
		goto x
	}
	t = K
	goto f
y:
	if r == 0 {
		t = c
		goto f
	}
	goto g
v:
	if c&255 != 95 {
		goto y
	}
	if r == 0 {
		I = q
		J = 1
		goto w
	}
	if l1 == 0 {
		goto g
	}
	n = o
	goto b
h:
	h = u - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 95 {
		h = h - 1
		goto z
	}
	e = S
	goto d
A:
	if l1 != 0 {
		goto c
	}
	goto h
B:
	if v == 0 {
		e = d
		goto d
	}
	goto h
n:
	if d&255 != 95 {
		goto B
	}
	if v != 0 {
		goto A
	}
	Q = u
	R = 1
	goto o
e:
	if D&255 != 47 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 47
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + ad
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) < 246 {
		l = ae
		goto a
	}
	E = af
	j = ag
	F = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((j-58)&255) <= 245 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(j)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aM
	ai = 0
F:
	G = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E = G
	j = aN
	F = ai
	goto D
p:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + V
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aA + V
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = aB
	Y = X
	Z = W
	goto q
i:
	i = A - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 95 {
		i = i - 1
		goto G
	}
	D = ac
	goto e
H:
	if B == 0 {
		D = f
		goto e
	}
	goto i
s:
	if f&255 != 95 {
		goto H
	}
	if B == 0 {
		aa = A
		ab = 1
		goto t
	}
	if l1 == 0 {
		goto i
	}
	goto c
C:
	m.StepsLeft = b
	return 1
j:
	k = E - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 1
	if aO == 95 {
		k = k - aj
		goto I
	}
	n = aj
	goto b
J:
	if l1 != 0 {
		goto c
	}
	goto j
K:
	if F != 0 {
		goto j
	}
	m.StepsLeft = b
	return 1
E:
	if j&255 != 95 {
		goto K
	}
	if F != 0 {
		goto J
	}
	ah = E
	ai = 1
	goto F
}
func Fn1905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, ba, bb, bc int32
	var bd, ae, be, bf, bg, bh, bi, n, bj, bk, bl, bm, af, f, ag, o int32
	var bn, bo, bp, bq, br, bs, bt, p, bu, bv, ah, q, g, bw, h, bx int32
	var ai, aj, by, bz, I, bA, ak, r, bB, bC, s, t, bD, al, bE, bF int32
	var bG, bH, bI, i, bJ, bK, bL, bM, bN, u, v, w, J, am, bO, bP int32
	var bQ, bR, bS, bT, bU, K, bV, bW, L, x, y, bX, z, bY, an, ao int32
	var bZ, b0, N, b1, O, b2, b3, ap, b4, aq, ar, b5, as, at, b6, b7 int32
	var b8, b9, ca, cb, j, cc, cd, ce, au, av, cf, aw, ax, A, ay, cg int32
	var az, P, Q, ch, ci, B, cj, ck, cl, cm, cn, co, aA, cp, cq, C int32
	var R, cr, cs, ct, cu, cv, cw, cx, cy, aB, cz, cA, cB, cC, cD, S int32
	var cE, cF, cG, D, aC, c, cH, cI, cJ, cK, cL, cM, cN, aD, cO, cP int32
	var E, cQ, F, cR, aE, G, cS, T, e, aF, aG, aH, aI, U, aJ, aK int32
	var aL, V, aM, aN, cT, k, aO, W, cU, aP, cV, cW, aQ, cX, cY, cZ int32
	var c0, c1, c2, c3, X, c4, c5, c6, aR, c7, Y, c8, aS, c9, da, db int32
	var dc, dd, de, aT, df, dg, dh, Z, di, aU, aV, dj, aa, ab, ac, ad int32
	var dk, dl, dm, dn, do, dp, H, dq, dr, ds, aW, dt, aX, du, dv, dw int32
	var dx, dy, dz, aY, dA, dB, dC, dD, dE int32
	d = 0
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	l = l0
j:
	a6 = m.G1
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	ae = 0
l:
	if base.B2i32(a6 == 0)|base.B2i32(ae == 0) != 0 {
		goto m
	}
	aX = l
n:
	du = m.G1
	if du == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto j
p:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + aY
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = l
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + aY
	m.StepsLeft = b
	return 0
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = bd
	goto l
m:
	be = m.G1
	if be == 2 {
		goto q
	}
	af = d
	f = l
	ag = d
	o = d
r:
	bn = m.G1
	if bn == 2 {
		goto s
	}
	p = d
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	q = af
	g = ag
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	h = q
x:
	bx = m.G1
	ai = 0
	if base.B2i32(bx == ai)|base.B2i32(p == ai) != 0 {
		goto y
	}
	I = f
z:
	bA = m.G1
	if bA == 0 {
		ax = h
		A = I
		ay = o
		goto A
	}
	ak = h
	r = I
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	s = ak
	t = o
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(p == 1) != 0 {
		goto E
	}
	aw = r
F:
	ax = s
	A = aw
	ay = t
A:
	cg = m.G1
	if cg == 0 {
		goto G
	}
	P = ax
	Q = ay
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	B = P
J:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	aU = B
L:
	aV = aU
M:
	dj = m.G1
	if dj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		goto p
	}
	aX = aW
	goto n
q:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = bm
	f = bj
	ag = bk
	o = bl
	goto r
c:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ad
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aW = 0
	goto e
s:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	p = bt
	goto t
u:
	bv = m.G0
	ah = bv - 16
	m.G0 = ah
	q = 0
	g = ah
	goto v
w:
	if q != 0 {
		ak = q
		r = f
		goto B
	}
	h = g + 12
	goto x
y:
	aj = 1
	m.StepsLeft = b - 1
	by = Fn7168(m, f, h, 18760084, 18760088, aj)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == aj {
		aa = h
		ab = f
		ac = o
		ad = 0
		goto c
	}
	I = by
	goto z
C:
	bC = *(*int32)(unsafe.Add(a, _consts[35]))
	s = g + 12
	t = bC
	goto D
E:
	al = 0
	bE = m.G1
	if bE == 2 {
		goto O
	}
	u = r
	v = s
	w = 18760084
	J = t
	am = al
P:
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	K = al
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	x = J
	y = am
T:
	bX = m.G1
	if bX == 0 {
		goto U
	}
	z = x
V:
	bY = m.G1
	an = 0
	if base.B2i32(bY == an)|base.B2i32(K == an) != 0 {
		goto W
	}
	N = z
X:
	b1 = m.G1
	if b1 == 0 {
		ar = N
		goto Y
	}
	O = N
Z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(K == 1) != 0 {
		goto aa
	}
	aq = O
ab:
	ar = aq
Y:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	cf = m.G1
	if cf == av {
		aa = s
		ab = r
		ac = t
		ad = av
		goto c
	}
	aw = au
	goto F
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = bJ
	v = bN
	w = bK
	J = bL
	am = bM
	goto P
g:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 20
	au = 0
	goto f
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	K = bU
	goto R
S:
	bW = m.G0
	L = bW - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	x = 0
	y = L
	goto T
U:
	if x != 0 {
		O = x
		goto Z
	}
	z = y + 12
	goto V
W:
	ao = 0
	m.StepsLeft = b - 1
	bZ = Fn7168(m, u, v, w, z, ao)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		as = z
		at = ao
		goto g
	}
	N = bZ
	goto X
aa:
	m.StepsLeft = b - 1
	b3 = Fn7184(m, u, v, w)
	a = m.M
	b = m.StepsLeft
	ap = 1
	b4 = m.G1
	if b4 == ap {
		as = O
		at = ap
		goto g
	}
	aq = b3
	goto ab
ac:
	m.G0 = y + 16
	au = ar
	goto f
G:
	az = -1
	P = az
	Q = base.B2i32(A != az)
	goto H
I:
	if Q != 0 {
		ci = *(*int32)(unsafe.Add(a, _consts[37]))
		B = ci
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	aV = P
	goto M
K:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	C = B
	R = A
ae:
	cr = m.G1
	cs = m.G1
	if cs == 2 {
		goto af
	}
	aB = 0
ag:
	if base.B2i32(cr == 0)|base.B2i32(aB == 0) != 0 {
		goto ah
	}
	Y = C
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	di = m.G1
	if di == 1 {
		aa = B
		ab = A
		ac = Q
		ad = 2
		goto c
	}
	aU = Z
	goto L
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = cq
	R = cp
	goto ae
ak:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = R
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = C
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	Z = 0
	goto d
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aB = cy
	goto ag
ah:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	D = R
	aC = d
	c = C
am:
	cH = m.G1
	if cH == 2 {
		goto an
	}
	aD = d
ao:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	W = aC
aq:
	cU = m.G1
	aP = 0
	if base.B2i32(cU == aP)|base.B2i32(aD == aP) != 0 {
		goto ar
	}
	aQ = D
as:
	cX = m.G1
	if cX == 0 {
		aR = aQ & 65535
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		goto ak
	}
	Y = aR
	goto ai
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	cF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	D = cE
	aC = cG
	c = cF
	goto am
at:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = D
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	aR = 0
	goto h
an:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aD = cN
	goto ao
ap:
	if c&3 == 0 {
		e = c
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cP == 0 {
		goto au
	}
	E = c + 1
	if E&3 == 0 {
		e = E
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cQ == 0 {
		k = E
		goto b
	}
	F = c + 2
	if F&3 == 0 {
		e = F
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cR == 0 {
		k = F
		goto b
	}
	aE = 3
	G = c + aE
	if G&aE == 0 {
		e = G
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cS == 0 {
		k = G
		goto b
	}
	T = c + 4
	if T&3 != 0 {
		k = T
		goto b
	}
	e = T
a:
	aF = e - 5
	aG = e - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	U = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = U
		goto av
	}
	aL = aI
	V = U
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cT != 0 {
		aL = aN
		V = V + aM
		goto aw
	}
	k = aN
b:
	aO = k - c
ax:
	W = aO
	goto aq
au:
	aO = 0
	goto ax
ar:
	m.StepsLeft = b - 1
	cV = m.Wasi_snapshot_preview1.Path_remove_directory(m, D, c, W)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto at
	}
	aQ = cV
	goto as
aj:
	aS = 0
	if Y == aS {
		Z = aS
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Y
	Z = -1
	goto d
N:
	m.G0 = g + 16
	aW = aV
	goto e
o:
	m.StepsLeft = b
	return aX
}
func Fn1959(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bn, bo, bp, bq, br, u, bs, bt, bu, bv, bw, c, aA, aB, ac int32
	var B, bx, by, bz, bA, bB, bC, bD, f, bE, bF, aC, bG, C, d, bH int32
	var D, bI, aD, o, bJ, bK, bL, bM, bN, p, bO, bP, bQ, bR, bS, bT int32
	var ad, aE, aF, aG, aH, aI, bU, bV, bW, bX, bY, bZ, b0, aJ, b1, aK int32
	var aL, b2, b3, v, aM, w, x, b4, b5, aN, aO, b6, b7, ae, aP, b8 int32
	var af, ag, ah, b9, ca, aQ, cb, aR, ai, aj, cc, aS, cd, ce, cf, cg int32
	var ch, ci, cj, ck, aT, cl, aU, cm, cn, co, cp, cq, cr, q, cs, ct int32
	var cu, cv, aV, cw, cx, aW, E, e, cy, aX, y, F, cz, r, cA, cB int32
	var aY, cC, G, cD, cE, aZ, a0, a1, H, I, cF, cG, J, cH, K, cI int32
	var a2, L, cJ, ak, s, a3, a4, a5, a6, al, a7, a8, a9, am, ba, bb int32
	var cK, z, bc, an, N, O, P, cL, cM, cN, g, cO, ao, cP, cQ, bd int32
	var cR, be, cS, cT, bf, Q, R, cU, cV, cW, cX, bg, cY, cZ, bh, ap int32
	var c0, bi, c1, S, T, U, c2, c3, V, c4, c5, c6, bj, aq, ar, as int32
	var c7, c8, W, X, c9, da, db, at, au, Y, av, aw, dc, dd, Z, aa int32
	var de, df, dg, ax, bk, ab, bl, bm, dh, di, ay, az, dj, dk, dl, h int32
	var i, j, k, l, n, dm, dn, do, dp, dq, dr, A, ds, dt, du int32
	_ = cd
	t = 0
	bn = m.G1
	if bn == 2 {
		goto j
	}
	c = l0
	aA = t
	aB = t
	ac = t
	B = t
k:
	bx = m.G1
	if bx == 2 {
		goto l
	}
	f = t
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	C = aA
	d = aB
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	D = C
q:
	bI = m.G1
	aD = 0
	if base.B2i32(bI == aD)|base.B2i32(f == aD) != 0 {
		goto r
	}
s:
	aV = D
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	E = aV
	e = ac
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	y = E
	F = B
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	r = F
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	G = y
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	a1 = G
D:
	H = a1
	I = r
f:
	cF = m.G1
	if cF == 0 {
		goto E
	}
	O = H
	P = I
F:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	g = O
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	Q = e
	R = P
J:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	S = g
	T = Q
	U = R
g:
	c2 = m.G1
	if c2 == 0 {
		goto N
	}
	V = c
O:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	c6 = m.G1
	if c6 == 0 {
		goto R
	}
	bj = V
	aq = S
	ar = T
	as = U
S:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	W = bj
	X = d
U:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	at = W
	au = aq
	Y = X
	av = ar
	aw = as
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	Z = at
	aa = Y
aa:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
ac:
	dg = m.G1
	if dg == 0 {
		goto ad
	}
	ax = Z
	bk = au
	ab = aa
	bl = av
	bm = aw
ae:
	dh = m.G1
	if dh == 0 {
		goto af
	}
	ay = ax
	az = ab
ag:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 7) != 0 {
		goto ah
	}
ai:
	dl = m.G1
	if dl == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bs
	aA = bw
	aB = bt
	ac = bu
	B = bv
	goto k
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = n
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 20
	m.StepsLeft = b
	return 0
l:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto m
n:
	bF = m.G0
	aC = bF + -64
	m.G0 = aC
	bG = *(*int32)(unsafe.Add(a, _consts[38]))
	C = bG
	d = aC
	goto o
p:
	if C != 0 {
		aV = C
		goto t
	}
	D = d + 56
	goto q
r:
	o = 0
	bJ = m.G1
	if bJ == 2 {
		goto ak
	}
	ad = D
	aE = o
	aF = o
	aG = o
	aH = o
	aI = o
al:
	bU = m.G1
	if bU == 2 {
		goto am
	}
	aJ = o
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	v = aE
	aM = aF
	w = aH
	x = aI
ap:
	b4 = m.G1
	if b4 == 0 {
		goto aq
	}
	af = v
	ag = aM
	ah = x
ar:
	b9 = m.G1
	if b9 == 0 {
		goto as
	}
	ai = ag
	aj = aG
at:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(aJ == aS) != 0 {
		goto au
	}
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
h:
	cj = m.G1
	if cj == 0 {
		goto ax
	}
b:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
i:
	cv = m.G1
	if cv == 1 {
		h = c
		i = D
		j = d
		k = ac
		l = B
		n = 0
		goto a
	}
	goto s
ak:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ad = bO
	aE = bP
	aF = bQ
	aG = bT
	aH = bR
	aI = bS
	goto al
az:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aj
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	goto i
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aJ = b0
	goto an
ao:
	aK = *(*int32)(unsafe.Add(a, _consts[18]))
	aL = aK + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b3 = *(*int32)(unsafe.Add(a, _consts[38]))
	v = b3
	aM = aL
	w = aK
	x = b2
	goto ap
aq:
	if v == 0 {
		goto aA
	}
	if v != x {
		ae = v
		goto e
	}
	goto b
e:
	aP = w + 45
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	af = ae
	ag = base.B2i32(b8 != 1)
	ah = aP
	goto ar
aB:
	aO = aN + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if x == b6 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	ae = b7
	goto e
aA:
	b5 = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if aN != 0 {
		goto aB
	}
	if x != 0 {
		ae = 0
		goto e
	}
	goto b
as:
	if ag != 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = ca + 28
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(cb+24)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41]))) = 0
	ai = aR + 88
	aj = aQ
	goto at
au:
	m.StepsLeft = b - 1
	cd = Fn7107(m, ai)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto az
	}
	goto av
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+24)))
	m.StepsLeft = b - 1
	Fn5658(m, ch+80)
	a = m.M
	b = m.StepsLeft
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ci != 0 {
		goto aC
	}
	goto h
ax:
	*(*int32)(unsafe.Add(a, uint32(w+32))) = af
	goto b
ay:
	aT = w + 36
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cl + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	goto i
u:
	cx = *(*int32)(unsafe.Add(a, _consts[39]))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aW
	E = base.B2i32(c == aW)
	e = cx
	goto v
w:
	if E != 0 {
		S = E
		T = e
		U = B
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, _consts[42]))
	y = aX
	F = base.B2i32(aX == 0)
	goto x
y:
	if F != 0 {
		H = y
		I = F
		goto f
	}
	r = d + 60
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn5182(m, y, c, r)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cC = m.G1
	if cC == aY {
		h = c
		i = y
		j = d
		k = e
		l = r
		n = aY
		goto a
	}
	G = cB
	goto B
C:
	cE = base.B2i32(G == 0)
	if G == 0 {
		H = cE
		I = r
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	a0 = base.B2i32(0 <= aZ)
	if 0 <= aZ {
		ax = c
		bk = a0
		ab = d
		bl = e
		bm = r
		goto ae
	}
	a1 = a0
	goto D
E:
	if c&3 == 0 {
		s = c
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cG == 0 {
		goto aD
	}
	J = c + 1
	if J&3 == 0 {
		s = J
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cH == 0 {
		z = J
		goto d
	}
	K = c + 2
	if K&3 == 0 {
		s = K
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cI == 0 {
		z = K
		goto d
	}
	a2 = 3
	L = c + a2
	if L&a2 == 0 {
		s = L
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cJ == 0 {
		z = L
		goto d
	}
	ak = c + 4
	if ak&3 != 0 {
		z = ak
		goto d
	}
	s = ak
c:
	a3 = s - 5
	a4 = s - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 4
	a6 = a3 + a5
	al = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = al
		goto aE
	}
	a9 = a6
	am = al
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 1
	bb = a9 + ba
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if cK != 0 {
		a9 = bb
		am = am + ba
		goto aF
	}
	z = bb
d:
	bc = z - c
aG:
	if 64 <= uint32(bc) {
		S = H
		T = e
		U = I
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[43]))
	N = an + 1
	if 257 <= N {
		bj = c
		aq = an
		ar = e
		as = N
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = N
	O = an
	P = N
	goto F
aD:
	bc = 0
	goto aG
G:
	m.StepsLeft = b - 1
	cM = Fn1953(m, O, c, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		h = c
		i = O
		j = d
		k = e
		l = P
		n = 2
		goto a
	}
	g = cM
	goto H
I:
	if g < 0 {
		at = c
		au = g
		Y = d
		av = e
		aw = P
		goto Y
	}
	ao = g * 12
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[44]))) = e
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cP&1 != 0 {
		goto aH
	}
aI:
	be = g & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
	if be < cS {
		goto aJ
	}
	bf = 0
aK:
	Q = bf
	R = ao + 18588672
	goto J
aH:
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	bd = cQ + 68
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cR | 16777216
	goto aI
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(be*12)+uint32(_consts[45])))
	bf = cT
	goto aK
K:
	m.StepsLeft = b - 1
	Fn1954(m, c, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = c
		i = g
		j = d
		k = Q
		l = R
		n = 3
		goto a
	}
	goto L
M:
	cX = *(*int32)(unsafe.Add(a, uint32(R+4)))
	bg = cX + 68
	cY = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cY | 16777216
	cZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if cZ == 0 {
		goto aL
	}
aM:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
aL:
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	ap = bh + 36
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	bi = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	*(*int32)(unsafe.Add(a, uint32(d+56))) = bi
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if c1 == 0 {
		goto aN
	}
aO:
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(bh+32))) = 0
	goto aO
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	c3 = *(*int32)(unsafe.Add(a, _consts[17]))
	V = c3
	goto O
P:
	m.StepsLeft = b - 1
	Fn2311(m, V, 16805850, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		h = V
		i = S
		j = d
		k = T
		l = U
		n = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 256
	c8 = *(*int32)(unsafe.Add(a, _consts[40]))
	W = c8
	X = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	Fn2311(m, W, 16924790, X)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		h = W
		i = aq
		j = X
		k = ar
		l = as
		n = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = at
	dd = *(*int32)(unsafe.Add(a, _consts[17]))
	Z = dd
	aa = Y + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2311(m, Z, 16805850, aa)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		h = Z
		i = au
		j = aa
		k = av
		l = aw
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(ab)+48)) = ax
	di = *(*int32)(unsafe.Add(a, _consts[17]))
	ay = di
	az = ab + 48
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, ay, 16869201, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		h = ay
		i = bk
		j = az
		k = bl
		l = bm
		n = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2188(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bk, bl, bm, bn, bo, z, bp, bq, br, bs, bt, bu, q, am, D int32
	var an, d, e, bv, bw, bx, by, bz, bA, bB, f, bC, aN, bD, bE, c int32
	var bF, P, bG, ao, bH, E, r, bI, aO, bJ, bK, aP, bL, s, bM, bN int32
	var aQ, bO, bP, ap, Q, bQ, aq, bR, bS, bT, bU, bV, R, bW, bX, bY int32
	var bZ, S, ar, as, at, b0, b1, b2, b3, b4, b5, b6, b7, aR, aS, b8 int32
	var b9, aT, ca, cb, cc, cd, ce, cf, cg, T, ch, ci, cj, aU, ck, aV int32
	var cl, aW, t, u, aX, v, g, aY, cm, A, au, aZ, a0, cn, a1, a2 int32
	var a3, co, w, av, cp, cq, cr, aw, cs, ct, a4, U, V, F, cu, cv int32
	var cw, ax, cx, G, W, a5, x, a6, a7, cy, a8, cz, h, X, B, cA int32
	var a9, cB, cC, cD, ay, cE, ba, cF, bb, bc, cG, cH, az, aA, bd, cI int32
	var cJ, Y, H, Z, I, J, cK, cL, cM, cN, cO, cP, K, cQ, cR, cS int32
	var cT, cU, aa, aB, aC, aD, aE, cV, cW, cX, cY, cZ, c0, c1, c2, be int32
	var c3, c4, bf, c5, c6, c7, c8, c9, da, db, L, dc, dd, de, bg, df int32
	var N, dg, bh, dh, bi, bj, ab, ac, O, ad, ae, af, di, aF, ag, ah int32
	var ai, aj, ak, dj, dk, al, dl, dm, dn, aG, aH, aI, aJ, aK, aL, do int32
	var dp, aM, dq, dr, ds, i, j, k, l, n, o, p, dt, du, dv, dw int32
	var dx, dy, C, dz, dA, dB int32
	y = 0
	bk = m.G1
	if bk == 2 {
		goto h
	}
	q = l0
	am = y
	D = y
	an = y
	d = y
	e = y
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	f = y
k:
	bC = m.G1
	aN = 0
	if base.B2i32(bC == aN)|base.B2i32(f == aN) != 0 {
		goto l
	}
	c = an
m:
	bF = m.G1
	if bF != 0 {
		goto n
	}
	P = base.B2i32(c == 0)
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	E = P
	r = D
q:
	bI = m.G1
	if r != 0 {
		goto r
	}
	aO = 1
s:
	if aO != 0 {
		goto t
	}
	G = q
	W = E
	a5 = r
	x = c
	a6 = d
	a7 = e
u:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	h = a5
	X = a6
	B = a7
w:
	cA = m.G1
	if B != 0 {
		goto x
	}
	a9 = 1
y:
	if a9 != 0 {
		goto z
	}
	ba = G
A:
	cF = m.G1
	if cF == 0 {
		goto B
	}
	Y = ba
	H = W
	Z = h
	I = x
	J = X
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto D
	}
	N = Z
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	bi = Y
	bj = N
G:
	ab = bi
	ac = H
	O = bj
	ad = I
	ae = J
	af = B
b:
	di = m.G1
	if di == 0 {
		goto H
	}
	aF = ab
	ag = ac
	ah = O
	ai = ad
	aj = ae
	ak = af
c:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	al = aF
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 7) != 0 {
		goto K
	}
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	aG = al
	aH = ag
	aI = ah
	aJ = ai
	aK = aj
	aL = ak
d:
	do = m.G1
	if do == 0 {
		goto N
	}
	aM = aG
O:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 8) != 0 {
		goto P
	}
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	br = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	q = bp
	am = bq
	D = bu
	an = br
	d = bs
	e = bt
	goto i
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = p
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
j:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = bB
	goto k
l:
	m.StepsLeft = b - 1
	bD = Fn2338(m, q, 17837204)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = q
		j = am
		k = D
		l = an
		n = d
		o = e
		p = 0
		goto a
	}
	c = bD
	goto m
n:
	P = am
	goto o
p:
	if P != 0 {
		aF = q
		ag = P
		ah = D
		ai = c
		aj = d
		ak = e
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == 10 {
		aF = q
		ag = ao
		ah = D
		ai = c
		aj = d
		ak = e
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c+36)))
	E = ao
	r = base.B2i32(bH == 0)
	goto q
r:
	aO = bI
	goto s
t:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 1) != 0 {
		goto S
	}
	s = E
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	ap = q
	Q = s
V:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto W
	}
	aV = r
X:
	cl = m.G1
	if cl == 0 {
		goto Y
	}
	aW = c
	t = e
Z:
	u = ap
	aX = Q
	v = aV
	g = aW
	aY = d
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	w = aX
	av = aY
ac:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto ad
	}
	aw = av
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
	U = u
	V = g
	F = aw
ag:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	ax = v
ai:
	cx = m.G1
	if cx == 0 {
		u = U
		aX = w
		v = ax
		g = V
		aY = F
		goto aa
	}
	G = U
	W = w
	a5 = ax
	x = V
	a6 = F
	a7 = t
	goto u
S:
	m.StepsLeft = b - 1
	bK = Fn2338(m, E, 17837288)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bL = m.G1
	if bL == aP {
		i = q
		j = E
		k = r
		l = c
		n = d
		o = e
		p = aP
		goto a
	}
	s = bK
	goto T
U:
	bN = base.B2i32(s == 0)
	if s == 0 {
		aG = bN
		aH = s
		aI = r
		aJ = c
		aK = d
		aL = e
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = base.B2i32(aQ == 10)
	if aQ == 10 {
		aG = bO
		aH = s
		aI = r
		aJ = c
		aK = d
		aL = e
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ap = 0
	Q = bP
	goto V
W:
	aq = 0
	bR = m.G1
	if bR == 2 {
		goto aj
	}
	S = Q
	ar = 3025
	as = aq
	at = aq
ak:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto al
	}
	aR = aq
am:
	if base.B2i32(b0 == 0)|base.B2i32(aR == 0) != 0 {
		goto an
	}
	aT = S
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ck = m.G1
	if ck == 1 {
		i = ap
		j = Q
		k = r
		l = c
		n = d
		o = e
		p = 2
		goto a
	}
	aV = aU
	goto X
aj:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bW
	ar = bX
	as = bY
	at = bZ
	goto ak
aq:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aS
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 16
	aU = 0
	goto e
al:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aR = b7
	goto am
an:
	aS = 0
	m.StepsLeft = b - 1
	b8 = Fn6174(m, S, ar, as, at, 10, aS)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	aT = b8
	goto ao
ap:
	aU = aT
	goto e
Y:
	aW = 0
	t = c + 36
	goto Z
ab:
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au&8192 == 0 {
		goto ar
	}
	a1 = base.B2i32(uint32(int32(uint32(au)>>15)&127) <= uint32(g))
	if uint32(int32(uint32(au)>>15)&127) <= uint32(g) {
		ab = u
		ac = A
		O = v
		ad = g
		ae = a1
		af = t
		goto b
	}
	a2 = a1
	a3 = A + 8
as:
	co = *(*int32)(unsafe.Add(a, uint32(a3+u)))
	w = co
	av = a2
	goto ac
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a0 = base.B2i32(aZ <= g)
	if aZ <= g {
		ab = u
		ac = A
		O = v
		ad = g
		ae = a0
		af = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(A+16)))
	a2 = a0
	a3 = cn
	goto as
ad:
	m.StepsLeft = b - 1
	cq = Fn2338(m, w, 17837324)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = u
		j = w
		k = v
		l = g
		n = av
		o = t
		p = 3
		goto a
	}
	aw = cq
	goto ae
af:
	ct = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if a4 != 0 {
		U = u + 4
		V = g + 1
		F = a4
		goto ag
	}
	m.StepsLeft = b
	return 2
ah:
	m.StepsLeft = b - 1
	cv = m.T0[F].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = U
		j = w
		k = v
		l = V
		n = F
		o = t
		p = 4
		goto a
	}
	ax = cv
	goto ai
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(x+40)))
	cz = *(*int32)(unsafe.Add(a, uint32(x+8)))
	h = cz
	X = a8
	B = base.B2i32(a8 == 0)
	goto w
x:
	a9 = cA
	goto y
z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 5) != 0 {
		goto at
	}
	ay = G
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	ba = ay
	goto A
at:
	m.StepsLeft = b - 1
	cC = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, W, h, G)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		i = G
		j = W
		k = h
		l = x
		n = X
		o = B
		p = 5
		goto a
	}
	ay = cC
	goto au
av:
	m.StepsLeft = b
	return ay
B:
	if h == 0 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc&8192 != 0 {
		goto ax
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(h+16)))
	az = cG
	aA = cH
f:
	bd = x + 32
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	cJ = *(*int32)(unsafe.Add(a, uint32(x+44)))
	Y = aA
	H = az
	Z = cI
	I = cJ
	J = bd
	goto C
aw:
	bb = 0
	az = bb
	aA = bb
	goto f
ax:
	az = int32(uint32(bc)>>15) & 127
	aA = h + 8
	goto f
D:
	cL = m.G1
	if cL == 2 {
		goto ay
	}
	aa = Z
	aB = 3457
	aC = H
	aD = Y
	aE = I
az:
	cV = m.G1
	cW = m.G1
	if cW == 2 {
		goto aA
	}
	be = 0
aB:
	if base.B2i32(cV == 0)|base.B2i32(be == 0) != 0 {
		goto aC
	}
	bf = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	df = m.G1
	if df == 1 {
		i = Y
		j = H
		k = Z
		l = I
		n = J
		o = B
		p = 6
		goto a
	}
	N = bg
	goto E
ay:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aa = cQ
	aB = cR
	aC = cS
	aD = cT
	aE = cU
	goto az
aF:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aE
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bg = 0
	goto g
aA:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	be = c2
	goto aB
aC:
	m.StepsLeft = b - 1
	c3 = Fn6174(m, aa, aB, aC, aD, 10, aE)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aF
	}
	bf = c3
	goto aD
aE:
	bg = bf
	goto g
F:
	bh = base.B2i32(N != 10)
	if N != 10 {
		ab = bh
		ac = H
		O = N
		ad = I
		ae = J
		af = B
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	bi = bh
	bj = dh
	goto G
H:
	m.StepsLeft = b
	return O
I:
	dk = *(*int32)(unsafe.Add(a, _consts[17]))
	al = dk
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, al, 16810173, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = al
		j = ag
		k = ah
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dp = *(*int32)(unsafe.Add(a, _consts[17]))
	aM = dp
	goto O
P:
	m.StepsLeft = b - 1
	Fn2311(m, aM, 16810117, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = aM
		j = aH
		k = aI
		l = aJ
		n = aK
		o = aL
		p = 8
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, e, J, p, as, K, L, q, n, h, i, j, a6, a7, a8 int32
	var a9, ba, bb, bc, o, bd, be, bf, bg, N, bh, bi, bj, at, bk, bl int32
	var au, O, bm, av, bn, bo, P, bp, aw, bq, br, bs, Q, R, bt, bu int32
	var ax, bv, aa, bw, g, ab, ac, E, bx, by, bz, k, bA, S, bB, F int32
	var ay, ad, r, s, ae, bC, az, bD, bE, bF, bG, bH, bI, bJ, aA, bK int32
	var bL, bM, bN, bO, bP, bQ, aB, bR, bS, T, bT, aC, aD, bU, bV, aE int32
	var bW, bX, bY, bZ, b0, b1, aF, b2, b3, b4, b5, b6, aG, b7, G, b8 int32
	var aH, H, U, aI, l, I, b9, aJ, ca, cb, aK, cc, V, cd, ce, cf int32
	var cg, ch, ci, W, cj, ck, cl, cm, af, X, ag, ah, cn, co, cp, cq int32
	var cr, cs, ct, aL, cu, cv, cw, aM, aN, cx, cy, aO, cz, cA, cB, cC int32
	var cD, cE, cF, Y, cG, cH, cI, aP, cJ, ai, cK, aj, ak, al, am, an int32
	var ao, ap, aq, cL, cM, ar, cN, cO, cP, Z, cQ, t, u, v, w, x int32
	var y, z, A, B, C, D, cR, cS, cT, cU, cV, cW, d, cX, cY, cZ int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	e = l0
	J = l1
	p = l2
	as = f
	K = f
	L = f
	q = f
	n = f
	h = f
	i = f
	j = f
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	o = f
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	N = as
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	O = N
m:
	bm = m.G1
	av = 0
	if base.B2i32(bm == av)|base.B2i32(o == av) != 0 {
		goto n
	}
	P = O
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	Q = K
	R = L
q:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
	aa = p
s:
	bw = m.G1
	if bw == 0 {
		Z = aa
		goto b
	}
	g = aa
	ab = P
	ac = Q
	E = R
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	k = ac
v:
	bA = m.G1
	if bA != 0 {
		goto w
	}
	S = base.B2i32(k == 0)
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	ad = S
	r = E
	s = q
	ae = n
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(o == 3) != 0 {
		goto A
	}
	G = i
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aH = k
	H = h
	U = j
D:
	aI = ad
	l = aH
	I = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	V = aI
G:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 4) != 0 {
		goto H
	}
	ai = V
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	aj = ai
	ak = l
	al = r
	am = s
	an = I
	ao = H
	ap = G
	aq = U
c:
	cL = m.G1
	if cL == 0 {
		goto K
	}
	ar = e
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 5) != 0 {
		goto M
	}
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	Z = g
b:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 44
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aV
	J = a5
	p = aW
	as = aX
	K = aY
	L = aZ
	q = a0
	n = a1
	h = a2
	i = a4
	j = a3
	goto g
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = D
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 44
	m.StepsLeft = b
	return 0
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	o = bc
	goto i
j:
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bg = Fn6142(m, bf)
	a = m.M
	b = m.StepsLeft
	N = base.B2i32(bg != 0)
	goto k
l:
	if N != 0 {
		g = p
		ab = N
		ac = K
		E = L
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	at = Fn6153(m, bj)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto Q
	}
	au = 0
R:
	O = au
	goto m
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	au = bl
	goto R
n:
	m.StepsLeft = b - 1
	bn = Fn5587(m, O)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		t = e
		u = p
		v = O
		w = K
		x = L
		y = q
		z = n
		A = h
		B = i
		C = j
		D = 0
		goto a
	}
	P = bn
	goto o
p:
	if 0 < e {
		goto S
	}
	aw = 1542
T:
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	bs = Fn6141(m, br)
	a = m.M
	b = m.StepsLeft
	Q = bs
	R = aw
	goto q
S:
	aw = 1541
	goto T
r:
	m.StepsLeft = b - 1
	bu = Fn2166(m, p, P, e, J, R, Q)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bv = m.G1
	if bv == ax {
		t = e
		u = p
		v = P
		w = Q
		x = R
		y = q
		z = n
		A = h
		B = i
		C = j
		D = ax
		goto a
	}
	aa = bu
	goto s
u:
	m.StepsLeft = b - 1
	by = Fn2338(m, g, 17837664)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		t = e
		u = g
		v = ab
		w = ac
		x = E
		y = q
		z = n
		A = h
		B = i
		C = j
		D = 2
		goto a
	}
	k = by
	goto v
w:
	S = ab
	goto x
y:
	if S != 0 {
		aj = S
		ak = k
		al = E
		am = q
		an = n
		ao = h
		ap = i
		aq = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ay = base.B2i32(F == 10)
	if F == 10 {
		aj = ay
		ak = k
		al = E
		am = F
		an = n
		ao = h
		ap = i
		aq = j
		goto c
	}
	ad = ay
	r = F + 8
	s = F
	ae = 0
	goto z
A:
	az = 0
	bD = m.G1
	if bD == 2 {
		goto U
	}
	aA = az
V:
	bK = m.G1
	if bK == 2 {
		goto W
	}
	aB = az
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	T = aA
Z:
	bT = m.G1
	aC = 0
	if base.B2i32(bT == aC)|base.B2i32(aB == aC) != 0 {
		goto aa
	}
	aE = T
ab:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		t = e
		u = g
		v = ad
		w = k
		x = r
		y = s
		z = ae
		A = h
		B = i
		C = j
		D = 3
		goto a
	}
	G = aG
	goto B
U:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aA = bJ
	goto V
ad:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aD
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aF
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = T
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aF
	aG = 0
	goto d
W:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aB = bQ
	goto X
Y:
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	T = bS
	goto Z
aa:
	aD = 0
	m.StepsLeft = b - 1
	bU = Fn4359(m, T, aD)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ad
	}
	aE = bU
	goto ab
ac:
	aG = aE
	goto d
C:
	aH = 0
	H = k + 4
	U = s + 16
	goto D
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ&8192 == 0 {
		goto ae
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(l) {
		Z = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	aK = r
af:
	cc = *(*int32)(unsafe.Add(a, uint32(aK+I)))
	V = cc
	goto G
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if ca <= l {
		Z = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = cb
	goto af
H:
	ce = m.G1
	if ce == 2 {
		goto ag
	}
	af = J
	X = V
	ag = e
	ah = 3073
ah:
	cn = m.G1
	if cn == 2 {
		goto ai
	}
	aL = 0
aj:
	cu = m.G1
	if base.B2i32(cu == 0)&base.B2i32(G != 2) != 0 {
		goto ak
	}
al:
	cw = m.G1
	aM = 0
	if base.B2i32(cw == aM)|base.B2i32(aL == aM) != 0 {
		goto am
	}
	aO = X
an:
	cz = m.G1
	if cz == 0 {
		aP = aO
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		t = e
		u = g
		v = V
		w = l
		x = r
		y = s
		z = I
		A = H
		B = G
		C = U
		D = 4
		goto a
	}
	ai = aP
	goto I
ag:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	ck = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(W)+12))
	af = cm
	X = cj
	ag = cl
	ah = ck
	goto ah
ao:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = af
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aP = 0
	goto e
ai:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aL = ct
	goto aj
ak:
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cv - -64))) = G
	goto al
am:
	aN = 0
	m.StepsLeft = b - 1
	cx = Fn6194(m, X, ah, ag, af, aN)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ao
	}
	aO = cx
	goto an
J:
	aI = ai
	l = l + 1
	I = I + 4
	goto E
K:
	cM = *(*int32)(unsafe.Add(a, _consts[17]))
	ar = cM
	goto L
M:
	m.StepsLeft = b - 1
	Fn2311(m, ar, 16826038, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		t = ar
		u = g
		v = aj
		w = ak
		x = al
		y = am
		z = an
		A = ao
		B = ap
		C = aq
		D = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return Z
}
func Fn2330(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bO, bP, bQ, bR, bS, aD, bT, bU, ac, H, bV, bW, bX, bY, bZ int32
	var b0, b1, aE, b2, b3, aF, b4, aG, b5, b6, b7, b8, b9, v, ca, cb int32
	var cc, cd, ce, cf, w, aH, aI, aJ, aK, f, cg, ch, ci, cj, ck, cl int32
	var cm, h, cn, co, r, ad, cp, I, aL, ae, cq, cr, aM, aN, D, cs int32
	var ct, aO, aP, cu, cv, af, aQ, cw, cx, J, aR, cy, aS, aT, K, L int32
	var i, g, cz, aU, cA, cB, c, cC, cD, N, aV, cE, ag, cF, cG, aW int32
	var cH, j, cI, ah, cJ, cK, cL, cM, cN, x, cO, cP, cQ, cR, cS, cT int32
	var s, O, ai, aj, aX, aY, cU, cV, cW, cX, cY, cZ, c0, aZ, c1, c2 int32
	var a0, P, e, c3, a1, a2, c4, a3, ak, al, am, c5, a4, c6, c7, an int32
	var c8, c9, da, ao, db, dc, dd, de, df, dg, dh, y, di, dj, dk, a5 int32
	var dl, a6, dm, Q, dn, a7, do, dp, dq, dr, ds, ap, dt, du, dv, E int32
	var aq, a8, dw, dx, dy, dz, dA, dB, dC, a9, dD, dE, R, dF, ba, bb int32
	var dG, dH, bc, dI, bd, dJ, dK, dL, dM, dN, dO, ar, dP, dQ, dR, be int32
	var dS, bf, dT, dU, S, dV, as, dW, dX, dY, dZ, d0, z, d1, d2, d3 int32
	var d4, d5, d6, t, T, at, U, bg, bh, d7, d8, d9, ea, eb, ec, ed int32
	var bi, ee, ef, bj, V, d, eg, bk, bl, eh, bm, au, av, aw, ei, bn int32
	var ej, ek, ax, el, em, en, ay, eo, ep, eq, er, es, et, eu, A, ev int32
	var ew, ex, bo, ey, bp, ez, W, eA, bq, eB, eC, eD, eE, eF, az, eG int32
	var eH, eI, F, aA, br, eJ, eK, eL, eM, eN, eO, eP, bs, eQ, eR, X int32
	var eS, bt, bu, eT, eU, bv, eV, bw, eW, eX, eY, eZ, e0, e1, aB, e2 int32
	var e3, e4, bx, e5, aC, e6, e7, e8, by, e9, fa, Y, fb, bz, bA, bB int32
	var B, Z, bC, fc, fd, fe, aa, G, ff, fg, fh, bD, ab, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, fi, fj, fk, fl, fm, fn, fo, k, l, n int32
	var o, p, q, fp, fq, fr, fs, ft, fu, C, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, bN, fG, fH, fI int32
	_ = fm
	u = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	ac = l0
	H = l1
l:
	bV = m.G1
	if bV == 2 {
		goto m
	}
	aE = u
n:
	b2 = m.G1
	if b2 == 0 {
		goto o
	}
p:
	b4 = m.G1
	aG = 0
	if base.B2i32(b4 == aG)|base.B2i32(aE == aG) != 0 {
		goto q
	}
r:
	fz = m.G1
	if fz == 0 {
		goto s
	}
	m.StepsLeft = b
	return
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 8
	bS = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ac = bT
	H = bU
	goto l
t:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ac
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = H
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	m.StepsLeft = b
	return
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aE = b1
	goto n
o:
	b3 = m.G0
	aF = b3 - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = H
	goto p
q:
	b5 = m.G1
	if b5 == 2 {
		goto u
	}
	w = ac
	aH = u
	aI = u
	aJ = u
	aK = u
	f = H
v:
	cg = m.G1
	if cg == 2 {
		goto w
	}
	h = u
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	K = aH
	L = aI
	i = aJ
	g = aK
z:
	cz = m.G1
	aU = 0
	if base.B2i32(cz == aU)|base.B2i32(h == aU) != 0 {
		goto A
	}
	c = K
B:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto C
	}
	N = base.B2i32(c == 0)
D:
	if N != 0 {
		goto E
	}
	aV = 1
F:
	if aV == 0 {
		goto b
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
	aW = N
H:
	cH = m.G1
	if cH != 0 {
		goto I
	}
	j = i + 16
J:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	a6 = w
L:
	dm = m.G1
	if dm != 0 {
		goto M
	}
	Q = i + 16
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	bf = Q
P:
	dT = m.G1
	if dT == 0 {
		goto Q
	}
	S = bf
R:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bp = S
T:
	ez = m.G1
	if ez != 0 {
		goto U
	}
	W = i + 16
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
	aC = W
X:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
	by = aC
Z:
	e9 = m.G1
	if e9 == 0 {
		goto aa
	}
	Y = by
ab:
	fb = m.G1
	if fb == 0 {
		goto ac
	}
	bz = j
	bA = g
ad:
	bB = Y
	B = bz
	Z = bA
	bC = f
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if fc == 0 {
		goto af
	}
	aa = bB
	G = bC
ag:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	fh = m.G1
	if fh == 0 {
		goto aj
	}
	bG = aa
	bH = B
	bI = Z
ak:
	bJ = bG
	bK = bH
	bL = bI
	bM = G
al:
	fi = m.G1
	if fi == 0 {
		goto am
	}
an:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
b:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
d:
	fy = m.G1
	if fy == 1 {
		goto t
	}
	goto r
u:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 24
	b9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = ca
	aH = cd
	aI = cb
	aJ = cc
	aK = ce
	f = cf
	goto v
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = q
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 24
	goto d
w:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	h = cm
	goto x
y:
	co = m.G0
	r = co - 272
	m.G0 = r
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	if cp == ad {
		goto aq
	}
	I = r + 12
	aL = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	cr = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aM = cq + cr<<2
	aN = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if uint32(aN) < uint32(aM) {
		goto ar
	}
as:
	if I == 0 {
		J = aL
		goto c
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	aR = aP
at:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = cy
	aT = aR
au:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = -1
	K = r + 8
	L = aS
	i = r
	g = aT
	goto z
aq:
	aS = ad
	aT = 0
	goto au
c:
	aR = J
	goto at
av:
	if I != 0 {
		goto aw
	}
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	m.StepsLeft = b - 1
	af = Fn3669(m, cv)
	a = m.M
	b = m.StepsLeft
	if af == 2 {
		J = aL
		goto c
	}
	aQ = af + 12
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if cw&32 == 0 {
		J = aQ
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = cx
	goto c
ar:
	D = aN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D+16)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ct&128 == 0 {
		goto av
	}
	aO = D + 28
	if uint32(aO) < uint32(aM) {
		D = aO
		goto ay
	}
	goto as
aw:
	m.StepsLeft = b - 1
	cu = Fn6551(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	goto ax
A:
	m.StepsLeft = b - 1
	cA = Fn2329(m, g, L, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		k = w
		l = K
		n = L
		o = g
		p = f
		q = 0
		goto a
	}
	c = cA
	goto B
C:
	N = L
	goto D
E:
	aV = cC
	goto F
G:
	ag = 1
	m.StepsLeft = b - 1
	cF = Fn7264(m, 16934878, 6, ag, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ag {
		k = w
		l = c
		n = N
		o = g
		p = f
		q = ag
		goto a
	}
	aW = cF
	goto H
I:
	j = aW
	goto J
K:
	ah = 0
	cJ = m.G1
	if cJ == 2 {
		goto az
	}
	s = j
	O = 256
	ai = w
	aj = f
	aX = ah
	aY = ah
aA:
	cU = m.G1
	if cU == 2 {
		goto aB
	}
	aZ = ah
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	P = aX
	e = aY
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	al = O
	am = P
aG:
	c5 = m.G1
	a4 = 0
	if base.B2i32(c5 == a4)|base.B2i32(aZ == a4) != 0 {
		goto aH
	}
	an = am
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
aK:
	ao = an
e:
	db = m.G1
	if db == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		k = w
		l = c
		n = j
		o = g
		p = f
		q = 2
		goto a
	}
	a6 = a5
	goto L
az:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+20))
	s = cO
	O = cP
	ai = cQ
	aj = cR
	aX = cT
	aY = cS
	goto aA
aM:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = s
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	a5 = 0
	goto f
aB:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aZ = c0
	goto aC
aD:
	c2 = m.G0
	a0 = c2 - 32
	m.G0 = a0
	P = base.B2i32(s == 0)
	e = a0
	goto aE
aF:
	if P == 0 {
		goto aN
	}
	a2 = P
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	c4 = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3215
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a3
	if s != 0 {
		goto aP
	}
	ak = a3
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak
	al = e + 4
	am = a2
	goto aG
aN:
	a1 = -1
	if O <= 0 {
		ao = a1
		goto e
	}
	a2 = a1
	goto aO
aP:
	ak = O - 1
	goto aQ
aH:
	m.StepsLeft = b - 1
	c6 = Fn5164(m, al, ai, aj)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aM
	}
	an = c6
	goto aI
aJ:
	if s == 0 {
		ao = an
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(da)
	goto aK
aL:
	m.G0 = e + 32
	a5 = ao
	goto f
M:
	Q = a6
	goto N
O:
	a7 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	E = Q
	aq = c
	a8 = a7
aS:
	dw = m.G1
	if dw == 2 {
		goto aT
	}
	a9 = a7
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
	R = a8
aW:
	dF = m.G1
	ba = 0
	if base.B2i32(dF == ba)|base.B2i32(a9 == ba) != 0 {
		goto aX
	}
	bc = E
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		k = Q
		l = c
		n = j
		o = g
		p = f
		q = 3
		goto a
	}
	bf = be
	goto P
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	du = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	E = dt
	aq = du
	a8 = dv
	goto aS
a0:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = E
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = R
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	be = 0
	goto g
aT:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a9 = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dE = Fn7293(m, E)
	a = m.M
	b = m.StepsLeft
	R = dE
	goto aW
aX:
	bb = 1
	m.StepsLeft = b - 1
	dG = Fn7264(m, E, bb, R, aq)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bb {
		goto a0
	}
	bc = dG
	goto aY
aZ:
	if bc != R {
		goto a1
	}
	bd = 0
a2:
	be = bd
	goto g
a1:
	bd = -1
	goto a2
Q:
	dU = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	S = i + 16
	goto R
S:
	as = 0
	dW = m.G1
	if dW == 2 {
		goto a3
	}
	t = S
	T = 256
	at = 16957432
	U = i
	bg = as
	bh = as
a4:
	d7 = m.G1
	if d7 == 2 {
		goto a5
	}
	bi = as
a6:
	ee = m.G1
	if ee == 0 {
		goto a7
	}
	V = bg
	d = bh
a8:
	eg = m.G1
	if eg == 0 {
		goto a9
	}
	av = T
	aw = V
ba:
	ei = m.G1
	bn = 0
	if base.B2i32(ei == bn)|base.B2i32(bi == bn) != 0 {
		goto bb
	}
	ax = aw
bc:
	el = m.G1
	if el == 0 {
		goto bd
	}
be:
	ay = ax
h:
	eo = m.G1
	if eo == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ey = m.G1
	if ey == 1 {
		k = S
		l = c
		n = j
		o = g
		p = f
		q = 4
		goto a
	}
	bp = bo
	goto T
a3:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 24
	d0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	d2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	t = d1
	T = d2
	at = d3
	U = d4
	bg = d6
	bh = d5
	goto a4
bg:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aw
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	bo = 0
	goto i
a5:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bi = ed
	goto a6
a7:
	ef = m.G0
	bj = ef - 32
	m.G0 = bj
	V = base.B2i32(t == 0)
	d = bj
	goto a8
a9:
	if V == 0 {
		goto bh
	}
	bl = V
bi:
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	eh = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3215
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bm
	if t != 0 {
		goto bj
	}
	au = bm
bk:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	av = d + 4
	aw = bl
	goto ba
bh:
	bk = -1
	if T <= 0 {
		ay = bk
		goto h
	}
	bl = bk
	goto bi
bj:
	au = T - 1
	goto bk
bb:
	m.StepsLeft = b - 1
	ej = Fn5164(m, av, at, U)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto bg
	}
	ax = ej
	goto bc
bd:
	if t == 0 {
		ay = ax
		goto h
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(en)
	goto be
bf:
	m.G0 = d + 32
	bo = ay
	goto i
U:
	W = bp
	goto V
W:
	bq = 0
	eB = m.G1
	if eB == 2 {
		goto bl
	}
	F = W
	aA = c
	br = bq
bm:
	eJ = m.G1
	if eJ == 2 {
		goto bn
	}
	bs = bq
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	X = br
bq:
	eS = m.G1
	bt = 0
	if base.B2i32(eS == bt)|base.B2i32(bs == bt) != 0 {
		goto br
	}
	bv = F
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = W
		l = c
		n = j
		o = g
		p = f
		q = 5
		goto a
	}
	aC = bx
	goto X
bl:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 12
	eF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(az)))
	eH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	F = eG
	aA = eH
	br = eI
	goto bm
bu:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = X
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	bx = 0
	goto j
bn:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bs = eP
	goto bo
bp:
	m.StepsLeft = b - 1
	eR = Fn7293(m, F)
	a = m.M
	b = m.StepsLeft
	X = eR
	goto bq
br:
	bu = 1
	m.StepsLeft = b - 1
	eT = Fn7264(m, F, bu, X, aA)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == bu {
		goto bu
	}
	bv = eT
	goto bs
bt:
	if bv != X {
		goto bv
	}
	bw = 0
bw:
	bx = bw
	goto j
bv:
	bw = -1
	goto bw
Y:
	m.StepsLeft = b - 1
	e7 = Fn6584(m, 0, c)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		k = aC
		l = c
		n = j
		o = g
		p = f
		q = 6
		goto a
	}
	by = e7
	goto Z
aa:
	fa = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = base.B2i32(fa <= 0)
	goto ab
ac:
	if Y != 0 {
		bJ = Y
		bK = j
		bL = g
		bM = f
		goto al
	}
	bz = 18592000
	bA = 0
	goto ad
af:
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	fe = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aa = fe
	G = fd
	goto ag
ah:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, aa)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		k = aa
		l = c
		n = B
		o = Z
		p = G
		q = 7
		goto a
	}
	goto ai
aj:
	bD = B + 8
	ab = Z + 1
	bE = *(*int32)(unsafe.Add(a, _consts[48]))
	bF = base.B2i32(ab < bE)
	if ab < bE {
		bB = bF
		B = bD
		Z = ab
		bC = G
		goto ae
	}
	bG = bF
	bH = bD
	bI = ab
	goto ak
am:
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	if c == fj {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, _consts[50]))
	if c == fk {
		goto b
	}
	goto an
ao:
	m.StepsLeft = b - 1
	fm = Fn7254(m, c)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		k = bJ
		l = c
		n = bK
		o = bL
		p = bM
		q = 8
		goto a
	}
	goto b
ap:
	m.G0 = i + 272
	goto d
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, d, g, A, h, l, B, i, ak, al, am, an, ao, a5 int32
	var a6, a7, a8, a9, ba, bb, j, bc, bd, Y, c, Z, be, bf, ap, K int32
	var bg, bh, aq, w, L, C, aa, x, bi, bj, bk, bl, bm, bn, ar, as int32
	var v, k, at, au, bo, av, D, bp, bq, br, bs, bt, N, bu, bv, bw int32
	var bx, E, y, aw, ax, by, bz, bA, bB, bC, bD, bE, O, bF, bG, ay int32
	var az, aA, aB, F, ab, aC, bH, aD, bI, bJ, bK, P, bL, aE, aF, bM int32
	var bN, aG, bO, Q, R, bP, bQ, aH, bR, ac, bS, bT, ad, ae, bU, aI int32
	var bV, bW, bX, af, ag, ah, ai, bY, bZ, b0, b1, b2, b3, S, b4, b5 int32
	var b6, b7, b8, b9, ca, aJ, cb, aK, aL, cc, z, cd, ce, cf, cg, T int32
	var ch, aM, ci, cj, ck, U, V, cl, cm, cn, G, H, aN, W, co, cp int32
	var I, J, cq, cr, cs, ct, X, cu, cv, cw, aj, cx, cy, cz, n, o int32
	var p, q, r, s, t, cA, cB, cC, cD, cE, cF, f, cG, cH, cI int32
	var cJ, cK, cL, cM int64
	_ = bV
	u = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	d = l0
	g = l1
	A = l2
	h = l3
	l = l4
	B = l5
	i = l6
	ak = u
	al = u
	am = u
	an = u
	ao = u
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	j = u
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	c = ak
	Z = al
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	w = A
	L = Z
	C = am
	aa = an
	x = ao
o:
	bi = m.G1
	bj = m.G1
	if bj != 0 {
		goto p
	}
	if L != 0 {
		G = d
		H = l
		aN = L
		W = aa
		goto q
	}
	if C == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cJ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cJ
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bm)
	cK = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cM
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bn)
	ar = 42
	as = c
s:
	v = as
	k = ar
	at = base.B2i32(h != 2)
t:
	if at != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aK = v
z:
	aL = aK
A:
	cc = m.G1
	if cc != 0 {
		goto B
	}
	z = c + 56
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	T = d
G:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	cj = m.G1
	if cj == 0 {
		goto J
	}
	U = T
	V = l
K:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cn = m.G1
	if cn == 0 {
		goto b
	}
	G = U
	H = V
	aN = z
	W = k
q:
	co = m.G1
	if co == 0 {
		goto N
	}
	I = i
	J = aN
O:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	X = g
S:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	cw = m.G1
	if cw != 0 {
		goto V
	}
	aj = c + 56
W:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 7) != 0 {
		goto X
	}
b:
	cz = m.G1
	if cz == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 48
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aT
	g = a4
	A = aU
	h = aV
	l = aW
	B = aX
	i = aY
	ak = aZ
	al = a0
	am = a1
	an = a2
	ao = a3
	goto i
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = t
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = x
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 48
	m.StepsLeft = b
	return
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	j = bb
	goto k
l:
	bd = m.G0
	Y = bd + -64
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = 0
	c = Y
	Z = base.B2i32(d == 2)
	goto m
n:
	if Z != 0 {
		goto b
	}
	bf = base.B2i32(A == 10)
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	K = d + 4
c:
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bh
	if A == 10 {
		goto aa
	}
	aq = A
ab:
	w = aq
	L = base.B2i32(i == 0)
	C = B & -3
	aa = bf
	x = bg
	goto o
e:
	switch d {
	case 0:
		K = 18598476
		goto c
	default:
	case 6:
		goto ac
	}
	if d&1 != 0 {
		goto ad
	}
	ap = 18599684
ae:
	K = ap
	goto c
ac:
	K = 18598472
	goto c
ad:
	ap = 18598396
	goto ae
aa:
	aq = 2
	goto ab
p:
	v = L
	k = aa
	at = u
	goto t
r:
	ar = 35
	as = 17838272
	goto s
u:
	au = bi
	goto v
w:
	bo = m.G1
	av = 0
	if base.B2i32(bo == av)|base.B2i32(j == av) != 0 {
		goto af
	}
ag:
	b8 = m.G1
	if b8 == 0 {
		aL = v
		goto A
	}
	goto x
af:
	D = 0
	bp = m.G1
	if bp == 2 {
		goto ah
	}
	E = v
	y = k
	aw = D
	ax = D
ai:
	by = m.G1
	if by == 2 {
		goto aj
	}
	O = D
ak:
	bF = m.G1
	if bF == 0 {
		goto al
	}
	aB = D
	F = aw
	ab = ax
	aC = D
am:
	bH = m.G1
	if bH == 0 {
		goto an
	}
	P = ab
ao:
	bL = m.G1
	aE = 0
	if base.B2i32(bL == aE)|base.B2i32(O == aE) != 0 {
		goto ap
	}
	aG = E
aq:
	bO = m.G1
	if bO == 0 {
		goto f
	}
	Q = aG
	R = P
ar:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(O == 1) != 0 {
		goto as
	}
	ac = Q
at:
	bS = m.G1
	if bS == 0 {
		goto au
	}
	ad = ac
	ae = y
av:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(O == 2) != 0 {
		goto aw
	}
f:
	bX = m.G1
	if bX == 0 {
		goto ax
	}
g:
	b7 = m.G1
	if b7 == 1 {
		n = d
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ag
ah:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	bv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	E = bu
	y = bv
	aw = bx
	ax = bw
	goto ai
d:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ai
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(S))) = af
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	goto g
aj:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	O = bE
	goto ak
al:
	bG = m.G0
	ay = bG - 16
	m.G0 = ay
	m.StepsLeft = b - 1
	az = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, _consts[60]))
	aB = base.B2i32(az == aA)
	F = ay
	ab = az
	aC = aA
	goto am
an:
	if aB == 0 {
		goto ay
	}
az:
	bK = *(*int32)(unsafe.Add(a, _consts[50]))
	P = bK
	goto ao
ay:
	aD = 8
	bI = *(*int32)(unsafe.Add(a, uint32(aC+aD)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+aD)))
	if 0 <= bJ {
		Q = E
		R = ab
		goto ar
	}
	goto az
ap:
	aF = 1
	m.StepsLeft = b - 1
	bM = Fn7264(m, E, aF, y, P)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aF {
		af = E
		ag = y
		ah = P
		ai = 0
		goto d
	}
	aG = bM
	goto aq
as:
	m.StepsLeft = b - 1
	bQ = Fn5235(m, Q, y)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bR = m.G1
	if bR == aH {
		af = Q
		ag = y
		ah = R
		ai = aH
		goto d
	}
	ac = bQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	bT = *(*int32)(unsafe.Add(a, _consts[61]))
	ad = bT
	ae = F + 12
	goto av
aw:
	aI = 1
	m.StepsLeft = b - 1
	bV = Fn6250(m, R, ad, aI, ae)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aI {
		af = ad
		ag = ae
		ah = R
		ai = 2
		goto d
	}
	goto f
ax:
	m.G0 = F + 16
	goto g
y:
	m.StepsLeft = b - 1
	ca = Fn5258(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cb = m.G1
	if cb == aJ {
		n = d
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aJ
		goto a
	}
	aK = ca
	goto z
B:
	z = aL
	goto C
D:
	m.StepsLeft = b - 1
	Fn2426(m, d, h, l, B, i, x, z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = d
		o = g
		p = l
		q = i
		r = z
		s = k
		t = 2
		goto a
	}
	goto E
F:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	T = cg
	goto G
H:
	aM = 1
	m.StepsLeft = b - 1
	Fn2427(m, T, w, h, aM, x)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == aM {
		n = T
		o = g
		p = l
		q = i
		r = z
		s = k
		t = 3
		goto a
	}
	goto I
J:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = base.B2i32(C != 0)
	V = ck
	goto K
L:
	m.StepsLeft = b - 1
	Fn2428(m, V, w, g, h, U)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		n = U
		o = g
		p = V
		q = i
		r = z
		s = k
		t = 4
		goto a
	}
	goto M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = base.B2i32(C != 0)
	J = cp
	goto O
P:
	m.StepsLeft = b - 1
	Fn2428(m, J, w, g, h, I)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = G
		o = g
		p = H
		q = I
		r = J
		s = W
		t = 5
		goto a
	}
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = ct
	goto S
T:
	m.StepsLeft = b - 1
	Fn2427(m, X, w, h, 0, x)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		n = G
		o = X
		p = H
		q = I
		r = J
		s = W
		t = 6
		goto a
	}
	goto U
V:
	aj = X
	goto W
X:
	m.StepsLeft = b - 1
	Fn2426(m, G, h, H, B, 0, x, aj)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = G
		o = aj
		p = H
		q = I
		r = J
		s = W
		t = 7
		goto a
	}
	goto b
Y:
	m.G0 = c - -64
	goto Z
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a4, a5, a6, a7, a8, c, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, i, d, j, aq, y, ar, W, as, K, z, bj, bk, bl, bm, bn int32
	var bo, bp, f, bq, at, au, br, X, L, v, bs, av, Y, Z, bt, aw int32
	var bu, bv, A, bw, ax, ay, aa, g, bx, by, N, bz, az, ab, ac, bA int32
	var bB, aA, bC, B, bD, aB, aC, aD, k, bE, aE, E, F, bF, aF, aG int32
	var O, C, aH, G, aI, bG, aJ, D, P, bH, aK, ad, ae, af, bI, bJ int32
	var bK, w, bL, H, bM, bN, Q, bO, bP, bQ, R, bR, aL, ag, aM, S int32
	var bS, aN, aO, aP, I, aQ, x, aR, bT, bU, T, U, bV, aS, bW, bX int32
	var ah, bY, bZ, J, b0, aT, b1, b2, ai, b3, aU, aj, aV, aW, b4, aX int32
	var ak, al, am, an, ao, b5, b6, V, b7, b8, b9, ap, aY, aZ, a0, a1 int32
	var a2, ca, a3, cb, cc, l, n, o, p, q, r, s, t, u, cd, ce int32
	var cf, cg, ch, ci, e, cj, ck, cl int32
	h = 0
	a4 = m.G1
	if a4 == 2 {
		goto d
	}
	i = l0
	d = l1
	j = l2
	aq = h
	y = h
	ar = h
	W = h
	as = h
	K = h
	z = h
e:
	bj = m.G1
	if bj == 2 {
		goto f
	}
	f = h
g:
	bq = m.G1
	if bq == 0 {
		goto h
	}
	X = aq
	L = ar
	v = as
i:
	bs = m.G1
	if L != 0 {
		goto j
	}
	av = 1
k:
	if av != 0 {
		goto l
	}
	aa = X
	g = L
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	N = W
o:
	bz = m.G1
	if N != 0 {
		goto p
	}
	az = 1
q:
	if az != 0 {
		goto r
	}
	aD = aa
	k = N
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	E = aD
	F = K
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	aF = E
	aG = F
w:
	O = i
	C = aF
	aH = y
	G = aG
	aI = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto y
	}
	D = aH
	P = aI
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
	af = P
B:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	bK = m.G1
	if bK == 0 {
		goto E
	}
	w = af
F:
	bL = m.G1
	if bL != 0 {
		goto G
	}
	H = base.B2i32(w&32768 == 0)
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	Q = O
J:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	R = Q
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	aM = C
	S = G
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	aO = d
	aP = aM
R:
	I = R
	aQ = aO
	x = aP
	aR = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto T
	}
	T = aQ
	U = aR
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	ah = T
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	J = U
Y:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	ai = ah
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	aV = I
	aW = x
ac:
	b4 = m.G1
	if b4 == 0 {
		goto ad
	}
	aX = aV
	ak = ai
	al = aW
	am = J
	an = S
	ao = w
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	V = aX
ag:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	b9 = m.G1
	if b9 == 0 {
		goto aj
	}
	ap = V
	aY = ak
	aZ = al
	a0 = am
	a1 = an
	a2 = ao
ak:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 7) != 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 40
	a8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = a9
	d = bi
	j = ba
	aq = bb
	y = bc
	ar = be
	W = bf
	as = bd
	K = bg
	z = bh
	goto e
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 40
	m.StepsLeft = b
	return 0
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	f = bp
	goto g
h:
	at = m.G0
	au = at - 32
	m.G0 = au
	br = *(*int32)(unsafe.Add(a, _consts[62]))
	X = at
	L = br
	v = au
	goto i
j:
	av = bs
	goto k
l:
	Y = X
	Z = L
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	aw = 0
	if base.B2i32(bt == aw)|base.B2i32(f == aw) != 0 {
		goto ap
	}
	A = Z
aq:
	bw = m.G1
	if bw == 0 {
		goto ar
	}
	ay = Y
as:
	aa = ay
	g = A
	goto m
ap:
	m.StepsLeft = b - 1
	bu = Fn5582(m, 16800833, 15)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		l = i
		n = d
		o = Y
		p = y
		q = Z
		r = W
		s = K
		t = z
		u = 0
		goto a
	}
	A = bu
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[62])) = A
	ax = base.B2i32(A == 0)
	if A == 0 {
		Y = ax
		Z = A
		goto ao
	}
	ay = ax
	goto as
n:
	by = *(*int32)(unsafe.Add(a, _consts[63]))
	N = by
	goto o
p:
	az = bz
	goto q
r:
	ab = aa
	ac = N
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto au
	}
	B = ac
av:
	bD = m.G1
	if bD == 0 {
		goto aw
	}
	aC = ab
ax:
	aD = aC
	k = B
	goto s
au:
	m.StepsLeft = b - 1
	bB = Fn5582(m, 16871300, 8)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bC = m.G1
	if bC == aA {
		l = i
		n = d
		o = ab
		p = y
		q = g
		r = ac
		s = K
		t = z
		u = aA
		goto a
	}
	B = bB
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[63])) = B
	aB = base.B2i32(B == 0)
	if B == 0 {
		ab = aB
		ac = B
		goto at
	}
	aC = aB
	goto ax
t:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	E = aE
	F = base.B2i32(aE&31 != 3)
	goto u
v:
	if F != 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	if E&32768 != 0 {
		aX = i
		ak = d
		al = E
		am = y
		an = F
		ao = z
		goto ae
	}
b:
	if i <= 0 {
		ap = i
		aY = d
		aZ = E
		a0 = y
		a1 = F
		a2 = z
		goto ak
	}
	aF = d
	aG = i
	goto w
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aJ
	P = base.B2i32(aJ == 0)
	goto z
A:
	if P != 0 {
		ae = P
		goto c
	}
	aK = D & 3
	if aK != 0 {
		ae = aK
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if ad&31 == 3 {
		w = ad
		goto F
	}
	ae = ad
c:
	af = ae
	goto B
C:
	m.StepsLeft = b - 1
	Fn2314(m, D, 3)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = O
		n = d
		o = C
		p = D
		q = g
		r = k
		s = G
		t = af
		u = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = D
	goto H
I:
	if H != 0 {
		R = O
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = bN
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, Q, 16788977, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = Q
		n = d
		o = C
		p = H
		q = g
		r = k
		s = G
		t = w
		u = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = C + 4
	ag = G - 1
	if ag != 0 {
		O = R
		C = aL
		aH = H
		G = ag
		aI = w
		goto x
	}
	aM = aL
	S = ag
	goto P
Q:
	aN = R<<2 + d
	aO = aN
	aP = aN - 4
	goto R
T:
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	T = v + 16
	U = bU
	goto U
V:
	aS = 1
	m.StepsLeft = b - 1
	bW = Fn6295(m, U, g, aS, T)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aS {
		l = I
		n = T
		o = x
		p = U
		q = g
		r = k
		s = S
		t = w
		u = 4
		goto a
	}
	ah = bW
	goto W
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	J = bZ
	goto Y
Z:
	aT = 1
	m.StepsLeft = b - 1
	b1 = Fn6295(m, J, k, aT, v)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aT {
		l = I
		n = ah
		o = x
		p = J
		q = g
		r = k
		s = S
		t = w
		u = 5
		goto a
	}
	ai = b1
	goto aa
ab:
	aU = x - 4
	aj = I - 1
	if aj != 0 {
		I = aj
		aQ = ai
		x = aU
		aR = J
		goto S
	}
	aV = aj
	aW = aU
	goto ac
ad:
	m.G0 = v + 32
	m.StepsLeft = b
	return j
af:
	b6 = *(*int32)(unsafe.Add(a, _consts[13]))
	V = b6
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, V, 16866735, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = V
		n = ak
		o = al
		p = am
		q = g
		r = k
		s = an
		t = ao
		u = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	a3 = 1
	m.StepsLeft = b - 1
	Fn6149(m, ap, a3, -1)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == a3 {
		l = ap
		n = aY
		o = aZ
		p = a0
		q = g
		r = k
		s = a1
		t = a2
		u = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bc, bd, be, bf, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, j, d, f, ay, y, az, aa, K, aA, z, br, bs, bt, bu, bv int32
	var bw, bx, g, by, bz, aB, aC, A, L, v, bA, bB, N, ab, O, P int32
	var bC, ac, F, Q, bD, aD, ad, ae, bE, aE, bF, bG, B, bH, aF, aG int32
	var af, h, bI, bJ, R, bK, aH, ag, ah, bL, bM, aI, bN, C, bO, aJ int32
	var aK, ai, k, bP, aL, aM, S, D, aN, G, aO, bQ, aP, E, T, bR int32
	var aQ, aj, ak, al, bS, bT, bU, w, bV, H, bW, bX, U, bY, bZ, b0 int32
	var V, b1, aR, am, aS, W, b2, aT, aU, aV, I, aW, x, aX, b3, b4 int32
	var X, Y, b5, aY, b6, b7, an, b8, b9, J, ca, aZ, cb, cc, ao, cd int32
	var a0, ap, a1, a2, ce, a3, aq, ar, as, at, au, av, aw, cf, cg, Z int32
	var ch, ci, cj, ax, a4, a5, a6, a7, a8, a9, ba, ck, bb, cl, cm, l int32
	var n, o, p, q, r, s, t, u, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	i = 0
	bc = m.G1
	if bc == 2 {
		goto d
	}
	j = l0
	d = l1
	f = l2
	ay = i
	y = i
	az = i
	aa = i
	K = i
	aA = i
	z = i
e:
	br = m.G1
	if br == 2 {
		goto f
	}
	g = i
g:
	by = m.G1
	if by == 0 {
		goto h
	}
	A = ay
	L = az
	v = aA
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	ac = A
	F = L
	Q = aa
k:
	bD = m.G1
	if Q != 0 {
		goto l
	}
	aD = 1
m:
	if aD != 0 {
		goto n
	}
	af = ac
	h = Q
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	R = K
q:
	bK = m.G1
	if R != 0 {
		goto r
	}
	aH = 1
s:
	if aH != 0 {
		goto t
	}
	ai = af
	k = R
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	aL = ai
	aM = F
w:
	S = j
	D = aL
	aN = y
	G = aM
	aO = z
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	E = aN
	T = aO
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
	al = T
B:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	w = al
F:
	bV = m.G1
	if bV != 0 {
		goto G
	}
	H = base.B2i32(w&32768 == 0)
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	U = S
J:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
	V = U
N:
	b1 = m.G1
	if b1 == 0 {
		goto O
	}
	aS = D
	W = G
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	aU = d
	aV = aS
R:
	I = V
	aW = aU
	x = aV
	aX = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	X = aW
	Y = aX
U:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	an = X
W:
	b8 = m.G1
	if b8 == 0 {
		goto X
	}
	J = Y
Y:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	ao = an
aa:
	cd = m.G1
	if cd == 0 {
		goto ab
	}
	a1 = I
	a2 = x
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
	a3 = a1
	aq = ao
	ar = a2
	as = J
	at = W
	au = h
	av = k
	aw = w
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	Z = a3
ag:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	ax = Z
	a4 = aq
	a5 = ar
	a6 = as
	a7 = at
	a8 = au
	a9 = av
	ba = aw
ak:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 40
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = bh
	d = bq
	f = bi
	ay = bj
	y = bk
	az = bl
	aa = bn
	K = bo
	aA = bm
	z = bp
	goto e
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = u
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
f:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto g
h:
	bz = m.G0
	aB = bz - 32
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aC
	L = base.B2i32(aC&31 != 3)
	v = aB
	goto i
j:
	if L != 0 {
		O = A
		P = L
		goto b
	}
	bB = base.B2i32(f == 0)
	if f == 0 {
		O = A
		P = bB
		goto b
	}
	N = f & 3
	if N != 0 {
		O = A
		P = N
		goto b
	}
	ab = A & 32768
	if ab != 0 {
		a3 = j
		aq = d
		ar = ab
		as = y
		at = N
		au = aa
		av = K
		aw = z
		goto ae
	}
	O = ab
	P = N
b:
	bC = *(*int32)(unsafe.Add(a, _consts[64]))
	ac = O
	F = P
	Q = bC
	goto k
l:
	aD = bD
	goto m
n:
	ad = ac
	ae = Q
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(g == aE) != 0 {
		goto ap
	}
	B = ae
aq:
	bH = m.G1
	if bH == 0 {
		goto ar
	}
	aG = ad
as:
	af = aG
	h = B
	goto o
ap:
	m.StepsLeft = b - 1
	bF = Fn5582(m, 16800849, 16)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = j
		n = d
		o = ad
		p = y
		q = F
		r = ae
		s = K
		t = z
		u = 0
		goto a
	}
	B = bF
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[64])) = B
	aF = base.B2i32(B == 0)
	if B == 0 {
		ad = aF
		ae = B
		goto ao
	}
	aG = aF
	goto as
p:
	bJ = *(*int32)(unsafe.Add(a, _consts[65]))
	R = bJ
	goto q
r:
	aH = bK
	goto s
t:
	ag = af
	ah = R
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 1) != 0 {
		goto au
	}
	C = ah
av:
	bO = m.G1
	if bO == 0 {
		goto aw
	}
	aK = ag
ax:
	ai = aK
	k = C
	goto u
au:
	m.StepsLeft = b - 1
	bM = Fn5582(m, 16871329, 9)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bN = m.G1
	if bN == aI {
		l = j
		n = d
		o = ag
		p = y
		q = F
		r = h
		s = ah
		t = z
		u = aI
		goto a
	}
	C = bM
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[65])) = C
	aJ = base.B2i32(C == 0)
	if C == 0 {
		ag = aJ
		ah = C
		goto at
	}
	aK = aJ
	goto ax
v:
	if j <= 0 {
		ax = j
		a4 = d
		a5 = ai
		a6 = y
		a7 = F
		a8 = h
		a9 = k
		ba = z
		goto ak
	}
	aL = d
	aM = j
	goto w
y:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aP
	T = base.B2i32(aP == 0)
	goto z
A:
	if T != 0 {
		ak = T
		goto c
	}
	aQ = E & 3
	if aQ != 0 {
		ak = aQ
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if aj&31 == 3 {
		w = aj
		goto F
	}
	ak = aj
c:
	al = ak
	goto B
C:
	m.StepsLeft = b - 1
	Fn2314(m, E, 3)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		l = S
		n = d
		o = D
		p = E
		q = G
		r = h
		s = k
		t = al
		u = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	H = E
	goto H
I:
	if H != 0 {
		V = S
		goto N
	}
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	U = bX
	goto J
K:
	m.StepsLeft = b - 1
	Fn2311(m, U, 16789003, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = U
		n = d
		o = D
		p = H
		q = G
		r = h
		s = k
		t = w
		u = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aR = D + 4
	am = G - 1
	if am != 0 {
		S = V
		D = aR
		aN = H
		G = am
		aO = w
		goto x
	}
	aS = aR
	W = am
	goto P
Q:
	aT = V<<2 + d
	aU = aT
	aV = aT - 4
	goto R
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	X = v + 16
	Y = b4
	goto U
V:
	aY = 1
	m.StepsLeft = b - 1
	b6 = Fn6295(m, Y, h, aY, X)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == aY {
		l = I
		n = X
		o = x
		p = Y
		q = W
		r = h
		s = k
		t = w
		u = 4
		goto a
	}
	an = b6
	goto W
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	J = b9
	goto Y
Z:
	aZ = 1
	m.StepsLeft = b - 1
	cb = Fn6295(m, J, k, aZ, v)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aZ {
		l = I
		n = an
		o = x
		p = J
		q = W
		r = h
		s = k
		t = w
		u = 5
		goto a
	}
	ao = cb
	goto aa
ab:
	a0 = x - 4
	ap = I - 1
	if ap != 0 {
		I = ap
		aW = ao
		x = a0
		aX = J
		goto S
	}
	a1 = ap
	a2 = a0
	goto ac
ad:
	m.G0 = v + 32
	m.StepsLeft = b
	return f
af:
	cg = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = cg
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, Z, 16866771, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = Z
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		t = aw
		u = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bb = 1
	m.StepsLeft = b - 1
	Fn6149(m, ax, bb, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == bb {
		l = ax
		n = a4
		o = a5
		p = a6
		q = a7
		r = a8
		s = a9
		t = ba
		u = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bw, bx, by, bz, bA, s, bB, bC, bD, bE, bF, bG, bH, bI, t int32
	var d, e, aT, aU, ax, ay, N, bJ, bK, bL, bM, bN, bO, bP, h, bQ int32
	var bR, aV, O, c, bS, aW, bT, bU, bV, bW, B, C, D, bX, bY, aX int32
	var bZ, b0, P, b1, aY, i, f, b2, aZ, y, b3, Q, R, a0, az, E int32
	var g, b4, S, b5, b6, b7, a1, b8, a2, v, b9, a3, ca, T, aA, cb int32
	var cc, cd, U, F, a4, ce, z, cf, cg, ch, V, a5, W, a6, w, ci int32
	var X, cj, ck, cl, aB, Y, a7, G, Z, A, H, cm, cn, co, aC, cp int32
	var cq, a8, a9, ba, I, aD, aa, ab, ac, cr, ad, cs, ct, cu, bb, aE int32
	var aF, aG, ae, aH, cv, af, ag, ah, ai, aj, cw, ak, cx, cy, cz, cA int32
	var cB, al, cC, cD, cE, cF, am, aI, bc, aJ, cG, cH, cI, cJ, cK, cL int32
	var cM, aK, cN, cO, bd, an, cP, be, cQ, cR, ao, cS, aL, cT, aM, cU int32
	var cV, aN, aO, aP, cW, cX, bf, cY, cZ, c0, bg, bh, bi, bj, c1, c2 int32
	var c3, c4, c5, c6, ap, c7, c8, c9, bk, da, bl, db, dc, aq, dd, aQ int32
	var de, df, dg, dh, di, bm, dj, dk, J, bn, dl, dm, dn, do, dp, dq int32
	var dr, aR, ds, dt, bo, K, bp, du, dv, bq, dw, dx, dy, dz, aS, dA int32
	var br, dB, dC, bs, bt, dD, dE, dF, dG, dH, dI, bu, dJ, dK, dL, dM int32
	var dN, L, ar, as, at, au, av, aw, dO, bv, dP, dQ, j, k, l, n int32
	var o, p, q, r, dR, dS, dT, dU, dV, dW, u, dX, dY, dZ int32
	_ = cX
	x = 0
	bw = m.G1
	if bw == 2 {
		goto j
	}
	t = l0
	d = l1
	e = l2
	aT = x
	aU = x
	ax = x
	ay = x
	N = x
k:
	bJ = m.G1
	if bJ == 2 {
		goto l
	}
	h = x
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	O = aT
	c = aU
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	B = O
	C = ax
	D = ay
q:
	bX = m.G1
	if bX|C == 0 {
		goto r
	}
	bY = m.G1
	aX = 0
	if base.B2i32(bY == aX)|base.B2i32(h == aX) != 0 {
		goto s
	}
	P = N
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	i = t
	f = P
d:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	az = B
	E = C
	g = D
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	S = az
y:
	b5 = m.G1
	if b5|S != 0 {
		goto z
	}
	v = g >> 1
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	T = i
	aA = E
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	U = T
	F = v
	a4 = aA
G:
	ce = m.G1
	if ce != 0 {
		goto H
	}
	z = c + 20
I:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	W = U
	a6 = F
	w = z
M:
	ci = m.G1
	if ci != 0 {
		goto N
	}
	X = c + 20
O:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	cl = m.G1
	if cl == 0 {
		goto R
	}
	G = W
	Z = d
	A = e
	H = X
S:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
	aC = Z
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	ba = aC
W:
	I = G
	aD = ba
	aa = A
	ab = H
	ac = w
e:
	cr = m.G1
	if cr != 0 {
		goto X
	}
	ad = c + 20
Y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	bb = ab
aa:
	aE = I
	aF = ad
	aG = aa
	ae = bb
	aH = ac
f:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	af = aE
	ag = aF
	ah = aG
	ai = ae
	aj = aH
ac:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 7) != 0 {
		goto ad
	}
	bl = af
ae:
	db = m.G1
	if db == 0 {
		goto af
	}
	aq = bl
ag:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 8) != 0 {
		goto ah
	}
ai:
	dN = m.G1
	if dN == 0 {
		goto aj
	}
	L = aq
	ar = ag
	as = ah
	at = ai
	au = aj
	av = g
	aw = f
b:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 9) != 0 {
		goto ak
	}
al:
	dQ = m.G1
	if dQ == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 32
	bA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = bB
	d = bI
	e = bC
	aT = bD
	aU = bE
	ax = bF
	ay = bG
	N = bH
	goto k
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = r
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 32
	m.StepsLeft = b
	return 0
l:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	h = bP
	goto m
n:
	bR = m.G0
	aV = bR - 32
	m.G0 = aV
	O = base.B2i32(t <= 0)
	c = aV
	goto o
p:
	if O != 0 {
		L = t
		ar = d
		as = e
		at = O
		au = ax
		av = ay
		aw = N
		goto b
	}
	aW = 2
	bT = *(*int32)(unsafe.Add(a, uint32(t<<(uint(aW)%32)+d-4)))
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	m.StepsLeft = b - 1
	bW = Fn6141(m, bV)
	a = m.M
	b = m.StepsLeft
	B = bT
	C = bW
	D = aW
	goto q
r:
	i = t
	f = 2
	goto d
s:
	m.StepsLeft = b - 1
	bZ = Fn2856(m, B)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = t
		k = d
		l = e
		n = B
		o = C
		p = D
		q = N
		r = 0
		goto a
	}
	P = bZ
	goto t
u:
	aY = t - 1
	if aY != 0 {
		i = aY
		f = P
		goto d
	}
	L = 0
	ar = d
	as = e
	at = B
	au = C
	av = D
	aw = P
	goto b
v:
	aZ = 1
	if uint32(aZ) < uint32(i) {
		goto an
	}
	y = aZ
ao:
	if uint32(i) <= uint32(y) {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(y<<2+d)))
	Q = b3
	R = y + 1
aq:
	if R+base.B2i32(uint32(R) < uint32(i)) != i {
		L = i
		ar = d
		as = e
		at = R
		au = y
		av = Q
		aw = f
		goto b
	}
	a0 = 2
	az = a0
	E = base.B2i32(Q == a0)
	g = Q
	goto w
an:
	y = 2
	goto ao
ap:
	Q = D
	R = y
	goto aq
x:
	if E != 0 {
		U = i
		F = az
		a4 = E
		goto G
	}
	S = base.B2i32(g&1 == 0)
	goto y
z:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 1) != 0 {
		goto ar
	}
	a2 = S
as:
	v = a2
	goto A
ar:
	m.StepsLeft = b - 1
	b7 = Fn3881(m, g)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	b8 = m.G1
	if b8 == a1 {
		j = i
		k = d
		l = e
		n = S
		o = E
		p = g
		q = f
		r = a1
		goto a
	}
	a2 = b7
	goto as
B:
	a3 = base.B2i32(0 <= v)
	if 0 <= v {
		W = i
		a6 = v
		w = a3
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	ca = *(*int32)(unsafe.Add(a, _consts[17]))
	T = ca
	aA = a3
	goto C
D:
	m.StepsLeft = b - 1
	Fn2311(m, T, 16826750, c)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = T
		k = d
		l = e
		n = v
		o = aA
		p = g
		q = f
		r = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = a4
	goto I
J:
	m.StepsLeft = b - 1
	Fn3329(m, e, U, d, f, z)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		j = U
		k = d
		l = e
		n = F
		o = z
		p = g
		q = f
		r = 3
		goto a
	}
	goto K
L:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a5 = base.B2i32(V != 2)
	if V != 2 {
		I = V
		aD = a5
		aa = e
		ab = F
		ac = z
		goto e
	}
	aE = V
	aF = a5
	aG = e
	ae = F
	aH = z
	goto f
N:
	X = a6
	goto O
P:
	m.StepsLeft = b - 1
	Fn3329(m, e, W, d, f, X)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = W
		k = d
		l = e
		n = X
		o = w
		p = g
		q = f
		r = 4
		goto a
	}
	goto Q
R:
	aB = 2
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Y == aB {
		aE = Y
		aF = d
		aG = e
		ae = aB
		aH = w
		goto f
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	G = Y
	Z = c + 8
	A = c + 4
	H = aB
	goto S
T:
	m.StepsLeft = b - 1
	cn = Fn2456(m, 2262, Z, A)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = G
		k = Z
		l = A
		n = H
		o = w
		p = g
		q = f
		r = 5
		goto a
	}
	aC = cn
	goto U
V:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cq != 0 {
		af = G
		ag = aC
		ah = A
		ai = H
		aj = w
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = base.B2i32(a8 != 2)
	if a8 != 2 {
		I = G
		aD = a9
		aa = A
		ab = H
		ac = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	ba = a9
	goto W
X:
	ad = aD
	goto Y
Z:
	m.StepsLeft = b - 1
	ct = Fn2457(m, 2263, ad, 2260, I)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		j = I
		k = ad
		l = aa
		n = ab
		o = ac
		p = g
		q = f
		r = 6
		goto a
	}
	bb = ct
	goto aa
ab:
	m.G0 = c + 32
	m.StepsLeft = b
	return ae
ad:
	ak = 0
	cx = m.G1
	if cx == 2 {
		goto at
	}
	am = af
	aI = ak
	bc = ak
	aJ = ak
au:
	cG = m.G1
	if cG == 2 {
		goto av
	}
	aK = ak
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	an = bc
ay:
	cP = m.G1
	be = 0
	if base.B2i32(cP == be)|base.B2i32(aK == be) != 0 {
		goto az
	}
	ao = am
aA:
	cS = m.G1
	if cS != 0 {
		goto aB
	}
	aL = base.B2i32(ao == 0)
aC:
	cT = m.G1
	if cT == 0 {
		goto aD
	}
	aN = ao
	aO = aL
	aP = aJ
aE:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(aK == 1) != 0 {
		goto aF
	}
aG:
	cZ = m.G1
	if cZ == 0 {
		goto aH
	}
c:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	da = m.G1
	if da == 1 {
		j = af
		k = ag
		l = ah
		n = ai
		o = aj
		p = g
		q = f
		r = 7
		goto a
	}
	bl = bk
	goto ae
at:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	cD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = cC
	aI = cF
	bc = cD
	aJ = cE
	goto au
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bj
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bg
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bi
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bk = 0
	goto g
av:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aK = cM
	goto aw
ax:
	cO = m.G0
	bd = cO - 16
	m.G0 = bd
	an = bd
	goto ay
az:
	m.StepsLeft = b - 1
	cQ = Fn3145(m, am)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bg = am
		bh = aI
		bi = aJ
		bj = 0
		goto h
	}
	ao = cQ
	goto aA
aB:
	aL = aI
	goto aC
aD:
	if aL != 0 {
		goto c
	}
	aM = ao + 16
	cU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cU == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4456(m)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = cV
	aP = an + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	cX = Fn4459(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cY = m.G1
	if cY == bf {
		bg = aN
		bh = aO
		bi = aP
		bj = bf
		goto h
	}
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	goto c
aI:
	m.G0 = an + 16
	bk = 2
	goto g
af:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = dc
	goto ag
ah:
	aQ = 0
	de = m.G1
	if de == 2 {
		goto aJ
	}
	J = aq
	bn = aQ
aK:
	dl = m.G1
	if dl == 2 {
		goto aL
	}
	aR = aQ
aM:
	ds = m.G1
	if ds == 0 {
		goto aN
	}
	K = bn
	bp = aQ
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
aQ:
	dv = m.G1
	bq = 0
	if base.B2i32(dv == bq)|base.B2i32(aR == bq) != 0 {
		goto aR
	}
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
aU:
	dy = m.G1
	if dy == 0 {
		goto aV
	}
	aS = K
aW:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(aR == 1) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
a0:
	dM = m.G1
	if dM == 1 {
		j = aq
		k = ag
		l = ah
		n = ai
		o = aj
		p = g
		q = f
		r = 8
		goto a
	}
	goto ai
aJ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 8
	di = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(bm)))
	dk = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	J = dj
	bn = dk
	goto aK
i:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bt
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = J
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	goto a0
aL:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aR = dr
	goto aM
aN:
	dt = m.G0
	bo = dt - 16
	m.G0 = bo
	K = bo
	bp = base.B2i32(4294967287 < uint32(J-9))
	goto aO
aP:
	if bp != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2330(m, 16873332, K)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		bs = K
		bt = 0
		goto i
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = dz
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2450(m, aS, J)
	a = m.M
	b = m.StepsLeft
	br = 1
	dB = m.G1
	if dB == br {
		bs = aS
		bt = br
		goto i
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bv = 1
	m.StepsLeft = b - 1
	Fn6149(m, L, bv, 4)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bv {
		j = L
		k = ar
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 9
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var w, e, B, aZ, a0, X, Y, H, C, bZ, b0, b1, b2, b3, b4, b5 int32
	var f, b6, b7, a1, b8, I, c, b9, aB, a2, ca, cb, aC, D, J, K int32
	var cc, a3, cd, ce, Z, cf, a4, aD, aE, aF, aG, cg, ch, aa, ci, a5 int32
	var cj, ck, j, aH, ab, aI, d, cl, a6, cm, L, aJ, cn, aK, N, a7 int32
	var co, O, k, ac, x, E, l, cp, a8, cq, a9, cr, cs, ct, cu, cv int32
	var ba, cw, cx, g, bb, cy, cz, cA, cB, cC, cD, cE, bc, cF, cG, aL int32
	var cH, bd, aM, cI, cJ, y, cK, be, cL, bf, ad, cM, cN, cO, cP, cQ int32
	var cR, bg, cS, cT, cU, P, cV, A, cW, bh, ae, cX, cY, cZ, aN, c0 int32
	var af, ag, c1, c2, aO, c3, c4, c5, c6, c7, aP, c8, c9, da, h, bi int32
	var bj, db, dc, dd, de, df, dg, dh, Q, di, dj, bk, aQ, F, dk, bl int32
	var dl, dm, ah, dn, bm, aR, do, bn, dp, dq, R, dr, S, ds, bo, dt int32
	var bp, du, aS, dv, ai, dw, dx, dy, bq, dz, dA, br, aT, aU, dB, dC int32
	var dD, bs, dE, aj, ak, al, dF, dG, dH, dI, dJ, dK, aV, dL, dM, dN int32
	var bt, dO, aW, dP, bu, am, an, ao, T, U, dQ, dR, dS, bv, aX, G int32
	var ap, dT, bw, bx, aY, dU, dV, dW, dX, dY, dZ, d0, d1, aq, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, by, bz, ea, eb, bA, ec, ed, ee, ef, eg int32
	var eh, bB, ei, ej, ek, el, em, bC, en, bD, V, eo, ep, eq, er, ar int32
	var as, at, au, es, et, eu, bE, bF, bG, bH, bI, bJ, ev, W, av, aw int32
	var ax, ay, az, aA, ew, bK, ex, ey, n, o, p, q, r, s, t, u int32
	var ez, eA, eB, eC, eD, eE, v, eF, eG, eH int32
	z = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	w = l0
	e = l1
	B = l2
	aZ = z
	a0 = z
	X = z
	Y = z
	H = z
	C = z
n:
	bZ = m.G1
	if bZ == 2 {
		goto o
	}
	f = z
p:
	b6 = m.G1
	if b6 == 0 {
		goto q
	}
	I = aZ
	c = a0
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	D = I
	J = X
	K = Y
t:
	cc = m.G1
	a3 = 0
	if base.B2i32(cc == a3)|base.B2i32(f == a3) != 0 {
		goto u
	}
	Z = H
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	aD = D
	aE = J
	aF = K
	aG = Z
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	aa = w
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	j = aa
	aH = aD
	ab = aE
	aI = aF
	d = aG
g:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	O = j
	k = e
	ac = aH
	x = ab
	E = aI
	l = C
E:
	cp = m.G1
	if O != 0 {
		goto F
	}
	a8 = 1
G:
	if a8 == 0 {
		af = O
		ag = ac
		goto h
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	A = O
I:
	cW = m.G1
	if cW == 0 {
		goto J
	}
	ae = ac
K:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
	aN = A
M:
	c0 = m.G1
	if c0 == 0 {
		bF = aN
		bG = k
		bH = ae
		bI = x
		bJ = E
		goto N
	}
	af = aN
	ag = ae
h:
	c1 = m.G1
	if c1 == 0 {
		goto O
	}
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aW = af
R:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	am = aW
	an = k
	ao = ag
	T = x
	U = E
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
V:
	dS = m.G1
	if dS == 0 {
		goto W
	}
	aX = am
	G = an
	ap = ao
X:
	dT = m.G1
	if dT == 0 {
		goto Y
	}
	aY = aX
Z:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	bD = aY
ab:
	V = bD
i:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	ar = G
	as = ap
	at = T
	au = U
ad:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 7) != 0 {
		goto ae
	}
	bE = V
af:
	bF = bE
	bG = ar
	bH = as
	bI = at
	bJ = au
N:
	ev = m.G1
	if ev == 0 {
		goto ag
	}
	W = bF
	av = bG
	aw = bH
	ax = bI
	ay = bJ
	az = d
	aA = l
d:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	ey = m.G1
	if ey == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 36
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = bQ
	e = bY
	B = bR
	aZ = bS
	a0 = bT
	X = bU
	Y = bV
	H = bW
	C = bX
	goto n
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = u
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 36
	m.StepsLeft = b
	return 0
o:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	f = b5
	goto p
q:
	b7 = m.G0
	a1 = b7 - 48
	m.G0 = a1
	b8 = *(*int32)(unsafe.Add(a, uint32(B+8)))
	I = b8
	c = a1
	goto r
s:
	if I != 0 {
		aD = I
		aE = X
		aF = Y
		aG = H
		goto x
	}
	if w <= 0 {
		W = w
		av = e
		aw = I
		ax = X
		ay = Y
		az = H
		aA = C
		goto d
	}
	aB = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aB)%32)+e-4)))
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	m.StepsLeft = b - 1
	aC = Fn6141(m, cb)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		D = a2
		J = aB
		K = aC
		goto t
	}
	j = w
	aH = a2
	ab = aB
	aI = aC
	d = 2
	goto g
u:
	m.StepsLeft = b - 1
	cd = Fn2856(m, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = w
		o = e
		p = D
		q = J
		r = K
		s = H
		t = C
		u = 0
		goto a
	}
	Z = cd
	goto v
w:
	a4 = w - 1
	if a4 != 0 {
		j = a4
		aH = D
		ab = J
		aI = K
		d = Z
		goto g
	}
	W = 0
	av = e
	aw = D
	ax = J
	ay = K
	az = Z
	aA = C
	goto d
y:
	ch = *(*int32)(unsafe.Add(a, _consts[66]))
	aa = ch
	goto z
A:
	m.StepsLeft = b - 1
	Fn2311(m, aa, 16853764, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cj = m.G1
	if cj == a5 {
		n = aa
		o = e
		p = aD
		q = aE
		r = aF
		s = aG
		t = C
		u = a5
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a6 = 2
	if uint32(a6) <= uint32(j) {
		goto ak
	}
	L = 1
	aJ = ab
al:
	if uint32(j) <= uint32(L) {
		aK = a6
		N = L
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L<<2+e)))
	aK = cn
	N = L + 1
am:
	a7 = base.B2i32(N != j)
	if N != j {
		W = j
		av = e
		aw = a7
		ax = aJ
		ay = N
		az = d
		aA = aK
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	O = base.B2i32(2 < uint32(j))
	k = co
	ac = a7
	x = aJ
	E = N
	l = aK
	goto E
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = 2
	aJ = cm
	goto al
F:
	a8 = cp
	goto G
H:
	a9 = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	g = k
	bb = a9
ao:
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	bc = a9
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	aL = bb
as:
	cH = m.G1
	bd = 0
	if base.B2i32(cH == bd)|base.B2i32(bc == bd) != 0 {
		goto at
	}
	y = g
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cV = m.G1
	if cV == 1 {
		n = O
		o = k
		p = ac
		q = x
		r = E
		s = d
		t = l
		u = 2
		goto a
	}
	A = P
	goto I
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(ba)))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	g = cw
	bb = cx
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aM
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = g
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = aL
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	P = 0
	goto b
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	bc = cE
	goto aq
ar:
	if g&1 != 0 {
		goto ax
	}
	if g == 0 {
		goto e
	}
	if g&2 != 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if cG&31 != 10 {
		goto e
	}
	P = g
	goto b
ax:
	P = g
	goto b
e:
	aL = 2
	goto as
at:
	aM = 0
	m.StepsLeft = b - 1
	cI = Fn6287(m, g, 3233, aM, aM)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aw
	}
	y = cI
	goto au
av:
	if y == 10 {
		ad = aL
		goto f
	}
	if y&1 != 0 {
		goto ay
	}
	be = 2
	if y == 0 {
		ad = be
		goto f
	}
	if y&2 != 0 {
		ad = be
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if cL&31 != 10 {
		goto az
	}
	bf = y
aA:
	ad = bf
f:
	P = ad
	goto b
ay:
	P = y
	goto b
az:
	bf = 2
	goto aA
J:
	bh = base.B2i32(A == 2)
	if A == 2 {
		af = A
		ag = bh
		goto h
	}
	ae = bh
	goto K
L:
	m.StepsLeft = b - 1
	cY = Fn3327(m, B, A, x, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		n = A
		o = k
		p = ae
		q = x
		r = E
		s = d
		t = l
		u = 3
		goto a
	}
	aN = cY
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto P
Q:
	aO = 0
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	h = k
	bi = aO
	bj = aO
aC:
	db = m.G1
	if db == 2 {
		goto aD
	}
	Q = aO
aE:
	di = m.G1
	if di == 0 {
		goto aF
	}
	aQ = bi
	F = bj
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	ah = aQ
aI:
	dn = m.G1
	if ah != 0 {
		goto aJ
	}
	bm = 1
aK:
	if bm != 0 {
		goto aL
	}
	S = ah
aM:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(Q == 1) != 0 {
		goto aN
	}
	aS = h
aO:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	ai = aS
aQ:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(Q == 2) != 0 {
		goto aR
	}
	bq = ai
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	br = bq
aU:
	aT = br
	aU = S
aV:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(Q == 3) != 0 {
		goto aW
	}
	bs = aU
aX:
	dE = m.G1
	if dE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dO = m.G1
	if dO == 1 {
		n = af
		o = k
		p = ag
		q = x
		r = E
		s = d
		t = l
		u = 4
		goto a
	}
	aW = bt
	goto R
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	h = c8
	bi = da
	bj = c9
	goto aC
c:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = al
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aj
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = F
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	bt = 0
	goto j
aD:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	Q = dh
	goto aE
aF:
	dj = m.G0
	bk = dj - 16
	m.G0 = bk
	aQ = base.B2i32(h == 0)
	F = bk
	goto aG
aH:
	if aQ != 0 {
		goto k
	}
	if h&3 != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	dl = base.B2i32(bl&31 == 5)
	if bl&31 == 5 {
		aT = h
		aU = dl
		goto aV
	}
k:
	dm = *(*int32)(unsafe.Add(a, _consts[67]))
	ah = dm
	goto aI
aJ:
	bm = dn
	goto aK
aL:
	aR = ah
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = m.G1
	bn = 0
	if base.B2i32(do == bn)|base.B2i32(Q == bn) != 0 {
		goto a0
	}
	R = aR
a1:
	dr = m.G1
	if dr == 0 {
		goto a2
	}
a3:
	S = R
	goto aM
a0:
	m.StepsLeft = b - 1
	dp = Fn5582(m, 16835736, 7)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aj = h
		ak = aR
		al = 0
		goto c
	}
	R = dp
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[67])) = R
	if R == 0 {
		aR = R
		goto aZ
	}
	goto a3
aN:
	bo = 0
	m.StepsLeft = b - 1
	dt = Fn6288(m, h, S, bo, bo, h)
	a = m.M
	b = m.StepsLeft
	bp = 1
	du = m.G1
	if du == bp {
		aj = h
		ak = S
		al = bp
		goto c
	}
	aS = dt
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aS
	ai = F + 12
	goto aQ
aR:
	m.StepsLeft = b - 1
	dx = Fn5289(m, ai)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		aj = ai
		ak = S
		al = 2
		goto c
	}
	bq = dx
	goto aS
aT:
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	br = dA
	goto aU
aW:
	m.StepsLeft = b - 1
	dC = Fn2500(m, aT)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aj = aT
		ak = aU
		al = 3
		goto c
	}
	bs = dC
	goto aX
aY:
	m.G0 = F + 16
	bt = bs
	goto j
S:
	bu = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu))) = aW
	am = c + 40
	an = c + 36
	ao = c + 16
	T = c + 20
	U = c + 12
	goto T
U:
	m.StepsLeft = b - 1
	Fn3154(m, am, an, d, ao, U, T)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = am
		o = an
		p = ao
		q = T
		r = U
		s = d
		t = l
		u = 5
		goto a
	}
	goto V
W:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = 438
	G = bv
	ap = base.B2i32(bv == 2)
	goto X
Y:
	if ap != 0 {
		V = aX
		goto i
	}
	bw = 0
	bx = base.B2i32(G&1 == bw)
	if bx != bw {
		aY = bx
		goto Z
	}
	V = G >> 1
	goto i
aa:
	dV = m.G1
	if dV == 2 {
		goto a4
	}
	aq = G
a5:
	d2 = m.G1
	d3 = m.G1
	if d3 == 2 {
		goto a6
	}
	by = 0
a7:
	if base.B2i32(d2 == 0)|base.B2i32(by == 0) != 0 {
		goto a8
	}
	bA = aq
a9:
	ec = m.G1
	if ec == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	en = m.G1
	if en == 1 {
		n = aY
		o = G
		p = ap
		q = T
		r = U
		s = d
		t = l
		u = 6
		goto a
	}
	bD = bC
	goto ab
a4:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aq = d1
	goto a5
bb:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bz
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bB
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aq
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bB
	bC = 0
	goto l
a6:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	by = d9
	goto a7
a8:
	bz = 0
	m.StepsLeft = b - 1
	ea = Fn3905(m, aq, bz)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bb
	}
	bA = ea
	goto a9
ba:
	bC = bA
	goto l
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = er
	as = ep
	at = c + 20
	au = eq
	goto ad
ae:
	m.StepsLeft = b - 1
	et = Fn3158(m, B, ar, as, au, at, V)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		n = V
		o = ar
		p = as
		q = at
		r = au
		s = d
		t = l
		u = 7
		goto a
	}
	bE = et
	goto af
ag:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
ah:
	bK = 1
	m.StepsLeft = b - 1
	Fn6149(m, W, bK, 3)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bK {
		n = W
		o = av
		p = aw
		q = ax
		r = ay
		s = az
		t = aA
		u = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cC, cD, cE, cF, cG, f, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, D, g, L, bL, aJ, bM, aK, h, w, i, cR, cS, cT, cU, cV int32
	var cW, cX, d, cY, cZ, bN, af, x, c0, ag, j, C, c1, bO, c2, c3 int32
	var c, c4, ah, c5, bP, c6, aL, y, c7, c8, c9, da, db, dc, dd, de int32
	var E, df, dg, dh, di, dj, dk, dl, bQ, dm, bR, dn, aM, do, bS, bT int32
	var dp, dq, dr, ds, dt, du, dv, bU, dw, dx, dy, dz, dA, aN, bV, dB int32
	var ai, dC, aj, dD, dE, dF, dG, dH, dI, dJ, dK, dL, ak, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, bW, bX, dU, dV, bY, dW, dX, dY, dZ, d0, d1 int32
	var bZ, d2, d3, d4, d5, d6, b0, d7, b1, N, d8, b2, b3, b4, e, d9 int32
	var al, O, P, aO, b5, b6, z, G, Q, H, am, R, I, ea, eb, S int32
	var ec, an, ed, ee, ef, eg, eh, J, ei, ej, ek, el, em, en, A, ao int32
	var aP, b7, ap, aQ, eo, ep, eq, er, es, et, eu, aR, ev, aq, ew, b8 int32
	var ar, ex, b9, ey, ca, aS, aT, aU, aV, ez, cb, eA, eB, F, eC, cc int32
	var T, as, eD, eE, eF, U, aW, eG, eH, cd, eI, at, eJ, aX, aY, eK int32
	var ce, cf, cg, au, ch, eL, aZ, eM, a0, ci, cj, ck, cl, cm, eN, eO int32
	var eP, eQ, eR, eS, K, eT, eU, eV, av, eW, aw, eX, V, W, eY, eZ int32
	var cn, co, ax, ay, e0, X, e1, e2, e3, e4, e5, Y, e6, e7, e8, e9 int32
	var fa, Z, cp, cq, cr, cs, fb, fc, fd, fe, ff, fg, fh, az, fi, ct int32
	var fj, fk, fl, aa, ab, aA, aB, fm, cu, fn, cv, fo, fp, a1, fq, ac int32
	var fr, fs, cw, ft, ad, fu, aC, a2, fv, cx, fw, fx, a3, fy, fz, a4 int32
	var a5, a6, a7, fA, fB, fC, fD, fE, fF, ae, fG, fH, fI, a8, fJ, aD int32
	var fK, fL, aE, fM, cy, fN, fO, cz, a9, ba, aF, bb, bc, fP, aG, bd int32
	var be, bf, bg, bh, bi, bj, bk, fQ, fR, fS, cA, bl, bm, bn, bo, bp int32
	var bq, br, bs, fT, fU, aH, fV, fW, fX, cB, bt, bu, bv, bw, bx, by int32
	var bz, bA, fY, fZ, aI, f0, f1, f2, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, f3, f4, bK, f5, f6, f7, k, l, n, o, p, q, r, s, t int32
	var u, f8, f9, ga, gb, gc, gd, v, ge, gf, gg int32
	B = 0
	cC = m.G1
	if cC == 2 {
		goto n
	}
	D = l0
	g = l1
	L = l2
	bL = B
	aJ = B
	bM = B
	aK = B
	h = B
	w = B
	i = B
o:
	cR = m.G1
	if cR == 2 {
		goto p
	}
	d = B
q:
	cY = m.G1
	if cY == 0 {
		goto r
	}
	af = bL
	x = bM
s:
	c0 = m.G1
	if c0 == 0 {
		goto t
	}
	ag = af
	j = aJ
	C = aK
u:
	c1 = m.G1
	bO = 0
	if base.B2i32(c1 == bO)|base.B2i32(d == bO) != 0 {
		goto v
	}
	c = L
w:
	c4 = m.G1
	if c4 != 0 {
		goto x
	}
	ah = base.B2i32(D != 3)
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	aL = ah
	y = ag
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
	ai = aL
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	aj = ai
E:
	dD = m.G1
	if dD|aj != 0 {
		goto F
	}
	N = y >> 1
G:
	d8 = m.G1
	if d8 == 0 {
		goto H
	}
	b3 = aj
I:
	b4 = b3
	e = N
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
	z = b4
	G = g
	Q = j
	H = C
	am = h
	R = w
	I = i
L:
	ea = m.G1
	if ea == 0 {
		goto M
	}
	S = am
N:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	aw = R
P:
	eX = m.G1
	if eX|aw == 0 {
		a9 = z
		ba = c
		aF = Q
		bb = S
		bc = aw
		goto h
	}
	V = S
	W = aw
Q:
	eY = m.G1
	if eY == 0 {
		goto R
	}
	ax = z
	ay = Q
S:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	aD = ax
U:
	fK = m.G1
	if fK == 0 {
		goto V
	}
	aE = c
W:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
	cz = ay
Y:
	a9 = aD
	ba = aE
	aF = cz
	bb = V
	bc = W
h:
	fP = m.G1
	if fP == 0 {
		goto Z
	}
	aG = a9
	bd = G
	be = ba
	bf = e
	bg = aF
	bh = H
	bi = bb
	bj = bc
	bk = I
aa:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(d == 6) != 0 {
		goto ab
	}
ac:
	fS = m.G1
	if fS == 0 {
		goto ad
	}
	cA = aG
	bl = bd
	bm = be
	bn = bf
	bo = bg
	bp = bh
	bq = bi
	br = bj
	bs = bk
ae:
	fT = m.G1
	if fT == 0 {
		goto af
	}
	aH = cA
ag:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
ai:
	fX = m.G1
	if fX == 0 {
		goto aj
	}
	cB = aH
	bt = bl
	bu = bm
	bv = bn
	bw = bo
	bx = bp
	by = bq
	bz = br
	bA = bs
ak:
	fY = m.G1
	if fY == 0 {
		goto al
	}
	aI = cB
am:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	bB = aI
	bC = bt
	bD = bu
	bE = bv
	bF = bw
	bG = bx
	bH = by
	bI = bz
	bJ = bA
i:
	f3 = m.G1
	if f3 == 0 {
		goto aq
	}
	bK = bB
ar:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	f7 = m.G1
	if f7 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 40
	cG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = cH
	g = cQ
	L = cI
	bL = cJ
	aJ = cK
	bM = cL
	aK = cM
	h = cN
	w = cO
	i = cP
	goto o
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = u
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = t
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 40
	m.StepsLeft = b
	return 0
p:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	d = cX
	goto q
r:
	cZ = m.G0
	bN = cZ - 16
	m.G0 = bN
	af = base.B2i32(4 <= uint32(D))
	x = bN
	goto s
t:
	if af != 0 {
		aG = D
		bd = g
		be = L
		bf = af
		bg = aJ
		bh = aK
		bi = h
		bj = w
		bk = i
		goto aa
	}
	ag = 16
	j = x + 12
	C = x + 8
	goto u
v:
	m.StepsLeft = b - 1
	c2 = Fn3459(m, L, D, g, j, C)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = D
		l = g
		n = L
		o = ag
		p = j
		q = C
		r = h
		s = w
		t = i
		u = 0
		goto a
	}
	c = c2
	goto w
x:
	ah = D
	goto y
z:
	if ah != 0 {
		b4 = ah
		e = ag
		goto J
	}
	bP = g + 8
	c6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	aL = bP
	y = c6
	goto A
B:
	c8 = m.G1
	if c8 == 2 {
		goto av
	}
	E = y
aw:
	df = m.G1
	if df == 2 {
		goto ax
	}
	bQ = 0
ay:
	dm = m.G1
	if dm == 0 {
		goto az
	}
	aM = E
aA:
	do = m.G1
	bS = 0
	if base.B2i32(do == bS)|base.B2i32(bQ == bS) != 0 {
		goto aB
	}
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = 1
	dB = m.G1
	if dB == bV {
		k = aL
		l = g
		n = c
		o = y
		p = j
		q = C
		r = h
		s = w
		t = i
		u = bV
		goto a
	}
	ai = aN
	goto C
av:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	E = de
	goto aw
aE:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bT
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bU = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bU
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aM
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bU
	aN = 0
	goto c
ax:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bQ = dl
	goto ay
az:
	if E&1 != 0 {
		goto aF
	}
	if E == 0 {
		goto d
	}
	if E&2 != 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if bR&31 != 10 {
		goto d
	}
	aN = base.B2i32(bR&8192 == 0)
	goto c
aF:
	aN = int32(uint32(E) >> 31)
	goto c
d:
	dn = *(*int32)(unsafe.Add(a, _consts[13]))
	aM = dn
	goto aA
aB:
	bT = 0
	m.StepsLeft = b - 1
	Fn2311(m, aM, 16815081, bT)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aE
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if ai != 0 {
		cA = ai
		bl = g
		bm = c
		bn = y
		bo = j
		bp = C
		bq = h
		br = w
		bs = i
		goto ae
	}
	aj = base.B2i32(y&1 == 0)
	goto E
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 2) != 0 {
		goto aG
	}
	b1 = y
aH:
	N = b1
	goto G
aG:
	dF = m.G1
	if dF == 2 {
		goto aI
	}
	ak = y
aJ:
	dM = m.G1
	dN = m.G1
	if dN == 2 {
		goto aK
	}
	bW = 0
aL:
	if base.B2i32(dM == 0)|base.B2i32(bW == 0) != 0 {
		goto aM
	}
	bY = ak
aN:
	dW = m.G1
	if dW == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d7 = m.G1
	if d7 == 1 {
		k = aj
		l = g
		n = c
		o = y
		p = j
		q = C
		r = h
		s = w
		t = i
		u = 2
		goto a
	}
	b1 = b0
	goto aH
aI:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ak = dL
	goto aJ
aP:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bX
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bZ
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ak
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bZ
	b0 = 0
	goto j
aK:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bW = dT
	goto aL
aM:
	bX = 0
	m.StepsLeft = b - 1
	dU = Fn3905(m, ak, bX)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		goto aP
	}
	bY = dU
	goto aN
aO:
	b0 = bY
	goto j
H:
	b2 = base.B2i32(N == 0)
	if N == 0 {
		cB = b2
		bt = g
		bu = c
		bv = N
		bw = j
		bx = C
		by = h
		bz = w
		bA = i
		goto ak
	}
	b3 = b2
	goto I
K:
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = al + O
	if uint32(P) < uint32(O) {
		bB = al
		bC = O
		bD = c
		bE = e
		bF = j
		bG = P
		bH = h
		bI = w
		bJ = i
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if uint32(aO) < uint32(P) {
		bB = al
		bC = O
		bD = c
		bE = e
		bF = j
		bG = P
		bH = h
		bI = aO
		bJ = i
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b6 = 2
	z = al
	G = O
	Q = b6
	H = P
	am = base.B2i32(b5 == b6)
	R = aO
	I = b5
	goto L
M:
	if am != 0 {
		V = am
		W = R
		goto Q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	S = eb
	goto N
O:
	an = 0
	ed = m.G1
	if ed == 2 {
		goto aQ
	}
	A = I
	ao = S
	aP = R
	b7 = an
	ap = an
	aQ = an
aR:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	aR = an
aT:
	ev = m.G1
	if ev != 0 {
		goto aU
	}
	aq = base.B2i32(A == 0)
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	aU = aq
	aV = ap
aX:
	ez = m.G1
	cb = 0
	if base.B2i32(ez == cb)|base.B2i32(aR == cb) != 0 {
		goto aY
	}
	F = A
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	T = aU
	as = aV
a1:
	eD = m.G1
	if eD == 0 {
		goto a2
	}
	U = as
	aW = aQ
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aR == 1) != 0 {
		goto a4
	}
	at = T
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	aX = at
	aY = U
k:
	eK = m.G1
	if eK != 0 {
		goto a7
	}
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if ce == 0 {
		goto a8
	}
	cf = ce
	cg = F + 4
a9:
	au = cf
	ch = cg
ba:
	eL = m.G1
	if eL == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eW = m.G1
	if eW == 1 {
		k = z
		l = G
		n = c
		o = e
		p = Q
		q = H
		r = S
		s = R
		t = I
		u = 3
		goto a
	}
	aw = av
	goto P
aQ:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 24
	eh = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(J)))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(J)+12))
	el = *(*int32)(unsafe.Add(a, uint32(J)+16))
	em = *(*int32)(unsafe.Add(a, uint32(J)+20))
	en = *(*int32)(unsafe.Add(a, uint32(J)+4))
	A = ei
	ao = en
	aP = ej
	b7 = ek
	ap = el
	aQ = em
	goto aR
l:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cm
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cj
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = cl
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	av = 0
	goto b
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aR = eu
	goto aT
aU:
	aq = b7
	goto aV
aW:
	if aq != 0 {
		aS = aq
		aT = ap
		goto e
	}
	b8 = A & 3
	if b8 != 0 {
		aS = b8
		aT = ap
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	ex = base.B2i32(ar&31 != 5)
	if ar&31 != 5 {
		aS = ex
		aT = ar
		goto e
	}
	b9 = A + 12
	if ar&8192 != 0 {
		goto bc
	}
	ca = b9
bd:
	au = ca
	ch = A + 8
	goto ba
e:
	aU = aS
	aV = aT
	goto aX
bc:
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = ey
	goto bd
aY:
	m.StepsLeft = b - 1
	eA = Fn2338(m, A, 17839784)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		ci = A
		cj = aU
		ck = aV
		cl = aQ
		cm = 0
		goto l
	}
	F = eA
	goto aZ
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(F+12)))
	T = cc
	as = base.B2i32(cc == 2)
	goto a1
a2:
	if as != 0 {
		aX = T
		aY = as
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	U = eF
	aW = eE
	goto a3
a4:
	m.StepsLeft = b - 1
	eH = Fn3402(m, T, U, aW)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eI = m.G1
	if eI == cd {
		ci = F
		cj = T
		ck = U
		cl = aW
		cm = cd
		goto l
	}
	at = eH
	goto a5
a6:
	if at != 0 {
		aX = at
		aY = U
		goto k
	}
	av = 0
	goto b
a7:
	cf = aX
	cg = aY
	goto a9
a8:
	av = 0
	goto b
bb:
	aZ = 0
	if au == aZ {
		a0 = aZ
		goto m
	}
	if uint32(ao) < uint32(au) {
		a0 = aZ
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ch)))
	a0 = base.B2i32(uint32(ao+aP) <= uint32(au+eM))
m:
	av = a0
	goto b
R:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eZ == 0 {
		a9 = z
		ba = c
		aF = Q
		bb = V
		bc = W
		goto h
	}
	cn = base.I32_div_u_s(z, e)
	co = (e*3 + 13) * (base.B2i32(e*cn != z) + cn)
	ax = co + (z - base.B2i32(z != 0))
	ay = co
	goto S
T:
	X = 0
	e1 = m.G1
	if e1 == 2 {
		goto be
	}
	Z = ax
	cp = X
	cq = X
	cr = X
	cs = X
bf:
	fb = m.G1
	if fb == 2 {
		goto bg
	}
	az = X
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	aa = cp
	ab = cq
	aA = cr
	aB = cs
bj:
	fm = m.G1
	if aa != 0 {
		goto bk
	}
	cu = 1
bl:
	if cu != 0 {
		goto bm
	}
	ac = Z
bn:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(az == 1) != 0 {
		goto bo
	}
	ad = aa
bp:
	fu = m.G1
	if fu == 0 {
		goto bq
	}
	aC = ac
	a2 = ab
br:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(az == 2) != 0 {
		goto bs
	}
	a3 = aC
bt:
	fy = m.G1
	if fy == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fJ = m.G1
	if fJ == 1 {
		k = ax
		l = G
		n = c
		o = e
		p = ay
		q = H
		r = V
		s = W
		t = I
		u = 4
		goto a
	}
	aD = a8
	goto U
be:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 20
	e5 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = e6
	cp = fa
	cq = e7
	cr = e8
	cs = e9
	goto bf
g:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = a7
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	a8 = 0
	goto f
bg:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	az = fh
	goto bh
bi:
	ct = Z + 13
	m.StepsLeft = b - 1
	fj = Fn2670(m, ct)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[3]))
	fl = *(*int32)(unsafe.Add(a, _consts[14]))
	aa = base.B2i32(fj == 0)
	ab = ct
	aA = fk
	aB = fl
	goto bj
bk:
	cu = fm
	goto bl
bm:
	fn = m.G1
	cv = 0
	if base.B2i32(fn == cv)|base.B2i32(az == cv) != 0 {
		goto bv
	}
	a1 = Z
bw:
	fq = m.G1
	if fq == 0 {
		goto bx
	}
	ac = a1
	goto bn
bv:
	m.StepsLeft = b - 1
	fo = Fn2662(m, aA, aB, 5, ab)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		a4 = Z
		a5 = aa
		a6 = ab
		a7 = 0
		goto g
	}
	a1 = fo
	goto bw
bx:
	a8 = a1
	goto f
bo:
	m.StepsLeft = b - 1
	fs = Fn2662(m, aA, aB, 8197, 20)
	a = m.M
	b = m.StepsLeft
	cw = 1
	ft = m.G1
	if ft == cw {
		a4 = ac
		a5 = aa
		a6 = ab
		a7 = cw
		goto g
	}
	ad = fs
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(ad+16))) = ac
	aC = ac + 1
	a2 = ad + 12
	goto br
bs:
	cx = 1
	m.StepsLeft = b - 1
	fw = Fn2766(m, aC, cx)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == cx {
		a4 = aC
		a5 = ad
		a6 = a2
		a7 = 2
		goto g
	}
	a3 = fw
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(fz)
	a8 = ad
	goto f
V:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = fL
	goto W
X:
	cy = 1
	m.StepsLeft = b - 1
	fN = Fn3406(m, aD, e, aE, H, G, cy)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == cy {
		k = aD
		l = G
		n = aE
		o = e
		p = ay
		q = H
		r = V
		s = W
		t = I
		u = 5
		goto a
	}
	cz = fN
	goto Y
Z:
	m.G0 = x + 16
	m.StepsLeft = b
	return aF
ab:
	m.StepsLeft = b - 1
	Fn6149(m, aG, 0, 3)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = aG
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = bi
		s = bj
		t = bk
		u = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	fU = *(*int32)(unsafe.Add(a, _consts[17]))
	aH = fU
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2311(m, aH, 16933697, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		k = aH
		l = bl
		n = bm
		o = bn
		p = bo
		q = bp
		r = bq
		s = br
		t = bs
		u = 7
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	fZ = *(*int32)(unsafe.Add(a, _consts[17]))
	aI = fZ
	goto am
an:
	m.StepsLeft = b - 1
	Fn2311(m, aI, 16932729, x)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		k = aI
		l = bt
		n = bu
		o = bv
		p = bw
		q = bx
		r = by
		s = bz
		t = bA
		u = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	f4 = *(*int32)(unsafe.Add(a, _consts[17]))
	bK = f4
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2311(m, bK, 16933471, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = bK
		l = bC
		n = bD
		o = bE
		p = bF
		q = bG
		r = bH
		s = bI
		t = bJ
		u = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, H, I, J, K, e, L, N, c, b, O, P, Q, R, S, T int32
	var U, f, V, W, g, h, i, X, j, Y, k, Z, l, aa, ab, ac int32
	var n, o, ad, p, q, ae, r, s, af, t, u, v, w, ag, x, ah int32
	var ai, aj, y, ak, al, am, z, an, ao, ap, aq, A, B, ar, as, at int32
	var C, D, au, E, av, aw, ax, ay, az, aA, aB, aC, F, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int64
	G = m.G1
	if G == 2 {
		goto b
	}
	c = l0
	b = l1
c:
	O = m.G1
	if O == 2 {
		goto d
	}
	f = 0
e:
	V = m.G1
	if V == 0 {
		goto f
	}
	l = l2
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
i:
	aq = m.G1
	A = 0
	if base.B2i32(aq == A)|base.B2i32(f == A) != 0 {
		goto j
	}
k:
	as = m.G1
	if as == 0 {
		goto l
	}
m:
	at = m.G1
	if at == 0 {
		goto n
	}
a:
	m.StepsLeft = d
	return
b:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 8
	K = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = L
	b = N
	goto c
o:
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = B
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 4
	aC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 8
	m.StepsLeft = d
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	f = U
	goto e
f:
	base.MemoryFill(m, b, int32(0), int32(80))
	W = 152
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = 8
	aG = *(*int64)(unsafe.Add(a, uint32(c+g)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = aG
	if l2 != 0 {
		goto p
	}
q:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	l = Z - 14
	goto g
p:
	h = 44
	aH = *(*int64)(unsafe.Add(a, uint32(l2+h)))
	*(*int64)(unsafe.Add(a, uint32(b+h))) = aH
	i = -64
	X = *(*int32)(unsafe.Add(a, uint32(l2-i)))
	*(*int32)(unsafe.Add(a, uint32(b-i))) = X
	j = 72
	Y = *(*int32)(unsafe.Add(a, uint32(l2+j)))
	*(*int32)(unsafe.Add(a, uint32(b+j))) = Y
	k = 52
	aI = *(*int64)(unsafe.Add(a, uint32(l2+k)))
	*(*int64)(unsafe.Add(a, uint32(b+k))) = aI
	goto q
h:
	switch l {
	case 0:
		goto m
	default:
	case 12:
		goto r
	case 31:
		goto s
	case 36:
		goto t
	case 41:
		goto u
	case 70:
		goto v
	case 78:
		goto w
	case 90:
		goto x
	case 105:
		goto y
	case 107:
		goto z
	case 114:
		goto A
	case 115:
		goto B
	case 121:
		goto C
	case 126:
		goto D
	}
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ao
	aR = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aR
	ap = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ap
	m.StepsLeft = d
	return
A:
	z = 28
	an = *(*int32)(unsafe.Add(a, uint32(c+z)))
	*(*int32)(unsafe.Add(a, uint32(b+z))) = an
	m.StepsLeft = d
	return
B:
	am = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = am
	m.StepsLeft = d
	return
z:
	y = 28
	ak = *(*int32)(unsafe.Add(a, uint32(c+y)))
	*(*int32)(unsafe.Add(a, uint32(b+y))) = ak
	aQ = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aQ
	al = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = al
	m.StepsLeft = d
	return
y:
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aj
	m.StepsLeft = d
	return
x:
	x = 40
	ah = *(*int32)(unsafe.Add(a, uint32(c+x)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ah
	aP = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aP
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+x))) = ai
	m.StepsLeft = d
	return
w:
	r = 24
	s = c + 52
	aN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b+r))) = aN
	af = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = af
	t = 32
	aO = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+t))) = aO
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if v != 0 {
		goto E
	}
	w = c + t
F:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+u))) = ag
	m.StepsLeft = d
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
u:
	ae = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ae
	m.StepsLeft = d
	return
t:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if p == 0 {
		goto a
	}
	q = 8
	aM = *(*int64)(unsafe.Add(a, uint32(p+q)))
	*(*int64)(unsafe.Add(a, uint32(b+q))) = aM
	m.StepsLeft = d
	return
s:
	n = 32
	aK = *(*int64)(unsafe.Add(a, uint32(c+n)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = aK
	o = 40
	aL = *(*int64)(unsafe.Add(a, uint32(c+o)))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = aL
	ad = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(b+o))) = ad
	m.StepsLeft = d
	return
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ab
	aJ = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aJ
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ac
	m.StepsLeft = d
	return
E:
	w = v + u
	goto F
j:
	B = 0
	m.StepsLeft = d - 1
	Fn2330(m, 16855613, B)
	a = m.M
	d = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto o
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	C = 28
	D = 32
	au = *(*int32)(unsafe.Add(a, uint32(c+D)))
	*(*int32)(unsafe.Add(a, uint32(b+C))) = au
	aS = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+D))) = aS
	E = 24
	av = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c+C)))
	*(*int32)(unsafe.Add(a, uint32(b+E))) = aw
	goto a
}
func Fn3521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, c, an, x, r int32
	var ao, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, bm, L, s, bn int32
	var N, aq, ar, bo, y, bp, as, z, bq, br, bs, bt, bu, A, bv, bw int32
	var bx, by, B, O, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH int32
	var bI, P, Q, bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, C int32
	var bT, bU, bV, ay, bW, g, bX, az, bY, bZ, aA, R, d, S, aB, b0 int32
	var f, T, aC, aD, aE, U, aF, V, aG, W, aH, X, aI, Y, aJ, Z int32
	var aa, aK, b1, aL, b2, D, E, b3, aM, ab, b4, b5, aN, b6, t, b7 int32
	var u, b8, b9, aO, ca, cb, ac, cc, F, ad, ae, cd, af, ce, cf, cg int32
	var ch, ci, ag, cj, ck, cl, G, aP, aQ, cm, cn, co, cp, cq, cr, cs int32
	var ah, ct, cu, cv, H, ai, cw, aR, cx, cy, e, cz, cA, cB, aS, cC int32
	var cD, aT, cE, aU, aV, aW, cF, cG, cH, cI, cJ, cK, aj, cL, cM, cN int32
	var aX, cO, aY, ak, j, I, cP, cQ, J, cR, cS, K, cT, aZ, al, cU int32
	var cV, cW, v, cX, am, cY, a0, cZ, c0, a1, a2, c1, k, l, n, o int32
	var p, c2, c3, c4, c5, c6, c7, w, c8, c9, da int32
	h = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	an = h
	x = h
	r = h
	ao = h
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	i = h
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	L = an
	s = ao
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	y = L
m:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(i == as) != 0 {
		goto n
	}
	g = r
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	D = y
	E = x
q:
	b3 = m.G1
	if D != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	u = D
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = E
y:
	cc = m.G1
	if cc == 0 {
		ak = u
		j = ac
		I = g
		goto b
	}
	F = u
	ad = ac
	ae = g
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aY = ad
B:
	ak = F
	j = aY
	I = ae
b:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	J = c
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	K = ak
F:
	cT = m.G1
	if K != 0 {
		goto G
	}
	aZ = 1
H:
	if aZ != 0 {
		goto I
	}
	am = K
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a1 = j
L:
	a2 = a1
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a8
	an = a9
	x = bc
	r = bb
	ao = ba
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto i
j:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = bm
	s = ap
	goto k
l:
	if L != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(c)))
		y = bo << 3
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741823 < uint32(N) {
		F = N
		ad = x
		ae = r
		goto z
	}
	aq = 1
	ar = N << (uint(aq) % 32)
	ak = ar
	j = ar | aq
	I = r
	goto b
n:
	z = 0
	bq = m.G1
	if bq == 2 {
		goto O
	}
	B = z
	O = y
	at = z
	au = z
P:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	av = z
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	P = at
	Q = au
T:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto U
	}
	ax = B
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		k = c
		l = y
		n = x
		o = r
		p = 0
		goto a
	}
	g = ay
	goto o
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bv
	O = bw
	at = by
	au = bx
	goto P
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	ay = 0
	goto c
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, _consts[39]))
	bI = *(*int32)(unsafe.Add(a, _consts[14]))
	P = bI
	Q = bH
	goto T
U:
	m.StepsLeft = b - 1
	bK = Fn5236(m, P, B, O, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto X
	}
	ax = bK
	goto V
W:
	ay = ax
	goto c
p:
	az = g + 12
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bY&32 != 0 {
		goto Y
	}
	aA = az
Z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto aa
	}
	aL = R
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[68]))
	D = b2
	E = aL
	goto q
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bZ
	goto Z
aa:
	d = aA + R<<3 - 8
	S = h
	aB = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = *(*int32)(unsafe.Add(a, uint32(S+b0)))
	T = f & 15
	if uint32(T) < 10 {
		goto ad
	}
	aC = T + 87
ae:
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(aC)
	aD = int32(uint32(f) >> 28)
	if uint32(f) < 2684354560 {
		goto af
	}
	aE = aD + 87
ag:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aE)
	U = int32(uint32(f)>>4) & 15
	if uint32(U) < 10 {
		goto ah
	}
	aF = U + 87
ai:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aF)
	V = int32(uint32(f)>>8) & 15
	if uint32(V) < 10 {
		goto aj
	}
	aG = V + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aG)
	W = int32(uint32(f)>>12) & 15
	if uint32(W) < 10 {
		goto al
	}
	aH = W + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(aH)
	X = int32(uint32(f)>>16) & 15
	if uint32(X) < 10 {
		goto an
	}
	aI = X + 87
ao:
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aI)
	Y = int32(uint32(f)>>20) & 15
	if uint32(Y) < 10 {
		goto ap
	}
	aJ = Y + 87
aq:
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aJ)
	Z = int32(uint32(f)>>24) & 15
	if uint32(Z) < 10 {
		goto ar
	}
	aa = Z + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aa)
	aK = aB + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < uint32(b1) {
		d = d - 8
		S = S + 4
		aB = aK
		goto ac
	}
	aL = aa
	goto ab
ad:
	aC = T | 48
	goto ae
af:
	aE = aD | 48
	goto ag
ah:
	aF = U | 48
	goto ai
aj:
	aG = V | 48
	goto ak
al:
	aH = W | 48
	goto am
an:
	aI = X | 48
	goto ao
ap:
	aJ = Y | 48
	goto aq
ar:
	aa = Z | 48
	goto as
r:
	aM = b3
	goto s
t:
	ab = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto au
	}
	t = ab
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
ax:
	u = t
	goto u
au:
	m.StepsLeft = b - 1
	b5 = Fn5582(m, 16835181, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		k = c
		l = ab
		n = E
		o = g
		p = aN
		goto a
	}
	t = b5
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[68])) = t
	if t == 0 {
		ab = t
		goto at
	}
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = 33
	goto w
x:
	aO = 1
	m.StepsLeft = b - 1
	ca = Fn6295(m, g, u, aO, s)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aO {
		k = c
		l = u
		n = E
		o = g
		p = 2
		goto a
	}
	ac = ca
	goto y
A:
	af = 0
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	G = F
	aP = af
	aQ = af
az:
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	ah = af
aB:
	ct = m.G1
	if ct == 0 {
		goto aC
	}
	H = aP
	ai = aQ
aD:
	cw = m.G1
	aR = 0
	if base.B2i32(cw == aR)|base.B2i32(ah == aR) != 0 {
		goto aE
	}
	e = H
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ah == 1) != 0 {
		goto aI
	}
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		k = c
		l = F
		n = ad
		o = ae
		p = 3
		goto a
	}
	aY = aX
	goto B
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = cj
	aP = cl
	aQ = ck
	goto az
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aX = 0
	goto d
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ah = cs
	goto aB
aC:
	cu = *(*int32)(unsafe.Add(a, _consts[33]))
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	H = cv
	ai = cu
	goto aD
aE:
	m.StepsLeft = b - 1
	cx = Fn2662(m, H, ai, 10, 20)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aV = H
		aW = 0
		goto e
	}
	e = cx
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cA&-253953 | 57344
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		aV = e
		aW = aS
		goto e
	}
	goto aJ
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&16384 != 0 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = G
	aU = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aU
	aX = e
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&-229377 | 32768
	aU = G
	goto aM
C:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	J = base.B2i32(cQ != 1)
	goto D
E:
	if J != 0 {
		a2 = j
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, _consts[69]))
	K = cS
	goto F
G:
	aZ = cT
	goto H
I:
	al = K
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto aO
	}
	v = al
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
aR:
	am = v
	goto J
aO:
	m.StepsLeft = b - 1
	cV = Fn5582(m, 16900648, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = J
		l = al
		n = j
		o = I
		p = 4
		goto a
	}
	v = cV
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[69])) = v
	if v == 0 {
		al = v
		goto aN
	}
	goto aR
K:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn6295(m, j, am, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = J
		l = am
		n = j
		o = I
		p = 5
		goto a
	}
	a1 = cZ
	goto L
N:
	m.G0 = s + 16
	m.StepsLeft = b
	return a2
}
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK, aL, aM, aN, n, e int32
	var Q, R, S, T, U, aO, aP, aQ, aR, aS, aT, aU, V, aV, W, X int32
	var aW, aX, Y, w, x, r, s, y, aY, Z, o, t, aZ, z, u, A int32
	var c, j, a0, B, C, a1, D, p, a2, E, a3, aa, a4, ab, a5, a6 int32
	var a7, ac, ad, a8, f, k, ae, a9, af, ag, ba, bb, bc, bd, be, ah int32
	var bf, bg, F, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, v, bq int32
	var G, H, br, ak, bs, bt, bu, bv, bw, bx, by, bz, al, bA, bB, bC int32
	var bD, bE, am, an, ao, I, bF, ap, J, K, bG, g, bH, aq, ar, bI int32
	var bJ, as, L, N, bK, bL, O, at, bM, au, av, aw, P, bN, ax, ay int32
	var az, q, aA, aB, l, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX int32
	i = 0
	aC = m.G1
	if aC == 2 {
		goto f
	}
	n = l0
	e = l1
	Q = i
	R = i
	S = i
	T = i
	U = i
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	V = i
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	w = Q
	x = R
	r = S
	s = T
	y = U
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	o = w
	t = x
m:
	aZ = m.G1
	if aZ|t == 0 {
		goto n
	}
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(V == af) != 0 {
		goto o
	}
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	am = o
	an = t
	ao = r
	I = s
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	ap = an
t:
	J = ap
	K = I
d:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	aB = K
v:
	l = aB
a:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aH
	e = aN
	Q = aI
	R = aJ
	S = aK
	T = aL
	U = aM
	goto g
x:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 28
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = aU
	goto i
j:
	W = m.G0
	X = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if aW&4 != 0 {
		goto y
	}
	Y = X
z:
	w = Y
	x = base.B2i32(e == 0)
	r = W
	s = X
	y = W
	goto k
y:
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Y = aX
	goto z
l:
	if x != 0 {
		l = s
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w+56)))
	o = Z
	t = base.B2i32(1073741824 <= uint32(Z))
	goto m
n:
	z = o << 2
	u = r - (z+15)&-16
	m.G0 = u
	if z != 0 {
		goto A
	}
B:
	A = e
	c = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch a0 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		l = j
		goto a
	default:
		f = c
		k = j
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ae != 0 {
		A = f
		c = ae
		goto C
	}
	J = f
	K = k
	goto d
A:
	base.MemoryFill(m, u, int32(0), z)
	goto B
D:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if a6&8 != 0 {
		l = j
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(u+a7<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a8 = base.B2i32(ac < ad)
	if ac < ad {
		am = A
		an = a8
		ao = c
		I = j
		goto r
	}
	f = A
	k = j
	goto b
E:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if B == 69 {
		goto F
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[70]))))
	if C == 0 {
		f = c
		k = C
		goto b
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[71]))))
	D = a1 + 17844480
	p = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a2 == 79 {
		goto H
	}
	E = p + 4
	if C<<2 != E {
		D = D + 1
		p = E
		goto G
	}
	f = c
	k = E
	goto b
F:
	J = c
	K = j
	goto d
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(p+a3)))
	if aa == 0 {
		f = c
		k = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = u + a4<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
	f = c
	k = p
	goto b
o:
	ag = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	F = 4
	ai = ag
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	aj = ag
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	G = F
	H = ai
N:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(aj == ak) != 0 {
		goto O
	}
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bD = m.G1
	if bD == 1 {
		goto x
	}
	goto p
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	F = bf
	ai = bg
	goto J
S:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = H
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	goto R
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = bn
	goto L
M:
	bp = m.G0
	v = bp - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	G = bq
	H = v
	goto N
O:
	m.StepsLeft = b - 1
	Fn2311(m, G, 16916280, H)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if e == ao {
		l = I
		goto a
	}
	ap = am
	goto t
u:
	g = e
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if bH != 2 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[70]))))
	if ar == 0 {
		goto e
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1)+uint32(_consts[71]))))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	as = bJ + 168
	L = bI + 17844480
	N = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch bK - 67 {
	case 0:
		goto V
	default:
	case 12:
		goto W
	}
c:
	ax = N + 4
	if ax != ar<<2 {
		L = L + 1
		N = ax
		goto U
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = 4
	q = *(*int32)(unsafe.Add(a, uint32(g+az)))
	*(*int32)(unsafe.Add(a, uint32(ay+az))) = q
	if q != 0 {
		goto X
	}
Y:
	aA = 1
	if g == J {
		l = aA
		goto a
	}
	if q != 0 {
		g = q
		goto T
	}
	aB = aA
	goto v
V:
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bN - 1
	goto c
W:
	bL = *(*int32)(unsafe.Add(a, uint32(g+24)))
	O = *(*int32)(unsafe.Add(a, uint32(N+bL)))
	at = O + 28
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bM - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if au != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aw = 4
	P = *(*int32)(unsafe.Add(a, uint32(O+aw)))
	*(*int32)(unsafe.Add(a, uint32(av+aw))) = P
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P+8))) = av
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = ay
	goto Y
w:
	m.G0 = y
	m.StepsLeft = b
	return l
}
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, d, j, k, f, l, al, am, an, n, o, bc, bd, be, bf, bg int32
	var bh, bi, i, bj, bk, p, W, ao, A, b, q, bl, bm, ap, bn, J int32
	var D, bo, aq, bp, ar, bq, br, bs, bt, bu, bv, bw, X, bx, by, bz int32
	var bA, bB, bC, bD, as, bE, bF, Y, at, K, bG, au, bH, bI, av, bJ int32
	var bK, bL, bM, bN, bO, aw, bP, bQ, bR, bS, bT, Z, bU, aa, bV, ax int32
	var ab, L, bW, ay, bX, az, bY, E, bZ, aA, aB, aC, aD, b0, N, O int32
	var P, Q, b1, aE, b2, b3, ac, b4, aF, aG, aH, b5, b6, B, C, F int32
	var aI, aJ, b7, G, H, I, b8, b9, ca, ad, cb, cc, R, cd, S, T int32
	var ce, cf, cg, aK, aL, ch, aM, aN, aO, aP, ci, cj, ae, U, af, ag int32
	var ah, ai, aj, ck, cl, cm, cn, V, aQ, aR, ak, aS, aT, aU, co, cp int32
	var cq, aV, cr, aW, h, cs, r, s, t, u, v, w, x, y, ct, cu int32
	var cv, cw, cx, cy, g, cz, cA, cB int32
	z = 0
	aX = m.G1
	if aX == 2 {
		goto d
	}
	d = l0
	j = l1
	k = l2
	f = l3
	l = l4
	al = z
	am = z
	an = z
	n = z
	o = z
e:
	bc = m.G1
	if bc == 2 {
		goto f
	}
	i = z
g:
	bj = m.G1
	if bj == 0 {
		goto h
	}
	A = al
	b = am
	q = an
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	J = k
	D = A
k:
	bo = m.G1
	if D != 0 {
		goto l
	}
	aq = 1
m:
	if aq != 0 {
		goto n
	}
	ab = J
	L = D
o:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	E = L
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	aC = ab
	aD = E
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	N = aC
	O = aD
	P = q
	Q = n
u:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	ac = d
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	B = ac
	C = N
	F = O
	aI = P
	aJ = Q
y:
	b7 = m.G1
	if b7 == 0 {
		goto z
	}
	G = aI
	H = aJ
	I = o
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	ad = f
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	R = ad
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	S = C
	T = R
G:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	cg = m.G1
	if cg == 0 {
		goto J
	}
	aK = S
	aL = T
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	ae = B
	U = aK
	af = aL
	ag = F
	ah = G
	ai = H
	aj = I
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
O:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
Q:
	cn = m.G1
	if cn == 0 {
		goto R
	}
	V = ae
	aQ = U
	aR = af
	ak = ag
	aS = ah
	aT = ai
	aU = aj
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(i == 6) != 0 {
		goto T
	}
	aV = V
U:
	cr = m.G1
	if cr != 0 {
		goto V
	}
	aW = base.B2i32(aV != 0)
W:
	h = aW
a:
	cs = m.G1
	if cs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 40
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a2
	j = bb
	k = a3
	f = a4
	l = a5
	al = a7
	am = a6
	an = a8
	n = a9
	o = ba
	goto e
b:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = y
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = x
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = c
	return 0
f:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	i = bi
	goto g
h:
	bk = m.G0
	p = bk - 48
	m.G0 = p
	W = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	ao = p + 16
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ao
	A = W
	b = p
	q = ao
	goto i
j:
	switch k {
	case 0:
	case 1:
		aC = k
		aD = A
		goto s
	case 2, 3:
		B = d
		C = k
		F = A
		aI = q
		aJ = n
		goto y
	default:
		ae = d
		U = k
		af = f
		ag = A
		ah = q
		ai = n
		aj = o
		goto M
	}
	if l != 0 {
		V = d
		aQ = k
		aR = f
		ak = A
		aS = q
		aT = n
		aU = o
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = bm + 52
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	J = ap
	D = bn
	goto k
l:
	aq = bo
	goto m
n:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(i == ar) != 0 {
		goto Y
	}
	aa = J
Z:
	bV = m.G1
	if bV != 0 {
		goto aa
	}
	ax = aa >> 1
ab:
	ab = aa
	L = ax
	goto o
Y:
	bq = m.G1
	if bq == 2 {
		goto ac
	}
	X = d
ad:
	bx = m.G1
	if bx == 2 {
		goto ae
	}
	as = 0
af:
	bE = m.G1
	if bE == 0 {
		goto ag
	}
	K = X
ah:
	bG = m.G1
	au = 0
	if base.B2i32(bG == au)|base.B2i32(as == au) != 0 {
		goto ai
	}
	av = K
aj:
	bJ = m.G1
	if bJ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		r = d
		s = J
		t = f
		u = D
		v = q
		w = n
		x = o
		y = 0
		goto b
	}
	aa = Z
	goto Z
ac:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = bw
	goto ad
al:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aw
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = K
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aw
	Z = 0
	goto c
ae:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	as = bD
	goto af
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(bF - -64)))
	if !(0 <= Y+1073741824) {
		K = Y
		goto ah
	}
	at = 1
	Z = Y<<(uint(at)%32) | at
	goto c
ai:
	m.StepsLeft = c - 1
	bH = Fn1576(m, K)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto al
	}
	av = bH
	goto aj
ak:
	Z = av
	goto c
aa:
	ax = D
	goto ab
p:
	ay = 0
	m.StepsLeft = c - 1
	bX = Fn3465(m, d, L, -1, 17, ay, ay)
	a = m.M
	c = m.StepsLeft
	az = 1
	bY = m.G1
	if bY == az {
		r = d
		s = ab
		t = f
		u = L
		v = q
		w = n
		x = o
		y = az
		goto b
	}
	E = bX
	goto q
r:
	aA = j + 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aB
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
	*(*int32)(unsafe.Add(a, uint32(aB+4))) = E
	h = 1
	goto a
t:
	N = b + 16
	O = 0
	P = b + 40
	Q = b + 44
	goto u
v:
	aE = 1
	m.StepsLeft = c - 1
	b2 = Fn3568(m, d, N, aE, f, l, 0, P, Q)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == aE {
		r = d
		s = N
		t = f
		u = O
		v = P
		w = Q
		x = o
		y = 2
		goto b
	}
	ac = b2
	goto w
x:
	if ac == 0 {
		h = O
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aF != 0 {
		aG = j + 12
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		*(*int32)(unsafe.Add(a, uint32(aH+4))) = aF
		b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(aG))) = b5
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b6+8))) = aH
		h = 1
		goto a
	}
	h = 1
	goto a
z:
	G = b + 16
	H = b + 40
	I = b + 44
	goto A
B:
	m.StepsLeft = c - 1
	b9 = Fn3568(m, B, G, C, f, l, 0, H, I)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		r = B
		s = C
		t = f
		u = F
		v = G
		w = H
		x = I
		y = 3
		goto b
	}
	ad = b9
	goto C
D:
	if ad == 0 {
		h = F
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = cc
	goto E
F:
	if R != 0 {
		aK = C
		aL = R
		goto K
	}
	S = base.B2i32(C == 2)
	T = b + 16
	goto G
H:
	m.StepsLeft = c - 1
	Fn3569(m, B, j, T, l, S)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = B
		s = S
		t = T
		u = F
		v = G
		w = H
		x = I
		y = 4
		goto b
	}
	goto I
J:
	h = 1
	goto a
L:
	aM = 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aN == 0 {
		h = aM
		goto a
	}
	aO = j + 12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = aN
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cj+8))) = aP
	h = aM
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto O
P:
	m.StepsLeft = c - 1
	Fn2330(m, 16873812, b)
	a = m.M
	c = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		r = ae
		s = U
		t = af
		u = ag
		v = ah
		w = ai
		x = aj
		y = 5
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = c - 1
	cp = Fn3475(m, V, j, l, 0)
	a = m.M
	c = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		r = V
		s = aQ
		t = aR
		u = ak
		v = aS
		w = aT
		x = aU
		y = 6
		goto b
	}
	aV = cp
	goto U
V:
	aW = ak
	goto W
X:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
}
func Fn3580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, g, A, B, k, o, T, U, V, W, X, Y, aU, aV, aW int32
	var aX, aY, aZ, a0, C, a1, a2, l, Z, a3, a4, D, E, aa, ab, n int32
	var F, r, e, s, t, a5, G, ac, H, u, v, a6, ad, ae, a7, a8 int32
	var h, a9, I, af, ag, w, x, ba, J, i, ah, y, ai, bb, aj, ak int32
	var K, bc, bd, al, am, an, L, ao, N, j, O, be, bf, ap, bg, aq int32
	var bh, p, P, bi, z, Q, bj, ar, bk, as, R, bl, S, bm, bn, bo int32
	var bp, at, au, av, aw, ax, bq, q, ay, az, aA, aB, aC, aD, br, bs int32
	var bt, bu, bv, bw, d, bx, by, bz int32
	f = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	g = l0
	A = l1
	B = l2
	k = l3
	o = l4
	T = f
	U = f
	V = f
	W = f
	X = f
	Y = f
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = f
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = T
	F = U
	r = V
	e = W
	s = X
	t = Y
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	u = n
	v = F
k:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(C == ad) != 0 {
		goto l
	}
	h = v
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	af = r
o:
	ag = u
	w = h
	x = af
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	L = k
	ao = ag
	N = w
	j = x
	O = s
r:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(C == 1) != 0 {
		goto s
	}
	aq = g
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 44
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aJ
	A = aT
	B = aK
	k = aL
	o = aM
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	goto e
c:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aD
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = t
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 44
	m.StepsLeft = b
	return 0
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	C = a0
	goto g
h:
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l
	if a3&4 != 0 {
		goto v
	}
	D = Z
w:
	E = *(*int32)(unsafe.Add(a, uint32(D+32)))
	aa = *(*int32)(unsafe.Add(a, uint32(E+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(E+8)))
	n = ab
	F = base.B2i32(uint32(ab) < uint32(aa+36))
	r = aa
	e = l
	s = D
	t = E
	goto i
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	D = a4
	goto w
j:
	if F == 0 {
		goto x
	}
	if uint32(n) <= 35 {
		goto y
	}
	H = n
z:
	u = H
	v = H + 12
	goto k
x:
	ag = n
	w = t
	x = r
	goto p
y:
	G = n
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = G << 1
	if uint32(G) < 18 {
		G = ac
		goto A
	}
	H = ac
	goto z
l:
	ae = 1
	m.StepsLeft = b - 1
	a7 = Fn2766(m, v, ae)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == ae {
		ay = k
		az = u
		aA = v
		aB = r
		aC = s
		aD = 0
		goto c
	}
	h = a7
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(s+32))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = u
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	af = I
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = x + 36
	J = 0
	i = w + x
	*(*int32)(unsafe.Add(a, uint32(i+16))) = J
	ah = 12
	y = i + ah
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	bb = *(*int32)(unsafe.Add(a, uint32(g+ah)))
	aj = bb + 56
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + ai
	*(*int32)(unsafe.Add(a, uint32(i+40))) = J
	*(*int64)(unsafe.Add(a, uint32(i+32))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(i+28))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+24))) = ak
	K = i + 44
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bd = bc & 240
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bd)
	if k != 0 {
		goto B
	}
	al = y
C:
	if o != 0 {
		goto D
	}
	am = y
E:
	if k != 0 {
		goto F
	}
	an = o
G:
	L = an
	ao = K
	N = al
	j = y
	O = J
	goto r
B:
	al = k
	goto C
D:
	am = o
	goto E
F:
	an = am
	goto G
s:
	m.StepsLeft = b - 1
	bf = Fn3559(m, g, e, B, N, L)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bg = m.G1
	if bg == ap {
		ay = L
		az = ao
		aA = N
		aB = j
		aC = O
		aD = ap
		goto c
	}
	aq = bf
	goto t
u:
	if aq == 0 {
		q = O
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p == 0 {
		goto b
	}
	P = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	z = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if bi&-2 == 2 {
		goto I
	}
	if z != 0 {
		P = z
		goto H
	}
b:
	bp = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if bp == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(at+4))) = j
	*(*int32)(unsafe.Add(a, uint32(j+8))) = at
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av == 0 {
		q = au
		goto a
	}
	aw = A + 12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = av
	*(*int32)(unsafe.Add(a, uint32(aw))) = j
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bq+8))) = ax
	q = au
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
I:
	if z != 0 {
		goto K
	}
L:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if bk&-2 != 2 {
		goto M
	}
	S = p
N:
	bm = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if bm != 71 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(S+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if j != bo {
		goto b
	}
	q = 1
	goto a
K:
	Q = z
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bj&-2 == 2 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ar != 0 {
		Q = ar
		goto O
	}
	goto L
M:
	as = p
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(as+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if bl&-2 != 2 {
		as = R
		goto P
	}
	S = R
	goto N
J:
	q = 2
	goto a
}
func Fn3604(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn5258(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 8
	u = e + 32
	v = l + 16
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn5182(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn5185(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn5258(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn3636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, g, f, h, C, p, q, r, D, aj, ak, i, a3, a4, a5 int32
	var a6, a7, a8, a9, E, ba, bb, F, s, al, bc, bd, R, be, am, bf int32
	var S, an, j, bg, ao, bh, ap, t, bi, aq, bj, T, bk, ar, u, bl int32
	var as, bm, v, U, V, at, w, bn, au, bo, W, G, av, aw, x, H int32
	var y, z, ax, c, k, A, bp, bq, ay, az, B, br, aA, bs, X, aB int32
	var Y, l, bt, aC, aD, bu, bv, bw, I, J, Z, bx, K, aa, by, aE int32
	var bz, aF, aG, bA, n, L, N, bB, bC, aH, bD, O, bE, aI, aJ, aK int32
	var bF, bG, ab, P, ac, bH, Q, bI, bJ, bK, aL, ad, ae, bL, aM, bM int32
	var af, ag, ah, ai, bN, bO, bP, bQ, bR, bS, e, bT, bU, bV int32
	o = 0
	aN = m.G1
	if aN == 2 {
		goto r
	}
	g = l0
	f = l1
	h = l2
	C = l3
	p = l4
	q = l5
	r = l6
	D = l7
	aj = o
	ak = o
	i = o
s:
	a3 = m.G1
	if a3 == 2 {
		goto t
	}
	E = o
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	ax = o
	c = aj
	k = ak
	A = i
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	l = k
y:
	bt = m.G1
	aC = 0
	if base.B2i32(bt == aC)|base.B2i32(E == aC) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	L = f
	N = A
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(E == 1) != 0 {
		goto D
	}
	O = L
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	ab = O
	P = l
	ac = N
f:
	bH = m.G1
	if bH != 0 {
		goto G
	}
	Q = c + 28
H:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(E == 2) != 0 {
		goto I
	}
	aL = Q
J:
	ad = aL
	ae = P
g:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 44
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aS
	f = a2
	h = aT
	C = aU
	p = aV
	q = aW
	r = aX
	D = aY
	aj = aZ
	ak = a0
	i = a1
	goto s
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = ai
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ah
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 44
	m.StepsLeft = b
	return 0
t:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = a9
	goto u
v:
	bb = m.G0
	F = bb - 32
	m.G0 = F
	s = 1
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = s
	if g == 0 {
		y = s
		z = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if uint32(al) < 2 {
		y = s
		z = i
		goto b
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if bc&96 != 32 {
		y = s
		z = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+24)))
	R = *(*int32)(unsafe.Add(a, uint32(bd+al<<2-4)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if be != 90 {
		y = s
		z = i
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if am != 0 {
		goto L
	}
	aw = i
M:
	x = 0
	H = aw
d:
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = x
	y = x
	z = H
b:
	ax = base.B2i32(f == 0)
	c = F
	k = y
	A = z
	goto w
L:
	bf = *(*int32)(unsafe.Add(a, uint32(R+24)))
	S = bf
	an = am
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch bg - 8 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		G = j
	}
e:
	av = an - 1
	if av != 0 {
		S = S + 4
		an = av
		goto N
	}
	aw = G
	goto M
P:
	U = *(*int32)(unsafe.Add(a, uint32(j+16)))
	V = base.B2i32(U == 0)
	if U == 0 {
		G = V
		goto e
	}
	at = 0
	w = U
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	switch bn - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		W = at
		goto i
	default:
	case 27:
		goto Q
	case 59:
		goto R
	}
	W = 1
i:
	if W == 0 {
		G = V
		goto e
	}
	x = 1
	H = V
	goto d
O:
	ao = 1
	bh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ap = 0
	t = bh
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	switch bi - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		T = ap
		goto k
	default:
	case 27:
		goto S
	case 59:
		goto T
	}
	T = 1
k:
	if T != 0 {
		x = ao
		H = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ar = 0
	u = bk
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	switch bl - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		v = ar
		goto m
	default:
	case 27:
		goto U
	case 59:
		goto V
	}
	v = 1
m:
	if v != 0 {
		x = ao
		H = v
		goto d
	}
	G = v
	goto e
T:
	bj = *(*int32)(unsafe.Add(a, uint32(t+16)))
	t = bj
	goto j
S:
	aq = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aq != 0 {
		t = aq
		goto j
	}
	T = ap
	goto k
V:
	bm = *(*int32)(unsafe.Add(a, uint32(u+16)))
	u = bm
	goto l
U:
	as = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if as != 0 {
		u = as
		goto l
	}
	v = ar
	goto m
R:
	bo = *(*int32)(unsafe.Add(a, uint32(w+16)))
	w = bo
	goto h
Q:
	au = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if au != 0 {
		w = au
		goto h
	}
	W = at
	goto i
x:
	if ax != 0 {
		ab = f
		P = k
		ac = A
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bq != 12 {
		ab = f
		P = k
		ac = A
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ay == 0 {
		Y = k
		goto n
	}
	az = 0
	B = ay
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	switch br - 10 {
	case 0, 20, 32, 41, 44, 52, 58, 69, 72, 82, 86, 98, 101, 113, 115, 123, 131, 133, 134:
		X = az
		goto p
	default:
	case 27:
		goto W
	case 59:
		goto X
	}
	X = 1
p:
	if X == 0 {
		Y = k
		goto n
	}
	aB = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	Y = aB
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	l = Y
	goto y
X:
	bs = *(*int32)(unsafe.Add(a, uint32(B+16)))
	B = bs
	goto o
W:
	aA = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if aA != 0 {
		B = aA
		goto o
	}
	X = az
	goto p
z:
	aD = 0
	m.StepsLeft = b - 1
	Fn3492(m, p, f, c, aD, r)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		af = f
		ag = l
		ah = A
		ai = aD
		goto c
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bw | 2
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J == 0 {
		n = I
		goto a
	}
	Z = J
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	K = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if bx&-2 == 2 {
		goto Z
	}
	if K != 0 {
		Z = K
		goto Y
	}
	n = I
a:
	L = c + 28
	N = n
	goto C
Z:
	if K != 0 {
		goto aa
	}
ab:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if bz != 2 {
		n = I
		goto a
	}
	aF = 0
	aG = J + 12
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bA != 3 {
		n = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 5
	n = aF
	goto a
aa:
	aa = K
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)))
	if by&-2 == 2 {
		n = I
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aE != 0 {
		aa = aE
		goto ac
	}
	goto ab
D:
	m.StepsLeft = b - 1
	bC = Fn3649(m, g, h, N, C, L, p, q, r, D)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bD = m.G1
	if bD == aH {
		af = L
		ag = l
		ah = N
		ai = aH
		goto c
	}
	O = bC
	goto E
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aI == 0 {
		ad = O
		ae = l
		goto g
	}
	aJ = q + 12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = aI
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+8))) = aK
	ad = O
	ae = l
	goto g
G:
	Q = ab
	goto H
I:
	m.StepsLeft = b - 1
	bJ = Fn3649(m, g, h, 0, C, Q, p, q, r, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		af = Q
		ag = P
		ah = ac
		ai = 2
		goto c
	}
	aL = bJ
	goto J
K:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM&1 == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ae == bM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM | 4096
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
}
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aE, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, k, h, c, z, G, A, S, ac, ad, ae, af, T, aV int32
	var aW, aX, aY, aZ, a0, a1, l, a2, a3, ag, ah, a4, a5, w, C, j int32
	var D, a6, ai, a7, a8, a9, ba, bb, bc, bd, aj, be, ak, H, bf, bg int32
	var I, U, J, K, bh, L, V, bi, al, bj, bk, bl, bm, bn, bo, bp int32
	var W, bq, d, br, am, bs, X, e, bt, an, bu, ao, bv, n, bw, Y int32
	var ap, f, bx, by, bz, N, bA, O, bB, aq, bC, bD, B, bE, ar, P int32
	var bF, as, bG, bH, x, bI, at, E, bJ, bK, bL, Z, aa, bM, Q, bN int32
	var au, bO, bP, F, bQ, ab, av, aw, ax, ay, az, bR, bS, aA, bT, bU int32
	var R, bV, aB, aC, aD, bW, o, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bh
	y = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	k = l0
	h = l1
	c = l2
	z = l3
	G = l4
	A = l5
	S = l6
	ac = y
	ad = y
	ae = y
	af = y
	T = y
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	l = y
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	w = ac
	C = ad
	j = ae
	D = af
h:
	a6 = m.G1
	ai = 0
	if base.B2i32(a6 == ai)|base.B2i32(l == ai) != 0 {
		goto i
	}
	d = D
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	X = C
	e = T
l:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 1) != 0 {
		goto m
	}
	n = w
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	f = X
p:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 2) != 0 {
		goto q
	}
r:
	bz = m.G1
	if bz != 0 {
		goto s
	}
	N = base.B2i32(A == 0)
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	O = N
v:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto w
	}
	B = n
x:
	bE = m.G1
	if bE == 0 {
		goto y
	}
	P = O
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(l == 4) != 0 {
		goto A
	}
	x = B
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	E = P
D:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 5) != 0 {
		goto E
	}
F:
	bL = m.G1
	if bL == 0 {
		aw = h
		ax = c
		ay = E
		az = x
		goto G
	}
	Z = E
	aa = x
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	Q = h
J:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(l == 6) != 0 {
		goto K
	}
	F = c
L:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	av = Q
N:
	aw = av
	ax = F
	ay = Z
	az = aa
G:
	bR = m.G1
	if bR == 0 {
		goto O
	}
P:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 7) != 0 {
		goto Q
	}
	R = k
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aJ
	h = aU
	c = aK
	z = aL
	G = aM
	A = aN
	S = aO
	ac = aQ
	ad = aP
	ae = aR
	af = aS
	T = aT
	goto d
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 48
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto f
g:
	a3 = m.G0
	ag = a3 + -64
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h+44)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ah+364)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = ah + 332
	C = a4
	j = ag
	D = a5
	goto h
i:
	a7 = m.G1
	if a7 == 2 {
		goto U
	}
	aj = 0
V:
	be = m.G1
	if be == 0 {
		goto W
	}
X:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(aj == al) != 0 {
		goto Y
	}
Z:
	bk = m.G1
	if bk == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bq = m.G1
	if bq == 1 {
		o = h
		p = c
		q = A
		r = w
		s = C
		t = D
		u = T
		v = 0
		goto a
	}
	d = W
	goto j
ab:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	W = 0
	goto b
U:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	aj = bd
	goto V
W:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(uint32(ak) <= uint32(D)) {
		goto X
	}
	H = D - ak
	bf = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	I = 0
	U = bf - 1
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(uint32(U-I)>>1) + I
	K = *(*int32)(unsafe.Add(a, uint32(bg+J<<2)))
	if K == H {
		goto ad
	}
	bh = base.B2i32(uint32(K) < uint32(H))
	if uint32(K) < uint32(H) {
		goto ae
	}
	L = I
af:
	if uint32(K) < uint32(H) {
		goto ag
	}
	V = J - 1
ah:
	if uint32(L) <= uint32(V) {
		I = L
		U = V
		goto ac
	}
	W = L + C - 1
	goto b
ad:
	W = C + J
	goto b
ae:
	L = J + 1
	goto af
ag:
	V = U
	goto ah
Y:
	m.StepsLeft = b - 1
	Fn7188(m, 16785377, 16875497, 63, 16850564)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ab
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = c + 4
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	X = am
	e = bs
	goto l
m:
	an = 0
	m.StepsLeft = b - 1
	bu = Fn3465(m, k, d, e, 40, an, an)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bv = m.G1
	if bv == ao {
		o = h
		p = c
		q = A
		r = w
		s = X
		t = d
		u = e
		v = ao
		goto a
	}
	n = bu
	goto n
o:
	Y = z + 12
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = n
	f = Y
	goto p
q:
	m.StepsLeft = b - 1
	Fn3492(m, k, c, z, 0, h)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		o = h
		p = c
		q = A
		r = n
		s = f
		t = d
		u = e
		v = 2
		goto a
	}
	goto r
s:
	N = A
	goto t
u:
	if N != 0 {
		Z = N
		aa = n
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 5
	O = j + 32
	goto v
w:
	aq = 1
	m.StepsLeft = b - 1
	bC = Fn3468(m, k, d, e, 41, aq, O)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aq {
		o = h
		p = c
		q = O
		r = n
		s = f
		t = d
		u = e
		v = 3
		goto a
	}
	B = bC
	goto x
y:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 5
	P = j + 16
	goto z
A:
	as = 1
	m.StepsLeft = b - 1
	bG = Fn3468(m, k, d, e, 49, as, P)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == as {
		o = h
		p = c
		q = P
		r = B
		s = f
		t = d
		u = e
		v = 4
		goto a
	}
	x = bG
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = at
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(at+4))) = x
	E = S + 3
	goto D
E:
	m.StepsLeft = b - 1
	Fn3643(m, k, h, c, z, E)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		o = h
		p = c
		q = E
		r = x
		s = f
		t = d
		u = e
		v = 5
		goto a
	}
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 5
	Q = j + 48
	goto J
K:
	au = 1
	m.StepsLeft = b - 1
	bO = Fn3468(m, k, d, e, 49, au, Q)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == au {
		o = Q
		p = c
		q = Z
		r = aa
		s = f
		t = d
		u = e
		v = 6
		goto a
	}
	F = bO
	goto L
M:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = F
	av = ab
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	goto P
Q:
	aA = 1
	m.StepsLeft = b - 1
	bT = Fn3468(m, k, d, e, 73, aA, j)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aA {
		o = aw
		p = ax
		q = ay
		r = az
		s = f
		t = d
		u = e
		v = 7
		goto a
	}
	R = bT
	goto R
S:
	aB = z + 12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = aC
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = R
	aD = G + 28
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bW + 1
	m.G0 = j - -64
	goto T
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, aa, ab, ac, ad, q, ae, af, r, s, ag, ah, ai, aj, ak, al int32
	var am, i, an, H, ao, ap, j, aq, ar, k, as, I, at, au, t, av int32
	var l, aw, u, ax, ay, az, aA, aB, v, aC, aD, J, K, aE, aF, aG int32
	var aH, aI, aJ, aK, w, aL, aM, aN, n, x, aO, L, aP, aQ, g, aR int32
	var aS, N, aT, aU, O, P, aV, aW, aX, aY, aZ, a0, y, a1, a2, a3 int32
	var Q, a4, R, a5, z, A, a6, a7, a8, a9, ba, bb, B, bc, bd, be int32
	var bf, C, bg, b, S, f, T, e, U, V, W, d, D, o, X, Y float64
	var h, E, bh, F, G float64
	var p int64
	Z = m.G1
	if Z == 2 {
		goto e
	}
	r = l0
	s = l1
	C = float64(0)
f:
	ag = m.G1
	if ag == 2 {
		goto g
	}
	i = 0
h:
	an = m.G1
	H = 0
	if base.B2i32(an == H)|base.B2i32(i == H) != 0 {
		goto i
	}
	b = C
j:
	ap = m.G1
	if ap != 0 {
		goto k
	}
	j = base.B2i32(base.F64_gt(base.F64_abs(b), float64(1)) == 0)
l:
	aq = m.G1
	if aq == 0 {
		goto m
	}
	k = j
n:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	t = k
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	E = b
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	R = t
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	bf = *(*float64)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = ae
	s = af
	C = bf
	goto f
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = A
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*float64)(unsafe.Add(a, uint32(B)+8)) = G
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 16
	m.StepsLeft = c
	return 0
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	i = am
	goto h
i:
	m.StepsLeft = c - 1
	bg = Fn4094(m, s)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		z = r
		G = C
		A = 0
		goto b
	}
	b = bg
	goto j
k:
	j = r
	goto l
m:
	if j != 0 {
		t = j
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[72]))
	k = ar
	goto n
o:
	m.StepsLeft = c - 1
	Fn2311(m, k, 16798525, 0)
	a = m.M
	c = m.StepsLeft
	I = 1
	at = m.G1
	if at == I {
		z = k
		G = b
		A = I
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	p = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if 1072693248 <= uint32(l) {
		goto x
	}
	if uint32(l) <= 1071644671 {
		goto y
	}
	if p < 0 {
		goto z
	}
	W = float64(1)
	d = base.F64_mul(base.F64_sub(W, b), float64(0.5))
	D = base.F64_sqrt(d)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(D) & -4294967296)
	X = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), W)), D), base.F64_div(base.F64_sub(d, base.F64_mul(o, o)), base.F64_add(D, o))), o)
	Y = base.F64_add(X, X)
A:
	h = Y
a:
	E = h
	goto t
x:
	if 0 <= p {
		goto B
	}
	S = float64(3.141592653589793)
C:
	if base.I32_wrap_i64(p)|(l-1072693248) == 0 {
		h = S
		goto a
	}
	h = base.F64_div(float64(0), base.F64_sub(b, b))
	goto a
B:
	S = float64(0)
	goto C
y:
	if uint32(l) < 1012924417 {
		Y = float64(1.5707963267948966)
		goto A
	}
	f = base.F64_mul(b, b)
	h = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), b), float64(1.5707963267948966))
	goto a
z:
	T = float64(1)
	e = base.F64_mul(base.F64_add(b, T), float64(0.5))
	U = base.F64_sqrt(e)
	V = base.F64_sub(float64(1.5707963267948966), base.F64_add(U, base.F64_add(base.F64_mul(U, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), T))), float64(-6.123233995736766e-17))))
	h = base.F64_add(V, V)
	goto a
u:
	u = 0
	ax = m.G1
	if ax == 2 {
		goto D
	}
	F = E
	J = u
	K = u
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	w = u
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	n = J
	x = K
I:
	aO = m.G1
	L = 0
	if base.B2i32(aO == L)|base.B2i32(w == L) != 0 {
		goto J
	}
	g = n
K:
	aR = m.G1
	if aR == 0 {
		goto L
	}
M:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G1
	if a4 == 1 {
		z = t
		G = E
		A = 2
		goto b
	}
	R = Q
	goto v
D:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aB)))
	bh = *(*float64)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	F = bh
	J = aD
	K = aC
	goto E
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = P
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*float64)(unsafe.Add(a, uint32(y))) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
	Q = 0
	goto c
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = aK
	goto G
H:
	aM = *(*int32)(unsafe.Add(a, _consts[73]))
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	n = aN
	x = aM
	goto I
J:
	m.StepsLeft = c - 1
	aP = Fn2662(m, n, x, 4, 16)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		O = n
		P = 0
		goto d
	}
	g = aP
	goto K
L:
	*(*float64)(unsafe.Add(a, uint32(g+8))) = F
	goto M
N:
	m.StepsLeft = c - 1
	Fn6011(m, g)
	a = m.M
	c = m.StepsLeft
	N = 1
	aT = m.G1
	if aT == N {
		O = g
		P = N
		goto d
	}
	goto O
P:
	Q = g
	goto c
w:
	m.StepsLeft = c
	return R
}
func Fn3916(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aV, aW, aX, aY, aZ, y, a0, a1, a2, a3, h, c, ah, ai, a4 int32
	var a5, a6, a7, a8, a9, ba, k, bb, bc, aj, P, i, bd, be, ak, al int32
	var bf, Q, R, bg, am, bh, bi, bj, bk, bl, an, bm, bn, D, E, bo int32
	var bp, bq, br, bs, bt, bu, S, bv, ao, bw, bx, T, by, bz, ap, bA int32
	var aq, bB, ar, as, bC, bD, bE, bF, bG, bH, at, bI, bJ, bK, au, bL int32
	var r, bM, bN, bO, av, bP, U, bQ, bR, bS, aw, e, d, u, bT, F int32
	var bU, ax, ay, az, z, bV, bW, v, bX, G, bY, V, bZ, b0, b1, b2 int32
	var b3, W, b4, b5, b6, A, aA, aB, b7, b8, b9, ca, cb, cc, cd, X int32
	var ce, cf, cg, H, Y, ch, aC, ci, cj, j, ck, cl, cm, aD, cn, co int32
	var aE, aF, Z, aG, cp, aH, aI, aJ, aK, cq, cr, cs, ct, cu, cv, aa int32
	var cw, cx, cy, aL, cz, I, cA, cB, cC, ab, cD, aM, B, s, cE, J int32
	var w, cF, cG, cH, cI, cJ, K, cK, aN, cL, cM, L, cN, cO, cP, x int32
	var ac, aO, cQ, cR, cS, cT, cU, l, n, o, p, cV, cW, cX, cY, cZ int32
	var c0, C, c1, c2, c3 int32
	var c4, f, aP, aQ, c5, ad, aR, aS, ae, t, c6, af, aT, N, ag, c7 float64
	var aU, g, q float64
	O = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	h = l0
	c = l1
	ah = O
	ai = O
	f = float64(0)
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	k = O
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	P = ah
	i = ai
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	R = P
p:
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(k == am) != 0 {
		goto q
	}
	r = R
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
t:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	U = h
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	aw = c
x:
	e = U
	d = aw
	u = r
c:
	bT = m.G1
	if bT != 0 {
		goto y
	}
	F = base.B2i32(e&1 == 0)
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	z = F
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	v = z
D:
	bX = m.G1
	if bX == 0 {
		goto E
	}
	G = e
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
	I = G
H:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
	ad = f
J:
	cC = m.G1
	if cC == 0 {
		g = ad
		goto a
	}
	ab = I
	aR = ad
K:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	B = ab
	s = v
	t = aR
d:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	J = B
	w = d
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 5) != 0 {
		goto O
	}
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	K = J
R:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 6) != 0 {
		goto S
	}
	L = K
T:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 7) != 0 {
		goto U
	}
	af = t
V:
	cP = m.G1
	if cP == 0 {
		g = af
		goto a
	}
	x = L
	ac = w
	aO = s
	aT = af
W:
	cQ = m.G1
	if cQ == 0 {
		goto X
	}
	ag = aT
Y:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 8) != 0 {
		goto Z
	}
	aU = ag
aa:
	g = aU
a:
	cU = m.G1
	if cU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 24
	aZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c4 = *(*float64)(unsafe.Add(a, uint32(y)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = a0
	c = a3
	ah = a1
	ai = a2
	f = c4
	goto j
b:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = p
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = i
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 24
	m.StepsLeft = b
	return float64(0)
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto l
m:
	bc = m.G0
	aj = bc - 16
	m.G0 = aj
	P = c & 1
	i = aj
	goto n
o:
	if P == 0 {
		goto ac
	}
ad:
	Q = base.B2i32(c != 1)
	if Q == 0 {
		goto ae
	}
	R = Q
	goto p
ac:
	be = base.B2i32(c == 0)
	if c == 0 {
		e = h
		d = c
		u = be
		goto c
	}
	ak = c & 2
	if ak != 0 {
		e = h
		d = c
		u = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(al&31 != 10)
	if al&31 != 10 {
		e = h
		d = c
		u = bf
		goto c
	}
	goto ad
ae:
	e = h
	d = 1
	u = Q
	goto c
q:
	bh = m.G1
	if bh == 2 {
		goto af
	}
	D = h
	E = c
ag:
	bo = m.G1
	if bo == 2 {
		goto ah
	}
	S = 0
ai:
	bv = m.G1
	ao = 0
	if base.B2i32(bv == ao)|base.B2i32(S == ao) != 0 {
		goto aj
	}
	T = E
ak:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(S == 1) != 0 {
		goto al
	}
	aq = D
am:
	bB = m.G1
	if bB == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = m.G1
	if bL == 1 {
		l = h
		n = c
		o = R
		q = f
		p = 0
		goto b
	}
	r = au
	goto r
af:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 8
	bl = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	bn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	D = bm
	E = bn
	goto ag
f:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	au = 0
	goto e
ah:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto ai
aj:
	m.StepsLeft = b - 1
	bw = Fn4756(m, E)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		ar = E
		as = 0
		goto f
	}
	T = bw
	goto ak
al:
	m.StepsLeft = b - 1
	bz = Fn4728(m, D, T)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bA = m.G1
	if bA == ap {
		ar = T
		as = ap
		goto f
	}
	aq = bz
	goto am
an:
	au = aq
	goto e
s:
	switch r - 1 {
	case 0, 2:
		e = h
		d = c
		u = r
		goto c
	default:
	}
	goto t
u:
	m.StepsLeft = b - 1
	bO = Fn3917(m, h, r)
	a = m.M
	b = m.StepsLeft
	av = 1
	bP = m.G1
	if bP == av {
		l = h
		n = c
		o = r
		q = f
		p = av
		goto b
	}
	U = bO
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn3917(m, c, r)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = U
		n = c
		o = r
		q = f
		p = 2
		goto b
	}
	aw = bR
	goto x
y:
	F = u
	goto z
A:
	if F != 0 {
		x = e
		ac = d
		aO = F
		aT = f
		goto W
	}
	if d&1 == 0 {
		z = base.B2i32(d == 0)
		goto B
	}
	ax = 1
	ay = d >> (uint(ax) % 32)
	aP = base.F64_convert_i32_s(ay)
	az = e >> (uint(ax) % 32)
	aQ = base.F64_convert_i32_s(az)
	if ay != 0 {
		goto ao
	}
	if az == 0 {
		goto ap
	}
	g = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), aP), aQ), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
ao:
	g = base.F64_div(aQ, aP)
	goto a
ap:
	g = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
C:
	if z != 0 {
		B = e
		s = z
		t = f
		goto d
	}
	if d&2 != 0 {
		B = e
		s = z
		t = f
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	v = bW&31 - 4
	goto D
E:
	switch v {
	case 0:
		ab = e
		aR = f
		goto K
	default:
		B = e
		s = v
		t = f
		goto d
	case 6:
	}
	G = e >> 1
	goto F
G:
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto aq
	}
	A = G
	aA = V
	aB = V
ar:
	b7 = m.G1
	if b7 == 2 {
		goto as
	}
	X = V
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	H = aA
	Y = aB
av:
	ch = m.G1
	aC = 0
	if base.B2i32(ch == aC)|base.B2i32(X == aC) != 0 {
		goto aw
	}
	j = H
ax:
	ck = m.G1
	if ck == 0 {
		goto ay
	}
az:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(X == 1) != 0 {
		goto aA
	}
aB:
	co = m.G1
	if co == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cz = m.G1
	if cz == 1 {
		l = G
		n = d
		o = v
		q = f
		p = 3
		goto b
	}
	I = aL
	goto H
aq:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A = b4
	aA = b6
	aB = b5
	goto ar
h:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aK
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Y
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 12
	aL = 0
	goto g
as:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	X = cd
	goto at
au:
	cf = *(*int32)(unsafe.Add(a, _consts[33]))
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	H = cg
	Y = cf
	goto av
aw:
	m.StepsLeft = b - 1
	ci = Fn2662(m, H, Y, 10, 20)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aJ = H
		aK = 0
		goto h
	}
	j = ci
	goto ax
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cl&-253953 | 57344
	goto az
aA:
	m.StepsLeft = b - 1
	Fn6011(m, j)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cn = m.G1
	if cn == aD {
		aJ = j
		aK = aD
		goto h
	}
	goto aB
aC:
	aE = A >> 31
	aF = aE ^ A - aE
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if Z&16384 != 0 {
		goto aD
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aF
	aH = Z
	aI = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = aI
	if A < 0 {
		goto aF
	}
aG:
	aL = j
	goto g
aD:
	aG = Z&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	aH = aG
	aI = aF
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(j))) = aH & -8193
	goto aG
I:
	m.StepsLeft = b - 1
	c5 = Fn1631(m, I, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		l = I
		n = d
		o = v
		q = f
		p = 4
		goto b
	}
	ad = c5
	goto J
L:
	aM = ab >> 1
	aS = base.F64_convert_i32_s(aM)
	ae = *(*float64)(unsafe.Add(a, uint32(d+8)))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto aH
	}
	if aM == 0 {
		goto aI
	}
	g = base.F64_mul(base.F64_mul(base.F64_copysign(float64(1), ae), aS), math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
aH:
	g = base.F64_div(aS, ae)
	goto a
aI:
	g = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	J = i + 12
	w = i + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn3863(m, J, w)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		l = J
		n = w
		o = s
		q = t
		p = 5
		goto b
	}
	goto P
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = cJ
	goto R
S:
	aN = 1
	m.StepsLeft = b - 1
	cL = Fn6295(m, K, 3601, aN, i)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aN {
		l = K
		n = w
		o = s
		q = t
		p = 6
		goto b
	}
	L = cL
	goto T
U:
	m.StepsLeft = b - 1
	c6 = Fn4095(m, L)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = L
		n = w
		o = s
		q = t
		p = 7
		goto b
	}
	af = c6
	goto V
X:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	if x == 0 {
		g = N
		goto a
	}
	if x&2 != 0 {
		g = N
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	if cR&31 != 10 {
		g = N
		goto a
	}
	ag = N
	goto Y
Z:
	m.StepsLeft = b - 1
	c7 = Fn1631(m, x, ac)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = x
		n = ac
		o = aO
		q = ag
		p = 8
		goto b
	}
	aU = c7
	goto aa
ab:
	m.G0 = i + 16
	m.StepsLeft = b
	return g
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, cW, cX, t, q, cY, cZ, ai, c0, u, a9, ba, bb, bc, bd, be float64
	var r, bf, d, aj, e, bg, bh, bi, y, G, H, I, J, K, bj, L float64
	var bk, bl, bm, N, ak, bn, bo, bp, bq, f, s, c1, al, br, bs, bt float64
	var bu, j, k float64
	var am, c2, c3, c4, c5, c6, z, c7, c8, c9, v, g, bv, da, db, dc int32
	var dd, de, df, dg, i, dh, di, bw, an, c, dj, bx, by, dk, dl, bz int32
	var O, A, dm, bA, dn, do, dp, dq, B, dr, ao, ds, dt, ap, du, aq int32
	var P, dv, dw, dx, dy, dz, dA, bB, dB, Q, dC, dD, dE, dF, dG, dH int32
	var dI, ar, dJ, bC, dK, dL, dM, bD, bE, dN, bF, dO, dP, dQ, bG, dR int32
	var dS, dT, dU, dV, dW, bH, dX, dY, dZ, d0, as, bI, d1, at, bJ, R int32
	var au, d2, bK, bL, av, bM, bN, bO, bP, aw, S, bQ, bR, bS, ax, T int32
	var bT, bU, ay, bV, bW, U, az, bX, bY, aA, bZ, b0, aB, b1, b2, b3 int32
	var aC, d3, V, d4, d5, b4, b5, b6, aD, d6, aE, d7, d8, d9, ea, eb int32
	var aF, ec, ed, aG, aH, ee, ef, eg, eh, ei, ej, ek, aI, el, b7, em int32
	var en, h, eo, aJ, ep, W, eq, er, aK, X, Y, aL, es, b8, Z, b9 int32
	var ca, aM, et, cb, eu, ev, cc, cd, ce, ew, ex, ey, ez, eA, eB, aN int32
	var eC, eD, eE, w, eF, cf, cg, aO, eG, eH, eI, aa, ab, eJ, ch, eK int32
	var eL, eM, eN, eO, C, eP, eQ, eR, eS, eT, aP, aQ, aR, aS, ci, eU int32
	var eV, eW, eX, eY, eZ, e0, cj, e1, aT, ck, e2, cl, cm, aU, aV, e3 int32
	var cn, ac, co, e4, e5, cp, e6, e7, e8, e9, fa, fb, fc, D, fd, fe int32
	var ff, cq, fg, l, fh, cr, aW, fi, fj, fk, fl, ad, fm, cs, fn, fo int32
	var fp, fq, fr, ct, fs, ft, ae, cu, fu, fv, fw, fx, fy, fz, fA, cv int32
	var fB, fC, af, ag, fD, cw, fE, fF, cx, fG, fH, fI, fJ, fK, fL, fM int32
	var cy, fN, fO, fP, cz, fQ, cA, cB, aX, fR, cC, cD, fS, cE, fT, fU int32
	var fV, fW, fX, fY, fZ, cF, f0, f1, f2, f3, f4, f5, f6, cG, f7, f8 int32
	var aY, f9, cH, cI, ga, gb, gc, gd, ge, gf, gg, cJ, gh, gi, gj, gk int32
	var gl, gm, gn, n, o, p, gp, gq, gr, gs, gt, gu, E, gv, gw, gx int32
	var F, aZ, x, cK, cL, cM, cN, a0, cO, cP, cQ, a1, a2, a3, cR, cS int64
	var a4, a5, ah, a6, cT, a7, cU, cV int64
	a8 = float64(0)
	am = 0
	c2 = m.G1
	if c2 == 2 {
		goto r
	}
	v = l0
	g = l1
	t = a8
	q = a8
	bv = am
s:
	da = m.G1
	if da == 2 {
		goto t
	}
	i = am
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	an = am
	c = bv
w:
	dj = m.G1
	if dj == 0 {
		goto x
	}
	by = an
y:
	dk = m.G1
	if dk == 0 {
		goto z
	}
	O = v
	A = g
A:
	dm = m.G1
	bA = 0
	if base.B2i32(dm == bA)|base.B2i32(i == bA) != 0 {
		goto B
	}
C:
	do = m.G1
	if do == 0 {
		goto D
	}
	B = O
E:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	ap = A
G:
	du = m.G1
	if du == 0 {
		cB = B
		aX = ap
		br = t
		bs = q
		goto H
	}
	aq = B
	P = ap
I:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	be = t
K:
	as = aq
	bI = P
	r = be
L:
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bJ = bI
	bf = q
N:
	R = as
	au = bJ
	d = r
	aj = bf
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	b1 = R
	b2 = au
	bp = d
	bq = aj
Q:
	b3 = b1
	aC = b2
	f = bp
	s = bq
R:
	d3 = m.G1
	if d3 != 0 {
		goto S
	}
	V = base.B2i32(base.F64_lt(f, float64(1.073741824e+09)) == 0)
T:
	d4 = m.G1
	if d4 == 0 {
		goto U
	}
	aD = V
V:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 3) != 0 {
		goto W
	}
	cf = aC
X:
	cg = aD
	aO = cf
Y:
	eG = m.G1
	if eG == 0 {
		goto Z
	}
	aa = cg
	ab = aO
aa:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 4) != 0 {
		goto ab
	}
	l = ab
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aW = aa
ae:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
ag:
	fk = m.G1
	if fk == 0 {
		goto ah
	}
	ad = aW
ai:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 6) != 0 {
		goto aj
	}
	cA = l
ak:
	cB = ad
	aX = cA
	br = f
	bs = s
H:
	fR = m.G1
	if fR == 0 {
		goto al
	}
	cC = cB
	cD = aX
	bt = br
	bu = bs
am:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(i == 7) != 0 {
		goto an
	}
ao:
	gn = m.G1
	if gn == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 28
	c6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	cW = *(*float64)(unsafe.Add(a, uint32(z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cX = *(*float64)(unsafe.Add(a, uint32(z)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v = c7
	g = c9
	t = cW
	q = cX
	bv = c8
	goto s
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = p
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(E)+20)) = k
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 28
	m.StepsLeft = b
	return 0
t:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	i = dg
	goto u
v:
	di = m.G0
	bw = di - 16
	m.G0 = bw
	an = base.B2i32(g&1 == 0)
	c = bw
	goto w
x:
	if an != 0 {
		by = base.B2i32(g == 0)
		goto y
	}
	bx = g >> 1
	R = v
	au = bx
	d = base.F64_convert_i32_s(bx)
	aj = q
	goto O
z:
	if by != 0 {
		goto e
	}
	if g&2 != 0 {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	switch dl&31 - 4 {
	case 0:
		goto aq
	default:
	case 6:
		aq = v
		P = g
		goto I
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	O = c + 12
	A = c + 8
	goto A
aq:
	bz = g + 8
	cY = *(*float64)(unsafe.Add(a, uint32(bz)))
	as = v
	bI = bz
	r = cY
	goto L
B:
	m.StepsLeft = b - 1
	Fn3863(m, O, A)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		n = O
		o = A
		j = t
		k = q
		p = 0
		goto a
	}
	goto C
D:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = dq
	goto E
F:
	ao = 1
	m.StepsLeft = b - 1
	ds = Fn6295(m, B, 3585, ao, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == ao {
		n = B
		o = A
		j = t
		k = q
		p = ao
		goto a
	}
	ap = ds
	goto G
J:
	dw = m.G1
	if dw == 2 {
		goto ar
	}
	Q = P
	ai = float64(0)
as:
	dC = m.G1
	if dC == 2 {
		goto at
	}
	ar = 0
au:
	dJ = m.G1
	bC = 0
	if base.B2i32(dJ == bC)|base.B2i32(ar == bC) != 0 {
		goto av
	}
	u = ai
aw:
	dL = m.G1
	dM = m.G1
	if dM != 0 {
		goto ax
	}
	bD = base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000)))
ay:
	if bD != 0 {
		goto az
	}
	bE = 1
aA:
	if bE != 0 {
		goto aB
	}
	bb = u
aC:
	dQ = m.G1
	if dQ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d0 = m.G1
	if d0 == 1 {
		n = aq
		o = P
		j = t
		k = q
		p = 2
		goto a
	}
	be = bd
	goto K
ar:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	cZ = *(*float64)(unsafe.Add(a, uint32(bB)+4))
	Q = dB
	ai = cZ
	goto as
g:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bG
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	*(*float64)(unsafe.Add(a, uint32(bH)+4)) = bc
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = float64(0)
	goto f
at:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	ar = dI
	goto au
av:
	m.StepsLeft = b - 1
	c0 = Fn1607(m, Q)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bc = ai
		bG = 0
		goto g
	}
	u = c0
	goto aw
ax:
	bD = Q
	goto ay
az:
	bE = dL
	goto aA
aB:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(ar == 1) != 0 {
		goto aE
	}
aF:
	dP = m.G1
	if dP != 0 {
		goto aG
	}
	if base.F64_lt(u, float64(0)) != 0 {
		goto aH
	}
	a9 = math.Float64frombits(uint64(0x7ff0000000000000))
aI:
	ba = a9
aJ:
	bb = ba
	goto aC
aE:
	m.StepsLeft = b - 1
	Fn2324(m, 16856033, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dO = m.G1
	if dO == bF {
		bc = u
		bG = bF
		goto g
	}
	goto aF
aG:
	ba = u
	goto aJ
aH:
	a9 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aI
aD:
	bd = bb
	goto f
M:
	at = base.F64_ne(r, r)
	if at != 0 {
		b3 = as
		aC = at
		f = r
		s = r
		goto R
	}
	bJ = at
	bf = r
	goto N
P:
	if base.F64_eq(d, float64(0)) != 0 {
		cC = R
		cD = au
		bt = d
		bu = aj
		goto am
	}
	e = *(*float64)(unsafe.Add(a, uint32(R+8)))
	if base.F64_ne(e, float64(0)) != 0 {
		goto aK
	}
	az = 1
	G = e
aL:
	bX = base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bX != 0 {
		aA = bX
		H = G
		goto h
	}
	bY = base.B2i32(az == 0)
	if az == 0 {
		b0 = bY
		N = G
		ak = e
		goto aM
	}
	aA = bY
	H = G
h:
	I = base.F64_div(base.F64_sub(e, H), d)
	cV = base.I64_reinterpret_f64(I)
	bZ = base.I32_wrap_i64(int64(uint64(cV)>>52)) & 2047
	if uint32(bZ) <= 1074 {
		goto aN
	}
	bl = I
aO:
	bm = bl
aP:
	b0 = aA
	N = H
	ak = bm
aM:
	aB = base.F64_lt(base.F64_mul(d, N), float64(0))
	if aB != 0 {
		goto aQ
	}
	bn = N
aR:
	if aB != 0 {
		goto aS
	}
	bo = ak
aT:
	b1 = b0
	b2 = aB
	bp = bo
	bq = bn
	goto Q
aK:
	bg = base.F64_abs(e)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aU
	}
aV:
	F = base.I64_reinterpret_f64(d)
	aZ = F << 1
	if aZ == 0 {
		goto i
	}
	if base.F64_ne(d, d) != 0 {
		goto i
	}
	x = base.I64_reinterpret_f64(e)
	bL = 2047
	av = base.I32_wrap_i64(int64(uint64(x)>>52)) & bL
	if av != bL {
		goto aW
	}
i:
	bh = base.F64_mul(e, d)
	y = base.F64_div(bh, bh)
c:
	az = base.F64_ne(bg, math.Float64frombits(uint64(0x7ff0000000000000)))
	G = y
	goto aL
aU:
	bK = base.F64_ne(bg, math.Float64frombits(uint64(0x7ff0000000000000)))
	if bK != 0 {
		aA = bK
		H = e
		goto h
	}
	goto aV
aW:
	cK = x << 1
	if uint64(cK) <= uint64(aZ) {
		goto aX
	}
	bM = base.I32_wrap_i64(int64(uint64(F)>>52)) & 2047
	if av == 0 {
		goto aY
	}
	S = av
	a0 = x&4503599627370495 | 4503599627370496
aZ:
	if bM == 0 {
		goto a0
	}
	T = bM
	a1 = F&4503599627370495 | 4503599627370496
a1:
	if T < S {
		goto a2
	}
	a4 = a0
	ay = S
a3:
	a5 = a4 - a1
	if a5 < 0 {
		ah = a4
		goto j
	}
	if a5 != 0 {
		ah = a5
		goto j
	}
	y = base.F64_mul(e, float64(0))
	goto c
aX:
	if aZ == cK {
		goto a4
	}
	bi = e
a5:
	y = bi
	goto c
a4:
	bi = base.F64_mul(e, float64(0))
	goto a5
aY:
	bN = 0
	cL = x << 12
	if 0 <= cL {
		goto a6
	}
	aw = bN
a7:
	S = aw
	a0 = x << (uint(base.I64_extend_i32_u(1-aw)) % 64)
	goto aZ
a6:
	cM = cL
	bO = bN
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = bO - 1
	cN = cM << 1
	if 0 <= cN {
		cM = cN
		bO = bP
		goto a8
	}
	aw = bP
	goto a7
a0:
	bQ = 0
	cO = F << 12
	if 0 <= cO {
		goto a9
	}
	ax = bQ
ba:
	T = ax
	a1 = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto a1
a9:
	cP = cO
	bR = bQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = bR - 1
	cQ = cP << 1
	if 0 <= cQ {
		cP = cQ
		bR = bS
		goto bb
	}
	ax = bS
	goto ba
a2:
	a2 = a0
	bT = S
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = a2 - a1
	if a3 < 0 {
		cR = a2
		goto k
	}
	if a3 != 0 {
		cR = a3
		goto k
	}
	y = base.F64_mul(e, float64(0))
	goto c
bd:
	a4 = cS
	ay = T
	goto a3
k:
	cS = cR << 1
	bU = bT - 1
	if T < bU {
		a2 = cS
		bT = bU
		goto bc
	}
	goto bd
j:
	if uint64(ah) <= 4503599627370495 {
		goto be
	}
	a7 = ah
	U = ay
bf:
	if 0 < U {
		goto bg
	}
	cU = int64(uint64(a7) >> (uint(base.I64_extend_i32_u(1-U)) % 64))
bh:
	y = base.F64_reinterpret_i64(cU | x&int64(-9223372036854775807-1))
	goto c
be:
	a6 = ah
	bV = ay
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = bV - 1
	cT = a6 << 1
	if uint64(a6) < 2251799813685248 {
		a6 = cT
		bV = bW
		goto bi
	}
	a7 = cT
	U = bW
	goto bf
bg:
	cU = a7 - 4503599627370496 | base.I64_extend_i32_u(U)<<52
	goto bh
aN:
	if uint32(bZ) <= 1021 {
		goto bj
	}
	J = base.F64_abs(I)
	K = base.F64_sub(base.F64_add(base.F64_add(J, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), J)
	if base.F64_gt(K, float64(0.5)) != 0 {
		goto bk
	}
	bj = base.F64_add(J, K)
	if base.F64_le(K, float64(-0.5)) == 0 {
		L = bj
		goto l
	}
	L = base.F64_add(bj, float64(1))
l:
	if cV < 0 {
		goto bl
	}
	bk = L
bm:
	bl = bk
	goto aO
bj:
	bm = base.F64_mul(I, float64(0))
	goto aP
bk:
	L = base.F64_add(base.F64_add(J, K), float64(-1))
	goto l
bl:
	bk = base.F64_neg(L)
	goto bm
aQ:
	bn = base.F64_add(d, N)
	goto aR
aS:
	bo = base.F64_add(ak, float64(-1))
	goto aT
S:
	V = b3
	goto T
U:
	if V != 0 {
		b6 = V
		goto m
	}
	d5 = base.B2i32(base.F64_ge(f, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(f, float64(-1.073741824e+09)) == 0 {
		b6 = d5
		goto m
	}
	b4 = 1
	b5 = base.I32_trunc_sat_f64_s(f) << (uint(b4) % 32)
	cg = b5
	aO = b5 | b4
	goto Y
m:
	aD = b6
	goto V
W:
	aE = 0
	d7 = m.G1
	if d7 == 2 {
		goto bn
	}
	al = f
	aG = aE
	aH = aE
bo:
	ee = m.G1
	if ee == 2 {
		goto bp
	}
	aI = aE
bq:
	el = m.G1
	b7 = 0
	if base.B2i32(el == b7)|base.B2i32(aI == b7) != 0 {
		goto br
	}
	h = aG
bs:
	eo = m.G1
	if eo != 0 {
		goto bt
	}
	aJ = base.B2i32(h == 0)
bu:
	ep = m.G1
	if ep == 0 {
		goto bv
	}
	aM = aJ
bw:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aI == 1) != 0 {
		goto bx
	}
d:
	ev = m.G1
	if ev == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eF = m.G1
	if eF == 1 {
		n = aD
		o = aC
		j = f
		k = s
		p = 3
		goto a
	}
	cf = w
	goto X
bn:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eb)))
	c1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	al = c1
	aG = ed
	aH = ec
	goto bo
n:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ce
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*float64)(unsafe.Add(a, uint32(aN))) = al
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cd
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 16
	w = 0
	goto b
bp:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aI = ek
	goto bq
br:
	m.StepsLeft = b - 1
	em = Fn1605(m, al)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		cc = aG
		cd = aH
		ce = 0
		goto n
	}
	h = em
	goto bs
bt:
	aJ = aH
	goto bu
bv:
	if aJ != 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W&31 != 10 {
		goto d
	}
	if W&16384 != 0 {
		goto bz
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	er = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aK = eq
	X = er
bA:
	if X == 0 {
		goto bB
	}
	Y = X
	aL = aK + X<<2 - 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if es != 0 {
		goto bD
	}
	b8 = Y - 1
	if b8 != 0 {
		Y = b8
		aL = aL - 4
		goto bC
	}
	w = 1
	goto b
bz:
	aK = h + 8
	X = int32(uint32(W)>>15) & 7
	goto bA
bB:
	w = 1
	goto b
bD:
	if Y != 1 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aK)))
	if W&8192 != 0 {
		goto bE
	}
	if !(1073741824 < uint32(Z)) {
		ca = 1
		w = ca - Z<<(uint(ca)%32)
		goto b
	}
o:
	aM = Y
	goto bw
bE:
	if 1073741823 < uint32(Z) {
		goto o
	}
	b9 = 1
	w = Z<<(uint(b9)%32) | b9
	goto b
bx:
	m.StepsLeft = b - 1
	Fn1568(m, h, aM)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eu = m.G1
	if eu == cb {
		cc = h
		cd = aM
		ce = cb
		goto n
	}
	goto d
by:
	w = h
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	eH = *(*int32)(unsafe.Add(a, _consts[73]))
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = eI
	ab = eH
	goto aa
ab:
	ch = 0
	eK = m.G1
	if eK == 2 {
		goto bF
	}
	aP = aa
	aQ = ab
	aR = 4
	aS = 16
	ci = ch
bG:
	eU = m.G1
	if eU == 2 {
		goto bH
	}
	cj = ch
bI:
	e1 = m.G1
	if e1 == 0 {
		goto bJ
	}
	aU = aP
	aV = ci
bK:
	e3 = m.G1
	cn = 0
	if base.B2i32(e3 == cn)|base.B2i32(cj == cn) != 0 {
		goto bL
	}
	cp = aU
bM:
	e6 = m.G1
	if e6 == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fg = m.G1
	if fg == 1 {
		n = aa
		o = ab
		j = f
		k = s
		p = 4
		goto a
	}
	l = cq
	goto ac
bF:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(C)))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aP = eP
	aQ = eQ
	aR = eR
	aS = eS
	ci = eT
	goto bG
bO:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ac
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aV
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	cq = 0
	goto p
bH:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cj = e0
	goto bI
bJ:
	aT = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aT != 0 {
		goto bP
	}
	cl = aT
	cm = 0
bQ:
	aU = cl
	aV = cm
	goto bK
bP:
	ck = aT + 12
	e2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ck
	cm = e2
	goto bQ
bL:
	ac = 0
	co = 1
	m.StepsLeft = b - 1
	e4 = Fn2660(m, aV, aQ, aR, ac, ac, ac, co, aS)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == co {
		goto bO
	}
	cp = e4
	goto bM
bN:
	cq = cp
	goto p
ad:
	cr = l + 8
	*(*float64)(unsafe.Add(a, uint32(cr))) = s
	aW = cr
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6011(m, l)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		n = aW
		o = l
		j = f
		k = s
		p = 5
		goto a
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	fl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = fl
	goto ai
aj:
	cs = 0
	fn = m.G1
	if fn == 2 {
		goto bR
	}
	ae = l
	cu = cs
bS:
	fu = m.G1
	if fu == 2 {
		goto bT
	}
	cv = cs
bU:
	fB = m.G1
	if fB == 0 {
		goto bV
	}
	ag = cu
bW:
	fD = m.G1
	cw = 0
	if base.B2i32(fD == cw)|base.B2i32(cv == cw) != 0 {
		goto bX
	}
	cx = ae
bY:
	fG = m.G1
	if fG == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fQ = m.G1
	if fQ == 1 {
		n = ad
		o = l
		j = f
		k = s
		p = 6
		goto a
	}
	cA = cz
	goto ak
bR:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(ct)))
	ft = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	ae = fs
	cu = ft
	goto bS
b0:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = 0
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ae
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ag
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 8
	cz = 0
	goto q
bT:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cv = fA
	goto bU
bV:
	fC = m.G0
	af = fC - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = ad
	ag = af
	goto bW
bX:
	m.StepsLeft = b - 1
	fE = Fn1388(m, 2, ag)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto b0
	}
	cx = fE
	goto bY
bZ:
	m.G0 = ag + 16
	cz = cx
	goto q
al:
	m.G0 = c + 16
	m.StepsLeft = b
	return aX
an:
	cE = 0
	fT = m.G1
	if fT == 2 {
		goto b1
	}
	cF = cE
b2:
	f0 = m.G1
	if f0 == 2 {
		goto b3
	}
	cG = cE
b4:
	f7 = m.G1
	if f7 == 0 {
		goto b5
	}
	aY = cF
b6:
	f9 = m.G1
	cH = 0
	if base.B2i32(f9 == cH)|base.B2i32(cG == cH) != 0 {
		goto b7
	}
b8:
	gb = m.G1
	if gb == 0 {
		goto b9
	}
ca:
	gm = m.G1
	if gm == 1 {
		n = cC
		o = cD
		j = bt
		k = bu
		p = 7
		goto a
	}
	goto ao
b1:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	cF = fZ
	goto b2
cb:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = cI
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cJ = 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cJ
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aY
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + cJ
	goto ca
b3:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cG = f6
	goto b4
b5:
	f8 = *(*int32)(unsafe.Add(a, _consts[74]))
	aY = f8
	goto b6
b7:
	cI = 0
	m.StepsLeft = b - 1
	Fn2311(m, aY, 16909440, cI)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto cb
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4619(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, aS, aT, aU, aV, K, aW, aX, aY, c, L, ab, aZ, a0, a1 int32
	var a2, a3, a4, a5, N, a6, n, ac, a7, ad, ae, a8, z, A, a9, af int32
	var O, ba, ag, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk, g, ah int32
	var ai, e, P, bl, bm, bn, bo, bp, bq, br, h, bs, bt, aj, bu, B int32
	var d, bv, C, bw, ak, i, bx, by, bz, bA, bB, j, bC, bD, bE, bF int32
	var bG, bH, Q, al, am, an, ao, ap, bI, bJ, bK, bL, bM, bN, bO, aq int32
	var bP, ar, as, bQ, bR, p, at, q, r, bS, bT, au, av, bU, bV, R int32
	var aw, bW, S, T, U, bX, bY, ax, bZ, ay, V, W, b0, az, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, aA, b9, aB, ca, cb, cc, cd, ce, cf, k int32
	var cg, ch, ci, cj, aC, ck, cl, s, l, cm, cn, aD, co, X, cp, D int32
	var cq, cr, cs, E, F, ct, cu, cv, aE, cw, cx, G, H, cy, cz, cA int32
	var cB, cC, aF, Y, cD, aG, cE, aH, aI, aJ, cF, cG, cH, t, u, v int32
	var w, cI, cJ, cK, cL, cM, cN, x, cO, cP, cQ, cR, cS, I, cT, aK int32
	var y, J, Z, cU, aL, cV, cW, cX, aM, aN, cY, cZ, aO, aP, aQ, c0 int32
	var c1, c2, c3, c4, c5, aa, c6, c7, c8 int32
	var c9 int64
	_, _ = b1, cz
	f = 0
	aR = m.G1
	if aR == 2 {
		goto j
	}
	c = l0
	L = l1
	ab = f
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	N = f
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	z = L
	A = ab
o:
	a9 = m.G1
	if A != 0 {
		goto p
	}
	af = 1
q:
	O = 0
	ba = m.G1
	if base.B2i32(ba == O)|base.B2i32(N == O) != 0 {
		goto r
	}
	ag = O
s:
	if ag != 0 {
		goto t
	}
u:
	cS = m.G1
	if cS != 0 {
		goto v
	}
	I = base.B2i32(c == 0)
w:
	cT = m.G1
	if cT == 0 {
		goto x
	}
	Z = I
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(N == 1) != 0 {
		goto z
	}
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aM = Z
C:
	aN = aM
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = aW
	L = aX
	ab = aY
	goto k
f:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aQ
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aP
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	m.StepsLeft = b
	return 0
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	N = a5
	goto m
n:
	n = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ac = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	*(*int32)(unsafe.Add(a, uint32(n+ac))) = a7
	ad = 12
	c9 = *(*int64)(unsafe.Add(a, uint32(c+ad)))
	*(*int64)(unsafe.Add(a, uint32(n+ad))) = c9
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae&-8192 | a8&8191
	z = n
	A = base.B2i32(ae&1024 == 0)
	goto o
p:
	af = a9
	goto q
r:
	ag = af
	goto s
t:
	bb = m.G1
	if bb == 2 {
		goto F
	}
	g = c
	ah = f
	ai = f
	e = z
	P = f
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	h = f
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	B = ah
	d = ai
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	C = B
M:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(h == ak) != 0 {
		goto N
	}
O:
	aC = C
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	s = aC
	l = P
R:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	X = g
T:
	cp = m.G1
	if cp != 0 {
		goto U
	}
	D = base.B2i32(X == 0)
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	E = D
	F = s
X:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(h == 2) != 0 {
		goto Y
	}
	aE = E
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	G = aE
	H = F
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto ac
	}
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	aI = G
	aJ = H
af:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
ah:
	cH = m.G1
	if cH == 0 {
		goto ai
	}
g:
	cR = m.G1
	if cR == 1 {
		aP = A
		aQ = 0
		goto f
	}
	goto u
F:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bk
	ah = bh
	ai = bi
	e = bg
	P = bj
	goto G
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = w
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	goto g
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto I
J:
	bt = m.G0
	aj = bt - 16
	m.G0 = aj
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	B = bu
	d = aj
	goto K
L:
	if B != 0 {
		aC = B
		goto P
	}
	C = d + 12
	goto M
N:
	i = 0
	bx = m.G1
	if bx == 2 {
		goto aj
	}
	Q = C
	al = i
	am = i
	an = i
	ao = i
	ap = i
ak:
	bI = m.G1
	if bI == 2 {
		goto al
	}
	aq = i
am:
	bP = m.G1
	if bP == 0 {
		goto an
	}
	p = al
	at = am
	q = ao
	r = ap
ao:
	bS = m.G1
	if bS == 0 {
		goto ap
	}
	S = p
	T = at
	U = r
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	V = T
	W = an
as:
	b0 = m.G1
	az = 0
	if base.B2i32(b0 == az)|base.B2i32(aq == az) != 0 {
		goto at
	}
au:
	b3 = m.G1
	if b3 == 0 {
		goto av
	}
h:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto ax
	}
i:
	cj = m.G1
	if cj == 1 {
		t = g
		u = C
		v = P
		w = 0
		goto a
	}
	goto O
aj:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = bC
	al = bD
	am = bE
	an = bH
	ao = bF
	ap = bG
	goto ak
ay:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	goto i
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aq = bO
	goto am
an:
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	as = ar + 32
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, _consts[38]))
	p = bR
	at = as
	q = ar
	r = bQ
	goto ao
ap:
	if p == 0 {
		goto az
	}
	if p != r {
		R = p
		goto c
	}
	goto b
c:
	aw = q + 45
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	S = R
	T = base.B2i32(bW != 1)
	U = aw
	goto aq
aA:
	av = au + 12
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if r == bU {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	R = bV
	goto c
az:
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	au = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	if au != 0 {
		goto aA
	}
	if r != 0 {
		R = 0
		goto c
	}
	goto b
ar:
	if T != 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = bY + 28
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ+24)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[41]))) = 0
	V = ay + 88
	W = ax
	goto as
at:
	m.StepsLeft = b - 1
	b1 = Fn7107(m, V)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ay
	}
	goto au
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	m.StepsLeft = b - 1
	Fn5658(m, b5+80)
	a = m.M
	b = m.StepsLeft
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if b6 != 0 {
		goto aB
	}
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(q+32))) = S
	goto b
ax:
	aA = q + 36
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	cl = *(*int32)(unsafe.Add(a, _consts[75]))
	s = cl
	l = d + 8
	goto R
S:
	m.StepsLeft = b - 1
	cn = Fn5182(m, s, g, l)
	a = m.M
	b = m.StepsLeft
	aD = 1
	co = m.G1
	if co == aD {
		t = g
		u = s
		v = l
		w = aD
		goto a
	}
	X = cn
	goto T
U:
	D = X
	goto V
W:
	if D != 0 {
		aI = D
		aJ = s
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cs = *(*int32)(unsafe.Add(a, _consts[75]))
	E = cs
	F = cr
	goto X
Y:
	m.StepsLeft = b - 1
	cu = Fn5185(m, E, e, F)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		t = E
		u = F
		v = l
		w = 2
		goto a
	}
	aE = cu
	goto Z
aa:
	cx = *(*int32)(unsafe.Add(a, _consts[75]))
	G = cx
	H = d + 4
	goto ab
ac:
	m.StepsLeft = b - 1
	cz = Fn5192(m, G, H, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		t = G
		u = H
		v = l
		w = 3
		goto a
	}
	goto ad
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[38]))
	if cC == 0 {
		goto aC
	}
aD:
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&31 == 27 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH | 1024
d:
	m.G0 = d + 16
	goto g
aC:
	aF = *(*int32)(unsafe.Add(a, _consts[18]))
	Y = aF + 36
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	aG = cD - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aG
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cE == 0 {
		goto aE
	}
aF:
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(aF+32))) = 0
	goto aF
ag:
	m.StepsLeft = b - 1
	Fn2330(m, 16855613, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		t = aI
		u = aJ
		v = l
		w = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	I = A
	goto w
x:
	if I != 0 {
		J = I
		goto e
	}
	aK = c & 3
	if aK != 0 {
		J = aK
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 == 27 {
		J = y
		goto e
	}
	if y&2048 == 0 {
		aN = y
		goto D
	}
	J = y
e:
	Z = J
	goto y
z:
	m.StepsLeft = b - 1
	Fn6011(m, z)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cV = m.G1
	if cV == aL {
		aP = Z
		aQ = aL
		goto f
	}
	goto A
B:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cX
	goto C
E:
	cZ = *(*int32)(unsafe.Add(a, _consts[76]))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aO
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = cZ
	*(*int32)(unsafe.Add(a, uint32(c))) = aN & 8191
	m.StepsLeft = b
	return aO
}
func Fn4731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bW, bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, d, g, bb, K int32
	var L, b6, b7, b8, b9, ca, cb, cc, j, cd, N, ce, bc, cf, bd, O int32
	var cg, be, ch, ci, P, B, C, D, cj, bf, ck, cl, ab, cm, aK, cn int32
	var co, cp, cq, cr, ac, cs, ct, cu, cv, E, x, bg, bh, cw, cx, cy int32
	var cz, cA, cB, cC, Q, cD, cE, bi, h, ad, cF, bj, cG, bk, cH, cI int32
	var aL, cJ, k, cK, R, cL, cM, cN, cO, bl, cP, aM, cQ, S, cR, ae int32
	var af, cS, cT, cU, cV, cW, ag, cX, bm, cY, cZ, bn, aN, c0, ah, ai int32
	var aj, ak, c1, c2, c3, c4, c5, c6, al, c7, c8, c9, bo, bp, da, am int32
	var db, dc, an, dd, de, df, aO, dg, l, i, bq, ao, y, dh, di, T int32
	var dj, br, e, aP, dk, dl, bs, bt, dm, n, bu, dn, bv, bw, bx, F int32
	var G, U, V, do, dp, dq, dr, W, ds, dt, du, ap, X, aq, dv, dw int32
	var by, aQ, aR, dx, bz, aS, dy, aT, dz, dA, dB, dC, dD, aU, dE, dF int32
	var bA, bB, dG, dH, dI, dJ, dK, dL, dM, aV, dN, dO, dP, ar, aW, dQ int32
	var bC, dR, dS, Y, dT, dU, bD, dV, dW, bE, bF, dX, dY, dZ, d0, d1 int32
	var d2, aX, d3, d4, d5, bG, d6, aY, d7, H, bH, bI, bJ, d8, bK, d9 int32
	var bL, ea, eb, ec, as, at, au, av, ed, ee, ef, aZ, eg, I, Z, aw int32
	var ax, ay, eh, bM, ei, ej, ek, el, em, az, en, eo, ep, eq, a0, a1 int32
	var a2, bN, er, es, et, eu, ev, ew, ex, a3, ey, ez, J, aA, aB, z int32
	var eA, bO, eB, eC, eD, eE, a4, eF, a5, eG, eH, bP, eI, bQ, bR, eJ int32
	var eK, eL, eM, eN, eO, aC, eP, eQ, eR, bS, eS, bT, eT, o, p, q int32
	var r, s, t, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	var bU, e3, e4, f, c, e5, aD, e6, aE, aF, aG, e7, bV, a6, a7, e8 float64
	var aH, e9, a8, a9, ba, aI, aJ, u, v float64
	aa = 0
	bU = float64(0)
	bW = m.G1
	if bW == 2 {
		goto o
	}
	d = l0
	g = l1
	bb = aa
	K = aa
	L = aa
	f = bU
	c = bU
p:
	b6 = m.G1
	if b6 == 2 {
		goto q
	}
	j = aa
r:
	cd = m.G1
	if cd != 0 {
		goto s
	}
	N = g & 1
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	P = d
	B = N
	C = K
	D = L
v:
	cj = m.G1
	bf = 0
	if base.B2i32(cj == bf)|base.B2i32(j == bf) != 0 {
		goto w
	}
	ab = g
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	am = ab
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	an = P
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	aO = an
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	l = aO
	i = am
	bq = B
	ao = C
	y = D
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	T = bq
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	e = T
	aP = ao
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	U = aP
	V = y
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aD = f
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	W = l
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	aE = c
R:
	du = m.G1
	if du == 0 {
		by = W
		aQ = U
		aR = V
		a6 = aE
		a7 = base.F64_div(aD, aE)
		goto S
	}
	ap = W
	X = U
	aq = V
	aF = aD
	aG = aE
g:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	bV = aF
U:
	by = ap
	aQ = X
	aR = aq
	a6 = aG
	a7 = bV
S:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aS = by
	aH = a7
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	aY = aS
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	H = aY
	bH = e
	bI = aQ
	bJ = aR
	a9 = aH
	ba = a6
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	as = i
	at = bH
	au = bI
	av = bJ
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	aZ = H
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	I = aZ
	Z = as
	aw = at
	ax = au
	ay = av
	aI = a9
	aJ = ba
e:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	bT = I
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e3 = *(*float64)(unsafe.Add(a, uint32(w)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(w)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = b1
	g = b5
	bb = b2
	K = b3
	L = b4
	f = e3
	c = e4
	goto p
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto r
s:
	N = bb
	goto t
u:
	if N == 0 {
		goto aj
	}
ak:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	O = d + 4
c:
	cg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	be = d + 12
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	P = be
	B = ci
	C = cg
	D = ch
	goto v
aj:
	if g == 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	if g&2 != 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = base.B2i32(bc&31 != 10)
	if bc&31 != 10 {
		l = d
		i = g
		bq = cf
		ao = K
		y = L
		goto F
	}
	goto ak
h:
	switch d {
	case 0:
		O = 18598476
		goto c
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	bd = 18599684
ao:
	O = bd
	goto c
am:
	O = 18598472
	goto c
al:
	O = 18598468
	goto c
an:
	bd = 18598396
	goto ao
w:
	m.StepsLeft = b - 1
	ck = Fn3893(m, g, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = P
		p = g
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 0
		goto a
	}
	ab = ck
	goto x
y:
	aK = 0
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	E = C
	x = ab
	bg = aK
	bh = aK
aq:
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	Q = aK
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	h = bg
	ad = bh
au:
	cF = m.G1
	if ad != 0 {
		goto av
	}
	bj = 1
aw:
	if bj != 0 {
		goto ax
	}
	k = E
ay:
	cK = m.G1
	if cK != 0 {
		goto az
	}
	R = base.B2i32(k == 0)
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
aC:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto aD
	}
	aM = k
aE:
	cQ = m.G1
	if cQ == 0 {
		aN = aM
		goto i
	}
	S = aM
f:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ae = S
	af = x
aG:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Q == 2) != 0 {
		goto aH
	}
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
	ag = ae
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Q == 3) != 0 {
		goto aL
	}
	bn = ag
aM:
	aN = bn
i:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = 1
	da = m.G1
	if da == bp {
		o = P
		p = ab
		q = B
		r = C
		s = D
		u = f
		v = c
		t = bp
		goto a
	}
	am = bo
	goto z
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = cs
	x = cv
	bg = ct
	bh = cu
	goto aq
d:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bo = 0
	goto j
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	Q = cC
	goto as
at:
	cE = m.G0
	bi = cE - 16
	m.G0 = bi
	h = bi
	ad = base.B2i32(E&1 == 0)
	goto au
av:
	bj = cF
	goto aw
ax:
	cG = m.G1
	bk = 0
	if base.B2i32(cG == bk)|base.B2i32(Q == bk) != 0 {
		goto aO
	}
	aL = E
aP:
	cJ = m.G1
	if cJ == 0 {
		aN = aL
		goto i
	}
	k = aL
	goto ay
aO:
	m.StepsLeft = b - 1
	cH = Fn3898(m, E, x)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ah = E
		ai = x
		aj = ad
		ak = 0
		goto d
	}
	aL = cH
	goto aP
az:
	R = ad
	goto aA
aB:
	if R != 0 {
		S = k
		goto f
	}
	if k&2 != 0 {
		S = k
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&31 != 10 {
		S = k
		goto f
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	cO = Fn1616(m, k, x)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cP = m.G1
	if cP == bl {
		ah = k
		ai = x
		aj = R
		ak = bl
		goto d
	}
	aM = cO
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	ae = h + 12
	af = h + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3863(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ah = ae
		ai = af
		aj = R
		ak = 2
		goto d
	}
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = cW
	goto aK
aL:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn6295(m, ag, 43, bm, h)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		ah = ag
		ai = af
		aj = R
		ak = 3
		goto d
	}
	bn = cY
	goto aM
aN:
	m.G0 = h + 16
	bo = aN
	goto j
A:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	an = dc
	goto B
C:
	m.StepsLeft = b - 1
	de = Fn4732(m, B, am, an)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = an
		p = am
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 2
		goto a
	}
	aO = de
	goto D
E:
	m.StepsLeft = b
	return aO
G:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	T = di&31 - 4
	goto H
I:
	switch T {
	case 0:
	default:
		I = l
		Z = i
		aw = T
		ax = ao
		ay = y
		aI = f
		aJ = c
		goto e
	case 11:
		H = l
		bH = T
		bI = ao
		bJ = y
		a9 = f
		ba = c
		goto aa
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = br
	aP = br & 1
	goto J
K:
	if aP == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bu = n & 1
	if bu != 0 {
		ap = l
		X = n
		aq = bu
		aF = f
		aG = c
		goto g
	}
	dn = base.B2i32(n == 0)
	if n == 0 {
		F = n
		G = dn
		goto b
	}
	bv = n & 2
	if bv != 0 {
		F = n
		G = bv
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = base.B2i32(bw&31 == 10)
	if bw&31 == 10 {
		ap = l
		X = n
		aq = bx
		aF = f
		aG = c
		goto g
	}
	F = n
	G = bx
b:
	U = F
	V = G
	goto L
aQ:
	dl = base.B2i32(e == 0)
	if e == 0 {
		F = dl
		G = y
		goto b
	}
	bs = e & 2
	if bs != 0 {
		F = bs
		G = y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		F = dm
		G = y
		goto b
	}
	goto aR
M:
	m.StepsLeft = b - 1
	e5 = Fn4095(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = l
		p = i
		q = e
		r = U
		s = V
		u = f
		v = c
		t = 3
		goto a
	}
	aD = e5
	goto N
O:
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = dr
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn4095(m, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = W
		p = i
		q = e
		r = U
		s = V
		u = aD
		v = c
		t = 4
		goto a
	}
	aE = e6
	goto R
T:
	m.StepsLeft = b - 1
	e7 = Fn3916(m, e, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ap
		p = i
		q = e
		r = X
		s = aq
		u = aF
		v = aG
		t = 5
		goto a
	}
	bV = e7
	goto U
V:
	bz = i + 8
	e8 = *(*float64)(unsafe.Add(a, uint32(bz)))
	aS = bz
	aH = base.F64_add(a7, e8)
	goto W
X:
	aT = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	a8 = aH
	bA = aT
	bB = aT
aT:
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aV = aT
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	ar = bA
	aW = bB
aX:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aV == bC) != 0 {
		goto aY
	}
	Y = ar
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
a1:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aV == 1) != 0 {
		goto a2
	}
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		o = aS
		p = i
		q = e
		r = aQ
		s = aR
		u = aH
		v = a6
		t = 6
		goto a
	}
	aY = bG
	goto Y
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dD)))
	e9 = *(*float64)(unsafe.Add(a, uint32(aU)))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	a8 = e9
	bA = dF
	bB = dE
	goto aT
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*float64)(unsafe.Add(a, uint32(aX))) = a8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aW
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bG = 0
	goto k
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aV = dM
	goto aV
aW:
	dO = *(*int32)(unsafe.Add(a, _consts[73]))
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = dP
	aW = dO
	goto aX
aY:
	m.StepsLeft = b - 1
	dR = Fn2662(m, ar, aW, 4, 16)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = ar
		bF = 0
		goto l
	}
	Y = dR
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = a8
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn6011(m, Y)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dV = m.G1
	if dV == bD {
		bE = Y
		bF = bD
		goto l
	}
	goto a3
a4:
	bG = Y
	goto k
Z:
	m.StepsLeft = b
	return aY
ab:
	bK = 8
	d9 = *(*int32)(unsafe.Add(a, uint32(H+bK)))
	bL = 12
	ea = *(*int32)(unsafe.Add(a, uint32(H+bL)))
	eb = *(*int32)(unsafe.Add(a, uint32(i+bK)))
	ec = *(*int32)(unsafe.Add(a, uint32(i+bL)))
	as = ec
	at = d9
	au = ea
	av = eb
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn4733(m, H, at, au, av, as, 43)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = H
		p = as
		q = at
		r = au
		s = av
		u = a9
		v = ba
		t = 7
		goto a
	}
	aZ = ee
	goto ae
af:
	m.StepsLeft = b
	return aZ
ag:
	bM = 0
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	a0 = I
	a1 = Z
	a2 = 43
	bN = bM
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	a3 = bM
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	aA = a0
	aB = a1
	z = bN
ba:
	eA = m.G1
	bO = 0
	if base.B2i32(eA == bO)|base.B2i32(a3 == bO) != 0 {
		goto bb
	}
bc:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
	a4 = aA
be:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(a3 == 1) != 0 {
		goto bf
	}
	bP = aB
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eS = m.G1
	if eS == 1 {
		o = I
		p = Z
		q = aw
		r = ax
		s = ay
		u = aI
		v = aJ
		t = 8
		goto a
	}
	bT = bS
	goto ah
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	eo = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a0 = en
	a1 = eo
	a2 = ep
	bN = eq
	goto a6
n:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bR
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bS = 0
	goto m
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a3 = ex
	goto a8
a9:
	ez = m.G0
	J = ez - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a0
	aA = J + 12
	aB = J + 8
	z = J
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3863(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bQ = aA
		bR = 0
		goto n
	}
	goto bc
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = eE
	goto be
bf:
	a5 = 1
	m.StepsLeft = b - 1
	eG = Fn6295(m, a4, a2, a5, z)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == a5 {
		bQ = a4
		bR = a5
		goto n
	}
	bP = eG
	goto bg
bh:
	m.G0 = z + 16
	bS = bP
	goto m
ai:
	m.StepsLeft = b
	return bT
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bW, bX, bY, bZ, b0, w, b1, b2, b3, b4, b5, d, g, bb, K int32
	var L, b6, b7, b8, b9, ca, cb, cc, j, cd, N, ce, bc, cf, bd, O int32
	var cg, be, ch, ci, P, B, C, D, cj, bf, ck, cl, ab, cm, aK, cn int32
	var co, cp, cq, cr, ac, cs, ct, cu, cv, E, x, bg, bh, cw, cx, cy int32
	var cz, cA, cB, cC, Q, cD, cE, bi, h, ad, cF, bj, cG, bk, cH, cI int32
	var aL, cJ, k, cK, R, cL, cM, cN, cO, bl, cP, aM, cQ, S, cR, ae int32
	var af, cS, cT, cU, cV, cW, ag, cX, bm, cY, cZ, bn, aN, c0, ah, ai int32
	var aj, ak, c1, c2, c3, c4, c5, c6, al, c7, c8, c9, bo, bp, da, am int32
	var db, dc, an, dd, de, df, aO, dg, l, i, bq, ao, y, dh, di, T int32
	var dj, br, e, aP, dk, dl, bs, bt, dm, n, bu, dn, bv, bw, bx, F int32
	var G, U, V, do, dp, dq, dr, W, ds, dt, du, ap, X, aq, dv, dw int32
	var by, aQ, aR, dx, bz, aS, dy, aT, dz, dA, dB, dC, dD, aU, dE, dF int32
	var bA, bB, dG, dH, dI, dJ, dK, dL, dM, aV, dN, dO, dP, ar, aW, dQ int32
	var bC, dR, dS, Y, dT, dU, bD, dV, dW, bE, bF, dX, dY, dZ, d0, d1 int32
	var d2, aX, d3, d4, d5, bG, d6, aY, d7, H, bH, bI, bJ, d8, bK, d9 int32
	var bL, ea, eb, ec, as, at, au, av, ed, ee, ef, aZ, eg, I, Z, aw int32
	var ax, ay, eh, bM, ei, ej, ek, el, em, az, en, eo, ep, eq, a0, a1 int32
	var a2, bN, er, es, et, eu, ev, ew, ex, a3, ey, ez, J, aA, aB, z int32
	var eA, bO, eB, eC, eD, eE, a4, eF, a5, eG, eH, bP, eI, bQ, bR, eJ int32
	var eK, eL, eM, eN, eO, aC, eP, eQ, eR, bS, eS, bT, eT, o, p, q int32
	var r, s, t, eU, eV, eW, eX, eY, eZ, A, e0, e1, e2 int32
	var bU, e3, e4, f, c, e5, aD, e6, aE, aF, aG, e7, bV, a6, a7, e8 float64
	var aH, e9, a8, a9, ba, aI, aJ, u, v float64
	aa = 0
	bU = float64(0)
	bW = m.G1
	if bW == 2 {
		goto o
	}
	d = l0
	g = l1
	bb = aa
	K = aa
	L = aa
	f = bU
	c = bU
p:
	b6 = m.G1
	if b6 == 2 {
		goto q
	}
	j = aa
r:
	cd = m.G1
	if cd != 0 {
		goto s
	}
	N = g & 1
t:
	ce = m.G1
	if ce == 0 {
		goto u
	}
	P = d
	B = N
	C = K
	D = L
v:
	cj = m.G1
	bf = 0
	if base.B2i32(cj == bf)|base.B2i32(j == bf) != 0 {
		goto w
	}
	ab = g
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	am = ab
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	an = P
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	aO = an
D:
	dg = m.G1
	if dg == 0 {
		goto E
	}
	l = aO
	i = am
	bq = B
	ao = C
	y = D
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	T = bq
H:
	dj = m.G1
	if dj == 0 {
		goto I
	}
	e = T
	aP = ao
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	U = aP
	V = y
L:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	aD = f
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	W = l
P:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
	aE = c
R:
	du = m.G1
	if du == 0 {
		by = W
		aQ = U
		aR = V
		a6 = aE
		a7 = base.F64_div(aD, aE)
		goto S
	}
	ap = W
	X = U
	aq = V
	aF = aD
	aG = aE
g:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
	bV = aF
U:
	by = ap
	aQ = X
	aR = aq
	a6 = aG
	a7 = bV
S:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aS = by
	aH = a7
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	aY = aS
Y:
	d7 = m.G1
	if d7 == 0 {
		goto Z
	}
	H = aY
	bH = e
	bI = aQ
	bJ = aR
	a9 = aH
	ba = a6
aa:
	d8 = m.G1
	if d8 == 0 {
		goto ab
	}
	as = i
	at = bH
	au = bI
	av = bJ
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	aZ = H
ae:
	eg = m.G1
	if eg == 0 {
		goto af
	}
	I = aZ
	Z = as
	aw = at
	ax = au
	ay = av
	aI = a9
	aJ = ba
e:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 8) != 0 {
		goto ag
	}
	bT = I
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 36
	b0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e3 = *(*float64)(unsafe.Add(a, uint32(w)+20))
	e4 = *(*float64)(unsafe.Add(a, uint32(w)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = b1
	g = b5
	bb = b2
	K = b3
	L = b4
	f = e3
	c = e4
	goto p
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*float64)(unsafe.Add(a, uint32(A)+28)) = v
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	j = cc
	goto r
s:
	N = bb
	goto t
u:
	if N == 0 {
		goto aj
	}
ak:
	if d == 0 {
		goto h
	}
	if d&3 != 0 {
		goto h
	}
	O = d + 4
c:
	cg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	be = d + 12
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	P = be
	B = ci
	C = cg
	D = ch
	goto v
aj:
	if g == 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	if g&2 != 0 {
		I = d
		Z = g
		aw = N
		ax = K
		ay = L
		aI = f
		aJ = c
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = base.B2i32(bc&31 != 10)
	if bc&31 != 10 {
		l = d
		i = g
		bq = cf
		ao = K
		y = L
		goto F
	}
	goto ak
h:
	switch d {
	case 0:
		O = 18598476
		goto c
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	bd = 18599684
ao:
	O = bd
	goto c
am:
	O = 18598472
	goto c
al:
	O = 18598468
	goto c
an:
	bd = 18598396
	goto ao
w:
	m.StepsLeft = b - 1
	ck = Fn3893(m, g, D)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = P
		p = g
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 0
		goto a
	}
	ab = ck
	goto x
y:
	aK = 0
	cn = m.G1
	if cn == 2 {
		goto ap
	}
	E = C
	x = ab
	bg = aK
	bh = aK
aq:
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	Q = aK
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	h = bg
	ad = bh
au:
	cF = m.G1
	if ad != 0 {
		goto av
	}
	bj = 1
aw:
	if bj != 0 {
		goto ax
	}
	k = E
ay:
	cK = m.G1
	if cK != 0 {
		goto az
	}
	R = base.B2i32(k == 0)
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
aC:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto aD
	}
	aM = k
aE:
	cQ = m.G1
	if cQ == 0 {
		aN = aM
		goto i
	}
	S = aM
f:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ae = S
	af = x
aG:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Q == 2) != 0 {
		goto aH
	}
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
	ag = ae
aK:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Q == 3) != 0 {
		goto aL
	}
	bn = ag
aM:
	aN = bn
i:
	c0 = m.G1
	if c0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = 1
	da = m.G1
	if da == bp {
		o = P
		p = ab
		q = B
		r = C
		s = D
		u = f
		v = c
		t = bp
		goto a
	}
	am = bo
	goto z
ap:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = cs
	x = cv
	bg = ct
	bh = cu
	goto aq
d:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ak
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bo = 0
	goto j
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	Q = cC
	goto as
at:
	cE = m.G0
	bi = cE - 16
	m.G0 = bi
	h = bi
	ad = base.B2i32(E&1 == 0)
	goto au
av:
	bj = cF
	goto aw
ax:
	cG = m.G1
	bk = 0
	if base.B2i32(cG == bk)|base.B2i32(Q == bk) != 0 {
		goto aO
	}
	aL = E
aP:
	cJ = m.G1
	if cJ == 0 {
		aN = aL
		goto i
	}
	k = aL
	goto ay
aO:
	m.StepsLeft = b - 1
	cH = Fn3899(m, E, x)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ah = E
		ai = x
		aj = ad
		ak = 0
		goto d
	}
	aL = cH
	goto aP
az:
	R = ad
	goto aA
aB:
	if R != 0 {
		S = k
		goto f
	}
	if k&2 != 0 {
		S = k
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if cM&31 != 10 {
		S = k
		goto f
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	cO = Fn1621(m, k, x)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cP = m.G1
	if cP == bl {
		ah = k
		ai = x
		aj = R
		ak = bl
		goto d
	}
	aM = cO
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	ae = h + 12
	af = h + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3863(m, ae, af)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ah = ae
		ai = af
		aj = R
		ak = 2
		goto d
	}
	goto aI
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = cW
	goto aK
aL:
	bm = 1
	m.StepsLeft = b - 1
	cY = Fn6295(m, ag, 45, bm, h)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bm {
		ah = ag
		ai = af
		aj = R
		ak = 3
		goto d
	}
	bn = cY
	goto aM
aN:
	m.G0 = h + 16
	bo = aN
	goto j
A:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	an = dc
	goto B
C:
	m.StepsLeft = b - 1
	de = Fn4732(m, B, am, an)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		o = an
		p = am
		q = B
		r = C
		s = D
		u = f
		v = c
		t = 2
		goto a
	}
	aO = de
	goto D
E:
	m.StepsLeft = b
	return aO
G:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	T = di&31 - 4
	goto H
I:
	switch T {
	case 0:
	default:
		I = l
		Z = i
		aw = T
		ax = ao
		ay = y
		aI = f
		aJ = c
		goto e
	case 11:
		H = l
		bH = T
		bI = ao
		bJ = y
		a9 = f
		ba = c
		goto aa
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	e = br
	aP = br & 1
	goto J
K:
	if aP == 0 {
		goto aQ
	}
aR:
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bu = n & 1
	if bu != 0 {
		ap = l
		X = n
		aq = bu
		aF = f
		aG = c
		goto g
	}
	dn = base.B2i32(n == 0)
	if n == 0 {
		F = n
		G = dn
		goto b
	}
	bv = n & 2
	if bv != 0 {
		F = n
		G = bv
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = base.B2i32(bw&31 == 10)
	if bw&31 == 10 {
		ap = l
		X = n
		aq = bx
		aF = f
		aG = c
		goto g
	}
	F = n
	G = bx
b:
	U = F
	V = G
	goto L
aQ:
	dl = base.B2i32(e == 0)
	if e == 0 {
		F = dl
		G = y
		goto b
	}
	bs = e & 2
	if bs != 0 {
		F = bs
		G = y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		F = dm
		G = y
		goto b
	}
	goto aR
M:
	m.StepsLeft = b - 1
	e5 = Fn4095(m, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		o = l
		p = i
		q = e
		r = U
		s = V
		u = f
		v = c
		t = 3
		goto a
	}
	aD = e5
	goto N
O:
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	W = dr
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn4095(m, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = W
		p = i
		q = e
		r = U
		s = V
		u = aD
		v = c
		t = 4
		goto a
	}
	aE = e6
	goto R
T:
	m.StepsLeft = b - 1
	e7 = Fn3916(m, e, X)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = ap
		p = i
		q = e
		r = X
		s = aq
		u = aF
		v = aG
		t = 5
		goto a
	}
	bV = e7
	goto U
V:
	bz = i + 8
	e8 = *(*float64)(unsafe.Add(a, uint32(bz)))
	aS = bz
	aH = base.F64_sub(a7, e8)
	goto W
X:
	aT = 0
	dz = m.G1
	if dz == 2 {
		goto aS
	}
	a8 = aH
	bA = aT
	bB = aT
aT:
	dG = m.G1
	if dG == 2 {
		goto aU
	}
	aV = aT
aV:
	dN = m.G1
	if dN == 0 {
		goto aW
	}
	ar = bA
	aW = bB
aX:
	dQ = m.G1
	bC = 0
	if base.B2i32(dQ == bC)|base.B2i32(aV == bC) != 0 {
		goto aY
	}
	Y = ar
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
a1:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aV == 1) != 0 {
		goto a2
	}
a3:
	dW = m.G1
	if dW == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d6 = m.G1
	if d6 == 1 {
		o = aS
		p = i
		q = e
		r = aQ
		s = aR
		u = aH
		v = a6
		t = 6
		goto a
	}
	aY = bG
	goto Y
aS:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 16
	dD = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dD)))
	e9 = *(*float64)(unsafe.Add(a, uint32(aU)))
	dE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	a8 = e9
	bA = dF
	bB = dE
	goto aT
l:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bF
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*float64)(unsafe.Add(a, uint32(aX))) = a8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aW
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bG = 0
	goto k
aU:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aV = dM
	goto aV
aW:
	dO = *(*int32)(unsafe.Add(a, _consts[73]))
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = dP
	aW = dO
	goto aX
aY:
	m.StepsLeft = b - 1
	dR = Fn2662(m, ar, aW, 4, 16)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = ar
		bF = 0
		goto l
	}
	Y = dR
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = a8
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn6011(m, Y)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dV = m.G1
	if dV == bD {
		bE = Y
		bF = bD
		goto l
	}
	goto a3
a4:
	bG = Y
	goto k
Z:
	m.StepsLeft = b
	return aY
ab:
	bK = 8
	d9 = *(*int32)(unsafe.Add(a, uint32(H+bK)))
	bL = 12
	ea = *(*int32)(unsafe.Add(a, uint32(H+bL)))
	eb = *(*int32)(unsafe.Add(a, uint32(i+bK)))
	ec = *(*int32)(unsafe.Add(a, uint32(i+bL)))
	as = ec
	at = d9
	au = ea
	av = eb
	goto ac
ad:
	m.StepsLeft = b - 1
	ee = Fn4733(m, H, at, au, av, as, 45)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		o = H
		p = as
		q = at
		r = au
		s = av
		u = a9
		v = ba
		t = 7
		goto a
	}
	aZ = ee
	goto ae
af:
	m.StepsLeft = b
	return aZ
ag:
	bM = 0
	ei = m.G1
	if ei == 2 {
		goto a5
	}
	a0 = I
	a1 = Z
	a2 = 45
	bN = bM
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	a3 = bM
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	aA = a0
	aB = a1
	z = bN
ba:
	eA = m.G1
	bO = 0
	if base.B2i32(eA == bO)|base.B2i32(a3 == bO) != 0 {
		goto bb
	}
bc:
	eC = m.G1
	if eC == 0 {
		goto bd
	}
	a4 = aA
be:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(a3 == 1) != 0 {
		goto bf
	}
	bP = aB
bg:
	eI = m.G1
	if eI == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eS = m.G1
	if eS == 1 {
		o = I
		p = Z
		q = aw
		r = ax
		s = ay
		u = aI
		v = aJ
		t = 8
		goto a
	}
	bT = bS
	goto ah
a5:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	eo = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	a0 = en
	a1 = eo
	a2 = ep
	bN = eq
	goto a6
n:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bR
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = z
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bS = 0
	goto m
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	a3 = ex
	goto a8
a9:
	ez = m.G0
	J = ez - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a0
	aA = J + 12
	aB = J + 8
	z = J
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn3863(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bQ = aA
		bR = 0
		goto n
	}
	goto bc
bd:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a4 = eE
	goto be
bf:
	a5 = 1
	m.StepsLeft = b - 1
	eG = Fn6295(m, a4, a2, a5, z)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == a5 {
		bQ = a4
		bR = a5
		goto n
	}
	bP = eG
	goto bg
bh:
	m.G0 = z + 16
	bS = bP
	goto m
ai:
	m.StepsLeft = b
	return bT
}
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, cp, cq, cr, cs, ct, G, cu, cv, cw, cx, cy, e, c, bk, v int32
	var g, cz, cA, cB, cC, cD, cE, cF, h, cG, aG, cH, cI, bl, bm, cJ int32
	var cK, cL, cM, ah, ai, cN, bn, cO, cP, aH, cQ, w, bo, x, cR, cS int32
	var y, cT, cU, aI, cV, cW, cX, cY, cZ, H, c0, c1, c2, k, bp, bq int32
	var c3, c4, c5, c6, c7, c8, c9, z, da, br, aJ, l, db, dc, bs, bt int32
	var dd, i, de, A, I, df, bu, dg, dh, di, J, dj, bv, dk, dl, dm int32
	var dn, do, aK, dp, K, L, dq, dr, ds, dt, du, bw, dv, N, O, P int32
	var dw, dx, dy, dz, dA, dB, Q, dC, dD, dE, aL, bx, dF, aj, dG, dH int32
	var dI, dJ, dK, dL, aM, dM, dN, aN, aO, dO, dP, dQ, dR, dS, dT, dU int32
	var aP, dV, by, dW, dX, aQ, ak, dY, bz, dZ, d0, R, d1, d2, bA, d3 int32
	var d4, bB, bC, d5, d6, d7, d8, d9, ea, aR, eb, ec, ed, bD, ee, aS int32
	var ef, d, eg, bE, bF, aT, f, eh, al, ei, bG, ej, aU, bH, ek, bI int32
	var bJ, aV, aW, el, am, em, en, eo, ep, eq, S, er, es, et, eu, ev int32
	var T, U, bK, bL, bM, ew, ex, ey, ez, eA, eB, eC, aX, eD, eE, bN int32
	var an, ao, V, eF, bO, eG, bP, eH, eI, W, eJ, aY, eK, eL, aZ, eM int32
	var eN, bQ, a0, eO, bR, bS, bT, eP, bU, bV, bW, eQ, eR, eS, eT, eU int32
	var eV, X, eW, eX, eY, bX, eZ, ap, e0, bY, bZ, b0, e1, b1, a1, e2 int32
	var b2, b3, b4, b5, e3, b6, B, e4, e5, e6, e7, aq, ar, as, e8, e9 int32
	var fa, a2, fb, C, D, Y, Z, fc, b7, fd, fe, ff, fg, fh, at, fi int32
	var fj, fk, fl, a3, a4, a5, b8, fm, fn, fo, fp, fq, fr, fs, a6, ft int32
	var fu, E, au, av, t, fv, b9, fw, fx, fy, fz, a7, fA, a8, fB, fC int32
	var ca, fD, cb, cc, fE, fF, fG, fH, fI, fJ, aw, fK, fL, fM, cd, fN int32
	var a9, fO, ax, ay, az, aA, fP, ce, fQ, fR, fS, fT, fU, fV, fW, cf int32
	var fX, fY, fZ, f0, f1, f2, f3, cg, f4, f5, ba, f6, ch, ci, f7, f8 int32
	var f9, ga, gb, gc, gd, cj, ge, gf, gg, gh, gi, gj, gk, j, u, aa int32
	var ab, gl, ck, gm, cl, gn, gp, gq, bb, bc, bd, be, gr, gs, gt, cm int32
	var gu, n, o, p, q, r, s, gv, gw, gx, gy, gz, gA, ac, gB, gC int32
	var gD int32
	var cn, gE, gF, ad, F, gG, aB, gH, aC, aD, aE, aF, gI, bf, ae, af float64
	var gJ, co, bg, bh, bi, bj float64
	ag = 0
	cp = m.G1
	if cp == 2 {
		goto s
	}
	e = l0
	c = l1
	bk = ag
	v = ag
	g = ag
t:
	cz = m.G1
	if cz == 2 {
		goto u
	}
	h = ag
v:
	cG = m.G1
	if cG != 0 {
		goto w
	}
	aG = c & 1
x:
	cH = m.G1
	if cH == 0 {
		goto y
	}
	ah = aG
	ai = v
z:
	cN = m.G1
	bn = 0
	if base.B2i32(cN == bn)|base.B2i32(h == bn) != 0 {
		goto A
	}
	aH = e
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	w = aH
	bo = ah
	x = ai
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	y = bo
F:
	cT = m.G1
	if cT == 0 {
		goto G
	}
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	aj = w
J:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
	aS = aj
L:
	ef = m.G1
	if ef == 0 {
		goto M
	}
	d = aS
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	aT = y
	f = x
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	al = aT
R:
	ei = m.G1
	if ei == 0 {
		goto S
	}
	aW = al
T:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	ap = aW
V:
	e0 = m.G1
	if e0 == 0 {
		goto W
	}
	bZ = ap
X:
	b0 = bZ
Y:
	e1 = m.G1
	if e1 == 0 {
		goto Z
	}
	a1 = b0
h:
	e2 = m.G1
	if e2 == 0 {
		goto aa
	}
	b3 = a1
ab:
	b4 = b3
ac:
	if f != 0 {
		goto ad
	}
	b5 = 18599684
ae:
	e3 = m.G1
	if e3 != 0 {
		goto af
	}
	b6 = b5
ag:
	B = b6
d:
	e4 = m.G1
	if e4 == 0 {
		goto ah
	}
	aq = d
	ar = c
	as = B
ai:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 4) != 0 {
		goto aj
	}
	a2 = aq
ak:
	fb = m.G1
	if fb == 0 {
		goto al
	}
	C = a2
	D = ar
	Y = as
	Z = f
f:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 5) != 0 {
		goto am
	}
	a9 = C
an:
	fO = m.G1
	if fO == 0 {
		goto ao
	}
	ax = a9
	ay = D
	az = Y
	aA = Z
i:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 6) != 0 {
		goto ap
	}
aq:
	gk = m.G1
	if gk == 0 {
		goto ar
	}
	j = ax
	u = ay
	aa = az
	ab = aA
e:
	gl = m.G1
	if gl == 0 {
		goto as
	}
	bb = u
	bc = aa
	bd = ab
	be = g
at:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 7) != 0 {
		goto au
	}
	cm = j
av:
	gu = m.G1
	if gu == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e = cu
	c = cy
	bk = cv
	v = cw
	g = cx
	goto t
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = s
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = r
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	m.StepsLeft = b
	return 0
u:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto v
w:
	aG = bk
	goto x
y:
	if aG == 0 {
		goto ax
	}
ay:
	cK = base.B2i32(c == 1)
	if c == 1 {
		ax = e
		ay = c
		az = cK
		aA = v
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ah = cM
	ai = cL
	goto z
ax:
	cI = base.B2i32(c == 0)
	if c == 0 {
		C = e
		D = c
		Y = cI
		Z = v
		goto f
	}
	bl = c & 2
	if bl != 0 {
		C = e
		D = c
		Y = bl
		Z = v
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = base.B2i32(bm&31 != 10)
	if bm&31 != 10 {
		w = e
		bo = cJ
		x = v
		goto D
	}
	goto ay
A:
	m.StepsLeft = b - 1
	cO = Fn4736(m, e, ah, ai, c, 3, 47)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		n = e
		o = c
		p = ah
		q = ai
		r = g
		s = 0
		goto a
	}
	aH = cO
	goto B
C:
	m.StepsLeft = b
	return aH
E:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cS&31 - 4
	goto F
G:
	switch y {
	case 0:
	default:
		C = w
		D = c
		Y = y
		Z = x
		goto f
	case 11:
		d = w
		goto N
	}
	goto H
I:
	aI = 0
	cn = float64(0)
	cV = m.G1
	if cV == 2 {
		goto az
	}
	k = w
	bp = aI
	bq = aI
	ad = cn
	F = cn
aA:
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	z = aI
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
	aJ = bp
	l = bq
aE:
	db = m.G1
	if db == 0 {
		goto aF
	}
	I = aJ
aG:
	df = m.G1
	bu = 0
	if base.B2i32(df == bu)|base.B2i32(z == bu) != 0 {
		goto aH
	}
	aB = ad
aI:
	dh = m.G1
	if dh == 0 {
		goto aJ
	}
	J = k
aK:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(z == 1) != 0 {
		goto aL
	}
	aC = F
aM:
	dl = m.G1
	if dl != 0 {
		goto aN
	}
	aD = base.F64_div(aB, aC)
aO:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(z == 2) != 0 {
		goto aP
	}
	aK = J
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	K = aK
	L = I
	aE = aD
	aF = aC
j:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(z == 3) != 0 {
		goto aS
	}
	bf = aE
aT:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(z == 4) != 0 {
		goto aU
	}
	bw = K
aV:
	dv = m.G1
	if dv == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = 1
	dF = m.G1
	if dF == bx {
		n = w
		o = c
		p = y
		q = x
		r = g
		s = bx
		goto a
	}
	aj = aL
	goto J
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 28
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gE = *(*float64)(unsafe.Add(a, uint32(H)+20))
	gF = *(*float64)(unsafe.Add(a, uint32(H)+8))
	k = c0
	bp = c1
	bq = c2
	ad = gF
	F = gE
	goto aA
b:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = P
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = l
	*(*float64)(unsafe.Add(a, uint32(Q)+20)) = af
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	aL = 0
	goto g
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	z = c9
	goto aC
aD:
	br = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aJ = br & 1
	l = br
	goto aE
aF:
	if aJ == 0 {
		goto aX
	}
aY:
	i = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if i&1 != 0 {
		K = k
		L = i
		aE = ad
		aF = F
		goto j
	}
	if i == 0 {
		A = i
		goto c
	}
	if i&2 != 0 {
		A = i
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if de&31 == 10 {
		K = k
		L = i
		aE = ad
		aF = F
		goto j
	}
	A = i
c:
	I = A
	goto aG
aX:
	dc = base.B2i32(l == 0)
	if l == 0 {
		A = dc
		goto c
	}
	bs = l & 2
	if bs != 0 {
		A = bs
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	dd = base.B2i32(bt&31 != 10)
	if bt&31 != 10 {
		A = dd
		goto c
	}
	goto aY
aH:
	m.StepsLeft = b - 1
	gG = Fn4095(m, l)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		N = k
		O = I
		ae = ad
		af = F
		P = 0
		goto b
	}
	aB = gG
	goto aI
aJ:
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	J = di
	goto aK
aL:
	m.StepsLeft = b - 1
	gH = Fn4095(m, J)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dk = m.G1
	if dk == bv {
		N = J
		O = I
		ae = aB
		af = F
		P = bv
		goto b
	}
	aC = gH
	goto aM
aN:
	aD = aB
	goto aO
aP:
	m.StepsLeft = b - 1
	dn = Fn3868(m, aD)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		N = J
		O = I
		ae = aD
		af = aC
		P = 2
		goto b
	}
	aK = dn
	goto aQ
aR:
	aL = aK
	goto g
aS:
	m.StepsLeft = b - 1
	gI = Fn3916(m, l, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		N = K
		O = L
		ae = aE
		af = aF
		P = 3
		goto b
	}
	bf = gI
	goto aT
aU:
	m.StepsLeft = b - 1
	dt = Fn3868(m, bf)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		N = K
		O = L
		ae = bf
		af = aF
		P = 4
		goto b
	}
	bw = dt
	goto aV
aW:
	aL = bw
	goto g
K:
	dH = m.G1
	if dH == 2 {
		goto aZ
	}
	aN = aj
	aO = c
	co = float64(0)
a0:
	dO = m.G1
	if dO == 2 {
		goto a1
	}
	aP = 0
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
	aQ = aN
	ak = aO
	bj = co
a4:
	dY = m.G1
	bz = 0
	if base.B2i32(dY == bz)|base.B2i32(aP == bz) != 0 {
		goto a5
	}
	R = ak
a6:
	d1 = m.G1
	if d1 == 0 {
		goto a7
	}
a8:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aP == 1) != 0 {
		goto a9
	}
ba:
	d4 = m.G1
	if d4 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ee = m.G1
	if ee == 1 {
		n = aj
		o = c
		p = y
		q = x
		r = g
		s = 2
		goto a
	}
	aS = bD
	goto L
aZ:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	gJ = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = dM
	aO = dN
	co = gJ
	goto a0
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bB
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = bj
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bD = 0
	goto k
a1:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aP = dU
	goto a2
a3:
	by = 8
	bg = *(*float64)(unsafe.Add(a, uint32(aN+by)))
	bh = *(*float64)(unsafe.Add(a, uint32(aO+by)))
	if base.F64_ne(bh, float64(0)) != 0 {
		goto bc
	}
	if base.F64_eq(bg, float64(0)) != 0 {
		bi = math.Float64frombits(uint64(0x7ff8000000000000))
		goto m
	}
	bi = base.F64_mul(base.F64_mul(bg, base.F64_copysign(float64(1), bh)), math.Float64frombits(uint64(0x7ff0000000000000)))
m:
	dW = *(*int32)(unsafe.Add(a, _consts[73]))
	dX = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = dX
	ak = dW
	bj = bi
	goto a4
bc:
	bi = base.F64_div(bg, bh)
	goto m
a5:
	m.StepsLeft = b - 1
	dZ = Fn2662(m, aQ, ak, 4, 16)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bB = ak
		bC = 0
		goto l
	}
	R = dZ
	goto a6
a7:
	*(*float64)(unsafe.Add(a, uint32(R+8))) = bj
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn6011(m, R)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d3 = m.G1
	if d3 == bA {
		bB = R
		bC = bA
		goto l
	}
	goto ba
bb:
	bD = R
	goto k
M:
	m.StepsLeft = b
	return aS
O:
	bE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bF = base.B2i32(bE == 1)
	if bE == 1 {
		ax = d
		ay = c
		az = bF
		aA = x
		goto i
	}
	aT = bF
	f = d & 1
	goto P
Q:
	if f != 0 {
		a1 = aT
		goto h
	}
	al = base.B2i32(d == 0)
	goto R
S:
	if al != 0 {
		aV = al
		goto n
	}
	bG = d & 2
	if bG != 0 {
		aV = bG
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = ej&31 - 10
	switch aU {
	case 0:
		a1 = aU
		goto h
	default:
		aV = aU
	case 5:
		goto bd
	}
n:
	aW = aV
	goto T
bd:
	bH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ek = base.B2i32(bH != 3)
	if bH != 3 {
		j = d
		u = c
		aa = ek
		ab = f
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bJ = base.B2i32(bI == 3)
	if bI == 3 {
		b0 = bJ
		goto Y
	}
	j = d
	u = c
	aa = bJ
	ab = f
	goto e
U:
	am = 0
	em = m.G1
	if em == 2 {
		goto be
	}
	T = d
	U = 3
	bK = am
	bL = am
	bM = am
bf:
	ew = m.G1
	if ew == 2 {
		goto bg
	}
	aX = am
bh:
	eD = m.G1
	if eD == 0 {
		goto bi
	}
	an = bK
	ao = bL
	V = bM
bj:
	eF = m.G1
	if ao != 0 {
		goto bk
	}
	bO = 1
bl:
	if bO != 0 {
		goto bm
	}
	bT = an
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eZ = m.G1
	if eZ == 1 {
		n = d
		o = c
		p = aW
		q = f
		r = g
		s = 3
		goto a
	}
	ap = bX
	goto V
be:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	es = *(*int32)(unsafe.Add(a, uint32(S)+8))
	et = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = er
	U = ev
	bK = es
	bL = et
	bM = eu
	goto bf
p:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bW
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = V
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	bX = 0
	goto o
bg:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aX = eC
	goto bh
bi:
	eE = m.G0
	bN = eE - 16
	m.G0 = bN
	an = 6
	ao = base.B2i32(T == U)
	V = bN
	goto bj
bk:
	bO = eF
	goto bl
bm:
	eG = m.G1
	bP = 0
	if base.B2i32(eG == bP)|base.B2i32(aX == bP) != 0 {
		goto bp
	}
	W = an
bq:
	eJ = m.G1
	if eJ != 0 {
		goto br
	}
	aY = base.B2i32(W != 10)
bs:
	eK = m.G1
	if eK == 0 {
		goto bt
	}
bu:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aX == 1) != 0 {
		goto bv
	}
	bQ = W
bw:
	a0 = bQ
bx:
	eO = m.G1
	if eO != 0 {
		goto by
	}
	if a0&-3 != 0 {
		goto bz
	}
	bR = 0
bA:
	bS = bR
bB:
	bT = bS
	goto bn
bp:
	m.StepsLeft = b - 1
	eH = Fn6163(m, T, U)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bU = an
		bV = ao
		bW = 0
		goto p
	}
	W = eH
	goto bq
br:
	aY = ao
	goto bs
bt:
	if aY != 0 {
		a0 = W
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	goto bu
bv:
	aZ = 1
	m.StepsLeft = b - 1
	eM = Fn6295(m, T, 140, aZ, V)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == aZ {
		bU = W
		bV = aY
		bW = aZ
		goto p
	}
	bQ = eM
	goto bw
by:
	bS = a0
	goto bB
bz:
	bR = 6
	goto bA
bo:
	m.G0 = V + 16
	bX = bT
	goto o
W:
	bY = base.B2i32(ap == 0)
	if ap == 0 {
		j = d
		u = c
		aa = bY
		ab = f
		goto e
	}
	bZ = bY
	goto X
Z:
	if d == 0 {
		goto bC
	}
	if d&2 == 0 {
		B = d + 4
		goto d
	}
bC:
	b1 = 18598476
	switch d {
	case 0:
		B = b1
		goto d
	default:
		b4 = b1
		goto ac
	case 2:
		goto bD
	case 6:
	}
	B = 18598472
	goto d
bD:
	B = 18598468
	goto d
aa:
	b2 = base.B2i32(d != 3)
	if d != 3 {
		j = d
		u = c
		aa = b2
		ab = f
		goto e
	}
	b3 = b2
	goto ab
ad:
	b5 = 18598396
	goto ae
af:
	b6 = b4
	goto ag
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	e6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = e5
	ar = e7
	as = e6
	goto ai
aj:
	m.StepsLeft = b - 1
	e9 = Fn4732(m, aq, as, ar)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		n = aq
		o = ar
		p = as
		q = f
		r = g
		s = 4
		goto a
	}
	a2 = e9
	goto ak
al:
	m.StepsLeft = b
	return a2
am:
	b7 = 0
	fd = m.G1
	if fd == 2 {
		goto bE
	}
	a3 = C
	a4 = D
	a5 = 47
	b8 = b7
bF:
	fm = m.G1
	if fm == 2 {
		goto bG
	}
	a6 = b7
bH:
	ft = m.G1
	if ft == 0 {
		goto bI
	}
	au = a3
	av = a4
	t = b8
bJ:
	fv = m.G1
	b9 = 0
	if base.B2i32(fv == b9)|base.B2i32(a6 == b9) != 0 {
		goto bK
	}
bL:
	fx = m.G1
	if fx == 0 {
		goto bM
	}
	a7 = au
bN:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a6 == 1) != 0 {
		goto bO
	}
	ca = av
bP:
	fD = m.G1
	if fD == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fN = m.G1
	if fN == 1 {
		n = C
		o = D
		p = Y
		q = Z
		r = g
		s = 5
		goto a
	}
	a9 = cd
	goto an
bE:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 16
	fh = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	fj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = fi
	a4 = fj
	a5 = fk
	b8 = fl
	goto bF
r:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = cc
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = cb
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = t
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 16
	cd = 0
	goto q
bG:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a6 = fs
	goto bH
bI:
	fu = m.G0
	E = fu - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = a3
	au = E + 12
	av = E + 8
	t = E
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3863(m, au, av)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cb = au
		cc = 0
		goto r
	}
	goto bL
bM:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = fz
	goto bN
bO:
	a8 = 1
	m.StepsLeft = b - 1
	fB = Fn6295(m, a7, a5, a8, t)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == a8 {
		cb = a7
		cc = a8
		goto r
	}
	ca = fB
	goto bP
bQ:
	m.G0 = t + 16
	cd = ca
	goto q
ao:
	m.StepsLeft = b
	return a9
ap:
	ce = 0
	fQ = m.G1
	if fQ == 2 {
		goto bR
	}
	cf = ce
bS:
	fX = m.G1
	if fX == 2 {
		goto bT
	}
	cg = ce
bU:
	f4 = m.G1
	if f4 == 0 {
		goto bV
	}
	ba = cf
bW:
	f6 = m.G1
	ch = 0
	if base.B2i32(f6 == ch)|base.B2i32(cg == ch) != 0 {
		goto bX
	}
bY:
	f8 = m.G1
	if f8 == 0 {
		goto bZ
	}
b0:
	gj = m.G1
	if gj == 1 {
		n = ax
		o = ay
		p = az
		q = aA
		r = g
		s = 6
		goto a
	}
	goto aq
bR:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cf = fW
	goto bS
b1:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = ci
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cj = 4
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cj
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = ba
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + cj
	goto b0
bT:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cg = f3
	goto bU
bV:
	f5 = *(*int32)(unsafe.Add(a, _consts[74]))
	ba = f5
	goto bW
bX:
	ci = 0
	m.StepsLeft = b - 1
	Fn2311(m, ba, 16909440, ci)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ck = 8
	gm = *(*int32)(unsafe.Add(a, uint32(j+ck)))
	cl = 12
	gn = *(*int32)(unsafe.Add(a, uint32(j+cl)))
	gp = *(*int32)(unsafe.Add(a, uint32(u+ck)))
	gq = *(*int32)(unsafe.Add(a, uint32(u+cl)))
	bb = gq
	bc = gm
	bd = gn
	be = gp
	goto at
au:
	m.StepsLeft = b - 1
	gs = Fn4736(m, j, bc, bd, be, bb, 47)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		n = j
		o = bb
		p = bc
		q = bd
		r = be
		s = 7
		goto a
	}
	cm = gs
	goto av
aw:
	m.StepsLeft = b
	return cm
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b, f, t, N, O, P, Q, R, S, T, U int32
	var V, W, X, a1, a2, a3, a4, a5, a6, a7, Y, a8, a9, u, ba, Z int32
	var aa, bb, v, w, ab, bc, ac, ad, bd, x, ae, be, af, ag, ah, o int32
	var y, z, A, B, C, ai, D, aj, h, ak, al, bf, bg, bh, am, bi int32
	var E, an, bj, p, q, n, l, j, bk, ao, bl, ap, bm, bn, aq, ar int32
	var i, bo, as, r, bp, bq, F, br, at, au, av, G, H, I, J, bs int32
	var s, K, bt, aw, k, bu, bv, bw, bx, ax, L, ay, az, aA, aB, by int32
	var aC, bz, aD, bA, aE, bB, bC, aF, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, e, bM, bN, bO int32
	var aG, aH int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	b = l0
	f = l1
	t = l2
	N = g
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = g
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	Y = g
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	u = O
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	v = N
	w = u
	ab = Q
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	x = w
	ae = ab
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	ah = P
	o = S
	y = T
	z = U
	A = V
	B = W
	C = X
q:
	ai = t
	D = v
	aj = x
	h = ah
	ak = ae
	al = R
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = m.G1
	if bf == 0 {
		goto s
	}
	p = ai
	q = D
	n = aj
	l = ak
	j = al
t:
	bk = m.G1
	if bk|l == 0 {
		goto u
	}
	bl = m.G1
	ap = 0
	if base.B2i32(bl == ap)|base.B2i32(Y == ap) != 0 {
		goto v
	}
	aq = n
w:
	ar = q
	i = aq
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	at = ar
	au = l
	av = j
z:
	G = at
	H = i
	I = au
	J = av
b:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	aw = h
B:
	k = aw
a:
	bu = m.G1
	if bu == 0 {
		goto C
	}
c:
	bD = m.G1
	if bD == 0 {
		goto D
	}
d:
	bE = m.G1
	if bE == 0 {
		goto E
	}
F:
	m.StepsLeft = c
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 56
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aN
	f = a0
	t = aO
	N = aP
	O = aQ
	P = aR
	Q = aS
	R = aT
	S = aU
	T = aV
	U = aW
	V = aX
	W = aY
	X = aZ
	goto g
G:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = C
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 56
	m.StepsLeft = c
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Y = a7
	goto i
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	u = base.B2i32(a9 == 0)
	goto k
l:
	if u == 0 {
		goto H
	}
I:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	goto d
J:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Z
	w = base.B2i32(aa != bb)
	ab = aa
	goto m
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if Z != 0 {
		goto J
	}
	goto I
n:
	if w != 0 {
		goto c
	}
	ac = 4
	ad = *(*int32)(unsafe.Add(a, uint32(b+ac)))
	bd = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	if ad != bd {
		goto c
	}
	x = base.B2i32(0 < v)
	ae = ad
	goto o
p:
	if x != 0 {
		af = 29
		ag = 28
		ah = 0
		o = b + ag
		y = t + 8
		z = b + af
		A = f + af
		B = f + ag
		C = f + 24
		goto q
	}
	k = 0
	goto a
s:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if bg <= h {
		k = h
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	am = h + o
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bh != bi {
		k = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(E+12)))
	p = am
	q = E
	n = an
	l = base.B2i32(an != bj)
	j = D + o
	goto t
u:
	ao = 0
	if uint32(p) < uint32(j) {
		ar = ao
		i = n
		goto x
	}
	G = ao
	H = n
	I = l
	J = j
	goto b
v:
	m.StepsLeft = c - 1
	bm = Fn4948(m, p, j, q)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto G
	}
	aq = bm
	goto w
y:
	if i < 2 {
		goto K
	}
	as = h + z
	r = 0
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+A+r))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r+as))))
	if bp != bq {
		k = h
		goto a
	}
	F = r + 1
	br = base.B2i32(i-1 != F)
	if i-1 != F {
		r = F
		goto L
	}
	at = i
	au = br
	av = as
	goto z
K:
	G = i
	H = i
	I = l
	J = j
	goto b
A:
	s = G + h
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bt = base.B2i32(s < K)
	if s < K {
		ai = bt
		D = K
		aj = H
		h = s
		ak = I
		al = J
		goto r
	}
	aw = s
	goto B
C:
	bv = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bv == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if k < bw {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bx <= k {
		goto M
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	ax = 20
	L = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	ay = b + ax
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 0 <= az {
		goto N
	}
	aA = L
O:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA
P:
	aB = 8
	by = *(*int32)(unsafe.Add(a, uint32(f+aB)))
	aC = b + aB
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = by & bz
	aD = 12
	bA = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	aE = b + aD
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bC != 0 {
		goto Q
	}
	aF = 0
R:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	m.StepsLeft = c
	return
N:
	if L < 0 {
		goto P
	}
	aA = az | L
	goto O
Q:
	aF = bA & bB
	goto R
D:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	goto d
E:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(b+28))) = uint8(bF)
	goto F
}
func Fn4974(m *base.Module, l0 int32) int32 {
	var a int32
	if 0 <= l0 {
		goto a
	}
	switch l0 + 403 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 180:
		goto f
	case 181:
		goto g
	case 182:
		goto h
	case 183:
		goto i
	case 184:
		goto j
	case 185:
		goto k
	case 186:
		goto l
	case 187:
		goto m
	case 188:
		goto n
	case 189:
		goto o
	case 191:
		goto p
	case 192:
		goto q
	case 193:
		goto r
	case 194:
		goto s
	case 195:
		goto t
	case 196:
		goto u
	case 197:
		goto v
	case 198:
		goto w
	case 199:
		goto x
	case 200:
		goto y
	case 201:
		goto z
	case 202:
		goto A
	case 203:
		goto B
	case 279:
		goto C
	case 280:
		goto D
	case 281:
		goto E
	case 282:
		goto F
	case 284:
		goto G
	case 285:
		goto H
	case 286:
		goto I
	case 287:
		goto J
	case 288:
		goto K
	case 289:
		goto L
	case 290:
		goto M
	case 291:
		goto N
	case 292:
		goto O
	case 293:
		goto P
	case 294:
		goto Q
	case 295:
		goto R
	case 297:
		goto S
	case 298:
		goto T
	case 299:
		goto U
	case 300:
		goto V
	case 301:
		goto W
	case 302:
		goto X
	case 303:
		goto Y
	case 373:
		goto Z
	case 381:
		goto aa
	case 382:
		goto ab
	case 387:
		goto ac
	case 388:
		goto ad
	case 389:
		goto ae
	case 390:
		goto af
	case 391:
		goto ag
	case 392:
		goto ah
	case 397:
		goto ai
	case 398:
		goto aj
	case 401:
		goto ak
	case 402:
		a = 16836772
		goto al
	}
	a = 16857817
al:
	return a
a:
	return 0
b:
	return 16798649
c:
	return 16823951
d:
	return 16843919
e:
	return 16843814
r:
	return 16870821
f:
	return 16777279
g:
	return 16778085
h:
	return 16825254
i:
	return 16830074
j:
	return 16902986
k:
	return 16861288
l:
	return 16861319
m:
	return 16902930
n:
	return 16902962
o:
	return 16777510
p:
	return 16843894
q:
	return 16795563
s:
	return 16922436
t:
	return 16851710
u:
	return 16815909
v:
	return 16838434
w:
	return 16870904
x:
	return 16856311
y:
	return 16796612
z:
	return 16856092
A:
	return 16856060
B:
	return 16815894
C:
	return 16821295
D:
	return 16777244
E:
	return 16863820
F:
	return 16849849
G:
	return 16821857
H:
	return 16817576
I:
	return 16799956
J:
	return 16799928
K:
	return 16809213
L:
	return 16865677
M:
	return 16870596
N:
	return 16796435
O:
	return 16856771
P:
	return 16856806
Q:
	return 16781400
R:
	return 16781428
S:
	return 16829383
T:
	return 16876832
U:
	return 16850181
V:
	return 16796475
W:
	return 16796418
X:
	return 16791897
Y:
	return 16862174
Z:
	return 16787116
aa:
	return 16839780
ab:
	return 16791413
ac:
	return 16812174
ad:
	return 16812151
ae:
	return 16921348
af:
	return 16921374
ag:
	return 16921309
ah:
	return 16921281
ai:
	return 16921327
aj:
	return 16778224
ak:
	return 16823477
}
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn4948(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bi, bj, bk, bl, bm, ak, bn, bo, e, al, bp, bq, br, bs, bt int32
	var bu, bv, am, bw, bx, an, ao, d, by, ap, D, i, E, j, aq, ar int32
	var as, F, G, at, H, k, I, bz, au, J, av, aw, ax, l, n, K int32
	var ay, az, aA, aB, aC, aD, L, o, N, p, aE, aF, aG, O, P, aH int32
	var Q, q, R, bA, aI, S, aJ, aK, aL, r, s, T, aM, aN, aO, aP int32
	var aQ, aR, U, t, V, u, aS, aT, aU, W, X, aV, Y, v, Z, bB int32
	var aW, aa, aX, aY, aZ, w, x, ab, a0, a1, a2, a3, a4, a5, bC, a6 int32
	var y, bD, bE, bF, bG, bH, f, bI, bJ, bK, bL, bM, z, g, a7, a8 int32
	var a9, bN, bO, bP, bQ, bR, bS, bT, ac, bU, bV, ba, bW, bX, c, ad int32
	var bY, bZ, b0, A, ae, b1, bb, bc, b2, b3, af, b4, b5, b6, ag, ah int32
	var ai, b7, aj, b8, b9, ca, bd, be, bf, bg, cb, cc, cd, ce, cf, cg int32
	var h, ch, ci, cj, ck, B, cl, cm, cn, co, cp, cq, cr, bh, cs, ct int32
	var cu int32
	_ = b8
	C = 0
	bi = m.G1
	if bi == 2 {
		goto n
	}
	e = l2
	al = C
o:
	bp = m.G1
	if bp == 2 {
		goto p
	}
	am = C
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	ao = C
	d = al
s:
	by = m.G1
	if by == 0 {
		goto t
	}
u:
	bC = m.G1
	a6 = 0
	if base.B2i32(bC == a6)|base.B2i32(am == a6) != 0 {
		goto v
	}
w:
	B = e
b:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e = bn
	al = bo
	goto o
y:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = e
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = d
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	m.StepsLeft = b
	return 0
p:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	am = bv
	goto q
r:
	bx = m.G0
	an = bx - 16
	m.G0 = an
	ao = base.B2i32(14 < l1)
	d = an
	goto s
t:
	if ao != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	ap = 101
	D = 16789601
	i = l0
	E = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if uint32(j-91) < 4294967270 {
		goto A
	}
	aq = j | 32
B:
	if base.I32_extend8_s(ap) == aq {
		goto C
	}
	J = j
	av = D
	aw = i
	ax = E
D:
	if base.B2i32(J != 95)&base.B2i32(J&255 != 45) != 0 {
		goto d
	}
	l = av
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l + 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 4294967269 < uint32(K&-33-91) {
		l = n
		goto e
	}
	if 4294967285 < uint32(K-58) {
		l = n
		goto e
	}
	ay = K & 255
	if base.B2i32(ay != 95)&base.B2i32(ay != 45) != 0 {
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 0 {
		goto f
	}
	aA = 1
	aB = ax - aA
	if aB != 0 {
		ap = az
		D = n
		i = aw + aA
		E = aB
		goto z
	}
f:
	if l3 != 0 {
		goto E
	}
	aC = 0
F:
	B = e&-3 | aC
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l3 != 0 {
		goto G
	}
	a5 = 16783845
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	goto u
d:
	if 7 < l1 {
		goto c
	}
	aD = 99
	L = 16787803
	o = l0
	N = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if uint32(p-91) < 4294967270 {
		goto J
	}
	aE = p | 32
K:
	if base.I32_extend8_s(aD) == aE {
		goto L
	}
	S = p
	aJ = L
	aK = o
	aL = N
M:
	if base.B2i32(S != 95)&base.B2i32(S&255 != 45) != 0 {
		goto c
	}
	r = aJ
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + 1
	T = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if 4294967269 < uint32(T&-33-91) {
		r = s
		goto g
	}
	if 4294967285 < uint32(T-58) {
		r = s
		goto g
	}
	aM = T & 255
	if base.B2i32(aM != 95)&base.B2i32(aM != 45) != 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aN == 0 {
		goto h
	}
	aO = 1
	aP = aL - aO
	if aP != 0 {
		aD = aN
		L = s
		o = aK + aO
		N = aP
		goto I
	}
h:
	if l3 != 0 {
		goto N
	}
	aQ = 0
O:
	B = e&-5 | aQ
	goto b
A:
	aq = j
	goto B
C:
	ar = D
	as = i
	F = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 1 {
		goto f
	}
	G = 1
	at = F - G
	H = as + G
	k = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	I = ar + G
	bz = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if uint32(k-91) < 4294967270 {
		goto Q
	}
	au = k | 32
R:
	if bz == au {
		ar = I
		as = H
		F = at
		goto P
	}
	J = k
	av = I
	aw = H
	ax = at
	goto D
Q:
	au = k
	goto R
E:
	aC = 2
	goto F
c:
	if 8 < l1 {
		goto a
	}
	aR = 111
	U = 16842225
	t = l0
	V = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if uint32(u-91) < 4294967270 {
		goto T
	}
	aS = u | 32
U:
	if base.I32_extend8_s(aR) == aS {
		goto V
	}
	aa = u
	aX = U
	aY = t
	aZ = V
W:
	if base.B2i32(aa != 95)&base.B2i32(aa&255 != 45) != 0 {
		goto a
	}
	w = aX
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	ab = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if 4294967269 < uint32(ab&-33-91) {
		w = x
		goto i
	}
	if 4294967285 < uint32(ab-58) {
		w = x
		goto i
	}
	a0 = ab & 255
	if base.B2i32(a0 != 95)&base.B2i32(a0 != 45) != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 0 {
		goto j
	}
	a2 = 1
	a3 = aZ - a2
	if a3 != 0 {
		aR = a1
		U = x
		t = aY + a2
		V = a3
		goto S
	}
j:
	if l3 != 0 {
		goto X
	}
	a4 = 0
Y:
	B = e&-9 | a4
	goto b
J:
	aE = p
	goto K
L:
	aF = L
	aG = o
	O = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 1 {
		goto h
	}
	P = 1
	aH = O - P
	Q = aG + P
	q = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	R = aF + P
	bA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if uint32(q-91) < 4294967270 {
		goto aa
	}
	aI = q | 32
ab:
	if bA == aI {
		aF = R
		aG = Q
		O = aH
		goto Z
	}
	S = q
	aJ = R
	aK = Q
	aL = aH
	goto M
aa:
	aI = q
	goto ab
N:
	aQ = 4
	goto O
T:
	aS = u
	goto U
V:
	aT = U
	aU = t
	W = V
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 1 {
		goto j
	}
	X = 1
	aV = W - X
	Y = aU + X
	v = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	Z = aT + X
	bB = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if uint32(v-91) < 4294967270 {
		goto ad
	}
	aW = v | 32
ae:
	if bB == aW {
		aT = Z
		aU = Y
		W = aV
		goto ac
	}
	aa = v
	aX = Z
	aY = Y
	aZ = aV
	goto W
ad:
	aW = v
	goto ae
X:
	a4 = 8
	goto Y
G:
	a5 = 17933637
	goto H
v:
	y = 0
	bD = m.G1
	if bD == 2 {
		goto af
	}
	z = 16928196
	g = d
	a7 = y
	a8 = y
	a9 = y
ag:
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	ac = y
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
	c = a7
	ad = a8
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	A = ad
	ae = a9
am:
	b1 = m.G1
	bb = 0
	if base.B2i32(b1 == bb)|base.B2i32(ac == bb) != 0 {
		goto an
	}
	af = g
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	ag = z
	ah = af
	ai = A
aq:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(ac == 1) != 0 {
		goto ar
	}
k:
	ca = m.G1
	if ca == 0 {
		goto as
	}
l:
	ck = m.G1
	if ck == 1 {
		goto y
	}
	goto w
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = bI
	g = bM
	a7 = bJ
	a8 = bK
	a9 = bL
	goto ag
m:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = bg
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	goto l
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ac = bT
	goto ai
aj:
	bV = m.G0
	ba = bV - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	bW = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	c = ba
	ad = base.B2i32(bX == 2)
	goto ak
al:
	if ad != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	m.StepsLeft = b - 1
	bZ = Fn6351(m, c+8)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = bZ
	ae = b0
	goto am
an:
	bc = 0
	m.StepsLeft = b - 1
	b2 = Fn2318(m, bc, A, ae, z, g)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		bd = z
		be = g
		bf = A
		bg = bc
		goto m
	}
	af = b2
	goto ao
ap:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = b5
	ah = b6
	ai = c + 12
	goto aq
ar:
	aj = 1
	m.StepsLeft = b - 1
	b8 = Fn6250(m, ag, ah, aj, ai)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aj {
		bd = ag
		be = ah
		bf = ai
		bg = aj
		goto m
	}
	goto k
as:
	m.G0 = c + 16
	goto l
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
}
func Fn5072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bZ, b0, b1, b2, b3, s, b4, b5, b6, b7, b8, b9, aM, ah, ai int32
	var aN, aO, aP, ca, cb, cc, cd, ce, cf, cg, aQ, ch, ci, aR, aS, e int32
	var aj, z, aT, aU, aV, cj, ck, aW, c, f, aX, cl, A, aY, aZ, B int32
	var cm, C, a0, a1, D, cn, a2, E, a3, a4, F, co, a5, g, h, p int32
	var cp, N, ak, cq, a6, a7, a8, a9, al, am, O, t, u, P, ba, cr int32
	var bb, bc, an, bd, d, be, q, bf, cs, G, bg, bh, H, ct, I, bi int32
	var bj, J, cu, bk, K, bl, bm, L, cv, bn, i, j, r, cw, Q, ao int32
	var cx, bo, bp, bq, br, ap, aq, R, v, w, S, bs, cy, bt, bu, ar int32
	var n, as, cz, at, bv, T, au, U, bw, bx, by, av, aw, bz, ax, V int32
	var ay, cA, bA, bB, az, bC, bD, W, X, aA, bE, bF, bG, bH, aB, bI int32
	var Y, aC, Z, bJ, bK, bL, aD, aE, bM, aF, aa, aG, cB, bN, bO, aH int32
	var bP, bQ, ab, ac, aI, bR, bS, bT, bU, k, l, o, aJ, ad, ae, af int32
	var ag, cC, bV, cD, cE, aK, cF, bW, aL, cG, cH, cI, cJ, cK, cL, cM int32
	var x, cN, cO, cP, bX, bY int32
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto s
	}
	aM = l0
	ah = l1
	ai = l2
	aN = y
	aO = y
	aP = y
t:
	ca = m.G1
	if ca == 2 {
		goto u
	}
	aQ = y
v:
	ch = m.G1
	ci = m.G1
	if ci != 0 {
		goto w
	}
	aR = base.B2i32(ah <= 0)
x:
	if aR != 0 {
		goto y
	}
	aS = 1
z:
	if aS == 0 {
		aL = ai
		goto h
	}
	e = aM
	aj = ah
	z = ai
	aT = aN
	aU = aO
	aV = aP
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto B
	}
	aJ = e
	ad = aj
	ae = aT
	af = aU
	ag = aV
C:
	cC = m.G1
	bV = 0
	if base.B2i32(cC == bV)|base.B2i32(aQ == bV) != 0 {
		goto D
	}
	aK = z
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
G:
	aL = aK
h:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aM = b4
	ah = b9
	ai = b5
	aN = b6
	aO = b7
	aP = b8
	goto t
I:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ag
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 24
	m.StepsLeft = b
	return 0
u:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aQ = cg
	goto v
w:
	aR = y
	goto x
y:
	aS = ch
	goto z
B:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ck != 43 {
		aL = z
		goto h
	}
	aW = 1
	c = e + aW
	f = aj - aW
	if f != 0 {
		goto J
	}
	d = 0
K:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch be - 43 {
	case 0, 2:
		goto L
	default:
	}
	q = 1
	if d <= 0 {
		goto M
	}
	bf = 0
	if c&3 == bf {
		goto i
	}
	if d == 0 {
		goto i
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cs == 45 {
		goto N
	}
	G = d - 1
	bg = 0
	bh = base.B2i32(G != bg)
	H = e + 2
	if H&3 == bg {
		i = H
		j = G
		r = bh
		goto b
	}
	if G == 0 {
		i = H
		j = G
		r = bh
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ct == 45 {
		v = H
		w = G
		goto d
	}
	I = d - 2
	bi = 0
	bj = base.B2i32(I != bi)
	bY = 3
	J = e + bY
	if J&bY == bi {
		i = J
		j = I
		r = bj
		goto b
	}
	if I == 0 {
		i = J
		j = I
		r = bj
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cu == 45 {
		v = J
		w = I
		goto d
	}
	bk = 3
	K = d - bk
	bl = 0
	bm = base.B2i32(K != bl)
	L = e + 4
	if L&bk == bl {
		i = L
		j = K
		r = bm
		goto b
	}
	if K == 0 {
		i = L
		j = K
		r = bm
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cv == 45 {
		v = L
		w = K
		goto d
	}
	bn = d - 4
	i = e + 5
	j = bn
	r = base.B2i32(bn != 0)
b:
	if r == 0 {
		goto j
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cw == 45 {
		aq = i
		R = j
		goto k
	}
	if uint32(j) < 4 {
		aq = i
		R = j
		goto k
	}
	Q = i
	ao = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = cx ^ 757935405
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = Q
		w = ao
		goto d
	}
	bq = 4
	br = Q + bq
	ap = ao - bq
	if 3 < uint32(ap) {
		Q = br
		ao = ap
		goto O
	}
	aq = br
	R = ap
k:
	if R == 0 {
		goto j
	}
	v = aq
	w = R
d:
	S = v
	bs = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 45 == cy {
		goto Q
	}
	bt = 1
	bu = bs - bt
	if bu != 0 {
		S = S + bt
		bs = bu
		goto P
	}
j:
	ar = 0
R:
	if ar != 0 {
		goto S
	}
	n = d
T:
	as = n + c
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cz != 45 {
		goto U
	}
	if 4 < n {
		goto f
	}
	if n == 0 {
		goto V
	}
	at = 16835376
	bv = 119
	T = c
	au = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if uint32(U-91) < 4294967270 {
		goto X
	}
	bw = U | 32
Y:
	if base.I32_extend8_s(bv) == bw {
		goto Z
	}
	bB = at
	az = U
	bC = T
	bD = au
aa:
	if base.B2i32(az != 95)&base.B2i32(az&255 != 45) != 0 {
		goto f
	}
	W = bB
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + 1
	aA = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 4294967269 < uint32(aA&-33-91) {
		W = X
		goto l
	}
	if 4294967285 < uint32(aA-58) {
		W = X
		goto l
	}
	bE = aA & 255
	if base.B2i32(bE != 95)&base.B2i32(bE != 45) != 0 {
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bF == 0 {
		goto m
	}
	bG = 1
	bH = bD - bG
	if bH != 0 {
		at = X
		bv = bF
		T = bC + bG
		au = bH
		goto W
	}
m:
	k = d - n
	l = as
	o = q
a:
	aJ = k + l
	ad = k
	ae = l
	af = f
	ag = o
	goto C
J:
	aX = 0
	if c&3 == aX {
		goto n
	}
	if f == 0 {
		goto n
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl == 43 {
		goto ab
	}
	A = f - 1
	aY = 0
	aZ = base.B2i32(A != aY)
	B = e + 2
	if B&3 == aY {
		g = B
		h = A
		p = aZ
		goto c
	}
	if A == 0 {
		g = B
		h = A
		p = aZ
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cm == 43 {
		t = B
		u = A
		goto e
	}
	C = f - 2
	a0 = 0
	a1 = base.B2i32(C != a0)
	bX = 3
	D = e + bX
	if D&bX == a0 {
		g = D
		h = C
		p = a1
		goto c
	}
	if C == 0 {
		g = D
		h = C
		p = a1
		goto c
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cn == 43 {
		t = D
		u = C
		goto e
	}
	a2 = 3
	E = f - a2
	a3 = 0
	a4 = base.B2i32(E != a3)
	F = e + 4
	if F&a2 == a3 {
		g = F
		h = E
		p = a4
		goto c
	}
	if E == 0 {
		g = F
		h = E
		p = a4
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if co == 43 {
		t = F
		u = E
		goto e
	}
	a5 = f - 4
	g = e + 5
	h = a5
	p = base.B2i32(a5 != 0)
c:
	if p == 0 {
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cp == 43 {
		am = g
		O = h
		goto p
	}
	if uint32(h) < 4 {
		am = g
		O = h
		goto p
	}
	N = g
	ak = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = cq ^ 724249387
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		t = N
		u = ak
		goto e
	}
	a8 = 4
	a9 = N + a8
	al = ak - a8
	if 3 < uint32(al) {
		N = a9
		ak = al
		goto ac
	}
	am = a9
	O = al
p:
	if O == 0 {
		goto o
	}
	t = am
	u = O
e:
	P = t
	ba = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 43 == cr {
		goto ae
	}
	bb = 1
	bc = ba - bb
	if bc != 0 {
		P = P + bb
		ba = bc
		goto ad
	}
o:
	an = 0
af:
	if an != 0 {
		goto ag
	}
	bd = f
ah:
	d = bd
	goto K
n:
	g = c
	h = f
	p = base.B2i32(f != aX)
	goto c
ab:
	t = c
	u = f
	goto e
ae:
	an = P
	goto af
ag:
	bd = an - c
	goto ah
L:
	k = d - 1
	l = e + 2
	o = base.B2i32(be == 43)
	goto a
M:
	k = d
	l = c
	o = q
	goto a
i:
	i = c
	j = d
	r = base.B2i32(d != bf)
	goto b
N:
	v = c
	w = d
	goto d
Q:
	ar = S
	goto R
S:
	n = ar - c
	goto T
U:
	k = d
	l = c
	o = q
	goto a
f:
	if 7 < n {
		goto ai
	}
	if n == 0 {
		goto aj
	}
	aB = 16783777
	bI = 119
	Y = c
	aC = n
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if uint32(Z-91) < 4294967270 {
		goto al
	}
	bJ = Z | 32
am:
	if base.I32_extend8_s(bI) == bJ {
		goto an
	}
	bO = aB
	aH = Z
	bP = Y
	bQ = aC
ao:
	if aH == 95 {
		goto q
	}
	if aH&255 == 45 {
		goto q
	}
	k = d
	l = c
	o = q
	goto a
V:
	k = d
	l = c
	o = q
	goto a
X:
	bw = U
	goto Y
Z:
	bx = at
	by = T
	av = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av == 1 {
		goto m
	}
	aw = 1
	bz = av - aw
	ax = by + aw
	V = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	ay = bx + aw
	cA = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if uint32(V-91) < 4294967270 {
		goto aq
	}
	bA = V | 32
ar:
	if cA == bA {
		bx = ay
		by = ax
		av = bz
		goto ap
	}
	bB = ay
	az = V
	bC = ax
	bD = bz
	goto aa
aq:
	bA = V
	goto ar
ai:
	k = d
	l = c
	o = q
	goto a
aj:
	k = d
	l = c
	o = q
	goto a
as:
	k = d - n
	l = as
	o = 0
	goto a
g:
	goto as
al:
	bJ = Z
	goto am
an:
	bK = aB
	bL = Y
	aD = aC
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == 1 {
		goto g
	}
	aE = 1
	bM = aD - aE
	aF = bL + aE
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	aG = bK + aE
	cB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if uint32(aa-91) < 4294967270 {
		goto au
	}
	bN = aa | 32
av:
	if cB == bN {
		bK = aG
		bL = aF
		aD = bM
		goto at
	}
	bO = aG
	aH = aa
	bP = aF
	bQ = bM
	goto ao
au:
	bN = aa
	goto av
q:
	ab = bO
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 4294967269 < uint32(aI&-33-91) {
		ab = ac
		goto r
	}
	if 4294967285 < uint32(aI-58) {
		ab = ac
		goto r
	}
	bR = aI & 255
	if bR == 95 {
		goto aw
	}
	if bR != 45 {
		k = d
		l = c
		o = q
		goto a
	}
aw:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bS == 0 {
		goto g
	}
	bT = 1
	bU = bQ - bT
	if bU != 0 {
		aB = ac
		bI = bS
		Y = bP + bT
		aC = bU
		goto ak
	}
	goto g
D:
	m.StepsLeft = b - 1
	cD = Fn5071(m, ae, ad, z, ag)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto I
	}
	aK = cD
	goto E
F:
	bW = af - ad
	if 0 < bW {
		e = aJ
		aj = bW
		z = aK
		aT = ae
		aU = af
		aV = ag
		goto A
	}
	goto G
H:
	m.StepsLeft = b
	return aL
}
func Fn5318(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aZ, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, a9, ba, bb, e int32
	var b, al, am, an, A, B, n, bc, bd, be, bf, bg, bh, bi, k, bj int32
	var bk, W, ao, C, D, d, bl, ap, aq, E, X, bm, ar, Y, bn, as int32
	var bo, bp, F, bq, at, Z, au, br, bs, aa, bt, bu, bv, av, G, H int32
	var I, bw, bx, aw, by, ab, bz, bA, ax, ay, f, o, az, bB, aA, J int32
	var K, bC, l, bD, aB, aC, aD, aE, bE, aF, bF, L, N, ac, ad, bG int32
	var aG, bH, bI, aH, bJ, y, ae, z, af, bK, ag, aI, aJ, aK, bL, aL int32
	var bM, O, P, ah, ai, bN, aM, bO, bP, aN, bQ, aO, aP, aQ, aR, h int32
	var p, q, Q, R, bR, aS, bS, aT, aU, aV, bT, S, T, U, V, bU int32
	var aW, bV, bW, bX, aX, aj, bY, ak, bZ, b0, b1, b2, b3, aY, b4, b5 int32
	var r, s, t, u, v, w, x, b6, b7, b8, b9, ca, cb, i, cc, cd int32
	var ce int32
	_ = b0
	j = 0
	aZ = m.G1
	if aZ == 2 {
		goto e
	}
	e = l0
	b = l1
	al = j
	am = j
	an = j
	A = j
	B = j
	n = j
f:
	bc = m.G1
	if bc == 2 {
		goto g
	}
	k = j
h:
	bj = m.G1
	if bj == 0 {
		goto i
	}
	C = al
	D = am
	d = an
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	E = C
	X = D
l:
	bm = m.G1
	if E != 0 {
		goto m
	}
	ar = 1
n:
	Y = 0
	bn = m.G1
	if base.B2i32(bn == Y)|base.B2i32(k == Y) != 0 {
		goto o
	}
	as = Y
p:
	if as != 0 {
		goto q
	}
	F = X
r:
	bq = m.G1
	if bq == 0 {
		goto s
	}
	G = E
	H = F
	I = A
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	ab = G
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	ay = H
x:
	f = ab
	o = ay
	az = I
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	J = az
	K = B
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	l = K
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
	L = b
	N = f
	ac = o
	ad = J
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	aH = L
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	y = aH
	ae = N
	z = ac
	af = ad
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	O = y
	P = ae
	ah = z
	ai = af
K:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	aN = O
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	h = aN
	p = P
	q = ah
	Q = ai
	R = l
b:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	S = q
	T = Q
	U = R
	V = n
P:
	bU = m.G1
	aW = 0
	if V&base.B2i32(bU == aW) == aW {
		goto Q
	}
	aj = S
R:
	bY = m.G1
	if bY != 0 {
		goto S
	}
	ak = d + 8
T:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
c:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = a4
	b = bb
	al = a5
	am = a6
	an = a7
	A = a8
	B = a9
	n = ba
	goto f
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = x
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = c
	return 0
g:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	k = bi
	goto h
i:
	bk = m.G0
	W = bk - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = b
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	C = ao & 3145728
	D = ao
	d = W
	goto j
k:
	if C != 0 {
		f = C
		o = D
		az = A
		goto y
	}
	ap = 127
	aq = int32(uint32(D)>>22) & ap
	E = base.B2i32(aq != ap)
	X = aq
	goto l
m:
	ar = bm
	goto n
o:
	as = ar
	goto p
q:
	m.StepsLeft = c - 1
	bo = Fn1944(m, b)
	a = m.M
	c = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		r = b
		s = E
		t = X
		u = A
		v = B
		w = n
		x = 0
		goto a
	}
	F = bo
	goto r
s:
	at = b + 12
	Z = 0
	if F < Z {
		aa = Z
		goto d
	}
	au = F & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[43]))
	if br <= au {
		aa = Z
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(au*12)+uint32(_consts[45])))
	aa = bs
d:
	bt = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bu&32 != 0 {
		goto Y
	}
	av = at
Z:
	G = av
	H = aa
	I = bt
	goto t
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	av = bv
	goto Z
u:
	m.StepsLeft = c - 1
	bx = Fn5230(m, G, I, H)
	a = m.M
	c = m.StepsLeft
	aw = 1
	by = m.G1
	if by == aw {
		r = b
		s = G
		t = H
		u = I
		v = B
		w = n
		x = aw
		goto a
	}
	ab = bx
	goto v
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = ab | bA&-3145729
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = ax
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aA
	K = base.B2i32(12582911 < uint32(aA&532676608))
	goto A
B:
	if K != 0 {
		h = b
		p = f
		q = o
		Q = J
		R = K
		goto b
	}
	l = base.B2i32(f == 2097152)
	goto C
D:
	if l != 0 {
		y = b
		ae = f
		z = o
		af = J
		goto I
	}
	aB = base.B2i32(f != 1048576)
	if f != 1048576 {
		h = b
		p = f
		q = o
		Q = aB
		R = l
		goto b
	}
	aC = b + 12
	aD = 0
	aE = base.B2i32(o&8192 == aD)
	if aE == aD {
		goto aa
	}
	aF = aC
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	L = bF
	N = aF
	ac = aE
	ad = aB
	goto E
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	aF = bE
	goto ab
F:
	aG = 1
	m.StepsLeft = c - 1
	bH = Fn5256(m, e, N, L, aG)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == aG {
		r = L
		s = N
		t = ac
		u = ad
		v = l
		w = n
		x = 2
		goto a
	}
	aH = bH
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	goto c
J:
	ag = (z ^ af) & 532676608
	if ag != 0 {
		h = y
		p = ae
		q = z
		Q = ag
		R = l
		goto b
	}
	aI = y + 12
	aJ = 0
	aK = base.B2i32(z&8192 == aJ)
	if aK == aJ {
		goto ac
	}
	aL = aI
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(y+8)))
	O = bM
	P = aL
	ah = aK
	ai = ag
	goto K
ac:
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	aL = bL
	goto ad
L:
	aM = 1
	m.StepsLeft = c - 1
	bO = Fn5256(m, e, P, O, aM)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == aM {
		r = O
		s = P
		t = ah
		u = ai
		v = l
		w = n
		x = 3
		goto a
	}
	aN = bO
	goto M
N:
	aO = 2097152
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = aP & 3145728
	if aQ != aO {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	goto c
ae:
	if aQ == 1048576 {
		goto ag
	}
	aR = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = aP&-3145729 | aR
	goto af
ag:
	aR = aO
	goto ah
O:
	aS = h + 12
	if q&8192 != 0 {
		goto ai
	}
	aT = aS
aj:
	aU = 127
	aV = int32(uint32(q)>>22) & aU
	bT = *(*int32)(unsafe.Add(a, uint32(h+8)))
	S = aV
	T = aT
	U = bT
	V = base.B2i32(aV != aU)
	goto P
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = bS
	goto aj
Q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 4) != 0 {
		goto ak
	}
	aX = S
al:
	aj = aX
	goto R
ak:
	m.StepsLeft = c - 1
	bW = Fn1944(m, h)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = h
		s = p
		t = S
		u = T
		v = U
		w = V
		x = 4
		goto a
	}
	aX = bW
	goto al
S:
	ak = h
	goto T
U:
	m.StepsLeft = c - 1
	b0 = Fn5316(m, e, T, U, aj, p, ak)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = ak
		s = p
		t = aj
		u = T
		v = U
		w = V
		x = 5
		goto a
	}
	goto V
W:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b3 | b4&-3145729
	goto c
X:
	m.G0 = d + 16
	m.StepsLeft = c
	return e
}
func Fn5503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bj, bk, bl, bm, bn, o, bo, bp, bq, br, bs, bt, bu, bv, g int32
	var p, as, G, H, I, at, J, bw, bx, by, bz, bA, bB, bC, c, bD int32
	var au, av, aa, q, bE, aw, bF, bG, ab, bH, K, bI, ax, bJ, v, A int32
	var ay, az, w, aA, bK, bL, bM, aB, bN, aC, B, x, bO, aD, bP, bQ int32
	var aE, bR, ac, bS, L, bT, bU, bV, aF, aG, bW, N, aH, aI, aJ, aK int32
	var bX, aL, aM, aN, ad, ae, bY, aO, d, O, P, bZ, aP, C, aQ, D int32
	var aR, aS, aT, Q, b0, aU, b1, b2, af, b3, b4, aV, t, aW, R, b5 int32
	var aX, b6, ag, b7, aY, aZ, e, S, T, U, b8, a0, b9, ca, cb, a1 int32
	var V, cc, ah, a2, cd, ce, ai, aj, y, cf, a3, a4, u, ak, cg, W int32
	var ch, ci, cj, z, a5, ck, X, cl, cm, al, cn, co, cp, cq, cr, am int32
	var cs, ct, cu, Y, a6, a7, cv, cw, cx, cy, cz, cA, cB, an, cC, cD int32
	var cE, Z, ao, cF, a8, cG, cH, f, cI, cJ, cK, a9, cL, cM, ba, cN int32
	var bb, bc, bd, cO, cP, cQ, cR, cS, cT, ap, cU, cV, cW, be, cX, bf int32
	var E, cY, cZ, F, bg, c0, c1, c2, bh, c3, aq, c4, c5, c6, c7, c8 int32
	var ar, c9, da, db, bi, h, i, j, k, l, n, dc, dd, de, df, dg int32
	var dh, r, di, dj, dk int32
	_ = c5
	s = 0
	bj = m.G1
	if bj == 2 {
		goto i
	}
	g = l0
	p = l1
	as = s
	G = s
	H = s
	I = s
	at = s
	J = s
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	c = s
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	aa = as
	q = at
n:
	bE = m.G1
	aw = 0
	if base.B2i32(bE == aw)|base.B2i32(c == aw) != 0 {
		goto o
	}
	ab = aa
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	K = base.B2i32(ab == 0)
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	v = K
	A = H
	ay = I
t:
	az = G
	w = ay
	aA = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto v
	}
	B = az
	x = aA
w:
	bO = m.G1
	if x != 0 {
		goto x
	}
	aD = 1
y:
	if aD != 0 {
		goto z
	}
	L = B
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 2) != 0 {
		goto B
	}
	aF = L
C:
	aG = aF
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	aJ = aG
	aK = w
F:
	bX = m.G1
	if bX == 0 {
		goto c
	}
	aL = v
	aM = aJ
	aN = A
	ad = aK
	ae = x
G:
	bY = m.G1
	if bY == 0 {
		goto H
	}
	d = aL
	O = aM
	P = aN
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	Q = O
K:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(c == 3) != 0 {
		goto L
	}
	af = d
M:
	b3 = m.G1
	if b3 == 0 {
		goto N
	}
	aV = P
O:
	t = af
	aW = Q
	R = aV
P:
	b5 = m.G1
	if b5 == 0 {
		goto Q
	}
	e = aW
	S = R
	T = ad
	U = ae
R:
	b8 = m.G1
	if U != 0 {
		goto S
	}
	a0 = 1
T:
	if a0 != 0 {
		goto U
	}
	V = S
V:
	cc = m.G1
	if cc == 0 {
		goto W
	}
	aj = t
	y = V
X:
	cf = m.G1
	if aj != 0 {
		goto Y
	}
	a3 = 1
Z:
	if a3 != 0 {
		goto aa
	}
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
c:
	db = m.G1
	if db == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	br = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = bo
	p = bv
	as = bp
	G = bq
	H = br
	I = bs
	at = bt
	J = bu
	goto j
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = n
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 32
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	c = bC
	goto l
m:
	au = m.G0
	av = au - 16
	m.G0 = av
	aa = au
	q = av
	goto n
o:
	m.StepsLeft = b - 1
	bF = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		h = aa
		i = G
		j = H
		k = I
		l = J
		n = 0
		goto a
	}
	ab = bF
	goto p
q:
	K = ab
	goto r
s:
	if K != 0 {
		aL = K
		aM = G
		aN = H
		ad = I
		ae = J
		goto G
	}
	ax = g + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bJ <= 0 {
		goto c
	}
	v = g + 12
	A = ax
	ay = 0
	goto t
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bL&32 != 0 {
		goto ae
	}
	aB = v
af:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aB+w))))
	aC = 1
	B = bN<<(uint(aC)%32) | aC
	x = base.B2i32(p == 0)
	goto w
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	aB = bM
	goto af
x:
	aD = bO
	goto y
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(c == 1) != 0 {
		goto ag
	}
	ac = B
ah:
	bS = m.G1
	if bS == 0 {
		aG = ac
		goto D
	}
	L = ac
	goto A
ag:
	m.StepsLeft = b - 1
	bQ = Fn1400(m, p, B)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bR = m.G1
	if bR == aE {
		h = v
		i = B
		j = A
		k = w
		l = x
		n = aE
		goto a
	}
	ac = bQ
	goto ah
B:
	m.StepsLeft = b - 1
	bU = Fn6302(m, L)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = v
		i = L
		j = A
		k = w
		l = x
		n = 2
		goto a
	}
	aF = bU
	goto C
E:
	N = w + 1
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	aI = base.B2i32(N < aH)
	if N < aH {
		az = aI
		w = N
		aA = x
		goto u
	}
	aJ = aI
	aK = N
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	d = g
	O = base.B2i32(aO&51200 == 2048)
	P = aO
	goto I
J:
	if O != 0 {
		t = d
		aW = O
		R = P
		goto P
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	C = d + 4
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aQ != 0 {
		goto ai
	}
aj:
	aT = 0
ak:
	Q = aT
	goto K
d:
	switch d {
	case 0:
		C = 18598476
		goto b
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	aP = 18599684
ao:
	C = aP
	goto b
am:
	C = 18598472
	goto b
al:
	C = 18598468
	goto b
an:
	aP = 18598396
	goto ao
ai:
	D = aQ
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(D&3 == 0)&base.B2i32(aR&8223 == 8194) != 0 {
		goto aq
	}
	if aR&31 != 28 {
		aT = D
		goto ak
	}
aq:
	aS = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aS != 0 {
		D = aS
		goto ap
	}
	goto aj
L:
	aU = 1
	m.StepsLeft = b - 1
	b1 = Fn5223(m, Q, d, aU)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aU {
		h = d
		i = Q
		j = P
		k = ad
		l = ae
		n = 3
		goto a
	}
	af = b1
	goto M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	aV = b4
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	aX = t + 12
	if R&8192 != 0 {
		goto ar
	}
	ag = aX
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aY = 127
	aZ = int32(uint32(R)>>22) & aY
	e = ag + b7
	S = aZ
	T = ag
	U = base.B2i32(aZ != aY)
	goto R
ar:
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	ag = b6
	goto as
S:
	a0 = b8
	goto T
U:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(c == 4) != 0 {
		goto at
	}
	a1 = S
au:
	V = a1
	goto V
at:
	m.StepsLeft = b - 1
	ca = Fn1944(m, t)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		h = t
		i = e
		j = S
		k = T
		l = U
		n = 4
		goto a
	}
	a1 = ca
	goto au
W:
	ah = 0
	if V < ah {
		ai = ah
		goto e
	}
	a2 = V & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[43]))
	if cd <= a2 {
		ai = ah
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a2*12)+uint32(_consts[45])))
	ai = ce
e:
	aj = base.B2i32(uint32(e) <= uint32(T))
	y = ai
	goto X
Y:
	a3 = cf
	goto Z
aa:
	a4 = aj
	u = T
	ak = U
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg != 0 {
		goto aw
	}
	W = q + 8
ax:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 5) != 0 {
		goto ay
	}
	z = W
az:
	a5 = 1
	ck = m.G1
	if ck != 0 {
		goto aA
	}
	X = base.B2i32(1073741823 < uint32(z))
aB:
	cl = m.G1
	if X|cl == 0 {
		E = z<<(uint(a5)%32) | a5
		goto aC
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(c == 6) != 0 {
		goto aD
	}
	bf = z
aE:
	E = bf
aC:
	cY = m.G1
	cZ = m.G1
	if cZ != 0 {
		goto aF
	}
	F = base.B2i32(p == 0)
aG:
	if F != 0 {
		goto aH
	}
	bg = 1
aI:
	if bg != 0 {
		goto aJ
	}
	aq = E
aK:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 8) != 0 {
		goto aL
	}
f:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
aN:
	goto ab
aw:
	W = a4
	goto ax
ay:
	m.StepsLeft = b - 1
	ci = Fn1984(m, u, e, W, y)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = W
		i = e
		j = y
		k = u
		l = ak
		n = 5
		goto a
	}
	z = ci
	goto az
aA:
	X = ak
	goto aB
aD:
	al = 0
	cn = m.G1
	if cn == 2 {
		goto aO
	}
	Y = z
	a6 = al
	a7 = al
aP:
	cv = m.G1
	if cv == 2 {
		goto aQ
	}
	an = al
aR:
	cC = m.G1
	if cC == 0 {
		goto aS
	}
	Z = a6
	ao = a7
aT:
	cF = m.G1
	a8 = 0
	if base.B2i32(cF == a8)|base.B2i32(an == a8) != 0 {
		goto aU
	}
	f = Z
aV:
	cI = m.G1
	if cI == 0 {
		goto aW
	}
aX:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(an == 1) != 0 {
		goto aY
	}
aZ:
	cM = m.G1
	if cM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		h = z
		i = e
		j = y
		k = u
		l = X
		n = 6
		goto a
	}
	bf = be
	goto aE
aO:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	ct = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Y = cs
	a6 = cu
	a7 = ct
	goto aP
h:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bd
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = Y
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	be = 0
	goto g
aQ:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	an = cB
	goto aR
aS:
	cD = *(*int32)(unsafe.Add(a, _consts[33]))
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = cE
	ao = cD
	goto aT
aU:
	m.StepsLeft = b - 1
	cG = Fn2662(m, Z, ao, 10, 20)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bc = Z
		bd = 0
		goto h
	}
	f = cG
	goto aV
aW:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ&-253953 | 57344
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6011(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cL = m.G1
	if cL == a9 {
		bc = f
		bd = a9
		goto h
	}
	goto aZ
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&16384 != 0 {
		goto a1
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = Y
	bb = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = bb
	be = f
	goto g
a1:
	*(*int32)(unsafe.Add(a, uint32(f))) = ba&-229377 | 32768
	bb = Y
	goto a2
aF:
	F = X
	goto aG
aH:
	bg = cY
	goto aI
aJ:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(c == 7) != 0 {
		goto a3
	}
	bh = E
a4:
	c3 = m.G1
	if c3 == 0 {
		goto f
	}
	aq = bh
	goto aK
a3:
	m.StepsLeft = b - 1
	c1 = Fn1400(m, p, E)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = E
		i = e
		j = y
		k = u
		l = F
		n = 7
		goto a
	}
	bh = c1
	goto a4
aL:
	m.StepsLeft = b - 1
	c5 = Fn6302(m, aq)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		h = aq
		i = e
		j = y
		k = u
		l = F
		n = 8
		goto a
	}
	goto f
aM:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = u + c8
	c9 = base.B2i32(uint32(ar) < uint32(e))
	if uint32(ar) < uint32(e) {
		a4 = c9
		u = ar
		ak = F
		goto av
	}
	goto aN
ac:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 12
	goto c
ad:
	m.G0 = q + 16
	if p != 0 {
		goto a5
	}
	bi = g
a6:
	m.StepsLeft = b
	return bi
a5:
	bi = p
	goto a6
}
func Fn5513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, d int32
	var e, f, c, as, aa, at, B, bc, bd, be, bf, bg, bh, bi, g, bj int32
	var bk, au, bl, J, s, bm, av, K, L, bn, aw, ax, N, ab, bo, ay int32
	var ac, bp, az, bq, br, O, bs, aA, ad, aB, bt, bu, ae, bv, bw, bx int32
	var aC, P, Q, R, by, bz, aD, bA, af, bB, bC, aE, aF, S, ag, t int32
	var bD, aG, u, T, bE, aH, C, bF, bG, bH, U, bI, v, bJ, bK, bL int32
	var D, bM, bN, aI, aJ, ah, E, bO, V, i, bP, bQ, bR, w, bS, x int32
	var bT, bU, bV, F, bW, aK, bX, aL, aM, ai, bY, aj, y, aN, aO, bZ int32
	var b0, aP, aQ, aR, z, G, H, I, b1, aS, ak, al, W, am, b2, aT int32
	var X, an, ao, ap, b3, b4, b5, Y, Z, b6, b7, b8, aU, aV, aq, aW int32
	var aX, aY, b9, ca, cb, ar, cc, cd, ce, j, k, l, n, o, p, q int32
	var cf, cg, ch, ci, cj, ck, r, cl, cm, cn int32
	A = 0
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	d = l0
	e = l1
	f = l2
	c = l3
	as = A
	aa = A
	at = A
	B = A
g:
	bc = m.G1
	if bc == 2 {
		goto h
	}
	g = A
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	J = as
	s = at
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	K = J
	L = aa
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	N = K
	ab = L
o:
	bo = m.G1
	if N != 0 {
		goto p
	}
	ay = 1
q:
	ac = 0
	bp = m.G1
	if base.B2i32(bp == ac)|base.B2i32(g == ac) != 0 {
		goto r
	}
	az = ac
s:
	if az != 0 {
		goto t
	}
	O = ab
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	P = N
	Q = O
	R = B
w:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	af = P
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	aF = Q
A:
	S = af
	ag = aF
	t = R
B:
	bD = m.G1
	if bD == 0 {
		goto C
	}
	u = S
	T = ag
D:
	bE = m.G1
	if bE == 0 {
		goto E
	}
	C = T
F:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	U = d
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	v = U
J:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	D = C
L:
	bM = m.G1
	if bM == 0 {
		goto M
	}
	aI = u
N:
	aJ = v
	ah = aI
	E = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto P
	}
	V = aJ
	i = ah
Q:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	w = E
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	x = V
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	F = w
W:
	bW = m.G1
	if F != 0 {
		goto X
	}
	aK = 1
Y:
	if aK == 0 {
		aJ = x
		ah = i
		E = F
		goto O
	}
	bX = m.G1
	if bX == 0 {
		z = x
		G = c
		H = i
		I = F
		goto b
	}
	aL = x
	aM = i
	ai = F
Z:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	aP = aL
	aQ = c
	aR = aM
ab:
	z = aP
	G = aQ
	H = aR
	I = ai
b:
	b1 = m.G1
	if b1 != 0 {
		goto ac
	}
	aS = f - z
ad:
	ak = z
	al = G
	W = aS
	am = I
c:
	b2 = m.G1
	if b2 == 0 {
		goto ae
	}
	aT = ak
	X = al
	an = W
	ao = am
	ap = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	Y = aT
	Z = e
ah:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 6) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
	aU = Y
	aV = Z
	aq = X
	aW = an
	aX = ao
	aY = ap
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	ar = aU
an:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = a4
	e = bb
	f = a5
	c = a6
	as = a7
	aa = a8
	at = a9
	B = ba
	goto g
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = b
	return 0
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	g = bi
	goto i
j:
	bk = m.G0
	au = bk - 32
	m.G0 = au
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	J = bl & 1
	s = au
	goto k
l:
	if J != 0 {
		aT = d
		X = c
		an = J
		ao = aa
		ap = B
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	K = av & 3145728
	L = av
	goto m
n:
	if K != 0 {
		S = K
		ag = L
		t = B
		goto B
	}
	aw = 127
	ax = int32(uint32(L)>>22) & aw
	N = base.B2i32(ax != aw)
	ab = ax
	goto o
p:
	ay = bo
	goto q
r:
	az = ay
	goto s
t:
	m.StepsLeft = b - 1
	bq = Fn1944(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		j = d
		k = e
		l = c
		n = N
		o = ab
		p = B
		q = 0
		goto a
	}
	O = bq
	goto u
v:
	aA = d + 12
	ad = 0
	if O < ad {
		ae = ad
		goto d
	}
	aB = O & 16777215
	bt = *(*int32)(unsafe.Add(a, _consts[43]))
	if bt <= aB {
		ae = ad
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aB*12)+uint32(_consts[45])))
	ae = bu
d:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bw&32 != 0 {
		goto ar
	}
	aC = aA
as:
	P = aC
	Q = ae
	R = bv
	goto w
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = bx
	goto as
x:
	m.StepsLeft = b - 1
	bz = Fn5230(m, P, R, Q)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bA = m.G1
	if bA == aD {
		j = d
		k = e
		l = c
		n = P
		o = Q
		p = R
		q = aD
		goto a
	}
	af = bz
	goto y
z:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bC&-3145729 | af
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	aF = aE
	goto A
C:
	if S == 3145728 {
		aU = d
		aV = e
		aq = c
		aW = S
		aX = ag
		aY = t
		goto al
	}
	aG = 0
	u = aG
	T = base.B2i32(e == aG)
	goto D
E:
	if T != 0 {
		ak = d
		al = c
		W = u
		am = T
		goto c
	}
	aH = base.B2i32(uint32(f) <= uint32(e))
	if uint32(f) <= uint32(e) {
		ak = d
		al = c
		W = u
		am = aH
		goto c
	}
	C = aH
	goto F
G:
	m.StepsLeft = b - 1
	bG = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		j = d
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 2
		goto a
	}
	U = bG
	goto H
I:
	if U != 0 {
		aL = U
		aM = u
		ai = C
		goto Z
	}
	v = f
	goto J
K:
	m.StepsLeft = b - 1
	bK = Fn4951(m, c, e, v, v)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = v
		k = e
		l = c
		n = u
		o = C
		p = t
		q = 3
		goto a
	}
	D = bK
	goto L
M:
	bN = base.B2i32(D == 0)
	if D == 0 {
		z = v
		G = c
		H = bN
		I = D
		goto b
	}
	aI = v
	goto N
P:
	V = ah
	i = E
	goto Q
R:
	m.StepsLeft = b - 1
	bQ = Fn1984(m, E, f, 0, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = V
		k = e
		l = c
		n = i
		o = E
		p = t
		q = 4
		goto a
	}
	w = bQ
	goto S
T:
	if uint32(w-9) < 5 {
		goto e
	}
	if w == 32 {
		goto e
	}
	if w != 0 {
		z = V
		G = c
		H = i
		I = w
		goto b
	}
e:
	x = i
	goto U
V:
	m.StepsLeft = b - 1
	bU = Fn4951(m, c, e, x, f)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		j = x
		k = e
		l = c
		n = i
		o = w
		p = t
		q = 5
		goto a
	}
	F = bU
	goto W
X:
	aK = bW
	goto Y
aa:
	aj = f
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aj - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aN != 0 {
		goto au
	}
av:
	b0 = base.B2i32(uint32(e) < uint32(y))
	if uint32(e) < uint32(y) {
		aj = y
		goto at
	}
	aP = e
	aQ = b0
	aR = y
	goto ab
au:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[77]))))
	bZ = base.B2i32(aO == 0)
	if aO == 0 {
		z = aj
		G = bZ
		H = y
		I = ai
		goto b
	}
	goto av
ac:
	aS = H
	goto ad
ae:
	m.G0 = s + 32
	m.StepsLeft = b
	return W
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[78]))
	Y = b5
	Z = s + 16
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2311(m, Y, 16805284, Z)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = Y
		k = Z
		l = X
		n = an
		o = ao
		p = ap
		q = 6
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ca = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	cb = *(*int32)(unsafe.Add(a, _consts[78]))
	ar = cb
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2311(m, ar, 16804323, s)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = ar
		k = aV
		l = aq
		n = aW
		o = aX
		p = aY
		q = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bt, bu, bv, bw, bx, O, by, bz, bA, bB, i, P, c, aJ, bC int32
	var bD, bE, bF, bG, bH, bI, n, bJ, bK, aK, aL, r, bL, aM, bM, bN int32
	var bO, Q, bP, aN, bQ, bR, j, bS, aO, bT, am, bU, bV, aP, bW, s int32
	var bX, bY, bZ, b0, b1, b2, b3, t, b4, b5, b6, b7, b8, aQ, aR, e int32
	var g, R, b9, ca, cb, cc, cd, ce, cf, o, cg, ch, aS, p, u, ci int32
	var v, aT, aU, w, cj, aV, an, ck, aW, x, cl, cm, cn, co, cp, y int32
	var cq, cr, cs, ct, cu, d, aX, aY, ao, ap, cv, cw, cx, cy, cz, cA int32
	var cB, S, cC, aZ, T, U, cD, a0, cE, a1, cF, cG, f, cH, V, aq int32
	var W, X, cI, a2, a3, Y, Z, cJ, a4, cK, cL, a5, cM, a6, ar, cN int32
	var cO, a7, cP, a8, a9, as, at, cQ, cR, cS, cT, ba, l, cU, au, av int32
	var aw, ax, ay, cV, cW, cX, cY, cZ, c0, z, c1, c2, c3, c4, aa, c5 int32
	var c6, bb, c7, q, c8, ab, c9, A, da, db, dc, az, dd, de, bc, df int32
	var B, C, dg, dh, di, D, E, F, dj, dk, dl, dm, dn, do, G, dp int32
	var dq, dr, bd, ds, be, dt, bf, H, bg, I, bh, bi, bj, ac, ad, du int32
	var bk, bl, dv, dw, dx, dy, dz, ae, dA, dB, dC, dD, aA, aB, h, aC int32
	var dE, dF, dG, dH, dI, dJ, dK, af, dL, bm, dM, dN, dO, bn, dP, dQ int32
	var dR, dS, bo, dT, ag, dU, dV, dW, aD, aE, dX, dY, dZ, d0, d1, d2 int32
	var ah, d3, d4, d5, bp, d6, aF, d7, aG, bq, aH, d8, br, ai, aI, aj int32
	var d9, bs, ea, eb, ak, ec, J, K, L, N, ed, ee, ef, eg, eh, ei int32
	var al, ej, ek, el int32
	k = 0
	bt = m.G1
	if bt == 2 {
		goto p
	}
	i = l0
	P = l1
	c = l2
	aJ = k
q:
	bC = m.G1
	if bC == 2 {
		goto r
	}
	n = k
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	aL = k
	r = aJ
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	Q = P
w:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(n == aN) != 0 {
		goto x
	}
	j = Q
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	am = i
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	s = am
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	be = s
G:
	dt = m.G1
	if dt == 0 {
		goto H
	}
	ac = be
	ad = j
I:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	aF = c
K:
	d7 = m.G1
	if d7 == 0 {
		ak = aF
		goto f
	}
	aG = ac
	bq = ad
	aH = aF
L:
	d8 = m.G1
	br = 0
	if base.B2i32(d8 == br)&base.B2i32(br <= aG) != 0 {
		ak = aH
		goto f
	}
	ai = aG
	aI = bq
	aj = aH
i:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 4) != 0 {
		goto M
	}
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
	ak = aj
f:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	i = by
	P = bz
	c = bA
	aJ = bB
	goto q
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = N
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(al))) = J
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	m.StepsLeft = b
	return 0
r:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto s
t:
	bK = m.G0
	aK = bK - 16
	m.G0 = aK
	aL = base.B2i32(i <= 0)
	r = aK
	goto u
v:
	if aL != 0 {
		aG = i
		bq = P
		aH = c
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i<<2+P-4)))
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+8)))
	m.StepsLeft = b - 1
	bO = Fn6141(m, bN)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		ai = i
		aI = aM
		aj = c
		goto i
	}
	Q = aM
	goto w
x:
	m.StepsLeft = b - 1
	bQ = Fn2856(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		J = i
		K = Q
		L = c
		N = 0
		goto b
	}
	j = bQ
	goto y
z:
	aO = i - 1
	if aO != 0 {
		ai = aO
		aI = j
		aj = c
		goto i
	}
	bT = base.B2i32(j == 2)
	if j == 2 {
		ak = c
		goto f
	}
	am = bT
	goto A
B:
	m.StepsLeft = b - 1
	bV = Fn5552(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bW = m.G1
	if bW == aP {
		J = am
		K = j
		L = c
		N = aP
		goto b
	}
	s = bV
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	goto E
F:
	bZ = m.G1
	if bZ == 2 {
		goto Q
	}
	aQ = k
	aR = k
	e = s
	g = j
	R = k
R:
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	o = k
T:
	cg = m.G1
	if cg == 0 {
		goto U
	}
	p = aQ
	u = aR
V:
	ci = m.G1
	if ci == 0 {
		goto W
	}
	aU = 0
	w = u
X:
	cj = m.G1
	if cj == 0 {
		goto Y
	}
	an = w
Z:
	ck = m.G1
	aW = 0
	if base.B2i32(ck == aW)|base.B2i32(o == aW) != 0 {
		goto aa
	}
ab:
	aa = an
j:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(o == 1) != 0 {
		goto ac
	}
	q = aa
ad:
	c8 = m.G1
	if c8 != 0 {
		goto ae
	}
	ab = base.B2i32(R == 0)
af:
	c9 = m.G1
	if c9 == 0 {
		goto ag
	}
	A = ab
ah:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(o == 2) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		bc = A
		goto ak
	}
	az = A
al:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(o == 3) != 0 {
		goto am
	}
an:
	bc = az
ak:
	df = m.G1
	if df == 0 {
		goto ao
	}
	B = q
	C = bc
d:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(o == 4) != 0 {
		goto ap
	}
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ds = m.G1
	if ds == 1 {
		J = s
		K = j
		L = c
		N = 2
		goto b
	}
	be = bd
	goto G
Q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aQ = b8
	aR = b7
	e = b4
	g = b5
	R = b6
	goto R
c:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = F
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(G))) = e
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	bd = 0
	goto k
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	o = cf
	goto T
U:
	ch = m.G0
	aS = ch - 16
	m.G0 = aS
	p = aS
	u = base.B2i32(e == 0)
	goto V
W:
	if u != 0 {
		B = u
		C = g
		goto d
	}
	if e&3 != 0 {
		B = u
		C = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = v & 31
	if aT == 27 {
		B = v
		C = g
		goto d
	}
	if v&2048 != 0 {
		B = v
		C = g
		goto d
	}
	aU = base.B2i32(aT != 5)
	w = v
	goto X
Y:
	if aU != 0 {
		aa = w
		goto j
	}
	aV = base.B2i32(w&49152 == 0)
	if w&49152 == 0 {
		aa = aV
		goto j
	}
	an = aV
	goto Z
aa:
	x = 0
	cl = m.G1
	if cl == 2 {
		goto as
	}
	d = e
	aX = x
	aY = x
	ao = x
	ap = x
at:
	cv = m.G1
	if cv == 2 {
		goto au
	}
	S = x
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	T = aX
	U = aY
ax:
	cD = m.G1
	if U != 0 {
		goto ay
	}
	a0 = 1
az:
	if a0 == 0 {
		l = T
		goto a
	}
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(S == a1) != 0 {
		goto aA
	}
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	V = T
	aq = U
	W = ao
	X = ap
aD:
	cI = m.G1
	if cI == 0 {
		goto aE
	}
	Y = V
	Z = aq
aF:
	cJ = m.G1
	if Z != 0 {
		goto aG
	}
	a4 = 1
aH:
	if a4 != 0 {
		goto aI
	}
	ar = Y
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
	a8 = ar
	a9 = Z
aL:
	as = a8
	at = a9
aM:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(S == 2) != 0 {
		goto aN
	}
aO:
	cS = m.G1
	if cS == 0 {
		goto aP
	}
	ba = as
aQ:
	l = ba
a:
	cU = m.G1
	if cU == 0 {
		goto aR
	}
l:
	c4 = m.G1
	if c4 == 1 {
		D = an
		E = g
		F = 0
		goto c
	}
	goto ab
as:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d = cq
	aX = cu
	aY = cr
	ao = ct
	ap = cs
	goto at
g:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = ay
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aw
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	goto l
au:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	S = cB
	goto av
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aZ
	U = base.B2i32(aZ&1074321408 == 0)
	goto ax
ay:
	a0 = cD
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5221(m, d)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		au = T
		av = U
		aw = ao
		ax = ap
		ay = 0
		goto g
	}
	goto aB
aC:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		l = f
		goto a
	}
	if f&1073745920 == 0 {
		l = f
		goto a
	}
	if d == 0 {
		l = f
		goto a
	}
	if d&3 != 0 {
		l = f
		goto a
	}
	if f&31 == 27 {
		l = f
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	V = f
	aq = 1
	W = base.B2i32(uint32(f&532676608) < 12582912)
	X = cH
	goto aD
aE:
	if W != 0 {
		as = V
		at = aq
		goto aM
	}
	a2 = 127
	a3 = int32(uint32(V)>>22) & a2
	Y = a3
	Z = base.B2i32(a3 != a2)
	goto aF
aG:
	a4 = cJ
	goto aH
aI:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(S == 1) != 0 {
		goto aS
	}
	a6 = Y
aT:
	ar = a6
	goto aJ
aS:
	m.StepsLeft = b - 1
	cL = Fn1944(m, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cM = m.G1
	if cM == a5 {
		au = Y
		av = Z
		aw = W
		ax = X
		ay = a5
		goto g
	}
	a6 = cL
	goto aT
aK:
	m.StepsLeft = b - 1
	cO = Fn1951(m, ar)
	a = m.M
	b = m.StepsLeft
	a7 = cO + 12
	cP = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = cP
	goto aL
aN:
	m.StepsLeft = b - 1
	Fn5213(m, d, X, 0, at)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		au = as
		av = at
		aw = W
		ax = X
		ay = 2
		goto g
	}
	goto aO
aP:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = cT
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = l & -3145729
	goto l
ac:
	m.StepsLeft = b - 1
	c6 = Fn4071(m, g, 8, 16836545, 3297)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c7 = m.G1
	if c7 == bb {
		D = aa
		E = g
		F = bb
		goto c
	}
	q = c6
	goto ad
ae:
	ab = g
	goto af
ag:
	if ab != 0 {
		az = ab
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	A = p + 4
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2848(m, q, 1905, A)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		D = q
		E = A
		F = 2
		goto c
	}
	goto aj
am:
	m.StepsLeft = b - 1
	Fn2848(m, q, 1906, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		D = q
		E = az
		F = 3
		goto c
	}
	goto an
ao:
	m.G0 = p + 16
	bd = e
	goto k
ap:
	m.StepsLeft = b - 1
	Fn2415(m, e)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		D = B
		E = C
		F = 4
		goto c
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if c == 0 {
		goto m
	}
	if c&3 != 0 {
		goto m
	}
	H = c + 4
e:
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if bg != 0 {
		goto aU
	}
aV:
	bj = 0
aW:
	ac = r + 12
	ad = bj
	goto I
m:
	switch c {
	case 0:
		H = 18598476
		goto e
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if c&1 != 0 {
		goto aZ
	}
	bf = 18599684
a0:
	H = bf
	goto e
aY:
	H = 18598472
	goto e
aX:
	H = 18598468
	goto e
aZ:
	bf = 18598396
	goto a0
aU:
	I = bg
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if base.B2i32(I&3 == 0)&base.B2i32(bh&8223 == 8194) != 0 {
		goto a2
	}
	if bh&31 != 28 {
		bj = I
		goto aW
	}
a2:
	bi = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if bi != 0 {
		I = bi
		goto a1
	}
	goto aV
J:
	bk = 1
	bl = 0
	dv = m.G1
	if dv == 2 {
		goto a3
	}
	aA = bk
	aB = ac
	h = ad
	aC = bk
a4:
	dE = m.G1
	if dE == 2 {
		goto a5
	}
	af = bl
a6:
	dL = m.G1
	if dL != 0 {
		goto a7
	}
	bm = base.B2i32(h == 0)
a8:
	dM = m.G1
	if dM == 0 {
		goto a9
	}
ba:
	dO = m.G1
	bn = 0
	if base.B2i32(dO == bn)|base.B2i32(af == bn) != 0 {
		goto bb
	}
bc:
	dQ = m.G1
	if dQ == 0 {
		goto bd
	}
be:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(af == 1) != 0 {
		goto bf
	}
	ag = h
bg:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(af == 2) != 0 {
		goto bh
	}
bi:
	dW = m.G1
	if dW == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d6 = m.G1
	if d6 == 1 {
		J = ac
		K = ad
		L = c
		N = 3
		goto b
	}
	aF = bp
	goto K
a3:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aA = dA
	aB = dB
	h = dC
	aC = dD
	goto a4
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aE
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aC
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bp = 0
	goto n
a5:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	af = dK
	goto a6
a7:
	bm = bl
	goto a8
a9:
	if bm != 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if dN&31 == 2 {
		goto be
	}
o:
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2314(m, h, 2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aD = h
		aE = 0
		goto h
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	dS = Fn4041(m, h)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dT = m.G1
	if dT == bo {
		aD = h
		aE = bo
		goto h
	}
	ag = dS
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2462(m, ag, aA, aB, aC)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aD = ag
		aE = 2
		goto h
	}
	goto bi
bj:
	bp = ag
	goto n
M:
	bs = 0
	m.StepsLeft = b - 1
	Fn6149(m, ai, bs, bs)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		J = ai
		K = aI
		L = aj
		N = 4
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = r + 16
	m.StepsLeft = b
	return ak
}
func Fn5637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a2, a3, a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, f, g, ao, I, J, K, ap, aq, ar, as, L, N, bj int32
	var bk, bl, bm, bn, bo, bp, i, bq, at, au, av, O, aw, br, A, P int32
	var Q, R, S, bs, B, C, ax, D, ay, T, bt, az, bu, bv, U, aA int32
	var bw, aB, V, bx, aC, aD, W, X, E, Y, by, aE, aF, bz, bA, aG int32
	var Z, aa, ab, ac, bB, j, h, k, l, ad, F, n, bC, bD, G, bE int32
	var aH, ae, bF, p, H, bG, aI, bH, bI, bJ, bK, aJ, bL, bM, af, bN int32
	var aK, ag, ah, bO, bP, bQ, aL, aM, aN, bR, aO, aP, aQ, aR, bS, aS int32
	var q, ai, o, bT, aT, bU, bV, aj, aU, bW, bX, ak, bY, aV, aW, aX int32
	var al, am, bZ, aY, b0, b1, an, b2, aZ, a0, r, b3, b4, b5, a1, b6 int32
	var b7, s, t, u, v, w, x, y, z, b8, b9, ca, cb, cc, cd, d int32
	var ce, cf, cg int32
	e = 0
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	f = l0
	g = l1
	ao = e
	I = e
	J = e
	K = e
	ap = e
	aq = e
	ar = e
	as = e
	L = e
	N = e
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	i = e
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	A = ao
	P = ap
	Q = aq
	R = ar
	S = as
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	W = A
	X = I
	E = J
	Y = K
l:
	by = m.G1
	aE = 0
	if base.B2i32(by == aE)|base.B2i32(i == aE) != 0 {
		goto m
	}
	aG = W
n:
	Z = aG
	aa = X
	ab = E
	ac = Y
c:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	j = aa
	h = ab
	k = L
	l = N
p:
	ad = g
	F = Z
	n = ac
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto q
	}
	G = ad
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	p = G
	H = F
t:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	aJ = p
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	ag = aJ
	ah = H
z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aL = ag
B:
	aM = aL
	aN = ah
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	q = aM
	ai = aN
	o = n
E:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	al = q
	am = ai
G:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	an = al
I:
	b2 = m.G1
	if b2 != 0 {
		goto J
	}
	aZ = base.B2i32(an != 0)
K:
	a0 = an
	r = aZ
L:
	b3 = m.G1
	if b3 == 0 {
		goto M
	}
b:
	b5 = m.G1
	if b5 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 48
	a6 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = a7
	g = bi
	ao = a8
	I = a9
	J = ba
	K = bb
	ap = bc
	aq = bd
	ar = be
	as = bf
	L = bg
	N = bh
	goto f
a:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 48
	m.StepsLeft = b
	return
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto h
i:
	at = 1
	au = g & at
	av = au + at
	O = f + 52
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	br = av | aw&252
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(br)
	A = base.B2i32(7 < uint32(g))
	P = O
	Q = aw
	R = au
	S = av
	goto j
k:
	if A != 0 {
		Z = A
		aa = I
		ab = J
		ac = K
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+24)))
	C = *(*int32)(unsafe.Add(a, uint32(B+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(C+72)))
	D = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = 0
	T = base.B2i32(D&8192 == ay)
	if T == ay {
		goto P
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	az = bt
Q:
	if az == 0 {
		goto R
	}
	aA = C + 52
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = bw & 191
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	V = B + 16
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bx | 2
	aC = V
	aD = aB
S:
	W = aC
	X = aD
	E = C
	Y = T
	goto l
P:
	az = int32(uint32(D)>>15) & 127
	goto Q
R:
	bu = *(*int32)(unsafe.Add(a, uint32(B+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(B+20)))
	U = bu & (bv ^ -1)
	if U != 0 {
		aC = U
		aD = D
		goto S
	}
	Z = U
	aa = D
	ab = C
	ac = T
	goto c
m:
	aF = 1
	m.StepsLeft = b - 1
	bz = Fn5620(m, E, aF)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == aF {
		s = g
		t = W
		u = X
		v = E
		w = Y
		x = L
		y = N
		z = 0
		goto a
	}
	aG = bz
	goto n
o:
	j = g & 4
	h = f + 12
	k = g & 2
	l = f + 24
	goto p
q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if S != bD&3 {
		goto b
	}
	G = base.B2i32(R == 0)
	goto r
s:
	if G != 0 {
		ag = G
		ah = F
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = aH + 136
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF + 1
	p = aH
	H = ae
	goto t
u:
	m.StepsLeft = b - 1
	Fn5630(m, p)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bH = m.G1
	if bH == aI {
		s = p
		t = H
		u = j
		v = h
		w = n
		x = k
		y = l
		z = aI
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	bJ = Fn7143(m, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		s = p
		t = H
		u = j
		v = h
		w = n
		x = k
		y = l
		z = 2
		goto a
	}
	aJ = bJ
	goto x
y:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bM + 136
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	aK = bN - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aK
	aM = af
	aN = aK
	goto C
A:
	m.StepsLeft = b - 1
	bP = Fn7143(m, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		s = ag
		t = ah
		u = j
		v = h
		w = n
		x = k
		y = l
		z = 3
		goto a
	}
	aL = bP
	goto B
D:
	if j != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+72)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR&8192 != 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	aS = bS
U:
	q = aO
	ai = aS
	o = aP
	goto E
T:
	aS = int32(uint32(aR)>>15) & 127
	goto U
F:
	if ai == 0 {
		goto V
	}
	aU = o + 52
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bX = bW & 191
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bX)
	ak = q + 16
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = bY | 2
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV
	aW = ak
	aX = aV
W:
	al = aW
	am = aX
	goto G
V:
	aT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bV = *(*int32)(unsafe.Add(a, uint32(q+20)))
	aj = bU & (bV ^ -1)
	if aj != 0 {
		aW = aj
		aX = aT
		goto W
	}
	a0 = aj
	r = aT
	goto L
H:
	aY = 1
	m.StepsLeft = b - 1
	b0 = Fn5620(m, o, aY)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == aY {
		s = al
		t = am
		u = j
		v = h
		w = o
		x = k
		y = l
		z = 4
		goto a
	}
	an = b0
	goto I
J:
	aZ = am
	goto K
M:
	if k != 0 {
		ad = a0
		F = r
		n = o
		goto d
	}
	b4 = base.B2i32(r == 0)
	if r == 0 {
		ad = b4
		F = r
		n = o
		goto d
	}
	goto b
N:
	a1 = f + 52
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b7 = b6&252 | Q&3
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(b7)
	goto O
}
func Fn5665(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ce, cf, cg, ch, ci, f, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var v, w, aV, aW, O, P, ar, Q, R, cs, ct, cu, cv, cw, cx, cy int32
	var g, cz, aX, C, c, cA, as, aY, cB, cC, at, aZ, a0, cD, a1, S int32
	var au, av, e, j, k, cE, a2, aw, cF, cG, cH, cI, cJ, D, cK, cL int32
	var cM, cN, cO, x, a3, a4, a5, a6, cP, cQ, cR, cS, cT, cU, cV, ax int32
	var cW, cX, a7, a8, a9, cY, ay, T, az, E, cZ, c0, c1, U, V, c2 int32
	var W, c3, ba, c4, bb, c5, bc, c6, aA, aB, c7, c8, c9, bd, be, aC int32
	var bf, da, bg, bh, db, bi, dc, dd, bj, bk, bl, de, df, dg, dh, di int32
	var dj, F, dk, dl, dm, dn, do, aD, aE, bm, dp, bn, bo, bp, bq, X int32
	var aF, aG, dq, dr, br, ds, y, dt, du, bs, aH, dv, dw, bt, bu, bv int32
	var z, aI, G, H, dx, Y, dy, dz, Z, dA, dB, dC, bw, dD, dE, bx int32
	var by, A, dF, bz, aJ, aK, bA, bB, bC, aL, dG, aM, dH, dI, dJ, aa int32
	var aN, dK, bD, dL, dM, dN, dO, dP, ab, dQ, dR, dS, dT, B, bE, bF int32
	var bG, dU, dV, dW, dX, dY, dZ, d0, aO, d1, d2, bH, bI, I, J, K int32
	var d3, d4, d5, d6, ac, L, d7, ad, d8, bJ, d9, bK, ea, aP, eb, ae int32
	var ec, aQ, ed, bL, bM, af, ag, ee, bN, ef, bO, bP, eg, bQ, eh, ei int32
	var bR, bS, bT, ej, ek, el, em, en, eo, ah, ep, eq, er, es, et, bU int32
	var aR, ai, aS, aj, eu, ev, ew, ex, ey, ez, bV, eA, eB, d, bW, eC int32
	var eD, aT, eE, eF, eG, eH, eI, eJ, eK, eL, bX, eM, bY, eN, aU, eO int32
	var bZ, eP, eQ, eR, eS, eT, eU, eV, b0, eW, eX, eY, b1, eZ, b2, e0 int32
	var e1, e2, b3, ak, al, am, an, ao, ap, aq, e3, e4, N, e5, b4, e6 int32
	var e7, e8, b5, e9, fa, b6, b7, b8, b9, ca, cb, cc, cd, fb, fc, fd int32
	var l, n, o, p, q, r, s, t, u, fe, ff, fg, fh, fi, fj, h int32
	var fk, fl, fm int32
	_ = e6
	i = 0
	ce = m.G1
	if ce == 2 {
		goto i
	}
	v = l0
	w = l1
	aV = i
	aW = i
	O = i
	P = i
	ar = i
	Q = i
	R = i
j:
	cs = m.G1
	if cs == 2 {
		goto k
	}
	g = i
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	C = aV
	c = aW
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	S = C
	au = O
	av = P
	e = ar
	j = Q
	k = R
p:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(g == a2) != 0 {
		goto q
	}
r:
	do = m.G1
	if do == 0 {
		goto s
	}
	X = S
	aF = au
	aG = av
t:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	y = aF
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	bt = v
	bu = w
	bv = X
	z = aG
x:
	aI = bt
	G = bu
	H = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx != 0 {
		goto z
	}
	Y = base.B2i32((G^-1)&aI == 0)
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	Z = Y
C:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	bw = Z
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	bx = H
G:
	by = bw
	A = bx
H:
	dF = m.G1
	if dF == 0 {
		goto I
	}
	bC = by
	aL = G
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	aa = bC
	aN = A
L:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	ai = aa
	aS = aL
	aj = aN
P:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	b2 = ai
R:
	e0 = m.G1
	if e0 == 0 {
		goto S
	}
	b3 = b2
	ak = aS
	al = aj
	am = y
	an = z
	ao = e
	ap = j
	aq = k
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
	N = b3
V:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	fa = m.G1
	if fa == 0 {
		goto aa
	}
	b6 = N
	b7 = ak
	b8 = al
	b9 = am
	ca = an
	cb = ao
	cc = ap
	cd = aq
ab:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	fd = m.G1
	if fd == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 36
	ci = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	co = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = cj
	w = cr
	aV = ck
	aW = cl
	O = cm
	P = cn
	ar = co
	Q = cp
	R = cq
	goto j
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = u
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 36
	m.StepsLeft = b
	return 0
k:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	g = cy
	goto l
m:
	aX = *(*int32)(unsafe.Add(a, _consts[79]))
	C = base.B2i32(aX == 0)
	c = aX
	goto n
o:
	if C != 0 {
		b3 = v
		ak = w
		al = C
		am = O
		an = P
		ao = ar
		ap = Q
		aq = R
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if as == 0 {
		b6 = v
		b7 = w
		b8 = C
		b9 = O
		ca = P
		cb = as
		cc = Q
		cd = R
		goto ab
	}
	aY = c + 84
	cB = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(c+88)))
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a0 = aZ + 140
	cD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if at != cD {
		goto af
	}
ag:
	a1 = c + 60
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	S = aZ
	au = a1
	av = at
	e = as
	j = cB
	k = cC
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(a0))) = at
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	goto ag
q:
	aw = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	x = S
	a3 = 16875915
	a4 = aw
	a5 = aw
	a6 = 1526
ai:
	cP = m.G1
	if cP == 2 {
		goto aj
	}
	ax = aw
ak:
	cW = m.G1
	if cW == 0 {
		goto al
	}
	ay = a3
	T = a4
	az = a5
	E = a6
am:
	cZ = m.G1
	if cZ == 0 {
		goto an
	}
	U = ay
	V = T
ao:
	c2 = m.G1
	if c2 == 0 {
		goto ap
	}
	W = V
aq:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(ax == ba) != 0 {
		goto ar
	}
as:
	bb = W
at:
	c5 = m.G1
	if c5 == 0 {
		goto au
	}
	bd = U
	be = bb
av:
	aC = bd
	bf = be
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	bg = aC
	bh = bf
ay:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(ax == 1) != 0 {
		goto az
	}
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
d:
	dn = m.G1
	if dn == 1 {
		l = v
		n = w
		o = S
		p = au
		q = av
		r = e
		s = j
		t = k
		u = 0
		goto a
	}
	goto r
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	cL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	x = cK
	a3 = cL
	a4 = cN
	a5 = cO
	a6 = cM
	goto ai
e:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bl
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(F))) = x
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = az
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto d
aj:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ax = cV
	goto ak
al:
	cX = m.G0
	a7 = cX - 16
	m.G0 = a7
	a8 = x + 132
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	cY = *(*int32)(unsafe.Add(a, uint32(x+128)))
	ay = a9
	T = base.B2i32(a9 != cY)
	az = a8
	E = a7
	goto am
an:
	if T != 0 {
		aC = ay
		bf = T
		goto aw
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[38]))
	c1 = *(*int32)(unsafe.Add(a, _consts[18]))
	U = c1
	V = c0
	goto ao
ap:
	if V != 0 {
		bb = V
		goto at
	}
	W = E + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6585(m, W)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bj = U
		bk = W
		bl = 0
		goto e
	}
	goto as
au:
	bc = U + 16
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	aA = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = aA
	aB = x + 160
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c7 == 3 {
		bg = aB
		bh = aA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	c8 = *(*int32)(unsafe.Add(a, _consts[38]))
	if c8 == 0 {
		goto aC
	}
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(x+132)))
	bd = c9
	be = aA
	goto av
aC:
	m.StepsLeft = b - 1
	Fn6588(m, E+12)
	a = m.M
	b = m.StepsLeft
	goto aD
ax:
	*(*int32)(unsafe.Add(a, uint32(az))) = aC - 1
	m.G0 = E + 16
	goto d
az:
	m.StepsLeft = b - 1
	Fn2330(m, 16855613, 0)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dc = m.G1
	if dc == bi {
		bj = bg
		bk = bh
		bl = bi
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = c + 52
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bm = base.B2i32(aE&3 != 1)
	if bm == 0 {
		goto aE
	}
	bp = aE
	bq = bm
aF:
	X = aD
	aF = bp
	aG = bq
	goto t
aE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bn = dp & 3
	bo = bn | aE&252
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bo)
	bp = bo
	bq = bn
	goto aF
u:
	m.StepsLeft = b - 1
	dr = m.T0[v].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	br = 1
	ds = m.G1
	if ds == br {
		l = v
		n = w
		o = X
		p = aF
		q = aG
		r = e
		s = j
		t = k
		u = br
		goto a
	}
	y = dr
	goto v
w:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(e))) = du & 3
	bs = c + 24
	aH = *(*int32)(unsafe.Add(a, uint32(bs)))
	dv = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	dw = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	bt = dw
	bu = dv
	bv = aH
	z = bs
	goto x
z:
	Y = aI
	goto A
B:
	if Y != 0 {
		by = Y
		A = H
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, uint32(H+28)))
	Z = dz
	goto C
D:
	m.StepsLeft = b - 1
	dB = Fn5620(m, Z, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = Z
		n = G
		o = H
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 2
		goto a
	}
	bw = dB
	goto E
F:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = dE
	goto G
I:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A+68))))
	if bz == 0 {
		goto aG
	}
	bA = bz
	bB = G
aH:
	bC = bA
	aL = bB
	goto J
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(A+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if aJ&(aK^-1) != 0 {
		aI = aJ
		G = aK
		H = A
		goto y
	}
	bA = aJ
	bB = aK
	goto aH
K:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = k
	*(*int32)(unsafe.Add(a, uint32(c+84))) = j
	*(*int32)(unsafe.Add(a, uint32(c+60))) = e
	aM = c + 52
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dI = dH&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aa = dJ
	aN = aM
	goto L
M:
	bD = 0
	dL = m.G1
	if dL == 2 {
		goto aI
	}
	B = aa
	bE = bD
	bF = 16875915
	bG = 1504
aJ:
	dU = m.G1
	if dU == 2 {
		goto aK
	}
	aO = bD
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	I = bE
	J = bF
	K = bG
aN:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
	ac = I
	L = J
aP:
	d7 = m.G1
	if d7 == 0 {
		goto aQ
	}
	ad = ac
aR:
	d8 = m.G1
	bJ = 0
	if base.B2i32(d8 == bJ)|base.B2i32(aO == bJ) != 0 {
		goto aS
	}
aT:
	bK = ad
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	bL = bK
	bM = L
aW:
	af = bL
	ag = bM
b:
	ee = m.G1
	if ee == 0 {
		goto aX
	}
	bO = af
	bP = ag
aY:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aO == 1) != 0 {
		goto aZ
	}
a0:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
f:
	es = m.G1
	if es == 1 {
		l = aa
		n = aL
		o = aN
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 3
		goto a
	}
	goto N
aI:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = dQ
	bE = dT
	bF = dR
	bG = dS
	goto aJ
g:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bT
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bR
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	goto f
aK:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aO = d0
	goto aL
aM:
	d2 = m.G0
	bH = d2 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(B+128)))
	I = base.B2i32(bI == 0)
	J = bI
	K = bH
	goto aN
aO:
	if I != 0 {
		af = I
		ag = J
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if d4+1 != J {
		af = I
		ag = J
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[18]))
	d6 = *(*int32)(unsafe.Add(a, _consts[38]))
	ac = d6
	L = d5
	goto aP
aQ:
	if ac != 0 {
		bK = ac
		goto aU
	}
	ad = K + 12
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn6585(m, ad)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bR = ad
		bS = L
		bT = 0
		goto g
	}
	goto aT
aV:
	aP = B + 160
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eb == 3 {
		bO = aP
		bP = L
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 2
	ae = L + 16
	ec = *(*int32)(unsafe.Add(a, uint32(ae)))
	aQ = ec + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ
	ed = *(*int32)(unsafe.Add(a, _consts[38]))
	if ed != 0 {
		af = aQ
		ag = ae
		goto b
	}
	m.StepsLeft = b - 1
	Fn6588(m, K+12)
	a = m.M
	b = m.StepsLeft
	bL = aQ
	bM = ae
	goto aW
aX:
	bN = B + 132
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ef + 1
	m.G0 = K + 16
	goto f
aZ:
	m.StepsLeft = b - 1
	Fn2330(m, 16855613, 0)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eh = m.G1
	if eh == bQ {
		bR = bO
		bS = bP
		bT = bQ
		goto g
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bU = c + 24
	aR = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41]))) = 0
	ai = aR + 88
	aS = aR
	aj = bU
	goto P
Q:
	ev = m.G1
	if ev == 2 {
		goto a2
	}
	d = ai
	bW = 0
a3:
	eC = m.G0
	eD = m.G1
	if eD != 0 {
		goto a4
	}
	aT = eC
a5:
	eE = m.G1
	eF = m.G1
	if eF == 2 {
		goto a6
	}
	bX = 0
a7:
	if base.B2i32(eE == 0)|base.B2i32(bX == 0) != 0 {
		goto a8
	}
	bZ = d
a9:
	eP = m.G1
	if eP == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eZ = m.G1
	if eZ == 1 {
		l = ai
		n = aS
		o = aj
		p = y
		q = z
		r = e
		s = j
		t = k
		u = 4
		goto a
	}
	b2 = b1
	goto R
bb:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = d
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aT
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	b1 = 0
	goto h
a2:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)))
	eB = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	d = eA
	bW = eB
	goto a3
a4:
	aT = bW
	goto a5
a6:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	bX = eL
	goto a7
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	switch eM {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
	case 3:
		goto be
	}
	m.StepsLeft = b - 1
	Fn7188(m, 16931617, 16875697, 108, 16831790)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eO = m.G1
	if eO == 1 {
		goto bb
	}
	bZ = aU
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	m.StepsLeft = b - 1
	Fn7319(m, d)
	a = m.M
	b = m.StepsLeft
	aU = -1
	goto c
be:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = 2
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	aU = eN
	goto c
bd:
	m.StepsLeft = b - 1
	Fn7320(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = 2
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = bY
	aU = bY
	goto c
ba:
	m.G0 = aT
	b1 = bZ
	goto h
S:
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = m.G0
	*(*int32)(unsafe.Add(a, uint32(e1+80))) = e2 - 4
	m.StepsLeft = b
	return y
U:
	e4 = *(*int32)(unsafe.Add(a, _consts[50]))
	N = e4
	goto V
W:
	b4 = 1
	m.StepsLeft = b - 1
	e6 = Fn7264(m, 16950720, 61, b4, N)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == b4 {
		l = N
		n = ak
		o = al
		p = am
		q = an
		r = ao
		s = ap
		t = aq
		u = 5
		goto a
	}
	goto X
Y:
	b5 = 1
	m.StepsLeft = b - 1
	Fn7189(m, b5)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == b5 {
		l = N
		n = ak
		o = al
		p = am
		q = an
		r = ao
		s = ap
		t = aq
		u = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2330(m, 16914196, 0)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = b6
		n = b7
		o = b8
		p = b9
		q = ca
		r = cb
		s = cc
		t = cd
		u = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cm, cn, co, cp, cq, e, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var p, c, a9, ba, S, av, bb, T, U, cA, cB, cC, cD, cE, cF, cG int32
	var q, cH, cI, bc, bd, cJ, cK, cL, cM, V, W, f, cN, X, cO, be int32
	var r, cP, cQ, cR, cS, cT, s, cU, cV, cW, cX, cY, cZ, aw, bf, bg int32
	var bh, bi, bj, c0, c1, c2, c3, c4, c5, c6, bk, c7, bl, bm, c8, c9 int32
	var w, bn, x, y, da, db, bo, bp, dc, dd, ax, bq, de, ay, az, aA int32
	var df, dg, br, dh, bs, aB, aC, di, bt, dj, dk, dl, dm, dn, do, dp int32
	var dq, bu, dr, bv, ds, dt, du, dv, dw, dx, t, dy, dz, dA, dB, bw int32
	var dC, aD, bx, Y, aE, n, dD, by, bz, z, bA, aF, aG, dE, dF, dG int32
	var g, h, Z, dH, aH, aI, bB, bC, bD, aJ, dI, dJ, dK, k, aa, aK int32
	var u, dL, dM, bE, dN, bF, dO, bG, dP, dQ, dR, bH, dS, ab, bI, dT int32
	var ac, aL, ad, dU, dV, aM, ae, af, ag, dW, bJ, bK, bL, bM, aN, aO int32
	var aP, dX, bN, dY, dZ, bO, d0, aQ, ah, A, d1, ai, d2, d3, d4, d5 int32
	var d6, aR, d7, d8, d9, bP, bQ, bR, ea, eb, ec, ed, ee, ef, eg, bS int32
	var eh, bT, bU, ei, ej, aj, aS, aT, ek, el, em, B, ak, en, bV, bW int32
	var eo, ep, aU, eq, bX, er, C, bY, aV, es, et, eu, bZ, b0, ev, ew int32
	var ex, ey, ez, eA, eB, aW, eC, eD, eE, b1, eF, aX, eG, b2, aY, al int32
	var eH, eI, aZ, eJ, a0, eK, eL, eM, eN, eO, am, eP, eQ, eR, eS, o int32
	var d, l, b3, eT, eU, eV, eW, eX, eY, eZ, D, e0, b4, b5, E, e1 int32
	var a1, F, e2, b6, b7, e3, e4, G, e5, e6, H, I, e7, b8, e8, b9 int32
	var e9, an, fa, ao, fb, ca, fc, fd, a2, fe, cb, cc, a3, cd, ff, ce int32
	var cf, cg, ch, fg, fh, a4, fi, fj, fk, ap, aq, ar, as, at, fl, fm int32
	var fn, fo, fp, fq, au, fr, fs, ft, a5, fu, v, fv, ci, fw, fx, a6 int32
	var a7, cj, fy, fz, ck, a8, fA, cl, fB, J, K, L, N, O, P, Q int32
	var R, fC, fD, fE, fF, fG, fH, i, fI, fJ, fK int32
	_ = dj
	j = 0
	cm = m.G1
	if cm == 2 {
		goto k
	}
	p = l0
	c = l1
	a9 = j
	ba = j
	S = j
	av = j
	bb = j
	T = j
	U = j
l:
	cA = m.G1
	if cA == 2 {
		goto m
	}
	q = j
n:
	cH = m.G1
	if cH == 0 {
		goto o
	}
	V = a9
	W = ba
	f = bb
p:
	cN = m.G1
	if cN == 0 {
		goto q
	}
	X = W
r:
	cO = m.G1
	be = 0
	if base.B2i32(cO == be)|base.B2i32(q == be) != 0 {
		goto s
	}
t:
	bw = X
u:
	dC = m.G1
	if dC == 0 {
		goto v
	}
	Y = V
	aE = bw
	n = av
w:
	dD = m.G1
	if Y != 0 {
		goto x
	}
	by = 1
y:
	if by != 0 {
		goto z
	}
	bL = Y
	bM = aE
	aN = S
	aO = T
	aP = U
A:
	dX = m.G1
	if dX == 0 {
		goto B
	}
	aQ = p
	ah = bL
	A = bM
C:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
	aX = aQ
E:
	eG = m.G1
	if eG == 0 {
		goto F
	}
	aY = aX
	al = ah
G:
	eH = m.G1
	if eH == 0 {
		goto H
	}
	aZ = aY
I:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(q == 4) != 0 {
		goto J
	}
	v = al
K:
	fv = m.G1
	if fv == 0 {
		goto L
	}
M:
	cj = v
N:
	fy = m.G1
	if fy == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 36
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = cr
	c = cz
	a9 = cs
	ba = ct
	S = cu
	av = cv
	bb = cw
	T = cx
	U = cy
	goto l
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = R
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = Q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 36
	m.StepsLeft = b
	return 0
m:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	q = cG
	goto n
o:
	cI = m.G0
	bc = 16
	bd = cI - bc
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	cJ = *(*int32)(unsafe.Add(a, _consts[38]))
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+28)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+bc)))
	V = cM
	W = cJ
	f = bd
	goto p
q:
	if W != 0 {
		bw = W
		goto u
	}
	X = f + 8
	goto r
s:
	r = 0
	cP = m.G1
	if cP == 2 {
		goto P
	}
	aw = X
	bf = r
	bg = r
	bh = r
	bi = r
	bj = r
Q:
	c0 = m.G1
	if c0 == 2 {
		goto R
	}
	bk = r
S:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	w = bf
	bn = bg
	x = bi
	y = bj
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	ay = w
	az = bn
	aA = y
W:
	df = m.G1
	if df == 0 {
		goto X
	}
	aB = az
	aC = bh
Y:
	di = m.G1
	bt = 0
	if base.B2i32(di == bt)|base.B2i32(bk == bt) != 0 {
		goto Z
	}
aa:
	dl = m.G1
	if dl == 0 {
		goto ab
	}
f:
	dp = m.G1
	if dp == 0 {
		goto ac
	}
b:
	dq = m.G1
	if dq == 0 {
		goto ad
	}
g:
	dB = m.G1
	if dB == 1 {
		J = p
		K = V
		L = X
		N = S
		O = av
		P = T
		Q = U
		R = 0
		goto a
	}
	goto t
P:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aw = cU
	bf = cV
	bg = cW
	bh = cZ
	bi = cX
	bj = cY
	goto Q
ae:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = aC
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 24
	goto g
R:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bk = c6
	goto S
T:
	bl = *(*int32)(unsafe.Add(a, _consts[18]))
	bm = bl + 32
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c9 = *(*int32)(unsafe.Add(a, _consts[38]))
	w = c9
	bn = bm
	x = bl
	y = c8
	goto U
V:
	if w == 0 {
		goto af
	}
	if w != y {
		ax = w
		goto d
	}
	goto b
d:
	bq = x + 45
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	ay = ax
	az = base.B2i32(de != 1)
	aA = bq
	goto W
ag:
	bp = bo + 12
	dc = *(*int32)(unsafe.Add(a, uint32(bp)))
	if y == dc {
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = dd
	goto d
af:
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	bo = *(*int32)(unsafe.Add(a, uint32(db+28)))
	if bo != 0 {
		goto ag
	}
	if y != 0 {
		ax = 0
		goto d
	}
	goto b
X:
	if az != 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	br = dg + 28
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(dh+24)))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[41]))) = 0
	aB = bs + 88
	aC = br
	goto Y
Z:
	m.StepsLeft = b - 1
	dj = Fn7107(m, aB)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto ae
	}
	goto aa
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+24)))
	m.StepsLeft = b - 1
	Fn5658(m, dn+80)
	a = m.M
	b = m.StepsLeft
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if do != 0 {
		goto ah
	}
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(x+32))) = ay
	goto b
ad:
	bu = x + 36
	dr = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = dr + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	goto g
v:
	aD = V + 160
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	Y = base.B2i32(bx == aD)
	aE = bx
	n = aD
	goto w
x:
	by = dD
	goto y
z:
	bz = Y
	z = aE
	bA = S
	aF = T
	aG = U
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto aj
	}
	g = bz
	h = z
	Z = bA
ak:
	dH = m.G1
	if dH == 0 {
		goto al
	}
	k = g
	aa = Z
	aK = aF
	u = aG
am:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(q == 1) != 0 {
		goto an
	}
	bF = aa
ao:
	dO = m.G1
	if dO == 0 {
		goto ap
	}
	ac = k
	aL = bF
	ad = aK
aq:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(q == 2) != 0 {
		goto ar
	}
as:
	aM = ac
	ae = aL
	af = ad
	ag = u
h:
	dW = m.G1
	if dW == 0 {
		goto at
	}
	bK = aM
au:
	bL = bK
	bM = h
	aN = ae
	aO = af
	aP = ag
	goto A
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	dG = *(*int32)(unsafe.Add(a, uint32(z+12)))
	g = z
	h = dF
	Z = base.B2i32(dG != p)
	goto ak
al:
	if Z != 0 {
		aM = g
		ae = Z
		af = aF
		ag = aG
		goto h
	}
	aH = 4
	aI = g + aH
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h
	*(*int32)(unsafe.Add(a, uint32(h+aH))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	*(*int32)(unsafe.Add(a, uint32(aI))) = c
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(g+bD))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(bC+aH))) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dI = *(*int32)(unsafe.Add(a, uint32(aJ+72)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ+bD)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+200)))
	k = aJ
	aa = dK
	aK = aI
	u = dI
	goto am
an:
	m.StepsLeft = b - 1
	dM = Fn1400(m, u, aa)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dN = m.G1
	if dN == bE {
		J = p
		K = k
		L = h
		N = aa
		O = n
		P = aK
		Q = u
		R = bE
		goto a
	}
	bF = dM
	goto ao
ap:
	bG = k + 52
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	dQ = dP & 191
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bH = dR + 16
	dS = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dS | 2
	ab = *(*int32)(unsafe.Add(a, uint32(k+84)))
	bI = base.B2i32(ab == 0)
	if ab == 0 {
		aM = k
		ae = bI
		af = ab
		ag = u
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k+88)))
	ac = dT
	aL = bI
	ad = ab
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		J = p
		K = ac
		L = h
		N = aL
		O = n
		P = ad
		Q = u
		R = 2
		goto a
	}
	goto as
at:
	bJ = base.B2i32(h != n)
	if h != n {
		bz = bJ
		z = h
		bA = ae
		aF = af
		aG = ag
		goto ai
	}
	bK = bJ
	goto au
B:
	bN = 8
	dY = *(*int32)(unsafe.Add(a, _consts[3]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(dZ+bN)))
	*(*int32)(unsafe.Add(a, uint32(c+bN))) = bO
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = bO
	ah = c + 12
	A = d0
	goto C
D:
	ai = 0
	d2 = m.G1
	if d2 == 2 {
		goto av
	}
	bP = ai
	bQ = ai
	bR = ai
aw:
	ea = m.G1
	if ea == 2 {
		goto ax
	}
	bS = ai
ay:
	eh = m.G1
	if eh == 0 {
		goto az
	}
	aj = bP
	aS = bQ
	aT = bR
aA:
	ek = m.G1
	if ek == 0 {
		goto aB
	}
	B = aj
	ak = aS
aC:
	en = m.G1
	bV = 0
	if base.B2i32(en == bV)|base.B2i32(bS == bV) != 0 {
		goto aD
	}
	aU = ak
aE:
	eq = m.G1
	if eq == 0 {
		goto aF
	}
	bZ = B
aG:
	b0 = bZ
aH:
	ev = m.G1
	if ev == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eF = m.G1
	if eF == 1 {
		J = aQ
		K = ah
		L = A
		N = aN
		O = n
		P = aO
		Q = aP
		R = 3
		goto a
	}
	aX = b1
	goto E
av:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 12
	d6 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bP = d7
	bQ = d9
	bR = d8
	goto aw
aJ:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bW
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	b1 = 0
	goto i
ax:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bS = eg
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, _consts[3]))
	bU = bT + 24
	ei = *(*int32)(unsafe.Add(a, uint32(bU)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+12)))
	aj = ej
	aS = bT
	aT = bU
	goto aA
aB:
	if aj != 0 {
		b0 = aj
		goto aH
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	em = *(*int32)(unsafe.Add(a, _consts[85]))
	B = el
	ak = em
	goto aC
aD:
	bW = 0
	m.StepsLeft = b - 1
	eo = Fn2667(m, ak, bW, 17836944)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aJ
	}
	aU = eo
	goto aE
aF:
	bX = 24
	er = *(*int32)(unsafe.Add(a, uint32(B+bX)))
	C = *(*int32)(unsafe.Add(a, uint32(er+bX)))
	*(*int32)(unsafe.Add(a, uint32(B+132))) = C
	*(*int32)(unsafe.Add(a, uint32(aU+16))) = C
	bY = 12
	*(*int32)(unsafe.Add(a, uint32(C+bY))) = aU
	aV = 0
	m.StepsLeft = b - 1
	Fn7104(m, C+49352, aV, aV, aV)
	a = m.M
	b = m.StepsLeft
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[86]))) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+bY)))
	bZ = eu
	goto aG
aI:
	b1 = b0
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX
	b2 = 2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b2
	aY = base.B2i32(c == A)
	al = b2
	goto G
H:
	if aY != 0 {
		cj = al
		goto N
	}
	eI = *(*int32)(unsafe.Add(a, _consts[87]))
	aZ = eI
	goto I
J:
	a0 = 0
	eK = m.G1
	if eK == 2 {
		goto aK
	}
	o = aZ
	d = 20
	l = 17936640
	b3 = a0
aL:
	eT = m.G1
	if eT == 2 {
		goto aM
	}
	D = a0
aN:
	e0 = m.G1
	if e0 == 0 {
		goto aO
	}
	b5 = a0
	E = b3
aP:
	e1 = m.G1
	if e1 == 0 {
		goto aQ
	}
	F = E
aR:
	e2 = m.G1
	b6 = 0
	if base.B2i32(e2 == b6)|base.B2i32(D == b6) != 0 {
		goto aS
	}
	G = l
aT:
	e5 = m.G1
	if e5 == 0 {
		goto aU
	}
	H = G
	I = F
j:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(D == 1) != 0 {
		goto aV
	}
	an = H
aW:
	fa = m.G1
	if fa != 0 {
		goto aX
	}
	ao = an + 16
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(D == 2) != 0 {
		goto aZ
	}
	a2 = d
a0:
	fe = m.G1
	if fe == 0 {
		goto a1
	}
a2:
	cb = ao
	cc = a2
	a3 = an
	cd = I
a3:
	ff = m.G1
	if ff == 0 {
		goto a4
	}
	ce = cb
	cf = cc
	cg = a3
	ch = cd
a5:
	fg = m.G1
	if fg == 0 {
		goto a6
	}
	a4 = ce
a7:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(D == 3) != 0 {
		goto a8
	}
a9:
	fk = m.G1
	if fk == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fu = m.G1
	if fu == 1 {
		J = aZ
		K = al
		L = A
		N = aN
		O = n
		P = aO
		Q = aP
		R = 4
		goto a
	}
	v = a5
	goto K
aK:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 16
	eO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(am)+12))
	o = eP
	d = eQ
	l = eR
	b3 = eS
	goto aL
c:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = at
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ap
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = as
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	a5 = 0
	goto e
aM:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	D = eZ
	goto aN
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(l+32)))
	b5 = base.B2i32(b4&2 == 0)
	E = b4
	goto aP
aQ:
	if b5 != 0 {
		H = l
		I = E
		goto j
	}
	if E&1 == 0 {
		ce = o
		cf = d
		cg = l
		ch = E
		goto a5
	}
	a1 = d + 16
	if 320 < uint32(a1) {
		H = l
		I = a1
		goto j
	}
	F = a1
	goto aR
aS:
	b7 = 0
	m.StepsLeft = b - 1
	e3 = Fn2668(m, o, 2, b7, l, F)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		ap = o
		aq = d
		ar = l
		as = F
		at = b7
		goto c
	}
	G = e3
	goto aT
aU:
	e6 = base.B2i32(d == 0)
	if d == 0 {
		cb = e6
		cc = d
		a3 = G
		cd = F
		goto a3
	}
	base.MemoryFill(m, G+16, int32(0), d)
	a5 = G
	goto e
aV:
	b8 = 0
	m.StepsLeft = b - 1
	e8 = Fn2668(m, o, b8, b8, H, 20)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	e9 = m.G1
	if e9 == b9 {
		ap = o
		aq = d
		ar = H
		as = I
		at = b9
		goto c
	}
	an = e8
	goto aW
aX:
	ao = o
	goto aY
aZ:
	ca = 1
	m.StepsLeft = b - 1
	fc = Fn2663(m, ca, d)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ca {
		ap = ao
		aq = d
		ar = an
		as = I
		at = 2
		goto c
	}
	a2 = fc
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a2
	goto a2
a4:
	a5 = a3
	goto e
a6:
	fh = *(*int32)(unsafe.Add(a, _consts[13]))
	a4 = fh
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2311(m, a4, 16779167, 0)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		ap = a4
		aq = cf
		ar = cg
		as = ch
		at = 3
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ci = v + 16
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(v+12))))
	if fw&2 == 0 {
		goto bb
	}
	a6 = ci
bc:
	a7 = a6 + 12
	*(*int32)(unsafe.Add(a, uint32(a6+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = a7
	goto M
bb:
	fx = *(*int32)(unsafe.Add(a, uint32(ci)))
	a6 = fx
	goto bc
O:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cj
	fz = *(*int32)(unsafe.Add(a, _consts[38]))
	if fz == 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return base.B2i32(c != A)
bd:
	ck = *(*int32)(unsafe.Add(a, _consts[18]))
	a8 = ck + 36
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = fA - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cl
	*(*int32)(unsafe.Add(a, uint32(f+8))) = cl
	fB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fB == 0 {
		goto bf
	}
bg:
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(ck+32))) = 0
	goto bg
}
func Fn5904(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aw, b, ax, ay, J, az, d, f, K, s, aA, L, g, t, N int32
	var aB, u, O, aC, h, P, Q, i, v, w, aD, j, R, S, k, x int32
	var aE, l, n, y, T, z, U, o, V, W, X, Y, Z, aa, ab, p int32
	var ac, ad, ae, A, af, aF, ag, ah, aG, ai, e, B, aj, q, ak, al int32
	var am, an, ao, C, D, E, F, ap, aq, ar, aH, G, as, H, at, au int32
	var aI, aJ, I int32
	var av, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	r = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ax == r {
		goto i
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(av-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[36])) = 61
	d = 0
m:
	if d == 0 {
		I = r
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	m.StepsLeft = c - 1
	aR = Fn7195(m, b)
	a = m.M
	c = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	if aS+base.I64_extend_i32_s(f) != aR+aT {
		I = r
		goto b
	}
	K = f >> 31
	s = f ^ K - K
	aA = base.I32_div_s(s, int32(3600))
	L = -1
	if 0 <= f {
		goto n
	}
	g = 1
o:
	t = 60
	N = base.I32_div_s(s, t)
	aB = base.I32_rem_s(N, t)
	u = g * aB
	O = s - N*t
	if O == 0 {
		i = u
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aC + O*g
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if 0 <= h {
		goto p
	}
	P = L
	Q = 60
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + h
	i = u + P
c:
	v = g * aA
	if i == 0 {
		k = v
		goto d
	}
	w = l1 + 4
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	j = aD + i
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if j < 0 {
		goto r
	}
	if uint32(j) < 60 {
		k = v
		goto d
	}
	R = -60
	S = 1
s:
	*(*int32)(unsafe.Add(a, uint32(w))) = j + R
	k = v + S
d:
	if k == 0 {
		goto e
	}
	x = l1 + 8
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	l = aE + k
	if l < 0 {
		goto t
	}
	n = l
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	if n <= 23 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = n - 24
	B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aj = B + 1900
	if aj < 0 {
		goto w
	}
	q = aj
x:
	if q&3 != 0 {
		goto y
	}
	ak = 100
	al = base.I32_div_u_s(q, ak)
	if al*ak != q {
		goto z
	}
	am = al & 3
	if am != 0 {
		goto A
	}
	an = 17938872
B:
	if am != 0 {
		goto C
	}
	ao = 365
D:
	C = an
	D = ao
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if D == E {
		goto E
	}
	F = l1 + 12
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = l1 + 16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(C+ar))))
	if ap == aH {
		goto F
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + as
	H = E + as
g:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = H
	at = 1
G:
	au = l1 + 24
	aI = *(*int32)(unsafe.Add(a, uint32(au)))
	aJ = base.I32_rem_s(aI+at, int32(7))
	*(*int32)(unsafe.Add(a, uint32(au))) = aJ
e:
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 16899834
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	I = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return I
i:
	ay = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(ay)
	goto j
k:
	J = 0
	m.StepsLeft = c - 1
	Fn7193(m, l1+32, l1+36, J, l1+40)
	a = m.M
	c = m.StepsLeft
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	az = Fn7192(m, av+aK, l1)
	a = m.M
	c = m.StepsLeft
	if J <= az {
		d = l1
		goto m
	}
	goto l
n:
	g = L
	goto o
p:
	if uint32(h) < 60 {
		i = u
		goto c
	}
	P = 1
	Q = -60
	goto q
r:
	R = 60
	S = -1
	goto s
t:
	n = l + 24
	goto u
v:
	if 0 <= l {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if y == 0 {
		goto H
	}
	Y = l1 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 1 {
		goto I
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z - ai
	e = y - ai
a:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = e
	at = 6
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 47244640287
	T = l1 + 20
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = z - 1
	U = z + 1899
	if U < 0 {
		goto J
	}
	o = U
K:
	if o&3 == 0 {
		goto L
	}
M:
	e = 364
	goto a
J:
	o = -1899 - z
	goto K
L:
	V = 365
	W = 100
	X = base.I32_div_u_s(o, W)
	if o != X*W {
		e = V
		goto a
	}
	if X&3 == 0 {
		e = V
		goto a
	}
	goto M
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = aa + 1900
	if ab < 0 {
		goto N
	}
	p = ab
O:
	if p&3 == 0 {
		goto P
	}
Q:
	A = 17938884
h:
	af = l1 + 16
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	ah = aF - ag
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	aG = int32(*(*int8)(unsafe.Add(a, uint32(ah+A))))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = aG
	e = y - ag
	goto a
N:
	p = -1900 - aa
	goto O
P:
	ac = 17938872
	ad = 100
	ae = base.I32_div_u_s(p, ad)
	if p != ae*ad {
		A = ac
		goto h
	}
	if ae&3 == 0 {
		A = ac
		goto h
	}
	goto Q
w:
	q = -1900 - B
	goto x
y:
	C = 17938884
	D = 364
	goto f
z:
	C = 17938872
	D = 365
	goto f
A:
	an = 17938884
	goto B
C:
	ao = 364
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = B + 1
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 1
	H = 0
	goto g
F:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + G
	H = E + G
	goto g
}
func Fn5964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ca, cb, cc, cd, ce, x, cf, cg, ch, ci, cj, ck, N, B, al int32
	var o, p, n, cl, cm, cn, co, cp, cq, cr, e, cs, aS, ct, cu, c int32
	var cv, cw, C, aT, cx, aU, cy, cz, cA, cB, cC, aV, cD, cE, O, aW int32
	var cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN, am, cO, aY, cP, cQ, aZ int32
	var cR, cS, cT, cU, cV, cW, cX, a0, cY, cZ, c0, a1, a2, c1, d, c2 int32
	var c3, t, c4, c5, c6, c7, c8, c9, da, db, a3, a4, an, ao, dc, ap int32
	var dd, de, df, dg, dh, aq, di, dj, dk, D, a5, a6, dl, dm, dn, do int32
	var dp, dq, dr, ar, ds, dt, du, P, as, dv, a7, dw, dx, r, dy, dz int32
	var dA, a8, dB, dC, a9, ba, at, bb, dD, bc, bd, be, bf, dE, dF, dG int32
	var dH, dI, dJ, au, dK, dL, dM, bg, dN, bh, s, q, dO, dP, dQ, bi int32
	var dR, dS, bj, E, F, dT, bk, dU, Q, dV, dW, dX, dY, dZ, R, d0 int32
	var d1, d2, d3, S, av, aw, ax, d4, d5, d6, d7, d8, d9, ea, ay, eb int32
	var ec, T, ed, bl, bm, ee, ef, G, eg, eh, ei, ej, az, aA, aB, ek int32
	var el, bn, em, bo, en, bp, bq, br, bs, bt, eo, ep, eq, er, es, et int32
	var U, eu, ev, ew, bu, ex, V, ey, bv, ez, bw, eA, bx, H, I, eB int32
	var by, eC, W, eD, eE, eF, eG, eH, X, eI, eJ, eK, eL, Y, aC, aD int32
	var aE, eM, eN, eO, eP, eQ, eR, eS, aF, eT, eU, Z, eV, bz, bA, eW int32
	var eX, J, eY, eZ, e0, e1, aG, aH, aI, e2, e3, bB, e4, bC, e5, bD int32
	var bE, bF, bG, bH, e6, e7, e8, e9, fa, fb, aa, fc, fd, fe, bI, ff int32
	var ab, fg, fh, bJ, fi, bK, bL, y, K, ac, fj, bM, fk, u, v, fl int32
	var aJ, fm, fn, fo, fp, fq, ad, fr, fs, ft, fu, ae, aK, bN, bO, fv int32
	var fw, fx, fy, fz, fA, fB, bP, fC, fD, fE, aL, aM, fF, bQ, fG, fH int32
	var bR, fI, fJ, fK, fL, fM, fN, fO, af, fP, fQ, fR, bS, fS, z, fT int32
	var fU, fV, fW, fX, fY, ag, L, fZ, aN, f0, f1, f2, f3, f4, ah, f5 int32
	var f6, f7, f8, ai, aO, bT, bU, f9, ga, gb, gc, gd, ge, gf, bV, gg int32
	var gh, gi, aP, aQ, gj, bW, gk, gl, bX, gm, gn, gp, gq, gr, gs, gt int32
	var aj, gu, gv, gw, bY, gx, ak, gy, gz, bZ, b0, b1, b2, b3, gA, b4 int32
	var b5, b6, b7, b8, b9, gB, gC, aR, gD, gE, gF, f, g, h, i, j int32
	var k, l, gG, gH, gI, gJ, gK, gL, A, gM, gN, gO int32
	w = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	N = l0
	B = w
	al = w
	o = w
	p = w
	n = w
m:
	cl = m.G1
	if cl == 2 {
		goto n
	}
	e = w
o:
	cs = m.G1
	aS = 0
	if base.B2i32(cs == aS)|base.B2i32(e == aS) != 0 {
		goto p
	}
	c = al
q:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto r
	}
	C = base.B2i32(c == 0)
s:
	if C != 0 {
		goto t
	}
	aT = 1
u:
	if aT != 0 {
		goto v
	}
	b4 = C
	b5 = B
	b6 = c
	b7 = o
	b8 = p
	b9 = n
w:
	gB = m.G1
	if gB == 0 {
		goto x
	}
	aR = b4
y:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 13) != 0 {
		goto z
	}
A:
	gF = m.G1
	if gF == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	cg = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+4))
	N = cf
	B = ck
	al = cg
	o = ch
	p = ci
	n = cj
	goto m
a:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = l
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 24
	m.StepsLeft = b
	return 0
n:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	e = cr
	goto o
p:
	m.StepsLeft = b - 1
	ct = Fn2338(m, N, 17939312)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		f = N
		g = B
		h = al
		i = o
		j = p
		k = n
		l = 0
		goto a
	}
	c = ct
	goto q
r:
	C = N
	goto s
t:
	aT = cv
	goto u
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	d = C
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	t = B
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ao = o
H:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	bh = t
J:
	s = ao
	q = bh
b:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	E = q
	F = s
P:
	dT = m.G1
	if F != 0 {
		goto Q
	}
	bk = 1
R:
	if bk != 0 {
		goto S
	}
	bw = E
T:
	eA = m.G1
	if eA == 0 {
		goto U
	}
	H = bw
	I = F
V:
	eB = m.G1
	if I != 0 {
		goto W
	}
	by = 1
X:
	if by != 0 {
		goto Y
	}
	bJ = H
Z:
	fi = m.G1
	if fi == 0 {
		goto aa
	}
	y = bJ
	K = I
	ac = p
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	u = ac
	v = n
ad:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
	z = K
af:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 10) != 0 {
		goto ag
	}
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	ag = y
	L = c
aj:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 11) != 0 {
		goto ak
	}
	ak = ag
al:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 12) != 0 {
		goto am
	}
an:
	bZ = ak
	b0 = L
	b1 = z
	b2 = u
	b3 = v
ao:
	gA = m.G1
	if gA == 0 {
		goto ap
	}
	b4 = d
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	goto w
C:
	aU = 0
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	O = 5
	aW = aU
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	aX = aU
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	am = aW
av:
	cO = m.G1
	aY = 0
	if base.B2i32(cO == aY)|base.B2i32(aX == aY) != 0 {
		goto aw
	}
	aZ = O
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		f = C
		g = B
		h = c
		i = o
		j = p
		k = n
		l = a2
		goto a
	}
	d = a1
	goto D
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	O = cD
	aW = cE
	goto ar
az:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = O
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = am
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 8
	a1 = 0
	goto c
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aX = cL
	goto at
au:
	cN = *(*int32)(unsafe.Add(a, _consts[31]))
	am = cN
	goto av
aw:
	m.StepsLeft = b - 1
	cP = Fn1386(m, am, O)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto az
	}
	aZ = cP
	goto ax
ay:
	a1 = aZ
	goto c
E:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	t = c3
	goto F
G:
	switch t {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	default:
	}
	a3 = 1
	a4 = 0
	an = base.B2i32(t+1073741824 < a4)
	if an == a4 {
		s = an
		q = t<<(uint(a3)%32) | a3
		goto b
	}
	ao = an
	goto H
aF:
	db = *(*int32)(unsafe.Add(a, _consts[89]))
	s = o
	q = db
	goto b
aE:
	da = *(*int32)(unsafe.Add(a, _consts[90]))
	s = o
	q = da
	goto b
aD:
	c9 = *(*int32)(unsafe.Add(a, _consts[91]))
	s = o
	q = c9
	goto b
aC:
	c8 = *(*int32)(unsafe.Add(a, _consts[92]))
	s = o
	q = c8
	goto b
aB:
	c7 = *(*int32)(unsafe.Add(a, _consts[93]))
	s = o
	q = c7
	goto b
aG:
	c6 = *(*int32)(unsafe.Add(a, _consts[94]))
	s = o
	q = c6
	goto b
aA:
	c5 = *(*int32)(unsafe.Add(a, _consts[95]))
	s = o
	q = c5
	goto b
I:
	ap = 0
	dd = m.G1
	if dd == 2 {
		goto aH
	}
	D = t
	a5 = ap
	a6 = ap
aI:
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	ar = ap
aK:
	ds = m.G1
	if ds == 0 {
		goto aL
	}
	P = a5
	as = a6
aM:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(ar == a7) != 0 {
		goto aN
	}
	r = P
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
aQ:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ar == 1) != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dN = m.G1
	if dN == 1 {
		f = d
		g = t
		h = c
		i = ao
		j = p
		k = n
		l = 2
		goto a
	}
	bh = bg
	goto J
aH:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(aq)))
	dj = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D = di
	a5 = dk
	a6 = dj
	goto aI
e:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bf
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	bg = 0
	goto d
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ar = dr
	goto aK
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[33]))
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	P = du
	as = dt
	goto aM
aN:
	m.StepsLeft = b - 1
	dw = Fn2662(m, P, as, 10, 20)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		be = P
		bf = 0
		goto e
	}
	r = dw
	goto aO
aP:
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = dz&-253953 | 57344
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn6011(m, r)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dB = m.G1
	if dB == a8 {
		be = r
		bf = a8
		goto e
	}
	goto aS
aT:
	a9 = D >> 31
	ba = a9 ^ D - a9
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if at&16384 != 0 {
		goto aU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ba
	bc = at
	bd = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = bd
	if D < 0 {
		goto aW
	}
aX:
	bg = r
	goto d
aU:
	bb = at&-229377 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	bc = bb
	bd = ba
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc & -8193
	goto aX
K:
	m.StepsLeft = b - 1
	Fn1398(m, d, 0, q)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		f = d
		g = q
		h = c
		i = s
		j = p
		k = n
		l = 3
		goto a
	}
	goto L
M:
	bi = 4
	m.StepsLeft = b - 1
	Fn1398(m, d, bi, 2)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = d
		g = q
		h = c
		i = s
		j = p
		k = n
		l = bi
		goto a
	}
	goto N
O:
	bj = *(*int32)(unsafe.Add(a, uint32(c+76)))
	E = bj
	F = base.B2i32(bj == 0)
	goto P
Q:
	bk = dT
	goto R
S:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 5) != 0 {
		goto aY
	}
	V = E
aZ:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto a0
	}
a1:
	bw = V
	goto T
aY:
	Q = 0
	dV = m.G1
	if dV == 2 {
		goto a2
	}
	S = E
	av = Q
	aw = Q
	ax = Q
a3:
	d4 = m.G1
	if d4 == 2 {
		goto a4
	}
	ay = Q
a5:
	eb = m.G1
	if eb == 0 {
		goto a6
	}
	T = S
a7:
	ed = m.G1
	bl = 0
	if base.B2i32(ed == bl)|base.B2i32(ay == bl) != 0 {
		goto a8
	}
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	G = T
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	az = av
	aA = aw
	aB = ax
bd:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ay == 1) != 0 {
		goto be
	}
	bo = G
bf:
	en = m.G1
	if en == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ex = m.G1
	if ex == 1 {
		f = d
		g = E
		h = c
		i = F
		j = p
		k = n
		l = 5
		goto a
	}
	V = bu
	goto aZ
a2:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = d0
	av = d3
	aw = d1
	ax = d2
	goto a3
g:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bt
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bq
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	bu = 0
	goto f
a4:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ay = ea
	goto a5
a6:
	if S != 0 {
		G = S
		goto bb
	}
	ec = *(*int32)(unsafe.Add(a, _consts[17]))
	T = ec
	goto a7
a8:
	bm = 0
	m.StepsLeft = b - 1
	Fn2311(m, T, 16826484, bm)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bp = T
		bq = av
		br = aw
		bs = ax
		bt = bm
		goto g
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	ei = Fn7293(m, G)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, _consts[39]))
	az = ei
	aA = ej
	aB = eh
	goto bd
be:
	m.StepsLeft = b - 1
	el = Fn5236(m, aB, G, az, aA)
	a = m.M
	b = m.StepsLeft
	bn = 1
	em = m.G1
	if em == bn {
		bp = G
		bq = az
		br = aA
		bs = aB
		bt = bn
		goto g
	}
	bo = el
	goto bf
bg:
	bu = bo
	goto f
a0:
	bv = 1
	m.StepsLeft = b - 1
	Fn1398(m, d, bv, V)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bv {
		f = d
		g = V
		h = c
		i = F
		j = p
		k = n
		l = 6
		goto a
	}
	goto a1
U:
	bx = *(*int32)(unsafe.Add(a, uint32(c+80)))
	H = bx
	I = base.B2i32(bx == 0)
	goto V
W:
	by = eB
	goto X
Y:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto bh
	}
	ab = H
bi:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto bj
	}
bk:
	bJ = ab
	goto Z
bh:
	W = 0
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	Y = H
	aC = W
	aD = W
	aE = W
bm:
	eM = m.G1
	if eM == 2 {
		goto bn
	}
	aF = W
bo:
	eT = m.G1
	if eT == 0 {
		goto bp
	}
	Z = Y
bq:
	eV = m.G1
	bz = 0
	if base.B2i32(eV == bz)|base.B2i32(aF == bz) != 0 {
		goto br
	}
bs:
	eX = m.G1
	if eX == 0 {
		goto bt
	}
	J = Z
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	aG = aC
	aH = aD
	aI = aE
bw:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aF == 1) != 0 {
		goto bx
	}
	bC = J
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ff = m.G1
	if ff == 1 {
		f = d
		g = H
		h = c
		i = I
		j = p
		k = n
		l = 7
		goto a
	}
	ab = bI
	goto bi
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = eI
	aC = eL
	aD = eJ
	aE = eK
	goto bm
i:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bH
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bE
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	bI = 0
	goto h
bn:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aF = eS
	goto bo
bp:
	if Y != 0 {
		J = Y
		goto bu
	}
	eU = *(*int32)(unsafe.Add(a, _consts[17]))
	Z = eU
	goto bq
br:
	bA = 0
	m.StepsLeft = b - 1
	Fn2311(m, Z, 16826484, bA)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bD = Z
		bE = aC
		bF = aD
		bG = aE
		bH = bA
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	eZ = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	e0 = Fn7293(m, J)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, _consts[39]))
	aG = e0
	aH = e1
	aI = eZ
	goto bw
bx:
	m.StepsLeft = b - 1
	e3 = Fn5236(m, aI, J, aG, aH)
	a = m.M
	b = m.StepsLeft
	bB = 1
	e4 = m.G1
	if e4 == bB {
		bD = J
		bE = aG
		bF = aH
		bG = aI
		bH = bB
		goto i
	}
	bC = e3
	goto by
bz:
	bI = bC
	goto h
bj:
	m.StepsLeft = b - 1
	Fn1398(m, d, 2, ab)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = d
		g = ab
		h = c
		i = I
		j = p
		k = n
		l = 8
		goto a
	}
	goto bk
aa:
	bK = c + 84
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	y = bK
	K = bL
	ac = base.B2i32(bL == 0)
	goto ab
ac:
	if ac != 0 {
		bZ = y
		b0 = c
		b1 = K
		b2 = ac
		b3 = n
		goto ao
	}
	bM = c + 88
	fk = *(*int32)(unsafe.Add(a, uint32(bM)))
	u = bM
	v = fk
	goto ad
ae:
	aJ = 0
	fm = m.G1
	if fm == 2 {
		goto bA
	}
	ae = K
	aK = v
	bN = aJ
	bO = aJ
bB:
	fv = m.G1
	if fv == 2 {
		goto bC
	}
	bP = aJ
bD:
	fC = m.G1
	if fC == 0 {
		goto bE
	}
	aL = bN
	aM = bO
bF:
	fF = m.G1
	bQ = 0
	if base.B2i32(fF == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bG
	}
	bR = ae
bH:
	fI = m.G1
	if fI == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fS = m.G1
	if fS == 1 {
		f = d
		g = y
		h = c
		i = K
		j = u
		k = v
		l = 9
		goto a
	}
	z = bS
	goto af
bA:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(ad)))
	fs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fr
	aK = fs
	bN = fu
	bO = ft
	goto bB
bJ:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aL
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 16
	bS = 0
	goto j
bC:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	bP = fB
	goto bD
bE:
	fD = *(*int32)(unsafe.Add(a, _consts[39]))
	fE = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = fE
	aM = fD
	goto bF
bG:
	m.StepsLeft = b - 1
	fG = Fn5236(m, aL, ae, aK, aM)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		goto bJ
	}
	bR = fG
	goto bH
bI:
	bS = bR
	goto j
ag:
	m.StepsLeft = b - 1
	Fn1398(m, d, 3, z)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		f = d
		g = y
		h = c
		i = z
		j = u
		k = v
		l = 10
		goto a
	}
	goto ah
ai:
	fW = *(*int32)(unsafe.Add(a, uint32(c+92)))
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	fY = *(*int32)(unsafe.Add(a, uint32(u)))
	ag = fX + fY
	L = fW
	goto aj
ak:
	aN = 0
	f0 = m.G1
	if f0 == 2 {
		goto bK
	}
	ai = ag
	aO = L
	bT = aN
	bU = aN
bL:
	f9 = m.G1
	if f9 == 2 {
		goto bM
	}
	bV = aN
bN:
	gg = m.G1
	if gg == 0 {
		goto bO
	}
	aP = bT
	aQ = bU
bP:
	gj = m.G1
	bW = 0
	if base.B2i32(gj == bW)|base.B2i32(bV == bW) != 0 {
		goto bQ
	}
	bX = ai
bR:
	gm = m.G1
	if gm == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gx = m.G1
	if gx == 1 {
		f = d
		g = ag
		h = L
		i = z
		j = u
		k = v
		l = 11
		goto a
	}
	ak = bY
	goto al
bK:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 16
	f4 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = f5
	aO = f6
	bT = f8
	bU = f7
	goto bL
bT:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	bY = 0
	goto k
bM:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bV = gf
	goto bN
bO:
	gh = *(*int32)(unsafe.Add(a, _consts[39]))
	gi = *(*int32)(unsafe.Add(a, _consts[14]))
	aP = gi
	aQ = gh
	goto bP
bQ:
	m.StepsLeft = b - 1
	gk = Fn5236(m, aP, ai, aO, aQ)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bT
	}
	bX = gk
	goto bR
bS:
	bY = bX
	goto k
am:
	m.StepsLeft = b - 1
	Fn1398(m, d, 4, ak)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		f = d
		g = ak
		h = L
		i = z
		j = u
		k = v
		l = 12
		goto a
	}
	goto an
ap:
	m.StepsLeft = b
	return d
x:
	gC = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = gC
	goto y
z:
	m.StepsLeft = b - 1
	Fn2311(m, aR, 16812437, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		f = aR
		g = b5
		h = b6
		i = b7
		j = b8
		k = b9
		l = 13
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aS, aT, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, aq, F, h, P, Q, R, ac, ar, as, S, G, at, a9 int32
	var ba, bb, bc, bd, be, bf, l, bg, bh, au, bi, bj, ad, bk, bl, bm int32
	var bn, bo, H, I, y, n, ae, bp, bq, c, br, av, bs, bt, g, bu int32
	var aw, J, ax, ay, af, ag, T, bv, az, ah, i, ai, U, bw, bx, aA int32
	var by, d, bz, V, bA, W, aj, aB, bB, bC, X, ak, bD, bE, bF, j int32
	var bG, aC, bH, bI, bJ, K, L, bK, bL, bM, Y, bN, aD, N, z, A int32
	var bO, al, am, aE, aF, bP, aG, o, Z, aa, B, bQ, aH, O, C, D int32
	var E, bR, aI, bS, bT, bU, an, bV, ab, bW, bX, bY, aJ, ao, bZ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, b0, b1, ap, b2, b3, b4, p, q, r int32
	var s, t, u, v, w, x, b5, b6, b7, b8, b9, ca, f, cb, cc, cd int32
	k = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	aq = l0
	F = l1
	h = l2
	P = l3
	Q = l4
	R = k
	ac = k
	ar = k
	as = k
	S = k
	G = k
	at = k
g:
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	l = k
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	H = aq
	I = F
	y = ar
	n = as
	ae = at
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	c = ac
m:
	br = m.G1
	av = 0
	if base.B2i32(br == av)|base.B2i32(l == av) != 0 {
		goto n
	}
	g = S
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	af = H
	ag = I
	T = R
q:
	bv = m.G1
	if T != 0 {
		goto r
	}
	az = 1
s:
	if az == 0 {
		o = af
		Z = ag
		aa = T
		B = G
		goto d
	}
	ah = af
	i = ag
	ai = T
	U = G
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	d = ai
v:
	bz = m.G1
	if bz != 0 {
		goto w
	}
	V = base.B2i32(d == 0)
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
	X = V
	ak = U
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	j = X
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	K = d
	L = ak
D:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
	Y = j
F:
	bN = m.G1
	if Y != 0 {
		goto G
	}
	aD = 1
H:
	if aD == 0 {
		o = Y
		Z = i
		aa = K
		B = L
		goto d
	}
	N = Y
	z = K
	A = L
b:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	aE = N
	aF = i
J:
	bP = m.G1
	if bP != 0 {
		goto K
	}
	aG = 0
L:
	o = aG
	Z = aF
	aa = z
	B = A
d:
	bQ = m.G1
	if bQ == 0 {
		goto M
	}
	O = Z
	C = h
	D = aa
	E = n
N:
	bR = m.G1
	if o != 0 {
		goto O
	}
	aI = 1
P:
	if aI != 0 {
		goto Q
	}
	ab = O
R:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	aJ = ab
T:
	ao = aJ
U:
	bZ = m.G1
	if bZ == 0 {
		goto V
	}
	aK = o
	aL = ao
	aM = C
	aN = D
	aO = c
	aP = E
	aQ = g
	aR = B
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	ap = aK
Y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 6) != 0 {
		goto Z
	}
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 48
	aW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = aX
	F = a8
	h = aY
	P = aZ
	Q = a0
	R = a1
	ac = a2
	ar = a3
	as = a4
	S = a5
	G = a6
	at = a7
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = b
	return 0
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = bf
	goto i
j:
	bh = m.G0
	au = bh - 16
	m.G0 = au
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bi&32 != 0 {
		goto ac
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ad = bj
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, _consts[3]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	m.StepsLeft = b - 1
	bo = Fn6141(m, bn)
	a = m.M
	b = m.StepsLeft
	H = base.B2i32(h <= 0)
	I = bl
	y = au
	n = bk
	ae = bo
	goto k
ac:
	ad = F + 8
	goto ad
l:
	if H != 0 {
		aK = H
		aL = I
		aM = h
		aN = R
		aO = ac
		aP = n
		aQ = S
		aR = G
		goto W
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	c = bq
	goto m
n:
	m.StepsLeft = b - 1
	bs = Fn5575(m, I)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = H
		q = I
		r = h
		s = R
		t = c
		u = n
		v = S
		w = G
		x = 0
		goto a
	}
	g = bs
	goto o
p:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	J = c + 4
c:
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = 0
	af = ay
	ag = ax
	T = base.B2i32(ax == ay)
	goto q
e:
	switch c {
	case 0:
		J = 18598476
		goto c
	default:
	case 2:
		goto ae
	case 6:
		goto af
	}
	if c&1 != 0 {
		goto ag
	}
	aw = 18599684
ah:
	J = aw
	goto c
af:
	J = 18598472
	goto c
ae:
	J = 18598468
	goto c
ag:
	aw = 18598396
	goto ah
r:
	az = bv
	goto s
u:
	m.StepsLeft = b - 1
	bx = Fn6161(m, i, g, 0)
	a = m.M
	b = m.StepsLeft
	aA = 1
	by = m.G1
	if by == aA {
		p = ah
		q = i
		r = h
		s = ai
		t = c
		u = n
		v = g
		w = U
		x = aA
		goto a
	}
	d = bx
	goto v
w:
	V = ah
	goto x
y:
	if V != 0 {
		N = V
		z = d
		A = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = base.B2i32(W == 0)
	if W == 0 {
		N = W
		z = d
		A = aj
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bB = base.B2i32(aB&15 == 7)
	if aB&15 == 7 {
		N = bB
		z = d
		A = aj
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bC
	X = y + 12
	ak = aj
	goto z
A:
	m.StepsLeft = b - 1
	bE = Fn6239(m, n, d, X)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		p = X
		q = i
		r = h
		s = d
		t = c
		u = n
		v = g
		w = ak
		x = 2
		goto a
	}
	j = bE
	goto B
C:
	aC = base.B2i32(j == 0)
	if j == 0 {
		N = j
		z = d
		A = aC
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bH != 0 {
		o = j
		Z = i
		aa = d
		B = aC
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	K = bJ
	L = bI
	goto D
E:
	m.StepsLeft = b - 1
	bL = Fn6167(m, j, K, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		p = j
		q = i
		r = h
		s = K
		t = c
		u = n
		v = g
		w = L
		x = 3
		goto a
	}
	Y = bL
	goto F
G:
	aD = bN
	goto H
I:
	al = i + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		ah = al
		i = am
		ai = z
		U = A
		goto t
	}
	aE = al
	aF = am
	goto J
K:
	aG = aE
	goto L
M:
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q != 2 {
		goto ai
	}
aj:
	O = aH
	C = P + 4
	D = h - 1
	E = base.B2i32(ae != 0)
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(aH - -64))) = Q
	goto aj
O:
	aI = bR
	goto P
Q:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 4) != 0 {
		goto ak
	}
	an = O
al:
	bV = m.G1
	if bV == 0 {
		ao = an
		goto U
	}
	ab = an
	goto R
ak:
	m.StepsLeft = b - 1
	bT = Fn6282(m, O, c, g, D, C, 0, E)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		p = o
		q = O
		r = C
		s = D
		t = c
		u = E
		v = g
		w = B
		x = 4
		goto a
	}
	an = bT
	goto al
S:
	m.StepsLeft = b - 1
	bX = Fn6191(m, ab, c, g, D, C, o, E)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = o
		q = ab
		r = C
		s = D
		t = c
		u = E
		v = g
		w = B
		x = 5
		goto a
	}
	aJ = bX
	goto T
V:
	m.G0 = y + 16
	m.StepsLeft = b
	return ao
X:
	b1 = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = b1
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2311(m, ap, 16826466, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		p = ap
		q = aL
		r = aM
		s = aN
		t = aO
		u = aP
		v = aQ
		w = aR
		x = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6249(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cg, ch, ci, cj, ck, B, cl, cm, cn, co, d, c, a2, a3, cp int32
	var cq, cr, cs, ct, cu, cv, j, cw, cx, a4, t, i, cy, a5, cz, a6 int32
	var cA, cB, u, cC, cD, a7, W, X, cE, a8, cF, cG, cH, cI, cJ, a9 int32
	var cK, cL, v, ba, cM, cN, cO, cP, cQ, cR, cS, bb, cT, bc, C, Y int32
	var cU, bd, be, cV, cW, D, cX, bf, cY, cZ, Z, c0, c1, c2, c3, c4 int32
	var c5, bg, c6, c7, c8, bh, bi, c9, E, da, db, F, dc, dd, de, df int32
	var dg, w, dh, di, dj, dk, dl, G, x, bj, bk, bl, dm, dn, do, dp int32
	var dq, dr, ds, aa, dt, du, bm, dv, dw, p, ab, dx, dy, dz, H, ac int32
	var dA, bn, bo, dB, dC, ad, dD, dE, dF, ae, af, ag, dG, ah, dH, dI int32
	var dJ, bp, bq, br, bs, dK, dL, dM, dN, dO, dP, y, dQ, dR, dS, dT int32
	var I, dU, ai, bt, bu, aj, bv, J, ak, bw, bx, al, by, bz, am, bA int32
	var bB, an, bC, bD, dV, ao, ap, aq, ar, bE, as, at, bF, bG, dW, au int32
	var av, aw, bH, bI, ax, bJ, K, ay, bK, bL, az, bM, bN, aA, bO, bP int32
	var aB, bQ, bR, dX, aC, aD, aE, z, bS, aF, q, dY, aG, aH, bT, bU int32
	var bV, aI, dZ, bW, bX, d0, d1, aJ, d2, d3, d4, aK, d5, bY, d6, d7 int32
	var aL, aM, L, N, O, d8, aN, d9, ea, bZ, eb, b0, aO, aP, ec, ed int32
	var P, ee, ef, eg, e, f, g, eh, ei, ej, ek, el, em, en, eo, A int32
	var ep, eq, er, es, et, eu, ev, b1, ew, b2, Q, ex, b3, b4, ey, ez int32
	var b5, eA, eB, eC, eD, eE, eF, b6, eG, eH, eI, eJ, eK, b7, eL, aQ int32
	var eM, b8, eN, eO, eP, eQ, eR, aR, eS, eT, eU, h, aS, b9, eV, eW int32
	var eX, eY, eZ, e0, e1, R, e2, S, e3, ca, aT, aU, e4, cb, cc, aV int32
	var e5, cd, e6, e7, T, e8, r, s, e9, fa, ce, fb, cf, aW, aX, fc int32
	var fd, fe, aY, aZ, a0, ff, fg, fh, fi, fj, fk, a1, fl, fm, fn, fo int32
	var fp, k, l, n, o, fq, fr, fs, ft, fu, fv, U, fw, fx, fy int32
	_ = dH
	V = 0
	cg = m.G1
	if cg == 2 {
		goto q
	}
	d = l0
	c = l1
	a2 = V
	a3 = V
r:
	cp = m.G1
	if cp == 2 {
		goto s
	}
	j = V
t:
	cw = m.G1
	if cw == 0 {
		goto u
	}
	t = a2
	i = a3
v:
	cy = m.G1
	if t != 0 {
		goto w
	}
	a5 = 1
x:
	if a5 != 0 {
		goto y
	}
	b0 = d
	aO = c
	aP = t
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	P = b0
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 6) != 0 {
		goto C
	}
D:
	eg = m.G1
	if eg == 0 {
		goto E
	}
	e = P
	f = aO
	g = aP
a:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(j == 7) != 0 {
		goto F
	}
	aQ = f
G:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 8) != 0 {
		goto H
	}
I:
	fp = m.G1
	if fp == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	co = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = cl
	c = co
	a2 = cm
	a3 = cn
	goto r
b:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = o
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = i
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 16
	m.StepsLeft = b
	return
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	j = cv
	goto t
u:
	cx = m.G0
	a4 = cx - 16
	m.G0 = a4
	t = base.B2i32(d == 2)
	i = a4
	goto v
w:
	a5 = cy
	goto x
y:
	cz = m.G1
	a6 = 0
	if base.B2i32(cz == a6)|base.B2i32(j == a6) != 0 {
		goto K
	}
L:
	cB = m.G1
	if cB != 0 {
		goto M
	}
	u = c - 2833
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
	X = u
P:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 1) != 0 {
		goto Q
	}
	E = X
R:
	da = m.G1
	if da == 0 {
		goto S
	}
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 2) != 0 {
		goto U
	}
V:
	I = E
e:
	dU = m.G1
	if dU == 0 {
		goto W
	}
	aI = I
X:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 3) != 0 {
		goto Y
	}
	aJ = aI
Z:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 4) != 0 {
		goto aa
	}
	aK = c
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	L = d
	N = aK
	O = aJ
ad:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 5) != 0 {
		goto ae
	}
	bZ = L
af:
	eb = m.G1
	if eb == 0 {
		goto ag
	}
	b0 = bZ
	aO = N
	aP = O
	goto z
K:
	m.StepsLeft = b - 1
	Fn2443(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = d
		l = c
		n = t
		o = 0
		goto b
	}
	goto L
M:
	u = t
	goto N
O:
	switch u {
	case 0, 16:
		W = u
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		I = u
		goto e
	default:
	}
	cD = base.B2i32(c == 3169)
	if c == 3169 {
		W = cD
		goto f
	}
	a7 = base.B2i32(c != 3137)
	if c != 3137 {
		I = a7
		goto e
	}
	W = a7
f:
	X = W
	goto P
Q:
	a8 = 0
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	v = c
	ba = a8
ai:
	cM = m.G1
	if cM == 2 {
		goto aj
	}
	bb = a8
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	C = v
	Y = ba
am:
	cU = m.G1
	bd = 0
	if base.B2i32(cU == bd)|base.B2i32(bb == bd) != 0 {
		goto an
	}
	D = C
ao:
	cX = m.G1
	if cX == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	c9 = m.G1
	if c9 == bi {
		k = d
		l = c
		n = X
		o = bi
		goto b
	}
	E = bh
	goto R
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a9)))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	v = cK
	ba = cL
	goto ai
aq:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = be
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = C
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = Y
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	bh = 0
	goto g
aj:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bb = cS
	goto ak
al:
	if 170 < uint32(v) {
		goto ar
	}
	bc = v
as:
	C = bc
	Y = 0
	goto am
ar:
	bc = int32(uint32(v) >> 4)
	goto as
an:
	be = 0
	m.StepsLeft = b - 1
	cV = Fn5573(m, C, be)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aq
	}
	D = cV
	goto ao
ap:
	if D == 0 {
		Z = Y
		goto h
	}
	bf = D + 12
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if cY&32 == 0 {
		Z = bf
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	Z = cZ
h:
	bh = Z
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	goto T
U:
	F = 0
	dc = m.G1
	if dc == 2 {
		goto at
	}
	G = 16799418
	x = i
	bj = F
	bk = F
	bl = F
au:
	dm = m.G1
	if dm == 2 {
		goto av
	}
	aa = F
aw:
	dt = m.G1
	if dt == 0 {
		goto ax
	}
	p = bj
	ab = bk
ay:
	dx = m.G1
	if dx == 0 {
		goto az
	}
	H = ab
	ac = bl
aA:
	dA = m.G1
	bn = 0
	if base.B2i32(dA == bn)|base.B2i32(aa == bn) != 0 {
		goto aB
	}
	ad = x
aC:
	dD = m.G1
	if dD == 0 {
		goto aD
	}
	ae = G
	af = ad
	ag = H
aE:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(aa == 1) != 0 {
		goto aF
	}
i:
	dJ = m.G1
	if dJ == 0 {
		goto aG
	}
j:
	dT = m.G1
	if dT == 1 {
		k = d
		l = c
		n = E
		o = 2
		goto b
	}
	goto V
at:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	di = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	G = dh
	x = dl
	bj = di
	bk = dj
	bl = dk
	goto au
k:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bs
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ac
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	goto j
av:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	aa = ds
	goto aw
ax:
	du = m.G0
	bm = du - 16
	m.G0 = bm
	m.StepsLeft = b - 1
	dv = Fn6413(m)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	p = bm
	ab = base.B2i32(dw == 2)
	goto ay
az:
	if ab != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = x
	m.StepsLeft = b - 1
	dy = Fn6351(m, p+8)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	H = dy
	ac = dz
	goto aA
aB:
	bo = 0
	m.StepsLeft = b - 1
	dB = Fn2318(m, bo, H, ac, G, x)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bp = G
		bq = x
		br = H
		bs = bo
		goto k
	}
	ad = dB
	goto aC
aD:
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ad
	dF = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = dE
	af = dF
	ag = p + 12
	goto aE
aF:
	ah = 1
	m.StepsLeft = b - 1
	dH = Fn6250(m, ae, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == ah {
		bp = ae
		bq = af
		br = ag
		bs = ah
		goto k
	}
	goto i
aG:
	m.G0 = p + 16
	goto j
W:
	if d == 0 {
		e = d
		f = c
		g = I
		goto a
	}
	ai = d
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 12
	bu = *(*int32)(unsafe.Add(a, uint32(ai+bt)))
	aj = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv <= aj {
		ao = aj
		goto l
	}
	if 170 < uint32(c) {
		goto aI
	}
	J = c
aJ:
	ak = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = 1
	bx = bv - bw
	al = J & bx
	by = *(*int32)(unsafe.Add(a, uint32(ak+al<<3)))
	if J != int32(uint32(by)>>(uint(bw)%32)) {
		goto aK
	}
	bD = al
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(ak+bD<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(i+bt))) = dV
	ao = 1
l:
	if ao != 0 {
		goto aM
	}
aN:
	aq = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if aq != 0 {
		ai = aq
		goto aH
	}
	e = d
	f = c
	g = aq
	goto a
aO:
	ar = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bE&15 != 11 {
		q = ar
		goto m
	}
	as = ar
	at = ap
	bF = bE
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF&15 != 11 {
		q = as
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if bG == 0 {
		goto aQ
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	if aF == 0 {
		e = d
		f = c
		g = aF
		goto a
	}
	q = aF
m:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch dY&15 - 7 {
	case 0:
		e = d
		f = c
		g = q
		goto a
	default:
		bV = q
	case 4:
		goto aR
	}
aS:
	aI = bV
	goto X
aI:
	J = int32(uint32(c) >> 4)
	goto aJ
aK:
	bz = al
	am = 1
	bA = by
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&1 == 0 {
		ao = aj
		goto l
	}
	bB = 1
	an = (bz + am) & bx
	bC = *(*int32)(unsafe.Add(a, uint32(ak+an<<3)))
	if J != int32(uint32(bC)>>(uint(bB)%32)) {
		bz = an
		am = am + bB
		bA = bC
		goto aT
	}
	bD = an
	goto aL
aM:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ap != 0 {
		goto aO
	}
	goto aN
aQ:
	dW = *(*int32)(unsafe.Add(a, uint32(at+16)))
	au = *(*int32)(unsafe.Add(a, uint32(dW+8)))
	if au == 0 {
		e = d
		f = c
		g = au
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(at+12)))
	aw = au
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = 12
	bI = *(*int32)(unsafe.Add(a, uint32(aw+bH)))
	ax = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ <= ax {
		aC = ax
		goto n
	}
	if 170 < uint32(av) {
		goto aV
	}
	K = av
aW:
	ay = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	bK = 1
	bL = bJ - bK
	az = K & bL
	bM = *(*int32)(unsafe.Add(a, uint32(ay+az<<3)))
	if K != int32(uint32(bM)>>(uint(bK)%32)) {
		goto aX
	}
	bR = az
aY:
	dX = *(*int32)(unsafe.Add(a, uint32(ay+bR<<3+4)))
	*(*int32)(unsafe.Add(a, uint32(i+bH))) = dX
	aC = 1
n:
	if aC != 0 {
		goto aZ
	}
a0:
	aE = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if aE != 0 {
		aw = aE
		goto aU
	}
	e = d
	f = c
	g = aE
	goto a
a1:
	z = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if z == 0 {
		e = d
		f = c
		g = z
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bS&15 != 7 {
		as = z
		at = aD
		bF = bS
		goto aP
	}
	e = d
	f = c
	g = z
	goto a
aV:
	K = int32(uint32(av) >> 4)
	goto aW
aX:
	bN = az
	aA = 1
	bO = bM
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&1 == 0 {
		aC = ax
		goto n
	}
	bP = 1
	aB = (bN + aA) & bL
	bQ = *(*int32)(unsafe.Add(a, uint32(ay+aB<<3)))
	if K != int32(uint32(bQ)>>(uint(bP)%32)) {
		bN = aB
		aA = aA + bP
		bO = bQ
		goto a2
	}
	bR = aB
	goto aY
aZ:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aD != 0 {
		goto a1
	}
	goto a0
aR:
	aG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aG == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if aH == 0 {
		e = d
		f = c
		g = aH
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bU = base.B2i32(bT&15 == 7)
	if bT&15 == 7 {
		e = d
		f = c
		g = bU
		goto a
	}
	bV = bU
	goto aS
Y:
	bW = 1
	bX = 0
	m.StepsLeft = b - 1
	d0 = Fn6219(m, d, c, d, bW, 7, bX, c, bX)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bW {
		k = d
		l = c
		n = aI
		o = 3
		goto b
	}
	aJ = d0
	goto Z
aa:
	m.StepsLeft = b - 1
	d3 = Fn5587(m, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		k = d
		l = c
		n = aJ
		o = 4
		goto b
	}
	aK = d3
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aK
	bY = 2977
	if d&3 != 0 {
		aL = d
		aM = bY
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&8223 != 8194 {
		aL = d
		aM = bY
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aL = d7
	aM = 2993
o:
	L = aL
	N = i + 12
	O = aM
	goto ad
ae:
	aN = 1
	m.StepsLeft = b - 1
	d9 = Fn6194(m, L, O, aN, N, aN)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aN {
		k = L
		l = N
		n = O
		o = 5
		goto b
	}
	bZ = d9
	goto af
ag:
	m.G0 = i + 16
	m.StepsLeft = b
	return
A:
	ed = *(*int32)(unsafe.Add(a, _consts[13]))
	P = ed
	goto B
C:
	m.StepsLeft = b - 1
	Fn2311(m, P, 16863459, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		k = P
		l = aO
		n = aP
		o = 6
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ei = m.G1
	if ei == 2 {
		goto a3
	}
	A = f
a4:
	ep = m.G1
	if ep == 2 {
		goto a5
	}
	b1 = 0
a6:
	ew = m.G1
	if ew == 0 {
		goto a7
	}
	Q = A
a8:
	ex = m.G1
	b3 = 0
	if base.B2i32(ex == b3)|base.B2i32(b1 == b3) != 0 {
		goto a9
	}
	b5 = Q
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eL = m.G1
	if eL == 1 {
		k = e
		l = f
		n = g
		o = 7
		goto b
	}
	aQ = b7
	goto G
a3:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	A = eo
	goto a4
bc:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = b4
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b6 = 4
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + b6
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = Q
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + b6
	b7 = 0
	goto p
a5:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	b1 = ev
	goto a6
a7:
	if 170 < uint32(A) {
		goto bd
	}
	b2 = A
be:
	Q = b2
	goto a8
bd:
	b2 = int32(uint32(A) >> 4)
	goto be
a9:
	b4 = 0
	m.StepsLeft = b - 1
	ey = Fn5573(m, Q, b4)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bc
	}
	b5 = ey
	goto ba
bb:
	b7 = b5
	goto p
H:
	b8 = 0
	eN = m.G1
	if eN == 2 {
		goto bf
	}
	h = e
	aS = aQ
	b9 = b8
bg:
	eV = m.G1
	if eV == 2 {
		goto bh
	}
	R = b8
bi:
	e2 = m.G1
	if e2 != 0 {
		goto bj
	}
	S = base.B2i32(h == 0)
bk:
	e3 = m.G1
	if e3 == 0 {
		goto bl
	}
	aV = S
bm:
	e5 = m.G1
	cd = 0
	if base.B2i32(e5 == cd)|base.B2i32(R == cd) != 0 {
		goto bn
	}
	T = aV
bo:
	e8 = m.G1
	if base.B2i32(e8 == 0)&base.B2i32(T != 10) != 0 {
		aW = h
		aX = T
		goto bp
	}
	r = h
	s = T
c:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(R == 1) != 0 {
		goto bq
	}
	cf = s
br:
	aW = r
	aX = cf
bp:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(R == 2) != 0 {
		goto bs
	}
bt:
	fe = m.G1
	if fe == 0 {
		goto bu
	}
bv:
	fo = m.G1
	if fo == 1 {
		k = e
		l = aQ
		n = g
		o = 8
		goto b
	}
	goto I
bf:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aR)))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	h = eS
	aS = eU
	b9 = eT
	goto bg
d:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = a0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aZ
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 12
	goto bv
bh:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	R = e1
	goto bi
bj:
	S = b9
	goto bk
bl:
	if S != 0 {
		r = h
		s = S
		goto c
	}
	ca = h & 3
	if ca != 0 {
		r = h
		s = ca
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT&8223 == 8194 {
		goto bw
	}
	cc = base.B2i32(aT&31 != 3)
	if aT&31 != 3 {
		r = h
		s = cc
		goto c
	}
	aV = cc
	goto bm
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4&30 == 2 {
		goto bx
	}
	cb = h
by:
	r = cb
	s = aU
	goto c
bx:
	cb = aU
	goto by
bn:
	m.StepsLeft = b - 1
	e6 = Fn5225(m, 16928918, 41)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		aY = h
		aZ = aV
		a0 = 0
		goto d
	}
	T = e6
	goto bo
bq:
	m.StepsLeft = b - 1
	fa = Fn5225(m, 16928730, 40)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fb = m.G1
	if fb == ce {
		aY = r
		aZ = s
		a0 = ce
		goto d
	}
	cf = fa
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2433(m, aX, aW, aS)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		aY = aW
		aZ = aX
		a0 = 2
		goto d
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, o, i, f, al, am, an, ao, E, F, ap, bo, bp, bq, br, bs int32
	var bt, bu, q, bv, aq, bw, bx, ar, as, g, r, s, t, G, by, at int32
	var bz, bA, u, au, av, j, bB, bC, aw, ax, ay, bD, bE, H, I, bF int32
	var v, p, w, x, y, bG, az, bH, bI, k, J, bJ, K, aA, aB, bK int32
	var bL, L, z, h, aC, A, N, B, aD, bM, aE, bN, bO, bP, O, P int32
	var Q, aF, aG, l, aH, R, aI, aJ, S, aK, aL, aM, n, T, aN, aO int32
	var U, V, W, X, Y, bQ, aP, bR, bS, bT, bU, bV, aQ, bW, bX, Z int32
	var aR, bY, bZ, b0, b1, b2, b3, b4, aS, b5, b6, C, b7, aa, ab, b8 int32
	var aT, b9, ca, cb, cc, cd, ce, cf, cg, aU, ch, ci, cj, aV, ck, cl int32
	var aW, aX, aY, aZ, a0, a1, a2, cm, a3, cn, co, cp, cq, cr, cs, ct int32
	var a4, cu, cv, cw, cx, cy, cz, cA, a5, cB, cC, ac, cD, a6, a7, cE int32
	var cF, cG, cH, cI, cJ, cK, a8, cL, cM, cN, cO, cP, cQ, cR, ad, ae int32
	var af, ag, ah, ai, aj, ak, cS, cT, cU, cV, cW, cX, d, cY, cZ, c0 int32
	var D int64
	e = 0
	a9 = m.G1
	if a9 == 2 {
		goto d
	}
	o = l0
	i = l1
	f = l2
	al = e
	am = e
	an = e
	ao = e
	E = e
	F = e
	ap = e
e:
	bo = m.G1
	if bo == 2 {
		goto f
	}
	q = e
g:
	bv = m.G1
	if bv == 0 {
		goto h
	}
	g = al
	r = am
	s = an
	t = ao
	G = ap
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	v = r
	p = s
	w = t
	x = E
	y = F
k:
	bG = m.G1
	az = 0
	if base.B2i32(bG == az)|base.B2i32(q == az) != 0 {
		goto l
	}
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	U = v
	V = p
	W = w
	X = x
	Y = y
o:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	aW = i
	aX = g
	aY = U
	aZ = V
	a0 = W
	a1 = X
	a2 = Y
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(q == 2) != 0 {
		goto t
	}
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = be
	i = bn
	f = bf
	al = bg
	am = bh
	an = bi
	ao = bj
	E = bk
	F = bl
	ap = bm
	goto e
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ak
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 40
	m.StepsLeft = b
	return 0
f:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto g
h:
	aq = m.G0
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ar = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	r = aq
	s = base.B2i32(1073741824 <= uint32(as))
	t = ar
	G = aq
	goto i
j:
	if s != 0 {
		U = r
		V = s
		W = t
		X = E
		Y = F
		goto o
	}
	at = 4
	bz = *(*int32)(unsafe.Add(a, uint32(i+at)))
	bA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	u = 2
	au = bz - bA<<(uint(u)%32)
	av = *(*int32)(unsafe.Add(a, uint32(f+at)))
	j = 8
	bB = *(*int32)(unsafe.Add(a, uint32(av+j)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+j)))
	aw = *(*int32)(unsafe.Add(a, uint32(bC+j)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+j)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+48)))
	bD = *(*int32)(unsafe.Add(a, uint32(ay+j)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	H = g << (uint(u) % 32)
	I = r - (H+15)&-16
	m.G0 = I
	if g == 0 {
		goto b
	}
	if H == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax+20)))
	base.MemoryCopy(m, I, bF<<2+au, H)
b:
	v = I
	p = aw
	w = t + j
	x = au + bD<<(uint(u)%32) - bE<<(uint(u)%32)
	y = av
	goto k
l:
	m.StepsLeft = b - 1
	Fn6450(m, o, p, v, g, w, x)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		ad = i
		ae = g
		af = v
		ag = p
		ah = w
		ai = x
		aj = y
		ak = 0
		goto a
	}
	goto m
n:
	k = 8
	J = *(*int32)(unsafe.Add(a, uint32(y+k)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J+k)))
	K = *(*int32)(unsafe.Add(a, uint32(bJ+k)))
	aA = 4
	aB = i + aA
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	L = 2
	z = bK - bL<<(uint(L)%32)
	*(*int32)(unsafe.Add(a, uint32(aB))) = z - aA
	h = *(*int32)(unsafe.Add(a, uint32(o+k)))
	aC = 28
	A = h - aC
	N = *(*int32)(unsafe.Add(a, uint32(p+k)))
	B = *(*int32)(unsafe.Add(a, uint32(N+148)))
	aD = *(*int32)(unsafe.Add(a, uint32(K+k)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if uint32(A) <= uint32(B<<(uint(L)%32)+z+bM<<(uint(L)%32)+aC) {
		aW = B
		aX = z
		aY = h
		aZ = N
		a0 = K
		a1 = J
		a2 = A
		goto s
	}
	aE = 8
	bN = *(*int32)(unsafe.Add(a, uint32(f+aE)))
	bO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	O = *(*int32)(unsafe.Add(a, uint32(N+16)))
	P = z + O<<2
	Q = B - O
	if Q <= 0 {
		n = P
		goto c
	}
	aF = Q & 7
	if uint32(O-B) <= 4294967288 {
		goto w
	}
	aJ = P
x:
	S = aJ
	aK = aF
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	aL = S + 4
	aM = aK - 1
	if aM != 0 {
		S = aL
		aK = aM
		goto y
	}
	n = aL
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	T = 8
	aN = n + T
	*(*int32)(unsafe.Add(a, uint32(aN))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bN
	*(*int64)(unsafe.Add(a, uint32(h-T))) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	aO = 12
	*(*int32)(unsafe.Add(a, uint32(h-aO))) = aN
	*(*int32)(unsafe.Add(a, uint32(h-20))) = K
	*(*int32)(unsafe.Add(a, uint32(h-24))) = n + aO
	*(*int32)(unsafe.Add(a, uint32(h-16))) = bO
	*(*int32)(unsafe.Add(a, uint32(o+T))) = A
	m.G0 = G
	m.StepsLeft = b
	return 10
w:
	aG = Q & 2147483640
	l = P
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = D
	*(*int64)(unsafe.Add(a, uint32(l+24))) = D
	*(*int64)(unsafe.Add(a, uint32(l+16))) = D
	aH = 8
	*(*int64)(unsafe.Add(a, uint32(l+aH))) = D
	R = l + 32
	aI = aG - aH
	if aI != 0 {
		aG = aI
		l = R
		goto z
	}
	if aF == 0 {
		n = R
		goto c
	}
	aJ = R
	goto x
p:
	aP = 0
	bR = m.G1
	if bR == 2 {
		goto A
	}
	Z = 4
	aR = aP
B:
	bY = m.G1
	if bY == 2 {
		goto C
	}
	aS = aP
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	aa = Z
	ab = aR
F:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(aS == aT) != 0 {
		goto G
	}
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
J:
	aV = 1
	ck = m.G1
	if ck == aV {
		ad = i
		ae = g
		af = U
		ag = V
		ah = W
		ai = X
		aj = Y
		ak = aV
		goto a
	}
	goto q
A:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	Z = bW
	aR = bX
	goto B
K:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aa
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ab
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	goto J
C:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aS = b4
	goto D
E:
	b6 = m.G0
	C = b6 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = b7
	ab = C
	goto F
G:
	m.StepsLeft = b - 1
	Fn2311(m, aa, 16916280, ab)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a3 = 0
	cn = m.G1
	if cn == 2 {
		goto L
	}
	a4 = a3
M:
	cu = m.G1
	if cu == 2 {
		goto N
	}
	a5 = a3
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	ac = a4
Q:
	cD = m.G1
	a6 = 0
	if base.B2i32(cD == a6)|base.B2i32(a5 == a6) != 0 {
		goto R
	}
S:
	cF = m.G1
	if cF == 0 {
		goto T
	}
U:
	cQ = m.G1
	if cQ == 1 {
		ad = aW
		ae = aX
		af = aY
		ag = aZ
		ah = a0
		ai = a1
		aj = a2
		ak = 2
		goto a
	}
	goto u
L:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a4 = ct
	goto M
V:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a8
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ac
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a8
	goto U
N:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	a5 = cA
	goto O
P:
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = cC
	goto Q
R:
	a7 = 1
	m.StepsLeft = b - 1
	Fn6145(m, ac, a7)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == a7 {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aZ, a0, a1, a2, a3, a4, a5, k, a6, N, O, c, P, Q, a7 int32
	var f, R, S, T, U, j, e, a8, V, r, s, a9, ba, W, X, Y int32
	var bb, Z, aa, ab, ac, ad, bc, t, u, ae, v, af, l, n, bd, be int32
	var bf, bg, w, x, ag, ah, y, ai, aj, bh, ak, al, am, o, an, ao int32
	var z, ap, aq, bi, ar, as, p, A, at, bj, au, av, B, C, aw, bk int32
	var bl, ax, D, ay, az, bm, bn, aA, E, aB, F, aC, aD, G, aE, aF int32
	var q, bo, aG, H, bp, aH, aI, bq, br, bs, bt, bu, bv, bw, aJ, bx int32
	var by, bz, bA, bB, bC, bD, aK, bE, bF, g, I, bG, aL, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aM, bP, bQ, bR, bS, bT, bU, bV, bW, aN, bX int32
	var bY, bZ, b0, b1, b2, b3, aO, b4, b5, b6, b7, b8, b9, ca, aP, cb int32
	var cc, h, J, cd, aQ, ce, cf, cg, ch, ci, cj, ck, cl, aR, cm, cn int32
	var co, cp, cq, aS, cr, cs, ct, aT, cu, cv, cw, cx, cy, cz, cA, aU int32
	var cB, cC, cD, cE, cF, cG, cH, aV, cI, cJ, i, K, cK, aW, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, aX, cT, cU, cV, cW, cX, cY, cZ, L, c0 int32
	var c1, c2, c3, c4 int32
	var aY, c5 int64
	_, _, _ = bH, ce, cL
	d = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = d
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	c = d
	P = d
	Q = d
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
m:
	bp = m.G1
	aH = 0
	if base.B2i32(bp == aH)|base.B2i32(k == aH) != 0 {
		goto n
	}
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
q:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = L
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = O
	P = base.B2i32(uint32(int32(uint32(O)>>2)*3) <= uint32(N))
	Q = N
	goto k
l:
	if P == 0 {
		goto y
	}
	if c&(c-1) != 0 {
		goto m
	}
	if c < 0 {
		H = d
		goto c
	}
	f = c << 1
	R = 16
	S = 0
	if f == S {
		j = S
		goto d
	}
	aY = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(R)
	T = base.I32_wrap_i64(aY)
	if uint32(f|R) < 65536 {
		j = T
		goto d
	}
	if base.I32_wrap_i64(int64(uint64(aY)>>32)) != 0 {
		goto z
	}
	U = T
A:
	j = U
d:
	m.StepsLeft = b - 1
	e = Fn7300(m, j)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if a8&3 == 0 {
		goto b
	}
	if j == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), j)
b:
	if e == 0 {
		H = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto B
	}
C:
	aa = 4
	ab = c<<(uint(aa)%32) + e
	ac = l0 + aa
	ad = Q << 3
	if ad != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn7301(m, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	t = f
F:
	u = t - 1
	if u&t != 0 {
		goto q
	}
	if l2 == 0 {
		goto G
	}
	ae = l2 & 3
	if uint32(l2) < 4 {
		goto H
	}
	v = 0
	af = 5381
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 33
	n = l1 + v
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	w = be + (bf+((af*l+bd)*l+bg)*l)*l
	x = v + 4
	if l2&-4 != x {
		v = x
		af = w
		goto I
	}
	if ae == 0 {
		o = w
		goto e
	}
	ag = x
	ah = w
J:
	y = l1 + ag
	ai = ah
	aj = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ak = bh + ai*33
	al = 1
	am = aj - al
	if am != 0 {
		y = y + al
		ai = ak
		aj = am
		goto K
	}
	o = ak
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = o & u
	z = an + ao<<3
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = ap & 1073741823
	if aq != 0 {
		goto L
	}
	G = z
M:
	aE = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q
	if 1073741824 <= uint32(q) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = q | l3<<30
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	bo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aG = bo + aF<<3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG))) = l1
	H = q
c:
	m.StepsLeft = b
	return H
y:
	t = c
	goto F
z:
	U = -1
	goto A
B:
	r = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = V + r<<3
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9&1073741823 != 0 {
		goto O
	}
P:
	Z = r + 1
	if Z != c {
		r = Z
		goto N
	}
	goto C
O:
	ba = *(*int32)(unsafe.Add(a, uint32(s+4)))
	W = ba
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W & (f - 1)
	Y = e + X<<3
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bb&1073741823 != 0 {
		W = X + 1
		goto Q
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = c5
	goto P
D:
	bc = *(*int32)(unsafe.Add(a, uint32(ac)))
	base.MemoryCopy(m, ab, bc, ad)
	goto E
G:
	o = 5381
	goto e
H:
	ag = 0
	ah = 5381
	goto J
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq
	as = ao
	p = z
	A = ap
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = bi + ar<<3
	bj = *(*int32)(unsafe.Add(a, uint32(at-4)))
	if bj != l2 {
		goto f
	}
	au = at - 8
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if l2 != 0 {
		goto S
	}
T:
	az = 0
U:
	if az != 0 {
		goto f
	}
	if l3 == 1 {
		goto V
	}
	if A&-1073741824 != 1073741824 {
		E = A
		goto g
	}
	m.StepsLeft = b - 1
	Fn7301(m, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au))) = l1
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = bn & 1073741823
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	E = aA
g:
	m.StepsLeft = b
	return E & 1073741823
W:
	G = F
	goto M
f:
	aB = u & (as + 1)
	F = an + aB<<3
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = aC & 1073741823
	if aD != 0 {
		ar = aD
		as = aB
		p = F
		A = aC
		goto R
	}
	goto W
S:
	B = av
	C = l1
	aw = l2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ax = bk - bl
	if ax != 0 {
		az = ax
		goto U
	}
	D = 1
	ay = aw - D
	if ay != 0 {
		B = B + D
		C = C + D
		aw = ay
		goto X
	}
	goto T
V:
	m.StepsLeft = b - 1
	Fn7301(m, l1)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	E = bm
	goto g
n:
	aI = 0
	bq = m.G1
	if bq == 2 {
		goto Y
	}
	aJ = aI
Z:
	bx = m.G1
	if bx == 2 {
		goto aa
	}
	aK = aI
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	I = aJ
ad:
	bG = m.G1
	aL = 0
	if base.B2i32(bG == aL)|base.B2i32(aK == aL) != 0 {
		goto ae
	}
af:
	bJ = m.G1
	if bJ == 0 {
		goto ag
	}
ah:
	bU = m.G1
	if bU == 1 {
		L = 0
		goto a
	}
	goto o
Y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aJ = bw
	goto Z
ai:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aM
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aM
	goto ah
aa:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aK = bD
	goto ab
ac:
	bF = m.G0
	g = bF - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 126
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16841715
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16875730
	*(*int32)(unsafe.Add(a, uint32(g))) = 16915508
	I = g
	goto ad
ae:
	m.StepsLeft = b - 1
	bH = Fn7259(m, 18572104, 16955816, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aN = 0
	bX = m.G1
	if bX == 2 {
		goto aj
	}
	aO = aN
ak:
	b4 = m.G1
	if b4 == 2 {
		goto al
	}
	aP = aN
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	J = aO
ao:
	cd = m.G1
	aQ = 0
	if base.B2i32(cd == aQ)|base.B2i32(aP == aQ) != 0 {
		goto ap
	}
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
as:
	aS = 1
	cr = m.G1
	if cr == aS {
		L = aS
		goto a
	}
	goto s
aj:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aO = b3
	goto ak
at:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aR
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = J
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aR
	goto as
al:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aP = ca
	goto am
an:
	cc = m.G0
	h = cc - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 238
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16785304
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16875730
	*(*int32)(unsafe.Add(a, uint32(h))) = 16915508
	J = h
	goto ao
ap:
	m.StepsLeft = b - 1
	ce = Fn7259(m, 18572104, 16955816, J)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aT = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	aU = aT
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	aV = aT
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	K = aU
az:
	cK = m.G1
	aW = 0
	if base.B2i32(cK == aW)|base.B2i32(aV == aW) != 0 {
		goto aA
	}
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
aD:
	cY = m.G1
	if cY == 1 {
		L = 2
		goto a
	}
	goto w
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aU = cA
	goto av
aE:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + aX
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = K
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aX
	goto aD
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto ax
ay:
	cJ = m.G0
	i = cJ - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 279
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16785304
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16875730
	*(*int32)(unsafe.Add(a, uint32(i))) = 16926607
	K = i
	goto az
aA:
	m.StepsLeft = b - 1
	cL = Fn7259(m, 18572104, 16955816, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7042(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a3, a4, a5, a6, a7, q, a8, a9, ba, bb, bc, c, an, x, r int32
	var ao, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, bm, L, s, bn int32
	var N, aq, ar, bo, y, bp, as, z, bq, br, bs, bt, bu, A, bv, bw int32
	var bx, by, B, O, at, au, bz, bA, bB, bC, bD, bE, bF, av, bG, bH int32
	var bI, P, Q, bJ, aw, bK, bL, ax, bM, bN, bO, bP, bQ, bR, bS, C int32
	var bT, bU, bV, ay, bW, g, bX, az, bY, bZ, aA, R, d, S, aB, b0 int32
	var f, T, aC, aD, aE, U, aF, V, aG, W, aH, X, aI, Y, aJ, Z int32
	var aa, aK, b1, aL, b2, D, E, b3, aM, ab, b4, b5, aN, b6, t, b7 int32
	var u, b8, b9, aO, ca, cb, ac, cc, F, ad, ae, cd, af, ce, cf, cg int32
	var ch, ci, ag, cj, ck, cl, G, aP, aQ, cm, cn, co, cp, cq, cr, cs int32
	var ah, ct, cu, cv, H, ai, cw, aR, cx, cy, e, cz, cA, cB, aS, cC int32
	var cD, aT, cE, aU, aV, aW, cF, cG, cH, cI, cJ, cK, aj, cL, cM, cN int32
	var aX, cO, aY, ak, j, I, cP, cQ, J, cR, cS, K, cT, aZ, al, cU int32
	var cV, cW, v, cX, am, cY, a0, cZ, c0, a1, a2, c1, k, l, n, o int32
	var p, c2, c3, c4, c5, c6, c7, w, c8, c9, da int32
	h = 0
	a3 = m.G1
	if a3 == 2 {
		goto f
	}
	c = l0
	an = h
	x = h
	r = h
	ao = h
g:
	bd = m.G1
	if bd == 2 {
		goto h
	}
	i = h
i:
	bk = m.G1
	if bk == 0 {
		goto j
	}
	L = an
	s = ao
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	y = L
m:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(i == as) != 0 {
		goto n
	}
	g = r
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	D = y
	E = x
q:
	b3 = m.G1
	if D != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	u = D
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ac = E
y:
	cc = m.G1
	if cc == 0 {
		ak = u
		j = ac
		I = g
		goto b
	}
	F = u
	ad = ac
	ae = g
z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	aY = ad
B:
	ak = F
	j = aY
	I = ae
b:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	J = c
D:
	cR = m.G1
	if cR == 0 {
		goto E
	}
	K = ak
F:
	cT = m.G1
	if K != 0 {
		goto G
	}
	aZ = 1
H:
	if aZ != 0 {
		goto I
	}
	am = K
J:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	a1 = j
L:
	a2 = a1
M:
	c1 = m.G1
	if c1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a8
	an = a9
	x = bc
	r = bb
	ao = ba
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto i
j:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	L = bm
	s = ap
	goto k
l:
	if L != 0 {
		bo = *(*int32)(unsafe.Add(a, uint32(c)))
		y = bo << 3
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 1073741823 < uint32(N) {
		F = N
		ad = x
		ae = r
		goto z
	}
	aq = 1
	ar = N << (uint(aq) % 32)
	ak = ar
	j = ar | aq
	I = r
	goto b
n:
	z = 0
	bq = m.G1
	if bq == 2 {
		goto O
	}
	B = z
	O = y
	at = z
	au = z
P:
	bz = m.G1
	if bz == 2 {
		goto Q
	}
	av = z
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	P = at
	Q = au
T:
	bJ = m.G1
	aw = 0
	if base.B2i32(bJ == aw)|base.B2i32(av == aw) != 0 {
		goto U
	}
	ax = B
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		k = c
		l = y
		n = x
		o = r
		p = 0
		goto a
	}
	g = ay
	goto o
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bv
	O = bw
	at = by
	au = bx
	goto P
X:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	ay = 0
	goto c
Q:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = bF
	goto R
S:
	bH = *(*int32)(unsafe.Add(a, _consts[39]))
	bI = *(*int32)(unsafe.Add(a, _consts[14]))
	P = bI
	Q = bH
	goto T
U:
	m.StepsLeft = b - 1
	bK = Fn5236(m, P, B, O, Q)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		goto X
	}
	ax = bK
	goto V
W:
	ay = ax
	goto c
p:
	az = g + 12
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bY&32 != 0 {
		goto Y
	}
	aA = az
Z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto aa
	}
	aL = R
ab:
	b2 = *(*int32)(unsafe.Add(a, _consts[96]))
	D = b2
	E = aL
	goto q
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bZ
	goto Z
aa:
	d = aA + R<<3 - 8
	S = h
	aB = h
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = *(*int32)(unsafe.Add(a, uint32(S+b0)))
	T = f & 15
	if uint32(T) < 10 {
		goto ad
	}
	aC = T + 87
ae:
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(aC)
	aD = int32(uint32(f) >> 28)
	if uint32(f) < 2684354560 {
		goto af
	}
	aE = aD + 87
ag:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aE)
	U = int32(uint32(f)>>4) & 15
	if uint32(U) < 10 {
		goto ah
	}
	aF = U + 87
ai:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(aF)
	V = int32(uint32(f)>>8) & 15
	if uint32(V) < 10 {
		goto aj
	}
	aG = V + 87
ak:
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(aG)
	W = int32(uint32(f)>>12) & 15
	if uint32(W) < 10 {
		goto al
	}
	aH = W + 87
am:
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(aH)
	X = int32(uint32(f)>>16) & 15
	if uint32(X) < 10 {
		goto an
	}
	aI = X + 87
ao:
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(aI)
	Y = int32(uint32(f)>>20) & 15
	if uint32(Y) < 10 {
		goto ap
	}
	aJ = Y + 87
aq:
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(aJ)
	Z = int32(uint32(f)>>24) & 15
	if uint32(Z) < 10 {
		goto ar
	}
	aa = Z + 87
as:
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(aa)
	aK = aB + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aK) < uint32(b1) {
		d = d - 8
		S = S + 4
		aB = aK
		goto ac
	}
	aL = aa
	goto ab
ad:
	aC = T | 48
	goto ae
af:
	aE = aD | 48
	goto ag
ah:
	aF = U | 48
	goto ai
aj:
	aG = V | 48
	goto ak
al:
	aH = W | 48
	goto am
an:
	aI = X | 48
	goto ao
ap:
	aJ = Y | 48
	goto aq
ar:
	aa = Z | 48
	goto as
r:
	aM = b3
	goto s
t:
	ab = D
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 1) != 0 {
		goto au
	}
	t = ab
av:
	b7 = m.G1
	if b7 == 0 {
		goto aw
	}
ax:
	u = t
	goto u
au:
	m.StepsLeft = b - 1
	b5 = Fn5582(m, 16835181, 4)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b6 = m.G1
	if b6 == aN {
		k = c
		l = ab
		n = E
		o = g
		p = aN
		goto a
	}
	t = b5
	goto av
aw:
	*(*int32)(unsafe.Add(a, _consts[96])) = t
	if t == 0 {
		ab = t
		goto at
	}
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = 33
	goto w
x:
	aO = 1
	m.StepsLeft = b - 1
	ca = Fn6295(m, g, u, aO, s)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == aO {
		k = c
		l = u
		n = E
		o = g
		p = 2
		goto a
	}
	ac = ca
	goto y
A:
	af = 0
	ce = m.G1
	if ce == 2 {
		goto ay
	}
	G = F
	aP = af
	aQ = af
az:
	cm = m.G1
	if cm == 2 {
		goto aA
	}
	ah = af
aB:
	ct = m.G1
	if ct == 0 {
		goto aC
	}
	H = aP
	ai = aQ
aD:
	cw = m.G1
	aR = 0
	if base.B2i32(cw == aR)|base.B2i32(ah == aR) != 0 {
		goto aE
	}
	e = H
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ah == 1) != 0 {
		goto aI
	}
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cO = m.G1
	if cO == 1 {
		k = c
		l = F
		n = ad
		o = ae
		p = 3
		goto a
	}
	aY = aX
	goto B
ay:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	G = cj
	aP = cl
	aQ = ck
	goto az
e:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aW
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aX = 0
	goto d
aA:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ah = cs
	goto aB
aC:
	cu = *(*int32)(unsafe.Add(a, _consts[33]))
	cv = *(*int32)(unsafe.Add(a, _consts[3]))
	H = cv
	ai = cu
	goto aD
aE:
	m.StepsLeft = b - 1
	cx = Fn2662(m, H, ai, 10, 20)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aV = H
		aW = 0
		goto e
	}
	e = cx
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cA&-253953 | 57344
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn6011(m, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		aV = e
		aW = aS
		goto e
	}
	goto aJ
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&16384 != 0 {
		goto aL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = G
	aU = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aU
	aX = e
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT&-229377 | 32768
	aU = G
	goto aM
C:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	J = base.B2i32(cQ != 1)
	goto D
E:
	if J != 0 {
		a2 = j
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, _consts[97]))
	K = cS
	goto F
G:
	aZ = cT
	goto H
I:
	al = K
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(i == 4) != 0 {
		goto aO
	}
	v = al
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
aR:
	am = v
	goto J
aO:
	m.StepsLeft = b - 1
	cV = Fn5582(m, 16900648, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = J
		l = al
		n = j
		o = I
		p = 4
		goto a
	}
	v = cV
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[97])) = v
	if v == 0 {
		al = v
		goto aN
	}
	goto aR
K:
	a0 = 0
	m.StepsLeft = b - 1
	cZ = Fn6295(m, j, am, a0, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = J
		l = am
		n = j
		o = I
		p = 5
		goto a
	}
	a1 = cZ
	goto L
N:
	m.G0 = s + 16
	m.StepsLeft = b
	return a2
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bE, bF, bG, bH, bI, h, bJ, bK, bL, bM, bN, bO, R, S, d int32
	var T, aq, ar, bP, bQ, bR, bS, bT, bU, bV, as, bW, bX, at, c, bY int32
	var U, p, au, av, aw, bZ, i, b0, ax, y, b1, ay, V, az, b2, t int32
	var W, X, l, b3, aA, aB, b4, j, b5, aC, z, b6, aD, Y, aE, b7 int32
	var aF, b8, b9, ca, A, B, u, Z, aa, cb, aG, cc, cd, ce, cf, cg int32
	var n, ch, ci, cj, ck, cl, C, aH, g, ab, ac, cm, cn, co, cp, cq int32
	var cr, cs, aI, ct, cu, D, cv, E, cw, aJ, F, cx, ad, q, aK, aL int32
	var aM, aN, ae, aO, aP, aQ, af, aR, aS, cy, v, aT, ag, cz, aU, cA int32
	var cB, aV, cC, cD, cE, cF, cG, cH, cI, o, cJ, cK, cL, aW, cM, G int32
	var cN, e, f, cO, aX, aY, cP, cQ, cR, cS, cT, cU, cV, k, cW, cX int32
	var cY int32
	var aZ, cZ, c0, a0, a1, a2, H, w, a3, I, a4, a5, ah, a6, a7, a8 int64
	var J, a9, ba, bb, bc, bd, be, c1, c2, bf, c3, c4, bg, bh, ai, bi int64
	var bj, bk, bl, bm, x, r, bn, K, bo, bp, aj, bq, br, bs, L, bt int64
	var bu, bv, bw, bx, by, c5, c6, bz, c7, c8, bA, bB, N, ak, bC, bD int64
	var al, O, P, Q, am, an, c9, da, ao, ap int64
	s = 0
	aZ = 0
	bE = m.G1
	if bE == 2 {
		goto k
	}
	R = l0
	S = l1
	d = l2
	T = s
	aq = s
	ar = s
	a0 = aZ
	a1 = aZ
l:
	bP = m.G1
	if bP == 2 {
		goto m
	}
	as = s
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	c = aq
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	u = d
	Z = T
	aa = ar
	am = a0
	an = a1
r:
	cb = m.G1
	aG = 0
	if base.B2i32(cb == aG)|base.B2i32(as == aG) != 0 {
		goto s
	}
	G = Z
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	e = u
	f = G
a:
	cO = m.G1
	if cO != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = f
	aX = -1
w:
	aY = aX
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	R = bJ
	S = bK
	d = bL
	T = bO
	aq = bM
	ar = bN
	a0 = cZ
	a1 = c0
	goto l
z:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = b
	return 0
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	as = bV
	goto n
o:
	bX = m.G0
	at = bX + -64
	m.G0 = at
	c = at
	goto p
q:
	if d == 0 {
		goto A
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch U + 2 {
	case 0:
		t = 0
		x = H
		goto e
	case 1:
		goto B
	default:
	}
	p = 28
	if 999999999 < uint32(U) {
		e = d
		f = p
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	if w < 0 {
		e = d
		f = p
		goto a
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	av = c + 32
	aw = c + 60
	bZ = m.G0
	i = bZ - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	if w|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(w) < 2 {
		goto g
	}
	b0 = m.G0
	ax = 16
	y = b0 - ax
	m.G0 = y
	b1 = m.G0
	ay = b1 - ax
	m.G0 = ay
	a3 = 3087900671
	I = 3671234140
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(I) {
		goto D
	}
	ah = I
E:
	a6 = -4 - ah*-1266874889709551616
	a7 = 4000000000
	a8 = base.I64_div_u_s(a6, a7)
	J = a8
	a9 = a6 - a8*a7
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(J) {
		goto G
	}
	bc = J
H:
	bd = bc + ah<<32
	*(*int64)(unsafe.Add(a, uint32(y))) = bd
	be = 9223372036
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = be
	V = 16
	m.G0 = ay + V
	az = i + V
	*(*int64)(unsafe.Add(a, uint32(az))) = bd
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = be
	m.G0 = y + V
	c1 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	c2 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(c1 == 0)&base.B2i32(uint64(c2) < uint64(w)) != 0 {
		goto f
	}
g:
	bf = 0
	m.StepsLeft = b - 1
	Fn7318(m, i, 1000000000, bf, w, bf)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(av))) = c4
	m.G0 = i + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = 0
	bh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ai = bg - bh&1
	if b2|base.B2i32(ai^bh != bg) != 0 {
		e = d
		f = p
		goto a
	}
	if ai < 0 {
		e = d
		f = p
		goto a
	}
	bi = 0
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bk = bj + base.I64_extend_i32_u(U)
	bl = base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(bj))) + ai
	bm = bi - bl&1
	if bl^bm != bi {
		e = d
		f = p
		goto a
	}
	if bm < 0 {
		e = d
		f = p
		goto a
	}
	t = 1
	x = bk
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = W + 2
	switch X {
	case 0:
		A = X
		B = t
		P = x
		Q = H
		goto d
	case 1:
		goto I
	default:
	}
	l = 28
	if 999999999 < uint32(W) {
		e = d
		f = l
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	b3 = base.B2i32(r < 0)
	if r < 0 {
		e = b3
		f = l
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = c + 28
	b4 = m.G0
	j = b4 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	if r|int64(-9223372036854775807-1) == 0 {
		goto h
	}
	if uint64(r) < 2 {
		goto i
	}
	b5 = m.G0
	aC = 16
	z = b5 - aC
	m.G0 = z
	b6 = m.G0
	aD = b6 - aC
	m.G0 = aD
	bn = 3087900671
	K = 3671234140
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(K) {
		goto K
	}
	aj = K
L:
	bq = -4 - aj*-1266874889709551616
	br = 4000000000
	bs = base.I64_div_u_s(bq, br)
	L = bs
	bt = bq - bs*br
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(L) {
		goto N
	}
	bw = L
O:
	bx = bw + aj<<32
	*(*int64)(unsafe.Add(a, uint32(z))) = bx
	by = 9223372036
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = by
	Y = 16
	m.G0 = aD + Y
	aE = j + Y
	*(*int64)(unsafe.Add(a, uint32(aE))) = bx
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = by
	m.G0 = z + Y
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(c5 == 0)&base.B2i32(uint64(c6) < uint64(r)) != 0 {
		goto h
	}
i:
	bz = 0
	m.StepsLeft = b - 1
	Fn7318(m, j, 1000000000, bz, r, bz)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c8
	m.G0 = j + 48
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = 0
	bB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = bA - bB&1
	aF = base.B2i32(b7 != 0) | base.B2i32(N^bB != bA)
	if aF != 0 {
		e = aF
		f = l
		goto a
	}
	b8 = base.B2i32(N < 0)
	if N < 0 {
		e = b8
		f = l
		goto a
	}
	ak = 0
	bC = *(*int64)(unsafe.Add(a, uint32(c)))
	bD = bC + base.I64_extend_i32_u(W)
	al = base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(bC))) + N
	O = ak - al&1
	b9 = base.B2i32(al^O != ak)
	if al^O != ak {
		e = b9
		f = l
		goto a
	}
	ca = base.B2i32(O < 0)
	if O < 0 {
		e = ca
		f = l
		goto a
	}
	A = l
	B = t | 4
	P = x
	Q = bD
d:
	u = (l3 ^ -1) & 1
	Z = A
	aa = B
	am = P
	an = Q
	goto r
A:
	a2 = 0
	A = T
	B = 10
	P = a2
	Q = a2
	goto d
B:
	t = 2
	x = H
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	goto g
D:
	a4 = I - 1
	a5 = a3 + 4000000000
	if uint64(a5) < 4294967296 {
		a3 = a5
		I = a4
		goto C
	}
	ah = a4
	goto E
G:
	ba = J - 1
	bb = a9 + 4000000000
	if uint64(bb) < 4294967296 {
		J = ba
		a9 = bb
		goto F
	}
	bc = ba
	goto H
I:
	A = X
	B = t | 8
	P = x
	Q = H
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	goto i
K:
	bo = K - 1
	bp = bn + 4000000000
	if uint64(bp) < 4294967296 {
		bn = bp
		K = bo
		goto J
	}
	aj = bo
	goto L
N:
	bu = L - 1
	bv = bt + 4000000000
	if uint64(bv) < 4294967296 {
		L = bu
		bt = bv
		goto M
	}
	bw = bu
	goto O
s:
	cc = m.G1
	if cc == 2 {
		goto P
	}
	C = R
	aH = s
	g = S
	ab = u
	ac = aa
	ao = am
	ap = an
Q:
	cm = m.G1
	if cm == 2 {
		goto R
	}
	aI = 0
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	ag = aH
U:
	cz = m.G1
	aU = 0
	if base.B2i32(cz == aU)|base.B2i32(aI == aU) != 0 {
		goto V
	}
	aV = C
W:
	cC = m.G1
	if cC == 0 {
		aW = aV & 65535
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cM = m.G1
	if cM == 1 {
		goto z
	}
	G = aW
	goto t
P:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 36
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(n)+12))
	da = *(*int64)(unsafe.Add(a, uint32(n)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	C = ch
	aH = cl
	g = cj
	ab = ci
	ac = ck
	ao = c9
	ap = da
	goto Q
X:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = ao
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ag
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 36
	aW = 0
	goto j
R:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aI = cs
	goto S
T:
	if g&3 == 0 {
		q = g
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cu == 0 {
		goto Y
	}
	D = g + 1
	if D&3 == 0 {
		q = D
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cv == 0 {
		v = D
		goto c
	}
	E = g + 2
	if E&3 == 0 {
		q = E
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cw == 0 {
		v = E
		goto c
	}
	aJ = 3
	F = g + aJ
	if F&aJ == 0 {
		q = F
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cx == 0 {
		v = F
		goto c
	}
	ad = g + 4
	if ad&3 != 0 {
		v = ad
		goto c
	}
	q = ad
b:
	aK = q - 5
	aL = q - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	ae = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = ae
		goto Z
	}
	aQ = aN
	af = ae
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cy != 0 {
		aQ = aS
		af = af + aR
		goto aa
	}
	v = aS
c:
	aT = v - g
ab:
	ag = aT
	goto U
Y:
	aT = 0
	goto ab
V:
	m.StepsLeft = b - 1
	cA = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, C, ab, g, ag, ao, ap, ac)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto X
	}
	aV = cA
	goto W
u:
	if G != 0 {
		e = u
		f = G
		goto a
	}
	aY = 0
	goto x
v:
	aX = e
	goto w
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return aY
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	g := m.StepsLeft
	a := m.M
	var w, h, b, x, as, y, at, z, au, A, B, av, C, aw, D, E int32
	var ax, F, ay, G, H, az, I, aA, J, K, aB, L, aC, N, O, aD int32
	var P, aE, Q, R, aF, S, aG, T, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, n, o, U, V, W, d, p int32
	var q, r, X, s, t, Y, Z, aa, ab, ac, aY, ad, ae, i, af, j int32
	var aZ, ag, ah, a0, u, a1, ai, a2, a3, k, a4, a5, a6, a7, v, aj int32
	var ak, e, f, al, l, a8, a9, am, c, ba, bb, an, bc, bd, ao, be int32
	var bf, bg, bh, ap, bi, bj, aq, bk, bl, ar, bm, bn int32
	if l0|l1 == 0 {
		w = 0
		n = w
		o = w
	} else {
		h = 2
		b = 60
		x = l0 << (uint(h) % 32) & b
		as = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
		y = int32(uint32(l1)>>(uint(h)%32)) & b
		at = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
		z = int32(uint32(l0)>>(uint(h)%32)) & b
		au = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
		A = 6
		B = int32(uint32(l1)>>(uint(A)%32)) & b
		av = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[101])))
		C = int32(uint32(l0)>>(uint(A)%32)) & b
		aw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
		D = 10
		E = int32(uint32(l1)>>(uint(D)%32)) & b
		ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103])))
		F = int32(uint32(l0)>>(uint(D)%32)) & b
		ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
		G = 14
		H = int32(uint32(l1)>>(uint(G)%32)) & b
		az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
		I = int32(uint32(l0)>>(uint(G)%32)) & b
		aA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
		J = 18
		K = int32(uint32(l1)>>(uint(J)%32)) & b
		aB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
		L = int32(uint32(l0)>>(uint(J)%32)) & b
		aC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
		N = 22
		O = int32(uint32(l1)>>(uint(N)%32)) & b
		aD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[109])))
		P = int32(uint32(l0)>>(uint(N)%32)) & b
		aE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[110])))
		Q = 26
		R = int32(uint32(l0)>>(uint(Q)%32)) & b
		aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
		S = int32(uint32(l1)>>(uint(Q)%32)) & b
		aG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112])))
		T = l1 << (uint(h) % 32) & b
		aH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
		aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
		aJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
		aK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
		aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
		aM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[118])))
		aN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
		aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[120])))
		aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
		aQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
		aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
		aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
		aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
		aU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126])))
		aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
		aW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
		aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
		n = as | (at | (au | (av | (aw | (ax | (ay | (az | (aA | (aB | (aC | (aD | (aE | (aF | aG))))))))))))) | aH
		o = aI | (aJ | (aK | (aL | (aM | (aN | (aO | (aP | (aQ | (aR | (aS | (aT | (aU | (aV | (aW | aX))))))))))))))
	}
	if l4 != 0 {
		U = n
		V = o
		W = l4
		for {
			g--
			if g < 0 {
				g = base.StepsOut(m, g)
			}
			p = U
			r = 0
			s = V
			d = p
			q = r
			X = s
			for {
				g--
				if g < 0 {
					g = base.StepsOut(m, g)
				}
				t = 63
				Y = 4032
				Z = 16515072
				aa = 258048
				ab = int32(uint32(d)>>15)&t | (int32(uint32(d)>>13)&Y | (base.I32_rotl(d, int32(23))&Z | int32(uint32(d)>>11)&aa))
				ac = l6 + q
				aY = *(*int32)(unsafe.Add(a, uint32(ac)))
				ad = d<<1&62 | (d<<3&Y | (d<<7&Z | (d<<5&aa | int32(uint32(d)>>31))))
				ae = (ab ^ ad) & l5
				i = ab ^ aY ^ ae
				af = 10
				j = 252
				aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(af)%32))&j)+uint32(_consts[130])))
				ag = 16
				ah = 65532
				a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(ag)%32))&ah)+uint32(_consts[131])))
				u = 4
				a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(u)%32))&j)+uint32(_consts[132])))
				ai = 2
				a2 = *(*int32)(unsafe.Add(a, uint32(i&t<<(uint(ai)%32))+uint32(_consts[133])))
				a3 = *(*int32)(unsafe.Add(a, uint32(ac - -64)))
				k = ad ^ a3 ^ ae
				a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(ag)%32))&ah)+uint32(_consts[134])))
				a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(af)%32))&j)+uint32(_consts[135])))
				a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(u)%32))&j)+uint32(_consts[136])))
				a7 = *(*int32)(unsafe.Add(a, uint32(k&t<<(uint(ai)%32))+uint32(_consts[137])))
				v = aZ | a0 | a1 | a2 | a4 | a5 | a6 | a7 ^ X
				aj = q + u
				if aj != 64 {
					p = v
					r = aj
					s = d
					d = p
					q = r
					X = s
					continue
				}
				break
				break
			}
			ak = W - 1
			if ak != 0 {
				U = d
				V = v
				W = ak
				continue
			}
			break
			break
		}
		e = d
		f = v
	} else {
		e = n
		f = o
	}
	al = 15
	l = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(e&al<<(uint(l)%32))+uint32(_consts[138])))
	a9 = *(*int32)(unsafe.Add(a, uint32(f&al<<(uint(l)%32))+uint32(_consts[139])))
	am = 6
	c = 60
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(am)%32))&c)+uint32(_consts[140])))
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(am)%32))&c)+uint32(_consts[141])))
	an = 14
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(an)%32))&c)+uint32(_consts[142])))
	bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(an)%32))&c)+uint32(_consts[143])))
	ao = 22
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ao)%32))&c)+uint32(_consts[144])))
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ao)%32))&c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 | (a9 | (ba | (bb | (bc | (bd | (be | bf))))))
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(l)%32))&c)+uint32(_consts[138])))
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(l)%32))&c)+uint32(_consts[139])))
	ap = 10
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ap)%32))&c)+uint32(_consts[140])))
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ap)%32))&c)+uint32(_consts[141])))
	aq = 18
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(aq)%32))&c)+uint32(_consts[142])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(aq)%32))&c)+uint32(_consts[143])))
	ar = 26
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(ar)%32))&c)+uint32(_consts[144])))
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(ar)%32))&c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg | (bh | (bi | (bj | (bk | (bl | (bm | bn))))))
	m.StepsLeft = g
	return
}
