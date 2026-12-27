package p76

import (
	base "github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-ruby/internal/internal/wasm2go/p66"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, br, bs, bt, bu, bv, t, bw, bx, by, bz, bA, bB, d, aJ, z int32
	var A, aK, B, bC, bD, bE, bF, bG, bH, bI, g, bJ, bK, aL, u, h int32
	var bL, bM, aM, aN, P, ah, Q, bN, C, aO, ai, aj, ak, bO, aP, bP int32
	var bQ, aQ, al, bR, aR, aS, bS, am, aT, f, R, an, D, bT, bU, bV int32
	var ao, aU, aV, E, aW, aX, ap, aY, aq, v, ar, aZ, a0, bW, c, S int32
	var as, at, i, bX, a1, bY, bZ, b0, b1, b2, au, b3, b4, b5, T, av int32
	var a2, b6, b7, b8, b9, ca, cb, cc, a3, cd, ce, aw, cf, a4, cg, ch int32
	var a5, ci, cj, ck, cl, cm, cn, co, ax, cp, cq, cr, a6, a7, cs, e int32
	var ct, ay, cu, cv, az, a8, j, a9, ba, bb, bc, bd, cw, U, V, F int32
	var cx, be, cy, cz, W, cA, bf, X, w, k, cB, Y, cC, cD, G, cE int32
	var bg, cF, cG, cH, cI, cJ, aA, cK, cL, cM, Z, aB, bh, cN, cO, cP int32
	var cQ, cR, cS, cT, bi, cU, cV, aC, cW, bj, cX, cY, bk, cZ, c0, c1 int32
	var c2, c3, c4, c5, aD, c6, c7, c8, bl, c9, aE, da, H, aF, db, dc int32
	var I, dd, bm, de, df, dg, aG, dh, aa, di, dj, ab, dk, bn, dl, dm int32
	var bo, ac, aH, aI, dn, do, bp, dp, dq, bq, J, K, x, L, N, dr int32
	var O, ad, ae, af, ag, ds, dt, du, l, n, o, p, q, r, dv, dw int32
	var dx, dy, dz, dA, y, dB, dC, dD int32
	s = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	d = l0
	aJ = s
	z = s
	A = s
	aK = s
	B = s
i:
	bC = m.G1
	if bC == 2 {
		goto j
	}
	g = s
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	u = aJ
	h = aK
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	P = u
	ah = z
	Q = A
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	aj = ah
	ak = B
q:
	bO = m.G1
	aP = 0
	if base.B2i32(bO == aP)|base.B2i32(g == aP) != 0 {
		goto r
	}
s:
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	aQ = aj
	al = ak
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	f = d
	R = P
	an = aQ
	D = Q
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	c = f
	S = R
	as = an
	at = D
	i = al
y:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	e = as
A:
	ct = m.G1
	if ct != 0 {
		goto B
	}
	ay = base.B2i32(c == 0)
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	U = ay
	V = at
	F = i
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	W = U
G:
	cA = m.G1
	if W != 0 {
		goto H
	}
	bf = 1
I:
	if bf == 0 {
		J = c
		K = W
		x = e
		L = V
		N = F
		goto b
	}
	X = W
	w = V
	k = F
c:
	cB = m.G1
	if cB != 0 {
		goto J
	}
	Y = base.B2i32(c&1 == 0)
K:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	G = Y
M:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
	aE = c
O:
	da = m.G1
	if da == 0 {
		ac = aE
		aH = G
		aI = w
		goto P
	}
	H = aE
	aF = G
Q:
	db = m.G1
	if db == 0 {
		goto R
	}
	I = w
S:
	dd = m.G1
	if I != 0 {
		goto T
	}
	bm = 1
U:
	if bm != 0 {
		goto V
	}
	aa = I
W:
	di = m.G1
	if di == 0 {
		goto X
	}
	ab = aF
Y:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	bo = H
aa:
	ac = bo
	aH = ab
	aI = aa
P:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
ac:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	bq = e
ae:
	J = ac
	K = aH
	x = bq
	L = aI
	N = k
b:
	dr = m.G1
	if dr == 0 {
		goto af
	}
	O = J
	ad = K
	ae = x
	af = L
	ag = N
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
ah:
	du = m.G1
	if du == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bw
	aJ = bx
	z = bB
	A = by
	aK = bz
	B = bA
	goto i
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = r
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	m.StepsLeft = b
	return 0
j:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	g = bI
	goto k
l:
	bK = m.G0
	aL = bK - 48
	m.G0 = aL
	u = base.B2i32(d == 0)
	h = aL
	goto m
n:
	if u != 0 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	if d&3 != 0 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM&31 != 12 {
		O = d
		ad = u
		ae = z
		af = A
		ag = B
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = aM & -2
	P = aN
	ah = aN
	Q = aM
	goto o
p:
	C = ah
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = base.B2i32(C == 17161812)
	if C == 17161812 {
		aQ = C
		al = aO
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if ai != 0 {
		C = ai
		goto aj
	}
	aj = ai
	ak = aO
	goto q
r:
	m.StepsLeft = b - 1
	Fn2295(m, P, 17161812)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		l = d
		n = P
		o = aj
		p = Q
		q = ak
		r = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aR = d + 20
	aS = 1
	if Q&aS == 0 {
		goto ak
	}
	am = aR
al:
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	f = am
	R = base.B2i32(aT&128 == 0)
	an = aS
	D = aT
	goto w
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	am = bS
	goto al
x:
	if R != 0 {
		J = f
		K = R
		x = an
		L = D
		N = al
		goto b
	}
	if D&2 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = D | 2
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = 63
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	E = ao&aU - aV + int32(uint32(ao)>>12)&31*3600 + int32(uint32(ao)>>6)&aU*60
	aW = 86400
	if 86399 < uint32(E) {
		goto an
	}
	aX = E
ao:
	if E < 0 {
		goto ap
	}
	ap = aX
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ap
	aY = ap
	aq = aV
ar:
	v = aY + aq
	if 86399 < uint32(v) {
		goto as
	}
	ar = v
at:
	if v < 0 {
		goto au
	}
	aZ = ar
av:
	a0 = 1
	bW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = bW
	S = aZ<<(uint(a0)%32) | a0
	as = v
	at = aq
	i = ar
	goto y
am:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = bV
	aq = bU
	goto ar
an:
	aX = E - aW
	goto ao
ap:
	ap = E + aW
	goto aq
as:
	ar = v + 2147397248
	goto at
au:
	aZ = v + 86400
	goto av
z:
	a1 = 0
	bY = m.G1
	if bY == 2 {
		goto aw
	}
	T = S
	av = 172801
	a2 = a1
ax:
	b6 = m.G1
	if b6 == 2 {
		goto ay
	}
	a3 = a1
az:
	cd = m.G1
	if cd == 0 {
		goto aA
	}
	aw = a2
aB:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(a3 == a4) != 0 {
		goto aC
	}
	a5 = T
aD:
	ci = m.G1
	if ci == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cs = m.G1
	if cs == a7 {
		l = c
		n = S
		o = as
		p = at
		q = i
		r = a7
		goto a
	}
	e = a6
	goto A
aw:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	T = b3
	av = b4
	a2 = b5
	goto ax
aF:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aw
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	a6 = 0
	goto e
ay:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	a3 = cc
	goto az
aA:
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = ce
	goto aB
aC:
	m.StepsLeft = b - 1
	cg = Fn5145(m, aw, T, av)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aF
	}
	a5 = cg
	goto aD
aE:
	a6 = a5
	goto e
B:
	ay = S
	goto C
D:
	if ay != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	j = cv & 31
aG:
	a9 = j - 10
	switch a9 {
	case 0:
		X = a9
		w = j
		k = i
		goto c
	default:
		bd = j
	case 5:
		goto aH
	case 11:
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 1
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	U = h + 32
	V = bd
	F = cw
	goto E
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = base.B2i32(bb != 1)
	if bb != 1 {
		X = bc
		w = j
		k = i
		goto c
	}
	J = c
	K = bc
	x = e
	L = j
	N = i
	goto b
aI:
	ba = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		X = ba
		w = j
		k = i
		goto c
	}
	J = c
	K = ba
	x = e
	L = j
	N = i
	goto b
f:
	az = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(az)%32)&43 != 0 {
		goto aK
	}
	a8 = 0
aL:
	if a8 != 0 {
		bd = az
		goto aJ
	}
	j = c&1 | 20
	goto aG
aK:
	a8 = base.B2i32(uint32(az) <= 5)
	goto aL
F:
	be = 1
	m.StepsLeft = b - 1
	cy = Fn6899(m, c, F, be, U)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == be {
		l = c
		n = U
		o = e
		p = V
		q = F
		r = 2
		goto a
	}
	W = cy
	goto G
H:
	bf = cA
	goto I
J:
	Y = X
	goto K
L:
	if Y != 0 {
		H = c
		aF = Y
		goto Q
	}
	cD = *(*int32)(unsafe.Add(a, _consts[2]))
	G = cD
	goto M
N:
	bg = 0
	cF = m.G1
	if cF == 2 {
		goto aM
	}
	Z = c
	aB = G
	bh = bg
aN:
	cN = m.G1
	if cN == 2 {
		goto aO
	}
	bi = bg
aP:
	cU = m.G1
	if cU == 0 {
		goto aQ
	}
	aC = bh
aR:
	cW = m.G1
	bj = 0
	if base.B2i32(cW == bj)|base.B2i32(bi == bj) != 0 {
		goto aS
	}
	bk = Z
aT:
	cZ = m.G1
	if cZ == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		l = c
		n = G
		o = e
		p = w
		q = k
		r = 3
		goto a
	}
	aE = bl
	goto O
aM:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aA)))
	cL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Z = cK
	aB = cL
	bh = cM
	goto aN
aV:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	bl = 0
	goto g
aO:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bi = cT
	goto aP
aQ:
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = cV
	goto aR
aS:
	m.StepsLeft = b - 1
	cX = Fn5145(m, aC, Z, aB)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto aV
	}
	bk = cX
	goto aT
aU:
	bl = bk
	goto g
R:
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	I = dc
	goto S
T:
	bm = dd
	goto U
V:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto aW
	}
	aG = I
aX:
	dh = m.G1
	if dh == 0 {
		goto aY
	}
aZ:
	aa = aG
	goto W
aW:
	m.StepsLeft = b - 1
	df = Fn6212(m, 16823766, 3)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = H
		n = aF
		o = e
		p = I
		q = k
		r = 4
		goto a
	}
	aG = df
	goto aX
aY:
	*(*int32)(unsafe.Add(a, _consts[3])) = aG
	goto aZ
X:
	dj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dj
	ab = h + 16
	goto Y
Z:
	bn = 1
	m.StepsLeft = b - 1
	dl = Fn6899(m, H, aa, bn, ab)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bn {
		l = H
		n = ab
		o = e
		p = aa
		q = k
		r = 5
		goto a
	}
	bo = dl
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	goto ac
ad:
	bp = 1
	m.StepsLeft = b - 1
	dp = Fn6899(m, e, 43, bp, h)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bp {
		l = ac
		n = aH
		o = e
		p = aI
		q = k
		r = 6
		goto a
	}
	bq = dp
	goto ae
af:
	m.G0 = h + 48
	m.StepsLeft = b
	return x
ag:
	m.StepsLeft = b - 1
	Fn2296(m, O, 16854445)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		l = O
		n = ad
		o = ae
		p = af
		q = ag
		r = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn469(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, a9, ba, bb, bc, bd, t, be, bf, bg, bh, bi, bj, o, ao, ap int32
	var S, aq, G, bk, bl, bm, bn, bo, bp, bq, d, br, bs, T, H, c int32
	var v, bt, ar, as, at, bu, bv, au, av, p, U, bw, aw, bx, by, bz int32
	var I, bA, ax, ay, az, aA, aB, V, aC, bB, W, X, w, e, bC, bD int32
	var bE, x, bF, bG, bH, aD, aE, bI, bJ, y, z, q, bK, aF, bL, bM int32
	var bN, Y, bO, J, bP, l, bQ, aG, bR, bS, A, bT, K, bU, L, bV int32
	var aH, bW, bX, aI, aJ, n, bY, B, bZ, b0, C, b1, aK, b2, b3, b4 int32
	var Z, b5, D, b6, aL, aM, aa, b7, aN, b8, b9, N, ca, aO, cb, cc int32
	var cd, ce, cf, ab, cg, ch, ci, O, ac, aP, cj, ck, cl, cm, cn, co int32
	var cp, aQ, cq, cr, ad, cs, aR, aS, ct, cu, aT, cv, cw, cx, cy, cz int32
	var cA, cB, ae, cC, cD, cE, aU, cF, af, cG, ag, aV, r, cH, cI, E int32
	var cJ, aW, cK, cL, cM, ah, cN, F, cO, aX, P, cP, aY, cQ, cR, ai int32
	var cS, Q, cT, aZ, cU, cV, aj, cW, a0, cX, cY, cZ, c0, c1, ak, c2 int32
	var c3, c4, R, al, a1, c5, c6, c7, c8, c9, da, db, a2, dc, dd, am int32
	var de, a3, a4, df, dg, a5, dh, di, dj, dk, dl, dm, dn, an, do, dp int32
	var dq, a6, dr, a7, a8, ds, f, g, h, i, j, k, dt, du, dv, dw int32
	var dx, dy, u, dz, dA, dB int32
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	o = l0
	ao = s
	ap = s
	S = s
	aq = s
	G = s
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	d = s
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	H = ao
	c = ap
	v = aq
j:
	bt = m.G1
	ar = 0
	if base.B2i32(bt == ar)|base.B2i32(d == ar) != 0 {
		goto k
	}
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	p = H
	U = S
n:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	W = p
	X = U
	w = v
	e = G
r:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	x = W
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	y = o
	z = x
	q = X
v:
	bK = m.G1
	if z != 0 {
		goto w
	}
	aF = 1
x:
	if aF != 0 {
		goto y
	}
	J = z
z:
	bP = m.G1
	if bP != 0 {
		goto A
	}
	l = w - y
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 4) != 0 {
		goto C
	}
	A = J
D:
	bT = m.G1
	if bT != 0 {
		goto E
	}
	K = base.B2i32(0 < e)
F:
	bU = m.G1
	if bU == 0 {
		goto G
	}
	L = K
H:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
	aI = A
J:
	aJ = L
	n = aI
K:
	bY = m.G1
	if bY != 0 {
		goto L
	}
	B = base.B2i32(0 <= l)
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
	C = q
O:
	b1 = m.G1
	if C != 0 {
		goto P
	}
	aK = 1
Q:
	if aK != 0 {
		goto R
	}
	D = C
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	aa = B
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	N = aa
W:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	af = l
Y:
	cG = m.G1
	if cG == 0 {
		a8 = af
		goto Z
	}
	ag = N
	aV = D
	r = af
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
	E = aV
ac:
	cJ = m.G1
	if E != 0 {
		goto ad
	}
	aW = 1
ae:
	if aW != 0 {
		goto af
	}
	F = E
ag:
	cO = m.G1
	if cO == 0 {
		goto ah
	}
	P = ag
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 10) != 0 {
		goto aj
	}
	ai = P
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	Q = ai
am:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 11) != 0 {
		goto an
	}
	aj = Q
ao:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 12) != 0 {
		goto ap
	}
	a7 = r
aq:
	a8 = a7
Z:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o = be
	ao = bj
	ap = bf
	S = bg
	aq = bh
	G = bi
	goto f
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = k
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = j
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	d = bq
	goto h
i:
	bs = m.G0
	T = bs - 80
	m.G0 = T
	H = T + 72
	c = T
	v = 0
	goto j
k:
	as = 0
	at = 1
	m.StepsLeft = b - 1
	Fn514(m, H, o, as, at)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == at {
		f = o
		g = H
		h = S
		i = v
		j = G
		k = as
		goto a
	}
	goto l
m:
	au = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	p = au
	U = av
	goto n
o:
	m.StepsLeft = b - 1
	Fn521(m, p)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bx = m.G1
	if bx == aw {
		f = o
		g = p
		h = U
		i = v
		j = G
		k = aw
		goto a
	}
	goto p
q:
	bz = int32(*(*int16)(unsafe.Add(a, uint32(p)+12)))
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if I == 0 {
		V = v
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = bA * 9
	if 99999999 < uint32(I) {
		V = ax
		goto b
	}
	ay = 100000000
	az = ax
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = az - 1
	aB = base.I32_div_u_s(ay, int32(10))
	if uint32(I) < uint32(aB) {
		ay = aB
		az = aA
		goto as
	}
	V = aA
b:
	aC = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	W = bB
	X = I
	w = V
	e = bz
	goto r
s:
	m.StepsLeft = b - 1
	bD = Fn470(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		f = o
		g = W
		h = X
		i = w
		j = e
		k = 2
		goto a
	}
	x = bD
	goto t
u:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if bG&32 != 0 {
		goto at
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aD = bH
au:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	y = bI
	z = bJ
	q = aE
	goto v
at:
	aD = x + 12
	goto au
w:
	aF = bK
	goto x
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 3) != 0 {
		goto av
	}
	Y = z
aw:
	bO = m.G1
	if bO == 0 {
		goto ax
	}
ay:
	J = Y
	goto z
av:
	m.StepsLeft = b - 1
	bM = Fn6212(m, 16840751, 4)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		f = y
		g = z
		h = q
		i = w
		j = e
		k = 3
		goto a
	}
	Y = bM
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[4])) = Y
	goto ay
A:
	l = w
	goto B
C:
	aG = 0
	m.StepsLeft = b - 1
	bR = Fn6899(m, q, J, aG, aG)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = y
		g = J
		h = q
		i = l
		j = e
		k = 4
		goto a
	}
	A = bR
	goto D
E:
	K = y
	goto F
G:
	if K != 0 {
		aJ = K
		n = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = -1
	L = c + 48
	goto H
I:
	aH = 1
	m.StepsLeft = b - 1
	bW = Fn6899(m, A, 42, aH, L)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aH {
		f = L
		g = A
		h = q
		i = l
		j = e
		k = 5
		goto a
	}
	aI = bW
	goto J
L:
	B = aJ
	goto M
N:
	if B != 0 {
		ag = B
		aV = q
		r = l
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	C = b0
	goto O
P:
	aK = b1
	goto Q
R:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 6) != 0 {
		goto az
	}
	Z = C
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
aC:
	D = Z
	goto S
az:
	m.StepsLeft = b - 1
	b3 = Fn6212(m, 16927370, 2)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		f = B
		g = n
		h = C
		i = l
		j = e
		k = 6
		goto a
	}
	Z = b3
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[5])) = Z
	goto aC
T:
	aL = 1
	aM = aL - l<<(uint(aL)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aa = aM
	goto U
V:
	aN = 1
	m.StepsLeft = b - 1
	b8 = Fn6899(m, 21, D, aN, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aN {
		f = aa
		g = n
		h = D
		i = l
		j = e
		k = 7
		goto a
	}
	N = b8
	goto W
X:
	aO = 0
	cb = m.G1
	if cb == 2 {
		goto aD
	}
	O = n
	ac = N
	aP = aO
aE:
	cj = m.G1
	if cj == 2 {
		goto aF
	}
	aQ = aO
aG:
	cq = m.G1
	if cq == 0 {
		goto aH
	}
	ad = aP
aI:
	cs = m.G1
	aR = 0
	if base.B2i32(cs == aR)|base.B2i32(aQ == aR) != 0 {
		goto aJ
	}
	aT = O
aK:
	cv = m.G1
	if cv == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = m.G1
	if cF == 1 {
		f = N
		g = n
		h = D
		i = l
		j = e
		k = 8
		goto a
	}
	af = aU
	goto Y
aD:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	O = cg
	ac = ch
	aP = ci
	goto aE
aM:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = O
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	aU = 0
	goto c
aF:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aQ = cp
	goto aG
aH:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cr
	goto aI
aJ:
	aS = 1
	m.StepsLeft = b - 1
	ct = Fn5168(m, ad, O, ac, aS)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aS {
		goto aM
	}
	aT = ct
	goto aK
aL:
	aU = aT
	goto c
ab:
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	E = cI
	goto ac
ad:
	aW = cJ
	goto ae
af:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 9) != 0 {
		goto aN
	}
	ah = E
aO:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
aQ:
	F = ah
	goto ag
aN:
	m.StepsLeft = b - 1
	cL = Fn6212(m, 16927370, 2)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = ag
		g = n
		h = E
		i = r
		j = e
		k = 9
		goto a
	}
	ah = cL
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[6])) = ah
	goto aQ
ah:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r<<(uint(aX)%32) | aX
	P = c + 32
	goto ai
aj:
	aY = 1
	m.StepsLeft = b - 1
	cQ = Fn6899(m, 21, F, aY, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == aY {
		f = P
		g = n
		h = F
		i = r
		j = e
		k = 10
		goto a
	}
	ai = cQ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	Q = c + 16
	goto am
an:
	aZ = 1
	m.StepsLeft = b - 1
	cU = Fn6899(m, n, 42, aZ, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aZ {
		f = Q
		g = n
		h = F
		i = r
		j = e
		k = 11
		goto a
	}
	aj = cU
	goto ao
ap:
	a0 = 0
	cX = m.G1
	if cX == 2 {
		goto aR
	}
	R = aj
	al = 3
	a1 = a0
aS:
	c5 = m.G1
	if c5 == 2 {
		goto aT
	}
	a2 = a0
aU:
	dc = m.G1
	if dc == 0 {
		goto aV
	}
	am = a1
aW:
	de = m.G1
	a3 = 0
	if base.B2i32(de == a3)|base.B2i32(a2 == a3) != 0 {
		goto aX
	}
	a5 = R
aY:
	dh = m.G1
	if dh == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dr = m.G1
	if dr == 1 {
		f = aj
		g = n
		h = F
		i = r
		j = e
		k = 12
		goto a
	}
	a7 = a6
	goto aq
aR:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	R = c2
	al = c3
	a1 = c4
	goto aS
a0:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	a6 = 0
	goto d
aT:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a2 = db
	goto aU
aV:
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	am = dd
	goto aW
aX:
	a4 = 1
	m.StepsLeft = b - 1
	df = Fn5168(m, am, R, al, a4)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == a4 {
		goto a0
	}
	a5 = df
	goto aY
aZ:
	a6 = a5
	goto d
ar:
	m.G0 = c + 80
	m.StepsLeft = b
	return a8
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bA, bB, bC, bD, bE, l, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var z, E, h, aw, aY, n, aZ, F, a0, bO, bP, bQ, bR, bS, bT, bU int32
	var i, bV, bW, a1, a2, d, W, G, bX, L, bY, X, a3, ax, Y, ay int32
	var bZ, a4, b0, b1, a5, az, A, g, b2, Z, b3, aA, b4, b5, aB, b6 int32
	var b7, a6, b8, aa, e, b9, N, ca, cb, cc, cd, ce, O, cf, cg, ch int32
	var ci, cj, H, a7, aC, a8, I, ck, cl, cm, cn, co, cp, cq, P, cr int32
	var cs, a9, ba, ab, B, ct, bb, cu, cv, f, cw, J, cx, cy, bc, bd int32
	var aD, Q, R, cz, ac, aE, aF, cA, be, cB, cC, bf, cD, cE, aG, cF int32
	var bg, cG, aH, bh, bi, cH, cI, cJ, ad, ae, af, cK, cL, cM, ag, ah int32
	var ai, aj, ak, cN, cO, cP, cQ, cR, cS, S, cT, cU, cV, bj, cW, j int32
	var cX, cY, bk, bl, aI, al, o, cZ, am, aJ, aK, c0, c1, c2, bm, c3 int32
	var bn, c4, K, c5, bo, T, c, k, c6, c7, bp, aL, c8, c9, bq, aM int32
	var da, db, dc, br, aN, aO, bs, U, an, bt, bu, aP, aQ, aR, dd, de int32
	var df, bv, C, p, q, dg, bw, dh, ao, di, dj, dk, V, dl, bx, dm int32
	var dn, do, by, aS, dp, ap, aq, ar, as, at, au, dq, bz, dr, ds, av int32
	var aT, aU, aV, aW, aX, dt, du, dv, r, s, t, u, v, w, x, dw int32
	var dx, dy, dz, dA, dB, y, dC, dD, dE int32
	var dF int64
	D = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	z = l0
	E = l1
	h = l2
	aw = l3
	aY = D
	n = D
	aZ = D
	F = D
	a0 = D
l:
	bO = m.G1
	if bO == 2 {
		goto m
	}
	i = D
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	d = aY
	W = aZ
	G = a0
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = W
r:
	bY = m.G1
	if bY == 0 {
		goto s
	}
	Y = E
	ay = L
t:
	bZ = m.G1
	a4 = 0
	if base.B2i32(bZ == a4)|base.B2i32(i == a4) != 0 {
		goto u
	}
	a5 = G
v:
	az = Y
	A = ay
	g = a5
e:
	b2 = m.G1
	if b2 != 0 {
		goto w
	}
	Z = d + 24
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aa = Z
	e = F
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	j = aa
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	aI = h
	al = n
	o = A
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	aK = aI
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bm = aK
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	T = j
	c = bm
	k = al
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	aP = T
	aQ = k
	aR = o
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
	bv = aP
R:
	C = bv
	p = aQ
	q = aR
b:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	ao = C
T:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 5) != 0 {
		goto U
	}
	V = c
V:
	dl = m.G1
	if z != 0 {
		goto W
	}
	bx = 1
X:
	if bx != 0 {
		goto Y
	}
	aS = V
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	ap = ao
	aq = aS
	ar = p
	as = q
	at = e
	au = g
f:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
ac:
	ds = m.G1
	if ds == 0 {
		goto ad
	}
	av = ap
	aT = aq
	aU = ar
	aV = as
	aW = at
	aX = au
g:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 8) != 0 {
		goto ae
	}
af:
	dv = m.G1
	if dv == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 36
	bE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = bF
	E = bN
	h = bG
	aw = bH
	aY = bI
	n = bK
	aZ = bJ
	F = bL
	a0 = bM
	goto l
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = x
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = w
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 36
	m.StepsLeft = b
	return 0
m:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	i = bU
	goto n
o:
	bW = m.G0
	a1 = bW - 32
	m.G0 = a1
	a2 = 0
	d = a1
	W = base.B2i32(z < a2)
	G = a2
	goto p
q:
	if W != 0 {
		ap = E
		aq = h
		ar = n
		as = W
		at = F
		au = G
		goto f
	}
	L = base.B2i32(z == 0)
	goto r
s:
	if L != 0 {
		az = E
		A = L
		g = G
		goto e
	}
	if z != 1 {
		ap = E
		aq = h
		ar = n
		as = L
		at = F
		au = G
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = 0
	ax = base.B2i32(X&1 == a3)
	if ax != a3 {
		Y = X
		ay = ax
		goto t
	}
	az = X
	A = ax
	g = X >> 1
	goto e
u:
	m.StepsLeft = b - 1
	b0 = Fn4175(m, Y)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = Y
		s = h
		t = n
		u = ay
		v = F
		w = G
		x = 0
		goto a
	}
	a5 = b0
	goto v
w:
	Z = az
	goto x
y:
	aA = 1
	m.StepsLeft = b - 1
	Fn514(m, Z, h, 0, aA)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aA {
		r = Z
		s = h
		t = n
		u = A
		v = F
		w = g
		x = aA
		goto a
	}
	goto z
A:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	a6 = 9
	b8 = base.I32_div_u_s(b7*a6+17, a6)
	aa = b8
	e = aB
	goto B
C:
	N = 0
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	H = aa
	a7 = N
	aC = N
	a8 = N
	I = N
ai:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	P = N
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	ab = a7
	B = a8
am:
	ct = m.G1
	bb = 0
	if base.B2i32(ct == bb)|base.B2i32(P == bb) != 0 {
		goto an
	}
	f = aC
ao:
	cw = m.G1
	if cw != 0 {
		goto ap
	}
	J = base.B2i32(f == 0)
aq:
	cx = m.G1
	if cx == 0 {
		goto ar
	}
	aD = J
	Q = B
	R = I
as:
	cz = m.G1
	if cz == 0 {
		goto at
	}
	aF = aD
au:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
aw:
	cC = m.G1
	if cC == 0 {
		goto ax
	}
	bf = aF
ay:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto az
	}
	aG = f + 20
	if R&1 != 0 {
		goto aA
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aG)))
	bg = cF
aB:
	*(*int32)(unsafe.Add(a, uint32(bg))) = H
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aH = aG
	bh = cG & 8
aC:
	if bh != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi != 0 {
		goto aF
	}
aG:
	cJ = m.G1
	if cJ == 0 {
		goto aH
	}
	ad = aH
	ae = Q
	af = R
d:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(P == 3) != 0 {
		goto aI
	}
aJ:
	cM = m.G1
	if cM == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		r = aa
		s = h
		t = n
		u = A
		v = e
		w = g
		x = 2
		goto a
	}
	j = bj
	goto D
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	H = cf
	a7 = cg
	aC = cj
	a8 = ch
	I = ci
	goto ai
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ak
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(S))) = H
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aj
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	bj = 0
	goto h
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	P = cq
	goto ak
al:
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	a9 = 1
	if uint32(H) <= uint32(a9) {
		goto aL
	}
	ba = H
aM:
	ab = cs
	B = ba<<2 + 16
	goto am
aL:
	ba = a9
	goto aM
an:
	m.StepsLeft = b - 1
	cu = Fn2749(m, ab, B, 17173520)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		ag = ab
		ah = aC
		ai = B
		aj = I
		ak = 0
		goto c
	}
	f = cu
	goto ao
ap:
	J = ab
	goto aq
ar:
	if J != 0 {
		ad = J
		ae = B
		af = I
		goto d
	}
	if f&3 != 0 {
		ad = J
		ae = B
		af = I
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy&31 != 12 {
		ad = J
		ae = B
		af = I
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = bc & -2
	aD = bd
	Q = bd
	R = bc
	goto as
at:
	ac = aD
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 17173520 {
		bf = ac
		goto ay
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	if aE != 0 {
		ac = aE
		goto aN
	}
	aF = aE
	goto au
av:
	m.StepsLeft = b - 1
	Fn2295(m, Q, 17173520)
	a = m.M
	b = m.StepsLeft
	be = 1
	cB = m.G1
	if cB == be {
		ag = aF
		ah = f
		ai = Q
		aj = R
		ak = be
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aH = bf
	bh = H
	goto aC
aA:
	bg = aG
	goto aB
aD:
	bi = cD
	goto aE
aF:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(P == 2) != 0 {
		goto aO
	}
aP:
	goto aG
aO:
	m.StepsLeft = b - 1
	Fn6705(m, f)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		ag = aH
		ah = f
		ai = Q
		aj = R
		ak = 2
		goto c
	}
	goto aP
aH:
	bj = f
	goto h
aI:
	m.StepsLeft = b - 1
	Fn2296(m, f, 16837345)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ag = ad
		ah = f
		ai = ae
		aj = af
		ak = 3
		goto c
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if j&3 != 0 {
		av = j
		aT = h
		aU = n
		aV = A
		aW = e
		aX = g
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if cY&31 != 12 {
		av = j
		aT = h
		aU = n
		aV = A
		aW = e
		aX = g
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bl = bk & -2
	aI = bl
	al = bk
	o = bl
	goto F
G:
	am = aI
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am == 17173520 {
		bm = am
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if aJ != 0 {
		am = aJ
		goto aQ
	}
	aK = aJ
	goto H
I:
	m.StepsLeft = b - 1
	Fn2295(m, o, 17173520)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = j
		s = aK
		t = al
		u = o
		v = e
		w = g
		x = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bn = j + 20
	if al&1 == 0 {
		goto aR
	}
	K = bn
aS:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+12)) = uint16(c5)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	T = bo
	c = K
	k = base.I32_extend16_s(bo)
	goto N
aR:
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	K = c4
	goto aS
O:
	switch T {
	case 0:
		goto aT
	case 1:
		goto i
	case 2:
		goto aU
	case 3:
		goto j
	default:
	}
	switch T - 65533 {
	case 0:
		goto j
	default:
	case 2:
		goto i
	}
aU:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	if 0 < k {
		goto aV
	}
	br = -2
aW:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(br)
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = base.B2i32(uint32(aN) < uint32(aO))
	if uint32(aN) < uint32(aO) {
		goto aX
	}
	U = aO
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	an = U << 2
	if an != 0 {
		goto aZ
	}
a0:
	bu = base.B2i32(uint32(U*9) < 2)
	if uint32(U*9) < 2 {
		C = bu
		p = an
		q = bs
		goto b
	}
	aP = bu
	aQ = an
	aR = bs
	goto P
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bq = 0
	aM = base.B2i32(k <= bq)
	if aM == bq {
		goto a1
	}
	db = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(db)
	C = aM
	p = k
	q = o
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	bp = 0
	aL = base.B2i32(k <= bp)
	if aL == bp {
		goto a2
	}
	c9 = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c9)
	C = aL
	p = k
	q = o
	goto b
aT:
	c7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c7)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	C = T
	p = k
	q = o
	goto b
a2:
	c8 = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c8)
	C = aL
	p = k
	q = o
	goto b
a1:
	da = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(da)
	C = aM
	p = k
	q = o
	goto b
aV:
	br = 2
	goto aW
aX:
	U = aN
	goto aY
aZ:
	bt = 16
	base.MemoryCopy(m, c+bt, e+bt, an)
	goto a0
Q:
	m.StepsLeft = b - 1
	de = Fn522(m, c, aw, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		r = aP
		s = c
		t = aQ
		u = aR
		v = e
		w = g
		x = 4
		goto a
	}
	bv = de
	goto R
S:
	bw = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	dF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = dF
	ao = dh
	goto T
U:
	m.StepsLeft = b - 1
	dj = Fn511(m, d)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		r = ao
		s = c
		t = p
		u = q
		v = e
		w = g
		x = 5
		goto a
	}
	V = dj
	goto V
W:
	bx = dl
	goto X
Y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 6) != 0 {
		goto a3
	}
	by = V
a4:
	aS = by
	goto Z
a3:
	m.StepsLeft = b - 1
	dn = Fn468(m, V)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		r = ao
		s = V
		t = p
		u = q
		v = e
		w = g
		x = 6
		goto a
	}
	by = dn
	goto a4
aa:
	m.G0 = d + 32
	m.StepsLeft = b
	return aS
ab:
	bz = 1
	m.StepsLeft = b - 1
	Fn6875(m, z, 0, bz)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == bz {
		r = ap
		s = aq
		t = ar
		u = as
		v = at
		w = au
		x = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn2296(m, av, 16837345)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = av
		s = aT
		t = aU
		u = aV
		v = aW
		w = aX
		x = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, X, Y, Z, aa, ab, ac, ad, ae, k, af, ba, bb, bc, bd, be int64
	var bf, bg, bh, ag, as, bi, at, I, au, bj, av, x, aw, J, ax, K int64
	var ay, y, az, l, bk, bl, bm, bn, bo, bp, bq, br, cb, bs, bt, bu int64
	var ah, aA, L, aB, bv, aC, z, aD, N, aE, A, aF, O, aG, bw, aH int64
	var cc, cd, aI, aJ, bx, ce, by, bz, bA, cf, cg, ai, aj, bB, bC, bD int64
	var bE, bF, bG, bH, bI, ak, aK, bJ, aL, P, aM, bK, aN, B, aO, Q int64
	var aP, R, aQ, C, aR, n, bL, bM, bN, bO, bP, bQ, bR, bS, ch, bT int64
	var bU, bV, al, aS, S, aT, bW, aU, D, aV, T, aW, E, aX, U, aY int64
	var bX, aZ, ci, cj, a0, a1, bY, ck, bZ, b0, b1, o, c, d, e, f int64
	var g, h, i, p, q, r, s, t, u, v int64
	var w, F, cl, b2, b3, b4, am, V, a2, b5, a3, a4, G, a5, an, ao int32
	var b6, b7, cm, ap, W, a6, b8, a7, a8, H, a9, aq, ar, b9, ca int32
	if l1 != 0 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		X = 56
		Y = 65280
		Z = 40
		aa = 16711680
		ab = 24
		ac = 4278190080
		ad = 8
		ae = j<<(uint(X)%64) | j&Y<<(uint(Z)%64) | (j&aa<<(uint(ab)%64) | j&ac<<(uint(ad)%64)) | (int64(uint64(j)>>(uint(ad)%64))&ac | int64(uint64(j)>>(uint(ab)%64))&aa | (int64(uint64(j)>>(uint(Z)%64))&Y | int64(uint64(j)>>(uint(X)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ae
		k = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		af = k<<(uint(X)%64) | k&Y<<(uint(Z)%64) | (k&aa<<(uint(ab)%64) | k&ac<<(uint(ad)%64)) | (int64(uint64(k)>>(uint(ad)%64))&ac | int64(uint64(k)>>(uint(ab)%64))&aa | (int64(uint64(k)>>(uint(Z)%64))&Y | int64(uint64(k)>>(uint(X)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = af
		w = l0 + 80
		F = int32(uint32(base.I32_wrap_i64(j))>>3) & 127
		if F != 0 {
			cl = 128
			*(*uint8)(unsafe.Add(a, uint32(F+w))) = uint8(cl)
			b2 = F + 1
			if uint32(F) <= 111 {
				b3 = 111 - F
				if b3 == 0 {
					ai = af
					aj = ae
				} else {
					base.MemoryFill(m, w+b2, int32(0), b3)
					ai = af
					aj = ae
				}
			} else {
				if F == 127 {
				} else {
					b4 = F ^ 127
					if b4 == 0 {
					} else {
						base.MemoryFill(m, w+b2, int32(0), b4)
					}
				}
				am = l0 + 80
				ba = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				bb = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				bc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				bd = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				be = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				bf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				bh = *(*int64)(unsafe.Add(a, uint32(l0)))
				as = bc
				at = be
				au = bg
				av = ba
				aw = bb
				ax = bd
				ay = bf
				az = bh
				a2 = 0
				ag = as
				bi = at
				I = au
				bj = av
				x = aw
				J = ax
				K = ay
				y = az
				V = a2
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					l = *(*int64)(unsafe.Add(a, uint32(w+V)))
					bk = 56
					bl = 65280
					bm = 40
					bn = 16711680
					bo = 24
					bp = 4278190080
					bq = 8
					br = l<<(uint(bk)%64) | l&bl<<(uint(bm)%64) | (l&bn<<(uint(bo)%64) | l&bp<<(uint(bq)%64)) | (int64(uint64(l)>>(uint(bq)%64))&bp | int64(uint64(l)>>(uint(bo)%64))&bn | (int64(uint64(l)>>(uint(bm)%64))&bl | int64(uint64(l)>>(uint(bk)%64))))
					*(*int64)(unsafe.Add(a, uint32(l0+V+80))) = br
					cb = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
					bs = cb + (br + (bi + (base.I64_rotl(x, int64(50)) ^ base.I64_rotl(x, int64(46)) ^ base.I64_rotl(x, int64(23))) + (J ^ (J^ag)&x)))
					bt = bs + (base.I64_rotl(y, int64(36)) ^ base.I64_rotl(y, int64(30)) ^ base.I64_rotl(y, int64(25)) + (y&(I^K) ^ I&K))
					bu = bj + bs
					b5 = V + 8
					if b5 != 128 {
						as = x
						at = J
						au = y
						av = K
						aw = bu
						ax = ag
						ay = I
						az = bt
						a2 = b5
						ag = as
						bi = at
						I = au
						bj = av
						x = aw
						J = ax
						K = ay
						y = az
						V = a2
						continue
					}
					break
					break
				}
				a4 = 17274096
				aA = x
				aB = y
				aC = J
				aD = bu
				aE = ag
				aF = bt
				aG = I
				aH = K
				a5 = 30
				a3 = a4
				ah = aA
				L = aB
				bv = aC
				z = aD
				N = aE
				A = aF
				O = aG
				bw = aH
				G = a5
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					an = 15
					ao = 3
					b6 = am + (G-14)&an<<(uint(ao)%32)
					cc = *(*int64)(unsafe.Add(a, uint32(b6)))
					cd = *(*int64)(unsafe.Add(a, uint32(am+(G-5)&an<<(uint(ao)%32))))
					aI = *(*int64)(unsafe.Add(a, uint32(am+(G-13)&an<<(uint(ao)%32))))
					aJ = *(*int64)(unsafe.Add(a, uint32(am+G&an<<(uint(ao)%32))))
					bx = cc + (cd + (base.I64_rotl(aI, int64(63)) ^ base.I64_rotl(aI, int64(56)) ^ int64(uint64(aI)>>7)) + (base.I64_rotl(aJ, int64(45)) ^ base.I64_rotl(aJ, int64(3)) ^ int64(uint64(aJ)>>6)))
					*(*int64)(unsafe.Add(a, uint32(b6))) = bx
					ce = *(*int64)(unsafe.Add(a, uint32(a3)))
					by = bx + (ce + (bv + (base.I64_rotl(z, int64(50)) ^ base.I64_rotl(z, int64(46)) ^ base.I64_rotl(z, int64(23))) + (N ^ (N^ah)&z)))
					bz = base.I64_rotl(A, int64(36)) ^ base.I64_rotl(A, int64(30)) ^ base.I64_rotl(A, int64(25)) + (A&(L^O) ^ L&O) + by
					bA = by + bw
					b7 = G + 1
					if b7 != 94 {
						a4 = a3 + 8
						aA = z
						aB = A
						aC = N
						aD = bA
						aE = ah
						aF = bz
						aG = L
						aH = O
						a5 = b7
						a3 = a4
						ah = aA
						L = aB
						bv = aC
						z = aD
						N = aE
						A = aF
						O = aG
						bw = aH
						G = a5
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+56)) = N + be
				*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ah + bd
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = z + bc
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA + bb
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O + ba
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L + bf
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A + bg
				*(*int64)(unsafe.Add(a, uint32(l0))) = bz + bh
				base.MemoryFill(m, w, int32(0), int32(112))
				cf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				cg = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				ai = cg
				aj = cf
			}
		} else {
			base.MemoryFill(m, w, int32(0), int32(112))
			cm = 128
			*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cm)
			ai = af
			aj = ae
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+200)) = aj
		*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ai
		ap = l0 + 80
		bB = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		bC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		bD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		bE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		bF = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		bG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		bH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		bI = *(*int64)(unsafe.Add(a, uint32(l0)))
		aK = bD
		aL = bF
		aM = bH
		aN = bB
		aO = bC
		aP = bE
		aQ = bG
		aR = bI
		a6 = 0
		ak = aK
		bJ = aL
		P = aM
		bK = aN
		B = aO
		Q = aP
		R = aQ
		C = aR
		W = a6
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			n = *(*int64)(unsafe.Add(a, uint32(w+W)))
			bL = 56
			bM = 65280
			bN = 40
			bO = 16711680
			bP = 24
			bQ = 4278190080
			bR = 8
			bS = n<<(uint(bL)%64) | n&bM<<(uint(bN)%64) | (n&bO<<(uint(bP)%64) | n&bQ<<(uint(bR)%64)) | (int64(uint64(n)>>(uint(bR)%64))&bQ | int64(uint64(n)>>(uint(bP)%64))&bO | (int64(uint64(n)>>(uint(bN)%64))&bM | int64(uint64(n)>>(uint(bL)%64))))
			*(*int64)(unsafe.Add(a, uint32(l0+W+80))) = bS
			ch = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
			bT = ch + (bS + (bJ + (base.I64_rotl(B, int64(50)) ^ base.I64_rotl(B, int64(46)) ^ base.I64_rotl(B, int64(23))) + (Q ^ (Q^ak)&B)))
			bU = bT + (base.I64_rotl(C, int64(36)) ^ base.I64_rotl(C, int64(30)) ^ base.I64_rotl(C, int64(25)) + (C&(P^R) ^ P&R))
			bV = bK + bT
			b8 = W + 8
			if b8 != 128 {
				aK = B
				aL = Q
				aM = C
				aN = R
				aO = bV
				aP = ak
				aQ = P
				aR = bU
				a6 = b8
				ak = aK
				bJ = aL
				P = aM
				bK = aN
				B = aO
				Q = aP
				R = aQ
				C = aR
				W = a6
				continue
			}
			break
			break
		}
		a8 = 17274096
		aS = B
		aT = C
		aU = Q
		aV = bV
		aW = ak
		aX = bU
		aY = P
		aZ = R
		a9 = 30
		a7 = a8
		al = aS
		S = aT
		bW = aU
		D = aV
		T = aW
		E = aX
		U = aY
		bX = aZ
		H = a9
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aq = 15
			ar = 3
			b9 = ap + (H-14)&aq<<(uint(ar)%32)
			ci = *(*int64)(unsafe.Add(a, uint32(b9)))
			cj = *(*int64)(unsafe.Add(a, uint32(ap+(H-5)&aq<<(uint(ar)%32))))
			a0 = *(*int64)(unsafe.Add(a, uint32(ap+(H-13)&aq<<(uint(ar)%32))))
			a1 = *(*int64)(unsafe.Add(a, uint32(ap+H&aq<<(uint(ar)%32))))
			bY = ci + (cj + (base.I64_rotl(a0, int64(63)) ^ base.I64_rotl(a0, int64(56)) ^ int64(uint64(a0)>>7)) + (base.I64_rotl(a1, int64(45)) ^ base.I64_rotl(a1, int64(3)) ^ int64(uint64(a1)>>6)))
			*(*int64)(unsafe.Add(a, uint32(b9))) = bY
			ck = *(*int64)(unsafe.Add(a, uint32(a7)))
			bZ = bY + (ck + (bW + (base.I64_rotl(D, int64(50)) ^ base.I64_rotl(D, int64(46)) ^ base.I64_rotl(D, int64(23))) + (T ^ (T^al)&D)))
			b0 = base.I64_rotl(E, int64(36)) ^ base.I64_rotl(E, int64(30)) ^ base.I64_rotl(E, int64(25)) + (E&(S^U) ^ S&U) + bZ
			b1 = bZ + bX
			ca = H + 1
			if ca != 94 {
				a8 = a7 + 8
				aS = D
				aT = E
				aU = T
				aV = b1
				aW = al
				aX = b0
				aY = S
				aZ = U
				a9 = ca
				a7 = a8
				al = aS
				S = aT
				bW = aU
				D = aV
				T = aW
				E = aX
				U = aY
				bX = aZ
				H = a9
				continue
			}
			break
			break
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = T + bF
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = al + bE
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = D + bD
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b1 + bC
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U + bB
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S + bG
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E + bH
		*(*int64)(unsafe.Add(a, uint32(l0))) = b0 + bI
		o = *(*int64)(unsafe.Add(a, uint32(l0)))
		c = 56
		d = 65280
		e = 40
		f = 16711680
		g = 24
		h = 4278190080
		i = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
		q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
		r = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))
		s = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))
		t = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))
		u = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))
		v = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = v<<(uint(c)%64) | v&d<<(uint(e)%64) | (v&f<<(uint(g)%64) | v&h<<(uint(i)%64)) | (int64(uint64(v)>>(uint(i)%64))&h | int64(uint64(v)>>(uint(g)%64))&f | (int64(uint64(v)>>(uint(e)%64))&d | int64(uint64(v)>>(uint(c)%64))))
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(208))
	m.StepsLeft = b
	return 1
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var T, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, c, z, h, k, A, B, U, V, ai, aj, aV, aW, aX, aY, aZ int32
	var a0, a1, l, a2, w, W, a3, a4, i, ak, al, am, an, a5, ao, ap int32
	var aq, C, ar, X, Y, a6, j, x, D, E, F, G, Z, a7, as, at int32
	var a8, a9, b, ba, au, aa, ab, ac, bb, bc, bd, H, I, n, be, bf int32
	var av, bg, ad, bh, bi, bj, bk, J, K, L, bl, aw, bm, bn, ae, bo int32
	var bp, bq, br, N, y, O, bs, bt, bu, af, bv, ax, bw, bx, P, Q int32
	var R, by, ay, bz, bA, o, bB, az, bC, S, ag, bD, bE, bF, aA, ah int32
	var bG, bH, bI, aB, bJ, aC, aD, bK, bL, aE, bM, aF, e, bN, p, q int32
	var r, s, t, u, v, bO, bP, bQ, bR, bS, bT, g, bU, bV, bW int32
	T = 0
	aG = m.G1
	if aG == 2 {
		goto d
	}
	c = l0
	z = l1
	h = l2
	k = l3
	A = l4
	B = l5
	U = l6
	V = 8
	ai = T
	aj = T
e:
	aV = m.G1
	if aV == 2 {
		goto f
	}
	l = T
g:
	a2 = m.G1
	if a2 == 0 {
		goto h
	}
	w = ai
	W = aj
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	j = z
	x = h
	D = B
	E = U
	F = V
	G = w
	Z = W
k:
	a7 = m.G1
	as = 0
	if base.B2i32(a7 == as)|base.B2i32(l == as) != 0 {
		goto l
	}
	b = D
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	H = x
	I = F
	n = G
o:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
	ad = I
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	J = H
	K = E
	L = ad
s:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto t
	}
	ae = L
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	N = J
	y = K
	O = ae
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	af = n
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	P = N
	Q = O
	R = af
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	o = R
C:
	bB = m.G1
	if bB == 0 {
		goto D
	}
	S = P
	ag = Q
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	ah = j
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 5) != 0 {
		goto H
	}
	aB = c
I:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	aC = aB
	aD = ah
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aF = o
M:
	e = aF
a:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 40
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aL
	z = aU
	h = aN
	k = aO
	A = aP
	B = aQ
	U = aR
	V = aM
	ai = aS
	aj = aT
	goto e
b:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = v
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Z
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = d
	return 0
f:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto g
h:
	w = -6
	W = base.B2i32(B == 0)
	goto i
j:
	if W != 0 {
		e = w
		goto a
	}
	if U != 56 {
		e = w
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a4 != 49 {
		e = w
		goto a
	}
	i = -2
	if c == 0 {
		e = i
		goto a
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al == ak {
		goto O
	}
	an = al
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 == 0 {
		goto Q
	}
R:
	if h < 0 {
		goto S
	}
	if uint32(h) < 16 {
		goto T
	}
	ap = 2
	aq = h - 16
U:
	C = aq
	ar = ap
	X = 1
V:
	if 4 < uint32(A) {
		e = i
		goto a
	}
	if z == -1 {
		goto W
	}
	Y = z
X:
	if 9 < uint32(Y) {
		e = i
		goto a
	}
	if V != 8 {
		e = i
		goto a
	}
	if uint32(k-10) < 4294967287 {
		e = i
		goto a
	}
	if uint32(C-16) < 4294967288 {
		e = i
		goto a
	}
	if X&base.B2i32(C == 8) != 0 {
		e = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	j = Y
	x = C
	D = an
	E = X
	F = a6
	G = -4
	Z = ar
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	am = 752
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = am
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 753
	goto R
S:
	if uint32(h) < 4294967281 {
		e = i
		goto a
	}
	ao = 0
	ap = ao
	aq = ao - h
	goto U
T:
	C = h
	ar = 1
	X = 0
	goto V
W:
	Y = 6
	goto X
l:
	at = 1
	m.StepsLeft = d - 1
	a8 = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, F, at, 5828)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == at {
		p = j
		q = x
		r = D
		s = E
		t = F
		u = G
		v = 0
		goto b
	}
	b = a8
	goto m
n:
	if b == 0 {
		e = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k + 7
	au = int32(128) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if x == 8 {
		goto Y
	}
	aa = x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au - ab
	ac = ab << (uint(aa) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bb = base.I32_div_u_s((k+9)&255, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac - ab
	bc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = bd
	I = bc
	n = ac
	goto o
Y:
	aa = 9
	goto Z
p:
	m.StepsLeft = d - 1
	bf = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, I, n, 2)
	a = m.M
	d = m.StepsLeft
	av = 1
	bg = m.G1
	if bg == av {
		p = j
		q = H
		r = b
		s = E
		t = I
		u = n
		v = av
		goto b
	}
	ad = bf
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = bk
	K = bi
	L = bj
	goto s
t:
	aw = 2
	m.StepsLeft = d - 1
	bm = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, L, J, aw)
	a = m.M
	d = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		p = j
		q = J
		r = b
		s = K
		t = L
		u = n
		v = aw
		goto b
	}
	ae = bm
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = br
	y = bp
	O = bq
	goto w
x:
	m.StepsLeft = d - 1
	bt = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, O, N, 2)
	a = m.M
	d = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = j
		q = N
		r = b
		s = y
		t = O
		u = n
		v = 3
		goto b
	}
	af = bt
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	ax = int32(64) << (uint(k) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ax
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = bx
	Q = bw
	R = ax
	goto A
B:
	ay = 4
	m.StepsLeft = d - 1
	bz = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, R, ay)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		p = j
		q = P
		r = b
		s = y
		t = Q
		u = R
		v = ay
		goto b
	}
	o = bz
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az << 2
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = az
	ag = base.B2i32(bC == 0)
	goto E
F:
	if ag != 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bE == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bF == 0 {
		goto c
	}
	if o != 0 {
		aC = c
		aD = j
		goto K
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 666
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	ah = aA
	goto G
H:
	m.StepsLeft = d - 1
	bH = Fn1150(m, c)
	a = m.M
	d = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = ah
		q = S
		r = b
		s = y
		t = ag
		u = o
		v = 5
		goto b
	}
	aB = bH
	goto I
J:
	m.StepsLeft = d
	return -4
L:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	bL = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = S + o
	aE = 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = S*aE - aE
	m.StepsLeft = d - 1
	bM = Fn1151(m, aC)
	a = m.M
	d = m.StepsLeft
	aF = bM
	goto M
N:
	m.StepsLeft = d
	return e
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, t, bR, bS, bT, bU, bV, bW, bX, bY, f int32
	var g, r, A, B, aX, aY, C, bZ, b0, b1, b2, b3, b4, b5, e, b6 int32
	var b7, aZ, w, s, b8, b9, a0, a1, ax, D, E, ca, F, a2, ay, az int32
	var aA, cb, a3, cc, cd, a4, aB, ce, a5, cf, aC, cg, ch, a6, aD, a7 int32
	var ci, cj, c, S, G, h, ck, a8, cl, aE, cm, cn, co, cp, cq, a9 int32
	var cr, cs, x, ba, ct, cu, cv, cw, cx, cy, cz, aF, cA, bb, T, bc int32
	var cB, U, cC, bd, cD, cE, aG, cF, H, be, cG, cH, aH, cI, cJ, bf int32
	var cK, bg, cL, bh, bi, bj, cM, cN, cO, cP, cQ, cR, bk, cS, cT, cU int32
	var aI, bl, cV, V, cW, bm, y, d, cX, bn, cY, q, W, z, cZ, c0 int32
	var c1, X, c2, c3, bo, aJ, c4, c5, c6, Y, c7, Z, aa, c8, c9, da int32
	var bp, bq, ab, db, dc, ac, dd, ad, de, df, dg, dh, di, dj, br, dk int32
	var dl, ae, aK, dm, dn, do, dp, dq, dr, ds, dt, bs, bt, du, dv, bu int32
	var dw, dx, dy, dz, dA, dB, dC, bv, dD, dE, dF, bw, dG, I, dH, dI int32
	var dJ, dK, dL, dM, af, ag, ah, dN, dO, dP, aL, dQ, bx, by, bz, ai int32
	var aj, ak, dR, dS, J, dT, aM, dU, dV, dW, dX, dY, al, dZ, d0, d1 int32
	var d2, aN, am, bA, bB, d3, d4, d5, d6, d7, d8, d9, bC, ea, eb, aO int32
	var bD, aP, aQ, ec, bE, bF, ed, ee, bG, ef, eg, eh, ei, ej, ek, el int32
	var an, em, en, eo, bH, ep, aR, eq, ao, er, bI, aS, es, et, eu, bJ int32
	var bK, ev, K, L, N, O, P, Q, ew, ex, ey, bL, ap, aq, aT, aU int32
	var aV, ez, eA, ar, eB, eC, eD, R, as, at, au, av, aw, eE, aW, eF int32
	var eG, i, j, k, l, n, o, p, eH, eI, eJ, eK, eL, eM, u, eN int32
	var eO, eP int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	f = l0
	g = l1
	r = l2
	A = v
	B = v
	aX = v
	aY = v
	C = v
j:
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	e = v
l:
	b6 = m.G1
	if b6 == 0 {
		goto m
	}
	w = aX
	s = aY
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	ax = A
	D = B
	E = w
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	az = ax
	aA = C
r:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(e == a3) != 0 {
		goto s
	}
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	a4 = az
	aB = aA
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	c = a4
	S = D
	G = E
	h = aB
x:
	ck = m.G1
	if h != 0 {
		goto y
	}
	a8 = 1
z:
	if a8 == 0 {
		y = f
		d = S
		goto e
	}
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	V = S
B:
	cW = m.G1
	if cW == 0 {
		goto C
	}
	y = f
	d = V
e:
	cX = m.G1
	if cX == 0 {
		goto D
	}
	q = y
	W = g
	z = G
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	X = W
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	aJ = X
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	Y = aJ
M:
	c7 = m.G1
	if c7 == 0 {
		goto N
	}
	Z = Y
	aa = z
O:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	bp = Z
Q:
	bq = bp
	ab = aa
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bq
T:
	dd = m.G1
	if dd == 0 {
		goto U
	}
	ad = ac
V:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	I = d
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	af = ad
	ag = ab
	ah = h
Z:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	aL = af
ab:
	dQ = m.G1
	if dQ == 0 {
		goto ac
	}
	by = aL
ad:
	bz = by
	ai = I
	aj = ag
	ak = ah
ae:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	J = bz
ag:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 7) != 0 {
		goto ah
	}
	aR = q
ai:
	eq = m.G1
	if eq != 0 {
		goto aj
	}
	ao = base.B2i32(aR == 0)
ak:
	er = m.G1
	if er == 0 {
		goto al
	}
	aS = ao
am:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	bJ = aS
ao:
	bK = bJ
ap:
	ev = m.G1
	if ev == 0 {
		goto aq
	}
	K = bK
	L = J
	N = c
	O = ai
	P = aj
	Q = ak
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
as:
	ey = m.G1
	if ey == 0 {
		goto at
	}
	bL = K
	ap = L
	aq = N
	aT = O
	aU = P
	aV = Q
au:
	ez = m.G1
	if ez == 0 {
		goto av
	}
	ar = bL
aw:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	eD = m.G1
	if eD == 0 {
		goto az
	}
	R = ar
	as = ap
	at = aq
	au = aT
	av = aU
	aw = aV
c:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
aB:
	eG = m.G1
	if eG == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = bR
	g = bY
	r = bS
	A = bT
	B = bV
	aX = bU
	aY = bW
	C = bX
	goto j
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = p
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 32
	m.StepsLeft = b
	return 0
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto l
m:
	b7 = m.G0
	aZ = b7 - 16
	m.G0 = aZ
	w = base.B2i32(r == 0)
	s = aZ
	goto n
o:
	if w != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	if r&3 != 0 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9&31 != 12 {
		K = f
		L = g
		N = A
		O = B
		P = w
		Q = C
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a1 = a0 & -2
	ax = a1
	D = a0
	E = a1
	goto p
q:
	F = ax
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(F == 17885072)
	if F == 17885072 {
		a4 = F
		aB = a2
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ay != 0 {
		F = ay
		goto aD
	}
	az = ay
	aA = a2
	goto r
s:
	m.StepsLeft = b - 1
	Fn2295(m, E, 17885072)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		i = f
		j = g
		k = az
		l = D
		n = E
		o = aA
		p = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a5 = r + 20
	if D&1 == 0 {
		goto aE
	}
	aC = a5
aF:
	if f <= 0 {
		R = f
		as = g
		at = aC
		au = D
		av = E
		aw = aB
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f<<2+g-4)))
	ch = m.G0
	a6 = 16
	aD = ch - a6
	m.G0 = aD
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a7
	ci = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	m.StepsLeft = b - 1
	cj = Fn6861(m, ci)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + a6
	c = aC
	S = 2
	G = cg
	h = base.B2i32(cj == 0)
	goto x
aE:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	aC = cf
	goto aF
y:
	a8 = ck
	goto z
A:
	aE = 0
	cm = m.G1
	if cm == 2 {
		goto aG
	}
	x = G
	ba = aE
aH:
	ct = m.G1
	if ct == 2 {
		goto aI
	}
	aF = aE
aJ:
	cA = m.G1
	if cA == 0 {
		goto aK
	}
	T = ba
	bc = aE
aL:
	cB = m.G1
	if cB == 0 {
		goto aM
	}
	U = T
aN:
	cC = m.G1
	bd = 0
	if base.B2i32(cC == bd)|base.B2i32(aF == bd) != 0 {
		goto aO
	}
	aG = x
aP:
	cF = m.G1
	if cF == 0 {
		goto aQ
	}
	H = aG
	be = U
aR:
	cG = m.G1
	if cG == 0 {
		goto aS
	}
	aH = be
aT:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aF == 1) != 0 {
		goto aU
	}
	bg = H
aV:
	cL = m.G1
	if cL == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bl = 1
	cV = m.G1
	if cV == bl {
		i = f
		j = g
		k = c
		l = S
		n = G
		o = h
		p = bl
		goto a
	}
	V = aI
	goto B
aG:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a9)))
	cs = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	x = cr
	ba = cs
	goto aH
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = bj
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	aI = 0
	goto d
aI:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aF = cz
	goto aJ
aK:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	T = bb
	bc = bb & 32768
	goto aL
aM:
	if bc != 0 {
		H = x
		be = T
		goto aR
	}
	U = int32(uint32(T)>>16) & 15
	goto aN
aO:
	m.StepsLeft = b - 1
	cD = Fn3019(m, x, U)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		bh = x
		bi = U
		bj = 0
		goto f
	}
	aG = cD
	goto aP
aQ:
	aI = aG
	goto d
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(H+28)))
	aH = cH
	goto aT
aU:
	m.StepsLeft = b - 1
	cJ = Fn3019(m, H, aH)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cK = m.G1
	if cK == bf {
		bh = H
		bi = aH
		bj = bf
		goto f
	}
	bg = cJ
	goto aV
aW:
	aI = bg
	goto d
C:
	bm = f - 1
	if bm != 0 {
		y = bm
		d = V
		goto e
	}
	R = 0
	as = g
	at = c
	au = V
	av = G
	aw = h
	goto c
D:
	bn = base.B2i32(y != 1)
	if y != 1 {
		R = y
		as = g
		at = c
		au = d
		av = bn
		aw = h
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	q = cY
	W = c + 20
	z = bn
	goto E
F:
	m.StepsLeft = b - 1
	c0 = Fn1161(m, W, -15)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = q
		j = W
		k = c
		l = d
		n = z
		o = h
		p = 2
		goto a
	}
	X = c0
	goto G
H:
	if X != 0 {
		bL = q
		ap = X
		aq = c
		aT = d
		aU = z
		aV = h
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = c3 | 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	aJ = bo
	goto I
J:
	m.StepsLeft = b - 1
	Fn1295(m, c)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = q
		j = aJ
		k = c
		l = d
		n = z
		o = h
		p = 3
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = d
	Y = base.B2i32(d == 2)
	goto M
N:
	if Y != 0 {
		bq = Y
		ab = z
		goto R
	}
	Z = c + 136
	aa = c + 132
	goto O
P:
	m.StepsLeft = b - 1
	c9 = Fn3338(m, d, aa, Z, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = q
		j = Z
		k = c
		l = d
		n = aa
		o = h
		p = 4
		goto a
	}
	bp = c9
	goto Q
S:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ac = base.B2i32(dc == 0)
	goto T
U:
	if ac != 0 {
		bz = ac
		ai = d
		aj = ab
		ak = h
		goto ae
	}
	ad = s + 12
	goto V
W:
	df = m.G1
	if df == 2 {
		goto aX
	}
	ae = d
	aK = ad
aY:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aZ
	}
	bs = 0
a0:
	if base.B2i32(dm == 0)|base.B2i32(bs == 0) != 0 {
		goto a1
	}
	bu = ae
a2:
	dw = m.G1
	if dw == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		i = q
		j = ad
		k = c
		l = d
		n = ab
		o = h
		p = 5
		goto a
	}
	I = bw
	goto X
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(br)))
	dl = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ae = dk
	aK = dl
	goto aY
a4:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bt
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	bw = 0
	goto g
aZ:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bs = dt
	goto a0
a1:
	bt = 0
	m.StepsLeft = b - 1
	du = Fn6632(m, ae, aK, bt)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a4
	}
	bu = du
	goto a2
a3:
	bw = bu
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = I
	dI = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	af = dM
	ag = dL
	ah = dJ
	goto Z
aa:
	m.StepsLeft = b - 1
	dO = Fn6634(m, ah, ag, I, af)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = q
		j = af
		k = c
		l = I
		n = ag
		o = ah
		p = 6
		goto a
	}
	aL = dO
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aL
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bx
	by = bx
	goto ad
af:
	dS = *(*int32)(unsafe.Add(a, _consts[15]))
	J = dS
	goto ag
ah:
	aM = 0
	dU = m.G1
	if dU == 2 {
		goto a5
	}
	aN = q
	am = J
	bA = aM
	bB = aM
a6:
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	bC = aM
a8:
	ea = m.G1
	if ea == 0 {
		goto a9
	}
	aP = bA
	aQ = bB
ba:
	ec = m.G1
	bE = 0
	if base.B2i32(ec == bE)|base.B2i32(bC == bE) != 0 {
		goto bb
	}
	bG = am
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		i = q
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 7
		goto a
	}
	aR = bH
	goto ai
a5:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 16
	dY = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	d0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aN = dZ
	am = d0
	bA = d2
	bB = d1
	goto a6
be:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bF
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aN
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aP
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bH = 0
	goto h
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bC = d9
	goto a8
a9:
	eb = m.G0
	aO = eb - 16
	m.G0 = aO
	bD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bD
	aP = bD
	aQ = aO
	goto ba
bb:
	bF = 0
	m.StepsLeft = b - 1
	ed = Fn6909(m, aP, aN, am, bF)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto be
	}
	bG = ed
	goto bc
bd:
	m.G0 = aQ + 16
	bH = bG
	goto h
aj:
	ao = aR
	goto ak
al:
	if ao != 0 {
		bK = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	aS = bI
	goto am
an:
	m.StepsLeft = b - 1
	et = Fn2422(m, 857, r, 0, 2, s)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = aS
		j = J
		k = c
		l = ai
		n = aj
		o = ak
		p = 8
		goto a
	}
	bJ = et
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return r
ar:
	m.StepsLeft = b - 1
	Fn2296(m, r, 16860675)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		i = K
		j = L
		k = N
		l = O
		n = P
		o = Q
		p = 9
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	ar = eA
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1268(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		i = ar
		j = ap
		k = aq
		l = aT
		n = aU
		o = aV
		p = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aW = 1
	m.StepsLeft = b - 1
	Fn6875(m, R, aW, aW)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == aW {
		i = R
		j = as
		k = at
		l = au
		n = av
		o = aw
		p = 11
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, bI, bJ, bK, bL, bM, s, bN, bO, bP, bQ, bR, bS, bT, g, d int32
	var aM, aN, H, ag, A, bU, bV, bW, bX, bY, bZ, b0, h, b1, b2, aO int32
	var ah, b, b3, aP, b4, I, J, b5, aQ, aR, b6, b7, b8, b9, ca, cb int32
	var cc, r, cd, ce, cf, cg, ch, ci, cj, aS, ck, aT, cl, cm, cn, aU int32
	var co, cp, aV, aW, cq, cr, cs, ct, cu, cv, aX, cw, cx, cy, cz, cA int32
	var aY, cB, B, cC, ai, cD, cE, cF, K, C, D, cG, cH, aZ, cI, aj int32
	var cJ, L, a0, a1, a2, a3, a4, a5, a6, a7, ak, e, f, i, t, cK int32
	var cL, N, cM, al, cN, cO, cP, cQ, cR, a8, cS, cT, O, a9, cU, cV int32
	var cW, cX, cY, cZ, c0, ba, c1, bb, u, bc, c2, c3, c4, bd, c5, c6 int32
	var am, c7, be, c8, c9, da, db, dc, dd, de, bf, df, dg, dh, bg, di int32
	var an, dj, dk, ao, dl, dm, dn, do, dp, bh, dq, dr, bi, ap, ds, dt int32
	var du, dv, dw, dx, dy, bj, dz, dA, aq, dB, bk, dC, dD, P, dE, bl int32
	var dF, dG, ar, as, dH, dI, dJ, dK, dL, dM, bm, dN, dO, dP, bn, dQ int32
	var at, dR, bo, au, dS, av, dT, dU, dV, dW, dX, bp, dY, dZ, bq, br int32
	var d0, d1, d2, d3, d4, d5, d6, bs, d7, d8, Q, d9, aw, bt, ea, eb int32
	var ax, ay, R, ec, bu, ed, ee, az, ef, bv, eg, eh, bw, S, ei, ej int32
	var ek, el, em, en, eo, bx, ep, eq, er, aA, es, aB, et, aC, by, T int32
	var E, v, eu, ev, ew, U, ex, ey, ez, bz, V, W, eA, aD, eB, eC int32
	var eD, eE, eF, x, eG, eH, eI, eJ, eK, eL, aE, aF, aG, X, bA, bB int32
	var eM, eN, eO, eP, eQ, eR, eS, bC, eT, eU, aH, bD, aI, aJ, eV, bE int32
	var eW, eX, bF, eY, eZ, e0, e1, e2, e3, e4, y, e5, e6, e7, bG, e8 int32
	var aK, e9, F, bH, fa, Y, fb, fc, fd, fe, Z, ff, fg, fh, aa, ab int32
	var G, ac, ad, ae, fi, aL, fj, fk, j, k, l, n, o, p, q, fl int32
	var fm, fn, fo, fp, fq, w, fr, fs, ft int32
	var af int64
	z = 0
	bI = m.G1
	if bI == 2 {
		goto k
	}
	g = l0
	d = l1
	aM = l2
	aN = z
	H = z
	ag = z
	A = z
l:
	bU = m.G1
	if bU == 2 {
		goto m
	}
	h = z
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	ah = aM
	b = aN
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	I = ah
	J = ag
r:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(h == aQ) != 0 {
		goto s
	}
	B = H
t:
	cC = m.G1
	if cC != 0 {
		goto u
	}
	ai = base.B2i32(B != 2)
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	K = ai
	C = J
	D = A
x:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aj = B
z:
	cJ = m.G1
	if cJ != 0 {
		goto A
	}
	L = g - 1
	if L == 0 {
		aa = L
		ab = d
		G = K
		ac = aj
		ad = C
		ae = D
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == 10 {
		goto B
	}
	a1 = a0
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 == 10 {
		goto D
	}
	a3 = a2
E:
	a4 = L
	a5 = a3
	a6 = a1
	a7 = L
F:
	ak = a4
	e = a5
	f = a6
	i = D
	t = a7
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	N = ak
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	an = N
K:
	dj = m.G1
	if dj == 0 {
		goto L
	}
M:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
	at = an
O:
	dR = m.G1
	if dR == 0 {
		goto P
	}
	au = at
Q:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	aB = au
S:
	et = m.G1
	if et == 0 {
		goto T
	}
	T = aB
	E = d
	v = t
U:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	U = T
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	V = U
	W = E
Y:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
	aK = V
aa:
	e9 = m.G1
	if e9 == 0 {
		goto ab
	}
	F = aK
	bH = W
ac:
	fa = m.G1
	if fa != 0 {
		goto ad
	}
	Y = b + 24
ae:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 7) != 0 {
		goto af
	}
ag:
	fd = m.G1
	if fd == 0 {
		goto ah
	}
	Z = Y
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(h == 8) != 0 {
		goto aj
	}
ak:
	fh = m.G1
	if fh == 0 {
		goto al
	}
	aa = F
	ab = Z
	G = v
	ac = e
	ad = f
	ae = i
b:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	fk = m.G1
	if fk == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 28
	bM = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g = bN
	d = bT
	aM = bO
	aN = bP
	H = bQ
	ag = bR
	A = bS
	goto l
a:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 28
	m.StepsLeft = c
	return 0
m:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	h = b0
	goto n
o:
	b2 = m.G0
	aO = b2 - 176
	m.G0 = aO
	ah = base.B2i32(0 < g)
	b = aO
	goto p
q:
	if ah != 0 {
		aP = 2
		b4 = *(*int32)(unsafe.Add(a, uint32(g<<(uint(aP)%32)+d-4)))
		I = b4
		J = aP
		goto r
	}
	aa = g
	ab = d
	G = g
	ac = H
	ad = ag
	ae = A
	goto b
s:
	aR = 0
	b6 = m.G1
	if b6 == 2 {
		goto ap
	}
	r = I
aq:
	cd = m.G1
	if cd == 2 {
		goto ar
	}
	aS = aR
as:
	ck = m.G1
	if ck != 0 {
		goto at
	}
	aT = base.B2i32(r == 0)
au:
	cl = m.G1
	if cl == 0 {
		goto av
	}
aw:
	cn = m.G1
	aU = 0
	if base.B2i32(cn == aU)|base.B2i32(aS == aU) != 0 {
		goto ax
	}
	aV = r
ay:
	aW = aV
az:
	cq = m.G1
	if cq == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cB = m.G1
	if cB == 1 {
		j = g
		k = d
		l = I
		n = H
		o = J
		p = A
		q = 0
		goto a
	}
	B = aY
	goto t
ap:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	r = cc
	goto aq
aB:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aX = 4
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aX
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = r
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aX
	aY = 0
	goto e
ar:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aS = cj
	goto as
at:
	aT = aR
	goto au
av:
	if aT != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 == 8 {
		aW = r
		goto az
	}
f:
	goto aw
ax:
	m.StepsLeft = c - 1
	co = Fn4370(m, r, 8, 16842449, 3409)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto aB
	}
	aV = co
	goto ay
aA:
	aY = aW
	goto e
u:
	ai = I
	goto v
w:
	if ai != 0 {
		cE = *(*int32)(unsafe.Add(a, _consts[17]))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
		cF = *(*int32)(unsafe.Add(a, _consts[18]))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = cF
		K = 0
		C = b + 24
		D = b + 12
		goto x
	}
	ak = g
	e = 2
	f = J
	i = A
	t = g
	goto G
y:
	m.StepsLeft = c - 1
	cH = Fn1752(m, B, C, 2, D)
	a = m.M
	c = m.StepsLeft
	aZ = 1
	cI = m.G1
	if cI == aZ {
		j = g
		k = d
		l = K
		n = B
		o = C
		p = D
		q = aZ
		goto a
	}
	aj = cH
	goto z
A:
	a4 = g
	a5 = aj
	a6 = C
	a7 = K
	goto F
B:
	a1 = 2
	goto C
D:
	a3 = 2
	goto E
H:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	if t != 1 {
		aa = ak
		ab = d
		G = t
		ac = e
		ad = f
		ae = i
		goto b
	}
	N = b + 20
	goto I
J:
	al = 0
	cN = m.G1
	if cN == 2 {
		goto aC
	}
	O = N
	a9 = al
aD:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	ba = al
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	u = a9
	bc = al
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
aJ:
	c4 = m.G1
	bd = 0
	if base.B2i32(c4 == bd)|base.B2i32(ba == bd) != 0 {
		goto aK
	}
	am = u
aL:
	c7 = m.G1
	if c7 == 0 {
		goto aM
	}
aN:
	be = am
aO:
	c8 = m.G1
	if c8 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	di = m.G1
	if di == 1 {
		j = N
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 2
		goto a
	}
	an = bg
	goto K
aC:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(a8)))
	cT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	O = cS
	a9 = cT
	goto aD
aQ:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = O
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = u
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 8
	bg = 0
	goto g
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ba = c0
	goto aF
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	u = bb
	bc = base.B2i32(bb == 0)
	goto aH
aI:
	if bc != 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c3&31 == 5 {
		be = u
		goto aO
	}
h:
	goto aJ
aK:
	m.StepsLeft = c - 1
	c5 = Fn4368(m, u, 5, 16845228, 3377)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aQ
	}
	am = c5
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(O))) = am
	goto aN
aP:
	bg = be
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 2
	goto M
N:
	ao = 0
	dl = m.G1
	if dl == 2 {
		goto aR
	}
	bi = ao
	ap = ao
aS:
	ds = m.G1
	if ds == 2 {
		goto aT
	}
	bj = ao
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aq = bi
aW:
	dB = m.G1
	bk = 0
	if base.B2i32(dB == bk)|base.B2i32(bj == bk) != 0 {
		goto aX
	}
	P = ap
aY:
	dE = m.G1
	if dE == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		j = an
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 3
		goto a
	}
	at = bn
	goto O
aR:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bh)))
	dr = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dq
	ap = dr
	goto aS
a0:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aq
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bn = 0
	goto i
aT:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bj = dy
	goto aU
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[19]))
	aq = dA
	goto aW
aX:
	m.StepsLeft = c - 1
	dC = Fn2749(m, aq, 24, 18005248)
	a = m.M
	c = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a0
	}
	P = dC
	goto aY
aZ:
	bl = P + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if dF&1 == 0 {
		goto a1
	}
	ar = bl
a2:
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(ar+20))) = as
	*(*int32)(unsafe.Add(a, uint32(as))) = as
	bn = P
	goto i
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(bl)))
	ar = dG
	goto a2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 848
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 849
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 17885048
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 859
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	au = bo
	goto Q
R:
	av = 0
	dT = m.G1
	if dT == 2 {
		goto a3
	}
	bq = av
	br = av
a4:
	d0 = m.G1
	if d0 == 2 {
		goto a5
	}
	bs = av
a6:
	d7 = m.G1
	if d7 == 0 {
		goto a7
	}
	Q = br
a8:
	d9 = m.G1
	if d9 == 0 {
		goto a9
	}
	ay = bq
	R = Q
ba:
	ec = m.G1
	bu = 0
	if base.B2i32(ec == bu)|base.B2i32(bs == bu) != 0 {
		goto bb
	}
	az = ay
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	bw = R
be:
	S = bw
c:
	ei = m.G1
	if ei == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	es = m.G1
	if es == 1 {
		j = au
		k = d
		l = t
		n = e
		o = f
		p = i
		q = 4
		goto a
	}
	aB = aA
	goto S
a3:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 8
	dX = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(bp)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	bq = dZ
	br = dY
	goto a4
bg:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = R
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = ay
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	aA = 0
	goto d
a5:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bs = d6
	goto a6
a7:
	d8 = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = d8
	goto a8
a9:
	if Q != 0 {
		S = Q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(0 <= aw) {
		ay = aw
		R = 0
		goto ba
	}
	bt = aw & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[22]))
	if bt < ea {
		goto bh
	}
	ax = 0
bi:
	*(*int32)(unsafe.Add(a, _consts[20])) = ax
	aA = ax
	goto d
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(bt<<4)+uint32(_consts[23])))
	ax = eb
	goto bi
bb:
	m.StepsLeft = c - 1
	ed = Fn1889(m)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bg
	}
	az = ed
	goto bc
bd:
	if az < 0 {
		S = R
		goto c
	}
	bv = az & 16777215
	eg = *(*int32)(unsafe.Add(a, _consts[22]))
	if eg <= bv {
		S = 0
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bv<<4)+uint32(_consts[23])))
	bw = eh
	goto be
bf:
	aA = S
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if e == 2 {
		goto bj
	}
	aC = e >> 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if f != 2 {
		goto bl
	}
	by = 0
bm:
	T = aC
	E = b + 44
	v = by
	goto U
bj:
	aC = -1
	goto bk
bl:
	by = f >> 1
	goto bm
V:
	m.StepsLeft = c - 1
	ev = Fn1149(m, E, T, -15, 8, v, 16919718, 56)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		j = T
		k = E
		l = v
		n = e
		o = f
		p = i
		q = 5
		goto a
	}
	U = ev
	goto W
X:
	if U != 0 {
		F = U
		bH = E
		goto ac
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ez | 1
	bz = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	V = b + 12
	W = bz
	goto Y
Z:
	aD = 0
	eB = m.G1
	if eB == 2 {
		goto bn
	}
	aE = 860
	aF = V
	aG = 861
	X = W
	bA = aD
	bB = aD
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bC = aD
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	aI = bA
	aJ = bB
bs:
	eV = m.G1
	bE = 0
	if base.B2i32(eV == bE)|base.B2i32(bC == bE) != 0 {
		goto bt
	}
	bF = X
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e8 = m.G1
	if e8 == 1 {
		j = V
		k = W
		l = v
		n = e
		o = f
		p = i
		q = 6
		goto a
	}
	aK = bG
	goto aa
bn:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 24
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	eH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aE = eG
	aF = eH
	aG = eI
	X = eJ
	bA = eL
	bB = eK
	goto bo
bw:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aI
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	bG = 0
	goto j
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bC = eS
	goto bq
br:
	eU = m.G0
	aH = eU - 16
	m.G0 = aH
	bD = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bD
	aI = bD
	aJ = aH
	goto bs
bt:
	m.StepsLeft = c - 1
	eW = Fn2425(m, aI, aE, aF, aG, X)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bw
	}
	bF = eW
	goto bu
bv:
	m.G0 = aJ + 16
	bG = bF
	goto j
ab:
	m.G0 = b + 176
	m.StepsLeft = c
	return aK
ad:
	Y = bH
	goto ae
af:
	m.StepsLeft = c - 1
	Fn1303(m, Y)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		j = F
		k = Y
		l = v
		n = e
		o = f
		p = i
		q = 7
		goto a
	}
	goto ag
ah:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Z = fe
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn1268(m, F, Z)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		j = F
		k = Z
		l = v
		n = e
		o = f
		p = i
		q = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aL = 1
	m.StepsLeft = c - 1
	Fn6875(m, G, aL, aL)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == aL {
		j = aa
		k = ab
		l = G
		n = ac
		o = ad
		p = ae
		q = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dS, dT, dU, dV, dW, f, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d, aA, b6, br, bs, C, y, t, b7, u, d7, d8, d9, ea, eb int32
	var ec, ed, e, ee, b8, b9, bt, aB, ef, ca, eg, eh, c, ei, cb, ej int32
	var cc, cd, ek, bu, ce, bv, aC, H, el, em, ab, ac, en, cf, eo, aD int32
	var ep, eq, er, es, et, I, eu, ev, ew, ex, ey, ez, J, aE, aF, cg int32
	var ch, ci, eA, eB, eC, eD, eE, eF, eG, bw, eH, eI, aG, cj, ck, eJ int32
	var eK, eL, aH, ad, bx, eM, cl, cm, eN, eO, z, eP, eQ, cn, K, by int32
	var aI, bz, eR, co, cp, cq, cr, eS, cs, ct, cu, cv, cw, eT, cx, eU int32
	var eV, cy, cz, cA, cB, cC, eW, eX, eY, eZ, e0, e1, L, e2, e3, e4 int32
	var cD, cE, e5, bA, e6, aJ, e7, cF, ae, e8, bB, e9, fa, fb, fc, fd int32
	var N, fe, ff, fg, fh, fi, fj, bC, aK, aL, aM, cG, cH, fk, fl, fm int32
	var fn, fo, fp, fq, bD, fr, fs, bE, cI, ft, fu, fv, aN, aO, bF, fw int32
	var cJ, cK, fx, fy, A, fz, fA, cL, aP, aQ, bG, fB, cM, cN, cO, fC int32
	var cP, cQ, cR, cS, fD, cT, fE, fF, cU, cV, cW, cX, fG, fH, fI, fJ int32
	var fK, fL, O, fM, fN, fO, cY, fP, af, fQ, cZ, c0, aR, aS, fR, fS int32
	var fT, bH, fU, D, aT, aU, aV, fV, fW, fX, fY, fZ, aW, bI, c1, bJ int32
	var f0, bK, bL, f1, bM, f2, f3, f4, f5, f6, bN, f7, f8, f9, bO, c2 int32
	var bP, ga, gb, gc, gd, ge, gf, gg, bQ, gh, gi, aX, gj, c3, gk, gl int32
	var ag, gm, c4, gn, gp, c5, bR, gq, gr, c6, gs, gt, c7, c8, c9, gu int32
	var gv, gw, gx, gy, gz, bS, gA, gB, gC, da, gD, P, gE, db, E, ah int32
	var ai, B, dc, aY, F, dd, gF, de, bT, Q, gG, df, gH, gI, dg, dh int32
	var di, dj, G, dk, dl, dm, aj, dn, v, do, R, dp, gJ, dq, bU, S int32
	var gK, dr, gL, gM, ds, dt, du, bV, bW, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, aZ, gV, gW, gX, gY, gZ, g0, g1, g2, dv, g3, g4, dw, g5, g6 int32
	var g7, g8, g9, ha, dx, hb, hc, hd, he, hf, dy, hg, bX, hh, ak, a0 int32
	var al, hi, hj, a1, hk, a2, hl, hm, hn, ho, hp, am, hq, hr, hs, ht int32
	var hu, w, T, an, dz, ao, hv, hw, hx, hy, hz, hA, hB, ap, hC, U int32
	var hD, hE, dA, dB, bY, V, W, hF, a3, bZ, b0, hG, dC, hH, hI, dD int32
	var hJ, dE, hK, dF, a4, hL, hM, dG, hN, aq, hO, hP, hQ, hR, a5, a6 int32
	var a7, hS, hT, hU, a8, a9, ba, bb, hV, hW, hX, hY, hZ, h0, ar, h1 int32
	var h2, h3, dH, h4, b1, h5, bc, as, bd, at, be, bf, h6, h7, bg, h8 int32
	var bh, h9, ia, ib, ic, id, au, ie, ig, ih, ii, ij, x, X, av, dI int32
	var aw, ik, il, im, in, io, ip, iq, ax, ir, Y, is, it, dJ, dK, b2 int32
	var Z, aa, iu, bi, b3, b4, iv, dL, iw, ix, dM, iy, dN, iz, dO, bj int32
	var iA, iB, dP, iC, ay, iD, iE, iF, iG, bk, bl, bm, iH, iI, iJ, bn int32
	var bo, bp, bq, iK, iL, iM, iN, iO, iP, az, iQ, iR, iS, dQ, iT, dR int32
	var iU, b5, iV, g, h, i, j, k, l, n, o, p, q, iW, iX, iY int32
	var iZ, i0, i1, r, i2, i3, i4 int32
	_ = gr
	s = 0
	dS = m.G1
	if dS == 2 {
		goto w
	}
	d = l0
	aA = l1
	b6 = s
	br = s
	bs = s
	C = s
	y = s
	t = s
	b7 = s
	u = s
x:
	d7 = m.G1
	if d7 == 2 {
		goto y
	}
	e = s
z:
	ee = m.G1
	if ee == 0 {
		goto A
	}
	bt = b6
	aB = b7
B:
	ef = m.G1
	ca = 0
	if base.B2i32(ef == ca)|base.B2i32(e == ca) != 0 {
		goto C
	}
	c = bs
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	bv = aA
	aC = bt
	H = br
F:
	el = m.G1
	if el == 0 {
		goto G
	}
	ab = bv
	ac = aC
H:
	en = m.G1
	if ac != 0 {
		goto I
	}
	cf = 1
J:
	if cf != 0 {
		goto K
	}
	aJ = ab
L:
	e7 = m.G1
	if e7 == 0 {
		goto M
	}
	ae = ac
N:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(e == 2) != 0 {
		goto O
	}
	af = aJ
P:
	fQ = m.G1
	if fQ == 0 {
		goto Q
	}
	aR = H
	aS = C
R:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bH = ae
T:
	fU = m.G1
	if fU == 0 {
		goto U
	}
V:
	D = af
	aT = bH
	aU = aR
	aV = aS
W:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
aa:
	fZ = m.G1
	if fZ == 0 {
		b5 = D
		goto j
	}
	aW = D
	bI = aT
	c1 = aU
	bJ = aV
ab:
	f0 = m.G1
	if f0 == 0 {
		goto ac
	}
	bK = c1
	bL = y
ad:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	P = aW
af:
	gE = m.G1
	if gE == 0 {
		goto ag
	}
	db = P
	E = bJ
	ah = u
ah:
	ai = d
	B = db
	dc = bI
	aY = bK
	F = bL
	dd = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = m.G1
	if gF == 0 {
		goto aj
	}
	bT = dc
	Q = dd
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	G = ai
	dk = B
	dl = bT
	dm = aY
	aj = F
	dn = Q
am:
	v = dk
	do = dl
	R = dm
	dp = dn
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = m.G1
	if gJ == 0 {
		goto ao
	}
	bU = do
	S = dp
ap:
	gK = m.G1
	if gK == 0 {
		goto aq
	}
	bV = bU
	bW = S
ar:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	bX = v
at:
	hh = m.G1
	if hh == 0 {
		b5 = bX
		goto j
	}
	ak = bX
	a0 = bV
	al = bW
k:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	a1 = a0
av:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b1 = a1
ax:
	h5 = m.G1
	if h5 == 0 {
		goto ay
	}
	bc = G
	as = ak
	bd = b1
	at = R
	be = aj
	bf = al
l:
	h6 = m.G1
	if h6 == 0 {
		goto az
	}
	bg = bd
aA:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 9) != 0 {
		goto aB
	}
	dR = bg
aC:
	iU = m.G1
	if iU == 0 {
		goto aD
	}
	b5 = as
j:
	iV = m.G1
	if iV == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 40
	dW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = dX
	aA = d6
	b6 = dY
	br = dZ
	bs = d0
	C = d1
	y = d2
	t = d3
	b7 = d4
	u = d5
	goto x
a:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = q
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = p
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 40
	m.StepsLeft = b
	return 0
y:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	e = ed
	goto z
A:
	b8 = m.G0
	b9 = b8 - 16
	m.G0 = b9
	bt = b8
	aB = b9
	goto B
C:
	m.StepsLeft = b - 1
	eg = Fn4368(m, aA, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		g = d
		h = aA
		i = bt
		j = br
		k = bs
		l = C
		n = y
		o = t
		p = u
		q = 0
		goto a
	}
	c = eg
	goto D
E:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&8192 != 0 {
		goto aF
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cc = ej
aG:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if cd&8192 != 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = ek
aI:
	ce = cc + bu
	bv = ce
	aC = base.B2i32(16 < ce)
	H = bu
	goto F
aF:
	cc = int32(uint32(cb)>>15) & 127
	goto aG
aH:
	bu = int32(uint32(cd)>>15) & 127
	goto aI
G:
	if aC != 0 {
		aW = bv
		bI = aC
		c1 = H
		bJ = C
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = em
	ac = 0
	goto H
I:
	cf = en
	goto J
K:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 1) != 0 {
		goto aJ
	}
	bA = ab
aK:
	e6 = m.G1
	if e6 == 0 {
		D = bA
		aT = ac
		aU = H
		aV = C
		goto W
	}
	aJ = bA
	goto L
aJ:
	aD = 0
	ep = m.G1
	if ep == 2 {
		goto aL
	}
	J = ab
	aE = 8199
	aF = 24
	cg = aD
	ch = aD
	ci = aD
aM:
	eA = m.G1
	if eA == 2 {
		goto aN
	}
	bw = aD
aO:
	eH = m.G1
	if eH == 0 {
		goto aP
	}
	aH = cg
	ad = ch
	bx = ci
aQ:
	eM = m.G1
	cl = 0
	if base.B2i32(eM == cl)|base.B2i32(bw == cl) != 0 {
		goto aR
	}
	z = aF
aS:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto aT
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if z&3 != 0 {
		by = J
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K&31 != 26 {
		by = K
		goto f
	}
	if K&127002 == 53274 {
		by = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K & -131078
	cp = K
	cq = cn
	cr = ad
aU:
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cs = cp
	ct = cq
	cu = cr
	cv = base.B2i32(eS&64 == 0)
aV:
	if cv != 0 {
		goto aW
	}
	cw = 1
aX:
	if cw != 0 {
		goto aY
	}
aZ:
	eV = m.G1
	if eV == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cE = 1
	e5 = m.G1
	if e5 == cE {
		g = d
		h = ab
		i = ac
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = cE
		goto a
	}
	bA = cD
	goto aK
aL:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	ev = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = eu
	aE = ez
	aF = ev
	cg = ew
	ch = ex
	ci = ey
	goto aM
n:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cC
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cB
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bx
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 24
	cD = 0
	goto m
aN:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bw = eG
	goto aO
aP:
	eI = m.G0
	aG = eI - 16
	m.G0 = aG
	cj = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cj
	ck = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+ck)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+328)))
	aH = aG
	ad = eL
	bx = aG + ck
	goto aQ
aR:
	cm = 1
	m.StepsLeft = b - 1
	eN = Fn2736(m, ad, J, aE, cm, aF, bx)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cm {
		cy = J
		cz = aE
		cA = aF
		cB = ad
		cC = 0
		goto n
	}
	z = eN
	goto aS
aT:
	cs = J
	ct = aE
	cu = ad
	cv = J
	goto aV
f:
	aI = int32(uint32(cn-12) >> 2)
	bz = 127
	eR = base.B2i32(uint32(aI) < uint32(bz))
	if uint32(aI) < uint32(bz) {
		goto a1
	}
	co = bz
a2:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = co<<19 | 1610612736
	cp = by
	cq = aI
	cr = eR
	goto aU
a1:
	co = aI
	goto a2
aW:
	cw = eP
	goto aX
aY:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bw == 1) != 0 {
		goto a3
	}
a4:
	goto aZ
a3:
	m.StepsLeft = b - 1
	Fn2737(m, z)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eU = m.G1
	if eU == cx {
		cy = cs
		cz = ct
		cA = z
		cB = cu
		cC = cx
		goto n
	}
	goto a4
a0:
	m.G0 = aH + 16
	cD = z
	goto m
M:
	cF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cF
	ae = cF
	goto N
O:
	bB = 0
	e9 = m.G1
	if e9 == 2 {
		goto a5
	}
	bC = ae
	aK = aJ
	aL = 7
	aM = 24
	cG = bB
	cH = bB
a6:
	fk = m.G1
	if fk == 2 {
		goto a7
	}
	bD = bB
a8:
	fr = m.G1
	if fr == 0 {
		goto a9
	}
	aN = bC
	aO = cG
	bF = cH
ba:
	fw = m.G1
	cJ = 0
	if base.B2i32(fw == cJ)|base.B2i32(bD == cJ) != 0 {
		goto bb
	}
	A = aN
bc:
	fz = m.G1
	fA = m.G1
	if fA != 0 {
		goto bd
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if A&3 != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if aP&31 != 26 {
		goto g
	}
	if aP&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP & -131078
	cN = aP
	cO = cL
be:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	cP = cN
	cQ = cO
	cR = base.B2i32(fC&64 == 0)
bf:
	if cR != 0 {
		goto bg
	}
	cS = 1
bh:
	if cS != 0 {
		goto bi
	}
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fP = m.G1
	if fP == 1 {
		g = d
		h = aJ
		i = ae
		j = H
		k = c
		l = C
		n = y
		o = t
		p = u
		q = 2
		goto a
	}
	af = cY
	goto P
a5:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(N)))
	ff = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bC = fe
	aK = fj
	aL = ff
	aM = fg
	cG = fh
	cH = fi
	goto a6
p:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cX
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 24
	cY = 0
	goto o
a7:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	bD = fq
	goto a8
a9:
	fs = m.G0
	bE = fs - 16
	m.G0 = bE
	cI = 12
	ft = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+cI)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+328)))
	aN = fv
	aO = bE
	bF = bE + cI
	goto ba
bb:
	cK = 1
	m.StepsLeft = b - 1
	fx = Fn2736(m, aN, aK, aL, cK, aM, bF)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cK {
		cU = aN
		cV = aL
		cW = aM
		cX = 0
		goto p
	}
	A = fx
	goto bc
bd:
	cP = aL
	cQ = aM
	cR = aK
	goto bf
g:
	aQ = int32(uint32(cL-12) >> 2)
	bG = 127
	fB = base.B2i32(uint32(aQ) < uint32(bG))
	if uint32(aQ) < uint32(bG) {
		goto bl
	}
	cM = bG
bm:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = cM<<19 | 1610612736
	cN = fB
	cO = aQ
	goto be
bl:
	cM = aQ
	goto bm
bg:
	cS = fz
	goto bh
bi:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bD == 1) != 0 {
		goto bn
	}
bo:
	goto bj
bn:
	m.StepsLeft = b - 1
	Fn2737(m, A)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fE = m.G1
	if fE == cT {
		cU = A
		cV = cP
		cW = cQ
		cX = cT
		goto p
	}
	goto bo
bk:
	m.G0 = aO + 16
	cY = A
	goto o
Q:
	cZ = af + 20
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = af + 12
	*(*int64)(unsafe.Add(a, uint32(c0))) = 0
	aR = cZ
	aS = c0
	goto R
S:
	m.StepsLeft = b - 1
	fS = Fn2812(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		g = d
		h = af
		i = ae
		j = aR
		k = c
		l = aS
		n = y
		o = t
		p = u
		q = 3
		goto a
	}
	bH = fS
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = bH
	goto V
X:
	m.StepsLeft = b - 1
	Fn1497(m, D, d)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 4
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn1497(m, D, c)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = d
		h = D
		i = aT
		j = aU
		k = c
		l = aV
		n = y
		o = t
		p = u
		q = 5
		goto a
	}
	goto aa
ac:
	bK = 0
	bL = d + 12
	goto ad
ae:
	bM = 0
	f2 = m.G1
	if f2 == 2 {
		goto bp
	}
	bO = aW
	c2 = bM
	bP = bM
bq:
	ga = m.G1
	if ga == 2 {
		goto br
	}
	bQ = bM
bs:
	gh = m.G1
	if gh == 0 {
		goto bt
	}
	aX = c2
bu:
	gj = m.G1
	c3 = 0
	if base.B2i32(gj == c3)|base.B2i32(bQ == c3) != 0 {
		goto bv
	}
	ag = aX
bw:
	gm = m.G1
	if gm == 0 {
		goto bx
	}
	bR = bP
by:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(bQ == 1) != 0 {
		goto bz
	}
bA:
	gt = m.G1
	if gt == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gD = m.G1
	if gD == 1 {
		g = d
		h = aW
		i = bI
		j = bK
		k = c
		l = bJ
		n = bL
		o = t
		p = u
		q = 6
		goto a
	}
	P = da
	goto af
bp:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 12
	f6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = f7
	c2 = f9
	bP = f8
	goto bq
r:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = c9
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = c8
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 12
	da = 0
	goto q
br:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bQ = gg
	goto bs
bt:
	gi = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = gi
	goto bu
bv:
	m.StepsLeft = b - 1
	gk = Fn2749(m, aX, 24, 18001916)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		c7 = aX
		c8 = bP
		c9 = 0
		goto r
	}
	ag = gk
	goto bw
bx:
	c4 = ag + 20
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if gn&1 != 0 {
		goto bC
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gp
bD:
	bR = c5
	goto by
bC:
	c5 = c4
	goto bD
bz:
	m.StepsLeft = b - 1
	gr = Fn5766(m, bR, 18001988, bO)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	gs = m.G1
	if gs == c6 {
		c7 = ag
		c8 = bR
		c9 = c6
		goto r
	}
	goto bA
bB:
	da = ag
	goto q
ag:
	if P == 0 {
		goto s
	}
	if P&3 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 0
s:
	db = 0
	E = P
	ah = d + 20
	goto ah
aj:
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	bT = de & 8192
	Q = de
	goto ak
al:
	if bT == 0 {
		goto bE
	}
	dg = base.B2i32(uint32(B) < uint32(int32(uint32(Q)>>15)&127))
	if uint32(B) < uint32(int32(uint32(Q)>>15)&127) {
		bc = ai
		as = B
		bd = F
		at = aY
		be = F
		bf = dg
		goto l
	}
	dh = F
	di = dg
bF:
	dj = 0
	G = c + 12
	dk = dj
	dl = dh
	dm = dj
	aj = c + 20
	dn = di
	goto am
bE:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = base.B2i32(df <= B)
	if df <= B {
		dh = gH
		di = Q
		goto bF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = ai
	as = B
	bd = gI
	at = aY
	be = F
	bf = Q
	goto l
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = dq & 8192
	S = dq
	goto ap
aq:
	if bU == 0 {
		goto bG
	}
	ds = base.B2i32(uint32(v) < uint32(int32(uint32(S)>>15)&127))
	if uint32(v) < uint32(int32(uint32(S)>>15)&127) {
		ak = v
		a0 = G
		al = ds
		goto k
	}
	dt = G
	du = ds
bH:
	bV = dt
	bW = du
	goto ar
bG:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	gL = base.B2i32(dr <= v)
	if dr <= v {
		dt = gL
		du = S
		goto bH
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = v
	a0 = gM
	al = S
	goto k
as:
	gO = m.G1
	if gO == 2 {
		goto bI
	}
	aZ = E
bJ:
	gV = m.G1
	gW = m.G1
	if gW == 2 {
		goto bK
	}
	dv = 0
bL:
	if base.B2i32(gV == 0)|base.B2i32(dv == 0) != 0 {
		goto bM
	}
	dw = aZ
bN:
	g5 = m.G1
	if g5 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hg = m.G1
	if hg == 1 {
		g = G
		h = v
		i = bV
		j = R
		k = c
		l = E
		n = aj
		o = bW
		p = ah
		q = 7
		goto a
	}
	bX = dy
	goto at
bI:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aZ = gU
	goto bJ
bP:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = 0
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + dx
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = aZ
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + dx
	dy = 0
	goto t
bK:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	dv = g2
	goto bL
bM:
	m.StepsLeft = b - 1
	g3 = Fn5578(m, aZ)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		goto bP
	}
	dw = g3
	goto bN
bO:
	dy = dw
	goto t
au:
	hj = *(*int32)(unsafe.Add(a, uint32(a0+R)))
	a1 = hj
	goto av
aw:
	a2 = 0
	hl = m.G1
	if hl == 2 {
		goto bQ
	}
	w = E
	T = a1
	an = a2
	dz = a2
	ao = a2
bR:
	hv = m.G1
	if hv == 2 {
		goto bS
	}
	ap = a2
bT:
	hC = m.G1
	if hC != 0 {
		goto bU
	}
	U = base.B2i32(w == 0)
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
	bY = an
	V = U
	W = ao
bX:
	hF = m.G1
	if hF == 0 {
		goto bY
	}
	b0 = bY
bZ:
	hG = m.G1
	dC = 0
	if base.B2i32(hG == dC)|base.B2i32(ap == dC) != 0 {
		goto b0
	}
b1:
	hI = m.G1
	if hI == 0 {
		goto b2
	}
	dD = b0
b3:
	hJ = m.G1
	if hJ == 0 {
		goto b4
	}
	a4 = dD
b5:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ap == 1) != 0 {
		goto b6
	}
	aq = a4
b7:
	hO = m.G1
	if hO == 0 {
		goto b8
	}
b9:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ap == 2) != 0 {
		goto ca
	}
b:
	hR = m.G1
	if hR == 0 {
		goto cb
	}
	a5 = aq
	a6 = V
	a7 = W
h:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(ap == 3) != 0 {
		goto cc
	}
cd:
	hU = m.G1
	if hU == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h4 = m.G1
	if h4 == 1 {
		g = G
		h = ak
		i = a1
		j = R
		k = c
		l = E
		n = aj
		o = al
		p = ah
		q = 8
		goto a
	}
	b1 = dH
	goto ax
bQ:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 20
	hp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(am)))
	hr = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(am)+16))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+4))
	w = hq
	T = hu
	an = hr
	dz = hs
	ao = ht
	goto bR
c:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = bb
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ba
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 20
	dH = 0
	goto u
bS:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	ap = hB
	goto bT
bU:
	U = dz
	goto bV
bW:
	if U != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	if w&3 != 0 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if hE&31 != 12 {
		a5 = an
		a6 = U
		a7 = ao
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w+16)))
	dB = dA & -2
	bY = dB
	V = dB
	W = dA
	goto bX
bY:
	a3 = bY
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a3 == 18001916 {
		dD = a3
		goto b3
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if bZ != 0 {
		a3 = bZ
		goto cf
	}
	b0 = bZ
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2295(m, V, 18001916)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		a8 = b0
		a9 = V
		ba = W
		bb = 0
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	dE = w + 20
	if W&1 != 0 {
		goto cg
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = hK
ch:
	a4 = dF
	goto b5
cg:
	dF = dE
	goto ch
b6:
	m.StepsLeft = b - 1
	hM = Fn5774(m, a4, T)
	a = m.M
	b = m.StepsLeft
	dG = 1
	hN = m.G1
	if hN == dG {
		a8 = a4
		a9 = V
		ba = W
		bb = dG
		goto c
	}
	aq = hM
	goto b7
b8:
	if aq != 0 {
		goto b
	}
	if T == 0 {
		goto b
	}
	if T&3 != 0 {
		goto b
	}
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn2743(m, w, T)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		a8 = aq
		a9 = V
		ba = W
		bb = 2
		goto c
	}
	goto b
cb:
	dH = base.B2i32(aq == 0)
	goto u
cc:
	m.StepsLeft = b - 1
	Fn2296(m, w, 16793422)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		a8 = a5
		a9 = a6
		ba = a7
		bb = 3
		goto c
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	v = ak + 1
	do = b1
	R = R + 4
	dp = al
	goto an
az:
	h7 = *(*int32)(unsafe.Add(a, uint32(bd+at)))
	bg = h7
	goto aA
aB:
	bh = 0
	h9 = m.G1
	if h9 == 2 {
		goto ci
	}
	x = E
	X = bg
	av = bh
	dI = bh
	aw = bh
cj:
	ik = m.G1
	if ik == 2 {
		goto ck
	}
	ax = bh
cl:
	ir = m.G1
	if ir != 0 {
		goto cm
	}
	Y = base.B2i32(x == 0)
cn:
	is = m.G1
	if is == 0 {
		goto co
	}
	b2 = av
	Z = Y
	aa = aw
cp:
	iu = m.G1
	if iu == 0 {
		goto cq
	}
	b4 = b2
cr:
	iv = m.G1
	dL = 0
	if base.B2i32(iv == dL)|base.B2i32(ax == dL) != 0 {
		goto cs
	}
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	dM = b4
cv:
	iy = m.G1
	if iy == 0 {
		goto cw
	}
	bj = dM
cx:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(ax == 1) != 0 {
		goto cy
	}
	ay = bj
cz:
	iD = m.G1
	if iD == 0 {
		goto cA
	}
cB:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(ax == 2) != 0 {
		goto cC
	}
d:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
	bk = ay
	bl = Z
	bm = aa
i:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(ax == 3) != 0 {
		goto cE
	}
cF:
	iJ = m.G1
	if iJ == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iT = m.G1
	if iT == 1 {
		g = bc
		h = as
		i = bg
		j = at
		k = c
		l = E
		n = be
		o = bf
		p = ah
		q = 9
		goto a
	}
	dR = dQ
	goto aC
ci:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 20
	id = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(au)))
	ig = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(au)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = ie
	X = ij
	av = ig
	dI = ih
	aw = ii
	goto cj
e:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = bq
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(az))) = x
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = bp
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 20
	dQ = 0
	goto v
ck:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ax = iq
	goto cl
cm:
	Y = dI
	goto cn
co:
	if Y != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	if x&3 != 0 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if it&31 != 12 {
		bk = av
		bl = Y
		bm = aw
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dK = dJ & -2
	b2 = dK
	Z = dK
	aa = dJ
	goto cp
cq:
	bi = b2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi == 18001916 {
		dM = bi
		goto cv
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bi+52)))
	if b3 != 0 {
		bi = b3
		goto cH
	}
	b4 = b3
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn2295(m, Z, 18001916)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		bn = b4
		bo = Z
		bp = aa
		bq = 0
		goto e
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	dN = x + 20
	if aa&1 != 0 {
		goto cI
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = iz
cJ:
	bj = dO
	goto cx
cI:
	dO = dN
	goto cJ
cy:
	m.StepsLeft = b - 1
	iB = Fn5774(m, bj, X)
	a = m.M
	b = m.StepsLeft
	dP = 1
	iC = m.G1
	if iC == dP {
		bn = bj
		bo = Z
		bp = aa
		bq = dP
		goto e
	}
	ay = iB
	goto cz
cA:
	if ay != 0 {
		goto d
	}
	if X == 0 {
		goto d
	}
	if X&3 != 0 {
		goto d
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn2743(m, x, X)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		bn = ay
		bo = Z
		bp = aa
		bq = 2
		goto e
	}
	goto d
cD:
	dQ = base.B2i32(ay == 0)
	goto v
cE:
	m.StepsLeft = b - 1
	Fn2296(m, x, 16793422)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		bn = bk
		bo = bl
		bp = bm
		bq = 3
		goto e
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	ai = bc
	B = as + 1
	dc = dR
	aY = at + 4
	F = be
	dd = bf
	goto ai
aE:
	m.G0 = aB + 16
	m.StepsLeft = b
	return b5
}
func Fn1474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bj, bk, bl, bm, bn, x, bo, bp, bq, br, bs, bt, bu, F, A int32
	var c, aR, aS, d, e, bv, bw, bx, by, bz, bA, bB, i, bC, aT, S int32
	var f, bD, bE, G, bF, aU, av, aw, T, ax, u, bG, aV, ay, bH, aW int32
	var bI, bJ, az, U, bK, V, bL, bM, bN, aX, bO, aY, W, bP, g, bQ int32
	var aZ, aA, B, bR, a0, bS, bT, bU, a1, j, bV, a2, a3, bW, H, a4 int32
	var bX, bY, a5, X, Y, I, Z, bZ, b0, b1, aB, b2, s, v, y, t int32
	var b3, aa, b4, b5, b6, J, b7, b8, ab, aC, aD, aE, b9, a6, ca, cb int32
	var K, L, N, O, cc, cd, ce, C, aF, D, ac, cf, a7, a8, aG, aH int32
	var ad, aI, cg, ch, ci, aJ, cj, h, a9, ba, ae, ck, bb, af, w, cl int32
	var P, cm, aK, ag, aL, cn, aM, aN, aO, bc, co, ah, Q, ai, aj, ak int32
	var cp, cq, cr, aP, cs, al, am, an, ao, ap, ct, cu, cv, aq, ar, as int32
	var at, au, cw, cx, cy, aQ, cz, R, bd, be, bf, bg, bh, cA, cB, cC int32
	var bi, cD, cE, k, l, n, o, p, q, r, cF, cG, cH, cI, cJ, cK int32
	var z, cL, cM, cN int32
	_ = cu
	E = 0
	bj = m.G1
	if bj == 2 {
		goto h
	}
	F = l0
	A = l1
	c = l2
	aR = E
	aS = E
	d = E
	e = E
i:
	bv = m.G1
	if bv == 2 {
		goto j
	}
	i = E
k:
	bC = m.G1
	if bC == 0 {
		goto l
	}
	S = aR
	f = aS
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	T = F
	ax = A
	u = S
o:
	bG = m.G1
	if T != 0 {
		goto p
	}
	aV = 1
q:
	ay = 0
	bH = m.G1
	if base.B2i32(bH == ay)|base.B2i32(i == ay) != 0 {
		goto r
	}
	aW = ay
s:
	if aW != 0 {
		goto t
	}
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	az = T
	U = ax
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	V = az
y:
	bL = m.G1
	if bL|V != 0 {
		goto z
	}
	W = u >> 1
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	g = W
d:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	aA = U
	B = u
D:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	X = g
	Y = aA
	I = B
	Z = f
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	aB = X
H:
	b2 = m.G1
	if b2 == 0 {
		C = aB
		aF = Y
		D = I
		ac = Z
		goto e
	}
	s = aB
	v = Y
	y = I
	t = Z
b:
	b3 = m.G1
	if b3 != 0 {
		goto I
	}
	aa = 0
J:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	J = s
L:
	b7 = m.G1
	if b7 == 0 {
		goto M
	}
	ab = J
	aC = v
	aD = aa
	aE = t
N:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	K = ab
	L = aC
	N = aD
	O = aE
c:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	ce = m.G1
	if ce == 0 {
		goto T
	}
	C = K
	aF = L
	D = N
	ac = O
e:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	a8 = aF
V:
	aG = C
	aH = a8
	ad = D
	aI = ac
W:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	aJ = aG
Y:
	cj = m.G1
	if cj == 0 {
		goto Z
	}
	h = aJ
	a9 = aH
	ba = ad
	ae = aI
aa:
	ck = m.G1
	if ck == 0 {
		goto ab
	}
	af = a9
	w = ba
ac:
	cl = m.G1
	if cl == 0 {
		goto ad
	}
	P = af
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	ag = P
	aL = ae
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	ah = ag
	Q = w
	ai = aL
	aj = d
	ak = e
ai:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	aP = ai
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
am:
	al = ah
	am = Q
	an = aP
	ao = aj
	ap = ak
f:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
ao:
	aq = al
	ar = am
	as = an
	at = ao
	au = ap
g:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	aQ = h
aq:
	cz = m.G1
	if cz == 0 {
		goto ar
	}
	R = aQ
	bd = aq
	be = ar
	bf = as
	bg = at
	bh = au
as:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 10) != 0 {
		goto at
	}
	bi = c
au:
	cD = m.G1
	if cD == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	bp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	br = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = bo
	A = bu
	c = bp
	aR = bq
	aS = br
	d = bs
	e = bt
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = r
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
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
	i = bB
	goto k
l:
	aT = 2
	S = aT
	f = base.B2i32(uint32(aT) <= uint32(F))
	goto m
n:
	if f != 0 {
		ab = F
		aC = A
		aD = S
		aE = f
		goto N
	}
	if F != 0 {
		goto aw
	}
	G = S
ax:
	bF = base.B2i32(c == 0)
	if c == 0 {
		K = bF
		L = A
		N = G
		O = f
		goto c
	}
	aU = c & 3
	if aU != 0 {
		K = aU
		L = A
		N = G
		O = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = av & 2048
	if aw != 0 {
		K = av
		L = aw
		N = G
		O = f
		goto c
	}
	T = base.B2i32(av&16415 != 16389)
	ax = aw
	u = G
	goto o
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	G = bE
	goto ax
p:
	aV = bG
	goto q
r:
	aW = aV
	goto s
t:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = T
		l = ax
		n = u
		o = f
		p = d
		q = e
		r = 0
		goto a
	}
	goto u
v:
	az = -1
	U = base.B2i32(u == 2)
	goto w
x:
	if U != 0 {
		g = az
		goto d
	}
	V = base.B2i32(u&1 == 0)
	goto y
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto ay
	}
	aY = V
az:
	W = aY
	goto A
ay:
	m.StepsLeft = b - 1
	bN = Fn4175(m, u)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bO = m.G1
	if bO == aX {
		k = V
		l = U
		n = u
		o = f
		p = d
		q = e
		r = aX
		goto a
	}
	aY = bN
	goto az
B:
	if W != 0 {
		g = W
		goto d
	}
	m.StepsLeft = b
	return 2
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = aZ & 8192
	B = aZ
	goto D
E:
	if aA == 0 {
		goto aA
	}
	bU = base.B2i32(B&4161536 != 32768)
	if B&4161536 != 32768 {
		s = g
		v = bU
		y = B
		t = f
		goto b
	}
	a1 = c + 12
aB:
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	bV = base.B2i32(j == 0)
	if j == 0 {
		s = g
		v = bV
		y = j
		t = f
		goto b
	}
	a2 = j & 3
	if a2 != 0 {
		s = g
		v = a2
		y = j
		t = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = base.B2i32(a3&31 != 7)
	if a3&31 != 7 {
		s = g
		v = bW
		y = j
		t = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bX = base.B2i32(H != a4)
	if H != a4 {
		s = g
		v = bX
		y = j
		t = H
		goto b
	}
	bY = base.B2i32(g == 1)
	if g == 1 {
		aG = g
		aH = bY
		ad = j
		aI = H
		goto W
	}
	a5 = base.B2i32(1 < g)
	X = g - a5
	Y = a5
	I = j
	Z = H
	goto F
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bS = base.B2i32(a0 != 1)
	if a0 != 1 {
		s = g
		v = bS
		y = B
		t = f
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a1 = bT
	goto aB
G:
	m.StepsLeft = b - 1
	b0 = Fn1505(m, I, X)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = X
		l = Y
		n = I
		o = Z
		p = d
		q = e
		r = 2
		goto a
	}
	aB = b0
	goto H
I:
	aa = y
	goto J
K:
	m.StepsLeft = b - 1
	b5 = Fn1505(m, c, s)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		k = s
		l = v
		n = aa
		o = t
		p = d
		q = e
		r = 3
		goto a
	}
	J = b5
	goto L
M:
	b8 = base.B2i32(J != c)
	if J != c {
		C = J
		aF = b8
		D = aa
		ac = t
		goto e
	}
	m.StepsLeft = b
	return 2
O:
	a6 = 1
	m.StepsLeft = b - 1
	Fn6875(m, ab, 0, a6)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == a6 {
		k = ab
		l = aC
		n = aD
		o = aE
		p = d
		q = e
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2379(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = K
		l = L
		n = N
		o = O
		p = d
		q = e
		r = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	a7 = base.B2i32(C != D)
	if C != D {
		h = C
		a9 = a7
		ba = D
		ae = ac
		goto aa
	}
	a8 = a7
	goto V
X:
	m.StepsLeft = b - 1
	ch = Fn1401(m, c, ad)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		k = aG
		l = aH
		n = ad
		o = aI
		p = d
		q = e
		r = 6
		goto a
	}
	aJ = ch
	goto Y
Z:
	m.StepsLeft = b
	return aJ
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bb & 8192
	w = bb
	goto ac
ad:
	if af != 0 {
		R = h
		bd = af
		be = w
		bf = ae
		bg = d
		bh = e
		goto as
	}
	P = base.B2i32(h == 0)
	goto ae
af:
	if P != 0 {
		aq = P
		ar = w
		as = ae
		at = d
		au = e
		goto g
	}
	aK = h & 3
	if aK|w&2048 != 0 {
		aq = P
		ar = w
		as = aK
		at = d
		au = e
		goto g
	}
	ag = w & 16781312
	aL = aK
	goto ag
ah:
	if ag != 0 {
		al = ag
		am = w
		an = aL
		ao = d
		ap = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aN = h + 16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO <= aM {
		al = aN
		am = aM
		an = aO
		ao = d
		ap = e
		goto f
	}
	bc = h + 20
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	ah = aN
	Q = aM
	ai = aO
	aj = co
	ak = bc
	goto ai
aj:
	m.StepsLeft = b - 1
	cq = Fn2886(m, aj, Q, 4, ai)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = h
		l = ah
		n = Q
		o = ai
		p = aj
		q = ak
		r = 7
		goto a
	}
	aP = cq
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ah))) = Q
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP
	goto am
an:
	m.StepsLeft = b - 1
	cu = Fn4351(m, h)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		k = h
		l = al
		n = am
		o = an
		p = ao
		q = ap
		r = 8
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	cx = Fn1401(m, c, h)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = h
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = 9
		goto a
	}
	aQ = cx
	goto aq
ar:
	m.StepsLeft = b
	return aQ
at:
	m.StepsLeft = b - 1
	cB = Fn1401(m, c, R)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = R
		l = bd
		n = be
		o = bf
		p = bg
		q = bh
		r = 10
		goto a
	}
	bi = cB
	goto au
av:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cE & -4161537
	m.StepsLeft = b
	return bi
}
func Fn1843(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, G, bp, bq, br, bs, d, aC, aD, aE, bt int32
	var bu, bv, bw, bx, by, bz, f, bA, X, bB, x, bC, Y, bD, bE, aF int32
	var H, bF, Z, aG, bG, bH, aa, aH, bI, bJ, ab, aI, bK, bL, aJ, I int32
	var bM, ac, ad, ae, aK, p, y, z, g, bN, aL, aM, bO, A, B, bP int32
	var aN, bQ, aO, bR, bS, af, bT, J, bU, bV, bW, bX, bY, bZ, aP, b0 int32
	var b1, K, ag, b2, b3, b4, b5, b6, b7, b8, b9, aQ, ca, cb, aR, cc int32
	var cd, ce, cf, cg, ch, ci, aS, cj, ck, cl, aT, aU, cm, n, cn, co int32
	var aV, aW, ah, ai, cp, cq, cr, aj, cs, o, aX, e, ct, cu, C, cv int32
	var aY, cw, cx, cy, ak, cz, L, cA, al, cB, cC, cD, cE, cF, N, cG int32
	var cH, cI, cJ, O, am, an, ao, cK, cL, cM, cN, cO, cP, cQ, cR, aZ int32
	var a0, cS, cT, a1, cU, cV, cW, cX, cY, cZ, c0, P, c1, c2, c3, a2 int32
	var c4, Q, c5, D, c6, c7, E, c8, a3, c9, da, db, ap, dc, R, dd int32
	var aq, de, df, dg, dh, di, S, dj, dk, dl, dm, T, ar, as, at, dn int32
	var do, dp, dq, dr, ds, dt, du, a4, a5, dv, dw, a6, dx, dy, dz, dA int32
	var dB, dC, dD, U, dE, dF, dG, a7, dH, a8, q, dI, dJ, a9, ba, dK int32
	var r, au, dL, s, dM, dN, bb, dO, dP, V, av, aw, ax, dQ, dR, dS int32
	var ay, dT, t, bc, u, bd, dU, be, bf, dV, v, az, dW, w, dX, dY int32
	var bg, dZ, d0, aA, bh, aB, bi, d1, d2, d3, bj, c, d4, h, i, j int32
	var k, l, d5, d6, d7, d8, d9, ea, W, eb, ec, ed int32
	F = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	d = l0
	aC = F
	aD = F
	aE = F
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	f = F
m:
	bA = m.G1
	if bA != 0 {
		goto n
	}
	X = base.B2i32(d == 0)
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	p = d
	y = aC
	z = X
	g = aE
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	A = y
	B = z
s:
	bP = m.G1
	if A != 0 {
		goto t
	}
	aN = 1
u:
	if aN != 0 {
		goto v
	}
	J = A
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	n = p
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	ah = J
	ai = B
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aj = n
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	o = aj
	aX = ah
	e = ai
E:
	ct = m.G1
	if ct == 0 {
		goto F
	}
	C = aX
G:
	cv = m.G1
	if C != 0 {
		goto H
	}
	aY = 1
I:
	if aY != 0 {
		goto J
	}
	L = C
K:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	Q = L
M:
	c5 = m.G1
	if c5 != 0 {
		goto N
	}
	D = base.B2i32(Q != 2)
O:
	c6 = m.G1
	if c6 == 0 {
		goto P
	}
	E = Q
Q:
	c8 = m.G1
	if E != 0 {
		goto R
	}
	a3 = 1
S:
	if a3 != 0 {
		goto T
	}
	R = E
U:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	a8 = R
W:
	q = a8
X:
	dI = m.G1
	if dI == 0 {
		goto Y
	}
	V = o
	av = q
	aw = e
	ax = D
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	ay = V
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	t = ay
	bc = av
	u = aw
	bd = ax
ad:
	dU = m.G1
	if dU == 0 {
		goto ae
	}
	aA = t
	bh = bc
	aB = u
	bi = bd
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
	bj = aB
ah:
	c = bj
a:
	d4 = m.G1
	if d4 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	br = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d = bp
	aC = bs
	aD = bq
	aE = br
	goto k
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = l
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(W))) = h
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = k
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
	goto m
n:
	X = aD
	goto o
p:
	if X|d&3 != 0 {
		goto aj
	}
	ae = d
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	p = ae
	y = aK
	z = -1
	g = aK&31 - 5
	goto q
aj:
	if d&255 != 14 {
		c = -1
		goto a
	}
	x = 0
	bC = m.G0
	Y = bC - 16
	if d == x {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&31 != 20 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ad = bE
d:
	ae = ad
	goto ak
c:
	if 44799 < uint32(d) {
		goto al
	}
	aF = 8
am:
	H = int32(uint32(d) >> (uint(aF) % 32))
	if H == 0 {
		ac = x
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(bF) <= uint32(H) {
		ac = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	aG = Z + 20
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bG&1 == 0 {
		goto an
	}
	aa = aG
ao:
	aH = int32(uint32(H) >> 9)
	bI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(bI) <= uint32(aH) {
		I = x
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bJ+aH<<2)))
	if ab == 0 {
		I = x
		goto f
	}
	aI = ab + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if bK&1 != 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bL
aq:
	I = aJ + H&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = Y + 12
	if I == 0 {
		goto ar
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+4)))
	ac = bM
e:
	ad = ac
	goto d
al:
	aF = 12
	goto am
an:
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aa = bH
	goto ao
ap:
	aJ = aI
	goto aq
ar:
	ad = 0
	goto d
r:
	switch g {
	case 0, 1, 15:
	default:
		c = z
		goto a
	case 6:
		o = p
		aX = y
		e = z
		goto E
	case 7:
		t = p
		bc = y
		u = z
		bd = g
		goto ad
	}
	aL = 127
	aM = int32(uint32(y)>>22) & aL
	if aM != aL {
		c = aM
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[29]))
	A = bO
	B = 0
	goto s
t:
	aN = bP
	goto u
v:
	bQ = m.G1
	aO = 0
	if base.B2i32(bQ == aO)|base.B2i32(f == aO) != 0 {
		goto as
	}
	af = A
at:
	bT = m.G1
	if bT == 0 {
		goto au
	}
av:
	J = af
	goto w
as:
	m.StepsLeft = b - 1
	bR = Fn6212(m, 16846499, 8)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = p
		i = A
		j = B
		k = g
		l = 0
		goto b
	}
	af = bR
	goto at
au:
	*(*int32)(unsafe.Add(a, _consts[29])) = af
	goto av
x:
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	K = p
	ag = J
ax:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ay
	}
	aQ = 0
az:
	if base.B2i32(b2 == 0)|base.B2i32(aQ == 0) != 0 {
		goto aA
	}
	aR = K
aB:
	cc = m.G1
	if cc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = 1
	cm = m.G1
	if cm == aU {
		h = p
		i = J
		j = B
		k = g
		l = aU
		goto b
	}
	n = aT
	goto y
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	K = b0
	ag = b1
	goto ax
aD:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ag
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aT = 0
	goto g
ay:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aQ = b9
	goto az
aA:
	m.StepsLeft = b - 1
	ca = Fn6759(m, K, ag, 2)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aD
	}
	aR = ca
	goto aB
aC:
	aT = aR
	goto g
z:
	co = base.B2i32(n == 2)
	if n == 2 {
		c = B
		goto a
	}
	aV = 0
	aW = base.B2i32(n&1 == aV)
	if aW != aV {
		ah = co
		ai = aW
		goto A
	}
	m.StepsLeft = b
	return n >> 1
B:
	m.StepsLeft = b - 1
	cq = Fn4175(m, n)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = n
		i = ah
		j = ai
		k = g
		l = 2
		goto b
	}
	aj = cq
	goto C
D:
	m.StepsLeft = b
	return aj
F:
	cu = *(*int32)(unsafe.Add(a, _consts[30]))
	C = cu
	goto G
H:
	aY = cv
	goto I
J:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 3) != 0 {
		goto aE
	}
	ak = C
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
aH:
	L = ak
	goto K
aE:
	m.StepsLeft = b - 1
	cx = Fn6212(m, 16845846, 17)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = o
		i = C
		j = e
		k = g
		l = 3
		goto b
	}
	ak = cx
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[30])) = ak
	goto aH
L:
	al = 0
	cB = m.G1
	if cB == 2 {
		goto aI
	}
	O = o
	am = L
	an = al
	ao = al
aJ:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aK
	}
	aZ = al
aL:
	if base.B2i32(cK == 0)|base.B2i32(aZ == 0) != 0 {
		goto aM
	}
	a1 = O
aN:
	cU = m.G1
	if cU == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c4 = m.G1
	if c4 == 1 {
		h = o
		i = L
		j = e
		k = g
		l = 4
		goto b
	}
	Q = a2
	goto M
aI:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	cH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cG
	am = cH
	an = cI
	ao = cJ
	goto aJ
aP:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ao
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a2 = 0
	goto h
aK:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cR
	goto aL
aM:
	a0 = 1
	m.StepsLeft = b - 1
	cS = Fn6923(m, O, am, an, ao, a0)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a0 {
		goto aP
	}
	a1 = cS
	goto aN
aO:
	a2 = a1
	goto h
N:
	D = g
	goto O
P:
	if D != 0 {
		q = Q
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[31]))
	E = c7
	goto Q
R:
	a3 = c8
	goto S
T:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto aQ
	}
	ap = E
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
aT:
	R = ap
	goto U
aQ:
	m.StepsLeft = b - 1
	da = Fn6212(m, 16845828, 17)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		h = o
		i = E
		j = e
		k = D
		l = 5
		goto b
	}
	ap = da
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[31])) = ap
	goto aT
V:
	aq = 0
	de = m.G1
	if de == 2 {
		goto aU
	}
	T = o
	ar = R
	as = aq
	at = aq
aV:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aW
	}
	a4 = aq
aX:
	if base.B2i32(dn == 0)|base.B2i32(a4 == 0) != 0 {
		goto aY
	}
	a6 = T
aZ:
	dx = m.G1
	if dx == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		h = o
		i = R
		j = e
		k = D
		l = 6
		goto b
	}
	a8 = a7
	goto W
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = dj
	ar = dk
	as = dl
	at = dm
	goto aV
a1:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = at
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	a7 = 0
	goto i
aW:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	a4 = du
	goto aX
aY:
	a5 = 1
	m.StepsLeft = b - 1
	dv = Fn6923(m, T, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == a5 {
		goto a1
	}
	a6 = dv
	goto aZ
a0:
	a7 = a6
	goto i
Y:
	if q == 0 {
		c = e
		goto a
	}
	if q&3 != 0 {
		c = e
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if dJ&31 != 12 {
		c = e
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if a9&-2 != 17886608 {
		c = e
		goto a
	}
	ba = q + 20
	if a9&1 == 0 {
		goto a2
	}
	r = ba
a3:
	au = 0
	if r != 0 {
		goto a4
	}
	s = au
a5:
	dM = *(*int32)(unsafe.Add(a, _consts[22]))
	if s < dM {
		goto a6
	}
	bb = au
a7:
	if bb != r {
		c = e
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r+68)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO&16777215<<4)+uint32(_consts[32])))
	if dP != 0 {
		c = s
		goto a
	}
	V = r
	av = s
	aw = s
	ax = au
	goto Z
a2:
	dK = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = dK
	goto a3
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(r+68)))
	s = dL & 16777215
	goto a5
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(s<<4)+uint32(_consts[23])))
	bb = dN
	goto a7
aa:
	m.StepsLeft = b - 1
	dR = Fn1842(m, V)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		h = V
		i = av
		j = aw
		k = ax
		l = 7
		goto b
	}
	ay = dR
	goto ab
ac:
	m.StepsLeft = b
	return ay
ae:
	be = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if be&-2 != 17886608 {
		c = u
		goto a
	}
	if t == 0 {
		c = u
		goto a
	}
	if t&3 != 0 {
		c = u
		goto a
	}
	bf = t + 20
	if be&1 == 0 {
		goto a8
	}
	v = bf
a9:
	az = 0
	if v != 0 {
		goto ba
	}
	w = az
bb:
	dX = *(*int32)(unsafe.Add(a, _consts[22]))
	if w < dX {
		goto bc
	}
	bg = az
bd:
	if bg != v {
		c = u
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(v+68)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ&16777215<<4)+uint32(_consts[32])))
	if d0 != 0 {
		c = w
		goto a
	}
	aA = v
	bh = w
	aB = w
	bi = az
	goto af
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = dV
	goto a9
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(v+68)))
	w = dW & 16777215
	goto bb
bc:
	dY = *(*int32)(unsafe.Add(a, uint32(w<<4)+uint32(_consts[23])))
	bg = dY
	goto bd
ag:
	m.StepsLeft = b - 1
	d2 = Fn1842(m, aA)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = aA
		i = bh
		j = aB
		k = bi
		l = 8
		goto b
	}
	bj = d2
	goto ah
ai:
	m.StepsLeft = b
	return c
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, cG, cH, cI, cJ, cK, v, cL, cM, cN, cO, cP, cQ, cR, cS, B int32
	var o, K, f, bh, bi, bj, bk, cT, cU, cV, cW, cX, cY, cZ, e, c0 int32
	var c1, bl, bm, bn, bo, aq, n, L, C, c2, bp, ar, c3, c4, c5, c6 int32
	var c7, as, c8, c9, da, S, at, bq, db, dc, dd, de, df, dg, dh, br int32
	var di, dj, D, dk, bs, dl, dm, au, dn, do, dp, dq, dr, ds, dt, av int32
	var du, dv, dw, bt, dx, w, dy, dz, aw, dA, dB, g, dC, bu, dD, T int32
	var x, dE, dF, dG, U, dH, bv, p, V, dI, bw, dJ, dK, bx, W, ax int32
	var by, bz, dL, N, bA, ay, dM, az, dN, dO, dP, dQ, dR, aA, dS, dT int32
	var dU, y, bB, bC, dV, dW, dX, dY, dZ, d0, d1, aB, d2, bD, d3, bE int32
	var d4, X, E, d5, bF, d6, d7, t, d8, d9, ea, bG, aC, eb, bH, ec int32
	var ed, bI, bJ, bK, bL, ee, ef, eg, eh, ei, ej, aD, ek, el, em, aE int32
	var en, d, eo, ep, Y, eq, Z, er, es, et, eu, ev, O, ew, ex, ey int32
	var ez, eA, aF, aG, P, bM, bN, eB, eC, eD, eE, eF, eG, eH, aH, eI int32
	var eJ, aI, bO, eK, aJ, bP, aa, eL, eM, ab, eN, bQ, bR, eO, eP, aK int32
	var eQ, eR, eS, eT, aL, eU, eV, bS, eW, bT, eX, bU, bV, bW, eY, eZ int32
	var e0, e1, e2, e3, Q, e4, e5, e6, bX, e7, c, e8, e9, fa, ac, q int32
	var fb, aM, fc, fd, fe, ff, fg, aN, fh, fi, fj, ad, bY, bZ, fk, fl int32
	var fm, fn, fo, fp, fq, aO, fr, fs, r, aP, ft, fu, ae, F, aQ, fv int32
	var b0, fw, fx, aR, fy, af, aS, fz, fA, b1, fB, b2, fC, b3, b4, b5 int32
	var fD, fE, fF, fG, fH, fI, aT, fJ, fK, fL, b6, fM, ag, fN, fO, fP int32
	var fQ, fR, fS, aU, fT, fU, fV, ah, aV, ai, fW, fX, fY, fZ, f0, f1 int32
	var f2, aW, f3, b7, f4, f5, f6, b8, f7, f8, b9, f9, ga, gb, gc, gd int32
	var ge, aX, gf, gg, gh, ca, gi, cb, gj, z, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, aY, gx, gy, gz, gA, gB, gC, gD, gE, cc int32
	var gF, gG, gH, gI, gJ, gK, gL, cd, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, G, gV, gW, gX, gY, gZ, H, g0, g1, g2, g3, g4, g5, u, ce int32
	var cf, aj, aZ, ak, g6, g7, g8, g9, ha, hb, hc, a0, hd, a1, he, cg int32
	var ch, al, a2, hf, a3, a4, a5, ci, hg, R, am, an, ao, ap, hh, cj int32
	var hi, hj, a6, hk, a7, a8, a9, ba, bb, hl, hm, ck, hn, ho, cl, cm int32
	var cn, co, cp, cq, hp, hq, hr, hs, ht, hu, I, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, bc, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var cr, hP, hQ, hR, hS, hT, hU, hV, cs, hW, hX, hY, hZ, h0, h1, h2 int32
	var bd, be, bf, bg, h3, h4, h5, ct, s, h6, h7, cu, h8, h9, cv, cw int32
	var cx, cy, ia, ib, ic, h, i, j, k, l, id, ie, ig, ih, ii, ij int32
	var A, ik, il, im int32
	var cz, cA, cB, cC, cD, cE, cF int64
	_, _ = f6, hm
	J = 0
	cG = m.G1
	if cG == 2 {
		goto v
	}
	B = l0
	o = l1
	K = l2
	f = l3
	bh = J
	bi = J
	bj = J
	bk = J
w:
	cT = m.G1
	if cT == 2 {
		goto x
	}
	e = J
y:
	c0 = m.G1
	if c0 == 0 {
		goto z
	}
	aq = bh
	n = bi
	L = bj
	C = bk
A:
	c2 = m.G1
	bp = 0
	if base.B2i32(c2 == bp)|base.B2i32(e == bp) != 0 {
		goto B
	}
	w = aq
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
	g = K
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	T = B
	x = L
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	U = T
K:
	dH = m.G1
	if dH == 0 {
		goto L
	}
	p = U
	V = w
M:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	ay = V
O:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	d = ay
Q:
	eo = m.G1
	if eo == 0 {
		goto R
	}
	Y = p
S:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	c = Y
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	ac = g
	q = x
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
	ag = ac
Y:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	cb = ag
aa:
	gj = m.G1
	if gj != 0 {
		goto ab
	}
	z = base.B2i32(c == 0)
ac:
	gk = m.G1
	if gk == 0 {
		goto ad
	}
ae:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
b:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 9) != 0 {
		goto ai
	}
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 10) != 0 {
		goto ak
	}
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 11) != 0 {
		goto am
	}
an:
	h2 = m.G1
	if h2 == 0 {
		goto ao
	}
ap:
	bd = c
	be = z
	bf = d
	bg = q
f:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	cv = bd
	cw = be
	cx = bf
	cy = bg
ar:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(e == 12) != 0 {
		goto as
	}
at:
	ic = m.G1
	if ic == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	cM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	B = cL
	o = cS
	K = cM
	f = cN
	bh = cO
	bi = cP
	bj = cQ
	bk = cR
	goto w
a:
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = l
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 4
	ij = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = C
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 32
	m.StepsLeft = b
	return 0
x:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	e = cZ
	goto y
z:
	c1 = m.G0
	bl = c1 + -64
	m.G0 = bl
	bm = 4
	bn = o << (uint(bm) % 32)
	bo = bn + B
	aq = bn
	n = bl
	L = bo + bm
	C = bo
	goto A
B:
	ar = 0
	c3 = m.G1
	if c3 == 2 {
		goto av
	}
	S = K
	at = ar
	bq = ar
aw:
	db = m.G1
	if db == 2 {
		goto ax
	}
	br = ar
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
	D = bq
aA:
	dk = m.G1
	bs = 0
	if base.B2i32(dk == bs)|base.B2i32(br == bs) != 0 {
		goto aB
	}
	au = at
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dx = m.G1
	if dx == 1 {
		h = B
		i = K
		j = aq
		k = L
		l = 0
		goto a
	}
	w = bt
	goto C
av:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	da = *(*int32)(unsafe.Add(a, uint32(as)+8))
	S = c8
	at = da
	bq = c9
	goto aw
aE:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(av))) = S
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bt = 0
	goto g
ax:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	br = dh
	goto ay
az:
	m.StepsLeft = b - 1
	dj = Fn8120(m, S)
	a = m.M
	b = m.StepsLeft
	D = dj + 1
	goto aA
aB:
	m.StepsLeft = b - 1
	dl = Fn2867(m, D)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aE
	}
	au = dl
	goto aC
aD:
	if D == 0 {
		goto h
	}
	if D == 0 {
		goto h
	}
	base.MemoryCopy(m, au, S, D)
h:
	bt = au
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(L))) = w
	goto E
F:
	aw = 1
	m.StepsLeft = b - 1
	dA = Fn2751(m, aw, 76)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == aw {
		h = B
		i = K
		j = w
		k = L
		l = aw
		goto a
	}
	g = dA
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	bu = C + 8
	*(*int32)(unsafe.Add(a, uint32(bu))) = g
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[33])))
	T = dD
	x = bu
	goto I
J:
	m.StepsLeft = b - 1
	dF = Fn5741(m, T, w, o)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		h = T
		i = g
		j = w
		k = x
		l = 2
		goto a
	}
	U = dF
	goto K
L:
	if U != 0 {
		cv = U
		cw = g
		cx = w
		cy = x
		goto ar
	}
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	p = bv
	V = base.B2i32(bv == 0)
	goto M
N:
	if V != 0 {
		bd = p
		be = g
		bf = V
		bg = x
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw&8192 != 0 {
		goto aF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p+20)))
	dK = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bx = dJ
	W = dK
aG:
	ax = 2
	if W == 0 {
		N = ax
		goto d
	}
	if o < 0 {
		goto aH
	}
	if W <= o {
		N = ax
		goto d
	}
	bz = o
aI:
	dL = *(*int32)(unsafe.Add(a, uint32(bx+bz<<2)))
	N = dL
d:
	bA = base.B2i32(N != 2)
	if N != 2 {
		bd = p
		be = g
		bf = bA
		bg = x
		goto f
	}
	ay = bA
	goto O
aF:
	bx = p + 12
	W = int32(uint32(bw)>>15) & 127
	goto aG
aH:
	by = W + o
	if 0 <= by {
		bz = by
		goto aI
	}
	N = ax
	goto d
P:
	az = 0
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	y = p
	bB = az
	bC = az
aK:
	dV = m.G1
	if dV == 2 {
		goto aL
	}
	aB = az
aM:
	d2 = m.G1
	if d2 == 0 {
		goto aN
	}
	X = bB
	E = bC
aO:
	d5 = m.G1
	bF = 0
	if base.B2i32(d5 == bF)|base.B2i32(aB == bF) != 0 {
		goto aP
	}
	t = X
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	aC = y
aS:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aB == 1) != 0 {
		goto aT
	}
aU:
	ed = m.G1
	if ed == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	en = m.G1
	if en == 1 {
		h = p
		i = g
		j = ay
		k = x
		l = 3
		goto a
	}
	d = aE
	goto Q
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	dT = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	y = dS
	bB = dU
	bC = dT
	goto aK
i:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bL
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = E
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 12
	aE = 0
	goto e
aL:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aB = d1
	goto aM
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if bD&8192 != 0 {
		goto aW
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	bE = d3
aX:
	d4 = *(*int32)(unsafe.Add(a, _consts[24]))
	X = d4
	E = bE
	goto aO
aW:
	bE = int32(uint32(bD)>>15) & 127
	goto aX
aP:
	m.StepsLeft = b - 1
	d6 = Fn1339(m, X, E)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bJ = y
		bK = X
		bL = 0
		goto i
	}
	t = d6
	goto aQ
aR:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if d9&32 != 0 {
		goto aY
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y+20)))
	bG = ea
aZ:
	aC = bG
	goto aS
aY:
	bG = y + 12
	goto aZ
aT:
	m.StepsLeft = b - 1
	Fn1343(m, t, 0, E, aC, t)
	a = m.M
	b = m.StepsLeft
	bH = 1
	ec = m.G1
	if ec == bH {
		bJ = aC
		bK = t
		bL = bH
		goto i
	}
	goto aU
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t+12))) = E
		aE = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bI&-4161537 | E<<15
	aE = t
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	ep = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = ep
	goto S
T:
	Z = 0
	er = m.G1
	if er == 2 {
		goto a0
	}
	aF = Y
	aG = g
	P = 17886608
	bM = Z
	bN = Z
a1:
	eB = m.G1
	if eB == 2 {
		goto a2
	}
	aH = Z
a3:
	eI = m.G1
	if eI == 0 {
		goto a4
	}
	aJ = bM
	bP = Z
	aa = bN
a5:
	eL = m.G1
	if eL == 0 {
		goto a6
	}
	ab = aF
a7:
	eN = m.G1
	bQ = 0
	if base.B2i32(eN == bQ)|base.B2i32(aH == bQ) != 0 {
		goto a8
	}
a9:
	eP = m.G1
	if eP == 0 {
		goto ba
	}
	aK = ab
bb:
	eQ = m.G1
	if eQ == 0 {
		goto bc
	}
	aL = aa
bd:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto be
	}
	bT = P
bf:
	eX = m.G1
	if eX == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e7 = m.G1
	if e7 == 1 {
		h = Y
		i = g
		j = d
		k = x
		l = 4
		goto a
	}
	c = bX
	goto U
a0:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 20
	ev = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aF = ew
	aG = ex
	P = ey
	bM = eA
	bN = ez
	goto a1
k:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bW
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aJ
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	bX = 0
	goto j
a2:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aH = eH
	goto a3
a4:
	eJ = m.G0
	aI = eJ - 16
	m.G0 = aI
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bO
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(P+60))))
	aJ = aI
	bP = base.B2i32(eK&2 == 0)
	aa = bO
	goto a5
a6:
	if bP != 0 {
		aK = aF
		goto bb
	}
	eM = *(*int32)(unsafe.Add(a, _consts[36]))
	ab = eM
	goto a7
a8:
	bR = 0
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16886377, bR)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bU = ab
		bV = aa
		bW = bR
		goto k
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	eR = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+328)))
	aL = eT
	goto bd
be:
	m.StepsLeft = b - 1
	eV = Fn2747(m, aL, aK, 0, aG, P, 24)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eW = m.G1
	if eW == bS {
		bU = aK
		bV = aL
		bW = bS
		goto k
	}
	bT = eV
	goto bf
bg:
	m.G0 = aJ + 16
	bX = bT
	goto j
V:
	e9 = *(*int32)(unsafe.Add(a, _consts[37]))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = fa
	q = e9
	goto W
X:
	aM = 0
	fc = m.G1
	if fc == 2 {
		goto bh
	}
	ad = ac
	bY = aM
	bZ = aM
bi:
	fk = m.G1
	if fk == 2 {
		goto bj
	}
	aO = aM
bk:
	fr = m.G1
	if fr == 0 {
		goto bl
	}
	ae = ad
	F = bY
	aQ = bZ
bm:
	fv = m.G1
	b0 = 0
	if base.B2i32(fv == b0)|base.B2i32(aO == b0) != 0 {
		goto bn
	}
	aR = ae
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
	af = aR
	aS = aQ
bq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(aO == 1) != 0 {
		goto br
	}
	b2 = af
bs:
	fC = m.G1
	if fC == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fM = m.G1
	if fM == 1 {
		h = c
		i = ac
		j = d
		k = q
		l = 5
		goto a
	}
	ag = b6
	goto Y
bh:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aN)))
	fi = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ad = fh
	bY = fj
	bZ = fi
	goto bi
m:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = b5
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = b3
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = b4
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 12
	b6 = 0
	goto l
bj:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aO = fq
	goto bk
bl:
	fs = m.G0
	r = fs - 32
	m.G0 = r
	m.StepsLeft = b - 1
	aP = Fn8120(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aP
	ft = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ft
	fu = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(fu)
	ae = r + 4
	F = r
	aQ = aP
	goto bm
bn:
	m.StepsLeft = b - 1
	fw = Fn5803(m, ae)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		b3 = ae
		b4 = aQ
		b5 = 0
		goto m
	}
	aR = fw
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = aR
	af = F + 4
	aS = F + 30
	goto bq
br:
	m.StepsLeft = b - 1
	fA = Fn5787(m, 18651696, af, aS)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fB = m.G1
	if fB == b1 {
		b3 = af
		b4 = aS
		b5 = b1
		goto m
	}
	b2 = fA
	goto bs
bt:
	m.G0 = F + 32
	b6 = b2
	goto l
Z:
	fO = m.G1
	if fO == 2 {
		goto bu
	}
	ah = c
	aV = q
	ai = ag
bv:
	fW = m.G1
	if fW == 2 {
		goto bw
	}
	aW = 0
bx:
	f3 = m.G1
	b7 = 0
	if base.B2i32(f3 == b7)|base.B2i32(aW == b7) != 0 {
		goto by
	}
bz:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(aW == 1) != 0 {
		goto bA
	}
bB:
	f8 = m.G1
	if f8 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gi = m.G1
	if gi == 1 {
		h = c
		i = ag
		j = d
		k = q
		l = 6
		goto a
	}
	cb = ca
	goto aa
bu:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 12
	fS = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(aU)))
	fU = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = fT
	aV = fU
	ai = fV
	goto bv
o:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = b9
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = ai
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 12
	ca = 0
	goto n
bw:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aW = f2
	goto bx
by:
	m.StepsLeft = b - 1
	Fn6772(m, ah)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		b9 = 0
		goto o
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	f6 = Fn6775(m, ah, aV, ai)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	f7 = m.G1
	if f7 == b8 {
		b9 = b8
		goto o
	}
	goto bB
bC:
	ca = ai
	goto n
ab:
	z = cb
	goto ac
ad:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gl&8 != 0 {
		goto b
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6705(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 7
		goto a
	}
	goto b
ag:
	gq = m.G1
	if gq == 2 {
		goto bD
	}
	aY = c
bE:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto bF
	}
	cc = 0
bG:
	if base.B2i32(gx == 0)|base.B2i32(cc == 0) != 0 {
		goto bH
	}
bI:
	gG = m.G1
	if gG == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gR = m.G1
	if gR == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 8
		goto a
	}
	goto ah
bD:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 4
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	aY = gw
	goto bE
bJ:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	cd = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + cd
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = aY
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + cd
	goto p
bF:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cc = gE
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn4905(m, aY)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bJ
	}
	goto bI
ai:
	m.StepsLeft = b - 1
	Fn1351(m, d, o, c)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 9
		goto a
	}
	goto aj
ak:
	G = 0
	gV = m.G1
	if gV == 2 {
		goto bK
	}
	u = d
	ce = G
	cf = G
	aj = G
	aZ = G
	ak = G
bL:
	g6 = m.G1
	if g6 == 2 {
		goto bM
	}
	a0 = G
bN:
	hd = m.G1
	if hd != 0 {
		goto bO
	}
	a1 = base.B2i32(u == 0)
bP:
	he = m.G1
	if he == 0 {
		goto bQ
	}
	al = a1
	a2 = cf
bR:
	hf = m.G1
	if hf == 0 {
		goto bS
	}
	R = al
	am = a2
	an = aj
	ao = aZ
	ap = ak
bT:
	hh = m.G1
	cj = 0
	if base.B2i32(hh == cj)|base.B2i32(a0 == cj) != 0 {
		goto bU
	}
	a6 = am
bV:
	hk = m.G1
	if hk == 0 {
		goto bW
	}
bX:
	a7 = R
	a8 = a6
	a9 = an
	ba = ao
	bb = ap
q:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(a0 == 1) != 0 {
		goto bY
	}
c:
	ho = m.G1
	if ho == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hy = m.G1
	if hy == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 10
		goto a
	}
	goto al
bK:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 24
	gZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g0 = *(*int32)(unsafe.Add(a, uint32(H)))
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = g0
	ce = g1
	cf = g5
	aj = g2
	aZ = g3
	ak = g4
	goto bL
s:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = cq
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cp
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	goto r
bM:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	a0 = hc
	goto bN
bO:
	a1 = ce
	goto bP
bQ:
	if a1 != 0 {
		goto c
	}
	if u&3 != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = cg & 2048
	if ch != 0 {
		goto c
	}
	al = cg & 16789504
	a2 = ch
	goto bR
bS:
	if al != 0 {
		a7 = al
		a8 = a2
		a9 = aj
		ba = aZ
		bb = ak
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a4 = u + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= a3 {
		a7 = a3
		a8 = a5
		a9 = aj
		ba = a4
		bb = ak
		goto q
	}
	ci = u + 20
	hg = *(*int32)(unsafe.Add(a, uint32(ci)))
	R = a3
	am = a5
	an = hg
	ao = a4
	ap = ci
	goto bT
bU:
	m.StepsLeft = b - 1
	hi = Fn2886(m, an, R, 4, am)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		cl = R
		cm = am
		cn = an
		co = ao
		cp = ap
		cq = 0
		goto s
	}
	a6 = hi
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(ao))) = R
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6
	goto bX
bY:
	m.StepsLeft = b - 1
	hm = Fn4351(m, u)
	a = m.M
	b = m.StepsLeft
	ck = 1
	hn = m.G1
	if hn == ck {
		cl = a7
		cm = a8
		cn = a9
		co = ba
		cp = bb
		cq = ck
		goto s
	}
	goto c
am:
	hA = m.G1
	if hA == 2 {
		goto bZ
	}
	bc = d
b0:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto b1
	}
	cr = 0
b2:
	if base.B2i32(hH == 0)|base.B2i32(cr == 0) != 0 {
		goto b3
	}
b4:
	hQ = m.G1
	if hQ == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = z
		j = d
		k = q
		l = 11
		goto a
	}
	goto an
bZ:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bc = hG
	goto b0
b5:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = 0
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + cs
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = bc
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + cs
	goto t
b1:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cr = hO
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4905(m, bc)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		goto b5
	}
	goto b4
ao:
	*(*int32)(unsafe.Add(a, _consts[34])) = d
	goto ap
aq:
	if f == 0 {
		goto u
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h4 != 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(f)+32))
	cD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cE = *(*int64)(unsafe.Add(a, uint32(f)+48))
	cF = *(*int64)(unsafe.Add(a, uint32(f)+56))
	ct = 8
	s = *(*int32)(unsafe.Add(a, uint32(C+ct)))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(s+56))) = cF
	*(*int64)(unsafe.Add(a, uint32(s+48))) = cE
	*(*int64)(unsafe.Add(a, uint32(s+40))) = cD
	*(*int64)(unsafe.Add(a, uint32(s+32))) = cC
	*(*int64)(unsafe.Add(a, uint32(s+24))) = cB
	*(*int64)(unsafe.Add(a, uint32(s+16))) = cA
	cu = s + ct
	*(*int64)(unsafe.Add(a, uint32(cu))) = cz
	*(*int64)(unsafe.Add(a, uint32(n))) = cz
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cE
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cF
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = h5
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h9
u:
	m.G0 = n - -64
	m.StepsLeft = b
	return o
as:
	m.StepsLeft = b - 1
	Fn2289(m, 16869935, 0)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		h = cv
		i = cw
		j = cx
		k = cy
		l = 12
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bH, bI, bJ, bK, bL, l, bM, bN, bO, bP, bQ, bR, bS, d, i int32
	var e, aM, aN, y, aO, bT, bU, bV, bW, bX, bY, bZ, j, b0, b1, aP int32
	var b2, Y, f, b3, b4, aQ, aR, H, Z, b5, b6, z, A, b7, aS, b8 int32
	var aT, b9, ca, aa, cb, I, cc, cd, ce, cf, cg, ch, aU, ci, cj, J int32
	var ab, ck, cl, cm, cn, co, cp, cq, cr, aV, cs, ct, aW, cu, cv, cw int32
	var cx, cy, cz, cA, aX, cB, cC, cD, aY, aZ, cE, g, cF, a0, K, ac int32
	var cG, cH, cI, cJ, a1, B, cK, L, a2, a3, a4, ad, N, ae, cL, C int32
	var a5, a6, cM, a7, a8, a9, af, ag, c, cN, cO, v, O, cP, cQ, cR int32
	var ah, cS, cT, cU, ba, cV, bb, bc, bd, cW, ai, cX, cY, aj, P, Q int32
	var ak, al, am, cZ, c0, c1, k, D, w, E, be, c2, c3, bf, an, c4 int32
	var c5, c6, F, c7, c8, c9, ao, bg, bh, da, ap, db, bi, bj, dc, bk int32
	var aq, R, ar, as, at, dd, de, df, S, au, av, bl, bm, bn, dg, dh int32
	var aw, bo, bp, ax, ay, az, aA, bq, br, di, T, dj, dk, dl, dm, dn int32
	var U, do, dp, dq, dr, h, bs, bt, aB, ds, dt, du, dv, dw, dx, dy int32
	var aC, dz, dA, bu, bv, V, aD, dB, bw, aE, dC, bx, dD, dE, aF, dF int32
	var by, dG, dH, dI, dJ, bz, W, aG, aH, dK, dL, bA, dM, aI, dN, dO int32
	var bB, bC, bD, bE, dP, dQ, dR, dS, dT, dU, X, dV, dW, dX, bF, dY int32
	var bG, aJ, aK, aL, dZ, G, d0, n, o, p, q, r, s, t, d1, d2 int32
	var d3, d4, d5, d6, u, d7, d8, d9 int32
	x = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	d = l0
	i = l1
	e = l2
	aM = x
	aN = x
	y = x
	aO = x
k:
	bT = m.G1
	if bT == 2 {
		goto l
	}
	j = x
m:
	b0 = m.G1
	if b0 == 0 {
		goto n
	}
	Y = aM
	f = aO
o:
	b3 = m.G1
	if b3 == 0 {
		goto p
	}
	H = Y
	Z = aN
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	z = H
	A = Z
s:
	b7 = m.G1
	if z != 0 {
		goto t
	}
	aS = 1
u:
	if aS != 0 {
		goto v
	}
	I = z
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	g = I
y:
	cF = m.G1
	if cF == 0 {
		goto z
	}
	K = A
	ac = y
A:
	cG = m.G1
	if cG|K != 0 {
		goto B
	}
	B = g >> 1
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	a3 = g
	a4 = ac
E:
	ad = a3
	N = B
	ae = a4
d:
	cL = m.G1
	if cL != 0 {
		goto F
	}
	C = N & 16777215
	a5 = *(*int32)(unsafe.Add(a, _consts[22]))
	a6 = base.B2i32(a5 <= C)
	if a5 <= C {
		af = C
		ag = a6
		c = 0
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[23])))
	a7 = C
	a8 = a6
	a9 = cM
G:
	af = a7
	ag = a8
	c = a9
e:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	v = af
	O = ag
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	ah = O
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	P = d
	Q = i
	ak = e
	al = v
	am = ah
M:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
O:
	c1 = m.G1
	if c1 == 0 {
		goto P
	}
	k = P
	D = Q
	w = ak
	E = al
	be = am
Q:
	c2 = m.G1
	if c2 == 0 {
		goto R
	}
	an = be
S:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
	F = an
U:
	c7 = m.G1
	if c7 == 0 {
		goto V
	}
	R = k
	ar = D
	as = w
	at = E
W:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(j == 5) != 0 {
		goto X
	}
Y:
	df = m.G1
	if df == 0 {
		goto Z
	}
	S = R
	au = ar
	av = as
	bl = c
	bm = at
	bn = F
aa:
	dg = m.G1
	if dg == 0 {
		goto ab
	}
	bo = S
	bp = bl
ac:
	ax = bo
	ay = au
	az = av
	aA = bp
	bq = bm
	br = bn
ad:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(j == 6) != 0 {
		goto ae
	}
	bG = ax
af:
	aJ = bG
	aK = ay
	aL = aA
f:
	dZ = m.G1
	if dZ == 0 {
		goto ag
	}
ah:
	G = aL
b:
	d0 = m.G1
	if d0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = bM
	i = bS
	e = bN
	aM = bO
	aN = bP
	y = bQ
	aO = bR
	goto k
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = t
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = f
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 28
	m.StepsLeft = b
	return 0
l:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto m
n:
	b1 = m.G0
	aP = b1 - 32
	m.G0 = aP
	b2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Y = b2
	f = aP
	goto o
p:
	if Y != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(e)))
		aQ = 127
		aR = int32(uint32(b4)>>22) & aQ
		H = base.B2i32(aR != aQ)
		Z = aR
		goto q
	}
	G = d
	goto b
r:
	if H != 0 {
		ad = H
		N = Z
		ae = y
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[29]))
	z = b6
	A = 0
	goto s
t:
	aS = b7
	goto u
v:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(j == aT) != 0 {
		goto aj
	}
	aa = z
ak:
	cb = m.G1
	if cb == 0 {
		goto al
	}
am:
	I = aa
	goto w
aj:
	m.StepsLeft = b - 1
	b9 = Fn6212(m, 16846499, 8)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		n = d
		o = i
		p = e
		q = z
		r = A
		s = y
		t = 0
		goto a
	}
	aa = b9
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[29])) = aa
	goto am
x:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	J = e
	ab = I
ao:
	ck = m.G1
	cl = m.G1
	if cl == 2 {
		goto ap
	}
	aV = 0
aq:
	if base.B2i32(ck == 0)|base.B2i32(aV == 0) != 0 {
		goto ar
	}
	aW = J
as:
	cu = m.G1
	if cu == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cE = m.G1
	if cE == aZ {
		n = d
		o = i
		p = e
		q = I
		r = A
		s = y
		t = aZ
		goto a
	}
	g = aY
	goto y
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	J = ci
	ab = cj
	goto ao
au:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = J
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ab
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aY = 0
	goto g
ap:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aV = cr
	goto aq
ar:
	m.StepsLeft = b - 1
	cs = Fn6759(m, J, ab, 2)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto au
	}
	aW = cs
	goto as
at:
	aY = aW
	goto g
z:
	a0 = base.B2i32(g == 2)
	if g == 2 {
		ad = g
		N = A
		ae = a0
		goto d
	}
	K = base.B2i32(g&1 == 0)
	ac = a0
	goto A
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto av
	}
	a1 = K
aw:
	B = a1
	goto C
av:
	m.StepsLeft = b - 1
	cI = Fn4175(m, g)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		n = d
		o = i
		p = e
		q = g
		r = K
		s = ac
		t = 2
		goto a
	}
	a1 = cI
	goto aw
D:
	L = 0
	a2 = base.B2i32(B < L)
	if B < L {
		af = B
		ag = a2
		c = L
		goto e
	}
	a3 = L
	a4 = a2
	goto E
F:
	a7 = N
	a8 = ae
	a9 = ad
	goto G
H:
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	v = cO
	O = base.B2i32(d != c)
	goto I
J:
	if O != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(d+12)))
		ah = base.B2i32(cR != 1)
		goto K
	}
	cQ = base.B2i32(v == 1048576)
	if v == 1048576 {
		S = d
		au = i
		av = e
		bl = cQ
		bm = v
		bn = O
		goto aa
	}
	G = d
	goto b
L:
	if ah != 0 {
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cT&1 != 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if cU != 1 {
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	cV = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		k = d
		D = i
		w = e
		E = v
		be = cV
		goto Q
	}
c:
	bb = 16938068
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	bd = base.B2i32(bc == d)
	if bd == 0 {
		goto ax
	}
	ai = bb
ay:
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	if bc != c {
		goto az
	}
	aj = bb
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	P = cX
	Q = f + 16
	ak = aj
	al = ai
	am = bd
	goto M
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ai = cW
	goto ay
az:
	cY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aj = cY
	goto aA
N:
	m.StepsLeft = b - 1
	Fn2269(m, P, 16806955, Q)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		n = P
		o = Q
		p = ak
		q = c
		r = al
		s = am
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	bf = base.B2i32(c != c3)
	if bf != 0 {
		an = bf
		goto S
	}
	G = k
	goto b
T:
	m.StepsLeft = b - 1
	c5 = Fn5816(m, w)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = k
		o = D
		p = w
		q = c
		r = E
		s = an
		t = 4
		goto a
	}
	F = c5
	goto U
V:
	if F != 0 {
		goto aB
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[41]))
	if base.B2i32(k != c8)&base.B2i32(E != 1048576) == 0 {
		goto aC
	}
	bg = 16938068
	bh = *(*int32)(unsafe.Add(a, _consts[39]))
	if k != bh {
		goto aD
	}
	ap = bg
aE:
	db = *(*int32)(unsafe.Add(a, _consts[40]))
	bi = base.B2i32(bh == c)
	if bi == 0 {
		goto aF
	}
	bk = bi
	aq = bg
aG:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	R = db
	ar = bk
	as = aq
	at = ap
	goto W
aB:
	G = k
	goto b
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = c9 & 3145728
	if ao == 0 {
		ax = ao
		ay = D
		az = w
		aA = c
		bq = E
		br = F
		goto ad
	}
	aJ = ao
	aK = D
	aL = c
	goto f
aD:
	da = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ap = da
	goto aE
aF:
	bj = c + 4
	dc = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = bj
	aq = dc
	goto aG
X:
	m.StepsLeft = b - 1
	Fn2269(m, R, 16806955, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		n = R
		o = ar
		p = as
		q = c
		r = at
		s = F
		t = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dh = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = dh & 3145728
	if aw != 0 {
		aJ = aw
		aK = au
		aL = S
		goto f
	}
	bo = aw
	bp = S
	goto ac
ae:
	T = 0
	dj = m.G1
	if dj == 2 {
		goto aH
	}
	h = az
	bs = T
	bt = T
	aB = T
aI:
	ds = m.G1
	if ds == 2 {
		goto aJ
	}
	aC = T
aK:
	dz = m.G1
	if dz == 0 {
		goto aL
	}
	V = bs
	aD = bt
aM:
	dB = m.G1
	if V != 0 {
		goto aN
	}
	bw = 1
aO:
	aE = 0
	dC = m.G1
	if base.B2i32(dC == aE)|base.B2i32(aC == aE) != 0 {
		goto aP
	}
	bx = aE
aQ:
	if bx != 0 {
		goto aR
	}
	aF = aD
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	W = V
	aG = aF
	aH = aB
aU:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(aC == 1) != 0 {
		goto aV
	}
	aI = W
aW:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dY = m.G1
	if dY == 1 {
		n = ax
		o = ay
		p = az
		q = aA
		r = bq
		s = br
		t = 6
		goto a
	}
	bG = bF
	goto af
aH:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	dp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = do
	bs = dr
	bt = dp
	aB = dq
	goto aI
i:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bE
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(X))) = h
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bD
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bF = 0
	goto h
aJ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aC = dy
	goto aK
aL:
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = 127
	bv = int32(uint32(dA)>>22) & bu
	V = base.B2i32(bv != bu)
	aD = bv
	goto aM
aN:
	bw = dB
	goto aO
aP:
	bx = bw
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn1843(m, h)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bB = V
		bC = aD
		bD = aB
		bE = 0
		goto i
	}
	aF = dD
	goto aS
aT:
	by = h + 16
	m.StepsLeft = b - 1
	dG = Fn1850(m, aF)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dI&32 != 0 {
		goto aY
	}
	bz = by
aZ:
	W = bz
	aG = dG
	aH = dH
	goto aU
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dJ
	goto aZ
aV:
	m.StepsLeft = b - 1
	dL = Fn5814(m, W, aH, aG)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dM = m.G1
	if dM == bA {
		bB = W
		bC = aG
		bD = aH
		bE = bA
		goto i
	}
	aI = dL
	goto aW
aX:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = dO&-3145729 | aI
	bF = aI
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	goto ah
ai:
	m.G0 = f + 32
	m.StepsLeft = b
	return G
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bB, bC, bD, bE, bF, t, bG, bH, bI, bJ, bK, bL, c, d, n int32
	var aL, aM, aN, bM, bN, bO, bP, bQ, bR, bS, e, bT, bU, aO, af, q int32
	var o, bV, G, bW, aP, aQ, bX, H, bY, aR, bZ, f, b0, ag, b1, b2 int32
	var ah, b3, b4, ai, I, aj, b5, aS, b6, b7, aT, r, p, b8, J, b9 int32
	var ca, aU, cb, z, cc, cd, aV, u, ak, ce, cf, K, cg, L, ch, A int32
	var ci, cj, ck, cl, cm, N, cn, co, cp, cq, O, aW, aX, aY, cr, cs int32
	var ct, cu, cv, cw, cx, aZ, cy, cz, al, a0, a1, a2, a3, a4, cA, P int32
	var cB, a5, Q, a6, R, cC, a7, cD, a8, a9, ba, bb, bc, cE, am, an int32
	var cF, bd, cG, cH, cI, cJ, cK, cL, cM, cN, S, cO, cP, cQ, cR, s int32
	var cS, B, cT, cU, ao, cV, cW, cX, cY, cZ, ap, c0, c1, c2, T, aq int32
	var be, c3, c4, c5, c6, c7, c8, c9, bf, da, db, v, dc, bg, dd, de int32
	var ar, df, dg, dh, di, dj, dk, dl, as, dm, dn, do, bh, dp, w, dq int32
	var dr, U, x, ds, dt, du, at, dv, V, dw, au, dx, bi, av, aw, bj int32
	var dy, C, dz, dA, W, dB, dC, D, dD, dE, dF, ax, dG, bk, X, E int32
	var dH, dI, Y, dJ, dK, dL, bl, ay, az, aA, dM, dN, Z, bm, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, aB, dW, dX, dY, dZ, d0, d1, d2, d3, bn int32
	var aC, d4, d5, d6, d7, d8, bo, d9, ea, bp, bq, eb, ec, ed, ee, ef int32
	var eg, eh, br, ei, ej, aa, ek, aD, bs, el, em, aE, aF, ab, en, bt int32
	var eo, ep, aG, eq, bu, er, es, bv, ac, et, eu, ev, ew, ex, ey, ez int32
	var bw, eA, eB, eC, aH, eD, aI, eE, eF, bx, eG, eH, eI, eJ, eK, by int32
	var eL, eM, eN, eO, eP, bz, eQ, ad, eR, eS, aJ, eT, eU, eV, eW, eX int32
	var eY, ae, eZ, e0, aK, e1, bA, e2, g, h, i, j, k, l, e3, e4 int32
	var e5, e6, e7, e8, y, e9, fa, fb int32
	_ = eU
	F = 0
	bB = m.G1
	if bB == 2 {
		goto o
	}
	c = l0
	d = l1
	n = l2
	aL = F
	aM = F
	aN = F
p:
	bM = m.G1
	if bM == 2 {
		goto q
	}
	e = F
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	af = aL
	q = aM
	o = aN
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	G = af
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	I = G
	aj = q
x:
	b5 = m.G1
	aS = 0
	if base.B2i32(b5 == aS)|base.B2i32(e == aS) != 0 {
		goto y
	}
	aT = I
z:
	r = aT
	p = aj
b:
	b8 = m.G1
	if b8 != 0 {
		goto A
	}
	J = 0
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	z = p
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	aV = J
F:
	u = aV
	ak = z
g:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	K = ak
H:
	cg = m.G1
	if cg == 0 {
		goto I
	}
	L = K
J:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
L:
	s = L
M:
	cS = m.G1
	if cS != 0 {
		goto N
	}
	B = base.B2i32(d != 2)
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
Q:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	w = B
S:
	dq = m.G1
	if dq == 0 {
		goto T
	}
	U = n
	x = u
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	at = U
W:
	dv = m.G1
	if dv == 0 {
		goto X
	}
	D = at
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	ax = w
aa:
	dG = m.G1
	if dG == 0 {
		ay = ax
		az = D
		aA = x
		goto ab
	}
	bk = ax
	X = D
	E = x
ac:
	dH = m.G1
	if dH == 0 {
		goto ad
	}
	Y = bk
ae:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 6) != 0 {
		goto af
	}
	bl = Y
ag:
	ay = bl
	az = X
	aA = E
ab:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto ah
	}
	Z = base.B2i32(c != 18642900)
ai:
	if Z != 0 {
		goto aj
	}
	bm = 1
ak:
	if bm != 0 {
		goto al
	}
am:
	eX = m.G1
	if eX == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
o:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 24
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = bG
	d = bL
	n = bH
	aL = bI
	aM = bJ
	aN = bK
	goto p
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = l
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 24
	m.StepsLeft = b
	return
q:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	e = bS
	goto r
s:
	bU = m.G0
	aO = bU - 16
	m.G0 = aO
	af = 0
	q = base.B2i32(d == 2)
	o = aO
	goto t
u:
	if q != 0 {
		u = af
		ak = q
		goto g
	}
	G = base.B2i32(d == 0)
	goto v
w:
	if G != 0 {
		r = G
		p = q
		goto b
	}
	aP = d & 3
	if aP != 0 {
		r = aP
		p = q
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(aQ&31 != 12)
	if aQ&31 != 12 {
		r = bX
		p = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bY = base.B2i32(H&-2 != 17886608)
	if H&-2 != 17886608 {
		r = bY
		p = H
		goto b
	}
	aR = d + 20
	if H&1 == 0 {
		goto ap
	}
	f = aR
aq:
	if f != 0 {
		goto ar
	}
	ag = 0
as:
	b1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ag < b1 {
		goto at
	}
	ah = 0
au:
	b3 = base.B2i32(ah != f)
	if ah != f {
		r = f
		p = b3
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ai = *(*int32)(unsafe.Add(a, uint32(b4&16777215<<4)+uint32(_consts[32])))
	if ai != 0 {
		r = f
		p = ai
		goto b
	}
	I = f
	aj = ai
	goto x
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = bZ
	goto aq
ar:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ag = b0 & 16777215
	goto as
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag<<4)+uint32(_consts[23])))
	ah = b2
	goto au
y:
	m.StepsLeft = b - 1
	b6 = Fn1842(m, I)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		g = c
		h = d
		i = n
		j = I
		k = aj
		l = 0
		goto a
	}
	aT = b6
	goto z
A:
	J = r
	goto B
C:
	m.StepsLeft = b - 1
	ca = Fn1847(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cb = m.G1
	if cb == aU {
		g = c
		h = d
		i = n
		j = J
		k = p
		l = aU
		goto a
	}
	z = ca
	goto D
E:
	if z == 0 {
		u = J
		ak = z
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z+68)))
	aV = cd & 16777215
	goto F
G:
	cf = *(*int32)(unsafe.Add(a, _consts[42]))
	K = cf
	goto H
I:
	if K != 0 {
		s = K
		goto M
	}
	L = o + 12
	goto J
K:
	A = 0
	ci = m.G1
	if ci == 2 {
		goto av
	}
	O = L
	aW = A
	aX = A
	aY = A
aw:
	cr = m.G1
	if cr == 2 {
		goto ax
	}
	aZ = A
ay:
	cy = m.G1
	if cy == 0 {
		goto az
	}
	a5 = A
	Q = aW
	a6 = aX
	R = aY
aA:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
	an = a6
aC:
	cF = m.G1
	bd = 0
	if base.B2i32(cF == bd)|base.B2i32(aZ == bd) != 0 {
		goto aD
	}
h:
	cH = m.G1
	if cH == 0 {
		goto aE
	}
i:
	cR = m.G1
	if cR == 1 {
		g = c
		h = d
		i = n
		j = u
		k = L
		l = 2
		goto a
	}
	goto L
av:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	co = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cn
	aW = cq
	aX = co
	aY = cp
	goto aw
aF:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	goto i
ax:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = cx
	goto ay
az:
	cz = m.G0
	al = cz - 16
	m.G0 = al
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
	a1 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a1 != 0 {
		P = a1
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = a2
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	if a4 == a3 {
		P = a3
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	P = cA
j:
	cB = *(*int32)(unsafe.Add(a, uint32(a0+44)))
	a5 = base.B2i32(P != cB)
	Q = al
	a6 = P
	R = a0
	goto aA
aB:
	if a5 == 0 {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a9 != 0 {
		am = a9
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if bc == bb {
		am = bb
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	am = cE
k:
	an = am
	goto aC
aG:
	a7 = R + 48
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cD + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	*(*int32)(unsafe.Add(a, uint32(O))) = a8
	goto h
aD:
	m.StepsLeft = b - 1
	Fn7358(m, an, R, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aF
	}
	goto h
aE:
	m.G0 = Q + 16
	goto i
N:
	B = d
	goto O
P:
	if B != 0 {
		bk = B
		X = n
		E = u
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967295
	goto Q
R:
	ao = 0
	cV = m.G1
	if cV == 2 {
		goto aH
	}
	T = n
	aq = ao
	be = ao
aI:
	c3 = m.G1
	if c3 == 2 {
		goto aJ
	}
	bf = ao
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	v = be
aM:
	dc = m.G1
	bg = 0
	if base.B2i32(dc == bg)|base.B2i32(bf == bg) != 0 {
		goto aN
	}
	ar = aq
aO:
	df = m.G1
	if df == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dp = m.G1
	if dp == 1 {
		g = c
		h = B
		i = n
		j = u
		k = s
		l = 3
		goto a
	}
	w = bh
	goto S
aH:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	T = c0
	aq = c2
	be = c1
	goto aI
aQ:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = T
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	bh = 0
	goto l
aJ:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bf = c9
	goto aK
aL:
	m.StepsLeft = b - 1
	db = Fn8120(m, T)
	a = m.M
	b = m.StepsLeft
	v = db + 1
	goto aM
aN:
	m.StepsLeft = b - 1
	dd = Fn2867(m, v)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aQ
	}
	ar = dd
	goto aO
aP:
	if v == 0 {
		goto m
	}
	if v == 0 {
		goto m
	}
	base.MemoryCopy(m, ar, T, v)
m:
	bh = ar
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	dr = *(*int32)(unsafe.Add(a, _consts[43]))
	U = dr
	x = o + 8
	goto U
V:
	m.StepsLeft = b - 1
	dt = Fn5749(m, U, x, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = w
		i = U
		j = x
		k = s
		l = 4
		goto a
	}
	at = dt
	goto W
X:
	if at != 0 {
		goto aR
	}
aS:
	dC = *(*int32)(unsafe.Add(a, _consts[43]))
	D = dC
	goto Y
aR:
	V = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dw = m.G0
	au = dw - 16
	m.G0 = au
	if V == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, _consts[44]))
	if dx != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn8128(m, V)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = au + 16
	goto aS
aT:
	bi = *(*int32)(unsafe.Add(a, _consts[42]))
	if bi == 0 {
		goto aU
	}
	C = bi
aV:
	if C == 0 {
		W = C
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, _consts[45]))
	if dz != 0 {
		W = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C+328)))
	m.StepsLeft = b - 1
	Fn2813(m, dA, V)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	dB = Fn2724(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, dB, V)
	a = m.M
	b = m.StepsLeft
	goto d
aU:
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	aw = 0
	if av == aw {
		W = aw
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bj == 0 {
		W = aw
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	C = dy
	goto aV
Z:
	m.StepsLeft = b - 1
	dE = Fn5741(m, D, w, 2147483647)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		g = c
		h = w
		i = D
		j = x
		k = s
		l = 5
		goto a
	}
	ax = dE
	goto aa
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	dI = *(*int32)(unsafe.Add(a, _consts[43]))
	Y = dI
	goto ae
af:
	m.StepsLeft = b - 1
	dK = Fn5746(m, Y, X, E)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = c
		h = Y
		i = X
		j = E
		k = s
		l = 6
		goto a
	}
	bl = dK
	goto ag
ah:
	Z = c
	goto ai
aj:
	bm = dM
	goto ak
al:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 7) != 0 {
		goto aW
	}
	ad = ay
aX:
	eR = m.G1
	if eR == 0 {
		goto aY
	}
	aJ = Z
aZ:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 8) != 0 {
		goto a0
	}
a1:
	eW = m.G1
	if eW == 0 {
		goto a2
	}
a3:
	goto am
aW:
	dP = m.G1
	if dP == 2 {
		goto a4
	}
	aB = 0
a5:
	dW = m.G1
	dX = m.G1
	if dX == 2 {
		goto a6
	}
	bn = 0
a7:
	if base.B2i32(dW == 0)|base.B2i32(bn == 0) != 0 {
		goto a8
	}
	aI = aB
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eQ = m.G1
	if eQ == 1 {
		g = Z
		h = ay
		i = az
		j = aA
		k = s
		l = 7
		goto a
	}
	ad = bz
	goto aX
a4:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aB = dV
	goto a5
bb:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + by
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = aB
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + by
	bz = 0
	goto n
a6:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bn = d3
	goto a7
a8:
	aC = 0
	d4 = m.G1
	if d4 == 2 {
		goto bc
	}
	bp = aC
	bq = aC
bd:
	eb = m.G1
	if eb == 2 {
		goto be
	}
	br = aC
bf:
	ei = m.G1
	if ei == 0 {
		goto bg
	}
	aa = bq
bh:
	ek = m.G1
	if ek == 0 {
		goto bi
	}
	aF = bp
	ab = aa
bj:
	en = m.G1
	bt = 0
	if base.B2i32(en == bt)|base.B2i32(br == bt) != 0 {
		goto bk
	}
	aG = aF
bl:
	eq = m.G1
	if eq == 0 {
		goto bm
	}
	bv = ab
bn:
	ac = bv
e:
	et = m.G1
	if et == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eD = m.G1
	if eD == 1 {
		goto bb
	}
	aI = aH
	goto a9
bc:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	ea = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = ea
	bq = d9
	goto bd
bp:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aF
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	aH = 0
	goto f
be:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	br = eh
	goto bf
bg:
	ej = *(*int32)(unsafe.Add(a, _consts[20]))
	aa = ej
	goto bh
bi:
	if aa != 0 {
		ac = aa
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(0 <= aD) {
		aF = aD
		ab = 0
		goto bj
	}
	bs = aD & 16777215
	el = *(*int32)(unsafe.Add(a, _consts[22]))
	if bs < el {
		goto bq
	}
	aE = 0
br:
	*(*int32)(unsafe.Add(a, _consts[20])) = aE
	aH = aE
	goto f
bq:
	em = *(*int32)(unsafe.Add(a, uint32(bs<<4)+uint32(_consts[23])))
	aE = em
	goto br
bk:
	m.StepsLeft = b - 1
	eo = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bp
	}
	aG = eo
	goto bl
bm:
	if aG < 0 {
		ac = ab
		goto e
	}
	bu = aG & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[22]))
	if er <= bu {
		ac = 0
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(bu<<4)+uint32(_consts[23])))
	bv = es
	goto bn
bo:
	aH = ac
	goto f
ba:
	if aI == 0 {
		goto bs
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aI+68)))
	bx = eF & 16777215
bt:
	bz = bx
	goto n
bs:
	bx = 0
	goto bt
aY:
	eS = *(*int32)(unsafe.Add(a, _consts[43]))
	aJ = eS
	goto aZ
a0:
	m.StepsLeft = b - 1
	eU = Fn5746(m, aJ, 16833787, ad)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		g = aJ
		h = ad
		i = az
		j = aA
		k = s
		l = 8
		goto a
	}
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[46])) = ad
	goto a3
an:
	eY = *(*int32)(unsafe.Add(a, _consts[42]))
	if eY == 0 {
		goto bu
	}
bv:
	m.G0 = o + 16
	goto ao
bu:
	ae = *(*int32)(unsafe.Add(a, _consts[44]))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae+184)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	if eZ == e0 {
	}
	aK = ae + 48
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	bA = e1 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bA
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bA
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if e2 == 0 {
		goto bw
	}
bx:
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(ae+44))) = 0
	goto bx
}
func Fn1982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c1, c2, c3, c4, c5, s, c6, c7, c8, c9, da, db, dc, bx, d int32
	var e, h, by, bz, bA, dd, de, df, dg, dh, di, dj, g, dk, dl, bB int32
	var bC, dm, F, i, G, R, dn, do, bD, ay, dp, dq, dr, ds, dt, S int32
	var du, dv, dw, dx, t, T, bE, az, dy, dz, dA, dB, dC, dD, dE, aA int32
	var dF, dG, U, dH, bF, dI, dJ, j, dK, aB, dL, dM, bG, dN, dO, bH int32
	var dP, bI, bJ, bK, dQ, dR, dS, dT, dU, dV, V, dW, dX, dY, aC, dZ int32
	var x, d0, bL, W, d1, y, d2, d3, d4, d5, d6, X, d7, d8, d9, ea int32
	var aD, bM, bN, bO, eb, ec, ed, ee, ef, eg, eh, aE, ei, ej, bP, Y int32
	var aF, ek, bQ, bR, bS, z, A, bT, aG, Z, bU, el, bV, em, aH, bW int32
	var aa, H, aI, aJ, I, J, aK, aL, en, bX, bY, eo, ep, ab, bZ, eq int32
	var aM, er, ac, aN, es, et, b0, eu, b1, b2, b3, ev, ew, ex, ey, ez int32
	var eA, ad, eB, eC, eD, b4, b5, eE, aO, eF, ae, aP, b6, eG, eH, K int32
	var eI, eJ, eK, aQ, eL, af, ag, ah, eM, k, eN, eO, eP, eQ, eR, L int32
	var eS, eT, eU, eV, eW, aR, aS, b7, b8, b9, eX, eY, eZ, e0, e1, e2 int32
	var e3, aT, e4, e5, ca, aU, aV, e6, cb, cc, cd, ce, B, aW, aX, aY int32
	var cf, e7, cg, e8, aZ, ch, ai, a0, a1, N, a2, e9, ci, cj, fa, fb int32
	var aj, fc, ak, fd, ck, fe, cl, ff, cm, cn, fg, fh, fi, fj, fk, fl int32
	var O, fm, fn, fo, co, fp, cp, a3, c, f, fq, fr, al, fs, u, cq int32
	var cr, ft, a4, fu, cs, ct, a5, cu, fv, cv, am, a6, fw, cw, a7, fx int32
	var fy, fz, cx, an, ao, fA, a8, a9, fB, fC, ba, fD, cy, cz, P, fE int32
	var fF, cA, ap, aq, ar, fG, bb, bc, fH, fI, bd, fJ, cB, be, fK, bf int32
	var as, at, bg, fL, fM, au, fN, Q, fO, fP, fQ, fR, fS, C, fT, fU int32
	var fV, fW, fX, fY, v, av, cC, cD, bh, bi, fZ, f0, f1, f2, f3, f4 int32
	var f5, bj, f6, cE, cF, bk, D, f7, cG, f8, f9, l, ga, bl, cH, gb int32
	var cI, bm, bn, bo, gc, cJ, gd, cK, ge, gf, cL, cM, bp, bq, br, bs int32
	var gg, cN, gh, gi, gj, cO, cP, cQ, cR, cS, gk, gl, gm, gn, gp, gq int32
	var E, gr, gs, gt, cT, gu, cU, gv, gw, cV, gx, cW, bt, bu, bv, gy int32
	var gz, aw, gA, gB, gC, cX, cY, cZ, c0, gD, gE, bw, gF, gG, gH, n int32
	var o, p, q, r, gI, gJ, gK, gL, gM, gN, w, gO, gP, gQ int32
	ax = 0
	c1 = m.G1
	if c1 == 2 {
		goto t
	}
	bx = l0
	d = l1
	e = l2
	h = l3
	by = l4
	bz = ax
	bA = ax
u:
	dd = m.G1
	if dd == 2 {
		goto v
	}
	g = ax
w:
	dk = m.G1
	if dk == 0 {
		goto x
	}
	F = bx
	i = by
	G = bz
	R = bA
y:
	dn = m.G1
	if dn == 0 {
		goto z
	}
A:
	do = m.G1
	bD = 0
	if base.B2i32(do == bD)|base.B2i32(g == bD) != 0 {
		goto B
	}
	x = G
C:
	d0 = m.G1
	if d0 == 0 {
		goto D
	}
	W = F
E:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	aO = e
G:
	eF = m.G1
	if eF == 0 {
		a3 = W
		c = aO
		f = x
		goto g
	}
	ae = W
	aP = aO
	b6 = x
H:
	eG = m.G1
	if eG == 0 {
		goto I
	}
	K = b6
J:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aQ = aP
L:
	eL = m.G1
	if eL == 0 {
		a3 = ae
		c = aQ
		f = K
		goto g
	}
	af = ae
	ag = aQ
	ah = K
h:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	cp = ag
N:
	a3 = af
	c = cp
	f = ah
g:
	fq = m.G1
	if fq == 0 {
		goto O
	}
	al = a3
P:
	fs = m.G1
	if fs == 0 {
		goto Q
	}
	an = al
	ao = h
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	a9 = an
T:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	ba = a9
i:
	fD = m.G1
	if fD == 0 {
		goto W
	}
	ap = ba
	aq = c
	ar = ao
X:
	fG = m.G1
	if fG == 0 {
		goto Y
	}
	bc = ap
Z:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	bd = bc
j:
	fJ = m.G1
	if fJ == 0 {
		goto ac
	}
	as = bd
	at = aq
	bg = f
ad:
	fL = m.G1
	if fL == 0 {
		goto ae
	}
	au = as
af:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	cU = au
ah:
	gv = m.G1
	if gv == 0 {
		goto ai
	}
aj:
	cV = cU
ak:
	gx = m.G1
	if gx == 0 {
		goto al
	}
	cW = cV
	bt = at
	bu = ar
	bv = bg
am:
	gy = m.G1
	if gy == 0 {
		goto an
	}
	aw = cW
ao:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 7) != 0 {
		goto ap
	}
aq:
	gC = m.G1
	if gC == 0 {
		goto ar
	}
	cX = aw
	cY = bt
	cZ = bu
	c0 = bv
as:
	gD = m.G1
	if gD == 0 {
		goto at
	}
	bw = cX
au:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(g == 8) != 0 {
		goto av
	}
aw:
	gH = m.G1
	if gH == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 28
	c5 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	da = *(*int32)(unsafe.Add(a, uint32(s)+20))
	db = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bx = c6
	d = dc
	e = c7
	h = c8
	by = c9
	bz = da
	bA = db
	goto u
a:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = r
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = R
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 28
	m.StepsLeft = b
	return 0
v:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	g = dj
	goto w
x:
	dl = m.G0
	bB = dl - 16
	m.G0 = bB
	bC = d + 4
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	F = bC
	i = bB
	G = 2
	R = dm
	goto y
z:
	switch e {
	case 0:
		af = F
		ag = e
		ah = G
		goto h
	case 1:
		ae = F
		aP = e
		b6 = G
		goto H
	default:
	}
	goto A
B:
	ay = 0
	dp = m.G1
	if dp == 2 {
		goto ay
	}
	t = e
	T = h
	bE = ay
	az = ay
az:
	dy = m.G1
	if dy == 2 {
		goto aA
	}
	aA = ay
aB:
	dF = m.G1
	if dF == 0 {
		goto aC
	}
	U = bE
aD:
	dH = m.G1
	bF = 0
	if base.B2i32(dH == bF)|base.B2i32(aA == bF) != 0 {
		goto aE
	}
	j = U
aF:
	dK = m.G1
	if dK != 0 {
		goto aG
	}
	aB = base.B2i32(t <= 0)
aH:
	dL = m.G1
	if dL == 0 {
		goto aI
	}
aJ:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(aA == 1) != 0 {
		goto aK
	}
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
d:
	dP = m.G1
	if dP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = m.G1
	if dZ == 1 {
		n = F
		o = e
		p = h
		q = G
		r = 0
		goto a
	}
	x = aC
	goto C
ay:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	t = du
	T = dx
	bE = dv
	az = dw
	goto az
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bK
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	aC = 0
	goto e
aA:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aA = dE
	goto aB
aC:
	dG = *(*int32)(unsafe.Add(a, _consts[24]))
	U = dG
	goto aD
aE:
	m.StepsLeft = b - 1
	dI = Fn1339(m, U, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bI = U
		bJ = az
		bK = 0
		goto k
	}
	j = dI
	goto aF
aG:
	aB = az
	goto aH
aI:
	if aB != 0 {
		goto d
	}
	if T == 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1343(m, j, 0, t, T, j)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dN = m.G1
	if dN == bG {
		bI = j
		bJ = aB
		bK = bG
		goto k
	}
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if bH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j+12))) = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bH&-4161537 | t<<15
	aC = j
	goto e
aN:
	aC = j
	goto e
D:
	bL = base.B2i32(e < 2)
	if e < 2 {
		af = bL
		ag = e
		ah = x
		goto h
	}
	W = bL
	goto E
F:
	y = 0
	d2 = m.G1
	if d2 == 2 {
		goto aO
	}
	aD = x
	bM = y
	bN = y
	bO = y
aP:
	eb = m.G1
	if eb == 2 {
		goto aQ
	}
	aE = y
aR:
	ei = m.G1
	if ei == 0 {
		goto aS
	}
	z = aD
	A = bM
	bT = y
	aG = bN
	Z = bO
	bU = y
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aK = z
	aL = A
aV:
	en = m.G1
	bX = 0
	if base.B2i32(en == bX)|base.B2i32(aE == bX) != 0 {
		goto aW
	}
aX:
	ep = m.G1
	if ep == 0 {
		goto aY
	}
	ab = aK
	bZ = aL
aZ:
	eq = m.G1
	if eq != 0 {
		goto a0
	}
	aM = Z + 12
a1:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aE == 1) != 0 {
		goto a2
	}
	b0 = ab
a3:
	eu = m.G1
	if eu == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b5 = 1
	eE = m.G1
	if eE == b5 {
		n = W
		o = e
		p = h
		q = x
		r = b5
		goto a
	}
	aO = b4
	goto G
aO:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(X)))
	d8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aD = d7
	bM = d8
	bN = ea
	bO = d9
	goto aP
m:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b3
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b1
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aG
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	b4 = 0
	goto l
aQ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aE = eh
	goto aR
aS:
	ej = m.G0
	bP = 16
	Y = ej - bP
	m.G0 = Y
	aF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aD
	ek = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ek+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = bR & 2147418113
	z = bQ
	A = bS
	bT = base.B2i32(bS == 858980353)
	aG = aF
	Z = Y
	bU = bR
	goto aT
aU:
	if bT != 0 {
		I = z
		J = A
		goto b
	}
	if A == 1145307137 {
		I = z
		J = A
		goto b
	}
	if bU&2 == 0 {
		goto a5
	}
	aa = z
	H = A
a6:
	if H == 858980353 {
		I = aa
		J = H
		goto b
	}
	aI = base.B2i32(H == 1145307137)
	if H == 1145307137 {
		I = aa
		J = aI
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if aJ != 0 {
		ab = aJ
		bZ = aI
		goto aZ
	}
	I = aJ
	J = aI
b:
	aK = I
	aL = J
	goto aV
a5:
	bV = z
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(bV-4)))
	aH = em & -4
	bW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bW&2 == 0 {
		bV = aH
		goto a7
	}
	aa = aH
	H = bW & 2147418113
	goto a6
aW:
	bY = 0
	m.StepsLeft = b - 1
	Fn6888(m, 16831550, 2, bY)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		b1 = aK
		b2 = aL
		b3 = bY
		goto m
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aM = bZ
	goto a1
a2:
	ac = 1
	aN = 0
	m.StepsLeft = b - 1
	es = Fn7049(m, aG, ab, ac, aM, aN, aN, aN, ac)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == ac {
		b1 = ab
		b2 = aM
		b3 = ac
		goto m
	}
	b0 = es
	goto a3
a4:
	m.G0 = Z + 16
	b4 = b0
	goto l
I:
	eH = *(*int32)(unsafe.Add(a, uint32(h)))
	K = eH
	goto J
K:
	m.StepsLeft = b - 1
	eJ = Fn7050(m, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		n = ae
		o = aP
		p = h
		q = K
		r = 2
		goto a
	}
	aQ = eJ
	goto L
M:
	k = 0
	eN = m.G1
	if eN == 2 {
		goto a8
	}
	aR = k
	aS = k
	b7 = k
	b8 = k
	b9 = k
a9:
	eX = m.G1
	if eX == 2 {
		goto ba
	}
	aT = k
bb:
	e4 = m.G1
	if e4 == 0 {
		goto bc
	}
	ce = k
	B = b7
	aW = b8
	aX = k
	aY = b9
	cf = k
bd:
	e7 = m.G1
	if e7 == 0 {
		goto be
	}
	a2 = B
bf:
	e9 = m.G1
	ci = 0
	if base.B2i32(e9 == ci)|base.B2i32(aT == ci) != 0 {
		goto bg
	}
bh:
	fb = m.G1
	if fb == 0 {
		goto bi
	}
	aj = a2
bj:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aT == 1) != 0 {
		goto bk
	}
	cl = aj
bl:
	ff = m.G1
	if ff == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fp = m.G1
	if fp == 1 {
		n = af
		o = ag
		p = h
		q = ah
		r = 3
		goto a
	}
	cp = co
	goto N
a8:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aR = eS
	aS = eT
	b7 = eU
	b8 = eW
	b9 = eV
	goto a9
o:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = cn
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aR
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	co = 0
	goto n
ba:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aT = e3
	goto bb
bc:
	e5 = m.G0
	ca = 16
	aU = e5 - ca
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	e6 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e6+ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = cc & 2147418113
	ce = base.B2i32(cd == 858980353)
	B = cb
	aW = aV
	aX = cd
	aY = aU
	cf = cc
	goto bd
be:
	if ce != 0 {
		N = B
		goto c
	}
	if aX == 1145307137 {
		N = B
		goto c
	}
	if cf&2 == 0 {
		goto bn
	}
	ai = B
	a0 = aX
bo:
	if a0 == 858980353 {
		N = ai
		goto c
	}
	if a0 == 1145307137 {
		N = ai
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if a1 != 0 {
		aj = a1
		goto bj
	}
	N = a1
c:
	a2 = N
	goto bf
bn:
	cg = B
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(cg-4)))
	aZ = e8 & -4
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ch&2 == 0 {
		cg = aZ
		goto bp
	}
	ai = aZ
	a0 = ch & 2147418113
	goto bo
bg:
	cj = 0
	m.StepsLeft = b - 1
	Fn6888(m, 16831550, 2, cj)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cm = a2
		cn = cj
		goto o
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ak = 0
	m.StepsLeft = b - 1
	fd = Fn7049(m, aW, aj, aR, aS, ak, ak, ak, ak)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fe = m.G1
	if fe == ck {
		cm = aj
		cn = ck
		goto o
	}
	cl = fd
	goto bl
bm:
	m.G0 = aY + 16
	co = cl
	goto n
O:
	fr = *(*int32)(unsafe.Add(a, uint32(R+4)))
	al = fr
	goto P
Q:
	if al != 0 {
		cW = al
		bt = c
		bu = h
		bv = f
		goto am
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	cr = cq & 8192
	if cr != 0 {
		goto bq
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a4 = ft
br:
	fu = base.B2i32(a4 != 32)
	if a4 != 32 {
		cX = fu
		cY = c
		cZ = u
		c0 = f
		goto as
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	if cs != 0 {
		goto bs
	}
bt:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	if cr != 0 {
		goto bu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(u+20)))
	cx = fz
bv:
	*(*int32)(unsafe.Add(a, uint32(cx+fy<<3))) = c
	an = base.B2i32(c == 0)
	ao = u
	goto R
bq:
	a4 = int32(uint32(cq)>>15) & 127
	goto br
bs:
	ct = c & 1
	if ct != 0 {
		am = 4
		goto f
	}
	a5 = 0
	if c == a5 {
		am = a5
		goto f
	}
	if c&2 != 0 {
		am = a5
		goto f
	}
	cu = 4
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if fv&31 == cu {
		goto bw
	}
	cv = 0
bx:
	am = cv
f:
	a6 = 0
	if c == a6 {
		a7 = a6
		goto p
	}
	if c&3 != 0 {
		a7 = a6
		goto p
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if fw&31 == 4 {
		goto by
	}
	cw = 0
bz:
	a7 = cw
p:
	fx = cs & (a7 | (am | ct))
	*(*uint8)(unsafe.Add(a, uint32(d+13))) = uint8(fx)
	goto bt
bw:
	cv = cu
	goto bx
by:
	cw = 2
	goto bz
bu:
	cx = u + 12
	goto bv
S:
	if an != 0 {
		ba = an
		goto i
	}
	a8 = c & 3
	if a8 != 0 {
		ba = a8
		goto i
	}
	a9 = a8
	goto T
U:
	m.StepsLeft = b - 1
	Fn2743(m, ao, c)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		n = a9
		o = c
		p = ao
		q = f
		r = 4
		goto a
	}
	goto V
W:
	cy = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+cy))))
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if fE&32 != 0 {
		goto bA
	}
	fF = *(*int32)(unsafe.Add(a, uint32(P+20)))
	cA = fF
bB:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<3+4))) = f
	ap = base.B2i32(f == 0)
	aq = P
	ar = cz
	goto X
bA:
	cA = P + 12
	goto bB
Y:
	if ap != 0 {
		bd = ap
		goto j
	}
	bb = f & 3
	if bb != 0 {
		bd = bb
		goto j
	}
	bc = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2743(m, aq, f)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		n = bc
		o = aq
		p = ar
		q = f
		r = 5
		goto a
	}
	goto ab
ac:
	cB = 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + cB
	be = d + cB
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	bf = fK + 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bf)
	as = base.B2i32(bf&255 != 16)
	at = be
	bg = bf
	goto ad
ae:
	if as != 0 {
		cV = as
		goto ak
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = fM
	goto af
ag:
	Q = 0
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	v = R
	av = au
	cC = Q
	cD = Q
	bh = Q
	bi = Q
bD:
	fZ = m.G1
	if fZ == 2 {
		goto bE
	}
	bj = Q
bF:
	f6 = m.G1
	if f6 == 0 {
		goto bG
	}
	bk = cC
	D = cD
bH:
	f7 = m.G1
	cG = 0
	if base.B2i32(f7 == cG)|base.B2i32(bj == cG) != 0 {
		goto bI
	}
	l = av
bJ:
	ga = m.G1
	if ga == 0 {
		goto bK
	}
	bm = bk
	bn = bh
	bo = bi
bL:
	gc = m.G1
	if gc == 0 {
		goto bM
	}
	bp = l
	bq = bm
	br = bn
	bs = bo
bN:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bj == 1) != 0 {
		goto bO
	}
bP:
	gi = m.G1
	if gi == 0 {
		goto bQ
	}
q:
	gj = m.G1
	if gj == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gu = m.G1
	if gu == 1 {
		n = au
		o = at
		p = ar
		q = bg
		r = 6
		goto a
	}
	cU = cT
	goto ah
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 24
	fS = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	fU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fT
	av = fY
	cC = fU
	cD = fV
	bh = fW
	bi = fX
	goto bD
s:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = cS
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = v
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cR
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 24
	cT = 0
	goto r
bE:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	bj = f5
	goto bF
bG:
	cE = m.G0
	cF = cE - 16
	m.G0 = cF
	bk = cE
	D = cF
	goto bH
bI:
	m.StepsLeft = b - 1
	f8 = Fn4368(m, av, 7, 16780906, 3361)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		cO = av
		cP = bk
		cQ = bh
		cR = bi
		cS = 0
		goto s
	}
	l = f8
	goto bJ
bK:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	cH = bl & 8192
	if cH != 0 {
		goto bS
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cI = gb
bT:
	bm = base.B2i32(cI <= 0)
	bn = bl
	bo = cH
	goto bL
bS:
	cI = int32(uint32(bl)>>15) & 127
	goto bT
bM:
	if bm != 0 {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if cJ&8192 != 0 {
		goto bU
	}
	gd = *(*int32)(unsafe.Add(a, uint32(v+12)))
	cK = gd
bV:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	if bo != 0 {
		goto bW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l+20)))
	gf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cL = ge
	cM = gf
bX:
	bp = base.B2i32(v == l)
	bq = cK
	br = cM
	bs = cL
	goto bN
bU:
	cK = int32(uint32(cJ)>>15) & 127
	goto bV
bW:
	cL = l + 12
	cM = int32(uint32(bn)>>15) & 127
	goto bX
bO:
	m.StepsLeft = b - 1
	Fn1405(m, v, bq, 0, bs, br, bp)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gh = m.G1
	if gh == cN {
		cO = bp
		cP = bq
		cQ = br
		cR = bs
		cS = cN
		goto s
	}
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	goto q
bR:
	m.G0 = D + 16
	cT = v
	goto r
ai:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gw)
	goto aj
al:
	m.G0 = i + 16
	m.StepsLeft = b
	return 2
an:
	gz = *(*int32)(unsafe.Add(a, _consts[47]))
	aw = gz
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16878381, 0)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		n = aw
		o = bt
		p = bu
		q = bv
		r = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gE = *(*int32)(unsafe.Add(a, _consts[47]))
	bw = gE
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, bw, 16878381, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		n = bw
		o = cY
		p = cZ
		q = c0
		r = 8
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bG, bH, bI, bJ, bK, A, bL, bM, bN, bO, bP, d, i, j, a2 int32
	var a3, bQ, bR, bS, bT, bU, bV, bW, n, bX, a4, c, al, bY, B, bZ int32
	var b0, a5, J, b1, a6, b2, C, b3, u, b4, b5, a7, b6, b7, am, K int32
	var b8, a8, b9, ca, an, cb, k, a9, cc, cd, ba, bb, ce, cf, ao, L int32
	var cg, ap, ch, ci, cj, ck, cl, N, cm, cn, co, cp, D, O, aq, ar int32
	var cq, cr, cs, ct, cu, cv, cw, P, cx, bc, cy, cz, v, cA, Q, cB int32
	var bd, be, as, cC, cD, bf, cE, at, cF, au, cG, cH, cI, av, aw, ax int32
	var ay, cJ, cK, cL, cM, cN, cO, R, cP, cQ, cR, az, bg, cS, aA, cT int32
	var e, f, cU, cV, cW, cX, cY, cZ, S, c0, c1, c2, c3, T, aB, aC int32
	var aD, c4, c5, c6, c7, c8, c9, da, db, bh, bi, dc, dd, bj, de, df int32
	var dg, dh, di, dj, dk, U, dl, dm, dn, bk, do, V, dp, dq, W, dr int32
	var ds, dt, bl, x, E, du, bm, bn, X, y, dv, aE, dw, dx, bo, aF int32
	var Y, z, dy, bp, dz, F, dA, p, bq, dB, l, dC, br, dD, dE, aG int32
	var Z, aH, dF, dG, dH, aI, dI, bs, bt, dJ, o, dK, bu, bv, dL, dM int32
	var aJ, aa, aK, dN, aL, dO, dP, dQ, dR, dS, ab, dT, dU, dV, dW, G int32
	var ac, aM, aN, dX, dY, dZ, d0, d1, d2, d3, ad, d4, bw, d5, d6, w int32
	var d7, ae, d8, bx, by, aO, d9, ea, bz, eb, aP, ec, aQ, ed, ee, ef int32
	var aR, aS, aT, aU, eg, eh, ei, ej, ek, el, af, em, en, eo, aV, ep int32
	var aW, eq, h, g, er, H, es, et, eu, ev, ew, ex, ag, ey, ez, eA int32
	var eB, ah, aX, aY, aZ, eC, eD, eE, eF, eG, eH, eI, eJ, bA, bB, eK int32
	var eL, bC, eM, eN, eO, eP, eQ, eR, eS, ai, eT, eU, eV, bD, eW, a0 int32
	var eX, eY, aj, eZ, e0, e1, bE, a1, e2, bF, e3, q, r, s, t, e4 int32
	var e5, e6, e7, e8, e9, I, fa, fb, fc int32
	ak = 0
	bG = m.G1
	if bG == 2 {
		goto q
	}
	d = l0
	i = l1
	j = l2
	a2 = ak
	a3 = ak
r:
	bQ = m.G1
	if bQ == 2 {
		goto s
	}
	n = ak
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	c = a2
	al = a3
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	B = al
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	J = B
z:
	b1 = m.G1
	if b1 == 0 {
		goto A
	}
	C = J
B:
	b3 = m.G1
	if b3 == 0 {
		goto C
	}
	K = C
D:
	b8 = m.G1
	a8 = 0
	if base.B2i32(b8 == a8)|base.B2i32(n == a8) != 0 {
		goto E
	}
	an = c
F:
	cb = m.G1
	if cb == 0 {
		x = an
		E = K
		goto d
	}
	k = an
	a9 = K
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
	L = a9
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	aA = k
K:
	cT = m.G1
	if cT == 0 {
		x = aA
		E = L
		goto d
	}
	e = aA
	f = L
a:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
	V = e
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	W = f
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	bl = V
Q:
	x = bl
	E = W
d:
	du = m.G1
	if du == 0 {
		goto R
	}
	bn = x
S:
	X = bn
	y = E
k:
	dv = m.G1
	if dv == 0 {
		goto T
	}
	Y = d
	z = X
U:
	dy = m.G1
	if dy == 0 {
		goto V
	}
	F = Y
W:
	dA = m.G1
	if dA == 0 {
		goto X
	}
	Z = F
	aH = z
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
	aI = Z
aa:
	dI = m.G1
	if dI == 0 {
		a1 = aI
		goto l
	}
	bs = aI
	bt = aH
ab:
	dJ = m.G1
	if dJ == 0 {
		goto ac
	}
	aa = bs
	aK = bt
ad:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(n == 5) != 0 {
		goto ae
	}
	aW = aa
af:
	eq = m.G1
	if eq == 0 {
		a1 = aW
		goto l
	}
	h = aW
	g = aK
b:
	er = m.G1
	if er != 0 {
		goto ag
	}
	H = j + 4
ah:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(n == 6) != 0 {
		goto ai
	}
	a0 = g
aj:
	eX = m.G1
	if eX == 0 {
		goto ak
	}
	aj = H
al:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(n == 7) != 0 {
		goto am
	}
	bE = aj
an:
	a1 = bE
l:
	e2 = m.G1
	bF = 0
	if base.B2i32(e2 == bF)&base.B2i32(a1 <= bF) != 0 {
		goto e
	}
m:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
e:
	m.StepsLeft = b
	return
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(A)))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bL
	i = bP
	j = bM
	a2 = bN
	a3 = bO
	goto r
c:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = t
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = s
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 20
	m.StepsLeft = b
	return
s:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	n = bW
	goto t
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	c = a4
	al = base.B2i32(a4 != 10)
	goto v
w:
	if al != 0 {
		B = base.B2i32(d&c&1 == 0)
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	goto m
y:
	if B != 0 {
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if b0&1 != 0 {
		goto n
	}
	if c < d {
		X = c
		y = B
		goto k
	}
	if d < c {
		goto ap
	}
	a5 = 0
aq:
	x = a5
	E = B
	goto d
n:
	J = base.B2i32(d == 0)
	goto z
ap:
	a5 = -1
	goto aq
A:
	if J != 0 {
		e = c
		f = J
		goto a
	}
	a6 = d & 3
	if a6 != 0 {
		e = c
		f = a6
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = b2&31 - 4
	goto B
C:
	switch C {
	case 0:
		k = c
		a9 = C
		goto G
	case 1:
	default:
		e = c
		f = C
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if u != b4 {
		e = c
		f = u
		goto a
	}
	if c == 0 {
		e = c
		f = u
		goto a
	}
	if c&3 != 0 {
		e = c
		f = u
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&31 != 5 {
		e = c
		f = u
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b6 = base.B2i32(a7 != u)
	if a7 != u {
		e = c
		f = b6
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	am = b7 & 4
	if am != 0 {
		e = c
		f = am
		goto a
	}
	K = am
	goto D
E:
	m.StepsLeft = b - 1
	b9 = Fn5914(m, d, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = d
		r = c
		s = K
		t = 0
		goto c
	}
	an = b9
	goto F
H:
	cd = base.B2i32(k == 0)
	if k == 0 {
		e = k
		f = cd
		goto a
	}
	ba = k & 3
	if ba != 0 {
		e = k
		f = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = base.B2i32(bb&31 != 4)
	if bb&31 != 4 {
		e = k
		f = ce
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	ao = cf & 2
	if ao != 0 {
		e = k
		f = ao
		goto a
	}
	L = ao
	goto I
J:
	ap = 0
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	D = d
	O = k
	aq = ap
	ar = ap
as:
	cq = m.G1
	if cq == 2 {
		goto at
	}
	P = ap
au:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(P == bc) != 0 {
		goto av
	}
	v = aq
aw:
	cA = m.G1
	if cA != 0 {
		goto ax
	}
	Q = base.B2i32(v == 2)
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	as = D
aA:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(P == 1) != 0 {
		goto aB
	}
	at = as
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	au = at
aE:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(P == 2) != 0 {
		goto aF
	}
aG:
	cI = m.G1
	if cI == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = 1
	cS = m.G1
	if cS == bg {
		q = d
		r = k
		s = L
		t = bg
		goto c
	}
	aA = az
	goto K
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	cn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	co = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(N)+4))
	D = cm
	O = cp
	aq = cn
	ar = co
	goto as
g:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ay
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(R))) = av
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	az = 0
	goto f
at:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	P = cw
	goto au
av:
	m.StepsLeft = b - 1
	cy = Fn4174(m, D, O)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		av = D
		aw = aq
		ax = ar
		ay = 0
		goto g
	}
	v = cy
	goto aw
ax:
	Q = ar
	goto ay
az:
	if Q != 0 {
		au = D
		goto aE
	}
	bd = 0
	be = base.B2i32(v&1 == bd)
	if be != bd {
		as = be
		goto aA
	}
	az = v >> 1
	goto f
aB:
	m.StepsLeft = b - 1
	cD = Fn4175(m, v)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cE = m.G1
	if cE == bf {
		av = as
		aw = v
		ax = Q
		ay = bf
		goto g
	}
	at = cD
	goto aC
aD:
	az = at
	goto f
aF:
	m.StepsLeft = b - 1
	Fn1754(m, au, O, 16835541)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		av = au
		aw = v
		ax = Q
		ay = 2
		goto g
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cV = m.G1
	if cV == 2 {
		goto aI
	}
	T = d
	aB = 135
	aC = 1
	aD = j
aJ:
	c4 = m.G1
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	bh = 0
aL:
	if base.B2i32(c4 == 0)|base.B2i32(bh == 0) != 0 {
		goto aM
	}
	bj = T
aN:
	de = m.G1
	if de == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	do = m.G1
	if do == 1 {
		q = d
		r = e
		s = f
		t = 2
		goto c
	}
	V = bk
	goto M
aI:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = c0
	aB = c1
	aC = c2
	aD = c3
	goto aJ
aP:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aD
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bk = 0
	goto o
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bh = db
	goto aL
aM:
	bi = 1
	m.StepsLeft = b - 1
	dc = Fn6923(m, T, aB, aC, aD, bi)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bi {
		goto aP
	}
	bj = dc
	goto aN
aO:
	bk = bj
	goto o
N:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	W = dq
	goto O
P:
	m.StepsLeft = b - 1
	ds = Fn1540(m, V, d, W)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		q = d
		r = V
		s = W
		t = 3
		goto c
	}
	bl = ds
	goto Q
R:
	bm = base.B2i32(0 <= x)
	if 0 <= x {
		X = bm
		y = E
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	bn = bm
	goto S
T:
	if i&1 == 0 {
		aF = X
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dw = base.B2i32(aE&1 == 0)
	if aE&1 == 0 {
		aF = dw
		goto h
	}
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bo = dx & 1
	if bo != 0 {
		aF = bo
		goto h
	}
	if aE < i {
		goto m
	}
	goto e
h:
	Y = base.B2i32(i == 0)
	z = aF
	goto U
V:
	if Y != 0 {
		h = Y
		g = z
		goto b
	}
	bp = i & 3
	if bp != 0 {
		h = bp
		g = z
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	F = dz&31 - 4
	goto W
X:
	switch F {
	case 0:
		bs = F
		bt = z
		goto ab
	case 1:
	default:
		h = F
		g = z
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	dB = base.B2i32(p != bq)
	if p != bq {
		h = dB
		g = p
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if l == 0 {
		h = l
		g = p
		goto b
	}
	if l&3 != 0 {
		h = l
		g = p
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	if dC&31 != 5 {
		h = l
		g = p
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+4)))
	dD = base.B2i32(p != br)
	if p != br {
		h = l
		g = dD
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aG = dE & 4
	if aG != 0 {
		h = l
		g = aG
		goto b
	}
	Z = l
	aH = aG
	goto Y
Z:
	m.StepsLeft = b - 1
	dG = Fn5914(m, i, Z)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		q = Z
		r = aH
		s = y
		t = 4
		goto c
	}
	aI = dG
	goto aa
ac:
	o = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dK = base.B2i32(o == 0)
	if o == 0 {
		h = o
		g = dK
		goto b
	}
	bu = o & 3
	if bu != 0 {
		h = o
		g = bu
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	dL = base.B2i32(bv&31 != 4)
	if bv&31 != 4 {
		h = o
		g = dL
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	aJ = dM & 2
	if aJ != 0 {
		h = o
		g = aJ
		goto b
	}
	aa = o
	aK = aJ
	goto ad
ae:
	aL = 0
	dO = m.G1
	if dO == 2 {
		goto aQ
	}
	G = i
	ac = aa
	aM = aL
	aN = aL
aR:
	dX = m.G1
	if dX == 2 {
		goto aS
	}
	ad = aL
aT:
	d4 = m.G1
	bw = 0
	if base.B2i32(d4 == bw)|base.B2i32(ad == bw) != 0 {
		goto aU
	}
	w = aM
aV:
	d7 = m.G1
	if d7 != 0 {
		goto aW
	}
	ae = base.B2i32(w == 2)
aX:
	d8 = m.G1
	if d8 == 0 {
		goto aY
	}
	aO = G
aZ:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ad == 1) != 0 {
		goto a0
	}
	aP = aO
a1:
	ec = m.G1
	if ec == 0 {
		goto a2
	}
	aQ = aP
a3:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(ad == 2) != 0 {
		goto a4
	}
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ep = m.G1
	if ep == 1 {
		q = aa
		r = aK
		s = y
		t = 5
		goto c
	}
	aW = aV
	goto af
aQ:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	dU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	G = dT
	ac = dW
	aM = dU
	aN = dV
	goto aR
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aR
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aT
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	aV = 0
	goto i
aS:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ad = d3
	goto aT
aU:
	m.StepsLeft = b - 1
	d5 = Fn4174(m, G, ac)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aR = G
		aS = aM
		aT = aN
		aU = 0
		goto j
	}
	w = d5
	goto aV
aW:
	ae = aN
	goto aX
aY:
	if ae != 0 {
		aQ = G
		goto a3
	}
	bx = 0
	by = base.B2i32(w&1 == bx)
	if by != bx {
		aO = by
		goto aZ
	}
	aV = w >> 1
	goto i
a0:
	m.StepsLeft = b - 1
	ea = Fn4175(m, w)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eb = m.G1
	if eb == bz {
		aR = aO
		aS = w
		aT = ae
		aU = bz
		goto j
	}
	aP = ea
	goto a1
a2:
	aV = aP
	goto i
a4:
	m.StepsLeft = b - 1
	Fn1754(m, aQ, ac, 16835541)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aR = aQ
		aS = w
		aT = ae
		aU = 2
		goto j
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	H = h
	goto ah
ai:
	et = m.G1
	if et == 2 {
		goto a7
	}
	ah = i
	aX = 135
	aY = 1
	aZ = H
a8:
	eC = m.G1
	eD = m.G1
	if eD == 2 {
		goto a9
	}
	bA = 0
ba:
	if base.B2i32(eC == 0)|base.B2i32(bA == 0) != 0 {
		goto bb
	}
	bC = ah
bc:
	eM = m.G1
	if eM == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eW = m.G1
	if eW == 1 {
		q = H
		r = g
		s = y
		t = 6
		goto c
	}
	a0 = bD
	goto aj
a7:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(ag)))
	ez = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ey
	aX = ez
	aY = eA
	aZ = eB
	goto a8
be:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = 0
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bD = 0
	goto p
a9:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bA = eJ
	goto ba
bb:
	bB = 1
	m.StepsLeft = b - 1
	eK = Fn6923(m, ah, aX, aY, aZ, bB)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == bB {
		goto be
	}
	bC = eK
	goto bc
bd:
	bD = bC
	goto p
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = eY
	goto al
am:
	m.StepsLeft = b - 1
	e0 = Fn1540(m, a0, i, aj)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		q = aj
		r = a0
		s = y
		t = 7
		goto c
	}
	bE = e0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = i
	goto e
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dd, de, df, dg, dh, y, di, dj, dk, dl, dm, dn, do, dp, bQ int32
	var h, l, z, i, bR, bS, bT, dq, dr, ds, dt, du, dv, dw, n, dx int32
	var dy, bU, bV, aN, dz, aO, bW, aP, bX, dA, ab, dB, aQ, dC, dD, bY int32
	var dE, aR, dF, bZ, dG, b0, b1, O, P, A, G, dH, dI, b2, aS, dJ int32
	var dK, dL, dM, dN, ac, dO, dP, dQ, dR, E, ad, b3, aT, dS, dT, dU int32
	var dV, dW, dX, dY, aU, dZ, d0, ae, d1, b4, d2, d3, o, d4, aV, d5 int32
	var d6, b5, d7, d8, b6, d9, b7, b8, b9, ea, eb, ec, ed, ee, ef, af int32
	var eg, eh, ei, aW, ej, H, ek, ca, ag, el, I, em, en, eo, ep, eq int32
	var ah, er, es, et, eu, aX, cb, cc, cd, ev, ew, ex, ey, ez, eA, eB int32
	var aY, eC, eD, ce, ai, aZ, eE, cf, cg, ch, J, K, ci, a0, aj, cj int32
	var eF, ck, eG, a1, cl, ak, Q, a2, a3, R, S, a4, a5, eH, cm, cn int32
	var eI, eJ, al, co, eK, a6, eL, am, a7, eM, eN, cp, eO, cq, cr, cs int32
	var eP, eQ, eR, eS, eT, eU, an, eV, eW, eX, ct, cu, eY, a8, eZ, ao int32
	var a9, cv, e0, e1, T, e2, e3, e4, ba, e5, ap, aq, ar, e6, p, e7 int32
	var e8, e9, fa, fb, U, fc, fd, fe, ff, fg, bb, bc, cw, cx, cy, fh int32
	var fi, fj, fk, fl, fm, fn, bd, fo, fp, cz, be, bf, fq, cA, cB, cC int32
	var cD, L, bg, bh, bi, cE, fr, cF, fs, bj, cG, as, bk, bl, V, bm int32
	var ft, cH, cI, fu, fv, at, fw, au, fx, cJ, fy, cK, fz, cL, cM, fA int32
	var fB, fC, fD, fE, fF, W, fG, fH, fI, cN, fJ, cO, bn, c, k, fK int32
	var cP, cQ, bo, d, av, fL, fM, bp, q, fN, fO, fP, fQ, cR, aw, fR int32
	var cS, fS, X, fT, B, cT, fU, fV, cU, cV, fW, Y, fX, fY, bq, ax int32
	var ay, fZ, f0, f1, br, f2, cW, j, C, f3, f4, cX, cY, f5, f6, bs int32
	var az, f7, bt, f8, f9, ga, gb, gc, aA, gd, ge, gf, gg, Z, aB, bu int32
	var bv, gh, gi, gj, gk, gl, gm, gn, aC, gp, cZ, gq, gr, F, gs, aD int32
	var gt, c0, c1, bw, gu, gv, c2, gw, bx, gx, by, gy, gz, gA, bz, bA int32
	var bB, bC, gB, gC, gD, gE, gF, gG, aE, gH, gI, gJ, bD, gK, bE, gL int32
	var g, f, e, gM, aF, gN, gO, gP, gQ, gR, gS, aG, gT, gU, gV, gW int32
	var aH, bF, bG, bH, gX, gY, gZ, g0, g1, g2, g3, g4, c3, c4, g5, g6 int32
	var c5, g7, g8, g9, ha, hb, hc, hd, aI, he, hf, hg, c6, hh, aJ, hi int32
	var hj, aK, hk, hl, hm, c7, aL, N, aM, hn, bI, c8, c9, bJ, bK, bL int32
	var ho, da, db, dc, bM, bN, bO, bP, hp, hq, hr, r, s, t, u, v int32
	var w, x, hs, ht, hu, hv, hw, hx, D, hy, hz, hA int32
	aa = 0
	dd = m.G1
	if dd == 2 {
		goto w
	}
	bQ = l0
	h = l1
	l = l2
	z = l3
	i = l4
	bR = aa
	bS = aa
	bT = aa
x:
	dq = m.G1
	if dq == 2 {
		goto y
	}
	n = aa
z:
	dx = m.G1
	if dx == 0 {
		goto A
	}
	O = bQ
	P = bR
	A = bS
	G = bT
B:
	dH = m.G1
	if dH == 0 {
		goto C
	}
D:
	dI = m.G1
	b2 = 0
	if base.B2i32(dI == b2)|base.B2i32(n == b2) != 0 {
		goto E
	}
	H = P
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	ag = O
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 1) != 0 {
		goto I
	}
	a8 = h
J:
	eZ = m.G1
	if eZ == 0 {
		bn = ag
		c = a8
		k = H
		goto k
	}
	ao = ag
	a9 = a8
	cv = H
K:
	e0 = m.G1
	if e0 == 0 {
		goto L
	}
	T = cv
M:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	ba = a9
O:
	e5 = m.G1
	if e5 == 0 {
		bn = ao
		c = ba
		k = T
		goto k
	}
	ap = ao
	aq = ba
	ar = T
l:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
	cO = aq
Q:
	bn = ap
	c = cO
	k = ar
k:
	fK = m.G1
	if fK == 0 {
		goto R
	}
	bo = bn
	d = l
	av = z
S:
	fL = m.G1
	if fL == 0 {
		goto T
	}
	bp = bo
	q = av
U:
	fN = m.G1
	if fN == 0 {
		goto V
	}
	aw = bp
W:
	fR = m.G1
	if fR == 0 {
		goto X
	}
	X = aw
Y:
	fT = m.G1
	if fT == 0 {
		goto Z
	}
	ax = X
	ay = i
aa:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(n == 4) != 0 {
		goto ab
	}
	br = c
ac:
	f2 = m.G1
	if f2 == 0 {
		aL = ax
		N = br
		aM = ay
		goto e
	}
	cW = ax
	j = br
	C = ay
ad:
	f3 = m.G1
	if f3 == 0 {
		goto ae
	}
	az = cW
af:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	bE = j
ah:
	gL = m.G1
	if gL == 0 {
		aL = az
		N = bE
		aM = C
		goto e
	}
	g = az
	f = bE
	e = C
a:
	gM = m.G1
	if gM != 0 {
		goto ai
	}
	aF = A + 12
aj:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	aJ = aF
al:
	hi = m.G1
	if hi == 0 {
		goto am
	}
	aK = f
an:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(n == 7) != 0 {
		goto ao
	}
	c7 = aK
ap:
	aL = aJ
	N = c7
	aM = e
e:
	hn = m.G1
	if hn == 0 {
		goto aq
	}
	bJ = aL
	bK = N
	bL = aM
m:
	ho = m.G1
	if ho == 0 {
		goto ar
	}
	da = bJ
	db = q
	dc = bL
as:
	bM = da
	bN = bK
	bO = db
	bP = dc
at:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(n == 8) != 0 {
		goto au
	}
n:
	hr = m.G1
	if hr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 32
	dh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	dj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(y)+24))
	do = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bQ = di
	h = dp
	l = dj
	z = dk
	i = dl
	bR = dm
	bS = dn
	bT = do
	goto x
b:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = x
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = G
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 32
	m.StepsLeft = b
	return 0
y:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	n = dw
	goto z
A:
	dy = m.G0
	bU = dy - 16
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if bV&2048 != 0 {
		goto aw
	}
	aN = 0
	dz = m.G0
	aO = dz - 16
	m.G0 = aO
	bW = *(*int32)(unsafe.Add(a, _consts[42]))
	if bW == aN {
		goto ax
	}
	ab = bW
ay:
	if ab != 0 {
		goto az
	}
aA:
	aQ = ab
o:
	m.StepsLeft = b - 1
	dC = Fn2724(m, aQ)
	a = m.M
	b = m.StepsLeft
	bY = dC
aB:
	m.StepsLeft = b - 1
	Fn2818(m, bY, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + 16
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = dE
aC:
	dF = base.B2i32(aR&8192 == 0)
	if aR&8192 == 0 {
		goto aD
	}
	b0 = dF
	b1 = h + 12
aE:
	O = b0
	P = 2
	A = bU
	G = b1
	goto B
aw:
	aR = bV
	goto aC
aF:
	dD = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	bY = dD
	goto aB
ax:
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	if aP == 0 {
		aQ = aN
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if bX == 0 {
		aQ = aN
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	ab = dA
	goto ay
az:
	dB = *(*int32)(unsafe.Add(a, _consts[45]))
	if dB == 0 {
		goto aF
	}
	goto aA
aD:
	bZ = h + 20
	dG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ
	b1 = dG
	goto aE
C:
	switch l {
	case 0:
		ap = O
		aq = h
		ar = P
		goto l
	case 1:
		ao = O
		a9 = h
		cv = P
		goto K
	default:
	}
	goto D
E:
	aS = 0
	dJ = m.G1
	if dJ == 2 {
		goto aG
	}
	E = l
	ad = z
	b3 = aS
	aT = aS
aH:
	dS = m.G1
	if dS == 2 {
		goto aI
	}
	aU = aS
aJ:
	dZ = m.G1
	if dZ == 0 {
		goto aK
	}
	ae = b3
aL:
	d1 = m.G1
	b4 = 0
	if base.B2i32(d1 == b4)|base.B2i32(aU == b4) != 0 {
		goto aM
	}
	o = ae
aN:
	d4 = m.G1
	if d4 != 0 {
		goto aO
	}
	aV = base.B2i32(E <= 0)
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
aR:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aU == 1) != 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
f:
	d9 = m.G1
	if d9 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ej = m.G1
	if ej == 1 {
		r = O
		s = h
		t = l
		u = z
		v = i
		w = P
		x = 0
		goto b
	}
	H = aW
	goto F
aG:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	E = dO
	ad = dR
	b3 = dP
	aT = dQ
	goto aH
p:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = b9
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	aW = 0
	goto g
aI:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aU = dY
	goto aJ
aK:
	d0 = *(*int32)(unsafe.Add(a, _consts[24]))
	ae = d0
	goto aL
aM:
	m.StepsLeft = b - 1
	d2 = Fn1339(m, ae, E)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		b7 = ae
		b8 = aT
		b9 = 0
		goto p
	}
	o = d2
	goto aN
aO:
	aV = aT
	goto aP
aQ:
	if aV != 0 {
		goto f
	}
	if ad == 0 {
		goto f
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn1343(m, o, 0, E, ad, o)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	d7 = m.G1
	if d7 == b5 {
		b7 = o
		b8 = aV
		b9 = b5
		goto p
	}
	goto aT
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b6&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b6&-4161537 | E<<15
	aW = o
	goto g
aV:
	aW = o
	goto g
G:
	ca = base.B2i32(l < 2)
	if l < 2 {
		ap = ca
		aq = h
		ar = H
		goto l
	}
	ag = ca
	goto H
I:
	I = 0
	em = m.G1
	if em == 2 {
		goto aW
	}
	aX = H
	cb = I
	cc = I
	cd = I
aX:
	ev = m.G1
	if ev == 2 {
		goto aY
	}
	aY = I
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	J = aX
	K = cb
	ci = I
	a0 = cc
	aj = cd
	cj = I
a1:
	eF = m.G1
	if eF == 0 {
		goto a2
	}
	a4 = J
	a5 = K
a3:
	eH = m.G1
	cm = 0
	if base.B2i32(eH == cm)|base.B2i32(aY == cm) != 0 {
		goto a4
	}
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	al = a4
	co = a5
a7:
	eK = m.G1
	if eK != 0 {
		goto a8
	}
	a6 = aj + 12
a9:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(aY == 1) != 0 {
		goto ba
	}
	cp = al
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cu = 1
	eY = m.G1
	if eY == cu {
		r = ag
		s = h
		t = l
		u = z
		v = i
		w = H
		x = cu
		goto b
	}
	a8 = ct
	goto J
aW:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aX = er
	cb = es
	cc = eu
	cd = et
	goto aX
r:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = cs
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 16
	ct = 0
	goto q
aY:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aY = eB
	goto aZ
a0:
	eD = m.G0
	ce = 16
	ai = eD - ce
	m.G0 = ai
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aX
	eE = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(eE+ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = cg & 2147418113
	J = cf
	K = ch
	ci = base.B2i32(ch == 858980353)
	a0 = aZ
	aj = ai
	cj = cg
	goto a1
a2:
	if ci != 0 {
		R = J
		S = K
		goto c
	}
	if K == 1145307137 {
		R = J
		S = K
		goto c
	}
	if cj&2 == 0 {
		goto bd
	}
	ak = J
	Q = K
be:
	if Q == 858980353 {
		R = ak
		S = Q
		goto c
	}
	a2 = base.B2i32(Q == 1145307137)
	if Q == 1145307137 {
		R = ak
		S = a2
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	if a3 != 0 {
		al = a3
		co = a2
		goto a7
	}
	R = a3
	S = a2
c:
	a4 = R
	a5 = S
	goto a3
bd:
	ck = J
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	a1 = eG & -4
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if cl&2 == 0 {
		ck = a1
		goto bf
	}
	ak = a1
	Q = cl & 2147418113
	goto be
a4:
	cn = 0
	m.StepsLeft = b - 1
	Fn6888(m, 16831550, 2, cn)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cq = a4
		cr = a5
		cs = cn
		goto r
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	a6 = co
	goto a9
ba:
	am = 1
	a7 = 0
	m.StepsLeft = b - 1
	eM = Fn7049(m, a0, al, am, a6, a7, a7, a7, am)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == am {
		cq = al
		cr = a6
		cs = am
		goto r
	}
	cp = eM
	goto bb
bc:
	m.G0 = aj + 16
	ct = cp
	goto q
L:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)))
	T = e1
	goto M
N:
	m.StepsLeft = b - 1
	e3 = Fn7050(m, T)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = ao
		s = a9
		t = l
		u = z
		v = i
		w = T
		x = 2
		goto b
	}
	ba = e3
	goto O
P:
	p = 0
	e7 = m.G1
	if e7 == 2 {
		goto bg
	}
	bb = p
	bc = p
	cw = p
	cx = p
	cy = p
bh:
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	bd = p
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	cD = p
	L = cw
	bg = cx
	bh = p
	bi = cy
	cE = p
bl:
	fr = m.G1
	if fr == 0 {
		goto bm
	}
	bm = L
bn:
	ft = m.G1
	cH = 0
	if base.B2i32(ft == cH)|base.B2i32(bd == cH) != 0 {
		goto bo
	}
bp:
	fv = m.G1
	if fv == 0 {
		goto bq
	}
	at = bm
br:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(bd == 1) != 0 {
		goto bs
	}
	cK = at
bt:
	fz = m.G1
	if fz == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	fJ = m.G1
	if fJ == 1 {
		r = ap
		s = aq
		t = l
		u = z
		v = i
		w = ar
		x = 3
		goto b
	}
	cO = cN
	goto Q
bg:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(U)))
	fd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bb = fc
	bc = fd
	cw = fe
	cx = fg
	cy = ff
	goto bh
t:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cM
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bg
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	cN = 0
	goto s
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bd = fn
	goto bj
bk:
	fp = m.G0
	cz = 16
	be = fp - cz
	m.G0 = be
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = bf
	fq = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(fq+cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = cB & 2147418113
	cD = base.B2i32(cC == 858980353)
	L = cA
	bg = bf
	bh = cC
	bi = be
	cE = cB
	goto bl
bm:
	if cD != 0 {
		V = L
		goto d
	}
	if bh == 1145307137 {
		V = L
		goto d
	}
	if cE&2 == 0 {
		goto bv
	}
	as = L
	bk = bh
bw:
	if bk == 858980353 {
		V = as
		goto d
	}
	if bk == 1145307137 {
		V = as
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(as-4)))
	if bl != 0 {
		at = bl
		goto br
	}
	V = bl
d:
	bm = V
	goto bn
bv:
	cF = L
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cF-4)))
	bj = fs & -4
	cG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cG&2 == 0 {
		cF = bj
		goto bx
	}
	as = bj
	bk = cG & 2147418113
	goto bw
bo:
	cI = 0
	m.StepsLeft = b - 1
	Fn6888(m, 16831550, 2, cI)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		cL = bm
		cM = cI
		goto t
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	au = 0
	m.StepsLeft = b - 1
	fx = Fn7049(m, bg, at, bb, bc, au, au, au, au)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	fy = m.G1
	if fy == cJ {
		cL = at
		cM = cJ
		goto t
	}
	cK = fx
	goto bt
bu:
	m.G0 = bi + 16
	cN = cK
	goto s
R:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	cP = G + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bo = base.B2i32(cQ != 10)
	d = cQ
	av = cP
	goto S
T:
	if bo != 0 {
		*(*int32)(unsafe.Add(a, uint32(av))) = 10
		fM = *(*int32)(unsafe.Add(a, uint32(G+20)))
		bp = base.B2i32(d&1 == 0)
		q = fM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G+20))) = k
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	goto n
V:
	if bp != 0 {
		goto h
	}
	if c&1 == 0 {
		goto h
	}
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if fO&1 != 0 {
		goto h
	}
	fP = base.B2i32(c < d)
	if c < d {
		bJ = fP
		bK = c
		bL = i
		goto m
	}
	fQ = base.B2i32(d < c)
	if d < c {
		goto by
	}
	cR = 0
bz:
	aL = fQ
	N = cR
	aM = i
	goto e
h:
	aw = base.B2i32(d == 0)
	goto W
by:
	cR = -1
	goto bz
X:
	if aw != 0 {
		g = aw
		f = c
		e = i
		goto a
	}
	cS = d & 3
	if cS != 0 {
		g = cS
		f = c
		e = i
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	X = fS&31 - 4
	goto Y
Z:
	switch X {
	case 0:
		cW = X
		j = c
		C = i
		goto ad
	case 1:
	default:
		g = X
		f = c
		e = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cT = *(*int32)(unsafe.Add(a, _consts[38]))
	fU = base.B2i32(B != cT)
	if B != cT {
		g = B
		f = c
		e = fU
		goto a
	}
	fV = base.B2i32(c == 0)
	if c == 0 {
		g = B
		f = c
		e = fV
		goto a
	}
	cU = c & 3
	if cU != 0 {
		g = B
		f = c
		e = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = base.B2i32(cV&31 != 5)
	if cV&31 != 5 {
		g = B
		f = c
		e = fW
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fX = base.B2i32(Y != B)
	if Y != B {
		g = fX
		f = c
		e = Y
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bq = fY & 4
	if bq != 0 {
		g = bq
		f = c
		e = Y
		goto a
	}
	ax = bq
	ay = Y
	goto aa
ab:
	m.StepsLeft = b - 1
	f0 = Fn5914(m, d, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		r = ax
		s = c
		t = d
		u = q
		v = ay
		w = k
		x = 4
		goto b
	}
	br = f0
	goto ac
ae:
	f4 = base.B2i32(j == 0)
	if j == 0 {
		g = f4
		f = j
		e = C
		goto a
	}
	cX = j & 3
	if cX != 0 {
		g = cX
		f = j
		e = C
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	f5 = base.B2i32(cY&31 != 4)
	if cY&31 != 4 {
		g = f5
		f = j
		e = C
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	bs = f6 & 2
	if bs != 0 {
		g = bs
		f = j
		e = C
		goto a
	}
	az = bs
	goto af
ag:
	bt = 0
	f8 = m.G1
	if f8 == 2 {
		goto bA
	}
	Z = d
	aB = j
	bu = bt
	bv = bt
bB:
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	aC = bt
bD:
	gp = m.G1
	cZ = 0
	if base.B2i32(gp == cZ)|base.B2i32(aC == cZ) != 0 {
		goto bE
	}
	F = bu
bF:
	gs = m.G1
	if gs != 0 {
		goto bG
	}
	aD = base.B2i32(F == 2)
bH:
	gt = m.G1
	if gt == 0 {
		goto bI
	}
	bw = Z
bJ:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aC == 1) != 0 {
		goto bK
	}
	bx = bw
bL:
	gx = m.G1
	if gx == 0 {
		goto bM
	}
	by = bx
bN:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(aC == 2) != 0 {
		goto bO
	}
bP:
	gA = m.G1
	if gA == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gK = m.G1
	if gK == 1 {
		r = az
		s = j
		t = d
		u = q
		v = C
		w = k
		x = 5
		goto b
	}
	bE = bD
	goto ah
bA:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 16
	gc = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(aA)))
	ge = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Z = gd
	aB = gg
	bu = ge
	bv = gf
	goto bB
j:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bC
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bB
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 16
	bD = 0
	goto i
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aC = gn
	goto bD
bE:
	m.StepsLeft = b - 1
	gq = Fn4174(m, Z, aB)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		bz = Z
		bA = bu
		bB = bv
		bC = 0
		goto j
	}
	F = gq
	goto bF
bG:
	aD = bv
	goto bH
bI:
	if aD != 0 {
		by = Z
		goto bN
	}
	c0 = 0
	c1 = base.B2i32(F&1 == c0)
	if c1 != c0 {
		bw = c1
		goto bJ
	}
	bD = F >> 1
	goto i
bK:
	m.StepsLeft = b - 1
	gv = Fn4175(m, F)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	gw = m.G1
	if gw == c2 {
		bz = bw
		bA = F
		bB = aD
		bC = c2
		goto j
	}
	bx = gv
	goto bL
bM:
	bD = bx
	goto i
bO:
	m.StepsLeft = b - 1
	Fn1754(m, by, aB, 16835541)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bz = by
		bA = F
		bB = aD
		bC = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aF = g
	goto aj
ak:
	gO = m.G1
	if gO == 2 {
		goto bR
	}
	aH = d
	bF = 135
	bG = 1
	bH = aF
bS:
	gX = m.G1
	gY = m.G1
	if gY == 2 {
		goto bT
	}
	c3 = 0
bU:
	if base.B2i32(gX == 0)|base.B2i32(c3 == 0) != 0 {
		goto bV
	}
	c5 = aH
bW:
	g7 = m.G1
	if g7 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hh = m.G1
	if hh == 1 {
		r = aF
		s = f
		t = d
		u = q
		v = e
		w = k
		x = 6
		goto b
	}
	aJ = c6
	goto al
bR:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aG)))
	gU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gT
	bF = gU
	bG = gV
	bH = gW
	goto bS
bY:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = 0
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bH
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 16
	c6 = 0
	goto u
bT:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	c3 = g4
	goto bU
bV:
	c4 = 1
	m.StepsLeft = b - 1
	g5 = Fn6923(m, aH, bF, bG, bH, c4)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == c4 {
		goto bY
	}
	c5 = g5
	goto bW
bX:
	c6 = c5
	goto u
am:
	hj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aK = hj
	goto an
ao:
	m.StepsLeft = b - 1
	hl = Fn1540(m, aJ, d, aK)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		r = aJ
		s = aK
		t = d
		u = q
		v = e
		w = k
		x = 7
		goto b
	}
	c7 = hl
	goto ap
aq:
	if N == 0 {
		c8 = d
		c9 = q
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N < 0 {
		c8 = bI
		c9 = k
		goto v
	}
	bJ = bI
	bK = bI
	bL = k
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = d
	bM = c8
	bN = d
	bO = q
	bP = c9
	goto at
ar:
	da = d
	db = k
	dc = q
	goto as
au:
	m.StepsLeft = b - 1
	Fn2027(m, bN, bM, bO, bP, G)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		r = bM
		s = bN
		t = d
		u = bO
		v = bP
		w = k
		x = 8
		goto b
	}
	goto n
av:
	m.G0 = A + 16
	m.StepsLeft = b
	return 2
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ds, dt, du, dv, dw, c, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, aE, k, J, ah, K, bP, bQ, bR int32
	var aF, bS, bT, bU, bV, bW, bX, bY, bZ, dO, dP, dQ, dR, dS, dT, dU int32
	var h, dV, dW, b0, g, aG, dX, b1, dY, f, dZ, aH, b2, d0, b3, b4 int32
	var aI, aJ, b5, b6, b7, b8, aK, d1, b9, ca, cb, aL, aM, aN, cc, cd int32
	var ce, y, cf, L, aO, ai, aP, aQ, aR, aS, cg, N, O, P, Q, d2 int32
	var aj, d3, z, d4, ch, ak, d5, d6, d7, d8, d9, R, ea, eb, ec, ed int32
	var ee, aT, al, ci, aU, cj, ef, eg, eh, ei, ej, ek, el, aV, em, ck int32
	var aW, aX, aY, en, cl, eo, ep, D, eq, cm, er, es, cn, aZ, et, co int32
	var eu, ev, cp, cq, cr, ew, ex, ey, ez, eA, eB, S, eC, eD, eE, cs int32
	var eF, E, eG, ct, eH, T, eI, eJ, eK, eL, eM, U, eN, eO, eP, eQ int32
	var eR, l, a0, cu, a1, a2, eS, eT, eU, eV, eW, eX, eY, am, eZ, e0 int32
	var a3, A, e1, cv, e2, e3, an, e4, cw, a4, ao, e5, e6, cx, e7, cy int32
	var e8, e9, fa, cz, fb, ap, aq, V, fc, a5, fd, fe, a6, ff, a7, a8 int32
	var cA, fg, fh, a9, ba, fi, cB, fj, fk, fl, bb, bc, bd, be, bf, fm int32
	var fn, fo, fp, fq, fr, W, fs, ft, fu, cC, fv, fw, fx, fy, fz, cD int32
	var cE, fA, fB, cF, cG, cH, i, fC, cI, cJ, fD, cK, fE, cL, cM, n int32
	var ar, o, F, fF, cN, cO, cP, bg, fG, cQ, fH, fI, fJ, fK, fL, bh int32
	var fM, fN, fO, as, bi, cR, fP, fQ, fR, fS, fT, fU, fV, cS, fW, fX int32
	var bj, fY, cT, cU, fZ, f0, cV, f1, f2, f3, f4, f5, f6, f7, bk, f8 int32
	var f9, ga, cW, gb, j, gc, p, gd, at, ge, cX, gf, gg, gh, gi, gj int32
	var au, gk, gl, gm, gn, bl, bm, X, cY, gp, gq, gr, gs, gt, gu, gv int32
	var cZ, gw, gx, bn, bo, gy, c0, gz, gA, c1, gB, gC, gD, gE, gF, gG int32
	var gH, av, gI, gJ, gK, c2, gL, c3, G, gM, gN, c4, gO, gP, gQ, gR int32
	var gS, aw, gT, gU, gV, gW, bp, bq, Y, c5, gX, gY, gZ, g0, g1, g2 int32
	var g3, c6, g4, g5, br, bs, g6, c7, g7, g8, c8, g9, ha, hb, hc, hd int32
	var he, hf, ax, hg, hh, hi, c9, hj, Z, hk, da, hl, aa, hm, hn, ho int32
	var hp, hq, ab, hr, hs, ht, hu, hv, q, bt, db, bu, bv, hw, hx, hy int32
	var hz, hA, hB, hC, ay, hD, hE, bw, B, hF, dc, hG, hH, az, hI, dd int32
	var bx, aA, hJ, hK, de, hL, df, hM, hN, hO, dg, hP, aB, aC, ac, hQ int32
	var by, hR, hS, bz, hT, bA, bB, dh, hU, hV, bC, bD, hW, di, hX, hY int32
	var hZ, bE, bF, bG, bH, bI, h0, h1, h2, h3, h4, h5, ad, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ae, af, ag, ie, bJ, ig, ih, r, s, t, u int32
	var v, w, ii, ij, ik, il, im, in, d, io, ip, iq int32
	var x, dj, dk, H, bK, bL, dl, dm, dn, bM, bN, I, do, dp, aD float64
	var C, dq, dr, bO int64
	_, _, _ = fj, hX, ic
	e = 0
	ds = m.G1
	if ds == 2 {
		goto r
	}
	aE = l0
	k = l1
	J = l2
	ah = l3
	K = l4
	bP = e
	bQ = e
	bR = e
	aF = e
	bS = e
	bT = e
	bU = e
	bV = e
	bW = e
	bX = e
	bY = e
	bZ = e
s:
	dO = m.G1
	if dO == 2 {
		goto t
	}
	h = e
u:
	dV = m.G1
	if dV == 0 {
		goto v
	}
	g = bR
	aG = bS
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	cc = aE
	cd = K
	ce = bP
	y = bQ
	cf = aF
	L = aG
	aO = bT
	ai = bV
	aP = bW
	aQ = bX
	aR = bY
	aS = bZ
y:
	cg = cc
	N = cd
	O = ce
	P = cf
	Q = bU
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 != 0 {
		goto A
	}
	aj = base.B2i32(N != aP)
B:
	d3 = m.G1
	if d3 == 0 {
		goto C
	}
	z = aj
D:
	d4 = m.G1
	ch = 0
	if base.B2i32(d4 == ch)|base.B2i32(h == ch) != 0 {
		goto E
	}
	E = N
F:
	eG = m.G1
	ct = 0
	if ai&base.B2i32(eG == ct) == ct {
		goto G
	}
H:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	cD = z
J:
	cE = cD
K:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	cF = cE
	cG = E
M:
	cH = cF
	i = cG
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	n = cH
	ar = O
	o = P
	F = Q
P:
	fF = m.G1
	if fF == 0 {
		goto Q
	}
	bg = ar
R:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 3) != 0 {
		goto S
	}
	j = bg
T:
	gc = m.G1
	if gc != 0 {
		goto U
	}
	p = base.B2i32(ah == 0)
V:
	gd = m.G1
	if gd == 0 {
		goto W
	}
	at = o
X:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	c3 = at
Z:
	G = c3
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
ac:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	Z = n
ae:
	hk = m.G1
	da = 0
	if ai&base.B2i32(hk == da) == da {
		goto af
	}
ag:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
ai:
	ae = j
	af = G
	ag = p
b:
	ie = m.G1
	if ie == 0 {
		goto aj
	}
c:
	ih = m.G1
	if ih == 0 {
		goto ak
	}
al:
	m.StepsLeft = b
	return
r:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 68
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
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = dx
	k = dN
	J = dy
	ah = dz
	K = dA
	bP = dB
	bQ = dC
	bR = dD
	aF = dE
	bS = dF
	bT = dG
	bU = dH
	bV = dI
	bW = dJ
	bX = dK
	bY = dL
	bZ = dM
	goto s
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = w
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 68
	m.StepsLeft = b
	return
t:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	h = dU
	goto u
v:
	dW = m.G0
	b0 = dW - 48
	m.G0 = b0
	g = b0
	aG = base.B2i32(k == 2)
	goto w
x:
	if aG != 0 {
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b1&8192 != 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k+12)))
	f = dY
an:
	dZ = base.B2i32(f < 2)
	if dZ == 0 {
		goto ao
	}
	b7 = aF
	b8 = -2147483648
ap:
	if f < 2 {
		goto c
	}
	aK = K + 1
	d1 = *(*int32)(unsafe.Add(a, _consts[49]))
	b9 = base.B2i32(d1 == aE) & base.B2i32(18 < f)
	if b9 != 0 {
		goto aq
	}
	ca = -1
ar:
	cb = base.B2i32(K+2 < f) & base.B2i32(0 <= K)
	if cb != 0 {
		goto as
	}
	aL = ca
at:
	if b9 != 0 {
		goto au
	}
	aM = 0
av:
	if cb != 0 {
		goto aw
	}
	aN = aM
ax:
	cc = aM
	cd = 1
	ce = aK
	y = f
	cf = b7
	L = aL + aN
	aO = b8
	ai = base.B2i32(J != 2)
	aP = aL
	aQ = aN
	aR = k + 12
	aS = k + 20
	goto y
am:
	f = int32(uint32(b1)>>15) & 127
	goto an
ao:
	aH = f - 1
	b2 = 1000000000
	d0 = base.I32_div_u_s(aH, b2)
	if uint32(b2) < uint32(f) {
		goto ay
	}
	b3 = aH
az:
	x = base.F64_convert_i32_u(b3)
	C = base.I64_reinterpret_f64(x)
	if C <= 4503599627370495 {
		goto aA
	}
	if 9218868437227405311 < uint64(C) {
		dp = x
		goto j
	}
	b4 = -1023
	dq = int64(uint64(C) >> 32)
	if dq != 1072693248 {
		goto aB
	}
	if base.I32_wrap_i64(C) != 0 {
		bO = C
		aI = b4
		aJ = 1072693248
		goto d
	}
	aD = float64(0)
e:
	if uint32(f) < 1000000000 {
		goto aC
	}
	b6 = 10
aD:
	b7 = aH
	b8 = base.I32_trunc_sat_f64_s(aD) + b6
	goto ap
ay:
	b3 = d0
	goto az
j:
	aD = dp
	goto e
d:
	b5 = aJ + 614242
	dj = base.F64_convert_i32_s(int32(uint32(b5)>>20) + aI)
	dk = base.F64_mul(dj, float64(0.30102999566361177))
	H = base.F64_add(base.F64_reinterpret_i64(bO&4294967295|base.I64_extend_i32_u(b5&1048575+1072079006)<<32), float64(-1))
	bK = base.F64_mul(H, base.F64_mul(H, float64(0.5)))
	bL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(H, bK)) & -4294967296)
	dl = float64(0.4342944818781689)
	dm = base.F64_mul(bL, dl)
	dn = base.F64_add(dk, dm)
	bM = base.F64_div(H, base.F64_add(H, float64(2)))
	bN = base.F64_mul(bM, bM)
	I = base.F64_mul(bN, bN)
	do = base.F64_add(base.F64_mul(bM, base.F64_add(bK, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(bN, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, base.F64_add(base.F64_mul(I, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(H, bL), bK))
	dp = base.F64_add(dn, base.F64_add(base.F64_add(dm, base.F64_sub(dk, dn)), base.F64_add(base.F64_mul(do, dl), base.F64_add(base.F64_mul(dj, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(do, bL), float64(2.5082946711645275e-11))))))
	goto j
aE:
	dr = base.I64_reinterpret_f64(base.F64_mul(x, float64(1.8014398509481984e+16)))
	bO = dr
	aI = -1077
	aJ = base.I32_wrap_i64(int64(uint64(dr) >> 32))
	goto d
aA:
	if base.F64_eq(x, float64(0)) != 0 {
		goto aF
	}
	if 0 <= C {
		goto aE
	}
	aD = base.F64_div(base.F64_sub(x, x), float64(0))
	goto e
aF:
	aD = base.F64_div(float64(-1), base.F64_mul(x, x))
	goto e
aB:
	bO = C
	aI = b4
	aJ = base.I32_wrap_i64(dq)
	goto d
aC:
	b6 = 1
	goto aD
aq:
	ca = 9
	goto ar
as:
	aL = aK
	goto at
au:
	aM = f - 13
	goto av
aw:
	aN = f - aK
	goto ax
A:
	aj = cg
	goto B
C:
	if aj != 0 {
		cH = aj
		i = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aQ
	z = g + 32
	goto D
E:
	ak = 0
	d5 = m.G1
	if d5 == 2 {
		goto aG
	}
	aT = 16970654
	al = z
	ci = ak
	aU = ak
	cj = ak
aH:
	ef = m.G1
	if ef == 2 {
		goto aI
	}
	aV = ak
aJ:
	em = m.G1
	if em == 0 {
		goto aK
	}
	aX = ci
	aY = cj
aL:
	en = m.G1
	cl = 0
	if base.B2i32(en == cl)|base.B2i32(aV == cl) != 0 {
		goto aM
	}
	D = aX
aN:
	eq = m.G1
	if eq == 0 {
		goto aO
	}
	aZ = aU
aP:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aV == 1) != 0 {
		goto aQ
	}
aR:
	ev = m.G1
	if ev == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eF = m.G1
	if eF == 1 {
		r = z
		s = N
		t = O
		u = P
		v = Q
		w = 0
		goto a
	}
	E = cs
	goto F
aG:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	eb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aT = ea
	al = ee
	ci = eb
	aU = ec
	cj = ed
	goto aH
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = cr
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aY
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 20
	cs = 0
	goto k
aI:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aV = el
	goto aJ
aK:
	ck = m.G0
	aW = ck - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = al
	aX = ck
	aY = aW
	goto aL
aM:
	m.StepsLeft = b - 1
	eo = Fn5832(m, 120)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		cp = aX
		cq = aU
		cr = 0
		goto l
	}
	D = eo
	goto aN
aO:
	cm = D + 16
	er = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if er&32 != 0 {
		goto aT
	}
	cn = cm
aU:
	aZ = cn
	goto aP
aT:
	es = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = es
	goto aU
aQ:
	m.StepsLeft = b - 1
	Fn5719(m, D, aZ, aT, al)
	a = m.M
	b = m.StepsLeft
	co = 1
	eu = m.G1
	if eu == co {
		cp = D
		cq = aZ
		cr = co
		goto l
	}
	goto aR
aS:
	m.G0 = aY + 16
	cs = D
	goto k
G:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 1) != 0 {
		goto aV
	}
aW:
	fw = m.G1
	if fw == 0 {
		cE = z
		goto K
	}
	goto H
aV:
	T = 0
	eI = m.G1
	if eI == 2 {
		goto aX
	}
	l = E
	a0 = T
	cu = T
	a1 = T
	a2 = T
aY:
	eS = m.G1
	if eS == 2 {
		goto aZ
	}
	am = T
a0:
	eZ = m.G1
	if eZ == 0 {
		goto a1
	}
	A = cu
a2:
	e1 = m.G1
	cv = 0
	if base.B2i32(e1 == cv)|base.B2i32(am == cv) != 0 {
		goto a3
	}
	an = a0
a4:
	e4 = m.G1
	if e4 == 0 {
		goto a5
	}
	a4 = a1
	ao = a2
a6:
	e5 = m.G1
	if e5 == 0 {
		goto a7
	}
	ap = l
	aq = an
	V = a4
a8:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(am == 1) != 0 {
		goto a9
	}
	a6 = ap
ba:
	ff = m.G1
	if ff == 0 {
		goto bb
	}
	a7 = a6
	a8 = aq
	cA = V
bc:
	fg = m.G1
	if fg == 0 {
		goto bd
	}
	a9 = a7
	ba = cA
be:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(am == 2) != 0 {
		goto bf
	}
f:
	fl = m.G1
	if fl == 0 {
		goto bg
	}
m:
	cC = 1
	fv = m.G1
	if fv == cC {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = cC
		goto a
	}
	goto aW
aX:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	eO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	l = eN
	a0 = eR
	cu = eO
	a1 = eP
	a2 = eQ
	goto aY
g:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = be
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	goto m
aZ:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	am = eY
	goto a0
a1:
	e0 = m.G0
	a3 = e0 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = l
	A = a3
	goto a2
a3:
	m.StepsLeft = b - 1
	e2 = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bb = l
		bc = a0
		bd = a1
		be = a2
		bf = 0
		goto g
	}
	an = e2
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
	a4 = cw
	ao = base.B2i32(an == cw)
	goto a6
a7:
	if ao == 0 {
		goto bh
	}
bi:
	cy = l + 16
	e8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if e9&32 != 0 {
		goto bj
	}
	cz = cy
bk:
	fb = *(*int32)(unsafe.Add(a, _consts[51]))
	ap = fb
	aq = cz
	V = e8
	goto a8
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	e7 = base.B2i32(0 <= cx)
	if 0 <= cx {
		a7 = l
		a8 = an
		cA = e7
		goto bc
	}
	goto bi
bj:
	fa = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fa
	goto bk
a9:
	a5 = 1
	m.StepsLeft = b - 1
	fd = Fn8092(m, aq, a5, V, ap)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == a5 {
		bb = ap
		bc = aq
		bd = V
		be = ao
		bf = a5
		goto g
	}
	a6 = fd
	goto ba
bb:
	if uint32(V) <= uint32(a6) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + 8
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a7
	fh = *(*int32)(unsafe.Add(a, _consts[52]))
	a9 = fh
	ba = A + 12
	goto be
bf:
	cB = 1
	m.StepsLeft = b - 1
	fj = Fn6986(m, a8, a9, cB, ba)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == cB {
		bb = a9
		bc = a8
		bd = ba
		be = ao
		bf = 2
		goto g
	}
	goto f
bg:
	m.G0 = A + 16
	goto m
I:
	m.StepsLeft = b - 1
	fy = Fn5910(m, J, E)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		r = z
		s = E
		t = O
		u = P
		v = Q
		w = 2
		goto a
	}
	cD = fy
	goto J
L:
	fB = base.B2i32(y <= L)
	if y <= L {
		goto c
	}
	cF = fB
	cG = L
	goto M
O:
	cI = y - i
	if ah != 0 {
		goto bl
	}
	cJ = i
bm:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	cK = fD & 32
	if cK != 0 {
		goto bn
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aS)))
	cL = fE
bo:
	cM = *(*int32)(unsafe.Add(a, uint32(cL+cJ<<2)))
	n = cM
	ar = base.B2i32(cM == 0)
	o = cI
	F = cK
	goto P
bl:
	cJ = cI
	goto bm
bn:
	cL = aR
	goto bo
Q:
	if ar != 0 {
		ae = ar
		af = o
		ag = F
		goto b
	}
	cN = n & 3
	if cN != 0 {
		ae = cN
		af = o
		ag = F
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	cP = base.B2i32(cO&31 != 5)
	if cO&31 != 5 {
		ae = cP
		af = o
		ag = F
		goto b
	}
	bg = cP
	goto R
S:
	cQ = 0
	fH = m.G1
	if fH == 2 {
		goto bp
	}
	as = 16974671
	bi = 1
	cR = cQ
bq:
	fP = m.G1
	if fP == 2 {
		goto br
	}
	cS = cQ
bs:
	fW = m.G1
	if fW == 0 {
		goto bt
	}
	bj = cR
bu:
	fY = m.G1
	cT = 0
	if base.B2i32(fY == cT)|base.B2i32(cS == cT) != 0 {
		goto bv
	}
	cV = as
bw:
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		r = n
		s = i
		t = bg
		u = o
		v = F
		w = 3
		goto a
	}
	j = cW
	goto T
bp:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	fN = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	as = fM
	bi = fN
	cR = fO
	goto bq
by:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cU
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bj
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cW = 0
	goto n
br:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cS = fV
	goto bs
bt:
	fX = *(*int32)(unsafe.Add(a, _consts[38]))
	bj = fX
	goto bu
bv:
	cU = 0
	m.StepsLeft = b - 1
	fZ = Fn5826(m, bj, as, bi, cU)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto by
	}
	cV = fZ
	goto bw
bx:
	cW = cV
	goto n
U:
	p = F
	goto V
W:
	if p != 0 {
		G = o
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aO
	at = g + 16
	goto X
Y:
	cX = 0
	gf = m.G1
	if gf == 2 {
		goto bz
	}
	bl = j
	bm = 16954807
	X = at
	cY = cX
bA:
	gp = m.G1
	if gp == 2 {
		goto bB
	}
	cZ = cX
bC:
	gw = m.G1
	if gw == 0 {
		goto bD
	}
	bo = cY
bE:
	gy = m.G1
	c0 = 0
	if base.B2i32(gy == c0)|base.B2i32(cZ == c0) != 0 {
		goto bF
	}
	c1 = X
bG:
	gB = m.G1
	if gB == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gL = m.G1
	if gL == 1 {
		r = n
		s = i
		t = j
		u = at
		v = p
		w = 4
		goto a
	}
	c3 = c2
	goto Z
bz:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 16
	gj = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(au)))
	gl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bl = gk
	bm = gl
	X = gm
	cY = gn
	goto bA
bI:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	c2 = 0
	goto o
bB:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	cZ = gv
	goto bC
bD:
	gx = m.G0
	bn = gx - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = X
	bo = bn
	goto bE
bF:
	m.StepsLeft = b - 1
	gz = Fn5714(m, bl, bm, X)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto bI
	}
	c1 = gz
	goto bG
bH:
	m.G0 = bo + 16
	c2 = c1
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	goto ac
ad:
	c4 = 0
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	bp = j
	bq = 16974214
	Y = g
	c5 = c4
bK:
	gX = m.G1
	if gX == 2 {
		goto bL
	}
	c6 = c4
bM:
	g4 = m.G1
	if g4 == 0 {
		goto bN
	}
	bs = c5
bO:
	g6 = m.G1
	c7 = 0
	if base.B2i32(g6 == c7)|base.B2i32(c6 == c7) != 0 {
		goto bP
	}
	c8 = Y
bQ:
	g9 = m.G1
	if g9 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hj = m.G1
	if hj == 1 {
		r = n
		s = i
		t = j
		u = G
		v = p
		w = 5
		goto a
	}
	Z = c9
	goto ae
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 16
	gS = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)))
	gU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bp = gT
	bq = gU
	Y = gV
	c5 = gW
	goto bK
bS:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bs
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 16
	c9 = 0
	goto p
bL:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	c6 = g3
	goto bM
bN:
	g5 = m.G0
	br = g5 - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = Y
	bs = br
	goto bO
bP:
	m.StepsLeft = b - 1
	g7 = Fn5714(m, bp, bq, Y)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bS
	}
	c8 = g7
	goto bQ
bR:
	m.G0 = bs + 16
	c9 = c8
	goto p
af:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 6) != 0 {
		goto bT
	}
bU:
	ia = m.G1
	if ia == 0 {
		ae = j
		af = G
		ag = p
		goto b
	}
	goto ag
bT:
	aa = 0
	hm = m.G1
	if hm == 2 {
		goto bV
	}
	q = Z
	bt = aa
	db = aa
	bu = aa
	bv = aa
bW:
	hw = m.G1
	if hw == 2 {
		goto bX
	}
	ay = aa
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	B = db
b0:
	hF = m.G1
	dc = 0
	if base.B2i32(hF == dc)|base.B2i32(ay == dc) != 0 {
		goto b1
	}
	az = bt
b2:
	hI = m.G1
	if hI == 0 {
		goto b3
	}
	bx = bu
	aA = bv
b4:
	hJ = m.G1
	if hJ == 0 {
		goto b5
	}
	aB = q
	aC = az
	ac = bx
b6:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(ay == 1) != 0 {
		goto b7
	}
	bz = aB
b8:
	hT = m.G1
	if hT == 0 {
		goto b9
	}
	bA = bz
	bB = aC
	dh = ac
ca:
	hU = m.G1
	if hU == 0 {
		goto cb
	}
	bC = bA
	bD = dh
cc:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(ay == 2) != 0 {
		goto cd
	}
h:
	hZ = m.G1
	if hZ == 0 {
		goto ce
	}
q:
	h9 = m.G1
	if h9 == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 6
		goto a
	}
	goto bU
bV:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 20
	hq = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(ab)))
	hs = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	q = hr
	bt = hv
	db = hs
	bu = ht
	bv = hu
	goto bW
i:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bI
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bH
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 20
	goto q
bX:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ay = hC
	goto bY
bZ:
	hE = m.G0
	bw = hE - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = q
	B = bw
	goto b0
b1:
	m.StepsLeft = b - 1
	hG = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		bE = q
		bF = bt
		bG = bu
		bH = bv
		bI = 0
		goto i
	}
	az = hG
	goto b2
b3:
	dd = *(*int32)(unsafe.Add(a, _consts[50]))
	bx = dd
	aA = base.B2i32(az == dd)
	goto b4
b5:
	if aA == 0 {
		goto cf
	}
cg:
	df = q + 16
	hM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if hN&32 != 0 {
		goto ch
	}
	dg = df
ci:
	hP = *(*int32)(unsafe.Add(a, _consts[51]))
	aB = hP
	aC = dg
	ac = hM
	goto b6
cf:
	hK = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	de = *(*int32)(unsafe.Add(a, uint32(hK+8)))
	hL = base.B2i32(0 <= de)
	if 0 <= de {
		bA = q
		bB = az
		dh = hL
		goto ca
	}
	goto cg
ch:
	hO = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = hO
	goto ci
b7:
	by = 1
	m.StepsLeft = b - 1
	hR = Fn8092(m, aC, by, ac, aB)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == by {
		bE = aB
		bF = aC
		bG = ac
		bH = aA
		bI = by
		goto i
	}
	bz = hR
	goto b8
b9:
	if uint32(ac) <= uint32(bz) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 8
	goto h
cb:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bA
	hV = *(*int32)(unsafe.Add(a, _consts[52]))
	bC = hV
	bD = B + 12
	goto cc
cd:
	di = 1
	m.StepsLeft = b - 1
	hX = Fn6986(m, bB, bC, di, bD)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == di {
		bE = bC
		bF = bB
		bG = bD
		bH = aA
		bI = 2
		goto i
	}
	goto h
ce:
	m.G0 = B + 16
	goto q
ah:
	m.StepsLeft = b - 1
	ic = Fn5910(m, J, Z)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		r = Z
		s = i
		t = j
		u = G
		v = p
		w = 7
		goto a
	}
	goto ai
aj:
	bJ = i + 1
	ig = base.B2i32(bJ < y)
	if bJ < y {
		cg = ig
		N = bJ
		O = ae
		P = af
		Q = ag
		goto z
	}
	goto c
ak:
	m.G0 = g + 48
	goto al
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cK, cL, cM, cN, cO, n, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var g, s, ar, as, bp, bq, H, A, w, cY, cZ, c0, c1, c2, c3, c4 int32
	var f, c5, c6, x, br, bs, c7, at, c, c8, bt, I, c9, da, db, dc int32
	var dd, J, de, df, dg, dh, e, bu, au, B, di, dj, dk, dl, dm, dn int32
	var do, K, dp, L, dq, dr, bv, N, O, ds, bw, dt, du, o, dv, P int32
	var dw, dx, bx, Q, R, dy, dz, by, dA, bz, dB, dC, bA, bB, bC, bD int32
	var bE, dD, bF, bG, bH, bI, dE, dF, av, dG, dH, dI, aw, ax, ay, az int32
	var aA, dJ, dK, dL, dM, dN, dO, S, dP, dQ, dR, bJ, dS, T, dT, dU int32
	var U, dV, dW, dX, dY, dZ, aB, d0, d1, d2, bK, aC, aD, d3, V, d4 int32
	var d5, d6, d7, d8, d9, ea, aE, eb, bL, ec, ed, aF, ee, bM, aG, aH int32
	var ef, eg, eh, ei, ej, W, ek, el, bN, em, bO, bP, en, bQ, bR, bS int32
	var bT, eo, ep, eq, er, es, et, aI, eu, ev, ew, bU, bV, ex, aJ, ey int32
	var aK, ez, aL, C, eA, eB, eC, D, eD, eE, bW, eF, X, Y, eG, eH int32
	var eI, bX, eJ, aM, eK, Z, bY, eL, bZ, aN, b0, eM, b1, b2, eN, b3 int32
	var aO, aa, aP, t, u, eO, eP, eQ, r, eR, eS, eT, eU, eV, eW, eX int32
	var b4, eY, eZ, d, b5, e0, e1, aQ, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var b6, fa, b7, fb, aR, fc, b8, fd, fe, ff, fg, fh, fi, fj, b9, fk int32
	var fl, fm, ca, fn, aS, fo, ab, fp, fq, ac, fr, E, fs, ft, fu, fv int32
	var fw, ad, fx, fy, fz, fA, ae, cb, cc, cd, fB, fC, fD, fE, fF, fG int32
	var fH, ce, fI, fJ, cf, cg, ch, ci, fK, cj, ck, cl, fL, fM, fN, aT int32
	var cm, aU, aV, aW, cn, co, aX, fO, cp, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, af, fX, fY, fZ, cq, f0, aY, f1, cr, f2, cs, ct, cu, aZ, a0 int32
	var f3, f4, f5, a1, f6, cv, a2, f7, f8, ag, f9, ga, ah, gb, a3, gc int32
	var gd, ge, gf, gg, ai, gh, gi, gj, gk, y, aj, cw, cx, gl, gm, gn int32
	var gp, gq, gr, gs, ak, gt, gu, a4, gv, F, z, al, gw, cy, gx, cz int32
	var a5, gy, gz, a6, gA, cA, gB, am, gC, an, gD, gE, cB, p, gF, a7 int32
	var a8, gG, gH, cC, cD, gI, a9, ba, gJ, gK, gL, cE, bb, gM, bc, bd int32
	var be, bf, gN, gO, gP, gQ, gR, gS, ao, gT, gU, gV, cF, gW, bg, gX int32
	var cG, gY, gZ, bh, g0, g1, g2, g3, g4, g5, bi, bj, bk, bl, g6, g7 int32
	var g8, g9, ha, ap, hb, bm, hc, cH, bn, bo, cI, hd, G, he, hf, aq int32
	var hg, cJ, hh, hi, hj, hk, h, i, j, k, l, hl, hm, hn, ho, hp int32
	var hq, q, hr, hs, ht int32
	v = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	g = l0
	s = l1
	ar = l2
	as = l3
	bp = v
	bq = v
	H = v
	A = v
	w = v
s:
	cY = m.G1
	if cY == 2 {
		goto t
	}
	f = v
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	at = bp
	c = bq
w:
	c8 = m.G1
	bt = 0
	if base.B2i32(c8 == bt)|base.B2i32(f == bt) != 0 {
		goto x
	}
	T = at
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aJ = T
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	aL = aJ
	C = H
E:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	D = aL
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	X = D
	Y = A
I:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	bX = X
K:
	eJ = m.G1
	if eJ != 0 {
		goto L
	}
	aM = base.B2i32(s == 2)
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aa = aM
	aP = C
	t = Y
	u = w
O:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	r = aP
Q:
	eR = m.G1
	if eR == 0 {
		goto R
	}
S:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	aS = aa
U:
	fo = m.G1
	if fo != 0 {
		goto V
	}
	ab = base.B2i32(aS == 0)
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	ac = ab
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	aY = ac
aa:
	f1 = m.G1
	if f1 == 0 {
		cv = aY
		a2 = r
		goto ab
	}
	cr = aY
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	aZ = cr
	a0 = r
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	a1 = aZ
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
ai:
	cv = a1
	a2 = a0
ab:
	f7 = m.G1
	if f7 == 0 {
		goto aj
	}
	ag = cv
ak:
	f9 = m.G1
	if f9 == 0 {
		goto al
	}
	ah = ag
am:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	bg = ah
ao:
	gX = m.G1
	if gX == 0 {
		goto ap
	}
aq:
	cG = bg
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	bh = cG
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	bi = bh
	bj = a2
	bk = t
	bl = u
av:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
h:
	g8 = m.G1
	if g8 == 0 {
		goto ax
	}
i:
	hk = m.G1
	if hk == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = cP
	s = cX
	ar = cQ
	as = cR
	bp = cS
	bq = cT
	H = cU
	A = cV
	w = cW
	goto s
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = k
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 36
	m.StepsLeft = b
	return
t:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto u
v:
	c6 = m.G0
	x = c6 + -64
	m.G0 = x
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	*(*uint8)(unsafe.Add(a, uint32(x)+63)) = uint8(br)
	bs = 10
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bs
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+55)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bs
	at = br
	c = x
	goto w
x:
	I = 0
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	e = 1
	bu = I
	au = I
	B = I
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	K = I
aD:
	dp = m.G1
	if dp != 0 {
		goto aE
	}
	L = base.B2i32(e < 0)
aF:
	dq = m.G1
	if dq == 0 {
		goto aG
	}
	N = L
	O = au
aH:
	ds = m.G1
	bw = 0
	if base.B2i32(ds == bw)|base.B2i32(K == bw) != 0 {
		goto aI
	}
	o = N
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
	P = O
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	Q = P
	R = B
aN:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(K == 1) != 0 {
		goto aO
	}
	bz = e
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	bB = bz
aR:
	bC = bB
	bD = Q
	bE = R
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	bF = bC
	bG = o
	bH = bD
	bI = bE
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	av = bF
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(K == 2) != 0 {
		goto aX
	}
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		h = at
		i = H
		j = A
		k = w
		l = 0
		goto a
	}
	T = bJ
	goto y
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = de
	bu = dh
	au = df
	B = dg
	goto aB
c:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aA
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	bJ = 0
	goto j
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	K = do
	goto aD
aE:
	L = bu
	goto aF
aG:
	if L != 0 {
		bF = e
		bG = L
		bH = au
		bI = B
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, _consts[54]))
	if 4 < uint32(e) {
		goto k
	}
	if uint32(e) <= 2 {
		goto k
	}
	bv = e<<3 + 20
a0:
	N = dr
	O = bv
	goto aH
k:
	bv = 40
	goto a0
aI:
	m.StepsLeft = b - 1
	dt = Fn2739(m, N, 8, O)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = e
		ax = N
		ay = O
		az = B
		aA = 0
		goto c
	}
	o = dt
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 2
	P = base.B2i32(uint32(e) < 5)
	goto aL
aM:
	if P != 0 {
		bC = e
		bD = P
		bE = B
		goto aS
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if dx&16777216 != 0 {
		goto a1
	}
	bx = 17889440
a2:
	Q = o + 16
	R = bx
	goto aN
a1:
	bx = 17889328
	goto a2
aO:
	m.StepsLeft = b - 1
	dz = Fn5724(m, Q, R, e)
	a = m.M
	b = m.StepsLeft
	by = 1
	dA = m.G1
	if dA == by {
		aw = e
		ax = o
		ay = Q
		az = R
		aA = by
		goto c
	}
	bz = dz
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	bB = bA
	goto aR
aT:
	bJ = o
	goto j
aV:
	dF = *(*int32)(unsafe.Add(a, _consts[53]))
	av = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16934567, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aw = av
		ax = bG
		ay = bH
		az = bI
		aA = 2
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto A
B:
	U = 0
	dV = m.G1
	if dV == 2 {
		goto a3
	}
	bK = U
	aC = U
	aD = U
a4:
	d3 = m.G1
	if d3 != 0 {
		goto a5
	}
	V = 0
a6:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aE = U
a8:
	eb = m.G1
	bL = 0
	if base.B2i32(eb == bL)|base.B2i32(aE == bL) != 0 {
		goto a9
	}
	aF = aC
ba:
	ee = m.G1
	if ee == 0 {
		goto bb
	}
	aG = aF
	aH = aD
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	W = V
be:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aE == 1) != 0 {
		goto bf
	}
	bO = W
bg:
	bP = bO
bh:
	en = m.G1
	if en == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = 1
	ex = m.G1
	if ex == bV {
		h = T
		i = H
		j = A
		k = w
		l = bV
		goto a
	}
	aJ = bU
	goto C
a3:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = d0
	aC = d2
	aD = d1
	goto a4
m:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bT
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bS
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	bU = 0
	goto l
a5:
	V = bK
	goto a6
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto a8
a9:
	m.StepsLeft = b - 1
	ec = Fn4923(m)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bQ = V
		bR = aC
		bS = aD
		bT = 0
		goto m
	}
	aF = ec
	goto ba
bb:
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = base.B2i32(aF == bM)
	aH = bM
	goto bc
bd:
	if aG == 0 {
		goto bj
	}
bk:
	ei = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	ej = Fn8084(m, ei)
	a = m.M
	b = m.StepsLeft
	W = ej
	goto be
bj:
	eg = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	if 0 <= eh {
		bP = V
		goto bh
	}
	goto bk
bf:
	m.StepsLeft = b - 1
	el = Fn8001(m, W)
	a = m.M
	b = m.StepsLeft
	bN = 1
	em = m.G1
	if em == bN {
		bQ = W
		bR = aG
		bS = aH
		bT = bN
		goto m
	}
	bO = el
	goto bg
bi:
	bU = bP
	goto l
D:
	if aJ != 0 {
		goto bl
	}
	aK = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aL = aK
	C = ez
	goto E
bl:
	aK = 6
	goto bm
F:
	m.StepsLeft = b - 1
	eB = Fn6212(m, 16792178, 9)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = aL
		i = C
		j = A
		k = w
		l = 2
		goto a
	}
	D = eB
	goto G
H:
	if D&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	eE = Fn6218(m, D)
	a = m.M
	b = m.StepsLeft
	bW = eE
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = bW
	Y = eF
	goto I
bn:
	bW = D<<8 | 14
	goto bo
J:
	m.StepsLeft = b - 1
	eH = Fn3049(m, C, X, Y)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = X
		i = C
		j = Y
		k = w
		l = 3
		goto a
	}
	bX = eH
	goto K
L:
	aM = bX
	goto M
N:
	if aM != 0 {
		goto i
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+84))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	bY = 12
	eL = *(*int32)(unsafe.Add(a, uint32(g+bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eL
	bZ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	eM = *(*int32)(unsafe.Add(a, uint32(bZ+bY)))
	b1 = base.B2i32(b0 != eM)
	if b1 == Z {
		goto bp
	}
	b3 = b1
	aO = Z
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	aa = b3
	aP = aO
	t = aN
	u = b0
	goto O
bp:
	b2 = aN + 48
	eN = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b2
	aO = eN
	goto bq
P:
	m.StepsLeft = b - 1
	eP = Fn2867(m, 24600)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = aa
		i = aP
		j = t
		k = u
		l = 4
		goto a
	}
	r = eP
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	goto S
T:
	eT = m.G1
	if eT == 2 {
		goto br
	}
	d = r
	b5 = 0
bs:
	e0 = m.G0
	e1 = m.G1
	if e1 != 0 {
		goto bt
	}
	aQ = e0
bu:
	e2 = m.G1
	e3 = m.G1
	if e3 == 2 {
		goto bv
	}
	b6 = 0
bw:
	if base.B2i32(e2 == 0)|base.B2i32(b6 == 0) != 0 {
		goto bx
	}
	b8 = d
by:
	fd = m.G1
	if fd == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fn = m.G1
	if fn == 1 {
		h = aa
		i = r
		j = t
		k = u
		l = 5
		goto a
	}
	aS = ca
	goto U
bA:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = d
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aQ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	ca = 0
	goto n
br:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	d = eY
	b5 = eZ
	goto bs
bt:
	aQ = b5
	goto bu
bv:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b6 = e9
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	switch fa {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	case 3:
		goto bD
	}
	m.StepsLeft = b - 1
	Fn8019(m, 16944970, 16885197, 108, 16836918)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fc = m.G1
	if fc == 1 {
		goto bA
	}
	b8 = aR
	goto by
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	m.StepsLeft = b - 1
	Fn8141(m, d)
	a = m.M
	b = m.StepsLeft
	aR = -1
	goto d
bD:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = 2
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	aR = fb
	goto d
bC:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = 2
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = b7
	aR = b7
	goto d
bz:
	m.G0 = aQ
	ca = b8
	goto n
V:
	ab = aS
	goto W
X:
	if ab != 0 {
		cr = ab
		goto ac
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = fq
	goto Y
Z:
	E = 0
	fs = m.G1
	if fs == 2 {
		goto bE
	}
	ae = ac
	cb = E
	cc = E
	cd = E
bF:
	fB = m.G1
	if fB == 2 {
		goto bG
	}
	ce = E
bH:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto bI
	}
	cf = 12
	cg = *(*int32)(unsafe.Add(a, uint32(ae+cf)))
	ch = 16
	ci = cg + ch
	fK = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+ch)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl+44)))
	fM = *(*int32)(unsafe.Add(a, uint32(ck+cf)))
	if fL == fM {
		goto bJ
	}
	aT = cj
bK:
	cm = *(*int32)(unsafe.Add(a, uint32(cg+20)))
	aU = fK
	aV = cm
	aW = aT
	cn = base.B2i32(aT == cm)
bL:
	if cn != 0 {
		goto bM
	}
	co = 1
bN:
	aX = 0
	fO = m.G1
	if base.B2i32(fO == aX)|base.B2i32(ce == aX) != 0 {
		goto bO
	}
	cp = aX
bP:
	if cp != 0 {
		goto bQ
	}
bR:
	fQ = m.G1
	if fQ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f0 = m.G1
	if f0 == 1 {
		h = ac
		i = r
		j = t
		k = u
		l = 6
		goto a
	}
	aY = cq
	goto aa
bE:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fx
	cb = fA
	cc = fy
	cd = fz
	goto bF
bT:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cq = 0
	goto o
bG:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	ce = fH
	goto bH
bI:
	aU = cb
	aV = cc
	aW = cd
	cn = E
	goto bL
bJ:
	fN = *(*int32)(unsafe.Add(a, uint32(cl+48)))
	aT = fN
	goto bK
bM:
	co = fI
	goto bN
bO:
	cp = co
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn7364(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bT
	}
	goto bR
bS:
	cq = aU
	goto o
ad:
	cs = 12
	ct = g + cs
	cu = c + cs
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aZ = ct
	a0 = cu
	goto ae
af:
	m.StepsLeft = b - 1
	f4 = Fn2302(m, s)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = aZ
		i = a0
		j = t
		k = u
		l = 7
		goto a
	}
	a1 = f4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a1
	goto ai
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(f8 != 10)
	goto ak
al:
	if ag != 0 {
		cG = ag
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = ga
	goto am
an:
	a3 = 0
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	y = s
	aj = ah
	cw = a3
	cx = a3
bV:
	gl = m.G1
	if gl == 2 {
		goto bW
	}
	ak = a3
bX:
	gt = m.G1
	if gt == 0 {
		goto bY
	}
	F = aj
	z = cw
	al = cx
bZ:
	gw = m.G1
	if F != 0 {
		goto b0
	}
	cy = 1
b1:
	if cy != 0 {
		goto b2
	}
	cA = F
b3:
	gB = m.G1
	if gB != 0 {
		goto b4
	}
	am = al + 12
b5:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ak == 1) != 0 {
		goto b6
	}
	cB = am
b7:
	p = cB
b8:
	gF = m.G1
	if gF == 0 {
		goto b9
	}
	a7 = y
	a8 = z
ca:
	gG = m.G1
	if gG == 0 {
		goto cb
	}
	ba = a7
cc:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(ak == 2) != 0 {
		goto cd
	}
	cE = ba
ce:
	bb = cE
p:
	gM = m.G1
	if gM == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gW = m.G1
	if gW == 1 {
		h = ah
		i = a2
		j = t
		k = u
		l = 8
		goto a
	}
	bg = cF
	goto ao
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = gh
	aj = gk
	cw = gi
	cx = gj
	goto bV
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bf
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = al
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cF = 0
	goto q
bW:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	ak = gs
	goto bX
bY:
	gu = m.G0
	a4 = gu - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aj
	gv = *(*int32)(unsafe.Add(a, _consts[60]))
	F = base.B2i32(aj != 2)
	z = gv
	al = a4
	goto bZ
b0:
	cy = gw
	goto b1
b2:
	gx = m.G1
	cz = 0
	if base.B2i32(gx == cz)|base.B2i32(ak == cz) != 0 {
		goto cg
	}
	a6 = F
ch:
	gA = m.G1
	if gA == 0 {
		p = a6
		goto b8
	}
	cA = a6
	goto b3
cg:
	a5 = 0
	m.StepsLeft = b - 1
	gy = Fn7036(m, y, z, a5, a5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bc = y
		bd = F
		be = z
		bf = a5
		goto e
	}
	a6 = gy
	goto ch
b4:
	am = cA
	goto b5
b6:
	an = 1
	m.StepsLeft = b - 1
	gD = Fn7033(m, y, z, an, am, an)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == an {
		bc = y
		bd = am
		be = z
		bf = an
		goto e
	}
	cB = gD
	goto b7
b9:
	a7 = 2
	a8 = base.B2i32(p == 10)
	goto ca
cb:
	if a8 != 0 {
		bb = a7
		goto p
	}
	gH = base.B2i32(p == 0)
	if p == 0 {
		a9 = gH
		goto f
	}
	cC = p & 3
	if cC != 0 {
		a9 = cC
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	gI = base.B2i32(cD&31 != 5)
	if cD&31 != 5 {
		a9 = gI
		goto f
	}
	bb = p
	goto p
f:
	ba = a9
	goto cc
cd:
	m.StepsLeft = b - 1
	gK = Fn5892(m, p)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		bc = ba
		bd = p
		be = a8
		bf = 2
		goto e
	}
	cE = gK
	goto ce
cf:
	m.G0 = al + 16
	cF = bb
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	goto aq
as:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	bh = gZ
	goto at
au:
	if bh != 0 {
		goto h
	}
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = g5
	bj = g2
	bk = g3
	bl = g4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2390(m, s, bi, bj, ar, bk, bl, 0, as)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = bi
		i = bj
		j = bk
		k = bl
		l = 9
		goto a
	}
	goto h
ax:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g9+12))) = ha
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G0
	bm = hb - 16
	m.G0 = bm
	if ap == 0 {
		goto g
	}
	hc = *(*int32)(unsafe.Add(a, _consts[44]))
	if hc != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn8128(m, ap)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bm + 16
	*(*int32)(unsafe.Add(a, uint32(g+76))) = s
	cJ = g + 84
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	hj = hh | hi
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(hj)
	goto i
ci:
	cH = *(*int32)(unsafe.Add(a, _consts[42]))
	if cH == 0 {
		goto cj
	}
	G = cH
ck:
	if G == 0 {
		aq = G
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[45]))
	if he != 0 {
		aq = G
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn2813(m, hf, ap)
	a = m.M
	b = m.StepsLeft
	goto g
b:
	m.StepsLeft = b - 1
	hg = Fn2724(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, hg, ap)
	a = m.M
	b = m.StepsLeft
	goto g
cj:
	bn = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bn
	bo = 0
	if bn == bo {
		aq = bo
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if cI == 0 {
		aq = bo
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	G = hd
	goto ck
ay:
	m.G0 = c - -64
	goto az
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, be, bf, bg, bh, bi, ax, bj, bk, P, Q, bl, bm, bn, bo, bp int32
	var bq, br, bs, ay, bt, bu, bv, bw, bx, r, by, bz, bA, bB, s, g int32
	var az, aA, bC, bD, bE, bF, bG, bH, bI, k, bJ, bK, t, h, R, bL int32
	var aB, bM, bN, S, bO, aC, bP, bQ, T, l, U, bR, bS, aD, aE, u int32
	var V, bT, bU, aF, bV, bW, W, v, bX, aG, n, aH, w, bY, aI, o int32
	var bZ, aJ, x, y, b0, b1, aK, b2, z, b3, b4, A, b5, b6, b7, b8 int32
	var b9, ca, e, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aL, aM int32
	var X, aN, aO, aP, aQ, Y, aR, aS, Z, cm, cn, co, cp, cq, cr, cs int32
	var B, ct, cu, aa, ab, aT, aU, ac, cv, ad, ae, cw, cx, af, cy, aV int32
	var C, D, cz, ag, cA, aW, p, E, aX, cB, cC, aY, cD, c, ah, q int32
	var i, ai, aj, ak, al, cE, aZ, F, cF, cG, cH, cI, cJ, am, cK, cL int32
	var cM, j, a0, a1, cN, cO, cP, cQ, cR, cS, cT, a2, cU, cV, cW, a3 int32
	var cX, an, ao, a4, cY, cZ, ap, c0, a5, a6, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, aq, da, db, dc, dd, de, df, a7, dg, G, H, dh, di int32
	var dj, dk, I, J, dl, a8, dm, a9, ba, dn, do, dp, ar, as, at, au int32
	var av, dq, dr, ds, dt, du, dv, f, dw, dx, dy, dz, dA, bb, bc, dB int32
	var dC, aw, dD, dE, dF, K, L, N, dG, dH, dI, dJ, dK, dL, O, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, bd, dX, dY, dZ int32
	_ = c1
	d = 0
	be = m.G1
	if be == 2 {
		goto j
	}
	P = l0
	Q = l1
k:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto l
	}
	ay = 0
m:
	if base.B2i32(bl == 0)|base.B2i32(ay == 0) != 0 {
		goto n
	}
o:
	dQ = m.G1
	if dQ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = bj
	Q = bk
	goto k
q:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = P
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = Q
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 8
	m.StepsLeft = b
	return 0
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ay = bs
	goto m
n:
	bt = m.G1
	if bt == 2 {
		goto r
	}
	s = P
	g = Q
	az = d
	aA = d
s:
	bC = m.G1
	if bC == 2 {
		goto t
	}
	k = d
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	h = az
	R = aA
w:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(k == aB) != 0 {
		goto x
	}
	S = s
y:
	bO = m.G1
	if bO|S == 0 {
		goto z
	}
	x = S
	y = g
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 1) != 0 {
		goto B
	}
	z = x
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	A = y
E:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
G:
	dA = m.G1
	if dA == 0 {
		goto H
	}
	bb = z
	bc = A
I:
	dB = m.G1
	if dB == 0 {
		goto J
	}
	aw = bb
K:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = by
	g = bB
	az = bz
	aA = bA
	goto s
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = N
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = R
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	dP = m.G1
	if dP == 1 {
		goto q
	}
	goto o
t:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	k = bI
	goto u
v:
	bK = m.G0
	t = bK - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 10
	h = t
	R = t + 12
	goto w
x:
	m.StepsLeft = b - 1
	bM = Fn2413(m, s, g, R)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		K = s
		L = g
		N = 0
		goto a
	}
	S = bM
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bP = base.B2i32(aC != 10)
	if aC != 10 {
		bb = bP
		bc = g
		goto I
	}
	bQ = m.G0
	T = bQ - 16
	m.G0 = T
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	U = 2
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	bS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aD = bR + bS<<(uint(U)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(aE) < uint32(aD) {
		goto O
	}
P:
	n = 0
c:
	if n != 0 {
		goto Q
	}
	aH = l + 76
R:
	w = *(*int32)(unsafe.Add(a, uint32(aH)))
	if w == 0 {
		o = U
		goto f
	}
	if w&3 != 0 {
		o = U
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if bY&31 != 1 {
		goto S
	}
	aI = w
T:
	o = aI
f:
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	bZ = base.B2i32(o != 2)
	if o != 2 {
		goto U
	}
	aJ = g
V:
	x = bZ
	y = aJ
	goto A
O:
	u = aE
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(u+16)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bT&128 != 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aF = 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU+aF)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+84))))
	switch bW&31 - aF {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
d:
	aG = u + 28
	if uint32(aG) < uint32(aD) {
		u = aG
		goto W
	}
	goto P
Y:
	W = V - 12
	v = *(*int32)(unsafe.Add(a, uint32(W)))
	if v == 0 {
		goto g
	}
	if v&3 != 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if bX&31 == 26 {
		goto d
	}
	n = W
	goto c
X:
	n = V - 12
	goto c
g:
	if v&1 == 0 {
		n = W
		goto c
	}
	goto d
Q:
	aH = n
	goto R
S:
	aI = 2
	goto T
U:
	aJ = h + 8
	goto V
B:
	m.StepsLeft = b - 1
	b1 = Fn2414(m, x, y)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b2 = m.G1
	if b2 == aK {
		K = x
		L = y
		N = aK
		goto a
	}
	z = b1
	goto C
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	A = b4
	goto E
F:
	b6 = m.G1
	if b6 == 2 {
		goto Z
	}
	aL = d
	aM = d
	X = z
	aN = d
	aO = d
	aP = d
	aQ = d
	Y = d
	aR = d
	aS = d
	Z = A
aa:
	cm = m.G1
	if cm == 2 {
		goto ab
	}
	B = d
ac:
	ct = m.G1
	if ct == 0 {
		goto ad
	}
	c = aL
	ah = aM
	q = aN
	i = aO
	ai = aP
	aj = aQ
	ak = aR
	al = aS
ae:
	cE = m.G1
	aZ = 0
	if base.B2i32(cE == aZ)|base.B2i32(B == aZ) != 0 {
		goto af
	}
ag:
	de = m.G1
	if de == 0 {
		goto ah
	}
	G = aj
	H = Y
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	I = c
	J = q
ak:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(B == 1) != 0 {
		goto al
	}
am:
	a9 = I
	ba = J
an:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(B == 2) != 0 {
		goto ao
	}
ap:
	dp = m.G1
	if dp == 0 {
		goto aq
	}
ar:
	dz = m.G1
	if dz == 1 {
		K = z
		L = A
		N = 2
		goto a
	}
	goto G
Z:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 44
	ca = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aL = cd
	aM = cl
	X = cb
	aN = ce
	aO = cf
	aP = cg
	aQ = ch
	Y = ci
	aR = cj
	aS = ck
	Z = cc
	goto aa
e:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = av
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ah
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 44
	goto ar
ab:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	B = cs
	goto ac
ad:
	cu = m.G0
	aa = cu - 48
	m.G0 = aa
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ab
	aT = ab + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cv&2 == 0 {
		goto as
	}
	aV = ac
at:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(aV-8)))
	if D == C {
		p = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	switch int32(uint32(cz)>>12)&31 - 2 {
	case 0:
		goto au
	default:
		p = C
	case 4:
		goto av
	}
b:
	E = p
aw:
	aX = 12
	cB = *(*int32)(unsafe.Add(a, uint32(E+aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aU+aX)))
	aY = E + 16
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	c = aa
	ah = cD
	q = E
	i = ab
	ai = cC
	aj = aY
	ak = aT
	al = cB
	goto ae
as:
	ad = ac
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if ae != 0 {
		goto ay
	}
az:
	cx = *(*int32)(unsafe.Add(a, uint32(ad-4)))
	af = cx & -4
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cy&2 == 0 {
		ad = af
		goto ax
	}
	aV = af
	goto at
ay:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cw&126976 == 24576 {
		p = ae
		goto b
	}
	goto az
au:
	ag = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ag == 0 {
		p = C
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cA&126976 == 24576 {
		goto aA
	}
	aW = 0
aB:
	p = aW
	goto b
av:
	E = D
	goto aw
aA:
	aW = ag
	goto aB
af:
	F = 0
	cF = m.G1
	if cF == 2 {
		goto aC
	}
	j = i
	a0 = F
	a1 = F
aD:
	cN = m.G1
	if cN == 2 {
		goto aE
	}
	a2 = F
aF:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	an = a0
	ao = a1
	a4 = F
aH:
	cY = m.G1
	if cY == 0 {
		goto aI
	}
	ap = j
aJ:
	c0 = m.G1
	a5 = 0
	if base.B2i32(c0 == a5)|base.B2i32(a2 == a5) != 0 {
		goto aK
	}
h:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
i:
	dd = m.G1
	if dd == 1 {
		ar = c
		as = q
		at = aj
		au = Y
		av = 0
		goto e
	}
	goto ag
aC:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	j = cK
	a0 = cM
	a1 = cL
	goto aD
aM:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a6
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto i
aE:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a2 = cT
	goto aF
aG:
	cV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	a3 = j + 8
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	an = cX
	ao = a3
	a4 = base.B2i32(cV&(cW^-1) == 0)
	goto aH
aI:
	if a4 != 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ap = cZ
	goto aJ
aK:
	a6 = 0
	m.StepsLeft = b - 1
	c1 = Fn6286(m, ap, a6)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto aM
	}
	goto h
aL:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 28
	goto i
ah:
	df = *(*int32)(unsafe.Add(a, uint32(i+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(df+12)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(a7+20))))
	G = a7
	H = base.B2i32(dg&64 == 0)
	goto ai
aj:
	if H != 0 {
		a9 = c
		ba = q
		goto an
	}
	di = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dk
	I = c + 4
	J = G + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn7372(m, I, J, 0)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dm = m.G1
	if dm == a8 {
		ar = I
		as = J
		at = G
		au = H
		av = a8
		goto e
	}
	goto am
ao:
	m.StepsLeft = b - 1
	Fn2411(m, i, 6, X, Z)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ar = a9
		as = ba
		at = G
		au = H
		av = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dC = *(*int32)(unsafe.Add(a, _consts[53]))
	aw = dC
	goto K
L:
	m.StepsLeft = b - 1
	Fn2269(m, aw, 16796789, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		K = aw
		L = bc
		N = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bV, bW, bX, bY, bZ, D, b0, b1, b2, b3, b4, d, c, aP, r int32
	var s, b5, b6, b7, b8, b9, ca, cb, e, cc, z, cd, ce, cf, E, cg int32
	var aQ, ch, aR, t, ci, cj, ck, cl, cm, u, cn, co, cp, cq, cr, cs int32
	var ct, v, aS, aT, aU, aV, aW, aX, cu, cv, cw, cx, cy, cz, cA, aY int32
	var cB, cC, aZ, cD, a0, U, am, an, ao, ap, aq, cE, a1, cF, cG, F int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, w, cQ, cR, cS, a2, cT, g int32
	var cU, a3, G, V, cV, x, cW, ar, cX, cY, cZ, c0, c1, a4, c2, c3 int32
	var A, a5, c4, c5, c6, c7, c8, c9, da, as, db, a6, W, a7, dc, X int32
	var dd, a8, de, df, at, dg, H, a9, dh, di, au, dj, dk, ba, dl, bb int32
	var dm, bc, bd, be, dn, do, dp, dq, dr, ds, bf, dt, du, dv, av, bg int32
	var dw, o, dx, dy, dz, B, h, dA, dB, dC, I, f, p, J, dD, dE int32
	var aw, ax, dF, dG, K, dH, dI, dJ, dK, dL, dM, dN, dO, Y, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, bh, dX, dY, dZ, d0, d1, d2, d3, bi, d4 int32
	var d5, d6, d7, d8, bj, d9, bk, ea, Z, eb, ec, ed, ee, ef, C, bl int32
	var bm, aa, y, ay, bn, ab, az, aA, aB, eg, eh, L, N, O, P, ei int32
	var ej, ek, el, em, en, aC, eo, ep, eq, bo, bp, bq, er, es, et, eu int32
	var ev, ew, ex, br, ey, ez, bs, eA, eB, aD, aE, Q, eC, aF, eD, bt int32
	var R, eE, eF, eG, eH, eI, ac, eJ, eK, eL, eM, ad, bu, bv, bw, eN int32
	var eO, eP, eQ, eR, eS, eT, bx, eU, eV, aG, by, bz, bA, bB, bC, eW int32
	var ae, eX, bD, af, bE, ag, eY, bF, eZ, bG, bH, bI, bJ, bK, e0, aH int32
	var aI, e1, bL, e2, e3, e4, e5, e6, e7, e8, e9, ah, fa, fb, fc, fd int32
	var fe, bM, bN, ff, fg, aJ, aK, bO, fh, aL, bP, bQ, fi, bR, fj, fk int32
	var aM, bS, bT, fl, ai, fm, fn, aN, fo, bU, fp, fq, fr, fs, ft, fu int32
	var fv, aO, fw, fx, fy, fz, fA, S, aj, ak, al, fB, fC, fD, i, j int32
	var k, l, n, fE, fF, fG, fH, fI, fJ, T, fK, fL, fM int32
	q = 0
	bV = m.G1
	if bV == 2 {
		goto q
	}
	d = l0
	c = l1
	aP = q
	r = q
	s = q
r:
	b5 = m.G1
	if b5 == 2 {
		goto s
	}
	e = q
t:
	cc = m.G1
	if cc != 0 {
		goto u
	}
	z = base.B2i32(c == 0)
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	E = z
x:
	cg = m.G1
	if E != 0 {
		goto y
	}
	aQ = 1
z:
	if aQ != 0 {
		goto A
	}
	ab = c
	az = E
	aA = r
	aB = s
B:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 7) != 0 {
		goto C
	}
D:
	L = ab
	N = az
	O = aA
	P = aB
b:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 8) != 0 {
		goto E
	}
F:
	fA = m.G1
	if fA == 0 {
		goto G
	}
	S = L
	aj = N
	ak = O
	al = P
c:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 9) != 0 {
		goto H
	}
I:
	fD = m.G1
	if fD == 0 {
		goto J
	}
	m.StepsLeft = b
	return
q:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = b0
	c = b4
	aP = b1
	r = b2
	s = b3
	goto r
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = n
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = l
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 20
	m.StepsLeft = b
	return
s:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	e = cb
	goto t
u:
	z = aP
	goto v
w:
	if z != 0 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	if c&3 != 0 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce&31 != 3 {
		S = c
		aj = z
		ak = r
		al = s
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	E = base.B2i32(cf&1 == 0)
	goto x
y:
	aQ = cg
	goto z
A:
	ch = m.G1
	aR = 0
	if base.B2i32(ch == aR)|base.B2i32(e == aR) != 0 {
		goto K
	}
	g = E
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	G = r
	V = s
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	x = V
P:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto Q
	}
	o = G
R:
	dx = m.G1
	if dx == 0 {
		goto S
	}
T:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
V:
	B = o
	h = x
d:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	dC = m.G1
	if dC == 0 {
		goto Y
	}
	f = c
	p = g
	J = B
Z:
	dD = m.G1
	if dD == 0 {
		goto aa
	}
	ax = J
ab:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 4) != 0 {
		goto ac
	}
ad:
	K = ax
e:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto ae
	}
	bk = K
af:
	ea = m.G1
	if ea == 0 {
		goto ag
	}
	Z = bk
ah:
	eb = m.G1
	if eb == 0 {
		goto ai
	}
aj:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 6) != 0 {
		goto ak
	}
f:
	ee = m.G1
	if ee == 0 {
		goto al
	}
	ab = f
	az = p
	aA = Z
	aB = h
	goto B
K:
	t = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	v = d
	aS = t
	aT = t
	aU = t
	aV = t
	aW = t
	aX = t
an:
	cu = m.G1
	if cu == 2 {
		goto ao
	}
	aY = t
ap:
	cB = m.G1
	if cB == 0 {
		goto aq
	}
	U = aS
	am = aT
	an = aU
	ao = aV
	ap = aW
	aq = aX
ar:
	cE = m.G1
	a1 = 0
	if base.B2i32(cE == a1)|base.B2i32(aY == a1) != 0 {
		goto as
	}
	F = U
at:
	cH = m.G1
	if cH == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		i = c
		j = E
		k = r
		l = s
		n = 0
		goto a
	}
	g = a2
	goto L
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 28
	cm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+24))
	v = cn
	aS = co
	aT = ct
	aU = cp
	aV = cq
	aW = cr
	aX = cs
	goto an
av:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = am
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	a2 = 0
	goto h
ao:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aY = cA
	goto ap
aq:
	cC = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	cD = *(*int32)(unsafe.Add(a, uint32(v+12)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	U = a0 & 2097152
	am = a0 & 524288
	an = cC
	ao = aZ & 7
	ap = int32(uint32(aZ)>>3) & 1
	aq = cD
	goto ar
as:
	m.StepsLeft = b - 1
	cF = Fn6864(m, an, ao, ap, aq, am, U)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto av
	}
	F = cF
	goto at
au:
	cI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cI != 2 {
		goto aw
	}
ax:
	a2 = F
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ & -1048577
	goto ax
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = a3
	V = base.B2i32(a3 == 2)
	goto N
O:
	if V != 0 {
		B = G
		h = V
		goto d
	}
	x = g + 4
	goto P
Q:
	ar = 0
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	A = G
	a5 = ar
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	as = ar
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	W = a5
	a7 = ar
aD:
	dc = m.G1
	if dc == 0 {
		goto aE
	}
	X = W
aF:
	dd = m.G1
	a8 = 0
	if base.B2i32(dd == a8)|base.B2i32(as == a8) != 0 {
		goto aG
	}
	at = A
aH:
	dg = m.G1
	if dg == 0 {
		goto aI
	}
	H = at
	a9 = X
aJ:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	au = a9
aL:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(as == 1) != 0 {
		goto aM
	}
	bb = H
aN:
	dm = m.G1
	if dm == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = 1
	dw = m.G1
	if dw == bg {
		i = c
		j = g
		k = G
		l = x
		n = bg
		goto a
	}
	o = av
	goto R
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	A = c2
	a5 = c3
	goto az
i:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = be
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bc
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	av = 0
	goto g
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	as = da
	goto aB
aC:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	W = a6
	a7 = a6 & 32768
	goto aD
aE:
	if a7 != 0 {
		H = A
		a9 = W
		goto aJ
	}
	X = int32(uint32(W)>>16) & 15
	goto aF
aG:
	m.StepsLeft = b - 1
	de = Fn3019(m, A, X)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		bc = A
		bd = X
		be = 0
		goto i
	}
	at = de
	goto aH
aI:
	av = at
	goto g
aK:
	di = *(*int32)(unsafe.Add(a, uint32(H+28)))
	au = di
	goto aL
aM:
	m.StepsLeft = b - 1
	dk = Fn3019(m, H, au)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dl = m.G1
	if dl == ba {
		bc = H
		bd = au
		be = ba
		goto i
	}
	bb = dk
	goto aN
aO:
	av = bb
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	if o == 0 {
		B = o
		h = x
		goto d
	}
	if o&3 != 0 {
		B = o
		h = x
		goto d
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn2743(m, g, o)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = c
		j = g
		k = o
		l = x
		n = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn2430(m, g, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = c
		j = g
		k = B
		l = h
		n = 3
		goto a
	}
	goto X
Y:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if I == 2 {
		L = I
		N = g
		O = B
		P = h
		goto b
	}
	f = I
	p = I & 3
	J = base.B2i32(I == 0)
	goto Z
aa:
	if J != 0 {
		K = J
		goto e
	}
	if p != 0 {
		K = J
		goto e
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aw = dE & 8
	if aw != 0 {
		K = aw
		goto e
	}
	ax = aw
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn6705(m, f)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = f
		j = p
		k = ax
		l = h
		n = 4
		goto a
	}
	goto ad
ae:
	dI = m.G1
	if dI == 2 {
		goto aP
	}
	Y = f
aQ:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bh = 0
aS:
	if base.B2i32(dP == 0)|base.B2i32(bh == 0) != 0 {
		goto aT
	}
aU:
	dY = m.G1
	if dY == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d9 = m.G1
	if d9 == 1 {
		i = f
		j = p
		k = K
		l = h
		n = 5
		goto a
	}
	bk = bj
	goto af
aP:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Y = dO
	goto aQ
aW:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bi
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Y
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + bi
	bj = 0
	goto j
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bh = dW
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4905(m, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aW
	}
	goto aU
aV:
	bj = Y
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = f
	Z = base.B2i32(f == 0)
	goto ah
ai:
	if Z != 0 {
		goto f
	}
	if p != 0 {
		goto f
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2743(m, d, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = f
		j = p
		k = Z
		l = h
		n = 6
		goto a
	}
	goto f
al:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ef
	bl = p
	bm = h
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = C | 1048576
	if aa == C {
		L = C
		N = bl
		O = aa
		P = bm
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = base.B2i32(y == C)
	if y == C {
		goto aY
	}
	bn = y
aZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if ay == 0 {
		C = y
		bl = y
		bm = ay
		goto aX
	}
	L = y
	N = y
	O = aa
	P = ay
	goto b
aY:
	bn = aa
	goto aZ
C:
	m.StepsLeft = b - 1
	Fn2430(m, d, ab)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = ab
		j = az
		k = aA
		l = aB
		n = 7
		goto a
	}
	goto D
E:
	ej = m.G1
	if ej == 2 {
		goto a0
	}
	bo = 0
	bp = q
	bq = q
a1:
	er = m.G1
	if er == 2 {
		goto a2
	}
	br = q
a3:
	ey = m.G1
	if ey == 0 {
		goto a4
	}
	aD = bo
	aE = bp
	Q = bq
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	aF = aE
a7:
	eD = m.G1
	bt = 0
	if base.B2i32(eD == bt)|base.B2i32(br == bt) != 0 {
		goto a8
	}
k:
	fe = m.G1
	if fe == 0 {
		goto a9
	}
l:
	fz = m.G1
	if fz == 1 {
		i = L
		j = N
		k = O
		l = P
		n = 8
		goto a
	}
	goto F
a0:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bo = eo
	bp = ep
	bq = eq
	goto a1
ba:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = 0
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aD
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = Q
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 12
	goto l
a2:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	br = ex
	goto a3
a4:
	ez = m.G0
	bs = ez - 16
	m.G0 = bs
	eA = *(*int32)(unsafe.Add(a, _consts[42]))
	eB = *(*int32)(unsafe.Add(a, _consts[44]))
	aD = eB
	aE = eA
	Q = bs
	goto a5
a6:
	if aE != 0 {
		goto k
	}
	aF = Q + 12
	goto a7
a8:
	R = 0
	eE = m.G1
	if eE == 2 {
		goto bb
	}
	ad = aF
	bu = R
	bv = R
	bw = R
bc:
	eN = m.G1
	if eN == 2 {
		goto bd
	}
	bx = R
be:
	eU = m.G1
	if eU == 0 {
		goto bf
	}
	bD = R
	af = bu
	bE = bv
	ag = bw
bg:
	eY = m.G1
	if eY == 0 {
		goto bh
	}
	aI = bE
bi:
	e1 = m.G1
	bL = 0
	if base.B2i32(e1 == bL)|base.B2i32(bx == bL) != 0 {
		goto bj
	}
m:
	e3 = m.G1
	if e3 == 0 {
		goto bk
	}
n:
	fd = m.G1
	if fd == 1 {
		goto ba
	}
	goto k
bb:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 16
	eI = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	eK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = eJ
	bu = eM
	bv = eK
	bw = eL
	goto bc
bl:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	goto n
bd:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bx = eT
	goto be
bf:
	eV = m.G0
	aG = eV - 16
	m.G0 = aG
	by = *(*int32)(unsafe.Add(a, _consts[44]))
	bz = *(*int32)(unsafe.Add(a, _consts[42]))
	if bz != 0 {
		ae = bz
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bA
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(bA+28)))
	if bC == bB {
		ae = bB
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	ae = eW
o:
	eX = *(*int32)(unsafe.Add(a, uint32(by+44)))
	bD = base.B2i32(ae != eX)
	af = aG
	bE = ae
	ag = by
	goto bg
bh:
	if bD == 0 {
		goto bm
	}
	bH = *(*int32)(unsafe.Add(a, _consts[42]))
	if bH != 0 {
		aH = bH
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	if bK == bJ {
		aH = bJ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aH = e0
p:
	aI = aH
	goto bi
bm:
	bF = ag + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	*(*int32)(unsafe.Add(a, uint32(ad))) = bG
	goto m
bj:
	m.StepsLeft = b - 1
	Fn7358(m, aI, ag, ad)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bl
	}
	goto m
bk:
	m.G0 = af + 16
	goto n
a9:
	bM = *(*int32)(unsafe.Add(a, uint32(aD+716)))
	bN = bM + 20
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(bM+16))))
	if ff&1 == 0 {
		goto bn
	}
	aJ = bN
bo:
	aK = aJ + 4
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bO != 0 {
		goto bp
	}
bq:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = bT
	fl = *(*int32)(unsafe.Add(a, _consts[42]))
	if fl == bT {
		goto br
	}
bs:
	m.G0 = Q + 16
	goto l
bn:
	fg = *(*int32)(unsafe.Add(a, uint32(bN)))
	aJ = fg
	goto bo
bp:
	fh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = fh
	bP = 0
	bQ = bO
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aL)))
	bR = fi + 4
	fj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if fj != 10 {
		goto bu
	}
	aM = bQ
bv:
	bS = bP + 1
	if uint32(bS) < uint32(aM) {
		aL = aL + 4
		bP = bS
		bQ = aM
		goto bt
	}
	goto bq
bu:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 10
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = fk
	goto bv
br:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	fm = *(*int32)(unsafe.Add(a, uint32(ai+184)))
	fn = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	if fm == fn {
	}
	aN = ai + 48
	fo = *(*int32)(unsafe.Add(a, uint32(aN)))
	bU = fo - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = bU
	fp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fp == 0 {
		goto bw
	}
bx:
	goto bs
bw:
	*(*int32)(unsafe.Add(a, uint32(ai+44))) = 0
	goto bx
G:
	m.StepsLeft = b
	return
H:
	m.StepsLeft = b - 1
	Fn2272(m, S, 3)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		i = S
		j = aj
		k = ak
		l = al
		n = 9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cr, cs, ct, cu, cv, z, cw, cx, cy, cz, cA, cB, cC, c, bj int32
	var A, W, bk, u, r, cD, cE, cF, cG, cH, cI, cJ, f, cK, cL, bl int32
	var X, d, cM, bm, Y, bn, I, J, cN, bo, aw, cO, bp, cP, cQ, Z int32
	var cR, cS, cT, cU, cV, aa, cW, cX, cY, cZ, v, F, K, bq, c0, c1 int32
	var c2, c3, c4, c5, c6, ax, c7, G, c8, c9, br, bs, bt, ab, ac, da int32
	var ay, bu, db, bv, dc, dd, de, bw, df, bx, ad, ae, dg, dh, az, di int32
	var by, dj, dk, bz, bA, bB, bC, dl, dm, dn, do, dp, dq, af, dr, ds int32
	var dt, bD, bE, du, q, dv, bF, dw, dx, bG, aA, bH, dy, bI, aB, aC int32
	var bJ, aD, g, h, dz, dA, aE, ag, dB, dC, dD, bK, dE, aF, bL, aG int32
	var bM, ah, aH, aI, ai, dF, dG, dH, H, L, N, O, P, dI, dJ, dK int32
	var aJ, aK, aL, aM, aN, dL, bN, dM, dN, dO, dP, dQ, dR, dS, bO, dT int32
	var dU, dV, dW, dX, dY, dZ, bP, d0, d1, aO, d2, bQ, bR, d3, d4, d5 int32
	var d6, d7, d8, d9, bS, ea, eb, ec, ed, ee, ef, eg, aP, aQ, Q, aj int32
	var ak, eh, al, ei, aR, R, ej, aS, bT, ek, el, aT, bU, em, en, aU int32
	var bV, eo, ep, bW, am, eq, aV, aW, an, aX, er, es, et, s, S, w int32
	var e, T, eu, bX, bY, ev, aY, bZ, ew, b0, ex, ey, b1, ez, eA, eB int32
	var b2, aZ, b3, eC, b4, b5, U, eD, b6, ao, B, t, x, eE, eF, ap int32
	var eG, a0, a1, eH, eI, V, eJ, b7, a2, eK, a3, eL, eM, eN, eO, eP int32
	var a4, eQ, eR, eS, C, b8, b9, eT, eU, eV, eW, eX, eY, eZ, ca, e0 int32
	var cb, cc, e1, aq, ar, e2, cd, a5, e3, e4, D, e5, a6, ce, e6, cf int32
	var cg, e7, e8, e9, fa, fb, fc, a7, fd, fe, ff, a8, fg, a9, fh, ba int32
	var bb, bc, fi, fj, as, fk, fl, fm, bd, ch, be, fn, fo, at, au, fp int32
	var fq, fr, ci, cj, ck, fs, ft, bf, fu, fv, fw, fx, fy, fz, cl, fA int32
	var fB, av, bg, fC, fD, fE, fF, fG, fH, fI, bh, fJ, cm, fK, fL, bi int32
	var fM, cn, fN, fO, co, cp, fP, fQ, fR, fS, fT, fU, cq, fV, fW, fX int32
	var fY, fZ, i, j, k, l, n, o, p, f0, f1, f2, f3, f4, f5, E int32
	var f6, f7, f8 int32
	y = 0
	cr = m.G1
	if cr == 2 {
		goto l
	}
	c = l0
	bj = y
	A = y
	W = y
	bk = y
	u = y
	r = y
m:
	cD = m.G1
	if cD == 2 {
		goto n
	}
	f = y
o:
	cK = m.G1
	if cK == 0 {
		goto p
	}
	X = bj
	d = bk
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	I = X
	J = W
s:
	cN = m.G1
	if I != 0 {
		goto t
	}
	bo = 1
u:
	aw = 0
	cO = m.G1
	if base.B2i32(cO == aw)|base.B2i32(f == aw) != 0 {
		goto v
	}
	bp = aw
w:
	if bp != 0 {
		goto x
	}
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	q = A
A:
	dv = m.G1
	if dv == 0 {
		goto B
	}
	aD = I
	g = J
	h = u
C:
	dz = m.G1
	if dz == 0 {
		goto D
	}
	ag = aD
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	dD = m.G1
	if dD == 0 {
		s = c
		S = ag
		w = q
		e = g
		T = h
		goto b
	}
	bK = ag
H:
	dE = m.G1
	if dE == 0 {
		goto I
	}
	ah = c
	aH = bK
	aI = q
	ai = h
J:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	dH = m.G1
	if dH == 0 {
		goto M
	}
	H = ah
	L = aH
	N = aI
	O = g
	P = ai
c:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	aJ = H
	aK = L
	aL = N
	aM = O
	aN = P
Q:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	aP = aJ
	aQ = aK
	Q = aL
	aj = aM
	ak = aN
U:
	eh = m.G1
	if eh == 0 {
		goto V
	}
	an = aP
	aX = Q
W:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	et = m.G1
	if et == 0 {
		goto Z
	}
	s = an
	S = aQ
	w = aX
	e = aj
	T = ak
b:
	eu = m.G1
	if eu == 0 {
		goto aa
	}
	ao = S
	B = w
	t = T
	x = r
ab:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	ap = ao
ad:
	eG = m.G1
	if eG == 0 {
		goto ae
	}
	a1 = ap
af:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	V = a1
f:
	eJ = m.G1
	if eJ == 0 {
		goto ai
	}
	a2 = s
aj:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	a9 = e
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	ba = a2
	bb = V
	bc = a9
an:
	fi = m.G1
	if fi == 0 {
		goto ao
	}
	as = ba
ap:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
ar:
	fm = m.G1
	if fm == 0 {
		goto as
	}
	bd = as
	ch = bb
	be = bc
at:
	fn = m.G1
	if fn == 0 {
		goto au
	}
	at = bd
	au = ch
av:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	fr = m.G1
	if fr == 0 {
		goto ay
	}
	ci = at
	cj = au
	ck = be
az:
	fs = m.G1
	if fs == 0 {
		goto aA
	}
	bf = ci
aB:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(f == 11) != 0 {
		goto aC
	}
aD:
	fZ = m.G1
	if fZ == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = cw
	bj = cx
	A = cC
	W = cz
	bk = cy
	u = cA
	r = cB
	goto m
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = p
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = o
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 28
	m.StepsLeft = b
	return 0
n:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto o
p:
	cL = m.G0
	bl = cL + -64
	m.G0 = bl
	X = base.B2i32(c == 0)
	d = bl
	goto q
r:
	if X != 0 {
		H = c
		L = X
		N = A
		O = W
		P = u
		goto c
	}
	bm = c & 3
	if bm != 0 {
		H = c
		L = bm
		N = A
		O = W
		P = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = Y & 2048
	if bn != 0 {
		H = c
		L = bn
		N = A
		O = Y
		P = u
		goto c
	}
	I = base.B2i32(Y&16415 != 16389)
	J = Y
	goto s
t:
	bo = cN
	goto u
v:
	bp = bo
	goto w
x:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = c
		j = I
		k = A
		l = J
		n = u
		o = r
		p = 0
		goto a
	}
	goto y
z:
	Z = 0
	cR = m.G1
	if cR == 2 {
		goto aF
	}
	v = c
	F = 17888592
	K = Z
	bq = Z
aG:
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	ax = Z
aI:
	c7 = m.G1
	if c7 != 0 {
		goto aJ
	}
	G = base.B2i32(v == 0)
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	bt = Z
	ab = K
	ac = G
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
aO:
	db = m.G1
	bv = 0
	if base.B2i32(db == bv)|base.B2i32(ax == bv) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
aS:
	de = m.G1
	if de == 0 {
		goto aT
	}
	ad = ab
	ae = ac
d:
	dg = m.G1
	if dg == 0 {
		goto aU
	}
	az = F
aV:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(ax == 1) != 0 {
		goto aW
	}
aX:
	dk = m.G1
	if dk == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bE = 1
	du = m.G1
	if du == bE {
		i = c
		j = I
		k = A
		l = J
		n = u
		o = r
		p = bE
		goto a
	}
	q = bD
	goto A
aF:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = cW
	F = cX
	K = cZ
	bq = cY
	goto aG
h:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bC
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(af))) = v
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bA
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 16
	bD = 0
	goto g
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ax = c6
	goto aI
aJ:
	G = bq
	goto aK
aL:
	if G != 0 {
		ad = K
		ae = G
		goto d
	}
	if v&3 != 0 {
		ad = K
		ae = G
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c9&31 != 12 {
		ad = K
		ae = G
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(v+16)))
	bs = br & -2
	bt = bs
	ab = br
	ac = bs
	goto aM
aN:
	ay = bt
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ay {
		goto aS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay+52)))
	if bu != 0 {
		ay = bu
		goto aZ
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2295(m, ac, F)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bz = F
		bA = ab
		bB = ac
		bC = 0
		goto h
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	bw = v + 20
	if ab&1 != 0 {
		goto a0
	}
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = df
a1:
	bD = bx
	goto g
a0:
	bx = bw
	goto a1
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	az = dh
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2296(m, v, az)
	a = m.M
	b = m.StepsLeft
	by = 1
	dj = m.G1
	if dj == by {
		bz = az
		bA = ad
		bB = ae
		bC = by
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	dw = base.B2i32(bF == 0)
	if bF == 0 {
		aJ = c
		aK = dw
		aL = q
		aM = J
		aN = u
		goto Q
	}
	dx = m.G0
	bG = 16
	aA = dx - bG
	m.G0 = aA
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bH
	dy = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bI = *(*int32)(unsafe.Add(a, uint32(dy+8)))
	m.G0 = aA + bG
	aB = q + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		goto a2
	}
	bJ = bI
a3:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ
	aD = aB
	g = aC
	h = bI
	goto C
a2:
	bJ = aC
	goto a3
D:
	if g != 0 {
		bK = aD
		goto H
	}
	dA = base.B2i32(h == 0)
	if h == 0 {
		s = c
		S = dA
		w = q
		e = g
		T = h
		goto b
	}
	aE = h & 3
	if aE != 0 {
		s = c
		S = aE
		w = q
		e = g
		T = h
		goto b
	}
	ag = aE
	goto E
F:
	m.StepsLeft = b - 1
	Fn2743(m, c, h)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = c
		j = ag
		k = q
		l = g
		n = h
		o = r
		p = 2
		goto a
	}
	goto G
I:
	aF = base.B2i32(g == h)
	if g == h {
		s = c
		S = aF
		w = q
		e = g
		T = h
		goto b
	}
	bL = q + 16
	aG = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = *(*int32)(unsafe.Add(a, _consts[16]))
	if aG != 0 {
		aP = c
		aQ = aF
		Q = aG
		aj = g
		ak = bM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ah = d + 32
	aH = aF
	aI = aG
	ai = bM
	goto J
K:
	m.StepsLeft = b - 1
	Fn2269(m, ai, 16955981, ah)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		i = ah
		j = aH
		k = aI
		l = g
		n = ai
		o = r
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
	dJ = m.G1
	if dJ == 1 {
		i = H
		j = L
		k = N
		l = O
		n = P
		o = r
		p = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bN = 0
	dM = m.G1
	if dM == 2 {
		goto a4
	}
	bO = bN
a5:
	dT = m.G1
	if dT == 2 {
		goto a6
	}
	bP = bN
a7:
	d0 = m.G1
	if d0 == 0 {
		goto a8
	}
	aO = bO
a9:
	d2 = m.G1
	bQ = 0
	if base.B2i32(d2 == bQ)|base.B2i32(bP == bQ) != 0 {
		goto ba
	}
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
bd:
	ef = m.G1
	if ef == 1 {
		i = aJ
		j = aK
		k = aL
		l = aM
		n = aN
		o = r
		p = 5
		goto a
	}
	goto S
a4:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bO = dS
	goto a5
be:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bR
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bS
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aO
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bS
	goto bd
a6:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	bP = dZ
	goto a7
a8:
	d1 = *(*int32)(unsafe.Add(a, _consts[16]))
	aO = d1
	goto a9
ba:
	bR = 0
	m.StepsLeft = b - 1
	Fn2269(m, aO, 16778446, bR)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto be
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	al = 0
	ei = m.G0
	aR = ei - 16
	if 174 < uint32(Q) {
		goto bf
	}
	R = Q
bg:
	if R == 0 {
		aV = al
		goto i
	}
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(ej) <= uint32(R) {
		aV = al
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aS
	bT = aS + 20
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if ek&1 == 0 {
		goto bh
	}
	aT = bT
bi:
	bU = int32(uint32(R) >> 9)
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(em) <= uint32(bU) {
		am = al
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(en+bU<<2)))
	if aU == 0 {
		am = al
		goto j
	}
	bV = aU + 20
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aU+16))))
	if eo&1 != 0 {
		goto bj
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = ep
bk:
	am = bW + R&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aR + 12
	if am == 0 {
		goto bl
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aV = eq
i:
	aW = aV
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	an = d + 48
	aX = aW
	goto W
bf:
	R = int32(uint32(Q) >> 4)
	goto bg
bh:
	el = *(*int32)(unsafe.Add(a, uint32(bT)))
	aT = el
	goto bi
bj:
	bW = bV
	goto bk
bl:
	aW = 0
	goto bm
X:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 16956129, an)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = an
		j = aQ
		k = aX
		l = aj
		n = ak
		o = r
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bX = 16
	bY = w + bX
	ev = m.G0
	aY = ev - bX
	m.G0 = aY
	bZ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bZ
	ew = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	m.StepsLeft = b - 1
	b0 = Fn6879(m, ew)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto bn
	}
	b1 = 0
bo:
	m.G0 = aY + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = b1
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	eB = m.G0
	b2 = 16
	aZ = eB - b2
	m.G0 = aZ
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = b3
	eC = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC+8)))
	m.G0 = aZ + b2
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	b5 = w + 8
	U = *(*int32)(unsafe.Add(a, uint32(b5)))
	eD = base.B2i32(b4 == U)
	if b4 == U {
		goto bp
	}
	b6 = U
bq:
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	ao = base.B2i32(U == 0)
	B = U
	t = eA
	x = eD
	goto ab
bn:
	ex = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex+32)))
	b1 = ey
	goto bo
bp:
	b6 = e
	goto bq
ac:
	if ao != 0 {
		ba = s
		bb = ao
		bc = e
		goto an
	}
	eF = base.B2i32(x == 0)
	if x == 0 {
		bd = s
		ch = eF
		be = e
		goto at
	}
	ap = base.B2i32(e == 0)
	goto ad
ae:
	if ap != 0 {
		V = ap
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		V = a0
		goto f
	}
	a1 = a0
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2743(m, s, e)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		i = s
		j = a1
		k = B
		l = e
		n = t
		o = x
		p = 7
		goto a
	}
	goto ah
ai:
	b7 = base.B2i32(t < 0)
	if t < 0 {
		ci = b7
		cj = V
		ck = e
		goto az
	}
	a2 = b7
	goto aj
ak:
	a3 = 0
	eL = m.G1
	if eL == 2 {
		goto br
	}
	C = t
	b8 = a3
	b9 = a3
bs:
	eT = m.G1
	if eT == 2 {
		goto bt
	}
	ca = a3
bu:
	e0 = m.G1
	if e0 == 0 {
		goto bv
	}
	aq = b8
	ar = b9
bw:
	e2 = m.G1
	cd = 0
	if base.B2i32(e2 == cd)|base.B2i32(ca == cd) != 0 {
		goto bx
	}
	D = aq
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fg = m.G1
	if fg == 1 {
		i = a2
		j = V
		k = B
		l = e
		n = t
		o = x
		p = 8
		goto a
	}
	a9 = a8
	goto al
br:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	eR = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	C = eQ
	b8 = eR
	b9 = eS
	goto bs
bA:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = 0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = C
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ar
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	a8 = 0
	goto e
bt:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	ca = eZ
	goto bu
bv:
	if !(0 <= C+1073741824) {
		cc = C >> 31
		e1 = *(*int32)(unsafe.Add(a, _consts[61]))
		aq = e1
		ar = cc ^ C - cc
		goto bw
	}
	cb = 1
	a8 = C<<(uint(cb)%32) | cb
	goto e
bx:
	a5 = 1
	m.StepsLeft = b - 1
	e3 = Fn1529(m, aq, a5, a5)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == a5 {
		goto bA
	}
	D = e3
	goto by
bz:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6&16384 != 0 {
		goto bB
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ar
	cf = a6
	cg = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = cg
	if C < 0 {
		goto bD
	}
bE:
	a8 = D
	goto e
bB:
	ce = a6&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	cf = ce
	cg = ar
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(D))) = cf & -8193
	goto bE
am:
	m.G0 = d - -64
	m.StepsLeft = b
	return a9
ao:
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	fj = *(*int32)(unsafe.Add(a, _consts[16]))
	as = fj
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2269(m, as, 16854915, d)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = as
		j = bb
		k = B
		l = bc
		n = t
		o = x
		p = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	fo = *(*int32)(unsafe.Add(a, _consts[16]))
	at = d + 16
	au = fo
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2269(m, au, 16956013, at)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = at
		j = au
		k = B
		l = be
		n = t
		o = x
		p = 10
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ft = *(*int32)(unsafe.Add(a, _consts[62]))
	bf = ft
	goto aB
aC:
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	av = bf
	bg = 16815604
bG:
	fC = m.G1
	if fC == 2 {
		goto bH
	}
	bh = 0
bI:
	fJ = m.G1
	cm = 0
	if base.B2i32(fJ == cm)|base.B2i32(bh == cm) != 0 {
		goto bJ
	}
	bi = av
bK:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(bh == 1) != 0 {
		goto bL
	}
bM:
	fO = m.G1
	if fO == 0 {
		goto bN
	}
bO:
	fY = m.G1
	if fY == 1 {
		i = bf
		j = cj
		k = B
		l = ck
		n = t
		o = x
		p = 11
		goto a
	}
	goto aD
bF:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)))
	fB = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	av = fA
	bg = fB
	goto bG
k:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cp
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bg
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	goto bO
bH:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bh = fI
	goto bI
bJ:
	m.StepsLeft = b - 1
	fK = Fn2368(m, av, bg)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		co = av
		cp = 0
		goto k
	}
	bi = fK
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn2398(m, bi)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fN = m.G1
	if fN == cn {
		co = bi
		cp = cn
		goto k
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2528(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cw, cx, cy, cz, cA, e, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, w, U, V, bm, W, bn, bo, bp, bq, br, bs, cM, cN, cO int32
	var cP, cQ, cR, cS, i, cT, cU, bt, cV, cW, X, Y, bu, cX, Z, cY int32
	var bv, aw, ax, j, l, n, g, o, aa, ab, cZ, bw, bx, c0, c1, c2 int32
	var c3, c4, ay, c5, c6, c7, I, J, az, c8, c9, da, db, dc, dd, de int32
	var aA, df, dg, by, dh, di, bz, dj, dk, aB, dl, ac, dm, dn, bA, do int32
	var bB, dp, bC, bD, dq, dr, ds, dt, du, dv, aC, dw, dx, dy, aD, dz int32
	var aE, dA, dB, K, dC, bE, dD, dE, bF, dF, aF, dG, dH, dI, aG, dJ int32
	var bG, dK, bH, x, ad, ae, aH, dL, af, dM, dN, dO, dP, dQ, A, dR int32
	var dS, dT, dU, dV, dW, aI, y, ag, bI, bJ, bK, dX, dY, dZ, d0, d1 int32
	var d2, d3, bL, d4, d5, aJ, aK, aL, d6, bM, aM, p, bN, ah, d7, d8 int32
	var aN, d9, ai, ea, bO, aO, eb, aj, ec, ed, ee, bP, ef, bQ, aP, ak int32
	var eg, eh, aQ, ei, ej, ek, el, em, en, eo, B, ep, eq, er, bR, es int32
	var c, et, eu, ev, C, ew, bS, ex, ey, ez, eA, eB, aR, eC, eD, eE int32
	var L, N, aS, eF, eG, eH, eI, eJ, eK, eL, aT, eM, eN, bT, eO, eP int32
	var bU, eQ, eR, aU, eS, al, eT, eU, bV, eV, bW, eW, bX, bY, eX, eY int32
	var eZ, e0, e1, e2, aV, e3, e4, e5, aW, e6, aX, e7, am, e8, e9, O int32
	var fa, bZ, fb, fc, fd, aY, fe, b0, ff, fg, b1, aZ, fh, b2, fi, a0 int32
	var fj, b3, fk, b4, b5, D, a1, a2, a3, a4, fl, fm, b6, an, b7, b8 int32
	var b9, ao, a5, fn, a6, fo, fp, fq, fr, fs, P, ft, fu, fv, fw, fx int32
	var ap, E, aq, ca, cb, fy, fz, fA, fB, fC, fD, fE, cc, fF, fG, a7 int32
	var a8, fH, a9, z, cd, fI, fJ, ba, fK, ar, fL, fM, fN, ce, fO, as int32
	var fP, cf, bb, fQ, fR, fS, fT, fU, fV, fW, Q, fX, fY, fZ, cg, f0 int32
	var h, f1, f2, ch, f3, ci, at, au, F, R, f4, cj, f5, f6, f7, f8 int32
	var f9, bc, ga, gb, gc, S, T, bd, gd, ge, gf, gg, gh, gi, gj, be int32
	var gk, gl, ck, gm, gn, cl, gp, gq, bf, gr, av, gs, gt, cm, gu, cn int32
	var gv, co, cp, gw, gx, gy, gz, gA, gB, bg, gC, gD, gE, bh, gF, bi int32
	var gG, G, gH, gI, cq, bj, gJ, gK, gL, bk, gM, cr, cs, ct, cu, cv int32
	var bl, H, gN, k, gO, q, r, s, t, u, v, gP, gQ, gR, gS, gT int32
	var gU, f, gV, gW, gX int32
	d = 0
	cw = m.G1
	if cw == 2 {
		goto r
	}
	w = l0
	U = d
	V = d
	bm = d
	W = d
	bn = d
	bo = d
	bp = d
	bq = d
	br = d
	bs = d
s:
	cM = m.G1
	if cM == 2 {
		goto t
	}
	i = d
u:
	cT = m.G1
	if cT == 0 {
		goto v
	}
	ax = w
	j = bm
	l = bn
	n = bo
	g = bp
	o = bq
	aa = br
	ab = bs
w:
	cZ = m.G1
	bw = 0
	if base.B2i32(cZ == bw)|base.B2i32(i == bw) != 0 {
		goto x
	}
	aE = ax
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	K = aE
A:
	dC = m.G1
	if K != 0 {
		goto B
	}
	bE = 1
C:
	if bE == 0 {
		aG = K
		goto f
	}
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	aF = K
E:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	aG = aF
f:
	dJ = m.G1
	if dJ == 0 {
		goto G
	}
	bH = aG
	x = V
H:
	ad = bH
	ae = U
	aH = W
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 2) != 0 {
		goto J
	}
	c = ad
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	C = aH
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	aX = ae
O:
	e7 = m.G1
	if e7 != 0 {
		goto P
	}
	am = base.B2i32(aX == 0)
Q:
	e8 = m.G1
	if e8 == 0 {
		goto R
	}
	O = am
S:
	fa = m.G1
	if O != 0 {
		goto T
	}
	bZ = 1
U:
	if bZ != 0 {
		goto V
	}
	aZ = O
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	a0 = aZ
g:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	b4 = x
	b5 = C
Z:
	D = c
	a1 = a0
	a2 = b4
	a3 = b5
	a4 = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto aa
	}
	ao = D
	a5 = a2
ab:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
	h = ao
ad:
	f1 = m.G1
	if f1 == 0 {
		goto ae
	}
	at = a1
	au = a5
	F = a3
	R = a4
af:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	bi = at
ah:
	gG = m.G1
	if gG != 0 {
		goto ai
	}
	G = base.B2i32(bi == 0)
aj:
	gH = m.G1
	if gH == 0 {
		goto ak
	}
	bj = au
al:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 7) != 0 {
		goto am
	}
	bk = bj
an:
	gM = m.G1
	if gM == 0 {
		goto ao
	}
	cu = G
	cv = bk
ap:
	bl = cu
	H = cv
i:
	gN = m.G1
	if gN == 0 {
		goto aq
	}
ar:
	k = H
a:
	gO = m.G1
	if gO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 44
	cA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = cB
	U = cL
	V = cC
	bm = cD
	W = cE
	bn = cF
	bo = cG
	bp = cH
	bq = cI
	br = cJ
	bs = cK
	goto s
b:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = v
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ab
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 44
	m.StepsLeft = b
	return 0
t:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	i = cS
	goto u
v:
	cU = m.G0
	bt = cU - 144
	m.G0 = bt
	cV = *(*int32)(unsafe.Add(a, uint32(w+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bu = w + 8
	cX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(Y) <= uint32(X) {
		aw = X
		goto j
	}
	Z = X
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cY != 47 {
		aw = Z
		goto j
	}
	bv = Z + 1
	if bv != Y {
		Z = bv
		goto at
	}
	aw = Y
j:
	ax = bu
	j = bt
	l = cV
	n = X
	g = Y
	o = aw
	aa = cW
	ab = cX
	goto w
x:
	bx = 0
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	I = l
	J = n
	az = aa
av:
	c8 = m.G1
	if c8 == 2 {
		goto aw
	}
	aA = bx
ax:
	df = m.G1
	dg = m.G1
	if dg != 0 {
		goto ay
	}
	by = base.B2i32(I == -2)
az:
	if df|by == 0 {
		goto aA
	}
aB:
	di = m.G1
	bz = 0
	if base.B2i32(di == bz)|base.B2i32(aA == bz) != 0 {
		goto aC
	}
	aB = I
aD:
	dl = m.G1
	if dl == 0 {
		goto aE
	}
	ac = aB
aF:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(aA == 1) != 0 {
		goto aG
	}
	bB = ac
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		q = ax
		r = U
		s = V
		t = W
		u = o
		v = 0
		goto b
	}
	aE = aD
	goto y
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	I = c5
	J = c6
	az = c7
	goto av
k:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bD
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	aD = 0
	goto c
aw:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aA = de
	goto ax
ay:
	by = bx
	goto az
aA:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dh != 47 {
		ac = I
		goto aF
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	dj = Fn8009(m, J, az)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		bC = I
		bD = 0
		goto k
	}
	aB = dj
	goto aD
aE:
	aD = aB
	goto c
aG:
	m.StepsLeft = b - 1
	dn = Fn7988(m, ac, J)
	a = m.M
	b = m.StepsLeft
	bA = 1
	do = m.G1
	if do == bA {
		bC = ac
		bD = bA
		goto k
	}
	bB = dn
	goto aH
aI:
	aD = bB
	goto c
z:
	if aE != 0 {
		dB = *(*int32)(unsafe.Add(a, _consts[62]))
		K = base.B2i32(dB != 20)
		goto A
	}
	k = 0
	goto a
B:
	bE = dC
	goto C
D:
	m.StepsLeft = b - 1
	dE = Fn7995(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dF = m.G1
	if dF == bF {
		q = K
		r = U
		s = V
		t = W
		u = o
		v = bF
		goto b
	}
	aF = dE
	goto E
F:
	if aF == 0 {
		goto aJ
	}
aK:
	dI = 18815604
	*(*int32)(unsafe.Add(a, _consts[62])) = 20
	aG = dI
	goto f
aL:
	k = 0
	goto a
aJ:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dH&61440 == 16384 {
		goto aL
	}
	goto aK
G:
	bG = -1
	dK = *(*int32)(unsafe.Add(a, _consts[62]))
	if dK != 44 {
		k = bG
		goto a
	}
	bH = g
	x = bG
	goto H
J:
	af = 0
	dM = m.G1
	if dM == 2 {
		goto aM
	}
	aI = o
	y = ad
	ag = ab
	bI = af
	bJ = af
	bK = af
aN:
	dX = m.G1
	if dX == 2 {
		goto aO
	}
	bL = af
aP:
	d4 = m.G1
	if d4 == 0 {
		goto aQ
	}
	aJ = bI
	aK = bJ
	aL = bK
aR:
	d6 = m.G1
	if d6 == 0 {
		goto aS
	}
	bM = aK
	aM = aL
aT:
	p = aI
	bN = aJ
	ah = bM
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto aV
	}
	aN = bN
aW:
	d9 = m.G1
	if d9 == 0 {
		goto aX
	}
	aO = aN
aY:
	eb = m.G1
	aj = 0
	ec = m.G1
	if base.B2i32(aM&base.B2i32(eb == aj) == aj)&(base.B2i32(ec == aj)|base.B2i32(bL == aj)) != 0 {
		goto aZ
	}
	bP = aO
a0:
	ef = m.G1
	if ef != 0 {
		goto a1
	}
	bQ = bP + p
a2:
	aP = ah
	ak = bQ
a3:
	eg = m.G1
	if eg == 0 {
		goto a4
	}
a5:
	aQ = aP
l:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	es = m.G1
	if es == 1 {
		q = ad
		r = ae
		s = x
		t = aH
		u = o
		v = 2
		goto b
	}
	c = bR
	goto K
aM:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 24
	dQ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aI = dR
	y = dW
	ag = dS
	bI = dT
	bJ = dU
	bK = dV
	goto aN
a7:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aM
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 24
	bR = 0
	goto m
aO:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bL = d3
	goto aP
aQ:
	m.StepsLeft = b - 1
	d5 = Fn1839(m, ag)
	a = m.M
	b = m.StepsLeft
	aJ = d5
	aK = 0
	aL = base.B2i32(uint32(y) <= uint32(aI))
	goto aR
aS:
	if aL != 0 {
		aQ = aK
		goto l
	}
	bM = 0
	aM = base.B2i32(uint32(aJ) < 3)
	goto aT
aV:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aN = base.B2i32(d8 != 47)
	goto aW
aX:
	if aN != 0 {
		aO = 1
		goto aY
	}
	ai = p + 1
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(ai) {
		aQ = ah
		goto l
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bO = ai + 1
	if ea == 47 {
		ai = bO
		goto a8
	}
	aP = p
	ak = bO - 1
	goto a3
aZ:
	m.StepsLeft = b - 1
	ed = Fn1883(m, p, y, ag)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto a7
	}
	bP = ed
	goto a0
a1:
	bQ = p
	goto a2
a4:
	eh = base.B2i32(uint32(ak) < uint32(y))
	if uint32(ak) < uint32(y) {
		p = ak
		bN = eh
		ah = aP
		goto aU
	}
	goto a5
a6:
	bR = aQ
	goto m
L:
	if c == 0 {
		k = x
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ev)
	C = eu
	goto M
N:
	bS = 0
	ex = m.G1
	if ex == 2 {
		goto a9
	}
	L = l
	N = n
	aS = 511
ba:
	eF = m.G1
	if eF == 2 {
		goto bb
	}
	aT = bS
bc:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto bd
	}
	bT = base.B2i32(L == -2)
be:
	if eM|bT == 0 {
		goto bf
	}
bg:
	eP = m.G1
	bU = 0
	if base.B2i32(eP == bU)|base.B2i32(aT == bU) != 0 {
		goto bh
	}
	aU = L
bi:
	eS = m.G1
	if eS == 0 {
		goto bj
	}
	al = aU
bk:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(aT == 1) != 0 {
		goto bl
	}
	bW = al
bm:
	eW = m.G1
	if eW == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e6 = m.G1
	if e6 == 1 {
		q = c
		r = ae
		s = x
		t = C
		u = o
		v = 3
		goto b
	}
	aX = aW
	goto O
a9:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aR)))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	L = eC
	N = eD
	aS = eE
	goto ba
n:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bY
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bX
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	aW = 0
	goto d
bb:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aT = eL
	goto bc
bd:
	bT = bS
	goto be
bf:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if eO != 47 {
		al = L
		goto bk
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	eQ = Fn8009(m, N, aS)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		bX = L
		bY = 0
		goto n
	}
	aU = eQ
	goto bi
bj:
	aW = aU
	goto d
bl:
	m.StepsLeft = b - 1
	eU = Fn7988(m, al, N)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eV = m.G1
	if eV == bV {
		bX = al
		bY = bV
		goto n
	}
	bW = eU
	goto bm
bn:
	aW = bW
	goto d
P:
	am = aX
	goto Q
R:
	if am != 0 {
		a0 = am
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[62]))
	O = base.B2i32(e9 != 20)
	goto S
T:
	bZ = fa
	goto U
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto bo
	}
	aY = O
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	b1 = aY
br:
	aZ = b1
	goto W
bo:
	m.StepsLeft = b - 1
	fc = Fn7995(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		q = c
		r = O
		s = x
		t = C
		u = o
		v = 4
		goto b
	}
	aY = fc
	goto bp
bq:
	if aY == 0 {
		goto bs
	}
bt:
	fg = 18815604
	*(*int32)(unsafe.Add(a, _consts[62])) = 20
	b1 = fg
	goto br
bs:
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ff = base.B2i32(b0&61440 == 16384)
	if b0&61440 == 16384 {
		a0 = ff
		goto g
	}
	goto bt
X:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	b2 = *(*int32)(unsafe.Add(a, _consts[62]))
	fi = base.B2i32(b2 == 44)
	if b2 == 44 {
		ad = c
		ae = aZ
		aH = fi
		goto I
	}
	k = x
	goto a
Y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	b3 = 0
	fk = base.B2i32(uint32(g) <= uint32(c))
	if uint32(g) <= uint32(c) {
		k = b3
		goto a
	}
	b4 = b3
	b5 = fk
	goto Z
aa:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	b6 = base.B2i32(fm != 47)
	if b6 == 0 {
		goto bu
	}
	b8 = D
	b9 = b6
bv:
	ao = b8
	a5 = b9
	goto ab
bu:
	an = D + 1
	b7 = base.B2i32(uint32(an) < uint32(g))
	if uint32(an) < uint32(g) {
		D = an
		a2 = b7
		goto h
	}
	b8 = an
	b9 = b7
	goto bv
ac:
	a6 = 0
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	ap = ao
	E = g
	aq = ab
	ca = a6
	cb = a6
bx:
	fy = m.G1
	if fy == 2 {
		goto by
	}
	cc = a6
bz:
	fF = m.G1
	if fF == 0 {
		goto bA
	}
	a7 = ca
	a8 = cb
bB:
	fH = m.G1
	if fH == 0 {
		goto bC
	}
	a9 = a8
bD:
	z = ap
	cd = a7
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI == 0 {
		goto bF
	}
	ba = cd
bG:
	fK = m.G1
	ar = 0
	fL = m.G1
	if base.B2i32(a9&base.B2i32(fK == ar) == ar)&(base.B2i32(fL == ar)|base.B2i32(cc == ar)) != 0 {
		goto bH
	}
	ce = ba
bI:
	fO = m.G1
	if fO == 0 {
		goto bJ
	}
	cf = z
bK:
	bb = cf
o:
	fQ = m.G1
	if fQ == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f0 = m.G1
	if f0 == 1 {
		q = ao
		r = a1
		s = a5
		t = a3
		u = a4
		v = 5
		goto b
	}
	h = cg
	goto ad
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(P)))
	fu = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ap = ft
	E = fx
	aq = fu
	ca = fv
	cb = fw
	goto bx
bM:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a9
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 20
	cg = 0
	goto p
by:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cc = fE
	goto bz
bA:
	m.StepsLeft = b - 1
	fG = Fn1839(m, aq)
	a = m.M
	b = m.StepsLeft
	a7 = fG
	a8 = base.B2i32(uint32(E) <= uint32(ap))
	goto bB
bC:
	if a8 != 0 {
		bb = ap
		goto o
	}
	a9 = base.B2i32(uint32(a7) < 3)
	goto bD
bF:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if fJ == 47 {
		bb = z
		goto o
	}
	ba = 1
	goto bG
bH:
	m.StepsLeft = b - 1
	fM = Fn1883(m, z, E, aq)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		goto bM
	}
	ce = fM
	goto bI
bJ:
	as = z + ce
	fP = base.B2i32(uint32(as) < uint32(E))
	if uint32(as) < uint32(E) {
		z = as
		cd = fP
		goto bE
	}
	cf = as
	goto bK
bL:
	cg = bb
	goto p
ae:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ch)
	f3 = base.B2i32(uint32(h) < uint32(g))
	if uint32(h) < uint32(g) {
		goto bN
	}
	ci = aa
bO:
	at = ci
	au = ch
	F = f2
	R = f3
	goto af
bN:
	ci = 511
	goto bO
ag:
	cj = 0
	f5 = m.G1
	if f5 == 2 {
		goto bP
	}
	S = l
	T = n
	bd = at
bQ:
	gd = m.G1
	if gd == 2 {
		goto bR
	}
	be = cj
bS:
	gk = m.G1
	gl = m.G1
	if gl != 0 {
		goto bT
	}
	ck = base.B2i32(S == -2)
bU:
	if gk|ck == 0 {
		goto bV
	}
bW:
	gn = m.G1
	cl = 0
	if base.B2i32(gn == cl)|base.B2i32(be == cl) != 0 {
		goto bX
	}
	bf = S
bY:
	gr = m.G1
	if gr == 0 {
		goto bZ
	}
	av = bf
b0:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(be == 1) != 0 {
		goto b1
	}
	cn = av
b2:
	gv = m.G1
	if gv == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gF = m.G1
	if gF == 1 {
		q = h
		r = at
		s = au
		t = F
		u = R
		v = 6
		goto b
	}
	bi = bh
	goto ah
bP:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 12
	f9 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	gb = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	S = ga
	T = gb
	bd = gc
	goto bQ
q:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cp
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = co
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = bd
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 12
	bh = 0
	goto e
bR:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	be = gj
	goto bS
bT:
	ck = cj
	goto bU
bV:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if gm != 47 {
		av = S
		goto b0
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gp = Fn8009(m, T, bd)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		co = S
		cp = 0
		goto q
	}
	bf = gp
	goto bY
bZ:
	bh = bf
	goto e
b1:
	m.StepsLeft = b - 1
	gt = Fn7988(m, av, T)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gu = m.G1
	if gu == cm {
		co = av
		cp = cm
		goto q
	}
	cn = gt
	goto b2
b3:
	bh = cn
	goto e
ai:
	G = bi
	goto aj
ak:
	if G != 0 {
		bl = G
		H = au
		goto i
	}
	gI = *(*int32)(unsafe.Add(a, _consts[62]))
	cq = base.B2i32(gI == 20)
	if cq != 0 {
		bj = cq
		goto al
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	k = -1
	goto a
am:
	m.StepsLeft = b - 1
	gK = Fn7995(m, l, n, j, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		q = h
		r = G
		s = bj
		t = F
		u = R
		v = 7
		goto b
	}
	bk = gK
	goto an
ao:
	if bk == 0 {
		goto b4
	}
	ct = G
b5:
	*(*int32)(unsafe.Add(a, _consts[62])) = 20
	cu = ct
	cv = -1
	goto ap
b4:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cs = base.B2i32(cr&61440 == 16384)
	if cr&61440 == 16384 {
		bl = cs
		H = 0
		goto i
	}
	ct = cs
	goto b5
aq:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	if H != 0 {
		k = H
		goto a
	}
	if R != 0 {
		D = h
		a1 = bl
		a2 = H
		a3 = F
		a4 = R
		goto h
	}
	goto ar
as:
	m.G0 = j + 144
	m.StepsLeft = b
	return k
}
func Fn2777(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cv, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, c, a5, a6, a7 int32
	var H, cF, cG, cH, cI, cJ, cK, cL, g, cM, cN, a8, at, e, cO, au int32
	var I, a9, av, cP, J, aw, ax, ba, ay, az, aA, aB, aC, K, aD, aE int32
	var cQ, bb, y, cR, cS, cT, cU, cV, z, cW, cX, cY, cZ, c0, k, bc int32
	var bd, be, bf, c1, c2, c3, c4, c5, c6, c7, bg, c8, c9, bh, bi, bj int32
	var da, bk, db, bl, aF, A, L, dc, dd, aG, aH, de, bm, bn, df, dg int32
	var N, dh, bo, bp, di, bq, dj, dk, dl, br, bs, dm, dn, do, dp, dq int32
	var dr, ds, B, dt, du, dv, bt, dw, l, dx, bu, dy, O, P, dz, Q int32
	var dA, C, dB, dC, dD, dE, dF, R, dG, dH, dI, dJ, S, bv, bw, bx int32
	var dK, dL, dM, dN, dO, dP, dQ, by, dR, dS, aI, bz, bA, bB, bC, bD int32
	var dT, T, dU, bE, U, bF, V, dV, bG, dW, bH, bI, bJ, bK, bL, dX int32
	var aJ, aK, dY, bM, dZ, d0, d1, d2, d3, d4, d5, d6, W, d7, d8, d9 int32
	var bN, ea, eb, ec, bO, bP, X, ed, ee, Y, bQ, ef, eg, eh, ei, bR int32
	var D, ej, bS, bT, Z, ek, el, aL, em, bU, en, bV, aM, eo, ep, eq int32
	var er, es, et, aa, eu, ev, ew, ex, h, ab, ac, ad, ey, ez, eA, eB int32
	var eC, eD, eE, ae, eF, eG, bW, eH, eI, bX, eJ, eK, aN, eL, aO, eM int32
	var bY, eN, eO, af, eP, eQ, eR, bZ, eS, aP, aQ, eT, eU, eV, eW, eX int32
	var eY, ag, eZ, e0, e1, aR, e2, b0, e3, n, f, ah, ai, e4, aj, ak int32
	var e5, b1, e6, al, e7, e8, e9, fa, fb, b2, fc, fd, am, b3, fe, ff int32
	var fg, fh, fi, fj, fk, b4, fl, fm, b5, b6, fn, b7, b8, b9, fo, aS int32
	var fp, aT, fq, ca, cb, fr, fs, cc, ft, fu, fv, fw, fx, fy, fz, cd int32
	var fA, fB, fC, ce, fD, cf, aU, fE, aV, fF, fG, fH, fI, fJ, an, fK int32
	var fL, fM, fN, ao, o, aW, cg, fO, fP, fQ, fR, fS, fT, fU, ap, fV int32
	var fW, ch, p, fX, ci, fY, fZ, E, f0, aX, f1, cj, f2, ck, F, aq int32
	var aY, f3, f4, cl, f5, ar, f6, aZ, f7, f8, f9, cm, ga, gb, cn, a0 int32
	var gc, gd, ge, gf, co, cp, gg, a1, a2, a3, a4, gh, gi, gj, gk, gl int32
	var gm, as, gn, gp, gq, cq, gr, cr, cs, gs, q, r, s, t, u, gt int32
	var gu, gv, gw, gx, gy, v, gz, gA, gB int32
	var gC, i, gD, ct, cu, w, G, x int64
	_ = ee
	d = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	c = l0
	a5 = d
	a6 = d
	a7 = d
	H = d
	i = 0
p:
	cF = m.G1
	if cF == 2 {
		goto q
	}
	g = d
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	at = a5
	e = a7
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	K = at
	aD = a6
	aE = H
v:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(g == bb) != 0 {
		goto w
	}
	l = aE
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	O = K
	P = aD
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	Q = O
B:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	bO = P
F:
	bP = Q
	X = bO
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	Y = bP
	w = i
I:
	bQ = 1
	ef = m.G1
	if ef|Y == 0 {
		D = base.I32_wrap_i64(w)<<(uint(bQ)%32) | bQ
		goto J
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bR = Y
L:
	D = bR
J:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	aM = X
N:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	b0 = c
P:
	e3 = m.G1
	if e3 == 0 {
		cs = D
		goto Q
	}
	n = b0
	f = D
	ah = aM
	ai = l
	G = w
b:
	e4 = m.G1
	if e4 == 0 {
		goto R
	}
	aj = ah
	ak = ai
S:
	e5 = m.G1
	if ak != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	aU = aj
W:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	cr = f
Y:
	cs = cr
Q:
	gs = m.G1
	if gs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 28
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gC = *(*int64)(unsafe.Add(a, uint32(j)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cA
	a5 = cE
	a6 = cB
	a7 = cC
	H = cD
	i = gC
	goto p
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = u
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = x
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 28
	m.StepsLeft = b
	return 0
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	g = cL
	goto r
s:
	cN = m.G0
	a8 = cN - 16
	m.G0 = a8
	at = base.B2i32(c == 0)
	e = a8
	goto t
u:
	if at != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(au&31 == 26)&base.B2i32(au&127002 != 53274) == 0 {
		goto aa
	}
	J = au & 131072
	if J != 0 {
		goto ab
	}
	aw = 1610612736
ac:
	ax = aw & 268435456
	if ax != 0 {
		n = c
		f = aw
		ah = J
		ai = ax
		G = i
		goto b
	}
	if J != 0 {
		goto ad
	}
	ba = 1610612736
ae:
	aA = ba
	aB = J
	aC = ax
g:
	K = aA
	aD = aB
	aE = aC
	goto v
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = ay & 268435456
	if az != 0 {
		n = c
		f = ay
		ah = az
		ai = H
		G = i
		goto b
	}
	aA = ay
	aB = az
	aC = H
	goto g
aa:
	I = c + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	av = a9 & 268435456
	if av != 0 {
		n = c
		f = a9
		ah = I
		ai = av
		G = i
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = cP
	aB = I
	aC = av
	goto g
ab:
	aw = 1879048193
	goto ac
ad:
	ba = 1879048193
	goto ae
w:
	y = 0
	cR = m.G1
	if cR == 2 {
		goto af
	}
	k = K
	bc = y
	bd = y
	be = y
	bf = y
ag:
	c1 = m.G1
	if c1 == 2 {
		goto ah
	}
	bg = y
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	bl = bc
	aF = bd
	A = be
	L = bf
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aG = bl
	aH = aF
am:
	de = m.G1
	bm = 0
	if base.B2i32(de == bm)|base.B2i32(bg == bm) != 0 {
		goto an
	}
	N = A
ao:
	dh = m.G1
	if N != 0 {
		goto ap
	}
	bo = 1
aq:
	if bo == 0 {
		bq = N
		goto ar
	}
	bp = N
as:
	di = m.G1
	if di == 0 {
		bs = k&1811415040 | 335544321
		goto at
	}
	bq = bp
ar:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, _consts[63]))
	dl = base.I32_div_s(bq-dk, int32(20))
	br = dl | k&1878523904 | 268435456
av:
	bs = br
at:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		q = c
		r = K
		s = aD
		t = aE
		x = i
		u = 0
		goto a
	}
	l = bt
	goto x
af:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = cW
	bc = c0
	bd = cX
	be = cY
	bf = cZ
	goto ag
ax:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	bt = 0
	goto h
ah:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bg = c7
	goto ai
aj:
	c9 = m.G0
	bh = 16
	bi = c9 - bh
	m.G0 = bi
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	da = *(*int32)(unsafe.Add(a, _consts[63]))
	bk = da + k&524287*20
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bh))))
	bl = bj
	aF = base.B2i32(uint32(bj) <= uint32(db))
	A = bk
	L = bi
	goto ak
al:
	if aF != 0 {
		bp = A
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, _consts[65]))
	aG = L + 15
	aH = dd
	goto am
an:
	bn = 1
	m.StepsLeft = b - 1
	df = Fn5675(m, A, aH, 2, aG, bn)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bn {
		goto ax
	}
	N = df
	goto ao
ap:
	bo = dh
	goto aq
au:
	br = k
	goto av
aw:
	m.G0 = L + 16
	bt = bs
	goto h
y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	dy = *(*int32)(unsafe.Add(a, _consts[42]))
	O = dy
	P = bu
	goto z
A:
	if O != 0 {
		bP = O
		X = P
		goto G
	}
	Q = e + 8
	goto B
C:
	C = 0
	dB = m.G1
	if dB == 2 {
		goto ay
	}
	S = Q
	bv = C
	bw = C
	bx = C
az:
	dK = m.G1
	if dK == 2 {
		goto aA
	}
	by = C
aB:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bE = C
	U = bv
	bF = bw
	V = bx
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aK = bF
aF:
	dY = m.G1
	bM = 0
	if base.B2i32(dY == bM)|base.B2i32(by == bM) != 0 {
		goto aG
	}
i:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
j:
	bN = 1
	ea = m.G1
	if ea == bN {
		q = c
		r = Q
		s = P
		t = l
		x = i
		u = bN
		goto a
	}
	goto D
ay:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dG
	bv = dJ
	bw = dH
	bx = dI
	goto az
aI:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	goto j
aA:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aB
aC:
	dS = m.G0
	aI = dS - 16
	m.G0 = aI
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = *(*int32)(unsafe.Add(a, _consts[42]))
	if bA != 0 {
		T = bA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		T = bC
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	T = dT
k:
	dU = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(T != dU)
	U = aI
	bF = T
	V = bz
	goto aD
aE:
	if bE == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, _consts[42]))
	if bI != 0 {
		aJ = bI
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		aJ = bK
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	aJ = dX
l:
	aK = aJ
	goto aF
aJ:
	bG = V + 48
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dW + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	goto i
aG:
	m.StepsLeft = b - 1
	Fn7358(m, aK, V, S)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aI
	}
	goto i
aH:
	m.G0 = U + 16
	goto j
E:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ec
	goto F
H:
	ee = 18617912
	gD = *(*int64)(unsafe.Add(a, _consts[66]))
	ct = gD + 1
	*(*int64)(unsafe.Add(a, _consts[66])) = ct
	cu = ct << 2
	Y = base.B2i32(1073741823 < uint64(cu))
	w = cu
	goto I
K:
	m.StepsLeft = b - 1
	eh = Fn1565(m, w)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = c
		r = Y
		s = X
		t = l
		x = w
		u = 2
		goto a
	}
	bR = eh
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	bS = *(*int32)(unsafe.Add(a, _consts[42]))
	if bS == 0 {
		goto aK
	}
	bV = bS
aL:
	aM = bV
	goto N
aK:
	bT = e + 12
	Z = *(*int32)(unsafe.Add(a, _consts[44]))
	ek = *(*int32)(unsafe.Add(a, uint32(Z+184)))
	el = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if ek == el {
	}
	aL = Z + 48
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	bU = em - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if en == 0 {
		goto aM
	}
aN:
	bV = bT
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z+44))) = 0
	goto aN
O:
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	h = c
	ab = D
	ac = l
	ad = d
aP:
	ey = m.G1
	if ey == 2 {
		goto aQ
	}
	ae = d
aR:
	eF = m.G1
	if eF == 0 {
		goto aS
	}
	bW = d
aT:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
aV:
	eI = m.G1
	bX = 0
	if base.B2i32(eI == bX)|base.B2i32(ae == bX) != 0 {
		goto aW
	}
	aN = h
aX:
	eL = m.G1
	if eL == 0 {
		aR = aN
		goto c
	}
	aO = aN
aY:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ae == 1) != 0 {
		goto aZ
	}
a0:
	eO = m.G1
	if eO == 0 {
		goto a1
	}
	af = aO
a2:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ae == 2) != 0 {
		goto a3
	}
	bZ = af
a4:
	eS = m.G1
	if eS == 0 {
		aR = bZ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		q = c
		r = D
		s = aM
		t = l
		x = w
		u = 3
		goto a
	}
	b0 = aR
	goto P
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h = eu
	ab = ex
	ac = ev
	ad = ew
	goto aP
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aQ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ab
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	aR = 0
	goto c
aQ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ae = eE
	goto aR
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = eG&31 - 1
	goto aT
aU:
	switch bW {
	case 0:
	case 1, 2:
		aO = h
		goto aY
	default:
		af = h
		goto a2
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	eJ = Fn6773(m, h, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aP = h
		aQ = 0
		goto d
	}
	aN = eJ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn2289(m, 16863239, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eN = m.G1
	if eN == bY {
		aP = aO
		aQ = bY
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eQ = Fn6777(m, af, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aP = af
		aQ = 2
		goto d
	}
	bZ = eQ
	goto a4
R:
	aj = 335544321
	ak = f & 67108864
	goto S
T:
	b1 = e5
	goto U
V:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 4) != 0 {
		goto a5
	}
	cf = aj
a6:
	aU = cf
	goto W
a5:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	am = f
	b3 = al
a8:
	fe = m.G1
	if fe == 2 {
		goto a9
	}
	b4 = al
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	b5 = al
	b6 = al
bc:
	fn = m.G1
	if fn == 0 {
		goto bd
	}
	aT = b3
be:
	fq = m.G1
	ca = 0
	if base.B2i32(fq == ca)|base.B2i32(b4 == ca) != 0 {
		goto bf
	}
bg:
	fs = m.G1
	if fs == 0 {
		goto bh
	}
	cc = aT
bi:
	ft = m.G1
	if ft == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		q = n
		r = f
		s = aj
		t = ak
		x = G
		u = 4
		goto a
	}
	cf = ce
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	fd = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	am = fc
	b3 = fd
	goto a8
bk:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cb
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = am
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aT
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	ce = 0
	goto m
a9:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b4 = fk
	goto ba
bb:
	fm = *(*int32)(unsafe.Add(a, _consts[63]))
	b5 = am
	b6 = fm
	goto bc
bd:
	b7 = b5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = b7 & 524287
	b9 = b6 + b8*20
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b9+18))))
	if fo == 2 {
		cc = b8
		goto bi
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	fp = base.B2i32(aS != 524287)
	if aS != 524287 {
		b7 = aS
		goto bl
	}
	aT = fp
	goto be
bf:
	cb = 0
	m.StepsLeft = b - 1
	Fn2289(m, 16865152, cb)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bk
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ce = cc | am&1878523904 | 268435456
	goto m
X:
	aV = 0
	fF = m.G1
	if fF == 2 {
		goto bm
	}
	ao = n
	o = aU
	aW = aV
	cg = aV
bn:
	fO = m.G1
	if fO == 2 {
		goto bo
	}
	ap = aV
bp:
	fV = m.G1
	if fV == 0 {
		goto bq
	}
	p = cg
br:
	fX = m.G1
	ci = 0
	if base.B2i32(fX == ci)|base.B2i32(ap == ci) != 0 {
		goto bs
	}
	E = ao
bt:
	f0 = m.G1
	if f0 != 0 {
		goto bu
	}
	aX = base.B2i32(o&67108864 == 0)
bv:
	f1 = m.G1
	if f1 == 0 {
		goto bw
	}
	F = E
	aq = o
	aY = aX
bx:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(ap == 1) != 0 {
		goto by
	}
	ar = aq
bz:
	f6 = m.G1
	if f6 != 0 {
		goto bA
	}
	aZ = p + 12
bB:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(ap == 2) != 0 {
		goto bC
	}
	cm = F
bD:
	ga = m.G1
	if ga == 0 {
		goto bE
	}
	cn = cm
	a0 = ar
bF:
	gc = m.G1
	if gc != 0 {
		goto bG
	}
	gd = *(*int32)(unsafe.Add(a, _consts[63]))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+a0&524287*20+16))))
	gf = *(*int32)(unsafe.Add(a, uint32((ge-1)&255<<2+cn+12)))
	co = gf
bH:
	cp = co
bI:
	gg = m.G1
	if gg == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gr = m.G1
	if gr == 1 {
		q = n
		r = f
		s = aU
		t = ak
		x = G
		u = 5
		goto a
	}
	cr = cq
	goto Y
bm:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	fL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fK
	o = fN
	aW = fL
	cg = fM
	goto bn
e:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = a4
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = p
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cq = 0
	goto n
bo:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ap = fU
	goto bp
bq:
	fW = m.G0
	ch = fW - 16
	m.G0 = ch
	p = ch
	goto br
bs:
	m.StepsLeft = b - 1
	fY = Fn6752(m, ao)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		a1 = ao
		a2 = o
		a3 = aW
		a4 = 0
		goto e
	}
	E = fY
	goto bt
bu:
	aX = aW
	goto bv
bw:
	if aX != 0 {
		cn = E
		a0 = o
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	cj = *(*int32)(unsafe.Add(a, _consts[63]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cj+o&524287*20+4)))
	if E != 0 {
		goto bK
	}
	ck = 0
bL:
	F = ck
	aq = f2
	aY = cj
	goto bx
bK:
	ck = E + 12
	goto bL
by:
	m.StepsLeft = b - 1
	f4 = Fn6209(m, aq)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f5 = m.G1
	if f5 == cl {
		a1 = F
		a2 = aq
		a3 = aY
		a4 = cl
		goto e
	}
	ar = f4
	goto bz
bA:
	aZ = aY
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn5738(m, F, ar, aZ)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		a1 = F
		a2 = ar
		a3 = aZ
		a4 = 2
		goto e
	}
	cm = f8
	goto bD
bE:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = gb
	goto bI
bG:
	co = a0
	goto bH
bJ:
	m.G0 = p + 16
	cq = cp
	goto n
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return cs
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bS, bT, bU, bV, bW, j, bX, bY, bZ, b0, b1, b2, b3, e, v int32
	var w, k, aP, aQ, aR, b4, b5, b6, b7, b8, b9, ca, f, cb, cc, ah int32
	var ai, aS, aj, aT, cd, K, aU, ce, A, cf, cg, aV, ch, ci, cj, ck int32
	var aW, cl, aX, cm, aY, aZ, cn, c, L, x, co, B, cp, a0, N, ak int32
	var O, cq, P, Q, al, a1, a2, a3, R, am, an, ao, cr, y, ap, a4 int32
	var a5, a6, aq, cs, ct, a7, a8, cu, a9, ar, S, z, as, l, T, cv int32
	var ba, cw, cx, g, cy, cz, cA, cB, cC, cD, cE, bb, cF, cG, d, bc int32
	var cH, cI, at, cJ, cK, cL, cM, cN, cO, cP, cQ, bd, cR, be, cS, au int32
	var cT, bf, cU, cV, cW, cX, cY, cZ, c0, bg, c1, c2, c3, bh, bi, c4 int32
	var h, c5, C, c6, c7, D, c8, E, c9, da, db, dc, dd, U, de, df int32
	var dg, dh, V, bj, bk, bl, di, dj, dk, dl, dm, dn, do, bm, dp, dq int32
	var bn, bo, bp, bq, dr, br, bs, bt, ds, dt, du, av, bu, aw, ax, ay int32
	var bv, bw, az, dv, bx, dw, dx, dy, dz, dA, dB, dC, dD, W, dE, dF int32
	var dG, by, dH, aA, dI, dJ, X, bz, dK, bA, bB, bC, bD, aB, aC, aD int32
	var dL, dM, dN, dO, dP, bE, bF, aE, F, i, G, H, dQ, dR, aF, dS int32
	var bG, aG, aH, bH, dT, I, dU, dV, Y, dW, dX, dY, dZ, Z, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, aI, d8, d9, ea, eb, ec, ed, ee, bI, ef int32
	var bJ, eg, aJ, eh, bK, ei, ej, ek, el, em, en, eo, bL, ep, eq, er int32
	var es, et, eu, ev, aa, aK, aL, aM, aN, aO, ew, ex, ey, ez, eA, eB int32
	var eC, eD, ab, ac, ad, ae, af, ag, eE, bM, bN, bO, bP, bQ, bR, eF int32
	var eG, eH, n, o, p, q, r, s, t, eI, eJ, eK, eL, eM, eN, u int32
	var eO, eP, eQ int32
	J = 0
	bS = m.G1
	if bS == 2 {
		goto j
	}
	e = l0
	v = l1
	w = l2
	k = l3
	aP = J
	aQ = J
	aR = J
k:
	b4 = m.G1
	if b4 == 2 {
		goto l
	}
	f = J
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	c = aP
	L = aQ
	x = aR
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	B = L
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	R = v
	am = w
	an = B
	ao = x
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	S = R
	z = am
	as = k
	l = an
	T = ao
u:
	cv = m.G1
	ba = 0
	if base.B2i32(cv == ba)|base.B2i32(f == ba) != 0 {
		goto v
	}
	g = as
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	h = S
A:
	c5 = m.G1
	if c5 != 0 {
		goto B
	}
	C = base.B2i32(h == 0)
C:
	c6 = m.G1
	if c6 == 0 {
		goto D
	}
	D = e
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aA = C
G:
	dI = m.G1
	if dI == 0 {
		goto H
	}
	X = D
	bz = aA
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	aB = z
	aC = g
	aD = bz
K:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 3) != 0 {
		goto L
	}
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	bE = aB
	bF = aC
O:
	aE = X
	F = bE
	i = bF
	G = l
	H = aD
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	Z = aE
R:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	aa = Z
	aK = h
	aL = F
	aM = i
	aN = G
	aO = H
V:
	ew = m.G1
	if ew == 0 {
		goto W
	}
X:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
ab:
	ab = aa
	ac = aK
	ad = aL
	ae = aM
	af = aN
	ag = aO
c:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	bM = ab
	bN = ac
	bO = ad
	bP = ae
	bQ = af
	bR = ag
ad:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
af:
	eH = m.G1
	if eH == 0 {
		goto ag
	}
	m.StepsLeft = b
	return
j:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = bX
	v = b3
	w = bY
	k = bZ
	aP = b0
	aQ = b1
	aR = b2
	goto k
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = t
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = s
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return
l:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = ca
	goto m
n:
	cc = m.G0
	ah = cc + -64
	m.G0 = ah
	ai = 0
	aS = *(*int32)(unsafe.Add(a, _consts[42]))
	if aS == ai {
		goto ah
	}
	K = aS
ai:
	if K != 0 {
		goto aj
	}
ak:
	A = K
g:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if cf == 1 {
		goto al
	}
am:
	if A == 0 {
		goto an
	}
	aW = A + 328
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cl
ap:
	aY = A
	aZ = aX
aq:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+16))))
	c = ah
	L = cn & 64
	x = aY
	goto o
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(K+328)))
	aY = ce
	aZ = cm
	goto aq
ah:
	aj = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aj
	if aj == 0 {
		A = ai
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if aT == 0 {
		A = ai
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	K = cd
	goto ai
aj:
	aU = *(*int32)(unsafe.Add(a, _consts[45]))
	ce = base.B2i32(aU == 0)
	if aU == 0 {
		goto ar
	}
	goto ak
al:
	cg = *(*int32)(unsafe.Add(a, _consts[44]))
	aV = cg + 616
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ch != 0 {
		aW = aV
		goto ao
	}
	goto am
an:
	ci = *(*int32)(unsafe.Add(a, _consts[44]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	aX = ck
	goto ap
p:
	if L != 0 {
		bM = e
		bN = v
		bO = w
		bP = k
		bQ = L
		bR = x
		goto ad
	}
	B = base.B2i32(e == 0)
	goto q
r:
	if B != 0 {
		ab = e
		ac = v
		ad = w
		ae = k
		af = B
		ag = x
		goto c
	}
	if e&3 != 0 {
		ab = e
		ac = v
		ad = w
		ae = k
		af = B
		ag = x
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a0 != 0 {
		P = a0
		Q = x
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ak = 0
	if N == ak {
		P = ak
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if O == 0 {
		P = ak
		Q = O
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cq
	Q = O
d:
	al = P + 156
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	a3 = c + 40
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	R = base.B2i32(k == a2)
	am = a3
	an = a1
	ao = Q
	goto s
t:
	if R != 0 {
		aa = e
		aK = R
		aL = am
		aM = k
		aN = an
		aO = ao
		goto V
	}
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	a4 = 12
	a5 = *(*int32)(unsafe.Add(a, uint32(y+a4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(a6+16)))
	cs = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	ct = *(*int32)(unsafe.Add(a, uint32(a6+a4)))
	a7 = base.B2i32(cs != ct)
	if a7 == ap {
		goto as
	}
	a9 = a7
	ar = ap
at:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	S = a9
	z = a5
	as = ar
	l = y
	T = aq
	goto u
as:
	a8 = aq + 48
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = a8
	ar = cu
	goto at
v:
	m.StepsLeft = b - 1
	cw = Fn2867(m, 24600)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		n = e
		o = S
		p = z
		q = as
		r = l
		s = T
		t = 0
		goto a
	}
	g = cw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	goto y
z:
	cA = m.G1
	if cA == 2 {
		goto au
	}
	d = g
	bc = 0
av:
	cH = m.G0
	cI = m.G1
	if cI != 0 {
		goto aw
	}
	at = cH
ax:
	cJ = m.G1
	cK = m.G1
	if cK == 2 {
		goto ay
	}
	bd = 0
az:
	if base.B2i32(cJ == 0)|base.B2i32(bd == 0) != 0 {
		goto aA
	}
	bf = d
aB:
	cU = m.G1
	if cU == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	c4 = m.G1
	if c4 == bi {
		n = e
		o = S
		p = z
		q = g
		r = l
		s = T
		t = bi
		goto a
	}
	h = bh
	goto A
aD:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = d
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	bh = 0
	goto h
au:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(bb)))
	cG = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	d = cF
	bc = cG
	goto av
aw:
	at = bc
	goto ax
ay:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bd = cQ
	goto az
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	switch cR {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	case 3:
		goto aG
	}
	m.StepsLeft = b - 1
	Fn8019(m, 16944970, 16885197, 108, 16836918)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cT = m.G1
	if cT == 1 {
		goto aD
	}
	bf = au
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	m.StepsLeft = b - 1
	Fn8141(m, d)
	a = m.M
	b = m.StepsLeft
	au = -1
	goto e
aG:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = 2
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	au = cS
	goto e
aF:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = 2
	be = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = be
	au = be
	goto e
aC:
	m.G0 = at
	bh = bf
	goto h
B:
	C = T
	goto C
D:
	if C != 0 {
		X = e
		bz = C
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = c7
	goto E
F:
	E = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	V = D
	bj = E
	bk = E
	bl = E
aI:
	di = m.G1
	if di == 2 {
		goto aJ
	}
	bm = E
aK:
	dp = m.G1
	dq = m.G1
	if dq != 0 {
		goto aL
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(V+bn)))
	bp = 16
	bq = bo + bp
	dr = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	ds = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	dt = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if ds == dt {
		goto aM
	}
	av = br
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	aw = dr
	ax = bu
	ay = av
	bv = base.B2i32(av == bu)
aO:
	if bv != 0 {
		goto aP
	}
	bw = 1
aQ:
	az = 0
	dv = m.G1
	if base.B2i32(dv == az)|base.B2i32(bm == az) != 0 {
		goto aR
	}
	bx = az
aS:
	if bx != 0 {
		goto aT
	}
aU:
	dx = m.G1
	if dx == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		n = D
		o = h
		p = z
		q = g
		r = l
		s = C
		t = 2
		goto a
	}
	aA = by
	goto G
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	df = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = de
	bj = dh
	bk = df
	bl = dg
	goto aI
aW:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	by = 0
	goto i
aJ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bm = do
	goto aK
aL:
	aw = bj
	ax = bk
	ay = bl
	bv = E
	goto aO
aM:
	du = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	av = du
	goto aN
aP:
	bw = dp
	goto aQ
aR:
	bx = bw
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn7364(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aW
	}
	goto aU
aV:
	by = aw
	goto i
H:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = D
	F = z
	i = g
	G = dJ
	H = aA
	goto P
J:
	bA = c + 8
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bA
	bB = *(*int32)(unsafe.Add(a, _consts[42]))
	if bB != 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bC
	bD = bC
aY:
	aB = bD
	aC = bA
	aD = 0
	goto K
aX:
	bD = bB
	goto aY
L:
	m.StepsLeft = b - 1
	Fn2868(m, X)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		n = X
		o = h
		p = aB
		q = aC
		r = l
		s = aD
		t = 3
		goto a
	}
	goto M
N:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bE = dP
	bF = dO
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = F
	dR = m.G0
	aF = dR - 16
	m.G0 = aF
	if i == 0 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, _consts[44]))
	if dS != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8128(m, i)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = aF + 16
	dX = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	if h == 0 {
		ab = aE
		ac = h
		ad = F
		ae = i
		af = G
		ag = H
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = dZ
	goto R
aZ:
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	if bG == 0 {
		goto a0
	}
	I = bG
a1:
	if I == 0 {
		Y = I
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, _consts[45]))
	if dU != 0 {
		Y = I
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn2813(m, dV, i)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	dW = Fn2724(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, dW, i)
	a = m.M
	b = m.StepsLeft
	goto f
a0:
	aG = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Y = aH
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bH == 0 {
		Y = aH
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	I = dT
	goto a1
S:
	d1 = m.G1
	if d1 == 2 {
		goto a2
	}
	aI = Z
a3:
	d8 = m.G1
	if d8 == 2 {
		goto a4
	}
	bI = 0
a5:
	ef = m.G1
	if ef == 0 {
		goto a6
	}
	aJ = aI
a7:
	eh = m.G1
	bK = 0
	if base.B2i32(eh == bK)|base.B2i32(bI == bK) != 0 {
		goto a8
	}
a9:
	ej = m.G1
	if ej == 0 {
		goto ba
	}
bb:
	eu = m.G1
	if eu == 1 {
		n = Z
		o = h
		p = F
		q = i
		r = G
		s = H
		t = 4
		goto a
	}
	goto T
a2:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	aI = d7
	goto a3
bc:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bL
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aJ
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bL
	goto bb
a4:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	bI = ee
	goto a5
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(bJ+16))) = H
	eg = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	aJ = eg
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn7931(m, aJ)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ex = *(*int32)(unsafe.Add(a, _consts[42]))
	if ex == 0 {
		goto bd
	}
be:
	goto X
bd:
	ey = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	goto be
Y:
	m.StepsLeft = b - 1
	Fn2868(m, aa)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = aa
		o = aK
		p = aL
		q = aM
		r = aN
		s = aO
		t = 5
		goto a
	}
	goto Z
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	goto ab
ac:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ae:
	m.StepsLeft = b - 1
	Fn2289(m, 16909792, 0)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		n = bM
		o = bN
		p = bO
		q = bP
		r = bQ
		s = bR
		t = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, c, d, ah int32
	var f, k, ai, bd, be, bf, bg, bh, bi, bj, l, bk, bl, aj, bm, ak int32
	var g, bn, al, K, u, am, an, L, ao, N, v, ap, aq, w, O, ar int32
	var bo, n, as, bp, at, au, P, x, av, aw, Q, ax, R, y, ay, az int32
	var z, aA, A, B, S, aB, aC, bq, T, br, aD, bs, U, C, aE, aF int32
	var V, aG, W, D, aH, aI, E, X, aJ, bt, o, p, q, r, aK, aL int32
	var aM, aN, h, bu, aO, aP, aQ, bv, aR, Y, Z, aa, aS, bw, bx, by int32
	var bz, bA, ab, aT, bB, ac, F, bC, aU, aV, ad, bD, aW, bE, bF, aX int32
	var aY, bG, ae, bH, bI, bJ, bK, bL, af, aZ, bM, ag, s, bN, G, bO int32
	var bP, a0, bQ, a1, bR, t, bS, bT, bU, bV, bW, H, I, J, bX, bY int32
	var bZ, b0, b1, b2, i, b3, b4, b5 int32
	_ = bm
	j = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	d = l1
	ah = j
	f = j
	k = j
	ai = j
i:
	bd = m.G1
	if bd == 2 {
		goto j
	}
	l = j
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	aK = d
	aL = ah
	aM = f
	aN = k
	h = ai
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	aR = aK
	Y = aL
	Z = aM
	aa = aN
o:
	aS = aR
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto q
	}
	F = aS
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	ad = F
t:
	bD = m.G1
	aW = 0
	if base.B2i32(bD == aW)|base.B2i32(l == aW) != 0 {
		goto u
	}
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ae = ad
d:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	s = ae
y:
	bN = m.G1
	if bN == 0 {
		goto z
	}
	G = c
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	a1 = G
C:
	bR = m.G1
	if bR == 0 {
		goto a
	}
	t = a1
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
a:
	bW = m.G1
	if bW == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bc
	ah = a8
	f = a9
	k = ba
	ai = bb
	goto i
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = J
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = bj
	goto k
l:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	if uint32(d) <= 8191 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, _consts[68]))
	if n == 0 {
		A = f
		B = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = as
	if as < n {
		goto K
	}
	P = 0 - n
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	av = x - P
	if uint32(x) < uint32(av) {
		goto M
	}
	aw = av
N:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == Q {
		goto O
	}
	ax = Q
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if x != Q {
		goto L
	}
	R = c + 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = y - P
	if uint32(ay) <= uint32(y) {
		goto R
	}
	az = 0
S:
	z = *(*int32)(unsafe.Add(a, uint32(R)))
	if y == z {
		goto T
	}
	aA = z
U:
	*(*int32)(unsafe.Add(a, uint32(R))) = aA
	if y != z {
		goto Q
	}
	A = z
	B = P
e:
	if d == 0 {
		goto V
	}
	S = d
	aB = A
	aC = B
W:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + bq
	T = c + 4
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = S + br
	*(*int32)(unsafe.Add(a, uint32(T))) = aD
	o = aD
	p = T
	q = aB
	r = aC
c:
	aK = o
	aL = p
	aM = q
	aN = r
	h = aj
	goto m
V:
	bs = base.B2i32(d == 0)
	if d == 0 {
		o = d
		p = bs
		q = A
		r = B
		goto c
	}
	U = 0 - d
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = C - U
	if uint32(C) < uint32(aE) {
		goto Y
	}
	aF = aE
Z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == V {
		goto aa
	}
	aG = V
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if C != V {
		goto X
	}
	W = c + 4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	aH = D - U
	if uint32(aH) <= uint32(D) {
		goto ad
	}
	aI = 0
ae:
	E = *(*int32)(unsafe.Add(a, uint32(W)))
	X = base.B2i32(E == D)
	if E == D {
		goto af
	}
	aJ = E
ag:
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	bt = base.B2i32(X == 0)
	if X == 0 {
		goto ac
	}
	o = bt
	p = X
	q = U
	r = E
	goto c
J:
	bm = 18646276
	ak = *(*int32)(unsafe.Add(a, _consts[68]))
	g = ak + d
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	bn = base.B2i32(4294950912 < uint32(g+-8192))
	if 4294950912 < uint32(g+-8192) {
		o = bn
		p = ak
		q = f
		r = k
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = al
	if al < g {
		S = g
		aB = f
		aC = k
		goto W
	}
	K = 0 - g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	am = u - K
	if uint32(u) < uint32(am) {
		goto ai
	}
	an = am
aj:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == L {
		goto ak
	}
	ao = L
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if u != L {
		goto ah
	}
	N = c + 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(N)))
	ap = v - K
	if uint32(ap) <= uint32(v) {
		goto an
	}
	aq = 0
ao:
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	O = base.B2i32(w == v)
	if w == v {
		goto ap
	}
	ar = w
aq:
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	bo = base.B2i32(O == 0)
	if O == 0 {
		goto am
	}
	o = bo
	p = O
	q = K
	r = w
	goto c
ai:
	an = 0
	goto aj
ak:
	ao = an
	goto al
an:
	aq = ap
	goto ao
ap:
	ar = aq
	goto aq
K:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + bp
	at = c + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + n
	A = f
	B = au
	goto e
M:
	aw = 0
	goto N
O:
	ax = aw
	goto P
R:
	az = ay
	goto S
T:
	aA = az
	goto U
Y:
	aF = 0
	goto Z
aa:
	aG = aF
	goto ab
ad:
	aI = aH
	goto ae
af:
	aJ = aI
	goto ag
n:
	if l2 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = c + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = base.B2i32(uint32(aO) <= uint32(aQ))
	if uint32(aO) <= uint32(aQ) {
		goto a
	}
	aR = bv
	Y = aP
	Z = c + 16
	aa = c + 1340
	goto o
q:
	bx = *(*int32)(unsafe.Add(a, _consts[69]))
	if base.B2i32(bx != 0) == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if by&8 != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[44]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+608)))
	if bA != 0 {
		goto a
	}
	ab = 0
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
	if aT == ab {
		ac = ab
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aT+168)))
	if bB != 0 {
		ac = ab
		goto f
	}
	ac = 1
f:
	F = base.B2i32(ac == 0)
	goto r
s:
	if F != 0 {
		ae = F
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = base.B2i32(aU == 0)
	if aU == 0 {
		ae = aV
		goto d
	}
	ad = aV
	goto t
u:
	m.StepsLeft = b - 1
	Fn2772(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		H = c
		I = ad
		J = 0
		goto b
	}
	goto v
w:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = base.B2i32(uint32(aY) < uint32(aX))
	if uint32(aY) < uint32(aX) {
		aS = bG
		goto p
	}
	goto a
x:
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+608)))
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&8 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[69]))
	if base.B2i32(bL != 0) == 0 {
		goto a
	}
	af = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if aZ == af {
		ag = af
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aZ+168)))
	if bM != 0 {
		ag = af
		goto g
	}
	ag = 1
g:
	s = ag
	goto y
z:
	if s != 0 {
		t = c
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	G = h + 8
	goto A
B:
	m.StepsLeft = b - 1
	bP = Fn6378(m, 1811, G)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bQ = m.G1
	if bQ == a0 {
		H = G
		I = s
		J = a0
		goto b
	}
	a1 = bP
	goto C
E:
	m.StepsLeft = b - 1
	Fn2772(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		H = t
		I = s
		J = 2
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn2833(m, t, 512)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = s
		J = 3
		goto b
	}
	goto a
H:
	m.G0 = h + 16
	goto I
}
func Fn2971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ab, ac, ad, ae, af, p, ag, ah, ai, aj, b, C, D, v, ak, al int32
	var am, an, ao, ap, aq, w, ar, E, x, f, as, at, au, av, aw, ax int32
	var F, G, c, q, r, ay, H, y, az, I, aA, aB, g, aC, aD, aE int32
	var aF, aG, aH, J, e, aI, aJ, aK, aL, aM, aN, z, s, aO, A, K int32
	var aP, L, B, aQ, N, aR, aS, h, aT, aU, aV, aW, aX, aY, O, i int32
	var aZ, a0, a1, a2, a3, a4, P, a5, a6, Q, a7, a8, t, R, j, a9 int32
	var ba, bb, bc, bd, S, T, k, be, bf, bg, bh, bi, bj, U, l, bk int32
	var bl, bm, bn, bo, bp, V, n, bq, br, bs, bt, bu, bv, W, o, bw int32
	var bx, by, bz, bA, bB, X, Y, Z, aa, bC, bD, bE, bF, bG, bH, u int32
	var bI, bJ, bK int32
	ab = m.G1
	if ab == 2 {
		goto x
	}
	b = l0
	C = l1
	D = l2
	v = l3
y:
	ak = m.G1
	if ak == 2 {
		goto z
	}
	w = 0
A:
	ar = m.G1
	if ar == 0 {
		goto B
	}
	c = C
	q = D
	r = v
C:
	ay = m.G1
	if q != 0 {
		goto D
	}
	H = 1
E:
	y = 0
	az = m.G1
	if base.B2i32(az == y)|base.B2i32(w == y) != 0 {
		goto F
	}
	I = y
G:
	if I != 0 {
		goto H
	}
I:
	aB = m.G1
	if aB == 0 {
		goto J
	}
	A = q
	K = r
K:
	aP = m.G1
	if aP == 0 {
		goto L
	}
	B = K
M:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto N
	}
a:
	aS = m.G1
	if aS == 0 {
		goto O
	}
P:
	m.StepsLeft = d
	return
x:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = ag
	C = ah
	D = ai
	v = aj
	goto y
l:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Z
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = d
	return
z:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	w = aq
	goto A
B:
	E = 4
	x = *(*int32)(unsafe.Add(a, uint32(v+E)))
	f = *(*int32)(unsafe.Add(a, uint32(b+E)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as&31 != 30 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if at == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	av = *(*int32)(unsafe.Add(a, uint32(au+36)))
	if av == x {
		goto m
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if aw&128 == 0 {
		F = f
		goto Q
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	F = ax
Q:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = F
b:
	G = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = x
	q = base.B2i32(G == 0)
	r = G
	goto C
D:
	H = ay
	goto E
F:
	I = H
	goto G
H:
	m.StepsLeft = d - 1
	Fn6253(m, r, c)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		Y = q
		Z = r
		aa = 0
		goto l
	}
	goto I
J:
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC&31 != 30 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aD == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+36)))
	if aF == c {
		goto n
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aG&128 == 0 {
		J = g
		goto R
	}
n:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	J = aH
R:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = J
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		s = e
		goto d
	}
	if e&3 != 0 {
		s = e
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI&31 != 30 {
		s = e
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aJ == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+36)))
	if aL == c {
		goto o
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aM&128 == 0 {
		z = e
		goto S
	}
o:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	z = aN
S:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	s = z
d:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+78))))
	A = aO & 2
	K = s
	goto K
L:
	if A != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if L == 0 {
		goto a
	}
	B = L
	goto M
N:
	m.StepsLeft = d - 1
	Fn6252(m, B, 1842, c)
	a = m.M
	d = m.StepsLeft
	N = 1
	aR = m.G1
	if aR == N {
		Y = A
		Z = B
		aa = N
		goto l
	}
	goto a
O:
	h = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if aT&31 != 30 {
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aU == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+36)))
	if aW == c {
		goto p
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&128 == 0 {
		O = h
		goto T
	}
p:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	O = aY
T:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ&31 != 30 {
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if a0 == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+36)))
	if a2 == c {
		goto q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if a3&128 == 0 {
		P = i
		goto U
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	P = a4
U:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = P
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+77))))
	if a5 == 1 {
		goto V
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be&31 != 30 {
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bf == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	if bh == c {
		goto s
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bi&128 == 0 {
		U = k
		goto W
	}
s:
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	U = bj
W:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = U
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk&31 != 30 {
		goto h
	}
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bl == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+36)))
	if bn == c {
		goto t
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bo&128 == 0 {
		V = l
		goto X
	}
t:
	bp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	V = bp
X:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = V
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if bq&31 != 30 {
		goto i
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if br == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n&-65536)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+36)))
	if bt == c {
		goto u
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bu&128 == 0 {
		W = n
		goto Y
	}
u:
	bv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	W = bv
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
i:
	o = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if o == 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if bw&31 != 30 {
		goto j
	}
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bx == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+36)))
	if bz == c {
		goto v
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bA&128 == 0 {
		X = o
		goto Z
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	X = bB
Z:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = X
j:
	goto P
V:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+72))))
	Q = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	t = a7
	R = a6 + Q
aa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if j == 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9&31 != 30 {
		goto k
	}
	if a8&Q == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+36)))
	if bb == c {
		goto w
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bc&128 == 0 {
		S = j
		goto ab
	}
w:
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	S = bd
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = S
k:
	T = R - 1
	if T != 0 {
		t = t + 4
		R = T
		goto aa
	}
	goto r
	goto r
}
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bA, bB, bC, bD, bE, z, bF, bG, bH, bI, n, ad, aJ, ae, bJ int32
	var bK, bL, bM, bN, bO, bP, A, bQ, bR, af, j, bS, aK, ag, bT, bU int32
	var bV, bW, bX, ah, bY, bZ, b0, d, aL, aM, b1, b2, b3, b4, b5, b6 int32
	var b7, o, b8, b9, aN, B, k, ca, cb, cc, p, cd, aO, ce, aP, cf int32
	var cg, ai, ch, q, ci, aQ, cj, aR, ck, aj, cl, C, cm, cn, co, aS int32
	var cp, cq, aT, D, aU, cr, cs, ct, aV, cu, E, F, G, cv, cw, cx int32
	var cy, cz, cA, ak, cB, cC, cD, aW, cE, al, cF, aX, cG, aY, H, I int32
	var cH, cI, aZ, cJ, r, cK, cL, am, cM, cN, cO, cP, cQ, cR, h, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, an, a0, s, a1, J, ao, ap, K, c0 int32
	var c1, c2, c3, c4, c5, c6, t, c7, a2, a3, aq, c, c8, a4, c9, da int32
	var L, db, a5, a6, dc, ar, N, O, dd, de, P, u, v, w, x, df int32
	var a7, dg, dh, di, y, as, a8, a9, at, dj, ba, Q, R, dk, dl, dm int32
	var au, dn, do, dp, dq, dr, bb, ds, dt, bc, bd, du, dv, dw, dx, dy int32
	var dz, dA, be, dB, dC, S, dD, av, bf, dE, dF, aw, ax, T, dG, bg int32
	var dH, dI, ay, dJ, bh, dK, dL, bi, U, dM, dN, dO, dP, dQ, dR, dS int32
	var bj, dT, dU, dV, az, dW, bk, f, dX, dY, aA, bl, bm, dZ, d0, aB int32
	var aC, l, bn, bo, V, aD, bp, e, bq, br, bs, bt, d1, bu, bv, bw int32
	var d2, aE, aF, d3, d4, d5, bx, d6, W, X, Y, Z, aa, ab, d7, d8 int32
	var d9, ea, eb, ec, i, ed, ee, ef, by, eg, bz, eh, aG, aH, aI, ei int32
	var ej, ek, el, em, en, ac, eo, ep, eq int32
	g = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	n = l0
	ad = l1
	aJ = g
	ae = g
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	A = g
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	j = aJ
q:
	bS = m.G1
	aK = 0
	if base.B2i32(bS == aK)|base.B2i32(A == aK) != 0 {
		goto r
	}
	al = n
s:
	cF = m.G1
	if cF == 0 {
		goto t
	}
	H = al
	I = ae
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	r = H
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	am = I
y:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(A == 2) != 0 {
		goto z
	}
	bz = r
A:
	eh = m.G1
	if eh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = bF
	ad = bI
	aJ = bG
	ae = bH
	goto m
c:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aI
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	A = bP
	goto o
p:
	bR = m.G0
	af = bR - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = n
	j = af
	goto q
r:
	ag = 0
	bT = m.G1
	if bT == 2 {
		goto C
	}
	d = n
	aL = ag
	aM = ag
D:
	b1 = m.G1
	if b1 == 2 {
		goto E
	}
	o = ag
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	B = aL
	k = aM
H:
	ca = m.G1
	if ca == 0 {
		goto I
	}
	p = B
J:
	cd = m.G1
	if p != 0 {
		goto K
	}
	aO = 1
L:
	if aO != 0 {
		goto M
	}
	q = p
N:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(o == 1) != 0 {
		goto O
	}
	aj = d
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	C = aj
R:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 2) != 0 {
		goto S
	}
	aS = C
T:
	cp = m.G1
	if cp == 0 {
		goto U
	}
	aT = aS
V:
	D = aT
	aU = q
W:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	aV = D
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = m.G1
	if cE == 1 {
		aG = n
		aH = ae
		aI = 0
		goto c
	}
	al = aW
	goto s
C:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d = bY
	aL = b0
	aM = bZ
	goto D
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = G
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = E
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aW = 0
	goto f
E:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	o = b7
	goto F
G:
	b9 = m.G0
	aN = b9 - 16
	m.G0 = aN
	B = base.B2i32(d == 0)
	k = aN
	goto H
I:
	if B != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&31 == 5 {
		D = d
		aU = B
		goto W
	}
g:
	cc = *(*int32)(unsafe.Add(a, _consts[71]))
	p = cc
	goto J
K:
	aO = cd
	goto L
M:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(o == aP) != 0 {
		goto aa
	}
	ai = p
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
ad:
	q = ai
	goto N
aa:
	m.StepsLeft = b - 1
	cf = Fn6212(m, 16841439, 7)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = d
		F = p
		G = 0
		goto a
	}
	ai = cf
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[71])) = ai
	goto ad
O:
	aQ = 0
	m.StepsLeft = b - 1
	cj = Fn7037(m, d, q, aQ, aQ, d)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		E = d
		F = q
		G = aR
		goto a
	}
	aj = cj
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	C = k + 12
	goto R
S:
	m.StepsLeft = b - 1
	cn = Fn5880(m, C)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		E = C
		F = q
		G = 2
		goto a
	}
	aS = cn
	goto T
U:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = cq
	goto V
X:
	m.StepsLeft = b - 1
	cs = Fn2559(m, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		E = D
		F = aU
		G = 3
		goto a
	}
	aV = cs
	goto Y
Z:
	m.G0 = k + 16
	aW = aV
	goto f
t:
	aX = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX))) = al
	cG = *(*int32)(unsafe.Add(a, _consts[72]))
	aY = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	H = cG
	I = aY
	goto u
v:
	m.StepsLeft = b - 1
	cI = Fn2735(m, I, H, 11, 1610612736, 0, 16)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		aG = H
		aH = I
		aI = aZ
		goto c
	}
	r = cI
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = cL
	goto y
z:
	cN = m.G1
	if cN == 2 {
		goto ae
	}
	an = 0
	a0 = g
	s = ad
	a1 = g
	J = g
	ao = r
	ap = am
	K = g
af:
	c0 = m.G1
	if c0 == 2 {
		goto ag
	}
	t = g
ah:
	c7 = m.G1
	if c7 == 0 {
		goto ai
	}
	aq = a0
	c = a1
aj:
	c8 = m.G1
	a4 = 0
	if base.B2i32(c8 == a4)|base.B2i32(t == a4) != 0 {
		goto ak
	}
	L = an
al:
	db = m.G1
	if db == 0 {
		goto am
	}
	N = aq
	O = s
an:
	dd = m.G1
	if dd == 0 {
		goto ao
	}
	P = L
	u = N
	v = O
	w = J
	x = K
ap:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(t == 1) != 0 {
		goto aq
	}
ar:
	dh = m.G1
	if dh == 0 {
		goto as
	}
	y = P
	as = u
	a8 = v
	a9 = w
	at = x
at:
	dj = m.G1
	if dj == 0 {
		goto au
	}
	Q = a8
	R = a9
av:
	dk = m.G1
	if dk|Q == 0 {
		goto aw
	}
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(t == 2) != 0 {
		goto ax
	}
	bk = as
ay:
	f = bk
az:
	dX = m.G1
	if dX == 0 {
		goto aA
	}
	bp = Q
aB:
	e = y
	bq = f
	br = bp
	bs = R
	bt = at
aC:
	d1 = m.G1
	if d1 == 0 {
		goto aD
	}
	aE = bq
	aF = br
aE:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(t == 3) != 0 {
		goto aF
	}
	bx = e
aG:
	d6 = m.G1
	if d6 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eg = m.G1
	if eg == 1 {
		aG = r
		aH = am
		aI = 2
		goto c
	}
	bz = by
	goto A
ae:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 32
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = cZ
	a0 = cU
	s = cT
	a1 = cV
	J = cW
	ao = cS
	ap = cY
	K = cX
	goto af
b:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ab
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aa
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 32
	by = 0
	goto h
ag:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	t = c6
	goto ah
ai:
	a2 = m.G0
	a3 = a2 - 32
	m.G0 = a3
	aq = a2
	c = a3
	goto aj
ak:
	m.StepsLeft = b - 1
	c9 = Fn3337(m, s)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		W = an
		X = aq
		Y = s
		Z = J
		aa = K
		ab = 0
		goto b
	}
	L = c9
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	a5 = 58
	m.StepsLeft = b - 1
	a6 = Fn8114(m, s, a5)
	a = m.M
	b = m.StepsLeft
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if dc == a5 {
		goto aI
	}
	ar = 0
aJ:
	N = base.B2i32(ar == 0)
	O = ar
	goto an
aI:
	ar = a6
	goto aJ
ao:
	if N != 0 {
		y = L
		as = N
		a8 = O
		a9 = J
		at = K
		goto at
	}
	de = *(*int32)(unsafe.Add(a, _consts[41]))
	P = c + 16
	u = de
	v = O + 1
	w = c + 28
	x = c + 12
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3339(m, v, u, x, P, w)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dg = m.G1
	if dg == a7 {
		W = P
		X = u
		Y = v
		Z = w
		aa = x
		ab = a7
		goto b
	}
	goto ar
as:
	di = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = di
	bq = u
	br = v
	bs = w
	bt = x
	goto aC
au:
	ba = y & 4
	Q = base.B2i32(ba == 0)
	R = ba
	goto av
aw:
	dl = *(*int32)(unsafe.Add(a, _consts[39]))
	f = dl
	goto az
ax:
	au = 0
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	bc = au
	bd = au
aL:
	du = m.G1
	if du == 2 {
		goto aM
	}
	be = au
aN:
	dB = m.G1
	if dB == 0 {
		goto aO
	}
	S = bd
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	ax = bc
	T = S
aR:
	dG = m.G1
	bg = 0
	if base.B2i32(dG == bg)|base.B2i32(be == bg) != 0 {
		goto aS
	}
	ay = ax
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	bi = T
aV:
	U = bi
d:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dW = m.G1
	if dW == 1 {
		W = y
		X = as
		Y = Q
		Z = R
		aa = at
		ab = 2
		goto b
	}
	bk = az
	goto ay
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)))
	dt = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = dt
	bd = ds
	goto aL
aX:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = T
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ax
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 8
	az = 0
	goto e
aM:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	be = dA
	goto aN
aO:
	dC = *(*int32)(unsafe.Add(a, _consts[20]))
	S = dC
	goto aP
aQ:
	if S != 0 {
		U = S
		goto d
	}
	av = *(*int32)(unsafe.Add(a, _consts[21]))
	if !(0 <= av) {
		ax = av
		T = 0
		goto aR
	}
	bf = av & 16777215
	dE = *(*int32)(unsafe.Add(a, _consts[22]))
	if bf < dE {
		goto aY
	}
	aw = 0
aZ:
	*(*int32)(unsafe.Add(a, _consts[20])) = aw
	az = aw
	goto e
aY:
	dF = *(*int32)(unsafe.Add(a, uint32(bf<<4)+uint32(_consts[23])))
	aw = dF
	goto aZ
aS:
	m.StepsLeft = b - 1
	dH = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aX
	}
	ay = dH
	goto aT
aU:
	if ay < 0 {
		U = T
		goto d
	}
	bh = ay & 16777215
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	if dK <= bh {
		U = 0
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bh<<4)+uint32(_consts[23])))
	bi = dL
	goto aV
aW:
	az = U
	goto e
aA:
	dY = *(*int32)(unsafe.Add(a, _consts[39]))
	if f == dY {
		goto a0
	}
	aA = *(*int32)(unsafe.Add(a, _consts[73]))
	if aA != 0 {
		aC = aA
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, _consts[74]))
	if bl < 0 {
		aC = aA
		goto i
	}
	bm = bl & 16777215
	dZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if bm < dZ {
		goto a1
	}
	aB = 0
a2:
	*(*int32)(unsafe.Add(a, _consts[73])) = aB
	aC = aB
i:
	l = aC
a3:
	switch l {
	case 0, 2:
		goto j
	default:
	}
	if y&1048576 != 0 {
		V = l
		aD = f
		goto k
	}
	if f == l {
		goto j
	}
	V = l
	aD = f
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	bp = V
	goto aB
j:
	if f == l {
		goto a4
	}
	bn = 0
a5:
	if R != 0 {
		goto a6
	}
	bo = bn
a7:
	V = bo
	aD = 0
	goto k
a0:
	l = 0
	goto a3
a1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[23])))
	aB = d0
	goto a2
a4:
	bn = f
	goto a5
a6:
	bo = f
	goto a7
aD:
	if e&5 == 1 {
		goto a8
	}
	bu = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	bv = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	bw = e << 4
	d2 = *(*int32)(unsafe.Add(a, uint32(e&3<<(uint(bv)%32))+uint32(_consts[75])))
	aE = c + 12
	aF = d2 | (bw&16384 | (e<<5&4096 | (bw&32768 | int32(uint32(e)>>6)&1)))
	goto aE
a8:
	bu = int32(uint32(e)>>4) & 256
	goto a9
aF:
	m.StepsLeft = b - 1
	d4 = Fn3344(m, ao, ap, aF, e, aE, 438)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		W = e
		X = aE
		Y = aF
		Z = bs
		aa = bt
		ab = 3
		goto b
	}
	bx = d4
	goto aG
aH:
	m.G0 = c + 32
	by = bx
	goto h
B:
	m.G0 = j + 16
	m.StepsLeft = b
	return bz
}
func Fn3411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cH, cI, cJ, cK, cL, z, cM, cN, cO, cP, cQ, cR, A, p, bw int32
	var bx, av, k, cS, cT, cU, cV, cW, cX, cY, d, cZ, c0, aw, W, l int32
	var c1, by, bz, bA, ax, ay, c2, bB, az, c3, c4, c5, c6, c7, aA, c8 int32
	var c9, da, q, bC, aB, db, dc, dd, de, df, dg, dh, aC, di, dj, bD int32
	var bE, dk, aD, aE, dl, bF, aF, dm, dn, w, do, aG, dp, dq, dr, ds int32
	var bG, dt, bH, bI, du, bJ, bK, bL, dv, dw, dx, dy, dz, dA, aH, dB int32
	var dC, dD, aI, dE, aJ, dF, c, bM, dG, bN, X, B, dH, Y, s, aK int32
	var aL, H, I, x, dI, bO, dJ, bP, dK, dL, J, bQ, bR, n, aM, dM int32
	var bS, dN, dO, dP, dQ, dR, dS, dT, o, dU, dV, dW, dX, dY, dZ, d0 int32
	var C, d1, aN, d2, d3, d4, d5, d6, bT, bU, aO, d7, bV, bW, d8, d9 int32
	var ea, eb, Z, ec, bX, ed, ee, aP, ef, eg, eh, ei, aa, ej, ek, el int32
	var bY, em, en, aQ, eo, ep, eq, K, L, er, es, et, eu, ev, bZ, ew int32
	var ex, ey, ez, eA, eB, eC, eD, ab, eE, b0, eF, N, eG, eH, eI, eJ int32
	var eK, O, eL, eM, eN, eO, eP, P, D, b1, b2, aR, eQ, eR, eS, eT int32
	var eU, eV, eW, ac, eX, eY, b3, eZ, e0, aS, t, e1, ad, e2, b4, e3 int32
	var e4, ae, e5, e6, af, e7, e8, b5, e9, aT, fa, fb, fc, aU, aV, aW int32
	var fd, b6, fe, ff, fg, aX, aY, aZ, a0, a1, fh, fi, fj, fk, fl, fm int32
	var Q, fn, fo, fp, fq, fr, ag, ah, u, fs, ft, fu, ai, fv, fw, v int32
	var fx, fy, fz, r, fA, fB, b7, aj, b8, b9, fC, fD, fE, fF, fG, fH int32
	var ca, fI, fJ, a2, a3, fK, fL, fM, fN, fO, fP, fQ, fR, cb, fS, fT int32
	var fU, fV, fW, fX, fY, cc, fZ, f0, f1, f2, f3, ak, f4, cd, ce, f5 int32
	var a4, f6, f7, f8, f9, ga, a5, gb, gc, gd, R, cf, cg, ge, gf, gg int32
	var gh, gi, gj, gk, ch, gl, ci, gm, al, am, gn, cj, a6, gp, gq, y int32
	var gr, a7, ck, gs, cl, cm, gt, gu, gv, gw, gx, gy, a8, gz, gA, gB int32
	var cn, gC, co, cp, a9, gD, cq, ba, bb, bc, bd, gE, gF, an, gG, gH int32
	var gI, E, S, T, U, V, gJ, gK, gL, cr, be, bf, bg, bh, gM, gN int32
	var ao, gO, gP, gQ, bi, ap, aq, ar, as, gR, bj, gS, gT, gU, gV, gW int32
	var cs, gX, gY, ct, cu, gZ, g0, g1, g2, g3, g4, g5, cv, g6, g7, bk int32
	var cw, bl, bm, g8, cx, g9, ha, hb, hc, hd, he, hf, hg, cy, hh, hi int32
	var hj, hk, hl, hm, at, hn, ho, hp, bn, cz, cA, cB, cC, hq, hr, hs int32
	var bo, bp, ht, hu, hv, hw, hx, hy, bq, hz, hA, hB, au, br, bs, hC int32
	var hD, hE, hF, hG, hH, hI, bt, hJ, cD, hK, hL, bu, hM, cE, hN, hO int32
	var cF, cG, hP, hQ, hR, hS, hT, hU, bv, hV, hW, hX, hY, hZ, e, f int32
	var g, h, i, j, h0, h1, h2, h3, h4, h5, F, h6, h7, h8 int32
	_ = fe
	G = 0
	cH = m.G1
	if cH == 2 {
		goto q
	}
	A = l0
	p = l1
	bw = G
	bx = G
	av = G
	k = G
r:
	cS = m.G1
	if cS == 2 {
		goto s
	}
	d = G
t:
	cZ = m.G1
	if cZ == 0 {
		goto u
	}
	W = bw
	l = bx
v:
	c1 = m.G1
	if c1 == 0 {
		goto w
	}
	ay = W
x:
	c2 = m.G1
	bB = 0
	if base.B2i32(c2 == bB)|base.B2i32(d == bB) != 0 {
		goto y
	}
	aJ = p
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
B:
	c = aJ
	bM = ay
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	X = bM
	B = av
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	H = A
	I = X
	x = B
G:
	dI = m.G1
	if I != 0 {
		goto H
	}
	bO = 1
I:
	if bO != 0 {
		goto J
	}
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	n = H
	aM = I
M:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 2) != 0 {
		goto N
	}
O:
	eC = m.G1
	if eC == 0 {
		goto P
	}
	ab = aM
Q:
	eE = m.G1
	if ab != 0 {
		goto R
	}
	b0 = 1
S:
	if b0 != 0 {
		goto T
	}
U:
	fr = m.G1
	if fr == 0 {
		goto V
	}
	ag = ab
	ah = x
	u = k
W:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(d == 4) != 0 {
		goto X
	}
	ai = ag
Y:
	fv = m.G1
	if fv == 0 {
		goto Z
	}
	v = ah
aa:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(d == 5) != 0 {
		goto ab
	}
	r = ai
ac:
	fA = m.G1
	fB = m.G1
	if fB != 0 {
		goto ad
	}
	if r < 0 {
		bn = n
		cz = c
		cA = r
		cB = v
		cC = u
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+280))
	aj = b7
	b8 = base.B2i32(b7 == 0)
af:
	if b8 != 0 {
		goto ag
	}
	b9 = 1
ah:
	if b9 != 0 {
		goto ai
	}
aj:
	f3 = m.G1
	if f3 == 0 {
		goto ak
	}
	ak = aj
al:
	f4 = m.G1
	if f4|ak == 0 {
		goto am
	}
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto an
	}
	co = c
ao:
	cp = ak
	a9 = co
ap:
	gD = m.G1
	if gD == 0 {
		goto aq
	}
	cq = cp
	ba = a9
	bb = r
	bc = v
	bd = u
ar:
	gE = m.G1
	if gE == 0 {
		goto as
	}
	an = cq
at:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
av:
	gI = m.G1
	if gI == 0 {
		goto aw
	}
	E = an
	S = ba
	T = bb
	U = bc
	V = bd
c:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 9) != 0 {
		goto ax
	}
ay:
	gL = m.G1
	if gL == 0 {
		goto az
	}
	cr = E
	be = S
	bf = T
	bg = U
	bh = V
aA:
	gM = m.G1
	if gM == 0 {
		goto aB
	}
	ao = cr
aC:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gQ = m.G1
	if gQ == 0 {
		goto aF
	}
	bi = ao
	ap = be
	aq = bf
	ar = bg
	as = bh
aG:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
aI:
	hl = m.G1
	if hl == 0 {
		goto aJ
	}
	at = bi
aK:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 12) != 0 {
		goto aL
	}
aM:
	hp = m.G1
	if hp == 0 {
		goto aN
	}
	bn = at
	cz = ap
	cA = aq
	cB = ar
	cC = as
ae:
	hq = m.G1
	if hq == 0 {
		goto aO
	}
	bo = bn
	bp = cz
aP:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(d == 13) != 0 {
		goto aQ
	}
aR:
	hZ = m.G1
	if hZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 24
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cM
	p = cR
	bw = cN
	bx = cO
	av = cP
	k = cQ
	goto r
a:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = j
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(F))) = e
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 24
	m.StepsLeft = b
	return 0
s:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	d = cY
	goto t
u:
	c0 = m.G0
	aw = c0 - 288
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+284)) = p
	W = base.B2i32(p == 0)
	l = aw
	goto v
w:
	if W != 0 {
		ax = W
		goto g
	}
	by = p & 3
	if by != 0 {
		ax = by
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = base.B2i32(bz&31 == 5)
	if bz&31 == 5 {
		c = p
		bM = bA
		goto C
	}
	ax = bA
g:
	ay = ax
	goto x
y:
	az = 0
	c3 = m.G1
	if c3 == 2 {
		goto aT
	}
	q = p
	bC = az
	aB = az
aU:
	db = m.G1
	if db == 2 {
		goto aV
	}
	aC = az
aW:
	di = m.G1
	if di == 0 {
		goto aX
	}
	aE = bC
aY:
	dl = m.G1
	bF = 0
	if base.B2i32(dl == bF)|base.B2i32(aC == bF) != 0 {
		goto aZ
	}
	w = aE
a0:
	do = m.G1
	if do != 0 {
		goto a1
	}
	aG = base.B2i32(w == 0)
a2:
	dp = m.G1
	if dp == 0 {
		goto a3
	}
a4:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto a5
	}
	bH = w
a6:
	bI = bH
a7:
	du = m.G1
	if du == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		e = A
		f = p
		g = ay
		h = av
		i = k
		j = 0
		goto a
	}
	aJ = aI
	goto z
aT:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	q = c8
	bC = da
	aB = c9
	goto aU
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = bL
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = q
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bK
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	aI = 0
	goto d
aV:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto aW
aX:
	dj = base.B2i32(q == 0)
	if q == 0 {
		aD = dj
		goto e
	}
	bD = q & 3
	if bD != 0 {
		aD = bD
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bE&31 != 5)
	if bE&31 != 5 {
		aD = dk
		goto e
	}
	aI = q
	goto d
e:
	aE = aD
	goto aY
aZ:
	aF = 0
	m.StepsLeft = b - 1
	dm = Fn6899(m, q, 3473, aF, aF)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bJ = aE
		bK = aB
		bL = aF
		goto h
	}
	w = dm
	goto a0
a1:
	aG = aB
	goto a2
a3:
	if aG != 0 {
		goto i
	}
	if w&3 != 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(w)))
	if dq&31 == 5 {
		bI = w
		goto a7
	}
i:
	goto a4
a5:
	m.StepsLeft = b - 1
	ds = Fn4346(m, q)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dt = m.G1
	if dt == bG {
		bJ = w
		bK = aG
		bL = bG
		goto h
	}
	bH = ds
	goto a6
a8:
	aI = bI
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l)+284)) = aJ
	goto B
D:
	bN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	X = bN
	B = base.B2i32(bN == 0)
	goto E
F:
	if B != 0 {
		cq = A
		ba = c
		bb = X
		bc = B
		bd = k
		goto ar
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X - -64)))
	if Y != 0 {
		goto a9
	}
	s = A
ba:
	if s == 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	if s&3 != 0 {
		E = s
		S = c
		T = Y
		U = B
		V = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = aK & 2048
	if aL != 0 {
		E = s
		S = c
		T = aK
		U = aL
		V = k
		goto c
	}
	H = s
	I = base.B2i32(aK&16415 != 16389)
	x = aL
	goto G
a9:
	s = Y
	goto ba
H:
	bO = dI
	goto I
J:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 1) != 0 {
		goto bb
	}
bc:
	goto K
bb:
	m.StepsLeft = b - 1
	Fn5838(m, H)
	a = m.M
	b = m.StepsLeft
	bP = 1
	dK = m.G1
	if dK == bP {
		e = H
		f = c
		g = I
		h = x
		i = k
		j = bP
		goto a
	}
	goto bc
L:
	J = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if J == 0 {
		cr = J
		be = c
		bf = I
		bg = x
		bh = k
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bR = base.B2i32(bQ < 0)
	if bQ < 0 {
		bi = J
		ap = c
		aq = bR
		ar = x
		as = k
		goto aG
	}
	n = J
	aM = bR
	goto M
N:
	bS = 0
	dN = m.G1
	if dN == 2 {
		goto bd
	}
	o = n
be:
	dU = m.G1
	if dU == 2 {
		goto bf
	}
	C = bS
bg:
	d1 = m.G1
	if d1 != 0 {
		goto bh
	}
	aN = base.B2i32(o == 0)
bi:
	d2 = m.G1
	d3 = m.G1
	if d3 != 0 {
		goto bj
	}
	if aN != 0 {
		goto bk
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if d4 < 0 {
		aP = o
		goto bl
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if d5&2 == 0 {
		bY = o
		goto bm
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+56)))
	bT = base.B2i32(d6 == 0)
bn:
	if bT != 0 {
		goto bo
	}
	bU = 1
bp:
	aO = 0
	d7 = m.G1
	if base.B2i32(d7 == aO)|base.B2i32(C == aO) != 0 {
		goto bq
	}
	bV = aO
br:
	if bV != 0 {
		goto bs
	}
bt:
	d9 = m.G1
	if d9 == 0 {
		goto j
	}
bk:
	ea = m.G1
	if ea == 0 {
		goto bu
	}
	Z = o
bv:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(C == 1) != 0 {
		goto bw
	}
bx:
	ee = m.G1
	if ee == 0 {
		goto by
	}
	aP = Z
bl:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(C == 2) != 0 {
		goto bz
	}
bA:
	eh = m.G1
	if eh == 0 {
		goto bB
	}
	aa = aP
bC:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(C == 3) != 0 {
		goto bD
	}
bE:
	el = m.G1
	if el == 0 {
		goto bF
	}
	bY = aa
bm:
	em = m.G1
	if em == 0 {
		goto bG
	}
	aQ = bY
bH:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(C == 4) != 0 {
		goto bI
	}
bJ:
	eq = m.G1
	if eq == 0 {
		goto bK
	}
j:
	eB = m.G1
	if eB == 1 {
		e = n
		f = c
		g = aM
		h = x
		i = k
		j = 2
		goto a
	}
	goto O
bd:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	o = dT
	goto be
b:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = L
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bZ
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = K
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bZ
	goto j
bf:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	C = d0
	goto bg
bh:
	aN = bS
	goto bi
bj:
	bT = aN
	goto bn
bo:
	bU = d2
	goto bp
bq:
	bV = bU
	goto br
bs:
	bW = 1
	m.StepsLeft = b - 1
	Fn3296(m, o, bW)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bW {
		K = o
		L = 0
		goto b
	}
	goto bt
bu:
	eb = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = eb
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn2269(m, Z, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	bX = 1
	ed = m.G1
	if ed == bX {
		K = Z
		L = bX
		goto b
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	Fn6361(m)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		K = aP
		L = 2
		goto b
	}
	goto bA
bB:
	ei = *(*int32)(unsafe.Add(a, _consts[16]))
	aa = ei
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2269(m, aa, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		K = aa
		L = 3
		goto b
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	en = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = en
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2269(m, aQ, 16843737, 0)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		K = aQ
		L = 4
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	eD = *(*int32)(unsafe.Add(a, uint32(n+40)))
	ab = base.B2i32(eD == 0)
	goto Q
R:
	b0 = eE
	goto S
T:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(d == 3) != 0 {
		goto bL
	}
bM:
	goto U
bL:
	N = 0
	eG = m.G1
	if eG == 2 {
		goto bN
	}
	P = 16897147
	D = N
	b1 = N
	b2 = N
	aR = N
bO:
	eQ = m.G1
	if eQ == 2 {
		goto bP
	}
	ac = N
bQ:
	eX = m.G1
	if eX == 0 {
		goto bR
	}
	aS = b1
	t = b2
bS:
	e1 = m.G1
	if e1 == 0 {
		goto bT
	}
	ad = aS
bU:
	e2 = m.G1
	b4 = 0
	if base.B2i32(e2 == b4)|base.B2i32(ac == b4) != 0 {
		goto bV
	}
	ae = ad
bW:
	e5 = m.G1
	if e5 == 0 {
		goto bX
	}
	af = aR
bY:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(ac == 1) != 0 {
		goto bZ
	}
	aT = D
b0:
	fa = m.G1
	if fa == 0 {
		goto b1
	}
	aU = P
	aV = aT
	aW = ae
b2:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(ac == 2) != 0 {
		goto b3
	}
k:
	fg = m.G1
	if fg == 0 {
		goto b4
	}
l:
	fq = m.G1
	if fq == 1 {
		e = n
		f = c
		g = ab
		h = x
		i = k
		j = 3
		goto a
	}
	goto bM
bN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(O)))
	eM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = eL
	D = eP
	b1 = eM
	b2 = eN
	aR = eO
	goto bO
f:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = a1
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = a0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 20
	goto l
bP:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ac = eW
	goto bQ
bR:
	eY = m.G0
	b3 = eY - 16
	m.G0 = b3
	m.StepsLeft = b - 1
	eZ = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aS = base.B2i32(e0 == 2)
	t = b3
	goto bS
bT:
	if aS != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = D
	ad = t + 8
	goto bU
bV:
	m.StepsLeft = b - 1
	e3 = Fn7102(m, ad)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aX = P
		aY = D
		aZ = ad
		a0 = aR
		a1 = 0
		goto f
	}
	ae = e3
	goto bW
bX:
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	af = e6
	goto bY
bZ:
	m.StepsLeft = b - 1
	e8 = Fn2276(m, 0, ae, af, P, D)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	e9 = m.G1
	if e9 == b5 {
		aX = P
		aY = D
		aZ = ae
		a0 = af
		a1 = b5
		goto f
	}
	aT = e8
	goto b0
b1:
	fb = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aT
	fc = *(*int32)(unsafe.Add(a, _consts[77]))
	aU = fb
	aV = fc
	aW = t + 12
	goto b2
b3:
	b6 = 1
	m.StepsLeft = b - 1
	fe = Fn6986(m, aU, aV, b6, aW)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == b6 {
		aX = aU
		aY = aV
		aZ = aW
		a0 = af
		a1 = 2
		goto f
	}
	goto k
b4:
	m.G0 = t + 16
	goto l
V:
	ag = l + 16
	ah = l + 276
	u = l + 280
	goto W
X:
	m.StepsLeft = b - 1
	ft = Fn5853(m, c, ag, 256, ah, u)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		e = n
		f = c
		g = ag
		h = ah
		i = u
		j = 4
		goto a
	}
	ai = ft
	goto Y
Z:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+276))
	v = fw
	goto aa
ab:
	m.StepsLeft = b - 1
	fy = Fn3531(m, n, ai, v)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		e = n
		f = c
		g = ai
		h = v
		i = u
		j = 5
		goto a
	}
	r = fy
	goto ac
ad:
	aj = n
	b8 = v
	goto af
ag:
	b9 = fA
	goto ah
ai:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(d == 6) != 0 {
		goto b5
	}
b6:
	goto aj
b5:
	fD = m.G1
	if fD == 2 {
		goto b7
	}
	a2 = c
	a3 = aj
b8:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto b9
	}
	cb = 0
ca:
	if base.B2i32(fK == 0)|base.B2i32(cb == 0) != 0 {
		goto cb
	}
m:
	f2 = m.G1
	if f2 == 1 {
		e = aj
		f = c
		g = r
		h = v
		i = u
		j = 6
		goto a
	}
	goto b6
b7:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 8
	fH = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ca)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a2 = fI
	a3 = fJ
	goto b8
cc:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a2
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = a3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	goto m
b9:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cb = fR
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5852(m, a2, a3)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto cc
	}
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l + 284
	ak = base.B2i32(1073741823 < uint32(r))
	goto al
am:
	cd = 1
	ce = r << (uint(cd) % 32)
	cp = ce
	a9 = ce | cd
	goto ap
an:
	a4 = 0
	f6 = m.G1
	if f6 == 2 {
		goto cd
	}
	R = r
	cf = a4
	cg = a4
ce:
	ge = m.G1
	if ge == 2 {
		goto cf
	}
	ch = a4
cg:
	gl = m.G1
	if gl == 0 {
		goto ch
	}
	al = cf
	am = cg
ci:
	gn = m.G1
	cj = 0
	if base.B2i32(gn == cj)|base.B2i32(ch == cj) != 0 {
		goto cj
	}
	y = al
ck:
	gr = m.G1
	if gr == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gC = m.G1
	if gC == 1 {
		e = ak
		f = c
		g = r
		h = v
		i = u
		j = 7
		goto a
	}
	co = cn
	goto ao
cd:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	gc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	R = gb
	cf = gc
	cg = gd
	goto ce
cm:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = am
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 12
	cn = 0
	goto n
cf:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	ch = gk
	goto cg
ch:
	ci = R >> 31
	gm = *(*int32)(unsafe.Add(a, _consts[61]))
	al = gm
	am = ci ^ R - ci
	goto ci
cj:
	a6 = 1
	m.StepsLeft = b - 1
	gp = Fn1529(m, al, a6, a6)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == a6 {
		goto cm
	}
	y = gp
	goto ck
cl:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a7&16384 != 0 {
		goto cn
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = am
	cl = a7
	cm = 1
co:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = cm
	if R < 0 {
		goto cp
	}
cq:
	cn = y
	goto n
cn:
	ck = a7&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	cl = ck
	cm = am
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(y))) = cl & -8193
	goto cq
aq:
	m.G0 = l + 288
	m.StepsLeft = b
	return a9
as:
	gF = *(*int32)(unsafe.Add(a, _consts[16]))
	an = gF
	goto at
au:
	m.StepsLeft = b - 1
	Fn2269(m, an, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		e = an
		f = ba
		g = bb
		h = bc
		i = bd
		j = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn2379(m, E)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		e = E
		f = S
		g = T
		h = U
		i = V
		j = 9
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	gN = *(*int32)(unsafe.Add(a, _consts[16]))
	ao = gN
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		e = ao
		f = be
		g = bf
		h = bg
		i = bh
		j = 10
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bj = 0
	gS = m.G1
	if gS == 2 {
		goto cr
	}
	ct = bj
	cu = bj
cs:
	gZ = m.G1
	if gZ == 2 {
		goto ct
	}
	cv = bj
cu:
	g6 = m.G1
	if g6 == 0 {
		goto cv
	}
	bl = ct
	bm = cu
cw:
	g8 = m.G1
	cx = 0
	if base.B2i32(g8 == cx)|base.B2i32(cv == cx) != 0 {
		goto cx
	}
cy:
	ha = m.G1
	if ha == 0 {
		goto cz
	}
o:
	hk = m.G1
	if hk == 1 {
		e = bi
		f = ap
		g = aq
		h = ar
		i = as
		j = 11
		goto a
	}
	goto aI
cr:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 8
	gW = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gW)))
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	gY = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = gY
	cu = gX
	goto cs
cA:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = bm
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bl
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	goto o
ct:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	cv = g5
	goto cu
cv:
	g7 = m.G0
	bk = g7 - 16
	m.G0 = bk
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = cw
	bl = cw
	bm = bk
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn6360(m, bl)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto cA
	}
	goto cy
cz:
	m.G0 = bm + 16
	goto o
aJ:
	hm = *(*int32)(unsafe.Add(a, _consts[16]))
	at = hm
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2269(m, at, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		e = at
		f = ap
		g = aq
		h = ar
		i = as
		j = 12
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hr = *(*int32)(unsafe.Add(a, _consts[62]))
	hs = *(*int32)(unsafe.Add(a, uint32(bn+24)))
	bo = hs
	bp = hr
	goto aP
aQ:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	au = 16851318
	br = bp
	bs = bo
cC:
	hC = m.G1
	if hC == 2 {
		goto cD
	}
	bt = 0
cE:
	hJ = m.G1
	cD = 0
	if base.B2i32(hJ == cD)|base.B2i32(bt == cD) != 0 {
		goto cF
	}
	bu = au
cG:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(bt == 1) != 0 {
		goto cH
	}
cI:
	hO = m.G1
	if hO == 0 {
		goto cJ
	}
cK:
	hY = m.G1
	if hY == 1 {
		e = bo
		f = bp
		g = cA
		h = cB
		i = cC
		j = 13
		goto a
	}
	goto aR
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bq)))
	hA = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	au = hz
	br = hA
	bs = hB
	goto cC
p:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = cG
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bs
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 12
	goto cK
cD:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	bt = hI
	goto cE
cF:
	m.StepsLeft = b - 1
	hK = Fn2375(m, au, br, bs)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		cF = au
		cG = 0
		goto p
	}
	bu = hK
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn2398(m, bu)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hN = m.G1
	if hN == cE {
		cF = bu
		cG = cE
		goto p
	}
	goto cI
cJ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bP, bQ, bR, bS, bT, z, bU, bV, bW, bX, c, a0, a1, n, bY int32
	var bZ, b0, b1, b2, b3, b4, d, b5, a2, A, B, b6, a3, j, C, b7 int32
	var b8, a4, ai, aj, D, E, b9, a5, ak, ca, a6, cb, cc, o, cd, F int32
	var ce, s, G, H, cf, al, cg, ch, l, ci, a7, a8, am, t, k, cj int32
	var ck, a9, an, ao, I, J, cl, ba, cm, cn, co, p, cp, K, bb, L int32
	var N, ap, cq, bc, cr, cs, q, ct, bd, be, bf, bg, bh, bi, aq, bj int32
	var bk, cu, bl, ar, as, at, cv, cw, O, cx, cy, cz, P, u, Q, R int32
	var cA, cB, cC, bm, au, av, aw, cD, cE, S, cF, cG, cH, ax, T, U int32
	var V, cI, ay, cJ, cK, cL, cM, cN, bn, cO, cP, bo, bp, cQ, cR, cS int32
	var cT, cU, cV, cW, bq, cX, cY, az, br, aA, aB, cZ, bs, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, bt, c8, c9, da, db, dc, dd, W, de, df, dg int32
	var bu, bv, X, aC, dh, di, dj, Y, Z, dk, dl, dm, dn, do, dp, aD int32
	var dq, dr, ds, aa, aE, aF, dt, du, dv, dw, dx, dy, dz, aG, dA, bw int32
	var dB, dC, aH, dD, bx, dE, dF, by, bz, dG, dH, dI, dJ, dK, dL, aI int32
	var dM, dN, dO, dP, dQ, r, v, w, x, dR, dS, dT, bA, aJ, aK, aL int32
	var dU, dV, ab, dW, dX, dY, aM, ac, ad, ae, dZ, aN, d0, d1, d2, d3 int32
	var d4, bB, d5, d6, bC, bD, d7, d8, d9, ea, eb, ec, ed, bE, ee, ef int32
	var aO, bF, aP, aQ, eg, bG, eh, ei, ej, ek, el, em, en, eo, bH, ep int32
	var eq, er, es, et, eu, af, ev, ew, ex, aR, bI, bJ, bK, ey, ez, eA int32
	var aS, aT, eB, eC, eD, eE, eF, eG, aU, eH, eI, eJ, ag, aV, aW, eK int32
	var eL, eM, eN, eO, eP, eQ, aX, eR, bL, eS, eT, aY, eU, bM, eV, eW int32
	var bN, bO, eX, eY, eZ, e0, e1, e2, aZ, e3, e4, e5, e6, e7, e, f int32
	var g, h, i, e8, e9, fa, fb, fc, fd, ah, fe, ff, fg int32
	y = 0
	bP = m.G1
	if bP == 2 {
		goto i
	}
	c = l0
	a0 = y
	a1 = y
	n = y
j:
	bY = m.G1
	if bY == 2 {
		goto k
	}
	d = y
l:
	b5 = m.G1
	if b5 == 0 {
		goto m
	}
	A = a0
	B = a1
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	j = A
	C = B
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	D = C
	E = n
r:
	b9 = m.G1
	if D != 0 {
		goto s
	}
	a5 = 1
t:
	ak = 0
	ca = m.G1
	if base.B2i32(ca == ak)|base.B2i32(d == ak) != 0 {
		goto u
	}
	a6 = ak
v:
	if a6 != 0 {
		goto w
	}
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	s = j
	G = D
	H = E
z:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = H
B:
	ci = m.G1
	if ci == 0 {
		goto C
	}
	a8 = G
D:
	am = s
	t = a8
	k = l
c:
	cj = m.G1
	if cj == 0 {
		goto E
	}
	I = am
	J = t
F:
	cl = m.G1
	if I != 0 {
		goto G
	}
	ba = 1
H:
	if ba != 0 {
		goto I
	}
J:
	co = m.G1
	if co == 0 {
		goto K
	}
	L = c
	N = I
	ap = J
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	q = N
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	bf = L
	bg = q
	bh = ap
P:
	bi = bf
	aq = bg
	bj = bh
	bk = k
Q:
	cu = m.G1
	if cu == 0 {
		goto R
	}
	bl = bi
	ar = aq
	as = bj
	at = bk
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	O = bl
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	P = O
	u = ar
	Q = as
	R = at
d:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
Z:
	cC = m.G1
	if cC == 0 {
		goto aa
	}
	bm = P
	au = u
	av = Q
	aw = R
ab:
	cD = m.G1
	if cD == 0 {
		goto ac
	}
	S = bm
ad:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
af:
	cH = m.G1
	if cH == 0 {
		goto ag
	}
	ax = S
	T = au
	U = av
	V = aw
ah:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 7) != 0 {
		goto ai
	}
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	W = ax
al:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	dg = m.G1
	if dg == 0 {
		goto ao
	}
	bu = W
	bv = T
	X = U
	aC = V
ap:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	Y = bu
	Z = bv
ar:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	r = Y
	v = Z
	w = X
	x = aC
b:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
aw:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	bA = r
	aJ = v
	aK = w
	aL = x
ay:
	dU = m.G1
	if dU == 0 {
		goto az
	}
	ab = bA
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	dY = m.G1
	if dY == 0 {
		goto aD
	}
	aM = ab
	ac = aJ
	ad = aK
	ae = aL
aE:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(d == 12) != 0 {
		goto aF
	}
aG:
	et = m.G1
	if et == 0 {
		goto aH
	}
	af = aM
aI:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 13) != 0 {
		goto aJ
	}
aK:
	ex = m.G1
	if ex == 0 {
		goto aL
	}
	aR = af
	bI = ac
	bJ = ad
	bK = ae
aM:
	ey = m.G1
	if ey == 0 {
		goto aN
	}
	aS = aR
	aT = bI
aO:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(d == 14) != 0 {
		goto aP
	}
aQ:
	e7 = m.G1
	if e7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bU
	a0 = bX
	a1 = bV
	n = bW
	goto j
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = i
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = h
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 16
	m.StepsLeft = b
	return 0
k:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = b4
	goto l
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = a2
	B = base.B2i32(a2 == 0)
	goto n
o:
	if B != 0 {
		bl = c
		ar = A
		as = B
		at = n
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A - -64)))
	j = a3
	C = base.B2i32(a3 == 0)
	goto p
q:
	if C != 0 {
		am = j
		t = C
		k = n
		goto c
	}
	b8 = base.B2i32(c == j)
	if c == j {
		am = j
		t = b8
		k = n
		goto c
	}
	a4 = j & 3
	if a4 != 0 {
		P = c
		u = j
		Q = a4
		R = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = ai & 2048
	if aj != 0 {
		P = c
		u = j
		Q = ai
		R = aj
		goto d
	}
	D = base.B2i32(ai&16415 != 16389)
	E = aj
	goto r
s:
	a5 = b9
	goto t
u:
	a6 = a5
	goto v
w:
	m.StepsLeft = b - 1
	Fn5838(m, j)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		e = c
		f = j
		g = D
		h = E
		i = 0
		goto a
	}
	goto x
y:
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cd = base.B2i32(o == 0)
	if o == 0 {
		bm = c
		au = cd
		av = o
		aw = E
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+8)))
	ce = base.B2i32(F < 0)
	if F < 0 {
		ax = c
		T = ce
		U = o
		V = F
		goto ah
	}
	s = 0
	G = o
	H = F
	goto z
A:
	al = 1
	m.StepsLeft = b - 1
	cg = Fn7957(m, H, al, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == al {
		e = c
		f = s
		g = G
		h = H
		i = al
		goto a
	}
	l = cg
	goto B
C:
	if l == -1 {
		bu = c
		bv = s
		X = G
		aC = l
		goto ap
	}
	a7 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		bi = c
		aq = s
		bj = a7
		bk = l
		goto Q
	}
	a8 = a7
	goto D
E:
	ck = base.B2i32(c == 0)
	if c == 0 {
		r = c
		v = ck
		w = t
		x = k
		goto b
	}
	a9 = c & 3
	if a9 != 0 {
		r = c
		v = a9
		w = t
		x = k
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = an & 2048
	if ao != 0 {
		r = c
		v = an
		w = ao
		x = k
		goto b
	}
	I = base.B2i32(an&16415 != 16389)
	J = ao
	goto F
G:
	ba = cl
	goto H
I:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(d == 2) != 0 {
		goto aS
	}
aT:
	goto J
aS:
	m.StepsLeft = b - 1
	Fn5838(m, c)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		e = c
		f = I
		g = J
		h = k
		i = 2
		goto a
	}
	goto aT
K:
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cp = base.B2i32(p == 0)
	if p == 0 {
		bA = p
		aJ = cp
		aK = J
		aL = k
		goto ay
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bb = base.B2i32(K < 0)
	if K < 0 {
		aM = p
		ac = K
		ad = bb
		ae = k
		goto aE
	}
	L = p
	N = K
	ap = bb
	goto L
M:
	bc = 1
	m.StepsLeft = b - 1
	cr = Fn7957(m, N, bc, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == bc {
		e = L
		f = N
		g = ap
		h = k
		i = 3
		goto a
	}
	q = cr
	goto N
O:
	bd = base.B2i32(q == -1)
	if q == -1 {
		aR = L
		bI = q
		bJ = bd
		bK = k
		goto aM
	}
	be = 0 - q&1
	bf = be
	bg = be & 6
	bh = bd
	goto P
R:
	m.StepsLeft = b
	return aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[16]))
	O = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn2269(m, O, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		e = O
		f = ar
		g = as
		h = at
		i = 4
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn2379(m, u)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		e = P
		f = u
		g = Q
		h = R
		i = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cE = *(*int32)(unsafe.Add(a, _consts[16]))
	S = cE
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2269(m, S, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		e = S
		f = au
		g = av
		h = aw
		i = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto aU
	}
	bo = ay
	bp = ay
aV:
	cQ = m.G1
	if cQ == 2 {
		goto aW
	}
	bq = ay
aX:
	cX = m.G1
	if cX == 0 {
		goto aY
	}
	aA = bo
	aB = bp
aZ:
	cZ = m.G1
	bs = 0
	if base.B2i32(cZ == bs)|base.B2i32(bq == bs) != 0 {
		goto a0
	}
a1:
	c1 = m.G1
	if c1 == 0 {
		goto a2
	}
e:
	db = m.G1
	if db == 1 {
		e = ax
		f = T
		g = U
		h = V
		i = 7
		goto a
	}
	goto aj
aU:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(bn)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = cP
	bp = cO
	goto aV
a3:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = aB
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aA
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	goto e
aW:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bq = cW
	goto aX
aY:
	cY = m.G0
	az = cY - 16
	m.G0 = az
	br = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	aA = br
	aB = az
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn6360(m, aA)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aB + 16
	goto e
ak:
	dd = *(*int32)(unsafe.Add(a, _consts[16]))
	W = dd
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, W, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		e = W
		f = T
		g = U
		h = V
		i = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	di = *(*int32)(unsafe.Add(a, uint32(X+24)))
	dj = *(*int32)(unsafe.Add(a, _consts[62]))
	Y = dj
	Z = di
	goto ar
as:
	dl = m.G1
	if dl == 2 {
		goto a4
	}
	aa = 16823196
	aE = Y
	aF = Z
a5:
	dt = m.G1
	if dt == 2 {
		goto a6
	}
	aG = 0
a7:
	dA = m.G1
	bw = 0
	if base.B2i32(dA == bw)|base.B2i32(aG == bw) != 0 {
		goto a8
	}
	aH = aa
a9:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	dF = m.G1
	if dF == 0 {
		goto bc
	}
bd:
	dP = m.G1
	if dP == 1 {
		e = Y
		f = Z
		g = X
		h = aC
		i = 9
		goto a
	}
	goto at
a4:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aD)))
	dr = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aa = dq
	aE = dr
	aF = ds
	goto a5
f:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bz
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = by
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 12
	goto bd
a6:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aG = dz
	goto a7
a8:
	m.StepsLeft = b - 1
	dB = Fn2375(m, aa, aE, aF)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		by = aa
		bz = 0
		goto f
	}
	aH = dB
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn2398(m, aH)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dE = m.G1
	if dE == bx {
		by = aH
		bz = bx
		goto f
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn2379(m, r)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = r
		f = v
		g = w
		h = x
		i = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dV = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = dV
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		e = ab
		f = aJ
		g = aK
		h = aL
		i = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	bC = aN
	bD = aN
bf:
	d7 = m.G1
	if d7 == 2 {
		goto bg
	}
	bE = aN
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	aP = bC
	aQ = bD
bj:
	eg = m.G1
	bG = 0
	if base.B2i32(eg == bG)|base.B2i32(bE == bG) != 0 {
		goto bk
	}
bl:
	ei = m.G1
	if ei == 0 {
		goto bm
	}
g:
	es = m.G1
	if es == 1 {
		e = aM
		f = ac
		g = ad
		h = ae
		i = 12
		goto a
	}
	goto aG
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = d6
	bD = d5
	goto bf
bn:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 8
	goto g
bg:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bE = ed
	goto bh
bi:
	ef = m.G0
	aO = ef - 16
	m.G0 = aO
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bF
	aP = bF
	aQ = aO
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn6360(m, aP)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto bn
	}
	goto bl
bm:
	m.G0 = aQ + 16
	goto g
aH:
	eu = *(*int32)(unsafe.Add(a, _consts[16]))
	af = eu
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2269(m, af, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		e = af
		f = ac
		g = ad
		h = ae
		i = 13
		goto a
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ez = *(*int32)(unsafe.Add(a, _consts[62]))
	eA = *(*int32)(unsafe.Add(a, uint32(aR+24)))
	aS = eA
	aT = ez
	goto aO
aP:
	eC = m.G1
	if eC == 2 {
		goto bo
	}
	ag = 16823196
	aV = aT
	aW = aS
bp:
	eK = m.G1
	if eK == 2 {
		goto bq
	}
	aX = 0
br:
	eR = m.G1
	bL = 0
	if base.B2i32(eR == bL)|base.B2i32(aX == bL) != 0 {
		goto bs
	}
	aY = ag
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aX == 1) != 0 {
		goto bu
	}
bv:
	eW = m.G1
	if eW == 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 1 {
		e = aS
		f = aT
		g = bJ
		h = bK
		i = 14
		goto a
	}
	goto aQ
bo:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aU)))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ag = eH
	aV = eI
	aW = eJ
	goto bp
h:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bO
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aW
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bx
bq:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aX = eQ
	goto br
bs:
	m.StepsLeft = b - 1
	eS = Fn2375(m, ag, aV, aW)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bN = ag
		bO = 0
		goto h
	}
	aY = eS
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2398(m, aY)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eV = m.G1
	if eV == bM {
		bN = aY
		bO = bM
		goto h
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, b2, b3, b4, b5, b6, E, b7, b8, b9, ca, v, w, d, a6, cb int32
	var cc, cd, ce, cf, cg, ch, e, ci, S, cj, ck, o, a7, cl, a8, p int32
	var cm, cn, co, a9, ba, bb, au, T, cp, bc, cq, cr, bd, y, c, cs int32
	var U, ct, be, cu, bf, cv, bg, cw, cx, bh, V, bi, W, F, cy, bj int32
	var cz, cA, cB, n, cC, bk, cD, G, bl, bm, X, r, z, cE, bn, bo int32
	var av, cF, H, cG, cH, cI, cJ, cK, I, cL, cM, cN, cO, cP, J, A int32
	var bp, bq, aw, cQ, cR, cS, cT, cU, cV, cW, Y, cX, cY, br, cZ, c0 int32
	var ax, s, c1, Z, c2, bs, c3, c4, aa, c5, c6, ab, c7, c8, bt, c9 int32
	var ay, da, db, dc, az, aA, aB, dd, bu, de, df, dg, aC, aD, aE, aF int32
	var aG, dh, di, dj, dk, dl, dm, K, dn, do, dp, dq, aH, dr, ds, B int32
	var dt, du, dv, bv, bw, bx, aI, dw, by, dx, dy, dz, dA, dB, aJ, dC int32
	var bz, dD, dE, dF, dG, dH, dI, dJ, bA, dK, bB, dL, ac, dM, bC, bD int32
	var dN, dO, q, dP, bE, bF, bG, dQ, bH, dR, dS, dT, dU, dV, dW, dX int32
	var aK, dY, dZ, d0, aL, d1, aM, d2, L, ad, ae, af, d3, bI, d4, d5 int32
	var N, O, C, P, d6, d7, d8, bJ, aN, aO, aP, d9, ea, ag, eb, ec int32
	var ed, aQ, ah, ai, aj, ee, aR, ef, eg, eh, ei, ej, bK, ek, el, bL int32
	var bM, em, en, eo, ep, eq, er, es, bN, et, eu, aS, bO, aT, aU, ev int32
	var bP, ew, ex, ey, ez, eA, eB, eC, eD, bQ, eE, eF, eG, eH, eI, eJ int32
	var ak, eK, eL, eM, aV, al, am, an, eN, eO, ao, eP, eQ, eR, bR, bS int32
	var aW, bT, eS, eT, eU, aX, aY, eV, eW, eX, eY, eZ, e0, aZ, e1, e2 int32
	var e3, ap, a0, a1, e4, e5, e6, e7, e8, e9, fa, a2, fb, bU, fc, fd int32
	var a3, fe, bV, ff, fg, bW, bX, fh, fi, fj, fk, fl, fm, a4, fn, fo int32
	var fp, fq, fr, f, g, h, i, j, fs, ft, fu, fv, fw, fx, Q, fy int32
	var fz, fA int32
	var fB, D, fC, bY, k, fD, t, fE, fF, x, bZ, b0, u, aq, R, a5 int64
	var ar, as, b1, l int64
	_ = de
	at = 0
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	v = l0
	w = l1
	d = l2
	a6 = at
	D = 0
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	e = at
p:
	ci = m.G1
	if ci != 0 {
		goto q
	}
	S = base.B2i32(v <= 0)
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	o = S
	a7 = at
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	au = v
	T = w
v:
	cp = m.G1
	bc = 0
	if base.B2i32(cp == bc)|base.B2i32(e == bc) != 0 {
		goto w
	}
	bd = au
x:
	y = T
	c = bd
b:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	U = base.B2i32(o&1 == 0)
z:
	ct = m.G1
	if U|ct == 0 {
		goto A
	}
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	bY = D
C:
	bg = U
	k = bY
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	W = bg
	F = o
F:
	cy = m.G1
	if W != 0 {
		goto G
	}
	bj = 1
H:
	if bj != 0 {
		goto I
	}
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	X = W
	r = d
	z = F
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	av = X
N:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	aH = av
f:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	B = aH
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	t = k
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	aI = c
V:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	aM = aI
X:
	d2 = m.G1
	if d2 == 0 {
		goto Y
	}
	L = aM
	ad = B
	ae = r
	af = z
	aq = t
g:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	d5 = m.G1
	if d5 == 0 {
		goto ab
	}
	N = L
	O = ad
	C = ae
	P = af
	R = aq
c:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	d8 = m.G1
	if d8 == 0 {
		goto ae
	}
	bJ = N
	aN = O
	aO = C
	aP = P
	a5 = R
af:
	d9 = m.G1
	if d9 == 0 {
		goto ag
	}
	ag = bJ
ah:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	ed = m.G1
	if ed == 0 {
		goto ak
	}
	aQ = ag
	ah = aN
	ai = aO
	aj = aP
	ar = a5
al:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	eI = m.G1
	if eI == 0 {
		goto ao
	}
	ak = aQ
ap:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(e == 10) != 0 {
		goto aq
	}
ar:
	eM = m.G1
	if eM == 0 {
		goto as
	}
	aV = ak
	al = ah
	am = ai
	an = aj
	as = ar
h:
	eN = m.G1
	if eN == 0 {
		goto at
	}
	ao = aV
au:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 11) != 0 {
		goto av
	}
aw:
	eR = m.G1
	if eR == 0 {
		goto ax
	}
	bR = ao
	bS = al
	aW = am
	bT = an
	b1 = as
ay:
	eS = m.G1
	if eS == 0 {
		goto az
	}
	aX = bR
	aY = bS
aA:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 12) != 0 {
		goto aB
	}
aC:
	fr = m.G1
	if fr == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fB = *(*int64)(unsafe.Add(a, uint32(E)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	v = b7
	w = ca
	d = b8
	a6 = b9
	D = fB
	goto n
a:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = j
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = l
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	m.StepsLeft = b
	return 0
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	e = ch
	goto p
q:
	S = a6
	goto r
s:
	if S != 0 {
		L = v
		ad = w
		ae = d
		af = S
		aq = D
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	o = ck
	a7 = base.B2i32(v != 1)
	goto t
u:
	a8 = 0
	if a7 == a8 {
		y = w
		c = a8
		goto b
	}
	if v != 2 {
		L = v
		ad = w
		ae = d
		af = o
		aq = D
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	if p == cm {
		y = p
		c = 0
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, _consts[79]))
	if cn == p {
		y = p
		c = 1
		goto b
	}
	co = *(*int32)(unsafe.Add(a, _consts[80]))
	if co == p {
		y = p
		c = 2
		goto b
	}
	a9 = 1
	ba = 0
	bb = base.B2i32(p&a9 == ba)
	if bb == ba {
		y = p
		c = p >> (uint(a9) % 32)
		goto b
	}
	au = bb
	T = p
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn4175(m, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		f = au
		g = T
		h = d
		i = o
		l = D
		j = 0
		goto a
	}
	bd = cq
	goto x
y:
	U = y
	goto z
A:
	be = o >> 1
	bg = be
	k = base.I64_extend_i32_s(be)
	goto D
B:
	m.StepsLeft = b - 1
	fC = Fn4202(m, o)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cv = m.G1
	if cv == bf {
		f = c
		g = U
		h = d
		i = o
		l = D
		j = bf
		goto a
	}
	bY = fC
	goto C
E:
	cx = base.B2i32(d == 0)
	if d == 0 {
		N = c
		O = cx
		C = d
		P = o
		R = k
		goto c
	}
	bh = d & 3
	if bh != 0 {
		N = c
		O = bh
		C = d
		P = o
		R = k
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = V & 2048
	if bi != 0 {
		N = c
		O = bi
		C = d
		P = V
		R = k
		goto c
	}
	W = base.B2i32(V&16415 != 16389)
	F = V
	goto F
G:
	bj = cy
	goto H
I:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto aE
	}
aF:
	goto J
aE:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		f = c
		g = W
		h = d
		i = F
		l = k
		j = 2
		goto a
	}
	goto aF
K:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cC = base.B2i32(n == 0)
	if n == 0 {
		bJ = c
		aN = cC
		aO = n
		aP = F
		a5 = k
		goto af
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cD = base.B2i32(bk < 0)
	if bk < 0 {
		aQ = c
		ah = cD
		ai = n
		aj = F
		ar = k
		goto al
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if G&1 != 0 {
		goto aG
	}
aH:
	X = base.B2i32(G&2 == 0)
	r = n
	z = G
	goto L
aG:
	bl = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if bl != 0 {
		aV = c
		al = bl
		am = n
		an = G
		as = k
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if bm != 0 {
		aV = c
		al = bm
		am = n
		an = G
		as = k
		goto h
	}
	goto aH
M:
	if X != 0 {
		aH = X
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r+40)))
	bo = base.B2i32(bn == 0)
	if bn == 0 {
		aH = bo
		goto f
	}
	av = bo
	goto N
O:
	H = 0
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	J = 16897123
	A = H
	bp = H
	bq = H
	aw = H
aJ:
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	Y = H
aL:
	cX = m.G1
	if cX == 0 {
		goto aM
	}
	ax = bp
	s = bq
aN:
	c1 = m.G1
	if c1 == 0 {
		goto aO
	}
	Z = ax
aP:
	c2 = m.G1
	bs = 0
	if base.B2i32(c2 == bs)|base.B2i32(Y == bs) != 0 {
		goto aQ
	}
	aa = Z
aR:
	c5 = m.G1
	if c5 == 0 {
		goto aS
	}
	ab = aw
aT:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(Y == 1) != 0 {
		goto aU
	}
	ay = A
aV:
	da = m.G1
	if da == 0 {
		goto aW
	}
	az = J
	aA = ay
	aB = aa
aX:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(Y == 2) != 0 {
		goto aY
	}
i:
	dg = m.G1
	if dg == 0 {
		goto aZ
	}
j:
	dq = m.G1
	if dq == 1 {
		f = c
		g = av
		h = r
		i = z
		l = k
		j = 3
		goto a
	}
	goto P
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = cL
	A = cP
	bp = cM
	bq = cN
	aw = cO
	goto aJ
d:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aF
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	goto j
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	Y = cW
	goto aL
aM:
	cY = m.G0
	br = cY - 16
	m.G0 = br
	m.StepsLeft = b - 1
	cZ = Fn7002(m)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ax = base.B2i32(c0 == 2)
	s = br
	goto aN
aO:
	if ax != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = A
	Z = s + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	c3 = Fn7102(m, Z)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aC = J
		aD = A
		aE = Z
		aF = aw
		aG = 0
		goto d
	}
	aa = c3
	goto aR
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ab = c6
	goto aT
aU:
	m.StepsLeft = b - 1
	c8 = Fn2276(m, 0, aa, ab, J, A)
	a = m.M
	b = m.StepsLeft
	bt = 1
	c9 = m.G1
	if c9 == bt {
		aC = J
		aD = A
		aE = aa
		aF = ab
		aG = bt
		goto d
	}
	ay = c8
	goto aV
aW:
	db = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	dc = *(*int32)(unsafe.Add(a, _consts[77]))
	az = db
	aA = dc
	aB = s + 12
	goto aX
aY:
	bu = 1
	m.StepsLeft = b - 1
	de = Fn6986(m, az, aA, bu, aB)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bu {
		aC = az
		aD = aA
		aE = aB
		aF = ab
		aG = 2
		goto d
	}
	goto i
aZ:
	m.G0 = s + 16
	goto j
Q:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(r+8)))
	B = ds
	goto R
S:
	m.StepsLeft = b - 1
	fD = Fn7969(m, B, k, c)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		f = c
		g = B
		h = r
		i = z
		l = k
		j = 4
		goto a
	}
	t = fD
	goto T
U:
	if t < 0 {
		goto a0
	}
a1:
	bw = base.B2i32(2147483647 < uint64(t+1073741824))
	if bw == 0 {
		goto a2
	}
	aI = bw
	goto V
a0:
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	if bv != 0 {
		bR = bv
		bS = B
		aW = r
		bT = z
		b1 = t
		goto ay
	}
	goto a1
a2:
	bx = 1
	m.StepsLeft = b
	return base.I32_wrap_i64(t)<<(uint(bx)%32) | bx
W:
	by = 0
	dx = m.G1
	if dx == 2 {
		goto a3
	}
	x = t
	bz = by
	bZ = 0
a4:
	dD = m.G1
	if dD == 2 {
		goto a5
	}
	bA = by
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	ac = bz
	u = bZ
a8:
	dM = m.G1
	bC = 0
	if base.B2i32(dM == bC)|base.B2i32(bA == bC) != 0 {
		goto a9
	}
	q = ac
ba:
	dP = m.G1
	if dP == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d1 = m.G1
	if d1 == 1 {
		f = aI
		g = B
		h = r
		i = z
		l = t
		j = 5
		goto a
	}
	aM = aL
	goto X
a3:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	fE = *(*int64)(unsafe.Add(a, uint32(aJ)))
	fF = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	x = fE
	bz = dC
	bZ = fF
	goto a4
bc:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = x
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(aK)+12)) = u
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aL = 0
	goto e
a5:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bA = dJ
	goto a6
a7:
	if !(uint64(x+1073741824) <= 2147483647) {
		b0 = x >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[61]))
		ac = dL
		u = b0 ^ x - b0
		goto a8
	}
	bB = 1
	aL = base.I32_wrap_i64(x)<<(uint(bB)%32) | bB
	goto e
a9:
	bD = 1
	m.StepsLeft = b - 1
	dN = Fn1529(m, ac, 2, bD)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bD {
		goto bc
	}
	q = dN
	goto ba
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE&16384 != 0 {
		goto bd
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = u
	if 4294967296 <= uint64(u) {
		goto be
	}
	bH = base.B2i32(base.I32_wrap_i64(u) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bH
bg:
	if x < 0 {
		goto bh
	}
bi:
	aL = q
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = u
	if base.I32_wrap_i64(u) != 0 {
		goto bj
	}
	bF = 0
bk:
	if 4294967296 <= uint64(u) {
		goto bl
	}
	bG = bF
bm:
	*(*int32)(unsafe.Add(a, uint32(q))) = bE&-16744449 | bG
	goto bg
bj:
	bF = 32768
	goto bk
bl:
	bG = 65536
	goto bm
be:
	bH = 2
	goto bf
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dR & -8193
	goto bi
Y:
	m.StepsLeft = b
	return aM
Z:
	bI = 1
	m.StepsLeft = b - 1
	Fn6875(m, L, bI, 2)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == bI {
		f = L
		g = ad
		h = ae
		i = af
		l = aq
		j = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2379(m, C)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		f = N
		g = O
		h = C
		i = P
		l = R
		j = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ea = *(*int32)(unsafe.Add(a, _consts[16]))
	ag = ea
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2269(m, ag, 16834138, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		f = ag
		g = aN
		h = aO
		i = aP
		l = a5
		j = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto bn
	}
	bL = aR
	bM = aR
bo:
	em = m.G1
	if em == 2 {
		goto bp
	}
	bN = aR
bq:
	et = m.G1
	if et == 0 {
		goto br
	}
	aT = bL
	aU = bM
bs:
	ev = m.G1
	bP = 0
	if base.B2i32(ev == bP)|base.B2i32(bN == bP) != 0 {
		goto bt
	}
bu:
	ex = m.G1
	if ex == 0 {
		goto bv
	}
k:
	eH = m.G1
	if eH == 1 {
		f = aQ
		g = ah
		h = ai
		i = aj
		l = ar
		j = 9
		goto a
	}
	goto an
bn:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(bK)))
	el = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bL = el
	bM = ek
	goto bo
bw:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aU
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = aT
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto k
bp:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	bN = es
	goto bq
br:
	eu = m.G0
	aS = eu - 16
	m.G0 = aS
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bO
	aT = bO
	aU = aS
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn6360(m, aT)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bw
	}
	goto bu
bv:
	m.G0 = aU + 16
	goto k
ao:
	eJ = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = eJ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2269(m, ak, 17890064, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = ak
		g = ah
		h = ai
		i = aj
		l = ar
		j = 10
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	eO = *(*int32)(unsafe.Add(a, _consts[16]))
	ao = eO
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, ao, 16897123, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		f = ao
		g = al
		h = am
		i = an
		l = as
		j = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	eT = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	eU = *(*int32)(unsafe.Add(a, _consts[62]))
	aX = eU
	aY = eT
	goto aA
aB:
	eW = m.G1
	if eW == 2 {
		goto bx
	}
	ap = 16838020
	a0 = aX
	a1 = aY
by:
	e4 = m.G1
	if e4 == 2 {
		goto bz
	}
	a2 = 0
bA:
	fb = m.G1
	bU = 0
	if base.B2i32(fb == bU)|base.B2i32(a2 == bU) != 0 {
		goto bB
	}
	a3 = ap
bC:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(a2 == 1) != 0 {
		goto bD
	}
bE:
	fg = m.G1
	if fg == 0 {
		goto bF
	}
bG:
	fq = m.G1
	if fq == 1 {
		f = aX
		g = aY
		h = aW
		i = bT
		l = b1
		j = 12
		goto a
	}
	goto aC
bx:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ap = e1
	a0 = e2
	a1 = e3
	goto by
l:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bX
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a1
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	goto bG
bz:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	a2 = fa
	goto bA
bB:
	m.StepsLeft = b - 1
	fc = Fn2375(m, ap, a0, a1)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		bW = ap
		bX = 0
		goto l
	}
	a3 = fc
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2398(m, a3)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ff = m.G1
	if ff == bV {
		bW = a3
		bX = bV
		goto l
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aZ, a0, a1, a2, a3, s, a4, a5, a6, a7, a8, a9, ag, x, c int32
	var E, e, ah, ba, bb, bc, bd, be, bf, bg, d, bh, bi, R, ai, l int32
	var S, y, bj, z, aj, bk, bl, ak, al, bm, bn, bo, bp, bq, br, bs int32
	var f, bt, bu, bv, bw, bx, by, bz, am, bA, an, bB, bC, bD, ao, bE int32
	var bF, ap, aq, bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, bP, bQ, as int32
	var bR, A, bS, F, bT, bU, bV, at, bW, au, av, bX, bY, aw, G, B int32
	var bZ, n, C, b0, H, b1, I, b2, T, b3, b4, b5, b6, b7, ax, b8 int32
	var b9, J, ay, ca, cb, cc, cd, ce, cf, cg, az, ch, aA, o, aB, ci int32
	var cj, ck, aC, cl, cm, U, cn, aD, co, cp, cq, cr, cs, ct, cu, aE int32
	var cv, cw, cx, aF, cy, aG, aH, cz, aI, V, W, cA, cB, cC, aJ, X int32
	var p, t, cD, K, cE, cF, cG, cH, L, D, cI, cJ, cK, u, cL, cM int32
	var cN, cO, cP, cQ, N, cR, cS, cT, cU, Y, Z, aK, aL, cV, cW, cX int32
	var cY, cZ, c0, c1, aM, c2, c3, O, v, c4, q, c5, c6, c7, c8, c9 int32
	var da, aN, db, dc, aa, dd, aO, de, ab, df, P, ac, ad, ae, dg, aP int32
	var aQ, dh, di, dj, dk, dl, dm, dn, do, Q, dp, dq, dr, ds, dt, du int32
	var aR, aS, dv, aT, dw, dx, dy, dz, dA, dB, dC, aU, dD, dE, dF, dG int32
	var dH, dI, dJ, aV, dK, dL, af, dM, aW, aX, dN, dO, dP, dQ, dR, dS int32
	var dT, aY, dU, dV, dW, dX, dY, dZ, d0, d1, g, h, i, j, k, d2 int32
	var d3, d4, d5, d6, d7, w, d8, d9, ea int32
	r = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	ag = l0
	x = l1
	c = l2
	E = l3
	e = l4
	ah = r
k:
	ba = m.G1
	if ba == 2 {
		goto l
	}
	d = r
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	l = ag
	S = r
	y = ah
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	z = E
	aj = S
q:
	bk = m.G1
	if aj&base.B2i32(bk == 0) != 0 {
		G = z
		B = y
		goto c
	}
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(d == ak) != 0 {
		goto r
	}
	A = y
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	F = z
u:
	bT = m.G1
	if bT|F != 0 {
		goto v
	}
	av = c >> 1
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	aw = A
y:
	G = av
	B = aw
c:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	n = G
	C = B
A:
	b0 = m.G1
	if b0 != 0 {
		goto B
	}
	H = base.B2i32(c == 2)
C:
	b1 = m.G1
	if b1 == 0 {
		goto D
	}
	I = H
E:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	aG = I
G:
	aH = aG
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	W = aH
J:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	aJ = n
L:
	X = W
	p = aJ
	t = C
d:
	cD = m.G1
	if cD != 0 {
		goto M
	}
	K = l + 12
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	L = K
	D = e
R:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
	u = L
T:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
V:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto W
	}
	aR = base.B2i32(u != 2)
X:
	if aR != 0 {
		goto Y
	}
	aS = 1
Z:
	if aS != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 24
	a3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ag = a4
	x = a5
	c = a6
	E = a7
	e = a8
	ah = a9
	goto k
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = k
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = j
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 24
	m.StepsLeft = b
	return 0
l:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto m
n:
	bi = m.G0
	R = bi - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c
	ai = 2
	l = R
	S = base.B2i32(E != ai)
	y = ai
	goto o
p:
	if S != 0 {
		n = E
		C = y
		goto A
	}
	z = -1
	aj = base.B2i32(c == 2)
	goto q
r:
	al = 0
	bm = m.G1
	if bm == 2 {
		goto ad
	}
	f = c
ae:
	bt = m.G1
	if bt == 2 {
		goto af
	}
	am = al
ag:
	bA = m.G1
	if bA != 0 {
		goto ah
	}
	an = base.B2i32(f == 0)
ai:
	bB = m.G1
	if bB == 0 {
		goto aj
	}
ak:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(am == ao) != 0 {
		goto al
	}
	ap = f
am:
	aq = ap
an:
	bG = m.G1
	if bG == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bR = m.G1
	if bR == 1 {
		g = c
		h = z
		i = e
		j = y
		k = 0
		goto a
	}
	A = as
	goto s
ad:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto ae
ap:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ar
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = f
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ar
	as = 0
	goto e
af:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	am = bz
	goto ag
ah:
	an = al
	goto ai
aj:
	if an != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if bC&31 == 5 {
		aq = f
		goto an
	}
f:
	goto ak
al:
	m.StepsLeft = b - 1
	bE = Fn4370(m, f, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ap
	}
	ap = bE
	goto am
ao:
	as = aq
	goto e
t:
	if A != 2 {
		G = z
		B = A
		goto c
	}
	F = base.B2i32(c&1 == 0)
	goto u
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 1) != 0 {
		goto aq
	}
	au = F
ar:
	av = au
	goto w
aq:
	m.StepsLeft = b - 1
	bV = Fn4175(m, c)
	a = m.M
	b = m.StepsLeft
	at = 1
	bW = m.G1
	if bW == at {
		g = c
		h = F
		i = e
		j = A
		k = at
		goto a
	}
	au = bV
	goto ar
x:
	bY = *(*int32)(unsafe.Add(a, _consts[81]))
	aw = bY
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	X = c
	p = G
	t = B
	goto d
B:
	H = c
	goto C
D:
	if H != 0 {
		aH = H
		goto H
	}
	I = l + 12
	goto E
F:
	T = 0
	b3 = m.G1
	if b3 == 2 {
		goto as
	}
	J = I
	ay = T
at:
	ca = m.G1
	if ca == 2 {
		goto au
	}
	az = T
av:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	o = ay
	aB = T
ax:
	ci = m.G1
	if ci == 0 {
		goto ay
	}
az:
	ck = m.G1
	aC = 0
	if base.B2i32(ck == aC)|base.B2i32(az == aC) != 0 {
		goto aA
	}
	U = o
aB:
	cn = m.G1
	if cn == 0 {
		goto aC
	}
aD:
	aD = U
aE:
	co = m.G1
	if co == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cy = m.G1
	if cy == 1 {
		g = I
		h = n
		i = e
		j = C
		k = 2
		goto a
	}
	aG = aF
	goto G
as:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	J = b8
	ay = b9
	goto at
aG:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = J
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	aF = 0
	goto g
au:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	az = cg
	goto av
aw:
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aA
	aB = base.B2i32(aA == 0)
	goto ax
ay:
	if aB != 0 {
		goto h
	}
	if o&3 != 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if cj&31 == 5 {
		aD = o
		goto aE
	}
h:
	goto az
aA:
	m.StepsLeft = b - 1
	cl = Fn4368(m, o, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aG
	}
	U = cl
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(J))) = U
	goto aD
aF:
	aF = aD
	goto g
I:
	aI = 0
	V = base.B2i32(n&1 == aI)
	if V != aI {
		W = V
		goto J
	}
	X = V
	p = n >> 1
	t = C
	goto d
K:
	m.StepsLeft = b - 1
	cB = Fn4175(m, n)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		g = W
		h = n
		i = e
		j = C
		k = 3
		goto a
	}
	aJ = cB
	goto L
M:
	K = X
	goto N
O:
	m.StepsLeft = b - 1
	Fn3517(m, K, x)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = K
		h = p
		i = e
		j = t
		k = 4
		goto a
	}
	goto P
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = cH
	D = base.B2i32(e&-3 != 0)
	goto R
S:
	m.StepsLeft = b - 1
	cJ = Fn3315(m, L, p, D, x)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		g = L
		h = p
		i = D
		j = t
		k = 5
		goto a
	}
	u = cJ
	goto T
U:
	cM = m.G1
	if cM == 2 {
		goto aH
	}
	Y = u
	Z = 1
	aK = r
	aL = r
aI:
	cV = m.G1
	if cV == 2 {
		goto aJ
	}
	aM = r
aK:
	c2 = m.G1
	if c2 == 0 {
		goto aL
	}
	ac = Z
	ad = aK
	ae = aL
aM:
	dg = m.G1
	aP = 0
	if base.B2i32(dg == aP)|base.B2i32(aM == aP) != 0 {
		goto aN
	}
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
i:
	ds = m.G1
	if ds == 1 {
		g = u
		h = p
		i = D
		j = t
		k = 6
		goto a
	}
	goto V
aH:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 16
	cQ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Y = cR
	Z = cS
	aK = cU
	aL = cT
	goto aI
aQ:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = aQ
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = Y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ad
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	goto i
aJ:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aM = c1
	goto aK
aL:
	c3 = m.G0
	O = c3 - 16
	m.G0 = O
	v = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = v
	c4 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = v
	q = c4 + Z*28
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if c5 != 0 {
		goto aS
	}
aT:
	c7 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8&2147418113 == 1717960705 {
		goto aU
	}
	aN = q + 28
	db = *(*int32)(unsafe.Add(a, uint32(v)))
	dc = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(aN) < uint32(db+dc<<2) {
		q = aN
		goto aR
	}
	P = 0
b:
	ac = P
	ad = v
	ae = O
	goto aM
aV:
	aa = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dd&2 != 0 {
		P = aa
		goto b
	}
	aO = aa
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(aO-4)))
	ab = de & -4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if df&2 == 0 {
		aO = ab
		goto aW
	}
	P = ab
	goto b
aS:
	c6 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if c6 != 0 {
		goto aV
	}
	goto aT
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	P = da
	goto b
aN:
	aQ = 0
	m.StepsLeft = b - 1
	Fn6927(m, ad, ac, aQ, Y)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = ae + 16
	goto i
W:
	aR = x
	goto X
Y:
	aS = dt
	goto Z
aa:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(d == 7) != 0 {
		goto aX
	}
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	goto ab
aX:
	aT = 0
	dw = m.G1
	if dw == 2 {
		goto a0
	}
	aU = aT
a1:
	dD = m.G1
	if dD == 2 {
		goto a2
	}
	aV = aT
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	af = aU
a5:
	dM = m.G1
	aW = 0
	if base.B2i32(dM == aW)|base.B2i32(aV == aW) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
a9:
	dZ = m.G1
	if dZ == 1 {
		g = u
		h = p
		i = D
		j = t
		k = 7
		goto a
	}
	goto aY
a0:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aU = dC
	goto a1
ba:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aX
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + aY
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = af
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + aY
	goto a9
a2:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aV = dJ
	goto a3
a4:
	dL = *(*int32)(unsafe.Add(a, _consts[82]))
	af = dL
	goto a5
a6:
	aX = 0
	m.StepsLeft = b - 1
	Fn2269(m, af, 16880300, aX)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto ba
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.G0 = l + 16
	m.StepsLeft = b
	return u
}
func Fn3702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, d, ax int32
	var ay, az, r, s, t, bI, bJ, bK, bL, bM, bN, bO, l, bP, aA, aB int32
	var U, u, n, bQ, aC, bR, v, bS, aD, bT, aE, bU, aF, aG, w, x int32
	var bV, aH, bW, bX, c, bY, j, aI, V, bZ, b0, W, y, b1, X, aJ int32
	var Y, aK, aL, aM, aN, o, g, aO, z, p, b2, b3, b4, b5, Z, A int32
	var aa, b6, aP, b7, B, C, b8, D, b9, ca, cb, cc, cd, E, ce, cf int32
	var cg, ch, aQ, aR, F, aS, ci, cj, ck, cl, cm, cn, co, ab, cp, cq int32
	var ac, cr, G, k, ad, cs, aT, ct, cu, ae, cv, cw, cx, cy, aU, cz int32
	var cA, aV, aW, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ, aX, aY, cK int32
	var I, cL, cM, aZ, a0, cN, af, ag, ah, cO, ai, cP, cQ, cR, cS, cT int32
	var aj, cU, cV, cW, ak, al, a1, cX, cY, cZ, c0, c1, c2, c3, a2, c4 int32
	var a3, c5, c6, q, am, c7, a4, c8, a5, c9, da, h, db, dc, a6, J int32
	var a7, a8, a9, dd, de, df, dg, dh, di, dj, an, dk, dl, dm, ao, dn int32
	var ap, do, aq, K, ar, ba, dp, bb, bc, bd, be, as, bf, bg, bh, bi int32
	var bj, dq, at, bk, bl, bm, bn, bo, dr, bp, ds, dt, du, dv, dw, bq int32
	var dx, dy, au, br, dz, dA, dB, dC, dD, dE, dF, bs, dG, dH, L, dI int32
	var av, aw, dJ, bt, dK, dL, dM, dN, dO, dP, dQ, dR, bu, dS, dT, dU int32
	var dV, dW, N, O, P, Q, R, S, T, dX, dY, dZ, d0, d1, d2, i int32
	var d3, d4, d5 int32
	var bv int64
	e = 0
	bw = m.G1
	if bw == 2 {
		goto f
	}
	d = l0
	ax = e
	ay = e
	az = e
	r = e
	s = e
	t = e
g:
	bI = m.G1
	if bI == 2 {
		goto h
	}
	l = e
i:
	bP = m.G1
	if bP == 0 {
		goto j
	}
	U = ax
	u = ay
	n = az
k:
	bQ = m.G1
	if bQ == 0 {
		goto l
	}
	w = U
	x = u
m:
	bV = m.G1
	aH = 0
	if base.B2i32(bV == aH)|base.B2i32(l == aH) != 0 {
		goto n
	}
	c = r
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aK = w
	aL = x
	aM = n
	aN = s
	o = t
q:
	g = aK
	aO = aL
	z = aM
	p = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	A = aO
	aa = z
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	B = A
	C = aa
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	I = p
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	af = B
	ag = C
	ah = I
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ap = af
B:
	do = m.G1
	if do == 0 {
		goto C
	}
	bb = g
	bc = ap
	bd = ag
	be = o
D:
	as = bb
	bf = bc
	bg = bd
	bh = c
	bi = ah
	bj = be
E:
	dq = m.G1
	if dq == 0 {
		goto F
	}
	at = as
	bk = bf
	bl = bg
	bm = bh
	bn = bi
	bo = bj
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	dW = m.G1
	if dW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 28
	bA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = bB
	ax = bC
	ay = bH
	az = bD
	r = bE
	s = bG
	t = bF
	goto g
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = R
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 28
	m.StepsLeft = b
	return 0
h:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto i
j:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+80)))
	U = aA
	u = base.B2i32(aB == 0)
	n = aB
	goto k
l:
	if u == 0 {
		goto K
	}
	v = U
L:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v+86))))
	if bS&128 == 0 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v+80)))
	aE = bT + 24
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = aE
	aG = bU
N:
	w = aG
	x = aF
	goto m
K:
	aC = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if aC != 0 {
		as = aC
		bf = u
		bg = n
		bh = r
		bi = s
		bj = t
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = bR
	goto L
M:
	aD = *(*int32)(unsafe.Add(a, uint32(v+88)))
	aF = aD
	aG = aD & 8191
	goto N
n:
	m.StepsLeft = b - 1
	bW = Fn2812(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		N = w
		O = x
		P = n
		Q = r
		R = s
		S = t
		T = 0
		goto a
	}
	c = bW
	goto o
p:
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(j+86))))
	if V&128 == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j+80)))
	W = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	if 1073741824 <= uint32(W) {
		at = W
		bk = x
		bl = j
		bm = c
		bn = V
		bo = aI
		goto G
	}
	y = W
P:
	b1 = base.B2i32(y == 0)
	if y == 0 {
		Y = b1
		goto c
	}
	X = y << 2
	aJ = base.B2i32(X == 0)
	if X == 0 {
		Y = aJ
		goto c
	}
	base.MemoryCopy(m, c, aI, X)
	Y = aJ
c:
	aK = 0
	aL = Y
	aM = j
	aN = V
	o = d + 4
	goto q
O:
	bZ = *(*int32)(unsafe.Add(a, uint32(j+88)))
	y = bZ & 8191
	goto P
s:
	if p&128 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(z+80)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+24)))
	Z = b5
R:
	A = base.B2i32(uint32(Z) <= uint32(g))
	aa = Z
	goto t
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(z+88)))
	Z = b3 & 8191
	goto R
u:
	if A != 0 {
		af = A
		ag = aa
		ah = p
		goto z
	}
	aP = c + g<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = b7
	C = aP
	goto v
w:
	D = 0
	b9 = m.G1
	if b9 == 2 {
		goto S
	}
	aQ = D
	aR = D
	F = B
	aS = D
T:
	ci = m.G1
	if ci == 2 {
		goto U
	}
	ab = D
V:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	G = aQ
	k = aR
	ad = aS
X:
	cs = m.G1
	aT = 0
	if base.B2i32(cs == aT)|base.B2i32(ab == aT) != 0 {
		goto Y
	}
	ae = G
Z:
	cv = m.G1
	if cv == 0 {
		goto aa
	}
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ab == 1) != 0 {
		goto ac
	}
ad:
	cA = m.G1
	if cA == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = 1
	cK = m.G1
	if cK == aY {
		N = g
		O = B
		P = C
		Q = c
		R = p
		S = o
		T = aY
		goto a
	}
	I = aX
	goto x
S:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(E)))
	cf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aQ = ch
	aR = cf
	F = ce
	aS = cg
	goto T
e:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ad
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 16
	aX = 0
	goto d
U:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ab = co
	goto V
W:
	cq = m.G0
	ac = cq - 16
	m.G0 = ac
	cr = *(*int32)(unsafe.Add(a, _consts[83]))
	G = cr
	k = ac
	ad = ac + 12
	goto X
Y:
	m.StepsLeft = b - 1
	ct = Fn5738(m, G, F, ad)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		aV = G
		aW = 0
		goto e
	}
	ae = ct
	goto Z
aa:
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		goto ab
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.G0 = k + 16
	aX = cx
	goto d
ac:
	m.StepsLeft = b - 1
	Fn2289(m, 16823646, k)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cz = m.G1
	if cz == aU {
		aV = ae
		aW = aU
		goto e
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[84]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = aZ + 86
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	g = g + cM
	aO = a0
	z = aZ
	p = cN
	goto r
A:
	ai = 0
	cP = m.G1
	if cP == 2 {
		goto af
	}
	ak = d
	al = ai
	a1 = ai
ag:
	cX = m.G1
	if cX == 2 {
		goto ah
	}
	a2 = ai
ai:
	c4 = m.G1
	if c4 == 0 {
		goto aj
	}
	q = ak
	am = a1
ak:
	c7 = m.G1
	if q != 0 {
		goto al
	}
	a4 = 1
am:
	if a4 != 0 {
		goto an
	}
	a9 = q
ao:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dn = m.G1
	if dn == 1 {
		N = g
		O = af
		P = ag
		Q = c
		R = ah
		S = o
		T = 2
		goto a
	}
	ap = ao
	goto B
af:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 12
	cT = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = cU
	al = cV
	a1 = cW
	goto ag
aq:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = q
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	ao = 0
	goto b
ah:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a2 = c3
	goto ai
aj:
	a3 = ak + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+80)))
	q = c6
	am = a3
	goto ak
al:
	a4 = c7
	goto am
an:
	c8 = m.G1
	a5 = 0
	if base.B2i32(c8 == a5)|base.B2i32(a2 == a5) != 0 {
		goto ar
	}
	h = al
as:
	db = m.G1
	if db == 0 {
		goto at
	}
	a8 = q
au:
	a9 = a8
	goto ao
ar:
	m.StepsLeft = b - 1
	c9 = Fn2867(m, 24)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aq
	}
	h = c9
	goto as
at:
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bv
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	a6 = dc + 80
	J = *(*int32)(unsafe.Add(a, uint32(a6)))
	if J != 0 {
		goto av
	}
	a7 = h
aw:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if J == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn2888(m, h)
	a = m.M
	b = m.StepsLeft
	a8 = J
	goto au
av:
	a7 = J
	goto aw
ax:
	ao = h
	goto b
ap:
	ao = a9
	goto b
C:
	aq = ap + 16
	K = *(*int32)(unsafe.Add(a, uint32(aq)))
	if K != 0 {
		goto ay
	}
	ar = c
az:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if K == 0 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ba+86))))
	if dp&128 != 0 {
	}
	m.StepsLeft = b - 1
	Fn2888(m, c)
	a = m.M
	b = m.StepsLeft
	bb = K
	bc = aq
	bd = ba
	be = ar
	goto D
ay:
	ar = K
	goto az
aA:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b
	return as
H:
	bp = 0
	ds = m.G1
	if ds == 2 {
		goto aB
	}
	au = 4
	br = bp
aC:
	dz = m.G1
	if dz == 2 {
		goto aD
	}
	bs = bp
aE:
	dG = m.G1
	if dG == 0 {
		goto aF
	}
	av = au
	aw = br
aG:
	dJ = m.G1
	bt = 0
	if base.B2i32(dJ == bt)|base.B2i32(bs == bt) != 0 {
		goto aH
	}
aI:
	dL = m.G1
	if dL == 0 {
		goto aJ
	}
aK:
	dV = m.G1
	if dV == 1 {
		N = at
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bo
		T = 3
		goto a
	}
	goto I
aB:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bq)))
	dy = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	au = dx
	br = dy
	goto aC
aL:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = av
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aw
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	goto aK
aD:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bs = dF
	goto aE
aF:
	dH = m.G0
	L = dH - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L))) = au
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	dI = *(*int32)(unsafe.Add(a, _consts[53]))
	av = dI
	aw = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2269(m, av, 16928276, aw)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aL
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, aZ, g int32
	var o, X, p, h, aq, ar, as, a0, a1, a2, a3, a4, a5, a6, j, a7 int32
	var a8, H, k, c, I, Y, e, at, a9, Z, J, ba, au, z, aa, q int32
	var ab, av, ac, ad, bb, aw, ae, af, K, bc, L, ax, bd, ag, N, be int32
	var ay, O, ah, P, Q, bf, R, ai, az, bg, aA, aB, A, B, C, bh int32
	var l, aC, aj, r, d, bi, ak, bj, bk, al, bl, D, bm, aD, bn, bo int32
	var am, bp, S, bq, an, br, bs, ao, bt, T, bu, aE, bv, bw, E, bx int32
	var aF, aG, s, U, by, aH, bz, bA, t, bB, ap, aI, V, n, bC, aJ int32
	var bD, bE, F, bF, aK, bG, aL, bH, bI, W, bJ, aM, bK, u, v, w int32
	var x, y, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bf
	G = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	g = l0
	o = l1
	X = l2
	p = l3
	h = l4
	aq = G
	ar = G
	as = G
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = G
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	l = X
	aC = l5
	aj = aq
	r = ar
	d = as
k:
	bi = m.G1
	if bi == 0 {
		goto l
	}
	D = aj
m:
	bm = m.G1
	aD = 0
	if base.B2i32(bm == aD)|base.B2i32(j == aD) != 0 {
		goto n
	}
	am = o
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	S = am
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	ao = S
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	T = ao
u:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	E = D
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	s = T
	U = E
d:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
	t = r
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	V = h
	n = U
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(j == 4) != 0 {
		goto C
	}
	F = t
D:
	bF = m.G1
	if bF == 0 {
		goto E
	}
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 5) != 0 {
		goto G
	}
	W = l
H:
	bJ = m.G1
	if bJ == 0 {
		goto I
	}
e:
	bK = m.G1
	if bK == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = aS
	o = aT
	X = aU
	p = aV
	h = aW
	aq = aX
	ar = aY
	as = aZ
	goto g
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = y
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto i
j:
	a8 = m.G0
	H = a8 - 48
	m.G0 = H
	k = *(*int32)(unsafe.Add(a, uint32(l5 - -64)))
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	I = *(*int32)(unsafe.Add(a, uint32(l5+60)))
	Y = *(*int32)(unsafe.Add(a, uint32(I+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l5+112)))
	at = Y + e<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(a9) <= uint32(c) {
		goto L
	}
	aw = e - 8
	if uint32(e) < uint32(aw) {
		goto M
	}
	ae = aw
N:
	af = at - 4
	K = e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = base.B2i32(uint32(K) <= uint32(ae))
	if uint32(K) <= uint32(ae) {
		ag = bc
		goto c
	}
	L = K - 1
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = base.B2i32(uint32(c) < uint32(ax))
	if uint32(c) < uint32(ax) {
		af = af - 4
		K = L
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = L
	A = L + k
	B = L
	C = bd
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = A
	aC = base.B2i32(bh&16 == 0)
	aj = B
	r = C
	d = H
	goto k
c:
	N = H + 40
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(I+8)))
	O = 0
	ah = be - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(uint32(ah-O)>>1) + O
	Q = *(*int32)(unsafe.Add(a, uint32(ay+P<<2)))
	if c == Q {
		goto Q
	}
	bf = base.B2i32(uint32(Q) < uint32(c))
	if uint32(Q) < uint32(c) {
		goto R
	}
	R = O
S:
	if uint32(Q) < uint32(c) {
		goto T
	}
	ai = P - 1
U:
	if uint32(R) <= uint32(ai) {
		O = R
		ah = ai
		goto P
	}
	az = R - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = az + k
	bg = *(*int32)(unsafe.Add(a, uint32(ay+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c - bg
V:
	aA = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aB = aA - k
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = aB
	A = aA
	B = aB
	C = ag
	goto b
L:
	Z = e + 1
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(Z) < uint32(J) {
		goto W
	}
X:
	A = e + k
	B = e
	C = J
	goto b
Y:
	au = e + 9
	if uint32(au) < uint32(J) {
		goto Z
	}
	z = J
aa:
	if uint32(z) <= uint32(Z) {
		ag = z
		goto c
	}
	aa = Y + e<<2 + 4
	q = e
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c) < uint32(ab) {
		goto ac
	}
	av = base.B2i32(ab != c)
	if av == 0 {
		goto ad
	}
	ad = q + 1
	bb = base.B2i32(z-1 != ad)
	if z-1 != ad {
		aa = aa + 4
		q = ad
		goto ab
	}
	ag = bb
	goto c
W:
	ba = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	if uint32(ba) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	z = au
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = q
	A = q + k
	B = q
	C = ab
	goto b
ad:
	ac = q + 1
	*(*int32)(unsafe.Add(a, uint32(l5+112))) = ac
	A = ac + k
	B = ac
	C = av
	goto b
M:
	ae = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = k + P
	goto V
R:
	R = P + 1
	goto S
T:
	ai = ah
	goto U
l:
	if aC != 0 {
		s = o
		U = aj
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak+100)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk&1 == 0 {
		s = o
		U = ak
		goto d
	}
	al = ak + 84
	bl = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bl + 1
	D = al
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn6205(m, o)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		u = o
		v = h
		w = D
		x = r
		y = 0
		goto a
	}
	am = bn
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = d + 40
	goto q
r:
	an = 1
	m.StepsLeft = b - 1
	br = Fn2385(m, 0, S, an)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == an {
		u = S
		v = h
		w = D
		x = r
		y = an
		goto a
	}
	ao = br
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ao
	T = d + 32
	goto u
v:
	aE = 1
	m.StepsLeft = b - 1
	bv = Fn3691(m, g, l, p, 11, aE, T)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == aE {
		u = T
		v = h
		w = D
		x = r
		y = 2
		goto a
	}
	E = bv
	goto w
x:
	aF = h + 12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(E+8))) = aG
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(aG+4))) = E
	goto e
y:
	aH = 0
	m.StepsLeft = b - 1
	bz = Fn3688(m, g, l, p, 14, aH, aH)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		u = s
		v = h
		w = U
		x = r
		y = 3
		goto a
	}
	t = bz
	goto z
A:
	ap = h + 12
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aI
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(aI+4))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	V = d + 16
	n = ap
	goto B
C:
	aJ = 1
	m.StepsLeft = b - 1
	bD = Fn3691(m, g, l, p, 7, aJ, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == aJ {
		u = s
		v = V
		w = n
		x = t
		y = 4
		goto a
	}
	F = bD
	goto D
E:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(F+8))) = aK
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(aK+4))) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	goto F
G:
	aL = 1
	m.StepsLeft = b - 1
	bH = Fn3691(m, g, l, p, 37, aL, d)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aL {
		u = s
		v = V
		w = n
		x = F
		y = 5
		goto a
	}
	W = bH
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	*(*int32)(unsafe.Add(a, uint32(aM+4))) = W
	goto e
J:
	m.G0 = d + 48
	goto K
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cj, ck, cl, cm, cn, o, co, cp, cq, cr, cs, ct, cu, cv, P int32
	var p, d, ak, aY, al, B, aZ, cw, cx, cy, cz, cA, cB, cC, e, cD int32
	var a0, a1, am, Q, cE, a2, a3, cF, cG, cH, cI, cJ, a4, cK, cL, R int32
	var a5, cM, an, cN, cO, cP, cQ, cR, cS, cT, cU, a6, cV, cW, ao, cX int32
	var a7, cY, cZ, ap, c0, c1, c2, c3, c4, c5, a8, c6, c7, c8, a9, c9 int32
	var q, da, db, S, dc, ba, bb, bc, dd, T, aq, de, bd, df, dg, dh int32
	var di, dj, U, dk, dl, dm, dn, ar, V, W, be, do, dp, dq, dr, ds int32
	var dt, du, as, dv, dw, bf, C, dx, bg, dy, dz, at, dA, au, dB, av int32
	var dC, dD, bh, dE, bi, bj, dF, dG, dH, dI, dJ, dK, X, dL, dM, dN int32
	var bk, bl, dO, aw, dP, c, bm, dQ, Y, dR, bn, dS, dT, dU, dV, dW int32
	var dX, dY, D, dZ, d0, d1, d2, d3, d4, d5, bo, d6, d7, d8, bp, bq int32
	var ax, d9, br, ay, ea, eb, bs, ec, ed, ee, ef, eg, eh, bt, ei, ej int32
	var ek, el, em, bu, en, w, eo, bv, ep, eq, bw, bx, er, Z, aa, t int32
	var es, et, eu, ev, ew, ex, az, ey, ez, eA, aA, aB, aC, eB, eC, eD int32
	var eE, eF, eG, eH, eI, by, eJ, eK, u, eL, eM, eN, eO, eP, eQ, eR int32
	var aD, eS, eT, eU, bz, eV, aE, eW, bA, bB, f, eX, ab, eY, ac, eZ int32
	var bC, ad, e0, aF, x, bD, bE, bF, bG, aG, bH, bI, bJ, aH, bK, bL int32
	var e1, E, bM, r, aI, aJ, e2, bN, e3, e4, e5, e6, e7, bO, e8, e9 int32
	var ae, bP, fa, aK, fb, fc, fd, fe, ff, fg, fh, fi, bQ, fj, fk, aL int32
	var fl, bR, fm, fn, aM, fo, fp, fq, fr, fs, ft, bS, fu, fv, fw, bT int32
	var fx, af, fy, ag, fz, bU, fA, fB, fC, fD, fE, fF, fG, F, fH, fI int32
	var fJ, fK, fL, fM, fN, bV, fO, fP, fQ, bW, bX, aN, fR, bY, aO, fS int32
	var fT, bZ, fU, fV, fW, fX, fY, fZ, b0, f0, f1, f2, f3, f4, b1, f5 int32
	var y, f6, b2, f7, f8, f9, b3, ga, gb, gc, gd, G, ge, b4, z, A int32
	var gf, b5, b6, aP, b7, b8, ah, b9, gg, ca, gh, gi, gj, ai, H, I int32
	var J, K, gk, cb, gl, gm, gn, gp, gq, L, gr, gs, gt, gu, gv, aQ int32
	var aR, aS, aT, aU, gw, gx, gy, gz, gA, gB, gC, aV, gD, cc, gE, gF int32
	var aj, gG, cd, gH, gI, ce, cf, gJ, gK, gL, gM, gN, gO, N, gP, gQ int32
	var gR, cg, gS, O, gT, gU, gV, gW, aW, gX, gY, gZ, ch, ci, g0, g int32
	var h, i, j, k, l, n, g1, g2, g3, g4, g5, g6, s, g7, g8, g9 int32
	var aX int64
	_ = gc
	v = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	P = l0
	p = l1
	d = l2
	ak = l3
	aY = v
	al = v
	B = v
	aZ = v
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	e = v
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	am = aY
	Q = aZ
u:
	cE = m.G1
	a2 = 0
	if base.B2i32(cE == a2)|base.B2i32(e == a2) != 0 {
		goto v
	}
	q = am
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	S = al
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	T = P
	aq = S
A:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	aw = T
C:
	dP = m.G1
	if dP == 0 {
		ci = aw
		goto D
	}
	c = aw
	bm = aq
E:
	dQ = m.G1
	if dQ == 0 {
		goto F
	}
	Y = bm
G:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	w = p
I:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	Z = w
	aa = Y
	t = B
K:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	aE = Z
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	r = aE
	aI = q
	aJ = aa
O:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	af = aI
Q:
	fy = m.G1
	if fy == 0 {
		goto R
	}
	ag = aJ
S:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	y = af
U:
	f6 = m.G1
	if f6 == 0 {
		goto V
	}
	ai = r
	H = d
	I = y
	J = ag
	K = t
W:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
	O = ai
Y:
	gT = m.G1
	if gT == 0 {
		goto Z
	}
aa:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	aW = O
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	ch = c
ae:
	ci = ch
D:
	g0 = m.G1
	if g0 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = co
	p = cv
	d = cp
	ak = cq
	aY = cr
	al = cs
	B = ct
	aZ = cu
	goto q
a:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = n
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = Q
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	e = cC
	goto s
t:
	a0 = m.G0
	a1 = a0 - 16
	m.G0 = a1
	am = a0
	Q = a1
	goto u
v:
	a3 = 0
	cF = m.G1
	if cF == 2 {
		goto ag
	}
	R = p
	a5 = a3
ah:
	cM = m.G1
	if cM != 0 {
		goto ai
	}
	an = 0
aj:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto ak
	}
	a6 = a3
al:
	if base.B2i32(cN == 0)|base.B2i32(a6 == 0) != 0 {
		goto am
	}
	ao = R
an:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = m.G1
	if c9 == 1 {
		g = P
		h = p
		i = d
		j = am
		k = al
		l = B
		n = 0
		goto a
	}
	q = a9
	goto w
ap:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = R
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = an
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a9 = 0
	goto e
ag:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	R = cK
	a5 = cL
	goto ah
ai:
	an = a5
	goto aj
ak:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a6 = cU
	goto al
am:
	m.StepsLeft = b - 1
	cV = Fn1843(m, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto ap
	}
	ao = cV
	goto an
ao:
	if ao < 0 {
		ap = an
		goto f
	}
	a7 = ao & 16777215
	cY = *(*int32)(unsafe.Add(a, _consts[22]))
	if cY <= a7 {
		ap = 0
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a7<<4)+uint32(_consts[23])))
	ap = cZ
f:
	a9 = ap
	goto e
x:
	db = *(*int32)(unsafe.Add(a, uint32(q+12)))
	S = base.B2i32(db != 1)
	goto y
z:
	if S == 0 {
		goto aq
	}
	bc = S
ar:
	dd = *(*int32)(unsafe.Add(a, _consts[53]))
	T = dd
	aq = bc
	goto A
aq:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q+71))))
	bb = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		c = P
		bm = bb
		goto E
	}
	bc = bb
	goto ar
B:
	bd = 0
	df = m.G1
	if df == 2 {
		goto as
	}
	ar = T
	V = 16846484
	W = 23
	be = bd
at:
	do = m.G1
	if do == 2 {
		goto au
	}
	as = bd
av:
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	C = be
ax:
	dx = m.G1
	bg = 0
	if base.B2i32(dx == bg)|base.B2i32(as == bg) != 0 {
		goto ay
	}
	at = V
az:
	dA = m.G1
	if dA == 0 {
		goto aA
	}
	au = at
aB:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(as == 1) != 0 {
		goto aC
	}
	bh = W
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = 1
	dO = m.G1
	if dO == bl {
		g = T
		h = p
		i = d
		j = q
		k = aq
		l = B
		n = bl
		goto a
	}
	aw = bk
	goto C
as:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 16
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(U)))
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ar = dk
	V = dn
	W = dl
	be = dm
	goto at
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bk = 0
	goto g
au:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	as = du
	goto av
aw:
	dw = m.G0
	bf = dw - 16
	m.G0 = bf
	C = bf
	goto ax
ay:
	m.StepsLeft = b - 1
	dy = Fn5817(m, V, W)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bi = V
		bj = 0
		goto h
	}
	at = dy
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = at
	au = C + 12
	goto aB
aC:
	av = 1
	m.StepsLeft = b - 1
	dC = Fn4361(m, av, au, ar)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == av {
		bi = au
		bj = av
		goto h
	}
	bh = dC
	goto aD
aE:
	m.G0 = C + 16
	bk = bh
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	Y = c + 20
	goto G
H:
	bn = 0
	dS = m.G1
	if dS == 2 {
		goto aF
	}
	D = p
aG:
	dZ = m.G1
	if dZ == 2 {
		goto aH
	}
	bo = bn
aI:
	d6 = m.G1
	d7 = m.G1
	if d7 != 0 {
		goto aJ
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bp = d8 & 8
aK:
	if bp != 0 {
		goto aL
	}
	bq = 1
aM:
	ax = 0
	d9 = m.G1
	if base.B2i32(d9 == ax)|base.B2i32(bo == ax) != 0 {
		goto aN
	}
	br = ax
aO:
	if br != 0 {
		goto aP
	}
	bs = D
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	en = m.G1
	if en == 1 {
		g = c
		h = p
		i = d
		j = q
		k = Y
		l = B
		n = 2
		goto a
	}
	w = bu
	goto I
aF:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	D = dY
	goto aG
aS:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ay
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + bt
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = D
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + bt
	bu = 0
	goto i
aH:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bo = d5
	goto aI
aJ:
	bp = bn
	goto aK
aL:
	bq = d6
	goto aM
aN:
	br = bq
	goto aO
aP:
	ay = 0
	m.StepsLeft = b - 1
	ea = Fn5806(m, ay, D, ay)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto aS
	}
	bs = ea
	goto aQ
aR:
	bu = bs
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = w
	bv = w + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ep&32 != 0 {
		goto aT
	}
	bw = bv
aU:
	bx = 12
	er = *(*int32)(unsafe.Add(a, uint32(w+bx)))
	Z = er
	aa = bw
	t = c + bx
	goto K
aT:
	eq = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = eq
	goto aU
L:
	et = m.G1
	if et == 2 {
		goto aV
	}
	aA = Z
	aB = v
	aC = aa
aW:
	eB = m.G1
	eC = m.G1
	if eC == 2 {
		goto aX
	}
	by = 0
aY:
	if base.B2i32(eB == 0)|base.B2i32(by == 0) != 0 {
		goto aZ
	}
	u = aB
a0:
	eL = m.G1
	if eL == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eV = m.G1
	if eV == 1 {
		g = c
		h = Z
		i = d
		j = q
		k = aa
		l = t
		n = 3
		goto a
	}
	aE = bz
	goto M
aV:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	ez = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = ez
	aB = eA
	aC = ey
	goto aW
a2:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	bz = 0
	goto j
aX:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	by = eI
	goto aY
aZ:
	m.StepsLeft = b - 1
	eJ = Fn2867(m, 32)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto a2
	}
	u = eJ
	goto a0
a1:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aX
	bz = u
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	bA = c + 8
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	f = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if f&3 == 0 {
		x = f
		goto b
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eX == 0 {
		goto a3
	}
	ab = f + 1
	if ab&3 == 0 {
		x = ab
		goto b
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if eY == 0 {
		E = ab
		goto c
	}
	ac = f + 2
	if ac&3 == 0 {
		x = ac
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eZ == 0 {
		E = ac
		goto c
	}
	bC = 3
	ad = f + bC
	if ad&bC == 0 {
		x = ad
		goto b
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if e0 == 0 {
		E = ad
		goto c
	}
	aF = f + 4
	if aF&3 != 0 {
		E = aF
		goto c
	}
	x = aF
b:
	bD = x - 5
	bE = x - 4
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 4
	bG = bD + bF
	aG = bE + bF
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bI = -2139062144
	if (16843008-bH|bH)&bI == bI {
		bD = bG
		bE = aG
		goto a4
	}
	bJ = bG
	aH = aG
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 1
	bL = bJ + bK
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if e1 != 0 {
		bJ = bL
		aH = aH + bK
		goto a5
	}
	E = bL
c:
	bM = E - f
a6:
	m.StepsLeft = b - 1
	Fn7857(m, bB+20, f, bM)
	a = m.M
	b = m.StepsLeft
	r = bA
	aI = f
	aJ = bB
	goto O
a3:
	bM = 0
	goto a6
P:
	bN = 0
	e3 = m.G1
	if e3 == 2 {
		goto a7
	}
	ae = d
	bP = bN
a8:
	fa = m.G1
	if fa != 0 {
		goto a9
	}
	aK = 0
ba:
	fb = m.G1
	fc = m.G1
	if fc == 2 {
		goto bb
	}
	bQ = bN
bc:
	if base.B2i32(fb == 0)|base.B2i32(bQ == 0) != 0 {
		goto bd
	}
	aL = ae
be:
	fl = m.G1
	if fl == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fx = m.G1
	if fx == 1 {
		g = c
		h = r
		i = d
		j = aI
		k = aJ
		l = t
		n = 4
		goto a
	}
	af = bT
	goto Q
bg:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = ae
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aK
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	bT = 0
	goto k
a7:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 8
	e7 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ae = e8
	bP = e9
	goto a8
a9:
	aK = bP
	goto ba
bb:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	bQ = fi
	goto bc
bd:
	m.StepsLeft = b - 1
	fj = Fn1843(m, ae)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bg
	}
	aL = fj
	goto be
bf:
	if aL < 0 {
		aM = aK
		goto l
	}
	bR = aL & 16777215
	fm = *(*int32)(unsafe.Add(a, _consts[22]))
	if fm <= bR {
		aM = 0
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[23])))
	aM = fn
l:
	bT = aM
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	*(*int32)(unsafe.Add(a, uint32(c+108))) = af
	ag = c + 28
	goto S
T:
	bU = 0
	fA = m.G1
	if fA == 2 {
		goto bh
	}
	F = d
bi:
	fH = m.G1
	if fH == 2 {
		goto bj
	}
	bV = bU
bk:
	fO = m.G1
	fP = m.G1
	if fP != 0 {
		goto bl
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	bW = fQ & 8
bm:
	if bW != 0 {
		goto bn
	}
	bX = 1
bo:
	aN = 0
	fR = m.G1
	if base.B2i32(fR == aN)|base.B2i32(bV == aN) != 0 {
		goto bp
	}
	bY = aN
bq:
	if bY != 0 {
		goto br
	}
	bZ = F
bs:
	fU = m.G1
	if fU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f5 = m.G1
	if f5 == 1 {
		g = c
		h = r
		i = d
		j = af
		k = ag
		l = t
		n = 5
		goto a
	}
	y = b1
	goto U
bh:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	F = fG
	goto bi
bu:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = aO
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	b0 = 4
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + b0
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = F
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + b0
	b1 = 0
	goto m
bj:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	bV = fN
	goto bk
bl:
	bW = bU
	goto bm
bn:
	bX = fO
	goto bo
bp:
	bY = bX
	goto bq
br:
	aO = 0
	m.StepsLeft = b - 1
	fS = Fn5806(m, aO, F, aO)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bu
	}
	bZ = fS
	goto bs
bt:
	b1 = bZ
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	b2 = y + 16
	f7 = *(*int32)(unsafe.Add(a, uint32(r)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if f8&32 != 0 {
		goto bv
	}
	b3 = b2
bw:
	ga = *(*int32)(unsafe.Add(a, uint32(y+12)))
	m.StepsLeft = b - 1
	Fn7857(m, f7+8, b3, ga)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	gc = Fn7578(m, 16919714, 3, gb+40)
	a = m.M
	b = m.StepsLeft
	gd = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = G
	ge = *(*int32)(unsafe.Add(a, uint32(G+108)))
	if uint32(ge) < 4 {
		ah = -1
		goto d
	}
	b4 = G + 104
	m.StepsLeft = b - 1
	Fn6364(m, b4)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	A = *(*int32)(unsafe.Add(a, uint32(G+100)))
	gf = base.B2i32(uint32(A) <= uint32(z))
	if gf == 0 {
		goto bx
	}
	b5 = (z-A)>>2 + 1
by:
	b6 = *(*int32)(unsafe.Add(a, uint32(G+108)))
	aP = int32(uint32(b6) >> 2)
	if aP != 0 {
		goto bz
	}
bA:
	if uint32(A) <= uint32(z) {
		goto bB
	}
	b8 = (A - z) >> 2
bC:
	ah = (aP + 1073739776 - b8) << 2
d:
	*(*int32)(unsafe.Add(a, uint32(gd+28))) = ah
	b9 = 4
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	gh = *(*int32)(unsafe.Add(a, uint32(ca)))
	gi = *(*int32)(unsafe.Add(a, uint32(ca+b9)))
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = gj
	H = c + b9
	I = gg
	J = gh
	K = gi
	goto W
bv:
	f9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = f9
	goto bw
bx:
	b5 = (A - z) >> 2
	goto by
bz:
	b7 = 0
	if uint32(b6) < 8196 {
		ah = b7
		goto d
	}
	if uint32(aP-2048) < uint32(b5) {
		ah = b7
		goto d
	}
	goto bA
bB:
	b8 = (z-A)>>2 + 1
	goto bC
X:
	cb = 0
	gl = m.G1
	if gl == 2 {
		goto bD
	}
	aQ = I
	aR = J
	aS = K
	aT = ai
	aU = cb
bE:
	gw = m.G1
	if gw == 2 {
		goto bF
	}
	aV = cb
bG:
	gD = m.G1
	cc = 0
	if base.B2i32(gD == cc)|base.B2i32(aV == cc) != 0 {
		goto bH
	}
	aj = aU
bI:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aV == 1) != 0 {
		goto bJ
	}
bK:
	gI = m.G1
	if gI == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gS = m.G1
	if gS == 1 {
		g = c
		h = ai
		i = H
		j = I
		k = J
		l = K
		n = 6
		goto a
	}
	O = cg
	goto Y
bD:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 20
	gq = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(L)))
	gs = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aQ = gr
	aR = gs
	aS = gt
	aT = gu
	aU = gv
	goto bE
o:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cf
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ce
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 20
	cg = 0
	goto n
bF:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	aV = gC
	goto bG
bH:
	m.StepsLeft = b - 1
	gE = Fn2867(m, 576)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		ce = aU
		cf = 0
		goto o
	}
	aj = gE
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn7633(m, aQ, aj, aR, aS, aT)
	a = m.M
	b = m.StepsLeft
	cd = 1
	gH = m.G1
	if gH == cd {
		ce = aj
		cf = cd
		goto o
	}
	goto bK
bL:
	cg = aj
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(H))) = O
	goto aa
ab:
	m.StepsLeft = b - 1
	gV = Fn7640(m, O)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		g = c
		h = O
		i = H
		j = I
		k = J
		l = K
		n = 7
		goto a
	}
	aW = gV
	goto ac
ad:
	m.StepsLeft = b - 1
	gY = Fn3765(m, c, aW, ak)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		g = c
		h = aW
		i = H
		j = I
		k = J
		l = K
		n = 8
		goto a
	}
	ch = gY
	goto ae
af:
	m.G0 = Q + 16
	m.StepsLeft = b
	return ci
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, l, i, z, A, d, am, an, ao, ap, aq, bg, bh, bi, bj, bk int32
	var bl, bm, n, bn, bo, I, o, ar, c, J, K, j, as, bp, S, T int32
	var bq, at, U, B, V, W, au, av, aw, ax, ay, X, Y, Z, az, br int32
	var aA, L, bs, aB, N, aa, O, P, bt, Q, ab, aC, bu, aD, aE, C int32
	var D, bv, R, e, ac, q, E, bw, aF, bx, ad, g, by, aG, aH, bz int32
	var bA, bB, F, bC, aI, bD, bE, aJ, bF, ae, bG, G, bH, aK, aL, aM int32
	var bI, aN, af, ag, ah, bJ, aO, bK, bL, r, bM, ai, aP, aQ, aj, k int32
	var bN, aR, aS, aT, bO, bP, s, bQ, aU, bR, ak, bS, aV, bT, bU, H int32
	var bV, aW, al, aX, aY, aZ, a0, bW, bX, bY, t, u, v, w, x, y int32
	var bZ, b0, b1, b2, b3, b4, h, b5, b6, b7 int32
	_ = bt
	p = 0
	a1 = m.G1
	if a1 == 2 {
		goto e
	}
	l = l0
	i = l1
	z = l2
	A = l3
	d = l4
	am = p
	an = p
	ao = p
	ap = p
	aq = p
f:
	bg = m.G1
	if bg == 2 {
		goto g
	}
	n = p
h:
	bn = m.G1
	if bn == 0 {
		goto i
	}
	R = am
	e = an
	ac = ao
	q = ap
	E = aq
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	ad = R
	g = ac
l:
	by = m.G1
	aG = 0
	if base.B2i32(by == aG)|base.B2i32(n == aG) != 0 {
		goto m
	}
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	F = ad
p:
	bC = m.G1
	if F != 0 {
		goto q
	}
	aI = 1
r:
	if aI != 0 {
		goto s
	}
	G = F
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	ag = i
	ah = G
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	r = q
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	aj = ag
	k = ah
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
	s = r
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	ak = aj
D:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 4) != 0 {
		goto E
	}
	H = e
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	al = ak
	aX = k
	aY = H
	aZ = g
	a0 = s
H:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(n == 5) != 0 {
		goto I
	}
c:
	bY = m.G1
	if bY == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
e:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 40
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = a6
	i = bf
	z = a7
	A = a8
	d = a9
	am = ba
	an = bb
	ao = bc
	ap = bd
	aq = be
	goto f
a:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = y
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = E
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 40
	m.StepsLeft = b
	return
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	n = bm
	goto h
i:
	bo = m.G0
	I = bo - 16
	m.G0 = I
	o = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	ar = 8
	c = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	J = *(*int32)(unsafe.Add(a, uint32(d+60)))
	K = *(*int32)(unsafe.Add(a, uint32(J+ar)))
	j = *(*int32)(unsafe.Add(a, uint32(d+112)))
	as = K + j<<2
	bp = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bp) <= uint32(c) {
		goto L
	}
	ax = j - 8
	if uint32(j) < uint32(ax) {
		goto M
	}
	ay = ax
N:
	X = j
	Y = as - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(ay) {
		goto d
	}
	Z = X - 1
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	br = base.B2i32(uint32(c) < uint32(az))
	if uint32(c) < uint32(az) {
		X = Z
		Y = Y - 4
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = Z
	C = Z + o
	D = br
b:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	R = base.B2i32(bv != 83)
	e = C
	ac = D
	q = c
	E = I
	goto j
d:
	aA = 8
	L = I + aA
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	aB = *(*int32)(unsafe.Add(a, uint32(J+aA)))
	N = 0
	aa = bs - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(uint32(aa-N)>>1) + N
	P = *(*int32)(unsafe.Add(a, uint32(aB+O<<2)))
	if c == P {
		goto Q
	}
	bt = base.B2i32(uint32(P) < uint32(c))
	if uint32(P) < uint32(c) {
		goto R
	}
	Q = N
S:
	if uint32(P) < uint32(c) {
		goto T
	}
	ab = O - 1
U:
	if uint32(Q) <= uint32(ab) {
		N = Q
		aa = ab
		goto P
	}
	aC = Q - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + o
	bu = *(*int32)(unsafe.Add(a, uint32(aB+aC<<2)))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c - bu
V:
	aD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aE = aD - o
	*(*int32)(unsafe.Add(a, uint32(d+112))) = aE
	C = aD
	D = aE
	goto b
L:
	S = j + 1
	T = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(S) < uint32(T) {
		goto W
	}
X:
	C = j + o
	D = K
	goto b
Y:
	at = j + 9
	if uint32(at) < uint32(T) {
		goto Z
	}
	U = T
aa:
	if uint32(U) <= uint32(S) {
		goto d
	}
	B = j
	V = K + j<<2 + 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(c) < uint32(W) {
		goto ac
	}
	au = base.B2i32(W != c)
	if au == 0 {
		goto ad
	}
	aw = B + 1
	if U-1 != aw {
		B = aw
		V = V + 4
		goto ab
	}
	goto d
W:
	bq = *(*int32)(unsafe.Add(a, uint32(S<<2+K)))
	if uint32(bq) <= uint32(c) {
		goto Y
	}
	goto X
Z:
	U = at
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = B
	C = B + o
	D = W
	goto b
ad:
	av = B + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = av
	C = av + o
	D = au
	goto b
M:
	ay = 0
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = o + O
	goto V
R:
	Q = O + 1
	goto S
T:
	ab = aa
	goto U
k:
	if R != 0 {
		al = i
		aX = R
		aY = e
		aZ = ac
		a0 = q
		goto H
	}
	aF = i + 4
	bx = *(*int32)(unsafe.Add(a, uint32(aF)))
	ad = aF
	g = bx
	goto l
m:
	aH = 0
	m.StepsLeft = b - 1
	Fn3718(m, l, i, z, aH, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		t = i
		u = ad
		v = e
		w = g
		x = q
		y = aH
		goto a
	}
	goto n
o:
	bB = *(*int32)(unsafe.Add(a, _consts[85]))
	F = bB
	goto p
q:
	aI = bC
	goto r
s:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 1) != 0 {
		goto ae
	}
	ae = F
af:
	bG = m.G1
	if bG == 0 {
		goto ag
	}
ah:
	G = ae
	goto t
ae:
	m.StepsLeft = b - 1
	bE = Fn6212(m, 16927134, 2)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bF = m.G1
	if bF == aJ {
		t = i
		u = F
		v = e
		w = g
		x = q
		y = aJ
		goto a
	}
	ae = bE
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[85])) = ae
	goto ah
u:
	aK = 0
	aL = base.B2i32(G&1 == aK)
	if aL == aK {
		goto ai
	}
	m.StepsLeft = b - 1
	bI = Fn6218(m, G)
	a = m.M
	b = m.StepsLeft
	aN = aL
	af = bI
aj:
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	ag = aN
	ah = af
	goto v
ai:
	aM = G << 8
	aN = aM
	af = aM | 14
	goto aj
w:
	aO = 1
	m.StepsLeft = b - 1
	bK = Fn3691(m, l, e, g, 39, aO, E)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aO {
		t = ag
		u = ah
		v = e
		w = g
		x = q
		y = 2
		goto a
	}
	r = bK
	goto x
y:
	ai = z + 12
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = aP
	*(*int32)(unsafe.Add(a, uint32(ai))) = r
	aQ = aP + 4
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r
	aj = aQ
	k = ai
	goto z
A:
	aR = 3
	aS = 0
	aT = 1
	m.StepsLeft = b - 1
	bO = Fn3729(m, l, e, g, 140, aR, aS, aT, aS)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == aT {
		t = aj
		u = k
		v = e
		w = g
		x = r
		y = aR
		goto a
	}
	s = bO
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = aU
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = s
	bR = base.B2i32(A == 0)
	if A == 0 {
		goto c
	}
	ak = bR
	goto D
E:
	aV = 0
	m.StepsLeft = b - 1
	bT = Fn3688(m, l, e, g, 9, aV, aV)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		t = ak
		u = k
		v = e
		w = g
		x = s
		y = 4
		goto a
	}
	H = bT
	goto F
G:
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = aW
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	*(*int32)(unsafe.Add(a, uint32(aW+4))) = H
	goto c
I:
	m.StepsLeft = b - 1
	Fn3718(m, l, al, z, A, d)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		t = al
		u = aX
		v = aY
		w = aZ
		x = a0
		y = 5
		goto a
	}
	goto c
J:
	m.G0 = E + 16
	goto K
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, bH, bI, bJ, j, bK, bL, bM, bN, bO, bP, bQ, d, c int32
	var aA, aB, aC, aD, aE, bR, bS, bT, bU, bV, bW, bX, D, bY, E, aF int32
	var aG, bZ, aH, Q, b0, R, S, aI, b1, aJ, T, b2, F, aK, s, G int32
	var U, g, H, b3, aL, b4, aM, aN, V, b5, aO, b6, b7, b8, b9, ca int32
	var cb, cc, aP, cd, ce, cf, cg, ch, ci, cj, aQ, ck, n, t, W, aR int32
	var cl, aS, aT, cm, aU, cn, aV, X, co, aW, aX, aY, Y, Z, aZ, cp int32
	var cq, a0, aa, a1, a2, a3, o, ab, cr, a4, a5, cs, ct, cu, cv, cw int32
	var a6, cx, cy, ac, a7, cz, cA, cB, cC, cD, cE, cF, a8, cG, cH, I int32
	var cI, ad, ae, cJ, a9, cK, cL, cM, cN, cO, cP, cQ, cR, ba, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, bb, c2, c3, c4, c5, c6, bc, c7 int32
	var af, c8, e, ag, c9, da, u, db, bd, be, dc, p, v, h, dd, de int32
	var bf, ah, bg, df, ai, w, dg, dh, bh, di, aj, dj, bi, dk, dl, ak int32
	var bj, dm, dn, al, am, an, bk, do, dp, bl, ao, bm, bn, bo, bp, ap int32
	var dq, dr, x, y, q, ds, J, dt, du, dv, dw, dx, z, dy, dz, dA int32
	var dB, dC, r, K, bq, br, bs, dD, dE, dF, dG, dH, dI, dJ, aq, dK int32
	var dL, k, bt, A, L, N, dM, bu, dN, dO, B, dP, ar, dQ, as, O int32
	var dR, dS, bv, P, bw, dT, at, dU, dV, au, dW, bx, by, bz, dX, bA int32
	var bB, bC, dY, dZ, d0, d1, d2, d3, C, d4, d5, d6, bD, d7, bE, i int32
	var d8, av, aw, ax, ay, az, d9, ea, eb, ec, ed, ee, l, ef, eg, eh int32
	f = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	d = l0
	c = l1
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	D = f
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	aK = f
	s = aA
	G = aB
	U = aC
	g = aD
	H = aE
q:
	b3 = m.G1
	if G != 0 {
		goto r
	}
	aL = 1
s:
	if aL == 0 {
		i = g
		goto a
	}
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	V = G
u:
	b5 = m.G1
	aO = 0
	if base.B2i32(b5 == aO)|base.B2i32(D == aO) != 0 {
		goto v
	}
	af = d
w:
	c8 = m.G1
	if c8 == 0 {
		goto x
	}
	e = af
	ag = V
f:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	u = ag
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	p = s
	v = u
	h = g
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	ai = p
	w = v
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(D == 1) != 0 {
		goto E
	}
	aj = ai
F:
	dj = m.G1
	if dj == 0 {
		goto G
	}
	bp = aj
	ap = w
H:
	dq = m.G1
	if dq == 0 {
		goto I
	}
J:
	x = bp
	y = ap
	q = h
c:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(D == 2) != 0 {
		goto K
	}
	bE = q
L:
	i = bE
a:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d = bK
	c = bL
	aA = bM
	aB = bN
	aC = bQ
	aD = bO
	aE = bP
	goto m
e:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = az
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = U
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 28
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	D = bX
	goto o
p:
	E = 0
	aF = d & 3
	aG = base.B2i32(d == E) | base.B2i32(aF != E)
	if aG == E {
		goto N
	}
	aH = 1
	Q = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(Q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(Q)%32))&aH) == 0 {
		R = d&aH | 20
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[86])))
	R = b0
g:
	S = 0
	aI = base.B2i32(c == S) | base.B2i32(c&3 != S)
	if aI == S {
		goto O
	}
	aJ = 1
	T = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(T) <= 5)&(int32(base.Ui32(int32(43))>>(uint(T)%32))&aJ) == 0 {
		F = c&aJ | 20
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[86])))
	F = b2
h:
	aK = aG
	s = F
	G = base.B2i32(R != F)
	U = aF
	g = E
	H = aI
	goto q
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bZ & 31
	goto g
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = b1 & 31
	goto h
r:
	aL = b3
	goto s
t:
	if aK != 0 {
		e = d
		ag = G
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = base.B2i32(aM&31 != 10)
	if aM&31 != 10 {
		e = d
		ag = aN
		goto f
	}
	V = aN
	goto u
v:
	b6 = m.G1
	if b6 == 2 {
		goto P
	}
	aP = f
Q:
	cd = m.G1
	if cd == 2 {
		goto R
	}
	aQ = f
S:
	ck = m.G1
	if ck == 0 {
		goto T
	}
	ab = aP
U:
	cr = m.G1
	a4 = 0
	if base.B2i32(cr == a4)|base.B2i32(aQ == a4) != 0 {
		goto V
	}
W:
	cW = m.G1
	if cW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c7 = m.G1
	if c7 == 1 {
		av = d
		aw = s
		ax = V
		ay = g
		az = 0
		goto e
	}
	af = bc
	goto w
P:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aP = cc
	goto Q
Y:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + bb
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ab
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + bb
	bc = 0
	goto i
R:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aQ = cj
	goto S
T:
	n = 0
	if c == n {
		o = n
		goto b
	}
	if c&3 != 0 {
		o = n
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t&31 != 10 {
		o = n
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if (t^W)&8192 != 0 {
		o = n
		goto b
	}
	aR = W & 16384
	if aR == 0 {
		goto Z
	}
	aS = int32(uint32(W)>>15) & 511
aa:
	aT = t & 16384
	if aT == 0 {
		goto ab
	}
	aU = int32(uint32(t)>>15) & 511
ac:
	if aS != aU {
		o = n
		goto b
	}
	if aR != 0 {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aV = cn
ae:
	if aT != 0 {
		goto af
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if 1073741824 <= uint32(X) {
		goto ag
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = X
	aX = co
ah:
	aY = aW << 2
	if aY != 0 {
		goto ai
	}
aj:
	a2 = 0
ak:
	if a2 != 0 {
		goto al
	}
	a3 = 6
am:
	o = a3
b:
	bc = o
	goto i
ag:
	ab = X
	goto U
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = cl
	goto aa
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aU = cm
	goto ac
ad:
	aV = d + 12
	goto ae
af:
	aW = int32(uint32(t)>>15) & 511
	aX = c + 12
	goto ah
ai:
	Y = aV
	Z = aX
	aZ = aY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a0 = cp - cq
	if a0 != 0 {
		a2 = a0
		goto ak
	}
	aa = 1
	a1 = aZ - aa
	if a1 != 0 {
		Y = Y + aa
		Z = Z + aa
		aZ = a1
		goto an
	}
	goto aj
al:
	a3 = 0
	goto am
V:
	a5 = 0
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	ac = 4
	a7 = a5
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	a8 = a5
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	ad = ac
	ae = a7
at:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(a8 == a9) != 0 {
		goto au
	}
av:
	cL = m.G1
	if cL == 0 {
		goto aw
	}
ax:
	cV = m.G1
	if cV == 1 {
		goto Y
	}
	goto W
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ac = cx
	a7 = cy
	goto ap
ay:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = ad
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ae
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto ax
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto ar
as:
	cH = m.G0
	I = cH - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = ac
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ab
	cI = *(*int32)(unsafe.Add(a, _consts[53]))
	ad = cI
	ae = I
	goto at
au:
	m.StepsLeft = b - 1
	Fn2269(m, ad, 16928276, ae)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b
	return af
y:
	if e != c {
		da = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
		u = da & 32
		goto z
	}
	m.StepsLeft = b
	return 6
A:
	if u != 0 {
		x = s
		y = u
		q = g
		goto c
	}
	if e == 0 {
		i = g
		goto a
	}
	if U == 0 {
		be = *(*int32)(unsafe.Add(a, uint32(e+4)))
		dc = *(*int32)(unsafe.Add(a, _consts[38]))
		p = base.B2i32(be != dc)
		v = be
		h = 0
		goto B
	}
	bd = 0
	if H|base.B2i32(e&1 == bd) == bd {
		x = s
		y = u
		q = g
		goto c
	}
	i = g
	goto a
C:
	if p != 0 {
		bp = p
		ap = v
		goto H
	}
	if H != 0 {
		x = p
		y = v
		q = h
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de&31 != 5 {
		x = p
		y = v
		q = h
		goto c
	}
	bf = 12
	ah = *(*int32)(unsafe.Add(a, uint32(e+bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c+bf)))
	df = base.B2i32(ah != bg)
	if ah != bg {
		i = h
		goto a
	}
	ai = df
	w = ah
	goto D
E:
	m.StepsLeft = b - 1
	dh = Fn5913(m, e, c)
	a = m.M
	b = m.StepsLeft
	bh = 1
	di = m.G1
	if di == bh {
		av = e
		aw = ai
		ax = w
		ay = h
		az = bh
		goto e
	}
	aj = dh
	goto F
G:
	if aj == 0 {
		i = h
		goto a
	}
	bi = e + 16
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dk&32 != 0 {
		goto az
	}
	ak = bi
aA:
	bj = c + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dm&32 != 0 {
		goto aB
	}
	al = bj
aC:
	if al == ak {
		i = 6
		goto a
	}
	if w != 0 {
		goto aD
	}
aE:
	bn = 0
aF:
	if bn != 0 {
		goto aG
	}
	bo = 6
aH:
	m.StepsLeft = b
	return bo
az:
	dl = *(*int32)(unsafe.Add(a, uint32(bi)))
	ak = dl
	goto aA
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = dn
	goto aC
aD:
	am = ak
	an = al
	bk = w
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bl = do - dp
	if bl != 0 {
		bn = bl
		goto aF
	}
	ao = 1
	bm = bk - ao
	if bm != 0 {
		am = am + ao
		an = an + ao
		bk = bm
		goto aI
	}
	goto aE
aG:
	bo = 0
	goto aH
I:
	dr = *(*int32)(unsafe.Add(a, _consts[88]))
	if dr == ap {
		i = h
		goto a
	}
	goto J
K:
	J = 0
	dt = m.G1
	if dt == 2 {
		goto aJ
	}
	r = e
	K = c
	bq = J
	br = J
	bs = J
aK:
	dD = m.G1
	if dD == 2 {
		goto aL
	}
	aq = J
aM:
	dK = m.G1
	if dK == 0 {
		goto aN
	}
	A = bq
	L = br
	N = bs
aO:
	dM = m.G1
	bu = 0
	if base.B2i32(dM == bu)|base.B2i32(aq == bu) != 0 {
		goto aP
	}
	B = L
aQ:
	dP = m.G1
	if dP != 0 {
		goto aR
	}
	ar = base.B2i32(B == 0)
aS:
	dQ = m.G1
	if dQ == 0 {
		goto aT
	}
	bw = B
aU:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aq == 1) != 0 {
		goto aV
	}
	au = r
aW:
	dW = m.G1
	if dW != 0 {
		goto aX
	}
	if au&-3 != 0 {
		goto aY
	}
	bx = 0
aZ:
	by = bx
a0:
	bz = by
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d7 = m.G1
	if d7 == 1 {
		av = e
		aw = x
		ax = y
		ay = q
		az = 2
		goto e
	}
	bE = bD
	goto L
aJ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	r = dy
	K = dC
	bq = dz
	br = dA
	bs = dB
	goto aK
k:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bB
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	bD = 0
	goto j
aL:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aq = dJ
	goto aM
aN:
	dL = m.G0
	k = dL - 32
	m.G0 = k
	bt = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 303130
	A = k
	L = bt
	N = k + 8
	goto aO
aP:
	m.StepsLeft = b - 1
	dN = Fn6898(m, L, r, 140, N)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bA = L
		bB = N
		bC = 0
		goto k
	}
	B = dN
	goto aQ
aR:
	ar = N
	goto aS
aT:
	if ar != 0 {
		P = B
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if as == 0 {
		P = as
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(as+8)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dR&15 != 1 {
		P = O
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if dS != 2658 {
		P = O
		goto d
	}
	if r == K {
		goto a3
	}
	bv = 0
a4:
	bz = bv
	goto a1
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	bw = P
	goto aU
a3:
	bv = 6
	goto a4
aV:
	at = 1
	m.StepsLeft = b - 1
	dU = Fn6899(m, r, 140, at, A)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == at {
		bA = bw
		bB = ar
		bC = at
		goto k
	}
	au = dU
	goto aW
aX:
	by = au
	goto a0
aY:
	bx = 6
	goto aZ
a2:
	m.G0 = A + 32
	bD = bz
	goto j
M:
	m.StepsLeft = b
	return i
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw, cx, cy, n, d int32
	var f, o, aO, aP, aa, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aQ int32
	var as, c, cI, cJ, cK, aR, aS, aT, aU, aV, aW, aX, at, au, cL, aY int32
	var aZ, cM, cN, cO, cP, cQ, av, cR, a0, cS, cT, cU, cV, cW, cX, cY int32
	var a1, cZ, a2, c0, ab, c1, a3, a4, c2, c3, h, c4, a5, a6, a7, c5 int32
	var a8, c6, c7, c8, c9, da, db, dc, aw, dd, de, df, ax, dg, ay, dh int32
	var R, az, di, dj, a9, ac, ad, dk, ba, dl, dm, dn, do, dp, aA, dq int32
	var bb, dr, ds, dt, du, dv, dw, dx, bc, dy, bd, dz, ae, dA, be, bf int32
	var dB, dC, i, dD, bg, bh, bi, dE, bj, dF, dG, dH, dI, dJ, dK, dL int32
	var aB, dM, dN, dO, aC, bk, dP, bl, af, ag, dQ, p, dR, bm, dS, dT int32
	var D, dU, dV, bn, ah, dW, bo, dX, dY, E, dZ, J, d0, d1, ai, d2 int32
	var bp, bq, d3, br, d4, d5, d6, d7, d8, aD, d9, bs, ea, eb, ec, ed int32
	var ee, ef, eg, bt, eh, bu, ei, aj, ej, bv, bw, ek, el, j, em, bx int32
	var by, bz, en, bA, eo, ep, eq, er, es, et, eu, aE, ev, ew, ex, aF int32
	var ey, bB, bC, ak, ez, al, eA, bD, eB, eC, bE, K, S, am, eD, bF int32
	var eE, bG, eF, bH, eG, eH, eI, eJ, eK, aG, eL, bI, eM, eN, eO, eP int32
	var eQ, eR, eS, bJ, eT, bK, eU, an, eV, bL, bM, eW, eX, k, eY, bN int32
	var bO, bP, eZ, bQ, e0, e1, e2, e3, e4, e5, e6, aH, e7, e8, e9, aI int32
	var fa, bR, aJ, fb, fc, bS, fd, fe, bT, aK, ff, q, r, s, t, u int32
	var v, fg, fh, fi, fj, fk, fl, w, fm, fn, fo int32
	var fp, bU, L, T, bV, bW, N, aL, bX, aM, bY, fq, fr, fs, bZ, e int64
	var b0, b1, ft, b2, O, U, b3, P, b4, b5, ao, b6, b7, b8, b9, ca int64
	var cb, cc, ap, cd, fu, fv, fw, fx, aq, ar, fy, fz, F, ce, cf, x int64
	var y, V, fA, fB, G, cg, ch, z, W, X, Q, fC, fD, H, ci, cj int64
	var A, aN, ck, Y, fE, fF, I, cl, cm, B, C int64
	Z = 0
	cn = m.G1
	if cn == 2 {
		goto k
	}
	n = l0
	d = l1
	f = l2
	o = l3
	aO = Z
	aP = Z
	aa = Z
	bU = 0
l:
	cz = m.G1
	if cz == 2 {
		goto m
	}
	g = Z
n:
	cG = m.G1
	if cG == 0 {
		goto o
	}
	as = aO
	c = aP
	e = bU
p:
	cI = m.G1
	if cI == 0 {
		goto q
	}
	at = n
	au = as
	ar = e
r:
	cL = m.G1
	aY = 0
	if base.B2i32(cL == aY)|base.B2i32(g == aY) != 0 {
		goto s
	}
	ay = at
t:
	dh = m.G1
	if dh == 0 {
		aK = ay
		goto g
	}
	R = ay
	az = au
	y = ar
h:
	di = m.G1
	if di == 0 {
		goto u
	}
	ac = R
	ad = az
	V = y
i:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	bl = ad
w:
	af = ac
	W = V
	ag = bl
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	p = aa
z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	D = ag
B:
	dU = m.G1
	if dU == 0 {
		goto C
	}
	ah = af
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	E = ah
F:
	dZ = m.G1
	if dZ != 0 {
		goto G
	}
	J = base.B2i32(f == 0)
H:
	d0 = m.G1
	if d0 == 0 {
		goto I
	}
	ai = d
	Q = W
J:
	d2 = m.G1
	if d2|ai == 0 {
		goto K
	}
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	bB = J
M:
	bC = ai
	ak = bB
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	al = bC
P:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	bE = E
R:
	K = bE
	S = al
	am = ak
	aN = Q
j:
	eD = m.G1
	if eD != 0 {
		goto S
	}
	ck = *(*int64)(unsafe.Add(a, uint32(o)))
	Y = ck
	bF = base.B2i32(2147483647 < uint64(ck+1073741824))
T:
	eE = m.G1
	if bF|eE == 0 {
		goto U
	}
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bR = am
W:
	aJ = bR
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	bT = K
ab:
	aK = bT
g:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fp = *(*int64)(unsafe.Add(a, uint32(l)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = cs
	d = cy
	f = ct
	o = cu
	aO = cw
	aP = cv
	aa = cx
	bU = fp
	goto l
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = v
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 36
	m.StepsLeft = b
	return 0
m:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto n
o:
	cH = m.G0
	aQ = cH - 80
	m.G0 = aQ
	if f == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	if L == 1 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(o)))
	if T == 1 {
		goto b
	}
	if L < T {
		goto ad
	}
	bV = T
ae:
	if T < L {
		goto af
	}
	bW = T
ag:
	aL = bV
	aM = bW
	N = aL
	bX = aM
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = base.I64_rem_s(bX, N)
	if bY != 0 {
		aL = bY
		aM = N
		N = aL
		bX = aM
		goto ah
	}
	if N == 1 {
		goto b
	}
	fq = base.I64_div_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(d))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(o)))
	fs = base.I64_div_s(fr, N)
	*(*int64)(unsafe.Add(a, uint32(o))) = fs
b:
	bZ = *(*int64)(unsafe.Add(a, uint32(n)))
	as = base.B2i32(bZ <= 0)
	c = aQ
	e = bZ
	goto p
ad:
	bV = L
	goto ae
af:
	bW = L
	goto ag
q:
	if as == 0 {
		goto ai
	}
	cK = base.B2i32(e < -9223372036)
	if e < -9223372036 {
		ac = n
		ad = cK
		V = e
		goto i
	}
	ft = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b2 = ft
aj:
	O = e*1000000000 + b2
	aR = 0
	aS = base.B2i32(f == aR)
	if aS == aR {
		goto ak
	}
	aV = aS
	ap = O
al:
	if ap < 0 {
		goto am
	}
	fw = *(*int64)(unsafe.Add(a, uint32(o)))
	fx = base.I64_div_s(ap, fw)
	aq = fx
an:
	aW = base.B2i32(2147483647 < uint64(aq+1073741824))
	if aW == 0 {
		goto ao
	}
	at = aW
	au = aV
	ar = aq
	goto r
ai:
	b0 = int64(*(*int32)(unsafe.Add(a, uint32(n+8))))
	b1 = base.I64_div_s(b0^9223372036854775807, int64(1000000000))
	cJ = base.B2i32(e <= b1)
	if e <= b1 {
		b2 = b0
		goto aj
	}
	R = n
	az = cJ
	y = e
	goto h
ak:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	b3 = 63
	aT = c - -64
	P = 32
	b4 = int64(uint64(O) >> (uint(P) % 64))
	b5 = int64(uint64(U) >> (uint(P) % 64))
	ao = 4294967295
	b6 = O & ao
	b7 = U & ao
	b8 = b6 * b7
	b9 = int64(uint64(b8)>>(uint(P)%64)) + b6*b5
	ca = b7*b4 + b9&ao
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = U*(O>>(uint(b3)%64)) + U>>(uint(b3)%64)*O + b4*b5 + int64(uint64(b9)>>(uint(P)%64)) + int64(uint64(ca)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(aT))) = b8&ao | ca<<(uint(P)%64)
	cb = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aU = base.B2i32(cb != cc>>63)
	if cb != cc>>63 {
		R = n
		az = aU
		y = e
		goto h
	}
	aV = aU
	ap = O * U
	goto al
am:
	cd = -1
	fu = *(*int64)(unsafe.Add(a, uint32(o)))
	fv = base.I64_div_s(ap^cd, fu)
	aq = fv ^ cd
	goto an
ao:
	aX = 1
	aK = base.I32_wrap_i64(aq)<<(uint(aX)%32) | aX
	goto g
s:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto ap
	}
	F = ar
	a0 = aZ
	ce = 0
aq:
	cS = m.G1
	if cS == 2 {
		goto ar
	}
	a1 = aZ
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	ab = a0
	x = ce
au:
	c1 = m.G1
	a3 = 0
	if base.B2i32(c1 == a3)|base.B2i32(a1 == a3) != 0 {
		goto av
	}
	h = ab
aw:
	c4 = m.G1
	if c4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		q = at
		r = d
		s = f
		t = au
		u = aa
		C = ar
		v = 0
		goto a
	}
	ay = ax
	goto t
ap:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cQ)))
	fy = *(*int64)(unsafe.Add(a, uint32(av)))
	fz = *(*int64)(unsafe.Add(a, uint32(av)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	F = fy
	a0 = cR
	ce = fz
	goto aq
ay:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = F
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = x
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 20
	ax = 0
	goto c
ar:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	a1 = cY
	goto as
at:
	if !(uint64(F+1073741824) <= 2147483647) {
		cf = F >> 63
		c0 = *(*int32)(unsafe.Add(a, _consts[61]))
		ab = c0
		x = cf ^ F - cf
		goto au
	}
	a2 = 1
	ax = base.I32_wrap_i64(F)<<(uint(a2)%32) | a2
	goto c
av:
	a4 = 1
	m.StepsLeft = b - 1
	c2 = Fn1529(m, ab, 2, a4)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a4 {
		goto ay
	}
	h = c2
	goto aw
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a5&16384 != 0 {
		goto az
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = x
	if 4294967296 <= uint64(x) {
		goto aA
	}
	a8 = base.B2i32(base.I32_wrap_i64(x) != 0)
aB:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = a8
aC:
	if F < 0 {
		goto aD
	}
aE:
	ax = h
	goto c
az:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto aF
	}
	a6 = 0
aG:
	if 4294967296 <= uint64(x) {
		goto aH
	}
	a7 = a6
aI:
	*(*int32)(unsafe.Add(a, uint32(h))) = a5&-16744449 | a7
	goto aC
aF:
	a6 = 32768
	goto aG
aH:
	a7 = 65536
	goto aI
aA:
	a8 = 2
	goto aB
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c6 & -8193
	goto aE
u:
	dj = base.B2i32(2147483647 < uint64(y+1073741824))
	if 2147483647 < uint64(y+1073741824) {
		ac = R
		ad = dj
		V = y
		goto i
	}
	a9 = 1
	af = R
	W = y
	ag = base.I32_wrap_i64(y)<<(uint(a9)%32) | a9
	goto x
v:
	ba = 0
	dl = m.G1
	if dl == 2 {
		goto aJ
	}
	G = V
	bb = ba
	cg = 0
aK:
	dr = m.G1
	if dr == 2 {
		goto aL
	}
	bc = ba
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	ae = bb
	z = cg
aO:
	dA = m.G1
	be = 0
	if base.B2i32(dA == be)|base.B2i32(bc == be) != 0 {
		goto aP
	}
	i = ae
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = 1
	dP = m.G1
	if dP == bk {
		q = ac
		r = d
		s = f
		t = ad
		u = aa
		C = V
		v = bk
		goto a
	}
	bl = aC
	goto w
aJ:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 20
	dp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dp)))
	fA = *(*int64)(unsafe.Add(a, uint32(aA)))
	fB = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	G = fA
	bb = dq
	cg = fB
	goto aK
aS:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = G
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	aC = 0
	goto d
aL:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bc = dx
	goto aM
aN:
	if !(uint64(G+1073741824) <= 2147483647) {
		ch = G >> 63
		dz = *(*int32)(unsafe.Add(a, _consts[61]))
		ae = dz
		z = ch ^ G - ch
		goto aO
	}
	bd = 1
	aC = base.I32_wrap_i64(G)<<(uint(bd)%32) | bd
	goto d
aP:
	bf = 1
	m.StepsLeft = b - 1
	dB = Fn1529(m, ae, 2, bf)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bf {
		goto aS
	}
	i = dB
	goto aQ
aR:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&16384 != 0 {
		goto aT
	}
	dE = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(dE))) = z
	if 4294967296 <= uint64(z) {
		goto aU
	}
	bj = base.B2i32(base.I32_wrap_i64(z) != 0)
aV:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bj
aW:
	if G < 0 {
		goto aX
	}
aY:
	aC = i
	goto d
aT:
	*(*int64)(unsafe.Add(a, uint32(i+12))) = z
	if base.I32_wrap_i64(z) != 0 {
		goto aZ
	}
	bh = 0
a0:
	if 4294967296 <= uint64(z) {
		goto a1
	}
	bi = bh
a2:
	*(*int32)(unsafe.Add(a, uint32(i))) = bg&-16744449 | bi
	goto aW
aZ:
	bh = 32768
	goto a0
a1:
	bi = 65536
	goto a2
aU:
	bj = 2
	goto aV
aX:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dF & -8193
	goto aY
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2000000001
	p = c + 48
	goto z
A:
	bm = 1
	m.StepsLeft = b - 1
	dS = Fn6899(m, ag, 42, bm, p)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bm {
		q = af
		r = d
		s = f
		t = ag
		u = p
		C = W
		v = 2
		goto a
	}
	D = dS
	goto B
C:
	dV = *(*int32)(unsafe.Add(a, uint32(af+8)))
	bn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dV<<(uint(bn)%32) | bn
	ah = c + 32
	goto D
E:
	bo = 1
	m.StepsLeft = b - 1
	dX = Fn6899(m, D, 43, bo, ah)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bo {
		q = ah
		r = d
		s = f
		t = D
		u = p
		C = W
		v = 3
		goto a
	}
	E = dX
	goto F
G:
	J = f
	goto H
I:
	if J != 0 {
		K = E
		S = d
		am = J
		aN = W
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	d1 = base.B2i32(X == 1)
	if X == 1 {
		K = E
		S = d1
		am = J
		aN = X
		goto j
	}
	ai = base.B2i32(2147483647 < uint64(X+1073741824))
	Q = X
	goto J
K:
	bp = 1
	bq = base.I32_wrap_i64(Q) << (uint(bp) % 32)
	bC = bq
	ak = bq | bp
	goto N
L:
	br = 0
	d4 = m.G1
	if d4 == 2 {
		goto a3
	}
	H = Q
	bs = br
	ci = 0
a4:
	ea = m.G1
	if ea == 2 {
		goto a5
	}
	bt = br
a6:
	eh = m.G1
	if eh == 0 {
		goto a7
	}
	aj = bs
	A = ci
a8:
	ej = m.G1
	bv = 0
	if base.B2i32(ej == bv)|base.B2i32(bt == bv) != 0 {
		goto a9
	}
	j = aj
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ey = m.G1
	if ey == 1 {
		q = E
		r = ai
		s = J
		t = D
		u = p
		C = Q
		v = 4
		goto a
	}
	bB = aF
	goto M
a3:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d8)))
	fC = *(*int64)(unsafe.Add(a, uint32(aD)))
	fD = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	H = fC
	bs = d9
	ci = fD
	goto a4
bc:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = H
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	aF = 0
	goto e
a5:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bt = eg
	goto a6
a7:
	if !(uint64(H+1073741824) <= 2147483647) {
		cj = H >> 63
		ei = *(*int32)(unsafe.Add(a, _consts[61]))
		aj = ei
		A = cj ^ H - cj
		goto a8
	}
	bu = 1
	aF = base.I32_wrap_i64(H)<<(uint(bu)%32) | bu
	goto e
a9:
	bw = 1
	m.StepsLeft = b - 1
	ek = Fn1529(m, aj, 2, bw)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == bw {
		goto bc
	}
	j = ek
	goto ba
bb:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx&16384 != 0 {
		goto bd
	}
	en = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int64)(unsafe.Add(a, uint32(en))) = A
	if 4294967296 <= uint64(A) {
		goto be
	}
	bA = base.B2i32(base.I32_wrap_i64(A) != 0)
bf:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bA
bg:
	if H < 0 {
		goto bh
	}
bi:
	aF = j
	goto e
bd:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = A
	if base.I32_wrap_i64(A) != 0 {
		goto bj
	}
	by = 0
bk:
	if 4294967296 <= uint64(A) {
		goto bl
	}
	bz = by
bm:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx&-16744449 | bz
	goto bg
bj:
	by = 32768
	goto bk
bl:
	bz = 65536
	goto bm
be:
	bA = 2
	goto bf
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eo & -8193
	goto bi
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = c + 16
	goto P
Q:
	bD = 1
	m.StepsLeft = b - 1
	eB = Fn6899(m, E, 42, bD, al)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bD {
		q = E
		r = al
		s = ak
		t = D
		u = p
		C = Q
		v = 5
		goto a
	}
	bE = eB
	goto R
S:
	Y = aN
	bF = S
	goto T
U:
	bG = 1
	aJ = base.I32_wrap_i64(Y)<<(uint(bG)%32) | bG
	goto X
V:
	bH = 0
	eG = m.G1
	if eG == 2 {
		goto bn
	}
	I = Y
	bI = bH
	cl = 0
bo:
	eM = m.G1
	if eM == 2 {
		goto bp
	}
	bJ = bH
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	an = bI
	B = cl
bs:
	eV = m.G1
	bL = 0
	if base.B2i32(eV == bL)|base.B2i32(bJ == bL) != 0 {
		goto bt
	}
	k = an
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fa = m.G1
	if fa == 1 {
		q = K
		r = S
		s = am
		t = D
		u = p
		C = Y
		v = 6
		goto a
	}
	bR = aI
	goto W
bn:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 20
	eK = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eK)))
	fE = *(*int64)(unsafe.Add(a, uint32(aG)))
	fF = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	I = fE
	bI = eL
	cl = fF
	goto bo
bw:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = I
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aH)+12)) = B
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	aI = 0
	goto f
bp:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bJ = eS
	goto bq
br:
	if !(uint64(I+1073741824) <= 2147483647) {
		cm = I >> 63
		eU = *(*int32)(unsafe.Add(a, _consts[61]))
		an = eU
		B = cm ^ I - cm
		goto bs
	}
	bK = 1
	aI = base.I32_wrap_i64(I)<<(uint(bK)%32) | bK
	goto f
bt:
	bM = 1
	m.StepsLeft = b - 1
	eW = Fn1529(m, an, 2, bM)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == bM {
		goto bw
	}
	k = eW
	goto bu
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if bN&16384 != 0 {
		goto bx
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int64)(unsafe.Add(a, uint32(eZ))) = B
	if 4294967296 <= uint64(B) {
		goto by
	}
	bQ = base.B2i32(base.I32_wrap_i64(B) != 0)
bz:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bQ
bA:
	if I < 0 {
		goto bB
	}
bC:
	aI = k
	goto f
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = B
	if base.I32_wrap_i64(B) != 0 {
		goto bD
	}
	bO = 0
bE:
	if 4294967296 <= uint64(B) {
		goto bF
	}
	bP = bO
bG:
	*(*int32)(unsafe.Add(a, uint32(k))) = bN&-16744449 | bP
	goto bA
bD:
	bO = 32768
	goto bE
bF:
	bP = 65536
	goto bG
by:
	bQ = 2
	goto bz
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e0 & -8193
	goto bC
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto Z
aa:
	bS = 1
	m.StepsLeft = b - 1
	fd = Fn6899(m, K, 47, bS, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == bS {
		q = K
		r = S
		s = aJ
		t = D
		u = p
		C = Y
		v = 7
		goto a
	}
	bT = fd
	goto ab
ac:
	m.G0 = c + 80
	m.StepsLeft = b
	return aK
}
func Fn5138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aS, aT, aU, aV, aW, t, aX, aY, aZ, a0, a1, a2, a3, a4, K int32
	var w, u, x, am, L, an, N, a5, a6, a7, a8, a9, ba, bb, f, bc int32
	var ao, ap, c, D, bd, aq, be, bf, y, bg, bh, ar, bi, E, bj, bk int32
	var F, bl, as, bm, bn, bo, ac, bp, r, bq, O, br, at, bs, bt, au int32
	var av, ad, bu, P, ae, bv, aw, bw, bx, ax, h, ay, af, z, s, e int32
	var by, Q, bz, az, bA, bB, R, bC, S, bD, aA, bE, bF, d, bG, T int32
	var bH, aB, bI, bJ, U, bK, bL, bM, V, bN, bO, ag, bP, bQ, bR, g int32
	var bS, ah, bT, bU, aC, aD, aE, bV, W, bW, bX, bY, X, bZ, Y, b0 int32
	var aF, b1, b2, Z, b3, aG, b4, b5, G, b6, b7, aH, aI, H, I, A int32
	var b8, aJ, aK, B, aL, ai, b9, ca, aM, J, aa, cb, aN, aj, cc, aO int32
	var aP, ab, cd, ce, cf, ak, al, cg, aQ, aR, ch, i, j, k, l, n int32
	var o, p, q, ci, cj, ck, cl, cm, cn, v, co, cp, cq int32
	C = 0
	aS = m.G1
	if aS == 2 {
		goto f
	}
	K = l0
	w = l1
	u = l2
	x = C
	am = C
	L = C
	an = C
	N = C
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	f = C
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	c = am
	D = an
k:
	bd = m.G1
	aq = 0
	if base.B2i32(bd == aq)|base.B2i32(f == aq) != 0 {
		goto l
	}
	y = K
m:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = L
o:
	bj = m.G1
	if bj == 0 {
		goto p
	}
	F = N
q:
	bl = m.G1
	if F != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	r = F
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	O = w
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
	au = E
y:
	av = O
	ad = au
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	P = av
	ae = D
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 4) != 0 {
		goto C
	}
	ax = y
D:
	h = ax
	ay = P
	af = u
	z = x
	s = ad
	e = ae
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto F
	}
	Q = ay
G:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	R = Q
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	S = af
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	d = R
M:
	bG = m.G1
	if bG == 0 {
		goto N
	}
	T = S
O:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 7) != 0 {
		goto P
	}
	U = T
Q:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 8) != 0 {
		goto R
	}
	V = U
S:
	bN = m.G1
	if bN == 0 {
		goto T
	}
	ag = V
U:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 9) != 0 {
		goto V
	}
	g = ag
W:
	bS = m.G1
	if bS != 0 {
		goto X
	}
	ah = base.B2i32(g&1 == 0)
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	W = ah
aa:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
	X = W
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	Y = X
ae:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
	Z = Y
ag:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
	G = g
ai:
	b6 = m.G1
	if b6 != 0 {
		goto aj
	}
	b7 = base.B2i32(G == 0)
	if G == 0 {
		ak = d
		al = e
		goto d
	}
	aH = b7
	aI = int32(uint32(G) >> 31)
ak:
	H = aH
	I = e
	A = aI
c:
	b8 = m.G1
	if b8 == 0 {
		goto al
	}
	B = A
	aL = H
	ai = I
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	ab = d
ao:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	ak = ab
	al = ai
d:
	cg = m.G1
	if cg != 0 {
		goto as
	}
	aQ = ak
at:
	aR = aQ
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 32
	aW = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = aX
	w = a4
	u = aY
	x = aZ
	am = a0
	L = a2
	an = a1
	N = a3
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = q
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 32
	m.StepsLeft = b
	return 0
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto i
j:
	ao = m.G0
	ap = ao - 112
	m.G0 = ap
	c = ap
	D = ao
	goto k
l:
	m.StepsLeft = b - 1
	be = Fn4372(m, K)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = K
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = 0
		goto a
	}
	y = be
	goto m
n:
	m.StepsLeft = b - 1
	bh = Fn4372(m, w)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		i = y
		j = w
		k = u
		l = x
		n = L
		o = D
		p = N
		q = ar
		goto a
	}
	E = bh
	goto o
p:
	bk = *(*int32)(unsafe.Add(a, _consts[89]))
	F = bk
	goto q
r:
	as = bl
	goto s
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ac = F
ax:
	bp = m.G1
	if bp == 0 {
		goto ay
	}
az:
	r = ac
	goto u
aw:
	m.StepsLeft = b - 1
	bn = Fn6212(m, 16783011, 3)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = y
		j = w
		k = u
		l = x
		n = E
		o = D
		p = F
		q = 2
		goto a
	}
	ac = bn
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[89])) = ac
	goto az
v:
	if u != 0 {
		av = w
		ad = E
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 3
	O = c + 96
	goto w
x:
	at = 1
	m.StepsLeft = b - 1
	bs = Fn6899(m, E, 43, at, O)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == at {
		i = y
		j = O
		k = u
		l = x
		n = E
		o = D
		p = r
		q = 3
		goto a
	}
	au = bs
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 3
	P = c + 80
	ae = 2
	goto B
C:
	aw = 1
	m.StepsLeft = b - 1
	bw = Fn6899(m, y, 45, aw, P)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == aw {
		i = y
		j = P
		k = u
		l = x
		n = ad
		o = ae
		p = r
		q = 4
		goto a
	}
	ax = bw
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	Q = c - -64
	goto G
H:
	az = 1
	m.StepsLeft = b - 1
	bA = Fn6899(m, s, 43, az, Q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == az {
		i = h
		j = Q
		k = af
		l = z
		n = s
		o = e
		p = r
		q = 5
		goto a
	}
	R = bA
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 5
	S = c + 48
	goto K
L:
	aA = 1
	m.StepsLeft = b - 1
	bE = Fn6899(m, R, r, aA, S)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aA {
		i = h
		j = R
		k = S
		l = z
		n = s
		o = e
		p = r
		q = 6
		goto a
	}
	d = bE
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	T = c + 32
	goto O
P:
	aB = 1
	m.StepsLeft = b - 1
	bI = Fn6899(m, h, 135, aB, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aB {
		i = h
		j = d
		k = T
		l = z
		n = s
		o = e
		p = r
		q = 7
		goto a
	}
	U = bI
	goto Q
R:
	m.StepsLeft = b - 1
	bL = Fn1540(m, U, h, d)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		i = h
		j = d
		k = U
		l = z
		n = s
		o = e
		p = r
		q = 8
		goto a
	}
	V = bL
	goto S
T:
	bO = base.B2i32(0 <= V)
	if 0 <= V {
		aR = e
		goto au
	}
	ag = bO
	goto U
V:
	m.StepsLeft = b - 1
	bQ = Fn7050(m, d)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = h
		j = d
		k = ag
		l = z
		n = s
		o = e
		p = r
		q = 9
		goto a
	}
	g = bQ
	goto W
X:
	ah = z
	goto Y
Z:
	if ah == 0 {
		goto aA
	}
	aC = base.B2i32(g != 6)
	if aC == 0 {
		goto aB
	}
	aD = 0
	aE = base.B2i32(4 <= uint32(g))
	if aE == aD {
		H = aE
		I = e
		A = aD
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[90]))
	W = bV
	goto aa
aA:
	bU = base.B2i32(g == 1)
	if g == 1 {
		ak = d
		al = e
		goto d
	}
	H = bU
	I = e
	A = int32(uint32(g) >> 31)
	goto c
aB:
	H = aC
	I = d
	A = 1
	goto c
ab:
	m.StepsLeft = b - 1
	bX = Fn4349(m, g, W)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		i = h
		j = d
		k = g
		l = W
		n = s
		o = e
		p = r
		q = 10
		goto a
	}
	X = bX
	goto ac
ad:
	if X == 0 {
		B = g
		aL = X
		ai = e
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	Y = c + 16
	goto ae
af:
	aF = 1
	m.StepsLeft = b - 1
	b1 = Fn6899(m, g, 135, aF, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aF {
		i = h
		j = d
		k = g
		l = Y
		n = s
		o = e
		p = r
		q = 11
		goto a
	}
	Z = b1
	goto ag
ah:
	aG = 1
	m.StepsLeft = b - 1
	b4 = Fn1540(m, Z, g, aG)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aG {
		i = h
		j = d
		k = g
		l = Z
		n = s
		o = e
		p = r
		q = 12
		goto a
	}
	G = b4
	goto ai
aj:
	aH = Z
	aI = G
	goto ak
al:
	if A != 0 {
		goto aC
	}
	aJ = d
aD:
	if A != 0 {
		goto aE
	}
	aK = s
aF:
	h = aJ
	ay = d
	af = A
	z = H
	s = aK
	e = I
	goto E
aC:
	aJ = h
	goto aD
aE:
	aK = d
	goto aF
an:
	ca = *(*int32)(unsafe.Add(a, _consts[36]))
	if B == 0 {
		goto e
	}
	if B&3 != 0 {
		goto e
	}
	J = B + 4
b:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if aa == 0 {
		goto aG
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cb&8220 != 0 {
		goto aH
	}
	aO = aa
aI:
	aP = aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	ab = ca
	goto ao
e:
	switch B {
	case 0:
		J = 18650180
		goto b
	default:
	case 2:
		goto aK
	case 6:
		goto aL
	}
	if B&1 != 0 {
		goto aM
	}
	aM = 18651740
aN:
	J = aM
	goto b
aL:
	J = 18650176
	goto b
aK:
	J = 18650172
	goto b
aM:
	aM = 18650108
	goto aN
aG:
	aP = 0
	goto aJ
aH:
	aN = aa
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if cc&8220 != 0 {
		aN = aj
		goto aO
	}
	aO = aj
	goto aI
ap:
	m.StepsLeft = b - 1
	Fn2269(m, ab, 16933538, c)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = h
		j = ab
		k = B
		l = aL
		n = s
		o = ai
		p = r
		q = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aQ = al
	goto at
av:
	m.G0 = c + 112
	m.StepsLeft = b
	return aR
}
func Fn5204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b1, b2, b3, b4, b5, u, b6, b7, b8, b9, ca, e, s, aq, aQ int32
	var o, cb, cc, cd, ce, cf, cg, ch, f, ci, cj, G, ck, aR, cl, cm int32
	var cn, co, cp, aS, cq, cr, H, ar, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, cI, aV, cJ, cK, cL, aW int32
	var cM, d, cN, cO, I, cP, cQ, cR, cS, cT, cU, aX, cV, cW, J, as int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, aY, c5, c6, aZ, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, a1, a2, dh, c, di, K, dj, dk, a3 int32
	var a4, dl, dm, L, dn, do, dp, N, dq, dr, a5, a6, a7, at, ds, O int32
	var dt, du, a8, a9, au, q, dv, dw, P, dx, dy, dz, Q, dA, dB, av int32
	var ba, aw, dC, ax, bb, v, dD, dE, bc, bd, R, dF, ay, az, be, dG int32
	var aA, bf, bg, dH, bh, bi, bj, aB, aC, bk, dI, bl, w, t, S, T int32
	var dJ, dK, U, dL, dM, dN, bm, aD, V, W, dO, dP, X, dQ, dR, dS int32
	var aE, Y, Z, dT, dU, aa, dV, dW, dX, bn, aF, ab, ac, dY, dZ, ad int32
	var d0, d1, d2, ae, af, ag, d3, bo, d4, d5, d6, d7, d8, d9, ea, bp int32
	var eb, ec, ed, ee, ef, eg, eh, bq, ei, ej, aG, ek, br, bs, el, em int32
	var en, eo, ep, eq, er, bt, es, et, eu, ev, ew, ex, ey, x, y, z int32
	var ez, bu, eA, eB, eC, eD, eE, bv, eF, eG, A, bw, eH, eI, eJ, eK int32
	var eL, eM, eN, aH, eO, ah, eP, bx, by, bz, bA, bB, aI, ai, eQ, bC int32
	var eR, eS, aJ, eT, aj, bD, eU, eV, bE, eW, bF, eX, bG, bH, bI, eY int32
	var eZ, e0, e1, e2, e3, bJ, e4, e5, e6, ak, e7, aK, e8, bK, e9, fa int32
	var fb, fc, fd, bL, fe, ff, B, bM, fg, fh, fi, fj, fk, fl, fm, aL int32
	var fn, al, fo, bN, bO, bP, bQ, bR, aM, am, fp, bS, fq, fr, aN, fs int32
	var an, bT, ft, fu, bU, fv, bV, fw, bW, bX, bY, fx, fy, fz, fA, fB int32
	var fC, bZ, fD, fE, fF, ao, fG, b0, g, p, aO, r, C, fH, D, fI int32
	var fJ, fK, fL, ap, fM, fN, fO, fP, aP, fQ, fR, fS, fT, fU, h, i int32
	var j, k, l, n, fV, fW, fX, fY, fZ, f0, E, f1, f2, f3 int32
	F = 0
	b1 = m.G1
	if b1 == 2 {
		goto w
	}
	e = l0
	s = l1
	aq = F
	aQ = F
	o = F
x:
	cb = m.G1
	if cb == 2 {
		goto y
	}
	f = F
z:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	G = aQ
B:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(f == aR) != 0 {
		goto C
	}
	d = G
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
	I = aq
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 1) != 0 {
		goto G
	}
	c = s
H:
	di = m.G1
	if di != 0 {
		goto I
	}
	K = d & 1
J:
	dj = m.G1
	if dj == 0 {
		goto K
	}
	L = K
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto M
	}
	N = L
N:
	dq = m.G1
	if dq == 0 {
		goto O
	}
	a7 = N
P:
	at = a7
i:
	ds = m.G1
	if ds != 0 {
		goto Q
	}
	O = c & 1
R:
	dt = m.G1
	if dt == 0 {
		goto S
	}
	au = O
	q = o
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	P = au
V:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	Q = P
X:
	dA = m.G1
	if dA == 0 {
		goto Y
	}
	ba = Q
Z:
	aw = ba
aa:
	dC = m.G1
	if dC == 0 {
		goto ab
	}
	bb = aw
	v = q
ac:
	dD = m.G1
	if dD == 0 {
		goto ad
	}
	bd = bb
	R = v
ae:
	dF = m.G1
	if dF == 0 {
		goto af
	}
	S = bd
	T = R
j:
	dJ = m.G1
	if dJ == 0 {
		goto ag
	}
	U = e
ah:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	bm = U
aj:
	aD = bm
	V = S
	W = T
k:
	dO = m.G1
	if dO == 0 {
		goto ak
	}
	X = aD
al:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto am
	}
an:
	dS = m.G1
	if dS == 0 {
		goto ao
	}
	aE = X
	Y = V
	Z = W
l:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	aa = aE
aq:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto ar
	}
	bn = aa
as:
	aF = bn
	ab = Y
	ac = Z
m:
	dY = m.G1
	if dY == 0 {
		goto at
	}
	ad = aF
au:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto av
	}
aw:
	d2 = m.G1
	if d2 == 0 {
		goto ax
	}
	ae = ad
	af = ab
	ag = ac
n:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 8) != 0 {
		goto ay
	}
az:
	ey = m.G1
	if ey == 0 {
		goto aA
	}
	x = ae
	y = af
	z = ag
o:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
	aK = d
aC:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(f == 10) != 0 {
		goto aD
	}
	b0 = c
aE:
	g = x
	p = b0
	aO = y
	r = aK
	C = z
p:
	fH = m.G1
	if fH == 0 {
		goto aF
	}
	D = aO
aG:
	fI = m.G1
	if fI == 0 {
		goto aH
	}
aI:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
f:
	fL = m.G1
	if fL == 0 {
		goto aK
	}
	ap = r
aL:
	fM = m.G1
	if fM == 0 {
		goto aM
	}
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 12) != 0 {
		goto aO
	}
g:
	fP = m.G1
	if fP != 0 {
		goto aP
	}
	aP = base.B2i32(g == 0)
aQ:
	fQ = m.G1
	if fQ == 0 {
		goto aR
	}
aS:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
c:
	fU = m.G1
	if fU == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = b6
	s = ca
	aq = b7
	aQ = b8
	o = b9
	goto x
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return 0
y:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto z
A:
	cj = *(*int32)(unsafe.Add(a, _consts[91]))
	G = cj
	goto B
C:
	cl = m.G1
	if cl == 2 {
		goto aV
	}
	H = s
	ar = G
aW:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto aX
	}
	aT = 0
aY:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto aZ
	}
	aU = H
a0:
	cC = m.G1
	if cC == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cM = m.G1
	if cM == 1 {
		h = e
		i = s
		j = aq
		k = G
		l = o
		n = 0
		goto a
	}
	d = aW
	goto D
aV:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 8
	cp = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)))
	cr = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	H = cq
	ar = cr
	goto aW
a2:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = H
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ar
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 8
	aW = 0
	goto q
aX:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aY
aZ:
	m.StepsLeft = b - 1
	cA = Fn6759(m, H, ar, 2)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto a2
	}
	aU = cA
	goto a0
a1:
	aW = aU
	goto q
E:
	cO = *(*int32)(unsafe.Add(a, _consts[92]))
	I = cO
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto a3
	}
	J = s
	as = I
a4:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto a5
	}
	aY = 0
a6:
	if base.B2i32(cX == 0)|base.B2i32(aY == 0) != 0 {
		goto a7
	}
	aZ = J
a8:
	c7 = m.G1
	if c7 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		h = e
		i = s
		j = I
		k = d
		l = o
		n = a2
		goto a
	}
	c = a1
	goto H
a3:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	cW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	J = cV
	as = cW
	goto a4
ba:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = J
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = as
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	a1 = 0
	goto r
a5:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aY = c4
	goto a6
a7:
	m.StepsLeft = b - 1
	c5 = Fn6759(m, J, as, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto ba
	}
	aZ = c5
	goto a8
a9:
	a1 = aZ
	goto r
I:
	K = I
	goto J
K:
	if K != 0 {
		at = K
		goto i
	}
	dk = base.B2i32(d == 0)
	if d == 0 {
		S = dk
		T = o
		goto j
	}
	a3 = d & 2
	if a3 != 0 {
		S = a3
		T = o
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = base.B2i32(a4&31 == 10)
	if a4&31 == 10 {
		at = dl
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, _consts[90]))
	L = dm
	goto L
M:
	m.StepsLeft = b - 1
	do = Fn4349(m, d, L)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = e
		i = c
		j = L
		k = d
		l = o
		n = 2
		goto a
	}
	N = do
	goto N
O:
	dr = base.B2i32(N == 0)
	if N == 0 {
		aD = e
		V = dr
		W = o
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = base.B2i32(a5&31 != 10)
	if a5&31 != 10 {
		aD = e
		V = a6
		W = o
		goto k
	}
	a7 = a6
	goto P
Q:
	O = at
	goto R
S:
	if O != 0 {
		bb = O
		v = o
		goto ac
	}
	du = base.B2i32(c == 0)
	if c == 0 {
		aE = e
		Y = du
		Z = o
		goto l
	}
	a8 = c & 2
	if a8 != 0 {
		aE = e
		Y = a8
		Z = o
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	au = a9
	q = base.B2i32(a9&31 == 10)
	goto T
U:
	if q != 0 {
		aw = au
		goto aa
	}
	dw = *(*int32)(unsafe.Add(a, _consts[90]))
	P = dw
	goto V
W:
	m.StepsLeft = b - 1
	dy = Fn4349(m, c, P)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = c
		j = P
		k = d
		l = q
		n = 3
		goto a
	}
	Q = dy
	goto X
Y:
	dB = base.B2i32(Q == 0)
	if Q == 0 {
		aF = e
		ab = dB
		ac = q
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av&31 != 10 {
		aF = e
		ab = av
		ac = q
		goto m
	}
	ba = av
	goto Z
ab:
	ax = aw & 8192
	if ax != 0 {
		bd = ax
		R = q
		goto ae
	}
	x = e
	y = ax
	z = q
	goto o
ad:
	dE = base.B2i32(c < 0)
	if c < 0 {
		x = e
		y = dE
		z = v
		goto o
	}
	bc = base.B2i32(c != 1)
	if c != 1 {
		g = e
		p = c
		aO = bc
		r = d
		C = v
		goto p
	}
	ae = e
	af = bc
	ag = v
	goto n
af:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&16384 == 0 {
		goto bb
	}
	aA = 1
	bf = ay & 16744448
	if bf == 0 {
		w = aA
		goto b
	}
	bg = c + 12
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dH == 0 {
		goto bc
	}
	t = 0
h:
	if t != 0 {
		ae = e
		af = t
		ag = R
		goto n
	}
	g = e
	p = c
	aO = t
	r = d
	C = R
	goto p
b:
	t = w
	goto h
s:
	w = 1
	goto b
t:
	aC = aB<<2 + bj - 4
	bk = aB
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dI != 0 {
		goto be
	}
	bl = bk - 1
	if bl != 0 {
		aC = aC - 4
		bk = bl
		goto bd
	}
	goto s
bc:
	if bf == 32768 {
		w = aA
		goto b
	}
	bi = int32(uint32(ay)>>15) & 511
	if bi == 0 {
		w = aA
		goto b
	}
	bj = bg
	aB = bi
	goto t
bf:
	bh = 1
	if az != bh {
		bj = be
		aB = az
		goto t
	}
	w = bh
	goto b
bb:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if az == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(be)))
	if dG == 0 {
		goto bf
	}
	t = 0
	goto h
be:
	t = 0
	goto h
ag:
	dK = *(*int32)(unsafe.Add(a, _consts[90]))
	U = dK
	goto ah
ai:
	m.StepsLeft = b - 1
	dM = Fn4349(m, d, U)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		h = U
		i = c
		j = S
		k = d
		l = T
		n = 4
		goto a
	}
	bm = dM
	goto aj
ak:
	dP = *(*int32)(unsafe.Add(a, _consts[36]))
	X = dP
	goto al
am:
	m.StepsLeft = b - 1
	Fn2269(m, X, 16818785, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = X
		i = c
		j = V
		k = d
		l = W
		n = 5
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dU = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = dU
	goto aq
ar:
	m.StepsLeft = b - 1
	dW = Fn4349(m, c, aa)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		h = aa
		i = c
		j = Y
		k = d
		l = Z
		n = 6
		goto a
	}
	bn = dW
	goto as
at:
	dZ = *(*int32)(unsafe.Add(a, _consts[36]))
	ad = dZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, ad, 16818785, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = ad
		i = c
		j = ab
		k = d
		l = ac
		n = 7
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bo = 0
	d4 = m.G1
	if d4 == 2 {
		goto bg
	}
	bp = bo
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bq = bo
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	aG = bp
bl:
	ek = m.G1
	br = 0
	if base.B2i32(ek == br)|base.B2i32(bq == br) != 0 {
		goto bm
	}
bn:
	em = m.G1
	if em == 0 {
		goto bo
	}
bp:
	ex = m.G1
	if ex == 1 {
		h = ae
		i = c
		j = af
		k = d
		l = ag
		n = 8
		goto a
	}
	goto az
bg:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bp = ea
	goto bh
bq:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bs
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bt
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aG
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bt
	goto bp
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bq = eh
	goto bj
bk:
	ej = *(*int32)(unsafe.Add(a, _consts[93]))
	aG = ej
	goto bl
bm:
	bs = 0
	m.StepsLeft = b - 1
	Fn2269(m, aG, 16920358, bs)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bq
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bu = 0
	eA = m.G1
	if eA == 2 {
		goto br
	}
	A = d
	bw = bu
bs:
	eH = m.G1
	if eH == 2 {
		goto bt
	}
	aH = bu
bu:
	eO = m.G1
	if eO != 0 {
		goto bv
	}
	ah = base.B2i32(A&1 == 0)
bw:
	eP = m.G1
	if eP == 0 {
		goto bx
	}
	aI = A
	ai = ah
by:
	eQ = m.G1
	bC = 0
	if base.B2i32(eQ == bC)|base.B2i32(aH == bC) != 0 {
		goto bz
	}
	aJ = aI
bA:
	eT = m.G1
	if eT == 0 {
		goto bB
	}
	aj = aJ
	bD = ai
bC:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aH == 1) != 0 {
		goto bD
	}
	bF = aj
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e7 = m.G1
	if e7 == 1 {
		h = x
		i = c
		j = y
		k = d
		l = z
		n = 9
		goto a
	}
	aK = ak
	goto aC
br:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 8
	eE = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	eG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	A = eF
	bw = eG
	goto bs
u:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bI
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 8
	ak = 0
	goto d
bt:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aH = eN
	goto bu
bv:
	ah = bw
	goto bw
bx:
	if ah != 0 {
		aj = A
		bD = ah
		goto bC
	}
	bx = 0
	by = A >> 1
	bz = bx - by
	bA = base.B2i32(by == -1073741824)
	if bA != bx {
		aI = bA
		ai = bz
		goto by
	}
	bB = 1
	ak = bz<<(uint(bB)%32) | bB
	goto d
bz:
	m.StepsLeft = b - 1
	eR = Fn1546(m, ai)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bG = aI
		bH = ai
		bI = 0
		goto u
	}
	aJ = eR
	goto bA
bB:
	ak = aJ
	goto d
bD:
	m.StepsLeft = b - 1
	eV = Fn1583(m, aj)
	a = m.M
	b = m.StepsLeft
	bE = 1
	eW = m.G1
	if eW == bE {
		bG = aj
		bH = bD
		bI = bE
		goto u
	}
	bF = eV
	goto bE
bF:
	ak = bF
	goto d
aD:
	bK = 0
	e9 = m.G1
	if e9 == 2 {
		goto bG
	}
	B = c
	bM = bK
bH:
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aL = bK
bJ:
	fn = m.G1
	if fn != 0 {
		goto bK
	}
	al = base.B2i32(B&1 == 0)
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	aM = B
	am = al
bN:
	fp = m.G1
	bS = 0
	if base.B2i32(fp == bS)|base.B2i32(aL == bS) != 0 {
		goto bO
	}
	aN = aM
bP:
	fs = m.G1
	if fs == 0 {
		goto bQ
	}
	an = aN
	bT = am
bR:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aL == 1) != 0 {
		goto bS
	}
	bV = an
bT:
	fw = m.G1
	if fw == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fG = m.G1
	if fG == 1 {
		h = x
		i = c
		j = y
		k = aK
		l = z
		n = 10
		goto a
	}
	b0 = ao
	goto aE
bG:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 8
	fd = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(bL)))
	ff = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	B = fe
	bM = ff
	goto bH
v:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bY
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bW
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	ao = 0
	goto e
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aL = fm
	goto bJ
bK:
	al = bM
	goto bL
bM:
	if al != 0 {
		an = B
		bT = al
		goto bR
	}
	bN = 0
	bO = B >> 1
	bP = bN - bO
	bQ = base.B2i32(bO == -1073741824)
	if bQ != bN {
		aM = bQ
		am = bP
		goto bN
	}
	bR = 1
	ao = bP<<(uint(bR)%32) | bR
	goto e
bO:
	m.StepsLeft = b - 1
	fq = Fn1546(m, am)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		bW = aM
		bX = am
		bY = 0
		goto v
	}
	aN = fq
	goto bP
bQ:
	ao = aN
	goto e
bS:
	m.StepsLeft = b - 1
	fu = Fn1583(m, an)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fv = m.G1
	if fv == bU {
		bW = an
		bX = bT
		bY = bU
		goto v
	}
	bV = fu
	goto bT
bU:
	ao = bV
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	D = base.B2i32(r == 0)
	goto aG
aH:
	if D != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2743(m, g, r)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = g
		i = p
		j = D
		k = r
		l = C
		n = 11
		goto a
	}
	goto f
aK:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = p
	ap = base.B2i32(p == 0)
	goto aL
aM:
	if ap != 0 {
		goto g
	}
	if p&3 != 0 {
		goto g
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2743(m, g, p)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = g
		i = p
		j = D
		k = ap
		l = C
		n = 12
		goto a
	}
	goto g
aP:
	aP = p
	goto aQ
aR:
	if aP != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fR&8 != 0 {
		goto c
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn6705(m, g)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = g
		i = aP
		j = D
		k = ap
		l = C
		n = 13
		goto a
	}
	goto c
aU:
	m.StepsLeft = b
	return g
}
func Fn5254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b9, ca, cb, cc, cd, u, ce, cf, cg, ch, ci, cj, G, v, d int32
	var ah, aW, aX, ck, cl, cm, cn, co, cp, cq, h, cr, aY, c, H, cs int32
	var aZ, ct, a0, a1, I, cu, cv, cw, cx, cy, J, cz, cA, cB, cC, ai int32
	var a2, a3, a4, cD, cE, cF, cG, cH, cI, cJ, a5, cK, cL, aj, A, cM int32
	var j, cN, cO, cP, cQ, cR, cS, a6, cT, cU, ak, cV, a7, cW, al, cX int32
	var K, am, an, ao, cY, a8, a9, cZ, c0, c1, c2, c3, c4, c5, c6, L int32
	var c7, c8, c9, da, db, dc, N, dd, de, ba, df, O, bb, B, dg, ap int32
	var dh, di, bc, P, dj, aq, bd, dk, dl, ar, be, dm, dn, as, bf, do int32
	var dp, bg, Q, dq, at, au, av, aw, dr, ds, dt, du, dv, dw, dx, dy int32
	var R, dz, dA, dB, dC, dD, dE, dF, dG, bh, dH, dI, bi, dJ, dK, dL int32
	var dM, dN, dO, bj, dP, dQ, dR, dS, dT, bk, bl, dU, bm, e, ax, dV int32
	var bn, ay, i, dW, C, dX, bo, dY, dZ, d0, d1, d2, d3, d4, d5, S int32
	var d6, d7, d8, d9, ea, eb, ec, az, ed, bp, bq, ee, ef, w, eg, br int32
	var bs, eh, ei, bt, ej, bu, ek, bv, bw, el, em, en, eo, ep, bx, eq int32
	var er, es, et, eu, aA, ev, x, ew, ex, by, ey, ez, eA, bz, aB, eB int32
	var T, bA, aC, U, eC, bB, V, eD, eE, eF, eG, eH, W, eI, eJ, eK int32
	var eL, aD, bC, bD, bE, eM, eN, eO, eP, eQ, eR, eS, bF, eT, eU, aE int32
	var D, eV, k, eW, eX, eY, eZ, e0, e1, bG, e2, e3, aF, e4, bH, e5 int32
	var aG, e6, X, aH, aI, aJ, e7, bI, bJ, e8, e9, fa, fb, fc, fd, fe int32
	var ff, Y, fg, fh, fi, fj, fk, Z, E, fl, fm, fn, fo, fp, fq, l int32
	var fr, fs, ft, fu, fv, fw, fx, g, bK, bL, bM, bN, aa, bO, fy, fz int32
	var fA, fB, fC, fD, fE, ab, fF, fG, bP, bQ, bR, bS, fH, bT, fI, bU int32
	var bV, ac, y, aK, F, aL, fJ, bW, aM, fK, bX, fL, fM, ad, fN, bY int32
	var bZ, fO, fP, aN, n, ae, fQ, fR, b0, fS, aO, fT, aP, fU, af, fV int32
	var fW, fX, b1, ag, fY, b2, aQ, b3, aR, aS, aT, aU, fZ, f0, f1, f2 int32
	var f3, f4, o, f5, f6, f7, b4, f8, b5, aV, b6, f9, b7, ga, gb, b8 int32
	var gc, p, q, r, s, t, gd, ge, gf, gg, gh, gi, z, gj, gk, gl int32
	f = 0
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	G = l0
	v = l1
	d = l2
	ah = l3
	aW = f
	aX = f
u:
	ck = m.G1
	if ck == 2 {
		goto v
	}
	h = f
w:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	c = aW
	H = aX
y:
	cs = m.G1
	if H != 0 {
		goto z
	}
	aZ = 1
A:
	if aZ != 0 {
		goto B
	}
C:
	dc = m.G1
	if dc != 0 {
		goto D
	}
	N = base.B2i32(c&255 == 14)
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
	aw = N
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	bm = c
I:
	e = bm
	ax = aw
g:
	dV = m.G1
	if dV == 0 {
		goto J
	}
	ay = v
	i = ax
K:
	dW = m.G1
	if dW == 0 {
		goto L
	}
	C = ay
M:
	dX = m.G1
	if C != 0 {
		goto N
	}
	bo = 1
O:
	if bo == 0 {
		Z = C
		E = d
		goto h
	}
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	x = C
Q:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto R
	}
	by = base.B2i32(x&1 == 0)
S:
	if ew|by != 0 {
		goto T
	}
	aB = x >> 1
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	aC = aB
	U = d
W:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
Y:
	fk = m.G1
	if fk == 0 {
		goto Z
	}
	Z = aC
	E = U
h:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto aa
	}
	b5 = Z
ab:
	aV = b5
	b6 = E
ac:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
	b8 = G
ae:
	gc = m.G1
	if gc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	G = ce
	v = cj
	d = cf
	ah = cg
	aW = ch
	aX = ci
	goto u
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = t
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(z))) = G
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = s
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 24
	m.StepsLeft = b
	return 0
v:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	h = cq
	goto w
x:
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	c = aY
	H = base.B2i32(aY != 2)
	goto y
z:
	aZ = cs
	goto A
B:
	ct = m.G1
	a0 = 0
	if base.B2i32(ct == a0)|base.B2i32(h == a0) != 0 {
		goto ag
	}
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	goto C
ag:
	a1 = 2
	I = 0
	cu = m.G1
	if cu == a1 {
		goto aj
	}
	ai = a1
	a2 = I
	a3 = I
	a4 = I
ak:
	cD = m.G1
	if cD == 2 {
		goto al
	}
	a5 = I
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	am = a2
	an = a3
	ao = a4
ao:
	cY = m.G1
	a8 = 0
	if base.B2i32(cY == a8)|base.B2i32(a5 == a8) != 0 {
		goto ap
	}
aq:
	c0 = m.G1
	if c0 == 0 {
		goto ar
	}
i:
	da = m.G1
	if da == 1 {
		p = v
		q = d
		r = c
		s = H
		t = 0
		goto a
	}
	goto ah
aj:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	cA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ai = cz
	a2 = cA
	a3 = cC
	a4 = cB
	goto ak
as:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	goto i
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a5 = cJ
	goto am
an:
	cL = m.G0
	aj = cL - 16
	m.G0 = aj
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	j = cM
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if cN != 0 {
		goto au
	}
av:
	cP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ&2147418113 == 1717960705 {
		goto aw
	}
	a6 = j + 28
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	cU = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if uint32(a6) < uint32(cT+cU<<2) {
		j = a6
		goto at
	}
	K = 0
b:
	am = K
	an = A
	ao = aj
	goto ao
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if cV&2 != 0 {
		K = ak
		goto b
	}
	a7 = ak
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a7-4)))
	al = cW & -4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cX&2 == 0 {
		a7 = al
		goto ay
	}
	K = al
	goto b
au:
	cO = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cO != 0 {
		goto ax
	}
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	K = cS
	goto b
ap:
	a9 = 1
	m.StepsLeft = b - 1
	Fn6927(m, an, am, a9, ai)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == a9 {
		goto as
	}
	goto aq
ar:
	m.G0 = ao + 16
	goto i
ai:
	m.StepsLeft = b
	return -1
D:
	N = H
	goto E
F:
	if N != 0 {
		bb = N
		goto j
	}
	de = base.B2i32(c == 0)
	if c == 0 {
		av = de
		goto k
	}
	ba = c & 3
	if ba != 0 {
		av = ba
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	O = df&31 - 5
	switch O {
	case 0:
		e = c
		ax = O
		goto g
	default:
		av = O
	case 15:
		bb = O
		goto j
	}
k:
	aw = av
	goto G
j:
	B = 0
	dg = m.G0
	ap = dg - 16
	if c == B {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if dh&31 != 20 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+16)))
	au = di
l:
	e = au
	ax = bb
	goto g
c:
	if 44799 < uint32(c) {
		goto az
	}
	bc = 8
aA:
	P = int32(uint32(c) >> (uint(bc) % 32))
	if P == 0 {
		at = B
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(dj) <= uint32(P) {
		at = B
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aq
	bd = aq + 20
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+16))))
	if dk&1 == 0 {
		goto aB
	}
	ar = bd
aC:
	be = int32(uint32(P) >> 9)
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(dm) <= uint32(be) {
		Q = B
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = *(*int32)(unsafe.Add(a, uint32(dn+be<<2)))
	if as == 0 {
		Q = B
		goto n
	}
	bf = as + 20
	do = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	if do&1 != 0 {
		goto aD
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dp
aE:
	Q = bg + P&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ap + 12
	if Q == 0 {
		goto aF
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	at = dq
m:
	au = at
	goto l
az:
	bc = 12
	goto aA
aB:
	dl = *(*int32)(unsafe.Add(a, uint32(bd)))
	ar = dl
	goto aC
aD:
	bg = bf
	goto aE
aF:
	au = 0
	goto l
H:
	ds = m.G1
	if ds == 2 {
		goto aG
	}
	R = c
aH:
	dz = m.G1
	dA = m.G1
	if dA == 2 {
		goto aI
	}
	bh = 0
aJ:
	if base.B2i32(dz == 0)|base.B2i32(bh == 0) != 0 {
		goto aK
	}
	bi = R
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bl = 1
	dU = m.G1
	if dU == bl {
		p = v
		q = d
		r = c
		s = aw
		t = bl
		goto a
	}
	bm = bk
	goto I
aG:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	R = dy
	goto aH
aN:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + bj
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = R
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + bj
	bk = 0
	goto o
aI:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bh = dG
	goto aJ
aK:
	m.StepsLeft = b - 1
	dH = Fn4368(m, R, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aN
	}
	bi = dH
	goto aL
aM:
	bk = bi
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	bn = 0
	ay = bn
	i = base.B2i32(d == bn)
	goto K
L:
	if i != 0 {
		aV = ay
		b6 = d
		goto ac
	}
	C = base.B2i32(0 <= d)
	goto M
N:
	bo = dX
	goto O
P:
	dZ = m.G1
	if dZ == 2 {
		goto aO
	}
	S = e
aP:
	d6 = m.G1
	if d6 == 2 {
		goto aQ
	}
	az = 0
aR:
	ed = m.G1
	bp = 0
	if base.B2i32(ed == bp)|base.B2i32(az == bp) != 0 {
		goto aS
	}
	w = S
aT:
	eg = m.G1
	br = 0
	if base.B2i32(eg == br)&base.B2i32(br <= w+1073741824) != 0 {
		goto aU
	}
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(az == 1) != 0 {
		goto aV
	}
	bu = w
aW:
	ek = m.G1
	if ek == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ev = m.G1
	if ev == 1 {
		p = C
		q = d
		r = e
		s = i
		t = 2
		goto a
	}
	x = aA
	goto Q
aO:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	S = d5
	goto aP
p:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bw
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bx
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bv
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bx
	aA = 0
	goto d
aQ:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	az = ec
	goto aR
aS:
	bq = 0
	m.StepsLeft = b - 1
	ee = Fn5875(m, S, bq)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		bv = S
		bw = bq
		goto p
	}
	w = ee
	goto aT
aU:
	bs = 1
	aA = w<<(uint(bs)%32) | bs
	goto d
aV:
	m.StepsLeft = b - 1
	ei = Fn1546(m, w)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ej = m.G1
	if ej == bt {
		bv = w
		bw = bt
		goto p
	}
	bu = ei
	goto aW
aX:
	aA = bu
	goto d
R:
	by = i
	goto S
T:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 3) != 0 {
		goto aY
	}
	bz = x
aZ:
	aB = bz
	goto U
aY:
	m.StepsLeft = b - 1
	ez = Fn4175(m, x)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		p = x
		q = d
		r = e
		s = i
		t = 3
		goto a
	}
	bz = ez
	goto aZ
V:
	T = aB + d
	bA = base.B2i32(0 <= T)
	if 0 <= T {
		Z = bA
		E = T
		goto h
	}
	aC = bA
	U = T
	goto W
X:
	bB = 2
	V = 0
	eD = m.G1
	if eD == bB {
		goto a0
	}
	aD = bB
	bC = V
	bD = V
	bE = V
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	bF = V
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	aH = bC
	aI = bD
	aJ = bE
a5:
	e7 = m.G1
	bI = 0
	if base.B2i32(e7 == bI)|base.B2i32(bF == bI) != 0 {
		goto a6
	}
a7:
	e9 = m.G1
	if e9 == 0 {
		goto a8
	}
q:
	fj = m.G1
	if fj == 1 {
		p = aC
		q = U
		r = e
		s = i
		t = 4
		goto a
	}
	goto Y
a0:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(W)))
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aD = eI
	bC = eJ
	bD = eL
	bE = eK
	goto a1
a9:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	goto q
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bF = eS
	goto a3
a4:
	eU = m.G0
	aE = eU - 16
	m.G0 = aE
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = D
	eV = *(*int32)(unsafe.Add(a, uint32(D+8)))
	k = eV
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)))
	if eW != 0 {
		goto bb
	}
bc:
	eY = *(*int32)(unsafe.Add(a, uint32(k+16)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ&2147418113 == 1717960705 {
		goto bd
	}
	bG = k + 28
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	e3 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(bG) < uint32(e2+e3<<2) {
		k = bG
		goto ba
	}
	X = 0
e:
	aH = X
	aI = D
	aJ = aE
	goto a5
be:
	aF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if e4&2 != 0 {
		X = aF
		goto e
	}
	bH = aF
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bH-4)))
	aG = e5 & -4
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if e6&2 == 0 {
		bH = aG
		goto bf
	}
	X = aG
	goto e
bb:
	eX = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if eX != 0 {
		goto be
	}
	goto bc
bd:
	e0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	X = e1
	goto e
a6:
	bJ = 1
	m.StepsLeft = b - 1
	Fn6927(m, aI, aH, bJ, aD)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == bJ {
		goto a9
	}
	goto a7
a8:
	m.G0 = aJ + 16
	goto q
Z:
	m.StepsLeft = b
	return U
aa:
	fm = m.G1
	if fm == 2 {
		goto bg
	}
	g = e
	bK = f
	bL = f
	bM = f
	bN = f
	aa = E
	bO = f
bh:
	fy = m.G1
	if fy == 2 {
		goto bi
	}
	ab = f
bj:
	fF = m.G1
	if fF == 0 {
		goto bk
	}
	ac = bK
	y = bL
	aK = bM
	F = bN
	aL = bO
bl:
	fJ = m.G1
	if ac != 0 {
		goto bm
	}
	bW = 1
bn:
	aM = 0
	fK = m.G1
	if base.B2i32(fK == aM)|base.B2i32(ab == aM) != 0 {
		goto bo
	}
	bX = aM
bp:
	if bX != 0 {
		goto bq
	}
	ad = aK
br:
	fN = m.G1
	if fN == 0 {
		goto bs
	}
	n = ac
	ae = ad
bt:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(ab == 1) != 0 {
		goto bu
	}
	aO = g
bv:
	fT = m.G1
	if fT == 0 {
		goto bw
	}
	aP = aO
bx:
	fU = m.G1
	if fU == 0 {
		goto by
	}
	af = aP
bz:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(ab == 2) != 0 {
		goto bA
	}
	b1 = af
bB:
	ag = b1
bC:
	fY = m.G1
	if fY == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f8 = m.G1
	if f8 == 1 {
		p = Z
		q = E
		r = e
		s = i
		t = 5
		goto a
	}
	b5 = b4
	goto ab
bg:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 28
	fq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(l)))
	fs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(l)+24))
	fw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g = fr
	bK = fs
	bL = ft
	bM = fx
	bN = fu
	aa = fw
	bO = fv
	goto bh
f:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aL
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 28
	b4 = 0
	goto r
bi:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	ab = fE
	goto bj
bk:
	fG = m.G0
	bP = 16
	bQ = fG - bP
	m.G0 = bQ
	bR = g + bP
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS&8192 != 0 {
		goto bE
	}
	bT = bR
bF:
	fI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bU = 127
	bV = int32(uint32(bS)>>22) & bU
	ac = base.B2i32(bV != bU)
	y = bT
	aK = bV
	F = bQ
	aL = fI
	goto bl
bE:
	fH = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = fH
	goto bF
bm:
	bW = fJ
	goto bn
bo:
	bX = bW
	goto bp
bq:
	m.StepsLeft = b - 1
	fL = Fn1843(m, g)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aR = g
		aS = ac
		aT = aK
		aU = 0
		goto f
	}
	ad = fL
	goto br
bs:
	bY = 0
	if ad < bY {
		aN = bY
		goto s
	}
	bZ = ad & 16777215
	fO = *(*int32)(unsafe.Add(a, _consts[22]))
	if fO <= bZ {
		aN = 0
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bZ<<4)+uint32(_consts[23])))
	aN = fP
s:
	n = y + aL
	ae = aN
	goto bt
bu:
	m.StepsLeft = b - 1
	fR = Fn5876(m, g)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fS = m.G1
	if fS == b0 {
		aR = g
		aS = n
		aT = ae
		aU = b0
		goto f
	}
	aO = fR
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aa
	aP = base.B2i32(aO == 0)
	goto bx
by:
	if aP == 0 {
		ag = y + aa
		goto bC
	}
	af = F + 12
	goto bz
bA:
	m.StepsLeft = b - 1
	fW = Fn5893(m, y, n, af, ae)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		aR = af
		aS = n
		aT = ae
		aU = 2
		goto f
	}
	b1 = fW
	goto bB
bD:
	m.G0 = F + 16
	if uint32(n) < uint32(ag) {
		goto bG
	}
	b2 = ag
bH:
	if ag != 0 {
		goto bI
	}
	aQ = 0
bJ:
	if aQ != 0 {
		goto bK
	}
	b3 = n
bL:
	b4 = b3 - y
	goto r
bG:
	b2 = n
	goto bH
bI:
	aQ = b2
	goto bJ
bK:
	b3 = aQ
	goto bL
ad:
	b7 = 1
	m.StepsLeft = b - 1
	ga = Fn5231(m, G, e, aV, 0, b7, ah)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == b7 {
		p = aV
		q = b6
		r = e
		s = i
		t = 6
		goto a
	}
	b8 = ga
	goto ae
af:
	m.StepsLeft = b
	return b8
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bM, bN, bO, bP, bQ, D, bR, bS, bT, bU, bV, bW, bX, bY, c int32
	var h, J, a7, a8, a9, ba, bb, bZ, b0, b1, b2, b3, b4, b5, i, b6 int32
	var b7, ad, b8, ae, g, f, V, d, b9, bc, ca, cb, W, cc, X, cd int32
	var R, ce, cf, cg, bd, ch, be, k, ci, K, cj, L, ay, S, ck, af int32
	var az, bf, cl, aA, bg, cm, bh, aB, bi, aC, cn, co, Y, Z, ag, aD int32
	var aa, ah, cp, cq, cr, cs, ct, cu, aE, cv, cw, cx, ai, aF, aj, cy int32
	var cz, cA, cB, cC, cD, cE, aG, cF, bj, cG, cH, ak, cI, bk, cJ, cK int32
	var bl, bm, cL, cM, cN, cO, cP, cQ, aH, cR, cS, cT, bn, cU, aI, cV int32
	var e, ab, l, aJ, aK, N, cW, al, cX, cY, cZ, c0, bo, n, c1, bp int32
	var T, ac, c2, c3, E, aL, U, c4, bq, am, aM, br, c5, aN, c6, aO int32
	var bs, bt, bu, c7, c8, an, ao, aP, aQ, ap, aR, c9, da, db, dc, dd int32
	var de, aS, df, dg, dh, aq, aT, ar, di, dj, dk, dl, dm, dn, do, aU int32
	var dp, bv, dq, dr, as, ds, bw, dt, du, bx, by, dv, dw, dx, dy, dz int32
	var dA, aV, dB, dC, dD, bz, dE, bA, O, o, P, F, G, H, dF, dG int32
	var dH, aW, dI, at, bB, au, bC, aX, aY, aZ, dJ, dK, dL, av, aw, dM int32
	var dN, dO, bD, p, q, r, j, s, t, u, dP, bE, a0, a1, a2, a3 int32
	var a4, a5, dQ, dR, ax, dS, dT, dU, bF, bG, bH, bI, bJ, bK, bL, dV int32
	var dW, a6, dX, dY, dZ, v, w, x, y, z, A, B, C, d0, d1, d2 int32
	var d3, d4, d5, I, d6, d7, d8 int32
	Q = 0
	bM = m.G1
	if bM == 2 {
		goto h
	}
	c = l0
	h = l1
	J = l2
	a7 = Q
	a8 = Q
	a9 = Q
	ba = Q
	bb = Q
i:
	bZ = m.G1
	if bZ == 2 {
		goto j
	}
	i = Q
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ae = a7
	g = a8
	f = a9
	V = ba
	d = bb
m:
	b9 = m.G1
	bc = 0
	if base.B2i32(b9 == bc)|base.B2i32(i == bc) != 0 {
		goto n
	}
	W = ae
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	X = W
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	R = J
s:
	ce = m.G1
	if ce|R != 0 {
		goto t
	}
	k = h >> 1
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	Y = c
	Z = k
	ag = R
	aD = X
	aa = g
	ah = f
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	aI = aD
y:
	cV = m.G1
	if cV == 0 {
		p = Y
		q = Z
		r = ag
		j = aI
		s = aa
		t = ah
		u = d
		goto b
	}
	e = Y
	ab = Z
	l = ag
	aJ = aI
	aK = aa
	N = ah
z:
	cW = m.G1
	if cW != 0 {
		goto A
	}
	al = base.B2i32(aJ == 0)
B:
	cX = m.G1
	if al|cX != 0 {
		goto C
	}
	n = ab >> 1
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	T = ab
	ac = aK
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
	an = e
	ao = T
	aP = n
	aQ = ac
	ap = N
	aR = d
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
	bA = ao
J:
	O = an
	o = bA
	P = aP
	F = aQ
	G = ap
	H = aR
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
	aW = O
L:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	at = aW
	bB = o
	au = l
	bC = P
	aX = F
	aY = G
	aZ = H
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
	av = bB
	aw = bC
P:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
	bD = aw
R:
	p = at
	q = av
	r = au
	j = bD
	s = aX
	t = aY
	u = aZ
b:
	dP = m.G1
	if dP == 0 {
		goto S
	}
	bE = p
	a0 = q
	a1 = r
	a2 = j
	a3 = s
	a4 = t
	a5 = u
T:
	dQ = m.G1
	if dQ == 0 {
		goto U
	}
	ax = bE
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	dU = m.G1
	if dU == 0 {
		goto Y
	}
	bF = ax
	bG = a0
	bH = a1
	bI = a2
	bJ = a3
	bK = a4
	bL = a5
Z:
	dV = m.G1
	if dV == 0 {
		goto aa
	}
	a6 = bF
ab:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 8) != 0 {
		goto ac
	}
ad:
	dZ = m.G1
	if dZ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(D)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = bR
	h = bY
	J = bS
	a7 = bT
	a8 = bU
	a9 = bV
	ba = bW
	bb = bX
	goto i
a:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = C
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = B
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 32
	m.StepsLeft = b
	return 0
j:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = b5
	goto k
l:
	b7 = m.G0
	ad = b7 - 16
	m.G0 = ad
	b8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ae = ad + 12
	g = base.B2i32(J != 2)
	f = ad + 8
	V = ad
	d = b8
	goto m
n:
	m.StepsLeft = b - 1
	ca = Fn5094(m, h, ae, f, d, g)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		v = c
		w = h
		x = J
		y = ae
		z = g
		A = f
		B = d
		C = 0
		goto a
	}
	W = ca
	goto o
p:
	switch W {
	case 0:
	default:
		at = c
		bB = h
		au = J
		bC = W
		aX = g
		aY = f
		aZ = d
		goto N
	case 2:
		p = c
		q = h
		r = J
		j = W
		s = g
		t = f
		u = d
		goto b
	}
	X = h & 1
	goto q
r:
	if g != 0 {
		e = c
		ab = h
		l = J
		aJ = X
		aK = g
		N = f
		goto z
	}
	R = base.B2i32(X == 0)
	goto s
t:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 1) != 0 {
		goto af
	}
	be = h
ag:
	k = be
	goto u
af:
	m.StepsLeft = b - 1
	cg = Fn4175(m, h)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ch = m.G1
	if ch == bd {
		v = c
		w = h
		x = R
		y = X
		z = g
		A = f
		B = d
		C = bd
		goto a
	}
	be = cg
	goto ag
v:
	K = 2
	if c == K {
		p = c
		q = k
		r = R
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if cj == 0 {
		bE = c
		a0 = k
		a1 = R
		a2 = K
		a3 = g
		a4 = f
		a5 = d
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if L <= k {
		p = c
		q = k
		r = L
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	if k < 0 {
		goto ah
	}
	S = k
ai:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&32 == 0 {
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aA = *(*int32)(unsafe.Add(a, uint32(cl+S<<2)))
	if aA == -1 {
		p = c
		q = S
		r = L
		j = K
		s = aA
		t = f
		u = d
		goto b
	}
	bg = c + 48
	cm = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = bg
	aB = aA
	bi = f
	aC = cm
ak:
	cn = *(*int32)(unsafe.Add(a, uint32(aC+S<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = co
	Z = cn - aB
	ag = bh
	aD = aC
	aa = aB
	ah = bi
	goto w
ah:
	ay = k + L
	if ay <= 0 {
		p = c
		q = ay
		r = L
		j = K
		s = g
		t = f
		u = d
		goto b
	}
	S = ay
	goto ai
aj:
	af = c + 36
	az = *(*int32)(unsafe.Add(a, uint32(af+S<<2)))
	if az == -1 {
		p = c
		q = S
		r = L
		j = K
		s = az
		t = af
		u = d
		goto b
	}
	bf = L << 2
	bh = bf
	aB = az
	bi = af
	aC = af + bf
	goto ak
x:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	ai = Y
	aF = aa
	aj = Z
am:
	cy = m.G1
	if cy == 2 {
		goto an
	}
	aG = 0
ao:
	cF = m.G1
	bj = 0
	if base.B2i32(cF == bj)|base.B2i32(aG == bj) != 0 {
		goto ap
	}
	ak = aj
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(aG == 1) != 0 {
		goto ar
	}
as:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		v = Y
		w = Z
		x = ag
		y = aD
		z = aa
		A = ah
		B = d
		C = 2
		goto a
	}
	aI = bn
	goto y
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	cw = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ai = cv
	aF = cw
	aj = cx
	goto am
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = bm
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = ai
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bl
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	bn = 0
	goto d
an:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aG = cE
	goto ao
ap:
	m.StepsLeft = b - 1
	cG = Fn5896(m, ai, aF, aj)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		bl = aj
		bm = 0
		goto e
	}
	ak = cG
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5882(m, ak, ai)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cJ = m.G1
	if cJ == bk {
		bl = ak
		bm = bk
		goto e
	}
	goto as
at:
	bn = ak
	goto d
A:
	al = aJ
	goto B
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(i == 3) != 0 {
		goto au
	}
	bo = al
av:
	n = bo
	goto D
au:
	m.StepsLeft = b - 1
	cZ = Fn4175(m, ab)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		v = e
		w = ab
		x = l
		y = al
		z = aK
		A = N
		B = d
		C = 3
		goto a
	}
	bo = cZ
	goto av
E:
	bp = 2
	T = bp
	ac = base.B2i32(e == bp)
	goto F
G:
	if ac != 0 {
		O = e
		o = T
		P = n
		F = ac
		G = N
		H = d
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c3 == 0 {
		bF = e
		bG = T
		bH = l
		bI = n
		bJ = ac
		bK = N
		bL = d
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if E <= n {
		O = e
		o = T
		P = n
		F = E
		G = N
		H = d
		goto c
	}
	if n < 0 {
		goto aw
	}
	U = n
ax:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c4&32 == 0 {
		goto ay
	}
	br = 2
	c5 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	aN = *(*int32)(unsafe.Add(a, uint32(c5+U<<(uint(br)%32))))
	if aN == -1 {
		O = e
		o = br
		P = U
		F = E
		G = aN
		H = d
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e+48)))
	aO = aN
	bs = d
	bt = c6
az:
	bu = U << 2
	c7 = *(*int32)(unsafe.Add(a, uint32(bt+bu)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	an = c8
	ao = c7 - aO
	aP = bu
	aQ = E
	ap = aO
	aR = bs
	goto H
aw:
	aL = n + E
	if aL <= 0 {
		O = e
		o = T
		P = aL
		F = E
		G = N
		H = d
		goto c
	}
	U = aL
	goto ax
ay:
	bq = 2
	am = e + 36
	aM = *(*int32)(unsafe.Add(a, uint32(am+U<<(uint(bq)%32))))
	if aM == -1 {
		O = e
		o = bq
		P = U
		F = E
		G = aM
		H = am
		goto c
	}
	aO = aM
	bs = am
	bt = am + E<<2
	goto az
I:
	da = m.G1
	if da == 2 {
		goto aA
	}
	aq = an
	aT = ap
	ar = ao
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	aU = 0
aD:
	dp = m.G1
	bv = 0
	if base.B2i32(dp == bv)|base.B2i32(aU == bv) != 0 {
		goto aE
	}
	as = ar
aF:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(aU == 1) != 0 {
		goto aG
	}
aH:
	du = m.G1
	if du == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dE = m.G1
	if dE == 1 {
		v = an
		w = ao
		x = l
		y = aP
		z = aQ
		A = ap
		B = aR
		C = 4
		goto a
	}
	bA = bz
	goto J
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aS)))
	dg = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aq = df
	aT = dg
	ar = dh
	goto aB
g:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = by
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aq
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bx
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	bz = 0
	goto f
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aU = do
	goto aD
aE:
	m.StepsLeft = b - 1
	dq = Fn5896(m, aq, aT, ar)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bx = ar
		by = 0
		goto g
	}
	as = dq
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5882(m, as, aq)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dt = m.G1
	if dt == bw {
		bx = as
		by = bw
		goto g
	}
	goto aH
aI:
	bz = as
	goto f
K:
	m.StepsLeft = b - 1
	dG = Fn1353(m, l, o)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		v = O
		w = o
		x = l
		y = P
		z = F
		A = G
		B = H
		C = 5
		goto a
	}
	aW = dG
	goto L
M:
	p = aW
	q = o
	r = l
	j = l
	s = F
	t = G
	u = H
	goto b
O:
	dK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	av = dL
	aw = dK
	goto P
Q:
	m.StepsLeft = b - 1
	dN = Fn5326(m, at, av, aw, au)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		v = at
		w = av
		x = au
		y = aw
		z = aX
		A = aY
		B = aZ
		C = 6
		goto a
	}
	bD = dN
	goto R
S:
	m.G0 = V + 16
	m.StepsLeft = b
	return j
U:
	dR = *(*int32)(unsafe.Add(a, _consts[36]))
	ax = dR
	goto V
W:
	m.StepsLeft = b - 1
	Fn2269(m, ax, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		v = ax
		w = a0
		x = a1
		y = a2
		z = a3
		A = a4
		B = a5
		C = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dW = *(*int32)(unsafe.Add(a, _consts[36]))
	a6 = dW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2269(m, a6, 16886353, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		v = a6
		w = bG
		x = bH
		y = bI
		z = bJ
		A = bK
		B = bL
		C = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5412(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, V, l, v, aR, n, W, j, X, Y, w, Z, aa, ab, x, ac int32
	var ad, ae, y, aS, af, g, e, ag, d, ah, f, z, ai, A, aj, ak int32
	var B, C, D, al, am, an, aT, ao, ap, aq, aU, E, ar, F, as, G int32
	var aV, at, H, aW, au, av, aw, ax, s, aX, t, c, o, p, aY, ay int32
	var aZ, a0, k, I, q, J, K, L, az, N, a1, u, O, r, a2, P int32
	var h, a3, aA, a4, Q, aB, aC, aD, a5, aE, a6, aF, a7, aG, a8, a9 int32
	var aH, aI, aJ, R, S, ba, aK, aL, aM, T, aN, aO, bb, U int32
	var aP, aQ, bc, bd int64
	_ = a1
	i = l1
	V = 0
	l = i >> 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 4
	j = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = j - 1
	aP = base.I64_extend_i32_s(l) * -7046029254386353131
	Y = base.I32_wrap_i64(int64(uint64(aP)>>32) ^ aP)
	w = X & Y
	Z = n + w<<(uint(W)%32)
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa < 0 {
		ae = w
		goto c
	}
	if aa == l {
		t = Z
		goto d
	}
	ab = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = (ab + 1) & X
	ac = n + x<<4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 0 {
		ae = x
		goto c
	}
	if ad != l {
		ab = x
		goto i
	}
	t = ac
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = t
	c = t
j:
	o = i & 65535
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == -1 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	I = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I < q {
		goto l
	}
	r = I
m:
	if r < q {
		goto n
	}
o:
	if q == p {
		goto p
	}
	aK = q
	aL = k
q:
	aM = 1
	T = aL + r<<(uint(aM)%32)
	aN = (aK - r) << (uint(aM) % 32)
	if aN != 0 {
		goto r
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(i)
	aO = c + 4
	bb = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bb + 1
a:
	U = 0
e:
	m.StepsLeft = b
	return U
g:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if aR == l {
		c = v
		goto j
	}
	goto h
c:
	y = l0 + 8
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(j) < uint32(aS<<1+2) {
		goto t
	}
	av = ae
	aw = n
u:
	ax = 4
	s = aw + av<<(uint(ax)%32)
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
	*(*int64)(unsafe.Add(a, uint32(s+ax))) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	t = s
	goto d
t:
	af = -5
	g = j << 1
	if 268435455 < uint32(g) {
		U = af
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn8127(m, j<<5)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		U = af
		goto e
	}
	if g == 0 {
		goto f
	}
	ag = g & 6
	if 8 <= uint32(g) {
		goto v
	}
	ai = V
w:
	A = e + ai<<4
	aj = ag
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	ak = aj - 1
	if ak != 0 {
		A = A + 16
		aj = ak
		goto x
	}
f:
	if j == 0 {
		goto y
	}
	B = g - 1
	C = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = n + C<<4
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 0 <= al {
		goto A
	}
B:
	ar = C + 1
	if ar != j {
		C = ar
		goto z
	}
	F = B
C:
	m.StepsLeft = b - 1
	Fn8128(m, n)
	a = m.M
	b = m.StepsLeft
	as = 4
	*(*int32)(unsafe.Add(a, uint32(l0+as))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	G = F & Y
	aV = *(*int32)(unsafe.Add(a, uint32(e+G<<(uint(as)%32))))
	if 0 <= aV {
		goto D
	}
	au = G
E:
	av = au
	aw = e
	goto u
v:
	d = e
	ah = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d+112))) = f
	*(*int32)(unsafe.Add(a, uint32(d+96))) = f
	*(*int32)(unsafe.Add(a, uint32(d+80))) = f
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(d+48))) = f
	*(*int32)(unsafe.Add(a, uint32(d+32))) = f
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	z = ah + 8
	if g&268435448 != z {
		d = d + 128
		ah = z
		goto F
	}
	if ag == 0 {
		goto f
	}
	ai = z
	goto w
y:
	F = -1
	goto C
A:
	aQ = base.I64_extend_i32_u(al) * -7046029254386353131
	am = B & base.I32_wrap_i64(int64(uint64(aQ)>>32)^aQ)
	an = e + am<<4
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 0 <= aT {
		goto G
	}
	E = an
H:
	bc = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bd
	goto B
G:
	ao = am
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = (ao + 1) & B
	aq = e + ap<<4
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= aU {
		ao = ap
		goto I
	}
	E = aq
	goto H
D:
	at = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = (at + 1) & F
	aW = *(*int32)(unsafe.Add(a, uint32(e+H<<4)))
	if 0 <= aW {
		at = H
		goto J
	}
	au = H
	goto E
k:
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ay = aY + int32(uint32(o)>>3)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a0 = int32(int64(aZ) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(a0)
	goto a
l:
	J = I
	K = q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = base.I32_div_s(J+K, int32(2))
	az = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k+L<<(uint(az)%32)))))
	a1 = base.B2i32(uint32(N) < uint32(o))
	if uint32(N) < uint32(o) {
		goto L
	}
	u = J
M:
	if uint32(N) < uint32(o) {
		goto N
	}
	O = L
O:
	if u < O {
		J = u
		K = O
		goto K
	}
	r = u
	goto m
L:
	u = L + az
	goto M
N:
	O = K
	goto O
n:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k+r<<1))))
	if a2 == i&65535 {
		goto a
	}
	goto o
p:
	if p == 512 {
		goto P
	}
	aH = 512
	aI = p << 1
	if aH <= aI {
		goto Q
	}
	aJ = aI
R:
	if p != 0 {
		goto S
	}
	R = 4
T:
	m.StepsLeft = b - 1
	S = Fn8130(m, k, R<<1)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = R
	*(*int32)(unsafe.Add(a, uint32(c+12))) = S
	ba = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aK = ba
	aL = S
	goto q
P:
	P = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(8192)))
	m.StepsLeft = b - 1
	h = Fn8127(m, P)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if a3&3 == 0 {
		goto b
	}
	if P == 0 {
		goto b
	}
	base.MemoryFill(m, h, int32(0), P)
b:
	if h == 0 {
		goto V
	}
	aA = c + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 < a4 {
		goto W
	}
X:
	aG = h + int32(uint32(o)>>3)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	a9 = int32(int64(a8) | int64(int32(1)<<(uint(i&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(a9)
	m.StepsLeft = b - 1
	Fn8128(m, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	goto a
V:
	m.StepsLeft = b
	return -5
W:
	Q = k
	aB = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aD = h + int32(uint32(aC)>>3)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aE = 1
	a6 = int32(int64(a5) | int64(aE<<(uint(aC&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(a6)
	aF = aB + aE
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aF < a7 {
		Q = Q + 2
		aB = aF
		goto Y
	}
	goto X
Q:
	aJ = aH
	goto R
S:
	R = aJ
	goto T
U:
	m.StepsLeft = b
	return -5
r:
	base.MemoryCopy(m, T+2, T, aN)
	goto s
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, dg, dh, di, dj, dk, e, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, K, R, c, a0, bO, bP, ah, ai, S, T, U, V, dx int32
	var dy, dz, dA, dB, dC, dD, j, dE, bQ, bR, a1, d, dF, bS, W, dG int32
	var dH, dI, dJ, dK, X, dL, dM, dN, dO, dP, f, bT, bU, a2, a3, dQ int32
	var dR, dS, dT, dU, dV, dW, aj, dX, bV, ak, al, dY, bW, dZ, bX, d0 int32
	var d1, y, d2, am, a4, an, ao, d3, bY, bZ, ap, aq, d4, b0, d5, d6 int32
	var b1, d7, b2, a5, d8, d9, b3, ea, b4, b5, a6, a7, eb, ec, ed, ee int32
	var b6, D, ef, b7, a8, a9, ba, bb, bc, eg, eh, ei, ej, ek, el, Y int32
	var em, en, eo, ep, eq, er, b8, b9, ar, as, es, ca, et, eu, cb, ev int32
	var cc, at, ew, cd, ce, ex, ey, bd, be, ez, eA, cf, bf, k, au, bg int32
	var eB, bh, cg, E, ch, ci, F, bi, bj, bk, bl, eC, bm, G, av, eD int32
	var cj, ck, cl, bn, bo, eE, eF, eG, bp, eH, L, bq, eI, z, A, l int32
	var n, eJ, eK, eL, H, eM, eN, eO, cm, aw, cn, br, bs, ax, eP, Z int32
	var eQ, eR, eS, eT, eU, aa, eV, eW, eX, eY, eZ, g, co, cp, bt, bu int32
	var e0, e1, e2, e3, e4, e5, e6, ay, e7, cq, az, aA, e8, cr, e9, cs int32
	var fa, fb, B, fc, aB, bv, aC, aD, fd, ct, cu, aE, aF, fe, cv, ff int32
	var fg, cw, fh, cx, bw, fi, fj, cy, fk, cz, cA, bx, by, fl, fm, fn int32
	var fo, cB, I, fp, cC, bz, bA, bB, bC, bD, fq, fr, fs, ft, fu, fv int32
	var ab, fw, fx, fy, fz, fA, fB, cD, cE, aG, aH, fC, cF, fD, fE, fF int32
	var cG, aI, fG, cH, cI, fH, fI, bE, fJ, fK, bF, cJ, fL, fM, aJ, ac int32
	var aK, aL, ad, aM, aN, fN, fO, fP, bG, fQ, cK, ae, cL, cM, aO, cN int32
	var cO, cP, cQ, fR, cR, aP, bH, fS, aQ, fT, fU, fV, fW, fX, N, fY int32
	var fZ, f0, f1, f2, f3, aR, J, C, bI, cS, cT, f4, f5, f6, f7, f8 int32
	var f9, ga, bJ, gb, gc, cU, cV, O, cW, af, gd, ge, cX, gf, gg, bK int32
	var gh, cY, cZ, P, gi, aS, gj, gk, c0, gl, aT, gm, gn, aU, gp, bL int32
	var gq, c1, gr, aV, c2, gs, c3, c4, ag, gt, c5, bM, gu, c6, c7, c8 int32
	var gv, gw, gx, gy, gz, gA, Q, gB, gC, gD, c9, gE, da, aW, aX, db int32
	var dc, gF, aY, dd, bN, de, gG, df, aZ, o, p, q, r, s, t, u int32
	var v, w, x, gH, gI, gJ, gK, gL, gM, h, gN, gO, gP int32
	i = 0
	dg = m.G1
	if dg == 2 {
		goto r
	}
	K = l0
	R = l1
	c = l2
	a0 = i
	bO = i
	bP = i
	ah = i
	ai = i
	S = i
	T = i
	U = i
	V = i
s:
	dx = m.G1
	if dx == 2 {
		goto t
	}
	j = i
u:
	dE = m.G1
	if dE == 0 {
		goto v
	}
	a1 = bO
	d = bP
w:
	dF = m.G1
	bS = 0
	if base.B2i32(dF == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
y:
	eq = m.G1
	if eq == 0 {
		goto z
	}
	ar = a0
	as = a1
A:
	es = m.G1
	if as != 0 {
		goto B
	}
	ca = 1
C:
	if ca != 0 {
		goto D
	}
	at = ar
E:
	ew = m.G1
	if ew == 0 {
		goto F
	}
	bf = at
	k = as
	au = ah
	bg = ai
G:
	eB = m.G1
	if eB == 0 {
		goto H
	}
	cg = bg
I:
	E = R
	ch = bf
	ci = au
	F = cg
	bi = S
	bj = T
	bk = U
	bl = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC == 0 {
		goto K
	}
	G = ch
	av = ci
L:
	eD = m.G1
	if eD == 0 {
		goto M
	}
	bo = av
N:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(j == 2) != 0 {
		goto O
	}
	bp = G
P:
	eH = m.G1
	if eH == 0 {
		goto Q
	}
R:
	L = bp
	bq = bo
S:
	eI = m.G1
	if eI == 0 {
		goto T
	}
	z = bi
	A = bj
	l = bk
	n = bl
U:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(j == 3) != 0 {
		goto V
	}
	H = bq
W:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 4) != 0 {
		goto X
	}
Y:
	eO = m.G1
	if eO == 0 {
		goto Z
	}
	br = E
	bs = L
	ax = F
aa:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 5) != 0 {
		goto ab
	}
ac:
	fA = m.G1
	if fA == 0 {
		goto ad
	}
	aG = br
	aH = bs
ae:
	fC = m.G1
	if aG != 0 {
		goto af
	}
	cF = 1
ag:
	if cF != 0 {
		goto ah
	}
	aI = aH
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	aJ = aG
	ac = aI
	aK = k
	aL = H
	ad = ax
	aM = z
	aN = A
ak:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 7) != 0 {
		goto al
	}
	bG = aJ
am:
	fQ = m.G1
	if fQ == 0 {
		aW = bG
		aX = ac
		db = aK
		dc = ad
		goto an
	}
	cK = bG
	ae = ac
	cL = aK
	cM = aL
	aO = ad
	cN = aM
	cO = aN
	cP = l
	cQ = n
ao:
	fR = m.G1
	if fR == 0 {
		goto ap
	}
	aP = cK
	bH = cL
aq:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(j == 8) != 0 {
		goto ar
	}
	da = aP
as:
	aW = da
	aX = ae
	db = bH
	dc = aO
an:
	gF = m.G1
	if gF == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	do = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	du = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = dl
	R = dw
	c = dm
	a0 = dn
	bO = do
	bP = dp
	ah = dq
	ai = dr
	S = ds
	T = dt
	U = du
	V = dv
	goto s
a:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = x
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 48
	m.StepsLeft = b
	return 0
t:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	j = dD
	goto u
v:
	bQ = m.G0
	bR = bQ - 288
	m.G0 = bR
	a1 = bQ
	d = bR
	goto w
x:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto au
	}
	f = c
	bT = W
	bU = W
	a2 = W
	a3 = W
av:
	dQ = m.G1
	if dQ == 2 {
		goto aw
	}
	aj = W
ax:
	dX = m.G1
	if dX == 0 {
		goto ay
	}
	ak = bT
	al = bU
az:
	dY = m.G1
	if al != 0 {
		goto aA
	}
	bW = 1
aB:
	if bW == 0 {
		D = ak
		goto b
	}
	dZ = m.G1
	bX = 0
	if base.B2i32(dZ == bX)|base.B2i32(aj == bX) != 0 {
		goto aC
	}
aD:
	d1 = m.G1
	if d1 == 0 {
		goto aE
	}
	am = ak
	a4 = al
	an = a2
	ao = a3
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ap = am
	aq = a4
aH:
	d4 = m.G1
	if aq != 0 {
		goto aI
	}
	b0 = 1
aJ:
	if b0 != 0 {
		goto aK
	}
	a5 = ap
aL:
	d8 = m.G1
	if d8 == 0 {
		goto aM
	}
	b4 = a5
	b5 = aq
aN:
	a6 = b4
	a7 = b5
aO:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(aj == 2) != 0 {
		goto aP
	}
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	b6 = a6
aS:
	D = b6
b:
	ef = m.G1
	b7 = 3145728
	if base.B2i32(ef == 0)&base.B2i32(D&b7 == b7) != 0 {
		goto aT
	}
h:
	ep = m.G1
	if ep == 1 {
		o = R
		p = a0
		q = a1
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = 0
		goto a
	}
	goto y
au:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = dL
	bT = dP
	bU = dM
	a2 = dO
	a3 = dN
	goto av
d:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bc
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = f
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = ba
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	goto h
aw:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aj = dW
	goto ax
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = bV
	al = base.B2i32(bV&1074288640 == 0)
	goto az
aA:
	bW = dY
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5805(m, f)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a8 = ak
		a9 = al
		ba = a2
		bb = a3
		bc = 0
		goto d
	}
	goto aD
aE:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		D = y
		goto b
	}
	if f == 0 {
		D = y
		goto b
	}
	if f&3 != 0 {
		D = y
		goto b
	}
	if y&1073745920 == 0 {
		D = y
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	am = y
	a4 = 1
	an = base.B2i32(uint32(y&532676608) < 12582912)
	ao = d2
	goto aF
aG:
	if an != 0 {
		a6 = am
		a7 = a4
		goto aO
	}
	bY = 127
	bZ = int32(uint32(am)>>22) & bY
	ap = bZ
	aq = base.B2i32(bZ != bY)
	goto aH
aI:
	b0 = d4
	goto aJ
aK:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aj == 1) != 0 {
		goto aU
	}
	b2 = ap
aV:
	a5 = b2
	goto aL
aU:
	m.StepsLeft = b - 1
	d6 = Fn1843(m, f)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	d7 = m.G1
	if d7 == b1 {
		a8 = ap
		a9 = aq
		ba = an
		bb = ao
		bc = b1
		goto d
	}
	b2 = d6
	goto aV
aM:
	m.StepsLeft = b - 1
	d9 = Fn1850(m, a5)
	a = m.M
	b = m.StepsLeft
	b3 = d9 + 12
	ea = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = b3
	b5 = ea
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn5795(m, f, ao, 0, a7)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		a8 = a6
		a9 = a7
		ba = an
		bb = ao
		bc = 2
		goto d
	}
	goto aQ
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	b6 = ee
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(f))) = D & -3145729
	goto h
z:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = 127
	b9 = int32(uint32(er)>>22) & b8
	ar = b9
	as = base.B2i32(b9 != b8)
	goto A
B:
	ca = es
	goto C
D:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(j == 1) != 0 {
		goto aW
	}
	cc = ar
aX:
	at = cc
	goto E
aW:
	m.StepsLeft = b - 1
	eu = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	cb = 1
	ev = m.G1
	if ev == cb {
		o = R
		p = ar
		q = as
		r = ah
		s = ai
		t = S
		u = T
		v = U
		w = V
		x = cb
		goto a
	}
	cc = eu
	goto aX
F:
	cd = 0
	if at < cd {
		bd = cd
		goto i
	}
	ce = at & 16777215
	ex = *(*int32)(unsafe.Add(a, _consts[22]))
	if ex <= ce {
		bd = 0
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[23])))
	bd = ey
i:
	be = c + 16
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ez&32 != 0 {
		goto aY
	}
	cf = be
aZ:
	bf = cf
	k = be
	au = base.B2i32(K <= 0)
	bg = bd
	goto G
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(be)))
	cf = eA
	goto aZ
H:
	if au != 0 {
		cK = R
		ae = bf
		cL = k
		cM = au
		aO = bg
		cN = S
		cO = T
		cP = U
		cQ = V
		goto ao
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bh
	cg = bh
	goto I
K:
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bm
	G = bm
	av = base.B2i32(bm == 0)
	goto L
M:
	if av != 0 {
		bn = av
		goto j
	}
	cj = G & 3
	if cj != 0 {
		bn = cj
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = base.B2i32(ck&31 == 5)
	if ck&31 == 5 {
		L = G
		bq = cl
		goto S
	}
	bn = cl
j:
	bo = bn
	goto N
O:
	m.StepsLeft = b - 1
	eF = Fn4368(m, G, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = E
		p = G
		q = k
		r = bo
		s = F
		t = bi
		u = bj
		v = bk
		w = bl
		x = 2
		goto a
	}
	bp = eF
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bp
	goto R
T:
	z = d + 12
	A = d + 8
	l = base.B2i32(F == 0)
	n = d + 16
	goto U
V:
	m.StepsLeft = b - 1
	eK = Fn1877(m, c, L)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		o = E
		p = L
		q = k
		r = bq
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	H = eK
	goto W
X:
	m.StepsLeft = b - 1
	Fn6118(m, L, n, l, z, A, H)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		o = E
		p = L
		q = k
		r = H
		s = F
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto Y
Z:
	cm = E + 4
	aw = F + 1
	cn = base.B2i32(aw != K)
	if aw != K {
		E = cm
		ch = cn
		ci = H
		F = aw
		bi = z
		bj = A
		bk = l
		bl = n
		goto J
	}
	br = cm
	bs = cn
	ax = aw
	goto aa
ab:
	Z = 0
	eQ = m.G1
	if eQ == 2 {
		goto a0
	}
	g = c
	co = Z
	cp = Z
	bt = Z
	bu = Z
a1:
	e0 = m.G1
	if e0 == 2 {
		goto a2
	}
	ay = Z
a3:
	e7 = m.G1
	if e7 == 0 {
		goto a4
	}
	az = co
	aA = cp
a5:
	e8 = m.G1
	if aA != 0 {
		goto a6
	}
	cr = 1
a7:
	if cr == 0 {
		I = az
		goto c
	}
	e9 = m.G1
	cs = 0
	if base.B2i32(e9 == cs)|base.B2i32(ay == cs) != 0 {
		goto a8
	}
a9:
	fb = m.G1
	if fb == 0 {
		goto ba
	}
	aB = az
	bv = aA
	aC = bt
	aD = bu
bb:
	fd = m.G1
	if fd == 0 {
		goto bc
	}
	aE = aB
	aF = bv
bd:
	fe = m.G1
	if aF != 0 {
		goto be
	}
	cv = 1
bf:
	if cv != 0 {
		goto bg
	}
	bw = aE
bh:
	fi = m.G1
	if fi == 0 {
		goto bi
	}
	cz = bw
	cA = aF
bj:
	bx = cz
	by = cA
bk:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(ay == 2) != 0 {
		goto bl
	}
bm:
	fn = m.G1
	if fn == 0 {
		goto bn
	}
	cB = bx
bo:
	I = cB
c:
	fp = m.G1
	cC = 3145728
	if base.B2i32(fp == 0)&base.B2i32(I&cC == cC) != 0 {
		goto bp
	}
k:
	fz = m.G1
	if fz == 1 {
		o = br
		p = bs
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto ac
a0:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 20
	eU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g = eV
	co = eZ
	cp = eW
	bt = eY
	bu = eX
	goto a1
e:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bD
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bB
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto k
a2:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ay = e6
	goto a3
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	az = cq
	aA = base.B2i32(cq&1074288640 == 0)
	goto a5
a6:
	cr = e8
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5805(m, g)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bz = az
		bA = aA
		bB = bt
		bC = bu
		bD = 0
		goto e
	}
	goto a9
ba:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		I = B
		goto c
	}
	if g == 0 {
		I = B
		goto c
	}
	if g&3 != 0 {
		I = B
		goto c
	}
	if B&1073745920 == 0 {
		I = B
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aB = B
	bv = 1
	aC = base.B2i32(uint32(B&532676608) < 12582912)
	aD = fc
	goto bb
bc:
	if aC != 0 {
		bx = aB
		by = bv
		goto bk
	}
	ct = 127
	cu = int32(uint32(aB)>>22) & ct
	aE = cu
	aF = base.B2i32(cu != ct)
	goto bd
be:
	cv = fe
	goto bf
bg:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(ay == 1) != 0 {
		goto bq
	}
	cx = aE
br:
	bw = cx
	goto bh
bq:
	m.StepsLeft = b - 1
	fg = Fn1843(m, g)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fh = m.G1
	if fh == cw {
		bz = aE
		bA = aF
		bB = aC
		bC = aD
		bD = cw
		goto e
	}
	cx = fg
	goto br
bi:
	m.StepsLeft = b - 1
	fj = Fn1850(m, bw)
	a = m.M
	b = m.StepsLeft
	cy = fj + 12
	fk = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = cy
	cA = fk
	goto bj
bl:
	m.StepsLeft = b - 1
	Fn5795(m, g, aD, 0, by)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		bz = bx
		bA = by
		bB = aC
		bC = aD
		bD = 2
		goto e
	}
	goto bm
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	cB = fo
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(g))) = I & -3145729
	goto k
ad:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 127
	cE = int32(uint32(fB)>>22) & cD
	aG = base.B2i32(cE != cD)
	aH = cE
	goto ae
af:
	cF = fC
	goto ag
ah:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(j == 6) != 0 {
		goto bs
	}
	cG = aH
bt:
	aI = cG
	goto ai
bs:
	m.StepsLeft = b - 1
	fE = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		o = aG
		p = aH
		q = k
		r = H
		s = ax
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cG = fE
	goto bt
aj:
	cH = 0
	if aI < cH {
		bE = cH
		goto l
	}
	cI = aI & 16777215
	fH = *(*int32)(unsafe.Add(a, _consts[22]))
	if fH <= cI {
		bE = 0
		goto l
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[23])))
	bE = fI
l:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fJ&32 != 0 {
		goto bu
	}
	bF = k
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = fM
	ac = bF
	aK = cJ
	aL = fL
	ad = bE
	aM = bF + cJ
	aN = d + 16
	goto ak
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(k)))
	bF = fK
	goto bv
al:
	m.StepsLeft = b - 1
	fO = Fn6119(m, ac, aM, ad, aN, aL, aJ)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = aJ
		p = ac
		q = aK
		r = aL
		s = ad
		t = aM
		u = aN
		v = l
		w = n
		x = 7
		goto a
	}
	bG = fO
	goto am
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = cR + ae
	bH = cR
	goto aq
ar:
	aQ = 0
	fT = m.G1
	if fT == 2 {
		goto bw
	}
	aR = c
	J = ae
	C = aP
	bI = aO
	cS = aQ
	cT = aQ
bx:
	f4 = m.G1
	if f4 == 2 {
		goto by
	}
	bJ = aQ
bz:
	gb = m.G1
	if gb == 0 {
		goto bA
	}
	O = cS
	cW = aQ
	af = cT
bB:
	gd = m.G1
	if gd == 0 {
		goto bC
	}
bD:
	ge = m.G1
	cX = 0
	if base.B2i32(ge == cX)|base.B2i32(bJ == cX) != 0 {
		goto bE
	}
	bK = aR
bF:
	gh = m.G1
	if gh == 0 {
		goto bG
	}
	cY = O
bH:
	cZ = bK
	P = cY
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = m.G1
	if gi != 0 {
		goto bJ
	}
	aS = af + 12
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(bJ == 1) != 0 {
		goto bL
	}
	aT = aS
bM:
	gm = m.G1
	if gm == 0 {
		goto bN
	}
	bL = P
bO:
	gq = m.G1
	if gq == 0 {
		ag = bL
		goto f
	}
	c1 = bL
bP:
	gr = m.G1
	if gr == 0 {
		goto bQ
	}
	c4 = c1
bR:
	ag = c4
f:
	gt = m.G1
	if gt != 0 {
		goto bS
	}
	c5 = ag - J
bT:
	bM = c5
m:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gE = m.G1
	if gE == 1 {
		o = aP
		p = ae
		q = bH
		r = cM
		s = aO
		t = cN
		u = cO
		v = cP
		w = cQ
		x = 8
		goto a
	}
	da = c9
	goto as
bw:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 24
	fX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aR = fY
	J = fZ
	C = f0
	bI = f1
	cS = f2
	cT = f3
	goto bx
o:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c8
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c6
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = af
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 24
	c9 = 0
	goto n
by:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	bJ = ga
	goto bz
bA:
	gc = m.G0
	cU = gc - 16
	m.G0 = cU
	cV = 0
	O = cV
	cW = base.B2i32(J == cV)
	af = cU
	goto bB
bC:
	if cW != 0 {
		bM = O
		goto m
	}
	if uint32(C) <= uint32(J) {
		bM = O
		goto m
	}
	goto bD
bE:
	m.StepsLeft = b - 1
	gf = Fn5876(m, aR)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		c6 = aR
		c7 = O
		c8 = 0
		goto o
	}
	bK = gf
	goto bF
bG:
	if bK != 0 {
		c1 = O
		goto bP
	}
	cY = J
	goto bH
bJ:
	aS = cZ
	goto bK
bL:
	m.StepsLeft = b - 1
	gk = Fn1886(m, P, C, aS, bI)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gl = m.G1
	if gl == c0 {
		c6 = aS
		c7 = P
		c8 = c0
		goto o
	}
	aT = gk
	goto bM
bN:
	if uint32(aT-9) < 5 {
		goto p
	}
	if aT == 0 {
		goto p
	}
	if aT != 32 {
		ag = P
		goto f
	}
p:
	gn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = P + gn
	gp = base.B2i32(uint32(aU) < uint32(C))
	if uint32(aU) < uint32(C) {
		cZ = gp
		P = aU
		goto bI
	}
	bL = aU
	goto bO
bQ:
	aV = J
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if c2 != 0 {
		goto bW
	}
bX:
	c3 = aV + 1
	if c3 != C {
		aV = c3
		goto bV
	}
	c4 = C
	goto bR
bW:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[94]))))
	if gs == 0 {
		ag = aV
		goto f
	}
	goto bX
bS:
	c5 = ag
	goto bT
bU:
	m.G0 = af + 16
	c9 = bM
	goto n
at:
	if aW <= 0 {
		goto bY
	}
	aY = db - aW
	if aY != 0 {
		goto bZ
	}
b0:
	dd = 12
	*(*int32)(unsafe.Add(a, uint32(c+dd))) = aY
	bN = *(*int32)(unsafe.Add(a, uint32(dc+dd)))
	de = aX + aY
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(gG)
	if bN < 2 {
		goto q
	}
	if bN == 0 {
		goto q
	}
	base.MemoryFill(m, de, int32(0), bN)
q:
	if K <= 0 {
		aZ = c
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if df&3145728 == 1048576 {
		aZ = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = df & -3145729
	aZ = c
g:
	m.G0 = d + 288
	m.StepsLeft = b
	return aZ
bY:
	aZ = 2
	goto g
bZ:
	base.MemoryCopy(m, aX, aW+aX, aY)
	goto b0
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cF, cG, cH, cI, cJ, e, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, I, K, c, aJ, bt, Z, bu, aa, L, N, O, P, cW int32
	var cX, cY, cZ, c0, c1, c2, j, c3, bv, bw, d, aK, c4, bx, Q, c5 int32
	var c6, c7, c8, c9, R, da, db, dc, dd, de, f, by, bz, aL, aM, df int32
	var dg, dh, di, dj, dk, dl, ab, dm, bA, ac, ad, dn, bB, do, bC, dp int32
	var dq, y, dr, ae, aN, af, ag, ds, bD, bE, ah, ai, dt, bF, du, dv int32
	var bG, dw, bH, aO, dx, dy, bI, dz, bJ, bK, aP, aQ, dA, dB, dC, dD int32
	var bL, C, dE, bM, aR, aS, aT, aU, aV, dF, dG, dH, dI, dJ, dK, S int32
	var dL, dM, dN, dO, dP, dQ, bN, bO, aj, ak, dR, bP, dS, dT, bQ, dU int32
	var bR, al, dV, bS, bT, dW, dX, aW, aX, dY, dZ, bU, aY, am, k, aZ int32
	var d0, a0, bV, D, bW, bX, E, a1, a2, a3, a4, d1, a5, F, an, d2 int32
	var bY, bZ, b0, a6, a7, d3, d4, d5, a8, d6, J, a9, d7, z, A, l int32
	var n, d8, d9, ea, G, eb, ec, ed, b1, ao, b2, ba, bb, ap, ee, T int32
	var ef, eg, eh, ei, ej, U, ek, el, em, en, eo, g, b3, b4, bc, bd int32
	var ep, eq, er, es, et, eu, ev, aq, ew, b5, ar, as, ex, b6, ey, b7 int32
	var ez, eA, B, eB, at, be, au, av, eC, b8, b9, aw, ax, eD, ca, eE int32
	var eF, cb, eG, cc, bf, eH, eI, cd, eJ, ce, cf, bg, bh, eK, eL, eM int32
	var eN, cg, H, eO, ch, bi, bj, bk, bl, bm, eP, eQ, eR, eS, eT, eU int32
	var V, eV, eW, eX, eY, eZ, e0, ci, cj, ay, az, e1, ck, e2, e3, e4 int32
	var cl, aA, e5, cm, cn, e6, e7, bn, e8, e9, bo, co, fa, fb, aB, W int32
	var aC, aD, X, aE, aF, fc, fd, fe, bp, ff, cp, Y, cq, cr, aG, cs int32
	var ct, cu, cv, fg, cw, aH, bq, fh, fi, fj, cx, br, cy, cz, cA, fk int32
	var cB, cC, bs, cD, fl, cE, aI, o, p, q, r, s, t, u, v, w int32
	var x, fm, fn, fo, fp, fq, fr, h, fs, ft, fu int32
	i = 0
	cF = m.G1
	if cF == 2 {
		goto m
	}
	I = l0
	K = l1
	c = l2
	aJ = i
	bt = i
	Z = i
	bu = i
	aa = i
	L = i
	N = i
	O = i
	P = i
n:
	cW = m.G1
	if cW == 2 {
		goto o
	}
	j = i
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	d = bt
	aK = bu
r:
	c4 = m.G1
	bx = 0
	if base.B2i32(c4 == bx)|base.B2i32(j == bx) != 0 {
		goto s
	}
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	aj = aJ
	ak = aK
v:
	dR = m.G1
	if ak != 0 {
		goto w
	}
	bP = 1
x:
	if bP != 0 {
		goto y
	}
	al = aj
z:
	dV = m.G1
	if dV == 0 {
		goto A
	}
	aY = al
	am = Z
	k = ak
	aZ = aa
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	bV = aZ
D:
	D = K
	bW = aY
	bX = am
	E = bV
	a1 = L
	a2 = N
	a3 = O
	a4 = P
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	F = bW
	an = bX
G:
	d2 = m.G1
	if d2 == 0 {
		goto H
	}
	a7 = an
I:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
	a8 = F
K:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
M:
	J = a8
	a9 = a7
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	z = a1
	A = a2
	l = a3
	n = a4
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(j == 3) != 0 {
		goto Q
	}
	G = a9
R:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
T:
	ed = m.G1
	if ed == 0 {
		goto U
	}
	ba = D
	bb = J
	ap = E
V:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
X:
	eZ = m.G1
	if eZ == 0 {
		goto Y
	}
	ay = ba
	az = bb
Z:
	e1 = m.G1
	if ay != 0 {
		goto aa
	}
	ck = 1
ab:
	if ck != 0 {
		goto ac
	}
	aA = az
ad:
	e5 = m.G1
	if e5 == 0 {
		goto ae
	}
	aB = ay
	W = aA
	aC = G
	aD = k
	X = ap
	aE = z
	aF = A
af:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
	bp = aB
ah:
	ff = m.G1
	if ff == 0 {
		br = bp
		cy = W
		cz = aD
		cA = X
		goto ai
	}
	cp = bp
	Y = W
	cq = aC
	cr = aD
	aG = X
	cs = aE
	ct = aF
	cu = l
	cv = n
aj:
	fg = m.G1
	if fg == 0 {
		goto ak
	}
	aH = cp
	bq = cr
al:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
	cx = aH
an:
	br = cx
	cy = Y
	cz = bq
	cA = aG
ai:
	fk = m.G1
	if fk == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 48
	cJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = cK
	K = cV
	c = cL
	aJ = cM
	bt = cN
	Z = cP
	bu = cO
	aa = cQ
	L = cR
	N = cS
	O = cT
	P = cU
	goto n
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = x
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = w
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 48
	m.StepsLeft = b
	return 0
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	j = c2
	goto p
q:
	bv = m.G0
	bw = bv - 288
	m.G0 = bw
	d = bw
	aK = bv
	goto r
s:
	Q = 0
	c5 = m.G1
	if c5 == 2 {
		goto ap
	}
	f = c
	by = Q
	bz = Q
	aL = Q
	aM = Q
aq:
	df = m.G1
	if df == 2 {
		goto ar
	}
	ab = Q
as:
	dm = m.G1
	if dm == 0 {
		goto at
	}
	ac = by
	ad = bz
au:
	dn = m.G1
	if ad != 0 {
		goto av
	}
	bB = 1
aw:
	if bB == 0 {
		C = ac
		goto b
	}
	do = m.G1
	bC = 0
	if base.B2i32(do == bC)|base.B2i32(ab == bC) != 0 {
		goto ax
	}
ay:
	dq = m.G1
	if dq == 0 {
		goto az
	}
	ae = ac
	aN = ad
	af = aL
	ag = aM
aA:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	ah = ae
	ai = aN
aC:
	dt = m.G1
	if ai != 0 {
		goto aD
	}
	bF = 1
aE:
	if bF != 0 {
		goto aF
	}
	aO = ah
aG:
	dx = m.G1
	if dx == 0 {
		goto aH
	}
	bJ = aO
	bK = ai
aI:
	aP = bJ
	aQ = bK
aJ:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ab == 2) != 0 {
		goto aK
	}
aL:
	dC = m.G1
	if dC == 0 {
		goto aM
	}
	bL = aP
aN:
	C = bL
b:
	dE = m.G1
	bM = 3145728
	if base.B2i32(dE == 0)&base.B2i32(C&bM == bM) != 0 {
		goto aO
	}
g:
	dO = m.G1
	if dO == 1 {
		o = K
		p = aJ
		q = Z
		r = aK
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = 0
		goto a
	}
	goto t
ap:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 20
	c9 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	db = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(R)+16))
	de = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = da
	by = de
	bz = db
	aL = dd
	aM = dc
	goto aq
d:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aV
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aT
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	goto g
ar:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ab = dl
	goto as
at:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = bA
	ad = base.B2i32(bA&1074288640 == 0)
	goto au
av:
	bB = dn
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5805(m, f)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		aR = ac
		aS = ad
		aT = aL
		aU = aM
		aV = 0
		goto d
	}
	goto ay
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&8192 == 0 {
		C = y
		goto b
	}
	if f == 0 {
		C = y
		goto b
	}
	if f&3 != 0 {
		C = y
		goto b
	}
	if y&1073745920 == 0 {
		C = y
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ae = y
	aN = 1
	af = base.B2i32(uint32(y&532676608) < 12582912)
	ag = dr
	goto aA
aB:
	if af != 0 {
		aP = ae
		aQ = aN
		goto aJ
	}
	bD = 127
	bE = int32(uint32(ae)>>22) & bD
	ah = bE
	ai = base.B2i32(bE != bD)
	goto aC
aD:
	bF = dt
	goto aE
aF:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ab == 1) != 0 {
		goto aP
	}
	bH = ah
aQ:
	aO = bH
	goto aG
aP:
	m.StepsLeft = b - 1
	dv = Fn1843(m, f)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dw = m.G1
	if dw == bG {
		aR = ah
		aS = ai
		aT = af
		aU = ag
		aV = bG
		goto d
	}
	bH = dv
	goto aQ
aH:
	m.StepsLeft = b - 1
	dy = Fn1850(m, aO)
	a = m.M
	b = m.StepsLeft
	bI = dy + 12
	dz = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = dz
	goto aI
aK:
	m.StepsLeft = b - 1
	Fn5795(m, f, ag, 0, aQ)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aR = aP
		aS = aQ
		aT = af
		aU = ag
		aV = 2
		goto d
	}
	goto aL
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = dD
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(f))) = C & -3145729
	goto g
u:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = 127
	bO = int32(uint32(dQ)>>22) & bN
	aj = bO
	ak = base.B2i32(bO != bN)
	goto v
w:
	bP = dR
	goto x
y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(j == 1) != 0 {
		goto aR
	}
	bR = aj
aS:
	al = bR
	goto z
aR:
	m.StepsLeft = b - 1
	dT = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dU = m.G1
	if dU == bQ {
		o = K
		p = aj
		q = Z
		r = ak
		s = aa
		t = L
		u = N
		v = O
		w = P
		x = bQ
		goto a
	}
	bR = dT
	goto aS
A:
	bS = 0
	if al < bS {
		aW = bS
		goto h
	}
	bT = al & 16777215
	dW = *(*int32)(unsafe.Add(a, _consts[22]))
	if dW <= bT {
		aW = 0
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bT<<4)+uint32(_consts[23])))
	aW = dX
h:
	aX = c + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dY&32 != 0 {
		goto aT
	}
	bU = aX
aU:
	aY = bU
	am = base.B2i32(I <= 0)
	k = aX
	aZ = aW
	goto B
aT:
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	bU = dZ
	goto aU
C:
	if am != 0 {
		cp = K
		Y = aY
		cq = am
		cr = k
		aG = aZ
		cs = L
		ct = N
		cu = O
		cv = P
		goto aj
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	bV = a0
	goto D
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a5
	F = a5
	an = base.B2i32(a5 == 0)
	goto G
H:
	if an != 0 {
		a6 = an
		goto i
	}
	bY = F & 3
	if bY != 0 {
		a6 = bY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = base.B2i32(bZ&31 == 5)
	if bZ&31 == 5 {
		J = F
		a9 = b0
		goto N
	}
	a6 = b0
i:
	a7 = a6
	goto I
J:
	m.StepsLeft = b - 1
	d4 = Fn4368(m, F, 5, 16845228, 3377)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = D
		p = F
		q = a7
		r = k
		s = E
		t = a1
		u = a2
		v = a3
		w = a4
		x = 2
		goto a
	}
	a8 = d4
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = a8
	goto M
O:
	z = d + 12
	A = d + 8
	l = base.B2i32(E == 0)
	n = d + 16
	goto P
Q:
	m.StepsLeft = b - 1
	d9 = Fn1877(m, c, J)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		o = D
		p = J
		q = a9
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 3
		goto a
	}
	G = d9
	goto R
S:
	m.StepsLeft = b - 1
	Fn6118(m, J, n, l, z, A, G)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = D
		p = J
		q = G
		r = k
		s = E
		t = z
		u = A
		v = l
		w = n
		x = 4
		goto a
	}
	goto T
U:
	b1 = D + 4
	ao = E + 1
	b2 = base.B2i32(ao != I)
	if ao != I {
		D = b1
		bW = b2
		bX = G
		E = ao
		a1 = z
		a2 = A
		a3 = l
		a4 = n
		goto E
	}
	ba = b1
	bb = b2
	ap = ao
	goto V
W:
	T = 0
	ef = m.G1
	if ef == 2 {
		goto aV
	}
	g = c
	b3 = T
	b4 = T
	bc = T
	bd = T
aW:
	ep = m.G1
	if ep == 2 {
		goto aX
	}
	aq = T
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
	ar = b3
	as = b4
a0:
	ex = m.G1
	if as != 0 {
		goto a1
	}
	b6 = 1
a2:
	if b6 == 0 {
		H = ar
		goto c
	}
	ey = m.G1
	b7 = 0
	if base.B2i32(ey == b7)|base.B2i32(aq == b7) != 0 {
		goto a3
	}
a4:
	eA = m.G1
	if eA == 0 {
		goto a5
	}
	at = ar
	be = as
	au = bc
	av = bd
a6:
	eC = m.G1
	if eC == 0 {
		goto a7
	}
	aw = at
	ax = be
a8:
	eD = m.G1
	if ax != 0 {
		goto a9
	}
	ca = 1
ba:
	if ca != 0 {
		goto bb
	}
	bf = aw
bc:
	eH = m.G1
	if eH == 0 {
		goto bd
	}
	ce = bf
	cf = ax
be:
	bg = ce
	bh = cf
bf:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aq == 2) != 0 {
		goto bg
	}
bh:
	eM = m.G1
	if eM == 0 {
		goto bi
	}
	cg = bg
bj:
	H = cg
c:
	eO = m.G1
	ch = 3145728
	if base.B2i32(eO == 0)&base.B2i32(H&ch == ch) != 0 {
		goto bk
	}
j:
	eY = m.G1
	if eY == 1 {
		o = ba
		p = bb
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 5
		goto a
	}
	goto X
aV:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	el = *(*int32)(unsafe.Add(a, uint32(U)+8))
	em = *(*int32)(unsafe.Add(a, uint32(U)+12))
	en = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = ek
	b3 = eo
	b4 = el
	bc = en
	bd = em
	goto aW
e:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bm
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bk
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	goto j
aX:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	aq = ev
	goto aY
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = b5
	as = base.B2i32(b5&1074288640 == 0)
	goto a0
a1:
	b6 = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5805(m, g)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bi = ar
		bj = as
		bk = bc
		bl = bd
		bm = 0
		goto e
	}
	goto a4
a5:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&8192 == 0 {
		H = B
		goto c
	}
	if g == 0 {
		H = B
		goto c
	}
	if g&3 != 0 {
		H = B
		goto c
	}
	if B&1073745920 == 0 {
		H = B
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = B
	be = 1
	au = base.B2i32(uint32(B&532676608) < 12582912)
	av = eB
	goto a6
a7:
	if au != 0 {
		bg = at
		bh = be
		goto bf
	}
	b8 = 127
	b9 = int32(uint32(at)>>22) & b8
	aw = b9
	ax = base.B2i32(b9 != b8)
	goto a8
a9:
	ca = eD
	goto ba
bb:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(aq == 1) != 0 {
		goto bl
	}
	cc = aw
bm:
	bf = cc
	goto bc
bl:
	m.StepsLeft = b - 1
	eF = Fn1843(m, g)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eG = m.G1
	if eG == cb {
		bi = aw
		bj = ax
		bk = au
		bl = av
		bm = cb
		goto e
	}
	cc = eF
	goto bm
bd:
	m.StepsLeft = b - 1
	eI = Fn1850(m, bf)
	a = m.M
	b = m.StepsLeft
	cd = eI + 12
	eJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = eJ
	goto be
bg:
	m.StepsLeft = b - 1
	Fn5795(m, g, av, 0, bh)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		bi = bg
		bj = bh
		bk = au
		bl = av
		bm = 2
		goto e
	}
	goto bh
bi:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	cg = eN
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g))) = H & -3145729
	goto j
Y:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 127
	cj = int32(uint32(e0)>>22) & ci
	ay = base.B2i32(cj != ci)
	az = cj
	goto Z
aa:
	ck = e1
	goto ab
ac:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(j == 6) != 0 {
		goto bn
	}
	cl = az
bo:
	aA = cl
	goto ad
bn:
	m.StepsLeft = b - 1
	e3 = Fn1843(m, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		o = ay
		p = az
		q = G
		r = k
		s = ap
		t = z
		u = A
		v = l
		w = n
		x = 6
		goto a
	}
	cl = e3
	goto bo
ae:
	cm = 0
	if aA < cm {
		bn = cm
		goto k
	}
	cn = aA & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e6 <= cn {
		bn = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[23])))
	bn = e7
k:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if e8&32 != 0 {
		goto bp
	}
	bo = k
bq:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = fb
	W = bo
	aC = fa
	aD = co
	X = bn
	aE = bo + co
	aF = d + 16
	goto af
bp:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = e9
	goto bq
ag:
	m.StepsLeft = b - 1
	fd = Fn6120(m, c, W, aE, X, aF, aC, aB)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = aB
		p = W
		q = aC
		r = aD
		s = X
		t = aE
		u = aF
		v = l
		w = n
		x = 7
		goto a
	}
	bp = fd
	goto ah
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aH = cw + Y
	bq = cw
	goto al
am:
	m.StepsLeft = b - 1
	fi = Fn6122(m, c, Y, aH, aG)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		o = aH
		p = Y
		q = cq
		r = bq
		s = aG
		t = cs
		u = ct
		v = cu
		w = cv
		x = 8
		goto a
	}
	cx = fi
	goto an
ao:
	if br <= 0 {
		goto br
	}
	cB = 12
	cC = cz - br
	*(*int32)(unsafe.Add(a, uint32(c+cB))) = cC
	bs = *(*int32)(unsafe.Add(a, uint32(cA+cB)))
	cD = cy + cC
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(fl)
	if bs < 2 {
		goto l
	}
	if bs == 0 {
		goto l
	}
	base.MemoryFill(m, cD, int32(0), bs)
l:
	if I <= 0 {
		aI = c
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE&3145728 == 1048576 {
		aI = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE & -3145729
	aI = c
f:
	m.G0 = d + 288
	m.StepsLeft = b
	return aI
br:
	aI = 2
	goto f
}
func Fn6395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, bL, bM, bN, bO, bP, d, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var i, g, n, o, e, aM, aN, aO, aP, bZ, b0, b1, b2, b3, b4, b5 int32
	var p, b6, b7, O, aQ, aR, aS, aT, aU, aV, aW, b8, aX, b, ai, h int32
	var t, b9, ca, cb, aj, aY, cc, cd, ak, ce, aZ, al, cf, a0, a1, cg int32
	var ch, u, ci, cj, ck, cl, cm, P, Q, cn, R, co, cp, cq, cr, cs int32
	var S, ct, cu, cv, cw, T, a2, a3, am, cx, cy, cz, cA, cB, cC, cD int32
	var an, cE, cF, a4, cG, U, H, cH, a5, ao, cI, cJ, ap, cK, aq, cL int32
	var cM, ar, cN, as, cO, cP, cQ, a6, a7, a8, cR, cS, cT, cU, cV, cW int32
	var V, cX, cY, cZ, a9, c0, q, r, c1, c2, c3, ba, c4, W, c5, bb int32
	var c6, bc, c7, bd, c8, c9, be, da, db, I, dc, dd, de, df, at, dg int32
	var dh, di, bf, bg, dj, X, s, dk, Y, au, bh, bi, bj, av, Z, bk int32
	var dl, aw, dm, dn, do, dp, dq, v, dr, ds, dt, du, dv, dw, ax, ay int32
	var az, aa, bl, bm, dx, dy, dz, dA, dB, dC, dD, bn, dE, dF, aA, bo int32
	var aB, aC, dG, bp, dH, dI, bq, dJ, dK, dL, dM, dN, dO, dP, w, dQ int32
	var dR, dS, br, dT, bs, aD, dU, x, y, z, A, B, C, dV, dW, dX int32
	var dY, dZ, d0, f, d1, d2, d3 int32
	var aE, d4, d5, d6, k, l, j, aF, aG, ab, bt, J, bu, aH, bv, bw int64
	var bx, by, ac, bz, K, bA, aI, bB, bC, bD, bE, d7, d8, L, ad, d9 int64
	var N, aJ, bF, bG, aK, bH, ea, bI, bJ, bK, ae, aL, af, ag, ah, D int64
	var E, F int64
	_ = cO
	G = 0
	aE = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	i = l0
	g = l1
	n = l2
	o = l3
	e = l4
	aM = G
	aN = G
	aO = G
	aP = G
	k = aE
	l = aE
	j = aE
m:
	bZ = m.G1
	if bZ == 2 {
		goto n
	}
	p = G
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	b = aM
	ai = aN
	h = aO
	t = aP
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	al = ai
s:
	cf = m.G1
	a0 = 0
	if base.B2i32(cf == a0)|base.B2i32(p == a0) != 0 {
		goto t
	}
	u = al
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	Q = h
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
y:
	q = u
	r = Q
b:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	W = i
E:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
G:
	bc = 0
	c7 = m.G1
	if c7 == bc {
		aD = bc
		goto d
	}
	bd = W
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	I = bd
	L = k
	ad = l
J:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	N = j
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	at = g
	ae = L
	aL = ad
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 4) != 0 {
		goto O
	}
	bf = I
P:
	bg = 0
	dj = m.G1
	if dj == bg {
		aD = bg
		goto d
	}
	X = bf
	s = at
	af = ae
	ag = aL
	ah = N
c:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	av = X
	Z = s
	bk = e
R:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(p == 5) != 0 {
		goto S
	}
	bs = Z
T:
	aD = bs
d:
	dU = m.G1
	if dU == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 60
	bP = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = bQ
	g = bY
	n = bR
	o = bS
	e = bT
	aM = bU
	aN = bV
	aO = bW
	aP = bX
	k = d4
	l = d5
	j = d6
	goto m
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = C
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = F
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 60
	m.StepsLeft = c
	return 0
n:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	p = b5
	goto o
p:
	b7 = m.G0
	O = b7 - 12368
	m.G0 = O
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = aQ
	aR = 28
	aS = *(*int32)(unsafe.Add(a, uint32(aQ+aR)))
	*(*int32)(unsafe.Add(a, uint32(O)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS+24)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+aR)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+180)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW&8192 != 0 {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	aX = b8
W:
	b = O
	ai = aX
	h = aT
	t = aU
	goto q
V:
	aX = int32(uint32(aW)>>15) & 127
	goto W
r:
	if ai == 0 {
		goto X
	}
	aY = t + 160
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cd = cc & 127
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cd)
	ak = h + 16
	ce = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce | 2
	aZ = ak
Y:
	al = aZ
	goto s
X:
	ca = *(*int32)(unsafe.Add(a, uint32(h+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aj = ca & (cb ^ -1)
	if aj != 0 {
		aZ = aj
		goto Y
	}
	q = aj
	r = h
	goto b
t:
	a1 = 1
	m.StepsLeft = c - 1
	cg = Fn6286(m, t, a1)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == a1 {
		x = i
		y = g
		z = e
		A = al
		B = h
		D = k
		E = l
		F = j
		C = 0
		goto a
	}
	u = cg
	goto u
v:
	if u == 0 {
		goto Z
	}
aa:
	cl = *(*int32)(unsafe.Add(a, uint32(t+248)))
	if cl != 0 {
		goto ab
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t+244)))
	P = cm
ac:
	if P == 2 {
		q = u
		r = P
		goto b
	}
	Q = P
	goto w
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if cj&(ck^-1)&10 == 0 {
		q = u
		r = h
		goto b
	}
	goto aa
ab:
	P = 2
	goto ac
x:
	R = 0
	co = m.G1
	if co == 2 {
		goto ad
	}
	T = Q
	a2 = R
	a3 = R
	am = R
ae:
	cx = m.G1
	if cx == 2 {
		goto af
	}
	an = R
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	U = a2
	H = a3
ai:
	cH = m.G1
	a5 = 0
	if base.B2i32(cH == a5)|base.B2i32(an == a5) != 0 {
		goto aj
	}
	ap = U
ak:
	cK = m.G1
	if cK != 0 {
		goto al
	}
	aq = base.B2i32(ap != 10)
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	ar = ap
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(an == 1) != 0 {
		goto ap
	}
e:
	cQ = m.G1
	if cQ == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a9 = 1
	c0 = m.G1
	if c0 == a9 {
		x = i
		y = g
		z = e
		A = u
		B = Q
		D = k
		E = l
		F = j
		C = a9
		goto a
	}
	goto y
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = ct
	a2 = cw
	a3 = cu
	am = cv
	goto ae
g:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a8
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a7
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	goto f
af:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto ag
ah:
	cF = m.G0
	a4 = cF - 16
	m.G0 = a4
	cG = *(*int32)(unsafe.Add(a, _consts[96]))
	U = cG
	H = a4
	goto ai
aj:
	ao = 0
	m.StepsLeft = c - 1
	cI = Fn7036(m, T, U, ao, ao)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		a6 = U
		a7 = am
		a8 = ao
		goto g
	}
	ap = cI
	goto ak
al:
	aq = am
	goto am
an:
	if aq != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	cM = *(*int32)(unsafe.Add(a, _consts[97]))
	ar = cM
	goto ao
ap:
	as = 1
	m.StepsLeft = c - 1
	cO = Fn6899(m, T, ar, as, H)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == as {
		a6 = ar
		a7 = aq
		a8 = as
		goto g
	}
	goto e
aq:
	m.G0 = H + 16
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	goto A
B:
	if g != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	if n != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	if o != 0 {
		X = i
		s = g
		af = k
		ag = l
		ah = j
		goto c
	}
	goto C
D:
	if e != 0 {
		bd = i
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ba
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	W = c4
	goto E
F:
	bb = 2
	m.StepsLeft = c - 1
	Fn6357(m, W, bb)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = W
		y = g
		z = e
		A = q
		B = r
		D = k
		E = l
		F = j
		C = bb
		goto a
	}
	goto G
I:
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c9
	ab = 0
	bt = 1000000000
	J = 32
	bu = int64(uint64(aG) >> (uint(J) % 64))
	aH = 4294967295
	bv = aG & aH
	bw = bt * bv
	bx = int64(uint64(bw)>>(uint(J)%64)) + bt*bu
	by = bv*ab + bx&aH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG*ab + ab + ab*bu + int64(uint64(bx)>>(uint(J)%64)) + int64(uint64(by)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw&aH | by<<(uint(J)%64)
	be = b + 16
	ac = 0
	bz = 1000
	K = 32
	bA = int64(uint64(aF) >> (uint(K) % 64))
	aI = 4294967295
	bB = aF & aI
	bC = bz * bB
	bD = int64(uint64(bC)>>(uint(K)%64)) + bz*bA
	bE = bB*ac + bD&aI
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = aF*ac + ac + ac*bA + int64(uint64(bD)>>(uint(K)%64)) + int64(uint64(bE)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(be))) = bC&aI | bE<<(uint(K)%64)
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	db = *(*int32)(unsafe.Add(a, uint32(da+28)))
	I = db
	L = d8
	ad = d7
	goto J
K:
	m.StepsLeft = c - 1
	d9 = Fn6326(m)
	a = m.M
	c = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		x = I
		y = g
		z = e
		A = q
		B = r
		D = L
		E = ad
		F = j
		C = 3
		goto a
	}
	N = d9
	goto L
M:
	aJ = L + ad
	if uint64(aJ) < uint64(L) {
		goto ar
	}
	bF = aJ
as:
	bG = N + bF
	aK = -1
	if uint64(bG) < uint64(N) {
		goto at
	}
	bH = bG
au:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ea != 0 {
		goto av
	}
	bI = bH
aw:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	df = base.B2i32(bJ != 0)
	if bJ != 0 {
		goto ax
	}
	bK = bI
ay:
	at = df
	ae = bK
	aL = aJ
	goto N
ar:
	bF = -1
	goto as
at:
	bH = aK
	goto au
av:
	bI = aK
	goto aw
ax:
	bK = aK
	goto ay
O:
	m.StepsLeft = c - 1
	dh = Fn6359(m, I, ae, 2)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		x = I
		y = at
		z = e
		A = q
		B = r
		D = ae
		E = aL
		F = N
		C = 4
		goto a
	}
	bf = dh
	goto P
Q:
	if s == 0 {
		au = e
		goto h
	}
	Y = b + 60
	if Y == s {
		au = Y
		goto h
	}
	base.MemoryCopy(m, Y, s, int32(4100))
	au = Y
h:
	if n == 0 {
		goto i
	}
	bh = b + 4160
	if n == bh {
		goto i
	}
	base.MemoryCopy(m, bh, n, int32(4100))
i:
	if o == 0 {
		goto j
	}
	bi = b + 8260
	if o == bi {
		goto j
	}
	base.MemoryCopy(m, bi, o, int32(4100))
j:
	bj = b + 40
	av = bj
	Z = bj
	bk = au
	goto R
S:
	aw = 0
	dm = m.G1
	if dm == 2 {
		goto az
	}
	ax = 3675
	ay = av
	az = 3676
	aa = Z
	bl = aw
	bm = aw
aA:
	dx = m.G1
	if dx == 2 {
		goto aB
	}
	bn = aw
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	aB = bl
	aC = bm
aE:
	dG = m.G1
	bp = 0
	if base.B2i32(dG == bp)|base.B2i32(bn == bp) != 0 {
		goto aF
	}
	bq = aa
aG:
	dJ = m.G1
	if dJ == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dT = m.G1
	if dT == 1 {
		x = av
		y = Z
		z = bk
		A = q
		B = r
		D = af
		E = ag
		F = ah
		C = 5
		goto a
	}
	bs = br
	goto T
az:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(v)))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	du = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ax = dr
	ay = ds
	az = dt
	aa = du
	bl = dw
	bm = dv
	goto aA
aI:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aB
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	br = 0
	goto k
aB:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bn = dD
	goto aC
aD:
	dF = m.G0
	aA = dF - 16
	m.G0 = aA
	bo = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bo
	aB = bo
	aC = aA
	goto aE
aF:
	m.StepsLeft = c - 1
	dH = Fn2425(m, aB, ax, ay, az, aa)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto aI
	}
	bq = dH
	goto aG
aH:
	m.G0 = aC + 16
	br = bq
	goto k
U:
	m.G0 = b + 12368
	m.StepsLeft = c
	return aD
}
func Fn6506(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bx, by, bz, bA, bB, w, bC, bD, bE, bF, bG, bH, bI, bJ, d int32
	var at, aU, r, au, A, aV, g, bK, bL, bM, bN, bO, bP, bQ, h, bR int32
	var aW, aX, av, t, bS, aY, F, bT, bU, bV, bW, bX, G, bY, bZ, b0 int32
	var b1, b2, u, H, I, aZ, a0, b3, b4, b5, b6, b7, b8, b9, ac, ca int32
	var cb, a1, B, J, cc, cd, a2, a3, aw, K, L, ce, ad, ax, ay, cf int32
	var a4, cg, ch, a5, ci, a6, cj, ae, ck, N, O, P, cl, a7, cm, cn int32
	var a8, a9, ba, co, cp, cq, az, cr, cs, ct, aA, aB, aC, aD, cu, cv int32
	var cw, cx, cy, cz, Q, cA, cB, cC, bb, cD, c, cE, bc, C, s, cF int32
	var bd, D, be, aE, aF, cG, bf, cH, cI, bg, cJ, bh, bi, aG, E, aH int32
	var cK, cL, bj, af, e, cM, cN, cO, ag, cP, cQ, ah, f, cR, bk, cS int32
	var cT, bl, R, ai, cU, aI, aJ, cV, cW, aK, cX, bm, S, aj, cY, aL int32
	var aM, cZ, c0, aN, c1, bn, T, ak, c2, aO, aP, c3, c4, aQ, c5, bo int32
	var bp, U, x, y, c6, c7, c8, c9, al, da, db, dc, dd, V, de, am int32
	var aR, aS, df, dg, an, ao, ap, aq, ar, as, dh, W, X, Y, Z, aa int32
	var ab, di, dj, dk, bq, br, bs, bt, bu, bv, dl, dm, aT, dn, do, dp int32
	var i, j, k, l, n, o, p, q, dq, dr, ds, dt, du, dv, z, dw int32
	var dx, dy int32
	var dz, dA, dB, bw int64
	v = 0
	bx = m.G1
	if bx == 2 {
		goto m
	}
	d = l0
	at = v
	aU = v
	r = v
	au = v
	A = v
	aV = v
	g = v
n:
	bK = m.G1
	if bK == 2 {
		goto o
	}
	h = v
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	av = aU
	t = aV
r:
	bS = m.G1
	aY = 0
	if base.B2i32(bS == aY)|base.B2i32(h == aY) != 0 {
		goto s
	}
	c = av
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	C = at
	s = au
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	aE = C
	aF = A
x:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	bh = aE
	bi = s
B:
	aG = bh
	E = bi
	aH = aF
h:
	cK = m.G1
	if cK == 0 {
		goto C
	}
	af = aG
	e = aH
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	ag = af
F:
	cP = m.G1
	if cP == 0 {
		goto G
	}
	ah = ag
	f = E
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	R = ah
	ai = r
L:
	cU = m.G1
	if cU == 0 {
		goto M
	}
	aJ = ai
N:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	aK = aJ
i:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	S = R
	aj = aK
R:
	cY = m.G1
	if cY == 0 {
		goto S
	}
	aM = aj
T:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
V:
	aN = aM
j:
	c1 = m.G1
	if c1 == 0 {
		goto W
	}
	T = S
	ak = aN
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	aP = ak
Z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	aQ = aP
k:
	c5 = m.G1
	if c5 == 0 {
		goto ac
	}
	U = T
	x = aQ
	y = g
ad:
	c6 = m.G1
	if c6 == 0 {
		goto ae
	}
af:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 7) != 0 {
		goto ag
	}
b:
	c9 = m.G1
	if c9 == 0 {
		goto ah
	}
	al = U
ai:
	da = m.G1
	if da == 0 {
		goto aj
	}
ak:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 8) != 0 {
		goto al
	}
c:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	aR = al
	aS = c
an:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 9) != 0 {
		goto ao
	}
ap:
	an = aR
	ao = aS
	ap = x
	aq = f
	ar = e
	as = y
d:
	dh = m.G1
	if dh == 0 {
		goto aq
	}
	W = an
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
e:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 10) != 0 {
		goto ar
	}
as:
	dk = m.G1
	if dk == 0 {
		goto at
	}
	bq = W
	br = X
	bs = Y
	bt = Z
	bu = aa
	bv = ab
au:
	dl = m.G1
	if dl == 0 {
		goto av
	}
	aT = d
aw:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 11) != 0 {
		goto ax
	}
ay:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 32
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = bC
	at = bJ
	aU = bD
	r = bE
	au = bF
	A = bG
	aV = bH
	g = bI
	goto n
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = b
	return 0
o:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	h = bQ
	goto p
q:
	aW = m.G0
	aX = aW - 32
	m.G0 = aX
	av = aW
	t = aX
	goto r
s:
	F = 0
	bT = m.G1
	if bT == 2 {
		goto aA
	}
	u = d
	H = F
	I = F
	aZ = F
	a0 = F
aB:
	b3 = m.G1
	if b3 == 2 {
		goto aC
	}
	ac = F
aD:
	ca = m.G1
	if ca == 0 {
		goto aE
	}
	B = aZ
	J = a0
aF:
	cc = m.G1
	if cc == 0 {
		goto aG
	}
	aw = H
	K = I
	L = B
aH:
	ce = m.G1
	if ce == 0 {
		goto aI
	}
	ay = aw
aJ:
	cf = m.G1
	a4 = 0
	if base.B2i32(cf == a4)|base.B2i32(ac == a4) != 0 {
		goto aK
	}
aL:
	ch = m.G1
	if ch == 0 {
		goto aM
	}
	a5 = ay
aN:
	ci = m.G1
	if ci == 0 {
		goto aO
	}
	N = a5
	O = K
	P = L
f:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ac == 1) != 0 {
		goto aP
	}
aQ:
	cn = m.G1
	if cn == 0 {
		goto aR
	}
	a8 = N
	a9 = O
	ba = P
aS:
	co = m.G1
	if co == 0 {
		goto aT
	}
	az = a8
aU:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(ac == 2) != 0 {
		goto aV
	}
aW:
	ct = m.G1
	if ct == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cD = m.G1
	if cD == 1 {
		i = d
		j = at
		k = av
		l = r
		n = au
		o = A
		p = g
		q = 0
		goto a
	}
	c = bb
	goto t
aA:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	u = bY
	H = bZ
	I = b2
	aZ = b0
	a0 = b1
	goto aB
g:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aB
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	bb = 0
	goto l
aC:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ac = b9
	goto aD
aE:
	cb = m.G0
	a1 = cb - 16
	m.G0 = a1
	B = base.B2i32(u == 0)
	J = a1
	goto aF
aG:
	if B != 0 {
		N = H
		O = I
		P = B
		goto f
	}
	if u&3 != 0 {
		N = H
		O = I
		P = B
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if cd&31 != 12 {
		N = H
		O = I
		P = B
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	a3 = a2 & -2
	aw = a3
	K = a2
	L = a3
	goto aH
aI:
	ad = aw
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18006512 {
		a5 = ad
		goto aN
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if ax != 0 {
		ad = ax
		goto aY
	}
	ay = ax
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2295(m, L, 18006512)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aA = ay
		aB = K
		aC = L
		aD = 0
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	a6 = u + 20
	if K&1 == 0 {
		goto aZ
	}
	ae = a6
a0:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if ck&14336 == 6144 {
		a8 = ae
		a9 = K
		ba = L
		goto aS
	}
	m.G0 = J + 16
	bb = ae
	goto l
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = cj
	goto a0
aP:
	m.StepsLeft = b - 1
	Fn2296(m, u, 16858794)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cm = m.G1
	if cm == a7 {
		aA = N
		aB = O
		aC = P
		aD = a7
		goto g
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cp = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cq = Fn4331(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = cq
	az = cp
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2269(m, az, 16957079, J)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aA = az
		aB = a9
		aC = ba
		aD = 2
		goto g
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	C = base.B2i32(bc&14336 != 4096)
	s = bc
	goto v
w:
	if C == 0 {
		goto a1
	}
	if d == 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = A
		ab = g
		goto e
	}
	if d&3 != 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = A
		ab = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		W = C
		X = c
		Y = r
		Z = s
		aa = D
		ab = g
		goto e
	}
	be = base.B2i32(D&16415 != 16389)
	if D&16415 != 16389 {
		aG = be
		E = s
		aH = D
		goto h
	}
	aE = be
	aF = D
	goto x
a1:
	bd = base.B2i32(s&16384 == 0)
	if s&16384 == 0 {
		aG = bd
		E = s
		aH = A
		goto h
	}
	an = bd
	ao = c
	ap = r
	aq = s
	ar = A
	as = g
	goto d
y:
	m.StepsLeft = b - 1
	Fn5838(m, d)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cH = m.G1
	if cH == bf {
		i = d
		j = aE
		k = c
		l = r
		n = s
		o = aF
		p = g
		q = bf
		goto a
	}
	goto z
A:
	bg = c + 28
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = cJ
	goto B
C:
	if E&14336 == 4096 {
		goto a2
	}
	bj = 1
a3:
	dz = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dz
	af = t + 8
	e = bj
	goto D
a2:
	cL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bj = cL
	goto a3
E:
	m.StepsLeft = b - 1
	cN = Fn6496(m, t, af)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = af
		k = c
		l = r
		n = E
		o = e
		p = g
		q = 2
		goto a
	}
	ag = cN
	goto F
G:
	if ag == 0 {
		bq = ag
		br = c
		bs = r
		bt = E
		bu = e
		bv = g
		goto au
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ah = t + 8
	f = cQ
	goto H
I:
	bk = 1
	m.StepsLeft = b - 1
	Fn6593(m, ah, e, bk)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == bk {
		i = d
		j = ah
		k = c
		l = r
		n = f
		o = e
		p = g
		q = 3
		goto a
	}
	goto J
K:
	dA = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = dB
	bw = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = bw
	bl = base.I32_wrap_i64(bw)
	R = bl
	ai = base.B2i32(bl == 0)
	goto L
M:
	if ai != 0 {
		aK = ai
		goto i
	}
	aI = R & 3
	if aI != 0 {
		aK = aI
		goto i
	}
	aJ = aI
	goto N
O:
	m.StepsLeft = b - 1
	Fn2743(m, d, R)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = d
		j = R
		k = c
		l = aJ
		n = f
		o = e
		p = g
		q = 4
		goto a
	}
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = bm
	aj = base.B2i32(bm == 0)
	goto R
S:
	if aj != 0 {
		aN = aj
		goto j
	}
	aL = S & 3
	if aL != 0 {
		aN = aL
		goto j
	}
	aM = aL
	goto T
U:
	m.StepsLeft = b - 1
	Fn2743(m, d, S)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = d
		j = S
		k = c
		l = aM
		n = f
		o = e
		p = g
		q = 5
		goto a
	}
	goto V
W:
	bn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = bn
	ak = base.B2i32(bn == 0)
	goto X
Y:
	if ak != 0 {
		aQ = ak
		goto k
	}
	aO = T & 3
	if aO != 0 {
		aQ = aO
		goto k
	}
	aP = aO
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2743(m, d, T)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = T
		k = c
		l = aP
		n = f
		o = e
		p = g
		q = 6
		goto a
	}
	goto ab
ac:
	bo = c + 20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	U = bp
	x = bo
	y = base.B2i32(bp == 0)
	goto ad
ae:
	if y != 0 {
		goto b
	}
	if U&3 != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2743(m, d, U)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = d
		j = U
		k = c
		l = x
		n = f
		o = e
		p = y
		q = 7
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	al = base.B2i32(f == 0)
	goto ai
aj:
	if al != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2743(m, d, f)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		i = d
		j = al
		k = c
		l = x
		n = f
		o = e
		p = y
		q = 8
		goto a
	}
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	V = c + 28
	de = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	am = de&34815 | 20480
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(am)
	if e == 0 {
		an = am
		ao = V
		ap = x
		aq = f
		ar = e
		as = y
		goto d
	}
	if e&3 != 0 {
		an = am
		ao = V
		ap = x
		aq = f
		ar = e
		as = y
		goto d
	}
	aR = am
	aS = V
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2743(m, d, e)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = d
		j = aR
		k = aS
		l = x
		n = f
		o = e
		p = y
		q = 9
		goto a
	}
	goto ap
aq:
	m.G0 = t + 32
	m.StepsLeft = b
	return d
ar:
	m.StepsLeft = b - 1
	Fn2379(m, d)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		i = d
		j = W
		k = X
		l = Y
		n = Z
		o = aa
		p = ab
		q = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dm = *(*int32)(unsafe.Add(a, _consts[53]))
	aT = dm
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2269(m, aT, 16814365, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = aT
		j = bq
		k = br
		l = bs
		n = bt
		o = bu
		p = bv
		q = 11
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6659(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cu, cv, cw, cx, cy, z, cz, cA, cB, cC, cD, cE, p, F, a7 int32
	var G, H, e, cF, cG, cH, cI, cJ, cK, cL, f, cM, A, cN, cO, a8 int32
	var a9, B, ay, C, cP, I, ba, az, aA, aB, cQ, bb, cR, cS, bc, q int32
	var cT, bd, cU, J, be, d, aC, cV, bf, cW, cX, cY, cZ, c0, bg, c1 int32
	var c2, Z, bh, c3, c4, c5, c6, c7, c8, c9, bi, da, db, aD, dc, bj int32
	var dd, de, bk, df, dg, dh, di, dj, dk, dl, bl, dm, dn, do, bm, bn int32
	var dp, c, dq, bo, dr, s, t, ds, dt, du, dv, dw, dx, dy, dz, bp int32
	var bq, br, bs, aE, dA, aF, dB, dC, dD, dE, dF, aG, dG, dH, dI, K int32
	var bt, bu, dJ, dK, dL, dM, dN, dO, dP, bv, dQ, bw, dR, aa, ab, dS int32
	var bx, aH, dT, dU, u, dV, aI, by, dW, bz, bA, dX, dY, dZ, d0, d1 int32
	var d2, aJ, d3, d4, d5, bB, d6, bC, r, o, d7, d8, d9, bD, ea, eb int32
	var bE, L, N, ec, bF, ed, ac, ee, ef, eg, eh, ei, ad, ej, ek, el int32
	var em, ae, aK, aL, aM, en, eo, ep, eq, er, es, et, aN, eu, ev, af int32
	var ew, bG, bH, ex, ey, O, ez, eA, eB, eC, aO, aP, aQ, eD, eE, bI int32
	var eF, bJ, eG, bK, bL, bM, bN, bO, eH, eI, eJ, eK, eL, eM, ag, eN int32
	var eO, eP, bP, eQ, ah, eR, bQ, eS, bR, eT, bS, P, Q, eU, bT, eV int32
	var ai, eW, eX, eY, eZ, e0, aj, e1, e2, e3, e4, ak, aR, aS, aT, e5 int32
	var e6, e7, e8, e9, fa, fb, aU, fc, fd, al, fe, bU, bV, ff, fg, R int32
	var fh, fi, fj, fk, aV, aW, aX, fl, fm, bW, fn, bX, fo, bY, bZ, b0 int32
	var b1, b2, fp, fq, fr, fs, ft, fu, am, fv, fw, fx, b3, fy, an, fz int32
	var fA, b4, fB, b5, b6, S, v, ao, fC, b7, fD, w, x, fE, aY, fF int32
	var fG, fH, fI, fJ, ap, fK, fL, fM, fN, aq, aZ, b8, b9, fO, fP, fQ int32
	var fR, fS, fT, fU, ca, fV, fW, fX, a0, a1, fY, cb, fZ, f0, cc, f1 int32
	var f2, f3, f4, f5, f6, f7, ar, f8, f9, ga, cd, gb, as, gc, gd, ge int32
	var gf, gg, gh, at, T, gi, a2, gj, gk, gl, gm, gn, au, gp, gq, gr int32
	var gs, av, a3, ce, cf, gt, gu, gv, gw, gx, gy, gz, cg, gA, gB, gC int32
	var a4, a5, gD, ch, gE, gF, ci, gG, gH, gI, gJ, gK, gL, gM, aw, gN int32
	var gO, gP, cj, gQ, ax, gR, gS, ck, cl, cm, cn, gT, D, U, V, W int32
	var X, Y, gU, gV, gW, co, cp, cq, cr, cs, ct, gX, gY, a6, gZ, g0 int32
	var g1, g, h, i, j, k, l, n, g2, g3, g4, g5, g6, g7, E, g8 int32
	var g9, ha int32
	y = 0
	cu = m.G1
	if cu == 2 {
		goto l
	}
	p = l0
	F = y
	a7 = y
	G = y
	H = y
	e = y
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	f = y
o:
	cM = m.G1
	if cM != 0 {
		goto p
	}
	A = base.B2i32(p == 0)
q:
	cN = m.G1
	if cN == 0 {
		goto r
	}
	B = F
	ay = A
	C = G
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	aA = ay
	aB = H
u:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(f == bb) != 0 {
		goto v
	}
w:
	cS = m.G1
	if cS == 0 {
		goto x
	}
	bc = aA
	q = aB
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	d = p
	aC = bc
A:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	c = aC
C:
	dq = m.G1
	if dq == 0 {
		goto D
	}
	s = B
	t = C
E:
	ds = m.G1
	if ds == 0 {
		goto F
	}
	aE = s
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	bC = t
I:
	r = aE
	o = bC
b:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	L = r
	N = o
O:
	ec = m.G1
	if L != 0 {
		goto P
	}
	bF = 1
Q:
	if bF != 0 {
		goto R
	}
	bR = L
S:
	eT = m.G1
	if eT == 0 {
		goto T
	}
	P = bR
	Q = N
U:
	eU = m.G1
	if P != 0 {
		goto V
	}
	bT = 1
W:
	if bT != 0 {
		goto X
	}
	b4 = P
Y:
	fB = m.G1
	if fB == 0 {
		goto Z
	}
	S = b4
	v = Q
	ao = q
aa:
	fC = m.G1
	if fC == 0 {
		goto ab
	}
	w = ao
	x = e
ac:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
	as = S
ae:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto af
	}
ag:
	ge = m.G1
	if ge == 0 {
		goto ah
	}
	at = d
	T = as
ai:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 11) != 0 {
		goto aj
	}
	ax = at
ak:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(f == 12) != 0 {
		goto al
	}
am:
	ck = ax
	cl = T
	cm = w
	cn = x
an:
	gT = m.G1
	if gT == 0 {
		goto ao
	}
	D = ck
	U = cl
	V = c
	W = v
	X = cm
	Y = cn
c:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 13) != 0 {
		goto ap
	}
aq:
	gW = m.G1
	if gW == 0 {
		goto ar
	}
	co = D
	cp = U
	cq = V
	cr = W
	cs = X
	ct = Y
as:
	gX = m.G1
	if gX == 0 {
		goto at
	}
	a6 = co
au:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(f == 14) != 0 {
		goto av
	}
aw:
	g1 = m.G1
	if g1 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = cz
	F = cE
	a7 = cB
	G = cA
	H = cC
	e = cD
	goto m
a:
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = n
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 + 4
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 24
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto o
p:
	A = a7
	goto q
r:
	if A != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	if p&3 != 0 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if cO&31 != 12 {
		D = p
		U = F
		V = A
		W = G
		X = H
		Y = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	a9 = a8 & -2
	B = a9
	ay = a9
	C = a8
	goto s
t:
	I = ay
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = base.B2i32(I == 18008688)
	if I == 18008688 {
		bc = I
		q = ba
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if az != 0 {
		I = az
		goto ay
	}
	aA = az
	aB = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn2295(m, B, 18008688)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = p
		h = B
		i = aA
		j = C
		k = aB
		l = e
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bd = p + 20
	if C&1 == 0 {
		goto az
	}
	J = bd
aA:
	be = base.B2i32(J == 0)
	if J == 0 {
		co = J
		cp = B
		cq = be
		cr = C
		cs = q
		ct = e
		goto as
	}
	d = J
	aC = be
	goto A
az:
	cU = *(*int32)(unsafe.Add(a, uint32(bd)))
	J = cU
	goto aA
B:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aB
	}
	Z = 5
	bh = bf
aC:
	c3 = m.G1
	if c3 == 2 {
		goto aD
	}
	bi = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	aD = bh
aG:
	dc = m.G1
	bj = 0
	if base.B2i32(dc == bj)|base.B2i32(bi == bj) != 0 {
		goto aH
	}
	bk = Z
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bn = 1
	dp = m.G1
	if dp == bn {
		g = d
		h = B
		i = aC
		j = C
		k = q
		l = e
		n = bn
		goto a
	}
	c = bm
	goto C
aB:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Z = c1
	bh = c2
	goto aC
aK:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aD
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 8
	bm = 0
	goto d
aD:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bi = c9
	goto aE
aF:
	db = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = db
	goto aG
aH:
	m.StepsLeft = b - 1
	dd = Fn1339(m, aD, Z)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aK
	}
	bk = dd
	goto aI
aJ:
	bm = bk
	goto d
D:
	bo = d + 72
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	s = bo
	t = dr
	goto E
F:
	switch t {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	default:
	}
	bp = 0
	bq = base.B2i32(t+1073741824 < bp)
	if bq == bp {
		goto aS
	}
	aE = bq
	goto G
aQ:
	dz = *(*int32)(unsafe.Add(a, _consts[99]))
	r = s
	o = dz
	goto b
aP:
	dy = *(*int32)(unsafe.Add(a, _consts[100]))
	r = s
	o = dy
	goto b
aO:
	dx = *(*int32)(unsafe.Add(a, _consts[101]))
	r = s
	o = dx
	goto b
aN:
	dw = *(*int32)(unsafe.Add(a, _consts[102]))
	r = s
	o = dw
	goto b
aM:
	dv = *(*int32)(unsafe.Add(a, _consts[103]))
	r = s
	o = dv
	goto b
aR:
	du = *(*int32)(unsafe.Add(a, _consts[104]))
	r = s
	o = du
	goto b
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[105]))
	r = s
	o = dt
	goto b
aS:
	br = 1
	bs = t << (uint(br) % 32)
	r = bs
	o = bs | br
	goto b
H:
	aF = 0
	dB = m.G1
	if dB == 2 {
		goto aT
	}
	K = t
	bt = aF
	bu = aF
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	bv = aF
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	aa = bt
	ab = bu
aY:
	dS = m.G1
	bx = 0
	if base.B2i32(dS == bx)|base.B2i32(bv == bx) != 0 {
		goto aZ
	}
	u = aa
a0:
	dV = m.G1
	if dV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d6 = m.G1
	if d6 == 1 {
		g = d
		h = aE
		i = c
		j = t
		k = q
		l = e
		n = 2
		goto a
	}
	bC = bB
	goto I
aT:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	K = dG
	bt = dH
	bu = dI
	goto aU
a2:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = K
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = ab
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	bB = 0
	goto e
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bv = dP
	goto aW
aX:
	bw = K >> 31
	dR = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = dR
	ab = bw ^ K - bw
	goto aY
aZ:
	aH = 1
	m.StepsLeft = b - 1
	dT = Fn1529(m, aa, aH, aH)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == aH {
		goto a2
	}
	u = dT
	goto a0
a1:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI&16384 != 0 {
		goto a3
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = ab
	bz = aI
	bA = 1
a4:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = bA
	if K < 0 {
		goto a5
	}
a6:
	bB = u
	goto e
a3:
	by = aI&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	bz = by
	bA = ab
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(u))) = bz & -8193
	goto a6
J:
	m.StepsLeft = b - 1
	Fn1351(m, c, 0, o)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = 3
		goto a
	}
	goto K
L:
	bD = 4
	m.StepsLeft = b - 1
	Fn1351(m, c, bD, 2)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		g = d
		h = r
		i = c
		j = o
		k = q
		l = e
		n = bD
		goto a
	}
	goto M
N:
	bE = *(*int32)(unsafe.Add(a, uint32(d+80)))
	L = base.B2i32(bE == 0)
	N = bE
	goto O
P:
	bF = ec
	goto Q
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(f == 5) != 0 {
		goto a7
	}
	ah = L
a8:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 6) != 0 {
		goto a9
	}
ba:
	bR = ah
	goto S
a7:
	ac = 0
	ee = m.G1
	if ee == 2 {
		goto bb
	}
	ae = N
	aK = ac
	aL = ac
	aM = ac
bc:
	en = m.G1
	if en == 2 {
		goto bd
	}
	aN = ac
be:
	eu = m.G1
	if eu == 0 {
		goto bf
	}
	af = ae
bg:
	ew = m.G1
	bG = 0
	if base.B2i32(ew == bG)|base.B2i32(aN == bG) != 0 {
		goto bh
	}
bi:
	ey = m.G1
	if ey == 0 {
		goto bj
	}
	O = af
bk:
	ez = m.G1
	if ez == 0 {
		goto bl
	}
	aO = aK
	aP = aL
	aQ = aM
bm:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aN == 1) != 0 {
		goto bn
	}
	bJ = O
bo:
	eG = m.G1
	if eG == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eQ = m.G1
	if eQ == 1 {
		g = d
		h = L
		i = c
		j = N
		k = q
		l = e
		n = 5
		goto a
	}
	ah = bP
	goto a8
bb:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ej
	aK = em
	aL = ek
	aM = el
	goto bc
g:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bO
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bK
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bP = 0
	goto f
bd:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aN = et
	goto be
bf:
	if ae != 0 {
		O = ae
		goto bk
	}
	ev = *(*int32)(unsafe.Add(a, _consts[53]))
	af = ev
	goto bg
bh:
	bH = 0
	m.StepsLeft = b - 1
	Fn2269(m, af, 16831490, bH)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bK = af
		bL = aK
		bM = aL
		bN = aM
		bO = bH
		goto g
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	eA = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	eB = Fn8120(m, O)
	a = m.M
	b = m.StepsLeft
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	aO = eB
	aP = eC
	aQ = eA
	goto bm
bn:
	m.StepsLeft = b - 1
	eE = Fn5801(m, aQ, O, aO, aP)
	a = m.M
	b = m.StepsLeft
	bI = 1
	eF = m.G1
	if eF == bI {
		bK = O
		bL = aO
		bM = aP
		bN = aQ
		bO = bI
		goto g
	}
	bJ = eE
	goto bo
bp:
	bP = bJ
	goto f
a9:
	bQ = 1
	m.StepsLeft = b - 1
	Fn1351(m, c, bQ, ah)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bQ {
		g = d
		h = ah
		i = c
		j = N
		k = q
		l = e
		n = 6
		goto a
	}
	goto ba
T:
	bS = *(*int32)(unsafe.Add(a, uint32(d+84)))
	P = base.B2i32(bS == 0)
	Q = bS
	goto U
V:
	bT = eU
	goto W
X:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 7) != 0 {
		goto bq
	}
	an = P
br:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 8) != 0 {
		goto bs
	}
bt:
	b4 = an
	goto Y
bq:
	ai = 0
	eW = m.G1
	if eW == 2 {
		goto bu
	}
	ak = Q
	aR = ai
	aS = ai
	aT = ai
bv:
	e5 = m.G1
	if e5 == 2 {
		goto bw
	}
	aU = ai
bx:
	fc = m.G1
	if fc == 0 {
		goto by
	}
	al = ak
bz:
	fe = m.G1
	bU = 0
	if base.B2i32(fe == bU)|base.B2i32(aU == bU) != 0 {
		goto bA
	}
bB:
	fg = m.G1
	if fg == 0 {
		goto bC
	}
	R = al
bD:
	fh = m.G1
	if fh == 0 {
		goto bE
	}
	aV = aR
	aW = aS
	aX = aT
bF:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(aU == 1) != 0 {
		goto bG
	}
	bX = R
bH:
	fo = m.G1
	if fo == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fy = m.G1
	if fy == 1 {
		g = d
		h = P
		i = c
		j = Q
		k = q
		l = e
		n = 7
		goto a
	}
	an = b3
	goto br
bu:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = e1
	aR = e4
	aS = e2
	aT = e3
	goto bv
i:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = b2
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bZ
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 16
	b3 = 0
	goto h
bw:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aU = fb
	goto bx
by:
	if ak != 0 {
		R = ak
		goto bD
	}
	fd = *(*int32)(unsafe.Add(a, _consts[53]))
	al = fd
	goto bz
bA:
	bV = 0
	m.StepsLeft = b - 1
	Fn2269(m, al, 16831490, bV)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bY = al
		bZ = aR
		b0 = aS
		b1 = aT
		b2 = bV
		goto i
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fi = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	fj = Fn8120(m, R)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, _consts[39]))
	aV = fj
	aW = fk
	aX = fi
	goto bF
bG:
	m.StepsLeft = b - 1
	fm = Fn5801(m, aX, R, aV, aW)
	a = m.M
	b = m.StepsLeft
	bW = 1
	fn = m.G1
	if fn == bW {
		bY = R
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = bW
		goto i
	}
	bX = fm
	goto bH
bI:
	b3 = bX
	goto h
bs:
	m.StepsLeft = b - 1
	Fn1351(m, c, 2, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = d
		h = an
		i = c
		j = Q
		k = q
		l = e
		n = 8
		goto a
	}
	goto bt
Z:
	b5 = d + 88
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	S = b6
	v = b5
	ao = base.B2i32(b6 == 0)
	goto aa
ab:
	if ao != 0 {
		ck = d
		cl = S
		cm = ao
		cn = e
		goto an
	}
	b7 = d + 92
	fD = *(*int32)(unsafe.Add(a, uint32(b7)))
	w = b7
	x = fD
	goto ac
ad:
	aY = 0
	fF = m.G1
	if fF == 2 {
		goto bJ
	}
	aq = S
	aZ = x
	b8 = aY
	b9 = aY
bK:
	fO = m.G1
	if fO == 2 {
		goto bL
	}
	ca = aY
bM:
	fV = m.G1
	if fV == 0 {
		goto bN
	}
	a0 = b8
	a1 = b9
bO:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(ca == cb) != 0 {
		goto bP
	}
	cc = aq
bQ:
	f1 = m.G1
	if f1 == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gb = m.G1
	if gb == 1 {
		g = d
		h = S
		i = c
		j = v
		k = w
		l = x
		n = 9
		goto a
	}
	as = cd
	goto ae
bJ:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	fL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fK
	aZ = fL
	b8 = fN
	b9 = fM
	goto bK
bS:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a0
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 16
	cd = 0
	goto j
bL:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ca = fU
	goto bM
bN:
	fW = *(*int32)(unsafe.Add(a, _consts[39]))
	fX = *(*int32)(unsafe.Add(a, _consts[38]))
	a0 = fX
	a1 = fW
	goto bO
bP:
	m.StepsLeft = b - 1
	fZ = Fn5801(m, a0, aq, aZ, a1)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bS
	}
	cc = fZ
	goto bQ
bR:
	cd = cc
	goto j
af:
	m.StepsLeft = b - 1
	Fn1351(m, c, 3, as)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		g = d
		h = as
		i = c
		j = v
		k = w
		l = x
		n = 10
		goto a
	}
	goto ag
ah:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	gg = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = *(*int32)(unsafe.Add(a, uint32(d+96)))
	at = gh
	T = gf + gg
	goto ai
aj:
	a2 = 0
	gj = m.G1
	if gj == 2 {
		goto bT
	}
	av = T
	a3 = at
	ce = a2
	cf = a2
bU:
	gt = m.G1
	if gt == 2 {
		goto bV
	}
	cg = a2
bW:
	gA = m.G1
	if gA == 0 {
		goto bX
	}
	a4 = ce
	a5 = cf
bY:
	gD = m.G1
	ch = 0
	if base.B2i32(gD == ch)|base.B2i32(cg == ch) != 0 {
		goto bZ
	}
	ci = av
b0:
	gG = m.G1
	if gG == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gQ = m.G1
	if gQ == 1 {
		g = at
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 11
		goto a
	}
	ax = cj
	goto ak
bT:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(au)))
	gq = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = gp
	a3 = gq
	ce = gs
	cf = gr
	goto bU
b2:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a4
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 16
	cj = 0
	goto k
bV:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cg = gz
	goto bW
bX:
	gB = *(*int32)(unsafe.Add(a, _consts[39]))
	gC = *(*int32)(unsafe.Add(a, _consts[38]))
	a4 = gC
	a5 = gB
	goto bY
bZ:
	m.StepsLeft = b - 1
	gE = Fn5801(m, a4, av, a3, a5)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto b2
	}
	ci = gE
	goto b0
b1:
	cj = ci
	goto k
al:
	m.StepsLeft = b - 1
	Fn1351(m, c, 4, ax)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		g = ax
		h = T
		i = c
		j = v
		k = w
		l = x
		n = 12
		goto a
	}
	goto am
ao:
	m.StepsLeft = b
	return c
ap:
	m.StepsLeft = b - 1
	Fn2296(m, D, 16782995)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		g = D
		h = U
		i = V
		j = W
		k = X
		l = Y
		n = 13
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gY = *(*int32)(unsafe.Add(a, _consts[36]))
	a6 = gY
	goto au
av:
	m.StepsLeft = b - 1
	Fn2269(m, a6, 16816101, 0)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		g = a6
		h = cp
		i = cq
		j = cr
		k = cs
		l = ct
		n = 14
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, ab, ac, ad, ae, af, h, ag, ah, ai, aj, ak, al, b, c, f int32
	var t, E, F, am, an, ao, ap, aq, ar, as, g, at, G, H, p, u int32
	var au, I, av, J, aw, ax, ay, az, v, e, aA, i, aB, K, w, aC int32
	var L, aD, aE, N, aF, O, x, aG, aH, aI, P, aJ, Q, y, aK, aL int32
	var aM, q, aN, aO, aP, aQ, R, S, aR, aS, aT, z, T, aU, aV, aW int32
	var U, V, W, aX, X, A, Y, aY, B, r, C, Z, aZ, D, s, aa int32
	var a0, a1, j, k, l, a2, a3, a4, a5, a6, a7, n, a8, a9, ba int32
	o = 0
	ab = m.G1
	if ab == 2 {
		goto j
	}
	b = l0
	c = l1
	f = l2
	t = o
	E = o
	F = o
k:
	am = m.G1
	if am == 2 {
		goto l
	}
	g = o
m:
	at = m.G1
	if at == 0 {
		goto n
	}
	p = E
	u = F
o:
	au = m.G1
	if c != 0 {
		goto p
	}
	I = 1
q:
	if I != 0 {
		goto r
	}
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	v = t
	e = u
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	i = v
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	w = i
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	aE = m.G1
	if aE == 0 {
		goto a
	}
	N = w
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	x = N
D:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	aI = m.G1
	if aI == 0 {
		goto a
	}
	P = x
G:
	aJ = m.G1
	if aJ == 0 {
		goto H
	}
	y = P
I:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	q = y
L:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto O
	}
	R = c & 3
P:
	if R != 0 {
		goto Q
	}
	S = 1
R:
	if S != 0 {
		goto S
	}
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
a:
	aV = m.G1
	if aV == 0 {
		goto V
	}
d:
	aW = m.G1
	if aW == 0 {
		goto W
	}
b:
	a1 = m.G1
	if a1 == 0 {
		goto X
	}
Y:
	m.StepsLeft = d
	return
j:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b = ag
	c = ah
	f = ai
	t = aj
	E = al
	F = ak
	goto k
c:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 24
	m.StepsLeft = d
	return
l:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	g = as
	goto m
n:
	G = m.G0
	H = G - 16
	m.G0 = H
	p = H
	u = G
	goto o
p:
	I = au
	goto q
r:
	av = m.G1
	J = 0
	if base.B2i32(av == J)|base.B2i32(g == J) != 0 {
		goto Z
	}
aa:
	ax = m.G1
	if ax == 0 {
		goto ab
	}
	goto s
Z:
	m.StepsLeft = d - 1
	Fn6754(m, b)
	a = m.M
	d = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		j = t
		k = u
		l = 0
		goto c
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	goto b
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	v = base.B2i32(c == f)
	e = az & 31
	goto u
v:
	if v != 0 {
		goto d
	}
	i = e - 1
	goto w
x:
	switch i {
	case 0:
	default:
		q = i
		goto L
	case 8:
		P = i
		goto G
	case 11:
		N = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	K = c & 3
	if K != 0 {
		goto a
	}
	w = K
	goto y
z:
	m.StepsLeft = d - 1
	Fn2743(m, b, c)
	a = m.M
	d = m.StepsLeft
	L = 1
	aD = m.G1
	if aD == L {
		j = w
		k = e
		l = L
		goto c
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	O = c & 3
	if O != 0 {
		goto a
	}
	x = O
	goto D
E:
	m.StepsLeft = d - 1
	Fn2743(m, b, c)
	a = m.M
	d = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		j = x
		k = e
		l = 2
		goto c
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	Q = c & 3
	if Q != 0 {
		goto a
	}
	y = Q
	goto I
J:
	m.StepsLeft = d - 1
	Fn2743(m, b, c)
	a = m.M
	d = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = y
		k = e
		l = 3
		goto c
	}
	goto K
M:
	m.StepsLeft = d - 1
	Fn6755(m, b, c)
	a = m.M
	d = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		j = q
		k = e
		l = 4
		goto c
	}
	goto N
O:
	R = q
	goto P
Q:
	S = aP
	goto R
S:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	goto T
ac:
	m.StepsLeft = d - 1
	Fn2743(m, b, c)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = q
		k = e
		l = 5
		goto c
	}
	goto ad
U:
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = z
	T = z + 96
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if aU == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	*(*int32)(unsafe.Add(a, uint32(z+92))) = b
	goto a
V:
	if f == 0 {
		goto d
	}
	if b == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	goto d
W:
	if e == 1 {
		goto ae
	}
	if c&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&31 != 26 {
		goto f
	}
	if C&127002 == 53274 {
		goto f
	}
	if C&131072 != 0 {
		goto af
	}
	Z = 1610612736
ag:
	D = Z
ah:
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto e
	}
	if s&127002 == 53274 {
		goto e
	}
	if D&268435456 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
	goto b
ae:
	U = 0
	V = base.B2i32(b == U) | base.B2i32(b&3 != U)
	if V != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 26 {
		goto g
	}
	if W&127002 == 53274 {
		goto g
	}
	X = 1073741824
aj:
	if c&3 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 26 {
		goto h
	}
	if A&127002 == 53274 {
		goto h
	}
	if A&131072 != 0 {
		goto ak
	}
	Y = 1610612736
al:
	B = Y
am:
	if V != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&31 != 26 {
		goto i
	}
	if r&127002 == 53274 {
		goto i
	}
	if B&268435456 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r & -131078
	goto b
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = aX&66584576 | 1073741824
	goto aj
h:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	B = aY
	goto am
ak:
	Y = 1879048193
	goto al
i:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = X | B&-1677197313
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = r | 131072
	goto b
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = aZ
	goto ah
af:
	Z = 1879048193
	goto ag
e:
	aa = b + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = D&-1677197313 | a0&1677197312
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto b
X:
	m.G0 = p + 16
	goto Y
}
func Fn7067(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var e, Z, aF, aG, h, aH, aI, aJ, n, bT, bU, bV, bW, bX, bY, bZ int32
	var k, b0, b1, f, z, aa, aK, aL, aM, aN, b2, b3, aO, b4, ab, d int32
	var ac, i, A, J, b5, aP, b6, b7, o, b8, b9, ca, cb, cc, cd, ce int32
	var aQ, cf, cg, c, aR, ch, ci, ad, cj, ck, cl, cm, cn, co, cp, cq int32
	var aS, cr, aT, cs, ae, ct, aU, cu, cv, cw, cx, cy, cz, cA, aV, cB int32
	var cC, cD, aW, aX, cE, p, cF, aY, af, ag, cG, aZ, cH, cI, a0, a1 int32
	var cJ, cK, B, C, D, cL, cM, cN, ah, cO, E, K, L, N, cP, ai int32
	var cQ, cR, cS, cT, cU, a2, cV, cW, a3, a4, cX, cY, cZ, c0, c1, c2 int32
	var c3, a5, c4, c5, a6, c6, O, P, c7, c8, a7, Q, c9, a8, da, db int32
	var a9, aj, dc, dd, de, df, dg, dh, di, ba, dj, dk, dl, bb, dm, ak int32
	var dn, do, R, dp, al, dq, dr, bc, am, bd, be, bf, bg, ds, dt, S int32
	var du, an, dv, bh, ao, ap, bi, dw, F, dx, dy, T, dz, aq, q, ar int32
	var U, as, dA, dB, G, dC, H, dD, dE, dF, dG, dH, V, dI, dJ, dK int32
	var dL, W, bj, bk, bl, dM, dN, dO, dP, dQ, dR, dS, bm, dT, dU, bn int32
	var bo, bp, bq, dV, br, bs, bt, dW, dX, dY, at, bu, au, av, aw, bv int32
	var bw, ax, dZ, bx, d0, d1, d2, d3, d4, d5, d6, d7, X, d8, d9, ea int32
	var by, eb, ay, ec, ed, az, ee, bz, aA, aB, bA, ef, I, eg, eh, Y int32
	var ei, ej, aC, ek, el, em, en, eo, ep, eq, er, aD, es, et, eu, ev int32
	var ew, ex, ey, bB, ez, bC, eA, aE, eB, bD, eC, eD, eE, eF, eG, eH int32
	var eI, bE, eJ, eK, eL, eM, eN, eO, eP, r, s, t, u, v, w, x int32
	var y, eQ, eR, eS, eT, eU, eV, j, eW, eX, eY int32
	l = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	e = l0
	Z = l1
	aF = l
	aG = l
	h = 1
	aH = l
	aI = l
	aJ = l
	n = l
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	k = l
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	d = aF
	ac = aG
	i = aH
	A = aI
	J = aJ
q:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(k == aP) != 0 {
		goto r
	}
	o = ac
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	p = J
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	af = o
	ag = A
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	B = af
	C = ag
	D = n
A:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = e
C:
	cO = m.G1
	if cO == 0 {
		am = ah
		bd = B
		be = h
		bf = C
		bg = D
		goto D
	}
	E = ah
	K = B
	L = C
	N = D
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = h
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	R = ak
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	bc = E
K:
	am = bc
	bd = K
	be = R
	bf = L
	bg = N
D:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	aq = am
	q = bd
	ar = be
	U = bf
	as = bg
M:
	dA = m.G1
	if dA == 0 {
		goto N
	}
	G = i
O:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
	ay = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	aC = ar
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto T
	}
U:
	eP = m.G1
	if eP == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = bK
	Z = bS
	aF = bM
	aG = bN
	h = bR
	aH = bO
	aI = bP
	aJ = bQ
	n = bL
	goto m
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 36
	m.StepsLeft = b
	return
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto o
p:
	b1 = m.G0
	f = b1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 10
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(z+aK)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aO = base.B2i32(b2 != b3)
	if aO == aa {
		goto W
	}
	ab = aa
X:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	d = f
	ac = ab
	i = z
	A = aL
	J = aO
	goto q
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	ab = b4
	goto X
r:
	m.StepsLeft = b - 1
	b6 = Fn2867(m, 24600)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = e
		s = ac
		t = h
		u = i
		v = A
		w = J
		x = n
		y = 0
		goto a
	}
	o = b6
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto Y
	}
	c = o
	aR = 0
Z:
	ch = m.G0
	ci = m.G1
	if ci != 0 {
		goto aa
	}
	ad = ch
ab:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ac
	}
	aS = 0
ad:
	if base.B2i32(cj == 0)|base.B2i32(aS == 0) != 0 {
		goto ae
	}
	aU = c
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	cE = m.G1
	if cE == aX {
		r = e
		s = o
		t = h
		u = i
		v = A
		w = J
		x = n
		y = aX
		goto a
	}
	p = aW
	goto w
ah:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aW = 0
	goto g
Y:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c = cf
	aR = cg
	goto Z
aa:
	ad = aR
	goto ab
ac:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = cq
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	switch cr {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 3:
		goto ak
	}
	m.StepsLeft = b - 1
	Fn8019(m, 16944970, 16885197, 108, 16836918)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		goto ah
	}
	aU = ae
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	m.StepsLeft = b - 1
	Fn8141(m, c)
	a = m.M
	b = m.StepsLeft
	ae = -1
	goto d
ak:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 2
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	ae = cs
	goto d
aj:
	m.StepsLeft = b - 1
	Fn8142(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = 2
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = aT
	ae = aT
	goto d
ag:
	m.G0 = ad
	aW = aU
	goto g
x:
	if p != 0 {
		aq = e
		q = o
		ar = h
		U = A
		as = n
		goto M
	}
	aY = d + 8
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aY
	af = base.B2i32(e == 0)
	ag = aY
	goto y
z:
	if af != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = base.B2i32(aZ&31 == 5)
	if aZ&31 == 5 {
		E = e
		K = cH
		L = ag
		N = n
		goto E
	}
h:
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cI
	if n != 0 {
		goto al
	}
	a0 = 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	B = a1
	C = cK
	D = a0
	goto A
al:
	a0 = 4
	goto am
B:
	m.StepsLeft = b - 1
	cM = Fn7042(m, B, e, 3569, h, Z, D, C)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		r = e
		s = B
		t = h
		u = i
		v = C
		w = p
		x = D
		y = 2
		goto a
	}
	ah = cM
	goto C
F:
	ai = 0
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	a3 = ai
	a4 = ai
ao:
	cX = m.G1
	if cX == 2 {
		goto ap
	}
	a5 = ai
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
	O = a3
	P = a4
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	Q = O
au:
	c9 = m.G1
	a8 = 0
	if base.B2i32(c9 == a8)|base.B2i32(a5 == a8) != 0 {
		goto av
	}
	a9 = Q
aw:
	aj = a9
i:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		r = E
		s = K
		t = h
		u = i
		v = L
		w = p
		x = N
		y = 3
		goto a
	}
	ak = bb
	goto G
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cV
	a4 = cW
	goto ao
ay:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = P
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bb = 0
	goto j
ap:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = c3
	goto aq
ar:
	c5 = m.G0
	a6 = c5 - 16
	m.G0 = a6
	c6 = *(*int32)(unsafe.Add(a, _consts[106]))
	O = c6
	P = a6
	goto as
at:
	if O == 0 {
		goto az
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[107]))
	if c8 == 0 {
		aj = O
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a7
	Q = a7
	goto au
az:
	aj = 18634480
	goto i
av:
	m.StepsLeft = b - 1
	da = Fn7137(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ay
	}
	a9 = da
	goto aw
ax:
	m.G0 = P + 16
	bb = aj
	goto j
H:
	do = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	R = do
	goto I
J:
	al = 0
	m.StepsLeft = b - 1
	dq = Fn7063(m, R, E, al, al, al)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		r = E
		s = K
		t = R
		u = i
		v = L
		w = p
		x = N
		y = 4
		goto a
	}
	bc = dq
	goto K
L:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = m.G0
	an = du - 16
	m.G0 = an
	if S == 0 {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, _consts[44]))
	if dv != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn8128(m, S)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = an + 16
	m.G0 = d + 48
	m.StepsLeft = b
	return
aA:
	bh = *(*int32)(unsafe.Add(a, _consts[42]))
	if bh == 0 {
		goto aB
	}
	F = bh
aC:
	if F == 0 {
		T = F
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, _consts[45]))
	if dx != 0 {
		T = F
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn2813(m, dy, S)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dz = Fn2724(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, dz, S)
	a = m.M
	b = m.StepsLeft
	goto e
aB:
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		T = ap
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if bi == 0 {
		T = ap
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	F = dw
	goto aC
N:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = dB
	goto O
P:
	H = 0
	dD = m.G1
	if dD == 2 {
		goto aD
	}
	W = G
	bj = H
	bk = H
	bl = H
aE:
	dM = m.G1
	if dM == 2 {
		goto aF
	}
	bm = H
aG:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aH
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(W+bn)))
	bp = 16
	bq = bo + bp
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(W+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	dW = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	dX = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if dW == dX {
		goto aI
	}
	at = br
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	au = dV
	av = bu
	aw = at
	bv = base.B2i32(at == bu)
aK:
	if bv != 0 {
		goto aL
	}
	bw = 1
aM:
	ax = 0
	dZ = m.G1
	if base.B2i32(dZ == ax)|base.B2i32(bm == ax) != 0 {
		goto aN
	}
	bx = ax
aO:
	if bx != 0 {
		goto aP
	}
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		r = aq
		s = q
		t = ar
		u = G
		v = U
		w = p
		x = as
		y = 5
		goto a
	}
	ay = by
	goto Q
aD:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	dJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dI
	bj = dL
	bk = dJ
	bl = dK
	goto aE
aS:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	by = 0
	goto k
aF:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto aG
aH:
	au = bj
	av = bk
	aw = bl
	bv = H
	goto aK
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	at = dY
	goto aJ
aL:
	bw = dT
	goto aM
aN:
	bx = bw
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn7364(m, av, aw)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aS
	}
	goto aQ
aR:
	by = au
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = U
	ed = m.G0
	az = ed - 16
	m.G0 = az
	if q == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, _consts[44]))
	if ee != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn8128(m, q)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = az + 16
	ej = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aC = ej
	goto S
aT:
	bz = *(*int32)(unsafe.Add(a, _consts[42]))
	if bz == 0 {
		goto aU
	}
	I = bz
aV:
	if I == 0 {
		Y = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, _consts[45]))
	if eg != 0 {
		Y = I
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn2813(m, eh, q)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	ei = Fn2724(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2813(m, ei, q)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	aA = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	aB = 0
	if aA == aB {
		Y = aB
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bA == 0 {
		Y = aB
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	I = ef
	goto aV
T:
	el = m.G1
	if el == 2 {
		goto aW
	}
	aD = aC
aX:
	es = m.G1
	if es == 2 {
		goto aY
	}
	bB = 0
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	aE = aD
a1:
	eB = m.G1
	bD = 0
	if base.B2i32(eB == bD)|base.B2i32(bB == bD) != 0 {
		goto a2
	}
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
a5:
	eO = m.G1
	if eO == 1 {
		r = ay
		s = q
		t = aC
		u = G
		v = U
		w = p
		x = as
		y = 6
		goto a
	}
	goto U
aW:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aD = er
	goto aX
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bE
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bE
	goto a5
aY:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bB = ey
	goto aZ
a0:
	bC = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bC+16))) = ay
	eA = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	aE = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn7931(m, aE)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, i, c, g, A, h, n, R, S, T, U, V, W int32
	var X, be, bf, bg, bh, bi, bj, bk, B, bl, C, bm, Y, bn, bo, bp int32
	var bq, o, Z, aa, br, bs, D, bt, ab, bu, ac, ad, bv, ae, bw, bx int32
	var p, q, r, s, E, F, G, by, bz, t, bA, af, ag, bB, bC, ah int32
	var bD, H, ai, u, aj, v, ak, w, x, bE, I, bF, al, bG, am, bH int32
	var an, J, ao, ap, aq, ar, K, L, as, bI, at, au, av, aw, bJ, y int32
	var ax, k, ay, l, bK, bL, bM, az, aA, j, aB, aC, N, aD, O, aE int32
	var aF, aG, P, aH, aI, aJ, aK, bN, aL, bO, bP, bQ, bR, bS, bT, bU int32
	var aM, bV, bW, bX, bY, bZ, b0, b1, aN, b2, b3, aO, aP, Q, b4, aQ int32
	var aR, b5, b6, b7, b8, b9, ca, cb, aS, cc, cd, ce, cf, cg, aT, ch int32
	var ci, aU, aV, cj, ck, cl, cm, cn, co, e, cp, cq, cr int32
	var z int64
	_ = bB
	f = 0
	aW = m.G1
	if aW == 2 {
		goto c
	}
	i = l0
	c = l1
	g = l2
	A = l3
	h = l4
	n = l5
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	X = f
d:
	be = m.G1
	if be == 2 {
		goto e
	}
	B = f
f:
	bl = m.G1
	if bl == 0 {
		goto g
	}
	p = R
	q = S
	r = T
	s = U
	E = V
	F = W
	G = X
h:
	by = m.G1
	if by == 0 {
		goto i
	}
	t = p
j:
	bA = m.G1
	af = 0
	if base.B2i32(bA == af)|base.B2i32(B == af) != 0 {
		goto k
	}
l:
	ah = t
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	aK = ah
o:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 52
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = a1
	c = bd
	g = a2
	A = a3
	h = a4
	n = a5
	R = a6
	S = a7
	T = a8
	U = a9
	V = ba
	W = bb
	X = bc
	goto d
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aV
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = G
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 52
	m.StepsLeft = b
	return
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	B = bk
	goto f
g:
	C = 16
	bm = *(*int32)(unsafe.Add(a, uint32(g+C)))
	Y = 4
	bn = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+C)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	o = 8
	Z = *(*int32)(unsafe.Add(a, uint32(bq+o)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+o)))
	br = *(*int32)(unsafe.Add(a, uint32(aa+C)))
	bs = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	D = g + o
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	ab = bt & -4
	if ab == c+12 {
		goto s
	}
t:
	bw = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(i+20)))
	p = base.B2i32(bw&(bx^-1) == 0)
	q = bm
	r = bn
	s = br
	E = bp
	F = Z
	G = bs
	goto h
s:
	bu = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(c+48))) = bu
	ac = 1
	ad = 3
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if bv&ad == ac {
		goto u
	}
	ae = ad
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 40 | ae
	goto t
u:
	ae = ac
	goto v
i:
	if p != 0 {
		ah = p
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = bz
	goto j
k:
	ag = 0
	m.StepsLeft = b - 1
	bB = Fn6286(m, t, ag)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aU = t
		aV = ag
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c + 28
	H = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai
	u = H + 4
	if h != 0 {
		goto w
	}
	y = u
	ax = ai
x:
	k = n - h
	ay = 2
	l = y + k<<(uint(ay)%32)
	bK = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(l+bK<<(uint(ay)%32)+28) < uint32(c) {
		goto y
	}
	aK = k
	goto o
w:
	aj = h & 3
	if 4 <= uint32(h) {
		goto z
	}
	ap = u
	aq = f
A:
	ar = 2
	K = ap
	L = r + (aq<<(uint(ar)%32) - q<<(uint(ar)%32))
	as = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	at = 4
	au = K + at
	av = as - 1
	if av != 0 {
		K = au
		L = L + at
		as = av
		goto B
	}
	aw = au
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	y = aw
	ax = bJ
	goto x
z:
	v = 0
	ak = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = u + v
	x = v + (r - q<<2)
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	I = 4
	bF = *(*int32)(unsafe.Add(a, uint32(x+I)))
	*(*int32)(unsafe.Add(a, uint32(w+I))) = bF
	al = 8
	bG = *(*int32)(unsafe.Add(a, uint32(x+al)))
	*(*int32)(unsafe.Add(a, uint32(w+al))) = bG
	am = 12
	bH = *(*int32)(unsafe.Add(a, uint32(x+am)))
	*(*int32)(unsafe.Add(a, uint32(w+am))) = bH
	an = v + 16
	J = ak + I
	if h&-4 != J {
		v = an
		ak = J
		goto D
	}
	ao = u + an
	if aj == 0 {
		aw = ao
		goto C
	}
	ap = ao
	aq = J
	goto A
y:
	bL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if k <= 0 {
		goto b
	}
	az = k & 7
	aA = 0
	if uint32(h-n) <= 4294967288 {
		goto E
	}
	aD = aA
F:
	O = y + aD<<2
	aE = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	aF = aE - 1
	if aF != 0 {
		O = O + 4
		aE = aF
		goto G
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(l+aG))) = bL
	P = 8
	aH = l + P
	aI = 32
	*(*int32)(unsafe.Add(a, uint32(aH))) = E&aI | 286326787
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(c+P))) = G
	aJ = 12
	*(*int32)(unsafe.Add(a, uint32(c+aG))) = l + aJ
	*(*int32)(unsafe.Add(a, uint32(c+aI))) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = A<<2 + bM
	*(*int32)(unsafe.Add(a, uint32(i+P))) = c
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = ax
	m.StepsLeft = b
	return
E:
	j = y
	aB = aA
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	*(*int64)(unsafe.Add(a, uint32(j+24))) = z
	*(*int64)(unsafe.Add(a, uint32(j+16))) = z
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(j+aC))) = z
	N = aB + aC
	if k&2147483640 != N {
		j = j + 32
		aB = N
		goto H
	}
	if az == 0 {
		goto b
	}
	aD = N
	goto F
p:
	aL = 0
	bO = m.G1
	if bO == 2 {
		goto I
	}
	aM = aL
J:
	bV = m.G1
	if bV == 2 {
		goto K
	}
	aN = aL
L:
	b2 = m.G1
	if b2 == 0 {
		goto M
	}
	Q = aM
N:
	b4 = m.G1
	aQ = 0
	if base.B2i32(b4 == aQ)|base.B2i32(aN == aQ) != 0 {
		goto O
	}
P:
	b6 = m.G1
	if b6 == 0 {
		goto Q
	}
R:
	aT = 1
	ch = m.G1
	if ch == aT {
		aU = aK
		aV = aT
		goto a
	}
	goto q
I:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aM = bU
	goto J
S:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aS
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = Q
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aS
	goto R
K:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aN = b1
	goto L
M:
	b3 = m.G0
	aO = b3 - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	Q = aP
	goto N
O:
	aR = 1
	m.StepsLeft = b - 1
	Fn6871(m, Q, aR)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == aR {
		goto S
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7335(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bL, bM, bN, bO, bP, aO, bQ, bR, D, ak, bS, bT, bU, bV, bW int32
	var bX, bY, al, bZ, aP, b0, b1, b2, b3, b4, u, b5, b6, b7, b8, b9 int32
	var ca, d, E, q, aQ, F, G, cb, cc, cd, ce, cf, cg, ch, f, ci int32
	var v, cj, ck, aR, aS, am, ab, h, cl, H, aT, an, ao, ap, cm, aU int32
	var cn, co, aV, w, cp, aW, cq, cr, aq, cs, aX, e, r, s, ct, ar int32
	var cu, cv, cw, cx, cy, I, cz, cA, cB, cC, cD, as, at, ac, aY, aZ int32
	var cE, cF, cG, cH, cI, cJ, cK, a0, cL, cM, au, a1, cN, cO, cP, av int32
	var aw, cQ, a2, cR, cS, a3, cT, cU, cV, cW, cX, cY, cZ, J, c0, c1 int32
	var c2, a4, a5, c3, c, c4, c5, a6, a7, ax, ad, K, c6, L, a8, ay int32
	var az, aA, c7, c8, c9, a9, aB, da, ba, db, N, O, x, dc, dd, bb int32
	var bc, aC, ae, aD, y, aE, aF, de, bd, be, t, P, bf, bg, df, bh int32
	var Q, af, dg, aG, aH, dh, di, aI, dj, bi, z, ag, dk, dl, dm, dn int32
	var bj, ah, bk, bl, bm, bn, bo, bp, bq, br, bs, do, A, R, S, T int32
	var U, V, dp, dq, dr, W, X, B, Y, Z, aa, ds, dt, du, bt, aJ int32
	var bu, bv, bw, bx, dv, by, dw, dx, dy, dz, dA, bz, dB, dC, aK, bA int32
	var dD, dE, dF, dG, dH, dI, dJ, bB, dK, dL, ai, dM, aL, aM, dN, bC int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, bD, dW, dX, dY, dZ, d0, i, j int32
	var k, l, n, o, p, d1, d2, d3, d4, d5, d6, C, d7, d8, d9, bE int32
	var ea, aN, aj, eb, ec, bF, ed, ee, bG, bH, bI, ef, eg, eh, ei, ej int32
	var ek, bJ, el, em, en int32
	var bK int64
	_ = ec
	g = 0
	bL = m.G1
	if bL == 2 {
		goto j
	}
	D = l0
	ak = g
k:
	bS = m.G1
	if bS == 2 {
		goto l
	}
	al = g
m:
	bZ = m.G1
	aP = 0
	if base.B2i32(bZ == aP)|base.B2i32(al == aP) != 0 {
		goto n
	}
	aN = D
	aj = ak
o:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(al == 1) != 0 {
		goto p
	}
q:
	ee = m.G1
	if ee == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	bR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	D = bQ
	ak = bR
	goto k
e:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bI
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 8
	m.StepsLeft = b
	return 0
l:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	al = bY
	goto m
n:
	b0 = m.G1
	if b0 == 2 {
		goto s
	}
	d = D
	E = g
	q = g
	aQ = g
	F = g
	G = g
t:
	cb = m.G1
	if cb == 2 {
		goto u
	}
	f = g
v:
	ci = m.G1
	if ci != 0 {
		goto w
	}
	v = base.B2i32(d == 0)
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	am = E
	ab = v
	h = F
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	ao = am
	ap = G
B:
	cm = m.G1
	aU = 0
	if base.B2i32(cm == aU)|base.B2i32(f == aU) != 0 {
		goto C
	}
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	aV = ao
	w = ap
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	e = d
	r = aV
	s = ab
H:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
	c = q
J:
	c4 = m.G1
	if c4 == 0 {
		goto K
	}
	ax = r
	ad = s
	K = h
L:
	c6 = m.G1
	if c6 == 0 {
		goto M
	}
	az = ax
	aA = w
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto O
	}
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	a9 = az
	aB = aA
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ae = e
	aD = a9
	y = ad
	aE = K
	aF = aB
T:
	de = m.G1
	if de == 0 {
		goto U
	}
	bd = ae
	be = aD
V:
	t = bd
	P = be
	bf = aE
	bg = aF
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = m.G1
	if df == 0 {
		goto X
	}
	Q = bf
	af = bg
Y:
	dg = m.G1
	if dg == 0 {
		goto Z
	}
	aH = af
aa:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	aI = aH
f:
	dj = m.G1
	if dj == 0 {
		goto ad
	}
	z = Q
	ag = aI
ae:
	dk = m.G1
	if dk == 0 {
		goto af
	}
ag:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
b:
	dn = m.G1
	if dn == 0 {
		goto ai
	}
	bm = t
	bn = P
	bo = ag
aj:
	bp = bm
	bq = bn
	br = z
	bs = bo
ak:
	do = m.G1
	if do == 0 {
		bE = c
		goto g
	}
	A = bp
	R = bq
	S = c
	T = y
	U = br
	V = bs
c:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto al
	}
am:
	dr = m.G1
	if dr == 0 {
		goto an
	}
	W = A
	X = R
	B = S
	Y = T
	Z = U
	aa = V
d:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 6) != 0 {
		goto ao
	}
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	bt = W
	aJ = X
	bu = B
	bv = Y
	bw = Z
	bx = aa
ar:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 7) != 0 {
		goto as
	}
at:
	d0 = m.G1
	if d0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = m.G1
	if ea == 1 {
		bG = D
		bH = ak
		bI = 0
		goto e
	}
	aN = D
	aj = bE
	goto o
s:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d = b5
	E = b6
	q = ca
	aQ = b7
	F = b8
	G = b9
	goto t
a:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = p
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = k
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 24
	bE = 0
	goto g
u:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	f = ch
	goto v
w:
	v = aQ
	goto x
y:
	if v != 0 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	if d&3 != 0 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck&31 != 12 {
		A = d
		R = E
		S = q
		T = v
		U = F
		V = G
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aS = aR & -2
	am = aS
	ab = aS
	h = aR
	goto z
A:
	H = am
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(H == 18011768)
	if H == 18011768 {
		aV = H
		w = aT
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if an != 0 {
		H = an
		goto av
	}
	ao = an
	ap = aT
	goto B
C:
	m.StepsLeft = b - 1
	Fn2295(m, ab, 18011768)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		i = d
		j = ao
		k = q
		l = ab
		n = h
		o = ap
		p = 0
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aW = d + 20
	cq = *(*int32)(unsafe.Add(a, _consts[108]))
	if h&1 == 0 {
		goto aw
	}
	aq = aW
ax:
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	aX = 12
	e = aq
	r = cq
	s = cs*aX + aX
	goto H
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(aW)))
	aq = cr
	goto ax
I:
	ar = 0
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	as = r
	at = s
	ac = 18011768
	aY = ar
	aZ = ar
az:
	cE = m.G1
	if cE == 2 {
		goto aA
	}
	a0 = ar
aB:
	cL = m.G1
	if cL == 0 {
		goto aC
	}
	av = aY
	aw = aZ
aD:
	cQ = m.G1
	a2 = 0
	if base.B2i32(cQ == a2)|base.B2i32(a0 == a2) != 0 {
		goto aE
	}
	a3 = ac
aF:
	cT = m.G1
	if cT == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = 1
	c3 = m.G1
	if c3 == a5 {
		i = e
		j = r
		k = q
		l = s
		n = h
		o = w
		p = a5
		goto a
	}
	c = a4
	goto J
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	as = cz
	at = cA
	ac = cB
	aY = cD
	aZ = cC
	goto az
aH:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = as
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = av
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	a4 = 0
	goto h
aA:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a0 = cK
	goto aB
aC:
	cM = m.G0
	au = cM - 16
	m.G0 = au
	a1 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a1
	cN = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	av = cP
	aw = au
	goto aD
aE:
	m.StepsLeft = b - 1
	cR = Fn2750(m, av, as, at, ac)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aH
	}
	a3 = cR
	goto aF
aG:
	m.G0 = aw + 16
	a4 = a3
	goto h
K:
	if c == 0 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	if c&3 != 0 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5&31 != 12 {
		W = e
		X = r
		B = c
		Y = s
		Z = h
		aa = w
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a7 = a6 & -2
	ax = a7
	ad = a7
	K = a6
	goto L
M:
	L = ax
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = base.B2i32(L == 18011768)
	if L == 18011768 {
		a9 = L
		aB = a8
		goto R
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ay != 0 {
		L = ay
		goto aI
	}
	az = ay
	aA = a8
	goto N
O:
	m.StepsLeft = b - 1
	Fn2295(m, ad, 18011768)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = e
		j = az
		k = c
		l = ad
		n = K
		o = aA
		p = 2
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = c + 20
	if K&1 == 0 {
		goto aJ
	}
	N = ba
aK:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bK = base.I64_extend_i32_u(O) * 12
	if base.I32_wrap_i64(int64(uint64(bK)>>32)) != 0 {
		bt = e
		aJ = O
		bu = c
		bv = N
		bw = K
		bx = aB
		goto ar
	}
	x = base.I32_wrap_i64(bK)
	dc = base.B2i32(x == 0)
	if x == 0 {
		aC = dc
		goto i
	}
	dd = base.B2i32(x == 0)
	if x == 0 {
		aC = dd
		goto i
	}
	bb = 12
	bc = N + bb
	base.MemoryCopy(m, bc, e+bb, x)
	aC = bc
i:
	ae = base.B2i32(O == 0)
	aD = O
	y = N
	aE = x
	aF = aC
	goto T
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(ba)))
	N = db
	goto aK
U:
	if ae != 0 {
		bp = ae
		bq = aD
		br = aE
		bs = aF
		goto ak
	}
	bd = y + 16
	be = 0
	goto V
X:
	bh = *(*int32)(unsafe.Add(a, uint32(t-4)))
	Q = bh
	af = base.B2i32(bh == 0)
	goto Y
Z:
	if af != 0 {
		aI = af
		goto f
	}
	aG = Q & 3
	if aG != 0 {
		aI = aG
		goto f
	}
	aH = aG
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2743(m, c, Q)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = t
		j = P
		k = c
		l = y
		n = Q
		o = aH
		p = 3
		goto a
	}
	goto ac
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	z = bi
	ag = base.B2i32(bi == 0)
	goto ae
af:
	if ag != 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2743(m, c, z)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = t
		j = P
		k = c
		l = y
		n = z
		o = ag
		p = 4
		goto a
	}
	goto b
ai:
	bj = t + 12
	ah = P + 1
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	bl = base.B2i32(ah < bk)
	if ah < bk {
		t = bj
		P = ah
		bf = z
		bg = bl
		goto W
	}
	bm = bj
	bn = ah
	bo = bl
	goto aj
al:
	m.StepsLeft = b - 1
	Fn2296(m, A, 16870348)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = A
		j = R
		k = S
		l = T
		n = U
		o = V
		p = 5
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn2296(m, B, 16870348)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		i = W
		j = X
		k = B
		l = Y
		n = Z
		o = aa
		p = 6
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	by = 0
	dw = m.G1
	if dw == 2 {
		goto aL
	}
	aK = 12
	bA = by
aM:
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bB = by
aO:
	dK = m.G1
	if dK == 0 {
		goto aP
	}
	aL = aK
	aM = bA
aQ:
	dN = m.G1
	bC = 0
	if base.B2i32(dN == bC)|base.B2i32(bB == bC) != 0 {
		goto aR
	}
aS:
	dP = m.G1
	if dP == 0 {
		goto aT
	}
aU:
	dZ = m.G1
	if dZ == 1 {
		i = bt
		j = aJ
		k = bu
		l = bv
		n = bw
		o = bx
		p = 7
		goto a
	}
	goto at
aL:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	dC = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	aK = dB
	bA = dC
	goto aM
aV:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aL
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aM
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 8
	goto aU
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bB = dJ
	goto aO
aP:
	dL = m.G0
	ai = dL - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aJ
	dM = *(*int32)(unsafe.Add(a, _consts[53]))
	aL = dM
	aM = ai
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2269(m, aL, 16928276, aM)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aV
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.StepsLeft = b - 1
	ec = Fn4335(m, aN, aj, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ed = m.G1
	if ed == bF {
		bG = aN
		bH = aj
		bI = bF
		goto e
	}
	goto q
r:
	m.StepsLeft = b
	return aj
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bi, bj, bk, bl, bm, s, bn, bo, bp, A, V, i, bq, br, bs int32
	var bt, bu, bv, bw, B, bx, W, c, X, by, t, d, u, Y, C, Z int32
	var e, aa, ab, ac, ad, ae, af, v, D, E, j, k, ag, w, l, ah int32
	var ai, aj, F, ak, al, am, an, ao, x, G, ap, aq, ar, H, as, at int32
	var au, bz, av, I, bA, aw, ax, bB, bC, bD, bE, bF, bG, bH, ay, bI int32
	var bJ, bK, bL, bM, bN, bO, az, bP, bQ, f, J, bR, aA, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, aB, b0, b1, b2, b3, b4, b5, b6, n, b7, aC int32
	var b8, b9, ca, cb, cc, cd, ce, aD, cf, cg, ch, ci, cj, ck, cl, aE int32
	var cm, cn, g, K, co, aF, cp, cq, cr, cs, ct, cu, cv, cw, aG, cx int32
	var cy, cz, cA, cB, aH, cC, cD, L, cE, aI, N, cF, aJ, cG, aK, aL int32
	var cH, cI, cJ, cK, cL, cM, y, cN, cO, cP int32
	var cQ, o, cR, O, z, cS, cT, aM, aN, P, p, cU, aO, aP, h, aQ int64
	var aR, aS, aT, cV, cW, aU, aV, aW, cX, aX, cY, aY, aZ, a0, Q, R int64
	var a1, a2, cZ, c0, a3, a4, a5, a6, c1, a7, a8, c2, c3, a9, c4, ba int64
	var c5, bb, S, bc, c6, c7, bd, be, bf, bg, T, q, U, bh int64
	_, _ = bS, cp
	r = 0
	bi = m.G1
	if bi == 2 {
		goto e
	}
	A = l2
	o = 0
	V = r
	i = r
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	B = r
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	c = V
	X = r
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	T = o
	I = i
l:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(B == aw) != 0 {
		goto m
	}
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	q = T
	n = I
a:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(B == 1) != 0 {
		goto p
	}
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	U = q
	L = n
b:
	cE = m.G1
	if cE == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cQ = *(*int64)(unsafe.Add(a, uint32(s)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A = bn
	o = cQ
	V = bp
	i = bo
	goto f
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = bh
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	m.StepsLeft = b
	return 0
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	B = bw
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = W
	X = base.B2i32(uint32(W) < 2)
	goto j
k:
	if X != 0 {
		q = o
		n = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(c) {
		q = o
		n = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = c - 1
	Y = *(*int32)(unsafe.Add(a, uint32(d+u<<2)))
	if 0 <= Y {
		q = o
		n = i
		goto a
	}
	C = 2
	Z = c - C
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(d+Z<<(uint(C)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e+t<<(uint(C)%32)))) = aa
	ab = t - c + 1
	if ab == aa {
		goto t
	}
	O = base.I64_extend_i32_u(Y)
	ac = 2
	ad = c << (uint(ac) % 32)
	ae = c & 1
	af = 0 - c&-2
	z = 0
	v = e + (t<<(uint(ac)%32) - ad)
	D = ab
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 2
	j = e + D<<(uint(E)%32) - 4
	k = ad + j
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(j+u<<(uint(E)%32)))))
	aM = cS<<32 | cT
	aN = base.I64_div_u_s(aM, O)
	P = aM - O*aN
	p = aN
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(p) <= 4294967295 {
		goto w
	}
x:
	aO = p - 1
	aP = P + O
	if uint64(aP) < 4294967296 {
		P = aP
		p = aO
		goto v
	}
	h = aO
y:
	if u == 0 {
		goto z
	}
	aR = 0
	ag = 0
	w = d
	aS = aR
	aT = aR
	l = v
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	aU = aT + h*cW
	aV = 4294967295
	aW = aS + cV - aU&aV
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(aW)
	ah = 4
	ai = l + ah
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 63
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(w+ah))))
	aY = 32
	aZ = h*cY + int64(uint64(aU)>>(uint(aY)%64))
	a0 = cX + aW>>(uint(aX)%64) - aZ&aV
	*(*uint32)(unsafe.Add(a, uint32(ai))) = uint32(a0)
	Q = a0 >> (uint(aX) % 64)
	R = int64(uint64(aZ) >> (uint(aY) % 64))
	aj = 8
	F = ag - 2
	if af != F {
		ag = F
		w = w + aj
		aS = Q
		aT = R
		l = l + aj
		goto A
	}
	if ae == 0 {
		a5 = Q
		a6 = R
		goto B
	}
	a1 = Q
	a2 = R
	ak = 0 - F
C:
	al = ak << 2
	am = j + al
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(al+d))))
	a3 = a2 + h*c0
	a4 = cZ + a1 - a3&4294967295
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(a4)
	a5 = a4 >> 63
	a6 = int64(uint64(a3) >> 32)
B:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	a7 = c1 + (a5 - a6)
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(a7)
	if a7 < 0 {
		goto D
	}
	bf = h
E:
	if uint64(z) < 4294967296 {
		goto F
	}
	T = z
	I = e
	goto l
t:
	U = 0
	L = e
	goto b
w:
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j+Z<<(uint(E)%32)))))
	if uint64(p*cR) <= uint64(cU|P<<32) {
		h = p
		goto y
	}
	goto x
z:
	aQ = 0
	a1 = aQ
	a2 = aQ
	ak = 0
	goto C
D:
	if u == 0 {
		goto G
	}
	an = 0
	ao = an
	a8 = 0
	x = an
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = x + v
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ap = x + d
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(ap))))
	a9 = a8 + c2 + c3
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a9)
	aq = 4
	ar = G + aq
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	ba = 32
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(ap+aq))))
	bb = c4 + int64(uint64(a9)>>(uint(ba)%64)) + c5
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(bb)
	S = int64(uint64(bb) >> (uint(ba) % 64))
	H = ao - 2
	if af != H {
		ao = H
		a8 = S
		x = x + 8
		goto H
	}
	if ae == 0 {
		be = S
		goto I
	}
	bc = S
	as = 0 - H
J:
	at = as << 2
	au = j + at
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(at+d))))
	bd = c6 + bc + c7
	*(*uint32)(unsafe.Add(a, uint32(au))) = uint32(bd)
	be = int64(uint64(bd) >> 32)
I:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bz + base.I32_wrap_i64(be)
	bf = h - 1
	goto E
G:
	bc = 0
	as = 0
	goto J
F:
	bg = bf | z<<32
	av = D - 1
	if av == 0 {
		U = bg
		L = e
		goto b
	}
	z = bg
	v = v - 4
	D = av
	goto u
m:
	ax = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	ay = ax
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	az = ax
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	J = ay
P:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	bU = m.G1
	if bU == 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 1 {
		bh = T
		aK = I
		aL = 0
		goto c
	}
	goto n
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ay = bH
	goto L
U:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + aB
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = J
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + aB
	goto T
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	az = bO
	goto N
O:
	bQ = m.G0
	f = bQ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 162
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16868625
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16885329
	*(*int32)(unsafe.Add(a, uint32(f))) = 16921181
	J = f
	goto P
Q:
	m.StepsLeft = b - 1
	bS = Fn8087(m, 18620688, 16972695, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aC = 0
	b8 = m.G1
	if b8 == 2 {
		goto V
	}
	aD = aC
W:
	cf = m.G1
	if cf == 2 {
		goto X
	}
	aE = aC
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	K = aD
aa:
	co = m.G1
	aF = 0
	if base.B2i32(co == aF)|base.B2i32(aE == aF) != 0 {
		goto ab
	}
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
ae:
	aH = 1
	cC = m.G1
	if cC == aH {
		bh = q
		aK = n
		aL = aH
		goto c
	}
	goto q
V:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aD = ce
	goto W
af:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aG
	goto ae
X:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aE = cl
	goto Y
Z:
	cn = m.G0
	g = cn - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 114
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16868625
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16885329
	*(*int32)(unsafe.Add(a, uint32(g))) = 16919799
	K = g
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = Fn8087(m, 18620688, 16972695, K)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = c
	N = L
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(N)))
	if cF == 0 {
		goto ah
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cG)
d:
	m.StepsLeft = b
	return U
ah:
	aJ = aI - 1
	if aJ != 0 {
		aI = aJ
		N = N + 4
		goto ag
	}
	goto d
	goto d
}
func Fn7643(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, aT, aU, aV, aW, aX, k, aY, aZ, a0, a1, a2, a3, a4, o, i int32
	var I, J, K, L, x, a5, a6, a7, a8, a9, ba, bb, y, bc, bd, N int32
	var O, be, g, h, j, e, bf, bg, bh, bi, t, u, bj, P, Q, bk int32
	var bl, bm, bn, bo, R, bp, bq, v, r, br, bs, bt, bu, bv, bw, bx int32
	var S, by, bz, T, bA, bB, U, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, V, bM, bN, bO, W, bP, p, bQ, bR, X, bS, Y, q, bT, Z int32
	var bU, z, bV, aa, bW, ab, ac, bX, bY, ad, ae, bZ, af, A, b0, ag int32
	var ah, b1, ai, aj, b2, ak, al, b3, am, an, b4, ao, ap, b5, b6, aq int32
	var ar, as, at, au, b7, av, aw, b8, B, ax, b9, ay, ca, az, aA, aB int32
	var aC, cb, aD, b, d, f, cc, cd, ce, aE, w, s, aF, C, aG, cf int32
	var aH, D, aI, E, F, G, H, cg, aJ, ch, ci, aK, aL, aM, aN, aO int32
	var aP, aQ, cj, ck, cl, cm, cn, co, l, cp, cq, cr int32
	var cs, aR, aS, ct int64
	n = 0
	aT = m.G1
	if aT == 2 {
		goto e
	}
	o = l0
	i = l1
	I = n
	J = n
	K = n
	L = n
	x = n
f:
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	y = n
h:
	bc = m.G1
	if bc == 0 {
		goto i
	}
	g = I
	h = J
	j = K
	e = L
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	t = g
	u = h
l:
	bj = m.G1
	P = 0
	if base.B2i32(bj == P)|base.B2i32(y == P) != 0 {
		goto m
	}
	p = t
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	ad = p
	ae = u
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	af = ad
	A = ae
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	ag = af
	ah = A
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	ai = ag
	aj = ah
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	ak = ai
	al = aj
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	am = ak
	an = al
z:
	b4 = m.G1
	if b4 == 0 {
		goto A
	}
	ao = am
	ap = an
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	at = ao
	au = ap
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
	av = at
	aw = au
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	B = av
	ax = aw
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	az = ax
J:
	aA = B
	aB = az
	aC = e
K:
	cb = m.G1
	if cb != 0 {
		goto L
	}
	aD = 2
M:
	b = aA
	d = aD
	f = aC
a:
	cc = m.G1
	if cc == 0 {
		goto N
	}
	E = o
	F = i
	G = f
	H = x
O:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(y == 1) != 0 {
		goto P
	}
b:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
R:
	m.StepsLeft = c
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	o = aY
	i = a4
	I = aZ
	J = a0
	K = a1
	L = a2
	x = a3
	goto f
c:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aQ
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aP
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 28
	m.StepsLeft = c
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	y = bb
	goto h
i:
	bd = m.G0
	N = bd - 16
	m.G0 = N
	O = 10
	be = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	g = 16862844
	h = O
	j = N
	e = be - O
	goto j
k:
	switch e {
	case 0, 20, 53, 70, 79, 87, 102:
		b = g
		d = h
		f = e
		goto a
	default:
		goto b
	case 9:
	case 27:
		ad = g
		ae = h
		goto p
	case 32:
		af = g
		A = h
		goto r
	case 36:
		ag = g
		ah = h
		goto t
	case 42:
		ai = g
		aj = h
		goto v
	case 45, 59, 73, 75, 76, 114, 116, 127, 128, 129, 132, 134:
		ak = g
		al = h
		goto x
	case 98:
		am = g
		an = h
		goto z
	case 113:
		ao = g
		ap = h
		goto B
	case 124:
		at = g
		au = h
		goto D
	case 135:
		av = g
		aw = h
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if bh == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+28)))
	t = o + 364
	u = bi
	goto l
m:
	Q = 0
	bk = m.G1
	if bk == 2 {
		goto S
	}
	v = t
	r = u
T:
	br = m.G1
	if br == 2 {
		goto U
	}
	S = Q
V:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto W
	}
	T = base.B2i32(r == 0)
X:
	if by|T == 0 {
		goto Y
	}
Z:
	bB = m.G1
	U = 0
	if base.B2i32(bB == U)|base.B2i32(S == U) != 0 {
		goto aa
	}
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
ad:
	bE = m.G1
	if bE == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bP = m.G1
	if bP == 1 {
		aK = o
		aL = i
		aM = t
		aN = u
		aO = e
		aP = x
		aQ = 0
		goto c
	}
	p = W
	goto n
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = bp
	r = bq
	goto T
af:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 8
	W = 0
	goto d
U:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto V
W:
	T = Q
	goto X
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if uint32(r) <= uint32(bA) {
		goto ad
	}
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn8019(m, 16848173, 16885245, 310, 16790878)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto af
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = bF + r<<3 - 8
	goto d
o:
	bR = *(*int32)(unsafe.Add(a, uint32(p+4)))
	switch bR - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
	default:
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bX != 15676 {
		goto b
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ac+1))))
	if bY != 15933 {
		goto b
	}
	b = 16913109
	d = 3
	f = e
	goto a
ah:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	Z = bT - 42
	switch Z {
	case 0:
		B = q
		ax = Z
		goto H
	default:
		goto b
	case 19:
		goto ai
	case 22:
		goto aj
	}
ag:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bS - 37
	switch Y {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87:
		b = X
		d = 1
		f = Y
		goto a
	default:
		goto b
	}
aj:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = bW - 43
	switch ab {
	case 0, 2:
		b = q
		d = 2
		f = ab
		goto a
	default:
		goto b
	}
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = bU - 33
	bV = base.B2i32(29 < uint32(z))
	if 29 < uint32(z) {
		goto b
	}
	aa = int32(1) << (uint(z) % 32) & 939524097
	if aa != 0 {
		aA = q
		aB = aa
		aC = bV
		goto K
	}
	goto b
q:
	b = 16916424
	d = 2
	f = e
	goto a
s:
	b = 16791158
	d = A
	f = e
	goto a
u:
	b = 16912201
	d = 8
	f = e
	goto a
w:
	b = 16855421
	d = 5
	f = e
	goto a
y:
	b = 16836799
	d = 9
	f = e
	goto a
A:
	b = 16835561
	d = 3
	f = e
	goto a
C:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	aq = b6 & 4
	if aq != 0 {
		goto ak
	}
	ar = 16926346
al:
	if aq != 0 {
		goto am
	}
	as = 2
an:
	b = ar
	d = as
	f = e
	goto a
ak:
	ar = 16926345
	goto al
am:
	as = 3
	goto an
E:
	b = 16847521
	d = 4
	f = e
	goto a
G:
	b = 16849923
	d = 4
	f = e
	goto a
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ca = base.B2i32(ay != 42)
	if ay != 42 {
		goto b
	}
	az = ca
	goto J
L:
	aD = aB
	goto M
N:
	cd = *(*int32)(unsafe.Add(a, uint32(i+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aE = 0
	w = b
	s = d
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(s) < 8 {
		goto ap
	}
	aF = 8
	cs = *(*int64)(unsafe.Add(a, uint32(w)))
	aR = cs ^ base.I64_extend_i32_u(aE)*72340172838076673
	aS = -9187201950435737472
	if (72340172838076672-aR|aR)&aS == aS {
		w = w + aF
		s = s - aF
		goto ao
	}
aq:
	C = 0
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = C + w
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cf == aE {
		D = aG
		goto as
	}
	aH = C + 1
	if s != aH {
		C = aH
		goto ar
	}
at:
	D = 0
as:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	if D != 0 {
		goto au
	}
	aI = d
av:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ct
	E = o + 264
	F = o + 4
	G = cd
	H = ce
	goto O
ap:
	if s == 0 {
		goto at
	}
	goto aq
au:
	aI = D - b
	goto av
P:
	m.StepsLeft = c - 1
	Fn7501(m, F, E, H, G, 330, j)
	a = m.M
	c = m.StepsLeft
	aJ = 1
	ch = m.G1
	if ch == aJ {
		aK = E
		aL = F
		aM = b
		aN = d
		aO = G
		aP = H
		aQ = aJ
		goto c
	}
	goto b
Q:
	m.G0 = j + 16
	goto R
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, a4, a5, a6, a7, a8, h, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var b, i, e, au, av, S, T, U, V, bi, bj, bk, bl, bm, bn, bo int32
	var v, bp, bq, aw, br, w, c, bs, ax, bt, ay, bu, az, aA, bv, bw int32
	var x, y, z, l, n, bx, aB, by, bz, bA, bB, bC, p, bD, bE, bF int32
	var bG, bH, bI, A, aC, B, W, X, Y, bJ, bK, bL, bM, bN, bO, bP int32
	var aD, bQ, aE, o, aF, bR, bS, Z, aG, aH, C, bT, aI, bU, bV, aJ int32
	var k, bW, bX, bY, bZ, b0, b1, b2, b3, q, b4, b5, b6, aK, b7, g int32
	var b8, aL, b9, r, s, ca, aM, aN, aO, aa, cb, cc, cd, D, E, F int32
	var G, ce, aP, cf, aQ, aR, aS, aT, cg, ab, ac, ad, ae, af, ag, ah int32
	var ai, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, cp, cq, cr, cs, ct int32
	var cu, cv, aW, cw, cx, t, aj, cy, aX, cz, cA, cB, cC, cD, cE, cF int32
	var cG, aY, cH, cI, cJ, cK, cL, cM, cN, ak, al, am, an, ao, ap, aq int32
	var ar, cO, aZ, cP, cQ, cR, cS, cT, cU, cV, a0, cW, cX, cY, cZ, c0 int32
	var c1, c2, a1, c3, c4, u, as, c5, a2, c6, c7, c8, c9, da, db, dc int32
	var dd, a3, de, df, dg, dh, di, dj, dk, H, I, J, K, L, N, O int32
	var P, Q, dl, dm, dn, do, dp, dq, j, dr, ds, dt int32
	var R, du, dv, dw, dx, at int64
	_, _ = cz, c6
	f = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	b = l0
	i = l1
	e = l2
	au = f
	av = f
	S = f
	T = f
	U = f
	V = f
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	v = f
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	w = au
	c = av
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	x = w
	y = S
	z = T
	l = U
	n = V
l:
	bx = m.G1
	aB = 0
	if base.B2i32(bx == aB)|base.B2i32(v == aB) != 0 {
		goto m
	}
	g = x
n:
	b8 = m.G1
	if b8 == 0 {
		goto o
	}
	r = y
	s = z
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	D = b
	E = i
	F = e
	G = r
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aQ = D
	aR = E
	aS = F
	aT = G
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	ab = aQ
	ac = aR
	ad = aS
	ae = g
	af = aT
	ag = s
	ah = l
	ai = n
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
y:
	cN = m.G1
	if cN == 0 {
		goto z
	}
	ak = ab
	al = ac
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
b:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 36
	a8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = a9
	i = bh
	e = ba
	au = bb
	av = bc
	S = bd
	T = be
	U = bf
	V = bg
	goto f
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = P
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 36
	m.StepsLeft = d
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	v = bo
	goto h
i:
	bq = m.G0
	aw = bq - 48
	m.G0 = aw
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(br != 72)
	c = aw
	goto j
k:
	if w != 0 {
		ab = b
		ac = i
		ad = e
		ae = w
		af = S
		ag = T
		ah = U
		ai = V
		goto w
	}
	ax = b + 28
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bt + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	bu = *(*int32)(unsafe.Add(a, uint32(e+8)))
	az = e + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bu - aA
	bv = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aA - bv
	R = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	du = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = du
	x = ay
	y = bw
	z = az
	l = i | 2
	n = c + 16
	goto l
m:
	by = m.G1
	if by == 2 {
		goto D
	}
	A = y
	aC = f
	B = c
	W = x
	X = l
	Y = n
E:
	bJ = m.G1
	if bJ == 2 {
		goto F
	}
	aD = f
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
	o = aC
	aF = f
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
K:
	bT = m.G1
	aI = 0
	if base.B2i32(bT == aI)|base.B2i32(aD == aI) != 0 {
		goto L
	}
	aJ = o
M:
	k = aJ
N:
	bW = m.G1
	if bW == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b7 = m.G1
	if b7 == 1 {
		H = b
		I = i
		J = e
		K = x
		L = y
		N = z
		O = l
		P = n
		Q = 0
		goto a
	}
	g = aK
	goto n
D:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 24
	bC = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = bD
	aC = bG
	B = bI
	W = bH
	X = bE
	Y = bF
	goto E
P:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	aK = 0
	goto c
F:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aD = bP
	goto G
H:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto I
J:
	if aF != 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = bS - Z
	aH = o + Z
	C = (-12 - aH) & 3
	if uint32(aG) < uint32(C) {
		goto d
	}
	if !(uint32(aG-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = C + Z + 32
		k = C + (aH + 12)
		goto N
	}
d:
	goto K
L:
	m.StepsLeft = d - 1
	bU = Fn7452(m, A, 32, 4)
	a = m.M
	d = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto P
	}
	aJ = bU
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(X)
	bX = 83
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bX)
	dv = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dx
	aK = k
	goto c
o:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b+408)))
	r = base.B2i32(aL != b9)
	s = aL
	goto p
q:
	if r == 0 {
		goto Q
	}
	if base.I32_popcnt(i) != 1 {
		ak = b
		al = i
		am = e
		an = g
		ao = r
		ap = s
		aq = l
		ar = n
		goto b
	}
	aa = base.I32_ctz(i) - 2
	if 4 <= uint32(aa) {
		ak = b
		al = aa
		am = e
		an = g
		ao = r
		ap = s
		aq = l
		ar = n
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[109])))
	cc = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	D = cd
	E = cb
	F = cc
	G = g + 16
	goto r
Q:
	at = *(*int64)(unsafe.Add(a, uint32(b+400)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = at
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = aM
	if uint64(at) < 4294967296 {
		goto R
	}
	aN = 2
S:
	if at == 0 {
		goto T
	}
	aO = aN
U:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	aQ = b
	aR = i
	aS = e
	aT = r
	goto u
R:
	aN = 1
	goto S
T:
	aO = aM
	goto U
s:
	m.StepsLeft = d - 1
	Fn7619(m, D, G, E, s, F)
	a = m.M
	d = m.StepsLeft
	aP = 1
	cf = m.G1
	if cf == aP {
		H = D
		I = E
		J = F
		K = g
		L = G
		N = s
		O = l
		P = n
		Q = aP
		goto a
	}
	goto t
v:
	m.G0 = c + 48
	m.StepsLeft = d
	return g
x:
	aU = 0
	ci = m.G1
	if ci == 2 {
		goto V
	}
	aV = aU
W:
	cp = m.G1
	if cp == 2 {
		goto X
	}
	aW = aU
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	aj = aV
aa:
	cy = m.G1
	aX = 0
	if base.B2i32(cy == aX)|base.B2i32(aW == aX) != 0 {
		goto ab
	}
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
ae:
	cM = m.G1
	if cM == 1 {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = 2
		goto a
	}
	goto y
V:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aV = co
	goto W
af:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aY
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aj
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aY
	goto ae
X:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aW = cv
	goto Y
Z:
	cx = m.G0
	t = cx - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4773
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16852753
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(t))) = 16895939
	aj = t
	goto aa
ab:
	m.StepsLeft = d - 1
	cz = Fn8087(m, 18620688, 16972695, aj)
	a = m.M
	d = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aZ = 0
	cP = m.G1
	if cP == 2 {
		goto ag
	}
	a0 = aZ
ah:
	cW = m.G1
	if cW == 2 {
		goto ai
	}
	a1 = aZ
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	as = a0
al:
	c5 = m.G1
	a2 = 0
	if base.B2i32(c5 == a2)|base.B2i32(a1 == a2) != 0 {
		goto am
	}
an:
	c8 = m.G1
	if c8 == 0 {
		goto ao
	}
ap:
	dj = m.G1
	if dj == 1 {
		H = ak
		I = al
		J = am
		K = an
		L = ao
		N = ap
		O = aq
		P = ar
		Q = 3
		goto a
	}
	goto B
ag:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a0 = cV
	goto ah
aq:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + a3
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = as
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a3
	goto ap
ai:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a1 = c2
	goto aj
ak:
	c4 = m.G0
	u = c4 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4793
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16852753
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(u))) = 16945077
	as = u
	goto al
am:
	m.StepsLeft = d - 1
	c6 = Fn8087(m, 18620688, 16972695, as)
	a = m.M
	d = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var j, l, k, s, H, I, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6 int32
	var t, a7, a8, af, ag, b, o, p, a9, ba, ah, bb, ai, u, aj, ak int32
	var bc, bd, be, al, bf, bg, v, w, x, y, z, bh, am, bi, bj, bk int32
	var bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, A, an, J int32
	var K, L, N, O, P, Q, R, bx, by, bz, bA, bB, bC, bD, ao, bE int32
	var ap, n, aq, bF, bG, S, ar, as, B, bH, at, bI, bJ, au, c, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, av, bV, T, bW, C int32
	var D, E, F, G, bX, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, q, U, ce, az, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, ct, aC, aD, aE int32
	var aF, aG, cu, aH, cv, cw, cx, cy, cz, cA, cB, aI, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, cJ, cK, r, V, cL, aK, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, W, X, Y, Z, aa, ab int32
	var c1, c2, c3, c4, c5, c6, h, c7, c8, c9 int32
	var da, db, dc, dd, de, df int64
	_, _ = cf, cM
	i = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = l0
	l = l1
	k = l2
	s = l3
	H = l4
	I = l5
	ac = i
	ad = i
	ae = i
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	t = i
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	b = ac
	o = ad
	p = ae
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = j
	w = l
	x = k
	y = o
	z = p
l:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(t == am) != 0 {
		goto m
	}
	T = x
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	C = v
	D = w
	E = T
	F = y
	G = z
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aC = C
	aD = D
	aE = E
	aF = F
	aG = G
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aR
	l = aZ
	k = aS
	s = aT
	H = aU
	I = aV
	ac = aW
	ad = aX
	ae = aY
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ab
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = d
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto h
i:
	a8 = m.G0
	af = a8 - 48
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	b = af
	o = ag - 89
	p = ag
	goto j
k:
	switch o {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	default:
	}
	if p != 19 {
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 141 {
		aC = j
		aD = l
		aE = k
		aF = o
		aG = p
		goto s
	}
	ah = j + 28
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	u = 8
	aj = l + u
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + (bd - ak)
	be = *(*int32)(unsafe.Add(a, uint32(k+u)))
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - al
	bf = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al - bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aj)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	v = b + 24
	w = b + 16
	x = bg
	y = b + u
	z = ai
	goto l
m:
	bi = m.G1
	if bi == 2 {
		goto x
	}
	A = x
	an = i
	J = z
	K = v
	L = w
	N = y
	O = s
	P = H
	Q = I
	R = i
y:
	bx = m.G1
	if bx == 2 {
		goto z
	}
	ao = i
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	n = an
	aq = i
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ao == at) != 0 {
		goto F
	}
	au = n
G:
	c = au
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		W = v
		X = w
		Y = x
		Z = y
		aa = z
		ab = 0
		goto a
	}
	T = av
	goto n
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bn
	an = bv
	J = bw
	K = bp
	L = bq
	N = br
	O = bs
	P = bt
	Q = bu
	R = bo
	goto y
J:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	av = 0
	goto c
z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	n = ap
	aq = base.B2i32(ap == 0)
	goto C
D:
	if aq != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ar = bG - S
	as = n + S
	B = (-12 - as) & 3
	if uint32(ar) < uint32(B) {
		goto d
	}
	if !(uint32(ar-B) < 44) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = B + S + 44
		c = B + (as + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = d - 1
	bI = Fn7452(m, A, 44, 4)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto J
	}
	au = bI
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(R)
	bL = 96
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	dd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = df
	av = c
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = d
	return T
p:
	aw = 0
	bY = m.G1
	if bY == 2 {
		goto K
	}
	ax = aw
L:
	b5 = m.G1
	if b5 == 2 {
		goto M
	}
	ay = aw
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	U = ax
P:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(ay == az) != 0 {
		goto Q
	}
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
T:
	aB = 1
	cs = m.G1
	if cs == aB {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = aB
		goto a
	}
	goto q
K:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto L
U:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	goto T
M:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto N
O:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5463
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16853230
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(q))) = 16939496
	U = q
	goto P
Q:
	m.StepsLeft = d - 1
	cf = Fn8087(m, 18620688, 16972695, U)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = 0
	cv = m.G1
	if cv == 2 {
		goto V
	}
	aI = aH
W:
	cC = m.G1
	if cC == 2 {
		goto X
	}
	aJ = aH
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	V = aI
aa:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(aJ == aK) != 0 {
		goto ab
	}
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
ae:
	cZ = m.G1
	if cZ == 1 {
		W = aC
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto u
V:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = cB
	goto W
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aL
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aL
	goto ae
X:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = cI
	goto Y
Z:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5464
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16853230
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16885231
	*(*int32)(unsafe.Add(a, uint32(r))) = 16899573
	V = r
	goto aa
ab:
	m.StepsLeft = d - 1
	cM = Fn8087(m, 18620688, 16972695, V)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bi, bj, bk, bl, bm, g, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, e, c, G, H, ab, I, aO, aP, aQ, C, bx, by, bz, bA, bB int32
	var bC, bD, h, bE, bF, aR, aS, bG, d, J, K, bH, aT, bI, aU, bJ int32
	var bK, bL, bM, bN, f, ac, i, bO, ad, aV, aW, aX, L, aY, bP, aZ int32
	var aw, a0, bQ, ax, bR, N, O, ae, P, Q, bS, a1, bT, bU, R, ay int32
	var az, a2, S, bV, T, af, D, bW, bX, bY, bZ, E, b0, a3, b1, b2 int32
	var y, b3, b4, b5, b6, ag, ah, ai, aj, b7, b8, ak, al, k, U, V int32
	var b9, a4, ca, a5, cb, aA, cc, a6, cd, ce, aB, a7, am, an, ao, aC int32
	var cf, ap, cg, ch, ci, cj, ck, z, cl, cm, cn, co, cp, cq, cr, aq int32
	var aD, aE, aF, aG, a8, aH, cs, ct, cu, cv, cw, cx, cy, a9, cz, ba int32
	var A, bb, cA, cB, aI, bc, bd, ar, cC, be, cD, cE, bf, w, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, B, cN, cO, cP, bg, cQ, aJ, cR, x, W int32
	var X, Y, Z, as, at, au, cS, cT, cU, cV, av, cW, bh, cX, cY, aa int32
	var cZ, c0, c1, aK, aL, aM, aN, c2, c3, c4, l, n, o, p, q, r int32
	var s, t, u, v, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	var de, df, dg, dh int64
	F = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	e = l0
	c = l1
	G = l2
	H = l3
	ab = l4
	I = l5
	aO = F
	aP = F
	aQ = F
	C = F
h:
	bx = m.G1
	if bx == 2 {
		goto i
	}
	h = F
j:
	bE = m.G1
	if bE == 0 {
		goto k
	}
	d = aO
	J = aP
	K = aQ
l:
	bH = m.G1
	if K != 0 {
		goto m
	}
	aT = 1
n:
	if aT != 0 {
		goto o
	}
	x = c
	W = G
	X = H
	Y = ab
	Z = I
	as = J
	at = K
	au = C
p:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 6) != 0 {
		goto q
	}
r:
	cU = m.G1
	if cU == 0 {
		goto s
	}
	av = e
t:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 7) != 0 {
		goto u
	}
	aa = Z
v:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	aK = av
	aL = x
	aM = W
	aN = X
x:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 8) != 0 {
		goto y
	}
b:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	br = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bn
	c = bw
	G = bo
	H = bp
	ab = bq
	I = br
	aO = bs
	aP = bt
	aQ = bu
	C = bv
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = v
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = u
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 40
	m.StepsLeft = b
	return
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto j
k:
	bF = m.G0
	aR = bF - 32
	m.G0 = aR
	aS = c + 196
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	d = aR
	J = aS
	K = base.B2i32(bG != 165)
	goto l
m:
	aT = bH
	goto n
o:
	bI = m.G1
	aU = 0
	if base.B2i32(bI == aU)|base.B2i32(h == aU) != 0 {
		goto B
	}
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	f = ab
	ac = J
	i = K
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	N = G
	O = H
	ae = I
	P = ac
	Q = C
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	R = N
	ay = O
	az = ae
	a2 = P
	S = Q
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	T = ay
	af = az
	D = a2
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	E = af
Q:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	y = T
S:
	b3 = m.G1
	if b3 == 0 {
		goto T
	}
	ag = R
	ah = y
	ai = D
	aj = S
U:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	ak = ag
	al = ah
	k = E
	U = ai
	V = aj
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	am = c
	an = ak
	ao = al
	aC = f
Y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	aJ = k
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	x = am
	W = an
	X = ao
	Y = aC
	Z = aJ
	as = U
	at = i
	au = V
	goto p
B:
	m.StepsLeft = b - 1
	Fn7641(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		l = e
		n = c
		o = G
		p = H
		q = ab
		r = I
		s = J
		t = K
		u = C
		v = 0
		goto a
	}
	goto C
D:
	bL = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	bN = *(*int32)(unsafe.Add(a, uint32(c+188)))
	f = bN
	ac = base.B2i32(bM != 3)
	i = bL
	goto E
F:
	if ac != 0 {
		R = G
		ay = H
		az = I
		a2 = ac
		S = C
		goto K
	}
	ad = 0
	aV = c + 288
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 19
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if L == 0 {
		ax = aX
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(L+30))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L+28))))
	if bP&1 == 0 {
		goto ae
	}
	aZ = 1
	if aY&aZ == 0 {
		ad = aZ
		aV = L
		goto ac
	}
	aw = 0
	a0 = 8
	bQ = base.B2i32(ad&1 == aw)
	if ad&1 == aw {
		ak = a0
		al = bQ
		k = aw
		U = ad
		V = C
		goto c
	}
	ax = a0
d:
	bR = *(*int32)(unsafe.Add(a, uint32(c+172)))
	N = ax
	O = c + 4
	ae = c + 276
	P = f - bR
	Q = i - f
	goto G
ae:
	if aY&1 == 0 {
		aW = L
		goto ad
	}
	ax = aX
	goto d
H:
	m.StepsLeft = b - 1
	Fn7497(m, O, ae, P, Q, N)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	bT = m.G1
	if bT == a1 {
		l = e
		n = c
		o = N
		p = O
		q = f
		r = ae
		s = P
		t = i
		u = Q
		v = a1
		goto a
	}
	goto I
J:
	ak = N
	al = O
	k = 0
	U = P
	V = Q
	goto c
L:
	T = ay & 4
	af = (az + 1) & 65535
	D = d + 24
	goto M
N:
	m.StepsLeft = b - 1
	Fn7676(m, D, c, R, T, 101, af)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = af
		s = D
		t = i
		u = S
		v = 2
		goto a
	}
	goto O
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = bZ
	goto Q
R:
	a3 = 1
	m.StepsLeft = b - 1
	b1 = Fn7732(m, c, E, a3)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == a3 {
		l = e
		n = c
		o = R
		p = T
		q = f
		r = E
		s = D
		t = i
		u = S
		v = 3
		goto a
	}
	y = b1
	goto S
T:
	b4 = base.B2i32(y == 0)
	if y == 0 {
		ak = b4
		al = y
		k = E
		U = D
		V = S
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b6 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ag = c + 4
	ah = b6
	ai = c + 276
	aj = b5
	goto U
V:
	m.StepsLeft = b - 1
	Fn7497(m, ag, ai, aj, ah, 295)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		l = e
		n = c
		o = ag
		p = ah
		q = f
		r = E
		s = ai
		t = i
		u = aj
		v = 4
		goto a
	}
	goto W
X:
	a4 = c + 28
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = ca + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	cb = *(*int32)(unsafe.Add(a, uint32(c+172)))
	aA = f - cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto af
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = i - f
	a7 = cd + (ce - aA)
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	de = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = df
	am = cc
	an = a5
	ao = d + 8
	aC = aB
	goto Y
af:
	a6 = i - f
	aB = a6
	a7 = a6
	goto ag
Z:
	ap = 0
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	aq = am
	aD = an
	aE = ao
	aF = d
	aG = k
	a8 = ap
	aH = ap
ai:
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	a9 = ap
ak:
	cz = m.G1
	if cz == 0 {
		goto al
	}
	A = a8
	bb = ap
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
ao:
	cC = m.G1
	be = 0
	if base.B2i32(cC == be)|base.B2i32(a9 == be) != 0 {
		goto ap
	}
	bf = A
aq:
	w = bf
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cQ = m.G1
	if cQ == 1 {
		l = e
		n = am
		o = an
		p = ao
		q = aC
		r = k
		s = U
		t = i
		u = V
		v = 5
		goto a
	}
	aJ = bg
	goto aa
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 28
	ck = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	co = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = cl
	aD = cr
	aE = cn
	aF = co
	aG = cp
	a8 = cq
	aH = cm
	goto ai
at:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = A
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 28
	bg = 0
	goto e
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a9 = cy
	goto ak
al:
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = ba
	bb = base.B2i32(ba == 0)
	goto am
an:
	if bb != 0 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bc = cB - aI
	bd = A + aI
	ar = (-12 - bd) & 3
	if uint32(bc) < uint32(ar) {
		goto f
	}
	if !(uint32(bc-ar) < 28) {
		*(*int32)(unsafe.Add(a, uint32(A+8))) = ar + aI + 28
		w = ar + (bd + 12)
		goto ar
	}
f:
	goto ao
ap:
	m.StepsLeft = b - 1
	cD = Fn7452(m, aq, 28, 4)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto at
	}
	bf = cD
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aD
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(aH)
	cG = 140
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(cG)
	dg = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dh
	bg = w
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	goto b
q:
	m.StepsLeft = b - 1
	Fn7676(m, e, x, W, X, Y, Z)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		l = e
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 6
		goto a
	}
	goto r
s:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	av = cV
	goto t
u:
	bh = 1
	m.StepsLeft = b - 1
	cX = Fn7732(m, x, av, bh)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bh {
		l = av
		n = x
		o = W
		p = X
		q = Y
		r = Z
		s = as
		t = at
		u = au
		v = 7
		goto a
	}
	aa = cX
	goto v
w:
	if aa == 0 {
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	aK = x + 4
	aL = x + 276
	aM = c0
	aN = c1
	goto x
y:
	m.StepsLeft = b - 1
	Fn7497(m, aK, aL, aM, aN, 295)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = aK
		n = aL
		o = aM
		p = aN
		q = Y
		r = aa
		s = as
		t = at
		u = au
		v = 8
		goto a
	}
	goto b
z:
	m.G0 = d + 32
	goto A
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dQ, dR, dS, dT, dU, u, dV, dW, dX, dY, dZ, d0, d1, d2, X int32
	var H, e, p, b3, b4, b5, b6, d3, d4, d5, d6, d7, d8, d9, c, ea int32
	var eb, I, B, aP, ec, aQ, ed, C, x, ee, b7, aR, ef, eg, eh, ei int32
	var ej, b8, ek, el, aS, aT, em, en, eo, ep, eq, er, es, aU, et, b9 int32
	var eu, ev, J, ew, ex, ey, ca, ez, cb, eA, cc, cd, eB, eC, eD, eE int32
	var eF, eG, ce, eH, eI, eJ, cf, eK, K, eL, eM, Y, Z, eN, cg, eO int32
	var eP, eQ, eR, eS, aa, eT, eU, eV, eW, aV, ab, ac, ch, eX, eY, eZ int32
	var e0, e1, e2, e3, aW, e4, e5, ci, L, e6, cj, e7, e8, aX, e9, aY int32
	var fa, aZ, fb, fc, ck, fd, cl, cm, fe, ff, fg, fh, fi, fj, ad, fk int32
	var fl, fm, cn, co, fn, a0, fo, y, r, a1, fp, fq, fr, f, fs, ft int32
	var N, cp, fu, a2, fv, fw, fx, fy, fz, cq, fA, fB, a3, cr, fC, a4 int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, cs, fL, fM, a5, fN, ct, fO, fP int32
	var a6, fQ, fR, fS, fT, fU, fV, cu, fW, fX, fY, cv, fZ, a7, f0, a8 int32
	var f1, f2, f3, ae, f4, cw, f5, f6, f7, f8, f9, cx, ga, gb, af, cy int32
	var gc, a9, gd, ge, gf, gg, gh, gi, gj, gk, cz, gl, gm, ba, gn, cA int32
	var cB, cC, gp, gq, cD, gr, gs, gt, gu, gv, gw, cE, gx, gy, gz, cF int32
	var gA, cG, cH, ag, gB, gC, gD, ah, q, gE, cI, gF, gG, gH, gI, gJ int32
	var ai, gK, gL, gM, gN, aj, bb, bc, cJ, gO, gP, gQ, gR, gS, gT, gU int32
	var cK, gV, gW, bd, gX, cL, gY, gZ, cM, g0, g1, g2, g3, g4, g5, g6 int32
	var ak, g7, g8, g9, cN, ha, v, hb, hc, z, d, hd, he, al, hf, cO int32
	var hg, hh, hi, hj, hk, be, hl, hm, hn, bf, bg, cP, ho, hp, hq, hr int32
	var hs, ht, hu, bh, hv, hw, O, hx, am, an, hy, cQ, hz, hA, cR, hB int32
	var ao, hC, bi, hD, hE, cS, hF, cT, cU, hG, hH, hI, hJ, hK, hL, bj int32
	var hM, hN, hO, cV, hP, A, hQ, hR, cW, hS, hT, ap, P, D, hU, cX int32
	var hV, hW, hX, hY, hZ, aq, h0, h1, h2, h3, ar, bk, bl, cY, h4, h5 int32
	var h6, h7, h8, h9, ia, cZ, ib, ic, bm, id, c0, ie, ig, c1, ih, ii int32
	var ij, ik, il, im, in, as, io, ip, iq, c2, ir, Q, is, it, iu, at int32
	var iv, iw, ix, iy, iz, iA, bn, iB, iC, iD, au, bo, av, iE, iF, iG int32
	var iH, iI, iJ, iK, bp, iL, c3, iM, iN, iO, c4, iP, iQ, c5, iR, iS int32
	var iT, iU, iV, iW, bq, iX, iY, iZ, c6, i0, c7, i1, aw, c8, br, bs int32
	var i2, i3, ax, i4, c9, i5, i6, i7, i8, i9, bt, ja, jb, jc, bu, bv int32
	var da, jd, je, jf, jg, jh, ji, jj, bw, jk, jl, R, jm, ay, az, jn int32
	var db, jo, jp, dc, jq, aA, jr, bx, js, jt, dd, ju, de, df, jv, jw int32
	var jx, jy, jz, jA, by, jB, jC, jD, dg, jE, bz, jF, S, dh, T, bA int32
	var jG, jH, E, jI, di, jJ, jK, jL, jM, jN, bB, jO, jP, jQ, bC, bD int32
	var dj, jR, jS, jT, jU, jV, jW, jX, bE, jY, jZ, U, j0, aB, aC, j1 int32
	var dk, j2, j3, dl, j4, aD, j5, bF, j6, j7, dm, j8, dn, do, j9, ka int32
	var kb, kc, kd, ke, bG, kf, kg, kh, dp, ki, F, kj, kk, kl, aE, km int32
	var dq, kn, ko, kp, kq, kr, bH, ks, kt, ku, aF, bI, aG, kv, kw, kx int32
	var ky, kz, kA, kB, bJ, kC, dr, kD, kE, kF, ds, kG, kH, dt, kI, kJ int32
	var kK, kL, kM, kN, bK, kO, kP, kQ, du, kR, dv, kS, aH, dw, bL, bM int32
	var kT, kU, aI, kV, dx, kW, kX, kY, kZ, k0, bN, k1, k2, k3, bO, bP int32
	var dy, k4, k5, k6, k7, k8, k9, la, bQ, lb, lc, V, ld, aJ, aK, le int32
	var dz, lf, lg, dA, lh, aL, li, bR, lj, lk, dB, ll, dC, dD, lm, ln int32
	var lo, lp, lq, lr, bS, ls, lt, lu, dE, lv, bT, lw, bU, dF, dG, bV int32
	var lx, ly, bW, lz, dH, lA, lB, lC, lD, lE, bX, lF, lG, lH, bY, bZ int32
	var dI, lI, lJ, lK, lL, lM, lN, lO, b0, lP, lQ, W, lR, aM, aN, lS int32
	var dJ, lT, lU, dK, lV, aO, lW, b1, lX, lY, dL, lZ, dM, dN, l4, l5 int32
	var l6, l7, l8, l9, b2, ma, mb, mc, dO, md, dP, s, t, me, g, h int32
	var i, j, k, l, n, o, mf, mg, mh, mi, mj, mk, w, ml, mm, mn int32
	_, _ = iO, kF
	G = 0
	dQ = m.G1
	if dQ == 2 {
		goto z
	}
	X = l0
	H = l1
	e = l2
	p = l3
	b3 = G
	b4 = G
	b5 = G
	b6 = G
A:
	d3 = m.G1
	if d3 == 2 {
		goto B
	}
	c = G
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	I = b3
	B = b4
	aP = b5
E:
	ec = m.G1
	if ec == 0 {
		goto F
	}
	C = aP
	x = b6
G:
	ee = m.G1
	b7 = 0
	if base.B2i32(ee == b7)|base.B2i32(c == b7) != 0 {
		goto H
	}
	K = I
I:
	eL = m.G1
	if eL == 0 {
		goto J
	}
	Y = H
	Z = B
K:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 1) != 0 {
		goto L
	}
	a0 = K
M:
	fo = m.G1
	if fo == 0 {
		s = a0
		t = Z
		goto b
	}
	y = Y
	r = a0
	a1 = Z
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 2) != 0 {
		goto O
	}
	f = C
P:
	fs = m.G1
	ft = m.G1
	if ft != 0 {
		goto Q
	}
	N = base.B2i32(f != 2)
R:
	if N != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	a8 = N
V:
	f1 = m.G1
	if f1 == 0 {
		goto W
	}
	ae = y
X:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 4) != 0 {
		goto Y
	}
	cG = a8
Z:
	cH = ae
	ag = cG
aa:
	gB = m.G1
	if gB == 0 {
		goto ab
	}
	ah = cH
	q = x
ac:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(c == 5) != 0 {
		goto ad
	}
	v = ah
ae:
	hb = m.G1
	if hb == 0 {
		goto af
	}
	z = r
	d = ag
ag:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	al = z
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	A = al
ak:
	hQ = m.G1
	if hQ == 0 {
		goto al
	}
	ap = v
	P = e
	D = p
am:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	Q = ap
ao:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	at = P
aq:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
	c7 = Q
as:
	i1 = m.G1
	if i1 == 0 {
		s = A
		t = d
		goto b
	}
	aw = c7
	c8 = at
	br = D
	bs = A
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	ax = c8
av:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	bz = bs
ax:
	jF = m.G1
	if jF == 0 {
		s = bz
		t = d
		goto b
	}
	S = aw
	dh = ax
	T = br
	bA = bz
ay:
	jG = m.G1
	if jG == 0 {
		goto az
	}
	E = dh
aA:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(c == 11) != 0 {
		goto aB
	}
	F = bA
aC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aE = S
aE:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	dv = aE
aG:
	kS = m.G1
	if kS == 0 {
		s = F
		t = d
		goto b
	}
	aH = dv
	dw = E
	bL = T
	bM = F
aH:
	kT = m.G1
	if kT == 0 {
		goto aI
	}
	aI = dw
aJ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	bT = bM
aL:
	lw = m.G1
	if lw == 0 {
		s = bT
		t = d
		goto b
	}
	bU = aH
	dF = aI
	dG = bL
	bV = bT
aM:
	lx = m.G1
	if lx == 0 {
		goto aN
	}
	bW = dF
aO:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	dP = bV
aQ:
	s = dP
	t = d
b:
	me = m.G1
	if me == 0 {
		goto aR
	}
aS:
	m.StepsLeft = b
	return
z:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 32
	dU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(u)))
	dW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	X = dV
	H = d2
	e = dW
	p = dX
	b3 = dY
	b4 = dZ
	b5 = d0
	b6 = d1
	goto A
a:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = o
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 32
	m.StepsLeft = b
	return
B:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	c = d9
	goto C
D:
	eb = *(*int32)(unsafe.Add(a, uint32(H+276)))
	I = 2
	B = 0
	aP = base.B2i32(eb == 0)
	goto E
F:
	if aP != 0 {
		s = I
		t = B
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+46))))
	ed = base.B2i32(aQ == 0)
	if aQ == 0 {
		s = I
		t = B
		goto b
	}
	C = aQ
	x = ed
	goto G
H:
	aR = 0
	ef = m.G1
	if ef == 2 {
		goto aT
	}
	aS = aR
	aT = aR
aU:
	em = m.G1
	if em == 2 {
		goto aV
	}
	aU = aR
aW:
	et = m.G1
	b9 = 0
	if base.B2i32(et == b9)|base.B2i32(aU == b9) != 0 {
		goto aX
	}
	J = aS
aY:
	ew = m.G1
	if ew == 0 {
		goto aZ
	}
a0:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aU == 1) != 0 {
		goto a1
	}
	cb = aT
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eK = m.G1
	if eK == 1 {
		g = H
		h = e
		i = p
		j = I
		k = B
		l = C
		n = x
		o = 0
		goto a
	}
	K = cf
	goto I
aT:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 8
	ej = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b8)))
	el = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aS = ek
	aT = el
	goto aU
d:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = cd
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cc
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	cf = 0
	goto c
aV:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aU = es
	goto aW
aX:
	m.StepsLeft = b - 1
	eu = Fn2867(m, 12)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		cc = aS
		cd = 0
		goto d
	}
	J = eu
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(J))) = 4398046511104
	goto a0
a1:
	m.StepsLeft = b - 1
	ey = Fn2867(m, 1024)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ez = m.G1
	if ez == ca {
		cc = J
		cd = ca
		goto d
	}
	cb = ey
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cb
	cf = J
	goto c
J:
	if K != 0 {
		y = H
		r = K
		a1 = B
		goto N
	}
	eM = *(*int32)(unsafe.Add(a, _consts[110]))
	Y = eM
	Z = 1
	goto K
L:
	cg = 0
	eO = m.G1
	if eO == 2 {
		goto a4
	}
	aV = Y
	ab = 16778904
	ac = 25
	ch = cg
a5:
	eX = m.G1
	if eX == 2 {
		goto a6
	}
	aW = cg
a7:
	e4 = m.G1
	if e4 == 0 {
		goto a8
	}
	L = ch
a9:
	e6 = m.G1
	cj = 0
	if base.B2i32(e6 == cj)|base.B2i32(aW == cj) != 0 {
		goto ba
	}
	aX = ab
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	aY = aX
bd:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aW == 1) != 0 {
		goto be
	}
	ck = ac
bf:
	fd = m.G1
	if fd == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	co = 1
	fn = m.G1
	if fn == co {
		g = Y
		h = e
		i = p
		j = K
		k = Z
		l = C
		n = x
		o = co
		goto a
	}
	a0 = cn
	goto M
a4:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aV = eT
	ab = eW
	ac = eU
	ch = eV
	goto a5
f:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cm
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = L
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 16
	cn = 0
	goto e
a6:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aW = e3
	goto a7
a8:
	e5 = m.G0
	ci = e5 - 16
	m.G0 = ci
	L = ci
	goto a9
ba:
	m.StepsLeft = b - 1
	e7 = Fn5817(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		cl = ab
		cm = 0
		goto f
	}
	aX = e7
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aX
	aY = L + 12
	goto bd
be:
	aZ = 1
	m.StepsLeft = b - 1
	fb = Fn4361(m, aZ, aY, aV)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == aZ {
		cl = aY
		cm = aZ
		goto f
	}
	ck = fb
	goto bf
bg:
	m.G0 = L + 16
	cn = ck
	goto e
O:
	m.StepsLeft = b - 1
	fq = Fn7512(m, y, r, C)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = y
		h = e
		i = p
		j = r
		k = a1
		l = C
		n = x
		o = 2
		goto a
	}
	f = fq
	goto P
Q:
	N = a1
	goto R
S:
	cp = fs
	goto T
U:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(c == 3) != 0 {
		goto bh
	}
	a7 = N
bi:
	f0 = m.G1
	if f0 == 0 {
		cH = y
		ag = a7
		goto aa
	}
	a8 = a7
	goto V
bh:
	a2 = 0
	fv = m.G1
	if fv == 2 {
		goto bj
	}
	a3 = a2
	cr = a2
bk:
	fC = m.G1
	if fC != 0 {
		goto bl
	}
	a4 = 0
bm:
	fD = m.G1
	fE = m.G1
	if fE == 2 {
		goto bn
	}
	cs = a2
bo:
	if base.B2i32(fD == 0)|base.B2i32(cs == 0) != 0 {
		goto bp
	}
	a5 = a3
bq:
	fN = m.G1
	if fN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fZ = m.G1
	if fZ == 1 {
		g = y
		h = e
		i = p
		j = r
		k = N
		l = f
		n = x
		o = 3
		goto a
	}
	a7 = cv
	goto bi
bj:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cq)))
	fB = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	a3 = fB
	cr = fA
	goto bk
bs:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = a3
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 8
	cv = 0
	goto g
bl:
	a4 = cr
	goto bm
bn:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cs = fK
	goto bo
bp:
	m.StepsLeft = b - 1
	fL = Fn1889(m)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bs
	}
	a5 = fL
	goto bq
br:
	if a5 < 0 {
		a6 = a4
		goto h
	}
	ct = a5 & 16777215
	fO = *(*int32)(unsafe.Add(a, _consts[22]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[23])))
	a6 = fP
h:
	cv = a6
	goto g
W:
	f2 = *(*int32)(unsafe.Add(a, uint32(y+336)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	ae = f3
	goto X
Y:
	cw = 0
	f5 = m.G1
	if f5 == 2 {
		goto bt
	}
	af = ae
	cy = cw
bu:
	gc = m.G1
	if gc != 0 {
		goto bv
	}
	a9 = 0
bw:
	gd = m.G1
	ge = m.G1
	if ge == 2 {
		goto bx
	}
	cz = cw
by:
	if base.B2i32(gd == 0)|base.B2i32(cz == 0) != 0 {
		goto bz
	}
	ba = af
bA:
	gn = m.G1
	if gn == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gA = m.G1
	if gA == 1 {
		g = ae
		h = e
		i = p
		j = r
		k = a8
		l = f
		n = x
		o = 4
		goto a
	}
	cG = cF
	goto Z
bC:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = af
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = a9
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	cF = 0
	goto i
bt:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cx)))
	gb = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	af = ga
	cy = gb
	goto bu
bv:
	a9 = cy
	goto bw
bx:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cz = gk
	goto by
bz:
	m.StepsLeft = b - 1
	gl = Fn1844(m, af)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bC
	}
	ba = gl
	goto bA
bB:
	cA = 0
	if cA < ba {
		goto bD
	}
	cB = cA
bE:
	cC = cB & 16777215
	gp = *(*int32)(unsafe.Add(a, _consts[22]))
	if cC < gp {
		goto bF
	}
	cD = a9
bG:
	cF = cD
	goto i
bD:
	cB = ba
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[23])))
	cD = gq
	goto bG
ab:
	gC = *(*int32)(unsafe.Add(a, uint32(r+8)))
	gD = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = gC
	q = gD
	goto ac
ad:
	cI = 0
	gF = m.G1
	if gF == 2 {
		goto bH
	}
	aj = ah
	bb = q
	bc = ag
	cJ = cI
bI:
	gO = m.G1
	if gO == 2 {
		goto bJ
	}
	cK = cI
bK:
	gV = m.G1
	if gV == 0 {
		goto bL
	}
	bd = cJ
bM:
	gX = m.G1
	cL = 0
	if base.B2i32(gX == cL)|base.B2i32(cK == cL) != 0 {
		goto bN
	}
	cM = aj
bO:
	g0 = m.G1
	if g0 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ha = m.G1
	if ha == 1 {
		g = ah
		h = e
		i = p
		j = r
		k = ag
		l = f
		n = q
		o = 5
		goto a
	}
	v = cN
	goto ae
bH:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 16
	gJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(ai)))
	gL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = gK
	bb = gL
	bc = gM
	cJ = gN
	goto bI
bQ:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bd
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 16
	cN = 0
	goto j
bJ:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cK = gU
	goto bK
bL:
	gW = *(*int32)(unsafe.Add(a, _consts[38]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn5801(m, bd, aj, bb, bc)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bQ
	}
	cM = gY
	goto bO
bP:
	cN = cM
	goto j
af:
	hc = *(*int32)(unsafe.Add(a, uint32(r+8)))
	m.StepsLeft = b - 1
	Fn2888(m, hc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2888(m, r)
	a = m.M
	b = m.StepsLeft
	z = 2
	d = 1
	goto ag
ah:
	switch f {
	case 0:
	case 1:
		aw = v
		c8 = e
		br = p
		bs = z
		goto at
	case 2:
		S = v
		dh = e
		T = p
		bA = z
		goto ay
	case 3:
		aH = v
		dw = e
		bL = p
		bM = z
		goto aH
	case 4:
		bU = v
		dF = e
		dG = p
		bV = z
		goto aM
	default:
		s = z
		t = d
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[111]))
	al = he
	goto ai
aj:
	cO = 0
	hg = m.G1
	if hg == 2 {
		goto bR
	}
	bf = al
	bg = v
	cP = cO
bS:
	ho = m.G1
	if ho == 2 {
		goto bT
	}
	bh = cO
bU:
	hv = m.G1
	if hv == 0 {
		goto bV
	}
	am = bg
	an = cP
bW:
	hy = m.G1
	cQ = 0
	if base.B2i32(hy == cQ)|base.B2i32(bh == cQ) != 0 {
		goto bX
	}
	cR = am
bY:
	hB = m.G1
	if hB != 0 {
		goto bZ
	}
	ao = an + 8
b0:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bh == 1) != 0 {
		goto b1
	}
	cS = ao
b2:
	hF = m.G1
	if hF == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hP = m.G1
	if hP == 1 {
		g = v
		h = e
		i = p
		j = al
		k = d
		l = f
		n = q
		o = 6
		goto a
	}
	A = cV
	goto ak
bR:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(be)))
	hm = *(*int32)(unsafe.Add(a, uint32(be)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = hl
	bg = hn
	cP = hm
	goto bS
l:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cU
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = an
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 12
	cV = 0
	goto k
bT:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bh = hu
	goto bU
bV:
	hw = m.G0
	O = hw - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bg
	hx = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hx
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hz = Fn5880(m, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		cT = am
		cU = 0
		goto l
	}
	cR = hz
	goto bY
bZ:
	ao = cR
	goto b0
b1:
	bi = 1
	m.StepsLeft = b - 1
	hD = Fn4361(m, bi, ao, bf)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == bi {
		cT = ao
		cU = bi
		goto l
	}
	cS = hD
	goto b2
b3:
	m.G0 = an + 16
	cV = cS
	goto k
al:
	if p == 0 {
		goto b4
	}
	cW = p
b5:
	hS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	hT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ap = hS
	P = hT
	D = cW
	goto am
b4:
	hR = *(*int32)(unsafe.Add(a, _consts[112]))
	cW = hR
	goto b5
an:
	cX = 0
	hV = m.G1
	if hV == 2 {
		goto b6
	}
	ar = ap
	bk = P
	bl = D
	cY = cX
b7:
	h4 = m.G1
	if h4 == 2 {
		goto b8
	}
	cZ = cX
b9:
	ib = m.G1
	if ib == 0 {
		goto ca
	}
	bm = cY
cb:
	id = m.G1
	c0 = 0
	if base.B2i32(id == c0)|base.B2i32(cZ == c0) != 0 {
		goto cc
	}
	c1 = ar
cd:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = m.G1
	if ir == 1 {
		g = ap
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 7
		goto a
	}
	Q = c2
	goto ao
b6:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 16
	hZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = h0
	bk = h1
	bl = h2
	cY = h3
	goto b7
cf:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bm
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	c2 = 0
	goto m
b8:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	cZ = ia
	goto b9
ca:
	ic = *(*int32)(unsafe.Add(a, _consts[38]))
	bm = ic
	goto cb
cc:
	m.StepsLeft = b - 1
	ie = Fn5801(m, bm, ar, bk, bl)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cf
	}
	c1 = ie
	goto cd
ce:
	c2 = c1
	goto m
ap:
	m.StepsLeft = b - 1
	it = Fn6212(m, 16841526, 5)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		g = Q
		h = P
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 8
		goto a
	}
	at = it
	goto aq
ar:
	iw = m.G1
	if iw == 2 {
		goto cg
	}
	au = A
	bo = at
	av = Q
ch:
	iE = m.G1
	if iE == 2 {
		goto ci
	}
	bp = 0
cj:
	iL = m.G1
	c3 = 0
	if base.B2i32(iL == c3)|base.B2i32(bp == c3) != 0 {
		goto ck
	}
cl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bp == 1) != 0 {
		goto cm
	}
cn:
	iQ = m.G1
	if iQ == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i0 = m.G1
	if i0 == 1 {
		g = Q
		h = at
		i = D
		j = A
		k = d
		l = f
		n = q
		o = 9
		goto a
	}
	c7 = c6
	goto as
cg:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bn)))
	iC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = iB
	bo = iC
	av = iD
	goto ch
o:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = c5
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = av
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 12
	c6 = 0
	goto n
ci:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bp = iK
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn6772(m, au)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		c5 = 0
		goto o
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	iO = Fn6775(m, au, bo, av)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iP = m.G1
	if iP == c4 {
		c5 = c4
		goto o
	}
	goto cn
co:
	c6 = av
	goto n
au:
	i3 = *(*int32)(unsafe.Add(a, _consts[53]))
	ax = i3
	goto av
aw:
	c9 = 0
	i5 = m.G1
	if i5 == 2 {
		goto cp
	}
	bu = ax
	bv = aw
	da = c9
cq:
	jd = m.G1
	if jd == 2 {
		goto cr
	}
	bw = c9
cs:
	jk = m.G1
	if jk == 0 {
		goto ct
	}
	ay = bv
	az = da
cu:
	jn = m.G1
	db = 0
	if base.B2i32(jn == db)|base.B2i32(bw == db) != 0 {
		goto cv
	}
	dc = ay
cw:
	jq = m.G1
	if jq != 0 {
		goto cx
	}
	aA = az + 8
cy:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(bw == 1) != 0 {
		goto cz
	}
	dd = aA
cA:
	ju = m.G1
	if ju == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jE = m.G1
	if jE == 1 {
		g = aw
		h = ax
		i = br
		j = bs
		k = d
		l = f
		n = q
		o = 10
		goto a
	}
	bz = dg
	goto ax
cp:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 12
	i9 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(bt)))
	jb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ja
	bv = jc
	da = jb
	goto cq
q:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = df
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = az
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 12
	dg = 0
	goto p
cr:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	bw = jj
	goto cs
ct:
	jl = m.G0
	R = jl - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bv
	jm = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jm
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jo = Fn5880(m, ay)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		de = ay
		df = 0
		goto q
	}
	dc = jo
	goto cw
cx:
	aA = dc
	goto cy
cz:
	bx = 1
	m.StepsLeft = b - 1
	js = Fn4361(m, bx, aA, bu)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == bx {
		de = aA
		df = bx
		goto q
	}
	dd = js
	goto cA
cB:
	m.G0 = az + 16
	dg = dd
	goto p
az:
	jH = *(*int32)(unsafe.Add(a, _consts[113]))
	E = jH
	goto aA
aB:
	di = 0
	jJ = m.G1
	if jJ == 2 {
		goto cC
	}
	bC = E
	bD = S
	dj = di
cD:
	jR = m.G1
	if jR == 2 {
		goto cE
	}
	bE = di
cF:
	jY = m.G1
	if jY == 0 {
		goto cG
	}
	aB = bD
	aC = dj
cH:
	j1 = m.G1
	dk = 0
	if base.B2i32(j1 == dk)|base.B2i32(bE == dk) != 0 {
		goto cI
	}
	dl = aB
cJ:
	j4 = m.G1
	if j4 != 0 {
		goto cK
	}
	aD = aC + 8
cL:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(bE == 1) != 0 {
		goto cM
	}
	dm = aD
cN:
	j8 = m.G1
	if j8 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ki = m.G1
	if ki == 1 {
		g = S
		h = E
		i = T
		j = bA
		k = d
		l = f
		n = q
		o = 11
		goto a
	}
	F = dp
	goto aC
cC:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 12
	jN = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	jP = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = jO
	bD = jQ
	dj = jP
	goto cD
s:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = do
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aC
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	dp = 0
	goto r
cE:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	bE = jX
	goto cF
cG:
	jZ = m.G0
	U = jZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bD
	j0 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j0
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j2 = Fn5880(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		dn = aB
		do = 0
		goto s
	}
	dl = j2
	goto cJ
cK:
	aD = dl
	goto cL
cM:
	bF = 1
	m.StepsLeft = b - 1
	j6 = Fn4361(m, bF, aD, bC)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == bF {
		dn = aD
		do = bF
		goto s
	}
	dm = j6
	goto cN
cO:
	m.G0 = aC + 16
	dp = dm
	goto r
aD:
	m.StepsLeft = b - 1
	kk = Fn6212(m, 16841526, 5)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		g = S
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 12
		goto a
	}
	aE = kk
	goto aE
aF:
	dq = 2
	kn = m.G1
	if kn == dq {
		goto cP
	}
	aF = F
	bI = aE
	aG = dq
cQ:
	kv = m.G1
	if kv == 2 {
		goto cR
	}
	bJ = 0
cS:
	kC = m.G1
	dr = 0
	if base.B2i32(kC == dr)|base.B2i32(bJ == dr) != 0 {
		goto cT
	}
cU:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bJ == 1) != 0 {
		goto cV
	}
cW:
	kH = m.G1
	if kH == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kR = m.G1
	if kR == 1 {
		g = aE
		h = E
		i = T
		j = F
		k = d
		l = f
		n = q
		o = 13
		goto a
	}
	dv = du
	goto aG
cP:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bH)))
	kt = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aF = ks
	bI = kt
	aG = ku
	goto cQ
u:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dt
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aG
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 12
	du = 0
	goto t
cR:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	bJ = kB
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn6772(m, aF)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		dt = 0
		goto u
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	kF = Fn6775(m, aF, bI, aG)
	a = m.M
	b = m.StepsLeft
	ds = 1
	kG = m.G1
	if kG == ds {
		dt = ds
		goto u
	}
	goto cW
cX:
	du = aG
	goto t
aI:
	kU = *(*int32)(unsafe.Add(a, _consts[49]))
	aI = kU
	goto aJ
aK:
	dx = 0
	kW = m.G1
	if kW == 2 {
		goto cY
	}
	bO = aI
	bP = aH
	dy = dx
cZ:
	k4 = m.G1
	if k4 == 2 {
		goto c0
	}
	bQ = dx
c1:
	lb = m.G1
	if lb == 0 {
		goto c2
	}
	aJ = bP
	aK = dy
c3:
	le = m.G1
	dz = 0
	if base.B2i32(le == dz)|base.B2i32(bQ == dz) != 0 {
		goto c4
	}
	dA = aJ
c5:
	lh = m.G1
	if lh != 0 {
		goto c6
	}
	aL = aK + 8
c7:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
	dB = aL
c9:
	ll = m.G1
	if ll == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lv = m.G1
	if lv == 1 {
		g = aH
		h = aI
		i = bL
		j = bM
		k = d
		l = f
		n = q
		o = 14
		goto a
	}
	bT = dE
	goto aL
cY:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = k1
	bP = k3
	dy = k2
	goto cZ
w:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = dD
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aK
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 12
	dE = 0
	goto v
c0:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	bQ = la
	goto c1
c2:
	lc = m.G0
	V = lc - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	ld = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ld
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lf = Fn5880(m, aJ)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		dC = aJ
		dD = 0
		goto w
	}
	dA = lf
	goto c5
c6:
	aL = dA
	goto c7
c8:
	bR = 1
	m.StepsLeft = b - 1
	lj = Fn4361(m, bR, aL, bO)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == bR {
		dC = aL
		dD = bR
		goto w
	}
	dB = lj
	goto c9
da:
	m.G0 = aK + 16
	dE = dB
	goto v
aN:
	ly = *(*int32)(unsafe.Add(a, _consts[40]))
	bW = ly
	goto aO
aP:
	dH = 0
	lA = m.G1
	if lA == 2 {
		goto db
	}
	bY = bW
	bZ = bU
	dI = dH
dc:
	lI = m.G1
	if lI == 2 {
		goto dd
	}
	b0 = dH
de:
	lP = m.G1
	if lP == 0 {
		goto df
	}
	aM = bZ
	aN = dI
dg:
	lS = m.G1
	dJ = 0
	if base.B2i32(lS == dJ)|base.B2i32(b0 == dJ) != 0 {
		goto dh
	}
	dK = aM
di:
	lV = m.G1
	if lV != 0 {
		goto dj
	}
	aO = aN + 8
dk:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(b0 == 1) != 0 {
		goto dl
	}
	dL = aO
dm:
	lZ = m.G1
	if lZ == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	md = m.G1
	if md == 1 {
		g = bU
		h = bW
		i = dG
		j = bV
		k = d
		l = f
		n = q
		o = 15
		goto a
	}
	dP = dO
	goto aQ
db:
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 12
	lE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	lG = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = lF
	bZ = lH
	dI = lG
	goto dc
y:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dN
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aN
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 12
	dO = 0
	goto x
dd:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b0 = lO
	goto de
df:
	lQ = m.G0
	W = lQ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bZ
	lR = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lR
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lT = Fn5880(m, aM)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		dM = aM
		dN = 0
		goto y
	}
	dK = lT
	goto di
dj:
	aO = dK
	goto dk
dl:
	b1 = 1
	m.StepsLeft = b - 1
	lX = Fn4361(m, b1, aO, bY)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == b1 {
		dM = aO
		dN = b1
		goto y
	}
	dL = lX
	goto dm
dn:
	m.G0 = aN + 16
	dO = dL
	goto x
aR:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	goto aS
}
